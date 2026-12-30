//go:build !arm64 && !amd64

package p22

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p16"
	"unsafe"
)

func Fn15060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bs, ks, u1, kt, u2, ku, u3, u4, kv, u5, kw, u6, kx, fI, fJ, fK int32
	var ky, kz, fL, fM, av, cL, bt, kA, fN, kB, fO, kC, kD, kE, kF, kG int32
	var fP, kH, u7, u8, u9, fQ, fR, fS, fT, bu, va, vb, fU, fV, fW, cM int32
	var fX, fY, kI, fZ, f0, kJ, aX, cN, bv, kK, kL, kM, cO, cP, f1, cQ int32
	var cR, kN, f2, kO, cS, f3, kP, kQ, f4, kR, f5, f6, cT, kS, f7, f8 int32
	var f9, kT, ga, kU, kV, vc, aY, aE, kW, kX, gb, bw, bx, cU, cV, cW int32
	var kY, kZ, gc, vd, k0, k1, aZ, by, k2, gd, ve, k3, k4, cX, bz, k5 int32
	var ge, k6, cY, cZ, k7, vf, vg, k8, aF, k9, gf, c0, la, aG, c1, vh int32
	var lb, c2, lc, w, E, a0, vi, gg, F, vj, gh, vk, vl, vm, ld, c3 int32
	var vn, le, gi, vo, lf, vp, vq, bA, lg, lh, G, H, li, gj, gk, lj int32
	var vr, lk, ll, c4, lm, ln, vs, lo, c5, lp, c6, vt, vu, gl, lq, bB int32
	var lr, ls, gm, gn, gp, c7, gq, bC, lt, gr, vv, gs, c8, vw, lu, lv int32
	var lw, vx, vy, gt, gu, lx, vz, gv, c9, vA, ly, lz, da, lA, lB, lC int32
	var lD, db, dc, gw, dd, de, lE, gx, lF, df, gy, lG, lH, gz, lI, gA int32
	var gB, dg, lJ, gC, gD, gE, lK, gF, lL, lM, vB, a1, lN, gG, dh, lO int32
	var aH, gH, vC, lP, di, lQ, x, I, a2, vD, gI, J, vE, gJ, vF, vG int32
	var vH, lR, dj, vI, lS, gK, vJ, lT, vK, vL, bD, lU, lV, K, L, lW int32
	var gL, gM, lX, vM, lY, lZ, dk, l4, l5, vN, l6, gN, l7, dl, vO, vP int32
	var vQ, bE, l8, l9, gO, gP, gQ, dm, gR, bF, ma, gS, vR, mb, dn, vS int32
	var mc, do, md, me, mf, mg, dp, dq, gT, dr, ds, mh, gU, mi, dt, gV int32
	var mj, mk, gW, ml, gX, gY, du, mm, gZ, g0, g1, mn, g2, mo, mp, vT int32
	var a3, mq, g3, a4, mr, bG, g4, vU, ms, dv, mt, y, N, a5, vV, g5 int32
	var O, vW, g6, vX, vY, vZ, mu, dw, v0, mv, g7, v1, mw, v2, v3, bH int32
	var mx, my, P, Q, mz, g8, g9, v4, mA, mB, mC, dx, mD, mE, v5, mF int32
	var ha, mG, dy, v6, v7, v8, bI, mH, mI, hb, hc, hd, dz, bJ, he, mJ int32
	var hf, v9, mK, dA, wa, mL, mM, wb, mN, wc, bK, bL, bM, mO, dB, wd int32
	var mP, mQ, hg, mR, dC, we, mS, mT, hh, dD, mU, wf, mV, mW, hi, dE int32
	var mX, wg, mY, mZ, aI, aJ, aK, aL, hj, wh, wi, wj, hk, wk, wl, wm int32
	var wn, wo, aw, m0, m1, wp, wq, hl, m2, dF, wr, m3, ws, wt, m4, wu int32
	var m5, wv, hm, m6, dG, ww, m7, wx, wy, m8, m9, na, wz, wA, hn, nb int32
	var dH, wB, nc, wC, wD, nd, wE, ne, wF, ho, nf, dI, wG, ng, wH, wI int32
	var nh, ac, wJ, wK, wL, hp, ni, aM, hq, nj, nk, wM, wN, nl, nm, nn int32
	var a6, ax, no, dJ, dK, hr, np, nq, hs, wO, wP, ht, nr, ns, nt, a7 int32
	var aN, wQ, a8, a9, nu, wR, nv, nw, nx, ay, R, ad, ny, wS, nz, bN int32
	var z, c, A, B, ba, i, u, C, nA, hu, dL, dM, j, wT, ae, nB int32
	var wU, wV, wW, wX, wY, nC, S, bb, bO, dN, hv, hw, nD, t, nE, nF int32
	var wZ, w0, w1, nG, bP, nH, nI, w2, nJ, nK, nL, nM, w3, nN, w4, nO int32
	var nP, nQ, nR, nS, bQ, hx, w5, nT, aO, dO, nU, nV, hy, bR, w6, nW int32
	var k, dP, dQ, nX, bS, nY, nZ, n0, n1, n2, dR, n3, n4, n5, dS, w7 int32
	var bT, w8, hz, n6, dT, hA, n7, n8, n9, oa, ob, oc, od, bU, oe, of int32
	var og, oh, oi, hB, oj, ok, ol, om, af, w9, hC, on, oo, op, oq, hD int32
	var or, os, ot, bc, xa, xb, hE, xc, hF, ou, hG, T, ov, ow, hH, xd int32
	var ox, bV, oy, bW, dU, oz, oA, r, ag, v, dV, aP, l, xe, oB, xf int32
	var oC, aQ, oD, dW, xg, dX, hI, bX, xh, oE, e, dY, dZ, oF, bY, oG int32
	var oH, oI, oJ, oK, d0, oL, oM, oN, d1, xi, bZ, xj, hJ, oO, d2, hK int32
	var oP, oQ, oR, oS, oT, oU, oV, b0, oW, oX, oY, oZ, o0, U, o1, o2 int32
	var o3, o4, o5, o6, o7, o8, ah, xk, hL, o9, pa, pb, pc, hM, pd, pe int32
	var pf, bd, xl, xm, hN, xn, hO, pg, hP, n, ph, pi, hQ, xo, be, xp int32
	var s, d3, xq, d4, hR, b1, xr, pj, f, d5, d6, pk, b2, pl, pm, pn int32
	var po, pp, d7, pq, pr, ps, d8, xs, b3, xt, hS, pt, d9, hT, pu, pv int32
	var pw, px, py, pz, pA, b4, pB, pC, pD, pE, pF, V, pG, pH, pI, pJ int32
	var pK, pL, pM, pN, ai, xu, hU, pO, pP, pQ, pR, hV, pS, pT, pU, b5 int32
	var xv, xw, hW, xx, hX, pV, hY, o, pW, pX, az, pY, xy, hZ, pZ, xz int32
	var p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, xA, qb, h0, qc, qd int32
	var ea, xB, eb, h1, b6, xC, qe, g, ec, ed, qf, b7, qg, qh, qi, qj int32
	var qk, ee, ql, qm, qn, ef, xD, b8, xE, h2, qo, eg, h3, qp, qq, qr int32
	var qs, qt, qu, qv, b9, qw, qx, qy, qz, qA, W, qB, qC, qD, qE, qF int32
	var qG, qH, qI, aj, xF, h4, qJ, qK, qL, qM, h5, qN, qO, qP, bf, xG int32
	var xH, h6, xI, h7, qQ, h8, p, qR, qS, h9, xJ, xK, xL, ak, eh, qT int32
	var ei, ia, ca, xM, qU, h, ej, ek, qV, cb, qW, qX, qY, qZ, q0, el int32
	var q1, q2, q3, em, xN, cc, xO, ib, q4, en, ic, q5, q6, q7, q8, q9 int32
	var ra, rb, cd, rc, rd, re, rf, rg, X, rh, ri, rj, rk, rl, rm, rn int32
	var ro, al, xP, id, rp, rq, rr, rs, ie, rt, ru, rv, ce, xQ, xR, ig int32
	var xS, ih, rw, ii, q, rx, ry, D, xT, rz, cf, rA, xU, rB, rC, rD int32
	var rE, rF, rG, rH, rI, rJ, ij, rK, rL, rM, rN, rO, rP, rQ, rR, rS int32
	var rT, rU, ik, rV, rW, rX, rY, xV, xW, xX, eo, rZ, r0, xY, r1, r2 int32
	var Y, Z, r3, r4, il, im, r5, r6, in, r7, xZ, x0, bg, x1, r8, r9 int32
	var x2, x3, x4, sa, io, bh, x5, x6, x7, x8, x9, ya, yb, ip, d, iq int32
	var aA, ir, cg, sb, sc, ch, sd, se, yc, ci, sf, yd, ep, ye, eq, is int32
	var sg, yf, er, yg, es, it, et, cj, sh, yh, eu, yi, ev, ew, si, yj int32
	var ex, yk, ey, ez, iu, iv, iw, eA, eB, eC, ix, ck, sj, yl, eD, ym int32
	var eE, iy, sk, yn, eF, yo, eG, iz, sl, iA, iB, sm, yp, yq, sn, aR int32
	var so, yr, cl, iC, ys, iD, sp, iE, yt, iF, yu, iG, eH, eI, yv, iH int32
	var iI, sq, iJ, sr, ss, st, yw, yx, yy, yz, eJ, am, an, iK, yA, cm int32
	var su, yB, sv, sw, aS, yC, iL, sx, yD, yE, sy, sz, ao, sA, sB, eK int32
	var iM, sC, cn, sD, yF, yG, sE, co, yH, yI, sF, cp, sG, yJ, yK, sH int32
	var cq, yL, yM, sI, sJ, yN, sK, yO, sL, iN, iO, iP, sM, sN, iQ, iR int32
	var eL, sO, sP, eM, cr, bi, iS, aT, sQ, sR, sS, yP, yQ, yR, iT, iU int32
	var iV, iW, cs, yS, yT, iX, iY, iZ, eN, i0, i1, sT, i2, i3, sU, aB int32
	var sV, sW, ap, sX, sY, eO, ct, sZ, s0, s1, eP, eQ, i4, eR, eS, s2 int32
	var i5, s3, eT, i6, s4, s5, i7, s6, i8, i9, eU, s7, ja, jb, jc, s8 int32
	var jd, s9, ta, yU, bj, aU, tb, je, cu, cv, eV, eW, eX, tc, td, jf int32
	var yV, te, tf, bk, cw, tg, jg, yW, th, ti, eY, cx, tj, jh, yX, yY int32
	var tk, eZ, ji, e0, e1, tl, e2, jj, tm, e3, jk, tn, to, jl, tp, e4 int32
	var jm, jn, tq, tr, ts, e5, tt, yZ, e6, tu, e7, tv, y0, y1, tw, bl int32
	var bm, cy, aq, jo, tx, ty, jp, jq, jr, e8, js, e9, y2, y3, fa, fb int32
	var tz, fc, fd, jt, aC, tA, tB, tC, tD, ju, jv, jw, jx, cz, cA, cB int32
	var cC, tE, aV, tF, jy, aW, bn, jz, jA, jB, bo, jC, y4, jD, y5, tG int32
	var tH, tI, fe, tJ, tK, tL, tM, jE, jF, jG, tN, tO, tP, ff, fg, fh int32
	var fi, jH, tQ, jI, tR, fj, jJ, tS, tT, jK, tU, jL, jM, fk, tV, jN int32
	var jO, jP, tW, jQ, tX, tY, y6, fl, tZ, y7, y8, fm, t0, t1, y9, cD int32
	var t2, jR, t3, t4, jS, t5, t6, jT, jU, t7, za, jV, fn, zb, t8, t9 int32
	var jW, jX, ua, zc, jY, fo, zd, ub, uc, bp, ud, fp, fq, fr, fs, jZ int32
	var ft, fu, ue, j0, uf, fv, j1, ug, uh, j2, ui, fw, j3, cE, uj, uk int32
	var ul, j4, um, ze, bq, un, uo, up, j5, j6, j7, fx, j8, fy, zf, zg int32
	var fz, fA, uq, fB, fC, j9, aD, ur, us, ut, uu, ka, kb, kc, kd, cF int32
	var cG, cH, cI, uv, uw, cJ, zh, cK, ke, kf, br, kg, zi, kh, zj, ux int32
	var uy, uz, fD, uA, uB, uC, zk, ki, uD, uE, kj, uF, zl, kk, kl, zm int32
	var uG, km, fE, zn, uH, uI, ar, aa, ab, as, at, au, uJ, kn, ko, uK int32
	var uL, zo, zp, fF, kp, kq, uM, uN, uO, uP, uQ, uR, fG int32
	var zq, uS, kr, uT, uU, uV, uW, fH, uX, uY, uZ, u0, zr, zs int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vd, ve, wQ, w7, w8, xi, xj, xs, xt, xz, xD, xE, xN, xO, xU, yc
	_, _, _ = yv, yV, yW
	bs = 0
	m.StepsLeft = b - 1
	ks = Fn15039(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto n
	}
	if ks != 0 {
		fG = ks
		goto z
	}
	kt = *(*int32)(unsafe.Add(a, uint32(l1)+2748))
	if kt&1 != 0 {
		goto aT
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	m.StepsLeft = b - 1
	ku = Fn15061(m, l1, u2, l3+60, 0)
	a = m.M
	b = m.StepsLeft
	u3 = m.ExcPending
	if u3 != 0 {
		goto n
	}
	if ku != 0 {
		fG = ku
		goto z
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(l1)+2748))
	kv = u4
aU:
	if kv&2 != 0 {
		bN = bs
		goto q
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	m.StepsLeft = b - 1
	kw = Fn14927(m, l0, u5)
	a = m.M
	b = m.StepsLeft
	u6 = m.ExcPending
	if u6 != 0 {
		goto n
	}
	if kw == 0 {
		goto aV
	}
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	fI = 0
	fJ = 934
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = int32(uint32(fI+fJ) >> 1)
	ky = fK << 3
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[0])))
	if uint32(kz) < uint32(kx) {
		goto aX
	}
	if uint32(kz) <= uint32(kx) {
		goto aY
	}
	fL = fI
	fM = fK - 1
aZ:
	if uint32(fL) <= uint32(fM) {
		fI = fL
		fJ = fM
		goto aW
	}
aV:
	bt = 1
	kA = 0
	fN = kA
	kB = bt
	fO = bs
	kC = bt
	kD = bt
	kE = bs
	kF = bt
	kG = bt
	fP = kA
a0:
	if fO|fP|fN == 0 {
		goto N
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if kH <= 0 {
		goto N
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	u8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	u9 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fQ = bs
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = -2147483648
	fS = 2147483647
	fT = fQ << 2
	bu = *(*int32)(unsafe.Add(a, uint32(u9+fT)))
	if bu == 0 {
		fZ = fR
		f0 = fS
		goto O
	}
	va = *(*int32)(unsafe.Add(a, uint32(bu)+32))
	vb = *(*int32)(unsafe.Add(a, uint32(va)+32))
	if vb == bu {
		fZ = fR
		f0 = fS
		goto O
	}
	fU = bu
	fV = fR
	fW = fS
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(fU)+20))
	if fV < cM {
		goto a3
	}
	fX = fV
a4:
	if cM < fW {
		goto a5
	}
	fY = fW
a6:
	kI = *(*int32)(unsafe.Add(a, uint32(fU)+32))
	if kI != bu {
		fU = kI
		fV = fX
		fW = fY
		goto a2
	}
	fZ = fX
	f0 = fY
O:
	*(*int32)(unsafe.Add(a, uint32(fT+u8))) = f0
	*(*int32)(unsafe.Add(a, uint32(fT+u7))) = fZ
	kJ = fQ + 1
	if kJ != kH {
		fQ = kJ
		goto a1
	}
N:
	if fN == 0 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aX < 3 {
		aF = 0
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	kK = aX - 1
	if kK == 0 {
		goto a7
	}
	kM = 0
	cO = -2147483648
	cP = kM
	f1 = 2147483647
	cQ = cN
	cR = bv
	kN = kM
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	kO = *(*int32)(unsafe.Add(a, uint32(cR)))
	if base.B2i32(f2 <= cO)&(base.B2i32(cO != f2)|base.B2i32(kO <= f1)) == 0 {
		goto a9
	}
	cS = cO
	f3 = f1
	kP = kN
ba:
	kQ = 4
	f4 = *(*int32)(unsafe.Add(a, uint32(cQ+kQ)))
	kR = *(*int32)(unsafe.Add(a, uint32(cR+kQ)))
	if base.B2i32(f4 <= cS)&(base.B2i32(cS != f4)|base.B2i32(kR <= f3)) == 0 {
		goto bb
	}
	f5 = cS
	f6 = f3
	cT = kP
bc:
	kS = 8
	f7 = cP + 2
	if aX&2147483646 != f7 {
		cO = f5
		cP = f7
		f1 = f6
		cQ = cQ + kS
		cR = cR + kS
		kN = cT
		goto a8
	}
	if aX&1 == 0 {
		aY = cT
		goto A
	}
	f8 = f5
	f9 = f7
	kT = f6
	ga = cT
bd:
	kU = f9 << 2
	kV = *(*int32)(unsafe.Add(a, uint32(cN+kU)))
	if kV <= f8 {
		goto be
	}
bf:
	aY = f9
A:
	aE = *(*int32)(unsafe.Add(a, uint32(bv+aY<<2)))
	if kK == 0 {
		goto bg
	}
	kX = 1
	gb = 0
	bw = kX
	bx = -2147483648
	cU = cN
	cV = bv
	cW = gb
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = bw + (gb - aY)
	if kY == 1 {
		aZ = bx
		by = cW
		goto Q
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if kZ <= bx {
		aZ = bx
		by = cW
		goto Q
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cV)))
	vd = base.B2i32(gc < aE)
	if gc < aE {
		goto bi
	}
	k0 = cW
bj:
	if gc < aE {
		goto bk
	}
	k1 = bx
bl:
	aZ = k1
	by = k0
Q:
	if kY == 0 {
		cX = aZ
		bz = by
		goto R
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	if k2 <= aZ {
		cX = aZ
		bz = by
		goto R
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cV+4)))
	ve = base.B2i32(gd < aE)
	if gd < aE {
		goto bm
	}
	k3 = by
bn:
	if gd < aE {
		goto bo
	}
	k4 = aZ
bp:
	cX = k4
	bz = k3
R:
	k5 = 8
	ge = bw + 2
	if gb-aX&2147483646+ge != 1 {
		bw = ge
		bx = cX
		cU = cU + k5
		cV = cV + k5
		cW = bz
		goto bh
	}
	if aX&kX == 0 {
		aF = bz
		goto r
	}
	k6 = cX
	cY = bz
	cZ = ge - 1
bq:
	if aY == cZ {
		aF = cY
		goto r
	}
	k7 = cZ << 2
	vf = *(*int32)(unsafe.Add(a, uint32(cN+k7)))
	if vf <= k6 {
		aF = cY
		goto r
	}
	vg = *(*int32)(unsafe.Add(a, uint32(k7+bv)))
	if vg < aE {
		goto br
	}
	k8 = cY
bs:
	aF = k8
r:
	k9 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	gf = aF << 2
	c0 = *(*int32)(unsafe.Add(a, uint32(k9+gf)))
	la = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(la+gf)))
	if c0 == aG {
		goto bt
	}
	c1 = c0 - aG
	vh = base.I32_div_s(c1, int32(8))
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	c2 = *(*int32)(unsafe.Add(a, uint32(lb+gf)))
	lc = c2
	w = 2147483647
	E = 0
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(lc)+32))
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if vi&3 != 0 {
		G = w
		H = E
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(gg)+20))
	vj = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if base.B2i32(F != vj)|base.B2i32(F == c0)|base.B2i32(F == aG) != 0 {
		G = w
		H = E
		goto e
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	vk = *(*int32)(unsafe.Add(a, uint32(gh)+20))
	if vk != F {
		G = w
		H = E
		goto e
	}
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(gg))))
	if vl&3 == 0 {
		G = w
		H = E
		goto e
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if vm&3 == 0 {
		G = w
		H = E
		goto e
	}
	ld = gg
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ld)+36))
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if vn&3 != 0 {
		ld = c3
		goto bv
	}
	le = gh
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(le)+32))
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if vo&3 != 0 {
		le = gi
		goto bw
	}
	lf = *(*int32)(unsafe.Add(a, uint32(gi)+20))
	if lf <= F {
		goto S
	}
	vp = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if vp <= F {
		goto S
	}
	bA = F - aG
bx:
	if bA < vh {
		G = w
		H = E
		goto e
	}
	if bA < w {
		goto by
	}
	lg = w
bz:
	if E != 0 {
		goto bA
	}
	lh = bA
bB:
	G = lh
	H = 1
e:
	if a0 != c2 {
		lc = a0
		w = G
		E = H
		goto bu
	}
	li = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < li {
		goto bC
	}
bD:
	if H != 0 {
		goto bE
	}
	c5 = 64
bF:
	if c5 <= c1 {
		goto bG
	}
	lp = c2
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(lp)+32))
	vt = *(*int32)(unsafe.Add(a, uint32(c6)+20))
	vu = base.I32_div_s((vt-aG)*c5, c1)
	*(*int32)(unsafe.Add(a, uint32(c6)+20)) = vu + aG
	if c6 != c2 {
		lp = c6
		goto bH
	}
	gl = c5 - c1
T:
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(lq+aF<<2)))
	lr = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	ls = bB
	gm = lr
	gn = lr
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ls)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(gp)+20))
	if gn < c7 {
		goto bJ
	}
	gq = gn
bK:
	if c7 < gm {
		goto bL
	}
	bC = gm
bM:
	if gp != bB {
		ls = gp
		gm = bC
		gn = gq
		goto bI
	}
	lt = (bC+32)&-64 - bC
	gr = gq - bC
	if gr <= 191 {
		goto bN
	}
	gs = lt
bO:
	c8 = bB
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vw = *(*int32)(unsafe.Add(a, uint32(c8)+20))
	*(*int32)(unsafe.Add(a, uint32(c8)+20)) = vw + gs
	lu = *(*int32)(unsafe.Add(a, uint32(c8)+32))
	if lu != bB {
		c8 = lu
		goto bP
	}
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if lv <= 0 {
		goto P
	}
	lw = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	vx = *(*int32)(unsafe.Add(a, uint32(lw+aF<<2)))
	vy = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	gt = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = gt << 2
	lx = *(*int32)(unsafe.Add(a, uint32(lw+gu)))
	if lx <= vx {
		goto B
	}
	vz = *(*int32)(unsafe.Add(a, uint32(gu+vy)))
	if vz <= lx {
		goto B
	}
	gv = *(*int32)(unsafe.Add(a, uint32(gu+lq)))
	if gv == 0 {
		goto B
	}
	c9 = gv
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vA = *(*int32)(unsafe.Add(a, uint32(c9)+20))
	*(*int32)(unsafe.Add(a, uint32(c9)+20)) = gs + gl + vA
	ly = *(*int32)(unsafe.Add(a, uint32(c9)+32))
	if ly != gv {
		c9 = ly
		goto bR
	}
B:
	lz = gt + 1
	if lz != lv {
		gt = lz
		goto bQ
	}
P:
	if fP != 0 {
		goto bS
	}
bT:
	if fO != 0 {
		goto bU
	}
bV:
	mM = 0
	wb = *(*int32)(unsafe.Add(a, uint32(l3)+572))
	m.StepsLeft = b - 1
	mN = Fn15061(m, l1, wb, l3+576, 1)
	a = m.M
	b = m.StepsLeft
	wc = m.ExcPending
	if wc != 0 {
		goto n
	}
	if kG != 0 {
		ac = mM
		goto o
	}
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+2756))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+780))
	if bM == bK {
		aI = bK
		aJ = bK
		aK = bK
		aL = bK
		goto U
	}
	mO = bM
	dB = bL + 784
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wd = *(*int32)(unsafe.Add(a, uint32(dB+32)))
	mP = 3
	if wd&mP == mP {
		hg = dB
		goto bX
	}
	mQ = mO - 1
	if mQ != 0 {
		mO = mQ
		dB = dB + 36
		goto bW
	}
	hg = 0
bX:
	mR = bM
	dC = bL + 784
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	we = *(*int32)(unsafe.Add(a, uint32(dC+32)))
	mS = 33
	if we&mS == mS {
		hh = dC
		goto bZ
	}
	mT = mR - 1
	if mT != 0 {
		mR = mT
		dC = dC + 36
		goto bY
	}
	hh = 0
bZ:
	dD = bL + 784
	mU = bM
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wf = *(*int32)(unsafe.Add(a, uint32(dD+32)))
	mV = 17
	if wf&mV == mV {
		hi = dD
		goto b1
	}
	mW = mU - 1
	if mW != 0 {
		dD = dD + 36
		mU = mW
		goto b0
	}
	hi = 0
b1:
	dE = bL + 784
	mX = bM
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wg = *(*int32)(unsafe.Add(a, uint32(dE+32)))
	mY = 65
	if wg&mY == mY {
		aI = hi
		aJ = hh
		aK = hg
		aL = dE
		goto U
	}
	mZ = mX - 1
	if mZ != 0 {
		dE = dE + 36
		mX = mZ
		goto b2
	}
	aI = hi
	aJ = hh
	aK = hg
	aL = 0
U:
	if kE != 0 {
		aw = mM
		goto C
	}
	hj = 0
	if base.B2i32(aI == hj)|base.B2i32(aL == hj) == hj {
		goto b3
	}
	hk = 0
	if base.B2i32(aK == hk)|base.B2i32(aJ == hk) == hk {
		goto b4
	}
	zq = int64(*(*int32)(unsafe.Add(a, uint32(l3)+12)))
	wn = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	wo = base.I32_div_u_s(wn<<2, int32(10))
	uS = zq * base.I64_extend_i32_u(wo)
	aw = base.I32_wrap_i64(int64(uint64(uS+uS>>63+32768) >> 16))
C:
	m0 = 0
	if base.B2i32(aK == m0)|base.B2i32(aJ == m0) != 0 {
		goto s
	}
	if kD != 0 {
		goto D
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	wp = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	wq = base.I32_div_s(m1-wp, int32(7))
	hl = *(*int32)(unsafe.Add(a, uint32(l1)+1420))
	if hl == 0 {
		goto D
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+1412))
	if m2 == 0 {
		goto D
	}
	dF = hl
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wr = *(*int32)(unsafe.Add(a, uint32(dF+8)))
	if m1+wq+16 < wr {
		goto b6
	}
b7:
	m4 = dF + 44
	if uint32(m4) < uint32(hl+m2*44) {
		dF = m4
		goto b5
	}
D:
	if kF != 0 {
		goto s
	}
	wu = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	wv = base.I32_div_s(wu-m5, int32(-7))
	hm = *(*int32)(unsafe.Add(a, uint32(l1)+1420))
	if hm == 0 {
		goto s
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l1)+1412))
	if m6 == 0 {
		goto s
	}
	dG = hm
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ww = *(*int32)(unsafe.Add(a, uint32(dG+8)))
	if ww < m5+wv-16 {
		goto b9
	}
ca:
	m8 = dG + 44
	if uint32(m8) < uint32(hm+m6*44) {
		dG = m8
		goto b8
	}
s:
	m9 = 0
	if base.B2i32(aI == m9)|base.B2i32(aL == m9) != 0 {
		ac = aw
		goto o
	}
	if kC != 0 {
		goto E
	}
	na = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	wz = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	wA = base.I32_div_s(na-wz, int32(7))
	hn = *(*int32)(unsafe.Add(a, uint32(l1)+1420))
	if hn == 0 {
		goto E
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l1)+1412))
	if nb == 0 {
		goto E
	}
	dH = hn
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wB = *(*int32)(unsafe.Add(a, uint32(dH+8)))
	if na+wA+16 < wB {
		goto cc
	}
cd:
	nd = dH + 44
	if uint32(nd) < uint32(hn+nb*44) {
		dH = nd
		goto cb
	}
E:
	if kB != 0 {
		ac = aw
		goto o
	}
	wE = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	ne = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	wF = base.I32_div_s(wE-ne, int32(-7))
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+1420))
	if ho == 0 {
		ac = aw
		goto o
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l1)+1412))
	if nf == 0 {
		ac = aw
		goto o
	}
	dI = ho
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wG = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	if wG < ne+wF-16 {
		goto cf
	}
cg:
	nh = dI + 44
	if uint32(nh) < uint32(ho+nf*44) {
		dI = nh
		goto ce
	}
	ac = aw
o:
	if mN != 0 {
		fG = mN
		goto z
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+8))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(wK+l0<<1)+1)))
	if wL&64 != 0 {
		bN = ac
		goto q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+1420))
	if hp == 0 {
		bN = ac
		goto q
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l1)+1412))
	if ni == 0 {
		bN = ac
		goto q
	}
	kr = int64(*(*int32)(unsafe.Add(a, uint32(l3)+564)))
	aM = hp
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+12)))
	if hq&16 != 0 {
		goto t
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l3)+780))
	if nj == 0 {
		goto t
	}
	nk = 32
	wM = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	wN = base.I32_div_u_s(wM, int32(40))
	uT = base.I64_extend_i32_u(wN) * kr
	nl = base.I32_wrap_i64(int64(uint64(uT+uT>>63+32768) >> 16))
	if nk <= nl {
		goto ci
	}
	nm = nl
cj:
	nn = 0
	a6 = l3 + 784
	ax = nm
	no = nj
	dJ = nn
	dK = nn
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(a6+32)))
	if hr&1 == 0 {
		ay = ax
		R = dJ
		ad = dK
		goto l
	}
	np = 0
	nq = base.B2i32(hr&6 != np)
	hs = int32(uint32(hr)>>3) & 1
	if hs == np {
		goto cl
	}
cm:
	ht = int32(*(*int16)(unsafe.Add(a, uint32(aM))))
	nr = *(*int32)(unsafe.Add(a, uint32(a6)))
	ns = ht - nr
	nt = ns >> 31
	uU = base.I64_extend_i32_u(ns^nt-nt) * kr
	a7 = base.I32_wrap_i64(int64(uint64(uU+uU>>63+32768) >> 16))
	if ax < a7 {
		goto cn
	}
	aN = a7
co:
	wQ = base.B2i32(a7 < ax)
	if a7 < ax {
		goto cp
	}
	a8 = dJ
cq:
	if a7 < ax {
		goto cr
	}
	a9 = dK
cs:
	if hs != 0 {
		goto ct
	}
	if base.B2i32(nr <= ht)^nq != 0 {
		goto cu
	}
	if hq&1 == 0 {
		goto cv
	}
	if a7 == 0 {
		goto cw
	}
	nu = a6 + 12
	wR = *(*int32)(unsafe.Add(a, uint32(nu)))
	nv = ht - wR
	nw = nv >> 31
	uV = base.I64_extend_i32_u(nv^nw-nw) * kr
	nx = base.I32_wrap_i64(int64(uint64(uV+uV>>63+32768) >> 16))
	if aN <= nx {
		ay = aN
		R = a8
		ad = a9
		goto l
	}
	ay = nx
	R = nu
	ad = 0
l:
	ny = no - 1
	if ny != 0 {
		a6 = a6 + 36
		ax = ay
		no = ny
		dJ = R
		dK = ad
		goto ck
	}
	if R == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = R
	if ad&255 == 0 {
		goto t
	}
	wS = hq | 8
	*(*uint8)(unsafe.Add(a, uint32(aM)+12)) = uint8(wS)
t:
	nz = aM + 44
	if uint32(nz) < uint32(hp+ni*44) {
		aM = nz
		goto ch
	}
	bN = ac
q:
	z = l0
	c = l1
	A = l2
	B = l3
	ba = 1
	i = 0
	u = bN
	C = l1 + 52
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+2748))
	hu = ba & 1
	if hu != 0 {
		goto cx
	}
	if nA&2 != 0 {
		kn = c
		ko = A
		goto cy
	}
cz:
	dL = 0
	dM = C + i*1348
	j = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if j != 0 {
		goto cA
	}
	ae = dL
cB:
	nB = 1
	if ba&nB != 0 {
		bW = nB
		dU = dL
		goto W
	}
	wU = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	wV = *(*int32)(unsafe.Add(a, uint32(wU)))
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+8))
	wX = *(*int32)(unsafe.Add(a, uint32(wW<<2)+uint32(_consts[1])))
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(wX)+12)))
	nC = base.B2i32(wY == 0)
	if uint32(ae) <= uint32(j) {
		bW = nC
		dU = dL
		goto W
	}
	S = j
	bb = dL
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = S + 12
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if dN&4 != 0 {
		bV = bb
		goto F
	}
	hv = S + 20
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	nD = 0
	t = *(*int32)(unsafe.Add(a, uint32(S+24)))
	if base.B2i32(hw == nD)|base.B2i32(t == nD) != 0 {
		bP = hw
		goto X
	}
	nE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if nE == 0 {
		goto Y
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	if nF&8 != 0 {
		goto cD
	}
	if dN&8 == 0 {
		goto Y
	}
	w1 = dN & 243
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(w1)
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(hv))) = nG
	bP = nG
X:
	if bP|base.B2i32(t == 0) != 0 {
		goto cE
	}
	nH = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if nH == 0 {
		bV = bb
		goto F
	}
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = nI
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	nJ = w2 | 4
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(nJ)
	nR = t
	nS = nJ
	bQ = S
	hx = nI
cF:
	w5 = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	aO = w5 - nT
	dO = hx - nT
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+12)))
	nV = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if nV&4 == 0 {
		hH = aO
		goto Z
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	bR = hy + 564
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+212)))
	if w6 != 0 {
		hH = aO
		goto Z
	}
	nW = aO >> 31
	k = aO ^ nW - nW
	if nV&2 != 0 {
		goto cG
	}
	if base.B2i32(nU&2 == 0)|base.B2i32(192 <= uint32(k)) != 0 {
		goto cH
	}
	T = k
f:
	ov = 0
	if aO < ov {
		goto cI
	}
	ow = T
cJ:
	hH = ow
Z:
	xd = nU | 4
	*(*uint8)(unsafe.Add(a, uint32(bQ)+12)) = uint8(xd)
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = hH + hx
aa:
	if bb != 0 {
		goto cK
	}
	ox = S
cL:
	bV = ox
F:
	oy = S + 44
	if uint32(oy) < uint32(ae) {
		S = oy
		bb = bV
		goto cC
	}
	bW = nC
	dU = bV
W:
	oz = 0
	oA = base.B2i32(uint32(ae) <= uint32(j))
	if oA == oz {
		goto cM
	}
	r4 = oz
	il = dU
cN:
	if hu == 0 {
		goto u
	}
	im = ae - j
	if im == 264 {
		goto cO
	}
	if im != 528 {
		goto u
	}
	r5 = 220
	r6 = 396
	in = j + 44
cP:
	r7 = r5 + j
	xZ = *(*int32)(unsafe.Add(a, uint32(r7)+4))
	x0 = *(*int32)(unsafe.Add(a, uint32(in)+4))
	bg = r6 + j
	x1 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	r8 = xZ<<1 - (x0 + x1)
	r9 = r8 >> 31
	if 7 < uint32(r8^r9-r9) {
		goto u
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	x3 = *(*int32)(unsafe.Add(a, uint32(r7)+8))
	x4 = *(*int32)(unsafe.Add(a, uint32(in)+8))
	sa = x3<<1 - x4
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = sa
	io = x2 - sa
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+24))
	if bh != 0 {
		goto cQ
	}
cR:
	if im == 528 {
		goto cS
	}
cT:
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+12)))
	x9 = x8 | 4
	*(*uint8)(unsafe.Add(a, uint32(bg)+12)) = uint8(x9)
	if bh == 0 {
		goto u
	}
	ya = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+12)))
	yb = ya | 4
	*(*uint8)(unsafe.Add(a, uint32(bh)+12)) = uint8(yb)
u:
	ip = 0
	if oA|base.B2i32(r4|base.B2i32(il == ip) == ip) == ip {
		goto cU
	}
cV:
	eK = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	if eK == 0 {
		goto v
	}
	iM = *(*int32)(unsafe.Add(a, uint32(dM)))
	sC = eK + iM*44
	if hu == 0 {
		goto cW
	}
	if iM == 0 {
		goto v
	}
	cp = eK
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sG = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if sG != 0 {
		goto cY
	}
cZ:
	sI = cp + 44
	if uint32(sI) < uint32(sC) {
		cp = sI
		goto cX
	}
v:
	m.StepsLeft = b - 1
	Fn15044(m, c, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn15045(m, c, i)
	a = m.M
	b = m.StepsLeft
	sJ = 1
	if ba&sJ != 0 {
		ba = 0
		i = sJ
		goto V
	}
	yN = *(*int32)(unsafe.Add(a, uint32(B)+40))
	m.StepsLeft = b - 1
	sK = Fn14927(m, z, yN)
	a = m.M
	b = m.StepsLeft
	yO = m.ExcPending
	if yO != 0 {
		goto n
	}
	if sK == 0 {
		goto c0
	}
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	iN = 0
	iO = 934
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = int32(uint32(iN+iO) >> 1)
	sM = iP << 3
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[0])))
	if uint32(sN) < uint32(sL) {
		goto c2
	}
	if uint32(sN) <= uint32(sL) {
		goto c3
	}
	iQ = iN
	iR = iP - 1
c4:
	if uint32(iQ) <= uint32(iR) {
		iN = iQ
		iO = iR
		goto c1
	}
c0:
	eM = 0
	cr = eM
	bi = eM
	iS = eM
	aT = eM
c5:
	if cr|iS != 0 {
		goto c6
	}
c7:
	if aT == 0 {
		goto ab
	}
	sR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if sR < 3 {
		goto ab
	}
	sS = sR
c8:
	yP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	yR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	iT = 0
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = -2147483648
	iV = 2147483647
	iW = iT << 2
	cs = *(*int32)(unsafe.Add(a, uint32(yR+iW)))
	if cs == 0 {
		i2 = iU
		i3 = iV
		goto ac
	}
	yS = *(*int32)(unsafe.Add(a, uint32(cs)+32))
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+32))
	if yT == cs {
		i2 = iU
		i3 = iV
		goto ac
	}
	iX = cs
	iY = iU
	iZ = iV
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = *(*int32)(unsafe.Add(a, uint32(iX)+20))
	if iY < eN {
		goto db
	}
	i0 = iY
dc:
	if eN < iZ {
		goto dd
	}
	i1 = iZ
de:
	sT = *(*int32)(unsafe.Add(a, uint32(iX)+32))
	if sT != cs {
		iX = sT
		iY = i0
		iZ = i1
		goto da
	}
	i2 = i0
	i3 = i1
ac:
	*(*int32)(unsafe.Add(a, uint32(yQ+iW))) = i3
	*(*int32)(unsafe.Add(a, uint32(iW+yP))) = i2
	sU = iT + 1
	if sU != sS {
		iT = sU
		goto c9
	}
ab:
	if cr != 0 {
		goto df
	}
dg:
	if aT == 0 {
		goto w
	}
	sV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 2 < sV {
		ap = sV
		goto ad
	}
w:
	if iS == 0 {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bp < 2 {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	ud = 0
	fp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fr = 2147483647
	fs = ud
	jZ = -2147483648
	ft = fq
	fu = fp
	ue = ud
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ft)))
	uf = *(*int32)(unsafe.Add(a, uint32(fu)))
	if base.B2i32(fr <= j0)&(base.B2i32(fr != j0)|base.B2i32(jZ <= uf)) == 0 {
		goto di
	}
	fv = fr
	j1 = jZ
	ug = ue
dj:
	uh = 4
	j2 = *(*int32)(unsafe.Add(a, uint32(ft+uh)))
	ui = *(*int32)(unsafe.Add(a, uint32(fu+uh)))
	if base.B2i32(fv <= j2)&(base.B2i32(fv != j2)|base.B2i32(j1 <= ui)) == 0 {
		goto dk
	}
	fw = fv
	j3 = j1
	cE = ug
dl:
	uj = 8
	uk = fu + uj
	ul = ft + uj
	j4 = fs + 2
	if bp&2147483646 != j4 {
		fr = fw
		fs = j4
		jZ = j3
		ft = ul
		fu = uk
		ue = cE
		goto dh
	}
	if bp&1 == 0 {
		bq = cE
		goto G
	}
	um = *(*int32)(unsafe.Add(a, uint32(ul)))
	if fw <= um {
		goto dm
	}
dn:
	bq = j4
G:
	un = *(*int32)(unsafe.Add(a, uint32(c)+40))
	uo = 2147483647
	up = -2147483648
	j5 = uo
	j6 = up
	j7 = up
	fx = 0
	j8 = uo
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = *(*int32)(unsafe.Add(a, uint32(un+fx<<2)))
	zf = *(*int32)(unsafe.Add(a, uint32(fy)+32))
	zg = *(*int32)(unsafe.Add(a, uint32(zf)+32))
	if zg != fy {
		goto dp
	}
	cF = j5
	cG = j6
	cH = j7
	cI = j8
dq:
	uv = fx + 1
	if uv != bp {
		j5 = cF
		j6 = cG
		j7 = cH
		fx = uv
		j8 = cI
		goto do
	}
	if base.B2i32(base.B2i32(cF <= cH)&base.B2i32(cH <= cG)|base.B2i32(cF <= cI)&base.B2i32(cI <= cG) == 0)&(base.B2i32(cF < cI)|base.B2i32(cH < cG)) != 0 {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	uw = bq << 2
	cJ = *(*int32)(unsafe.Add(a, uint32(fp+uw)))
	zh = *(*int32)(unsafe.Add(a, uint32(uw+fq)))
	cK = cJ - zh
	if u < cK {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	ke = 0
	kf = fq
	br = 64
	kg = fp
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ke != bq {
		goto ds
	}
	fD = br
dt:
	uA = 4
	uB = ke + 1
	if bp != uB {
		ke = uB
		kf = kf + uA
		br = fD
		kg = kg + uA
		goto dr
	}
	uC = 0
	zk = base.I32_div_s((cK+32)&-64-cK, int32(2))
	ki = 64 - fD
	if (cJ-ki)&63|(base.B2i32(bi&160 == uC)|base.B2i32(191 < cK)) != 0 {
		goto du
	}
	uD = zk
dv:
	if bi&32 != 0 {
		goto dw
	}
	uE = 0
dx:
	kj = uE + ki
	uF = -2
	if base.B2i32(kj == 0)|base.B2i32(kj < uF)|base.B2i32(fD < uF)&base.B2i32(67 <= kj) != 0 {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	zl = base.I32_div_s(cK, int32(8))
	kk = 0
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = kk << 2
	zm = *(*int32)(unsafe.Add(a, uint32(fq+kl)))
	uG = *(*int32)(unsafe.Add(a, uint32(kl+fp)))
	if base.B2i32(uG <= zm)|base.B2i32(zl+cJ <= uG) != 0 {
		goto ae
	}
	km = *(*int32)(unsafe.Add(a, uint32(kl+un)))
	if km == 0 {
		goto ae
	}
	fE = km
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zn = *(*int32)(unsafe.Add(a, uint32(fE)+20))
	*(*int32)(unsafe.Add(a, uint32(fE)+20)) = zn - ki
	uH = *(*int32)(unsafe.Add(a, uint32(fE)+32))
	if uH != km {
		fE = uH
		goto dz
	}
ae:
	uI = kk + 1
	if uI != bp {
		kk = uI
		goto dy
	}
	ar = z
	aa = c
	ab = A
	as = B
	at = u
	au = C
g:
	uJ = 1
	if ba&uJ != 0 {
		z = ar
		c = aa
		A = ab
		B = as
		ba = 0
		i = uJ
		u = at
		C = au
		goto V
	}
	kn = aa
	ko = ab
cy:
	uK = *(*int32)(unsafe.Add(a, uint32(kn)+24))
	if uK <= 0 {
		goto dA
	}
	uL = *(*int32)(unsafe.Add(a, uint32(kn)+28))
	zo = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	zp = *(*int32)(unsafe.Add(a, uint32(ko)+8))
	fF = uL
	kp = zo
	kq = zp
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zs = *(*int64)(unsafe.Add(a, uint32(fF+16)))
	*(*int64)(unsafe.Add(a, uint32(kp))) = zs
	uM = 0
	uN = 2
	uO = int32(*(*uint16)(unsafe.Add(a, uint32(fF))))
	if uO&uN != 0 {
		goto dC
	}
	uP = 1
dD:
	if uO&1 != 0 {
		goto dE
	}
	uQ = uP
dF:
	*(*uint8)(unsafe.Add(a, uint32(kq))) = uint8(uQ)
	uR = fF + 40
	if uint32(uR) < uint32(uL+uK*40) {
		fF = uR
		kp = kp + 8
		kq = kq + 1
		goto dB
	}
	fG = uM
z:
	m.StepsLeft = b
	return fG
n:
	m.StepsLeft = b
	return 0
aT:
	kv = kt
	goto aU
aY:
	av = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[2])))
	cL = 0
	fN = int32(uint32(av&64) >> 6)
	kB = base.B2i32(av&2048 == cL)
	fO = int32(uint32(av&32) >> 5)
	kC = base.B2i32(av&1024 == cL)
	kD = base.B2i32(av&256 == cL)
	kE = int32(uint32(av&4096) >> 12)
	kF = base.B2i32(av&512 == cL)
	kG = bs
	fP = int32(uint32(av&16) >> 4)
	goto a0
aX:
	fL = fK + 1
	fM = fJ
	goto aZ
a3:
	fX = cM
	goto a4
a5:
	fY = cM
	goto a6
a7:
	kL = 0
	f8 = -2147483648
	f9 = kL
	kT = 2147483647
	ga = kL
	goto bd
a9:
	cS = f2
	f3 = kO
	kP = cP
	goto ba
bb:
	f5 = f4
	f6 = kR
	cT = cP + 1
	goto bc
be:
	if f8 != kV {
		aY = ga
		goto A
	}
	vc = *(*int32)(unsafe.Add(a, uint32(kU+bv)))
	if vc <= kT {
		aY = ga
		goto A
	}
	goto bf
bg:
	kW = 0
	k6 = -2147483648
	cY = kW
	cZ = kW
	goto bq
bi:
	k0 = bw - 1
	goto bj
bk:
	k1 = kZ
	goto bl
bm:
	k3 = bw
	goto bn
bo:
	k4 = k2
	goto bp
br:
	k8 = cZ
	goto bs
bt:
	gl = 0
	goto T
S:
	if F <= lf {
		G = w
		H = E
		goto e
	}
	vq = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if F <= vq {
		G = w
		H = E
		goto e
	}
	bA = c0 - F
	goto bx
by:
	lg = bA
	goto bz
bA:
	lh = lg
	goto bB
bC:
	gj = 0
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = gj << 2
	lj = *(*int32)(unsafe.Add(a, uint32(la+gk)))
	if lj < aG {
		goto af
	}
	vr = *(*int32)(unsafe.Add(a, uint32(gk+k9)))
	if vr <= lj {
		goto af
	}
	lk = *(*int32)(unsafe.Add(a, uint32(gk+lb)))
	ll = lk
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ll)+32))
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	if lm&3 != 0 {
		goto dI
	}
	ln = 72
dJ:
	vs = ln | lm
	*(*uint16)(unsafe.Add(a, uint32(c4))) = uint16(vs)
	if c4 != lk {
		ll = c4
		goto dH
	}
af:
	lo = gj + 1
	if lo != li {
		gj = lo
		goto dG
	}
	goto bD
dI:
	ln = 64
	goto dJ
bE:
	c5 = G - -64
	goto bF
bG:
	gl = 0
	goto T
bJ:
	gq = c7
	goto bK
bL:
	bC = c7
	goto bM
bN:
	vv = base.I32_div_s((gr+32)&-64-gr, int32(2))
	gs = vv + lt
	goto bO
bS:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if da <= 0 {
		goto dK
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	lB = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if da == 1 {
		goto dL
	}
	lD = 0
	db = -2147483648
	dc = lD
	gw = 2147483647
	dd = lA
	de = lB
	lE = lD
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = *(*int32)(unsafe.Add(a, uint32(dd)))
	lF = *(*int32)(unsafe.Add(a, uint32(de)))
	if base.B2i32(gx <= db)&(base.B2i32(db != gx)|base.B2i32(lF <= gw)) == 0 {
		goto dN
	}
	df = db
	gy = gw
	lG = lE
dO:
	lH = 4
	gz = *(*int32)(unsafe.Add(a, uint32(dd+lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(de+lH)))
	if base.B2i32(gz <= df)&(base.B2i32(df != gz)|base.B2i32(lI <= gy)) == 0 {
		goto dP
	}
	gA = df
	gB = gy
	dg = lG
dQ:
	lJ = 8
	gC = dc + 2
	if da&2147483646 != gC {
		db = gA
		dc = gC
		gw = gB
		dd = dd + lJ
		de = de + lJ
		lE = dg
		goto dM
	}
	if da&1 == 0 {
		a1 = dg
		goto x
	}
	gD = gA
	gE = gC
	lK = gB
	gF = dg
dR:
	lL = gE << 2
	lM = *(*int32)(unsafe.Add(a, uint32(lA+lL)))
	if lM <= gD {
		goto dS
	}
dT:
	a1 = gE
x:
	lN = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	gG = a1 << 2
	dh = *(*int32)(unsafe.Add(a, uint32(lN+gG)))
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aH = *(*int32)(unsafe.Add(a, uint32(lO+gG)))
	if dh == aH {
		goto ag
	}
	gH = dh - aH
	vC = base.I32_div_s(gH, int32(8))
	lP = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	di = *(*int32)(unsafe.Add(a, uint32(lP+gG)))
	lQ = di
	x = 2147483647
	I = 0
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(lQ)+32))
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if vD&3 != 0 {
		K = x
		L = I
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	J = *(*int32)(unsafe.Add(a, uint32(gI)+20))
	vE = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if base.B2i32(J != vE)|base.B2i32(J == dh)|base.B2i32(J == aH) != 0 {
		K = x
		L = I
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	vF = *(*int32)(unsafe.Add(a, uint32(gJ)+20))
	if vF != J {
		K = x
		L = I
		goto h
	}
	vG = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if vG&3 == 0 {
		K = x
		L = I
		goto h
	}
	vH = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	if vH&3 == 0 {
		K = x
		L = I
		goto h
	}
	lR = gI
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(lR)+36))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if vI&3 != 0 {
		lR = dj
		goto dV
	}
	lS = gJ
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(lS)+32))
	vJ = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if vJ&3 != 0 {
		lS = gK
		goto dW
	}
	lT = *(*int32)(unsafe.Add(a, uint32(gK)+20))
	if lT <= J {
		goto ah
	}
	vK = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if vK <= J {
		goto ah
	}
	bD = J - aH
dX:
	if bD < vC {
		K = x
		L = I
		goto h
	}
	if bD < x {
		goto dY
	}
	lU = x
dZ:
	if I != 0 {
		goto d0
	}
	lV = bD
d1:
	K = lV
	L = 1
h:
	if a2 != di {
		lQ = a2
		x = K
		I = L
		goto dU
	}
	lW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < lW {
		goto d2
	}
d3:
	if L != 0 {
		goto d4
	}
	gN = 64
d5:
	if gN <= gH {
		goto ag
	}
	l7 = di
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l7)+32))
	vO = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	vP = base.I32_div_s((vO-aH)*gN, gH)
	*(*int32)(unsafe.Add(a, uint32(dl)+20)) = vP + aH
	if dl != di {
		l7 = dl
		goto d6
	}
ag:
	vQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(vQ+a1<<2)))
	l8 = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	l9 = bE
	gO = l8
	gP = l8
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l9)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(gQ)+20))
	if gP < dm {
		goto d8
	}
	gR = gP
d9:
	if dm < gO {
		goto ea
	}
	bF = gO
eb:
	if gQ != bE {
		l9 = gQ
		gO = bF
		gP = gR
		goto d7
	}
	ma = (bF+32)&-64 - bF
	gS = gR - bF
	if gS <= 191 {
		goto ec
	}
	mb = ma
ed:
	dn = bE
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vS = *(*int32)(unsafe.Add(a, uint32(dn)+20))
	*(*int32)(unsafe.Add(a, uint32(dn)+20)) = vS + mb
	mc = *(*int32)(unsafe.Add(a, uint32(dn)+32))
	if mc != bE {
		dn = mc
		goto ee
	}
	goto bT
dK:
	a1 = 0
	goto x
dL:
	lC = 0
	gD = -2147483648
	gE = lC
	lK = 2147483647
	gF = lC
	goto dR
dN:
	df = gx
	gy = lF
	lG = dc
	goto dO
dP:
	gA = gz
	gB = lI
	dg = dc + 1
	goto dQ
dS:
	if gD != lM {
		a1 = gF
		goto x
	}
	vB = *(*int32)(unsafe.Add(a, uint32(lL+lB)))
	if vB <= lK {
		a1 = gF
		goto x
	}
	goto dT
ah:
	if J <= lT {
		K = x
		L = I
		goto h
	}
	vL = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if J <= vL {
		K = x
		L = I
		goto h
	}
	bD = dh - J
	goto dX
dY:
	lU = bD
	goto dZ
d0:
	lV = lU
	goto d1
d2:
	gL = 0
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = gL << 2
	lX = *(*int32)(unsafe.Add(a, uint32(lO+gM)))
	if lX < aH {
		goto ai
	}
	vM = *(*int32)(unsafe.Add(a, uint32(gM+lN)))
	if vM <= lX {
		goto ai
	}
	lY = *(*int32)(unsafe.Add(a, uint32(gM+lP)))
	lZ = lY
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(lZ)+32))
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	if l4&3 != 0 {
		goto eh
	}
	l5 = 72
ei:
	vN = l5 | l4
	*(*uint16)(unsafe.Add(a, uint32(dk))) = uint16(vN)
	if dk != lY {
		lZ = dk
		goto eg
	}
ai:
	l6 = gL + 1
	if l6 != lW {
		gL = l6
		goto ef
	}
	goto d3
eh:
	l5 = 64
	goto ei
d4:
	gN = K - -64
	goto d5
d8:
	gR = dm
	goto d9
ea:
	bF = dm
	goto eb
ec:
	vR = base.I32_div_s((gS+32)&-64-gS, int32(2))
	mb = vR + ma
	goto ed
bU:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if do <= 0 {
		goto ej
	}
	md = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	me = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if do == 1 {
		goto ek
	}
	mg = 0
	dp = 2147483647
	dq = mg
	gT = -2147483648
	dr = md
	ds = me
	mh = mg
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ds)))
	mi = *(*int32)(unsafe.Add(a, uint32(dr)))
	if base.B2i32(dp <= gU)&(base.B2i32(dp != gU)|base.B2i32(gT <= mi)) == 0 {
		goto em
	}
	dt = dp
	gV = gT
	mj = mh
en:
	mk = 4
	gW = *(*int32)(unsafe.Add(a, uint32(ds+mk)))
	ml = *(*int32)(unsafe.Add(a, uint32(dr+mk)))
	if base.B2i32(dt <= gW)&(base.B2i32(dt != gW)|base.B2i32(gV <= ml)) == 0 {
		goto eo
	}
	gX = dt
	gY = gV
	du = mj
ep:
	mm = 8
	gZ = dq + 2
	if do&2147483646 != gZ {
		dp = gX
		dq = gZ
		gT = gY
		dr = dr + mm
		ds = ds + mm
		mh = du
		goto el
	}
	if do&1 == 0 {
		a3 = du
		goto y
	}
	g0 = gX
	g1 = gZ
	mn = gY
	g2 = du
eq:
	mo = g1 << 2
	mp = *(*int32)(unsafe.Add(a, uint32(me+mo)))
	if g0 <= mp {
		goto er
	}
es:
	a3 = g1
y:
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	g3 = a3 << 2
	a4 = *(*int32)(unsafe.Add(a, uint32(mq+g3)))
	mr = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(mr+g3)))
	if a4 == bG {
		goto aj
	}
	g4 = a4 - bG
	vU = base.I32_div_s(g4, int32(8))
	ms = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(ms+g3)))
	mt = dv
	y = 2147483647
	N = 0
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(mt)+32))
	vV = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if vV&3 != 0 {
		P = y
		Q = N
		goto i
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a5)+36))
	O = *(*int32)(unsafe.Add(a, uint32(g5)+20))
	vW = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if base.B2i32(O != vW)|base.B2i32(O == a4)|base.B2i32(O == bG) != 0 {
		P = y
		Q = N
		goto i
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	vX = *(*int32)(unsafe.Add(a, uint32(g6)+20))
	if vX != O {
		P = y
		Q = N
		goto i
	}
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	if vY&3 == 0 {
		P = y
		Q = N
		goto i
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(g6))))
	if vZ&3 == 0 {
		P = y
		Q = N
		goto i
	}
	mu = g5
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = *(*int32)(unsafe.Add(a, uint32(mu)+36))
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if v0&3 != 0 {
		mu = dw
		goto eu
	}
	mv = g6
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(mv)+32))
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if v1&3 != 0 {
		mv = g7
		goto ev
	}
	mw = *(*int32)(unsafe.Add(a, uint32(g7)+20))
	if mw <= O {
		goto ak
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	if v2 <= O {
		goto ak
	}
	bH = O - bG
ew:
	if bH < vU {
		P = y
		Q = N
		goto i
	}
	if bH < y {
		goto ex
	}
	mx = y
ey:
	if N != 0 {
		goto ez
	}
	my = bH
eA:
	P = my
	Q = 1
i:
	if a5 != dv {
		mt = a5
		y = P
		N = Q
		goto et
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 0 < mz {
		goto eB
	}
eC:
	if Q != 0 {
		goto eD
	}
	ha = 64
eE:
	if ha <= g4 {
		goto aj
	}
	mG = dv
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(mG)+32))
	v6 = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	v7 = base.I32_div_s((v6-a4)*ha, g4)
	*(*int32)(unsafe.Add(a, uint32(dy)+20)) = v7 + a4
	if dy != dv {
		mG = dy
		goto eF
	}
aj:
	v8 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bI = *(*int32)(unsafe.Add(a, uint32(v8+a3<<2)))
	mH = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	mI = bI
	hb = mH
	hc = mH
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(mI)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(hd)+20))
	if hb < dz {
		goto eH
	}
	bJ = hb
eI:
	if dz < hc {
		goto eJ
	}
	he = hc
eK:
	if hd != bI {
		mI = hd
		hb = bJ
		hc = he
		goto eG
	}
	mJ = (bJ+32)&-64 - bJ
	hf = bJ - he
	if hf <= 191 {
		goto eL
	}
	mK = mJ
eM:
	dA = bI
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wa = *(*int32)(unsafe.Add(a, uint32(dA)+20))
	*(*int32)(unsafe.Add(a, uint32(dA)+20)) = wa + mK
	mL = *(*int32)(unsafe.Add(a, uint32(dA)+32))
	if mL != bI {
		dA = mL
		goto eN
	}
	goto bV
ej:
	a3 = 0
	goto y
ek:
	mf = 0
	g0 = 2147483647
	g1 = mf
	mn = -2147483648
	g2 = mf
	goto eq
em:
	dt = gU
	gV = mi
	mj = dq
	goto en
eo:
	gX = gW
	gY = ml
	du = dq + 1
	goto ep
er:
	if g0 != mp {
		a3 = g2
		goto y
	}
	vT = *(*int32)(unsafe.Add(a, uint32(mo+md)))
	if mn <= vT {
		a3 = g2
		goto y
	}
	goto es
ak:
	if O <= mw {
		P = y
		Q = N
		goto i
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(dw)+20))
	if O <= v3 {
		P = y
		Q = N
		goto i
	}
	bH = a4 - O
	goto ew
ex:
	mx = bH
	goto ey
ez:
	my = mx
	goto eA
eB:
	g8 = 0
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = g8 << 2
	v4 = *(*int32)(unsafe.Add(a, uint32(mr+g9)))
	mA = *(*int32)(unsafe.Add(a, uint32(g9+mq)))
	if base.B2i32(mA <= v4)|base.B2i32(bG < mA) == 0 {
		goto eP
	}
eQ:
	mF = g8 + 1
	if mF != mz {
		g8 = mF
		goto eO
	}
	goto eC
eP:
	mB = *(*int32)(unsafe.Add(a, uint32(g9+ms)))
	mC = mB
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = *(*int32)(unsafe.Add(a, uint32(mC)+32))
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	if mD&3 != 0 {
		goto eS
	}
	mE = 72
eT:
	v5 = mE | mD
	*(*uint16)(unsafe.Add(a, uint32(dx))) = uint16(v5)
	if dx != mB {
		mC = dx
		goto eR
	}
	goto eQ
eS:
	mE = 64
	goto eT
eD:
	ha = P - -64
	goto eE
eH:
	bJ = dz
	goto eI
eJ:
	he = dz
	goto eK
eL:
	v9 = base.I32_div_s((hf+32)&-64-hf, int32(-2))
	mK = v9 + mJ
	goto eM
b3:
	wh = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	wi = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	wj = base.I32_div_s((wh-wi)<<1, int32(3))
	aw = wj
	goto C
b4:
	wk = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	wl = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	wm = base.I32_div_s(wk-wl, int32(2))
	aw = wm
	goto C
b6:
	m3 = dF + 12
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(m3))))
	wt = ws | 16
	*(*uint8)(unsafe.Add(a, uint32(m3))) = uint8(wt)
	goto b7
b9:
	m7 = dG + 12
	wx = int32(*(*uint8)(unsafe.Add(a, uint32(m7))))
	wy = wx | 16
	*(*uint8)(unsafe.Add(a, uint32(m7))) = uint8(wy)
	goto ca
cc:
	nc = dH + 12
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(nc))))
	wD = wC | 16
	*(*uint8)(unsafe.Add(a, uint32(nc))) = uint8(wD)
	goto cd
cf:
	ng = dI + 12
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(ng))))
	wI = wH | 16
	*(*uint8)(unsafe.Add(a, uint32(ng))) = uint8(wI)
	goto cg
ci:
	nm = nk
	goto cj
cl:
	wO = *(*int32)(unsafe.Add(a, uint32(l1)+1424))
	wP = int32(*(*int8)(unsafe.Add(a, uint32(aM)+13)))
	if nq^base.B2i32(wO == wP) == 0 {
		ay = ax
		R = dJ
		ad = dK
		goto l
	}
	goto cm
cn:
	aN = ax
	goto co
cp:
	a8 = a6
	goto cq
cr:
	a9 = hs
	goto cs
ct:
	ay = aN
	R = a8
	ad = a9
	goto l
cu:
	ay = aN
	R = a8
	ad = a9
	goto l
cv:
	ay = aN
	R = a8
	ad = a9
	goto l
cw:
	ay = aN
	R = a8
	ad = a9
	goto l
cx:
	if nA&1 == 0 {
		goto cz
	}
	ar = z
	aa = c
	ab = A
	as = B
	at = u
	au = C
	goto g
cA:
	wT = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	ae = j + wT*44
	goto cB
al:
	if nQ != 0 {
		goto aa
	}
	nR = S
	nS = nO
	bQ = t
	hx = nP
	goto cF
cE:
	if bP == 0 {
		bV = bb
		goto F
	}
	nM = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = nM
	w3 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	nN = w3 | 4
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(nN)
	if t == 0 {
		goto aa
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	nO = nN
	nP = nM
	nQ = w4
	goto al
Y:
	nK = dN | 4
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(nK)
	nL = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = nL
	nO = nK
	nP = nL
	nQ = nE
	goto al
cD:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 0
	wZ = nF & 247
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(wZ)
	w0 = *(*int32)(unsafe.Add(a, uint32(hv)))
	bP = w0
	goto X
cH:
	if uint32(k) < 80 {
		goto eU
	}
	ok = k
eV:
	ol = 56
	if uint32(k) <= uint32(ol) {
		goto eW
	}
	om = k
eX:
	if nS&255&1 != 0 {
		goto eY
	}
	af = om
eZ:
	w9 = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if w9 == 0 {
		T = af
		goto f
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	on = af - hC
	oo = on >> 31
	if uint32(on^oo-oo) <= 39 {
		goto e0
	}
	if uint32(af) <= 191 {
		goto e1
	}
	bc = 0
	if base.B2i32(base.B2i32(bc < aO)&base.B2i32(bc < dO) == bc)&base.B2i32(bc <= aO&dO) != 0 {
		hG = bc
		goto am
	}
	xa = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+88))
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(xb)+12)))
	if 10 <= uint32(hE) {
		goto e2
	}
	hF = dO
e3:
	ou = hF >> 31
	hG = hF ^ ou - ou
am:
	T = (af - hG + 32) & -64
	goto f
cG:
	dP = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if dP != 0 {
		goto e4
	}
	of = (k + 32) & 2147483584
	og = k
e5:
	if k < of|48 {
		goto e6
	}
	oh = k
e7:
	hB = oh
e8:
	oj = 64
	if hB < oj {
		T = oj
		goto f
	}
	T = (hB + 16) & 2147483584
	goto f
e9:
	if oe-48 < k {
		goto fa
	}
	oi = k
fb:
	hB = oi
	goto e8
an:
	oe = (bU + 32) & -64
	if k < bU {
		goto e9
	}
	of = oe
	og = bU
	goto e5
ao:
	oa = *(*int32)(unsafe.Add(a, uint32(bR+n7*12)+16))
	ob = k - oa
	oc = ob >> 31
	if uint32(ob^oc-oc) < uint32(n8) {
		goto fc
	}
	od = n9
fd:
	bU = od
	goto an
fe:
	dQ = hy + 592
	nX = 0
	bS = 98
	nY = k
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	n0 = k - nZ
	n1 = 31
	n2 = n0 >> (uint(n1) % 32)
	dR = n0 ^ n2 - n2
	n3 = *(*int32)(unsafe.Add(a, uint32(dQ-12)))
	n4 = k - n3
	n5 = n4 >> (uint(n1) % 32)
	dS = n4 ^ n5 - n5
	w7 = base.B2i32(uint32(dS) < uint32(bS))
	if uint32(dS) < uint32(bS) {
		goto fg
	}
	bT = bS
fh:
	w8 = base.B2i32(uint32(dR) < uint32(bT))
	if uint32(dR) < uint32(bT) {
		goto fi
	}
	hz = bT
fj:
	if uint32(dS) < uint32(bS) {
		goto fk
	}
	n6 = nY
fl:
	if uint32(dR) < uint32(bT) {
		goto fm
	}
	dT = n6
fn:
	hA = nX + 2
	if dP&-2 != hA {
		dQ = dQ + 24
		nX = hA
		bS = hz
		nY = dT
		goto ff
	}
	if dP&1 == 0 {
		bU = dT
		goto an
	}
	n7 = hA
	n8 = hz
	n9 = dT
	goto ao
e4:
	if dP != 1 {
		goto fe
	}
	n7 = 0
	n8 = 98
	n9 = k
	goto ao
fg:
	bT = dS
	goto fh
fi:
	hz = dR
	goto fj
fk:
	n6 = n3
	goto fl
fm:
	dT = nZ
	goto fn
fc:
	od = oa
	goto fd
e6:
	oh = og
	goto e7
fa:
	oi = bU
	goto fb
eU:
	ok = 64
	goto eV
eW:
	om = ol
	goto eX
eY:
	af = ok
	goto eZ
e0:
	op = 48
	if hC <= op {
		goto fo
	}
	oq = hC
fp:
	T = oq
	goto f
fo:
	oq = op
	goto fp
e1:
	hD = af & 63
	if uint32(hD) < 10 {
		T = af
		goto f
	}
	or = af & 192
	if uint32(hD) <= 31 {
		goto fq
	}
	os = 54
	if uint32(hD) < uint32(os) {
		goto fr
	}
	ot = af
fs:
	T = ot
	goto f
fq:
	T = or | 10
	goto f
fr:
	ot = or | os
	goto fs
e2:
	if 29 < uint32(hE) {
		hG = bc
		goto am
	}
	xc = base.I32_div_s(dO*((30-hE)&65535), int32(20))
	hF = xc
	goto e3
cI:
	ow = ov - T
	goto cJ
cK:
	ox = bb
	goto cL
cM:
	r = j
	ag = 0
	v = dU
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = r + 12
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if aP&4 != 0 {
		Y = ag
		Z = v
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if l == 0 {
		goto fu
	}
	xe = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if xe != 0 {
		goto fv
	}
	be = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if v == 0 {
		goto fw
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	xK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	xL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ak = xL - be
	eh = 0
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if ei&4 == eh {
		D = ak
		goto ap
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	ca = ia + i*516 + 48
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+212)))
	if xM != 0 {
		D = ak
		goto ap
	}
	qU = ak >> 31
	h = ak ^ qU - qU
	if i != 0 {
		goto fx
	}
	if ei&1 == 0 {
		goto aq
	}
fy:
	ej = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if ej != 0 {
		goto fz
	}
	rd = (h + 32) & 2147483584
	re = h
fA:
	if h < rd|48 {
		goto fB
	}
	rf = h
fC:
	X = rf
fD:
	if i != 0 {
		goto fE
	}
	if ei&8 != 0 {
		goto fF
	}
	if X <= 47 {
		goto fG
	}
	if uint32(X) <= 127 {
		goto fH
	}
	q = (X + 32) & 2147483584
a:
	rx = 0
	if ak < rx {
		goto fI
	}
	ry = q
fJ:
	D = ry
ap:
	if qT&4 != 0 {
		goto fK
	}
	rz = be - xJ + xK
	cf = rz + ak>>1
	if D <= 95 {
		goto fL
	}
	rL = rz + 32
	rM = -64
	rN = rL & rM
	rO = (rL+ak)&rM - D
	rP = int32(uint32(D) >> 1)
	rQ = rN + rP - cf
	rR = 31
	rS = rQ >> (uint(rR) % 32)
	rT = rO + (rP - cf)
	rU = rT >> (uint(rR) % 32)
	if uint32(rQ^rS-rS) < uint32(rT^rU-rU) {
		goto fM
	}
	ik = rO
fN:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ik
	rV = D + ik
fO:
	rW = rV
	rX = l
fP:
	rY = 4
	xV = aP | rY
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(xV)
	*(*int32)(unsafe.Add(a, uint32(rX)+8)) = rW
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	xX = xW | rY
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(xX)
	if uint32(r) <= uint32(j) {
		Y = ag
		Z = v
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(r-36)))
	rZ = r + 8
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if bW == 0 {
		goto fQ
	}
	if eo <= r0 {
		Y = ag
		Z = v
		goto j
	}
fR:
	xY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	r1 = xY - eo
	r2 = r1 >> 31
	if uint32(r1^r2-r2) < 17 {
		Y = ag
		Z = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(rZ))) = eo
	Y = ag
	Z = v
j:
	r3 = r + 44
	if uint32(r3) < uint32(ae) {
		r = r3
		ag = Y
		v = Z
		goto ft
	}
	r4 = base.B2i32(Y&255 != 0)
	il = Z
	goto cN
fu:
	Y = 1
	Z = v
	goto j
fv:
	oB = 4
	xf = *(*int32)(unsafe.Add(a, uint32(r+oB)))
	oC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = xf - oC
	oD = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dW = oD - oC
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if dX&oB == 0 {
		hQ = aQ
		goto ar
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	bX = hI + i*516 + 48
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+212)))
	if xh != 0 {
		hQ = aQ
		goto ar
	}
	oE = aQ >> 31
	e = aQ ^ oE - oE
	if i != 0 {
		goto fS
	}
	if dX&1 == 0 {
		goto as
	}
fT:
	dY = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if dY != 0 {
		goto fU
	}
	oX = (e + 32) & 2147483584
	oY = e
fV:
	if e < oX|48 {
		goto fW
	}
	oZ = e
fX:
	U = oZ
fY:
	if i != 0 {
		goto fZ
	}
	if dX&8 != 0 {
		goto f0
	}
	if U <= 47 {
		goto f1
	}
	if uint32(U) <= 127 {
		goto f2
	}
	n = (U + 32) & 2147483584
b:
	ph = 0
	if aQ < ph {
		goto f3
	}
	pi = n
f4:
	hQ = pi
ar:
	xo = aP | 4
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(xo)
	*(*int32)(unsafe.Add(a, uint32(r+8))) = hQ + oD
	Y = ag
	Z = v
	goto j
as:
	if uint32(e) < 80 {
		goto f5
	}
	o6 = e
f6:
	o7 = 56
	if uint32(e) <= uint32(o7) {
		goto f7
	}
	o8 = e
f8:
	if xg&1 != 0 {
		goto f9
	}
	ah = o8
ga:
	xk = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if xk == 0 {
		n = ah
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	o9 = ah - hL
	pa = o9 >> 31
	if uint32(o9^pa-pa) <= 39 {
		goto gb
	}
	if uint32(ah) <= 191 {
		goto gc
	}
	bd = 0
	if base.B2i32(base.B2i32(bd < aQ)&base.B2i32(bd < dW) == bd)&base.B2i32(bd <= aQ&dW) != 0 {
		hP = bd
		goto at
	}
	xl = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+88))
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(xm)+12)))
	if 10 <= uint32(hN) {
		goto gd
	}
	hO = dW
ge:
	pg = hO >> 31
	hP = hO ^ pg - pg
at:
	n = (ah - hP + 32) & -64
	goto b
fS:
	if dX&2 != 0 {
		goto fT
	}
	if base.B2i32(aP&2 == 0)|base.B2i32(192 <= uint32(e)) != 0 {
		goto as
	}
	n = e
	goto b
gf:
	if oW-48 < e {
		goto gg
	}
	o0 = e
gh:
	U = o0
	goto fY
au:
	oW = (b0 + 32) & -64
	if e < b0 {
		goto gf
	}
	oX = oW
	oY = b0
	goto fV
av:
	oS = *(*int32)(unsafe.Add(a, uint32(bX+oP*12)+16))
	oT = e - oS
	oU = oT >> 31
	if uint32(oT^oU-oU) < uint32(oQ) {
		goto gi
	}
	oV = oR
gj:
	b0 = oV
	goto au
gk:
	dZ = i*516 + hI + 76
	oF = 0
	bY = 98
	oG = e
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = *(*int32)(unsafe.Add(a, uint32(dZ)))
	oI = e - oH
	oJ = 31
	oK = oI >> (uint(oJ) % 32)
	d0 = oI ^ oK - oK
	oL = *(*int32)(unsafe.Add(a, uint32(dZ-12)))
	oM = e - oL
	oN = oM >> (uint(oJ) % 32)
	d1 = oM ^ oN - oN
	xi = base.B2i32(uint32(d1) < uint32(bY))
	if uint32(d1) < uint32(bY) {
		goto gm
	}
	bZ = bY
gn:
	xj = base.B2i32(uint32(d0) < uint32(bZ))
	if uint32(d0) < uint32(bZ) {
		goto gp
	}
	hJ = bZ
gq:
	if uint32(d1) < uint32(bY) {
		goto gr
	}
	oO = oG
gs:
	if uint32(d0) < uint32(bZ) {
		goto gt
	}
	d2 = oO
gu:
	hK = oF + 2
	if dY&-2 != hK {
		dZ = dZ + 24
		oF = hK
		bY = hJ
		oG = d2
		goto gl
	}
	if dY&1 == 0 {
		b0 = d2
		goto au
	}
	oP = hK
	oQ = hJ
	oR = d2
	goto av
fU:
	if dY != 1 {
		goto gk
	}
	oP = 0
	oQ = 98
	oR = e
	goto av
gm:
	bZ = d1
	goto gn
gp:
	hJ = d0
	goto gq
gr:
	oO = oL
	goto gs
gt:
	d2 = oH
	goto gu
gi:
	oV = oS
	goto gj
fW:
	oZ = oY
	goto fX
gg:
	o0 = b0
	goto gh
fZ:
	o1 = 64
	if U < o1 {
		n = o1
		goto b
	}
	n = (U + 16) & 2147483584
	goto b
f0:
	o2 = 64
	if U < o2 {
		n = o2
		goto b
	}
	n = (U + 32) & 2147483584
	goto b
f1:
	n = (U - -64) >> 1
	goto b
f2:
	o3 = (U + 22) & 192
	o4 = o3 - e
	o5 = o4 >> 31
	if uint32(o4^o5-o5) < 16 {
		n = o3
		goto b
	}
	if !(47 < uint32(e)) {
		n = int32(uint32(e)>>1) | 32
		goto b
	}
	n = e
	goto b
f5:
	o6 = 64
	goto f6
f7:
	o8 = o7
	goto f8
f9:
	ah = o6
	goto ga
gb:
	pb = 48
	if hL <= pb {
		goto gv
	}
	pc = hL
gw:
	n = pc
	goto b
gv:
	pc = pb
	goto gw
gc:
	hM = ah & 63
	if uint32(hM) < 10 {
		n = ah
		goto b
	}
	pd = ah & 192
	if uint32(hM) <= 31 {
		goto gx
	}
	pe = 54
	if uint32(hM) < uint32(pe) {
		goto gy
	}
	pf = ah
gz:
	n = pf
	goto b
gx:
	n = pd | 10
	goto b
gy:
	pf = pd | pe
	goto gz
gd:
	if 29 < uint32(hN) {
		hP = bd
		goto at
	}
	xn = base.I32_div_s(dW*((30-hN)&65535), int32(20))
	hO = xn
	goto ge
f3:
	pi = ph - n
	goto f4
fw:
	xp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	s = xp - be
	d3 = 0
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if d4&4 == d3 {
		az = s
		goto aw
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	b1 = hR + i*516 + 48
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+212)))
	if xr != 0 {
		az = s
		goto aw
	}
	pj = s >> 31
	f = s ^ pj - pj
	if i != 0 {
		goto gA
	}
	if d4&1 == 0 {
		goto ax
	}
gB:
	d5 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if d5 != 0 {
		goto gC
	}
	pC = (f + 32) & 2147483584
	pD = f
gD:
	if f < pC|48 {
		goto gE
	}
	pE = f
gF:
	V = pE
gG:
	if i != 0 {
		goto gH
	}
	if d4&8 != 0 {
		goto gI
	}
	if V <= 47 {
		goto gJ
	}
	if uint32(V) <= 127 {
		goto gK
	}
	o = (V + 32) & 2147483584
c:
	pW = 0
	if s < pW {
		goto gL
	}
	pX = o
gM:
	az = pX
aw:
	if az <= 95 {
		goto gN
	}
	qb = (be + 32) & -64
	*(*int32)(unsafe.Add(a, uint32(r+8))) = qb
	h0 = qb
gO:
	qc = 4
	qd = aP | qc
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(qd)
	ea = h0 - be
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+2752))
	if eb&qc == 0 {
		h9 = s
		goto ay
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	b6 = h1 + i*516 + 48
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+212)))
	if xC != 0 {
		h9 = s
		goto ay
	}
	qe = s >> 31
	g = s ^ qe - qe
	if i != 0 {
		goto gP
	}
	if eb&1 == 0 {
		goto az
	}
gQ:
	ec = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if ec != 0 {
		goto gR
	}
	qx = (g + 32) & 2147483584
	qy = g
gS:
	if g < qx|48 {
		goto gT
	}
	qz = g
gU:
	W = qz
gV:
	if i != 0 {
		goto gW
	}
	if eb&8 != 0 {
		goto gX
	}
	if W <= 47 {
		goto gY
	}
	if uint32(W) <= 127 {
		goto gZ
	}
	p = (W + 32) & 2147483584
d:
	qR = 0
	if s < qR {
		goto g0
	}
	qS = p
g1:
	h9 = qS
ay:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h9 + h0
	Y = ag
	Z = r
	goto j
ax:
	if uint32(f) < 80 {
		goto g2
	}
	pL = f
g3:
	pM = 56
	if uint32(f) <= uint32(pM) {
		goto g4
	}
	pN = f
g5:
	if aP&1 != 0 {
		goto g6
	}
	ai = pN
g7:
	xu = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if xu == 0 {
		o = ai
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	pO = ai - hU
	pP = pO >> 31
	if uint32(pO^pP-pP) <= 39 {
		goto g8
	}
	if uint32(ai) <= 191 {
		goto g9
	}
	b5 = 0
	if base.B2i32(base.B2i32(b5 < s)&0 == b5)&base.B2i32(b5 <= s&d3) != 0 {
		hY = b5
		goto aA
	}
	xv = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+88))
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(xw)+12)))
	if 10 <= uint32(hW) {
		goto ha
	}
	hX = d3
hb:
	pV = hX >> 31
	hY = hX ^ pV - pV
aA:
	o = (ai - hY + 32) & -64
	goto c
gA:
	if d4&2 != 0 {
		goto gB
	}
	if base.B2i32(xq&2 == 0)|base.B2i32(192 <= uint32(f)) != 0 {
		goto ax
	}
	o = f
	goto c
hc:
	if pB-48 < f {
		goto hd
	}
	pF = f
he:
	V = pF
	goto gG
aB:
	pB = (b4 + 32) & -64
	if f < b4 {
		goto hc
	}
	pC = pB
	pD = b4
	goto gD
aC:
	px = *(*int32)(unsafe.Add(a, uint32(b1+pu*12)+16))
	py = f - px
	pz = py >> 31
	if uint32(py^pz-pz) < uint32(pv) {
		goto hf
	}
	pA = pw
hg:
	b4 = pA
	goto aB
hh:
	d6 = i*516 + hR + 76
	pk = 0
	b2 = 98
	pl = f
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = *(*int32)(unsafe.Add(a, uint32(d6)))
	pn = f - pm
	po = 31
	pp = pn >> (uint(po) % 32)
	d7 = pn ^ pp - pp
	pq = *(*int32)(unsafe.Add(a, uint32(d6-12)))
	pr = f - pq
	ps = pr >> (uint(po) % 32)
	d8 = pr ^ ps - ps
	xs = base.B2i32(uint32(d8) < uint32(b2))
	if uint32(d8) < uint32(b2) {
		goto hj
	}
	b3 = b2
hk:
	xt = base.B2i32(uint32(d7) < uint32(b3))
	if uint32(d7) < uint32(b3) {
		goto hl
	}
	hS = b3
hm:
	if uint32(d8) < uint32(b2) {
		goto hn
	}
	pt = pl
ho:
	if uint32(d7) < uint32(b3) {
		goto hp
	}
	d9 = pt
hq:
	hT = pk + 2
	if d5&-2 != hT {
		d6 = d6 + 24
		pk = hT
		b2 = hS
		pl = d9
		goto hi
	}
	if d5&1 == 0 {
		b4 = d9
		goto aB
	}
	pu = hT
	pv = hS
	pw = d9
	goto aC
gC:
	if d5 != 1 {
		goto hh
	}
	pu = 0
	pv = 98
	pw = f
	goto aC
hj:
	b3 = d8
	goto hk
hl:
	hS = d7
	goto hm
hn:
	pt = pq
	goto ho
hp:
	d9 = pm
	goto hq
hf:
	pA = px
	goto hg
gE:
	pE = pD
	goto gF
hd:
	pF = b4
	goto he
gH:
	pG = 64
	if V < pG {
		o = pG
		goto c
	}
	o = (V + 16) & 2147483584
	goto c
gI:
	pH = 64
	if V < pH {
		o = pH
		goto c
	}
	o = (V + 32) & 2147483584
	goto c
gJ:
	o = (V - -64) >> 1
	goto c
gK:
	pI = (V + 22) & 192
	pJ = pI - f
	pK = pJ >> 31
	if uint32(pJ^pK-pK) < 16 {
		o = pI
		goto c
	}
	if !(47 < uint32(f)) {
		o = int32(uint32(f)>>1) | 32
		goto c
	}
	o = f
	goto c
g2:
	pL = 64
	goto g3
g4:
	pN = pM
	goto g5
g6:
	ai = pL
	goto g7
g8:
	pQ = 48
	if hU <= pQ {
		goto hr
	}
	pR = hU
hs:
	o = pR
	goto c
hr:
	pR = pQ
	goto hs
g9:
	hV = ai & 63
	if uint32(hV) < 10 {
		o = ai
		goto c
	}
	pS = ai & 192
	if uint32(hV) <= 31 {
		goto ht
	}
	pT = 54
	if uint32(hV) < uint32(pT) {
		goto hu
	}
	pU = ai
hv:
	o = pU
	goto c
ht:
	o = pS | 10
	goto c
hu:
	pU = pS | pT
	goto hv
ha:
	if 29 < uint32(hW) {
		hY = b5
		goto aA
	}
	xx = base.I32_div_s(d3*((30-hW)&65535), int32(20))
	hX = xx
	goto hb
gL:
	pX = pW - o
	goto gM
gN:
	pY = r + 8
	xy = base.I32_div_s(az, int32(-2))
	hZ = s>>1 + be
	pZ = (hZ + 32) & -64
	xz = base.B2i32(az < 65)
	if az < 65 {
		goto hw
	}
	p0 = -38
hx:
	p1 = pZ + p0
	if az < 65 {
		goto hy
	}
	p2 = 26
hz:
	p3 = pZ | p2
	p4 = hZ - p1
	p5 = 31
	p6 = p4 >> (uint(p5) % 32)
	p7 = hZ - p3
	p8 = p7 >> (uint(p5) % 32)
	if uint32(p4^p6-p6) < uint32(p7^p8-p8) {
		goto hA
	}
	p9 = p3
hB:
	qa = xy + p9
	*(*int32)(unsafe.Add(a, uint32(pY))) = qa
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az + qa
	xA = *(*int32)(unsafe.Add(a, uint32(pY)))
	h0 = xA
	goto gO
hw:
	p0 = -32
	goto hx
hy:
	p2 = 32
	goto hz
hA:
	p9 = p1
	goto hB
az:
	if uint32(g) < 80 {
		goto hC
	}
	qG = g
hD:
	qH = 56
	if uint32(g) <= uint32(qH) {
		goto hE
	}
	qI = g
hF:
	if qd&1 != 0 {
		goto hG
	}
	aj = qI
hH:
	xF = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if xF == 0 {
		p = aj
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	qJ = aj - h4
	qK = qJ >> 31
	if uint32(qJ^qK-qK) <= 39 {
		goto hI
	}
	if uint32(aj) <= 191 {
		goto hJ
	}
	bf = 0
	if base.B2i32(base.B2i32(bf < s)&base.B2i32(bf < ea) == bf)&base.B2i32(bf <= s&ea) != 0 {
		h8 = bf
		goto aD
	}
	xG = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+88))
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(xH)+12)))
	if 10 <= uint32(h6) {
		goto hK
	}
	h7 = ea
hL:
	qQ = h7 >> 31
	h8 = h7 ^ qQ - qQ
aD:
	p = (aj - h8 + 32) & -64
	goto d
gP:
	if eb&2 != 0 {
		goto gQ
	}
	if base.B2i32(xB&2 == 0)|base.B2i32(192 <= uint32(g)) != 0 {
		goto az
	}
	p = g
	goto d
hM:
	if qw-48 < g {
		goto hN
	}
	qA = g
hO:
	W = qA
	goto gV
aE:
	qw = (b9 + 32) & -64
	if g < b9 {
		goto hM
	}
	qx = qw
	qy = b9
	goto gS
aF:
	qs = *(*int32)(unsafe.Add(a, uint32(b6+qp*12)+16))
	qt = g - qs
	qu = qt >> 31
	if uint32(qt^qu-qu) < uint32(qq) {
		goto hP
	}
	qv = qr
hQ:
	b9 = qv
	goto aE
hR:
	ed = i*516 + h1 + 76
	qf = 0
	b7 = 98
	qg = g
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qh = *(*int32)(unsafe.Add(a, uint32(ed)))
	qi = g - qh
	qj = 31
	qk = qi >> (uint(qj) % 32)
	ee = qi ^ qk - qk
	ql = *(*int32)(unsafe.Add(a, uint32(ed-12)))
	qm = g - ql
	qn = qm >> (uint(qj) % 32)
	ef = qm ^ qn - qn
	xD = base.B2i32(uint32(ef) < uint32(b7))
	if uint32(ef) < uint32(b7) {
		goto hT
	}
	b8 = b7
hU:
	xE = base.B2i32(uint32(ee) < uint32(b8))
	if uint32(ee) < uint32(b8) {
		goto hV
	}
	h2 = b8
hW:
	if uint32(ef) < uint32(b7) {
		goto hX
	}
	qo = qg
hY:
	if uint32(ee) < uint32(b8) {
		goto hZ
	}
	eg = qo
h0:
	h3 = qf + 2
	if ec&-2 != h3 {
		ed = ed + 24
		qf = h3
		b7 = h2
		qg = eg
		goto hS
	}
	if ec&1 == 0 {
		b9 = eg
		goto aE
	}
	qp = h3
	qq = h2
	qr = eg
	goto aF
gR:
	if ec != 1 {
		goto hR
	}
	qp = 0
	qq = 98
	qr = g
	goto aF
hT:
	b8 = ef
	goto hU
hV:
	h2 = ee
	goto hW
hX:
	qo = ql
	goto hY
hZ:
	eg = qh
	goto h0
hP:
	qv = qs
	goto hQ
gT:
	qz = qy
	goto gU
hN:
	qA = b9
	goto hO
gW:
	qB = 64
	if W < qB {
		p = qB
		goto d
	}
	p = (W + 16) & 2147483584
	goto d
gX:
	qC = 64
	if W < qC {
		p = qC
		goto d
	}
	p = (W + 32) & 2147483584
	goto d
gY:
	p = (W - -64) >> 1
	goto d
gZ:
	qD = (W + 22) & 192
	qE = qD - g
	qF = qE >> 31
	if uint32(qE^qF-qF) < 16 {
		p = qD
		goto d
	}
	if !(47 < uint32(g)) {
		p = int32(uint32(g)>>1) | 32
		goto d
	}
	p = g
	goto d
hC:
	qG = 64
	goto hD
hE:
	qI = qH
	goto hF
hG:
	aj = qG
	goto hH
hI:
	qL = 48
	if h4 <= qL {
		goto h1
	}
	qM = h4
h2:
	p = qM
	goto d
h1:
	qM = qL
	goto h2
hJ:
	h5 = aj & 63
	if uint32(h5) < 10 {
		p = aj
		goto d
	}
	qN = aj & 192
	if uint32(h5) <= 31 {
		goto h3
	}
	qO = 54
	if uint32(h5) < uint32(qO) {
		goto h4
	}
	qP = aj
h5:
	p = qP
	goto d
h3:
	p = qN | 10
	goto d
h4:
	qP = qN | qO
	goto h5
hK:
	if 29 < uint32(h6) {
		h8 = bf
		goto aD
	}
	xI = base.I32_div_s(ea*((30-h6)&65535), int32(20))
	h7 = xI
	goto hL
g0:
	qS = qR - p
	goto g1
aq:
	if uint32(h) < 80 {
		goto h6
	}
	rm = h
h7:
	rn = 56
	if uint32(h) <= uint32(rn) {
		goto h8
	}
	ro = h
h9:
	if aP&1 != 0 {
		goto ia
	}
	al = ro
ib:
	xP = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if xP == 0 {
		q = al
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	rp = al - id
	rq = rp >> 31
	if uint32(rp^rq-rq) <= 39 {
		goto ic
	}
	if uint32(al) <= 191 {
		goto id
	}
	ce = 0
	if base.B2i32(base.B2i32(ce < ak)&0 == ce)&base.B2i32(ce <= ak&eh) != 0 {
		ii = ce
		goto aG
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+88))
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(xR)+12)))
	if 10 <= uint32(ig) {
		goto ie
	}
	ih = eh
ig:
	rw = ih >> 31
	ii = ih ^ rw - rw
aG:
	q = (al - ii + 32) & -64
	goto a
fx:
	if ei&2 != 0 {
		goto fy
	}
	if base.B2i32(qT&2 == 0)|base.B2i32(192 <= uint32(h)) != 0 {
		goto aq
	}
	q = h
	goto a
ih:
	if rc-48 < h {
		goto ii
	}
	rg = h
ij:
	X = rg
	goto fD
aH:
	rc = (cd + 32) & -64
	if h < cd {
		goto ih
	}
	rd = rc
	re = cd
	goto fA
aI:
	q8 = *(*int32)(unsafe.Add(a, uint32(ca+q5*12)+16))
	q9 = h - q8
	ra = q9 >> 31
	if uint32(q9^ra-ra) < uint32(q6) {
		goto ik
	}
	rb = q7
il:
	cd = rb
	goto aH
im:
	ek = i*516 + ia + 76
	qV = 0
	cb = 98
	qW = h
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qX = *(*int32)(unsafe.Add(a, uint32(ek)))
	qY = h - qX
	qZ = 31
	q0 = qY >> (uint(qZ) % 32)
	el = qY ^ q0 - q0
	q1 = *(*int32)(unsafe.Add(a, uint32(ek-12)))
	q2 = h - q1
	q3 = q2 >> (uint(qZ) % 32)
	em = q2 ^ q3 - q3
	xN = base.B2i32(uint32(em) < uint32(cb))
	if uint32(em) < uint32(cb) {
		goto io
	}
	cc = cb
ip:
	xO = base.B2i32(uint32(el) < uint32(cc))
	if uint32(el) < uint32(cc) {
		goto iq
	}
	ib = cc
ir:
	if uint32(em) < uint32(cb) {
		goto is
	}
	q4 = qW
it:
	if uint32(el) < uint32(cc) {
		goto iu
	}
	en = q4
iv:
	ic = qV + 2
	if ej&-2 != ic {
		ek = ek + 24
		qV = ic
		cb = ib
		qW = en
		goto in
	}
	if ej&1 == 0 {
		cd = en
		goto aH
	}
	q5 = ic
	q6 = ib
	q7 = en
	goto aI
fz:
	if ej != 1 {
		goto im
	}
	q5 = 0
	q6 = 98
	q7 = h
	goto aI
io:
	cc = em
	goto ip
iq:
	ib = el
	goto ir
is:
	q4 = q1
	goto it
iu:
	en = qX
	goto iv
ik:
	rb = q8
	goto il
fB:
	rf = re
	goto fC
ii:
	rg = cd
	goto ij
fE:
	rh = 64
	if X < rh {
		q = rh
		goto a
	}
	q = (X + 16) & 2147483584
	goto a
fF:
	ri = 64
	if X < ri {
		q = ri
		goto a
	}
	q = (X + 32) & 2147483584
	goto a
fG:
	q = (X - -64) >> 1
	goto a
fH:
	rj = (X + 22) & 192
	rk = rj - h
	rl = rk >> 31
	if uint32(rk^rl-rl) < 16 {
		q = rj
		goto a
	}
	if !(47 < uint32(h)) {
		q = int32(uint32(h)>>1) | 32
		goto a
	}
	q = h
	goto a
h6:
	rm = 64
	goto h7
h8:
	ro = rn
	goto h9
ia:
	al = rm
	goto ib
ic:
	rr = 48
	if id <= rr {
		goto iw
	}
	rs = id
ix:
	q = rs
	goto a
iw:
	rs = rr
	goto ix
id:
	ie = al & 63
	if uint32(ie) < 10 {
		q = al
		goto a
	}
	rt = al & 192
	if uint32(ie) <= 31 {
		goto iy
	}
	ru = 54
	if uint32(ie) < uint32(ru) {
		goto iz
	}
	rv = al
iA:
	q = rv
	goto a
iy:
	q = rt | 10
	goto a
iz:
	rv = rt | ru
	goto iA
ie:
	if 29 < uint32(ig) {
		ii = ce
		goto aG
	}
	xS = base.I32_div_s(eh*((30-ig)&65535), int32(20))
	ih = xS
	goto ig
fI:
	ry = rx - q
	goto fJ
fK:
	xT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	rW = xT - D
	rX = r
	goto fP
fL:
	rA = (cf + 32) & -64
	xU = base.B2i32(D < 65)
	if D < 65 {
		goto iB
	}
	rB = -38
iC:
	rC = rA + rB
	if D < 65 {
		goto iD
	}
	rD = 26
iE:
	rE = rA | rD
	rF = cf - rC
	rG = 31
	rH = rF >> (uint(rG) % 32)
	rI = cf - rE
	rJ = rI >> (uint(rG) % 32)
	if uint32(rF^rH-rH) < uint32(rI^rJ-rJ) {
		goto iF
	}
	ij = rE
iG:
	rK = base.I32_div_s(D, int32(2))
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ij - rK
	rV = rK + ij
	goto fO
iB:
	rB = -32
	goto iC
iD:
	rD = 32
	goto iE
iF:
	ij = rC
	goto iG
fM:
	ik = rN
	goto fN
fQ:
	if eo < r0 {
		goto fR
	}
	Y = ag
	Z = v
	goto j
cO:
	r5 = 88
	r6 = 176
	in = j
	goto cP
cQ:
	x5 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = x5 - io
	goto cR
cS:
	x6 = *(*int32)(unsafe.Add(a, uint32(j)+360))
	*(*int32)(unsafe.Add(a, uint32(j)+360)) = x6 - io
	x7 = *(*int32)(unsafe.Add(a, uint32(j)+492))
	*(*int32)(unsafe.Add(a, uint32(j)+492)) = x7 - io
	goto cT
cU:
	d = j
	iq = j - 44
	aA = il
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if ir&4 != 0 {
		ao = aA
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cg == 0 {
		goto H
	}
	sb = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ch = sb - sc
	sd = ch >> 31
	se = ch ^ sd - sd
	if 95 < uint32(se) {
		goto H
	}
	yc = base.B2i32(ch < 0)
	if ch < 0 {
		goto iI
	}
	ci = cg
iJ:
	sf = *(*int32)(unsafe.Add(a, uint32(ci)+36))
	yd = *(*int32)(unsafe.Add(a, uint32(sf)+36))
	ep = *(*int32)(unsafe.Add(a, uint32(yd)+28))
	ye = *(*int32)(unsafe.Add(a, uint32(sf)+40))
	eq = *(*int32)(unsafe.Add(a, uint32(ye)+28))
	if ep < eq {
		goto iK
	}
	is = eq
iL:
	sg = *(*int32)(unsafe.Add(a, uint32(ci)+40))
	yf = *(*int32)(unsafe.Add(a, uint32(sg)+36))
	er = *(*int32)(unsafe.Add(a, uint32(yf)+28))
	yg = *(*int32)(unsafe.Add(a, uint32(sg)+40))
	es = *(*int32)(unsafe.Add(a, uint32(yg)+28))
	if er < es {
		goto iM
	}
	it = es
iN:
	if is < it {
		goto iO
	}
	et = it
iP:
	if ch < 0 {
		goto iQ
	}
	cj = d
iR:
	sh = *(*int32)(unsafe.Add(a, uint32(cj)+36))
	yh = *(*int32)(unsafe.Add(a, uint32(sh)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(yh)+28))
	yi = *(*int32)(unsafe.Add(a, uint32(sh)+40))
	ev = *(*int32)(unsafe.Add(a, uint32(yi)+28))
	if eu < ev {
		goto iS
	}
	ew = ev
iT:
	si = *(*int32)(unsafe.Add(a, uint32(cj)+40))
	yj = *(*int32)(unsafe.Add(a, uint32(si)+36))
	ex = *(*int32)(unsafe.Add(a, uint32(yj)+28))
	yk = *(*int32)(unsafe.Add(a, uint32(si)+40))
	ey = *(*int32)(unsafe.Add(a, uint32(yk)+28))
	if ex < ey {
		goto iU
	}
	ez = ey
iV:
	if ew < ez {
		goto iW
	}
	if ez <= et {
		iu = ez
		goto aJ
	}
iX:
	iu = et
aJ:
	if eq < ep {
		goto iY
	}
	iv = eq
iZ:
	if es < er {
		goto i0
	}
	iw = es
i1:
	if iw < iv {
		goto i2
	}
	eA = iw
i3:
	if ev < eu {
		goto i4
	}
	eB = ev
i5:
	if ey < ex {
		goto i6
	}
	eC = ey
i7:
	if eC < eB {
		goto i8
	}
	if eA <= eC {
		ix = eC
		goto aK
	}
i9:
	ix = eA
aK:
	if uint32(cj+44) < uint32(ci) {
		goto ja
	}
jb:
	if 79 < uint32(se) {
		goto H
	}
	yp = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	eJ = yp + (sc - sb)
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = eJ
	am = eJ
	an = aA
	iK = ir
aM:
	yA = iK | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(yA)
	if uint32(d) <= uint32(j) {
		aS = am
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d-36)))
	if bW == 0 {
		goto jc
	}
	if cm <= am {
		aS = am
		goto p
	}
jd:
	su = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if su == 0 {
		aS = am
		goto p
	}
	yB = *(*int32)(unsafe.Add(a, uint32(su)+8))
	sv = yB - cm
	sw = sv >> 31
	if uint32(sv^sw-sw) < 17 {
		aS = am
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cm
	aS = cm
p:
	if uint32(ae) <= uint32(d+44) {
		ao = an
		goto k
	}
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if yC&4 == 0 {
		ao = an
		goto k
	}
	iL = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bW == 0 {
		goto je
	}
	if aS <= iL {
		ao = an
		goto k
	}
jf:
	sx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if sx == 0 {
		ao = an
		goto k
	}
	yD = *(*int32)(unsafe.Add(a, uint32(sx)+8))
	yE = *(*int32)(unsafe.Add(a, uint32(d-36)))
	sy = yD - yE
	sz = sy >> 31
	if uint32(sy^sz-sz) < 17 {
		ao = an
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iL
	ao = an
k:
	sA = 44
	sB = d + sA
	if uint32(sB) < uint32(ae) {
		d = sB
		iq = iq + sA
		aA = ao
		goto iH
	}
	goto cV
H:
	if aA == 0 {
		goto jg
	}
	aR = iq
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	so = base.B2i32(uint32(aR) < uint32(j))
	if so == 0 {
		goto ji
	}
jj:
	cl = d
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = cl + 44
	if uint32(ae) <= uint32(iC) {
		goto aN
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(cl+56))))
	if ys&4 == 0 {
		cl = iC
		goto jk
	}
	if so|base.B2i32(uint32(d) <= uint32(aR))|base.B2i32(uint32(iC) <= uint32(d)) != 0 {
		goto aN
	}
	iD = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	sp = *(*int32)(unsafe.Add(a, uint32(cl+48)))
	iE = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if sp == iE {
		eJ = iD
		goto aL
	}
	yt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iF = yt - iE
	yu = *(*int32)(unsafe.Add(a, uint32(cl+52)))
	iG = yu - iD
	eH = sp - iE
	eI = 0
	uW = base.I64_extend_i32_s(eH)
	yv = base.B2i32(eH < eI)
	if eH < eI {
		goto jl
	}
	fH = uW
jm:
	if fH == 0 {
		goto jn
	}
	uX = base.I64_extend_i32_s(iG)
	if iG < 0 {
		goto jo
	}
	uY = uX
jp:
	uZ = base.I64_extend_i32_s(iF)
	if iF < 0 {
		goto jq
	}
	u0 = uZ
jr:
	zr = base.I64_div_u_s(uY*u0+int64(uint64(fH)>>1), fH)
	iH = base.I32_wrap_i64(zr)
js:
	iI = 0
	sq = iF>>31 | 1
	if iG < iI {
		goto jt
	}
	iJ = sq
ju:
	if eH < eI {
		goto jv
	}
	sr = iJ
jw:
	if sr < 0 {
		goto jx
	}
	ss = iH
jy:
	st = ss + iD
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = st
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	am = st
	an = aA
	iK = yw
	goto aM
iI:
	ci = d
	goto iJ
iK:
	is = ep
	goto iL
iM:
	it = er
	goto iN
iO:
	et = is
	goto iP
iQ:
	cj = cg
	goto iR
iS:
	ew = eu
	goto iT
iU:
	ez = ex
	goto iV
iW:
	if et < ew {
		goto iX
	}
	iu = ew
	goto aJ
iY:
	iv = ep
	goto iZ
i0:
	iw = er
	goto i1
i2:
	eA = iv
	goto i3
i4:
	eB = eu
	goto i5
i6:
	eC = ex
	goto i7
i8:
	if eB < eA {
		goto i9
	}
	ix = eB
	goto aK
ja:
	ck = cj + 84
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sj = *(*int32)(unsafe.Add(a, uint32(ck-4)))
	yl = *(*int32)(unsafe.Add(a, uint32(sj)+36))
	eD = *(*int32)(unsafe.Add(a, uint32(yl)+28))
	ym = *(*int32)(unsafe.Add(a, uint32(sj)+40))
	eE = *(*int32)(unsafe.Add(a, uint32(ym)+28))
	if eE < eD {
		goto jA
	}
	iy = eE
jB:
	sk = *(*int32)(unsafe.Add(a, uint32(ck)))
	yn = *(*int32)(unsafe.Add(a, uint32(sk)+36))
	eF = *(*int32)(unsafe.Add(a, uint32(yn)+28))
	yo = *(*int32)(unsafe.Add(a, uint32(sk)+40))
	eG = *(*int32)(unsafe.Add(a, uint32(yo)+28))
	if eG < eF {
		goto jC
	}
	iz = eG
jD:
	if iz < iy {
		goto jE
	}
	sl = iz
jF:
	if iu <= sl {
		goto jG
	}
jH:
	if uint32(ck+4) < uint32(ci) {
		ck = ck + 44
		goto jz
	}
	goto jb
jA:
	iy = eD
	goto jB
jC:
	iz = eF
	goto jD
jE:
	sl = iy
	goto jF
jG:
	if eD < eE {
		goto jI
	}
	iA = eE
jJ:
	if eF < eG {
		goto jK
	}
	iB = eG
jL:
	if iA < iB {
		goto jM
	}
	sm = iB
jN:
	if sm <= ix {
		ao = aA
		goto k
	}
	goto jH
jI:
	iA = eD
	goto jJ
jK:
	iB = eF
	goto jL
jM:
	sm = iA
	goto jN
jg:
	yq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	sn = (yq + 32) & -64
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = sn
	am = sn
	an = d
	iK = ir
	goto aM
ji:
	yr = int32(*(*uint8)(unsafe.Add(a, uint32(aR+12))))
	if yr&4 == 0 {
		aR = aR - 44
		goto jh
	}
	goto jj
aN:
	yx = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	yy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	yz = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eJ = yx + (yy-yz+16)&-32
	goto aL
jl:
	fH = 0 - uW
	goto jm
jn:
	iH = 2147483647
	goto js
jo:
	uY = 0 - uX
	goto jp
jq:
	u0 = 0 - uZ
	goto jr
jt:
	iJ = iI - sq
	goto ju
jv:
	sr = iI - iJ
	goto jw
jx:
	ss = eI - iH
	goto jy
jc:
	if cm < am {
		goto jd
	}
	aS = am
	goto p
je:
	if aS < iL {
		goto jf
	}
	ao = an
	goto k
cW:
	if iM == 0 {
		goto v
	}
	cn = eK
jO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sD = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	if sD != 0 {
		goto jP
	}
jQ:
	sF = cn + 44
	if uint32(sF) < uint32(sC) {
		cn = sF
		goto jO
	}
	goto v
jP:
	yF = *(*int32)(unsafe.Add(a, uint32(sD)+8))
	yG = *(*int32)(unsafe.Add(a, uint32(cn)+40))
	sE = cn + 36
jR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(co)+20)) = yF
	yH = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	yI = yH | 8
	*(*uint16)(unsafe.Add(a, uint32(co))) = uint16(yI)
	if co != yG {
		sE = co + 32
		goto jR
	}
	goto jQ
cY:
	yJ = *(*int32)(unsafe.Add(a, uint32(sG)+8))
	yK = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	sH = cp + 36
jS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(sH)))
	*(*int32)(unsafe.Add(a, uint32(cq)+16)) = yJ
	yL = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	yM = yL | 4
	*(*uint16)(unsafe.Add(a, uint32(cq))) = uint16(yM)
	if cq != yK {
		sH = cq + 32
		goto jS
	}
	goto cZ
c3:
	eL = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[2])))
	sO = 1
	sP = 2
	cr = eL & sO
	bi = eL
	iS = int32(uint32(eL&sP) >> (uint(sO) % 32))
	aT = int32(uint32(eL&4) >> (uint(sP) % 32))
	goto c5
c2:
	iQ = iP + 1
	iR = iO
	goto c4
c6:
	sQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 1 < sQ {
		sS = sQ
		goto c8
	}
	goto c7
db:
	i0 = eN
	goto dc
dd:
	i1 = eN
	goto de
I:
	jo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	tx = 2147483647
	ty = -2147483648
	jp = tx
	jq = ty
	jr = ty
	e8 = 0
	js = tx
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(jo+e8<<2)))
	y2 = *(*int32)(unsafe.Add(a, uint32(e9)+32))
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+32))
	if y3 != e9 {
		goto jU
	}
	cz = jp
	cA = jq
	cB = jr
	cC = js
jV:
	tE = e8 + 1
	if tE != aq {
		jp = cz
		jq = cA
		jr = cB
		e8 = tE
		js = cC
		goto jT
	}
	if base.B2i32(base.B2i32(cz <= cB)&base.B2i32(cB <= cA)|base.B2i32(cz <= cC)&base.B2i32(cC <= cA) == 0)&(base.B2i32(cz < cC)|base.B2i32(cB < cA)) != 0 {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	tF = cy << 2
	jy = *(*int32)(unsafe.Add(a, uint32(aV+tF)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bn = *(*int32)(unsafe.Add(a, uint32(aW+tF)))
	jz = jy - bn
	if u < jz {
		ar = z
		aa = c
		ab = A
		as = B
		at = u
		au = C
		goto g
	}
	jA = 0
	jB = aW
	bo = 64
	jC = aV
jW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jA != cy {
		goto jX
	}
	fe = bo
jY:
	tJ = 4
	tK = jA + 1
	if aq != tK {
		jA = tK
		jB = jB + tJ
		bo = fe
		jC = jC + tJ
		goto jW
	}
	tL = 64
	tM = bi & tL
	jE = bi & 16
	jF = tL - fe
	jG = 0
	if bi&80 == jG {
		cD = jG
		goto aO
	}
	tN = 0
	if base.B2i32(tM != tN)|cr == tN {
		goto jZ
	}
	fm = jz
j0:
	if jE != 0 {
		goto j1
	}
	t0 = bn
j2:
	if aT != 0 {
		goto j3
	}
	t1 = bn
j4:
	if (jF+t1)&63|base.B2i32(191 < fm) != 0 {
		cD = jG
		goto aO
	}
	y9 = base.I32_div_s((fm+32)&-64-fm, int32(2))
	cD = y9
aO:
	if cr != 0 {
		goto j5
	}
	t2 = 0
j6:
	if jE != 0 {
		goto j7
	}
	jR = 0
j8:
	if tM != 0 {
		goto j9
	}
	t3 = jR
ka:
	if aT != 0 {
		goto kb
	}
	t4 = jR
kc:
	jS = t4 + jF
	t5 = -2
	if base.B2i32(jS == 0)|base.B2i32(jS < t5)|base.B2i32(fe < t5)&base.B2i32(67 <= jS) != 0 {
		goto w
	}
	t6 = base.I32_div_s(jz, int32(-8))
	jT = 0
kd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = jT << 2
	t7 = *(*int32)(unsafe.Add(a, uint32(aW+jU)))
	if t7 <= t6+bn {
		goto J
	}
	za = *(*int32)(unsafe.Add(a, uint32(jU+aV)))
	if za <= t7 {
		goto J
	}
	jV = *(*int32)(unsafe.Add(a, uint32(jU+jo)))
	if jV == 0 {
		goto J
	}
	fn = jV
ke:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zb = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	*(*int32)(unsafe.Add(a, uint32(fn)+20)) = zb + jF
	t8 = *(*int32)(unsafe.Add(a, uint32(fn)+32))
	if t8 != jV {
		fn = t8
		goto ke
	}
J:
	t9 = jT + 1
	if t9 != aq {
		jT = t9
		goto kd
	}
	if base.B2i32(jE == 0)|(aT^1) != 0 {
		goto w
	}
	jW = 0
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jX = jW << 2
	ua = *(*int32)(unsafe.Add(a, uint32(aW+jX)))
	if ua <= t6+jy {
		goto K
	}
	zc = *(*int32)(unsafe.Add(a, uint32(jX+aV)))
	if zc <= ua {
		goto K
	}
	jY = *(*int32)(unsafe.Add(a, uint32(jX+jo)))
	if jY == 0 {
		goto K
	}
	fo = jY
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zd = *(*int32)(unsafe.Add(a, uint32(fo)+20))
	*(*int32)(unsafe.Add(a, uint32(fo)+20)) = zd + cD
	ub = *(*int32)(unsafe.Add(a, uint32(fo)+32))
	if ub != jY {
		fo = ub
		goto kg
	}
K:
	uc = jW + 1
	if uc != aq {
		jW = uc
		goto kf
	}
	goto w
m:
	cy = bl
	aq = bm
	goto I
aP:
	if e6 == bj {
		bl = e7
		bm = ap
		goto m
	}
	tv = e6 << 2
	y0 = *(*int32)(unsafe.Add(a, uint32(eO+tv)))
	if y0 <= tu {
		bl = e7
		bm = ap
		goto m
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(tv+ct)))
	if y1 < aU {
		goto kh
	}
	tw = e7
ki:
	bl = tw
	bm = ap
	goto m
kj:
	yX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	yY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tk = 0
	eZ = -2147483648
	ji = 2147483647
	e0 = yX
	e1 = yY
	tl = tk
	e2 = tk
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(e0)))
	tm = *(*int32)(unsafe.Add(a, uint32(e1)))
	if base.B2i32(jj <= eZ)&(base.B2i32(eZ != jj)|base.B2i32(tm <= ji)) == 0 {
		goto kl
	}
	e3 = eZ
	jk = ji
	tn = tl
km:
	to = 4
	jl = *(*int32)(unsafe.Add(a, uint32(e0+to)))
	tp = *(*int32)(unsafe.Add(a, uint32(e1+to)))
	if base.B2i32(jl <= e3)&(base.B2i32(e3 != jl)|base.B2i32(tp <= jk)) == 0 {
		goto kn
	}
	e4 = e3
	jm = jk
	jn = tn
ko:
	tq = 8
	tr = e0 + tq
	ts = e1 + tq
	e5 = e2 + 2
	if aB&2147483646 != e5 {
		eZ = e4
		ji = jm
		e0 = tr
		e1 = ts
		tl = jn
		e2 = e5
		goto kk
	}
	if aB&1 == 0 {
		goto aQ
	}
	tt = *(*int32)(unsafe.Add(a, uint32(tr)))
	if e4 < tt {
		bl = e5
		bm = aB
		goto m
	}
	if e4 != tt {
		goto aQ
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(ts)))
	if jm < yZ {
		bl = e5
		bm = aB
		goto m
	}
aQ:
	cy = jn
	aq = aB
	goto I
ad:
	sX = 1
	sY = ap & sX
	eO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sZ = ap - sX
	if sZ == 0 {
		goto kp
	}
	s1 = 0
	eP = -2147483648
	eQ = s1
	i4 = 2147483647
	eR = eO
	eS = ct
	s2 = s1
kq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(eR)))
	s3 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if base.B2i32(i5 <= eP)&(base.B2i32(eP != i5)|base.B2i32(s3 <= i4)) == 0 {
		goto kr
	}
	eT = eP
	i6 = i4
	s4 = s2
ks:
	s5 = 4
	i7 = *(*int32)(unsafe.Add(a, uint32(eR+s5)))
	s6 = *(*int32)(unsafe.Add(a, uint32(eS+s5)))
	if base.B2i32(i7 <= eT)&(base.B2i32(eT != i7)|base.B2i32(s6 <= i6)) == 0 {
		goto kt
	}
	i8 = eT
	i9 = i6
	eU = s4
ku:
	s7 = 8
	ja = eQ + 2
	if ap&2147483646 != ja {
		eP = i8
		eQ = ja
		i4 = i9
		eR = eR + s7
		eS = eS + s7
		s2 = eU
		goto kq
	}
	if sY == 0 {
		bj = eU
		goto L
	}
	jb = i8
	jc = ja
	s8 = i9
	jd = eU
kv:
	s9 = jc << 2
	ta = *(*int32)(unsafe.Add(a, uint32(eO+s9)))
	if ta <= jb {
		goto kw
	}
kx:
	bj = jc
L:
	aU = *(*int32)(unsafe.Add(a, uint32(ct+bj<<2)))
	if sZ == 0 {
		goto ky
	}
	je = 0
	cu = 1
	cv = -2147483648
	eV = eO
	eW = ct
	eX = je
kz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = cu + (je - bj)
	if tc == 1 {
		bk = cv
		cw = eX
		goto aR
	}
	td = *(*int32)(unsafe.Add(a, uint32(eV)))
	if td <= cv {
		bk = cv
		cw = eX
		goto aR
	}
	jf = *(*int32)(unsafe.Add(a, uint32(eW)))
	yV = base.B2i32(jf < aU)
	if jf < aU {
		goto kA
	}
	te = eX
kB:
	if jf < aU {
		goto kC
	}
	tf = cv
kD:
	bk = tf
	cw = te
aR:
	if tc == 0 {
		eY = bk
		cx = cw
		goto aS
	}
	tg = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	if tg <= bk {
		eY = bk
		cx = cw
		goto aS
	}
	jg = *(*int32)(unsafe.Add(a, uint32(eW+4)))
	yW = base.B2i32(jg < aU)
	if jg < aU {
		goto kE
	}
	th = cw
kF:
	if jg < aU {
		goto kG
	}
	ti = bk
kH:
	eY = ti
	cx = th
aS:
	tj = 8
	jh = cu + 2
	if je-ap&2147483646+jh != 1 {
		cu = jh
		cv = eY
		eV = eV + tj
		eW = eW + tj
		eX = cx
		goto kz
	}
	if sY == 0 {
		bl = cx
		bm = ap
		goto m
	}
	e6 = jh - 1
	tu = eY
	e7 = cx
	goto aP
kI:
	if aT == 0 {
		goto kj
	}
	sW = 2
	if aB == sW {
		cy = 0
		aq = sW
		goto I
	}
	ap = aB
	goto ad
df:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 1 < aB {
		goto kI
	}
	goto dg
kp:
	s0 = 0
	jb = -2147483648
	jc = s0
	s8 = 2147483647
	jd = s0
	goto kv
kr:
	eT = i5
	i6 = s3
	s4 = eQ
	goto ks
kt:
	i8 = i7
	i9 = s6
	eU = eQ + 1
	goto ku
kw:
	if jb != ta {
		bj = jd
		goto L
	}
	yU = *(*int32)(unsafe.Add(a, uint32(s9+ct)))
	if yU <= s8 {
		bj = jd
		goto L
	}
	goto kx
ky:
	tb = 0
	e6 = tb
	tu = -2147483648
	e7 = tb
	goto aP
kA:
	te = cu - 1
	goto kB
kC:
	tf = td
	goto kD
kE:
	th = cu
	goto kF
kG:
	ti = tg
	goto kH
kl:
	e3 = jj
	jk = tm
	tn = e2
	goto km
kn:
	e4 = jl
	jm = tp
	jn = e2 + 1
	goto ko
kh:
	tw = e6
	goto ki
jU:
	fa = jp
	fb = jq
	tz = e9
	fc = jr
	fd = js
kJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = *(*int32)(unsafe.Add(a, uint32(tz)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(jt)+16))
	if e8 == cy {
		goto kK
	}
	if fb < aC {
		goto kL
	}
	tC = fb
kM:
	if aC < fa {
		goto kN
	}
	tD = fa
kO:
	ju = tD
	jv = tC
	jw = fc
	jx = fd
kP:
	if e9 != jt {
		fa = ju
		fb = jv
		tz = jt
		fc = jw
		fd = jx
		goto kJ
	}
	cz = ju
	cA = jv
	cB = jw
	cC = jx
	goto jV
kK:
	if fc < aC {
		goto kQ
	}
	tA = fc
kR:
	if aC < fd {
		goto kS
	}
	tB = fd
kT:
	ju = fa
	jv = fb
	jw = tA
	jx = tB
	goto kP
kQ:
	tA = aC
	goto kR
kS:
	tB = aC
	goto kT
kL:
	tC = aC
	goto kM
kN:
	tD = aC
	goto kO
jX:
	y4 = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = bn - y4
	y5 = *(*int32)(unsafe.Add(a, uint32(jB)))
	if y5 < bn {
		goto kU
	}
	tG = bo
kV:
	if jD < bo {
		goto kW
	}
	tH = bo
kX:
	if jD < 64 {
		goto kY
	}
	tI = bo
kZ:
	fe = tI
	goto jY
kU:
	tG = jD
	goto kV
kW:
	tH = tG
	goto kX
kY:
	tI = tH
	goto kZ
jZ:
	if aq == 1 {
		goto k0
	}
	tP = 0
	ff = -2147483648
	fg = aV
	fh = tP
	fi = aW
	jH = 2147483647
	tQ = tP
k1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = *(*int32)(unsafe.Add(a, uint32(fg)))
	tR = *(*int32)(unsafe.Add(a, uint32(fi)))
	if base.B2i32(jI <= ff)&(base.B2i32(ff != jI)|base.B2i32(tR <= jH)) == 0 {
		goto k2
	}
	fj = ff
	jJ = jH
	tS = tQ
k3:
	tT = 4
	jK = *(*int32)(unsafe.Add(a, uint32(fg+tT)))
	tU = *(*int32)(unsafe.Add(a, uint32(fi+tT)))
	if base.B2i32(jK <= fj)&(base.B2i32(fj != jK)|base.B2i32(tU <= jJ)) == 0 {
		goto k4
	}
	jL = fj
	jM = jJ
	fk = tS
k5:
	tV = 8
	jN = fh + 2
	if aq&-2 != jN {
		ff = jL
		fg = fg + tV
		fh = jN
		fi = fi + tV
		jH = jM
		tQ = fk
		goto k1
	}
	if aq&1 == 0 {
		fl = fk
		goto M
	}
	jO = jL
	jP = jN
	tW = jM
	jQ = fk
k6:
	tX = jP << 2
	tY = *(*int32)(unsafe.Add(a, uint32(aV+tX)))
	if tY <= jO {
		goto k7
	}
k8:
	fl = jP
M:
	tZ = fl << 2
	y7 = *(*int32)(unsafe.Add(a, uint32(aV+tZ)))
	y8 = *(*int32)(unsafe.Add(a, uint32(tZ+aW)))
	fm = y7 - y8
	goto j0
k0:
	tO = 0
	jO = -2147483648
	jP = tO
	tW = 2147483647
	jQ = tO
	goto k6
k2:
	fj = jI
	jJ = tR
	tS = fh
	goto k3
k4:
	jL = jK
	jM = tU
	fk = fh + 1
	goto k5
k7:
	if jO != tY {
		fl = jQ
		goto M
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(tX+aW)))
	if y6 <= tW {
		fl = jQ
		goto M
	}
	goto k8
j1:
	t0 = jy
	goto j2
j3:
	t1 = t0
	goto j4
j5:
	t2 = cD
	goto j6
j7:
	jR = t2
	goto j8
j9:
	t3 = cD
	goto ka
kb:
	t4 = t3
	goto kc
di:
	fv = j0
	j1 = uf
	ug = fs
	goto dj
dk:
	fw = j2
	j3 = ui
	cE = fs + 1
	goto dl
dm:
	if fw != um {
		bq = cE
		goto G
	}
	ze = *(*int32)(unsafe.Add(a, uint32(uk)))
	if j3 <= ze {
		bq = cE
		goto G
	}
	goto dn
dp:
	fz = j5
	fA = j6
	uq = fy
	fB = j7
	fC = j8
k9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(uq)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(j9)+16))
	if fx == bq {
		goto la
	}
	if fA < aD {
		goto lb
	}
	ut = fA
lc:
	if aD < fz {
		goto ld
	}
	uu = fz
le:
	ka = uu
	kb = ut
	kc = fB
	kd = fC
lf:
	if fy != j9 {
		fz = ka
		fA = kb
		uq = j9
		fB = kc
		fC = kd
		goto k9
	}
	cF = ka
	cG = kb
	cH = kc
	cI = kd
	goto dq
la:
	if fB < aD {
		goto lg
	}
	ur = fB
lh:
	if aD < fC {
		goto li
	}
	us = fC
lj:
	ka = fz
	kb = fA
	kc = ur
	kd = us
	goto lf
lg:
	ur = aD
	goto lh
li:
	us = aD
	goto lj
lb:
	ut = aD
	goto lc
ld:
	uu = aD
	goto le
ds:
	zi = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = zi - cJ
	zj = *(*int32)(unsafe.Add(a, uint32(kg)))
	if cJ < zj {
		goto lk
	}
	ux = br
ll:
	if kh < br {
		goto lm
	}
	uy = br
ln:
	if kh < 64 {
		goto lo
	}
	uz = br
lp:
	fD = uz
	goto dt
lk:
	ux = kh
	goto ll
lm:
	uy = ux
	goto ln
lo:
	uz = uy
	goto lp
du:
	uD = uC
	goto dv
dw:
	uE = uD
	goto dx
dA:
	m.StepsLeft = b
	return 0
dC:
	uP = uN
	goto dD
dE:
	uQ = uM
	goto dF
}
func Fn16190(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, jc, a5, dy, dz, dA, dB, dC, dD, l, F, dE, bF, dF, dG, dH int32
	var dI, jd, je, dJ, dK, bG, dL, jf, dM, a6, jg, jh, dN, dO, ji, bH int32
	var jj, W, jk, dP, r, c, X, ay, a7, az, s, j, aA, n, dQ, dR int32
	var dS, dT, Y, dU, dV, dW, dX, aB, Z, dY, dZ, aa, d0, d1, aC, a8 int32
	var d2, d3, d4, bI, d5, d6, ab, d7, aD, a9, d8, d9, ea, bJ, eb, ec int32
	var z, ed, t, jl, ee, jm, ef, ac, bK, eg, ad, aE, eh, ei, ej, ek int32
	var el, jn, jo, em, en, eo, ep, eq, er, es, et, eu, jp, jq, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, jr, js, eE, eF, eG, eH, ba, bb, bc int32
	var bd, eI, o, eJ, p, eK, eL, A, bL, be, aF, bf, aG, jt, eM, ju int32
	var jv, u, jw, jx, eN, bM, jy, jz, jA, bN, ae, jB, eO, bO, eP, eQ int32
	var bP, eR, eS, bQ, jC, eT, jD, jE, eU, aH, eV, aI, aJ, eW, eX, eY int32
	var eZ, G, H, jF, e0, e1, af, e2, jG, jH, bR, jI, jJ, jK, e3, e4 int32
	var e5, bS, aK, jL, bg, jM, e6, jN, jO, e7, jP, jQ, e8, jR, jS, bT int32
	var e9, fa, bh, jT, jU, fb, fc, jV, v, jW, jX, bi, bj, bk, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, bl, j7, j8, j9, ka, kb, kc, kd, ke int32
	var kf, kg, kh, fd, ki, kj, kk, kl, fe, km, kn, aL, ko, ff, fg, fh int32
	var fi, kp, bU, w, kq, bV, bm, bW, kr, bX, fj, bY, ag, ks, fk, fl int32
	var kt, fm, ku, fn, fo, kv, fp, kw, fq, kx, fr, ky, kz, kA, kB, kC int32
	var bZ, fs, ft, fu, b0, fv, aM, ah, bn, b1, kD, ai, B, fw, fx, I int32
	var fy, kE, fz, fA, kF, fB, fC, kG, kH, kI, kJ, aN, fD, fE, kK, b2 int32
	var kL, aj, C, fF, fG, J, fH, kM, fI, fJ, kN, fK, fL, kO, kP, kQ int32
	var kR, aO, fM, fN, b3, kS, ak, D, fO, fP, K, fQ, kT, fR, fS, kU int32
	var fT, fU, kV, kW, kX, kY, aP, fV, fW, kZ, fX, fY, fZ, b4, f0, k0 int32
	var b5, b6, f1, f2, k1, f3, f4, f5, E, e, g, k2, b7, b8, k3, k4 int32
	var q, al, b9, am, ca, f6, bo, f7, f8, bp, f9, k5, cb, ga, gb, gc int32
	var L, aQ, k6, aR, gd, k7, ge, k8, cc, k9, N, gf, cd, gg, bq, gh int32
	var la, ce, lb, gi, gj, gk, O, aS, lc, aT, br, gl, ld, gm, le, gn int32
	var lf, gp, lg, lh, li, lj, an, lk, ll, gq, lm, cf, ln, cg, gr, lo int32
	var gs, lp, gt, lq, ch, lr, ls, lt, lu, lv, gu, gv, gw, gx, gy, gz int32
	var gA, ao, ap, bs, gB, ci, gC, cj, gD, lw, lx, ck, cl, cm, bt, gE int32
	var cn, gF, co, gG, ly, lz, cp, cq, cr, cs, ct, cu, cv, bu, d, lA int32
	var lB, aU, bv, aV, lC, lD, gH, lE, cw, cx, cy, cz, lF, lG, gI, lH int32
	var lI, lJ, lK, lL, gJ, lM, lN, lO, lP, lQ, cA, x, cB, gK, aq, lR int32
	var gL, gM, lS, lT, gN, lU, gO, gP, lV, lW, gQ, lX, cC, lY, lZ, gR int32
	var l1, l2, gS, l3, l4, gT, l5, gU, l6, l7, l8, gV, gW, gX, gY, gZ int32
	var g0, g1, l9, g2, g3, g4, g5, g6, g7, g8, ma, mb, f, h, mc, md int32
	var aW, g9, me, ha, cD, mf, aX, hb, mg, hc, cE, mh, k, mi, mj, mk int32
	var hd, ml, he, cF, mm, aY, hf, mn, hg, cG, mo, aZ, hh, mp, hi, cH int32
	var mq, a0, hj, mr, hk, cI, ms, a1, hl, mt, hm, cJ, mu, a2, hn, mv int32
	var ho, cK, mw, cL, mx, my, mz, hp, a3, hq, y, hr, cM, P, mA, mB int32
	var hs, mC, mD, ht, mE, mF, hu, mG, mH, hv, mI, mJ, hw, mK, mL, hx int32
	var hy, ar, mM, mN, mO, mP, mQ, mR, cN, Q, mS, i, hz, hA, hB, hC int32
	var hD, bw, R, hE, mT, mU, hF, mV, mW, hG, mX, mY, hH, mZ, m0, cO int32
	var hI, hJ, bx, m1, m2, hK, hL, hM, hN, hO, hP, by, S, hQ, m3, m4 int32
	var hR, m5, m6, hS, m7, m8, hT, m9, na, cP, hU, hV, bz, nb, nc, hW int32
	var hX, hY, hZ, h0, h1, bA, h2, T, nd, ne, h3, nf, ng, h4, nh, ni int32
	var h5, nj, nk, cQ, h6, h7, bB, nl, nm, h8, nn, h9, ia, ib, ic, id int32
	var ie, no, np, nq, ig, nr, ih, as, ii, ij, ns, ik, cR, at, nt, nu int32
	var il, im, in, nv, nw, nx, au, ny, U, bC, io, nz, ip, iq, ir, av int32
	var nA, cS, is, it, iu, aw, nB, nC, iv, iw, ax, nD, cT, cU, ix, iy int32
	var a4, nE, nF, nG, nH, nI, iz, nJ, nK, nL, nM, nN, iA, iB, nO, iC int32
	var iD, iE, nP, iF, iG, nQ, iH, nR, nS, nT, nU, nV, nW, nX int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, bD, c7, bE, c8 float64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, iI, dl, iJ, dm float64
	var dn, do, iK, nY, dp, iL, nZ, dq, iM, n0, dr, iN, iO, iP, n1, ds float64
	var dt, iQ, n2, iR, n3, iS, n4, iT, n5, iU, n6, iV, n7, du, dv, dw float64
	var dx, iW, n8, iX, n9, iY, oa, iZ, ob, i0, oc, i1, od, i2, oe, i3 float64
	var of, i4, og, i5, oh, i6, oi, i7, oj, i8, ok, i9, ol, ja, om, jb float64
	var on float64
	var oo int64
	_ = mc
	V = 0
	jc = m.G0
	a5 = jc - 16
	m.G0 = a5
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if dy != 0 {
		l = dy
		goto k
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if dz != 0 {
		l = dz
		goto k
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if dA != 0 {
		l = dA
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if dB == 0 {
		goto u
	}
	cV = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(dB)), float64(0.5)))
	if base.F64_ge(cV, float64(-2.147483648e+09)) != 0 {
		goto ak
	}
	dC = 0
al:
	if base.F64_le(cV, float64(2.147483647e+09)) != 0 {
		goto am
	}
	dD = 0
an:
	l = dD
k:
	if l <= 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if 0 < F {
		goto ao
	}
	cX = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l)), float64(0.5)))
	if base.F64_ge(cX, float64(-2.147483648e+09)) != 0 {
		goto ap
	}
	dH = 0
aq:
	if base.F64_le(cX, float64(2.147483647e+09)) != 0 {
		goto ar
	}
	dI = 0
as:
	dK = l
	bG = dI
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = bG
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = dK
	dL = bG
au:
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dM = dL
	a6 = jf & -8193
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = a6
	if a6&262272 == 262144 {
		goto aw
	}
ax:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if base.B2i32(uint32(dM-105001) < 4294957295) == 0 {
		goto ay
	}
	bH = dN
az:
	if bH&6291456 != 0 {
		goto aA
	}
	u = bH
aB:
	if u&256 != 0 {
		goto aC
	}
	eN = 16512
	if u&eN != eN {
		goto e
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if bM != jy {
		goto e
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if bM != jz {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(bM)
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = jA | 2048
e:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if bN == 3 {
		goto aD
	}
	if bN&4 != 0 {
		goto aE
	}
	eT = u & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = eT
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jD & -8193
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if jE != 0 {
		aH = eT
		goto v
	}
	eU = u & -8388993
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = eU
	aH = eU
v:
	eV = 4352
	if bN&2|base.B2i32(aH&eV != eV) != 0 {
		goto w
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+592)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if base.I32_popcnt(eW) != 1 {
		G = aI
		H = aJ
		goto g
	}
	switch base.I32_ctz(eW) {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2:
		goto aH
	default:
		G = aI
		H = aJ
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(H)
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(H)
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(H)
	if aH&33554432 != 0 {
		goto w
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+588)) = uint16(G)
	*(*uint16)(unsafe.Add(a, uint32(l0)+590)) = uint16(G)
	*(*uint16)(unsafe.Add(a, uint32(l0)+586)) = uint16(G)
w:
	v = aH
l:
	if v&896 != 640 {
		goto x
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if jW == 16 {
		goto x
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	bi = 255
	bj = 32895
	bk = 16
	jY = int32(uint32(jX*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(jY)
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	j0 = int32(uint32(jZ*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(j0)
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	j2 = int32(uint32(j1*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(j2)
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	j4 = int32(uint32(j3*bi+bj) >> (uint(bk) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(j4)
x:
	if base.B2i32(v&67109888 == 0)|base.B2i32(v&384 != 128) != 0 {
		goto y
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if j5 != 16 {
		goto y
	}
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	bl = 257
	j7 = j6 * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(j7)
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	j9 = j8 * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(j9)
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	kb = ka * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(kb)
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	kd = kc * bl
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(kd)
y:
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(ke)
	oo = *(*int64)(unsafe.Add(a, uint32(l0)+460))
	*(*int64)(unsafe.Add(a, uint32(l0)+470)) = oo
	if v&8192 != 0 {
		goto d
	}
	if v&6291456 != 0 {
		goto aI
	}
	fd = v
aJ:
	if fd&128 == 0 {
		goto z
	}
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if uint32(ki-105001) < 4294957295 {
		goto d
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(kj-105001) < 4294957295 {
		goto d
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	if kk != 3 {
		goto z
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if uint32(kl-105001) < 4294957295 {
		goto d
	}
z:
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if fe&8388608 != 0 {
		goto aK
	}
	aL = fe
aL:
	if aL&128 == 0 {
		Q = aL
		goto f
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if ko != 3 {
		Q = aL
		goto f
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if ff != 0 {
		goto aM
	}
	fr = aL
aN:
	cN = fr & -129
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = cN
	Q = cN
f:
	if Q&4104 != 8 {
		goto h
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if mS != 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = Q & -4105
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+568)))
	if base.B2i32(i == 0)|base.B2i32(6 < uint32((hz-1)&255)) != 0 {
		goto A
	}
	hA = 8 - hz
	hB = i & 3
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	hD = 0
	if 4 <= uint32(i) {
		goto aP
	}
	hI = hD
aQ:
	hJ = hB
	bx = hC + hI*3
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	m2 = int32(uint32(m1) >> (uint(hA&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(m2)
	hK = hJ - 1
	if hK != 0 {
		hJ = hK
		bx = bx + 3
		goto aR
	}
A:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+569)))
	if base.B2i32(i == 0)|base.B2i32(6 < uint32((hL-1)&255)) != 0 {
		goto B
	}
	hM = 8 - hL
	hN = i & 3
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	hP = 0
	if 4 <= uint32(i) {
		goto aS
	}
	hU = hP
aT:
	hV = hN
	bz = hU*3 + hO + 1
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	nc = int32(uint32(nb) >> (uint(hM&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(nc)
	hW = hV - 1
	if hW != 0 {
		hV = hW
		bz = bz + 3
		goto aU
	}
B:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+570)))
	if base.B2i32(i == 0)|base.B2i32(6 < uint32((hX-1)&255)) != 0 {
		goto h
	}
	hY = 8 - hX
	hZ = i & 3
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	h1 = 0
	if 4 <= uint32(i) {
		goto aV
	}
	h6 = h1
aW:
	h7 = hZ
	bB = h6*3 + h0 + 2
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	nm = int32(uint32(nl) >> (uint(hY&65535) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(nm)
	h8 = h7 - 1
	if h8 != 0 {
		h7 = h8
		bB = bB + 3
		goto aX
	}
h:
	m.G0 = a5 + 16
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if nn != 0 {
		goto aY
	}
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = nq
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = ig
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	ih = ig
	as = nr
aZ:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+442)))
	if as&4 != 0 {
		goto a0
	}
	cR = ii
a1:
	at = cR & 255
	if as&4096 != 0 {
		goto a2
	}
	if as&512 == 0 {
		U = at
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = as & -4609
	U = at
m:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	io = bC & 32768
	if io == 0 {
		av = U
		goto n
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	switch nz {
	case 0:
		goto a3
	default:
		av = U
	case 2, 3:
		goto a4
	}
n:
	if bC&16384 == 0 {
		aw = av
		goto o
	}
	if io != 0 {
		goto C
	}
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if int32(uint32(bC)>>12)&base.B2i32(nA != 0) != 0 {
		goto C
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if cS != 4 {
		goto a5
	}
C:
	if uint32(av) < 17 {
		goto a6
	}
	is = 64
a7:
	aw = is
o:
	if bC&1048576 != 0 {
		goto a8
	}
	ax = aw
a9:
	nD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+447)) = uint8(nD)
	*(*uint8)(unsafe.Add(a, uint32(l0)+446)) = uint8(ax)
	cT = 7
	cU = 3
	ix = (ih + cT) & -8
	if uint32(cT) < uint32(ax) {
		goto ba
	}
	iy = int32(uint32(ix*ax) >> (uint(cU) % 32))
bb:
	a4 = int32(uint32(ax+cT)>>(uint(cU)%32)) + iy + 49
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	if uint32(nE) < uint32(a4) {
		goto bc
	}
bd:
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if iF != -1 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn16123(m, l0, 8395542)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dJ = 100000
	dK = dJ
	bG = dJ
	goto at
ak:
	dC = base.I32_trunc_sat_f64_s(cV)
	goto al
am:
	dD = dC
	goto an
D:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	dM = F
	a6 = je | 8192
	goto av
bf:
	jd = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = l
	if base.B2i32(uint32(jd-105001) < 4294957295) == 0 {
		dL = F
		goto au
	}
	goto D
ao:
	dE = 0
	if base.B2i32(l == dE)|base.B2i32(F == dE) != 0 {
		goto bg
	}
	bF = 0
	cW = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(l), base.F64_convert_i32_s(F)), float64(100000)), float64(0.5)))
	if base.B2i32(base.F64_le(cW, float64(2.147483647e+09)) == bF)|base.B2i32(base.F64_ge(cW, float64(-2.147483648e+09)) == bF) != 0 {
		dG = bF
		goto bh
	}
	dF = base.I32_trunc_sat_f64_s(cW)
bi:
	*(*int32)(unsafe.Add(a, uint32(a5+12))) = dF
	dG = 1
bh:
	if dG != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+528)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = l
	goto D
bg:
	dF = 0
	goto bi
ap:
	dH = base.I32_trunc_sat_f64_s(cX)
	goto aq
ar:
	dI = dH
	goto as
aw:
	jg = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+432)) = uint16(jg)
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = a6 & -41943425
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jh & -8193
	goto ax
ay:
	dO = dN & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = dO
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = ji & -8193
	bH = dO
	goto az
aA:
	jj = m.G0
	W = jj - 48
	m.G0 = W
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+733)))
	if jk != 0 {
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if base.B2i32(dP&65536 == 0)&base.B2i32(dP&8388672 != 64) != 0 {
		goto E
	}
	r = W + 12
	c = l0 + 492
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 110000 < uint32(X) {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(ay < 0)|base.B2i32(110000-X < ay) != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 110000 < uint32(a7) {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.B2i32(az < 0)|base.B2i32(110000-a7 < az) != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 110000 < uint32(s) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(j < 0)|base.B2i32(110000-s < j) != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 110000 < uint32(aA) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.B2i32(n < 5)|base.B2i32(110000-aA < n) != 0 {
		goto a
	}
	dQ = ay - j
	dR = a7 - s
	dS = base.B2i32(s == a7)
	if dS|base.B2i32(j == ay) == 0 {
		goto bj
	}
	Y = V
bk:
	dU = X - s
	dV = az - j
	dW = base.B2i32(s == X)
	if dW|base.B2i32(j == az) != 0 {
		Z = Y
		goto F
	}
	cZ = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dU), base.F64_convert_i32_s(dV)), float64(0.125)), float64(0.5)))
	dX = 0
	if base.B2i32(base.F64_le(cZ, float64(2.147483647e+09)) == dX)|base.B2i32(base.F64_ge(cZ, float64(-2.147483648e+09)) == dX) != 0 {
		goto a
	}
	aB = base.I32_trunc_sat_f64_s(cZ)
	if 0 < aB {
		goto bl
	}
	if 0 <= aB {
		Z = Y
		goto F
	}
	if aB+2147483647 < Y {
		goto a
	}
bm:
	Z = Y - aB
F:
	dY = n - j
	if dS|base.B2i32(j == n) == 0 {
		goto bn
	}
	aa = V
bo:
	d0 = aA - s
	if base.B2i32(j == az)|base.B2i32(s == aA) != 0 {
		a8 = aa
		goto G
	}
	c1 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dV), base.F64_convert_i32_s(d0)), float64(0.125)), float64(0.5)))
	d1 = 0
	if base.B2i32(base.F64_le(c1, float64(2.147483647e+09)) == d1)|base.B2i32(base.F64_ge(c1, float64(-2.147483648e+09)) == d1) != 0 {
		goto a
	}
	aC = base.I32_trunc_sat_f64_s(c1)
	if 0 < aC {
		goto bp
	}
	if 0 <= aC {
		a8 = aa
		goto G
	}
	if aC+2147483647 < aa {
		goto H
	}
bq:
	a8 = aa - aC
G:
	if a8 == 0 {
		goto a
	}
	d2 = a8
	d3 = 1
br:
	if Z != 0 {
		goto bs
	}
	bI = 0
bt:
	if d3&base.B2i32(n < bI) == 0 {
		goto a
	}
	d5 = 0
	if base.B2i32(j == ay)|base.B2i32(s == aA) == d5 {
		goto bu
	}
	ab = d5
bv:
	if dW|base.B2i32(j == n) != 0 {
		a9 = ab
		goto I
	}
	c4 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dU), base.F64_convert_i32_s(dY)), float64(0.125)), float64(0.5)))
	d7 = 0
	if base.B2i32(base.F64_le(c4, float64(2.147483647e+09)) == d7)|base.B2i32(base.F64_ge(c4, float64(-2.147483648e+09)) == d7) != 0 {
		goto a
	}
	aD = base.I32_trunc_sat_f64_s(c4)
	if 0 < aD {
		goto bw
	}
	if 0 <= aD {
		a9 = ab
		goto I
	}
	if aD+2147483647 < ab {
		goto J
	}
bx:
	a9 = ab - aD
I:
	if a9 != 0 {
		d8 = a9
		d9 = 1
		goto K
	}
a:
	eH = 1
by:
	if eH != 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if ba < 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(W)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(W)+28))
	bd = bb + (bc + ba)
	if bd <= 0 {
		goto c
	}
	if ba != 0 {
		goto bz
	}
	o = 0
bA:
	if base.B2i32(bc < 0)|base.B2i32(32768 < uint32(o)) != 0 {
		goto c
	}
	if bc != 0 {
		goto bB
	}
	p = 0
bC:
	if base.B2i32(bb < 0)|base.B2i32(32768 < uint32(p)) != 0 {
		goto c
	}
	if bb == 0 {
		goto bD
	}
	dk = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bb), float64(32768)), base.F64_convert_i32_u(bd)), float64(0.5)))
	eK = 0
	if base.B2i32(base.F64_le(dk, float64(2.147483647e+09)) == eK)|base.B2i32(base.F64_ge(dk, float64(-2.147483648e+09)) == eK) != 0 {
		goto c
	}
	eL = base.I32_trunc_sat_f64_s(dk)
	if 32768 < uint32(eL) {
		goto c
	}
	A = eL
bE:
	bL = p + o + A
	if 32769 < uint32(bL) {
		goto c
	}
	if bL == 32769 {
		goto bF
	}
	if 32767 < uint32(bL) {
		aF = p
		bf = A
		aG = o
		goto p
	}
	be = 1
bG:
	if base.B2i32(uint32(p) < uint32(A))|base.B2i32(uint32(p) < uint32(o)) == 0 {
		goto bH
	}
	if base.B2i32(uint32(o) < uint32(A))|base.B2i32(uint32(o) < uint32(p)) == 0 {
		goto bI
	}
	aF = p
	bf = A + be
	aG = o
p:
	if aF+aG+bf != 32768 {
		goto bJ
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+734)) = uint16(aG)
	eM = aF
bK:
	*(*uint16)(unsafe.Add(a, uint32(l0)+736)) = uint16(eM)
c:
	m.G0 = W + 48
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	u = jv
	goto aB
bJ:
	m.StepsLeft = b - 1
	Fn16123(m, l0, 8473786)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	jt = 6968
	*(*uint16)(unsafe.Add(a, uint32(l0)+734)) = uint16(jt)
	eM = 23434
	goto bK
bj:
	cY = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dR), base.F64_convert_i32_s(dQ)), float64(0.125)), float64(0.5)))
	dT = 0
	if base.B2i32(base.F64_le(cY, float64(2.147483647e+09)) == dT)|base.B2i32(base.F64_ge(cY, float64(-2.147483648e+09)) == dT) != 0 {
		goto a
	}
	Y = base.I32_trunc_sat_f64_s(cY)
	goto bk
bl:
	if Y < aB-2147483647 {
		goto a
	}
	goto bm
bn:
	c0 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dR), base.F64_convert_i32_s(dY)), float64(0.125)), float64(0.5)))
	dZ = 0
	if base.B2i32(base.F64_le(c0, float64(2.147483647e+09)) == dZ)|base.B2i32(base.F64_ge(c0, float64(-2.147483648e+09)) == dZ) != 0 {
		goto a
	}
	aa = base.I32_trunc_sat_f64_s(c0)
	goto bo
H:
	d2 = 50000
	d3 = 0
	goto br
bp:
	if aC-2147483647 <= aa {
		goto bq
	}
	goto H
bs:
	c2 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(n), base.F64_convert_i32_s(Z)), base.F64_convert_i32_s(d2)), float64(0.5)))
	d4 = 0
	if base.B2i32(base.F64_le(c2, float64(2.147483647e+09)) == d4)|base.B2i32(base.F64_ge(c2, float64(-2.147483648e+09)) == d4) != 0 {
		goto a
	}
	bI = base.I32_trunc_sat_f64_s(c2)
	goto bt
bu:
	c3 = base.F64_floor(base.F64_add(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(dQ), base.F64_convert_i32_s(d0)), float64(0.125)), float64(0.5)))
	d6 = 0
	if base.B2i32(base.F64_le(c3, float64(2.147483647e+09)) == d6)|base.B2i32(base.F64_ge(c3, float64(-2.147483648e+09)) == d6) != 0 {
		goto a
	}
	ab = base.I32_trunc_sat_f64_s(c3)
	goto bv
K:
	if Z != 0 {
		goto bL
	}
	bJ = 0
bM:
	if d9&base.B2i32(n < bJ) == 0 {
		goto a
	}
	eb = 0
	c6 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_u(n)), float64(0.5)))
	if base.F64_ge(c6, float64(-2.147483648e+09)) != 0 {
		goto bN
	}
	ec = eb
bO:
	if base.F64_le(c6, float64(2.147483647e+09)) != 0 {
		goto bP
	}
	z = 0
bQ:
	bD = base.F64_convert_i32_u(bI)
	c7 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), bD), float64(0.5)))
	if base.F64_ge(c7, float64(-2.147483648e+09)) != 0 {
		goto bR
	}
	ed = 0
bS:
	if base.F64_le(c7, float64(2.147483647e+09)) != 0 {
		goto bT
	}
	t = 0
bU:
	if 0 < t {
		goto bV
	}
	if 0 <= t {
		ac = z
		bK = eb
		goto L
	}
	jm = base.B2i32(t+2147483647 < z)
	if t+2147483647 < z {
		goto bW
	}
	ef = z - t
bX:
	ac = ef
	bK = jm
L:
	bE = base.F64_convert_i32_u(bJ)
	c8 = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), bE), float64(0.5)))
	if base.F64_ge(c8, float64(-2.147483648e+09)) != 0 {
		goto bY
	}
	eg = 0
bZ:
	if base.F64_le(c8, float64(2.147483647e+09)) != 0 {
		goto b0
	}
	ad = 0
b1:
	if 0 < ad {
		goto b2
	}
	if 0 <= ad {
		aE = ac
		goto M
	}
	if ac <= ad+2147483647 {
		goto N
	}
	goto a
J:
	d8 = 50000
	d9 = 0
	goto K
bw:
	if aD-2147483647 <= ab {
		goto bx
	}
	goto J
bL:
	c5 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(n), base.F64_convert_i32_s(Z)), base.F64_convert_i32_s(d8)), float64(0.5)))
	ea = 0
	if base.B2i32(base.F64_le(c5, float64(2.147483647e+09)) == ea)|base.B2i32(base.F64_ge(c5, float64(-2.147483648e+09)) == ea) != 0 {
		goto a
	}
	bJ = base.I32_trunc_sat_f64_s(c5)
	goto bM
bN:
	ec = base.I32_trunc_sat_f64_s(c6)
	goto bO
bP:
	z = ec
	goto bQ
bR:
	ed = base.I32_trunc_sat_f64_s(c7)
	goto bS
bT:
	t = ed
	goto bU
bV:
	jl = base.B2i32(z < t-2147483647)
	if z < t-2147483647 {
		goto b3
	}
	ee = z - t
b4:
	ac = ee
	bK = jl
	goto L
b3:
	ee = 50000
	goto b4
bW:
	ef = 50000
	goto bX
M:
	if bK|base.B2i32(aE <= 0) != 0 {
		goto a
	}
	if X != 0 {
		goto b5
	}
	ei = 0
b6:
	*(*int32)(unsafe.Add(a, uint32(r))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ej != 0 {
		goto b7
	}
	el = 0
b8:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = el
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(c)))
	em = jn + jo
	if em != 100000 {
		goto b9
	}
	eo = 0
ca:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ep != 0 {
		goto cb
	}
	er = 0
cc:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = er
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if es != 0 {
		goto cd
	}
	eu = 0
ce:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = eu
	jp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ev = jp + jq
	if ev != 100000 {
		goto cf
	}
	ex = 0
cg:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ey != 0 {
		goto ch
	}
	eA = 0
ci:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eB != 0 {
		goto cj
	}
	eD = 0
ck:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = eD
	jr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	js = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eE = jr + js
	if eE != 100000 {
		goto cl
	}
	eG = 0
cm:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = eG
	eH = 0
	goto by
N:
	aE = ac - ad
	goto M
bY:
	eg = base.I32_trunc_sat_f64_s(c8)
	goto bZ
b0:
	ad = eg
	goto b1
b2:
	if ac < ad-2147483647 {
		goto a
	}
	goto N
b5:
	c9 = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(X), float64(100000)), bD), float64(0.5)))
	eh = 0
	if base.B2i32(base.F64_le(c9, float64(2.147483647e+09)) == eh)|base.B2i32(base.F64_ge(c9, float64(-2.147483648e+09)) == eh) != 0 {
		goto a
	}
	ei = base.I32_trunc_sat_f64_s(c9)
	goto b6
b7:
	da = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(ej), float64(100000)), bD), float64(0.5)))
	ek = 0
	if base.B2i32(base.F64_le(da, float64(2.147483647e+09)) == ek)|base.B2i32(base.F64_ge(da, float64(-2.147483648e+09)) == ek) != 0 {
		goto a
	}
	el = base.I32_trunc_sat_f64_s(da)
	goto b8
b9:
	db = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(100000-em), float64(100000)), bD), float64(0.5)))
	en = 0
	if base.B2i32(base.F64_le(db, float64(2.147483647e+09)) == en)|base.B2i32(base.F64_ge(db, float64(-2.147483648e+09)) == en) != 0 {
		goto a
	}
	eo = base.I32_trunc_sat_f64_s(db)
	goto ca
cb:
	dc = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(ep), float64(100000)), bE), float64(0.5)))
	eq = 0
	if base.B2i32(base.F64_le(dc, float64(2.147483647e+09)) == eq)|base.B2i32(base.F64_ge(dc, float64(-2.147483648e+09)) == eq) != 0 {
		goto a
	}
	er = base.I32_trunc_sat_f64_s(dc)
	goto cc
cd:
	dd = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(es), float64(100000)), bE), float64(0.5)))
	et = 0
	if base.B2i32(base.F64_le(dd, float64(2.147483647e+09)) == et)|base.B2i32(base.F64_ge(dd, float64(-2.147483648e+09)) == et) != 0 {
		goto a
	}
	eu = base.I32_trunc_sat_f64_s(dd)
	goto ce
cf:
	de = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(100000-ev), float64(100000)), bE), float64(0.5)))
	ew = 0
	if base.B2i32(base.F64_le(de, float64(2.147483647e+09)) == ew)|base.B2i32(base.F64_ge(de, float64(-2.147483648e+09)) == ew) != 0 {
		goto a
	}
	ex = base.I32_trunc_sat_f64_s(de)
	goto cg
ch:
	df = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(ey)), float64(100000)), float64(0.5)))
	ez = 0
	if base.B2i32(base.F64_le(df, float64(2.147483647e+09)) == ez)|base.B2i32(base.F64_ge(df, float64(-2.147483648e+09)) == ez) != 0 {
		goto a
	}
	eA = base.I32_trunc_sat_f64_s(df)
	goto ci
cj:
	dg = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(eB)), float64(100000)), float64(0.5)))
	eC = 0
	if base.B2i32(base.F64_le(dg, float64(2.147483647e+09)) == eC)|base.B2i32(base.F64_ge(dg, float64(-2.147483648e+09)) == eC) != 0 {
		goto a
	}
	eD = base.I32_trunc_sat_f64_s(dg)
	goto ck
cl:
	dh = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(100000-eE)), float64(100000)), float64(0.5)))
	eF = 0
	if base.B2i32(base.F64_le(dh, float64(2.147483647e+09)) == eF)|base.B2i32(base.F64_ge(dh, float64(-2.147483648e+09)) == eF) != 0 {
		goto a
	}
	eG = base.I32_trunc_sat_f64_s(dh)
	goto cm
bz:
	di = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(ba), float64(32768)), base.F64_convert_i32_u(bd)), float64(0.5)))
	eI = 0
	if base.B2i32(base.F64_le(di, float64(2.147483647e+09)) == eI)|base.B2i32(base.F64_ge(di, float64(-2.147483648e+09)) == eI) != 0 {
		goto c
	}
	o = base.I32_trunc_sat_f64_s(di)
	goto bA
bB:
	dj = base.F64_floor(base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_u(bc), float64(32768)), base.F64_convert_i32_u(bd)), float64(0.5)))
	eJ = 0
	if base.B2i32(base.F64_le(dj, float64(2.147483647e+09)) == eJ)|base.B2i32(base.F64_ge(dj, float64(-2.147483648e+09)) == eJ) != 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_s(dj)
	goto bC
bD:
	A = 0
	goto bE
bF:
	be = -1
	goto bG
bH:
	aF = p + be
	bf = A
	aG = o
	goto p
bI:
	aF = p
	bf = A
	aG = o + be
	goto p
b:
	m.StepsLeft = b
	return
aC:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if jw&2 != 0 {
		goto e
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = jx | 2048
	goto e
q:
	e2 = 4352
	if af&e2 != e2 {
		v = af
		goto l
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+460)))
	bR = jG + jH*3
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(jI)
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(jJ)
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(jK)
	if base.B2i32(ae == 0)|base.B2i32(af&34078720 != 524288) != 0 {
		v = af
		goto l
	}
	e3 = ae & 3
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	e5 = 0
	if 4 <= uint32(ae) {
		goto cn
	}
	e9 = e5
co:
	fa = e3
	bh = e9 + e4
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	jU = jT ^ -1
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(jU)
	fb = 1
	fc = fa - fb
	if fc != 0 {
		fa = fc
		bh = bh + fb
		goto cp
	}
cq:
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	v = jV
	goto l
O:
	e1 = e0 & -8388993
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = e1
	af = e1
	goto q
cr:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jF & -8193
	e0 = u
	goto O
aD:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if ae == 0 {
		goto cr
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	eO = ae
	bO = jB
	eP = V
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if eQ != 255 {
		goto ct
	}
	bP = eP
cu:
	eR = 1
	eS = eO - eR
	if eS != 0 {
		eO = eS
		bO = bO + eR
		eP = bP
		goto cs
	}
	bQ = u & -8388609
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bQ
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = jC & -8193
	if bP != 0 {
		af = bQ
		goto q
	}
	e0 = bQ
	goto O
ct:
	if eQ != 0 {
		af = u
		goto q
	}
	bP = 1
	goto cu
aE:
	aH = u
	goto v
aH:
	eZ = 17
	G = aI * eZ
	H = aJ * eZ
	goto g
aG:
	eY = 85
	G = aI * eY
	H = aJ * eY
	goto g
aF:
	eX = 255
	G = aI * eX
	H = aJ * eX
	goto g
cn:
	bS = e5
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = bS + e4
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bg = -1
	jM = jL ^ bg
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(jM)
	e6 = aK + 1
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(e6))))
	jO = jN ^ bg
	*(*uint8)(unsafe.Add(a, uint32(e6))) = uint8(jO)
	e7 = aK + 2
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	jQ = jP ^ bg
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(jQ)
	e8 = aK + 3
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(e8))))
	jS = jR ^ bg
	*(*uint8)(unsafe.Add(a, uint32(e8))) = uint8(jS)
	bT = bS + 4
	if ae&65532 != bT {
		bS = bT
		goto cv
	}
	if e3 == 0 {
		goto cq
	}
	e9 = bT
	goto co
d:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if kz == 0 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	Fn16125(m, l0, 8449664)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16242(m, l0)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto b
	}
cy:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	iI = base.F64_convert_i32_s(bZ)
	dl = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), iI), float64(0.5)))
	if base.F64_ge(dl, float64(-2.147483648e+09)) != 0 {
		goto cz
	}
	fs = 0
cA:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ft <= 0 {
		goto cB
	}
	iJ = base.F64_convert_i32_u(ft)
	dm = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), iJ), float64(0.5)))
	if base.F64_ge(dm, float64(-2.147483648e+09)) != 0 {
		goto cC
	}
	fu = 0
cD:
	if base.F64_le(dm, float64(2.147483647e+09)) != 0 {
		goto cE
	}
	b0 = 0
cF:
	if bZ == 0 {
		goto P
	}
	dn = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), iJ), iI), float64(0.5)))
	fv = 0
	if base.B2i32(base.F64_le(dn, float64(2.147483647e+09)) == fv)|base.B2i32(base.F64_ge(dn, float64(-2.147483648e+09)) == fv) != 0 {
		goto P
	}
	aM = b0
	ah = base.I32_trunc_sat_f64_s(dn)
Q:
	if base.F64_le(dl, float64(2.147483647e+09)) != 0 {
		goto cG
	}
	bn = 0
cH:
	if uint32(ky) <= 8 {
		goto cI
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if kZ&2 != 0 {
		goto cJ
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+571)))
	b5 = k0
cK:
	if uint32((b5-1)&255) < 15 {
		goto cL
	}
	b6 = 0
cM:
	f1 = b6 & 255
	if uint32(f1) <= 5 {
		goto cN
	}
	f2 = f1
cO:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	f3 = k1 & 67109888
	if f3 != 0 {
		goto cP
	}
	f4 = b6
cQ:
	f5 = f4 & 255
	if 8 <= uint32(f5) {
		goto cR
	}
	E = f5
cS:
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = E
	if f3 != 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn16243(m, l0, l0+548, E, ah)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto b
	}
r:
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if lh&6291584 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn16243(m, l0, l0+564, E, bn)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn16243(m, l0, l0+560, E, aM)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto b
	}
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if an&128 != 0 {
		goto cU
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if an&6291456 != 0 {
		goto cV
	}
	hp = 0
cW:
	if base.B2i32(mz != 3)|hp != 0 {
		Q = an
		goto f
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	if a3 == 0 {
		goto R
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	if a3 != 1 {
		goto cX
	}
	hy = V
cY:
	ar = hq + hy*3
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(y+mM))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(mN)
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(y+mO))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+1)) = uint8(mP)
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(y+mQ))))
	*(*uint8)(unsafe.Add(a, uint32(ar)+2)) = uint8(mR)
R:
	cN = an & -8321
	goto aO
aI:
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	if uint32(kf-105001) < 4294957295 {
		goto d
	}
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(kg-105001) < 4294957295 {
		goto d
	}
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fd = kh
	goto aJ
aK:
	km = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(km-105001) < 4294957295 {
		goto d
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aL = kn
	goto aL
aM:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	bU = 0
	w = kp
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	bV = kq + bU
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if bm == 255 {
		goto S
	}
	if bm == 0 {
		goto c0
	}
	bW = 255
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bX = 128
	fj = fi*(bm^bW) + kr*bm + bX
	bY = 65280
	ag = 8
	ks = int32(uint32(int32(uint32(fj&bY)>>(uint(ag)%32))+fj) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ks)
	fk = w + 1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	fm = fh*(fl^bW) + fl*kt + bX
	ku = int32(uint32(int32(uint32(fm&bY)>>(uint(ag)%32))+fm) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(ku)
	fn = w + 2
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	fp = fg*(fo^bW) + fo*kv + bX
	kw = int32(uint32(int32(uint32(fp&bY)>>(uint(ag)%32))+fp) >> (uint(ag) % 32))
	*(*uint8)(unsafe.Add(a, uint32(fn))) = uint8(kw)
S:
	fq = bU + 1
	if ff != fq {
		bU = fq
		w = w + 3
		goto cZ
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	fr = kx
	goto aN
c0:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint32(w+2))) = uint8(fg)
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(fh)
	goto S
cw:
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	if kA == 0 {
		goto cy
	}
	goto cx
cz:
	fs = base.I32_trunc_sat_f64_s(dl)
	goto cA
cB:
	aM = bZ
	ah = 100000
	goto Q
cC:
	fu = base.I32_trunc_sat_f64_s(dm)
	goto cD
cE:
	b0 = fu
	goto cF
P:
	aM = b0
	ah = 0
	goto Q
cG:
	bn = fs
	goto cH
cI:
	m.StepsLeft = b - 1
	b1 = Fn16119(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+544)) = b1
	if uint32(ah-95000) <= 10000 {
		goto c1
	}
	aN = 0
	do = float64(0)
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aN-1) <= 253 {
		goto c3
	}
	fD = aN
c4:
	*(*uint8)(unsafe.Add(a, uint32(aN+b1))) = uint8(fD)
	fE = aN + 1
	if fE != 256 {
		aN = fE
		do = base.F64_add(do, float64(1))
		goto c2
	}
c5:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if kK&6291584 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	b2 = Fn16119(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+556)) = b2
	if uint32(bn-95000) <= 10000 {
		goto c6
	}
	aO = 0
	dp = float64(0)
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aO-1) <= 253 {
		goto c8
	}
	fM = aO
c9:
	*(*uint8)(unsafe.Add(a, uint32(aO+b2))) = uint8(fM)
	fN = aO + 1
	if fN != 256 {
		aO = fN
		dp = base.F64_add(dp, float64(1))
		goto c7
	}
da:
	m.StepsLeft = b - 1
	b3 = Fn16119(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+552)) = b3
	if uint32(aM-95000) <= 10000 {
		goto db
	}
	aP = 0
	dq = float64(0)
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aP-1) <= 253 {
		goto dd
	}
	fV = aP
de:
	*(*uint8)(unsafe.Add(a, uint32(aP+b3))) = uint8(fV)
	fW = aP + 1
	if fW != 256 {
		aP = fW
		dq = base.F64_add(dq, float64(1))
		goto dc
	}
	goto i
c1:
	ai = 7
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = ai + b1
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ai)
	fw = 1
	fx = 7
	I = ai - fx
	fy = 6
	kE = I + fy
	*(*uint8)(unsafe.Add(a, uint32(B-fw))) = uint8(kE)
	fz = 2
	fA = 5
	kF = I + fA
	*(*uint8)(unsafe.Add(a, uint32(B-fz))) = uint8(kF)
	fB = 3
	fC = 4
	kG = I + fC
	*(*uint8)(unsafe.Add(a, uint32(B-fB))) = uint8(kG)
	kH = I + fB
	*(*uint8)(unsafe.Add(a, uint32(B-fC))) = uint8(kH)
	kI = I + fz
	*(*uint8)(unsafe.Add(a, uint32(B-fA))) = uint8(kI)
	kJ = I + fw
	*(*uint8)(unsafe.Add(a, uint32(B-fy))) = uint8(kJ)
	*(*uint8)(unsafe.Add(a, uint32(B-fx))) = uint8(I)
	if ai != 255 {
		ai = ai + 8
		goto df
	}
	goto c5
c3:
	iK = float64(255)
	m.StepsLeft = b - 1
	nY = Fn24475(m, base.F64_div(do, iK), base.F64_mul(base.F64_convert_i32_s(ah), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	fD = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nY, iK), float64(0.5))))
	goto c4
c6:
	aj = 7
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aj + b2
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aj)
	fF = 1
	fG = 7
	J = aj - fG
	fH = 6
	kM = J + fH
	*(*uint8)(unsafe.Add(a, uint32(C-fF))) = uint8(kM)
	fI = 2
	fJ = 5
	kN = J + fJ
	*(*uint8)(unsafe.Add(a, uint32(C-fI))) = uint8(kN)
	fK = 3
	fL = 4
	kO = J + fL
	*(*uint8)(unsafe.Add(a, uint32(C-fK))) = uint8(kO)
	kP = J + fK
	*(*uint8)(unsafe.Add(a, uint32(C-fL))) = uint8(kP)
	kQ = J + fI
	*(*uint8)(unsafe.Add(a, uint32(C-fJ))) = uint8(kQ)
	kR = J + fF
	*(*uint8)(unsafe.Add(a, uint32(C-fH))) = uint8(kR)
	*(*uint8)(unsafe.Add(a, uint32(C-fG))) = uint8(J)
	if aj != 255 {
		aj = aj + 8
		goto dg
	}
	goto da
c8:
	iL = float64(255)
	m.StepsLeft = b - 1
	nZ = Fn24475(m, base.F64_div(dp, iL), base.F64_mul(base.F64_convert_i32_s(bn), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	fM = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(nZ, iL), float64(0.5))))
	goto c9
db:
	ak = 7
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = ak + b3
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ak)
	fO = 1
	fP = 7
	K = ak - fP
	fQ = 6
	kT = K + fQ
	*(*uint8)(unsafe.Add(a, uint32(D-fO))) = uint8(kT)
	fR = 2
	fS = 5
	kU = K + fS
	*(*uint8)(unsafe.Add(a, uint32(D-fR))) = uint8(kU)
	fT = 3
	fU = 4
	kV = K + fU
	*(*uint8)(unsafe.Add(a, uint32(D-fT))) = uint8(kV)
	kW = K + fT
	*(*uint8)(unsafe.Add(a, uint32(D-fU))) = uint8(kW)
	kX = K + fR
	*(*uint8)(unsafe.Add(a, uint32(D-fS))) = uint8(kX)
	kY = K + fO
	*(*uint8)(unsafe.Add(a, uint32(D-fQ))) = uint8(kY)
	*(*uint8)(unsafe.Add(a, uint32(D-fP))) = uint8(K)
	if base.B2i32(ak == 255) == 0 {
		ak = ak + 8
		goto dh
	}
	goto i
dd:
	iM = float64(255)
	m.StepsLeft = b - 1
	n0 = Fn24475(m, base.F64_div(dq, iM), base.F64_mul(base.F64_convert_i32_s(aM), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	fV = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n0, iM), float64(0.5))))
	goto de
cJ:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+570)))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+569)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+568)))
	if uint32(fZ) < uint32(fY) {
		goto di
	}
	b4 = fZ
dj:
	if uint32(b4) < uint32(fX) {
		goto dk
	}
	f0 = b4
dl:
	b5 = f0
	goto cK
di:
	b4 = fY
	goto dj
dk:
	f0 = fX
	goto dl
cL:
	b6 = 16 - b5
	goto cM
cN:
	f2 = 5
	goto cO
cP:
	f4 = f2
	goto cQ
cR:
	E = 8
	goto cS
cT:
	e = 8 - E
	m.StepsLeft = b - 1
	g = Fn16118(m, l0, int32(4)<<(uint(e)%32))
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = g
	b7 = g
	b8 = 1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	k3 = Fn16119(m, l0, 512)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = k3
	if int32(uint32(b8)>>(uint(e)%32)) == 0 {
		b7 = b7 + 4
		b8 = b8 + 1
		goto dm
	}
	dr = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(ah)), float64(0.5)))
	if base.F64_ge(dr, float64(-2.147483648e+09)) != 0 {
		goto dn
	}
	iN = float64(0)
do:
	if base.F64_le(dr, float64(2.147483647e+09)) != 0 {
		goto dp
	}
	iO = float64(0)
dq:
	q = int32(base.Ui32(int32(255)) >> (uint(E) % 32))
	al = 0
	b9 = V
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = b9 * 257
	ca = 65535
	iP = float64(65535)
	m.StepsLeft = b - 1
	n1 = Fn24475(m, base.F64_div(base.F64_convert_i32_u(am&ca+128), iP), iO)
	a = m.M
	b = m.StepsLeft
	f6 = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n1, iP), float64(0.5)))) & ca
	bo = base.I32_div_u_s(f6<<(uint(16-E)%32)-f6+32768, ca)
	if uint32(al) <= uint32(bo) {
		goto ds
	}
	N = al
dt:
	gf = b9 + 1
	if gf != 255 {
		al = N
		b9 = gf
		goto dr
	}
	cd = int32(256) << (uint(e) % 32)
	if uint32(cd) <= uint32(N) {
		goto r
	}
	gg = (0 - N) & 3
	if gg != 0 {
		goto du
	}
	gk = N
dv:
	if 4294967292 < uint32(N-cd) {
		goto r
	}
	O = gk
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 2
	lc = *(*int32)(unsafe.Add(a, uint32(g+O&q<<(uint(aS)%32))))
	aT = 1
	br = 65535
	*(*uint16)(unsafe.Add(a, uint32(lc+int32(uint32(O)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gl = O + aT
	ld = *(*int32)(unsafe.Add(a, uint32(g+gl&q<<(uint(aS)%32))))
	*(*uint16)(unsafe.Add(a, uint32(ld+int32(uint32(gl)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gm = O + aS
	le = *(*int32)(unsafe.Add(a, uint32(g+gm&q<<(uint(aS)%32))))
	*(*uint16)(unsafe.Add(a, uint32(le+int32(uint32(gm)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gn = O + 3
	lf = *(*int32)(unsafe.Add(a, uint32(g+gn&q<<(uint(aS)%32))))
	*(*uint16)(unsafe.Add(a, uint32(lf+int32(uint32(gn)>>(uint(e)%32))<<(uint(aT)%32)))) = uint16(br)
	gp = O + 4
	if gp != cd {
		O = gp
		goto dw
	}
	goto r
dn:
	iN = base.F64_mul(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dr)), float64(1e-05))
	goto do
dp:
	iO = iN
	goto dq
ds:
	f7 = bo - al
	f8 = (f7 + 1) & 3
	if f8 != 0 {
		goto dx
	}
	gc = al
dy:
	if 3 <= uint32(f7) {
		goto dz
	}
dA:
	N = bo + 1
	goto dt
dx:
	bp = al
	f9 = f8
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(g+bp&q<<2)))
	cb = 1
	*(*uint16)(unsafe.Add(a, uint32(k5+int32(uint32(bp)>>(uint(e)%32))<<(uint(cb)%32)))) = uint16(am)
	ga = bp + cb
	gb = f9 - cb
	if gb != 0 {
		bp = ga
		f9 = gb
		goto dB
	}
	gc = ga
	goto dy
dz:
	L = gc
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 2
	k6 = *(*int32)(unsafe.Add(a, uint32(g+L&q<<(uint(aQ)%32))))
	aR = 1
	*(*uint16)(unsafe.Add(a, uint32(k6+int32(uint32(L)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	gd = L + aR
	k7 = *(*int32)(unsafe.Add(a, uint32(g+gd&q<<(uint(aQ)%32))))
	*(*uint16)(unsafe.Add(a, uint32(k7+int32(uint32(gd)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	ge = L + aQ
	k8 = *(*int32)(unsafe.Add(a, uint32(g+ge&q<<(uint(aQ)%32))))
	*(*uint16)(unsafe.Add(a, uint32(k8+int32(uint32(ge)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	cc = L + 3
	k9 = *(*int32)(unsafe.Add(a, uint32(g+cc&q<<(uint(aQ)%32))))
	*(*uint16)(unsafe.Add(a, uint32(k9+int32(uint32(cc)>>(uint(e)%32))<<(uint(aR)%32)))) = uint16(am)
	if cc != bo {
		L = L + 4
		goto dC
	}
	goto dA
du:
	bq = N
	gh = gg
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = *(*int32)(unsafe.Add(a, uint32(g+bq&q<<2)))
	ce = 1
	lb = 65535
	*(*uint16)(unsafe.Add(a, uint32(la+int32(uint32(bq)>>(uint(e)%32))<<(uint(ce)%32)))) = uint16(lb)
	gi = bq + ce
	gj = gh - ce
	if gj != 0 {
		bq = gi
		gh = gj
		goto dD
	}
	gk = gi
	goto dv
cU:
	if an&6291456 != 0 {
		goto dE
	}
dF:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if ll == 3 {
		goto dG
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	switch l7 - 1 {
	case 0:
		goto dH
	case 1:
		goto dI
	case 2:
		goto dJ
	default:
	}
	m.StepsLeft = b - 1
	Fn16123(m, l0, 8693847)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	m.StepsLeft = b - 1
	Fn16125(m, l0, 8409311)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto b
	}
	goto dF
dG:
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+424)))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	cf = 100000
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+452)))
	switch ln - 1 {
	case 0:
		goto dK
	case 1:
		goto dL
	case 2:
		goto dM
	default:
		ao = cf
		ap = cf
	}
T:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	if uint32(ap-105001) < 4294957295 {
		goto dN
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	ck = lw
	cl = bs
	cm = lx
dO:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	if uint32(ao-105001) < 4294957295 {
		goto dP
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+466)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+464)))
	cp = ly
	cq = bt
	cr = ck
	cs = lz
	ct = cl
	cu = cm
U:
	if gq != 0 {
		goto dQ
	}
dR:
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	gU = l5 & -8321
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = gU
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = l6 & -8193
	Q = gU
	goto f
dM:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	ds = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(lv)), float64(0.5)))
	if base.F64_ge(ds, float64(-2.147483648e+09)) != 0 {
		goto dS
	}
	gu = 0
dT:
	if base.F64_le(ds, float64(2.147483647e+09)) != 0 {
		goto dU
	}
	gv = 0
dV:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	gy = 0
	if base.B2i32(gw == gy)|base.B2i32(gx == gy) != 0 {
		goto V
	}
	dt = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(gw)), base.F64_convert_i32_s(gx)), float64(0.5)))
	gz = 0
	if base.B2i32(base.F64_le(dt, float64(2.147483647e+09)) == gz)|base.B2i32(base.F64_ge(dt, float64(-2.147483648e+09)) == gz) != 0 {
		goto V
	}
	gA = base.I32_trunc_sat_f64_s(dt)
dW:
	ao = gv
	ap = gA
	goto T
dK:
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	ao = lu
	ap = cf
	goto T
dL:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(cg+gr))))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(cg+gs))))
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(cg+gt))))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(gr+ch))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ch+gs))))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ch+gt))))
	cp = lo
	cq = lq
	cr = ls
	cs = lp
	ct = lt
	cu = lr
	goto U
dS:
	gu = base.I32_trunc_sat_f64_s(ds)
	goto dT
dU:
	gv = gu
	goto dV
V:
	gA = 0
	goto dW
dN:
	if uint32(bs-1) <= 253 {
		goto dX
	}
	gB = bs
dY:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if uint32(ci-1) <= 253 {
		goto dZ
	}
	gC = ci
d0:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if uint32(cj-1) <= 253 {
		goto d1
	}
	gD = cj
d2:
	ck = gC & 255
	cl = gB & 255
	cm = gD & 255
	goto dO
dX:
	iQ = float64(255)
	m.StepsLeft = b - 1
	n2 = Fn24475(m, base.F64_div(base.F64_convert_i32_u(bs), iQ), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gB = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n2, iQ), float64(0.5))))
	goto dY
dZ:
	iR = float64(255)
	m.StepsLeft = b - 1
	n3 = Fn24475(m, base.F64_div(base.F64_convert_i32_u(ci), iR), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gC = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n3, iR), float64(0.5))))
	goto d0
d1:
	iS = float64(255)
	m.StepsLeft = b - 1
	n4 = Fn24475(m, base.F64_div(base.F64_convert_i32_u(cj), iS), base.F64_mul(base.F64_convert_i32_s(ap), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gD = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n4, iS), float64(0.5))))
	goto d2
dP:
	if uint32(bt-1) <= 253 {
		goto d3
	}
	gE = bt
d4:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if uint32(cn-1) <= 253 {
		goto d5
	}
	gF = cn
d6:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if uint32(co-1) <= 253 {
		goto d7
	}
	gG = co
d8:
	cp = gG & 255
	cq = gE & 255
	cr = ck
	cs = gF & 255
	ct = cl
	cu = cm
	goto U
d3:
	iT = float64(255)
	m.StepsLeft = b - 1
	n5 = Fn24475(m, base.F64_div(base.F64_convert_i32_u(bt), iT), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gE = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n5, iT), float64(0.5))))
	goto d4
d5:
	iU = float64(255)
	m.StepsLeft = b - 1
	n6 = Fn24475(m, base.F64_div(base.F64_convert_i32_u(cn), iU), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gF = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n6, iU), float64(0.5))))
	goto d6
d7:
	iV = float64(255)
	m.StepsLeft = b - 1
	n7 = Fn24475(m, base.F64_div(base.F64_convert_i32_u(co), iV), base.F64_mul(base.F64_convert_i32_s(ao), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	gG = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n7, iV), float64(0.5))))
	goto d8
dQ:
	cv = 255
	bu = 0
	d = lm
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if uint32(lA) <= uint32(bu) {
		goto W
	}
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	aU = lB + bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if bv == 255 {
		goto W
	}
	if bv == 0 {
		goto ea
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lC))))
	gH = lD * bv
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+221)))
	if lE&32 != 0 {
		goto eb
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	x = 255
	cB = 128
	gK = (bv^x)*(cq&cv) + gH + cB
	aq = 8
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(int32(uint32(gK)>>(uint(aq)%32))&x+gK)>>(uint(aq)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(lR)
	gL = d + 1
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lS))))
	gN = (gM^x)*(cs&cv) + gM*lT + cB
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(int32(uint32(gN)>>(uint(aq)%32))&x+gN)>>(uint(aq)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(gL))) = uint8(lU)
	gO = d + 2
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lV))))
	gQ = (gP^x)*(cp&cv) + gP*lW + cB
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(cA+int32(uint32(int32(uint32(gQ)>>(uint(aq)%32))&x+gQ)>>(uint(aq)%32))&x))))
	*(*uint8)(unsafe.Add(a, uint32(gO))) = uint8(lX)
s:
	gT = bu + 1
	if gq != gT {
		bu = gT
		d = d + 3
		goto d9
	}
	goto dR
W:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(cC+lY))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(lZ)
	gR = d + 1
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+l1))))
	*(*uint8)(unsafe.Add(a, uint32(gR))) = uint8(l2)
	gS = d + 2
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+l3))))
	*(*uint8)(unsafe.Add(a, uint32(gS))) = uint8(l4)
	goto s
ea:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(cr)
	goto s
eb:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+552))
	cx = 128
	cy = 65535
	cz = 255
	lF = base.I32_div_u_s((gH+cx)&cy, cz)
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(cw+lF))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(lG)
	gI = d + 1
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lI))))
	lK = base.I32_div_u_s((lH*lJ+cx)&cy, cz)
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(cw+lK))))
	*(*uint8)(unsafe.Add(a, uint32(gI))) = uint8(lL)
	gJ = d + 2
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(aV+lN))))
	lP = base.I32_div_u_s((lM*lO+cx)&cy, cz)
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cw+lP))))
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(lQ)
	goto s
t:
	mc = base.B2i32(uint32(f-105001) < 4294957295)
	md = base.B2i32(uint32(h-105001) < 4294957295)
	if uint32(f-105001) < 4294957295 {
		goto ec
	}
ed:
	if uint32(h-105001) < 4294957295 {
		goto ee
	}
ef:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	mi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	if k != mi {
		goto X
	}
	mj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	if k != mj {
		goto X
	}
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	if k == mk {
		goto eg
	}
X:
	if uint32(f-105001) < 4294957295 {
		goto eh
	}
ei:
	if md == 0 {
		goto Y
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+462)))
	hj = a0 - 1
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mr == 8 {
		goto ej
	}
	if 65533 < uint32(hj) {
		cI = a0
		goto Z
	}
	i7 = float64(65535)
	m.StepsLeft = b - 1
	oj = Fn24475(m, base.F64_div(base.F64_convert_i32_u(a0), i7), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cI = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oj, i7), float64(0.5))))
Z:
	ms = cI & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(ms)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	hl = a1 - 1
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mt == 8 {
		goto ek
	}
	if 65533 < uint32(hl) {
		cJ = a1
		goto aa
	}
	i9 = float64(65535)
	m.StepsLeft = b - 1
	ol = Fn24475(m, base.F64_div(base.F64_convert_i32_u(a1), i9), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cJ = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ol, i9), float64(0.5))))
aa:
	mu = cJ & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(mu)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	hn = a2 - 1
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mv == 8 {
		goto el
	}
	if 65533 < uint32(hn) {
		cK = a2
		goto ab
	}
	jb = float64(65535)
	m.StepsLeft = b - 1
	on = Fn24475(m, base.F64_div(base.F64_convert_i32_u(a2), jb), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cK = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(on, jb), float64(0.5))))
ab:
	mw = cK & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(mw)
Y:
	mx = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+452)) = uint8(mx)
	my = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	Q = my
	goto f
dH:
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	f = mb
	h = 100000
	goto t
dJ:
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	dw = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l9)), float64(0.5)))
	if base.F64_ge(dw, float64(-2.147483648e+09)) != 0 {
		goto em
	}
	g2 = 0
en:
	if base.F64_le(dw, float64(2.147483647e+09)) != 0 {
		goto eo
	}
	g3 = 0
ep:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	g6 = 0
	if base.B2i32(g4 == g6)|base.B2i32(g5 == g6) != 0 {
		goto ac
	}
	dx = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(g4)), base.F64_convert_i32_s(g5)), float64(0.5)))
	g7 = 0
	if base.B2i32(base.F64_le(dx, float64(2.147483647e+09)) == g7)|base.B2i32(base.F64_ge(dx, float64(-2.147483648e+09)) == g7) != 0 {
		goto ac
	}
	g8 = base.I32_trunc_sat_f64_s(dx)
eq:
	f = g3
	h = g8
	goto t
dI:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	du = base.F64_floor(base.F64_add(base.F64_div(float64(1e+10), base.F64_convert_i32_s(l8)), float64(0.5)))
	if base.F64_ge(du, float64(-2.147483648e+09)) != 0 {
		goto er
	}
	gV = 0
es:
	if base.F64_le(du, float64(2.147483647e+09)) != 0 {
		goto et
	}
	gW = 0
eu:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	gZ = 0
	if base.B2i32(gX == gZ)|base.B2i32(gY == gZ) != 0 {
		goto ad
	}
	dv = base.F64_floor(base.F64_add(base.F64_div(base.F64_div(float64(1e+15), base.F64_convert_i32_s(gX)), base.F64_convert_i32_s(gY)), float64(0.5)))
	g0 = 0
	if base.B2i32(base.F64_le(dv, float64(2.147483647e+09)) == g0)|base.B2i32(base.F64_ge(dv, float64(-2.147483648e+09)) == g0) != 0 {
		goto ad
	}
	g1 = base.I32_trunc_sat_f64_s(dv)
ev:
	f = gW
	h = g1
	goto t
er:
	gV = base.I32_trunc_sat_f64_s(du)
	goto es
et:
	gW = gV
	goto eu
ad:
	g1 = 0
	goto ev
em:
	g2 = base.I32_trunc_sat_f64_s(dw)
	goto en
eo:
	g3 = g2
	goto ep
ac:
	g8 = 0
	goto eq
ec:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	g9 = aW - 1
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if me == 8 {
		goto ew
	}
	if 65533 < uint32(g9) {
		cD = aW
		goto ae
	}
	iX = float64(65535)
	m.StepsLeft = b - 1
	n9 = Fn24475(m, base.F64_div(base.F64_convert_i32_u(aW), iX), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cD = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n9, iX), float64(0.5))))
ae:
	mf = cD & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(mf)
	goto ed
ew:
	if uint32(g9) <= 253 {
		goto ex
	}
	ha = aW
ey:
	cD = ha & 255
	goto ae
ex:
	iW = float64(255)
	m.StepsLeft = b - 1
	n8 = Fn24475(m, base.F64_div(base.F64_convert_i32_u(aW), iW), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	ha = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(n8, iW), float64(0.5))))
	goto ey
ee:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+468)))
	hb = aX - 1
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mg == 8 {
		goto ez
	}
	if 65533 < uint32(hb) {
		cE = aX
		goto af
	}
	iZ = float64(65535)
	m.StepsLeft = b - 1
	ob = Fn24475(m, base.F64_div(base.F64_convert_i32_u(aX), iZ), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cE = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ob, iZ), float64(0.5))))
af:
	mh = cE & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+468)) = uint16(mh)
	goto ef
ez:
	if uint32(hb) <= 253 {
		goto eA
	}
	hc = aX
eB:
	cE = hc & 255
	goto af
eA:
	iY = float64(255)
	m.StepsLeft = b - 1
	oa = Fn24475(m, base.F64_div(base.F64_convert_i32_u(aX), iY), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hc = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oa, iY), float64(0.5))))
	goto eB
eg:
	*(*uint16)(unsafe.Add(a, uint32(l0)+466)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l0)+464)) = uint16(k)
	*(*uint16)(unsafe.Add(a, uint32(l0)+462)) = uint16(k)
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+478)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(cL)
	*(*uint16)(unsafe.Add(a, uint32(l0)+474)) = uint16(cL)
	*(*uint16)(unsafe.Add(a, uint32(l0)+472)) = uint16(cL)
	goto Y
eh:
	hd = k - 1
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if ml == 8 {
		goto eC
	}
	if 65533 < uint32(hd) {
		cF = k
		goto ag
	}
	i1 = float64(65535)
	m.StepsLeft = b - 1
	od = Fn24475(m, base.F64_div(base.F64_convert_i32_u(k), i1), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cF = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(od, i1), float64(0.5))))
ag:
	mm = cF & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+472)) = uint16(mm)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+464)))
	hf = aY - 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mn == 8 {
		goto eD
	}
	if 65533 < uint32(hf) {
		cG = aY
		goto ah
	}
	i3 = float64(65535)
	m.StepsLeft = b - 1
	of = Fn24475(m, base.F64_div(base.F64_convert_i32_u(aY), i3), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cG = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(of, i3), float64(0.5))))
ah:
	mo = cG & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+474)) = uint16(mo)
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+466)))
	hh = aZ - 1
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if mp == 8 {
		goto eE
	}
	if 65533 < uint32(hh) {
		cH = aZ
		goto ai
	}
	i5 = float64(65535)
	m.StepsLeft = b - 1
	oh = Fn24475(m, base.F64_div(base.F64_convert_i32_u(aZ), i5), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	cH = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oh, i5), float64(0.5))))
ai:
	mq = cH & 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(mq)
	goto ei
eC:
	if uint32(hd) <= 253 {
		goto eF
	}
	he = k
eG:
	cF = he & 255
	goto ag
eF:
	i0 = float64(255)
	m.StepsLeft = b - 1
	oc = Fn24475(m, base.F64_div(base.F64_convert_i32_u(k), i0), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	he = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oc, i0), float64(0.5))))
	goto eG
eD:
	if uint32(hf) <= 253 {
		goto eH
	}
	hg = aY
eI:
	cG = hg & 255
	goto ah
eH:
	i2 = float64(255)
	m.StepsLeft = b - 1
	oe = Fn24475(m, base.F64_div(base.F64_convert_i32_u(aY), i2), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hg = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oe, i2), float64(0.5))))
	goto eI
eE:
	if uint32(hh) <= 253 {
		goto eJ
	}
	hi = aZ
eK:
	cH = hi & 255
	goto ai
eJ:
	i4 = float64(255)
	m.StepsLeft = b - 1
	og = Fn24475(m, base.F64_div(base.F64_convert_i32_u(aZ), i4), base.F64_mul(base.F64_convert_i32_s(f), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hi = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(og, i4), float64(0.5))))
	goto eK
ej:
	if uint32(hj) <= 253 {
		goto eL
	}
	hk = a0
eM:
	cI = hk & 255
	goto Z
eL:
	i6 = float64(255)
	m.StepsLeft = b - 1
	oi = Fn24475(m, base.F64_div(base.F64_convert_i32_u(a0), i6), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hk = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(oi, i6), float64(0.5))))
	goto eM
ek:
	if uint32(hl) <= 253 {
		goto eN
	}
	hm = a1
eO:
	cJ = hm & 255
	goto aa
eN:
	i8 = float64(255)
	m.StepsLeft = b - 1
	ok = Fn24475(m, base.F64_div(base.F64_convert_i32_u(a1), i8), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	hm = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(ok, i8), float64(0.5))))
	goto eO
el:
	if uint32(hn) <= 253 {
		goto eP
	}
	ho = a2
eQ:
	cK = ho & 255
	goto ab
eP:
	ja = float64(255)
	m.StepsLeft = b - 1
	om = Fn24475(m, base.F64_div(base.F64_convert_i32_u(a2), ja), base.F64_mul(base.F64_convert_i32_s(h), float64(1e-05)))
	a = m.M
	b = m.StepsLeft
	ho = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_add(base.F64_mul(om, ja), float64(0.5))))
	goto eQ
cV:
	hp = an & 4096
	goto cW
cX:
	hr = 1
	cM = V
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = hq + cM
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(y+mA))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(mB)
	hs = P + 1
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(y+mC))))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(mD)
	ht = P + 2
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(y+mE))))
	*(*uint8)(unsafe.Add(a, uint32(ht))) = uint8(mF)
	hu = P + 3
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(y+mG))))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(mH)
	hv = P + 4
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(y+mI))))
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(mJ)
	hw = P + 5
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(y+mK))))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(mL)
	hx = cM + 6
	if int32(uint32(a3)>>(uint(hr)%32))*6 != hx {
		cM = hx
		goto eR
	}
	if a3&hr == 0 {
		goto R
	}
	hy = a3 & 65534
	goto cY
aP:
	bw = hA & 65535
	R = hC
	hE = hD
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	mU = int32(uint32(mT) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(mU)
	hF = R + 3
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	mW = int32(uint32(mV) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hF))) = uint8(mW)
	hG = R + 6
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	mY = int32(uint32(mX) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hG))) = uint8(mY)
	hH = R + 9
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	m0 = int32(uint32(mZ) >> (uint(bw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hH))) = uint8(m0)
	cO = hE + 4
	if i&65532 != cO {
		R = R + 12
		hE = cO
		goto eS
	}
	if hB == 0 {
		goto A
	}
	hI = cO
	goto aQ
aS:
	by = hM & 65535
	S = hO + 10
	hQ = hP
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	m4 = int32(uint32(m3) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(m4)
	hR = S - 9
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	m6 = int32(uint32(m5) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hR))) = uint8(m6)
	hS = S - 6
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(hS))))
	m8 = int32(uint32(m7) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hS))) = uint8(m8)
	hT = S - 3
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	na = int32(uint32(m9) >> (uint(by) % 32))
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(na)
	cP = hQ + 4
	if i&65532 != cP {
		S = S + 12
		hQ = cP
		goto eT
	}
	if hN == 0 {
		goto B
	}
	hU = cP
	goto aT
aV:
	bA = hY & 65535
	h2 = h1
	T = h0 + 11
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	ne = int32(uint32(nd) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ne)
	h3 = T - 9
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(h3))))
	ng = int32(uint32(nf) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h3))) = uint8(ng)
	h4 = T - 6
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	ni = int32(uint32(nh) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h4))) = uint8(ni)
	h5 = T - 3
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	nk = int32(uint32(nj) >> (uint(bA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h5))) = uint8(nk)
	cQ = h2 + 4
	if i&65532 != cQ {
		h2 = cQ
		T = T + 12
		goto eU
	}
	if hZ == 0 {
		goto h
	}
	h6 = cQ
	goto aW
aY:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if ia&2 != 0 {
		goto eV
	}
	ib = int32(uint32(h9+7) >> 3)
eW:
	*(*int32)(unsafe.Add(a, uint32(l0)+368)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[3]))))
	no = int32(*(*uint8)(unsafe.Add(a, uint32(id)+uint32(_consts[4]))))
	np = base.I32_div_u_s(ic+ie+(no^-1), ie)
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = np
	ih = ic
	as = ia
	goto aZ
eV:
	ib = h9
	goto eW
a0:
	ij = 8
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	if uint32(ns) < uint32(ij) {
		goto eX
	}
	ik = ii
eY:
	cR = ik
	goto a1
eX:
	ik = ij
	goto eY
a2:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	switch nt {
	case 0:
		goto eZ
	default:
		au = at
	case 2:
		goto e0
	case 3:
		goto e1
	}
j:
	if as&512 == 0 {
		U = au
		goto m
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	U = au << (uint(base.B2i32(uint32(ny) < 16)) % 32)
	goto m
e0:
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if nw == 0 {
		au = at
		goto j
	}
	nx = base.I32_div_u_s(cR&255<<2, int32(3))
	au = nx
	goto j
eZ:
	im = 8
	if uint32(at) <= uint32(im) {
		goto e2
	}
	in = at
e3:
	nv = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	au = in << (uint(base.B2i32(nv != 0)) % 32)
	goto j
e1:
	nu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if nu != 0 {
		goto e4
	}
	il = 24
e5:
	au = il
	goto j
e4:
	il = 32
	goto e5
e2:
	in = im
	goto e3
a4:
	iq = 32
	if uint32(iq) < uint32(U) {
		goto e6
	}
	ir = iq
e7:
	av = ir
	goto n
a3:
	if uint32(U) < 9 {
		goto e8
	}
	ip = 32
e9:
	av = ip
	goto n
e8:
	ip = 16
	goto e9
e6:
	ir = 64
	goto e7
a5:
	if uint32(av) <= 8 {
		goto fa
	}
	if cS == 6 {
		goto fb
	}
	iu = 48
fc:
	aw = iu
	goto o
a6:
	is = 32
	goto a7
fa:
	if cS == 6 {
		goto fd
	}
	it = 24
fe:
	aw = it
	goto o
fd:
	it = 32
	goto fe
fb:
	iu = 64
	goto fc
a8:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+213)))
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	iv = nB * nC
	if uint32(aw) < uint32(iv) {
		goto ff
	}
	iw = aw
fg:
	ax = iw
	goto a9
ff:
	iw = iv
	goto fg
ba:
	iy = ix * int32(uint32(ax)>>(uint(cU)%32))
	goto bb
bc:
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	m.StepsLeft = b - 1
	Fn16117(m, l0, nF)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto b
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	m.StepsLeft = b - 1
	Fn16117(m, l0, nH)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto b
	}
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+764)) = iz
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = iz
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	if nJ != 0 {
		goto fh
	}
	m.StepsLeft = b - 1
	nM = Fn16119(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto b
	}
	iA = nM
fi:
	*(*int32)(unsafe.Add(a, uint32(l0)+764)) = iA
	m.StepsLeft = b - 1
	iB = Fn16119(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = iB
	*(*int32)(unsafe.Add(a, uint32(l0)+816)) = a4
	iC = 32
	iD = -16
	iE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = (iB+iC)&iD - iE
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = (nP+iC)&iD - iE
	goto bd
fh:
	m.StepsLeft = b - 1
	nK = Fn16118(m, l0, a4)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto b
	}
	iA = nK
	goto fi
fj:
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	m.StepsLeft = b - 1
	Fn16123(m, l0, nW)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
be:
	iG = iF + 1
	if iG != 0 {
		goto fk
	}
fl:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if iH != 0 {
		goto fm
	}
aj:
	m.StepsLeft = b - 1
	nS = Fn16191(m, l0, 1229209940)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto b
	}
	if nS != 0 {
		goto fj
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = nU | 64
	m.StepsLeft = b
	return
fk:
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	base.MemoryFill(m, nQ, int32(0), iG)
	goto fl
fm:
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	m.StepsLeft = b - 1
	Fn16117(m, l0, iH)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto b
	}
	goto aj
	goto aj
}
func Fn16709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, D7, h, n, jQ, g, jR, r, bm, D8, jS, D9, Ea, Eb, Ec, jT int32
	var jU, el, em, Ed, Ee, jV, jW, jX, Ef, Eg, ap, U, aq, F, jY, jZ int32
	var Eh, j0, q, k, Ei, bn, en, Ej, Ek, l, j1, aF, j2, j3, j4, El int32
	var Em, j5, En, j6, eo, bo, Eo, j7, ep, G, Ep, j8, Eq, j9, ka, eq int32
	var er, es, kb, kc, kd, ke, V, et, kf, eu, kg, ev, Er, kh, ki, ew int32
	var kj, ex, ey, kk, bp, bq, Es, ez, Et, kl, Eu, km, Ev, kn, ko, kp int32
	var kq, eA, kr, ks, Ew, Ex, kt, Ey, ku, kv, eB, eC, eD, kw, kx, ky int32
	var kz, W, eE, kA, eF, kB, eG, Ez, kC, kD, eH, kE, eI, eJ, kF, br int32
	var bs, EA, eK, EB, kG, EC, kH, ED, kI, kJ, kK, eL, eM, kL, kM, EE int32
	var eN, bt, kN, kO, kP, kQ, kR, eO, kS, kT, kU, kV, kW, eP, kX, kY int32
	var kZ, eQ, bu, k0, k1, bv, k2, X, k3, Y, EF, eR, EG, k4, EH, k5 int32
	var EI, k6, EJ, k7, EK, k8, EL, k9, la, lb, lc, ld, le, eS, lf, lg int32
	var bw, bx, eT, lh, li, lj, lk, ll, aG, lm, au, eU, eV, EM, EN, EO int32
	var z, av, ln, EP, aH, by, EQ, H, aI, ER, eW, bz, lo, eX, lp, lq int32
	var lr, ls, lt, eY, lu, lv, lw, lx, ly, lz, eZ, lA, e0, lB, aw, ax int32
	var lC, lD, lE, lF, e1, lG, lH, lI, lJ, lK, lL, lM, lN, e2, e3, ES int32
	var bA, lO, bB, lP, lQ, bC, e4, bD, e5, lR, lS, e6, bE, e7, lT, lU int32
	var c, e8, lV, f, lW, o, e9, aJ, lX, lY, fa, fb, ET, EU, d, bF int32
	var ay, aK, e, EV, w, EW, EX, I, lZ, bG, l4, l5, bH, l6, bI, fc int32
	var l7, az, bJ, l8, l9, fd, EY, ma, aA, mb, mc, fe, EZ, md, aL, ff int32
	var me, E0, mf, mg, E1, mh, mi, fg, E2, mj, bK, mk, ml, bL, fh, i int32
	var mm, fi, mn, mo, mp, mq, bM, bN, mr, ms, mt, mu, bO, aM, mv, fj int32
	var mw, fk, mx, aN, bP, bQ, my, bR, mz, mA, mB, mC, mD, mE, fl, mF int32
	var mG, mH, mI, fm, bS, mJ, fn, mK, mL, mM, mN, mO, mP, fo, mQ, mR int32
	var mS, mT, mU, fp, fq, mV, fr, mW, E3, bT, mX, bU, mY, mZ, fs, E4 int32
	var m0, m1, aO, s, m2, m3, bV, aP, m4, ft, m5, fu, m6, aQ, bW, bX int32
	var m7, m8, bY, m9, na, nb, nc, nd, ne, bZ, nf, fv, fw, fx, b0, ng int32
	var nh, ni, nj, nk, nl, nm, nn, fy, no, np, nq, fz, nr, ns, nt, nu int32
	var fA, fB, nv, b1, fC, fD, nw, nx, ny, nz, nA, nB, nC, fE, nD, nE int32
	var nF, nG, nH, nI, nJ, fF, nK, nL, b2, fG, nM, fH, nN, fI, nO, nP int32
	var fJ, nQ, b3, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, fK, n1, E5 int32
	var fL, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, fM, oe, of int32
	var fN, og, E6, E7, fO, E8, aR, b4, oh, fP, oi, E9, fQ, fR, oj, Fa int32
	var J, ok, ol, fS, om, b5, fT, on, fU, oo, op, oq, or, Fb, Fc, os int32
	var fV, fW, fX, fY, ot, ou, Fd, Fe, ov, fZ, b6, ow, ox, oy, f0, oz int32
	var b7, f1, oA, f2, oB, oC, oD, oE, oF, oG, oH, Ff, oI, Fg, Fh, Fi int32
	var aS, oJ, Fj, Fk, oK, oL, oM, f3, Fl, oN, b8, b9, ca, oO, f4, oP int32
	var oQ, oR, f5, oS, oT, oU, oV, oW, f6, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, Fm, Fn, cb, o5, o6, o7, o8, o9, cc, cd, ce, pa, f7, pb, pc int32
	var pd, f8, pe, pf, pg, ph, pi, f9, pj, pk, pl, pm, pn, po, pp, pq int32
	var Fo, Fp, pr, cf, Fq, Fr, aT, ga, aU, ps, Fs, gb, gc, pt, pu, pv int32
	var pw, gd, ge, px, py, cg, pz, ch, pA, pB, pC, pD, pE, pF, pG, pH int32
	var gf, gg, pI, ci, cj, ck, pJ, gh, pK, pL, pM, gi, pN, pO, pP, pQ int32
	var pR, gj, pS, pT, pU, pV, pW, pX, pY, pZ, Ft, Fu, p0, Fv, Fw, aV int32
	var p1, Fx, Fy, p2, p3, p4, gk, Fz, p5, cl, cm, cn, p6, gl, p7, p8 int32
	var p9, gm, qa, qb, qc, qd, qe, gn, qf, qg, qh, qi, qj, qk, ql, qm int32
	var FA, FB, co, qn, qo, qp, qq, qr, cp, cq, cr, qs, gp, qt, qu, qv int32
	var gq, qw, qx, qy, qz, qA, gr, qB, qC, qD, qE, qF, qG, qH, qI, FC int32
	var FD, qJ, cs, FE, FF, aW, gs, aX, qK, FG, gt, gu, qL, qM, qN, qO int32
	var gv, gw, qP, qQ, ct, qR, cu, qS, qT, qU, qV, qW, qX, qY, qZ, gx int32
	var gy, q0, cv, cw, cx, q1, gz, q2, q3, q4, gA, q5, q6, q7, q8, q9 int32
	var gB, ra, rb, rc, rd, re, rf, rg, rh, FH, FI, ri, FJ, FK, cy, rj int32
	var rk, rl, rm, rn, cz, cA, cB, ro, gC, rp, rq, rr, gD, rs, rt, ru int32
	var rv, rw, gE, rx, ry, rz, rA, rB, rC, rD, rE, FL, FM, rF, cC, FN int32
	var FO, aY, gF, aZ, rG, FP, gG, gH, rH, rI, rJ, rK, gI, gJ, rL, rM int32
	var cD, rN, cE, rO, rP, rQ, rR, rS, rT, rU, rV, gK, gL, rW, cF, cG int32
	var cH, rX, gM, rY, rZ, r0, gN, r1, r2, r3, r4, r5, gO, r6, r7, r8 int32
	var r9, sa, sb, sc, sd, FQ, FR, gP, se, sf, sg, sh, si, gQ, sj, sk int32
	var sl, sm, gR, sn, so, sp, sq, gS, cI, cJ, sr, ss, Z, st, aa, FS int32
	var gT, FT, su, FU, sv, FV, sw, FW, sx, FX, sy, FY, sz, sA, sB, sC int32
	var sD, sE, gU, FZ, gV, F0, a0, sF, F1, F2, sG, sH, sI, gW, F3, sJ int32
	var cK, cL, cM, sK, gX, sL, sM, sN, gY, sO, sP, sQ, sR, sS, gZ, sT int32
	var sU, sV, sW, sX, sY, sZ, s0, F4, F5, cN, s1, s2, s3, s4, s5, cO int32
	var cP, cQ, s6, g0, s7, s8, s9, g1, ta, tb, tc, td, te, g2, tf, tg int32
	var th, ti, tj, tk, tl, tm, F6, F7, tn, F8, cR, to, tp, g3, F9, a1 int32
	var g4, tq, j, Ga, ar, tr, g5, ts, tt, g6, g7, Gb, Gc, tu, g8, Gd int32
	var tv, p, g9, tw, Ge, Gf, K, Gg, Gh, Gi, a2, tx, Gj, Gk, ty, tz int32
	var tA, ha, Gl, tB, cS, cT, cU, tC, hb, tD, tE, tF, hc, tG, tH, tI int32
	var tJ, tK, hd, tL, tM, tN, tO, tP, tQ, tR, tS, Gm, Gn, Go, tT, aB int32
	var tU, he, tV, tW, a3, tX, tY, tZ, t0, t1, hf, t2, t3, t4, hg, Gp int32
	var t5, hh, t6, hi, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, Gq, L int32
	var Gr, a4, uh, Gs, Gt, ui, uj, uk, hj, Gu, ul, cV, cW, cX, um, hk int32
	var un, uo, up, hl, uq, ur, us, ut, uu, hm, uv, uw, ux, uy, uz, uA int32
	var uB, uC, Gv, Gw, Gx, cY, uD, uE, Gy, cZ, uF, Gz, uG, uH, GA, uI int32
	var uJ, uK, uL, uM, A, GB, a5, c0, GC, hn, ab, uN, ho, c1, c2, uO int32
	var hp, uP, uQ, uR, uS, uT, uU, uV, uW, hq, uX, uY, c3, uZ, hr, u0 int32
	var c4, u1, u2, ac, u3, ad, GD, hs, GE, u4, GF, u5, GG, u6, GH, u7 int32
	var GI, u8, GJ, u9, va, vb, vc, vd, ve, N, vf, c5, GK, GL, O, vg int32
	var vh, ht, vi, c6, hu, vj, hv, vk, vl, vm, vn, GM, GN, vo, hw, hx int32
	var hy, hz, vp, vq, GO, GP, vr, hA, c7, vs, vt, vu, hB, vv, c8, hC int32
	var vw, hD, vx, vy, vz, vA, vB, vC, vD, GQ, vE, GR, GS, GT, a6, vF int32
	var GU, GV, vG, vH, vI, hE, GW, vJ, c9, da, db, vK, hF, vL, vM, vN int32
	var hG, vO, vP, vQ, vR, vS, hH, vT, vU, vV, vW, vX, vY, vZ, v0, GX int32
	var GY, hI, GZ, hJ, v1, G1, v2, v3, G2, v4, v5, v6, B, G3, a7, dc int32
	var G4, dd, v7, G5, P, v8, v9, hK, wa, de, hL, wb, hM, wc, wd, we int32
	var wf, G6, G7, wg, hN, hO, hP, hQ, wh, wi, G8, G9, wj, hR, df, wk int32
	var wl, wm, hS, wn, dg, hT, wo, hU, wp, wq, wr, ws, wt, wu, wv, Ha int32
	var ww, Hb, Hc, Hd, a8, wx, He, Hf, wy, wz, wA, hV, Hg, wB, dh, di int32
	var dj, wC, hW, wD, wE, wF, hX, wG, wH, wI, wJ, wK, hY, wL, wM, wN int32
	var wO, wP, wQ, wR, wS, Hh, Hi, wT, hZ, wU, wV, Hj, Hk, wW, dk, h0 int32
	var wX, Hl, Hm, wY, wZ, w0, Hn, a9, w1, Ho, Hp, w2, w3, w4, h1, Hq int32
	var w5, dl, dm, dn, w6, h2, w7, w8, w9, h3, xa, xb, xc, xd, xe, h4 int32
	var xf, xg, xh, xi, xj, xk, xl, xm, Hr, Hs, Q, xn, do, Ht, Hu, Hv int32
	var ba, xo, Hw, Hx, xp, xq, xr, h5, Hy, xs, dp, dq, dr, xt, h6, xu int32
	var xv, xw, h7, xx, xy, xz, xA, xB, h8, xC, xD, xE, xF, xG, xH, xI int32
	var xJ, Hz, HA, h9, HB, ia, xK, HC, xL, xM, HD, xN, xO, xP, C, HE int32
	var bb, ds, HF, dt, xQ, HG, HH, bc, xR, HI, HJ, xS, xT, xU, ib, HK int32
	var xV, du, dv, dw, xW, ic, xX, xY, xZ, id, x0, x1, x2, x3, x4, ie int32
	var x5, x6, x7, x8, x9, ya, yb, yc, HL, HM, yd, HN, ye, HO, bd, yf int32
	var HP, HQ, yg, yh, yi, ig, HR, yj, dx, dy, dz, yk, ih, yl, ym, yn int32
	var ii, yo, yp, yq, yr, ys, ij, yt, yu, yv, yw, yx, yy, yz, yA, HS int32
	var HT, R, yB, dA, HU, HV, HW, ik, HX, il, yC, HY, yD, yE, HZ, yF int32
	var yG, yH, D, H0, be, dB, H1, dC, yI, H2, H3, yJ, H4, H5, yK, H6 int32
	var H7, S, bf, yL, dD, H8, im, yM, dE, in, yN, io, yO, yP, yQ, ip int32
	var H9, yR, iq, yS, ir, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3 int32
	var is, Ia, it, y4, Ib, y5, y6, Ic, y7, y8, y9, E, Id, bg, dF, Ie int32
	var dG, za, iu, iv, zb, dH, iw, zc, ix, zd, ze, zf, iy, iz, zg, If int32
	var zh, iA, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, dI, zt, zu int32
	var iB, zv, bh, zw, zx, zy, zz, zA, iC, zB, zC, zD, iD, Ig, zE, iE int32
	var zF, iF, zG, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS, zT int32
	var iG, dJ, zU, iH, zV, zW, zX, zY, zZ, z0, z1, z2, iI, z3, z4, dK int32
	var iJ, z5, z6, dL, z7, z8, ae, z9, af, Ih, iK, Ii, Aa, Ij, Ab, Ik int32
	var Ac, Il, Ad, Im, Ae, In, Af, Ag, Ah, Ai, Aj, Ak, iL, Io, Al, iM int32
	var Ip, bi, Am, Iq, Ir, An, Ao, Ap, iN, Is, Aq, dM, dN, dO, Ar, iO int32
	var As, At, Au, iP, Av, Aw, Ax, Ay, Az, iQ, AA, AB, AC, AD, AE, AF int32
	var AG, AH, It, Iu, dP, AI, AJ, AK, AL, AM, dQ, dR, dS, AN, iR, AO int32
	var AP, AQ, iS, AR, AS, AT, AU, AV, iT, AW, AX, AY, AZ, A0, A1, A2 int32
	var A3, Iv, Iw, A4, Ix, dT, iU, Iy, Iz, ag, dU, iV, dV, A5, A6, iW int32
	var A7, A8, A9, Ba, Bb, Bc, Bd, Be, iX, Bf, Bg, dW, Bh, iY, Bi, dX int32
	var Bj, Bk, ah, Bl, ai, IA, iZ, IB, Bm, IC, Bn, ID, Bo, IE, Bp, IF int32
	var Bq, IG, Br, Bs, Bt, Bu, i0, i1, Bv, Bw, Bx, bj, dY, By, Bz, IH int32
	var BA, II, IJ, i2, BB, IK, IL, aj, i3, dZ, BC, BD, BE, BF, BG, i4 int32
	var BH, BI, BJ, BK, i5, BL, BM, i6, BN, BO, d0, BP, BQ, d1, ak, BR int32
	var al, IM, i7, IN, BS, IO, BT, IP, BU, IQ, BV, IR, BW, IS, BX, BY int32
	var BZ, B0, i8, i9, B1, aC, B2, bk, IT, as, B3, d2, d3, d4, B4, ja int32
	var B5, B6, B7, jb, B8, B9, Ca, Cb, jc, jd, Cc, Cd, Ce, Cf, Cg, Ch int32
	var Ci, je, Cj, Ck, Cl, Cm, Cn, d5, Co, Cp, IU, Cq, IV, Cr, IW, IX int32
	var IY, IZ, Cs, d6, d7, d8, Ct, Cu, Cv, I0, jf, Cw, jg, Cx, I1, jh int32
	var Cy, ji, jj, Cz, CA, CB, CC, CD, CE, CF, CG, CH, I2, jk, CI, CJ int32
	var CK, jl, d9, I3, CL, CM, CN, am, CO, jm, jn, CP, ea, I4, CQ, jo int32
	var aD, CR, jp, CS, I5, CT, I6, CU, CV, CW, jq, eb, I7, CX, CY, u int32
	var I8, CZ, I9, aE, C0, ec, ed, ee, C1, jr, C2, C3, C4, js, C5, C6 int32
	var C7, C8, jt, ju, C9, Da, Db, Dc, Dd, De, Df, jv, Dg, Dh, Di, Dj int32
	var Dk, Dl, jw, jx, jy, Dm, Dn, Do, Dp, at, Dq, jz, jA, Dr, jB, jC int32
	var Ds, Ja, Dt, Du, jD, Dv, jE, jF, Dw, ef, eg, Jb, jG, Jc, Dx, Jd int32
	var Dy, Je, Dz, DA, DB, DC, jH, eh, Jf, DD, DE, DF, DG, v, t, x int32
	var y, Jg, Jh, Ji, jI, jJ, ei, DH, DI, DJ, DK, jK, DL, DM, DN, DO int32
	var DP, jL, DQ, DR, jM, DS, ej, DT, ek, DU, DV, an, DW, ao, Jj, jN int32
	var Jk, DX, Jl, DY, Jm, DZ, Jn, D0, Jo, D1, Jp, D2, D3, D4, D5, jO int32
	var jP, D6, Jq, bl, Jr int32
	var Js int64
	_, _, _ = IW, IY, Jh
	T = 0
	D7 = m.G0
	h = D7 - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if n == T {
		goto B
	}
	jQ = n >> 31
	g = n ^ jQ - jQ
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = jR
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bm <= jR {
		goto ah
	}
	ap = l1
	U = bm
	aq = h
ai:
	F = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if F == 0 {
		goto aj
	}
	j0 = F >> 31
	q = F ^ j0 - j0
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if U != 1 {
		goto C
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if Ei != 1 {
		goto C
	}
	bn = g << 2
	if uint32(bn) <= 32512 {
		goto ak
	}
	m.StepsLeft = b - 1
	Ej = Fn16532(m, h, bn)
	a = m.M
	b = m.StepsLeft
	Ek = m.ExcPending
	if Ek != 0 {
		goto a
	}
	l = Ej
	j1 = aq
al:
	aF = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(g) <= uint32(q) {
		goto am
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if Ex < 0 {
		goto an
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aF)))
	bt = q - 1
	if bt == 0 {
		goto ao
	}
	kN = F >> 31
	kO = bt & 7
	if kO == 0 {
		goto ap
	}
	kP = kO
	kQ = aF
	kR = eN
	eO = l
	kS = bt
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = kR
	kT = 1
	kU = kS - kT
	kV = 4
	kW = eO + kV
	eP = kQ + kV
	kX = *(*int32)(unsafe.Add(a, uint32(eP)))
	kY = kP - kT
	if kY != 0 {
		kP = kY
		kQ = eP
		kR = kX
		eO = kW
		kS = kU
		goto aq
	}
	kZ = eP
	eQ = kX
	bu = kW
	k0 = kU
ar:
	if 7 <= uint32(F^kN-kN-2) {
		goto as
	}
	ld = eQ
	le = bu
at:
	*(*int32)(unsafe.Add(a, uint32(le))) = ld
	v = l0
	t = q
	x = l
	y = h
b:
	Jg = *(*int32)(unsafe.Add(a, uint32(v)))
	if Jg < t {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	if t != 0 {
		goto aw
	}
ax:
	D6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if D6 == 0 {
		bl = y
		goto d
	}
	m.StepsLeft = b - 1
	Fn16533(m, D6)
	a = m.M
	b = m.StepsLeft
	Jq = m.ExcPending
	if Jq != 0 {
		goto a
	}
	bl = y
d:
	m.G0 = bl + 16
	m.StepsLeft = b
	return
B:
	m.StepsLeft = b - 1
	Fn16524(m)
	a = m.M
	b = m.StepsLeft
	Jr = m.ExcPending
	if Jr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if bm == 0 {
		goto ay
	}
	jU = g + 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = jU
	el = jU << 2
	if uint32(el) <= 32512 {
		goto az
	}
	m.StepsLeft = b - 1
	Ed = Fn16532(m, h, el)
	a = m.M
	b = m.StepsLeft
	Ee = m.ExcPending
	if Ee != 0 {
		goto a
	}
	jV = Ed
	jW = h
aA:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = jV
	jX = h + 4
	m.StepsLeft = b - 1
	Ef = Fn16703(m, jX, l1, l3)
	a = m.M
	b = m.StepsLeft
	Eg = m.ExcPending
	if Eg != 0 {
		goto a
	}
	if Ef == 0 {
		goto B
	}
	ap = jX
	U = 0 - bm
	aq = jW
	goto ai
ay:
	if g == 1 {
		goto aB
	}
	jS = 1
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jS
	D9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D9 <= 0 {
		goto aD
	}
	Ec = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jT = Ec
aE:
	*(*int32)(unsafe.Add(a, uint32(jT))) = 1
	bl = h
	goto d
aB:
	D8 = *(*int32)(unsafe.Add(a, uint32(r)))
	jS = base.B2i32(D8 != 1)
	goto aC
aD:
	m.StepsLeft = b - 1
	Ea = Fn16525(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	Eb = m.ExcPending
	if Eb == 0 {
		jT = Ea
		goto aE
	}
a:
	m.StepsLeft = b
	return
az:
	em = h - (el+15)&-16
	m.G0 = em
	jV = em
	jW = em
	goto aA
aj:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if jZ == jY {
		bl = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn16533(m, jZ)
	a = m.M
	b = m.StepsLeft
	Eh = m.ExcPending
	if Eh != 0 {
		goto a
	}
	bl = h
	goto d
D:
	v = DE
	t = 0
	x = DF
	y = DG
	goto b
C:
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	if eS == 0 {
		goto aF
	}
	lk = 1
	if eS&lk != 0 {
		goto aG
	}
	ll = eS
	aG = r
	lm = T
	au = g
aH:
	eU = au << 2
	if uint32(eU) <= 32512 {
		goto aI
	}
	m.StepsLeft = b - 1
	EM = Fn16532(m, h, eU)
	a = m.M
	b = m.StepsLeft
	EN = m.ExcPending
	if EN != 0 {
		goto a
	}
	EO = *(*int32)(unsafe.Add(a, uint32(aG)))
	z = EO
	av = EM
	ln = aq
aJ:
	if z&255 == 0 {
		goto aK
	}
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(z&(0-z))+uint32(_consts[5]))))
	H = EP - 2
aL:
	aI = 32 - H
	ER = *(*int32)(unsafe.Add(a, uint32(aG)))
	eW = int32(uint32(ER) >> (uint(H) % 32))
	bz = au - 1
	if bz == 0 {
		e2 = av
		e3 = eW
		goto E
	}
	lo = bz & 3
	if lo != 0 {
		goto aM
	}
	eZ = av
	lA = aG
	e0 = eW
	lB = bz
aN:
	if uint32(au-2) < 3 {
		e2 = eZ
		e3 = e0
		goto E
	}
	aw = eZ
	ax = lA + 16
	lC = e0
	lD = lB
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = 12
	lF = *(*int32)(unsafe.Add(a, uint32(ax-lE)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = int32(int64(lF<<(uint(aI)%32)) + int64(lC))
	e1 = 4
	lG = 8
	lH = *(*int32)(unsafe.Add(a, uint32(ax-lG)))
	*(*int32)(unsafe.Add(a, uint32(aw+e1))) = int32(int64(lH<<(uint(aI)%32)) | int64(int32(uint32(lF)>>(uint(H)%32))))
	lI = *(*int32)(unsafe.Add(a, uint32(ax-e1)))
	*(*int32)(unsafe.Add(a, uint32(aw+lG))) = int32(int64(lI<<(uint(aI)%32)) | int64(int32(uint32(lH)>>(uint(H)%32))))
	lJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw+lE))) = int32(int64(lJ<<(uint(aI)%32)) | int64(int32(uint32(lI)>>(uint(H)%32))))
	lK = 16
	lL = aw + lK
	lM = int32(uint32(lJ) >> (uint(H) % 32))
	lN = lD - e1
	if lN != 0 {
		aw = lL
		ax = ax + lK
		lC = lM
		lD = lN
		goto aO
	}
	e2 = lL
	e3 = lM
E:
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	ES = *(*int32)(unsafe.Add(a, uint32(av+au<<2-4)))
	bA = au - base.B2i32(ES == 0)
	lO = av
	bB = lm + 1
	lP = ln
	lQ = H
aP:
	if bA < bB {
		goto aQ
	}
	bC = bA
aR:
	m.StepsLeft = b - 1
	e4 = Fn16591(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	e5 = e4 >> (uint(bD) % 32)
	if e5 < (bC+bD)>>(uint(bD)%32) {
		goto aS
	}
	lR = e5
aT:
	if e5 < bC {
		goto aU
	}
	lS = 0
aV:
	c = bA
	e8 = e4<<(uint(bD)%32) + lS + 4
	lV = g * 3
	f = lO
	lW = 0
	o = bB
	e9 = lP
	aJ = lQ
aW:
	lX = g << 1
	if lX < e8 {
		goto aX
	}
	lY = lX
aY:
	fa = (lV + lY) << 2
	if uint32(fa) <= 32512 {
		goto aZ
	}
	m.StepsLeft = b - 1
	ET = Fn16532(m, h, fa)
	a = m.M
	b = m.StepsLeft
	EU = m.ExcPending
	if EU != 0 {
		goto a
	}
	d = ET
	bF = e9
a0:
	ay = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aK = g << 2
	e = d + aK
	EV = m.G0
	w = EV - 16
	m.G0 = w
	if q != 1 {
		goto F
	}
	EW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if EW != 2 {
		goto F
	}
	EX = m.G0
	I = EX - 16
	m.G0 = I
	lZ = U << 5
	bG = *(*int32)(unsafe.Add(a, uint32(U<<2+k-4)))
	if uint32(bG) < 256 {
		goto a1
	}
	l4 = 9
a2:
	if uint32(bG) < 16777216 {
		goto a3
	}
	l5 = 25
a4:
	if uint32(bG) < 65536 {
		goto a5
	}
	bH = l5
a6:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(bH)%32)))+uint32(_consts[5]))))
	bI = lZ + l6 + bH - 33
	fc = 1
	l7 = 9
	az = c - fc
	bJ = *(*int32)(unsafe.Add(a, uint32(f+az<<2)))
	if uint32(bJ) < 256 {
		goto a7
	}
	l8 = l7
a8:
	if uint32(bJ) < 16777216 {
		goto a9
	}
	l9 = 25
ba:
	if uint32(bJ) < 65536 {
		goto bb
	}
	fd = l9
bc:
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bJ)>>(uint(fd)%32)))+uint32(_consts[5]))))
	ma = fd + EY
	aA = ma + c<<5 - 33
	if uint32(aA) < 256 {
		goto bd
	}
	mb = l7
be:
	if uint32(aA) < 16777216 {
		goto bf
	}
	mc = 25
bg:
	if uint32(aA) < 65536 {
		goto bh
	}
	fe = mc
bi:
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aA)>>(uint(fe)%32)))+uint32(_consts[5]))))
	md = fe + EZ
	aL = md - 1
	if uint32(aL) < uint32(bI) {
		goto bj
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(k)))
	mj = -1
	bK = E2 & int32(int64(mj<<(uint(bI)%32))^int64(mj))
	if uint32(bK) < uint32(aA) {
		goto bk
	}
	mk = bK
bl:
	bL = int32(uint32(mk) >> 1)
	fh = md - 2
bm:
	if c == 1 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	if c <= 99 {
		goto bo
	}
	fN = c << 2
	if uint32(fN) <= 32512 {
		goto bp
	}
	m.StepsLeft = b - 1
	E6 = Fn16532(m, I+4, fN)
	a = m.M
	b = m.StepsLeft
	E7 = m.ExcPending
	if E7 != 0 {
		goto a
	}
	fO = E6
bq:
	m.StepsLeft = b - 1
	Fn16650(m, fO, f, c, e)
	a = m.M
	b = m.StepsLeft
	E8 = m.ExcPending
	if E8 != 0 {
		goto a
	}
	aR = fO
br:
	b4 = int32(uint32(bL) >> 5)
	if b4 == 0 {
		goto G
	}
	oh = b4 << 2
	if oh == 0 {
		goto G
	}
	base.MemoryFill(m, e, int32(0), oh)
G:
	fP = bI - fh
	oi = 1
	*(*int32)(unsafe.Add(a, uint32(e+b4<<2))) = oi << (uint(bL) % 32)
	m.StepsLeft = b - 1
	Fn16706(m, d, e, b4+oi, f, c)
	a = m.M
	b = m.StepsLeft
	E9 = m.ExcPending
	if E9 != 0 {
		goto a
	}
	fQ = (ma + 30) & 31
	fR = d + az<<2
	if c <= 29 {
		goto bs
	}
	if c <= 99 {
		goto bt
	}
	ri = fP
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16593(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	FJ = m.ExcPending
	if FJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16705(m, d, e, f, c, aR)
	a = m.M
	b = m.StepsLeft
	FK = m.ExcPending
	if FK != 0 {
		goto a
	}
	cy = c<<2 - 4
	rj = c + 1
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rk = rj - 1
	if rk <= 0 {
		goto bw
	}
	rl = *(*int32)(unsafe.Add(a, uint32(cy+d)))
	rm = *(*int32)(unsafe.Add(a, uint32(cy+f)))
	if rl == rm {
		cy = cy - 4
		rj = rk
		goto bv
	}
	if uint32(rl) <= uint32(rm) {
		goto H
	}
bw:
	rn = 0
	if c != 1 {
		goto bx
	}
	rB = d
	rC = d
	rD = f
	rE = rn
by:
	FL = *(*int32)(unsafe.Add(a, uint32(rC)))
	FM = *(*int32)(unsafe.Add(a, uint32(rD)))
	*(*int32)(unsafe.Add(a, uint32(rB))) = FL - FM - rE
H:
	rF = 1
	cC = ri - rF
	FN = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cC)>>3)&536870908)))
	if int32(uint32(FN)>>(uint(cC)%32))&rF == 0 {
		goto n
	}
	FO = *(*int32)(unsafe.Add(a, uint32(fR)))
	aY = 1
	gF = 31
	aZ = d + c<<2
	rG = aZ - 4
	FP = *(*int32)(unsafe.Add(a, uint32(rG)))
	gG = FP << (uint(aY) % 32)
	gH = c - aY
	if gH == 0 {
		gK = gG
		gL = aZ
		goto I
	}
	if gH&1 != 0 {
		goto bz
	}
	rK = rG
	gI = gG
	gJ = aZ
	rL = gH
bA:
	if c == 2 {
		gK = gI
		gL = gJ
		goto I
	}
	rM = 8
	cD = rK - rM
	rN = gI
	cE = gJ - rM
	rO = rL
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rP = 4
	rQ = *(*int32)(unsafe.Add(a, uint32(cD+rP)))
	*(*int32)(unsafe.Add(a, uint32(cE+rP))) = rN | int32(uint32(rQ)>>(uint(gF)%32))
	rR = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = rQ<<(uint(aY)%32) | int32(uint32(rR)>>(uint(gF)%32))
	rS = 8
	rT = cE - rS
	rU = rR << (uint(aY) % 32)
	rV = rO - 2
	if rV != 0 {
		cD = cD - rS
		rN = rU
		cE = rT
		rO = rV
		goto bB
	}
	gK = rU
	gL = rT + 8
I:
	*(*int32)(unsafe.Add(a, uint32(gL-4))) = gK
	if int32(uint32(FO)>>(uint(fQ)%32)) == 0 {
		goto n
	}
	rW = 0
	if c != 1 {
		goto bC
	}
	sa = d
	sb = d
	sc = f
	sd = rW
bD:
	FQ = *(*int32)(unsafe.Add(a, uint32(sb)))
	FR = *(*int32)(unsafe.Add(a, uint32(sc)))
	*(*int32)(unsafe.Add(a, uint32(sa))) = FQ - FR - sd
n:
	if cC != 0 {
		ri = cC
		goto bu
	}
J:
	if c != 0 {
		goto bE
	}
bF:
	gV = c << 2
	if gV == 0 {
		goto K
	}
	base.MemoryFill(m, gV+e, int32(0), gV)
K:
	F0 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 0 < c {
		goto bG
	}
	gW = e
bH:
	m.StepsLeft = b - 1
	F3 = Fn16528(m, d, gW, gW-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if F3 == 0 {
		goto o
	}
	sJ = 0
	if c != 1 {
		goto bI
	}
	sX = d
	sY = d
	sZ = f
	s0 = sJ
bJ:
	F4 = *(*int32)(unsafe.Add(a, uint32(sY)))
	F5 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = F4 - F5 - s0
o:
	cN = c<<2 - 4
	s1 = c + 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s2 = s1 - 1
	if s2 <= 0 {
		goto bL
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(cN+d)))
	s4 = *(*int32)(unsafe.Add(a, uint32(cN+f)))
	if s3 == s4 {
		cN = cN - 4
		s1 = s2
		goto bK
	}
	if uint32(s3) <= uint32(s4) {
		goto L
	}
bL:
	s5 = 0
	if c != 1 {
		goto bM
	}
	tj = d
	tk = d
	tl = f
	tm = s5
bN:
	F6 = *(*int32)(unsafe.Add(a, uint32(tk)))
	F7 = *(*int32)(unsafe.Add(a, uint32(tl)))
	*(*int32)(unsafe.Add(a, uint32(tj))) = F6 - F7 - tm
L:
	tn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if tn == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn16533(m, tn)
	a = m.M
	b = m.StepsLeft
	F8 = m.ExcPending
	if F8 != 0 {
		goto a
	}
p:
	m.G0 = I + 16
M:
	m.G0 = w + 16
	if lW != 0 {
		goto e
	}
	if o <= q {
		goto bO
	}
	dT = o << 2
	if uint32(dT) <= 32512 {
		goto bP
	}
	m.StepsLeft = b - 1
	Iy = Fn16532(m, h, dT)
	a = m.M
	b = m.StepsLeft
	Iz = m.ExcPending
	if Iz != 0 {
		goto a
	}
	ag = Iy
	dU = bF
bQ:
	iV = *(*int32)(unsafe.Add(a, uint32(ay)))
	dV = q - 1
	if dV == 0 {
		goto bR
	}
	A5 = F >> 31
	A6 = dV & 7
	if A6 == 0 {
		goto bS
	}
	iW = ag
	A7 = A6
	A8 = dV
	A9 = iV
	Ba = ay
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(iW))) = A9
	Bb = 1
	Bc = A8 - Bb
	Bd = 4
	Be = iW + Bd
	iX = Ba + Bd
	Bf = *(*int32)(unsafe.Add(a, uint32(iX)))
	Bg = A7 - Bb
	if Bg != 0 {
		iW = Be
		A7 = Bg
		A8 = Bc
		A9 = Bf
		Ba = iX
		goto bT
	}
	dW = Be
	Bh = Bc
	iY = Bf
	Bi = iX
bU:
	if uint32(F^A5-A5-2) < 7 {
		i0 = dW
		i1 = iY
		goto N
	}
	dX = 0
	Bj = Bh
	Bk = iY
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = dW + dX
	*(*int32)(unsafe.Add(a, uint32(ah))) = Bk
	Bl = 4
	ai = dX + Bi
	IA = *(*int32)(unsafe.Add(a, uint32(ai+Bl)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bl))) = IA
	iZ = 8
	IB = *(*int32)(unsafe.Add(a, uint32(ai+iZ)))
	*(*int32)(unsafe.Add(a, uint32(ah+iZ))) = IB
	Bm = 12
	IC = *(*int32)(unsafe.Add(a, uint32(ai+Bm)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bm))) = IC
	Bn = 16
	ID = *(*int32)(unsafe.Add(a, uint32(ai+Bn)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bn))) = ID
	Bo = 20
	IE = *(*int32)(unsafe.Add(a, uint32(ai+Bo)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bo))) = IE
	Bp = 24
	IF = *(*int32)(unsafe.Add(a, uint32(ai+Bp)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bp))) = IF
	Bq = 28
	IG = *(*int32)(unsafe.Add(a, uint32(ai+Bq)))
	*(*int32)(unsafe.Add(a, uint32(ah+Bq))) = IG
	Br = 32
	Bs = dX + Br
	Bt = *(*int32)(unsafe.Add(a, uint32(ai+Br)))
	Bu = Bj - iZ
	if Bu != 0 {
		dX = Bs
		Bj = Bu
		Bk = Bt
		goto bV
	}
	i0 = dW + Bs
	i1 = Bt
N:
	*(*int32)(unsafe.Add(a, uint32(i0))) = i1
	if o == q {
		bj = ag
		dY = dU
		goto q
	}
	Bv = F >> 31
	Bw = (F ^ Bv - Bv) << 2
	Bx = dT - Bw
	if Bx == 0 {
		bj = ag
		dY = dU
		goto q
	}
	base.MemoryFill(m, ag+Bw, int32(0), Bx)
	bj = ag
	dY = dU
q:
	By = *(*int32)(unsafe.Add(a, uint32(bj)))
	if By&1 != 0 {
		goto O
	}
	if 2 <= uint32(U) {
		goto bW
	}
	IH = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(IH*(int32(base.Ui32(int32(4627))>>(uint(By<<1&12)%32))&3)) < uint32((o-base.B2i32(aJ != 0))<<5+aJ) {
		goto O
	}
	BA = o << 2
	if BA == 0 {
		goto f
	}
	base.MemoryFill(m, e, int32(0), BA)
f:
	IJ = base.B2i32(o <= c)
	if o <= c {
		goto bX
	}
	i2 = o << 2
	if uint32(i2) <= 32512 {
		goto bY
	}
	m.StepsLeft = b - 1
	IK = Fn16532(m, h, i2)
	a = m.M
	b = m.StepsLeft
	IL = m.ExcPending
	if IL != 0 {
		goto a
	}
	aj = IK
bZ:
	if c != 0 {
		goto b0
	}
b1:
	if c == o {
		aC = aj
		goto r
	}
	B1 = (o - c) << 2
	if B1 == 0 {
		aC = aj
		goto r
	}
	base.MemoryFill(m, aj+c<<2, int32(0), B1)
	aC = aj
r:
	B2 = e + g<<2
	bk = e + g<<3
	m.StepsLeft = b - 1
	Fn16650(m, B2, aC, o, bk)
	a = m.M
	b = m.StepsLeft
	IT = m.ExcPending
	if IT != 0 {
		goto a
	}
	if c < o {
		goto b2
	}
	as = o
b3:
	if as == 0 {
		goto s
	}
	B3 = 0
	if as != 1 {
		goto b4
	}
	Cg = e
	Ch = e
	Ci = d
	je = B3
b5:
	Cj = *(*int32)(unsafe.Add(a, uint32(Ch)))
	Ck = *(*int32)(unsafe.Add(a, uint32(Ci)))
	Cl = Cj - Ck
	*(*int32)(unsafe.Add(a, uint32(Cg))) = Cl - je
	Cm = base.B2i32(uint32(Cj) < uint32(Ck)) | base.B2i32(uint32(Cl) < uint32(je))
b6:
	if Cm == 0 {
		goto s
	}
	Cn = o - as + 1
	d5 = d + (as<<2 + aK)
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Co = Cn - 1
	if Co == 0 {
		goto s
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = Cp - 1
	if Cp == 0 {
		Cn = Co
		d5 = d5 + 4
		goto b7
	}
s:
	m.StepsLeft = b - 1
	Fn16645(m, bk, B2, e, o)
	a = m.M
	b = m.StepsLeft
	IU = m.ExcPending
	if IU != 0 {
		goto a
	}
	if aJ != 0 {
		goto b8
	}
b9:
	if IJ == 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	IY = Fn16566(m, e, aC, c, bk, o)
	a = m.M
	b = m.StepsLeft
	IZ = m.ExcPending
	if IZ != 0 {
		goto a
	}
cb:
	if c == 0 {
		goto cc
	}
	Cs = 0
	if c != 1 {
		goto cd
	}
	CD = d
	CE = e
	CF = d
	CG = Cs
ce:
	CH = *(*int32)(unsafe.Add(a, uint32(CF)))
	I2 = *(*int32)(unsafe.Add(a, uint32(CE)))
	jk = CH + I2
	CI = jk + CG
	*(*int32)(unsafe.Add(a, uint32(CD))) = CI
	CJ = base.B2i32(uint32(jk) < uint32(CH)) | base.B2i32(uint32(CI) < uint32(jk))
cf:
	if CJ == 0 {
		am = c
		goto P
	}
	if g < c {
		goto cg
	}
	CK = g
ch:
	jl = c
	d9 = d + c<<2
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jl == CK {
		goto e
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(d9+aK)))
	CL = 1
	CM = I3 + CL
	*(*int32)(unsafe.Add(a, uint32(d9))) = CM
	CN = jl + CL
	if CM == 0 {
		jl = CN
		d9 = d9 + 4
		goto ci
	}
	am = CN
P:
	if g <= am {
		goto e
	}
	CO = n >> 31
	jm = n ^ CO - CO
	jn = (jm - am) & 3
	if jn != 0 {
		goto cj
	}
	jo = am
ck:
	if 4294967292 < uint32(am-jm) {
		goto e
	}
	aD = d + jo<<2
	CR = jm - jo
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = aD + aK
	Js = *(*int64)(unsafe.Add(a, uint32(jp)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = Js
	CS = 8
	I5 = *(*int32)(unsafe.Add(a, uint32(jp+CS)))
	CT = 12
	I6 = *(*int32)(unsafe.Add(a, uint32(jp+CT)))
	*(*int32)(unsafe.Add(a, uint32(aD+CT))) = I6
	*(*int32)(unsafe.Add(a, uint32(aD+CS))) = I5
	CU = CR - 4
	if CU != 0 {
		aD = aD + 16
		CR = CU
		goto cl
	}
e:
	CV = 0 - n
	if CV < n {
		goto cm
	}
	CW = CV
cn:
	jq = CW<<2 + d - 4
	eb = g
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if I7 != 0 {
		goto cp
	}
	CX = 1
	CY = eb - CX
	if CX < eb {
		jq = jq - 4
		eb = CY
		goto co
	}
	u = CY
cq:
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	CZ = 0
	if base.B2i32(I8&1 == CZ)|base.B2i32(u == CZ) != 0 {
		v = l0
		t = u
		x = d
		y = h
		goto b
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if 0 <= I9 {
		v = l0
		t = u
		x = d
		y = h
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C0 = 0
	if u != 1 {
		goto cr
	}
	Dd = d
	De = aE
	Df = d
	jv = C0
cs:
	Dg = *(*int32)(unsafe.Add(a, uint32(De)))
	Dh = *(*int32)(unsafe.Add(a, uint32(Df)))
	Di = Dg - Dh
	*(*int32)(unsafe.Add(a, uint32(Dd))) = Di - jv
	Dj = base.B2i32(uint32(Dg) < uint32(Dh)) | base.B2i32(uint32(Di) < uint32(jv))
ct:
	if Dj != 0 {
		goto cu
	}
	at = u
cv:
	if base.B2i32(aE == d)|base.B2i32(g <= at) != 0 {
		goto t
	}
	Dq = n >> 31
	jz = n ^ Dq - Dq
	jA = (jz - at) & 3
	if jA != 0 {
		goto cw
	}
	jD = at
cx:
	if 4294967292 < uint32(at-jz) {
		goto t
	}
	Dv = jD << 2
	jE = d
	jF = aE
	Dw = jz - jD
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = Dv + jE
	eg = Dv + jF
	Jb = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = Jb
	jG = 4
	Jc = *(*int32)(unsafe.Add(a, uint32(eg+jG)))
	*(*int32)(unsafe.Add(a, uint32(ef+jG))) = Jc
	Dx = 8
	Jd = *(*int32)(unsafe.Add(a, uint32(eg+Dx)))
	*(*int32)(unsafe.Add(a, uint32(ef+Dx))) = Jd
	Dy = 12
	Je = *(*int32)(unsafe.Add(a, uint32(eg+Dy)))
	*(*int32)(unsafe.Add(a, uint32(ef+Dy))) = Je
	Dz = 16
	DA = Dw - jG
	if DA != 0 {
		jE = jE + Dz
		jF = jF + Dz
		Dw = DA
		goto cy
	}
t:
	DB = 0 - n
	if DB < n {
		goto cz
	}
	DC = DB
cA:
	jH = DC<<2 + d - 4
	eh = g
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Jf = *(*int32)(unsafe.Add(a, uint32(jH)))
	if Jf != 0 {
		goto cC
	}
	DD = 1
	if DD < eh {
		jH = jH - 4
		eh = eh - DD
		goto cB
	}
	DE = l0
	DF = d
	DG = h
	goto D
ak:
	en = aq - (bn+15)&-16
	m.G0 = en
	l = en
	j1 = en
	goto al
am:
	j2 = (q - g) << 2
	j3 = j2 + 4
	if uint32(j3) <= 32512 {
		goto cD
	}
	m.StepsLeft = b - 1
	El = Fn16532(m, h, j3)
	a = m.M
	b = m.StepsLeft
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	j5 = El
cE:
	m.StepsLeft = b - 1
	Fn16620(m, j5, l, aF, q, r, g)
	a = m.M
	b = m.StepsLeft
	En = m.ExcPending
	if En != 0 {
		goto a
	}
	j6 = bn + l
	eo = j6 - 4
	bo = g
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(eo)))
	if Eo != 0 {
		goto cG
	}
	j7 = 1
	ep = bo - j7
	if j7 < bo {
		eo = eo - 4
		bo = ep
		goto cF
	}
	if ep == 0 {
		DE = l0
		DF = l
		DG = h
		goto D
	}
	G = ep
cH:
	Ep = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if 0 <= Ep {
		v = l0
		t = G
		x = l
		y = h
		goto b
	}
	j8 = 0
	if G == j8 {
		V = j8
		goto Q
	}
	m.StepsLeft = b - 1
	Eq = Fn16527(m, l, r, l, G)
	a = m.M
	b = m.StepsLeft
	if Eq == 0 {
		goto cI
	}
	if g < G {
		goto cJ
	}
	j9 = g
cK:
	ka = G << 2
	eq = l + ka
	er = G
	es = r + ka
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er == j9 {
		goto u
	}
	kb = *(*int32)(unsafe.Add(a, uint32(es)))
	kc = 1
	*(*int32)(unsafe.Add(a, uint32(eq))) = kb - kc
	kd = 4
	ke = er + kc
	if kb == 0 {
		eq = eq + kd
		er = ke
		es = es + kd
		goto cL
	}
	V = ke
Q:
	if base.B2i32(l == r)|base.B2i32(g <= V) != 0 {
		goto u
	}
	et = (g - V) & 3
	if et != 0 {
		goto cM
	}
	ew = V
cN:
	if 4294967292 < uint32(V-g) {
		goto u
	}
	kj = ew << 2
	ex = l
	ey = r
	kk = g - ew
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = ex + kj
	bq = ey + kj
	Es = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = Es
	ez = 4
	Et = *(*int32)(unsafe.Add(a, uint32(bq+ez)))
	*(*int32)(unsafe.Add(a, uint32(bp+ez))) = Et
	kl = 8
	Eu = *(*int32)(unsafe.Add(a, uint32(bq+kl)))
	*(*int32)(unsafe.Add(a, uint32(bp+kl))) = Eu
	km = 12
	Ev = *(*int32)(unsafe.Add(a, uint32(bq+km)))
	*(*int32)(unsafe.Add(a, uint32(bp+km))) = Ev
	kn = 16
	ko = kk - ez
	if ko != 0 {
		ex = ex + kn
		ey = ey + kn
		kk = ko
		goto cO
	}
u:
	kp = 0 - n
	if kp < n {
		goto cP
	}
	kq = kp
cQ:
	eA = j6 - 4
	kr = kq + 1
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = kr - 1
	Ew = *(*int32)(unsafe.Add(a, uint32(eA)))
	if Ew == 0 {
		eA = eA - 4
		kr = ks
		goto cR
	}
	v = l0
	t = ks
	x = l
	y = h
	goto b
cD:
	j4 = j1 - (j2+19)&-16
	m.G0 = j4
	j5 = j4
	goto cE
cG:
	G = bo
	goto cH
cI:
	V = G
	goto Q
cJ:
	j9 = G
	goto cK
cM:
	kf = V << 2
	eu = r + kf
	kg = et
	ev = l + kf
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Er = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = Er
	kh = 4
	ki = kg - 1
	if ki != 0 {
		eu = eu + kh
		kg = ki
		ev = ev + kh
		goto cS
	}
	ew = et + V
	goto cN
cP:
	kq = n
	goto cQ
an:
	kt = 0
	if q == kt {
		W = kt
		goto R
	}
	m.StepsLeft = b - 1
	Ey = Fn16527(m, l, r, aF, q)
	a = m.M
	b = m.StepsLeft
	if Ey == 0 {
		goto cT
	}
	if g < q {
		goto cU
	}
	ku = g
cV:
	kv = q << 2
	eB = l + kv
	eC = q
	eD = r + kv
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eC == ku {
		goto v
	}
	kw = *(*int32)(unsafe.Add(a, uint32(eD)))
	kx = 1
	*(*int32)(unsafe.Add(a, uint32(eB))) = kw - kx
	ky = 4
	kz = eC + kx
	if kw == 0 {
		eB = eB + ky
		eC = kz
		eD = eD + ky
		goto cW
	}
	W = kz
R:
	if base.B2i32(l == r)|base.B2i32(g <= W) != 0 {
		goto v
	}
	eE = (g - W) & 3
	if eE != 0 {
		goto cX
	}
	eH = W
cY:
	if 4294967292 < uint32(W-g) {
		goto v
	}
	kE = eH << 2
	eI = l
	eJ = r
	kF = g - eH
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = eI + kE
	bs = eJ + kE
	EA = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = EA
	eK = 4
	EB = *(*int32)(unsafe.Add(a, uint32(bs+eK)))
	*(*int32)(unsafe.Add(a, uint32(br+eK))) = EB
	kG = 8
	EC = *(*int32)(unsafe.Add(a, uint32(bs+kG)))
	*(*int32)(unsafe.Add(a, uint32(br+kG))) = EC
	kH = 12
	ED = *(*int32)(unsafe.Add(a, uint32(bs+kH)))
	*(*int32)(unsafe.Add(a, uint32(br+kH))) = ED
	kI = 16
	kJ = kF - eK
	if kJ != 0 {
		eI = eI + kI
		eJ = eJ + kI
		kF = kJ
		goto cZ
	}
v:
	kK = 0 - n
	if kK < n {
		goto c0
	}
	eL = kK
c1:
	eM = eL<<2 + l - 4
	kL = eL + 1
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = kL - 1
	EE = *(*int32)(unsafe.Add(a, uint32(eM)))
	if EE == 0 {
		eM = eM - 4
		kL = kM
		goto c2
	}
	v = l0
	t = kM
	x = l
	y = h
	goto b
cT:
	W = q
	goto R
cU:
	ku = q
	goto cV
cX:
	kA = W << 2
	eF = r + kA
	kB = eE
	eG = l + kA
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = Ez
	kC = 4
	kD = kB - 1
	if kD != 0 {
		eF = eF + kC
		kB = kD
		eG = eG + kC
		goto c3
	}
	eH = eE + W
	goto cY
c0:
	eL = n
	goto c1
ao:
	*(*int32)(unsafe.Add(a, uint32(l))) = eN
	v = l0
	t = q
	x = l
	y = h
	goto b
ap:
	kZ = aF
	eQ = eN
	bu = l
	k0 = bt
	goto ar
as:
	k1 = eQ
	bv = T
	k2 = k0
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = bv + bu
	*(*int32)(unsafe.Add(a, uint32(X))) = k1
	k3 = 4
	Y = kZ + bv
	EF = *(*int32)(unsafe.Add(a, uint32(Y+k3)))
	*(*int32)(unsafe.Add(a, uint32(X+k3))) = EF
	eR = 8
	EG = *(*int32)(unsafe.Add(a, uint32(Y+eR)))
	*(*int32)(unsafe.Add(a, uint32(X+eR))) = EG
	k4 = 12
	EH = *(*int32)(unsafe.Add(a, uint32(Y+k4)))
	*(*int32)(unsafe.Add(a, uint32(X+k4))) = EH
	k5 = 16
	EI = *(*int32)(unsafe.Add(a, uint32(Y+k5)))
	*(*int32)(unsafe.Add(a, uint32(X+k5))) = EI
	k6 = 20
	EJ = *(*int32)(unsafe.Add(a, uint32(Y+k6)))
	*(*int32)(unsafe.Add(a, uint32(X+k6))) = EJ
	k7 = 24
	EK = *(*int32)(unsafe.Add(a, uint32(Y+k7)))
	*(*int32)(unsafe.Add(a, uint32(X+k7))) = EK
	k8 = 28
	EL = *(*int32)(unsafe.Add(a, uint32(Y+k8)))
	*(*int32)(unsafe.Add(a, uint32(X+k8))) = EL
	k9 = 32
	la = bv + k9
	lb = *(*int32)(unsafe.Add(a, uint32(Y+k9)))
	lc = k2 - eR
	if lc != 0 {
		k1 = lb
		bv = la
		k2 = lc
		goto c4
	}
	ld = lb
	le = la + bu
	goto at
aG:
	m.StepsLeft = b - 1
	e6 = Fn16591(m, g)
	a = m.M
	b = m.StepsLeft
	bE = 1
	e7 = e6 >> (uint(bE) % 32)
	if e7 < (g+bE)>>(uint(bE)%32) {
		goto c5
	}
	lT = e7
c6:
	if e7 < g {
		goto c7
	}
	lU = 0
c8:
	c = g
	e8 = e6<<(uint(bE)%32) + lU + 4
	lV = g
	f = r
	lW = lk
	o = T
	e9 = aq
	aJ = T
	goto aW
aF:
	lf = r
	lg = T
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = lg + 1
	bx = lf + 4
	eT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if eT == 0 {
		lf = bx
		lg = bw
		goto c9
	}
	lh = 0 - n
	if lh < n {
		goto da
	}
	li = lh
db:
	lj = li - bw
	if eT&1 == 0 {
		ll = eT
		aG = bx
		lm = bw
		au = lj
		goto aH
	}
	bA = lj
	lO = bx
	bB = bw
	lP = aq
	lQ = T
	goto aP
da:
	li = n
	goto db
aI:
	eV = aq - (eU+15)&-16
	m.G0 = eV
	z = ll
	av = eV
	ln = eV
	goto aJ
g:
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(aH&(0-aH))+uint32(_consts[5]))))
	H = by + EQ
	goto aL
dc:
	if z&16711680 != 0 {
		goto dd
	}
	if z != 0 {
		goto de
	}
	aH = 0
	by = 30
	goto g
aK:
	if z&65280 == 0 {
		goto dc
	}
	aH = int32(uint32(z) >> 8)
	by = 6
	goto g
dd:
	aH = int32(uint32(z) >> 16)
	by = 14
	goto g
de:
	aH = int32(uint32(z) >> 24)
	by = 22
	goto g
aM:
	eX = av
	lp = aG
	lq = lo
	lr = eW
	ls = bz
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = 4
	eY = lp + lt
	lu = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = int32(int64(lr) + int64(lu<<(uint(aI)%32)))
	lv = 1
	lw = ls - lv
	lx = eX + lt
	ly = int32(uint32(lu) >> (uint(H) % 32))
	lz = lq - lv
	if lz != 0 {
		eX = lx
		lp = eY
		lq = lz
		lr = ly
		ls = lw
		goto df
	}
	eZ = lx
	lA = eY
	e0 = ly
	lB = lw
	goto aN
aQ:
	bC = bB
	goto aR
aS:
	lR = e4
	goto aT
aU:
	lS = lR
	goto aV
c5:
	lT = e6
	goto c6
c7:
	lU = lT
	goto c8
aX:
	lY = e8
	goto aY
aZ:
	fb = e9 - (fa+15)&-16
	m.G0 = fb
	d = fb
	bF = fb
	goto a0
F:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(k+U<<2-4)))
	if uint32(cR) < 256 {
		goto dg
	}
	to = 9
dh:
	if uint32(cR) < 16777216 {
		goto di
	}
	tp = 25
dj:
	if uint32(cR) < 65536 {
		goto dk
	}
	g3 = tp
dl:
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cR)>>(uint(g3)%32)))+uint32(_consts[5]))))
	a1 = F9 + U<<5 + g3 - 33
	g4 = 23104880
	tq = T
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = tq + 1
	Ga = *(*int32)(unsafe.Add(a, uint32(g4)))
	if uint32(Ga) < uint32(a1) {
		g4 = g4 + 4
		tq = j
		goto dm
	}
	ar = j - 1
	if c <= 99 {
		goto dn
	}
	g6 = c << 2
	if uint32(g6) <= 32512 {
		goto do
	}
	m.StepsLeft = b - 1
	Gb = Fn16532(m, w+4, g6)
	a = m.M
	b = m.StepsLeft
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	tu = w
	g8 = Gb
dp:
	m.StepsLeft = b - 1
	Fn16650(m, g8, f, c, e)
	a = m.M
	b = m.StepsLeft
	Gd = m.ExcPending
	if Gd != 0 {
		goto a
	}
	tv = tu
	p = g8
dq:
	g9 = c << (uint(ar) % 32) << 2
	if uint32(g9) <= 32512 {
		goto dr
	}
	m.StepsLeft = b - 1
	Ge = Fn16532(m, w+4, g9)
	a = m.M
	b = m.StepsLeft
	Gf = m.ExcPending
	if Gf != 0 {
		goto a
	}
	K = Ge
ds:
	m.StepsLeft = b - 1
	Fn16706(m, K, ay, q, f, c)
	a = m.M
	b = m.StepsLeft
	Gg = m.ExcPending
	if Gg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16593(m, e, K, c)
	a = m.M
	b = m.StepsLeft
	Gh = m.ExcPending
	if Gh != 0 {
		goto a
	}
	if c <= 99 {
		goto dt
	}
	m.StepsLeft = b - 1
	Fn16705(m, d, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	Go = m.ExcPending
	if Go != 0 {
		goto a
	}
S:
	if j != 1 {
		goto du
	}
dv:
	if uint32(a1) <= uint32(j) {
		goto dw
	}
	cZ = a1 - j
	uF = k + int32(uint32(cZ)>>3)&536870908
	Gz = *(*int32)(unsafe.Add(a, uint32(uF)))
	uG = int32(uint32(Gz) >> (uint(cZ) % 32))
	uH = 32 - cZ&31
	if uint32(uH) <= uint32(ar) {
		goto dx
	}
	uI = uG
dy:
	uJ = cZ
	uK = j
	uL = uI
dz:
	uM = -1
	A = uL & int32(int64(uM<<(uint(uK)%32))^int64(uM))
	if A&255 == 0 {
		goto dA
	}
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(A&(0-A))+uint32(_consts[5]))))
	hn = GB - 2
dB:
	ab = uJ + hn
	if c != 0 {
		goto dC
	}
dD:
	if ab == 0 {
		goto c
	}
	N = ab
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vf = 1
	c5 = N - vf
	GK = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(c5)>>3)&536870908)))
	if int32(uint32(GK)>>(uint(c5)%32))&vf == 0 {
		goto dE
	}
	if uint32(N) < uint32(j) {
		goto dF
	}
	hI = j
dG:
	if uint32(N) <= uint32(j) {
		goto dH
	}
	hJ = N + (0 - j)
	v1 = k + int32(uint32(hJ)>>3)&536870908
	G1 = *(*int32)(unsafe.Add(a, uint32(v1)))
	v2 = int32(uint32(G1) >> (uint(hJ) % 32))
	v3 = 32 - hJ&31
	if uint32(v3) <= uint32(ar) {
		goto dI
	}
	v4 = v2
dJ:
	v5 = v4
	v6 = j
dK:
	B = int32(int64(int32(-1)<<(uint(v6)%32))^int64(int32(-1))) & v5
	if B&255 == 0 {
		goto dL
	}
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(B&(0-B))+uint32(_consts[5]))))
	dd = G3 - 2
dM:
	v7 = hI
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G5 = m.G0
	P = G5 - 400
	m.G0 = P
	if c == 1 {
		goto dO
	}
	we = c - 1
	wf = d + 4
	G6 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	G7 = Fn16531(m, P, wf, we, G6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P+we<<2))) = G7
	if 3 <= c {
		goto dP
	}
	if c <= 0 {
		goto dQ
	}
dR:
	hR = d
	df = e
	wk = c
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wl = *(*int32)(unsafe.Add(a, uint32(hR)))
	wm = 65535
	hS = wl & wm
	wn = hS * hS
	dg = 16
	hT = int32(uint32(wl) >> (uint(dg) % 32))
	wo = hS * hT
	hU = int32(uint32(wn)>>(uint(dg)%32)) + wo<<1
	*(*int32)(unsafe.Add(a, uint32(df))) = hU<<(uint(dg)%32) | wn&wm
	wp = hT * hT
	if uint32(hU) < uint32(wo) {
		goto dT
	}
	wq = wp
dU:
	*(*int32)(unsafe.Add(a, uint32(df+4))) = int32(uint32(hU)>>(uint(dg)%32)) + wq
	wr = wk - 1
	if wr != 0 {
		hR = hR + 4
		df = df + 8
		wk = wr
		goto dS
	}
dQ:
	ws = 4
	wt = e + c<<3 - ws
	wu = 1
	wv = c<<(uint(wu)%32) - 2
	m.StepsLeft = b - 1
	Ha = Fn16535(m, P, P, wv, wu)
	a = m.M
	b = m.StepsLeft
	ww = e + ws
	m.StepsLeft = b - 1
	Hb = Fn16528(m, ww, ww, P, wv)
	a = m.M
	b = m.StepsLeft
	Hc = *(*int32)(unsafe.Add(a, uint32(wt)))
	*(*int32)(unsafe.Add(a, uint32(wt))) = Ha + Hb + Hc
dV:
	m.G0 = P + 400
	Hd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto dW
	}
	hV = e
dX:
	m.StepsLeft = b - 1
	Hg = Fn16528(m, d, hV, hV-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Hg != 0 {
		goto dY
	}
dZ:
	wT = v7 - 1
	if dd != wT {
		v7 = wT
		goto dN
	}
	hZ = 2
	wU = K + int32(uint32(int32(uint32(B)>>(uint(dd)%32)))>>1)*c<<(uint(hZ)%32)
	wV = c << (uint(hZ) % 32)
	Hj = *(*int32)(unsafe.Add(a, uint32(wU)))
	m.StepsLeft = b - 1
	Hk = Fn16531(m, e, d, c, Hj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e+wV))) = Hk
	if hZ <= c {
		goto d0
	}
d1:
	w0 = N - (hI - dd)
	Hn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto d2
	}
	h1 = e
d3:
	m.StepsLeft = b - 1
	Hq = Fn16528(m, d, h1, h1-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Hq != 0 {
		goto d4
	}
d5:
	if w0 != 0 {
		N = w0
		goto T
	}
c:
	if c == 0 {
		goto h
	}
	zS = *(*int32)(unsafe.Add(a, uint32(d)))
	zT = c - 1
	if zT == 0 {
		Al = zS
		goto U
	}
	iG = zS
	dJ = zT
d6:
	zU = dJ & 7
	if zU == 0 {
		goto d7
	}
	iH = e
	zV = iG
	zW = dJ
	zX = zU
	zY = d
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = zV
	zZ = 1
	z0 = zW - zZ
	z1 = 4
	z2 = iH + z1
	iI = zY + z1
	z3 = *(*int32)(unsafe.Add(a, uint32(iI)))
	z4 = zX - zZ
	if z4 != 0 {
		iH = z2
		zV = z3
		zW = z0
		zX = z4
		zY = iI
		goto d8
	}
	dK = z2
	iJ = z3
	z5 = z0
	z6 = iI
d9:
	if 7 <= uint32(c-2) {
		goto ea
	}
	Aj = iJ
	Ak = dK
eb:
	*(*int32)(unsafe.Add(a, uint32(Ak))) = Aj
	iL = c << 2
	if iL != 0 {
		goto ec
	}
ed:
	if c <= 99 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn16705(m, d, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	Io = m.ExcPending
	if Io != 0 {
		goto a
	}
V:
	dP = c<<2 - 4
	AI = c + 1
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AJ = AI - 1
	if AJ <= 0 {
		goto ef
	}
	AK = *(*int32)(unsafe.Add(a, uint32(dP+d)))
	AL = *(*int32)(unsafe.Add(a, uint32(dP+f)))
	if AK == AL {
		dP = dP - 4
		AI = AJ
		goto ee
	}
	if uint32(AK) <= uint32(AL) {
		goto W
	}
ef:
	AM = 0
	if c != 1 {
		goto eg
	}
	A0 = d
	A1 = d
	A2 = f
	A3 = AM
eh:
	Iv = *(*int32)(unsafe.Add(a, uint32(A1)))
	Iw = *(*int32)(unsafe.Add(a, uint32(A2)))
	*(*int32)(unsafe.Add(a, uint32(A0))) = Iv - Iw - A3
W:
	A4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if A4 == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn16533(m, A4)
	a = m.M
	b = m.StepsLeft
	Ix = m.ExcPending
	if Ix != 0 {
		goto a
	}
	goto M
bk:
	ml = c << 2
	if ml != 0 {
		goto ei
	}
ej:
	*(*int32)(unsafe.Add(a, uint32(d+int32(uint32(bK)>>3)&268435452))) = int32(1) << (uint(bK) % 32)
	goto p
a1:
	l4 = 1
	goto a2
a3:
	l5 = 17
	goto a4
a5:
	bH = l4
	goto a6
a7:
	l8 = fc
	goto a8
a9:
	l9 = 17
	goto ba
bb:
	fd = l8
	goto bc
bd:
	mb = fc
	goto be
bf:
	mc = 17
	goto bg
bh:
	fe = mb
	goto bi
bj:
	ff = bI - aL
	me = k + int32(uint32(ff)>>3)&536870908
	E0 = *(*int32)(unsafe.Add(a, uint32(me)))
	mf = int32(uint32(E0) >> (uint(ff) % 32))
	mg = 32 - ff&31
	if uint32(mg) < uint32(aL) {
		goto ek
	}
	mh = mf
el:
	mi = -1
	fg = mh & int32(int64(mi<<(uint(aL)%32))^int64(mi))
	if uint32(aA) <= uint32(fg) {
		mk = fg
		goto bl
	}
	bL = fg
	fh = aL
	goto bm
ek:
	E1 = *(*int32)(unsafe.Add(a, uint32(me)+4))
	mh = int32(int64(E1<<(uint(mg)%32)) | int64(mf))
	goto el
ei:
	base.MemoryFill(m, d, int32(0), ml)
	goto ej
bn:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	mm = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = mm << (uint(bL) % 32)
	fi = 2
	mn = int32(uint32(i) >> (uint(mm) % 32))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(mn&127)+uint32(_consts[6]))))
	mp = (fi - i*mo) * mo
	mq = mp * (fi - mp*i)
	bM = int32(uint32(i) >> 16)
	bN = i & 65535
	if i < 0 {
		goto em
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e+8-4)))
	if uint32(i) <= uint32(fr) {
		goto en
	}
	mW = 4
	E3 = *(*int32)(unsafe.Add(a, uint32(e+mW-mW)))
	bT = 1
	mX = fr
	bU = E3
eo:
	if uint32(i) < 256 {
		goto ep
	}
	mY = 9
eq:
	if uint32(i) < 16777216 {
		goto er
	}
	mZ = 25
es:
	if uint32(i) < 65536 {
		goto et
	}
	fs = mZ
eu:
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(fs)%32)))+uint32(_consts[5]))))
	m0 = fs + E4
	m1 = m0 - 1
	aO = 33 - m0
	s = i << (uint(aO) % 32)
	m2 = int32(int64(s) ^ int64(int32(-1)))
	m3 = 16
	bV = int32(uint32(s) >> (uint(m3) % 32))
	aP = base.I32_div_u_s(m2, bV)
	m4 = 65535
	ft = (m2-bV*aP)<<(uint(m3)%32) | m4
	m5 = s & m4
	fu = m5 * aP
	if uint32(fu) <= uint32(ft) {
		bW = aP
		bX = ft
		goto w
	}
	m6 = aP - 1
	aQ = int32(int64(ft) + int64(s))
	if uint32(aQ) < uint32(s) {
		goto ev
	}
	if uint32(fu) <= uint32(aQ) {
		goto ew
	}
	bW = aP - 2
	bX = int32(int64(aQ) + int64(s))
w:
	m7 = int32(int64(mX<<(uint(aO)%32)) | int64(int32(uint32(bU)>>(uint(m1)%32))))
	m8 = bX - fu
	bY = base.I32_div_u_s(m8, bV)
	m9 = (m8-bY*bV)<<16 | 65535
	na = bY * m5
	if uint32(m9) < uint32(na) {
		goto ex
	}
	bZ = bY
ey:
	nf = bZ | bW<<16
	if bT <= 1 {
		goto ez
	}
	fv = int32(uint32(nf) >> 16)
	fw = bZ & 65535
	fx = bT<<2 + e - 8
	b0 = m7
	ng = bU
	nh = bT - 1
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ni = 16
	nj = int32(uint32(b0) >> (uint(ni) % 32))
	nk = nj * fv
	nl = nj * fw
	nm = b0 & 65535
	nn = nm * fw
	fy = nl + nm*fv + int32(uint32(nn)>>(uint(ni)%32))
	if uint32(fy) < uint32(nl) {
		goto eB
	}
	no = nk
eC:
	np = 16
	nq = nn&65535 | fy<<(uint(np)%32)
	fz = *(*int32)(unsafe.Add(a, uint32(fx)))
	nr = int32(int64(ng<<(uint(aO)%32)) | int64(int32(uint32(fz)>>(uint(m1)%32))))
	ns = nq + nr
	nt = (b0+(no+int32(uint32(fy)>>(uint(np)%32)))^-1-base.B2i32(uint32(ns) < uint32(nq)))*s + nr
	if uint32(ns) < uint32(nt) {
		goto eD
	}
	nu = 0
eE:
	fA = nu + nt
	if uint32(s) <= uint32(fA) {
		goto eF
	}
	fB = fA
eG:
	nv = nh - 1
	if 0 < nv {
		fx = fx - 4
		b0 = fB
		ng = fz
		nh = nv
		goto eA
	}
	b1 = fB
	fC = fv
	fD = fw
	nw = fz
eH:
	nx = 16
	ny = int32(uint32(b1) >> (uint(nx) % 32))
	nz = ny * fC
	nA = ny * fD
	nB = b1 & 65535
	nC = nB * fD
	fE = nA + nB*fC + int32(uint32(nC)>>(uint(nx)%32))
	if uint32(fE) < uint32(nA) {
		goto eI
	}
	nD = nz
eJ:
	nE = 16
	nF = nC&65535 | fE<<(uint(nE)%32)
	nG = nw << (uint(aO) % 32)
	nH = int32(int64(nF) + int64(nG))
	nI = int32(int64((b1+(nD+int32(uint32(fE)>>(uint(nE)%32)))^-1-base.B2i32(uint32(nH) < uint32(nF)))*s) + int64(nG))
	if uint32(nH) < uint32(nI) {
		goto eK
	}
	nJ = 0
eL:
	fF = nJ + nI
	if uint32(s) <= uint32(fF) {
		goto eM
	}
	nK = fF
eN:
	nL = int32(uint32(nK) >> (uint(aO) % 32))
eO:
	b2 = lZ + bH + l6 - fh - 34
	fG = nL
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nM = 16
	fH = int32(uint32(fG) >> (uint(nM) % 32))
	nN = fH * fH
	fI = fG & 65535
	nO = fI * fI
	nP = fI * fH
	fJ = int32(uint32(nO)>>(uint(nM)%32)) + nP<<1
	if uint32(fJ) < uint32(nP) {
		goto eQ
	}
	nQ = nN
eR:
	b3 = 16
	nR = nQ + int32(uint32(fJ)>>(uint(b3)%32))
	nS = (nO&65533 | fJ<<(uint(b3)%32)) * mq
	nT = int32(uint32(nS) >> (uint(b3) % 32))
	nU = nT * bM
	nV = nS & 65535
	nW = nV * bM
	nX = nW + nT*bN + int32(uint32(nV*bN)>>(uint(b3)%32))
	if uint32(nX) < uint32(nW) {
		goto eS
	}
	nY = nU
eT:
	nZ = nY + int32(uint32(nX)>>16)
	if uint32(nR) < uint32(nZ) {
		goto eU
	}
	n0 = 0
eV:
	fK = n0 + (nR - nZ)
	if uint32(mn) < uint32(fK) {
		goto eW
	}
	n1 = 0
eX:
	E5 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(b2)>>3)&536870908)))
	if int32(uint32(E5)>>(uint(b2)%32))&1 != 0 {
		goto eY
	}
	fL = fK
eZ:
	n2 = b2 - 1
	if n2 != -1 {
		b2 = n2
		fG = fL
		goto eP
	}
	n3 = fL * mq
	n4 = 16
	n5 = int32(uint32(n3) >> (uint(n4) % 32))
	n6 = n5 * bM
	n7 = n3 & 65535
	n8 = n7 * bM
	n9 = n8 + n5*bN + int32(uint32(n7*bN)>>(uint(n4)%32))
	if uint32(n9) < uint32(n8) {
		goto e0
	}
	oa = n6
e1:
	ob = oa + int32(uint32(n9)>>16)
	if ob != 0 {
		goto e2
	}
	oc = 0
e3:
	*(*int32)(unsafe.Add(a, uint32(d))) = oc
	goto p
em:
	mr = *(*int32)(unsafe.Add(a, uint32(e+8-4)))
	if uint32(i) <= uint32(mr) {
		goto e4
	}
	ms = 0
e5:
	mt = i ^ -1
	mu = 16
	bO = int32(uint32(i) >> (uint(mu) % 32))
	aM = base.I32_div_u_s(mt, bO)
	mv = 65535
	fj = (mt-aM*bO)<<(uint(mu)%32) | mv
	mw = i & mv
	fk = aM * mw
	if uint32(fk) <= uint32(fj) {
		bP = aM
		bQ = fj
		goto x
	}
	mx = aM - 1
	aN = i + fj
	if uint32(aN) < uint32(i) {
		goto e6
	}
	if uint32(fk) <= uint32(aN) {
		goto e7
	}
	bP = aM - 2
	bQ = i + aN
x:
	my = bQ - fk
	bR = base.I32_div_u_s(my, bO)
	mz = (my-bR*bO)<<16 | 65535
	mA = bR * mw
	if uint32(mz) < uint32(mA) {
		goto e8
	}
	fl = bR
e9:
	mF = fl & 65535
	mG = 8
	mH = 16
	mI = int32(uint32(fl|bP<<(uint(mH)%32)) >> (uint(mH) % 32))
	fm = mG + e - mG
	bS = mr - ms
	mJ = 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	mK = 16
	mL = int32(uint32(bS) >> (uint(mK) % 32))
	mM = mL * mI
	mN = mL * mF
	mO = bS & 65535
	mP = mO * mF
	fo = mN + mO*mI + int32(uint32(mP)>>(uint(mK)%32))
	if uint32(fo) < uint32(mN) {
		goto fb
	}
	mQ = mM
fc:
	mR = 16
	mS = fn + (mP&65535 | fo<<(uint(mR)%32))
	mT = fn - (bS+(mQ+int32(uint32(fo)>>(uint(mR)%32)))+base.B2i32(uint32(mS) < uint32(fn))+1)*i
	if uint32(mS) < uint32(mT) {
		goto fd
	}
	mU = 0
fe:
	fp = mU + mT
	if uint32(i) <= uint32(fp) {
		goto ff
	}
	fq = fp
fg:
	mV = mJ - 1
	if 0 < mV {
		fm = fm - 4
		bS = fq
		mJ = mV
		goto fa
	}
	nL = fq
	goto eO
e4:
	ms = i
	goto e5
e6:
	bP = mx
	bQ = aN
	goto x
e7:
	bP = mx
	bQ = aN
	goto x
e8:
	mB = -1
	mC = i + mz
	if uint32(mC) < uint32(mA) {
		goto fh
	}
	mD = mB
fi:
	if uint32(mC) < uint32(i) {
		goto fj
	}
	mE = mD
fk:
	fl = bR + mE
	goto e9
fh:
	mD = -2
	goto fi
fj:
	mE = mB
	goto fk
fb:
	mQ = mM + 65536
	goto fc
fd:
	mU = i
	goto fe
ff:
	fq = fp - i
	goto fg
en:
	bT = fi
	mX = 0
	bU = fr
	goto eo
ep:
	mY = 1
	goto eq
er:
	mZ = 17
	goto es
et:
	fs = mY
	goto eu
ev:
	bW = m6
	bX = aQ
	goto w
ew:
	bW = m6
	bX = aQ
	goto w
ex:
	nb = -1
	nc = int32(int64(m9) + int64(s))
	if uint32(nc) < uint32(na) {
		goto fl
	}
	nd = nb
fm:
	if uint32(nc) < uint32(s) {
		goto fn
	}
	ne = nd
fo:
	bZ = bY + ne
	goto ey
fl:
	nd = -2
	goto fm
fn:
	ne = nb
	goto fo
ez:
	b1 = m7
	fC = int32(uint32(nf) >> 16)
	fD = bZ & 65535
	nw = bU
	goto eH
eB:
	no = nk + 65536
	goto eC
eD:
	nu = s
	goto eE
eF:
	fB = fA - s
	goto eG
eI:
	nD = nz + 65536
	goto eJ
eK:
	nJ = s
	goto eL
eM:
	nK = fF - s
	goto eN
eQ:
	nQ = nN + 65536
	goto eR
eS:
	nY = nU + 65536
	goto eT
eU:
	n0 = i
	goto eV
eW:
	n1 = i
	goto eX
eY:
	fL = fK<<1 - n1
	goto eZ
e0:
	oa = n6 + 65536
	goto e1
e2:
	oc = i - ob
	goto e3
bo:
	od = 2
	fM = *(*int32)(unsafe.Add(a, uint32(f)))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(fM)>>1)&127)+uint32(_consts[6]))))
	of = (od - fM*oe) * oe
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = (of*fM - od) * of
	aR = I + 8
	goto br
bp:
	og = I - (fN+15)&-16
	m.G0 = og
	fO = og
	goto bq
bs:
	oj = fP
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fa = m.G0
	J = Fa - 400
	m.G0 = J
	if c == 1 {
		goto fq
	}
	oq = c - 1
	or = d + 4
	Fb = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fc = Fn16531(m, J, or, oq, Fb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J+oq<<2))) = Fc
	if 3 <= c {
		goto fr
	}
	if c <= 0 {
		goto fs
	}
ft:
	fZ = d
	b6 = e
	ow = c
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = *(*int32)(unsafe.Add(a, uint32(fZ)))
	oy = 65535
	f0 = ox & oy
	oz = f0 * f0
	b7 = 16
	f1 = int32(uint32(ox) >> (uint(b7) % 32))
	oA = f0 * f1
	f2 = int32(uint32(oz)>>(uint(b7)%32)) + oA<<1
	*(*int32)(unsafe.Add(a, uint32(b6))) = f2<<(uint(b7)%32) | oz&oy
	oB = f1 * f1
	if uint32(f2) < uint32(oA) {
		goto fv
	}
	oC = oB
fw:
	*(*int32)(unsafe.Add(a, uint32(b6+4))) = int32(uint32(f2)>>(uint(b7)%32)) + oC
	oD = ow - 1
	if oD != 0 {
		fZ = fZ + 4
		b6 = b6 + 8
		ow = oD
		goto fu
	}
fs:
	oE = 4
	oF = e + c<<3 - oE
	oG = 1
	oH = c<<(uint(oG)%32) - 2
	m.StepsLeft = b - 1
	Ff = Fn16535(m, J, J, oH, oG)
	a = m.M
	b = m.StepsLeft
	oI = e + oE
	m.StepsLeft = b - 1
	Fg = Fn16528(m, oI, oI, J, oH)
	a = m.M
	b = m.StepsLeft
	Fh = *(*int32)(unsafe.Add(a, uint32(oF)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = Ff + Fg + Fh
fx:
	m.G0 = J + 400
	Fi = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 0 < c {
		goto fy
	}
	f3 = e
fz:
	m.StepsLeft = b - 1
	Fl = Fn16528(m, d, f3, f3-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Fl != 0 {
		goto fA
	}
fB:
	cb = c<<2 - 4
	o5 = c + 1
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = o5 - 1
	if o6 <= 0 {
		goto fD
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(cb+d)))
	o8 = *(*int32)(unsafe.Add(a, uint32(cb+f)))
	if o7 == o8 {
		cb = cb - 4
		o5 = o6
		goto fC
	}
	if uint32(o7) <= uint32(o8) {
		goto X
	}
fD:
	o9 = 0
	if c != 1 {
		goto fE
	}
	pn = d
	po = d
	pp = f
	pq = o9
fF:
	Fo = *(*int32)(unsafe.Add(a, uint32(po)))
	Fp = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pn))) = Fo - Fp - pq
X:
	pr = 1
	cf = oj - pr
	Fq = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cf)>>3)&536870908)))
	if int32(uint32(Fq)>>(uint(cf)%32))&pr == 0 {
		goto y
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(fR)))
	aT = 1
	ga = 31
	aU = d + c<<2
	ps = aU - 4
	Fs = *(*int32)(unsafe.Add(a, uint32(ps)))
	gb = Fs << (uint(aT) % 32)
	gc = c - aT
	if gc == 0 {
		gf = gb
		gg = aU
		goto Y
	}
	if gc&1 != 0 {
		goto fG
	}
	pw = ps
	gd = gb
	ge = aU
	px = gc
fH:
	if c == 2 {
		gf = gd
		gg = ge
		goto Y
	}
	py = 8
	cg = pw - py
	pz = gd
	ch = ge - py
	pA = px
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pB = 4
	pC = *(*int32)(unsafe.Add(a, uint32(cg+pB)))
	*(*int32)(unsafe.Add(a, uint32(ch+pB))) = pz | int32(uint32(pC)>>(uint(ga)%32))
	pD = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = pC<<(uint(aT)%32) | int32(uint32(pD)>>(uint(ga)%32))
	pE = 8
	pF = ch - pE
	pG = pD << (uint(aT) % 32)
	pH = pA - 2
	if pH != 0 {
		cg = cg - pE
		pz = pG
		ch = pF
		pA = pH
		goto fI
	}
	gf = pG
	gg = pF + 8
Y:
	*(*int32)(unsafe.Add(a, uint32(gg-4))) = gf
	if int32(uint32(Fr)>>(uint(fQ)%32)) == 0 {
		goto y
	}
	pI = 0
	if c != 1 {
		goto fJ
	}
	pW = d
	pX = d
	pY = f
	pZ = pI
fK:
	Ft = *(*int32)(unsafe.Add(a, uint32(pX)))
	Fu = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pW))) = Ft - Fu - pZ
y:
	if cf != 0 {
		oj = cf
		goto fp
	}
	goto J
fq:
	ok = *(*int32)(unsafe.Add(a, uint32(d)))
	ol = 65535
	fS = ok & ol
	om = fS * fS
	b5 = 16
	fT = int32(uint32(ok) >> (uint(b5) % 32))
	on = fS * fT
	fU = int32(uint32(om)>>(uint(b5)%32)) + on<<1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU<<(uint(b5)%32) | om&ol
	oo = fT * fT
	if uint32(fU) < uint32(on) {
		goto fL
	}
	op = oo
fM:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(fU)>>(uint(b5)%32)) + op
	goto fx
fL:
	op = oo + 65536
	goto fM
fr:
	os = 2
	fV = or
	fW = c - os
	fX = J + c<<(uint(os)%32)
	fY = J | 8
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = 4
	ou = fV + ot
	Fd = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.StepsLeft = b - 1
	Fe = Fn16534(m, fY, ou, fW, Fd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(fX))) = Fe
	ov = fW - 1
	if ov != 0 {
		fV = ou
		fW = ov
		fX = fX + ot
		fY = fY + 8
		goto fN
	}
	goto ft
fv:
	oC = oB + 65536
	goto fw
fy:
	aS = e
	oJ = c + 1
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.StepsLeft = b - 1
	Fk = Fn16534(m, aS, f, c, Fj*Fi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aS))) = Fk
	oK = aS + 4
	oL = 1
	oM = oJ - oL
	if uint32(oL) < uint32(oM) {
		aS = oK
		oJ = oM
		goto fO
	}
	f3 = oK
	goto fz
fA:
	oN = 0
	if c != 1 {
		goto fP
	}
	o1 = d
	o2 = d
	o3 = f
	o4 = oN
fQ:
	Fm = *(*int32)(unsafe.Add(a, uint32(o2)))
	Fn = *(*int32)(unsafe.Add(a, uint32(o3)))
	*(*int32)(unsafe.Add(a, uint32(o1))) = Fm - Fn - o4
fR:
	goto fB
fP:
	b8 = d
	b9 = d
	ca = f
	oO = c & -2
	f4 = oN
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b9)))
	oQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	oR = oP - oQ
	*(*int32)(unsafe.Add(a, uint32(b8))) = oR - f4
	f5 = 4
	oS = *(*int32)(unsafe.Add(a, uint32(b9+f5)))
	oT = *(*int32)(unsafe.Add(a, uint32(ca+f5)))
	oU = oS - oT
	oV = base.B2i32(uint32(oP) < uint32(oQ)) | base.B2i32(uint32(oR) < uint32(f4))
	*(*int32)(unsafe.Add(a, uint32(b8+f5))) = oU - oV
	oW = base.B2i32(uint32(oS) < uint32(oT)) | base.B2i32(uint32(oU) < uint32(oV))
	f6 = 8
	oX = b8 + f6
	oY = ca + f6
	oZ = b9 + f6
	o0 = oO - 2
	if o0 != 0 {
		b8 = oX
		b9 = oZ
		ca = oY
		oO = o0
		f4 = oW
		goto fS
	}
	if c&1 == 0 {
		goto fR
	}
	o1 = oX
	o2 = oZ
	o3 = oY
	o4 = oW
	goto fQ
fE:
	cc = d
	cd = d
	ce = f
	pa = c & -2
	f7 = o9
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pb = *(*int32)(unsafe.Add(a, uint32(cd)))
	pc = *(*int32)(unsafe.Add(a, uint32(ce)))
	pd = pb - pc
	*(*int32)(unsafe.Add(a, uint32(cc))) = pd - f7
	f8 = 4
	pe = *(*int32)(unsafe.Add(a, uint32(cd+f8)))
	pf = *(*int32)(unsafe.Add(a, uint32(ce+f8)))
	pg = pe - pf
	ph = base.B2i32(uint32(pb) < uint32(pc)) | base.B2i32(uint32(pd) < uint32(f7))
	*(*int32)(unsafe.Add(a, uint32(cc+f8))) = pg - ph
	pi = base.B2i32(uint32(pe) < uint32(pf)) | base.B2i32(uint32(pg) < uint32(ph))
	f9 = 8
	pj = cc + f9
	pk = ce + f9
	pl = cd + f9
	pm = pa - 2
	if pm != 0 {
		cc = pj
		cd = pl
		ce = pk
		pa = pm
		f7 = pi
		goto fT
	}
	if c&1 == 0 {
		goto X
	}
	pn = pj
	po = pl
	pp = pk
	pq = pi
	goto fF
fG:
	pt = aU - 4
	pu = aU - 8
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pt))) = gb | int32(uint32(pv)>>(uint(ga)%32))
	pw = pu
	gd = pv << (uint(aT) % 32)
	ge = pt
	px = c - 2
	goto fH
fJ:
	ci = d
	cj = d
	ck = f
	pJ = c & -2
	gh = pI
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(cj)))
	pL = *(*int32)(unsafe.Add(a, uint32(ck)))
	pM = pK - pL
	*(*int32)(unsafe.Add(a, uint32(ci))) = pM - gh
	gi = 4
	pN = *(*int32)(unsafe.Add(a, uint32(cj+gi)))
	pO = *(*int32)(unsafe.Add(a, uint32(ck+gi)))
	pP = pN - pO
	pQ = base.B2i32(uint32(pK) < uint32(pL)) | base.B2i32(uint32(pM) < uint32(gh))
	*(*int32)(unsafe.Add(a, uint32(ci+gi))) = pP - pQ
	pR = base.B2i32(uint32(pN) < uint32(pO)) | base.B2i32(uint32(pP) < uint32(pQ))
	gj = 8
	pS = ci + gj
	pT = ck + gj
	pU = cj + gj
	pV = pJ - 2
	if pV != 0 {
		ci = pS
		cj = pU
		ck = pT
		pJ = pV
		gh = pR
		goto fU
	}
	if c&1 == 0 {
		goto y
	}
	pW = pS
	pX = pU
	pY = pT
	pZ = pR
	goto fK
bt:
	p0 = fP
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16593(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	Fv = m.ExcPending
	if Fv != 0 {
		goto a
	}
	Fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 0 < c {
		goto fW
	}
	gk = e
fX:
	m.StepsLeft = b - 1
	Fz = Fn16528(m, d, gk, gk-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Fz != 0 {
		goto fY
	}
fZ:
	co = c<<2 - 4
	qn = c + 1
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qo = qn - 1
	if qo <= 0 {
		goto f1
	}
	qp = *(*int32)(unsafe.Add(a, uint32(co+d)))
	qq = *(*int32)(unsafe.Add(a, uint32(co+f)))
	if qp == qq {
		co = co - 4
		qn = qo
		goto f0
	}
	if uint32(qp) <= uint32(qq) {
		goto Z
	}
f1:
	qr = 0
	if c != 1 {
		goto f2
	}
	qF = d
	qG = d
	qH = f
	qI = qr
f3:
	FC = *(*int32)(unsafe.Add(a, uint32(qG)))
	FD = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = FC - FD - qI
Z:
	qJ = 1
	cs = p0 - qJ
	FE = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(cs)>>3)&536870908)))
	if int32(uint32(FE)>>(uint(cs)%32))&qJ == 0 {
		goto z
	}
	FF = *(*int32)(unsafe.Add(a, uint32(fR)))
	aW = 1
	gs = 31
	aX = d + c<<2
	qK = aX - 4
	FG = *(*int32)(unsafe.Add(a, uint32(qK)))
	gt = FG << (uint(aW) % 32)
	gu = c - aW
	if gu == 0 {
		gx = gt
		gy = aX
		goto aa
	}
	if gu&1 != 0 {
		goto f4
	}
	qO = qK
	gv = gt
	gw = aX
	qP = gu
f5:
	if c == 2 {
		gx = gv
		gy = gw
		goto aa
	}
	qQ = 8
	ct = qO - qQ
	qR = gv
	cu = gw - qQ
	qS = qP
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = 4
	qU = *(*int32)(unsafe.Add(a, uint32(ct+qT)))
	*(*int32)(unsafe.Add(a, uint32(cu+qT))) = qR | int32(uint32(qU)>>(uint(gs)%32))
	qV = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = qU<<(uint(aW)%32) | int32(uint32(qV)>>(uint(gs)%32))
	qW = 8
	qX = cu - qW
	qY = qV << (uint(aW) % 32)
	qZ = qS - 2
	if qZ != 0 {
		ct = ct - qW
		qR = qY
		cu = qX
		qS = qZ
		goto f6
	}
	gx = qY
	gy = qX + 8
aa:
	*(*int32)(unsafe.Add(a, uint32(gy-4))) = gx
	if int32(uint32(FF)>>(uint(fQ)%32)) == 0 {
		goto z
	}
	q0 = 0
	if c != 1 {
		goto f7
	}
	re = d
	rf = d
	rg = f
	rh = q0
f8:
	FH = *(*int32)(unsafe.Add(a, uint32(rf)))
	FI = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(re))) = FH - FI - rh
z:
	if cs != 0 {
		p0 = cs
		goto fV
	}
	goto J
fW:
	aV = e
	p1 = c + 1
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Fx = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.StepsLeft = b - 1
	Fy = Fn16534(m, aV, f, c, Fx*Fw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV))) = Fy
	p2 = aV + 4
	p3 = 1
	p4 = p1 - p3
	if uint32(p3) < uint32(p4) {
		aV = p2
		p1 = p4
		goto f9
	}
	gk = p2
	goto fX
fY:
	p5 = 0
	if c != 1 {
		goto ga
	}
	qj = d
	qk = d
	ql = f
	qm = p5
gb:
	FA = *(*int32)(unsafe.Add(a, uint32(qk)))
	FB = *(*int32)(unsafe.Add(a, uint32(ql)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = FA - FB - qm
gc:
	goto fZ
ga:
	cl = d
	cm = d
	cn = f
	p6 = c & -2
	gl = p5
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	p8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	p9 = p7 - p8
	*(*int32)(unsafe.Add(a, uint32(cl))) = p9 - gl
	gm = 4
	qa = *(*int32)(unsafe.Add(a, uint32(cm+gm)))
	qb = *(*int32)(unsafe.Add(a, uint32(cn+gm)))
	qc = qa - qb
	qd = base.B2i32(uint32(p7) < uint32(p8)) | base.B2i32(uint32(p9) < uint32(gl))
	*(*int32)(unsafe.Add(a, uint32(cl+gm))) = qc - qd
	qe = base.B2i32(uint32(qa) < uint32(qb)) | base.B2i32(uint32(qc) < uint32(qd))
	gn = 8
	qf = cl + gn
	qg = cn + gn
	qh = cm + gn
	qi = p6 - 2
	if qi != 0 {
		cl = qf
		cm = qh
		cn = qg
		p6 = qi
		gl = qe
		goto gd
	}
	if c&1 == 0 {
		goto gc
	}
	qj = qf
	qk = qh
	ql = qg
	qm = qe
	goto gb
f2:
	cp = d
	cq = d
	cr = f
	qs = c & -2
	gp = qr
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qt = *(*int32)(unsafe.Add(a, uint32(cq)))
	qu = *(*int32)(unsafe.Add(a, uint32(cr)))
	qv = qt - qu
	*(*int32)(unsafe.Add(a, uint32(cp))) = qv - gp
	gq = 4
	qw = *(*int32)(unsafe.Add(a, uint32(cq+gq)))
	qx = *(*int32)(unsafe.Add(a, uint32(cr+gq)))
	qy = qw - qx
	qz = base.B2i32(uint32(qt) < uint32(qu)) | base.B2i32(uint32(qv) < uint32(gp))
	*(*int32)(unsafe.Add(a, uint32(cp+gq))) = qy - qz
	qA = base.B2i32(uint32(qw) < uint32(qx)) | base.B2i32(uint32(qy) < uint32(qz))
	gr = 8
	qB = cp + gr
	qC = cr + gr
	qD = cq + gr
	qE = qs - 2
	if qE != 0 {
		cp = qB
		cq = qD
		cr = qC
		qs = qE
		gp = qA
		goto ge
	}
	if c&1 == 0 {
		goto Z
	}
	qF = qB
	qG = qD
	qH = qC
	qI = qA
	goto f3
f4:
	qL = aX - 4
	qM = aX - 8
	qN = *(*int32)(unsafe.Add(a, uint32(qM)))
	*(*int32)(unsafe.Add(a, uint32(qL))) = gt | int32(uint32(qN)>>(uint(gs)%32))
	qO = qM
	gv = qN << (uint(aW) % 32)
	gw = qL
	qP = c - 2
	goto f5
f7:
	cv = d
	cw = d
	cx = f
	q1 = c & -2
	gz = q0
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	q3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	q4 = q2 - q3
	*(*int32)(unsafe.Add(a, uint32(cv))) = q4 - gz
	gA = 4
	q5 = *(*int32)(unsafe.Add(a, uint32(cw+gA)))
	q6 = *(*int32)(unsafe.Add(a, uint32(cx+gA)))
	q7 = q5 - q6
	q8 = base.B2i32(uint32(q2) < uint32(q3)) | base.B2i32(uint32(q4) < uint32(gz))
	*(*int32)(unsafe.Add(a, uint32(cv+gA))) = q7 - q8
	q9 = base.B2i32(uint32(q5) < uint32(q6)) | base.B2i32(uint32(q7) < uint32(q8))
	gB = 8
	ra = cv + gB
	rb = cx + gB
	rc = cw + gB
	rd = q1 - 2
	if rd != 0 {
		cv = ra
		cw = rc
		cx = rb
		q1 = rd
		gz = q9
		goto gf
	}
	if c&1 == 0 {
		goto z
	}
	re = ra
	rf = rc
	rg = rb
	rh = q9
	goto f8
bx:
	cz = d
	cA = d
	cB = f
	ro = c & -2
	gC = rn
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = *(*int32)(unsafe.Add(a, uint32(cA)))
	rq = *(*int32)(unsafe.Add(a, uint32(cB)))
	rr = rp - rq
	*(*int32)(unsafe.Add(a, uint32(cz))) = rr - gC
	gD = 4
	rs = *(*int32)(unsafe.Add(a, uint32(cA+gD)))
	rt = *(*int32)(unsafe.Add(a, uint32(cB+gD)))
	ru = rs - rt
	rv = base.B2i32(uint32(rp) < uint32(rq)) | base.B2i32(uint32(rr) < uint32(gC))
	*(*int32)(unsafe.Add(a, uint32(cz+gD))) = ru - rv
	rw = base.B2i32(uint32(rs) < uint32(rt)) | base.B2i32(uint32(ru) < uint32(rv))
	gE = 8
	rx = cz + gE
	ry = cB + gE
	rz = cA + gE
	rA = ro - 2
	if rA != 0 {
		cz = rx
		cA = rz
		cB = ry
		ro = rA
		gC = rw
		goto gg
	}
	if c&1 == 0 {
		goto H
	}
	rB = rx
	rC = rz
	rD = ry
	rE = rw
	goto by
bz:
	rH = aZ - 4
	rI = aZ - 8
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = gG | int32(uint32(rJ)>>(uint(gF)%32))
	rK = rI
	gI = rJ << (uint(aY) % 32)
	gJ = rH
	rL = c - 2
	goto bA
bC:
	cF = d
	cG = d
	cH = f
	rX = c & -2
	gM = rW
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rY = *(*int32)(unsafe.Add(a, uint32(cG)))
	rZ = *(*int32)(unsafe.Add(a, uint32(cH)))
	r0 = rY - rZ
	*(*int32)(unsafe.Add(a, uint32(cF))) = r0 - gM
	gN = 4
	r1 = *(*int32)(unsafe.Add(a, uint32(cG+gN)))
	r2 = *(*int32)(unsafe.Add(a, uint32(cH+gN)))
	r3 = r1 - r2
	r4 = base.B2i32(uint32(rY) < uint32(rZ)) | base.B2i32(uint32(r0) < uint32(gM))
	*(*int32)(unsafe.Add(a, uint32(cF+gN))) = r3 - r4
	r5 = base.B2i32(uint32(r1) < uint32(r2)) | base.B2i32(uint32(r3) < uint32(r4))
	gO = 8
	r6 = cF + gO
	r7 = cH + gO
	r8 = cG + gO
	r9 = rX - 2
	if r9 != 0 {
		cF = r6
		cG = r8
		cH = r7
		rX = r9
		gM = r5
		goto gh
	}
	if c&1 == 0 {
		goto n
	}
	sa = r6
	sb = r8
	sc = r7
	sd = r5
	goto bD
bE:
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	if az == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = gP
		goto bF
	}
	se = az & 7
	if se == 0 {
		goto gi
	}
	sf = d
	sg = se
	sh = az
	si = gP
	gQ = e
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = si
	sj = 1
	sk = sh - sj
	sl = 4
	sm = gQ + sl
	gR = sf + sl
	sn = *(*int32)(unsafe.Add(a, uint32(gR)))
	so = sg - sj
	if so != 0 {
		sf = gR
		sg = so
		sh = sk
		si = sn
		gQ = sm
		goto gj
	}
	sp = gR
	sq = sk
	gS = sn
	cI = sm
gk:
	if 7 <= uint32(c-2) {
		goto gl
	}
	sD = gS
	sE = cI
gm:
	*(*int32)(unsafe.Add(a, uint32(sE))) = sD
	gU = c << 2
	if gU != 0 {
		goto gn
	}
gp:
	if c <= 99 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn16705(m, d, e, f, c, aR)
	a = m.M
	b = m.StepsLeft
	FZ = m.ExcPending
	if FZ != 0 {
		goto a
	}
	goto o
gi:
	sp = d
	sq = az
	gS = gP
	cI = e
	goto gk
gl:
	cJ = 0
	sr = sq
	ss = gS
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = cJ + cI
	*(*int32)(unsafe.Add(a, uint32(Z))) = ss
	st = 4
	aa = sp + cJ
	FS = *(*int32)(unsafe.Add(a, uint32(aa+st)))
	*(*int32)(unsafe.Add(a, uint32(Z+st))) = FS
	gT = 8
	FT = *(*int32)(unsafe.Add(a, uint32(aa+gT)))
	*(*int32)(unsafe.Add(a, uint32(Z+gT))) = FT
	su = 12
	FU = *(*int32)(unsafe.Add(a, uint32(aa+su)))
	*(*int32)(unsafe.Add(a, uint32(Z+su))) = FU
	sv = 16
	FV = *(*int32)(unsafe.Add(a, uint32(aa+sv)))
	*(*int32)(unsafe.Add(a, uint32(Z+sv))) = FV
	sw = 20
	FW = *(*int32)(unsafe.Add(a, uint32(aa+sw)))
	*(*int32)(unsafe.Add(a, uint32(Z+sw))) = FW
	sx = 24
	FX = *(*int32)(unsafe.Add(a, uint32(aa+sx)))
	*(*int32)(unsafe.Add(a, uint32(Z+sx))) = FX
	sy = 28
	FY = *(*int32)(unsafe.Add(a, uint32(aa+sy)))
	*(*int32)(unsafe.Add(a, uint32(Z+sy))) = FY
	sz = 32
	sA = cJ + sz
	sB = *(*int32)(unsafe.Add(a, uint32(aa+sz)))
	sC = sr - gT
	if sC != 0 {
		cJ = sA
		sr = sC
		ss = sB
		goto gq
	}
	sD = sB
	sE = sA + cI
	goto gm
gn:
	base.MemoryFill(m, gU+e, int32(0), gU)
	goto gp
bG:
	a0 = e
	sF = c + 1
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.StepsLeft = b - 1
	F2 = Fn16534(m, a0, f, c, F1*F0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0))) = F2
	sG = a0 + 4
	sH = 1
	sI = sF - sH
	if uint32(sH) < uint32(sI) {
		a0 = sG
		sF = sI
		goto gr
	}
	gW = sG
	goto bH
bI:
	cK = d
	cL = d
	cM = f
	sK = c & -2
	gX = sJ
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sL = *(*int32)(unsafe.Add(a, uint32(cL)))
	sM = *(*int32)(unsafe.Add(a, uint32(cM)))
	sN = sL - sM
	*(*int32)(unsafe.Add(a, uint32(cK))) = sN - gX
	gY = 4
	sO = *(*int32)(unsafe.Add(a, uint32(cL+gY)))
	sP = *(*int32)(unsafe.Add(a, uint32(cM+gY)))
	sQ = sO - sP
	sR = base.B2i32(uint32(sL) < uint32(sM)) | base.B2i32(uint32(sN) < uint32(gX))
	*(*int32)(unsafe.Add(a, uint32(cK+gY))) = sQ - sR
	sS = base.B2i32(uint32(sO) < uint32(sP)) | base.B2i32(uint32(sQ) < uint32(sR))
	gZ = 8
	sT = cK + gZ
	sU = cM + gZ
	sV = cL + gZ
	sW = sK - 2
	if sW != 0 {
		cK = sT
		cL = sV
		cM = sU
		sK = sW
		gX = sS
		goto gs
	}
	if c&1 == 0 {
		goto o
	}
	sX = sT
	sY = sV
	sZ = sU
	s0 = sS
	goto bJ
bM:
	cO = d
	cP = d
	cQ = f
	s6 = c & -2
	g0 = s5
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	s8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	s9 = s7 - s8
	*(*int32)(unsafe.Add(a, uint32(cO))) = s9 - g0
	g1 = 4
	ta = *(*int32)(unsafe.Add(a, uint32(cP+g1)))
	tb = *(*int32)(unsafe.Add(a, uint32(cQ+g1)))
	tc = ta - tb
	td = base.B2i32(uint32(s7) < uint32(s8)) | base.B2i32(uint32(s9) < uint32(g0))
	*(*int32)(unsafe.Add(a, uint32(cO+g1))) = tc - td
	te = base.B2i32(uint32(ta) < uint32(tb)) | base.B2i32(uint32(tc) < uint32(td))
	g2 = 8
	tf = cO + g2
	tg = cQ + g2
	th = cP + g2
	ti = s6 - 2
	if ti != 0 {
		cO = tf
		cP = th
		cQ = tg
		s6 = ti
		g0 = te
		goto gt
	}
	if c&1 == 0 {
		goto L
	}
	tj = tf
	tk = th
	tl = tg
	tm = te
	goto bN
dg:
	to = 1
	goto dh
di:
	tp = 17
	goto dj
dk:
	g3 = to
	goto dl
dn:
	tr = 2
	g5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g5)>>1)&127)+uint32(_consts[6]))))
	tt = (tr - g5*ts) * ts
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = (tt*g5 - tr) * tt
	tv = w
	p = w + 8
	goto dq
do:
	g7 = w - (g6+15)&-16
	m.G0 = g7
	tu = g7
	g8 = g7
	goto dp
dr:
	tw = tv - (g9+15)&-16
	m.G0 = tw
	K = tw
	goto ds
dt:
	Gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto gu
	}
	ha = e
gv:
	m.StepsLeft = b - 1
	Gl = Fn16528(m, d, ha, ha-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Gl == 0 {
		goto S
	}
	tB = 0
	if c != 1 {
		goto gw
	}
	tP = d
	tQ = d
	tR = f
	tS = tB
gx:
	Gm = *(*int32)(unsafe.Add(a, uint32(tQ)))
	Gn = *(*int32)(unsafe.Add(a, uint32(tR)))
	*(*int32)(unsafe.Add(a, uint32(tP))) = Gm - Gn - tS
gy:
	goto S
gu:
	a2 = e
	tx = c + 1
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	Gk = Fn16534(m, a2, f, c, Gj*Gi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2))) = Gk
	ty = a2 + 4
	tz = 1
	tA = tx - tz
	if uint32(tz) < uint32(tA) {
		a2 = ty
		tx = tA
		goto gz
	}
	ha = ty
	goto gv
gw:
	cS = d
	cT = d
	cU = f
	tC = c & -2
	hb = tB
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tD = *(*int32)(unsafe.Add(a, uint32(cT)))
	tE = *(*int32)(unsafe.Add(a, uint32(cU)))
	tF = tD - tE
	*(*int32)(unsafe.Add(a, uint32(cS))) = tF - hb
	hc = 4
	tG = *(*int32)(unsafe.Add(a, uint32(cT+hc)))
	tH = *(*int32)(unsafe.Add(a, uint32(cU+hc)))
	tI = tG - tH
	tJ = base.B2i32(uint32(tD) < uint32(tE)) | base.B2i32(uint32(tF) < uint32(hb))
	*(*int32)(unsafe.Add(a, uint32(cS+hc))) = tI - tJ
	tK = base.B2i32(uint32(tG) < uint32(tH)) | base.B2i32(uint32(tI) < uint32(tJ))
	hd = 8
	tL = cS + hd
	tM = cU + hd
	tN = cT + hd
	tO = tC - 2
	if tO != 0 {
		cS = tL
		cT = tN
		cU = tM
		tC = tO
		hb = tK
		goto gA
	}
	if c&1 == 0 {
		goto gy
	}
	tP = tL
	tQ = tN
	tR = tM
	tS = tK
	goto gx
du:
	tT = 0 - int32(-1)<<(uint(ar)%32)
	aB = K
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(c != 1) == 0 {
		goto gC
	}
	m.StepsLeft = b - 1
	Fn16569(m, e, aB, d, c)
	a = m.M
	b = m.StepsLeft
	Gq = m.ExcPending
	if Gq != 0 {
		goto a
	}
	L = aB + c<<2
	if base.B2i32(99 < c) == 0 {
		goto gD
	}
	m.StepsLeft = b - 1
	Fn16705(m, L, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	Gx = m.ExcPending
	if Gx != 0 {
		goto a
	}
	cY = L
A:
	uD = 1
	uE = tT - uD
	if uD < uE {
		tT = uE
		aB = cY
		goto gB
	}
	goto dv
gC:
	tU = *(*int32)(unsafe.Add(a, uint32(d)))
	he = 65535
	tV = tU & he
	tW = *(*int32)(unsafe.Add(a, uint32(aB)))
	a3 = 16
	tX = int32(uint32(tW) >> (uint(a3) % 32))
	tY = tV * tX
	tZ = int32(uint32(tU) >> (uint(a3) % 32))
	t0 = tW & he
	t1 = t0 * tV
	hf = tY + tZ*t0 + int32(uint32(t1)>>(uint(a3)%32))
	t2 = hf<<(uint(a3)%32) | t1&he
	*(*int32)(unsafe.Add(a, uint32(e))) = t2
	t3 = tZ * tX
	if uint32(hf) < uint32(tY) {
		goto gE
	}
	t4 = t3
gF:
	hg = int32(uint32(hf)>>(uint(a3)%32)) + t4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hg
	Gp = *(*int32)(unsafe.Add(a, uint32(p)))
	t5 = 0 - Gp*t2
	hh = 16
	t6 = int32(uint32(t5) >> (uint(hh) % 32))
	hi = *(*int32)(unsafe.Add(a, uint32(f)))
	t7 = int32(uint32(hi) >> (uint(hh) % 32))
	t8 = t6 * t7
	t9 = 65535
	ua = t5 & t9
	ub = ua * t7
	uc = hi & t9
	ud = ub + t6*uc + int32(uint32(uc*ua)>>(uint(hh)%32))
	if uint32(ud) < uint32(ub) {
		goto gG
	}
	ue = t8
gH:
	uf = ue + int32(uint32(ud)>>16)
	if uint32(hg) < uint32(uf) {
		goto gI
	}
	ug = 0
gJ:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = hg - uf + ug
	cY = aB + 4
	goto A
gE:
	t4 = t3 + 65536
	goto gF
gG:
	ue = t8 + 65536
	goto gH
gI:
	ug = hi
	goto gJ
gD:
	Gr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto gK
	}
	hj = e
gL:
	m.StepsLeft = b - 1
	Gu = Fn16528(m, L, hj, hj-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Gu == 0 {
		cY = L
		goto A
	}
	ul = 0
	if c != 1 {
		goto gM
	}
	uz = L
	uA = L
	uB = f
	uC = ul
gN:
	Gv = *(*int32)(unsafe.Add(a, uint32(uA)))
	Gw = *(*int32)(unsafe.Add(a, uint32(uB)))
	*(*int32)(unsafe.Add(a, uint32(uz))) = Gv - Gw - uC
gO:
	cY = L
	goto A
gK:
	a4 = e
	uh = c + 1
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Gs = *(*int32)(unsafe.Add(a, uint32(a4)))
	m.StepsLeft = b - 1
	Gt = Fn16534(m, a4, f, c, Gs*Gr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4))) = Gt
	ui = a4 + 4
	uj = 1
	uk = uh - uj
	if uint32(uj) < uint32(uk) {
		a4 = ui
		uh = uk
		goto gP
	}
	hj = ui
	goto gL
gM:
	cV = L
	cW = L
	cX = f
	um = c & -2
	hk = ul
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	un = *(*int32)(unsafe.Add(a, uint32(cW)))
	uo = *(*int32)(unsafe.Add(a, uint32(cX)))
	up = un - uo
	*(*int32)(unsafe.Add(a, uint32(cV))) = up - hk
	hl = 4
	uq = *(*int32)(unsafe.Add(a, uint32(cW+hl)))
	ur = *(*int32)(unsafe.Add(a, uint32(cX+hl)))
	us = uq - ur
	ut = base.B2i32(uint32(un) < uint32(uo)) | base.B2i32(uint32(up) < uint32(hk))
	*(*int32)(unsafe.Add(a, uint32(cV+hl))) = us - ut
	uu = base.B2i32(uint32(uq) < uint32(ur)) | base.B2i32(uint32(us) < uint32(ut))
	hm = 8
	uv = cV + hm
	uw = cX + hm
	ux = cW + hm
	uy = um - 2
	if uy != 0 {
		cV = uv
		cW = ux
		cX = uw
		um = uy
		hk = uu
		goto gQ
	}
	if c&1 == 0 {
		goto gO
	}
	uz = uv
	uA = ux
	uB = uw
	uC = uu
	goto gN
dw:
	Gy = *(*int32)(unsafe.Add(a, uint32(k)))
	uJ = a1 - j
	uK = a1
	uL = Gy
	goto dz
dx:
	GA = *(*int32)(unsafe.Add(a, uint32(uF)+4))
	uI = int32(int64(GA<<(uint(uH)%32)) | int64(uG))
	goto dy
i:
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(a5&(0-a5))+uint32(_consts[5]))))
	hn = c0 + GC
	goto dB
gR:
	if A&16711680 != 0 {
		goto gS
	}
	if A != 0 {
		goto gT
	}
	a5 = 0
	c0 = 30
	goto i
dA:
	if A&65280 == 0 {
		goto gR
	}
	a5 = int32(uint32(A) >> 8)
	c0 = 6
	goto i
gS:
	a5 = int32(uint32(A) >> 16)
	c0 = 14
	goto i
gT:
	a5 = int32(uint32(A) >> 24)
	c0 = 22
	goto i
h:
	Ip = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto gU
	}
	iN = e
gV:
	m.StepsLeft = b - 1
	Is = Fn16528(m, d, iN, iN-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Is == 0 {
		goto V
	}
	Aq = 0
	if c != 1 {
		goto gW
	}
	AE = d
	AF = d
	AG = f
	AH = Aq
gX:
	It = *(*int32)(unsafe.Add(a, uint32(AF)))
	Iu = *(*int32)(unsafe.Add(a, uint32(AG)))
	*(*int32)(unsafe.Add(a, uint32(AE))) = It - Iu - AH
gY:
	goto V
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = Al
	iM = c << 2
	if iM == 0 {
		goto h
	}
	base.MemoryFill(m, iM+e, int32(0), iM)
	goto h
gZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	if ab == 0 {
		goto g0
	}
	S = ab
	bf = c1
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yL = 1
	dD = S - yL
	H8 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(dD)>>3)&536870908)))
	if int32(uint32(H8)>>(uint(dD)%32))&yL == 0 {
		goto g1
	}
	if uint32(S) < uint32(j) {
		goto g2
	}
	is = j
g3:
	if uint32(S) <= uint32(j) {
		goto g4
	}
	it = S + (0 - j)
	y4 = k + int32(uint32(it)>>3)&536870908
	Ib = *(*int32)(unsafe.Add(a, uint32(y4)))
	y5 = int32(uint32(Ib) >> (uint(it) % 32))
	y6 = 32 - it&31
	if uint32(y6) <= uint32(ar) {
		goto g5
	}
	y7 = y5
g6:
	y8 = y7
	y9 = j
g7:
	E = int32(int64(int32(-1)<<(uint(y9)%32))^int64(int32(-1))) & y8
	if E&255 == 0 {
		goto g8
	}
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(E&(0-E))+uint32(_consts[5]))))
	dG = Id - 2
g9:
	za = is
	iu = bf
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = iu & 65535
	zb = iv * iv
	dH = 16
	iw = int32(uint32(iu) >> (uint(dH) % 32))
	zc = iv * iw
	ix = int32(uint32(zb)>>(uint(dH)%32)) + zc<<1
	zd = ix<<(uint(dH)%32) | zb&65533
	*(*int32)(unsafe.Add(a, uint32(e))) = zd
	ze = iw * iw
	if uint32(ix) < uint32(zc) {
		goto hb
	}
	zf = ze
hc:
	iy = int32(uint32(ix)>>(uint(dH)%32)) + zf
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(f)))
	zg = 0
	If = *(*int32)(unsafe.Add(a, uint32(p)))
	zh = zg - If*zd
	iA = 16
	zi = int32(uint32(zh) >> (uint(iA) % 32))
	zj = int32(uint32(iz) >> (uint(iA) % 32))
	zk = zi * zj
	zl = 65535
	zm = zh & zl
	zn = zm * zj
	zo = iz & zl
	zp = zn + zi*zo + int32(uint32(zo*zm)>>(uint(iA)%32))
	if uint32(zp) < uint32(zn) {
		goto hd
	}
	zq = zk
he:
	zr = zq + int32(uint32(zp)>>16)
	if uint32(iy) < uint32(zr) {
		goto hf
	}
	zs = zg
hg:
	dI = zs + (iy - zr)
	*(*int32)(unsafe.Add(a, uint32(d))) = dI
	zt = za - 1
	if dG != zt {
		za = zt
		iu = dI
		goto ha
	}
	zu = *(*int32)(unsafe.Add(a, uint32(K+int32(uint32(int32(uint32(E)>>(uint(dG)%32)))>>1)*c<<2)))
	iB = 65535
	zv = zu & iB
	bh = 16
	zw = int32(uint32(dI) >> (uint(bh) % 32))
	zx = zv * zw
	zy = int32(uint32(zu) >> (uint(bh) % 32))
	zz = dI & iB
	zA = zz * zv
	iC = zx + zy*zz + int32(uint32(zA)>>(uint(bh)%32))
	zB = iC<<(uint(bh)%32) | zA&iB
	*(*int32)(unsafe.Add(a, uint32(e))) = zB
	zC = zw * zy
	if uint32(iC) < uint32(zx) {
		goto hh
	}
	zD = zC
hi:
	iD = int32(uint32(iC)>>(uint(bh)%32)) + zD
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = iD
	Ig = *(*int32)(unsafe.Add(a, uint32(p)))
	zE = 0 - Ig*zB
	iE = 16
	zF = int32(uint32(zE) >> (uint(iE) % 32))
	iF = *(*int32)(unsafe.Add(a, uint32(f)))
	zG = int32(uint32(iF) >> (uint(iE) % 32))
	zH = zF * zG
	zI = 65535
	zJ = zE & zI
	zK = zJ * zG
	zL = iF & zI
	zM = zK + zF*zL + int32(uint32(zL*zJ)>>(uint(iE)%32))
	if uint32(zM) < uint32(zK) {
		goto hj
	}
	zN = zH
hk:
	zO = zN + int32(uint32(zM)>>16)
	if uint32(iD) < uint32(zO) {
		goto hl
	}
	zP = 0
hm:
	zQ = iD - zO + zP
	*(*int32)(unsafe.Add(a, uint32(d))) = zQ
	zR = S - (is - dG)
	if zR != 0 {
		S = zR
		bf = zQ
		goto ab
	}
	goto c
hn:
	if c <= 99 {
		goto ho
	}
	if ab == 0 {
		goto ac
	}
	R = ab
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yB = 1
	dA = R - yB
	HU = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(dA)>>3)&536870908)))
	if int32(uint32(HU)>>(uint(dA)%32))&yB == 0 {
		goto hp
	}
	if uint32(R) < uint32(j) {
		goto hq
	}
	ik = j
hr:
	if uint32(R) <= uint32(j) {
		goto hs
	}
	il = R + (0 - j)
	yC = k + int32(uint32(il)>>3)&536870908
	HY = *(*int32)(unsafe.Add(a, uint32(yC)))
	yD = int32(uint32(HY) >> (uint(il) % 32))
	yE = 32 - il&31
	if uint32(yE) <= uint32(ar) {
		goto ht
	}
	yF = yD
hu:
	yG = yF
	yH = j
hv:
	D = int32(int64(int32(-1)<<(uint(yH)%32))^int64(int32(-1))) & yG
	if D&255 == 0 {
		goto hw
	}
	H0 = int32(*(*uint8)(unsafe.Add(a, uint32(D&(0-D))+uint32(_consts[5]))))
	dC = H0 - 2
hx:
	yI = ik
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16593(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	H2 = m.ExcPending
	if H2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16705(m, d, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	H3 = m.ExcPending
	if H3 != 0 {
		goto a
	}
	yJ = yI - 1
	if dC != yJ {
		yI = yJ
		goto hy
	}
	m.StepsLeft = b - 1
	Fn16569(m, e, d, K+int32(uint32(int32(uint32(D)>>(uint(dC)%32)))>>1)*c<<2, c)
	a = m.M
	b = m.StepsLeft
	H4 = m.ExcPending
	if H4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16705(m, d, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	H5 = m.ExcPending
	if H5 != 0 {
		goto a
	}
	yK = R - (ik - dC)
	if yK != 0 {
		R = yK
		goto ad
	}
	goto c
dC:
	uN = 1
	ho = K + int32(uint32(int32(uint32(A)>>(uint(hn)%32)))>>(uint(uN)%32))*c<<2
	c1 = *(*int32)(unsafe.Add(a, uint32(ho)))
	c2 = c - uN
	if c2 == 0 {
		goto gZ
	}
	uO = c2 & 7
	if uO == 0 {
		goto hz
	}
	hp = d
	uP = uO
	uQ = c2
	uR = c1
	uS = ho
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(hp))) = uR
	uT = 1
	uU = uQ - uT
	uV = 4
	uW = hp + uV
	hq = uS + uV
	uX = *(*int32)(unsafe.Add(a, uint32(hq)))
	uY = uP - uT
	if uY != 0 {
		hp = uW
		uP = uY
		uQ = uU
		uR = uX
		uS = hq
		goto hA
	}
	c3 = uW
	uZ = uU
	hr = uX
	u0 = hq
hB:
	if 7 <= uint32(c-2) {
		goto hC
	}
	vd = hr
	ve = c3
hD:
	*(*int32)(unsafe.Add(a, uint32(ve))) = vd
	if 29 < c {
		goto hn
	}
	goto dD
hz:
	c3 = d
	uZ = c2
	hr = c1
	u0 = ho
	goto hB
hC:
	c4 = 0
	u1 = uZ
	u2 = hr
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = c3 + c4
	*(*int32)(unsafe.Add(a, uint32(ac))) = u2
	u3 = 4
	ad = c4 + u0
	GD = *(*int32)(unsafe.Add(a, uint32(ad+u3)))
	*(*int32)(unsafe.Add(a, uint32(ac+u3))) = GD
	hs = 8
	GE = *(*int32)(unsafe.Add(a, uint32(ad+hs)))
	*(*int32)(unsafe.Add(a, uint32(ac+hs))) = GE
	u4 = 12
	GF = *(*int32)(unsafe.Add(a, uint32(ad+u4)))
	*(*int32)(unsafe.Add(a, uint32(ac+u4))) = GF
	u5 = 16
	GG = *(*int32)(unsafe.Add(a, uint32(ad+u5)))
	*(*int32)(unsafe.Add(a, uint32(ac+u5))) = GG
	u6 = 20
	GH = *(*int32)(unsafe.Add(a, uint32(ad+u6)))
	*(*int32)(unsafe.Add(a, uint32(ac+u6))) = GH
	u7 = 24
	GI = *(*int32)(unsafe.Add(a, uint32(ad+u7)))
	*(*int32)(unsafe.Add(a, uint32(ac+u7))) = GI
	u8 = 28
	GJ = *(*int32)(unsafe.Add(a, uint32(ad+u8)))
	*(*int32)(unsafe.Add(a, uint32(ac+u8))) = GJ
	u9 = 32
	va = c4 + u9
	vb = *(*int32)(unsafe.Add(a, uint32(ad+u9)))
	vc = u1 - hs
	if vc != 0 {
		c4 = va
		u1 = vc
		u2 = vb
		goto hE
	}
	vd = vb
	ve = c3 + va
	goto hD
dE:
	GL = m.G0
	O = GL - 400
	m.G0 = O
	if c == 1 {
		goto hF
	}
	vm = c - 1
	vn = d + 4
	GM = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	GN = Fn16531(m, O, vn, vm, GM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O+vm<<2))) = GN
	if 3 <= c {
		goto hG
	}
	if c <= 0 {
		goto hH
	}
hI:
	hA = d
	c7 = e
	vs = c
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vt = *(*int32)(unsafe.Add(a, uint32(hA)))
	vu = 65535
	hB = vt & vu
	vv = hB * hB
	c8 = 16
	hC = int32(uint32(vt) >> (uint(c8) % 32))
	vw = hB * hC
	hD = int32(uint32(vv)>>(uint(c8)%32)) + vw<<1
	*(*int32)(unsafe.Add(a, uint32(c7))) = hD<<(uint(c8)%32) | vv&vu
	vx = hC * hC
	if uint32(hD) < uint32(vw) {
		goto hK
	}
	vy = vx
hL:
	*(*int32)(unsafe.Add(a, uint32(c7+4))) = int32(uint32(hD)>>(uint(c8)%32)) + vy
	vz = vs - 1
	if vz != 0 {
		hA = hA + 4
		c7 = c7 + 8
		vs = vz
		goto hJ
	}
hH:
	vA = 4
	vB = e + c<<3 - vA
	vC = 1
	vD = c<<(uint(vC)%32) - 2
	m.StepsLeft = b - 1
	GQ = Fn16535(m, O, O, vD, vC)
	a = m.M
	b = m.StepsLeft
	vE = e + vA
	m.StepsLeft = b - 1
	GR = Fn16528(m, vE, vE, O, vD)
	a = m.M
	b = m.StepsLeft
	GS = *(*int32)(unsafe.Add(a, uint32(vB)))
	*(*int32)(unsafe.Add(a, uint32(vB))) = GQ + GR + GS
hM:
	m.G0 = O + 400
	GT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto hN
	}
	hE = e
hO:
	m.StepsLeft = b - 1
	GW = Fn16528(m, d, hE, hE-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if GW != 0 {
		goto hP
	}
hQ:
	if c5 != 0 {
		N = c5
		goto T
	}
	goto c
hF:
	vg = *(*int32)(unsafe.Add(a, uint32(d)))
	vh = 65535
	ht = vg & vh
	vi = ht * ht
	c6 = 16
	hu = int32(uint32(vg) >> (uint(c6) % 32))
	vj = ht * hu
	hv = int32(uint32(vi)>>(uint(c6)%32)) + vj<<1
	*(*int32)(unsafe.Add(a, uint32(e))) = hv<<(uint(c6)%32) | vi&vh
	vk = hu * hu
	if uint32(hv) < uint32(vj) {
		goto hR
	}
	vl = vk
hS:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(hv)>>(uint(c6)%32)) + vl
	goto hM
hR:
	vl = vk + 65536
	goto hS
hG:
	vo = 2
	hw = vn
	hx = c - vo
	hy = O + c<<(uint(vo)%32)
	hz = O | 8
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vp = 4
	vq = hw + vp
	GO = *(*int32)(unsafe.Add(a, uint32(hw)))
	m.StepsLeft = b - 1
	GP = Fn16534(m, hz, vq, hx, GO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hy))) = GP
	vr = hx - 1
	if vr != 0 {
		hw = vq
		hx = vr
		hy = hy + vp
		hz = hz + 8
		goto hT
	}
	goto hI
hK:
	vy = vx + 65536
	goto hL
hN:
	a6 = e
	vF = c + 1
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	GU = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.StepsLeft = b - 1
	GV = Fn16534(m, a6, f, c, GU*GT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6))) = GV
	vG = a6 + 4
	vH = 1
	vI = vF - vH
	if uint32(vH) < uint32(vI) {
		a6 = vG
		vF = vI
		goto hU
	}
	hE = vG
	goto hO
hP:
	vJ = 0
	if c != 1 {
		goto hV
	}
	vX = d
	vY = d
	vZ = f
	v0 = vJ
hW:
	GX = *(*int32)(unsafe.Add(a, uint32(vY)))
	GY = *(*int32)(unsafe.Add(a, uint32(vZ)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = GX - GY - v0
hX:
	goto hQ
hV:
	c9 = d
	da = d
	db = f
	vK = c & -2
	hF = vJ
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vL = *(*int32)(unsafe.Add(a, uint32(da)))
	vM = *(*int32)(unsafe.Add(a, uint32(db)))
	vN = vL - vM
	*(*int32)(unsafe.Add(a, uint32(c9))) = vN - hF
	hG = 4
	vO = *(*int32)(unsafe.Add(a, uint32(da+hG)))
	vP = *(*int32)(unsafe.Add(a, uint32(db+hG)))
	vQ = vO - vP
	vR = base.B2i32(uint32(vL) < uint32(vM)) | base.B2i32(uint32(vN) < uint32(hF))
	*(*int32)(unsafe.Add(a, uint32(c9+hG))) = vQ - vR
	vS = base.B2i32(uint32(vO) < uint32(vP)) | base.B2i32(uint32(vQ) < uint32(vR))
	hH = 8
	vT = c9 + hH
	vU = db + hH
	vV = da + hH
	vW = vK - 2
	if vW != 0 {
		c9 = vT
		da = vV
		db = vU
		vK = vW
		hF = vS
		goto hY
	}
	if c&1 == 0 {
		goto hX
	}
	vX = vT
	vY = vV
	vZ = vU
	v0 = vS
	goto hW
dF:
	hI = N
	goto dG
j:
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(a7&(0-a7))+uint32(_consts[5]))))
	dd = dc + G4
	goto dM
hZ:
	if B&16711680 != 0 {
		goto h0
	}
	if B != 0 {
		goto h1
	}
	a7 = 0
	dc = 30
	goto j
dH:
	GZ = *(*int32)(unsafe.Add(a, uint32(k)))
	v5 = GZ
	v6 = N
	goto dK
dI:
	G2 = *(*int32)(unsafe.Add(a, uint32(v1)+4))
	v4 = int32(int64(G2<<(uint(v3)%32)) | int64(v2))
	goto dJ
dL:
	if B&65280 == 0 {
		goto hZ
	}
	a7 = int32(uint32(B) >> 8)
	dc = 6
	goto j
h0:
	a7 = int32(uint32(B) >> 16)
	dc = 14
	goto j
h1:
	a7 = int32(uint32(B) >> 24)
	dc = 22
	goto j
dO:
	v8 = *(*int32)(unsafe.Add(a, uint32(d)))
	v9 = 65535
	hK = v8 & v9
	wa = hK * hK
	de = 16
	hL = int32(uint32(v8) >> (uint(de) % 32))
	wb = hK * hL
	hM = int32(uint32(wa)>>(uint(de)%32)) + wb<<1
	*(*int32)(unsafe.Add(a, uint32(e))) = hM<<(uint(de)%32) | wa&v9
	wc = hL * hL
	if uint32(hM) < uint32(wb) {
		goto h2
	}
	wd = wc
h3:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(hM)>>(uint(de)%32)) + wd
	goto dV
h2:
	wd = wc + 65536
	goto h3
dP:
	wg = 2
	hN = wf
	hO = c - wg
	hP = P + c<<(uint(wg)%32)
	hQ = P | 8
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wh = 4
	wi = hN + wh
	G8 = *(*int32)(unsafe.Add(a, uint32(hN)))
	m.StepsLeft = b - 1
	G9 = Fn16534(m, hQ, wi, hO, G8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(hP))) = G9
	wj = hO - 1
	if wj != 0 {
		hN = wi
		hO = wj
		hP = hP + wh
		hQ = hQ + 8
		goto h4
	}
	goto dR
dT:
	wq = wp + 65536
	goto dU
dW:
	a8 = e
	wx = c + 1
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	He = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.StepsLeft = b - 1
	Hf = Fn16534(m, a8, f, c, He*Hd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8))) = Hf
	wy = a8 + 4
	wz = 1
	wA = wx - wz
	if uint32(wz) < uint32(wA) {
		a8 = wy
		wx = wA
		goto h5
	}
	hV = wy
	goto dX
dY:
	wB = 0
	if c != 1 {
		goto h6
	}
	wP = d
	wQ = d
	wR = f
	wS = wB
h7:
	Hh = *(*int32)(unsafe.Add(a, uint32(wQ)))
	Hi = *(*int32)(unsafe.Add(a, uint32(wR)))
	*(*int32)(unsafe.Add(a, uint32(wP))) = Hh - Hi - wS
h8:
	goto dZ
h6:
	dh = d
	di = d
	dj = f
	wC = c & -2
	hW = wB
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wD = *(*int32)(unsafe.Add(a, uint32(di)))
	wE = *(*int32)(unsafe.Add(a, uint32(dj)))
	wF = wD - wE
	*(*int32)(unsafe.Add(a, uint32(dh))) = wF - hW
	hX = 4
	wG = *(*int32)(unsafe.Add(a, uint32(di+hX)))
	wH = *(*int32)(unsafe.Add(a, uint32(dj+hX)))
	wI = wG - wH
	wJ = base.B2i32(uint32(wD) < uint32(wE)) | base.B2i32(uint32(wF) < uint32(hW))
	*(*int32)(unsafe.Add(a, uint32(dh+hX))) = wI - wJ
	wK = base.B2i32(uint32(wG) < uint32(wH)) | base.B2i32(uint32(wI) < uint32(wJ))
	hY = 8
	wL = dh + hY
	wM = dj + hY
	wN = di + hY
	wO = wC - 2
	if wO != 0 {
		dh = wL
		di = wN
		dj = wM
		wC = wO
		hW = wK
		goto h9
	}
	if c&1 == 0 {
		goto h8
	}
	wP = wL
	wQ = wN
	wR = wM
	wS = wK
	goto h7
d0:
	wW = 4
	dk = e + wW
	h0 = wU + wW
	wX = c + 1
ia:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(h0)))
	m.StepsLeft = b - 1
	Hm = Fn16534(m, dk, d, c, Hl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dk+wV))) = Hm
	wY = 4
	wZ = wX - 1
	if 2 < uint32(wZ) {
		dk = dk + wY
		h0 = h0 + wY
		wX = wZ
		goto ia
	}
	goto d1
d2:
	a9 = e
	w1 = c + 1
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ho = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.StepsLeft = b - 1
	Hp = Fn16534(m, a9, f, c, Ho*Hn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9))) = Hp
	w2 = a9 + 4
	w3 = 1
	w4 = w1 - w3
	if uint32(w3) < uint32(w4) {
		a9 = w2
		w1 = w4
		goto ib
	}
	h1 = w2
	goto d3
d4:
	w5 = 0
	if c != 1 {
		goto ic
	}
	xj = d
	xk = d
	xl = f
	xm = w5
id:
	Hr = *(*int32)(unsafe.Add(a, uint32(xk)))
	Hs = *(*int32)(unsafe.Add(a, uint32(xl)))
	*(*int32)(unsafe.Add(a, uint32(xj))) = Hr - Hs - xm
ie:
	goto d5
ic:
	dl = d
	dm = d
	dn = f
	w6 = c & -2
	h2 = w5
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	w8 = *(*int32)(unsafe.Add(a, uint32(dn)))
	w9 = w7 - w8
	*(*int32)(unsafe.Add(a, uint32(dl))) = w9 - h2
	h3 = 4
	xa = *(*int32)(unsafe.Add(a, uint32(dm+h3)))
	xb = *(*int32)(unsafe.Add(a, uint32(dn+h3)))
	xc = xa - xb
	xd = base.B2i32(uint32(w7) < uint32(w8)) | base.B2i32(uint32(w9) < uint32(h2))
	*(*int32)(unsafe.Add(a, uint32(dl+h3))) = xc - xd
	xe = base.B2i32(uint32(xa) < uint32(xb)) | base.B2i32(uint32(xc) < uint32(xd))
	h4 = 8
	xf = dl + h4
	xg = dn + h4
	xh = dm + h4
	xi = w6 - 2
	if xi != 0 {
		dl = xf
		dm = xh
		dn = xg
		w6 = xi
		h2 = xe
		goto ig
	}
	if c&1 == 0 {
		goto ie
	}
	xj = xf
	xk = xh
	xl = xg
	xm = xe
	goto id
ac:
	H6 = *(*int32)(unsafe.Add(a, uint32(d)))
	iG = H6
	dJ = c - 1
	goto d6
ho:
	if ab == 0 {
		goto ac
	}
	Q = ab
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xn = 1
	do = Q - xn
	Ht = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(do)>>3)&536870908)))
	if int32(uint32(Ht)>>(uint(do)%32))&xn == 0 {
		goto ih
	}
	if uint32(Q) < uint32(j) {
		goto ii
	}
	h9 = j
ij:
	if uint32(Q) <= uint32(j) {
		goto ik
	}
	ia = Q + (0 - j)
	xK = k + int32(uint32(ia)>>3)&536870908
	HC = *(*int32)(unsafe.Add(a, uint32(xK)))
	xL = int32(uint32(HC) >> (uint(ia) % 32))
	xM = 32 - ia&31
	if uint32(xM) <= uint32(ar) {
		goto il
	}
	xN = xL
im:
	xO = xN
	xP = j
in:
	C = int32(int64(int32(-1)<<(uint(xP)%32))^int64(int32(-1))) & xO
	if C&255 == 0 {
		goto io
	}
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(C&(0-C))+uint32(_consts[5]))))
	dt = HE - 2
ip:
	xQ = h9
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn16593(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	HG = m.ExcPending
	if HG != 0 {
		goto a
	}
	HH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto ir
	}
	ib = e
is:
	m.StepsLeft = b - 1
	HK = Fn16528(m, d, ib, ib-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if HK != 0 {
		goto it
	}
iu:
	yd = xQ - 1
	if dt != yd {
		xQ = yd
		goto iq
	}
	m.StepsLeft = b - 1
	Fn16569(m, e, d, K+int32(uint32(int32(uint32(C)>>(uint(dt)%32)))>>1)*c<<2, c)
	a = m.M
	b = m.StepsLeft
	HN = m.ExcPending
	if HN != 0 {
		goto a
	}
	ye = Q - (h9 - dt)
	HO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto iv
	}
	ig = e
iw:
	m.StepsLeft = b - 1
	HR = Fn16528(m, d, ig, ig-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if HR != 0 {
		goto ix
	}
iy:
	if ye != 0 {
		Q = ye
		goto ae
	}
	goto c
ih:
	m.StepsLeft = b - 1
	Fn16593(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	Hu = m.ExcPending
	if Hu != 0 {
		goto a
	}
	Hv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < c {
		goto iz
	}
	h5 = e
iA:
	m.StepsLeft = b - 1
	Hy = Fn16528(m, d, h5, h5-c<<2, c)
	a = m.M
	b = m.StepsLeft
	if Hy != 0 {
		goto iB
	}
iC:
	if do != 0 {
		Q = do
		goto ae
	}
	goto c
iz:
	ba = e
	xo = c + 1
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	Hx = Fn16534(m, ba, f, c, Hw*Hv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba))) = Hx
	xp = ba + 4
	xq = 1
	xr = xo - xq
	if uint32(xq) < uint32(xr) {
		ba = xp
		xo = xr
		goto iD
	}
	h5 = xp
	goto iA
iB:
	xs = 0
	if c != 1 {
		goto iE
	}
	xG = d
	xH = d
	xI = f
	xJ = xs
iF:
	Hz = *(*int32)(unsafe.Add(a, uint32(xH)))
	HA = *(*int32)(unsafe.Add(a, uint32(xI)))
	*(*int32)(unsafe.Add(a, uint32(xG))) = Hz - HA - xJ
iG:
	goto iC
iE:
	dp = d
	dq = d
	dr = f
	xt = c & -2
	h6 = xs
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xu = *(*int32)(unsafe.Add(a, uint32(dq)))
	xv = *(*int32)(unsafe.Add(a, uint32(dr)))
	xw = xu - xv
	*(*int32)(unsafe.Add(a, uint32(dp))) = xw - h6
	h7 = 4
	xx = *(*int32)(unsafe.Add(a, uint32(dq+h7)))
	xy = *(*int32)(unsafe.Add(a, uint32(dr+h7)))
	xz = xx - xy
	xA = base.B2i32(uint32(xu) < uint32(xv)) | base.B2i32(uint32(xw) < uint32(h6))
	*(*int32)(unsafe.Add(a, uint32(dp+h7))) = xz - xA
	xB = base.B2i32(uint32(xx) < uint32(xy)) | base.B2i32(uint32(xz) < uint32(xA))
	h8 = 8
	xC = dp + h8
	xD = dr + h8
	xE = dq + h8
	xF = xt - 2
	if xF != 0 {
		dp = xC
		dq = xE
		dr = xD
		xt = xF
		h6 = xB
		goto iH
	}
	if c&1 == 0 {
		goto iG
	}
	xG = xC
	xH = xE
	xI = xD
	xJ = xB
	goto iF
ii:
	h9 = Q
	goto ij
k:
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(bb&(0-bb))+uint32(_consts[5]))))
	dt = ds + HF
	goto ip
iI:
	if C&16711680 != 0 {
		goto iJ
	}
	if C != 0 {
		goto iK
	}
	bb = 0
	ds = 30
	goto k
ik:
	HB = *(*int32)(unsafe.Add(a, uint32(k)))
	xO = HB
	xP = Q
	goto in
il:
	HD = *(*int32)(unsafe.Add(a, uint32(xK)+4))
	xN = int32(int64(HD<<(uint(xM)%32)) | int64(xL))
	goto im
io:
	if C&65280 == 0 {
		goto iI
	}
	bb = int32(uint32(C) >> 8)
	ds = 6
	goto k
iJ:
	bb = int32(uint32(C) >> 16)
	ds = 14
	goto k
iK:
	bb = int32(uint32(C) >> 24)
	ds = 22
	goto k
ir:
	bc = e
	xR = c + 1
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HI = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	HJ = Fn16534(m, bc, f, c, HI*HH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc))) = HJ
	xS = bc + 4
	xT = 1
	xU = xR - xT
	if uint32(xT) < uint32(xU) {
		bc = xS
		xR = xU
		goto iL
	}
	ib = xS
	goto is
it:
	xV = 0
	if c != 1 {
		goto iM
	}
	x9 = d
	ya = d
	yb = f
	yc = xV
iN:
	HL = *(*int32)(unsafe.Add(a, uint32(ya)))
	HM = *(*int32)(unsafe.Add(a, uint32(yb)))
	*(*int32)(unsafe.Add(a, uint32(x9))) = HL - HM - yc
iO:
	goto iu
iM:
	du = d
	dv = d
	dw = f
	xW = c & -2
	ic = xV
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xX = *(*int32)(unsafe.Add(a, uint32(dv)))
	xY = *(*int32)(unsafe.Add(a, uint32(dw)))
	xZ = xX - xY
	*(*int32)(unsafe.Add(a, uint32(du))) = xZ - ic
	id = 4
	x0 = *(*int32)(unsafe.Add(a, uint32(dv+id)))
	x1 = *(*int32)(unsafe.Add(a, uint32(dw+id)))
	x2 = x0 - x1
	x3 = base.B2i32(uint32(xX) < uint32(xY)) | base.B2i32(uint32(xZ) < uint32(ic))
	*(*int32)(unsafe.Add(a, uint32(du+id))) = x2 - x3
	x4 = base.B2i32(uint32(x0) < uint32(x1)) | base.B2i32(uint32(x2) < uint32(x3))
	ie = 8
	x5 = du + ie
	x6 = dw + ie
	x7 = dv + ie
	x8 = xW - 2
	if x8 != 0 {
		du = x5
		dv = x7
		dw = x6
		xW = x8
		ic = x4
		goto iP
	}
	if c&1 == 0 {
		goto iO
	}
	x9 = x5
	ya = x7
	yb = x6
	yc = x4
	goto iN
iv:
	bd = e
	yf = c + 1
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HP = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.StepsLeft = b - 1
	HQ = Fn16534(m, bd, f, c, HP*HO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd))) = HQ
	yg = bd + 4
	yh = 1
	yi = yf - yh
	if uint32(yh) < uint32(yi) {
		bd = yg
		yf = yi
		goto iQ
	}
	ig = yg
	goto iw
ix:
	yj = 0
	if c != 1 {
		goto iR
	}
	yx = d
	yy = d
	yz = f
	yA = yj
iS:
	HS = *(*int32)(unsafe.Add(a, uint32(yy)))
	HT = *(*int32)(unsafe.Add(a, uint32(yz)))
	*(*int32)(unsafe.Add(a, uint32(yx))) = HS - HT - yA
iT:
	goto iy
iR:
	dx = d
	dy = d
	dz = f
	yk = c & -2
	ih = yj
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yl = *(*int32)(unsafe.Add(a, uint32(dy)))
	ym = *(*int32)(unsafe.Add(a, uint32(dz)))
	yn = yl - ym
	*(*int32)(unsafe.Add(a, uint32(dx))) = yn - ih
	ii = 4
	yo = *(*int32)(unsafe.Add(a, uint32(dy+ii)))
	yp = *(*int32)(unsafe.Add(a, uint32(dz+ii)))
	yq = yo - yp
	yr = base.B2i32(uint32(yl) < uint32(ym)) | base.B2i32(uint32(yn) < uint32(ih))
	*(*int32)(unsafe.Add(a, uint32(dx+ii))) = yq - yr
	ys = base.B2i32(uint32(yo) < uint32(yp)) | base.B2i32(uint32(yq) < uint32(yr))
	ij = 8
	yt = dx + ij
	yu = dz + ij
	yv = dy + ij
	yw = yk - 2
	if yw != 0 {
		dx = yt
		dy = yv
		dz = yu
		yk = yw
		ih = ys
		goto iU
	}
	if c&1 == 0 {
		goto iT
	}
	yx = yt
	yy = yv
	yz = yu
	yA = ys
	goto iS
hp:
	m.StepsLeft = b - 1
	Fn16593(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	HV = m.ExcPending
	if HV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16705(m, d, e, f, c, p)
	a = m.M
	b = m.StepsLeft
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	if dA != 0 {
		R = dA
		goto ad
	}
	goto c
hq:
	ik = R
	goto hr
l:
	H1 = int32(*(*uint8)(unsafe.Add(a, uint32(be&(0-be))+uint32(_consts[5]))))
	dC = dB + H1
	goto hx
iV:
	if D&16711680 != 0 {
		goto iW
	}
	if D != 0 {
		goto iX
	}
	be = 0
	dB = 30
	goto l
hs:
	HX = *(*int32)(unsafe.Add(a, uint32(k)))
	yG = HX
	yH = R
	goto hv
ht:
	HZ = *(*int32)(unsafe.Add(a, uint32(yC)+4))
	yF = int32(int64(HZ<<(uint(yE)%32)) | int64(yD))
	goto hu
hw:
	if D&65280 == 0 {
		goto iV
	}
	be = int32(uint32(D) >> 8)
	dB = 6
	goto l
iW:
	be = int32(uint32(D) >> 16)
	dB = 14
	goto l
iX:
	be = int32(uint32(D) >> 24)
	dB = 22
	goto l
g0:
	H7 = *(*int32)(unsafe.Add(a, uint32(d)))
	Al = H7
	goto U
g1:
	im = bf & 65535
	yM = im * im
	dE = 16
	in = int32(uint32(bf) >> (uint(dE) % 32))
	yN = im * in
	io = int32(uint32(yM)>>(uint(dE)%32)) + yN<<1
	yO = io<<(uint(dE)%32) | yM&65533
	*(*int32)(unsafe.Add(a, uint32(e))) = yO
	yP = in * in
	if uint32(io) < uint32(yN) {
		goto iY
	}
	yQ = yP
iZ:
	ip = int32(uint32(io)>>(uint(dE)%32)) + yQ
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ip
	H9 = *(*int32)(unsafe.Add(a, uint32(p)))
	yR = 0 - H9*yO
	iq = 16
	yS = int32(uint32(yR) >> (uint(iq) % 32))
	ir = *(*int32)(unsafe.Add(a, uint32(f)))
	yT = int32(uint32(ir) >> (uint(iq) % 32))
	yU = yS * yT
	yV = 65535
	yW = yR & yV
	yX = yW * yT
	yY = ir & yV
	yZ = yX + yS*yY + int32(uint32(yY*yW)>>(uint(iq)%32))
	if uint32(yZ) < uint32(yX) {
		goto i0
	}
	y0 = yU
i1:
	y1 = y0 + int32(uint32(yZ)>>16)
	if uint32(ip) < uint32(y1) {
		goto i2
	}
	y2 = 0
i3:
	y3 = ip - y1 + y2
	*(*int32)(unsafe.Add(a, uint32(d))) = y3
	if dD != 0 {
		S = dD
		bf = y3
		goto ab
	}
	goto c
iY:
	yQ = yP + 65536
	goto iZ
i0:
	y0 = yU + 65536
	goto i1
i2:
	y2 = ir
	goto i3
g2:
	is = S
	goto g3
m:
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(bg&(0-bg))+uint32(_consts[5]))))
	dG = dF + Ie
	goto g9
i4:
	if E&16711680 != 0 {
		goto i5
	}
	if E != 0 {
		goto i6
	}
	bg = 0
	dF = 30
	goto m
g4:
	Ia = *(*int32)(unsafe.Add(a, uint32(k)))
	y8 = Ia
	y9 = S
	goto g7
g5:
	Ic = *(*int32)(unsafe.Add(a, uint32(y4)+4))
	y7 = int32(int64(Ic<<(uint(y6)%32)) | int64(y5))
	goto g6
g8:
	if E&65280 == 0 {
		goto i4
	}
	bg = int32(uint32(E) >> 8)
	dF = 6
	goto m
i5:
	bg = int32(uint32(E) >> 16)
	dF = 14
	goto m
i6:
	bg = int32(uint32(E) >> 24)
	dF = 22
	goto m
hb:
	zf = ze + 65536
	goto hc
hd:
	zq = zk + 65536
	goto he
hf:
	zs = iz
	goto hg
hh:
	zD = zC + 65536
	goto hi
hj:
	zN = zH + 65536
	goto hk
hl:
	zP = iF
	goto hm
d7:
	dK = e
	iJ = iG
	z5 = dJ
	z6 = d
	goto d9
ea:
	dL = 0
	z7 = iJ
	z8 = z5
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = dK + dL
	*(*int32)(unsafe.Add(a, uint32(ae))) = z7
	z9 = 4
	af = dL + z6
	Ih = *(*int32)(unsafe.Add(a, uint32(af+z9)))
	*(*int32)(unsafe.Add(a, uint32(ae+z9))) = Ih
	iK = 8
	Ii = *(*int32)(unsafe.Add(a, uint32(af+iK)))
	*(*int32)(unsafe.Add(a, uint32(ae+iK))) = Ii
	Aa = 12
	Ij = *(*int32)(unsafe.Add(a, uint32(af+Aa)))
	*(*int32)(unsafe.Add(a, uint32(ae+Aa))) = Ij
	Ab = 16
	Ik = *(*int32)(unsafe.Add(a, uint32(af+Ab)))
	*(*int32)(unsafe.Add(a, uint32(ae+Ab))) = Ik
	Ac = 20
	Il = *(*int32)(unsafe.Add(a, uint32(af+Ac)))
	*(*int32)(unsafe.Add(a, uint32(ae+Ac))) = Il
	Ad = 24
	Im = *(*int32)(unsafe.Add(a, uint32(af+Ad)))
	*(*int32)(unsafe.Add(a, uint32(ae+Ad))) = Im
	Ae = 28
	In = *(*int32)(unsafe.Add(a, uint32(af+Ae)))
	*(*int32)(unsafe.Add(a, uint32(ae+Ae))) = In
	Af = 32
	Ag = dL + Af
	Ah = *(*int32)(unsafe.Add(a, uint32(af+Af)))
	Ai = z8 - iK
	if Ai != 0 {
		dL = Ag
		z7 = Ah
		z8 = Ai
		goto i7
	}
	Aj = Ah
	Ak = dK + Ag
	goto eb
ec:
	base.MemoryFill(m, iL+e, int32(0), iL)
	goto ed
gU:
	bi = e
	Am = c + 1
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Iq = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	Ir = Fn16534(m, bi, f, c, Iq*Ip)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bi))) = Ir
	An = bi + 4
	Ao = 1
	Ap = Am - Ao
	if uint32(Ao) < uint32(Ap) {
		bi = An
		Am = Ap
		goto i8
	}
	iN = An
	goto gV
gW:
	dM = d
	dN = d
	dO = f
	Ar = c & -2
	iO = Aq
i9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	As = *(*int32)(unsafe.Add(a, uint32(dN)))
	At = *(*int32)(unsafe.Add(a, uint32(dO)))
	Au = As - At
	*(*int32)(unsafe.Add(a, uint32(dM))) = Au - iO
	iP = 4
	Av = *(*int32)(unsafe.Add(a, uint32(dN+iP)))
	Aw = *(*int32)(unsafe.Add(a, uint32(dO+iP)))
	Ax = Av - Aw
	Ay = base.B2i32(uint32(As) < uint32(At)) | base.B2i32(uint32(Au) < uint32(iO))
	*(*int32)(unsafe.Add(a, uint32(dM+iP))) = Ax - Ay
	Az = base.B2i32(uint32(Av) < uint32(Aw)) | base.B2i32(uint32(Ax) < uint32(Ay))
	iQ = 8
	AA = dM + iQ
	AB = dO + iQ
	AC = dN + iQ
	AD = Ar - 2
	if AD != 0 {
		dM = AA
		dN = AC
		dO = AB
		Ar = AD
		iO = Az
		goto i9
	}
	if c&1 == 0 {
		goto gY
	}
	AE = AA
	AF = AC
	AG = AB
	AH = Az
	goto gX
eg:
	dQ = d
	dR = d
	dS = f
	AN = c & -2
	iR = AM
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AO = *(*int32)(unsafe.Add(a, uint32(dR)))
	AP = *(*int32)(unsafe.Add(a, uint32(dS)))
	AQ = AO - AP
	*(*int32)(unsafe.Add(a, uint32(dQ))) = AQ - iR
	iS = 4
	AR = *(*int32)(unsafe.Add(a, uint32(dR+iS)))
	AS = *(*int32)(unsafe.Add(a, uint32(dS+iS)))
	AT = AR - AS
	AU = base.B2i32(uint32(AO) < uint32(AP)) | base.B2i32(uint32(AQ) < uint32(iR))
	*(*int32)(unsafe.Add(a, uint32(dQ+iS))) = AT - AU
	AV = base.B2i32(uint32(AR) < uint32(AS)) | base.B2i32(uint32(AT) < uint32(AU))
	iT = 8
	AW = dQ + iT
	AX = dS + iT
	AY = dR + iT
	AZ = AN - 2
	if AZ != 0 {
		dQ = AW
		dR = AY
		dS = AX
		AN = AZ
		iR = AV
		goto ja
	}
	if c&1 == 0 {
		goto W
	}
	A0 = AW
	A1 = AY
	A2 = AX
	A3 = AV
	goto eh
bO:
	bj = ay
	dY = bF
	goto q
bP:
	iU = bF - (dT+15)&-16
	m.G0 = iU
	ag = iU
	dU = iU
	goto bQ
bR:
	i0 = ag
	i1 = iV
	goto N
bS:
	dW = ag
	Bh = dV
	iY = iV
	Bi = ay
	goto bU
O:
	m.StepsLeft = b - 1
	Fn16708(m, e, bj, k, U, o, e+o<<2)
	a = m.M
	b = m.StepsLeft
	II = m.ExcPending
	if II != 0 {
		goto a
	}
	goto f
bW:
	Bz = o << 2
	if Bz == 0 {
		goto f
	}
	base.MemoryFill(m, e, int32(0), Bz)
	goto f
bX:
	aC = f
	goto r
bY:
	BB = dY - (i2+15)&-16
	m.G0 = BB
	aj = BB
	goto bZ
b0:
	i3 = *(*int32)(unsafe.Add(a, uint32(f)))
	dZ = c - 1
	if dZ == 0 {
		goto jb
	}
	BC = dZ & 7
	if BC == 0 {
		goto jc
	}
	BD = i3
	BE = dZ
	BF = BC
	BG = f
	i4 = aj
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = BD
	BH = 1
	BI = BE - BH
	BJ = 4
	BK = i4 + BJ
	i5 = BG + BJ
	BL = *(*int32)(unsafe.Add(a, uint32(i5)))
	BM = BF - BH
	if BM != 0 {
		BD = BL
		BE = BI
		BF = BM
		BG = i5
		i4 = BK
		goto jd
	}
	i6 = BL
	BN = BI
	BO = i5
	d0 = BK
je:
	if uint32(c-2) < 7 {
		i8 = i6
		i9 = d0
		goto af
	}
	BP = i6
	BQ = BN
	d1 = 0
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = d1 + d0
	*(*int32)(unsafe.Add(a, uint32(ak))) = BP
	BR = 4
	al = d1 + BO
	IM = *(*int32)(unsafe.Add(a, uint32(al+BR)))
	*(*int32)(unsafe.Add(a, uint32(ak+BR))) = IM
	i7 = 8
	IN = *(*int32)(unsafe.Add(a, uint32(al+i7)))
	*(*int32)(unsafe.Add(a, uint32(ak+i7))) = IN
	BS = 12
	IO = *(*int32)(unsafe.Add(a, uint32(al+BS)))
	*(*int32)(unsafe.Add(a, uint32(ak+BS))) = IO
	BT = 16
	IP = *(*int32)(unsafe.Add(a, uint32(al+BT)))
	*(*int32)(unsafe.Add(a, uint32(ak+BT))) = IP
	BU = 20
	IQ = *(*int32)(unsafe.Add(a, uint32(al+BU)))
	*(*int32)(unsafe.Add(a, uint32(ak+BU))) = IQ
	BV = 24
	IR = *(*int32)(unsafe.Add(a, uint32(al+BV)))
	*(*int32)(unsafe.Add(a, uint32(ak+BV))) = IR
	BW = 28
	IS = *(*int32)(unsafe.Add(a, uint32(al+BW)))
	*(*int32)(unsafe.Add(a, uint32(ak+BW))) = IS
	BX = 32
	BY = d1 + BX
	BZ = *(*int32)(unsafe.Add(a, uint32(al+BX)))
	B0 = BQ - i7
	if B0 != 0 {
		BP = BZ
		BQ = B0
		d1 = BY
		goto jf
	}
	i8 = BZ
	i9 = BY + d0
af:
	*(*int32)(unsafe.Add(a, uint32(i9))) = i8
	goto b1
jb:
	i8 = i3
	i9 = aj
	goto af
jc:
	i6 = i3
	BN = dZ
	BO = f
	d0 = aj
	goto je
b2:
	as = c
	goto b3
b4:
	d2 = e
	d3 = e
	d4 = d
	B4 = as & -2
	ja = B3
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B5 = *(*int32)(unsafe.Add(a, uint32(d3)))
	B6 = *(*int32)(unsafe.Add(a, uint32(d4)))
	B7 = B5 - B6
	*(*int32)(unsafe.Add(a, uint32(d2))) = B7 - ja
	jb = 4
	B8 = *(*int32)(unsafe.Add(a, uint32(d3+jb)))
	B9 = *(*int32)(unsafe.Add(a, uint32(d4+jb)))
	Ca = B8 - B9
	Cb = base.B2i32(uint32(B5) < uint32(B6)) | base.B2i32(uint32(B7) < uint32(ja))
	*(*int32)(unsafe.Add(a, uint32(d2+jb))) = Ca - Cb
	jc = base.B2i32(uint32(B8) < uint32(B9)) | base.B2i32(uint32(Ca) < uint32(Cb))
	jd = 8
	Cc = d2 + jd
	Cd = d4 + jd
	Ce = d3 + jd
	Cf = B4 - 2
	if Cf != 0 {
		d2 = Cc
		d3 = Ce
		d4 = Cd
		B4 = Cf
		ja = jc
		goto jg
	}
	if as&1 == 0 {
		Cm = jc
		goto b6
	}
	Cg = Cc
	Ch = Ce
	Ci = Cd
	je = jc
	goto b5
b8:
	Cq = bk + o<<2 - 4
	IV = *(*int32)(unsafe.Add(a, uint32(Cq)))
	Cr = -1
	*(*int32)(unsafe.Add(a, uint32(Cq))) = IV & int32(int64(Cr<<(uint(aJ)%32))^int64(Cr))
	goto b9
ca:
	m.StepsLeft = b - 1
	IW = Fn16566(m, e, bk, o, aC, c)
	a = m.M
	b = m.StepsLeft
	IX = m.ExcPending
	if IX != 0 {
		goto a
	}
	goto cb
cc:
	am = 0
	goto P
cd:
	d6 = d
	d7 = e
	d8 = d
	Ct = c & -2
	Cu = Cs
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(d8)))
	I0 = *(*int32)(unsafe.Add(a, uint32(d7)))
	jf = Cv + I0
	Cw = Cu + jf
	*(*int32)(unsafe.Add(a, uint32(d6))) = Cw
	jg = 4
	Cx = *(*int32)(unsafe.Add(a, uint32(d8+jg)))
	I1 = *(*int32)(unsafe.Add(a, uint32(d7+jg)))
	jh = Cx + I1
	Cy = jh + (base.B2i32(uint32(jf) < uint32(Cv)) | base.B2i32(uint32(Cw) < uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(d6+jg))) = Cy
	ji = base.B2i32(uint32(jh) < uint32(Cx)) | base.B2i32(uint32(Cy) < uint32(jh))
	jj = 8
	Cz = d6 + jj
	CA = d8 + jj
	CB = d7 + jj
	CC = Ct - 2
	if CC != 0 {
		d6 = Cz
		d7 = CB
		d8 = CA
		Ct = CC
		Cu = ji
		goto jh
	}
	if c&1 == 0 {
		CJ = ji
		goto cf
	}
	CD = Cz
	CE = CB
	CF = CA
	CG = ji
	goto ce
cg:
	CK = c
	goto ch
cj:
	CP = jn
	ea = d + am<<2
ji:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(ea+aK)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = I4
	CQ = CP - 1
	if CQ != 0 {
		CP = CQ
		ea = ea + 4
		goto ji
	}
	jo = am + jn
	goto ck
cm:
	CW = n
	goto cn
cp:
	u = eb
	goto cq
cr:
	ec = d
	ed = aE
	ee = d
	C1 = u & -2
	jr = C0
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(ed)))
	C3 = *(*int32)(unsafe.Add(a, uint32(ee)))
	C4 = C2 - C3
	*(*int32)(unsafe.Add(a, uint32(ec))) = C4 - jr
	js = 4
	C5 = *(*int32)(unsafe.Add(a, uint32(ed+js)))
	C6 = *(*int32)(unsafe.Add(a, uint32(ee+js)))
	C7 = C5 - C6
	C8 = base.B2i32(uint32(C2) < uint32(C3)) | base.B2i32(uint32(C4) < uint32(jr))
	*(*int32)(unsafe.Add(a, uint32(ec+js))) = C7 - C8
	jt = base.B2i32(uint32(C5) < uint32(C6)) | base.B2i32(uint32(C7) < uint32(C8))
	ju = 8
	C9 = ec + ju
	Da = ee + ju
	Db = ed + ju
	Dc = C1 - 2
	if Dc != 0 {
		ec = C9
		ed = Db
		ee = Da
		C1 = Dc
		jr = jt
		goto jj
	}
	if u&1 == 0 {
		Dj = jt
		goto ct
	}
	Dd = C9
	De = Db
	Df = Da
	jv = jt
	goto cs
cu:
	if g < u {
		goto jk
	}
	Dk = g
jl:
	Dl = u << 2
	jw = d + Dl
	jx = u
	jy = Dl + aE
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Dk == jx {
		goto t
	}
	Dm = *(*int32)(unsafe.Add(a, uint32(jy)))
	Dn = 1
	*(*int32)(unsafe.Add(a, uint32(jw))) = Dm - Dn
	Do = 4
	Dp = jx + Dn
	if Dm == 0 {
		jw = jw + Do
		jx = Dp
		jy = jy + Do
		goto jm
	}
	at = Dp
	goto cv
jk:
	Dk = u
	goto jl
cw:
	Dr = at << 2
	jB = aE + Dr
	jC = Dr + d
	Ds = jA
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = Ja
	Dt = 4
	Du = Ds - 1
	if Du != 0 {
		jB = jB + Dt
		jC = jC + Dt
		Ds = Du
		goto jn
	}
	jD = at + jA
	goto cx
cz:
	DC = n
	goto cA
cC:
	v = l0
	t = eh
	x = d
	y = h
	goto b
au:
	m.StepsLeft = b - 1
	Jh = Fn16525(m, v, t)
	a = m.M
	b = m.StepsLeft
	Ji = m.ExcPending
	if Ji != 0 {
		goto a
	}
	goto av
aw:
	jI = *(*int32)(unsafe.Add(a, uint32(x)))
	jJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ei = t - 1
	if ei == 0 {
		jO = jI
		jP = jJ
		goto ag
	}
	DH = ei & 7
	if DH != 0 {
		goto jo
	}
	jM = jI
	DS = x
	ej = jJ
	DT = ei
jp:
	if uint32(t-2) < 7 {
		jO = jM
		jP = ej
		goto ag
	}
	ek = 0
	DU = jM
	DV = DT
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = ek + ej
	*(*int32)(unsafe.Add(a, uint32(an))) = DU
	DW = 4
	ao = ek + DS
	Jj = *(*int32)(unsafe.Add(a, uint32(ao+DW)))
	*(*int32)(unsafe.Add(a, uint32(an+DW))) = Jj
	jN = 8
	Jk = *(*int32)(unsafe.Add(a, uint32(ao+jN)))
	*(*int32)(unsafe.Add(a, uint32(an+jN))) = Jk
	DX = 12
	Jl = *(*int32)(unsafe.Add(a, uint32(ao+DX)))
	*(*int32)(unsafe.Add(a, uint32(an+DX))) = Jl
	DY = 16
	Jm = *(*int32)(unsafe.Add(a, uint32(ao+DY)))
	*(*int32)(unsafe.Add(a, uint32(an+DY))) = Jm
	DZ = 20
	Jn = *(*int32)(unsafe.Add(a, uint32(ao+DZ)))
	*(*int32)(unsafe.Add(a, uint32(an+DZ))) = Jn
	D0 = 24
	Jo = *(*int32)(unsafe.Add(a, uint32(ao+D0)))
	*(*int32)(unsafe.Add(a, uint32(an+D0))) = Jo
	D1 = 28
	Jp = *(*int32)(unsafe.Add(a, uint32(ao+D1)))
	*(*int32)(unsafe.Add(a, uint32(an+D1))) = Jp
	D2 = 32
	D3 = ek + D2
	D4 = *(*int32)(unsafe.Add(a, uint32(ao+D2)))
	D5 = DV - jN
	if D5 != 0 {
		ek = D3
		DU = D4
		DV = D5
		goto jq
	}
	jO = D4
	jP = D3 + ej
ag:
	*(*int32)(unsafe.Add(a, uint32(jP))) = jO
	goto ax
jo:
	DI = DH
	DJ = jI
	DK = x
	jK = jJ
	DL = ei
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(jK))) = DJ
	DM = 1
	DN = DL - DM
	DO = 4
	DP = jK + DO
	jL = DK + DO
	DQ = *(*int32)(unsafe.Add(a, uint32(jL)))
	DR = DI - DM
	if DR != 0 {
		DI = DR
		DJ = DQ
		DK = jL
		jK = DP
		DL = DN
		goto jr
	}
	jM = DQ
	DS = jL
	ej = DP
	DT = DN
	goto jp
}
func Fn17498(m *base.Module, l0 int32) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn17768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, h4, b, h5, w, d6, h6, D, h7, ai, p, aO, d7, bv, h8, d8 int32
	var d9, ea, eb, ec, ed, bw, ee, ef, l, e, f, q, eg, n, E, F int32
	var h9, ia, eh, ib, bx, ei, G, ej, ic, id, ek, el, by, aj, aP, ie int32
	var em, bz, bA, ig, ih, ii, ij, ik, il, bB, en, im, in, bC, eo, H int32
	var ep, io, ip, eq, er, bD, ak, aQ, iq, es, bE, bF, ir, is, it, iu int32
	var iv, iw, bG, et, ix, iy, r, eu, ev, ew, iz, iA, bH, ex, ey, i int32
	var I, ez, iB, iC, eA, eB, bI, al, aR, iD, eC, bJ, bK, iE, iF, iG int32
	var iH, iI, iJ, bL, eD, iK, iL, eE, eF, eG, aS, J, iM, iN, eH, eI int32
	var eJ, bM, am, aT, iO, eK, bN, bO, iP, iQ, iR, iS, iT, iU, bP, eL int32
	var iV, eM, iW, iX, eN, iY, iZ, eO, i0, i1, i2, aU, eP, j, o, eQ int32
	var eR, eS, eT, i3, i4, bQ, eU, eV, g, eW, eX, eY, eZ, e0, e1, bR int32
	var i5, i6, i7, i8, i9, e2, e3, e4, bS, ja, jb, jc, jd, je, e5, jf int32
	var bT, bU, jg, jh, ji, aV, bV, jj, jk, jl, jm, jn, jo, e6, jp, jq int32
	var e7, bW, jr, js, e8, e9, jt, ju, jv, jw, jx, jy, jz, K, aW, d int32
	var an, fa, fb, L, fc, jA, jB, fd, fe, bX, ao, aX, jC, ff, bY, bZ int32
	var jD, jE, jF, jG, jH, jI, b0, fg, jJ, jK, b1, b2, N, fh, jL, jM int32
	var fi, fj, b3, ap, aY, jN, fk, b4, b5, jO, jP, jQ, jR, jS, jT, b6 int32
	var fl, fm, jU, fn, aZ, O, fo, jV, jW, fp, fq, b7, aq, a0, jX, fr int32
	var b8, b9, jY, jZ, j0, j1, j2, j3, ca, fs, ft, j4, fu, fv, P, fw int32
	var j5, j6, fx, fy, cb, ar, a1, j7, fz, cc, cd, j8, j9, ka, kb, kc int32
	var kd, ce, fA, ke, kf, fB, cf, a2, cg, fC, a3, a4, kg, ch, fD, kh int32
	var fE, ki, x, fF, kj, kk, fG, fH, ci, as, a5, kl, fI, cj, ck, km int32
	var kn, ko, kp, kq, kr, fJ, cl, cm, fK, fL, Q, fM, cn, ks, fN, fO int32
	var fP, co, at, cp, kt, fQ, cq, cr, ku, kv, kw, kx, ky, kz, a6, fR int32
	var kA, kB, kC, kD, kE, kF, kG, kH, fS, R, fT, cs, kI, kJ, fU, fV int32
	var fW, ct, au, a7, kK, fX, cu, cv, kL, kM, kN, kO, kP, kQ, cw, fY int32
	var cx, fZ, kR, f0, s, t, u, v, f1, f2, f3, S, f4, kS, kT, f5 int32
	var f6, cy, av, a8, kU, f7, cz, cA, kV, kW, kX, kY, kZ, k0, cB, f8 int32
	var k1, k2, cC, k3, cD, y, f9, k4, k5, ga, gb, cE, aw, a9, k6, gc int32
	var cF, cG, k7, k8, k9, la, lb, lc, cH, gd, ge, gf, ld, le, gg, T int32
	var gh, lf, lg, gi, gj, cI, ax, ba, lh, gk, cJ, cK, li, lj, lk, ll int32
	var lm, ln, cL, gl, lo, lp, cM, gm, U, gn, lq, lr, gp, gq, cN, ay int32
	var bb, ls, gr, cO, cP, lt, lu, lv, lw, lx, ly, cQ, gs, lz, lA, bc int32
	var lB, gt, bd, z, gu, lC, lD, gv, gw, cR, az, be, lE, gx, cS, cT int32
	var lF, lG, lH, lI, lJ, lK, cU, gy, lL, A, h, gz, V, gA, lM, lN int32
	var gB, gC, cV, aA, bf, lO, gD, cW, cX, lP, lQ, lR, lS, lT, lU, cY int32
	var gE, lV, lW, cZ, c0, W, gF, lX, lY, gG, gH, c1, aB, bg, lZ, gI int32
	var c2, c3, l8, l9, ma, mb, mc, md, c4, gJ, gK, me, gL, X, gM, mf int32
	var mg, gN, gO, c5, aC, bh, mh, gP, c6, c7, mi, mj, mk, ml, mm, mn int32
	var c8, gQ, mo, mp, c9, da, Y, gR, mq, mr, gS, gT, db, aD, bi, ms int32
	var gU, dc, dd, mt, mu, mv, mw, mx, my, de, gV, gW, mz, df, gX, Z int32
	var gY, aa, gZ, mA, mB, g0, g1, dg, aE, bj, mC, g2, dh, di, mD, mE int32
	var mF, mG, mH, mI, dj, g3, mJ, mK, dk, dl, ab, g4, mL, mM, g5, g6 int32
	var dm, aF, bk, mN, g7, dn, do, mO, mP, mQ, mR, mS, mT, dp, g8, g9 int32
	var mU, ha, ac, hb, dq, mV, mW, hc, hd, he, dr, aG, bl, mX, hf, ds int32
	var dt, mY, mZ, m0, m1, m2, m3, du, hg, m4, dv, hh, m5, hi, ad, bm int32
	var hj, dw, m6, m7, hk, hl, hm, dx, aH, bn, m8, hn, dy, dz, m9, na int32
	var nb, nc, nd, ne, dA, ho, nf, dB, hp, ng, hq, ae, bo, hr, dC, nh int32
	var ni, hs, ht, hu, dD, aI, bp, nj, hv, dE, dF, nk, nl, nm, nn, no int32
	var np, dG, hw, nq, dH, hx, nr, hy, k, bq, ns, nt, nu, nv, dI, nw int32
	var nx, ny, nz, nA, nB, hz, dJ, hA, hB, af, hC, nC, nD, hD, hE, dK int32
	var aJ, br, nE, hF, dL, dM, nF, nG, nH, nI, nJ, nK, dN, hG, nL, nM int32
	var dO, dP, ag, hH, nN, nO, hI, hJ, dQ, aK, bs, nP, hK, dR, dS, nQ int32
	var nR, nS, nT, nU, nV, dT, hL, hM, nW, nX, ah, hN, nY, nZ, hO, hP int32
	var dU, aL, bt, n0, hQ, dV, dW, n1, n2, n3, n4, n5, n6, hR, dX, hS int32
	var hT, hU, B, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, dY int32
	var oj, ok, ol, om, on, oo, dZ, hV, hW, d0, d1, op, hX, hY, d2, oq int32
	var or, os, ot, ou, ov, hZ, ow, ox, oy, d3, h0, h1, oz, aM, oA, oB int32
	var oC, oD, oE, oF, oG, oH, oI, oJ, oK, d4, oL, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, oU, oV, h2, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5 int32
	var o6, o7, o8 int32
	var d5, bu, h3, aN, o9 int64
	C = 0
	h4 = m.G0
	b = h4 - 256
	m.G0 = b
	h5 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if C < h5 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d6 = w >> 12
	h6 = *(*int32)(unsafe.Add(a, uint32(d6<<2)+uint32(_consts[7])))
	D = (int32(uint32(w)>>7)&8 | h6) & (int32(-1) << (uint(l4) % 32))
	if D == 0 {
		goto l
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(ai)
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(p)
	aO = 40
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b + 205
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 145
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 85
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 25
	d7 = w & 12
	if d7 != 0 {
		goto ax
	}
	bv = p
ay:
	h8 = base.B2i32(w&1536 == 512)
	if w&1536 == 512 {
		goto az
	}
	d8 = 16191
aA:
	d9 = D & 16
	ea = w & 256
	eb = D & 8
	ec = w & 2048
	ed = D & 4
	bw = D & 32
	ee = 0
	ef = ee
	l = ee
	e = C
	f = C
	q = C
	eg = C
	n = C
aB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = ef
	F = eg
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h9 == ia {
		goto aD
	}
aE:
	m.StepsLeft = c - 1
	d5 = Fn18144(m, l0, l7)
	a = m.M
	c = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	bx = base.I32_wrap_i64(int64(uint64(d5) >> 32))
	if base.B2i32(uint32(bv) <= uint32(bx))|base.B2i32(uint64(d5) < 144115192370823168) != 0 {
		j = E
		o = bx
		aN = d5
		goto x
	}
	if E == 0 {
		goto m
	}
	if E < 114 {
		goto aF
	}
	ei = E + 112
aG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ej = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G < ej {
		goto aH
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if id == 0 {
		goto y
	}
	ek = ej << 1
	el = G + 2
	if el < ek {
		goto aI
	}
	by = el
aJ:
	if by <= 200 {
		goto aK
	}
	aj = by
aL:
	m.StepsLeft = c - 1
	aP = Fn17080(m, aj)
	a = m.M
	c = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if aP == 0 {
		goto aM
	}
	if G <= 0 {
		goto z
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G < em {
		goto aN
	}
	bz = em
aO:
	if bz < aj {
		goto aP
	}
	bA = aj
aQ:
	if bA == 0 {
		goto z
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aP, ig, bA)
z:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ih != 0 {
		goto aR
	}
aS:
	ik = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ik)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	il = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = il
	en = aP
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 1
	im = 140
	*(*uint8)(unsafe.Add(a, uint32(bB+en))) = uint8(im)
y:
	bC = ei - 113
	if 225 < bC {
		ei = bC
		goto aG
	}
	eo = bC - 113
aU:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H < ep {
		goto aV
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if ip == 0 {
		goto m
	}
	eq = ep << 1
	er = H + 2
	if er < eq {
		goto aW
	}
	bD = er
aX:
	if bD <= 200 {
		goto aY
	}
	ak = bD
aZ:
	m.StepsLeft = c - 1
	aQ = Fn17080(m, ak)
	a = m.M
	c = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if aQ == 0 {
		goto a0
	}
	if H <= 0 {
		goto A
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if H < es {
		goto a1
	}
	bE = es
a2:
	if bE < ak {
		goto a3
	}
	bF = ak
a4:
	if bF == 0 {
		goto A
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aQ, ir, bF)
A:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if is != 0 {
		goto a5
	}
a6:
	iv = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(iv)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	iw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bG = iw
	et = aQ
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG + 1
	ix = eo + 28
	*(*uint8)(unsafe.Add(a, uint32(bG+et))) = uint8(ix)
m:
	r = bx
a8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bw == 0 {
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if eu == 0 {
		i = r
		goto B
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+int32(uint32(r)>>24)))))
	ew = 0
	if base.B2i32(ev == ew)&base.B2i32(2 <= uint32(r)) == ew {
		goto a9
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if uint32(r) < uint32(iz) {
		goto ba
	}
	ey = r
bb:
	i = ey
B:
	if uint32(i) < 452984832 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I < ez {
		goto bc
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if iC == 0 {
		goto n
	}
	eA = ez << 1
	eB = I + 2
	if eB < eA {
		goto bd
	}
	bI = eB
be:
	if bI <= 200 {
		goto bf
	}
	al = bI
bg:
	m.StepsLeft = c - 1
	aR = Fn17080(m, al)
	a = m.M
	c = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if aR == 0 {
		goto bh
	}
	if I <= 0 {
		goto C
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I < eC {
		goto bi
	}
	bJ = eC
bj:
	if bJ < al {
		goto bk
	}
	bK = al
bl:
	if bK == 0 {
		goto C
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aR, iE, bK)
C:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if iF != 0 {
		goto bm
	}
bn:
	iI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(iI)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bL = iJ
	eD = aR
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL + 1
	iK = 27
	*(*uint8)(unsafe.Add(a, uint32(bL+eD))) = uint8(iK)
n:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eF = i & 16711680
	if eF == 0 {
		aS = 1
		goto D
	}
	if i&65280 == 0 {
		aS = 2
		goto D
	}
	if i&255 != 0 {
		goto bp
	}
	eG = 3
bq:
	aS = eG
D:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS+J <= eE {
		goto br
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if iN == 0 {
		goto e
	}
	eH = 1
	eI = eE << (uint(eH) % 32)
	eJ = J + aS<<(uint(eH)%32)
	if eJ < eI {
		goto bs
	}
	bM = eJ
bt:
	if bM <= 200 {
		goto bu
	}
	am = bM
bv:
	m.StepsLeft = c - 1
	aT = Fn17080(m, am)
	a = m.M
	c = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	if aT == 0 {
		goto bw
	}
	if J <= 0 {
		goto E
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if J < eK {
		goto bx
	}
	bN = eK
by:
	if bN < am {
		goto bz
	}
	bO = am
bA:
	if bO == 0 {
		goto E
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aT, iP, bO)
E:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if iQ != 0 {
		goto bB
	}
bC:
	iT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(iT)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	iU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bP = iU
	eL = aT
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP + 1
	iV = int32(uint32(i) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bP+eL))) = uint8(iV)
	if eF == 0 {
		goto e
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM + 1
	iW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iX = int32(uint32(i) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(eM+iW))) = uint8(iX)
	if i&65280 == 0 {
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eN + 1
	iY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iZ = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eN+iY))) = uint8(iZ)
	if i&255 == 0 {
		goto e
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO + 1
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(eO+i0))) = uint8(i)
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	m.StepsLeft = c - 1
	bu = Fn18144(m, l0, l7)
	a = m.M
	c = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	h3 = int64(uint64(bu) >> 32)
	if h3 == 0 {
		goto e
	}
	aU = base.I32_wrap_i64(h3)
	eP = 0
	if uint64(bu) < 144115192370823168 {
		j = eP
		o = aU
		aN = bu
		goto x
	}
	if uint32(aU) < uint32(bv) {
		r = aU
		goto a8
	}
	j = eP
	o = aU
	aN = bu
x:
	if base.B2i32(D&2 == 0)|base.B2i32(uint32(o) < 2) != 0 {
		K = o
		aW = F
		goto o
	}
	eQ = int32(uint32(o) >> 24)
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+eQ))))
	eS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if eS == 0 {
		g = o
		goto F
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS+eQ))))
	if eT != 0 {
		goto bE
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if uint32(o) < uint32(i3) {
		goto bF
	}
	eV = o
bG:
	g = eV
F:
	eW = 24
	eX = int32(uint32(g) >> (uint(eW) % 32))
	if eX == int32(uint32(F)>>(uint(eW)%32)) {
		goto bH
	}
	eY = 0
bI:
	if eY == 0 {
		goto bJ
	}
	bW = F
bK:
	if g&16711680 != 0 {
		goto bL
	}
bM:
	if l6 != 0 {
		K = g
		aW = bW
		goto o
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jw <= jx {
		K = g
		aW = bW
		goto o
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < jy {
		goto c
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if jz != 0 {
		goto c
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
c:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if oX != 0 {
		goto bN
	}
bO:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if o0 != 0 {
		goto bP
	}
bQ:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if o3 != 0 {
		goto bR
	}
H:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if o6 == 0 {
		goto l
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	m.StepsLeft = c - 1
	Fn17082(m, o7)
	a = m.M
	c = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
l:
	m.G0 = b + 256
	m.StepsLeft = c
	return
ax:
	bv = h7 + ai
	goto ay
az:
	d8 = 65343
	goto aA
bS:
	n7 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < n7 {
		goto c
	}
	if ed != 0 {
		goto bT
	}
	dY = 1
bU:
	if eb == 0 {
		aM = dY
		goto p
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l5)))
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+8))
	m.StepsLeft = c - 1
	ol = m.T0[ok].(func(*base.Module, int32, int32) int32)(m, l5, 3)
	a = m.M
	c = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	if ol == 0 {
		goto c
	}
	on = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	m.StepsLeft = c - 1
	Fn17769(m, l3, 1)
	a = m.M
	c = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	dZ = on & dY
	hV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if hV < 2 {
		aM = dZ
		goto p
	}
	hW = 0
	d0 = hW
	d1 = hW
bV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	op = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(op+d0))))
	if d1&255 != 0 {
		goto bW
	}
	d3 = hX
bX:
	h0 = d0 + 1
	if hV-1 != h0 {
		d0 = h0
		d1 = d3
		goto bV
	}
	h1 = d3 & 255
	if h1 == 0 {
		aM = dZ
		goto p
	}
	m.StepsLeft = c - 1
	Fn17769(m, l3, h1)
	a = m.M
	c = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	aM = dZ
p:
	if d9 != 0 {
		goto bY
	}
	d4 = aM
bZ:
	if bw != 0 {
		goto b0
	}
	h2 = d4
b1:
	if h2 == 0 {
		goto G
	}
	oW = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if oW != 0 {
		goto c
	}
	goto G
b2:
	if ed == 0 {
		goto b3
	}
	an = int32(uint32(d) >> 16)
	if an == 0 {
		goto b4
	}
	if an == 1280 {
		goto b5
	}
	if ec != 0 {
		goto I
	}
	if l == 0 {
		goto q
	}
	if l < 34 {
		goto b6
	}
	fb = l + 32
b7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L < fc {
		goto b8
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if jB == 0 {
		goto J
	}
	fd = fc << 1
	fe = L + 2
	if fe < fd {
		goto b9
	}
	bX = fe
ca:
	if bX <= 200 {
		goto cb
	}
	ao = bX
cc:
	m.StepsLeft = c - 1
	aX = Fn17080(m, ao)
	a = m.M
	c = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if aX == 0 {
		goto cd
	}
	if L <= 0 {
		goto K
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L < ff {
		goto ce
	}
	bY = ff
cf:
	if bY < ao {
		goto cg
	}
	bZ = ao
ch:
	if bZ == 0 {
		goto K
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, aX, jD, bZ)
K:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if jE != 0 {
		goto ci
	}
cj:
	jH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(jH)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	jI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	b0 = jI
	fg = aX
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b0 + 1
	jJ = 37
	*(*uint8)(unsafe.Add(a, uint32(b0+fg))) = uint8(jJ)
J:
	b1 = fb - 33
	if 65 < b1 {
		fb = b1
		goto b7
	}
	b2 = b1 - 33
cl:
	N = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if N < fh {
		goto cm
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if jM == 0 {
		goto q
	}
	fi = fh << 1
	fj = N + 2
	if fj < fi {
		goto cn
	}
	b3 = fj
co:
	if b3 <= 200 {
		goto cp
	}
	ap = b3
cq:
	m.StepsLeft = c - 1
	aY = Fn17080(m, ap)
	a = m.M
	c = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if aY == 0 {
		goto cr
	}
	if N <= 0 {
		goto L
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if N < fk {
		goto cs
	}
	b4 = fk
ct:
	if b4 < ap {
		goto cu
	}
	b5 = ap
cv:
	if b5 == 0 {
		goto L
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, aY, jO, b5)
L:
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if jP != 0 {
		goto cw
	}
cx:
	jS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(jS)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	jT = *(*int32)(unsafe.Add(a, uint32(b)+188))
	b6 = jT
	fl = aY
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b6 + 1
	if uint32(d) < 83886080 {
		goto cz
	}
	fm = 69 - b2
cA:
	*(*uint8)(unsafe.Add(a, uint32(b6+fl))) = uint8(fm)
q:
	fS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	R = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fT = d & 16711680
	if fT != 0 {
		goto cB
	}
	cs = 1
cC:
	if R+cs <= fS {
		goto cD
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if kJ == 0 {
		goto cE
	}
	fU = 1
	fV = fS << (uint(fU) % 32)
	fW = R + cs<<(uint(fU)%32)
	if fW < fV {
		goto cF
	}
	ct = fW
cG:
	if ct <= 200 {
		goto cH
	}
	au = ct
cI:
	m.StepsLeft = c - 1
	a7 = Fn17080(m, au)
	a = m.M
	c = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if a7 == 0 {
		goto cJ
	}
	if R <= 0 {
		goto M
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if R < fX {
		goto cK
	}
	cu = fX
cL:
	if cu < au {
		goto cM
	}
	cv = au
cN:
	if cv == 0 {
		goto M
	}
	kL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, a7, kL, cv)
M:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if kM != 0 {
		goto cO
	}
cP:
	kP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(kP)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cw = kQ
	fY = a7
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cw + 1
	o9 = int64(uint64(aN) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cw+fY))) = uint8(o9)
	cx = 0
	if fT == cx {
		s = cx
		t = q
		u = n
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fZ + 1
	kR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(fZ+kR))) = uint8(an)
	s = cx
	t = q
	u = n
d:
	if eb == 0 {
		A = f
		goto f
	}
	if d6 == 0 {
		goto cR
	}
	if uint32(d) < 65536 {
		A = f
		goto f
	}
cS:
	v = int32(uint32(d)>>8) & 255
	if d&49152|base.B2i32(uint32(v) < 2) == 0 {
		goto cT
	}
	if ea == 0 {
		goto cU
	}
	if f == 0 {
		goto r
	}
	if f < 14 {
		goto cV
	}
	gg = f + 12
cW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if T < gh {
		goto cX
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if lg == 0 {
		goto N
	}
	gi = gh << 1
	gj = T + 2
	if gj < gi {
		goto cY
	}
	cI = gj
cZ:
	if cI <= 200 {
		goto c0
	}
	ax = cI
c1:
	m.StepsLeft = c - 1
	ba = Fn17080(m, ax)
	a = m.M
	c = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if ba == 0 {
		goto c2
	}
	if T <= 0 {
		goto O
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if T < gk {
		goto c3
	}
	cJ = gk
c4:
	if cJ < ax {
		goto c5
	}
	cK = ax
c6:
	if cK == 0 {
		goto O
	}
	li = *(*int32)(unsafe.Add(a, uint32(b)+196))
	base.MemoryCopy(m, ba, li, cK)
O:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if lj != 0 {
		goto c7
	}
c8:
	lm = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(lm)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ba
	ln = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cL = ln
	gl = ba
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cL + 1
	lo = 48
	*(*uint8)(unsafe.Add(a, uint32(cL+gl))) = uint8(lo)
N:
	cM = gg - 13
	if 25 < cM {
		gg = cM
		goto cW
	}
	gm = cM - 13
da:
	U = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if U < gn {
		goto db
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if lr == 0 {
		goto r
	}
	gp = gn << 1
	gq = U + 2
	if gq < gp {
		goto dc
	}
	cN = gq
dd:
	if cN <= 200 {
		goto de
	}
	ay = cN
df:
	m.StepsLeft = c - 1
	bb = Fn17080(m, ay)
	a = m.M
	c = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	if bb == 0 {
		goto dg
	}
	if U <= 0 {
		goto P
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if U < gr {
		goto dh
	}
	cO = gr
di:
	if cO < ay {
		goto dj
	}
	cP = ay
dk:
	if cP == 0 {
		goto P
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	base.MemoryCopy(m, bb, lt, cP)
P:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if lu != 0 {
		goto dl
	}
dm:
	lx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(lx)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	ly = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cQ = ly
	gs = bb
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cQ + 1
	lz = gm<<4 + 48
	*(*uint8)(unsafe.Add(a, uint32(cQ+gs))) = uint8(lz)
r:
	if uint32(v) < 2 {
		bc = v
		goto s
	}
	bc = int32(uint32(d^-1)>>10) & 48
s:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	gt = bc
	bd = 0
	z = lB
do:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if z < gu {
		goto dp
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if lD == 0 {
		A = bd
		goto f
	}
	gv = gu << 1
	gw = z + 2
	if gw < gv {
		goto dq
	}
	cR = gw
dr:
	if cR <= 200 {
		goto ds
	}
	az = cR
dt:
	m.StepsLeft = c - 1
	be = Fn17080(m, az)
	a = m.M
	c = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	if be == 0 {
		goto du
	}
	if z <= 0 {
		goto Q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if z < gx {
		goto dv
	}
	cS = gx
dw:
	if cS < az {
		goto dx
	}
	cT = az
dy:
	if cT == 0 {
		goto Q
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	base.MemoryCopy(m, be, lF, cT)
Q:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if lG != 0 {
		goto dz
	}
dA:
	lJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(lJ)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = be
	lK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cU = lK
	gy = be
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cU + 1
	*(*uint8)(unsafe.Add(a, uint32(cU+gy))) = uint8(gt)
	A = bd
f:
	if d9 == 0 {
		k = e
		goto b
	}
	h = d & d8
	if h == 1280 {
		goto dC
	}
	if h8 == 0 {
		goto dD
	}
	if ea == 0 {
		goto dE
	}
	if uint32(h) < 257 {
		Z = h
		goto R
	}
	if 65536 <= uint32(d) {
		goto dF
	}
	Z = h + 16384
R:
	if e == 0 {
		goto t
	}
	if e < 34 {
		goto dG
	}
	gY = e + 32
dH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa < gZ {
		goto dI
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if mB == 0 {
		goto S
	}
	g0 = gZ << 1
	g1 = aa + 2
	if g1 < g0 {
		goto dJ
	}
	dg = g1
dK:
	if dg <= 200 {
		goto dL
	}
	aE = dg
dM:
	m.StepsLeft = c - 1
	bj = Fn17080(m, aE)
	a = m.M
	c = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	if bj == 0 {
		goto dN
	}
	if aa <= 0 {
		goto T
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aa < g2 {
		goto dO
	}
	dh = g2
dP:
	if dh < aE {
		goto dQ
	}
	di = aE
dR:
	if di == 0 {
		goto T
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bj, mD, di)
T:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if mE != 0 {
		goto dS
	}
dT:
	mH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(mH)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	mI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dj = mI
	g3 = bj
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dj + 1
	mJ = 165
	*(*uint8)(unsafe.Add(a, uint32(dj+g3))) = uint8(mJ)
S:
	dk = gY - 33
	if 65 < dk {
		gY = dk
		goto dH
	}
	dl = dk - 33
dV:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab < g4 {
		goto dW
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if mM == 0 {
		goto t
	}
	g5 = g4 << 1
	g6 = ab + 2
	if g6 < g5 {
		goto dX
	}
	dm = g6
dY:
	if dm <= 200 {
		goto dZ
	}
	aF = dm
d0:
	m.StepsLeft = c - 1
	bk = Fn17080(m, aF)
	a = m.M
	c = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	if bk == 0 {
		goto d1
	}
	if ab <= 0 {
		goto U
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab < g7 {
		goto d2
	}
	dn = g7
d3:
	if dn < aF {
		goto d4
	}
	do = aF
d5:
	if do == 0 {
		goto U
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bk, mO, do)
U:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if mP != 0 {
		goto d6
	}
d7:
	mS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(mS)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	mT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dp = mT
	g8 = bk
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp + 1
	if uint32(Z) < 34048 {
		goto d9
	}
	g9 = 197 - dl
ea:
	*(*uint8)(unsafe.Add(a, uint32(dp+g8))) = uint8(g9)
t:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+128))
	hb = Z & 255
	if hb != 0 {
		goto eb
	}
	dq = 1
ec:
	if ac+dq <= ha {
		goto ed
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if mW == 0 {
		goto ee
	}
	hc = 1
	hd = ha << (uint(hc) % 32)
	he = ac + dq<<(uint(hc)%32)
	if he < hd {
		goto ef
	}
	dr = he
eg:
	if dr <= 200 {
		goto eh
	}
	aG = dr
ei:
	m.StepsLeft = c - 1
	bl = Fn17080(m, aG)
	a = m.M
	c = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if bl == 0 {
		goto u
	}
	if ac <= 0 {
		goto V
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac < hf {
		goto ej
	}
	ds = hf
ek:
	if ds < aG {
		goto el
	}
	dt = aG
em:
	if dt == 0 {
		goto V
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bl, mY, dt)
V:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if mZ != 0 {
		goto en
	}
eo:
	m2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(m2)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	du = m3
	hg = bl
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = du + 1
	m4 = int32(uint32(Z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(du+hg))) = uint8(m4)
	dv = 0
	if hb == dv {
		k = dv
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hh + 1
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*uint8)(unsafe.Add(a, uint32(hh+m5))) = uint8(Z)
	k = dv
b:
	if bw == 0 {
		B = j
		goto g
	}
	bq = d & 65535
	if d&192|base.B2i32(uint32(bq) < 257) == 0 {
		goto eq
	}
	if d7|base.B2i32(bq != 256) != 0 {
		goto W
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ns != 0 {
		goto W
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 < nt {
		goto er
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if nv == 0 {
		B = j
		goto g
	}
	m.StepsLeft = c - 1
	dI = Fn17080(m, 200)
	a = m.M
	c = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	if dI == 0 {
		goto es
	}
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nx != 0 {
		goto et
	}
eu:
	nA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(nA)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 200
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dI
	nB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hz = dI
	dJ = nB
ev:
	hA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ + hA
	*(*uint8)(unsafe.Add(a, uint32(dJ+hz))) = uint8(hA)
	B = j
g:
	if d&-16777216 != 16777216 {
		ef = B
		l = s
		e = k
		f = A
		q = t
		eg = aW
		n = u
		goto aB
	}
	goto bS
aD:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = eh
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eh
	goto aE
a:
	m.StepsLeft = c
	return
aF:
	eo = E - 1
	goto aU
aM:
	in = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(in)
	goto y
aH:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bB = G
	en = ic
	goto aT
aI:
	by = ek
	goto aJ
aK:
	aj = 200
	goto aL
aN:
	bz = G
	goto aO
aP:
	bA = bz
	goto aQ
aR:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn17082(m, ii)
	a = m.M
	c = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto aS
a0:
	iy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(iy)
	goto m
aV:
	io = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bG = H
	et = io
	goto a7
aW:
	bD = eq
	goto aX
aY:
	ak = 200
	goto aZ
a1:
	bE = H
	goto a2
a3:
	bF = bE
	goto a4
a5:
	it = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn17082(m, it)
	a = m.M
	c = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto a6
a9:
	i = r&16777215 | ev<<24
	goto B
ba:
	iA = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bH = iA
ew:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(ex) <= uint32(r|65535) {
		bH = bH + 4
		goto ew
	}
	ey = ex<<24 + r
	goto bb
bh:
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(iL)
	goto n
bc:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bL = I
	eD = iB
	goto bo
bd:
	bI = eA
	goto be
bf:
	al = 200
	goto bg
bi:
	bJ = I
	goto bj
bk:
	bK = bJ
	goto bl
bm:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn17082(m, iG)
	a = m.M
	c = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto bn
bw:
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(i1)
	goto e
bp:
	eG = 4
	goto bq
br:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bP = J
	eL = iM
	goto bD
bs:
	bM = eI
	goto bt
bu:
	am = 200
	goto bv
bx:
	bN = J
	goto by
bz:
	bO = bN
	goto bA
bB:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn17082(m, iR)
	a = m.M
	c = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto bC
o:
	d = base.I32_wrap_i64(aN)
	if d == 0 {
		E = j
		F = aW
		goto aC
	}
	goto b2
bE:
	g = o&16777215 | eT<<24
	goto F
bF:
	i4 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	bQ = i4
ex:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(eU) <= uint32(o|65535) {
		bQ = bQ + 4
		goto ex
	}
	eV = eU<<24 + o
	goto bG
bH:
	eY = eR
	goto bI
bJ:
	if F == 0 {
		goto X
	}
	if uint32(g) < uint32(F) {
		goto ey
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 0 < e2 {
		goto ez
	}
	e4 = 255
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS < ja {
		bT = bS
		bU = e4
		goto Y
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l3)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+24))
	m.StepsLeft = c - 1
	jd = m.T0[jc].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, bS)
	a = m.M
	c = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if jd == 0 {
		goto Z
	}
	e5 = e4
eA:
	jf = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bT = jf
	bU = e5
Y:
	jg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*uint8)(unsafe.Add(a, uint32(jg+bT))) = uint8(bU)
Z:
	jh = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = jh + 1
X:
	ji = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aV = ji
aa:
	if 0 < aV {
		goto eB
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jj <= bV {
		goto eC
	}
	e6 = bV
eD:
	jp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*uint8)(unsafe.Add(a, uint32(e6+jp))) = uint8(eX)
eE:
	jq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = jq + 1
eF:
	if eR != 0 {
		goto eG
	}
	e7 = 0
eH:
	bW = e7
	goto bK
ey:
	if uint32(g) < 50331648 {
		goto X
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 0 < eZ {
		goto eI
	}
	e1 = 3
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < i5 {
		bT = bR
		bU = e1
		goto Y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+24))
	m.StepsLeft = c - 1
	i8 = m.T0[i7].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, bR)
	a = m.M
	c = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if i8 != 0 {
		e5 = e1
		goto eA
	}
	goto Z
eI:
	e0 = eZ - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = e0
	aV = e0
	goto aa
ez:
	e3 = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = e3
	aV = e3
	goto aa
eB:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = aV - 1
	goto eF
eC:
	jk = *(*int32)(unsafe.Add(a, uint32(l3)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+24))
	m.StepsLeft = c - 1
	jm = m.T0[jl].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, bV)
	a = m.M
	c = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if jm == 0 {
		goto eE
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	e6 = jo
	goto eD
eG:
	e7 = g
	goto eH
bL:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	jr = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(jr)
	js = int32(uint32(g) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(js)
	if g&255 != 0 {
		goto eJ
	}
	e8 = 2
eK:
	if g&65280 != 0 {
		goto eL
	}
	e9 = 1
eM:
	jt = *(*int32)(unsafe.Add(a, uint32(l3)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+8))
	m.StepsLeft = c - 1
	m.T0[ju].(func(*base.Module, int32, int32, int32))(m, l3, b+13, e9)
	a = m.M
	c = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto bM
eJ:
	e8 = 3
	goto eK
eL:
	e9 = e8
	goto eM
b3:
	s = l
	t = q
	u = n
	goto d
b4:
	s = l
	t = q
	u = n
	goto d
I:
	if l == 0 {
		goto eN
	}
	fn = l - 1
	aZ = base.I32_rem_s(fn, int32(33))
	O = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O < fo {
		goto eO
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if jW == 0 {
		goto ab
	}
	fp = fo << 1
	fq = O + 2
	if fq < fp {
		goto eP
	}
	b7 = fq
eQ:
	if b7 <= 200 {
		goto eR
	}
	aq = b7
eS:
	m.StepsLeft = c - 1
	a0 = Fn17080(m, aq)
	a = m.M
	c = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if a0 == 0 {
		goto eT
	}
	if O <= 0 {
		goto ac
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O < fr {
		goto eU
	}
	b8 = fr
eV:
	if b8 < aq {
		goto eW
	}
	b9 = aq
eX:
	if b9 == 0 {
		goto ac
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, a0, jY, b9)
ac:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if jZ != 0 {
		goto eY
	}
eZ:
	j2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(j2)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ca = j3
	fs = a0
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca + 1
	if uint32(q) < 1280 {
		goto e1
	}
	ft = 69 - aZ
e2:
	*(*uint8)(unsafe.Add(a, uint32(ca+fs))) = uint8(ft)
ab:
	fu = fn - aZ
	if fu <= 0 {
		a2 = fu
		goto ad
	}
	fv = l - aZ + 32
e3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if P < fw {
		goto e4
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if j6 == 0 {
		goto ae
	}
	fx = fw << 1
	fy = P + 2
	if fy < fx {
		goto e5
	}
	cb = fy
e6:
	if cb <= 200 {
		goto e7
	}
	ar = cb
e8:
	m.StepsLeft = c - 1
	a1 = Fn17080(m, ar)
	a = m.M
	c = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if a1 == 0 {
		goto e9
	}
	if P <= 0 {
		goto af
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if P < fz {
		goto fa
	}
	cc = fz
fb:
	if cc < ar {
		goto fc
	}
	cd = ar
fd:
	if cd == 0 {
		goto af
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, a1, j8, cd)
af:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if j9 != 0 {
		goto fe
	}
ff:
	kc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(kc)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a1
	kd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ce = kd
	fA = a1
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ce + 1
	ke = 37
	*(*uint8)(unsafe.Add(a, uint32(ce+fA))) = uint8(ke)
ae:
	fB = 33
	cf = fv - fB
	if fB < cf {
		fv = cf
		goto e3
	}
	a2 = cf - 33
ad:
	if uint32(K-1) <= 33554431 {
		goto fh
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fM = d & 16711680
	if fM != 0 {
		goto fi
	}
	cn = 1
fj:
	if fL < Q+cn {
		goto fk
	}
	a6 = Q
fl:
	fR = base.I32_wrap_i64(int64(uint64(aN) >> 24))
	if fM == 0 {
		goto fm
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(kB+a6))) = uint8(an)
	kC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*uint8)(unsafe.Add(a, uint32(kC+kD+1))) = uint8(fR)
	kE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kE + 2
v:
	s = a2
	t = an
	u = n
	goto d
b5:
	if K == 33554432 {
		goto fn
	}
	fa = 0
fo:
	if fa != 0 {
		goto I
	}
	s = l + 1
	t = q
	u = n
	goto d
fn:
	fa = ec
	goto fo
b6:
	b2 = l - 1
	goto cl
cd:
	jK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(jK)
	goto J
b8:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b0 = L
	fg = jA
	goto ck
b9:
	bX = fd
	goto ca
cb:
	ao = 200
	goto cc
ce:
	bY = L
	goto cf
cg:
	bZ = bY
	goto ch
ci:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.StepsLeft = c - 1
	Fn17082(m, jF)
	a = m.M
	c = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto cj
cr:
	jU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(jU)
	goto q
cm:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b6 = N
	fl = jL
	goto cy
cn:
	b3 = fi
	goto co
cp:
	ap = 200
	goto cq
cs:
	b4 = N
	goto ct
cu:
	b5 = b4
	goto cv
cw:
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.StepsLeft = c - 1
	Fn17082(m, jQ)
	a = m.M
	c = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto cx
cz:
	fm = b2 + 5
	goto cA
eN:
	a2 = 0
	goto ad
eT:
	j4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(j4)
	goto ab
eO:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ca = O
	fs = jV
	goto e0
eP:
	b7 = fp
	goto eQ
eR:
	aq = 200
	goto eS
eU:
	b8 = O
	goto eV
eW:
	b9 = b8
	goto eX
eY:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.StepsLeft = c - 1
	Fn17082(m, j0)
	a = m.M
	c = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	goto eZ
e1:
	ft = aZ + 5
	goto e2
e9:
	kf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(kf)
	goto ae
e4:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ce = P
	fA = j5
	goto fg
e5:
	cb = fx
	goto e6
e7:
	ar = 200
	goto e8
fa:
	cc = P
	goto fb
fc:
	cd = cc
	goto fd
fe:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.StepsLeft = c - 1
	Fn17082(m, ka)
	a = m.M
	c = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	goto ff
w:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	s = a2
	t = 0
	u = kH
	goto d
fp:
	kG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(kG)
	goto v
fq:
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(kF)
	goto w
fh:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if n < cg-1 {
		goto fr
	}
	x = cg
fs:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x < fF {
		goto ft
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if kk == 0 {
		goto w
	}
	fG = fF << 1
	fH = x + 2
	if fH < fG {
		goto fu
	}
	ci = fH
fv:
	if ci <= 200 {
		goto fw
	}
	as = ci
fx:
	m.StepsLeft = c - 1
	a5 = Fn17080(m, as)
	a = m.M
	c = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if a5 == 0 {
		goto fq
	}
	if x <= 0 {
		goto ag
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x < fI {
		goto fy
	}
	cj = fI
fz:
	if cj < as {
		goto fA
	}
	ck = as
fB:
	if ck == 0 {
		goto ag
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, a5, km, ck)
ag:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if kn != 0 {
		goto fC
	}
fD:
	kq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(kq)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a5
	kr = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fJ = a5
	cl = kr
fE:
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cl + cm
	if K == cm {
		goto fF
	}
	fK = 2
fG:
	*(*uint8)(unsafe.Add(a, uint32(fJ+cl))) = uint8(fK)
	goto w
fr:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a3 = fC + n
	a4 = fC + cg - 2
fH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	ch = 1
	fD = a4 + ch
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(kh)
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(kg)
	fE = a3 + ch
	if uint32(fE) < uint32(a4) {
		a3 = fE
		a4 = a4 - ch
		goto fH
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b)+188))
	x = ki
	goto fs
ft:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fJ = kj
	cl = x
	goto fE
fu:
	ci = fG
	goto fv
fw:
	as = 200
	goto fx
fy:
	cj = x
	goto fz
fA:
	ck = cj
	goto fB
fC:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.StepsLeft = c - 1
	Fn17082(m, ko)
	a = m.M
	c = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto fD
fF:
	fK = cm
	goto fG
fi:
	cn = 2
	goto fj
fk:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if ks == 0 {
		goto v
	}
	fN = 1
	fO = fL << (uint(fN) % 32)
	fP = Q + cn<<(uint(fN)%32)
	if fP < fO {
		goto fI
	}
	co = fP
fJ:
	if co <= 200 {
		goto fK
	}
	at = co
fL:
	m.StepsLeft = c - 1
	cp = Fn17080(m, at)
	a = m.M
	c = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if cp == 0 {
		goto fp
	}
	if Q <= 0 {
		goto ah
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q < fQ {
		goto fM
	}
	cq = fQ
fN:
	if cq < at {
		goto fO
	}
	cr = at
fP:
	if cr == 0 {
		goto ah
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+136))
	base.MemoryCopy(m, cp, ku, cr)
ah:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if kv != 0 {
		goto fQ
	}
fR:
	ky = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(ky)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cp
	kz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	a6 = kz
	goto fl
fI:
	co = fO
	goto fJ
fK:
	at = 200
	goto fL
fM:
	cq = Q
	goto fN
fO:
	cr = cq
	goto fP
fQ:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.StepsLeft = c - 1
	Fn17082(m, kw)
	a = m.M
	c = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	goto fR
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6 + 1
	kA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(kA+a6))) = uint8(fR)
	goto v
cJ:
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(f0)
	s = f0
	t = q
	u = n
	goto d
cB:
	cs = 2
	goto cC
cD:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cw = R
	fY = kI
	goto cQ
cE:
	s = 0
	t = q
	u = n
	goto d
cF:
	ct = fV
	goto cG
cH:
	au = 200
	goto cI
cK:
	cu = R
	goto cL
cM:
	cv = cu
	goto cN
cO:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.StepsLeft = c - 1
	Fn17082(m, kN)
	a = m.M
	c = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto cP
cR:
	if K != 0 {
		goto cS
	}
	A = f
	goto f
cT:
	A = f + 1
	goto f
du:
	lL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(lL)
	A = bd
	goto f
h:
	if uint32(v) < 2 {
		bc = v
		goto s
	}
	bc = int32(uint32(d)>>10)&48 + 208
	goto s
cU:
	if f == 0 {
		goto h
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uint32(v) <= 1 {
		goto fS
	}
fT:
	if f < 8 {
		goto fU
	}
	f3 = f + 6
fV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+248))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if S < f4 {
		goto fW
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if kT == 0 {
		goto ai
	}
	f5 = f4 << 1
	f6 = S + 2
	if f6 < f5 {
		goto fX
	}
	cy = f6
fY:
	if cy <= 200 {
		goto fZ
	}
	av = cy
f0:
	m.StepsLeft = c - 1
	a8 = Fn17080(m, av)
	a = m.M
	c = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	if a8 == 0 {
		goto f1
	}
	if S <= 0 {
		goto aj
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if S < f7 {
		goto f2
	}
	cz = f7
f3:
	if cz < av {
		goto f4
	}
	cA = av
f5:
	if cA == 0 {
		goto aj
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	base.MemoryCopy(m, a8, kV, cA)
aj:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if kW != 0 {
		goto f6
	}
f7:
	kZ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(kZ)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a8
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cB = k0
	f8 = a8
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cB + 1
	k1 = 112
	*(*uint8)(unsafe.Add(a, uint32(cB+f8))) = uint8(k1)
ai:
	cC = f3 - 7
	if 13 < cC {
		f3 = cC
		goto fV
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cD = cC - 7
	y = k3
f9:
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if y < f9 {
		goto ga
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if k5 == 0 {
		goto h
	}
	ga = f9 << 1
	gb = y + 2
	if gb < ga {
		goto gb
	}
	cE = gb
gc:
	if cE <= 200 {
		goto gd
	}
	aw = cE
ge:
	m.StepsLeft = c - 1
	a9 = Fn17080(m, aw)
	a = m.M
	c = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	if a9 == 0 {
		goto gf
	}
	if y <= 0 {
		goto ak
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if y < gc {
		goto gg
	}
	cF = gc
gh:
	if cF < aw {
		goto gi
	}
	cG = aw
gj:
	if cG == 0 {
		goto ak
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	base.MemoryCopy(m, a9, k7, cG)
ak:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	if k8 != 0 {
		goto gk
	}
gl:
	lb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(lb)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a9
	lc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cH = lc
	gd = a9
gm:
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cH + ge
	if uint32(v) < 2 {
		goto gn
	}
	gf = 13 - cD
gp:
	ld = gf << 4
	*(*uint8)(unsafe.Add(a, uint32(cH+gd))) = uint8(ld)
	goto h
fS:
	f2 = 0
	if f1 == f2 {
		gt = v
		bd = f
		z = f2
		goto do
	}
	goto fT
fU:
	cD = f - 1
	y = f1
	goto f9
f1:
	k2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(k2)
	goto ai
fW:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cB = S
	f8 = kS
	goto f8
fX:
	cy = f5
	goto fY
fZ:
	av = 200
	goto f0
f2:
	cz = S
	goto f3
f4:
	cA = cz
	goto f5
f6:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+196))
	m.StepsLeft = c - 1
	Fn17082(m, kX)
	a = m.M
	c = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto f7
gf:
	le = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(le)
	goto h
ga:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cH = y
	gd = k4
	goto gm
gb:
	cE = ga
	goto gc
gd:
	aw = 200
	goto ge
gg:
	cF = y
	goto gh
gi:
	cG = cF
	goto gj
gk:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	m.StepsLeft = c - 1
	Fn17082(m, k9)
	a = m.M
	c = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	goto gl
gn:
	gf = cD + ge
	goto gp
cV:
	gm = f - 1
	goto da
c2:
	lp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(lp)
	goto N
cX:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cL = T
	gl = lf
	goto c9
cY:
	cI = gi
	goto cZ
c0:
	ax = 200
	goto c1
c3:
	cJ = T
	goto c4
c5:
	cK = cJ
	goto c6
c7:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	m.StepsLeft = c - 1
	Fn17082(m, lk)
	a = m.M
	c = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	goto c8
dg:
	lA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(lA)
	goto r
db:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cQ = U
	gs = lq
	goto dn
dc:
	cN = gp
	goto dd
de:
	ay = 200
	goto df
dh:
	cO = U
	goto di
dj:
	cP = cO
	goto dk
dl:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	m.StepsLeft = c - 1
	Fn17082(m, lv)
	a = m.M
	c = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto dm
dp:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cU = z
	gy = lC
	goto dB
dq:
	cR = gv
	goto dr
ds:
	az = 200
	goto dt
dv:
	cS = z
	goto dw
dx:
	cT = cS
	goto dy
dz:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	m.StepsLeft = c - 1
	Fn17082(m, lH)
	a = m.M
	c = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto dA
dC:
	k = e + 1
	goto b
u:
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(hy)
	k = hy
	goto b
i:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if 1280 < uint32(h) {
		goto gq
	}
	bo = h
gr:
	hr = bo & 63
	if hr != 0 {
		goto gs
	}
	dC = 1
gt:
	if ae+dC <= hq {
		goto gu
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if ni == 0 {
		goto gv
	}
	hs = 1
	ht = hq << (uint(hs) % 32)
	hu = ae + dC<<(uint(hs)%32)
	if hu < ht {
		goto gw
	}
	dD = hu
gx:
	if dD <= 200 {
		goto gy
	}
	aI = dD
gz:
	m.StepsLeft = c - 1
	bp = Fn17080(m, aI)
	a = m.M
	c = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if bp == 0 {
		goto u
	}
	if ae <= 0 {
		goto al
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ae < hv {
		goto gA
	}
	dE = hv
gB:
	if dE < aI {
		goto gC
	}
	dF = aI
gD:
	if dF == 0 {
		goto al
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bp, nk, dF)
al:
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if nl != 0 {
		goto gE
	}
gF:
	no = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(no)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	np = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dG = np
	hw = bp
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dG + 1
	nq = int32(uint32(bo) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dG+hw))) = uint8(nq)
	dH = 0
	if hr == dH {
		k = dH
		goto b
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hx + 1
	nr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*uint8)(unsafe.Add(a, uint32(hx+nr))) = uint8(bo)
	k = dH
	goto b
dD:
	if e == 0 {
		goto i
	}
	if e < 98 {
		goto gH
	}
	gz = e + 96
gI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V < gA {
		goto gJ
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if lN == 0 {
		goto am
	}
	gB = gA << 1
	gC = V + 2
	if gC < gB {
		goto gK
	}
	cV = gC
gL:
	if cV <= 200 {
		goto gM
	}
	aA = cV
gN:
	m.StepsLeft = c - 1
	bf = Fn17080(m, aA)
	a = m.M
	c = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	if bf == 0 {
		goto gO
	}
	if V <= 0 {
		goto an
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V < gD {
		goto gP
	}
	cW = gD
gQ:
	if cW < aA {
		goto gR
	}
	cX = aA
gS:
	if cX == 0 {
		goto an
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bf, lP, cX)
an:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if lQ != 0 {
		goto gT
	}
gU:
	lT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(lT)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	lU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cY = lU
	gE = bf
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY + 1
	lV = 101
	*(*uint8)(unsafe.Add(a, uint32(cY+gE))) = uint8(lV)
am:
	cZ = gz - 97
	if 193 < cZ {
		gz = cZ
		goto gI
	}
	c0 = cZ - 97
gW:
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W < gF {
		goto gX
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if lY == 0 {
		goto i
	}
	gG = gF << 1
	gH = W + 2
	if gH < gG {
		goto gY
	}
	c1 = gH
gZ:
	if c1 <= 200 {
		goto g0
	}
	aB = c1
g1:
	m.StepsLeft = c - 1
	bg = Fn17080(m, aB)
	a = m.M
	c = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	if bg == 0 {
		goto g2
	}
	if W <= 0 {
		goto ao
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W < gI {
		goto g3
	}
	c2 = gI
g4:
	if c2 < aB {
		goto g5
	}
	c3 = aB
g6:
	if c3 == 0 {
		goto ao
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bg, l8, c3)
ao:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if l9 != 0 {
		goto g7
	}
g8:
	mc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(mc)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	md = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c4 = md
	gJ = bg
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4 + 1
	if uint32(h) < 1280 {
		goto ha
	}
	gK = 197 - c0
hb:
	*(*uint8)(unsafe.Add(a, uint32(c4+gJ))) = uint8(gK)
	goto i
gH:
	c0 = e - 1
	goto gW
gO:
	lW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(lW)
	goto am
gJ:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cY = V
	gE = lM
	goto gV
gK:
	cV = gB
	goto gL
gM:
	aA = 200
	goto gN
gP:
	cW = V
	goto gQ
gR:
	cX = cW
	goto gS
gT:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17082(m, lR)
	a = m.M
	c = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	goto gU
g2:
	me = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(me)
	goto i
gX:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c4 = W
	gJ = lX
	goto g9
gY:
	c1 = gG
	goto gZ
g0:
	aB = 200
	goto g1
g3:
	c2 = W
	goto g4
g5:
	c3 = c2
	goto g6
g7:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17082(m, ma)
	a = m.M
	c = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	goto g8
ha:
	gK = c0 + 5
	goto hb
j:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if 1280 < uint32(h) {
		goto hc
	}
	bm = h
hd:
	hj = bm & 63
	if hj != 0 {
		goto he
	}
	dw = 1
hf:
	if ad+dw <= hi {
		goto hg
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if m7 == 0 {
		goto hh
	}
	hk = 1
	hl = hi << (uint(hk) % 32)
	hm = ad + dw<<(uint(hk)%32)
	if hm < hl {
		goto hi
	}
	dx = hm
hj:
	if dx <= 200 {
		goto hk
	}
	aH = dx
hl:
	m.StepsLeft = c - 1
	bn = Fn17080(m, aH)
	a = m.M
	c = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if bn == 0 {
		goto u
	}
	if ad <= 0 {
		goto ap
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad < hn {
		goto hm
	}
	dy = hn
hn:
	if dy < aH {
		goto ho
	}
	dz = aH
hp:
	if dz == 0 {
		goto ap
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bn, m9, dz)
ap:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if na != 0 {
		goto hq
	}
hr:
	nd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(nd)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	ne = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dA = ne
	ho = bn
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dA + 1
	nf = int32(uint32(bm) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dA+ho))) = uint8(nf)
	dB = 0
	if hj == dB {
		k = dB
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hp + 1
	ng = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*uint8)(unsafe.Add(a, uint32(hp+ng))) = uint8(bm)
	k = dB
	goto b
dE:
	if e == 0 {
		goto j
	}
	if e < 34 {
		goto ht
	}
	gL = e + 32
hu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X < gM {
		goto hv
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if mg == 0 {
		goto aq
	}
	gN = gM << 1
	gO = X + 2
	if gO < gN {
		goto hw
	}
	c5 = gO
hx:
	if c5 <= 200 {
		goto hy
	}
	aC = c5
hz:
	m.StepsLeft = c - 1
	bh = Fn17080(m, aC)
	a = m.M
	c = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	if bh == 0 {
		goto hA
	}
	if X <= 0 {
		goto ar
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X < gP {
		goto hB
	}
	c6 = gP
hC:
	if c6 < aC {
		goto hD
	}
	c7 = aC
hE:
	if c7 == 0 {
		goto ar
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bh, mi, c7)
ar:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if mj != 0 {
		goto hF
	}
hG:
	mm = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(mm)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	mn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c8 = mn
	gQ = bh
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c8 + 1
	mo = 37
	*(*uint8)(unsafe.Add(a, uint32(c8+gQ))) = uint8(mo)
aq:
	c9 = gL - 33
	if 65 < c9 {
		gL = c9
		goto hu
	}
	da = c9 - 33
hI:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y < gR {
		goto hJ
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	if mr == 0 {
		goto j
	}
	gS = gR << 1
	gT = Y + 2
	if gT < gS {
		goto hK
	}
	db = gT
hL:
	if db <= 200 {
		goto hM
	}
	aD = db
hN:
	m.StepsLeft = c - 1
	bi = Fn17080(m, aD)
	a = m.M
	c = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if bi == 0 {
		goto hO
	}
	if Y <= 0 {
		goto as
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Y < gU {
		goto hP
	}
	dc = gU
hQ:
	if dc < aD {
		goto hR
	}
	dd = aD
hS:
	if dd == 0 {
		goto as
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryCopy(m, bi, mt, dd)
as:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if mu != 0 {
		goto hT
	}
hU:
	mx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(mx)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi
	my = *(*int32)(unsafe.Add(a, uint32(b)+128))
	de = my
	gV = bi
hV:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = de + 1
	if uint32(h) < 1280 {
		goto hW
	}
	gW = 69 - da
hX:
	*(*uint8)(unsafe.Add(a, uint32(de+gV))) = uint8(gW)
	goto j
ht:
	da = e - 1
	goto hI
hA:
	mp = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(mp)
	goto aq
hv:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c8 = X
	gQ = mf
	goto hH
hw:
	c5 = gN
	goto hx
hy:
	aC = 200
	goto hz
hB:
	c6 = X
	goto hC
hD:
	c7 = c6
	goto hE
hF:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17082(m, mk)
	a = m.M
	c = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	goto hG
hO:
	mz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(mz)
	goto j
hJ:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	de = Y
	gV = mq
	goto hV
hK:
	db = gS
	goto hL
hM:
	aD = 200
	goto hN
hP:
	dc = Y
	goto hQ
hR:
	dd = dc
	goto hS
hT:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17082(m, mv)
	a = m.M
	c = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	goto hU
hW:
	gW = da + 5
	goto hX
dF:
	df = h ^ 49152
	if uint32(df) < 50432 {
		goto hY
	}
	gX = df
hZ:
	Z = gX
	goto R
hY:
	gX = df - 16384
	goto hZ
dG:
	dl = e - 1
	goto dV
dN:
	mK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(mK)
	goto S
dI:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dj = aa
	g3 = mA
	goto dU
dJ:
	dg = g0
	goto dK
dL:
	aE = 200
	goto dM
dO:
	dh = aa
	goto dP
dQ:
	di = dh
	goto dR
dS:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17082(m, mF)
	a = m.M
	c = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	goto dT
d1:
	mU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(mU)
	goto t
dW:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dp = ab
	g8 = mL
	goto d8
dX:
	dm = g5
	goto dY
dZ:
	aF = 200
	goto d0
d2:
	dn = ab
	goto d3
d4:
	do = dn
	goto d5
d6:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17082(m, mQ)
	a = m.M
	c = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto d7
d9:
	g9 = dl + 133
	goto ea
eb:
	dq = 2
	goto ec
ed:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	du = ac
	hg = mV
	goto ep
ee:
	k = 0
	goto b
ef:
	dr = hd
	goto eg
eh:
	aG = 200
	goto ei
ej:
	ds = ac
	goto ek
el:
	dt = ds
	goto em
en:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17082(m, m0)
	a = m.M
	c = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto eo
hc:
	bm = h + 16384
	goto hd
he:
	dw = 2
	goto hf
hg:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dA = ad
	ho = m6
	goto hs
hh:
	k = 0
	goto b
hi:
	dx = hl
	goto hj
hk:
	aH = 200
	goto hl
hm:
	dy = ad
	goto hn
ho:
	dz = dy
	goto hp
hq:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17082(m, nb)
	a = m.M
	c = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto hr
gq:
	bo = h + 49152
	goto gr
gs:
	dC = 2
	goto gt
gu:
	nh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dG = ae
	hw = nh
	goto gG
gv:
	k = 0
	goto b
gw:
	dD = ht
	goto gx
gy:
	aI = 200
	goto gz
gA:
	dE = ae
	goto gB
gC:
	dF = dE
	goto gD
gE:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17082(m, nm)
	a = m.M
	c = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto gF
eq:
	B = j + 1
	goto g
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah < hN {
		goto h0
	}
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if nZ == 0 {
		goto h1
	}
	hO = hN << 1
	hP = ah + 2
	if hP < hO {
		goto h2
	}
	dU = hP
h3:
	if dU <= 200 {
		goto h4
	}
	aL = dU
h5:
	m.StepsLeft = c - 1
	bt = Fn17080(m, aL)
	a = m.M
	c = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if bt == 0 {
		goto h6
	}
	if ah <= 0 {
		goto at
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ah < hQ {
		goto h7
	}
	dV = hQ
h8:
	if dV < aL {
		goto h9
	}
	dW = aL
ia:
	if dW == 0 {
		goto at
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bt, n1, dW)
at:
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if n2 != 0 {
		goto ib
	}
ic:
	n5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(n5)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bt
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hR = bt
	dX = n6
id:
	hS = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dX + hS
	if bq == 256 {
		goto ie
	}
	hT = int32(uint32(d)>>6) | 252
ig:
	*(*uint8)(unsafe.Add(a, uint32(hR+dX))) = uint8(hT)
h1:
	B = 0
	goto g
es:
	nX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(nX)
	B = j
	goto g
W:
	if j == 0 {
		goto k
	}
	if j < 114 {
		goto ih
	}
	hB = j + 112
ii:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if af < hC {
		goto ij
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if nD == 0 {
		goto au
	}
	hD = hC << 1
	hE = af + 2
	if hE < hD {
		goto ik
	}
	dK = hE
il:
	if dK <= 200 {
		goto im
	}
	aJ = dK
in:
	m.StepsLeft = c - 1
	br = Fn17080(m, aJ)
	a = m.M
	c = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if br == 0 {
		goto io
	}
	if af <= 0 {
		goto av
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if af < hF {
		goto ip
	}
	dL = hF
iq:
	if dL < aJ {
		goto ir
	}
	dM = aJ
is:
	if dM == 0 {
		goto av
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, br, nF, dM)
av:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nG != 0 {
		goto it
	}
iu:
	nJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(nJ)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	nK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dN = nK
	hG = br
iv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN + 1
	nL = 140
	*(*uint8)(unsafe.Add(a, uint32(dN+hG))) = uint8(nL)
au:
	dO = hB - 113
	if 225 < dO {
		hB = dO
		goto ii
	}
	dP = dO - 113
iw:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag < hH {
		goto ix
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if nO == 0 {
		goto k
	}
	hI = hH << 1
	hJ = ag + 2
	if hJ < hI {
		goto iy
	}
	dQ = hJ
iz:
	if dQ <= 200 {
		goto iA
	}
	aK = dQ
iB:
	m.StepsLeft = c - 1
	bs = Fn17080(m, aK)
	a = m.M
	c = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if bs == 0 {
		goto iC
	}
	if ag <= 0 {
		goto aw
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag < hK {
		goto iD
	}
	dR = hK
iE:
	if dR < aK {
		goto iF
	}
	dS = aK
iG:
	if dS == 0 {
		goto aw
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, bs, nQ, dS)
aw:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if nR != 0 {
		goto iH
	}
iI:
	nU = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(nU)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	nV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dT = nV
	hL = bs
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dT + 1
	if bq == 256 {
		goto iK
	}
	hM = 252 - dP
iL:
	*(*uint8)(unsafe.Add(a, uint32(dT+hL))) = uint8(hM)
	goto k
er:
	nu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hz = nu
	dJ = 0
	goto ev
et:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn17082(m, ny)
	a = m.M
	c = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	goto eu
ih:
	dP = j - 1
	goto iw
io:
	nM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(nM)
	goto au
ij:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dN = af
	hG = nC
	goto iv
ik:
	dK = hD
	goto il
im:
	aJ = 200
	goto in
ip:
	dL = af
	goto iq
ir:
	dM = dL
	goto is
it:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn17082(m, nH)
	a = m.M
	c = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	goto iu
iC:
	nW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(nW)
	goto k
ix:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dT = ag
	hL = nN
	goto iJ
iy:
	dQ = hI
	goto iz
iA:
	aK = 200
	goto iB
iD:
	dR = ag
	goto iE
iF:
	dS = dR
	goto iG
iH:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn17082(m, nS)
	a = m.M
	c = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	goto iI
iK:
	hM = dP + 28
	goto iL
h6:
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(hU)
	B = hU
	goto g
h0:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hR = nY
	dX = ah
	goto id
h2:
	dU = hO
	goto h3
h4:
	aL = 200
	goto h5
h7:
	dV = ah
	goto h8
h9:
	dW = dV
	goto ia
ib:
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn17082(m, n3)
	a = m.M
	c = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	goto ic
ie:
	hT = hS
	goto ig
bT:
	n8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+8))
	m.StepsLeft = c - 1
	oa = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, l5, 2)
	a = m.M
	c = m.StepsLeft
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	if oa == 0 {
		goto c
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	m.StepsLeft = c - 1
	Fn17769(m, l3, 1)
	a = m.M
	c = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+136))
	of = *(*int32)(unsafe.Add(a, uint32(b)+188))
	og = *(*int32)(unsafe.Add(a, uint32(l3)))
	oh = *(*int32)(unsafe.Add(a, uint32(og)+8))
	m.StepsLeft = c - 1
	m.T0[oh].(func(*base.Module, int32, int32, int32))(m, l3, oe, of-1)
	a = m.M
	c = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	dY = oc & 1
	goto bU
bW:
	hY = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 0 < hY {
		goto iM
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	oq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if oq <= d2 {
		goto iN
	}
	hZ = d2
iO:
	ow = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ox = int32(uint32(hX&240)>>4) | d1
	*(*uint8)(unsafe.Add(a, uint32(hZ+ow))) = uint8(ox)
iP:
	oy = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = oy + 1
iQ:
	d3 = 0
	goto bX
iM:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = hY - 1
	goto iQ
iN:
	or = *(*int32)(unsafe.Add(a, uint32(l3)))
	os = *(*int32)(unsafe.Add(a, uint32(or)+24))
	m.StepsLeft = c - 1
	ot = m.T0[os].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, d2)
	a = m.M
	c = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	if ot == 0 {
		goto iP
	}
	ov = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hZ = ov
	goto iO
bY:
	oA = *(*int32)(unsafe.Add(a, uint32(l5)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+8))
	m.StepsLeft = c - 1
	oC = m.T0[oB].(func(*base.Module, int32, int32) int32)(m, l5, 4)
	a = m.M
	c = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	if oC == 0 {
		goto c
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+132)))
	m.StepsLeft = c - 1
	Fn17769(m, l3, 1)
	a = m.M
	c = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	oI = *(*int32)(unsafe.Add(a, uint32(l3)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+8))
	m.StepsLeft = c - 1
	m.T0[oJ].(func(*base.Module, int32, int32, int32))(m, l3, oG, oH-1)
	a = m.M
	c = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	d4 = oE & aM
	goto bZ
b0:
	oL = *(*int32)(unsafe.Add(a, uint32(l5)))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+8))
	m.StepsLeft = c - 1
	oN = m.T0[oM].(func(*base.Module, int32, int32) int32)(m, l5, 5)
	a = m.M
	c = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if oN == 0 {
		goto c
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	m.StepsLeft = c - 1
	Fn17769(m, l3, 1)
	a = m.M
	c = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	oT = *(*int32)(unsafe.Add(a, uint32(l3)))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+8))
	m.StepsLeft = c - 1
	m.T0[oU].(func(*base.Module, int32, int32, int32))(m, l3, oR, oS-1)
	a = m.M
	c = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	h2 = oP & d4
	goto b1
bN:
	oY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.StepsLeft = c - 1
	Fn17082(m, oY)
	a = m.M
	c = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	goto bO
bP:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn17082(m, o1)
	a = m.M
	c = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto bQ
bR:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	m.StepsLeft = c - 1
	Fn17082(m, o4)
	a = m.M
	c = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto H
	goto H
}
func Fn19603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var gM, cQ, gN, gO, D, E, oA, cR, oB, gP, gQ, cS, cT, gR, gS, oC int32
	var oD, oE, oF, oG, oH, gT, gU, cU, bB, oI, aU, b, j, F, aV, d int32
	var f, gV, gW, gX, bC, oJ, cV, ad, y, oK, cW, aF, ae, G, oL, cX int32
	var oM, gY, gZ, cY, cZ, g0, g1, oN, oO, oP, oQ, oR, c0, g2, oS, c1 int32
	var g3, af, H, oT, c2, oU, g4, g5, c3, c4, g6, g7, oV, oW, oX, oY int32
	var oZ, c5, g8, g9, o0, c6, bD, o1, ag, I, o2, c7, o3, ha, hb, c8 int32
	var c9, hc, hd, o4, o5, o6, o7, o8, da, he, o9, db, hf, ah, J, pa int32
	var dc, pb, hg, hh, dd, de, hi, hj, pc, pd, pe, pf, pg, df, hk, ph int32
	var hl, dg, aW, pi, aG, pj, o, K, pk, dh, pl, hm, hn, di, dj, ho int32
	var hp, pm, pn, po, pp, pq, pr, hq, hr, dk, hs, bE, ps, aX, ht, hu int32
	var dl, pt, bF, dm, pu, hv, dn, hw, aH, hx, bG, pv, hy, hz, aY, q int32
	var pw, bH, do, dp, e, aZ, dq, px, hA, hB, py, hC, bI, dr, hD, hE int32
	var ds, hF, hG, pz, dt, du, hH, pA, hI, pB, hJ, a0, hK, bJ, pC, hL int32
	var hM, pD, hN, bK, dv, hO, hP, hQ, hR, dw, hS, pE, pF, bL, dx, dy int32
	var hT, bM, hU, L, pG, pH, pI, dz, hV, hW, dA, hX, ai, pJ, dB, dC int32
	var dD, pK, dE, dF, dG, dH, hY, dI, dJ, dK, hZ, dL, h0, h1, h2, bN int32
	var dM, h3, pL, pM, aj, N, pN, dN, pO, h4, h5, dO, dP, h6, h7, pP int32
	var pQ, pR, pS, pT, h8, dQ, pU, a1, pV, bO, h9, ia, ib, pW, dR, ic int32
	var id, pX, ie, pY, ig, a2, dS, ih, pZ, dT, dU, ii, ij, ik, p0, il int32
	var p1, im, bP, dV, p2, in, p3, p4, p5, bQ, io, ip, iq, p6, dW, ir int32
	var is, p7, it, p8, iu, a3, dX, iv, p9, dY, dZ, iw, ix, iy, qa, iz int32
	var qb, iA, bR, d0, qc, qd, bS, iB, iC, iD, qe, d1, iE, iF, qf, iG int32
	var qg, iH, a4, d2, iI, qh, d3, d4, iJ, iK, iL, qi, iM, qj, iN, bT int32
	var d5, qk, iO, d6, ql, bU, d7, qm, iP, d8, iQ, aI, iR, bV, qn, iS int32
	var iT, a5, iU, bW, qo, d9, ea, a6, eb, qp, iV, iW, qq, iX, bX, ec int32
	var iY, iZ, ed, i0, i1, qr, ee, ef, i2, qs, i3, qt, i4, a7, i5, bY int32
	var qu, i6, i7, qv, i8, bZ, eg, i9, ja, jb, jc, eh, jd, qw, ei, qx int32
	var je, jf, qy, b0, jg, jh, ji, qz, ej, jj, jk, qA, jl, qB, jm, a8 int32
	var ek, jn, qC, el, em, jo, jp, jq, qD, jr, qE, js, b1, en, qF, jt int32
	var ju, eo, qG, b2, qH, jv, qI, g, qJ, ep, aJ, qK, jw, eq, er, qL int32
	var es, aK, jx, et, qM, b3, qN, jy, qO, z, qP, eu, ev, a9, qQ, b4 int32
	var jz, ew, ex, qR, ey, ez, jA, jB, qS, jC, qT, jD, b5, eA, qU, qV int32
	var jE, aL, qW, b6, jF, jG, jH, qX, eB, jI, jJ, qY, jK, qZ, jL, ba int32
	var eC, jM, q0, eD, eE, jN, jO, jP, q1, jQ, q2, jR, b7, eF, q3, eG int32
	var q4, b8, jS, jT, jU, q5, eH, jV, jW, q6, jX, q7, jY, bb, eI, jZ int32
	var q8, eJ, eK, j0, j1, j2, q9, j3, ra, j4, b9, eL, rb, r, rc, eM int32
	var ak, rd, al, re, j5, rf, j6, rg, j7, rh, j8, ri, j9, rj, s, t int32
	var rk, eN, am, rl, an, rm, ka, rn, kb, ro, kc, rp, kd, rq, ke, rr int32
	var u, eO, rs, rt, v, ru, eP, ao, rv, ap, rw, kf, rx, kg, ry, kh int32
	var rz, ki, rA, kj, rB, p, kk, w, rC, eQ, aq, rD, ar, rE, kl, rF int32
	var km, rG, kn, rH, ko, rI, kp, rJ, x, rK, rL, rM, kq, k, rN, eR int32
	var O, kr, rO, P, rP, ks, rQ, kt, rR, ku, rS, kv, rT, kw, rU, kx int32
	var rV, i, rW, rX, ky, kz, kA, rY, rZ, kB, r0, r1, A, kC, r2, ca int32
	var r3, kD, eS, r4, cb, eT, r5, kE, eU, kF, aM, kG, cc, r6, kH, kI int32
	var bc, kJ, cd, r7, ce, bd, be, r8, kK, r9, kL, l, cf, sa, kM, eV int32
	var bf, aN, kN, eW, Q, sb, cg, kO, kP, kQ, sc, eX, kR, kS, sd, kT int32
	var se, kU, bg, eY, kV, sf, eZ, e0, kW, kX, kY, sg, kZ, sh, k0, ch int32
	var e1, si, sj, k1, sk, sl, ci, k2, e2, e3, sm, k3, e4, k4, aO, k5 int32
	var cj, sn, k6, k7, bh, k8, ck, so, e5, e6, sp, k9, e7, sq, as, R int32
	var sr, e8, ss, la, lb, e9, fa, lc, ld, st, su, sv, sw, sx, fb, le int32
	var sy, fc, lf, at, sz, sA, sB, fd, fe, sC, lg, sD, sE, sF, sG, lh int32
	var li, ff, sH, cl, sI, lj, sJ, fg, sK, fh, cm, sL, cn, lk, ll, lm int32
	var sM, fi, ln, lo, sN, lp, sO, lq, bi, fj, lr, sP, fk, fl, ls, lt int32
	var lu, lv, sQ, lw, sR, lx, co, fm, sS, ly, bj, lz, aP, fn, sT, lA int32
	var lB, sU, lC, cp, fo, lD, lE, fp, lF, lG, sV, fq, fr, lH, sW, lI int32
	var sX, lJ, bk, lK, cq, sY, lL, lM, sZ, lN, cr, fs, lO, lP, lQ, lR int32
	var ft, lS, s0, cs, au, s1, ct, lT, lU, lV, s2, fu, lW, lX, s3, lY int32
	var s4, lZ, bl, fv, l7, s5, fw, fx, l8, l9, ma, s6, mb, s7, mc, cu int32
	var fy, s8, fz, s9, ta, tb, md, h, fA, tc, cv, td, B, me, cw, mf int32
	var te, fB, C, av, mg, S, mh, aw, mi, aQ, tf, mj, mk, ml, bm, mm int32
	var fC, tg, mn, fD, th, mo, cx, mp, mq, fE, mr, ti, fF, ms, mt, mu int32
	var fG, cy, mv, tj, mw, mx, cz, fH, tk, cA, my, mz, mA, tl, fI, mB int32
	var mC, tm, mD, tn, mE, bn, fJ, mF, to, fK, fL, mG, mH, mI, mJ, tp int32
	var mK, tq, mL, cB, fM, tr, mM, ts, cC, mN, mO, mP, tt, fN, mQ, mR int32
	var tu, mS, tv, mT, bo, fO, mU, tw, fP, fQ, mV, mW, mX, mY, tx, mZ int32
	var ty, m0, cD, fR, tz, tA, ax, T, tB, fS, tC, m1, m2, fT, fU, m3 int32
	var m4, tD, tE, tF, tG, tH, m5, fV, tI, bp, m6, tJ, tK, ay, az, aR int32
	var aA, fW, m7, tL, fX, bq, fY, tM, m8, m9, tN, na, cE, fZ, nb, nc int32
	var f0, nd, ne, tO, f1, f2, nf, tP, ng, tQ, nh, br, ni, cF, tR, nj int32
	var nk, tS, nl, cG, f3, nm, nn, no, np, f4, nq, tT, bs, bt, aS, U int32
	var nr, V, tU, tV, f5, tW, ns, nt, f6, f7, nu, nv, tX, tY, tZ, t0 int32
	var t1, t2, f8, nw, nx, bu, n, ny, W, nz, X, t3, f9, t4, nA, nB int32
	var ga, gb, nC, nD, t5, t6, t7, t8, t9, ua, gc, nE, nF, bv, ub, uc int32
	var ud, nG, ue, nH, nI, uf, cH, ug, cI, nJ, gd, ge, uh, gf, gg, nK int32
	var nL, ui, nM, uj, nN, cJ, gh, uk, nO, bw, gi, cK, nP, ul, nQ, nR int32
	var nS, gj, nT, nU, nV, bx, nW, gk, um, nX, gl, un, nY, cL, nZ, n0 int32
	var gm, n1, uo, gn, n2, n3, n4, gp, cM, n5, up, n6, n7, cN, cO, aB int32
	var uq, gq, n8, ur, n9, us, ut, aC, Y, uu, gr, uv, oa, ob, gs, gt int32
	var oc, od, uw, ux, uy, uz, uA, gu, oe, uB, gv, of, uC, aD, Z, uD int32
	var gw, uE, og, oh, gx, gy, oi, oj, uF, uG, uH, uI, uJ, gz, ok, uK int32
	var gA, uL, ol, cP, uM, aE, aa, uN, gB, uO, om, on, gC, gD, oo, op int32
	var uP, uQ, uR, uS, uT, gE, oq, uU, gF, uV, uW, gG, ab, gH, ac, uX int32
	var gI, uY, or, os, gJ, gK, ot, ou, uZ, u0, u1, u2, u3, u4, gL, ov int32
	var ow, by, ox, bz, oy, u5, aT, oz, u6, bA int32
	gM = l2
	cQ = l3
	gN = 0
	gO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if gN < gO {
		bA = gN
		goto m
	}
	if 1024 <= cQ {
		goto aY
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	oA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if D < oA {
		goto aZ
	}
	if D <= 0 {
		goto K
	}
	m.StepsLeft = c - 1
	cR = Fn17080(m, D<<5)
	a = m.M
	c = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if cR == 0 {
		goto K
	}
	gP = *(*int32)(unsafe.Add(a, uint32(E)))
	gQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if D < gQ {
		goto a0
	}
	cS = gQ
a1:
	cT = D << 1
	if cS < cT {
		goto a2
	}
	gR = cT
a3:
	gS = gR << 4
	if gS != 0 {
		goto a4
	}
a5:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if oC != 0 {
		goto a6
	}
a7:
	oE = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(oE)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	oF = *(*int32)(unsafe.Add(a, uint32(l6)))
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	gT = oF
	gU = oG
	cU = oH
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cU + 1
	bB = 0
	oI = *(*int32)(unsafe.Add(a, uint32(gU)))
	aU = oI + cU<<4
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bB
	*(*uint16)(unsafe.Add(a, uint32(aU)+10)) = uint16(cQ)
	*(*uint16)(unsafe.Add(a, uint32(aU)+8)) = uint16(gM)
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB
	if bB < gT {
		bA = bB
		goto m
	}
	b = l0
	j = l1 + gM
	F = cQ
	aV = l4
	d = l5
	f = l6
	gV = D
	gW = base.B2i32(l4 == 3) | base.B2i32(l4 == 5)
	gX = l0 + 14
	bC = l0 + 8
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cV = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if cV < 0 {
		goto ba
	}
	ad = cV >> 5
bb:
	if j < ad {
		goto bc
	}
	if F <= 0 {
		goto bd
	}
	if base.B2i32(F != 1)|base.B2i32(aV != 2) == 0 {
		goto be
	}
bf:
	cH = 0
	ug = m.G0
	cI = ug - 16
	m.G0 = cI
	if d != 0 {
		goto bg
	}
bh:
	m.G0 = cI + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	m.StepsLeft = c
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	m.StepsLeft = c
	return 0
K:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	m.StepsLeft = c
	return 0
m:
	m.StepsLeft = c
	return bA
aY:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8
	m.StepsLeft = c
	return 0
aZ:
	gT = gO
	gU = E
	cU = D
	goto a8
a:
	m.StepsLeft = c
	return 0
a0:
	cS = D
	goto a1
a2:
	gR = cS
	goto a3
a4:
	base.MemoryCopy(m, cR, gP, gS)
	goto a5
a6:
	m.StepsLeft = c - 1
	Fn17082(m, gP)
	a = m.M
	c = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	goto a7
bi:
	bA = oz
	goto m
j:
	oz = 0
	u6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if u6 <= oz {
		j = aT
		goto a9
	}
	goto bi
L:
	u5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(u5)
	aT = ad
	goto j
M:
	if aV == 2 {
		goto bj
	}
	oy = y
bk:
	m.StepsLeft = c
	return oy
n:
	aT = bz
	goto j
N:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(gH+gV<<4)+12)) = ac
	uX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uX <= ac {
		goto bl
	}
	gL = ac
	ov = gH
bm:
	ow = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gL + ow
	by = ov + gL<<4
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = ox
	*(*uint16)(unsafe.Add(a, uint32(by)+10)) = uint16(F)
	*(*uint16)(unsafe.Add(a, uint32(by)+8)) = uint16(ox)
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(by))) = ow
bn:
	bA = j
	goto m
O:
	bw = y
	gi = nO
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if gi == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	gG = bw
Q:
	bw = gG
	gi = 0
	goto P
R:
	nO = 1
	goto O
S:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto M
T:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto L
ba:
	ad = oJ
	goto bb
bc:
	y = j + 1
	if uint32(ad) <= uint32(j) {
		bz = y
		goto n
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cV&2 != 0 {
		goto bp
	}
	cW = oK
bq:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(cW+j<<1))))
	if aF == 39 {
		goto br
	}
	hf = 0
	if base.B2i32(gW == hf)|base.B2i32(aF != 35) == hf {
		goto bs
	}
	if aF == 123 {
		goto bt
	}
	ny = 0
	if base.B2i32(aF == 125)&base.B2i32(ny < F)|base.B2i32(aV == 2)&base.B2i32(aF == 124) == ny {
		bz = y
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nz = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(nz+gV<<4)+12)) = X
	t3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if t3 <= X {
		goto bu
	}
	gc = X
	nE = nz
bv:
	nF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gc + nF
	bv = nE + gc<<4
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(bv)+10)) = uint16(F)
	ub = base.B2i32(aV != 2) | base.B2i32(aF != 125)
	*(*uint16)(unsafe.Add(a, uint32(bv)+8)) = uint16(ub)
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(bv))) = nF
	goto M
bw:
	m.StepsLeft = c - 1
	Fn19608(m, b, 3, y, 0, 39, f)
	a = m.M
	c = m.StepsLeft
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	ud = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(ud)
	bz = y
	goto n
bp:
	cW = gX
	goto bq
br:
	if y == ad {
		goto bx
	}
	if uint32(ad) <= uint32(y) {
		bD = 65535
		goto U
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(cW+y<<1))))
	if g3 != 39 {
		bD = g3
		goto U
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if oT <= af {
		goto by
	}
	c5 = af
	g8 = H
bz:
	g9 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5 + 1
	o0 = *(*int32)(unsafe.Add(a, uint32(g8)))
	c6 = o0 + c5<<4
	*(*int64)(unsafe.Add(a, uint32(c6)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c6))) = g9
	aT = j + g9
	goto j
bx:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if oL <= ae {
		goto bA
	}
	c0 = ae
	g2 = G
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c0 + 1
	oS = *(*int32)(unsafe.Add(a, uint32(g2)))
	c1 = oS + c0<<4
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = 2555904
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(c1))) = 3
	goto L
bA:
	if ae <= 0 {
		goto T
	}
	m.StepsLeft = c - 1
	cX = Fn17080(m, ae<<5)
	a = m.M
	c = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	if cX == 0 {
		goto T
	}
	gY = *(*int32)(unsafe.Add(a, uint32(G)))
	gZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ae < gZ {
		goto bC
	}
	cY = gZ
bD:
	cZ = ae << 1
	if cY < cZ {
		goto bE
	}
	g0 = cZ
bF:
	g1 = g0 << 4
	if g1 != 0 {
		goto bG
	}
bH:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if oN != 0 {
		goto bI
	}
bJ:
	oP = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(oP)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c0 = oR
	g2 = oQ
	goto bB
bC:
	cY = ae
	goto bD
bE:
	g0 = cY
	goto bF
bG:
	base.MemoryCopy(m, cX, gY, g1)
	goto bH
bI:
	m.StepsLeft = c - 1
	Fn17082(m, gY)
	a = m.M
	c = m.StepsLeft
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	goto bJ
U:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o1 == 1 {
		goto x
	}
	switch bD - 123 {
	case 0, 2:
		goto x
	default:
	}
	if base.B2i32(aV == 2)&base.B2i32(bD == 124) != 0 {
		goto x
	}
	if gW&base.B2i32(bD == 35) == 0 {
		goto bw
	}
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if o2 <= ag {
		goto bK
	}
	da = ag
	he = I
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da + 1
	o9 = *(*int32)(unsafe.Add(a, uint32(he)))
	db = o9 + da<<4
	*(*int64)(unsafe.Add(a, uint32(db)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(db))) = 2
	nO = 0
	goto O
by:
	if af <= 0 {
		goto i
	}
	m.StepsLeft = c - 1
	c2 = Fn17080(m, af<<5)
	a = m.M
	c = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if c2 == 0 {
		goto i
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(H)))
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if af < g5 {
		goto bM
	}
	c3 = g5
bN:
	c4 = af << 1
	if c3 < c4 {
		goto bO
	}
	g6 = c4
bP:
	g7 = g6 << 4
	if g7 != 0 {
		goto bQ
	}
bR:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if oV != 0 {
		goto bS
	}
bT:
	oX = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(oX)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(H))) = c2
	oY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c5 = oZ
	g8 = oY
	goto bz
bM:
	c3 = af
	goto bN
bO:
	g6 = c3
	goto bP
bQ:
	base.MemoryCopy(m, c2, g4, g7)
	goto bR
bS:
	m.StepsLeft = c - 1
	Fn17082(m, g4)
	a = m.M
	c = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	goto bT
bK:
	if ag <= 0 {
		goto R
	}
	m.StepsLeft = c - 1
	c7 = Fn17080(m, ag<<5)
	a = m.M
	c = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	if c7 == 0 {
		goto R
	}
	ha = *(*int32)(unsafe.Add(a, uint32(I)))
	hb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ag < hb {
		goto bU
	}
	c8 = hb
bV:
	c9 = ag << 1
	if c8 < c9 {
		goto bW
	}
	hc = c9
bX:
	hd = hc << 4
	if hd != 0 {
		goto bY
	}
bZ:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if o4 != 0 {
		goto b0
	}
b1:
	o6 = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(o6)
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c9
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	da = o8
	he = o7
	goto bL
bU:
	c8 = ag
	goto bV
bW:
	hc = c8
	goto bX
bY:
	base.MemoryCopy(m, c7, ha, hd)
	goto bZ
b0:
	m.StepsLeft = c - 1
	Fn17082(m, ha)
	a = m.M
	c = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	goto b1
bs:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pa = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if pa <= ah {
		goto b2
	}
	df = ah
	hk = J
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df + 1
	ph = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = 4
	dg = ph + df<<(uint(hl)%32)
	*(*int64)(unsafe.Add(a, uint32(dg)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(dg))) = hl
	bz = y
	goto n
b2:
	if ah <= 0 {
		goto i
	}
	m.StepsLeft = c - 1
	dc = Fn17080(m, ah<<5)
	a = m.M
	c = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	if dc == 0 {
		goto i
	}
	hg = *(*int32)(unsafe.Add(a, uint32(J)))
	hh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ah < hh {
		goto b4
	}
	dd = hh
b5:
	de = ah << 1
	if dd < de {
		goto b6
	}
	hi = de
b7:
	hj = hi << 4
	if hj != 0 {
		goto b8
	}
b9:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if pc != 0 {
		goto ca
	}
cb:
	pe = 1
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(pe)
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(J))) = dc
	pf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	df = pg
	hk = pf
	goto b3
b4:
	dd = ah
	goto b5
b6:
	hi = dd
	goto b7
b8:
	base.MemoryCopy(m, dc, hg, hj)
	goto b9
ca:
	m.StepsLeft = c - 1
	Fn17082(m, hg)
	a = m.M
	c = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	goto cb
bt:
	aW = 0
	pi = m.G0
	aG = pi - 16
	m.G0 = aG
	pj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW < pj {
		n = aW
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if o < pk {
		goto cc
	}
	if o <= 0 {
		goto V
	}
	m.StepsLeft = c - 1
	dh = Fn17080(m, o<<5)
	a = m.M
	c = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	if dh == 0 {
		goto V
	}
	hm = *(*int32)(unsafe.Add(a, uint32(K)))
	hn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if o < hn {
		goto cd
	}
	di = hn
ce:
	dj = o << 1
	if di < dj {
		goto cf
	}
	ho = dj
cg:
	hp = ho << 4
	if hp != 0 {
		goto ch
	}
ci:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if pm != 0 {
		goto cj
	}
ck:
	po = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+8)) = uint8(po)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(K))) = dh
	pp = *(*int32)(unsafe.Add(a, uint32(f)))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	hq = pq
	hr = base.B2i32(pp <= 0)
	dk = pr
cl:
	hs = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk + hs
	bE = 0
	ps = *(*int32)(unsafe.Add(a, uint32(hq)))
	aX = ps + dk<<4
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bE
	*(*uint16)(unsafe.Add(a, uint32(aX)+10)) = uint16(bE)
	*(*uint16)(unsafe.Add(a, uint32(aX)+8)) = uint16(hs)
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(aX))) = 5
	if hr == bE {
		n = bE
		goto b
	}
	ht = j + 1
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	dl = base.I32_extend16_s(hu)
	if hu&17 != 0 {
		bF = 0
		goto W
	}
	if dl&2 != 0 {
		bF = b + 14
		goto W
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bF = pt
W:
	dm = bF + ht<<1
	pu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dl < 0 {
		goto cm
	}
	hv = dl >> 5
cn:
	dn = hv - ht
	if dn <= 0 {
		aY = dm
		goto q
	}
	hw = 1
	aH = dm
	hx = dn + hw
co:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if 256 <= uint32(bG) {
		goto cp
	}
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[8]))))
	if pv&4 == 0 {
		aY = aH
		goto q
	}
cq:
	hy = 1
	hz = hx - hy
	if hy < hz {
		aH = aH + 2
		hx = hz
		goto co
	}
	aY = dm + dn<<(uint(hw)%32)
q:
	q = b + 8
	pw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bH = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if bH < 0 {
		goto cr
	}
	do = bH >> 5
cs:
	dp = aY - bF
	e = dp >> 1
	if do == e {
		goto ct
	}
	if bH&17 != 0 {
		bL = 0
		goto X
	}
	if bH&2 != 0 {
		bL = b + 14
		goto X
	}
	pF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = pF
X:
	dx = dp + bL
	dy = do - e
	if dy <= 0 {
		dA = dx
		goto Y
	}
	hT = 1
	bM = dx
	hU = dy + hT
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if uint32(L) <= 255 {
		goto cv
	}
	if uint32(L) < 8206 {
		goto Z
	}
	if uint32(L) <= 12336 {
		goto cw
	}
	if 264 < uint32((L+706)&65535) {
		goto Z
	}
	dz = base.B2i32(uint32((L+443)&65535) < 65275)
aa:
	if dz != 0 {
		dA = bM
		goto Y
	}
Z:
	hV = 1
	hW = hU - hV
	if hV < hW {
		bM = bM + 2
		hU = hW
		goto cu
	}
	dA = dx + dy<<(uint(hT)%32)
Y:
	hX = dA - bL
	ai = hX >> 1
	if ai <= e {
		goto y
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dB = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dB < 0 {
		goto cx
	}
	dC = dB >> 5
cy:
	if uint32(dC) <= uint32(e) {
		goto o
	}
	dD = e + 1
	pK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dB&2 != 0 {
		goto cz
	}
	dE = pK
cA:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dp+dE))))
	if dF == 48 {
		goto cB
	}
	if 8 < uint32((dF-49)&65535) {
		goto o
	}
	dG = dF - 48
	dH = 0
cC:
	if dD < ai {
		goto cD
	}
	h2 = dH
	bN = dG
cE:
	if h2&255 != 0 {
		goto y
	}
	if bN < 0 {
		goto cF
	}
	dM = bN
cG:
	h3 = ai - e
	if base.B2i32(65535 < h3)|base.B2i32(32767 < uint32(dM)) == 0 {
		goto cH
	}
	pV = m.G0
	bO = pV - 16
	m.G0 = bO
	if d != 0 {
		goto cI
	}
cJ:
	m.G0 = bO + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	n = 0
b:
	m.G0 = aG + 16
	aT = n
	goto j
p:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nr = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(nr+o<<4)+12)) = V
	tU = *(*int32)(unsafe.Add(a, uint32(f)))
	if tU <= 0 {
		goto cK
	}
ab:
	n = aS + 1
	goto b
z:
	m.StepsLeft = c - 1
	Fn19608(m, b, 9, g, eG, 0, f)
	a = m.M
	c = m.StepsLeft
	tb = m.ExcPending
	if tb != 0 {
		goto a
	}
	if aL == 125 {
		goto cL
	}
	md = 1
	h = z + md
	fA = 0
	tc = m.G0
	cv = tc - 16
	m.G0 = cv
	td = *(*int32)(unsafe.Add(a, uint32(f)))
	if fA < td {
		bs = fA
		goto r
	}
	B = b + 8
	me = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	mf = cw >> 5
	te = base.B2i32(cw < 0)
	if cw < 0 {
		goto cM
	}
	fB = mf
cN:
	if h < fB {
		goto cO
	}
cP:
	if d != 0 {
		goto cQ
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
ac:
	bs = 0
r:
	m.G0 = cv + 16
	bt = md
	aS = bs
	goto p
ad:
	m.StepsLeft = c - 1
	s9 = Fn19612(m, b, fz, z+1, F, d, f)
	a = m.M
	c = m.StepsLeft
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	bt = fz
	aS = s9
	goto p
A:
	s1 = m.G0
	ct = s1 - 16
	m.G0 = ct
	if d != 0 {
		goto cS
	}
cT:
	m.G0 = ct + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	n = 0
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	n = aW
	goto b
cc:
	hq = K
	hr = 1
	dk = o
	goto cl
cd:
	di = o
	goto ce
cf:
	ho = di
	goto cg
ch:
	base.MemoryCopy(m, dh, hm, hp)
	goto ci
cj:
	m.StepsLeft = c - 1
	Fn17082(m, hm)
	a = m.M
	c = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto ck
cm:
	hv = pu
	goto cn
cp:
	if uint32((bG-8234)&65535) < 65508 {
		aY = aH
		goto q
	}
	if 24 <= uint32((bG-8208)&65535) {
		goto cq
	}
	aY = aH
	goto q
cr:
	do = pw
	goto cs
ct:
	if d != 0 {
		goto cU
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	n = 0
	goto b
cU:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aZ
	dq = d + 8
	px = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if hA&2 != 0 {
		goto cW
	}
	hB = px
cX:
	py = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hC = base.I32_extend16_s(hA)
	if hC < 0 {
		goto cY
	}
	bI = hC >> 5
cZ:
	if aZ < bI {
		goto c0
	}
	dr = bI
c1:
	hD = hB + dr<<1
	if dq == hD {
		goto B
	}
	hE = bI - dr
	if aZ < hE {
		goto c2
	}
	ds = hE
c3:
	if ds <= 0 {
		goto B
	}
	hF = ds << 1
	if hF == 0 {
		goto B
	}
	base.MemoryCopy(m, dq, hD, hF)
B:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dq
	hG = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(hG)
	pz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dt < hG {
		goto c4
	}
	du = dt >> 5
c5:
	if 16 <= du {
		goto c6
	}
	a0 = du
c7:
	hK = 0
	bJ = d + 40
	pC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if hL&2 != 0 {
		goto c8
	}
	hM = pC
c9:
	pD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hN = base.I32_extend16_s(hL)
	if hN < 0 {
		goto da
	}
	bK = hN >> 5
db:
	if hK < bK {
		goto dc
	}
	dv = bK
dd:
	hO = hM + dv<<1
	if bJ == hO {
		goto C
	}
	hP = bK - dv
	if a0 < hP {
		goto de
	}
	hQ = hP
df:
	hR = 0
	if hR <= a0 {
		goto dg
	}
	dw = hR
dh:
	if dw <= 0 {
		goto C
	}
	hS = dw << 1
	if hS == 0 {
		goto C
	}
	base.MemoryCopy(m, bJ, hO, hS)
C:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bJ
	pE = 0
	*(*uint16)(unsafe.Add(a, uint32(bJ+a0<<1))) = uint16(pE)
	goto cV
cW:
	hB = b + 14
	goto cX
cY:
	bI = py
	goto cZ
c0:
	dr = aZ
	goto c1
c2:
	ds = aZ
	goto c3
c4:
	du = pz
	goto c5
c6:
	hH = 14
	pA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dt&2 != 0 {
		goto di
	}
	hI = pA
dj:
	pB = int32(*(*uint16)(unsafe.Add(a, uint32(hI)+28)))
	if pB&64512 == 55296 {
		goto dk
	}
	hJ = 15
dl:
	a0 = hJ
	goto c7
di:
	hI = b + hH
	goto dj
dk:
	hJ = hH
	goto dl
c8:
	hM = b + 14
	goto c9
da:
	bK = pD
	goto db
dc:
	dv = hK
	goto dd
de:
	hQ = a0
	goto df
dg:
	dw = hQ
	goto dh
s:
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	d6 = base.I32_extend16_s(iO)
	if iO&17 != 0 {
		bU = 0
		goto ae
	}
	if d6&2 != 0 {
		bU = b + 14
		goto ae
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bU = ql
ae:
	d7 = hX + bU
	qm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d6 < 0 {
		goto dm
	}
	iP = d6 >> 5
dn:
	d8 = iP - ai
	if d8 <= 0 {
		a5 = d7
		goto t
	}
	iQ = 1
	aI = d7
	iR = d8 + iQ
do:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if 256 <= uint32(bV) {
		goto dp
	}
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[8]))))
	if qn&4 == 0 {
		a5 = aI
		goto t
	}
dq:
	iS = 1
	iT = iR - iS
	if iS < iT {
		aI = aI + 2
		iR = iT
		goto do
	}
	a5 = d7 + d8<<(uint(iQ)%32)
t:
	iU = a5 - bU
	bW = iU >> 1
	qo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d9 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if d9 < 0 {
		goto dr
	}
	ea = d9 >> 5
ds:
	if bW == ea {
		goto dt
	}
	if uint32(ea) <= uint32(bW) {
		goto af
	}
	ei = b + 14
	qx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d9&2 != 0 {
		goto du
	}
	je = qx
dv:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(je+iU))))
	if jf == 44 {
		goto dw
	}
	if jf != 125 {
		goto af
	}
	bt = 0
	aS = bW
	goto p
ag:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto s
y:
	qd = m.G0
	bS = qd - 16
	m.G0 = bS
	if d != 0 {
		goto dx
	}
dy:
	m.G0 = bS + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	n = 0
	goto b
cv:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[8]))))
	dz = pG & 1
	goto aa
cw:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+-8192)>>5))+uint32(_consts[9]))))
	pI = *(*int32)(unsafe.Add(a, uint32(pH<<2)+uint32(_consts[10])))
	dz = int32(uint32(pI)>>(uint(L)%32)) & 1
	goto aa
o:
	in = ai - e
	if in <= 65535 {
		goto dz
	}
	p5 = m.G0
	bQ = p5 - 16
	m.G0 = bQ
	if d != 0 {
		goto dA
	}
dB:
	m.G0 = bQ + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	n = 0
	goto b
cx:
	dC = pJ
	goto cy
cF:
	if bN != -1 {
		goto y
	}
	goto o
cz:
	dE = b + 14
	goto cA
cB:
	if ai != dD {
		dG = aW
		dH = 1
		goto cC
	}
	dM = aW
	goto cG
cD:
	hY = dH
	dI = dD
	dJ = dG
	dK = e<<1 + dE + 2
dC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(dC) <= uint32(dI) {
		goto o
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	if 9 < uint32((hZ-48)&65535) {
		goto o
	}
	if 214748363 < dJ {
		goto dD
	}
	dL = hY
dE:
	h0 = dJ*10 + hZ - 48
	h1 = dI + 1
	if ai != h1 {
		hY = dL
		dI = h1
		dJ = h0
		dK = dK + 2
		goto dC
	}
	h2 = dL
	bN = h0
	goto cE
dD:
	dL = 1
	goto dE
cH:
	pL = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(pL)
	pM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < pM {
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if pN <= aj {
		goto dF
	}
	h8 = N
	dQ = aj
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dQ + 1
	pU = *(*int32)(unsafe.Add(a, uint32(h8)))
	a1 = pU + dQ<<4
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(a1)+10)) = uint16(dM)
	*(*uint16)(unsafe.Add(a, uint32(a1)+8)) = uint16(h3)
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(a1))) = 7
	goto s
dF:
	if aj <= 0 {
		goto ag
	}
	m.StepsLeft = c - 1
	dN = Fn17080(m, aj<<5)
	a = m.M
	c = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if dN == 0 {
		goto ag
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(N)))
	h5 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aj < h5 {
		goto dH
	}
	dO = h5
dI:
	dP = aj << 1
	if dO < dP {
		goto dJ
	}
	h6 = dP
dK:
	h7 = h6 << 4
	if h7 != 0 {
		goto dL
	}
dM:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if pP != 0 {
		goto dN
	}
dO:
	pR = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+8)) = uint8(pR)
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	pS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h8 = pT
	dQ = pS
	goto dG
dH:
	dO = aj
	goto dI
dJ:
	h6 = dO
	goto dK
dL:
	base.MemoryCopy(m, dN, h4, h7)
	goto dM
dN:
	m.StepsLeft = c - 1
	Fn17082(m, h4)
	a = m.M
	c = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	goto dO
cI:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	h9 = b + 8
	if e < 16 {
		a2 = e
		goto ah
	}
	ia = 15
	ib = e - ia
	pW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dR < 0 {
		goto dP
	}
	ic = dR >> 5
dQ:
	if uint32(ic) <= uint32(ib) {
		a2 = ia
		goto ah
	}
	id = 14
	pX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dR&2 != 0 {
		goto dR
	}
	ie = pX
dS:
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(ib<<1+ie))))
	if pY&64512 == 56320 {
		goto dT
	}
	ig = 15
dU:
	a2 = ig
ah:
	dS = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, h9, e-a2, a2, dS)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dS
	ih = 0
	*(*uint16)(unsafe.Add(a, uint32(dS+a2<<1))) = uint16(ih)
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dT = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dT < ih {
		goto dV
	}
	dU = dT >> 5
dW:
	ii = dU - e
	if ii < 16 {
		bP = ii
		goto ai
	}
	ij = e + 14
	if uint32(dU) <= uint32(ij) {
		bP = 15
		goto ai
	}
	ik = 14
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dT&2 != 0 {
		goto dX
	}
	il = p0
dY:
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(ij<<1+il))))
	if p1&64512 == 55296 {
		goto dZ
	}
	im = 15
d0:
	bP = im
ai:
	dV = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, h9, e, bP, dV)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = dV
	p2 = 0
	*(*uint16)(unsafe.Add(a, uint32(dV+bP<<1))) = uint16(p2)
	goto cJ
dP:
	ic = pW
	goto dQ
dR:
	ie = b + id
	goto dS
dT:
	ig = id
	goto dU
dV:
	dU = pZ
	goto dW
dX:
	il = b + ik
	goto dY
dZ:
	im = ik
	goto d0
dz:
	p3 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(p3)
	m.StepsLeft = c - 1
	Fn19608(m, b, 8, e, in, 0, f)
	a = m.M
	c = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	goto s
dA:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	io = b + 8
	if e < 16 {
		a3 = e
		goto aj
	}
	ip = 15
	iq = e - ip
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dW < 0 {
		goto d1
	}
	ir = dW >> 5
d2:
	if uint32(ir) <= uint32(iq) {
		a3 = ip
		goto aj
	}
	is = 14
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dW&2 != 0 {
		goto d3
	}
	it = p7
d4:
	p8 = int32(*(*uint16)(unsafe.Add(a, uint32(iq<<1+it))))
	if p8&64512 == 56320 {
		goto d5
	}
	iu = 15
d6:
	a3 = iu
aj:
	dX = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, io, e-a3, a3, dX)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = dX
	iv = 0
	*(*uint16)(unsafe.Add(a, uint32(dX+a3<<1))) = uint16(iv)
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dY = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if dY < iv {
		goto d7
	}
	dZ = dY >> 5
d8:
	iw = dZ - e
	if iw < 16 {
		bR = iw
		goto ak
	}
	ix = e + 14
	if uint32(dZ) <= uint32(ix) {
		bR = 15
		goto ak
	}
	iy = 14
	qa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dY&2 != 0 {
		goto d9
	}
	iz = qa
ea:
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(ix<<1+iz))))
	if qb&64512 == 55296 {
		goto eb
	}
	iA = 15
ec:
	bR = iA
ak:
	d0 = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, io, e, bR, d0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = d0
	qc = 0
	*(*uint16)(unsafe.Add(a, uint32(d0+bR<<1))) = uint16(qc)
	goto dB
d1:
	ir = p6
	goto d2
d3:
	it = b + is
	goto d4
d5:
	iu = is
	goto d6
d7:
	dZ = p9
	goto d8
d9:
	iz = b + iy
	goto ea
eb:
	iA = iy
	goto ec
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	iB = b + 8
	if e < 16 {
		a4 = e
		goto al
	}
	iC = 15
	iD = e - iC
	qe = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if d1 < 0 {
		goto ed
	}
	iE = d1 >> 5
ee:
	if uint32(iE) <= uint32(iD) {
		a4 = iC
		goto al
	}
	iF = 14
	qf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d1&2 != 0 {
		goto ef
	}
	iG = qf
eg:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(iD<<1+iG))))
	if qg&64512 == 56320 {
		goto eh
	}
	iH = 15
ei:
	a4 = iH
al:
	d2 = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, iB, e-a4, a4, d2)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = d2
	iI = 0
	*(*uint16)(unsafe.Add(a, uint32(d2+a4<<1))) = uint16(iI)
	qh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if d3 < iI {
		goto ej
	}
	d4 = d3 >> 5
ek:
	iJ = d4 - e
	if iJ < 16 {
		bT = iJ
		goto am
	}
	iK = e + 14
	if uint32(d4) <= uint32(iK) {
		bT = 15
		goto am
	}
	iL = 14
	qi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d3&2 != 0 {
		goto el
	}
	iM = qi
em:
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(iK<<1+iM))))
	if qj&64512 == 55296 {
		goto en
	}
	iN = 15
eo:
	bT = iN
am:
	d5 = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, iB, e, bT, d5)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = d5
	qk = 0
	*(*uint16)(unsafe.Add(a, uint32(d5+bT<<1))) = uint16(qk)
	goto dy
ed:
	iE = qe
	goto ee
ef:
	iG = b + iF
	goto eg
eh:
	iH = iF
	goto ei
ej:
	d4 = qh
	goto ek
el:
	iM = b + iL
	goto em
en:
	iN = iL
	goto eo
dm:
	iP = qm
	goto dn
dp:
	if uint32((bV-8234)&65535) < 65508 {
		a5 = aI
		goto t
	}
	if 24 <= uint32((bV-8208)&65535) {
		goto dq
	}
	a5 = aI
	goto t
dr:
	ea = qo
	goto ds
dt:
	if d != 0 {
		goto ep
	}
eq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	n = 0
	goto b
ep:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a6
	eb = d + 8
	qp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if iV&2 != 0 {
		goto er
	}
	iW = qp
es:
	qq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	iX = base.I32_extend16_s(iV)
	if iX < 0 {
		goto et
	}
	bX = iX >> 5
eu:
	if a6 < bX {
		goto ev
	}
	ec = bX
ew:
	iY = iW + ec<<1
	if eb == iY {
		goto D
	}
	iZ = bX - ec
	if a6 < iZ {
		goto ex
	}
	ed = iZ
ey:
	if ed <= 0 {
		goto D
	}
	i0 = ed << 1
	if i0 == 0 {
		goto D
	}
	base.MemoryCopy(m, eb, iY, i0)
D:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = eb
	i1 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(i1)
	qr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ee = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ee < i1 {
		goto ez
	}
	ef = ee >> 5
eA:
	if 16 <= ef {
		goto eB
	}
	a7 = ef
eC:
	i5 = 0
	bY = d + 40
	qu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if i6&2 != 0 {
		goto eD
	}
	i7 = qu
eE:
	qv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	i8 = base.I32_extend16_s(i6)
	if i8 < 0 {
		goto eF
	}
	bZ = i8 >> 5
eG:
	if i5 < bZ {
		goto eH
	}
	eg = bZ
eI:
	i9 = i7 + eg<<1
	if bY == i9 {
		goto E
	}
	ja = bZ - eg
	if a7 < ja {
		goto eJ
	}
	jb = ja
eK:
	jc = 0
	if jc <= a7 {
		goto eL
	}
	eh = jc
eM:
	if eh <= 0 {
		goto E
	}
	jd = eh << 1
	if jd == 0 {
		goto E
	}
	base.MemoryCopy(m, bY, i9, jd)
E:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bY
	qw = 0
	*(*uint16)(unsafe.Add(a, uint32(bY+a7<<1))) = uint16(qw)
	goto eq
er:
	iW = b + 14
	goto es
et:
	bX = qq
	goto eu
ev:
	ec = a6
	goto ew
ex:
	ed = a6
	goto ey
ez:
	ef = qr
	goto eA
eB:
	i2 = 14
	qs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ee&2 != 0 {
		goto eN
	}
	i3 = qs
eO:
	qt = int32(*(*uint16)(unsafe.Add(a, uint32(i3)+28)))
	if qt&64512 == 55296 {
		goto eP
	}
	i4 = 15
eQ:
	a7 = i4
	goto eC
eN:
	i3 = b + i2
	goto eO
eP:
	i4 = i2
	goto eQ
eD:
	i7 = b + 14
	goto eE
eF:
	bZ = qv
	goto eG
eH:
	eg = i5
	goto eI
eJ:
	jb = a7
	goto eK
eL:
	eh = jb
	goto eM
dw:
	jt = bW + 1
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	eo = base.I32_extend16_s(ju)
	if ju&17 != 0 {
		b2 = 0
		goto an
	}
	if eo&2 != 0 {
		b2 = b + 14
		goto an
	}
	qG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b2 = qG
an:
	qH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eo < 0 {
		goto eR
	}
	jv = eo >> 5
eS:
	m.StepsLeft = c - 1
	qI = Fn17247(m, b2+jt<<1, jv-jt)
	a = m.M
	c = m.StepsLeft
	g = (qI - b2) >> 1
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ep = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ep < 0 {
		goto eT
	}
	aJ = ep >> 5
eU:
	if base.B2i32(aJ <= g)|base.B2i32(uint32(aJ) <= uint32(g)) != 0 {
		aK = g
		goto ao
	}
	qK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ep&2 != 0 {
		goto eV
	}
	jw = qK
eW:
	eq = g
	er = g<<1 + jw
eX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	if uint32((qL&65503-91)&65535) < 65510 {
		aK = eq
		goto ao
	}
	es = eq + 1
	if base.B2i32(es < aJ)&base.B2i32(uint32(es) < uint32(aJ)) != 0 {
		eq = es
		er = er + 2
		goto eX
	}
	aK = aJ
ao:
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	et = base.I32_extend16_s(jx)
	if jx&17 != 0 {
		b3 = 0
		goto ap
	}
	if et&2 != 0 {
		b3 = b + 14
		goto ap
	}
	qM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b3 = qM
ap:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if et < 0 {
		goto eY
	}
	jy = et >> 5
eZ:
	m.StepsLeft = c - 1
	qO = Fn17247(m, b3+aK<<1, jy-aK)
	a = m.M
	c = m.StepsLeft
	z = (qO - b3) >> 1
	qP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eu = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eu < 0 {
		goto e0
	}
	ev = eu >> 5
e1:
	if z == ev {
		goto e2
	}
	if base.B2i32(aK == g)|base.B2i32(uint32(ev) <= uint32(z)) == 0 {
		goto e3
	}
e4:
	qW = m.G0
	b6 = qW - 16
	m.G0 = b6
	if d != 0 {
		goto e5
	}
e6:
	m.G0 = b6 + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	n = 0
	goto b
af:
	qy = m.G0
	b0 = qy - 16
	m.G0 = b0
	if d != 0 {
		goto e7
	}
e8:
	m.G0 = b0 + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	n = 0
	goto b
du:
	je = ei
	goto dv
e7:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	jg = b + 8
	if e < 16 {
		a8 = e
		goto aq
	}
	jh = 15
	ji = e - jh
	qz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ej = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ej < 0 {
		goto e9
	}
	jj = ej >> 5
fa:
	if uint32(jj) <= uint32(ji) {
		a8 = jh
		goto aq
	}
	jk = 14
	qA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ej&2 != 0 {
		goto fb
	}
	jl = qA
fc:
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(ji<<1+jl))))
	if qB&64512 == 56320 {
		goto fd
	}
	jm = 15
fe:
	a8 = jm
aq:
	ek = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, jg, e-a8, a8, ek)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = ek
	jn = 0
	*(*uint16)(unsafe.Add(a, uint32(ek+a8<<1))) = uint16(jn)
	qC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	el = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if el < jn {
		goto ff
	}
	em = el >> 5
fg:
	jo = em - e
	if jo < 16 {
		b1 = jo
		goto ar
	}
	jp = e + 14
	if uint32(em) <= uint32(jp) {
		b1 = 15
		goto ar
	}
	jq = 14
	qD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if el&2 != 0 {
		goto fh
	}
	jr = qD
fi:
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(jp<<1+jr))))
	if qE&64512 == 55296 {
		goto fj
	}
	js = 15
fk:
	b1 = js
ar:
	en = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, jg, e, b1, en)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = en
	qF = 0
	*(*uint16)(unsafe.Add(a, uint32(en+b1<<1))) = uint16(qF)
	goto e8
e9:
	jj = qz
	goto fa
fb:
	jl = b + jk
	goto fc
fd:
	jm = jk
	goto fe
ff:
	em = qC
	goto fg
fh:
	jr = b + jq
	goto fi
fj:
	js = jq
	goto fk
eR:
	jv = qH
	goto eS
eT:
	aJ = qJ
	goto eU
eV:
	jw = ei
	goto eW
eY:
	jy = qN
	goto eZ
e0:
	ev = qP
	goto e1
e2:
	a9 = 0
	qQ = m.G0
	b4 = qQ - 16
	m.G0 = b4
	if d != 0 {
		goto fl
	}
fm:
	m.G0 = b4 + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65801
	n = a9
	goto b
fl:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
	jz = b + 8
	ew = 0
	ex = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, jz, ew, a9, ex)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = ex
	*(*uint16)(unsafe.Add(a, uint32(ex))) = uint16(ew)
	qR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ey = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ey < ew {
		goto fn
	}
	ez = ey >> 5
fo:
	jA = ez - a9
	if jA < 16 {
		b5 = jA
		goto as
	}
	if uint32(ez) <= 14 {
		b5 = 15
		goto as
	}
	jB = 14
	qS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ey&2 != 0 {
		goto fp
	}
	jC = qS
fq:
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(28+jC))))
	if qT&64512 == 55296 {
		goto fr
	}
	jD = 15
fs:
	b5 = jD
as:
	eA = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, jz, a9, b5, eA)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = eA
	qU = 0
	*(*uint16)(unsafe.Add(a, uint32(eA+b5<<1))) = uint16(qU)
	goto fm
fn:
	ez = qR
	goto fo
fp:
	jC = b + jB
	goto fq
fr:
	jD = jB
	goto fs
ft:
	eG = aK - g
	if 65536 <= eG {
		goto fu
	}
	switch eG - 6 {
	case 0:
		goto fv
	default:
	case 7:
		goto fw
	}
fx:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	rM = 1
	*(*uint16)(unsafe.Add(a, uint32(rL+o<<4)+10)) = uint16(rM)
	goto z
e3:
	qV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eu&2 != 0 {
		goto fy
	}
	jE = qV
fz:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1+jE))))
	if base.B2i32(aL == 44)|base.B2i32(aL == 125) != 0 {
		goto ft
	}
	goto e4
fy:
	jE = ei
	goto fz
e5:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	jF = b + 8
	if e < 16 {
		ba = e
		goto at
	}
	jG = 15
	jH = e - jG
	qX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eB = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eB < 0 {
		goto fA
	}
	jI = eB >> 5
fB:
	if uint32(jI) <= uint32(jH) {
		ba = jG
		goto at
	}
	jJ = 14
	qY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eB&2 != 0 {
		goto fC
	}
	jK = qY
fD:
	qZ = int32(*(*uint16)(unsafe.Add(a, uint32(jH<<1+jK))))
	if qZ&64512 == 56320 {
		goto fE
	}
	jL = 15
fF:
	ba = jL
at:
	eC = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, jF, e-ba, ba, eC)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = eC
	jM = 0
	*(*uint16)(unsafe.Add(a, uint32(eC+ba<<1))) = uint16(jM)
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eD = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eD < jM {
		goto fG
	}
	eE = eD >> 5
fH:
	jN = eE - e
	if jN < 16 {
		b7 = jN
		goto au
	}
	jO = e + 14
	if uint32(eE) <= uint32(jO) {
		b7 = 15
		goto au
	}
	jP = 14
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eD&2 != 0 {
		goto fI
	}
	jQ = q1
fJ:
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(jO<<1+jQ))))
	if q2&64512 == 55296 {
		goto fK
	}
	jR = 15
fL:
	b7 = jR
au:
	eF = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, jF, e, b7, eF)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = eF
	q3 = 0
	*(*uint16)(unsafe.Add(a, uint32(eF+b7<<1))) = uint16(q3)
	goto e6
fA:
	jI = qX
	goto fB
fC:
	jK = b + jJ
	goto fD
fE:
	jL = jJ
	goto fF
fG:
	eE = q0
	goto fH
fI:
	jQ = b + jP
	goto fJ
fK:
	jR = jP
	goto fL
fu:
	q4 = m.G0
	b8 = q4 - 16
	m.G0 = b8
	if d != 0 {
		goto fM
	}
fN:
	m.G0 = b8 + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	n = 0
	goto b
fM:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	jS = b + 8
	if e < 16 {
		bb = e
		goto av
	}
	jT = 15
	jU = e - jT
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eH = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eH < 0 {
		goto fO
	}
	jV = eH >> 5
fP:
	if uint32(jV) <= uint32(jU) {
		bb = jT
		goto av
	}
	jW = 14
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eH&2 != 0 {
		goto fQ
	}
	jX = q6
fR:
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(jU<<1+jX))))
	if q7&64512 == 56320 {
		goto fS
	}
	jY = 15
fT:
	bb = jY
av:
	eI = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, jS, e-bb, bb, eI)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = eI
	jZ = 0
	*(*uint16)(unsafe.Add(a, uint32(eI+bb<<1))) = uint16(jZ)
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eJ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eJ < jZ {
		goto fU
	}
	eK = eJ >> 5
fV:
	j0 = eK - e
	if j0 < 16 {
		b9 = j0
		goto aw
	}
	j1 = e + 14
	if uint32(eK) <= uint32(j1) {
		b9 = 15
		goto aw
	}
	j2 = 14
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eJ&2 != 0 {
		goto fW
	}
	j3 = q9
fX:
	ra = int32(*(*uint16)(unsafe.Add(a, uint32(j1<<1+j3))))
	if ra&64512 == 55296 {
		goto fY
	}
	j4 = 15
fZ:
	b9 = j4
aw:
	eL = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, jS, e, b9, eL)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = eL
	rb = 0
	*(*uint16)(unsafe.Add(a, uint32(eL+b9<<1))) = uint16(rb)
	goto fN
fO:
	jV = q5
	goto fP
fQ:
	jX = b + jW
	goto fR
fS:
	jY = jW
	goto fT
fU:
	eK = q8
	goto fV
fW:
	j3 = b + j2
	goto fX
fY:
	j4 = j2
	goto fZ
f0:
	kB = 2
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	*(*uint16)(unsafe.Add(a, uint32(r1+o<<4)+10)) = uint16(kB)
	if aL == 125 {
		goto A
	}
	A = z + 1
	kC = 0
	r2 = m.G0
	ca = r2 - 16
	m.G0 = ca
	r3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if kC < r3 {
		au = kC
		goto k
	}
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	eS = base.I32_extend16_s(kD)
	if kD&17 != 0 {
		cb = 0
		goto ax
	}
	if eS&2 != 0 {
		cb = b + 14
		goto ax
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cb = r4
ax:
	eT = cb + A<<1
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if eS < 0 {
		goto f1
	}
	kE = eS >> 5
f2:
	eU = kE - A
	if eU <= 0 {
		bc = eT
		goto u
	}
	kF = 1
	aM = eT
	kG = eU + kF
f3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if 256 <= uint32(cc) {
		goto f4
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[8]))))
	if r6&4 == 0 {
		bc = aM
		goto u
	}
f5:
	kH = 1
	kI = kG - kH
	if kH < kI {
		aM = aM + 2
		kG = kI
		goto f3
	}
	bc = eT + eU<<(uint(kF)%32)
u:
	kJ = bc - cb
	cd = kJ >> 1
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ce = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ce < 0 {
		goto f6
	}
	bd = ce >> 5
f7:
	if cd == bd {
		goto ay
	}
	if uint32(bd) <= uint32(cd) {
		goto h
	}
	be = b + 14
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ce&2 != 0 {
		goto f8
	}
	kK = r8
f9:
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(kK+kJ))))
	if r9 == 125 {
		goto ay
	}
	if bd <= cd {
		goto h
	}
	kL = ce
	l = cd
	cf = bd
ga:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if kL&2 != 0 {
		goto gb
	}
	kM = sa
gc:
	eV = l<<1 + kM
	bf = l
gd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(eV))))
	if uint32(aN) <= 47 {
		goto ge
	}
	if base.B2i32(aN == 69)|base.B2i32(uint32(aN) < 58)|base.B2i32(aN == 8734) != 0 {
		goto az
	}
	if aN != 101 {
		Q = bf
		goto F
	}
az:
	eW = bf + 1
	if base.B2i32(eW < cf)&base.B2i32(uint32(eW) < uint32(cf)) != 0 {
		eV = eV + 2
		bf = eW
		goto gd
	}
	Q = cf
F:
	if Q == l {
		goto h
	}
	if 65536 <= Q-l {
		goto gf
	}
	m.StepsLeft = c - 1
	Fn19610(m, b, l, Q, 1, d, f)
	a = m.M
	c = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	k1 = 0
	sk = *(*int32)(unsafe.Add(a, uint32(f)))
	if k1 < sk {
		au = k1
		goto k
	}
	sl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ci&2 != 0 {
		goto gg
	}
	k2 = sl
gh:
	if ci&17 != 0 {
		goto gi
	}
	e2 = k2
gj:
	e3 = e2 + Q<<1
	sm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ci < 0 {
		goto gk
	}
	k3 = ci >> 5
gl:
	e4 = k3 - Q
	if e4 <= 0 {
		bh = e3
		goto v
	}
	k4 = 1
	aO = e3
	k5 = e4 + k4
gm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if 256 <= uint32(cj) {
		goto gn
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[8]))))
	if sn&4 == 0 {
		bh = aO
		goto v
	}
gp:
	k6 = 1
	k7 = k5 - k6
	if k6 < k7 {
		aO = aO + 2
		k5 = k7
		goto gm
	}
	bh = e3 + e4<<(uint(k4)%32)
v:
	k8 = bh - e2
	ck = k8 >> 1
	so = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if e5 < 0 {
		goto gq
	}
	e6 = e5 >> 5
gr:
	if base.B2i32(ck == e6)|base.B2i32(uint32(e6) <= uint32(ck)) != 0 {
		goto h
	}
	sp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e5&2 != 0 {
		goto gs
	}
	k9 = sp
gt:
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(k9+k8))))
	if base.B2i32(base.B2i32(e7 == 35)|base.B2i32(e7 == 60) == 0)&base.B2i32(e7 != 8804) != 0 {
		goto h
	}
	sq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < sq {
		goto aA
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sr = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if sr <= as {
		goto gu
	}
	fb = as
	le = R
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fb + 1
	sy = *(*int32)(unsafe.Add(a, uint32(le)))
	fc = sy + fb<<4
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(fc))) = 11
aA:
	lf = 0
	m.StepsLeft = c - 1
	at = Fn19603(m, b, ck+1, lf, F+1, 2, d, f)
	a = m.M
	c = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	sA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < sA {
		au = lf
		goto k
	}
	sB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fd = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fd < 0 {
		goto gw
	}
	fe = fd >> 5
gx:
	if fe == at {
		goto gy
	}
	if uint32(fe) <= uint32(at) {
		goto aB
	}
	sC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fd&2 != 0 {
		goto gz
	}
	lg = sC
gA:
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1+lg))))
	if sD != 125 {
		goto aB
	}
	if 0 < F {
		goto gB
	}
	sE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)))
	if sG != 0 {
		goto h
	}
	au = at
k:
	m.G0 = ca + 16
	bt = kB
	aS = au
	goto p
gC:
	kA = 3
	rY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	*(*uint16)(unsafe.Add(a, uint32(rZ+o<<4)+10)) = uint16(kA)
	if aL != 125 {
		fz = kA
		goto ad
	}
	goto A
aC:
	if aL == 125 {
		goto A
	}
	fz = kz
	goto ad
gD:
	kq = 5
	k = 0
	rN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eR = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eR < k {
		goto gE
	}
	O = eR >> (uint(kq) % 32)
gF:
	kr = g + 6
	if uint32(O) <= uint32(kr) {
		i = k
		goto c
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eR&2 != 0 {
		goto gG
	}
	P = rO
gH:
	rP = int32(*(*uint16)(unsafe.Add(a, uint32(P+kr<<1))))
	if rP&65503 != 79 {
		i = k
		goto c
	}
	ks = g + 7
	if uint32(O) <= uint32(ks) {
		i = k
		goto c
	}
	rQ = int32(*(*uint16)(unsafe.Add(a, uint32(P+ks<<1))))
	if rQ&65503 != 82 {
		i = k
		goto c
	}
	kt = g + 8
	if uint32(O) <= uint32(kt) {
		i = k
		goto c
	}
	rR = int32(*(*uint16)(unsafe.Add(a, uint32(P+kt<<1))))
	if rR&65503 != 68 {
		i = k
		goto c
	}
	ku = g + 9
	if uint32(O) <= uint32(ku) {
		i = k
		goto c
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(P+ku<<1))))
	if rS&65503 != 73 {
		i = k
		goto c
	}
	kv = g + 10
	if uint32(O) <= uint32(kv) {
		i = k
		goto c
	}
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(P+kv<<1))))
	if rT&65503 != 78 {
		i = k
		goto c
	}
	kw = g + 11
	if uint32(O) <= uint32(kw) {
		i = k
		goto c
	}
	rU = int32(*(*uint16)(unsafe.Add(a, uint32(P+kw<<1))))
	if rU&65503 != 65 {
		i = k
		goto c
	}
	kx = g + 12
	if uint32(O) <= uint32(kx) {
		i = k
		goto c
	}
	rV = int32(*(*uint16)(unsafe.Add(a, uint32(P+kx<<1))))
	i = base.B2i32(rV&65503 == 76)
c:
	rW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	if i != 0 {
		goto gI
	}
	ky = 1
gJ:
	*(*uint16)(unsafe.Add(a, uint32(rX+o<<4)+10)) = uint16(ky)
	if i == 0 {
		goto z
	}
	kz = kq
	goto aC
fw:
	w = 0
	rC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eQ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eQ < w {
		goto gK
	}
	aq = eQ >> 5
gL:
	if uint32(aq) <= uint32(g) {
		x = w
		goto d
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eQ&2 != 0 {
		goto gM
	}
	ar = rD
gN:
	rE = int32(*(*uint16)(unsafe.Add(a, uint32(ar+g<<1))))
	if rE&65503 != 83 {
		x = w
		goto d
	}
	kl = g + 1
	if uint32(aq) <= uint32(kl) {
		x = w
		goto d
	}
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(ar+kl<<1))))
	if rF&65503 != 69 {
		x = w
		goto d
	}
	km = g + 2
	if uint32(aq) <= uint32(km) {
		x = w
		goto d
	}
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(ar+km<<1))))
	if rG&65503 != 76 {
		x = w
		goto d
	}
	kn = g + 3
	if uint32(aq) <= uint32(kn) {
		x = w
		goto d
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(ar+kn<<1))))
	if rH&65503 != 69 {
		x = w
		goto d
	}
	ko = g + 4
	if uint32(aq) <= uint32(ko) {
		x = w
		goto d
	}
	rI = int32(*(*uint16)(unsafe.Add(a, uint32(ar+ko<<1))))
	if rI&65503 != 67 {
		x = w
		goto d
	}
	kp = g + 5
	if uint32(aq) <= uint32(kp) {
		x = w
		goto d
	}
	rJ = int32(*(*uint16)(unsafe.Add(a, uint32(ar+kp<<1))))
	x = base.B2i32(rJ&65503 == 84)
d:
	if x != 0 {
		goto gD
	}
	goto fx
fv:
	r = 0
	rc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eM = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eM < r {
		goto gO
	}
	ak = eM >> 5
gP:
	if uint32(ak) <= uint32(g) {
		s = r
		goto e
	}
	rd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eM&2 != 0 {
		goto gQ
	}
	al = rd
gR:
	re = int32(*(*uint16)(unsafe.Add(a, uint32(al+g<<1))))
	if re&65503 != 67 {
		s = r
		goto e
	}
	j5 = g + 1
	if uint32(ak) <= uint32(j5) {
		s = r
		goto e
	}
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(al+j5<<1))))
	if rf&65503 != 72 {
		s = r
		goto e
	}
	j6 = g + 2
	if uint32(ak) <= uint32(j6) {
		s = r
		goto e
	}
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(al+j6<<1))))
	if rg&65503 != 79 {
		s = r
		goto e
	}
	j7 = g + 3
	if uint32(ak) <= uint32(j7) {
		s = r
		goto e
	}
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(al+j7<<1))))
	if rh&65503 != 73 {
		s = r
		goto e
	}
	j8 = g + 4
	if uint32(ak) <= uint32(j8) {
		s = r
		goto e
	}
	ri = int32(*(*uint16)(unsafe.Add(a, uint32(al+j8<<1))))
	if ri&65503 != 67 {
		s = r
		goto e
	}
	j9 = g + 5
	if uint32(ak) <= uint32(j9) {
		s = r
		goto e
	}
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(al+j9<<1))))
	s = base.B2i32(rj&65503 == 69)
e:
	if s != 0 {
		goto f0
	}
	t = 0
	rk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eN = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eN < t {
		goto gS
	}
	am = eN >> 5
gT:
	if uint32(am) <= uint32(g) {
		u = t
		goto f
	}
	rl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eN&2 != 0 {
		goto gU
	}
	an = rl
gV:
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(an+g<<1))))
	if rm&65503 != 80 {
		u = t
		goto f
	}
	ka = g + 1
	if uint32(am) <= uint32(ka) {
		u = t
		goto f
	}
	rn = int32(*(*uint16)(unsafe.Add(a, uint32(an+ka<<1))))
	if rn&65503 != 76 {
		u = t
		goto f
	}
	kb = g + 2
	if uint32(am) <= uint32(kb) {
		u = t
		goto f
	}
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(an+kb<<1))))
	if ro&65503 != 85 {
		u = t
		goto f
	}
	kc = g + 3
	if uint32(am) <= uint32(kc) {
		u = t
		goto f
	}
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(an+kc<<1))))
	if rp&65503 != 82 {
		u = t
		goto f
	}
	kd = g + 4
	if uint32(am) <= uint32(kd) {
		u = t
		goto f
	}
	rq = int32(*(*uint16)(unsafe.Add(a, uint32(an+kd<<1))))
	if rq&65503 != 65 {
		u = t
		goto f
	}
	ke = g + 5
	if uint32(am) <= uint32(ke) {
		u = t
		goto f
	}
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(an+ke<<1))))
	u = base.B2i32(rr&65503 == 76)
f:
	if u != 0 {
		goto gC
	}
	eO = 4
	rs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	v = 0
	ru = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eP = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eP < v {
		goto gW
	}
	ao = eP >> 5
gX:
	if uint32(ao) <= uint32(g) {
		p = v
		goto g
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eP&2 != 0 {
		goto gY
	}
	ap = rv
gZ:
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(ap+g<<1))))
	if rw&65503 != 83 {
		p = v
		goto g
	}
	kf = g + 1
	if uint32(ao) <= uint32(kf) {
		p = v
		goto g
	}
	rx = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kf<<1))))
	if rx&65503 != 69 {
		p = v
		goto g
	}
	kg = g + 2
	if uint32(ao) <= uint32(kg) {
		p = v
		goto g
	}
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kg<<1))))
	if ry&65503 != 76 {
		p = v
		goto g
	}
	kh = g + 3
	if uint32(ao) <= uint32(kh) {
		p = v
		goto g
	}
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kh<<1))))
	if rz&65503 != 69 {
		p = v
		goto g
	}
	ki = g + 4
	if uint32(ao) <= uint32(ki) {
		p = v
		goto g
	}
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(ap+ki<<1))))
	if rA&65503 != 67 {
		p = v
		goto g
	}
	kj = g + 5
	if uint32(ao) <= uint32(kj) {
		p = v
		goto g
	}
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(ap+kj<<1))))
	p = base.B2i32(rB&65503 == 84)
g:
	if p != 0 {
		goto g0
	}
	kk = 1
g1:
	*(*uint16)(unsafe.Add(a, uint32(rt+o<<(uint(eO)%32))+10)) = uint16(kk)
	if p != 0 {
		kz = eO
		goto aC
	}
	goto z
gO:
	ak = rc
	goto gP
gQ:
	al = b + 14
	goto gR
gS:
	am = rk
	goto gT
gU:
	an = b + 14
	goto gV
gW:
	ao = ru
	goto gX
gY:
	ap = b + 14
	goto gZ
g0:
	kk = eO
	goto g1
gK:
	aq = rC
	goto gL
gM:
	ar = b + 14
	goto gN
gE:
	O = rN
	goto gF
gG:
	P = b + 14
	goto gH
gI:
	ky = 5
	goto gJ
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	au = 0
	goto k
ay:
	ly = 65799
	if d == 0 {
		cs = ly
		goto w
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bj
	lz = 8
	aP = b + lz
	fn = d + lz
	sT = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+4)))
	if lA&2 != 0 {
		goto g2
	}
	lB = sT
g3:
	sU = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	lC = base.I32_extend16_s(lA)
	if lC < 0 {
		goto g4
	}
	cp = lC >> 5
g5:
	if bj < cp {
		goto g6
	}
	fo = cp
g7:
	lD = lB + fo<<1
	if fn == lD {
		goto G
	}
	lE = cp - fo
	if bj < lE {
		goto g8
	}
	fp = lE
g9:
	if fp <= 0 {
		goto G
	}
	lF = fp << 1
	if lF == 0 {
		goto G
	}
	base.MemoryCopy(m, fn, lD, lF)
G:
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = fn
	lG = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(lG)
	sV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fq = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fq < lG {
		goto ha
	}
	fr = fq >> 5
hb:
	if 16 <= fr {
		goto hc
	}
	bk = fr
hd:
	lK = 0
	cq = d + 40
	sY = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(aP)+4)))
	if lL&2 != 0 {
		goto he
	}
	lM = sY
hf:
	sZ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	lN = base.I32_extend16_s(lL)
	if lN < 0 {
		goto hg
	}
	cr = lN >> 5
hh:
	if lK < cr {
		goto hi
	}
	fs = cr
hj:
	lO = lM + fs<<1
	if cq == lO {
		goto H
	}
	lP = cr - fs
	if bk < lP {
		goto hk
	}
	lQ = lP
hl:
	lR = 0
	if lR <= bk {
		goto hm
	}
	ft = lR
hn:
	if ft <= 0 {
		goto H
	}
	lS = ft << 1
	if lS == 0 {
		goto H
	}
	base.MemoryCopy(m, cq, lO, lS)
H:
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = cq
	s0 = 0
	*(*uint16)(unsafe.Add(a, uint32(cq+bk<<1))) = uint16(s0)
	cs = ly
	goto w
f1:
	kE = r5
	goto f2
f4:
	if uint32((cc-8234)&65535) < 65508 {
		bc = aM
		goto u
	}
	if 24 <= uint32((cc-8208)&65535) {
		goto f5
	}
	bc = aM
	goto u
f6:
	bd = r7
	goto f7
h:
	sL = m.G0
	cn = sL - 16
	m.G0 = cn
	if d != 0 {
		goto ho
	}
hp:
	m.G0 = cn + 16
	cs = 65799
	goto w
f8:
	kK = be
	goto f9
gb:
	kM = be
	goto gc
ge:
	kN = aN - 43
	if 3 < uint32(kN) {
		Q = bf
		goto F
	}
	if kN != 1 {
		goto az
	}
	Q = bf
	goto F
gf:
	sb = m.G0
	cg = sb - 16
	m.G0 = cg
	if d != 0 {
		goto hq
	}
hr:
	m.G0 = cg + 16
	cs = 8
	goto w
hq:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	kO = b + 8
	if l < 16 {
		bg = l
		goto aD
	}
	kP = 15
	kQ = l - kP
	sc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eX = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eX < 0 {
		goto hs
	}
	kR = eX >> 5
ht:
	if uint32(kR) <= uint32(kQ) {
		bg = kP
		goto aD
	}
	kS = 14
	sd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eX&2 != 0 {
		goto hu
	}
	kT = sd
hv:
	se = int32(*(*uint16)(unsafe.Add(a, uint32(kQ<<1+kT))))
	if se&64512 == 56320 {
		goto hw
	}
	kU = 15
hx:
	bg = kU
aD:
	eY = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, kO, l-bg, bg, eY)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = eY
	kV = 0
	*(*uint16)(unsafe.Add(a, uint32(eY+bg<<1))) = uint16(kV)
	sf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if eZ < kV {
		goto hy
	}
	e0 = eZ >> 5
hz:
	kW = e0 - l
	if kW < 16 {
		ch = kW
		goto aE
	}
	kX = l + 14
	if uint32(e0) <= uint32(kX) {
		ch = 15
		goto aE
	}
	kY = 14
	sg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eZ&2 != 0 {
		goto hA
	}
	kZ = sg
hB:
	sh = int32(*(*uint16)(unsafe.Add(a, uint32(kX<<1+kZ))))
	if sh&64512 == 55296 {
		goto hC
	}
	k0 = 15
hD:
	ch = k0
aE:
	e1 = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, kO, l, ch, e1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = e1
	si = 0
	*(*uint16)(unsafe.Add(a, uint32(e1+ch<<1))) = uint16(si)
	goto hr
hs:
	kR = sc
	goto ht
hu:
	kT = b + kS
	goto hv
hw:
	kU = kS
	goto hx
hy:
	e0 = sf
	goto hz
hA:
	kZ = b + kY
	goto hB
hC:
	k0 = kY
	goto hD
gg:
	k2 = be
	goto gh
gi:
	e2 = 0
	goto gj
gk:
	k3 = sm
	goto gl
gn:
	if uint32((cj-8234)&65535) < 65508 {
		bh = aO
		goto v
	}
	if 24 <= uint32((cj-8208)&65535) {
		goto gp
	}
	bh = aO
	goto v
gq:
	e6 = so
	goto gr
gs:
	k9 = be
	goto gt
aF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto aA
gu:
	if as <= 0 {
		goto aF
	}
	m.StepsLeft = c - 1
	e8 = Fn17080(m, as<<5)
	a = m.M
	c = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	if e8 == 0 {
		goto aF
	}
	la = *(*int32)(unsafe.Add(a, uint32(R)))
	lb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if as < lb {
		goto hE
	}
	e9 = lb
hF:
	fa = as << 1
	if e9 < fa {
		goto hG
	}
	lc = fa
hH:
	ld = lc << 4
	if ld != 0 {
		goto hI
	}
hJ:
	st = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if st != 0 {
		goto hK
	}
hL:
	sv = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+8)) = uint8(sv)
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(R))) = e8
	sw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	sx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fb = sx
	le = sw
	goto gv
hE:
	e9 = as
	goto hF
hG:
	lc = e9
	goto hH
hI:
	base.MemoryCopy(m, e8, la, ld)
	goto hJ
hK:
	m.StepsLeft = c - 1
	Fn17082(m, la)
	a = m.M
	c = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto hL
gw:
	fe = sB
	goto gx
gy:
	au = at
	goto k
aB:
	lh = at + 1
	li = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	ff = base.I32_extend16_s(li)
	if li&17 != 0 {
		cl = 0
		goto aG
	}
	if ff&2 != 0 {
		cl = b + 14
		goto aG
	}
	sH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cl = sH
aG:
	sI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ff < 0 {
		goto hM
	}
	lj = ff >> 5
hN:
	m.StepsLeft = c - 1
	sJ = Fn17247(m, cl+lh<<1, lj-lh)
	a = m.M
	c = m.StepsLeft
	fg = (sJ - cl) >> 1
	sK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fh = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fh < 0 {
		goto hO
	}
	cm = fh >> 5
hP:
	if base.B2i32(fg < cm)&base.B2i32(uint32(fg) < uint32(cm)) != 0 {
		kL = fh
		l = fg
		cf = cm
		goto ga
	}
	goto h
gz:
	lg = be
	goto gA
gB:
	au = at
	goto k
hM:
	lj = sI
	goto hN
hO:
	cm = sK
	goto hP
ho:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	lk = b + 8
	if A < 16 {
		bi = A
		goto aH
	}
	ll = 15
	lm = A - ll
	sM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fi = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fi < 0 {
		goto hQ
	}
	ln = fi >> 5
hR:
	if uint32(ln) <= uint32(lm) {
		bi = ll
		goto aH
	}
	lo = 14
	sN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fi&2 != 0 {
		goto hS
	}
	lp = sN
hT:
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(lm<<1+lp))))
	if sO&64512 == 56320 {
		goto hU
	}
	lq = 15
hV:
	bi = lq
aH:
	fj = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, lk, A-bi, bi, fj)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = fj
	lr = 0
	*(*uint16)(unsafe.Add(a, uint32(fj+bi<<1))) = uint16(lr)
	sP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fk = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fk < lr {
		goto hW
	}
	fl = fk >> 5
hX:
	ls = fl - A
	if ls < 16 {
		co = ls
		goto aI
	}
	lt = 15
	lu = z + lt
	if uint32(fl) <= uint32(lu) {
		co = lt
		goto aI
	}
	lv = 14
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fk&2 != 0 {
		goto hY
	}
	lw = sQ
hZ:
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(lu<<1+lw))))
	if sR&64512 == 55296 {
		goto h0
	}
	lx = 15
h1:
	co = lx
aI:
	fm = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, lk, A, co, fm)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = fm
	sS = 0
	*(*uint16)(unsafe.Add(a, uint32(fm+co<<1))) = uint16(sS)
	goto hp
hQ:
	ln = sM
	goto hR
hS:
	lp = b + lo
	goto hT
hU:
	lq = lo
	goto hV
hW:
	fl = sP
	goto hX
hY:
	lw = b + lv
	goto hZ
h0:
	lx = lv
	goto h1
g2:
	lB = b + 14
	goto g3
g4:
	cp = sU
	goto g5
g6:
	fo = bj
	goto g7
g8:
	fp = bj
	goto g9
ha:
	fr = sV
	goto hb
hc:
	lH = 14
	sW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fq&2 != 0 {
		goto h2
	}
	lI = sW
h3:
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(lI)+28)))
	if sX&64512 == 55296 {
		goto h4
	}
	lJ = 15
h5:
	bk = lJ
	goto hd
h2:
	lI = b + lH
	goto h3
h4:
	lJ = lH
	goto h5
he:
	lM = b + 14
	goto hf
hg:
	cr = sZ
	goto hh
hi:
	fs = lK
	goto hj
hk:
	lQ = bk
	goto hl
hm:
	ft = lQ
	goto hn
cS:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	lT = b + 8
	if e < 16 {
		bl = e
		goto aJ
	}
	lU = 15
	lV = e - lU
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fu = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fu < 0 {
		goto h6
	}
	lW = fu >> 5
h7:
	if uint32(lW) <= uint32(lV) {
		bl = lU
		goto aJ
	}
	lX = 14
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fu&2 != 0 {
		goto h8
	}
	lY = s3
h9:
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(lV<<1+lY))))
	if s4&64512 == 56320 {
		goto ia
	}
	lZ = 15
ib:
	bl = lZ
aJ:
	fv = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, lT, e-bl, bl, fv)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = fv
	l7 = 0
	*(*uint16)(unsafe.Add(a, uint32(fv+bl<<1))) = uint16(l7)
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fw = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fw < l7 {
		goto ic
	}
	fx = fw >> 5
id:
	l8 = fx - e
	if l8 < 16 {
		cu = l8
		goto aK
	}
	l9 = e + 14
	if uint32(fx) <= uint32(l9) {
		cu = 15
		goto aK
	}
	ma = 14
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fw&2 != 0 {
		goto ie
	}
	mb = s6
ig:
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(l9<<1+mb))))
	if s7&64512 == 55296 {
		goto ih
	}
	mc = 15
ii:
	cu = mc
aK:
	fy = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, lT, e, cu, fy)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = fy
	s8 = 0
	*(*uint16)(unsafe.Add(a, uint32(fy+cu<<1))) = uint16(s8)
	goto cT
h6:
	lW = s2
	goto h7
h8:
	lY = b + lX
	goto h9
ia:
	lZ = lX
	goto ib
ic:
	fx = s5
	goto id
ie:
	mb = b + ma
	goto ig
ih:
	mc = ma
	goto ii
cL:
	bt = 1
	aS = z
	goto p
aL:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	bs = C
	goto r
cM:
	fB = me
	goto cN
cO:
	C = h
	av = cw
	mg = fB
	S = fA
	mh = mf
	aw = me
	mi = te
ij:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aQ = C + 1
	if uint32(mg) <= uint32(C) {
		ay = aQ
		az = av
		aR = S
		aA = aw
		goto l
	}
	tf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if av&2 != 0 {
		goto ik
	}
	mj = tf
il:
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1+mj))))
	switch mk - 123 {
	case 0:
		goto im
	case 1:
		ay = aQ
		az = av
		aR = S
		aA = aw
		goto l
	case 2:
		goto in
	default:
	}
	if mk != 39 {
		ay = aQ
		az = av
		aR = S
		aA = aw
		goto l
	}
	ml = 39
	if -1 <= C {
		goto io
	}
	bm = 0
ip:
	if mi != 0 {
		goto iq
	}
	mm = mh
ir:
	fC = mm - bm
	tg = *(*int32)(unsafe.Add(a, uint32(B)+16))
	mn = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if mn&2 != 0 {
		goto is
	}
	fD = tg
it:
	th = *(*int32)(unsafe.Add(a, uint32(B)+8))
	mo = base.I32_extend16_s(mn)
	if mo < 0 {
		goto iu
	}
	cx = mo >> 5
iv:
	if bm < cx {
		goto iw
	}
	mp = cx
ix:
	mq = 0
	if mq <= bm {
		goto iy
	}
	fE = mq
iz:
	mr = 0
	ti = m.G0
	fF = ti - 16
	m.G0 = fF
	*(*uint16)(unsafe.Add(a, uint32(fF)+14)) = uint16(ml)
	ms = cx - fE
	if fC < ms {
		goto iA
	}
	mt = ms
iB:
	mu = 0
	if mu <= fC {
		goto iC
	}
	fG = mu
iD:
	if fG <= 0 {
		cz = mr
		goto aM
	}
	cy = fD + fE<<1
	mv = fG << 1
iE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if ml == tj {
		goto iF
	}
	mw = 2
	mx = mv - mw
	if mx != 0 {
		cy = cy + mw
		mv = mx
		goto iE
	}
	cz = mr
aM:
	m.G0 = fF + 16
	if cz != 0 {
		goto iG
	}
	fH = -1
iH:
	if 0 <= fH {
		goto iI
	}
	tk = m.G0
	cA = tk - 16
	m.G0 = cA
	if d != 0 {
		goto iJ
	}
iK:
	m.G0 = cA + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 65799
	goto ac
l:
	fW = base.I32_extend16_s(az)
	m7 = fW >> 5
	tL = base.B2i32(fW < 0)
	if fW < 0 {
		goto iL
	}
	fX = m7
iM:
	if ay < fX {
		C = ay
		av = az
		mg = fX
		S = aR
		mh = m7
		aw = aA
		mi = tL
		goto ij
	}
	goto cP
iI:
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	ay = fH + 1
	az = tK
	aR = S
	aA = tJ
	goto l
in:
	if 0 < S {
		goto iN
	}
	mM = C - h
	if 65536 <= mM {
		goto iO
	}
	tA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < tA {
		bs = C
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	tB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if tB <= ax {
		goto iP
	}
	m5 = T
	fV = ax
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fV + 1
	tI = *(*int32)(unsafe.Add(a, uint32(m5)))
	bp = tI + fV<<4
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = m6
	*(*uint16)(unsafe.Add(a, uint32(bp)+10)) = uint16(m6)
	*(*uint16)(unsafe.Add(a, uint32(bp)+8)) = uint16(mM)
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bp))) = 10
	bs = C
	goto r
im:
	ay = aQ
	az = av
	aR = S + 1
	aA = aw
	goto l
ik:
	mj = b + 14
	goto il
io:
	bm = aQ
	goto ip
iq:
	mm = aw
	goto ir
is:
	fD = b + 14
	goto it
iu:
	cx = th
	goto iv
iw:
	mp = bm
	goto ix
iy:
	fE = mp
	goto iz
iA:
	mt = fC
	goto iB
iC:
	fG = mt
	goto iD
iF:
	cz = cy
	goto aM
iG:
	fH = (cz - fD) >> 1
	goto iH
iJ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	my = b + 8
	if h < 16 {
		bn = h
		goto aN
	}
	mz = 15
	mA = h - mz
	tl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fI = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fI < 0 {
		goto iR
	}
	mB = fI >> 5
iS:
	if uint32(mB) <= uint32(mA) {
		bn = mz
		goto aN
	}
	mC = 14
	tm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fI&2 != 0 {
		goto iT
	}
	mD = tm
iU:
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(mA<<1+mD))))
	if tn&64512 == 56320 {
		goto iV
	}
	mE = 15
iW:
	bn = mE
aN:
	fJ = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, my, h-bn, bn, fJ)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = fJ
	mF = 0
	*(*uint16)(unsafe.Add(a, uint32(fJ+bn<<1))) = uint16(mF)
	to = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fK = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fK < mF {
		goto iX
	}
	fL = fK >> 5
iY:
	mG = fL - h
	if mG < 16 {
		cB = mG
		goto aO
	}
	mH = 15
	mI = z + mH
	if uint32(fL) <= uint32(mI) {
		cB = mH
		goto aO
	}
	mJ = 14
	tp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fK&2 != 0 {
		goto iZ
	}
	mK = tp
i0:
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(mI<<1+mK))))
	if tq&64512 == 55296 {
		goto i1
	}
	mL = 15
i2:
	cB = mL
aO:
	fM = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, my, h, cB, fM)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = fM
	tr = 0
	*(*uint16)(unsafe.Add(a, uint32(fM+cB<<1))) = uint16(tr)
	goto iK
iR:
	mB = tl
	goto iS
iT:
	mD = b + mC
	goto iU
iV:
	mE = mC
	goto iW
iX:
	fL = to
	goto iY
iZ:
	mK = b + mJ
	goto i0
i1:
	mL = mJ
	goto i2
iN:
	ay = aQ
	az = av
	aR = S - 1
	aA = aw
	goto l
iO:
	ts = m.G0
	cC = ts - 16
	m.G0 = cC
	if d != 0 {
		goto i3
	}
i4:
	m.G0 = cC + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = 8
	goto ac
i3:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	mN = b + 8
	if h < 16 {
		bo = h
		goto aP
	}
	mO = 15
	mP = h - mO
	tt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fN = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fN < 0 {
		goto i5
	}
	mQ = fN >> 5
i6:
	if uint32(mQ) <= uint32(mP) {
		bo = mO
		goto aP
	}
	mR = 14
	tu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fN&2 != 0 {
		goto i7
	}
	mS = tu
i8:
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(mP<<1+mS))))
	if tv&64512 == 56320 {
		goto i9
	}
	mT = 15
ja:
	bo = mT
aP:
	fO = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, mN, h-bo, bo, fO)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = fO
	mU = 0
	*(*uint16)(unsafe.Add(a, uint32(fO+bo<<1))) = uint16(mU)
	tw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fP = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if fP < mU {
		goto jb
	}
	fQ = fP >> 5
jc:
	mV = fQ - h
	if mV < 16 {
		cD = mV
		goto aQ
	}
	mW = 15
	mX = z + mW
	if uint32(fQ) <= uint32(mX) {
		cD = mW
		goto aQ
	}
	mY = 14
	tx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if fP&2 != 0 {
		goto jd
	}
	mZ = tx
je:
	ty = int32(*(*uint16)(unsafe.Add(a, uint32(mX<<1+mZ))))
	if ty&64512 == 55296 {
		goto jf
	}
	m0 = 15
jg:
	cD = m0
aQ:
	fR = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, mN, h, cD, fR)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = fR
	tz = 0
	*(*uint16)(unsafe.Add(a, uint32(fR+cD<<1))) = uint16(tz)
	goto i4
i5:
	mQ = tt
	goto i6
i7:
	mS = b + mR
	goto i8
i9:
	mT = mR
	goto ja
jb:
	fQ = tw
	goto jc
jd:
	mZ = b + mY
	goto je
jf:
	m0 = mY
	goto jg
iP:
	if ax <= 0 {
		goto aL
	}
	m.StepsLeft = c - 1
	fS = Fn17080(m, ax<<5)
	a = m.M
	c = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	if fS == 0 {
		goto aL
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(T)))
	m2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ax < m2 {
		goto jh
	}
	fT = m2
ji:
	fU = ax << 1
	if fT < fU {
		goto jj
	}
	m3 = fU
jk:
	m4 = m3 << 4
	if m4 != 0 {
		goto jl
	}
jm:
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if tD != 0 {
		goto jn
	}
jo:
	tF = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+8)) = uint8(tF)
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(T))) = fS
	tG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	tH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m5 = tH
	fV = tG
	goto iQ
jh:
	fT = ax
	goto ji
jj:
	m3 = fT
	goto jk
jl:
	base.MemoryCopy(m, fS, m1, m4)
	goto jm
jn:
	m.StepsLeft = c - 1
	Fn17082(m, m1)
	a = m.M
	c = m.StepsLeft
	tE = m.ExcPending
	if tE != 0 {
		goto a
	}
	goto jo
iL:
	fX = aA
	goto iM
cQ:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bq
	fY = d + 8
	tM = *(*int32)(unsafe.Add(a, uint32(B)+16))
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if m8&2 != 0 {
		goto jp
	}
	m9 = tM
jq:
	tN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	na = base.I32_extend16_s(m8)
	if na < 0 {
		goto jr
	}
	cE = na >> 5
js:
	if bq < cE {
		goto jt
	}
	fZ = cE
ju:
	nb = m9 + fZ<<1
	if fY == nb {
		goto I
	}
	nc = cE - fZ
	if bq < nc {
		goto jv
	}
	f0 = nc
jw:
	if f0 <= 0 {
		goto I
	}
	nd = f0 << 1
	if nd == 0 {
		goto I
	}
	base.MemoryCopy(m, fY, nb, nd)
I:
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = fY
	ne = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(ne)
	tO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if f1 < ne {
		goto jx
	}
	f2 = f1 >> 5
jy:
	if 16 <= f2 {
		goto jz
	}
	br = f2
jA:
	ni = 0
	cF = d + 40
	tR = *(*int32)(unsafe.Add(a, uint32(B)+16))
	nj = int32(*(*uint16)(unsafe.Add(a, uint32(B)+4)))
	if nj&2 != 0 {
		goto jB
	}
	nk = tR
jC:
	tS = *(*int32)(unsafe.Add(a, uint32(B)+8))
	nl = base.I32_extend16_s(nj)
	if nl < 0 {
		goto jD
	}
	cG = nl >> 5
jE:
	if ni < cG {
		goto jF
	}
	f3 = cG
jG:
	nm = nk + f3<<1
	if cF == nm {
		goto J
	}
	nn = cG - f3
	if br < nn {
		goto jH
	}
	no = nn
jI:
	np = 0
	if np <= br {
		goto jJ
	}
	f4 = np
jK:
	if f4 <= 0 {
		goto J
	}
	nq = f4 << 1
	if nq == 0 {
		goto J
	}
	base.MemoryCopy(m, cF, nm, nq)
J:
	*(*int32)(unsafe.Add(a, uint32(cv)+8)) = cF
	tT = 0
	*(*uint16)(unsafe.Add(a, uint32(cF+br<<1))) = uint16(tT)
	goto cR
jp:
	m9 = b + 14
	goto jq
jr:
	cE = tN
	goto js
jt:
	fZ = bq
	goto ju
jv:
	f0 = bq
	goto jw
jx:
	f2 = tO
	goto jy
jz:
	nf = 14
	tP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f1&2 != 0 {
		goto jL
	}
	ng = tP
jM:
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(ng)+28)))
	if tQ&64512 == 55296 {
		goto jN
	}
	nh = 15
jO:
	br = nh
	goto jA
jL:
	ng = b + nf
	goto jM
jN:
	nh = nf
	goto jO
jB:
	nk = b + 14
	goto jC
jD:
	cG = tS
	goto jE
jF:
	f3 = ni
	goto jG
jH:
	no = br
	goto jI
jJ:
	f4 = no
	goto jK
aR:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto ab
cK:
	tV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if tV <= V {
		goto jP
	}
	f8 = V
	nw = nr
jQ:
	nx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f8 + nx
	bu = nw + f8<<4
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = 0
	*(*uint16)(unsafe.Add(a, uint32(bu)+10)) = uint16(bt)
	*(*uint16)(unsafe.Add(a, uint32(bu)+8)) = uint16(nx)
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bu))) = 6
	goto ab
jP:
	if V <= 0 {
		goto aR
	}
	m.StepsLeft = c - 1
	f5 = Fn17080(m, V<<5)
	a = m.M
	c = m.StepsLeft
	tW = m.ExcPending
	if tW != 0 {
		goto a
	}
	if f5 == 0 {
		goto aR
	}
	ns = *(*int32)(unsafe.Add(a, uint32(U)))
	nt = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if V < nt {
		goto jR
	}
	f6 = nt
jS:
	f7 = V << 1
	if f6 < f7 {
		goto jT
	}
	nu = f7
jU:
	nv = nu << 4
	if nv != 0 {
		goto jV
	}
jW:
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if tX != 0 {
		goto jX
	}
jY:
	*(*int32)(unsafe.Add(a, uint32(U))) = f5
	tZ = 1
	*(*uint8)(unsafe.Add(a, uint32(U)+8)) = uint8(tZ)
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = f7
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f8 = t2
	nw = t1
	goto jQ
jR:
	f6 = V
	goto jS
jT:
	nu = f6
	goto jU
jV:
	base.MemoryCopy(m, f5, ns, nv)
	goto jW
jX:
	m.StepsLeft = c - 1
	Fn17082(m, ns)
	a = m.M
	c = m.StepsLeft
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	goto jY
bu:
	if X <= 0 {
		goto S
	}
	m.StepsLeft = c - 1
	f9 = Fn17080(m, X<<5)
	a = m.M
	c = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	if f9 == 0 {
		goto S
	}
	nA = *(*int32)(unsafe.Add(a, uint32(W)))
	nB = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X < nB {
		goto jZ
	}
	ga = nB
j0:
	gb = X << 1
	if ga < gb {
		goto j1
	}
	nC = gb
j2:
	nD = nC << 4
	if nD != 0 {
		goto j3
	}
j4:
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if t5 != 0 {
		goto j5
	}
j6:
	*(*int32)(unsafe.Add(a, uint32(W))) = f9
	t7 = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+8)) = uint8(t7)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = gb
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gc = ua
	nE = t9
	goto bv
jZ:
	ga = X
	goto j0
j1:
	nC = ga
	goto j2
j3:
	base.MemoryCopy(m, f9, nA, nD)
	goto j4
j5:
	m.StepsLeft = c - 1
	Fn17082(m, nA)
	a = m.M
	c = m.StepsLeft
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	goto j6
bd:
	nG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ue = *(*int32)(unsafe.Add(a, uint32(nG)))
	ab = nG
	gH = ue
	goto N
be:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	uf = *(*int32)(unsafe.Add(a, uint32(nI)))
	if uf != 0 {
		ab = nH
		gH = nI
		goto N
	}
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cH
	nJ = b + 8
	gd = 0
	ge = d + 8
	m.StepsLeft = c - 1
	Fn17215(m, nJ, gd, cH, ge)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = ge
	*(*uint16)(unsafe.Add(a, uint32(ge))) = uint16(gd)
	uh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gf = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gf < gd {
		goto j7
	}
	gg = gf >> 5
j8:
	nK = gg - cH
	if nK < 16 {
		cJ = nK
		goto aS
	}
	if uint32(gg) <= 14 {
		cJ = 15
		goto aS
	}
	nL = 14
	ui = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gf&2 != 0 {
		goto j9
	}
	nM = ui
ka:
	uj = int32(*(*uint16)(unsafe.Add(a, uint32(28+nM))))
	if uj&64512 == 55296 {
		goto kb
	}
	nN = 15
kc:
	cJ = nN
aS:
	gh = d + 40
	m.StepsLeft = c - 1
	Fn17215(m, nJ, cH, cJ, gh)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cI)+8)) = gh
	uk = 0
	*(*uint16)(unsafe.Add(a, uint32(gh+cJ<<1))) = uint16(uk)
	goto bh
j7:
	gg = uh
	goto j8
j9:
	nM = b + nL
	goto ka
kb:
	nN = nL
	goto kc
aT:
	bw = aB
	gi = 1
	goto P
aU:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	uW = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(uW)
	aT = cP
	goto j
bo:
	cK = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	nP = 39
	if bw <= -2 {
		goto kd
	}
	nQ = bw + 1
	nR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nS = cK >> 5
	if cK < 0 {
		goto ke
	}
	gj = nS
kf:
	if nQ < gj {
		goto kg
	}
	nT = gj
kh:
	nU = nS
	nV = nR
	bx = nT
ki:
	if cK < 0 {
		goto kj
	}
	nW = nU
kk:
	gk = nW - bx
	um = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(bC)+4)))
	if nX&2 != 0 {
		goto kl
	}
	gl = um
km:
	un = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	nY = base.I32_extend16_s(nX)
	if nY < 0 {
		goto kn
	}
	cL = nY >> 5
ko:
	if bx < cL {
		goto kp
	}
	nZ = cL
kq:
	n0 = 0
	if n0 <= bx {
		goto kr
	}
	gm = n0
ks:
	n1 = 0
	uo = m.G0
	gn = uo - 16
	m.G0 = gn
	*(*uint16)(unsafe.Add(a, uint32(gn)+14)) = uint16(nP)
	n2 = cL - gm
	if gk < n2 {
		goto kt
	}
	n3 = n2
ku:
	n4 = 0
	if n4 <= gk {
		goto kv
	}
	gp = n4
kw:
	if gp <= 0 {
		cN = n1
		goto aV
	}
	cM = gl + gm<<1
	n5 = gp << 1
kx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	up = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	if nP == up {
		goto ky
	}
	n6 = 2
	n7 = n5 - n6
	if n7 != 0 {
		cM = cM + n6
		n5 = n7
		goto kx
	}
	cN = n1
aV:
	m.G0 = gn + 16
	if cN != 0 {
		goto kz
	}
	cO = -1
kA:
	if 0 <= cO {
		goto kB
	}
	uL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ol = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if ol < 0 {
		goto kC
	}
	cP = ol >> 5
kD:
	uM = *(*int32)(unsafe.Add(a, uint32(f)))
	if uM <= 0 {
		goto kE
	}
kF:
	uV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(uV)
	aT = cP
	goto j
kd:
	ul = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nU = cK >> 5
	nV = ul
	bx = 0
	goto ki
ke:
	gj = nR
	goto kf
kg:
	nT = nQ
	goto kh
kj:
	nW = nV
	goto kk
kl:
	gl = bC + 6
	goto km
kn:
	cL = un
	goto ko
kp:
	nZ = bx
	goto kq
kr:
	gm = nZ
	goto ks
kt:
	n3 = gk
	goto ku
kv:
	gp = n3
	goto kw
ky:
	cN = cM
	goto aV
kz:
	cO = (cN - gl) >> 1
	goto kA
kB:
	aB = cO + 1
	uq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gq = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if gq < 0 {
		goto kG
	}
	n8 = gq >> 5
kH:
	if uint32(n8) <= uint32(aB) {
		goto aW
	}
	ur = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gq&2 != 0 {
		goto kI
	}
	n9 = ur
kJ:
	us = int32(*(*uint16)(unsafe.Add(a, uint32(aB<<1+n9))))
	if us != 39 {
		goto aW
	}
	ut = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ut {
		gG = aB
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uu = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uu <= aC {
		goto kK
	}
	gu = aC
	oe = Y
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gu + 1
	uB = *(*int32)(unsafe.Add(a, uint32(oe)))
	gv = uB + gu<<4
	*(*int64)(unsafe.Add(a, uint32(gv)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(gv)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(gv))) = 2
	gG = aB
	goto Q
aW:
	of = 0
	uC = *(*int32)(unsafe.Add(a, uint32(f)))
	if of < uC {
		bA = of
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uD = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uD <= aD {
		goto kM
	}
	gz = aD
	ok = Z
kN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gz + 1
	uK = *(*int32)(unsafe.Add(a, uint32(ok)))
	gA = uK + gz<<4
	*(*int64)(unsafe.Add(a, uint32(gA)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(gA))) = 2
	bz = aB
	goto n
kG:
	n8 = uq
	goto kH
kI:
	n9 = gX
	goto kJ
kK:
	if aC <= 0 {
		goto aT
	}
	m.StepsLeft = c - 1
	gr = Fn17080(m, aC<<5)
	a = m.M
	c = m.StepsLeft
	uv = m.ExcPending
	if uv != 0 {
		goto a
	}
	if gr == 0 {
		goto aT
	}
	oa = *(*int32)(unsafe.Add(a, uint32(Y)))
	ob = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aC < ob {
		goto kO
	}
	gs = ob
kP:
	gt = aC << 1
	if gs < gt {
		goto kQ
	}
	oc = gt
kR:
	od = oc << 4
	if od != 0 {
		goto kS
	}
kT:
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if uw != 0 {
		goto kU
	}
kV:
	uy = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+8)) = uint8(uy)
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(Y))) = gr
	uz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gu = uA
	oe = uz
	goto kL
kO:
	gs = aC
	goto kP
kQ:
	oc = gs
	goto kR
kS:
	base.MemoryCopy(m, gr, oa, od)
	goto kT
kU:
	m.StepsLeft = c - 1
	Fn17082(m, oa)
	a = m.M
	c = m.StepsLeft
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
	goto kV
kM:
	if aD <= 0 {
		goto i
	}
	m.StepsLeft = c - 1
	gw = Fn17080(m, aD<<5)
	a = m.M
	c = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if gw == 0 {
		goto i
	}
	og = *(*int32)(unsafe.Add(a, uint32(Z)))
	oh = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aD < oh {
		goto kW
	}
	gx = oh
kX:
	gy = aD << 1
	if gx < gy {
		goto kY
	}
	oi = gy
kZ:
	oj = oi << 4
	if oj != 0 {
		goto k0
	}
k1:
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if uF != 0 {
		goto k2
	}
k3:
	uH = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(uH)
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = gy
	*(*int32)(unsafe.Add(a, uint32(Z))) = gw
	uI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gz = uJ
	ok = uI
	goto kN
kW:
	gx = aD
	goto kX
kY:
	oi = gx
	goto kZ
k0:
	base.MemoryCopy(m, gw, og, oj)
	goto k1
k2:
	m.StepsLeft = c - 1
	Fn17082(m, og)
	a = m.M
	c = m.StepsLeft
	uG = m.ExcPending
	if uG != 0 {
		goto a
	}
	goto k3
kC:
	cP = uL
	goto kD
kE:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uN <= aE {
		goto k4
	}
	gE = aE
	oq = aa
k5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gE + 1
	uU = *(*int32)(unsafe.Add(a, uint32(oq)))
	gF = uU + gE<<4
	*(*int64)(unsafe.Add(a, uint32(gF)+8)) = 2555904
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(gF))) = 3
	goto kF
k4:
	if aE <= 0 {
		goto aU
	}
	m.StepsLeft = c - 1
	gB = Fn17080(m, aE<<5)
	a = m.M
	c = m.StepsLeft
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	if gB == 0 {
		goto aU
	}
	om = *(*int32)(unsafe.Add(a, uint32(aa)))
	on = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aE < on {
		goto k6
	}
	gC = on
k7:
	gD = aE << 1
	if gC < gD {
		goto k8
	}
	oo = gD
k9:
	op = oo << 4
	if op != 0 {
		goto la
	}
lb:
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if uP != 0 {
		goto lc
	}
ld:
	uR = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(uR)
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(aa))) = gB
	uS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	uT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gE = uT
	oq = uS
	goto k5
k6:
	gC = aE
	goto k7
k8:
	oo = gC
	goto k9
la:
	base.MemoryCopy(m, gB, om, op)
	goto lb
lc:
	m.StepsLeft = c - 1
	Fn17082(m, om)
	a = m.M
	c = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	goto ld
aX:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto bn
bl:
	if ac <= 0 {
		goto aX
	}
	m.StepsLeft = c - 1
	gI = Fn17080(m, ac<<5)
	a = m.M
	c = m.StepsLeft
	uY = m.ExcPending
	if uY != 0 {
		goto a
	}
	if gI == 0 {
		goto aX
	}
	or = *(*int32)(unsafe.Add(a, uint32(ab)))
	os = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ac < os {
		goto le
	}
	gJ = os
lf:
	gK = ac << 1
	if gJ < gK {
		goto lg
	}
	ot = gK
lh:
	ou = ot << 4
	if ou != 0 {
		goto li
	}
lj:
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if uZ != 0 {
		goto lk
	}
ll:
	*(*int32)(unsafe.Add(a, uint32(ab))) = gI
	u1 = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+8)) = uint8(u1)
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = gK
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gL = u4
	ov = u3
	goto bm
le:
	gJ = ac
	goto lf
lg:
	ot = gJ
	goto lh
li:
	base.MemoryCopy(m, gI, or, ou)
	goto lj
lk:
	m.StepsLeft = c - 1
	Fn17082(m, or)
	a = m.M
	c = m.StepsLeft
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	goto ll
bj:
	oy = j
	goto bk
}
func Fn19612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, d8, W, d9, bF, e, g, X, av, A, ea, Y, bG, aw, ax, eb int32
	var bH, ay, bI, p, bJ, Z, ec, bK, bL, B, ed, q, f, aa, c, bM int32
	var ee, ef, bN, eg, eh, ei, ej, bO, az, ek, r, C, aA, s, bP, aB int32
	var h, aC, el, l, i, em, aD, en, bQ, bR, aE, aF, bS, bT, eo, ep int32
	var eq, er, es, bU, aG, et, D, bV, eu, bW, aH, aI, aJ, bX, ab, bY int32
	var j, ev, ew, ex, aK, bZ, b0, aL, E, t, ey, b1, b2, u, b3, ez int32
	var aM, ac, b4, b5, aN, b6, F, eA, b7, eB, aO, aP, b8, b9, aQ, ca int32
	var aR, cb, cc, cd, ce, cf, G, eC, ad, cg, aS, ch, ci, aT, eD, cj int32
	var aU, ck, v, cl, ae, eE, cm, cn, H, d, eF, aV, w, eG, co, I int32
	var aW, x, cp, aX, n, eH, af, cq, cr, cs, eI, aY, ct, cu, eJ, cv int32
	var eK, cw, J, aZ, cx, eL, a0, a1, cy, cz, cA, eM, cB, eN, cC, ag int32
	var a2, eO, cD, eP, eQ, eR, o, k, eS, a3, eT, cE, cF, a4, a5, cG int32
	var cH, eU, eV, eW, eX, eY, a6, cI, eZ, K, cJ, e0, cK, ah, cL, e1 int32
	var a7, ai, cM, cN, a8, cO, cP, cQ, L, e2, cR, e3, a9, ba, cS, cT int32
	var bb, cU, bc, cV, cW, cX, cY, cZ, N, c0, aj, bd, be, e4, e5, ak int32
	var c1, bf, bg, e6, c2, bh, c3, y, c4, al, e7, c5, c6, O, c7, c8 int32
	var e8, bi, c9, e9, da, fa, fb, am, db, dc, dd, fc, bj, de, df, fd int32
	var dg, fe, dh, P, bk, di, ff, bl, bm, dj, dk, dl, fg, dm, fh, dn int32
	var an, bn, fi, do, fj, fk, fl, fm, ao, dp, dq, dr, fn, bo, ds, dt int32
	var fo, du, fp, dv, Q, bp, dw, fq, bq, br, dx, dy, dz, fr, dA, fs int32
	var dB, ap, bs, ft, fu, aq, dC, dD, dE, fv, bt, dF, dG, fw, dH, fx int32
	var dI, R, bu, dJ, fy, bv, bw, dK, dL, dM, fz, dN, fA, dO, ar, bx int32
	var fB, dP, S, by, fC, dQ, dR, fD, dS, as, bz, dT, dU, bA, dV, dW int32
	var fE, bB, bC, fF, dX, fG, dY, T, dZ, at, fH, d0, d1, fI, d2, au int32
	var bD, d3, d4, d5, d6, bE, d7, fJ, U, z int32
	_ = ee
	V = 0
	d8 = m.G0
	W = d8 - 16
	m.G0 = W
	d9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if V < d9 {
		z = V
		goto c
	}
	bF = 3
	e = l0 + 8
	g = l0 + 14
	X = l2
	av = V
	A = V
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if Y&2 != 0 {
		goto K
	}
	bG = ea
L:
	if Y&17 != 0 {
		goto M
	}
	aw = bG
N:
	ax = aw + X<<1
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y < 0 {
		goto O
	}
	bH = Y >> 5
P:
	ay = bH - X
	if ay <= 0 {
		B = ax
		goto d
	}
	bI = 1
	p = ax
	bJ = ay + bI
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 256 <= uint32(Z) {
		goto R
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[8]))))
	if ec&4 == 0 {
		B = p
		goto d
	}
S:
	bK = 1
	bL = bJ - bK
	if bK < bL {
		p = p + 2
		bJ = bL
		goto Q
	}
	B = ax + ay<<(uint(bI)%32)
d:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if q < 0 {
		goto T
	}
	f = q >> 5
U:
	aa = B - aw
	c = aa >> 1
	bM = base.B2i32(f == c)
	if bM == 0 {
		goto V
	}
W:
	if 0 < l3 {
		goto X
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	if bM^base.B2i32(ej == 0) != 0 {
		goto o
	}
b:
	fu = m.G0
	aq = fu - 16
	m.G0 = aq
	if l4 != 0 {
		goto Y
	}
Z:
	m.G0 = aq + 16
aa:
	U = 65799
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = U
	z = 0
c:
	m.G0 = W + 16
	m.StepsLeft = b
	return z
o:
	if A&255 != 0 {
		z = c
		goto c
	}
	dP = 65807
	if l4 == 0 {
		U = dP
		goto e
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = S
	by = l4 + 8
	fC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dQ&2 != 0 {
		goto ab
	}
	dR = fC
ac:
	fD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dS = base.I32_extend16_s(dQ)
	if dS < 0 {
		goto ad
	}
	as = dS >> 5
ae:
	if S < as {
		goto af
	}
	bz = as
ag:
	dT = dR + bz<<1
	if by == dT {
		goto k
	}
	dU = as - bz
	if S < dU {
		goto ah
	}
	bA = dU
ai:
	if bA <= 0 {
		goto k
	}
	dV = bA << 1
	if dV == 0 {
		goto k
	}
	base.MemoryCopy(m, by, dT, dV)
k:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = by
	dW = 0
	*(*uint16)(unsafe.Add(a, uint32(l4)+8)) = uint16(dW)
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bB < dW {
		goto aj
	}
	bC = bB >> 5
ak:
	if 16 <= bC {
		goto al
	}
	T = bC
am:
	dZ = 0
	at = l4 + 40
	fH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if d0&2 != 0 {
		goto an
	}
	d1 = fH
ao:
	fI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d2 = base.I32_extend16_s(d0)
	if d2 < 0 {
		goto ap
	}
	au = d2 >> 5
aq:
	if dZ < au {
		goto ar
	}
	bD = au
as:
	d3 = d1 + bD<<1
	if at == d3 {
		goto l
	}
	d4 = au - bD
	if T < d4 {
		goto at
	}
	d5 = d4
au:
	d6 = 0
	if d6 <= T {
		goto av
	}
	bE = d6
aw:
	if bE <= 0 {
		goto l
	}
	d7 = bE << 1
	if d7 == 0 {
		goto l
	}
	base.MemoryCopy(m, at, d3, d7)
l:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = at
	fJ = 0
	*(*uint16)(unsafe.Add(a, uint32(at+T<<1))) = uint16(fJ)
	U = dP
	goto e
ax:
	fm = m.G0
	ao = fm - 16
	m.G0 = ao
	if l4 != 0 {
		goto ay
	}
az:
	m.G0 = ao + 16
	U = 8
	goto e
K:
	bG = g
	goto L
M:
	aw = 0
	goto N
O:
	bH = eb
	goto P
R:
	if uint32((Z-8234)&65535) < 65508 {
		B = p
		goto d
	}
	if 24 <= uint32((Z-8208)&65535) {
		goto S
	}
	B = p
	goto d
p:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch l1 - bF {
	case 0, 2:
		goto aA
	default:
	}
q:
	if q&2 != 0 {
		goto aB
	}
	bW = bO
aC:
	if q&17 != 0 {
		goto aD
	}
	aH = bW
aE:
	aI = aH + aa
	aJ = f - c
	if aJ <= 0 {
		aL = aI
		goto r
	}
	bX = 1
	ab = aI
	bY = aJ + bX
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(j) <= 255 {
		goto aG
	}
	if uint32(j) < 8206 {
		goto s
	}
	if uint32(j) <= 12336 {
		goto aH
	}
	if 264 < uint32((j+706)&65535) {
		goto s
	}
	aK = base.B2i32(uint32((j+443)&65535) < 65275)
t:
	if aK != 0 {
		aL = ab
		goto r
	}
s:
	bZ = 1
	b0 = bY - bZ
	if bZ < b0 {
		ab = ab + 2
		bY = b0
		goto aF
	}
	aL = aI + aJ<<(uint(bX)%32)
r:
	E = (aL - aH) >> 1
	if E == c {
		goto b
	}
	t = E - c
	if base.B2i32(t == 6)&(base.B2i32(l1 == bF)|base.B2i32(l1 == 5)) != 0 {
		goto aI
	}
	if 65536 <= t {
		goto u
	}
v:
	eR = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < eR {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if eS <= o {
		goto aJ
	}
	a6 = o
	cI = k
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = a6 + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	K = eZ + a6<<4
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(K)+10)) = uint16(cJ)
	*(*uint16)(unsafe.Add(a, uint32(K)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(K))) = 11
w:
	cK = 1
	ah = 5
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if cL&cK != 0 {
		N = 255
		goto f
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = base.I32_extend16_s(cL)
	if a7 < 0 {
		goto aL
	}
	ai = a7 >> 5
aM:
	if c < ai {
		goto aN
	}
	cM = ai
aO:
	cN = 0
	if cN <= c {
		goto aP
	}
	a8 = cN
aQ:
	cO = ai - a8
	if t < cO {
		goto aR
	}
	cP = cO
aS:
	cQ = 0
	if cQ <= t {
		goto aT
	}
	L = cQ
aU:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cR = 55426362
	e3 = base.B2i32(L < ah)
	a9 = base.B2i32(ah < L) - e3
	if L < ah {
		goto aV
	}
	ba = ah
aW:
	if ba <= 0 {
		N = a9
		goto f
	}
	if a7&2 != 0 {
		goto aX
	}
	cS = e2
aY:
	cT = a8<<1 + cS
	if cT == cR {
		N = a9
		goto f
	}
	bb = cT
	cU = ba + 1
	bc = cR
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if cV == cW {
		goto a0
	}
	N = int32(uint32(cV-cW)>>15) | 1
f:
	if base.I32_extend8_s(N) != 0 {
		goto a1
	}
	c0 = cK
a2:
	aj = E
	bd = c0
x:
	be = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if be < e4 {
		z = be
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if ak&2 != 0 {
		goto a3
	}
	c1 = e5
a4:
	if ak&17 != 0 {
		goto a5
	}
	bf = c1
a6:
	bg = bf + aj<<1
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak < 0 {
		goto a7
	}
	c2 = ak >> 5
a8:
	bh = c2 - aj
	if bh <= 0 {
		O = bg
		goto g
	}
	c3 = 1
	y = bg
	c4 = bh + c3
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if 256 <= uint32(al) {
		goto ba
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[8]))))
	if e7&4 == 0 {
		O = y
		goto g
	}
bb:
	c5 = 1
	c6 = c4 - c5
	if c5 < c6 {
		y = y + 2
		c4 = c6
		goto a9
	}
	O = bg + bh<<(uint(c3)%32)
g:
	c7 = O - bf
	c8 = c7 >> 1
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bi < 0 {
		goto bc
	}
	c9 = bi >> 5
bd:
	if uint32(c8) < uint32(c9) {
		goto be
	}
bf:
	fb = m.G0
	am = fb - 16
	m.G0 = am
	if l4 != 0 {
		goto bg
	}
bh:
	m.G0 = am + 16
	goto aa
T:
	f = ed
	goto U
V:
	ee = base.B2i32(uint32(f) <= uint32(c))
	if uint32(f) <= uint32(c) {
		goto p
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q&2 != 0 {
		goto bi
	}
	bN = ef
bj:
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(bN+aa))))
	if eg != 125 {
		goto p
	}
	goto W
bi:
	bN = g
	goto bj
X:
	if f == c {
		goto b
	}
	goto o
u:
	goto ax
y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	m.StepsLeft = b - 1
	Fn19610(m, l0, r, h, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aj = h
	bd = A
	goto x
aA:
	if uint32(f) <= uint32(c) {
		goto q
	}
	if q&2 != 0 {
		goto bk
	}
	az = bO
bl:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(az+aa))))
	if ek != 61 {
		goto q
	}
	r = c + 1
	if base.B2i32(f <= r)|base.B2i32(uint32(f) <= uint32(r)) != 0 {
		h = r
		goto h
	}
	C = r
	aA = az + c<<1 + 2
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if uint32(s) <= 47 {
		goto bn
	}
	if base.B2i32(s == 69)|base.B2i32(uint32(s) < 58)|base.B2i32(s == 8734) != 0 {
		goto A
	}
	if s != 101 {
		h = C
		goto h
	}
A:
	aB = C + 1
	if base.B2i32(aB < f)&base.B2i32(uint32(aB) < uint32(f)) != 0 {
		C = aB
		aA = aA + 2
		goto bm
	}
	h = f
h:
	aC = h - c
	if aC == 1 {
		goto b
	}
	if 65536 <= aC {
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(l5)))
	if el <= 0 {
		goto bo
	}
bp:
	m.StepsLeft = b - 1
	Fn19610(m, l0, r, h, 0, l4, l5)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	aj = h
	bd = A
	goto x
bk:
	az = g
	goto bl
bn:
	bP = s - 43
	if 3 < uint32(bP) {
		h = C
		goto h
	}
	if bP != 1 {
		goto A
	}
	h = C
	goto h
bo:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	em = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if em <= l {
		goto bq
	}
	bU = i
	aG = l
br:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aG + 1
	et = *(*int32)(unsafe.Add(a, uint32(bU)))
	D = et + aG<<4
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bV
	*(*uint16)(unsafe.Add(a, uint32(D)+10)) = uint16(bV)
	*(*uint16)(unsafe.Add(a, uint32(D)+8)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D))) = 11
	goto bp
bq:
	if l <= 0 {
		goto z
	}
	m.StepsLeft = b - 1
	aD = Fn17080(m, l<<5)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if aD == 0 {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if l < bR {
		goto bs
	}
	aE = bR
bt:
	aF = l << 1
	if aE < aF {
		goto bu
	}
	bS = aF
bv:
	bT = bS << 4
	if bT != 0 {
		goto bw
	}
bx:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if eo != 0 {
		goto by
	}
bz:
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	er = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	es = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bU = er
	aG = es
	goto br
a:
	m.StepsLeft = b
	return 0
bs:
	aE = l
	goto bt
bu:
	bS = aE
	goto bv
bw:
	base.MemoryCopy(m, aD, bQ, bT)
	goto bx
by:
	m.StepsLeft = b - 1
	Fn17082(m, bQ)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto bz
aB:
	bW = g
	goto aC
aD:
	aH = 0
	goto aE
aG:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))))
	aK = ev & 1
	goto t
aH:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+-8192)>>5))+uint32(_consts[9]))))
	ex = *(*int32)(unsafe.Add(a, uint32(ew<<2)+uint32(_consts[10])))
	aK = int32(uint32(ex)>>(uint(j)%32)) & 1
	goto t
aI:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if b1 < 0 {
		goto bA
	}
	b2 = b1 >> 5
bB:
	if b2 <= E {
		goto v
	}
	u = 7
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if b3&1 != 0 {
		G = 255
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = base.I32_extend16_s(b3)
	if aM < 0 {
		goto bC
	}
	ac = aM >> 5
bD:
	if c < ac {
		goto bE
	}
	b4 = ac
bF:
	b5 = 0
	if b5 <= c {
		goto bG
	}
	aN = b5
bH:
	b6 = ac - aN
	if u < b6 {
		goto bI
	}
	F = b6
bJ:
	eA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b7 = 55426348
	eB = base.B2i32(F < u)
	aO = base.B2i32(u < F) - eB
	if F < u {
		goto bK
	}
	aP = u
bL:
	if aP <= 0 {
		G = aO
		goto i
	}
	if aM&2 != 0 {
		goto bM
	}
	b8 = eA
bN:
	b9 = aN<<1 + b8
	if b9 == b7 {
		G = aO
		goto i
	}
	aQ = b9
	ca = aP + 1
	aR = b7
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if cb == cc {
		goto bP
	}
	G = int32(uint32(cb-cc)>>15) | 1
i:
	if base.I32_extend8_s(G) != 0 {
		goto v
	}
	if av != 0 {
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if ad&2 != 0 {
		goto bQ
	}
	cg = eC
bR:
	if ad&17 != 0 {
		goto bS
	}
	aS = cg
bT:
	ch = 1
	ci = E + ch
	aT = aS + ci<<(uint(ch)%32)
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad < 0 {
		goto bU
	}
	cj = ad >> 5
bV:
	aU = cj - ci
	if aU <= 0 {
		H = aT
		goto j
	}
	ck = 1
	v = aT
	cl = aU + ck
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if 256 <= uint32(ae) {
		goto bX
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[8]))))
	if eE&4 == 0 {
		H = v
		goto j
	}
bY:
	cm = 1
	cn = cl - cm
	if cm < cn {
		v = v + 2
		cl = cn
		goto bW
	}
	H = aT + aU<<(uint(ck)%32)
j:
	d = (H - aS) >> 1
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aV < 0 {
		goto bZ
	}
	w = aV >> 5
b0:
	if base.B2i32(w <= d)|base.B2i32(uint32(w) <= uint32(d)) != 0 {
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aV&2 != 0 {
		goto b1
	}
	co = eG
b2:
	I = d
	aW = d<<1 + co
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if uint32(x) <= 47 {
		goto b4
	}
	if base.B2i32(x == 69)|base.B2i32(uint32(x) < 58)|base.B2i32(x == 8734) != 0 {
		goto B
	}
	if x != 101 {
		n = I
		goto m
	}
B:
	aX = I + 1
	if base.B2i32(aX < w)&base.B2i32(uint32(aX) < uint32(w)) != 0 {
		I = aX
		aW = aW + 2
		goto b3
	}
	n = w
m:
	if n == d {
		goto b
	}
	if 65536 <= n-d {
		goto b5
	}
	cD = 0
	m.StepsLeft = b - 1
	Fn19610(m, l0, d, n, cD, l4, l5)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if eQ <= 0 {
		X = n
		av = 1
		goto n
	}
	z = cD
	goto c
bA:
	b2 = ey
	goto bB
bC:
	ac = ez
	goto bD
bE:
	b4 = c
	goto bF
bG:
	aN = b4
	goto bH
bI:
	F = u
	goto bJ
bK:
	aP = F
	goto bL
bM:
	b8 = l0 + 14
	goto bN
bP:
	cd = 2
	ce = 1
	cf = ca - ce
	if ce < cf {
		aQ = aQ + cd
		ca = cf
		aR = aR + cd
		goto bO
	}
	G = aO
	goto i
bQ:
	cg = g
	goto bR
bS:
	aS = 0
	goto bT
bU:
	cj = eD
	goto bV
bX:
	if uint32((ae-8234)&65535) < 65508 {
		H = v
		goto j
	}
	if 24 <= uint32((ae-8208)&65535) {
		goto bY
	}
	H = v
	goto j
bZ:
	w = eF
	goto b0
b1:
	co = g
	goto b2
b4:
	cp = x - 43
	if 3 < uint32(cp) {
		n = I
		goto m
	}
	if cp != 1 {
		goto B
	}
	n = I
	goto m
b5:
	eH = m.G0
	af = eH - 16
	m.G0 = af
	if l4 != 0 {
		goto b6
	}
b7:
	m.G0 = af + 16
	U = 8
	goto e
b6:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = d
	cq = l0 + 8
	if d < 16 {
		J = d
		goto C
	}
	cr = 15
	cs = d - cr
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if aY < 0 {
		goto b8
	}
	ct = aY >> 5
b9:
	if uint32(ct) <= uint32(cs) {
		J = cr
		goto C
	}
	cu = 14
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aY&2 != 0 {
		goto ca
	}
	cv = eJ
cb:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(cs<<1+cv))))
	if eK&64512 == 56320 {
		goto cc
	}
	cw = 15
cd:
	J = cw
C:
	aZ = l4 + 8
	m.StepsLeft = b - 1
	Fn17215(m, cq, d-J, J, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aZ
	cx = 0
	*(*uint16)(unsafe.Add(a, uint32(aZ+J<<1))) = uint16(cx)
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if a0 < cx {
		goto ce
	}
	a1 = a0 >> 5
cf:
	cy = a1 - d
	if cy < 16 {
		ag = cy
		goto D
	}
	cz = d + 14
	if uint32(a1) <= uint32(cz) {
		ag = 15
		goto D
	}
	cA = 14
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a0&2 != 0 {
		goto cg
	}
	cB = eM
ch:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(cz<<1+cB))))
	if eN&64512 == 55296 {
		goto ci
	}
	cC = 15
cj:
	ag = cC
D:
	a2 = l4 + 40
	m.StepsLeft = b - 1
	Fn17215(m, cq, d, ag, a2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = a2
	eO = 0
	*(*uint16)(unsafe.Add(a, uint32(a2+ag<<1))) = uint16(eO)
	goto b7
b8:
	ct = eI
	goto b9
ca:
	cv = l0 + cu
	goto cb
cc:
	cw = cu
	goto cd
ce:
	a1 = eL
	goto cf
cg:
	cB = l0 + cA
	goto ch
ci:
	cC = cA
	goto cj
aJ:
	if o <= 0 {
		goto y
	}
	m.StepsLeft = b - 1
	a3 = Fn17080(m, o<<5)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if a3 == 0 {
		goto y
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if o < cF {
		goto ck
	}
	a4 = cF
cl:
	a5 = o << 1
	if a4 < a5 {
		goto cm
	}
	cG = a5
cn:
	cH = cG << 4
	if cH != 0 {
		goto co
	}
cp:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if eU != 0 {
		goto cq
	}
cr:
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a6 = eY
	cI = eX
	goto aK
ck:
	a4 = o
	goto cl
cm:
	cG = a4
	goto cn
co:
	base.MemoryCopy(m, a3, cE, cH)
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn17082(m, cE)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto cr
aL:
	ai = e1
	goto aM
aN:
	cM = c
	goto aO
aP:
	a8 = cM
	goto aQ
aR:
	cP = t
	goto aS
aT:
	L = cP
	goto aU
aV:
	ba = L
	goto aW
aX:
	cS = l0 + 14
	goto aY
a0:
	cX = 2
	cY = 1
	cZ = cU - cY
	if cY < cZ {
		bb = bb + cX
		cU = cZ
		bc = bc + cX
		goto aZ
	}
	N = a9
	goto f
a1:
	c0 = A
	goto a2
cs:
	do = 1
	m.StepsLeft = b - 1
	fj = Fn19603(m, l0, c8, do, l3+1, l1, l4, l5)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fl <= 0 {
		X = fj
		av = do
		A = bd
		goto n
	}
	z = be
	goto c
a3:
	c1 = g
	goto a4
a5:
	bf = 0
	goto a6
a7:
	c2 = e6
	goto a8
ba:
	if uint32((al-8234)&65535) < 65508 {
		O = y
		goto g
	}
	if 24 <= uint32((al-8208)&65535) {
		goto bb
	}
	O = y
	goto g
bc:
	c9 = e8
	goto bd
be:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bi&2 != 0 {
		goto ct
	}
	da = e9
cu:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(da+c7))))
	if fa == 123 {
		goto cs
	}
	goto bf
ct:
	da = g
	goto cu
bg:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c
	db = l0 + 8
	if c < 16 {
		P = c
		goto E
	}
	dc = 15
	dd = c - dc
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bj < 0 {
		goto cv
	}
	de = bj >> 5
cw:
	if uint32(de) <= uint32(dd) {
		P = dc
		goto E
	}
	df = 14
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bj&2 != 0 {
		goto cx
	}
	dg = fd
cy:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(dd<<1+dg))))
	if fe&64512 == 56320 {
		goto cz
	}
	dh = 15
cA:
	P = dh
E:
	bk = l4 + 8
	m.StepsLeft = b - 1
	Fn17215(m, db, c-P, P, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bk
	di = 0
	*(*uint16)(unsafe.Add(a, uint32(bk+P<<1))) = uint16(di)
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bl < di {
		goto cB
	}
	bm = bl >> 5
cC:
	dj = bm - c
	if dj < 16 {
		an = dj
		goto F
	}
	dk = c + 14
	if uint32(bm) <= uint32(dk) {
		an = 15
		goto F
	}
	dl = 14
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bl&2 != 0 {
		goto cD
	}
	dm = fg
cE:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<1+dm))))
	if fh&64512 == 55296 {
		goto cF
	}
	dn = 15
cG:
	an = dn
F:
	bn = l4 + 40
	m.StepsLeft = b - 1
	Fn17215(m, db, c, an, bn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bn
	fi = 0
	*(*uint16)(unsafe.Add(a, uint32(bn+an<<1))) = uint16(fi)
	goto bh
cv:
	de = fc
	goto cw
cx:
	dg = l0 + df
	goto cy
cz:
	dh = df
	goto cA
cB:
	bm = ff
	goto cC
cD:
	dm = l0 + dl
	goto cE
cF:
	dn = dl
	goto cG
ay:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c
	dp = l0 + 8
	if c < 16 {
		Q = c
		goto G
	}
	dq = 15
	dr = c - dq
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bo = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bo < 0 {
		goto cH
	}
	ds = bo >> 5
cI:
	if uint32(ds) <= uint32(dr) {
		Q = dq
		goto G
	}
	dt = 14
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bo&2 != 0 {
		goto cJ
	}
	du = fo
cK:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(dr<<1+du))))
	if fp&64512 == 56320 {
		goto cL
	}
	dv = 15
cM:
	Q = dv
G:
	bp = l4 + 8
	m.StepsLeft = b - 1
	Fn17215(m, dp, c-Q, Q, bp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bp
	dw = 0
	*(*uint16)(unsafe.Add(a, uint32(bp+Q<<1))) = uint16(dw)
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bq < dw {
		goto cN
	}
	br = bq >> 5
cO:
	dx = br - c
	if dx < 16 {
		ap = dx
		goto H
	}
	dy = c + 14
	if uint32(br) <= uint32(dy) {
		ap = 15
		goto H
	}
	dz = 14
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bq&2 != 0 {
		goto cP
	}
	dA = fr
cQ:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(dy<<1+dA))))
	if fs&64512 == 55296 {
		goto cR
	}
	dB = 15
cS:
	ap = dB
H:
	bs = l4 + 40
	m.StepsLeft = b - 1
	Fn17215(m, dp, c, ap, bs)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bs
	ft = 0
	*(*uint16)(unsafe.Add(a, uint32(bs+ap<<1))) = uint16(ft)
	goto az
cH:
	ds = fn
	goto cI
cJ:
	du = l0 + dt
	goto cK
cL:
	dv = dt
	goto cM
cN:
	br = fq
	goto cO
cP:
	dA = l0 + dz
	goto cQ
cR:
	dB = dz
	goto cS
Y:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l2
	dC = l0 + 8
	if l2 < 16 {
		R = l2
		goto I
	}
	dD = 15
	dE = l2 - dD
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bt = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bt < 0 {
		goto cT
	}
	dF = bt >> 5
cU:
	if uint32(dF) <= uint32(dE) {
		R = dD
		goto I
	}
	dG = 14
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bt&2 != 0 {
		goto cV
	}
	dH = fw
cW:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1+dH))))
	if fx&64512 == 56320 {
		goto cX
	}
	dI = 15
cY:
	R = dI
I:
	bu = l4 + 8
	m.StepsLeft = b - 1
	Fn17215(m, dC, l2-R, R, bu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bu
	dJ = 0
	*(*uint16)(unsafe.Add(a, uint32(bu+R<<1))) = uint16(dJ)
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if bv < dJ {
		goto cZ
	}
	bw = bv >> 5
c0:
	dK = bw - l2
	if dK < 16 {
		ar = dK
		goto J
	}
	dL = l2 + 14
	if uint32(bw) <= uint32(dL) {
		ar = 15
		goto J
	}
	dM = 14
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bv&2 != 0 {
		goto c1
	}
	dN = fz
c2:
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(dL<<1+dN))))
	if fA&64512 == 55296 {
		goto c3
	}
	dO = 15
c4:
	ar = dO
J:
	bx = l4 + 40
	m.StepsLeft = b - 1
	Fn17215(m, dC, l2, ar, bx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bx
	fB = 0
	*(*uint16)(unsafe.Add(a, uint32(bx+ar<<1))) = uint16(fB)
	goto Z
cT:
	dF = fv
	goto cU
cV:
	dH = l0 + dG
	goto cW
cX:
	dI = dG
	goto cY
cZ:
	bw = fy
	goto c0
c1:
	dN = l0 + dM
	goto c2
c3:
	dO = dM
	goto c4
ab:
	dR = l0 + 14
	goto ac
ad:
	as = fD
	goto ae
af:
	bz = S
	goto ag
ah:
	bA = S
	goto ai
aj:
	bC = fE
	goto ak
al:
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bB&2 != 0 {
		goto c5
	}
	dX = fF
c6:
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(dX)+28)))
	if fG&64512 == 55296 {
		goto c7
	}
	dY = 15
c8:
	T = dY
	goto am
c5:
	dX = g
	goto c6
c7:
	dY = 14
	goto c8
an:
	d1 = l0 + 14
	goto ao
ap:
	au = fI
	goto aq
ar:
	bD = dZ
	goto as
at:
	d5 = T
	goto au
av:
	bE = d5
	goto aw
}
func Fn20115(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, x, b, e, y, z, A, d, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, j, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, k, eH, eI, eJ, eK, l int32
	var eL, eM, eN, eO, n, eP, eQ, eR, eS, o, eT, eU, eV, eW, p, eX int32
	var eY, eZ, e0, q, e1, e2, e3, e4, e5, e6, e7, e8, e9, r, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, s, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, fx, t, u, f, v, fy, w, fz, g, fA int32
	var fB, fC, fD int32
	var h, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, I, O, T, Y, ad, ai, an, as, ax, aC, aH, aM, aR, aW, a1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a6, bb, bg, bl, bq, bv, bA, bF, bK, bP, bU, bZ, b4, b9, ce, cj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = co, ct, cy, cD, cI, cN, cS, cX, c2, c7, dc, dh, dm, dr, dw, dB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dH, dM, dR, dW, d1, d6, eb, eg, el, er, ev, eA, eF, eJ, eN, eR
	_, _, _, _, _, _, _, _, _, _, _ = eV, eZ, e3, e8, fc, fh, fl, fq, fu, fA, fC
	i = 0
	x = m.G0
	b = x - 752
	m.G0 = b
	m.StepsLeft = c - 1
	Fn17098(m, i)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[11])) = 10915
	*(*int32)(unsafe.Add(a, _consts[12])) = 12502
	m.StepsLeft = c - 1
	e = Fn18841(m, b+648)
	a = m.M
	c = m.StepsLeft
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = h
	y = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(e))) = 55432008
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = h
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438220
	A = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fE
	d = b + 584
	m.StepsLeft = c - 1
	Fn17233(m, d, b+576)
	a = m.M
	c = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 0, l0)
	a = m.M
	c = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	D = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438194
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fF
	m.StepsLeft = c - 1
	Fn17233(m, d, b+568)
	a = m.M
	c = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 1, l0)
	a = m.M
	c = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	I = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438272
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fG
	m.StepsLeft = c - 1
	Fn17233(m, d, b+560)
	a = m.M
	c = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 2, l0)
	a = m.M
	c = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	O = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438248
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fH
	m.StepsLeft = c - 1
	Fn17233(m, d, b+552)
	a = m.M
	c = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 3, l0)
	a = m.M
	c = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	T = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438698
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fI
	m.StepsLeft = c - 1
	Fn17233(m, d, b+544)
	a = m.M
	c = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 4, l0)
	a = m.M
	c = m.StepsLeft
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Y = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438730
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fJ
	m.StepsLeft = c - 1
	Fn17233(m, d, b+536)
	a = m.M
	c = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 5, l0)
	a = m.M
	c = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ad = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438314
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fK
	m.StepsLeft = c - 1
	Fn17233(m, d, b+528)
	a = m.M
	c = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 6, l0)
	a = m.M
	c = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ai = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438330
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fL
	m.StepsLeft = c - 1
	Fn17233(m, d, b+520)
	a = m.M
	c = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 7, l0)
	a = m.M
	c = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	an = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 17
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438154
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fM
	m.StepsLeft = c - 1
	Fn17233(m, d, b+512)
	a = m.M
	c = m.StepsLeft
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 9, l0)
	a = m.M
	c = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	as = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 19
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438374
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fN
	m.StepsLeft = c - 1
	Fn17233(m, d, b+504)
	a = m.M
	c = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 10, l0)
	a = m.M
	c = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ax = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438456
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fO
	m.StepsLeft = c - 1
	Fn17233(m, d, b+496)
	a = m.M
	c = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 11, l0)
	a = m.M
	c = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aC = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 23
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438512
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fP = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fP
	m.StepsLeft = c - 1
	Fn17233(m, d, b+488)
	a = m.M
	c = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 12, l0)
	a = m.M
	c = m.StepsLeft
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aH = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 21
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55436896
	aJ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fQ
	m.StepsLeft = c - 1
	Fn17233(m, d, b+480)
	a = m.M
	c = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 13, l0)
	a = m.M
	c = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aM = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 19
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55436940
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fR
	m.StepsLeft = c - 1
	Fn17233(m, d, b+472)
	a = m.M
	c = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 14, l0)
	a = m.M
	c = m.StepsLeft
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aR = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 18
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55436980
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fS = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fS
	m.StepsLeft = c - 1
	Fn17233(m, d, b+464)
	a = m.M
	c = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 15, l0)
	a = m.M
	c = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	aW = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437018
	aY = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fT
	m.StepsLeft = c - 1
	Fn17233(m, d, b+456)
	a = m.M
	c = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 16, l0)
	a = m.M
	c = m.StepsLeft
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	a1 = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 23
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437052
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fU
	m.StepsLeft = c - 1
	Fn17233(m, d, b+448)
	a = m.M
	c = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 17, l0)
	a = m.M
	c = m.StepsLeft
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	a6 = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 22
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437100
	a8 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fV = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fV
	m.StepsLeft = c - 1
	Fn17233(m, d, b+440)
	a = m.M
	c = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 18, l0)
	a = m.M
	c = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bb = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 26
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437146
	bd = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(bd)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fW = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fW
	m.StepsLeft = c - 1
	Fn17233(m, d, b+432)
	a = m.M
	c = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 19, l0)
	a = m.M
	c = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bg = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 24
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437200
	bi = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fX
	m.StepsLeft = c - 1
	Fn17233(m, d, b+424)
	a = m.M
	c = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 20, l0)
	a = m.M
	c = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bl = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 23
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437250
	bn = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fY = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fY
	m.StepsLeft = c - 1
	Fn17233(m, d, b+416)
	a = m.M
	c = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 21, l0)
	a = m.M
	c = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bq = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 21
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437298
	bs = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fZ
	m.StepsLeft = c - 1
	Fn17233(m, d, b+408)
	a = m.M
	c = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 22, l0)
	a = m.M
	c = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bv = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 25
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437342
	bx = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f0
	m.StepsLeft = c - 1
	Fn17233(m, d, b+400)
	a = m.M
	c = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 23, l0)
	a = m.M
	c = m.StepsLeft
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bA = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 19
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438566
	bC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f1
	m.StepsLeft = c - 1
	Fn17233(m, d, b+392)
	a = m.M
	c = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 24, l0)
	a = m.M
	c = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bF = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437394
	bH = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f2
	m.StepsLeft = c - 1
	Fn17233(m, d, b+384)
	a = m.M
	c = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 25, l0)
	a = m.M
	c = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bK = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437414
	bM = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(bM)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f3
	m.StepsLeft = c - 1
	Fn17233(m, d, b+376)
	a = m.M
	c = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 26, l0)
	a = m.M
	c = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bP = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437436
	bR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f4
	m.StepsLeft = c - 1
	Fn17233(m, d, b+368)
	a = m.M
	c = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 27, l0)
	a = m.M
	c = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bU = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437458
	bW = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f5
	m.StepsLeft = c - 1
	Fn17233(m, d, b+360)
	a = m.M
	c = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 28, l0)
	a = m.M
	c = m.StepsLeft
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	bZ = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437492
	b1 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f6
	m.StepsLeft = c - 1
	Fn17233(m, d, b+352)
	a = m.M
	c = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 29, l0)
	a = m.M
	c = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	b4 = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438636
	b6 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f7
	m.StepsLeft = c - 1
	Fn17233(m, d, b+344)
	a = m.M
	c = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 30, l0)
	a = m.M
	c = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	b9 = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 17
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437524
	cb = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f8
	m.StepsLeft = c - 1
	Fn17233(m, d, b+336)
	a = m.M
	c = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 31, l0)
	a = m.M
	c = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ce = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437560
	cg = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f9
	m.StepsLeft = c - 1
	Fn17233(m, d, b+328)
	a = m.M
	c = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 32, l0)
	a = m.M
	c = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cj = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 20
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437594
	cl = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	ga = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ga
	m.StepsLeft = c - 1
	Fn17233(m, d, b+320)
	a = m.M
	c = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 33, l0)
	a = m.M
	c = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	co = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 19
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437636
	cq = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gb = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gb
	m.StepsLeft = c - 1
	Fn17233(m, d, b+312)
	a = m.M
	c = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 34, l0)
	a = m.M
	c = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ct = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 17
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437676
	cv = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gc = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gc
	m.StepsLeft = c - 1
	Fn17233(m, d, b+304)
	a = m.M
	c = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 35, l0)
	a = m.M
	c = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cy = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 18
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437712
	cA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gd = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gd
	m.StepsLeft = c - 1
	Fn17233(m, d, b+296)
	a = m.M
	c = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 36, l0)
	a = m.M
	c = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cD = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 17
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437750
	cF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	ge = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ge
	m.StepsLeft = c - 1
	Fn17233(m, d, b+288)
	a = m.M
	c = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 37, l0)
	a = m.M
	c = m.StepsLeft
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cI = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437786
	cK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gf = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gf
	m.StepsLeft = c - 1
	Fn17233(m, d, b+280)
	a = m.M
	c = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 38, l0)
	a = m.M
	c = m.StepsLeft
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cN = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437806
	cP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gg
	m.StepsLeft = c - 1
	Fn17233(m, d, b+272)
	a = m.M
	c = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 39, l0)
	a = m.M
	c = m.StepsLeft
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cS = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437830
	cU = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gh = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gh
	m.StepsLeft = c - 1
	Fn17233(m, d, b+264)
	a = m.M
	c = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 40, l0)
	a = m.M
	c = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	cX = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437852
	cZ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(cZ)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gi = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gi
	m.StepsLeft = c - 1
	Fn17233(m, d, b+256)
	a = m.M
	c = m.StepsLeft
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 41, l0)
	a = m.M
	c = m.StepsLeft
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	c2 = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 22
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437884
	c4 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(c4)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gj
	m.StepsLeft = c - 1
	Fn17233(m, d, b+248)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 42, l0)
	a = m.M
	c = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	c7 = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437930
	c9 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gk = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gk
	m.StepsLeft = c - 1
	Fn17233(m, d, b+240)
	a = m.M
	c = m.StepsLeft
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 43, l0)
	a = m.M
	c = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dc = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55437964
	de = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(de)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gl = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gl
	m.StepsLeft = c - 1
	Fn17233(m, d, b+232)
	a = m.M
	c = m.StepsLeft
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 44, l0)
	a = m.M
	c = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dh = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438020
	dj = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gm
	m.StepsLeft = c - 1
	Fn17233(m, d, b+224)
	a = m.M
	c = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 45, l0)
	a = m.M
	c = m.StepsLeft
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dm = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 24
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438048
	do = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(do)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gn = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gn
	m.StepsLeft = c - 1
	Fn17233(m, d, b+216)
	a = m.M
	c = m.StepsLeft
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 46, l0)
	a = m.M
	c = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dr = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438098
	dt = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(dt)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gp
	m.StepsLeft = c - 1
	Fn17233(m, d, b+208)
	a = m.M
	c = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 47, l0)
	a = m.M
	c = m.StepsLeft
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dw = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 14
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438124
	dy = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(dy)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gq = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gq
	m.StepsLeft = c - 1
	Fn17233(m, d, b+200)
	a = m.M
	c = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 48, l0)
	a = m.M
	c = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dB = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < dD {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 19
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438750
	dE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(dE)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gr = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gr
	m.StepsLeft = c - 1
	Fn17233(m, d, b+192)
	a = m.M
	c = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 49, l0)
	a = m.M
	c = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dH = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438790
	dJ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(dJ)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gs = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gs
	m.StepsLeft = c - 1
	Fn17233(m, d, b+184)
	a = m.M
	c = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 50, l0)
	a = m.M
	c = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dM = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438816
	dO = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(dO)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gt = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gt
	m.StepsLeft = c - 1
	Fn17233(m, d, b+176)
	a = m.M
	c = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 51, l0)
	a = m.M
	c = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dR = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438850
	dT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(dT)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gu = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gu
	m.StepsLeft = c - 1
	Fn17233(m, d, b+168)
	a = m.M
	c = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 52, l0)
	a = m.M
	c = m.StepsLeft
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	dW = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438860
	dY = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(dY)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gv
	m.StepsLeft = c - 1
	Fn17233(m, d, b+160)
	a = m.M
	c = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 53, l0)
	a = m.M
	c = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	d1 = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438872
	d3 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(d3)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gw = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gw
	m.StepsLeft = c - 1
	Fn17233(m, d, b+152)
	a = m.M
	c = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 54, l0)
	a = m.M
	c = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	d6 = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438890
	d8 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(d8)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gx = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gx
	m.StepsLeft = c - 1
	Fn17233(m, d, b+144)
	a = m.M
	c = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 55, l0)
	a = m.M
	c = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	eb = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438918
	ed = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(ed)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gy = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gy
	m.StepsLeft = c - 1
	Fn17233(m, d, b+136)
	a = m.M
	c = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 56, l0)
	a = m.M
	c = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	eg = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438952
	ei = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(ei)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gz = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gz
	m.StepsLeft = c - 1
	Fn17233(m, d, b+128)
	a = m.M
	c = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 57, l0)
	a = m.M
	c = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	el = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < en {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438964
	eo = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(eo)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gA = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gA
	m.StepsLeft = c - 1
	Fn17233(m, d, b+120)
	a = m.M
	c = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 0, l0)
	a = m.M
	c = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	er = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	j = 2
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438968
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gB
	m.StepsLeft = c - 1
	Fn17233(m, d, b+112)
	a = m.M
	c = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 1, l0)
	a = m.M
	c = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	ev = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438974
	ex = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(ex)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gC = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gC
	m.StepsLeft = c - 1
	Fn17233(m, d, b+104)
	a = m.M
	c = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 6, l0)
	a = m.M
	c = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	eA = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438978
	eC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(eC)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gD
	m.StepsLeft = c - 1
	Fn17233(m, d, b+96)
	a = m.M
	c = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 8, l0)
	a = m.M
	c = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	eF = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	k = 2
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438990
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gE = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gE
	m.StepsLeft = c - 1
	Fn17233(m, d, b+88)
	a = m.M
	c = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 25, l0)
	a = m.M
	c = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	eJ = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	l = 2
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55438996
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gF
	m.StepsLeft = c - 1
	Fn17233(m, d, b+80)
	a = m.M
	c = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 26, l0)
	a = m.M
	c = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	eN = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	n = 2
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55439002
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gG = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gG
	m.StepsLeft = c - 1
	Fn17233(m, d, b+72)
	a = m.M
	c = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 28, l0)
	a = m.M
	c = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	eR = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	o = 2
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55439008
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gH = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gH
	m.StepsLeft = c - 1
	Fn17233(m, d, b - -64)
	a = m.M
	c = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 39, l0)
	a = m.M
	c = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	eV = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	p = 2
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55439014
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gI
	m.StepsLeft = c - 1
	Fn17233(m, d, b+56)
	a = m.M
	c = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 40, l0)
	a = m.M
	c = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	eZ = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	q = 2
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55439020
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gJ
	m.StepsLeft = c - 1
	Fn17233(m, d, b+48)
	a = m.M
	c = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 41, l0)
	a = m.M
	c = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	e3 = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55439026
	e5 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(e5)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gK = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gK
	m.StepsLeft = c - 1
	Fn17233(m, d, b+40)
	a = m.M
	c = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 42, l0)
	a = m.M
	c = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	e8 = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	r = 2
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55439034
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gL = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gL
	m.StepsLeft = c - 1
	Fn17233(m, d, b+32)
	a = m.M
	c = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 43, l0)
	a = m.M
	c = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	fc = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55439040
	fe = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(fe)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gM = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gM
	m.StepsLeft = c - 1
	Fn17233(m, d, b+24)
	a = m.M
	c = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 44, l0)
	a = m.M
	c = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	fh = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	s = 2
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55439048
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gN = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gN
	m.StepsLeft = c - 1
	Fn17233(m, d, b+16)
	a = m.M
	c = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 45, l0)
	a = m.M
	c = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	fl = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = 55439054
	fn = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(fn)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	gO = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gO
	m.StepsLeft = c - 1
	Fn17233(m, d, b+8)
	a = m.M
	c = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn19878(m, e, d, 46, l0)
	a = m.M
	c = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	m.StepsLeft = c - 1
	fq = Fn17194(m, d)
	a = m.M
	c = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < fs {
		goto b
	}
	ft = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+588)) = uint16(ft)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23198628
	m.StepsLeft = c - 1
	fu = Fn19882(m, e, 0, d, l0)
	a = m.M
	c = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < fw {
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+592))
	t = int32(*(*int16)(unsafe.Add(a, uint32(b)+588)))
	if t < 0 {
		goto e
	}
	u = t >> 5
f:
	f = u << 1
	m.StepsLeft = c - 1
	v = Fn17080(m, f)
	a = m.M
	c = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = v
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+588)))
	if w&17 != 0 {
		g = i
		goto d
	}
	if w&2 != 0 {
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+600))
	g = fz
d:
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, v, g, f)
c:
	m.StepsLeft = c - 1
	fA = Fn17194(m, b+584)
	a = m.M
	c = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
b:
	m.StepsLeft = c - 1
	fC = Fn19876(m, e)
	a = m.M
	c = m.StepsLeft
	fD = m.ExcPending
	if fD == 0 {
		m.G0 = b + 752
		m.StepsLeft = c
		return
	}
a:
	m.StepsLeft = c
	return
e:
	u = fx
	goto f
g:
	g = b + 590
	goto d
}
func Fn20120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fW, lh, ae, li, lj, lk, fX, ll, lm, ln, fY, lo, fZ, lp, lq, f0 int32
	var lr, q, ls, H, aK, lt, f1, am, lu, lv, lw, bE, f2, bF, lx, f3 int32
	var aL, ly, lz, lA, lB, do, lC, f4, f5, dp, lD, lE, aM, d, c, ax int32
	var e, ay, I, aN, az, aA, lF, lG, D, dq, lH, dr, bk, f6, f7, f8 int32
	var lI, f9, lJ, lK, ds, ga, g, bl, lL, r, lM, gb, bG, lN, dt, gc int32
	var lO, gd, lP, ge, lQ, lR, lS, gf, lT, u, lU, lV, bH, lW, gg, bI int32
	var lX, du, gh, lY, gi, lZ, gj, dv, l3, l4, E, l5, l6, l7, gk, bJ int32
	var l8, dw, gl, l9, gm, ma, gn, mb, mc, bK, md, gp, bL, me, dx, gq int32
	var mf, gr, mg, gs, dy, mh, mi, aB, mj, mk, gt, gu, gv, ml, mm, mn int32
	var gw, gx, mo, gy, mp, af, mq, mr, ms, gz, bM, mt, dz, gA, mu, gB int32
	var mv, dA, mw, mx, bm, my, gC, bN, mz, dB, gD, mA, gE, mB, gF, mC int32
	var mD, dC, mE, gG, bO, mF, dD, gH, mG, gI, mH, gJ, gK, mI, gL, bP int32
	var mJ, dE, gM, mK, gN, mL, gO, gP, mM, mN, gQ, bQ, gR, mO, mP, dF int32
	var mQ, gS, bR, mR, dG, gT, mS, gU, mT, gV, dH, mU, mV, dI, gW, gX int32
	var bS, bT, mW, gY, mX, mY, mZ, m0, bn, gZ, m1, g0, bU, m2, dJ, g1 int32
	var m3, g2, m4, g3, m5, m6, bo, m7, m8, aO, g4, m9, na, nb, g5, g6 int32
	var nc, g7, dK, g8, aC, bV, dL, bW, nd, ne, nf, ng, nh, ni, v, nj int32
	var nk, V, nl, nm, nn, F, no, np, nq, nr, ns, g9, nt, nu, nv, nw int32
	var ha, nx, ny, W, nz, nA, nB, nC, nD, nE, nF, nG, nH, J, hb, nI int32
	var hc, nJ, nK, hd, nL, nM, nN, he, an, hf, nO, ao, hg, nP, nQ, hh int32
	var nR, nS, nT, nU, nV, nW, bX, dM, hi, nX, hj, nY, nZ, n0, n1, n2 int32
	var n3, n4, n5, n6, n7, n8, hk, hl, hm, n9, oa, ob, oc, od, oe, of int32
	var hn, og, oh, oi, oj, ok, ho, ol, om, on, oo, op, oq, or, os, hp int32
	var hq, ot, l, ou, ov, aP, dN, ow, hr, bY, ox, dO, hs, oy, ht, oz int32
	var hu, oA, oB, T, ag, oC, oD, oE, hv, bZ, oF, dP, hw, oG, hx, oH int32
	var hy, oI, oJ, dQ, b0, oK, hz, b1, oL, dR, hA, oM, hB, oN, hC, hD int32
	var hE, dS, oO, oP, aQ, b2, oQ, oR, hF, hG, hH, oS, oT, ap, oU, oV int32
	var hI, hJ, h, oW, X, oX, w, oY, G, oZ, o0, hK, o1, aR, dT, hL int32
	var o2, dU, hM, o3, o4, o5, hN, o6, dV, hO, o7, o8, hP, o9, pa, pb int32
	var pc, pd, pe, pf, pg, dW, hQ, ph, pi, hR, pj, pk, pl, pm, pn, po int32
	var pp, pq, j, dX, pr, b3, ps, pt, aS, dY, hS, pu, dZ, hT, pv, pw int32
	var px, hU, py, d0, y, pz, pA, aT, pB, b4, pC, hV, hW, pD, pE, pF int32
	var pG, aU, b5, hX, pH, pI, pJ, pK, pL, pM, pN, d1, pO, pP, pQ, pR int32
	var pS, pT, pU, hY, pV, pW, n, d2, pX, b6, pY, pZ, aV, d3, hZ, p0 int32
	var d4, h0, p1, p2, p3, h1, p4, d5, O, p5, p6, aW, p7, b7, p8, h2 int32
	var h3, p9, qa, qb, qc, aX, b8, h4, qd, qe, qf, qg, qh, qi, qj, d6 int32
	var qk, ql, aD, h5, qm, h6, h7, K, qn, qo, P, Y, h8, h9, ia, d7 int32
	var d8, b9, ca, d9, ib, ea, eb, cb, cc, ec, ic, cd, ed, ce, cf, ee int32
	var id, ef, ie, ah, aq, ai, aY, qp, eg, cg, ch, eh, ig, ei, ih, ii int32
	var ej, ci, ek, cj, ij, ik, il, el, em, ck, im, en, in, io, eo, ar int32
	var aE, qq, ip, qr, qs, qt, aj, ep, qu, iq, cl, qv, eq, ir, qw, is int32
	var qx, it, bp, cm, er, es, iu, qy, qz, qA, qB, iv, cn, qC, et, iw int32
	var qD, ix, qE, iy, eu, bq, qF, qG, co, iz, qH, iA, cp, qI, ev, iB int32
	var qJ, iC, qK, iD, iE, ew, iF, qL, qM, ex, ey, as, ez, eA, qN, qO int32
	var qP, qQ, cq, iG, qR, iH, cr, qS, eB, iI, qT, iJ, qU, iK, eC, iL int32
	var qV, qW, cs, at, qX, qY, aZ, a0, iM, qZ, q0, q1, Z, iN, q2, q3 int32
	var aa, q4, q5, iO, q6, q7, q8, q9, ra, rb, rc, s, eD, rd, ct, re int32
	var iP, rf, a1, eE, iQ, rg, eF, iR, rh, ri, rj, iS, rk, eG, Q, rl int32
	var rm, a2, rn, cu, ro, iT, iU, rp, rq, rr, rs, a3, cv, iV, rt, ru int32
	var rv, rw, rx, ry, rz, eH, rA, iW, rB, rC, rD, iX, rE, rF, k, eI int32
	var rG, cw, rH, rI, a4, eJ, iY, rJ, eK, iZ, rK, rL, rM, i0, rN, eL int32
	var R, rO, rP, a5, rQ, cx, rR, i1, i2, rS, rT, rU, rV, a6, cy, i3 int32
	var rW, rX, rY, rZ, r0, r1, r2, eM, z, r3, r4, eN, br, r5, r6, r7 int32
	var r8, r9, sa, sb, sc, sd, se, sf, i4, ab, eO, sg, i5, i6, sh, si int32
	var sj, sk, sl, eP, i7, sm, sn, so, sp, sq, sr, ss, i8, st, bs, i9 int32
	var su, ja, cz, sv, eQ, jb, sw, jc, sx, jd, sy, sz, a7, eR, sA, je int32
	var cA, sB, eS, jf, sC, jg, sD, jh, sE, sF, cB, eT, sG, sH, ji, cC int32
	var jj, sI, eU, sJ, cD, sK, t, eV, sL, a8, eW, jk, sM, eX, jl, sN int32
	var sO, sP, jm, sQ, eY, A, sR, sS, eZ, jn, sT, jo, jp, jq, sU, jr int32
	var js, jt, sV, a9, ac, cE, aF, ju, jv, cF, e0, cG, e1, jw, sW, jx int32
	var e2, jy, e3, e4, jz, jA, jB, jC, jD, cH, e5, cI, e6, sX, jE, jF int32
	var jG, jH, e7, e8, jI, jJ, jK, jL, jM, jN, jO, e9, bt, ba, bu, jP int32
	var jQ, ad, au, sY, fa, fb, jR, fc, L, jS, sZ, cJ, s0, s1, s2, fd int32
	var fe, ff, jT, bb, bv, jU, jV, jW, N, s3, jX, cK, jY, s4, s5, s6 int32
	var fg, fh, jZ, j0, j1, j2, s7, j3, bc, j4, s8, j5, j6, j7, aG, j8 int32
	var s9, j9, ka, ta, tb, kb, kc, ak, fi, bw, tc, td, te, aH, cL, fj int32
	var cM, tf, tg, th, ti, tj, tk, bd, kd, ke, tl, fk, tm, tn, kf, to int32
	var tp, f, kg, tq, kh, cN, tr, fl, ki, ts, kj, tt, kk, tu, tv, cO int32
	var tw, kl, cP, tx, fm, km, ty, kn, tz, ko, fn, tA, tB, B, tC, tD int32
	var tE, kp, cQ, tF, fo, kq, tG, kr, tH, ks, tI, tJ, cR, tK, kt, cS int32
	var tL, fp, ku, tM, kv, tN, kw, fq, tO, tP, S, p, tQ, tR, tS, tT int32
	var tU, tV, tW, tX, tY, tZ, kx, t0, t1, t2, ky, kz, t3, t4, t5, t6 int32
	var av, t7, kA, kB, t8, t9, ua, ub, kC, uc, fr, ud, ue, uf, ug, bx int32
	var kD, uh, ui, U, uj, uk, aw, fs, kE, ul, ft, kF, C, um, be, un int32
	var cT, uo, kG, kH, up, uq, ur, us, bf, cU, kI, ut, kJ, uu, kK, kL int32
	var uv, kM, fu, uw, fv, kN, ux, kO, uy, uz, kP, uA, cV, uB, uC, uD int32
	var uE, cW, uF, kQ, uG, al, fw, aI, fx, cX, fy, fz, kR, fA, fB, kS int32
	var kT, kU, uH, kV, kW, uI, uJ, bg, cY, bh, cZ, c0, c1, c2, fC, c3 int32
	var c4, kX, fD, kY, uK, fE, c5, by, c6, c7, c8, c9, da, db, fF, uL int32
	var uM, fG, fH, fI, dc, fJ, fK, fL, fM, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, uN, x, i, fN, o, dd, fO, uO, uP, uQ, uR, uS, aJ, uT, uU int32
	var bz, de, uV, uW, uX, bA, df, uY, uZ, u0, k7, fP, fQ, k8, k9, u1 int32
	var fR, fS, u2, dg, dh, u3, u4, u5, di, dj, u6, u7, u8, u9, va, vb int32
	var vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr int32
	var vs, vt, vu, vv, vw, vx, fT, la, dk, dl, vy, lb, bi, vz, vA, vB int32
	var vC, fU, lc, dm, dn, vD, ld, bj, vE, vF, vG, vH, vI, vJ, vK, vL int32
	var vM, vN, vO, vP, vQ, vR, le int32
	var fV, bB, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, lf, v4 int64
	var v5, v6, v7, v8, v9, wa, wb, wc, lg, wd, we, wf, wg, wh, wi, wj int64
	var wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy, wz int64
	var wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP int64
	var wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, w2, w3, w4, w5 int64
	var bC, bD int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lk, lu, lA, lJ, nu, nE, o4, o7, pc, pe, pk, pm, po, pw, pH, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pM, pS, p2, qd, qf, qi, ri, rt, rv, ry, rL, rW, rY, r1, sO, td
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tm, uB, uD, uO, uQ, vd, vf, vm, vo, vu, vw, vB, vG, vI, vO, vQ
	fW = 0
	lh = m.G0
	ae = lh - 816
	m.G0 = ae
	li = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fW < li {
		goto s
	}
	lj = *(*int32)(unsafe.Add(a, _consts[14]))
	if lj == 2 {
		goto D
	}
	lk = 57648164
	fX = 0
	ll = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if ll == fX {
		goto a1
	}
a2:
	ln = *(*int32)(unsafe.Add(a, _consts[14]))
	if ln == 0 {
		goto a3
	}
	lo = *(*int32)(unsafe.Add(a, _consts[14]))
	if lo != 1 {
		fZ = fX
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = le + 816
	m.StepsLeft = b
	return
G:
	m.StepsLeft = b - 1
	vI = Fn17525(m, o+600)
	a = m.M
	b = m.StepsLeft
	vJ = m.ExcPending
	if vJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18936(m, o+576)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18936(m, o+564)
	a = m.M
	b = m.StepsLeft
	vL = m.ExcPending
	if vL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18834(m, o+552)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18827(m, o+528)
	a = m.M
	b = m.StepsLeft
	vN = m.ExcPending
	if vN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vO = Fn18591(m, o+444)
	a = m.M
	b = m.StepsLeft
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vQ = Fn18591(m, o+432)
	a = m.M
	b = m.StepsLeft
	vR = m.ExcPending
	if vR != 0 {
		goto a
	}
	le = o
	goto F
a4:
	fU = 0
	base.MemoryFill(m, i, fU, int32(400))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 2
	lc = 16
	dm = i + lc
	*(*uint8)(unsafe.Add(a, uint32(dm)+10)) = uint8(lc)
	*(*uint16)(unsafe.Add(a, uint32(dm)+8)) = uint16(fU)
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = fU
	*(*int32)(unsafe.Add(a, uint32(dm))) = 55391088
	dn = i + 28
	vD = 16
	*(*uint8)(unsafe.Add(a, uint32(dn)+10)) = uint8(vD)
	ld = 0
	*(*uint16)(unsafe.Add(a, uint32(dn)+8)) = uint16(ld)
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = ld
	*(*int32)(unsafe.Add(a, uint32(dn))) = 55391088
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+108)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = -2
	vE = 65533
	*(*uint16)(unsafe.Add(a, uint32(i)+76)) = uint16(vE)
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = bj
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = bj
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(i)+168)) = bD
	*(*uint16)(unsafe.Add(a, uint32(i)+164)) = uint16(bj)
	*(*int64)(unsafe.Add(a, uint32(i)+156)) = bD
	*(*int32)(unsafe.Add(a, uint32(i)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+128)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(i)+112)) = bD
	vF = 65535
	*(*uint16)(unsafe.Add(a, uint32(i)+100)) = uint16(vF)
	*(*int64)(unsafe.Add(a, uint32(i)+136)) = bD
	*(*int64)(unsafe.Add(a, uint32(i)+144)) = bD
	*(*uint16)(unsafe.Add(a, uint32(i)+152)) = uint16(bj)
	*(*int64)(unsafe.Add(a, uint32(i)+176)) = 12884901888
	m.StepsLeft = b - 1
	vG = Fn17527(m, i+184)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	goto G
s:
	fT = 0
	base.MemoryFill(m, l0, fT, int32(400))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	la = 16
	dk = l0 + la
	*(*uint8)(unsafe.Add(a, uint32(dk)+10)) = uint8(la)
	*(*uint16)(unsafe.Add(a, uint32(dk)+8)) = uint16(fT)
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(dk))) = 55391088
	dl = l0 + 28
	vy = 16
	*(*uint8)(unsafe.Add(a, uint32(dl)+10)) = uint8(vy)
	lb = 0
	*(*uint16)(unsafe.Add(a, uint32(dl)+8)) = uint16(lb)
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = lb
	*(*int32)(unsafe.Add(a, uint32(dl))) = 55391088
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+108)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -2
	vz = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(vz)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bi
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = bC
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = bC
	vA = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(vA)
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = bC
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = bC
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(bi)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = 12884901888
	m.StepsLeft = b - 1
	vB = Fn17527(m, l0+184)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	le = ae
	goto F
H:
	lr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lr {
		goto s
	}
	q = ae + 416
	ls = m.G0
	H = ls - 128
	m.G0 = H
	m.StepsLeft = b - 1
	aK = Fn17188(m, H - -64, l1)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	f1 = 32
	*(*uint16)(unsafe.Add(a, uint32(H)+32)) = uint16(f1)
	am = H + f1
	m.StepsLeft = b - 1
	lu = Fn17175(m, aK, am, 0, 1)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	fV = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 2
	*(*int64)(unsafe.Add(a, uint32(H)+54)) = fV
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = fV
	lw = 16
	bE = ae + 432
	*(*uint8)(unsafe.Add(a, uint32(bE)+10)) = uint8(lw)
	f2 = 0
	*(*uint16)(unsafe.Add(a, uint32(bE)+8)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = f2
	*(*int32)(unsafe.Add(a, uint32(bE))) = 55391088
	bF = ae + 444
	lx = 16
	*(*uint8)(unsafe.Add(a, uint32(bF)+10)) = uint8(lx)
	f3 = 0
	*(*uint16)(unsafe.Add(a, uint32(bF)+8)) = uint16(f3)
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = f3
	*(*int32)(unsafe.Add(a, uint32(bF))) = 55391088
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+108)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = -2
	ly = 65533
	*(*uint16)(unsafe.Add(a, uint32(q)+76)) = uint16(ly)
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = aL
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(q)+168)) = bB
	*(*uint16)(unsafe.Add(a, uint32(q)+164)) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(q)+156)) = bB
	*(*int32)(unsafe.Add(a, uint32(q)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(q)+128)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(q)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(q)+112)) = bB
	lz = 65535
	*(*uint16)(unsafe.Add(a, uint32(q)+100)) = uint16(lz)
	*(*int64)(unsafe.Add(a, uint32(q)+136)) = bB
	*(*int64)(unsafe.Add(a, uint32(q)+144)) = bB
	*(*uint16)(unsafe.Add(a, uint32(q)+152)) = uint16(aL)
	*(*int64)(unsafe.Add(a, uint32(q)+176)) = 12884901888
	m.StepsLeft = b - 1
	lA = Fn17527(m, ae+600)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(am))) = aK
	lC = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	f4 = int32(*(*int16)(unsafe.Add(a, uint32(aK)+4)))
	*(*uint8)(unsafe.Add(a, uint32(am)+12)) = uint8(do)
	if f4 < do {
		goto a5
	}
	f5 = f4 >> 5
a6:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = f5
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = -1
	dp = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = dp
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = dp
	lD = *(*int32)(unsafe.Add(a, uint32(am)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if lD-lE <= 0 {
		x = q
		i = l0
		fN = l2
		o = ae
		dd = H
		fO = aK
		goto I
	}
	aM = 0
	d = q
	c = am
	ax = l0
	e = l2
	ay = ae
	I = H
	aN = fW
	az = aK
	aA = ae + 812
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c)))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	D = Fn17211(m, lF, lG+aN)
	a = m.M
	b = m.StepsLeft
	dq = 0
	if D < dq {
		dr = dq
		goto J
	}
	if uint32(D) <= 255 {
		goto a8
	}
	if 27 < uint32(D-8206) {
		dr = dq
		goto J
	}
	dr = base.B2i32(uint32(D-8232) < 4294967272)
J:
	bk = dr
a9:
	if bk|base.B2i32(D == 47) == 0 {
		goto ba
	}
	if aN != 0 {
		goto bb
	}
	if aM != 0 {
		fG = d
		fH = c
		fI = ax
		dc = e
		fJ = ay
		fK = I
		fL = az
		fM = aA
		goto t
	}
	bg = 0
	cY = d
	bh = c
	cZ = ax
	c0 = e
	c1 = ay
	c2 = I
	fC = D
	c3 = az
	c4 = aA
	kX = bk
bc:
	if base.B2i32(bg == 0)&base.B2i32(fC == 47) != 0 {
		fG = cY
		fH = bh
		fI = cZ
		dc = c0
		fJ = c1
		fK = c2
		fL = c3
		fM = c4
		goto t
	}
	if kX == 0 {
		goto bd
	}
	if bg == 0 {
		goto be
	}
	if uint32(bg-4) < 9 {
		fG = cY
		fH = bh
		fI = cZ
		dc = c0
		fJ = c1
		fK = c2
		fL = c3
		fM = c4
		goto t
	}
	fD = 0
K:
	if uint32(fC) < 65536 {
		goto bf
	}
	kY = 2
bg:
	uK = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = uK + kY
	fE = fD
	c5 = cY
	by = bh
	c6 = cZ
	c7 = c0
	c8 = c1
	c9 = c2
	da = 0
	db = c3
	fF = c4
L:
	uL = *(*int32)(unsafe.Add(a, uint32(by)+8))
	uM = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if da < uL-uM {
		aM = fE
		d = c5
		c = by
		ax = c6
		e = c7
		ay = c8
		I = c9
		aN = da
		az = db
		aA = fF
		goto a7
	}
	x = c5
	i = c6
	fN = c7
	o = c8
	dd = c9
	fO = db
I:
	m.StepsLeft = b - 1
	uO = Fn17467(m, dd+16)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	uQ = Fn17194(m, fO)
	a = m.M
	b = m.StepsLeft
	uR = m.ExcPending
	if uR != 0 {
		goto a
	}
	m.G0 = dd + 128
	uS = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 0 < uS {
		goto a4
	}
	aJ = o + 16
	m.StepsLeft = b - 1
	Fn19048(m, aJ)
	a = m.M
	b = m.StepsLeft
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	uU = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = uU
	wX = *(*int64)(unsafe.Add(a, uint32(aJ)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = wX
	bz = i + 16
	de = o + 32
	uV = *(*int32)(unsafe.Add(a, uint32(de)+4))
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = uV
	*(*int32)(unsafe.Add(a, uint32(bz))) = 55391088
	uW = int32(*(*uint16)(unsafe.Add(a, uint32(de)+8)))
	*(*uint16)(unsafe.Add(a, uint32(bz)+8)) = uint16(uW)
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(de)+10)))
	*(*uint8)(unsafe.Add(a, uint32(bz)+10)) = uint8(uX)
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 0
	bA = i + 28
	df = o + 44
	uY = *(*int32)(unsafe.Add(a, uint32(df)+4))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = uY
	*(*int32)(unsafe.Add(a, uint32(bA))) = 55391088
	uZ = int32(*(*uint16)(unsafe.Add(a, uint32(df)+8)))
	*(*uint16)(unsafe.Add(a, uint32(bA)+8)) = uint16(uZ)
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(df)+10)))
	*(*uint8)(unsafe.Add(a, uint32(bA)+10)) = uint8(u0)
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = 0
	k7 = i + 40
	base.MemoryCopy(m, k7, o+56, int32(69))
	fP = i + 112
	fQ = o + 128
	k8 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = k8
	k9 = 1
	if uint32(k8-k9) <= uint32(k9) {
		goto bh
	}
bi:
	wY = *(*int64)(unsafe.Add(a, uint32(aJ)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+128)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(aJ)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = wZ
	fR = i + 136
	fS = o + 152
	w0 = *(*int64)(unsafe.Add(a, uint32(fS)))
	*(*int64)(unsafe.Add(a, uint32(fR))) = w0
	u2 = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	*(*int32)(unsafe.Add(a, uint32(fR)+8)) = u2
	*(*int32)(unsafe.Add(a, uint32(fS)+4)) = 0
	dg = i + 148
	dh = o + 164
	u3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = u3
	u4 = int32(*(*uint16)(unsafe.Add(a, uint32(dh)+4)))
	*(*uint16)(unsafe.Add(a, uint32(dg)+4)) = uint16(u4)
	u5 = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	*(*int32)(unsafe.Add(a, uint32(dg)+8)) = u5
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = i + 160
	dj = o + 176
	u6 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = u6
	u7 = int32(*(*uint16)(unsafe.Add(a, uint32(dj)+4)))
	*(*uint16)(unsafe.Add(a, uint32(di)+4)) = uint16(u7)
	u8 = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	*(*int32)(unsafe.Add(a, uint32(di)+8)) = u8
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(aJ)+180))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = u9
	w1 = *(*int64)(unsafe.Add(a, uint32(aJ)+172))
	*(*int64)(unsafe.Add(a, uint32(i)+172)) = w1
	m.StepsLeft = b - 1
	va = Fn17531(m, i+184, o+200)
	a = m.M
	b = m.StepsLeft
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	vc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = vc
	w2 = *(*int64)(unsafe.Add(a, uint32(x)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = w2
	m.StepsLeft = b - 1
	vd = Fn18583(m, bz, x+16)
	a = m.M
	b = m.StepsLeft
	ve = m.ExcPending
	if ve != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vf = Fn18583(m, bA, x+28)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	base.MemoryCopy(m, k7, x+40, int32(69))
	m.StepsLeft = b - 1
	Fn18825(m, fP, x+112)
	a = m.M
	b = m.StepsLeft
	vh = m.ExcPending
	if vh != 0 {
		goto a
	}
	w3 = *(*int64)(unsafe.Add(a, uint32(x)+128))
	*(*int64)(unsafe.Add(a, uint32(i)+128)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(x)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = w4
	m.StepsLeft = b - 1
	Fn18831(m, fR, x+136)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18933(m, dg, x+148)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18933(m, di, x+160)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	vl = *(*int32)(unsafe.Add(a, uint32(x)+180))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = vl
	w5 = *(*int64)(unsafe.Add(a, uint32(x)+172))
	*(*int64)(unsafe.Add(a, uint32(i)+172)) = w5
	m.StepsLeft = b - 1
	vm = Fn17521(m, va, x+184)
	a = m.M
	b = m.StepsLeft
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vo = Fn17525(m, o+200)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18936(m, o+176)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18936(m, o+164)
	a = m.M
	b = m.StepsLeft
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18834(m, o+152)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18827(m, o+128)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vu = Fn18591(m, o+44)
	a = m.M
	b = m.StepsLeft
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	vw = Fn18591(m, o+32)
	a = m.M
	b = m.StepsLeft
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	goto G
D:
	f0 = *(*int32)(unsafe.Add(a, _consts[16]))
	if f0 <= 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f0
	goto s
bj:
	if fZ == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn20115(m, l2)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[16])) = lq
	*(*int32)(unsafe.Add(a, _consts[14])) = 2
	goto H
a1:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	lm = 1
	*(*uint8)(unsafe.Add(a, _consts[15])) = uint8(lm)
	goto a2
E:
	goto bj
a3:
	fY = 1
	*(*int32)(unsafe.Add(a, _consts[14])) = fY
	fZ = fY
	goto E
a:
	m.StepsLeft = b
	return
a5:
	f5 = lC
	goto a6
M:
	uN = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	*(*int32)(unsafe.Add(a, uint32(k6))) = uN
	x = kZ
	i = k1
	fN = k2
	o = k3
	dd = k4
	fO = k5
	goto I
bk:
	*(*int32)(unsafe.Add(a, uint32(dc))) = 65811
	kZ = fG
	k0 = fH
	k1 = fI
	k2 = dc
	k3 = fJ
	k4 = fK
	k5 = fL
	k6 = fM
	goto M
t:
	goto bk
a8:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[8]))))
	bk = int32(uint32(lH)>>2) & 1
	goto a9
ba:
	if uint32(D) < 65536 {
		goto bl
	}
	f6 = 2
bm:
	f7 = f6 + aN
	if aM != 0 {
		fE = aM
		c5 = d
		by = c
		c6 = ax
		c7 = e
		c8 = ay
		c9 = I
		da = f7
		db = az
		fF = aA
		goto L
	}
	f8 = I + 16
	if 65536 <= D {
		goto bn
	}
	f9 = D
bo:
	m.StepsLeft = b - 1
	lJ = Fn17624(m, f8, f9)
	a = m.M
	b = m.StepsLeft
bp:
	fE = 0
	c5 = d
	by = c
	c6 = ax
	c7 = e
	c8 = ay
	c9 = I
	da = f7
	db = az
	fF = aA
	goto L
bl:
	f6 = 1
	goto bm
bn:
	m.StepsLeft = b - 1
	lI = Fn17624(m, f8, (int32(uint32(D)>>10)+55232)&65535)
	a = m.M
	b = m.StepsLeft
	if lI&1 == 0 {
		goto bp
	}
	f9 = D&1023 | 56320
	goto bo
bb:
	lK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lK + aN
	if aM == 0 {
		goto bq
	}
	X = 0
	oX = m.G0
	w = oX - 80
	m.G0 = w
	switch aM - 1 {
	case 0:
		goto br
	case 1:
		goto bs
	case 2:
		goto N
	case 3:
		goto bt
	case 4:
		goto bu
	case 5:
		goto bv
	case 6:
		goto bw
	case 7:
		goto bx
	case 8:
		goto by
	case 9:
		goto bz
	case 10:
		goto bA
	case 11:
		goto bB
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
c:
	al = 0
e:
	m.G0 = w + 80
	fw = d
	aI = c
	fx = ax
	cX = e
	fy = ay
	fz = I
	kR = D
	fA = az
	fB = aA
	kS = bk
	kT = al
bC:
	kU = *(*int32)(unsafe.Add(a, uint32(aI)))
	uH = *(*int32)(unsafe.Add(a, uint32(kU)+8))
	kV = int32(*(*int16)(unsafe.Add(a, uint32(kU)+4)))
	if kV < 0 {
		goto bD
	}
	kW = kV >> 5
bE:
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = kW
	uI = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 0 < uI {
		kZ = fw
		k0 = aI
		k1 = fx
		k2 = cX
		k3 = fy
		k4 = fz
		k5 = fA
		k6 = fB
		goto M
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = uJ + aN
	bg = kT
	cY = fw
	bh = aI
	cZ = fx
	c0 = cX
	c1 = fy
	c2 = fz
	fC = kR
	c3 = fA
	c4 = fB
	kX = kS
	goto bc
bq:
	ds = I + 16
	ga = 48
	g = I + ga
	bl = 0
	lL = m.G0
	r = lL - ga
	m.G0 = r
	lM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = lM + bl
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	lN = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	dt = int32(*(*int16)(unsafe.Add(a, uint32(bG)+4)))
	if dt < bl {
		goto bF
	}
	gc = dt >> 5
bG:
	if uint32(gb) < uint32(gc) {
		goto bH
	}
	ge = 65535
bI:
	switch ge - 46 {
	case 0:
		goto bJ
	default:
	case 2:
		goto bK
	case 18:
		goto bL
	case 23:
		goto bM
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if g5 != 0 {
		goto bN
	}
	g8 = 0
bO:
	if uint32(g8-4) <= 4294967293 {
		goto bP
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	bV = int32(*(*int16)(unsafe.Add(a, uint32(aC))))
	dL = bV & 65535
	if bV < 0 {
		goto bQ
	}
	if uint32(bV) <= 16447 {
		goto bR
	}
	if uint32(bV) <= 32703 {
		goto bS
	}
	nh = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+4)))
	ni = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+2)))
	v = nh | ni<<16
h:
	switch v {
	case 0, 1, 2, 3, 4:
		goto bT
	case 5, 6, 7:
		goto bU
	case 8:
		goto bV
	case 9, 10, 11, 12:
		goto bW
	case 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto bX
	case 24:
		goto bY
	case 25, 26, 27, 28, 29:
		goto bZ
	case 30:
		goto b0
	case 31, 32, 33, 34, 35, 36, 37:
		goto b1
	case 38, 39, 40, 41, 42, 43, 44, 45, 46:
		goto b2
	case 47, 48:
		goto b3
	case 49:
		goto b4
	case 50:
		goto b5
	case 51:
		goto b6
	case 52:
		goto b7
	case 53:
		goto b8
	case 54:
		goto b9
	case 55:
		goto ca
	case 56:
		goto cb
	case 57:
		goto cc
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = r + 48
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = -1
	oW = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = oW
	fw = d
	aI = c
	fx = ax
	cX = e
	fy = ay
	fz = I
	kR = D
	fA = az
	fB = aA
	kS = bk
	kT = h
	goto bC
cd:
	hp = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(hp)
	hq = 0
	ot = m.G0
	l = ot - 32
	m.G0 = l
	ou = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ov = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ou-ov < 2 {
		T = hq
		ag = hp
		goto P
	}
	aP = hq
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = aP + 1
	ow = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hr = ow + dN
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	ox = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	dO = int32(*(*int16)(unsafe.Add(a, uint32(bY)+4)))
	if dO < 0 {
		goto cf
	}
	hs = dO >> 5
cg:
	if uint32(hr) < uint32(hs) {
		goto ch
	}
	hu = 65535
ci:
	if hu != 48 {
		goto cj
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aP+2 < oA-oB {
		aP = dN
		goto ce
	}
	T = dN
	ag = aP + 2
P:
	oC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oC-oD <= ag {
		goto ck
	}
	oE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = oE + ag
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	oF = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	dP = int32(*(*int16)(unsafe.Add(a, uint32(bZ)+4)))
	if dP < 0 {
		goto cl
	}
	hw = dP >> 5
cm:
	if uint32(hv) < uint32(hw) {
		goto cn
	}
	hy = 65535
co:
	if hy&65534 == 42 {
		goto cp
	}
	oI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oI-oJ <= ag {
		goto cq
	}
	dQ = T
	b0 = ag
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = oK + b0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	oL = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	dR = int32(*(*int16)(unsafe.Add(a, uint32(b1)+4)))
	if dR < 0 {
		goto cs
	}
	hA = dR >> 5
ct:
	if uint32(hz) < uint32(hA) {
		goto cu
	}
	hC = 65535
cv:
	if hC != 35 {
		aQ = dQ
		b2 = b0
		goto u
	}
	hD = 1
	hE = dQ + hD
	dS = b0 + hD
	oO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dS < oO-oP {
		dQ = hE
		b0 = dS
		goto cr
	}
	aQ = hE
	b2 = dS
u:
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b2 < oQ-oR {
		goto Q
	}
	hF = 0
	if base.B2i32(T < hF)|base.B2i32(aQ < T)|base.B2i32(999 < aQ) == hF {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 65810
	hG = 9
cx:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = hH
	*(*int32)(unsafe.Add(a, uint32(l))) = hG
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = hH
	wa = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = wc
v:
	m.G0 = l + 32
	h = 2
	goto b
bK:
	gY = 1
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if mX == gY {
		goto cy
	}
	mY = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(mY)
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mZ-m0 < 2 {
		bo = gY
		goto R
	}
	bn = 0
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = bn + 1
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = m1 + gZ
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	m2 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	dJ = int32(*(*int16)(unsafe.Add(a, uint32(bU)+4)))
	if dJ < 0 {
		goto cA
	}
	g1 = dJ >> 5
cB:
	if uint32(g0) < uint32(g1) {
		goto cC
	}
	g3 = 65535
cD:
	if g3 != 48 {
		bo = bn
		goto R
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bn+2 < m5-m6 {
		bn = gZ
		goto cz
	}
	bo = bn + 2
R:
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bo < m7-m8 {
		goto cE
	}
	aO = r + 16
	if uint32(bo) <= 999 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 65810
	na = 1
	*(*uint8)(unsafe.Add(a, uint32(aO)+8)) = uint8(na)
cG:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(nb)
	v2 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = v2
	h = 0
	goto b
bM:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if mo == 1 {
		goto cH
	}
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gy)
	mp = m.G0
	af = mp - 48
	m.G0 = af
	mq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mq-mr == 1 {
		goto f
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = ms + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	mt = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	dz = int32(*(*int16)(unsafe.Add(a, uint32(bM)+4)))
	if dz < 0 {
		goto cI
	}
	gA = dz >> 5
cJ:
	if uint32(gz) < uint32(gA) {
		goto cK
	}
	dA = 65535
cL:
	if dA == 69 {
		goto cM
	}
	bm = gy
cN:
	my = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = my + bm
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	mz = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	dB = int32(*(*int16)(unsafe.Add(a, uint32(bN)+4)))
	if dB < 0 {
		goto cO
	}
	gD = dB >> 5
cP:
	if uint32(gC) < uint32(gD) {
		goto cQ
	}
	gF = 65535
cR:
	if gF == 43 {
		goto cS
	}
	bQ = bm
	gR = bl
cT:
	mO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bQ < mO-mP {
		goto cU
	}
	dI = bl
cV:
	if dA == 69 {
		goto cW
	}
	gX = af + 12
	*(*int64)(unsafe.Add(a, uint32(gX)+4)) = 65537
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
cX:
	bS = af + 24
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	vY = int64(*(*uint32)(unsafe.Add(a, uint32(af+12)+4)))
	*(*int64)(unsafe.Add(a, uint32(bS)+4)) = vY | base.I64_extend_i32_u(gR)<<32
	bT = af + 36
	if uint32(dI-1) <= 998 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = 65810
	*(*int32)(unsafe.Add(a, uint32(bT))) = 3
cZ:
	mW = *(*int32)(unsafe.Add(a, uint32(af)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = mW
	v1 = *(*int64)(unsafe.Add(a, uint32(af)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = v1
c0:
	m.G0 = af + 48
	h = 0
	goto b
bL:
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if lR == 1 {
		goto c1
	}
	lS = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(lS)
	gf = 0
	lT = m.G0
	u = lT - 32
	m.G0 = u
	lU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if lU-lV <= 0 {
		E = gf
		goto S
	}
	bH = gf
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = lW + bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	lX = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	du = int32(*(*int16)(unsafe.Add(a, uint32(bI)+4)))
	if du < 0 {
		goto c3
	}
	gh = du >> 5
c4:
	if uint32(gg) < uint32(gh) {
		goto c5
	}
	gj = 65535
c6:
	if gj != 64 {
		E = bH
		goto S
	}
	dv = bH + 1
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dv < l3-l4 {
		bH = dv
		goto c2
	}
	E = dv
S:
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l5-l6 <= E {
		aB = E
		goto w
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gk = l7 + E
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	l8 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	dw = int32(*(*int16)(unsafe.Add(a, uint32(bJ)+4)))
	if dw < 0 {
		goto c7
	}
	gl = dw >> 5
c8:
	if uint32(gk) < uint32(gl) {
		goto c9
	}
	gn = 65535
da:
	if gn&65534 == 42 {
		goto db
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mb-mc <= E {
		aB = E
		goto w
	}
	bK = E
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = md + bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	me = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	dx = int32(*(*int16)(unsafe.Add(a, uint32(bL)+4)))
	if dx < 0 {
		goto dd
	}
	gq = dx >> 5
de:
	if uint32(gp) < uint32(gq) {
		goto df
	}
	gs = 65535
dg:
	if gs != 35 {
		aB = bK
		goto w
	}
	dy = bK + 1
	mh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dy < mh-mi {
		bK = dy
		goto dc
	}
	aB = dy
w:
	mj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aB < mj-mk {
		goto T
	}
	gt = 0
	if base.B2i32(E <= gt)|base.B2i32(aB < E)|base.B2i32(999 < aB) == gt {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 65810
	gu = 9
di:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = gv
	*(*int32)(unsafe.Add(a, uint32(u))) = gu
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = gv
	vS = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = vU
U:
	m.G0 = u + 32
	h = 3
	goto b
bJ:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if lQ != 1 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
bF:
	gc = lN
	goto bG
bH:
	lO = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	if dt&2 != 0 {
		goto dj
	}
	gd = lO
dk:
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(gb<<1+gd))))
	ge = lP
	goto bI
dj:
	gd = bG + 6
	goto dk
c1:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
c3:
	gh = lX
	goto c4
c5:
	lY = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if du&2 != 0 {
		goto dl
	}
	gi = lY
dm:
	lZ = int32(*(*uint16)(unsafe.Add(a, uint32(gg<<1+gi))))
	gj = lZ
	goto c6
dl:
	gi = bI + 6
	goto dm
dn:
	if uint32(E-1) <= 998 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 65810
	gw = 9
dp:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = gx
	*(*int32)(unsafe.Add(a, uint32(u))) = gw
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = gx
	vV = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = vX
	goto U
T:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto U
db:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ml-mm <= E+1 {
		goto dn
	}
	goto T
c7:
	gl = l8
	goto c8
c9:
	l9 = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	if dw&2 != 0 {
		goto dq
	}
	gm = l9
dr:
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(gk<<1+gm))))
	gn = ma
	goto da
dq:
	gm = bJ + 6
	goto dr
dd:
	gq = me
	goto de
df:
	mf = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if dx&2 != 0 {
		goto ds
	}
	gr = mf
dt:
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(gp<<1+gr))))
	gs = mg
	goto dg
ds:
	gr = bL + 6
	goto dt
dh:
	*(*uint16)(unsafe.Add(a, uint32(u)+14)) = uint16(aB)
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = -1
	gu = 3
	goto di
do:
	mn = 65535
	*(*uint16)(unsafe.Add(a, uint32(u)+14)) = uint16(mn)
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = -1
	gw = 3
	goto dp
cH:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto c0
cI:
	gA = mt
	goto cJ
cK:
	mu = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if dz&2 != 0 {
		goto du
	}
	gB = mu
dv:
	mv = int32(*(*uint16)(unsafe.Add(a, uint32(gz<<1+gB))))
	dA = mv
	goto cL
du:
	gB = bM + 6
	goto dv
cM:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if mw-mx == 2 {
		goto f
	}
	bm = 2
	goto cN
cO:
	gD = mz
	goto cP
cQ:
	mA = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	if dB&2 != 0 {
		goto dw
	}
	gE = mA
dx:
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(gC<<1+gE))))
	gF = mB
	goto cR
dw:
	gE = bN + 6
	goto dx
cS:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = bm + 1
	if mC-mD == dC {
		goto f
	}
	mE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = mE + dC
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	mF = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	dD = int32(*(*int16)(unsafe.Add(a, uint32(bO)+4)))
	if dD < 0 {
		goto dy
	}
	gH = dD >> 5
dz:
	if uint32(gG) < uint32(gH) {
		goto dA
	}
	gJ = 65535
dB:
	if gJ != 33 {
		goto dC
	}
	gP = 1
dD:
	mM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gQ = bm + 2
	if mM-mN == gQ {
		goto f
	}
	bQ = gQ
	gR = gP
	goto cT
dy:
	gH = mF
	goto dz
dA:
	mG = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	if dD&2 != 0 {
		goto dE
	}
	gI = mG
dF:
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(gG<<1+gI))))
	gJ = mH
	goto dB
dE:
	gI = bO + 6
	goto dF
dC:
	gK = 5
	mI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = mI + dC
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	mJ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	dE = int32(*(*int16)(unsafe.Add(a, uint32(bP)+4)))
	if dE < 0 {
		goto dG
	}
	gM = dE >> (uint(gK) % 32)
dH:
	if uint32(gL) < uint32(gM) {
		goto dI
	}
	gO = 65535
dJ:
	if gO != 63 {
		goto f
	}
	gP = gK
	goto dD
dG:
	gM = mJ
	goto dH
dI:
	mK = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if dE&2 != 0 {
		goto dK
	}
	gN = mK
dL:
	mL = int32(*(*uint16)(unsafe.Add(a, uint32(gL<<1+gN))))
	gO = mL
	goto dJ
dK:
	gN = bP + 6
	goto dL
cU:
	dF = bl
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gS = mQ + (bQ + dF)
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	mR = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	dG = int32(*(*int16)(unsafe.Add(a, uint32(bR)+4)))
	if dG < 0 {
		goto dN
	}
	gT = dG >> 5
dO:
	if uint32(gS) < uint32(gT) {
		goto dP
	}
	gV = 65535
dQ:
	if gV != 48 {
		goto f
	}
	dH = dF + 1
	mU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bQ+dH < mU-mV {
		dF = dH
		goto dM
	}
	dI = dH
	goto cV
dN:
	gT = mR
	goto dO
dP:
	mS = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	if dG&2 != 0 {
		goto dR
	}
	gU = mS
dS:
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(gS<<1+gU))))
	gV = mT
	goto dQ
dR:
	gU = bR + 6
	goto dS
cW:
	gW = af + 12
	*(*int64)(unsafe.Add(a, uint32(gW)+4)) = 65539
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	goto cX
cY:
	vZ = int64(*(*uint16)(unsafe.Add(a, uint32(bS)+4)))
	v0 = int64(*(*uint32)(unsafe.Add(a, uint32(bS)+8)))
	*(*int64)(unsafe.Add(a, uint32(bT)+4)) = vZ | (base.I64_extend_i32_u(dI<<16) | v0<<32)
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	goto cZ
cy:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
cA:
	g1 = m2
	goto cB
cC:
	m3 = *(*int32)(unsafe.Add(a, uint32(bU)+16))
	if dJ&2 != 0 {
		goto dT
	}
	g2 = m3
dU:
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(g0<<1+g2))))
	g3 = m4
	goto cD
dT:
	g2 = bU + 6
	goto dU
cE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
cF:
	g4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aO)+4)) = uint8(g4)
	m9 = 65535
	*(*uint16)(unsafe.Add(a, uint32(aO)+2)) = uint16(m9)
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(bo)
	*(*uint8)(unsafe.Add(a, uint32(aO)+8)) = uint8(g4)
	goto cG
bN:
	g6 = 1
	nc = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if 0 <= nc {
		dK = g6
		goto V
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(g5))))
	if uint32(g7) < 64 {
		dK = g6
		goto V
	}
	dK = int32(uint32(g7)>>15) ^ 3
V:
	g8 = dK
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
bQ:
	bW = dL & 32767
	if uint32(bW) < 16384 {
		v = bW
		goto h
	}
	if bW == 32767 {
		ne = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+4)))
		nf = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+2)))
		v = ne | nf<<16
		goto h
	}
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+2)))
	v = nd | bW<<16 - 1073741824
	goto h
bR:
	v = int32(uint32(dL)>>6) - 1
	goto h
bS:
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+2)))
	v = ng | dL<<10&33488896 - 16842752
	goto h
cc:
	or = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if or == 1 {
		goto dV
	}
	os = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(os)
	h = 12
	goto b
cb:
	op = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if op == 1 {
		goto dW
	}
	oq = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(oq)
	h = 11
	goto b
ca:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if on == 1 {
		goto dX
	}
	oo = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(oo)
	h = 10
	goto b
b9:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ok == 1 {
		goto dY
	}
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ho)
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ol == ho {
		goto dZ
	}
	om = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(om)
	h = 9
	goto b
b8:
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if oi == 1 {
		goto d0
	}
	oj = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(oj)
	h = 8
	goto b
b7:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if of == 1 {
		goto d1
	}
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(hn)
	og = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if og == hn {
		goto d2
	}
	oh = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(oh)
	h = 7
	goto b
b6:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if od == 1 {
		goto d3
	}
	oe = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(oe)
	h = 6
	goto b
b5:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if ob == 1 {
		goto d4
	}
	oc = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(oc)
	h = 5
	goto b
b4:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if n9 == 1 {
		goto d5
	}
	oa = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(oa)
	h = 4
	goto b
b3:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if n8 == 1 {
		goto d6
	}
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(hk)
	if v == 48 {
		goto d7
	}
	hl = 2
d8:
	if v != 47 {
		goto d9
	}
	hm = 0
ea:
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = hm
	h = 0
	goto b
b2:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	if n6 == 1 {
		goto eb
	}
	n7 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(n7)
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = v - 38
	h = 0
	goto b
b1:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if n4 == 1 {
		goto ec
	}
	n5 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(n5)
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = v - 31
	h = 0
	goto b
b0:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if nZ == 1 {
		goto ed
	}
	n0 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(n0)
	m.StepsLeft = b - 1
	n1 = Fn18269(m, 8572463, e)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18828(m, d+112, n1)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	h = 0
	goto b
bZ:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if nV == 1 {
		goto ee
	}
	nW = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(nW)
	bX = r + 16
	dM = v - 25
	if 5 <= uint32(dM) {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = dM
	hi = dM << 1
	nX = int32(*(*uint16)(unsafe.Add(a, uint32(hi)+uint32(_consts[17]))))
	*(*uint16)(unsafe.Add(a, uint32(bX)+4)) = uint16(nX)
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(hi)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(bX)+2)) = uint16(hj)
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(hj)
	nY = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = nY
	v9 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = v9
	h = 0
	goto b
bY:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if nM == 1 {
		goto eg
	}
	nN = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(nN)
	he = 0
	an = r + 4
	hf = 0
	*(*uint8)(unsafe.Add(a, uint32(an)+4)) = uint8(hf)
	nO = 65535
	*(*uint16)(unsafe.Add(a, uint32(an)+2)) = uint16(nO)
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(he)
	*(*uint8)(unsafe.Add(a, uint32(an)+8)) = uint8(hf)
	ao = r + 16
	hg = 0
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if nP == 1 {
		goto eh
	}
	hh = int32(*(*int16)(unsafe.Add(a, uint32(an))))
	if base.B2i32(hg < hh)|0 == 0 {
		goto ei
	}
	nS = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+8)) = uint8(nS)
	*(*int32)(unsafe.Add(a, uint32(ao))) = 65810
W:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(nU)
	v8 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = v8
	h = he
	goto b
bX:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if nJ == 1 {
		goto ej
	}
	nK = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(nK)
	hd = v - 13
	if 11 <= uint32(hd) {
		goto ek
	}
	nL = *(*int32)(unsafe.Add(a, uint32(hd<<2)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = nL
	h = 0
	goto b
bW:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if nG == 1 {
		goto el
	}
	nH = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(nH)
	J = r + 16
	switch v - 9 {
	case 0:
		goto em
	case 1:
		goto en
	case 2:
		goto eo
	case 3:
		goto ep
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+13)))
	if nw == 1 {
		goto eq
	}
	ha = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(ha)
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if nx == ha {
		goto er
	}
	ny = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ny)
	W = r + 16
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 2
	m.StepsLeft = b - 1
	Fn18833(m, d+136, W)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18834(m, W)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = 3
	*(*uint8)(unsafe.Add(a, uint32(W)+10)) = uint8(nB)
	nC = 6
	*(*uint16)(unsafe.Add(a, uint32(W)+8)) = uint16(nC)
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 55391088
	m.StepsLeft = b - 1
	Fn18589(m, d+16, W)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nE = Fn18591(m, W)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	h = 0
	goto b
bU:
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if nm == 1 {
		goto es
	}
	nn = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(nn)
	F = r + 16
	switch v - 5 {
	case 0:
		goto et
	case 1:
		goto eu
	case 2:
		goto ev
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if nj == 1 {
		goto ew
	}
	nk = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(nk)
	V = r + 16
	switch v {
	case 0:
		goto ex
	case 1:
		goto ey
	case 2:
		goto ez
	case 3:
		goto eA
	case 4:
		goto eB
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
ew:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
i:
	nl = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = nl
	v3 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = v3
	h = base.B2i32(v&-2 == 2)
	goto b
ex:
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	goto i
eB:
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = 2
	goto i
eA:
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 65539
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	goto i
ez:
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 65537
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	goto i
ey:
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = 1
	goto i
es:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
x:
	m.StepsLeft = b - 1
	Fn18589(m, d+16, F)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nu = Fn18591(m, F)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	h = 0
	goto b
et:
	ns = 16
	*(*uint8)(unsafe.Add(a, uint32(F)+10)) = uint8(ns)
	g9 = 0
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(g9)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(F))) = 55391088
	goto x
ev:
	nq = 3
	*(*uint8)(unsafe.Add(a, uint32(F)+10)) = uint8(nq)
	nr = 7
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(nr)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = 55391088
	goto x
eu:
	no = 3
	*(*uint8)(unsafe.Add(a, uint32(F)+10)) = uint8(no)
	np = 6
	*(*uint16)(unsafe.Add(a, uint32(F)+8)) = uint16(np)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = 55391088
	goto x
eq:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
er:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
el:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
m:
	nI = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = nI
	v4 = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = v6
	if v == 9 {
		goto eC
	}
	hc = 3
eD:
	h = hc
	goto b
em:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(J))) = 2
	goto m
ep:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = 8
	goto m
eo:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = hb
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = hb
	*(*int32)(unsafe.Add(a, uint32(J))) = 8
	goto m
en:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	lf = 0
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = lf
	*(*int64)(unsafe.Add(a, uint32(J)+13)) = lf
	goto m
eC:
	hc = 2
	goto eD
ej:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
ek:
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
eh:
	nQ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = nQ
	v7 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(ao))) = v7
	goto W
eE:
	*(*uint16)(unsafe.Add(a, uint32(ao))) = uint16(hh)
	nT = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+8)) = uint8(nT)
	goto W
ei:
	nR = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+4)) = uint8(nR)
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(hg)
	goto eE
ee:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
ef:
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
ec:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
eb:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d7:
	hl = hk
	goto d8
d9:
	hm = hl
	goto ea
d5:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d3:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d1:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d2:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
d0:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
dY:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
dZ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
dX:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
dV:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	h = 0
	goto b
cj:
	T = aP
	ag = aP + 1
	goto P
cf:
	hs = ox
	goto cg
ch:
	oy = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	if dO&2 != 0 {
		goto eF
	}
	ht = oy
eG:
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(hr<<1+ht))))
	hu = oz
	goto ci
eF:
	ht = bY + 6
	goto eG
eH:
	ap = d + 40
	if T == 0 {
		goto eI
	}
	if uint32(T) <= 999 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 65810
	hI = 9
eK:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = hJ
	*(*int32)(unsafe.Add(a, uint32(l))) = hI
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = hJ
	wg = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = wi
	goto v
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto v
cp:
	oS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oS-oT <= ag+1 {
		goto eH
	}
	goto Q
ck:
	aQ = T
	b2 = ag
	goto u
cl:
	hw = oF
	goto cm
cn:
	oG = *(*int32)(unsafe.Add(a, uint32(bZ)+16))
	if dP&2 != 0 {
		goto eL
	}
	hx = oG
eM:
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(hv<<1+hx))))
	hy = oH
	goto co
eL:
	hx = bZ + 6
	goto eM
cq:
	aQ = T
	b2 = ag
	goto u
cs:
	hA = oL
	goto ct
cu:
	oM = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	if dR&2 != 0 {
		goto eN
	}
	hB = oM
eO:
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(hz<<1+hB))))
	hC = oN
	goto cv
eN:
	hB = b1 + 6
	goto eO
cw:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = -1
	*(*uint16)(unsafe.Add(a, uint32(l)+10)) = uint16(aQ)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(T)
	hG = 2
	goto cx
eI:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	lg = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = lg
	*(*int64)(unsafe.Add(a, uint32(l)+13)) = lg
	oU = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(ap)+24)) = oU
	wd = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = wf
	goto v
eJ:
	oV = 65535
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(oV)
	*(*int32)(unsafe.Add(a, uint32(l)+10)) = -1
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(T)
	hI = 2
	goto eK
N:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = 55438190
	ui = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+12)) = uint16(ui)
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 23198628
	wP = *(*int64)(unsafe.Add(a, uint32(w)+72))
	*(*int64)(unsafe.Add(a, uint32(w))) = wP
	U = w + 8
	m.StepsLeft = b - 1
	Fn17233(m, U, w)
	a = m.M
	b = m.StepsLeft
	uj = m.ExcPending
	if uj != 0 {
		goto a
	}
	uk = m.G0
	aw = uk - 80
	m.G0 = aw
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(fs)+4)))
	if kE&17 != 0 {
		ft = 0
		goto X
	}
	if kE&2 != 0 {
		ft = fs + 6
		goto X
	}
	ul = *(*int32)(unsafe.Add(a, uint32(fs)+16))
	ft = ul
X:
	kF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = ft + kF<<1
	C = aw + 12
	um = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = um - kF
	un = 8
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(un)
	*(*int32)(unsafe.Add(a, uint32(C))) = 23198628
	cT = *(*int32)(unsafe.Add(a, uint32(aw+76)))
	if cT == 0 {
		goto eP
	}
	kG = -1
	kH = base.B2i32(be == kG)
	if kH&1|base.B2i32(be < kG) != 0 {
		goto Y
	}
	if kH|1 != 0 {
		goto eQ
	}
	up = int32(*(*uint16)(unsafe.Add(a, uint32(cT+be<<1))))
	if up != 0 {
		goto Y
	}
	bf = be
	cU = 8
Z:
	if bf <= 1023 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bf
	kI = cU | -32
eS:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cT
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(kI)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bf + 0
aa:
	ut = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ut
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if kJ&1 != 0 {
		goto eT
	}
	kK = 0
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if kL&1 != 0 {
		cV = kK
		goto y
	}
	uv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	kM = base.I32_extend16_s(kJ)
	if kM < 0 {
		goto eU
	}
	fu = kM >> 5
eV:
	uw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fv = base.I32_extend16_s(kL)
	if fv < 0 {
		goto eW
	}
	kN = fv >> 5
eX:
	if fu != kN {
		cV = kK
		goto y
	}
	ux = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if fv&2 != 0 {
		goto eY
	}
	kO = ux
eZ:
	uy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	uz = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if uz&2 != 0 {
		goto e0
	}
	kP = uy
e1:
	m.StepsLeft = b - 1
	uA = Fn24543(m, kP, kO, fu<<1)
	a = m.M
	b = m.StepsLeft
	cV = base.B2i32(base.B2i32(uA == 0) != 0)
y:
	m.StepsLeft = b - 1
	uB = Fn17194(m, C)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	m.G0 = aw + 80
	m.StepsLeft = b - 1
	uD = Fn17194(m, U)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if cV != 0 {
		goto e2
	}
	kQ = 0
	uG = *(*int32)(unsafe.Add(a, uint32(e)))
	if kQ < uG {
		al = kQ
		goto e
	}
	goto O
bs:
	tp = m.G0
	f = tp - 32
	m.G0 = f
	kg = 0
	tq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kh = tq + kg
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	tr = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	fl = int32(*(*int16)(unsafe.Add(a, uint32(cN)+4)))
	if fl < kg {
		goto e3
	}
	ki = fl >> 5
e4:
	if uint32(kh) < uint32(ki) {
		goto e5
	}
	kk = 65535
e6:
	if kk != 64 {
		bx = X
		goto n
	}
	tu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tu-tv <= 0 {
		B = X
		goto ab
	}
	cO = X
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kl = tw + cO
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	tx = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	fm = int32(*(*int16)(unsafe.Add(a, uint32(cP)+4)))
	if fm < 0 {
		goto e8
	}
	km = fm >> 5
e9:
	if uint32(kl) < uint32(km) {
		goto fa
	}
	ko = 65535
fb:
	if ko != 64 {
		B = cO
		goto ab
	}
	fn = cO + 1
	tA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fn < tA-tB {
		cO = fn
		goto e7
	}
	B = fn
ab:
	tC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tC-tD <= B {
		S = B
		goto z
	}
	tE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kp = tE + B
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	tF = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	fo = int32(*(*int16)(unsafe.Add(a, uint32(cQ)+4)))
	if fo < 0 {
		goto fc
	}
	kq = fo >> 5
fd:
	if uint32(kp) < uint32(kq) {
		goto fe
	}
	ks = 65535
ff:
	if ks&65534 == 42 {
		goto fg
	}
	tI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tI-tJ <= B {
		S = B
		goto z
	}
	cR = B
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kt = tK + cR
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	tL = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	fp = int32(*(*int16)(unsafe.Add(a, uint32(cS)+4)))
	if fp < 0 {
		goto fi
	}
	ku = fp >> 5
fj:
	if uint32(kt) < uint32(ku) {
		goto fk
	}
	kw = 65535
fl:
	if kw != 35 {
		S = cR
		goto z
	}
	fq = cR + 1
	tO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if fq < tO-tP {
		cR = fq
		goto fh
	}
	S = fq
z:
	p = d + 40
	tQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tQ-tR <= S {
		goto fm
	}
	tS = *(*int32)(unsafe.Add(a, uint32(c)))
	tT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	tU = Fn17211(m, tS, tT+S)
	a = m.M
	b = m.StepsLeft
	if tU != 114 {
		goto fn
	}
	kx = 0
fo:
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S+1 < t0-t1 {
		goto o
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if t2 == 9 {
		goto fp
	}
	ky = 0
	if base.B2i32(S < B)|base.B2i32(B <= ky)|base.B2i32(999 < S) == ky {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 9
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 65810
ac:
	t6 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = t6
	wy = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = wz
	wA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(p))) = wA
	bx = 1
n:
	m.G0 = f + 32
	if bx != 0 {
		al = 3
		goto e
	}
	kD = 0
	uh = *(*int32)(unsafe.Add(a, uint32(e)))
	if kD < uh {
		al = kD
		goto e
	}
	goto N
br:
	i8 = 1
	st = m.G0
	bs = st - 16
	m.G0 = bs
	i9 = 0
	su = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ja = su + i9
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	sv = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	eQ = int32(*(*int16)(unsafe.Add(a, uint32(cz)+4)))
	if eQ < i9 {
		goto fr
	}
	jb = eQ >> 5
fs:
	if uint32(ja) < uint32(jb) {
		goto ft
	}
	jd = 65535
fu:
	if jd&65534 != 42 {
		eU = X
		goto ad
	}
	sy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if sy-sz < 2 {
		cB = X
		eT = 1
		goto ae
	}
	a7 = X
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = a7 + 1
	sA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	je = sA + eR
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	sB = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	eS = int32(*(*int16)(unsafe.Add(a, uint32(cA)+4)))
	if eS < 0 {
		goto fw
	}
	jf = eS >> 5
fx:
	if uint32(je) < uint32(jf) {
		goto fy
	}
	jh = 65535
fz:
	if jh != 101 {
		goto fA
	}
	sE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7+2 < sE-sF {
		a7 = eR
		goto fv
	}
	cB = eR
	eT = a7 + 2
ae:
	sG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eT < sG-sH {
		eU = X
		goto ad
	}
	ji = 4
	cC = bs + ji
	jj = d + ji
	if uint32(cB-1) <= 998 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = 65810
	*(*int32)(unsafe.Add(a, uint32(cC))) = 3
fC:
	sI = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = sI
	wr = *(*int64)(unsafe.Add(a, uint32(bs)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = wr
	eU = 1
ad:
	m.G0 = bs + 16
	if eU != 0 {
		al = i8
		goto e
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < sJ {
		goto c
	}
	cD = 0
	sK = m.G0
	t = sK - 96
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+80)) = cD
	eV = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = eV
	*(*int32)(unsafe.Add(a, uint32(t)+84)) = eV
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eV
	sL = m.G0
	a8 = sL - 16
	m.G0 = a8
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(eW)+4)))
	if jk&17 != 0 {
		eX = cD
		goto af
	}
	if jk&2 != 0 {
		eX = eW + 6
		goto af
	}
	sM = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	eX = sM
af:
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = eX + jl<<1
	sN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	sO = Fn17184(m, t+12, 0, a8+12, sN-jl)
	a = m.M
	b = m.StepsLeft
	sP = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = sP
	m.G0 = a8 + 16
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(t)+16)))
	if jm&17 != 0 {
		eY = 0
		goto ag
	}
	if jm&2 != 0 {
		eY = t + 18
		goto ag
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(t)+28))
	eY = sQ
ag:
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = eY
	A = t + 80
	sR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	sS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = sR - sS
	jn = *(*int32)(unsafe.Add(a, uint32(t+76)))
	if eZ < 0 {
		goto fD
	}
	if eZ != 0 {
		goto ah
	}
fE:
	jo = 0
	jp = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if jp == jo {
		bw = jo
		goto p
	}
	jq = 1
	sU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if 0 <= sU {
		ak = jq
		goto d
	}
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(jp))))
	if uint32(jr) < 64 {
		ak = jq
		goto d
	}
	fi = jr
ai:
	bw = int32(uint32(fi)>>15) ^ 3
p:
	tc = *(*int32)(unsafe.Add(a, uint32(t)+76))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = tc
	m.StepsLeft = b - 1
	td = Fn17194(m, t+12)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	if uint32(bw-4) < 4294967294 {
		fk = cD
		goto aj
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+88))
	cL = int32(*(*int16)(unsafe.Add(a, uint32(aH))))
	fj = cL & 65535
	if cL < 0 {
		goto fF
	}
	if uint32(cL) <= 16447 {
		goto fG
	}
	if uint32(cL) <= 32703 {
		goto fH
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+4)))
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+2)))
	bd = tj | tk<<16
j:
	kd = bd - 38
	if 8 < uint32(kd) {
		fk = cD
		goto aj
	}
	ke = t + 12
	*(*int32)(unsafe.Add(a, uint32(ke))) = 0
	ws = int64(*(*uint32)(unsafe.Add(a, uint32(d+4)+4)))
	*(*int64)(unsafe.Add(a, uint32(ke)+4)) = ws | base.I64_extend_i32_u(kd)<<32
	tl = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = tl
	wt = *(*int64)(unsafe.Add(a, uint32(t)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = wt
	fk = 1
aj:
	m.StepsLeft = b - 1
	tm = Fn17467(m, t+80)
	a = m.M
	b = m.StepsLeft
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	m.G0 = t + 96
	if fk != 0 {
		al = i8
		goto e
	}
	kf = 0
	to = *(*int32)(unsafe.Add(a, uint32(e)))
	if to <= kf {
		goto O
	}
	al = kf
	goto e
bB:
	rF = m.G0
	k = rF - 224
	m.G0 = k
	eI = k + 168
	rG = 0
	*(*uint8)(unsafe.Add(a, uint32(eI)+8)) = uint8(rG)
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(eI))) = k + 177
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(k)+220)) = cw
	rH = *(*int32)(unsafe.Add(a, uint32(k)+168))
	*(*uint8)(unsafe.Add(a, uint32(rH))) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(k)+164)) = cw
	rI = m.G0
	a4 = rI - 16
	m.G0 = a4
	eJ = *(*int32)(unsafe.Add(a, uint32(c)))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(eJ)+4)))
	if iY&17 != 0 {
		eK = cw
		goto ak
	}
	if iY&2 != 0 {
		eK = eJ + 6
		goto ak
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(eJ)+16))
	eK = rJ
ak:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = eK + iZ<<1
	rK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	rL = Fn17184(m, k+32, 0, a4+12, rK-iZ)
	a = m.M
	b = m.StepsLeft
	rM = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = rM
	m.G0 = a4 + 16
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+36)))
	if i0&17 != 0 {
		eL = 0
		goto al
	}
	if i0&2 != 0 {
		eL = k + 38
		goto al
	}
	rN = *(*int32)(unsafe.Add(a, uint32(k)+48))
	eL = rN
al:
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = eL
	R = k + 100
	rO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = rO - rP
	rQ = 8
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(rQ)
	*(*int32)(unsafe.Add(a, uint32(R))) = 23198628
	cx = *(*int32)(unsafe.Add(a, uint32(k+96)))
	if cx == 0 {
		goto fI
	}
	i1 = -1
	i2 = base.B2i32(a5 == i1)
	if i2&1|base.B2i32(a5 < i1) != 0 {
		goto am
	}
	if i2|1 != 0 {
		goto fJ
	}
	rS = int32(*(*uint16)(unsafe.Add(a, uint32(cx+a5<<1))))
	if rS != 0 {
		goto am
	}
	a6 = a5
	cy = 8
an:
	if a6 <= 1023 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a6
	i3 = cy | -32
fL:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cx
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(i3)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a6 + 0
ao:
	m.StepsLeft = b - 1
	rW = Fn17151(m, k+168, R, k+164)
	a = m.M
	b = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rY = Fn17194(m, R)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(k)+96))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r0
	m.StepsLeft = b - 1
	r1 = Fn17194(m, k+32)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(k)+164))
	if eM == 26 {
		i4 = 65811
		goto ap
	}
	if 0 < eM {
		i4 = eM
		goto ap
	}
	m.StepsLeft = b - 1
	z = Fn17080(m, 88)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	if z == 0 {
		goto fM
	}
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(eN)
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(z))) = z + 12
	br = z + 60
	*(*uint8)(unsafe.Add(a, uint32(br)+24)) = uint8(eN)
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(br)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(br))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = eN
	r5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if r5 <= 0 {
		goto fN
	}
fO:
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if sc != 0 {
		goto fP
	}
fQ:
	m.StepsLeft = b - 1
	Fn17095(m, z)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
q:
	m.StepsLeft = b - 1
	Fn17562(m, k+168)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	m.G0 = k + 224
	goto c
bA:
	rc = m.G0
	s = rc - 208
	m.G0 = s
	eD = s + 152
	rd = 0
	*(*uint8)(unsafe.Add(a, uint32(eD)+8)) = uint8(rd)
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(eD))) = s + 161
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(s)+204)) = ct
	re = *(*int32)(unsafe.Add(a, uint32(s)+152))
	*(*uint8)(unsafe.Add(a, uint32(re))) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(s)+148)) = ct
	iP = 16
	rf = m.G0
	a1 = rf - iP
	m.G0 = a1
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(eE)+4)))
	if iQ&17 != 0 {
		eF = ct
		goto aq
	}
	if iQ&2 != 0 {
		eF = eE + 6
		goto aq
	}
	rg = *(*int32)(unsafe.Add(a, uint32(eE)+16))
	eF = rg
aq:
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = eF + iR<<1
	rh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	ri = Fn17184(m, s+iP, 0, a1+12, rh-iR)
	a = m.M
	b = m.StepsLeft
	rj = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = rj
	m.G0 = a1 + 16
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(s)+20)))
	if iS&17 != 0 {
		eG = 0
		goto ar
	}
	if iS&2 != 0 {
		eG = s + 22
		goto ar
	}
	rk = *(*int32)(unsafe.Add(a, uint32(s)+32))
	eG = rk
ar:
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = eG
	Q = s + 84
	rl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	rm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = rl - rm
	rn = 8
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(rn)
	*(*int32)(unsafe.Add(a, uint32(Q))) = 23198628
	cu = *(*int32)(unsafe.Add(a, uint32(s+80)))
	if cu == 0 {
		goto fR
	}
	iT = -1
	iU = base.B2i32(a2 == iT)
	if iU&1|base.B2i32(a2 < iT) != 0 {
		goto as
	}
	if iU|1 != 0 {
		goto fS
	}
	rp = int32(*(*uint16)(unsafe.Add(a, uint32(cu+a2<<1))))
	if rp != 0 {
		goto as
	}
	a3 = a2
	cv = 8
at:
	if a3 <= 1023 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a3
	iV = cv | -32
fU:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cu
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(iV)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a3 + 0
au:
	m.StepsLeft = b - 1
	rt = Fn17151(m, s+152, Q, s+148)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rv = Fn17194(m, Q)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	rx = *(*int32)(unsafe.Add(a, uint32(s)+80))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = rx
	m.StepsLeft = b - 1
	ry = Fn17194(m, s+16)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(s)+148))
	if eH == 26 {
		iX = 65811
		goto av
	}
	if 0 < eH {
		iX = eH
		goto av
	}
	rA = *(*int32)(unsafe.Add(a, uint32(s)+152))
	m.StepsLeft = b - 1
	iW = Fn18269(m, rA, e)
	a = m.M
	b = m.StepsLeft
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	if iW != 0 {
		goto fV
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
aw:
	m.StepsLeft = b - 1
	Fn17562(m, s+152)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	m.G0 = s + 208
	goto c
bz:
	qt = m.G0
	aj = qt - 32
	m.G0 = aj
	ep = 0
	qu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iq = qu + ep
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	qv = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	eq = int32(*(*int16)(unsafe.Add(a, uint32(cl)+4)))
	if eq < ep {
		goto fX
	}
	ir = eq >> 5
fY:
	if uint32(iq) < uint32(ir) {
		goto fZ
	}
	it = 65535
f0:
	bp = it & 65534
	cm = base.B2i32(bp == 42)
	if bp == 42 {
		goto f1
	}
	er = ep
f2:
	es = 42
	iu = base.B2i32(bp != es)
	qy = base.B2i32(bp == es)
	qz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if qy|base.B2i32(qz-qA <= cm) != 0 {
		as = cm
		ez = iu
		eA = er
		goto ax
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iv = qB + cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	qC = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	et = int32(*(*int16)(unsafe.Add(a, uint32(cn)+4)))
	if et < 0 {
		goto f3
	}
	iw = et >> 5
f4:
	if uint32(iv) < uint32(iw) {
		goto f5
	}
	iy = 65535
f6:
	if iy != 35 {
		as = cm
		ez = iu
		eA = er
		goto ax
	}
	eu = 1
	if bp == es {
		goto f7
	}
	bq = eu
f8:
	qF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if qF-qG <= bq {
		ex = bq
		ey = eu
		goto ay
	}
	co = eu
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = bq + co
	qH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iA = qH + (iz - 1)
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	qI = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	ev = int32(*(*int16)(unsafe.Add(a, uint32(cp)+4)))
	if ev < 0 {
		goto ga
	}
	iB = ev >> 5
gb:
	if uint32(iA) < uint32(iB) {
		goto gc
	}
	iD = 65535
gd:
	if iD != 35 {
		goto ge
	}
	iE = 1
	ew = co + iE
	iF = bq + ew
	qL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if iF-iE < qL-qM {
		co = ew
		goto f9
	}
	ex = iF - 1
	ey = ew
ay:
	as = ex
	ez = 1
	eA = ey
ax:
	qN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if qN-qO <= as {
		goto gf
	}
	qP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if qP-qQ <= as {
		goto gg
	}
	cq = X
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = as + cq
	qR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iH = qR + iG
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	qS = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	eB = int32(*(*int16)(unsafe.Add(a, uint32(cr)+4)))
	if eB < 0 {
		goto gi
	}
	iI = eB >> 5
gj:
	if uint32(iH) < uint32(iI) {
		goto gk
	}
	iK = 65535
gl:
	if iK != 48 {
		cs = iG
		at = cq
		goto A
	}
	eC = cq + 1
	iL = as + eC
	qV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if iL < qV-qW {
		cq = eC
		goto gh
	}
	cs = iL
	at = eC
A:
	qX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	qY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cs < qX-qY {
		goto gm
	}
	if ez != 0 {
		goto gn
	}
	aZ = -1
gp:
	if aZ == -1 {
		goto gq
	}
	Z = aj + 8
	if uint32(at) <= 999 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 65810
	q3 = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(q3)
gs:
	aa = aj + 20
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if q4 == 1 {
		goto gt
	}
	iO = int32(*(*int16)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(aZ < iO)|base.B2i32(999 < uint32(aZ)) == 0 {
		goto gu
	}
	if aZ == -1 {
		goto gv
	}
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(q9)
	*(*int32)(unsafe.Add(a, uint32(aa))) = 65810
az:
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+28)))
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(rb)
	wn = *(*int64)(unsafe.Add(a, uint32(aj)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = wn
aA:
	m.G0 = aj + 32
	goto c
bt:
	m.StepsLeft = b - 1
	Fn18700(m, c, d+40, e)
	a = m.M
	b = m.StepsLeft
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	al = 3
	goto e
bx:
	pW = m.G0
	n = pW - 224
	m.G0 = n
	d2 = n + 168
	pX = 0
	*(*uint8)(unsafe.Add(a, uint32(d2)+8)) = uint8(pX)
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d2))) = n + 177
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+220)) = b6
	pY = *(*int32)(unsafe.Add(a, uint32(n)+168))
	*(*uint8)(unsafe.Add(a, uint32(pY))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(n)+164)) = b6
	pZ = m.G0
	aV = pZ - 16
	m.G0 = aV
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(d3)+4)))
	if hZ&17 != 0 {
		d4 = b6
		goto aB
	}
	if hZ&2 != 0 {
		d4 = d3 + 6
		goto aB
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	d4 = p0
aB:
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = d4 + h0<<1
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	p2 = Fn17184(m, n+32, 0, aV+12, p1-h0)
	a = m.M
	b = m.StepsLeft
	p3 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = p3
	m.G0 = aV + 16
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+36)))
	if h1&17 != 0 {
		d5 = 0
		goto aC
	}
	if h1&2 != 0 {
		d5 = n + 38
		goto aC
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	d5 = p4
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = d5
	O = n + 100
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = p5 - p6
	p7 = 8
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(p7)
	*(*int32)(unsafe.Add(a, uint32(O))) = 23198628
	b7 = *(*int32)(unsafe.Add(a, uint32(n+96)))
	if b7 == 0 {
		goto gw
	}
	h2 = -1
	h3 = base.B2i32(aW == h2)
	if h3&1|base.B2i32(aW < h2) != 0 {
		goto aD
	}
	if h3|1 != 0 {
		goto gx
	}
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+aW<<1))))
	if p9 != 0 {
		goto aD
	}
	aX = aW
	b8 = 8
aE:
	if aX <= 1023 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aX
	h4 = b8 | -32
gz:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = b7
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(h4)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aX + 0
aF:
	m.StepsLeft = b - 1
	qd = Fn17151(m, n+168, O, n+164)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qf = Fn17194(m, O)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	qh = *(*int32)(unsafe.Add(a, uint32(n)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = qh
	m.StepsLeft = b - 1
	qi = Fn17194(m, n+32)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+164))
	if d6 == 26 {
		ip = 65811
		goto aG
	}
	if 0 < d6 {
		ip = d6
		goto aG
	}
	qk = *(*int32)(unsafe.Add(a, uint32(n)+220))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = qk
	ql = *(*int32)(unsafe.Add(a, uint32(n)+168))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ql
	wk = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = wk
	aD = d + 148
	h5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if h5 != 0 {
		goto gA
	}
gB:
	h6 = n + 8
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+4))
	*(*uint16)(unsafe.Add(a, uint32(aD)+4)) = uint16(h7)
	m.StepsLeft = b - 1
	K = Fn17080(m, base.I32_extend16_s(h7)+1)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = K
	if K == 0 {
		goto gC
	}
	P = int32(*(*int16)(unsafe.Add(a, uint32(aD)+4)))
	if 0 < P {
		goto gD
	}
gE:
	qq = 0
	*(*uint8)(unsafe.Add(a, uint32(P+K))) = uint8(qq)
aH:
	m.StepsLeft = b - 1
	Fn17562(m, n+168)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	m.G0 = n + 224
	goto c
bw:
	pq = m.G0
	j = pq - 224
	m.G0 = j
	dX = j + 168
	pr = 0
	*(*uint8)(unsafe.Add(a, uint32(dX)+8)) = uint8(pr)
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(dX))) = j + 177
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+220)) = b3
	ps = *(*int32)(unsafe.Add(a, uint32(j)+168))
	*(*uint8)(unsafe.Add(a, uint32(ps))) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = b3
	pt = m.G0
	aS = pt - 16
	m.G0 = aS
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(dY)+4)))
	if hS&17 != 0 {
		dZ = b3
		goto aI
	}
	if hS&2 != 0 {
		dZ = dY + 6
		goto aI
	}
	pu = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	dZ = pu
aI:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = dZ + hT<<1
	pv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	pw = Fn17184(m, j+32, 0, aS+12, pv-hT)
	a = m.M
	b = m.StepsLeft
	px = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = px
	m.G0 = aS + 16
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(j)+36)))
	if hU&17 != 0 {
		d0 = 0
		goto aJ
	}
	if hU&2 != 0 {
		d0 = j + 38
		goto aJ
	}
	py = *(*int32)(unsafe.Add(a, uint32(j)+48))
	d0 = py
aJ:
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = d0
	y = j + 100
	pz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = pz - pA
	pB = 8
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(pB)
	*(*int32)(unsafe.Add(a, uint32(y))) = 23198628
	b4 = *(*int32)(unsafe.Add(a, uint32(j+96)))
	if b4 == 0 {
		goto gF
	}
	hV = -1
	hW = base.B2i32(aT == hV)
	if hW&1|base.B2i32(aT < hV) != 0 {
		goto aK
	}
	if hW|1 != 0 {
		goto gG
	}
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(b4+aT<<1))))
	if pD != 0 {
		goto aK
	}
	aU = aT
	b5 = 8
aL:
	if aU <= 1023 {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aU
	hX = b5 | -32
gI:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = b4
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(hX)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aU + 0
aM:
	m.StepsLeft = b - 1
	pH = Fn17151(m, j+168, y, j+164)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pJ = Fn17194(m, y)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	pL = *(*int32)(unsafe.Add(a, uint32(j)+96))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = pL
	m.StepsLeft = b - 1
	pM = Fn17194(m, j+32)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if d1 == 26 {
		hY = 65811
		goto aN
	}
	if 0 < d1 {
		hY = d1
		goto aN
	}
	pO = *(*int32)(unsafe.Add(a, uint32(j)+220))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(j)+168))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = pP
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 55391036
	wj = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = wj
	m.StepsLeft = b - 1
	Fn18905(m, y, j+8, j+36)
	a = m.M
	b = m.StepsLeft
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18589(m, d+16, y)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pS = Fn18591(m, y)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	pU = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if 0 < pU {
		goto gJ
	}
aO:
	m.StepsLeft = b - 1
	Fn17562(m, j+168)
	a = m.M
	b = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	m.G0 = j + 224
	goto c
bv:
	dW = d + 16
	m.StepsLeft = b - 1
	hQ = Fn18582(m, w+8, dW)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20117(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	hR = 0
	pj = *(*int32)(unsafe.Add(a, uint32(e)))
	if pj <= hR {
		goto gK
	}
gL:
	m.StepsLeft = b - 1
	po = Fn18591(m, hQ)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	al = hR
	goto e
bu:
	m.StepsLeft = b - 1
	Fn20117(m, c, d, e)
	a = m.M
	b = m.StepsLeft
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	goto c
by:
	oY = m.G0
	G = oY - 80
	m.G0 = G
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oZ-o0 != 3 {
		goto gM
	}
	hK = 16
	o1 = m.G0
	aR = o1 - hK
	m.G0 = aR
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(dT)+4)))
	if hL&17 != 0 {
		dU = 0
		goto aP
	}
	if hL&2 != 0 {
		dU = dT + 6
		goto aP
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	dU = o2
aP:
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = dU + hM<<1
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	o4 = Fn17184(m, G+hK, 0, aR+12, o3-hM)
	a = m.M
	b = m.StepsLeft
	o5 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = o5
	m.G0 = aR + 16
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(G)+20)))
	if hN&17 != 0 {
		dV = 0
		goto aQ
	}
	if hN&2 != 0 {
		dV = G + 22
		goto aQ
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(G)+32))
	dV = o6
aQ:
	hO = G + 16
	m.StepsLeft = b - 1
	o7 = Fn17194(m, hO)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = dV
	m.StepsLeft = b - 1
	hP = Fn18598(m, hO, G+8, G+12)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	pa = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if 0 < pb {
		goto gN
	}
	m.StepsLeft = b - 1
	pc = Fn18583(m, d+16, hP)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
gO:
	m.StepsLeft = b - 1
	pe = Fn18591(m, hP)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
gP:
	m.G0 = G + 80
	goto c
gM:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto gP
gN:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto gO
gK:
	m.StepsLeft = b - 1
	pk = Fn18583(m, d+28, dW)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pm = Fn18583(m, dW, hQ)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto gL
gF:
	pC = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(pC)
	goto aM
gG:
	if aT != -1 {
		aU = aT
		b5 = 8
		goto aL
	}
	m.StepsLeft = b - 1
	pF = Fn17121(m, b4)
	a = m.M
	b = m.StepsLeft
	pG = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	aU = pF
	b5 = pG
	goto aL
aK:
	pE = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(pE)
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
	goto aM
gH:
	hX = b5&31 | aU<<5
	goto gI
aN:
	*(*int32)(unsafe.Add(a, uint32(e))) = hY
	goto aO
gJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto aO
gw:
	p8 = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(p8)
	goto aF
gx:
	if aW != -1 {
		aX = aW
		b8 = 8
		goto aE
	}
	m.StepsLeft = b - 1
	qb = Fn17121(m, b7)
	a = m.M
	b = m.StepsLeft
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	aX = qb
	b8 = qc
	goto aE
aD:
	qa = 1
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(qa)
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = 0
	goto aF
gy:
	h4 = b8&31 | aX<<5
	goto gz
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = ip
	goto aH
gA:
	m.StepsLeft = b - 1
	Fn17082(m, h5)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	goto gB
gC:
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 7
	qo = 0
	*(*uint16)(unsafe.Add(a, uint32(aD)+4)) = uint16(qo)
	goto aH
gD:
	Y = *(*int32)(unsafe.Add(a, uint32(h6)))
	if (K^Y)&3 != 0 {
		goto gQ
	}
	h8 = 0
	h9 = base.B2i32(P != h8)
	if Y&3 == h8 {
		goto gR
	}
	if P == 0 {
		goto gS
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ia)
	if ia == 0 {
		goto gT
	}
	d7 = 1
	d8 = K + d7
	b9 = P - d7
	ca = 0
	d9 = Y + d7
	if base.B2i32(d9&3 == ca)|base.B2i32(b9 == ca) == ca {
		goto gU
	}
	ah = b9
	aq = d9
	ai = d8
	aY = base.B2i32(b9 != ca)
k:
	if aY == 0 {
		eo = ai
		goto aR
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if qp == 0 {
		goto gV
	}
	if uint32(ah) < 4 {
		ci = ah
		ek = aq
		cj = ai
		goto aS
	}
	eg = ah
	cg = aq
	ch = ai
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(cg)))
	ig = -2139062144
	if (16843008-eh|eh)&ig != ig {
		ij = eg
		ik = cg
		il = ch
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = eh
	ei = 4
	ih = ch + ei
	ii = cg + ei
	ej = eg - ei
	if 3 < uint32(ej) {
		eg = ej
		cg = ii
		ch = ih
		goto gW
	}
	ci = ej
	ek = ii
	cj = ih
aS:
	if ci == 0 {
		eo = cj
		goto aR
	}
	ij = ci
	ik = ek
	il = cj
gX:
	el = ij
	em = ik
	ck = il
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(im)
	if im == 0 {
		goto gZ
	}
	en = 1
	in = ck + en
	io = el - en
	if io != 0 {
		el = io
		em = em + en
		ck = in
		goto gY
	}
	eo = in
aR:
	ar = 0
	aE = eo
g:
	if ar != 0 {
		goto g0
	}
g1:
	goto gE
gQ:
	ci = P
	ek = Y
	cj = K
	goto aS
gR:
	ah = P
	aq = Y
	ai = K
	aY = h9
	goto k
gS:
	ah = P
	aq = Y
	ai = K
	aY = h9
	goto k
gT:
	ar = P
	aE = K
	goto g
gU:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	*(*uint8)(unsafe.Add(a, uint32(d8))) = uint8(ib)
	if ib == 0 {
		ar = b9
		aE = d8
		goto g
	}
	ea = 2
	eb = K + ea
	cb = P - ea
	cc = 0
	ec = Y + ea
	if base.B2i32(ec&3 == cc)|base.B2i32(cb == cc) != cc {
		ah = cb
		aq = ec
		ai = eb
		aY = base.B2i32(cb != cc)
		goto k
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(ic)
	if ic == 0 {
		ar = cb
		aE = eb
		goto g
	}
	cd = 3
	ed = K + cd
	ce = P - cd
	cf = 0
	ee = Y + cd
	if base.B2i32(ee&cd == cf)|base.B2i32(ce == cf) != cf {
		ah = ce
		aq = ee
		ai = ed
		aY = base.B2i32(ce != cf)
		goto k
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(id)
	if id == 0 {
		ar = ce
		aE = ed
		goto g
	}
	ef = 4
	ie = P - ef
	ah = ie
	aq = Y + ef
	ai = K + ef
	aY = base.B2i32(ie != 0)
	goto k
gV:
	ar = ah
	aE = ai
	goto g
gZ:
	ar = el
	aE = ck
	goto g
g0:
	base.MemoryFill(m, aE, int32(0), ar)
	goto g1
fX:
	ir = qv
	goto fY
fZ:
	qw = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	if eq&2 != 0 {
		goto g2
	}
	is = qw
g3:
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(iq<<1+is))))
	it = qx
	goto f0
g2:
	is = cl + 6
	goto g3
f1:
	er = -1
	goto f2
f3:
	iw = qC
	goto f4
f5:
	qD = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	if et&2 != 0 {
		goto g4
	}
	ix = qD
g5:
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(iv<<1+ix))))
	iy = qE
	goto f6
g4:
	ix = cn + 6
	goto g5
f7:
	bq = 2
	goto f8
ge:
	ex = iz - 1
	ey = co
	goto ay
ga:
	iB = qI
	goto gb
gc:
	qJ = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if ev&2 != 0 {
		goto g6
	}
	iC = qJ
g7:
	qK = int32(*(*uint16)(unsafe.Add(a, uint32(iA<<1+iC))))
	iD = qK
	goto gd
g6:
	iC = cp + 6
	goto g7
gf:
	cs = as
	at = X
	goto A
gg:
	cs = as
	at = X
	goto A
gi:
	iI = qS
	goto gj
gk:
	qT = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	if eB&2 != 0 {
		goto g8
	}
	iJ = qT
g9:
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(iH<<1+iJ))))
	iK = qU
	goto gl
g8:
	iJ = cr + 6
	goto g9
gm:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto aA
gn:
	aZ = eA + at
	goto gp
gq:
	a0 = aj + 20
	if uint32(at) <= 999 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = 65810
	q0 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+8)) = uint8(q0)
hb:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+28)))
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(q1)
	wl = *(*int64)(unsafe.Add(a, uint32(aj)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+100)) = wl
	goto aA
ha:
	iM = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+4)) = uint8(iM)
	qZ = 65535
	*(*uint16)(unsafe.Add(a, uint32(a0)+2)) = uint16(qZ)
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(at)
	*(*uint8)(unsafe.Add(a, uint32(a0)+8)) = uint8(iM)
	goto hb
gr:
	iN = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+4)) = uint8(iN)
	q2 = 65535
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(q2)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(at)
	*(*uint8)(unsafe.Add(a, uint32(Z)+8)) = uint8(iN)
	goto gs
gt:
	q5 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = q5
	wm = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = wm
	goto az
aT:
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(iO)
	ra = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+8)) = uint8(ra)
	goto az
gu:
	q6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+4)) = uint8(q6)
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(aZ)
	goto aT
gv:
	q7 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+4)) = uint8(q7)
	q8 = 65535
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(q8)
	goto aT
fR:
	ro = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(ro)
	goto au
fS:
	if a2 != -1 {
		a3 = a2
		cv = 8
		goto at
	}
	m.StepsLeft = b - 1
	rr = Fn17121(m, cu)
	a = m.M
	b = m.StepsLeft
	rs = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	a3 = rr
	cv = rs
	goto at
as:
	rq = 1
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(rq)
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 0
	goto au
fT:
	iV = cv&31 | a3<<5
	goto fU
av:
	*(*int32)(unsafe.Add(a, uint32(e))) = iX
	goto aw
hc:
	m.StepsLeft = b - 1
	Fn18828(m, d+112, iW)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	goto aw
fV:
	rC = *(*int32)(unsafe.Add(a, uint32(e)))
	if rC <= 0 {
		goto hc
	}
	goto fW
fI:
	rR = 2
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(rR)
	goto ao
fJ:
	if a5 != -1 {
		a6 = a5
		cy = 8
		goto an
	}
	m.StepsLeft = b - 1
	rU = Fn17121(m, cx)
	a = m.M
	b = m.StepsLeft
	rV = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	a6 = rU
	cy = rV
	goto an
am:
	rT = 1
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(rT)
	*(*int64)(unsafe.Add(a, uint32(R)+12)) = 0
	goto ao
fK:
	i3 = cy&31 | a6<<5
	goto fL
hd:
	ab = k + 100
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = eO
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(ab))) = eO
	if z == eO {
		goto r
	}
	m.StepsLeft = b - 1
	Fn18495(m, z)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	sh = *(*int32)(unsafe.Add(a, uint32(i6)))
	if sh != 1 {
		goto r
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+9)))
	if si != 1 {
		goto r
	}
	sj = *(*int32)(unsafe.Add(a, uint32(i5)))
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(sj)+8)))
	if int32(uint32(sk)>>7) != 0 {
		goto r
	}
	sl = *(*int32)(unsafe.Add(a, uint32(ab)))
	eP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(eP)))
	sm = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	*(*int32)(unsafe.Add(a, uint32(ab))) = sl + sm
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+8)))
	if sn != 0 {
		goto he
	}
hf:
	m.StepsLeft = b - 1
	Fn17095(m, eP)
	a = m.M
	b = m.StepsLeft
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 0
r:
	m.StepsLeft = b - 1
	Fn18833(m, d+136, ab)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18834(m, ab)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	goto q
ap:
	*(*int32)(unsafe.Add(a, uint32(e))) = i4
	goto q
fM:
	r4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < r4 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	goto q
fN:
	r6 = *(*int32)(unsafe.Add(a, uint32(k)+220))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(k)+168))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r7
	wo = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = wo
	m.StepsLeft = b - 1
	Fn18492(m, z, k+8, e)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if r9 <= 0 {
		goto hg
	}
hh:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	goto fO
hg:
	sa = *(*int32)(unsafe.Add(a, uint32(z)))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(sa)+8)))
	if sb&112 == 0 {
		goto hd
	}
	goto hh
fP:
	sd = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn17082(m, sd)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	goto fQ
he:
	m.StepsLeft = b - 1
	Fn17082(m, i7)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto hf
fr:
	jb = sv
	goto fs
ft:
	sw = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	if eQ&2 != 0 {
		goto hi
	}
	jc = sw
hj:
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(ja<<1+jc))))
	jd = sx
	goto fu
hi:
	jc = cz + 6
	goto hj
fA:
	cB = a7
	eT = a7 + 1
	goto ae
fw:
	jf = sB
	goto fx
fy:
	sC = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	if eS&2 != 0 {
		goto hk
	}
	jg = sC
hl:
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(je<<1+jg))))
	jh = sD
	goto fz
hk:
	jg = cA + 6
	goto hl
fB:
	wp = int64(*(*uint16)(unsafe.Add(a, uint32(jj)+4)))
	wq = int64(*(*uint32)(unsafe.Add(a, uint32(jj)+8)))
	*(*int64)(unsafe.Add(a, uint32(cC)+4)) = wp | (base.I64_extend_i32_u(cB<<16) | wq<<32)
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	goto fC
d:
	bw = ak
	goto p
ah:
	js = 0
	jt = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if jt == js {
		bw = js
		goto p
	}
	sV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a9 = jt
	ac = sV
	cE = jn
	aF = eZ
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= aF {
		goto hn
	}
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if jB != 0 {
		goto ho
	}
	e7 = a9
	e8 = ac
hp:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e8
	jI = 1
	if 0 <= e8 {
		ak = jI
		goto d
	}
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(e7))))
	if uint32(jJ) < 64 {
		ak = jI
		goto d
	}
	fi = jJ
	goto ai
fD:
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(jn))))
	if sT == 0 {
		goto fE
	}
	goto ah
hq:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kc
	ak = kc
	goto d
l:
	goto hq
aU:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = jO
	e9 = jK
	bt = jL
	ba = jM
	bu = jN
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	jQ = jP & 63
	ad = jP
	au = e9 + 2
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) <= 47 {
		goto hs
	}
	if uint32(ad) <= 63 {
		goto ht
	}
	if 32768 <= uint32(ad) {
		goto l
	}
	if uint32(ad) < 16448 {
		ad = jQ
		goto aV
	}
	if uint32(ad) <= 32703 {
		goto hu
	}
	kb = au + 4
hv:
	ad = jQ
	au = kb
	goto aV
hw:
	jK = cF
	jL = cG + 2
	jM = 0 - e1
	jN = jw
	jO = jv
	goto aU
hn:
	if aF != 0 {
		goto hx
	}
	e3 = a9
	e4 = ac
hy:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = e3
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e4
	jz = 1
	if 0 <= e4 {
		ak = jz
		goto d
	}
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(e3))))
	if uint32(jA) < 64 {
		ak = jz
		goto d
	}
	fi = jA
	goto ai
hx:
	ju = -1
	if ju <= ac {
		goto hz
	}
	jv = ac
hA:
	cF = a9
	e0 = ac
	cG = cE
	e1 = 1 - aF
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	if e0 < 0 {
		goto hw
	}
	sW = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	if jw != sW {
		goto l
	}
	jx = 2
	e2 = 1
	jy = e1 + e2
	if jy != e2 {
		cF = cF + jx
		e0 = e0 - e2
		cG = cG + jx
		e1 = jy
		goto hB
	}
	e3 = a9 + aF<<1
	e4 = ac - aF
	goto hy
hz:
	jv = ju
	goto hA
ho:
	jC = -1
	if jC <= ac {
		goto hC
	}
	jD = ac
hD:
	cH = a9
	e5 = ac
	cI = cE + 2
	e6 = jB
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e5 < 0 {
		goto hF
	}
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	if e6 != sX {
		goto l
	}
	jE = e5 - 1
	jF = 2
	jG = cH + jF
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if jH != 0 {
		cH = jG
		e5 = jE
		cI = cI + jF
		e6 = jH
		goto hE
	}
	e7 = jG
	e8 = jE
	goto hp
hC:
	jD = jC
	goto hD
hF:
	jK = cH
	jL = cI
	jM = aF
	jN = e6
	jO = jD
	goto aU
hs:
	if ad != 0 {
		goto hG
	}
	sY = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	fa = sY
	fb = au + 2
hH:
	jR = fa + 1
	if 5 <= fa {
		goto hI
	}
	jU = jR
	jV = fb
hJ:
	jW = jU + 1
	N = jV
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s3 = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if s3 == bu {
		goto hL
	}
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	j3 = s7 & 32767
	if uint32(j3) < 16384 {
		bc = N + 4
		goto aW
	}
	if j3 != 32767 {
		bc = N + 6
		goto aW
	}
	bc = N + 8
aW:
	j4 = jW - 1
	if 2 < j4 {
		jW = j4
		N = bc
		goto hK
	}
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if s8 == bu {
		goto hM
	}
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j6
	j7 = j6
hN:
	aG = j7
B:
	if aG == 0 {
		bw = 0
		goto p
	}
	if ba < 0 {
		goto hO
	}
	if ba == 0 {
		ak = aG
		goto d
	}
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	j9 = ba - 1
	ka = s9
hP:
	if aG == 2 {
		goto l
	}
	ta = *(*int32)(unsafe.Add(a, uint32(A)+8))
	e9 = ta
	bt = bt + 2
	ba = j9
	bu = ka
	goto hr
hG:
	fa = ad
	fb = au
	goto hH
hI:
	fc = jR
	L = fb
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = int32(uint32(fc) >> 1)
	sZ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if bu < sZ {
		goto hR
	}
	ff = fc - jS
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if uint32(jT) < 64512 {
		goto hS
	}
	if jT == 65535 {
		goto hT
	}
	bb = ff
	bv = L + 6
C:
	if 5 < bb {
		fc = bb
		L = bv
		goto hQ
	}
	jU = bb
	jV = bv
	goto hJ
hR:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	if uint32(cJ) < 64512 {
		fd = cJ
		fe = L + 4
		goto aX
	}
	if cJ == 65535 {
		goto hU
	}
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	fd = s2 | cJ<<16 + 67108864
	fe = L + 6
aX:
	bb = jS
	bv = fe + fd<<1
	goto C
hU:
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	fd = s0 | s1<<16
	fe = L + 8
	goto aX
hS:
	bb = ff
	bv = L + 4
	goto C
hT:
	bb = ff
	bv = L + 8
	goto C
hL:
	jX = N + 2
	cK = int32(*(*int16)(unsafe.Add(a, uint32(jX))))
	if cK < 0 {
		goto hV
	}
	jY = cK & 65535
	if uint32(cK) < 16384 {
		fg = jY
		fh = N + 4
		goto aY
	}
	if cK != 32767 {
		goto hW
	}
	s5 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	fg = s5 | s6<<16
	fh = N + 8
aY:
	jZ = 1
	j0 = fh + fg<<(uint(jZ)%32)
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(j0))))
	if 64 <= uint32(j1) {
		goto hX
	}
	j2 = jZ
hY:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j0
	aG = j2
	goto B
hV:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = jX
	aG = 2
	goto B
hW:
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	fg = s4 | jY<<16 - 1073741824
	fh = N + 6
	goto aY
hX:
	j2 = int32(uint32(j1)>>15) ^ 3
	goto hY
hM:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bc + 2
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+2)))
	if uint32(j5) < 64 {
		j7 = 1
		goto hN
	}
	aG = int32(uint32(j5)>>15) ^ 3
	goto B
hO:
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	if j8 == 0 {
		ak = aG
		goto d
	}
	j9 = ba
	ka = j8
	goto hP
ht:
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if bu != tb {
		goto l
	}
	a9 = au + 2
	ac = ad - 49
	cE = bt
	aF = ba
	goto hm
hu:
	kb = au + 2
	goto hv
fF:
	cM = fj & 32767
	if uint32(cM) < 16384 {
		bd = cM
		goto j
	}
	if cM == 32767 {
		tg = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+4)))
		th = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+2)))
		bd = tg | th<<16
		goto j
	}
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+2)))
	bd = tf | cM<<16 - 1073741824
	goto j
fG:
	bd = int32(uint32(fj)>>6) - 1
	goto j
fH:
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+2)))
	bd = ti | fj<<10&33488896 - 16842752
	goto j
e3:
	ki = tr
	goto e4
e5:
	ts = *(*int32)(unsafe.Add(a, uint32(cN)+16))
	if fl&2 != 0 {
		goto hZ
	}
	kj = ts
h0:
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(kh<<1+kj))))
	kk = tt
	goto e6
hZ:
	kj = cN + 6
	goto h0
e8:
	km = tx
	goto e9
fa:
	ty = *(*int32)(unsafe.Add(a, uint32(cP)+16))
	if fm&2 != 0 {
		goto h1
	}
	kn = ty
h2:
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(kl<<1+kn))))
	ko = tz
	goto fb
h1:
	kn = cP + 6
	goto h2
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65811
	bx = 0
	goto n
fm:
	kC = 1
	if B == kC {
		goto h3
	}
	goto o
h4:
	av = d + 40
	t7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if t7 == 9 {
		goto h5
	}
	if uint32(B-1) <= 998 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 9
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 65810
aZ:
	ub = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ub
	wF = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = wH
	bx = 1
	goto n
fn:
	tX = *(*int32)(unsafe.Add(a, uint32(c)))
	tY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	tZ = Fn17211(m, tX, tY+S)
	a = m.M
	b = m.StepsLeft
	if tZ != 115 {
		goto o
	}
	kx = 1
	goto fo
fg:
	tV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	tW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if tV-tW <= B+1 {
		goto h4
	}
	goto o
fc:
	kq = tF
	goto fd
fe:
	tG = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	if fo&2 != 0 {
		goto h7
	}
	kr = tG
h8:
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(kp<<1+kr))))
	ks = tH
	goto ff
h7:
	kr = cQ + 6
	goto h8
fi:
	ku = tL
	goto fj
fk:
	tM = *(*int32)(unsafe.Add(a, uint32(cS)+16))
	if fp&2 != 0 {
		goto h9
	}
	kv = tM
ia:
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(kt<<1+kv))))
	kw = tN
	goto fl
h9:
	kv = cS + 6
	goto ia
fp:
	wu = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f))) = wx
	goto ac
fq:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = kz
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(kz)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = kx
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	t3 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+21)))
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(t3)
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+23)))
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(t4)
	t5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t5
	goto ac
h5:
	wB = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(f))) = wE
	goto aZ
h6:
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = kA
	kB = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(kB)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = kA
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(B)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(kB)
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(av)+21)))
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(t8)
	t9 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+23)))
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(t9)
	ua = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ua
	goto aZ
h3:
	uc = *(*int32)(unsafe.Add(a, uint32(p)))
	if uc == 9 {
		goto ib
	}
	if uint32(S-1) <= 998 {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 9
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 65810
a0:
	ug = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ug
	wM = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(p))) = wO
	bx = kC
	goto n
ib:
	wI = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f))) = wL
	goto a0
ic:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(fr)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fr
	*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(p)+21)))
	*(*uint16)(unsafe.Add(a, uint32(f)+21)) = uint16(ud)
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(p)+23)))
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(ue)
	uf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = uf
	goto a0
eP:
	uo = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(uo)
	goto aa
eQ:
	if be != -1 {
		bf = be
		cU = 8
		goto Z
	}
	m.StepsLeft = b - 1
	ur = Fn17121(m, cT)
	a = m.M
	b = m.StepsLeft
	us = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	bf = ur
	cU = us
	goto Z
Y:
	uq = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(uq)
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 0
	goto aa
eR:
	kI = cU&31 | bf<<5
	goto eS
eT:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	cV = uu & 1
	goto y
eU:
	fu = uv
	goto eV
eW:
	kN = uw
	goto eX
eY:
	kO = w + 14
	goto eZ
e0:
	kP = aw + 18
	goto e1
e2:
	cW = d + 40
	wQ = *(*int64)(unsafe.Add(a, uint32(cW)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = wQ
	wR = *(*int64)(unsafe.Add(a, uint32(cW)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(cW)+8))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = wS
	wT = *(*int64)(unsafe.Add(a, uint32(cW)))
	*(*int64)(unsafe.Add(a, uint32(U))) = wT
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 1
	uF = *(*int32)(unsafe.Add(a, uint32(w)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = uF
	wU = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = wW
	goto c
bD:
	kW = uH
	goto bE
bd:
	fD = bg
	goto K
be:
	fD = bg
	goto K
bf:
	kY = 1
	goto bg
bh:
	u1 = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	*(*int32)(unsafe.Add(a, uint32(fP)+4)) = u1
	*(*int32)(unsafe.Add(a, uint32(fQ)+4)) = 0
	goto bi
}
