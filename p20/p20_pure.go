package p20

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p14"
	"unsafe"
)

func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	z = Fn3261(m, hs)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(z)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	p = Fn5030(m, (hw-int32(uint32(hx^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	a7 = p + 8
	m.StepsLeft = b - 1
	Fn4407(m, a7, z)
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
	Fn4697(m, hO)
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
	he = 46102756
	hf = *(*int32)(unsafe.Add(a, _consts[2]))
	hg = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[2])) = hg
	hh = 46102760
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
	Fn4697(m, s8)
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
	g5 = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g5
	m.StepsLeft = b - 1
	g6 = Fn4601(m, g5, 0, c+56)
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
	Fn4521(m, gZ, gY, gZ)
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
	Fn4697(m, sW)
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
	Fn4697(m, s0)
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
	Fn4697(m, sJ)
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
	Fn4697(m, sN)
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
	Fn4697(m, sR)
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
	Fn4517(m, 64, 8650123, 0)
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
	p8 = Fn616(m, c+40, p7, l2, c+76, l4)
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
	aT = Fn429(m, p6, qf, l2, qn)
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
	Fn4702(m, l0)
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
	Fn4697(m, qy)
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
	fs = Fn618(m, pj, l2)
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
	pl = Fn737(m, l0, fs)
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
	Fn4698(m, bM)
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
	r = Fn618(m, nx, l2)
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
	y = Fn4553(m, r+44, aG)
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
	Fn3308(m, r, aG)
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
	Fn210(m, l0, nj, l2, l2, 0)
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
	mf = Fn616(m, c+56, me, l2, c+76, l4)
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
	Fn4521(m, ed, 8587107, ed)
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
	le = Fn4556(m)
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
	lK = Fn616(m, c+40, lJ, l2, c+76, l4)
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
	lY = Fn758(m, d6, c+56, c+40)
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
	Fn4697(m, l7)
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
	Fn4697(m, mb)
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
	k6 = Fn616(m, dL, k5, l2, c+76, l4)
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
	bk = Fn4729(m, l0, c+56, dL)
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
	Fn4697(m, lb)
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
	kY = Fn616(m, dI, kX, l2, c+76, l4)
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
	bj = Fn4724(m, l0, c+56, dI)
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
	Fn4697(m, k3)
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
	kN = Fn616(m, c+56, kM, l2, c+76, l4)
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
	kR = Fn616(m, l0, kQ, l2, c+76, l4)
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
	Fn4697(m, kV)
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
	kv = Fn616(m, dx, ku, l2, c+76, l4)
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
	kx = Fn4737(m, dx)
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
	kG = Fn616(m, l0, kF, l2, c+76, l4)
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
	Fn4697(m, kK)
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
	j9 = Fn616(m, dp, j8, l2, c+76, l4)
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
	kb = Fn4737(m, dp)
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
	ke = Fn616(m, c+40, kd, l2, c+76, l4)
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
	kk = Fn4737(m, c+40)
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
	Fn4697(m, ko)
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
	Fn4697(m, ks)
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
	jn = Fn616(m, c+56, jm, l2, c+76, l4)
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
	jq = Fn4711(m, c+56, 0)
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
	i1 = Fn616(m, c4, i0, l2, c5, l4)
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
	i3 = Fn4737(m, c4)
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
	Fn4697(m, jk)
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
	ao = Fn430(m, iK, l2, iL)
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
	iB = Fn616(m, cR, iA, l2, c+76, l4)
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
	Fn4697(m, iG)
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
	ic = Fn616(m, c+56, ib, l2, cH, l4)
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
	ig = Fn616(m, c+40, ie, l2, cH, l4)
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
	ip = Fn4767(m, l0, cK, cL)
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
	Fn4697(m, it)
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
	Fn4697(m, ix)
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
	hR = Fn616(m, c+56, hQ, l2, cy, l4)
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
	hU = Fn616(m, c+40, hT, l2, cy, l4)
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
		cB = 51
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
	f = 52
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
	Fn4697(m, h4)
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
	Fn4697(m, h8)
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
	ht = Fn616(m, cf, cd, l2, c+76, l4)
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
	Fn4697(m, hY)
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
	cB = 70
	goto Z
cE:
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	f = 69
	goto e
cC:
	f = 68
	goto e
cB:
	f = 67
	goto e
cA:
	f = 66
	goto e
cM:
	f = 65
	goto e
cL:
	f = 64
	goto e
cK:
	f = 63
	goto e
cJ:
	f = 62
	goto e
cI:
	f = 61
	goto e
cH:
	f = 60
	goto e
aa:
	f = 59
	goto e
cz:
	f = 58
	goto e
cy:
	f = 57
	goto e
cx:
	f = 56
	goto e
cw:
	f = 55
	goto e
cD:
	f = 54
	goto e
cv:
	f = 53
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
	Fn4697(m, ik)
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
	in = Fn4766(m, l0, cK, cL)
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
	cT = 50
	goto cl
cm:
	cU = 49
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
	Fn4702(m, l0)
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
	Fn4521(m, c1, 8658287, c1)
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
	Fn4521(m, c3, 8440606, c3)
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
	i6 = Fn616(m, c+40, i5, l2, c5, l4)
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
	jc = Fn4737(m, c+40)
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
	Fn4697(m, jg)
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
	Fn4697(m, ja)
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
	j6 = Fn4737(m, c+56)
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
	jP = Fn4413(m, jO)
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
	dl = Fn4556(m)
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
	dm = Fn4590(m, dl, j2, c+56)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10696252
	goto f
b8:
	m.StepsLeft = b - 1
	df = Fn4723(m, c+56)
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
	tl = Fn4722(m, c+56)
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
	if jA != 253 {
		goto q
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if jB&-1073741824 == 1073741824 {
		goto q
	}
	m.StepsLeft = b - 1
	jC = Fn4435(m, aa)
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
	Fn4714(m, 7)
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
	I = Fn4491(m, c+56, bg)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l0))) = 10696252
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
	if jH != 10686980 {
		bh = bg
		goto ae
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	bh = int32(uint32(jI&32) >> 5)
ae:
	m.StepsLeft = b - 1
	jJ = Fn4645(m, I, bh)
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
	Fn4616(m, I)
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
	Fn4714(m, 8)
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
	bi = Fn4644(m, jS)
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
	jV = Fn4584(m, bi)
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
	Fn4697(m, ki)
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
	kz = Fn616(m, l0, dy, l2, c+76, l4)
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
	Fn4697(m, kD)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10696252
	goto d
bQ:
	li = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	lj = Fn616(m, c+56, li, l2, c+76, l4)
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
	Fn4697(m, ln)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d = dO
	goto b
de:
	gY = 8587056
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
	lx = Fn4602(m, dT, x)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		goto ag
	}
	gY = 8773281
	goto N
dh:
	az = dR
	dS = x + 16
	goto di
dj:
	m.StepsLeft = b - 1
	lv = Fn4588(m, dT, az, x)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto ag
bR:
	m.StepsLeft = b - 1
	lD = Fn616(m, c+56, dX, l2, c+76, l4)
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
	Fn4697(m, lH)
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
	Fn4697(m, lO)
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
	Fn4697(m, lS)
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
	lV = Fn4602(m, d6, c+40)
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
	Fn4521(m, d7, 8773281, d7)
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
	ml = Fn616(m, c+40, mk, l2, c+76, l4)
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
	ms = Fn4719(m, c+40)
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
	Fn4697(m, mw)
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
	Fn4697(m, mA)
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
	Fn4697(m, mp)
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
	aA = Fn816(m, l2, eq, mX, 0, l0)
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
	Fn4697(m, nc)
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
	Fn4697(m, ng)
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
	Fn684(m, c+56, c+40)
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
	Fn4697(m, mG)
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
	Fn4697(m, mK)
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
	Fn4521(m, er, 8747154, er)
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
	Fn4697(m, mR)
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
	Fn4697(m, mV)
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
	Fn4697(m, m2)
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
	Fn4697(m, m6)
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
	Fn197(m, l0, g, n1, A, e0)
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
	eG = Fn3331(m, aD)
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
	Fn4521(m, 0, 8988096, c+16)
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
	eL = Fn3332(m, aE+1, eH+eI+(aE^-1))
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
	Fn4477(m, y, aG, l2)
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
	Fn4521(m, eU, 8488110, eU)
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
	Fn4521(m, eV, 8488110, eV)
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
	Fn3309(m, l)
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
	Fn4478(m, l)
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
	Fn4515(m, 8192, 8450870, c+32)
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
	Fn578(m, l0, l2, C+16, g, oQ, C+48, J, j, oR, w+4, fn, c+56, oS, oT&2|V, fn)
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
	Fn4616(m, j)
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
	Fn4616(m, J)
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
	n7 = Fn3276(m, bv)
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
	ok = Fn616(m, aM, by, l2, l3, l4)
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
	Fn3277(m, g, fe)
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
	Fn4698(m, bz+aO)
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
	e8 = Fn3340(m, c+40, e7, c+76, c+56)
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
	oi = Fn4587(m, aN, aL, c+56)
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
	of = Fn4556(m)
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
	Fn4616(m, j)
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
	Fn4616(m, ot)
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
	ow = 46101800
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
		oH = 46102908
		oI = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = oI
		*(*int32)(unsafe.Add(a, _consts[14])) = B
		oJ = 46102912
		oK = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = oK + 1
		goto z
	}
at:
	m.StepsLeft = b - 1
	Fn4982(m, B)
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
	oB = 46102916
	oC = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = oC
	*(*int32)(unsafe.Add(a, _consts[16])) = B
	oD = 46102920
	oE = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = oE + 1
	goto z
dP:
	oP = *(*int32)(unsafe.Add(a, uint32(C)+44))
	J = oP
	goto dQ
dR:
	o2 = 46101800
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
		pd = 46102908
		pe = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = pe
		*(*int32)(unsafe.Add(a, _consts[14])) = D
		pf = 46102912
		pg = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = pg + 1
		goto y
	}
au:
	m.StepsLeft = b - 1
	Fn4982(m, D)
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
	o7 = 46102916
	o8 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o8
	*(*int32)(unsafe.Add(a, _consts[16])) = D
	o9 = 46102920
	pa = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = pa + 1
	goto y
dS:
	fr = -1
	goto dT
A:
	m.StepsLeft = b - 1
	Fn4698(m, l0)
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
	Fn4698(m, l0)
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
	ae = Fn4559(m, ft)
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
	Fn4616(m, ae)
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
	pv = Fn616(m, bG, fu, l2, c+76, l4)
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
	Fn4616(m, ae)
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
	pC = Fn4602(m, ae, c+56)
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
	px = Fn4587(m, ae, aQ, bG)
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
	Fn4521(m, 0, 8441053, c)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, bG)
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
	Fn3256(m, fw, fx, pH, aR, aR, aR, ae, aR)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	goto eh
bx:
	m.StepsLeft = b - 1
	pK = Fn5030(m, af)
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
	pO = Fn616(m, bI, pN, l2, c+76, l4)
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
	Fn4698(m, bJ)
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
	Fn4982(m, K)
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
	Fn3256(m, fA, fB, pV, bL, pW, K, bL, bL)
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
	Fn4982(m, K)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto B
bn:
	m.StepsLeft = b - 1
	Fn3286(m, fD)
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
	Fn4697(m, qd)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	d = L
	goto b
bo:
	qg = 46102756
	qh = *(*int32)(unsafe.Add(a, _consts[2]))
	qi = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[2])) = qi
	qj = 46102760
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
	Fn4697(m, qr)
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
	qC = Fn616(m, c+56, qB, l2, c+76, l4)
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
	qM = Fn616(m, c+40, qL, l2, c+76, l4)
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
	Fn4697(m, sz)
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
	Fn4697(m, sD)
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
	Fn4697(m, qI)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
az:
	fU = 0
	m.StepsLeft = b - 1
	Fn4521(m, fU, 8586746, fU)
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
	Fn4697(m, qQ)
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
	rY = Fn3317(m, k, P, F+-16, 0)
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
	Fn3313(m, u, 0)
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
	Fn4420(m, N)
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
	ga = rr<<2 + 46099712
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
	rn = Fn4711(m, u, 0)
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
	Fn4515(m, 2, 8762746, 0)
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
	Fn4982(m, e)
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
	Fn3314(m, 0)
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
	Fn4982(m, e)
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
	qX = Fn4704(m, bQ+16, qW, F+-16, f1, 1, f1, F+-4)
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
	Fn4515(m, 2, 9006245, F+-32)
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
	Fn4982(m, e)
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
	Fn3313(m, u, 0)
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
	Fn4515(m, 2, 8787923, F+-48)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	ga = 46099648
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
	Fn5026(m, ah)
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
	Fn3315(m, 0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	aZ = 46101488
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
		gm = 8615200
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
	rM = Fn686(m, bU)
	a = m.M
	b = m.StepsLeft
	a0 = rM
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8516871, h)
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
	gm = 8660671
	goto aE
fl:
	a0 = 8674610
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
	sp = Fn4606(m, k, Q)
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
	sb = Fn4593(m, k, n)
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
	rW = Fn3316(m, k, P, F+-16, 0)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	gt = rW
	goto eI
eL:
	gu = 46101488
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
	r7 = Fn23700(m, a4+16, n+16, gy)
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
	gB = 46101488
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
	Fn3307(m, n)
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
	r2 = Fn4536(m, n)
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
	r9 = Fn3306(m, k, n)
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
	ss = Fn3304(m, k, sr)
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
	i = 46101488
	goto g
fJ:
	sk = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	Fn3305(m, sk)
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
func Fn4803(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32) int32)(m, d)
	b = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	g = int32(*(*uint8)(unsafe.Add(b, uint32(c)+4)))
	if g&64 != 0 {
		h = 0
		*(*uint8)(unsafe.Add(b, uint32(l0)+9)) = uint8(h)
	} else {
	}
	m.StepsLeft = a
	return c
}
func Fn15342(m *base.Module, l0 int32, l1 int32, l2 int32) {
	C := m.StepsLeft
	a := m.M
	var bf, dA, eZ, dB, cv, bg, l, f, d, b, bh, n, o, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, e0, dC, bE, D, p, j, h, bF, E, F, bG, bH, bI int32
	var bJ, bK, bL, dD, ac, cw, bM, dE, bN, q, g, e, c, bO, r, s int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, e1, dF, cb, G, t, k, i, cc, H, I int32
	var cd, ce, cf, cg, ch, ci, dG, cx int32
	var cy, dH, dI, dJ, dK, dL, dM, ad, e2, e3, u, e4, v, e5, ae, e6 int64
	var e7, w, e8, x, e9, J, dN, dO, fa, fb, fc, fd, fe, ff, fg, fh int64
	var af, fi, fj, fk, fl, ag, fm, fn, fo, fp, dP, fq, fr, fs, ft, fu int64
	var fv, fw, fx, ah, fy, fz, fA, fB, ai, fC, fD, fE, fF, dQ, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, aj, fO, fP, fQ, fR, ak, fS, fT, fU, fV int64
	var dR, dS, cz, dT, K, cj, dU, cA, dV, ck, dW, cB, cC, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, al, f4, f5, f6, f7, cD, am, f8, f9, ga, gb int64
	var L, cl, gc, gd, ge, gf, gg, gh, gi, gj, an, gk, gl, gm, gn, cE int64
	var ao, gp, gq, gr, gs, cF, gt, gu, gv, gw, gx, gy, gz, gA, ap, gB int64
	var gC, gD, gE, cG, aq, gF, gG, gH, gI, cH, gJ, gK, gL, gM, gN, gO int64
	var gP, gQ, ar, gR, gS, gT, gU, dX, cI, as, gV, gW, gX, gY, dY, cJ int64
	var dZ, d0, cK, d1, d2, cL, cM, gZ, g0, g1, g2, g3, g4, g5, g6, at int64
	var g7, g8, g9, ha, cN, au, hb, hc, hd, he, Y, cm, hf, hg, hh, hi int64
	var hj, hk, hl, hm, av, hn, ho, hp, hq, cO, aw, hr, hs, ht, hu, cP int64
	var hv, hw, hx, hy, hz, hA, hB, hC, ax, hD, hE, hF, hG, cQ, ay, hH int64
	var hI, hJ, hK, cR, hL, hM, hN, hO, hP, hQ, hR, hS, az, hT, hU, hV int64
	var hW, d3, aA, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, cS int64
	var d4, d5, d6, cT, cU, d7, d8, d9, ea, eb, ec, ed, cV, ee, cn, ef int64
	var eg, cW, eh, ei, ej, cX, cY, aB, h9, ia, N, ib, O, ic, cZ, aC int64
	var id, ie, P, ig, Q, ih, Z, co, ii, ij, ik, il, im, in, io, ip int64
	var aD, iq, ir, is, it, c0, aE, iu, iv, iw, ix, c1, iy, iz, iA, iB int64
	var iC, iD, iE, iF, aF, iG, iH, iI, iJ, c2, aG, iK, iL, iM, iN, c3 int64
	var iO, iP, iQ, iR, iS, iT, iU, iV, aH, iW, iX, iY, iZ, ek, aI, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, c4, el, em, en int64
	var eo, ep, eq, aJ, jd, je, y, jf, z, jg, aK, jh, ji, A, jj, B int64
	var jk, R, er, es, jl, jm, jn, jo, jp, jq, jr, js, aL, jt, ju, jv int64
	var jw, aM, jx, jy, jz, jA, et, jB, jC, jD, jE, jF, jG, jH, jI, aN int64
	var jJ, jK, jL, jM, aO, jN, jO, jP, jQ, eu, jR, jS, jT, jU, jV, jW int64
	var jX, jY, aP, jZ, j0, j1, j2, aQ, j3, j4, j5, j6, ev, ew, c5, ex int64
	var S, cp, ey, c6, ez, cq, eA, c7, c8, j7, j8, j9, ka, kb, kc, kd int64
	var ke, aR, kf, kg, kh, ki, c9, aS, kj, kk, kl, km, T, cr, kn, ko int64
	var kp, kq, kr, ks, kt, ku, aT, kv, kw, kx, ky, da, aU, kz, kA, kB int64
	var kC, db, kD, kE, kF, kG, kH, kI, kJ, kK, aV, kL, kM, kN, kO, dc int64
	var aW, kP, kQ, kR, kS, dd, kT, kU, kV, kW, kX, kY, kZ, k0, aX, k1 int64
	var k2, k3, k4, eB, de, aY, k5, k6, k7, k8, eC, df, eD, eE, dg, eF int64
	var eG, dh, di, k9, la, lb, lc, ld, le, lf, lg, aZ, lh, li, lj, lk int64
	var dj, a0, ll, lm, ln, lo, aa, cs, lp, lq, lr, ls, lt, lu, lv, lw int64
	var a1, lx, ly, lz, lA, dk, a2, lB, lC, lD, lE, dl, lF, lG, lH, lI int64
	var lJ, lK, lL, lM, a3, lN, lO, lP, lQ, dm, a4, lR, lS, lT, lU, dn int64
	var lV, lW, lX, lY, lZ, l3, l4, l5, a5, l6, l7, l8, l9, eH, a6, ma int64
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, do, eI, eJ, eK, dp int64
	var dq, eL, eM, eN, eO, eP, eQ, eR, dr, eS, ct, eT, eU, ds, eV, eW int64
	var eX, dt, du, a7, mm, mn, U, mo, V, mp, dv, a8, mq, mr, W, ms int64
	var X, mt, ab, cu, mu, mv, mw, mx, my, mz, mA, mB, a9, mC, mD, mE int64
	var mF, dw, ba, mG, mH, mI, mJ, dx, mK, mL, mM, mN, mO, mP, mQ, mR int64
	var bb, mS, mT, mU, mV, dy, bc, mW, mX, mY, mZ, dz, m0, m1, m2, m3 int64
	var m4, m5, m6, m7, bd, m8, m9, na, nb, eY, be, nc, nd, ne, nf, ng int64
	var nh, ni, nj, nk, nl, nm, nn, no int64
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dA = bf + l2
	if uint32(dA) <= 63 {
		if l2 != 0 {
			base.MemoryCopy(m, l0+bf+32, l1, l2)
		} else {
		}
		eZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		cx = eZ + l2
	} else {
		if bf != 0 {
			dB = l0 + 32
			cv = 64 - bf
			if cv != 0 {
				base.MemoryCopy(m, bf+dB, l1, cv)
			} else {
			}
			cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
			dH = *(*int64)(unsafe.Add(a, uint32(l0)+72))
			dI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			dJ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			dK = *(*int64)(unsafe.Add(a, uint32(l0)))
			dL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			dM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			ad = dL ^ dM
			bg = base.I32_wrap_i64(ad)
			l = 13
			f = 2040
			e2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(l)%32))&f)+uint32(_consts[18])))
			d = 255
			b = 3
			e3 = *(*int64)(unsafe.Add(a, uint32(bg&d<<(uint(b)%32))+uint32(_consts[19])))
			u = 32
			e4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			v = 48
			e5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			ae = dJ ^ (dK - (e2 ^ e3 ^ e4 ^ e5))
			bh = base.I32_wrap_i64(ae)
			n = 21
			e6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(n)%32))&f)+uint32(_consts[20])))
			o = 5
			e7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(o)%32))&f)+uint32(_consts[21])))
			w = 40
			e8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			x = 56
			e9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			J = 5
			dN = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			dO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			fa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			fc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(n)%32))&f)+uint32(_consts[20])))
			fd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(o)%32))&f)+uint32(_consts[21])))
			fe = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			ff = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			fg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bh)>>(uint(l)%32))&f)+uint32(_consts[18])))
			fh = *(*int64)(unsafe.Add(a, uint32(bh&d<<(uint(b)%32))+uint32(_consts[19])))
			af = dN ^ ((dO+(fa^(fb^(fc^fd))))*J - (fe ^ (ff ^ (fg ^ fh))))
			bi = base.I32_wrap_i64(af)
			fi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[18])))
			fj = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[19])))
			fk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			fl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			ag = dI ^ ((e6^e7^e8^e9+ad)*J - (fi ^ fj ^ fk ^ fl))
			bj = base.I32_wrap_i64(ag)
			fm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[20])))
			fn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[21])))
			fo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			fp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			dP = *(*int64)(unsafe.Add(a, uint32(l0)+64))
			fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[20])))
			ft = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[21])))
			fu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			fv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			fw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[18])))
			fx = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[19])))
			ah = dP ^ ((fq^(fr^(fs^ft))+ae)*J - (fu ^ (fv ^ (fw ^ fx))))
			bk = base.I32_wrap_i64(ah)
			fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[18])))
			fz = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[19])))
			fA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			fB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			ai = dH ^ ((fm^fn^fo^fp+af)*J - (fy ^ fz ^ fA ^ fB))
			bl = base.I32_wrap_i64(ai)
			fC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[20])))
			fD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[21])))
			fE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			fF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			dQ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
			fG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			fI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[20])))
			fJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[21])))
			fK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			fL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			fM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[18])))
			fN = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[19])))
			aj = dQ ^ ((fG^(fH^(fI^fJ))+ag)*J - (fK ^ (fL ^ (fM ^ fN))))
			bm = base.I32_wrap_i64(aj)
			fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[18])))
			fP = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[19])))
			fQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			fR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			ak = cy ^ ((fC^fD^fE^fF+ah)*J - (fO ^ fP ^ fQ ^ fR))
			bn = base.I32_wrap_i64(ak)
			fS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[20])))
			fT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[21])))
			fU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			fV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			dR = -6510615555426900571
			dS = dL - (cy ^ dR)
			cz = dJ ^ dS
			dT = cz + dN
			K = -1
			cj = 19
			dU = dI - (dT ^ (cz^K)<<(uint(cj)%64))
			cA = dP ^ dU
			dV = dH + cA
			ck = 23
			dW = dQ - (dV ^ int64(uint64(cA^K)>>(uint(ck)%64)))
			cB = cy ^ dW
			cC = cB + dS
			fW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			fY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[20])))
			fZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[21])))
			f0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			f1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			f2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[18])))
			f3 = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[19])))
			al = cC ^ ((fW^(fX^(fY^fZ))+ai)*J - (f0 ^ (f1 ^ (f2 ^ f3))))
			bo = base.I32_wrap_i64(al)
			f4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[18])))
			f5 = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[19])))
			f6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			f7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			cD = cz - (cC ^ (cB^K)<<(uint(cj)%64))
			am = (fS^fT^fU^fV+aj)*J - (f4 ^ f5 ^ f6 ^ f7) ^ cD
			bp = base.I32_wrap_i64(am)
			f8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[20])))
			f9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[21])))
			ga = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			gb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			L = 7
			cl = dT ^ cD
			gc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			ge = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[20])))
			gf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[21])))
			gg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			gh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			gi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[18])))
			gj = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[19])))
			an = cl ^ ((gc^(gd^(ge^gf))+ak)*L - (gg ^ (gh ^ (gi ^ gj))))
			bq = base.I32_wrap_i64(an)
			gk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[18])))
			gl = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[19])))
			gm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			gn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			cE = cl + dU
			ao = (f8^f9^ga^gb+al)*L - (gk ^ gl ^ gm ^ gn) ^ cE
			br = base.I32_wrap_i64(ao)
			gp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[20])))
			gq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[21])))
			gr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			gs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			cF = cA - (cE ^ int64(uint64(cl^K)>>(uint(ck)%64)))
			gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			gv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[20])))
			gw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[21])))
			gx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			gy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			gz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[18])))
			gA = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[19])))
			ap = cF ^ ((gt^(gu^(gv^gw))+am)*L - (gx ^ (gy ^ (gz ^ gA))))
			bs = base.I32_wrap_i64(ap)
			gB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[18])))
			gC = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[19])))
			gD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			gE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			cG = cF ^ dV
			aq = (gp^gq^gr^gs+an)*L - (gB ^ gC ^ gD ^ gE) ^ cG
			bt = base.I32_wrap_i64(aq)
			gF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[20])))
			gG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[21])))
			gH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			gI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			cH = cG + dW
			gJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			gL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[20])))
			gM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[21])))
			gN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			gO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			gP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[18])))
			gQ = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[19])))
			ar = cH ^ ((gJ^(gK^(gL^gM))+ao)*L - (gN ^ (gO ^ (gP ^ gQ))))
			bu = base.I32_wrap_i64(ar)
			gR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[18])))
			gS = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[19])))
			gT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			gU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			dX = 81985529216486895
			cI = cB - (cH ^ dX)
			as = (gF^gG^gH^gI+ap)*L - (gR ^ gS ^ gT ^ gU) ^ cI
			bv = base.I32_wrap_i64(as)
			gV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[20])))
			gW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[21])))
			gX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			gY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			dY = cC - (cI ^ dR)
			cJ = dY ^ cD
			dZ = cl + cJ
			d0 = cE - (dZ ^ (cJ^K)<<(uint(cj)%64))
			cK = cF ^ d0
			d1 = cK + cG
			d2 = cH - (d1 ^ int64(uint64(cK^K)>>(uint(ck)%64)))
			cL = cI ^ d2
			cM = cL + dY
			gZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			g1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[20])))
			g2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[21])))
			g3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			g4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			g5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[18])))
			g6 = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[19])))
			at = cM ^ ((gZ^(g0^(g1^g2))+aq)*L - (g3 ^ (g4 ^ (g5 ^ g6))))
			bw = base.I32_wrap_i64(at)
			g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[18])))
			g8 = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[19])))
			g9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			ha = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			cN = cJ - (cM ^ (cL^K)<<(uint(cj)%64))
			au = (gV^gW^gX^gY+ar)*L - (g7 ^ g8 ^ g9 ^ ha) ^ cN
			bx = base.I32_wrap_i64(au)
			hb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[20])))
			hc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[21])))
			hd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			he = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			Y = 9
			cm = dZ ^ cN
			hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			hh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[20])))
			hi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[21])))
			hj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			hk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			hl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[18])))
			hm = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[19])))
			av = cm ^ ((hf^(hg^(hh^hi))+as)*Y - (hj ^ (hk ^ (hl ^ hm))))
			by = base.I32_wrap_i64(av)
			hn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[18])))
			ho = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[19])))
			hp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			hq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			cO = cm + d0
			aw = (hb^hc^hd^he+at)*Y - (hn ^ ho ^ hp ^ hq) ^ cO
			bz = base.I32_wrap_i64(aw)
			hr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[20])))
			hs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[21])))
			ht = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			hu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			cP = cK - (cO ^ int64(uint64(cm^K)>>(uint(ck)%64)))
			hv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			hx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[20])))
			hy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[21])))
			hz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			hA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			hB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[18])))
			hC = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[19])))
			ax = cP ^ ((hv^(hw^(hx^hy))+au)*Y - (hz ^ (hA ^ (hB ^ hC))))
			bA = base.I32_wrap_i64(ax)
			hD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[18])))
			hE = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[19])))
			hF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			hG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			cQ = d1 ^ cP
			ay = (hr^hs^ht^hu+av)*Y - (hD ^ hE ^ hF ^ hG) ^ cQ
			bB = base.I32_wrap_i64(ay)
			hH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[20])))
			hI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[21])))
			hJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			hK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			cR = cQ + d2
			hL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			hN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[20])))
			hO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[21])))
			hP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			hQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			hR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[18])))
			hS = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[19])))
			az = cR ^ ((hL^(hM^(hN^hO))+aw)*Y - (hP ^ (hQ ^ (hR ^ hS))))
			bC = base.I32_wrap_i64(az)
			hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[18])))
			hU = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[19])))
			hV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			hW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			d3 = cL - (cR ^ dX)
			aA = (hH^hI^hJ^hK+ax)*Y - (hT ^ hU ^ hV ^ hW) ^ d3
			bD = base.I32_wrap_i64(aA)
			hX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[20])))
			hY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[21])))
			hZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			h0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			h1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
			h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
			h3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[20])))
			h4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[21])))
			h5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
			h6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
			h7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[18])))
			h8 = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[19])))
			e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
			cS = aA
			d4 = cm
			d5 = cM
			d6 = cQ
			cT = d3
			cU = (h1^(h2^(h3^h4))+ay)*Y - (h5 ^ (h6 ^ (h7 ^ h8)))
			d7 = cO
			d8 = cP
			d9 = cR
			ea = cN
			eb = hX ^ hY ^ hZ ^ h0 + az
			dC = e0 & 1
			for {
				C--
				if C < 0 {
					C = base.StepsOut(m, C)
				}
				ec = eb * 9
				if dC != 0 {
					ed = d5 - (cT ^ -6510615555426900571)
					cV = ed ^ ea
					ee = d4 + cV
					cn = -1
					ef = 19
					eg = d7 - (ee ^ (cV^cn)<<(uint(ef)%64))
					cW = eg ^ d8
					eh = cW + d6
					ei = 23
					ej = d9 - (eh ^ int64(uint64(cW^cn)>>(uint(ei)%64)))
					cX = cT ^ ej
					cY = cX + ed
					aB = cU ^ cY
					bE = base.I32_wrap_i64(aB)
					D = 13
					p = 2040
					h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(D)%32))&p)+uint32(_consts[18])))
					j = 255
					h = 3
					ia = *(*int64)(unsafe.Add(a, uint32(bE&j<<(uint(h)%32))+uint32(_consts[19])))
					N = 32
					ib = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
					O = 48
					ic = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
					cZ = cV - (cY ^ (cX^cn)<<(uint(ef)%64))
					aC = ec - (h9 ^ ia ^ ib ^ ic) ^ cZ
					bF = base.I32_wrap_i64(aC)
					E = 21
					id = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(E)%32))&p)+uint32(_consts[20])))
					F = 5
					ie = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(F)%32))&p)+uint32(_consts[21])))
					P = 40
					ig = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
					Q = 56
					ih = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
					Z = 9
					co = ee ^ cZ
					ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
					ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
					ik = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(E)%32))&p)+uint32(_consts[20])))
					il = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(F)%32))&p)+uint32(_consts[21])))
					im = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
					in = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
					io = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(D)%32))&p)+uint32(_consts[18])))
					ip = *(*int64)(unsafe.Add(a, uint32(bF&j<<(uint(h)%32))+uint32(_consts[19])))
					aD = co ^ ((ii^(ij^(ik^il))+cS)*Z - (im ^ (in ^ (io ^ ip))))
					bG = base.I32_wrap_i64(aD)
					iq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[18])))
					ir = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[19])))
					is = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
					it = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
					c0 = co + eg
					aE = (id^ie^ig^ih+aB)*Z - (iq ^ ir ^ is ^ it) ^ c0
					bH = base.I32_wrap_i64(aE)
					iu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[20])))
					iv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[21])))
					iw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
					ix = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
					c1 = cW - (c0 ^ int64(uint64(co^cn)>>(uint(ei)%64)))
					iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
					iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
					iA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[20])))
					iB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[21])))
					iC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
					iD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
					iE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[18])))
					iF = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[19])))
					aF = c1 ^ ((iy^(iz^(iA^iB))+aC)*Z - (iC ^ (iD ^ (iE ^ iF))))
					bI = base.I32_wrap_i64(aF)
					iG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[18])))
					iH = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[19])))
					iI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
					iJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
					c2 = eh ^ c1
					aG = (iu^iv^iw^ix+aD)*Z - (iG ^ iH ^ iI ^ iJ) ^ c2
					bJ = base.I32_wrap_i64(aG)
					iK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[20])))
					iL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[21])))
					iM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
					iN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
					c3 = c2 + ej
					iO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
					iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
					iQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[20])))
					iR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[21])))
					iS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
					iT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
					iU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[18])))
					iV = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[19])))
					aH = c3 ^ ((iO^(iP^(iQ^iR))+aE)*Z - (iS ^ (iT ^ (iU ^ iV))))
					bK = base.I32_wrap_i64(aH)
					iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[18])))
					iX = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[19])))
					iY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
					iZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
					ek = cX - (c3 ^ 81985529216486895)
					aI = (iK^iL^iM^iN+aF)*Z - (iW ^ iX ^ iY ^ iZ) ^ ek
					bL = base.I32_wrap_i64(aI)
					i0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[20])))
					i1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[21])))
					i2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
					i3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
					i4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
					i5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
					i6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[20])))
					i7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[21])))
					i8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
					i9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
					ja = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[18])))
					jb = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[19])))
					cS = aI
					d4 = co
					d5 = cY
					d6 = c2
					cT = ek
					cU = (i4^(i5^(i6^i7))+aG)*Z - (i8 ^ (i9 ^ (ja ^ jb)))
					d7 = c0
					d8 = c1
					d9 = c3
					ea = cZ
					eb = i0 ^ i1 ^ i2 ^ i3 + aH
					dC = 0
					continue
				}
				break
				break
			}
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cU + dM
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS - dO
			*(*int64)(unsafe.Add(a, uint32(l0))) = ec ^ dK
			base.MemoryFill(m, dB, int32(0), int32(64))
			jc = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jc + 512
			dD = cv
		} else {
			dD = 0
		}
		ac = dA & 63
		cw = l0 + 32
		bM = dD
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			dE = bM - -64
			if uint32(dE) <= uint32(l2) {
				base.MemoryCopy(m, cw, l1+bM, int32(64))
				c4 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
				el = *(*int64)(unsafe.Add(a, uint32(l0)+72))
				em = *(*int64)(unsafe.Add(a, uint32(l0)+56))
				en = *(*int64)(unsafe.Add(a, uint32(l0)+40))
				eo = *(*int64)(unsafe.Add(a, uint32(l0)))
				ep = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				eq = *(*int64)(unsafe.Add(a, uint32(l0)+16))
				aJ = ep ^ eq
				bN = base.I32_wrap_i64(aJ)
				q = 13
				g = 2040
				jd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(q)%32))&g)+uint32(_consts[18])))
				e = 255
				c = 3
				je = *(*int64)(unsafe.Add(a, uint32(bN&e<<(uint(c)%32))+uint32(_consts[19])))
				y = 32
				jf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				z = 48
				jg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				aK = en ^ (eo - (jd ^ je ^ jf ^ jg))
				bO = base.I32_wrap_i64(aK)
				r = 21
				jh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[20])))
				s = 5
				ji = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[21])))
				A = 40
				jj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				B = 56
				jk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				R = 5
				er = *(*int64)(unsafe.Add(a, uint32(l0)+48))
				es = *(*int64)(unsafe.Add(a, uint32(l0)+8))
				jl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				jm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				jn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(r)%32))&g)+uint32(_consts[20])))
				jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(s)%32))&g)+uint32(_consts[21])))
				jp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				jr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[18])))
				js = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[19])))
				aL = er ^ ((es+(jl^(jm^(jn^jo))))*R - (jp ^ (jq ^ (jr ^ js))))
				bP = base.I32_wrap_i64(aL)
				jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[18])))
				ju = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[19])))
				jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				aM = em ^ ((jh^ji^jj^jk+aJ)*R - (jt ^ ju ^ jv ^ jw))
				bQ = base.I32_wrap_i64(aM)
				jx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[20])))
				jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[21])))
				jz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				et = *(*int64)(unsafe.Add(a, uint32(l0)+64))
				jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				jC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				jD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[20])))
				jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[21])))
				jF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				jH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[18])))
				jI = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[19])))
				aN = et ^ ((jB^(jC^(jD^jE))+aK)*R - (jF ^ (jG ^ (jH ^ jI))))
				bR = base.I32_wrap_i64(aN)
				jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[18])))
				jK = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[19])))
				jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				aO = el ^ ((jx^jy^jz^jA+aL)*R - (jJ ^ jK ^ jL ^ jM))
				bS = base.I32_wrap_i64(aO)
				jN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[20])))
				jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[21])))
				jP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				eu = *(*int64)(unsafe.Add(a, uint32(l0)+80))
				jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				jS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				jT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[20])))
				jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[21])))
				jV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				jX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[18])))
				jY = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[19])))
				aP = eu ^ ((jR^(jS^(jT^jU))+aM)*R - (jV ^ (jW ^ (jX ^ jY))))
				bT = base.I32_wrap_i64(aP)
				jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[18])))
				j0 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[19])))
				j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				aQ = c4 ^ ((jN^jO^jP^jQ+aN)*R - (jZ ^ j0 ^ j1 ^ j2))
				bU = base.I32_wrap_i64(aQ)
				j3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[20])))
				j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[21])))
				j5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				ev = -6510615555426900571
				ew = ep - (c4 ^ ev)
				c5 = en ^ ew
				ex = c5 + er
				S = -1
				cp = 19
				ey = em - (ex ^ (c5^S)<<(uint(cp)%64))
				c6 = et ^ ey
				ez = el + c6
				cq = 23
				eA = eu - (ez ^ int64(uint64(c6^S)>>(uint(cq)%64)))
				c7 = c4 ^ eA
				c8 = c7 + ew
				j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				j8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				j9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[20])))
				ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[21])))
				kb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				kd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[18])))
				ke = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[19])))
				aR = c8 ^ ((j7^(j8^(j9^ka))+aO)*R - (kb ^ (kc ^ (kd ^ ke))))
				bV = base.I32_wrap_i64(aR)
				kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[18])))
				kg = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[19])))
				kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				c9 = c5 - (c8 ^ (c7^S)<<(uint(cp)%64))
				aS = (j3^j4^j5^j6+aP)*R - (kf ^ kg ^ kh ^ ki) ^ c9
				bW = base.I32_wrap_i64(aS)
				kj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[20])))
				kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[21])))
				kl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				T = 7
				cr = ex ^ c9
				kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				ko = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				kp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[20])))
				kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[21])))
				kr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				kt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[18])))
				ku = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[19])))
				aT = cr ^ ((kn^(ko^(kp^kq))+aQ)*T - (kr ^ (ks ^ (kt ^ ku))))
				bX = base.I32_wrap_i64(aT)
				kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[18])))
				kw = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[19])))
				kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				da = cr + ey
				aU = (kj^kk^kl^km+aR)*T - (kv ^ kw ^ kx ^ ky) ^ da
				bY = base.I32_wrap_i64(aU)
				kz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[20])))
				kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[21])))
				kB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				db = c6 - (da ^ int64(uint64(cr^S)>>(uint(cq)%64)))
				kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				kE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				kF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[20])))
				kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[21])))
				kH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				kJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[18])))
				kK = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[19])))
				aV = db ^ ((kD^(kE^(kF^kG))+aS)*T - (kH ^ (kI ^ (kJ ^ kK))))
				bZ = base.I32_wrap_i64(aV)
				kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[18])))
				kM = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[19])))
				kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				dc = db ^ ez
				aW = (kz^kA^kB^kC+aT)*T - (kL ^ kM ^ kN ^ kO) ^ dc
				b0 = base.I32_wrap_i64(aW)
				kP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[20])))
				kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[21])))
				kR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				dd = dc + eA
				kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				kU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				kV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[20])))
				kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[21])))
				kX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				kZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[18])))
				k0 = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[19])))
				aX = dd ^ ((kT^(kU^(kV^kW))+aU)*T - (kX ^ (kY ^ (kZ ^ k0))))
				b1 = base.I32_wrap_i64(aX)
				k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[18])))
				k2 = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[19])))
				k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				eB = 81985529216486895
				de = c7 - (dd ^ eB)
				aY = (kP^kQ^kR^kS+aV)*T - (k1 ^ k2 ^ k3 ^ k4) ^ de
				b2 = base.I32_wrap_i64(aY)
				k5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[20])))
				k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[21])))
				k7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				eC = c8 - (de ^ ev)
				df = eC ^ c9
				eD = cr + df
				eE = da - (eD ^ (df^S)<<(uint(cp)%64))
				dg = db ^ eE
				eF = dg + dc
				eG = dd - (eF ^ int64(uint64(dg^S)>>(uint(cq)%64)))
				dh = de ^ eG
				di = dh + eC
				k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				la = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				lb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[20])))
				lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[21])))
				ld = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				lf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[18])))
				lg = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[19])))
				aZ = di ^ ((k9^(la^(lb^lc))+aW)*T - (ld ^ (le ^ (lf ^ lg))))
				b3 = base.I32_wrap_i64(aZ)
				lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[18])))
				li = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[19])))
				lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				dj = df - (di ^ (dh^S)<<(uint(cp)%64))
				a0 = (k5^k6^k7^k8+aX)*T - (lh ^ li ^ lj ^ lk) ^ dj
				b4 = base.I32_wrap_i64(a0)
				ll = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[20])))
				lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[21])))
				ln = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				aa = 9
				cs = eD ^ dj
				lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				lq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				lr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[20])))
				ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[21])))
				lt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				lv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[18])))
				lw = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[19])))
				a1 = cs ^ ((lp^(lq^(lr^ls))+aY)*aa - (lt ^ (lu ^ (lv ^ lw))))
				b5 = base.I32_wrap_i64(a1)
				lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[18])))
				ly = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[19])))
				lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				dk = cs + eE
				a2 = (ll^lm^ln^lo+aZ)*aa - (lx ^ ly ^ lz ^ lA) ^ dk
				b6 = base.I32_wrap_i64(a2)
				lB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[20])))
				lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[21])))
				lD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				dl = dg - (dk ^ int64(uint64(cs^S)>>(uint(cq)%64)))
				lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				lG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				lH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[20])))
				lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[21])))
				lJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				lL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[18])))
				lM = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[19])))
				a3 = dl ^ ((lF^(lG^(lH^lI))+a0)*aa - (lJ ^ (lK ^ (lL ^ lM))))
				b7 = base.I32_wrap_i64(a3)
				lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[18])))
				lO = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[19])))
				lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				dm = eF ^ dl
				a4 = (lB^lC^lD^lE+a1)*aa - (lN ^ lO ^ lP ^ lQ) ^ dm
				b8 = base.I32_wrap_i64(a4)
				lR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[20])))
				lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[21])))
				lT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				dn = dm + eG
				lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				lW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				lX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[20])))
				lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[21])))
				lZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				l3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[18])))
				l5 = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[19])))
				a5 = dn ^ ((lV^(lW^(lX^lY))+a2)*aa - (lZ ^ (l3 ^ (l4 ^ l5))))
				b9 = base.I32_wrap_i64(a5)
				l6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[18])))
				l7 = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[19])))
				l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				l9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				eH = dh - (dn ^ eB)
				a6 = (lR^lS^lT^lU+a3)*aa - (l6 ^ l7 ^ l8 ^ l9) ^ eH
				ca = base.I32_wrap_i64(a6)
				ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[20])))
				mb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[21])))
				mc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				md = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				me = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
				mf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
				mg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[20])))
				mh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[21])))
				mi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
				mj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
				mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[18])))
				ml = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[19])))
				e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
				do = a6
				eI = cs
				eJ = di
				eK = dm
				dp = eH
				dq = (me^(mf^(mg^mh))+a4)*aa - (mi ^ (mj ^ (mk ^ ml)))
				eL = dk
				eM = dl
				eN = dn
				eO = dj
				eP = ma ^ mb ^ mc ^ md + a5
				dF = e1 & 1
				for {
					C--
					if C < 0 {
						C = base.StepsOut(m, C)
					}
					eQ = eP * 9
					if dF&1 != 0 {
						eR = eJ - (dp ^ -6510615555426900571)
						dr = eR ^ eO
						eS = eI + dr
						ct = -1
						eT = 19
						eU = eL - (eS ^ (dr^ct)<<(uint(eT)%64))
						ds = eU ^ eM
						eV = ds + eK
						eW = 23
						eX = eN - (eV ^ int64(uint64(ds^ct)>>(uint(eW)%64)))
						dt = dp ^ eX
						du = dt + eR
						a7 = dq ^ du
						cb = base.I32_wrap_i64(a7)
						G = 13
						t = 2040
						mm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(G)%32))&t)+uint32(_consts[18])))
						k = 255
						i = 3
						mn = *(*int64)(unsafe.Add(a, uint32(cb&k<<(uint(i)%32))+uint32(_consts[19])))
						U = 32
						mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
						V = 48
						mp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
						dv = dr - (du ^ (dt^ct)<<(uint(eT)%64))
						a8 = eQ - (mm ^ mn ^ mo ^ mp) ^ dv
						cc = base.I32_wrap_i64(a8)
						H = 21
						mq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[20])))
						I = 5
						mr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[21])))
						W = 40
						ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
						X = 56
						mt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
						ab = 9
						cu = eS ^ dv
						mu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
						mv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
						mw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(H)%32))&t)+uint32(_consts[20])))
						mx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(I)%32))&t)+uint32(_consts[21])))
						my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
						mz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
						mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[18])))
						mB = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[19])))
						a9 = cu ^ ((mu^(mv^(mw^mx))+do)*ab - (my ^ (mz ^ (mA ^ mB))))
						cd = base.I32_wrap_i64(a9)
						mC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[18])))
						mD = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[19])))
						mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
						mF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
						dw = cu + eU
						ba = (mq^mr^ms^mt+a7)*ab - (mC ^ mD ^ mE ^ mF) ^ dw
						ce = base.I32_wrap_i64(ba)
						mG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[20])))
						mH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[21])))
						mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
						mJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
						dx = ds - (dw ^ int64(uint64(cu^ct)>>(uint(eW)%64)))
						mK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
						mL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
						mM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[20])))
						mN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[21])))
						mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
						mP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
						mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[18])))
						mR = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[19])))
						bb = dx ^ ((mK^(mL^(mM^mN))+a8)*ab - (mO ^ (mP ^ (mQ ^ mR))))
						cf = base.I32_wrap_i64(bb)
						mS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[18])))
						mT = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[19])))
						mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
						mV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
						dy = eV ^ dx
						bc = (mG^mH^mI^mJ+a9)*ab - (mS ^ mT ^ mU ^ mV) ^ dy
						cg = base.I32_wrap_i64(bc)
						mW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[20])))
						mX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[21])))
						mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
						mZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
						dz = dy + eX
						m0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
						m1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
						m2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[20])))
						m3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[21])))
						m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
						m5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
						m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[18])))
						m7 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[19])))
						bd = dz ^ ((m0^(m1^(m2^m3))+ba)*ab - (m4 ^ (m5 ^ (m6 ^ m7))))
						ch = base.I32_wrap_i64(bd)
						m8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[18])))
						m9 = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[19])))
						na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
						nb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
						eY = dt - (dz ^ 81985529216486895)
						be = (mW^mX^mY^mZ+bb)*ab - (m8 ^ m9 ^ na ^ nb) ^ eY
						ci = base.I32_wrap_i64(be)
						nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[20])))
						nd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[21])))
						ne = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
						nf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
						ng = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
						nh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
						ni = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[20])))
						nj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[21])))
						nk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
						nl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
						nm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[18])))
						nn = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[19])))
						do = be
						eI = cu
						eJ = du
						eK = dy
						dp = eY
						dq = (ng^(nh^(ni^nj))+bc)*ab - (nk ^ (nl ^ (nm ^ nn)))
						eL = dw
						eM = dx
						eN = dz
						eO = dv
						eP = nc ^ nd ^ ne ^ nf + bd
						dF = 0
						continue
					}
					break
					break
				}
				*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dq + eq
				*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do - es
				*(*int64)(unsafe.Add(a, uint32(l0))) = eQ ^ eo
				no = *(*int64)(unsafe.Add(a, uint32(l0)+24))
				*(*int64)(unsafe.Add(a, uint32(l0)+24)) = no + 512
				bM = dE
				continue
			}
			break
			break
		}
		dG = 64 - ac
		if dG != 0 {
			base.MemoryFill(m, ac+cw, int32(0), dG)
		} else {
		}
		if ac == 0 {
			cx = ac
		} else {
			base.MemoryCopy(m, cw, l1+bM, ac)
			cx = ac
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cx
	m.StepsLeft = C
	return
}
func Fn15344(m *base.Module, l0 int32) {
	C := m.StepsLeft
	a := m.M
	var cw, dJ, bh, cx, dK, dL, e0, dM, bf, dN, dO, bi, l, f, d, b int32
	var bj, n, o, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, e1, dP, bG, D, p, j, h int32
	var bH, E, F, bI, bJ, bK, bL, bM, bN, dQ, bO, q, g, e, c, bP int32
	var r, s, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, e2, dR, cc, G, t, k, i, cd int32
	var H, I, ce, cf, cg, ch, ci, cj int32
	var e3, bg, cy, dS, dT, dU, dV, dW, dX, ad, e4, e5, u, e6, v, e7 int64
	var ae, e8, e9, w, fa, x, fb, J, dY, dZ, fc, fd, fe, ff, fg, fh int64
	var fi, fj, af, fk, fl, fm, fn, ag, fo, fp, fq, fr, d0, fs, ft, fu int64
	var fv, fw, fx, fy, fz, ah, fA, fB, fC, fD, ai, fE, fF, fG, fH, d1 int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, aj, fQ, fR, fS, fT, ak, fU, fV int64
	var fW, fX, d2, d3, cz, d4, K, ck, d5, cA, d6, cl, d7, cB, cC, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, al, f6, f7, f8, f9, cD, am, ga, gb int64
	var gc, gd, L, cm, ge, gf, gg, gh, gi, gj, gk, gl, an, gm, gn, gp int64
	var gq, cE, ao, gr, gs, gt, gu, cF, gv, gw, gx, gy, gz, gA, gB, gC int64
	var ap, gD, gE, gF, gG, cG, aq, gH, gI, gJ, gK, cH, gL, gM, gN, gO int64
	var gP, gQ, gR, gS, ar, gT, gU, gV, gW, d8, cI, as, gX, gY, gZ, g0 int64
	var d9, cJ, ea, eb, cK, ec, ed, cL, cM, g1, g2, g3, g4, g5, g6, g7 int64
	var g8, at, g9, ha, hb, hc, cN, au, hd, he, hf, hg, Y, cn, hh, hi int64
	var hj, hk, hl, hm, hn, ho, av, hp, hq, hr, hs, cO, aw, ht, hu, hv int64
	var hw, cP, hx, hy, hz, hA, hB, hC, hD, hE, ax, hF, hG, hH, hI, cQ int64
	var ay, hJ, hK, hL, hM, cR, hN, hO, hP, hQ, hR, hS, hT, hU, az, hV int64
	var hW, hX, hY, ee, aA, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, cS, cT, ef, eg, cU, eh, ei, ej, ek, el, em, en, eo, cV, ep int64
	var co, eq, er, cW, es, et, eu, cX, cY, aB, ib, ic, N, id, O, ie int64
	var cZ, aC, ig, ih, P, ii, Q, ij, Z, cp, ik, il, im, in, io, ip int64
	var iq, ir, aD, is, it, iu, iv, c0, aE, iw, ix, iy, iz, c1, iA, iB int64
	var iC, iD, iE, iF, iG, iH, aF, iI, iJ, iK, iL, c2, aG, iM, iN, iO int64
	var iP, c3, iQ, iR, iS, iT, iU, iV, iW, iX, aH, iY, iZ, i0, i1, ev int64
	var aI, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, aa, je, jf int64
	var jg, jh, ji, jj, jk, jl, jm, jn, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, aJ, jo, jp, y, jq, z, jr, aK, js, jt, A, ju, B, jv int64
	var R, jw, jx, jy, jz, jA, jB, jC, jD, aL, jE, jF, jG, jH, aM, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, aN, jU, jV, jW, jX int64
	var aO, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, aP, ka, kb int64
	var kc, kd, aQ, ke, kf, kg, kh, ew, ex, de, ey, S, cq, ez, df, eA int64
	var cr, eB, dg, dh, ki, kj, kk, kl, km, kn, ko, kp, aR, kq, kr, ks int64
	var kt, di, aS, ku, kv, kw, kx, T, cs, ky, kz, kA, kB, kC, kD, kE int64
	var kF, aT, kG, kH, kI, kJ, dj, aU, kK, kL, kM, kN, dk, kO, kP, kQ int64
	var kR, kS, kT, kU, kV, aV, kW, kX, kY, kZ, dl, aW, k0, k1, k2, k3 int64
	var dm, k4, k5, k6, k7, k8, k9, la, lb, aX, lc, ld, le, lf, eC, dn int64
	var aY, lg, lh, li, lj, eD, do, eE, eF, dp, eG, eH, dq, dr, lk, ll int64
	var lm, ln, lo, lp, lq, lr, aZ, ls, lt, lu, lv, ds, a0, lw, lx, ly int64
	var lz, ab, ct, lA, lB, lC, lD, lE, lF, lG, lH, a1, lI, lJ, lK, lL int64
	var dt, a2, lM, lN, lO, lP, du, lQ, lR, lS, lT, lU, lV, lW, lX, a3 int64
	var lY, lZ, l1, l2, dv, a4, l3, l4, l5, l6, dw, l7, l8, l9, ma, mb int64
	var mc, md, me, a5, mf, mg, mh, mi, eI, a6, mj, mk, ml, mm, mn, mo int64
	var mp, mq, mr, ms, mt, mu, dx, dy, eJ, eK, dz, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, dA, eT, cu, eU, eV, dB, eW, eX, eY, dC, dD, a7, mv int64
	var mw, U, mx, V, my, dE, a8, mz, mA, W, mB, X, mC, ac, cv, mD int64
	var mE, mF, mG, mH, mI, mJ, mK, a9, mL, mM, mN, mO, dF, ba, mP, mQ int64
	var mR, mS, dG, mT, mU, mV, mW, mX, mY, mZ, m0, bb, m1, m2, m3, m4 int64
	var dH, bc, m5, m6, m7, m8, dI, m9, na, nb, nc, nd, ne, nf, ng, bd int64
	var nh, ni, nj, nk, eZ, be, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw int64
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = cw + dJ
	bh = l0 + 32
	*(*uint8)(unsafe.Add(a, uint32(cw+bh))) = uint8(dJ)
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	bg = e3 + base.I64_extend_i32_u(cw)<<3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bg
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	dK = cx & 7
	if dK != 0 {
		dL = 8 - dK
		if dL != 0 {
			base.MemoryFill(m, cx+bh, int32(0), dL)
		} else {
		}
		e0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		dM = e0&-8 + 8
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dM
		bf = dM
	} else {
		bf = cx
	}
	dN = bf + bh
	if 57 <= uint32(bf) {
		dO = 64 - bf
		if dO != 0 {
			base.MemoryFill(m, dN, int32(0), dO)
		} else {
		}
		cy = *(*int64)(unsafe.Add(a, uint32(l0)+88))
		dS = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		dT = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		dU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		dV = *(*int64)(unsafe.Add(a, uint32(l0)))
		dW = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		dX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		ad = dW ^ dX
		bi = base.I32_wrap_i64(ad)
		l = 13
		f = 2040
		e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(l)%32))&f)+uint32(_consts[18])))
		d = 255
		b = 3
		e5 = *(*int64)(unsafe.Add(a, uint32(bi&d<<(uint(b)%32))+uint32(_consts[19])))
		u = 32
		e6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		v = 48
		e7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		ae = dU ^ (dV - (e4 ^ e5 ^ e6 ^ e7))
		bj = base.I32_wrap_i64(ae)
		n = 21
		e8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(n)%32))&f)+uint32(_consts[20])))
		o = 5
		e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(o)%32))&f)+uint32(_consts[21])))
		w = 40
		fa = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		x = 56
		fb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		J = 5
		dY = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		dZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		fc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		fd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ad)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		fe = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(n)%32))&f)+uint32(_consts[20])))
		ff = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bi)>>(uint(o)%32))&f)+uint32(_consts[21])))
		fg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		fh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ae)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		fi = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bj)>>(uint(l)%32))&f)+uint32(_consts[18])))
		fj = *(*int64)(unsafe.Add(a, uint32(bj&d<<(uint(b)%32))+uint32(_consts[19])))
		af = dY ^ ((dZ+(fc^(fd^(fe^ff))))*J - (fg ^ (fh ^ (fi ^ fj))))
		bk = base.I32_wrap_i64(af)
		fk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(l)%32))&f)+uint32(_consts[18])))
		fl = *(*int64)(unsafe.Add(a, uint32(bk&d<<(uint(b)%32))+uint32(_consts[19])))
		fm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		fn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		ag = dT ^ ((e8^e9^fa^fb+ad)*J - (fk ^ fl ^ fm ^ fn))
		bl = base.I32_wrap_i64(ag)
		fo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(n)%32))&f)+uint32(_consts[20])))
		fp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(o)%32))&f)+uint32(_consts[21])))
		fq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		fr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		d0 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		fs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		ft = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(n)%32))&f)+uint32(_consts[20])))
		fv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(o)%32))&f)+uint32(_consts[21])))
		fw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		fx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(l)%32))&f)+uint32(_consts[18])))
		fz = *(*int64)(unsafe.Add(a, uint32(bl&d<<(uint(b)%32))+uint32(_consts[19])))
		ah = d0 ^ ((fs^(ft^(fu^fv))+ae)*J - (fw ^ (fx ^ (fy ^ fz))))
		bm = base.I32_wrap_i64(ah)
		fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(l)%32))&f)+uint32(_consts[18])))
		fB = *(*int64)(unsafe.Add(a, uint32(bm&d<<(uint(b)%32))+uint32(_consts[19])))
		fC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		fD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		ai = dS ^ ((fo^fp^fq^fr+af)*J - (fA ^ fB ^ fC ^ fD))
		bn = base.I32_wrap_i64(ai)
		fE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(n)%32))&f)+uint32(_consts[20])))
		fF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(o)%32))&f)+uint32(_consts[21])))
		fG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		fH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		d1 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		fI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		fJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ah)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		fK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(n)%32))&f)+uint32(_consts[20])))
		fL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(o)%32))&f)+uint32(_consts[21])))
		fM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		fN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ai)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		fO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(l)%32))&f)+uint32(_consts[18])))
		fP = *(*int64)(unsafe.Add(a, uint32(bn&d<<(uint(b)%32))+uint32(_consts[19])))
		aj = d1 ^ ((fI^(fJ^(fK^fL))+ag)*J - (fM ^ (fN ^ (fO ^ fP))))
		bo = base.I32_wrap_i64(aj)
		fQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(l)%32))&f)+uint32(_consts[18])))
		fR = *(*int64)(unsafe.Add(a, uint32(bo&d<<(uint(b)%32))+uint32(_consts[19])))
		fS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		fT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		ak = cy ^ ((fE^fF^fG^fH+ah)*J - (fQ ^ fR ^ fS ^ fT))
		bp = base.I32_wrap_i64(ak)
		fU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(n)%32))&f)+uint32(_consts[20])))
		fV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(o)%32))&f)+uint32(_consts[21])))
		fW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		fX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		d2 = -6510615555426900571
		d3 = dW - (cy ^ d2)
		cz = dU ^ d3
		d4 = dY + cz
		K = -1
		ck = 19
		d5 = dT - (d4 ^ (cz^K)<<(uint(ck)%64))
		cA = d0 ^ d5
		d6 = dS + cA
		cl = 23
		d7 = d1 - (d6 ^ int64(uint64(cA^K)>>(uint(cl)%64)))
		cB = cy ^ d7
		cC = cB + d3
		fY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		fZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aj)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		f0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(n)%32))&f)+uint32(_consts[20])))
		f1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(o)%32))&f)+uint32(_consts[21])))
		f2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		f3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ak)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		f4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bp)>>(uint(l)%32))&f)+uint32(_consts[18])))
		f5 = *(*int64)(unsafe.Add(a, uint32(bp&d<<(uint(b)%32))+uint32(_consts[19])))
		al = cC ^ ((fY^(fZ^(f0^f1))+ai)*J - (f2 ^ (f3 ^ (f4 ^ f5))))
		bq = base.I32_wrap_i64(al)
		f6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(l)%32))&f)+uint32(_consts[18])))
		f7 = *(*int64)(unsafe.Add(a, uint32(bq&d<<(uint(b)%32))+uint32(_consts[19])))
		f8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		f9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		cD = cz - (cC ^ (cB^K)<<(uint(ck)%64))
		am = (fU^fV^fW^fX+aj)*J - (f6 ^ f7 ^ f8 ^ f9) ^ cD
		br = base.I32_wrap_i64(am)
		ga = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(n)%32))&f)+uint32(_consts[20])))
		gb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(o)%32))&f)+uint32(_consts[21])))
		gc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		gd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		L = 7
		cm = cD ^ d4
		ge = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		gf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(al)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		gg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(n)%32))&f)+uint32(_consts[20])))
		gh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bq)>>(uint(o)%32))&f)+uint32(_consts[21])))
		gi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		gj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(am)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		gk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(br)>>(uint(l)%32))&f)+uint32(_consts[18])))
		gl = *(*int64)(unsafe.Add(a, uint32(br&d<<(uint(b)%32))+uint32(_consts[19])))
		an = cm ^ ((ge^(gf^(gg^gh))+ak)*L - (gi ^ (gj ^ (gk ^ gl))))
		bs = base.I32_wrap_i64(an)
		gm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(l)%32))&f)+uint32(_consts[18])))
		gn = *(*int64)(unsafe.Add(a, uint32(bs&d<<(uint(b)%32))+uint32(_consts[19])))
		gp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		gq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		cE = cm + d5
		ao = (ga^gb^gc^gd+al)*L - (gm ^ gn ^ gp ^ gq) ^ cE
		bt = base.I32_wrap_i64(ao)
		gr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(n)%32))&f)+uint32(_consts[20])))
		gs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(o)%32))&f)+uint32(_consts[21])))
		gt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		gu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		cF = cA - (cE ^ int64(uint64(cm^K)>>(uint(cl)%64)))
		gv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		gw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(an)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		gx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(n)%32))&f)+uint32(_consts[20])))
		gy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bs)>>(uint(o)%32))&f)+uint32(_consts[21])))
		gz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		gA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ao)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		gB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bt)>>(uint(l)%32))&f)+uint32(_consts[18])))
		gC = *(*int64)(unsafe.Add(a, uint32(bt&d<<(uint(b)%32))+uint32(_consts[19])))
		ap = cF ^ ((gv^(gw^(gx^gy))+am)*L - (gz ^ (gA ^ (gB ^ gC))))
		bu = base.I32_wrap_i64(ap)
		gD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(l)%32))&f)+uint32(_consts[18])))
		gE = *(*int64)(unsafe.Add(a, uint32(bu&d<<(uint(b)%32))+uint32(_consts[19])))
		gF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		gG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		cG = cF ^ d6
		aq = (gr^gs^gt^gu+an)*L - (gD ^ gE ^ gF ^ gG) ^ cG
		bv = base.I32_wrap_i64(aq)
		gH = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(n)%32))&f)+uint32(_consts[20])))
		gI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(o)%32))&f)+uint32(_consts[21])))
		gJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		gK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		cH = cG + d7
		gL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		gM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ap)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		gN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(n)%32))&f)+uint32(_consts[20])))
		gO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bu)>>(uint(o)%32))&f)+uint32(_consts[21])))
		gP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		gQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aq)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		gR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bv)>>(uint(l)%32))&f)+uint32(_consts[18])))
		gS = *(*int64)(unsafe.Add(a, uint32(bv&d<<(uint(b)%32))+uint32(_consts[19])))
		ar = cH ^ ((gL^(gM^(gN^gO))+ao)*L - (gP ^ (gQ ^ (gR ^ gS))))
		bw = base.I32_wrap_i64(ar)
		gT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(l)%32))&f)+uint32(_consts[18])))
		gU = *(*int64)(unsafe.Add(a, uint32(bw&d<<(uint(b)%32))+uint32(_consts[19])))
		gV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		gW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		d8 = 81985529216486895
		cI = cB - (cH ^ d8)
		as = (gH^gI^gJ^gK+ap)*L - (gT ^ gU ^ gV ^ gW) ^ cI
		bx = base.I32_wrap_i64(as)
		gX = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(n)%32))&f)+uint32(_consts[20])))
		gY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(o)%32))&f)+uint32(_consts[21])))
		gZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		g0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		d9 = cC - (cI ^ d2)
		cJ = d9 ^ cD
		ea = cm + cJ
		eb = cE - (ea ^ (cJ^K)<<(uint(ck)%64))
		cK = cF ^ eb
		ec = cG + cK
		ed = cH - (ec ^ int64(uint64(cK^K)>>(uint(cl)%64)))
		cL = cI ^ ed
		cM = cL + d9
		g1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		g2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ar)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		g3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(n)%32))&f)+uint32(_consts[20])))
		g4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bw)>>(uint(o)%32))&f)+uint32(_consts[21])))
		g5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		g6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(as)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		g7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bx)>>(uint(l)%32))&f)+uint32(_consts[18])))
		g8 = *(*int64)(unsafe.Add(a, uint32(bx&d<<(uint(b)%32))+uint32(_consts[19])))
		at = cM ^ ((g1^(g2^(g3^g4))+aq)*L - (g5 ^ (g6 ^ (g7 ^ g8))))
		by = base.I32_wrap_i64(at)
		g9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(l)%32))&f)+uint32(_consts[18])))
		ha = *(*int64)(unsafe.Add(a, uint32(by&d<<(uint(b)%32))+uint32(_consts[19])))
		hb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		hc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		cN = cJ - (cM ^ (cL^K)<<(uint(ck)%64))
		au = (gX^gY^gZ^g0+ar)*L - (g9 ^ ha ^ hb ^ hc) ^ cN
		bz = base.I32_wrap_i64(au)
		hd = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(n)%32))&f)+uint32(_consts[20])))
		he = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(o)%32))&f)+uint32(_consts[21])))
		hf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		hg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		Y = 9
		cn = cN ^ ea
		hh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		hi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(at)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		hj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(n)%32))&f)+uint32(_consts[20])))
		hk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(by)>>(uint(o)%32))&f)+uint32(_consts[21])))
		hl = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		hm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(au)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		hn = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bz)>>(uint(l)%32))&f)+uint32(_consts[18])))
		ho = *(*int64)(unsafe.Add(a, uint32(bz&d<<(uint(b)%32))+uint32(_consts[19])))
		av = cn ^ ((hh^(hi^(hj^hk))+as)*Y - (hl ^ (hm ^ (hn ^ ho))))
		bA = base.I32_wrap_i64(av)
		hp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(l)%32))&f)+uint32(_consts[18])))
		hq = *(*int64)(unsafe.Add(a, uint32(bA&d<<(uint(b)%32))+uint32(_consts[19])))
		hr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		hs = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		cO = eb + cn
		aw = (hd^he^hf^hg+at)*Y - (hp ^ hq ^ hr ^ hs) ^ cO
		bB = base.I32_wrap_i64(aw)
		ht = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(n)%32))&f)+uint32(_consts[20])))
		hu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(o)%32))&f)+uint32(_consts[21])))
		hv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		hw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		cP = cK - (cO ^ int64(uint64(cn^K)>>(uint(cl)%64)))
		hx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		hy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(av)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		hz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(n)%32))&f)+uint32(_consts[20])))
		hA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bA)>>(uint(o)%32))&f)+uint32(_consts[21])))
		hB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		hC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aw)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		hD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bB)>>(uint(l)%32))&f)+uint32(_consts[18])))
		hE = *(*int64)(unsafe.Add(a, uint32(bB&d<<(uint(b)%32))+uint32(_consts[19])))
		ax = cP ^ ((hx^(hy^(hz^hA))+au)*Y - (hB ^ (hC ^ (hD ^ hE))))
		bC = base.I32_wrap_i64(ax)
		hF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(l)%32))&f)+uint32(_consts[18])))
		hG = *(*int64)(unsafe.Add(a, uint32(bC&d<<(uint(b)%32))+uint32(_consts[19])))
		hH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		hI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		cQ = cP ^ ec
		ay = (ht^hu^hv^hw+av)*Y - (hF ^ hG ^ hH ^ hI) ^ cQ
		bD = base.I32_wrap_i64(ay)
		hJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(n)%32))&f)+uint32(_consts[20])))
		hK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(o)%32))&f)+uint32(_consts[21])))
		hL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		hM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		cR = cQ + ed
		hN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		hO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ax)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		hP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(n)%32))&f)+uint32(_consts[20])))
		hQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bC)>>(uint(o)%32))&f)+uint32(_consts[21])))
		hR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		hS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ay)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		hT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bD)>>(uint(l)%32))&f)+uint32(_consts[18])))
		hU = *(*int64)(unsafe.Add(a, uint32(bD&d<<(uint(b)%32))+uint32(_consts[19])))
		az = cR ^ ((hN^(hO^(hP^hQ))+aw)*Y - (hR ^ (hS ^ (hT ^ hU))))
		bE = base.I32_wrap_i64(az)
		hV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(l)%32))&f)+uint32(_consts[18])))
		hW = *(*int64)(unsafe.Add(a, uint32(bE&d<<(uint(b)%32))+uint32(_consts[19])))
		hX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		hY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		ee = cL - (cR ^ d8)
		aA = (hJ^hK^hL^hM+ax)*Y - (hV ^ hW ^ hX ^ hY) ^ ee
		bF = base.I32_wrap_i64(aA)
		hZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(n)%32))&f)+uint32(_consts[20])))
		h0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(o)%32))&f)+uint32(_consts[21])))
		h1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		h2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		h3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(x)%64)))<<(uint(b)%32))+uint32(_consts[19])))
		h4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(az)>>(uint(w)%64)))&d<<(uint(b)%32))+uint32(_consts[18])))
		h5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(n)%32))&f)+uint32(_consts[20])))
		h6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bE)>>(uint(o)%32))&f)+uint32(_consts[21])))
		h7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(v)%64)))&d<<(uint(b)%32))+uint32(_consts[21])))
		h8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aA)>>(uint(u)%64)))&d<<(uint(b)%32))+uint32(_consts[20])))
		h9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bF)>>(uint(l)%32))&f)+uint32(_consts[18])))
		ia = *(*int64)(unsafe.Add(a, uint32(bF&d<<(uint(b)%32))+uint32(_consts[19])))
		e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
		cS = aA
		cT = ee
		ef = cQ
		eg = cN
		cU = (h3^(h4^(h5^h6))+ay)*Y - (h7 ^ (h8 ^ (h9 ^ ia)))
		eh = cM
		ei = cO
		ej = cn
		ek = cP
		el = cR
		em = hZ ^ h0 ^ h1 ^ h2 + az
		dP = e1 & 1
		for {
			C--
			if C < 0 {
				C = base.StepsOut(m, C)
			}
			en = em * 9
			if dP&1 != 0 {
				eo = eh - (cT ^ -6510615555426900571)
				cV = eo ^ eg
				ep = ej + cV
				co = -1
				eq = 19
				er = ei - (ep ^ (cV^co)<<(uint(eq)%64))
				cW = er ^ ek
				es = cW + ef
				et = 23
				eu = el - (es ^ int64(uint64(cW^co)>>(uint(et)%64)))
				cX = cT ^ eu
				cY = cX + eo
				aB = cU ^ cY
				bG = base.I32_wrap_i64(aB)
				D = 13
				p = 2040
				ib = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(D)%32))&p)+uint32(_consts[18])))
				j = 255
				h = 3
				ic = *(*int64)(unsafe.Add(a, uint32(bG&j<<(uint(h)%32))+uint32(_consts[19])))
				N = 32
				id = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
				O = 48
				ie = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
				cZ = cV - (cY ^ (cX^co)<<(uint(eq)%64))
				aC = en - (ib ^ ic ^ id ^ ie) ^ cZ
				bH = base.I32_wrap_i64(aC)
				E = 21
				ig = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(E)%32))&p)+uint32(_consts[20])))
				F = 5
				ih = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(F)%32))&p)+uint32(_consts[21])))
				P = 40
				ii = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
				Q = 56
				ij = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
				Z = 9
				cp = cZ ^ ep
				ik = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
				il = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aB)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
				im = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(E)%32))&p)+uint32(_consts[20])))
				in = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(F)%32))&p)+uint32(_consts[21])))
				io = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
				ip = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aC)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
				iq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bH)>>(uint(D)%32))&p)+uint32(_consts[18])))
				ir = *(*int64)(unsafe.Add(a, uint32(bH&j<<(uint(h)%32))+uint32(_consts[19])))
				aD = cp ^ ((ik^(il^(im^in))+cS)*Z - (io ^ (ip ^ (iq ^ ir))))
				bI = base.I32_wrap_i64(aD)
				is = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(D)%32))&p)+uint32(_consts[18])))
				it = *(*int64)(unsafe.Add(a, uint32(bI&j<<(uint(h)%32))+uint32(_consts[19])))
				iu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
				iv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
				c0 = cp + er
				aE = (ig^ih^ii^ij+aB)*Z - (is ^ it ^ iu ^ iv) ^ c0
				bJ = base.I32_wrap_i64(aE)
				iw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(E)%32))&p)+uint32(_consts[20])))
				ix = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(F)%32))&p)+uint32(_consts[21])))
				iy = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
				iz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
				c1 = cW - (c0 ^ int64(uint64(cp^co)>>(uint(et)%64)))
				iA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
				iB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aD)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
				iC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(E)%32))&p)+uint32(_consts[20])))
				iD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bI)>>(uint(F)%32))&p)+uint32(_consts[21])))
				iE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
				iF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aE)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
				iG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(D)%32))&p)+uint32(_consts[18])))
				iH = *(*int64)(unsafe.Add(a, uint32(bJ&j<<(uint(h)%32))+uint32(_consts[19])))
				aF = c1 ^ ((iA^(iB^(iC^iD))+aC)*Z - (iE ^ (iF ^ (iG ^ iH))))
				bK = base.I32_wrap_i64(aF)
				iI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(D)%32))&p)+uint32(_consts[18])))
				iJ = *(*int64)(unsafe.Add(a, uint32(bK&j<<(uint(h)%32))+uint32(_consts[19])))
				iK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
				iL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
				c2 = es ^ c1
				aG = (iw^ix^iy^iz+aD)*Z - (iI ^ iJ ^ iK ^ iL) ^ c2
				bL = base.I32_wrap_i64(aG)
				iM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(E)%32))&p)+uint32(_consts[20])))
				iN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(F)%32))&p)+uint32(_consts[21])))
				iO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
				iP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
				c3 = c2 + eu
				iQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
				iR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aF)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
				iS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(E)%32))&p)+uint32(_consts[20])))
				iT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(F)%32))&p)+uint32(_consts[21])))
				iU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
				iV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aG)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
				iW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bL)>>(uint(D)%32))&p)+uint32(_consts[18])))
				iX = *(*int64)(unsafe.Add(a, uint32(bL&j<<(uint(h)%32))+uint32(_consts[19])))
				aH = c3 ^ ((iQ^(iR^(iS^iT))+aE)*Z - (iU ^ (iV ^ (iW ^ iX))))
				bM = base.I32_wrap_i64(aH)
				iY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(D)%32))&p)+uint32(_consts[18])))
				iZ = *(*int64)(unsafe.Add(a, uint32(bM&j<<(uint(h)%32))+uint32(_consts[19])))
				i0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
				i1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
				ev = cX - (c3 ^ 81985529216486895)
				aI = (iM^iN^iO^iP+aF)*Z - (iY ^ iZ ^ i0 ^ i1) ^ ev
				bN = base.I32_wrap_i64(aI)
				i2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(E)%32))&p)+uint32(_consts[20])))
				i3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(F)%32))&p)+uint32(_consts[21])))
				i4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
				i5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
				i6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(Q)%64)))<<(uint(h)%32))+uint32(_consts[19])))
				i7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aH)>>(uint(P)%64)))&j<<(uint(h)%32))+uint32(_consts[18])))
				i8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(E)%32))&p)+uint32(_consts[20])))
				i9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bM)>>(uint(F)%32))&p)+uint32(_consts[21])))
				ja = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(O)%64)))&j<<(uint(h)%32))+uint32(_consts[21])))
				jb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aI)>>(uint(N)%64)))&j<<(uint(h)%32))+uint32(_consts[20])))
				jc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bN)>>(uint(D)%32))&p)+uint32(_consts[18])))
				jd = *(*int64)(unsafe.Add(a, uint32(bN&j<<(uint(h)%32))+uint32(_consts[19])))
				cS = aI
				cT = ev
				ef = c2
				eg = cZ
				cU = (i6^(i7^(i8^i9))+aG)*Z - (ja ^ (jb ^ (jc ^ jd)))
				eh = cY
				ei = c0
				ej = cp
				ek = c1
				el = c3
				em = i2 ^ i3 ^ i4 ^ i5 + aH
				dP = 0
				continue
			}
			break
			break
		}
		base.MemoryFill(m, bh, int32(0), int32(56))
		aa = 0
		c4 = aa
		c5 = aa
		c6 = aa
		c7 = aa
		c8 = aa
		c9 = aa
		da = en ^ dV
		db = cU + dX
		dc = cS - dZ
		dd = aa
	} else {
		dQ = 56 - bf
		if dQ != 0 {
			base.MemoryFill(m, dN, int32(0), dQ)
		} else {
		}
		je = *(*int64)(unsafe.Add(a, uint32(l0)+72))
		jf = *(*int64)(unsafe.Add(a, uint32(l0)+64))
		jg = *(*int64)(unsafe.Add(a, uint32(l0)+56))
		jh = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		ji = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		jj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		jk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		jl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		jm = *(*int64)(unsafe.Add(a, uint32(l0)))
		jn = *(*int64)(unsafe.Add(a, uint32(l0)+80))
		c4 = ji
		c5 = jf
		c6 = je
		c7 = jg
		c8 = jh
		c9 = jj
		da = jm
		db = jk
		dc = jl
		dd = jn
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = bg
	aJ = c9 ^ db
	bO = base.I32_wrap_i64(aJ)
	q = 13
	g = 2040
	jo = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(q)%32))&g)+uint32(_consts[18])))
	e = 255
	c = 3
	jp = *(*int64)(unsafe.Add(a, uint32(bO&e<<(uint(c)%32))+uint32(_consts[19])))
	y = 32
	jq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	z = 48
	jr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	aK = da - (jo ^ jp ^ jq ^ jr) ^ c4
	bP = base.I32_wrap_i64(aK)
	r = 21
	js = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(r)%32))&g)+uint32(_consts[20])))
	s = 5
	jt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(s)%32))&g)+uint32(_consts[21])))
	A = 40
	ju = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	B = 56
	jv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	R = 5
	jw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	jx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aJ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	jy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(r)%32))&g)+uint32(_consts[20])))
	jz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bO)>>(uint(s)%32))&g)+uint32(_consts[21])))
	jA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	jB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aK)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	jC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bP)>>(uint(q)%32))&g)+uint32(_consts[18])))
	jD = *(*int64)(unsafe.Add(a, uint32(bP&e<<(uint(c)%32))+uint32(_consts[19])))
	aL = (jw^(jx^(jy^jz))+dc)*R - (jA ^ (jB ^ (jC ^ jD))) ^ c8
	bQ = base.I32_wrap_i64(aL)
	jE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(q)%32))&g)+uint32(_consts[18])))
	jF = *(*int64)(unsafe.Add(a, uint32(bQ&e<<(uint(c)%32))+uint32(_consts[19])))
	jG = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	jH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	aM = (js^jt^ju^jv+aJ)*R - (jE ^ jF ^ jG ^ jH) ^ c7
	bR = base.I32_wrap_i64(aM)
	jI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(r)%32))&g)+uint32(_consts[20])))
	jJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(s)%32))&g)+uint32(_consts[21])))
	jK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	jL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	jM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	jN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aL)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	jO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(r)%32))&g)+uint32(_consts[20])))
	jP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bQ)>>(uint(s)%32))&g)+uint32(_consts[21])))
	jQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	jR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aM)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	jS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bR)>>(uint(q)%32))&g)+uint32(_consts[18])))
	jT = *(*int64)(unsafe.Add(a, uint32(bR&e<<(uint(c)%32))+uint32(_consts[19])))
	aN = (jM^(jN^(jO^jP))+aK)*R - (jQ ^ (jR ^ (jS ^ jT))) ^ c5
	bS = base.I32_wrap_i64(aN)
	jU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(q)%32))&g)+uint32(_consts[18])))
	jV = *(*int64)(unsafe.Add(a, uint32(bS&e<<(uint(c)%32))+uint32(_consts[19])))
	jW = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	jX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	aO = (jI^jJ^jK^jL+aL)*R - (jU ^ jV ^ jW ^ jX) ^ c6
	bT = base.I32_wrap_i64(aO)
	jY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(r)%32))&g)+uint32(_consts[20])))
	jZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(s)%32))&g)+uint32(_consts[21])))
	j0 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	j1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	j2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	j3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aN)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	j4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(r)%32))&g)+uint32(_consts[20])))
	j5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bS)>>(uint(s)%32))&g)+uint32(_consts[21])))
	j6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	j7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aO)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	j8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bT)>>(uint(q)%32))&g)+uint32(_consts[18])))
	j9 = *(*int64)(unsafe.Add(a, uint32(bT&e<<(uint(c)%32))+uint32(_consts[19])))
	aP = (j2^(j3^(j4^j5))+aM)*R - (j6 ^ (j7 ^ (j8 ^ j9))) ^ dd
	bU = base.I32_wrap_i64(aP)
	ka = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(q)%32))&g)+uint32(_consts[18])))
	kb = *(*int64)(unsafe.Add(a, uint32(bU&e<<(uint(c)%32))+uint32(_consts[19])))
	kc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	kd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	aQ = (jY^jZ^j0^j1+aN)*R - (ka ^ kb ^ kc ^ kd) ^ bg
	bV = base.I32_wrap_i64(aQ)
	ke = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(r)%32))&g)+uint32(_consts[20])))
	kf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(s)%32))&g)+uint32(_consts[21])))
	kg = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	kh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	ew = -6510615555426900571
	ex = c9 - (bg ^ ew)
	de = c4 ^ ex
	ey = c8 + de
	S = -1
	cq = 19
	ez = c7 - (ey ^ (de^S)<<(uint(cq)%64))
	df = c5 ^ ez
	eA = c6 + df
	cr = 23
	eB = dd - (eA ^ int64(uint64(df^S)>>(uint(cr)%64)))
	dg = bg ^ eB
	dh = dg + ex
	ki = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	kj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aP)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	kk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(r)%32))&g)+uint32(_consts[20])))
	kl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bU)>>(uint(s)%32))&g)+uint32(_consts[21])))
	km = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	kn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aQ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	ko = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bV)>>(uint(q)%32))&g)+uint32(_consts[18])))
	kp = *(*int64)(unsafe.Add(a, uint32(bV&e<<(uint(c)%32))+uint32(_consts[19])))
	aR = dh ^ ((ki^(kj^(kk^kl))+aO)*R - (km ^ (kn ^ (ko ^ kp))))
	bW = base.I32_wrap_i64(aR)
	kq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(q)%32))&g)+uint32(_consts[18])))
	kr = *(*int64)(unsafe.Add(a, uint32(bW&e<<(uint(c)%32))+uint32(_consts[19])))
	ks = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	kt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	di = de - (dh ^ (dg^S)<<(uint(cq)%64))
	aS = (ke^kf^kg^kh+aP)*R - (kq ^ kr ^ ks ^ kt) ^ di
	bX = base.I32_wrap_i64(aS)
	ku = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(r)%32))&g)+uint32(_consts[20])))
	kv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(s)%32))&g)+uint32(_consts[21])))
	kw = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	kx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	T = 7
	cs = di ^ ey
	ky = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	kz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aR)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	kA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(r)%32))&g)+uint32(_consts[20])))
	kB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bW)>>(uint(s)%32))&g)+uint32(_consts[21])))
	kC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	kD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aS)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	kE = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bX)>>(uint(q)%32))&g)+uint32(_consts[18])))
	kF = *(*int64)(unsafe.Add(a, uint32(bX&e<<(uint(c)%32))+uint32(_consts[19])))
	aT = cs ^ ((ky^(kz^(kA^kB))+aQ)*T - (kC ^ (kD ^ (kE ^ kF))))
	bY = base.I32_wrap_i64(aT)
	kG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(q)%32))&g)+uint32(_consts[18])))
	kH = *(*int64)(unsafe.Add(a, uint32(bY&e<<(uint(c)%32))+uint32(_consts[19])))
	kI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	kJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	dj = cs + ez
	aU = (ku^kv^kw^kx+aR)*T - (kG ^ kH ^ kI ^ kJ) ^ dj
	bZ = base.I32_wrap_i64(aU)
	kK = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(r)%32))&g)+uint32(_consts[20])))
	kL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(s)%32))&g)+uint32(_consts[21])))
	kM = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	kN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	dk = df - (dj ^ int64(uint64(cs^S)>>(uint(cr)%64)))
	kO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	kP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aT)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	kQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(r)%32))&g)+uint32(_consts[20])))
	kR = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bY)>>(uint(s)%32))&g)+uint32(_consts[21])))
	kS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	kT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aU)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	kU = *(*int64)(unsafe.Add(a, uint32(int32(uint32(bZ)>>(uint(q)%32))&g)+uint32(_consts[18])))
	kV = *(*int64)(unsafe.Add(a, uint32(bZ&e<<(uint(c)%32))+uint32(_consts[19])))
	aV = dk ^ ((kO^(kP^(kQ^kR))+aS)*T - (kS ^ (kT ^ (kU ^ kV))))
	b0 = base.I32_wrap_i64(aV)
	kW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(q)%32))&g)+uint32(_consts[18])))
	kX = *(*int64)(unsafe.Add(a, uint32(b0&e<<(uint(c)%32))+uint32(_consts[19])))
	kY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	kZ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	dl = dk ^ eA
	aW = (kK^kL^kM^kN+aT)*T - (kW ^ kX ^ kY ^ kZ) ^ dl
	b1 = base.I32_wrap_i64(aW)
	k0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(r)%32))&g)+uint32(_consts[20])))
	k1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(s)%32))&g)+uint32(_consts[21])))
	k2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	k3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	dm = dl + eB
	k4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	k5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aV)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	k6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(r)%32))&g)+uint32(_consts[20])))
	k7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b0)>>(uint(s)%32))&g)+uint32(_consts[21])))
	k8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	k9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aW)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	la = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b1)>>(uint(q)%32))&g)+uint32(_consts[18])))
	lb = *(*int64)(unsafe.Add(a, uint32(b1&e<<(uint(c)%32))+uint32(_consts[19])))
	aX = dm ^ ((k4^(k5^(k6^k7))+aU)*T - (k8 ^ (k9 ^ (la ^ lb))))
	b2 = base.I32_wrap_i64(aX)
	lc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(q)%32))&g)+uint32(_consts[18])))
	ld = *(*int64)(unsafe.Add(a, uint32(b2&e<<(uint(c)%32))+uint32(_consts[19])))
	le = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	lf = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	eC = 81985529216486895
	dn = dg - (dm ^ eC)
	aY = (k0^k1^k2^k3+aV)*T - (lc ^ ld ^ le ^ lf) ^ dn
	b3 = base.I32_wrap_i64(aY)
	lg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(r)%32))&g)+uint32(_consts[20])))
	lh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(s)%32))&g)+uint32(_consts[21])))
	li = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	lj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	eD = dh - (dn ^ ew)
	do = eD ^ di
	eE = cs + do
	eF = dj - (eE ^ (do^S)<<(uint(cq)%64))
	dp = dk ^ eF
	eG = dl + dp
	eH = dm - (eG ^ int64(uint64(dp^S)>>(uint(cr)%64)))
	dq = dn ^ eH
	dr = dq + eD
	lk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	ll = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aX)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	lm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(r)%32))&g)+uint32(_consts[20])))
	ln = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b2)>>(uint(s)%32))&g)+uint32(_consts[21])))
	lo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	lp = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aY)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	lq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b3)>>(uint(q)%32))&g)+uint32(_consts[18])))
	lr = *(*int64)(unsafe.Add(a, uint32(b3&e<<(uint(c)%32))+uint32(_consts[19])))
	aZ = dr ^ ((lk^(ll^(lm^ln))+aW)*T - (lo ^ (lp ^ (lq ^ lr))))
	b4 = base.I32_wrap_i64(aZ)
	ls = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(q)%32))&g)+uint32(_consts[18])))
	lt = *(*int64)(unsafe.Add(a, uint32(b4&e<<(uint(c)%32))+uint32(_consts[19])))
	lu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	lv = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	ds = do - (dr ^ (dq^S)<<(uint(cq)%64))
	a0 = (lg^lh^li^lj+aX)*T - (ls ^ lt ^ lu ^ lv) ^ ds
	b5 = base.I32_wrap_i64(a0)
	lw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(r)%32))&g)+uint32(_consts[20])))
	lx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(s)%32))&g)+uint32(_consts[21])))
	ly = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	lz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	ab = 9
	ct = ds ^ eE
	lA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	lB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(aZ)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	lC = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(r)%32))&g)+uint32(_consts[20])))
	lD = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b4)>>(uint(s)%32))&g)+uint32(_consts[21])))
	lE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	lF = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a0)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	lG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b5)>>(uint(q)%32))&g)+uint32(_consts[18])))
	lH = *(*int64)(unsafe.Add(a, uint32(b5&e<<(uint(c)%32))+uint32(_consts[19])))
	a1 = ct ^ ((lA^(lB^(lC^lD))+aY)*ab - (lE ^ (lF ^ (lG ^ lH))))
	b6 = base.I32_wrap_i64(a1)
	lI = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(q)%32))&g)+uint32(_consts[18])))
	lJ = *(*int64)(unsafe.Add(a, uint32(b6&e<<(uint(c)%32))+uint32(_consts[19])))
	lK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	lL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	dt = eF + ct
	a2 = (lw^lx^ly^lz+aZ)*ab - (lI ^ lJ ^ lK ^ lL) ^ dt
	b7 = base.I32_wrap_i64(a2)
	lM = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(r)%32))&g)+uint32(_consts[20])))
	lN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(s)%32))&g)+uint32(_consts[21])))
	lO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	lP = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	du = dp - (dt ^ int64(uint64(ct^S)>>(uint(cr)%64)))
	lQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	lR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a1)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	lS = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(r)%32))&g)+uint32(_consts[20])))
	lT = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b6)>>(uint(s)%32))&g)+uint32(_consts[21])))
	lU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	lV = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a2)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	lW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b7)>>(uint(q)%32))&g)+uint32(_consts[18])))
	lX = *(*int64)(unsafe.Add(a, uint32(b7&e<<(uint(c)%32))+uint32(_consts[19])))
	a3 = du ^ ((lQ^(lR^(lS^lT))+a0)*ab - (lU ^ (lV ^ (lW ^ lX))))
	b8 = base.I32_wrap_i64(a3)
	lY = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(q)%32))&g)+uint32(_consts[18])))
	lZ = *(*int64)(unsafe.Add(a, uint32(b8&e<<(uint(c)%32))+uint32(_consts[19])))
	l1 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	l2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	dv = du ^ eG
	a4 = (lM^lN^lO^lP+a1)*ab - (lY ^ lZ ^ l1 ^ l2) ^ dv
	b9 = base.I32_wrap_i64(a4)
	l3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(r)%32))&g)+uint32(_consts[20])))
	l4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(s)%32))&g)+uint32(_consts[21])))
	l5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	l6 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	dw = dv + eH
	l7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	l8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a3)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	l9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(r)%32))&g)+uint32(_consts[20])))
	ma = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b8)>>(uint(s)%32))&g)+uint32(_consts[21])))
	mb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	mc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a4)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	md = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b9)>>(uint(q)%32))&g)+uint32(_consts[18])))
	me = *(*int64)(unsafe.Add(a, uint32(b9&e<<(uint(c)%32))+uint32(_consts[19])))
	a5 = dw ^ ((l7^(l8^(l9^ma))+a2)*ab - (mb ^ (mc ^ (md ^ me))))
	ca = base.I32_wrap_i64(a5)
	mf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(q)%32))&g)+uint32(_consts[18])))
	mg = *(*int64)(unsafe.Add(a, uint32(ca&e<<(uint(c)%32))+uint32(_consts[19])))
	mh = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	mi = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	eI = dq - (dw ^ eC)
	a6 = (l3^l4^l5^l6+a3)*ab - (mf ^ mg ^ mh ^ mi) ^ eI
	cb = base.I32_wrap_i64(a6)
	mj = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(r)%32))&g)+uint32(_consts[20])))
	mk = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(s)%32))&g)+uint32(_consts[21])))
	ml = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	mm = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	mn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(B)%64)))<<(uint(c)%32))+uint32(_consts[19])))
	mo = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a5)>>(uint(A)%64)))&e<<(uint(c)%32))+uint32(_consts[18])))
	mp = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(r)%32))&g)+uint32(_consts[20])))
	mq = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ca)>>(uint(s)%32))&g)+uint32(_consts[21])))
	mr = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(z)%64)))&e<<(uint(c)%32))+uint32(_consts[21])))
	ms = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a6)>>(uint(y)%64)))&e<<(uint(c)%32))+uint32(_consts[20])))
	mt = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cb)>>(uint(q)%32))&g)+uint32(_consts[18])))
	mu = *(*int64)(unsafe.Add(a, uint32(cb&e<<(uint(c)%32))+uint32(_consts[19])))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	dx = a6
	dy = eI
	eJ = dv
	eK = ds
	dz = (mn^(mo^(mp^mq))+a4)*ab - (mr ^ (ms ^ (mt ^ mu)))
	eL = dr
	eM = dt
	eN = ct
	eO = du
	eP = dw
	eQ = mj ^ mk ^ ml ^ mm + a5
	dR = e2 & 1
	for {
		C--
		if C < 0 {
			C = base.StepsOut(m, C)
		}
		eR = eQ * 9
		if dR&1 != 0 {
			eS = eL - (dy ^ -6510615555426900571)
			dA = eS ^ eK
			eT = eN + dA
			cu = -1
			eU = 19
			eV = eM - (eT ^ (dA^cu)<<(uint(eU)%64))
			dB = eV ^ eO
			eW = dB + eJ
			eX = 23
			eY = eP - (eW ^ int64(uint64(dB^cu)>>(uint(eX)%64)))
			dC = dy ^ eY
			dD = dC + eS
			a7 = dz ^ dD
			cc = base.I32_wrap_i64(a7)
			G = 13
			t = 2040
			mv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(G)%32))&t)+uint32(_consts[18])))
			k = 255
			i = 3
			mw = *(*int64)(unsafe.Add(a, uint32(cc&k<<(uint(i)%32))+uint32(_consts[19])))
			U = 32
			mx = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
			V = 48
			my = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
			dE = dA - (dD ^ (dC^cu)<<(uint(eU)%64))
			a8 = eR - (mv ^ mw ^ mx ^ my) ^ dE
			cd = base.I32_wrap_i64(a8)
			H = 21
			mz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(H)%32))&t)+uint32(_consts[20])))
			I = 5
			mA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(I)%32))&t)+uint32(_consts[21])))
			W = 40
			mB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
			X = 56
			mC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
			ac = 9
			cv = dE ^ eT
			mD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
			mE = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a7)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
			mF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(H)%32))&t)+uint32(_consts[20])))
			mG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cc)>>(uint(I)%32))&t)+uint32(_consts[21])))
			mH = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
			mI = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a8)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
			mJ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cd)>>(uint(G)%32))&t)+uint32(_consts[18])))
			mK = *(*int64)(unsafe.Add(a, uint32(cd&k<<(uint(i)%32))+uint32(_consts[19])))
			a9 = cv ^ ((mD^(mE^(mF^mG))+dx)*ac - (mH ^ (mI ^ (mJ ^ mK))))
			ce = base.I32_wrap_i64(a9)
			mL = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(G)%32))&t)+uint32(_consts[18])))
			mM = *(*int64)(unsafe.Add(a, uint32(ce&k<<(uint(i)%32))+uint32(_consts[19])))
			mN = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
			mO = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
			dF = cv + eV
			ba = (mz^mA^mB^mC+a7)*ac - (mL ^ mM ^ mN ^ mO) ^ dF
			cf = base.I32_wrap_i64(ba)
			mP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(H)%32))&t)+uint32(_consts[20])))
			mQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(I)%32))&t)+uint32(_consts[21])))
			mR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
			mS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
			dG = dB - (dF ^ int64(uint64(cv^cu)>>(uint(eX)%64)))
			mT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
			mU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(a9)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
			mV = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(H)%32))&t)+uint32(_consts[20])))
			mW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ce)>>(uint(I)%32))&t)+uint32(_consts[21])))
			mX = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
			mY = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ba)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
			mZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cf)>>(uint(G)%32))&t)+uint32(_consts[18])))
			m0 = *(*int64)(unsafe.Add(a, uint32(cf&k<<(uint(i)%32))+uint32(_consts[19])))
			bb = dG ^ ((mT^(mU^(mV^mW))+a8)*ac - (mX ^ (mY ^ (mZ ^ m0))))
			cg = base.I32_wrap_i64(bb)
			m1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(G)%32))&t)+uint32(_consts[18])))
			m2 = *(*int64)(unsafe.Add(a, uint32(cg&k<<(uint(i)%32))+uint32(_consts[19])))
			m3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
			m4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
			dH = eW ^ dG
			bc = (mP^mQ^mR^mS+a9)*ac - (m1 ^ m2 ^ m3 ^ m4) ^ dH
			ch = base.I32_wrap_i64(bc)
			m5 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(H)%32))&t)+uint32(_consts[20])))
			m6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(I)%32))&t)+uint32(_consts[21])))
			m7 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
			m8 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
			dI = dH + eY
			m9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
			na = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bb)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
			nb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(H)%32))&t)+uint32(_consts[20])))
			nc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cg)>>(uint(I)%32))&t)+uint32(_consts[21])))
			nd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
			ne = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bc)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
			nf = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ch)>>(uint(G)%32))&t)+uint32(_consts[18])))
			ng = *(*int64)(unsafe.Add(a, uint32(ch&k<<(uint(i)%32))+uint32(_consts[19])))
			bd = dI ^ ((m9^(na^(nb^nc))+ba)*ac - (nd ^ (ne ^ (nf ^ ng))))
			ci = base.I32_wrap_i64(bd)
			nh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(G)%32))&t)+uint32(_consts[18])))
			ni = *(*int64)(unsafe.Add(a, uint32(ci&k<<(uint(i)%32))+uint32(_consts[19])))
			nj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
			nk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
			eZ = dC - (dI ^ 81985529216486895)
			be = (m5^m6^m7^m8+bb)*ac - (nh ^ ni ^ nj ^ nk) ^ eZ
			cj = base.I32_wrap_i64(be)
			nl = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(H)%32))&t)+uint32(_consts[20])))
			nm = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(I)%32))&t)+uint32(_consts[21])))
			nn = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
			no = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
			np = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(X)%64)))<<(uint(i)%32))+uint32(_consts[19])))
			nq = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bd)>>(uint(W)%64)))&k<<(uint(i)%32))+uint32(_consts[18])))
			nr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(H)%32))&t)+uint32(_consts[20])))
			ns = *(*int64)(unsafe.Add(a, uint32(int32(uint32(ci)>>(uint(I)%32))&t)+uint32(_consts[21])))
			nt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(V)%64)))&k<<(uint(i)%32))+uint32(_consts[21])))
			nu = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(be)>>(uint(U)%64)))&k<<(uint(i)%32))+uint32(_consts[20])))
			nv = *(*int64)(unsafe.Add(a, uint32(int32(uint32(cj)>>(uint(G)%32))&t)+uint32(_consts[18])))
			nw = *(*int64)(unsafe.Add(a, uint32(cj&k<<(uint(i)%32))+uint32(_consts[19])))
			dx = be
			dy = eZ
			eJ = dH
			eK = dE
			dz = (np^(nq^(nr^ns))+bc)*ac - (nt ^ (nu ^ (nv ^ nw)))
			eL = dD
			eM = dF
			eN = cv
			eO = dG
			eP = dI
			eQ = nl ^ nm ^ nn ^ no + bd
			dR = 0
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dz + db
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dx - dc
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR ^ da
	m.StepsLeft = C
	return
}
func Fn20290(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dK, g1, V, dL, dM, b, B, aN, n, y, K, z, am, u, L, cr int32
	var dN, dO, an, W, cs, ct, g2, dP, cu, cv, dQ, dR, s, C, D, X int32
	var Y, g3, dS, g4, cw, d, cx, aO, i, dT, g5, aP, ao, g6, g7, g8 int32
	var g9, cy, aQ, ha, hb, hc, cz, aR, hd, aS, he, cA, cB, cC, dU, cD int32
	var cE, cF, cG, dV, ap, aT, dW, aU, cH, dX, Z, cI, dY, hf, aV, hg int32
	var cJ, hh, cK, hi, hj, hk, aW, hl, cL, hm, aX, dZ, hn, d0, d1, d2 int32
	var cM, cN, aY, cO, cP, aq, cQ, cR, d3, d4, ho, hp, ar, aZ, d5, hq int32
	var as, hr, aa, cS, E, A, F, cT, cU, d6, a0, d7, hs, d8, a1, ht int32
	var d9, ea, ab, cV, hu, eb, ec, ed, ee, ef, cW, a2, cX, cY, eg, eh int32
	var cZ, ei, ej, ek, el, em, en, hv, eo, ep, hw, hx, hy, at, au, hz int32
	var eq, hA, c0, q, er, e, o, es, hB, hC, hD, ac, hE, av, hF, aw int32
	var hG, et, hH, ad, hI, eu, c1, ev, hJ, c2, hK, ew, p, v, c3, hL int32
	var a3, hM, a4, hN, ex, hO, ax, hP, a5, hQ, a6, ey, hR, a7, N, a8 int32
	var ae, a9, ba, ez, hS, eA, hT, bb, ay, eB, hU, c4, eC, G, eD, eE int32
	var az, bc, bd, be, bf, bg, bh, eF, hV, eG, hW, hX, hY, c5, bi, bj int32
	var eH, hZ, O, bk, H, eI, eJ, eK, eL, eM, eN, eO, bl, c6, g, eP int32
	var aA, eQ, h0, eR, bm, h1, h2, h3, w, P, bn, af, bo, bp, h4, h5 int32
	var eS, bq, h6, h7, eT, eU, eV, h8, eW, br, h9, ia, eX, eY, ib, eZ int32
	var ic, e0, bs, ag, bt, bu, bv, bw, c7, id, e1, bx, ie, ig, e2, c8 int32
	var ih, e3, e4, e5, ii, e6, ij, e7, ik, il, im, c9, by, bz, e8, e9 int32
	var in, da, db, bA, dc, dd, de, aB, fa, fb, df, io, fc, bB, ip, iq int32
	var fd, bC, fe, ff, ir, fg, dg, dh, is, fh, it, fi, iu, fj, iv, fk int32
	var bD, iw, ix, iy, Q, R, fl, fm, iz, di, ah, iA, f, r, fn, fo int32
	var fp, bE, iB, iC, t, dj, bF, iD, dk, iE, dl, iF, bG, iG, x, S int32
	var bH, bI, iH, bJ, fq, iI, ai, bK, bL, iJ, iK, fr, bM, iL, iM, fs int32
	var ft, fu, iN, fv, bN, iO, iP, fw, fx, iQ, fy, iR, fz, bO, aC, fA int32
	var iS, dm, fB, bP, aj, bQ, bR, bS, bT, dn, iT, fC, bU, iU, iV, fD int32
	var do, iW, fE, fF, fG, iX, fH, iY, fI, iZ, i0, i1, dp, bV, bW, fJ int32
	var fK, i2, dq, dr, bX, ds, dt, du, aD, fL, fM, dv, i3, fN, bY, i4 int32
	var i5, fO, bZ, fP, fQ, i6, fR, dw, dx, i7, fS, i8, fT, i9, fU, b0 int32
	var I, ja, jb, fV, b1, jc, jd, je, fW, dy, jf, fX, jg, fY, jh, fZ int32
	var ji, f0, b2, jj, jk, jl, T, U, f1, f2, jm, dz, ak, jn, jo, l int32
	var jp, jq, jr, js, jt, f3, ju, f4, jv, jw, J, f5, jx, aE, b3, b4 int32
	var jy, f6, aF, aG, aH, aI, aJ, aK, aL, dA, dB, dC, dD, jz, h, b5 int32
	var k, j, b6, b7, f7, f8, dE, f9, b8, al, ga, gb, gc, gd, jA, ge int32
	var jB, gf, gg, gh, gi, jC, jD, jE, jF, gj, jG, jH, jI, gk, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, gl, jS, jT, jU, jV, jW, jX, jY, gm int32
	var gn, gp, gq, jZ, j0, j1, j2, gr, j3, j4, gs, j5, j6, j7, j8, j9 int32
	var ka, kb, kc, gt, kd, ke, kf, kg, kh, ki, kj, gu, gv, kk, dF, dG int32
	var gw, gx, gy, kl, dH, km, gz, kn, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, ko, b9, ca, cb, cc, cd, aM, ce, gN, cf, kp int32
	var kq, gO, kr, gP, gQ, gR, gS, gT, gU, cg, ch, ci, cj, ck, cl, cm int32
	var cn, dI, co, gV, cp, gW, gX, ks, gY, kt, dJ, cq, ku, kv, kw int32
	var gZ, g0, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int64
	var kK float64
	dK = 0
	gZ = 0
	g1 = m.G0
	V = g1 - 3440
	m.G0 = V
	*(*int64)(unsafe.Add(a, uint32(V)+3432)) = gZ
	*(*int64)(unsafe.Add(a, uint32(V)+3424)) = gZ
	dL = V + 16
	dM = V + 3216
	b = l0
	B = -2
	aN = dL
	n = V
	y = dK
	K = dM
	z = dM
	am = 200
	u = l0 + 40
	L = dK
	cr = dL
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(y)
	if uint32(z+am-1) <= uint32(K) {
		goto bj
	}
	s = aN
	C = K
	D = z
	X = am
	Y = cr
bk:
	if y == 16 {
		gP = B
		gQ = s
		gR = n
		gS = C
		gT = D
		gU = L
		goto am
	}
	g0 = int64(1) << (uint(base.I64_extend_i32_u(y)) % 64)
	if g0&771450936318 != 0 {
		aF = b
		aG = B
		aH = s
		aI = n
		aJ = y
		aK = C
		aL = D
		dA = X
		dB = u
		dC = L
		dD = Y
		goto N
	}
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(y)+uint32(_consts[22]))))
	if B != -2 {
		J = B
		goto O
	}
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = g4
	cx = dS
	aO = dS
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if cw <= 1 {
		goto bl
	}
	if cw != 2 {
		eL = d
		goto ao
	}
	eM = d
bm:
	eN = eM
	eO = 1
bn:
	bl = eN
	c6 = eO
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if c6 == 0 {
		goto bo
	}
	f = bl
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(r) <= 223 {
		goto bp
	}
	if uint32(r) <= 239 {
		goto bq
	}
	if r == 240 {
		goto br
	}
	if uint32(r) < 244 {
		goto bs
	}
	if r != 244 {
		goto aq
	}
	bF = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	iD = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -112 <= iD {
		I = bF
		goto k
	}
	bJ = bF
ar:
	fq = f + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = fq
	iI = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if -64 <= iI {
		b0 = bJ
		goto P
	}
	bO = bJ
	aC = fq
Q:
	fA = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	iS = int32(*(*int8)(unsafe.Add(a, uint32(aC)+1)))
	if -64 <= iS {
		b0 = bO
		goto P
	}
	dm = fA
as:
	fB = dm + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	f = fB
	goto F
at:
	if co != -2 {
		goto bt
	}
bu:
	dJ = gV - dI<<4
	cq = gW - dI
bv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cn != cq {
		goto bw
	}
	if cp+3216 != cn {
		goto bx
	}
by:
	m.G0 = cp + 3440
	m.StepsLeft = c
	return gX
G:
	cn = cl
	dI = cg
	co = ch
	gV = ci
	cp = cj
	gW = ck
	gX = cm
	goto at
am:
	cg = 0
	ch = gP
	ci = gQ
	cj = gR
	ck = gS
	cl = gT
	cm = gU
	goto G
H:
	ce = ca
	gN = cc
	cf = cd
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cf == aM {
		goto bA
	}
	kp = int32(*(*int8)(unsafe.Add(a, uint32(gN)+uint32(_consts[23]))))
	m.StepsLeft = c - 1
	Fn20293(m, kp, ce)
	a = m.M
	c = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto d
	}
	gO = cf - 1
	kr = int32(*(*int8)(unsafe.Add(a, uint32(gO))))
	ce = ce - 16
	gN = kr
	cf = gO
	goto bz
h:
	gM = b6 - al
	ko = int32(*(*int8)(unsafe.Add(a, uint32(gM))))
	b9 = b5
	ca = k - al<<4
	cb = j
	cc = ko
	cd = gM
	aM = b7
	goto H
au:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = gL
	goto h
bB:
	gL = 1
	goto au
av:
	goto bB
aw:
	b = gA
	B = gB
	aN = gK
	n = gC
	y = gD
	K = gE + 1
	z = gF
	am = gG
	u = gH
	L = gI
	cr = gJ
	goto bi
f:
	dG = k - al<<4
	kI = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(dG)+24)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(dG)+16)) = kJ
	gw = b6 - al
	gx = int32(*(*int8)(unsafe.Add(a, uint32(gw))))
	gy = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[24]))))
	kl = int32(*(*int8)(unsafe.Add(a, uint32(gy)+uint32(_consts[25]))))
	dH = gx + kl
	if 26 < uint32(dH) {
		goto ax
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[26]))))
	if km != gx&255 {
		goto ax
	}
	gz = dH + 43825808
bC:
	kn = int32(*(*int8)(unsafe.Add(a, uint32(gz))))
	gA = h
	gB = b5
	gC = j
	gD = kn
	gE = gw
	gF = b7
	gG = f7
	gH = f8
	gI = dE
	gJ = f9
	gK = dG + 16
	goto aw
R:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dF
	goto f
ay:
	*(*int32)(unsafe.Add(a, uint32(j))) = 10696252
	dF = 7
	goto R
bD:
	cn = W
	dI = 0
	co = B
	gV = dR
	cp = n
	gW = dQ
	gX = 1
	goto at
az:
	gu = 2
	gv = 0
	kk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if kk != 0 {
		cg = gv
		ch = B
		ci = aN
		cj = n
		ck = K
		cl = z
		cm = gu
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	cg = gv
	ch = B
	ci = aN
	cj = n
	ck = K
	cl = z
	cm = gu
	goto G
bj:
	if 9999 < am {
		goto az
	}
	dN = 10000
	dO = am << 1
	if dN <= dO {
		goto bE
	}
	an = dO
bF:
	m.StepsLeft = c - 1
	W = Fn23725(m, an*17+15)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		goto az
	}
	cs = K - z
	ct = cs + 1
	if ct != 0 {
		goto bG
	}
bH:
	g2 = base.I32_div_s(an+15, int32(16))
	dP = 4
	cu = W + g2<<(uint(dP)%32)
	cv = ct << (uint(dP) % 32)
	if cv != 0 {
		goto bI
	}
bJ:
	if n+3216 != z {
		goto bK
	}
bL:
	dQ = W + cs
	dR = cu + cv - 16
	if an-1 <= cs {
		goto bD
	}
	s = dR
	C = dQ
	D = W
	X = an
	Y = cu
	goto bk
bE:
	an = dN
	goto bF
bG:
	base.MemoryCopy(m, W, z, ct)
	goto bH
bI:
	base.MemoryCopy(m, cu, cr, cv)
	goto bJ
bK:
	m.StepsLeft = c - 1
	Fn23726(m, z)
	a = m.M
	c = m.StepsLeft
	goto bL
bM:
	kj = *(*int32)(unsafe.Add(a, uint32(aF)+68))
	if kj != 0 {
		b9 = aG
		ca = aH
		cb = aI
		cc = aJ
		cd = aK
		aM = aL
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = 4
	b9 = aG
	ca = aH
	cb = aI
	cc = aJ
	cd = aK
	aM = aL
	goto H
aA:
	al = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[27]))))
	ga = s + (1-al)<<4
	kC = *(*int64)(unsafe.Add(a, uint32(ga)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(ga)))
	*(*int64)(unsafe.Add(a, uint32(j))) = kD
	gb = 2
	switch b8 - gb {
	case 0:
		goto bN
	case 1:
		goto bO
	case 2:
		goto bP
	default:
		goto f
	case 4, 12:
		gL = gb
		goto au
	case 5:
		goto bQ
	case 7:
		goto bR
	case 8:
		goto bS
	case 9:
		goto bT
	case 10:
		goto bU
	case 13:
		goto bV
	case 15:
		goto bW
	case 16:
		goto bX
	}
N:
	if g0&328041767937 != 0 {
		goto bM
	}
	jz = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[28]))))
	h = aF
	b5 = aG
	k = aH
	j = aI
	b6 = aK
	b7 = aL
	f7 = dA
	f8 = dB
	dE = dC
	f9 = dD
	b8 = jz
	goto aA
O:
	if J <= 0 {
		goto bY
	}
	if J == 256 {
		goto bZ
	}
	if 266 < uint32(J) {
		aE = J
		b3 = 2
		goto aB
	}
	jx = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[29]))))
	aE = J
	b3 = jx
aB:
	b4 = g3 + b3
	if 26 < uint32(b4) {
		aF = b
		aG = aE
		aH = s
		aI = n
		aJ = y
		aK = C
		aL = D
		dA = X
		dB = u
		dC = L
		dD = Y
		goto N
	}
	jy = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[26]))))
	if b3 != jy {
		aF = b
		aG = aE
		aH = s
		aI = n
		aJ = y
		aK = C
		aL = D
		dA = X
		dB = u
		dC = L
		dD = Y
		goto N
	}
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[30]))))
	if b4 != 20 {
		goto b0
	}
	h = b
	b5 = aE
	k = s
	j = n
	b6 = C
	b7 = D
	f7 = X
	f8 = u
	dE = L
	f9 = Y
	b8 = 0 - f6
	goto aA
e:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if jp != 13247 {
		goto I
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if jq != 13248 {
		goto I
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jr != 13249 {
		goto I
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if js != 13250 {
		goto I
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if jt == 0 {
		goto aC
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(u)))
	ju = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = ju - 1
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
	if f4 != 0 {
		goto aC
	}
	jv = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	Fn4982(m, jv)
	a = m.M
	c = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto d
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+3432)) = 0
	J = l
	goto O
B:
	m.StepsLeft = c - 1
	kK = Fn305(m, d, 0)
	a = m.M
	c = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = kK
	l = 262
	goto e
g:
	l = 266
	goto e
ao:
	eN = eL
	eO = 0
	goto bn
aD:
	e = er
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(o) <= 193 {
		goto b1
	}
	if uint32(o) <= 237 {
		goto b2
	}
	if 240 < uint32(o) {
		goto b3
	}
	if o == 240 {
		goto b4
	}
b5:
	aw = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	hG = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= hG {
		H = aw
		goto l
	}
	bb = aw
	ay = aw
S:
	eB = ay + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = eB
	hU = int32(*(*int8)(unsafe.Add(a, uint32(ay)+1)))
	if -64 <= hU {
		bk = bb
		goto T
	}
	c4 = eB
aE:
	eC = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = eC
	e = eC
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	goto m
C:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hu = base.B2i32(cV == 45)
	if cV == 45 {
		goto b6
	}
	eb = 0
b7:
	ec = eb - d + ab
	if uint32(ec) < 10 {
		goto aF
	}
	if ec != 10 {
		goto aG
	}
	ed = d + hu
	ee = 8916954
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	if ef == 0 {
		goto b8
	}
	cW = ed + 1
	a2 = ee
	cX = 9
	cY = ef
b9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = 0
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if base.B2i32(cX == eg)|(base.B2i32(cY != eh)|base.B2i32(eh == eg)) != 0 {
		ek = a2
		el = cY
		goto ca
	}
	cZ = 1
	ei = a2 + cZ
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if ej != 0 {
		cW = cW + cZ
		a2 = ei
		cX = cX - cZ
		cY = ej
		goto b9
	}
	ek = ei
	el = 0
ca:
	em = ek
	en = el
cb:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	eo = en - hv
	if eo < 0 {
		goto aF
	}
	ep = 0
	if base.B2i32(eo == ep)&base.B2i32(cV == 45) == ep {
		goto aG
	}
aF:
	m.StepsLeft = c - 1
	hw = Fn23697(m, d, 0, 10)
	a = m.M
	c = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hw
	l = 261
	goto e
aH:
	if d9 != 0 {
		goto p
	}
	ab = ea
	goto C
V:
	d6 = F + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if uint32(a0) <= 44 {
		goto cc
	}
	if a0 == 45 {
		goto aI
	}
	if 10 <= uint32((a0-48)&255) {
		goto W
	}
	d8 = d6
cd:
	a1 = d8 + 1
ce:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32((ht-48)&255) < 10 {
		a1 = a1 + 1
		goto ce
	}
	goto B
cf:
	if cS&223 != 69 {
		goto B
	}
	F = aa
	cT = 0
	cU = 3
	goto V
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	d9 = E
	ea = A
	goto aH
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if 9 < uint32((hr-48)&255) {
		E = 0
		A = as
		goto n
	}
	aa = as + 2
cg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if 68 < uint32(cS) {
		goto cf
	}
	if uint32((cS-48)&255) < 10 {
		aa = aa + 1
		goto cg
	}
	goto B
ch:
	d5 = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d5
	hq = int32(*(*int8)(unsafe.Add(a, uint32(ar)+1)))
	if hq < -64 {
		q = d5
		goto i
	}
	c0 = aZ
	goto U
ci:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(i) <= 93 {
		goto cj
	}
	if uint32(i) <= 125 {
		goto ck
	}
	if uint32(i) <= 236 {
		goto cl
	}
	if uint32(i) <= 240 {
		goto cm
	}
	if uint32(i) < 244 {
		goto cn
	}
	if i == 244 {
		goto co
	}
cp:
	c0 = d + 1
	goto U
bl:
	if cw != 1 {
		goto ci
	}
	er = d
	goto aD
J:
	goto ch
aK:
	cN = d
	cO = d0
	aq = d2
	cR = d1
	cM = cN
	aY = cO
	cP = aq
	cQ = cR
aL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cP == 0 {
		goto cq
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cQ&255)+uint32(_consts[31]))))
	if hp&64 == 0 {
		d = aY
		cx = aY
		aO = cQ
		goto an
	}
	cN = aY
	aq = 0
	cM = cN
	cP = aq
	goto aL
cr:
	d0 = cA
	d1 = cB
	d2 = 1
	goto aK
aM:
	d0 = cx
	d1 = aO
	d2 = 0
	goto aK
cs:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 44
	goto e
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	l = 259
	goto e
X:
	dZ = d + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	hn = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -64 <= hn {
		c0 = aX
		goto U
	}
	ar = dZ
	aZ = aX
	goto J
cu:
	cL = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 48 <= uint32((hm+112)&255) {
		goto m
	}
	aX = cL
	goto X
aN:
	aW = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	hl = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= hl {
		goto m
	}
	ar = aW
	aZ = aW
	goto J
cv:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if hj != 117 {
		E = cz
		A = aR
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if hk == 101 {
		goto ct
	}
	E = cz
	A = aR
	goto n
co:
	cK = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(b))) = cK
	hi = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if hi < -112 {
		aX = cK
		goto X
	}
	goto m
cn:
	cJ = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	hh = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -64 <= hh {
		goto m
	}
	aX = cJ
	goto X
cw:
	aV = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	hg = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -96 <= hg {
		goto m
	}
	ar = aV
	aZ = aV
	goto J
cx:
	dY = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dY
	hf = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if hf < -64 {
		q = dY
		goto i
	}
	goto m
cy:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 125
	goto e
cz:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 123
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 93
	goto e
cB:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 91
	goto e
cC:
	if aT&223 != 69 {
		ab = aU
		goto C
	}
	F = aU
	cT = 1
	cU = 0
	goto V
aO:
	dX = 1
	Z = cH + dX
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+1)))
	if uint32(cI) <= 68 {
		goto cD
	}
	if cI&223 != 69 {
		ab = Z
		goto C
	}
	F = Z
	cT = dX
	cU = 0
	goto V
aP:
	ap = dV + 1
cE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	dW = ap + 1
	if 245 < uint32((aT-58)&255) {
		ap = dW
		goto cE
	}
	aU = dW - 1
	if 68 < uint32(aT) {
		goto cC
	}
	if aT != 46 {
		ab = aU
		goto C
	}
	as = aU
	goto aJ
cF:
	cF = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cF
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(cG) < 48 {
		goto p
	}
	if cG == 48 {
		cH = cF
		goto aO
	}
	if 57 < uint32(cG) {
		goto p
	}
	dV = cF
	goto aP
cG:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 4294967296
	cE = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	*(*int32)(unsafe.Add(a, uint32(b))) = cE
	er = cE
	goto aD
aQ:
	cD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cD
	kx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kx + 1
	d = cD
	cx = cC
	aO = dU
	goto an
cH:
	cA = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cB != 10 {
		goto cr
	}
	cC = cA
	dU = cB
	goto aQ
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	goto g
cj:
	if uint32(i) <= 34 {
		goto cJ
	}
	if uint32(i) <= 48 {
		goto cK
	}
	if uint32(i) <= 90 {
		goto cL
	}
	switch i - 91 {
	case 0:
		goto cB
	default:
		q = d
		goto i
	case 2:
		goto cA
	}
cJ:
	if uint32(i) <= 12 {
		goto cM
	}
	if 31 < uint32(i) {
		goto cN
	}
	if i == 13 {
		goto cH
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	goto g
cN:
	switch i - 32 {
	case 0:
		goto aM
	default:
		q = d
		goto i
	case 2:
		goto cG
	}
cM:
	if uint32(i) <= 8 {
		goto cO
	}
	if i == 9 {
		goto aM
	}
	if 11 <= uint32(i) {
		goto aR
	}
	cC = d
	dU = aO
	goto aQ
cO:
	if i != 0 {
		goto aR
	}
	dT = d + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(dT) <= uint32(g5) {
		goto cI
	}
	l = 265
	goto e
cK:
	if uint32(i) <= 44 {
		goto cP
	}
	switch i - 45 {
	case 0:
		goto cF
	default:
		q = d
		goto i
	case 3:
		cH = d
		goto aO
	}
cP:
	if i == 44 {
		goto cs
	}
	q = d
	goto i
cL:
	if uint32(i) < 58 {
		dV = d
		goto aP
	}
	if i != 58 {
		q = d
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	l = 58
	goto e
ck:
	if uint32(i) <= 115 {
		goto cQ
	}
	if uint32(i) <= 122 {
		goto cR
	}
	switch i - 123 {
	case 0:
		goto cz
	default:
		q = d
		goto i
	case 2:
		goto cy
	}
cQ:
	if uint32(i) <= 102 {
		goto cS
	}
	if i != 110 {
		q = d
		goto i
	}
	cy = 1
	aQ = d + cy
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ha != 117 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if hb != 108 {
		E = cy
		A = aQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if hc != 108 {
		E = cy
		A = aQ
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	l = 258
	goto e
cS:
	if i != 102 {
		q = d
		goto i
	}
	aP = 1
	ao = d + aP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if g6 != 97 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 2
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if g7 != 108 {
		E = aP
		A = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 3
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if g8 != 115 {
		E = aP
		A = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 4
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if g9 != 101 {
		E = aP
		A = ao
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 5
	l = 260
	goto e
cR:
	if i != 116 {
		q = d
		goto i
	}
	cz = 1
	aR = d + cz
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hd == 114 {
		goto cv
	}
	goto p
cl:
	if uint32(i) <= 193 {
		goto cT
	}
	if uint32(i) < 224 {
		goto cx
	}
	if i != 224 {
		goto aN
	}
	aS = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	he = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if he&224 != 160 {
		goto m
	}
	ar = aS
	aZ = aS
	goto J
cT:
	if 0 <= base.I32_extend8_s(i) {
		q = d
		goto i
	}
	goto cp
cm:
	switch i - 237 {
	case 0:
		goto cw
	default:
		goto aN
	case 3:
		goto cu
	}
cD:
	if cI == 46 {
		as = Z
		goto aJ
	}
	ab = Z
	goto C
cq:
	d3 = 1
	d4 = cM + d3
	*(*int32)(unsafe.Add(a, uint32(b))) = d4
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+1)))
	cO = d4
	aq = d3
	cR = ho
	aY = cO
	cP = aq
	cQ = cR
	goto aL
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if cT == 0 {
		goto B
	}
	d9 = cU
	ea = F
	goto aH
aI:
	d7 = F + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = d7
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	if 246 <= uint32((hs-58)&255) {
		d8 = d7
		goto cd
	}
	goto W
cc:
	if a0 != 43 {
		goto W
	}
	goto aI
aG:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if hy&2 != 0 {
		goto cU
	}
	goto B
b6:
	eb = -1
	goto b7
b8:
	em = ee
	en = 0
	goto cb
d:
	m.StepsLeft = c
	return 0
cU:
	at = ab - d
	m.StepsLeft = c - 1
	au = Fn5030(m, at&-8+24)
	a = m.M
	c = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = 94489280513
	eq = au + 16
	if at != 0 {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(at+eq))) = uint8(hA)
	l = 263
	goto e
cV:
	base.MemoryCopy(m, eq, d, at)
	goto cW
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 5
	goto g
l:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eI&3145728 != 0 {
		goto cZ
	}
	goto cY
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	H = bk
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	goto q
c:
	O = e + 1
	goto r
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 10
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 6
	goto aS
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 11
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if uint32(bj) <= 64 {
		goto c0
	}
	if uint32(bj) < 71 {
		goto aT
	}
	if uint32((bj-103)&255) < 250 {
		goto j
	}
aT:
	eH = e + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hZ + 8
	e = eH
	goto o
c1:
	if uint32(bi) < 71 {
		goto Y
	}
	if uint32((bi-103)&255) < 250 {
		goto j
	}
	goto Y
c2:
	if uint32(bh) < 71 {
		goto j
	}
	if 6 <= uint32((bh-97)&255) {
		O = az
		goto r
	}
	goto j
Z:
	eG = e + 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eG
	*(*int32)(unsafe.Add(a, uint32(b))) = eG
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if hW != 92 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 7
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if hX != 117 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 8
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if hY&223 != 68 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 9
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if base.B2i32(uint32(c5) < 67)|base.B2i32(uint32((c5-103)&255) < 252)&base.B2i32(71 <= uint32(c5)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 10
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if 64 < uint32(bi) {
		goto c1
	}
	if uint32((bi-58)&255) < 246 {
		goto j
	}
	goto Y
c3:
	if uint32(bg) < 71 {
		goto Z
	}
	if 6 <= uint32((bg-97)&255) {
		goto c
	}
	goto Z
aa:
	eF = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = eF
	hV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV + 3
	e = eF
	goto o
c4:
	if uint32(be) < 71 {
		goto aa
	}
	if 6 <= uint32((be-97)&255) {
		goto c
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bh) {
		goto c2
	}
	if 10 <= uint32((bh-48)&255) {
		O = az
		goto r
	}
	goto j
c5:
	if uint32(bc) < 71 {
		goto ab
	}
	if 6 <= uint32((bc-97)&255) {
		O = az
		goto r
	}
	goto ab
aU:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(bf) <= 64 {
		goto c6
	}
	if uint32(bf) < 71 {
		goto aV
	}
	if 6 <= uint32((bf-97)&255) {
		goto c
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(bg) {
		goto c3
	}
	if 10 <= uint32((bg-48)&255) {
		goto c
	}
	goto Z
c7:
	if uint32((G-58)&255) < 7 {
		goto c
	}
	goto aU
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(bd) <= 64 {
		goto c8
	}
	if uint32(bd) < 71 {
		goto aW
	}
	if 6 <= uint32((bd-97)&255) {
		goto c
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(be) {
		goto c4
	}
	if 10 <= uint32((be-48)&255) {
		goto c
	}
	goto aa
aX:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(G) <= 66 {
		goto c9
	}
	if uint32(G) <= 96 {
		goto da
	}
	if uint32(G) < 99 {
		goto aU
	}
	eE = e + 1
	if 103 <= uint32(G) {
		O = eE
		goto r
	}
	az = eE
db:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(bc) {
		goto c5
	}
	if 10 <= uint32((bc-48)&255) {
		O = az
		goto r
	}
	goto ab
dc:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(N) <= 57 {
		goto dd
	}
	if 70 < uint32(N) {
		goto de
	}
	if uint32(N) < 65 {
		goto c
	}
	goto s
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 3
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32(a7) <= 64 {
		goto df
	}
	if uint32(a7) < 71 {
		goto s
	}
	if 6 <= uint32((a7-97)&255) {
		goto c
	}
	goto s
dg:
	if v == 48 {
		goto dc
	}
	goto K
ac:
	ey = e + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	hR = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -64 <= hR {
		bk = a6
		goto T
	}
	bb = a6
	ay = ey
	goto S
b4:
	a5 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 48 <= uint32((hQ+112)&255) {
		H = a5
		goto l
	}
	a6 = a5
	goto ac
dh:
	ax = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hP&224 != 160 {
		H = ax
		goto l
	}
	bb = ax
	ay = ax
	goto S
di:
	if uint32(v) <= 99 {
		goto dj
	}
	if v == 100 {
		goto aX
	}
	if 103 <= uint32(v) {
		goto c
	}
	goto K
dk:
	if uint32(v) < 65 {
		goto c
	}
	if v != 68 {
		goto K
	}
	goto aX
t:
	ex = e + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ex
	hO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hO + 1
	e = ex
	goto o
dl:
	if p != 98 {
		goto q
	}
	goto t
dm:
	a4 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	hN = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -112 <= hN {
		H = a4
		goto l
	}
	a6 = a4
	goto ac
dn:
	a3 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	hM = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -64 <= hM {
		H = a3
		goto l
	}
	a6 = a3
	goto ac
do:
	c3 = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	hL = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if hL < -64 {
		c4 = c3
		goto aE
	}
	H = c3
	goto l
dp:
	ew = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ew
	*(*int32)(unsafe.Add(a, uint32(b))) = ew
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32(p) <= 101 {
		goto dq
	}
	if uint32(p) <= 113 {
		goto dr
	}
	if uint32(p) <= 115 {
		goto ds
	}
	if p == 116 {
		goto t
	}
	if 118 <= uint32(p) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 2
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 68 < uint32(v) {
		goto di
	}
	if 57 < uint32(v) {
		goto dk
	}
	if 48 <= uint32(v) {
		goto dg
	}
	goto c
dt:
	m.StepsLeft = c - 1
	ad = Fn5042(m, ac&-8+24)
	a = m.M
	c = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto d
	}
	if ad == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = eu
	*(*int64)(unsafe.Add(a, uint32(ad))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	c1 = ad + 16
	*(*uint8)(unsafe.Add(a, uint32(c1+ac))) = uint8(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ev|hJ != 0 {
		goto du
	}
	if ac != 0 {
		goto dv
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	l = 263
	goto e
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	goto g
dy:
	et = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = et
	hH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(hH) < uint32(et) {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 3
	goto g
aY:
	bk = e + 1
	goto T
b1:
	if uint32(o) <= 34 {
		goto dA
	}
	if o == 92 {
		goto dp
	}
	if base.I32_extend8_s(o) < 0 {
		goto aY
	}
dB:
	c4 = e
	goto aE
dA:
	if o == 0 {
		goto dy
	}
	if uint32(o) < 32 {
		goto dx
	}
	if o != 34 {
		goto dB
	}
	es = e + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = es
	hB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = hB + (hC + hD ^ -1 + es)
	if ac != 0 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 6
	hE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hE
	l = 264
	goto e
b3:
	if uint32(o) < 244 {
		goto dn
	}
	if o == 244 {
		goto dm
	}
	goto aY
b2:
	if uint32(o) < 224 {
		goto do
	}
	if o == 224 {
		goto dh
	}
	if o != 237 {
		goto b5
	}
	av = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	hF = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -96 <= hF {
		H = av
		goto l
	}
	bb = av
	ay = av
	goto S
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
du:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = c2
	if ev == 0 {
		eL = c2
		goto ao
	}
	eM = c2
	goto bm
dv:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, c1, hK, ac)
	goto dw
dq:
	if uint32(p) <= 47 {
		goto dC
	}
	if 92 < uint32(p) {
		goto dl
	}
	if p != 92 {
		goto q
	}
	goto t
dC:
	if p == 34 {
		goto t
	}
	if p != 47 {
		goto q
	}
	goto t
dr:
	if p&119 != 102 {
		goto q
	}
	goto t
ds:
	if p != 114 {
		goto q
	}
	goto t
dj:
	if 230 <= uint32((v-97)&255) {
		goto c
	}
	goto K
df:
	if 10 <= uint32((a7-48)&255) {
		goto c
	}
	goto s
ad:
	eA = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	hT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hT + 4
	e = eA
	goto o
dD:
	if uint32(a9) < 71 {
		goto ad
	}
	if 6 <= uint32((a9-97)&255) {
		goto c
	}
	goto ad
dE:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if uint32(ba) <= 64 {
		goto dF
	}
	if uint32(ba) < 71 {
		goto aZ
	}
	if 6 <= uint32((ba-97)&255) {
		goto c
	}
aZ:
	ez = e + 6
	*(*int32)(unsafe.Add(a, uint32(b))) = ez
	hS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hS + 5
	e = ez
	goto o
de:
	if 6 <= uint32((N-97)&255) {
		goto c
	}
	goto s
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 5
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 64 < uint32(a9) {
		goto dD
	}
	if 10 <= uint32((a9-48)&255) {
		goto c
	}
	goto ad
dG:
	if uint32(a8) < 71 {
		goto y
	}
	if 6 <= uint32((a8-97)&255) {
		goto c
	}
	goto y
dH:
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32(ae) <= 64 {
		goto dI
	}
	if uint32(ae) < 71 {
		goto y
	}
	if 6 <= uint32((ae-97)&255) {
		goto c
	}
	goto y
dd:
	if uint32(N) < 48 {
		goto c
	}
	if N == 48 {
		goto dH
	}
	if 56 <= uint32(N) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 4
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 64 < uint32(a8) {
		goto dG
	}
	if 10 <= uint32((a8-48)&255) {
		goto c
	}
	goto y
dI:
	if uint32(ae) < 48 {
		goto c
	}
	if uint32(ae) < 56 {
		goto dE
	}
	if 58 <= uint32(ae) {
		goto c
	}
	goto y
dF:
	if 10 <= uint32((ba-48)&255) {
		goto c
	}
	goto aZ
c9:
	if 55 < uint32(G) {
		goto c7
	}
	if uint32(G) < 48 {
		goto c
	}
	goto s
da:
	eD = e + 1
	if 71 <= uint32(G) {
		O = eD
		goto r
	}
	az = eD
	goto db
c8:
	if 10 <= uint32((bd-48)&255) {
		goto c
	}
	goto aW
c6:
	if 10 <= uint32((bf-48)&255) {
		goto c
	}
	goto aV
c0:
	if uint32((bj-58)&255) < 246 {
		goto j
	}
	goto aT
cZ:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eI&2097152 != 0 {
		goto dJ
	}
	eK = -1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eJ + eK
	e = H
	goto o
dJ:
	if 2147483646 <= eJ {
		goto cX
	}
	eK = 2
	goto dK
bo:
	g = bl
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aA = g + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if eP != 92 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if h3 == 117 {
		goto dM
	}
dN:
	iv = *(*int32)(unsafe.Add(a, uint32(b)))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bD = iv + (0 + fk ^ -1)
	if bD != 0 {
		goto dO
	}
dP:
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(iy))))
	switch Q - 110 {
	case 0:
		goto dQ
	case 1, 2, 3, 5:
		goto a1
	case 4:
		goto dR
	case 6:
		goto dS
	default:
	}
	switch Q - 98 {
	case 0:
		R = 8
		goto u
	case 1, 2, 3:
		goto a1
	case 4:
		goto dT
	default:
	}
	if base.B2i32(Q == 34)|base.B2i32(Q == 47) != 0 {
		goto dU
	}
	if Q == 92 {
		R = Q
		goto u
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
dV:
	bl = ah
	c6 = 1
	goto ap
dL:
	if eP != 34 {
		g = aA
		goto a0
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eQ
	h0 = *(*int32)(unsafe.Add(a, uint32(b)))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = h0 + (eQ + eR ^ -1)
	if bm != 0 {
		goto dW
	}
dX:
	l = 263
	goto e
dW:
	if bm != 0 {
		goto dY
	}
dZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h2 + bm
	goto dX
dY:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h1, eR, bm)
	goto dZ
D:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if iA == 0 {
		g = ah
		goto a0
	}
	goto dV
dM:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32(w) <= 68 {
		goto d0
	}
	if uint32(w) <= 99 {
		goto d1
	}
	if w == 100 {
		goto a2
	}
	if uint32(w) < 103 {
		goto L
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	goto dN
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if ik != 92 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7
	il = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if il != 117 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 8
	im = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if im&223 != 68 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 9
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if base.B2i32(uint32(c9) < 67)|base.B2i32(uint32((c9-103)&255) < 252)&base.B2i32(71 <= uint32(c9)) != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if uint32(by) <= 64 {
		goto d2
	}
	if uint32(by) < 71 {
		goto a3
	}
	if uint32((by-103)&255) < 250 {
		goto b
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if uint32(bz) <= 64 {
		goto d3
	}
	if uint32(bz) < 71 {
		goto a4
	}
	if uint32((bz-103)&255) < 250 {
		goto b
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 12
	m.StepsLeft = c - 1
	e8 = Fn20289(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	e9 = 0
	in = *(*int32)(unsafe.Add(a, uint32(b)))
	db = in - 7
	dc = e9
	de = e9
	da = db
	bA = dc
	dd = de
d4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bA != 16 {
		goto d5
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bB = io + (11 + fc ^ -1)
	if bB != 0 {
		goto d6
	}
d7:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd + bC
	fe = dd<<10&1047552 | e8&1023
	ff = fe + 65536
	ir = int32(uint32(ff)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(ir)
	fg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fg + bC
	dg = 63
	dh = 128
	is = int32(uint32(ff)>>12)&dg | dh
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(is)
	fh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fh + bC
	it = int32(uint32(fe)>>6)&dg | dh
	*(*uint8)(unsafe.Add(a, uint32(fh))) = uint8(it)
	fi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fi + bC
	iu = e8&dg | dh
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(iu)
	fj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj
	ah = fj
	goto D
d8:
	if uint32(bw) < 71 {
		goto ae
	}
	if 6 <= uint32((bw-97)&255) {
		goto b
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	c7 = Fn20289(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	id = *(*int32)(unsafe.Add(a, uint32(b)))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = id + (5 + e1 ^ -1)
	if bx != 0 {
		goto d9
	}
ea:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e2 + c8
	ih = int32(uint32(c7)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(ih)
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3 + c8
	e4 = 63
	e5 = 128
	ii = int32(uint32(c7)>>6)&e4 | e5
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(ii)
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e6 + c8
	ij = c7&e4 | e5
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(ij)
	e7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e7
	ah = e7
	goto D
eb:
	if uint32(bv) < 71 {
		goto af
	}
	if 6 <= uint32((bv-97)&255) {
		goto b
	}
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bw) {
		goto d8
	}
	if 10 <= uint32((bw-48)&255) {
		goto b
	}
	goto ae
ec:
	if uint32(bt) < 71 {
		goto ag
	}
	if 6 <= uint32((bt-97)&255) {
		goto b
	}
	goto ag
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uint32(bu) <= 64 {
		goto ed
	}
	if uint32(bu) < 71 {
		goto a5
	}
	if 6 <= uint32((bu-97)&255) {
		goto b
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bv) {
		goto eb
	}
	if 10 <= uint32((bv-48)&255) {
		goto b
	}
	goto af
a2:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32(ag) <= 64 {
		goto ee
	}
	if uint32(ag) < 67 {
		goto a6
	}
	if 2 <= uint32((ag-97)&255) {
		goto b
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 64 < uint32(bt) {
		goto ec
	}
	if 10 <= uint32((bt-48)&255) {
		goto b
	}
	goto ag
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32(bs) <= 64 {
		goto ef
	}
	if uint32(bs) < 71 {
		goto v
	}
	if 6 <= uint32((bs-97)&255) {
		goto b
	}
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	eV = Fn20289(m, b, 3, 1)
	a = m.M
	c = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	br = h8 + (5 + eW ^ -1)
	if br != 0 {
		goto eg
	}
eh:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eX + eY
	ib = int32(uint32(eV)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(eX))) = uint8(ib)
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eZ + eY
	ic = eV&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(ic)
	e0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e0
	ah = e0
	goto D
ei:
	if uint32(bo) < 71 {
		goto ah
	}
	if 6 <= uint32((bo-97)&255) {
		goto b
	}
	goto ah
ej:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if uint32(bp) <= 64 {
		goto ek
	}
	if uint32(bp) < 71 {
		goto a7
	}
	if 6 <= uint32((bp-97)&255) {
		goto b
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6
	m.StepsLeft = c - 1
	h4 = Fn20289(m, b, 2, 1)
	a = m.M
	c = m.StepsLeft
	h5 = *(*int32)(unsafe.Add(a, uint32(b)))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bq = h5 + (5 + eS ^ -1)
	if bq != 0 {
		goto el
	}
em:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eT + 1
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(h4)
	eU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eU
	ah = eU
	goto D
en:
	if 6 <= uint32((P-97)&255) {
		goto b
	}
	goto v
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if 64 < uint32(bo) {
		goto ei
	}
	if 10 <= uint32((bo-48)&255) {
		goto b
	}
	goto ah
eo:
	if uint32(bn) < 71 {
		goto z
	}
	if 6 <= uint32((bn-97)&255) {
		goto b
	}
	goto z
ep:
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if uint32(af) <= 64 {
		goto eq
	}
	if uint32(af) < 71 {
		goto z
	}
	if 6 <= uint32((af-97)&255) {
		goto b
	}
	goto z
er:
	if 70 < uint32(P) {
		goto en
	}
	if uint32(P) < 65 {
		goto b
	}
	goto v
d0:
	if uint32(w) <= 57 {
		goto es
	}
	if uint32(w) < 65 {
		goto b
	}
	if w != 68 {
		goto L
	}
	goto a2
es:
	if uint32(w) < 48 {
		goto b
	}
	if w != 48 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 57 < uint32(P) {
		goto er
	}
	if uint32(P) < 48 {
		goto b
	}
	if P == 48 {
		goto ep
	}
	if 56 <= uint32(P) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if 64 < uint32(bn) {
		goto eo
	}
	if 10 <= uint32((bn-48)&255) {
		goto b
	}
	goto z
d1:
	if 230 <= uint32((w-97)&255) {
		goto b
	}
	goto L
eq:
	if uint32(af) < 48 {
		goto b
	}
	if uint32(af) < 56 {
		goto ej
	}
	if 58 <= uint32(af) {
		goto b
	}
	goto z
ek:
	if 10 <= uint32((bp-48)&255) {
		goto b
	}
	goto a7
el:
	if bq != 0 {
		goto et
	}
eu:
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h7 + bq
	goto em
et:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h6, eS, bq)
	goto eu
eg:
	if br != 0 {
		goto ev
	}
ew:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ia + br
	goto eh
ev:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, h9, eW, br)
	goto ew
ef:
	if 10 <= uint32((bs-48)&255) {
		goto b
	}
	goto v
ee:
	if uint32(ag) < 48 {
		goto b
	}
	if uint32(ag) < 56 {
		goto v
	}
	if 58 <= uint32(ag) {
		goto b
	}
	goto a6
ed:
	if 10 <= uint32((bu-48)&255) {
		goto b
	}
	goto a5
d9:
	if bx != 0 {
		goto ex
	}
ey:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ig + bx
	goto ea
ex:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ie, e1, bx)
	goto ey
d2:
	if uint32((by-58)&255) < 246 {
		goto b
	}
	goto a3
d3:
	if uint32((bz-58)&255) < 246 {
		goto b
	}
	goto a4
d5:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	fa = aB - 48
	if uint32(fa&255) <= 9 {
		df = fa
		goto a8
	}
	if uint32((aB-65)&255) <= 5 {
		goto ez
	}
	if 6 <= uint32((aB-97)&255) {
		goto eA
	}
	fb = aB - 87
eB:
	df = fb
a8:
	db = da - 1
	dc = bA + 4
	de = int32(int64(df<<(uint(bA)%32)) | int64(dd))
	da = db
	bA = dc
	dd = de
	goto d4
ez:
	df = aB - 55
	goto a8
eA:
	fb = -1
	goto eB
d6:
	if bB != 0 {
		goto eC
	}
eD:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iq + bB
	goto d7
eC:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, ip, fc, bB)
	goto eD
dO:
	if bD != 0 {
		goto eE
	}
eF:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ix + bD
	goto dP
eE:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iw, fk, bD)
	goto eF
u:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fl + fm
	*(*uint8)(unsafe.Add(a, uint32(fl))) = uint8(R)
	iz = *(*int32)(unsafe.Add(a, uint32(b)))
	di = iz + fm
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = di
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	ah = di
	goto D
dU:
	R = Q
	goto u
dT:
	R = 12
	goto u
dS:
	R = 9
	goto u
dR:
	R = 13
	goto u
dQ:
	R = 10
	goto u
eG:
	bl = ak
	c6 = 0
	goto ap
E:
	jn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if jn != 0 {
		f = ak
		goto F
	}
	goto eG
a9:
	ji = *(*int32)(unsafe.Add(a, uint32(b)))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b2 = ji + (0 + f0 ^ -1)
	if b2 != 0 {
		goto eH
	}
eI:
	jl = *(*int32)(unsafe.Add(a, uint32(b)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	switch T - 110 {
	case 0:
		goto eJ
	case 1, 2, 3, 5:
		goto ba
	case 4:
		goto eK
	case 6:
		goto eL
	default:
	}
	switch T - 98 {
	case 0:
		U = 8
		goto w
	case 1, 2, 3:
		goto ba
	case 4:
		goto eM
	default:
	}
	if base.B2i32(T == 34)|base.B2i32(T == 47) != 0 {
		goto eN
	}
	if T == 92 {
		U = T
		goto w
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	goto g
k:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ja == 0 {
		f = I
		goto F
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b1 = jb + (0 + fV ^ -1)
	if b1 != 0 {
		goto eO
	}
eP:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if je&32 != 0 {
		goto eQ
	}
eR:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	f = fZ
	goto F
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	I = b0
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	goto a9
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	if iZ != 92 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 7
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	if i0 != 117 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 8
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if i1&223 != 68 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 9
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if base.B2i32(uint32(dp) < 67)|base.B2i32(uint32((dp-103)&255) < 252)&base.B2i32(71 <= uint32(dp)) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 10
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if uint32(bV) <= 64 {
		goto eS
	}
	if uint32(bV) < 71 {
		goto bb
	}
	if uint32((bV-103)&255) < 250 {
		goto a
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 11
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if uint32(bW) <= 64 {
		goto eT
	}
	if uint32(bW) < 71 {
		goto bc
	}
	if uint32((bW-103)&255) < 250 {
		goto a
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 12
	m.StepsLeft = c - 1
	fJ = Fn20289(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	fK = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(b)))
	dr = i2 - 7
	ds = fK
	du = fK
	dq = dr
	bX = ds
	dt = du
eU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bX != 16 {
		goto eV
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bY = i3 + (11 + fN ^ -1)
	if bY != 0 {
		goto eW
	}
eX:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bZ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fO + bZ
	fP = dt<<10&1047552 | fJ&1023
	fQ = fP + 65536
	i6 = int32(uint32(fQ)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(fO))) = uint8(i6)
	fR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fR + bZ
	dw = 63
	dx = 128
	i7 = int32(uint32(fQ)>>12)&dw | dx
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(i7)
	fS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fS + bZ
	i8 = int32(uint32(fP)>>6)&dw | dx
	*(*uint8)(unsafe.Add(a, uint32(fS))) = uint8(i8)
	fT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fT + bZ
	i9 = fJ&dw | dx
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(i9)
	fU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fU
	ak = fU
	goto E
eY:
	if uint32(bT) < 71 {
		goto ai
	}
	if 6 <= uint32((bT-97)&255) {
		goto a
	}
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	dn = Fn20289(m, b, 4, 1)
	a = m.M
	c = m.StepsLeft
	iT = *(*int32)(unsafe.Add(a, uint32(b)))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bU = iT + (5 + fC ^ -1)
	if bU != 0 {
		goto eZ
	}
e0:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	do = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fD + do
	iW = int32(uint32(dn)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(iW)
	fE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fE + do
	fF = 63
	fG = 128
	iX = int32(uint32(dn)>>6)&fF | fG
	*(*uint8)(unsafe.Add(a, uint32(fE))) = uint8(iX)
	fH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fH + do
	iY = dn&fF | fG
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(iY)
	fI = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fI
	ak = fI
	goto E
e1:
	if uint32(bS) < 71 {
		goto aj
	}
	if 6 <= uint32((bS-97)&255) {
		goto a
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bT) {
		goto eY
	}
	if 10 <= uint32((bT-48)&255) {
		goto a
	}
	goto ai
e2:
	if uint32(bQ) < 71 {
		goto ak
	}
	if 6 <= uint32((bQ-97)&255) {
		goto a
	}
	goto ak
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(bR) <= 64 {
		goto e3
	}
	if uint32(bR) < 71 {
		goto bd
	}
	if 6 <= uint32((bR-97)&255) {
		goto a
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bS) {
		goto e1
	}
	if 10 <= uint32((bS-48)&255) {
		goto a
	}
	goto aj
be:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32(aj) <= 64 {
		goto e4
	}
	if uint32(aj) < 67 {
		goto bf
	}
	if 2 <= uint32((aj-97)&255) {
		goto a
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(bQ) {
		goto e2
	}
	if 10 <= uint32((bQ-48)&255) {
		goto a
	}
	goto ak
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if uint32(bP) <= 64 {
		goto e5
	}
	if uint32(bP) < 71 {
		goto x
	}
	if 6 <= uint32((bP-97)&255) {
		goto a
	}
	goto x
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	fu = Fn20289(m, b, 3, 1)
	a = m.M
	c = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, uint32(b)))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bN = iN + (5 + fv ^ -1)
	if bN != 0 {
		goto e6
	}
e7:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fw + fx
	iQ = int32(uint32(fu)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(iQ)
	fy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fy + fx
	iR = fu&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(fy))) = uint8(iR)
	fz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fz
	ak = fz
	goto E
e8:
	if uint32(bK) < 71 {
		goto al
	}
	if 6 <= uint32((bK-97)&255) {
		goto a
	}
	goto al
e9:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if uint32(bL) <= 64 {
		goto fa
	}
	if uint32(bL) < 71 {
		goto bg
	}
	if 6 <= uint32((bL-97)&255) {
		goto a
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 6
	m.StepsLeft = c - 1
	iJ = Fn20289(m, b, 2, 1)
	a = m.M
	c = m.StepsLeft
	iK = *(*int32)(unsafe.Add(a, uint32(b)))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = iK + (5 + fr ^ -1)
	if bM != 0 {
		goto fb
	}
fc:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fs + 1
	*(*uint8)(unsafe.Add(a, uint32(fs))) = uint8(iJ)
	ft = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ft
	ak = ft
	goto E
fd:
	if 6 <= uint32((S-97)&255) {
		goto a
	}
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	if 64 < uint32(bK) {
		goto e8
	}
	if 10 <= uint32((bK-48)&255) {
		goto a
	}
	goto al
fe:
	if uint32(bH) < 71 {
		goto A
	}
	if 6 <= uint32((bH-97)&255) {
		goto a
	}
	goto A
ff:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(ai) <= 64 {
		goto fg
	}
	if uint32(ai) < 71 {
		goto A
	}
	if 6 <= uint32((ai-97)&255) {
		goto a
	}
	goto A
fh:
	if 70 < uint32(S) {
		goto fd
	}
	if uint32(S) < 65 {
		goto a
	}
	goto x
br:
	bI = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if 48 <= uint32((iH+112)&255) {
		I = bI
		goto k
	}
	bJ = bI
	goto ar
fi:
	if dj&-32 != -96 {
		I = t
		goto k
	}
	bO = t
	aC = t
	goto Q
fj:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32(x) <= 68 {
		goto fk
	}
	if uint32(x) <= 99 {
		goto fl
	}
	if x == 100 {
		goto be
	}
	if uint32(x) < 103 {
		goto M
	}
	goto a
bs:
	bG = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	iG = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -64 <= iG {
		I = bG
		goto k
	}
	bJ = bG
	goto ar
fm:
	if -96 <= dj {
		I = t
		goto k
	}
	bO = t
	aC = t
	goto Q
fn:
	dl = f + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dl
	iF = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -64 <= iF {
		I = dl
		goto k
	}
	dm = dl
	goto as
aq:
	b0 = f + 1
	goto P
fo:
	if 194 <= uint32(r) {
		goto fn
	}
	goto aq
fp:
	dk = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if iE == 117 {
		goto fj
	}
	goto a9
bp:
	if uint32(r) <= 91 {
		goto fq
	}
	if r == 92 {
		goto fp
	}
	if base.I32_extend8_s(r) < 0 {
		goto fo
	}
fr:
	dm = f
	goto as
fq:
	if r != 34 {
		goto fr
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fn
	fo = f + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bE = fo + (fn + fp ^ -1)
	if bE != 0 {
		goto fs
	}
ft:
	l = 263
	goto e
fs:
	if bE != 0 {
		goto fu
	}
fv:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iC + bE
	goto ft
fu:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iB, fp, bE)
	goto fv
bq:
	t = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	dj = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if r == 224 {
		goto fi
	}
	if r == 237 {
		goto fm
	}
	if -64 <= dj {
		I = t
		goto k
	}
	bO = t
	aC = t
	goto Q
fk:
	if uint32(x) <= 57 {
		goto fw
	}
	if uint32(x) < 65 {
		goto a
	}
	if x != 68 {
		goto M
	}
	goto be
fw:
	if uint32(x) < 48 {
		goto a
	}
	if x != 48 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if 57 < uint32(S) {
		goto fh
	}
	if uint32(S) < 48 {
		goto a
	}
	if S == 48 {
		goto ff
	}
	if 56 <= uint32(S) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 4
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if 64 < uint32(bH) {
		goto fe
	}
	if 10 <= uint32((bH-48)&255) {
		goto a
	}
	goto A
fl:
	if 230 <= uint32((x-97)&255) {
		goto a
	}
	goto M
fg:
	if uint32(ai) < 48 {
		goto a
	}
	if uint32(ai) < 56 {
		goto e9
	}
	if 58 <= uint32(ai) {
		goto a
	}
	goto A
fa:
	if 10 <= uint32((bL-48)&255) {
		goto a
	}
	goto bg
fb:
	if bM != 0 {
		goto fx
	}
fy:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iM + bM
	goto fc
fx:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iL, fr, bM)
	goto fy
e6:
	if bN != 0 {
		goto fz
	}
fA:
	iP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iP + bN
	goto e7
fz:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iO, fv, bN)
	goto fA
e5:
	if 10 <= uint32((bP-48)&255) {
		goto a
	}
	goto x
e4:
	if uint32(aj) < 48 {
		goto a
	}
	if uint32(aj) < 56 {
		goto x
	}
	if 58 <= uint32(aj) {
		goto a
	}
	goto bf
e3:
	if 10 <= uint32((bR-48)&255) {
		goto a
	}
	goto bd
eZ:
	if bU != 0 {
		goto fB
	}
fC:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iV + bU
	goto e0
fB:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, iU, fC, bU)
	goto fC
eS:
	if uint32((bV-58)&255) < 246 {
		goto a
	}
	goto bb
eT:
	if uint32((bW-58)&255) < 246 {
		goto a
	}
	goto bc
eV:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	fL = aD - 48
	if uint32(fL&255) <= 9 {
		dv = fL
		goto bh
	}
	if uint32((aD-65)&255) <= 5 {
		goto fD
	}
	if 6 <= uint32((aD-97)&255) {
		goto fE
	}
	fM = aD - 87
fF:
	dv = fM
bh:
	dr = dq - 1
	ds = bX + 4
	du = int32(int64(dv<<(uint(bX)%32)) | int64(dt))
	dq = dr
	bX = ds
	dt = du
	goto eU
fD:
	dv = aD - 55
	goto bh
fE:
	fM = -1
	goto fF
eW:
	if bY != 0 {
		goto fG
	}
fH:
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i5 + bY
	goto eX
fG:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, i4, fN, bY)
	goto fH
eO:
	if b1 != 0 {
		goto fI
	}
fJ:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jd + b1
	goto eP
fI:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, jc, fV, b1)
	goto fJ
eQ:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fW + dy
	jf = 239
	*(*uint8)(unsafe.Add(a, uint32(fW))) = uint8(jf)
	fX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fX + dy
	jg = 191
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(jg)
	fY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fY + dy
	jh = 189
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(jh)
	goto eR
eH:
	if b2 != 0 {
		goto fK
	}
fL:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jk + b2
	goto eI
fK:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, jj, f0, b2)
	goto fL
w:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f1 + f2
	*(*uint8)(unsafe.Add(a, uint32(f1))) = uint8(U)
	jm = *(*int32)(unsafe.Add(a, uint32(b)))
	dz = jm + f2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dz
	*(*int32)(unsafe.Add(a, uint32(b))) = dz
	ak = dz
	goto E
eN:
	U = T
	goto w
eM:
	U = 12
	goto w
eL:
	U = 9
	goto w
eK:
	U = 13
	goto w
eJ:
	U = 10
	goto w
I:
	ky = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+3432)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(n)+3424)) = kz
	J = l
	goto O
bY:
	f5 = 0
	aE = f5
	b3 = f5
	goto aB
bZ:
	b9 = 257
	ca = s
	cb = n
	cc = y
	cd = C
	aM = D
	goto H
b0:
	kA = *(*int64)(unsafe.Add(a, uint32(n)+3432))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(n)+3424))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kB
	gA = b
	gB = -2
	gC = n
	gD = f6
	gE = C
	gF = D
	gG = X
	gH = u
	gI = L
	gJ = Y
	gK = s + 16
	goto aw
bX:
	gt = k - 32
	kd = *(*int32)(unsafe.Add(a, uint32(h)+96))
	m.StepsLeft = c - 1
	ke = m.T0[kd].(func(*base.Module, int32, int32, int32) int32)(m, h, gt, k)
	a = m.M
	c = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto d
	}
	if ke == -1 {
		goto h
	}
	kg = *(*int32)(unsafe.Add(a, uint32(k-24)))
	kh = *(*int32)(unsafe.Add(a, uint32(gt)))
	ki = *(*int32)(unsafe.Add(a, uint32(k-28)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ki
	*(*int32)(unsafe.Add(a, uint32(j))) = kh
	dF = kg
	goto R
bW:
	j7 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	m.StepsLeft = c - 1
	j8 = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto d
	}
	if j8 == -1 {
		goto h
	}
	ka = *(*int32)(unsafe.Add(a, uint32(h)+96))
	m.StepsLeft = c - 1
	kb = m.T0[ka].(func(*base.Module, int32, int32, int32) int32)(m, h, j, k)
	a = m.M
	c = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto d
	}
	if kb != -1 {
		goto f
	}
	goto h
bV:
	gs = *(*int32)(unsafe.Add(a, uint32(h)+92))
	if gs == 13252 {
		goto ay
	}
	m.StepsLeft = c - 1
	j5 = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto d
	}
	if j5 == -1 {
		goto h
	}
	goto f
bU:
	kH = *(*int64)(unsafe.Add(a, uint32(k-16)))
	j1 = *(*int32)(unsafe.Add(a, uint32(k-8)))
	j2 = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = j2 - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j1
	*(*int64)(unsafe.Add(a, uint32(j))) = kH
	gr = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if gr == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	j3 = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto d
	}
	if j3 == -1 {
		goto h
	}
	goto f
bT:
	gm = *(*int32)(unsafe.Add(a, uint32(h)+88))
	gn = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if gm <= gn {
		goto fM
	}
	gp = 0
fN:
	if gp != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = gn + 1
	gq = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if gq == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jZ = m.T0[gq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto d
	}
	if jZ == -1 {
		goto h
	}
	goto f
bS:
	gl = k + -64
	jS = *(*int32)(unsafe.Add(a, uint32(k-32)))
	jT = *(*int32)(unsafe.Add(a, uint32(h)+112))
	m.StepsLeft = c - 1
	jU = m.T0[jT].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, gl, jS, k)
	a = m.M
	c = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto d
	}
	if jU == -1 {
		goto h
	}
	jW = *(*int32)(unsafe.Add(a, uint32(k-56)))
	jX = *(*int32)(unsafe.Add(a, uint32(gl)))
	jY = *(*int32)(unsafe.Add(a, uint32(k-60)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = jY
	*(*int32)(unsafe.Add(a, uint32(j))) = jX
	dF = jW
	goto R
bR:
	jL = *(*int32)(unsafe.Add(a, uint32(h)+108))
	m.StepsLeft = c - 1
	jM = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto d
	}
	if jM == -1 {
		goto h
	}
	jO = *(*int32)(unsafe.Add(a, uint32(k-32)))
	jP = *(*int32)(unsafe.Add(a, uint32(h)+112))
	m.StepsLeft = c - 1
	jQ = m.T0[jP].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, jO, k)
	a = m.M
	c = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto d
	}
	if jQ == -1 {
		goto h
	}
	goto f
bQ:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+64)))
	gk = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if jI&1&base.B2i32(gk == 13251) != 0 {
		goto ay
	}
	m.StepsLeft = c - 1
	jJ = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto d
	}
	if jJ == -1 {
		goto h
	}
	goto f
bP:
	kG = *(*int64)(unsafe.Add(a, uint32(k-16)))
	jE = *(*int32)(unsafe.Add(a, uint32(k-8)))
	jF = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = jF - 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jE
	*(*int64)(unsafe.Add(a, uint32(j))) = kG
	gj = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if gj == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jG = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	c = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto d
	}
	if jG == -1 {
		goto h
	}
	goto f
bO:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+88))
	gg = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if gf <= gg {
		goto fO
	}
	gh = 0
fP:
	if gh != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = gg + 1
	gi = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if gi == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	jC = m.T0[gi].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto d
	}
	if jC == -1 {
		goto h
	}
	goto f
bN:
	gc = k - 16
	kE = *(*int64)(unsafe.Add(a, uint32(gc)))
	gd = k - 8
	jA = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = jA
	*(*int64)(unsafe.Add(a, uint32(j))) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(h)+80))
	jB = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge)+8)) = jB
	*(*int64)(unsafe.Add(a, uint32(ge))) = kF
	cg = al
	ch = b5
	ci = k
	cj = j
	ck = b6
	cl = b7
	cm = dE
	goto G
fO:
	gh = gf
	goto fP
fM:
	gp = gm
	goto fN
ax:
	gz = gy + 43825946
	goto bC
bA:
	gP = b9
	gQ = ce
	gR = cb
	gS = cf
	gT = aM
	gU = 1
	goto am
bt:
	if uint32(co) <= 266 {
		goto fQ
	}
	gY = 2
fR:
	m.StepsLeft = c - 1
	Fn20293(m, gY, cp+3424)
	a = m.M
	c = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto d
	}
	goto bu
fQ:
	ks = int32(*(*int8)(unsafe.Add(a, uint32(co)+uint32(_consts[29]))))
	gY = ks
	goto fR
bw:
	ku = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	kv = int32(*(*int8)(unsafe.Add(a, uint32(ku)+uint32(_consts[23]))))
	m.StepsLeft = c - 1
	Fn20293(m, kv, dJ)
	a = m.M
	c = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto d
	}
	dJ = dJ - 16
	cq = cq - 1
	goto bv
bx:
	m.StepsLeft = c - 1
	Fn23726(m, cn)
	a = m.M
	c = m.StepsLeft
	goto by
}
func Fn21349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, d0, f, d1, l, d2, aK, aO, d3, d4, aP, d5, aQ, d6, d7, d8 int32
	var d9, aR, ea, eb, ec, aS, aM, ed, aT, ee, ef, eg, eh, g, ei, aU int32
	var ej, ek, el, em, en, aV, eo, c, aW, ep, eq, er, d, es, et, n int32
	var eu, ev, ew, ex, ey, aX, ez, o, eA, eB, eC, eD, eE, aY, aZ, eF int32
	var p, eG, eH, eI, eJ, eK, a0, eL, q, eM, eN, eO, eP, eQ, a1, eR int32
	var r, eS, eT, eU, eV, eW, a2, a3, eX, s, eY, eZ, e0, e1, e2, a4 int32
	var e3, t, e4, e5, e6, e7, e8, a5, e9, u, fa, fb, fc, fd, fe, a6 int32
	var ff, v, fg, fh, fi, fj, fk, a7, fl, w, fm, fn, fo, fp, fq, a8 int32
	var a9, fr, x, fs, ft, fu, fv, fw, ba, fx, y, fy, fz, fA, fB, fC int32
	var bb, fD, z, fE, fF, fG, fH, fI, bc, bd, fJ, A, fK, fL, fM, fN int32
	var fO, be, fP, B, fQ, fR, fS, fT, fU, bf, fV, C, fW, fX, fY, fZ int32
	var f0, bg, f1, D, f2, f3, f4, f5, f6, bh, bi, f7, E, f8, f9, ga int32
	var gb, gc, bj, gd, F, ge, gf, gg, gh, gi, bk, gj, G, gk, gl, gm int32
	var gn, gp, bl, bm, gq, H, gr, gs, gt, gu, gv, bn, gw, I, gx, gy int32
	var gz, gA, gB, bo, gC, J, gD, gE, gF, gG, gH, bp, gI, K, gJ, gK int32
	var gL, gM, gN, bq, gO, L, gP, gQ, gR, gS, gT, br, gU, N, gV, gW int32
	var gX, gY, gZ, bs, bt, g0, O, g1, g2, g3, g4, g5, bu, g6, P, g7 int32
	var g8, g9, ha, hb, bv, hc, Q, hd, he, hf, hg, hh, bw, hi, R, hj int32
	var hk, hl, hm, hn, bx, ho, S, hp, hq, hr, hs, ht, by, hu, T, hv int32
	var hw, hx, hy, hz, bz, hA, U, hB, hC, hD, hE, hF, bA, bB, hG, V int32
	var hH, hI, hJ, hK, hL, bC, hM, W, hN, hO, hP, hQ, hR, bD, bE, hS int32
	var X, hT, hU, hV, hW, hX, bF, hY, Y, hZ, h0, h1, h2, h3, bG, h4 int32
	var Z, h5, h6, h7, h8, h9, bH, bI, ia, aa, ib, ic, id, ie, ig, bJ int32
	var ih, ab, ii, ij, ik, il, im, bK, in, ac, io, ip, iq, ir, is, bL int32
	var it, ad, iu, iv, iw, ix, iy, bM, iz, ae, iA, iB, iC, iD, iE, bN int32
	var iF, af, iG, iH, iI, iJ, iK, bO, iL, ag, iM, iN, iO, iP, iQ, bP int32
	var iR, ah, iS, iT, iU, iV, iW, bQ, iX, ai, iY, iZ, i0, i1, i2, bR int32
	var i3, aj, i4, i5, i6, i7, i8, bS, i9, ak, ja, jb, jc, jd, je, bT int32
	var jf, al, jg, jh, ji, jj, jk, bU, bV, jl, am, jm, jn, jo, jp, jq int32
	var bW, jr, an, js, jt, ju, jv, jw, bX, jx, ao, jy, jz, jA, jB, jC int32
	var bY, jD, ap, jE, jF, jG, jH, jI, bZ, jJ, aq, jK, jL, jM, jN, jO int32
	var b0, jP, ar, jQ, jR, jS, jT, jU, b1, jV, as, jW, jX, jY, jZ, j0 int32
	var b2, b3, j1, at, j2, j3, j4, j5, j6, b4, j7, au, j8, j9, ka, kb int32
	var kc, b5, kd, av, ke, kf, kg, kh, ki, b6, kj, aw, kk, kl, km, kn int32
	var ko, b7, b8, kp, ax, kq, kr, ks, kt, ku, b9, kv, ay, kw, kx, ky int32
	var kz, kA, ca, cb, kB, az, kC, kD, kE, kF, kG, cc, kH, aA, kI, kJ int32
	var kK, kL, kM, cd, j, kN, kO, kP, kQ, kR, aB, kS, kT, kU, kV, kW int32
	var ce, kX, aC, kY, kZ, k0, k1, k2, cf, cg, k3, aD, k4, k5, k6, k7 int32
	var k8, ch, k9, aE, la, lb, lc, ld, le, ci, lf, aF, lg, lh, li, lj int32
	var lk, cj, ck, ll, aG, lm, ln, lo, lp, lq, cl, lr, aH, ls, lt, lu int32
	var lv, lw, cm, lx, aI, ly, lz, lA, lB, lC, cn, co, lD, aJ, lE, lF int32
	var lG, lH, lI, cp, cq, lJ, cr, lK, lL, cs, lM, lN, lO, lP, ct, lQ int32
	var lR, cu, lS, lT, lU, cv, cw, lV, e, lW, cx, lX, lY, lZ, k, l2 int32
	var l3, h, l4, cy, cz, l5, l6, l7, l8, cA, cB, cC, cD, l9, ma, mb int32
	var cE, aL, mc, i, md, cF, me, mf, mg, mh, cG, cH, cI int32
	var cJ, mi, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int64
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d3, eg, ek, ev, eB, eH, eN, eT, eZ, e5, fb, fh, fn, ft, fz, fF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fL, fR, fX, f3, f9, gf, gl, gs, gy, gE, gK, gQ, gW, g2, g8, he
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hk, hq, hw, hC, hI, hO, hU, h0, h6, ic, ij, ip, iv, iB, iH, iN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iT, iZ, i5, jb, jh, jn, jt, jz, jF, jL, jR, jX, j3, j9, kf, kl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kr, kx, kD, kJ, kT, kZ, k5, lb, lh, ln, lt, lz, lF, lN, lT, l5
	_ = me
	aN = 0
	d0 = m.G0
	f = d0 - 400
	m.G0 = f
	d1 = m.G0
	l = d1 - 16
	m.G0 = l
	m.StepsLeft = b - 1
	Fn4555(m, 46128900, 266, aN, 1)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	aK = aN
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK != 3192 {
		goto aB
	}
	m.G0 = l + 16
	aP = 0
	m.StepsLeft = b - 1
	Fn4555(m, 46129268, aP, aP, 1)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	aQ = 0
	m.StepsLeft = b - 1
	Fn4555(m, 46129312, aQ, aQ, 1)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d7 = Fn108(m, 0, 14111, 8675797, l1)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = d7
	d9 = *(*int32)(unsafe.Add(a, _consts[33]))
	aR = f + 68
	base.MemoryFill(m, aR, int32(0), int32(332))
	ea = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	eb = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, 8573143, 12, 1)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(f)+388)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+308)) = 10686980
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = eb
	m.StepsLeft = b - 1
	aM = Fn781(m, aR, d9, aS)
	a = m.M
	b = m.StepsLeft
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cJ
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 4
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aT
	ee = *(*int32)(unsafe.Add(a, _consts[7]))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+108))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cJ
	m.StepsLeft = b - 1
	eg = Fn792(m, aM, ef, f+48, 2, aT, f+8)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 1
	m.StepsLeft = b - 1
	g = Fn4980(m, 32)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(g))) = 644245094401
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+25)) = uint8(aU)
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(ej)
	mi = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = mi
	cK = 558345748480
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cK
	*(*int64)(unsafe.Add(a, uint32(f))) = cK
	m.StepsLeft = b - 1
	ek = Fn792(m, aM, g, f+24, 1, aU, f)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if em&64 != 0 {
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	aV = en - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn23726(m, g)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, _consts[37])) = aM
	eo = m.G0
	c = eo - 2704
	m.G0 = c
	aW = c + 2372
	base.MemoryFill(m, aW, int32(0), int32(332))
	ep = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	eq = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, 8849858, 3, 1)
	a = m.M
	b = m.StepsLeft
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2692)) = 44639136
	*(*int32)(unsafe.Add(a, uint32(c)+2612)) = 10686980
	*(*int32)(unsafe.Add(a, uint32(c)+2376)) = eq
	m.StepsLeft = b - 1
	d = Fn781(m, aW, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2360)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2352)) = 0
	et = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	n = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, 8858044, 10, 1)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = cL
	*(*int64)(unsafe.Add(a, uint32(c)+2344)) = cL
	m.StepsLeft = b - 1
	ev = Fn805(m, d, n, c+2352, 1, 0, c+584)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ex&64 != 0 {
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = ey - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn23726(m, n)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+2336)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2328)) = 5
	ez = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	o = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, 8857295, 10, 1)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = cM
	*(*int64)(unsafe.Add(a, uint32(c)+2320)) = cM
	m.StepsLeft = b - 1
	eB = Fn805(m, d, o, c+2328, 1, 0, c+576)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if eD&64 != 0 {
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(o)))
	aY = eE - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn23726(m, o)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+2312)) = 4
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+2304)) = aZ
	eF = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	p = m.T0[eF].(func(*base.Module, int32, int32, int32) int32)(m, 8819089, 9, aZ)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = cN
	*(*int64)(unsafe.Add(a, uint32(c)+2296)) = cN
	m.StepsLeft = b - 1
	eH = Fn805(m, d, p, c+2304, 1, 0, c+568)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if eJ&64 != 0 {
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = eK - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn23726(m, p)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+2288)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2280)) = 2
	eL = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	q = m.T0[eL].(func(*base.Module, int32, int32, int32) int32)(m, 8839336, 9, 1)
	a = m.M
	b = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = cO
	*(*int64)(unsafe.Add(a, uint32(c)+2272)) = cO
	m.StepsLeft = b - 1
	eN = Fn805(m, d, q, c+2280, 1, 0, c+560)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if eP&64 != 0 {
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(q)))
	a1 = eQ - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn23726(m, q)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+2264)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2256)) = 3
	eR = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	r = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, 8889342, 9, 1)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = cP
	*(*int64)(unsafe.Add(a, uint32(c)+2248)) = cP
	m.StepsLeft = b - 1
	eT = Fn805(m, d, r, c+2256, 1, 0, c+552)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if eV&64 != 0 {
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = eW - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn23726(m, r)
	a = m.M
	b = m.StepsLeft
g:
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2240)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+2232)) = a3
	eX = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	s = m.T0[eX].(func(*base.Module, int32, int32, int32) int32)(m, 8820843, 10, 1)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = cQ
	*(*int64)(unsafe.Add(a, uint32(c)+2224)) = cQ
	m.StepsLeft = b - 1
	eZ = Fn805(m, d, s, c+2232, 1, 0, c+544)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if e1&64 != 0 {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	a4 = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn23726(m, s)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(c)+2216)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2208)) = -2147483648
	e3 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	t = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, 8816932, 18, 1)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = cR
	*(*int64)(unsafe.Add(a, uint32(c)+2200)) = cR
	m.StepsLeft = b - 1
	e5 = Fn805(m, d, t, c+2208, 1, 0, c+536)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if e7&64 != 0 {
		goto i
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a5 = e8 - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn23726(m, t)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(c)+2192)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2184)) = 1073741824
	e9 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	u = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, 8856737, 14, 1)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = cS
	*(*int64)(unsafe.Add(a, uint32(c)+2176)) = cS
	m.StepsLeft = b - 1
	fb = Fn805(m, d, u, c+2184, 1, 0, c+528)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if fd&64 != 0 {
		goto j
	}
	fe = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = fe - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn23726(m, u)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+2168)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2160)) = 536870912
	ff = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	v = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, 8846270, 14, 1)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cT = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = cT
	*(*int64)(unsafe.Add(a, uint32(c)+2152)) = cT
	m.StepsLeft = b - 1
	fh = Fn805(m, d, v, c+2160, 1, 0, c+520)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if fj&64 != 0 {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(v)))
	a7 = fk - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn23726(m, v)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(c)+2144)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2136)) = 0
	fl = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	w = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, 8886474, 15, 1)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = cU
	*(*int64)(unsafe.Add(a, uint32(c)+2128)) = cU
	m.StepsLeft = b - 1
	fn = Fn805(m, d, w, c+2136, 1, 0, c+512)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if fp&64 != 0 {
		goto l
	}
	fq = *(*int32)(unsafe.Add(a, uint32(w)))
	a8 = fq - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn23726(m, w)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+2120)) = 4
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+2112)) = a9
	fr = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	x = m.T0[fr].(func(*base.Module, int32, int32, int32) int32)(m, 8879087, 14, a9)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	cV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = cV
	*(*int64)(unsafe.Add(a, uint32(c)+2104)) = cV
	m.StepsLeft = b - 1
	ft = Fn805(m, d, x, c+2112, 1, 0, c+504)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if fv&64 != 0 {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(x)))
	ba = fw - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn23726(m, x)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+2096)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2088)) = 2
	fx = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	y = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, 8874840, 18, 1)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	cW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = cW
	*(*int64)(unsafe.Add(a, uint32(c)+2080)) = cW
	m.StepsLeft = b - 1
	fz = Fn805(m, d, y, c+2088, 1, 0, c+496)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if fB&64 != 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	bb = fC - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn23726(m, y)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(c)+2072)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2064)) = 3
	fD = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	z = m.T0[fD].(func(*base.Module, int32, int32, int32) int32)(m, 8817256, 19, 1)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	cX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = cX
	*(*int64)(unsafe.Add(a, uint32(c)+2056)) = cX
	m.StepsLeft = b - 1
	fF = Fn805(m, d, z, c+2064, 1, 0, c+488)
	a = m.M
	b = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if fH&64 != 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(z)))
	bc = fI - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn23726(m, z)
	a = m.M
	b = m.StepsLeft
o:
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2048)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+2040)) = bd
	fJ = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	A = m.T0[fJ].(func(*base.Module, int32, int32, int32) int32)(m, 8874820, 19, 1)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = cY
	*(*int64)(unsafe.Add(a, uint32(c)+2032)) = cY
	m.StepsLeft = b - 1
	fL = Fn805(m, d, A, c+2040, 1, 0, c+480)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if fN&64 != 0 {
		goto p
	}
	fO = *(*int32)(unsafe.Add(a, uint32(A)))
	be = fO - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn23726(m, A)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+2024)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+2016)) = 5
	fP = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	B = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, 8817235, 20, 1)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = cZ
	*(*int64)(unsafe.Add(a, uint32(c)+2008)) = cZ
	m.StepsLeft = b - 1
	fR = Fn805(m, d, B, c+2016, 1, 0, c+472)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if fT&64 != 0 {
		goto q
	}
	fU = *(*int32)(unsafe.Add(a, uint32(B)))
	bf = fU - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn23726(m, B)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(c)+2000)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1992)) = 6
	fV = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	C = m.T0[fV].(func(*base.Module, int32, int32, int32) int32)(m, 8871858, 19, 1)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	c0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = c0
	*(*int64)(unsafe.Add(a, uint32(c)+1984)) = c0
	m.StepsLeft = b - 1
	fX = Fn805(m, d, C, c+1992, 1, 0, c+464)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if fZ&64 != 0 {
		goto r
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(C)))
	bg = f0 - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn23726(m, C)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(c)+1976)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1968)) = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	D = m.T0[f1].(func(*base.Module, int32, int32, int32) int32)(m, 8821293, 13, 1)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	c1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = c1
	*(*int64)(unsafe.Add(a, uint32(c)+1960)) = c1
	m.StepsLeft = b - 1
	f3 = Fn805(m, d, D, c+1968, 1, 0, c+456)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if f5&64 != 0 {
		goto s
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(D)))
	bh = f6 - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn23726(m, D)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(c)+1952)) = 4
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1944)) = bi
	f7 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	E = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, 8809953, 10, bi)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	c2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = c2
	*(*int64)(unsafe.Add(a, uint32(c)+1936)) = c2
	m.StepsLeft = b - 1
	f9 = Fn805(m, d, E, c+1944, 1, 0, c+448)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if gb&64 != 0 {
		goto t
	}
	gc = *(*int32)(unsafe.Add(a, uint32(E)))
	bj = gc - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn23726(m, E)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+1928)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1920)) = 2
	gd = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	F = m.T0[gd].(func(*base.Module, int32, int32, int32) int32)(m, 8886458, 11, 1)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	c3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = c3
	*(*int64)(unsafe.Add(a, uint32(c)+1912)) = c3
	m.StepsLeft = b - 1
	gf = Fn805(m, d, F, c+1920, 1, 0, c+440)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if gh&64 != 0 {
		goto u
	}
	gi = *(*int32)(unsafe.Add(a, uint32(F)))
	bk = gi - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn23726(m, F)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(c)+1904)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1896)) = 3
	gj = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	G = m.T0[gj].(func(*base.Module, int32, int32, int32) int32)(m, 8854948, 9, 1)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	c4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = c4
	*(*int64)(unsafe.Add(a, uint32(c)+1888)) = c4
	m.StepsLeft = b - 1
	gl = Fn805(m, d, G, c+1896, 1, 0, c+432)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if gn&64 != 0 {
		goto v
	}
	gp = *(*int32)(unsafe.Add(a, uint32(G)))
	bl = gp - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn23726(m, G)
	a = m.M
	b = m.StepsLeft
v:
	bm = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1880)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+1872)) = bm
	gq = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	H = m.T0[gq].(func(*base.Module, int32, int32, int32) int32)(m, 8864037, 10, 1)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	c5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = c5
	*(*int64)(unsafe.Add(a, uint32(c)+1864)) = c5
	m.StepsLeft = b - 1
	gs = Fn805(m, d, H, c+1872, 1, 0, c+424)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if gu&64 != 0 {
		goto w
	}
	gv = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = gv - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn23726(m, H)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(c)+1856)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1848)) = 5
	gw = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	I = m.T0[gw].(func(*base.Module, int32, int32, int32) int32)(m, 8862320, 9, 1)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	c6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = c6
	*(*int64)(unsafe.Add(a, uint32(c)+1840)) = c6
	m.StepsLeft = b - 1
	gy = Fn805(m, d, I, c+1848, 1, 0, c+416)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if gA&64 != 0 {
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(I)))
	bo = gB - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn23726(m, I)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(c)+1832)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1824)) = 6
	gC = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	J = m.T0[gC].(func(*base.Module, int32, int32, int32) int32)(m, 8881830, 11, 1)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	c7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = c7
	*(*int64)(unsafe.Add(a, uint32(c)+1816)) = c7
	m.StepsLeft = b - 1
	gE = Fn805(m, d, J, c+1824, 1, 0, c+408)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if gG&64 != 0 {
		goto y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(J)))
	bp = gH - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn23726(m, J)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(c)+1808)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1800)) = 7
	gI = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	K = m.T0[gI].(func(*base.Module, int32, int32, int32) int32)(m, 8852716, 12, 1)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	c8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = c8
	*(*int64)(unsafe.Add(a, uint32(c)+1792)) = c8
	m.StepsLeft = b - 1
	gK = Fn805(m, d, K, c+1800, 1, 0, c+400)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if gM&64 != 0 {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(K)))
	bq = gN - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn23726(m, K)
	a = m.M
	b = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(c)+1784)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1776)) = 8
	gO = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	L = m.T0[gO].(func(*base.Module, int32, int32, int32) int32)(m, 8832841, 11, 1)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	c9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = c9
	*(*int64)(unsafe.Add(a, uint32(c)+1768)) = c9
	m.StepsLeft = b - 1
	gQ = Fn805(m, d, L, c+1776, 1, 0, c+392)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if gS&64 != 0 {
		goto A
	}
	gT = *(*int32)(unsafe.Add(a, uint32(L)))
	br = gT - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn23726(m, L)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, uint32(c)+1760)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1752)) = 9
	gU = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	N = m.T0[gU].(func(*base.Module, int32, int32, int32) int32)(m, 8848862, 10, 1)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	da = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = da
	*(*int64)(unsafe.Add(a, uint32(c)+1744)) = da
	m.StepsLeft = b - 1
	gW = Fn805(m, d, N, c+1752, 1, 0, c+384)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if gY&64 != 0 {
		goto B
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(N)))
	bs = gZ - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn23726(m, N)
	a = m.M
	b = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(c)+1736)) = 4
	bt = 10
	*(*int32)(unsafe.Add(a, uint32(c)+1728)) = bt
	g0 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	O = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, 8886591, bt, 1)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	db = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = db
	*(*int64)(unsafe.Add(a, uint32(c)+1720)) = db
	m.StepsLeft = b - 1
	g2 = Fn805(m, d, O, c+1728, 1, 0, c+376)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if g4&64 != 0 {
		goto C
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(O)))
	bu = g5 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn23726(m, O)
	a = m.M
	b = m.StepsLeft
C:
	*(*int32)(unsafe.Add(a, uint32(c)+1712)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1704)) = 32
	g6 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	P = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, 8847065, 11, 1)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = dc
	*(*int64)(unsafe.Add(a, uint32(c)+1696)) = dc
	m.StepsLeft = b - 1
	g8 = Fn805(m, d, P, c+1704, 1, 0, c+368)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if ha&64 != 0 {
		goto D
	}
	hb = *(*int32)(unsafe.Add(a, uint32(P)))
	bv = hb - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = bv
	if bv != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn23726(m, P)
	a = m.M
	b = m.StepsLeft
D:
	*(*int32)(unsafe.Add(a, uint32(c)+1688)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1680)) = 64
	hc = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	Q = m.T0[hc].(func(*base.Module, int32, int32, int32) int32)(m, 8872638, 12, 1)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = dd
	*(*int64)(unsafe.Add(a, uint32(c)+1672)) = dd
	m.StepsLeft = b - 1
	he = Fn805(m, d, Q, c+1680, 1, 0, c+360)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if hg&64 != 0 {
		goto E
	}
	hh = *(*int32)(unsafe.Add(a, uint32(Q)))
	bw = hh - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn23726(m, Q)
	a = m.M
	b = m.StepsLeft
E:
	*(*int32)(unsafe.Add(a, uint32(c)+1664)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1656)) = 12
	hi = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	R = m.T0[hi].(func(*base.Module, int32, int32, int32) int32)(m, 8843531, 14, 1)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	de = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = de
	*(*int64)(unsafe.Add(a, uint32(c)+1648)) = de
	m.StepsLeft = b - 1
	hk = Fn805(m, d, R, c+1656, 1, 0, c+352)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if hm&64 != 0 {
		goto F
	}
	hn = *(*int32)(unsafe.Add(a, uint32(R)))
	bx = hn - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn23726(m, R)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, uint32(c)+1640)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1632)) = 128
	ho = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	S = m.T0[ho].(func(*base.Module, int32, int32, int32) int32)(m, 8875304, 15, 1)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	df = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = df
	*(*int64)(unsafe.Add(a, uint32(c)+1624)) = df
	m.StepsLeft = b - 1
	hq = Fn805(m, d, S, c+1632, 1, 0, c+344)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if hs&64 != 0 {
		goto G
	}
	ht = *(*int32)(unsafe.Add(a, uint32(S)))
	by = ht - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = by
	if by != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn23726(m, S)
	a = m.M
	b = m.StepsLeft
G:
	*(*int32)(unsafe.Add(a, uint32(c)+1616)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1608)) = 512
	hu = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	T = m.T0[hu].(func(*base.Module, int32, int32, int32) int32)(m, 8871911, 15, 1)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	dg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = dg
	*(*int64)(unsafe.Add(a, uint32(c)+1600)) = dg
	m.StepsLeft = b - 1
	hw = Fn805(m, d, T, c+1608, 1, 0, c+336)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if hy&64 != 0 {
		goto H
	}
	hz = *(*int32)(unsafe.Add(a, uint32(T)))
	bz = hz - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	if bz != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn23726(m, T)
	a = m.M
	b = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1584)) = 256
	hA = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	U = m.T0[hA].(func(*base.Module, int32, int32, int32) int32)(m, 8873458, 16, 1)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	dh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = dh
	*(*int64)(unsafe.Add(a, uint32(c)+1576)) = dh
	m.StepsLeft = b - 1
	hC = Fn805(m, d, U, c+1584, 1, 0, c+328)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if hE&64 != 0 {
		goto I
	}
	hF = *(*int32)(unsafe.Add(a, uint32(U)))
	bA = hF - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	if bA != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn23726(m, U)
	a = m.M
	b = m.StepsLeft
I:
	*(*int32)(unsafe.Add(a, uint32(c)+1568)) = 4
	bB = 11
	*(*int32)(unsafe.Add(a, uint32(c)+1560)) = bB
	hG = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	V = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, 8884796, bB, 1)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	di = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = di
	*(*int64)(unsafe.Add(a, uint32(c)+1552)) = di
	m.StepsLeft = b - 1
	hI = Fn805(m, d, V, c+1560, 1, 0, c+320)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if hK&64 != 0 {
		goto J
	}
	hL = *(*int32)(unsafe.Add(a, uint32(V)))
	bC = hL - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bC
	if bC != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn23726(m, V)
	a = m.M
	b = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(c)+1544)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1536)) = 0
	hM = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	W = m.T0[hM].(func(*base.Module, int32, int32, int32) int32)(m, 8821645, 15, 1)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	dj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = dj
	*(*int64)(unsafe.Add(a, uint32(c)+1528)) = dj
	m.StepsLeft = b - 1
	hO = Fn805(m, d, W, c+1536, 1, 0, c+312)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if hQ&64 != 0 {
		goto K
	}
	hR = *(*int32)(unsafe.Add(a, uint32(W)))
	bD = hR - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn23726(m, W)
	a = m.M
	b = m.StepsLeft
K:
	*(*int32)(unsafe.Add(a, uint32(c)+1520)) = 4
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(c)+1512)) = bE
	hS = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	X = m.T0[hS].(func(*base.Module, int32, int32, int32) int32)(m, 8866450, 13, bE)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	dk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = dk
	*(*int64)(unsafe.Add(a, uint32(c)+1504)) = dk
	m.StepsLeft = b - 1
	hU = Fn805(m, d, X, c+1512, 1, 0, c+304)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if hW&64 != 0 {
		goto L
	}
	hX = *(*int32)(unsafe.Add(a, uint32(X)))
	bF = hX - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	if bF != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn23726(m, X)
	a = m.M
	b = m.StepsLeft
L:
	*(*int32)(unsafe.Add(a, uint32(c)+1496)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1488)) = 2
	hY = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	Y = m.T0[hY].(func(*base.Module, int32, int32, int32) int32)(m, 8816977, 12, 1)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	dl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = dl
	*(*int64)(unsafe.Add(a, uint32(c)+1480)) = dl
	m.StepsLeft = b - 1
	h0 = Fn805(m, d, Y, c+1488, 1, 0, c+296)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if h2&64 != 0 {
		goto M
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	bG = h3 - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bG
	if bG != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn23726(m, Y)
	a = m.M
	b = m.StepsLeft
M:
	*(*int32)(unsafe.Add(a, uint32(c)+1472)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1464)) = 3
	h4 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	Z = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, 8879631, 12, 1)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	dm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = dm
	*(*int64)(unsafe.Add(a, uint32(c)+1456)) = dm
	m.StepsLeft = b - 1
	h6 = Fn805(m, d, Z, c+1464, 1, 0, c+288)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if h8&64 != 0 {
		goto N
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	bH = h9 - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH
	if bH != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn23726(m, Z)
	a = m.M
	b = m.StepsLeft
N:
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1448)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+1440)) = bI
	ia = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aa = m.T0[ia].(func(*base.Module, int32, int32, int32) int32)(m, 8852295, 19, 1)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	dn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = dn
	*(*int64)(unsafe.Add(a, uint32(c)+1432)) = dn
	m.StepsLeft = b - 1
	ic = Fn805(m, d, aa, c+1440, 1, 0, c+280)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if ie&64 != 0 {
		goto O
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aa)))
	bJ = ig - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ
	if bJ != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn23726(m, aa)
	a = m.M
	b = m.StepsLeft
O:
	*(*int32)(unsafe.Add(a, uint32(c)+1424)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1416)) = 5
	ih = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ab = m.T0[ih].(func(*base.Module, int32, int32, int32) int32)(m, 8852205, 19, 1)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	do = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = do
	*(*int64)(unsafe.Add(a, uint32(c)+1408)) = do
	m.StepsLeft = b - 1
	ij = Fn805(m, d, ab, c+1416, 1, 0, c+272)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if il&64 != 0 {
		goto P
	}
	im = *(*int32)(unsafe.Add(a, uint32(ab)))
	bK = im - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bK
	if bK != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn23726(m, ab)
	a = m.M
	b = m.StepsLeft
P:
	*(*int32)(unsafe.Add(a, uint32(c)+1400)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1392)) = 6
	in = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ac = m.T0[in].(func(*base.Module, int32, int32, int32) int32)(m, 8849427, 16, 1)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	dp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = dp
	*(*int64)(unsafe.Add(a, uint32(c)+1384)) = dp
	m.StepsLeft = b - 1
	ip = Fn805(m, d, ac, c+1392, 1, 0, c+264)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if ir&64 != 0 {
		goto Q
	}
	is = *(*int32)(unsafe.Add(a, uint32(ac)))
	bL = is - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bL
	if bL != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn23726(m, ac)
	a = m.M
	b = m.StepsLeft
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+1376)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1368)) = 7
	it = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ad = m.T0[it].(func(*base.Module, int32, int32, int32) int32)(m, 8831173, 22, 1)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	dq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = dq
	*(*int64)(unsafe.Add(a, uint32(c)+1360)) = dq
	m.StepsLeft = b - 1
	iv = Fn805(m, d, ad, c+1368, 1, 0, c+256)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if ix&64 != 0 {
		goto R
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ad)))
	bM = iy - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM
	if bM != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn23726(m, ad)
	a = m.M
	b = m.StepsLeft
R:
	*(*int32)(unsafe.Add(a, uint32(c)+1352)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1344)) = 8
	iz = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ae = m.T0[iz].(func(*base.Module, int32, int32, int32) int32)(m, 8874521, 9, 1)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	dr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = dr
	*(*int64)(unsafe.Add(a, uint32(c)+1336)) = dr
	m.StepsLeft = b - 1
	iB = Fn805(m, d, ae, c+1344, 1, 0, c+248)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if iD&64 != 0 {
		goto S
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ae)))
	bN = iE - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bN
	if bN != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn23726(m, ae)
	a = m.M
	b = m.StepsLeft
S:
	*(*int32)(unsafe.Add(a, uint32(c)+1328)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1320)) = 9
	iF = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	af = m.T0[iF].(func(*base.Module, int32, int32, int32) int32)(m, 8876804, 16, 1)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	ds = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = ds
	*(*int64)(unsafe.Add(a, uint32(c)+1312)) = ds
	m.StepsLeft = b - 1
	iH = Fn805(m, d, af, c+1320, 1, 0, c+240)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if iJ&64 != 0 {
		goto T
	}
	iK = *(*int32)(unsafe.Add(a, uint32(af)))
	bO = iK - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = bO
	if bO != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn23726(m, af)
	a = m.M
	b = m.StepsLeft
T:
	*(*int32)(unsafe.Add(a, uint32(c)+1304)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1296)) = 10
	iL = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ag = m.T0[iL].(func(*base.Module, int32, int32, int32) int32)(m, 8841153, 11, 1)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	dt = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = dt
	*(*int64)(unsafe.Add(a, uint32(c)+1288)) = dt
	m.StepsLeft = b - 1
	iN = Fn805(m, d, ag, c+1296, 1, 0, c+232)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if iP&64 != 0 {
		goto U
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	bP = iQ - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP
	if bP != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn23726(m, ag)
	a = m.M
	b = m.StepsLeft
U:
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1272)) = 11
	iR = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ah = m.T0[iR].(func(*base.Module, int32, int32, int32) int32)(m, 8835699, 17, 1)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	du = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = du
	*(*int64)(unsafe.Add(a, uint32(c)+1264)) = du
	m.StepsLeft = b - 1
	iT = Fn805(m, d, ah, c+1272, 1, 0, c+224)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if iV&64 != 0 {
		goto V
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ah)))
	bQ = iW - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bQ
	if bQ != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn23726(m, ah)
	a = m.M
	b = m.StepsLeft
V:
	*(*int32)(unsafe.Add(a, uint32(c)+1256)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1248)) = 12
	iX = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ai = m.T0[iX].(func(*base.Module, int32, int32, int32) int32)(m, 8819317, 15, 1)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	dv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = dv
	*(*int64)(unsafe.Add(a, uint32(c)+1240)) = dv
	m.StepsLeft = b - 1
	iZ = Fn805(m, d, ai, c+1248, 1, 0, c+216)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if i1&64 != 0 {
		goto W
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	bR = i2 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bR
	if bR != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn23726(m, ai)
	a = m.M
	b = m.StepsLeft
W:
	*(*int32)(unsafe.Add(a, uint32(c)+1232)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1224)) = 13
	i3 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aj = m.T0[i3].(func(*base.Module, int32, int32, int32) int32)(m, 8832661, 20, 1)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	dw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = dw
	*(*int64)(unsafe.Add(a, uint32(c)+1216)) = dw
	m.StepsLeft = b - 1
	i5 = Fn805(m, d, aj, c+1224, 1, 0, c+208)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if i7&64 != 0 {
		goto X
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	bS = i8 - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bS
	if bS != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn23726(m, aj)
	a = m.M
	b = m.StepsLeft
X:
	*(*int32)(unsafe.Add(a, uint32(c)+1208)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1200)) = 14
	i9 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ak = m.T0[i9].(func(*base.Module, int32, int32, int32) int32)(m, 8837207, 22, 1)
	a = m.M
	b = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	dx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = dx
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = dx
	m.StepsLeft = b - 1
	jb = Fn805(m, d, ak, c+1200, 1, 0, c+200)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if jd&64 != 0 {
		goto Y
	}
	je = *(*int32)(unsafe.Add(a, uint32(ak)))
	bT = je - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bT
	if bT != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn23726(m, ak)
	a = m.M
	b = m.StepsLeft
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+1184)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1176)) = 15
	jf = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	al = m.T0[jf].(func(*base.Module, int32, int32, int32) int32)(m, 8837182, 24, 1)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	dy = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = dy
	*(*int64)(unsafe.Add(a, uint32(c)+1168)) = dy
	m.StepsLeft = b - 1
	jh = Fn805(m, d, al, c+1176, 1, 0, c+192)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if jj&64 != 0 {
		goto Z
	}
	jk = *(*int32)(unsafe.Add(a, uint32(al)))
	bU = jk - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bU
	if bU != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn23726(m, al)
	a = m.M
	b = m.StepsLeft
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+1160)) = 4
	bV = 16
	*(*int32)(unsafe.Add(a, uint32(c)+1152)) = bV
	jl = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	am = m.T0[jl].(func(*base.Module, int32, int32, int32) int32)(m, 8876848, bV, 1)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	dz = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = dz
	*(*int64)(unsafe.Add(a, uint32(c)+1144)) = dz
	m.StepsLeft = b - 1
	jn = Fn805(m, d, am, c+1152, 1, 0, c+184)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if jp&64 != 0 {
		goto aa
	}
	jq = *(*int32)(unsafe.Add(a, uint32(am)))
	bW = jq - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = bW
	if bW != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn23726(m, am)
	a = m.M
	b = m.StepsLeft
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+1136)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = 17
	jr = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	an = m.T0[jr].(func(*base.Module, int32, int32, int32) int32)(m, 8837628, 22, 1)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	dA = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = dA
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = dA
	m.StepsLeft = b - 1
	jt = Fn805(m, d, an, c+1128, 1, 0, c+176)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if jv&64 != 0 {
		goto ab
	}
	jw = *(*int32)(unsafe.Add(a, uint32(an)))
	bX = jw - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bX
	if bX != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn23726(m, an)
	a = m.M
	b = m.StepsLeft
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+1112)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1104)) = 18
	jx = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ao = m.T0[jx].(func(*base.Module, int32, int32, int32) int32)(m, 8853469, 19, 1)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	dB = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = dB
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = dB
	m.StepsLeft = b - 1
	jz = Fn805(m, d, ao, c+1104, 1, 0, c+168)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if jB&64 != 0 {
		goto ac
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ao)))
	bY = jC - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bY
	if bY != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn23726(m, ao)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+1088)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1080)) = 20
	jD = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ap = m.T0[jD].(func(*base.Module, int32, int32, int32) int32)(m, 8837020, 21, 1)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	dC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = dC
	*(*int64)(unsafe.Add(a, uint32(c)+1072)) = dC
	m.StepsLeft = b - 1
	jF = Fn805(m, d, ap, c+1080, 1, 0, c+160)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if jH&64 != 0 {
		goto ad
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ap)))
	bZ = jI - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bZ
	if bZ != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn23726(m, ap)
	a = m.M
	b = m.StepsLeft
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+1064)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1056)) = 19
	jJ = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aq = m.T0[jJ].(func(*base.Module, int32, int32, int32) int32)(m, 8879593, 23, 1)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	dD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = dD
	*(*int64)(unsafe.Add(a, uint32(c)+1048)) = dD
	m.StepsLeft = b - 1
	jL = Fn805(m, d, aq, c+1056, 1, 0, c+152)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if jN&64 != 0 {
		goto ae
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aq)))
	b0 = jO - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b0
	if b0 != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn23726(m, aq)
	a = m.M
	b = m.StepsLeft
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+1040)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1032)) = 21
	jP = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ar = m.T0[jP].(func(*base.Module, int32, int32, int32) int32)(m, 8856348, 22, 1)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	dE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = dE
	*(*int64)(unsafe.Add(a, uint32(c)+1024)) = dE
	m.StepsLeft = b - 1
	jR = Fn805(m, d, ar, c+1032, 1, 0, c+144)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if jT&64 != 0 {
		goto af
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ar)))
	b1 = jU - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b1
	if b1 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn23726(m, ar)
	a = m.M
	b = m.StepsLeft
af:
	*(*int32)(unsafe.Add(a, uint32(c)+1016)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+1008)) = 0
	jV = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	as = m.T0[jV].(func(*base.Module, int32, int32, int32) int32)(m, 8820313, 14, 1)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	dF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = dF
	*(*int64)(unsafe.Add(a, uint32(c)+1000)) = dF
	m.StepsLeft = b - 1
	jX = Fn805(m, d, as, c+1008, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if jZ&64 != 0 {
		goto ag
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(as)))
	b2 = j0 - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = b2
	if b2 != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn23726(m, as)
	a = m.M
	b = m.StepsLeft
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+992)) = 4
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+984)) = b3
	j1 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	at = m.T0[j1].(func(*base.Module, int32, int32, int32) int32)(m, 8868784, 15, b3)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	dG = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = dG
	*(*int64)(unsafe.Add(a, uint32(c)+976)) = dG
	m.StepsLeft = b - 1
	j3 = Fn805(m, d, at, c+984, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if j5&64 != 0 {
		goto ah
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(at)))
	b4 = j6 - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = b4
	if b4 != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn23726(m, at)
	a = m.M
	b = m.StepsLeft
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+968)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+960)) = 2
	j7 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	au = m.T0[j7].(func(*base.Module, int32, int32, int32) int32)(m, 8850796, 17, 1)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	dH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = dH
	*(*int64)(unsafe.Add(a, uint32(c)+952)) = dH
	m.StepsLeft = b - 1
	j9 = Fn805(m, d, au, c+960, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if kb&64 != 0 {
		goto ai
	}
	kc = *(*int32)(unsafe.Add(a, uint32(au)))
	b5 = kc - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = b5
	if b5 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn23726(m, au)
	a = m.M
	b = m.StepsLeft
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+944)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+936)) = 0
	kd = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	av = m.T0[kd].(func(*base.Module, int32, int32, int32) int32)(m, 8859886, 12, 1)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	dI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = dI
	*(*int64)(unsafe.Add(a, uint32(c)+928)) = dI
	m.StepsLeft = b - 1
	kf = Fn805(m, d, av, c+936, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	if kh&64 != 0 {
		goto aj
	}
	ki = *(*int32)(unsafe.Add(a, uint32(av)))
	b6 = ki - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = b6
	if b6 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn23726(m, av)
	a = m.M
	b = m.StepsLeft
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+920)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+912)) = 2
	kj = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aw = m.T0[kj].(func(*base.Module, int32, int32, int32) int32)(m, 8843621, 10, 1)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	dJ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = dJ
	*(*int64)(unsafe.Add(a, uint32(c)+904)) = dJ
	m.StepsLeft = b - 1
	kl = Fn805(m, d, aw, c+912, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if kn&64 != 0 {
		goto ak
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aw)))
	b7 = ko - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = b7
	if b7 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn23726(m, aw)
	a = m.M
	b = m.StepsLeft
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+896)) = 4
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+888)) = b8
	kp = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ax = m.T0[kp].(func(*base.Module, int32, int32, int32) int32)(m, 8844685, 10, b8)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	dK = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = dK
	*(*int64)(unsafe.Add(a, uint32(c)+880)) = dK
	m.StepsLeft = b - 1
	kr = Fn805(m, d, ax, c+888, 1, 0, c+96)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if kt&64 != 0 {
		goto al
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ax)))
	b9 = ku - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = b9
	if b9 != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn23726(m, ax)
	a = m.M
	b = m.StepsLeft
al:
	*(*int32)(unsafe.Add(a, uint32(c)+872)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+864)) = 0
	kv = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ay = m.T0[kv].(func(*base.Module, int32, int32, int32) int32)(m, 8859873, 12, 1)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	dL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dL
	*(*int64)(unsafe.Add(a, uint32(c)+856)) = dL
	m.StepsLeft = b - 1
	kx = Fn805(m, d, ay, c+864, 1, 0, c+88)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if kz&64 != 0 {
		goto am
	}
	kA = *(*int32)(unsafe.Add(a, uint32(ay)))
	ca = kA - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ca
	if ca != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn23726(m, ay)
	a = m.M
	b = m.StepsLeft
am:
	*(*int32)(unsafe.Add(a, uint32(c)+848)) = 4
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(c)+840)) = cb
	kB = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	az = m.T0[kB].(func(*base.Module, int32, int32, int32) int32)(m, 8867624, 17, cb)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	dM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dM
	*(*int64)(unsafe.Add(a, uint32(c)+832)) = dM
	m.StepsLeft = b - 1
	kD = Fn805(m, d, az, c+840, 1, 0, c+80)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if kF&64 != 0 {
		goto an
	}
	kG = *(*int32)(unsafe.Add(a, uint32(az)))
	cc = kG - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = cc
	if cc != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn23726(m, az)
	a = m.M
	b = m.StepsLeft
an:
	*(*int32)(unsafe.Add(a, uint32(c)+824)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = 2
	kH = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aA = m.T0[kH].(func(*base.Module, int32, int32, int32) int32)(m, 8867818, 14, 1)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	dN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dN
	*(*int64)(unsafe.Add(a, uint32(c)+808)) = dN
	m.StepsLeft = b - 1
	kJ = Fn805(m, d, aA, c+816, 1, 0, c+72)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if kL&64 != 0 {
		goto ao
	}
	kM = *(*int32)(unsafe.Add(a, uint32(aA)))
	cd = kM - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cd
	if cd != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn23726(m, aA)
	a = m.M
	b = m.StepsLeft
ao:
	m.StepsLeft = b - 1
	j = Fn4980(m, 24)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+21)) = uint8(kO)
	kP = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = kP
	kQ = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(kQ)
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+792)) = j
	kR = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aB = m.T0[kR].(func(*base.Module, int32, int32, int32) int32)(m, 8875629, 8, 1)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	dO = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dO
	*(*int64)(unsafe.Add(a, uint32(c)+784)) = dO
	m.StepsLeft = b - 1
	kT = Fn805(m, d, aB, c+792, 1, 0, c - -64)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if kV&64 != 0 {
		goto ap
	}
	kW = *(*int32)(unsafe.Add(a, uint32(aB)))
	ce = kW - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ce
	if ce != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn23726(m, aB)
	a = m.M
	b = m.StepsLeft
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+768)) = 0
	kX = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aC = m.T0[kX].(func(*base.Module, int32, int32, int32) int32)(m, 8816897, 14, 1)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	dP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dP
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = dP
	m.StepsLeft = b - 1
	kZ = Fn805(m, d, aC, c+768, 1, 0, c+56)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if k1&64 != 0 {
		goto aq
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	cf = k2 - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cf
	if cf != 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn23726(m, aC)
	a = m.M
	b = m.StepsLeft
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = 4
	cg = 1
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = cg
	k3 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aD = m.T0[k3].(func(*base.Module, int32, int32, int32) int32)(m, 8843072, 15, cg)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	dQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dQ
	*(*int64)(unsafe.Add(a, uint32(c)+736)) = dQ
	m.StepsLeft = b - 1
	k5 = Fn805(m, d, aD, c+744, 1, 0, c+48)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if k7&64 != 0 {
		goto ar
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	ch = k8 - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ch
	if ch != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn23726(m, aD)
	a = m.M
	b = m.StepsLeft
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+728)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 2
	k9 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aE = m.T0[k9].(func(*base.Module, int32, int32, int32) int32)(m, 8817136, 15, 1)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	dR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dR
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = dR
	m.StepsLeft = b - 1
	lb = Fn805(m, d, aE, c+720, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if ld&64 != 0 {
		goto as
	}
	le = *(*int32)(unsafe.Add(a, uint32(aE)))
	ci = le - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ci
	if ci != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn23726(m, aE)
	a = m.M
	b = m.StepsLeft
as:
	*(*int32)(unsafe.Add(a, uint32(c)+704)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+696)) = 3
	lf = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aF = m.T0[lf].(func(*base.Module, int32, int32, int32) int32)(m, 8817599, 14, 1)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	dS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dS
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = dS
	m.StepsLeft = b - 1
	lh = Fn805(m, d, aF, c+696, 1, 0, c+32)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if lj&64 != 0 {
		goto at
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aF)))
	cj = lk - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cj
	if cj != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn23726(m, aF)
	a = m.M
	b = m.StepsLeft
at:
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+672)) = ck
	ll = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aG = m.T0[ll].(func(*base.Module, int32, int32, int32) int32)(m, 8838667, 13, 1)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	dT = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dT
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = dT
	m.StepsLeft = b - 1
	ln = Fn805(m, d, aG, c+672, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if lp&64 != 0 {
		goto au
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aG)))
	cl = lq - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cl
	if cl != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn23726(m, aG)
	a = m.M
	b = m.StepsLeft
au:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 5
	lr = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aH = m.T0[lr].(func(*base.Module, int32, int32, int32) int32)(m, 8859263, 13, 1)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	dU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dU
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = dU
	m.StepsLeft = b - 1
	lt = Fn805(m, d, aH, c+648, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if lv&64 != 0 {
		goto av
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aH)))
	cm = lw - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cm
	if cm != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn23726(m, aH)
	a = m.M
	b = m.StepsLeft
av:
	*(*int32)(unsafe.Add(a, uint32(c)+632)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = 0
	lx = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aI = m.T0[lx].(func(*base.Module, int32, int32, int32) int32)(m, 8811046, 14, 1)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	dV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dV
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = dV
	m.StepsLeft = b - 1
	lz = Fn805(m, d, aI, c+624, 1, 0, c+8)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if lB&64 != 0 {
		goto aw
	}
	lC = *(*int32)(unsafe.Add(a, uint32(aI)))
	cn = lC - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cn
	if cn != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn23726(m, aI)
	a = m.M
	b = m.StepsLeft
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = 4
	co = 1
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = co
	lD = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	aJ = m.T0[lD].(func(*base.Module, int32, int32, int32) int32)(m, 8858651, 13, co)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	dW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c))) = dW
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = dW
	m.StepsLeft = b - 1
	lF = Fn805(m, d, aJ, c+600, 1, 0, c)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if lH&64 != 0 {
		goto ax
	}
	lI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cp = lI - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cp
	if cp != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn23726(m, aJ)
	a = m.M
	b = m.StepsLeft
ax:
	cq = d + 44
	m.StepsLeft = b - 1
	lJ = Fn4552(m, cq, 8457722, 11)
	a = m.M
	b = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lK = *(*int32)(unsafe.Add(a, _consts[7]))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+328))
	cs = 0
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	m.StepsLeft = b - 1
	lN = Fn266(m, cr+32, lL, cs, base.B2i32(lM != 2), 3, cs)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lP = Fn4552(m, cq, 8458596, 7)
	a = m.M
	b = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(lP)))
	lQ = *(*int32)(unsafe.Add(a, _consts[7]))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+328))
	cu = 0
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	m.StepsLeft = b - 1
	lT = Fn266(m, ct+32, lR, cu, base.B2i32(lS != 2), 3, cu)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = 14091
	*(*int32)(unsafe.Add(a, _consts[40])) = d
	cv = 46129152
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = cv
	base.MemoryCopy(m, cv, int32(10686980), int32(104))
	*(*int32)(unsafe.Add(a, _consts[41])) = 130
	*(*int32)(unsafe.Add(a, _consts[42])) = 14092
	*(*int32)(unsafe.Add(a, _consts[43])) = 14093
	*(*int32)(unsafe.Add(a, _consts[44])) = 8
	*(*int32)(unsafe.Add(a, _consts[45])) = 14094
	cw = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = cw
	m.G0 = c + 2704
	lV = m.G0
	e = lV - 384
	m.G0 = e
	lW = *(*int32)(unsafe.Add(a, _consts[47]))
	cx = e + 52
	base.MemoryFill(m, cx, cw, int32(332))
	lX = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	lY = m.T0[lX].(func(*base.Module, int32, int32, int32) int32)(m, 8444350, 12, 1)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = 44637616
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = 10686980
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = lY
	m.StepsLeft = b - 1
	k = Fn781(m, cx, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = lW
	m.StepsLeft = b - 1
	Fn783(m, k, 1, e+16)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	m.StepsLeft = b - 1
	h = Fn4980(m, 32)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+27)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(h)+23)) = cz
	dX = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dX
	dY = 274877906944
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dY
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dY
	m.StepsLeft = b - 1
	l5 = Fn792(m, k, h, e+32, 1, cy, e+8)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if l7&64 != 0 {
		goto ay
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = l8 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn23726(m, h)
	a = m.M
	b = m.StepsLeft
ay:
	*(*int32)(unsafe.Add(a, _consts[50])) = k
	*(*int32)(unsafe.Add(a, uint32(k)+256)) = 14044
	*(*int32)(unsafe.Add(a, uint32(k)+252)) = 14045
	cB = 46128944
	*(*int32)(unsafe.Add(a, uint32(k)+240)) = cB
	base.MemoryCopy(m, cB, int32(10686980), int32(104))
	*(*int32)(unsafe.Add(a, _consts[51])) = 130
	*(*int32)(unsafe.Add(a, _consts[52])) = 14046
	*(*int32)(unsafe.Add(a, _consts[53])) = 14047
	*(*int32)(unsafe.Add(a, _consts[54])) = 14048
	*(*int32)(unsafe.Add(a, _consts[55])) = 14049
	*(*int32)(unsafe.Add(a, _consts[56])) = 88
	*(*int32)(unsafe.Add(a, _consts[57])) = 14050
	cC = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = cC
	cD = e + 52
	base.MemoryFill(m, cD, cC, int32(332))
	l9 = *(*int32)(unsafe.Add(a, _consts[34]))
	m.StepsLeft = b - 1
	ma = m.T0[l9].(func(*base.Module, int32, int32, int32) int32)(m, 8415442, 6, 1)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = cE
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = 10686980
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = ma
	m.StepsLeft = b - 1
	aL = Fn781(m, cD, cE, 536870944)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	m.StepsLeft = b - 1
	i = Fn4980(m, 32)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(i))) = 644245094401
	cF = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+27)) = uint8(cF)
	*(*int32)(unsafe.Add(a, uint32(i)+23)) = cz
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dX
	dZ = 274877906944
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(e))) = dZ
	m.StepsLeft = b - 1
	me = Fn792(m, aL, i, e+32, 1, cF, e)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if mg&64 != 0 {
		goto az
	}
	mh = *(*int32)(unsafe.Add(a, uint32(i)))
	cG = mh - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cG
	if cG != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn23726(m, i)
	a = m.M
	b = m.StepsLeft
az:
	*(*int32)(unsafe.Add(a, _consts[59])) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+252)) = 14051
	cH = 46129048
	*(*int32)(unsafe.Add(a, uint32(aL)+240)) = cH
	base.MemoryCopy(m, cH, int32(10686980), int32(96))
	*(*int32)(unsafe.Add(a, _consts[60])) = 14052
	*(*int32)(unsafe.Add(a, _consts[61])) = 14053
	*(*int32)(unsafe.Add(a, _consts[62])) = 8
	*(*int32)(unsafe.Add(a, _consts[63])) = 14054
	*(*int32)(unsafe.Add(a, _consts[64])) = 14055
	*(*int32)(unsafe.Add(a, _consts[65])) = 14056
	*(*int32)(unsafe.Add(a, _consts[66])) = 14057
	*(*int32)(unsafe.Add(a, _consts[67])) = 14058
	*(*int32)(unsafe.Add(a, _consts[68])) = 14059
	*(*int32)(unsafe.Add(a, _consts[69])) = 14060
	*(*int32)(unsafe.Add(a, _consts[70])) = 14061
	*(*int32)(unsafe.Add(a, _consts[71])) = 14062
	*(*int32)(unsafe.Add(a, _consts[72])) = 130
	*(*int32)(unsafe.Add(a, _consts[73])) = 14063
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = cI
	m.G0 = e + 384
	m.G0 = f + 400
	m.StepsLeft = b
	return cI
a:
	m.StepsLeft = b
	return 0
aB:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 13
	aO = aK + 44634384
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	m.StepsLeft = b - 1
	d3 = Fn4594(m, 46128900, aO, 5, l)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aK = aK + 12
	goto aA
}
func Fn22160(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, kN, g, i, d, h, kO, bh, l, kP, e, kQ, c, e6, bi, e7 int32
	var kR, e8, kS, e9, cR, fa, kT, fb, x, kU, kV, bj, kW, fc, cS, az int32
	var bk, fd, kX, fe, kY, ff, cT, fg, kZ, fh, k0, am, fi, bl, fj, k1 int32
	var fk, k2, fl, cU, fm, k3, fn, k4, fo, cV, k5, k6, fp, k7, fq, cW int32
	var fr, k8, fs, k9, la, lb, aS, ft, lc, fu, cX, fv, ld, fw, fx, bm int32
	var cY, bW, fy, bX, le, fz, bY, fA, bZ, lf, fB, an, fC, lg, lh, aT int32
	var cZ, li, fD, lj, c0, bn, c1, fE, b0, lk, fF, c2, ll, fG, lm, ln int32
	var lo, lp, fH, fI, fJ, bo, lq, fK, fL, fM, lr, ls, fN, fO, fP, lt int32
	var lu, fQ, bp, lv, lw, fR, lx, ly, fS, lz, lA, fT, fU, fV, c3, lB int32
	var lC, lD, fW, fX, lE, lF, fY, fZ, f0, lG, lH, f1, bq, lI, lJ, f2 int32
	var lK, lL, f3, lM, lN, f4, f5, f6, b1, lO, lP, lQ, lR, c4, lS, c5 int32
	var lT, c6, f7, f8, f9, ga, c7, b2, c8, aU, gb, lU, lV, gc, gd, lW int32
	var J, c9, F, S, f, lX, lY, lZ, l3, l4, l5, da, l6, l7, db, l8 int32
	var l9, ma, mb, mc, md, me, ge, mf, mg, mh, b3, mi, mj, mk, ml, mm int32
	var dc, mn, mo, mp, dd, mq, mr, ms, mt, b4, br, mu, mv, gf, mw, mx int32
	var G, my, mz, mA, mB, mC, gg, mD, mE, gh, gi, mF, bs, mG, mH, gj int32
	var gk, aA, mI, mJ, mK, mL, mM, mN, mO, gl, aB, mP, gm, de, mQ, gn int32
	var df, dg, gp, dh, b5, gq, mR, gr, b6, mS, b7, b8, gs, ao, mT, di int32
	var mU, aV, dj, dk, mV, gt, gu, mW, mX, T, mY, mZ, m0, dl, dm, gv int32
	var m1, m2, m3, m4, aC, m5, m6, dn, b9, gw, do, m7, m8, m9, y, ap int32
	var aW, gx, z, dp, Z, dq, aD, dr, gy, ds, gz, ca, na, gA, cb, gB int32
	var gC, gD, gE, gF, gG, dt, gH, gI, cc, gJ, du, nb, aq, gK, aa, D int32
	var K, L, nc, nd, ne, aE, dv, gL, gM, nf, gN, ng, nh, cd, ni, bt int32
	var p, nj, nk, nl, dw, nm, dx, u, dy, dz, nn, gO, no, gP, N, gQ int32
	var gR, np, nq, nr, ns, gS, nt, dA, nu, nv, dB, ce, gT, nw, gU, nx int32
	var ny, gV, gW, gX, gY, bu, gZ, g0, nz, g1, g2, nA, nB, g3, g4, bv int32
	var aX, cf, nC, nD, nE, dC, g5, nF, g6, nG, nH, g7, g8, g9, ha, bw int32
	var hb, hc, nI, hd, he, nJ, nK, hf, hg, bx, nL, nM, nN, nO, nP, aY int32
	var aF, hh, dD, nQ, nR, nS, nT, hi, nU, hj, hk, nV, cg, nW, nX, nY int32
	var nZ, n0, n1, hl, hm, hn, dE, n2, ar, n3, n4, ch, ho, n5, n6, by int32
	var dF, n7, n8, n9, oa, hp, hq, ci, dG, hr, hs, ob, oc, od, oe, ht int32
	var hu, hv, hw, of, dH, og, hx, cj, dI, hy, hz, dJ, hA, bz, oh, oi int32
	var dK, hB, dL, dM, oj, hC, dN, hD, ok, ol, hE, om, on, bA, oo, op int32
	var hF, oq, or, hG, os, hH, ot, ou, hI, ov, ow, bB, ox, oy, hJ, oz int32
	var oA, hK, oB, oC, oD, dO, bC, hL, hM, hN, oE, oF, hO, aG, oG, oH int32
	var j, bD, oI, oJ, hP, oK, hQ, dP, oL, hR, hS, oM, hT, oN, dQ, oO int32
	var H, dR, hU, oP, oQ, oR, oS, dS, oT, dT, oU, oV, hV, oW, hW, hX int32
	var hY, hZ, dU, h0, oX, h1, oY, oZ, h2, h3, dV, h4, o0, h5, h6, o1 int32
	var v, o2, o3, h7, o4, h8, ck, o5, o6, o7, h9, dW, o8, ia, ib, o9 int32
	var ic, pa, bE, id, pb, cl, pc, ie, pd, ig, dX, ih, pe, ii, ij, pf int32
	var pg, ph, pi, aH, aI, pj, ik, pk, il, cm, dY, bF, aJ, pl, im, pm int32
	var in, cn, pn, po, io, ip, aZ, iq, co, pp, dZ, pq, pr, ps, pt, pu int32
	var pv, pw, px, py, pz, pA, pB, ir, d0, pC, is, it, d1, iu, pD, pE int32
	var pF, pG, pH, iv, d2, iw, d3, ix, pI, as, cp, pJ, pK, bG, pL, iy int32
	var d4, iz, pM, iA, iB, pN, pO, iC, at, iD, pP, iE, pQ, pR, d5, pS int32
	var iF, pT, pU, pV, pW, d6, pX, iG, pY, pZ, iH, iI, p0, p1, iJ, a0 int32
	var d7, iK, p2, iL, cq, ab, iM, cr, cs, p3, ct, iN, iO, p4, p5, cu int32
	var iP, p6, p7, p8, d8, p9, qa, qb, qc, d9, bH, qd, qe, qf, qg, qh int32
	var aK, a1, bI, iQ, iR, ea, eb, qi, qj, qk, ql, qm, qn, aL, qo, q int32
	var qp, iS, qq, qr, ec, qs, iT, iU, ed, qt, iV, qu, qv, iW, qw, qx int32
	var iX, qy, qz, iY, iZ, i0, ee, qA, qB, qC, qD, qE, bJ, qF, ac, U int32
	var V, W, ad, ae, af, ag, ah, qG, qH, cv, i1, i2, i3, i4, i5, qI int32
	var qJ, qK, ef, qL, i6, qM, eg, bK, i7, cw, qN, i8, eh, qO, i9, qP int32
	var qQ, ja, qR, qS, qT, ei, qU, jb, ej, qV, qW, qX, qY, au, jc, qZ int32
	var jd, je, a2, ai, q0, q1, q2, q3, q4, q5, q6, jf, bL, q7, q8, jg int32
	var q9, ra, rb, jh, ji, jj, jk, jl, jm, rc, rd, re, jn, jo, rf, rg int32
	var rh, jp, a3, jq, ri, rj, a4, E, ek, el, cx, rk, cy, rl, rm, rn int32
	var jr, ro, em, rp, rq, js, en, rr, cz, rs, jt, rt, eo, ru, rv, ju int32
	var rw, jv, jw, rx, cA, jx, jy, jz, ry, rz, jA, jB, aM, ep, rA, eq int32
	var jC, rB, er, cB, es, jD, rC, rD, av, rE, jE, rF, rG, rH, r, rI int32
	var O, n, w, A, X, k, t, B, C, P, Q, bM, jF, rJ, jG, jH int32
	var rK, jI, rL, bN, bO, jJ, rM, jK, jL, rN, jM, rO, rP, rQ, rR, rS int32
	var cC, rT, rU, rV, rW, rX, rY, rZ, bP, r0, r1, jN, r2, r3, r4, r5 int32
	var r6, jO, r7, et, r8, r9, sa, sb, jP, sc, sd, a5, se, sf, sg, sh int32
	var si, sj, sk, sl, cD, cE, eu, sm, jQ, jR, sn, jS, so, sp, jT, jU int32
	var sq, jV, sr, ss, jW, jX, ev, st, su, jY, sv, jZ, sw, sx, j0, a6 int32
	var sy, ew, sz, sA, sB, cF, cG, ex, j1, sC, sD, cH, ey, j2, sE, sF int32
	var cI, ez, j3, sG, sH, cJ, eA, j4, sI, sJ, cK, j5, sK, j6, bQ, bR int32
	var sL, sM, sN, cL, sO, sP, sQ, eB, eC, cM, j7, j8, eD, sR, j9, sS int32
	var ka, eE, sT, kb, sU, kc, sV, kd, sW, sX, eF, eG, eH, eI, ke, aj int32
	var eJ, ak, eK, eL, eM, kf, sY, kg, sZ, kh, ki, eN, s0, kj, kk, s1 int32
	var kl, s2, km, kn, eO, s3, ko, kp, s4, s5, aN, s6, s, s7, s8, s9 int32
	var ta, tb, eP, tc, kq, td, te, tf, tg, th, ti, tj, tk, tl, kr, ks int32
	var tm, a7, tn, to, kt, ku, a8, tp, tq, tr, ts, tt, kv, tu, kw, aO int32
	var cN, eQ, tv, Y, tw, eR, kx, ky, eS, tx, aP, kz, bS, eT, ty, aw int64
	var kA, eU, tz, I, kB, eV, a9, bT, o, tA, kC, kD, kE, kF, ba, tB int64
	var tC, tD, tE, bb, kG, kH, eW, bc, kI, eX, bU, kJ, eY, cO, eZ, kK int64
	var e0, kL, e1, cP, e2, aQ, ax, bV, bd, kM, e3, cQ, be, al, tF, tG int64
	var R, e4, tH, ay, e5, tI, aR, bf, tJ, tK int64
	_, _, _, _ = mo, m3, nu, nW
	bg = 0
	kN = m.G0
	g = kN - 32
	m.G0 = g
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if kO != 0 {
		aO = g
		goto l
	}
	bh = i + 508
	l = i + 496
	kP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = kP + l2*48
	kQ = *(*int32)(unsafe.Add(a, uint32(e)))
	c = kQ
	cN = 0
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = e6
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bi == e6 {
		Y = 0
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if e7&32|base.B2i32(kR != 168) == 0 {
		goto aO
	}
	if e7&8454144 != 0 {
		Y = 0
		goto m
	}
	m.StepsLeft = b - 1
	tv = Fn22192(m, l, bi)
	a = m.M
	b = m.StepsLeft
	Y = tv
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x == 50 {
		goto aP
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bl == 0 {
		aw = 0
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if fj&32|base.B2i32(k1 != 168) == 0 {
		goto aQ
	}
	if fj&8454144 != 0 {
		aw = 0
		goto n
	}
	m.StepsLeft = b - 1
	ty = Fn22192(m, l, bl)
	a = m.M
	b = m.StepsLeft
	aw = ty
n:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aw
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fo = 0
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(k4 == fo)|cV&266240 == fo {
		goto aR
	}
aS:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cV&32|base.B2i32(k6 != 168) == 0 {
		goto aT
	}
	if cV&8454144 != 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	tz = Fn22192(m, l, c)
	a = m.M
	b = m.StepsLeft
	I = tz
i:
	k9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if k9 != 0 {
		goto aV
	}
aW:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aS&3 == 0 {
		bm = aS
		bT = I
		o = cN
		goto D
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lc = *(*int32)(unsafe.Add(a, uint32(i)+504))
	if ft == lc {
		a9 = 1
		goto E
	}
	kB = 0
	fu = *(*int32)(unsafe.Add(a, uint32(i)+500))
	if fu < 2 {
		a9 = kB
		goto E
	}
	cX = bh
	fv = fu - 1
	eV = 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cX)))
	if ft == ld {
		goto aY
	}
	fw = fv - 1
	if fw != 0 {
		cX = cX + 4
		fv = fw
		eV = eV + 1
		goto aX
	}
	a9 = kB
E:
	if aS&1 != 0 {
		goto aZ
	}
	if uint64(int64(uint64(I)>>1)) < uint64(a9) {
		bm = aS
		bT = I
		o = cN
		goto D
	}
	fx = aS & -4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fx
	bm = fx
	bT = I
	o = cN
D:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = bT
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -1
	cY = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cY)
	if base.B2i32(base.B2i32(x == 45)|base.B2i32(53 < uint32(x)) == cY)&base.B2i32(x&62 != 50)|base.B2i32(58 < uint32(x)) == cY {
		goto a0
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bo != 43 {
		goto a1
	}
	if bm&512 != 0 {
		r = e
		goto b
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((c4-43)&255) {
		c7 = c
		goto F
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	c5 = Fn22110(m, lS)
	a = m.M
	b = m.StepsLeft
	lT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	c6 = Fn22110(m, lT)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if f7&268435457 != 268435456 {
		goto a2
	}
a3:
	if c4 == 44 {
		goto a4
	}
	f9 = c6
a5:
	b2 = f9
a6:
	if c != b2 {
		goto a7
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = lW + l2*48
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	f = *(*int32)(unsafe.Add(a, uint32(S)))
	if f != 0 {
		goto a8
	}
	md = *(*int32)(unsafe.Add(a, _consts[75]))
	if md != 0 {
		goto a9
	}
	mr = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	ms = m.T0[mr].(func(*base.Module, int32) int32)(m, 424)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	b4 = ms
U:
	if b4 != 0 {
		j = b4
		goto s
	}
G:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 0
	ac = l0
	U = l1
	V = l2
	W = c
	ad = d
	ae = i
	af = g
	ag = h
	ah = l
	al = o
g:
	qG = *(*int32)(unsafe.Add(a, uint32(U)+24))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	O = ac
	n = U
	w = V
	A = qH
	X = qG + V*48
	k = W
	t = ad
	B = ae
	C = af
	P = ag
	Q = ah
	R = al
e:
	switch A&255 - 45 {
	case 0, 9:
		goto ba
	default:
	case 5:
		goto V
	}
d:
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if sx != 44 {
		goto c
	}
	j0 = A & 255
	if j0 == 172 {
		goto bb
	}
	if 53 < uint32(j0) {
		goto c
	}
	j6 = A&255 - 46
	if base.B2i32(7 < uint32(j6))|base.B2i32(int32(1)<<(uint(j6)%32)&193 == 0) != 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if sL == 168 {
		goto bc
	}
	cL = 0
bd:
	if bQ == 0 {
		goto be
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if sO != 168 {
		goto W
	}
	sP = *(*int32)(unsafe.Add(a, uint32(bQ)+44))
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(sP)+43)))
	if sQ != 1 {
		goto W
	}
	eB = bR
	eC = bQ
	cM = cL + 1
X:
	if cM == 0 {
		goto c
	}
	j7 = A - 46
	if uint32(j7&255) < 8 {
		goto bf
	}
	j8 = 0
bg:
	eF = eB
	eG = eC
	eH = cM
	eI = j8
Y:
	ke = B + 508
	eJ = eF
	eK = eG
	eM = eH
	aj = eJ
	ak = eK
	eL = eM
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 0 {
		ay = 0
		goto o
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if kf&32|base.B2i32(sY != 168) == 0 {
		goto bi
	}
	if kf&8454144 != 0 {
		ay = 0
		goto o
	}
	m.StepsLeft = b - 1
	tH = Fn22192(m, Q, aj)
	a = m.M
	b = m.StepsLeft
	ay = tH
o:
	if ak == 0 {
		aR = 0
		goto p
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if kk&32|base.B2i32(s1 != 168) == 0 {
		goto bj
	}
	if kk&8454144 != 0 {
		aR = 0
		goto p
	}
	m.StepsLeft = b - 1
	tI = Fn22192(m, Q, ak)
	a = m.M
	b = m.StepsLeft
	aR = tI
p:
	if ay&aR == 0 {
		goto bk
	}
bl:
	kv = 1
	if kv < eL {
		eJ = ak
		eK = aj
		eM = eL - kv
		aj = eJ
		ak = eK
		eL = eM
		goto bh
	}
c:
	tu = *(*int32)(unsafe.Add(a, uint32(n)+24))
	kw = tu + w*48
	tK = *(*int64)(unsafe.Add(a, uint32(kw)+32))
	*(*int64)(unsafe.Add(a, uint32(kw)+32)) = tK | R
	aO = C
l:
	m.G0 = aO + 32
	m.StepsLeft = b
	return
b:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = l0
	n = l1
	w = l2
	A = rI
	X = r
	k = c
	t = d
	B = i
	C = g
	P = h
	Q = l
	R = o
	goto e
y:
	if x == 45 {
		goto bm
	}
bn:
	if an == 0 {
		goto t
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ef != 177 {
		goto bo
	}
	if uint32(x) < 55 {
		eg = ef
		bK = an
		goto Z
	}
	qL = *(*int32)(unsafe.Add(a, uint32(an)+20))
	i6 = *(*int32)(unsafe.Add(a, uint32(qL)+8))
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	eg = qM
	bK = i6
Z:
	if eg&255 != 168 {
		goto bp
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bK)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = qR
	qS = int32(*(*int16)(unsafe.Add(a, uint32(bK)+32)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = qS
bq:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if qT&32 != 0 {
		goto t
	}
	ei = 0
	qU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if qU < ei {
		goto br
	}
	if c != 0 {
		goto bs
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if qY != 0 {
		aO = g
		goto l
	}
	au = 0
bt:
	m.StepsLeft = b - 1
	jc = Fn22159(m, l1, au, 3)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	if jc == 0 {
		aO = g
		goto l
	}
	jd = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	je = 48
	a2 = jd + jc*je
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = l2
	ai = jd + l2*je
	q0 = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+8)))
	*(*uint16)(unsafe.Add(a, uint32(a2)+8)) = uint16(q0)
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+14)))
	q2 = q1 + 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+14)) = uint8(q2)
	if x == 45 {
		goto bu
	}
bv:
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+10)))
	q6 = q5 | 8
	*(*uint16)(unsafe.Add(a, uint32(ai)+10)) = uint16(q6)
	jf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = 0
	q7 = *(*int32)(unsafe.Add(a, uint32(d)))
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(q7)+120)))
	if q8&128 != 0 {
		a3 = bL
		goto u
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	switch jg - 45 {
	case 0, 9:
		goto bw
	default:
		a3 = bL
	}
u:
	if a3 == 0 {
		a4 = a2
		E = au
		ek = ei
		el = ai
		goto aa
	}
	jq = 2048
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+12)))
	rj = ri | jq
	*(*uint16)(unsafe.Add(a, uint32(ai)+12)) = uint16(rj)
	a4 = a2
	E = au
	ek = jq
	el = ai
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if rk == 177 {
		goto ab
	}
	cy = *(*int32)(unsafe.Add(a, uint32(E)+16))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if rl == 177 {
		goto ab
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+5)))
	if rm&2 != 0 {
		goto bx
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+5)))
	if rn&2 != 0 {
		em = cy
		goto ac
	}
	m.StepsLeft = b - 1
	jr = Fn21550(m, d, cx)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	if jr != 0 {
		js = jr
		goto by
	}
	em = cy
ac:
	m.StepsLeft = b - 1
	rp = Fn21550(m, d, em)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	js = rp
by:
	en = *(*int32)(unsafe.Add(a, uint32(E)+16))
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(en)+5)))
	if rr&2 != 0 {
		goto bz
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cz != 0 {
		goto bA
	}
bB:
	m.StepsLeft = b - 1
	jt = Fn21550(m, d, en)
	a = m.M
	b = m.StepsLeft
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	if jt != 0 {
		ju = jt
		goto bC
	}
	eo = cz
ad:
	m.StepsLeft = b - 1
	ru = Fn21550(m, d, eo)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	ju = ru
bC:
	if ju == js {
		goto bD
	}
ab:
	rw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = rw ^ 1024
bD:
	tF = *(*int64)(unsafe.Add(a, uint32(E)+12))
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = base.I64_rotl(tF, int64(32))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if 55 <= uint32(jv) {
		goto bE
	}
bF:
	tG = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(a4)+20)) = tG
	*(*int64)(unsafe.Add(a, uint32(a4)+40)) = bT
	*(*int64)(unsafe.Add(a, uint32(a4)+32)) = Y | o
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if 54 <= uint32(cA) {
		goto bG
	}
	if cA == 51 {
		goto bH
	}
	jx = 128
bI:
	if cA == 50 {
		goto bJ
	}
	jy = jx
bK:
	jz = jy
bL:
	ry = (jz + ek) & c1
	*(*uint16)(unsafe.Add(a, uint32(a4)+12)) = uint16(ry)
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = l0
	n = l1
	w = l2
	A = rz
	X = el
	k = c
	t = d
	B = i
	C = g
	P = h
	Q = l
	R = o
	goto e
bM:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i2
	if x == 51 {
		goto bN
	}
	i3 = 128
bO:
	if x == 50 {
		goto bP
	}
	i4 = i3
bQ:
	if 54 <= uint32(x) {
		goto bR
	}
	i5 = i4
bS:
	qI = i5 & c1
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(qI)
	goto y
aO:
	e8 = *(*int32)(unsafe.Add(a, uint32(bi)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(i)+504))
	if e8 == kS {
		Y = 1
		goto m
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+500))
	if e9 < 2 {
		Y = 0
		goto m
	}
	cR = bh
	fa = e9 - 1
	eQ = 1
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cR)))
	if e8 == kT {
		Y = int64(1) << (uint(eQ) % 64)
		goto m
	}
	fb = fa - 1
	if fb != 0 {
		cR = cR + 4
		fa = fb
		eQ = eQ + 1
		goto bT
	}
	Y = 0
	goto m
aP:
	m.StepsLeft = b - 1
	kU = Fn22112(m, d, c)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if kU != 0 {
		aO = g
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if kW&16 != 0 {
		goto bU
	}
	eR = 0
	if bj == 0 {
		bS = eR
		goto H
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if fc <= 0 {
		bS = eR
		goto H
	}
	cS = 0
	az = fc
	kx = eR
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj+8+cS<<4)))
	if bk == 0 {
		goto bW
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if fd&32|base.B2i32(kX != 168) == 0 {
		goto bX
	}
	if fd&8454144 != 0 {
		am = az
		aP = 0
		goto q
	}
	m.StepsLeft = b - 1
	tx = Fn22192(m, l, bk)
	a = m.M
	b = m.StepsLeft
	k0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	am = k0
	aP = tx
q:
	kz = aP | kx
	fi = cS + 1
	if fi < am {
		cS = fi
		az = am
		kx = kz
		goto bV
	}
	bS = kz
H:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bS
	I = bS | Y
	goto i
a:
	m.StepsLeft = b
	return
bU:
	m.StepsLeft = b - 1
	tw = Fn22206(m, l, bj)
	a = m.M
	b = m.StepsLeft
	bS = tw
	goto H
bW:
	am = az
	aP = 0
	goto q
bX:
	ky = 1
	fe = *(*int32)(unsafe.Add(a, uint32(bk)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(i)+504))
	if fe == kY {
		am = az
		aP = ky
		goto q
	}
	ff = *(*int32)(unsafe.Add(a, uint32(i)+500))
	if ff < 2 {
		goto bY
	}
	cT = bh
	fg = ff - 1
	eS = ky
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fe == kZ {
		goto b0
	}
	fh = fg - 1
	if fh != 0 {
		cT = cT + 4
		fg = fh
		eS = eS + 1
		goto bZ
	}
	am = az
	aP = 0
	goto q
bY:
	am = az
	aP = 0
	goto q
b0:
	am = az
	aP = int64(1) << (uint(eS) % 64)
	goto q
aQ:
	fk = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	k2 = *(*int32)(unsafe.Add(a, uint32(i)+504))
	if fk == k2 {
		aw = 1
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(i)+500))
	if fl < 2 {
		aw = 0
		goto n
	}
	cU = bh
	fm = fl - 1
	eT = 1
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if fk == k3 {
		aw = int64(1) << (uint(eT) % 64)
		goto n
	}
	fn = fm - 1
	if fn != 0 {
		cU = cU + 4
		fm = fn
		eT = eT + 1
		goto b1
	}
	aw = 0
	goto n
b2:
	I = Y | aw
	goto i
aR:
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if k5 == 0 {
		goto b2
	}
	goto aS
aT:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k7 = *(*int32)(unsafe.Add(a, uint32(i)+504))
	if fp == k7 {
		goto b3
	}
	kA = 0
	fq = *(*int32)(unsafe.Add(a, uint32(i)+500))
	if fq < 2 {
		I = kA
		goto i
	}
	cW = bh
	fr = fq - 1
	eU = 1
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if fp == k8 {
		goto b5
	}
	fs = fr - 1
	if fs != 0 {
		cW = cW + 4
		fr = fs
		eU = eU + 1
		goto b4
	}
	I = kA
	goto i
b3:
	I = 1
	goto i
b5:
	I = int64(1) << (uint(eU) % 64)
	goto i
aU:
	I = 0
	goto i
aV:
	la = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	lb = la | 4096
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(lb)
	goto aW
aY:
	a9 = int64(1) << (uint(eV) % 64)
	goto E
aZ:
	bm = aS
	bT = I | a9
	o = a9 - 1
	goto D
ae:
	goto bM
a0:
	bW = 0
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fy == bW {
		bY = bW
		goto af
	}
	bX = fy
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+5)))
	if le&32 == 0 {
		bY = bX
		goto af
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if fz != 0 {
		bX = fz
		goto b6
	}
	bY = 0
af:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fA == 0 {
		an = bW
		goto ag
	}
	bZ = fA
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+5)))
	if lf&32 == 0 {
		goto b8
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if fB != 0 {
		bZ = fB
		goto b7
	}
	an = bW
ag:
	tA = *(*int64)(unsafe.Add(a, uint32(e)+32))
	fC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 0 < fC {
		goto b9
	}
	aT = bY
ca:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cZ != 177 {
		goto cb
	}
	if uint32(x) < 55 {
		c0 = cZ
		bn = aT
		goto ah
	}
	li = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	fD = *(*int32)(unsafe.Add(a, uint32(li)+8))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	c0 = lj
	bn = fD
ah:
	if tA&Y == 0 {
		goto cc
	}
	c1 = 2048
cd:
	if c0&255 != 168 {
		goto ce
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fI
	fJ = int32(*(*int16)(unsafe.Add(a, uint32(bn)+32)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = fJ
	i1 = fJ
	i2 = fI
	goto ae
b8:
	an = bZ
	goto ag
b9:
	lg = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	lh = *(*int32)(unsafe.Add(a, uint32(lg+fC<<4-8)))
	aT = lh
	goto ca
cb:
	c0 = cZ
	bn = aT
	goto ah
cc:
	c1 = 16383
	goto cd
ce:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fE <= 0 {
		goto y
	}
	b0 = 0
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l0+b0*48)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(lk)+8))
	if fF == 0 {
		goto ai
	}
	c2 = fF
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ll = *(*int32)(unsafe.Add(a, uint32(c2)+40))
	if ll == 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	lm = Fn22207(m, l0, g+20, bn, b0)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if lm == 0 {
		goto y
	}
	lo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	lp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	i1 = lo
	i2 = lp
	goto ae
ai:
	fH = b0 + 1
	if fH != fE {
		b0 = fH
		goto cf
	}
	goto y
ch:
	fG = *(*int32)(unsafe.Add(a, uint32(c2)+20))
	if fG != 0 {
		c2 = fG
		goto cg
	}
	goto ai
I:
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	c = cv
	cN = o
	goto aN
aj:
	cv = aU
	goto I
s:
	bD = 0
	base.MemoryFill(m, j, bD, int32(424))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = j
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(J)+10)))
	oJ = oI | 16
	*(*uint16)(unsafe.Add(a, uint32(J)+10)) = uint16(oJ)
	hP = j + 32
	base.MemoryFill(m, hP, bD, int32(384))
	*(*uint8)(unsafe.Add(a, uint32(j)+9)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = hP
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 34359738368
	m.StepsLeft = b - 1
	Fn22158(m, j, c9, 43)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 0 < hQ {
		goto ci
	}
cj:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if oM != 0 {
		ac = l0
		U = l1
		V = l2
		W = c
		ad = d
		ae = i
		af = g
		ag = h
		ah = l
		al = o
		goto g
	}
	hT = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if hT <= 0 {
		goto ck
	}
	dQ = F + 508
	oO = *(*int32)(unsafe.Add(a, uint32(j)+24))
	kH = -1
	H = oO
	dR = hT
	eW = kH
	bc = kH
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(H)+12)))
	if hU&511 == 0 {
		goto cm
	}
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(H)+10)))
	if hW&8 != 0 {
		aQ = eW
		ax = bc
		goto z
	}
	hX = *(*int32)(unsafe.Add(a, uint32(F)+504))
	hY = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if hX == hY {
		bU = 1
		goto J
	}
	kI = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(F)+500))
	if hZ < 2 {
		bU = kI
		goto J
	}
	dU = dQ
	h0 = hZ - 1
	eX = 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oX = *(*int32)(unsafe.Add(a, uint32(dU)))
	if hY == oX {
		goto co
	}
	h1 = h0 - 1
	if h1 != 0 {
		dU = dU + 4
		h0 = h1
		eX = eX + 1
		goto cn
	}
	bU = kI
J:
	if hW&2 != 0 {
		goto cp
	}
	eZ = bU
cq:
	if hU&2 != 0 {
		goto cr
	}
	kK = 0
cs:
	aQ = kK
	ax = eZ & bc
z:
	if 2 <= dR {
		goto ct
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = -1
	pf = 512
	*(*uint16)(unsafe.Add(a, uint32(J)+12)) = uint16(pf)
	*(*int64)(unsafe.Add(a, uint32(j)+416)) = ax
	if ax == 0 {
		bd = aQ
		goto v
	}
	bV = aQ
cv:
	pg = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(pg)
	ph = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ph != 2 {
		bd = bV
		goto v
	}
	pi = *(*int32)(unsafe.Add(a, uint32(j)+24))
	aH = pi
	aI = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+12)))
	if pj != 1024 {
		goto cw
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	pk = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	if pk <= aI {
		bd = bV
		goto v
	}
	il = *(*int32)(unsafe.Add(a, uint32(ik)+24))
	if il == 0 {
		bd = bV
		goto v
	}
	cm = il + aI*48
cx:
	dY = aI + 1
	bF = 0
	aJ = aH
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+60)))
	if pl != 1024 {
		goto cz
	}
	im = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	pm = *(*int32)(unsafe.Add(a, uint32(im)+12))
	if pm <= bF {
		aH = aJ
		aI = dY
		goto K
	}
	in = *(*int32)(unsafe.Add(a, uint32(im)+24))
	if in == 0 {
		aH = aJ
		aI = dY
		goto K
	}
	cn = in + bF*48
cA:
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+10)))
	po = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+10)))
	if (pn|po)&384 != 0 {
		goto h
	}
	io = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+12)))
	if io&62 == 0 {
		goto h
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+12)))
	if ip&62 == 0 {
		goto h
	}
	aZ = ip | io
	if aZ&65497 != 0 {
		goto cB
	}
	iq = 0
cC:
	if iq != 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(cm)))
	pp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	pq = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	m.StepsLeft = b - 1
	pr = Fn22108(m, 0, pp, pq, -1)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	if pr != 0 {
		goto h
	}
	pt = *(*int32)(unsafe.Add(a, uint32(co)+16))
	pu = *(*int32)(unsafe.Add(a, uint32(dZ)+16))
	m.StepsLeft = b - 1
	pv = Fn22108(m, 0, pt, pu, -1)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	if pv != 0 {
		goto h
	}
	px = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	py = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if (px^py)&1024 != 0 {
		goto h
	}
	pz = *(*int32)(unsafe.Add(a, uint32(l1)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	ir = 0
	m.StepsLeft = b - 1
	d0 = Fn21947(m, pB, co, ir, ir)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	if d0 == 0 {
		goto h
	}
	if aZ&24 != 0 {
		goto cD
	}
	is = 32
cE:
	if (aZ+63)&aZ != 0 {
		goto cF
	}
	it = aZ
cG:
	d1 = 53
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = d1 + 1
	if int32(2)<<(uint(d1-53)%32) != it {
		d1 = iu
		goto cH
	}
	*(*uint8)(unsafe.Add(a, uint32(d0))) = uint8(iu)
	m.StepsLeft = b - 1
	pD = Fn22159(m, l1, d0, 3)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22160(m, l0, l1, pD)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
h:
	pG = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bF = bF + 1
	aJ = pG
	goto cy
cI:
	if bo != 172 {
		O = l0
		n = l1
		w = l2
		A = bo
		X = e
		k = c
		t = d
		B = i
		C = g
		P = h
		Q = l
		R = o
		goto e
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if mO != 44 {
		r = e
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gl == 0 {
		r = e
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	m.StepsLeft = b - 1
	de = Fn21560(m, aB, mP, gm, 1, 0)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if de == 0 {
		r = e
		goto b
	}
	gn = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if gn&4 == 0 {
		r = e
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(de)+8))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+2)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+1)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if 3 <= gm {
		goto cJ
	}
	b7 = bg
cK:
	b8 = *(*int32)(unsafe.Add(a, uint32(df)+24))
	gs = df + 8
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(gs)))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+5)))
	if mT&32 != 0 {
		gs = ao + 12
		goto cL
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if di == 157 {
		goto cM
	}
	if di != 118 {
		aG = bg
		goto j
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	y = m9
	ap = bg
cN:
	if y == 0 {
		aG = ap
		goto j
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(aW == 0)|base.B2i32(b5 == aW)|base.B2i32(aW == dh)|base.B2i32(gp == aW) != 0 {
		aG = ap
		goto j
	}
	gx = 0
	dp = gx
	dq = aW
	dr = gx
	ds = y
	z = dp
	Z = dq
	aD = dr
	gy = ds
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = z + 1
	ca = Z & 255
	if ca != b7 {
		goto ak
	}
	na = int32(*(*int8)(unsafe.Add(a, uint32(gz+y))))
	if na <= 0 {
		goto ak
	}
	aq = z + 2
al:
	gK = aq + y
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if aa == 0 {
		goto cP
	}
	if aa == b5 {
		goto cQ
	}
	if aa == dh {
		goto cR
	}
	if aa != gp {
		dp = aq
		dq = aa
		dr = z
		ds = gK
		z = dp
		Z = dq
		aD = dr
		gy = ds
		goto cO
	}
	D = aq
	K = aa
	L = z
f:
	if D <= 0 {
		aG = ap
		goto j
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(D+y-1))))
	if nc != 127 {
		aE = D
		dv = K
		goto am
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+80)))
	if nd != 3 {
		aE = D
		dv = K
		goto am
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(L+y))))
	aE = L
	dv = ne
am:
	gL = 1
	if (base.B2i32(aW == b7)|base.B2i32(aE != gL))&base.B2i32(aE <= gL) != 0 {
		aG = ap
		goto j
	}
	gM = aE + y
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(gM-1))))
	if nf == 255 {
		aG = ap
		goto j
	}
	gN = 0
	if dv&255 != b5 {
		cd = gN
		goto an
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(gM+1))))
	if ng != 0 {
		cd = gN
		goto an
	}
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+80)))
	cd = base.B2i32(nh != 2)
an:
	if y != 0 {
		goto cS
	}
	bt = 0
cT:
	m.StepsLeft = b - 1
	p = Fn21377(m, aB, base.I64_extend_i32_u(bt+53))
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if p != 0 {
		goto cU
	}
cV:
	if p == 0 {
		goto w
	}
	dx = 0
	u = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*uint8)(unsafe.Add(a, uint32(u+aE))) = uint8(dx)
	dy = dx
	dz = dx
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nn = int32(*(*int8)(unsafe.Add(a, uint32(u+dz))))
	gO = dz + base.B2i32(nn == b7)
	no = int32(*(*uint8)(unsafe.Add(a, uint32(u+gO))))
	*(*uint8)(unsafe.Add(a, uint32(dy+u))) = uint8(no)
	gP = 1
	N = dy + gP
	gQ = gO + gP
	if gQ < aE {
		dy = N
		dz = gQ
		goto cW
	}
	gR = N + u
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(np)
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if nq != 168 {
		goto ao
	}
	m.StepsLeft = b - 1
	nr = Fn22028(m, b8)
	a = m.M
	b = m.StepsLeft
	if nr != 66 {
		goto ao
	}
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+7)))
	if ns&3 != 0 {
		goto w
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b8)+44))
	if gS == 0 {
		goto w
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+43)))
	if nt != 1 {
		goto w
	}
ao:
	m.StepsLeft = b - 1
	dA = Fn23713(m, y)
	a = m.M
	b = m.StepsLeft
	nu = base.B2i32(N < dA)
	nv = m.G0
	dB = nv - 16
	m.G0 = dB
	ce = 1
	gT = dB + 8
	m.StepsLeft = b - 1
	nw = Fn21580(m, u, gT)
	a = m.M
	b = m.StepsLeft
	if 0 < nw {
		bv = ce
		goto A
	}
	if N < dA {
		goto cX
	}
cY:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	gX = base.B2i32(gW == 45)
	if uint32(gX^-1+N) <= 2 {
		goto cZ
	}
c0:
	bv = 0
A:
	m.G0 = dB + 16
	if bv == 0 {
		goto c1
	}
c2:
	m.StepsLeft = b - 1
	Fn21358(m, aB, p)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21470(m, ap)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = l0
	n = l1
	w = l2
	A = nP
	X = e
	k = c
	t = d
	B = i
	C = g
	P = h
	Q = l
	R = o
	goto e
c3:
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if mu != 168 {
		r = e
		goto b
	}
	mv = int32(*(*int16)(unsafe.Add(a, uint32(br)+32)))
	if bm&1|base.B2i32(mv < 0) != 0 {
		r = e
		goto b
	}
	gf = 0
	m.StepsLeft = b - 1
	mw = Fn21947(m, h, br, gf, gf)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	G = Fn21377(m, h, 52)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	if G != 0 {
		goto c4
	}
c5:
	m.StepsLeft = b - 1
	mB = Fn21867(m, d, 55, mw, G)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gg = Fn22159(m, l1, mB, 131)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	if gg == 0 {
		r = e
		goto b
	}
	mE = *(*int32)(unsafe.Add(a, uint32(br)+28))
	gh = 48
	gi = gg * gh
	mF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bs = gi + mF
	mG = int32(*(*int16)(unsafe.Add(a, uint32(br)+32)))
	*(*int32)(unsafe.Add(a, uint32(bs)+24)) = mG
	*(*int64)(unsafe.Add(a, uint32(bs)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+20)) = mE
	mH = 4
	*(*uint16)(unsafe.Add(a, uint32(bs)+12)) = uint16(mH)
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	gk = gj + gi
	*(*int32)(unsafe.Add(a, uint32(gk)+16)) = l2
	aA = gj + l2*gh
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+8)))
	*(*uint16)(unsafe.Add(a, uint32(gk)+8)) = uint16(mI)
	tB = *(*int64)(unsafe.Add(a, uint32(aA)+40))
	*(*int64)(unsafe.Add(a, uint32(bs)+40)) = tB
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+14)))
	mK = mJ + 1
	*(*uint8)(unsafe.Add(a, uint32(aA)+14)) = uint8(mK)
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+10)))
	mM = mL | 8
	*(*uint16)(unsafe.Add(a, uint32(aA)+10)) = uint16(mM)
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = l0
	n = l1
	w = l2
	A = mN
	X = aA
	k = c
	t = d
	B = i
	C = g
	P = h
	Q = l
	R = o
	goto e
a1:
	switch bo - 49 {
	case 0:
	case 1, 2:
		O = l0
		n = l1
		w = l2
		A = bo
		X = e
		k = c
		t = d
		B = i
		C = g
		P = h
		Q = l
		R = o
		goto e
	case 3:
		goto c3
	default:
		goto cI
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if lq != 44 {
		r = e
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fL != 0 {
		goto c6
	}
	fN = 0
c7:
	fO = *(*int32)(unsafe.Add(a, uint32(fK)+8))
	if fO != 0 {
		goto c8
	}
	fQ = 0
c9:
	m.StepsLeft = b - 1
	bp = Fn21867(m, d, 58, fN, fQ)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if bp == 0 {
		goto ap
	}
	lw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fR = lw & 3
	if fR == 0 {
		goto ap
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = lx | fR
	ly = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bp)+36)) = ly
ap:
	m.StepsLeft = b - 1
	fS = Fn22159(m, l1, bp, 3)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22160(m, l0, l1, fS)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	fU = 48
	fV = fT + fS*fU
	*(*int32)(unsafe.Add(a, uint32(fV)+16)) = l2
	c3 = fT + l2*fU
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(c3)+8)))
	*(*uint16)(unsafe.Add(a, uint32(fV)+8)) = uint16(lB)
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+14)))
	lD = lC + 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+14)) = uint8(lD)
	fW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fW != 0 {
		goto da
	}
	fY = 0
db:
	fZ = *(*int32)(unsafe.Add(a, uint32(fK)+24))
	if fZ != 0 {
		goto dc
	}
	f1 = 0
dd:
	m.StepsLeft = b - 1
	bq = Fn21867(m, d, 56, fY, f1)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if bq == 0 {
		goto aq
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = lJ & 3
	if f2 == 0 {
		goto aq
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = lK | f2
	lL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bq)+36)) = lL
aq:
	m.StepsLeft = b - 1
	f3 = Fn22159(m, l1, bq, 3)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22160(m, l0, l1, f3)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f5 = 48
	f6 = f4 + f3*f5
	*(*int32)(unsafe.Add(a, uint32(f6)+16)) = l2
	b1 = f4 + l2*f5
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+8)))
	*(*uint16)(unsafe.Add(a, uint32(f6)+8)) = uint16(lO)
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+14)))
	lQ = lP + 1
	*(*uint8)(unsafe.Add(a, uint32(b1)+14)) = uint8(lQ)
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = l0
	n = l1
	w = l2
	A = lR
	X = b1
	k = c
	t = d
	B = i
	C = g
	P = h
	Q = l
	R = o
	goto e
c6:
	fM = 0
	m.StepsLeft = b - 1
	lr = Fn21947(m, h, fL, fM, fM)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	fN = lr
	goto c7
c8:
	fP = 0
	m.StepsLeft = b - 1
	lt = Fn21947(m, h, fO, fP, fP)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	fQ = lt
	goto c9
da:
	fX = 0
	m.StepsLeft = b - 1
	lE = Fn21947(m, h, fW, fX, fX)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	fY = lE
	goto db
dc:
	f0 = 0
	m.StepsLeft = b - 1
	lG = Fn21947(m, h, fZ, f0, f0)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	f1 = lG
	goto dd
F:
	b2 = c7
	goto a6
de:
	if base.B2i32(f7&536870913 != 536870912)&base.B2i32(f8&268435457 != 268435456) != 0 {
		c7 = c
		goto F
	}
	if c4 == 44 {
		goto df
	}
	ga = c5
dg:
	c7 = ga
	goto F
a2:
	f8 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if f8&536870913 != 536870912 {
		goto de
	}
	goto a3
a4:
	f9 = c5
	goto a5
df:
	ga = c6
	goto dg
a7:
	c8 = 0
	if b2 == c8 {
		cv = c8
		goto I
	}
	aU = b2
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if gb&532480 == 0 {
		goto aj
	}
	if gb&524288 != 0 {
		goto di
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if lV != 114 {
		goto aj
	}
	gc = aU + 12
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if gd != 0 {
		aU = gd
		goto dh
	}
	cv = c8
	goto I
di:
	lU = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	gc = lU + 8
	goto dj
a8:
	lX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+316)))
	if uint32(lX) <= 423 {
		goto dk
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+344))
	if da != 0 {
		goto dl
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)+340))
	if db != 0 {
		goto dm
	}
	ma = *(*int32)(unsafe.Add(a, uint32(f)+336))
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = ma + 1
	m.StepsLeft = b - 1
	mb = Fn21528(m, f, 424)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	b4 = mb
	goto U
dk:
	lY = *(*int32)(unsafe.Add(a, uint32(f)+312))
	if lY == 0 {
		goto dn
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if l3 != 0 {
		goto G
	}
do:
	m.StepsLeft = b - 1
	l4 = Fn21528(m, f, 424)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	b4 = l4
	goto U
dn:
	lZ = *(*int32)(unsafe.Add(a, uint32(f)+332))
	*(*int32)(unsafe.Add(a, uint32(f)+332)) = lZ + 1
	goto do
dl:
	l6 = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(f)+328))
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = l7 + 1
	j = da
	goto s
dm:
	l8 = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(f)+340)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(f)+328))
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = l9 + 1
	j = db
	goto s
a9:
	me = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	ge = m.T0[me].(func(*base.Module, int32) int32)(m, 424)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, _consts[78]))
	if uint32(mg) <= 423 {
		goto dp
	}
dq:
	kC = *(*int64)(unsafe.Add(a, _consts[79]))
	if kC <= 0 {
		goto ar
	}
	kD = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	kE = base.I64_extend_i32_s(ge)
	if kC-kE <= kD {
		goto dr
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
ar:
	mh = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	b3 = m.T0[mh].(func(*base.Module, int32) int32)(m, ge)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if b3 == 0 {
		goto G
	}
	mj = *(*int32)(unsafe.Add(a, _consts[82]))
	m.StepsLeft = b - 1
	mk = m.T0[mj].(func(*base.Module, int32) int32)(m, b3)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, _consts[80]))
	dc = mk + mm
	*(*int32)(unsafe.Add(a, _consts[80])) = dc
	mn = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(mn) < uint32(dc) {
		goto ds
	}
dt:
	mo = 46129400
	mp = *(*int32)(unsafe.Add(a, _consts[84]))
	dd = mp + 1
	*(*int32)(unsafe.Add(a, _consts[84])) = dd
	mq = *(*int32)(unsafe.Add(a, _consts[85]))
	if uint32(dd) <= uint32(mq) {
		j = b3
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = dd
	j = b3
	goto s
dp:
	*(*int32)(unsafe.Add(a, _consts[78])) = 424
	goto dq
dr:
	*(*int32)(unsafe.Add(a, _consts[81])) = 1
	kF = *(*int64)(unsafe.Add(a, _consts[86]))
	if base.B2i32(kF == 0)|base.B2i32(kD < kF-kE) != 0 {
		goto ar
	}
	goto G
ds:
	*(*int32)(unsafe.Add(a, _consts[83])) = dc
	goto dt
c4:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = ba
	*(*int64)(unsafe.Add(a, uint32(G))) = ba
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = ba
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = ba
	mz = 65535
	*(*uint16)(unsafe.Add(a, uint32(G)+34)) = uint16(mz)
	mA = 122
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(mA)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 1
	goto c5
cJ:
	gq = *(*int32)(unsafe.Add(a, uint32(df)+40))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if mR != 118 {
		r = e
		goto b
	}
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+8))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	if b6 == 0 {
		r = e
		goto b
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+1)))
	if mS|base.B2i32(b5 == b6)|base.B2i32(dh == b6) != 0 {
		r = e
		goto b
	}
	b7 = b6
	goto cK
j:
	m.StepsLeft = b - 1
	Fn21470(m, aG)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = l0
	n = l1
	w = l2
	A = oH
	X = e
	k = c
	t = d
	B = i
	C = g
	P = h
	Q = l
	R = o
	goto e
cM:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+34)))
	if mU&128 != 0 {
		aG = bg
		goto j
	}
	aV = 0
	dj = int32(*(*int16)(unsafe.Add(a, uint32(ao)+32)))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+260))
	if dk == aV {
		aC = aV
		goto L
	}
	mV = *(*int32)(unsafe.Add(a, uint32(dk)+100))
	gt = mV + dj*40
	gu = gt - 24
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if mW&1 != 0 {
		aC = aV
		goto L
	}
	mX = *(*int32)(unsafe.Add(a, uint32(dk)))
	m.StepsLeft = b - 1
	T = Fn21428(m, mX)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if T == 0 {
		aC = aV
		goto L
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	if mZ&144 != 0 {
		goto du
	}
dv:
	dl = gt - 40
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+16))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = dm
	tC = *(*int64)(unsafe.Add(a, uint32(dl)+8))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(T))) = tD
	gv = dm & -4097
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(gv)
	if dm&18 == 0 {
		goto as
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gu)+1)))
	if m1&32 != 0 {
		goto as
	}
	m2 = gv | 16384
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(m2)
	m.StepsLeft = b - 1
	m3 = Fn21479(m, T)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
as:
	aC = T
L:
	if aC == 0 {
		dn = aV
		goto at
	}
	tE = int64(*(*uint16)(unsafe.Add(a, uint32(aC)+16)))
	if int64(1)<<(uint(tE)%64)&1125899907104772 == 0 {
		dn = aV
		goto at
	}
	m.StepsLeft = b - 1
	m5 = Fn21475(m, aC)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	dn = m5
at:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gw = 1
	if 31 < dj {
		goto dw
	}
	do = gw << (uint(dj-gw) % 32)
dx:
	m7 = *(*int32)(unsafe.Add(a, uint32(b9)+220))
	*(*int32)(unsafe.Add(a, uint32(b9)+220)) = do | m7
	m8 = *(*int32)(unsafe.Add(a, uint32(b9)+224))
	*(*int32)(unsafe.Add(a, uint32(b9)+224)) = m8 & (do ^ -1)
	y = dn
	ap = aC
	goto cN
du:
	m.StepsLeft = b - 1
	Fn21419(m, T)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	goto dv
dw:
	do = -2147483648
	goto dx
ak:
	if 0 <= base.I32_extend8_s(Z) {
		aq = gz
		goto al
	}
	gA = 255
	if Z&gA == gA {
		goto dy
	}
	cb = gy + 1
	if uint32(ca) < 192 {
		gJ = cb
		du = ca
		goto au
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[87]))))
	gC = int32(*(*int8)(unsafe.Add(a, uint32(cb))))
	if gC <= -65 {
		goto dz
	}
	gI = cb
	cc = gB
dA:
	if uint32(cc-65533) < 4294901891 {
		goto dB
	}
	if cc&-2048 != 55296 {
		gJ = gI
		du = cc
		goto au
	}
	D = z
	K = Z
	L = aD
	goto f
dy:
	D = z
	K = 255
	L = aD
	goto f
au:
	if du == 2047 {
		goto dC
	}
	if du == 55295 {
		goto dD
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+80)))
	if nb == 2 {
		goto dE
	}
	aq = gJ - y
	goto al
dz:
	gD = cb
	gE = gB
	gF = gC
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = gF&63 | gE<<6
	dt = gD + 1
	gH = int32(*(*int8)(unsafe.Add(a, uint32(dt))))
	if gH < -64 {
		gD = dt
		gE = gG
		gF = gH
		goto dF
	}
	gI = dt
	cc = gG
	goto dA
dB:
	D = z
	K = Z
	L = aD
	goto f
dC:
	D = z
	K = Z
	L = aD
	goto f
dD:
	D = z
	K = Z
	L = aD
	goto f
dE:
	D = z
	K = Z
	L = aD
	goto f
cP:
	D = aq
	K = aa
	L = z
	goto f
cQ:
	D = aq
	K = aa
	L = z
	goto f
cR:
	D = aq
	K = aa
	L = z
	goto f
cS:
	m.StepsLeft = b - 1
	ni = Fn23713(m, y)
	a = m.M
	b = m.StepsLeft
	bt = ni & 1073741823
	goto cT
cU:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(p))) = bb
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = bb
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bb
	nk = 65535
	*(*uint16)(unsafe.Add(a, uint32(p)+34)) = uint16(nk)
	nl = 118
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(nl)
	dw = p + 52
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dw
	if bt != 0 {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1
	nm = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+dw))) = uint8(nm)
	goto cV
dG:
	base.MemoryCopy(m, dw, y, bt)
	goto dH
w:
	if di != 157 {
		goto dI
	}
	aY = 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hh = int32(*(*int16)(unsafe.Add(a, uint32(ao)+32)))
	if 31 < hh {
		goto dJ
	}
	dD = aY << (uint(hh-aY) % 32)
dK:
	nQ = *(*int32)(unsafe.Add(a, uint32(aF)+220))
	*(*int32)(unsafe.Add(a, uint32(aF)+220)) = dD | nQ
	nR = *(*int32)(unsafe.Add(a, uint32(aF)+224))
	*(*int32)(unsafe.Add(a, uint32(aF)+224)) = nR & (dD ^ -1)
	if cd == 0 {
		goto dL
	}
	nS = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(nS)+1)))
	if nT == 0 {
		ar = aY
		goto x
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if hi == 0 {
		goto dM
	}
	hk = hi - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(hk)
	nV = *(*int32)(unsafe.Add(a, uint32(d+hk&255<<2)+132))
	cg = nV
dN:
	m.StepsLeft = b - 1
	nW = Fn22058(m, d, ao, cg)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	nY = *(*int32)(unsafe.Add(a, uint32(aF)))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+83)))
	if nZ != 0 {
		goto dO
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(aF)+104))
	n1 = *(*int32)(unsafe.Add(a, uint32(aF)+108))
	hl = 20
	hm = n0 + n1*hl - hl
dP:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(hm)+12)) = hn
	if cg == hn {
		ar = aY
		goto x
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(dE) {
		ar = aY
		goto x
	}
	n2 = dE + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(n2)
	*(*int32)(unsafe.Add(a, uint32(d+dE<<2)+132)) = cg
	ar = aY
x:
	m.StepsLeft = b - 1
	Fn21470(m, ap)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(n4)+24))
	if p != 0 {
		goto dQ
	}
	by = 0
dR:
	dF = gn & 8
	if dF != 0 {
		goto M
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(d)))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+83)))
	if n8 != 0 {
		goto M
	}
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	oa = n9 | 1024
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(oa)
	hp = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if hq == 0 {
		goto M
	}
	ci = 0
	dG = hq
	hr = hp
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = dG & 255
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+uint32(_consts[88]))))
	oc = dG & (ob ^ -1 | 223)
	*(*uint8)(unsafe.Add(a, uint32(hr))) = uint8(oc)
	od = *(*int32)(unsafe.Add(a, uint32(by)+8))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+uint32(_consts[89]))))
	*(*uint8)(unsafe.Add(a, uint32(od+ci))) = uint8(oe)
	ht = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hu = 1
	hv = ci + hu
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(ci+ht+hu))))
	if hw != 0 {
		ci = hv
		dG = hw
		hr = ht + hv
		goto dS
	}
M:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if of == 0 {
		goto dT
	}
	hC = ar
dU:
	if dF != 0 {
		goto dV
	}
	dN = 8874584
dW:
	if ch != 0 {
		goto dX
	}
	hE = 0
dY:
	m.StepsLeft = b - 1
	om = Fn22140(m, d, hE, dN)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bA = Fn21867(m, d, 58, om, p)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if bA == 0 {
		goto av
	}
	op = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = op & 3
	if hF == 0 {
		goto av
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = oq | hF
	or = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bA)+36)) = or
av:
	m.StepsLeft = b - 1
	hG = Fn22159(m, l1, bA, 259)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	if ch != 0 {
		goto dZ
	}
	hI = 0
d0:
	m.StepsLeft = b - 1
	ov = Fn22140(m, d, hI, dN)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bB = Fn21867(m, d, 57, ov, by)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if bB == 0 {
		goto aw
	}
	oy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hJ = oy & 3
	if hJ == 0 {
		goto aw
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = oz | hJ
	oA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bB)+36)) = oA
aw:
	m.StepsLeft = b - 1
	hK = Fn22159(m, l1, bB, 259)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22160(m, l0, l1, hG)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22160(m, l0, l1, hK)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bC = dO + l2*48
	if hC == 0 {
		r = bC
		goto b
	}
	hL = 48
	hM = dO + hG*hL
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+8)))
	*(*uint16)(unsafe.Add(a, uint32(hM)+8)) = uint16(hN)
	*(*int32)(unsafe.Add(a, uint32(hM)+16)) = l2
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+14)))
	oF = oE + 2
	*(*uint8)(unsafe.Add(a, uint32(bC)+14)) = uint8(oF)
	hO = dO + hK*hL
	*(*uint16)(unsafe.Add(a, uint32(hO)+8)) = uint16(hN)
	*(*int32)(unsafe.Add(a, uint32(hO)+16)) = l2
	r = bC
	goto b
cX:
	gU = u + N
	nx = 48
	*(*uint16)(unsafe.Add(a, uint32(gU))) = uint16(nx)
	m.StepsLeft = b - 1
	ny = Fn21580(m, u, gT)
	a = m.M
	b = m.StepsLeft
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(gV)
	if gV < ny {
		bv = ce
		goto A
	}
	goto cY
cZ:
	if gW == 45 {
		goto d1
	}
	gY = 0
d2:
	bu = 0
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(bu+(u+gX)))))
	if gZ != 0 {
		goto d4
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[90]))))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(nA)+uint32(_consts[89]))))
	g3 = nB
	g4 = 0
d5:
	if g3 == g4 {
		bv = ce
		goto A
	}
	goto c0
d1:
	gY = -1
	goto d2
d4:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(gZ)+uint32(_consts[89]))))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[90]))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(nz)+uint32(_consts[89]))))
	if g0 != g1 {
		g3 = g1
		g4 = g0
		goto d5
	}
	g2 = bu + 1
	if N+gY != g2 {
		bu = g2
		goto d3
	}
	bv = ce
	goto A
c1:
	aX = 1
	cf = gR - aX
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	nD = nC + aX
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(nD)
	nE = m.G0
	dC = nE - 16
	m.G0 = dC
	g5 = dC + 8
	m.StepsLeft = b - 1
	nF = Fn21580(m, u, g5)
	a = m.M
	b = m.StepsLeft
	if 0 < nF {
		bx = aX
		goto B
	}
	if N < dA {
		goto d6
	}
d7:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	g9 = base.B2i32(g8 == 45)
	if uint32(g9^-1+N) <= 2 {
		goto d8
	}
d9:
	bx = 0
B:
	m.G0 = dC + 16
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	nM = nL - 1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(nM)
	if bx == 0 {
		goto w
	}
	goto c2
d6:
	g6 = u + N
	nG = 48
	*(*uint16)(unsafe.Add(a, uint32(g6))) = uint16(nG)
	m.StepsLeft = b - 1
	nH = Fn21580(m, u, g5)
	a = m.M
	b = m.StepsLeft
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(g7)
	if g7 < nH {
		bx = aX
		goto B
	}
	goto d7
d8:
	if g8 == 45 {
		goto ea
	}
	ha = 0
eb:
	bw = 0
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(bw+(u+g9)))))
	if hb != 0 {
		goto ed
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[90]))))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(nJ)+uint32(_consts[89]))))
	hf = nK
	hg = 0
ee:
	if hf == hg {
		bx = aX
		goto B
	}
	goto d9
ea:
	ha = -1
	goto eb
ed:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[89]))))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[90]))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(nI)+uint32(_consts[89]))))
	if hc != hd {
		hf = hd
		hg = hc
		goto ee
	}
	he = bw + 1
	if N+ha != he {
		bw = he
		goto ec
	}
	bx = aX
	goto B
dI:
	ar = cd
	goto x
dJ:
	dD = -2147483648
	goto dK
dL:
	ar = 0
	goto x
dM:
	nU = *(*int32)(unsafe.Add(a, uint32(d)+48))
	hj = nU + 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hj
	cg = hj
	goto dN
dO:
	hm = 46129776
	goto dP
dQ:
	ho = 0
	m.StepsLeft = b - 1
	n5 = Fn21947(m, h, p, ho, ho)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	by = n5
	goto dR
dT:
	dH = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if dH != 0 {
		goto ef
	}
	hx = 0
eg:
	cj = hx + dH - 1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if dF != 0 {
		goto eh
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[89]))))
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(hy)
	if dI != 64 {
		goto ei
	}
	hz = 0
ej:
	dJ = hy
	hA = hz
ek:
	if dJ&255 != 191 {
		dL = cj
		dM = dJ
		goto ax
	}
	bz = cj
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oh = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if uint32(bz) <= uint32(oh) {
		goto em
	}
	oi = 128
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(oi)
	dK = bz - 1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if hB == 191 {
		bz = dK
		goto el
	}
	dL = dK
	dM = hB
ax:
	oj = dM + 1
	*(*uint8)(unsafe.Add(a, uint32(dL))) = uint8(oj)
	hC = hA
	goto dU
ef:
	m.StepsLeft = b - 1
	og = Fn23713(m, dH)
	a = m.M
	b = m.StepsLeft
	hx = og & 1073741823
	goto eg
eh:
	dJ = dI
	hA = ar
	goto ek
ei:
	hz = ar
	goto ej
em:
	dL = bz
	dM = 191
	goto ax
dV:
	dN = 44643680
	goto dW
dX:
	hD = 0
	m.StepsLeft = b - 1
	ok = Fn21947(m, h, ch, hD, hD)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	hE = ok
	goto dY
dZ:
	hH = 0
	m.StepsLeft = b - 1
	ot = Fn21947(m, h, ch, hH, hH)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	hI = ot
	goto d0
ci:
	dP = hQ + 1
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn22160(m, l0, j, dP-2)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	hR = 1
	hS = dP - hR
	if uint32(hR) < uint32(hS) {
		dP = hS
		goto en
	}
	goto cj
v:
	if bd == 0 {
		ac = l0
		U = l1
		V = l2
		W = c
		ad = d
		ae = i
		af = g
		ag = h
		ah = l
		al = o
		goto g
	}
	iv = 0
	d2 = iv
	iw = -1
	d3 = iv
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ix <= 0 {
		d7 = d3
		goto ay
	}
	pI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	as = pI
	cp = ix
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pJ = int32(*(*uint16)(unsafe.Add(a, uint32(as)+10)))
	pK = pJ & 65471
	*(*uint16)(unsafe.Add(a, uint32(as)+10)) = uint16(pK)
	bG = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if iw != bG {
		goto eq
	}
er:
	iB = 1
	if iB < cp {
		as = as + 48
		cp = cp - iB
		goto ep
	}
	d7 = d3
ay:
	if d7 == 0 {
		ac = l0
		U = l1
		V = l2
		W = c
		ad = d
		ae = i
		af = g
		ag = h
		ah = l
		al = o
		goto g
	}
	iK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iK <= 0 {
		ac = l0
		U = l1
		V = l2
		W = c
		ad = d
		ae = i
		af = g
		ag = h
		ah = l
		al = o
		goto g
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	iL = 0
	cq = p2
	ab = iL
	iM = iK + 1
	cr = iL
	cs = bg
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(cq+10))))
	if p3&64 == 0 {
		aK = ab
		a1 = cr
		bI = cs
		goto az
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cq)))
	iN = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if iN != 0 {
		goto et
	}
	cu = 0
eu:
	iP = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab == 0 {
		goto ev
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	p9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if p9 <= d8 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d8 + 1
	d9 = ab + d8<<4
	*(*int32)(unsafe.Add(a, uint32(d9+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(d9+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(d9+8))) = cu
	bH = ab
aA:
	if cs == 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	qg = Fn21549(m, S, ct)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	if qg != cr {
		bJ = bH
		goto N
	}
	aK = bH
	a1 = cr
	bI = cs
az:
	iQ = 1
	iR = iM - iQ
	if uint32(iQ) < uint32(iR) {
		cq = cq + 48
		ab = aK
		iM = iR
		cr = a1
		cs = bI
		goto es
	}
	if bI == 0 {
		bJ = aK
		goto N
	}
	ea = 0
	m.StepsLeft = b - 1
	eb = Fn21947(m, f, bI, ea, ea)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qj = Fn21550(m, S, eb)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	if base.B2i32(a1 == ea)|base.B2i32(qj == a1) == 0 {
		goto ey
	}
	aL = eb
ez:
	qo = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	q = Fn21377(m, qo, 52)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	if q != 0 {
		goto eA
	}
	if aL == 0 {
		bJ = aK
		goto N
	}
	qD = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn21358(m, qD, aL)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	bJ = aK
N:
	if bJ == 0 {
		ac = l0
		U = l1
		V = l2
		W = c
		ad = d
		ae = i
		af = g
		ag = h
		ah = l
		al = o
		goto g
	}
	m.StepsLeft = b - 1
	Fn21535(m, f, bJ)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	ac = l0
	U = l1
	V = l2
	W = c
	ad = d
	ae = i
	af = g
	ag = h
	ah = l
	al = o
	goto g
aB:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = -1
	pH = 512
	*(*uint16)(unsafe.Add(a, uint32(J)+12)) = uint16(pH)
	*(*int64)(unsafe.Add(a, uint32(j)+416)) = 0
	ac = l0
	U = l1
	V = l2
	W = c
	ad = d
	ae = i
	af = g
	ag = h
	ah = l
	al = o
	goto g
ck:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = -1
	oN = 512
	*(*uint16)(unsafe.Add(a, uint32(J)+12)) = uint16(oN)
	kG = -1
	*(*int64)(unsafe.Add(a, uint32(j)+416)) = kG
	bV = kG
	goto cv
aC:
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = -1
	o2 = 1024
	*(*uint16)(unsafe.Add(a, uint32(H)+12)) = uint16(o2)
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(H)+10)))
	h7 = 32
	o4 = o3 | h7
	*(*uint16)(unsafe.Add(a, uint32(H)+10)) = uint16(o4)
	h8 = v + h7
	ck = 0
	base.MemoryFill(m, h8, ck, int32(384))
	*(*uint8)(unsafe.Add(a, uint32(v)+9)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ck
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = h8
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 34359738368
	o5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn22158(m, v, o6, 44)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if 0 < h9 {
		goto eB
	}
eC:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if o9 != 0 {
		goto aB
	}
	ic = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ic <= 0 {
		goto aB
	}
	pa = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bE = pa
	id = 0
	e0 = 0
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = *(*int32)(unsafe.Add(a, uint32(bE)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(pb))))
	if base.B2i32(uint32(cl) <= 58)&(base.B2i32(cl == 45)|base.B2i32(53 < uint32(cl))|base.B2i32(cl&62 == 50)) == 0 {
		goto eE
	}
eF:
	ie = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	pd = *(*int32)(unsafe.Add(a, uint32(F)+504))
	if ie == pd {
		cP = 1
		goto O
	}
	kL = 0
	ig = *(*int32)(unsafe.Add(a, uint32(F)+500))
	if ig < 2 {
		cP = kL
		goto O
	}
	dX = dQ
	ih = ig - 1
	e1 = 1
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = *(*int32)(unsafe.Add(a, uint32(dX)))
	if ie == pe {
		goto eH
	}
	ii = ih - 1
	if ii != 0 {
		dX = dX + 4
		ih = ii
		e1 = e1 + 1
		goto eG
	}
	cP = kL
O:
	e2 = cP | e0
eI:
	ij = id + 1
	if ij != ic {
		bE = bE + 48
		id = ij
		e0 = e2
		goto eD
	}
	aQ = 0
	ax = e2 & bc
	goto z
aD:
	o1 = *(*int32)(unsafe.Add(a, uint32(f)+328))
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = o1 + 1
	v = h6
	goto aC
cm:
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+316)))
	if uint32(oP) <= 415 {
		goto eJ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+344))
	if dS != 0 {
		goto eK
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)+340))
	if dT != 0 {
		goto eL
	}
	oV = *(*int32)(unsafe.Add(a, uint32(f)+336))
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = oV + 1
aE:
	m.StepsLeft = b - 1
	hV = Fn21528(m, f, 416)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if hV != 0 {
		v = hV
		goto aC
	}
	aQ = 0
	ax = bc
	goto z
eJ:
	oQ = *(*int32)(unsafe.Add(a, uint32(f)+312))
	if oQ == 0 {
		goto eM
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	if oS == 0 {
		goto aE
	}
	aQ = 0
	ax = bc
	goto z
eM:
	oR = *(*int32)(unsafe.Add(a, uint32(f)+332))
	*(*int32)(unsafe.Add(a, uint32(f)+332)) = oR + 1
	goto aE
eK:
	oT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = oT
	h6 = dS
	goto aD
eL:
	oU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(f)+340)) = oU
	h6 = dT
	goto aD
co:
	bU = int64(1) << (uint(eX) % 64)
	goto J
cp:
	oY = *(*int32)(unsafe.Add(a, uint32(j)+24))
	oZ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(oY+oZ*48)+20))
	if hX == h2 {
		cO = 1
		goto P
	}
	kJ = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(F)+500))
	if h3 < 2 {
		cO = kJ
		goto P
	}
	dV = dQ
	h4 = h3 - 1
	eY = 1
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if h2 == o0 {
		goto eO
	}
	h5 = h4 - 1
	if h5 != 0 {
		dV = dV + 4
		h4 = h5
		eY = eY + 1
		goto eN
	}
	cO = kJ
P:
	eZ = bU | cO
	goto cq
eO:
	cO = int64(1) << (uint(eY) % 64)
	goto P
cr:
	kK = eW & eZ
	goto cs
eB:
	dW = h9 + 1
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn22160(m, l0, v, dW-2)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	ia = 1
	ib = dW - ia
	if uint32(ia) < uint32(ib) {
		dW = ib
		goto eP
	}
	goto eC
eE:
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+12)))
	if pc != 64 {
		e2 = e0
		goto eI
	}
	goto eF
eH:
	cP = int64(1) << (uint(e1) % 64)
	goto O
ct:
	if ax != 0 {
		H = H + 48
		dR = dR - 1
		eW = aQ
		bc = ax
		goto cl
	}
	goto cu
cw:
	if aI == 0 {
		cm = aH
		goto cx
	}
	bd = bV
	goto v
cz:
	if bF != 0 {
		aH = aJ
		aI = dY
		goto K
	}
	cn = aJ + 48
	goto cA
cB:
	iq = aZ & 65509
	goto cC
cD:
	is = 8
	goto cE
cF:
	it = is
	goto cG
eQ:
	pN = *(*int32)(unsafe.Add(a, uint32(as)))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+12))
	iC = *(*int32)(unsafe.Add(a, uint32(as)+24))
	at = as
	iD = cp
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pP = *(*int32)(unsafe.Add(a, uint32(at+20)))
	if bG != pP {
		goto eS
	}
	d5 = 0
	pS = *(*int32)(unsafe.Add(a, uint32(at+24)))
	if pS != iC {
		a0 = d5
		goto Q
	}
	iF = *(*int32)(unsafe.Add(a, uint32(at)))
	if base.B2i32(iC != -2) == 0 {
		goto eT
	}
	d6 = iF
eU:
	pX = *(*int32)(unsafe.Add(a, uint32(d6)+16))
	m.StepsLeft = b - 1
	iG = Fn22028(m, pX)
	a = m.M
	b = m.StepsLeft
	pY = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	m.StepsLeft = b - 1
	pZ = Fn22028(m, pY)
	a = m.M
	b = m.StepsLeft
	if pZ != iG {
		goto eV
	}
	iH = 0
eW:
	if iH != 0 {
		a0 = d5
		goto Q
	}
	iI = at + 10
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(iI))))
	p1 = p0 | 64
	*(*uint16)(unsafe.Add(a, uint32(iI))) = uint16(p1)
eX:
	iJ = iD - 1
	if 0 < iJ {
		at = at + 48
		iD = iJ
		goto eR
	}
	a0 = 1
Q:
	if a0|d2 == 0 {
		d2 = d2 + 1
		iw = bG
		d3 = a0
		goto eo
	}
	d7 = a0
	goto ay
eq:
	pL = *(*int32)(unsafe.Add(a, uint32(F)+504))
	if pL == bG {
		cQ = 1
		goto R
	}
	kM = 0
	iy = *(*int32)(unsafe.Add(a, uint32(F)+500))
	if iy < 2 {
		cQ = kM
		goto R
	}
	d4 = F + 508
	iz = iy - 1
	e3 = 1
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pM = *(*int32)(unsafe.Add(a, uint32(d4)))
	if bG == pM {
		goto eZ
	}
	iA = iz - 1
	if iA != 0 {
		d4 = d4 + 4
		iz = iA
		e3 = e3 + 1
		goto eY
	}
	cQ = kM
R:
	if bd&cQ != 0 {
		goto eQ
	}
	goto er
eZ:
	cQ = int64(1) << (uint(e3) % 64)
	goto R
eS:
	iE = at + 10
	pQ = int32(*(*uint16)(unsafe.Add(a, uint32(iE))))
	pR = pQ & 65471
	*(*uint16)(unsafe.Add(a, uint32(iE))) = uint16(pR)
	goto eX
eT:
	pT = *(*int32)(unsafe.Add(a, uint32(iF)+12))
	m.StepsLeft = b - 1
	pU = Fn22108(m, S, pT, pO, -1)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	if pU != 0 {
		a0 = d5
		goto Q
	}
	pW = *(*int32)(unsafe.Add(a, uint32(at)))
	d6 = pW
	goto eU
eV:
	iH = iG
	goto eW
et:
	iO = 0
	m.StepsLeft = b - 1
	p4 = Fn21947(m, f, iN, iO, iO)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	cu = p4
	goto eu
ev:
	p6 = *(*int32)(unsafe.Add(a, uint32(iP)))
	m.StepsLeft = b - 1
	p7 = Fn21889(m, p6, cu)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	bH = p7
	goto aA
ew:
	qa = *(*int32)(unsafe.Add(a, uint32(iP)))
	m.StepsLeft = b - 1
	qb = Fn21958(m, qa, ab, cu)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	bH = qb
	goto aA
ex:
	qd = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	m.StepsLeft = b - 1
	qe = Fn21549(m, S, ct)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	aK = bH
	a1 = qe
	bI = qd
	goto az
ey:
	ql = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.StepsLeft = b - 1
	qm = Fn22140(m, S, eb, ql)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	aL = qm
	goto ez
eA:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(q))) = be
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = be
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = iS
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = be
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = be
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = be
	qq = 65535
	*(*uint16)(unsafe.Add(a, uint32(q)+34)) = uint16(qq)
	qr = 50
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(qr)
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ec
	if aL == iS {
		ed = ec
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aL
	qs = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = qs & 4194824
	iT = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	if iT <= 0 {
		ed = ec
		goto aF
	}
	iU = iT + 1
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = iU
	ed = iU
aF:
	qt = *(*int32)(unsafe.Add(a, uint32(S)))
	iV = *(*int32)(unsafe.Add(a, uint32(qt)+140))
	if iV < ed {
		goto e0
	}
e1:
	qv = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	iW = qv & 3
	if iW != 0 {
		goto e2
	}
e3:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aK
	m.StepsLeft = b - 1
	iX = Fn22159(m, l1, q, 3)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22160(m, l0, l1, iX)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	iZ = 48
	i0 = iY + iX*iZ
	*(*int32)(unsafe.Add(a, uint32(i0)+16)) = l2
	ee = iY + l2*iZ
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(ee)+8)))
	*(*uint16)(unsafe.Add(a, uint32(i0)+8)) = uint16(qA)
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+14)))
	qC = qB + 1
	*(*uint8)(unsafe.Add(a, uint32(ee)+14)) = uint8(qC)
	ac = l0
	U = l1
	V = l2
	W = c
	ad = d
	ae = i
	af = g
	ag = h
	ah = l
	al = o
	goto g
e0:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = iV
	m.StepsLeft = b - 1
	Fn21414(m, S, 8976897, g+16)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	goto e1
e2:
	qw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = qw | iW
	qx = *(*int32)(unsafe.Add(a, uint32(c9)+36))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = qx
	goto e3
bN:
	i3 = 256
	goto bO
bP:
	i4 = 1
	goto bQ
bR:
	i5 = int32(2) << (uint(x-54) % 32)
	goto bS
bm:
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	qK = qJ | 2048
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(qK)
	goto bn
t:
	if x != 51 {
		r = e
		goto b
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jA&1 != 0 {
		r = e
		goto b
	}
	jB = 0
	aM = aT
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if 2 <= uint32(ep-173) {
		goto e5
	}
	rE = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	aM = rE
	goto e4
bo:
	eg = ef
	bK = an
	goto Z
bp:
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i7 <= 0 {
		goto t
	}
	cw = 0
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qN = *(*int32)(unsafe.Add(a, uint32(l0+cw*48)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(qN)+8))
	if i8 == 0 {
		goto aG
	}
	eh = i8
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = *(*int32)(unsafe.Add(a, uint32(eh)+40))
	if qO == 0 {
		goto e8
	}
	m.StepsLeft = b - 1
	qP = Fn22207(m, l0, g+20, bK, cw)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	if qP == 0 {
		goto t
	}
	goto bq
aG:
	ja = cw + 1
	if ja != i7 {
		cw = ja
		goto e6
	}
	goto t
e8:
	i9 = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	if i9 != 0 {
		eh = i9
		goto e7
	}
	goto aG
br:
	a4 = e
	E = c
	ek = ei
	el = e
	goto aa
bs:
	jb = 0
	m.StepsLeft = b - 1
	ej = Fn21947(m, h, c, jb, jb)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	if qW == 0 {
		au = ej
		goto bt
	}
	if ej == 0 {
		aO = g
		goto l
	}
	m.StepsLeft = b - 1
	Fn21358(m, h, ej)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	aO = g
	goto l
bu:
	q3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+10)))
	q4 = q3 | 2048
	*(*uint16)(unsafe.Add(a, uint32(a2)+10)) = uint16(q4)
	goto bv
bw:
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(au)+4)))
	if q9&513 != 0 {
		a3 = bL
		goto u
	}
	if jg != 45 {
		goto aH
	}
	ra = *(*int32)(unsafe.Add(a, uint32(jf)))
	if ra < 2 {
		goto aH
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+20)))
	if rb&64 != 0 {
		a3 = bL
		goto u
	}
aH:
	jh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	m.StepsLeft = b - 1
	ji = Fn22028(m, jh)
	a = m.M
	b = m.StepsLeft
	jj = *(*int32)(unsafe.Add(a, uint32(au)+16))
	m.StepsLeft = b - 1
	jk = Fn22028(m, jj)
	a = m.M
	b = m.StepsLeft
	jl = 67
	if base.B2i32(ji != jk)&(base.B2i32(ji < jl)|base.B2i32(jk < jl)) != 0 {
		a3 = bL
		goto u
	}
	m.StepsLeft = b - 1
	jm = Fn21550(m, d, jh)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto a
	}
	if jm != 0 {
		goto e9
	}
	rd = *(*int32)(unsafe.Add(a, uint32(d)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)+8))
	jn = re
fa:
	m.StepsLeft = b - 1
	jo = Fn21550(m, d, jj)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	if jo != 0 {
		goto fb
	}
	rg = *(*int32)(unsafe.Add(a, uint32(d)))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+8))
	jp = rh
fc:
	a3 = base.B2i32(jn == jp)
	goto u
e9:
	jn = jm
	goto fa
fb:
	jp = jo
	goto fc
bx:
	em = cx
	goto ac
bz:
	eo = en
	goto ad
bA:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+5)))
	if rs&2 != 0 {
		eo = cz
		goto ad
	}
	goto bB
bE:
	jw = 55
	rx = jv - jw ^ 2 + jw
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(rx)
	goto bF
bG:
	jz = int32(2) << (uint(cA-54) % 32)
	goto bL
bH:
	jx = 256
	goto bI
bJ:
	jy = 1
	goto bK
aI:
	if jE != 0 {
		r = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8674610
	rF = 171
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(rF)
	rG = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(rG)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jA | 536870912
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	O = l0
	n = l1
	w = l2
	A = rH
	X = e
	k = c
	t = d
	B = i
	C = g
	P = h
	Q = l
	R = o
	goto e
fd:
	jE = av
	goto aI
e5:
	if ep == 176 {
		goto fe
	}
	eq = ep
ff:
	switch eq - 154 {
	case 0, 1, 2:
		av = jB
		goto k
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto fg
	case 14:
		goto fh
	default:
	}
	if eq == 118 {
		av = jB
		goto k
	}
fg:
	av = 1
k:
	goto fd
fe:
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+2)))
	eq = rA
	goto ff
fh:
	jC = 1
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+6)))
	if rB&32 != 0 {
		av = jC
		goto k
	}
	er = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	if er == 0 {
		av = jC
		goto k
	}
	cB = 0
	es = int32(*(*int16)(unsafe.Add(a, uint32(aM)+32)))
	if es < cB {
		av = cB
		goto k
	}
	jD = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if jD == 0 {
		av = cB
		goto k
	}
	rC = int32(*(*int16)(unsafe.Add(a, uint32(er)+34)))
	if rC <= es {
		av = cB
		goto k
	}
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(jD+es*12)+4)))
	jE = base.B2i32(rD&15 == 0)
	goto aI
V:
	sb = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if sb != 0 {
		goto d
	}
	jP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	if sc != 177 {
		goto d
	}
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if sd&16 == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	se = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	if se != 0 {
		goto fi
	}
fj:
	sg = *(*int32)(unsafe.Add(a, uint32(a5)+60))
	if sg != 0 {
		goto d
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+5)))
	if sh&16 != 0 {
		goto d
	}
	si = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	if si != 0 {
		goto d
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if sj != 44 {
		goto d
	}
	sk = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 255 < sl {
		goto d
	}
	cD = 1
	cE = jP
	eu = 177
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eu&255 == 176 {
		goto fl
	}
	jQ = eu
fm:
	jR = jQ & 255
	if jR != 177 {
		goto fn
	}
	jS = cE
fo:
	so = *(*int32)(unsafe.Add(a, uint32(jS)+20))
	sp = *(*int32)(unsafe.Add(a, uint32(so)))
	jT = sp
fp:
	if jT <= cD-1 {
		goto c
	}
	m.StepsLeft = b - 1
	jU = Fn22159(m, n, k, 32770)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	jV = jU * 48
	sr = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(jV+sr)+28)) = cD
	m.StepsLeft = b - 1
	Fn22160(m, O, n, jU)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(n)+24))
	jX = jW + jV
	*(*int32)(unsafe.Add(a, uint32(jX)+16)) = w
	ev = jW + w*48
	st = int32(*(*uint16)(unsafe.Add(a, uint32(ev)+8)))
	*(*uint16)(unsafe.Add(a, uint32(jX)+8)) = uint16(st)
	su = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+14)))
	jY = 1
	sv = su + jY
	*(*uint8)(unsafe.Add(a, uint32(ev)+14)) = uint8(sv)
	jZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	cD = cD + jY
	cE = jZ
	eu = sw
	goto fk
ba:
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if jF == 176 {
		goto fq
	}
	jG = jF
fr:
	jH = jG & 255
	if jH != 177 {
		goto fs
	}
	jI = bM
ft:
	rL = *(*int32)(unsafe.Add(a, uint32(jI)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(rL)))
	if bN < 2 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if jJ == 176 {
		goto fu
	}
	jK = jJ
fv:
	jL = jK & 255
	if jL != 177 {
		goto fw
	}
	jM = bO
fx:
	rO = *(*int32)(unsafe.Add(a, uint32(jM)+20))
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	if rP != bN {
		goto r
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+5)))
	if rQ&16 != 0 {
		goto fy
	}
fz:
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if rS != 44 {
		goto r
	}
	cC = 0
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.StepsLeft = b - 1
	rU = Fn22054(m, t, rT, cC, bN)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	rW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.StepsLeft = b - 1
	rX = Fn22054(m, t, rW, cC, bN)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	m.StepsLeft = b - 1
	bP = Fn21867(m, t, rZ, rU, rX)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	if bP == 0 {
		goto aJ
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jN = r1 & 3
	if jN == 0 {
		goto aJ
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = r2 | jN
	r3 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(bP)+36)) = r3
aJ:
	m.StepsLeft = b - 1
	r4 = Fn22159(m, n, bP, 32769)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22160(m, O, n, r4)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	jO = cC + 1
	if bN != jO {
		cC = jO
		goto fA
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	et = r7 + w*48
	r8 = 8192
	*(*uint16)(unsafe.Add(a, uint32(et)+12)) = uint16(r8)
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(et)+10)))
	sa = r9 | 6
	*(*uint16)(unsafe.Add(a, uint32(et)+10)) = uint16(sa)
	goto c
r:
	if A&255 != 50 {
		goto d
	}
	goto V
fq:
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+2)))
	jG = rJ
	goto fr
fs:
	if jH != 139 {
		goto r
	}
	rK = *(*int32)(unsafe.Add(a, uint32(bM)+20))
	jI = rK
	goto ft
fu:
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+2)))
	jK = rM
	goto fv
fw:
	if jL != 139 {
		goto r
	}
	rN = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	jM = rN
	goto fx
fy:
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+5)))
	if rR&16 != 0 {
		goto r
	}
	goto fz
fi:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+5)))
	if sf&2 == 0 {
		goto d
	}
	goto fj
fl:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+2)))
	jQ = sm
	goto fm
fn:
	if jR != 139 {
		jT = 1
		goto fp
	}
	sn = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	jS = sn
	goto fo
C:
	eD = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if sR != 168 {
		goto c
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(eD)+44))
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(j9)+43)))
	if sS != 1 {
		goto c
	}
	ka = j9 + 52
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ka)))
	sT = *(*int32)(unsafe.Add(a, uint32(eE)))
	if sT != P {
		ka = eE + 24
		goto fB
	}
	kb = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	sU = *(*int32)(unsafe.Add(a, uint32(kb)))
	kc = *(*int32)(unsafe.Add(a, uint32(sU)+72))
	if kc == 0 {
		goto c
	}
	sV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.StepsLeft = b - 1
	kd = m.T0[kc].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, kb, 2, sV, C+20, C+28)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	if kd < 150 {
		goto c
	}
	sX = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	eF = sX
	eG = eD
	eH = 1
	eI = kd
	goto Y
bb:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if a6 == 0 {
		goto c
	}
	sy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if sy != 2 {
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if sz != 168 {
		goto C
	}
	sA = *(*int32)(unsafe.Add(a, uint32(ew)+44))
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(sA)+43)))
	if sB != 1 {
		goto C
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cG = 0
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(cG+cF))))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[91]))))
	if ex == j1 {
		goto fD
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+uint32(_consts[89]))))
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+uint32(_consts[89]))))
	if sC == sD {
		goto aK
	}
	cH = 0
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(cH+cF))))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[92]))))
	if ey != j2 {
		goto fF
	}
	if ey != 0 {
		goto aL
	}
	cK = 44662472
S:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+4)))
	if j5 == 0 {
		goto C
	}
	sK = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	eF = sK
	eG = ew
	eH = 1
	eI = j5
	goto Y
aK:
	cG = cG + 1
	goto fC
fD:
	if ex != 0 {
		goto aK
	}
	cK = 44662464
	goto S
fG:
	cI = 0
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(cI+cF))))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[93]))))
	if ez != j3 {
		goto fI
	}
	if ez == 0 {
		goto fJ
	}
fK:
	cI = cI + 1
	goto fH
aL:
	cH = cH + 1
	goto fE
fF:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[89]))))
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+uint32(_consts[89]))))
	if sE == sF {
		goto aL
	}
	goto fG
fJ:
	cK = 44662480
	goto S
fI:
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(ez)+uint32(_consts[89]))))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+uint32(_consts[89]))))
	if sG == sH {
		goto fK
	}
	cJ = 0
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+cF))))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[94]))))
	if eA != j4 {
		goto fM
	}
	if eA == 0 {
		cK = 44662488
		goto S
	}
fN:
	cJ = cJ + 1
	goto fL
fM:
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[89]))))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(j4)+uint32(_consts[89]))))
	if sI != sJ {
		goto C
	}
	goto fN
bc:
	sM = *(*int32)(unsafe.Add(a, uint32(bR)+44))
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(sM)+43)))
	cL = base.B2i32(sN == 1)
	goto bd
be:
	eB = 0
	eC = bR
	cM = cL
	goto X
W:
	eB = bQ
	eC = bR
	cM = cL
	goto X
bf:
	j8 = base.I32_wrap_i64(int64(base.Ui64(int64(4919619642948845637)) >> (uint(base.I64_extend_i32_u(j7)&255<<3) % 64)))
	goto bg
bi:
	kg = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	sZ = *(*int32)(unsafe.Add(a, uint32(B)+504))
	if kg == sZ {
		ay = 1
		goto o
	}
	kh = *(*int32)(unsafe.Add(a, uint32(B)+500))
	if kh < 2 {
		ay = 0
		goto o
	}
	ki = kh - 1
	eN = ke
	e4 = 1
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if kg == s0 {
		ay = int64(1) << (uint(e4) % 64)
		goto o
	}
	kj = ki - 1
	if kj != 0 {
		ki = kj
		eN = eN + 4
		e4 = e4 + 1
		goto fO
	}
	ay = 0
	goto o
bj:
	kl = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	s2 = *(*int32)(unsafe.Add(a, uint32(B)+504))
	if kl == s2 {
		aR = 1
		goto p
	}
	km = *(*int32)(unsafe.Add(a, uint32(B)+500))
	if km < 2 {
		aR = 0
		goto p
	}
	kn = km - 1
	eO = ke
	e5 = 1
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if kl == s3 {
		aR = int64(1) << (uint(e5) % 64)
		goto p
	}
	ko = kn - 1
	if ko != 0 {
		kn = ko
		eO = eO + 4
		e5 = e5 + 1
		goto fP
	}
	aR = 0
	goto p
bk:
	if aj != 0 {
		goto fQ
	}
	aN = 0
fR:
	s6 = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	s = Fn21377(m, s6, 52)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	if s != 0 {
		goto fS
	}
	if aN == 0 {
		goto T
	}
	th = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	Fn21358(m, th, aN)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
T:
	m.StepsLeft = b - 1
	tj = Fn22159(m, n, s, 3)
	a = m.M
	b = m.StepsLeft
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	tl = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	kr = 48
	ks = tj * kr
	tm = *(*int32)(unsafe.Add(a, uint32(n)+24))
	a7 = ks + tm
	tn = int32(*(*int16)(unsafe.Add(a, uint32(ak)+32)))
	*(*int32)(unsafe.Add(a, uint32(a7)+24)) = tn
	*(*int64)(unsafe.Add(a, uint32(a7)+32)) = ay | R
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = tl
	*(*uint8)(unsafe.Add(a, uint32(a7)+15)) = uint8(eI)
	to = 64
	*(*uint16)(unsafe.Add(a, uint32(a7)+12)) = uint16(to)
	kt = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ku = kt + ks
	*(*int32)(unsafe.Add(a, uint32(ku)+16)) = w
	a8 = kt + w*kr
	tJ = *(*int64)(unsafe.Add(a, uint32(a8)+40))
	*(*int64)(unsafe.Add(a, uint32(a7)+40)) = tJ
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+8)))
	*(*uint16)(unsafe.Add(a, uint32(ku)+8)) = uint16(tp)
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+14)))
	tr = tq + 1
	*(*uint8)(unsafe.Add(a, uint32(a8)+14)) = uint8(tr)
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(a8)+10)))
	tt = ts | 8
	*(*uint16)(unsafe.Add(a, uint32(a8)+10)) = uint16(tt)
	goto bl
fQ:
	kp = 0
	m.StepsLeft = b - 1
	s4 = Fn21947(m, P, aj, kp, kp)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	aN = s4
	goto fR
fS:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = bf
	*(*int64)(unsafe.Add(a, uint32(s))) = bf
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = bf
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bf
	s8 = 65535
	*(*uint16)(unsafe.Add(a, uint32(s)+34)) = uint16(s8)
	s9 = 47
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(s9)
	if aN != 0 {
		goto fT
	}
	eP = 1
fU:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = eP
	tc = *(*int32)(unsafe.Add(a, uint32(t)))
	kq = *(*int32)(unsafe.Add(a, uint32(tc)+140))
	if kq < eP {
		goto fV
	}
aM:
	te = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if te&1 == 0 {
		goto T
	}
	tf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = tf | 1
	tg = *(*int32)(unsafe.Add(a, uint32(k)+36))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = tg
	goto T
fT:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aN
	ta = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ta & 4194824
	tb = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	eP = tb + 1
	goto fU
fV:
	*(*int32)(unsafe.Add(a, uint32(C))) = kq
	m.StepsLeft = b - 1
	Fn21414(m, t, 8976897, C)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	goto aM
	goto aM
}
