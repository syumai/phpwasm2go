//go:build !arm64 && !amd64

package p21

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p15"
	"unsafe"
)

func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	z = Fn3265(m, hs)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(z)+24))
	hx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	p = Fn5034(m, (hw-int32(uint32(hx^-1)>>30)&1)<<4+56)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	a7 = p + 8
	m.StepsLeft = b - 1
	Fn4411(m, a7, z)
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
	Fn4701(m, hO)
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
	he = 57624772
	hf = *(*int32)(unsafe.Add(a, _consts[2]))
	hg = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[2])) = hg
	hh = 57624776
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
	Fn4701(m, s8)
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
	g5 = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = g5
	m.StepsLeft = b - 1
	g6 = Fn4605(m, g5, 0, c+56)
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
	Fn4525(m, gZ, gY, gZ)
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
	Fn4701(m, sW)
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
	Fn4701(m, s0)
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
	Fn4701(m, sJ)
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
	Fn4701(m, sN)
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
	Fn4701(m, sR)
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
	Fn4521(m, 64, 8656819, 0)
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
	p8 = Fn618(m, c+40, p7, l2, c+76, l4)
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
	aT = Fn431(m, p6, qf, l2, qn)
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
	Fn4706(m, l0)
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
	Fn4701(m, qy)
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
	fs = Fn620(m, pj, l2)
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
	pl = Fn739(m, l0, fs)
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
	Fn4702(m, bM)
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
	r = Fn620(m, nx, l2)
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
	y = Fn4557(m, r+44, aG)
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
	Fn3312(m, r, aG)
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
	Fn212(m, l0, nj, l2, l2, 0)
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
	mf = Fn618(m, c+56, me, l2, c+76, l4)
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
	Fn4525(m, ed, 8591688, ed)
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
	le = Fn4560(m)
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
	lK = Fn618(m, c+40, lJ, l2, c+76, l4)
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
	lY = Fn760(m, d6, c+56, c+40)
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
	Fn4701(m, l7)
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
	Fn4701(m, mb)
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
	k6 = Fn618(m, dL, k5, l2, c+76, l4)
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
	bk = Fn4733(m, l0, c+56, dL)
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
	Fn4701(m, lb)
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
	kY = Fn618(m, dI, kX, l2, c+76, l4)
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
	bj = Fn4728(m, l0, c+56, dI)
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
	Fn4701(m, k3)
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
	kN = Fn618(m, c+56, kM, l2, c+76, l4)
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
	kR = Fn618(m, l0, kQ, l2, c+76, l4)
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
	Fn4701(m, kV)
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
	kv = Fn618(m, dx, ku, l2, c+76, l4)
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
	kx = Fn4741(m, dx)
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
	kG = Fn618(m, l0, kF, l2, c+76, l4)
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
	Fn4701(m, kK)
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
	j9 = Fn618(m, dp, j8, l2, c+76, l4)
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
	kb = Fn4741(m, dp)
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
	ke = Fn618(m, c+40, kd, l2, c+76, l4)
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
	kk = Fn4741(m, c+40)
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
	Fn4701(m, ko)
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
	Fn4701(m, ks)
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
	jn = Fn618(m, c+56, jm, l2, c+76, l4)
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
	jq = Fn4715(m, c+56, 0)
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
	i1 = Fn618(m, c4, i0, l2, c5, l4)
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
	i3 = Fn4741(m, c4)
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
	Fn4701(m, jk)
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
	ao = Fn432(m, iK, l2, iL)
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
	iB = Fn618(m, cR, iA, l2, c+76, l4)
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
	Fn4701(m, iG)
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
	ic = Fn618(m, c+56, ib, l2, cH, l4)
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
	ig = Fn618(m, c+40, ie, l2, cH, l4)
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
	ip = Fn4771(m, l0, cK, cL)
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
	Fn4701(m, it)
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
	Fn4701(m, ix)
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
	hR = Fn618(m, c+56, hQ, l2, cy, l4)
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
	hU = Fn618(m, c+40, hT, l2, cy, l4)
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
	Fn4701(m, h4)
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
	Fn4701(m, h8)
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
	ht = Fn618(m, cf, cd, l2, c+76, l4)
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
	Fn4701(m, hY)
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
	Fn4701(m, ik)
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
	in = Fn4770(m, l0, cK, cL)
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
	Fn4706(m, l0)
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
	Fn4525(m, c1, 8665084, c1)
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
	Fn4525(m, c3, 8442085, c3)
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
	i6 = Fn618(m, c+40, i5, l2, c5, l4)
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
	jc = Fn4741(m, c+40)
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
	Fn4701(m, jg)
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
	Fn4701(m, ja)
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
	j6 = Fn4741(m, c+56)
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
	jP = Fn4417(m, jO)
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
	dl = Fn4560(m)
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
	dm = Fn4594(m, dl, j2, c+56)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10715036
	goto f
b8:
	m.StepsLeft = b - 1
	df = Fn4727(m, c+56)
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
	tl = Fn4726(m, c+56)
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
	jC = Fn4439(m, aa)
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
	Fn4718(m, 7)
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
	I = Fn4495(m, c+56, bg)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int32)(unsafe.Add(a, uint32(l0))) = 10715036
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
	if jH != 10705764 {
		bh = bg
		goto ae
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	bh = int32(uint32(jI&32) >> 5)
ae:
	m.StepsLeft = b - 1
	jJ = Fn4649(m, I, bh)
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
	Fn4620(m, I)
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
	Fn4718(m, 8)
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
	bi = Fn4648(m, jS)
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
	jV = Fn4588(m, bi)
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
	Fn4701(m, ki)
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
	kz = Fn618(m, l0, dy, l2, c+76, l4)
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
	Fn4701(m, kD)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10715036
	goto d
bQ:
	li = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	m.StepsLeft = b - 1
	lj = Fn618(m, c+56, li, l2, c+76, l4)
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
	Fn4701(m, ln)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	d = dO
	goto b
de:
	gY = 8591637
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
	lx = Fn4606(m, dT, x)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		goto ag
	}
	gY = 8783210
	goto N
dh:
	az = dR
	dS = x + 16
	goto di
dj:
	m.StepsLeft = b - 1
	lv = Fn4592(m, dT, az, x)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto ag
bR:
	m.StepsLeft = b - 1
	lD = Fn618(m, c+56, dX, l2, c+76, l4)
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
	Fn4701(m, lH)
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
	Fn4701(m, lO)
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
	Fn4701(m, lS)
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
	lV = Fn4606(m, d6, c+40)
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
	Fn4525(m, d7, 8783210, d7)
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
	ml = Fn618(m, c+40, mk, l2, c+76, l4)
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
	ms = Fn4723(m, c+40)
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
	Fn4701(m, mw)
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
	Fn4701(m, mA)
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
	Fn4701(m, mp)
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
	aA = Fn818(m, l2, eq, mX, 0, l0)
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
	Fn4701(m, nc)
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
	Fn4701(m, ng)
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
	Fn686(m, c+56, c+40)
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
	Fn4701(m, mG)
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
	Fn4701(m, mK)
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
	Fn4525(m, er, 8756004, er)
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
	Fn4701(m, mR)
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
	Fn4701(m, mV)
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
	Fn4701(m, m2)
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
	Fn4701(m, m6)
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
	Fn199(m, l0, g, n1, A, e0)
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
	eG = Fn3335(m, aD)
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
	Fn4525(m, 0, 9003092, c+16)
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
	eL = Fn3336(m, aE+1, eH+eI+(aE^-1))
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
	Fn4481(m, y, aG, l2)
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
	Fn4525(m, eU, 8490623, eU)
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
	Fn4525(m, eV, 8490623, eV)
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
	Fn3313(m, l)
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
	Fn4482(m, l)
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
	Fn4519(m, 8192, 8452572, c+32)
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
	Fn580(m, l0, l2, C+16, g, oQ, C+48, J, j, oR, w+4, fn, c+56, oS, oT&2|V, fn)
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
	Fn4620(m, j)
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
	Fn4620(m, J)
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
	n7 = Fn3280(m, bv)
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
	ok = Fn618(m, aM, by, l2, l3, l4)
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
	Fn3281(m, g, fe)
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
	Fn4702(m, bz+aO)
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
	e8 = Fn3344(m, c+40, e7, c+76, c+56)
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
	oi = Fn4591(m, aN, aL, c+56)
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
	of = Fn4560(m)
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
	Fn4620(m, j)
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
	Fn4620(m, ot)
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
	ow = 57623816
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
		oH = 57624924
		oI = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = oI
		*(*int32)(unsafe.Add(a, _consts[14])) = B
		oJ = 57624928
		oK = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = oK + 1
		goto z
	}
at:
	m.StepsLeft = b - 1
	Fn4986(m, B)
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
	oB = 57624932
	oC = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = oC
	*(*int32)(unsafe.Add(a, _consts[16])) = B
	oD = 57624936
	oE = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = oE + 1
	goto z
dP:
	oP = *(*int32)(unsafe.Add(a, uint32(C)+44))
	J = oP
	goto dQ
dR:
	o2 = 57623816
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
		pd = 57624924
		pe = *(*int32)(unsafe.Add(a, _consts[14]))
		*(*int32)(unsafe.Add(a, uint32(D)+8)) = pe
		*(*int32)(unsafe.Add(a, _consts[14])) = D
		pf = 57624928
		pg = *(*int32)(unsafe.Add(a, _consts[12]))
		*(*int32)(unsafe.Add(a, _consts[12])) = pg + 1
		goto y
	}
au:
	m.StepsLeft = b - 1
	Fn4986(m, D)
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
	o7 = 57624932
	o8 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o8
	*(*int32)(unsafe.Add(a, _consts[16])) = D
	o9 = 57624936
	pa = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = pa + 1
	goto y
dS:
	fr = -1
	goto dT
A:
	m.StepsLeft = b - 1
	Fn4702(m, l0)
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
	Fn4702(m, l0)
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
	ae = Fn4563(m, ft)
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
	Fn4620(m, ae)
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
	pv = Fn618(m, bG, fu, l2, c+76, l4)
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
	Fn4620(m, ae)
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
	pC = Fn4606(m, ae, c+56)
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
	px = Fn4591(m, ae, aQ, bG)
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
	Fn4525(m, 0, 8442532, c)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4702(m, bG)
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
	Fn3260(m, fw, fx, pH, aR, aR, aR, ae, aR)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	goto eh
bx:
	m.StepsLeft = b - 1
	pK = Fn5034(m, af)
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
	pO = Fn618(m, bI, pN, l2, c+76, l4)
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
	Fn4702(m, bJ)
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
	Fn4986(m, K)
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
	Fn3260(m, fA, fB, pV, bL, pW, K, bL, bL)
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
	Fn4986(m, K)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto B
bn:
	m.StepsLeft = b - 1
	Fn3290(m, fD)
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
	Fn4701(m, qd)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	d = L
	goto b
bo:
	qg = 57624772
	qh = *(*int32)(unsafe.Add(a, _consts[2]))
	qi = *(*int32)(unsafe.Add(a, uint32(l2)+320))
	*(*int32)(unsafe.Add(a, _consts[2])) = qi
	qj = 57624776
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
	Fn4701(m, qr)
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
	qC = Fn618(m, c+56, qB, l2, c+76, l4)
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
	qM = Fn618(m, c+40, qL, l2, c+76, l4)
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
	Fn4701(m, sz)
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
	Fn4701(m, sD)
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
	Fn4701(m, qI)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
az:
	fU = 0
	m.StepsLeft = b - 1
	Fn4525(m, fU, 8591327, fU)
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
	Fn4701(m, qQ)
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
	rY = Fn3321(m, k, P, F+-16, 0)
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
	Fn3317(m, u, 0)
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
	Fn4424(m, N)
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
	ga = rr<<2 + 57621728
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
	rn = Fn4715(m, u, 0)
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
	Fn4519(m, 2, 8772439, 0)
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
	Fn4986(m, e)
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
	Fn3318(m, 0)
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
	Fn4986(m, e)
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
	qX = Fn4708(m, bQ+16, qW, F+-16, f1, 1, f1, F+-4)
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
	Fn4519(m, 2, 9022830, F+-32)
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
	Fn4986(m, e)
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
	Fn3317(m, u, 0)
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
	Fn4519(m, 2, 8798382, F+-48)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	ga = 57621664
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
	Fn5030(m, ah)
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
	Fn3319(m, 0)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	aZ = 57623504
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
		gm = 8620815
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
	rM = Fn688(m, bU)
	a = m.M
	b = m.StepsLeft
	a0 = rM
G:
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	m.StepsLeft = b - 1
	Fn4519(m, 2, 8520099, h)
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
	gm = 8667609
	goto aE
fl:
	a0 = 8681756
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
	sp = Fn4610(m, k, Q)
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
	sb = Fn4597(m, k, n)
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
	rW = Fn3320(m, k, P, F+-16, 0)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	gt = rW
	goto eI
eL:
	gu = 57623504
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
	r7 = Fn24543(m, a4+16, n+16, gy)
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
	gB = 57623504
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
	Fn3311(m, n)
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
	r2 = Fn4540(m, n)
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
	r9 = Fn3310(m, k, n)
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
	ss = Fn3308(m, k, sr)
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
	i = 57623504
	goto g
fJ:
	sk = *(*int32)(unsafe.Add(a, uint32(h)+60))
	m.StepsLeft = b - 1
	Fn3309(m, sk)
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
func Fn12651(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ks, al, kt, f, c, d, h, n, s, o, p, q, t, ku, kv, kw int32
	var kx, fb, ky, kz, kA, fc, fd, kB, fe, aJ, kC, kD, kE, ff, cP, cQ int32
	var am, aK, kF, kG, kH, kI, kJ, kK, fg, kL, kM, kN, kO, kP, kQ, bm int32
	var kR, kS, kT, X, fh, kU, kV, kW, kX, kY, bn, fi, aL, kZ, bo, k0 int32
	var k1, k2, k3, fj, fk, k4, fl, fm, k5, k6, k7, fn, bp, aM, an, k8 int32
	var k9, fo, cR, aN, la, lb, lc, ld, cS, le, lf, cT, cU, fp, lg, lh int32
	var li, lj, fq, fr, fs, ft, lk, cV, ll, lm, fu, ln, fv, fw, ao, e int32
	var ap, aO, lo, lp, lq, lr, ls, lt, fx, lu, lv, lw, lx, ly, lz, bq int32
	var lA, fy, lB, lC, lD, fz, lE, lF, lG, fA, lH, br, fB, fC, lI, fD int32
	var lJ, lK, lL, g, bs, aP, aq, lM, lN, fE, aQ, ar, lO, lP, fF, lQ int32
	var lR, aR, lS, cW, fG, lT, lU, fH, lV, lW, lX, bt, lY, aS, lZ, bu int32
	var l1, l2, l3, l4, l5, l6, l7, l8, fI, l9, ma, mb, mc, md, me, mf int32
	var mg, mh, fJ, fK, mi, mj, fL, bv, fM, fN, fO, mk, fP, bw, fQ, fR int32
	var fS, fT, fU, ml, mm, mn, mo, cX, mp, mq, fV, fW, aT, mr, bx, ms int32
	var mt, mu, mv, mw, as, mx, by, my, mz, fX, mA, mB, mC, mD, cY, mE int32
	var bz, mF, mG, mH, mI, mJ, mK, mL, cZ, mM, C, mN, c0, bA, fY, fZ int32
	var f0, c1, f1, c2, v, aU, f2, mO, mP, mQ, f3, mR, mS, c3, z, c4 int32
	var bB, f4, f5, f6, H, c5, c6, bC, f7, f8, f9, c7, mT, c8, mU, bD int32
	var mV, c9, mW, ga, gb, gc, mX, da, gd, mY, mZ, m0, m1, ge, gf, m2 int32
	var m3, m4, gg, gh, m5, m6, at, gi, m7, aV, m8, gj, m9, na, nb, gk int32
	var nc, nd, ne, nf, db, gl, gm, ng, gn, dc, I, nh, aW, gp, ae, gq int32
	var dd, bE, J, de, aX, aY, bF, bG, A, af, ni, nj, nk, gr, nl, nm int32
	var bH, gs, nn, gt, bI, bJ, au, gu, gv, av, bK, gw, no, np, df, gx int32
	var nq, gy, nr, dg, dh, bL, gz, gA, ns, nt, di, dj, dk, gB, gC, bM int32
	var gD, bN, bO, nu, gE, nv, nw, nx, dl, gF, gG, gH, dm, gI, dn, do int32
	var gJ, ny, gK, gL, dp, dq, gM, gN, nz, nA, gO, bP, dr, nB, nC, gP int32
	var gQ, gR, gS, aZ, a0, gT, gU, ds, nD, gV, nE, gW, dt, nF, du, nG int32
	var nH, gX, gY, gZ, g0, nI, nJ, nK, dv, g1, g2, g3, nL, a1, g4, bQ int32
	var bR, g5, g6, g7, bS, bT, ag, nM, nN, dw, g8, g9, ha, nO, hb, hc int32
	var nP, hd, nQ, dx, he, hf, nR, nS, nT, nU, hg, hh, nV, hi, hj, Y int32
	var aa, dy, bU, aw, dz, nW, hk, hl, hm, hn, ho, dA, dB, dC, hp, nX int32
	var dD, bV, hq, bW, hr, nY, nZ, hs, ht, dE, hu, n0, n1, hv, dF, n2 int32
	var bX, dG, bY, hw, bZ, hx, b0, hy, n3, n4, hz, hA, dH, a2, hB, n5 int32
	var n6, hC, dI, n7, n8, hD, hE, n9, hF, x, hG, a3, ax, hH, hI, hJ int32
	var hK, oa, hL, hM, hN, hO, ob, hP, dJ, hQ, oc, od, oe, hR, dK, b1 int32
	var dL, b2, a4, hS, hT, of, og, dM, hU, hV, dN, hW, hX, oh, b3, hY int32
	var hZ, dO, h0, ah, b4, b5, dP, b6, h1, ay, a5, oi, oj, ok, ol, om int32
	var on, h2, oo, op, oq, or, os, ot, ab, ou, ov, h3, h4, ow, ox, h5 int32
	var dQ, oy, u, b7, a6, az, oz, oA, h6, a7, h7, oB, oC, oD, oE, dR int32
	var oF, oG, dS, h8, h9, oH, oI, oJ, oK, oL, oM, ia, dT, ib, ic, id int32
	var b8, ie, b9, ca, oN, oO, dU, oP, oQ, ig, oR, oS, ih, oT, oU, dV int32
	var ii, ij, dW, dX, ik, oV, oW, il, im, in, K, io, a8, ip, iq, oX int32
	var oY, oZ, o0, ir, dY, dZ, cb, cc, d0, o1, o2, is, o3, o4, d1, o5 int32
	var o6, o7, o8, d2, it, d3, iu, iv, cd, d4, o9, ce, pa, iw, ix, iy int32
	var pb, pc, pd, pe, iz, pf, iA, pg, j, d5, d6, cf, iB, iC, iD, iE int32
	var ph, iF, pi, pj, pk, pl, d7, cg, pm, pn, ch, iG, Z, ci, iH, cj int32
	var d8, d9, po, ea, iI, eb, iJ, ec, pp, pq, iK, ck, a9, iL, cl, pr int32
	var ed, iM, ai, ee, ps, pt, pu, pv, iN, iO, pw, px, py, iP, pz, pA int32
	var iQ, pB, pC, iR, pD, ef, eg, ba, iS, iT, iU, pE, iV, eh, cm, aj int32
	var iW, iX, aA, iY, iZ, ei, bb, pF, pG, pH, i0, pI, pJ, pK, D, i1 int32
	var pL, pM, pN, bc, bd, ej, cn, pO, ek, el, pP, pQ, i2, i3, aB, em int32
	var co, i4, pR, i5, i6, pS, pT, pU, i7, cp, i8, i9, en, eo, ja, pV int32
	var ep, jb, eq, ac, pW, pX, pY, pZ, p0, p1, p2, p3, jc, jd, er, p4 int32
	var p5, p6, es, cq, aC, cr, aD, et, p7, je, jf, p8, jg, p9, jh, ji int32
	var qa, jj, jk, jl, aE, eu, qb, aF, jm, be, jn, qc, jo, qd, qe, jp int32
	var jq, jr, qf, qg, js, qh, jt, w, y, ad, ju, i, qi, qj, ev, qk int32
	var cs, ew, ql, ex, jv, jw, ct, jx, ey, qm, qn, cu, bf, qo, qp, ez int32
	var eA, cv, qq, jy, cw, eB, jz, qr, qs, eC, jA, bg, eD, jB, jC, qt int32
	var cx, bh, jD, qu, eE, jE, qv, qw, qx, qy, qz, qA, eF, eG, jF, cy int32
	var qB, qC, qD, qE, eH, qF, qG, qH, jG, qI, jH, qJ, qK, qL, qM, qN int32
	var jI, jJ, eI, jK, bi, cz, jL, qO, qP, qQ, qR, qS, jM, qT, qU, qV int32
	var qW, qX, jN, jO, jP, qY, qZ, q0, jQ, q1, aG, q2, q3, q4, q5, q6 int32
	var jR, q7, q8, q9, ra, eJ, rb, eK, jS, jT, rc, jU, jV, rd, re, jW int32
	var rf, aH, jX, eL, eM, jY, eN, rg, rh, ri, rj, eO, jZ, j0, j1, rk int32
	var j2, j3, j4, j5, rl, j6, j7, rm, eP, j8, eQ, j9, k, l, eR, rn int32
	var ro, rp, rq, rr, rs, rt, ru, rv, rw, cA, aI, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, eS, ka, kb, bj, rx, cM, ry, rz, rA, kc int32
	var eT, kd, ke, bk, rB, cN, rC, rD, rE, kf, eU, eV, eW, eX, L, eY int32
	var eZ, e0, e1, e2, e3, e4, rF, rG, rH, rI, rJ, rK, kg, rL, rM, kh int32
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int32
	var E, N, O, F, P, Q, G, R, S, T, U, r3, bl, r4, cO, r5 int32
	var r6, r7, r8, ki, r9, e5, e6, e7, e8, e9, kj, kk, kl, km, kn, ko int32
	var V, W, r, sa, sb, sc, sd, se, sf, kp, sg, sh, kq, si, sj, sk int32
	var sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx int32
	var ak, B, fa, kr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = le, mz, mC, mK, od, oF, qw, rr, rt, rH, rJ, rL, rR, rX, rZ, sc
	_, _, _, _, _ = se, sg, sm, ss, su
	ks = m.G0
	al = ks - 464
	m.G0 = al
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	f = l0
	c = al
	d = kt
	h = 0
	n = al + 264
	s = l0 + 120
	o = al + 404
	p = al + 316
	q = al + 240
	t = l0 + 72
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 0 <= ku {
		goto p
	}
	m.StepsLeft = b - 1
	kv = Fn12646(m, d)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if kv == 0 {
		goto p
	}
	V = c
	W = 0
	r = h
c:
	if r == 0 {
		goto q
	}
	sa = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(r) < uint32(sa) {
		goto r
	}
	sb = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(sb) <= uint32(r) {
		goto r
	}
	sc = 57637024
	sd = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(r))) = sd
	*(*int32)(unsafe.Add(a, _consts[19])) = r
	se = 57636664
	sf = *(*int32)(unsafe.Add(a, _consts[20]))
	kp = 1
	*(*int32)(unsafe.Add(a, _consts[20])) = sf - kp
	sg = 57637028
	sh = *(*int32)(unsafe.Add(a, _consts[21]))
	kq = sh + kp
	*(*int32)(unsafe.Add(a, _consts[21])) = kq
	si = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[23])) = base.B2i32(kq < si)
q:
	m.G0 = V + 464
	m.StepsLeft = b
	return W
p:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if kx == 0 {
		goto ae
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if fd != 0 {
		cV = fd
		goto s
	}
	kB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(kB)+8))
	if fe != 0 {
		goto af
	}
ag:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	am = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(am)+20))
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(am)+28)))
	if kF&4 == cP {
		goto t
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	kH = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if uint32(kG) < uint32(kH) {
		goto t
	}
	kI = *(*int32)(unsafe.Add(a, uint32(aK)+104))
	if kI == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	kJ = Fn12318(m, am)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	bm = kJ
u:
	if bm != 0 {
		fs = bm
		goto v
	}
ah:
	kR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	kS = Fn12558(m, cQ, c+200, c+416, kR, 0)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = kS
	X = *(*int32)(unsafe.Add(a, uint32(c)+200))
	fh = c + 224
	m.StepsLeft = b - 1
	Fn12685(m, d, X, fh)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+17)))
	if kV != 0 {
		goto ai
	}
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bn != 0 {
		goto ak
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	fj = k3 << 1
	if fj != 0 {
		goto al
	}
am:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	fl = k4 << 2
	if fl != 0 {
		goto an
	}
ao:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(k5)
	k6 = *(*int32)(unsafe.Add(a, uint32(X)+56))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	fn = k7 & 247
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+56))
	an = *(*int32)(unsafe.Add(a, uint32(d)+52))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+24)))
	if k8&12 == 0 {
		goto w
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(an)+40))
	fo = k9 - bp
	if fo == 0 {
		goto w
	}
	base.MemoryFill(m, bp+aM, int32(0), fo)
w:
	cR = 0
	aN = bp + aM
	*(*uint8)(unsafe.Add(a, uint32(aN)+7)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(aN)+1)) = cR
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(fn)
	la = *(*int32)(unsafe.Add(a, uint32(an)+40))
	lb = int32(uint32(la) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aN)+5)) = uint8(lb)
	lc = *(*int32)(unsafe.Add(a, uint32(an)+40))
	*(*uint8)(unsafe.Add(a, uint32(aN)+6)) = uint8(lc)
	ld = *(*int32)(unsafe.Add(a, uint32(an)+40))
	cS = bp + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = (ld - cS) & 65535
	m.StepsLeft = b - 1
	le = Fn12549(m, d, fn)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cS + aM
	cT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cT)
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(cT)
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cU)
	fp = *(*int32)(unsafe.Add(a, uint32(an)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aM + fp
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aM + lg
	lh = fp - cU
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(lh)
	li = *(*int32)(unsafe.Add(a, uint32(d)+56))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+416))
	fr = 16711935
	*(*int32)(unsafe.Add(a, uint32(li+lj)+8)) = base.I32_rotr(fq&fr, int32(8)) | base.I32_rotr(fq, int32(24))&fr
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+70)) = cT
	*(*uint8)(unsafe.Add(a, uint32(f)+68)) = uint8(cU)
	e5 = f
	e6 = X
	e7 = c
	e8 = cR
	e9 = h
	kj = n
	kk = s
	kl = o
	km = p
	kn = q
	ko = t
ap:
	*(*int32)(unsafe.Add(a, uint32(e5)+116)) = e6
	if e8 == 0 {
		f = e5
		c = e7
		d = e6
		h = e9
		n = kj
		s = kk
		o = kl
		p = km
		q = kn
		t = ko
		goto ad
	}
	V = e7
	W = e8
	r = e9
	goto c
a:
	m.StepsLeft = b
	return 0
s:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+72))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+32))
	if 2 <= lm {
		goto aq
	}
	fv = 1
	fw = base.I32_extend8_s(cV) - fv
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(t+fw<<(uint(fv)%32)))))
	e = *(*int32)(unsafe.Add(a, uint32(s+fw<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+72))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+28)))
	if lo&4 == 0 {
		goto x
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	lq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if uint32(lp) < uint32(lq) {
		goto x
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aO)+104))
	if lr == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	ls = Fn12318(m, ap)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	bq = ls
y:
	if bq != 0 {
		E = f
		N = c
		O = bq
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
ar:
	lA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if lA < 0 {
		goto as
	}
at:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if lC == 0 {
		goto e
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if lD != 1 {
		goto e
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	if fz != lE {
		goto e
	}
	lF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if lF == 1 {
		goto e
	}
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if lG != ao {
		goto e
	}
	if fz == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fB = 0
	m.StepsLeft = b - 1
	fC = Fn12558(m, br, c+200, c+384, fB, fB)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if fC != 0 {
		E = f
		N = c
		O = fC
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fD
	lJ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	m.StepsLeft = b - 1
	lK = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, d, fD)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(lK)
	g = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+52))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+24)))
	if lM&12 == 0 {
		goto z
	}
	lN = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	fE = lN - bs
	if fE == 0 {
		goto z
	}
	base.MemoryFill(m, bs+aP, int32(0), fE)
z:
	aQ = bs + aP
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ)+7)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(aQ)+1)) = ar
	lO = 13
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(lO)
	lP = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	fF = 8
	lQ = int32(uint32(lP) >> (uint(fF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+5)) = uint8(lQ)
	lR = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	*(*uint8)(unsafe.Add(a, uint32(aQ)+6)) = uint8(lR)
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(ar)
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 7815
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = 7816
	lS = 257
	*(*uint16)(unsafe.Add(a, uint32(g)+1)) = uint16(lS)
	cW = bs + fF
	*(*uint16)(unsafe.Add(a, uint32(g)+18)) = uint16(cW)
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = aP
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cW + aP
	fG = *(*int32)(unsafe.Add(a, uint32(g)+52))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+21)))
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(lT)
	lU = *(*int32)(unsafe.Add(a, uint32(fG)+30))
	*(*int32)(unsafe.Add(a, uint32(g)+14)) = lU
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = aP + fH
	lV = fH - aR
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(lV)
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ar)
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(ar)
	lW = *(*int32)(unsafe.Add(a, uint32(aq)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = (lW - cW) & 65535
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = d
	lX = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = lX
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = c + 352
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 320
	m.StepsLeft = b - 1
	bt = Fn12686(m, c+224, ar, aR, g)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = bt
	if bt != 0 {
		goto av
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(br)+40))
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+18)))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+320)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l3 - (l4 + l5) - 2
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+17)))
	if l6 == 0 {
		goto A
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	l8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fI = c + 416
	m.StepsLeft = b - 1
	Fn12567(m, br, l7, 5, l8, fI)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(c)+320)))
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if uint32(ma) <= uint32(mb) {
		goto A
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+352))
	m.StepsLeft = b - 1
	Fn12569(m, g, g, mc, fI)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
A:
	me = *(*int32)(unsafe.Add(a, uint32(d)+56))
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	mg = *(*int32)(unsafe.Add(a, uint32(d)+64))
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	fJ = 1
	fK = mg + mh<<(uint(fJ)%32)
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fK-2))))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(fK-fJ))))
	fL = me + mf&(mi<<8|mj)
	bv = 0
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = bv + fL
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fM + fN
	fO = bv + fN
	mk = int32(*(*int8)(unsafe.Add(a, uint32(fM))))
	if 0 <= mk {
		goto ax
	}
	if uint32(bv) < 8 {
		bv = fO
		goto aw
	}
ax:
	fP = fL + fO
	bw = 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = bw + fP
	fR = fQ - 3
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = fR
	fS = int32(*(*int8)(unsafe.Add(a, uint32(fQ-4))))
	*(*uint8)(unsafe.Add(a, uint32(c+187+bw))) = uint8(fS)
	fT = bw + 1
	if 0 <= fS {
		goto az
	}
	if uint32(fR) < uint32(fP+9) {
		bw = fT
		goto ay
	}
az:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if fU == 0 {
		goto aA
	}
	cX = fU
aB:
	mp = *(*int32)(unsafe.Add(a, uint32(e)+56))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	fV = *(*int32)(unsafe.Add(a, uint32(c)+384))
	fW = 16711935
	*(*int32)(unsafe.Add(a, uint32(mp+mq)+8)) = base.I32_rotr(fV&fW, int32(8)) | base.I32_rotr(fV, int32(24))&fW
	aT = *(*int32)(unsafe.Add(a, uint32(g)+72))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+28)))
	if mr&32 != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn12283(m, aT)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	E = f
	N = c
	O = cX
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
d:
	r3 = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(r3)
	bl = *(*int32)(unsafe.Add(a, uint32(F)+72))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+28)))
	if r4&32 != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn12283(m, bl)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
aE:
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+68)))
	ki = r8 - 1
	*(*uint8)(unsafe.Add(a, uint32(E)+68)) = uint8(ki)
	r9 = *(*int32)(unsafe.Add(a, uint32(G+base.I32_extend8_s(ki)<<2)))
	e5 = E
	e6 = r9
	e7 = N
	e8 = O
	e9 = P
	kj = Q
	kk = G
	kl = R
	km = S
	kn = T
	ko = U
	goto ap
ae:
	fb = 0
	ky = *(*int32)(unsafe.Add(a, uint32(d)+20))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+40))
	if ky*3 <= kA<<1 {
		V = c
		W = fb
		r = h
		goto c
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+68)))
	if fc == 0 {
		V = c
		W = fb
		r = h
		goto c
	}
	cV = fc
	goto s
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 83295
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 8575412
	ft = 11
	m.StepsLeft = b - 1
	Fn12226(m, ft, 8820247, c+160)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	V = c
	W = ft
	r = h
	goto c
af:
	aJ = fe
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == aJ {
		goto B
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if kC != 0 {
		goto B
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aJ)+116))
	kE = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if kD == kE {
		goto aF
	}
B:
	ff = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if ff != 0 {
		aJ = ff
		goto aG
	}
	goto ag
v:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 0
	V = c
	W = fs
	r = h
	goto c
t:
	fg = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	if fg != 0 {
		fs = fg
		goto v
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aK)+156))
	kM = *(*int32)(unsafe.Add(a, uint32(aK)+168))
	if uint32(kM) < uint32(kL) {
		goto aH
	}
	m.StepsLeft = b - 1
	kP = Fn12320(m, am)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	bm = kP
	goto u
aH:
	m.StepsLeft = b - 1
	kN = Fn12319(m, am)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	bm = kN
	goto u
ai:
	kW = *(*int32)(unsafe.Add(a, uint32(c)+416))
	kX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	Fn12567(m, cQ, kW, 5, kX, fh)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto aj
ak:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = fi
	if X == fi {
		V = c
		W = bn
		r = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(X)+72))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+28)))
	if kZ&32 != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn12283(m, aL)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	V = c
	W = bn
	r = h
	goto c
aI:
	bo = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	k0 = *(*int32)(unsafe.Add(a, uint32(bo)+144))
	*(*int32)(unsafe.Add(a, uint32(bo)+144)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	*(*int32)(unsafe.Add(a, uint32(bo)+128)) = k1 - 1
	V = c
	W = bn
	r = h
	goto c
al:
	fk = 28
	base.MemoryCopy(m, X+fk, d+fk, fj)
	goto am
an:
	fm = 36
	base.MemoryCopy(m, X+fm, d+fm, fl)
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 83355
	*(*int32)(unsafe.Add(a, uint32(c))) = 8575412
	fu = 11
	m.StepsLeft = b - 1
	Fn12226(m, fu, 8820247, c)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	V = c
	W = fu
	r = h
	goto c
x:
	fx = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	if fx != 0 {
		E = f
		N = c
		O = fx
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aO)+156))
	lv = *(*int32)(unsafe.Add(a, uint32(aO)+168))
	if uint32(lv) < uint32(lu) {
		goto aJ
	}
	m.StepsLeft = b - 1
	ly = Fn12320(m, ap)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	bq = ly
	goto y
aJ:
	m.StepsLeft = b - 1
	lw = Fn12319(m, ap)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	bq = lw
	goto y
as:
	m.StepsLeft = b - 1
	fy = Fn12646(m, e)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if fy != 0 {
		E = f
		N = c
		O = fy
		F = d
		P = h
		Q = n
		G = s
		R = o
		S = p
		T = q
		U = t
		goto d
	}
	goto at
e:
	mw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(mw)+36))
	mx = *(*int32)(unsafe.Add(a, _consts[24]))
	if mx < as {
		goto C
	}
	by = *(*int32)(unsafe.Add(a, _consts[19]))
	if by == 0 {
		goto C
	}
	my = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, _consts[19])) = my
	mz = 57637028
	fX = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = fX - 1
	mA = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[23])) = base.B2i32(fX <= mA)
	mB = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(mB) < uint32(as) {
		goto aK
	}
aL:
	mC = 57636664
	mD = *(*int32)(unsafe.Add(a, _consts[20]))
	cY = mD + 1
	*(*int32)(unsafe.Add(a, _consts[20])) = cY
	mE = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(cY) <= uint32(mE) {
		C = by
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = cY
	C = by
g:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = c0
	*(*uint8)(unsafe.Add(a, uint32(c)+312)) = uint8(c0)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = ak
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = 9223372032559808512
	if C == c0 {
		goto aM
	}
	bA = mN & 1
	fY = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	c1 = fZ + f0
	if 2 <= uint32(c1) {
		goto aN
	}
	v = c1
	aU = 0
aO:
	f2 = aU - f0 + v
	if fZ == f2 {
		goto aP
	}
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	mQ = *(*int32)(unsafe.Add(a, uint32(e)+64))
	f3 = mQ + f2<<1
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+1)))
	c3 = fY + mP&(mR<<8|mS)
aQ:
	z = *(*int32)(unsafe.Add(a, uint32(e)+52))
	c4 = 1
	bB = v + c4
	f4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f5 = 16711935
	f6 = aU - c4
	H = v << 2
	c5 = (f6 + v) << (uint(c4) % 32)
	c6 = base.I32_rotr(f4&f5, int32(8)) | base.I32_rotr(f4, int32(24))&f5
	bC = v
	f7 = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = c + 448
	f9 = f8 + H
	m.StepsLeft = b - 1
	c7 = Fn12643(m, z, c6, f9, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = c7
	if c7 != 0 {
		eP = c7
		j8 = bC
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f9)))
	mU = *(*int32)(unsafe.Add(a, uint32(c8)+20))
	if 0 <= mU {
		goto E
	}
	m.StepsLeft = b - 1
	bD = Fn12646(m, c8)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = bD
	if bD == 0 {
		goto E
	}
	c9 = 0
	if H == c9 {
		k = bD
		l = c9
		goto b
	}
	base.MemoryFill(m, f8, int32(0), H)
	k = bD
	l = c9
b:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if eR == 0 {
		cA = f
		aI = c
		cB = k
		cC = l
		cD = d
		cE = h
		cF = C
		cG = n
		cH = s
		cI = o
		cJ = p
		cK = q
		cL = t
		goto F
	}
	rn = *(*int32)(unsafe.Add(a, _consts[27]))
	if rn != 0 {
		goto aS
	}
aT:
	rv = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	m.T0[rv].(func(*base.Module, int32))(m, eR)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	cA = f
	aI = c
	cB = k
	cC = l
	cD = d
	cE = h
	cF = C
	cG = n
	cH = s
	cI = o
	cJ = p
	cK = q
	cL = t
F:
	eS = aI + 448
	ka = bB
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kb = *(*int32)(unsafe.Add(a, uint32(eS)))
	if kb == 0 {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+28)))
	if rx&32 != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn12283(m, bj)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
G:
	kc = ka - 1
	if kc != 0 {
		eS = eS + 4
		ka = kc
		goto aU
	}
	if cC <= 0 {
		eU = cA
		eV = aI
		eW = cB
		eX = cD
		L = cE
		eY = cF
		eZ = cG
		e0 = cH
		e1 = cI
		e2 = cJ
		e3 = cK
		e4 = cL
		goto H
	}
	eT = aI + 416
	kd = cC
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eT)))
	if ke == 0 {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+28)))
	if rB&32 != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn12283(m, bk)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
I:
	kf = kd - 1
	if kf != 0 {
		eT = eT + 4
		kd = kf
		goto aW
	}
	eU = cA
	eV = aI
	eW = cB
	eX = cD
	L = cE
	eY = cF
	eZ = cG
	e0 = cH
	e1 = cI
	e2 = cJ
	e3 = cK
	e4 = cL
H:
	if L == 0 {
		goto J
	}
	rF = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(L) < uint32(rF) {
		goto K
	}
	rG = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(rG) <= uint32(L) {
		goto K
	}
	rH = 57637024
	rI = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(L))) = rI
	*(*int32)(unsafe.Add(a, _consts[19])) = L
	rJ = 57636664
	rK = *(*int32)(unsafe.Add(a, _consts[20]))
	kg = 1
	*(*int32)(unsafe.Add(a, _consts[20])) = rK - kg
	rL = 57637028
	rM = *(*int32)(unsafe.Add(a, _consts[21]))
	kh = rM + kg
	*(*int32)(unsafe.Add(a, _consts[21])) = kh
	rN = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, _consts[23])) = base.B2i32(kh < rN)
J:
	E = eU
	N = eV
	O = eW
	F = eX
	P = eY
	Q = eZ
	G = e0
	R = e1
	S = e2
	T = e3
	U = e4
	goto d
au:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 82195
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8575412
	fA = 11
	m.StepsLeft = b - 1
	Fn12226(m, fA, 8820247, c+144)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	E = f
	N = c
	O = fA
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
aY:
	m.StepsLeft = b - 1
	Fn12283(m, aS)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	E = f
	N = c
	O = bt
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
av:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+72))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+28)))
	if lZ&32 == 0 {
		goto aY
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	l1 = *(*int32)(unsafe.Add(a, uint32(bu)+144))
	*(*int32)(unsafe.Add(a, uint32(bu)+144)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	*(*int32)(unsafe.Add(a, uint32(bu)+128)) = l2 - 1
	E = f
	N = c
	O = bt
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
aA:
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	mm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = b - 1
	mn = Fn12652(m, e, ml, c+187, fT, 0, mm)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	cX = mn
	goto aB
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	ms = *(*int32)(unsafe.Add(a, uint32(bx)+144))
	*(*int32)(unsafe.Add(a, uint32(bx)+144)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(bx)+128))
	*(*int32)(unsafe.Add(a, uint32(bx)+128)) = mt - 1
	E = f
	N = c
	O = cX
	F = d
	P = h
	Q = n
	G = s
	R = o
	S = p
	T = q
	U = t
	goto d
C:
	m.StepsLeft = b - 1
	bz = Fn12237(m, base.I64_extend_i32_s(as))
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if bz == 0 {
		goto aZ
	}
	mG = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	mH = m.T0[mG].(func(*base.Module, int32) int32)(m, bz)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(mJ) < uint32(as) {
		goto a0
	}
a1:
	mK = 57636668
	mL = *(*int32)(unsafe.Add(a, _consts[30]))
	cZ = mL + mH
	*(*int32)(unsafe.Add(a, _consts[30])) = cZ
	mM = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(cZ) <= uint32(mM) {
		C = bz
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = cZ
	C = bz
	goto g
aK:
	*(*int32)(unsafe.Add(a, _consts[25])) = as
	goto aL
aZ:
	C = 0
	goto g
a0:
	*(*int32)(unsafe.Add(a, _consts[25])) = as
	goto a1
aM:
	eU = f
	eV = c
	eW = 7
	eX = d
	L = h
	eY = C
	eZ = n
	e0 = s
	e1 = o
	e2 = p
	e3 = q
	e4 = t
	goto H
aN:
	f1 = 0
	if ao == f1 {
		c2 = f1
		goto L
	}
	if c1 == ao {
		c2 = bA + ao - 2
		goto L
	}
	c2 = ao - 1
L:
	v = 2 - bA
	aU = c2
	goto aO
aP:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	c3 = fY + mO + 8
	goto aQ
D:
	eQ = 0
	j9 = j8<<2 + 4
	if j9 == eQ {
		k = eP
		l = eQ
		goto b
	}
	base.MemoryFill(m, c+448, int32(0), j9)
	k = eP
	l = eQ
	goto b
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = c6
	ng = *(*int32)(unsafe.Add(a, uint32(z)+36))
	gn = ga + 7
	dc = gn & 2147483644
	m.StepsLeft = b - 1
	I = Fn12237(m, base.I64_extend_i32_u(ng+dc*6))
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = I
	if I == 0 {
		goto a3
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = aW
	gp = 2
	ae = I + dc<<(uint(gp)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = ae
	gq = ae + dc<<1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+8)))
	bE = dd << (uint(gp) % 32)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+2)))
	de = 0
	aX = de
	aY = de
	bF = de
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = aX << 2
	A = *(*int32)(unsafe.Add(a, uint32(bG+(c+448))))
	af = *(*int32)(unsafe.Add(a, uint32(A)+56))
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	nj = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(nj))))
	if ni != nk {
		goto a5
	}
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(A)+18)))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(A)+26)))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	gt = (gs + nn) << 1
	if gt != 0 {
		goto a6
	}
a7:
	bI = nm + af
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if bJ != 0 {
		goto a8
	}
	dq = bI
	gM = aY
a9:
	gN = I + gM<<2
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(A)+18)))
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(A)+24)))
	gO = af + nz + nA<<1
	if uint32(dq) < uint32(gO) {
		goto ba
	}
	gR = gN
bb:
	gS = gR - I
	aZ = gS >> 2
	*(*int32)(unsafe.Add(a, uint32(c+352+bG))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aZ
	if base.B2i32(uint32(v) <= uint32(aX))|J != 0 {
		g2 = aZ
		g3 = bF
		goto bc
	}
	a0 = ae + aZ<<1
	gT = *(*int32)(unsafe.Add(a, uint32(c+320+bG)))
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(gT)
	gU = bF + gq
	ds = gT & 65535
	if ds != 0 {
		goto bd
	}
be:
	gV = gU + bE
	*(*int32)(unsafe.Add(a, uint32(gS+I))) = gV
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	gW = nE - bE
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(gW)
	dt = ds + bF
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if nF == 0 {
		goto bf
	}
	if 3 < uint32(gW&65535) {
		dv = dt
		goto M
	}
	du = dt
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nG = 0
	*(*uint8)(unsafe.Add(a, uint32(du+gq))) = uint8(nG)
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	gX = 1
	gY = nH + gX
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(gY)
	gZ = du + gX
	if uint32(gY&65535) < 4 {
		du = gZ
		goto bg
	}
	dv = gZ
M:
	g1 = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = g1
	g2 = g1
	g3 = dv
bc:
	if aX != v {
		aX = aX + 1
		aY = g2
		bF = g3
		goto a4
	}
	nL = *(*int32)(unsafe.Add(a, uint32(z)+40))
	a1 = bE + nL - 12
	g4 = 0
	bQ = g4
	bR = g4
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = 2
	g6 = bQ << (uint(g5) % 32)
	g7 = n + g6
	bS = bR << (uint(g5) % 32)
	bT = *(*int32)(unsafe.Add(a, uint32(bS+(c+352))))
	*(*int32)(unsafe.Add(a, uint32(g7))) = bT
	ag = *(*int32)(unsafe.Add(a, uint32(c+448+bS)))
	nM = *(*int32)(unsafe.Add(a, uint32(ag)+60))
	*(*int32)(unsafe.Add(a, uint32(g6+q))) = nM
	if bQ != 0 {
		goto bi
	}
	dw = 0
bj:
	if J == 0 {
		goto bk
	}
	hb = dw
bl:
	hc = c + 320 + bS
	nP = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	hd = a1 - nP
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+12)))
	if nQ != 0 {
		goto bm
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(c+384+bS))) = bT
	hi = 1
	if base.B2i32(bR == v) == 0 {
		bQ = hb + hi
		bR = bR + hi
		goto bh
	}
	hj = I + gn<<2&-16
	Y = *(*int32)(unsafe.Add(a, uint32(c)+224))
	aa = 0
	dy = bB
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = aa << 2
	aw = bU + (c + 320)
	dz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dz <= a1 {
		goto bp
	}
	hk = 2
	hl = c + 384
	hm = hl + bU
	hn = aa + 1
	ho = hn << (uint(hk) % 32)
	dA = c + 320 + ho
	dB = dz
	dC = dy
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dC <= hn {
		goto br
	}
	dD = dC
bs:
	bV = *(*int32)(unsafe.Add(a, uint32(hm)))
	hq = 1
	bW = bV - hq
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(ae+bW<<(uint(hq)%32)))))
	if hr != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	nY = Fn12687(m, c+224, bW)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	hs = nY
bu:
	ht = hs + 2
	dE = dB - ht
	if J != 0 {
		dF = ht
		goto N
	}
	if Y <= bV {
		dF = 0
		goto N
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(ae+bV<<1))))
	if hu != 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	n0 = Fn12687(m, c+224, bV)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	hv = n0
bw:
	dF = hv + 2
N:
	*(*int32)(unsafe.Add(a, uint32(hm))) = bW
	n2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = n2 + dF
	if a1 < dE {
		dB = dE
		dC = dD
		goto bq
	}
	bX = bW
	dG = dE
	bY = dD
bx:
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG
	if bX < Y {
		goto by
	}
bz:
	x = aa + 1
bA:
	hG = 1
	a3 = x - hG
	ax = a3
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < ax {
		goto bC
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aW)+56))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(oh))))
	if x <= 0 {
		goto bD
	}
	hZ = 8
	dO = b3 & hZ
	if dO != 0 {
		goto bE
	}
	h0 = 12
bF:
	ah = 0
	b4 = c + 448
	b5 = c + 416
	dP = c + 352
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ah) <= uint32(v) {
		goto bH
	}
	ox = *(*int32)(unsafe.Add(a, uint32(c)+316))
	if bA != 0 {
		goto bI
	}
	h5 = ox
bJ:
	m.StepsLeft = b - 1
	dQ = Fn12558(m, z, c+200, c+316, h5, 0)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = dQ
	if dQ != 0 {
		k = dQ
		l = ah
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+200))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	az = *(*int32)(unsafe.Add(a, uint32(u)+52))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(az)+24)))
	if oz&12 == 0 {
		goto O
	}
	oA = *(*int32)(unsafe.Add(a, uint32(az)+40))
	h6 = oA - b7
	if h6 == 0 {
		goto O
	}
	base.MemoryFill(m, b7+a6, int32(0), h6)
O:
	a7 = b7 + a6
	h7 = 0
	*(*uint8)(unsafe.Add(a, uint32(a7)+7)) = uint8(h7)
	*(*int32)(unsafe.Add(a, uint32(a7)+1)) = h7
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(b3)
	oB = *(*int32)(unsafe.Add(a, uint32(az)+40))
	oC = int32(uint32(oB) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a7)+5)) = uint8(oC)
	oD = *(*int32)(unsafe.Add(a, uint32(az)+40))
	*(*uint8)(unsafe.Add(a, uint32(a7)+6)) = uint8(oD)
	oE = *(*int32)(unsafe.Add(a, uint32(az)+40))
	dR = b7 + h0
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = (oE - dR) & 65535
	m.StepsLeft = b - 1
	oF = Fn12549(m, u, b3)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(u)+18)) = uint16(dR)
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = dR + a6
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(dS)
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(dS)
	h8 = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(h8)
	*(*int32)(unsafe.Add(a, uint32(b5))) = u
	*(*int32)(unsafe.Add(a, uint32(dP))) = Y
	h9 = *(*int32)(unsafe.Add(a, uint32(az)+36))
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = a6 + h9
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = a6 + oH
	oI = h9 - h8
	*(*uint16)(unsafe.Add(a, uint32(u)+26)) = uint16(oI)
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if oJ == dS {
		goto j
	}
	oK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn12567(m, z, oK, 5, oL, c+460)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if ia == 0 {
		goto j
	}
	j2 = ia
bK:
	k = j2
	l = ah + 1
	goto b
E:
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(c8)+24)))
	ga = f7 + mW
	if H == 0 {
		goto a2
	}
	gb = bC + f6
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if gc == 0 {
		goto P
	}
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+28)))
	if gb != mX {
		goto P
	}
	da = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(H+o))) = da
	gd = *(*int32)(unsafe.Add(a, uint32(da)))
	mY = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	mZ = m.T0[mY].(func(*base.Module, int32, int32) int32)(m, e, da)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	m1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(m1)
	*(*int32)(unsafe.Add(a, uint32(H+p))) = mZ
	ge = 16711935
	db = 0
	gl = base.I32_rotr(gd, int32(24))&ge | base.I32_rotr(gd&ge, int32(8))
bL:
	gm = bC - 1
	if db == 0 {
		H = H - 4
		c5 = c5 - 2
		c6 = gl
		bC = gm
		f7 = ga + 4
		goto aR
	}
	eP = db
	j8 = gm
	goto D
P:
	gf = H + o
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	m4 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	gg = 1
	gh = m4 - gc<<(uint(gg)%32) + c5
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(gh+gg))))
	at = m2 + m3&(m5<<8|m6)
	*(*int32)(unsafe.Add(a, uint32(gf))) = at
	gi = *(*int32)(unsafe.Add(a, uint32(at)))
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	aV = m.T0[m7].(func(*base.Module, int32, int32) int32)(m, e, at)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H+p))) = aV
	gj = 16711935
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if m9&12 == 0 {
		goto Q
	}
	na = *(*int32)(unsafe.Add(a, uint32(z)+40))
	nb = *(*int32)(unsafe.Add(a, uint32(e)+56))
	gk = at - nb
	if na < gk+aV {
		goto Q
	}
	if aV != 0 {
		goto bM
	}
bN:
	nc = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(gf))) = C + (at - nc)
Q:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	m.StepsLeft = b - 1
	Fn12648(m, e, gb-nd, aV, c+460)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	nf = *(*int32)(unsafe.Add(a, uint32(c)+460))
	db = nf
	gl = base.I32_rotr(gi&gj, int32(8)) | base.I32_rotr(gi, int32(24))&gj
	goto bL
bM:
	base.MemoryCopy(m, gk+C, at, aV)
	goto bN
a3:
	cA = f
	aI = c
	cB = 7
	cC = 0
	cD = d
	cE = h
	cF = C
	cG = n
	cH = s
	cI = o
	cJ = p
	cK = q
	cL = t
	goto F
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 82620
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 8575412
	gr = 11
	m.StepsLeft = b - 1
	Fn12226(m, gr, 8820247, c+128)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	k = gr
	l = 0
	goto b
a6:
	base.MemoryFill(m, ae+aY<<1, int32(0), gt)
	goto a7
bf:
	nJ = *(*int32)(unsafe.Add(a, uint32(A)+56))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+8))
	*(*int32)(unsafe.Add(a, uint32(gV))) = nK
	dv = dt
	goto M
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 82644
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8575412
	g0 = 11
	m.StepsLeft = b - 1
	Fn12226(m, g0, 8820247, c+112)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	k = g0
	l = 0
	goto b
a8:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(A)+28)))
	if uint32(gs) < uint32(au) {
		goto bO
	}
	if au == 0 {
		di = bI
		goto R
	}
	gu = I + aY<<2
	gv = 0
	if au != 1 {
		goto bP
	}
	bL = bI
	gz = gv
bQ:
	gA = 2
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*int32)(unsafe.Add(a, uint32(gu+gz<<(uint(gA)%32)))) = af + (ns|nt<<8)&bH
	di = bL + gA
R:
	dj = bJ & 3
	dk = aY + au
	if 4 <= uint32(bJ) {
		goto bR
	}
	gH = 0
	dm = dk
bS:
	gI = 2
	dn = I + dm<<(uint(gI)%32)
	do = A + gH<<(uint(gI)%32) + 36
	gJ = dj
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = ny
	gK = 4
	gL = gJ - 1
	if gL != 0 {
		dn = dn + gK
		do = do + gK
		gJ = gL
		goto bT
	}
	dp = dm + dj
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dp
	dq = di
	gM = dp
	goto a9
bP:
	av = bI
	bK = gu
	gw = gv
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(av+1))))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	df = 8
	*(*int32)(unsafe.Add(a, uint32(bK))) = af + (no|np<<(uint(df)%32))&bH
	gx = 4
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(av+3))))
	gy = 2
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(av+gy))))
	*(*int32)(unsafe.Add(a, uint32(bK+gx))) = af + (nq|nr<<(uint(df)%32))&bH
	dg = av + gx
	dh = gw + gy
	if au&65534 != dh {
		av = dg
		bK = bK + df
		gw = dh
		goto bV
	}
	if au&1 == 0 {
		di = dg
		goto R
	}
	bL = dg
	gz = dh
	goto bQ
bR:
	gB = 2
	gC = 0
	bM = gC
	gD = gC
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = bM + (I + dk<<(uint(gB)%32))
	bO = bM + A
	nu = *(*int32)(unsafe.Add(a, uint32(bO+36)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = nu
	gE = 4
	nv = *(*int32)(unsafe.Add(a, uint32(bO+40)))
	*(*int32)(unsafe.Add(a, uint32(bN+gE))) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(bO+44)))
	*(*int32)(unsafe.Add(a, uint32(bN+8))) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(bO+48)))
	*(*int32)(unsafe.Add(a, uint32(bN+12))) = nx
	dl = gD - gE
	gF = bM + 16
	if bJ<<(uint(gB)%32)&1008 != gF {
		bM = gF
		gD = dl
		goto bW
	}
	gG = dk - dl
	if dj == 0 {
		dp = gG
		goto bU
	}
	gH = 0 - dl
	dm = gG
	goto bS
ba:
	bP = dq
	dr = gN
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(bP+1))))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*int32)(unsafe.Add(a, uint32(dr))) = af + (nB|nC<<8)&bH
	gP = dr + 4
	gQ = bP + 2
	if uint32(gQ) < uint32(gO) {
		bP = gQ
		dr = gP
		goto bX
	}
	gR = gP
	goto bb
bd:
	nD = *(*int32)(unsafe.Add(a, uint32(c+408+bG)))
	base.MemoryCopy(m, gU, nD, ds)
	goto be
bi:
	nN = *(*int32)(unsafe.Add(a, uint32(g7-4)))
	dw = bQ - base.B2i32(bT == nN)
	goto bj
bk:
	g8 = 1
	g9 = dw + g8
	ha = g9 << 2
	nO = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(q+ha))) = nO
	*(*int32)(unsafe.Add(a, uint32(ha+n))) = bT + g8
	hb = g9
	goto bl
bm:
	dx = ag + 36
	he = 0
	hf = hd
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nR = *(*int32)(unsafe.Add(a, uint32(dx)))
	nS = *(*int32)(unsafe.Add(a, uint32(ag)+76))
	m.StepsLeft = b - 1
	nT = m.T0[nS].(func(*base.Module, int32, int32) int32)(m, ag, nR)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	hg = nT + hf + 2
	*(*int32)(unsafe.Add(a, uint32(hc))) = hg
	hh = he + 1
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+12)))
	if uint32(hh) < uint32(nV) {
		dx = dx + 4
		he = hh
		hf = hg
		goto bY
	}
	goto bn
bp:
	nW = *(*int32)(unsafe.Add(a, uint32(c+384+bU)))
	bX = nW
	dG = dz
	bY = dy
	goto bx
br:
	if !(4 <= uint32(aa)) {
		*(*int32)(unsafe.Add(a, uint32(hl+ho))) = Y
		*(*int32)(unsafe.Add(a, uint32(dA))) = 0
		dD = aa + hk
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 82747
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8575412
	hp = 11
	m.StepsLeft = b - 1
	Fn12226(m, hp, 8820247, c+96)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	k = hp
	l = 0
	goto b
bt:
	hs = hr
	goto bu
bv:
	hv = hu
	goto bw
bZ:
	if aa != 0 {
		goto b0
	}
	hD = 0
b1:
	if bZ <= hD {
		goto b2
	}
	hF = aa + 1
	if hF < bY {
		aa = hF
		dy = bY
		goto bo
	}
	x = bY
	goto bA
by:
	hw = c + 384 + bU
	bZ = bX
	hx = dG
	b0 = hj + bX<<1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if hy != 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	n3 = Fn12687(m, c+224, bZ)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	hz = n3
b5:
	hA = hz + 2
	dH = hA + hx
	if a1 < dH {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dH
	a2 = bZ + 1
	*(*int32)(unsafe.Add(a, uint32(hw))) = a2
	if J != 0 {
		dI = hA
		goto S
	}
	if Y <= a2 {
		dI = 0
		goto S
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(b0+2))))
	if hB != 0 {
		goto b6
	}
	m.StepsLeft = b - 1
	n5 = Fn12687(m, c+224, a2)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	hC = n5
b7:
	dI = hC + 2
S:
	n7 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = n7 - dI
	if a2 != Y {
		bZ = a2
		hx = dH
		b0 = b0 + 2
		goto b3
	}
	goto bz
b4:
	hz = hy
	goto b5
b6:
	hC = hB
	goto b7
b0:
	n8 = *(*int32)(unsafe.Add(a, uint32(hw-4)))
	hD = n8
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 82780
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8575412
	hE = 11
	m.StepsLeft = b - 1
	Fn12226(m, hE, 8820247, c+80)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	k = hE
	l = 0
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 82824
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8575412
	j7 = 11
	m.StepsLeft = b - 1
	Fn12226(m, j7, 8820247, c+16)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	k = j7
	l = 0
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(hO))) = j4
	*(*int32)(unsafe.Add(a, uint32(hK))) = j5
	if ax != 1 {
		goto b9
	}
	j6 = 0
ca:
	if j6 < j3 {
		ax = hM
		goto bB
	}
	goto b8
U:
	j3 = dL
	j4 = b2
	j5 = b1
	goto T
bC:
	hH = 2
	hI = ax << (uint(hH) % 32)
	hJ = c + 320
	hK = hI + hJ
	oa = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = 1
	hM = ax - hL
	hN = hM << (uint(hH) % 32)
	hO = hJ + hN
	ob = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = c + 384 + hN
	dJ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hQ = dJ - J
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(ae+hQ<<(uint(hL)%32)))))
	if oc == 0 {
		goto cb
	}
cc:
	if ax != a3 {
		goto cd
	}
	hR = 0
ce:
	dK = hj + dJ<<1
	b1 = oa
	dL = dJ
	b2 = ob
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = dL - 1
	hS = dK - 2
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(hS))))
	if hT == 0 {
		goto cg
	}
	dM = hT
ch:
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(dK+(0-J<<(uint(hG)%32))))))
	if b1 == 0 {
		goto ci
	}
	if bA != 0 {
		goto U
	}
	hV = hU + b1 + 2
	if b2+hR-dM < hV {
		goto U
	}
	dN = hV
cj:
	*(*int32)(unsafe.Add(a, uint32(hP))) = a4
	hW = b2 - dM - 2
	hX = 1
	if hX < a4+hX {
		dK = hS
		b1 = dN
		dL = a4
		b2 = hW
		goto cf
	}
	j3 = a4
	j4 = hW
	j5 = dN
	goto T
cb:
	m.StepsLeft = b - 1
	od = Fn12687(m, c+224, hQ)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	goto cc
cd:
	hR = -2
	goto ce
cg:
	m.StepsLeft = b - 1
	of = Fn12687(m, c+224, a4)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	dM = of
	goto ch
ci:
	dN = hU + 2
	goto cj
k:
	iB = c + 416
	iC = *(*int32)(unsafe.Add(a, uint32(iB+cf<<2)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	iE = 16711935
	*(*int32)(unsafe.Add(a, uint32(c3))) = base.I32_rotr(iD&iE, int32(8)) | base.I32_rotr(iD, int32(24))&iE
	if d6|base.B2i32(j == bB) == 0 {
		goto ck
	}
cl:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	d7 = 0
	if base.B2i32(pl == d7)|base.B2i32(Y <= d7) == d7 {
		goto cm
	}
	iT = Y
cn:
	if d5 == 0 {
		goto V
	}
	iU = 0
	pE = *(*int32)(unsafe.Add(a, uint32(c)+236))
	iV = *(*int32)(unsafe.Add(a, uint32(c)+232))
	eh = iU
	cm = iU
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = eh + C
	iW = 2
	iX = cm << (uint(iW) % 32)
	aA = *(*int32)(unsafe.Add(a, uint32(iX+(c+384))))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(pE+aA<<1))))
	iZ = iY + bE
	ei = *(*int32)(unsafe.Add(a, uint32(iV+aA<<(uint(iW)%32))))
	bb = *(*int32)(unsafe.Add(a, uint32(c+416+iX)))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if pF == 0 {
		goto cp
	}
	if J != 0 {
		goto cq
	}
	jd = 4
	er = ei - jd
	if iY != jd {
		cq = aj
		aC = er
		cr = aA
		aD = iZ
		goto l
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	p5 = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, e, er)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	cq = aj
	aC = er
	cr = aA
	aD = p5
l:
	et = n
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(et)))
	je = et + 4
	if p7 <= cr {
		et = je
		goto cr
	}
	jf = *(*int32)(unsafe.Add(a, uint32(je-28)))
	if base.B2i32(uint32(aC) < uint32(jf))&base.B2i32(uint32(jf) < uint32(aC+aD)) == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 83063
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8575412
	ji = 11
	m.StepsLeft = b - 1
	Fn12226(m, ji, 8820247, c+32)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	k = ji
	l = j
	goto b
bD:
	hY = 0
	j = hY
	d5 = hY
	d6 = b3 & 8
	cf = -1
	goto k
bE:
	h0 = hZ
	goto bF
ct:
	ic = x & 3
	id = 0
	if 4 <= uint32(x) {
		goto cu
	}
	ii = id
cv:
	ij = ii << 2
	dW = ij + (c + 416)
	dX = c + 288 + ij
	ik = ic
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = *(*int32)(unsafe.Add(a, uint32(dW)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+4))
	*(*int32)(unsafe.Add(a, uint32(dX))) = oW
	il = 4
	im = ik - 1
	if im != 0 {
		dW = dW + il
		dX = dX + il
		ik = im
		goto cw
	}
cx:
	in = 1
	if x == in {
		goto cy
	}
	K = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 1
	a8 = K + io
	if (a3-K)&io != 0 {
		goto cA
	}
	dY = a8
	dZ = K
cB:
	if K != x-2 {
		goto cC
	}
	d3 = dZ
cD:
	if K != d3 {
		goto cE
	}
cF:
	if a8 != a3 {
		K = a8
		goto cz
	}
	j = x
	d5 = 1
	d6 = dO
	cf = a3
	goto k
j:
	dT = 4
	ib = ah + 1
	if x != ib {
		ah = ib
		b4 = b4 + dT
		b5 = b5 + dT
		dP = dP + dT
		goto bG
	}
	goto ct
cG:
	if ab != 0 {
		j2 = ab
		goto bK
	}
	goto j
bH:
	b6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = h1
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = b6
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+28)))
	if oi&4 == h1 {
		goto W
	}
	oj = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	ok = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if uint32(oj) < uint32(ok) {
		goto W
	}
	ol = *(*int32)(unsafe.Add(a, uint32(a5)+104))
	if ol == 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	om = Fn12318(m, ay)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	ab = om
h:
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = ab
	ou = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+32))
	if ah == ao-aU {
		goto cI
	}
	h3 = 1
cJ:
	if base.B2i32(ov == h3)|ab != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 82857
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8575412
	h4 = 11
	m.StepsLeft = b - 1
	Fn12226(m, h4, 8820247, c - -64)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	k = h4
	l = ah + 1
	goto b
W:
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	if h2 != 0 {
		ab = h2
		goto h
	}
	oo = *(*int32)(unsafe.Add(a, uint32(a5)+156))
	op = *(*int32)(unsafe.Add(a, uint32(a5)+168))
	if uint32(op) < uint32(oo) {
		goto cK
	}
	m.StepsLeft = b - 1
	os = Fn12320(m, ay)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ab = os
	goto h
cH:
	ab = 0
	goto h
cK:
	m.StepsLeft = b - 1
	oq = Fn12319(m, ay)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	ab = oq
	goto h
cI:
	h3 = 2
	goto cJ
bI:
	h5 = 1
	goto bJ
cu:
	b8 = 0
	ie = id
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = c + 288 + b8
	ca = c + 416 + b8
	oN = *(*int32)(unsafe.Add(a, uint32(ca)))
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+4))
	*(*int32)(unsafe.Add(a, uint32(b9))) = oO
	dU = 4
	oP = *(*int32)(unsafe.Add(a, uint32(ca+dU)))
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+4))
	*(*int32)(unsafe.Add(a, uint32(b9+dU))) = oQ
	ig = 8
	oR = *(*int32)(unsafe.Add(a, uint32(ca+ig)))
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+4))
	*(*int32)(unsafe.Add(a, uint32(b9+ig))) = oS
	ih = 12
	oT = *(*int32)(unsafe.Add(a, uint32(ca+ih)))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	*(*int32)(unsafe.Add(a, uint32(b9+ih))) = oU
	dV = ie + dU
	if x&2147483644 != dV {
		b8 = b8 + 16
		ie = dV
		goto cL
	}
	if ic == 0 {
		goto cx
	}
	ii = dV
	goto cv
cy:
	j = in
	d5 = 0
	d6 = dO
	cf = 0
	goto k
cA:
	ip = c + 416
	iq = 2
	oX = *(*int32)(unsafe.Add(a, uint32(ip+a8<<(uint(iq)%32))))
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(K<<(uint(iq)%32)+ip)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	if uint32(oY) < uint32(o0) {
		goto cM
	}
	ir = K
cN:
	dY = K + 2
	dZ = ir
	goto cB
cM:
	ir = a8
	goto cN
cC:
	cb = dY
	cc = c + 416 + dY<<2
	d0 = dZ
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+4))
	is = c + 416
	o3 = *(*int32)(unsafe.Add(a, uint32(is+d0<<2)))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+4))
	if uint32(o2) < uint32(o4) {
		goto cP
	}
	d1 = d0
cQ:
	o5 = *(*int32)(unsafe.Add(a, uint32(cc+4)))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(d1<<2+is)))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+4))
	if uint32(o6) < uint32(o8) {
		goto cR
	}
	d2 = d1
cS:
	it = cb + 2
	if it != x {
		cb = it
		cc = cc + 8
		d0 = d2
		goto cO
	}
	d3 = d2
	goto cD
cP:
	d1 = cb
	goto cQ
cR:
	d2 = cb + 1
	goto cS
cE:
	iu = c + 416
	iv = 2
	cd = *(*int32)(unsafe.Add(a, uint32(iu+K<<(uint(iv)%32))))
	d4 = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(d4)+28)))
	ce = *(*int32)(unsafe.Add(a, uint32(d3<<(uint(iv)%32)+iu)))
	pa = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(pa)+28)))
	*(*uint16)(unsafe.Add(a, uint32(d4)+28)) = uint16(iw)
	ix = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	pb = *(*int32)(unsafe.Add(a, _consts[32]))
	pc = *(*int32)(unsafe.Add(a, uint32(z)+36))
	pd = base.I32_div_u_s(pb, pc)
	m.StepsLeft = b - 1
	Fn12565(m, d4, pd+1)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	*(*uint16)(unsafe.Add(a, uint32(iz)+28)) = uint16(o9)
	m.StepsLeft = b - 1
	Fn12565(m, iz, iy)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	*(*uint16)(unsafe.Add(a, uint32(iA)+28)) = uint16(iw)
	m.StepsLeft = b - 1
	Fn12565(m, iA, ix)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = ix
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = iy
	goto cF
ck:
	ph = *(*int32)(unsafe.Add(a, uint32(iC)+56))
	if bB < j {
		goto cT
	}
	iF = c + 448
cU:
	pi = *(*int32)(unsafe.Add(a, uint32(v<<2+iF)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+56))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+8))
	*(*int32)(unsafe.Add(a, uint32(ph)+8)) = pk
	goto cl
cT:
	iF = iB
	goto cU
cm:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+416))
	pm = int32(*(*uint16)(unsafe.Add(a, uint32(cg)+24)))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+12)))
	ch = 0
	iG = cg
	Z = ch
	ci = ch
	iH = cg
	cj = ch
	d8 = pm + pn
	d9 = Y
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	po = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if Z == d8 {
		goto cW
	}
	ck = ci
	a9 = iH
	iL = d8
cX:
	cl = *(*int32)(unsafe.Add(a, uint32(po+Z<<2)))
	pr = *(*int32)(unsafe.Add(a, uint32(c+384+cj<<2)))
	if pr == Z {
		goto cY
	}
	ai = iG
	ee = cj
cZ:
	if j <= ck {
		goto m
	}
	ps = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(c+288+ck<<2)))
	if ps != pt {
		goto m
	}
	pu = *(*int32)(unsafe.Add(a, uint32(a9)+56))
	if uint32(cl) < uint32(pu) {
		goto m
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a9)+60))
	if uint32(cl) < uint32(pv) {
		ef = ai
		eg = ee
		ba = d9
		goto X
	}
m:
	if dd == 0 {
		goto c0
	}
c1:
	py = *(*int32)(unsafe.Add(a, uint32(c)+236))
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(py+Z<<1))))
	if iP != 0 {
		goto c2
	}
	m.StepsLeft = b - 1
	pz = Fn12687(m, c+224, Z)
	a = m.M
	b = m.StepsLeft
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	iQ = pz
c3:
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+16)))
	if uint32(pB) < uint32(iQ) {
		goto c4
	}
c5:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if iR != 0 {
		k = iR
		l = j
		goto b
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+224))
	ef = ai
	eg = ee
	ba = pD
X:
	iS = Z + 1
	if iS < ba {
		iG = ef
		Z = iS
		ci = ck
		iH = a9
		cj = eg
		d8 = iL
		d9 = ba
		goto cV
	}
	iT = ba
	goto cn
cW:
	ea = ci<<2 + 4
	iI = ci
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = iI + 1
	if eb < j {
		goto c7
	}
	iJ = c + 448
c8:
	ec = *(*int32)(unsafe.Add(a, uint32(iJ+ea)))
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(ec)+24)))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+12)))
	iK = Z + base.B2i32(J == ch) + pp + pq
	if Z == iK {
		ea = ea + 4
		iI = eb
		goto c6
	}
	ck = eb
	a9 = ec
	iL = iK
	goto cX
c7:
	iJ = c + 416
	goto c8
cY:
	ed = cj + 1
	iM = *(*int32)(unsafe.Add(a, uint32(c+416+ed<<2)))
	if J == 0 {
		ef = iM
		eg = ed
		ba = d9
		goto X
	}
	ai = iM
	ee = ed
	goto cZ
c0:
	iN = *(*int32)(unsafe.Add(a, uint32(cl)))
	iO = 16711935
	pw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	m.StepsLeft = b - 1
	Fn12567(m, z, base.I32_rotr(iN&iO, int32(8))|base.I32_rotr(iN, int32(24))&iO, 5, pw, c+460)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	goto c1
c2:
	iQ = iP
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn12569(m, ai, a9, cl, c+460)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	goto c5
V:
	jj = 1 - j
	if jj < j {
		goto c9
	}
da:
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = 0
	if cV != 1 {
		goto n
	}
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if q1 != 0 {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+416))
	q2 = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if q2 < q3 {
		goto n
	}
	m.StepsLeft = b - 1
	q4 = Fn12650(m, aG, -1)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = q4
	m.StepsLeft = b - 1
	Fn12685(m, aG, e, c+460)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+460))
	if jR != 0 {
		aH = jR
		goto i
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(aG)+52))
	q8 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.StepsLeft = b - 1
	q9 = Fn12654(m, q7, aG, q8)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	aH = q9
i:
	if v < j {
		k = aH
		l = j
		goto b
	}
	if v < x {
		goto db
	}
	jX = v
dc:
	eL = c + 448 + j<<2
	eM = aH
	jY = jX + 1
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eM == 0 {
		goto de
	}
	eO = eM
df:
	jZ = jY - 1
	if j != jZ {
		eL = eL + 4
		eM = eO
		jY = jZ
		goto dd
	}
	k = eO
	l = j
	goto b
cp:
	pG = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	pH = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(pG)+8)) = pH
	cq = aj
	aC = ei
	cr = aA
	aD = iZ
	goto l
o:
	cq = 0
	aC = aj
	cr = i0
	aD = es
	goto l
cq:
	i0 = aA - 1
	pI = *(*int32)(unsafe.Add(a, uint32(iV+i0<<2)))
	pJ = *(*int32)(unsafe.Add(a, uint32(bb)+80))
	m.StepsLeft = b - 1
	m.T0[pJ].(func(*base.Module, int32, int32, int32))(m, bb, pI, c+200)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	D = aj + 4
	B = *(*int64)(unsafe.Add(a, uint32(c)+200))
	if uint64(B) <= 127 {
		goto dg
	}
	if uint64(B) <= 16383 {
		goto dh
	}
	if uint64(B) <= 72057594037927935 {
		goto di
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(B)
	eq = base.I32_wrap_i64(B)
	ac = 128
	pW = int32(uint32(eq)>>8) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+7)) = uint8(pW)
	pX = int32(uint32(eq)>>15) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+6)) = uint8(pX)
	pY = int32(uint32(eq)>>22) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+5)) = uint8(pY)
	pZ = base.I32_wrap_i64(int64(uint64(B)>>29)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+4)) = uint8(pZ)
	p0 = base.I32_wrap_i64(int64(uint64(B)>>36)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+3)) = uint8(p0)
	p1 = base.I32_wrap_i64(int64(uint64(B)>>43)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(p1)
	p2 = base.I32_wrap_i64(int64(uint64(B)>>50)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D)+1)) = uint8(p2)
	p3 = base.I32_wrap_i64(int64(uint64(B)>>57)) | ac
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(p3)
	jc = 9
dj:
	es = jc + 4
	goto o
dg:
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(B)
	es = 5
	goto o
dh:
	i1 = base.I32_wrap_i64(B)
	pL = i1 & 127
	*(*uint8)(unsafe.Add(a, uint32(aj)+5)) = uint8(pL)
	pM = int32(uint32(i1)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aj)+4)) = uint8(pM)
	es = 6
	goto o
di:
	pN = m.G0
	bc = pN - 16
	fa = B
	bd = 1
	ej = bc + 3
	cn = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pO = base.I32_wrap_i64(fa) | 128
	*(*uint8)(unsafe.Add(a, uint32(cn+(bc+6)))) = uint8(pO)
	ek = 1
	el = cn + ek
	kr = int64(uint64(fa) >> 7)
	if kr != 0 {
		fa = kr
		bd = bd + ek
		ej = ej + ek
		cn = el
		goto dk
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+6)))
	pQ = pP & 127
	*(*uint8)(unsafe.Add(a, uint32(bc)+6)) = uint8(pQ)
	i2 = bd & 3
	i3 = 0
	if 4 <= uint32(bd) {
		goto dl
	}
	i8 = cn
	i9 = i3
dm:
	en = D + i9
	eo = bc + 6 + i8
	ja = i2
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(pV)
	ep = 1
	jb = ja - ep
	if jb != 0 {
		en = en + ep
		eo = eo - ep
		ja = jb
		goto dn
	}
do:
	jc = el
	goto dj
dl:
	aB = ej
	em = i3
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = D + em
	i4 = 3
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(aB+i4))))
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(pR)
	i5 = 1
	i6 = 2
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(aB+i6))))
	*(*uint8)(unsafe.Add(a, uint32(co+i5))) = uint8(pS)
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(aB+i5))))
	*(*uint8)(unsafe.Add(a, uint32(co+i6))) = uint8(pT)
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(co+i4))) = uint8(pU)
	i7 = 4
	cp = em + i7
	if bd&-4 != cp {
		aB = aB - i7
		em = cp
		goto dp
	}
	if i2 == 0 {
		goto do
	}
	i8 = cp ^ -1 + el
	i9 = cp
	goto dm
cs:
	p8 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	jg = Fn12652(m, e, cm+aU, aC, aD, cq, p8)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if jg != 0 {
		k = jg
		l = j
		goto b
	}
	jh = cm + 1
	if jh == cf {
		goto V
	}
	eh = eh + aD
	cm = jh
	goto co
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8942526
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8575412
	j1 = 11
	m.StepsLeft = b - 1
	Fn12226(m, j1, 8820247, c+48)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	k = j1
	l = j
	goto b
c9:
	jk = base.B2i32(J == 0)
	jl = *(*int32)(unsafe.Add(a, uint32(c)+232))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+228))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+236))
	qb = *(*int32)(unsafe.Add(a, uint32(c)+384))
	aF = jj
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = aF >> 31
	be = aF ^ jm - jm
	jn = be + (c + 308)
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	if qc != 0 {
		goto Z
	}
	if aF < 0 {
		goto dr
	}
	if aF != 0 {
		goto aa
	}
	jp = 0
	w = qb
	y = jp
	ad = jp
ds:
	ju = be << 2
	i = *(*int32)(unsafe.Add(a, uint32(ju+(c+416))))
	qi = *(*int32)(unsafe.Add(a, uint32(i)+64))
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	ev = *(*int32)(unsafe.Add(a, uint32(i)+56))
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(i)+24)))
	if y <= ad {
		ct = cs
		goto ab
	}
	m.StepsLeft = b - 1
	ew = Fn12688(m, i, ad, y-ad, c+224)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	if cs < ew {
		goto dt
	}
	ex = cs - ew
	jv = ex << 1
	if jv == 0 {
		ct = ex
		goto ab
	}
	jw = *(*int32)(unsafe.Add(a, uint32(i)+64))
	base.MemoryCopy(m, jw, jw+ew<<1, jv)
	ct = ex
ab:
	jx = cs + ad + qk
	ey = w + y
	if ey < jx {
		goto du
	}
	cu = ct
dv:
	bf = qj + ev
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+5)))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+6)))
	ez = 1
	eA = ev + (qo<<8|qp-ez)&65535 + ez
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = eA
	cv = qi + w<<(uint(ez)%32)
	if uint32(eA) < uint32(cv) {
		goto f
	}
	qq = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(qq) < uint32(eA) {
		goto f
	}
	if y < ad {
		goto dw
	}
	eC = cu
dx:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if jA != 0 {
		goto dy
	}
	cy = eC
dz:
	qB = *(*int32)(unsafe.Add(a, uint32(i)+64))
	m.StepsLeft = b - 1
	qC = Fn12689(m, i, cv, c+200, qB+cy<<1, cy+y, w-cy, c+224)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	if qC != 0 {
		goto f
	}
	qE = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(qE)
	*(*uint16)(unsafe.Add(a, uint32(i)+24)) = uint16(w)
	eH = 8
	qF = int32(uint32(w) >> (uint(eH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bf)+3)) = uint8(qF)
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	*(*uint8)(unsafe.Add(a, uint32(bf)+4)) = uint8(qG)
	qH = *(*int32)(unsafe.Add(a, uint32(c)+200))
	jG = qH - ev
	qI = jG<<(uint(eH)%32) | int32(uint32(jG&65280)>>(uint(eH)%32))
	*(*uint16)(unsafe.Add(a, uint32(bf)+5)) = uint16(qI)
dA:
	qZ = 1
	*(*uint8)(unsafe.Add(a, uint32(jn))) = uint8(qZ)
	q0 = *(*int32)(unsafe.Add(a, uint32(c+320+ju)))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = a1 - q0
Z:
	jQ = aF + 1
	if jQ != j {
		aF = jQ
		goto dq
	}
	goto da
aa:
	jq = be << 2
	jr = jq + (c + 384)
	qf = *(*int32)(unsafe.Add(a, uint32(jr)))
	qg = *(*int32)(unsafe.Add(a, uint32(jr-4)))
	js = qg + jk
	if uint32(be) <= uint32(v) {
		goto dB
	}
	jt = iT
dC:
	w = qf - js
	y = js
	ad = jt
	goto ds
dr:
	jo = be<<2 - 4
	qd = *(*int32)(unsafe.Add(a, uint32(jo+(c+352))))
	qe = *(*int32)(unsafe.Add(a, uint32(c+384+jo)))
	if qd < qe {
		goto Z
	}
	goto aa
dB:
	qh = *(*int32)(unsafe.Add(a, uint32(c+jq+348)))
	jt = qh + jk
	goto dC
dt:
	j0 = 82077
	goto Y
du:
	m.StepsLeft = b - 1
	qm = Fn12688(m, i, ey, jx-ey, c+224)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	cu = ct - qm
	goto dv
f:
	if w <= 0 {
		goto dD
	}
	if w&1 != 0 {
		goto dE
	}
	jJ = w
	eI = y
dF:
	if w != 1 {
		goto dG
	}
dH:
	m.StepsLeft = b - 1
	jP = Fn12686(m, c+224, y, w, i)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if jP != 0 {
		k = jP
		l = j
		goto b
	}
	goto dA
dw:
	jy = ad - y
	if w < jy {
		goto dI
	}
	cw = jy
dJ:
	eB = *(*int32)(unsafe.Add(a, uint32(i)+64))
	jz = cu << 1
	if jz != 0 {
		goto dK
	}
dL:
	m.StepsLeft = b - 1
	qr = Fn12689(m, i, cv, c+200, eB, y, cw, c+224)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if qr != 0 {
		goto f
	}
	eC = cu + cw
	goto dx
dI:
	cw = w
	goto dJ
dK:
	base.MemoryCopy(m, eB+cw<<1, eB, jz)
	goto dL
dy:
	bg = eC
	eD = i + 28
	jB = 0
	jC = jA
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	cx = ad + qt
	bh = cx - y
	jD = 0
	if base.B2i32(bh < jD)|base.B2i32(w <= bh) == jD {
		goto dN
	}
	eF = bg
	eG = jC
dO:
	jF = jB + 1
	if uint32(jF) < uint32(eG) {
		bg = eF
		eD = eD + 2
		jB = jF
		jC = eG
		goto dM
	}
	cy = eF
	goto dz
dN:
	qu = *(*int32)(unsafe.Add(a, uint32(i)+64))
	eE = qu + bh<<1
	if bg <= bh {
		goto ac
	}
	jE = (bg - bh) << 1
	if jE == 0 {
		goto ac
	}
	base.MemoryCopy(m, eE+2, eE, jE)
ac:
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(eu+cx<<1))))
	if qv == 0 {
		goto dP
	}
dQ:
	m.StepsLeft = b - 1
	qy = Fn12689(m, i, cv, c+200, eE, cx, 1, c+224)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	if qy != 0 {
		goto f
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	eF = bg + 1
	eG = qA
	goto dO
dP:
	m.StepsLeft = b - 1
	qw = Fn12687(m, c+224, cx)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	goto dQ
dD:
	j0 = 82155
	goto Y
dE:
	jH = eu + y<<1
	qJ = int32(*(*uint16)(unsafe.Add(a, uint32(jH))))
	if qJ == 0 {
		goto dR
	}
dS:
	jI = 1
	jJ = w - jI
	eI = y + jI
	goto dF
dR:
	qK = *(*int32)(unsafe.Add(a, uint32(jl+y<<2)))
	qL = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	m.StepsLeft = b - 1
	qM = m.T0[qL].(func(*base.Module, int32, int32) int32)(m, aE, qK)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(jH))) = uint16(qM)
	goto dS
dG:
	jK = 2
	bi = eu + eI<<1
	cz = jl + eI<<(uint(jK)%32)
	jL = jJ + jK
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if qO == 0 {
		goto dU
	}
dV:
	jM = bi + 2
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(jM))))
	if qT == 0 {
		goto dW
	}
dX:
	jN = 2
	jO = jL - jN
	if jN < jO {
		bi = bi + 4
		cz = cz + 8
		jL = jO
		goto dT
	}
	goto dH
dU:
	qP = *(*int32)(unsafe.Add(a, uint32(cz)))
	qQ = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	m.StepsLeft = b - 1
	qR = m.T0[qQ].(func(*base.Module, int32, int32) int32)(m, aE, qP)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(bi))) = uint16(qR)
	goto dV
dW:
	qU = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	qV = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	m.StepsLeft = b - 1
	qW = m.T0[qV].(func(*base.Module, int32, int32) int32)(m, aE, qU)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(jM))) = uint16(qW)
	goto dX
n:
	eJ = 0
	if x <= eJ {
		aH = eJ
		goto i
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if base.B2i32(rb == 0)|dd != 0 {
		aH = eJ
		goto i
	}
	eK = c + 416
	jS = j
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = *(*int32)(unsafe.Add(a, uint32(eK)))
	rc = *(*int32)(unsafe.Add(a, uint32(jT)+56))
	jU = *(*int32)(unsafe.Add(a, uint32(rc)+8))
	jV = 16711935
	rd = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	m.StepsLeft = b - 1
	Fn12567(m, z, base.I32_rotr(jU&jV, int32(8))|base.I32_rotr(jU, int32(24))&jV, 5, rd, c+460)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	jW = jS - 1
	if jW != 0 {
		eK = eK + 4
		jS = jW
		goto dY
	}
	rf = *(*int32)(unsafe.Add(a, uint32(c)+460))
	aH = rf
	goto i
db:
	jX = x
	goto dc
de:
	eN = *(*int32)(unsafe.Add(a, uint32(eL)))
	rg = *(*int32)(unsafe.Add(a, uint32(eN)+52))
	rh = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	m.StepsLeft = b - 1
	ri = Fn12654(m, rg, eN, rh)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	eO = ri
	goto df
b9:
	rl = *(*int32)(unsafe.Add(a, uint32(c+hI+376)))
	j6 = rl
	goto ca
aS:
	ro = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	rp = m.T0[ro].(func(*base.Module, int32) int32)(m, eR)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	rr = 57636660
	rs = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = rs - rp
	rt = 57636696
	ru = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = ru - 1
	goto aT
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	ry = *(*int32)(unsafe.Add(a, uint32(cM)+144))
	*(*int32)(unsafe.Add(a, uint32(cM)+144)) = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	*(*int32)(unsafe.Add(a, uint32(cM)+128)) = rz - 1
	goto G
aX:
	cN = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	rC = *(*int32)(unsafe.Add(a, uint32(cN)+144))
	*(*int32)(unsafe.Add(a, uint32(cN)+144)) = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = rC
	rD = *(*int32)(unsafe.Add(a, uint32(cN)+128))
	*(*int32)(unsafe.Add(a, uint32(cN)+128)) = rD - 1
	goto I
K:
	rO = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	rP = m.T0[rO].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	rR = 57636668
	rS = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = rS - rP
	rT = *(*int32)(unsafe.Add(a, _consts[27]))
	if rT != 0 {
		goto dZ
	}
d0:
	r1 = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	m.T0[r1].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto J
dZ:
	rU = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	rV = m.T0[rU].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	rX = 57636660
	rY = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = rY - rV
	rZ = 57636696
	r0 = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = r0 - 1
	goto d0
aD:
	cO = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	r5 = *(*int32)(unsafe.Add(a, uint32(cO)+144))
	*(*int32)(unsafe.Add(a, uint32(cO)+144)) = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+16)) = r5
	r6 = *(*int32)(unsafe.Add(a, uint32(cO)+128))
	*(*int32)(unsafe.Add(a, uint32(cO)+128)) = r6 - 1
	goto aE
r:
	sj = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	sk = m.T0[sj].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	sm = 57636668
	sn = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[30])) = sn - sk
	so = *(*int32)(unsafe.Add(a, _consts[27]))
	if so != 0 {
		goto d1
	}
d2:
	sw = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	m.T0[sw].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	goto q
d1:
	sp = *(*int32)(unsafe.Add(a, _consts[29]))
	m.StepsLeft = b - 1
	sq = m.T0[sp].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	ss = 57636660
	st = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = st - sq
	su = 57636696
	sv = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = sv - 1
	goto d2
}
func Fn16158(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gL, gM, qH, qI, bK, qJ, dn, bL, gN, do, dp, c, qK, dq, gO, qL int32
	var qM, qN, qO, j, qP, qQ, qR, gP, qS, qT, bM, gQ, qU, bN, gR, qV int32
	var qW, gS, qX, dr, qY, ds, Q, qZ, q0, q1, dt, q2, q3, q4, q5, q6 int32
	var gT, q7, gU, gV, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj int32
	var rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, du, gW, gX, gY int32
	var dv, bO, rw, rx, q, ry, rz, g, au, h, gZ, r, n, G, H, rA int32
	var g0, g1, bP, rB, g2, g3, g4, rC, g5, g6, g7, rD, g8, g9, ha, hb int32
	var rE, hc, hd, he, rF, hf, hg, hh, rG, hi, hj, hk, rH, hl, rI, hm int32
	var R, hn, N, ho, hp, av, aw, aU, rJ, hq, hr, dw, rK, hs, ht, hu int32
	var rL, hv, hw, rM, rN, hx, ax, hy, bQ, bR, dx, bS, rO, hz, hA, dy int32
	var hB, rP, rQ, hC, aV, aW, hD, bT, hE, bU, hF, hG, s, t, u, O int32
	var hH, rR, dz, dA, hI, rS, rT, rU, d, bV, rV, k, dB, hJ, rW, rX int32
	var rY, bW, aX, hK, S, rZ, T, dC, ay, r0, hL, hM, dD, dE, dF, dG int32
	var r1, hN, hO, hP, dH, dI, bX, bY, r2, hQ, r3, hR, hS, aY, r4, r5 int32
	var r6, r7, hT, hU, hV, dJ, aZ, a0, r8, hW, r9, hX, sa, hY, hZ, h0 int32
	var h1, h2, dK, U, V, sb, h3, sc, h4, sd, h5, se, h6, sf, h7, sg int32
	var h8, h9, a1, bZ, sh, si, sj, b0, sk, dL, sl, ia, ib, ic, dM, b1 int32
	var sm, sn, id, so, a2, sp, sq, sr, ie, az, dN, P, I, dO, W, ss int32
	var dP, X, st, ig, ih, su, ii, ij, sv, ik, il, sw, im, in, sx, io int32
	var ip, sy, iq, ir, sz, sA, is, a3, aA, aB, b2, sB, it, sC, iu, iv int32
	var sD, iw, ix, sE, sF, iy, iz, b3, dQ, b4, sG, iA, iB, sH, sI, iC int32
	var iD, v, w, sJ, iE, iF, dR, iG, sK, a4, sL, iH, sM, sN, sO, b5 int32
	var iI, x, iJ, iK, sP, sQ, iL, sR, iM, sS, iN, iO, sT, iP, sU, iQ int32
	var sV, iR, sW, iS, iT, iU, iV, a5, iW, iX, sX, sY, iY, sZ, b6, dS int32
	var y, iZ, i0, i1, s0, i2, s1, i3, i4, dT, i5, s2, aC, i6, b7, dU int32
	var i7, i8, i9, ja, dV, jb, jc, jd, b8, je, jf, jg, dW, dX, jh, ji int32
	var jj, jk, jl, jm, jn, jo, s3, b9, jp, jq, ca, dY, dZ, jr, d0, d1 int32
	var js, aD, d2, jt, s4, ju, jv, jw, jx, jy, jz, jA, jB, jC, a6, d3 int32
	var d4, jD, d5, d6, s5, s6, jE, aE, d7, jF, s7, jG, jH, d8, jI, s8 int32
	var jJ, jK, jL, s9, d9, ta, aj, tb, aF, tc, z, jM, td, jN, te, jO int32
	var tf, jP, tg, jQ, th, ti, jR, jS, ak, tj, tk, tl, J, jT, tm, tn int32
	var jU, to, tp, jV, jW, tq, jX, Y, tr, jY, A, jZ, j0, ts, tt, j1 int32
	var tu, j2, tv, j3, j4, tw, j5, tx, j6, ty, j7, tz, j8, j9, ka, a7 int32
	var kb, kc, kd, tA, tB, ke, a8, kf, tC, kg, kh, tD, ki, kj, ea, tE int32
	var tF, a9, cb, tG, Z, tH, kk, al, kl, tI, cc, tJ, eb, km, tK, tL int32
	var kn, tM, tN, ko, tO, tP, kp, kq, kr, cd, ks, tQ, tR, kt, ku, B int32
	var kv, tS, aa, tT, kw, tU, tV, kx, tW, tX, ky, tY, tZ, kz, t0, t1 int32
	var kA, t2, t3, kB, t4, t5, kC, t6, t7, kD, kE, kF, ba, kG, t8, kH int32
	var t9, kI, kJ, ua, ub, kK, ab, uc, kL, am, kM, ud, ce, ue, kN, kO int32
	var uf, ug, kP, uh, ui, kQ, kR, uj, uk, kS, kT, kU, cf, kV, ul, um int32
	var kW, kX, C, kY, un, ac, uo, kZ, up, uq, k0, ur, us, k1, ut, uu int32
	var k2, uv, uw, k3, ux, uy, k4, k5, uz, uA, k6, uB, uC, k7, k8, k9 int32
	var bb, la, uD, lb, uE, lc, ld, uF, uG, le, lf, uH, ad, ec, l, uI int32
	var lg, D, lh, li, uJ, uK, lj, lk, uL, ll, uM, lm, uN, ln, uO, lo int32
	var uP, lp, uQ, lq, lr, ls, lt, bc, lu, uR, uS, lv, lw, E, lx, ly int32
	var uT, uU, lz, uV, lA, uW, lB, uX, lC, uY, lD, uZ, lE, u0, lF, lG int32
	var lH, lI, bd, lJ, u1, u2, lK, lL, an, u3, lM, u4, lN, u5, lO, u6 int32
	var lP, lQ, be, u7, u8, lR, ao, u9, lS, va, lT, vb, lU, vc, lV, lW int32
	var bf, vd, ve, vf, lX, vg, aG, vh, cg, lY, ap, lZ, vi, ch, vj, l2 int32
	var vk, vl, l3, vm, vn, l4, vo, vp, l5, l6, l7, l8, l9, ci, vq, vr int32
	var ma, mb, vs, ed, ee, mc, md, aq, me, vt, cj, vu, mf, vv, vw, mg int32
	var mh, vx, vy, mi, vz, vA, mj, mk, ml, mm, ck, vB, vC, mn, ef, mo int32
	var mp, mq, F, mr, vD, ae, vE, ms, vF, vG, mt, mu, vH, vI, mv, vJ int32
	var vK, mw, vL, vM, mx, vN, vO, my, vP, vQ, mz, vR, vS, mA, mB, mC int32
	var mD, bg, vT, mE, vU, mF, mG, vV, vW, mH, mI, vX, vY, vZ, v0, cl int32
	var mJ, aH, v1, eg, mK, mL, mM, aI, eh, mN, v2, mO, mP, v3, v4, v5 int32
	var bh, v6, mQ, v7, mR, v8, v9, mS, mT, aJ, wa, mU, wb, wc, wd, mV int32
	var mW, af, mX, we, mY, mZ, wf, bi, ei, wg, wh, m0, m1, m2, wi, m3 int32
	var wj, m4, wk, wl, m5, wm, m6, wn, cm, m7, m8, ej, bj, ag, ar, wo int32
	var wp, ek, wq, el, em, en, m9, na, wr, nb, eo, ep, eq, ws, cn, er int32
	var nc, co, es, nd, et, eu, cp, ev, ne, wt, cq, ew, ex, ey, ez, eA int32
	var eB, wu, cr, wv, cs, ww, ct, eC, nf, cu, eD, cv, eE, eF, eG, eH int32
	var eI, cw, wx, cx, wy, cy, eJ, ng, nh, wz, eK, wA, ni, eL, wB, i int32
	var ah, f, nj, nk, nl, nm, nn, bk, no, np, nq, nr, ns, nt, nu, nv int32
	var nw, eM, nx, ny, nz, eN, nA, nB, nC, nD, nE, eO, nF, nG, nH, nI int32
	var nJ, nK, ai, p, e, bl, eP, eQ, eR, nL, nM, nN, K, L, wC, nO int32
	var wD, nP, wE, nQ, wF, nR, wG, nS, wH, nT, wI, nU, wJ, eS, eT, eU int32
	var nV, nW, nX, nY, eV, eW, wK, eX, nZ, n0, n1, cz, cA, eY, n2, eZ int32
	var e0, n3, wL, cB, e1, wM, wN, n4, n5, n6, n7, n8, n9, oa, aK, ob int32
	var aL, aM, wO, e2, wP, wQ, e3, wR, e4, wS, wT, wU, wV, wW, wX, wY int32
	var wZ, cC, oc, cD, e5, cE, e6, od, oe, of, aN, aO, og, e7, oh, e8 int32
	var oi, e9, oj, fa, ok, ol, om, on, oo, op, oq, or, fb, fc, fd, fe int32
	var os, ot, ou, ov, ow, ff, fg, ox, fh, oy, oz, oA, fi, oB, oC, oD int32
	var cF, fj, fk, oE, fl, fm, fn, fo, w0, w1, fp, oF, oG, cG, cH, cI int32
	var oH, aP, cJ, as, w2, oI, oJ, fq, bm, cK, fr, cL, w3, cM, w4, w5 int32
	var fs, w6, w7, w8, ft, w9, xa, xb, cN, xc, xd, xe, bn, oK, oL, oM int32
	var fu, fv, oN, fw, fx, xf, xg, xh, cO, oO, cP, xi, cQ, xj, fy, fz int32
	var fA, oP, fB, xk, xl, fC, oQ, oR, cR, cS, cT, oS, aQ, cU, bo, xm int32
	var fD, cV, cW, xn, cX, oT, oU, bp, cY, cZ, xo, c0, xp, at, xq, xr int32
	var xs, xt, fE, xu, xv, xw, fF, xx, xy, xz, bq, oV, oW, oX, oY, oZ int32
	var o0, fG, fH, fI, o1, xA, xB, br, xC, o2, o3, o4, o5, bs, bt, bu int32
	var o6, o7, xD, xE, xF, bv, xG, o8, o9, pa, pb, pc, c1, c2, c3, c4 int32
	var pd, xH, aR, xI, xJ, xK, xL, xM, xN, xO, bw, pe, c5, xP, fJ, bx int32
	var c6, xQ, c7, pf, pg, by, ph, pi, xR, pj, xS, bz, fK, xT, xU, fL int32
	var pk, pl, pm, pn, fM, bA, po, pp, pq, pr, fN, fO, fP, xV, xW, fQ int32
	var ps, pt, fR, c8, fS, fT, fU, fV, pu, fW, fX, fY, fZ, xX, xY, xZ int32
	var f0, pv, pw, c9, bB, da, px, db, dc, dd, x0, f1, bC, x1, bD, de int32
	var py, pz, bE, df, dg, x2, dh, x3, x4, f2, x5, x6, x7, f3, x8, x9 int32
	var ya, f4, yb, yc, yd, bF, di, ye, f5, bG, yf, bH, dj, pA, bI, pB int32
	var pC, pD, yg, pE, yh, f6, f7, yi, yj, f8, pF, pG, pH, pI, f9, bJ int32
	var pJ, pK, pL, ga, gb, gc, pM, yk, yl, gd, pN, pO, ge, gf, gg, dk int32
	var gh, gi, gj, gk, gl, gm, gn, pP, ym, gp, pQ, pR, gq, pS, pT, pU int32
	var gr, pV, pW, pX, gs, pY, pZ, p0, p1, gt, p2, p3, dl, aS, gu, p4 int32
	var p5, p6, p7, p8, p9, qa, gv, gw, qb, gx, yn, yo, yp, dm, qc, qd int32
	var qe, qf, gy, gz, gA, gB, gC, qg, gD, gE, gF, yq, gG, qh, qi, gH int32
	var qj, qk, ql, gI, qm, qn, qo, gJ, qp, qq, qr, qs, yr, aT, qt, o int32
	var ys, yt, qu, yu, yv, yw, qv, qw, yx, yy, yz, qx, yA, qy, yB, qz int32
	var yC, yD, yE, yF, yG, qA, qB, qC, qD, qE, gK, qF, qG int32
	_, _ = s4, s7
	gL = 0
	if l0 == gL {
		goto C
	}
	gM = 1
	if l0 == 0 {
		bK = gM
		goto D
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if qH == 0 {
		bK = gM
		goto D
	}
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = qI | 2
	bK = 7
D:
	if bK <= 0 {
		goto C
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	dn = l0
	bL = l1
	gN = qJ
	do = bK
	dp = gL
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gN != 0 {
		goto Y
	}
	qC = dn
	qD = bL
	qE = 0
	gK = do
	qF = dp
Z:
	qG = qF + 1
	if qG != gK {
		dn = qC
		bL = qD
		gN = qE
		do = gK
		dp = qG
		goto X
	}
C:
	m.StepsLeft = b
	return
Y:
	c = dn
	qK = bL
	dq = bL
	gO = 0
	qL = do
	qM = dp
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qN = *(*int32)(unsafe.Add(a, uint32(dq)))
	qO = m.G0
	j = qO - 16
	m.G0 = j
	if c == 0 {
		goto j
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if qP != 0 {
		goto v
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	if qQ != 0 {
		goto v
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+217)))
	if qR&4 == 0 {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+360))
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	bM = qS * qT
	if 8 <= uint32(bM) {
		goto ac
	}
	gQ = int32(uint32(gP*bM+7) >> 3)
ad:
	*(*uint8)(unsafe.Add(a, uint32(c)+446)) = uint8(bM)
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+442)))
	*(*uint8)(unsafe.Add(a, uint32(c)+447)) = uint8(qU)
	bN = gQ + 1
	m.StepsLeft = b - 1
	gR = Fn16119(m, c, bN)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	qW = 0
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(qW)
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = gR
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+438)))
	qX = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if qX == 1 {
		goto ae
	}
	dr = gS
af:
	qY = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if qY == 1 {
		goto ag
	}
	ds = dr
ah:
	if ds != 0 {
		goto ai
	}
	Q = 8
aj:
	*(*uint8)(unsafe.Add(a, uint32(c)+438)) = uint8(Q)
	if uint32(Q) < 16 {
		goto E
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if qZ != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	q0 = Fn16119(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = q0
	dt = 1
	if uint32(int32(uint32(Q)>>5)&dt+int32(uint32(Q)>>7)+int32(uint32(Q)>>4)&dt+int32(uint32(Q)>>6)&dt) < 2 {
		goto F
	}
	m.StepsLeft = b - 1
	q2 = Fn16119(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = q2
F:
	if uint32(Q) < 32 {
		goto E
	}
	m.StepsLeft = b - 1
	q4 = Fn16118(m, c, bN)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = q4
E:
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if q6 != 0 {
		goto ak
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = q9
al:
	ra = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = ra
v:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if rb == 0 {
		goto k
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if rc&2 == 0 {
		goto k
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	switch rd {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	case 3:
		goto ap
	case 4:
		goto aq
	case 5:
		goto ar
	case 6:
		goto as
	default:
	}
k:
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+439)))
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(rv)
	du = *(*int32)(unsafe.Add(a, uint32(c)+372))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = du
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+444)))
	*(*uint8)(unsafe.Add(a, uint32(j)+14)) = uint8(gW)
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(gX)
	gY = gX * gW
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(gY)
	dv = gY & 255
	if 8 <= uint32(dv) {
		goto at
	}
	bO = int32(uint32(dv*du+7) >> 3)
au:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bO
	if bO != 0 {
		goto av
	}
aw:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+436)))
	if rx == 0 {
		goto p
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	if 5 < uint32(q) {
		goto p
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if ry&2 == 0 {
		goto p
	}
	rz = *(*int32)(unsafe.Add(a, uint32(c)+396))
	g = rz + 1
	if uint32(q) <= 5 {
		goto ax
	}
ay:
	rS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if rS != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn16170(m, c)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
j:
	m.G0 = j + 16
	qA = gO + 1
	qB = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if uint32(qA) < uint32(qB) {
		dq = dq + 4
		gO = qA
		goto aa
	}
	qC = c
	qD = qK
	qE = qB
	gK = qL
	qF = qM
	goto Z
G:
	m.StepsLeft = b - 1
	Fn16123(m, c, 8538328)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn16123(m, c, 8415552)
	a = m.M
	b = m.StepsLeft
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	gQ = gP * int32(uint32(bM)>>3)
	goto ad
a:
	m.StepsLeft = b
	return
ae:
	dr = gS & 31
	goto af
ag:
	ds = dr & 47
	goto ah
ai:
	Q = ds
	goto aj
ak:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+364))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if q7&2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+368)) = gT
		goto al
	}
	gU = 7
	gV = 3
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = int32(uint32(gT+gU) >> (uint(gV) % 32))
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = int32(uint32(q8+gU) >> (uint(gV) % 32))
	goto v
as:
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rt&1 != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn16170(m, c)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	goto j
ar:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rq&1 == 0 {
		goto az
	}
aA:
	m.StepsLeft = b - 1
	Fn16170(m, c)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	goto j
aq:
	ro = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if ro&3 == 2 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn16170(m, c)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	goto j
ap:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rl&3 == 0 {
		goto aB
	}
aC:
	m.StepsLeft = b - 1
	Fn16170(m, c)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	goto j
ao:
	rj = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if rj&7 == 4 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn16170(m, c)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	goto j
an:
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if rg&7 == 0 {
		goto aD
	}
aE:
	m.StepsLeft = b - 1
	Fn16170(m, c)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	goto j
am:
	re = int32(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	if re&7 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn16170(m, c)
	a = m.M
	b = m.StepsLeft
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	goto j
aD:
	rh = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 4 < uint32(rh) {
		goto k
	}
	goto aE
aB:
	rm = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 2 < uint32(rm) {
		goto k
	}
	goto aC
az:
	rr = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if 1 < uint32(rr) {
		goto k
	}
	goto aA
at:
	bO = int32(uint32(dv)>>3) * du
	goto au
av:
	rw = *(*int32)(unsafe.Add(a, uint32(c)+396))
	base.MemoryCopy(m, rw+1, qN, bO)
	goto aw
p:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if rU != 0 {
		goto aF
	}
aG:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+442)))
	if mI != vX {
		goto G
	}
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+447)))
	if mI != vY {
		goto G
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+744)))
	if vZ&4 == 0 {
		goto l
	}
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+748)))
	if v0 != 64 {
		goto l
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if cl&2 == 0 {
		m6 = cl
		goto aH
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+13)))
	switch v1 - 8 {
	case 0:
		goto aI
	default:
	case 8:
		goto aJ
	}
l:
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	m6 = wm
aH:
	if m6&255 != 3 {
		goto b
	}
	wn = *(*int32)(unsafe.Add(a, uint32(c)+428))
	if wn < 0 {
		goto b
	}
	cm = j + 4
	m7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+424)))
	if m7 == 0 {
		goto b
	}
	m8 = 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+9)))
	if base.B2i32(m8<<(uint(ej)%32) <= m7)|base.B2i32(base.I32_popcnt(ej) != m8) != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ag = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ar = bj + ag
	wo = *(*int32)(unsafe.Add(a, uint32(cm)))
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+11)))
	ek = (0 - wo*wp) & 7
	switch base.I32_ctz(ej) {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	default:
	}
b:
	eL = j + 4
	wB = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+11)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+438)))
	f = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if 33554431 <= uint32(f) {
		goto aO
	}
	nj = 8
	if base.B2i32(ah&nj == 0)|base.B2i32(ah == nj) != 0 {
		ai = -257
		p = ah
		goto q
	}
	if f == 0 {
		goto aP
	}
	nk = f & 3
	nl = 0
	if 4 <= uint32(f) {
		goto aQ
	}
	nB = nl
	nC = i
aR:
	nD = nB
	nE = nk
	eO = nC + 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = int32(*(*int8)(unsafe.Add(a, uint32(eO))))
	nG = nF & 255
	if nF < 0 {
		goto aT
	}
	nH = nG
aU:
	nI = nD + nH
	nJ = 1
	nK = nE - nJ
	if nK != 0 {
		nD = nI
		nE = nK
		eO = eO + nJ
		goto aS
	}
	ai = nI
	p = ah
q:
	e = int32(uint32(wB+7) >> 3)
	if p == 16 {
		goto aV
	}
	if p&16 == 0 {
		aP = ai
		cJ = i
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+400))
	e5 = 1
	*(*uint8)(unsafe.Add(a, uint32(cD))) = uint8(e5)
	cE = i + e5
	e6 = cD + e5
	if e == 0 {
		goto aW
	}
	od = 3
	oe = e & od
	if uint32(e-1) < uint32(od) {
		goto aX
	}
	of = 0
	aN = cE
	aO = e6
	og = e & 60
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(e7)
	oh = 1
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(aN+oh))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oh))) = uint8(e8)
	oi = 2
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(aN+oi))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oi))) = uint8(e9)
	oj = 3
	fa = int32(*(*int8)(unsafe.Add(a, uint32(aN+oj))))
	*(*uint8)(unsafe.Add(a, uint32(aO+oj))) = uint8(fa)
	ok = e7 & 255
	if e7 < 0 {
		goto aZ
	}
	ol = ok
a0:
	om = e8 & 255
	if e8 < 0 {
		goto a1
	}
	on = om
a2:
	oo = e9 & 255
	if e9 < 0 {
		goto a3
	}
	op = oo
a4:
	oq = fa & 255
	if fa < 0 {
		goto a5
	}
	or = oq
a6:
	fb = of + ol + on + op + or
	fc = 4
	fd = aN + fc
	fe = aO + fc
	os = og - fc
	if os != 0 {
		of = fb
		aN = fd
		aO = fe
		og = os
		goto aY
	}
	if oe == 0 {
		cF = fb
		fj = fd
		fk = fe
		goto I
	}
	ot = fb
	ou = fd
	ov = fe
a7:
	ow = ot
	ff = ou
	fg = ov
	ox = oe
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*int8)(unsafe.Add(a, uint32(ff))))
	*(*uint8)(unsafe.Add(a, uint32(fg))) = uint8(fh)
	oy = fh & 255
	if fh < 0 {
		goto a9
	}
	oz = oy
ba:
	oA = ow + oz
	fi = 1
	oB = ff + fi
	oC = fg + fi
	oD = ox - fi
	if oD != 0 {
		ow = oA
		ff = oB
		fg = oC
		ox = oD
		goto a8
	}
	cF = oA
	fj = oB
	fk = oC
I:
	if uint32(f) <= uint32(e) {
		cI = cF
		goto J
	}
	oE = cF
	fl = cE
	fm = fj
	fn = fk
	fo = e + 1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w0 = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	fp = w0 - w1
	*(*uint8)(unsafe.Add(a, uint32(fn))) = uint8(fp)
	oF = fp & 255
	if base.I32_extend8_s(fp) < 0 {
		goto bc
	}
	oG = oF
bd:
	cG = oE + oG
	if uint32(ai) < uint32(cG) {
		cI = cG
		goto J
	}
	cH = 1
	if uint32(fo) < uint32(f) {
		oE = cG
		fl = fl + cH
		fm = fm + cH
		fn = fn + cH
		fo = fo + cH
		goto bb
	}
	cI = cG
J:
	if uint32(ai) <= uint32(cI) {
		aP = ai
		cJ = i
		goto H
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oH != 0 {
		goto be
	}
bf:
	aP = cI
	cJ = cD
H:
	if p == 32 {
		goto bg
	}
	if p&32 == 0 {
		aQ = aP
		cU = cJ
		goto K
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xi = 2
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(xi)
	if f == 0 {
		goto bh
	}
	cQ = 1
	xj = *(*int32)(unsafe.Add(a, uint32(c)+392))
	fy = xj + cQ
	fz = f - cQ
	fA = cP + cQ
	oP = 0
	fB = i + cQ
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	fC = xk - xl
	*(*uint8)(unsafe.Add(a, uint32(fA))) = uint8(fC)
	oQ = fC & 255
	if base.I32_extend8_s(fC) < 0 {
		goto bj
	}
	oR = oQ
bk:
	cR = oP + oR
	if uint32(aP) < uint32(cR) {
		cT = cR
		goto L
	}
	cS = 1
	if fz != 0 {
		fy = fy + cS
		fz = fz - cS
		fA = fA + cS
		oP = cR
		fB = fB + cS
		goto bi
	}
	cT = cR
L:
	if uint32(aP) <= uint32(cT) {
		aQ = aP
		cU = cJ
		goto K
	}
	oS = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oS != 0 {
		goto bl
	}
bm:
	aQ = cT
	cU = cP
K:
	if p == 64 {
		goto bn
	}
	if p&64 == 0 {
		db = aQ
		dc = cU
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xP = 3
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(xP)
	fJ = 1
	bx = i + fJ
	c6 = c5 + fJ
	xQ = *(*int32)(unsafe.Add(a, uint32(c)+392))
	c7 = xQ + fJ
	if e == 0 {
		goto bo
	}
	if e == 1 {
		goto bp
	}
	pf = 0
	pg = pf
	by = pf
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ph = by + c6
	pi = bx + by
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(pi))))
	pj = c7 + by
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(pj))))
	bz = 1
	fK = xR - int32(uint32(xS)>>(uint(bz)%32))
	*(*uint8)(unsafe.Add(a, uint32(ph))) = uint8(fK)
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(pi+bz))))
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(pj+bz))))
	fL = xT - int32(uint32(xU)>>(uint(bz)%32))
	*(*uint8)(unsafe.Add(a, uint32(ph+bz))) = uint8(fL)
	pk = fK & 255
	if base.I32_extend8_s(fK) < 0 {
		goto br
	}
	pl = pk
bs:
	pm = fL & 255
	if base.I32_extend8_s(fL) < 0 {
		goto bt
	}
	pn = pm
bu:
	fM = pg + pl + pn
	bA = by + 2
	if e&62 != bA {
		pg = fM
		by = bA
		goto bq
	}
	po = c7 + bA
	pp = bA + c6
	pq = bx + bA
	if e&1 == 0 {
		c8 = fM
		fS = po
		fT = pp
		fU = pq
		goto N
	}
	pr = fM
	fN = po
	fO = pq
	fP = pp
bv:
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	fQ = xV - int32(uint32(xW)>>1)
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(fQ)
	ps = fQ & 255
	if base.I32_extend8_s(fQ) < 0 {
		goto bw
	}
	pt = ps
bx:
	fR = 1
	c8 = pr + pt
	fS = fN + fR
	fT = fP + fR
	fU = fO + fR
N:
	if uint32(f) <= uint32(e) {
		da = c8
		goto O
	}
	fV = bx
	pu = c8
	fW = fS
	fX = fU
	fY = fT
	fZ = e + 1
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	f0 = xX - int32(uint32(xY+xZ)>>1)
	*(*uint8)(unsafe.Add(a, uint32(fY))) = uint8(f0)
	pv = f0 & 255
	if base.I32_extend8_s(f0) < 0 {
		goto bz
	}
	pw = pv
bA:
	c9 = pu + pw
	if uint32(aQ) < uint32(c9) {
		da = c9
		goto O
	}
	bB = 1
	if uint32(fZ) < uint32(f) {
		fV = fV + bB
		pu = c9
		fW = fW + bB
		fX = fX + bB
		fY = fY + bB
		fZ = fZ + bB
		goto by
	}
	da = c9
O:
	if uint32(aQ) <= uint32(da) {
		db = aQ
		dc = cU
		goto M
	}
	px = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if px != 0 {
		goto bB
	}
bC:
	db = da
	dc = c5
M:
	if p == 128 {
		goto bD
	}
	if p&128 == 0 {
		o = dc
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+400))
	ye = 4
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ye)
	f5 = 1
	bG = i + f5
	yf = *(*int32)(unsafe.Add(a, uint32(c)+392))
	bH = yf + f5
	dj = di + f5
	if e == 0 {
		goto bE
	}
	if e == 1 {
		goto bF
	}
	pA = 0
	bI = pA
	pB = pA
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = bI + dj
	pD = bI + bG
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(pD))))
	pE = bH + bI
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(pE))))
	f6 = yg - yh
	*(*uint8)(unsafe.Add(a, uint32(pC))) = uint8(f6)
	f7 = 1
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(pD+f7))))
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(pE+f7))))
	f8 = yi - yj
	*(*uint8)(unsafe.Add(a, uint32(pC+f7))) = uint8(f8)
	pF = f6 & 255
	if base.I32_extend8_s(f6) < 0 {
		goto bH
	}
	pG = pF
bI:
	pH = f8 & 255
	if base.I32_extend8_s(f8) < 0 {
		goto bJ
	}
	pI = pH
bK:
	f9 = pB + pG + pI
	bJ = bI + 2
	if e&62 != bJ {
		bI = bJ
		pB = f9
		goto bG
	}
	pJ = bJ + bG
	pK = bJ + dj
	pL = bH + bJ
	if e&1 == 0 {
		gf = pJ
		gg = pK
		dk = f9
		gh = pL
		goto P
	}
	ga = pL
	gb = pJ
	gc = pK
	pM = f9
bL:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	yl = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	gd = yk - yl
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(gd)
	pN = gd & 255
	if base.I32_extend8_s(gd) < 0 {
		goto bM
	}
	pO = pN
bN:
	ge = 1
	gf = gb + ge
	gg = gc + ge
	dk = pM + pO
	gh = ga + ge
P:
	if uint32(f) <= uint32(e) {
		gu = dk
		goto Q
	}
	gi = bH
	gj = gh
	gk = bG
	gl = gf
	gm = gg
	gn = e + 1
	pP = dk
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	gq = pR - gp
	pS = 31
	pT = gq >> (uint(pS) % 32)
	pU = gq ^ pT - pT
	gr = pQ - gp
	pV = gq + gr
	pW = pV >> (uint(pS) % 32)
	pX = pV ^ pW - pW
	if uint32(pX) < uint32(pU) {
		goto bP
	}
	gs = pQ
bQ:
	pY = gr >> 31
	pZ = gr ^ pY - pY
	if uint32(pX) < uint32(pZ) {
		goto bR
	}
	p0 = pR
bS:
	if uint32(pU) < uint32(pZ) {
		goto bT
	}
	p1 = p0
bU:
	gt = ym - p1
	*(*uint8)(unsafe.Add(a, uint32(gm))) = uint8(gt)
	p2 = gt & 255
	if base.I32_extend8_s(gt) < 0 {
		goto bV
	}
	p3 = p2
bW:
	dl = pP + p3
	if uint32(db) < uint32(dl) {
		gu = dl
		goto Q
	}
	aS = 1
	if uint32(gn) < uint32(f) {
		gi = gi + aS
		gj = gj + aS
		gk = gk + aS
		gl = gl + aS
		gm = gm + aS
		gn = gn + aS
		pP = dl
		goto bO
	}
	gu = dl
Q:
	if uint32(db) <= uint32(gu) {
		o = dc
		goto d
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if p4 != 0 {
		goto bX
	}
bY:
	o = di
d:
	ys = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	m.StepsLeft = b - 1
	Fn16161(m, c, o, ys+1, 0)
	a = m.M
	b = m.StepsLeft
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if qu != 0 {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	Fn16170(m, c)
	a = m.M
	b = m.StepsLeft
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	yw = *(*int32)(unsafe.Add(a, uint32(c)+488))
	qv = 1
	qw = yw + qv
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = qw
	yx = *(*int32)(unsafe.Add(a, uint32(c)+484))
	if uint32(yx-qv) < uint32(qw) {
		goto b1
	}
b2:
	qz = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if qz == 0 {
		goto j
	}
	yC = *(*int32)(unsafe.Add(a, uint32(c)+384))
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+437)))
	m.StepsLeft = b - 1
	m.T0[qz].(func(*base.Module, int32, int32, int32))(m, c, yC, yD)
	a = m.M
	b = m.StepsLeft
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	goto j
ax:
	au = j + 4
	h = *(*int32)(unsafe.Add(a, uint32(au)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+11)))
	switch gZ - 1 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	case 3:
		goto b5
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))))
	if uint32(h) <= uint32(aV) {
		O = aV
		goto m
	}
	aW = int32(uint32(gZ) >> 3)
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))))
	bT = g
	hE = aV
	bU = g + aW*aV
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = 0
	if base.B2i32(aW == hF)|base.B2i32(bT == bU) == hF {
		goto b7
	}
b8:
	hG = hE + hD
	if uint32(hG) < uint32(h) {
		bT = bT + aW
		hE = hG
		bU = aW*hD + bU
		goto b6
	}
	O = aV
m:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))))
	rR = *(*int32)(unsafe.Add(a, uint32(au)))
	dz = base.I32_div_u_s(hH+rR+(O^-1), hH)
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+11)))
	if 8 <= uint32(dA) {
		goto b9
	}
	hI = int32(uint32(dA*dz+7) >> 3)
ca:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = hI
	goto ay
h:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(u)
	O = t
	goto m
cb:
	s = bR
	t = ax
	u = hA & 240
	goto h
b5:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))))
	if uint32(h) <= uint32(ax) {
		O = ax
		goto m
	}
	hy = 2
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))))
	bR = g
	dx = ax
	bS = ax << (uint(hy) % 32)
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dx)>>1)))))
	hz = 4
	hA = int32(uint32(rO)>>(uint((bS^-1)&hz)%32)) << (uint(hz) % 32)
	dy = dx + bQ
	if uint32(h) <= uint32(dy) {
		goto cb
	}
	hB = 1
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dy)>>(uint(hB)%32))))))
	rQ = int32(uint32(rP)>>(uint((bS+bQ<<(uint(hy)%32)^-1)&4)%32))&15 | hA
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(rQ)
	hC = dy + bQ
	if uint32(hC) < uint32(h) {
		bR = bR + hB
		dx = hC
		bS = bQ<<3 + bS
		goto cc
	}
	O = ax
	goto m
b4:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))))
	if uint32(h) <= uint32(R) {
		O = R
		goto m
	}
	hn = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))))
	ho = N << (uint(hn) % 32)
	hp = 3
	av = g
	aw = R << (uint(hn) % 32)
	aU = R
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aU)>>2)))))
	hq = 6
	hr = int32(uint32(rJ)>>(uint((aw^-1)&hq)%32)) << (uint(hq) % 32) & 192
	dw = aU + N
	if uint32(h) <= uint32(dw) {
		s = av
		t = R
		u = hr
		goto h
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(dw)>>2)))))
	hs = int32(uint32(rK)>>(uint((aw+ho^-1)&6)%32))<<4&48 | hr
	ht = aU + ho
	if uint32(h) <= uint32(ht) {
		s = av
		t = R
		u = hs
		goto h
	}
	hu = 2
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ht)>>(uint(hu)%32))))))
	hv = int32(uint32(rL)>>(uint((aw+N<<2^-1)&6)%32))<<(uint(hu)%32)&12 | hs
	hw = aU + N*hp
	if uint32(h) <= uint32(hw) {
		s = av
		t = R
		u = hv
		goto h
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hw)>>2)))))
	rN = int32(uint32(rM)>>(uint((aw+N*6^-1)&6)%32))&3 | hv
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(rN)
	hx = N + dw + N + N
	if uint32(hx) < uint32(h) {
		av = av + 1
		aw = aw + N<<(uint(hp)%32)
		aU = hx
		goto cd
	}
	O = R
	goto m
b3:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))))
	if uint32(h) <= uint32(r) {
		O = r
		goto m
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[36]))))
	G = g
	H = r
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(H)>>3)))))
	g0 = 7
	g1 = int32(uint32(rA)>>(uint((H^-1)&g0)%32)) << (uint(g0) % 32) & 128
	bP = H + n
	if uint32(h) <= uint32(bP) {
		s = G
		t = r
		u = g1
		goto h
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(bP)>>3)))))
	g2 = int32(uint32(rB)>>(uint((bP^-1)&7)%32))<<6&64 | g1
	g3 = bP + n
	if uint32(h) <= uint32(g3) {
		s = G
		t = r
		u = g2
		goto h
	}
	g4 = H + n<<1
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(g4)>>3)))))
	g5 = g2 | int32(uint32(rC)>>(uint((g4^-1)&7)%32))<<5&32
	g6 = g3 + n
	if uint32(h) <= uint32(g6) {
		s = G
		t = r
		u = g5
		goto h
	}
	g7 = H + n*3
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(g7)>>3)))))
	g8 = g5 | int32(uint32(rD)>>(uint((g7^-1)&7)%32))<<4&16
	g9 = g6 + n
	if uint32(h) <= uint32(g9) {
		s = G
		t = r
		u = g8
		goto h
	}
	ha = H + n<<2
	hb = 3
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ha)>>(uint(hb)%32))))))
	hc = g8 | int32(uint32(rE)>>(uint((ha^-1)&7)%32))<<(uint(hb)%32)&8
	hd = g9 + n
	if uint32(h) <= uint32(hd) {
		s = G
		t = r
		u = hc
		goto h
	}
	he = H + n*5
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(he)>>3)))))
	hf = hc | int32(uint32(rF)>>(uint((he^-1)&7)%32))<<2&4
	hg = hd + n
	if uint32(h) <= uint32(hg) {
		s = G
		t = r
		u = hf
		goto h
	}
	hh = H + n*6
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hh)>>3)))))
	hi = hf | int32(uint32(rG)>>(uint((hh^-1)&7)%32))<<1&2
	hj = hg + n
	if uint32(h) <= uint32(hj) {
		s = G
		t = r
		u = hi
		goto h
	}
	hk = H + n*7
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(hk)>>3)))))
	hl = 1
	rI = int32(uint32(rH)>>(uint((hk^-1)&7)%32))&hl | hi
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(rI)
	hm = hj + n
	if uint32(hm) < uint32(h) {
		G = G + hl
		H = hm
		goto ce
	}
	O = r
	goto m
b7:
	base.MemoryCopy(m, bT, bU, aW)
	goto b8
b9:
	hI = int32(uint32(dA)>>3) * dz
	goto ca
aF:
	d = j + 4
	bV = 0
	rV = m.G0
	k = rV - 32
	m.G0 = k
	if c == bV {
		goto f
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if dB&1048576 == 0 {
		bW = dB
		goto R
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if hJ == 0 {
		bW = dB
		goto R
	}
	rW = *(*int32)(unsafe.Add(a, uint32(c)+396))
	m.StepsLeft = b - 1
	m.T0[hJ].(func(*base.Module, int32, int32, int32))(m, c, d, rW+1)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	rY = *(*int32)(unsafe.Add(a, uint32(c)+224))
	bW = rY
R:
	if bW&32768 != 0 {
		goto cf
	}
	dL = bW
cg:
	if dL&65536 != 0 {
		goto ch
	}
	a2 = dL
ci:
	if a2&4 == 0 {
		a4 = a2
		goto w
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if sp != 8 {
		a4 = a2
		goto w
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if sq != 1 {
		a4 = a2
		goto w
	}
	sr = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ie = 1
	az = sr + ie
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	switch dN - ie {
	case 0:
		goto cj
	case 1:
		goto ck
	default:
	case 3:
		goto cl
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(dN)
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	iE = sJ * dN
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(iE)
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	dR = iE & 255
	if 8 <= uint32(dR) {
		goto cm
	}
	iG = int32(uint32(dR*iF+7) >> 3)
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iG
	sK = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a4 = sK
w:
	if a4&16 != 0 {
		goto co
	}
	b6 = a4
cp:
	if b6&8 == 0 {
		d9 = b6
		goto S
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dS == 3 {
		d9 = b6
		goto S
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if dS&2 != 0 {
		goto cq
	}
	i2 = 4
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	i3 = s1
	i4 = k | i2
	dT = 1
	i5 = k + 16 | i2
cr:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aC = i3 & 255
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y - aC
	if dS&4 != 0 {
		goto cs
	}
	b7 = dT
ct:
	dU = s2 + 1
	if uint32(y) <= 7 {
		goto cu
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = s3 * b7
	if y == 8 {
		goto cv
	}
	if b9 == 0 {
		goto o
	}
	jB = 0
	jC = jB
	a6 = dU
	d3 = jB
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 0
	jD = d3 << 2
	d5 = *(*int32)(unsafe.Add(a, uint32(jD+(k+16))))
	d6 = *(*int32)(unsafe.Add(a, uint32(jD+k)))
	if d4-d6 < d5 {
		goto cx
	}
	d8 = d4
cy:
	jI = 8
	s8 = d8<<(uint(jI)%32) | int32(uint32(d8&65280)>>(uint(jI)%32))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(s8)
	jJ = d3 + 1
	if jJ != b7 {
		goto cz
	}
	jK = 0
cA:
	jL = jC + 1
	if jL != b9 {
		jC = jL
		a6 = a6 + 2
		d3 = jK
		goto cw
	}
o:
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+224))
	d9 = s9
S:
	if d9&131072 == 0 {
		goto g
	}
	ta = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aj = ta + 1
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch tb - 4 {
	case 0:
		goto cB
	default:
	case 2:
		goto cC
	}
g:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+226)))
	if tF&8 == 0 {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+396))
	cb = a9 + 1
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch tG - 4 {
	case 0:
		goto cD
	default:
	case 2:
		goto cE
	}
e:
	lf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if lf&1 != 0 {
		goto cF
	}
	lX = lf
cG:
	if lX&32 == 0 {
		goto f
	}
	vg = *(*int32)(unsafe.Add(a, uint32(c)+396))
	aG = vg + 1
	vh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch vh {
	case 0:
		goto cH
	default:
	case 4:
		goto cI
	}
f:
	m.G0 = k + 32
	goto aG
cf:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+396))
	hK = 1
	S = aX + hK
	rZ = *(*int32)(unsafe.Add(a, uint32(c)+220))
	T = int32(uint32(rZ^-1)>>7) & hK
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = S + dC
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	switch r0 - 2 {
	case 0:
		goto cJ
	default:
	case 2:
		goto cK
	}
x:
	sk = *(*int32)(unsafe.Add(a, uint32(c)+224))
	dL = sk
	goto cg
r:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b0 - S
	goto x
cK:
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch r7 - 8 {
	case 0:
		goto cL
	default:
		goto x
	case 8:
		goto cM
	}
cJ:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch hL - 8 {
	case 0:
		goto cN
	default:
		goto x
	case 8:
		goto cO
	}
s:
	r4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(r4)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(hL)
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if r5 != 4 {
		b0 = aY
		goto r
	}
	r6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(r6)
	b0 = aY
	goto r
cO:
	hP = aX + 3
	if T != 0 {
		goto cP
	}
	dH = hP
cQ:
	if T != 0 {
		goto cR
	}
	dI = aX + 5
cS:
	if uint32(ay) <= uint32(dI) {
		aY = dH
		goto s
	}
	bX = dI
	bY = dH
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(r2)
	hQ = 1
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(bX+hQ))))
	*(*uint8)(unsafe.Add(a, uint32(bY+hQ))) = uint8(r3)
	hR = bY + 2
	hS = bX + 4
	if uint32(hS) < uint32(ay) {
		bX = hS
		bY = hR
		goto cT
	}
	aY = hR
	goto s
cN:
	hM = aX + 2
	if T != 0 {
		goto cU
	}
	dD = hM
cV:
	if T != 0 {
		goto cW
	}
	dE = aX + 3
cX:
	if uint32(ay) <= uint32(dE) {
		aY = dD
		goto s
	}
	dF = dE
	dG = dD
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(r1)
	hN = dG + 1
	hO = dF + 2
	if uint32(hO) < uint32(ay) {
		dF = hO
		dG = hN
		goto cY
	}
	aY = hN
	goto s
cU:
	dD = S
	goto cV
cW:
	dE = hM
	goto cX
cP:
	dH = S
	goto cQ
cR:
	dI = hP
	goto cS
t:
	sh = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(sh)
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bZ)
	si = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if si != 6 {
		b0 = a1
		goto r
	}
	sj = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(sj)
	b0 = a1
	goto r
cM:
	if T != 0 {
		goto cZ
	}
	h0 = 6
c0:
	h1 = S + h0
	h2 = 48
	if T != 0 {
		goto c1
	}
	dK = 8
c2:
	if uint32(dC) <= uint32(dK) {
		a1 = h1
		bZ = h2
		goto t
	}
	U = S + dK
	V = h1
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(sb)
	h3 = 1
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(U+h3))))
	*(*uint8)(unsafe.Add(a, uint32(V+h3))) = uint8(sc)
	h4 = 2
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(U+h4))))
	*(*uint8)(unsafe.Add(a, uint32(V+h4))) = uint8(sd)
	h5 = 3
	se = int32(*(*uint8)(unsafe.Add(a, uint32(U+h5))))
	*(*uint8)(unsafe.Add(a, uint32(V+h5))) = uint8(se)
	h6 = 4
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(U+h6))))
	*(*uint8)(unsafe.Add(a, uint32(V+h6))) = uint8(sf)
	h7 = 5
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(U+h7))))
	*(*uint8)(unsafe.Add(a, uint32(V+h7))) = uint8(sg)
	h8 = V + 6
	h9 = U + 8
	if uint32(h9) < uint32(ay) {
		U = h9
		V = h8
		goto c3
	}
	a1 = h8
	bZ = h2
	goto t
cL:
	if T != 0 {
		goto c4
	}
	hT = 3
c5:
	hU = S + hT
	hV = 24
	if T != 0 {
		goto c6
	}
	dJ = 4
c7:
	if uint32(dC) <= uint32(dJ) {
		a1 = hU
		bZ = hV
		goto t
	}
	aZ = S + dJ
	a0 = hU
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(r8)
	hW = 1
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+hW))))
	*(*uint8)(unsafe.Add(a, uint32(a0+hW))) = uint8(r9)
	hX = 2
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+hX))))
	*(*uint8)(unsafe.Add(a, uint32(a0+hX))) = uint8(sa)
	hY = a0 + 3
	hZ = aZ + 4
	if uint32(hZ) < uint32(ay) {
		aZ = hZ
		a0 = hY
		goto c8
	}
	a1 = hY
	bZ = hV
	goto t
c4:
	hT = 0
	goto c5
c6:
	dJ = 1
	goto c7
cZ:
	h0 = 0
	goto c0
c1:
	dK = 2
	goto c2
ch:
	sl = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ia = sl + 1
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if 7 < uint32(ib) {
		goto y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch ib - 1 {
	case 0:
		dM = 23085056
		goto z
	case 1:
		goto c9
	default:
	case 3:
		goto da
	}
y:
	so = *(*int32)(unsafe.Add(a, uint32(c)+224))
	a2 = so
	goto ci
z:
	if ic == 0 {
		goto y
	}
	b1 = ia
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(dM+sm))))
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(sn)
	id = b1 + 1
	if uint32(id) < uint32(ia+ic) {
		b1 = id
		goto db
	}
	goto y
da:
	dM = 23085568
	goto z
c9:
	dM = 23085312
	goto z
i:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	goto n
cl:
	iz = *(*int32)(unsafe.Add(a, uint32(d)))
	if iz == 0 {
		goto n
	}
	b3 = az
	dQ = iz
	b4 = az
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	iA = sG << 4
	if dQ == 1 {
		goto dd
	}
	iB = 1
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(b4+iB))))
	sI = sH&15 | iA
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(sI)
	iC = 2
	iD = dQ - iC
	if iD != 0 {
		b3 = b3 + iB
		dQ = iD
		b4 = b4 + iC
		goto dc
	}
	goto n
ck:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a3 == 0 {
		goto n
	}
	aA = az
	aB = bV
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = az + aB
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	it = sB << 6
	if aB == a3-1 {
		v = it
		w = aA
		goto i
	}
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(b2+1))))
	iu = it | sC<<4&48
	if a3-2 == aB {
		v = iu
		w = aA
		goto i
	}
	iv = 2
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(b2+iv))))
	iw = iu | sD<<(uint(iv)%32)&12
	if aB == a3-3 {
		v = iw
		w = aA
		goto i
	}
	ix = 3
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(b2+ix))))
	sF = sE&ix | iw
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(sF)
	iy = aB + 4
	if a3 != iy {
		aA = aA + 1
		aB = iy
		goto de
	}
	goto n
cj:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P == 0 {
		goto n
	}
	I = bV
	dO = bV
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = az + I
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ss != 0 {
		goto dg
	}
	dP = 0
dh:
	X = az + dO
	if I == P-1 {
		v = dP
		w = X
		goto i
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	if st != 0 {
		goto di
	}
	ig = 0
dj:
	ih = ig | dP
	if I == P-2 {
		v = ih
		w = X
		goto i
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(W+2))))
	if su != 0 {
		goto dk
	}
	ii = 0
dl:
	ij = ii | ih
	if I == P-3 {
		v = ij
		w = X
		goto i
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(W+3))))
	if sv != 0 {
		goto dm
	}
	ik = 0
dn:
	il = ik | ij
	if I == P-4 {
		v = il
		w = X
		goto i
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(W+4))))
	if sw != 0 {
		goto do
	}
	im = 0
dp:
	in = im | il
	if I == P-5 {
		v = in
		w = X
		goto i
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(W+5))))
	if sx != 0 {
		goto dq
	}
	io = 0
dr:
	ip = io | in
	if P-6 == I {
		v = ip
		w = X
		goto i
	}
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(W+6))))
	if sy != 0 {
		goto ds
	}
	iq = 0
dt:
	ir = iq | ip
	if I == P-7 {
		v = ir
		w = X
		goto i
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(W+7))))
	sA = ir | base.B2i32(sz != 0)
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(sA)
	is = I + 8
	if P != is {
		I = is
		dO = dO + 1
		goto df
	}
	goto n
dg:
	dP = 128
	goto dh
di:
	ig = 64
	goto dj
dk:
	ii = 32
	goto dl
dm:
	ik = 16
	goto dn
do:
	im = 8
	goto dp
dq:
	io = 4
	goto dr
ds:
	iq = 2
	goto dt
dd:
	v = iA
	w = b3
	goto i
cm:
	iG = int32(uint32(dR)>>3) * iF
	goto cn
co:
	sL = *(*int32)(unsafe.Add(a, uint32(c)+396))
	iH = sL + 1
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if sM != 16 {
		goto A
	}
	sN = *(*int32)(unsafe.Add(a, uint32(d)))
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	b5 = sN * sO
	if b5 == 0 {
		goto A
	}
	iI = b5 & 3
	if 4 <= uint32(b5) {
		goto du
	}
	iU = iH
dv:
	iV = iI
	a5 = iU
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iW = 1
	iX = a5 + iW
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(iX))) = uint8(sY)
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(sX)
	iY = iV - iW
	if iY != 0 {
		iV = iY
		a5 = a5 + 2
		goto dw
	}
A:
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	b6 = sZ
	goto cp
du:
	x = iH
	iJ = b5 & -4
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = x + 1
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(iK))) = uint8(sQ)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(sP)
	iL = x + 2
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	iM = x + 3
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(iM))))
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(sS)
	*(*uint8)(unsafe.Add(a, uint32(iM))) = uint8(sR)
	iN = 4
	iO = x + iN
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(iO))))
	iP = x + 5
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(iP))))
	*(*uint8)(unsafe.Add(a, uint32(iO))) = uint8(sU)
	*(*uint8)(unsafe.Add(a, uint32(iP))) = uint8(sT)
	iQ = x + 6
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iR = x + 7
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	*(*uint8)(unsafe.Add(a, uint32(iQ))) = uint8(sW)
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(sV)
	iS = x + 8
	iT = iJ - iN
	if iT != 0 {
		x = iS
		iJ = iT
		goto dx
	}
	if iI == 0 {
		goto A
	}
	iU = iS
	goto dv
cq:
	iZ = 12
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+574)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i0
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+575)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y - i0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y - i1
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+573)))
	i3 = s0
	i4 = k | iZ
	dT = 3
	i5 = k + 16 | iZ
	goto cr
cs:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6
	*(*int32)(unsafe.Add(a, uint32(i5))) = y - i6
	b7 = dT + 1
	goto ct
cu:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i7 == 0 {
		goto o
	}
	i8 = 255
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if i9 == 3 {
		goto dy
	}
	ja = i8
dz:
	if y != 4 {
		goto dA
	}
	dV = ja
dB:
	if i9 == 1 {
		goto dC
	}
	jb = dV
dD:
	if y == 2 {
		goto dE
	}
	jc = dV
dF:
	jd = 0
	b8 = dU
	je = jd
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = 0
	if y != 0 {
		goto dH
	}
	jm = jf
dI:
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(jm)
	jn = 1
	jo = je + jn
	if jo != i7 {
		b8 = b8 + jn
		je = jo
		goto dG
	}
	goto o
dy:
	ja = 17
	goto dz
dA:
	dV = i8
	goto dB
dC:
	jb = 85
	goto dD
dE:
	jc = jb
	goto dF
dH:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	dW = y
	dX = aC - y
	jh = jf
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = dW + (jd - aC)
	if 0 < ji {
		goto dK
	}
	jj = int32(uint32(jg)>>(uint(dX)%32)) & jc
dL:
	jk = jh | jj
	jl = dW - aC
	if 0 < jl {
		dW = jl
		dX = dX + aC
		jh = jk
		goto dJ
	}
	jm = jk
	goto dI
dK:
	jj = jg << (uint(ji) % 32)
	goto dL
cv:
	if b9 == 0 {
		goto o
	}
	jp = 0
	jq = jp
	ca = dU
	dY = jp
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = 0
	jr = dY << 2
	d0 = *(*int32)(unsafe.Add(a, uint32(jr+(k+16))))
	d1 = *(*int32)(unsafe.Add(a, uint32(jr+k)))
	if dZ-d1 < d0 {
		goto dN
	}
	jw = dZ
dO:
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(jw)
	jx = dY + 1
	if jx != b7 {
		goto dP
	}
	jy = 0
dQ:
	jz = 1
	jA = jq + jz
	if jA != b9 {
		jq = jA
		ca = ca + jz
		dY = jy
		goto dM
	}
	goto o
dN:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	aD = d0
	d2 = 0 - d0
	jt = dZ
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s4 = base.B2i32(0 < aD)
	if 0 < aD {
		goto dS
	}
	ju = int32(uint32(js) >> (uint(d2) % 32))
dT:
	jv = ju | jt
	if 0 < aD {
		aD = aD - d1
		d2 = d2 + d1
		jt = jv
		goto dR
	}
	jw = jv
	goto dO
dS:
	ju = js << (uint(aD) % 32)
	goto dT
dP:
	jy = jx
	goto dQ
cx:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+1)))
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	jE = s5 | s6<<8
	aE = d5
	d7 = 0 - d5
	jF = d4
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = base.B2i32(0 < aE)
	if 0 < aE {
		goto dV
	}
	jG = int32(uint32(jE) >> (uint(d7) % 32))
dW:
	jH = jG | jF
	if 0 < aE {
		aE = aE - d6
		d7 = d7 + d6
		jF = jH
		goto dU
	}
	d8 = jH
	goto cy
dV:
	jG = jE << (uint(aE) % 32)
	goto dW
cz:
	jK = jJ
	goto cA
cB:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tr == 8 {
		goto dX
	}
	if Y == 0 {
		goto g
	}
	if Y != 1 {
		goto dY
	}
	ea = aj
dZ:
	tE = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = base.I32_rotl(tE, int32(16))
	goto g
cC:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tc == 8 {
		goto d0
	}
	if aF == 0 {
		goto g
	}
	J = aj
	jT = aF
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(tn)
	jU = J + 3
	to = int32(*(*uint16)(unsafe.Add(a, uint32(jU))))
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	*(*uint8)(unsafe.Add(a, uint32(jU))) = uint8(tp)
	jV = 1
	*(*uint16)(unsafe.Add(a, uint32(J+jV))) = uint16(to)
	jW = J + 6
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(jW))))
	*(*uint16)(unsafe.Add(a, uint32(J+4))) = uint16(tq)
	*(*uint16)(unsafe.Add(a, uint32(jW))) = uint16(tm)
	jX = jT - jV
	if jX != 0 {
		J = J + 8
		jT = jX
		goto d1
	}
	goto g
d0:
	if aF == 0 {
		goto g
	}
	if aF != 1 {
		goto d2
	}
	ak = aj
d3:
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(tk)
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+2)))
	*(*uint16)(unsafe.Add(a, uint32(ak)+1)) = uint16(tl)
	*(*uint8)(unsafe.Add(a, uint32(ak)+3)) = uint8(tj)
	goto g
d2:
	z = aj
	jM = aF & -2
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	jN = z + 1
	te = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(te)
	jO = 2
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(z+jO))))
	*(*uint16)(unsafe.Add(a, uint32(jN))) = uint16(tf)
	*(*uint8)(unsafe.Add(a, uint32(z+3))) = uint8(td)
	jP = z + 4
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jQ = z + 5
	th = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	*(*uint8)(unsafe.Add(a, uint32(jP))) = uint8(th)
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(z+6))))
	*(*uint16)(unsafe.Add(a, uint32(jQ))) = uint16(ti)
	*(*uint8)(unsafe.Add(a, uint32(z+7))) = uint8(tg)
	jR = z + 8
	jS = jM - jO
	if jS != 0 {
		z = jR
		jM = jS
		goto d4
	}
	if aF&1 == 0 {
		goto g
	}
	ak = jR
	goto d3
dX:
	if Y == 0 {
		goto g
	}
	jY = Y & 3
	if 4 <= uint32(Y) {
		goto d5
	}
	ka = aj
d6:
	a7 = ka
	kb = jY
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = 1
	kd = a7 + kc
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(kd))) = uint8(tB)
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(tA)
	ke = kb - kc
	if ke != 0 {
		a7 = a7 + 2
		kb = ke
		goto d7
	}
	goto g
d5:
	A = aj
	jZ = Y & -4
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = A + 1
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(j0))))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(tt)
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ts)
	j1 = A + 2
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	j2 = A + 3
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(j2))))
	*(*uint8)(unsafe.Add(a, uint32(j1))) = uint8(tv)
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(tu)
	j3 = 4
	j4 = A + j3
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	j5 = A + 5
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(j5))))
	*(*uint8)(unsafe.Add(a, uint32(j4))) = uint8(tx)
	*(*uint8)(unsafe.Add(a, uint32(j5))) = uint8(tw)
	j6 = A + 6
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(j6))))
	j7 = A + 7
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(j7))))
	*(*uint8)(unsafe.Add(a, uint32(j6))) = uint8(tz)
	*(*uint8)(unsafe.Add(a, uint32(j7))) = uint8(ty)
	j8 = A + 8
	j9 = jZ - j3
	if j9 != 0 {
		A = j8
		jZ = j9
		goto d8
	}
	if jY == 0 {
		goto g
	}
	ka = j8
	goto d6
dY:
	a8 = aj
	kf = Y & -2
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(a8)))
	kg = 16
	*(*int32)(unsafe.Add(a, uint32(a8))) = base.I32_rotl(tC, kg)
	kh = a8 + 4
	tD = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = base.I32_rotl(tD, kg)
	ki = a8 + 8
	kj = kf - 2
	if kj != 0 {
		a8 = ki
		kf = kj
		goto d9
	}
	if Y&1 == 0 {
		goto g
	}
	ea = ki
	goto dZ
cD:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uc == 8 {
		goto ea
	}
	if ab == 0 {
		goto e
	}
	kX = ab & 3
	if 4 <= uint32(ab) {
		goto eb
	}
	k9 = cb
ec:
	bb = k9 + 3
	la = kX
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	lb = -1
	uE = uD ^ lb
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(uE)
	lc = 1
	ld = bb - lc
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(ld))))
	uG = uF ^ lb
	*(*uint8)(unsafe.Add(a, uint32(ld))) = uint8(uG)
	le = la - lc
	if le != 0 {
		bb = bb + 4
		la = le
		goto ed
	}
	goto e
cE:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if tH == 8 {
		goto ee
	}
	if Z == 0 {
		goto e
	}
	ku = Z & 3
	if 4 <= uint32(Z) {
		goto ef
	}
	kF = cb
eg:
	ba = kF + 7
	kG = ku
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	kH = -1
	t9 = t8 ^ kH
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(t9)
	kI = 1
	kJ = ba - kI
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	ub = ua ^ kH
	*(*uint8)(unsafe.Add(a, uint32(kJ))) = uint8(ub)
	kK = kG - kI
	if kK != 0 {
		ba = ba + 8
		kG = kK
		goto eh
	}
	goto e
ee:
	if Z == 0 {
		goto e
	}
	kk = Z & 3
	if 4 <= uint32(Z) {
		goto ei
	}
	kr = cb
ej:
	cd = kr + 3
	ks = kk
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	tR = tQ ^ -1
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(tR)
	kt = ks - 1
	if kt != 0 {
		cd = cd + 4
		ks = kt
		goto ek
	}
	goto e
ei:
	al = a9 + 8
	kl = Z & -4
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cc = -1
	tJ = tI ^ cc
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(tJ)
	eb = 4
	km = al - eb
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(km))))
	tL = tK ^ cc
	*(*uint8)(unsafe.Add(a, uint32(km))) = uint8(tL)
	kn = al + eb
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(kn))))
	tN = tM ^ cc
	*(*uint8)(unsafe.Add(a, uint32(kn))) = uint8(tN)
	ko = al + 8
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(ko))))
	tP = tO ^ cc
	*(*uint8)(unsafe.Add(a, uint32(ko))) = uint8(tP)
	kp = al + 16
	kq = kl - eb
	if kq != 0 {
		al = kp
		kl = kq
		goto el
	}
	if kk == 0 {
		goto e
	}
	kr = kp - 7
	goto ej
ef:
	B = a9 + 32
	kv = Z & -4
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aa = -1
	tT = tS ^ aa
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(tT)
	kw = B - 25
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	tV = tU ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kw))) = uint8(tV)
	kx = B - 24
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	tX = tW ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kx))) = uint8(tX)
	ky = B - 17
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	tZ = tY ^ aa
	*(*uint8)(unsafe.Add(a, uint32(ky))) = uint8(tZ)
	kz = B - 16
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	t1 = t0 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kz))) = uint8(t1)
	kA = B - 9
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(kA))))
	t3 = t2 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kA))) = uint8(t3)
	kB = B - 8
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	t5 = t4 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kB))) = uint8(t5)
	kC = B - 1
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	t7 = t6 ^ aa
	*(*uint8)(unsafe.Add(a, uint32(kC))) = uint8(t7)
	kD = B + 32
	kE = kv - 4
	if kE != 0 {
		B = kD
		kv = kE
		goto em
	}
	if ku == 0 {
		goto e
	}
	kF = kD - 31
	goto eg
ea:
	if ab == 0 {
		goto e
	}
	kL = ab & 3
	if 4 <= uint32(ab) {
		goto en
	}
	kU = cb
eo:
	cf = kU + 1
	kV = kL
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	um = ul ^ -1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(um)
	kW = kV - 1
	if kW != 0 {
		cf = cf + 2
		kV = kW
		goto ep
	}
	goto e
en:
	am = a9 + 4
	kM = ab & -4
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	ce = -1
	ue = ud ^ ce
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(ue)
	kN = 2
	kO = am - kN
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	ug = uf ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kO))) = uint8(ug)
	kP = am + kN
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	ui = uh ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kP))) = uint8(ui)
	kQ = 4
	kR = am + kQ
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	uk = uj ^ ce
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(uk)
	kS = am + 8
	kT = kM - kQ
	if kT != 0 {
		am = kS
		kM = kT
		goto eq
	}
	if kL == 0 {
		goto e
	}
	kU = kS - 3
	goto eo
eb:
	C = a9 + 16
	kY = ab & -4
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = -1
	uo = un ^ ac
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(uo)
	kZ = C - 13
	up = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	uq = up ^ ac
	*(*uint8)(unsafe.Add(a, uint32(kZ))) = uint8(uq)
	k0 = C - 12
	ur = int32(*(*uint8)(unsafe.Add(a, uint32(k0))))
	us = ur ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k0))) = uint8(us)
	k1 = C - 9
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(k1))))
	uu = ut ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k1))) = uint8(uu)
	k2 = C - 8
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	uw = uv ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k2))) = uint8(uw)
	k3 = C - 5
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	uy = ux ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k3))) = uint8(uy)
	k4 = 4
	k5 = C - k4
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(k5))))
	uA = uz ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k5))) = uint8(uA)
	k6 = C - 1
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(k6))))
	uC = uB ^ ac
	*(*uint8)(unsafe.Add(a, uint32(k6))) = uint8(uC)
	k7 = C + 16
	k8 = kY - k4
	if k8 != 0 {
		C = k7
		kY = k8
		goto er
	}
	if kX == 0 {
		goto e
	}
	k9 = k7 - 15
	goto ec
cF:
	uH = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ad = uH + 1
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ec&2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch uI - 8 {
	case 0:
		goto es
	default:
	case 8:
		goto et
	}
c:
	vf = *(*int32)(unsafe.Add(a, uint32(c)+224))
	lX = vf
	goto cG
et:
	switch ec - 2 {
	case 0:
		goto eu
	default:
		goto c
	case 4:
		goto ev
	}
es:
	switch ec - 2 {
	case 0:
	default:
		goto c
	case 4:
		goto ew
	}
	if l == 0 {
		goto c
	}
	lw = l & 3
	if 4 <= uint32(l) {
		goto ex
	}
	lH = ad
ey:
	lI = lw
	bd = lH
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = bd + 2
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(lJ))) = uint8(u2)
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(u1)
	lK = lI - 1
	if lK != 0 {
		lI = lK
		bd = bd + 3
		goto ez
	}
	goto c
ew:
	if l == 0 {
		goto c
	}
	lg = l & 3
	if 4 <= uint32(l) {
		goto eA
	}
	ls = ad
eB:
	lt = lg
	bc = ls
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = bc + 2
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	uS = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(lu))) = uint8(uS)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(uR)
	lv = lt - 1
	if lv != 0 {
		lt = lv
		bc = bc + 4
		goto eC
	}
	goto c
eA:
	D = ad
	lh = l & -4
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	li = D + 2
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(li))))
	uK = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(li))) = uint8(uK)
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(uJ)
	lj = 4
	lk = D + lj
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(lk))))
	ll = D + 6
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	*(*uint8)(unsafe.Add(a, uint32(lk))) = uint8(uM)
	*(*uint8)(unsafe.Add(a, uint32(ll))) = uint8(uL)
	lm = D + 8
	uN = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	ln = D + 10
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(ln))))
	*(*uint8)(unsafe.Add(a, uint32(lm))) = uint8(uO)
	*(*uint8)(unsafe.Add(a, uint32(ln))) = uint8(uN)
	lo = D + 12
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(lo))))
	lp = D + 14
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(lp))))
	*(*uint8)(unsafe.Add(a, uint32(lo))) = uint8(uQ)
	*(*uint8)(unsafe.Add(a, uint32(lp))) = uint8(uP)
	lq = D + 16
	lr = lh - lj
	if lr != 0 {
		D = lq
		lh = lr
		goto eD
	}
	if lg == 0 {
		goto c
	}
	ls = lq
	goto eB
ex:
	E = ad
	lx = l & -4
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = E + 2
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(ly))))
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ly))) = uint8(uU)
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(uT)
	lz = E + 3
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(lz))))
	lA = E + 5
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(lA))))
	*(*uint8)(unsafe.Add(a, uint32(lz))) = uint8(uW)
	*(*uint8)(unsafe.Add(a, uint32(lA))) = uint8(uV)
	lB = E + 6
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(lB))))
	lC = E + 8
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	*(*uint8)(unsafe.Add(a, uint32(lB))) = uint8(uY)
	*(*uint8)(unsafe.Add(a, uint32(lC))) = uint8(uX)
	lD = E + 9
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(lD))))
	lE = E + 11
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(lE))))
	*(*uint8)(unsafe.Add(a, uint32(lD))) = uint8(u0)
	*(*uint8)(unsafe.Add(a, uint32(lE))) = uint8(uZ)
	lF = E + 12
	lG = lx - 4
	if lG != 0 {
		E = lF
		lx = lG
		goto eE
	}
	if lw == 0 {
		goto c
	}
	lH = lF
	goto ey
eu:
	if l == 0 {
		goto c
	}
	if l != 1 {
		goto eF
	}
	bf = ad
eG:
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	ve = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bf))) = uint16(ve)
	*(*uint16)(unsafe.Add(a, uint32(bf)+4)) = uint16(vd)
	goto c
ev:
	if l == 0 {
		goto c
	}
	if l != 1 {
		goto eH
	}
	be = ad
eI:
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	u8 = int32(*(*uint16)(unsafe.Add(a, uint32(be)+4)))
	*(*uint16)(unsafe.Add(a, uint32(be))) = uint16(u8)
	*(*uint16)(unsafe.Add(a, uint32(be)+4)) = uint16(u7)
	goto c
eH:
	lL = l & -2
	an = ad
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u3 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	lM = an + 4
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(lM))))
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(u4)
	*(*uint16)(unsafe.Add(a, uint32(lM))) = uint16(u3)
	lN = an + 8
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(lN))))
	lO = an + 12
	u6 = int32(*(*uint16)(unsafe.Add(a, uint32(lO))))
	*(*uint16)(unsafe.Add(a, uint32(lN))) = uint16(u6)
	*(*uint16)(unsafe.Add(a, uint32(lO))) = uint16(u5)
	lP = an + 16
	lQ = lL - 2
	if lQ != 0 {
		lL = lQ
		an = lP
		goto eJ
	}
	if l&1 == 0 {
		goto c
	}
	be = lP
	goto eI
eF:
	lR = l & -2
	ao = ad
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u9 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	lS = ao + 4
	va = int32(*(*uint16)(unsafe.Add(a, uint32(lS))))
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(va)
	*(*uint16)(unsafe.Add(a, uint32(lS))) = uint16(u9)
	lT = ao + 6
	vb = int32(*(*uint16)(unsafe.Add(a, uint32(lT))))
	lU = ao + 10
	vc = int32(*(*uint16)(unsafe.Add(a, uint32(lU))))
	*(*uint16)(unsafe.Add(a, uint32(lT))) = uint16(vc)
	*(*uint16)(unsafe.Add(a, uint32(lU))) = uint16(vb)
	lV = ao + 12
	lW = lR - 2
	if lW != 0 {
		lR = lW
		ao = lV
		goto eK
	}
	if l&1 == 0 {
		goto c
	}
	bf = lV
	goto eG
cI:
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	switch vs - 8 {
	case 0:
		goto eL
	default:
		goto f
	case 8:
		goto eM
	}
cH:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if cg == 0 {
		goto f
	}
	lY = cg & 3
	if 4 <= uint32(cg) {
		goto eN
	}
	l8 = aG
eO:
	l9 = lY
	ci = l8
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	vr = vq ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(vr)
	ma = 1
	mb = l9 - ma
	if mb != 0 {
		l9 = mb
		ci = ci + ma
		goto eP
	}
	goto f
eN:
	ap = aG
	lZ = cg & -4
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	ch = -1
	vj = vi ^ ch
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(vj)
	l2 = ap + 1
	vk = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	vl = vk ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(vl)
	l3 = ap + 2
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	vn = vm ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(vn)
	l4 = ap + 3
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	vp = vo ^ ch
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(vp)
	l5 = 4
	l6 = ap + l5
	l7 = lZ - l5
	if l7 != 0 {
		ap = l6
		lZ = l7
		goto eQ
	}
	if lY == 0 {
		goto f
	}
	l8 = l6
	goto eO
eM:
	ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ef == 0 {
		goto f
	}
	mo = 1
	mp = int32(uint32(ef-mo)>>2) + mo
	mq = mp & 3
	if 13 <= uint32(ef) {
		goto eR
	}
	mC = aG
eS:
	mD = mq
	bg = mC
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	mE = -1
	vU = vT ^ mE
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(vU)
	mF = 1
	mG = bg + mF
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	vW = vV ^ mE
	*(*uint8)(unsafe.Add(a, uint32(mG))) = uint8(vW)
	mH = mD - mF
	if mH != 0 {
		mD = mH
		bg = bg + 4
		goto eT
	}
	goto f
eL:
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ed == 0 {
		goto f
	}
	ee = 1
	mc = int32(uint32(ed-ee)>>(uint(ee)%32)) + ee
	md = mc & 3
	if 7 <= uint32(ed) {
		goto eU
	}
	ml = aG
eV:
	mm = md
	ck = ml
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vB = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	vC = vB ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(vC)
	mn = mm - 1
	if mn != 0 {
		mm = mn
		ck = ck + 2
		goto eW
	}
	goto f
eU:
	aq = aG
	me = mc & -4
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cj = -1
	vu = vt ^ cj
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(vu)
	mf = aq + 2
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	vw = vv ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mf))) = uint8(vw)
	mg = 4
	mh = aq + mg
	vx = int32(*(*uint8)(unsafe.Add(a, uint32(mh))))
	vy = vx ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mh))) = uint8(vy)
	mi = aq + 6
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(mi))))
	vA = vz ^ cj
	*(*uint8)(unsafe.Add(a, uint32(mi))) = uint8(vA)
	mj = aq + 8
	mk = me - mg
	if mk != 0 {
		aq = mj
		me = mk
		goto eX
	}
	if md == 0 {
		goto f
	}
	ml = mj
	goto eV
eR:
	F = aG
	mr = mp & 2147483644
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ae = -1
	vE = vD ^ ae
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(vE)
	ms = F + 1
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	vG = vF ^ ae
	*(*uint8)(unsafe.Add(a, uint32(ms))) = uint8(vG)
	mt = 4
	mu = F + mt
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(mu))))
	vI = vH ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mu))) = uint8(vI)
	mv = F + 5
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(mv))))
	vK = vJ ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mv))) = uint8(vK)
	mw = F + 8
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(mw))))
	vM = vL ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mw))) = uint8(vM)
	mx = F + 9
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(mx))))
	vO = vN ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mx))) = uint8(vO)
	my = F + 12
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(my))))
	vQ = vP ^ ae
	*(*uint8)(unsafe.Add(a, uint32(my))) = uint8(vQ)
	mz = F + 13
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(mz))))
	vS = vR ^ ae
	*(*uint8)(unsafe.Add(a, uint32(mz))) = uint8(vS)
	mA = F + 16
	mB = mr - mt
	if mB != 0 {
		F = mA
		mr = mB
		goto eY
	}
	if mq == 0 {
		goto f
	}
	mC = mA
	goto eS
aJ:
	switch cl - 2 {
	case 0:
		mV = 6
		goto T
	default:
		goto l
	case 4:
		goto eZ
	}
aI:
	switch cl - 2 {
	case 0:
		eg = 3
	default:
		goto l
	case 4:
		goto e0
	}
e1:
	if aH == 0 {
		goto l
	}
	mK = 1
	mL = mJ + mK
	if aH != mK {
		goto e2
	}
	aJ = mL
e3:
	wa = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	wb = wa - mU
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(wb)
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	wd = wc - mU
	*(*uint8)(unsafe.Add(a, uint32(aJ)+2)) = uint8(wd)
	goto l
e0:
	eg = 4
	goto e1
e2:
	mM = aH & -2
	aI = mL
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 2
	mN = aI + eh
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	mO = 1
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(aI+mO))))
	v3 = v2 - mP
	*(*uint8)(unsafe.Add(a, uint32(mN))) = uint8(v3)
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	v5 = v4 - mP
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(v5)
	bh = eg + aI
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(bh+mO))))
	v7 = v6 - mQ
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(v7)
	mR = bh + eh
	v8 = int32(*(*uint8)(unsafe.Add(a, uint32(mR))))
	v9 = v8 - mQ
	*(*uint8)(unsafe.Add(a, uint32(mR))) = uint8(v9)
	mS = eg + bh
	mT = mM - eh
	if mT != 0 {
		mM = mT
		aI = mS
		goto e4
	}
	if aH&1 == 0 {
		goto l
	}
	aJ = mS
	goto e3
T:
	if aH == 0 {
		goto l
	}
	mW = aH
	af = mJ + 3
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = af + 3
	we = int32(*(*uint8)(unsafe.Add(a, uint32(mX))))
	mY = 2
	mZ = af + mY
	wf = int32(*(*uint8)(unsafe.Add(a, uint32(mZ))))
	bi = 8
	ei = 1
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(af+ei))))
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	m0 = wg | wh<<(uint(bi)%32)
	m1 = we | wf<<(uint(bi)%32) - m0
	*(*uint8)(unsafe.Add(a, uint32(mX))) = uint8(m1)
	m2 = af - ei
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(m2))))
	m3 = af - mY
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	m4 = wi | wj<<(uint(bi)%32) - m0
	*(*uint8)(unsafe.Add(a, uint32(m2))) = uint8(m4)
	wk = int32(uint32(m1) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(mZ))) = uint8(wk)
	wl = int32(uint32(m4) >> (uint(bi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(m3))) = uint8(wl)
	m5 = mW - ei
	if m5 != 0 {
		mW = m5
		af = mV + af
		goto e5
	}
	goto l
eZ:
	mV = 8
	goto T
aK:
	if ag == 0 {
		goto b
	}
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if int32(uint32(wz)>>(uint(ek)%32)) != 0 {
		goto e6
	}
e7:
	if ag < 2 {
		goto b
	}
	eK = ar - 1
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if wA != 0 {
		goto e9
	}
fa:
	ni = eK - 1
	if uint32(bj) < uint32(ni) {
		eK = ni
		goto e8
	}
	goto b
aL:
	if ag == 0 {
		goto b
	}
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	cq = int32(uint32(wt) >> (uint(ek) % 32))
	ew = int32(uint32(cq) >> 6)
	ex = 3
	ey = int32(uint32(cq)>>4) & ex
	ez = int32(uint32(cq)>>2) & ex
	eA = cq & ex
	eB = *(*int32)(unsafe.Add(a, uint32(c)+428))
	wu = base.B2i32(eB < eA)
	if eB < eA {
		goto fb
	}
	cr = eB
fc:
	wv = base.B2i32(uint32(cr) < uint32(ez))
	if uint32(cr) < uint32(ez) {
		goto fd
	}
	cs = cr
fe:
	ww = base.B2i32(uint32(cs) < uint32(ey))
	if uint32(cs) < uint32(ey) {
		goto ff
	}
	ct = cs
fg:
	if uint32(ct) < uint32(ew) {
		goto fh
	}
	eC = ct
fi:
	nf = 0
	if base.B2i32(ww|(wv|wu) == nf)&base.B2i32(uint32(ew) <= uint32(ct)) == nf {
		goto fj
	}
fk:
	if ag < 2 {
		goto b
	}
	cu = eC
	eD = ar - 1
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eE = int32(uint32(cv) >> 6)
	eF = 3
	eG = int32(uint32(cv)>>4) & eF
	eH = int32(uint32(cv)>>2) & eF
	eI = cv & eF
	if cu < eI {
		goto fm
	}
	cw = cu
fn:
	wx = base.B2i32(uint32(cw) < uint32(eH))
	if uint32(cw) < uint32(eH) {
		goto fo
	}
	cx = cw
fp:
	wy = base.B2i32(uint32(cx) < uint32(eG))
	if uint32(cx) < uint32(eG) {
		goto fq
	}
	cy = cx
fr:
	if uint32(cy) < uint32(eE) {
		goto fs
	}
	eJ = cy
ft:
	ng = 0
	if base.B2i32(wy|(base.B2i32(uint32(cu) < uint32(eI))|wx) == ng)&base.B2i32(uint32(eE) <= uint32(cy)) == ng {
		goto fu
	}
fv:
	nh = eD - 1
	if uint32(bj) < uint32(nh) {
		cu = eJ
		eD = nh
		goto fl
	}
	goto b
aM:
	if ag == 0 {
		goto b
	}
	wr = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	nb = int32(uint32(wr) >> (uint(ek) % 32))
	eo = int32(uint32(nb) >> 4)
	ep = nb & 15
	eq = *(*int32)(unsafe.Add(a, uint32(c)+428))
	ws = base.B2i32(eq < ep)
	if eq < ep {
		goto fw
	}
	cn = eq
fx:
	if uint32(cn) < uint32(eo) {
		goto fy
	}
	er = cn
fz:
	nc = 0
	if base.B2i32(ws == nc)&base.B2i32(uint32(eo) <= uint32(cn)) == nc {
		goto fA
	}
fB:
	if ag < 2 {
		goto b
	}
	co = er
	es = ar - 1
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	et = int32(uint32(nd) >> 4)
	eu = nd & 15
	if co < eu {
		goto fD
	}
	cp = co
fE:
	if uint32(cp) < uint32(et) {
		goto fF
	}
	ev = cp
fG:
	if base.B2i32(uint32(et) <= uint32(cp))&base.B2i32(uint32(eu) <= uint32(co)) == 0 {
		goto fH
	}
fI:
	ne = es - 1
	if uint32(bj) < uint32(ne) {
		co = ev
		es = ne
		goto fC
	}
	goto b
aN:
	if ag == 0 {
		goto b
	}
	wq = *(*int32)(unsafe.Add(a, uint32(c)+428))
	el = ar
	em = wq
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if em < en {
		goto fK
	}
	m9 = em
fL:
	na = el - 1
	if uint32(bj) < uint32(na) {
		el = na
		em = m9
		goto fJ
	}
	goto b
fK:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = en
	m9 = en
	goto fL
fw:
	cn = ep
	goto fx
fy:
	er = eo
	goto fz
fA:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = er
	goto fB
fD:
	cp = eu
	goto fE
fF:
	ev = et
	goto fG
fH:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = ev
	goto fI
fb:
	cr = eA
	goto fc
fd:
	cs = ez
	goto fe
ff:
	ct = ey
	goto fg
fh:
	eC = ew
	goto fi
fj:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = eC
	goto fk
fm:
	cw = eI
	goto fn
fo:
	cx = eH
	goto fp
fq:
	cy = eG
	goto fr
fs:
	eJ = eE
	goto ft
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = eJ
	goto fv
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = 1
	goto e7
e9:
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = 1
	goto fa
aO:
	ai = -257
	p = ah & (0 - ah)
	goto q
aP:
	ai = 0
	p = ah
	goto q
aQ:
	nm = nl
	nn = f & 33554428
	bk = i
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(*(*int8)(unsafe.Add(a, uint32(bk+1))))
	np = no & 255
	if no < 0 {
		goto fN
	}
	nq = np
fO:
	nr = int32(*(*int8)(unsafe.Add(a, uint32(bk+2))))
	ns = nr & 255
	if nr < 0 {
		goto fP
	}
	nt = ns
fQ:
	nu = int32(*(*int8)(unsafe.Add(a, uint32(bk+3))))
	nv = nu & 255
	if nu < 0 {
		goto fR
	}
	nw = nv
fS:
	eM = bk + 4
	nx = int32(*(*int8)(unsafe.Add(a, uint32(eM))))
	ny = nx & 255
	if nx < 0 {
		goto fT
	}
	nz = ny
fU:
	eN = nm + nq + nt + nw + nz
	nA = nn - 4
	if nA != 0 {
		nm = eN
		nn = nA
		bk = eM
		goto fM
	}
	if nk == 0 {
		ai = eN
		p = ah
		goto q
	}
	nB = eN
	nC = eM
	goto aR
fN:
	nq = 256 - np
	goto fO
fP:
	nt = 256 - ns
	goto fQ
fR:
	nw = 256 - nv
	goto fS
fT:
	nz = 256 - ny
	goto fU
aT:
	nH = 256 - nG
	goto aU
aV:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+400))
	eP = 1
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(eP)
	eQ = i + eP
	eR = bl + eP
	if e == 0 {
		cz = eR
		cA = eQ
		goto U
	}
	nL = 7
	nM = e & nL
	if uint32(nL) <= uint32(e-1) {
		goto fV
	}
	nW = eR
	nX = eQ
fW:
	nY = nM
	eV = nW
	eW = nX
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(wK)
	eX = 1
	nZ = eW + eX
	n0 = eV + eX
	n1 = nY - eX
	if n1 != 0 {
		nY = n1
		eV = n0
		eW = nZ
		goto fX
	}
	cz = n0
	cA = nZ
U:
	if uint32(f) <= uint32(e) {
		o = bl
		goto d
	}
	eY = (f - e) & 3
	if eY == 0 {
		goto fY
	}
	n2 = eY
	eZ = cz
	e0 = cA
	n3 = i
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	cB = 1
	e1 = n3 + cB
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	wN = wL - wM
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(wN)
	n4 = eZ + cB
	n5 = e0 + cB
	n6 = n2 - cB
	if n6 != 0 {
		n2 = n6
		eZ = n4
		e0 = n5
		n3 = e1
		goto fZ
	}
	n7 = eY + e
	n8 = n4
	n9 = n5
	oa = e1
f0:
	if 4294967292 < uint32(e-f) {
		o = bl
		goto d
	}
	aK = oa + 4
	ob = f - n7
	aL = n8
	aM = n9
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	e2 = 3
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e2))))
	wQ = wO - wP
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(wQ)
	e3 = 1
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e3))))
	e4 = 2
	wS = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e4))))
	wT = wR - wS
	*(*uint8)(unsafe.Add(a, uint32(aL+e3))) = uint8(wT)
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e4))))
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(aK-e3))))
	wW = wU - wV
	*(*uint8)(unsafe.Add(a, uint32(aL+e4))) = uint8(wW)
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(aM+e2))))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	wZ = wX - wY
	*(*uint8)(unsafe.Add(a, uint32(aL+e2))) = uint8(wZ)
	cC = 4
	oc = ob - cC
	if oc != 0 {
		aK = aK + cC
		ob = oc
		aL = aL + cC
		aM = aM + cC
		goto f1
	}
	o = bl
	goto d
fV:
	nN = e & 56
	K = eR
	L = eQ
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(wC)
	nO = 1
	wD = int32(*(*uint8)(unsafe.Add(a, uint32(L+nO))))
	*(*uint8)(unsafe.Add(a, uint32(K+nO))) = uint8(wD)
	nP = 2
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(L+nP))))
	*(*uint8)(unsafe.Add(a, uint32(K+nP))) = uint8(wE)
	nQ = 3
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(L+nQ))))
	*(*uint8)(unsafe.Add(a, uint32(K+nQ))) = uint8(wF)
	nR = 4
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(L+nR))))
	*(*uint8)(unsafe.Add(a, uint32(K+nR))) = uint8(wG)
	nS = 5
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(L+nS))))
	*(*uint8)(unsafe.Add(a, uint32(K+nS))) = uint8(wH)
	nT = 6
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(L+nT))))
	*(*uint8)(unsafe.Add(a, uint32(K+nT))) = uint8(wI)
	nU = 7
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(L+nU))))
	*(*uint8)(unsafe.Add(a, uint32(K+nU))) = uint8(wJ)
	eS = 8
	eT = L + eS
	eU = K + eS
	nV = nN - eS
	if nV != 0 {
		nN = nV
		K = eU
		L = eT
		goto f2
	}
	if nM == 0 {
		cz = eU
		cA = eT
		goto U
	}
	nW = eU
	nX = eT
	goto fW
fY:
	n7 = e
	n8 = cz
	n9 = cA
	oa = i
	goto f0
aW:
	cF = 0
	fj = cE
	fk = e6
	goto I
aX:
	ot = 0
	ou = cE
	ov = e6
	goto a7
aZ:
	ol = 256 - ok
	goto a0
a1:
	on = 256 - om
	goto a2
a3:
	op = 256 - oo
	goto a4
a5:
	or = 256 - oq
	goto a6
a9:
	oz = 256 - oy
	goto ba
bc:
	oG = 256 - oF
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = oH
	goto bf
bg:
	as = *(*int32)(unsafe.Add(a, uint32(c)+400))
	w2 = 2
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(w2)
	if f == 0 {
		o = as
		goto d
	}
	oI = 3
	oJ = f & oI
	fq = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if uint32(f-1) < uint32(oI) {
		goto f3
	}
	bm = 0
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = bm + as
	fr = 1
	cL = bm + i
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+fr))))
	cM = fq + bm
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+fr))))
	w5 = w3 - w4
	*(*uint8)(unsafe.Add(a, uint32(cK+fr))) = uint8(w5)
	fs = 2
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+fs))))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+fs))))
	w8 = w6 - w7
	*(*uint8)(unsafe.Add(a, uint32(cK+fs))) = uint8(w8)
	ft = 3
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(cL+ft))))
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(cM+ft))))
	xb = w9 - xa
	*(*uint8)(unsafe.Add(a, uint32(cK+ft))) = uint8(xb)
	cN = 4
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(cL+cN))))
	xd = int32(*(*uint8)(unsafe.Add(a, uint32(cM+cN))))
	xe = xc - xd
	*(*uint8)(unsafe.Add(a, uint32(cK+cN))) = uint8(xe)
	bn = bm + cN
	if f&-4 != bn {
		bm = bn
		goto f4
	}
	if oJ == 0 {
		o = as
		goto d
	}
	oK = fq + bn
	oL = bn + i
	oM = bn + as
f5:
	fu = 1
	fv = oK + fu
	oN = oJ
	fw = oM + fu
	fx = oL + fu
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xf = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	xh = xf - xg
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(xh)
	cO = 1
	oO = oN - cO
	if oO != 0 {
		fv = fv + cO
		oN = oO
		fw = fw + cO
		fx = fx + cO
		goto f6
	}
	o = as
	goto d
f3:
	oK = fq
	oL = i
	oM = as
	goto f5
bh:
	cT = 0
	goto L
bj:
	oR = 256 - oQ
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = oS
	goto bm
bn:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+400))
	xm = 3
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(xm)
	fD = 1
	cV = i + fD
	cW = bo + fD
	xn = *(*int32)(unsafe.Add(a, uint32(c)+392))
	cX = xn + fD
	if e == 0 {
		bs = cX
		bt = cW
		bu = cV
		goto V
	}
	oT = 3
	oU = e & oT
	if uint32(oT) <= uint32(e-1) {
		goto f7
	}
	oY = cX
	oZ = cW
	o0 = cV
f8:
	fG = oY
	fH = oZ
	fI = o0
	o1 = oU
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	br = 1
	xC = xA - int32(uint32(xB)>>(uint(br)%32))
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(xC)
	o2 = fI + br
	o3 = fH + br
	o4 = fG + br
	o5 = o1 - br
	if o5 != 0 {
		fG = o4
		fH = o3
		fI = o2
		o1 = o5
		goto f9
	}
	bs = o4
	bt = o3
	bu = o2
V:
	if uint32(f) <= uint32(e) {
		o = bo
		goto d
	}
	o6 = 1
	o7 = e + o6
	if (f-e)&o6 != 0 {
		goto ga
	}
	o8 = bs
	o9 = bt
	pa = bu
	pb = e
	pc = i
gb:
	if o7 == f {
		o = bo
		goto d
	}
	c1 = o8
	c2 = pc + 2
	c3 = o9
	c4 = pa
	pd = f - pb
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	aR = 1
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(c2-aR))))
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	xK = xH - int32(uint32(xI+xJ)>>(uint(aR)%32))
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(xK)
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(c4+aR))))
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	xN = int32(*(*uint8)(unsafe.Add(a, uint32(c1+aR))))
	xO = xL - int32(uint32(xM+xN)>>(uint(aR)%32))
	*(*uint8)(unsafe.Add(a, uint32(c3+aR))) = uint8(xO)
	bw = 2
	pe = pd - bw
	if pe != 0 {
		c1 = c1 + bw
		c2 = c2 + bw
		c3 = c3 + bw
		c4 = c4 + bw
		pd = pe
		goto gc
	}
	o = bo
	goto d
f7:
	bp = 0
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = bp + cW
	cZ = bp + cV
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	c0 = cX + bp
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	at = 1
	xq = xo - int32(uint32(xp)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(xq)
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+at))))
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(c0+at))))
	xt = xr - int32(uint32(xs)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+at))) = uint8(xt)
	fE = 2
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+fE))))
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(c0+fE))))
	xw = xu - int32(uint32(xv)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+fE))) = uint8(xw)
	fF = 3
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+fF))))
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(c0+fF))))
	xz = xx - int32(uint32(xy)>>(uint(at)%32))
	*(*uint8)(unsafe.Add(a, uint32(cY+fF))) = uint8(xz)
	bq = bp + 4
	if e&60 != bq {
		bp = bq
		goto gd
	}
	oV = cX + bq
	oW = bq + cW
	oX = bq + cV
	if oU == 0 {
		bs = oV
		bt = oW
		bu = oX
		goto V
	}
	oY = oV
	oZ = oW
	o0 = oX
	goto f8
ga:
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	bv = 1
	xG = xD - int32(uint32(xE+xF)>>(uint(bv)%32))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(xG)
	o8 = bs + bv
	o9 = bt + bv
	pa = bu + bv
	pb = o7
	pc = i + bv
	goto gb
bo:
	c8 = 0
	fS = c7
	fT = c6
	fU = bx
	goto N
bp:
	pr = 0
	fN = c7
	fO = bx
	fP = c6
	goto bv
br:
	pl = 256 - pk
	goto bs
bt:
	pn = 256 - pm
	goto bu
bw:
	pt = 256 - ps
	goto bx
bz:
	pw = 256 - pv
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = c5
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = px
	goto bC
B:
	if uint32(f) <= uint32(e) {
		o = dd
		goto d
	}
	gB = gy
	gC = bC
	qg = f - e
	gD = gz
	gE = gA
	gF = bD
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yq = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	gH = qi - gG
	qj = 31
	qk = gH >> (uint(qj) % 32)
	ql = gH ^ qk - qk
	gI = qh - gG
	qm = gH + gI
	qn = qm >> (uint(qj) % 32)
	qo = qm ^ qn - qn
	if uint32(qo) < uint32(ql) {
		goto gf
	}
	gJ = qh
gg:
	qp = gI >> 31
	qq = gI ^ qp - qp
	if uint32(qo) < uint32(qq) {
		goto gh
	}
	qr = qi
gi:
	if uint32(ql) < uint32(qq) {
		goto gj
	}
	qs = qr
gk:
	yr = yq - qs
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(yr)
	aT = 1
	qt = qg - aT
	if qt != 0 {
		gB = gB + aT
		gC = gC + aT
		qg = qt
		gD = gD + aT
		gE = gE + aT
		gF = gF + aT
		goto ge
	}
	o = dd
	goto d
W:
	gv = p8
	gw = p9
	qb = pz
	gx = qa
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yn = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	yp = yn - yo
	*(*uint8)(unsafe.Add(a, uint32(gx))) = uint8(yp)
	dm = 1
	qc = gv + dm
	qd = gx + dm
	qe = gw + dm
	qf = qb - dm
	if qf != 0 {
		gv = qc
		gw = qe
		qb = qf
		gx = qd
		goto gl
	}
	gy = qc
	gz = qe
	gA = qd
	goto B
gm:
	p5 = bF + bC
	p6 = bF + de
	p7 = bF + bD
	if pz == 0 {
		gy = p7
		gz = p5
		gA = p6
		goto B
	}
	p8 = p7
	p9 = p5
	qa = p6
	goto W
bD:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+400))
	x0 = 4
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(x0)
	f1 = 1
	bC = i + f1
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+392))
	bD = x1 + f1
	de = dd + f1
	if e == 0 {
		goto gn
	}
	py = 3
	pz = e & py
	if uint32(e-1) < uint32(py) {
		goto gp
	}
	bE = 0
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = bE + de
	dg = bE + bC
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	dh = bE + bD
	x3 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	x4 = x2 - x3
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(x4)
	f2 = 1
	x5 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f2))))
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f2))))
	x7 = x5 - x6
	*(*uint8)(unsafe.Add(a, uint32(df+f2))) = uint8(x7)
	f3 = 2
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f3))))
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f3))))
	ya = x8 - x9
	*(*uint8)(unsafe.Add(a, uint32(df+f3))) = uint8(ya)
	f4 = 3
	yb = int32(*(*uint8)(unsafe.Add(a, uint32(dg+f4))))
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(dh+f4))))
	yd = yb - yc
	*(*uint8)(unsafe.Add(a, uint32(df+f4))) = uint8(yd)
	bF = bE + 4
	if e&60 != bF {
		bE = bF
		goto gq
	}
	goto gm
gn:
	gy = bD
	gz = bC
	gA = de
	goto B
gp:
	p8 = bD
	p9 = bC
	qa = de
	goto W
bE:
	gf = bG
	gg = dj
	dk = 0
	gh = bH
	goto P
bF:
	ga = bH
	gb = bG
	gc = dj
	pM = 0
	goto bL
bH:
	pG = 256 - pF
	goto bI
bJ:
	pI = 256 - pH
	goto bK
bM:
	pO = 256 - pN
	goto bN
bP:
	gs = gp
	goto bQ
bR:
	p0 = gs
	goto bS
bT:
	p1 = gs
	goto bU
bV:
	p3 = 256 - p2
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = di
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = p4
	goto bY
gf:
	gJ = gG
	goto gg
gh:
	qr = gJ
	goto gi
gj:
	qs = gJ
	goto gk
bZ:
	yu = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = qu
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = yu
	goto b0
b1:
	if c == 0 {
		goto u
	}
	yy = *(*int32)(unsafe.Add(a, uint32(c)+384))
	yz = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if uint32(yz) <= uint32(yy) {
		goto u
	}
	qx = 0
	m.StepsLeft = b - 1
	Fn16161(m, c, qx, qx, 2)
	a = m.M
	b = m.StepsLeft
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 0
	qy = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if qy != 0 {
		goto gr
	}
u:
	goto b2
gr:
	m.StepsLeft = b - 1
	m.T0[qy].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn18295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ar, bL, c, T, bM, U, aO, j, k, V, aP, l, aQ, D, aR, e int32
	var h, aS, aT, as, aU, aV, aW, aX, bN, bO, bP, aY, bQ, v, E, aZ int32
	var a0, a1, a2, w, a3, W, at, au, av, aw, bR, a4, r, a5, a6, a7 int32
	var a8, i, n, s, a9, ba, F, bb, G, H, bc, X, Y, bd, be, Z int32
	var ax, bf, bg, bh, I, aa, ab, J, ay, bS, bi, bT, bj, az, K, bU int32
	var bk, bl, bm, aA, bn, bV, bW, ac, bX, x, bY, y, aB, bo, bp, ad int32
	var aC, bZ, aD, bq, br, L, N, ae, af, bs, aE, O, ag, ah, t, f int32
	var o, g, aF, bt, bu, b0, aG, bv, bw, bx, ai, by, z, b1, aH, bz int32
	var bA, p, bB, aI, bC, b2, P, aJ, aj, ak, al, am, an, ao, Q, d int32
	var A, q, ap, bD, u, aK, bE, b3, B, b4, aL, bF, bG, R, b5, bH int32
	var b6, C, b7, aM, bI, bJ, S, aq, b8, b9, bK int32
	var aN int64
	ar = 0
	bL = m.G0
	c = bL - 32
	m.G0 = c
	if l0 == 4 {
		goto C
	}
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(c)+12)) = aN
	*(*int64)(unsafe.Add(b, uint32(c)+20)) = aN
	*(*int64)(unsafe.Add(b, uint32(c)+4)) = aN
	*(*int32)(unsafe.Add(b, uint32(c))) = l5
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l6
	if l0 == 2 {
		goto D
	}
	bs = 55324288
E:
	aE = l1 & 16384
	O = 0
	ag = ar
	ah = ar
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l6 <= O {
		goto F
	}
	t = O
	f = ag
	o = ah
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l5+t<<1))))
	if uint32(g) <= 382 {
		goto H
	}
	if 55295 < uint32(g) {
		al = t
		am = g
		an = f
		ao = o
		goto c
	}
	bu = *(*int32)(unsafe.Add(b, _consts[37]))
	b0 = int32(*(*uint16)(unsafe.Add(b, uint32(bu+int32(uint32(g)>>4)&4094))))
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(bu+b0<<3+g&31<<1))))
	if aG&8 != 0 {
		al = t
		am = g
		an = f
		ao = o
		goto c
	}
	bv = 1
	bw = t + bv
	bx = base.I32_extend16_s(aG) >> 7
	if base.B2i32(bx == 0)|base.B2i32(aG&3 != bv) != 0 {
		P = bw
		aJ = g
		aj = f
		ak = o
		goto h
	}
	ai = bw
	by = bx
I:
	z = ai + (o ^ -1)
	if z <= 0 {
		goto J
	}
	if l7 != 0 {
		goto K
	}
L:
	if aE != 0 {
		goto M
	}
	if uint32(f^2147483647) < uint32(z) {
		goto d
	}
	aH = f + z
	if l4 < aH {
		p = aH
		goto i
	}
	bz = 1
	if z <= 0 {
		goto s
	}
	bA = z << 1
	if bA == 0 {
		goto s
	}
	base.MemoryCopy(m, l3+f<<(uint(bz)%32), l5+o<<(uint(bz)%32), bA)
s:
	p = aH
i:
	if p < 0 {
		goto d
	}
	bB = g + by
	if p < l4 {
		goto N
	}
	if p == 2147483647 {
		aI = -1
		goto O
	}
P:
	aI = p + 1
O:
	if l7 != 0 {
		goto Q
	}
R:
	if 0 <= aI {
		P = ai
		aJ = bB
		aj = aI
		ak = ai
		goto h
	}
d:
	*(*int32)(unsafe.Add(b, uint32(l8))) = 8
	aq = 0
t:
	b8 = *(*int32)(unsafe.Add(b, uint32(l8)))
	if 0 < b8 {
		goto b
	}
	if l4 < aq {
		goto S
	}
	if l7 == 0 {
		goto b
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(l8)))
	if 0 < b9 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(b, uint32(l7)+20))
	if bK <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l8))) = bK
b:
	m.G0 = c + 32
	m.StepsLeft = a
	return aq
C:
	T = 0
	bM = m.G0
	U = bM - 16
	m.G0 = U
	if l6 <= T {
		af = T
		goto j
	}
	aO = l1 & 16384
	j = T
	k = T
	V = ar
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = 1
	l = j + aP
	aQ = l5 + j<<(uint(aP)%32)
	D = int32(*(*uint16)(unsafe.Add(b, uint32(aQ))))
	if D&64512 != 55296 {
		e = D
		h = l
		goto k
	}
	if l6 == l {
		e = D
		h = l
		goto k
	}
	aR = int32(*(*uint16)(unsafe.Add(b, uint32(l5+l<<1))))
	if aR&64512 != 56320 {
		e = D
		h = l
		goto k
	}
	e = D<<10 + aR - 56613888
	h = j + 2
k:
	aS = V & 1
	m.StepsLeft = a - 1
	aT = Fn24741(m, e, 7)
	b = m.M
	a = m.StepsLeft
	if aT&4 != 0 {
		goto U
	}
	as = base.B2i32(aT != 0)
V:
	if base.B2i32(uint32(e-8487) < 4294959689)|base.B2i32(uint32(e-1024) < 6912) != 0 {
		goto l
	}
	if uint32(e) < 1024 {
		goto W
	}
	if 8192 <= uint32(e) {
		goto X
	}
	aU = 55356304
	aV = -15872
Y:
	aW = int32(*(*uint16)(unsafe.Add(b, uint32(aV+(aU+e<<1)))))
	if aW == 0 {
		goto l
	}
	v = aW
Z:
	E = v & 1023
	aZ = 0
	if base.B2i32(v&4096 == aZ)|base.B2i32(V&6 == aZ) != 0 {
		w = v
		goto u
	}
	a0 = E - 921
	if a0 != 12 {
		goto aa
	}
	a1 = 0
ab:
	if a1 != 0 {
		w = v
		goto u
	}
	if V&4 != 0 {
		goto ac
	}
	a2 = 65536
ad:
	w = a2 | v
u:
	a3 = int32(uint32(w)>>13) & 1
	W = w & 16384
	if l6 <= h {
		i = h
		n = w
		s = a3
		goto v
	}
	at = h
	au = l5 + h<<1
	av = w
	aw = a3
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bR = int32(*(*uint16)(unsafe.Add(b, uint32(au))))
	switch bR - 768 {
	case 0, 1, 2, 3, 17, 66:
		a4 = 16384
		goto af
	case 4, 6, 19, 20, 67:
		goto ag
	default:
	case 8:
		goto ah
	case 68:
		goto ai
	case 69:
		goto aj
	}
	a4 = 0
af:
	r = a4
e:
	if r == 0 {
		i = at
		n = av
		s = aw
		goto v
	}
	a5 = r | av
	a6 = 1
	a7 = int32(uint32(r)>>13)&a6 + aw
	a8 = at + a6
	if l6 != a8 {
		at = a8
		au = au + 2
		av = a5
		aw = a7
		goto ae
	}
	i = l6
	n = a5
	s = a7
v:
	if W != 0 {
		goto ak
	}
	a9 = 2
al:
	if n&53248 == 20480 {
		goto am
	}
	ba = 0
an:
	if base.B2i32(n&16384 == 0)|base.B2i32(E != 919)|(s|aS) != 0 {
		goto w
	}
	F = i
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l6 <= F {
		goto ap
	}
	bb = 1
	G = F + bb
	H = int32(*(*uint16)(unsafe.Add(b, uint32(l5+F<<(uint(bb)%32)))))
	if H&64512 != 55296 {
		X = H
		Y = G
		goto m
	}
	if l6 == G {
		X = H
		Y = G
		goto m
	}
	bc = int32(*(*uint16)(unsafe.Add(b, uint32(l5+G<<1))))
	if bc&64512 != 56320 {
		X = H
		Y = G
		goto m
	}
	X = H<<10 + bc - 56613888
	Y = F + 2
m:
	m.StepsLeft = a - 1
	bd = Fn24741(m, X, 7)
	b = m.M
	a = m.StepsLeft
	if bd&4 != 0 {
		F = Y
		goto ao
	}
	if bd != 0 {
		goto w
	}
ap:
	if W != 0 {
		goto aq
	}
	be = 919
ar:
	I = n
	aa = base.B2i32(W != 0)
	ab = base.B2i32(W == 0)
	J = be
n:
	ay = as | ba
	if aO|l7 == 0 {
		goto f
	}
	bS = int32(*(*uint16)(unsafe.Add(b, uint32(aQ))))
	bi = base.B2i32(J != bS) | base.B2i32(s != 0)
	if I&98304 != 0 {
		goto as
	}
	az = bi
	K = l
at:
	if aa == 0 {
		goto au
	}
	bl = az
	bm = K
av:
	aA = i - j
	bn = bm - j + s
	if bl|base.B2i32(aA != bn) != 0 {
		goto aw
	}
	if l7 != 0 {
		goto ax
	}
ay:
	if aO == 0 {
		goto f
	}
	L = i
	N = k
	ae = ay
o:
	if L < l6 {
		j = L
		k = N
		V = ae
		goto T
	}
	af = N
j:
	m.G0 = U + 16
	aq = af
	goto t
U:
	as = aS
	goto V
l:
	aX = 0
	m.StepsLeft = a - 1
	bN = Fn18284(m, e, aX, aX, U+12, 4)
	b = m.M
	a = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(b, uint32(U)+12))
	m.StepsLeft = a - 1
	aY = Fn18292(m, l3, k, l4, bN, bP, h-j, l1, l7)
	b = m.M
	a = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if aY < 0 {
		goto az
	}
	L = h
	N = aY
	ae = as
	goto o
X:
	if e == 8486 {
		v = 5033
		goto Z
	}
	goto l
W:
	aU = 55356016
	aV = -1760
	goto Y
a:
	m.StepsLeft = a
	return 0
az:
	*(*int32)(unsafe.Add(b, uint32(l8))) = 8
	af = 0
	goto j
aa:
	a1 = a0
	goto ab
ac:
	a2 = 32768
	goto ad
ag:
	r = 131072
	goto e
aj:
	r = 8192
	goto e
ai:
	r = 81920
	goto e
ah:
	r = 65536
	goto e
ak:
	a9 = 4
	goto al
am:
	ba = a9
	goto an
w:
	Z = 0
	ax = 1
	if n&32768 == Z {
		I = n
		aa = ax
		ab = Z
		J = E
		goto n
	}
	bf = E - 921
	if bf != 0 {
		goto aA
	}
	bg = 938
	bh = 0
aB:
	I = bh
	aa = ax
	ab = Z
	J = bg
	goto n
aq:
	be = 905
	goto ar
aC:
	bg = 939
	bh = 0
	goto aB
aA:
	if bf == 12 {
		goto aC
	}
	I = n
	aa = ax
	ab = Z
	J = E
	goto n
f:
	if k < l4 {
		goto aD
	}
	if k == 2147483647 {
		goto g
	}
aE:
	ac = k + 1
	if I&98304 != 0 {
		goto aF
	}
	x = ac
aG:
	if ab != 0 {
		goto aH
	}
	y = x
aI:
	aB = 0
	if base.B2i32(y < aB)|base.B2i32(s <= aB) == aB {
		goto aJ
	}
	if 0 <= y {
		L = i
		N = y
		ae = ay
		goto o
	}
g:
	*(*int32)(unsafe.Add(b, uint32(l8))) = 8
	af = 0
	goto j
as:
	if l < i {
		goto aK
	}
	bj = 1
aL:
	az = bi | bj
	K = j + 2
	goto at
aK:
	bT = int32(*(*uint16)(unsafe.Add(b, uint32(l5+l<<1))))
	bj = base.B2i32(bT != 776)
	goto aL
au:
	if K < i {
		goto aM
	}
	bk = 1
aN:
	bl = az | bk
	bm = K + 1
	goto av
aM:
	bU = int32(*(*uint16)(unsafe.Add(b, uint32(l5+K<<1))))
	bk = base.B2i32(bU != 769)
	goto aN
aw:
	if l7 == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn17263(m, l7, aA, bn)
	b = m.M
	a = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto f
ax:
	m.StepsLeft = a - 1
	Fn17262(m, l7, aA)
	b = m.M
	a = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto ay
aD:
	*(*uint16)(unsafe.Add(b, uint32(l3+k<<1))) = uint16(J)
	goto aE
aF:
	if ac < l4 {
		goto aO
	}
	if ac == 2147483647 {
		goto g
	}
aP:
	x = k + 2
	goto aG
aO:
	bX = 776
	*(*uint16)(unsafe.Add(b, uint32(l3+ac<<1))) = uint16(bX)
	goto aP
aH:
	if x < l4 {
		goto aQ
	}
	if x == 2147483647 {
		goto g
	}
aR:
	y = x + 1
	goto aI
aQ:
	bY = 769
	*(*uint16)(unsafe.Add(b, uint32(l3+x<<1))) = uint16(bY)
	goto aR
aJ:
	bo = 1
	bp = s + bo
	ad = y
	aC = l3 + y<<(uint(bo)%32)
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad < l4 {
		goto aT
	}
	if ad == 2147483647 {
		goto g
	}
aU:
	aD = 1
	bq = ad + aD
	br = bp - aD
	if uint32(aD) < uint32(br) {
		bp = br
		ad = bq
		aC = aC + 2
		goto aS
	}
	L = i
	N = bq
	ae = ay
	goto o
aT:
	bZ = 921
	*(*uint16)(unsafe.Add(b, uint32(aC))) = uint16(bZ)
	goto aU
D:
	bs = 55324672
	goto E
aV:
	C = q - A
	if C <= 0 {
		goto aW
	}
	if l7 != 0 {
		goto aX
	}
aY:
	if aE != 0 {
		goto aZ
	}
	if uint32(d^2147483647) < uint32(C) {
		goto a0
	}
	aM = C + d
	if l4 < aM {
		S = aM
		goto p
	}
	bI = 1
	if C <= 0 {
		goto x
	}
	bJ = C << 1
	if bJ == 0 {
		goto x
	}
	base.MemoryCopy(m, l3+d<<(uint(bI)%32), l5+A<<(uint(bI)%32), bJ)
x:
	S = aM
p:
	if 0 <= S {
		aq = S
		goto t
	}
a0:
	goto d
y:
	if l6 <= q {
		goto aV
	}
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = q
	ap = q + 1
	if base.B2i32(Q&64512 != 55296)|base.B2i32(l6 <= ap) != 0 {
		u = ap
		aK = Q
		goto z
	}
	bD = int32(*(*uint16)(unsafe.Add(b, uint32(l5+ap<<1))))
	if bD&64512 != 56320 {
		u = ap
		aK = Q
		goto z
	}
	u = q + 2
	aK = Q<<10 + bD - 56613888
z:
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = u
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = 0
	m.StepsLeft = a - 1
	bE = Fn18284(m, aK, 11248, c, c+28, l0)
	b = m.M
	a = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if bE < 0 {
		O = u
		ag = d
		ah = A
		goto r
	}
	B = q - A
	if B <= 0 {
		goto a1
	}
	if l7 != 0 {
		goto a2
	}
a3:
	if aE != 0 {
		goto a4
	}
	if uint32(d^2147483647) < uint32(B) {
		goto A
	}
	aL = d + B
	if l4 < aL {
		R = aL
		goto q
	}
	bF = 1
	if B <= 0 {
		goto B
	}
	bG = B << 1
	if bG == 0 {
		goto B
	}
	base.MemoryCopy(m, l3+d<<(uint(bF)%32), l5+A<<(uint(bF)%32), bG)
B:
	R = aL
q:
	if R < 0 {
		goto A
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(c)+28))
	m.StepsLeft = a - 1
	bH = Fn18292(m, l3, R, l4, bE, b5, u-q, l1, l7)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if 0 <= bH {
		O = u
		ag = bH
		ah = u
		goto r
	}
A:
	goto d
F:
	Q = 0
	d = ag
	A = ah
	q = O
	goto y
c:
	Q = am
	d = an
	A = ao
	q = al
	goto y
a5:
	al = P
	am = aJ & 65535
	an = aj
	ao = ak
	goto c
h:
	if P < l6 {
		t = P
		f = aj
		o = ak
		goto G
	}
	goto a5
H:
	aF = int32(*(*uint8)(unsafe.Add(b, uint32(g+bs))))
	if aF == 128 {
		al = t
		am = g
		an = f
		ao = o
		goto c
	}
	bt = t + 1
	if aF == 0 {
		P = bt
		aJ = g
		aj = f
		ak = o
		goto h
	}
	ai = bt
	by = base.I32_extend8_s(aF)
	goto I
J:
	p = f
	goto i
K:
	m.StepsLeft = a - 1
	Fn17262(m, l7, z)
	b = m.M
	a = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto L
M:
	p = f
	goto i
N:
	*(*uint16)(unsafe.Add(b, uint32(l3+p<<1))) = uint16(bB)
	goto P
Q:
	bC = 1
	m.StepsLeft = a - 1
	Fn17263(m, l7, bC, bC)
	b = m.M
	a = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto R
a1:
	R = d
	goto q
a2:
	m.StepsLeft = a - 1
	Fn17262(m, l7, B)
	b = m.M
	a = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto a3
a4:
	R = d
	goto q
aW:
	S = d
	goto p
aX:
	m.StepsLeft = a - 1
	Fn17262(m, l7, C)
	b = m.M
	a = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto aY
aZ:
	S = d
	goto p
S:
	*(*int32)(unsafe.Add(b, uint32(l8))) = 15
	goto b
}
func Fn19406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b2, gI, c, a6, gJ, V, k, l, Z, ag, cZ, gK, gL, gM, gN, gO int32
	var c0, gP, c1, gQ, ao, gR, gS, gT, gU, gV, aX, gW, c2, b3, c3, b4 int32
	var c4, gX, c5, c6, c7, c8, gY, gZ, g0, b5, g1, b6, c9, da, g2, b7 int32
	var db, dc, dd, de, g3, g4, g5, g6, b8, K, d, g7, ap, f, n, o int32
	var df, dg, b9, a7, g8, g, t, aq, a8, ar, a9, as, ba, at, bb, au int32
	var bc, av, bd, aw, be, ax, bf, ay, bg, az, bh, aA, bi, aB, ca, v int32
	var w, aY, g9, e, cb, ha, dh, hb, hc, hd, he, hf, ah, x, y, cc int32
	var hg, bj, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int32
	var hv, hw, hx, hy, hz, hA, i, u, aC, di, bk, aD, bl, aE, bm, aF int32
	var bn, aG, bo, aH, bp, aI, bq, aJ, br, aK, bs, aL, bt, aM, bu, aN int32
	var dj, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, bv, I, dk, hT, hU, hV, dl, aa, dm, dn, do, hW, cd int32
	var dp, dq, dr, ds, hX, dt, hY, du, hZ, h0, h1, dv, dw, dx, dy, h2 int32
	var ce, dz, dA, dB, dC, h3, dD, h4, cf, aZ, dE, h5, h6, h7, h8, h9 int32
	var ia, dF, cg, ib, D, a0, ic, h, id, p, dG, ie, ig, ih, ii, ij int32
	var ik, dH, dI, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, iC, iD, iE, iF, r, iG, iH, iI, iJ, iK, iL, q int32
	var iM, iN, iO, aO, iP, z, iQ, dJ, dK, ab, bw, ch, dL, dM, iR, ci int32
	var cj, iS, dN, iT, iU, dO, dP, iV, dQ, dR, ck, iW, iX, iY, iZ, dS int32
	var ai, aP, i0, A, i1, dT, dU, ac, bx, cl, dV, dW, i2, cm, cn, i3 int32
	var dX, i4, i5, dY, dZ, i6, d0, d1, co, i7, i8, i9, ja, d2, aj, aQ int32
	var jb, B, jc, d3, d4, ad, by, cp, d5, d6, jd, cq, cr, je, d7, jf int32
	var jg, d8, d9, jh, ea, eb, cs, ji, jj, jk, jl, ec, ak, al, jm, C int32
	var jn, ed, ee, ae, bz, ct, ef, eg, jo, cu, cv, jp, eh, jq, jr, ei int32
	var ej, js, ek, el, cw, jt, ju, jv, jw, em, am, en, jx, jy, jz, jA int32
	var jB, jC, jD, jE, jF, eo, ep, aR, aS, aT, W, L, J, an, X, cx int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, eq, er, es, et, eu, ev, jO, jP int32
	var jQ, E, jR, jS, jT, ew, jU, ex, cy, ey, jV, cz, jW, bA, jX, jY int32
	var jZ, ez, eA, cA, j0, eB, eC, j1, j2, j3, j4, bB, cB, eD, j5, j6 int32
	var j7, eE, F, j8, j9, ka, eF, kb, eG, cC, eH, kc, cD, kd, bC, ke int32
	var kf, kg, eI, eJ, cE, kh, eK, eL, ki, kj, kk, kl, bD, cF, cG, km int32
	var eM, eN, eO, kn, ko, eP, eQ, kp, kq, aU, aV, eR, eS, cH, kr, cI int32
	var eT, eU, ks, kt, eV, ku, eW, bE, kv, kw, bF, eX, kx, eY, bG, bH int32
	var bI, a1, a2, a3, H, eZ, a4, bJ, ky, j, Y, bK, e0, kz, N, kA int32
	var cJ, kB, bL, e1, e2, kC, kD, e3, kE, kF, e4, e5, e6, kG, O, kH int32
	var cK, kI, bM, e7, e8, kJ, kK, e9, kL, kM, fa, fb, fc, kN, P, kO int32
	var cL, kP, bN, fd, fe, kQ, kR, ff, kS, kT, fg, fh, fi, kU, Q, kV int32
	var cM, kW, bO, fj, fk, kX, kY, fl, kZ, k0, fm, fn, fo, fp, k1, R int32
	var k2, cN, k3, bP, fq, fr, k4, k5, fs, k6, k7, ft, fu, fv, k8, S int32
	var k9, cO, la, bQ, fw, fx, lb, lc, fy, ld, le, fz, fA, fB, lf, T int32
	var lg, cP, lh, bR, fC, fD, li, lj, fE, lk, ll, fF, fG, fH, lm, U int32
	var ln, cQ, lo, bS, fI, fJ, lp, lq, fK, lr, ls, fL, fM, fN, cR, bT int32
	var fO, lt, fP, cS, lu, fQ, fR, cT, fS, fT, fU, fV, aW, fW, lv, lw int32
	var lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, cU, fX, fY, cV, lH, lI int32
	var lJ, fZ, lK, lL, f0, f1, f2, lM, lN, lO, lP, G, lQ, lR, lS, lT int32
	var lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc, md int32
	var me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, f3, f4, f5, f6, mp int32
	var mq, mr, ms, cW, mt, f7, mu, mv, mw, mx, my, mz, mA, mB, f8, f9 int32
	var ga, gb, mC, mD, mE, mF, cX, mG, gc, mH, mI, mJ, mK, mL, mM, mN int32
	var mO, gd, bU, mP, ge, mQ, mR, mS, mT, mU, mV, mW, mX, mY, bV, mZ int32
	var gf, m0, m1, m2, m3, m4, m5, m6, m7, m8, s, m9, gg, na, gh, gi int32
	var nb, nc, nd, ne, nf, bW, ng, nh, ni, nj, nk, nl, nm, nn, no, gj int32
	var np, gk, nq, nr, ns, nt, nu, bX, nv, nw, nx, ny, nz, nA, nB, nC int32
	var a5, nD, nE, nF, nG, nH, nI, gl, nJ, nK, nL, nM, nN, nO, gm, nP int32
	var nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, gn, n0, n1, n2, n3, n4 int32
	var n5, n6, n7, n8, n9, af, oa, ob, oc, od, oe, of, gp, gq, gr, og int32
	var oh, gs, oi, oj, ok, ol, om, gt, on, oo, gu, op, oq, or, os, ot int32
	var gv, ou, ov, gw, ow, ox, gx, oy, oz, oA, gy, oB, oC, gz, oD, oE int32
	var oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, o1, cY, o2, o3, o4, o5, o6, o7, o8, o9 int32
	var pa, bY, gA, bZ, pb, gB, pc, gC, pd, pe, gD, b0, pf, b1, pg, ph int32
	var pi, pj, pk, pl, pm, pn, po, pp, pq, gE, pr, ps, pt, pu, pv, pw int32
	var px, py, pz, gF, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL int32
	var gG, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0 int64
	var p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, gH, qf int64
	var qg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gS, hb, he, hj, hn, hr, hu, hx, is, iu, iz, iB, jx, jz, jB, jD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kE, kL, kS, kZ, k6, ld, lk, lr, lK, lX, lZ, l5, l7, l9, mb, md
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mf, mh, mj, ml, mn, mu, mA, mH, mN, mQ, mX, m0, m7, ne, ng, nm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nt, nv, nB, nN, nP, nV, n6, oa, oc, oe, ol, os, ou, ow, oy, oB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oD, oI, oK, oM, oO, oQ, pp, pr, pt, pw, py, pA, pC, pE, pG, pI
	_ = pK
	b2 = 0
	gI = m.G0
	c = gI - 4144
	m.G0 = c
	m.StepsLeft = b - 1
	a6 = Fn17530(m, c+3940, l1+1928)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3936)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(c)+3934)) = uint8(V)
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+3872)) = uint16(k)
	l = 23198628
	*(*int32)(unsafe.Add(a, uint32(c)+3868)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3808)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3804)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3744)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3740)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3680)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3676)) = l
	Z = 55420316
	*(*int32)(unsafe.Add(a, uint32(c)+3672)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+3670)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+3608)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3604)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3544)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3540)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3480)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3476)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3416)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3412)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+3408)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+3406)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+3344)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3340)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3280)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3276)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3216)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3212)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3152)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3148)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+3144)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+3142)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+3080)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3076)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+3016)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+3012)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2952)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2948)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2888)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2884)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+2880)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+2878)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+2816)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2812)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2752)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2748)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2688)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2684)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2624)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2620)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+2616)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+2614)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+2552)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2548)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2488)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2484)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2424)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2420)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2360)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2356)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+2352)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+2350)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+2288)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2284)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2224)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2220)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2160)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2156)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+2096)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2092)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+2088)) = Z
	*(*uint8)(unsafe.Add(a, uint32(c)+2086)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+2024)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+2020)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1960)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1956)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1896)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1892)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1832)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1828)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1824)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+1820)) = 55420460
	*(*uint8)(unsafe.Add(a, uint32(c)+1818)) = uint8(V)
	*(*uint16)(unsafe.Add(a, uint32(c)+1756)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1752)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1692)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1688)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1628)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1624)) = l
	*(*uint16)(unsafe.Add(a, uint32(c)+1564)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c)+1560)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+1556)) = Z
	ag = c + 1820
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cZ == 0 {
		goto C
	}
	gM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1818)) = uint8(gM)
	m.StepsLeft = b - 1
	Fn19265(m, ag, cZ, l0, l3)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
D:
	gO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gO <= 0 {
		goto E
	}
	gF = b2
F:
	m.StepsLeft = b - 1
	pA = Fn19420(m, ag)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1556)) = 55420316
	m.StepsLeft = b - 1
	pC = Fn17194(m, c+1752)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pE = Fn17194(m, c+1688)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pG = Fn17194(m, c+1624)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pI = Fn17194(m, c+1560)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pK = Fn17525(m, a6)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL == 0 {
		m.G0 = c + 4144
		m.StepsLeft = b
		return gF
	}
a:
	m.StepsLeft = b
	return 0
C:
	m.StepsLeft = b - 1
	Fn19264(m, c+1556, l0, l3)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3936)) = uint8(gL)
	goto D
E:
	c0 = c + 1536
	m.StepsLeft = b - 1
	Fn18629(m, c0, l0, a6, l3)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c1 = Fn18599(m, c+1308, c0)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn18625(m, c+1328, c1, a6, l1, l3)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gS = Fn18591(m, c1)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	aX = c + 1296
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if gW != 1 {
		goto G
	}
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+56)))
	c3 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+728)))
	if 0 < c3 {
		goto H
	}
	b4 = b3
I:
	if 0 < b3 {
		goto J
	}
	c4 = b4
K:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c5 = gX
	c6 = c4
	c7 = b4
	c8 = 5
L:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = c8
	*(*uint16)(unsafe.Add(a, uint32(aX)+4)) = uint16(c5)
	*(*uint16)(unsafe.Add(a, uint32(aX)+2)) = uint16(c7)
	*(*uint16)(unsafe.Add(a, uint32(aX))) = uint16(c6)
	gY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gY <= 0 {
		goto M
	}
	gE = b2
N:
	m.StepsLeft = b - 1
	pr = Fn17194(m, ao+144)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pt = Fn17194(m, ao+80)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17562(m, ao+24)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pw = Fn18591(m, ao+4)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	py = Fn18591(m, c+1536)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	gF = gE
	goto F
G:
	c2 = 65535
	c5 = 65534
	c6 = c2
	c7 = c2
	c8 = 0
	goto L
H:
	b4 = c3
	goto I
J:
	c4 = b3
	goto K
M:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	b5 = 1
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+732)))
	b6 = gU | base.B2i32(gV == b5)
	if b6&b5 != 0 {
		goto O
	}
	c9 = 128
P:
	da = gZ | g0<<4&16 ^ b5 | g1<<10 | c9
	g2 = int32(*(*int16)(unsafe.Add(a, uint32(aX))))
	if g2 <= 0 {
		goto Q
	}
	b7 = da
R:
	if l2 == 0 {
		goto S
	}
T:
	b8 = b7 | 2
U:
	if l2 != 0 {
		goto V
	}
	K = b8 | 8192
W:
	m.StepsLeft = b - 1
	d = Fn17080(m, 4236)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if d != 0 {
		goto X
	}
Y:
	e = c + 88
	m.StepsLeft = b - 1
	cb = Fn19342(m, e, K)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dh = cb + 4
	m.StepsLeft = b - 1
	hb = Fn17202(m, d+72, dh)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = 55421848
	hd = *(*int32)(unsafe.Add(a, uint32(cb)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = hd
	m.StepsLeft = b - 1
	he = Fn17194(m, dh)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1292)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+1288)) = a6
	ah = d + 68
	*(*int32)(unsafe.Add(a, uint32(c)+1284)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+1280)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+1276)) = ao
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 1276
	*(*uint16)(unsafe.Add(a, uint32(e)+88)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+164)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+236)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+1024)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+960)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+896)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+832)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+768)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+704)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+640)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+576)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+512)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+448)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+380)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(e)+316)) = uint16(x)
	y = 23198628
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55422028
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = 55422248
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 55422160
	*(*int32)(unsafe.Add(a, uint32(e)+1020)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+956)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+892)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+828)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+764)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+700)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+636)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+572)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+508)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+444)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = 55422796
	*(*int32)(unsafe.Add(a, uint32(e)+228)) = 55422204
	cc = c + 1172
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(cc)+8)) = uint8(hg)
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(cc))) = c + 1181
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+1136)) = bj
	hh = *(*int32)(unsafe.Add(a, uint32(e)+1084))
	*(*uint8)(unsafe.Add(a, uint32(hh))) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(e)+1152)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(e)+1148)) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+1144)) = c + 1244
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = bj
	hi = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+3012)) = hi
	m.StepsLeft = b - 1
	hj = Fn17202(m, d+3020, c+96)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+3084)) = hl
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3088)) = uint8(hm)
	m.StepsLeft = b - 1
	hn = Fn17202(m, d+3096, c+172)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(e)+148))
	*(*int32)(unsafe.Add(a, uint32(d)+3160)) = hp
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+152)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3164)) = uint8(hq)
	m.StepsLeft = b - 1
	hr = Fn17202(m, d+3172, c+248)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(e)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+3236)) = ht
	m.StepsLeft = b - 1
	hu = Fn17202(m, d+3244, c+320)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(e)+296))
	*(*int32)(unsafe.Add(a, uint32(d)+3308)) = hw
	m.StepsLeft = b - 1
	hx = Fn19402(m, d+3312, c+388)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18897(m, d+4152, c+1228)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19403(m, e)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	i = d + 2096
	u = 55423312
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	aC = c + 376
	di = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = di
	*(*uint8)(unsafe.Add(a, uint32(aC)+12)) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aC))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = c + 392
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+330)) = uint16(bk)
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(e)+324)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = c + 418
	*(*int32)(unsafe.Add(a, uint32(aC))) = 55424116
	aD = c + 428
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = bk
	*(*uint8)(unsafe.Add(a, uint32(aD)+12)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aD))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = c + 444
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+382)) = uint16(bl)
	*(*uint8)(unsafe.Add(a, uint32(e)+380)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = c + 470
	*(*int32)(unsafe.Add(a, uint32(aD))) = 55424116
	aE = c + 480
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = bl
	*(*uint8)(unsafe.Add(a, uint32(aE)+12)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aE))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = c + 496
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+434)) = uint16(bm)
	*(*uint8)(unsafe.Add(a, uint32(e)+432)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(e)+428)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+424)) = c + 522
	*(*int32)(unsafe.Add(a, uint32(aE))) = 55424116
	aF = c + 532
	*(*int32)(unsafe.Add(a, uint32(aF)+28)) = bm
	*(*uint8)(unsafe.Add(a, uint32(aF)+12)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aF))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = c + 548
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+486)) = uint16(bn)
	*(*uint8)(unsafe.Add(a, uint32(e)+484)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(e)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+476)) = c + 574
	*(*int32)(unsafe.Add(a, uint32(aF))) = 55424116
	aG = c + 584
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = bn
	*(*uint8)(unsafe.Add(a, uint32(aG)+12)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aG))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = c + 600
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+538)) = uint16(bo)
	*(*uint8)(unsafe.Add(a, uint32(e)+536)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+528)) = c + 626
	*(*int32)(unsafe.Add(a, uint32(aG))) = 55424116
	aH = c + 636
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = bo
	*(*uint8)(unsafe.Add(a, uint32(aH)+12)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aH))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = c + 652
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+590)) = uint16(bp)
	*(*uint8)(unsafe.Add(a, uint32(e)+588)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(e)+584)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+580)) = c + 678
	*(*int32)(unsafe.Add(a, uint32(aH))) = 55424116
	aI = c + 688
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = bp
	*(*uint8)(unsafe.Add(a, uint32(aI)+12)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aI))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = c + 704
	bq = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+642)) = uint16(bq)
	*(*uint8)(unsafe.Add(a, uint32(e)+640)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(e)+636)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+632)) = c + 730
	*(*int32)(unsafe.Add(a, uint32(aI))) = 55424116
	aJ = c + 740
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = bq
	*(*uint8)(unsafe.Add(a, uint32(aJ)+12)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = c + 756
	br = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+694)) = uint16(br)
	*(*uint8)(unsafe.Add(a, uint32(e)+692)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(e)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+684)) = c + 782
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 55424116
	aK = c + 792
	*(*int32)(unsafe.Add(a, uint32(aK)+28)) = br
	*(*uint8)(unsafe.Add(a, uint32(aK)+12)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aK))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = c + 808
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+746)) = uint16(bs)
	*(*uint8)(unsafe.Add(a, uint32(e)+744)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(e)+740)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+736)) = c + 834
	*(*int32)(unsafe.Add(a, uint32(aK))) = 55424116
	aL = c + 844
	*(*int32)(unsafe.Add(a, uint32(aL)+28)) = bs
	*(*uint8)(unsafe.Add(a, uint32(aL)+12)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aL))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = c + 860
	bt = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+798)) = uint16(bt)
	*(*uint8)(unsafe.Add(a, uint32(e)+796)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+788)) = c + 886
	*(*int32)(unsafe.Add(a, uint32(aL))) = 55424116
	aM = c + 896
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = bt
	*(*uint8)(unsafe.Add(a, uint32(aM)+12)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aM))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = c + 912
	bu = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+850)) = uint16(bu)
	*(*uint8)(unsafe.Add(a, uint32(e)+848)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(e)+844)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+840)) = c + 938
	*(*int32)(unsafe.Add(a, uint32(aM))) = 55424116
	aN = c + 948
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = bu
	*(*uint8)(unsafe.Add(a, uint32(aN)+12)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aN))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = c + 964
	*(*int32)(unsafe.Add(a, uint32(e)+912)) = d + 3012
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+902)) = uint16(dj)
	*(*uint8)(unsafe.Add(a, uint32(e)+900)) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(e)+896)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+892)) = c + 990
	*(*int32)(unsafe.Add(a, uint32(aN))) = 55424116
	hB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = hB
	pM = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = pM
	hC = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = hC
	pN = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = pN
	hD = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = hD
	pO = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = pO
	hE = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hE
	pP = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = pP
	hF = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = hF
	pQ = *(*int64)(unsafe.Add(a, uint32(e)+68))
	*(*int64)(unsafe.Add(a, uint32(i)+68)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(e)+84))
	*(*int64)(unsafe.Add(a, uint32(i)+84)) = pR
	hG = *(*int32)(unsafe.Add(a, uint32(e)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = hG
	pS = *(*int64)(unsafe.Add(a, uint32(e)+100))
	*(*int64)(unsafe.Add(a, uint32(i)+100)) = pS
	hH = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(e)+124))
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = hI
	pT = *(*int64)(unsafe.Add(a, uint32(e)+116))
	*(*int64)(unsafe.Add(a, uint32(i)+116)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(e)+132))
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = pU
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+140))
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = hJ
	pV = *(*int64)(unsafe.Add(a, uint32(e)+148))
	*(*int64)(unsafe.Add(a, uint32(i)+148)) = pV
	hK = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(e)+172))
	*(*int32)(unsafe.Add(a, uint32(i)+172)) = hL
	pW = *(*int64)(unsafe.Add(a, uint32(e)+164))
	*(*int64)(unsafe.Add(a, uint32(i)+164)) = pW
	hM = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = hM
	pX = *(*int64)(unsafe.Add(a, uint32(e)+180))
	*(*int64)(unsafe.Add(a, uint32(i)+180)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(e)+196))
	*(*int64)(unsafe.Add(a, uint32(i)+196)) = pY
	hN = *(*int32)(unsafe.Add(a, uint32(e)+204))
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = hN
	pZ = *(*int64)(unsafe.Add(a, uint32(e)+212))
	*(*int64)(unsafe.Add(a, uint32(i)+212)) = pZ
	hO = *(*int32)(unsafe.Add(a, uint32(e)+220))
	*(*int32)(unsafe.Add(a, uint32(i)+220)) = hO
	p0 = *(*int64)(unsafe.Add(a, uint32(e)+228))
	*(*int64)(unsafe.Add(a, uint32(i)+228)) = p0
	hP = *(*int32)(unsafe.Add(a, uint32(e)+236))
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+252))
	*(*int32)(unsafe.Add(a, uint32(i)+252)) = hQ
	p1 = *(*int64)(unsafe.Add(a, uint32(e)+244))
	*(*int64)(unsafe.Add(a, uint32(i)+244)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(e)+260))
	*(*int64)(unsafe.Add(a, uint32(i)+260)) = p2
	hR = *(*int32)(unsafe.Add(a, uint32(e)+268))
	*(*int32)(unsafe.Add(a, uint32(i)+268)) = hR
	p3 = *(*int64)(unsafe.Add(a, uint32(e)+276))
	*(*int64)(unsafe.Add(a, uint32(i)+276)) = p3
	hS = *(*int32)(unsafe.Add(a, uint32(e)+284))
	*(*int32)(unsafe.Add(a, uint32(i)+284)) = hS
	bv = b2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = i + bv
	dk = I + 300
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if hT != 0 {
		goto aa
	}
ab:
	dl = 296
	aa = e + bv
	dm = aa + dl
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(I+dl))) = dn
	do = aa + 300
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(hW)
	cd = aa + 304
	dp = aa + 292
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	if cd == dq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I+292))) = dq
	*(*int32)(unsafe.Add(a, uint32(dm))) = 3
	hX = 0
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(hX)
	*(*int32)(unsafe.Add(a, uint32(dp))) = cd
o:
	dt = 316
	hY = *(*int32)(unsafe.Add(a, uint32(aa+dt)))
	*(*int32)(unsafe.Add(a, uint32(I+dt))) = hY
	du = I + 328
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if hZ != 0 {
		goto ad
	}
ae:
	dv = 324
	dw = aa + dv
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(I+dv))) = dx
	dy = aa + 328
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(h2)
	ce = aa + 330
	dz = aa + 320
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	if ce == dA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(I+320))) = dA
	*(*int32)(unsafe.Add(a, uint32(dw))) = 4
	h3 = 0
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(h3)
	*(*int32)(unsafe.Add(a, uint32(dz))) = ce
p:
	dD = bv + 52
	if dD != 624 {
		bv = dD
		goto Z
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+912))
	*(*int32)(unsafe.Add(a, uint32(i)+912)) = h4
	cf = 624
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = c + 88 + cf
	dE = aZ + 236
	*(*int32)(unsafe.Add(a, uint32(dE))) = 55424116
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+276))))
	if h5 != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(dE))) = 55422968
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+248))))
	if h8 != 0 {
		goto aj
	}
ak:
	dF = cf - 52
	if dF != 0 {
		cf = dF
		goto ag
	}
	cg = c + 1556
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	if ib != 0 {
		goto al
	}
	D = ag
am:
	a0 = 0
	ic = m.G0
	h = ic - 128
	m.G0 = h
	id = m.G0
	p = id - 320
	m.G0 = p
	dG = 256
	ie = *(*int32)(unsafe.Add(a, uint32(D)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+16))
	m.StepsLeft = b - 1
	m.T0[ig].(func(*base.Module, int32, int32, int32))(m, p+dG, D, dG)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(D)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+16))
	m.StepsLeft = b - 1
	m.T0[ij].(func(*base.Module, int32, int32, int32))(m, p+192, D, 0)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	dH = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+132)) = uint16(dH)
	dI = 23198628
	*(*int32)(unsafe.Add(a, uint32(p)+128)) = dI
	*(*uint16)(unsafe.Add(a, uint32(p)+68)) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = dI
	il = *(*int32)(unsafe.Add(a, uint32(D)))
	im = *(*int32)(unsafe.Add(a, uint32(il)+28))
	m.StepsLeft = b - 1
	in = m.T0[im].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	if in != 0 {
		goto an
	}
ao:
	if K&256 != 0 {
		goto b
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	m.StepsLeft = b - 1
	iE = Fn18686(m, p+256, iD, l3)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if iE == 0 {
		goto b
	}
	r = p + 192
	iG = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	m.StepsLeft = b - 1
	iH = Fn18686(m, r, iG, l3)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if iH == 0 {
		goto b
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	m.StepsLeft = b - 1
	iK = Fn18686(m, p+128, iJ, l3)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if iK == 0 {
		goto b
	}
	q = p - -64
	iM = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	m.StepsLeft = b - 1
	iN = Fn18686(m, q, iM, l3)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	if iN == 0 {
		goto b
	}
	aO = 0
	iP = m.G0
	z = iP - 48
	m.G0 = z
	iQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if dJ < aO {
		goto ap
	}
	dK = dJ >> 5
aq:
	if dK == 0 {
		ai = aO
		goto c
	}
	ab = 0
	bw = aO
	ch = aO
	dL = aO
	dM = aO
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab < 0 {
		ai = bw
		goto c
	}
	if ab != 0 {
		goto as
	}
	iV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dQ = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if dQ < 0 {
		goto at
	}
	dR = dQ >> 5
au:
	if dR <= 0 {
		ai = bw
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = dL
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = dM
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ch
	p4 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = p5
	m.StepsLeft = b - 1
	Fn18682(m, z+32, z, r, l3)
	a = m.M
	b = m.StepsLeft
	ck = 0
	iW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ck < iW {
		ai = ck
		goto c
	}
	iX = *(*int32)(unsafe.Add(a, uint32(z)+40))
	iY = *(*int32)(unsafe.Add(a, uint32(z)+36))
	iZ = *(*int32)(unsafe.Add(a, uint32(z)+32))
	dS = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if dS != -2 {
		ab = iZ
		bw = ck
		ch = iX
		dL = iY
		dM = dS
		goto ar
	}
	ai = 1
c:
	m.G0 = z + 48
	if ai != 0 {
		goto b
	}
	aP = 0
	i0 = m.G0
	A = i0 - 48
	m.G0 = A
	i1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if dT < aP {
		goto av
	}
	dU = dT >> 5
aw:
	if dU == 0 {
		aj = aP
		goto d
	}
	ac = 0
	bx = aP
	cl = aP
	dV = aP
	dW = aP
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac < 0 {
		aj = bx
		goto d
	}
	if ac != 0 {
		goto ay
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d0 = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if d0 < 0 {
		goto az
	}
	d1 = d0 >> 5
aA:
	if d1 <= 0 {
		aj = bx
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = dV
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = dW
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = cl
	p6 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A))) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = p7
	m.StepsLeft = b - 1
	Fn18682(m, A+32, A, r, l3)
	a = m.M
	b = m.StepsLeft
	co = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if co < i7 {
		aj = co
		goto d
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(A)+40))
	i9 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	ja = *(*int32)(unsafe.Add(a, uint32(A)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if d2 != -1 {
		ac = ja
		bx = co
		cl = i8
		dV = i9
		dW = d2
		goto ax
	}
	aj = 1
d:
	m.G0 = A + 48
	if aj != 0 {
		goto b
	}
	aQ = 0
	jb = m.G0
	B = jb - 48
	m.G0 = B
	jc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if d3 < aQ {
		goto aB
	}
	d4 = d3 >> 5
aC:
	if d4 == 0 {
		ak = aQ
		goto e
	}
	ad = 0
	by = aQ
	cp = aQ
	d5 = aQ
	d6 = aQ
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad < 0 {
		ak = by
		goto e
	}
	if ad != 0 {
		goto aE
	}
	jh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ea = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if ea < 0 {
		goto aF
	}
	eb = ea >> 5
aG:
	if eb <= 0 {
		ak = by
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = d5
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = d6
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cp
	p8 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(B))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = p9
	m.StepsLeft = b - 1
	Fn18682(m, B+32, B, q, l3)
	a = m.M
	b = m.StepsLeft
	cs = 0
	ji = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cs < ji {
		ak = cs
		goto e
	}
	jj = *(*int32)(unsafe.Add(a, uint32(B)+40))
	jk = *(*int32)(unsafe.Add(a, uint32(B)+36))
	jl = *(*int32)(unsafe.Add(a, uint32(B)+32))
	ec = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if ec != -2 {
		ad = jl
		by = cs
		cp = jj
		d5 = jk
		d6 = ec
		goto aD
	}
	ak = 1
e:
	m.G0 = B + 48
	if ak != 0 {
		goto b
	}
	al = 0
	jm = m.G0
	C = jm - 48
	m.G0 = C
	jn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ed = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if ed < al {
		goto aH
	}
	ee = ed >> 5
aI:
	if ee == 0 {
		am = al
		goto f
	}
	ae = 0
	bz = al
	ct = al
	ef = al
	eg = al
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae < 0 {
		am = bz
		goto f
	}
	if ae != 0 {
		goto aK
	}
	js = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ek = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if ek < 0 {
		goto aL
	}
	el = ek >> 5
aM:
	if el <= 0 {
		am = bz
		goto f
	}
j:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ef
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = eg
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = ct
	qa = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(C))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = qb
	m.StepsLeft = b - 1
	Fn18682(m, C+32, C, q, l3)
	a = m.M
	b = m.StepsLeft
	cw = 0
	jt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cw < jt {
		am = cw
		goto f
	}
	ju = *(*int32)(unsafe.Add(a, uint32(C)+40))
	jv = *(*int32)(unsafe.Add(a, uint32(C)+36))
	jw = *(*int32)(unsafe.Add(a, uint32(C)+32))
	em = *(*int32)(unsafe.Add(a, uint32(C)+44))
	if em != -1 {
		ae = jw
		bz = cw
		ct = ju
		ef = jv
		eg = em
		goto aJ
	}
	am = 1
f:
	m.G0 = C + 48
	if am == 0 {
		en = al
		goto aN
	}
b:
	en = 1
aN:
	m.StepsLeft = b - 1
	jx = Fn17194(m, p - -64)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jz = Fn17194(m, p+128)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jB = Fn17194(m, p+192)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jD = Fn17194(m, p+256)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	m.G0 = p + 320
	if en != 0 {
		goto aO
	}
aP:
	m.G0 = h + 128
	if l2 == 0 {
		goto aQ
	}
aR:
	m.StepsLeft = b - 1
	G = Fn19361(m, c+88, ao, l1, K, l3)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lR = Fn19402(m, d+1256, G)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(d)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	m.StepsLeft = b - 1
	m.T0[lU].(func(*base.Module, int32, int32))(m, d, lR)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = 55422796
	m.StepsLeft = b - 1
	Fn17562(m, G+784)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lX = Fn17194(m, G+720)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lZ = Fn17194(m, G+656)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l5 = Fn17194(m, G+592)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l7 = Fn17194(m, G+528)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l9 = Fn17194(m, G+464)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mb = Fn17194(m, G+400)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	md = Fn17194(m, G+336)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mf = Fn17194(m, G+272)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mh = Fn17194(m, G+208)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mj = Fn17194(m, G+144)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ml = Fn17194(m, G+76)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mn = Fn17194(m, G+12)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
aS:
	if b6&1 == 0 {
		goto aT
	}
aU:
	s = c + 88
	m9 = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(m9)
	*(*int32)(unsafe.Add(a, uint32(s))) = 55421848
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 23198628
	m.StepsLeft = b - 1
	gg = Fn18425(m, 0)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = gg
	gh = c + 92
	gi = l1 + 964
	m.StepsLeft = b - 1
	nb = Fn17681(m, gg, gi)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if nb != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	ne = Fn17200(m, gh, gi)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(s))) = 55422072
	bW = c + 92
	m.StepsLeft = b - 1
	ng = Fn17202(m, d+292, bW)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(d)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+8))
	m.StepsLeft = b - 1
	m.T0[nk].(func(*base.Module, int32, int32))(m, d, d+288)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 55421848
	m.StepsLeft = b - 1
	nm = Fn17194(m, bW)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(no)
	*(*int32)(unsafe.Add(a, uint32(s))) = 55421848
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 23198628
	m.StepsLeft = b - 1
	gj = Fn18425(m, 15)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = gj
	gk = l1 + 900
	m.StepsLeft = b - 1
	nq = Fn17681(m, gj, gk)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	if nq != 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	nt = Fn17200(m, bW, gk)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(s))) = 55421984
	bX = c + 92
	m.StepsLeft = b - 1
	nv = Fn17202(m, d+144, bX)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(d)))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+8))
	m.StepsLeft = b - 1
	m.T0[nz].(func(*base.Module, int32, int32))(m, d, d+140)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 55421848
	m.StepsLeft = b - 1
	nB = Fn17194(m, bX)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a5 = Fn17188(m, c+24, l0+372)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+4)))
	if nE&1 != 0 {
		goto q
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ah)+68))
	m.StepsLeft = b - 1
	nG = Fn17681(m, nF, a5)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if nG != 0 {
		goto q
	}
	nI = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(nI)
	*(*int32)(unsafe.Add(a, uint32(s))) = 55421848
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 23198628
	m.StepsLeft = b - 1
	gl = Fn18425(m, 0)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = gl
	m.StepsLeft = b - 1
	nK = Fn17681(m, gl, a5)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if nK != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	nN = Fn17200(m, bX, a5)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(s))) = 55422116
	gm = c + 92
	m.StepsLeft = b - 1
	nP = Fn17202(m, d+364, gm)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	nR = *(*int32)(unsafe.Add(a, uint32(s)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(d)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+8))
	m.StepsLeft = b - 1
	m.T0[nT].(func(*base.Module, int32, int32))(m, d, d+360)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 55421848
	m.StepsLeft = b - 1
	nV = Fn17194(m, gm)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
q:
	nX = *(*int32)(unsafe.Add(a, uint32(d)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+8))
	m.StepsLeft = b - 1
	m.T0[nY].(func(*base.Module, int32, int32))(m, d, ah)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gn = Fn19391(m, c+88, l1, c+1296, K)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n1 = Fn19404(m, d+652, gn)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(d)))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+8))
	m.StepsLeft = b - 1
	m.T0[n4].(func(*base.Module, int32, int32))(m, d, n1)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n6 = Fn19405(m, gn)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	if n8 == 1 {
		goto a1
	}
a2:
	af = c + 88
	*(*int32)(unsafe.Add(a, uint32(af))) = 55423768
	m.StepsLeft = b - 1
	oa = Fn17188(m, c+92, l1+708)
	a = m.M
	b = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oc = Fn19391(m, c+156, l1, c+1296, 48)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oe = Fn19342(m, c+324, 32768)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	gp = 2
	*(*uint16)(unsafe.Add(a, uint32(af)+376)) = uint16(gp)
	gq = 23198628
	*(*int32)(unsafe.Add(a, uint32(af)+372)) = gq
	*(*uint16)(unsafe.Add(a, uint32(af)+312)) = uint16(gp)
	*(*int32)(unsafe.Add(a, uint32(af)+308)) = gq
	gr = c + 396
	m.StepsLeft = b - 1
	og = Fn18425(m, 11)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	gs = l1 + 388
	m.StepsLeft = b - 1
	oi = Fn17681(m, og, gs)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	if oi != 0 {
		goto a3
	}
	m.StepsLeft = b - 1
	ol = Fn17200(m, gr, gs)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
a4:
	gt = c + 460
	m.StepsLeft = b - 1
	on = Fn18425(m, 12)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	gu = l1 + 452
	m.StepsLeft = b - 1
	op = Fn17681(m, on, gu)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	if op != 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	os = Fn17200(m, gt, gu)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
a6:
	gv = c + 92
	m.StepsLeft = b - 1
	ou = Fn17202(m, d+824, gv)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	gw = c + 156
	m.StepsLeft = b - 1
	ow = Fn19404(m, d+888, gw)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	gx = c + 328
	m.StepsLeft = b - 1
	oy = Fn17202(m, d+1060, gx)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(af)+304))
	*(*int32)(unsafe.Add(a, uint32(d)+1124)) = oA
	gy = c + 396
	m.StepsLeft = b - 1
	oB = Fn17202(m, d+1128, gy)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	gz = c + 460
	m.StepsLeft = b - 1
	oD = Fn17202(m, d+1192, gz)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(d)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+8))
	m.StepsLeft = b - 1
	m.T0[oG].(func(*base.Module, int32, int32))(m, d, d+820)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 55423768
	m.StepsLeft = b - 1
	oI = Fn17194(m, gz)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oK = Fn17194(m, gy)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+236)) = 55421848
	m.StepsLeft = b - 1
	oM = Fn17194(m, gx)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oO = Fn19405(m, gw)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oQ = Fn17194(m, gv)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
a7:
	oS = *(*int32)(unsafe.Add(a, uint32(d)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+8))
	m.StepsLeft = b - 1
	m.T0[oT].(func(*base.Module, int32, int32))(m, d, d+4216)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if b6&1 != 0 {
		goto a8
	}
a9:
	if l2 != 0 {
		goto ba
	}
bb:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if o1 == 1 {
		goto bc
	}
bd:
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bY = o9 + pa
	gA = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if base.B2i32(bY == gA)|base.B2i32(bZ == 1) == gA {
		goto be
	}
	if bY != 0 {
		goto bf
	}
	if bZ != 1 {
		goto bg
	}
	gC = c + 12
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(gC))) = 0
l:
	pd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if pd == 0 {
		goto bh
	}
r:
	gD = c + 88
	m.StepsLeft = b - 1
	b0 = Fn18830(m, c, c+12)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = 55421216
	b1 = c + 92
	qg = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(b1))) = qg
	pg = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = pg
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = 0
	m.StepsLeft = b - 1
	Fn18833(m, d+4224, b1)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	pi = *(*int32)(unsafe.Add(a, uint32(d)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+8))
	m.StepsLeft = b - 1
	m.T0[pj].(func(*base.Module, int32, int32))(m, d, d+4220)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = 55421216
	m.StepsLeft = b - 1
	Fn18834(m, b1)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18834(m, b0)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
bi:
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(pn)
	m.StepsLeft = b - 1
	Fn18834(m, c+12)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pp = Fn17194(m, a5)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	gE = d
	goto N
O:
	c9 = 33548
	goto P
Q:
	b7 = da | 32
	goto R
S:
	db = c + 1556
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	if dc != 0 {
		goto bj
	}
	dd = ag
bk:
	if dc != 0 {
		goto bl
	}
	de = 264
bm:
	g3 = *(*int32)(unsafe.Add(a, uint32(de+db)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+20))
	m.StepsLeft = b - 1
	g5 = m.T0[g4].(func(*base.Module, int32) int32)(m, dd)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if g5 == 0 {
		b8 = b7
		goto U
	}
	goto T
bj:
	dd = db
	goto bk
bl:
	de = 0
	goto bm
V:
	K = b8
	goto W
X:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = 55423908
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	f = d + 68
	n = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+80)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+152)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+228)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+300)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+372)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+444)) = uint16(n)
	o = 23198628
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = o
	df = 55421912
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	*(*int32)(unsafe.Add(a, uint32(f)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 55421984
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 55422028
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+220)) = 55422072
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+292)) = 55422116
	*(*int32)(unsafe.Add(a, uint32(f)+440)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+364)) = 55422160
	*(*uint16)(unsafe.Add(a, uint32(f)+516)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+512)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+436)) = 55422204
	*(*int32)(unsafe.Add(a, uint32(f)+508)) = 55422248
	dg = 55423640
	*(*int32)(unsafe.Add(a, uint32(f)+584)) = dg
	*(*int32)(unsafe.Add(a, uint32(f)+596)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+660)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+748)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+752)) = 55423768
	*(*int32)(unsafe.Add(a, uint32(f)+756)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+820)) = dg
	*(*int32)(unsafe.Add(a, uint32(f)+832)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+896)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+984)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+992)) = o
	gG = 0
	*(*int64)(unsafe.Add(a, uint32(f)+740)) = gG
	*(*int64)(unsafe.Add(a, uint32(f)+976)) = gG
	*(*uint16)(unsafe.Add(a, uint32(f)+996)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+900)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+836)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+760)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+664)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+600)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(f)+1912)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1908)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1848)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1844)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1784)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1780)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1720)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1716)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1656)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1652)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1592)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1588)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1528)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1524)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1464)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1460)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1400)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1396)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1336)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1332)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1268)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1264)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1204)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1200)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+1188)) = 55422796
	*(*uint16)(unsafe.Add(a, uint32(f)+1128)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1124)) = o
	*(*uint16)(unsafe.Add(a, uint32(f)+1064)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+1060)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+988)) = df
	b9 = d + 2040
	*(*uint8)(unsafe.Add(a, uint32(b9)+8)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(b9))) = d + 2049
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(f)+2024)) = a7
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+1972))
	*(*uint8)(unsafe.Add(a, uint32(g8))) = uint8(a7)
	g = d + 2096
	t = 55423312
	*(*int32)(unsafe.Add(a, uint32(g)+272)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+256)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+240)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+224)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	aq = d + 2384
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = a7
	*(*uint8)(unsafe.Add(a, uint32(aq)+12)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aq))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = d + 2400
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+330)) = uint16(a8)
	*(*uint8)(unsafe.Add(a, uint32(g)+328)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = d + 2426
	*(*int32)(unsafe.Add(a, uint32(aq))) = 55424116
	ar = d + 2436
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = a8
	*(*uint8)(unsafe.Add(a, uint32(ar)+12)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(ar))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = d + 2452
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+382)) = uint16(a9)
	*(*uint8)(unsafe.Add(a, uint32(g)+380)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(g)+376)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+372)) = d + 2478
	*(*int32)(unsafe.Add(a, uint32(ar))) = 55424116
	as = d + 2488
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = a9
	*(*uint8)(unsafe.Add(a, uint32(as)+12)) = uint8(a9)
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(as))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = d + 2504
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+434)) = uint16(ba)
	*(*uint8)(unsafe.Add(a, uint32(g)+432)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(g)+428)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+424)) = d + 2530
	*(*int32)(unsafe.Add(a, uint32(as))) = 55424116
	at = d + 2540
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = ba
	*(*uint8)(unsafe.Add(a, uint32(at)+12)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(at))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = d + 2556
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+486)) = uint16(bb)
	*(*uint8)(unsafe.Add(a, uint32(g)+484)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(g)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+476)) = d + 2582
	*(*int32)(unsafe.Add(a, uint32(at))) = 55424116
	au = d + 2592
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = bb
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(au))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = d + 2608
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+538)) = uint16(bc)
	*(*uint8)(unsafe.Add(a, uint32(g)+536)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+528)) = d + 2634
	*(*int32)(unsafe.Add(a, uint32(au))) = 55424116
	av = d + 2644
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = bc
	*(*uint8)(unsafe.Add(a, uint32(av)+12)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(av))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = d + 2660
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+590)) = uint16(bd)
	*(*uint8)(unsafe.Add(a, uint32(g)+588)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(g)+584)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+580)) = d + 2686
	*(*int32)(unsafe.Add(a, uint32(av))) = 55424116
	aw = d + 2696
	*(*int32)(unsafe.Add(a, uint32(aw)+28)) = bd
	*(*uint8)(unsafe.Add(a, uint32(aw)+12)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aw))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = d + 2712
	be = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+642)) = uint16(be)
	*(*uint8)(unsafe.Add(a, uint32(g)+640)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(g)+636)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+632)) = d + 2738
	*(*int32)(unsafe.Add(a, uint32(aw))) = 55424116
	ax = d + 2748
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = be
	*(*uint8)(unsafe.Add(a, uint32(ax)+12)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(ax))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = d + 2764
	bf = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+694)) = uint16(bf)
	*(*uint8)(unsafe.Add(a, uint32(g)+692)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(g)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+684)) = d + 2790
	*(*int32)(unsafe.Add(a, uint32(ax))) = 55424116
	ay = d + 2800
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = bf
	*(*uint8)(unsafe.Add(a, uint32(ay)+12)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(ay))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = d + 2816
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+746)) = uint16(bg)
	*(*uint8)(unsafe.Add(a, uint32(g)+744)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(g)+740)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+736)) = d + 2842
	*(*int32)(unsafe.Add(a, uint32(ay))) = 55424116
	az = d + 2852
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = bg
	*(*uint8)(unsafe.Add(a, uint32(az)+12)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(az))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = d + 2868
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+798)) = uint16(bh)
	*(*uint8)(unsafe.Add(a, uint32(g)+796)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(g)+792)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+788)) = d + 2894
	*(*int32)(unsafe.Add(a, uint32(az))) = 55424116
	aA = d + 2904
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = bh
	*(*uint8)(unsafe.Add(a, uint32(aA)+12)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aA))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = d + 2920
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+850)) = uint16(bi)
	*(*uint8)(unsafe.Add(a, uint32(g)+848)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(g)+844)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+840)) = d + 2946
	*(*int32)(unsafe.Add(a, uint32(aA))) = 55424116
	aB = d + 2956
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = bi
	*(*uint8)(unsafe.Add(a, uint32(aB)+12)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aB))) = 55422968
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = d + 2972
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+902)) = uint16(ca)
	*(*uint8)(unsafe.Add(a, uint32(g)+900)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(g)+896)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+892)) = d + 2998
	*(*int32)(unsafe.Add(a, uint32(aB))) = 55424116
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+2956)) = uint16(v)
	w = 23198628
	*(*int32)(unsafe.Add(a, uint32(f)+2952)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3032)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3028)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+2948)) = 55422028
	*(*uint16)(unsafe.Add(a, uint32(f)+3108)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3104)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+3024)) = 55422248
	*(*uint16)(unsafe.Add(a, uint32(f)+3180)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3176)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+3100)) = 55422160
	*(*uint16)(unsafe.Add(a, uint32(f)+3968)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3964)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3904)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3900)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3840)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3836)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3776)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3772)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3712)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3708)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3648)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3644)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3584)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3580)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3520)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3516)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3456)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3452)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3392)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3388)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3324)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3320)) = w
	*(*uint16)(unsafe.Add(a, uint32(f)+3260)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(f)+3256)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+3244)) = 55422796
	*(*int32)(unsafe.Add(a, uint32(f)+3172)) = 55422204
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40]))) = d + 4105
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = aY
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(g9))) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = d + 4168
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45]))) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = aY
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[47]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = 55421216
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49]))) = 55421652
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = 55421128
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = 55421440
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = 55421268
	goto Y
aa:
	hU = *(*int32)(unsafe.Add(a, uint32(I+292)))
	m.StepsLeft = b - 1
	Fn17082(m, hU)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	goto ab
ac:
	dr = I + 304
	*(*int32)(unsafe.Add(a, uint32(I+292))) = dr
	ds = dn << 2
	if ds == 0 {
		goto o
	}
	base.MemoryCopy(m, dr, cd, ds)
	goto o
ad:
	h0 = *(*int32)(unsafe.Add(a, uint32(I+320)))
	m.StepsLeft = b - 1
	Fn17082(m, h0)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto ae
af:
	dB = I + 330
	*(*int32)(unsafe.Add(a, uint32(I+320))) = dB
	dC = dx << 1
	if dC == 0 {
		goto p
	}
	base.MemoryCopy(m, dB, ce, dC)
	goto p
ah:
	h6 = *(*int32)(unsafe.Add(a, uint32(aZ+268)))
	m.StepsLeft = b - 1
	Fn17082(m, h6)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto ai
aj:
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ+240)))
	m.StepsLeft = b - 1
	Fn17082(m, h9)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto ak
al:
	D = cg
	goto am
an:
	ip = *(*int32)(unsafe.Add(a, uint32(D)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+16))
	m.StepsLeft = b - 1
	m.T0[iq].(func(*base.Module, int32, int32, int32))(m, p, D, 768)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	is = Fn17202(m, p+128, p)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iu = Fn17194(m, p)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(D)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+16))
	m.StepsLeft = b - 1
	m.T0[ix].(func(*base.Module, int32, int32, int32))(m, p, D, 512)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iz = Fn17202(m, p - -64, p)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iB = Fn17194(m, p)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto ao
ap:
	dK = iQ
	goto aq
as:
	switch ch {
	case 0:
	default:
		goto g
	case 2:
		goto bn
	}
	iU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dO = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if dO < 0 {
		goto bo
	}
	dP = dO >> 5
bp:
	if ab < dP {
		goto g
	}
	ai = bw
	goto c
bn:
	iR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if ci < 0 {
		goto bq
	}
	cj = ci >> 5
br:
	if base.B2i32(uint32(cj) <= uint32(ab))|base.B2i32(ab != cj-1) != 0 {
		goto g
	}
	iS = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ci&2 != 0 {
		goto bs
	}
	dN = iS
bt:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1+dN))))
	if iT != 39 {
		goto g
	}
	ai = 0
	goto c
bq:
	cj = iR
	goto br
bs:
	dN = p + 198
	goto bt
bo:
	dP = iU
	goto bp
at:
	dR = iV
	goto au
av:
	dU = i1
	goto aw
ay:
	switch cl {
	case 0:
	default:
		goto h
	case 2:
		goto bu
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if dY < 0 {
		goto bv
	}
	dZ = dY >> 5
bw:
	if ac < dZ {
		goto h
	}
	aj = bx
	goto d
bu:
	i2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if cm < 0 {
		goto bx
	}
	cn = cm >> 5
by:
	if base.B2i32(uint32(cn) <= uint32(ac))|base.B2i32(ac != cn-1) != 0 {
		goto h
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if cm&2 != 0 {
		goto bz
	}
	dX = i3
bA:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1+dX))))
	if i4 != 39 {
		goto h
	}
	aj = 0
	goto d
bx:
	cn = i2
	goto by
bz:
	dX = p + 198
	goto bA
bv:
	dZ = i5
	goto bw
az:
	d1 = i6
	goto aA
aB:
	d4 = jc
	goto aC
aE:
	switch cp {
	case 0:
	default:
		goto i
	case 2:
		goto bB
	}
	jg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d8 = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if d8 < 0 {
		goto bC
	}
	d9 = d8 >> 5
bD:
	if ad < d9 {
		goto i
	}
	ak = by
	goto e
bB:
	jd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if cq < 0 {
		goto bE
	}
	cr = cq >> 5
bF:
	if base.B2i32(uint32(cr) <= uint32(ad))|base.B2i32(ad != cr-1) != 0 {
		goto i
	}
	je = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cq&2 != 0 {
		goto bG
	}
	d7 = je
bH:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1+d7))))
	if jf != 39 {
		goto i
	}
	ak = 0
	goto e
bE:
	cr = jd
	goto bF
bG:
	d7 = q + 6
	goto bH
bC:
	d9 = jg
	goto bD
aF:
	eb = jh
	goto aG
aH:
	ee = jn
	goto aI
aK:
	switch ct {
	case 0:
	default:
		goto j
	case 2:
		goto bI
	}
	jr = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ei = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if ei < 0 {
		goto bJ
	}
	ej = ei >> 5
bK:
	if ae < ej {
		goto j
	}
	am = bz
	goto f
bI:
	jo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(q)+4)))
	if cu < 0 {
		goto bL
	}
	cv = cu >> 5
bM:
	if base.B2i32(uint32(cv) <= uint32(ae))|base.B2i32(ae != cv-1) != 0 {
		goto j
	}
	jp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cu&2 != 0 {
		goto bN
	}
	eh = jp
bO:
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1+eh))))
	if jq != 39 {
		goto j
	}
	am = 0
	goto f
bL:
	cv = jo
	goto bM
bN:
	eh = q + 6
	goto bO
bJ:
	ej = jr
	goto bK
aL:
	el = js
	goto aM
aO:
	jF = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+68)) = uint16(jF)
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 23198628
	eo = d + 2384
	ep = K & 1024
	aR = h + 12
	aS = h + 50
	aT = h + 24
	W = a0
	L = a0
	J = a0
	an = a0
	X = a0
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = W & 1
	if cx != 0 {
		goto bQ
	}
bR:
	if uint32(W&255) < 2 {
		goto bS
	}
	eq = 0
bT:
	if eq != 0 {
		a1 = L
		a2 = J
		a3 = an
		H = X
		goto k
	}
	er = W & 6
	if base.B2i32(ep == 0)&base.B2i32(er == 2) != 0 {
		a1 = L
		a2 = J
		a3 = an
		H = X
		goto k
	}
	es = 1
	et = int32(uint32(W&254) >> (uint(es) % 32))
	eu = 0
	ev = h - -64
	m.StepsLeft = b - 1
	Fn19308(m, D, es, et, eu, 5, eu, cx, ev)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(i)+912))
	m.StepsLeft = b - 1
	Fn19380(m, h+8, ev, jP, K, h+63, l3)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	E = eo + an*52
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if jR != 0 {
		goto bU
	}
bV:
	ew = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ew
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	*(*uint8)(unsafe.Add(a, uint32(E)+12)) = uint8(jU)
	ex = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aT == ex {
		goto bW
	}
	jV = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(jV)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aT
	cz = ex
s:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cz
	jW = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = jW
	bA = E + 32
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+40)))
	if jX != 0 {
		goto bX
	}
bY:
	ez = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	*(*uint8)(unsafe.Add(a, uint32(E)+40)) = uint8(eA)
	cA = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aS != cA {
		goto bZ
	}
	eB = E + 42
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = eB
	eC = ez << 1
	if eC != 0 {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 55424116
	if eA == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn17082(m, cA)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 55422968
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if j2 != 0 {
		goto b2
	}
b3:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+63)))
	cB = 0
	eD = h - -64
	m.StepsLeft = b - 1
	Fn19308(m, D, cB, et, cB, 5, cB, cx, eD)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(i)+912))
	m.StepsLeft = b - 1
	Fn19380(m, h+8, eD, j6, K, h+7, l3)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	eE = an + bB
	F = eo + eE*52
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	if j8 != 0 {
		goto b4
	}
b5:
	eF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = eF
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	*(*uint8)(unsafe.Add(a, uint32(F)+12)) = uint8(kb)
	eG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aT == eG {
		goto b6
	}
	kc = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(kc)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aT
	cD = eG
u:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cD
	kd = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = kd
	bC = F + 32
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(F)+40)))
	if ke != 0 {
		goto b7
	}
b8:
	eI = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = eI
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+48)))
	*(*uint8)(unsafe.Add(a, uint32(F)+40)) = uint8(eJ)
	cE = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if aS != cE {
		goto b9
	}
	eK = F + 42
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = eK
	eL = eI << 1
	if eL != 0 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 55424116
	if eJ == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn17082(m, cE)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 55422968
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+20)))
	if kj != 0 {
		goto cc
	}
cd:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if bD != 0 {
		goto ce
	}
	cF = 0
cf:
	if bB != 0 {
		goto cg
	}
	cG = 0
ch:
	km = base.B2i32(uint32(W&255) < 2)
	if uint32(W&255) < 2 {
		aU = cF
		aV = cG
		goto w
	}
	eM = 1
	eN = bB ^ eM
	if eN != 0 {
		goto ci
	}
	eO = eM
cj:
	if eO != 0 {
		goto ck
	}
cl:
	eP = bD ^ 1
	eQ = 0
	if L|base.B2i32(eP == eQ) == eQ {
		goto cm
	}
	if base.B2i32(L == 0)|eP != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	kp = Fn19382(m, bC, L+32)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if kp != 0 {
		bG = L
		bH = J
		bI = X
		goto n
	}
	aU = L
	aV = J
w:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cG
	eR = 4
	eS = i + X<<(uint(eR)%32)
	qc = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(eS)+4)) = qc
	cH = base.B2i32(er == eR)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cH
	kr = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = kr
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 55423312
	cI = X + 1
	eT = 0
	if base.B2i32(K&128 == eT)|base.B2i32(bB&bD == eT) != 0 {
		eY = cI
		goto x
	}
	eU = 0
	if km|base.B2i32(aV == eU) == eU {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	eV = i + cI<<4
	qd = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(eV)+4)) = qd
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cH
	ku = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = ku
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 55423312
	eW = X + 2
	if uint32(W&255) < 2 {
		bF = eW
		goto y
	}
	bE = eW
cp:
	if aU == 0 {
		bF = bE
		goto y
	}
	m.StepsLeft = b - 1
	kv = Fn19382(m, bC, aU+32)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if kv != 0 {
		eY = bE
		goto x
	}
	bF = bE
y:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	eX = i + bF<<4
	qe = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(eX)+4)) = qe
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cH
	kx = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(eX)+12)) = kx
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 55423312
	bG = aU
	bH = aV
	bI = bF + 1
n:
	a1 = bG
	a2 = bH
	a3 = bD + eE
	H = bI
k:
	if uint32(W&255) < 5 {
		W = W + 1
		L = a1
		J = a2
		an = a3
		X = H
		goto bP
	}
	if 2 <= H {
		goto cq
	}
cr:
	if H <= 0 {
		goto z
	}
	fU = H & 3
	fV = 0
	if 4 <= uint32(H) {
		goto cs
	}
	fX = fV
ct:
	fY = fU
	cV = i + fX<<4
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lH = *(*int32)(unsafe.Add(a, uint32(d)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+8))
	m.StepsLeft = b - 1
	m.T0[lI].(func(*base.Module, int32, int32))(m, d, cV)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	fZ = fY - 1
	if fZ != 0 {
		fY = fZ
		cV = cV + 16
		goto cu
	}
z:
	m.StepsLeft = b - 1
	lK = Fn17194(m, h - -64)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	goto aP
bQ:
	jG = *(*int32)(unsafe.Add(a, uint32(D)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+20))
	m.StepsLeft = b - 1
	jI = m.T0[jH].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI == 0 {
		a1 = L
		a2 = J
		a3 = an
		H = X
		goto k
	}
	jK = *(*int32)(unsafe.Add(a, uint32(i)+912))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(jM)+84)))
	if jN&65505 != 0 {
		a1 = L
		a2 = J
		a3 = an
		H = X
		goto k
	}
	goto bR
bS:
	eq = ep
	goto bT
bU:
	jS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	Fn17082(m, jS)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto bV
bW:
	cy = E + 16
	ey = ew << 2
	if ey == 0 {
		cz = cy
		goto s
	}
	base.MemoryCopy(m, cy, aT, ey)
	cz = cy
	goto s
bX:
	jY = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	Fn17082(m, jY)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(bA))) = cA
	j0 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(j0)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aS
	goto t
b0:
	base.MemoryCopy(m, eB, aS, eC)
	goto b1
b2:
	j3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn17082(m, j3)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	goto b3
b4:
	j9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	Fn17082(m, j9)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto b5
b6:
	cC = F + 16
	eH = eF << 2
	if eH == 0 {
		cD = cC
		goto u
	}
	base.MemoryCopy(m, cC, aT, eH)
	cD = cC
	goto u
b7:
	kf = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.StepsLeft = b - 1
	Fn17082(m, kf)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(bC))) = cE
	kh = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(kh)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aS
	goto v
ca:
	base.MemoryCopy(m, eK, aS, eL)
	goto cb
cc:
	kk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.StepsLeft = b - 1
	Fn17082(m, kk)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto cd
ce:
	cF = F
	goto cf
cg:
	cG = E
	goto ch
m:
	aU = L
	aV = J
	goto w
ci:
	eO = J
	goto cj
ck:
	if base.B2i32(J == 0)|eN != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	kn = Fn19382(m, bA, J+32)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	if kn == 0 {
		goto m
	}
	goto cl
cm:
	bG = 0
	bH = J
	bI = X
	goto n
x:
	bG = aU
	bH = aV
	bI = eY
	goto n
cn:
	m.StepsLeft = b - 1
	ks = Fn19382(m, bA, aV+32)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ks != 0 {
		bE = cI
		goto cp
	}
	goto co
cq:
	eZ = h + 12
	a4 = 1
	bJ = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = m.G0
	j = ky - 112
	m.G0 = j
	Y = i + a4<<4
	bK = Y - 16
	e0 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if e0 != 0 {
		goto cv
	}
	e5 = 0
cw:
	e6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if e6 != 0 {
		goto cx
	}
	fb = 0
cy:
	if fb != e5 {
		goto cz
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if fp != 0 {
		goto cA
	}
	fu = 0
cB:
	fv = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if fv != 0 {
		goto cC
	}
	fA = 0
cD:
	if fA == fu {
		cR = 0
		goto B
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if fB != 0 {
		goto cE
	}
	fG = 0
cF:
	fH = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if fH != 0 {
		goto cG
	}
	fM = 0
cH:
	if fM < fG {
		goto cI
	}
	fN = 1
cJ:
	cR = fN
B:
	m.G0 = j + 112
	if 0 < cR {
		goto cK
	}
	fR = 1
	cT = a4 + fR
	fS = base.B2i32(cT < H)
	if cT < H {
		goto cL
	}
	fT = fR
cM:
	if (fS|bJ)&1 != 0 {
		a4 = fT
		bJ = fS & bJ
		goto A
	}
	goto cr
cv:
	kz = *(*int32)(unsafe.Add(a, uint32(e0)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kz
	N = j + 44
	kA = 8
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(kA)
	*(*int32)(unsafe.Add(a, uint32(N))) = 23198628
	cJ = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cJ == 0 {
		goto cN
	}
	m.StepsLeft = b - 1
	bL = Fn17121(m, cJ)
	a = m.M
	b = m.StepsLeft
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if bL <= 1023 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bL
	e2 = e1 | -32
cP:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(e2)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bL + 1
cQ:
	kC = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e3 = int32(*(*int16)(unsafe.Add(a, uint32(N)+4)))
	m.StepsLeft = b - 1
	kE = Fn17194(m, N)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if e3 < 0 {
		goto cR
	}
	e4 = e3 >> 5
cS:
	e5 = e4
	goto cw
cN:
	kB = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(kB)
	goto cQ
cO:
	e2 = e1&31 | bL<<5
	goto cP
cR:
	e4 = kD
	goto cS
cx:
	kG = *(*int32)(unsafe.Add(a, uint32(e6)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kG
	O = j + 44
	kH = 8
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(kH)
	*(*int32)(unsafe.Add(a, uint32(O))) = 23198628
	cK = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cK == 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	bM = Fn17121(m, cK)
	a = m.M
	b = m.StepsLeft
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if bM <= 1023 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bM
	e8 = e7 | -32
cV:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cK
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(e8)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bM + 1
cW:
	kJ = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e9 = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	m.StepsLeft = b - 1
	kL = Fn17194(m, O)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if e9 < 0 {
		goto cX
	}
	fa = e9 >> 5
cY:
	fb = fa
	goto cy
cT:
	kI = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(kI)
	goto cW
cU:
	e8 = e7&31 | bM<<5
	goto cV
cX:
	fa = kK
	goto cY
cz:
	fc = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if fc != 0 {
		goto cZ
	}
	fh = 0
c0:
	fi = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if fi != 0 {
		goto c1
	}
	fn = 0
c2:
	if fn < fh {
		goto c3
	}
	fo = 1
c4:
	cR = fo
	goto B
cZ:
	kN = *(*int32)(unsafe.Add(a, uint32(fc)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kN
	P = j + 44
	kO = 8
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(kO)
	*(*int32)(unsafe.Add(a, uint32(P))) = 23198628
	cL = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cL == 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	bN = Fn17121(m, cL)
	a = m.M
	b = m.StepsLeft
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if bN <= 1023 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bN
	fe = fd | -32
c7:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cL
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(fe)
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bN + 1
c8:
	kQ = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ff = int32(*(*int16)(unsafe.Add(a, uint32(P)+4)))
	m.StepsLeft = b - 1
	kS = Fn17194(m, P)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if ff < 0 {
		goto c9
	}
	fg = ff >> 5
da:
	fh = fg
	goto c0
c5:
	kP = 2
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(kP)
	goto c8
c6:
	fe = fd&31 | bN<<5
	goto c7
c9:
	fg = kR
	goto da
c1:
	kU = *(*int32)(unsafe.Add(a, uint32(fi)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kU
	Q = j + 44
	kV = 8
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(kV)
	*(*int32)(unsafe.Add(a, uint32(Q))) = 23198628
	cM = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cM == 0 {
		goto db
	}
	m.StepsLeft = b - 1
	bO = Fn17121(m, cM)
	a = m.M
	b = m.StepsLeft
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if bO <= 1023 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bO
	fk = fj | -32
dd:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cM
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(fk)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bO + 1
de:
	kX = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fl = int32(*(*int16)(unsafe.Add(a, uint32(Q)+4)))
	m.StepsLeft = b - 1
	kZ = Fn17194(m, Q)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if fl < 0 {
		goto df
	}
	fm = fl >> 5
dg:
	fn = fm
	goto c2
db:
	kW = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(kW)
	goto de
dc:
	fk = fj&31 | bO<<5
	goto dd
df:
	fm = kY
	goto dg
c3:
	fo = -1
	goto c4
cA:
	k1 = *(*int32)(unsafe.Add(a, uint32(fp)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = k1
	R = j + 44
	k2 = 8
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(k2)
	*(*int32)(unsafe.Add(a, uint32(R))) = 23198628
	cN = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cN == 0 {
		goto dh
	}
	m.StepsLeft = b - 1
	bP = Fn17121(m, cN)
	a = m.M
	b = m.StepsLeft
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if bP <= 1023 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bP
	fr = fq | -32
dj:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cN
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bP + 1
dk:
	k4 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fs = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	m.StepsLeft = b - 1
	k6 = Fn17194(m, R)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if fs < 0 {
		goto dl
	}
	ft = fs >> 5
dm:
	fu = ft
	goto cB
dh:
	k3 = 2
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(k3)
	goto dk
di:
	fr = fq&31 | bP<<5
	goto dj
dl:
	ft = k5
	goto dm
cC:
	k8 = *(*int32)(unsafe.Add(a, uint32(fv)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = k8
	S = j + 44
	k9 = 8
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(k9)
	*(*int32)(unsafe.Add(a, uint32(S))) = 23198628
	cO = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cO == 0 {
		goto dn
	}
	m.StepsLeft = b - 1
	bQ = Fn17121(m, cO)
	a = m.M
	b = m.StepsLeft
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if bQ <= 1023 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bQ
	fx = fw | -32
dp:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cO
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(fx)
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bQ + 1
dq:
	lb = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fy = int32(*(*int16)(unsafe.Add(a, uint32(S)+4)))
	m.StepsLeft = b - 1
	ld = Fn17194(m, S)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if fy < 0 {
		goto dr
	}
	fz = fy >> 5
ds:
	fA = fz
	goto cD
dn:
	la = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(la)
	goto dq
do:
	fx = fw&31 | bQ<<5
	goto dp
dr:
	fz = lc
	goto ds
cE:
	lf = *(*int32)(unsafe.Add(a, uint32(fB)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = lf
	T = j + 44
	lg = 8
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(lg)
	*(*int32)(unsafe.Add(a, uint32(T))) = 23198628
	cP = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cP == 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	bR = Fn17121(m, cP)
	a = m.M
	b = m.StepsLeft
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if bR <= 1023 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bR
	fD = fC | -32
dv:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cP
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(fD)
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bR + 1
dw:
	li = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fE = int32(*(*int16)(unsafe.Add(a, uint32(T)+4)))
	m.StepsLeft = b - 1
	lk = Fn17194(m, T)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	if fE < 0 {
		goto dx
	}
	fF = fE >> 5
dy:
	fG = fF
	goto cF
dt:
	lh = 2
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(lh)
	goto dw
du:
	fD = fC&31 | bR<<5
	goto dv
dx:
	fF = lj
	goto dy
cG:
	lm = *(*int32)(unsafe.Add(a, uint32(fH)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = lm
	U = j + 44
	ln = 8
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(ln)
	*(*int32)(unsafe.Add(a, uint32(U))) = 23198628
	cQ = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cQ == 0 {
		goto dz
	}
	m.StepsLeft = b - 1
	bS = Fn17121(m, cQ)
	a = m.M
	b = m.StepsLeft
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if bS <= 1023 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bS
	fJ = fI | -32
dB:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = cQ
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(fJ)
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bS + 1
dC:
	lp = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fK = int32(*(*int16)(unsafe.Add(a, uint32(U)+4)))
	m.StepsLeft = b - 1
	lr = Fn17194(m, U)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if fK < 0 {
		goto dD
	}
	fL = fK >> 5
dE:
	fM = fL
	goto cH
dz:
	lo = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(lo)
	goto dC
dA:
	fJ = fI&31 | bS<<5
	goto dB
dD:
	fL = lq
	goto dE
cI:
	fN = -1
	goto cJ
cK:
	bT = Y - 12
	gH = *(*int64)(unsafe.Add(a, uint32(bT)))
	qf = *(*int64)(unsafe.Add(a, uint32(Y)+4))
	*(*int64)(unsafe.Add(a, uint32(bT))) = qf
	*(*int64)(unsafe.Add(a, uint32(eZ))) = gH
	fO = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = lt
	*(*int32)(unsafe.Add(a, uint32(eZ)+8)) = fO
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = gH
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = fO
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 55423312
	fP = 1
	cS = a4 + fP
	lu = base.B2i32(cS < H)
	if cS < H {
		goto dF
	}
	fQ = fP
dG:
	a4 = fQ
	bJ = lu
	goto A
dF:
	fQ = cS
	goto dG
cL:
	fT = cT
	goto cM
cs:
	aW = i
	fW = fV
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d)))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+8))
	m.StepsLeft = b - 1
	m.T0[lw].(func(*base.Module, int32, int32))(m, d, aW)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	ly = *(*int32)(unsafe.Add(a, uint32(d)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+8))
	m.StepsLeft = b - 1
	m.T0[lz].(func(*base.Module, int32, int32))(m, d, aW+16)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	m.StepsLeft = b - 1
	m.T0[lC].(func(*base.Module, int32, int32))(m, d, aW+32)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(d)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+8))
	m.StepsLeft = b - 1
	m.T0[lF].(func(*base.Module, int32, int32))(m, d, aW+48)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	cU = fW + 4
	if H&-4 != cU {
		aW = aW - -64
		fW = cU
		goto dH
	}
	if fU == 0 {
		goto z
	}
	fX = cU
	goto ct
aQ:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	if f0 != 0 {
		goto dI
	}
	f1 = ag
dJ:
	if f0 != 0 {
		goto dK
	}
	f2 = 264
dL:
	lM = *(*int32)(unsafe.Add(a, uint32(f2+cg)))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+20))
	m.StepsLeft = b - 1
	lO = m.T0[lN].(func(*base.Module, int32) int32)(m, f1)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	if lO == 0 {
		goto aS
	}
	goto aR
dI:
	f1 = cg
	goto dJ
dK:
	f2 = 0
	goto dL
aT:
	f3 = c + 1556
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	if f4 != 0 {
		goto dM
	}
	f5 = ag
dN:
	if f4 != 0 {
		goto dO
	}
	f6 = 264
dP:
	mp = *(*int32)(unsafe.Add(a, uint32(f6+f3)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+36))
	m.StepsLeft = b - 1
	mr = m.T0[mq].(func(*base.Module, int32, int32, int32) int32)(m, f5, -4, l3)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if mr != 0 {
		goto dQ
	}
dR:
	f8 = c + 1556
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3936)))
	if f9 != 0 {
		goto dS
	}
	ga = ag
dT:
	if f9 != 0 {
		goto dU
	}
	gb = 264
dV:
	mC = *(*int32)(unsafe.Add(a, uint32(gb+f8)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+36))
	m.StepsLeft = b - 1
	mE = m.T0[mD].(func(*base.Module, int32, int32, int32) int32)(m, ga, -5, l3)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	if mE != 0 {
		goto dW
	}
dX:
	gd = c + 88
	m.StepsLeft = b - 1
	bU = Fn19357(m, gd, l1, 0)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	ge = bU + 4
	m.StepsLeft = b - 1
	mQ = Fn17202(m, d+580, ge)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bU)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+644)) = mS
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+72)))
	*(*uint8)(unsafe.Add(a, uint32(d)+648)) = uint8(mT)
	mU = *(*int32)(unsafe.Add(a, uint32(d)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+8))
	m.StepsLeft = b - 1
	m.T0[mV].(func(*base.Module, int32, int32))(m, d, d+576)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = 55421848
	m.StepsLeft = b - 1
	mX = Fn17194(m, ge)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bV = Fn19346(m, gd, l1, 0)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	gf = bV + 4
	m.StepsLeft = b - 1
	m0 = Fn17202(m, d+216, gf)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(bV)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = m2
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+72)))
	*(*uint8)(unsafe.Add(a, uint32(d)+284)) = uint8(m3)
	m4 = *(*int32)(unsafe.Add(a, uint32(d)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+8))
	m.StepsLeft = b - 1
	m.T0[m5].(func(*base.Module, int32, int32))(m, d, d+212)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = 55421848
	m.StepsLeft = b - 1
	m7 = Fn17194(m, gf)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	goto aU
dM:
	f5 = f3
	goto dN
dO:
	f6 = 0
	goto dP
dQ:
	m.StepsLeft = b - 1
	cW = Fn19351(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	f7 = cW + 4
	m.StepsLeft = b - 1
	mu = Fn17202(m, d+436, f7)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	mw = *(*int32)(unsafe.Add(a, uint32(cW)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+500)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(d)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)+8))
	m.StepsLeft = b - 1
	m.T0[my].(func(*base.Module, int32, int32))(m, d, d+432)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = 55421848
	m.StepsLeft = b - 1
	mA = Fn17194(m, f7)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	goto dR
dS:
	ga = f8
	goto dT
dU:
	gb = 0
	goto dV
dW:
	m.StepsLeft = b - 1
	cX = Fn19354(m, c+88, l1)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	gc = cX + 4
	m.StepsLeft = b - 1
	mH = Fn17202(m, d+508, gc)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cX)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+572)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(d)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+8))
	m.StepsLeft = b - 1
	m.T0[mL].(func(*base.Module, int32, int32))(m, d, d+504)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = 55421848
	m.StepsLeft = b - 1
	mN = Fn17194(m, gc)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	goto dX
aV:
	m.StepsLeft = b - 1
	Fn17177(m, gh)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn17177(m, bW)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn17177(m, bX)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto a0
a1:
	n9 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n9 <= 0 {
		goto a7
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn17177(m, gr)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn17177(m, gt)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	goto a6
a8:
	oV = *(*int32)(unsafe.Add(a, uint32(d)))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+8))
	m.StepsLeft = b - 1
	m.T0[oW].(func(*base.Module, int32, int32))(m, d, d+4200)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	goto a9
ba:
	oY = *(*int32)(unsafe.Add(a, uint32(d)))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+8))
	m.StepsLeft = b - 1
	m.T0[oZ].(func(*base.Module, int32, int32))(m, d, d+4204)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	goto bb
bc:
	cY = c + 88
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o4 = (o2 | base.B2i32(o3 != 0)) & 1
	*(*uint8)(unsafe.Add(a, uint32(cY)+4)) = uint8(o4)
	*(*int32)(unsafe.Add(a, uint32(cY))) = 55421128
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+4)))
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))) = uint8(o5)
	o6 = *(*int32)(unsafe.Add(a, uint32(d)))
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+8))
	m.StepsLeft = b - 1
	m.T0[o7].(func(*base.Module, int32, int32))(m, d, d+4208)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn18837(m, c+12, base.F64_convert_i32_s(bZ), bY)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	goto l
bf:
	gB = c + 12
	*(*int64)(unsafe.Add(a, uint32(gB)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(gB))) = bY
	goto l
bg:
	m.StepsLeft = b - 1
	Fn18836(m, c+12, base.F64_convert_i32_s(bZ))
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	goto l
bh:
	pe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if pe == 0 {
		goto bi
	}
	goto r
	goto r
}
func Fn21587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, ad, ld, ae, le, aL, cO, fE, lf, n, lg, fF, lh, e, li, cP int32
	var fG, lj, lk, cQ, Y, ll, bi, lm, aM, ap, ln, fH, lo, lp, lq, aN int32
	var fI, fJ, lr, aO, aP, ls, lt, lu, lv, cR, lw, cS, bj, lx, ly, lz int32
	var lA, af, fK, bk, T, bl, aq, bm, fL, ar, cT, cU, cV, fM, fN, fO int32
	var fP, fQ, fR, cW, fS, O, P, fT, fU, cX, fV, fW, cY, cZ, fX, fY int32
	var fZ, f0, f1, f2, c0, c1, f3, lB, aQ, bn, f4, bo, f5, f6, f7, bp int32
	var f8, f9, c2, c3, ga, gb, gc, gd, c4, ge, gf, lC, c5, aR, c6, gg int32
	var gh, gi, gj, gk, bq, aS, lD, lE, aT, as, br, gl, c7, c8, gm, lF int32
	var gn, gp, c9, bs, gq, at, gr, gs, au, gt, lG, gu, lH, bt, lI, lJ int32
	var gv, gw, gx, bu, gy, gz, da, gA, lK, gB, Z, aa, db, dc, av, gC int32
	var dd, bv, gD, de, df, gE, lL, gF, gG, bw, dg, gH, gI, aw, ax, gJ int32
	var lM, bx, lN, gK, lO, gL, lP, gM, gN, gO, gP, gQ, lQ, aU, dh, di int32
	var dj, gR, by, gS, gT, ay, gU, bz, lR, lS, gV, lT, lU, lV, aV, bA int32
	var dk, gW, dl, gX, gY, gZ, g0, g1, g2, lW, g3, dm, dn, do, dp, g4 int32
	var g5, lX, lY, dq, g6, az, g7, g8, lZ, l5, l6, g9, l7, ha, l8, hb int32
	var aW, aX, bB, bC, l9, hc, ma, mb, dr, r, aA, bD, hd, he, mc, md int32
	var hf, me, ds, bE, hg, dt, hh, bF, bG, du, bH, dv, bI, hi, hj, hk int32
	var mf, mg, hl, dw, mh, dx, hm, mi, hn, ho, hp, hq, hr, mj, aY, dy int32
	var hs, mk, ht, hu, hv, hw, dz, dA, ml, mm, mn, hx, dB, mo, mp, aZ int32
	var mq, dC, hy, dD, mr, bJ, ms, hz, hA, hB, dE, dF, mt, mu, dG, mv int32
	var hC, mw, mx, my, bK, ab, aB, a0, mz, dH, hD, dI, ag, hE, hF, dJ int32
	var hG, bL, dK, hH, a1, a2, hI, q, a3, hJ, mA, hK, mB, mC, hL, mD int32
	var mE, mF, bM, mG, dL, bN, hM, hN, bO, hO, mH, mI, aC, a4, hP, hQ int32
	var hR, dM, hS, ah, bP, g, G, bQ, I, hT, a5, a6, hU, h, H, hV int32
	var mJ, hW, mK, mL, hX, mM, mN, mO, bR, mP, dN, dO, hY, dP, ai, hZ int32
	var mQ, j, aj, dQ, h0, mR, mS, h1, h2, h3, mT, mU, h4, mV, mW, bS int32
	var bT, h5, h6, h7, mX, h8, h9, ia, dR, mY, ib, ic, mZ, id, ie, dS int32
	var ig, m0, ih, dT, dU, m1, m2, dV, m3, ii, dW, bU, dX, dY, m4, m5 int32
	var dZ, m6, ij, ik, m7, m8, m9, na, nb, d0, d1, d2, u, v, s, J int32
	var w, il, im, d3, in, d4, io, nc, ip, aD, bV, bW, bX, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, bY, iq, ir, is, it, iu, aE, nm, bZ, b0 int32
	var nn, no, np, nq, nr, ns, nt, d5, d6, iv, iw, ix, iy, d7, nu, iz int32
	var nv, iA, iB, b1, nw, Q, b2, nx, ny, nz, nA, U, nB, c, nC, d8 int32
	var nD, nE, b3, d9, ea, nF, iC, b4, iD, iE, nG, b5, a7, b6, eb, R int32
	var iF, aF, nH, iG, nI, iH, iI, ec, nJ, nK, ed, ee, iJ, ef, iK, nL int32
	var eg, iL, eh, iM, nM, nN, ei, iN, K, b7, iO, ej, nO, nP, b8, ek int32
	var el, nQ, iP, b9, iQ, iR, nR, iS, em, nS, nT, ca, en, eo, nU, iT int32
	var cb, iU, iV, nV, iW, ep, iX, nW, nX, iY, iZ, i0, nY, i1, i2, a8 int32
	var i3, nZ, cc, i4, i5, eq, i6, er, cd, aG, n0, n1, n2, n3, n4, n5 int32
	var i7, n6, es, i8, L, ce, i9, et, n7, n8, cf, eu, ev, n9, ja, cg int32
	var jb, jc, oa, jd, ew, ob, oc, ch, ex, ey, od, je, ci, jf, jg, oe int32
	var jh, ez, ji, of, og, jj, jk, jl, oh, oi, cj, jm, d, k, f, i int32
	var o, S, x, l, t, a9, ba, jn, jo, ck, eA, jp, jq, oj, bb, cl int32
	var jr, ok, js, jt, ol, ju, jv, jw, jx, jy, cm, om, jz, jA, on, oo int32
	var op, oq, ak, or, jB, eB, eC, jC, aH, jD, os, bc, jE, V, ot, eD int32
	var eE, jF, ou, jG, ov, ow, ox, oy, oz, al, oA, jH, jI, eF, cn, oB int32
	var eG, jJ, jK, oC, oD, jL, jM, oE, jN, oF, jO, eH, eI, eJ, eK, co int32
	var eL, jP, cp, oG, oH, eM, oI, eN, oJ, oK, eO, cq, eP, eQ, oL, jQ int32
	var cr, jR, jS, oM, jT, cs, oN, oO, oP, eR, oQ, oR, eS, ct, eT, eU int32
	var oS, jU, cu, jV, jW, oT, aI, bd, eV, oU, jX, jY, jZ, oV, oW, oX int32
	var oY, am, oZ, j0, eW, j1, o0, j2, o1, o2, o3, j3, j4, y, z, A int32
	var B, p, C, D, E, j5, o4, o5, an, o6, j6, j7, eX, j8, N, o7 int32
	var j9, ka, kb, o8, o9, pa, pb, kc, pc, pd, pe, eY, pf, pg, kd, ke int32
	var ph, pi, pj, kf, kg, kh, pk, pl, pm, eZ, e0, pn, cv, po, e1, pp int32
	var pq, cw, e2, e3, pr, ki, cx, kj, kk, ps, kl, km, e4, kn, ko, F int32
	var be, e5, pt, pu, e6, pv, pw, e7, cy, e8, e9, px, kp, cz, kq, kr int32
	var py, ks, fa, fb, aJ, kt, pz, ku, fc, fd, pA, fe, pB, pC, cA, cB int32
	var ff, fg, pD, kv, cC, kw, kx, pE, ky, cD, cE, bf, fh, kz, kA, kB int32
	var fi, kC, kD, fj, kE, kF, pF, pG, kG, kH, kI, fk, kJ, ao, pH, cF int32
	var pI, kK, pJ, pK, kL, pL, pM, kM, pN, pO, kN, kO, pP, kP, pQ, kQ int32
	var fl, kR, kS, ac, kT, fm, pR, kU, pS, fn, pT, pU, fo, cG, fp, fq int32
	var pV, kV, cH, kW, kX, pW, fr, W, pX, fs, kY, pY, cI, pZ, kZ, ft int32
	var p0, p1, fu, cJ, fv, fw, p2, k0, cK, k1, k2, p3, fx, k3, fy, p4 int32
	var k4, cL, p5, k5, cM, bg, p6, fz, p7, fA, p8, fB, fC, bh, k6, fD int32
	var k7, p9, k8, qa, qb, aK, k9, qc, cN, qd, qe, qf, qg, la, lb int32
	var qh, qi, qj, lc int64
	_ = me
	X = l3
	ad = 0
	ld = m.G0
	ae = ld - 1024
	m.G0 = ae
	if l4 == ad {
		goto d
	}
	le = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < le {
		goto d
	}
	aL = 0
	if base.B2i32(base.B2i32(l0 == aL)|base.B2i32(l1 == aL)|base.B2i32(l2 < -1) == aL)&base.B2i32(base.I32_extend8_s(X-126) < aL) == aL {
		goto ao
	}
	if l2 == -1 {
		goto ap
	}
	n = l2
aq:
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if lg == 3 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = dC
	hy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = hy
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	lc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+332)) = lc
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = dC
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = lc
	dD = X & hy
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dD
	*(*uint8)(unsafe.Add(a, uint32(l0)+94)) = uint8(base.B2i32(253 < uint32(X)))
	if n == dC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = -1
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if hz != 0 {
		goto at
	}
	hA = l0 + 140
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = hA
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dE == 0 {
		goto av
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= mu {
		bK = l1
		ab = n
		aB = X
		a0 = dE
		goto aw
	}
	if hB == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	dG = Fn17081(m, dE, n)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if dG == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dG
	hC = dG
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	my = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bK = my
	ab = mx
	aB = mw
	a0 = hC
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a0
	if 254 <= uint32(aB&255) {
		goto ay
	}
	dH = ad
az:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if hD&4 != 0 {
		goto aA
	}
aB:
	dI = 1
	ag = aB & dI
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	hF = aB & 255
	if 254 <= uint32(hF) {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = hF
	aC = 10
	a4 = 0
l:
	if ab <= 0 {
		goto aD
	}
	hQ = l0 + 140
	hR = -1
	dM = 0
	hS = dM
	ah = aC
	bP = dM
	g = hR
	G = a4
	bQ = dM
	I = hR
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = 1
	a5 = bP + hT
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(bK+bP<<(uint(hT)%32)))))
	if a6&64512 != 55296 {
		h = a6
		H = a5
		goto r
	}
	if ab == a5 {
		h = a6
		H = a5
		goto r
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(bK+a5<<1))))
	if hU&64512 != 56320 {
		h = a6
		H = a5
		goto r
	}
	h = a6<<10 + hU - 56613888
	H = bP + 2
r:
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if hV != 0 {
		goto aF
	}
aG:
	if uint32(h) <= 55295 {
		goto aH
	}
	if uint32(h) <= 65535 {
		goto aI
	}
	if 1114111 < uint32(h) {
		bR = 3796
		goto s
	}
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[54]))))
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+mN<<1)+uint32(_consts[55]))))
	bR = h&31 + mO<<2
s:
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[55]))))
	dN = mP & 31
aJ:
	dO = H - 1
	hY = a0 + dO
	if 22 < dN {
		goto aK
	}
	dP = dN
aL:
	*(*uint8)(unsafe.Add(a, uint32(hY))) = uint8(dP)
	ai = dP & 255
	hZ = int32(int64(int32(1)<<(uint(ai)%32)) | int64(hS))
	if 65536 <= uint32(h) {
		goto aM
	}
	j = hZ
aN:
	if hD&2 == 0 {
		aj = bQ
		goto B
	}
	if h&-4 == 8204 {
		goto C
	}
	switch h - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		goto C
	default:
		aj = bQ
	}
B:
	if ai == 0 {
		goto aO
	}
	h2 = ai - 1
	if h2 != 12 {
		goto aP
	}
	h3 = 0
aQ:
	if h3 == 0 {
		goto aR
	}
	if uint32(ai-19) <= 2 {
		goto aS
	}
	h9 = ai - 7
	if h9 != 0 {
		goto aT
	}
	if base.B2i32(h != 13)|base.B2i32(ab <= H) != 0 {
		id = base.B2i32(H < ab)
		goto D
	}
	ic = 1
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(bK+H<<(uint(ic)%32)))))
	if mZ != 10 {
		id = ic
		goto D
	}
	u = j
	v = ah
	s = g
	J = G
	w = I
e:
	if H < ab {
		hS = u
		ah = v
		bP = H
		g = s
		G = J
		bQ = aj
		I = w
		goto aE
	}
	if s < 0 {
		aD = u
		bV = v
		bW = aj
		bX = w
		goto t
	}
	if 125 < uint32(s) {
		goto aU
	}
	il = J
aV:
	im = 125
	if uint32(im) <= uint32(s) {
		goto aW
	}
	d3 = s
aX:
	in = il
	d4 = ae + d3<<2
	io = d3 + 1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if in == 2 {
		goto aZ
	}
	nc = *(*int32)(unsafe.Add(a, uint32(d4)))
	ip = io - 1
	if 0 < ip {
		in = nc
		d4 = d4 - 4
		io = ip
		goto aY
	}
	aD = u
	bV = v
	bW = aj
	bX = w
t:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if nd&4 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = bW
	ng = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(ng+nh<<3-8))) = ab
E:
	if base.B2i32(bV&255 == 1)&dH != 0 {
		goto a1
	}
a2:
	if 254 <= uint32(aB&255) {
		goto a3
	}
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bY <= 0 {
		b1 = aD
		goto F
	}
	iq = bY & 3
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	is = 0
	if 4 <= uint32(bY) {
		goto a5
	}
	iv = is
	iw = aD
a6:
	ix = iq
	iy = iw
	d7 = iv<<3 + ir + 4
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = *(*int32)(unsafe.Add(a, uint32(d7)))
	iz = 1
	nv = *(*int32)(unsafe.Add(a, uint32(nu&iz<<2)+uint32(_consts[56])))
	iA = nv | iy
	iB = ix - iz
	if iB != 0 {
		ix = iB
		iy = iA
		d7 = d7 + 8
		goto a7
	}
	b1 = iA
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bX
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = b1 | int32(uint32(b1&128)>>7)&base.B2i32(nw != 0)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Q
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	nx = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	m.StepsLeft = b - 1
	ny = Fn21586(m, l0+48, l0+24, nx, Q)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	if ny != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
d:
	m.G0 = ae + 1024
	m.StepsLeft = b
	return
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto d
ap:
	cO = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = cO + 2
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(l1+cO))))
	if lf != 0 {
		cO = fE
		goto a9
	}
	n = (fE - 2) >> 1
	goto aq
ar:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fF
	if n == fF {
		goto ba
	}
	m.StepsLeft = b - 1
	e = Fn17080(m, n*7)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if e == 0 {
		goto bb
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cP&1 != 0 {
		goto bc
	}
bd:
	fG = X & 1
	m.StepsLeft = b - 1
	Fn21587(m, l0, l1, n, fG, l4)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lk {
		aZ = e
		goto m
	}
	cQ = e + n<<2
	Y = cQ + n<<1
	if l4 != 0 {
		goto be
	}
bf:
	aO = 0
n:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aP != 0 {
		goto bg
	}
bh:
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	m.StepsLeft = b - 1
	lu = Fn21583(m, l0, cQ, n, 2, l4)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	cR = 0
	if l4 == cR {
		goto c
	}
	lw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lw {
		goto c
	}
	if e == 0 {
		goto bi
	}
	cS = 27
	if l0 == 0 {
		bz = cS
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l0 != bj {
		goto bj
	}
bk:
	m.StepsLeft = b - 1
	Fn21580(m, l0)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lz {
		goto c
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lA <= 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if 0 < fK {
		goto bl
	}
bm:
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if 0 < lB {
		goto bn
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if lK <= 0 {
		goto c
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if gB <= 0 {
		goto c
	}
	Z = 0
	aa = cR
	db = ad
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = af + db*12
	av = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if gC == 0 {
		goto bp
	}
bq:
	dd = av - aa
	if gC == 0 {
		goto br
	}
	if dd <= 0 {
		goto bs
	}
	gP = *(*int32)(unsafe.Add(a, uint32(dc)))
	gQ = gP & 2147483647
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = Z
	dh = dd
	di = gQ
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gP < 0 {
		goto bu
	}
	dj = di
bv:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(lQ+dj<<1))))
	if gR&65532 == 8204 {
		by = aU
		goto G
	}
	switch gR - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		by = aU
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e+aU<<2))) = dj
	by = aU + 1
G:
	gS = 1
	gT = dh - gS
	if gT != 0 {
		aU = by
		dh = gT
		di = di + gS
		goto bt
	}
	ay = by
h:
	gU = db + 1
	if gU != gB {
		Z = ay
		aa = av
		db = gU
		goto bo
	}
c:
	lR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if lR <= 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ls
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aP < hx {
		goto by
	}
	dB = hx
bz:
	if dB != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = lt
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if mp < 2 {
		aZ = e
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 2
	aZ = e
m:
	m.StepsLeft = b - 1
	Fn17082(m, aZ)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 3
	goto d
ba:
	m.StepsLeft = b - 1
	Fn21587(m, l0, l1, 0, X, l4)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh == 0 {
		aZ = ad
		goto m
	}
a:
	m.StepsLeft = b
	return
bb:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	aZ = 0
	goto m
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cP&-4 | 2
	goto bd
be:
	ll = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ll <= 0 {
		goto bC
	}
bD:
	goto bf
bC:
	if l0 == 0 {
		goto H
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi == l0 {
		goto I
	}
	if bi == 0 {
		goto H
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if lm == bi {
		goto I
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 27
	aO = 0
	goto n
I:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aM <= 0 {
		goto bE
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ap == aM {
		goto bF
	}
	fH = l0 + 48
	lo = int32(*(*int8)(unsafe.Add(a, uint32(l0)+68)))
	m.StepsLeft = b - 1
	lp = Fn21586(m, fH, l0+24, lo, aM)
	a = m.M
	b = m.StepsLeft
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if lp != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	aO = 0
	goto n
bF:
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aO = ln
	goto n
bG:
	aN = *(*int32)(unsafe.Add(a, uint32(fH)))
	if ap <= 0 {
		goto J
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if base.B2i32(ap == 0)|base.B2i32(aN == fI) != 0 {
		goto J
	}
	base.MemoryCopy(m, aN, fI, ap)
J:
	fJ = aM - ap
	if fJ != 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aM
	aO = aN
	goto n
bH:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	base.MemoryFill(m, ap+aN, lr, fJ)
	goto bI
bg:
	base.MemoryCopy(m, Y, aO, aP)
	goto bh
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bz
	goto c
bi:
	bz = 1
	goto o
bj:
	if bj == 0 {
		bz = cS
		goto o
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bj)))
	if lx != bj {
		bz = cS
		goto o
	}
	goto bk
bl:
	bk = af
	T = cR
	bl = e
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 0 <= bm {
		goto bK
	}
	cY = bl
	cZ = aq + bm&2147483647 + (T ^ -1)
	fX = T
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	fY = 1
	fZ = cY + 4
	f0 = fX + fY
	if f0 < aq {
		cY = fZ
		cZ = cZ - fY
		fX = f0
		goto bL
	}
	f1 = T + 1
	if f1 < aq {
		goto bM
	}
	f2 = f1
bN:
	c0 = fZ
	c1 = f2
K:
	f3 = bk + 12
	if uint32(f3) < uint32(af+fK*12) {
		bk = f3
		T = c1
		bl = c0
		goto bJ
	}
	goto bm
bK:
	fL = T + 1
	if fL < aq {
		goto bO
	}
	ar = fL
bP:
	cT = (ar - T) & 7
	if cT == 0 {
		goto bQ
	}
	cU = bl
	cV = bm
	fM = cT
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	fN = cU + 4
	fO = 1
	fP = cV + fO
	fQ = fM - fO
	if fQ != 0 {
		cU = fN
		cV = fP
		fM = fQ
		goto bR
	}
	fR = T + cT
	cW = fN
	fS = fP
bS:
	if 4294967288 < uint32(T-ar) {
		c0 = cW
		c1 = ar
		goto K
	}
	O = cW
	P = fS
	fT = ar - fR
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	*(*int32)(unsafe.Add(a, uint32(O+28))) = P + 7
	*(*int32)(unsafe.Add(a, uint32(O+24))) = P + 6
	*(*int32)(unsafe.Add(a, uint32(O+20))) = P + 5
	fU = 4
	*(*int32)(unsafe.Add(a, uint32(O+16))) = P + fU
	*(*int32)(unsafe.Add(a, uint32(O+12))) = P + 3
	cX = 8
	*(*int32)(unsafe.Add(a, uint32(O+cX))) = P + 2
	*(*int32)(unsafe.Add(a, uint32(O+fU))) = P + 1
	fV = O + 32
	fW = fT - cX
	if fW != 0 {
		O = fV
		P = P + cX
		fT = fW
		goto bT
	}
	c0 = fV
	c1 = ar
	goto K
bO:
	ar = aq
	goto bP
bQ:
	fR = T
	cW = bl
	fS = bm
	goto bS
bM:
	f2 = aq
	goto bN
bn:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if aQ <= 0 {
		goto c
	}
	bn = 0
	if aQ != 1 {
		goto bU
	}
	ga = bn
	gb = bn
bV:
	gc = *(*int32)(unsafe.Add(a, uint32(af+gb*12)+8))
	gd = 0
	c4 = ga + base.B2i32(gc&5 != gd) + base.B2i32(gc&10 != gd)
bW:
	if c4 <= 0 {
		goto c
	}
	ge = e - 16
	gf = e - 4
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c5 = c4
	aR = aQ
	c6 = lC
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = aR - 1
	gh = af + gg*12
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	if gi&10 != 0 {
		goto bY
	}
	bq = c5
	aS = c6
bZ:
	lD = base.B2i32(uint32(aR) < 2)
	if lD == 0 {
		goto b0
	}
	aT = 0
b1:
	as = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	if base.B2i32(bq == 0)|base.B2i32(as <= aT) != 0 {
		bu = aS
		goto L
	}
	br = (as - aT) & 3
	if br == 0 {
		goto b2
	}
	gl = 2
	c7 = gf + as<<(uint(gl)%32)
	c8 = gf + aS<<(uint(gl)%32)
	gm = br
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = lF
	gn = 4
	gp = gm - 1
	if gp != 0 {
		c7 = c7 - gn
		c8 = c8 - gn
		gm = gp
		goto b3
	}
	c9 = as - br
	bs = aS - br
b4:
	if 4294967292 < uint32(aT-as) {
		bu = bs
		goto L
	}
	gq = 2
	at = ge + bs<<(uint(gq)%32)
	gr = c9
	gs = bs
	au = ge + c9<<(uint(gq)%32)
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = 12
	lG = *(*int32)(unsafe.Add(a, uint32(au+gt)))
	*(*int32)(unsafe.Add(a, uint32(at+gt))) = lG
	gu = 8
	lH = *(*int32)(unsafe.Add(a, uint32(au+gu)))
	*(*int32)(unsafe.Add(a, uint32(at+gu))) = lH
	bt = 4
	lI = *(*int32)(unsafe.Add(a, uint32(au+bt)))
	*(*int32)(unsafe.Add(a, uint32(at+bt))) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = lJ
	gv = 16
	gw = gs - bt
	gx = gr - bt
	if aT < gx {
		at = at - gv
		gr = gx
		gs = gw
		au = au - gv
		goto b5
	}
	bu = gw
L:
	if gi&5 != 0 {
		goto b6
	}
	da = bq
	gA = bu
b7:
	if uint32(aR) < 2 {
		goto c
	}
	if 0 < da {
		c5 = da
		aR = gg
		c6 = gA
		goto bX
	}
	goto c
bU:
	f4 = bn
	bo = af + 20
	f5 = bn
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bo-12)))
	f7 = 5
	bp = 0
	f8 = 10
	f9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	c2 = f4 + base.B2i32(f6&f7 != bp) + base.B2i32(f6&f8 != bp) + base.B2i32(f9&f7 != bp) + base.B2i32(f9&f8 != bp)
	c3 = f5 + 2
	if aQ&2147483646 != c3 {
		f4 = c2
		bo = bo + 24
		f5 = c3
		goto b8
	}
	if aQ&1 == 0 {
		c4 = c2
		goto bW
	}
	ga = c2
	gb = c3
	goto bV
bY:
	gj = 1
	gk = c6 - gj
	*(*int32)(unsafe.Add(a, uint32(e+gk<<2))) = -1
	bq = c5 - gj
	aS = gk
	goto bZ
b0:
	lE = *(*int32)(unsafe.Add(a, uint32(af+aR*12-20)))
	aT = lE
	goto b1
b2:
	c9 = as
	bs = aS
	goto b4
b6:
	gy = 1
	gz = bu - gy
	*(*int32)(unsafe.Add(a, uint32(e+gz<<2))) = -1
	da = bq - gy
	gA = gz
	goto b7
bp:
	if Z == aa {
		ay = av
		goto h
	}
	goto bq
br:
	if av <= aa {
		goto b9
	}
	bv = dd & 3
	if bv == 0 {
		goto ca
	}
	gD = 2
	de = e + aa<<(uint(gD)%32)
	df = e + Z<<(uint(gD)%32)
	gE = bv
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lL = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = lL
	gF = 4
	gG = gE - 1
	if gG != 0 {
		de = de + gF
		df = df + gF
		gE = gG
		goto cb
	}
	bw = Z + bv
	dg = aa + bv
cc:
	if 4294967292 < uint32(aa-av) {
		ay = bw
		goto h
	}
	gH = 2
	gI = bw
	aw = e + bw<<(uint(gH)%32)
	ax = e + dg<<(uint(gH)%32)
	gJ = av - dg
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = lM
	bx = 4
	lN = *(*int32)(unsafe.Add(a, uint32(ax+bx)))
	*(*int32)(unsafe.Add(a, uint32(aw+bx))) = lN
	gK = 8
	lO = *(*int32)(unsafe.Add(a, uint32(ax+gK)))
	*(*int32)(unsafe.Add(a, uint32(aw+gK))) = lO
	gL = 12
	lP = *(*int32)(unsafe.Add(a, uint32(ax+gL)))
	*(*int32)(unsafe.Add(a, uint32(aw+gL))) = lP
	gM = 16
	gN = gI + bx
	gO = gJ - bx
	if gO != 0 {
		gI = gN
		aw = aw + gM
		ax = ax + gM
		gJ = gO
		goto cd
	}
	ay = gN
	goto h
b9:
	ay = Z
	goto h
ca:
	bw = Z
	dg = aa
	goto cc
bs:
	ay = Z
	goto h
bu:
	dj = dh + (gQ - 1)
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cP
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(gV)
	m.StepsLeft = b - 1
	Fn21587(m, l0, cQ, lu, base.B2i32(fG == gV), l4)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(lS)
	m.StepsLeft = b - 1
	Fn21580(m, l0)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < lV {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if aV <= 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dk = 0
	gW = ad
	dl = ad
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = bA + dl*12
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	gZ = gY - gW
	if 2 <= gZ {
		goto cf
	}
	az = dk
cg:
	g7 = dl + 1
	if g7 != aV {
		dk = az
		gW = gY
		dl = g7
		goto ce
	}
	if az == 0 {
		goto ch
	}
	g8 = l0 + 60
	lZ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	m.StepsLeft = b - 1
	l5 = Fn21586(m, g8, l0+36, lZ, (az+aV)*12)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 == 0 {
		goto u
	}
	if aV == 1 {
		goto ci
	}
cj:
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = ha
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = l8 + az
	hb = az
	aW = ha
ck:
	aX = hb
	bB = aV
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = bB - 1
	if bC == 0 {
		goto cm
	}
	hc = 12
	ma = *(*int32)(unsafe.Add(a, uint32(aW+bC*hc)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(aW+bB*hc-20)))
	dr = ma - mb
cn:
	r = aW + bC*12
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	bD = aA & 2147483647
	hd = int32(uint32(aA) >> 31)
	if dr <= 1 {
		goto co
	}
	hf = bD + dr - 1
	me = base.B2i32(0 <= aA)
	if 0 <= aA {
		goto cp
	}
	ds = hf
cq:
	if 0 <= aA {
		goto cr
	}
	bE = bD
cs:
	hg = bE << 2
	if 0 <= aA {
		goto ct
	}
	dt = 1
cu:
	hh = dt << 2
	bF = aX
	bG = e
	du = bE
	bH = bE
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = du + dt
	bI = *(*int32)(unsafe.Add(a, uint32(bG+hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(bG+(hg+hh))))
	hj = bI - hi
	hk = hj >> 31
	if hj^hk-hk == 1 {
		goto cw
	}
cx:
	hl = *(*int32)(unsafe.Add(a, uint32(e+bH<<2)))
	if hl < bI {
		goto cy
	}
	dw = bI
cz:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(Y+dw))))
	dx = r + bF*12
	hm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = hm
	mi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hn = mi & 10
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = hn
	ho = du - bH
	hp = 31
	hq = ho >> (uint(hp) % 32)
	hr = -1
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = hm + (ho ^ hq - hq ^ hr)
	*(*int32)(unsafe.Add(a, uint32(dx))) = (hd^mh)<<(uint(hp)%32) | dw
	mj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = mj & (hn ^ hr)
	aY = bF - 1
	dy = dv
cA:
	if dv != ds {
		bF = aY
		bG = bG + hh
		du = dv
		bH = dy
		goto cv
	}
	if aY != 0 {
		goto cB
	}
cC:
	ht = 2
	hu = *(*int32)(unsafe.Add(a, uint32(e+dy<<(uint(ht)%32))))
	hv = *(*int32)(unsafe.Add(a, uint32(e+ds<<(uint(ht)%32))))
	if hu < hv {
		goto cD
	}
	hw = hv
cE:
	dz = aY
	dA = hw
cF:
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(dA+Y))))
	*(*int32)(unsafe.Add(a, uint32(r+dz*12))) = (hd^ml)<<31 | dA
	if 1 < bB {
		aX = dz
		bB = bC
		goto cl
	}
u:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	mn = mm ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(mn)
	goto bx
cf:
	g0 = *(*int32)(unsafe.Add(a, uint32(gX)))
	g1 = g0 << 2
	g2 = g0 & 2147483647
	lW = *(*int32)(unsafe.Add(a, uint32(g1+e)))
	g3 = g2 + 1
	dm = dk
	dn = lW
	do = e + 4 + g1
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	g4 = dp - dn
	g5 = g4 >> 31
	if g4^g5-g5 == 1 {
		goto cH
	}
cI:
	dq = dm + 1
cJ:
	g6 = g3 + 1
	if g6 < gZ+g2 {
		g3 = g6
		dm = dq
		dn = dp
		do = do + 4
		goto cG
	}
	az = dq
	goto cg
cH:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(dp+Y))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(dn+Y))))
	if lX == lY {
		dq = dm
		goto cJ
	}
	goto cI
ch:
	hb = 0
	aW = bA
	goto ck
ci:
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	l7 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	*(*int32)(unsafe.Add(a, uint32(g9)+8)) = l7
	qh = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(g9))) = qh
	goto cj
cm:
	l9 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	dr = l9
	goto cn
co:
	if aX != 0 {
		goto cK
	}
cL:
	md = *(*int32)(unsafe.Add(a, uint32(e+bD<<2)))
	dz = aX
	dA = md
	goto cF
cK:
	he = r + aX*12
	mc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(he)+8)) = mc
	qi = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(he))) = qi
	goto cL
cp:
	ds = bD
	goto cq
cr:
	bE = hf
	goto cs
ct:
	dt = -1
	goto cu
cw:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(bI+Y))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(Y+hi))))
	if mf == mg {
		aY = bF
		dy = bH
		goto cA
	}
	goto cx
cy:
	dw = hl
	goto cz
cB:
	hs = r + aY*12
	mk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(hs)+8)) = mk
	qj = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(hs))) = qj
	goto cC
cD:
	hw = hu
	goto cE
by:
	dB = aP
	goto bz
bA:
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	base.MemoryCopy(m, mo, Y, dB)
	goto bB
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto d
cM:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0
	goto d
as:
	if 254 <= uint32(X) {
		goto cN
	}
cO:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bJ
	ms = *(*int32)(unsafe.Add(a, uint32(dD<<2)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ms
	goto M
cN:
	mr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+94)) = uint8(mr)
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(dD)
	goto cO
at:
	hA = hz
	goto au
av:
	if hB == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	dF = Fn17080(m, n)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dF
	if dF != 0 {
		hC = dF
		goto ax
	}
	goto k
ay:
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dH = base.B2i32(uint32(mz-5) < 2)
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = ag
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if dJ <= 0 {
		aC = ag
		a4 = dI
		goto l
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bL = ad
	dK = 10
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = 1
	a1 = bL + hH
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(hG+bL<<(uint(hH)%32)))))
	if a2&64512 != 55296 {
		q = a2
		a3 = a1
		goto v
	}
	if a1 == dJ {
		q = a2
		a3 = a1
		goto v
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(hG+a1<<1))))
	if hI&64512 != 56320 {
		q = a2
		a3 = a1
		goto v
	}
	q = a2<<10 + hI - 56613888
	a3 = bL + 2
v:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if hJ != 0 {
		goto cQ
	}
cR:
	if uint32(q) <= 55295 {
		goto cS
	}
	if uint32(q) <= 65535 {
		goto cT
	}
	if 1114111 < uint32(q) {
		bM = 3796
		goto w
	}
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>10)&4194302)+uint32(_consts[54]))))
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&126+mE<<1)+uint32(_consts[55]))))
	bM = q&31 + mF<<2
w:
	mG = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<1)+uint32(_consts[55]))))
	dL = mG & 31
cU:
	if 22 < dL {
		goto cV
	}
	bN = dL
cW:
	if dK&255 == 10 {
		goto cX
	}
	if bN&255 == 7 {
		goto cY
	}
	hN = dK
cZ:
	bO = hN
N:
	if a3 < dJ {
		bL = a3
		dK = bO
		goto cP
	}
	switch bO & 255 {
	case 0:
		goto c0
	default:
	case 10:
		aC = ag
		a4 = dI
		goto l
	}
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(mI)+4)) = 1
	aC = ag
	a4 = 0
	goto l
cQ:
	mA = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	hK = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, mA, q)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if hK != 23 {
		dL = hK
		goto cU
	}
	goto cR
cS:
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454)+uint32(_consts[55]))))
	bM = q&31 + mC<<2
	goto w
cT:
	if uint32(q) < 56320 {
		goto c1
	}
	hL = 0
c2:
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(q)>>4)&268435454+hL)+uint32(_consts[55]))))
	bM = q&31 + mD<<2
	goto w
c1:
	hL = 640
	goto c2
cV:
	bN = 10
	goto cW
cX:
	hM = bN & 255
	if base.B2i32(13 < uint32(hM))|base.B2i32(int32(1)<<(uint(hM)%32)&8195 == 0) != 0 {
		bO = 10
		goto N
	}
	bO = bN
	goto N
cY:
	hN = 10
	goto cZ
c0:
	hO = 0
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(mH)+4)) = hO
	aC = ag
	a4 = hO
	goto l
aD:
	hP = 0
	aD = hP
	bV = aC
	bW = hP
	bX = -1
	goto t
aF:
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	m.StepsLeft = b - 1
	hW = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, mJ, h)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if hW != 23 {
		dN = hW
		goto aJ
	}
	goto aG
aH:
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[55]))))
	bR = h&31 + mL<<2
	goto s
aI:
	if uint32(h) < 56320 {
		goto c3
	}
	hX = 0
c4:
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+hX)+uint32(_consts[55]))))
	bR = h&31 + mM<<2
	goto s
c3:
	hX = 640
	goto c4
aK:
	dP = 10
	goto aL
aM:
	mQ = 18
	*(*uint8)(unsafe.Add(a, uint32(H+a0-2))) = uint8(mQ)
	j = hZ | 262144
	goto aN
C:
	aj = bQ + 1
	goto B
aO:
	dQ = 0
	switch G - 1 {
	case 0:
		goto c5
	case 1:
	default:
		u = j
		v = dQ
		s = g
		J = G
		w = I
		goto e
	}
	if g < 126 {
		goto c6
	}
	h1 = j
c7:
	u = h1
	v = dQ
	s = g
	J = 3
	w = I
	goto e
c5:
	h0 = 0
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(mR+mS<<3-4))) = h0
	u = j
	v = dQ
	s = g
	J = h0
	w = I
	goto e
c6:
	h1 = j | 1048576
	goto c7
aP:
	h3 = h2
	goto aQ
aR:
	switch G - 1 {
	case 0:
		goto c8
	case 1:
		goto c9
	default:
		bS = j
		bT = G
	}
x:
	if ai == 13 {
		goto da
	}
	h5 = I
db:
	u = bS
	v = 1
	s = g
	J = bT
	w = h5
	goto e
c9:
	h4 = 3
	if 125 < g {
		bS = j
		bT = h4
		goto x
	}
	mV = *(*int32)(unsafe.Add(a, uint32(ae+512+g<<2)))
	mW = 21
	*(*uint8)(unsafe.Add(a, uint32(a0+mV))) = uint8(mW)
	bS = j | 2097152
	bT = h4
	goto x
c8:
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(mT+mU<<3-4))) = 1
	bS = j
	bT = 0
	goto x
da:
	h5 = dO
	goto db
y:
	u = d0
	v = ah
	s = d1
	J = d2
	w = I
	goto e
aS:
	h6 = g + 1
	if g <= 124 {
		goto dc
	}
dd:
	if ai == 19 {
		goto de
	}
	h8 = 3
df:
	d0 = j
	d1 = h6
	d2 = h8
	goto y
dc:
	h7 = h6 << 2
	*(*int32)(unsafe.Add(a, uint32(ae+h7))) = G
	*(*int32)(unsafe.Add(a, uint32(ae+512+h7))) = dO
	goto dd
de:
	mX = 20
	*(*uint8)(unsafe.Add(a, uint32(hY))) = uint8(mX)
	h8 = 2
	goto df
aT:
	if h9 != 15 {
		u = j
		v = ah
		s = g
		J = G
		w = I
		goto e
	}
	if g < 126 {
		goto dg
	}
	ia = j
dh:
	if G == 2 {
		goto di
	}
	dR = j
dj:
	if g < 0 {
		d0 = dR
		d1 = g
		d2 = G
		goto y
	}
	if g <= 125 {
		goto dk
	}
	ib = G
dl:
	d0 = dR
	d1 = g - 1
	d2 = ib
	goto y
dg:
	ia = j | 1048576
	goto dh
di:
	dR = ia
	goto dj
dk:
	mY = *(*int32)(unsafe.Add(a, uint32(ae+g<<2)))
	ib = mY
	goto dl
D:
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ig = ie + dS<<3
	*(*int32)(unsafe.Add(a, uint32(ig-8))) = H
	if base.B2i32(ah&255 == 1)&dH != 0 {
		goto dm
	}
dn:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if m0&4 != 0 {
		goto do
	}
dp:
	if id == 0 {
		u = j
		v = ah
		s = g
		J = G
		w = I
		goto e
	}
	ih = dS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ih
	if ie == hQ {
		goto dq
	}
	bU = ih << 4
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if dX == 0 {
		goto dr
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bU <= m5 {
		ik = dX
		goto ds
	}
	m.StepsLeft = b - 1
	dZ = Fn17081(m, dX, bU)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if dZ == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dZ
	ij = dZ
dt:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bU
	ik = ij
ds:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ik
O:
	if 254 <= uint32(aB&255) {
		goto du
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	na = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	*(*int32)(unsafe.Add(a, uint32(m9+na<<3-4))) = nb
	u = j
	v = ah
	s = -1
	J = 0
	w = I
	goto e
dm:
	*(*int32)(unsafe.Add(a, uint32(ig-4))) = 1
	goto dn
do:
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = H
	goto dp
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto d
dq:
	if dS < 10 {
		goto O
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if dT == 0 {
		goto dv
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 159 < m2 {
		dW = dT
		goto dw
	}
	m.StepsLeft = b - 1
	dV = Fn17081(m, dT, 160)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if dV == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dV
	ii = dV
dx:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 160
	dW = ii
dw:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = dW
	base.MemoryCopy(m, dW, hQ, int32(80))
	goto O
dv:
	m.StepsLeft = b - 1
	dU = Fn17080(m, 160)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dU
	if dU != 0 {
		ii = dU
		goto dx
	}
	goto p
dr:
	m.StepsLeft = b - 1
	dY = Fn17080(m, bU)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dY
	if dY != 0 {
		ij = dY
		goto dt
	}
	goto p
du:
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(m7+m8<<3-4))) = ag
	u = j
	v = ag
	s = -1
	J = 1
	w = I
	goto e
aU:
	il = 2
	goto aV
aW:
	d3 = im
	goto aX
aZ:
	aD = u | 1048576
	bV = v
	bW = aj
	bX = w
	goto t
a0:
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ab <= ne {
		goto E
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = nf - 1
	goto E
a1:
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(ni+nj<<3-4))) = 1
	goto a2
a3:
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+93)) = uint8(nl)
	goto a4
a5:
	it = is
	iu = aD
	aE = ir + 28
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nm = *(*int32)(unsafe.Add(a, uint32(aE)))
	bZ = 1
	b0 = 2
	nn = *(*int32)(unsafe.Add(a, uint32(nm&bZ<<(uint(b0)%32))+uint32(_consts[56])))
	no = *(*int32)(unsafe.Add(a, uint32(aE-8)))
	np = *(*int32)(unsafe.Add(a, uint32(no&bZ<<(uint(b0)%32))+uint32(_consts[56])))
	nq = *(*int32)(unsafe.Add(a, uint32(aE-16)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq&bZ<<(uint(b0)%32))+uint32(_consts[56])))
	ns = *(*int32)(unsafe.Add(a, uint32(aE-24)))
	nt = *(*int32)(unsafe.Add(a, uint32(ns&bZ<<(uint(b0)%32))+uint32(_consts[56])))
	d5 = nn | (np | (nr | (nt | iu)))
	d6 = it + 4
	if bY&2147483644 != d6 {
		it = d6
		iu = d5
		aE = aE + 32
		goto dy
	}
	if iq == 0 {
		b1 = d5
		goto F
	}
	iv = d6
	iw = d5
	goto a6
dz:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if j9 <= 5 {
		goto dA
	}
	ka = l0 - -64
	kb = j9 << 4
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o8 < kb {
		goto dB
	}
dC:
	pb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = pb
dD:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = kc
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = N
	switch N {
	case 0:
		goto dE
	case 1:
		goto dF
	default:
	}
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch pc {
	case 0:
		goto dG
	case 1:
		goto dH
	case 2:
		goto dI
	default:
	case 4:
		goto dJ
	case 5:
		goto dK
	case 6:
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = nA
	U = 0
	nB = m.G0
	c = nB - 2800
	m.G0 = c
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if nC != 0 {
		goto dM
	}
dN:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	b5 = nE
dO:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = aF
	nH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(a7&2154498 == aF)&(base.B2i32(a7&32 == aF)|base.B2i32(a7&6103000 == aF))|base.B2i32(aF < nH) != 0 {
		N = aF
		goto f
	}
	if a7&26220581 == 0 {
		goto dP
	}
	iG = 2
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if iG <= nI {
		goto dQ
	}
	if a7&7985152 == 0 {
		goto dR
	}
	L = c + 268
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(L)+500)) = ce
	*(*int32)(unsafe.Add(a, uint32(L)+492)) = ce
	*(*int32)(unsafe.Add(a, uint32(L))) = l0
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if i9 != 0 {
		goto dS
	}
dT:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	jd = n8
dU:
	*(*uint8)(unsafe.Add(a, uint32(L)+504)) = uint8(jd)
	if i9 != 0 {
		goto dV
	}
dW:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	jh = oc
dX:
	*(*int32)(unsafe.Add(a, uint32(L)+496)) = 0
	ez = jh & 1
	*(*int32)(unsafe.Add(a, uint32(L)+508)) = ez
	*(*uint8)(unsafe.Add(a, uint32(L)+505)) = uint8(ez)
	*(*uint8)(unsafe.Add(a, uint32(L)+506)) = uint8(ez)
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if ji != 0 {
		goto dY
	}
	jj = c + 272
	jk = 20
dZ:
	*(*int32)(unsafe.Add(a, uint32(L)+488)) = jk
	*(*int32)(unsafe.Add(a, uint32(L)+484)) = jj
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	oh = base.B2i32(jl == 1) | base.B2i32(jl == 6)
	*(*uint8)(unsafe.Add(a, uint32(L)+2528)) = uint8(oh)
	oi = b5 & 255
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(oi)
	if b6 <= 0 {
		an = U
		goto P
	}
	cj = c + 764
	jm = 0
	d = b5
	k = jm
	f = b5
	i = U
	o = U
	S = U
	x = U
	l = jm
	t = U
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = k + iF
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	switch ba - 7 {
	case 0:
		goto d1
	default:
	case 4, 5, 7, 8:
		goto d2
	case 9:
		goto d3
	case 11:
		goto d4
	case 13, 14:
		goto d5
	case 15:
		goto d6
	}
	jX = 127
	jY = d & jX
	jZ = f & jX
	if jY != jZ {
		goto d7
	}
	j2 = S
d8:
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(d)
	m.StepsLeft = b - 1
	o1 = Fn21591(m, c+268, k)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	if o1 == 0 {
		goto d9
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	j3 = int32(int64(int32(1)<<(uint(o3)%32)) | int64(j2))
	j4 = t
ea:
	y = d
	z = d
	A = i
	B = o
	p = j3
	C = x
	D = l
	E = j4
b:
	j5 = k + 1
	if j5 != b6 {
		d = y
		k = j5
		f = z
		i = A
		o = B
		S = p
		x = C
		l = D
		t = E
		goto d0
	}
	if p&8380376 == 0 {
		an = p
		goto P
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4&1<<2)+uint32(_consts[56])))
	an = o5 | p
P:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	j6 = 0
	j7 = an | int32(uint32(an&128)>>7)&base.B2i32(o6 != j6)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = j7
	if an&2154498 == j6 {
		goto eb
	}
ec:
	if j7&26220581 != 0 {
		goto ed
	}
	j8 = 1
ee:
	N = j8
f:
	m.G0 = c + 2800
	o7 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o7 <= 0 {
		goto dz
	}
	goto d
ef:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if b3 <= 0 {
		b4 = U
		goto Q
	}
	d9 = U
	ea = d8
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 0 < nF {
		b4 = d9
		goto Q
	}
	iC = d9 + 1
	if b3 != iC {
		d9 = iC
		ea = ea + 8
		goto eg
	}
	b4 = b3
Q:
	iD = b3 - 1
	if b4 < iD {
		goto eh
	}
	iE = iD
ei:
	nG = *(*int32)(unsafe.Add(a, uint32(d8+iE<<3)+4))
	b5 = nG
	goto dO
dM:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nD = *(*int32)(unsafe.Add(a, uint32(d8)))
	if nD <= 0 {
		goto ef
	}
	goto dN
eh:
	iE = b4
	goto ei
dP:
	N = 1
	goto f
dQ:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if iH <= 0 {
		N = iG
		goto f
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ec = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 0 < ec {
		goto ej
	}
	ed = iH
ek:
	ee = 2
	if ed < ee {
		N = ee
		goto f
	}
	iJ = 1
	ef = 12
	iK = ed
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	eg = nL + ef
	iL = *(*int32)(unsafe.Add(a, uint32(eg-4)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg-12)))
	if eh < iL {
		goto em
	}
	ei = iK
en:
	iN = iJ + 1
	if iN < ei {
		iJ = iN
		ef = ef + 8
		iK = ei
		goto el
	}
	N = ee
	goto f
ej:
	if ec != 0 {
		goto eo
	}
ep:
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ed = nK
	goto ek
eo:
	nJ = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	base.MemoryFill(m, R, nJ, ec)
	goto ep
em:
	iM = iL - eh
	if iM != 0 {
		goto eq
	}
er:
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	ei = nN
	goto en
eq:
	nM = *(*int32)(unsafe.Add(a, uint32(eg)))
	base.MemoryFill(m, eh+R, nM, iM)
	goto er
dR:
	K = c + 268
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+500)) = b7
	*(*int32)(unsafe.Add(a, uint32(K)+492)) = b7
	*(*int32)(unsafe.Add(a, uint32(K))) = l0
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if iO != 0 {
		goto es
	}
et:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	iS = nP
eu:
	*(*uint8)(unsafe.Add(a, uint32(K)+504)) = uint8(iS)
	if iO != 0 {
		goto ev
	}
ew:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	iW = nT
ex:
	*(*int32)(unsafe.Add(a, uint32(K)+496)) = 0
	ep = iW & 1
	*(*int32)(unsafe.Add(a, uint32(K)+508)) = ep
	*(*uint8)(unsafe.Add(a, uint32(K)+505)) = uint8(ep)
	*(*uint8)(unsafe.Add(a, uint32(K)+506)) = uint8(ep)
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if iX != 0 {
		goto ey
	}
	iY = c + 272
	iZ = 20
ez:
	*(*int32)(unsafe.Add(a, uint32(K)+488)) = iZ
	*(*int32)(unsafe.Add(a, uint32(K)+484)) = iY
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	nY = base.B2i32(i0 == 1) | base.B2i32(i0 == 6)
	*(*uint8)(unsafe.Add(a, uint32(K)+2528)) = uint8(nY)
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 0 < i1 {
		goto eA
	}
eB:
	N = 2
	goto f
eC:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if b8 <= 0 {
		b9 = b7
		goto R
	}
	ek = b7
	el = ej
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 0 < nQ {
		b9 = ek
		goto R
	}
	iP = ek + 1
	if b8 != iP {
		ek = iP
		el = el + 8
		goto eD
	}
	b9 = b8
R:
	iQ = b8 - 1
	if b9 < iQ {
		goto eE
	}
	iR = iQ
eF:
	nR = *(*int32)(unsafe.Add(a, uint32(ej+iR<<3)+4))
	iS = nR
	goto eu
es:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nO = *(*int32)(unsafe.Add(a, uint32(ej)))
	if nO <= 0 {
		goto eC
	}
	goto et
eE:
	iR = b9
	goto eF
eG:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ca <= 0 {
		goto eH
	}
	en = 0
	eo = em
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 0 < nU {
		cb = en
		goto S
	}
	iT = en + 1
	if ca != iT {
		en = iT
		eo = eo + 8
		goto eI
	}
	cb = ca
S:
	iU = ca - 1
	if cb < iU {
		goto eJ
	}
	iV = iU
eK:
	nV = *(*int32)(unsafe.Add(a, uint32(em+iV<<3)+4))
	iW = nV
	goto ex
ev:
	em = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	nS = *(*int32)(unsafe.Add(a, uint32(em)))
	if nS <= 0 {
		goto eG
	}
	goto ew
eH:
	cb = 0
	goto S
eJ:
	iV = cb
	goto eK
ey:
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	nX = base.I32_div_u_s(nW, int32(24))
	iY = iX
	iZ = nX
	goto ez
eA:
	i2 = i1
	a8 = U
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if a8 != 0 {
		goto eM
	}
	cc = 0
eN:
	i4 = i3 + a8<<3
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	if cc < i5 {
		goto eO
	}
	es = i2
eP:
	i8 = a8 + 1
	if i8 < es {
		i2 = es
		a8 = i8
		goto eL
	}
	goto eB
eM:
	nZ = *(*int32)(unsafe.Add(a, uint32(i3+a8<<3-8)))
	cc = nZ
	goto eN
eO:
	eq = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	i6 = 1
	er = eq & i6
	cd = eb + cc<<(uint(i6)%32)
	aG = cc
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(aG+R))) = uint8(eq)
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+iF))))
	switch n0 - 7 {
	case 0:
		goto eR
	default:
	case 11:
		goto i
	}
	m.StepsLeft = b - 1
	n4 = Fn21591(m, c+268, aG)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if n4 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	N = 0
	goto f
eS:
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	es = n6
	goto eP
i:
	i7 = aG + 1
	if i5 != i7 {
		cd = cd + 2
		aG = i7
		goto eQ
	}
	goto eS
eR:
	if b6 <= aG+1 {
		goto i
	}
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if n1 == 13 {
		goto eT
	}
eU:
	*(*uint8)(unsafe.Add(a, uint32(c)+774)) = uint8(er)
	*(*uint8)(unsafe.Add(a, uint32(c)+772)) = uint8(eq)
	n3 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+770)) = uint16(n3)
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = er
	*(*uint8)(unsafe.Add(a, uint32(c)+773)) = uint8(er)
	goto i
eT:
	n2 = int32(*(*uint16)(unsafe.Add(a, uint32(cd+2))))
	if n2 == 10 {
		goto i
	}
	goto eU
eV:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cf <= 0 {
		cg = ce
		goto T
	}
	eu = ce
	ev = et
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 0 < n9 {
		cg = eu
		goto T
	}
	ja = eu + 1
	if cf != ja {
		eu = ja
		ev = ev + 8
		goto eW
	}
	cg = cf
T:
	jb = cf - 1
	if cg < jb {
		goto eX
	}
	jc = jb
eY:
	oa = *(*int32)(unsafe.Add(a, uint32(et+jc<<3)+4))
	jd = oa
	goto dU
dS:
	et = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	n7 = *(*int32)(unsafe.Add(a, uint32(et)))
	if n7 <= 0 {
		goto eV
	}
	goto dT
eX:
	jc = cg
	goto eY
eZ:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ch <= 0 {
		goto e0
	}
	ex = 0
	ey = ew
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	od = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 0 < od {
		ci = ex
		goto U
	}
	je = ex + 1
	if ch != je {
		ex = je
		ey = ey + 8
		goto e1
	}
	ci = ch
U:
	jf = ch - 1
	if ci < jf {
		goto e2
	}
	jg = jf
e3:
	oe = *(*int32)(unsafe.Add(a, uint32(ew+jg<<3)+4))
	jh = oe
	goto dX
dV:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ob = *(*int32)(unsafe.Add(a, uint32(ew)))
	if ob <= 0 {
		goto eZ
	}
	goto dW
e0:
	ci = 0
	goto U
e2:
	jg = ci
	goto e3
dY:
	of = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	og = base.I32_div_u_s(of, int32(24))
	jj = ji
	jk = og
	goto dZ
d4:
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(f)
	y = d
	z = f
	A = i
	B = o
	p = S | 262144
	C = x
	D = l
	E = t
	goto b
d1:
	eM = S | 128
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if oI != 0 {
		goto e4
	}
e5:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	jT = oK
e6:
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(jT)
	cs = k + 1
	if b6 <= cs {
		goto e7
	}
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(eb+k<<1))))
	if oN != 13 {
		goto V
	}
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(eb+cs<<1))))
	if oO != 10 {
		goto V
	}
	y = d
	z = f
	A = i
	B = o
	p = eM
	C = x
	D = l
	E = t
	goto b
d6:
	if (d^f)&127 != 0 {
		goto e8
	}
	cn = S
e9:
	if t != 0 {
		goto fa
	}
	if o != 0 {
		goto fb
	}
	oF = 9
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(oF)
	jO = 0
	eH = i
	eI = jO
	eJ = cn
	eK = x
	co = l
	eL = jO
W:
	jP = 1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c+co<<(uint(jP)%32)))))
	oG = cp & 127
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(oG)
	oH = *(*int32)(unsafe.Add(a, uint32(cp&jP<<2)+uint32(_consts[56])))
	y = cp
	z = cp
	A = eH
	B = eI
	p = eJ | oH | 1024
	C = eK
	D = co
	E = eL
	goto b
d5:
	jy = 127
	cm = d & jy
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(cm)
	om = *(*int32)(unsafe.Add(a, uint32(d&1<<2)+uint32(_consts[56])))
	jz = S | om
	jA = f & jy
	if jA == cm {
		goto fc
	}
	on = *(*int32)(unsafe.Add(a, uint32(c)+268))
	oo = *(*int32)(unsafe.Add(a, uint32(on)+72))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(oo+i))))
	if int32(1)<<(uint(op)%32)&7864320 == 0 {
		goto fd
	}
fe:
	eC = jz | -2147482624
ff:
	jC = 1
	if ba == 20 {
		goto fg
	}
	aH = cm + jC | jC
fh:
	if x|(base.B2i32(125 < uint32(aH))|t) == 0 {
		goto fi
	}
	ov = 9
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(ov)
	j3 = eC
	j4 = t + 1
	goto ea
X:
	y = ju
	z = f
	A = k
	B = o
	p = jv
	C = 0
	D = jw
	E = jx
	goto b
d3:
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(f)
	bb = S | 262144
	if t != 0 {
		y = d
		z = f
		A = i
		B = o
		p = bb
		C = x
		D = l
		E = t
		goto b
	}
	if x != 0 {
		goto fj
	}
	cl = 0
	if l == cl {
		goto fk
	}
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(c+l<<1))))
	if 255 < uint32(ok) {
		goto fl
	}
	js = 1
	jt = l - js
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(c+jt<<(uint(js)%32)))))
	ju = ol
	jv = bb
	jw = jt
	jx = cl
	goto X
d2:
	*(*uint8)(unsafe.Add(a, uint32(k+R))) = uint8(f)
	jn = S | 262144
	jo = 1
	if uint32(ba) <= 12 {
		goto fm
	}
	ck = d&127 + jo | jo
fn:
	if x|(base.B2i32(125 < uint32(ck))|t) == 0 {
		goto fo
	}
	y = d
	z = f
	A = i
	B = o
	p = jn
	C = x + base.B2i32(t == 0)
	D = l
	E = t
	goto b
fm:
	ck = (d + 2) & 126
	goto fn
fo:
	switch ba - 12 {
	case 0, 3:
		goto fp
	default:
		eA = ck
	}
fq:
	jp = 1
	jq = l + jp
	oj = eA & 255
	*(*uint16)(unsafe.Add(a, uint32(c+jq<<(uint(jp)%32)))) = uint16(oj)
	ju = eA
	jv = jn
	jw = jq
	jx = 0
	goto X
fp:
	eA = ck | -128
	goto fq
fj:
	y = d
	z = f
	A = i
	B = o
	p = bb
	C = x - 1
	D = l
	E = 0
	goto b
fk:
	jr = 0
	y = d
	z = f
	A = i
	B = o
	p = bb
	C = jr
	D = jr
	E = cl
	goto b
fl:
	y = d
	z = f
	A = i
	B = o
	p = bb
	C = 0
	D = l
	E = cl
	goto b
fc:
	eC = jz | 1024
	goto ff
fd:
	oq = *(*int32)(unsafe.Add(a, uint32(c)+760))
	ak = cj + oq<<4
	*(*uint8)(unsafe.Add(a, uint32(ak)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(ak))) = i
	or = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
	*(*uint16)(unsafe.Add(a, uint32(ak)+6)) = uint16(or)
	if uint32(jA) < uint32(cm) {
		goto fr
	}
	jB = f
fs:
	eB = jB & 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+10)) = uint8(eB)
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = eB
	*(*uint8)(unsafe.Add(a, uint32(ak)+9)) = uint8(eB)
	goto fe
fr:
	jB = d
	goto fs
fg:
	aH = (d + 2) & 126
	goto fh
fi:
	jD = o + 1
	os = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if os <= o {
		goto ft
	}
fu:
	bc = 1
	jE = *(*int32)(unsafe.Add(a, uint32(c)+760))
	V = cj + jE<<4
	ot = 10
	*(*uint8)(unsafe.Add(a, uint32(V)+10)) = uint8(ot)
	eD = aH & bc
	*(*uint8)(unsafe.Add(a, uint32(V)+26)) = uint8(eD)
	*(*uint8)(unsafe.Add(a, uint32(V)+24)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = eD
	*(*uint8)(unsafe.Add(a, uint32(V)+25)) = uint8(eD)
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = eE
	jF = l + bc
	ou = aH | 256
	*(*uint16)(unsafe.Add(a, uint32(c+jF<<(uint(bc)%32)))) = uint16(ou)
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(V)+6)))
	*(*uint16)(unsafe.Add(a, uint32(V)+22)) = uint16(jG)
	*(*uint16)(unsafe.Add(a, uint32(V)+20)) = uint16(jG)
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = jE + bc
	y = aH
	z = d
	A = k
	B = jD
	p = int32(int64(bc<<(uint(ba)%32)) | int64(eC))
	C = eE
	D = jF
	E = eE
	goto b
ft:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = jD
	goto fu
e8:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+268))
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ox+i))))
	if int32(1)<<(uint(oy)%32)&7864320 == 0 {
		goto fv
	}
fw:
	cn = S | -2147483648
	goto e9
fv:
	oz = *(*int32)(unsafe.Add(a, uint32(c)+760))
	al = cj + oz<<4
	*(*uint8)(unsafe.Add(a, uint32(al)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(al))) = i
	oA = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	*(*uint16)(unsafe.Add(a, uint32(al)+6)) = uint16(oA)
	jH = 127
	if uint32(f&jH) < uint32(d&jH) {
		goto fx
	}
	jI = f
fy:
	eF = jI & 1
	*(*uint8)(unsafe.Add(a, uint32(al)+10)) = uint8(eF)
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = eF
	*(*uint8)(unsafe.Add(a, uint32(al)+9)) = uint8(eF)
	goto fw
fx:
	jI = d
	goto fy
fa:
	oB = 9
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(oB)
	eH = i
	eI = o
	eJ = cn
	eK = x
	co = l
	eL = t - 1
	goto W
fb:
	eG = c + l<<1
	jJ = l
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = jJ - 1
	oC = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	if uint32(oC) < 256 {
		eG = eG - 2
		jJ = jK
		goto fz
	}
	oD = *(*int32)(unsafe.Add(a, uint32(c)+760))
	jL = 1
	jM = oD - jL
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = jM
	oE = 10
	*(*uint8)(unsafe.Add(a, uint32(jM<<4+c+774))) = uint8(oE)
	jN = 0
	eH = k
	eI = o - jL
	eJ = cn | 4194304
	eK = jN
	co = jK
	eL = jN
	goto W
fA:
	eO = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cq <= eO {
		cr = eO
		goto Y
	}
	eP = eN
	eQ = eO
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oL = *(*int32)(unsafe.Add(a, uint32(eP)))
	if k < oL {
		cr = eQ
		goto Y
	}
	jQ = eQ + 1
	if cq != jQ {
		eP = eP + 8
		eQ = jQ
		goto fB
	}
	cr = cq
Y:
	jR = cq - 1
	if cr < jR {
		goto fC
	}
	jS = jR
fD:
	oM = *(*int32)(unsafe.Add(a, uint32(eN+jS<<3)+4))
	jT = oM
	goto e6
e4:
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	oJ = *(*int32)(unsafe.Add(a, uint32(eN)))
	if oJ <= k {
		goto fA
	}
	goto e5
fC:
	jS = cr
	goto fD
e7:
	y = d
	z = f
	A = i
	B = o
	p = eM
	C = x
	D = l
	E = t
	goto b
V:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if oP != 0 {
		goto fE
	}
fF:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	aI = oR
fG:
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+770)) = uint16(bd)
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+772)) = uint8(aI)
	eV = aI & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+774)) = uint8(eV)
	oU = aI & 255
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(oU)
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = eV
	*(*uint8)(unsafe.Add(a, uint32(c)+773)) = uint8(eV)
	y = aI
	z = aI
	A = i
	B = bd
	p = eM
	C = bd
	D = bd
	E = bd
	goto b
fH:
	eS = 0
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ct <= eS {
		cu = eS
		goto Z
	}
	eT = eR
	eU = eS
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = *(*int32)(unsafe.Add(a, uint32(eT)))
	if cs < oS {
		cu = eU
		goto Z
	}
	jU = eU + 1
	if ct != jU {
		eT = eT + 8
		eU = jU
		goto fI
	}
	cu = ct
Z:
	jV = ct - 1
	if cu < jV {
		goto fJ
	}
	jW = jV
fK:
	oT = *(*int32)(unsafe.Add(a, uint32(eR+jW<<3)+4))
	aI = oT
	goto fG
fE:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	oQ = *(*int32)(unsafe.Add(a, uint32(eR)))
	if oQ <= cs {
		goto fH
	}
	goto fF
fJ:
	jW = cu
	goto fK
d7:
	oV = *(*int32)(unsafe.Add(a, uint32(c)+268))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(oW+i))))
	if int32(1)<<(uint(oX)%32)&7864320 == 0 {
		goto fL
	}
fM:
	if 0 <= base.I32_extend8_s(d) {
		goto fN
	}
	j1 = 55482844
fO:
	o0 = *(*int32)(unsafe.Add(a, uint32(d&1<<2+j1)))
	j2 = S | o0 | -2147483648
	goto d8
fL:
	oY = *(*int32)(unsafe.Add(a, uint32(c)+760))
	am = cj + oY<<4
	*(*uint8)(unsafe.Add(a, uint32(am)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(am))) = i
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	*(*uint16)(unsafe.Add(a, uint32(am)+6)) = uint16(oZ)
	if uint32(jZ) < uint32(jY) {
		goto fP
	}
	j0 = f
fQ:
	eW = j0 & 1
	*(*uint8)(unsafe.Add(a, uint32(am)+10)) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = eW
	*(*uint8)(unsafe.Add(a, uint32(am)+9)) = uint8(eW)
	goto fM
fP:
	j0 = d
	goto fQ
fN:
	j1 = 55482852
	goto fO
d9:
	N = -1
	goto f
eb:
	eX = 0
	if base.B2i32(an&32 == eX)|base.B2i32(an&6103000 == eX) != 0 {
		N = eX
		goto f
	}
	goto ec
ed:
	j8 = 2
	goto ee
dA:
	kc = l0 + 248
	goto dD
dB:
	m.StepsLeft = b - 1
	o9 = Fn21586(m, ka, l0+40, 1, kb)
	a = m.M
	b = m.StepsLeft
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	if o9 == 0 {
		goto cM
	}
	goto dC
z:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	k4 = 0
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if base.B2i32(p4 == k4)|base.B2i32(cL&1 == k4) != 0 {
		cN = cL
		goto A
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if 1 < uint32(p5-5) {
		cN = cL
		goto A
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if k5 <= 0 {
		cN = cL
		goto A
	}
	cM = 0
	bg = k5
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	fz = p6 + cM<<3
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+4)))
	if p7 == 0 {
		aK = bg
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if cM != 0 {
		goto fS
	}
	fB = 0
fT:
	if fA <= fB {
		aK = bg
		goto q
	}
	fC = fA - 1
	bh = fC
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+b2))))
	if k6 == 0 {
		goto fV
	}
	if int32(1)<<(uint(k6)%32)&8194 != 0 {
		aK = bg
		goto q
	}
	if fB < bh {
		bh = bh - 1
		goto fU
	}
	aK = bg
q:
	k9 = cM + 1
	if k9 < aK {
		cM = k9
		bg = aK
		goto fR
	}
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cN = qc
A:
	if cN&2 != 0 {
		goto fW
	}
	qf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	la = qf + qg
fX:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = lb
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = lb
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = la
	goto M
dF:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto z
dE:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto z
g:
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 1 < eY {
		goto aa
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if pf < 0 {
		goto aa
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pg == 0 {
		goto fY
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ph = *(*int32)(unsafe.Add(a, uint32(ke)))
	if ph <= 0 {
		goto fZ
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	kf = pj
f0:
	kg = kf & 1
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pk = *(*int32)(unsafe.Add(a, uint32(kh)))
	if Q <= pk {
		goto f1
	}
	pm = *(*int32)(unsafe.Add(a, uint32(kh+eY<<3-4)))
	eZ = kg
	e0 = pm
ab:
	m.StepsLeft = b - 1
	Fn21588(m, l0, 0, Q, eZ, e0&1)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
f2:
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if 0 < kP {
		goto f3
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if pQ&8248192 == 0 {
		goto j
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if kQ <= 0 {
		goto j
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	ac = kQ
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = 1
	fm = ac - kT
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(kR+fm))))
	kU = kT << (uint(pR) % 32)
	if kU&8248192 != 0 {
		goto f4
	}
	if ac < 2 {
		goto j
	}
	W = ac - 2
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(W+kR))))
	fs = int32(1) << (uint(pX) % 32)
	if fs&382976 != 0 {
		goto f6
	}
	cI = 0
	if base.B2i32(kS == cI)|base.B2i32(fs&128 == cI) == cI {
		fx = cI
		goto ad
	}
	if fs&384 == 0 {
		goto ae
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pZ != 0 {
		goto f7
	}
f8:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	fx = p1
ad:
	*(*uint8)(unsafe.Add(a, uint32(W+fl))) = uint8(fx)
	k3 = 1
	if k3 < W+k3 {
		ac = W
		goto ac
	}
j:
	goto z
dG:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 55482716
	goto g
dL:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if pe&1 != 0 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 55482828
	goto g
dK:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if pd&1 != 0 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 55482796
	goto g
dJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 55482764
	goto g
dI:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 55482748
	goto g
dH:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 55482732
	goto g
ga:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 55482780
	goto g
f9:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 55482812
	goto g
aa:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	po = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if po != 0 {
		goto gb
	}
gc:
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	kl = pq
gd:
	km = kl & 255
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if uint32(e4) < uint32(km) {
		goto ge
	}
	kn = e4
gf:
	ko = 1
	F = 0
	be = e4
	e5 = kn & ko
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F <= 0 {
		fa = e5
		goto af
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(F+b2-1))))
	if pt != 7 {
		fa = e5
		goto af
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pu != 0 {
		goto gh
	}
gi:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	ks = pw
gj:
	fa = ks & 1
af:
	fb = F + 1
	if Q <= fb {
		goto gk
	}
	aJ = fb
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+cv))))
	if kt != be&255 {
		goto gm
	}
gn:
	ku = aJ + 1
	if Q != ku {
		aJ = ku
		goto gl
	}
	fc = Q
	fd = Q - ko
gp:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pA != 0 {
		goto gq
	}
gr:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	cD = fd
	cE = fc
	bf = pC
	fh = 0
ag:
	kz = 127
	if uint32(be&kz) < uint32(bf&kz) {
		goto gs
	}
	kA = be
gt:
	kB = kA & 1
	if base.I32_extend8_s(be) < 0 {
		goto gu
	}
	m.StepsLeft = b - 1
	Fn21588(m, l0, F, cE, fa&255, kB)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
ah:
	if fh != 0 {
		F = cE
		be = bf
		e5 = kB
		goto gg
	}
	goto f2
fY:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	eZ = kd & 1
	e0 = kd
	goto ab
fZ:
	pi = *(*int32)(unsafe.Add(a, uint32(ke+eY<<3-4)))
	kf = pi
	goto f0
f1:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	eZ = kg
	e0 = pl
	goto ab
gv:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cw <= 0 {
		goto gw
	}
	e2 = 0
	e3 = e1
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pr = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 0 < pr {
		cx = e2
		goto ai
	}
	ki = e2 + 1
	if cw != ki {
		e2 = ki
		e3 = e3 + 8
		goto gx
	}
	cx = cw
ai:
	kj = cw - 1
	if cx < kj {
		goto gy
	}
	kk = kj
gz:
	ps = *(*int32)(unsafe.Add(a, uint32(e1+kk<<3)+4))
	kl = ps
	goto gd
gb:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pp = *(*int32)(unsafe.Add(a, uint32(e1)))
	if pp <= 0 {
		goto gv
	}
	goto gc
gw:
	cx = 0
	goto ai
gy:
	kk = cx
	goto gz
ge:
	kn = km
	goto gf
gA:
	e7 = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cy <= e7 {
		cz = e7
		goto aj
	}
	e8 = e6
	e9 = e7
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	px = *(*int32)(unsafe.Add(a, uint32(e8)))
	if F < px {
		cz = e9
		goto aj
	}
	kp = e9 + 1
	if cy != kp {
		e8 = e8 + 8
		e9 = kp
		goto gB
	}
	cz = cy
aj:
	kq = cy - 1
	if cz < kq {
		goto gC
	}
	kr = kq
gD:
	py = *(*int32)(unsafe.Add(a, uint32(e6+kr<<3)+4))
	ks = py
	goto gj
gh:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pv = *(*int32)(unsafe.Add(a, uint32(e6)))
	if pv <= F {
		goto gA
	}
	goto gi
gC:
	kr = cz
	goto gD
gE:
	ky = 1
	cD = aJ - ky
	cE = aJ
	bf = kt
	fh = ky
	goto ag
gk:
	fc = fb
	fd = F
	goto gp
gm:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+b2))))
	if int32(1)<<(uint(pz)%32)&382976 == 0 {
		goto gE
	}
	goto gn
gF:
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cB <= cA {
		cC = cA
		goto ak
	}
	ff = cA
	fg = fe
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pD = *(*int32)(unsafe.Add(a, uint32(fg)))
	if Q <= pD {
		cC = ff
		goto ak
	}
	kv = ff + 1
	if cB != kv {
		ff = kv
		fg = fg + 8
		goto gG
	}
	cC = cB
ak:
	kw = cB - 1
	if cC < kw {
		goto gH
	}
	kx = kw
gI:
	pE = *(*int32)(unsafe.Add(a, uint32(fe+kx<<3)+4))
	cD = fd
	cE = fc
	bf = pE
	fh = cA
	goto ag
gq:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pB = *(*int32)(unsafe.Add(a, uint32(fe)))
	if pB < Q {
		goto gF
	}
	goto gr
gH:
	kx = cC
	goto gI
gs:
	kA = bf
	goto gt
gu:
	if F < cD {
		goto gJ
	}
	fi = F
gK:
	kC = fi - F
	kD = (kC + 1) & 3
	if kD != 0 {
		goto gL
	}
	fk = F
gM:
	if uint32(kC) < 3 {
		goto ah
	}
	kJ = fi - fk + 1
	ao = fk + cv
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cF = 127
	pI = pH & cF
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(pI)
	kK = ao + 1
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	pK = pJ & cF
	*(*uint8)(unsafe.Add(a, uint32(kK))) = uint8(pK)
	kL = ao + 2
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	pM = pL & cF
	*(*uint8)(unsafe.Add(a, uint32(kL))) = uint8(pM)
	kM = ao + 3
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(kM))))
	pO = pN & cF
	*(*uint8)(unsafe.Add(a, uint32(kM))) = uint8(pO)
	kN = 4
	kO = kJ - kN
	if kO != 0 {
		kJ = kO
		ao = ao + kN
		goto gN
	}
	goto ah
gJ:
	fi = cD
	goto gK
gL:
	fj = F
	kE = kD
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = fj + cv
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	pG = pF & 127
	*(*uint8)(unsafe.Add(a, uint32(kF))) = uint8(pG)
	kG = 1
	kH = fj + kG
	kI = kE - kG
	if kI != 0 {
		fj = kH
		kE = kI
		goto gO
	}
	fk = kH
	goto gM
f3:
	*(*int32)(unsafe.Add(a, uint32(l4))) = kP
	goto d
f4:
	if kS != 0 {
		goto gP
	}
gQ:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if pS != 0 {
		goto gR
	}
gS:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	fr = pU
al:
	*(*uint8)(unsafe.Add(a, uint32(fm+fl))) = uint8(fr)
	if 1 < ac {
		ac = fm
		goto ac
	}
	goto j
gP:
	if kU&128 != 0 {
		fr = 0
		goto al
	}
	goto gQ
gT:
	fo = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cG <= fo {
		cH = fo
		goto am
	}
	fp = fn
	fq = fo
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pV = *(*int32)(unsafe.Add(a, uint32(fp)))
	if ac <= pV {
		cH = fq
		goto am
	}
	kV = fq + 1
	if cG != kV {
		fp = fp + 8
		fq = kV
		goto gU
	}
	cH = cG
am:
	kW = cG - 1
	if cH < kW {
		goto gV
	}
	kX = kW
gW:
	pW = *(*int32)(unsafe.Add(a, uint32(fn+kX<<3)+4))
	fr = pW
	goto al
gR:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	pT = *(*int32)(unsafe.Add(a, uint32(fn)))
	if pT < ac {
		goto gT
	}
	goto gS
gV:
	kX = cH
	goto gW
ae:
	fy = 1
	if uint32(fy) < uint32(W+fy) {
		W = W - fy
		goto f5
	}
	goto j
f6:
	kY = W + fl
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(kY+1))))
	*(*uint8)(unsafe.Add(a, uint32(kY))) = uint8(pY)
	goto ae
gX:
	fu = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if cJ <= fu {
		cK = fu
		goto an
	}
	fv = ft
	fw = fu
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if kZ <= p2 {
		cK = fw
		goto an
	}
	k0 = fw + 1
	if cJ != k0 {
		fv = fv + 8
		fw = k0
		goto gY
	}
	cK = cJ
an:
	k1 = cJ - 1
	if cK < k1 {
		goto gZ
	}
	k2 = k1
g0:
	p3 = *(*int32)(unsafe.Add(a, uint32(ft+k2<<3)+4))
	fx = p3
	goto ad
f7:
	kZ = W + 1
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	p0 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if p0 < kZ {
		goto gX
	}
	goto f8
gZ:
	k2 = cK
	goto g0
fS:
	p8 = *(*int32)(unsafe.Add(a, uint32(fz-8)))
	fB = p8
	goto fT
fV:
	if bh < fC {
		goto g1
	}
	k8 = fC
g2:
	m.StepsLeft = b - 1
	Fn21589(m, l0, k8, 4)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	aK = qb
	goto q
g1:
	fD = fA
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = fD - 1
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(fD+(b2-1)))))
	if p9 == 7 {
		fD = k7
		goto g3
	}
	k8 = k7
	goto g2
fW:
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	la = qd - qe
	goto fX
}
func Fn21876(m *base.Module, l0 int32) int32 {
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
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(y)+uint32(_consts[57]))))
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
	kp = int32(*(*int8)(unsafe.Add(a, uint32(gN)+uint32(_consts[58]))))
	m.StepsLeft = c - 1
	Fn21879(m, kp, ce)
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
	gy = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[59]))))
	kl = int32(*(*int8)(unsafe.Add(a, uint32(gy)+uint32(_consts[60]))))
	dH = gx + kl
	if 26 < uint32(dH) {
		goto ax
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[61]))))
	if km != gx&255 {
		goto ax
	}
	gz = dH + 55504864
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 10715036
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
	W = Fn24568(m, an*17+15)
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
	Fn24569(m, z)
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
	al = int32(*(*int8)(unsafe.Add(a, uint32(b8)+uint32(_consts[62]))))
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
	jz = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[63]))))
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
	jx = int32(*(*int8)(unsafe.Add(a, uint32(J)+uint32(_consts[64]))))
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
	jy = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[61]))))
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
	f6 = int32(*(*int8)(unsafe.Add(a, uint32(b4)+uint32(_consts[65]))))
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
	if jp != 13954 {
		goto I
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if jq != 13955 {
		goto I
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jr != 13956 {
		goto I
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if js != 13957 {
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
	Fn4986(m, jv)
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
	kK = Fn307(m, d, 0)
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
	ee = 8930650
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
	hw = Fn24540(m, d, 0, 10)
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
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cQ&255)+uint32(_consts[66]))))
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
	au = Fn5034(m, at&-8+24)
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
	ad = Fn5046(m, ac&-8+24)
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
	e8 = Fn21875(m, b, 4, 1)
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
	c7 = Fn21875(m, b, 4, 1)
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
	eV = Fn21875(m, b, 3, 1)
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
	h4 = Fn21875(m, b, 2, 1)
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
	fJ = Fn21875(m, b, 4, 1)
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
	dn = Fn21875(m, b, 4, 1)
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
	fu = Fn21875(m, b, 3, 1)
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
	iJ = Fn21875(m, b, 2, 1)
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
	if gs == 13959 {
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
	if jI&1&base.B2i32(gk == 13958) != 0 {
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
	gz = gy + 55505002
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
	Fn21879(m, gY, cp+3424)
	a = m.M
	c = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto d
	}
	goto bu
fQ:
	ks = int32(*(*int8)(unsafe.Add(a, uint32(co)+uint32(_consts[64]))))
	gY = ks
	goto fR
bw:
	ku = int32(*(*int8)(unsafe.Add(a, uint32(cq))))
	kv = int32(*(*int8)(unsafe.Add(a, uint32(ku)+uint32(_consts[58]))))
	m.StepsLeft = c - 1
	Fn21879(m, kv, dJ)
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
	Fn24569(m, cn)
	a = m.M
	c = m.StepsLeft
	goto by
}
