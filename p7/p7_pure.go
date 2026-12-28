package p7

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p1"
	"unsafe"
)

func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	z = Fn3112(m, hs)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(z)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	p = Fn4873(m, (hw-int32(uint32(hx^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	a7 = p + 8
	m.StepsLeft = b - 1
	Fn4257(m, a7, z)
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
	Fn4546(m, hO)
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
	he = 11296596
	hf = *(*int32)(unsafe.Add(a, _consts[2]))
	hg = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[2])) = hg
	hh = 11296600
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
	Fn4546(m, s8)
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
	g5 = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g5
	m.StepsLeft = b - 1
	g6 = Fn4450(m, g5, 0, c+56)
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
	Fn4371(m, gZ, gY, gZ)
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
	Fn4546(m, sW)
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
	Fn4546(m, s0)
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
	Fn4546(m, sJ)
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
	Fn4546(m, sN)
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
	Fn4546(m, sR)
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
	Fn4367(m, 64, 8473686, 0)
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
	p8 = Fn587(m, c+40, p7, l2, c+76, l4)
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
	aT = Fn405(m, p6, qf, l2, qn)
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
	Fn4551(m, l0)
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
	Fn4546(m, qy)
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
	fs = Fn589(m, pj, l2)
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
	pl = Fn707(m, l0, fs)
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
	Fn4547(m, bM)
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
	r = Fn589(m, nx, l2)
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
	y = Fn4403(m, r+44, aG)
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
	Fn3158(m, r, aG)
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
	Fn191(m, l0, nj, l2, l2, 0)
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
	mf = Fn587(m, c+56, me, l2, c+76, l4)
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
	Fn4371(m, ed, 8453475, ed)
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
	le = Fn4406(m)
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
	lK = Fn587(m, c+40, lJ, l2, c+76, l4)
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
	lY = Fn725(m, d6, c+56, c+40)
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
	Fn4546(m, l7)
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
	Fn4546(m, mb)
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
	k6 = Fn587(m, dL, k5, l2, c+76, l4)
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
	bk = Fn4576(m, l0, c+56, dL)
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
	Fn4546(m, lb)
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
	kY = Fn587(m, dI, kX, l2, c+76, l4)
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
	bj = Fn4571(m, l0, c+56, dI)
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
	Fn4546(m, k3)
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
	kN = Fn587(m, c+56, kM, l2, c+76, l4)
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
	kR = Fn587(m, l0, kQ, l2, c+76, l4)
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
	Fn4546(m, kV)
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
	kv = Fn587(m, dx, ku, l2, c+76, l4)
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
	kx = Fn4584(m, dx)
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
	kG = Fn587(m, l0, kF, l2, c+76, l4)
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
	Fn4546(m, kK)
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
	j9 = Fn587(m, dp, j8, l2, c+76, l4)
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
	kb = Fn4584(m, dp)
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
	ke = Fn587(m, c+40, kd, l2, c+76, l4)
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
	kk = Fn4584(m, c+40)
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
	Fn4546(m, ko)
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
	Fn4546(m, ks)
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
	jn = Fn587(m, c+56, jm, l2, c+76, l4)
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
	jq = Fn4559(m, c+56, 0)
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
	i1 = Fn587(m, c4, i0, l2, c5, l4)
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
	i3 = Fn4584(m, c4)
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
	Fn4546(m, jk)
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
	ao = Fn406(m, iK, l2, iL)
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
	iB = Fn587(m, cR, iA, l2, c+76, l4)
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
	Fn4546(m, iG)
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
	ic = Fn587(m, c+56, ib, l2, cH, l4)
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
	ig = Fn587(m, c+40, ie, l2, cH, l4)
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
	ip = Fn4614(m, l0, cK, cL)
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
	Fn4546(m, it)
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
	Fn4546(m, ix)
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
	hR = Fn587(m, c+56, hQ, l2, cy, l4)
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
	hU = Fn587(m, c+40, hT, l2, cy, l4)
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
	Fn4546(m, h4)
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
	Fn4546(m, h8)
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
	ht = Fn587(m, cf, cd, l2, c+76, l4)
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
	Fn4546(m, hY)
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
	Fn4546(m, ik)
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
	in = Fn4613(m, l0, cK, cL)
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
	Fn4551(m, l0)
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
	Fn4371(m, c1, 8476693, c1)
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
	Fn4371(m, c3, 8404610, c3)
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
	i6 = Fn587(m, c+40, i5, l2, c5, l4)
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
	jc = Fn4584(m, c+40)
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
	Fn4546(m, jg)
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
	Fn4546(m, ja)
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
	j6 = Fn4584(m, c+56)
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
	jP = Fn4263(m, jO)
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
	dl = Fn4406(m)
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
	dm = Fn4439(m, dl, j2, c+56)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10215564
	goto f
b8:
	m.StepsLeft = b - 1
	df = Fn4570(m, c+56)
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
	tl = Fn4569(m, c+56)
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
	jC = Fn4285(m, aa)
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
	Fn4562(m, 7)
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
	I = Fn4341(m, c+56, bg)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l0))) = 10215564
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
	if jH != 10206340 {
		bh = bg
		goto ae
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	bh = int32(uint32(jI&32) >> 5)
ae:
	m.StepsLeft = b - 1
	jJ = Fn4494(m, I, bh)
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
	Fn4465(m, I)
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
	Fn4562(m, 8)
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
	bi = Fn4493(m, jS)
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
	jV = Fn4433(m, bi)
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
	Fn4546(m, ki)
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
	kz = Fn587(m, l0, dy, l2, c+76, l4)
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
	Fn4546(m, kD)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10215564
	goto d
bQ:
	li = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	lj = Fn587(m, c+56, li, l2, c+76, l4)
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
	Fn4546(m, ln)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d = dO
	goto b
de:
	gY = 8453424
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
	lx = Fn4451(m, dT, x)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		goto ag
	}
	gY = 8510261
	goto N
dh:
	az = dR
	dS = x + 16
	goto di
dj:
	m.StepsLeft = b - 1
	lv = Fn4437(m, dT, az, x)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto ag
bR:
	m.StepsLeft = b - 1
	lD = Fn587(m, c+56, dX, l2, c+76, l4)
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
	Fn4546(m, lH)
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
	Fn4546(m, lO)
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
	Fn4546(m, lS)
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
	lV = Fn4451(m, d6, c+40)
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
	Fn4371(m, d7, 8510261, d7)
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
	ml = Fn587(m, c+40, mk, l2, c+76, l4)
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
	ms = Fn4566(m, c+40)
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
	Fn4546(m, mw)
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
	Fn4546(m, mA)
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
	Fn4546(m, mp)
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
	aA = Fn777(m, l2, eq, mX, 0, l0)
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
	Fn4546(m, nc)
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
	Fn4546(m, ng)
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
	Fn654(m, c+56, c+40)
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
	Fn4546(m, mG)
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
	Fn4546(m, mK)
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
	Fn4371(m, er, 8500961, er)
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
	Fn4546(m, mR)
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
	Fn4546(m, mV)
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
	Fn4546(m, m2)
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
	Fn4546(m, m6)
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
	Fn178(m, l0, g, n1, A, e0)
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
	eG = Fn3181(m, aD)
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
	Fn4371(m, 0, 8573010, c+16)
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
	eL = Fn3182(m, aE+1, eH+eI+(aE^-1))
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
	Fn4327(m, y, aG, l2)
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
	Fn4371(m, eU, 8421529, eU)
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
	Fn4371(m, eV, 8421529, eV)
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
	Fn3159(m, l)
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
	Fn4328(m, l)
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
	Fn4365(m, 8192, 8407402, c+32)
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
	Fn549(m, l0, l2, C+16, g, oQ, C+48, J, j, oR, w+4, fn, c+56, oS, oT&2|V, fn)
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
	Fn4465(m, j)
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
	Fn4465(m, J)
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
	n7 = Fn3126(m, bv)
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
	ok = Fn587(m, aM, by, l2, l3, l4)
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
	Fn3127(m, g, fe)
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
	Fn4547(m, bz+aO)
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
	e8 = Fn3190(m, c+40, e7, c+76, c+56)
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
	oi = Fn4436(m, aN, aL, c+56)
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
	of = Fn4406(m)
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
	Fn4465(m, j)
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
	Fn4465(m, ot)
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
	ow = 11295640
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
		oH = 11296748
		oI = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = oI
		*(*int32)(unsafe.Add(a, _consts[14])) = B
		oJ = 11296752
		oK = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = oK + 1
		goto z
	}
at:
	m.StepsLeft = b - 1
	Fn4827(m, B)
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
	oB = 11296756
	oC = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = oC
	*(*int32)(unsafe.Add(a, _consts[16])) = B
	oD = 11296760
	oE = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = oE + 1
	goto z
dP:
	oP = *(*int32)(unsafe.Add(a, uint32(C)+44))
	J = oP
	goto dQ
dR:
	o2 = 11295640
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
		pd = 11296748
		pe = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = pe
		*(*int32)(unsafe.Add(a, _consts[14])) = D
		pf = 11296752
		pg = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = pg + 1
		goto y
	}
au:
	m.StepsLeft = b - 1
	Fn4827(m, D)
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
	o7 = 11296756
	o8 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o8
	*(*int32)(unsafe.Add(a, _consts[16])) = D
	o9 = 11296760
	pa = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = pa + 1
	goto y
dS:
	fr = -1
	goto dT
A:
	m.StepsLeft = b - 1
	Fn4547(m, l0)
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
	Fn4547(m, l0)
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
	ae = Fn4409(m, ft)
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
	Fn4465(m, ae)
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
	pv = Fn587(m, bG, fu, l2, c+76, l4)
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
	Fn4465(m, ae)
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
	pC = Fn4451(m, ae, c+56)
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
	px = Fn4436(m, ae, aQ, bG)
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
	Fn4371(m, 0, 8404758, c)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4547(m, bG)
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
	Fn3107(m, fw, fx, pH, aR, aR, aR, ae, aR)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	goto eh
bx:
	m.StepsLeft = b - 1
	pK = Fn4873(m, af)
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
	pO = Fn587(m, bI, pN, l2, c+76, l4)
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
	Fn4547(m, bJ)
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
	Fn4827(m, K)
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
	Fn3107(m, fA, fB, pV, bL, pW, K, bL, bL)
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
	Fn4827(m, K)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto B
bn:
	m.StepsLeft = b - 1
	Fn3136(m, fD)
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
	Fn4546(m, qd)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	d = L
	goto b
bo:
	qg = 11296596
	qh = *(*int32)(unsafe.Add(a, _consts[2]))
	qi = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[2])) = qi
	qj = 11296600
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
	Fn4546(m, qr)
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
	qC = Fn587(m, c+56, qB, l2, c+76, l4)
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
	qM = Fn587(m, c+40, qL, l2, c+76, l4)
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
	Fn4546(m, sz)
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
	Fn4546(m, sD)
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
	Fn4546(m, qI)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
az:
	fU = 0
	m.StepsLeft = b - 1
	Fn4371(m, fU, 8453114, fU)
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
	Fn4546(m, qQ)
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
	rY = Fn3167(m, k, P, F+-16, 0)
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
	Fn3163(m, u, 0)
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
	Fn4270(m, N)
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
	ga = rr<<2 + 11293552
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
	rn = Fn4559(m, u, 0)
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
	Fn4365(m, 2, 8507241, 0)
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
	Fn4827(m, e)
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
	Fn3164(m, 0)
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
	Fn4827(m, e)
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
	qX = Fn4553(m, bQ+16, qW, F+-16, f1, 1, f1, F+-4)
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
	Fn4365(m, 2, 8575782, F+-32)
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
	Fn4827(m, e)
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
	Fn3163(m, u, 0)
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
	Fn4365(m, 2, 8516489, F+-48)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	ga = 11293488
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
	Fn4869(m, ah)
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
	Fn3165(m, 0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	aZ = 11295328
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
		gm = 8463158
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
	rM = Fn656(m, bU)
	a = m.M
	b = m.StepsLeft
	a0 = rM
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	m.StepsLeft = b - 1
	Fn4365(m, 2, 8430584, h)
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
	gm = 8477279
	goto aE
fl:
	a0 = 8481381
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
	sp = Fn4455(m, k, Q)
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
	sb = Fn4442(m, k, n)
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
	rW = Fn3166(m, k, P, F+-16, 0)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	gt = rW
	goto eI
eL:
	gu = 11295328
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
	r7 = Fn6380(m, a4+16, n+16, gy)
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
	gB = 11295328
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
	Fn3157(m, n)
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
	r2 = Fn4386(m, n)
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
	r9 = Fn3156(m, k, n)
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
	ss = Fn3154(m, k, sr)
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
	i = 11295328
	goto g
fJ:
	sk = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	Fn3155(m, sk)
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
func Fn866(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, iE, c, D, iF, iG, iH, iI, cf, iJ, iK, iL, iM, cg, iN, dW int32
	var dX, iO, dY, aA, iP, dZ, O, E, iQ, iR, iS, iT, iU, iV, iW, ch int32
	var iX, iY, iZ, i0, d0, i1, a7, i2, a8, i3, d1, a9, i4, ci, ac, d2 int32
	var d3, d4, d5, cj, d6, d7, d8, ck, d9, ea, i5, aB, cl, aC, i6, aD int32
	var i7, i8, eb, i9, ec, ed, ee, ja, y, jb, ef, jc, jd, eg, je, jf int32
	var eh, ei, ej, jg, cm, jh, ek, ji, jj, el, jk, F, jl, ba, jm, bb int32
	var jn, bc, jo, cn, ad, em, en, eo, ep, co, eq, er, es, cp, et, eu int32
	var jp, aE, ev, jq, ew, jr, cq, cr, cs, js, ct, bd, jt, ju, e, jv int32
	var ex, cu, jw, jx, cv, jy, jz, ey, jA, jB, jC, jD, jE, jF, jG, jH int32
	var cw, jI, jJ, ez, jK, jL, jM, jN, jO, eA, eB, jP, jQ, jR, jS, eC int32
	var cx, eD, cy, cz, be, cA, s, G, ae, h, l, z, H, cB, I, A int32
	var jT, jU, jV, cC, jW, jX, eE, cD, jY, cE, eF, eG, cF, cG, cH, bf int32
	var eH, cI, cJ, af, f, jZ, j0, j1, j2, j3, j4, bg, j5, bh, j6, eI int32
	var bi, j7, cK, ag, eJ, eK, eL, eM, cL, eN, eO, eP, cM, eQ, eR, j8 int32
	var aF, eS, j9, ka, kb, kc, kd, eT, eU, eV, eW, ke, bj, eX, cN, kf int32
	var kg, kh, ki, bk, eY, eZ, cO, aG, aH, cP, kj, kk, e0, e1, e2, bl int32
	var bm, kl, km, kn, e3, cQ, e4, cR, aI, aJ, cS, ko, kp, e5, e6, e7 int32
	var bn, bo, kq, kr, ks, kt, e8, cT, ku, bp, kv, kw, kx, ky, cU, kz int32
	var kA, n, kB, e9, fa, kC, bq, kD, br, kE, fb, bs, kF, cV, ah, fc int32
	var fd, fe, ff, cW, fg, fh, fi, cX, fj, fk, kG, aK, ai, fl, kH, fm int32
	var kI, kJ, kK, cY, fn, fo, kL, bt, kM, bu, kN, fp, bv, kO, cZ, aj int32
	var fq, fr, fs, ft, c0, fu, fv, fw, c1, fx, fy, kP, aL, ak, kQ, fz int32
	var kR, kS, kT, fA, c2, fB, fC, fD, c3, kU, kV, kW, kX, kY, fE, kZ int32
	var bw, k0, k1, k2, k3, bx, c4, c5, fF, fG, fH, fI, o, fJ, k4, al int32
	var k5, k6, k7, c6, k8, fK, fL, fM, fN, fO, k9, fP, la, P, lb, lc int32
	var fQ, c7, fR, c8, aM, aN, c9, ld, le, fS, fT, fU, by, bz, lf, lg int32
	var lh, li, lj, lk, p, ll, fV, fW, lm, bA, ln, bB, lo, fX, bC, lp int32
	var da, am, fY, fZ, f0, f1, db, f2, f3, f4, dc, f5, f6, lq, aO, f7 int32
	var lr, ls, lt, lu, f8, dd, f9, de, aP, aQ, df, lv, lw, ga, gb, gc int32
	var bD, bE, lx, ly, lz, gd, lA, lB, lC, u, lD, ge, gf, lE, bF, lF int32
	var bG, lG, gg, bH, lH, dg, an, gh, gi, gj, gk, dh, gl, gm, gn, di int32
	var gp, gq, lI, aR, gr, lJ, lK, lL, lM, lN, B, lO, lP, dj, lQ, lR int32
	var lS, gs, lT, gt, gu, lU, i, bI, lV, lW, gv, gw, ao, Q, gx, aS int32
	var lX, gy, dk, lY, lZ, gz, l2, gA, l3, l4, l5, l6, gB, l7, gC, l8 int32
	var l9, ma, gD, mb, mc, dl, md, gE, me, mf, gF, aT, gG, mg, mh, mi int32
	var d, bJ, gH, mj, bK, R, gI, gJ, gK, gL, gM, bL, gN, gO, dm, gP int32
	var gQ, mk, ml, mm, gR, mn, mo, mp, mq, mr, ms, gS, gT, mt, mu, mv int32
	var mw, gU, mx, gV, my, mz, gW, mA, mB, gX, mC, aU, dn, do, ap, aq int32
	var gY, gZ, g0, mD, mE, mF, mG, dp, mH, S, dq, g1, mI, aV, mJ, g2 int32
	var g3, bM, bN, mK, mL, mM, mN, bO, g4, g5, g6, mO, mP, g7, mQ, T int32
	var dr, g8, mR, mS, ds, aW, mT, mU, mV, aX, mW, mX, g9, mY, mZ, ha int32
	var m0, m1, m2, m3, m4, dt, hb, hc, m5, t, m6, bP, m7, bQ, m8, hd int32
	var bR, m9, du, ar, he, hf, hg, hh, dv, hi, hj, hk, dw, hl, hm, na int32
	var aY, hn, nb, nc, bS, nd, bT, ne, ho, bU, nf, dx, as, hp, hq, hr int32
	var hs, dy, ht, hu, hv, dz, hw, hx, ng, aZ, dA, nh, hy, hz, ni, nj int32
	var nk, nl, C, q, bV, nm, bW, nn, bX, no, hA, bY, np, dB, at, hB int32
	var hC, hD, hE, dC, hF, hG, hH, dD, hI, hJ, nq, a0, dE, hK, hL, nr int32
	var ns, nt, bZ, b0, nu, g, j, nv, nw, b1, nx, b2, ny, hM, b3, nz int32
	var dF, au, hN, hO, hP, hQ, dG, hR, hS, hT, dH, hU, hV, nA, a1, hW int32
	var dI, nB, nC, nD, nE, nF, nG, nH, nI, k, nJ, hX, nK, nL, hY, nM int32
	var nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, hZ int32
	var n2, b4, n3, n4, n5, n6, b5, h0, h1, n7, b6, n8, dJ, n9, oa, ob int32
	var oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, a2, op, oq int32
	var or, dK, os, ot, h2, h3, ou, ov, ow, b7, ox, oy, oz, oA, oB, oC int32
	var oD, oE, oF, oG, b8, oH, dL, oI, dM, oJ, dN, oK, dO, av, h4, h5 int32
	var h6, h7, dP, h8, h9, ia, dQ, ib, ic, oL, a3, aw, a4, oM, id, oN int32
	var oO, oP, oQ, oR, oS, J, oT, b9, ie, ig, ih, oU, oV, oW, oX, oY int32
	var oZ, ca, dR, o0, o1, o2, o3, o4, o5, o6, dS, ii, o7, o8, o9, ij int32
	var pa, pb, pc, ik, il, pd, pe, pf, pg, im, ph, pi, pj, in, dT, io int32
	var dU, a5, a6, dV, pk, pl, ip, iq, ir, cb, cc, pm, pn, po, pp, pq int32
	var pr, ps, pt, pu, pv, pw, U, K, V, W, L, N, X, Y, Z, aa int32
	var px, py, pz, pA, cd, pB, pC, is, pD, v, it, iu, iv, ax, ay, az int32
	var pE, pF, iw, pG, pH, pI, pJ, pK, pL, pM, ix, pN, iy, pO, iz, pP int32
	var pQ, iA int32
	var w, iB, pR, pS, pT, pU, pV, pW, pX, x, pY, iC, ce, pZ, p0, p1 int64
	var p2, p3, p4, p5, iD, ab, p6, p7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iY, jc, ji, jy, l8, me, mh, mA, mM, mR, m0, nF, nH, nM, nO, nS
	_, _, _, _, _, _, _, _, _, _, _, _, _ = nU, n9, ob, oj, ol, ox, oz, oD, oF, o4, ph, py, pG
	r = 0
	iE = m.G0
	c = iE - 10832
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = r
	D = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = r
	iF = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if iF == 1 {
		goto aG
	}
	m.StepsLeft = b - 1
	iH = Fn318(m, 8427767, 16)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	cf = iH
aH:
	iJ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if iJ == 1 {
		goto aI
	}
	m.StepsLeft = b - 1
	iL = Fn318(m, 8414463, 24)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	cg = iL
aJ:
	iN = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if iN != 0 {
		goto aK
	}
	dW = 11298928
aL:
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	iO = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if iO != 0 {
		goto aM
	}
	dY = 11299204
aN:
	aA = *(*int32)(unsafe.Add(a, uint32(dY)))
	iP = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if iP != 0 {
		goto aO
	}
	dZ = 300
aP:
	O = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[25])))
	m.StepsLeft = b - 1
	E = Fn532(m)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	iS = m.T0[iR].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, _consts[27]))
	iV = *(*int32)(unsafe.Add(a, _consts[28]))
	iW = *(*int32)(unsafe.Add(a, _consts[29]))
	if O <= 0 {
		goto V
	}
	ch = *(*int32)(unsafe.Add(a, _consts[30]))
	if ch <= O {
		goto V
	}
	if D&1 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ch
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8424362, c+16)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
d:
	m.G0 = c + 10832
	m.StepsLeft = b
	return
aG:
	iG = *(*int32)(unsafe.Add(a, _consts[31]))
	cf = iG
	goto aH
a:
	m.StepsLeft = b
	return
aI:
	iK = *(*int32)(unsafe.Add(a, _consts[32]))
	cg = iK
	goto aJ
aK:
	dW = 11203704
	goto aL
aM:
	dY = 11203680
	goto aN
aO:
	dZ = 408
	goto aP
V:
	m.StepsLeft = b - 1
	d0 = Fn6401(m, l0, 8391654)
	a = m.M
	b = m.StepsLeft
	if d0 != 0 {
		goto aR
	}
	if l0&3 == 0 {
		ac = l0
		goto h
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if i1 == 0 {
		goto aS
	}
	a7 = l0 + 1
	if a7&3 == 0 {
		ac = a7
		goto h
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if i2 == 0 {
		aB = a7
		goto i
	}
	a8 = l0 + 2
	if a8&3 == 0 {
		ac = a8
		goto h
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if i3 == 0 {
		aB = a8
		goto i
	}
	d1 = 3
	a9 = l0 + d1
	if a9&d1 == 0 {
		ac = a9
		goto h
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if i4 == 0 {
		aB = a9
		goto i
	}
	ci = l0 + 4
	if ci&3 != 0 {
		aB = ci
		goto i
	}
	ac = ci
h:
	d2 = ac - 5
	d3 = ac - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 4
	d5 = d2 + d4
	cj = d3 + d4
	d6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	d7 = -2139062144
	if (16843008-d6|d6)&d7 == d7 {
		d2 = d5
		d3 = cj
		goto aT
	}
	d8 = d5
	ck = cj
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = 1
	ea = d8 + d9
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if i5 != 0 {
		d8 = ea
		ck = ck + d9
		goto aU
	}
	aB = ea
i:
	cl = aB - l0
aV:
	m.StepsLeft = b - 1
	aC = Fn4882(m, l0, cl)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	aD = aC
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aD) < uint32(aC+cl) {
		goto aX
	}
	m.StepsLeft = b - 1
	eb = Fn6401(m, aC, 8391654)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4827(m, aC)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if eb == 0 {
		goto aY
	}
	ec = l0 + (eb - aC)
aZ:
	ed = 61
	m.StepsLeft = b - 1
	ee = Fn6385(m, ec, ed)
	a = m.M
	b = m.StepsLeft
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if ja == ed {
		goto a0
	}
	y = 0
a1:
	if y != 0 {
		goto a2
	}
aY:
	if D&1 != 0 {
		goto a3
	}
	eg = 0
	m.StepsLeft = b - 1
	Fn6150(m, eg, 2, 8520296, eg)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	goto d
aQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	iX = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	iY = Fn519(m, iX, 0, 8424362, c)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto d
a2:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if jf == 34 {
		goto a4
	}
	F = y + 1
	if F&3 == 0 {
		ad = F
		goto j
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if jl == 0 {
		goto a5
	}
	ba = y + 2
	if ba&3 == 0 {
		ad = ba
		goto j
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if jm == 0 {
		aE = ba
		goto k
	}
	iA = 3
	bb = y + iA
	if bb&iA == 0 {
		ad = bb
		goto j
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if jn == 0 {
		aE = bb
		goto k
	}
	bc = y + 4
	if bc&3 == 0 {
		ad = bc
		goto j
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if jo == 0 {
		aE = bc
		goto k
	}
	cn = y + 5
	if cn&3 != 0 {
		aE = cn
		goto k
	}
	ad = cn
j:
	em = ad - 5
	en = ad - 4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = 4
	ep = em + eo
	co = en + eo
	eq = *(*int32)(unsafe.Add(a, uint32(co)))
	er = -2139062144
	if (16843008-eq|eq)&er == er {
		em = ep
		en = co
		goto a6
	}
	es = ep
	cp = co
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = 1
	eu = es + et
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if jp != 0 {
		es = eu
		cp = cp + et
		goto a7
	}
	aE = eu
k:
	ev = aE - F
a8:
	m.StepsLeft = b - 1
	jq = Fn6388(m, F, 8558358)
	a = m.M
	b = m.StepsLeft
	ew = jq + F
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if jr != 0 {
		goto a9
	}
	cq = 0
ba:
	if cq == 0 {
		ct = F
		bd = ev
		goto bb
	}
	cr = F
	cs = cq
bc:
	js = 0
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(js)
	ct = cr
	bd = cs - cr
bb:
	if 5117 <= uint32(bd) {
		goto bd
	}
	m.StepsLeft = b - 1
	e = Fn4880(m, 1, 40)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	ex = 5114
	if uint32(bd) <= uint32(ex) {
		goto be
	}
	cu = bd
bf:
	m.StepsLeft = b - 1
	jw = Fn4880(m, 1, cu+7)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cu + 6
	*(*int32)(unsafe.Add(a, uint32(e))) = jw
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = ct
	cv = e + 16
	m.StepsLeft = b - 1
	jy = Fn4346(m, cv, 8429286, c+480)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = ct
	ey = e + 20
	m.StepsLeft = b - 1
	jA = Fn4346(m, ey, 8429285, c+464)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = jA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	jC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = jC
	jD = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	jE = m.T0[jD].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	if jE != 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
bh:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cw
	m.StepsLeft = b - 1
	Fn4405(m, 11298972, 8, cw, cw)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, _consts[34]))
	if jJ == 0 {
		goto bi
	}
bj:
	jM = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if jM != 7 {
		goto bk
	}
bl:
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = uint8(eA)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = 288
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = eA
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = 0
	eB = *(*int32)(unsafe.Add(a, _consts[41]))
	if eB != 0 {
		goto bm
	}
bn:
	eC = 0
	cx = base.B2i32(iS != eC) & base.B2i32(E != eC)
	if cx != 0 {
		goto bo
	}
	eD = 289
bp:
	if cx != 0 {
		goto bq
	}
	cy = 290
br:
	if cx != 0 {
		goto bs
	}
	cz = 291
bt:
	if cg < 0 {
		goto bu
	}
	be = cg
bv:
	cA = 0
	s = cA
	G = cA
	ae = r
	h = r
	l = r
	z = cA
	H = cf
	cB = be
	I = r
	A = r
	w = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jT == 0 {
		goto bw
	}
bx:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = cC
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = cC
	m.StepsLeft = b - 1
	Fn72(m, c+5680)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, _consts[42]))
	if jX != 0 {
		v = h
		goto b
	}
	iB = 0
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = iB
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = iB
	eE = *(*int32)(unsafe.Add(a, uint32(cv)))
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cD = Fn873(m, e)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if cD == 0 {
		v = h
		goto b
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if base.B2i32(cE == 0)|base.B2i32(cE != eF) != 0 {
		cI = cE
		cJ = eF
		goto X
	}
	eG = 1
	cF = cD + eG
	cG = eE + eG
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if bf == 0 {
		cI = bf
		cJ = cH
		goto X
	}
	eH = 1
	if bf == cH {
		cF = cF + eH
		cG = cG + eH
		goto bz
	}
	cI = bf
	cJ = cH
X:
	if cI-cJ != 0 {
		goto by
	}
	af = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	f = Fn873(m, e)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if f == 0 {
		goto Z
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j0 == 0 {
		goto Z
	}
	j1 = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	j2 = m.T0[j1].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if j2 != 0 {
		goto bA
	}
bB:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	eT = kd - 9
	if int32(1)<<(uint(eT)%32)&8388639 != 0 {
		goto bC
	}
	eU = 0
bD:
	if eU != 0 {
		goto aa
	}
	eV = 58
	m.StepsLeft = b - 1
	eW = Fn6385(m, f, eV)
	a = m.M
	b = m.StepsLeft
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if ke == eV {
		goto bE
	}
	bj = 0
bF:
	if bj == 0 {
		goto aa
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	cN = 0
	if base.B2i32(eX == cN)|base.B2i32(af == cN) == cN {
		goto bG
	}
bH:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(bk)
	eY = 8450691
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if eZ == bk {
		bl = eY
		bm = bk
		goto H
	}
	cO = f + 1
	aG = eY
	aH = eZ
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cP == 0 {
		goto bJ
	}
	if aH == cP {
		goto ab
	}
	m.StepsLeft = b - 1
	kj = Fn6299(m, aH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kk = Fn6299(m, cP)
	a = m.M
	b = m.StepsLeft
	if kj == kk {
		goto ab
	}
	bl = aG
	bm = aH
H:
	m.StepsLeft = b - 1
	kl = Fn6299(m, bm)
	a = m.M
	b = m.StepsLeft
	km = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	m.StepsLeft = b - 1
	kn = Fn6299(m, km)
	a = m.M
	b = m.StepsLeft
	if kl-kn != 0 {
		goto bK
	}
bL:
	kt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = kt
	pR = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = pT
	e8 = c + 432
	cT = 0
	if f == cT {
		cU = cT
		goto I
	}
	m.StepsLeft = b - 1
	ku = Fn75(m, e8, 0)
	a = m.M
	b = m.StepsLeft
	bp = ku
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == 0 {
		cU = cT
		goto I
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.StepsLeft = b - 1
	kw = Fn6382(m, kv, f)
	a = m.M
	b = m.StepsLeft
	if kw == 0 {
		goto bN
	}
	m.StepsLeft = b - 1
	ky = Fn76(m, e8, 0)
	a = m.M
	b = m.StepsLeft
	bp = ky
	goto bM
aR:
	ec = d0
	goto aZ
aS:
	cl = 0
	goto aV
aX:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(i8)
	aD = aD + 1
	goto aW
a0:
	y = ee
	goto a1
a3:
	jb = *(*int32)(unsafe.Add(a, _consts[33]))
	ef = 0
	m.StepsLeft = b - 1
	jc = Fn519(m, jb, ef, 8520296, ef)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	goto d
a4:
	eh = y + 2
	ei = 34
	m.StepsLeft = b - 1
	ej = Fn6385(m, eh, ei)
	a = m.M
	b = m.StepsLeft
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if jg == ei {
		goto bO
	}
	cm = 0
bP:
	if cm != 0 {
		cr = eh
		cs = cm
		goto bc
	}
	if D&1 != 0 {
		goto bQ
	}
	el = 0
	m.StepsLeft = b - 1
	Fn6150(m, el, 2, 8520346, el)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto d
bO:
	cm = ej
	goto bP
bQ:
	jh = *(*int32)(unsafe.Add(a, _consts[33]))
	ek = 0
	m.StepsLeft = b - 1
	ji = Fn519(m, jh, ek, 8520346, ek)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	goto d
a5:
	ev = 0
	goto a8
a9:
	cq = ew
	goto ba
bd:
	jt = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	m.T0[jt].(func(*base.Module, int32, int32, int32))(m, 2, 8520396, 0)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	goto d
be:
	cu = ex
	goto bf
bg:
	jG = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	m.T0[jG].(func(*base.Module, int32, int32))(m, e+32, e+36)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto bh
bi:
	m.StepsLeft = b - 1
	ez = Fn4853(m)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = ez
	m.StepsLeft = b - 1
	Fn4405(m, ez, 8, 287, 0)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	jN = Fn4406(m)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 775
	*(*int32)(unsafe.Add(a, _consts[49])) = jN
	goto bl
g:
	if O <= 0 {
		goto ac
	}
	p6 = *(*int64)(unsafe.Add(a, _consts[50]))
	if p6 <= base.I64_extend_i32_u(O) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	pE = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	m.T0[pE].(func(*base.Module, int32, int32, int32))(m, 2, 8424252, c+32)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
ac:
	iw = *(*int32)(unsafe.Add(a, _consts[41]))
	if iw != 0 {
		goto bR
	}
bS:
	if ax != 0 {
		goto bT
	}
bU:
	if az != 0 {
		goto bV
	}
bW:
	if ay != 0 {
		goto bX
	}
bY:
	m.StepsLeft = b - 1
	Fn4463(m, 11298972)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn72(m, c+5680)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ey)))
	if ix != 0 {
		goto bZ
	}
b0:
	iy = *(*int32)(unsafe.Add(a, uint32(cv)))
	if iy != 0 {
		goto b1
	}
b2:
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	if iz != 0 {
		goto b3
	}
ad:
	m.StepsLeft = b - 1
	Fn4827(m, e)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	goto d
bm:
	jP = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = jP
	m.StepsLeft = b - 1
	jQ = m.T0[eB].(func(*base.Module, int32, int32, int32) int32)(m, 0, c+5712, c+5676)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ == -1 {
		goto b4
	}
	jS = *(*int32)(unsafe.Add(a, _consts[42]))
	if jS != 0 {
		ax = 0
		ay = r
		az = r
		goto g
	}
	goto bn
b4:
	ax = 0
	ay = r
	az = r
	goto g
bo:
	eD = iU
	goto bp
bq:
	cy = iV
	goto br
bs:
	cz = iW
	goto bt
bu:
	be = cf + aA
	goto bv
ae:
	ax = it
	ay = iu
	az = iv
	goto g
b:
	it = s
	iu = v
	iv = l
	goto ae
b5:
	if cd != 0 {
		goto b6
	}
b7:
	is = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if is == 0 {
		v = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, is)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	v = h
	goto b
bw:
	m.StepsLeft = b - 1
	jU = Fn872(m, e)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU == 0 {
		ax = s
		ay = h
		az = l
		goto g
	}
	goto bx
af:
	pB = *(*int32)(unsafe.Add(a, _consts[42]))
	if pB == 0 {
		af = cd
		goto Y
	}
	goto b5
ag:
	cd = 0
	goto af
Z:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	c3 = 0
	if base.B2i32(fD == c3)|base.B2i32(af == c3) == c3 {
		goto b8
	}
b9:
	pU = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = pW
	kY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = kY
	fE = c + 400
	m.StepsLeft = b - 1
	kZ = Fn75(m, fE, 0)
	a = m.M
	b = m.StepsLeft
	bw = kZ
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw == 0 {
		bx = 0
		goto ah
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.StepsLeft = b - 1
	k1 = Fn6382(m, k0, 8450691)
	a = m.M
	b = m.StepsLeft
	if k1 == 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	k3 = Fn76(m, fE, 0)
	a = m.M
	b = m.StepsLeft
	bw = k3
	goto ca
bA:
	if f&3 == 0 {
		ag = f
		goto l
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j4 == 0 {
		goto cc
	}
	bg = f + 1
	if bg&3 == 0 {
		ag = bg
		goto l
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if j5 == 0 {
		aF = bg
		goto m
	}
	bh = f + 2
	if bh&3 == 0 {
		ag = bh
		goto l
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if j6 == 0 {
		aF = bh
		goto m
	}
	eI = 3
	bi = f + eI
	if bi&eI == 0 {
		ag = bi
		goto l
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if j7 == 0 {
		aF = bi
		goto m
	}
	cK = f + 4
	if cK&3 != 0 {
		aF = cK
		goto m
	}
	ag = cK
l:
	eJ = ag - 5
	eK = ag - 4
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = 4
	eM = eJ + eL
	cL = eK + eL
	eN = *(*int32)(unsafe.Add(a, uint32(cL)))
	eO = -2139062144
	if (16843008-eN|eN)&eO == eO {
		eJ = eM
		eK = cL
		goto cd
	}
	eP = eM
	cM = cL
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = 1
	eR = eP + eQ
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if j8 != 0 {
		eP = eR
		cM = cM + eQ
		goto ce
	}
	aF = eR
m:
	eS = aF - f
cf:
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ka = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	kb = Fn530(m, f, eS, j9, ka)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kb
	goto bB
cc:
	eS = 0
	goto cf
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = fC
	cd = fB
	goto af
aa:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if fo == 0 {
		goto Y
	}
	if f&3 == 0 {
		aj = f
		goto n
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if kL == 0 {
		goto cg
	}
	bt = f + 1
	if bt&3 == 0 {
		aj = bt
		goto n
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if kM == 0 {
		aL = bt
		goto o
	}
	bu = f + 2
	if bu&3 == 0 {
		aj = bu
		goto n
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if kN == 0 {
		aL = bu
		goto o
	}
	fp = 3
	bv = f + fp
	if bv&fp == 0 {
		aj = bv
		goto n
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if kO == 0 {
		aL = bv
		goto o
	}
	cZ = f + 4
	if cZ&3 != 0 {
		aL = cZ
		goto o
	}
	aj = cZ
n:
	fq = aj - 5
	fr = aj - 4
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = 4
	ft = fq + fs
	c0 = fr + fs
	fu = *(*int32)(unsafe.Add(a, uint32(c0)))
	fv = -2139062144
	if (16843008-fu|fu)&fv == fv {
		fq = ft
		fr = c0
		goto ch
	}
	fw = ft
	c1 = c0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 1
	fy = fw + fx
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if kP != 0 {
		fw = fy
		c1 = c1 + fx
		goto ci
	}
	aL = fy
o:
	ak = aL - f
cj:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if uint32(kQ-fz) <= uint32(ak) {
		goto ck
	}
	fA = fo
	c2 = fz
cl:
	if ak != 0 {
		goto cm
	}
cn:
	fB = af
	fC = ak + c2
	goto ai
bC:
	eU = base.B2i32(uint32(eT) <= 23)
	goto bD
bE:
	bj = eW
	goto bF
bG:
	kf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	kg = 0
	*(*uint8)(unsafe.Add(a, uint32(eX+kf))) = uint8(kg)
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = af
	kh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = kh
	m.StepsLeft = b - 1
	Fn70(m, c+5680, c+504)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = 0
	goto bH
co:
	bl = e1
	bm = bk
	goto H
bJ:
	bl = aG
	bm = aH
	goto H
ab:
	e0 = 1
	e1 = aG + e0
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if e2 != 0 {
		cO = cO + e0
		aG = e1
		aH = e2
		goto bI
	}
	goto co
bK:
	e3 = 8484282
	cQ = 0
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if e4 == cQ {
		bn = e3
		bo = cQ
		goto J
	}
	cR = f + 1
	aI = e3
	aJ = e4
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cS == 0 {
		goto cq
	}
	if aJ == cS {
		goto aj
	}
	m.StepsLeft = b - 1
	ko = Fn6299(m, aJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kp = Fn6299(m, cS)
	a = m.M
	b = m.StepsLeft
	if ko == kp {
		goto aj
	}
	bn = aI
	bo = aJ
J:
	m.StepsLeft = b - 1
	kq = Fn6299(m, bo)
	a = m.M
	b = m.StepsLeft
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	m.StepsLeft = b - 1
	ks = Fn6299(m, kr)
	a = m.M
	b = m.StepsLeft
	if kq-ks != 0 {
		goto ag
	}
	goto bL
cr:
	bn = e6
	bo = cQ
	goto J
cq:
	bn = aI
	bo = aJ
	goto J
aj:
	e5 = 1
	e6 = aI + e5
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if e7 != 0 {
		cR = cR + e5
		aI = e6
		aJ = e7
		goto cp
	}
	goto cr
cs:
	if cU != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	kz = Fn4881(m, f)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	n = bj + 1
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	e9 = kB - 9
	fa = 0
	if base.B2i32(23 < uint32(e9))|base.B2i32(int32(1)<<(uint(e9)%32)&8388639 == fa) == fa {
		goto cu
	}
	if n&3 == 0 {
		ah = n
		goto p
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if kC == 0 {
		goto cv
	}
	bq = n + 1
	if bq&3 == 0 {
		ah = bq
		goto p
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if kD == 0 {
		aK = bq
		goto q
	}
	br = n + 2
	if br&3 == 0 {
		ah = br
		goto p
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if kE == 0 {
		aK = br
		goto q
	}
	fb = 3
	bs = n + fb
	if bs&fb == 0 {
		ah = bs
		goto p
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if kF == 0 {
		aK = bs
		goto q
	}
	cV = n + 4
	if cV&3 != 0 {
		aK = cV
		goto q
	}
	ah = cV
p:
	fc = ah - 5
	fd = ah - 4
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = 4
	ff = fc + fe
	cW = fd + fe
	fg = *(*int32)(unsafe.Add(a, uint32(cW)))
	fh = -2139062144
	if (16843008-fg|fg)&fh == fh {
		fc = ff
		fd = cW
		goto cw
	}
	fi = ff
	cX = cW
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = 1
	fk = fi + fj
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if kG != 0 {
		fi = fk
		cX = cX + fj
		goto cx
	}
	aK = fk
q:
	ai = aK - n
cy:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	if fl != 0 {
		goto cz
	}
cA:
	m.StepsLeft = b - 1
	Fn4909(m, c+5712, ai)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	kK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	cY = kK
	fn = kJ
cB:
	if ai != 0 {
		goto cC
	}
cD:
	fB = kz
	fC = ai + cY
	goto ai
I:
	goto cs
bN:
	kx = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	cU = kx
	goto I
cu:
	n = n + 1
	goto ct
cv:
	ai = 0
	goto cy
cz:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	if uint32(ai) < uint32(kH-fm) {
		cY = fm
		fn = fl
		goto cB
	}
	goto cA
cC:
	base.MemoryCopy(m, cY+fn, n, ai)
	goto cD
cg:
	ak = 0
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn4909(m, c+5712, ak)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	fA = kT
	c2 = kS
	goto cl
cm:
	base.MemoryCopy(m, fA+c2, f, ak)
	goto cn
b8:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(fD+kU))) = uint8(kV)
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = af
	kW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = kW
	m.StepsLeft = b - 1
	Fn70(m, c+5680, c+504)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	goto b9
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = bx
	if bx == 0 {
		goto W
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = c4
	if c4 < cB {
		goto cF
	}
	if D&1 != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = be
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8565725, c - -64)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	v = h
	goto b
ah:
	goto cE
cb:
	k2 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	bx = k2
	goto ah
cF:
	c5 = bx
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	fG = fF - 9
	if int32(1)<<(uint(fG)%32)&8388639 != 0 {
		goto cI
	}
	fH = 0
cJ:
	if fH != 0 {
		goto cK
	}
	o = 0
	fJ = fF
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fJ&255 == 0 {
		i = o
		goto K
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	al = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, k4, c+540, 59)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = al
	if al == 0 {
		i = o
		goto K
	}
	k6 = *(*int32)(unsafe.Add(a, _consts[42]))
	if k6 != 0 {
		goto cM
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	c6 = k7
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	fK = k8 - 9
	fL = 0
	if base.B2i32(23 < uint32(fK))|base.B2i32(int32(1)<<(uint(fK)%32)&8388639 == fL) == fL {
		goto cO
	}
	fN = 61
	m.StepsLeft = b - 1
	fO = Fn6385(m, al, fN)
	a = m.M
	b = m.StepsLeft
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if k9 == fN {
		goto cP
	}
	fP = 0
cQ:
	if fP == 0 {
		dj = o
		goto ak
	}
	la = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	P = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, la, c+528, 61)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, _consts[42]))
	if lc != 0 {
		gs = o
		goto al
	}
	fQ = 8487597
	c7 = 0
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if fR == c7 {
		by = fQ
		bz = c7
		goto L
	}
	c8 = P + 1
	aM = fQ
	aN = fR
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if c9 == 0 {
		goto cS
	}
	if aN == c9 {
		goto am
	}
	m.StepsLeft = b - 1
	ld = Fn6299(m, aN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	le = Fn6299(m, c9)
	a = m.M
	b = m.StepsLeft
	if ld == le {
		goto am
	}
	by = aM
	bz = aN
L:
	m.StepsLeft = b - 1
	lf = Fn6299(m, bz)
	a = m.M
	b = m.StepsLeft
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	m.StepsLeft = b - 1
	lh = Fn6299(m, lg)
	a = m.M
	b = m.StepsLeft
	if lf-lh == 0 {
		goto cT
	}
	f8 = 8486612
	dd = 0
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if f9 == dd {
		bD = f8
		bE = dd
		goto M
	}
	de = P + 1
	aP = f8
	aQ = f9
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if df == 0 {
		goto cV
	}
	if aQ == df {
		goto an
	}
	m.StepsLeft = b - 1
	lv = Fn6299(m, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lw = Fn6299(m, df)
	a = m.M
	b = m.StepsLeft
	if lv == lw {
		goto an
	}
	bD = aP
	bE = aQ
M:
	m.StepsLeft = b - 1
	lx = Fn6299(m, bE)
	a = m.M
	b = m.StepsLeft
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	m.StepsLeft = b - 1
	lz = Fn6299(m, ly)
	a = m.M
	b = m.StepsLeft
	if lx-lz != 0 {
		B = o
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if gd != 0 {
		goto cW
	}
cX:
	lB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+528))
	m.StepsLeft = b - 1
	u = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, lB, lC)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = u
	ge = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gf = 0
	if base.B2i32(ge == gf)|base.B2i32(E == gf) != 0 {
		B = o
		goto e
	}
	if u&3 == 0 {
		an = u
		goto r
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if lE == 0 {
		goto cY
	}
	bF = u + 1
	if bF&3 == 0 {
		an = bF
		goto r
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if lF == 0 {
		aR = bF
		goto s
	}
	bG = u + 2
	if bG&3 == 0 {
		an = bG
		goto r
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if lG == 0 {
		aR = bG
		goto s
	}
	gg = 3
	bH = u + gg
	if bH&gg == 0 {
		an = bH
		goto r
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if lH == 0 {
		aR = bH
		goto s
	}
	dg = u + 4
	if dg&3 != 0 {
		aR = dg
		goto s
	}
	an = dg
r:
	gh = an - 5
	gi = an - 4
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = 4
	gk = gh + gj
	dh = gi + gj
	gl = *(*int32)(unsafe.Add(a, uint32(dh)))
	gm = -2139062144
	if (16843008-gl|gl)&gm == gm {
		gh = gk
		gi = dh
		goto cZ
	}
	gn = gk
	di = dh
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = 1
	gq = gn + gp
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if lI != 0 {
		gn = gq
		di = di + gp
		goto c0
	}
	aR = gq
s:
	gr = aR - u
c1:
	m.StepsLeft = b - 1
	lJ = Fn531(m, c+5712, c+504, u, gr, E, ge)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if lJ == -1 {
		B = o
		goto e
	}
	lL = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	Fn4827(m, lL)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = lN
	B = o
e:
	lO = *(*int32)(unsafe.Add(a, _consts[42]))
	if lO != 0 {
		gs = B
		goto al
	}
	if P == 0 {
		dj = B
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4827(m, P)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	dj = B
ak:
	m.StepsLeft = b - 1
	Fn4827(m, al)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(c)+540))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(lR))))
	o = dj
	fJ = lS
	goto cL
cI:
	fH = base.B2i32(uint32(fG) <= 23)
	goto cJ
cK:
	fI = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = fI
	c5 = fI
	goto cH
K:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+536))
	lV = *(*int32)(unsafe.Add(a, _consts[42]))
	if lV != 0 {
		goto c2
	}
	gv = 0
	if bI|base.B2i32(i == gv) == gv {
		goto c3
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if l6 != 1 {
		goto c4
	}
	if 0 < H {
		dl = ae
		goto N
	}
	gB = 1
	if H != 0 {
		dl = gB
		goto N
	}
	if D&1 != 0 {
		goto c5
	}
	gD = 0
	m.StepsLeft = b - 1
	Fn6150(m, gD, 2, 8511418, gD)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if i|mc == 0 {
		goto ao
	}
c6:
	gF = gB
	aT = -1
c7:
	if i == 0 {
		goto c8
	}
	d = i
	bJ = I
c9:
	if gF == 0 {
		goto da
	}
db:
	dm = 0
dc:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = gP
	if dm == gP {
		goto O
	}
	gQ = *(*int32)(unsafe.Add(a, _consts[41]))
	if gQ == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = d
	pX = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint32(pX)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = c + 536
	m.StepsLeft = b - 1
	mk = m.T0[gQ].(func(*base.Module, int32, int32, int32) int32)(m, 2, c+5712, c+5676)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	if mk == -1 {
		goto dd
	}
	mm = *(*int32)(unsafe.Add(a, _consts[42]))
	if mm == 0 {
		goto O
	}
	gR = 8
de:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	Fn4827(m, mo)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	U = gR
	K = s
	V = G
	W = 0
	L = h
	N = l
	X = z
	Y = aT
	Z = bJ
	aa = A
	ab = w
f:
	if U != 8 {
		s = K
		G = V
		ae = W
		h = L
		l = N
		z = X
		H = Y
		cB = cB - 1
		I = Z
		A = aa
		w = ab
		goto W
	}
	ax = K
	ay = L
	az = N
	goto g
ap:
	m.StepsLeft = b - 1
	Fn4827(m, gt)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	i = gu
	goto K
df:
	m.StepsLeft = b - 1
	Fn4827(m, al)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	gt = P
	gu = gs
	goto ap
cM:
	gt = al
	gu = o
	goto ap
cO:
	fM = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = fM
	c6 = fM
	goto cN
al:
	goto df
cP:
	fP = fO
	goto cQ
dg:
	by = fT
	bz = c7
	goto L
cS:
	by = aM
	bz = aN
	goto L
am:
	fS = 1
	fT = aM + fS
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if fU != 0 {
		c8 = c8 + fS
		aM = fT
		aN = fU
		goto cR
	}
	goto dg
cT:
	if o != 0 {
		goto dh
	}
di:
	lj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	lk = *(*int32)(unsafe.Add(a, uint32(c)+528))
	m.StepsLeft = b - 1
	p = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, lj, lk)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	fW = 0
	if base.B2i32(fV == fW)|base.B2i32(E == fW) != 0 {
		B = p
		goto e
	}
	if p&3 == 0 {
		am = p
		goto t
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if lm == 0 {
		goto dj
	}
	bA = p + 1
	if bA&3 == 0 {
		am = bA
		goto t
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if ln == 0 {
		aO = bA
		goto u
	}
	bB = p + 2
	if bB&3 == 0 {
		am = bB
		goto t
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if lo == 0 {
		aO = bB
		goto u
	}
	fX = 3
	bC = p + fX
	if bC&fX == 0 {
		am = bC
		goto t
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if lp == 0 {
		aO = bC
		goto u
	}
	da = p + 4
	if da&3 != 0 {
		aO = da
		goto u
	}
	am = da
t:
	fY = am - 5
	fZ = am - 4
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = 4
	f1 = fY + f0
	db = fZ + f0
	f2 = *(*int32)(unsafe.Add(a, uint32(db)))
	f3 = -2139062144
	if (16843008-f2|f2)&f3 == f3 {
		fY = f1
		fZ = db
		goto dk
	}
	f4 = f1
	dc = db
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = 1
	f6 = f4 + f5
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if lq != 0 {
		f4 = f6
		dc = dc + f5
		goto dl
	}
	aO = f6
u:
	f7 = aO - p
dm:
	m.StepsLeft = b - 1
	lr = Fn531(m, c+5712, c+504, p, f7, E, fV)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if lr == -1 {
		B = p
		goto e
	}
	m.StepsLeft = b - 1
	Fn4827(m, p)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	lu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	B = lu
	goto e
dh:
	m.StepsLeft = b - 1
	Fn4827(m, o)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	goto di
dj:
	f7 = 0
	goto dm
dn:
	bD = gb
	bE = dd
	goto M
cV:
	bD = aP
	bE = aQ
	goto M
an:
	ga = 1
	gb = aP + ga
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if gc != 0 {
		de = de + ga
		aP = gb
		aQ = gc
		goto cU
	}
	goto dn
cW:
	m.StepsLeft = b - 1
	Fn4827(m, gd)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	goto cX
cY:
	gr = 0
	goto c1
aq:
	ig = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ih = 0
	if base.B2i32(ig == ih)|base.B2i32(E == ih) != 0 {
		ca = b9
		goto ar
	}
	m.StepsLeft = b - 1
	oU = Fn531(m, c+5712, c+520, ie, b9, E, ig)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if oU == -1 {
		ca = b9
		goto ar
	}
	oW = *(*int32)(unsafe.Add(a, uint32(c)+504))
	m.StepsLeft = b - 1
	Fn4827(m, oW)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+520))
	ca = oZ
ar:
	dR = G + 1
	if G < aA {
		goto do
	}
dp:
	if G != aA {
		goto as
	}
	if D&1 == 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aA
	o3 = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	o4 = Fn519(m, o3, 0, 8565918, c+80)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
as:
	im = *(*int32)(unsafe.Add(a, _consts[41]))
	if im == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = ca
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = i
	p4 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint32(p4)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = c + 504
	m.StepsLeft = b - 1
	ph = m.T0[im].(func(*base.Module, int32, int32, int32) int32)(m, 1, c+5712, c+5676)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, _consts[42]))
	if pj == 0 {
		goto P
	}
at:
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	pv = *(*int32)(unsafe.Add(a, uint32(c)+504))
	m.StepsLeft = b - 1
	Fn4827(m, pv)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	U = 8
	K = s
	V = dR
	W = ae
	L = h
	N = l
	X = z
	Y = H
	Z = I
	aa = A
	ab = w
	goto f
au:
	if C != 0 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	m.StepsLeft = b - 1
	nH = Fn864(m, g, j, 8486740, c+368)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	k = l
ds:
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	hX = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, E, nJ)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if hX != 0 {
		goto dt
	}
	hY = nL
du:
	if C != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = d
	m.StepsLeft = b - 1
	nO = Fn864(m, g, j, 8522766, c+336)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
dw:
	m.StepsLeft = b - 1
	nQ = Fn876(m, g, hY)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if nQ == 0 {
		goto av
	}
	if C != 0 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = d
	m.StepsLeft = b - 1
	nU = Fn864(m, g, j, 8522721, c+304)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
dy:
	nW = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	nX = Fn876(m, g, nW)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if nX == 0 {
		goto av
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	Fn4827(m, nZ)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if T == 0 {
		goto dz
	}
dA:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = 8593637
dB:
	dJ = 0
dC:
	if C != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = d
	m.StepsLeft = b - 1
	ob = Fn864(m, g, j, 8522744, c+240)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
dE:
	od = *(*int32)(unsafe.Add(a, uint32(c)+540))
	m.StepsLeft = b - 1
	oe = Fn876(m, g, od)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if oe == 0 {
		J = k
		goto c
	}
	if dJ != 0 {
		goto dF
	}
dG:
	m.StepsLeft = b - 1
	oh = Fn877(m, d)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	if oh == 0 {
		J = k
		goto c
	}
	if C != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = d
	m.StepsLeft = b - 1
	ol = Fn864(m, g, j, 8522753, c+208)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
dI:
	m.StepsLeft = b - 1
	on = Fn877(m, g)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	if on == 0 {
		J = k
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if a2 != 0 {
		goto dJ
	}
	or = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = or
	dK = 6
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = dK
	m.StepsLeft = b - 1
	os = Fn878(m, g, c+5712, 1)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os == 0 {
		J = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = T
	if T != 0 {
		goto dK
	}
	if 2147483648 <= x {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 4
	*(*uint32)(unsafe.Add(a, uint32(c)+504)) = uint32(x)
	b7 = 0
ax:
	if C != 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = d
	m.StepsLeft = b - 1
	oz = Fn864(m, g, j, 8522679, c+160)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
dN:
	m.StepsLeft = b - 1
	oB = Fn878(m, g, c+488, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if oB == 0 {
		J = k
		goto c
	}
	if C != 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = d
	m.StepsLeft = b - 1
	oF = Fn864(m, g, j, 8522735, c+128)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
dP:
	if b7 != 0 {
		goto dQ
	}
dR:
	m.StepsLeft = b - 1
	oO = Fn878(m, g, c+504, b7)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	if oO == 0 {
		J = k
		goto c
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	U = 9
	K = g
	V = G
	W = 0
	L = q
	N = k
	X = j
	Y = dn
	Z = bJ
	aa = bV
	ab = w
	goto f
v:
	m.StepsLeft = b - 1
	Fn4827(m, bZ)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	v = b0
	goto b
c2:
	if bI != 0 {
		goto dS
	}
dT:
	if i == 0 {
		v = h
		goto b
	}
	bZ = i
	b0 = h
	goto v
dS:
	m.StepsLeft = b - 1
	Fn4827(m, bI)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto dT
c3:
	gw = 0
	ao = gw
	Q = gw
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = c + 5712
	m.StepsLeft = b - 1
	aS = Fn875(m, e, gx, 0)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	if aS == 0 {
		goto ay
	}
	gy = 1
	m.StepsLeft = b - 1
	dk = Fn4889(m, Q, gy, ao, aS+gy)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if dk == 0 {
		goto ay
	}
	if aS != 0 {
		goto dV
	}
dW:
	ao = ao + aS
	Q = dk
	goto dU
dX:
	if Q == 0 {
		goto dY
	}
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+Q))) = uint8(gA)
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = Q
	l3 = *(*int32)(unsafe.Add(a, _consts[42]))
	if l3 == gA {
		b9 = ao
		ie = Q
		goto aq
	}
	m.StepsLeft = b - 1
	Fn4827(m, Q)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
dZ:
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	U = 8
	K = s
	V = G
	W = ae
	L = h
	N = l
	X = z
	Y = H
	Z = I
	aa = A
	ab = w
	goto f
ay:
	goto dX
dV:
	base.MemoryCopy(m, dk+ao, gx, aS)
	goto dW
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = 0
	lZ = *(*int32)(unsafe.Add(a, _consts[42]))
	if lZ != 0 {
		goto dZ
	}
	m.StepsLeft = b - 1
	gz = Fn4881(m, 8593637)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = gz
	b9 = 0
	ie = gz
	goto aq
da:
	bK = d
	R = 0
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	switch gI - 91 {
	case 0:
		goto d1
	case 1:
		bL = R
		goto w
	case 2:
		goto d2
	default:
	}
	if gI != 0 {
		bL = R
		goto w
	}
	gN = 1
	gO = R
d3:
	dm = gN & base.B2i32(gO == 0)
	goto dc
ao:
	gH = 0
	m.StepsLeft = b - 1
	Fn6150(m, gH, 2, 8509938, gH)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	v = h
	goto b
az:
	md = *(*int32)(unsafe.Add(a, _consts[33]))
	gE = 0
	m.StepsLeft = b - 1
	me = Fn519(m, md, gE, 8509938, gE)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	v = h
	goto b
N:
	if bI|i != 0 {
		gF = dl
		aT = H
		goto c7
	}
	if D&1 == 0 {
		goto ao
	}
	goto az
c4:
	dl = 1
	goto N
c5:
	l7 = *(*int32)(unsafe.Add(a, _consts[33]))
	gC = 0
	m.StepsLeft = b - 1
	l8 = Fn519(m, l7, gC, 8511418, gC)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	ma = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if i|ma == 0 {
		goto az
	}
	goto c6
c8:
	m.StepsLeft = b - 1
	gG = Fn4852(m)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = I
	m.StepsLeft = b - 1
	mh = Fn864(m, gG, 33, 8397990, c+384)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	d = gG
	bJ = I + 1
	goto c9
w:
	bK = bK + 1
	R = bL
	goto d0
d1:
	bL = R + 1
	goto w
d2:
	gJ = 1
	gK = R - gJ
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bK+gJ))))
	gM = 0
	if base.B2i32(gL == 91)|base.B2i32(gL == gM) == gM {
		goto d4
	}
	if R <= 0 {
		goto db
	}
	bL = gK
	goto w
d4:
	gN = 0
	gO = gK
	goto d3
O:
	if dm == 0 {
		goto d5
	}
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = gS
	gT = -1
	mt = *(*int32)(unsafe.Add(a, uint32(c)+536))
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(mt))))
	if mu == gS {
		aU = gT
		dn = aT
		do = 4
		goto aA
	}
	m.StepsLeft = b - 1
	mv = Fn875(m, e, c+544, c+524)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = mv
	gU = aT - 1
	mx = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	gV = Fn6190(m, mx, 8445475, c+5708, 9)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	if gV != -1 {
		goto d6
	}
	if D&1 != 0 {
		goto d7
	}
	gX = 0
	m.StepsLeft = b - 1
	Fn6150(m, gX, 2, 8488290, gX)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
d8:
	aU = gT
	dn = gU
	do = 6
aA:
	ap = do
	aq = 0
	x = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != 0 {
		goto aB
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+532))
	if gY == 0 {
		goto aB
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[41]))
	if gZ != 0 {
		goto d9
	}
ea:
	if dX <= 0 {
		goto aC
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+532))
	if mG+base.I32_wrap_i64(x) <= dX {
		goto aC
	}
	bM = 1
	bN = aq
	ce = x
R:
	m.StepsLeft = b - 1
	mK = Fn875(m, e, c+544, c+524)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = mK
	ap = bM
	aq = bN
	x = ce
	goto Q
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = 0
	gR = 9
	goto de
d5:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	Fn4827(m, mr)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	U = 9
	K = s
	V = G
	W = 1
	L = h
	N = l
	X = z
	Y = aT
	Z = bJ
	aa = A
	ab = w
	goto f
d6:
	aU = gV
	dn = gU
	do = 0
	goto aA
d7:
	mz = *(*int32)(unsafe.Add(a, _consts[33]))
	gW = 0
	m.StepsLeft = b - 1
	mA = Fn519(m, mz, gW, 8488290, gW)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	goto d8
eb:
	if aU != -1 {
		goto ec
	}
ed:
	mN = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if ap|mN != 0 {
		goto ee
	}
	bO = 3
ef:
	g4 = *(*int32)(unsafe.Add(a, _consts[41]))
	if g4 == 0 {
		T = bO
		goto aD
	}
	pZ = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint32(pZ)
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if g5 != 0 {
		goto eg
	}
	g6 = 0
eh:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = g6
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = bO
	m.StepsLeft = b - 1
	mO = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, 4, c+5712, c+5676)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if mO == -1 {
		goto ei
	}
	g7 = bO
ej:
	mQ = *(*int32)(unsafe.Add(a, _consts[42]))
	if mQ == 0 {
		T = g7
		goto aD
	}
	T = 8
aD:
	if T != 0 {
		goto ek
	}
	mZ = *(*int32)(unsafe.Add(a, _consts[34]))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = ha
	m.StepsLeft = b - 1
	m0 = Fn4436(m, mZ, ha, c+5712)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
el:
	m2 = *(*int32)(unsafe.Add(a, _consts[42]))
	if m2 != 0 {
		goto em
	}
	dt = 0
	hb = 91
	m.StepsLeft = b - 1
	hc = Fn6385(m, d, hb)
	a = m.M
	b = m.StepsLeft
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	if m5 == hb {
		goto en
	}
	t = dt
eo:
	if t == 0 {
		C = dt
		q = h
		bV = A
		goto S
	}
	if d&3 == 0 {
		ar = d
		goto x
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if m6 == 0 {
		goto ep
	}
	bP = d + 1
	if bP&3 == 0 {
		ar = bP
		goto x
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if m7 == 0 {
		aY = bP
		goto y
	}
	bQ = d + 2
	if bQ&3 == 0 {
		ar = bQ
		goto x
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if m8 == 0 {
		aY = bQ
		goto y
	}
	hd = 3
	bR = d + hd
	if bR&hd == 0 {
		ar = bR
		goto x
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if m9 == 0 {
		aY = bR
		goto y
	}
	du = d + 4
	if du&3 != 0 {
		aY = du
		goto y
	}
	ar = du
x:
	he = ar - 5
	hf = ar - 4
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = 4
	hh = he + hg
	dv = hf + hg
	hi = *(*int32)(unsafe.Add(a, uint32(dv)))
	hj = -2139062144
	if (16843008-hi|hi)&hj == hj {
		he = hh
		hf = dv
		goto eq
	}
	hk = hh
	dw = dv
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = 1
	hm = hk + hl
	na = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if na != 0 {
		hk = hm
		dw = dw + hl
		goto er
	}
	aY = hm
y:
	hn = aY - d
es:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(hn+d-1))))
	if nb != 93 {
		C = dt
		q = h
		bV = A
		goto S
	}
	if t&3 == 0 {
		as = t
		goto z
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if nc == 0 {
		goto et
	}
	bS = t + 1
	if bS&3 == 0 {
		as = bS
		goto z
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if nd == 0 {
		aZ = bS
		goto A
	}
	bT = t + 2
	if bT&3 == 0 {
		as = bT
		goto z
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if ne == 0 {
		aZ = bT
		goto A
	}
	ho = 3
	bU = t + ho
	if bU&ho == 0 {
		as = bU
		goto z
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if nf == 0 {
		aZ = bU
		goto A
	}
	dx = t + 4
	if dx&3 != 0 {
		aZ = dx
		goto A
	}
	as = dx
z:
	hp = as - 5
	hq = as - 4
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = 4
	hs = hp + hr
	dy = hq + hr
	ht = *(*int32)(unsafe.Add(a, uint32(dy)))
	hu = -2139062144
	if (16843008-ht|ht)&hu == hu {
		hp = hs
		hq = dy
		goto eu
	}
	hv = hs
	dz = dy
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = 1
	hx = hv + hw
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if ng != 0 {
		hv = hx
		dz = dz + hw
		goto ev
	}
	aZ = hx
A:
	dA = aZ - t
ew:
	if h != 0 {
		goto ex
	}
ey:
	hy = 1
	m.StepsLeft = b - 1
	hz = Fn4882(m, t+hy, dA-2)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, _consts[42]))
	if nj == 0 {
		C = hy
		q = hz
		bV = dA
		goto S
	}
	nk = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	Fn4827(m, nk)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	bZ = d
	b0 = hz
	goto v
aB:
	goto eb
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = gY
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = aq
	pY = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint32(pY)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = c + 532
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = c + 544
	g0 = 8
	m.StepsLeft = b - 1
	mD = m.T0[gZ].(func(*base.Module, int32, int32, int32) int32)(m, 3, c+5712, c+5676)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	if mD == -1 {
		ap = g0
		goto Q
	}
	mF = *(*int32)(unsafe.Add(a, _consts[42]))
	if mF != 0 {
		ap = g0
		goto Q
	}
	goto ea
aC:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+532))
	if base.B2i32(w == 0)|base.B2i32(base.I64_extend_i32_s(dp+base.I32_wrap_i64(x)) <= w) == 0 {
		goto ez
	}
	if dp == 0 {
		goto eA
	}
	mH = m.G0
	S = mH - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dp
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = c + 544
	m.StepsLeft = b - 1
	dq = Fn6238(m, aU, S+8, 1, S+4)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		goto eB
	}
	mI = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aV = mI
eC:
	m.G0 = S + 16
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+532))
	g2 = base.B2i32(aV == -1) | base.B2i32(uint32(aV) < uint32(mJ))
	if g2 != 0 {
		goto eD
	}
	g3 = 0
eE:
	if g2 != 0 {
		goto eF
	}
	iC = base.I64_extend_i32_u(aV)
eG:
	bM = g3
	bN = aV + aq
	ce = iC + x
	goto R
ez:
	bM = 2
	bN = aq
	ce = x
	goto R
eA:
	bM = 0
	bN = aq
	ce = x
	goto R
eB:
	if dq == 76 {
		goto eH
	}
	g1 = dq
eI:
	*(*int32)(unsafe.Add(a, _consts[56])) = g1
	aV = -1
	goto eC
eH:
	g1 = 8
	goto eI
eD:
	g3 = 7
	goto eE
eF:
	iC = 0
	goto eG
ec:
	m.StepsLeft = b - 1
	mM = Fn6233(m, aU)
	a = m.M
	b = m.StepsLeft
	goto ed
ee:
	bO = ap
	goto ef
eg:
	g6 = g5 + 16
	goto eh
ei:
	g7 = 8
	goto ej
ek:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	if dr == 0 {
		goto T
	}
	if T != 6 {
		goto eJ
	}
	aX = dr
eK:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+4)))
	if mW&64 != 0 {
		goto T
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aX)))
	g9 = mX - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = g9
	if g9 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4827(m, aX)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
T:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = 0
	goto el
eJ:
	g8 = 16
	m.StepsLeft = b - 1
	mR = Fn6256(m, dr+g8)
	a = m.M
	b = m.StepsLeft
	mS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	ds = 11299264
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if aW == 0 {
		goto eM
	}
	m.StepsLeft = b - 1
	mT = Fn6386(m, aW+4, mS+g8)
	a = m.M
	b = m.StepsLeft
	if mT != 0 {
		ds = aW
		goto eL
	}
	mU = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = mU
	m.StepsLeft = b - 1
	Fn6405(m, aW)
	a = m.M
	b = m.StepsLeft
eM:
	mV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	aX = mV
	goto eK
em:
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	Fn4827(m, m3)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	bZ = d
	b0 = h
	goto v
S:
	if d&3 == 0 {
		at = d
		goto B
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if nm == 0 {
		goto eN
	}
	bW = d + 1
	if bW&3 == 0 {
		at = bW
		goto B
	}
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if nn == 0 {
		a0 = bW
		goto C
	}
	bX = d + 2
	if bX&3 == 0 {
		at = bX
		goto B
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if no == 0 {
		a0 = bX
		goto C
	}
	hA = 3
	bY = d + hA
	if bY&hA == 0 {
		at = bY
		goto B
	}
	np = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if np == 0 {
		a0 = bY
		goto C
	}
	dB = d + 4
	if dB&3 != 0 {
		a0 = dB
		goto C
	}
	at = dB
B:
	hB = at - 5
	hC = at - 4
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = 4
	hE = hB + hD
	dC = hC + hD
	hF = *(*int32)(unsafe.Add(a, uint32(dC)))
	hG = -2139062144
	if (16843008-hF|hF)&hG == hG {
		hB = hE
		hC = dC
		goto eO
	}
	hH = hE
	dD = dC
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = 1
	hJ = hH + hI
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if nq != 0 {
		hH = hJ
		dD = dD + hI
		goto eP
	}
	a0 = hJ
C:
	dE = a0 - d
eQ:
	hK = dE + 13
	if uint32(hK) <= uint32(z) {
		goto eR
	}
	m.StepsLeft = b - 1
	hL = Fn4889(m, s, dE, 1, 13)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	if hL != 0 {
		g = hL
		j = hK
		goto au
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	Fn4827(m, ns)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	bZ = d
	b0 = q
	goto v
en:
	t = hc
	goto eo
ep:
	hn = 0
	goto es
et:
	dA = 0
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn4827(m, h)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto ey
eN:
	dE = 0
	goto eQ
eR:
	g = s
	j = z
	goto au
c:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	it = g
	iu = q
	iv = J
	goto ae
dr:
	if l != 0 {
		goto eS
	}
eT:
	if d&3 == 0 {
		au = d
		goto D
	}
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if nw == 0 {
		goto eU
	}
	b1 = d + 1
	if b1&3 == 0 {
		au = b1
		goto D
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if nx == 0 {
		a1 = b1
		goto E
	}
	b2 = d + 2
	if b2&3 == 0 {
		au = b2
		goto D
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if ny == 0 {
		a1 = b2
		goto E
	}
	hM = 3
	b3 = d + hM
	if b3&hM == 0 {
		au = b3
		goto D
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if nz == 0 {
		a1 = b3
		goto E
	}
	dF = d + 4
	if dF&3 != 0 {
		a1 = dF
		goto E
	}
	au = dF
D:
	hN = au - 5
	hO = au - 4
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = 4
	hQ = hN + hP
	dG = hO + hP
	hR = *(*int32)(unsafe.Add(a, uint32(dG)))
	hS = -2139062144
	if (16843008-hR|hR)&hS == hS {
		hN = hQ
		hO = dG
		goto eV
	}
	hT = hQ
	dH = dG
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = 1
	hV = hT + hU
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if nA != 0 {
		hT = hV
		dH = dH + hU
		goto eW
	}
	a1 = hV
E:
	hW = a1 - d
eX:
	m.StepsLeft = b - 1
	dI = Fn4882(m, d, hW-bV)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(a, _consts[42]))
	if nC != 0 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = dI
	m.StepsLeft = b - 1
	nF = Fn864(m, g, j, 8522559, c+352)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	k = dI
	goto ds
eS:
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	goto eT
eU:
	hW = 0
	goto eX
eY:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	Fn4827(m, nD)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	J = dI
	goto c
dt:
	hY = hX
	goto du
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = k
	m.StepsLeft = b - 1
	nM = Fn864(m, g, j, 8522646, c+320)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	goto dw
av:
	oR = *(*int32)(unsafe.Add(a, uint32(c)+536))
	m.StepsLeft = b - 1
	Fn4827(m, oR)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	J = k
	goto c
dx:
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = k
	m.StepsLeft = b - 1
	nS = Fn864(m, g, j, 8522585, c+288)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	goto dy
eZ:
	n8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(n8)
	dJ = b6
	goto dC
e0:
	h0 = 59
	m.StepsLeft = b - 1
	h1 = Fn6385(m, b5, h0)
	a = m.M
	b = m.StepsLeft
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	if n7 == h0 {
		goto e1
	}
	b6 = 0
e2:
	if b6 != 0 {
		goto eZ
	}
	goto dB
dz:
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = n1
	p0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = p2
	hZ = c + 256
	m.StepsLeft = b - 1
	n2 = Fn75(m, hZ, 0)
	a = m.M
	b = m.StepsLeft
	b4 = n2
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 == 0 {
		b5 = 0
		goto aE
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.StepsLeft = b - 1
	n4 = Fn6382(m, n3, 8484282)
	a = m.M
	b = m.StepsLeft
	if n4 == 0 {
		goto e4
	}
	m.StepsLeft = b - 1
	n6 = Fn76(m, hZ, 0)
	a = m.M
	b = m.StepsLeft
	b4 = n6
	goto e3
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = b5
	if b5 != 0 {
		goto e0
	}
	goto dA
aE:
	goto e5
e4:
	n5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	b5 = n5
	goto aE
e1:
	b6 = h1
	goto e2
dD:
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = k
	m.StepsLeft = b - 1
	n9 = Fn864(m, g, j, 8522616, c+224)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	goto dE
dF:
	og = 59
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(og)
	goto dG
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = k
	m.StepsLeft = b - 1
	oj = Fn864(m, g, j, 8522629, c+192)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = a2
	op = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+4)))
	if op&64 != 0 {
		dK = 6
		goto aw
	}
	oq = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = oq + 1
	dK = 262
	goto aw
dK:
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 4
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = h2
	b7 = h2
	goto ax
dL:
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = x
	h3 = c + 5712
	m.StepsLeft = b - 1
	ou = Fn864(m, h3, 65, 8499485, c+176)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ow = 0
	*(*uint8)(unsafe.Add(a, uint32(ou+h3))) = uint8(ow)
	b7 = 1
	goto ax
dM:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = k
	m.StepsLeft = b - 1
	ox = Fn864(m, g, j, 8522571, c+144)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k
	m.StepsLeft = b - 1
	oD = Fn864(m, g, j, 8522603, c+112)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	goto dP
dQ:
	b8 = c + 5712
	if b8&3 == 0 {
		av = b8
		goto F
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))))
	if oH == 0 {
		goto e6
	}
	dL = c + 5713
	if dL&3 == 0 {
		av = dL
		goto F
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	if oI == 0 {
		a3 = dL
		goto G
	}
	dM = c + 5714
	if dM&3 == 0 {
		av = dM
		goto F
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	if oJ == 0 {
		a3 = dM
		goto G
	}
	dN = c + 5715
	if dN&3 == 0 {
		av = dN
		goto F
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))))
	if oK == 0 {
		a3 = dN
		goto G
	}
	dO = c + 5716
	if dO&3 != 0 {
		a3 = dO
		goto G
	}
	av = dO
F:
	h4 = av - 5
	h5 = av - 4
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = 4
	h7 = h4 + h6
	dP = h5 + h6
	h8 = *(*int32)(unsafe.Add(a, uint32(dP)))
	h9 = -2139062144
	if (16843008-h8|h8)&h9 == h9 {
		h4 = h7
		h5 = dP
		goto e7
	}
	ia = h7
	dQ = dP
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = 1
	ic = ia + ib
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if oL != 0 {
		ia = ic
		dQ = dQ + ib
		goto e8
	}
	a3 = ic
G:
	aw = a3 - b8
e9:
	m.StepsLeft = b - 1
	a4 = Fn4873(m, aw&-8+24)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4))) = 94489280513
	id = a4 + 16
	if aw != 0 {
		goto fa
	}
fb:
	oN = 0
	*(*uint8)(unsafe.Add(a, uint32(aw+id))) = uint8(oN)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = a4
	goto dR
e6:
	aw = 0
	goto e9
fa:
	base.MemoryCopy(m, id, b8, aw)
	goto fb
P:
	in = 8539212
	dT = 0
	io = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if io == dT {
		cb = in
		cc = dT
		goto U
	}
	dU = i + 1
	a5 = in
	a6 = io
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if dV == 0 {
		goto fd
	}
	if a6 == dV {
		goto aF
	}
	m.StepsLeft = b - 1
	pk = Fn6299(m, a6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	pl = Fn6299(m, dV)
	a = m.M
	b = m.StepsLeft
	if pk == pl {
		goto aF
	}
	cb = a5
	cc = a6
U:
	m.StepsLeft = b - 1
	pm = Fn6299(m, cc)
	a = m.M
	b = m.StepsLeft
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	m.StepsLeft = b - 1
	po = Fn6299(m, pn)
	a = m.M
	b = m.StepsLeft
	if pm-po == 0 {
		goto fe
	}
	iD = w
ff:
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ps = *(*int32)(unsafe.Add(a, uint32(c)+504))
	m.StepsLeft = b - 1
	Fn4827(m, ps)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	U = 9
	K = s
	V = dR
	W = ae
	L = h
	N = l
	X = z
	Y = H
	Z = I
	aa = A
	ab = iD
	goto f
dq:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aA
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8565918, c+96)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	goto as
fg:
	o6 = *(*int32)(unsafe.Add(a, _consts[42]))
	if o6 != 0 {
		goto at
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+488))
	ii = *(*int32)(unsafe.Add(a, _consts[41]))
	if ii != 0 {
		goto fh
	}
	il = dS
fi:
	pd = *(*int32)(unsafe.Add(a, uint32(c)+504))
	m.StepsLeft = b - 1
	pe = Fn879(m, i, pd, il, l1)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	if pe != 0 {
		goto P
	}
	goto at
do:
	o0 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.StepsLeft = b - 1
	o1 = m.T0[o0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 0, i, c+504, ca, c+488)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	if o1 != 0 {
		goto fg
	}
	goto dp
fh:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = dS
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = dS
	p3 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint32(p3)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = c + 520
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = c + 504
	m.StepsLeft = b - 1
	o7 = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, 1, c+5712, c+5676)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	if o7 == -1 {
		goto fj
	}
	o9 = *(*int32)(unsafe.Add(a, _consts[42]))
	if o9 == 0 {
		goto fk
	}
	ij = 8
fl:
	m.StepsLeft = b - 1
	Fn4827(m, i)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(c)+504))
	m.StepsLeft = b - 1
	Fn4827(m, pb)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	U = ij
	K = s
	V = dR
	W = ae
	L = h
	N = l
	X = z
	Y = H
	Z = I
	aa = A
	ab = w
	goto f
fk:
	ik = *(*int32)(unsafe.Add(a, uint32(c)+520))
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = ik
	il = ik
	goto fi
fj:
	ij = 9
	goto fl
fm:
	cb = iq
	cc = dT
	goto U
fd:
	cb = a5
	cc = a6
	goto U
aF:
	ip = 1
	iq = a5 + ip
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if ir != 0 {
		dU = dU + ip
		a5 = iq
		a6 = ir
		goto fc
	}
	goto fm
fe:
	pp = *(*int32)(unsafe.Add(a, uint32(c)+504))
	m.StepsLeft = b - 1
	p5 = Fn6375(m, pp)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	iD = p5
	goto ff
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = be
	px = *(*int32)(unsafe.Add(a, _consts[33]))
	m.StepsLeft = b - 1
	py = Fn519(m, px, 0, 8565725, c+48)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	v = h
	goto b
b6:
	m.StepsLeft = b - 1
	Fn4827(m, cd)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	goto b7
bR:
	p7 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*uint32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = uint32(p7)
	m.StepsLeft = b - 1
	pG = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, 5, c+5712, c+5676)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4827(m, ax)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn4827(m, az)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn4827(m, ay)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn4827(m, ix)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn4827(m, iy)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4827(m, iz)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	goto ad
	goto ad
}
func Fn1752(m *base.Module, l0 int32, l1 int32) {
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
	mB = Fn685(m, cN, c+12, gg)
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
	Fn661(m, bz, bA, 0, bC, bB)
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
	mJ = Fn4433(m, a5)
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
	Fn668(m, 3, 8483271, 0)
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
	Fn660(m, ge, 3)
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
	gi = Fn678(m, cO, gh)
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
	Fn668(m, 2, 8483312, 0)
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
	mQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gl)>>3)&28)+uint32(_consts[61])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gn)>>3)&28)+uint32(_consts[62])))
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
	mS = *(*int32)(unsafe.Add(a, _consts[63]))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(mS)+27)))
	if mT&2 != 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	d = Fn3122(m)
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
	tD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lk)>>3)&28)+uint32(_consts[61])))
	if int32(uint32(tD)>>(uint(lk)%32))&1 == 0 {
		ad = O
		goto d
	}
	if a1 != 1 {
		goto bM
	}
bN:
	tF = *(*int32)(unsafe.Add(a, _consts[7]))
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
	tK = Fn6380(m, cB+16, P+16, lx)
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
	bq = Fn4851(m)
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
	tW = Fn4439(m, d, P, p)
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
	bv = Fn4564(m, md)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f6 = Fn1753(m, k, bv)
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
	Fn4827(m, bv)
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
	uV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mh)>>3)&28)+uint32(_consts[61])))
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
	bw = Fn4851(m)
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
	u6 = Fn6380(m, cJ+16, r+16, mq)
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
	vb = Fn4439(m, d, r, D)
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
	Fn4827(m, r)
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
	br = Fn4564(m, lF)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	av = Fn1753(m, k, br)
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
	Fn4827(m, br)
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
	uk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lX)>>3)&28)+uint32(_consts[61])))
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
	ul = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lY)>>3)&28)+uint32(_consts[62])))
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
	bs = Fn4851(m)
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
	ux = Fn6380(m, cF+16, u+16, l7)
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
	uC = Fn4439(m, d, u, B)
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
	Fn4827(m, f3)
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
	pC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iB)>>3)&28)+uint32(_consts[61])))
	if int32(uint32(pC)>>(uint(iB)%32))&1 == 0 {
		Z = K
		goto e
	}
	if aT != 1 {
		goto cw
	}
cx:
	pE = *(*int32)(unsafe.Add(a, _consts[7]))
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
	pJ = Fn6380(m, b0+16, L+16, iO)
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
	pT = Fn4439(m, d, L, b3)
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
	Fn668(m, 3, 8440459, 0)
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
	aC = Fn3094(m)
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
	Fn4371(m, 0, 8392257, c)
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
	Fn4827(m, aC)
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
	Fn6405(m, aC)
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
	ov = Fn6380(m, bQ+16, y+16, hE)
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
	oD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hJ)>>3)&28)+uint32(_consts[61])))
	if int32(uint32(oD)>>(uint(hJ)%32))&1 == 0 {
		Y = F
		goto f
	}
	if aQ != 1 {
		goto cN
	}
cO:
	oF = *(*int32)(unsafe.Add(a, _consts[7]))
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
	bd = Fn4851(m)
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
	oL = Fn4439(m, d, y, e)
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
	nU = Fn6380(m, bK+16, aF+16, hi)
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
	aN = Fn4851(m)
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
	Fn4371(m, hd, 8422715, hd)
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
	nn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gQ)>>3)&28)+uint32(_consts[61])))
	if int32(uint32(nn)>>(uint(gQ)%32))&1 == 0 {
		aE = aj
		goto p
	}
	if aL != 1 {
		goto c0
	}
c1:
	np = *(*int32)(unsafe.Add(a, _consts[7]))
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
	nu = Fn6380(m, bI+16, E+16, g3)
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
	ba = Fn4851(m)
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
	nL = Fn4439(m, d, E, l)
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
	m7 = Fn6380(m, bF+16, R+16, gx)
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
	na = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gB)>>3)&28)+uint32(_consts[61])))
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
	nb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gD)>>3)&28)+uint32(_consts[62])))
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
	cX = 8532209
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
	nc = *(*int32)(unsafe.Add(a, _consts[7]))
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
	a7 = Fn4851(m)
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
	Fn4547(m, bG)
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
	no = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gS)>>3)&28)+uint32(_consts[62])))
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
	a9 = Fn4851(m)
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
	Fn4547(m, c+16)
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
	dh = 8532209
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
	v = Fn1753(m, k, aF)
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
	n3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hn)>>3)&28)+uint32(_consts[61])))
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
	bb = Fn4851(m)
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
	oe = Fn6380(m, bN+16, v+16, hw)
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
	oj = Fn4439(m, d, v, j)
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
	Fn4827(m, v)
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
	n4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hp)>>3)&28)+uint32(_consts[62])))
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
	n9 = Fn4386(m, v)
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
	Fn4547(m, bO)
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
	w = Fn1753(m, k, y)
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
	oO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hU)>>3)&28)+uint32(_consts[61])))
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
	be = Fn4851(m)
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
	oZ = Fn6380(m, bT+16, w+16, h3)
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
	o4 = Fn4439(m, d, w, e)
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
	Fn4827(m, w)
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
	aP = Fn4851(m)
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
	oE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hL)>>3)&28)+uint32(_consts[62])))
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
	oP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hW)>>3)&28)+uint32(_consts[62])))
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
	oU = Fn4386(m, w)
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
	Fn4547(m, bU)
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
	Fn4547(m, q+16)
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
	s7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kV)>>3)&28)+uint32(_consts[61])))
	if int32(uint32(s7)>>(uint(kV)%32))&1 == 0 {
		aK = at
		goto m
	}
	if aZ != 1 {
		goto d7
	}
d8:
	s9 = *(*int32)(unsafe.Add(a, _consts[7]))
	fl = *(*int32)(unsafe.Add(a, uint32(s9)+88))
	if fl != H {
		goto d9
	}
ea:
	k5 = 0
	m.StepsLeft = b - 1
	Fn4371(m, k5, 8422715, k5)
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
	st = Fn6380(m, co+16, aI+16, kx)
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
	rC = Fn6380(m, cf+16, A+16, jV)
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
	rI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j2)>>3)&28)+uint32(_consts[61])))
	if int32(uint32(rI)>>(uint(j2)%32))&1 == 0 {
		ab = G
		goto g
	}
	if aW != 1 {
		goto ek
	}
el:
	rK = *(*int32)(unsafe.Add(a, _consts[7]))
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
	rQ = Fn4439(m, d, A, ci)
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
	bk = Fn4564(m, jx)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eC = Fn1753(m, k, bk)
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
	Fn4827(m, bk)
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
	q1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jB)>>3)&28)+uint32(_consts[61])))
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
	ra = Fn6380(m, cb+16, g+16, jJ)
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
	rl = Fn4439(m, d, g, aq)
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
	Fn4827(m, g)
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
	bh = Fn4564(m, iY)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	an = Fn1753(m, k, bh)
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
	Fn4827(m, bh)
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
	qh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jg)>>3)&28)+uint32(_consts[61])))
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
	qi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jh)>>3)&28)+uint32(_consts[62])))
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
	qs = Fn6380(m, b6+16, i+16, jn)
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
	qD = Fn4439(m, d, i, ao)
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
	Fn4827(m, ez)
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
	pj = Fn6380(m, bW+16, T+16, ic)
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
	pk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ik)>>3)&28)+uint32(_consts[61])))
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
	pl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(im)>>3)&28)+uint32(_consts[62])))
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
	dU = 8532209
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
	pm = *(*int32)(unsafe.Add(a, _consts[7]))
	dW = *(*int32)(unsafe.Add(a, uint32(pm)+88))
	if dW != T {
		goto e7
	}
e8:
	ix = 0
	m.StepsLeft = b - 1
	Fn4371(m, ix, 8422715, ix)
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
	Fn4548(m, bY)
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
	py = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn765(m, d2, aS)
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
	pD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(iD)>>3)&28)+uint32(_consts[62])))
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
	p1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i1)>>3)&28)+uint32(_consts[61])))
	if int32(uint32(p1)>>(uint(i1)%32))&1 == 0 {
		goto A
	}
	if aU != 1 {
		goto fo
	}
fp:
	p3 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	am = Fn1753(m, k, z)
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
	p6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jb)>>3)&28)+uint32(_consts[61])))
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
	p7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jc)>>3)&28)+uint32(_consts[62])))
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
	p2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i3)>>3)&28)+uint32(_consts[62])))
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
	qG = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn4827(m, i)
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
	Fn765(m, ex, ao)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	goto a8
eQ:
	m.StepsLeft = b - 1
	qn = Fn4386(m, i)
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
	Fn4548(m, b8)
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
	qU = Fn1753(m, k, bj)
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
	q2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jD)>>3)&28)+uint32(_consts[62])))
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
	ro = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn4827(m, g)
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
	Fn765(m, eK, aq)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto a9
eB:
	m.StepsLeft = b - 1
	q5 = Fn4386(m, g)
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
	Fn4548(m, cd)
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
	n = Fn1753(m, k, A)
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
	rT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kd)>>3)&28)+uint32(_consts[61])))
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
	r2 = Fn6380(m, ck+16, n+16, kl)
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
	sd = Fn4439(m, d, n, ar)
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
	Fn4827(m, n)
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
	rJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j4)>>3)&28)+uint32(_consts[62])))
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
	rU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kf)>>3)&28)+uint32(_consts[62])))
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
	sg = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn4827(m, n)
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
	Fn765(m, e5, ar)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	goto bf
fN:
	m.StepsLeft = b - 1
	rX = Fn4386(m, n)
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
	Fn4548(m, cm)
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
	o = Fn1753(m, k, aI)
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
	sA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kE)>>3)&28)+uint32(_consts[61])))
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
	sJ = Fn6380(m, cs+16, o+16, kM)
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
	sU = Fn4439(m, d, o, as)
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
	Fn4827(m, o)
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
	sB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kG)>>3)&28)+uint32(_consts[62])))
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
	sX = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn4827(m, o)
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
	Fn765(m, fj, as)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	goto bj
gc:
	m.StepsLeft = b - 1
	sE = Fn4386(m, o)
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
	Fn4548(m, cu)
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
	s8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(kX)>>3)&28)+uint32(_consts[62])))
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
	tf = Fn6380(m, cw+16, H+16, k9)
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
	tv = Fn4439(m, d, H, cz)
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
	ty = *(*int32)(unsafe.Add(a, _consts[4]))
	if ty != 0 {
		goto k
	}
	goto gB
gE:
	m.StepsLeft = b - 1
	Fn765(m, fy, a0)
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
	Fn4548(m, cy)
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
	fw = 8532209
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
	tE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lm)>>3)&28)+uint32(_consts[62])))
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
	a2 = Fn4851(m)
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
	t4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lI)>>3)&28)+uint32(_consts[61])))
	if int32(uint32(t4)>>(uint(lI)%32))&1 == 0 {
		goto B
	}
	if a3 != 1 {
		goto gX
	}
gY:
	t6 = *(*int32)(unsafe.Add(a, _consts[7]))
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
	au = Fn1753(m, k, C)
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
	t9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lS)>>3)&28)+uint32(_consts[61])))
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
	ua = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lT)>>3)&28)+uint32(_consts[62])))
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
	t5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(lK)>>3)&28)+uint32(_consts[62])))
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
	us = Fn4386(m, u)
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
	Fn4547(m, cG)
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
	uO = Fn1753(m, k, bu)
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
	uW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(mj)>>3)&28)+uint32(_consts[62])))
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
	u1 = Fn4386(m, r)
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
	Fn4547(m, cK)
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
func Fn1870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var lb, c, lc, x, ld, a4, eE, a5, le, a6, lf, lg, eF, lh, eG, eH int32
	var eI, li, lj, lk, a7, eJ, a8, ll, a9, lm, ln, eK, lo, eL, eM, eN int32
	var lp, lq, eO, eP, ba, ac, eQ, eR, lr, bb, ls, lt, eS, ad, bc, eT int32
	var eU, lu, bd, ae, be, eV, bf, lv, bg, lw, lx, eW, ly, eX, eY, eZ int32
	var lz, bh, lA, bi, lB, bj, lC, lD, lE, bk, e0, lF, lG, bl, e1, bm int32
	var lH, bn, lI, lJ, e2, lK, e3, e4, e5, lL, lM, e6, e7, bo, af, e8 int32
	var e9, lN, bp, lO, lP, fa, ag, bq, fb, fc, lQ, br, ah, bs, fd, bt int32
	var lR, bu, lS, lT, fe, lU, ff, fg, fh, lV, bv, lW, bw, lX, bx, lY int32
	var lZ, l5, by, fi, l6, l7, e, l8, l9, bz, fj, bA, ma, bB, mb, mc int32
	var fk, md, fl, fm, fn, me, bC, fo, bD, mf, bE, mg, mh, fp, mi, fq int32
	var fr, fs, mj, mk, f, ml, ft, mm, mn, fu, bF, mo, mp, mq, fv, bG int32
	var mr, fw, ms, fx, mt, mu, fy, y, mv, mw, H, bH, bI, fz, o, j int32
	var I, fA, mx, my, mz, mA, mB, mC, mD, mE, u, fB, B, mF, fC, bJ int32
	var mG, fD, bK, mH, fE, bL, mI, fF, bM, mJ, fG, bN, mK, fH, fI, mL int32
	var bO, fJ, mM, fK, fL, ai, mN, bP, mO, mP, J, mQ, mR, aj, fM, bQ int32
	var mS, K, mT, mU, g, bR, fN, bS, mV, bT, mW, mX, fO, mY, fP, fQ int32
	var fR, mZ, m0, m1, fS, ak, bU, fT, fU, m2, al, fV, bV, bW, fW, bX int32
	var m3, bY, m4, m5, fX, m6, fY, fZ, f0, m7, bZ, f1, b0, m8, b1, m9 int32
	var na, f2, nb, f3, f4, f5, nc, nd, am, b2, f6, b3, ne, b4, nf, ng int32
	var f7, nh, f8, f9, ga, gb, ni, b5, gc, b6, nj, b7, nk, nl, gd, nm int32
	var ge, gf, gg, nn, no, np, nq, gh, an, b8, gi, gj, nr, ao, gk, b9 int32
	var ca, gl, cb, ns, cc, nt, nu, gm, nv, gn, gp, gq, nw, cd, gr, ce int32
	var nx, cf, ny, nz, gs, nA, gt, gu, gv, nB, nC, gw, ap, cg, gx, ch int32
	var nD, ci, nE, nF, gy, nG, gz, gA, gB, gC, nH, cj, nI, ck, nJ, cl int32
	var nK, nL, nM, cm, gD, nN, nO, nP, nQ, gE, cn, co, gF, p, k, L int32
	var gG, nR, nS, nT, nU, nV, nW, nX, nY, v, gH, C, nZ, gI, cp, n0 int32
	var gJ, cq, n1, gK, cr, n2, gL, cs, n3, gM, ct, n4, gN, gO, n5, cu int32
	var gP, n6, gQ, gR, aq, n7, cv, n8, n9, N, oa, ob, ar, gS, cw, oc int32
	var O, od, oe, h, cx, gT, cy, of, cz, og, oh, gU, oi, gV, gW, gX int32
	var oj, ok, ol, om, on, gY, as, cA, gZ, g0, oo, at, g1, cB, cC, g2 int32
	var cD, op, cE, oq, or, g3, os, g4, g5, g6, ot, cF, g7, cG, ou, cH int32
	var ov, ow, g8, ox, g9, ha, hb, oy, oz, au, cI, hc, cJ, oA, cK, oB int32
	var oC, hd, oD, he, hf, hg, hh, oE, cL, oF, cM, oG, cN, oH, oI, oJ int32
	var cO, hi, oK, oL, hj, av, cP, hk, cQ, oM, cR, oN, oO, hl, oP, hm int32
	var hn, ho, hp, oQ, cS, hq, cT, oR, cU, oS, oT, hr, oU, hs, ht, hu int32
	var oV, oW, oX, oY, hv, hw, oZ, hx, o0, hy, o1, o2, aw, hz, o3, ax int32
	var hA, cV, o4, P, o5, o6, D, z, o7, o8, Q, o9, pa, q, cW, hB int32
	var cX, pb, cY, pc, pd, hC, pe, hD, hE, hF, pf, pg, ph, pi, pj, hG int32
	var ay, cZ, hH, hI, pk, az, hJ, c0, c1, hK, c2, pl, c3, pm, pn, hL int32
	var po, hM, hN, hO, pp, c4, hP, c5, pq, c6, pr, ps, hQ, pt, hR, hS int32
	var hT, pu, pv, aA, c7, hU, c8, pw, c9, px, py, hV, pz, hW, hX, hY int32
	var hZ, pA, da, pB, db, pC, dc, pD, pE, pF, dd, h0, pG, pH, h1, aB int32
	var de, h2, df, pI, dg, pJ, pK, h3, pL, h4, h5, h6, h7, pM, dh, h8 int32
	var di, pN, dj, pO, pP, h9, pQ, ia, ib, ic, pR, pS, pT, pU, id, pV int32
	var pW, R, pX, ie, pY, pZ, ig, p0, ih, aC, p1, p2, p3, p4, p5, p6 int32
	var p7, p8, p9, qa, qb, ii, qc, dk, ij, dl, qd, dm, qe, qf, ik, qg int32
	var il, im, in, qh, qi, qj, qk, ql, qm, io, aD, dn, ip, iq, qn, aE int32
	var ir, do, dp, is, dq, qo, dr, qp, qq, it, qr, iu, iv, iw, qs, ds int32
	var ix, dt, qt, du, qu, qv, iy, qw, iz, iA, iB, qx, qy, dv, qz, qA int32
	var iC, r, aF, iD, dw, qB, qC, qD, iE, S, iF, iG, qE, qF, qG, qH int32
	var qI, iH, qJ, iI, iJ, qK, qL, qM, dx, qN, dy, qO, dz, qP, qQ, qR int32
	var dA, iK, qS, qT, qU, dB, qV, iL, qW, qX, iM, qY, qZ, q0, aG, iN int32
	var dC, aH, iO, iP, q1, dD, q2, q3, iQ, aI, dE, iR, iS, q4, dF, aJ int32
	var iT, aK, iU, dG, aL, iV, iW, q5, dH, q6, q7, iX, aM, dI, iY, iZ int32
	var q8, dJ, aN, i0, dK, i1, dL, q9, dM, ra, rb, i2, rc, i3, dN, i4 int32
	var i5, rd, i6, i7, re, i8, rf, rg, i9, dO, ja, rh, jb, jc, ri, jd int32
	var je, rj, rk, rl, aO, rm, rn, ro, jf, rp, jg, rq, jh, ji, aP, rr int32
	var rs, T, dP, jj, dQ, rt, dR, ru, rv, jk, rw, jl, jm, jn, rx, ry int32
	var jo, rz, rA, jp, rB, U, dS, jq, rC, jr, dT, js, aQ, aR, rD, jt int32
	var rE, rF, ju, dU, jv, dV, dW, E, rG, jw, rH, rI, rJ, rK, aS, rL int32
	var rM, rN, jx, rO, rP, rQ, rR, rS, rT, rU, s, rV, aT, w, rW, rX int32
	var rY, rZ, r0, aU, A, r1, jy, r2, r3, V, dX, dY, jz, r4, aV, jA int32
	var r5, r6, r7, r8, jB, r9, d, t, sa, sb, sc, sd, jC, se, sf, sg int32
	var jD, jE, jF, sh, jG, si, sj, l, sk, sl, sm, sn, so, jH, sp, jI int32
	var sq, jJ, sr, jK, ss, jL, st, su, sv, sw, jM, jN, sx, sy, n, sz int32
	var sA, sB, sC, sD, jO, sE, jP, sF, jQ, sG, jR, sH, jS, sI, sJ, sK int32
	var sL, jT, sM, sN, sO, jU, sP, jV, sQ, F, sR, jW, sS, sT, sU, aW int32
	var dZ, jX, jY, aX, d0, d1, sV, jZ, sW, sX, j0, j1, j2, aY, d2, j3 int32
	var j4, sY, aZ, j5, d3, d4, j6, d5, sZ, d6, s0, s1, j7, s2, j8, j9 int32
	var ka, s3, d7, kb, d8, s4, d9, s5, s6, kc, s7, kd, ke, kf, s8, s9 int32
	var kg, ea, eb, ta, tb, ec, tc, W, td, kh, te, tf, tg, ki, th, kj int32
	var kk, kl, ti, ed, tj, ee, tk, ef, tl, tm, tn, eg, km, to, tp, eh int32
	var kn, ei, tq, ej, tr, ts, ko, tt, kp, kq, kr, tu, i, tv, ks, ek int32
	var tw, tx, ty, kt, a0, tz, tA, tB, tC, ku, tD, tE, tF, tG, kv, tH int32
	var kw, tI, tJ, tK, tL, tM, tN, tO, tP, kx, tQ, X, tR, ky, tS, tT int32
	var tU, el, kz, em, tV, en, tW, tX, kA, tY, kB, kC, kD, tZ, t0, Y int32
	var t1, kE, t2, t3, t4, kF, t5, t6, t7, Z, t8, t9, ua, a1, ub, a2 int32
	var uc, a3, ud, eo, G, kG, kH, kI, kJ, ep, kK, kL, kM, eq, kN, kO int32
	var ue, aa, ab, kP, er, kQ, es, uf, et, ug, uh, kR, ui, eu, kS, kT int32
	var kU, uj, kV, uk, ul, um, ev, kW, ew, un, ex, uo, up, kX, uq, kY int32
	var kZ, k0, ur, us, ey, k1, ez, ut, eA, uu, uv, k2, uw, k3, k4, k5 int32
	var ux, eB, k6, eC, uy, eD, uz, uA, k7, uB, k8, k9, la, uC int32
	var uD, uE, uF int64
	var uG float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lf, lm, lw, lC, lI, lS, lY, mb, mg, mW, m4, m9, nf, nk, nt, ny
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nE, nK, og, oq, ov, oB, oH, oN, oS, o1, pc, pm, pr, px, pD, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pO, pY, p2, qe, qj, qp, qu, qP, ra, ru, rI, rM, s0, s5, tl, tr
	_, _, _, _, _, _, _ = tI, tW, t8, ug, uo, uu, uz
	lb = m.G0
	c = lb - 1232
	m.G0 = c
	lc = *(*int32)(unsafe.Add(a, _consts[4]))
	if lc != 0 {
		goto b
	}
	if l2 == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	x = Fn1871(m, l2, l1, l3)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	switch x + 1 {
	case 0:
		goto Y
	case 1:
		goto w
	default:
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch lk - 8 {
	case 0:
		goto Z
	default:
	case 2:
		goto aa
	}
w:
	e = l1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch l8 - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	default:
	case 9:
		goto ak
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bz == 0 {
		goto al
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	bA = fj + 4
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bA) < uint32(ma) {
		fl = bz
		fm = fj
		fn = bA
		goto am
	}
	bB = bA
an:
	m.StepsLeft = b - 1
	mb = Fn4905(m, l0, bB, 0)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	md = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = fk
	fm = md
	fn = bB
am:
	*(*int32)(unsafe.Add(a, uint32(fl+fm)+16)) = 993016425
	me = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(me)+12)) = fn
b:
	m.G0 = c + 1232
	m.StepsLeft = b
	return
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a4 == 0 {
		goto ao
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = eE + 2
	le = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a5) < uint32(le) {
		eG = a4
		eH = eE
		eI = a5
		goto ap
	}
	a6 = a5
aq:
	m.StepsLeft = b - 1
	lf = Fn4905(m, l0, a6, 0)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	lh = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	eG = eF
	eH = lh
	eI = a6
ap:
	li = 15182
	*(*uint16)(unsafe.Add(a, uint32(eG+eH)+16)) = uint16(li)
	lj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lj)+12)) = eI
	goto b
a:
	m.StepsLeft = b
	return
ao:
	a6 = 2
	goto aq
Z:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl == 0 {
		goto ar
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	bm = e1 + 2
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bm) < uint32(lH) {
		e3 = bl
		e4 = bm
		e5 = e1
		goto as
	}
	bn = bm
at:
	m.StepsLeft = b - 1
	lI = Fn4905(m, l0, bn, 0)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lK = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	e3 = e2
	e4 = bn
	e5 = lK
as:
	lL = 14962
	*(*uint16)(unsafe.Add(a, uint32(e3+e5)+16)) = uint16(lL)
	lM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lM)+12)) = e4
	e6 = c + 175
	if x < 0 {
		goto au
	}
	lP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(lP)
	fa = e6
	ag = x
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = fa - 1
	fb = 10
	fc = base.I32_div_u_s(ag, fb)
	lQ = ag - fc*fb | 48
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(lQ)
	if 9 < uint32(ag) {
		fa = bq
		ag = fc
		goto av
	}
	br = bq
aw:
	ah = e6 - br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bs != 0 {
		goto ax
	}
	bu = ah
ay:
	m.StepsLeft = b - 1
	lS = Fn4905(m, l0, bu, 0)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	lU = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ff = bu
	fg = fe
	fh = lU
az:
	if ah != 0 {
		goto aA
	}
aB:
	lV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lV)+12)) = ff
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bv == 0 {
		goto aC
	}
	lW = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = lW + 1
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bw) < uint32(lX) {
		by = bw
		fi = bv
		goto aD
	}
	bx = bw
aE:
	m.StepsLeft = b - 1
	lY = Fn4905(m, l0, bx, 0)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = bx
	fi = l5
aD:
	l6 = 59
	*(*uint8)(unsafe.Add(a, uint32(by+fi+15))) = uint8(l6)
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l7)+12)) = by
	goto b
aa:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a7 == 0 {
		goto aF
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = eJ + 2
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a8) < uint32(ll) {
		eL = a7
		eM = a8
		eN = eJ
		goto aG
	}
	a9 = a8
aH:
	m.StepsLeft = b - 1
	lm = Fn4905(m, l0, a9, 0)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	lo = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	eL = eK
	eM = a9
	eN = lo
aG:
	lp = 14930
	*(*uint16)(unsafe.Add(a, uint32(eL+eN)+16)) = uint16(lp)
	lq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lq)+12)) = eM
	eO = c + 175
	if x < 0 {
		goto aI
	}
	lt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(lt)
	eS = eO
	ad = x
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = eS - 1
	eT = 10
	eU = base.I32_div_u_s(ad, eT)
	lu = ad - eU*eT | 48
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(lu)
	if 9 < uint32(ad) {
		eS = bc
		ad = eU
		goto aJ
	}
	bd = bc
aK:
	ae = eO - bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	if be != 0 {
		goto aL
	}
	bg = ae
aM:
	m.StepsLeft = b - 1
	lw = Fn4905(m, l0, bg, 0)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	ly = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	eX = bg
	eY = eW
	eZ = ly
aN:
	if ae != 0 {
		goto aO
	}
aP:
	lz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lz)+12)) = eX
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh == 0 {
		goto aQ
	}
	lA = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = lA + 1
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bi) < uint32(lB) {
		bk = bi
		e0 = bh
		goto aR
	}
	bj = bi
aS:
	m.StepsLeft = b - 1
	lC = Fn4905(m, l0, bj, 0)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = bj
	e0 = lE
aR:
	lF = 59
	*(*uint8)(unsafe.Add(a, uint32(bk+e0+15))) = uint8(lF)
	lG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(lG)+12)) = bk
	goto b
aF:
	a9 = 2
	goto aH
aI:
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(eP)
	ba = c + 174
	ac = eP - x
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = 10
	eR = base.I32_div_u_s(ac, eQ)
	lr = ac - eR*eQ | 48
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(lr)
	bb = ba - 1
	if 9 < uint32(ac) {
		ba = bb
		ac = eR
		goto aT
	}
	ls = 45
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(ls)
	bd = bb
	goto aK
aL:
	eV = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = eV + ae
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bf) < uint32(lv) {
		eX = bf
		eY = be
		eZ = eV
		goto aN
	}
	bg = bf
	goto aM
aO:
	base.MemoryCopy(m, eY+eZ+16, bd, ae)
	goto aP
aQ:
	bj = 1
	goto aS
ar:
	bn = 2
	goto at
au:
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(e7)
	bo = c + 174
	af = e7 - x
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = 10
	e9 = base.I32_div_u_s(af, e8)
	lN = af - e9*e8 | 48
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(lN)
	bp = bo - 1
	if 9 < uint32(af) {
		bo = bp
		af = e9
		goto aU
	}
	lO = 45
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(lO)
	br = bp
	goto aw
ax:
	fd = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = fd + ah
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bt) < uint32(lR) {
		ff = bt
		fg = bs
		fh = fd
		goto az
	}
	bu = bt
	goto ay
aA:
	base.MemoryCopy(m, fg+fh+16, br, ah)
	goto aB
aC:
	bx = 1
	goto aE
ad:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eB == 0 {
		goto aV
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	eC = k6 + 4
	uy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(eC) < uint32(uy) {
		k8 = eB
		k9 = k6
		la = eC
		goto aW
	}
	eD = eC
aX:
	m.StepsLeft = b - 1
	uz = Fn4905(m, l0, eD, 0)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	uB = *(*int32)(unsafe.Add(a, uint32(k7)+12))
	k8 = k7
	k9 = uB
	la = eD
aW:
	*(*int32)(unsafe.Add(a, uint32(k8+k9)+16)) = 993016418
	uC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(uC)+12)) = la
	goto b
ae:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ey == 0 {
		goto aY
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	ez = k1 + 4
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ez) < uint32(ut) {
		k3 = ey
		k4 = k1
		k5 = ez
		goto aZ
	}
	eA = ez
a0:
	m.StepsLeft = b - 1
	uu = Fn4905(m, l0, eA, 0)
	a = m.M
	b = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	uw = *(*int32)(unsafe.Add(a, uint32(k2)+12))
	k3 = k2
	k4 = uw
	k5 = eA
aZ:
	*(*int32)(unsafe.Add(a, uint32(k3+k4)+16)) = 993081954
	ux = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ux)+12)) = k5
	goto b
ac:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ev == 0 {
		goto a1
	}
	kW = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	ew = kW + 2
	un = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ew) < uint32(un) {
		kY = ev
		kZ = kW
		k0 = ew
		goto a2
	}
	ex = ew
a3:
	m.StepsLeft = b - 1
	uo = Fn4905(m, l0, ex, 0)
	a = m.M
	b = m.StepsLeft
	up = m.ExcPending
	if up != 0 {
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, uint32(l0)))
	uq = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	kY = kX
	kZ = uq
	k0 = ex
a2:
	ur = 15182
	*(*uint16)(unsafe.Add(a, uint32(kY+kZ)+16)) = uint16(ur)
	us = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(us)+12)) = k0
	goto b
af:
	ul = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn1874(m, l0, ul)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	goto b
ag:
	uG = *(*float64)(unsafe.Add(a, uint32(e)))
	t7 = *(*int32)(unsafe.Add(a, _consts[64]))
	Z = c + 144
	m.StepsLeft = b - 1
	t8 = Fn308(m, uG, t7, 46, 69, Z)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	if Z&3 == 0 {
		G = Z
		goto f
	}
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ua == 0 {
		goto a4
	}
	a1 = c + 145
	if a1&3 == 0 {
		G = a1
		goto f
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if ub == 0 {
		aa = a1
		goto g
	}
	a2 = c + 146
	if a2&3 == 0 {
		G = a2
		goto f
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if uc == 0 {
		aa = a2
		goto g
	}
	a3 = c + 147
	if a3&3 == 0 {
		G = a3
		goto f
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if ud == 0 {
		aa = a3
		goto g
	}
	eo = c + 148
	if eo&3 != 0 {
		aa = eo
		goto g
	}
	G = eo
f:
	kG = G - 5
	kH = G - 4
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = 4
	kJ = kG + kI
	ep = kH + kI
	kK = *(*int32)(unsafe.Add(a, uint32(ep)))
	kL = -2139062144
	if (16843008-kK|kK)&kL == kL {
		kG = kJ
		kH = ep
		goto a5
	}
	kM = kJ
	eq = ep
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = 1
	kO = kM + kN
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if ue != 0 {
		kM = kO
		eq = eq + kN
		goto a6
	}
	aa = kO
g:
	ab = aa - Z
a7:
	kP = ab + 3
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	if er != 0 {
		goto a8
	}
	et = kP
a9:
	m.StepsLeft = b - 1
	ug = Fn4905(m, l0, et, 0)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ui = *(*int32)(unsafe.Add(a, uint32(kR)+12))
	eu = kR
	kS = ui
	kT = et
ba:
	*(*int32)(unsafe.Add(a, uint32(eu)+12)) = kT
	kU = eu + kS
	uj = 14948
	*(*uint16)(unsafe.Add(a, uint32(kU)+16)) = uint16(uj)
	kV = kU + 18
	if ab != 0 {
		goto bb
	}
bc:
	uk = 59
	*(*uint8)(unsafe.Add(a, uint32(kV+ab))) = uint8(uk)
	goto b
ah:
	kF = *(*int32)(unsafe.Add(a, uint32(e)))
	t5 = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	m.StepsLeft = b - 1
	Fn1875(m, l0, kF+16, t5)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	goto b
aj:
	fy = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(fy)+16))
	mv = *(*int32)(unsafe.Add(a, _consts[65]))
	if y != mv {
		goto e
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if mw != 1 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(fy)+24))
	if H == 0 {
		goto e
	}
	bH = 8500708
	bI = 33
	fz = 0
	o = 5381
	j = fz
	I = fz
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = bI + I
	if 8 <= uint32(fA) {
		goto be
	}
	B = bH - I
	switch fA - 1 {
	case 0:
		goto bf
	case 1:
		fG = o
		bN = B
		goto x
	case 2:
		goto bg
	case 3:
		fE = o
		bL = B
		goto y
	case 4:
		goto bh
	case 5:
		fC = o
		bJ = B
		goto z
	case 6:
		goto bi
	default:
		bO = o
	}
bj:
	fJ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fK = fJ + (mM|bO)<<2
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if fL == -1 {
		goto bl
	}
	ai = fL + fJ
	mN = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if mN != bO|-2147483648 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if bP == 0 {
		goto l
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if mO != bI {
		goto l
	}
	m.StepsLeft = b - 1
	mP = Fn6380(m, bP+16, bH, bI)
	a = m.M
	b = m.StepsLeft
	if mP == 0 {
		J = ai
		goto A
	}
l:
	fK = ai + 12
	goto bk
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bC == 0 {
		goto bm
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bD = fo + 2
	mf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bD) < uint32(mf) {
		fq = bC
		fr = bD
		fs = fo
		goto bn
	}
	bE = bD
bo:
	m.StepsLeft = b - 1
	mg = Fn4905(m, l0, bE, 0)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	mi = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	fq = fp
	fr = bE
	fs = mi
bn:
	mj = 14945
	*(*uint16)(unsafe.Add(a, uint32(fq+fs)+16)) = uint16(mj)
	mk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(mk)+12)) = fr
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if l3|l4 == 0 {
		goto bp
	}
	ft = l4 ^ 1
bq:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mm&64 == 0 {
		goto br
	}
bs:
	fu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fu&32 != 0 {
		goto bt
	}
	if f == 11295496 {
		goto bu
	}
	mq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fv = mq
bv:
	bG = fv
B:
	m.StepsLeft = b - 1
	Fn1872(m, l0, e, f, bG, 0, l2, ft)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fw&64 != 0 {
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(f)))
	fx = ms - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fx
	if fx == 0 {
		goto bw
	}
	if fw&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto b
ak:
	l9 = *(*int32)(unsafe.Add(a, uint32(e)))
	e = l9 + 8
	goto ab
al:
	bB = 4
	goto an
bm:
	bE = 2
	goto bo
bp:
	ml = *(*int32)(unsafe.Add(a, uint32(f)))
	ft = base.B2i32(1 < uint32(ml))
	goto bq
br:
	mn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = mn + 1
	goto bs
bt:
	m.StepsLeft = b - 1
	bF = Fn4428(m, f)
	a = m.M
	b = m.StepsLeft
	mo = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bF != mo {
		fv = bF
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fu & -33
	bG = bF
	goto B
bu:
	m.StepsLeft = b - 1
	mp = Fn4428(m, 11295496)
	a = m.M
	b = m.StepsLeft
	bG = mp
	goto B
bw:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	goto b
e:
	hx = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if hx&536870912 != 0 {
		goto bx
	}
	if hx&268435456 != 0 {
		goto by
	}
	pW = *(*int32)(unsafe.Add(a, uint32(y)+232))
	if pW != 0 {
		goto bz
	}
	iL = *(*int32)(unsafe.Add(a, uint32(y)+264))
	if iL != 0 {
		goto bA
	}
	rA = *(*int32)(unsafe.Add(a, _consts[65]))
	if y == rA {
		goto C
	}
	jp = y + 44
	rB = *(*int32)(unsafe.Add(a, _consts[7]))
	U = *(*int32)(unsafe.Add(a, uint32(rB)+268))
	dS = *(*int32)(unsafe.Add(a, uint32(jp)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	rC = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(dS+(jq|rC)<<2)))
	if jr == -1 {
		goto D
	}
	dT = jr + dS
	js = *(*int32)(unsafe.Add(a, uint32(dT)+20))
	if js == U {
		dV = dT
		goto E
	}
	aQ = dT
	aR = js
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if base.B2i32(aR == 0)|base.B2i32(rD != jq) != 0 {
		goto F
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	rE = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if jt != rE {
		goto F
	}
	m.StepsLeft = b - 1
	rF = Fn6380(m, aR+16, U+16, jt)
	a = m.M
	b = m.StepsLeft
	if rF == 0 {
		dV = aQ
		goto E
	}
F:
	ju = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if ju == -1 {
		goto D
	}
	dU = ju + dS
	jv = *(*int32)(unsafe.Add(a, uint32(dU)+20))
	if jv != U {
		aQ = dU
		aR = jv
		goto bB
	}
	dV = dU
E:
	dW = dV
bC:
	if dW == 0 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	rG = *(*int32)(unsafe.Add(a, uint32(E)))
	jw = 1
	*(*int32)(unsafe.Add(a, uint32(E))) = rG + jw
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = E
	rH = *(*int32)(unsafe.Add(a, uint32(dW)))
	rI = 11291396
	rJ = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = rJ + jw
	rK = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aS = 0
	m.StepsLeft = b - 1
	Fn3107(m, rH, E, rK, c+144, aS, aS, aS, aS)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	rM = 11291396
	rN = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = rN - 1
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if jx != 0 {
		goto bD
	}
bE:
	m.StepsLeft = b - 1
	Fn4547(m, c+144)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
bF:
	rU = *(*int32)(unsafe.Add(a, _consts[4]))
	if rU != 0 {
		goto bG
	}
bH:
	el = *(*int32)(unsafe.Add(a, uint32(l0)))
	if el == 0 {
		goto bI
	}
	kz = *(*int32)(unsafe.Add(a, uint32(el)+12))
	em = kz + 2
	tV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(em) < uint32(tV) {
		kB = el
		kC = kz
		kD = em
		goto bJ
	}
	en = em
bK:
	m.StepsLeft = b - 1
	tW = Fn4905(m, l0, en, 0)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0)))
	tY = *(*int32)(unsafe.Add(a, uint32(kA)+12))
	kB = kA
	kC = tY
	kD = en
bJ:
	tZ = 15182
	*(*uint16)(unsafe.Add(a, uint32(kB+kC)+16)) = uint16(tZ)
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t0)+12)) = kD
bG:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	t1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	kE = t1 - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kE
	if kE == 0 {
		goto bL
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if t3&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, Y)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	goto b
G:
	m.StepsLeft = b - 1
	Fn4827(m, hw)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto b
H:
	cn = 8481826
	co = 26
	gF = 0
	p = 5381
	k = gF
	L = gF
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = co + L
	if 8 <= uint32(gG) {
		goto bN
	}
	C = cn - L
	switch gG - 1 {
	case 0:
		goto bO
	case 1:
		gM = p
		ct = C
		goto I
	case 2:
		goto bP
	case 3:
		gK = p
		cr = C
		goto J
	case 4:
		goto bQ
	case 5:
		gI = p
		cp = C
		goto K
	case 6:
		goto bR
	default:
		cu = p
	}
bS:
	gP = *(*int32)(unsafe.Add(a, uint32(H)+16))
	n6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gQ = gP + (n6|cu)<<2
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if gR == -1 {
		goto bU
	}
	aq = gR + gP
	n7 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if n7 != cu|-2147483648 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if cv == 0 {
		goto m
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if n8 != co {
		goto m
	}
	m.StepsLeft = b - 1
	n9 = Fn6380(m, cv+16, cn, co)
	a = m.M
	b = m.StepsLeft
	if n9 == 0 {
		N = aq
		goto L
	}
m:
	gQ = aq + 12
	goto bT
bV:
	if J == 0 {
		goto H
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if mQ != 6 {
		goto H
	}
	mR = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = 0
	fM = *(*int32)(unsafe.Add(a, uint32(mR)+24))
	if fM == aj {
		g = aj
		goto h
	}
	m.StepsLeft = b - 1
	bQ = Fn4402(m, fM, 8487799, 27)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		g = aj
		goto h
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+8)))
	if mS != 6 {
		g = aj
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(bQ)))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if mT&64 != 0 {
		g = K
		goto h
	}
	mU = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = mU + 1
	g = K
h:
	if g == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bR == 0 {
		goto bW
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	bS = fN + 2
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bS) < uint32(mV) {
		fP = bR
		fQ = fN
		fR = bS
		goto bX
	}
	bT = bS
bY:
	m.StepsLeft = b - 1
	mW = Fn4905(m, l0, bT, 0)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)))
	mY = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	fP = fO
	fQ = mY
	fR = bT
bX:
	mZ = 14915
	*(*uint16)(unsafe.Add(a, uint32(fP+fQ)+16)) = uint16(mZ)
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(m0)+12)) = fR
	m1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(fS)
	ak = m1
	bU = fS
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fT = 10
	fU = base.I32_div_u_s(ak, fT)
	m2 = ak - fU*fT | 48
	*(*uint8)(unsafe.Add(a, uint32(bU+c+174))) = uint8(m2)
	al = bU - 1
	if 9 < uint32(ak) {
		ak = fU
		bU = al
		goto bZ
	}
	fV = 0
	bV = fV - al
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bW == fV {
		goto b0
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = fW - al
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bX) < uint32(m3) {
		fY = bW
		fZ = bX
		f0 = fW
		goto b1
	}
	bY = bX
b2:
	m.StepsLeft = b - 1
	m4 = Fn4905(m, l0, bY, 0)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	m6 = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	fY = fX
	fZ = bY
	f0 = m6
b1:
	if bV != 0 {
		goto b3
	}
b4:
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(m7)+12)) = fZ
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bZ == 0 {
		goto b5
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = f1 + 2
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b0) < uint32(m8) {
		f3 = bZ
		f4 = f1
		f5 = b0
		goto b6
	}
	b1 = b0
b7:
	m.StepsLeft = b - 1
	m9 = Fn4905(m, l0, b1, 0)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	nb = *(*int32)(unsafe.Add(a, uint32(f2)+12))
	f3 = f2
	f4 = nb
	f5 = b1
b6:
	nc = 8762
	*(*uint16)(unsafe.Add(a, uint32(f3+f4)+16)) = uint16(nc)
	nd = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nd)+12)) = f5
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b2 != 0 {
		goto b8
	}
	b4 = am
b9:
	m.StepsLeft = b - 1
	nf = Fn4905(m, l0, b4, 0)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	nh = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	f8 = f7
	f9 = nh
	ga = b4
ca:
	if am != 0 {
		goto cb
	}
cc:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ni)+12)) = ga
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b5 == 0 {
		goto cd
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = gc + 2
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b6) < uint32(nj) {
		ge = b5
		gf = gc
		gg = b6
		goto ce
	}
	b7 = b6
cf:
	m.StepsLeft = b - 1
	nk = Fn4905(m, l0, b7, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0)))
	nm = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	ge = gd
	gf = nm
	gg = b7
ce:
	nn = 14882
	*(*uint16)(unsafe.Add(a, uint32(ge+gf)+16)) = uint16(nn)
	no = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(no)+12)) = gg
	np = *(*int32)(unsafe.Add(a, uint32(J)))
	nq = *(*int32)(unsafe.Add(a, uint32(np)+12))
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(gh)
	an = nq
	b8 = gh
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = 10
	gj = base.I32_div_u_s(an, gi)
	nr = an - gj*gi | 48
	*(*uint8)(unsafe.Add(a, uint32(b8+c+174))) = uint8(nr)
	ao = b8 - 1
	if 9 < uint32(an) {
		an = gj
		b8 = ao
		goto cg
	}
	gk = 0
	b9 = gk - ao
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ca == gk {
		goto ch
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = gl - ao
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cb) < uint32(ns) {
		gn = ca
		gp = cb
		gq = gl
		goto ci
	}
	cc = cb
cj:
	m.StepsLeft = b - 1
	nt = Fn4905(m, l0, cc, 0)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	nv = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	gn = gm
	gp = cc
	gq = nv
ci:
	if b9 != 0 {
		goto ck
	}
cl:
	nw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nw)+12)) = gp
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cd == 0 {
		goto cm
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = gr + 2
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ce) < uint32(nx) {
		gt = cd
		gu = gr
		gv = ce
		goto cn
	}
	cf = ce
co:
	m.StepsLeft = b - 1
	ny = Fn4905(m, l0, cf, 0)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	nA = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	gt = gs
	gu = nA
	gv = cf
cn:
	nB = 31546
	*(*uint16)(unsafe.Add(a, uint32(gt+gu)+16)) = uint16(nB)
	nC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nC)+12)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(J)))
	ap = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cg != 0 {
		goto cp
	}
	ci = ap
cq:
	m.StepsLeft = b - 1
	nE = Fn4905(m, l0, ci, 0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0)))
	nG = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	gz = gy
	gA = nG
	gB = ci
cr:
	if ap != 0 {
		goto cs
	}
ct:
	nH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nH)+12)) = gB
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cj == 0 {
		goto cu
	}
	nI = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = nI + 1
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ck) < uint32(nJ) {
		cm = ck
		gD = cj
		goto cv
	}
	cl = ck
cw:
	m.StepsLeft = b - 1
	nK = Fn4905(m, l0, cl, 0)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = cl
	gD = nM
cv:
	nN = 125
	*(*uint8)(unsafe.Add(a, uint32(cm+gD+15))) = uint8(nN)
	nO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(nO)+12)) = cm
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nP&64 != 0 {
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(g)))
	gE = nQ - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = gE
	if gE == 0 {
		hw = g
		goto G
	}
	goto b
be:
	mx = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[67]))))
	my = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[68]))))
	mz = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[69]))))
	mA = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[70]))))
	mB = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))))
	mC = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))))
	mD = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[73]))))
	mE = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
	u = 33
	fB = 8
	o = mx + (my+(mz+(mA+(mB+(mC+(mD+(mE+o*u)*u)*u)*u)*u)*u)*u)*u
	j = j + fB
	I = I - fB
	goto bd
M:
	mL = int32(*(*int8)(unsafe.Add(a, uint32(fI))))
	bO = mL + fH*33
	goto bj
x:
	mK = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	fH = mK + fG*33
	fI = bN + 1
	goto M
N:
	mJ = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	fG = mJ + fF*33
	bN = bM + 1
	goto x
y:
	mI = int32(*(*int8)(unsafe.Add(a, uint32(bL))))
	fF = mI + fE*33
	bM = bL + 1
	goto N
O:
	mH = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	fE = mH + fD*33
	bL = bK + 1
	goto y
z:
	mG = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	fD = mG + fC*33
	bK = bJ + 1
	goto O
bi:
	mF = int32(*(*int8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
	fC = mF + o*33
	bJ = bH - I + 1
	goto z
bf:
	fH = o
	fI = B
	goto M
bg:
	fF = o
	bM = B
	goto N
bh:
	fD = o
	bK = B
	goto O
A:
	goto bV
bl:
	J = 0
	goto A
bW:
	bT = 2
	goto bY
b0:
	bY = bV
	goto b2
b3:
	base.MemoryCopy(m, fY+f0+16, al+c+175, bV)
	goto b4
b5:
	b1 = 2
	goto b7
b8:
	f6 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = f6 + am
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b3) < uint32(ne) {
		f8 = b2
		f9 = f6
		ga = b3
		goto ca
	}
	b4 = b3
	goto b9
cb:
	gb = 16
	base.MemoryCopy(m, f8+f9+gb, g+gb, am)
	goto cc
cd:
	b7 = 2
	goto cf
ch:
	cc = b9
	goto cj
ck:
	base.MemoryCopy(m, gn+gq+16, ao+c+175, b9)
	goto cl
cm:
	cf = 2
	goto co
cp:
	gx = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = gx + ap
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ch) < uint32(nD) {
		gz = cg
		gA = gx
		gB = ch
		goto cr
	}
	ci = ch
	goto cq
cs:
	gC = 16
	base.MemoryCopy(m, gz+gA+gC, gw+gC, ap)
	goto ct
cu:
	cl = 1
	goto cw
cx:
	if N == 0 {
		goto e
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if oa != 6 {
		goto e
	}
	ob = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = 0
	gS = *(*int32)(unsafe.Add(a, uint32(ob)+24))
	if gS == ar {
		h = ar
		goto i
	}
	m.StepsLeft = b - 1
	cw = Fn4402(m, gS, 8487799, 27)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		h = ar
		goto i
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+8)))
	if oc != 6 {
		h = ar
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(cw)))
	od = int32(*(*uint8)(unsafe.Add(a, uint32(O)+4)))
	if od&64 != 0 {
		h = O
		goto i
	}
	oe = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = oe + 1
	h = O
i:
	if h == 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cx == 0 {
		goto cy
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = gT + 2
	of = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cy) < uint32(of) {
		gV = cx
		gW = gT
		gX = cy
		goto cz
	}
	cz = cy
cA:
	m.StepsLeft = b - 1
	og = Fn4905(m, l0, cz, 0)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0)))
	oi = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	gV = gU
	gW = oi
	gX = cz
cz:
	oj = 14917
	*(*uint16)(unsafe.Add(a, uint32(gV+gW)+16)) = uint16(oj)
	ok = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ok)+12)) = gX
	ol = *(*int32)(unsafe.Add(a, uint32(h)+12))
	om = *(*int32)(unsafe.Add(a, uint32(N)))
	on = *(*int32)(unsafe.Add(a, uint32(om)+12))
	gY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(gY)
	as = ol + on + 1
	cA = gY
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = 10
	g0 = base.I32_div_u_s(as, gZ)
	oo = as - g0*gZ | 48
	*(*uint8)(unsafe.Add(a, uint32(cA+c+174))) = uint8(oo)
	at = cA - 1
	if 9 < uint32(as) {
		as = g0
		cA = at
		goto cB
	}
	g1 = 0
	cB = g1 - at
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cC == g1 {
		goto cC
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cD = g2 - at
	op = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cD) < uint32(op) {
		g4 = cC
		g5 = cD
		g6 = g2
		goto cD
	}
	cE = cD
cE:
	m.StepsLeft = b - 1
	oq = Fn4905(m, l0, cE, 0)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	os = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	g4 = g3
	g5 = cE
	g6 = os
cD:
	if cB != 0 {
		goto cF
	}
cG:
	ot = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ot)+12)) = g5
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cF == 0 {
		goto cH
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	cG = g7 + 2
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cG) < uint32(ou) {
		g9 = cF
		ha = g7
		hb = cG
		goto cI
	}
	cH = cG
cJ:
	m.StepsLeft = b - 1
	ov = Fn4905(m, l0, cH, 0)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ox = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	g9 = g8
	ha = ox
	hb = cH
cI:
	oy = 8762
	*(*uint16)(unsafe.Add(a, uint32(g9+ha)+16)) = uint16(oy)
	oz = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(oz)+12)) = hb
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cI != 0 {
		goto cK
	}
	cK = au
cL:
	m.StepsLeft = b - 1
	oB = Fn4905(m, l0, cK, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l0)))
	oD = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	he = hd
	hf = oD
	hg = cK
cM:
	if au != 0 {
		goto cN
	}
cO:
	oE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(oE)+12)) = hg
	cL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cL == 0 {
		goto cP
	}
	oF = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	cM = oF + 1
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cM) < uint32(oG) {
		cO = cM
		hi = cL
		goto cQ
	}
	cN = cM
cR:
	m.StepsLeft = b - 1
	oH = Fn4905(m, l0, cN, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cO = cN
	hi = oJ
cQ:
	oK = 58
	*(*uint8)(unsafe.Add(a, uint32(cO+hi+15))) = uint8(oK)
	oL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(oL)+12)) = cO
	hj = *(*int32)(unsafe.Add(a, uint32(N)))
	av = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cP != 0 {
		goto cS
	}
	cR = av
cT:
	m.StepsLeft = b - 1
	oN = Fn4905(m, l0, cR, 0)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l0)))
	oP = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	hm = hl
	hn = oP
	ho = cR
cU:
	if av != 0 {
		goto cV
	}
cW:
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(oQ)+12)) = ho
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cS == 0 {
		goto cX
	}
	hq = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	cT = hq + 2
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cT) < uint32(oR) {
		hs = cS
		ht = hq
		hu = cT
		goto cY
	}
	cU = cT
cZ:
	m.StepsLeft = b - 1
	oS = Fn4905(m, l0, cU, 0)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0)))
	oU = *(*int32)(unsafe.Add(a, uint32(hr)+12))
	hs = hr
	ht = oU
	hu = cU
cY:
	oV = 15138
	*(*uint16)(unsafe.Add(a, uint32(hs+ht)+16)) = uint16(oV)
	oW = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(oW)+12)) = hu
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if oX&64 != 0 {
		goto b
	}
	oY = *(*int32)(unsafe.Add(a, uint32(h)))
	hv = oY - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = hv
	if hv != 0 {
		goto b
	}
	hw = h
	goto G
bN:
	nR = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[75]))))
	nS = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[76]))))
	nT = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))))
	nU = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))))
	nV = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[79]))))
	nW = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[80]))))
	nX = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))))
	nY = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))))
	v = 33
	gH = 8
	p = nR + (nS+(nT+(nU+(nV+(nW+(nX+(nY+p*v)*v)*v)*v)*v)*v)*v)*v
	k = k + gH
	L = L - gH
	goto bM
P:
	n5 = int32(*(*int8)(unsafe.Add(a, uint32(gO))))
	cu = n5 + gN*33
	goto bS
I:
	n4 = int32(*(*int8)(unsafe.Add(a, uint32(ct))))
	gN = n4 + gM*33
	gO = ct + 1
	goto P
Q:
	n3 = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	gM = n3 + gL*33
	ct = cs + 1
	goto I
J:
	n2 = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	gL = n2 + gK*33
	cs = cr + 1
	goto Q
R:
	n1 = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	gK = n1 + gJ*33
	cr = cq + 1
	goto J
K:
	n0 = int32(*(*int8)(unsafe.Add(a, uint32(cp))))
	gJ = n0 + gI*33
	cq = cp + 1
	goto R
bR:
	nZ = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[82]))))
	gI = nZ + p*33
	cp = cn - L + 1
	goto K
bO:
	gN = p
	gO = C
	goto P
bP:
	gL = p
	cs = C
	goto Q
bQ:
	gJ = p
	cq = C
	goto R
L:
	goto cx
bU:
	N = 0
	goto L
cy:
	cz = 2
	goto cA
cC:
	cE = cB
	goto cE
cF:
	base.MemoryCopy(m, g4+g6+16, at+c+175, cB)
	goto cG
cH:
	cH = 2
	goto cJ
cK:
	hc = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cJ = hc + au
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cJ) < uint32(oA) {
		he = cI
		hf = hc
		hg = cJ
		goto cM
	}
	cK = cJ
	goto cL
cN:
	hh = 16
	base.MemoryCopy(m, he+hf+hh, h+hh, au)
	goto cO
cP:
	cN = 1
	goto cR
cS:
	hk = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = hk + av
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cQ) < uint32(oM) {
		hm = cP
		hn = hk
		ho = cQ
		goto cU
	}
	cR = cQ
	goto cT
cV:
	hp = 16
	base.MemoryCopy(m, hm+hn+hp, hj+hp, av)
	goto cW
cX:
	cU = 2
	goto cZ
bx:
	o0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o0
	hy = 0
	m.StepsLeft = b - 1
	o1 = Fn519(m, hy, hy, 8501223, c - -64)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto b
by:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	hz = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	o3 = *(*int32)(unsafe.Add(a, _consts[65]))
	if hz == o3 {
		goto c0
	}
	Q = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if o9&64 != 0 {
		q = Q
		goto n
	}
	pa = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = pa + 1
	q = Q
n:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cW == 0 {
		goto c1
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	cX = hB + 2
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(cX) < uint32(pb) {
		hD = cW
		hE = hB
		hF = cX
		goto c2
	}
	cY = cX
c3:
	m.StepsLeft = b - 1
	pc = Fn4905(m, l0, cY, 0)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)))
	pe = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hD = hC
	hE = pe
	hF = cY
c2:
	pf = 14917
	*(*uint16)(unsafe.Add(a, uint32(hD+hE)+16)) = uint16(pf)
	pg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pg)+12)) = hF
	ph = *(*int32)(unsafe.Add(a, uint32(q)+12))
	pi = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+12))
	hG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(hG)
	ay = ph + pj + 1
	cZ = hG
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = 10
	hI = base.I32_div_u_s(ay, hH)
	pk = ay - hI*hH | 48
	*(*uint8)(unsafe.Add(a, uint32(cZ+c+174))) = uint8(pk)
	az = cZ - 1
	if 9 < uint32(ay) {
		ay = hI
		cZ = az
		goto c4
	}
	hJ = 0
	c0 = hJ - az
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c1 == hJ {
		goto c5
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = hK - az
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c2) < uint32(pl) {
		hM = c1
		hN = c2
		hO = hK
		goto c6
	}
	c3 = c2
c7:
	m.StepsLeft = b - 1
	pm = Fn4905(m, l0, c3, 0)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)))
	po = *(*int32)(unsafe.Add(a, uint32(hL)+12))
	hM = hL
	hN = c3
	hO = po
c6:
	if c0 != 0 {
		goto c8
	}
c9:
	pp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pp)+12)) = hN
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c4 == 0 {
		goto da
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	c5 = hP + 2
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c5) < uint32(pq) {
		hR = c4
		hS = hP
		hT = c5
		goto db
	}
	c6 = c5
dc:
	m.StepsLeft = b - 1
	pr = Fn4905(m, l0, c6, 0)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	pt = *(*int32)(unsafe.Add(a, uint32(hQ)+12))
	hR = hQ
	hS = pt
	hT = c6
db:
	pu = 8762
	*(*uint16)(unsafe.Add(a, uint32(hR+hS)+16)) = uint16(pu)
	pv = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pv)+12)) = hT
	aA = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c7 != 0 {
		goto dd
	}
	c9 = aA
de:
	m.StepsLeft = b - 1
	px = Fn4905(m, l0, c9, 0)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)))
	pz = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	hW = hV
	hX = pz
	hY = c9
df:
	if aA != 0 {
		goto dg
	}
dh:
	pA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pA)+12)) = hY
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	if da == 0 {
		goto di
	}
	pB = *(*int32)(unsafe.Add(a, uint32(da)+12))
	db = pB + 1
	pC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(db) < uint32(pC) {
		dd = db
		h0 = da
		goto dj
	}
	dc = db
dk:
	m.StepsLeft = b - 1
	pD = Fn4905(m, l0, dc, 0)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	pF = *(*int32)(unsafe.Add(a, uint32(l0)))
	dd = dc
	h0 = pF
dj:
	pG = 58
	*(*uint8)(unsafe.Add(a, uint32(dd+h0+15))) = uint8(pG)
	pH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pH)+12)) = dd
	h1 = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	if de != 0 {
		goto dl
	}
	dg = aB
dm:
	m.StepsLeft = b - 1
	pJ = Fn4905(m, l0, dg, 0)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	pL = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	h4 = h3
	h5 = pL
	h6 = dg
dn:
	if aB != 0 {
		goto do
	}
dp:
	pM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pM)+12)) = h6
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dh == 0 {
		goto dq
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	di = h8 + 2
	pN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(di) < uint32(pN) {
		ia = dh
		ib = h8
		ic = di
		goto dr
	}
	dj = di
ds:
	m.StepsLeft = b - 1
	pO = Fn4905(m, l0, dj, 0)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	pQ = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	ia = h9
	ib = pQ
	ic = dj
dr:
	pR = 15138
	*(*uint16)(unsafe.Add(a, uint32(ia+ib)+16)) = uint16(pR)
	pS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(pS)+12)) = ic
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if pT&64 != 0 {
		goto b
	}
	pU = *(*int32)(unsafe.Add(a, uint32(q)))
	id = pU - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = id
	if id != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, q)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	goto b
c0:
	ax = 0
	hA = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if hA == ax {
		D = ax
		goto j
	}
	m.StepsLeft = b - 1
	cV = Fn4402(m, hA, 8487799, 27)
	a = m.M
	b = m.StepsLeft
	if cV == 0 {
		D = ax
		goto j
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+8)))
	if o4 != 6 {
		D = ax
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(cV)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if o5&64 != 0 {
		D = P
		goto j
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o6 + 1
	D = P
j:
	if D != 0 {
		q = D
		goto n
	}
	m.StepsLeft = b - 1
	z = Fn4852(m)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	o8 = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+38)) = uint8(o8)
	uD = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = uD
	uE = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = uE
	uF = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(z)+30)) = uF
	q = z
	goto n
c1:
	cY = 2
	goto c3
c5:
	c3 = c0
	goto c7
c8:
	base.MemoryCopy(m, hM+hO+16, az+c+175, c0)
	goto c9
da:
	c6 = 2
	goto dc
dd:
	hU = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c8 = hU + aA
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c8) < uint32(pw) {
		hW = c7
		hX = hU
		hY = c8
		goto df
	}
	c9 = c8
	goto de
dg:
	hZ = 16
	base.MemoryCopy(m, hW+hX+hZ, q+hZ, aA)
	goto dh
di:
	dc = 1
	goto dk
dl:
	h2 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	df = h2 + aB
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(df) < uint32(pI) {
		h4 = de
		h5 = h2
		h6 = df
		goto dn
	}
	dg = df
	goto dm
do:
	h7 = 16
	base.MemoryCopy(m, h4+h5+h7, h1+h7, aB)
	goto dp
dq:
	dj = 2
	goto ds
bz:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	pX = *(*int32)(unsafe.Add(a, uint32(R)))
	ie = 1
	*(*int32)(unsafe.Add(a, uint32(R))) = pX + ie
	pY = 11291396
	pZ = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = pZ + ie
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 776
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = R
	ig = *(*int32)(unsafe.Add(a, uint32(R)+16))
	p0 = *(*int32)(unsafe.Add(a, uint32(ig)+232))
	ih = c + 80
	aC = 0
	m.StepsLeft = b - 1
	Fn3107(m, p0, R, ig, ih, aC, aC, aC, aC)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	p2 = 11291396
	p3 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = p3 - 1
	p4 = *(*int32)(unsafe.Add(a, _consts[4]))
	if p4 != 0 {
		goto dt
	}
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if p6 == 7 {
		goto du
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+80)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+16))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qa
	m.StepsLeft = b - 1
	Fn4373(m, 8394449, c+48)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
dv:
	ii = c + 128
	qc = *(*int32)(unsafe.Add(a, _consts[4]))
	if qc != 0 {
		dB = ii
		goto S
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dk == 0 {
		goto dw
	}
	ij = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	dl = ij + 2
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dl) < uint32(qd) {
		il = dl
		im = ij
		in = dk
		goto dx
	}
	dm = dl
dy:
	m.StepsLeft = b - 1
	qe = Fn4905(m, l0, dm, 0)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l0)))
	qg = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	il = dm
	im = qg
	in = ik
dx:
	qh = 15182
	*(*uint16)(unsafe.Add(a, uint32(im+in)+16)) = uint16(qh)
	qi = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(qi)+12)) = il
	dB = ii
S:
	m.StepsLeft = b - 1
	Fn4547(m, dB)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	goto b
du:
	m.StepsLeft = b - 1
	qj = Fn1873(m, l0, c+128)
	a = m.M
	b = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	ql = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+24))
	io = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(io)
	aD = qm
	dn = io
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = 10
	iq = base.I32_div_u_s(aD, ip)
	qn = aD - iq*ip | 48
	*(*uint8)(unsafe.Add(a, uint32(dn+c+174))) = uint8(qn)
	aE = dn - 1
	if 9 < uint32(aD) {
		aD = iq
		dn = aE
		goto dz
	}
	ir = 0
	do = ir - aE
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dp == ir {
		goto dA
	}
	is = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = is - aE
	qo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dq) < uint32(qo) {
		iu = dp
		iv = dq
		iw = is
		goto dB
	}
	dr = dq
dC:
	m.StepsLeft = b - 1
	qp = Fn4905(m, l0, dr, 0)
	a = m.M
	b = m.StepsLeft
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(l0)))
	qr = *(*int32)(unsafe.Add(a, uint32(it)+12))
	iu = it
	iv = dr
	iw = qr
dB:
	if do != 0 {
		goto dD
	}
dE:
	qs = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(qs)+12)) = iv
	ds = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ds == 0 {
		goto dF
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	dt = ix + 2
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dt) < uint32(qt) {
		iz = ds
		iA = ix
		iB = dt
		goto dG
	}
	du = dt
dH:
	m.StepsLeft = b - 1
	qu = Fn4905(m, l0, du, 0)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l0)))
	qw = *(*int32)(unsafe.Add(a, uint32(iy)+12))
	iz = iy
	iA = qw
	iB = du
dG:
	qx = 31546
	*(*uint16)(unsafe.Add(a, uint32(iz+iA)+16)) = uint16(qx)
	qy = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(qy)+12)) = iB
	dv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qz = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	qA = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	iC = 0
	r = qA
	aF = iC
	iD = iC
	dw = qz
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dw != 0 {
		goto dJ
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dx == 0 {
		goto dK
	}
	qN = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	dy = qN + 1
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dy) < uint32(qO) {
		dA = dy
		iK = dx
		goto dL
	}
	dz = dy
dM:
	m.StepsLeft = b - 1
	qP = Fn4905(m, l0, dz, 0)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	qR = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = dz
	iK = qR
dL:
	qS = 125
	*(*uint8)(unsafe.Add(a, uint32(dA+iK+15))) = uint8(qS)
	qT = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(qT)+12)) = dA
	m.StepsLeft = b - 1
	Fn4547(m, c+128)
	a = m.M
	b = m.StepsLeft
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	dB = c + 80
	goto S
dt:
	m.StepsLeft = b - 1
	Fn4547(m, ih)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	goto dv
dw:
	dm = 2
	goto dy
dA:
	dr = do
	goto dC
dD:
	base.MemoryCopy(m, iu+iw+16, aE+c+175, do)
	goto dE
dF:
	du = 2
	goto dH
dJ:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+8)))
	if qB&4 != 0 {
		goto dN
	}
	qC = *(*int32)(unsafe.Add(a, uint32(r)+20))
	qD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	iE = qD
	S = qC
	iF = aF
	iG = r + 24
dO:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if qE != 0 {
		goto dP
	}
dQ:
	r = iG
	aF = iF
	iD = S
	dw = dw - 1
	goto dI
dN:
	iE = aF
	S = iD
	iF = aF + 1
	iG = r + 16
	goto dO
dP:
	if S == 0 {
		goto dR
	}
	qG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	Fn1875(m, l0, S+16, qG)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
dS:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if qI == 10 {
		goto dT
	}
	iJ = r
dU:
	qK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	m.StepsLeft = b - 1
	Fn1870(m, l0, iJ, l2, base.B2i32(1 < uint32(qL)), 0)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn1874(m, l0, iE)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	goto dS
dT:
	iH = *(*int32)(unsafe.Add(a, uint32(r)))
	qJ = *(*int32)(unsafe.Add(a, uint32(iH)))
	if qJ == 1 {
		goto dV
	}
	iI = r
dW:
	iJ = iI
	goto dU
dV:
	iI = iH + 8
	goto dW
dK:
	dz = 1
	goto dM
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	m.StepsLeft = b - 1
	qW = m.T0[iL].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c+128, c+124, l2)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	if qW == 0 {
		goto dX
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if rm&4 != 0 {
		goto dY
	}
	jg = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	rq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	jh = jg + (rq|aO)<<2
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	if ji == -1 {
		goto o
	}
	aP = ji + jg
	rr = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if aO == rr {
		goto d0
	}
d1:
	jh = aP + 12
	goto dZ
T:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if jo == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4827(m, jo)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	goto b
dX:
	iM = c + 175
	qY = *(*int32)(unsafe.Add(a, uint32(e)))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+16))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(q0)+12))
	if aG < 0 {
		goto d2
	}
	q3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(q3)
	iQ = iM
	aI = aG
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = iQ - 1
	iR = 10
	iS = base.I32_div_u_s(aI, iR)
	q4 = aI - iS*iR | 48
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(q4)
	if 9 < uint32(aI) {
		iQ = dE
		aI = iS
		goto d3
	}
	dF = dE
d4:
	aJ = iM - dF
	iT = c + 111
	aK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if aK < 0 {
		goto d5
	}
	q7 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(q7)
	iX = iT
	aM = aK
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = iX - 1
	iY = 10
	iZ = base.I32_div_u_s(aM, iY)
	q8 = aM - iZ*iY | 48
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(q8)
	if 9 < uint32(aM) {
		iX = dI
		aM = iZ
		goto d6
	}
	dJ = dI
d7:
	aN = iT - dJ
	i0 = aN + (aK + aJ) + aG + 9
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dK != 0 {
		goto d8
	}
	dM = i0
d9:
	m.StepsLeft = b - 1
	ra = Fn4905(m, l0, dM, 0)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	rc = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	i3 = dM
	dN = i2
	i4 = rc
ea:
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = i3
	i5 = dN + i4
	rd = 14915
	*(*uint16)(unsafe.Add(a, uint32(i5)+16)) = uint16(rd)
	i6 = i5 + 18
	if aJ != 0 {
		goto eb
	}
ec:
	i7 = i6 + aJ
	re = 8762
	*(*uint16)(unsafe.Add(a, uint32(i7))) = uint16(re)
	i8 = i7 + 2
	rf = *(*int32)(unsafe.Add(a, uint32(e)))
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(rg)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(i9)+12))
	if dO != 0 {
		goto ed
	}
ee:
	ja = i8 + dO
	rh = 14882
	*(*uint16)(unsafe.Add(a, uint32(ja))) = uint16(rh)
	jb = ja + 2
	if aN != 0 {
		goto ef
	}
eg:
	jc = jb + aN
	ri = 31546
	*(*uint16)(unsafe.Add(a, uint32(jc))) = uint16(ri)
	jd = jc + 2
	je = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if je != 0 {
		goto eh
	}
ei:
	rk = *(*int32)(unsafe.Add(a, uint32(c)+124))
	rl = 125
	*(*uint8)(unsafe.Add(a, uint32(jd+rk))) = uint8(rl)
	goto T
d2:
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(iN)
	dC = c + 174
	aH = iN - aG
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = 10
	iP = base.I32_div_u_s(aH, iO)
	q1 = aH - iP*iO | 48
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(q1)
	dD = dC - 1
	if 9 < uint32(aH) {
		dC = dD
		aH = iP
		goto ej
	}
	q2 = 45
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(q2)
	dF = dD
	goto d4
d5:
	iU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+111)) = uint8(iU)
	dG = c + 110
	aL = iU - aK
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = 10
	iW = base.I32_div_u_s(aL, iV)
	q5 = aL - iW*iV | 48
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(q5)
	dH = dG - 1
	if 9 < uint32(aL) {
		dG = dH
		aL = iW
		goto ek
	}
	q6 = 45
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(q6)
	dJ = dH
	goto d7
d8:
	i1 = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	dL = i1 + i0
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dL) < uint32(q9) {
		i3 = dL
		dN = dK
		i4 = i1
		goto ea
	}
	dM = dL
	goto d9
eb:
	base.MemoryCopy(m, i6, dF, aJ)
	goto ec
ed:
	base.MemoryCopy(m, i8, i9+16, dO)
	goto ee
ef:
	base.MemoryCopy(m, jb, dJ, aN)
	goto eg
eh:
	rj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	base.MemoryCopy(m, jd, rj, je)
	goto ei
el:
	if T != 0 {
		goto em
	}
en:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dP == 0 {
		goto eo
	}
	jj = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	dQ = jj + 2
	rt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(dQ) < uint32(rt) {
		jl = dP
		jm = jj
		jn = dQ
		goto ep
	}
	dR = dQ
eq:
	m.StepsLeft = b - 1
	ru = Fn4905(m, l0, dR, 0)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)))
	rw = *(*int32)(unsafe.Add(a, uint32(jk)+12))
	jl = jk
	jm = rw
	jn = dR
ep:
	rx = 15182
	*(*uint16)(unsafe.Add(a, uint32(jl+jm)+16)) = uint16(rx)
	ry = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ry)+12)) = jn
	goto T
p:
	goto el
o:
	T = 0
	goto p
dY:
	rn = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(rn) <= uint32(aO) {
		goto o
	}
	ro = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	jf = ro + aO<<4
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(jf)+8)))
	if rp != 0 {
		T = jf
		goto p
	}
	goto o
d0:
	rs = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if rs == 0 {
		T = aP
		goto p
	}
	goto d1
em:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(T))) = -1
	goto en
eo:
	dR = 2
	goto eq
d:
	if w == 0 {
		goto q
	}
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if tF&64 != 0 {
		goto q
	}
	tG = *(*int32)(unsafe.Add(a, uint32(w)))
	kv = tG - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = kv
	if kv != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn4465(m, w)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
q:
	if aU == 0 {
		goto er
	}
es:
	m.StepsLeft = b - 1
	Fn4463(m, c+144)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if tO&64 != 0 {
		goto U
	}
	tP = *(*int32)(unsafe.Add(a, uint32(s)))
	kx = tP - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = kx
	if kx != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4465(m, s)
	a = m.M
	b = m.StepsLeft
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
U:
	X = *(*int32)(unsafe.Add(a, uint32(c)+80))
	tR = *(*int32)(unsafe.Add(a, uint32(X)))
	ky = tR - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = ky
	if ky == 0 {
		goto et
	}
	tT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if tT&-1008 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4530(m, X)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	goto b
r:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	goto d
C:
	m.StepsLeft = b - 1
	jV = Fn1873(m, l0, e)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	sR = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if sR != 0 {
		goto k
	}
	jW = *(*int32)(unsafe.Add(a, uint32(F)+20))
	sS = *(*int32)(unsafe.Add(a, uint32(jW)+100))
	if sS != 0 {
		goto k
	}
	sT = *(*int32)(unsafe.Add(a, uint32(jW)+56))
	if sT != 253 {
		goto k
	}
	sU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if 1073741823 < uint32(sU) {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	jX = 0
	if jX < dZ {
		goto eu
	}
	jY = jX
ev:
	aX = dZ
	d0 = 0
	d1 = jY
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d1 != 0 {
		goto ex
	}
	if aX != 0 {
		goto ey
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eh == 0 {
		goto ez
	}
	kn = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	ei = kn + 4
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ei) < uint32(tq) {
		kp = eh
		kq = kn
		kr = ei
		goto eA
	}
	ej = ei
eB:
	m.StepsLeft = b - 1
	tr = Fn4905(m, l0, ej, 0)
	a = m.M
	b = m.StepsLeft
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l0)))
	tt = *(*int32)(unsafe.Add(a, uint32(ko)+12))
	kp = ko
	kq = tt
	kr = ej
eA:
	*(*int32)(unsafe.Add(a, uint32(kp+kq)+16)) = 2105227824
	tu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(tu)+12)) = kr
	goto b
D:
	dW = 0
	goto bC
eC:
	s = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if s == 0 {
		goto bH
	}
	rV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aT = *(*int32)(unsafe.Add(a, uint32(rV)+16))
	m.StepsLeft = b - 1
	w = Fn4341(m, c+80, 2)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	rX = *(*int32)(unsafe.Add(a, uint32(s)+24))
	m.StepsLeft = b - 1
	Fn4405(m, c+144, rX, 131, 0)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	r0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aU = rZ
	A = r0
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aU == 0 {
		goto d
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if r1&4 != 0 {
		goto eE
	}
	jy = A + 24
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if r2 != 12 {
		V = A
		dX = jy
		goto V
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(A)))
	V = r3
	dX = jy
V:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if dY == 0 {
		goto c
	}
	if dY == 10 {
		goto eF
	}
	aV = V
	jA = dY
eG:
	if jA&255 != 6 {
		goto eH
	}
eI:
	r8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	d = 0
	t = r8
eJ:
	m.StepsLeft = b - 1
	sa = Fn1876(m, c+144, w, t, t, c+80)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	if sa == 0 {
		goto eK
	}
	se = *(*int32)(unsafe.Add(a, _consts[4]))
	if se != 0 {
		goto eL
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	jF = 16
	sh = *(*int32)(unsafe.Add(a, uint32(jE)+12))
	jG = t + jF
	si = *(*int32)(unsafe.Add(a, uint32(t)+12))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	m.StepsLeft = b - 1
	l = Fn4663(m, jE+jF, sh, jG, si, base.B2i32(sj == 1))
	a = m.M
	b = m.StepsLeft
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sl = Fn1876(m, c+144, w, l, t, c+80)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	if sl == 0 {
		goto eM
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if jK&64 != 0 {
		goto s
	}
	ss = *(*int32)(unsafe.Add(a, uint32(l)))
	jL = ss - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = jL
	if jL != 0 {
		goto s
	}
	if jK&128 != 0 {
		goto eN
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
s:
	su = *(*int32)(unsafe.Add(a, _consts[4]))
	if su != 0 {
		goto eO
	}
	jN = 1
	sx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	m.StepsLeft = b - 1
	n = Fn4663(m, 8566969, jN, jG, sx, base.B2i32(sy == jN))
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sA = Fn1876(m, c+144, w, n, t, c+80)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	if sA == 0 {
		goto eP
	}
	jR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if jR&64 != 0 {
		goto t
	}
	sH = *(*int32)(unsafe.Add(a, uint32(n)))
	jS = sH - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = jS
	if jS != 0 {
		goto t
	}
	if jR&128 != 0 {
		goto eQ
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
t:
	sJ = *(*int32)(unsafe.Add(a, _consts[4]))
	if sJ != 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8399856, c)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sN&64 != 0 {
		goto c
	}
	sO = *(*int32)(unsafe.Add(a, uint32(d)))
	jU = sO - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jU
	if jU != 0 {
		goto c
	}
eS:
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
c:
	aU = aU - 1
	A = dX
	goto eD
eT:
	if jx == 7 {
		goto eC
	}
	m.StepsLeft = b - 1
	Fn4547(m, c+144)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	rR = *(*int32)(unsafe.Add(a, uint32(E)+16))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = rS
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8476025, c+32)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto bF
bD:
	rO = *(*int32)(unsafe.Add(a, _consts[4]))
	if rO == 0 {
		goto eT
	}
	goto bE
eE:
	V = A
	dX = A + 16
	goto V
eU:
	m.StepsLeft = b - 1
	jB = Fn4570(m, aV)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	d = jB
	t = jB
	goto eJ
eF:
	jz = *(*int32)(unsafe.Add(a, uint32(V)))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(jz)+16)))
	aV = jz + 8
	jA = r4
	goto eG
eH:
	r5 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r5
	m.StepsLeft = b - 1
	Fn6150(m, 0, 2, 8476025, c+16)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if r7 != 6 {
		goto eU
	}
	goto eI
eK:
	if d == 0 {
		goto c
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sc&64 != 0 {
		goto c
	}
	sd = *(*int32)(unsafe.Add(a, uint32(d)))
	jC = sd - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jC
	if jC == 0 {
		goto eS
	}
	goto c
eL:
	if d == 0 {
		goto d
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sf&64 != 0 {
		goto d
	}
	sg = *(*int32)(unsafe.Add(a, uint32(d)))
	jD = sg - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jD
	if jD != 0 {
		goto d
	}
	goto r
eM:
	if d == 0 {
		goto u
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sn&64 != 0 {
		goto u
	}
	so = *(*int32)(unsafe.Add(a, uint32(d)))
	jH = so - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jH
	if jH != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
u:
	jI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if jI&64 != 0 {
		goto c
	}
	sq = *(*int32)(unsafe.Add(a, uint32(l)))
	jJ = sq - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = jJ
	if jJ != 0 {
		goto c
	}
	if jI&128 != 0 {
		goto eV
	}
	m.StepsLeft = b - 1
	Fn4827(m, l)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	goto c
eV:
	m.StepsLeft = b - 1
	Fn6405(m, l)
	a = m.M
	b = m.StepsLeft
	goto c
eN:
	m.StepsLeft = b - 1
	Fn6405(m, l)
	a = m.M
	b = m.StepsLeft
	goto s
eO:
	if d == 0 {
		goto d
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sv&64 != 0 {
		goto d
	}
	sw = *(*int32)(unsafe.Add(a, uint32(d)))
	jM = sw - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jM
	if jM == 0 {
		goto r
	}
	goto d
eP:
	if d == 0 {
		goto v
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sC&64 != 0 {
		goto v
	}
	sD = *(*int32)(unsafe.Add(a, uint32(d)))
	jO = sD - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jO
	if jO != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4827(m, d)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
v:
	jP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if jP&64 != 0 {
		goto c
	}
	sF = *(*int32)(unsafe.Add(a, uint32(n)))
	jQ = sF - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = jQ
	if jQ != 0 {
		goto c
	}
	if jP&128 != 0 {
		goto eW
	}
	m.StepsLeft = b - 1
	Fn4827(m, n)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	goto c
eW:
	m.StepsLeft = b - 1
	Fn6405(m, n)
	a = m.M
	b = m.StepsLeft
	goto c
eQ:
	m.StepsLeft = b - 1
	Fn6405(m, n)
	a = m.M
	b = m.StepsLeft
	goto t
eR:
	if d == 0 {
		goto d
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if sK&64 != 0 {
		goto d
	}
	sL = *(*int32)(unsafe.Add(a, uint32(d)))
	jT = sL - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jT
	if jT == 0 {
		goto r
	}
	goto d
k:
	m.StepsLeft = b - 1
	i = Fn4341(m, e, 2)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ks&32 != 0 {
		goto eX
	}
	if i == 11295496 {
		goto eY
	}
	ty = *(*int32)(unsafe.Add(a, uint32(i)+24))
	kt = ty
eZ:
	a0 = kt
W:
	tz = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1872(m, l0, e, i, a0-jV&base.B2i32(a0 != 0), jV, l2, base.B2i32(1 < uint32(tz)))
	a = m.M
	b = m.StepsLeft
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if tB&64 != 0 {
		goto b
	}
	tC = *(*int32)(unsafe.Add(a, uint32(i)))
	ku = tC - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ku
	if ku != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4465(m, i)
	a = m.M
	b = m.StepsLeft
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	goto b
eu:
	jY = dZ
	goto ev
ex:
	sV = *(*int32)(unsafe.Add(a, uint32(aW)+184))
	jZ = *(*int32)(unsafe.Add(a, uint32(sV+d0)))
	if jZ != 0 {
		goto e0
	}
	j1 = -1
e1:
	aX = aX + j1
	d0 = d0 + 4
	d1 = d1 - 1
	goto ew
e0:
	sW = *(*int32)(unsafe.Add(a, uint32(jZ)))
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(F+sW)+8)))
	if sX != 0 {
		goto e2
	}
	j0 = -1
e3:
	j1 = j0
	goto e1
e2:
	j0 = 0
	goto e3
ey:
	j2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+175)) = uint8(j2)
	aY = aX
	d2 = j2
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = 10
	j4 = base.I32_div_u_s(aY, j3)
	sY = aY - j4*j3 | 48
	*(*uint8)(unsafe.Add(a, uint32(d2+c+174))) = uint8(sY)
	aZ = d2 - 1
	if 9 < uint32(aY) {
		aY = j4
		d2 = aZ
		goto e4
	}
	j5 = 0
	d3 = j5 - aZ
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d4 == j5 {
		goto e5
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	d5 = j6 - aZ
	sZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d5) < uint32(sZ) {
		j8 = d4
		j9 = j6
		ka = d5
		goto e6
	}
	d6 = d5
e7:
	m.StepsLeft = b - 1
	s0 = Fn4905(m, l0, d6, 0)
	a = m.M
	b = m.StepsLeft
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	s2 = *(*int32)(unsafe.Add(a, uint32(j7)+12))
	j8 = j7
	j9 = s2
	ka = d6
e6:
	if d3 != 0 {
		goto e8
	}
e9:
	s3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s3)+12)) = ka
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d7 == 0 {
		goto fa
	}
	kb = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d8 = kb + 2
	s4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d8) < uint32(s4) {
		kd = d7
		ke = kb
		kf = d8
		goto fb
	}
	d9 = d8
fc:
	m.StepsLeft = b - 1
	s5 = Fn4905(m, l0, d9, 0)
	a = m.M
	b = m.StepsLeft
	s6 = m.ExcPending
	if s6 != 0 {
		goto a
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l0)))
	s7 = *(*int32)(unsafe.Add(a, uint32(kc)+12))
	kd = kc
	ke = s7
	kf = d9
fb:
	s8 = 31546
	*(*uint16)(unsafe.Add(a, uint32(kd+ke)+16)) = uint16(s8)
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(s9)+12)) = kf
	kg = 0
	ea = kg
	eb = kg
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ta = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if ea < ta {
		goto fe
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ed == 0 {
		goto ff
	}
	tj = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	ee = tj + 1
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ee) < uint32(tk) {
		eg = ee
		km = ed
		goto fg
	}
	ef = ee
fh:
	m.StepsLeft = b - 1
	tl = Fn4905(m, l0, ef, 0)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	tn = *(*int32)(unsafe.Add(a, uint32(l0)))
	eg = ef
	km = tn
fg:
	to = 125
	*(*uint8)(unsafe.Add(a, uint32(eg+km+15))) = uint8(to)
	tp = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(tp)+12)) = eg
	goto b
e5:
	d6 = d3
	goto e7
e8:
	base.MemoryCopy(m, j8+j9+16, aZ+c+175, d3)
	goto e9
fa:
	d9 = 2
	goto fc
fe:
	tb = *(*int32)(unsafe.Add(a, uint32(aW)+184))
	ec = *(*int32)(unsafe.Add(a, uint32(tb+eb)))
	if ec == 0 {
		goto X
	}
	tc = *(*int32)(unsafe.Add(a, uint32(ec)))
	W = F + tc
	td = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if td == 0 {
		goto X
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	te = *(*int32)(unsafe.Add(a, uint32(kh)+12))
	m.StepsLeft = b - 1
	Fn1875(m, l0, kh+16, te)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if tg == 10 {
		goto fi
	}
	kk = W
fj:
	kl = 0
	m.StepsLeft = b - 1
	Fn1870(m, l0, kk, l2, kl, kl)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
X:
	ea = ea + 1
	eb = eb + 4
	goto fd
fi:
	ki = *(*int32)(unsafe.Add(a, uint32(W)))
	th = *(*int32)(unsafe.Add(a, uint32(ki)))
	if th == 1 {
		goto fk
	}
	kj = W
fl:
	kk = kj
	goto fj
fk:
	kj = ki + 8
	goto fl
ff:
	ef = 1
	goto fh
ez:
	ej = 4
	goto eB
eX:
	m.StepsLeft = b - 1
	ek = Fn4428(m, i)
	a = m.M
	b = m.StepsLeft
	tw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ek != tw {
		kt = ek
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ks & -33
	a0 = ek
	goto W
eY:
	m.StepsLeft = b - 1
	tx = Fn4428(m, 11295496)
	a = m.M
	b = m.StepsLeft
	a0 = tx
	goto W
er:
	kw = c + 80
	m.StepsLeft = b - 1
	tI = Fn1873(m, l0, kw)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	tK = *(*int32)(unsafe.Add(a, uint32(c)+168))
	tL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	m.StepsLeft = b - 1
	Fn1872(m, l0, kw, c+144, tK, 0, l2, base.B2i32(1 < uint32(tL)))
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	goto es
et:
	m.StepsLeft = b - 1
	Fn4270(m, X)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	goto b
bI:
	en = 2
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn4270(m, Y)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	goto b
a4:
	ab = 0
	goto a7
a8:
	kQ = *(*int32)(unsafe.Add(a, uint32(er)+12))
	es = kQ + kP
	uf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(es) < uint32(uf) {
		eu = er
		kS = kQ
		kT = es
		goto ba
	}
	et = es
	goto a9
bb:
	base.MemoryCopy(m, kV, c+144, ab)
	goto bc
a1:
	ex = 2
	goto a3
aY:
	eA = 4
	goto a0
aV:
	eD = 4
	goto aX
}
func Fn1872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	ay = Fn4905(m, l0, q, 0)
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
	aD = Fn4905(m, l0, t, 0)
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
	Fn1875(m, l0, d+16, B)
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
	aW = Fn1871(m, l5, l1, l6)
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
	aZ = Fn4905(m, l0, G, 0)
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
	a7 = Fn4905(m, l0, J, 0)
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
	Fn1874(m, l0, w)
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
	z = 8487799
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
	Fn1870(m, l0, D, l5, l6, 0)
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
func Fn2504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var kR, fG, kS, kT, Z, kU, bV, kV, j, fH, fI, kW, kX, kY, bW, bX int32
	var fJ, kZ, k0, fK, fL, fM, k1, fN, k2, fO, fP, w, fQ, an, k3, fR int32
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
	*(*int32)(unsafe.Add(a, _consts[86])) = c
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
	jI = Fn2506(m, aO, 19)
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
	bf = Fn2267(m, aN+1)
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
	e7 = 10151280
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
	*(*int32)(unsafe.Add(a, _consts[87])) = bM
	bb = i
q:
	m.G0 = d + 32
	m.StepsLeft = b
	return bb
az:
	bb = 2
	goto q
br:
	jo = *(*int32)(unsafe.Add(a, _consts[88]))
	m.StepsLeft = b - 1
	cX = Fn2283(m, jo)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	if cX == 0 {
		goto az
	}
	jq = *(*int32)(unsafe.Add(a, _consts[88]))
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
	eE = Fn2506(m, l2, 19)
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
	eN = Fn2506(m, bG, 19)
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
	c7 = bO*24 + 10149824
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
	iZ = Fn2521(m, l1, c, qe)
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
	i2 = Fn2506(m, i1, 22)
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
	iR = Fn2506(m, en, 20)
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
	iE = Fn2506(m, aC, 24)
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
	h8 = Fn2518(m, 10151392, c, o3)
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
	Fn2500(m, L, o5)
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
	F = 10151392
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
	me = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[89]))))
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
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[90]))))
	if mf == 255 {
		goto t
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[90]))))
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
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(n&gi)+uint32(_consts[91]))))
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
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+uint32(_consts[90]))))
	if l8 == 255 {
		goto Y
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+1)))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l9)+uint32(_consts[90]))))
	if ma != 255 {
		aa = bt
		goto W
	}
Y:
	m.StepsLeft = b - 1
	gl = Fn2506(m, aa, 19)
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
	al = 10150472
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
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l&fD)+uint32(_consts[91]))))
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
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[90]))))
	if kP == 255 {
		goto ab
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+uint32(_consts[90]))))
	if kR != 255 {
		r = bo
		goto Z
	}
ab:
	m.StepsLeft = b - 1
	fG = Fn2506(m, r, 19)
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
	kA = Fn2509(m, fo, aS, da, kz, 10150864, 2, 0)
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
	jQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[92])))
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
	jO = *(*int32)(unsafe.Add(a, uint32(jN<<2)+uint32(_consts[93])))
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
	jP = *(*int32)(unsafe.Add(a, uint32(bS<<(uint(fc)%32))+uint32(_consts[94])))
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
	j3 = Fn2507(m, c, j1, j2-S)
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
	Fn2494(m, c, j5, S, j6-S)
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
	R = 10151296
	goto aU
dw:
	jR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[95])))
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
		R = aP + 10151312
		goto aU
	}
	goto dx
dE:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+jR))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(jS)+uint32(_consts[96]))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(S+aQ))))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+uint32(_consts[96]))))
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
	fg = Fn2506(m, aR, 20)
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
	Fn2499(m, c)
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
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(k&fu)+uint32(_consts[91]))))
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
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(kt)+uint32(_consts[90]))))
	if ku == 255 {
		goto af
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(kv)+uint32(_consts[90]))))
	if kw != 255 {
		aS = bm
		goto ac
	}
af:
	m.StepsLeft = b - 1
	fx = Fn2506(m, aS, 19)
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
	bX = r - aT
	fJ = kY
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
	fM = Fn2507(m, G, Z, bX+1)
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
	lq = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	*(*uint8)(unsafe.Add(a, uint32(dw)+2)) = uint8(lq)
	lr = int32(*(*uint16)(unsafe.Add(a, _consts[98])))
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
	kW = Fn2509(m, aT, r, G, Z, 10150864, bV, 0)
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
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+uint32(_consts[99]))))
	if bV&k0 != 0 {
		goto ea
	}
	fK = bX
eb:
	fL = bW + 1
	bW = fL
	bX = fK
	fJ = fL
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
	lh = Fn2492(m, G, Z, 8561808, 6)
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
	lj = Fn2492(m, G, Z, bq, fW)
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
	lm = Fn2492(m, G, Z, j+13, 3)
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
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ew-jm*jl))+uint32(_consts[100]))))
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
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[99]))))
	if bV&lw != 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	lB = Fn2493(m, G, Z, bZ)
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
	lu = Fn2493(m, G, Z, 43)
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
	f2 = *(*int32)(unsafe.Add(a, uint32(bZ<<(uint(f1)%32))+uint32(_consts[101])))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(lx)
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(ly)
	m.StepsLeft = b - 1
	lz = Fn2492(m, G, Z, j+13, 3)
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
	f6 = Fn2509(m, b0, aa, f5, lF, 10150864, 1, f4)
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
	lH = Fn2510(m, c, f5)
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
	f9 = Fn2509(m, b0, aa, f8, lJ, 10150864, 1, f7)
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
	lO = Fn2492(m, f8, lN, 8563673, 3)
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
	gb = Fn2510(m, c, d+12)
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
	nc = Fn2506(m, I, 22)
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
	gY = Fn2268(m, h, dR)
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
	nh = Fn2270(m, h)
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
	mE = Fn2511(m, c, gD, D-gD)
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
	mk = Fn2506(m, D, 22)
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
	mm = Fn2511(m, c, gr, D-gr)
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
	gy = Fn2511(m, c, dC, dC^-1+dB)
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
	gB = Fn2506(m, H, 22)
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
	mG = Fn2511(m, c, dH, dH^-1+dG)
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
	dK = Fn2267(m, gF)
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
	og = Fn2270(m, d2)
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
	n5 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[101])))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5))))
	*(*uint8)(unsafe.Add(a, uint32(bw)+1)) = uint8(n6)
	*(*int32)(unsafe.Add(a, uint32(f)+1028)) = bw + 3
	n7 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[101])))
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(n7)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bw)+2)) = uint8(n8)
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+1024))
	m.StepsLeft = b - 1
	oa = Fn2506(m, n9, 19)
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
	ha = Fn2268(m, h, d1)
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
	n2 = Fn2270(m, h)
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
	nT = Fn2517(m, c, h, cr-h)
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
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(o&gP)+uint32(_consts[91]))))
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
	gS = Fn2268(m, h, dP)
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
	m4 = Fn2270(m, h)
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
	mY = Fn2506(m, I, 19)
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
	ce = Fn2267(m, dP)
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
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[99]))))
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
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+uint32(_consts[90]))))
	if nz == 255 {
		goto bj
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+uint32(_consts[90]))))
	if nA != 255 {
		goto fv
	}
bj:
	m.StepsLeft = b - 1
	nB = Fn2506(m, I, 19)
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
	gV = Fn2268(m, h, dQ)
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
	m9 = Fn2270(m, h)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	goto e
fw:
	m.StepsLeft = b - 1
	ch = Fn2267(m, dQ)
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
	ck = Fn2267(m, dR)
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
	gZ = Fn2268(m, h, dT)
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
	nn = Fn2270(m, h)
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
	cm = Fn2267(m, dT)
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
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[91]))))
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
	g7 = Fn2268(m, h, dY)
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
	nN = Fn2270(m, h)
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
	co = Fn2267(m, dW)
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
	g2 = Fn2268(m, h, dW)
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
	nx = Fn2270(m, h)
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
	av = Fn2522(m, c, I, e, h, f+1028, f+1032, f+1036, dI)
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
	ac = Fn2522(m, c, I, e, h, f+1028, f+1032, f+1036, dI)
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
	nI = Fn2506(m, I, 19)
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
	cq = Fn2267(m, dY)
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
	nR = Fn2512(m, dZ, cr)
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
	nV = Fn2270(m, h)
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
	ct = Fn2267(m, d1)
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
	oe = Fn2512(m, cu, bx)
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
	ok = Fn2512(m, cv, by)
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
	op = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[101])))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	*(*uint8)(unsafe.Add(a, uint32(a2+hw))) = uint8(oq)
	or = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[101])))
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
	hC = Fn2506(m, aA, 22)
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
	hE = Fn2511(m, c, 8593637, 0)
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
	*(*int32)(unsafe.Add(a, _consts[87])) = bM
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
	hN = Fn2506(m, Y, 28)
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
	hP = Fn2513(m, Y, s, L, hO, P)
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
	d6 = 8399409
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
	Fn2500(m, L, oL)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto p
fP:
	m.StepsLeft = b - 1
	Fn2500(m, L, hO)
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
	hZ = Fn2514(m, bP, L, oQ)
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
	h7 = Fn2517(m, c, cC, a6)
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
	hX = Fn2506(m, cA, 22)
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
	a7 = 10151392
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
	ib = Fn2514(m, bP, L, pa)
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
	ic = Fn2519(m, l1, c)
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
	id = Fn2518(m, db, G, pd)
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
	Fn2490(m, da, ph)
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
	h9 = Fn2506(m, cD, 22)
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
	Fn2490(m, G, pj)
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
	ik = Fn2506(m, bz, 27)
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
	Fn2499(m, c)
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
	Fn2490(m, G, pf)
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
	iw = Fn2506(m, aB, 26)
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
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py)+uint32(_consts[102]))))
	io = pz + a9*10
	if uint32(io) < 65536 {
		a9 = io
		cK = cK + 1
		goto gb
	}
	m.StepsLeft = b - 1
	ip = Fn2506(m, aB, 25)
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
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ir<<4)+uint32(_consts[103]))))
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
	iD = Fn2513(m, aC, p, L, pM, J)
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
	iz = Fn2513(m, aC, p, L, pD, J)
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
	iH = Fn2506(m, Q, 23)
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
	iI = Fn2509(m, N, el, c9, pQ, 10150864, 32, 0)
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
	iK = Fn2509(m, O, bA, c8, pT, 10150864, 32, 0)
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
	iO = Fn2506(m, Q, 24)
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
	iS = Fn2506(m, bB, 20)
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
	iV = Fn2518(m, e3, c9, p5)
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
	iW = Fn2518(m, e1, c8, p7)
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
	iX = Fn2514(m, bP, L, p9)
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
	iT = Fn2506(m, bC, 22)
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
	i3 = Fn2518(m, e3, c9, qi)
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
	i4 = Fn2518(m, e1, c8, qk)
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
	i5 = Fn2514(m, bP, L, qm)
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
	i6 = Fn2519(m, l1, c)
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
	i7 = Fn2518(m, db, G, qs)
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
	Fn2490(m, da, qw)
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
	Fn2490(m, G, qy)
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
	Fn2490(m, G, qu)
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
	jc = Fn2506(m, bD, 20)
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
	jh = Fn2506(m, es, 21)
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
	jd = Fn2521(m, l1, c, qO)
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
	je = Fn2519(m, l1, c)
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
	jf = Fn2518(m, db, G, qR)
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
	Fn2502(m, c)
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
func Fn3346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, t, h, u, v, d, w, x, i, y, z, A, B, n, C, e int32
	var j, D, o, f, E, F, p, G, H, I, g, k, J, q, K, L int32
	var l, N, r, O, s, P, Q, R int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if u == 12 {
		goto e
	}
	d = h
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if w == 0 {
		g = d
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if x == 10 {
		goto g
	}
	e = d
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if o&65280 != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H&-1008 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4530(m, f)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if N == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	s = O - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn4546(m, P)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b
	return R + 28
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	d = v
	goto f
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if q&65280 == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if y != 0 {
		goto l
	}
	n = i + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if C == 0 {
		g = n
		goto c
	}
	e = n
	goto h
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	Fn3175(m, d, c, 1, int32(uint32(A)>>31))
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	goto j
k:
	m.StepsLeft = b - 1
	Fn4546(m, f)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5249(m *base.Module, l0 int32) int32 {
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
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(y)+uint32(_consts[104]))))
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
	kp = int32(*(*int8)(unsafe.Add(a, uint32(gN)+uint32(_consts[105]))))
	m.StepsLeft = c - 1
	Fn5254(m, kp, ce)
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
	gy = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[106]))))
	kl = int32(*(*int8)(unsafe.Add(a, uint32(gy)+uint32(_consts[107]))))
	dH = gx + kl
	if 26 < uint32(dH) {
		goto ax
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[108]))))
	if km != gx&255 {
		goto ax
	}
	gz = dH + 10414624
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 10215564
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
	W = Fn6404(m, an*17+15)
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
	Fn6405(m, z)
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
	al = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[109]))))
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
	jz = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[110]))))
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
	jx = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[111]))))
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
	jy = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[108]))))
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
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[112]))))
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
	if jp != 3037 {
		goto I
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if jq != 3038 {
		goto I
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jr != 3039 {
		goto I
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if js != 3040 {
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
	Fn4827(m, jv)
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
	kK = Fn286(m, d, 0)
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
	ee = 8559432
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
	hw = Fn6377(m, d, 0, 10)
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
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cQ&255)+uint32(_consts[113]))))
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
	au = Fn4873(m, at&-8+24)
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
	ad = Fn4884(m, ac&-8+24)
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
	e8 = Fn5248(m, b, 4, 1)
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
	c7 = Fn5248(m, b, 4, 1)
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
	eV = Fn5248(m, b, 3, 1)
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
	h4 = Fn5248(m, b, 2, 1)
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
	fJ = Fn5248(m, b, 4, 1)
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
	dn = Fn5248(m, b, 4, 1)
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
	fu = Fn5248(m, b, 3, 1)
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
	iJ = Fn5248(m, b, 2, 1)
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
	if gs == 3042 {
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
	if jI&1&base.B2i32(gk == 3041) != 0 {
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
	gz = gy + 10414762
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
	Fn5254(m, gY, cp+3424)
	a = m.M
	c = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto d
	}
	goto bu
fQ:
	ks = int32(*(*int8)(unsafe.Add(a, uint32(co)+uint32(_consts[111]))))
	gY = ks
	goto fR
bw:
	ku = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	kv = int32(*(*int8)(unsafe.Add(a, uint32(ku)+uint32(_consts[105]))))
	m.StepsLeft = c - 1
	Fn5254(m, kv, dJ)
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
	Fn6405(m, cn)
	a = m.M
	c = m.StepsLeft
	goto by
}
func Fn6213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn6214(m, l3+16, f4, l2)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f5 == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn6214(m, l3+32, f5, l2)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if f6 == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn6214(m, l3+48, f6, l2)
	a = m.M
	b = m.StepsLeft
	f7 = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if f7 == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn6214(m, l3 - -64, f7, l2)
	a = m.M
	b = m.StepsLeft
	f8 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if f8 == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn6214(m, l3+80, f8, l2)
	a = m.M
	b = m.StepsLeft
	f9 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if f9 == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn6214(m, l3+96, f9, l2)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if ga == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn6214(m, l3+112, ga, l2)
	a = m.M
	b = m.StepsLeft
	gb = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if gb == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn6214(m, l3+128, gb, l2)
	a = m.M
	b = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if gc == 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn6214(m, l3+144, gc, l2)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = 61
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
	Fn6358(m, c+496, kZ, l0)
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
	Fn6358(m, c+496, k1, l0)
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
	Fn6358(m, c+496, k3, l0)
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
	Fn6358(m, c+496, k5, l0)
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
	aX = 8395435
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
	Fn6417(m, c+240, lF, lE, 0, 4612530443357519872)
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
	Fn6409(m, c+96, I, z, bW, bV)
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
	Fn6409(m, bD, pS, pT, bW, bV^int64(-9223372036854775807-1))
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
	om = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[114]))))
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
	Fn6409(m, bI, cM, a2, p0, p1^int64(-9223372036854775807-1))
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
	Fn6417(m, c, p4, p5, v, 4612530443357519872)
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
	Fn6358(m, c+7872, kP, l0)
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
	Fn6358(m, c+7872, kR, l0)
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
	Fn6358(m, c+7872, kT, l0)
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
	Fn6358(m, c+7872, kV, l0)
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
	Fn6358(m, c+7872, j2, l0)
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
	Fn6358(m, 8566883, 1, l0)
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
	Fn6215(m, l0, 48, eA+j0, j0, 0)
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
	Fn6358(m, ef, F-ef, l0)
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
	aX = 8395435
	goto f
g:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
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
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b2*58+gr)+uint32(_consts[115]))))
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
	Fn6358(m, h, bY, l0)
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
	Fn6214(m, c+416, aG, l2)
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
	he = 8395446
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
	Fn6409(m, c+336, ll, lm, ll, lm)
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
	Fn6409(m, bk, cI, bU, pq, pr^int64(-9223372036854775807-1))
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
	Fn6417(m, c+272, pu, pv, u, 4619810130798575616)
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
	Fn6358(m, c+7872, jt, l0)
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
	Fn6358(m, c+7872, jv, l0)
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
	Fn6358(m, 8566883, 1, l0)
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
	Fn6215(m, l0, 48, cw+jS, jS, 0)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	goto x
k:
	m.StepsLeft = b - 1
	Fn6215(m, l0, 32, d, at, g^8192)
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
	Fn6215(m, l0, 32, d, L, g)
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
	Fn6215(m, l0, 32, d, gY, g)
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
	gW = Fn6379(m, aH, 0, df)
	a = m.M
	b = m.StepsLeft
	if gW != 0 {
		goto fz
	}
	b8 = df
fA:
	dg = b8 + aH
	dh = 0
	gX = 8395435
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
	gU = 8569567
fC:
	aH = gU
	goto an
c1:
	gO = *(*int32)(unsafe.Add(a, _consts[56]))
	gP = *(*int32)(unsafe.Add(a, _consts[116]))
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
	mw = int32(*(*uint16)(unsafe.Add(a, uint32(gS<<1)+uint32(_consts[117]))))
	mx = *(*int32)(unsafe.Add(a, uint32(gR)+20))
	m.StepsLeft = b - 1
	my = Fn6301(m, mw+10453308, mx)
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
	gH = 8395435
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
	gD = 8395435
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
	gA = 8395435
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
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fc)&15)+uint32(_consts[114]))))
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
	ac = int32(uint32(c8)>>4) + 8395435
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
	ba = 8395435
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
	ba = 8395435
	goto v
fO:
	a9 = 1
	aZ = cD
	ba = 8395436
	goto v
fP:
	gH = 8395437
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
	gQ = 28076628
	*(*int32)(unsafe.Add(a, _consts[116])) = gQ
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
	g0 = *(*int32)(unsafe.Add(a, _consts[116]))
	if g0 != 0 {
		goto ga
	}
	g1 = 28076628
	*(*int32)(unsafe.Add(a, _consts[116])) = g1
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
	*(*int32)(unsafe.Add(a, _consts[56])) = 25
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
	g7 = *(*int32)(unsafe.Add(a, _consts[116]))
	if g7 != 0 {
		goto gi
	}
	g8 = 28076628
	*(*int32)(unsafe.Add(a, _consts[116])) = g8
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
	*(*int32)(unsafe.Add(a, _consts[56])) = 25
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
	Fn6358(m, s, dr, l0)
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
	aK = 8395445
	o = cF ^ int64(-9223372036854775807-1)
	ca = 0
	goto ab
du:
	ae = 1
	aK = 8395448
	o = cF
	ca = 0
	goto ab
dv:
	he = 8395451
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
	Fn6358(m, c+7872, hn, l0)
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
	Fn6358(m, aK, ae, l0)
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
	Fn6358(m, c+7872, hu, l0)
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
	Fn6358(m, c+7872, 256, l0)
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
	hq = 8536348
gT:
	if hp != 0 {
		goto gU
	}
	hr = 8538843
gV:
	if hk|hl != 0 {
		goto gW
	}
	hs = hr
gX:
	m.StepsLeft = b - 1
	Fn6358(m, hs, 3, l0)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto gG
gS:
	hq = 8459588
	goto gT
gU:
	hr = 8474610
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
	Fn6358(m, c+7872, 256, l0)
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
	ng = Fn6410(m, t, o, lk, lk)
	a = m.M
	b = m.StepsLeft
	if ng != 0 {
		m.StepsLeft = b - 1
		Fn6417(m, af, t, o, 0, 4645181540655955968)
		a = m.M
		b = m.StepsLeft
		pi = *(*int64)(unsafe.Add(a, uint32(af)))
		pj = *(*int64)(unsafe.Add(a, uint32(af)+8))
		m.StepsLeft = b - 1
		Fn6322(m, af+16, pi, pj, bf)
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
	Fn6417(m, c+320, I, z, 0, 4619285842798575616)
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
	Fn6420(m, bj, base.I64_extend_i32_u(aw), 0, 112-(hO^31))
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
	Fn6409(m, c+256, W, J, lB, fn)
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
	Fn6358(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto h3
eT:
	m.StepsLeft = b - 1
	Fn6358(m, aK, ae, l0)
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
	Fn6358(m, c+7872, 256, l0)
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
	Fn6358(m, aR, aq-aR, l0)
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
	Fn6358(m, et, jQ, l0)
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
	Fn6358(m, aS, 1, l0)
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
	Fn6358(m, aT, jY, l0)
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
	Fn6358(m, c+7872, 256, l0)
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
	Fn6417(m, c+224, lJ, lI, ao, ap)
	a = m.M
	b = m.StepsLeft
	py = *(*int64)(unsafe.Add(a, uint32(c)+224))
	pz = *(*int64)(unsafe.Add(a, uint32(c)+232))
	m.StepsLeft = b - 1
	Fn6417(m, c+208, py, pz, ao, ap)
	a = m.M
	b = m.StepsLeft
	pA = *(*int64)(unsafe.Add(a, uint32(c)+208))
	pB = *(*int64)(unsafe.Add(a, uint32(c)+216))
	m.StepsLeft = b - 1
	Fn6417(m, c+192, pA, pB, ao, ap)
	a = m.M
	b = m.StepsLeft
	pC = *(*int64)(unsafe.Add(a, uint32(c)+192))
	pD = *(*int64)(unsafe.Add(a, uint32(c)+200))
	m.StepsLeft = b - 1
	Fn6417(m, c+176, pC, pD, ao, ap)
	a = m.M
	b = m.StepsLeft
	pE = *(*int64)(unsafe.Add(a, uint32(c)+176))
	pF = *(*int64)(unsafe.Add(a, uint32(c)+184))
	m.StepsLeft = b - 1
	Fn6417(m, c+160, pE, pF, ao, ap)
	a = m.M
	b = m.StepsLeft
	pG = *(*int64)(unsafe.Add(a, uint32(c)+160))
	pH = *(*int64)(unsafe.Add(a, uint32(c)+168))
	m.StepsLeft = b - 1
	Fn6417(m, c+144, pG, pH, ao, ap)
	a = m.M
	b = m.StepsLeft
	pI = *(*int64)(unsafe.Add(a, uint32(c)+144))
	pJ = *(*int64)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn6417(m, c+128, pI, pJ, ao, ap)
	a = m.M
	b = m.StepsLeft
	pK = *(*int64)(unsafe.Add(a, uint32(c)+128))
	pL = *(*int64)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn6417(m, c+112, pK, pL, ao, ap)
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
	Fn6409(m, bC, I, z^lM, bW, bV^lM)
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
	Fn6409(m, c+48, bW, bV, pO, pP)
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
	Fn6420(m, bH, base.I64_extend_i32_u(kw), lO, kx+81)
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
	Fn6358(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	goto iy
bY:
	m.StepsLeft = b - 1
	Fn6358(m, j5, ko, l0)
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
	Fn6358(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto iB
b6:
	m.StepsLeft = b - 1
	Fn6358(m, c+448, bL, l0)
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
	Fn6358(m, c+7872, 256, l0)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto iE
ce:
	m.StepsLeft = b - 1
	Fn6358(m, eH, kK, l0)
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
	Fn6358(m, c+7872, 256, l0)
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
	Fn6358(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	goto iK
aU:
	m.StepsLeft = b - 1
	Fn6358(m, aX, aj, l0)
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
	Fn6358(m, c+496, 256, l0)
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
	Fn6358(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto iQ
a8:
	m.StepsLeft = b - 1
	Fn6358(m, aA, bP, l0)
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
	Fn6358(m, c+496, 256, l0)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto aw
	goto aw
}
