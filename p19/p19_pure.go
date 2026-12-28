//go:build !arm64 && !amd64

package p19

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p13"
	"unsafe"
)

func Fn1916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ki, e, g, kj, kk, et, eu, ax, kl, km, kn, ko, kp, cb, cc int32
	var af, kq, kr, cd, ay, ev, h, ew, ks, ex, ce, ag, ey, ez, kt, ku int32
	var eA, cf, eB, cg, eC, eD, J, ah, kv, ch, r, eE, kw, kx, ci, cj int32
	var eF, ck, aZ, eG, eH, eI, ky, K, az, cl, eJ, kz, eK, eL, kA, kB int32
	var p, kC, kD, eM, kE, kF, eN, eO, cm, eP, cn, eQ, eR, co, kG, cp int32
	var E, eS, kH, kI, eT, cq, eU, cr, eV, cs, eW, kJ, aA, kK, kL, ai int32
	var kM, kN, ct, kO, kP, kQ, cu, cv, eX, cw, a0, eY, eZ, e0, kR, L int32
	var aB, cx, e1, kS, e2, e3, kT, kU, N, kV, e4, e5, kW, a1, e6, cy int32
	var kX, e7, e8, kY, kZ, k0, e9, cz, cA, a2, cB, k1, cC, v, fa, fb int32
	var k2, k3, k4, a3, F, fc, k5, k6, k7, fd, O, a4, cD, fe, k8, ff int32
	var k9, aj, la, lb, lc, fg, ld, fh, le, fi, fj, a5, lf, lg, a6, lh int32
	var a7, P, li, lj, fk, lk, ll, aC, lm, fl, fm, ln, lo, a8, a9, lp int32
	var fn, lq, fo, fp, f, lr, fq, ls, fr, aD, fs, ft, lt, lu, lv, fu int32
	var lw, lx, ly, lz, fv, lA, fw, fx, fy, ba, fz, aE, fA, fB, lB, G int32
	var lC, fC, fD, fE, bb, fF, lD, lE, lF, lG, lH, i, lI, lJ, fG, lK int32
	var bc, lL, fH, lM, lN, cE, cF, lO, fI, cG, fJ, bd, be, lP, fK, lQ int32
	var lR, fL, cH, fM, cI, fN, lS, lT, fO, lU, fP, aF, fQ, fR, lV, lW int32
	var lX, fS, lY, lZ, l4, l5, l6, fT, l7, bf, l8, l9, fU, fV, fW, ma int32
	var mb, cJ, cK, mc, fX, cL, fY, bg, bh, md, fZ, me, mf, f0, cM, f1 int32
	var cN, cO, bi, mg, mh, mi, f2, mj, f3, aG, f4, f5, mk, ml, mm, f6 int32
	var mn, mo, mp, f7, mq, mr, f8, ms, mt, mu, mv, mw, f9, mx, my, mz int32
	var mA, ga, Q, cP, H, mB, gb, cQ, cR, cS, gc, gd, ge, cT, gf, cU int32
	var mC, gg, aH, mD, gh, mE, gi, gj, gk, mF, mG, mH, gl, gm, mI, mJ int32
	var mK, mL, mM, mN, mO, mP, gn, mQ, mR, mS, mT, cV, mU, mV, mW, mX int32
	var gp, mY, mZ, m0, bj, gq, m1, gr, m2, R, bk, m3, bl, cW, bm, m4 int32
	var bn, cX, bo, m5, gs, bp, cY, bq, m6, gt, S, T, aI, m7, br, cZ int32
	var m8, gu, gv, gw, gx, c0, gy, c1, ak, al, bs, gz, m9, gA, gB, bt int32
	var na, gC, aJ, k, nb, nc, gD, bu, l, nd, gE, gF, aK, gG, gH, ne int32
	var nf, ng, nh, ni, nj, nk, nl, nm, gI, gJ, nn, no, np, nq, nr, ns int32
	var nt, nu, gK, nv, nw, nx, am, ny, nz, nA, nB, nC, nD, nE, gL, nF int32
	var gM, gN, nG, nH, bv, gO, nI, nJ, c2, c3, nK, gP, c4, gQ, bw, bx int32
	var nL, gR, nM, nN, gS, c5, gT, c6, c7, nO, U, nP, nQ, nR, nS, gU int32
	var nT, nU, nV, gV, nW, nX, nY, gW, nZ, n0, n1, gX, n2, n3, n4, n5 int32
	var n6, n7, n8, n9, oa, c8, ob, gY, gZ, oc, B, od, g0, w, by, g1 int32
	var g2, bz, bA, bB, g3, g4, c9, g5, g6, g7, oe, of, og, oh, oi, g8 int32
	var oj, ok, ol, om, da, on, g9, db, ha, dc, hb, oo, bC, hc, hd, op int32
	var oq, or, os, ot, V, dd, de, ou, bD, he, aL, ov, df, dg, hf, hg int32
	var an, bE, ow, ox, hh, ao, oy, bF, ap, oz, oA, oB, oC, hi, oD, hj int32
	var oE, oF, oG, hk, oH, hl, oI, oJ, oK, hm, oL, dh, oM, hn, oN, aM int32
	var oO, oP, oQ, aN, oR, oS, oT, ho, hp, oU, hq, oV, di, hr, oW, hs int32
	var oX, ht, oY, oZ, aq, o0, hu, o1, o2, o3, o4, bG, dj, o5, hv, o6 int32
	var hw, o7, n, t, o8, o9, hx, pa, pb, pc, pd, hy, pe, pf, x, pg int32
	var aO, ph, pi, aP, hz, hA, pj, hB, pk, ar, pl, hC, pm, pn, po, hD int32
	var pp, pq, pr, ps, pt, pu, hE, pv, pw, px, py, pz, pA, pB, pC, pD int32
	var dk, pE, pF, u, pG, pH, hF, pI, pJ, pK, hG, I, pL, hH, pM, pN int32
	var pO, hI, bH, pP, pQ, pR, hJ, pS, pT, pU, hK, pV, dl, pW, hL, pX int32
	var pY, dm, pZ, p0, hM, p1, p2, dn, p3, p4, hN, p5, do, p6, p7, hO int32
	var p8, p9, qa, hP, qb, dp, W, qc, qd, qe, qf, dq, hQ, dr, hR, qg int32
	var bI, hS, hT, qh, qi, qj, qk, ql, X, ds, dt, qm, bJ, hU, aQ, qn int32
	var du, dv, hV, hW, as, bK, qo, qp, hX, at, qq, bL, au, qr, qs, qt int32
	var qu, hY, qv, hZ, qw, qx, qy, h0, qz, h1, qA, qB, qC, h2, qD, dw int32
	var qE, qF, qG, bM, h3, dx, h4, av, qH, dy, qI, qJ, qK, qL, bN, bO int32
	var dz, dA, h5, h6, h7, h8, Y, dB, qM, h9, qN, qO, aR, qP, qQ, qR int32
	var aS, qS, qT, qU, ia, ib, qV, ic, qW, qX, qY, id, ie, qZ, ig, q0 int32
	var aT, ih, ii, q1, ij, q2, Z, ik, q3, q4, dC, dD, q5, il, dE, im int32
	var bP, bQ, q6, in, q7, q8, io, dF, ip, dG, iq, q9, dH, dI, ra, rb int32
	var j, rc, ir, rd, is, it, re, y, q, rf, rg, iu, rh, ri, rj, bR int32
	var iv, iw, rk, rl, rm, ix, iy, rn, ro, rp, dJ, rq, rr, rs, iz, aU int32
	var iA, rt, ru, rv, rw, rx, dK, iB, ry, iC, iD, rz, rA, rB, rC, rD int32
	var bS, z, dL, iE, dM, iF, rE, bT, iG, iH, rF, rG, rH, dN, rI, rJ int32
	var bU, iI, dO, dP, iJ, iK, iL, dQ, iM, iN, dR, dS, iO, iP, iQ, dT int32
	var iR, iS, dU, dV, iT, iU, iV, dW, iW, iX, rK, rL, rM, iY, rN, dX int32
	var rO, dY, rP, rQ, bV, bW, rR, dZ, rS, iZ, rT, aa, i0, rU, rV, d0 int32
	var d1, rW, i1, d2, i2, bX, bY, rX, i3, rY, rZ, i4, d3, i5, d4, ab int32
	var r0, r1, i6, r2, r3, r4, i7, r5, d5, i8, r6, r7, r8, r9, sa, sb int32
	var sc, i9, sd, ja, se, sf, sg, sh, si, sj, sk, sl, sm, sn, jb, so int32
	var jc, sp, sq, sr, ss, st, su, aV, sv, sw, jd, sx, je, A, sy, aw int32
	var d6, jf, sz, sA, jg, jh, sB, aW, sC, sD, sE, ji, jj, sF, bZ, sG int32
	var sH, jk, jl, sI, sJ, b0, d7, sK, jm, sL, jn, jo, d8, aX, sM, sN int32
	var sO, sP, sQ, jp, sR, sS, b1, sT, d9, jq, sU, ea, jr, o, C, sV int32
	var js, sW, jt, sX, sY, sZ, s0, s1, s2, s3, b2, s4, s5, b3, s6, ju int32
	var jv, jw, s7, s8, s9, ta, tb, tc, td, te, b4, tf, tg, b5, th, jx int32
	var jy, jz, ti, tj, tk, tl, tm, tn, to, jA, tp, tq, tr, ts, tt, jB int32
	var tu, tv, tw, jC, tx, ty, tz, jD, jE, tA, jF, tB, tC, tD, jG, jH int32
	var tE, s, tF, tG, b6, eb, ec, ed, jI, jJ, ee, jK, jL, tH, jM, jN int32
	var jO, jP, jQ, ef, b7, eg, eh, jR, jS, ei, jT, jU, jV, jW, jX, jY int32
	var tI, jZ, j0, tJ, tK, b8, tL, tM, ej, tN, j1, tO, tP, tQ, tR, j2 int32
	var j3, ek, b9, el, em, j4, j5, en, j6, j7, j8, j9, ka, kb, tS, eo int32
	var ac, D, kc, aY, ad, kd, ae, ca, tT, ke, kf, ep, eq, er, es, tU int32
	var kg, c, kh int32
	var tV int64
	var tW float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lM, ma, mq, mt, mF, mI, mK, mS, mY, ni, nr, nw, nz, nI, n4, n9
	_, _, _, _, _, _, _, _, _, _ = pa, pn, pt, py, q3, rU, r8, si, sR, tx
	d = 0
	ki = m.G0
	e = ki - 336
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(g) {
		c = d
		goto a
	}
	if l3 != 0 {
		goto a4
	}
a5:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch af - 78 {
	case 0:
		goto a6
	case 1:
		goto R
	case 2, 3:
		c = d
		goto a
	case 4:
		goto S
	case 5:
		goto a7
	default:
	}
	switch af - 97 {
	case 0:
		goto a8
	case 1:
		goto a9
	case 2, 4, 5, 6, 7:
		c = d
		goto a
	case 3:
		goto ba
	case 8:
		goto bb
	default:
	}
	switch af - 67 {
	case 0:
		goto R
	case 1:
		c = d
		goto a
	case 2:
		goto bc
	default:
	}
	switch af - 114 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	if af != 125 {
		c = d
		goto a
	}
	fb = 0
	m.StepsLeft = b - 1
	Fn23443(m, fb, 2, 8802371, fb)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto b
	}
	c = d
a:
	m.G0 = e + 336
	m.StepsLeft = b
	return c
T:
	kg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kg
	c = kg
	goto a
d:
	c = 1
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = es
	m.StepsLeft = b - 1
	tW = Fn305(m, g+2, 0)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = tW
	goto d
E:
	es = er + 1
	goto D
u:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	if uint32(ca) <= 44 {
		goto bf
	}
	if ca == 45 {
		goto F
	}
	if 10 <= uint32((ca-48)&255) {
		c = d
		goto a
	}
	ke = ae + 1
bg:
	kf = ke
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = kf + 1
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if uint32(eq) < 48 {
		c = d
		goto a
	}
	if uint32(eq) < 58 {
		kf = ep
		goto bh
	}
	if eq != 59 {
		c = d
		goto a
	}
	er = ep
	goto E
U:
	aY = kc + 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if 59 < uint32(ad) {
		goto bj
	}
	if uint32(ad) < 48 {
		c = d
		goto a
	}
	kd = aY + 1
	if uint32(ad) < 58 {
		aY = kd
		goto bi
	}
	if ad != 59 {
		c = d
		goto a
	}
	er = kd - 1
	goto E
G:
	ac = eo + 1
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32(D) <= 58 {
		goto bl
	}
	if uint32(D) <= 69 {
		goto bm
	}
	if D == 101 {
		ae = ac
		goto u
	}
	c = d
	goto a
V:
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+1)))
	if tN != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ej + 2
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if j1 != 73 {
		goto bn
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if tQ != 78 {
		goto k
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if tR != 70 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9218868437227405312
	goto d
W:
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+1)))
	if tL != 78 {
		c = d
		goto a
	}
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+2)))
	if tM != 70 {
		c = d
		goto a
	}
	ej = b8 + 2
	goto V
X:
	eb = 0
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb+b6+1))))
	if uint32(ec) < 48 {
		c = d
		goto a
	}
	ed = eb + 1
	if uint32(ec) < 58 {
		eb = ed
		goto bo
	}
	if ec != 59 {
		c = d
		goto a
	}
	jI = 1
	jJ = ed + b6
	ee = jJ + jI
	jK = -4
	if O == 43 {
		goto bp
	}
	jL = -3
bq:
	tH = base.B2i32(O == 45)
	if O == 45 {
		goto br
	}
	jM = jL
bs:
	jN = ed + (b6 - g + jM)
	if jN+1 < 10 {
		goto Y
	}
	if jN-9 != 0 {
		es = ee
		goto D
	}
	jO = jJ - 10
	jP = 9685344
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jO))))
	if jQ == 0 {
		goto bt
	}
	ef = jO + 1
	b7 = jP
	eg = 9
	eh = jQ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = 0
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if base.B2i32(eg == jR)|(base.B2i32(eh != jS)|base.B2i32(jS == jR)) != 0 {
		jV = b7
		jW = eh
		goto bv
	}
	ei = 1
	jT = b7 + ei
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if jU != 0 {
		ef = ef + ei
		b7 = jT
		eg = eg - ei
		eh = jU
		goto bu
	}
	jV = jT
	jW = 0
bv:
	jX = jV
	jY = jW
bw:
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(jX))))
	jZ = jY - tI
	if jZ < 0 {
		goto Y
	}
	j0 = 0
	if tH&base.B2i32(jZ == j0) == j0 {
		es = ee
		goto D
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ee
	m.StepsLeft = b - 1
	tJ = Fn1919(m, fd)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = tJ
	c = jI
	goto a
Z:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if uint32((tG-58)&255) < 246 {
		c = d
		goto a
	}
	b6 = g + 3
	goto X
e:
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto b
	}
	c = s
	goto a
bx:
	aT = 0
	ih = *(*int32)(unsafe.Add(a, uint32(l0)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+16))
	q1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if ii != q1 {
		goto by
	}
	dH = ih
	dI = aT
bz:
	ra = *(*int32)(unsafe.Add(a, uint32(dH)+20))
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+56))
	m.StepsLeft = b - 1
	j = m.T0[rb].(func(*base.Module, int32) int32)(m, dH)
	a = m.M
	b = m.StepsLeft
	rc = m.ExcPending
	if rc != 0 {
		goto b
	}
	ir = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if 33554432-ir <= I {
		c = aT
		goto a
	}
	rd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	is = int32(uint32(rd&4) >> 2)
	it = 0
	re = m.G0
	y = re - 48
	m.G0 = y
	q = ir + I
	if q == it {
		bS = it
		goto H
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if rf&8 != 0 {
		goto bA
	}
	if is != 0 {
		goto bB
	}
	rr = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(q) <= uint32(rr) {
		goto v
	}
	rs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 9 <= uint32(q) {
		goto bC
	}
	aU = 8
bD:
	iA = aU << 5
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if rt&128 != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	rw = Fn5042(m, iA)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto b
	}
	dK = rw
bF:
	if dK == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aU
	iB = dK + aU<<3
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = iB
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0 - aU<<1
	ry = *(*int32)(unsafe.Add(a, uint32(j)+20))
	iC = ry * 24
	if iC != 0 {
		goto bG
	}
bH:
	iD = rs<<2 + iz
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if rz&128 != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn4982(m, iD)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto b
	}
bJ:
	m.StepsLeft = b - 1
	Fn4570(m, j)
	a = m.M
	b = m.StepsLeft
v:
	bS = 0
H:
	m.G0 = y + 48
	if bS == -1 {
		c = aT
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	dL = *(*int32)(unsafe.Add(a, uint32(l3)))
	iE = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+24))
	iF = 0
	if base.B2i32(dM <= iF)|base.B2i32(iE < dM) == iF {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dL)+20)) = iE + 1
	bT = I
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bT {
		goto bM
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l3)))
	rN = *(*int32)(unsafe.Add(a, uint32(iY)+20))
	*(*int32)(unsafe.Add(a, uint32(iY)+20)) = rN - 1
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dX) {
		goto w
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if rO != 125 {
		goto w
	}
	dY = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dX + dY
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if rP == 10 {
		goto bN
	}
	bV = l0
bO:
	if dI == 0 {
		c = dY
		goto a
	}
	m.StepsLeft = b - 1
	bW = Fn1914(m, l3)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	rS = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = iZ
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = rS
	*(*int32)(unsafe.Add(a, uint32(bW))) = dZ
	if iZ&65280 != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = 1
	c = dY
	goto a
m:
	c = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+19)))
	if o8&32 != 0 {
		goto bR
	}
	if af == 67 {
		goto bS
	}
	if uint32(l2-2) <= uint32(a9) {
		goto bT
	}
	m.StepsLeft = b - 1
	I = Fn1921(m, a8+6, l1)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto b
	}
	hH = 0
	pM = base.I32_div_s(ez-ag-ay-4, int32(2))
	if base.B2i32(hH <= I)&base.B2i32(I <= pM) == hH {
		goto bU
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if pP != 58 {
		goto bV
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+1)))
	if pS != 123 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH + 2
	if t == 0 {
		goto bX
	}
	dl = h
bY:
	pW = *(*int32)(unsafe.Add(a, uint32(n)+264))
	hL = 0
	if base.B2i32(pW == hL)|dl == hL {
		goto bZ
	}
	m.StepsLeft = b - 1
	p1 = Fn737(m, l0, n)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto b
	}
	if p1 == -1 {
		goto b0
	}
	p5 = *(*int32)(unsafe.Add(a, _consts[1]))
	if p5 != 0 {
		goto b1
	}
	if t != 0 {
		goto b2
	}
b3:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p9&64 != 0 {
		goto aa
	}
	qa = *(*int32)(unsafe.Add(a, uint32(f)))
	hP = qa - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hP
	if hP != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto b
	}
aa:
	if dl == 0 {
		goto bx
	}
	dp = 0
	if 33554431 < uint32(I) {
		c = dp
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn4560(m, I)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto b
	}
	if W == 0 {
		c = dp
		goto a
	}
	m.StepsLeft = b - 1
	qd = Fn4564(m, W, 0, 1)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto b
	}
	if qd == -1 {
		goto b4
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)))
	hQ = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+24))
	hR = 0
	if base.B2i32(dr <= hR)|base.B2i32(hQ < dr) == hR {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dq)+20)) = hQ + 1
	bI = I
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bI {
		goto b7
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	qD = *(*int32)(unsafe.Add(a, uint32(h2)+20))
	*(*int32)(unsafe.Add(a, uint32(h2)+20)) = qD - 1
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dw) {
		goto x
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if qE != 125 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dw + 1
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if qF == 10 {
		goto b8
	}
	bM = l0
b9:
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h3 != 0 {
		goto ca
	}
	Y = 0
cb:
	dB = *(*int32)(unsafe.Add(a, uint32(bM)))
	qM = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = h9
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = qM
	*(*int32)(unsafe.Add(a, uint32(Y))) = dB
	if h9&65280 != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 2
	goto d
ab:
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	o7 = m.ExcPending
	if o7 != 0 {
		goto b
	}
	n = hw
	t = d
	goto f
ac:
	m.StepsLeft = b - 1
	Fn4982(m, B)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto b
	}
	goto m
ce:
	di = v + g + a2
	hr = di + 4
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if oW != 34 {
		goto cf
	}
	hs = di + 5
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	if oX != 59 {
		goto cg
	}
	ht = cB + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = di + 6
	if l3 == 0 {
		goto ch
	}
	if 2 <= uint32(v) {
		goto ci
	}
	if v == 0 {
		goto cj
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(cB+4))))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3<<2)+uint32(_consts[2])))
	bG = o4
ad:
	if bG == 0 {
		c = d
		goto a
	}
	dj = bG
ck:
	*(*int32)(unsafe.Add(a, uint32(l0))) = dj
	o5 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if o5&64 != 0 {
		goto cl
	}
	hv = 262
cm:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hv
	goto d
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	db = *(*int32)(unsafe.Add(a, uint32(l3)))
	ha = *(*int32)(unsafe.Add(a, uint32(db)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	hb = 0
	if base.B2i32(dc <= hb)|base.B2i32(ha < dc) == hb {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(db)+20)) = ha + 1
	bC = aA
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < bC {
		goto cq
	}
	hm = *(*int32)(unsafe.Add(a, uint32(l3)))
	oL = *(*int32)(unsafe.Add(a, uint32(hm)+20))
	*(*int32)(unsafe.Add(a, uint32(hm)+20)) = oL - 1
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(dh) {
		c = d
		goto a
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if oM != 125 {
		c = d
		goto a
	}
	hn = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = dh + hn
	c = hn
	goto a
cr:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10696252
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(da) {
		c = d
		goto a
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if on != 125 {
		c = d
		goto a
	}
	g9 = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = da + g9
	c = g9
	goto a
cs:
	m.StepsLeft = b - 1
	ok = Fn4564(m, ai, 0, 1)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto b
	}
	if ok != -1 {
		goto cn
	}
	m.StepsLeft = b - 1
	Fn4982(m, ai)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = d
	goto a
ct:
	m.StepsLeft = b - 1
	B = Fn5042(m, E&-8+24)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto b
	}
	if B == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	g0 = B + 16
	w = co
	by = d
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E != by {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = E
	oe = 0
	*(*uint8)(unsafe.Add(a, uint32(E+g0))) = uint8(oe)
	of = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if of != 34 {
		goto cw
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if oh != 59 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	g8 = 0
	m.StepsLeft = b - 1
	Fn23443(m, g8, 8192, 8757827, g8)
	a = m.M
	b = m.StepsLeft
	oj = m.ExcPending
	if oj != 0 {
		goto b
	}
	goto d
cy:
	bj = g + r + J
	gq = bj + 4
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if m1 != 34 {
		goto cz
	}
	gr = bj + 5
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	if m2 != 59 {
		goto cA
	}
	R = ah + 4
	bk = 0
	if base.B2i32(R&3 == bk)|base.B2i32(r == bk) == bk {
		goto cB
	}
	S = R
	T = r
	aI = base.B2i32(r != bk)
y:
	if aI == 0 {
		goto ae
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if base.B2i32(58 == m7)|base.B2i32(uint32(T) < 4) == 0 {
		goto cC
	}
	gy = S
	c1 = T
cD:
	if c1 == 0 {
		goto ae
	}
	ak = gy
	al = c1
n:
	bs = ak
	gz = al
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if 58 == m9 {
		goto cF
	}
	gA = 1
	gB = gz - gA
	if gB != 0 {
		bs = bs + gA
		gz = gB
		goto cE
	}
ae:
	bt = 0
cG:
	if bt == 0 {
		goto cH
	}
	gC = bt - g
	aJ = gC - J - 4
	m.StepsLeft = b - 1
	k = Fn5030(m, aJ&-8+24)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	if aJ != 0 {
		goto cI
	}
cJ:
	nc = 0
	*(*uint8)(unsafe.Add(a, uint32(k+gC+eD))) = uint8(nc)
	gD = r - bt
	bu = g + gD + J + 3
	m.StepsLeft = b - 1
	l = Fn5030(m, bu&-8+24)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	if bu != 0 {
		goto cK
	}
cL:
	gE = 0
	*(*uint8)(unsafe.Add(a, uint32(l+gD+g+J+19))) = uint8(gE)
	gF = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = gE
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK != gF {
		goto cN
	}
cO:
	if base.B2i32(uint32(gF) <= uint32(aK)) == 0 {
		goto o
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l3)))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(nf)+28)))
	if ng == 1 {
		goto cP
	}
	nw = 46097556
	nx = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = nx + 1
	m.StepsLeft = b - 1
	am = Fn3261(m, k)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto b
	}
	nz = 46097556
	nA = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = nA - 1
	if am == 0 {
		goto cQ
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	if nC&16 == 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = bj + 6
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(am)+19)))
	if nE&1 == 0 {
		goto af
	}
	gL = *(*int32)(unsafe.Add(a, uint32(am)+176))
	if gL == 0 {
		goto af
	}
	nF = *(*int32)(unsafe.Add(a, _consts[4]))
	gM = *(*int32)(unsafe.Add(a, uint32(nF+gL)))
	if gM != 0 {
		goto cS
	}
cT:
	m.StepsLeft = b - 1
	nG = Fn730(m, am)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto b
	}
	bv = nG
ag:
	gO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gO == 0 {
		goto cU
	}
	c2 = gO
cV:
	c3 = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	nK = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	gP = *(*int32)(unsafe.Add(a, uint32(c3+(nK|c2)<<2)))
	if gP == -1 {
		goto ah
	}
	c4 = gP + c3
	gQ = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if gQ == l {
		c6 = c4
		goto ai
	}
	bw = c4
	bx = gQ
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if base.B2i32(bx == 0)|base.B2i32(nL != c2) != 0 {
		goto aj
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	nM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if gR != nM {
		goto aj
	}
	m.StepsLeft = b - 1
	nN = Fn23700(m, bx+16, l+16, gR)
	a = m.M
	b = m.StepsLeft
	if nN == 0 {
		c6 = bw
		goto ai
	}
aj:
	gS = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if gS == -1 {
		goto ah
	}
	c5 = gS + c3
	gT = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if gT != l {
		bw = c5
		bx = gT
		goto cW
	}
	c6 = c5
ai:
	c7 = c6
cX:
	if c7 == 0 {
		goto cY
	}
	U = *(*int32)(unsafe.Add(a, uint32(c7)))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(U)+12)))
	if nP&64 != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+212)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = k
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8675605, e+208)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto b
	}
o:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if nR&64 != 0 {
		goto ak
	}
	nS = *(*int32)(unsafe.Add(a, uint32(k)))
	gU = nS - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gU
	if gU != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4982(m, k)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto b
	}
ak:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if nU&64 != 0 {
		c = d
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l)))
	gV = nV - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gV
	if gV != 0 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, l)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto b
	}
	c = d
	goto a
c0:
	a8 = g + ag + ay
	a9 = a8 + 4
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if lp != 34 {
		goto c1
	}
	fn = a8 + 5
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	if lq != 58 {
		goto c2
	}
	fo = ew + 4
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo))))
	if base.B2i32(fp == 0)|base.B2i32(fp == 92) != 0 {
		c = h
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn4547(m, fo, ag)
	a = m.M
	b = m.StepsLeft
	lr = m.ExcPending
	if lr != 0 {
		goto b
	}
	if f == 0 {
		c = h
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l3)))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+28)))
	if ls == 1 {
		goto c3
	}
	lx = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	if lx != 0 {
		goto I
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ly&32 == 0 {
		goto I
	}
	lz = *(*int32)(unsafe.Add(a, _consts[5]))
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(lz) <= uint32(int32(uint32(fv-1)>>2)) {
		goto I
	}
	lA = *(*int32)(unsafe.Add(a, _consts[4]))
	fw = *(*int32)(unsafe.Add(a, uint32(lA+fv)))
	if fw != 0 {
		n = fw
		t = d
		goto f
	}
I:
	fx = 16
	fy = f + fx
	ba = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fz = fy + ba
	aE = fx
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = aE + f
	if uint32(fA) < uint32(fz) {
		goto c5
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if lG&64 == 0 {
		goto c6
	}
c7:
	i = f
al:
	if i == 0 {
		goto c8
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l3)))
	bc = *(*int32)(unsafe.Add(a, uint32(lK)+12))
	if bc == 0 {
		goto p
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	if lL != 0 {
		goto c9
	}
da:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if lS&64 != 0 {
		goto am
	}
	lT = *(*int32)(unsafe.Add(a, uint32(i)))
	fO = lT - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fO
	if fO != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto b
	}
am:
	fP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = 0
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF != fP {
		goto dc
	}
dd:
	if base.B2i32(uint32(fP) <= uint32(aF)) == 0 {
		goto de
	}
	lY = *(*int32)(unsafe.Add(a, _consts[0]))
	n = lY
	t = 1
	goto f
df:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if lo != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	goto d
J:
	lm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = lm
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	if fl&65280 == 0 {
		goto d
	}
	fm = 1
	ln = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ln + fm
	c = fm
	goto a
dg:
	k9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = *(*int32)(unsafe.Add(a, uint32(k9)+16))
	if aj == 0 {
		a7 = d
		goto K
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if la&4 != 0 {
		goto dh
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	le = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	fi = fh + (le|p)<<2
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if fj == -1 {
		goto L
	}
	a5 = fj + fh
	lf = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if p == lf {
		goto dj
	}
dk:
	fi = a5 + 12
	goto di
dl:
	ff = g + 3
	if uint32(a4) < 58 {
		goto dm
	}
	if a4 == 73 {
		b8 = ff
		goto W
	}
	c = d
	goto a
M:
	fe = cD + g
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+1)))
	if 9 < uint32((k8-48)&255) {
		c = d
		goto a
	}
	kc = fe + 1
	goto U
dn:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 47 < uint32(a4) {
		goto dl
	}
	if a4 != 46 {
		c = d
		goto a
	}
	cD = 3
	goto M
bb:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if k7 != 58 {
		c = d
		goto a
	}
	fd = g + 2
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32(O) <= 44 {
		goto do
	}
	if O == 45 {
		goto Z
	}
	if 10 <= uint32((O-48)&255) {
		c = d
		goto a
	}
	b6 = fd
	goto X
ba:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if k4 != 58 {
		c = d
		goto a
	}
	a3 = g + 2
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32(F) <= 47 {
		goto dp
	}
	if uint32(F) <= 73 {
		goto dq
	}
	if F != 78 {
		c = d
		goto a
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if k5 != 65 {
		c = d
		goto a
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if k6 != 78 {
		c = d
		goto a
	}
	ej = g + 4
	goto V
a6:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if k3 != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 2
	goto T
be:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kZ != 58 {
		c = d
		goto a
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((k0-48)&255) {
		c = d
		goto a
	}
	e9 = g + 2
	cz = 0
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz+g+3))))
	if uint32(cA) < 48 {
		c = d
		goto a
	}
	a2 = cz + 1
	if uint32(cA) < 58 {
		cz = a2
		goto dr
	}
	if cA != 58 {
		c = d
		goto a
	}
	cB = a2 + g
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(cB+3))))
	if k1 != 34 {
		c = d
		goto a
	}
	cC = e9
	v = 0
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if uint32((fa-48)&255) <= 9 {
		goto dt
	}
	if uint32(v) <= uint32(l2-g-a2-4) {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e9
	c = d
	goto a
bd:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kP != 58 {
		c = d
		goto a
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((kQ-48)&255) {
		c = d
		goto a
	}
	cu = g + 3
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if uint32(cv) < 48 {
		c = d
		goto a
	}
	eX = cu + 1
	if uint32(cv) < 58 {
		cu = eX
		goto du
	}
	if cv != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eX
	if l3 == 0 {
		c = d
		goto a
	}
	cw = g + 2
	a0 = 0
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if uint32((eY-48)&255) <= 9 {
		goto dw
	}
	if a0 == 0 {
		c = d
		goto a
	}
	eZ = a0 - 1
	e0 = 0
	kR = *(*int32)(unsafe.Add(a, uint32(l3)))
	L = kR + 32
	aB = eZ
	cx = eZ<<2 + 8
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = 0
	if base.B2i32(L == e1)|base.B2i32(aB < 1018) != 0 {
		goto dy
	}
	kS = *(*int32)(unsafe.Add(a, uint32(L)))
	if kS == 1018 {
		goto dz
	}
	e2 = 1
dA:
	e3 = 0
	if base.B2i32(e2 == e3)|base.B2i32(aB < e3) != 0 {
		N = e0
		goto an
	}
	kT = *(*int32)(unsafe.Add(a, uint32(L)))
	if kT <= aB {
		N = e0
		goto an
	}
	kU = *(*int32)(unsafe.Add(a, uint32(L+cx)))
	N = kU
an:
	if base.B2i32(N == 0)|base.B2i32(l0 == N) != 0 {
		c = d
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if e4 == 10 {
		goto dB
	}
	a1 = N
	e6 = e4
dC:
	if e6&255 != 8 {
		c = d
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a1)))
	kX = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kX
	*(*int32)(unsafe.Add(a, uint32(l0))) = cy
	if e7&65280 == 0 {
		goto d
	}
	e8 = 1
	kY = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = kY + e8
	c = e8
	goto a
a9:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kN != 58 {
		c = d
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32(ct) < 48 {
		c = d
		goto a
	}
	if ct == 48 {
		goto df
	}
	if 50 <= uint32(ct) {
		c = d
		goto a
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if kO != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 3
	goto d
a8:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kH != 58 {
		c = d
		goto a
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((kI-48)&255) {
		c = d
		goto a
	}
	eT = 4
	cq = g + eT
	eU = l2 - g - eT
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq-1))))
	if uint32(cr) < 48 {
		c = d
		goto a
	}
	eV = 1
	cs = cq + eV
	eW = eU - eV
	if uint32(cr) < 58 {
		cq = cs
		eU = eW
		goto dD
	}
	if cr != 58 {
		c = d
		goto a
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(cs-1))))
	if kJ != 123 {
		c = d
		goto a
	}
	m.StepsLeft = b - 1
	aA = Fn1919(m, g+2)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = cs
	kL = base.I32_div_s(eW, int32(2))
	if base.B2i32(l3 == 0)|base.B2i32(33554431 < uint32(aA))|base.B2i32(kL < aA) != 0 {
		c = d
		goto a
	}
	if aA == 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	ai = Fn4560(m, aA)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto b
	}
	if ai != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	c = d
	goto a
a7:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kE != 58 {
		c = d
		goto a
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((kF-48)&255) {
		c = d
		goto a
	}
	eN = g + 2
	eO = 4
	cm = g + eO
	eP = l2 - g - eO
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm-1))))
	if uint32(cn) < 48 {
		c = d
		goto a
	}
	eQ = 1
	eR = eP - eQ
	co = cm + eQ
	if uint32(cn) < 58 {
		cm = co
		eP = eR
		goto dE
	}
	if cn != 58 {
		c = d
		goto a
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(co-1))))
	if kG != 34 {
		c = d
		goto a
	}
	cp = eN
	E = 0
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if uint32((eS-48)&255) <= 9 {
		goto dG
	}
	if uint32(E) <= uint32(eR) {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eN
	c = d
	goto a
S:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kw != 58 {
		c = d
		goto a
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((kx-48)&255) {
		c = d
		goto a
	}
	ci = g + 3
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if uint32(cj) < 48 {
		c = d
		goto a
	}
	eF = ci + 1
	if uint32(cj) < 58 {
		ci = eF
		goto dH
	}
	if cj != 59 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eF
	if l3 == 0 {
		c = d
		goto a
	}
	ck = g + 2
	aZ = 0
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if uint32((eG-48)&255) <= 9 {
		goto dJ
	}
	if aZ == 0 {
		c = d
		goto a
	}
	eH = aZ - 1
	eI = 0
	ky = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = ky + 32
	az = eH
	cl = eH<<2 + 8
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = 0
	if base.B2i32(K == eJ)|base.B2i32(az < 1018) != 0 {
		goto dL
	}
	kz = *(*int32)(unsafe.Add(a, uint32(K)))
	if kz == 1018 {
		goto dM
	}
	eK = 1
dN:
	eL = 0
	if base.B2i32(eK == eL)|base.B2i32(az < eL) != 0 {
		p = eI
		goto ao
	}
	kA = *(*int32)(unsafe.Add(a, uint32(K)))
	if kA <= az {
		p = eI
		goto ao
	}
	kB = *(*int32)(unsafe.Add(a, uint32(K+cl)))
	p = kB
ao:
	if base.B2i32(p == 0)|base.B2i32(l0 == p) != 0 {
		c = d
		goto a
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if kD != 10 {
		goto dg
	}
	eM = *(*int32)(unsafe.Add(a, uint32(p)))
	if eM+8 != l0 {
		aC = eM
		goto J
	}
	c = d
	goto a
a4:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if kj == 82 {
		goto S
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l3)))
	et = *(*int32)(unsafe.Add(a, uint32(kk)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	if eu == 1018 {
		goto dO
	}
	cb = et
	cc = eu
dP:
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc + 1
	*(*int32)(unsafe.Add(a, uint32(cb+cc<<2+8))) = l0
	goto a5
dO:
	m.StepsLeft = b - 1
	ax = Fn5022(m, 4080)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl == 0 {
		*(*int64)(unsafe.Add(a, uint32(ax))) = 0
		km = *(*int32)(unsafe.Add(a, uint32(l3)))
		kn = *(*int32)(unsafe.Add(a, uint32(km)))
		*(*int32)(unsafe.Add(a, uint32(kn)+4)) = ax
		ko = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*int32)(unsafe.Add(a, uint32(ko))) = ax
		kp = *(*int32)(unsafe.Add(a, uint32(ax)))
		cb = ax
		cc = kp
		goto dP
	}
b:
	m.StepsLeft = b
	return 0
bc:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kt != 58 {
		c = d
		goto a
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((ku-48)&255) {
		c = d
		goto a
	}
	eA = g + 2
	cf = 0
	eB = 12
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+g+3))))
	if uint32(cg) < 48 {
		c = d
		goto a
	}
	eC = 1
	eD = eB - eC
	J = cf + eC
	if uint32(cg) < 58 {
		cf = J
		eB = eD
		goto dQ
	}
	if cg != 58 {
		c = d
		goto a
	}
	ah = J + g
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ah+3))))
	if base.B2i32(l3 == 0)|base.B2i32(kv != 34) != 0 {
		c = d
		goto a
	}
	ch = eA
	r = 0
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if uint32((eE-48)&255) <= 9 {
		goto dS
	}
	if uint32(r-1) < uint32(l2-g-J-4) {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eA
	c = d
	goto a
R:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kq != 58 {
		c = d
		goto a
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((kr-58)&255) < 246 {
		c = d
		goto a
	}
	cd = d
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = cd + 1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(g+cd+3))))
	if 245 < uint32((ev-58)&255) {
		cd = ay
		goto dT
	}
	h = 0
	if 11 <= uint32((ev-48)&255) {
		c = h
		goto a
	}
	ew = g + ay
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(ew+3))))
	if base.B2i32(l3 == 0)|base.B2i32(ks != 34) != 0 {
		c = h
		goto a
	}
	ex = g + 2
	ce = ex
	ag = 0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if uint32((ey-48)&255) <= 9 {
		goto dV
	}
	ez = l2 - g
	if uint32(ag-1) < uint32(ez-ay-4) {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ex
	c = h
	goto a
dV:
	ce = ce + 1
	ag = ag*10 + ey - 48
	goto dU
dS:
	ch = ch + 1
	r = r*10 + eE - 48
	goto dR
dJ:
	ck = ck + 1
	aZ = aZ*10 + eG - 48
	goto dI
dM:
	kC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	K = kC
	az = az - 1018
	cl = cl - 4072
	goto dK
dL:
	eK = base.B2i32(K != eJ)
	goto dN
dG:
	cp = cp + 1
	E = E*10 + eS - 48
	goto dF
dw:
	cw = cw + 1
	a0 = a0*10 + eY - 48
	goto dv
dz:
	kV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	L = kV
	aB = aB - 1018
	cx = cx - 4072
	goto dx
dy:
	e2 = base.B2i32(L != e1)
	goto dA
dB:
	e5 = *(*int32)(unsafe.Add(a, uint32(N)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+16)))
	a1 = e5 + 8
	e6 = kW
	goto dC
dt:
	cC = cC + 1
	v = v*10 + fa - 48
	goto ds
dp:
	if uint32(F) <= 44 {
		goto dW
	}
	switch F - 45 {
	case 0:
		goto dn
	default:
		cD = 2
		goto M
	case 2:
		c = d
		goto a
	}
dW:
	if F != 43 {
		c = d
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if fc == 46 {
		cD = 3
		goto M
	}
	if 9 < uint32((fc-48)&255) {
		c = d
		goto a
	}
	eo = g + 3
	goto G
dq:
	if uint32(F) < 58 {
		eo = a3
		goto G
	}
	if F != 73 {
		c = d
		goto a
	}
	b8 = a3
	goto W
do:
	if O != 43 {
		c = d
		goto a
	}
	goto Z
dm:
	eo = ff
	goto G
K:
	m.StepsLeft = b - 1
	P = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = 111669149697
	tV = *(*int64)(unsafe.Add(a, uint32(p)))
	lj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = fk
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = lj
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = tV
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(p))) = P
	if a7 == fk {
		aC = P
		goto J
	}
	m.StepsLeft = b - 1
	Fn3322(m, P+24, a7)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto b
	}
	ll = *(*int32)(unsafe.Add(a, uint32(p)))
	aC = ll
	goto J
dX:
	if a6 == 0 {
		a7 = d
		goto K
	}
	lh = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = lh
	goto K
N:
	goto dX
L:
	a6 = 0
	goto N
dh:
	lb = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if uint32(lb) <= uint32(p) {
		goto L
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	fg = lc + p<<4
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+8)))
	if ld != 0 {
		a6 = fg
		goto N
	}
	goto L
dj:
	lg = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if lg == 0 {
		a6 = a5
		goto N
	}
	goto dk
c1:
	*(*int32)(unsafe.Add(a, uint32(l1))) = a9
	c = h
	goto a
c2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = fn
	c = h
	goto a
c3:
	fr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD != fr {
		goto dZ
	}
d0:
	if base.B2i32(uint32(fr) <= uint32(aD)) == 0 {
		goto d1
	}
	lw = *(*int32)(unsafe.Add(a, _consts[0]))
	n = lw
	t = 1
	goto f
dZ:
	fs = 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(aD+(f+16)))))
	lt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ft)>>3)&28)+uint32(_consts[6])))
	if int32(uint32(lt)>>(uint(ft)%32))&fs != 0 {
		aD = aD + fs
		goto dY
	}
	goto d0
d1:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if lu&64 != 0 {
		c = h
		goto a
	}
	lv = *(*int32)(unsafe.Add(a, uint32(f)))
	fu = lv - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fu
	if fu != 0 {
		c = h
		goto a
	}
	s = h
	goto e
c5:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[7]))))
	if fB == lB {
		aE = aE + 1
		goto c4
	}
	m.StepsLeft = b - 1
	G = Fn5042(m, ba&-8+24)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto b
	}
	if G == 0 {
		i = 0
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 22
	fC = 16
	fD = G + fC
	fE = aE - fC
	if fE != 0 {
		goto d2
	}
d3:
	bb = aE
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = bb + f
	if uint32(fF) < uint32(fz) {
		goto d5
	}
	lF = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+fD))) = uint8(lF)
	i = G
	goto al
d2:
	base.MemoryCopy(m, fD, fy, fE)
	goto d3
d5:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(lD)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(G+bb))) = uint8(lE)
	bb = bb + 1
	goto d4
c6:
	lH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = lH + 1
	goto c7
c8:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if lI&64 != 0 {
		c = h
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(f)))
	fG = lJ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fG
	if fG == 0 {
		s = h
		goto e
	}
	c = h
	goto a
p:
	fV = *(*int32)(unsafe.Add(a, _consts[8]))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fW == 0 {
		goto d6
	}
	cJ = fW
d7:
	cK = *(*int32)(unsafe.Add(a, uint32(fV)+16))
	mc = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cK+(mc|cJ)<<2)))
	if fX == -1 {
		goto ap
	}
	cL = fX + cK
	fY = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if fY == i {
		cN = cL
		goto aq
	}
	bg = cL
	bh = fY
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if base.B2i32(bh == 0)|base.B2i32(md != cJ) != 0 {
		goto ar
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	me = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fZ != me {
		goto ar
	}
	m.StepsLeft = b - 1
	mf = Fn23700(m, bh+16, i+16, fZ)
	a = m.M
	b = m.StepsLeft
	if mf == 0 {
		cN = bg
		goto aq
	}
ar:
	f0 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if f0 == -1 {
		goto ap
	}
	cM = f0 + cK
	f1 = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	if f1 != i {
		bg = cM
		bh = f1
		goto d8
	}
	cN = cM
aq:
	cO = cN
d9:
	if cO == 0 {
		goto as
	}
	bi = *(*int32)(unsafe.Add(a, uint32(cO)))
	mg = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if mg&12 != 8 {
		goto as
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if mh&64 != 0 {
		n = bi
		t = d
		goto f
	}
	mi = *(*int32)(unsafe.Add(a, uint32(i)))
	f2 = mi - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f2
	if f2 == 0 {
		hw = bi
		goto ab
	}
	n = bi
	t = d
	goto f
ea:
	lZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+12))
	if l4 == 0 {
		goto p
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if l5&32 == 0 {
		goto p
	}
	l6 = *(*int32)(unsafe.Add(a, _consts[5]))
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(l6) <= uint32(int32(uint32(fT-1)>>2)) {
		goto p
	}
	l7 = *(*int32)(unsafe.Add(a, _consts[4]))
	bf = *(*int32)(unsafe.Add(a, uint32(l7+fT)))
	if bf == 0 {
		goto p
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if l8&64 != 0 {
		n = bf
		t = d
		goto f
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(i)))
	fU = l9 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fU
	if fU != 0 {
		n = bf
		t = d
		goto f
	}
	hw = bf
	goto ab
c9:
	fH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fH == 0 {
		goto eb
	}
	cE = fH
ec:
	cF = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cF+(lO|cE)<<2)))
	if fI == -1 {
		goto at
	}
	cG = fI + cF
	fJ = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	if fJ == i {
		cI = cG
		goto au
	}
	bd = cG
	be = fJ
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if base.B2i32(be == 0)|base.B2i32(lP != cE) != 0 {
		goto av
	}
	fK = *(*int32)(unsafe.Add(a, uint32(be)+12))
	lQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if fK != lQ {
		goto av
	}
	m.StepsLeft = b - 1
	lR = Fn23700(m, be+16, i+16, fK)
	a = m.M
	b = m.StepsLeft
	if lR == 0 {
		cI = bd
		goto au
	}
av:
	fL = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if fL == -1 {
		goto at
	}
	cH = fL + cF
	fM = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	if fM != i {
		bd = cH
		be = fM
		goto ed
	}
	cI = cH
au:
	fN = cI
ee:
	if fN != 0 {
		goto ea
	}
	goto da
eb:
	m.StepsLeft = b - 1
	lM = Fn4536(m, i)
	a = m.M
	b = m.StepsLeft
	lN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cE = lN
	goto ec
at:
	fN = 0
	goto ee
dc:
	fQ = 1
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aF+(f+16)))))
	lV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(fR)>>3)&28)+uint32(_consts[6])))
	if int32(uint32(lV)>>(uint(fR)%32))&fQ != 0 {
		aF = aF + fQ
		goto db
	}
	goto dd
de:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if lW&64 != 0 {
		c = h
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(f)))
	fS = lX - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fS
	if fS == 0 {
		s = h
		goto e
	}
	c = h
	goto a
as:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mj&32 != 0 {
		goto aw
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = 0
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG != f3 {
		goto eg
	}
eh:
	if uint32(f3) <= uint32(aG) {
		goto aw
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ml&64 != 0 {
		goto ax
	}
	mm = *(*int32)(unsafe.Add(a, uint32(i)))
	f6 = mm - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f6
	if f6 != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto b
	}
ax:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mo&64 != 0 {
		c = h
		goto a
	}
	mp = *(*int32)(unsafe.Add(a, uint32(f)))
	f7 = mp - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = f7
	if f7 == 0 {
		s = h
		goto e
	}
	c = h
	goto a
d6:
	m.StepsLeft = b - 1
	ma = Fn4536(m, i)
	a = m.M
	b = m.StepsLeft
	mb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cJ = mb
	goto d7
ap:
	cO = 0
	goto d9
aw:
	mq = 46097556
	mr = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = mr + 1
	m.StepsLeft = b - 1
	f8 = Fn3260(m, f, i, 0)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto b
	}
	mt = 46097556
	mu = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = mu - 1
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if mv&64 != 0 {
		goto ay
	}
	mw = *(*int32)(unsafe.Add(a, uint32(i)))
	f9 = mw - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f9
	if f9 != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn4982(m, i)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto b
	}
ay:
	my = *(*int32)(unsafe.Add(a, _consts[9]))
	if my != 0 {
		goto ei
	}
	if f8 != 0 {
		n = f8
		t = d
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	if Q == 0 {
		goto az
	}
	cP = *(*int32)(unsafe.Add(a, _consts[11]))
	if Q == cP {
		goto az
	}
	H = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	mB = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if H != mB {
		goto aA
	}
	gb = 16
	cQ = 0
	if H == cQ {
		cU = cQ
		goto aB
	}
	cR = Q + gb
	cS = cP + gb
	gc = H
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if gd == ge {
		goto ek
	}
	cU = gd - ge
aB:
	if cU != 0 {
		goto aA
	}
az:
	mC = *(*int32)(unsafe.Add(a, _consts[0]))
	n = mC
	t = 1
	goto f
eg:
	f4 = 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+(f+16)))))
	mk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f5)>>3)&28)+uint32(_consts[6])))
	if int32(uint32(mk)>>(uint(f5)%32))&f4 != 0 {
		aG = aG + f4
		goto ef
	}
	goto eh
ei:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mz&64 != 0 {
		c = h
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(f)))
	ga = mA - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ga
	if ga == 0 {
		s = h
		goto e
	}
	c = h
	goto a
aA:
	gg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if gg&64 != 0 {
		goto el
	}
	m.StepsLeft = b - 1
	aH = Fn5030(m, H&-8+24)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH))) = 94489280513
	gh = aH + 16
	if H != 0 {
		goto em
	}
en:
	mE = 0
	*(*uint8)(unsafe.Add(a, uint32(H+gh))) = uint8(mE)
	gi = aH
	gj = 22
eo:
	if gj&64 != 0 {
		goto ep
	}
	gk = 262
eq:
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = gk
	mF = 46097556
	mG = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = f
	mH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, _consts[3])) = mG + 1
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = gi
	if mH&64 != 0 {
		goto er
	}
	gl = 262
es:
	*(*int32)(unsafe.Add(a, uint32(e)+248)) = gl
	gm = e + 264
	m.StepsLeft = b - 1
	mI = Fn3253(m, 0, e+280, gm, 1, e+240)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto b
	}
	mK = 46097556
	mL = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = mL - 1
	m.StepsLeft = b - 1
	Fn4698(m, gm)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto b
	}
	mN = *(*int32)(unsafe.Add(a, _consts[9]))
	if mN != 0 {
		goto et
	}
	mS = 46097556
	mT = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = mT + 1
	m.StepsLeft = b - 1
	cV = Fn3261(m, f)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto b
	}
	if cV == 0 {
		goto eu
	}
	gp = cV
ev:
	mY = 46097556
	mZ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = mZ - 1
	m.StepsLeft = b - 1
	Fn4698(m, e+280)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto b
	}
	n = gp
	t = base.B2i32(cV == 0)
	goto f
ek:
	cT = 1
	gf = gc - cT
	if gf != 0 {
		cR = cR + cT
		cS = cS + cT
		gc = gf
		goto ej
	}
	cU = cQ
	goto aB
el:
	gi = Q
	gj = gg
	goto eo
em:
	base.MemoryCopy(m, gh, Q+16, H)
	goto en
ep:
	gk = 6
	goto eq
er:
	gl = 6
	goto es
et:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if mO&64 != 0 {
		goto aC
	}
	mP = *(*int32)(unsafe.Add(a, uint32(f)))
	gn = mP - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = gn
	if gn != 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn4982(m, f)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto b
	}
aC:
	m.StepsLeft = b - 1
	Fn4698(m, e+280)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto b
	}
	goto m
eu:
	mV = *(*int32)(unsafe.Add(a, uint32(e)+280))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = mV
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8536066, e+128)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto b
	}
	mX = *(*int32)(unsafe.Add(a, _consts[0]))
	gp = mX
	goto ev
cz:
	*(*int32)(unsafe.Add(a, uint32(l1))) = gq
	c = d
	goto a
cA:
	*(*int32)(unsafe.Add(a, uint32(l1))) = gr
	c = d
	goto a
cB:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if m3 == 58 {
		goto ew
	}
	bl = r - 1
	cW = 0
	bm = ah + 5
	if base.B2i32(bm&3 == cW)|base.B2i32(bl == cW) != 0 {
		S = bm
		T = bl
		aI = base.B2i32(bl != cW)
		goto y
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if m4 == 58 {
		ak = bm
		al = bl
		goto n
	}
	bn = r - 2
	cX = 0
	bo = ah + 6
	if base.B2i32(bo&3 == cX)|base.B2i32(bn == cX) != 0 {
		S = bo
		T = bn
		aI = base.B2i32(bn != cX)
		goto y
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if m5 == 58 {
		ak = bo
		al = bn
		goto n
	}
	gs = 3
	bp = r - gs
	cY = 0
	bq = ah + 7
	if base.B2i32(bq&gs == cY)|base.B2i32(bp == cY) != 0 {
		S = bq
		T = bp
		aI = base.B2i32(bp != cY)
		goto y
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if m6 == 58 {
		ak = bq
		al = bp
		goto n
	}
	gt = r - 4
	S = ah + 8
	T = gt
	aI = base.B2i32(gt != 0)
	goto y
ew:
	ak = R
	al = r
	goto n
cC:
	br = S
	cZ = T
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(br)))
	gu = m8 ^ 976894522
	gv = -2139062144
	if (16843008-gu|gu)&gv != gv {
		ak = br
		al = cZ
		goto n
	}
	gw = 4
	gx = br + gw
	c0 = cZ - gw
	if 3 < uint32(c0) {
		br = gx
		cZ = c0
		goto ex
	}
	gy = gx
	c1 = c0
	goto cD
cF:
	bt = bs
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = r
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8972594, e+144)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto b
	}
	c = d
	goto a
cI:
	base.MemoryCopy(m, k+16, R, aJ)
	goto cJ
cK:
	base.MemoryCopy(m, l+16, aJ+R+1, bu)
	goto cL
cZ:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if nX&64 != 0 {
		goto aD
	}
	nY = *(*int32)(unsafe.Add(a, uint32(k)))
	gW = nY - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gW
	if gW != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn4982(m, k)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto b
	}
aD:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if n0&64 != 0 {
		goto aE
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(l)))
	gX = n1 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gX
	if gX != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn4982(m, l)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto b
	}
aE:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if n3 == 11 {
		goto ey
	}
ez:
	c8 = *(*int32)(unsafe.Add(a, uint32(U)))
	ob = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gY
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ob
	*(*int32)(unsafe.Add(a, uint32(l0))) = c8
	if gY&65280 == 0 {
		goto d
	}
	gZ = 1
	oc = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = oc + gZ
	c = gZ
	goto a
cN:
	gG = 1
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(aK+(k+16)))))
	ne = *(*int32)(unsafe.Add(a, uint32(int32(uint32(gH)>>3)&28)+uint32(_consts[6])))
	if int32(uint32(ne)>>(uint(gH)%32))&gG != 0 {
		aK = aK + gG
		goto cM
	}
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bj + 6
	nh = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	ni = Fn737(m, l0, nh)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto b
	}
	nk = *(*int32)(unsafe.Add(a, _consts[1]))
	if nk != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn858(m, l0, k)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = l
	nm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if nm&64 != 0 {
		goto eA
	}
	gI = 262
eB:
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	nn = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	no = *(*int32)(unsafe.Add(a, uint32(nn)+56))
	m.StepsLeft = b - 1
	np = m.T0[no].(func(*base.Module, int32) int32)(m, gJ)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	nr = Fn4595(m, np, 8676173, 26, e+320)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto b
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if nt&64 != 0 {
		goto d
	}
	nu = *(*int32)(unsafe.Add(a, uint32(k)))
	gK = nu - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gK
	if gK != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn4982(m, k)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto b
	}
	goto d
eA:
	gI = 6
	goto eB
cQ:
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = k
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8736020, e+160)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto b
	}
	goto o
cR:
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = k
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8603175, e+176)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto b
	}
	goto o
af:
	bv = am + 132
	goto ag
cS:
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	if gN != 0 {
		bv = gN
		goto ag
	}
	goto cT
cU:
	m.StepsLeft = b - 1
	nI = Fn4536(m, l)
	a = m.M
	b = m.StepsLeft
	nJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c2 = nJ
	goto cV
ah:
	c7 = 0
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = k
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8824850, e+192)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto b
	}
	goto o
ey:
	n4 = 46097556
	n5 = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = n5 + 1
	n6 = *(*int32)(unsafe.Add(a, uint32(U)+24))
	m.StepsLeft = b - 1
	n7 = Fn3252(m, U, n6)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto b
	}
	n9 = 46097556
	oa = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = oa - 1
	if n7 == -1 {
		goto m
	}
	goto ez
cv:
	if uint32(l2) <= uint32(w) {
		goto ac
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if g1 != 92 {
		g5 = w
		g6 = g1
		goto aF
	}
	g2 = 0
	bz = g2
	bA = g2
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bA == 2 {
		g5 = w + 2
		g6 = bz
		goto aF
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+(w+1)))))
	g3 = bB - 48
	if uint32(g3&255) <= 9 {
		goto eD
	}
	g4 = bz<<4 + bB
	if uint32((bB-97)&255) <= 5 {
		c9 = g4 - 87
		goto aG
	}
	if 5 < uint32((bB-65)&255) {
		goto ac
	}
	c9 = g4 - 55
aG:
	bz = c9
	bA = bA + 1
	goto eC
aF:
	*(*uint8)(unsafe.Add(a, uint32(by+g0))) = uint8(g6)
	g7 = 1
	w = g5 + g7
	by = by + g7
	goto cu
eD:
	c9 = g3 | bz<<4
	goto aG
cw:
	m.StepsLeft = b - 1
	Fn4982(m, B)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	c = d
	goto a
cx:
	m.StepsLeft = b - 1
	Fn4982(m, B)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
	c = d
	goto a
co:
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = dc
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8640777, e+224)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto b
	}
	c = d
	goto a
eE:
	hq = *(*int32)(unsafe.Add(a, uint32(l3)))
	oV = *(*int32)(unsafe.Add(a, uint32(hq)+20))
	*(*int32)(unsafe.Add(a, uint32(hq)+20)) = oV - 1
	goto m
q:
	goto eE
r:
	m.StepsLeft = b - 1
	oR = Fn1916(m, aN, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto b
	}
	if oR == 0 {
		goto q
	}
	if bC == 1 {
		goto aH
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l1)))
	ho = oT - 1
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho))))
	if base.B2i32(hp == 59)|base.B2i32(hp == 125) != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ho
	goto q
z:
	oN = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	aM = Fn4606(m, ai, oN)
	a = m.M
	b = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto b
	}
	oP = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if oP == 1 {
		aN = aM
		goto r
	}
	m.StepsLeft = b - 1
	Fn1920(m, l3, aM)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 1
	aN = aM
	goto r
cq:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = hc
	hd = e + 320
	m.StepsLeft = b - 1
	op = Fn1916(m, hd, l1, l2, hc)
	a = m.M
	b = m.StepsLeft
	oq = m.ExcPending
	if oq != 0 {
		goto b
	}
	if op == 0 {
		goto eF
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(e)+328)))
	switch os - 4 {
	case 0:
		goto eG
	default:
	case 2:
		goto eH
	}
	m.StepsLeft = b - 1
	Fn4698(m, e+320)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto b
	}
	goto q
eF:
	m.StepsLeft = b - 1
	Fn4698(m, hd)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto b
	}
	goto q
eH:
	V = *(*int32)(unsafe.Add(a, uint32(e)+320))
	dd = int32(*(*int8)(unsafe.Add(a, uint32(V)+16)))
	if 57 < dd {
		bF = V
		goto A
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if dd <= 47 {
		goto eI
	}
eJ:
	bD = V + 16
	he = e + 296
	aL = 0
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	df = base.B2i32(ov == 45)
	dg = int32(*(*int8)(unsafe.Add(a, uint32(bD+df))))
	if base.B2i32(dg == 48)&base.B2i32(2 <= uint32(de)) != 0 {
		ao = aL
		goto h
	}
	hf = de - df
	hg = 10
	if base.B2i32(hg < hf)|base.B2i32(hf == hg)&base.B2i32(51 <= dg) != 0 {
		ao = aL
		goto h
	}
	an = dg - 48
	bE = df + 1
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = an
	if de == bE {
		goto eL
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(bD+bE))))
	hh = (ox - 48) & 255
	if 9 < uint32(hh) {
		ao = aL
		goto h
	}
	an = an*10 + hh
	bE = bE + 1
	goto eK
eG:
	ot = *(*int32)(unsafe.Add(a, uint32(e)+320))
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = ot
	goto z
eM:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+329)))
	if oG == 0 {
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(e)+320))
	oH = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = oH - 1
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl
	if hl != 0 {
		goto z
	}
	oI = *(*int32)(unsafe.Add(a, uint32(e)+320))
	m.StepsLeft = b - 1
	Fn4982(m, oI)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto b
	}
	goto z
A:
	m.StepsLeft = b - 1
	ap = Fn4593(m, ai, bF)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto b
	}
	oA = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if oA != 1 {
		goto eN
	}
eO:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+329)))
	if oC == 0 {
		aN = ap
		goto r
	}
	hi = *(*int32)(unsafe.Add(a, uint32(e)+320))
	oD = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = oD - 1
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	if hj != 0 {
		aN = ap
		goto r
	}
	oE = *(*int32)(unsafe.Add(a, uint32(e)+320))
	m.StepsLeft = b - 1
	Fn4982(m, oE)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto b
	}
	aN = ap
	goto r
eI:
	if dd != 45 {
		bF = V
		goto A
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(V)+17)))
	if uint32((ou-58)&255) < 246 {
		bF = V
		goto A
	}
	goto eJ
eP:
	if ao != 0 {
		goto eM
	}
	oy = *(*int32)(unsafe.Add(a, uint32(e)+320))
	bF = oy
	goto A
h:
	goto eP
eL:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ow == 45 {
		goto eQ
	}
	if an < 0 {
		ao = aL
		goto h
	}
eR:
	ao = 1
	goto h
eQ:
	if an-1 < 0 {
		ao = aL
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = 0 - an
	goto eR
eN:
	m.StepsLeft = b - 1
	Fn1920(m, l3, ap)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 1
	goto eO
aH:
	oU = *(*int32)(unsafe.Add(a, _consts[1]))
	if oU != 0 {
		goto q
	}
	bC = bC - 1
	goto cp
cf:
	*(*int32)(unsafe.Add(a, uint32(l1))) = hr
	c = d
	goto a
cg:
	*(*int32)(unsafe.Add(a, uint32(l1))) = hs
	c = d
	goto a
ch:
	m.StepsLeft = b - 1
	oY = Fn4547(m, ht, v)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto b
	}
	bG = oY
	goto ad
ci:
	m.StepsLeft = b - 1
	aq = Fn5044(m, v, 1, 24)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto b
	}
	if aq == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aq))) = 94489280513
	hu = aq + 16
	if v != 0 {
		goto eS
	}
eT:
	o1 = 0
	*(*uint8)(unsafe.Add(a, uint32(hu+v))) = uint8(o1)
	dj = aq
	goto ck
eS:
	base.MemoryCopy(m, hu, ht, v)
	goto eT
cj:
	o2 = *(*int32)(unsafe.Add(a, _consts[11]))
	bG = o2
	goto ad
cl:
	hv = 6
	goto cm
bR:
	o9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = o9
	hx = 0
	m.StepsLeft = b - 1
	pa = Fn545(m, hx, hx, 8747376, e+112)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto b
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pc&64 != 0 {
		c = h
		goto a
	}
	pd = *(*int32)(unsafe.Add(a, uint32(f)))
	hy = pd - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hy
	if hy == 0 {
		s = h
		goto e
	}
	c = h
	goto a
bS:
	pe = *(*int32)(unsafe.Add(a, uint32(l3)))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(pe)+28)))
	m.StepsLeft = b - 1
	x = Fn1921(m, a8+6, l1)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2-aO < 2 {
		u = h
		goto g
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if ph != 58 {
		u = h
		goto g
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+1)))
	if pi != 123 {
		goto eU
	}
	aP = aO + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	hz = l2 - aP
	hA = 0
	if base.B2i32(x < hz)&base.B2i32(hA <= x) == hA {
		goto eV
	}
	hB = x + aP
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(hB))))
	if pk != 125 {
		goto eW
	}
	if pf&1 != 0 {
		goto eX
	}
	hE = *(*int32)(unsafe.Add(a, uint32(n)+268))
	if hE != 0 {
		goto eY
	}
	pv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = pv
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8537120, e)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto b
	}
	px = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != px {
		u = h
		goto g
	}
	m.StepsLeft = b - 1
	py = Fn737(m, l0, n)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto b
	}
eZ:
	pA = *(*int32)(unsafe.Add(a, _consts[1]))
	if pA == 0 {
		goto aI
	}
	u = h
g:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pG&64 != 0 {
		c = u
		goto a
	}
	pH = *(*int32)(unsafe.Add(a, uint32(f)))
	hF = pH - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hF
	if hF == 0 {
		s = u
		goto e
	}
	c = u
	goto a
eU:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aO + 1
	u = h
	goto g
eV:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hz
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8439232, e+16)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto b
	}
	u = h
	goto g
eW:
	*(*int32)(unsafe.Add(a, uint32(l1))) = hB
	u = h
	goto g
aI:
	dk = 1
	pE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = pE + x + dk
	if t == 0 {
		u = dk
		goto g
	}
	m.StepsLeft = b - 1
	Fn858(m, l0, f)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto b
	}
	u = dk
	goto g
eY:
	m.StepsLeft = b - 1
	pB = m.T0[hE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, n, aP, x, l3)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto b
	}
	pD = *(*int32)(unsafe.Add(a, _consts[1]))
	if pB|pD != 0 {
		u = h
		goto g
	}
	goto aI
eX:
	m.StepsLeft = b - 1
	ar = Fn5044(m, x, 1, 24)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto b
	}
	if ar == 0 {
		u = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ar))) = 94489280513
	hC = ar + 16
	if x != 0 {
		goto e0
	}
e1:
	pm = 0
	*(*uint8)(unsafe.Add(a, uint32(hC+x))) = uint8(pm)
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 262
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = ar
	m.StepsLeft = b - 1
	pn = Fn737(m, l0, n)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto b
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)))
	pp = *(*int32)(unsafe.Add(a, uint32(hD)+20))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+56))
	m.StepsLeft = b - 1
	pr = m.T0[pq].(func(*base.Module, int32) int32)(m, hD)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	pt = Fn4595(m, pr, 8746611, 33, e+320)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto b
	}
	goto eZ
e0:
	base.MemoryCopy(m, hC, aP, x)
	goto e1
bT:
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8802133, 0)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto b
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pJ&64 != 0 {
		c = h
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(f)))
	hG = pK - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hG
	if hG == 0 {
		s = h
		goto e
	}
	c = h
	goto a
bU:
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pN&64 != 0 {
		c = h
		goto a
	}
	pO = *(*int32)(unsafe.Add(a, uint32(f)))
	hI = pO - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hI
	if hI == 0 {
		s = h
		goto e
	}
	c = h
	goto a
bV:
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pQ&64 != 0 {
		c = h
		goto a
	}
	pR = *(*int32)(unsafe.Add(a, uint32(f)))
	hJ = pR - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hJ
	if hJ == 0 {
		s = h
		goto e
	}
	c = h
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH + 1
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pT&64 != 0 {
		c = h
		goto a
	}
	pU = *(*int32)(unsafe.Add(a, uint32(f)))
	hK = pU - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hK
	if hK == 0 {
		s = h
		goto e
	}
	c = h
	goto a
bX:
	pV = *(*int32)(unsafe.Add(a, uint32(n)+236))
	dl = base.B2i32(pV != 0)
	goto bY
bZ:
	pX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = pX
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8996430, e+96)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto b
	}
	dm = 0
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if pZ&64 != 0 {
		c = dm
		goto a
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(f)))
	hM = p0 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hM
	if hM == 0 {
		s = dm
		goto e
	}
	c = dm
	goto a
b0:
	dn = 0
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p3&64 != 0 {
		c = dn
		goto a
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(f)))
	hN = p4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hN
	if hN == 0 {
		s = dn
		goto e
	}
	c = dn
	goto a
b1:
	do = 0
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p6&64 != 0 {
		c = do
		goto a
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(f)))
	hO = p7 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	if hO != 0 {
		c = do
		goto a
	}
	s = do
	goto e
b2:
	m.StepsLeft = b - 1
	Fn858(m, l0, f)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto b
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn4982(m, W)
	a = m.M
	b = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto b
	}
	c = dp
	goto a
x:
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if qX == 10 {
		goto e2
	}
	id = l0
e3:
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	qZ = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	*(*int32)(unsafe.Add(a, uint32(ie)+4)) = qZ | 256
	m.StepsLeft = b - 1
	ig = Fn1914(m, l3)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ig)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(ig))) = W
	goto m
b5:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = dr
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8640777, e+32)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto b
	}
	goto x
e4:
	ic = *(*int32)(unsafe.Add(a, uint32(l3)))
	qW = *(*int32)(unsafe.Add(a, uint32(ic)+20))
	*(*int32)(unsafe.Add(a, uint32(ic)+20)) = qW - 1
	goto x
s:
	goto e4
t:
	m.StepsLeft = b - 1
	qS = Fn1916(m, aS, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto b
	}
	if qS == 0 {
		goto s
	}
	if bI == 1 {
		goto aJ
	}
	qU = *(*int32)(unsafe.Add(a, uint32(l1)))
	ia = qU - 1
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ia))))
	if base.B2i32(ib == 59)|base.B2i32(ib == 125) != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ia
	goto s
B:
	qO = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	aR = Fn4606(m, W, qO)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto b
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if qQ == 1 {
		aS = aR
		goto t
	}
	m.StepsLeft = b - 1
	Fn1920(m, l3, aR)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 1
	aS = aR
	goto t
b7:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = hS
	hT = e + 320
	m.StepsLeft = b - 1
	qh = Fn1916(m, hT, l1, l2, hS)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto b
	}
	if qh == 0 {
		goto e5
	}
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+328)))
	switch qk - 4 {
	case 0:
		goto e6
	default:
	case 2:
		goto e7
	}
	m.StepsLeft = b - 1
	Fn4698(m, e+320)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto b
	}
	goto s
e5:
	m.StepsLeft = b - 1
	Fn4698(m, hT)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto b
	}
	goto s
e7:
	X = *(*int32)(unsafe.Add(a, uint32(e)+320))
	ds = int32(*(*int8)(unsafe.Add(a, uint32(X)+16)))
	if 57 < ds {
		bL = X
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if ds <= 47 {
		goto e8
	}
e9:
	bJ = X + 16
	hU = e + 296
	aQ = 0
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	du = base.B2i32(qn == 45)
	dv = int32(*(*int8)(unsafe.Add(a, uint32(bJ+du))))
	if base.B2i32(dv == 48)&base.B2i32(2 <= uint32(dt)) != 0 {
		at = aQ
		goto i
	}
	hV = dt - du
	hW = 10
	if base.B2i32(hW < hV)|base.B2i32(hV == hW)&base.B2i32(51 <= dv) != 0 {
		at = aQ
		goto i
	}
	as = dv - 48
	bK = du + 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = as
	if dt == bK {
		goto fb
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+bK))))
	hX = (qp - 48) & 255
	if 9 < uint32(hX) {
		at = aQ
		goto i
	}
	as = as*10 + hX
	bK = bK + 1
	goto fa
e6:
	ql = *(*int32)(unsafe.Add(a, uint32(e)+320))
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = ql
	goto B
fc:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+329)))
	if qy == 0 {
		goto B
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+320))
	qz = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = qz - 1
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1
	if h1 != 0 {
		goto B
	}
	qA = *(*int32)(unsafe.Add(a, uint32(e)+320))
	m.StepsLeft = b - 1
	Fn4982(m, qA)
	a = m.M
	b = m.StepsLeft
	qB = m.ExcPending
	if qB != 0 {
		goto b
	}
	goto B
C:
	m.StepsLeft = b - 1
	au = Fn4593(m, W, bL)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto b
	}
	qs = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if qs != 1 {
		goto fd
	}
fe:
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+329)))
	if qu == 0 {
		aS = au
		goto t
	}
	hY = *(*int32)(unsafe.Add(a, uint32(e)+320))
	qv = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = qv - 1
	*(*int32)(unsafe.Add(a, uint32(hY))) = hZ
	if hZ != 0 {
		aS = au
		goto t
	}
	qw = *(*int32)(unsafe.Add(a, uint32(e)+320))
	m.StepsLeft = b - 1
	Fn4982(m, qw)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto b
	}
	aS = au
	goto t
e8:
	if ds != 45 {
		bL = X
		goto C
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if uint32((qm-58)&255) < 246 {
		bL = X
		goto C
	}
	goto e9
ff:
	if at != 0 {
		goto fc
	}
	qq = *(*int32)(unsafe.Add(a, uint32(e)+320))
	bL = qq
	goto C
i:
	goto ff
fb:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if qo == 45 {
		goto fg
	}
	if as < 0 {
		at = aQ
		goto i
	}
fh:
	at = 1
	goto i
fg:
	if as-1 < 0 {
		at = aQ
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0 - as
	goto fh
fd:
	m.StepsLeft = b - 1
	Fn1920(m, l3, au)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 1
	goto fe
b8:
	qG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = qG + 8
	goto b9
ca:
	dx = *(*int32)(unsafe.Add(a, uint32(h3)+8))
	if dx != 0 {
		goto fi
	}
fj:
	m.StepsLeft = b - 1
	av = Fn5022(m, 4088)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(av))) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(l3)))
	qI = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if qI == 0 {
		goto fk
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*int32)(unsafe.Add(a, uint32(qJ)+4)) = av
fl:
	qK = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(qK)+8)) = av
	qL = *(*int32)(unsafe.Add(a, uint32(av)))
	bN = qL
	bO = av
fm:
	dz = bO + 8
	dA = bN
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dA < bN+2 {
		goto fo
	}
	Y = dz + bN<<4
	goto cb
fi:
	h4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if h4 < 254 {
		bN = h4
		bO = dx
		goto fm
	}
	goto fj
fk:
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = av
	goto fl
fo:
	h5 = 4
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(dz+dA<<(uint(h5)%32))+8)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	h8 = h7 + 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = h8
	*(*int32)(unsafe.Add(a, uint32(dz+h7<<(uint(h5)%32))+12)) = h6
	dA = h8
	goto fn
cc:
	qN = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = qN + 1
	goto cd
aJ:
	qV = *(*int32)(unsafe.Add(a, _consts[1]))
	if qV != 0 {
		goto s
	}
	bI = bI - 1
	goto b6
e2:
	qY = *(*int32)(unsafe.Add(a, uint32(l0)))
	id = qY + 8
	goto e3
by:
	ij = ii + 44
	q2 = *(*int32)(unsafe.Add(a, _consts[12]))
	Z = *(*int32)(unsafe.Add(a, uint32(q2)+272))
	ik = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if ik == 0 {
		goto fp
	}
	dC = ik
fq:
	dD = *(*int32)(unsafe.Add(a, uint32(ij)+16))
	q5 = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	il = *(*int32)(unsafe.Add(a, uint32(dD+(q5|dC)<<2)))
	if il == -1 {
		goto aK
	}
	dE = il + dD
	im = *(*int32)(unsafe.Add(a, uint32(dE)+20))
	if im == Z {
		dG = dE
		goto aL
	}
	bP = dE
	bQ = im
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if base.B2i32(bQ == 0)|base.B2i32(q6 != dC) != 0 {
		goto aM
	}
	in = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	q7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if in != q7 {
		goto aM
	}
	m.StepsLeft = b - 1
	q8 = Fn23700(m, bQ+16, Z+16, in)
	a = m.M
	b = m.StepsLeft
	if q8 == 0 {
		dG = bP
		goto aL
	}
aM:
	io = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	if io == -1 {
		goto aK
	}
	dF = io + dD
	ip = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if ip != Z {
		bP = dF
		bQ = ip
		goto fr
	}
	dG = dF
aL:
	iq = dG
fs:
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dH = q9
	dI = base.B2i32(iq != 0)
	goto bz
fp:
	m.StepsLeft = b - 1
	q3 = Fn4536(m, Z)
	a = m.M
	b = m.StepsLeft
	q4 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dC = q4
	goto fq
aK:
	iq = 0
	goto fs
l:
	bS = -1
	goto H
ft:
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = q
	m.StepsLeft = b - 1
	Fn4977(m, 1, 8968527, y+16)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto b
	}
	goto l
fu:
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	m.StepsLeft = b - 1
	Fn4977(m, 1, 8968527, y)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto b
	}
	goto l
fv:
	*(*int64)(unsafe.Add(a, uint32(y)+36)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = q
	m.StepsLeft = b - 1
	Fn4977(m, 1, 8968527, y+32)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto b
	}
	goto l
bA:
	rg = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(rg) < uint32(q) {
		goto fw
	}
fx:
	m.StepsLeft = b - 1
	rh = Fn4564(m, j, is, 1)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto b
	}
	if rh != -1 {
		goto v
	}
	bS = -1
	goto H
fw:
	if 9 <= uint32(q) {
		goto fy
	}
	iu = 8
fz:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = iu
	goto fx
fy:
	if 33554432 < uint32(q) {
		goto fv
	}
	iu = int32(2) << (uint(base.I32_clz(q-1)^31) % 32)
	goto fz
bB:
	rj = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(q) <= uint32(rj) {
		goto v
	}
	if 9 <= uint32(q) {
		goto fA
	}
	bR = 8
fB:
	iv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if rk&128 != 0 {
		goto fC
	}
	ix = iv << 2
	iy = 4
	rn = *(*int32)(unsafe.Add(a, uint32(j)+20))
	m.StepsLeft = b - 1
	ro = Fn5046(m, iw+ix, bR<<(uint(iy)%32)|8, rn<<(uint(iy)%32)-ix)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto b
	}
	dJ = ro
fD:
	if dJ == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = bR
	rq = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = dJ - rq<<2
	goto v
fA:
	if 33554432 < uint32(q) {
		goto fu
	}
	bR = int32(2) << (uint(base.I32_clz(q-1)^31) % 32)
	goto fB
fC:
	m.StepsLeft = b - 1
	rl = Fn5037(m, iw+iv<<2, bR<<4|8)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto b
	}
	dJ = rl
	goto fD
bC:
	if 33554432 < uint32(q) {
		goto ft
	}
	aU = int32(2) << (uint(base.I32_clz(q-1)^31) % 32)
	goto bD
bE:
	m.StepsLeft = b - 1
	ru = Fn4980(m, iA)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto b
	}
	dK = ru
	goto bF
bG:
	base.MemoryCopy(m, iB, iz, iC)
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn23726(m, iD)
	a = m.M
	b = m.StepsLeft
	goto bJ
w:
	if dI == 0 {
		c = aT
		goto a
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if tC == 10 {
		goto fE
	}
	jG = l0
fF:
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	tE = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	*(*int32)(unsafe.Add(a, uint32(jH)+4)) = tE | 256
	c = aT
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = dM
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8640777, e+80)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto b
	}
	goto w
fG:
	jF = *(*int32)(unsafe.Add(a, uint32(l3)))
	tB = *(*int32)(unsafe.Add(a, uint32(jF)+20))
	*(*int32)(unsafe.Add(a, uint32(jF)+20)) = tB - 1
	goto w
c:
	goto fG
j:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+296))
	i0 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if i0 == 0 {
		goto fH
	}
	d0 = i0
fI:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	rW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(d1+(rW|d0)<<2)))
	if i1 == -1 {
		goto aN
	}
	d2 = i1 + d1
	i2 = *(*int32)(unsafe.Add(a, uint32(d2)+20))
	if i2 == aa {
		d4 = d2
		goto aO
	}
	bX = d2
	bY = i2
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rX = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	if base.B2i32(bY == 0)|base.B2i32(rX != d0) != 0 {
		goto aP
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	rY = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if i3 != rY {
		goto aP
	}
	m.StepsLeft = b - 1
	rZ = Fn23700(m, bY+16, aa+16, i3)
	a = m.M
	b = m.StepsLeft
	if rZ == 0 {
		d4 = bX
		goto aO
	}
aP:
	i4 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if i4 == -1 {
		goto aN
	}
	d3 = i4 + d1
	i5 = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	if i5 != aa {
		bX = d3
		bY = i5
		goto fJ
	}
	d4 = d3
aO:
	ab = d4
fK:
	if ab != 0 {
		goto fL
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	i7 = Fn1922(m, r4, e+296)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto b
	}
	if i7 == 0 {
		goto fM
	}
	if i7 < 0 {
		goto c
	}
fN:
	su = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	aV = Fn4593(m, j, su)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto b
	}
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if sw == 12 {
		je = aV
		goto aQ
	}
	jd = 0
	sx = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if sx == 1 {
		o = aV
		C = jd
		goto O
	}
	d9 = aV
	jq = jd
fO:
	m.StepsLeft = b - 1
	Fn1920(m, l3, d9)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto b
	}
	ea = d9
	jr = jq
fP:
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = 1
	o = ea
	C = jr
O:
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+305)))
	if sV == 0 {
		goto aR
	}
	js = *(*int32)(unsafe.Add(a, uint32(e)+296))
	sW = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = sW - 1
	*(*int32)(unsafe.Add(a, uint32(js))) = jt
	if jt != 0 {
		goto aR
	}
	sX = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	Fn4982(m, sX)
	a = m.M
	b = m.StepsLeft
	sY = m.ExcPending
	if sY != 0 {
		goto b
	}
aR:
	m.StepsLeft = b - 1
	sZ = Fn1916(m, o, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto b
	}
	if sZ == 0 {
		goto fQ
	}
	if C == 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	ta = Fn3327(m, C, o, 1)
	a = m.M
	b = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto b
	}
	if ta == 0 {
		goto fR
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if tl == 10 {
		goto fS
	}
	to = *(*int32)(unsafe.Add(a, uint32(l3)))
	jA = *(*int32)(unsafe.Add(a, uint32(to)+16))
	if jA == 0 {
		goto fT
	}
	jC = jA
fU:
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = C
	m.StepsLeft = b - 1
	tx = Fn4604(m, jC, o, e+320)
	a = m.M
	b = m.StepsLeft
	ty = m.ExcPending
	if ty != 0 {
		goto b
	}
aS:
	if bT == 1 {
		goto aT
	}
	tz = *(*int32)(unsafe.Add(a, uint32(l1)))
	jD = tz - 1
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if base.B2i32(jE == 59)|base.B2i32(jE == 125) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jD
	goto c
bM:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = iG
	iH = e + 296
	m.StepsLeft = b - 1
	rF = Fn1916(m, iH, l1, l2, iG)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto b
	}
	if rF == 0 {
		goto fV
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+304)))
	rI = *(*int32)(unsafe.Add(a, uint32(l3)))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI)+28)))
	if rJ == 1 {
		goto fW
	}
	if dN == 6 {
		goto j
	}
fX:
	if dN == 4 {
		goto fY
	}
	m.StepsLeft = b - 1
	Fn4698(m, e+296)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto b
	}
	goto c
fV:
	m.StepsLeft = b - 1
	Fn4698(m, iH)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto b
	}
	goto c
fW:
	if dN != 6 {
		goto fX
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)+296))
	iI = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	switch iI - 26 {
	case 0:
		goto fZ
	case 1:
		goto f0
	default:
	}
	if iI != 33 {
		goto j
	}
	dR = bU + 16
	dS = 8746611
	iO = 33
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if iP == iQ {
		goto f2
	}
	iS = iP - iQ
f3:
	if iS != 0 {
		goto j
	}
aU:
	m.StepsLeft = b - 1
	Fn4698(m, e+296)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto b
	}
	goto c
fZ:
	dU = bU + 16
	dV = 8676173
	iT = 26
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if iU == iV {
		goto f5
	}
	iX = iU - iV
f6:
	if iX != 0 {
		goto j
	}
	goto aU
f0:
	dO = bU + 16
	dP = 8697508
	iJ = 27
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if iK == iL {
		goto f8
	}
	iN = iK - iL
f9:
	if iN == 0 {
		goto aU
	}
	goto j
f8:
	dQ = 1
	iM = iJ - dQ
	if iM != 0 {
		dO = dO + dQ
		dP = dP + dQ
		iJ = iM
		goto f7
	}
	iN = 0
	goto f9
f2:
	dT = 1
	iR = iO - dT
	if iR != 0 {
		dR = dR + dT
		dS = dS + dT
		iO = iR
		goto f1
	}
	iS = 0
	goto f3
f5:
	dW = 1
	iW = iT - dW
	if iW != 0 {
		dU = dU + dW
		dV = dV + dW
		iT = iW
		goto f4
	}
	iX = 0
	goto f6
fY:
	m.StepsLeft = b - 1
	Fn4716(m, e+296)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto b
	}
	goto j
bN:
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = rQ + 8
	goto bO
bP:
	rT = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = rT + 1
	goto bQ
aQ:
	A = *(*int32)(unsafe.Add(a, uint32(je)))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(z)+15)))
	if sy&64 != 0 {
		goto ga
	}
	sG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+184))
	jk = *(*int32)(unsafe.Add(a, uint32(sH+(A-(z+32))>>2)))
	if jk != 0 {
		aX = jk
		goto aV
	}
	jl = *(*int32)(unsafe.Add(a, uint32(z)+16))
	sI = *(*int32)(unsafe.Add(a, uint32(jl)+108))
	sJ = *(*int32)(unsafe.Add(a, uint32(jl)+104))
	b0 = sJ
	d7 = sI * 24
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d7 == 0 {
		goto gc
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(b0+8))))
	if sK != 0 {
		goto gd
	}
ge:
	jn = 24
	b0 = b0 + jn
	d7 = d7 - jn
	goto gb
fH:
	m.StepsLeft = b - 1
	rU = Fn4536(m, aa)
	a = m.M
	b = m.StepsLeft
	rV = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	d0 = rV
	goto fI
aN:
	ab = 0
	goto fK
fL:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if r0 == 12 {
		je = ab
		goto aQ
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	i6 = Fn1922(m, r1, e+296)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto b
	}
	if 0 < i6 {
		goto fN
	}
	if i6 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1920(m, l3, ab)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 1
	o = ab
	C = 0
	goto O
fM:
	d5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	i8 = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	if i8&8192 != 0 {
		goto gf
	}
	if i8&32768 != 0 {
		goto aW
	}
	sg = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	si = Fn4819(m, sh, e+320, e+316, 0)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = sg
	sk = *(*int32)(unsafe.Add(a, uint32(e)+316))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = sk
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8758147, e+48)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto b
	}
	sm = *(*int32)(unsafe.Add(a, _consts[9]))
	if sm == 0 {
		goto aW
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+305)))
	if sn == 0 {
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e)+296))
	so = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = so - 1
	*(*int32)(unsafe.Add(a, uint32(jb))) = jc
	if jc != 0 {
		goto c
	}
	sp = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	Fn4982(m, sp)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto b
	}
	goto c
gf:
	r6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	r7 = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	r8 = Fn4819(m, r7, e+320, e+316, 0)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = r6
	sa = *(*int32)(unsafe.Add(a, uint32(e)+316))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = sa
	m.StepsLeft = b - 1
	Fn4521(m, 0, 8514885, e - -64)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto b
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+305)))
	if sc == 0 {
		goto c
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+296))
	sd = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = sd - 1
	*(*int32)(unsafe.Add(a, uint32(i9))) = ja
	if ja != 0 {
		goto c
	}
	se = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	Fn4982(m, se)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto b
	}
	goto c
aW:
	sr = *(*int32)(unsafe.Add(a, uint32(e)+296))
	m.StepsLeft = b - 1
	ss = Fn4590(m, j, sr, 46101488)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto b
	}
	o = ss
	C = 0
	goto O
P:
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if sT == 0 {
		ea = A
		jr = b1
		goto fP
	}
	d9 = A
	jq = b1
	goto fO
aX:
	b1 = 0
	goto P
aV:
	sM = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if sM&33554431 == 0 {
		goto aX
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if sN == 10 {
		goto gg
	}
gh:
	sQ = *(*int32)(unsafe.Add(a, uint32(l3)))
	jp = *(*int32)(unsafe.Add(a, uint32(sQ)+16))
	if jp == 0 {
		b1 = aX
		goto P
	}
	m.StepsLeft = b - 1
	sR = Fn4613(m, jp, A)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto b
	}
	b1 = aX
	goto P
aY:
	if d8 == 0 {
		goto aX
	}
	aX = d8
	goto aV
ga:
	aw = z
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = (A - aw - 32) >> 4
	if d6 < 0 {
		goto aZ
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	sz = *(*int32)(unsafe.Add(a, uint32(jf)+24))
	if sz <= d6 {
		goto aZ
	}
	sA = *(*int32)(unsafe.Add(a, uint32(jf)+184))
	jg = *(*int32)(unsafe.Add(a, uint32(sA+d6<<2)))
	if jg == 0 {
		jj = aw
		goto a0
	}
	bZ = jg
Q:
	d8 = bZ
	goto aY
a0:
	m.StepsLeft = b - 1
	sF = Fn4421(m, jj, A)
	a = m.M
	b = m.StepsLeft
	bZ = sF
	goto Q
gj:
	sD = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+184))
	ji = *(*int32)(unsafe.Add(a, uint32(sE+(A-aW-32)>>2)))
	if ji != 0 {
		bZ = ji
		goto Q
	}
	jj = aW
	goto a0
aZ:
	jh = 0
	sB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if sB < jh {
		bZ = jh
		goto Q
	}
	m.StepsLeft = b - 1
	aW = Fn4424(m, aw)
	a = m.M
	b = m.StepsLeft
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+15)))
	if sC&64 != 0 {
		aw = aW
		goto gi
	}
	goto gj
gk:
	d8 = jo
	goto aY
a1:
	goto gk
gc:
	jo = 0
	goto a1
gd:
	jm = *(*int32)(unsafe.Add(a, uint32(b0)))
	sL = *(*int32)(unsafe.Add(a, uint32(jm)))
	if sL == A-z {
		jo = jm
		goto a1
	}
	goto ge
gg:
	sO = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	Fn3328(m, sO+24, aX)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto b
	}
	goto gh
fQ:
	if C == 0 {
		goto c
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+32))
	s3 = *(*int32)(unsafe.Add(a, uint32(C)))
	b2 = s2 + (s3-32)&-16
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if s4 != 0 {
		goto gl
	}
gm:
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	s6 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ju
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s6
	*(*int32)(unsafe.Add(a, uint32(o))) = b3
	if ju&65280 == 0 {
		goto a2
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if jv&15 != 8 {
		goto gn
	}
	jw = 0
gp:
	if jw == 0 {
		goto gq
	}
	m.StepsLeft = b - 1
	Fn4702(m, o)
	a = m.M
	b = m.StepsLeft
	s8 = m.ExcPending
	if s8 != 0 {
		goto b
	}
a2:
	s9 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = s9
	goto c
gl:
	m.StepsLeft = b - 1
	Fn1920(m, l3, o)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto b
	}
	goto gm
gn:
	jw = jv & 128
	goto gp
gq:
	s7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = s7 + 1
	goto a2
fR:
	tc = *(*int32)(unsafe.Add(a, uint32(z)+16))
	td = *(*int32)(unsafe.Add(a, uint32(tc)+32))
	te = *(*int32)(unsafe.Add(a, uint32(C)))
	b4 = td + (te-32)&-16
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if tf != 0 {
		goto gr
	}
gs:
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	th = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = jx
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = th
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if jx&65280 == 0 {
		goto a3
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if jy&15 != 8 {
		goto gt
	}
	jz = 0
gu:
	if jz == 0 {
		goto gv
	}
	m.StepsLeft = b - 1
	Fn4702(m, o)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto b
	}
a3:
	tk = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = tk
	goto c
gr:
	m.StepsLeft = b - 1
	Fn1920(m, l3, o)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto b
	}
	goto gs
gt:
	jz = jy & 128
	goto gu
gv:
	ti = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ti + 1
	goto a3
fS:
	tm = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn3322(m, tm+24, C)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto b
	}
	goto aS
fT:
	m.StepsLeft = b - 1
	tp = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	tq = m.ExcPending
	if tq != 0 {
		goto b
	}
	tr = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(tr)+16)) = tp
	ts = *(*int32)(unsafe.Add(a, uint32(l3)))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+16))
	jB = 0
	m.StepsLeft = b - 1
	Fn4555(m, tt, 8, jB, jB)
	a = m.M
	b = m.StepsLeft
	tu = m.ExcPending
	if tu != 0 {
		goto b
	}
	tv = *(*int32)(unsafe.Add(a, uint32(l3)))
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+16))
	jC = tw
	goto fU
aT:
	tA = *(*int32)(unsafe.Add(a, _consts[1]))
	if tA != 0 {
		goto c
	}
	bT = bT - 1
	goto bL
fE:
	tD = *(*int32)(unsafe.Add(a, uint32(l0)))
	jG = tD + 8
	goto fF
bp:
	jL = jK
	goto bq
br:
	jM = jK
	goto bs
bt:
	jX = jP
	jY = 0
	goto bw
k:
	j2 = 8870413
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if j3 == 0 {
		goto gw
	}
	kh = 3
	ek = g + kh
	b9 = j2
	el = kh
	em = j3
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = 0
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if base.B2i32(el == j4)|(base.B2i32(em != j5)|base.B2i32(j5 == j4)) != 0 {
		j8 = b9
		j9 = em
		goto gy
	}
	en = 1
	j6 = b9 + en
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if j7 != 0 {
		ek = ek + en
		b9 = j6
		el = el - en
		em = j7
		goto gx
	}
	j8 = j6
	j9 = 0
gy:
	ka = j8
	kb = j9
gz:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(ka))))
	if kb-tS != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4503599627370496
	goto d
bn:
	if j1 != 78 {
		goto k
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if tO != 65 {
		goto k
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if tP != 78 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto d
gw:
	ka = j2
	kb = 0
	goto gz
bl:
	if uint32(D) <= 46 {
		goto gA
	}
	if D == 47 {
		c = d
		goto a
	}
	if D != 58 {
		ac = ac + 1
		goto bk
	}
	c = d
	goto a
gA:
	if D == 46 {
		kc = ac
		goto U
	}
	c = d
	goto a
bm:
	if D == 69 {
		ae = ac
		goto u
	}
	if D != 59 {
		c = d
		goto a
	}
	er = ac
	goto E
bj:
	if uint32(ad) <= 69 {
		goto gB
	}
	if ad != 101 {
		c = d
		goto a
	}
	ae = aY
	goto u
gB:
	if ad == 69 {
		ae = aY
		goto u
	}
	c = d
	goto a
F:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	if uint32((tT-58)&255) < 246 {
		c = d
		goto a
	}
	ke = ae + 2
	goto bg
bf:
	if ca != 43 {
		c = d
		goto a
	}
	goto F
	goto F
}
func Fn4496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	e = Fn4495(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	f = m.ExcPending
	if f != 0 {
		m.StepsLeft = a
		return 0
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return e
}
func Fn6264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, w, x, c, y, z, A, R, p, d, S, B, C, D, q, E int32
	var F, f, h, T, G, e, r, U, i, s, H, j, g, I, J, k int32
	var K, L, l, n, N, o, t, O, P, V, u, W, X, Q, Y int32
	_ = T
	v = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 1073741823-v < l1 {
		goto d
	}
	w = 4
	x = l1 + v
	if x <= w {
		goto g
	}
	c = x
h:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if y == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if l2 == 0 {
		goto j
	}
	if p == c {
		goto c
	}
	t = c
k:
	O = 0
	m.StepsLeft = a - 1
	P = Fn11757(m, y, t<<2, 9059171, O)
	b = m.M
	a = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if P == 0 {
		u = O
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = P
c:
	u = 1
e:
	m.StepsLeft = a
	return u
d:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8657158)
	b = m.M
	a = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Q = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 114, Q, Q)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
g:
	c = w
	goto h
i:
	z = 0
	m.StepsLeft = a - 1
	A = Fn11755(m, c<<2, 9059171, z)
	b = m.M
	a = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = A
	if A == 0 {
		u = z
		goto e
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = c
	goto c
a:
	m.StepsLeft = a
	return 0
j:
	if c <= p {
		goto c
	}
	d = p
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 1073741822 < d {
		goto b
	}
	if 3758096384 <= uint32(d-268435456) {
		goto m
	}
	B = 0
	C = d >> 31
	D = d ^ C - C
	q = 5
	E = base.I32_div_u_s(D, q)
	F = D - E*q
	f = B - F
	h = F - q
	T = base.B2i32(f <= h)
	if f <= h {
		goto n
	}
	G = B
o:
	if f <= h {
		goto p
	}
	e = f << 1
q:
	r = -5 - e
	U = base.B2i32(e <= r)
	i = G - E<<2 - U
	s = i + i
	H = base.B2i32(i < 0) ^ base.B2i32(s < i)
	if H != 0 {
		goto r
	}
	j = s
s:
	if e <= r {
		goto t
	}
	g = e << 1
u:
	I = -5 - g
	if g <= I {
		goto v
	}
	k = j
	K = g << 1
w:
	if H != 0 {
		goto b
	}
	if K <= -5 {
		goto x
	}
	l = k
y:
	if d < 0 {
		n = l
		goto f
	}
	if l == -2147483648 {
		goto b
	}
	n = 0 - l
f:
	N = 1073741823
	if N <= n {
		goto z
	}
	o = n
A:
	if o < c {
		d = o
		goto l
	}
	t = o
	goto k
b:
	goto d
m:
	S = base.I32_div_s(d<<3, int32(5))
	n = S
	goto f
n:
	G = -2
	goto o
p:
	e = f - h
	goto q
r:
	j = s>>31 ^ -2147483648
	goto s
t:
	g = e - r
	goto u
v:
	J = j - 1
	if j <= J {
		goto b
	}
	k = J
	K = g - I
	goto w
x:
	L = k - 1
	if k <= L {
		goto b
	}
	l = L
	goto y
z:
	o = N
	goto A
}
func Fn6267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, q, r, e, s, t, u, v, f, w, x, y, g, c, h, i int32
	var j, k, l, z, A, n, o, p int32
	d = 0
	if l0 == d {
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0)))
	if t == 1073741823 {
		goto c
	}
	m.StepsLeft = a - 1
	x = Fn6264(m, l0, 1, 0)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto d
	}
	p = d
e:
	m.StepsLeft = a
	return p
b:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8431372)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786690, e, e)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return 0
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8431372)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 114, f, f)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
d:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = 0
	if base.B2i32(l2 < c)&base.B2i32(h <= l2) == h {
		goto f
	}
	i = 2
	j = l2 << (uint(i) % 32)
	k = (c - l2) << (uint(i) % 32)
	if k != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	*(*int32)(unsafe.Add(b, uint32(z+j))) = l1
	A = *(*int32)(unsafe.Add(b, uint32(l0)))
	n = A
i:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	o = n + 1
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	p = o
	goto e
f:
	*(*int32)(unsafe.Add(b, uint32(g+c<<2))) = l1
	n = c
	goto i
g:
	l = g + j
	base.MemoryCopy(m, l+4, l, k)
	goto h
}
func Fn6273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	d = Fn6267(m, l0, l1, c)
	b = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn6356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, aW, i, aa, b, t, c, ab, e, f, g, r, aX, aY, C, ac int32
	var aZ, a0, ad, a1, Q, a2, ae, a3, af, a4, ag, a5, ah, a6, a7, ai int32
	var a8, a9, aj, ak, al, ba, bb, y, am, bc, an, bd, ao, ap, be, bf int32
	var bg, bh, R, aq, D, bi, bj, ar, as, E, at, au, bk, bl, av, aw int32
	var bm, bn, ax, ay, bo, bp, az, aA, bq, br, bs, bt, bu, bv, aB, bw int32
	var w, aC, z, bx, J, aD, K, by, aE, aF, S, L, aG, aH, aI, aJ int32
	var F, aK, x, A, T, bz, bA, aL, G, N, O, aM, U, bB, bC, bD int32
	var V, aN, W, X, Y, aO, bE, bF, aP, aQ, bG, bH, bI, bJ, bK, bL int32
	var s, u, bM, P, aR, aS, bN, j, h, k, l, n, o, p, q, aT int32
	var bO, Z, aU, bP, bQ, bR, aV, v int32
	var bS, bT, bU, bV, bW, H, bX, bY, bZ, b0, b1, I, b2 int64
	var b3, b4, b5 float64
	_ = bx
	B = 0
	aW = m.G0
	i = aW - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if aa != 0 {
		goto o
	}
p:
	if l1 != 0 {
		goto g
	}
q:
	aT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = bO - 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = base.B2i32(uint32(Z) < uint32(aT))
	if uint32(aT) <= uint32(Z) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
g:
	aU = 0
	m.StepsLeft = d - 1
	bP = Fn6357(m, l0, l1, i+12, l2, aU)
	a = m.M
	d = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP == 0 {
		v = aU
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = bR - aV
	v = aV
c:
	m.G0 = i + 16
	m.StepsLeft = d
	return v
o:
	b = l6
	t = aa
	c = l5 + 1
	ab = B
	e = B
	f = -1
	g = B
	r = B
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if l1 == 0 {
		goto s
	}
t:
	C = base.I32_extend8_s(t)
	switch ab - 1 {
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
	default:
	}
	if t&255 != 37 {
		goto A
	}
	ad = 1
B:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = a1
	k = c + 1
	l = ad
	n = e
	o = f
	p = g
	q = r
a:
	if h&255 != 0 {
		b = j
		t = h
		c = k
		ab = l
		e = n
		f = o
		g = p
		r = q
		goto r
	}
	goto p
s:
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aY) <= uint32(aX) {
		goto q
	}
	goto t
h:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = bN
	k = aR
	l = 4
	n = e
	o = aS
	p = g
	q = r
	goto a
z:
	R = t & 255
	switch R - 37 {
	case 0:
		goto C
	default:
		s = c
		u = b
	case 32:
		goto D
	case 34:
		goto E
	case 51:
		goto F
	case 62:
		goto G
	case 63, 68:
		goto H
	case 64:
		ax = e
		goto i
	case 65:
		goto I
	case 66:
		az = e
		goto j
	case 73:
		goto J
	case 74, 80, 83:
		ar = e
		goto k
	case 75:
		goto K
	case 78:
		goto L
	case 82:
		goto M
	}
d:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	P = 0
	j = u
	h = bM
	k = s + 1
	l = P
	n = P
	o = -1
	p = P
	q = P
	goto a
y:
	y = 6
	switch t&255 - 76 {
	case 0:
		goto N
	default:
		j = b
		h = t
		k = c
		l = y
		n = e
		o = f
		p = g
		q = r
		goto a
	case 28:
		goto O
	case 30, 37:
		goto P
	case 32:
		goto Q
	case 46:
		goto R
	}
x:
	if uint32(C-48) < 10 {
		goto S
	}
	al = 5
	if t&255 != 42 {
		goto T
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	j = b + 4
	h = ba
	k = c + 1
	l = al
	n = e
	o = bb
	p = g
	q = r
	goto a
w:
	if t&255 != 46 {
		goto U
	}
	aR = c + 1
	aS = f
	goto h
v:
	if uint32(C-48) < 10 {
		goto V
	}
	ai = 3
	if t&255 != 42 {
		goto W
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	j = b + 4
	h = a8
	k = c + 1
	l = ai
	n = e
	o = f
	p = a9
	q = r
	goto a
u:
	switch t&255 - 32 {
	case 0:
		goto X
	default:
		j = b
		h = t
		k = c
		l = 2
		n = e
		o = f
		p = g
		q = r
		goto a
	case 3:
		goto Y
	case 11:
		goto Z
	case 13:
		goto aa
	case 16:
		goto ab
	}
A:
	ac = 0
	m.StepsLeft = d - 1
	aZ = Fn6357(m, l0, l1, i+12, l2, C)
	a = m.M
	d = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ == 0 {
		v = ac
		goto c
	}
	ad = ac
	goto B
b:
	m.StepsLeft = d
	return 0
ab:
	ah = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = a6
	k = c + ah
	l = ah
	n = e | 16
	o = f
	p = g
	q = r
	goto a
Y:
	ag = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = a5
	k = c + ag
	l = ag
	n = e | 8
	o = f
	p = g
	q = r
	goto a
X:
	af = 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = a4
	k = c + af
	l = af
	n = e | 4
	o = f
	p = g
	q = r
	goto a
Z:
	ae = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = a3
	k = c + ae
	l = ae
	n = e | 2
	o = f
	p = g
	q = r
	goto a
aa:
	Q = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = a2
	k = c + Q
	l = Q
	n = e | Q
	o = f
	p = g
	q = r
	goto a
V:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = a7
	k = c + 1
	l = 2
	n = e
	o = f
	p = C + g*10 - 48
	q = r
	goto a
W:
	j = b
	h = t
	k = c
	l = ai
	n = e
	o = f
	p = g
	q = r
	goto a
U:
	j = b
	h = t
	k = c
	l = 5
	n = e
	o = f
	p = g
	q = r
	goto a
S:
	aj = 0
	if aj < f {
		goto ac
	}
	ak = aj
ad:
	aR = c + 1
	aS = C + ak*10 - 48
	goto h
ac:
	ak = f
	goto ad
T:
	j = b
	h = t
	k = c
	l = al
	n = e
	o = f
	p = g
	q = r
	goto a
R:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = bh
	k = c + 1
	l = y
	n = e
	o = f
	p = g
	q = 5
	goto a
N:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = bg
	k = c + 1
	l = y
	n = e
	o = f
	p = g
	q = 3
	goto a
P:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = bf
	k = c + 1
	l = y
	n = e
	o = f
	p = g
	q = 4
	goto a
Q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bd = base.B2i32(an == 108)
	if an == 108 {
		goto ae
	}
	ao = 2
af:
	ap = c + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	j = b
	h = be
	k = ap + 1
	l = y
	n = e
	o = f
	p = g
	q = ao
	goto a
O:
	am = 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = b
	h = bc
	k = c + am
	l = y
	n = e
	o = f
	p = g
	q = am
	goto a
ae:
	ao = 4
	goto af
M:
	s = c + 1
	u = b
	goto d
C:
	m.StepsLeft = d - 1
	bK = Fn6357(m, l0, l1, i+12, l2, 37)
	a = m.M
	d = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	if bK != 0 {
		s = c
		u = b
		goto d
	}
	v = 0
	goto c
J:
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	s = c
	u = b + 4
	goto d
K:
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = d - 1
	bG = Fn6358(m, l0, l1, i+12, l2, b2, 16, g, f, e|8)
	a = m.M
	d = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if bG != 0 {
		goto ag
	}
	v = 0
	goto c
L:
	bv = base.B2i32(0 <= f)
	if 0 <= f {
		goto ah
	}
	aB = 2147483647
ai:
	if l1|bv == 0 {
		goto aj
	}
	w = aB
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if aC != 0 {
		goto al
	}
	z = 8911135
am:
	bx = base.B2i32(w < 0)
	if w < 0 {
		goto an
	}
	J = w
ao:
	if J == 0 {
		S = z
		goto l
	}
	aD = J
	K = z
ap:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if by == 0 {
		S = K
		goto l
	}
	aE = 1
	aF = aD - aE
	if aF != 0 {
		aD = aF
		K = K + aE
		goto ap
	}
	S = J + z
l:
	L = S - z
	aG = g - L
	aH = 0
	if aH < aG {
		goto aq
	}
	aI = aH
ar:
	aJ = 0
	if aJ <= g {
		goto as
	}
	F = aJ
at:
	if F^2147483647 <= w {
		goto au
	}
	aK = F + w
av:
	if w < 0 {
		goto aw
	}
	x = aK
ax:
	if e&1 != 0 {
		goto ay
	}
	A = F
az:
	if A <= 0 {
		goto aA
	}
	T = 0
aB:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if T == x {
		goto aC
	}
	m.StepsLeft = d - 1
	bz = Fn6357(m, l0, l1, i+12, l2, 32)
	a = m.M
	d = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if bz == 0 {
		goto aD
	}
	aL = T + 1
	if A != aL {
		T = aL
		goto aB
	}
	G = A
	N = 0
m:
	if L == 0 {
		W = G
		goto n
	}
	O = G
	aM = L
	U = z
aE:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(0 <= x)&base.B2i32(x <= O) != 0 {
		W = O
		goto n
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	m.StepsLeft = d - 1
	bC = Fn6357(m, l0, l1, i+12, l2, bB)
	a = m.M
	d = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	if bC == 0 {
		goto aF
	}
	V = 1
	aN = aM - V
	if aN != 0 {
		O = O + V
		aM = aN
		U = U + V
		goto aE
	}
	W = G + L
n:
	X = b + 4
	if 0 <= N {
		s = c
		u = X
		goto d
	}
	Y = W
	aO = N
aG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if base.B2i32(0 <= x)&base.B2i32(x <= Y) != 0 {
		s = c
		u = X
		goto d
	}
	m.StepsLeft = d - 1
	bE = Fn6357(m, l0, l1, i+12, l2, 32)
	a = m.M
	d = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE == 0 {
		goto aH
	}
	aP = 1
	aQ = aO + aP
	if aQ != 0 {
		Y = Y + aP
		aO = aQ
		goto aG
	}
	s = c
	u = X
	goto d
G:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	m.StepsLeft = d - 1
	bt = Fn6357(m, l0, l1, i+12, l2, bs)
	a = m.M
	d = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if bt != 0 {
		goto aI
	}
	v = 0
	goto c
j:
	aA = (b + 7) & -8
	b5 = *(*float64)(unsafe.Add(a, uint32(aA)))
	m.StepsLeft = d - 1
	bq = Fn6359(m, l0, l1, i+12, l2, b5, g, f, az, 2)
	a = m.M
	d = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if bq != 0 {
		goto aJ
	}
	v = 0
	goto c
E:
	az = e | 32
	goto j
i:
	ay = (b + 7) & -8
	b4 = *(*float64)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = d - 1
	bo = Fn6359(m, l0, l1, i+12, l2, b4, g, f, ax, 1)
	a = m.M
	d = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bo != 0 {
		goto aK
	}
	v = 0
	goto c
D:
	ax = e | 32
	goto i
I:
	av = 0
	aw = (b + 7) & -8
	b3 = *(*float64)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = d - 1
	bm = Fn6359(m, l0, l1, i+12, l2, b3, g, f, e, av)
	a = m.M
	d = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm == 0 {
		v = av
		goto c
	}
	s = c
	u = aw + 8
	goto d
k:
	switch r - 1 {
	case 0:
		goto aL
	case 1:
		goto aM
	default:
	case 3:
		goto aN
	case 4:
		goto aO
	}
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	E = b + 4
	I = b1
e:
	if R == 117 {
		goto aP
	}
	at = 16
aQ:
	if R == 111 {
		goto aR
	}
	au = at
aS:
	m.StepsLeft = d - 1
	bk = Fn6358(m, l0, l1, i+12, l2, I, au, g, f, ar|64)
	a = m.M
	d = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		s = c
		u = E
		goto d
	}
	v = 0
	goto c
F:
	ar = e | 32
	goto k
H:
	switch r - 1 {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	case 3:
		goto aV
	case 4:
		goto aW
	}
	bW = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	D = b + 4
	H = bW
f:
	m.StepsLeft = d - 1
	bi = Fn6358(m, l0, l1, i+12, l2, H, 10, g, f, e)
	a = m.M
	d = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if bi != 0 {
		s = c
		u = D
		goto d
	}
	v = 0
	goto c
aW:
	bV = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	D = b + 4
	H = bV
	goto f
aV:
	aq = (b + 7) & -8
	bU = *(*int64)(unsafe.Add(a, uint32(aq)))
	D = aq + 8
	H = bU
	goto f
aU:
	bT = int64(*(*int32)(unsafe.Add(a, uint32(b))))
	D = b + 4
	H = bT
	goto f
aT:
	bS = int64(*(*int16)(unsafe.Add(a, uint32(b))))
	D = b + 4
	H = bS
	goto f
aO:
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	E = b + 4
	I = b0
	goto e
aN:
	as = (b + 7) & -8
	bZ = *(*int64)(unsafe.Add(a, uint32(as)))
	E = as + 8
	I = bZ
	goto e
aM:
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	E = b + 4
	I = bY
	goto e
aL:
	bX = int64(*(*uint16)(unsafe.Add(a, uint32(b))))
	E = b + 4
	I = bX
	goto e
aP:
	at = 10
	goto aQ
aR:
	au = 8
	goto aS
aK:
	s = c
	u = ay + 8
	goto d
aJ:
	s = c
	u = aA + 8
	goto d
aI:
	s = c
	u = b + 4
	goto d
ah:
	aB = f
	goto ai
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = bw
	goto ak
al:
	z = aC
	goto am
an:
	J = -1
	goto ao
aq:
	aI = aG
	goto ar
as:
	F = aI
	goto at
au:
	aK = 2147483647
	goto av
aw:
	x = w
	goto ax
ay:
	A = 0 - F
	goto az
aA:
	G = 0
	N = A
	goto m
aC:
	G = x
	N = A - x
	goto m
aD:
	v = 0
	goto c
aF:
	v = 0
	goto c
aH:
	v = 0
	goto c
ag:
	s = c
	u = b + 4
	goto d
}
func Fn6357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d, s, e, j, h, k, i, t, g, l, n, u, v, f, o int32
	var w, p, x, q, c int32
	r = l4
	d = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1|s == d {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(j) < uint32(e) {
		c = d
		goto a
	}
	if base.B2i32(l1 == 0)|base.B2i32(e != j) != 0 {
		f = e
		goto b
	}
	if 2147482623 < uint32(e) {
		c = d
		goto a
	}
	h = e + 1024
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	n = Fn11757(m, k, h, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	if n == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = v
b:
	o = 1
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(w) <= uint32(f) {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto f
	}
	q = p
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(q+f))) = uint8(r)
	c = o
a:
	m.StepsLeft = b
	return c
e:
	m.StepsLeft = b - 1
	i = Fn11754(m, h, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if i == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		c = d
		goto a
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, i, l, g)
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = g
	goto b
c:
	m.StepsLeft = b
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = x
	goto g
}
func Fn6358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, Y, d, z, f, e, g, A, h, Z, i, c, j, B, C, k int32
	var aa, D, E, F, l, G, t, n, H, ab, ac, I, J, u, ad, ae int32
	var K, v, L, af, ag, N, O, P, o, Q, w, R, ah, ai, S, T int32
	var p, aj, ak, al, U, am, an, V, W, x int32
	var q, y, r, X int64
	s = 0
	Y = m.G0
	d = Y - 32
	m.G0 = d
	if l8&64 != 0 {
		q = l4
		f = s
		e = 1
		goto c
	}
	if l4 < 0 {
		goto e
	}
	if l8&2 != 0 {
		goto f
	}
	z = l8 & 4
	q = l4
	f = z << 3
	e = base.B2i32(z == 0)
c:
	if s < l7 {
		goto g
	}
	g = 0
h:
	if l8&32 != 0 {
		goto i
	}
	A = 8654594
j:
	y = base.I64_extend_i32_u(l5)
	r = q
	h = s
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	X = base.I64_div_u_s(r, y)
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(A+base.I32_wrap_i64(r-X*y)))))
	*(*uint8)(unsafe.Add(b, uint32(h+d))) = uint8(Z)
	i = h + 1
	if uint64(r) < uint64(y) {
		goto l
	}
	if uint32(h) < 25 {
		r = X
		h = i
		goto k
	}
l:
	if i == 26 {
		goto m
	}
	c = i
n:
	j = 0
	*(*uint8)(unsafe.Add(b, uint32(d+c))) = uint8(j)
	if l5 == 8 {
		goto o
	}
	B = 9059171
p:
	if l5 == 16 {
		goto q
	}
	C = B
r:
	if l8&8 != 0 {
		goto s
	}
	k = 9059171
t:
	m.StepsLeft = a - 1
	aa = Fn23713(m, k)
	b = m.M
	a = m.StepsLeft
	if c < g {
		goto u
	}
	D = c
v:
	E = l6 - base.B2i32(e == j) - (aa + D)
	F = 0
	if F < E {
		goto w
	}
	l = F
x:
	G = l8 & 16
	if G != 0 {
		goto y
	}
	t = l
z:
	if l8&1 != 0 {
		goto A
	}
	n = t
B:
	if 0 < n {
		goto C
	}
	u = n
D:
	if e == 0 {
		goto E
	}
F:
	K = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if K != 0 {
		goto G
	}
H:
	O = g - c
	P = 0
	if P < O {
		goto I
	}
	o = P
J:
	if uint32(l) < uint32(o) {
		goto K
	}
	Q = l
L:
	if G != 0 {
		goto M
	}
	w = o
N:
	if w != 0 {
		goto O
	}
P:
	p = c
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if p <= 0 {
		goto R
	}
	aj = int32(*(*int8)(unsafe.Add(b, uint32(d-1+p))))
	m.StepsLeft = a - 1
	ak = Fn6357(m, l0, l1, l2, l3, aj)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		p = p - 1
		goto Q
	}
b:
	x = 0
d:
	m.G0 = d + 32
	m.StepsLeft = a
	return x
e:
	q = 0 - l4
	f = 45
	e = 0
	goto c
f:
	q = l4
	f = 43
	e = 0
	goto c
g:
	g = l7
	goto h
i:
	A = 8871078
	goto j
m:
	c = i - 1
	goto n
o:
	B = 8959600
	goto p
q:
	C = 8413507
	goto r
s:
	k = C
	goto t
u:
	D = g
	goto v
w:
	l = E
	goto x
y:
	t = j
	goto z
A:
	n = j - t
	goto B
C:
	H = n + 1
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ab = Fn6357(m, l0, l1, l2, l3, 32)
	b = m.M
	a = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto b
	}
	I = 1
	J = H - I
	if I < J {
		H = J
		goto S
	}
	u = 0
	goto D
a:
	m.StepsLeft = a
	return 0
E:
	m.StepsLeft = a - 1
	ad = Fn6357(m, l0, l1, l2, l3, f)
	b = m.M
	a = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	goto F
G:
	v = k + 1
	L = K
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	af = Fn6357(m, l0, l1, l2, l3, base.I32_extend8_s(L))
	b = m.M
	a = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if N != 0 {
		v = v + 1
		L = N
		goto T
	}
	goto H
I:
	o = O
	goto J
K:
	Q = o
	goto L
M:
	w = Q
	goto N
O:
	R = w + 1
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	ah = Fn6357(m, l0, l1, l2, l3, 48)
	b = m.M
	a = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
	S = 1
	T = R - S
	if S < T {
		R = T
		goto U
	}
	goto P
V:
	U = u
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	am = Fn6357(m, l0, l1, l2, l3, 32)
	b = m.M
	a = m.StepsLeft
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	V = 1
	W = U + V
	if W != 0 {
		U = W
		goto W
	}
	x = V
	goto d
R:
	if !(0 <= u) {
		goto V
	}
	x = 1
	goto d
}
func Fn6359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, bX, c, ak, w, e, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, P, o, ax, ay, Q, az, aA, x, aB, R, aC, S, p, y int32
	var z, aD, f, aE, q, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, A, aZ, T, bY, B, C, U int32
	var a0, bZ, D, a1, E, a2, a3, s, k, a4, a5, a6, b0, a7, a8, a9 int32
	var V, F, ba, bb, W, X, b1, b2, b3, b4, b5, bc, bd, be, bf, b6 int32
	var b7, b8, bg, g, bh, bi, G, t, Y, bj, b9, Z, ca, H, u, bk int32
	var bl, bm, aa, l, bn, cb, cc, bo, bp, bq, cd, ce, br, bs, cf, cg int32
	var bt, bu, ab, ch, ci, I, J, cj, ck, cl, bv, bw, cm, cn, K, co int32
	var cp, cq, ac, cr, cs, ct, cu, cv, cw, L, cx, cy, cz, bx, cA, cB int32
	var by, bz, cC, cD, r int32
	var n, d, bA, bB, bC, ad, bD, h, bE, bF, bG, ae, N, bH, bI, af float64
	var ag, bJ, O, bK, bL, bM, ah, bN, i, bO, ai, bP, bQ, bR, aj, bS float64
	var j, bT, bU, bV, bW float64
	_ = cC
	v = 0
	bX = m.G0
	c = bX - 96
	m.G0 = c
	ak = base.F64_lt(l4, float64(0))
	if ak != 0 {
		w = 45
		goto h
	}
	if l7&2 != 0 {
		w = 43
		goto h
	}
	w = l7 << 3 & 32
h:
	if l6 < 0 {
		goto o
	}
	e = l6
p:
	if ak != 0 {
		goto q
	}
	n = l4
r:
	al = 0
	if base.B2i32(base.F64_gt(n, float64(0))&base.F64_eq(base.F64_mul(n, float64(0.5)), n) == al)&base.F64_eq(n, n) == al {
		goto s
	}
	d = n
t:
	am = base.F64_eq(d, float64(0))
	if am|base.B2i32(l8 != 2) == 0 {
		goto u
	}
	if l8 != 2 {
		goto v
	}
	P = 0
w:
	if l8 == 0 {
		p = e
		y = P
		z = v
		O = d
		goto x
	}
	o = P
d:
	if base.F64_eq(d, float64(0)) != 0 {
		goto y
	}
	if base.F64_lt(d, float64(1)) != 0 {
		goto z
	}
	Q = v
	N = d
A:
	if base.F64_gt(N, float64(10)) == 0 {
		x = Q
		ag = N
		goto i
	}
	az = Q
	bH = N
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = az + 1
	bI = float64(10)
	af = base.F64_div(bH, bI)
	if base.F64_gt(af, bI) != 0 {
		az = aA
		bH = af
		goto B
	}
	x = aA
	ag = af
i:
	if l8 != 2 {
		S = e
		goto j
	}
	aB = 1
	if uint32(e) <= uint32(aB) {
		goto C
	}
	R = e
D:
	if o == 0 {
		goto E
	}
	S = R - 1
j:
	if o == 1 {
		goto F
	}
	bJ = d
G:
	p = S
	y = o
	z = x
	O = bJ
x:
	if base.F64_ge(O, float64(4.294967296e+09)) != 0 {
		goto e
	}
	aD = 9
	if uint32(aD) <= uint32(p) {
		goto H
	}
	f = p
I:
	if am != 0 {
		goto J
	}
	aE = w
K:
	if base.F64_ne(l4, float64(0)) != 0 {
		goto L
	}
	q = w
M:
	aF = base.I32_trunc_sat_f64_u(O)
	if p == 0 {
		goto N
	}
	bK = float64(1)
	aG = f & 7
	if aG == 0 {
		goto O
	}
	bL = bK
	aH = f
	aI = aG
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aJ = 1
	aK = aH - aJ
	bM = base.F64_mul(bL, float64(10))
	aL = aI - aJ
	if aL != 0 {
		bL = bM
		aH = aK
		aI = aL
		goto P
	}
	ah = bM
	aM = aK
Q:
	if 8 <= uint32(p) {
		goto R
	}
	ai = ah
S:
	bP = float64(1)
	aP = f & 7
	if aP == 0 {
		goto T
	}
	aQ = f
	aR = aP
	bQ = bP
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = 1
	aT = aQ - aS
	bR = base.F64_mul(bQ, float64(10))
	aU = aR - aS
	if aU != 0 {
		aQ = aT
		aR = aU
		bQ = bR
		goto U
	}
	aV = aT
	aj = bR
V:
	if 8 <= uint32(p) {
		goto W
	}
	bU = aj
X:
	aY = base.I32_trunc_sat_f64_s(ai)
	bV = bU
	A = base.F64_ge(base.F64_sub(ai, base.F64_convert_i32_s(aY)), float64(0.5)) + aY
Y:
	bW = base.F64_mul(base.F64_sub(O, base.F64_convert_i32_u(aF)), bV)
	aZ = base.I32_trunc_sat_f64_s(bW)
	T = base.F64_ge(base.F64_sub(bW, base.F64_convert_i32_s(aZ)), float64(0.5)) + aZ
	bY = base.B2i32(uint32(A) <= uint32(T))
	B = aF + bY
	C = 0
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = 10
	a0 = base.I32_div_u_s(B, U)
	bZ = int32(*(*uint8)(unsafe.Add(b, uint32(B-a0*U)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(b, uint32(c - -64 + C))) = uint8(bZ)
	D = C + 1
	if uint32(B) < uint32(U) {
		goto aa
	}
	if uint32(C) < 19 {
		B = a0
		C = D
		goto Z
	}
aa:
	a1 = 0
	if D == 20 {
		goto ab
	}
	E = D
ac:
	a2 = 0
	*(*uint8)(unsafe.Add(b, uint32(E+(c - -64)))) = uint8(a2)
	if uint32(A) <= uint32(T) {
		goto ad
	}
	a3 = a2
ae:
	s = T - a3
	k = f
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k <= 0 {
		g = a1
		goto f
	}
	a4 = 10
	a5 = base.I32_div_u_s(s, a4)
	a6 = s - a5*a4
	if base.B2i32(l8 != 2)|a6 != 0 {
		goto ag
	}
	bg = k - 1
	if bg != 0 {
		s = a5
		k = bg
		goto af
	}
	g = a1
f:
	bh = 0
	*(*uint8)(unsafe.Add(b, uint32(c+32+g))) = uint8(bh)
	if y != 1 {
		H = bh
		goto k
	}
	bi = z >> 31
	G = 0
	t = z ^ bi - bi
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Y = 10
	bj = base.I32_div_u_s(t, Y)
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(t-bj*Y)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(b, uint32(G+c))) = uint8(b9)
	Z = G + 1
	if uint32(t) < uint32(Y) {
		goto ai
	}
	if uint32(G) < 19 {
		G = Z
		t = bj
		goto ah
	}
ai:
	if 9 < uint32(t) {
		goto e
	}
	if Z != 1 {
		H = Z
		goto k
	}
	ca = 48
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(ca)
	H = 2
k:
	u = 0
	if y == 1 {
		goto aj
	}
	bk = u
ak:
	bl = l5 - base.B2i32(q != u) - (g + E) - base.B2i32(u < g) + bk
	bm = 0
	if bm < bl {
		goto al
	}
	aa = bm
am:
	if l7&1 != 0 {
		goto an
	}
	l = aa
ao:
	bn = 0
	if base.B2i32(l7&16 == u)|base.B2i32(l <= bn) == bn {
		goto ap
	}
	if 0 < l {
		goto aq
	}
	ab = l
ar:
	if q == 0 {
		I = ab
		goto g
	}
	m.StepsLeft = a - 1
	ch = Fn6357(m, l0, l1, l2, l3, q)
	b = m.M
	a = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		I = ab
		goto g
	}
b:
	r = 0
c:
	m.G0 = c + 96
	m.StepsLeft = a
	return r
o:
	e = 6
	goto p
q:
	n = base.F64_neg(l4)
	goto r
s:
	d = float64(0)
	goto t
e:
	bz = 0
	m.StepsLeft = a - 1
	cC = Fn6357(m, l0, l1, l2, l3, bz)
	b = m.M
	a = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	r = bz
	goto c
u:
	an = 1
	if base.B2i32(e == 0)&base.F64_ge(d, float64(10))|base.F64_lt(d, float64(0.0001)) != 0 {
		o = an
		goto d
	}
	if e != 0 {
		goto as
	}
at:
	o = 0
	goto d
as:
	bA = float64(1)
	ao = e & 7
	if ao == 0 {
		goto au
	}
	ap = e
	aq = ao
	bB = bA
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 1
	as = ap - ar
	bC = base.F64_mul(bB, float64(10))
	at = aq - ar
	if at != 0 {
		ap = as
		aq = at
		bB = bC
		goto av
	}
	au = as
	ad = bC
aw:
	if 8 <= uint32(e) {
		goto ax
	}
	bF = ad
ay:
	if base.F64_le(bF, d) != 0 {
		o = an
		goto d
	}
	goto at
au:
	au = e
	ad = bA
	goto aw
ax:
	av = au
	bD = ad
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = float64(10)
	bE = base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(bD, h), h), h), h), h), h), h), h)
	aw = av - 8
	if aw != 0 {
		av = aw
		bD = bE
		goto az
	}
	bF = bE
	goto ay
v:
	P = l8
	goto w
y:
	x = v
	ag = d
	goto i
z:
	ax = v
	bG = d
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = ax - 1
	ae = base.F64_mul(bG, float64(10))
	if base.F64_lt(ae, float64(1)) != 0 {
		ax = ay
		bG = ae
		goto aA
	}
	Q = ay
	N = ae
	goto A
C:
	R = aB
	goto D
E:
	aC = R + (x ^ -1)
	if 0 <= aC {
		S = aC
		goto j
	}
	goto e
F:
	bJ = ag
	goto G
H:
	f = aD
	goto I
J:
	aE = 63
	goto K
L:
	q = aE
	goto M
N:
	bV = float64(1)
	A = 1
	goto Y
O:
	ah = bK
	aM = f
	goto Q
R:
	bN = ah
	aN = aM
aB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = float64(10)
	bO = base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(bN, i), i), i), i), i), i), i), i)
	aO = aN - 8
	if aO != 0 {
		bN = bO
		aN = aO
		goto aB
	}
	ai = bO
	goto S
T:
	aV = f
	aj = bP
	goto V
W:
	aW = aV
	bS = aj
aC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = float64(10)
	bT = base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(base.F64_mul(bS, j), j), j), j), j), j), j), j)
	aX = aW - 8
	if aX != 0 {
		aW = aX
		bS = bT
		goto aC
	}
	bU = bT
	goto X
ab:
	E = D - 1
	goto ac
ad:
	a3 = A
	goto ae
ag:
	b0 = int32(*(*uint8)(unsafe.Add(b, uint32(a6)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(b, uint32(c)+32)) = uint8(b0)
	a7 = 1
	if k == a7 {
		g = a7
		goto f
	}
	if k != 2 {
		goto aD
	}
	bd = s
	be = 1
aE:
	bf = 10
	b6 = base.I32_div_u_s(bd, bf)
	b7 = base.I32_rem_u_s(b6, bf)
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(b7)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(b, uint32(be+(c+32)))) = uint8(b8)
aF:
	g = k
	goto f
aD:
	a8 = 1
	a9 = k - a8
	V = s
	F = 0
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ba = c + 32 + F
	bb = 2
	W = base.I32_div_u_s(V, int32(100))
	X = 10
	b1 = base.I32_rem_u_s(W, X)
	b2 = int32(*(*uint8)(unsafe.Add(b, uint32(b1)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(b, uint32(ba+bb))) = uint8(b2)
	b3 = base.I32_div_u_s(V, X)
	b4 = base.I32_rem_u_s(b3, X)
	b5 = int32(*(*uint8)(unsafe.Add(b, uint32(b4)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(b, uint32(ba+1))) = uint8(b5)
	bc = F + bb
	if a9&-2 != bc {
		V = W
		F = bc
		goto aG
	}
	if a9&a8 == 0 {
		goto aF
	}
	bd = W
	be = F + 3
	goto aE
g:
	J = E
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < J {
		goto aI
	}
	bv = 0
	if base.B2i32(l7&8 == bv)&base.B2i32(g <= bv) != 0 {
		goto l
	}
	bw = 0
	m.StepsLeft = a - 1
	cm = Fn6357(m, l0, l1, l2, l3, 46)
	b = m.M
	a = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		r = bw
		goto c
	}
	K = g
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K <= 0 {
		goto l
	}
	co = int32(*(*int8)(unsafe.Add(b, uint32(c+31+K))))
	m.StepsLeft = a - 1
	cp = Fn6357(m, l0, l1, l2, l3, co)
	b = m.M
	a = m.StepsLeft
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		K = K - 1
		goto aJ
	}
	r = bw
	goto c
m:
	I = 0
	goto g
aj:
	bk = -2 - H
	goto ak
al:
	aa = bl
	goto am
an:
	l = u - aa
	goto ao
ap:
	if q != 0 {
		goto aK
	}
	bp = l
aL:
	bq = bp + 1
aM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cd = Fn6357(m, l0, l1, l2, l3, 48)
	b = m.M
	a = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto b
	}
	br = bq - 1
	if 2 <= br {
		bq = br
		goto aM
	}
	goto m
aK:
	m.StepsLeft = a - 1
	cb = Fn6357(m, l0, l1, l2, l3, q)
	b = m.M
	a = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		goto b
	}
	bo = l - 1
	if bo == 0 {
		goto m
	}
	bp = bo
	goto aL
a:
	m.StepsLeft = a
	return 0
aq:
	bs = l + 1
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cf = Fn6357(m, l0, l1, l2, l3, 32)
	b = m.M
	a = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto b
	}
	bt = 1
	bu = bs - bt
	if bt < bu {
		bs = bu
		goto aN
	}
	ab = 0
	goto ar
aI:
	cj = int32(*(*int8)(unsafe.Add(b, uint32(c+63+J))))
	m.StepsLeft = a - 1
	ck = Fn6357(m, l0, l1, l2, l3, cj)
	b = m.M
	a = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		J = J - 1
		goto aH
	}
	goto b
l:
	ac = 1
	if y != ac {
		goto n
	}
	m.StepsLeft = a - 1
	cr = Fn6357(m, l0, l1, l2, l3, l7&32^101)
	b = m.M
	a = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto b
	}
	if z < 0 {
		goto aO
	}
	m.StepsLeft = a - 1
	cv = Fn6357(m, l0, l1, l2, l3, 43)
	b = m.M
	a = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto b
	}
aP:
	L = H
aQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if L <= 0 {
		goto n
	}
	cx = int32(*(*int8)(unsafe.Add(b, uint32(c-1+L))))
	m.StepsLeft = a - 1
	cy = Fn6357(m, l0, l1, l2, l3, cx)
	b = m.M
	a = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy != 0 {
		L = L - 1
		goto aQ
	}
	goto b
n:
	if 0 <= I {
		r = ac
		goto c
	}
	bx = I
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	cA = Fn6357(m, l0, l1, l2, l3, 32)
	b = m.M
	a = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto b
	}
	by = bx + 1
	if by != 0 {
		bx = by
		goto aR
	}
	r = ac
	goto c
aO:
	m.StepsLeft = a - 1
	ct = Fn6357(m, l0, l1, l2, l3, 45)
	b = m.M
	a = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto aP
	}
	goto b
	goto b
}
func Fn6361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var i, a, j, k, d, l, e, f, g, h int32
	i = m.G0
	a = i - 16
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0
	m.StepsLeft = b - 1
	j = Fn6356(m, a+12, 0, a+8, a+4, a, l2, l3)
	c = m.M
	b = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		m.StepsLeft = b
		return 0
	}
	d = *(*int32)(unsafe.Add(c, uint32(a)+4))
	l = *(*int32)(unsafe.Add(c, uint32(a)))
	m.G0 = a + 16
	e = -1
	if d < 0 {
		f = e
	} else {
		f = d
	}
	if l != 0 {
		g = e
	} else {
		g = f
	}
	if j != 0 {
		h = g
	} else {
		h = -1
	}
	m.StepsLeft = b
	return h
}
func Fn11576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, o, e, d, p, j, k, q, r, s, f, t, u, v, w, x int32
	var l, g, n, c, y, z, h, A int32
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(i) <= 255 {
		goto f
	}
	e = 0
g:
	if e != 0 {
		g = e
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn11755(m, 4, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		h = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(j) <= 255 {
		goto h
	}
	k = 0
i:
	if k == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn11769(m, 46106780, 7408)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	if s == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[17]))
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	w = Fn6273(m, v, d)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		g = d
		goto d
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(l) <= 255 {
		goto j
	}
e:
	m.StepsLeft = b - 1
	Fn11758(m, d, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return h
d:
	n = 0
	m.StepsLeft = b - 1
	c = Fn11754(m, 16, 9059171, n)
	a = m.M
	b = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		h = n
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	h = 1
	goto c
f:
	o = *(*int32)(unsafe.Add(a, uint32(i<<3)+uint32(_consts[15])))
	e = o
	goto g
a:
	m.StepsLeft = b
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[15]))) = d
	k = 1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[15]))) = 0
	goto e
}
func Fn11714(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, d, p, q, r, g, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, h int32
	var ah, i, j, k, ai, aj, ak, al, am, l, an, ao, c int32
	var ap, aq, f, ar, n int64
	_ = ao
	e = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	p = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if p != 0 {
		goto m
	}
	ap = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(d+8))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if aq&l0 != l0 {
		goto n
	}
	c = 1
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
m:
	if base.B2i32(l0&262144 == 0) == 0 {
		c = e
		goto a
	}
	m.StepsLeft = b - 1
	Fn11750(m)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn11751(m, 9059171, 0, 8560797)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = 0
	m.StepsLeft = b - 1
	Fn11752(m, 15, 786693, g, g)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		c = e
		goto a
	}
b:
	m.StepsLeft = b
	return 0
n:
	m.StepsLeft = b - 1
	t = Fn11769(m, 46106848, 7560)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == 0 {
		c = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[20]))
	if v == 0 {
		c = e
		goto a
	}
	if l0&262144 != 0 {
		c = 1
		goto a
	}
	if base.B2i32(l0&524288 == 0) == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	z = Fn11769(m, 46106856, 7562)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, _consts[21]))
	if B == 0 {
		c = 0
		goto a
	}
q:
	m.StepsLeft = b - 1
	C = Fn11769(m, 46106864, 7563)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto r
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if E&1 == 0 {
		goto s
	}
	if l0&1 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	F = Fn11769(m, 46106872, 7564)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, _consts[23]))
	if H != 0 {
		goto d
	}
	c = 0
	goto a
o:
	m.StepsLeft = b - 1
	w = Fn11769(m, 46106856, 7561)
	a = m.M
	b = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, _consts[21]))
	if y != 0 {
		goto q
	}
	c = 0
	goto a
u:
	c = 0
	goto a
p:
	c = 0
	goto a
r:
	c = 0
	goto a
s:
	c = 0
	goto a
d:
	if l0&2 == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	I = Fn11769(m, 46106872, 7565)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, _consts[23]))
	if K != 0 {
		goto e
	}
	c = 0
	goto a
t:
	c = 0
	goto a
e:
	if l0&1048576 == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	L = Fn11769(m, 46106880, 7566)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == 0 {
		goto w
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if O&1 != 0 {
		goto f
	}
	c = 0
	goto a
v:
	c = 0
	goto a
f:
	if l0&2097152 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	P = Fn11769(m, 46106880, 7567)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto x
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if R&1 != 0 {
		goto g
	}
	c = 0
	goto a
w:
	c = 0
	goto a
g:
	if l0&16 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	S = Fn11769(m, 46106888, 7568)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto y
	}
	U = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if U&1 != 0 {
		goto h
	}
	c = 0
	goto a
x:
	c = 0
	goto a
h:
	if l0&4 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	V = Fn11769(m, 46106888, 7569)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		goto z
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if X&1 != 0 {
		goto i
	}
	c = 0
	goto a
y:
	c = 0
	goto a
i:
	if l0&32 == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Y = Fn11769(m, 46106896, 7570)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		goto A
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if aa&1 != 0 {
		goto j
	}
	c = 0
	goto a
z:
	c = 0
	goto a
j:
	if l0&8 == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	ab = Fn11769(m, 46106896, 7571)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		goto B
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if ad&1 != 0 {
		goto k
	}
	c = 0
	goto a
A:
	c = 0
	goto a
k:
	if base.B2i32(l0&131072 == 0) == 0 {
		goto C
	}
	if l0&128 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ae = Fn11769(m, 46106904, 7572)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, _consts[27]))
	if ag != 0 {
		goto l
	}
	c = 0
	goto a
B:
	c = 0
	goto a
C:
	c = 0
	goto a
l:
	if l0&64 == 0 {
		f = l0
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(h) <= 255 {
		goto E
	}
	i = 0
F:
	if i != 0 {
		goto G
	}
	j = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(j) <= 255 {
		goto H
	}
	k = 0
I:
	if k == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	ai = Fn11769(m, 46106904, 7573)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, _consts[27]))
	if 0 < ak {
		f = l0
		goto c
	}
	c = 0
	goto a
D:
	c = 0
	goto a
c:
	if base.B2i32(l0&256 == 0) == 0 {
		goto L
	}
M:
	ao = 46106840
	ar = *(*int64)(unsafe.Add(a, _consts[19]))
	n = ar | f
	*(*int64)(unsafe.Add(a, _consts[19])) = n
	*(*int64)(unsafe.Add(a, uint32(d+8))) = n
	c = 1
	goto a
E:
	ah = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[15])))
	i = ah
	goto F
G:
	f = l0 & -262209
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(j<<3)+uint32(_consts[15]))) = -1
	k = 1
	goto I
J:
	c = 0
	goto a
K:
	c = 0
	goto a
L:
	m.StepsLeft = b - 1
	al = Fn11769(m, 46106916, 7575)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		goto N
	}
	l = 0
	an = *(*int32)(unsafe.Add(a, _consts[29]))
	if an == l {
		c = l
		goto a
	}
	goto M
N:
	c = 0
	goto a
}
func Fn11738(m *base.Module) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, p, q, r, s, t, u, h, v, g, i, j, k, e, w, l int32
	var x, y, f, z, A, B, C, n, c, o int32
	_, _ = z, B
	d = 0
	p = *(*int32)(unsafe.Add(b, _consts[30]))
	m.StepsLeft = a - 1
	q = Fn11714(m, 262144)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	m.StepsLeft = a - 1
	s = Fn11769(m, 46106948, 7584)
	b = m.M
	a = m.StepsLeft
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(b, _consts[31]))
	if u == 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[32]))
	if uint32(h) <= 255 {
		goto d
	}
	g = 0
e:
	switch g + 1 {
	case 0:
		c = d
		goto b
	case 1:
		goto f
	default:
		n = g
	}
g:
	*(*int32)(unsafe.Add(b, _consts[30])) = p
	c = n
b:
	m.StepsLeft = a
	return c
c:
	o = *(*int32)(unsafe.Add(b, _consts[32]))
	if uint32(o) <= 255 {
		goto h
	}
i:
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
f:
	i = *(*int32)(unsafe.Add(b, _consts[32]))
	if uint32(i) <= 255 {
		goto j
	}
	j = 0
k:
	if j == 0 {
		c = d
		goto b
	}
	k = 0
	m.StepsLeft = a - 1
	e = Fn11755(m, 584, k, k)
	b = m.M
	a = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	l = 0
	m.StepsLeft = a - 1
	x = Fn11576(m, l, l, 7585)
	b = m.M
	a = m.StepsLeft
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto l
	}
m:
	m.StepsLeft = a - 1
	Fn11731(m, e)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto c
d:
	v = *(*int32)(unsafe.Add(b, uint32(h<<3)+uint32(_consts[15])))
	g = v
	goto e
j:
	*(*int32)(unsafe.Add(b, uint32(i<<3)+uint32(_consts[15]))) = -1
	j = 1
	goto k
n:
	m.StepsLeft = a - 1
	B = Fn11714(m, 2)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = e
	goto g
l:
	f = *(*int32)(unsafe.Add(b, _consts[32]))
	z = base.B2i32(uint32(f) <= 255)
	if uint32(f) <= 255 {
		goto o
	}
p:
	if uint32(f) <= 255 {
		goto n
	}
	goto m
o:
	*(*int32)(unsafe.Add(b, uint32(f<<3)+uint32(_consts[15]))) = e
	goto p
h:
	*(*int32)(unsafe.Add(b, uint32(o<<3)+uint32(_consts[15]))) = 0
	goto i
}
func Fn11750(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, o, e, p, q, f, i, r, j, s, h, k, c, g, t int32
	var u, l, v, w int32
	m.StepsLeft = b - 1
	d = Fn11738(m)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)+576))
	e = base.I32_rem_s(o+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+576)) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)+580))
	if p == e {
		goto d
	}
e:
	f = d + e<<2
	i = f + 192
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+320)))
	if r&1 != 0 {
		goto f
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = h
	k = h
g:
	*(*int32)(unsafe.Add(a, uint32(f+320))) = k
h:
	c = d + e<<2
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = -1
	t = *(*int32)(unsafe.Add(a, uint32(c)+384))
	m.StepsLeft = b - 1
	Fn11758(m, t, 9059171, g)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = l
	v = *(*int32)(unsafe.Add(a, uint32(c)+512))
	m.StepsLeft = b - 1
	Fn11758(m, v, 9059171, l)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	goto c
d:
	q = base.I32_rem_s(base.I32_extend8_s(e+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+580)) = q
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto h
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(s)
	k = 1
	goto g
}
func Fn11751(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aE, J, K, aF, aG, L, aH, aI, N, c, aJ, aK, O, P, Q int32
	var s, R, S, T, t, U, u, V, v, W, X, e, g, j, Y, Z int32
	var aa, w, ab, ac, x, k, ad, y, l, n, z, ae, af, ag, ah, A int32
	var aL, aM, ai, aN, aO, aj, d, aP, aQ, ak, al, am, B, an, ao, ap int32
	var C, aq, D, ar, E, as, at, f, h, o, au, av, aw, F, ax, ay int32
	var G, p, az, H, q, r, I, aA, aB, aC, aD int32
	m.StepsLeft = b - 1
	i = Fn11738(m)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+576))
	K = i + J<<2
	aF = *(*int32)(unsafe.Add(a, uint32(K)+384))
	m.StepsLeft = b - 1
	Fn11758(m, aF, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	L = K + 384
	if l0 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
g:
	A = i + J<<2
	*(*int32)(unsafe.Add(a, uint32(A)+448)) = l1
	aL = *(*int32)(unsafe.Add(a, uint32(A)+512))
	m.StepsLeft = b - 1
	Fn11758(m, aL, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ai = A + 512
	if l2 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	m.StepsLeft = b
	return
f:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
n:
	m.StepsLeft = b - 1
	aI = Fn23713(m, l0)
	a = m.M
	b = m.StepsLeft
	N = 0
	m.StepsLeft = b - 1
	c = Fn11754(m, aI+1, N, N)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	if c == 0 {
		goto g
	}
	if (l0^c)&3 != 0 {
		goto o
	}
	if l0&3 == 0 {
		e = l0
		g = c
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(O)
	if O == 0 {
		goto b
	}
	P = 1
	Q = c + P
	s = l0 + P
	if s&3 == 0 {
		goto p
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(R)
	if R == 0 {
		goto b
	}
	S = 2
	T = c + S
	t = l0 + S
	if t&3 == 0 {
		goto q
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	if U == 0 {
		goto b
	}
	u = 3
	V = c + u
	v = l0 + u
	if v&u == 0 {
		goto r
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(W)
	if W == 0 {
		goto b
	}
	X = 4
	e = l0 + X
	g = c + X
d:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = -2139062144
	if (16843008-j|j)&Y != Y {
		y = e
		l = j
		n = g
		goto h
	}
	Z = e
	aa = j
	w = g
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa
	ab = 4
	ac = w + ab
	x = Z + ab
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = -2139062144
	if (16843008-k|k)&ad == ad {
		Z = x
		aa = k
		w = ac
		goto s
	}
	y = x
	l = k
	n = ac
h:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(l)
	if l&255 == 0 {
		goto b
	}
	z = y + 1
	ae = n
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = 1
	ag = ae + af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ah)
	if ah != 0 {
		z = z + af
		ae = ag
		goto t
	}
b:
	goto g
j:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aH != 0 {
		goto n
	}
	goto k
o:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = l0
	l = aK
	n = c
	goto h
p:
	e = s
	g = Q
	goto d
q:
	e = t
	g = T
	goto d
r:
	e = v
	g = V
	goto d
u:
	m.StepsLeft = b - 1
	aO = Fn23713(m, l2)
	a = m.M
	b = m.StepsLeft
	aj = 0
	m.StepsLeft = b - 1
	d = Fn11754(m, aO+1, aj, aj)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d
	if d == 0 {
		goto f
	}
	if (l2^d)&3 != 0 {
		goto v
	}
	if l2&3 == 0 {
		f = l2
		h = d
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ak)
	if ak == 0 {
		goto c
	}
	al = 1
	am = d + al
	B = l2 + al
	if B&3 == 0 {
		goto w
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto c
	}
	ao = 2
	ap = d + ao
	C = l2 + ao
	if C&3 == 0 {
		goto x
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(aq)
	if aq == 0 {
		goto c
	}
	D = 3
	ar = d + D
	E = l2 + D
	if E&D == 0 {
		goto y
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(as)
	if as == 0 {
		goto c
	}
	at = 4
	f = l2 + at
	h = d + at
e:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	au = -2139062144
	if (16843008-o|o)&au != au {
		H = f
		q = o
		r = h
		goto i
	}
	av = f
	aw = o
	F = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
	ax = 4
	ay = F + ax
	G = av + ax
	p = *(*int32)(unsafe.Add(a, uint32(G)))
	az = -2139062144
	if (16843008-p|p)&az == az {
		av = G
		aw = p
		F = ay
		goto z
	}
	H = G
	q = p
	r = ay
i:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(q)
	if q&255 == 0 {
		goto c
	}
	I = H + 1
	aA = r
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 1
	aC = aA + aB
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
	if aD != 0 {
		I = I + aB
		aA = aC
		goto A
	}
c:
	goto f
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aN != 0 {
		goto u
	}
	goto m
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	H = l2
	q = aQ
	r = d
	goto i
w:
	f = B
	h = am
	goto e
x:
	f = C
	h = ap
	goto e
y:
	f = E
	h = ar
	goto e
}
func Fn11752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = l3
	m.StepsLeft = a - 1
	Fn11753(m, l0, l1, l2, l3)
	c = m.M
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return
}
func Fn11753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, X, h, i, j, x, f, y, k, l, n, z, o, Y, A, B int32
	var d, p, C, Z, D, q, aa, r, E, s, ab, ac, t, F, G, u int32
	var H, I, ad, J, ae, v, K, af, L, N, e, O, P, ag, ah, ai int32
	var Q, g, R, aj, S, ak, w, T, al, U, V, W int32
	m.StepsLeft = b - 1
	c = Fn11738(m)
	a = m.M
	b = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
c:
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)+576))
	if l2 != 0 {
		goto d
	}
	g = c + h<<2
	R = g + 192
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+320)))
	if aj&1 != 0 {
		goto e
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+256)) = w
	T = w
f:
	*(*int32)(unsafe.Add(a, uint32(g+320))) = T
	al = *(*int32)(unsafe.Add(a, uint32(c)+576))
	U = al
g:
	V = 2
	if l0 == V {
		goto h
	}
	W = l0<<23&2139095040 | l1&8388607
i:
	*(*int32)(unsafe.Add(a, uint32(c+U<<(uint(V)%32))+128)) = W
	goto c
d:
	i = c + 320
	j = h << 2
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i+j))) = x
	f = c + 192
	y = f + j
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	l = c + 256
	n = *(*int32)(unsafe.Add(a, uint32(l+j)))
	if uint32(n) <= 1023 {
		goto j
	}
	d = k
	p = n
k:
	if d != 0 {
		goto l
	}
	r = 0
m:
	E = r + 1
	m.StepsLeft = b - 1
	s = Fn11757(m, d, E, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if s != 0 {
		goto n
	}
	t = d
	F = p
o:
	G = *(*int32)(unsafe.Add(a, uint32(c)+576))
	u = G << 2
	H = f + u
	I = u + i
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ad&1 != 0 {
		goto p
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = v
	*(*int32)(unsafe.Add(a, uint32(u+l))) = v
	K = v
q:
	*(*int32)(unsafe.Add(a, uint32(I))) = K
	af = *(*int32)(unsafe.Add(a, uint32(c)+576))
	L = af
r:
	N = 2
	e = L << (uint(N) % 32)
	if l0 == N {
		goto s
	}
	O = l0<<23&2139095040 | l1&8388607
t:
	*(*int32)(unsafe.Add(a, uint32(c+e)+128)) = O
	P = e + i
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ag&1 != 0 {
		goto u
	}
v:
	if t != 0 {
		goto w
	}
	Q = 0
x:
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	*(*int32)(unsafe.Add(a, uint32(e+l))) = F
	*(*int32)(unsafe.Add(a, uint32(e+f))) = t
	m.StepsLeft = b
	return
j:
	z = 1024
	m.StepsLeft = b - 1
	o = Fn11757(m, k, z, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if o != 0 {
		goto y
	}
	A = n
z:
	if o != 0 {
		goto A
	}
	B = k
B:
	d = B
	p = A
	goto k
y:
	A = z
	goto z
A:
	B = o
	goto B
l:
	m.StepsLeft = b - 1
	C = Fn6361(m, d, p, l2, l3)
	a = m.M
	b = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	D = 0
	if D < C {
		goto C
	}
	q = D
D:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(aa)
	r = q
	goto m
C:
	q = C
	goto D
n:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(s+r))) = uint8(ac)
	t = s
	F = E
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	if J == 0 {
		L = G
		goto r
	}
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ae)
	K = 1
	goto q
s:
	O = l1 | -2147483648
	goto t
u:
	ah = *(*int32)(unsafe.Add(a, uint32(e+f)))
	m.StepsLeft = b - 1
	Fn11758(m, ah, 9059171, 0)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto v
w:
	Q = 3
	goto x
e:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		U = h
		goto g
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ak)
	T = 1
	goto f
h:
	W = l1 | -2147483648
	goto i
}
func Fn11754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, d, i, j, k, f, l, g, n, h, o, c int32
	e = *(*int32)(unsafe.Add(b, _consts[33]))
	if e != 7380 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, _consts[34])))
	if j == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	f = Fn23725(m, l0)
	b = m.M
	a = m.StepsLeft
	if f != 0 {
		c = f
		goto b
	}
g:
	if l1|l2 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 0
	m.StepsLeft = a - 1
	Fn11751(m, l1, l2, g)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786688, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = g
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	d = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if l0 == 0 {
		c = d
		goto b
	}
	if d == 0 {
		goto g
	}
	c = d
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	m.StepsLeft = a
	return 0
e:
	k = 1
	*(*uint8)(unsafe.Add(b, _consts[34])) = uint8(k)
	goto f
h:
	m.StepsLeft = a
	return 0
}
func Fn11755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, i, f, j, k, g, l, n, h, o, d int32
	e = *(*int32)(unsafe.Add(b, _consts[33]))
	if e != 7380 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(b, _consts[34])))
	if j == 0 {
		goto e
	}
f:
	m.StepsLeft = a - 1
	g = Fn23725(m, l0)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		d = g
		goto b
	}
g:
	if l1|l2 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, l1, l2, 0)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786688, h, h)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
b:
	if l0 != 0 {
		goto i
	}
j:
	m.StepsLeft = a
	return d
c:
	m.StepsLeft = a - 1
	c = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	b = m.M
	a = m.StepsLeft
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
	f = l0
l:
	if f != 0 {
		goto g
	}
	if c != 0 {
		d = c
		goto b
	}
	m.StepsLeft = a
	return 0
a:
	m.StepsLeft = a
	return 0
k:
	f = 0
	goto l
d:
	m.StepsLeft = a
	return 0
e:
	k = 1
	*(*uint8)(unsafe.Add(b, _consts[34])) = uint8(k)
	goto f
h:
	m.StepsLeft = a
	return 0
i:
	base.MemoryFill(m, d, int32(0), l0)
	goto j
}
func Fn11757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, j, k, f, d, l, n, o, g, p, q, h, r, i, s, t int32
	var c int32
	e = *(*int32)(unsafe.Add(b, _consts[35]))
	if e != 7384 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	m.StepsLeft = a - 1
	t = Fn23728(m, l0, l1)
	b = m.M
	a = m.StepsLeft
	c = t
b:
	m.StepsLeft = a
	return c
c:
	m.StepsLeft = a - 1
	j = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k == 0 {
		m.StepsLeft = a
		return j
	}
a:
	m.StepsLeft = a
	return 0
d:
	f = *(*int32)(unsafe.Add(b, _consts[33]))
	if f != 7380 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(b, _consts[34])))
	if n == 0 {
		goto h
	}
i:
	m.StepsLeft = a - 1
	g = Fn23725(m, l1)
	b = m.M
	a = m.StepsLeft
	if g != 0 {
		c = g
		goto b
	}
j:
	if l2|l3 == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, l2, l3, 0)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	m.StepsLeft = a - 1
	Fn11752(m, 15, 786688, h, h)
	b = m.M
	a = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
f:
	m.StepsLeft = a - 1
	d = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l1 == 0 {
		c = d
		goto b
	}
	if d == 0 {
		goto j
	}
	c = d
	goto b
g:
	m.StepsLeft = a
	return 0
h:
	o = 1
	*(*uint8)(unsafe.Add(b, _consts[34])) = uint8(o)
	goto i
k:
	m.StepsLeft = a
	return 0
e:
	i = *(*int32)(unsafe.Add(b, _consts[36]))
	if i == 7382 {
		m.StepsLeft = a - 1
		Fn23726(m, l0)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, l0, l2, l3)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	m.StepsLeft = a
	return 0
}
func Fn13805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn13622(m, aM, 144, h+920)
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
	cG = Fn13627(m, aM, 4, hE, hD, hE, h+920)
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
	qy = m.T0[hu].(func(*base.Module, int32, int32) int32)(m, ht, 8480257)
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
	Fn13624(m, qE, eE)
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
	qH = Fn13843(m, l0)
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
	Fn13624(m, aM, rf)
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
	qQ = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, hH, 8480257)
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
	q1 = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, hR, 8480257)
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
	q9 = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, h3, 8488013)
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
	iW = Fn13650(m, l0, iV)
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
	sO = Fn13860(m, f, j, cn+k5, dk, A, k, 0)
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
	tc = Fn13861(m, f, j, tb, lo, lp, 4, A, k, 0)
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
	on = Fn13621(m, f, uh, Y)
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
	Fn13624(m, uZ, gX)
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
	Fn13624(m, i1, kV)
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
	jV = Fn13627(m, i1, 4, jU, au, jU, c+928)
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
	k9 = Fn13861(m, f, j, sW, k8, bR, 2, A, k, 0)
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
	Fn13624(m, k6, bR)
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
	sS = Fn13627(m, k6, 4, k7, dl, k7, c+924)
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
	fP = 11299680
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
	f6 = 11299680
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
	gl = 11299680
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
	m7 = Fn13627(m, i, 4, m6, k, m6, c+920)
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
	Fn13624(m, i, ah)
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
	tM = Fn13627(m, i, 4, nd, gt, nd, c+920)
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
	Fn13624(m, i, ah)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	goto fq
fn:
	m.StepsLeft = b - 1
	Fn13624(m, i, ag)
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
	Fn13624(m, i, aj)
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
	oH = Fn13628(m, d, eh, gT)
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
	Fn13624(m, uB, oI)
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
	Fn13652(m, o6)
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
	Fn13624(m, a2, pq)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+96)) = 0
am:
	m.StepsLeft = b - 1
	Fn13624(m, a2, N)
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
func Fn16173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	ig = Fn15493(m, cd<<3)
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
	vg = Fn16036(m, y, mh, mg, mf&65535)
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
	vi = Fn16037(m, y, H&1023|56320)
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
	Ah = Fn15880(m, r+16)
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
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(gq)>>5))+uint32(_consts[37]))))
	if lT == 0 {
		goto aE
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(lT<<2)+uint32(_consts[38])))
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
	uY = Fn16177(m, c, e, i, d)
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
	gm = Fn15493(m, bl<<3)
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
	gi = Fn15493(m, bk<<3)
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
	uy = int32(*(*uint16)(unsafe.Add(a, uint32(lp+K>>11<<(uint(lq)%32))+uint32(_consts[39]))))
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
	Fn16173(m, c, e, -1, ui, a1, d)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	uk = *(*int32)(unsafe.Add(a, uint32(bi+k4<<2+76)))
	m.StepsLeft = b - 1
	Fn16173(m, c, e, -1, uk, a1, d)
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
	gc = Fn15493(m, bh<<3)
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
	ry = Fn16177(m, c, e, i, d)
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
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(je+int32(uint32(f)>>10)&4194302)+uint32(_consts[39]))))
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
	dB = Fn15493(m, a6<<3)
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
	dz = Fn15493(m, a5<<3)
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
	dx = Fn15493(m, a4<<3)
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
	fq = Fn15493(m, a3<<3)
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
	fo = Fn15493(m, a2<<3)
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
	Fn15495(m, iq)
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
	Fn15495(m, iw)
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
	Fn15495(m, qW)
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
	Fn15495(m, q5)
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
	Fn15495(m, rf)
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
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fG)>>5))+uint32(_consts[37]))))
	if ji == 0 {
		goto aT
	}
	rG = *(*int32)(unsafe.Add(a, uint32(ji<<2)+uint32(_consts[38])))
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
	st = Fn15561(m, a8+-56, int32(uint32(i)>>8)&15, d)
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
	sZ = Fn15561(m, a8+-56, int32(uint32(cq)>>8)&15, d)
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
	f3 = Fn15493(m, bd<<3)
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
	Fn15975(m, G+8)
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
	rW = Fn15561(m, a8+-56, int32(uint32(js)>>8)&15, d)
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
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(jD+int32(uint32(k)>>10)&4194302)+uint32(_consts[39]))))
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
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(jt+int32(uint32(k)>>10)&4194302)+uint32(_consts[39]))))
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
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(jT+int32(uint32(l)>>10)&4194302)+uint32(_consts[39]))))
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
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(jJ+int32(uint32(l)>>10)&4194302)+uint32(_consts[39]))))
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
	ga = Fn15493(m, bg<<3)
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
	fY = Fn15493(m, bb<<3)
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
	Fn15495(m, j7)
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
	f0 = Fn15493(m, bc<<3)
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
	Fn15495(m, kf)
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
	Fn15495(m, ko)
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
	f8 = Fn15493(m, bf<<3)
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
	Fn15495(m, kD)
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
	Fn15495(m, kP)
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
	Fn15495(m, kX)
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
	gf = Fn15493(m, bj<<3)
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
	Fn15495(m, ue)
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
	ut = int32(*(*uint16)(unsafe.Add(a, uint32(lk+K>>11<<(uint(ll)%32))+uint32(_consts[39]))))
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
	Fn15495(m, lG)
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
	Fn15495(m, lO)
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
	vf = Fn16036(m, y, d9, gz, H)
	a = m.M
	b = m.StepsLeft
	cD = vf
	goto J
ha:
	m.StepsLeft = b - 1
	ve = Fn16036(m, y, gy, W, H)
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
	Ag = Fn16037(m, qn, qo)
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
		wg = Fn16041(m, bw, h)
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
		ws = Fn16041(m, by, bz)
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
		wI = Fn16041(m, bA, h)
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
		wU = Fn16041(m, bC, bD)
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
	R = Fn15493(m, 152)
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
	ov = 11519572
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
	Fn15642(m, hI, oL, oN, h)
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
	yp = Fn16037(m, g, oQ)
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
	zx = Fn15643(m, b1+4, pF, zv, b1+68, pF, zw)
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
	Fn16173(m, c, h2, h3, h1, 1, d)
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
	zQ = int32(*(*uint16)(unsafe.Add(a, uint32(pQ+int32(uint32(p)>>10)&4194302)+uint32(_consts[39]))))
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
		xl = Fn16041(m, bE, u)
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
		xx = Fn16041(m, bG, bH)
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
	x3 = Fn16036(m, g, oA, oz, oy&65535)
	a = m.M
	b = m.StepsLeft
	oD = x3
kJ:
	if oD&1 == 0 {
		goto f
	}
bM:
	m.StepsLeft = b - 1
	x5 = Fn16037(m, g, bM&1023|56320)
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
	x2 = Fn16036(m, g, eI, hB, bM)
	a = m.M
	b = m.StepsLeft
	goto f
kM:
	m.StepsLeft = b - 1
	x1 = Fn16036(m, g, hA, ak, bM)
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
	yc = Fn16037(m, g, oG)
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
	yb = Fn16037(m, g, (int32(uint32(eL)>>10)+55232)&65535)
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
	yA = Fn15618(m, yz+68, bN)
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
	yo = Fn16037(m, g, (int32(uint32(bN)>>10)+55232)&65535)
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
		yU = Fn16041(m, bO, w)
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
		y6 = Fn16041(m, bQ, bR)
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
	Af = Fn16037(m, qn, (int32(uint32(aw)>>10)+55232)&65535)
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
	Fn15495(m, qt)
	a = m.M
	b = m.StepsLeft
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	goto aq
	goto aq
}
func Fn22058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, iw, d, c, e, b0, ix, iy, iz, v, dY, b1, x, b2, dZ, d0 int32
	var iA, iB, iC, d1, iD, d2, iE, iF, iG, iH, iI, iJ, iK, iL, k, iM int32
	var av, d3, d4, iN, iO, iP, iQ, d5, aw, d6, d7, b3, iR, iS, iT, iU int32
	var ax, b4, iV, b5, iW, iX, iY, aV, iZ, i0, i1, i2, i3, i4, i5, d8 int32
	var d9, ea, b6, i6, i7, i8, i9, ay, eb, X, K, C, b7, Y, ja, jb int32
	var jc, jd, je, b8, ec, jf, jg, jh, ji, ed, jj, jk, jl, jm, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, b9, jw, ee, ca, ef, jx, jy, eg, cb int32
	var eh, jz, jA, cc, aW, y, az, Z, jB, cd, aa, ei, ej, jC, aX, aY int32
	var aZ, jD, jE, jF, ce, cf, ek, el, cg, em, en, jG, eo, ep, eq, a0 int32
	var jH, jI, ch, er, a1, jJ, R, a2, jK, jL, es, jM, jN, et, jO, jP int32
	var jQ, jR, jS, jT, jU, ci, jV, F, eu, jW, G, jX, jY, jZ, j0, L int32
	var j1, ev, a3, j2, ew, j3, j4, j5, ex, a4, ey, j6, j7, cj, j8, H int32
	var j9, I, ka, a5, kb, kc, kd, a6, ck, ke, kf, kg, kh, ez, ki, eA int32
	var eB, kj, kk, kl, aA, km, cl, eC, kn, ko, kp, a7, kq, kr, eD, ks int32
	var kt, ku, eE, eF, ab, cm, cn, kv, kw, kx, ky, co, kz, kA, kB, kC int32
	var eG, cp, eH, eI, kD, eJ, aB, eK, kE, kF, eL, cq, eM, cr, kG, kH int32
	var kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, cs, eN, kS, eO, a8, kT int32
	var kU, kV, a9, kW, eP, ct, cu, eQ, ba, eR, eS, eT, eU, kX, eV, eW int32
	var eX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, eY, k7, eZ, e0, e1, ac int32
	var bb, e2, k8, D, k9, la, lb, e3, lc, aC, aD, cv, ld, le, e4, N int32
	var cw, cx, e5, o, aE, lf, e6, e7, lg, e8, lh, li, lj, e9, fa, lk int32
	var fb, ll, lm, bc, s, i, ln, S, lo, cy, lp, fc, fd, lq, fe, lr int32
	var ls, ff, lt, lu, lv, lw, lx, fg, fh, ly, lz, fi, fj, fk, fl, lA int32
	var lB, fm, fn, A, cz, ad, cA, fo, lC, lD, lE, fp, lF, fq, fr, lG int32
	var fs, lH, lI, cB, lJ, ft, fu, lK, lL, lM, lN, lO, fv, lP, lQ, bd int32
	var ae, fw, fx, lR, fy, lS, lT, cC, lU, fz, fA, lV, lW, lX, lY, lZ int32
	var fB, l3, l4, be, af, fC, cD, l5, fD, cE, l6, fE, cF, l7, bf, l8 int32
	var cG, l9, ma, mb, bg, mc, aF, fF, ag, fG, md, me, mf, bh, fH, mg int32
	var mh, mi, aG, fI, ah, mj, mk, ml, aH, fJ, fK, mm, mn, mo, bi, fL int32
	var fM, cH, mp, mq, mr, ms, fN, mt, mu, mv, cI, mw, mx, my, mz, mA int32
	var mB, mC, mD, cJ, cK, mE, mF, mG, mH, bj, fO, mI, cL, cM, mJ, mK int32
	var mL, fP, ai, fQ, mM, mN, mO, bk, fR, mP, mQ, mR, aI, mS, mT, mU int32
	var mV, mW, mX, mY, fS, mZ, m0, h, aj, m1, cN, m2, cO, fT, fU, fV int32
	var fW, cP, cQ, bl, m3, cR, m4, m5, m6, m7, aJ, fX, aK, fY, m8, fZ int32
	var m9, bm, na, bn, nb, f0, nc, nd, ne, ak, cS, f1, nf, ng, nh, bo int32
	var ni, nj, nk, bp, nl, f2, nm, nn, no, al, cT, f3, f4, f5, np, nq int32
	var nr, aL, cU, cV, cW, cX, ns, nt, nu, nv, T, cY, bq, f6, nw, f7 int32
	var nx, ny, nz, br, f8, bs, nA, nB, nC, f9, nD, nE, nF, nG, aM, nH int32
	var nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, cZ, c0, c1, c2, nS, nT int32
	var nU, nV, U, c3, bt, ga, nW, gb, nX, nY, nZ, bu, gc, bv, n0, n1 int32
	var n2, gd, n3, ge, n4, n5, n6, bw, gf, c4, n7, n8, n9, oa, ob, oc int32
	var od, oe, of, og, oh, oi, oj, gg, ok, c5, ol, om, on, oo, V, bx int32
	var op, oq, or, c6, gh, aN, gi, os, ot, gj, c7, gk, c8, ou, ov, gl int32
	var ow, ox, oy, c9, oz, oA, oB, oC, by, gm, oD, gn, oE, bz, oF, gp int32
	var oG, oH, oI, am, da, gq, db, oJ, gr, oK, oL, oM, bA, gs, oN, oO int32
	var oP, oQ, gt, bB, dc, oR, oS, oT, oU, oV, oW, oX, W, oY, oZ, o0 int32
	var o1, o2, o3, o4, o5, n, o6, q, o7, l, o8, o9, dd, pa, pb, de int32
	var pc, gu, B, f, gv, gw, df, pd, pe, dg, gx, dh, pf, pg, ph, pi int32
	var aO, gy, pj, pk, gz, pl, pm, pn, po, gA, gB, pp, gC, pq, pr, gD int32
	var gE, bC, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, gF int32
	var pF, di, pG, pH, pI, pJ, aP, gG, pK, pL, gH, pM, dj, pN, pO, pP int32
	var pQ, aQ, gI, gJ, pR, pS, pT, gK, pU, dk, pV, pW, pX, pY, aR, gL int32
	var dl, pZ, gM, p0, p1, p2, bD, gN, p3, gO, p4, gP, bE, p5, gQ, p6 int32
	var p7, p8, bF, gR, dm, p9, qa, qb, qc, gS, qd, u, qe, dn, bG, bH int32
	var bI, gT, qf, qg, qh, qi, an, qj, gU, qk, ql, qm, aS, gV, gW, gX int32
	var gY, gZ, qn, qo, qp, qq, qr, qs, g0, qt, qu, qv, qw, J, g1, g2 int32
	var qx, g3, qy, g4, g5, g6, g7, g8, g9, ha, qz, hb, qA, qB, do, qC int32
	var qD, hc, qE, hd, dp, qF, qG, he, qH, qI, qJ, qK, qL, qM, qN, hf int32
	var qO, qP, qQ, qR, qS, qT, aT, z, ao, qU, dq, ap, hg, hh, qV, bJ int32
	var bK, bL, qW, qX, qY, dr, ds, hi, hj, dt, hk, hl, qZ, hm, hn, ho int32
	var bM, q0, q1, du, hp, q2, q3, hq, q4, q5, q6, q7, q8, q9, ra, rb int32
	var aq, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq int32
	var rr, rs, rt, ru, rv, rw, rx, ry, hr, dv, dw, rz, bN, bO, dx, hs int32
	var w, rA, rB, rC, ht, rD, O, dy, rE, hu, hv, rF, hw, rG, bP, rH int32
	var rI, rJ, rK, hx, dz, hy, bQ, dA, rL, aU, rM, rN, rO, rP, rQ, rR int32
	var rS, rT, hz, dB, hA, rU, rV, dC, bR, rW, rX, rY, hB, hC, bS, E int32
	var dD, rZ, hD, hE, hF, r0, dE, r1, hG, r2, dF, hH, hI, bT, hJ, hK int32
	var hL, dG, hM, hN, r3, r4, r5, dH, r6, hO, r7, r8, r9, bU, hP, hQ int32
	var hR, bV, sa, sb, sc, sd, se, hS, sf, sg, sh, si, sj, sk, sl, sm int32
	var sn, hT, hU, so, hV, sp, sq, sr, ss, hW, st, hX, hY, dI, su, sv int32
	var sw, hZ, sx, sy, sz, sA, sB, sC, sD, sE, g, h0, dJ, sF, h1, dK int32
	var sG, h2, h3, h4, sH, h5, h6, sI, h7, h8, h9, bW, bX, ia, ib, sJ int32
	var ic, id, sK, sL, ie, dL, dM, sM, ig, dN, sN, P, dO, sO, dP, sP int32
	var ih, dQ, sQ, ii, sR, ij, sS, sT, sU, ik, sV, bY, sW, sX, sY, sZ int32
	var t, il, dR, s0, dS, s1, s2, s3, Q, dT, s4, dU, s5, im, s6, s7 int32
	var s8, in, s9, ta, dV, dW, tb, tc, io, dX, td, ip, te, tf, tg, bZ int32
	var iq, j, p int32
	var ir, is, it, ar, as, iu, at, au, iv, th, ti, tj, tk, tl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iF, iJ, iO, iS, iW, i7, jh, jl, jq, js, jz, jQ, jS, kj, kn, kI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kP, kZ, k2, ld, lA, md, mg, mj, mm, mu, mF, mM, mP, mT, mZ, m5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nt, nx, nE, nT, nX, n4, oh, om, ox, oA, oK, o1, pg, pH, pO, pW
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = p0, qg, qF, qI, qL, qS, q4, q8, rk, rO, rS, r7, sh, sx, sD, s6
	_ = te
	r = 0
	iw = m.G0
	d = iw - 208
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = r
	if l1 == r {
		goto y
	}
	e = l1
	b0 = r
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ix == 0 {
		K = b0
		goto z
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if iy&128 != 0 {
		K = b0
		goto z
	}
	iz = m.G0
	v = iz - 32
	m.G0 = v
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if dY == 0 {
		goto j
	}
	b1 = v + 12
	x = dY
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if b2 < 0 {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if dZ == 0 {
		goto am
	}
	if b2 != dZ-1 {
		goto f
	}
	d0 = -1
an:
	iA = *(*int32)(unsafe.Add(a, uint32(x)))
	m.StepsLeft = b - 1
	iB = Fn22108(m, 0, e, iA, d0)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if iB != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	d1 = Fn22028(m, e)
	a = m.M
	b = m.StepsLeft
	if uint32(d1) <= 65 {
		goto ao
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if d1 == 66 {
		goto ap
	}
	if d2 != 67 {
		goto f
	}
A:
	iE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if iE < 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 14132
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 14133
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l0
	iI = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(iI)
	m.StepsLeft = b - 1
	iJ = Fn21515(m, v+4, e)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(v)+24)))
	if iL != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if iM != 0 {
		goto as
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	i6 = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if i6 <= b6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = b6 + 1
	i9 = *(*int32)(unsafe.Add(a, uint32(k)+104))
	ay = i9 + b6*20
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(ay))) = 95
	X = l2
k:
	m.G0 = v + 32
	if 0 <= X {
		p = X
		goto d
	}
	K = X
z:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch C - 19 {
	case 0, 96:
		goto au
	case 1, 120:
		goto av
	default:
	case 17:
		goto aw
	case 24, 25:
		goto ax
	case 26, 27:
		goto ay
	case 30:
		goto az
	case 31:
		goto aA
	case 32, 33:
		goto aB
	case 34, 35, 36, 37, 38, 39:
		goto aC
	case 53:
		goto aD
	case 59:
		goto aE
	case 64:
		goto aF
	case 84, 85, 86, 87, 88, 89, 90, 91, 92, 93:
		goto aG
	case 95:
		goto aH
	case 99:
		goto aI
	case 135:
		goto aJ
	case 136:
		goto aK
	case 137:
		goto aL
	case 138:
		goto aM
	case 139:
		goto aN
	case 149:
		goto B
	case 150:
		goto aO
	case 151:
		goto aP
	case 152:
		goto aQ
	case 153:
		goto aR
	case 154, 162:
		goto C
	case 155:
		goto aS
	case 156:
		goto aT
	case 157:
		goto aU
	case 158:
		goto aV
	case 159:
		goto aW
	case 160:
		goto aX
	}
y:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+108))
	td = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if td <= dX {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dX + 1
	tg = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bZ = tg + dX*20
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = iq
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = iq
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bZ))) = 76
	j = l2
c:
	p = j
d:
	m.G0 = d + 208
	m.StepsLeft = b
	return p
j:
	X = -1
	goto k
f:
	eb = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if eb != 0 {
		x = eb
		goto al
	}
	goto j
am:
	d0 = b2
	goto an
a:
	m.StepsLeft = b
	return 0
ao:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if iD != 65 {
		goto f
	}
	goto A
ap:
	if d2 == 66 {
		goto A
	}
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = 0
	ir = 0
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = ir
	*(*int64)(unsafe.Add(a, uint32(b1))) = ir
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 14195
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l0
	m.StepsLeft = b - 1
	iF = Fn21515(m, v+4, e)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(v)+24)))
	if iH != 0 {
		goto f
	}
	goto ar
as:
	av = *(*int32)(unsafe.Add(a, uint32(k)+108))
	d3 = av + 3
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if iN <= av {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = av + 1
	iQ = *(*int32)(unsafe.Add(a, uint32(k)+104))
	d5 = 20
	aw = iQ + av*d5
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = d3
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	iR = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if iR <= b3 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = b3 + 1
	iU = *(*int32)(unsafe.Add(a, uint32(k)+104))
	ax = iU + b3*20
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(ax))) = 95
a2:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	iV = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if iV <= b4 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = b4 + 1
	iY = *(*int32)(unsafe.Add(a, uint32(k)+104))
	aV = iY + b4*20
	is = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+1)) = is
	iZ = 9
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(iZ)
	*(*int64)(unsafe.Add(a, uint32(aV)+9)) = is
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = 0
a4:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	m.StepsLeft = b - 1
	Fn21927(m, l0, e, l2)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i0
	i2 = *(*int32)(unsafe.Add(a, uint32(k)+108))
	i3 = *(*int32)(unsafe.Add(a, uint32(k)))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+83)))
	if i4 != 0 {
		goto a5
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(k)+104))
	d8 = i5 + av*20 + 40
a6:
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = i2
	X = l2
	goto k
aZ:
	m.StepsLeft = b - 1
	iO = Fn21529(m, k, 20, d4, d3, l2)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	iS = Fn21529(m, k, 95, d7, d6, l2)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto a2
a3:
	b5 = 0
	m.StepsLeft = b - 1
	iW = Fn21529(m, k, 9, b5, b5, b5)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	goto a4
a5:
	d8 = 46129776
	goto a6
at:
	m.StepsLeft = b - 1
	i7 = Fn21529(m, k, 95, ea, d9, l2)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	X = l2
	goto k
C:
	io = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if io != 0 {
		e = io
		b0 = K
		goto ak
	}
	goto y
D:
	if 2 <= q {
		goto a7
	}
	if q != 1 {
		dT = l
		goto a8
	}
a9:
	ig = 8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(ig+n)))
	sN = m.G0
	P = sN - 16
	m.G0 = P
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = dO
	if dN == dO {
		goto bb
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if sO != 168 {
		goto bc
	}
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+44))
	if dP == 0 {
		goto bd
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+43)))
	if sP != 1 {
		goto be
	}
	ih = dP + 52
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ih)))
	sQ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if sQ != W {
		ih = dQ + 24
		goto bf
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	sR = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(sR)+72))
	if ij == 0 {
		goto bg
	}
	sS = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	sT = m.T0[ij].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ii, q, sS, P+12, P+8)
	a = m.M
	b = m.StepsLeft
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	if sT == 0 {
		goto bh
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if ik != 0 {
		goto bi
	}
	bY = 41
bj:
	iv = base.I64_extend_i32_u(bY)
	if W != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	sY = Fn21363(m, iv)
	a = m.M
	b = m.StepsLeft
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	t = sY
bl:
	if t == 0 {
		goto bm
	}
	if bY != 0 {
		goto bn
	}
bo:
	th = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(t))) = tl
	il = t + 40
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = il
	dR = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if dR != 0 {
		goto bp
	}
	dS = 1
bq:
	if dS != 0 {
		goto br
	}
bs:
	s1 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s3 | 16
	Q = t
g:
	m.G0 = P + 16
	dT = Q
a8:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+4)))
	if s4&32 != 0 {
		goto bt
	}
	in = ie
bu:
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	m.StepsLeft = b - 1
	Fn22107(m, l0, dM, in, l2, q, dT, s9)
	a = m.M
	b = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	if base.B2i32(q == 0)|dM != 0 {
		j = l2
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if q == 1 {
		goto bv
	}
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q <= tc {
		j = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dV
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	j = l2
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bX
	sJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ic = sJ & 192
	if ic == 0 {
		goto F
	}
	id = *(*int32)(unsafe.Add(a, uint32(n)+8))
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(id))))
	if sK&253 != 168 {
		goto F
	}
	*(*uint8)(unsafe.Add(a, uint32(id)+2)) = uint8(ic)
F:
	m.StepsLeft = b - 1
	Fn22004(m, l0, n, bX, 0, 2)
	a = m.M
	b = m.StepsLeft
	sL = m.ExcPending
	if sL != 0 {
		goto a
	}
	ie = bX
	dL = ia
	dM = ib
	goto D
G:
	if q == 1 {
		goto bw
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q <= h7 {
		goto bx
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h9 + q
	bW = h9 + 1
l:
	bX = bW
	ia = h3
	ib = 0
	goto E
by:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h2 + q
	bX = h2 + 1
	ia = aS
	ib = an
	goto E
b:
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if h0 == 0 {
		goto H
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dJ) {
		goto H
	}
	sF = dJ + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(sF)
	*(*int32)(unsafe.Add(a, uint32(l0+dJ<<2)+132)) = h0
H:
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if h1 == 0 {
		j = g
		goto c
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dK) {
		j = g
		goto c
	}
	sG = dK + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(sG)
	*(*int32)(unsafe.Add(a, uint32(l0+dK<<2)+132)) = h1
	j = g
	goto c
aD:
	ss = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ss == 0 {
		goto bz
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if hX == 2 {
		goto bA
	}
	hZ = hX
bB:
	if hZ&255 == 4 {
		goto bC
	}
	sz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	sA = Fn22100(m, l0, sz, d+84)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	sC = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	m.StepsLeft = b - 1
	sD = Fn21795(m, c, 71, 1811, sC, sA)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	g = l2
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	dv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bN = rz - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dx != 0 {
		goto bD
	}
	dF = r
	hH = 0
bE:
	hI = dw - 1
	if 2 <= dw {
		goto bF
	}
bG:
	if dw&1 != 0 {
		goto bH
	}
	m.StepsLeft = b - 1
	sh = Fn21794(m, c, 76, 0, l2)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
bI:
	if dF != 0 {
		goto bJ
	}
bK:
	sk = *(*int32)(unsafe.Add(a, uint32(c)))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(sk)+83)))
	if sl != 0 {
		goto bL
	}
	sm = *(*int32)(unsafe.Add(a, uint32(c)+104))
	sn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hT = 20
	hU = sm + sn*hT - hT
bM:
	so = int32(*(*uint8)(unsafe.Add(a, uint32(hU))))
	if so != 81 {
		goto I
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if hV <= 0 {
		goto I
	}
	sp = *(*int32)(unsafe.Add(a, uint32(c)+104))
	sq = 1
	*(*uint16)(unsafe.Add(a, uint32(sp+hV*20-18))) = uint16(sq)
I:
	m.StepsLeft = b - 1
	Fn21996(m, c, bN)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	g = l2
	goto b
aX:
	rb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if aq == 0 {
		goto J
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if rc == 0 {
		goto bN
	}
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if rf == 0 {
		goto J
	}
	rg = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	rh = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	ri = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	rj = *(*int32)(unsafe.Add(a, uint32(rh+ri*20)+16))
	m.StepsLeft = b - 1
	rk = Fn21795(m, c, 95, rg, rj, l2)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	g = l2
	goto b
aV:
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8760976, 0)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	g = l2
	goto b
aE:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+44))
	z = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	ao = 0
	if z < ao {
		du = z
		goto K
	}
	qU = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	if qU&32 == 0 {
		du = z
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if z == 0 {
		bM = ao
		goto L
	}
	if 4 <= uint32(z) {
		goto bO
	}
	hi = ao
	hj = ao
bP:
	dt = hj*12 + dq + 10
	hk = hi
	hl = z & 3
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qZ = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	hm = 1
	hn = int32(uint32(qZ^-1)>>5)&hm + hk
	ho = hl - hm
	if ho != 0 {
		dt = dt + 12
		hk = hn
		hl = ho
		goto bQ
	}
	bM = hn
L:
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(dq+z*12)+10)))
	if q0&32 == 0 {
		goto bR
	}
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+36)))
	du = q1 + (z - bM)
K:
	hp = base.I32_extend16_s(du)
bS:
	q2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	q3 = int32(*(*int16)(unsafe.Add(a, uint32(aT)+34)))
	hq = 1
	m.StepsLeft = b - 1
	q4 = Fn21794(m, c, 161, hp+q2*(q3+hq)+hq, l2)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	if z < 0 {
		g = l2
		goto b
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(q6+z*12)+5)))
	if q7 != 69 {
		g = l2
		goto b
	}
	m.StepsLeft = b - 1
	q8 = Fn21933(m, c, 88, l2)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	g = l2
	goto b
aH:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if qP&2 != 0 {
		goto C
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn21927(m, l0, qQ, l2)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qS = Fn21933(m, c, 184, l2)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	j = l2
	goto c
az:
	hf = 0
	m.StepsLeft = b - 1
	Fn22106(m, l0, e, l2, hf, hf)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	j = l2
	goto c
aA:
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dp = hd - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dp
	m.StepsLeft = b - 1
	qF = Fn21794(m, c, 76, 0, l2)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	he = hd - 1
	m.StepsLeft = b - 1
	Fn22105(m, l0, e, he, dp)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qI = Fn21794(m, c, 72, 1, l2)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21996(m, c, he)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qL = Fn21794(m, c, 87, l2, 0)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21996(m, c, dp)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	j = l2
	goto c
aW:
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(J)+28))
	if g1 != 0 {
		goto bT
	}
bU:
	m.StepsLeft = b - 1
	g3 = Fn22099(m, l0, J)
	a = m.M
	b = m.StepsLeft
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = g3
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(g4)
	g5 = g3
	g6 = g4
bV:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if g8 == 176 {
		goto bW
	}
	g9 = g8
bX:
	ha = g9 & 255
	if ha != 177 {
		goto bY
	}
	hb = J
bZ:
	qA = *(*int32)(unsafe.Add(a, uint32(hb)+20))
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	do = qB
b0:
	if g7 != do {
		goto b1
	}
	hc = g5
b2:
	qE = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	p = hc + qE
	goto d
av:
	qo = *(*int32)(unsafe.Add(a, uint32(l0)))
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(qo)+83)))
	if qp != 0 {
		p = 0
		goto d
	}
	if C != 139 {
		goto m
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if qq&16 == 0 {
		goto m
	}
	qr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(qs)))
	if g0 == 1 {
		goto m
	}
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if qt != 0 {
		g = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g0
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8789822, d+48)
	a = m.M
	b = m.StepsLeft
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	g = l2
	goto b
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if oV&1 != 0 {
		goto b3
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(W)+80)))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if oZ&128 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 14132
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 14133
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = l0
	o0 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+164)) = uint16(o0)
	m.StepsLeft = b - 1
	o1 = Fn21515(m, d+144, e)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+164)))
	if o3 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	o4 = Fn22103(m, l0, e, -1)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	p = o4
	goto d
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bB == 0 {
		goto N
	}
	dc = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	if dc < 0 {
		goto N
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bB)+40))
	if dc < oR {
		goto b4
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8987744, d+16)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	g = l2
	goto b
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oz = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oz <= c9 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c9 + 1
	oC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	by = oC + c9*20
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = gm
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = gm
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(by))) = 4294967368
b6:
	oD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	gn = Fn22100(m, l0, oD, d+84)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oF <= bz {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bz + 1
	oI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	am = oI + bz*20
	da = 0
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = da
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = gn
	*(*uint16)(unsafe.Add(a, uint32(am)+2)) = uint16(da)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(da)
	gq = bz
b8:
	db = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if oJ <= db {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = db + 1
	oM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bA = oM + db*20
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(bA)+16)) = gs
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = gs
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bA))) = 72
ca:
	oN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	oO = *(*int32)(unsafe.Add(a, uint32(c)))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(oO)+83)))
	if oP != 0 {
		goto cb
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gt = oQ + gq*20
cc:
	*(*int32)(unsafe.Add(a, uint32(gt)+8)) = oN
	g = l2
	goto b
aT:
	op = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	oq = Fn22100(m, l0, op, d+84)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if gh&532480 == 0 {
		c8 = c6
		goto O
	}
	aN = c6
	gi = gh
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gi&524288 != 0 {
		goto ce
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if ot != 114 {
		c8 = aN
		goto O
	}
	gj = aN + 12
cf:
	c7 = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if gk&532480 != 0 {
		aN = c7
		gi = gk
		goto cd
	}
	c8 = c7
O:
	ou = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(ou)+4)))
	gl = base.B2i32(ov == 0)
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	m.StepsLeft = b - 1
	ox = Fn21530(m, c, 92, oq, l2, gl^1, gl^base.B2i32(ow == 45))
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	g = l2
	goto b
au:
	oj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	gg = Fn22100(m, l0, oj, d+84)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ol <= c5 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c5 + 1
	oo = *(*int32)(unsafe.Add(a, uint32(c)+104))
	V = oo + c5*20
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = gg
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(bx)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(bx)
	g = l2
	goto b
aS:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	switch n7 - 154 {
	case 0:
		goto ch
	default:
	case 2:
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 67584
	ob = 156
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(ob)
	m.StepsLeft = b - 1
	oc = Fn22100(m, l0, d+144, d+84)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	of = Fn22100(m, l0, oe, d+80)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oh = Fn21795(m, c, 108, of, oc, l2)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	g = l2
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if nH&64 != 0 {
		goto cj
	}
	nM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	nN = Fn22100(m, l0, nM, d+84)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	nQ = Fn22100(m, l0, nP, d+80)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	cZ = 0
	c0 = nN
	c1 = nQ
ck:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	nS = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if nS <= c2 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c2 + 1
	nV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	U = nV + c2*20
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c1
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(c3)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(c3)
cm:
	if cZ == 0 {
		g = l2
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ga = bt + 2
	nW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if nW <= bt {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bt + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bu = nZ + bt*20
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = gc
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = ga
	*(*int64)(unsafe.Add(a, uint32(bu))) = 9
co:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+108))
	n0 = *(*int32)(unsafe.Add(a, uint32(c)))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(n0)+83)))
	if n1 != 0 {
		goto cp
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gd = n2 + cZ*20
cq:
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = bv
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if n3 <= bv {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bv + 1
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bw = n6 + bv*20
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(bw)+16)) = gf
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = gf
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bw))) = 76
	g = l2
	goto b
ax:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 1 < uint32((aj-43)&255) {
		cP = e
		goto n
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	cN = Fn22110(m, m1)
	a = m.M
	b = m.StepsLeft
	m2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	cO = Fn22110(m, m2)
	a = m.M
	b = m.StepsLeft
	fT = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if fT&268435457 != 268435456 {
		goto cs
	}
ct:
	if aj == 44 {
		goto cu
	}
	fV = cO
cv:
	cQ = fV
cw:
	if e != cQ {
		goto cx
	}
	fX = d + 84
	if aj == 44 {
		goto cy
	}
	aK = 16
cz:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+6)))
	if m8&64 == 0 {
		goto P
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+6)))
	if m9&64 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	bm = Fn22058(m, l0, fZ, l2)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+108))
	nb = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if nb <= bn {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = bn + 1
	ne = *(*int32)(unsafe.Add(a, uint32(h)+104))
	ak = ne + bn*20
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = bm
	*(*uint16)(unsafe.Add(a, uint32(ak)+2)) = uint16(cS)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(ak)+1)) = uint8(cS)
	f1 = bn
cB:
	nf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	ng = Fn22100(m, l0, nf, fX)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	aL = bm
	cU = ng
	cV = f1
	cW = bm
cC:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+108))
	ns = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if ns <= cX {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = cX + 1
	nv = *(*int32)(unsafe.Add(a, uint32(h)+104))
	T = nv + cX*20
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cW
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(cY)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(T)+1)) = uint8(cY)
cE:
	if cV != 0 {
		goto cF
	}
h:
	g = l2
	goto b
Q:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aE == 176 {
		goto cG
	}
	e6 = aE
cH:
	e7 = e6 & 255
	if e7 != 177 {
		goto cI
	}
	e8 = o
cJ:
	lh = *(*int32)(unsafe.Add(a, uint32(e8)+20))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	if li < 2 {
		goto R
	}
	if aE == 176 {
		goto cK
	}
	e9 = aE
cL:
	fa = e9 & 255
	if fa != 177 {
		goto cM
	}
	fb = o
cN:
	ll = *(*int32)(unsafe.Add(a, uint32(fb)+20))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	bc = lm
cO:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	S = ln - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = S
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if lo != 0 {
		g = l2
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if cy == 176 {
		goto cP
	}
	fc = cy
cQ:
	fd = fc & 255
	if fd != 177 {
		goto cR
	}
	fe = s
cS:
	lr = *(*int32)(unsafe.Add(a, uint32(fe)+20))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	ff = ls
cT:
	if ff != bc {
		goto cU
	}
	lu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aE == 139 {
		goto cV
	}
	fg = r
	fh = cy
cW:
	if fh&255 == 139 {
		goto cX
	}
	fi = r
cY:
	if N == 56 {
		goto cZ
	}
	fj = N
c0:
	if N == 58 {
		goto c1
	}
	fk = fj
c2:
	if N == 53 {
		goto c3
	}
	fl = fk
c4:
	m.StepsLeft = b - 1
	lA = Fn21794(m, i, 72, 1, l2)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	fm = bc - 1
	fn = l0 + 132
	A = 0
	cz = r
	ad = 8
	cA = fl
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = fo
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = fo
	if cz != 0 {
		goto c6
	}
c7:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch fq - 176 {
	case 0:
		goto c8
	case 1:
		goto c9
	default:
	}
	ft = 0
	if fq != 139 {
		bd = ft
		ae = ft
		goto o
	}
	fu = fg
da:
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = ar
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = ar
	lK = 178
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(lK)
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = o
	lL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+20))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = lN
	*(*uint16)(unsafe.Add(a, uint32(d)+176)) = uint16(A)
	bd = d + 144
	ae = A + fu
o:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch fw - 176 {
	case 0:
		goto db
	case 1:
		goto dc
	default:
	}
	fz = 0
	if fw != 139 {
		be = fz
		af = fz
		goto p
	}
	fA = fi
dd:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = as
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = as
	lV = 178
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(lV)
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = s
	lW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+20))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = lY
	*(*uint16)(unsafe.Add(a, uint32(d)+120)) = uint16(A)
	be = d + 88
	af = A + fA
p:
	fC = *(*int32)(unsafe.Add(a, uint32(i)+108))
	cD = cA & 255
	m.StepsLeft = b - 1
	Fn22101(m, l0, bd, be, cD, ae, af, S, cw, int32(uint32(lu)>>10)&1)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if fD == 0 {
		goto S
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(cE) {
		goto S
	}
	l6 = cE + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(l6)
	*(*int32)(unsafe.Add(a, uint32(fn+cE<<2))) = fD
S:
	fE = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if fE == 0 {
		goto T
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(cF) {
		goto T
	}
	l7 = cF + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(l7)
	*(*int32)(unsafe.Add(a, uint32(fn+cF<<2))) = fE
T:
	switch cD - 55 {
	case 0, 2:
		goto de
	default:
		aF = fC
	}
q:
	fF = *(*int32)(unsafe.Add(a, uint32(i)+112))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if cx == 0 {
		goto df
	}
	if fF <= ag {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = ag + 1
	mi = *(*int32)(unsafe.Add(a, uint32(i)+104))
	aG = mi + ag*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(aG))) = 93
r:
	if A != fm {
		goto dh
	}
	mp = *(*int32)(unsafe.Add(a, uint32(i)+108))
	mq = *(*int32)(unsafe.Add(a, uint32(i)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+83)))
	if mr != 0 {
		goto di
	}
	ms = *(*int32)(unsafe.Add(a, uint32(i)+104))
	fN = ms + aF*20
dj:
	*(*int32)(unsafe.Add(a, uint32(fN)+8)) = mp
	m.StepsLeft = b - 1
	Fn21996(m, i, S)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	if N != 53 {
		g = l2
		goto b
	}
	m.StepsLeft = b - 1
	mu = Fn21794(m, i, 19, l2, l2)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	g = l2
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	N = C
	cw = r
	cx = 1
	e5 = 0
	goto Q
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	if C == 45 {
		goto dk
	}
	e4 = 53
dl:
	N = e4
	cw = 128
	cx = r
	e5 = 1
	goto Q
aw:
	k5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn21927(m, l0, k5, l2)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k7 = m.G0
	eZ = k7 - 16
	m.G0 = eZ
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if e0 == 0 {
		goto dm
	}
	e1 = 0
	ac = eY + 1
	bb = 67
	e2 = e0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[40]))))
	D = k8 | e1<<8
	if D <= 1668050785 {
		goto do
	}
	if base.B2i32(D != 1668050786)&base.B2i32(D != 1952807028) != 0 {
		goto s
	}
	e3 = 66
dp:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aC = e3
	aD = lc
t:
	if aD != 0 {
		e1 = D
		ac = ac + 1
		bb = aC
		e2 = aD
		goto dn
	}
	cv = aC
U:
	m.G0 = eZ + 16
	m.StepsLeft = b - 1
	ld = Fn21794(m, c, 89, l2, base.I32_extend8_s(cv))
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	j = l2
	goto c
aU:
	k4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	p = k4
	goto d
aM:
	k1 = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	m.StepsLeft = b - 1
	k2 = Fn21794(m, c, 79, k1, l2)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	j = l2
	goto c
aK:
	kR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cs = 2
	eN = kR + cs
	m.StepsLeft = b - 1
	kS = Fn23713(m, eN)
	a = m.M
	b = m.StepsLeft
	eO = 1
	a8 = kS&1073741823 - eO
	kT = base.I32_div_s(a8, cs)
	kU = *(*int32)(unsafe.Add(a, uint32(c)))
	kV = base.I32_div_s(a8, cs)
	m.StepsLeft = b - 1
	a9 = Fn21377(m, kU, base.I64_extend_i32_u(kV+eO))
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if a9 != 0 {
		goto dq
	}
dr:
	m.StepsLeft = b - 1
	kZ = Fn21925(m, c, 78, kT, l2, 0, a9, -7)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	j = l2
	goto c
aF:
	kO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	m.StepsLeft = b - 1
	kP = Fn21795(m, c, 76, 0, l2, l2+kO-1)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	j = l2
	goto c
aI:
	kM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn22070(m, c, l2, kM)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	j = l2
	goto c
aJ:
	kK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	Fn22098(m, c, kK, 0, l2)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	j = l2
	goto c
aQ:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if eJ&532480 == 0 {
		cr = e
		goto V
	}
	aB = e
	eK = eJ
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eK&524288 != 0 {
		goto dt
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if kF != 114 {
		cr = aB
		goto V
	}
	eL = aB + 12
du:
	cq = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if eM&532480 != 0 {
		aB = cq
		eK = eM
		goto ds
	}
	cr = cq
V:
	kG = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+4)))
	m.StepsLeft = b - 1
	kI = Fn21794(m, c, 72, base.B2i32(kH == 0), l2)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	j = l2
	goto c
aL:
	m.StepsLeft = b - 1
	Fn22096(m, l0, e, 0, l2)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	j = l2
	goto c
B:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ju&32 != 0 {
		goto dv
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if cc < 0 {
		goto dw
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if jU == 0 {
		cm = cc
		goto W
	}
	ci = 0
	jV = m.G0
	F = jV - 32
	m.G0 = F
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if eu == ci {
		ab = ci
		goto i
	}
	jW = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	G = eu
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if jX != jW {
		goto X
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if jY != jZ {
		goto X
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if j1 != 0 {
		goto dy
	}
	cj = r
dz:
	j8 = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	H = Fn22058(m, l0, j8, l2)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(I)+112))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+108))
	if ka <= a5 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = a5 + 1
	kd = *(*int32)(unsafe.Add(a, uint32(I)+104))
	a6 = kd + a5*20
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(a6))) = 97
	ck = a5
dB:
	ke = *(*int32)(unsafe.Add(a, uint32(I)))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+83)))
	if kf == 0 {
		goto dC
	}
dD:
	eA = *(*int32)(unsafe.Add(a, uint32(G)))
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = eB
	it = 0
	*(*int64)(unsafe.Add(a, uint32(F)+20)) = it
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = it
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 14195
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l0
	if eA == eB {
		goto u
	}
	m.StepsLeft = b - 1
	kj = Fn21515(m, F+4, eA)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(F)+24)))
	if kl == 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	km = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	cl = *(*int32)(unsafe.Add(a, uint32(aA)+108))
	if km <= cl {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+108)) = cl + 1
	kp = *(*int32)(unsafe.Add(a, uint32(aA)+104))
	a7 = kp + cl*20
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(a7))) = 184
u:
	if cj == 0 {
		ab = H
		goto i
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	kr = kq&65407 | j0&128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(kr)
	eD = *(*int32)(unsafe.Add(a, uint32(L)+108))
	ks = *(*int32)(unsafe.Add(a, uint32(L)))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+83)))
	if kt != 0 {
		goto dF
	}
	ku = *(*int32)(unsafe.Add(a, uint32(L)+104))
	eE = ku + cj*20
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(eE)+12)) = H
	ab = H
i:
	m.G0 = F + 32
	if ab != 0 {
		p = ab
		goto d
	}
	cm = cc
W:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(e)+44))
	kx = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	m.StepsLeft = b - 1
	Fn22035(m, kv, kw, cm, kx, l2)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	if cn == 0 {
		goto Y
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(co)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz)+83)))
	if kA == 0 {
		goto dG
	}
	cp = 46129776
dH:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if eH != 95 {
		goto dI
	}
	eI = cn
dJ:
	*(*uint16)(unsafe.Add(a, uint32(cp)+2)) = uint16(eI)
Y:
	p = l2
	goto d
aP:
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ja = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	if b7 < ja {
		goto dK
	}
	m.StepsLeft = b - 1
	js = Fn21794(m, c, 76, 0, l2)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	g = l2
	goto b
dK:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if jb == 0 {
		goto dL
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if jd != 0 {
		goto dM
	}
	jn = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if jn != 0 {
		goto B
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e)+28))
	jp = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	m.StepsLeft = b - 1
	jq = Fn21795(m, c, 95, jo, jp, l2)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	j = l2
	goto c
dL:
	jc = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	p = jc + b7
	goto d
dM:
	je = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	b8 = je + b7*20
	ec = *(*int32)(unsafe.Add(a, uint32(b8)))
	jf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	m.StepsLeft = b - 1
	jh = Fn21795(m, c, 95, jf, jg, l2)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	if ec == 0 {
		j = l2
		goto c
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	if ed < 0 {
		j = l2
		goto c
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(jj+ed*12)+5)))
	if jk != 69 {
		j = l2
		goto c
	}
	m.StepsLeft = b - 1
	jl = Fn21933(m, c, 88, l2)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	j = l2
	goto c
dv:
	jv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	b9 = Fn22058(m, l0, jv, l2)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	ee = 68
	ca = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	if ca < 0 {
		cb = ee
		goto Z
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+44))
	jx = int32(*(*int16)(unsafe.Add(a, uint32(ef)+34)))
	if jx <= ca {
		cb = ee
		goto Z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	eg = int32(*(*int8)(unsafe.Add(a, uint32(jy+ca*12)+5)))
	if eg < 66 {
		p = b9
		goto d
	}
	cb = eg
Z:
	eh = 1
	m.StepsLeft = b - 1
	jz = Fn21925(m, c, 97, b9, eh, 0, cb<<(uint(eh)%32)&254+44661964, -1)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	p = b9
	goto d
dw:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if !(aW < 0) {
		cm = aW - 1
		goto W
	}
	y = int32(*(*int16)(unsafe.Add(a, uint32(e)+32)))
	if y < 0 {
		goto dN
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+44))
	Z = 0
	if y < Z {
		ch = y
		goto aa
	}
	jB = *(*int32)(unsafe.Add(a, uint32(az)+28))
	if jB&32 == 0 {
		ch = y
		goto aa
	}
	cd = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if y == 0 {
		a0 = Z
		goto ab
	}
	if 4 <= uint32(y) {
		goto dO
	}
	ek = Z
	el = Z
dP:
	cg = el*12 + cd + 10
	em = ek
	en = y & 3
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	eo = 1
	ep = int32(uint32(jG^-1)>>5)&eo + em
	eq = en - eo
	if eq != 0 {
		cg = cg + 12
		em = ep
		en = eq
		goto dQ
	}
	a0 = ep
ab:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(cd+y*12)+10)))
	if jH&32 == 0 {
		goto dR
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(az)+36)))
	ch = jI + (y - a0)
aa:
	er = base.I32_extend16_s(ch)
dS:
	a1 = er - aW
	jJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	R = jJ + y*12
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(R)+10)))
	if a2&96 != 0 {
		goto dT
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if jP != 69 {
		p = a1
		goto d
	}
	m.StepsLeft = b - 1
	jQ = Fn21794(m, c, 82, a1, l2)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jS = Fn21933(m, c, 88, l2)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	j = l2
	goto c
dN:
	p = aW ^ -1
	goto d
dO:
	aa = cd + 46
	ei = Z
	ej = Z
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(aa-36))))
	aX = -1
	aY = 5
	aZ = 1
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(aa-24))))
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(aa-12))))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ce = int32(uint32(jC^aX)>>(uint(aY)%32))&aZ + ei + int32(uint32(jD^aX)>>(uint(aY)%32))&aZ + int32(uint32(jE^aX)>>(uint(aY)%32))&aZ + int32(uint32(jF^aX)>>(uint(aY)%32))&aZ
	cf = ej + 4
	if y&32764 != cf {
		aa = aa + 48
		ei = ce
		ej = cf
		goto dU
	}
	if y&3 == 0 {
		a0 = ce
		goto ab
	}
	ek = ce
	el = cf
	goto dP
dR:
	er = base.I32_extend16_s(a0)
	goto dS
dT:
	if a2&256 != 0 {
		goto dV
	}
	es = a2 | 256
	*(*uint16)(unsafe.Add(a, uint32(R)+10)) = uint16(es)
	if a2&128 != 0 {
		goto dW
	}
	et = es
dX:
	jO = et & 65151
	*(*uint16)(unsafe.Add(a, uint32(R)+10)) = uint16(jO)
	p = a1
	goto d
dV:
	jK = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jK
	m.StepsLeft = b - 1
	Fn21414(m, l0, 9003077, d)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	p = 0
	goto d
dW:
	m.StepsLeft = b - 1
	Fn22095(m, l0, az, R, a1)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(R)+10)))
	et = jN
	goto dX
dY:
	ab = ci
	goto i
X:
	eF = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if eF != 0 {
		G = eF
		goto dx
	}
	goto dY
dy:
	ev = *(*int32)(unsafe.Add(a, uint32(G)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+108))
	j2 = *(*int32)(unsafe.Add(a, uint32(L)+112))
	if j2 <= a3 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(L)+108)) = a3 + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(L)+104))
	ex = 20
	a4 = j5 + a3*ex
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(a4))) = ex
	ey = a3
d0:
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	j7 = j6 & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(j7)
	cj = ey
	goto dz
dZ:
	ew = 0
	m.StepsLeft = b - 1
	j3 = Fn21529(m, L, 20, ev, ew, ew)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	ey = j3
	goto d0
dA:
	m.StepsLeft = b - 1
	kb = Fn21529(m, I, 97, H, 1, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	ck = kb
	goto dB
dC:
	kg = *(*int32)(unsafe.Add(a, uint32(I)+104))
	if ck < 0 {
		goto d1
	}
	ez = ck
d2:
	m.StepsLeft = b - 1
	Fn21519(m, I, kg+ez*20, G+17, 1)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto dD
d1:
	kh = *(*int32)(unsafe.Add(a, uint32(I)+108))
	ez = kh - 1
	goto d2
dE:
	eC = 0
	m.StepsLeft = b - 1
	kn = Fn21529(m, aA, 184, H, eC, eC)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto u
dF:
	*(*int32)(unsafe.Add(a, _consts[41])) = eD
	*(*int32)(unsafe.Add(a, _consts[42])) = H
	ab = H
	goto i
dG:
	kB = *(*int32)(unsafe.Add(a, uint32(co)+104))
	kC = *(*int32)(unsafe.Add(a, uint32(co)+108))
	eG = 20
	cp = kB + kC*eG - eG
	goto dH
dI:
	if eH != 180 {
		goto Y
	}
	eI = cn & 1
	goto dJ
dt:
	kE = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	eL = kE + 8
	goto du
dq:
	eP = 0
	if 2 <= a8 {
		goto d3
	}
	eX = eP
d4:
	kY = 0
	*(*uint8)(unsafe.Add(a, uint32(eX+a9))) = uint8(kY)
	goto dr
d3:
	ct = 0
	cu = eP
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = ct + eN
	ba = 1
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+ba))))
	eS = 7
	eT = 9
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	kX = (int32(uint32(base.I32_extend8_s(eR<<(uint(ba)%32)))>>(uint(eS)%32))&eT+eR)&15 | (int32(uint32(base.I32_extend8_s(eU<<(uint(ba)%32)))>>(uint(eS)%32))&eT+eU)<<4
	*(*uint8)(unsafe.Add(a, uint32(cu+a9))) = uint8(kX)
	eV = cu + ba
	eW = ct + 2
	if eW < a8-1 {
		ct = eW
		cu = eV
		goto d5
	}
	eX = eV
	goto d4
dm:
	cv = 67
	goto U
s:
	if base.B2i32(D != 1919246700)&base.B2i32(D != 1718382433)&base.B2i32(D != 1685026146)|base.B2i32(bb != 67) == 0 {
		goto d6
	}
	if D&16777215 != 6909556 {
		e3 = bb
		goto dp
	}
	cv = 68
	goto U
d7:
	switch bb - 67 {
	case 0, 2:
		goto d8
	default:
		goto s
	}
do:
	if D == 1651273570 {
		goto d7
	}
	if D != 1667785074 {
		goto s
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aC = 66
	aD = k9
	goto t
d8:
	la = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aC = 65
	aD = la
	goto t
d6:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aC = 69
	aD = lb
	goto t
dk:
	e4 = 54
	goto dl
R:
	cI = 0
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if base.B2i32(cx == cI)|base.B2i32(mw&64 == cI) == cI {
		goto d9
	}
	m.StepsLeft = b - 1
	mz = Fn22100(m, l0, o, d+84)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = mz
	mB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	mC = Fn22100(m, l0, mB, d+80)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = mC
	cJ = 0
ea:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if mE <= cK {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = cK + 1
	mH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bj = mH + cK*20
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(bj)+16)) = fO
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = fO
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bj))) = 4294967368
ec:
	mI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+144))
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn22101(m, l0, o, mI, N, cL, cM, mJ+2, cw, int32(uint32(mK)>>10)&1)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if e5 != 0 {
		goto ed
	}
	if fP <= ai {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ai + 1
	mR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aI = mR + ai*20
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(aI))) = 93
ef:
	if cJ == 0 {
		g = l2
		goto b
	}
	mS = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = b - 1
	mT = Fn21794(m, c, 9, 0, mS+2)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	mW = *(*int32)(unsafe.Add(a, uint32(c)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+83)))
	if mX != 0 {
		goto eg
	}
	mY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	fS = mY + cJ*20
eh:
	*(*int32)(unsafe.Add(a, uint32(fS)+8)) = mV
	m.StepsLeft = b - 1
	mZ = Fn21794(m, c, 76, 0, l2)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	g = l2
	goto b
cG:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	e6 = lf
	goto cH
cI:
	if e7 != 139 {
		goto R
	}
	lg = *(*int32)(unsafe.Add(a, uint32(o)+20))
	e8 = lg
	goto cJ
cK:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	e9 = lj
	goto cL
cM:
	if fa != 139 {
		bc = 1
		goto cO
	}
	lk = *(*int32)(unsafe.Add(a, uint32(o)+20))
	fb = lk
	goto cN
cP:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	fc = lp
	goto cQ
cR:
	if fd != 139 {
		ff = 1
		goto cT
	}
	lq = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fe = lq
	goto cS
cU:
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8760976, 0)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	g = l2
	goto b
cV:
	m.StepsLeft = b - 1
	lv = Fn22099(m, l0, o)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	fg = lv
	fh = lx
	goto cW
cX:
	m.StepsLeft = b - 1
	ly = Fn22099(m, l0, s)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	fi = ly
	goto cY
cZ:
	fj = 57
	goto c0
c1:
	fk = 55
	goto c2
c3:
	fl = 54
	goto c4
c6:
	lC = *(*int32)(unsafe.Add(a, uint32(i)))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(lC)+83)))
	if lD != 0 {
		goto ei
	}
	lE = *(*int32)(unsafe.Add(a, uint32(i)+104))
	fp = lE + cz*20
ej:
	lF = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = lF
	goto c7
ei:
	fp = 46129776
	goto ej
c9:
	lO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	fv = *(*int32)(unsafe.Add(a, uint32(lO+ad)))
	m.StepsLeft = b - 1
	lP = Fn22100(m, l0, fv, d+204)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	bd = fv
	ae = lP
	goto o
c8:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if fr != 177 {
		goto ek
	}
	fs = *(*int32)(unsafe.Add(a, uint32(o)+20))
	lH = *(*int32)(unsafe.Add(a, uint32(fs)))
	if lH < 2 {
		cB = o
		goto ac
	}
	lI = *(*int32)(unsafe.Add(a, uint32(fs+ad)))
	cB = lI
ac:
	lJ = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bd = cB
	ae = A + lJ
	goto o
ek:
	if fr != 139 {
		cB = o
		goto ac
	}
	lG = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fu = lG
	goto da
dc:
	lZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(lZ+ad)))
	m.StepsLeft = b - 1
	l3 = Fn22100(m, l0, fB, d+200)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	be = fB
	af = l3
	goto p
db:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if fx != 177 {
		goto el
	}
	fy = *(*int32)(unsafe.Add(a, uint32(s)+20))
	lS = *(*int32)(unsafe.Add(a, uint32(fy)))
	if lS < 2 {
		cC = s
		goto ad
	}
	lT = *(*int32)(unsafe.Add(a, uint32(fy+ad)))
	cC = lT
ad:
	lU = *(*int32)(unsafe.Add(a, uint32(s)+28))
	be = cC
	af = A + lU
	goto p
el:
	if fx != 139 {
		cC = s
		goto ad
	}
	lR = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fA = lR
	goto dd
de:
	if fm <= A {
		aF = fC
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)+108))
	l8 = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if !(l8 <= bf) {
		*(*int32)(unsafe.Add(a, uint32(i)+108)) = bf + 1
		mb = *(*int32)(unsafe.Add(a, uint32(i)+104))
		bg = mb + bf*20
		iu = 0
		*(*int64)(unsafe.Add(a, uint32(bg)+1)) = iu
		mc = 59
		*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(mc)
		*(*int64)(unsafe.Add(a, uint32(bg)+9)) = iu
		*(*int32)(unsafe.Add(a, uint32(bg)+16)) = 0
		aF = bf
		goto q
	}
	cG = 0
	m.StepsLeft = b - 1
	l9 = Fn21529(m, i, 59, cG, cG, cG)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	aF = l9
	goto q
df:
	if !(fF <= ag) {
		*(*int32)(unsafe.Add(a, uint32(i)+108)) = ag + 1
		mf = *(*int32)(unsafe.Add(a, uint32(i)+104))
		bh = mf + ag*20
		fH = 0
		*(*int32)(unsafe.Add(a, uint32(bh)+16)) = fH
		*(*int32)(unsafe.Add(a, uint32(bh)+12)) = fH
		*(*int32)(unsafe.Add(a, uint32(bh)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(bh))) = 72
		goto r
	}
	fG = 0
	m.StepsLeft = b - 1
	md = Fn21529(m, i, 72, fG, l2, fG)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto r
dg:
	m.StepsLeft = b - 1
	mg = Fn21529(m, i, 93, ae, l2, af)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	goto r
dh:
	fI = *(*int32)(unsafe.Add(a, uint32(i)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if cD == 54 {
		goto em
	}
	if fI <= ah {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = ah + 1
	mo = *(*int32)(unsafe.Add(a, uint32(i)+104))
	bi = mo + ah*20
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = fL
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = fL
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(bi))) = 9
eo:
	if A == bc-2 {
		goto ep
	}
	fM = cA
eq:
	cH = fM
ae:
	A = A + 1
	cz = aF
	ad = ad + 16
	cA = cH
	goto c5
em:
	if !(fI <= ah) {
		*(*int32)(unsafe.Add(a, uint32(i)+108)) = ah + 1
		ml = *(*int32)(unsafe.Add(a, uint32(i)+104))
		aH = ml + ah*20
		fJ = 0
		*(*int32)(unsafe.Add(a, uint32(aH)+16)) = fJ
		*(*int32)(unsafe.Add(a, uint32(aH)+12)) = fJ
		*(*int32)(unsafe.Add(a, uint32(aH)+8)) = S
		*(*int32)(unsafe.Add(a, uint32(aH)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(aH))) = 52
		cH = 54
		goto ae
	}
	m.StepsLeft = b - 1
	mj = Fn21529(m, i, 52, l2, S, 0)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	cH = 54
	goto ae
en:
	fK = 0
	m.StepsLeft = b - 1
	mm = Fn21529(m, i, 9, fK, S, fK)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto eo
ep:
	fM = N
	goto eq
di:
	fN = 46129776
	goto dj
d9:
	m.StepsLeft = b - 1
	mx = Fn22102(m, l0, e, d+76, d+144, d+84, d+80)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	cJ = mx
	goto ea
eb:
	m.StepsLeft = b - 1
	mF = Fn21529(m, c, 72, 1, l2, 0)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	goto ec
ed:
	if !(fP <= ai) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = ai + 1
		mO = *(*int32)(unsafe.Add(a, uint32(c)+104))
		bk = mO + ai*20
		fR = 0
		*(*int32)(unsafe.Add(a, uint32(bk)+16)) = fR
		*(*int32)(unsafe.Add(a, uint32(bk)+12)) = fR
		*(*int32)(unsafe.Add(a, uint32(bk)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(bk))) = 72
		g = l2
		goto b
	}
	fQ = 0
	m.StepsLeft = b - 1
	mM = Fn21529(m, c, 72, fQ, l2, fQ)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	g = l2
	goto b
ee:
	m.StepsLeft = b - 1
	mP = Fn21529(m, c, 93, cL, l2, cM)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto ef
eg:
	fS = 46129776
	goto eh
n:
	cQ = cP
	goto cw
er:
	if base.B2i32(fT&536870913 != 536870912)&base.B2i32(fU&268435457 != 268435456) != 0 {
		cP = e
		goto n
	}
	if aj == 44 {
		goto es
	}
	fW = cN
et:
	cP = fW
	goto n
cs:
	fU = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if fU&536870913 != 536870912 {
		goto er
	}
	goto ct
cu:
	fV = cN
	goto cv
es:
	fW = cO
	goto et
cx:
	m.StepsLeft = b - 1
	bl = Fn22058(m, l0, cQ, l2)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)+108))
	m4 = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if !(m4 <= cR) {
		*(*int32)(unsafe.Add(a, uint32(h)+108)) = cR + 1
		m7 = *(*int32)(unsafe.Add(a, uint32(h)+104))
		aJ = m7 + cR*20
		*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bl
		*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bl
		*(*int32)(unsafe.Add(a, uint32(aJ))) = 44
		goto h
	}
	m.StepsLeft = b - 1
	m5 = Fn21529(m, h, 44, bl, bl, l2)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto h
cy:
	aK = 17
	goto cz
P:
	m.StepsLeft = b - 1
	bo = Fn22058(m, l0, fY, l2)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(nj)+6)))
	if nk&64 != 0 {
		goto eu
	}
	f4 = 0
	f5 = r
ev:
	np = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	nq = Fn22100(m, l0, np, fX)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	aL = f4
	cU = bo
	cV = f5
	cW = nq
	goto cC
cA:
	f0 = 0
	m.StepsLeft = b - 1
	nc = Fn21529(m, h, aK, bm, f0, f0)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	f1 = nc
	goto cB
eu:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+108))
	nl = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if nl <= bp {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = bp + 1
	no = *(*int32)(unsafe.Add(a, uint32(h)+104))
	al = no + bp*20
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = cT
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bo
	*(*uint16)(unsafe.Add(a, uint32(al)+2)) = uint16(cT)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(al)+1)) = uint8(cT)
	f3 = bp
ex:
	f4 = bo
	f5 = f3
	goto ev
ew:
	f2 = 0
	m.StepsLeft = b - 1
	nm = Fn21529(m, h, aK, bo, f2, f2)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	f3 = nm
	goto ex
cD:
	m.StepsLeft = b - 1
	nt = Fn21529(m, h, aj, cW, cU, l2)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	goto cE
cF:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+108))
	f6 = bq + 2
	nw = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if nw <= bq {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = bq + 1
	nz = *(*int32)(unsafe.Add(a, uint32(h)+104))
	br = nz + bq*20
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = f8
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = f8
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = f6
	*(*int64)(unsafe.Add(a, uint32(br))) = 9
ez:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+108))
	nA = *(*int32)(unsafe.Add(a, uint32(h)))
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(nA)+83)))
	if nB != 0 {
		goto eA
	}
	nC = *(*int32)(unsafe.Add(a, uint32(h)+104))
	f9 = nC + cV*20
eB:
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = bs
	nD = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if nD <= bs {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = bs + 1
	nG = *(*int32)(unsafe.Add(a, uint32(h)+104))
	aM = nG + bs*20
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = 43
	goto h
ey:
	f7 = 0
	m.StepsLeft = b - 1
	nx = Fn21529(m, h, 9, f7, f6, f7)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto ez
eA:
	f9 = 46129776
	goto eB
eC:
	m.StepsLeft = b - 1
	nE = Fn21529(m, h, 43, aL, aL, l2)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto h
cj:
	m.StepsLeft = b - 1
	nI = Fn22102(m, l0, e, d+76, d+144, d+84, d+80)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	nK = *(*int32)(unsafe.Add(a, uint32(d)+76))
	nL = *(*int32)(unsafe.Add(a, uint32(d)+144))
	cZ = nI
	c0 = nK
	c1 = nL
	goto ck
cl:
	m.StepsLeft = b - 1
	nT = Fn21529(m, c, C, c1, c0, l2)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	goto cm
cn:
	gb = 0
	m.StepsLeft = b - 1
	nX = Fn21529(m, c, 9, gb, ga, gb)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	goto co
cp:
	gd = 46129776
	goto cq
cr:
	ge = 0
	m.StepsLeft = b - 1
	n4 = Fn21529(m, c, 76, ge, l2, ge)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	g = l2
	goto b
ch:
	n9 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	m.StepsLeft = b - 1
	Fn22098(m, c, n9, 1, l2)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	j = l2
	goto c
ci:
	m.StepsLeft = b - 1
	Fn22096(m, l0, c4, 1, l2)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	j = l2
	goto c
cg:
	m.StepsLeft = b - 1
	om = Fn21529(m, c, C, gg, l2, 0)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	g = l2
	goto b
ce:
	os = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	gj = os + 8
	goto cf
b5:
	m.StepsLeft = b - 1
	oA = Fn21529(m, c, 72, 1, l2, 0)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	goto b6
b7:
	gp = 0
	m.StepsLeft = b - 1
	oG = Fn21529(m, c, C, gn, gp, gp)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	gq = oG
	goto b8
b9:
	gr = 0
	m.StepsLeft = b - 1
	oK = Fn21529(m, c, 72, gr, l2, gr)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	goto ca
cb:
	gt = 46129776
	goto cc
b4:
	oT = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	oU = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	p = oT + (oU + dc)
	goto d
b3:
	oW = *(*int32)(unsafe.Add(a, uint32(e)+44))
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+56))
	p = oX
	goto d
M:
	n = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if n != 0 {
		goto eD
	}
	q = r
eE:
	o7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.StepsLeft = b - 1
	l = Fn21560(m, W, o7, q, oY, 0)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	if l == 0 {
		goto v
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if o9 != 0 {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dd&262144 == 0 {
		goto af
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if pa != 0 {
		goto af
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(W)+24)))
	if pb&32 == 0 {
		goto v
	}
af:
	de = 0
	if base.B2i32(n == de)|base.B2i32(dd&4194304 == de) == de {
		goto eF
	}
	if dd&2621440 != 0 {
		goto eG
	}
eH:
	if 0 < q {
		goto eI
	}
	gW = 0
	if n != 0 {
		h3 = gW
		goto G
	}
	gX = r
	gY = gW
eJ:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = gZ
	ie = gZ
	dL = gX
	dM = gY
	goto D
eD:
	o6 = *(*int32)(unsafe.Add(a, uint32(n)))
	q = o6
	goto eE
v:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8987720, d+32)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	g = l2
	goto b
eF:
	pc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gu = m.G0
	B = gu + -64
	m.G0 = B
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch pc {
	case 0:
		goto eK
	case 1:
		goto eL
	case 2:
		goto eM
	case 3:
		goto eN
	case 4:
		goto eO
	case 5:
		goto eP
	default:
	}
	pA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	pB = Fn22058(m, l0, pA, l2)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	u = pB
e:
	m.G0 = B - -64
	p = u
	goto d
eO:
	p3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	gO = Fn22028(m, p3)
	a = m.M
	b = m.StepsLeft
	if 65 <= gO {
		goto eQ
	}
	gP = 8689288
eR:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+108))
	p5 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if p5 <= bE {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = bE + 1
	p8 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bF = p8 + bE*20
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(bF)+16)) = gR
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = gR
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bF))) = 118
	dm = bE
eT:
	p9 = *(*int32)(unsafe.Add(a, uint32(f)))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(p9)+83)))
	if qa != 0 {
		u = l2
		goto e
	}
	qb = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if dm < 0 {
		goto eU
	}
	gS = dm
eV:
	m.StepsLeft = b - 1
	Fn21519(m, f, qb+gS*20, gP, 0)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	u = l2
	goto e
eL:
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if pR == 168 {
		goto eW
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pZ = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if pZ <= dl {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = dl + 1
	p2 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	bD = p2 + dl*20
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = gN
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = gN
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bD))) = 76
	u = l2
	goto e
eM:
	pK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	pL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	m.StepsLeft = b - 1
	gH = Fn22111(m, l0, pK, pL, -1)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pN = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if pN <= dj {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = dj + 1
	pQ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aQ = pQ + dj*20
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = gI
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = gI
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = gH
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 72
	u = l2
	goto e
eN:
	pD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(n)+24))
	m.StepsLeft = b - 1
	gF = Fn22108(m, 0, pD, pE, -1)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pG = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if pG <= di {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = di + 1
	pJ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aP = pJ + di*20
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = gG
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = gG
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = gF
	*(*int32)(unsafe.Add(a, uint32(aP))) = 72
	u = l2
	goto e
eP:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = at
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	px = 158
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(px)
	m.StepsLeft = b - 1
	py = Fn22058(m, l0, gu+-56, l2)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	u = py
	goto e
eK:
	gv = *(*int32)(unsafe.Add(a, uint32(n)))
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	df = gw - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = df
	pd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.StepsLeft = b - 1
	Fn21927(m, l0, pd, l2)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	if 2 <= gv {
		goto e0
	}
e1:
	pl = *(*int32)(unsafe.Add(a, uint32(f)))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(pl)+83)))
	if pm != 0 {
		goto e2
	}
	pn = *(*int32)(unsafe.Add(a, uint32(f)+104))
	po = *(*int32)(unsafe.Add(a, uint32(f)+108))
	gA = 20
	gB = pn + po*gA - gA
e3:
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if pp != 81 {
		goto ag
	}
	gC = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if gC <= 0 {
		goto ag
	}
	pq = *(*int32)(unsafe.Add(a, uint32(f)+104))
	pr = 1
	*(*uint16)(unsafe.Add(a, uint32(pq+gC*20-18))) = uint16(pr)
ag:
	gD = 0
	gE = gD - gw
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ps = *(*int32)(unsafe.Add(a, uint32(bC)+64))
	pt = *(*int32)(unsafe.Add(a, uint32(bC)+68))
	if ps+pt < gD {
		goto e4
	}
	pv = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	pw = *(*int32)(unsafe.Add(a, uint32(f)+108))
	*(*int32)(unsafe.Add(a, uint32(pv+gE<<2))) = pw
	u = l2
	goto e
e0:
	dg = n + 24
	gx = gv - 1
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pf = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if pf <= dh {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = dh + 1
	pi = *(*int32)(unsafe.Add(a, uint32(f)+104))
	aO = pi + dh*20
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = gy
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = gy
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aO))) = 52
e7:
	pj = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.StepsLeft = b - 1
	Fn21927(m, l0, pj, l2)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	gz = gx - 1
	if gz != 0 {
		dg = dg + 16
		gx = gz
		goto e5
	}
	goto e1
e6:
	m.StepsLeft = b - 1
	pg = Fn21529(m, f, 52, l2, df, 0)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto e7
e2:
	gB = 46129776
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn22073(m, bC, f, gE)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	u = l2
	goto e
eZ:
	m.StepsLeft = b - 1
	pH = Fn21529(m, f, 72, gF, l2, 0)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	u = l2
	goto e
eY:
	m.StepsLeft = b - 1
	pO = Fn21529(m, f, 72, gH, l2, 0)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	u = l2
	goto e
eW:
	pS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	pT = *(*int32)(unsafe.Add(a, uint32(gJ)+28))
	m.StepsLeft = b - 1
	gK = Fn21984(m, pS, pT, 1)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)+108))
	pV = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if !(pV <= dk) {
		*(*int32)(unsafe.Add(a, uint32(f)+108)) = dk + 1
		pY = *(*int32)(unsafe.Add(a, uint32(f)+104))
		aR = pY + dk*20
		gL = 0
		*(*int32)(unsafe.Add(a, uint32(aR)+16)) = gL
		*(*int32)(unsafe.Add(a, uint32(aR)+12)) = gL
		*(*int32)(unsafe.Add(a, uint32(aR)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gK
		*(*int32)(unsafe.Add(a, uint32(aR))) = 72
		u = l2
		goto e
	}
	m.StepsLeft = b - 1
	pW = Fn21529(m, f, 72, gK, l2, 0)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	u = l2
	goto e
eX:
	gM = 0
	m.StepsLeft = b - 1
	p0 = Fn21529(m, f, 76, gM, l2, gM)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	u = l2
	goto e
eQ:
	p4 = *(*int32)(unsafe.Add(a, uint32(gO<<2)+uint32(_consts[43])))
	gP = p4
	goto eR
eS:
	gQ = 0
	m.StepsLeft = b - 1
	p6 = Fn21529(m, f, 118, gQ, l2, gQ)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	dm = p6
	goto eT
eU:
	qc = *(*int32)(unsafe.Add(a, uint32(f)+108))
	gS = qc - 1
	goto eV
eG:
	m.StepsLeft = b - 1
	Fn22104(m, l0, e, l)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	goto eH
eI:
	dn = r
	bG = 0
	bH = n + 8
	bI = r
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 31 < uint32(bG) {
		an = bI
		goto ah
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = 14132
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 14133
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = l0
	qf = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+164)) = uint16(qf)
	if gT != 0 {
		goto e9
	}
fa:
	an = int32(int64(int32(1)<<(uint(bG)%32)) | int64(bI))
ah:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	gU = 0
	if base.B2i32(qj&32 == gU)|dn == gU {
		goto fb
	}
	aS = dn
fc:
	gV = bG + 1
	if q != gV {
		dn = aS
		bG = gV
		bH = bH + 16
		bI = an
		goto e8
	}
	if n == 0 {
		goto fd
	}
	if an != 0 {
		goto by
	}
	h3 = aS
	goto G
e9:
	m.StepsLeft = b - 1
	qg = Fn21515(m, d+144, gT)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(d)+164)))
	if qi == 0 {
		an = bI
		goto ah
	}
	goto fa
fb:
	qk = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.StepsLeft = b - 1
	ql = Fn21550(m, l0, qk)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	aS = ql
	goto fc
fd:
	gX = aS
	gY = an
	goto eJ
m:
	m.StepsLeft = b - 1
	qv = Fn22099(m, l0, e)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	p = qv
	goto d
bT:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	if uint32(qx) <= uint32(g2) {
		g5 = g1
		g6 = g2
		goto bV
	}
	goto bU
bW:
	g9 = g6
	goto bX
bY:
	if ha != 139 {
		do = 1
		goto b0
	}
	qz = *(*int32)(unsafe.Add(a, uint32(J)+20))
	hb = qz
	goto bZ
b1:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = do
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = g7
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8497678, d - -64)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(J)+28))
	hc = qD
	goto b2
bO:
	ap = dq + 46
	hg = ao
	hh = ao
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(ap-36))))
	bJ = -1
	bK = 5
	bL = 1
	qW = int32(*(*uint16)(unsafe.Add(a, uint32(ap-24))))
	qX = int32(*(*uint16)(unsafe.Add(a, uint32(ap-12))))
	qY = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	dr = int32(uint32(qV^bJ)>>(uint(bK)%32))&bL + hg + int32(uint32(qW^bJ)>>(uint(bK)%32))&bL + int32(uint32(qX^bJ)>>(uint(bK)%32))&bL + int32(uint32(qY^bJ)>>(uint(bK)%32))&bL
	ds = hh + 4
	if z&32764 != ds {
		ap = ap + 48
		hg = dr
		hh = ds
		goto fe
	}
	if z&3 == 0 {
		bM = dr
		goto L
	}
	hi = dr
	hj = ds
	goto bP
bR:
	hp = base.I32_extend16_s(bM)
	goto bS
J:
	rm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	m.StepsLeft = b - 1
	rn = Fn21795(m, c, 20, rm, 0, l2)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	rq = rp & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(rq)
	rr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	Fn21927(m, l0, rr, l2)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ru = rt&65407 | rb&128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ru)
	rv = *(*int32)(unsafe.Add(a, uint32(c)+108))
	rw = *(*int32)(unsafe.Add(a, uint32(c)))
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(rw)+83)))
	if rx != 0 {
		goto ff
	}
	ry = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hr = ry + rn*20
fg:
	*(*int32)(unsafe.Add(a, uint32(hr)+8)) = rv
	g = l2
	goto b
bN:
	rd = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	re = int32(*(*int16)(unsafe.Add(a, uint32(e)+34)))
	g = rd + re
	goto b
ff:
	hr = 46129776
	goto fg
bD:
	hs = 0
	m.StepsLeft = b - 1
	w = Fn21947(m, bO, dx, hs, hs)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+83)))
	if rB != 0 {
		goto fh
	}
	ht = d + 84
	rD = m.G0
	O = rD - 32
	m.G0 = O
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if dy == 176 {
		goto fi
	}
	hu = dy
fj:
	hv = hu & 255
	if hv != 177 {
		goto fk
	}
	hw = w
fl:
	rG = *(*int32)(unsafe.Add(a, uint32(hw)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(rG)))
	if bP != 1 {
		goto fm
	}
fn:
	m.StepsLeft = b - 1
	rH = Fn22100(m, l0, w, ht)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	bS = rH
w:
	m.G0 = O + 32
	if w == 0 {
		goto x
	}
	E = w
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if dD&532480 != 0 {
		goto fp
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	dE = r0
fq:
	if dE == 176 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bS
	r1 = 176
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(r1)
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dD & -8193
x:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = au
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = hG
	*(*int64)(unsafe.Add(a, uint32(d)+184)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+176)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = hG
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = w
	r2 = 54
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(r2)
	dF = w
	hH = d + 144
	goto bE
fh:
	if w == 0 {
		g = l2
		goto b
	}
	m.StepsLeft = b - 1
	Fn21358(m, bO, w)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	g = l2
	goto b
fm:
	*(*int32)(unsafe.Add(a, uint32(ht))) = 0
	if dy == 139 {
		goto fr
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hx + bP
	dz = hx + 1
	if bP <= 0 {
		bS = dz
		goto w
	}
	hy = bP
	bQ = dz
	dA = 8
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rL = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(rL+dA)))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if rM&128 != 0 {
		goto ft
	}
	hz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU != 0 {
		dB = hz
		goto ai
	}
	dC = hz
	bR = 0
fu:
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+83)))
	if rW == 0 {
		goto fv
	}
fw:
	if bR == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn21358(m, dC, bR)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
aj:
	hB = 1
	hC = hy - hB
	if hC != 0 {
		hy = hC
		bQ = bQ + hB
		dA = dA + 16
		goto fs
	}
	bS = dz
	goto w
fi:
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	hu = rE
	goto fj
fk:
	if hv != 139 {
		goto fn
	}
	rF = *(*int32)(unsafe.Add(a, uint32(w)+20))
	hw = rF
	goto fl
fr:
	m.StepsLeft = b - 1
	rJ = Fn22099(m, l0, w)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	bS = rJ
	goto w
ai:
	hA = 0
	m.StepsLeft = b - 1
	rU = Fn21947(m, dB, aU, hA, hA)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	dC = dB
	bR = rU
	goto fu
ft:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 14132
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 14133
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l0
	rN = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+24)) = uint16(rN)
	if aU == 0 {
		goto fx
	}
	m.StepsLeft = b - 1
	rO = Fn21515(m, O+4, aU)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(O)+24)))
	if rQ == 0 {
		rR = *(*int32)(unsafe.Add(a, uint32(l0)))
		dB = rR
		goto ai
	}
fx:
	m.StepsLeft = b - 1
	rS = Fn22103(m, l0, aU, bQ)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto aj
fv:
	m.StepsLeft = b - 1
	Fn21927(m, l0, bR, bQ)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	goto fw
fp:
	if dD&524288 != 0 {
		goto fy
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if hD != 114 {
		dE = hD
		goto fq
	}
	hE = E + 12
fz:
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	if hF != 0 {
		E = hF
		goto fo
	}
	goto x
fy:
	rZ = *(*int32)(unsafe.Add(a, uint32(E)+20))
	hE = rZ + 8
	goto fz
bF:
	bT = dv + 24
	hJ = hH
	hK = 0
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bT-16)))
	if dx == 0 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = hL
	dG = hJ
fC:
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hN = hM - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = hN
	m.StepsLeft = b - 1
	Fn22009(m, l0, dG, hN, 16)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.StepsLeft = b - 1
	Fn21927(m, l0, r4, l2)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if r6 <= dH {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dH + 1
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bU = r9 + dH*20
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = hP
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = hP
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = bN
	*(*int64)(unsafe.Add(a, uint32(bU))) = 9
fE:
	hQ = 0
	hR = hQ - hM
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sa = *(*int32)(unsafe.Add(a, uint32(bV)+64))
	sb = *(*int32)(unsafe.Add(a, uint32(bV)+68))
	if sa+sb < hQ {
		goto fF
	}
	sd = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	se = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(sd+hR<<2))) = se
fG:
	hS = hK + 2
	if hS < hI {
		bT = bT + 32
		hJ = dG
		hK = hS
		goto fA
	}
	goto bG
fB:
	dG = hL
	goto fC
fD:
	hO = 0
	m.StepsLeft = b - 1
	r7 = Fn21529(m, c, 9, hO, bN, hO)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	goto fE
fF:
	m.StepsLeft = b - 1
	Fn22073(m, bV, c, hR)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	goto fG
bH:
	sf = *(*int32)(unsafe.Add(a, uint32(dv+8+hI<<4)))
	m.StepsLeft = b - 1
	Fn21927(m, l0, sf, l2)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn21358(m, bO, dF)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	goto bK
bL:
	hU = 46129776
	goto bM
bz:
	hW = 0
	m.StepsLeft = b - 1
	Fn21414(m, l0, 8610224, hW)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	p = hW
	goto d
bA:
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if hY != 0 {
		goto fH
	}
	dI = l0
fI:
	su = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+27)))
	sv = su | 2
	*(*uint16)(unsafe.Add(a, uint32(dI)+27)) = uint16(sv)
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	hZ = sw
	goto bB
fH:
	dI = hY
	goto fI
bC:
	m.StepsLeft = b - 1
	sx = Fn21794(m, c, 71, 0, 4)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	g = l2
	goto b
bw:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if h4 != 0 {
		h6 = h4 - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(h6)
		sI = *(*int32)(unsafe.Add(a, uint32(l0+h6&255<<2)+132))
		bW = sI
		goto l
	}
	sH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h5 = sH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h5
	bW = h5
	goto l
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h7 - q
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h8 + q
	bW = h8
	goto l
a7:
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if sM&1 == 0 {
		goto a9
	}
	ig = 24
	goto ba
bb:
	Q = l
	goto g
bc:
	Q = l
	goto g
bd:
	Q = l
	goto g
be:
	Q = l
	goto g
bg:
	Q = l
	goto g
bh:
	Q = l
	goto g
bi:
	m.StepsLeft = b - 1
	sV = Fn23713(m, ik)
	a = m.M
	b = m.StepsLeft
	bY = sV&1073741823 + 41
	goto bj
bk:
	m.StepsLeft = b - 1
	sW = Fn21377(m, W, iv)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	t = sW
	goto bl
bm:
	Q = l
	goto g
bn:
	base.MemoryFill(m, t, int32(0), bY)
	goto bo
bp:
	m.StepsLeft = b - 1
	s0 = Fn23713(m, dR)
	a = m.M
	b = m.StepsLeft
	dS = s0&1073741823 + 1
	goto bq
br:
	base.MemoryCopy(m, il, dR, dS)
	goto bs
bt:
	dU = 0
	if dL != 0 {
		goto fJ
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	im = s5
fK:
	m.StepsLeft = b - 1
	s6 = Fn21925(m, c, 86, dU, dU, dU, im, -2)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	in = s8
	goto bu
fJ:
	im = dL
	goto fK
bv:
	if dV == 0 {
		j = l2
		goto c
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dW) {
		j = l2
		goto c
	}
	tb = dW + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(tb)
	*(*int32)(unsafe.Add(a, uint32(l0+dW<<2)+132)) = dV
	j = l2
	goto c
aY:
	ip = 0
	m.StepsLeft = b - 1
	te = Fn21529(m, c, 76, ip, l2, ip)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	j = l2
	goto c
}
func Fn22646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, gv, c, gw, gx, gy, gz, cy, D, gA, gB, by, gC, d, a1, gD int32
	var au, gE, bz, gF, gG, gH, a2, gI, a3, gJ, gK, gL, gM, cz, gN, gO int32
	var gP, gQ, gR, gS, gT, bA, S, gU, gV, gW, gX, gY, gZ, g0, j, a4 int32
	var g1, g2, g3, g4, g5, cA, cB, cC, g6, g7, cD, g8, x, cE, av, g9 int32
	var a5, cF, cG, cH, cI, cJ, cK, aw, ha, ah, cL, cM, cN, bB, hb, cO int32
	var hc, hd, ax, ay, I, cP, cQ, az, he, hf, hg, hh, hi, ai, hj, aj int32
	var cR, cS, cT, cU, bC, hk, hl, hm, hn, ho, aA, hp, hq, hr, cV, cW int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, T, hB, hC, hD, hE, hF, hG int32
	var hH, k, a6, hI, hJ, hK, U, hL, hM, hN, hO, hP, hQ, hR, hS, cX int32
	var cY, hT, hU, r, hV, cZ, a7, c0, hW, hX, bD, bE, hY, c1, bF, c2 int32
	var a8, a9, hZ, c3, h0, h1, c4, bG, c5, bH, c6, bI, h2, h3, h4, h5 int32
	var h6, h7, l, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int32
	var im, in, io, ip, iq, ir, n, ba, is, it, iu, g, bJ, iv, bK, iw int32
	var ix, iy, bL, c7, iz, ak, aB, c8, c9, iA, da, iB, iC, iD, iE, db int32
	var iF, iG, C, iH, dc, iI, dd, iJ, i, iK, iL, de, V, iM, iN, df int32
	var iO, iP, dg, iQ, dh, iR, iS, iT, iU, iV, di, iW, dj, iX, iY, iZ int32
	var i0, i1, bM, i2, i3, i4, s, i5, i6, i7, i8, i9, ja, jb, bb, jc int32
	var dk, jd, je, dl, jf, jg, dm, jh, ji, jj, jk, jl, jm, dn, jn, jo int32
	var jp, jq, do, jr, dp, js, dq, jt, ju, jv, jw, J, jx, jy, jz, dr int32
	var jA, jB, jC, jD, jE, jF, ds, jG, dt, jH, du, jI, dv, jJ, dw, jK int32
	var jL, jM, jN, bN, dx, dy, dz, jO, jP, dA, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, dB, j4, j5, j6, j7, j8, j9, ka int32
	var dC, dD, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, dE, dF int32
	var kn, dG, ko, kp, kq, dH, dI, kr, dJ, ks, kt, ku, dK, kv, kw, kx int32
	var dL, dM, ky, kz, kA, kB, kC, kD, kE, kF, dN, kG, kH, kI, kJ, kK int32
	var kL, kM, kN, kO, bO, kP, kQ, kR, kS, kT, kU, kV, kW, dO, kX, kY int32
	var kZ, k0, k1, k2, k3, aC, k4, e, dP, k5, aD, k6, k7, k8, dQ, bP int32
	var k9, la, lb, lc, bc, ld, le, lf, lg, dR, lh, li, lj, lk, ll, lm int32
	var ln, lo, W, lp, lq, lr, ls, lt, lu, lv, bQ, lw, lx, ly, lz, dS int32
	var aE, lA, bd, dT, dU, dV, dW, dX, dY, aF, lB, al, dZ, d0, d1, bR int32
	var lC, d2, lD, lE, aG, aH, K, d3, d4, aI, lF, lG, lH, lI, lJ, am int32
	var lK, an, d5, d6, d7, d8, bS, lL, lM, lN, lO, lP, aJ, lQ, lR, lS int32
	var d9, ea, lT, lU, lV, lW, lX, lY, lZ, l4, l5, X, l6, l7, l8, l9 int32
	var ma, mb, mc, bT, md, me, ao, mf, mg, mh, mi, mj, mk, ml, mm, eb int32
	var ec, mn, mo, ed, t, mp, ee, be, ef, mq, mr, bU, bV, ms, eg, bW int32
	var eh, bf, bg, mt, ei, mu, mv, ej, bX, ek, bY, el, bZ, mw, mx, my int32
	var mz, mA, mB, b0, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int32
	var mO, mP, mQ, b1, mR, mS, b2, mT, b3, mU, mV, mW, b4, em, mX, G int32
	var E, u, mY, mZ, m0, en, m1, m2, bh, m3, m4, eo, b5, ep, m5, m6 int32
	var m7, eq, m8, m9, F, na, er, nb, b6, nc, nd, ne, nf, ng, nh, A int32
	var aK, es, ni, et, nj, nk, nl, nm, nn, no, np, nq, nr, ns, eu, nt int32
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, v, nH, nI int32
	var nJ, nK, nL, nM, bi, nN, nO, nP, nQ, nR, ev, nS, nT, nU, nV, nW int32
	var ew, nX, nY, nZ, n0, ex, n1, n2, n3, n4, L, n5, n6, n7, ey, n8 int32
	var n9, oa, ob, ez, oc, od, oe, of, og, oh, eA, oi, oj, ok, ol, om int32
	var on, eB, eC, oo, eD, op, oq, or, eE, eF, os, eG, ot, ou, ov, ow int32
	var ox, bj, oy, oz, oA, oB, eH, bk, oC, oD, oE, oF, eI, oG, oH, eJ int32
	var oI, oJ, oK, bl, oL, oM, oN, eK, eL, oO, oP, oQ, oR, oS, oT, oU int32
	var oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, b7, o6, o7, o8, o9 int32
	var pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var N, pq, b8, eM, pr, ps, pt, b9, eN, pu, o, q, f, pv, pw, px int32
	var py, pz, aL, pA, bm, eO, eP, eQ, eR, eS, eT, aM, pB, ap, eU, eV int32
	var eW, ca, pC, eX, pD, pE, aN, aO, O, eY, eZ, aP, pF, pG, pH, pI int32
	var pJ, aq, pK, ar, e0, e1, e2, e3, cb, pL, pM, pN, pO, pP, pQ, pR int32
	var pS, pT, e4, e5, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, e6 int32
	var cc, p5, cd, as, p6, e7, e8, p7, p8, e9, p9, qa, qb, qc, aQ, qd int32
	var qe, qf, qg, qh, fa, qi, qj, qk, ql, fb, qm, qn, qo, qp, ce, bn int32
	var qq, qr, fc, qs, fd, qt, qu, qv, qw, qx, qy, qz, qA, qB, bo, cf int32
	var y, aR, H, aS, aT, qC, w, fe, qD, qE, qF, ff, qG, qH, qI, cg int32
	var qJ, qK, qL, qM, qN, qO, qP, qQ, fg, ch, qR, fh, bp, qS, fi, ci int32
	var fj, fk, qT, fl, fm, fn, fo, qU, fp, qV, qW, qX, fq, qY, qZ, q0 int32
	var q1, q2, q3, q4, q5, q6, fr, q7, fs, q8, q9, bq, cj, ra, rb, aU int32
	var rc, rd, ft, re, rf, rg, rh, ri, rj, rk, rl, fu, aV, rm, rn, fv int32
	var ro, rp, rq, ck, br, rr, B, fw, rs, rt, ru, rv, fx, fy, rw, rx int32
	var ry, rz, rA, rB, rC, rD, rE, rF, fz, fA, rG, fB, rH, rI, rJ, rK int32
	var aW, rL, rM, rN, rO, rP, aX, rQ, fC, rR, rS, fD, rT, rU, rV, rW int32
	var rX, rY, rZ, r0, fE, r1, r2, fF, r3, r4, r5, r6, r7, r8, r9, sa int32
	var sb, sc, sd, bs, cl, at, se, p, sf, cm, sg, sh, si, fG, sj, fH int32
	var sk, sl, sm, sn, so, sp, sq, sr, fI, ss, st, su, sv, sw, sx, sy int32
	var sz, fJ, sA, sB, sC, sD, fK, sE, sF, fL, sG, P, sH, sI, sJ, sK int32
	var sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, fM int32
	var s0, s1, s2, s3, s4, s5, fN, fO, s6, fP, s7, s8, s9, fQ, fR, ta int32
	var fS, tb, tc, td, te, tf, tg, th, fT, ti, tj, tk, tl, fU, bt, tm int32
	var tn, to, tp, fV, tq, tr, fW, ts, tt, tu, bu, tv, tw, tx, ty, tz int32
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, cn, tN, tO int32
	var tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, fX int32
	var fY, t4, t5, t6, t7, t8, t9, fZ, f0, ua, ub, uc, ud, ue, uf, ug int32
	var uh, f1, ui, uj, uk, ul, um, f2, f3, un, uo, co, up, uq, ur, us int32
	var bv, f4, ut, uu, f5, f6, uv, f7, f8, cp, aY, aZ, cq, a0, cr, uw int32
	var ux, uy, f9, uz, uA, uB, h, cs, uC, uD, uE, uF, uG, uH, uI, uJ int32
	var uK, ga, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, gb, gc, gd int32
	var ge, Y, uW, uX, uY, uZ, u0, u1, u2, u3, gf, gg, u4, u5, ct, u6 int32
	var u7, u8, u9, va, vb, bw, vc, vd, ve, gh, vf, vg, vh, gi, vi, vj int32
	var vk, vl, vm, vn, vo, gj, gk, vp, vq, vr, vs, vt, vu, vv, vw, vx int32
	var vy, vz, vA, vB, gl, vC, vD, vE, Z, aa, ab, ac, ad, gm, cu, vF int32
	var vG, vH, vI, gn, vJ, vK, cv, vL, vM, vN, vO, bx, cw, vP, cx, vQ int32
	var gp, gq, z int32
	var Q, gr, vR, vS, vT, vU, ae, vV, vW, af, vX, vY, vZ, v0, v1, v2 int64
	var v3, v4, v5, ag, gs, v6, v7, gt, v8, v9, wa, wb, wc, wd, we, wf int64
	var wg, wh, wi, wj, gu, wk, wl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gE, gG, gP, gS, g2, g4, hl, hx, hz, hJ, hQ, hT, hW, id, ii
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ik, it, iw, iD, iO, iR, iU, iX, i0, i3, i8, jh, jt, jv, jA, jC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jK, jQ, jY, j1, j9, kf, kl, kp, kt, kz, kD, kG, kK, kN, kP, kS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kV, kX, kZ, k2, k6, la, lk, lm, lw, ly, lM, lY, l4, md, mk, mn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mq, mD, mH, mJ, mR, mU, m1, m8, nl, np, nr, nv, nx, nB, nD, nJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n3, n8, oe, og, oj, om, oq, ou, oy, oE, oO, oQ, oT, oX, oZ, o3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pa, pc, pg, pi, pk, pm, po, pr, py, pL, pN, pQ, pY, p0, p3, p9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qd, qf, qi, qk, qq, qD, q0, q2, q5, rf, rh, rk, rB, rD, rI, rL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rV, rX, r1, r5, r7, sh, sm, so, ss, su, sw, sA, sC, sE, sJ, sN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sP, sS, sW, s2, s4, s8, tc, te, ti, to, tz, tE, tG, tK, tR, tT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tX, tZ, t1, t8, uc, ue, ui, ur, ut, uF, uH, uL, uO, uX, uZ, u4
	_, _, _, _, _, _, _, _, _ = va, vd, vp, vr, vu, vy, vF, vJ, vL
	R = 0
	gv = m.G0
	c = gv - 432
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = 0
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	if gw&1 != 0 {
		goto at
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = cy
	D = -1
	if l1 == cy {
		goto au
	}
av:
	m.StepsLeft = b - 1
	Fn4617(m, l0+80)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if by&32 != 0 {
		goto aw
	}
	if by&64 != 0 {
		goto ax
	}
	pq = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if pq != 0 {
		z = D
		goto c
	}
	if by&8 != 0 {
		goto y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if b8 == 0 {
		goto y
	}
	eM = 0
	m.StepsLeft = b - 1
	pr = Fn3190(m, b8, eM, eM)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	o = b8
	q = R
ay:
	m.StepsLeft = b - 1
	f = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	if f == 0 {
		goto az
	}
	if l1 != 0 {
		goto aA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cc = 0
	if base.B2i32(e6 == cc)|base.B2i32(o == cc) == cc {
		goto aB
	}
aC:
	cd = 0
	m.StepsLeft = b - 1
	as = Fn22665(m, cd, cd, cd)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e7
	m.StepsLeft = b - 1
	e8 = Fn3181(m, f, as+16, e7)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e8
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e8 != p8 {
		aQ = as
		goto z
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if e9&64 != 0 {
		goto i
	}
	if e9&128 == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn23726(m, as)
	a = m.M
	b = m.StepsLeft
i:
	qo = *(*int32)(unsafe.Add(a, uint32(f)+104))
	m.StepsLeft = b - 1
	Fn4619(m, l0+36, 14642)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if ce != 0 {
		goto aE
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	if qu == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	qv = Fn1938(m)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = qv
	m.StepsLeft = b - 1
	Fn1930(m, c+344, l0+208, c+356)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn1939(m, qy)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
A:
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bo = qB
	cf = qA * 24
	y = R
	aR = R
	H = R
	aS = R
	aT = R
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf != 0 {
		goto aG
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if qS&1 != 0 {
		goto aH
	}
	ci = bp
aI:
	fj = 0
	fk = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fk != 0 {
		goto aJ
	}
	fl = fj
aK:
	fm = ci + aS + fl
	fn = fm + 18
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = fn
	switch fn&255 - 10 {
	case 0, 3:
		goto aL
	default:
		fo = fj
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+414)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+410)) = H | 65536
	qU = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(qU)
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = aR
	if aT&1 != 0 {
		goto aN
	}
	fp = 0
aO:
	*(*uint8)(unsafe.Add(a, uint32(c)+409)) = uint8(fp)
	m.StepsLeft = b - 1
	qV = Fn3181(m, f, c+400, 18)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	if qV == 18 {
		goto aP
	}
aQ:
	if q != 0 {
		goto aR
	}
aS:
	m.StepsLeft = b - 1
	q2 = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = q4 + 16
	m.StepsLeft = b - 1
	q5 = Fn4496(m, l3, 0, 8999876, c+192)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
e:
	if y == 0 {
		goto aT
	}
	cv = y
B:
	m.StepsLeft = b - 1
	vL = Fn3171(m, cv, 3)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
aT:
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	vO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bx = vO
	cw = vN * 24
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cw == 0 {
		goto f
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(bx+8))))
	if vP == 0 {
		goto C
	}
	cx = *(*int32)(unsafe.Add(a, uint32(bx)))
	vQ = *(*int32)(unsafe.Add(a, uint32(cx)+68))
	if vQ == 0 {
		goto C
	}
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(cx)+60)) = gp
	*(*int32)(unsafe.Add(a, uint32(cx)+68)) = gp
C:
	gq = 24
	bx = bx + gq
	cw = cw - gq
	goto aU
c:
	m.G0 = c + 432
	m.StepsLeft = b
	return z
f:
	z = -1
	goto c
at:
	gx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = gx + 16
	m.StepsLeft = b - 1
	gy = Fn4496(m, l3, 0, 9002972, c+304)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz == 0 {
		goto f
	}
a:
	m.StepsLeft = b
	return 0
au:
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if gA == 0 {
		z = D
		goto c
	}
	goto av
aw:
	gC = m.G0
	d = gC - 336
	m.G0 = d
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = Q
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+288)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+272)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+262)) = Q
	gD = m.G0
	au = gD - 16
	m.G0 = au
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = Q
	gr = 1000000000
	m.StepsLeft = b - 1
	gE = Fn23525(m, a1, gr, au+8)
	a = m.M
	b = m.StepsLeft
	vR = *(*int64)(unsafe.Add(a, uint32(au)+8))
	vS = base.I64_div_u_s(vR, gr)
	m.G0 = au + 16
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if bz&256 != 0 {
		goto aV
	}
	if bz&128 != 0 {
		goto aW
	}
	a2 = base.I32_wrap_i64(vS)
	if bz&1 != 0 {
		goto D
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gI == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	a3 = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if a3 == 0 {
		goto aX
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	gN = Fn3181(m, a3, gM, cz)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	if gN != cz {
		goto aY
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	S = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(S))) = 94489280513
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+31)) = uint8(gV)
	vT = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = vT
	vU = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(S)+23)) = vU
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if gW&128 != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	gZ = Fn5013(m)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	j = gZ
a0:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 1881195675648
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = ae
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = a4
	*(*int64)(unsafe.Add(a, uint32(j)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = a4
	*(*int64)(unsafe.Add(a, uint32(j)+76)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = a4
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(j)+98)) = ae
	*(*int64)(unsafe.Add(a, uint32(j)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = a4
	g1 = 130
	*(*uint16)(unsafe.Add(a, uint32(j)+106)) = uint16(g1)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = j
	m.StepsLeft = b - 1
	g2 = Fn4588(m, l0+36, S, d+232)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	cA = bA
a1:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cB != 0 {
		goto a2
	}
	x = l0
a3:
	cE = 0
	if base.B2i32(l1 == cE)|l2 == cE {
		goto a4
	}
	m.StepsLeft = b - 1
	U = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if U == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	hO = Fn3181(m, U, 44665872, 60)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO != 60 {
		goto a6
	}
	m.StepsLeft = b - 1
	r = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+30)) = uint8(cZ)
	vX = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = vX
	vY = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(r)+22)) = vY
	a7 = x + 36
	if l2 == cZ {
		goto a7
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if in&128 != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	iq = Fn5013(m)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	n = iq
a9:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 60
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(n))) = 60
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = ag
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = ag
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = ba
	*(*int64)(unsafe.Add(a, uint32(n)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = ba
	*(*int64)(unsafe.Add(a, uint32(n)+76)) = ag
	*(*int64)(unsafe.Add(a, uint32(n)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(n)+98)) = ag
	*(*int64)(unsafe.Add(a, uint32(n)+92)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+108)) = ba
	is = 130
	*(*uint16)(unsafe.Add(a, uint32(n)+106)) = uint16(is)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = n
	m.StepsLeft = b - 1
	it = Fn4588(m, a7, r, d+232)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	g = x
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if bJ == 0 {
		goto E
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+236)))
	if iv&8 != 0 {
		goto E
	}
	bK = 0
	m.StepsLeft = b - 1
	iw = Fn3190(m, bJ, bK, bK)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	ak = bJ
	aB = bK
ba:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = c8
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = d + 220
	m.StepsLeft = b - 1
	c9 = Fn3073(m, c8)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = c9
	if c9 == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	da = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = da
	if da == 0 {
		goto bb
	}
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(d)+236)) = gs
	db = 0
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = db
	*(*int64)(unsafe.Add(a, uint32(d)+244)) = gs
	*(*uint16)(unsafe.Add(a, uint32(d)+252)) = uint16(db)
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 101010256
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+236)))
	if iF&128 != 0 {
		goto G
	}
	iG = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if iG != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 3
G:
	C = d + 200
	m.StepsLeft = b - 1
	Fn4620(m, g+36, 14517, C)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	dc = g + 208
	m.StepsLeft = b - 1
	Fn22647(m, dc)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if dd == 0 {
		goto bc
	}
	dv = dd
bd:
	jJ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dv
	dw = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jJ + dw
	m.StepsLeft = b - 1
	jK = Fn4496(m, l3, 4096, 8521694, d+dw)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(d)+220))
	m.StepsLeft = b - 1
	Fn4982(m, jM)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
be:
	kR = *(*int32)(unsafe.Add(a, uint32(d)+204))
	m.StepsLeft = b - 1
	kS = Fn3171(m, kR, 3)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
p:
	kU = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	kV = Fn3171(m, kU, 3)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dO = -1
	if aB == 0 {
		aC = dO
		goto k
	}
	m.StepsLeft = b - 1
	kX = Fn3171(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	aC = dO
k:
	m.G0 = d + 336
	z = aC
	goto c
d:
	aC = -1
	goto k
aV:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = gF + 16
	m.StepsLeft = b - 1
	gG = Fn4496(m, l3, 0, 9002972, d+192)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto d
aW:
	g = l0
	goto j
D:
	m.StepsLeft = b - 1
	g4 = Fn4612(m, l0+36, 8419460, 15)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	cA = R
	goto a1
aX:
	m.StepsLeft = b - 1
	gK = Fn5039(m, 8699681)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gK
	goto d
aY:
	m.StepsLeft = b - 1
	gP = Fn3171(m, a3, 3)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = gR + 16
	m.StepsLeft = b - 1
	gS = Fn4496(m, l3, 0, 9001420, d+176)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto d
aZ:
	m.StepsLeft = b - 1
	gX = Fn4980(m, 112)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	j = gX
	goto a0
a2:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)))
	g6 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	cD = Fn22473(m, cC+16, g6, g7, cB, l3)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if cD == 0 {
		goto d
	}
	x = cD
	goto a3
a4:
	av = l1 + 16
	g9 = 44665936
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cF = 18
	if uint32(a5) < uint32(cF) {
		goto bf
	}
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[50]))))
	cI = base.I32_extend8_s(cH)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[7]))))
	cK = base.I32_extend8_s(cJ)
	m.StepsLeft = b - 1
	aw = Fn23699(m, av, cK, a5)
	a = m.M
	b = m.StepsLeft
	if cH != cJ {
		goto bg
	}
	ah = 0
bh:
	if uint32(aw) < uint32(ah) {
		goto bi
	}
	cL = ah
bj:
	if aw != 0 {
		goto bk
	}
	cM = ah
bl:
	if ah != 0 {
		goto bm
	}
	cN = aw
bn:
	bB = av + a5 - cF
	hb = 44665953
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[7]))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[50]))))
	ax = aw
	ay = ah
	I = cN
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = 0
	if base.B2i32(I == cP)|base.B2i32(uint32(bB) < uint32(I)) != 0 {
		cU = cP
		goto H
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(I+17))))
	if base.B2i32(cQ != hc)&base.B2i32(cQ != hd) == 0 {
		goto bp
	}
bq:
	if ax == I {
		goto br
	}
	ai = ax
bs:
	if ay == I {
		goto bt
	}
	aj = ay
bu:
	if uint32(ai) < uint32(aj) {
		goto bv
	}
	cR = aj
bw:
	if ai != 0 {
		goto bx
	}
	cS = aj
by:
	if aj != 0 {
		goto bz
	}
	cT = ai
bA:
	ax = ai
	ay = aj
	I = cT
	goto bo
I:
	if bC == 0 {
		goto bB
	}
	hn = int32(*(*uint16)(unsafe.Add(a, _consts[52])))
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(hn)
	ho = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = ho
	m.StepsLeft = b - 1
	aA = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if aA == 0 {
		goto bC
	}
	cV = bC - av
	cW = cV + 18
	m.StepsLeft = b - 1
	hs = Fn3181(m, aA, av, cW)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == cW {
		goto bD
	}
bE:
	hw = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = hw + 16
	m.StepsLeft = b - 1
	hx = Fn4496(m, l3, 0, 9000781, d+160)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hz = Fn3171(m, aA, 3)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	goto d
H:
	bC = cU
	goto I
bf:
	cU = 0
	goto H
bg:
	m.StepsLeft = b - 1
	ha = Fn23699(m, av, cI, a5)
	a = m.M
	b = m.StepsLeft
	ah = ha
	goto bh
bi:
	cL = aw
	goto bj
bk:
	cM = cL
	goto bl
bm:
	cN = cM
	goto bn
bF:
	bC = I
	goto I
bp:
	az = 1
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(hb) <= uint32(g9+az) {
		goto bF
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[49]))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he)+uint32(_consts[7]))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(az+I))))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[7]))))
	if hf == hh {
		az = az + 1
		goto bG
	}
	goto bq
br:
	m.StepsLeft = b - 1
	hi = Fn23699(m, ax+1, cK, bB-ax)
	a = m.M
	b = m.StepsLeft
	ai = hi
	goto bs
bt:
	m.StepsLeft = b - 1
	hj = Fn23699(m, ay+1, cI, bB-ay)
	a = m.M
	b = m.StepsLeft
	aj = hj
	goto bu
bv:
	cR = ai
	goto bw
bx:
	cS = cR
	goto by
bz:
	cT = cS
	goto bA
bB:
	hk = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = hk + 16
	m.StepsLeft = b - 1
	hl = Fn4496(m, l3, 0, 9000842, d+144)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto d
bC:
	m.StepsLeft = b - 1
	hq = Fn5039(m, 8699681)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hq
	goto d
bH:
	m.StepsLeft = b - 1
	T = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(T))) = 94489280513
	hC = 0
	*(*uint8)(unsafe.Add(a, uint32(T)+30)) = uint8(hC)
	vV = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(T)+22)) = vV
	vW = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = vW
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if hD&128 != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	hG = Fn5013(m)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	k = hG
bJ:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 1881195675648
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cA
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(k))) = cV + 23
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = af
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = a6
	*(*int64)(unsafe.Add(a, uint32(k)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = a6
	*(*int64)(unsafe.Add(a, uint32(k)+76)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = l0
	*(*int64)(unsafe.Add(a, uint32(k)+98)) = af
	*(*int64)(unsafe.Add(a, uint32(k)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = a6
	hI = 130
	*(*uint16)(unsafe.Add(a, uint32(k)+106)) = uint16(hI)
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = k
	m.StepsLeft = b - 1
	hJ = Fn4588(m, x+36, T, d+232)
	a = m.M
	b = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	g = x
	goto j
bD:
	m.StepsLeft = b - 1
	hu = Fn3181(m, aA, d+224, 5)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu == 5 {
		goto bH
	}
	goto bE
bI:
	m.StepsLeft = b - 1
	hE = Fn4980(m, 112)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	k = hE
	goto bJ
a5:
	m.StepsLeft = b - 1
	hM = Fn5039(m, 8699681)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = hM
	goto d
a6:
	m.StepsLeft = b - 1
	hQ = Fn3171(m, U, 3)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(x)))
	if l1 != 0 {
		goto bK
	}
	cX = 9011551
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = cX
	if l1 != 0 {
		goto bM
	}
	cY = 8669477
bN:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = cY
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = hS + 16
	m.StepsLeft = b - 1
	hT = Fn4496(m, l3, 0, 8771204, d+128)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto d
bK:
	cX = 9018264
	goto bL
bM:
	cY = 8666731
	goto bN
a7:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if c0 == 0 {
		goto bO
	}
	bD = c0
bP:
	bE = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	hY = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bE+(hY|bD)<<2)))
	if c1 == -1 {
		goto J
	}
	bF = c1 + bE
	c2 = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if c2 == r {
		bH = bF
		goto K
	}
	a8 = bF
	a9 = c2
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if base.B2i32(a9 == 0)|base.B2i32(hZ != bD) != 0 {
		goto L
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if c3 != h0 {
		goto L
	}
	m.StepsLeft = b - 1
	h1 = Fn23700(m, a9+16, r+16, c3)
	a = m.M
	b = m.StepsLeft
	if h1 == 0 {
		bH = a8
		goto K
	}
L:
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if c4 == -1 {
		goto J
	}
	bG = c4 + bE
	c5 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if c5 != r {
		a8 = bG
		a9 = c5
		goto bQ
	}
	bH = bG
K:
	c6 = bH
bR:
	if c6 == 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	ik = Fn3171(m, U, 3)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, r)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	g = x
	goto j
bO:
	m.StepsLeft = b - 1
	hW = Fn4536(m, r)
	a = m.M
	b = m.StepsLeft
	hX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bD = hX
	goto bP
J:
	c6 = 0
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = 0
	m.StepsLeft = b - 1
	bI = Fn4587(m, a7, r, d+232)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if bI != 0 {
		goto bT
	}
bU:
	m.StepsLeft = b - 1
	id = Fn3171(m, U, 3)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, r)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = ih + 16
	m.StepsLeft = b - 1
	ii = Fn4496(m, l3, 0, 9001861, d+112)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto d
bT:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+40)))
	if h3&128 != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	h6 = Fn5013(m)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	l = h6
bW:
	*(*int32)(unsafe.Add(a, uint32(bI))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 438
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 60
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(l))) = 60
	vZ = *(*int64)(unsafe.Add(a, uint32(d)+304))
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(d)+312))
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(d)+320))
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = v1
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = h8
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = r
	v2 = *(*int64)(unsafe.Add(a, uint32(d)+288))
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = v2
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+296))
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = h9
	*(*int64)(unsafe.Add(a, uint32(l)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = 0
	ia = 130
	*(*uint16)(unsafe.Add(a, uint32(l)+106)) = uint16(ia)
	v3 = *(*int64)(unsafe.Add(a, uint32(d)+272))
	*(*int64)(unsafe.Add(a, uint32(l)+76)) = v3
	ib = *(*int32)(unsafe.Add(a, uint32(d)+280))
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = ib
	v4 = *(*int64)(unsafe.Add(a, uint32(d)+256))
	*(*int64)(unsafe.Add(a, uint32(l)+92)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(d)+262))
	*(*int64)(unsafe.Add(a, uint32(l)+98)) = v5
	ic = *(*int32)(unsafe.Add(a, uint32(bI)))
	if ic != 0 {
		g = x
		goto j
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	h4 = Fn4980(m, 112)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	l = h4
	goto bW
a8:
	m.StepsLeft = b - 1
	io = Fn4980(m, 112)
	a = m.M
	b = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	n = io
	goto a9
E:
	iy = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = 0
	m.StepsLeft = b - 1
	c7 = Fn3211(m, iy+16, 8797458, bL, bL, bL)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	ak = c7
	aB = base.B2i32(c7 != 0)
	goto ba
F:
	if aB != 0 {
		goto bX
	}
bY:
	k1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k1 + 16
	m.StepsLeft = b - 1
	k2 = Fn4496(m, l3, 4096, 8699590, d)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto d
bb:
	iC = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	iD = Fn3171(m, iC, 3)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto F
bZ:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*uint8)(unsafe.Add(a, uint32(d)+240)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(bN)
	dx = int32(uint32(bN) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d)+241)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(d)+243)) = uint8(dx)
	dy = *(*int32)(unsafe.Add(a, uint32(d)+204))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+104))
	jO = *(*int32)(unsafe.Add(a, uint32(d)+200))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = jP
	*(*int32)(unsafe.Add(a, uint32(d)+244)) = dz
	dA = 0
	m.StepsLeft = b - 1
	jQ = Fn3190(m, dy, dA, dA)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(d)+204))
	jT = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	jU = Fn3197(m, jS, jT, -1, d+224)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU == 0 {
		goto b0
	}
b1:
	jX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = jX + 16
	m.StepsLeft = b - 1
	jY = Fn4496(m, l3, 4096, 8394184, d+96)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto be
bc:
	iJ = m.G0
	i = iJ - 144
	m.G0 = i
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+236)))
	if iK&128 != 0 {
		goto b2
	}
b3:
	de = 0
	base.MemoryFill(m, i+24, de, int32(112))
	m.StepsLeft = b - 1
	V = Fn3073(m, de)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if V == 0 {
		goto b4
	}
	dg = *(*int32)(unsafe.Add(a, uint32(C)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dg)+104))
	dh = 0
	m.StepsLeft = b - 1
	iR = Fn3190(m, dg, dh, dh)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	iU = Fn3197(m, iT, V, iQ, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(di)+104))
	dj = 0
	m.StepsLeft = b - 1
	iX = Fn3190(m, di, dj, dj)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	i0 = Fn3197(m, iZ, V, iW, 0)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if bM != 0 {
		goto b5
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	m.StepsLeft = b - 1
	s = Fn22491(m, g, V, i+20)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if s == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	bb = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	dk = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+130)) = uint16(dk)
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = dk
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = bb
	if bb == 0 {
		goto b8
	}
	jj = *(*int32)(unsafe.Add(a, uint32(g)+192))
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = jk
	m.StepsLeft = b - 1
	jl = Fn3181(m, bb, i+136, 8)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if jl == 8 {
		goto b9
	}
ca:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if jp&64 != 0 {
		goto M
	}
	jq = *(*int32)(unsafe.Add(a, uint32(s)))
	do = jq - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = do
	if do != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn4982(m, s)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
M:
	dp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dp == 0 {
		goto q
	}
	js = *(*int32)(unsafe.Add(a, uint32(g)))
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = js + dq
	m.StepsLeft = b - 1
	jt = Fn4496(m, dp, 0, 8516195, i+dq)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	jv = Fn3171(m, V, 3)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
N:
	du = -1
cb:
	m.G0 = i + 144
	if du != -1 {
		goto bZ
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+220))
	dv = jI
	goto bd
r:
	du = 0
	goto cb
b2:
	iL = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if iL == 0 {
		goto r
	}
	goto b3
b4:
	iN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	df = 0
	m.StepsLeft = b - 1
	iO = Fn4496(m, iN, df, 8700187, df)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto N
b5:
	i2 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	m.StepsLeft = b - 1
	i3 = Fn3181(m, V, bM+16, i2)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto b6
cc:
	J = i - 48
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 81604378624
	jx = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+35)) = uint8(jx)
	v6 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = v6
	v7 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = v7
	jy = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(J)+31)) = jy
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = J
	jz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = g
	dr = jz + 8
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dr
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dr
	m.StepsLeft = b - 1
	jA = Fn22493(m, i+24, C)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jC = Fn3171(m, V, 3)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if jE&64 != 0 {
		goto O
	}
	jF = *(*int32)(unsafe.Add(a, uint32(s)))
	ds = jF - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn4982(m, s)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
O:
	dt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dt == 0 {
		goto r
	}
	jH = *(*int32)(unsafe.Add(a, uint32(dt)))
	if jH == 0 {
		goto r
	}
	goto N
b7:
	i6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i))) = i7
	m.StepsLeft = b - 1
	i8 = Fn4496(m, i6, 0, 8519841, i)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = b - 1
	Fn4982(m, ja)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto q
b8:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if jd&64 != 0 {
		goto P
	}
	je = *(*int32)(unsafe.Add(a, uint32(s)))
	dl = je - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dl
	if dl != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn4982(m, s)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
P:
	jg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dm = 0
	m.StepsLeft = b - 1
	jh = Fn4496(m, jg, dm, 8677014, dm)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto q
b9:
	dn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.StepsLeft = b - 1
	jn = Fn3181(m, bb, s+16, dn)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if jn == dn {
		goto cc
	}
	goto ca
cd:
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+204))
	m.StepsLeft = b - 1
	j1 = Fn3171(m, j0, 3)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22647(m, dc)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+224))
	if dB != 0 {
		goto ce
	}
	kh = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	ki = Fn3181(m, kh, d+232, 22)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if ki == 22 {
		goto Q
	}
	kk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kk + 16
	m.StepsLeft = b - 1
	kl = Fn4496(m, l3, 4096, 8394112, d+48)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto p
b0:
	jW = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if jW == dz {
		goto cd
	}
	goto b1
Q:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if dE == 0 {
		goto R
	}
	dF = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if dF == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	kn = Fn4626(m, dF, dE)
	a = m.M
	b = m.StepsLeft
	dG = base.B2i32(kn != 0)
cg:
	if dG != 0 {
		goto R
	}
	ko = *(*int32)(unsafe.Add(a, uint32(g)+180))
	m.StepsLeft = b - 1
	kp = Fn3171(m, ko, 3)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
R:
	dH = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if dH != 0 {
		goto ch
	}
ci:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(g)+236)))
	kv = dK & 65527
	*(*uint16)(unsafe.Add(a, uint32(g)+236)) = uint16(kv)
	if dK&16 != 0 {
		goto cj
	}
	kx = *(*int32)(unsafe.Add(a, uint32(g)))
	dL = 0
	m.StepsLeft = b - 1
	dM = Fn3211(m, kx+16, 8799473, 26, dL, dL)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = dM
	if dM == 0 {
		goto ck
	}
	kF = *(*int32)(unsafe.Add(a, uint32(d)+200))
	dN = 0
	m.StepsLeft = b - 1
	kG = Fn3190(m, kF, dN, dN)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(d)+200))
	kJ = *(*int32)(unsafe.Add(a, uint32(g)+180))
	m.StepsLeft = b - 1
	kK = Fn3197(m, kI, kJ, -1, 0)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	kN = Fn3171(m, kM, 3)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
cl:
	bO = 0
	if aB == bO {
		aC = bO
		goto k
	}
	m.StepsLeft = b - 1
	kP = Fn3171(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	aC = bO
	goto k
ce:
	j4 = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	*(*uint16)(unsafe.Add(a, uint32(d)+252)) = uint16(j4)
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	j6 = Fn3181(m, j5, d+232, 22)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 != 22 {
		goto cm
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)+224))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(d)+200))
	m.StepsLeft = b - 1
	kc = Fn3181(m, kb, dC+16, dD)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc == dD {
		goto Q
	}
	ke = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ke + 16
	m.StepsLeft = b - 1
	kf = Fn4496(m, l3, 4096, 8443018, d - -64)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto p
cm:
	j8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = j8 + 16
	m.StepsLeft = b - 1
	j9 = Fn4496(m, l3, 4096, 8394112, d+80)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto p
cf:
	dG = 0
	goto cg
ch:
	dI = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if dI == 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	kr = Fn4626(m, dI, dH)
	a = m.M
	b = m.StepsLeft
	dJ = base.B2i32(kr != 0)
co:
	if dJ == 0 {
		goto cp
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = 0
	goto ci
cn:
	dJ = 0
	goto co
cp:
	ks = *(*int32)(unsafe.Add(a, uint32(g)+184))
	m.StepsLeft = b - 1
	kt = Fn3171(m, ks, 3)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	goto cq
cj:
	kw = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = kw
	goto cl
ck:
	if aB != 0 {
		goto cr
	}
cs:
	kB = *(*int32)(unsafe.Add(a, uint32(d)+200))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = kC + 16
	m.StepsLeft = b - 1
	kD = Fn4496(m, l3, 4096, 8641234, d+32)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto d
cr:
	m.StepsLeft = b - 1
	kz = Fn3171(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto cs
bX:
	m.StepsLeft = b - 1
	kZ = Fn3171(m, ak, 3)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto bY
ax:
	k4 = m.G0
	e = k4 - 320
	m.G0 = e
	dP = 0
	base.MemoryFill(m, e+192, dP, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = 438
	k5 = m.G0
	aD = k5 - 16
	m.G0 = aD
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 0
	gt = 1000000000
	m.StepsLeft = b - 1
	k6 = Fn23525(m, dP, gt, aD+8)
	a = m.M
	b = m.StepsLeft
	v8 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	v9 = base.I64_div_u_s(v8, gt)
	m.G0 = aD + 16
	k7 = 67
	*(*uint16)(unsafe.Add(a, uint32(e)+298)) = uint16(k7)
	*(*uint32)(unsafe.Add(a, uint32(e)+196)) = uint32(v9)
	k8 = 48
	*(*uint8)(unsafe.Add(a, uint32(e)+288)) = uint8(k8)
	*(*int32)(unsafe.Add(a, uint32(e)+280)) = l0
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = 2
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = dQ
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = dQ
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	if bP&256 != 0 {
		goto ct
	}
	if bP&128 != 0 {
		goto l
	}
	if bP&1 != 0 {
		goto S
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if lc == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	bc = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = bc
	if bc == 0 {
		goto cu
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	lh = Fn3181(m, bc, lg, dR)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh != dR {
		goto cv
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = lo
	m.StepsLeft = b - 1
	W = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 64424509440
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	lq = 0
	*(*uint8)(unsafe.Add(a, uint32(W)+31)) = uint8(lq)
	wa = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = wa
	wb = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(W)+23)) = wb
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = W
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if lr&128 != 0 {
		goto cw
	}
	m.StepsLeft = b - 1
	lu = Fn5013(m)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	bQ = lu
cx:
	base.MemoryCopy(m, bQ, e+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = bQ
	m.StepsLeft = b - 1
	lw = Fn4588(m, l0+36, W, e+304)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
cy:
	dS = 0
	if base.B2i32(l1 == dS)|l2 == dS {
		goto cz
	}
	m.StepsLeft = b - 1
	ao = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = ao
	if ao == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	mi = Fn3181(m, ao, 44666992, 60)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	if mi != 60 {
		goto cB
	}
	ed = 60
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ed
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ed
	m.StepsLeft = b - 1
	t = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+30)) = uint8(ee)
	we = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = we
	wf = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(t)+22)) = wf
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = t
	be = l0 + 36
	if l2 == ee {
		goto cC
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mM&128 != 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	mP = Fn5013(m)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	b1 = mP
cE:
	base.MemoryCopy(m, b1, e+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = b1
	m.StepsLeft = b - 1
	mR = Fn4588(m, be, t, e+304)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
l:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if b2 == 0 {
		goto T
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if mT&8 != 0 {
		goto T
	}
	b3 = 0
	m.StepsLeft = b - 1
	mU = Fn3190(m, b2, b3, b3)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	G = b3
	E = b2
cF:
	m.StepsLeft = b - 1
	u = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if u == 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = E
	bh = l0 + 208
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if m3 != 0 {
		goto cH
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	eo = base.B2i32(m4 != 0)
cI:
	if eo == 0 {
		goto s
	}
	b5 = l0 + 36
	m.StepsLeft = b - 1
	ep = Fn4552(m, b5, 8592847, 19)
	a = m.M
	b = m.StepsLeft
	if ep != 0 {
		goto cJ
	}
	m.StepsLeft = b - 1
	F = Fn5007(m)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 81604378624
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+35)) = uint8(er)
	wg = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = wg
	wh = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = wh
	nb = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(F)+31)) = nb
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = er
	m.StepsLeft = b - 1
	b6 = Fn4587(m, b5, F, e+304)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if b6 != 0 {
		goto cK
	}
cL:
	m.StepsLeft = b - 1
	Fn4982(m, F)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = nk + 16
	m.StepsLeft = b - 1
	nl = Fn4496(m, l3, 0, 9003808, e)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
cM:
	if G == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	nr = Fn3171(m, E, 3)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
b:
	N = -1
g:
	m.G0 = e + 320
	z = N
	goto c
ct:
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = k9 + 16
	m.StepsLeft = b - 1
	la = Fn4496(m, l3, 0, 9000721, e+160)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	goto b
S:
	m.StepsLeft = b - 1
	ly = Fn4612(m, l0+36, 8419460, 15)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	goto cy
cu:
	m.StepsLeft = b - 1
	le = Fn5039(m, 8699681)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = le
	goto b
cv:
	lj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = lj + 16
	m.StepsLeft = b - 1
	lk = Fn4496(m, l3, 0, 9000521, e+144)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lm = Fn3171(m, bc, 3)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	goto b
cw:
	m.StepsLeft = b - 1
	ls = Fn4980(m, 112)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	bQ = ls
	goto cx
cz:
	aE = l1 + 16
	lA = 44667056
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dT = 18
	if uint32(bd) < uint32(dT) {
		goto cN
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[50]))))
	dW = base.I32_extend8_s(dV)
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[7]))))
	dY = base.I32_extend8_s(dX)
	m.StepsLeft = b - 1
	aF = Fn23699(m, aE, dY, bd)
	a = m.M
	b = m.StepsLeft
	if dV != dX {
		goto cO
	}
	al = 0
cP:
	if uint32(aF) < uint32(al) {
		goto cQ
	}
	dZ = al
cR:
	if aF != 0 {
		goto cS
	}
	d0 = al
cT:
	if al != 0 {
		goto cU
	}
	d1 = aF
cV:
	bR = aE + bd - dT
	lC = 44667073
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[7]))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[50]))))
	aG = aF
	aH = al
	K = d1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = 0
	if base.B2i32(K == d3)|base.B2i32(uint32(bR) < uint32(K)) != 0 {
		d8 = d3
		goto U
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(K+17))))
	if base.B2i32(d4 != lD)&base.B2i32(d4 != lE) == 0 {
		goto cX
	}
cY:
	if aG == K {
		goto cZ
	}
	am = aG
c0:
	if aH == K {
		goto c1
	}
	an = aH
c2:
	if uint32(am) < uint32(an) {
		goto c3
	}
	d5 = an
c4:
	if am != 0 {
		goto c5
	}
	d6 = an
c6:
	if an != 0 {
		goto c7
	}
	d7 = am
c8:
	aG = am
	aH = an
	K = d7
	goto cW
V:
	if bS == 0 {
		goto c9
	}
	lO = int32(*(*uint16)(unsafe.Add(a, _consts[52])))
	*(*uint16)(unsafe.Add(a, uint32(e)+184)) = uint16(lO)
	lP = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = lP
	m.StepsLeft = b - 1
	aJ = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = aJ
	if aJ == 0 {
		goto da
	}
	d9 = bS - aE
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = d9 + 23
	ea = d9 + 18
	m.StepsLeft = b - 1
	lT = Fn3181(m, aJ, aE, ea)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if lT == ea {
		goto db
	}
dc:
	lX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = lX + 16
	m.StepsLeft = b - 1
	lY = Fn4496(m, l3, 0, 9000423, e+128)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l4 = Fn3171(m, aJ, 3)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	goto b
U:
	bS = d8
	goto V
cN:
	d8 = 0
	goto U
cO:
	m.StepsLeft = b - 1
	lB = Fn23699(m, aE, dW, bd)
	a = m.M
	b = m.StepsLeft
	al = lB
	goto cP
cQ:
	dZ = aF
	goto cR
cS:
	d0 = dZ
	goto cT
cU:
	d1 = d0
	goto cV
dd:
	bS = K
	goto V
cX:
	aI = 1
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(lC) <= uint32(lA+aI) {
		goto dd
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[60]))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(lF)+uint32(_consts[7]))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aI+K))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH)+uint32(_consts[7]))))
	if lG == lI {
		aI = aI + 1
		goto de
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	lJ = Fn23699(m, aG+1, dY, bR-aG)
	a = m.M
	b = m.StepsLeft
	am = lJ
	goto c0
c1:
	m.StepsLeft = b - 1
	lK = Fn23699(m, aH+1, dW, bR-aH)
	a = m.M
	b = m.StepsLeft
	an = lK
	goto c2
c3:
	d5 = am
	goto c4
c5:
	d6 = d5
	goto c6
c7:
	d7 = d6
	goto c8
c9:
	lL = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = lL + 16
	m.StepsLeft = b - 1
	lM = Fn4496(m, l3, 0, 9000484, e+112)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto b
da:
	m.StepsLeft = b - 1
	lR = Fn5039(m, 8699681)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = lR
	goto b
df:
	m.StepsLeft = b - 1
	X = Fn5006(m)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 60129542144
	*(*int64)(unsafe.Add(a, uint32(X))) = 94489280513
	l7 = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+30)) = uint8(l7)
	wc = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = wc
	wd = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(X)+22)) = wd
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = X
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if l8&128 != 0 {
		goto dg
	}
	m.StepsLeft = b - 1
	mb = Fn5013(m)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	bT = mb
dh:
	base.MemoryCopy(m, bT, e+192, int32(112))
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = bT
	m.StepsLeft = b - 1
	md = Fn4588(m, l0+36, X, e+304)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto l
db:
	m.StepsLeft = b - 1
	lV = Fn3181(m, aJ, e+180, 5)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV == 5 {
		goto df
	}
	goto dc
dg:
	m.StepsLeft = b - 1
	l9 = Fn4980(m, 112)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	bT = l9
	goto dh
cA:
	m.StepsLeft = b - 1
	mg = Fn5039(m, 8699681)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mg
	goto b
cB:
	m.StepsLeft = b - 1
	mk = Fn3171(m, ao, 3)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto di
	}
	eb = 9011551
dj:
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = eb
	if l1 != 0 {
		goto dk
	}
	ec = 8669477
dl:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = ec
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = mm + 16
	m.StepsLeft = b - 1
	mn = Fn4496(m, l3, 0, 8771154, e+96)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	goto b
di:
	eb = 9018264
	goto dj
dk:
	ec = 8666731
	goto dl
cC:
	ef = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ef == 0 {
		goto dm
	}
	bU = ef
dn:
	bV = *(*int32)(unsafe.Add(a, uint32(be)+16))
	ms = *(*int32)(unsafe.Add(a, uint32(be)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bV+(ms|bU)<<2)))
	if eg == -1 {
		goto W
	}
	bW = eg + bV
	eh = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	if eh == t {
		bY = bW
		goto X
	}
	bf = bW
	bg = eh
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if base.B2i32(bg == 0)|base.B2i32(mt != bU) != 0 {
		goto Y
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	mu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ei != mu {
		goto Y
	}
	m.StepsLeft = b - 1
	mv = Fn23700(m, bg+16, t+16, ei)
	a = m.M
	b = m.StepsLeft
	if mv == 0 {
		bY = bf
		goto X
	}
Y:
	ej = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if ej == -1 {
		goto W
	}
	bX = ej + bV
	ek = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if ek != t {
		bf = bX
		bg = ek
		goto do
	}
	bY = bX
X:
	el = bY
dp:
	if el == 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	mJ = Fn3171(m, ao, 3)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, t)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto l
dm:
	m.StepsLeft = b - 1
	mq = Fn4536(m, t)
	a = m.M
	b = m.StepsLeft
	mr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bU = mr
	goto dn
W:
	el = 0
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 13
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = 0
	m.StepsLeft = b - 1
	bZ = Fn4587(m, be, t, e+304)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if bZ != 0 {
		goto dr
	}
ds:
	m.StepsLeft = b - 1
	mD = Fn3171(m, ao, 3)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, t)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = mG + 16
	m.StepsLeft = b - 1
	mH = Fn4496(m, l3, 0, 9000564, e+80)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto b
dr:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mx&128 != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	mA = Fn5013(m)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	b0 = mA
du:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	base.MemoryCopy(m, b0, e+192, int32(112))
	mC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if mC != 0 {
		goto l
	}
	goto ds
dt:
	m.StepsLeft = b - 1
	my = Fn4980(m, 112)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	b0 = my
	goto du
cD:
	m.StepsLeft = b - 1
	mN = Fn4980(m, 112)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	b1 = mN
	goto cE
T:
	mW = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = 0
	m.StepsLeft = b - 1
	em = Fn3211(m, mW+16, 8797458, b4, b4, b4)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	G = base.B2i32(em != 0)
	E = em
	goto cF
cG:
	m.StepsLeft = b - 1
	mZ = Fn5039(m, 8699780)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mZ
	en = -1
	if G == 0 {
		N = en
		goto g
	}
	m.StepsLeft = b - 1
	m1 = Fn3171(m, E, 3)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	N = en
	goto g
s:
	eu = l0 + 36
	m.StepsLeft = b - 1
	Fn4620(m, eu, 14518, e+180)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	nu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nu != 0 {
		goto dv
	}
	m.StepsLeft = b - 1
	Fn4620(m, eu, 14519, e+180)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nA != 0 {
		goto dw
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if nF&128 != 0 {
		goto dx
	}
dy:
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = 0
	m.StepsLeft = b - 1
	v = Fn22491(m, l0, u, e+304)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if v == 0 {
		goto dz
	}
	m.StepsLeft = b - 1
	bi = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = bi
	if bi == 0 {
		goto dA
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(e)+172)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = nU
	m.StepsLeft = b - 1
	nV = Fn3181(m, bi, e+172, 8)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if nV == 8 {
		goto dB
	}
dC:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if nZ&64 != 0 {
		goto Z
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(v)))
	ex = n0 - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ex
	if ex != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn4982(m, v)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
Z:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = n2 + 16
	m.StepsLeft = b - 1
	n3 = Fn4496(m, l3, 0, 8516136, e - -64)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
m:
	if G != 0 {
		goto dD
	}
dE:
	m.StepsLeft = b - 1
	po = Fn3171(m, u, 3)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto b
cH:
	eo = 1
	goto cI
cJ:
	m5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	m.StepsLeft = b - 1
	m6 = Fn22496(m, bh, m5, l3)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if m6 == 0 {
		goto s
	}
	eq = -1
	if G == 0 {
		N = eq
		goto g
	}
	m.StepsLeft = b - 1
	m8 = Fn3171(m, E, 3)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	N = eq
	goto g
dF:
	m.StepsLeft = b - 1
	nn = Fn22496(m, bh, et, l3)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if nn == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	np = Fn4610(m, b5, F)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto cM
cK:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nd&128 != 0 {
		goto dG
	}
	m.StepsLeft = b - 1
	ng = Fn5013(m)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	A = ng
dH:
	*(*int32)(unsafe.Add(a, uint32(b6))) = A
	aK = 0
	es = 48
	base.MemoryFill(m, A, aK, es)
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = F
	base.MemoryFill(m, A+52, aK, int32(36))
	*(*int64)(unsafe.Add(a, uint32(A)+97)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+96)) = uint8(es)
	*(*int32)(unsafe.Add(a, uint32(A)+92)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = l0
	*(*uint8)(unsafe.Add(a, uint32(A)+105)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(A)+108)) = aK
	ni = 64
	*(*uint16)(unsafe.Add(a, uint32(A)+106)) = uint16(ni)
	et = *(*int32)(unsafe.Add(a, uint32(b6)))
	if et != 0 {
		goto dF
	}
	goto cL
dG:
	m.StepsLeft = b - 1
	ne = Fn4980(m, 112)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	A = ne
	goto dH
dv:
	if G != 0 {
		goto dI
	}
dJ:
	m.StepsLeft = b - 1
	nx = Fn3171(m, u, 3)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto b
dI:
	m.StepsLeft = b - 1
	nv = Fn3171(m, E, 3)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto dJ
dw:
	if G != 0 {
		goto dK
	}
dL:
	m.StepsLeft = b - 1
	nD = Fn3171(m, u, 3)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	goto b
dK:
	m.StepsLeft = b - 1
	nB = Fn3171(m, E, 3)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto dL
aa:
	m.StepsLeft = b - 1
	eA = Fn5038(m, 1024, 1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oj = Fn3181(m, u, eA, 1024)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, eA)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if G != 0 {
		goto dM
	}
dN:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if eB == 0 {
		goto ab
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eC == 0 {
		goto dO
	}
	m.StepsLeft = b - 1
	oo = Fn4626(m, eC, eB)
	a = m.M
	b = m.StepsLeft
	eD = base.B2i32(oo != 0)
dP:
	if eD != 0 {
		goto ab
	}
	op = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	oq = Fn3171(m, op, 3)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
ab:
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if eE != 0 {
		goto dQ
	}
dR:
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	ox = ow & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(ox)
	bj = 0
	m.StepsLeft = b - 1
	oy = Fn3190(m, u, bj, bj)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if oA&16 != 0 {
		goto t
	}
	oB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eH = 0
	m.StepsLeft = b - 1
	bk = Fn3211(m, oB+16, 8799473, 26, eH, eH)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bk
	if bk == 0 {
		goto dS
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if eI&1048576 != 0 {
		goto dT
	}
	if eI&2097152 != 0 {
		goto dU
	}
	m.StepsLeft = b - 1
	pi = Fn3197(m, u, bk, -1, 0)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pk = Fn3171(m, u, 3)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	N = bj
	goto g
dx:
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if nG == 0 {
		goto aa
	}
	goto dy
dz:
	nI = *(*int32)(unsafe.Add(a, uint32(e)+304))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = nI
	m.StepsLeft = b - 1
	nJ = Fn4496(m, l3, 0, 8519781, e+16)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	nL = *(*int32)(unsafe.Add(a, uint32(e)+304))
	m.StepsLeft = b - 1
	Fn4982(m, nL)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto m
dA:
	m.StepsLeft = b - 1
	nO = Fn5039(m, 8699681)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = nO
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if nQ&64 != 0 {
		goto m
	}
	nR = *(*int32)(unsafe.Add(a, uint32(v)))
	ev = nR - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ev
	if ev != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn4982(m, v)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	goto m
dV:
	L = e - 48
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 81604378624
	n5 = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+35)) = uint8(n5)
	wi = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = wi
	wj = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = wj
	n6 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(L)+31)) = n6
	*(*int64)(unsafe.Add(a, uint32(L))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = L
	n7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ey = n7 + 8
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = ey
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ey
	m.StepsLeft = b - 1
	n8 = Fn22499(m, e+192, e+180)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if oa&64 != 0 {
		goto ac
	}
	ob = *(*int32)(unsafe.Add(a, uint32(v)))
	ez = ob - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn4982(m, v)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
ac:
	od = *(*int32)(unsafe.Add(a, uint32(l3)))
	if od == 0 {
		goto aa
	}
	if G != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	og = Fn3171(m, u, 3)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	goto b
dB:
	ew = *(*int32)(unsafe.Add(a, uint32(v)+12))
	m.StepsLeft = b - 1
	nX = Fn3181(m, bi, v+16, ew)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if nX == ew {
		goto dV
	}
	goto dC
dW:
	m.StepsLeft = b - 1
	oe = Fn3171(m, E, 3)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	goto dX
dM:
	m.StepsLeft = b - 1
	om = Fn3171(m, E, 3)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	goto dN
dO:
	eD = 0
	goto dP
dQ:
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if eF == 0 {
		goto dY
	}
	m.StepsLeft = b - 1
	os = Fn4626(m, eF, eE)
	a = m.M
	b = m.StepsLeft
	eG = base.B2i32(os != 0)
dZ:
	if eG == 0 {
		goto d0
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	goto dR
dY:
	eG = 0
	goto dZ
d0:
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	ou = Fn3171(m, ot, 3)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	goto d1
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	N = bj
	goto g
dS:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	oD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = oD + 16
	m.StepsLeft = b - 1
	oE = Fn4496(m, l3, 0, 8641234, e+32)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	goto b
dT:
	m.StepsLeft = b - 1
	oG = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+312)) = 775
	*(*int32)(unsafe.Add(a, uint32(e)+304)) = oG
	eJ = e + 304
	m.StepsLeft = b - 1
	Fn740(m, eJ, 8415375, 6, 31)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(oJ)+64)))
	m.StepsLeft = b - 1
	bl = Fn1402(m, 8668922, eJ, oK&1)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	oM = *(*int32)(unsafe.Add(a, uint32(e)+304))
	m.StepsLeft = b - 1
	Fn4616(m, oM)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if bl == 0 {
		goto d2
	}
	m.StepsLeft = b - 1
	Fn1408(m, eK+24, bl)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	oX = Fn3197(m, u, oW, -1, 0)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oZ = Fn1409(m, bl)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1410(m, bl)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	o3 = Fn3171(m, o2, 3)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	goto t
d2:
	eL = -1
	m.StepsLeft = b - 1
	oO = Fn3197(m, u, eK, eL, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oQ = Fn3171(m, u, 3)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = oS + 16
	m.StepsLeft = b - 1
	oT = Fn4496(m, l3, 4096, 8797982, e+48)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	N = eL
	goto g
dU:
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+64)))
	m.StepsLeft = b - 1
	b7 = Fn1402(m, 8475214, 0, o5&1)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn1408(m, o7+24, b7)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	pa = Fn3197(m, u, o9, -1, 0)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pc = Fn1409(m, b7)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1410(m, b7)
	a = m.M
	b = m.StepsLeft
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	pg = Fn3171(m, pf, 3)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	goto t
dD:
	m.StepsLeft = b - 1
	pm = Fn3171(m, E, 3)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto dE
y:
	pt = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = 0
	m.StepsLeft = b - 1
	eN = Fn3211(m, pt+16, 8797458, b9, b9, b9)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	o = eN
	q = base.B2i32(eN != 0)
	goto ay
az:
	m.StepsLeft = b - 1
	pw = Fn5039(m, 8699780)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = pw
	if q == 0 {
		z = D
		goto c
	}
	m.StepsLeft = b - 1
	py = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	z = D
	goto c
d3:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e4 + 23
	goto i
aA:
	aL = l1 + 16
	pA = 44673632
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eO = 18
	if uint32(bm) < uint32(eO) {
		goto d4
	}
	eP = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[50]))))
	eR = base.I32_extend8_s(eQ)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+uint32(_consts[7]))))
	eT = base.I32_extend8_s(eS)
	m.StepsLeft = b - 1
	aM = Fn23699(m, aL, eT, bm)
	a = m.M
	b = m.StepsLeft
	if eQ != eS {
		goto d5
	}
	ap = 0
d6:
	if uint32(aM) < uint32(ap) {
		goto d7
	}
	eU = ap
d8:
	if aM != 0 {
		goto d9
	}
	eV = ap
ea:
	if ap != 0 {
		goto eb
	}
	eW = aM
ec:
	ca = aL + bm - eO
	pC = 44673649
	eX = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[7]))))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[50]))))
	aN = aM
	aO = ap
	O = eW
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eY = 0
	if base.B2i32(O == eY)|base.B2i32(uint32(ca) < uint32(O)) != 0 {
		e3 = eY
		goto ad
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(O+17))))
	if base.B2i32(eZ != pD)&base.B2i32(eZ != pE) == 0 {
		goto ee
	}
ef:
	if aN == O {
		goto eg
	}
	aq = aN
eh:
	if aO == O {
		goto ei
	}
	ar = aO
ej:
	if uint32(aq) < uint32(ar) {
		goto ek
	}
	e0 = ar
el:
	if aq != 0 {
		goto em
	}
	e1 = ar
en:
	if ar != 0 {
		goto eo
	}
	e2 = aq
ep:
	aN = aq
	aO = ar
	O = e2
	goto ed
ae:
	if cb == 0 {
		goto eq
	}
	pS = int32(*(*uint16)(unsafe.Add(a, _consts[52])))
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(pS)
	pT = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = pT
	e4 = cb - aL
	e5 = e4 + 18
	m.StepsLeft = b - 1
	pU = Fn3181(m, f, aL, e5)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	if pU == e5 {
		goto er
	}
es:
	if q != 0 {
		goto et
	}
eu:
	m.StepsLeft = b - 1
	p0 = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = p2 + 16
	m.StepsLeft = b - 1
	p3 = Fn4496(m, l3, 0, 8999368, c+256)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	z = D
	goto c
ad:
	cb = e3
	goto ae
d4:
	e3 = 0
	goto ad
d5:
	m.StepsLeft = b - 1
	pB = Fn23699(m, aL, eR, bm)
	a = m.M
	b = m.StepsLeft
	ap = pB
	goto d6
d7:
	eU = aM
	goto d8
d9:
	eV = eU
	goto ea
eb:
	eW = eV
	goto ec
ev:
	cb = O
	goto ae
ee:
	aP = 1
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(pC) <= uint32(pA+aP) {
		goto ev
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[62]))))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(pF)+uint32(_consts[7]))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(aP+O))))
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(pH)+uint32(_consts[7]))))
	if pG == pI {
		aP = aP + 1
		goto ew
	}
	goto ef
eg:
	m.StepsLeft = b - 1
	pJ = Fn23699(m, aN+1, eT, ca-aN)
	a = m.M
	b = m.StepsLeft
	aq = pJ
	goto eh
ei:
	m.StepsLeft = b - 1
	pK = Fn23699(m, aO+1, eR, ca-aO)
	a = m.M
	b = m.StepsLeft
	ar = pK
	goto ej
ek:
	e0 = aq
	goto el
em:
	e1 = e0
	goto en
eo:
	e2 = e1
	goto ep
eq:
	if q != 0 {
		goto ex
	}
ey:
	m.StepsLeft = b - 1
	pN = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = pP + 16
	m.StepsLeft = b - 1
	pQ = Fn4496(m, l3, 0, 8973424, c)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	z = D
	goto c
ex:
	m.StepsLeft = b - 1
	pL = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	goto ey
er:
	m.StepsLeft = b - 1
	pW = Fn3181(m, f, c+368, 5)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	if pW == 5 {
		goto d3
	}
	goto es
et:
	m.StepsLeft = b - 1
	pY = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	goto eu
ez:
	m.StepsLeft = b - 1
	Fn4982(m, aQ)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	z = D
	goto c
aD:
	m.StepsLeft = b - 1
	Fn4982(m, as)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	goto i
z:
	if q != 0 {
		goto eA
	}
eB:
	m.StepsLeft = b - 1
	qf = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	qh = *(*int32)(unsafe.Add(a, uint32(l0)))
	fa = qh + 16
	if aQ == 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = fa
	m.StepsLeft = b - 1
	qk = Fn4496(m, l3, 0, 8999419, c+288)
	a = m.M
	b = m.StepsLeft
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if fb&64 != 0 {
		z = D
		goto c
	}
	if fb&128 == 0 {
		goto ez
	}
	m.StepsLeft = b - 1
	Fn23726(m, aQ)
	a = m.M
	b = m.StepsLeft
	z = D
	goto c
eD:
	m.StepsLeft = b - 1
	p9 = Fn3197(m, o, f, e6, c+368)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	qc = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if qb == qc {
		goto i
	}
	aQ = 0
	goto z
aB:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if p5&8 == 0 {
		goto eD
	}
	goto aC
eA:
	m.StepsLeft = b - 1
	qd = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = fa
	m.StepsLeft = b - 1
	qi = Fn4496(m, l3, 0, 8999215, c+272)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	z = D
	goto c
aE:
	bn = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	m.StepsLeft = b - 1
	qq = Fn5063(m, c+344, bn, 0)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	if bn != 0 {
		goto eE
	}
eF:
	qt = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(qt)+12)) = bn
	goto A
eE:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+344))
	qs = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	fd = 16
	base.MemoryCopy(m, fc+qs+fd, ce+fd, bn)
	goto eF
eG:
	m.StepsLeft = b - 1
	vF = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	vH = *(*int32)(unsafe.Add(a, uint32(h)+48))
	vI = *(*int32)(unsafe.Add(a, uint32(l0)))
	gn = 16
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = vI + gn
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = vH + gn
	m.StepsLeft = b - 1
	vJ = Fn4496(m, l3, 0, cu, c+240)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	cv = bw
	goto B
u:
	goto eG
h:
	gm = 24
	bo = bo + gm
	cf = cf - gm
	y = Z
	aR = aa
	H = ab
	aS = ac
	aT = ad
	goto aF
af:
	cp = 1
	aY = aR + cp
	aZ = aT | int32(uint32(qI&8)>>3)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(w)+106)))
	a0 = f7 + aS + f8 + int32(uint32(cq)>>3)&cp + 28
	cr = 0
	if base.B2i32(cq&8 == cr)&(base.B2i32(o == cr)|int32(uint32(cq&2)>>(uint(cp)%32))) == cr {
		goto eH
	}
	m.StepsLeft = b - 1
	ux = Fn22463(m, w, 0)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	if ux != 0 {
		h = w
		goto ag
	}
	m.StepsLeft = b - 1
	f9 = Fn22487(m, l0, w, l3)
	a = m.M
	b = m.StepsLeft
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	if f9 != 0 {
		h = f9
		goto ag
	}
	uA = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.StepsLeft = b - 1
	Fn4982(m, uA)
	a = m.M
	b = m.StepsLeft
	uB = m.ExcPending
	if uB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	Z = y
	aa = aY
	ab = H
	ac = a0
	ad = aZ
	goto h
ah:
	uv = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	f7 = f6
	f8 = uv
	goto af
aG:
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(bo+8))))
	if qC == 0 {
		Z = y
		aa = aR
		ab = H
		ac = aS
		ad = aT
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(bo)))
	fe = *(*int32)(unsafe.Add(a, uint32(w)+68))
	if fe != 0 {
		goto eI
	}
eJ:
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(w)+106)))
	if qF&20 != 0 {
		Z = y
		aa = aR
		ab = H
		ac = aS
		ad = aT
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(w)+48))
	qG = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	m.StepsLeft = b - 1
	Fn22485(m, l0, ff+16, qG)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(w)+106)))
	cg = *(*int32)(unsafe.Add(a, uint32(w)+40))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+32)))
	if qJ != 0 {
		goto eK
	}
	ch = cg
eL:
	qR = *(*int32)(unsafe.Add(a, uint32(w)+48))
	fh = *(*int32)(unsafe.Add(a, uint32(qR)+12))
	if ch != 0 {
		f5 = ch
		f6 = fh
		goto ah
	}
	f7 = fh
	f8 = 0
	goto af
eI:
	m.StepsLeft = b - 1
	qD = Fn3171(m, fe, 3)
	a = m.M
	b = m.StepsLeft
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = 0
	goto eJ
eK:
	if cg != 0 {
		goto eM
	}
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = 0
	m.StepsLeft = b - 1
	qM = Fn1938(m)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = qM
	m.StepsLeft = b - 1
	Fn1930(m, c+368, w+24, c+356)
	a = m.M
	b = m.StepsLeft
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)+356))
	m.StepsLeft = b - 1
	Fn1939(m, qP)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = fg
	ch = fg
	goto eL
eM:
	qK = *(*int32)(unsafe.Add(a, uint32(w)+48))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+12))
	f5 = cg
	f6 = qL
	goto ah
aH:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fi
	ci = fi
	goto aI
aJ:
	qT = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = qT
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = fm + 19
	fo = 1
	goto aM
aN:
	fp = 16
	goto aO
eN:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp
	fr = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fr != 0 {
		goto eO
	}
	fs = 0
eP:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = fs
	m.StepsLeft = b - 1
	q8 = Fn3181(m, f, c+400, 4)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	if q8 == 4 {
		goto eQ
	}
eR:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if aU != 0 {
		goto eS
	}
eT:
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 0
	if q != 0 {
		goto eU
	}
eV:
	m.StepsLeft = b - 1
	rh = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bp
	rj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = rj + 16
	m.StepsLeft = b - 1
	rk = Fn4496(m, l3, 0, 8999925, c+176)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	goto e
aP:
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	qY = Fn3181(m, f, qX, fq)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	if qY == fq {
		goto eN
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	q0 = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	goto aS
eO:
	q7 = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	fs = q7
	goto eP
v:
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = 0
	rp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ck = rp * 24
	br = rq
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck != 0 {
		goto eX
	}
	if fo == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	r3 = Fn3181(m, f, c+400, 1)
	a = m.M
	b = m.StepsLeft
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
	if r3 == 1 {
		goto ai
	}
	if q != 0 {
		goto eY
	}
eZ:
	m.StepsLeft = b - 1
	r7 = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r9 = Fn5039(m, 8664649)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r9
	goto e
aj:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	if rm&64 != 0 {
		goto ak
	}
	rn = *(*int32)(unsafe.Add(a, uint32(aV)))
	fv = rn - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fv
	if fv != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn4982(m, aV)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	goto v
e0:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fu == 0 {
		goto v
	}
	aV = fu
	goto aj
eQ:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if bq == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if cj == 0 {
		aV = bq
		goto aj
	}
	m.StepsLeft = b - 1
	ra = Fn3181(m, f, bq+16, cj)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	if ra == cj {
		goto e0
	}
	goto eR
eS:
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if rc&64 != 0 {
		goto al
	}
	rd = *(*int32)(unsafe.Add(a, uint32(aU)))
	ft = rd - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ft
	if ft != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn4982(m, aU)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
al:
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 0
	goto eT
eU:
	m.StepsLeft = b - 1
	rf = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	goto eV
e1:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = fB
	m.StepsLeft = b - 1
	ut = Fn4496(m, l3, 0, 8999809, c+144)
	a = m.M
	b = m.StepsLeft
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	goto e
eX:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(br+8))))
	if rr == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(br)))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(B)+106)))
	if fw&20 != 0 {
		goto n
	}
	rs = *(*int32)(unsafe.Add(a, uint32(B)+48))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = rt + int32(uint32(fw)>>3)&1
	m.StepsLeft = b - 1
	ru = Fn3181(m, f, c+368, 4)
	a = m.M
	b = m.StepsLeft
	rv = m.ExcPending
	if rv != 0 {
		goto a
	}
	if ru != 4 {
		goto am
	}
	fx = *(*int32)(unsafe.Add(a, uint32(B)+48))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	m.StepsLeft = b - 1
	rw = Fn3181(m, f, fx+16, fy)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	if rw != fy {
		goto am
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(B)+106)))
	if ry&8 == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	rz = Fn3181(m, f, 8962456, 1)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	if rz == 1 {
		goto an
	}
am:
	if q != 0 {
		goto e2
	}
e3:
	m.StepsLeft = b - 1
	rD = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l0)))
	fz = 16
	fA = rF + fz
	rG = *(*int32)(unsafe.Add(a, uint32(B)+48))
	fB = rG + fz
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(B)+106)))
	if rH&8 == 0 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = fB
	m.StepsLeft = b - 1
	rI = Fn4496(m, l3, 0, 8999660, c+160)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	goto e
n:
	fF = 24
	ck = ck - fF
	br = br + fF
	goto eW
an:
	rK = m.G0
	aW = rK - 16
	m.G0 = aW
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 0
	gu = 1000000000
	m.StepsLeft = b - 1
	rL = Fn23525(m, 0, gu, aW+8)
	a = m.M
	b = m.StepsLeft
	wk = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	wl = base.I64_div_u_s(wk, gu)
	m.G0 = aW + 16
	rM = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*uint32)(unsafe.Add(a, uint32(c)+372)) = uint32(wl)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	rP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = rP
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = rO
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = rN
	aX = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if aX != 0 {
		goto e4
	}
	fC = 0
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = fC
	m.StepsLeft = b - 1
	rR = Fn3181(m, f, c+368, 24)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	if rR == 24 {
		goto e6
	}
e7:
	if q != 0 {
		goto e8
	}
e9:
	m.StepsLeft = b - 1
	rX = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(B)+48))
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fE = 16
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = r0 + fE
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = rZ + fE
	m.StepsLeft = b - 1
	r1 = Fn4496(m, l3, 0, 8999732, c+128)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto e
e2:
	m.StepsLeft = b - 1
	rB = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	goto e3
e4:
	rQ = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	fC = rQ
	goto e5
e6:
	if aX == 0 {
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m.StepsLeft = b - 1
	rT = Fn3181(m, f, aX+16, fD)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if rT == fD {
		goto n
	}
	goto e7
e8:
	m.StepsLeft = b - 1
	rV = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	goto e9
ai:
	sb = *(*int32)(unsafe.Add(a, uint32(f)+104))
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bs = sd
	cl = sc * 24
	at = sb
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl != 0 {
		goto fb
	}
	if y != 0 {
		goto fc
	}
fd:
	fK = 0
	m.StepsLeft = b - 1
	sE = Fn3190(m, f, fK, fK)
	a = m.M
	b = m.StepsLeft
	sF = m.ExcPending
	if sF != 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if fL != 0 {
		goto fe
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 0
	m.StepsLeft = b - 1
	P = Fn22491(m, l0, f, c+340)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if P == 0 {
		goto fg
	}
	sR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	sS = Fn3181(m, f, P+16, sR)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if uint32(sU-16) <= 2 {
		goto fh
	}
fi:
	sY = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if sY&64 != 0 {
		goto ao
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(P)))
	fM = sZ - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = fM
	if fM != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn4982(m, P)
	a = m.M
	b = m.StepsLeft
	s0 = m.ExcPending
	if s0 != 0 {
		goto a
	}
ao:
	s1 = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = s1
	m.StepsLeft = b - 1
	s2 = Fn3181(m, f, c+320, 4)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s4 = Fn3181(m, f, 8889439, 4)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if fN == 0 {
		goto ap
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if fO == 0 {
		goto fj
	}
	m.StepsLeft = b - 1
	s6 = Fn4626(m, fO, fN)
	a = m.M
	b = m.StepsLeft
	fP = base.B2i32(s6 != 0)
fk:
	if fP != 0 {
		goto ap
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	s8 = Fn3171(m, s7, 3)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
ap:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if fQ != 0 {
		goto fl
	}
fm:
	if q != 0 {
		goto fn
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = qo
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	th = tg & 65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(th)
	fT = 0
	m.StepsLeft = b - 1
	ti = Fn3190(m, f, fT, fT)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	if tk&16 != 0 {
		goto w
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l0)))
	fU = 0
	m.StepsLeft = b - 1
	bt = Fn3211(m, tl+16, 8799473, 26, fU, fU)
	a = m.M
	b = m.StepsLeft
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = bt
	if bt == 0 {
		goto fp
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if fV&1048576 != 0 {
		goto fq
	}
	if fV&2097152 != 0 {
		goto fr
	}
	m.StepsLeft = b - 1
	tZ = Fn3197(m, f, bt, -1, 0)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t1 = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	t2 = m.ExcPending
	if t2 != 0 {
		goto a
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	fX = t3
fs:
	fY = 0
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.StepsLeft = b - 1
	t5 = Fn3190(m, fX, t4, fY)
	a = m.M
	b = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	if t5 != -1 {
		z = fY
		goto c
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t7 + 16
	m.StepsLeft = b - 1
	t8 = Fn4496(m, l3, 0, 8999458, c+48)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	goto f
eY:
	m.StepsLeft = b - 1
	r5 = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	goto eZ
o:
	f4 = 24
	bs = bs + f4
	cl = cl - f4
	at = bv
	goto fa
aq:
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = at
	f0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	ua = Fn3197(m, fZ, f, f0, c+364)
	a = m.M
	b = m.StepsLeft
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	if ua == -1 {
		goto ft
	}
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(p)+106)))
	ul = uk & 65533
	*(*uint16)(unsafe.Add(a, uint32(p)+106)) = uint16(ul)
	um = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if um != 0 {
		goto fu
	}
fv:
	f3 = at + f0
	un = *(*int32)(unsafe.Add(a, uint32(p)+72))
	switch un - 1 {
	case 0:
		goto ar
	case 1:
		goto fw
	default:
		bv = f3
		goto o
	}
fb:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(bs+8))))
	if se == 0 {
		bv = at
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+106)))
	if sf&28 != 0 {
		bv = at
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if cm != 0 {
		goto fx
	}
	m.StepsLeft = b - 1
	fG = Fn22463(m, p, 0)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	fH = 0
	m.StepsLeft = b - 1
	sk = Fn22468(m, p, fH, fH)
	a = m.M
	b = m.StepsLeft
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	if sk == -1 {
		goto fy
	}
	if fG != 0 {
		fZ = fG
		goto aq
	}
	if q != 0 {
		goto fz
	}
fA:
	m.StepsLeft = b - 1
	sw = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	sy = *(*int32)(unsafe.Add(a, uint32(p)+48))
	sz = *(*int32)(unsafe.Add(a, uint32(l0)))
	fJ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = sz + fJ
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = sy + fJ
	m.StepsLeft = b - 1
	sA = Fn4496(m, l3, 0, 8999512, c+96)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	goto e
fx:
	sg = *(*int32)(unsafe.Add(a, uint32(p)+60))
	m.StepsLeft = b - 1
	sh = Fn3190(m, cm, sg, 0)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	fZ = cm
	goto aq
fy:
	if q != 0 {
		goto fB
	}
fC:
	m.StepsLeft = b - 1
	so = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	sq = *(*int32)(unsafe.Add(a, uint32(p)+48))
	sr = *(*int32)(unsafe.Add(a, uint32(l0)))
	fI = 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = sr + fI
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = sq + fI
	m.StepsLeft = b - 1
	ss = Fn4496(m, l3, 0, 8999512, c+80)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	goto e
fB:
	m.StepsLeft = b - 1
	sm = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	goto fC
fz:
	m.StepsLeft = b - 1
	su = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	sv = m.ExcPending
	if sv != 0 {
		goto a
	}
	goto fA
fc:
	m.StepsLeft = b - 1
	sC = Fn3171(m, y, 3)
	a = m.M
	b = m.StepsLeft
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	goto fd
fe:
	m.StepsLeft = b - 1
	Fn4982(m, fL)
	a = m.M
	b = m.StepsLeft
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 0
	goto ff
fg:
	sI = *(*int32)(unsafe.Add(a, uint32(c)+340))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = sI
	m.StepsLeft = b - 1
	sJ = Fn4496(m, l3, 0, 8520680, c+16)
	a = m.M
	b = m.StepsLeft
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	sL = *(*int32)(unsafe.Add(a, uint32(c)+340))
	m.StepsLeft = b - 1
	Fn4982(m, sL)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	if q != 0 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	sP = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	sQ = m.ExcPending
	if sQ != 0 {
		goto a
	}
	goto f
fD:
	m.StepsLeft = b - 1
	sN = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	goto fE
fh:
	sV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = sV
	m.StepsLeft = b - 1
	sW = Fn3181(m, f, c+320, 4)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	goto fi
fj:
	fP = 0
	goto fk
fl:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if fR == 0 {
		goto fF
	}
	m.StepsLeft = b - 1
	ta = Fn4626(m, fR, fQ)
	a = m.M
	b = m.StepsLeft
	fS = base.B2i32(ta != 0)
fG:
	if fS == 0 {
		goto fH
	}
fI:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	goto fm
fF:
	fS = 0
	goto fG
fH:
	tb = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.StepsLeft = b - 1
	tc = Fn3171(m, tb, 3)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	goto fI
fn:
	m.StepsLeft = b - 1
	te = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	goto fo
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f
	fX = f
	goto fs
fp:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f
	tn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = tn + 16
	m.StepsLeft = b - 1
	to = Fn4496(m, l3, 4096, 8641234, c+32)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
	goto f
fq:
	m.StepsLeft = b - 1
	tq = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = tq
	fW = c + 320
	m.StepsLeft = b - 1
	Fn740(m, fW, 8415375, 6, 31)
	a = m.M
	b = m.StepsLeft
	ts = m.ExcPending
	if ts != 0 {
		goto a
	}
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(tt)+64)))
	m.StepsLeft = b - 1
	bu = Fn1402(m, 8668922, fW, tu&1)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	tw = *(*int32)(unsafe.Add(a, uint32(c)+320))
	m.StepsLeft = b - 1
	Fn4616(m, tw)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	if bu == 0 {
		goto fJ
	}
	tB = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn1408(m, tB+24, bu)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tE = Fn3197(m, f, tD, -1, 0)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tG = Fn1409(m, bu)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1410(m, bu)
	a = m.M
	b = m.StepsLeft
	tI = m.ExcPending
	if tI != 0 {
		goto a
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tK = Fn3171(m, tJ, 3)
	a = m.M
	b = m.StepsLeft
	tL = m.ExcPending
	if tL != 0 {
		goto a
	}
	goto w
fJ:
	ty = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ty + 16
	m.StepsLeft = b - 1
	tz = Fn4496(m, l3, 4096, 8797982, c - -64)
	a = m.M
	b = m.StepsLeft
	tA = m.ExcPending
	if tA != 0 {
		goto a
	}
	goto f
fr:
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+64)))
	m.StepsLeft = b - 1
	cn = Fn1402(m, 8475214, 0, tM&1)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	Fn1408(m, tO+24, cn)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tR = Fn3197(m, f, tQ, -1, 0)
	a = m.M
	b = m.StepsLeft
	tS = m.ExcPending
	if tS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tT = Fn1409(m, cn)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1410(m, cn)
	a = m.M
	b = m.StepsLeft
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	tW = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	m.StepsLeft = b - 1
	tX = Fn3171(m, tW, 3)
	a = m.M
	b = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	goto w
ft:
	if q != 0 {
		goto fK
	}
fL:
	m.StepsLeft = b - 1
	ue = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	ug = *(*int32)(unsafe.Add(a, uint32(p)+48))
	uh = *(*int32)(unsafe.Add(a, uint32(l0)))
	f1 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = uh + f1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ug + f1
	m.StepsLeft = b - 1
	ui = Fn4496(m, l3, 0, 8999313, c+112)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	goto e
fK:
	m.StepsLeft = b - 1
	uc = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	goto fL
fu:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = f2
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = f2
	goto fv
ar:
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = 0
	bv = f3
	goto o
fw:
	uo = *(*int32)(unsafe.Add(a, uint32(p)+76))
	if uo != 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)+64))
	up = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if co == up {
		goto x
	}
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if co == uq {
		goto x
	}
	m.StepsLeft = b - 1
	ur = Fn3171(m, co, 3)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
x:
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = 0
	goto ar
eH:
	uw = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if uw != 1 {
		Z = y
		aa = aY
		ab = H
		ac = a0
		ad = aZ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = 0
	Z = y
	aa = aY
	ab = H
	ac = a0
	ad = aZ
	goto h
ag:
	m.StepsLeft = b - 1
	cs = Fn22463(m, h, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uD = Fn22468(m, h, 0, 1)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if uD == -1 {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = -1
	uN = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	uO = Fn2878(m, c+360, cs, uN)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = uQ ^ -1
	uR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+106)))
	uS = uR | 1
	*(*uint16)(unsafe.Add(a, uint32(h)+106)) = uint16(uS)
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uT&240 == 0 {
		goto fN
	}
	uV = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	gb = uV & 61440
	if gb == 8192 {
		goto fO
	}
	gc = 0
fP:
	if gb == 4096 {
		goto fQ
	}
	gd = gc
fR:
	ge = 0
	m.StepsLeft = b - 1
	Y = Fn1402(m, gd, ge, ge)
	a = m.M
	b = m.StepsLeft
	uW = m.ExcPending
	if uW != 0 {
		goto a
	}
	if Y == 0 {
		goto fS
	}
	if y != 0 {
		goto fT
	}
	m.StepsLeft = b - 1
	ct = Fn3073(m, 0)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = ct
	if ct != 0 {
		bw = ct
		goto as
	}
	m.StepsLeft = b - 1
	Fn1405(m, Y)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	u8 = Fn5039(m, 8699780)
	a = m.M
	b = m.StepsLeft
	u9 = m.ExcPending
	if u9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u8
	if q != 0 {
		goto fU
	}
fV:
	cv = f
	goto B
fM:
	if q != 0 {
		goto fW
	}
fX:
	m.StepsLeft = b - 1
	uH = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	uI = m.ExcPending
	if uI != 0 {
		goto a
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(h)+48))
	uK = *(*int32)(unsafe.Add(a, uint32(l0)))
	ga = 16
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = uK + ga
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = uJ + ga
	m.StepsLeft = b - 1
	uL = Fn4496(m, l3, 0, 8999512, c+208)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	goto f
fW:
	m.StepsLeft = b - 1
	uF = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	goto fX
fN:
	uU = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = uU
	Z = y
	aa = aY
	ab = H
	ac = a0
	ad = aZ
	goto h
fO:
	gc = 8475214
	goto fP
fQ:
	gd = 8668922
	goto fR
fS:
	if q != 0 {
		goto fY
	}
fZ:
	m.StepsLeft = b - 1
	uZ = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u2 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	u3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gf = 16
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = u3 + gf
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = u2 + gf
	if u1&4096 != 0 {
		goto f0
	}
	gg = 8940739
f1:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = gg
	m.StepsLeft = b - 1
	u4 = Fn4496(m, l3, 0, 8999264, c+224)
	a = m.M
	b = m.StepsLeft
	u5 = m.ExcPending
	if u5 != 0 {
		goto a
	}
	goto f
fY:
	m.StepsLeft = b - 1
	uX = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	goto fZ
f0:
	gg = 8557962
	goto f1
as:
	vc = *(*int32)(unsafe.Add(a, uint32(bw)+104))
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = vc
	m.StepsLeft = b - 1
	vd = Fn3188(m, cs)
	a = m.M
	b = m.StepsLeft
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	gh = 0
	m.StepsLeft = b - 1
	vf = Fn22468(m, h, gh, gh)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	if vf == -1 {
		goto f2
	}
	vi = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.StepsLeft = b - 1
	Fn1408(m, vi+24, Y)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	vk = *(*int32)(unsafe.Add(a, uint32(h)+68))
	vl = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	vm = Fn3197(m, cs, vk, vl, 0)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	if vm == 0 {
		goto f3
	}
	m.StepsLeft = b - 1
	Fn1410(m, Y)
	a = m.M
	b = m.StepsLeft
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	gj = 8999578
	if q == 0 {
		cu = gj
		goto u
	}
	gk = gj
f4:
	m.StepsLeft = b - 1
	vp = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	cu = gk
	goto u
fT:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = y
	bw = y
	goto as
fU:
	m.StepsLeft = b - 1
	va = Fn3171(m, o, 3)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	goto fV
f3:
	m.StepsLeft = b - 1
	vr = Fn1409(m, Y)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	vt = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.StepsLeft = b - 1
	vu = Fn3188(m, vt)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1410(m, Y)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	vx = *(*int32)(unsafe.Add(a, uint32(h)+68))
	m.StepsLeft = b - 1
	vy = Fn3190(m, vx, 0, 2)
	a = m.M
	b = m.StepsLeft
	vz = m.ExcPending
	if vz != 0 {
		goto a
	}
	vA = *(*int32)(unsafe.Add(a, uint32(h)+68))
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+104))
	gl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = gl
	vC = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = vB - vC
	vD = int32(*(*uint16)(unsafe.Add(a, uint32(h)+106)))
	vE = vD | 2
	*(*uint16)(unsafe.Add(a, uint32(h)+106)) = uint16(vE)
	Z = bw
	aa = aY
	ab = gl&61440 | H
	ac = a0
	ad = aZ
	goto h
f2:
	m.StepsLeft = b - 1
	Fn1405(m, Y)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	gi = 8999512
	if q != 0 {
		gk = gi
		goto f4
	}
	cu = gi
	goto u
}
