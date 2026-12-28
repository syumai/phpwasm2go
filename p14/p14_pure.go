//go:build !arm64 && !amd64

package p14

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p8"
	"unsafe"
)

func Fn531(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, e, n, o, p, h, f, q, i, r, j, s, t, u, g, v int32
	var w, c, x, y, z, A, d, B, k int32
	l = m.G0
	e = l - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != f {
		goto d
	}
	j = f
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.StepsLeft = b - 1
	g = Fn816(m, j, s, u, 0, e)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if w == 6 {
		goto f
	}
	m.StepsLeft = b - 1
	z = Fn4723(m, g)
	a = m.M
	b = m.StepsLeft
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto g
	}
	k = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
i:
	m.G0 = e + 16
	m.StepsLeft = b
	return
c:
	m.StepsLeft = b - 1
	Fn689(m)
	a = m.M
	b = m.StepsLeft
	o = m.ExcPending
	if o == 0 {
		goto i
	}
a:
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	q = Fn4769(m, h, f)
	a = m.M
	b = m.StepsLeft
	if q&1 != 0 {
		goto j
	}
	i = 46007412
k:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	j = r
	goto e
j:
	i = 46007288
	goto k
f:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		d = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	d = c
	goto b
g:
	k = 6
	goto h
}
func Fn12136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, xU, g, m5, V, aw, m6, m7, iv, gw, xV, bE, xW, gx, gy, xX int32
	var m8, cy, iw, m9, gz, ix, iy, aL, fa, fb, bF, fc, fd, fe, iz, xY int32
	var xZ, gA, bZ, iA, x0, iB, iC, iD, na, nb, nc, iE, nd, ne, d0, x1 int32
	var x2, x3, x4, x5, x6, nf, ng, nh, d1, do, gB, x7, ni, d2, dp, dq int32
	var dr, ds, d3, d4, gC, iF, gD, iG, af, gE, bg, nj, d5, nk, gF, dt int32
	var iH, gG, x8, x9, gH, ya, nl, yb, yc, iI, yd, ye, yf, yg, iJ, yh int32
	var iK, iL, gI, gJ, ah, yi, du, nm, yj, gK, yk, ff, nn, yl, ym, yn int32
	var no, yo, np, yp, iM, nq, gL, yq, yr, ys, iN, yt, yu, d6, d7, nr int32
	var gM, ns, yv, gN, nt, iO, nu, iP, iQ, iR, bh, at, nv, a3, nw, yw int32
	var yx, gO, yy, yz, yA, nx, yB, iS, ny, yC, nz, yD, nA, nB, yE, d8 int32
	var nC, dv, yF, yG, yH, nD, iT, yI, nE, nF, yJ, nG, iU, nH, yK, j int32
	var k, l, n, b, R, f, T, bG, aj, S, ag, Y, X, a4, o, bH int32
	var aF, d9, p, q, cz, r, ak, s, t, u, v, w, x, iV, aG, nI int32
	var iW, nJ, al, aR, aU, h, y, yL, yM, aV, am, nK, fg, yN, yO, iX int32
	var a5, nL, nM, yP, yQ, gP, yR, nN, yS, yT, nO, nP, yU, iY, nQ, yV int32
	var nR, yW, nS, nT, nU, nV, yX, fh, ea, au, aM, yY, ax, ai, yZ, dw int32
	var y0, y1, y2, nW, iZ, y3, nX, nY, y4, nZ, i0, n0, n1, n2, n3, n4 int32
	var n5, n6, y5, y6, n7, n8, y7, n9, i1, y8, oa, ob, oc, od, oe, of int32
	var aS, og, y9, za, i2, oh, ab, gQ, oi, bi, zb, fi, zc, zd, oj, ze int32
	var zf, i3, ok, zg, ol, zh, om, zi, b0, on, zj, oo, op, zk, oq, or int32
	var cA, os, ot, ou, zl, i4, zm, zn, zo, zp, i5, i6, fj, i7, eb, zq int32
	var ov, zr, zs, fk, zt, ow, ox, zu, oy, dx, zv, zw, zx, oz, i8, zy int32
	var i9, oA, zz, gR, aW, d, b1, b2, zA, ec, oB, zB, zC, zD, ja, oC int32
	var oD, oE, ay, oF, zE, zF, zG, zH, ed, zI, fl, oG, zJ, ee, zK, zL int32
	var zM, jb, jc, jd, je, oH, oI, oJ, jf, oK, zN, jg, jh, ji, oL, oM int32
	var oN, jj, oO, zO, cB, oP, oQ, zP, fm, oR, oS, oT, jk, jl, oU, cC int32
	var fn, oV, zQ, zR, zS, gS, jm, zT, oW, gT, oX, oY, gU, oZ, az, gV int32
	var jn, bj, o0, zU, zV, gW, zW, o1, zX, zY, o2, o3, zZ, jo, o4, z0 int32
	var o5, z1, o6, o7, o8, o9, z2, a6, a7, z3, jp, jq, jr, pa, pb, pc int32
	var js, pd, z4, pe, pf, z5, jt, ju, z6, pg, ph, pi, jv, z7, gX, bI int32
	var U, bJ, gY, jw, pj, jx, z8, fo, gZ, g0, g1, pk, jy, pl, cD, fp int32
	var pm, z9, Aa, Ab, g2, pn, g3, Ac, po, g4, pp, jz, jA, pq, jB, g5 int32
	var ef, pr, jC, jD, jE, ps, pt, pu, jF, pv, pw, jG, Ad, Ae, px, jH int32
	var py, pz, pA, Af, pB, pC, pD, jI, pE, aA, bK, Ag, dy, pF, a8, eg int32
	var Ah, pG, Ai, g6, Aj, pH, Ak, Al, pI, pJ, Am, jJ, pK, An, pL, Ao int32
	var pM, pN, pO, Ap, pP, g7, Aq, pQ, pR, Ar, As, pS, pT, pU, pV, jK int32
	var jL, g8, jM, At, Au, Av, pW, pX, pY, Aw, pZ, Ax, fq, jN, Ay, Az int32
	var AA, jO, jP, jQ, aN, ao, aO, p0, p1, AB, AC, jR, p2, bL, a9, bM int32
	var aP, p3, ba, p4, AD, AE, g9, AF, AG, AH, p5, AI, jS, p6, AJ, p7 int32
	var AK, p8, p9, AL, eh, jT, qa, jU, aH, qb, bk, dz, AM, AN, ha, AO int32
	var AP, AQ, qc, AR, jV, qd, AS, qe, AT, qf, qg, AU, dA, AV, AW, AX int32
	var qh, qi, qj, qk, ql, AY, AZ, A0, qm, qn, qo, A1, A2, qp, qq, qr int32
	var qs, jW, jX, hb, jY, A3, A4, A5, qt, qu, qv, A6, qw, jZ, ei, qx int32
	var qy, qz, A7, ej, qA, ek, j0, b3, el, A8, j1, qB, qC, qD, j2, fr int32
	var j3, j4, A9, b4, cE, qE, qF, j5, j6, qG, qH, em, en, eo, j7, j8 int32
	var Ba, Bb, qI, qJ, ep, qK, ap, hc, qL, Bc, qM, bl, Bd, fs, Be, Bf int32
	var qN, Bg, Bh, j9, qO, Bi, qP, Bj, qQ, Bk, cF, Bl, Bm, qR, qS, qT int32
	var ka, qU, Bn, bm, hd, kb, bN, Bo, ft, Bp, Bq, qV, Br, qW, Bs, kc int32
	var qX, Bt, qY, Bu, qZ, Bv, cG, Bw, Bx, By, Bz, eq, BA, BB, BC, bn int32
	var q0, BD, er, q1, es, BE, q2, cH, cI, q3, q4, q5, BF, q6, BG, BH int32
	var BI, kd, q7, BJ, BK, he, q8, q9, BL, ra, hf, ke, kf, kg, kh, BM int32
	var BN, rb, BO, BP, bb, rc, ki, rd, kj, BQ, BR, re, aB, hg, rf, BS int32
	var rg, bo, BT, fu, BU, BV, rh, BW, BX, kk, ri, BY, rj, BZ, rk, B0 int32
	var cJ, B1, B2, rl, rm, rn, kl, ro, B3, bp, hh, km, bO, B4, fv, B5 int32
	var B6, rp, B7, rq, B8, kn, rr, B9, rs, Ca, rt, Cb, cK, Cc, Cd, Ce int32
	var Cf, et, Cg, Ch, Ci, aZ, ru, Cj, Ck, rv, cL, b5, rw, Cl, rx, Cm int32
	var ry, ko, fw, b6, rz, kp, kq, kr, rA, rB, rC, ks, rD, rE, bP, rF int32
	var hi, rG, rH, rI, rJ, Cn, rK, kt, rL, Co, rM, rN, rO, Cp, rP, fx int32
	var ku, bQ, rQ, kv, kw, kx, rR, rS, rT, ky, rU, rV, fy, Cq, hj, Cr int32
	var eu, Cs, Ct, rW, rX, Cu, rY, rZ, Cv, r0, Cw, r1, r2, r3, r4, r5 int32
	var Cx, ev, r6, Cy, Cz, r7, kz, CA, r8, aC, hk, r9, CB, sa, bq, CC int32
	var fz, CD, CE, sb, CF, CG, kA, sc, CH, sd, CI, se, CJ, cM, CK, CL int32
	var sf, sg, sh, kB, si, CM, br, hl, kC, bR, CN, fA, CO, CP, sj, CQ int32
	var sk, CR, kD, sl, CS, sm, CT, sn, CU, cN, CV, CW, CX, CY, ew, CZ int32
	var C0, C1, a0, so, C2, C3, sp, cO, cP, kE, C4, C5, C6, dB, kF, b7 int32
	var ex, C7, kG, sq, sr, ss, kH, fB, kI, kJ, C8, b8, cQ, st, su, kK int32
	var kL, sv, sw, ey, ez, eA, kM, sx, sy, C9, kN, sz, Da, sA, sB, sC int32
	var aD, hm, sD, Db, sE, bs, Dc, fC, Dd, De, sF, Df, Dg, kO, sG, Dh int32
	var sH, Di, sI, Dj, cR, Dk, Dl, sJ, sK, sL, kP, sM, Dm, bt, hn, kQ int32
	var bS, Dn, fD, Do, Dp, sN, Dq, sO, Dr, kR, sP, Ds, sQ, Dt, sR, Du int32
	var cS, Dv, Dw, Dx, Dy, eB, Dz, DA, DB, a1, sS, DC, DD, sT, cT, cU int32
	var eC, kS, kT, DE, sU, b9, kU, sV, kV, ho, sW, kW, DF, hp, hq, DG int32
	var eD, DH, DI, sX, DJ, eE, kX, DK, sY, DL, sZ, hr, s0, DM, kY, DN int32
	var s1, s2, s3, kZ, s4, s5, DO, s6, s7, s8, s9, ta, tb, eF, k0, ca int32
	var eG, DP, k1, tc, td, te, k2, fE, k3, k4, DQ, cb, cV, tf, tg, k5 int32
	var k6, th, ti, eH, eI, eJ, k7, DR, DS, DT, DU, tj, DV, k8, k9, la int32
	var lb, tk, tl, tm, lc, tn, eK, hs, DW, ht, to, DX, DY, ld, tp, cW int32
	var eL, DZ, le, tq, tr, ts, lf, fF, lg, lh, D0, cc, cX, tt, tu, li int32
	var lj, tv, eM, eN, eO, lk, dC, D1, ll, D2, hu, D3, tw, D4, tx, D5 int32
	var lm, ty, D6, tz, D7, dD, ln, D8, tA, tB, tC, lo, hv, hw, eP, tD int32
	var tE, eQ, tF, aq, hx, tG, D9, tH, bu, Ea, fG, Eb, Ec, tI, Ed, Ee int32
	var lp, tJ, Ef, tK, Eg, tL, Eh, cY, Ei, Ej, tM, tN, tO, lq, tP, Ek int32
	var bv, hy, lr, bT, El, fH, Em, En, tQ, Eo, tR, Ep, ls, tS, Eq, tT int32
	var Er, tU, Es, cZ, Et, Eu, Ev, Ew, eR, Ex, Ey, Ez, bw, tV, EA, eS int32
	var tW, eT, EB, tX, c0, c1, lt, hz, lu, lv, lw, tY, tZ, t0, lx, t1 int32
	var ly, lz, fI, EC, lA, ED, t2, t3, t4, t5, lB, t6, t7, t8, EE, lC int32
	var EF, t9, ua, eU, ub, uc, eV, ud, ar, hA, ue, EG, uf, bx, EH, fJ int32
	var EI, EJ, ug, EK, EL, lD, uh, EM, ui, EN, uj, EO, c2, EP, EQ, uk int32
	var ul, um, lE, un, ER, by, hB, lF, bU, ES, fK, ET, EU, uo, EV, up int32
	var EW, lG, uq, EX, ur, EY, us, EZ, c3, E0, E1, E2, E3, eW, E4, E5 int32
	var E6, bz, ut, E7, eX, uu, eY, E8, uv, c4, c5, lH, uw, hC, ux, E9 int32
	var uy, uz, uA, uB, Fa, dE, fL, lI, uC, uD, Fb, Fc, Fd, lJ, lK, lL int32
	var uE, uF, uG, lM, uH, uI, Fe, Ff, hD, uJ, lN, Fg, lO, uK, Fh, Fi int32
	var hE, Fj, Fk, uL, Fl, Fm, Fn, uM, Fo, Fp, Fq, Fr, uN, uO, hF, Fs int32
	var Ft, Fu, Fv, Fw, Fx, Fy, Fz, FA, uP, FB, uQ, FC, FD, FE, FF, hG int32
	var eZ, fM, lP, uR, FG, uS, e0, FH, FI, uT, lQ, FJ, FK, FL, lR, FM int32
	var lS, lT, FN, FO, FP, aT, lU, FQ, FR, FS, FT, FU, uU, FV, FW, hH int32
	var fN, hI, FX, uV, uW, uX, uY, uZ, Z, bA, aa, aE, FY, u0, lV, e1 int32
	var u1, FZ, F0, F1, F2, F3, F4, F5, F6, F7, F8, F9, Ga, Gb, Gc, Gd int32
	var Ge, Gf, u2, u3, Gg, Gh, Gi, Gj, aI, aJ, aK, Gk, lW, u4, u5, u6 int32
	var u7, u8, Gl, u9, Gm, lX, Gn, Go, va, Gp, dF, hJ, hK, vb, lY, lZ int32
	var e2, Gq, hL, hM, hN, hO, l6, vc, vd, fO, Gr, fP, ve, vf, fQ, fR int32
	var fS, fT, fU, fV, fW, c6, c7, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, vg, hP int32
	var hQ, l7, hR, hS, bV, di, l8, vh, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, vi, vj, h3, h4, dG, Gs, Gt, Gu, vk, l9, Gv, ga, vl, vm int32
	var ma, cd, ce, cf, cg, bW, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, A, E, B, C, z, D, F, G, H, I, J, K, L, N int32
	var O, P, Q, Gw, Gx, mb, dH, vn, dI, dJ, e, as, vo, vp, vq, vr int32
	var vs, e3, vt, vu, vv, vw, vx, mc, Gy, Gz, GA, md, GB, GC, vy, vz int32
	var vA, vB, me, GD, ct, bc, aQ, h5, vC, vD, vE, vF, GE, GF, GG, vG int32
	var bB, bC, vH, GH, gb, GI, GJ, dK, GK, GL, GM, GN, vI, h6, vJ, GO int32
	var GP, mf, GQ, vK, GR, GS, i, GT, vL, GU, gc, GV, GW, GX, vM, h7 int32
	var vN, aX, GY, vO, gd, ge, mg, mh, vP, dL, vQ, vR, mi, gf, gg, mj int32
	var mk, ml, vS, vT, vU, mm, vV, h8, GZ, vW, h9, vX, G1, vY, G2, vZ int32
	var G3, v0, G4, G5, G6, G7, ia, G8, G9, Ha, Hb, Hc, Hd, He, Hf, v1 int32
	var Hg, v2, v3, v4, Hh, Hi, ib, Hj, v5, v6, e4, e5, an, gh, v7, Hk int32
	var Hl, Hm, Hn, v8, Ho, v9, wa, Hp, wb, Hq, e6, gi, Hr, ic, wc, Hs int32
	var Ht, Hu, e7, mn, mo, mp, mq, wd, Hv, we, wf, wg, wh, ac, bX, Hw int32
	var Hx, Hy, Hz, HA, wi, wj, wk, HB, HC, id, HD, wl, HE, wm, HF, wn int32
	var HG, wo, gj, HH, ie, wp, HI, mr, wq, ms, mt, mu, wr, ws, HJ, HK int32
	var wt, gk, wu, HL, bY, wv, ww, ig, wx, ih, ad, bd, wy, wz, wA, ii int32
	var wB, mv, HM, HN, ij, wC, wD, wE, HO, wF, HP, HQ, HR, HS, mw, wG int32
	var wH, HT, wI, mx, HU, HV, dM, wJ, wK, HW, wL, wM, HX, wN, HY, HZ int32
	var H0, H1, H2, wO, dN, H3, ik, wP, H4, H5, gl, ae, gm, H6, gn, wQ int32
	var H7, be, il, H8, wR, H9, Ia, wS, wT, Ib, Ic, Id, Ie, If, Ig, Ih int32
	var wU, Ii, Ij, Ik, Il, wV, Im, In, wW, Io, a2, wX, my, im, wY, Ip int32
	var in, Iq, io, wZ, Ir, gp, w0, ip, mz, w1, Is, w2, w3, w4, cu, w5 int32
	var w6, w7, mA, mB, mC, It, Iu, w8, Iv, e8, gq, aY, dj, mD, gr, w9 int32
	var Iw, Ix, xa, xb, Iy, Iz, IA, IB, iq, IC, ID, mE, mF, mG, mH, dO int32
	var cv, dP, mI, mJ, xc, IE, dQ, xd, dR, xe, xf, IF, IG, xg, xh, IH int32
	var II, IJ, cw, mK, IK, xi, dk, mL, xj, xk, IL, IM, mM, xl, xm, IN int32
	var IO, xn, dl, dS, bf, mN, ir, xo, av, xp, IP, xq, IQ, is, IR, xr int32
	var IS, xs, IT, IU, mO, mP, mQ, gs, mR, xt, xu, IV, gt, gu, xv, mS int32
	var IW, xw, mT, xx, xy, e9, xz, IX, mU, IY, mV, xA, xB, dm, dT, dU int32
	var dV, dn, dW, dX, IZ, it, mW, xC, xD, mX, mY, mZ, m0, m1, m2, m3 int32
	var m4, xE, xF, xG, xH, xI, I0, xJ, xK, bD, gv, cx, xL, I1, I2, I3 int32
	var I4, I5, I6, I7, I8, xM, I9, Ja, Jb, dY, dZ, xN, xO, xP, xQ, xR int32
	var xS int32
	var xT, iu, Jc, Jd int64
	_, _, _, _, _ = yY, Cu, FY, GM, IR
	W = 0
	xU = m.G0
	g = xU - 17696
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2]))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = W
	if base.B2i32(l3 == W)|base.B2i32(l4 == W) != 0 {
		dY = g
		dZ = W
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 100
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = m5
	if l0 == m5 {
		goto dq
	}
	V = l0
dr:
	if l2&402653184 == 0 {
		goto ds
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 117
	dY = g
	dZ = W
C:
	m.G0 = dY + 17696
	m.StepsLeft = c
	return dZ
aq:
	xL = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4])))
	if xL != bD+12304 {
		goto du
	}
dv:
	I4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	if 21 <= uint32(I4) {
		goto dw
	}
bm:
	xM = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[6])))
	if xM == bD+16400 {
		dY = bD
		dZ = gv
		goto C
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	Ja = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	m.StepsLeft = c - 1
	m.T0[Ja].(func(*base.Module, int32, int32))(m, xM, I9)
	a = m.M
	c = m.StepsLeft
	Jb = m.ExcPending
	if Jb != 0 {
		goto g
	}
	dY = bD
	dZ = gv
	goto C
bn:
	bD = xJ
	gv = 0
	cx = xK
	goto aq
bo:
	*(*int32)(unsafe.Add(a, uint32(xE))) = xF
	m.StepsLeft = c - 1
	Fn12132(m, xH)
	a = m.M
	c = m.StepsLeft
	I0 = m.ExcPending
	if I0 != 0 {
		goto g
	}
	xJ = xG
	xK = xI
	goto bn
aJ:
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m2 - mX
	xE = mY
	xF = m0
	xG = m1
	xH = m3
	xI = m4
	goto bo
bp:
	mX = V
	mY = l3
	mZ = l4
	m0 = xC
	m1 = g
	m2 = xD
	m3 = 0
	m4 = aw
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = it
	xC = it
	xD = mW
	goto bp
M:
	gC = V + d2
	iF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	gD = iF & 524288
	if gD == 0 {
		du = iF
		goto bq
	}
	if l2&4096 != 0 {
		goto dx
	}
	if l2&1073741824 != 0 {
		du = iF
		goto bq
	}
	iG = bE
	af = V
dy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if iG == 0 {
		goto dz
	}
	gE = iG - 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if 0 <= bg {
		gI = gE
		gJ = af
		goto ar
	}
	if uint32(bg) <= 4294967231 {
		goto dA
	}
	if 4294967294 <= uint32(bg) {
		goto dB
	}
	nj = bg & 255
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(nj&63)+uint32(_consts[8]))))
	if uint32(gE) < uint32(d5) {
		goto dC
	}
dD:
	gF = af + 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if dt&192 != 128 {
		goto dE
	}
	iH = gE - d5
	switch d5 - 1 {
	case 0:
		goto dF
	case 1:
		goto dG
	case 2:
		goto dH
	case 3:
		goto dI
	case 4:
		goto dJ
	default:
	}
	if uint32(d5) < 4 {
		goto br
	}
	iK = gF
	iL = -14
bs:
	*(*int32)(unsafe.Add(a, uint32(l4))) = iK - (V + d5)
	ah = iL
c:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = ah
	if ah != 0 {
		xE = l3
		xF = ah
		xG = g
		xH = 0
		xI = aw
		goto bo
	}
	yi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	du = yi
bq:
	nm = 133120
	if du&nm == nm {
		goto dK
	}
	if d4 == 0 {
		goto dL
	}
	gK = d4
dM:
	if d3 == 0 {
		goto dN
	}
	ff = d3
dO:
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = nn
	switch ff - 1 {
	case 0:
		goto dP
	case 1:
		goto dQ
	case 2:
		goto dR
	case 3:
		goto dS
	case 4:
		goto dT
	case 5:
		goto dU
	default:
	}
	no = 156
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = no
	mX = V
	mY = l3
	mZ = l4
	m0 = no
	m1 = g
	m2 = gC
	m3 = nn
	m4 = aw
	goto aJ
dV:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 116
	dY = g
	dZ = W
	goto C
dq:
	if l1 != 0 {
		goto dV
	}
	V = 9059171
	goto dr
dW:
	m7 = l2 & 33554432
	iv = 0
	if base.B2i32(m7 == iv)|base.B2i32(m6&8051|l2&24575731 == iv) == iv {
		goto dX
	}
	if l1 == -1 {
		goto dY
	}
	bE = l1
dZ:
	xW = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if uint32(xW) < uint32(bE) {
		goto d0
	}
	gx = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = uint16(gx)
	xT = 0
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))) = xT
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = gx
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = xT
	gy = int32(uint32(l2)>>7)&524288 | l2
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))) = gy
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = gx
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = gx
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = V + bE
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = aw
	xX = *(*int32)(unsafe.Add(a, uint32(aw)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = xX
	m8 = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if m8 != 0 {
		goto d1
	}
	cy = 10958352
d2:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = cy
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = cy + 832
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))) = cy + 512
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = cy + 256
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6]))) = g + 16400
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = iw
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = 20
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = iw
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = uint16(iw)
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = V
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = 25769803776000
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = g + 12064
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = g + 12304
	m9 = g - -64
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = m9
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = m9
	gz = 44
d3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if gz != 84 {
		goto d4
	}
	if m7 != 0 {
		goto d5
	}
	iy = -1
	aL = W
	fa = iy
	fb = iy
	bF = W
	fc = iy
	fd = W
	fe = W
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bE-aL) < 2 {
		d2 = aL
		dp = fa
		dq = fb
		dr = bF
		ds = fc
		d3 = fd
		d4 = fe
		goto M
	}
	iz = V + aL
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(iz))))
	if xY != 40 {
		d2 = aL
		dp = fa
		dq = fb
		dr = bF
		ds = fc
		d3 = fd
		d4 = fe
		goto M
	}
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(iz+1))))
	if xZ != 42 {
		d2 = aL
		dp = fa
		dq = fb
		dr = bF
		ds = fc
		d3 = fd
		d4 = fe
		goto M
	}
	gA = 0
	bZ = 11083504
d6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if gA == 21 {
		d2 = aL
		dp = fa
		dq = fb
		dr = bF
		ds = fc
		d3 = fd
		d4 = fe
		goto M
	}
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+4))))
	if uint32(bE-2-aL) < uint32(iA) {
		goto bt
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	iB = iz + 2
	iC = x0
	iD = iA
d7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if iD == 0 {
		goto d8
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(iC))))
	if na != nb {
		goto d9
	}
	iE = 1
	iB = iB + iE
	iC = iC + iE
	iD = iD - iE
	goto d7
ds:
	if l5 != 0 {
		goto ea
	}
	aw = 10959440
eb:
	m6 = *(*int32)(unsafe.Add(a, uint32(aw)+40))
	if uint32(m6) < 8192 {
		goto dW
	}
	goto dt
ea:
	aw = l5
	goto eb
dX:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 192
	dY = g
	dZ = W
	goto C
dY:
	gw = 0
ec:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	xV = int32(*(*uint8)(unsafe.Add(a, uint32(V+gw))))
	if xV == 0 {
		bE = gw
		goto dZ
	}
	gw = gw + 1
	goto ec
d0:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 188
	dY = g
	dZ = W
	goto C
d1:
	cy = m8
	goto d2
d4:
	*(*int32)(unsafe.Add(a, uint32(g+17444+gz))) = -1
	gz = gz + 4
	goto d3
d5:
	ix = -1
	d2 = W
	dp = ix
	dq = ix
	dr = W
	ds = ix
	d3 = W
	d4 = W
	goto M
bt:
	gA = gA + 1
	bZ = bZ + 12
	goto d6
bu:
	if nd != 0 {
		goto bt
	}
	ne = iA + aL
	d0 = ne + 2
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+6))))
	switch x1 {
	case 0:
		goto ed
	case 1:
		goto ee
	case 2:
		goto ef
	case 3:
		goto eg
	case 4, 5, 6:
		goto eh
	default:
		aL = d0
		goto k
	}
ei:
	nd = nc
	goto bu
d8:
	nd = 0
	goto bu
d9:
	if uint32(nb) < uint32(na) {
		goto ej
	}
	nc = -1
ek:
	goto ei
ej:
	nc = 1
	goto ek
eh:
	nf = V + d0
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(nf))))
	if uint32((ng-48)&255) <= 9 {
		goto el
	}
	it = 160
	mW = nf
	goto aK
eg:
	x6 = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	aL = d0
	bF = bF | 16384
	fe = x6
	goto k
ef:
	x5 = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	aL = d0
	bF = bF | 32768
	fd = x5
	goto k
ee:
	x4 = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	aL = d0
	bF = x4 | bF
	goto k
ed:
	x2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	x3 = *(*int32)(unsafe.Add(a, uint32(bZ+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7]))) = x2 | x3
	aL = d0
	goto k
em:
	switch gA - 9 {
	case 0:
		goto en
	case 1:
		goto eo
	default:
	}
	aL = do
	fc = d1
	goto k
bv:
	ni = 160
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3]))) = ni
	xC = ni
	xD = V + do
	goto bp
ep:
	if gB == 41 {
		goto em
	}
	goto bv
el:
	nh = ng
	d1 = 0
	do = ne + 3
eq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gB = nh & 255
	if uint32(gB) < 48 {
		goto ep
	}
	if base.B2i32(57 < uint32(gB))|base.B2i32(429496728 < uint32(d1)) != 0 {
		goto bv
	}
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(V+do))))
	nh = x7
	d1 = d1*10 + gB - 48
	do = do + 1
	goto eq
eo:
	aL = do
	fb = d1
	goto k
en:
	aL = do
	fa = d1
	goto k
dx:
	it = 174
	mW = gC
	goto aK
bw:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af - V
	ah = -10
	goto c
er:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af - V
	ah = -9
	goto c
aL:
	goto er
dz:
	ah = 0
	goto c
ar:
	iG = gI
	af = gJ + 1
	goto dy
dA:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af - V
	ah = -22
	goto c
dB:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af - V
	ah = -23
	goto c
br:
	gI = iH
	gJ = gF
	goto ar
es:
	gI = iH
	gJ = gG
	goto ar
et:
	gI = iH
	gJ = gH
	goto ar
eu:
	ah = -3 - nk&255
	goto c
dC:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af - V
	nk = d5 + (gE ^ -1)
	if uint32(nk&255) < 5 {
		goto eu
	}
	goto dD
dE:
	*(*int32)(unsafe.Add(a, uint32(l4))) = gF + (V ^ -1)
	ah = -8
	goto c
dJ:
	ye = int32(*(*int8)(unsafe.Add(a, uint32(af)+2)))
	if -64 <= ye {
		goto aL
	}
	yf = int32(*(*int8)(unsafe.Add(a, uint32(af)+3)))
	if -64 <= yf {
		goto bw
	}
	yg = int32(*(*int8)(unsafe.Add(a, uint32(af)+4)))
	if -64 <= yg {
		goto ev
	}
	iJ = af + 5
	yh = int32(*(*int8)(unsafe.Add(a, uint32(af)+5)))
	if -64 <= yh {
		goto ew
	}
	if dt&60|base.B2i32(bg != -4) != 0 {
		iK = iJ
		iL = -14
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = iJ - V - 5
	ah = -21
	goto c
dI:
	yb = int32(*(*int8)(unsafe.Add(a, uint32(af)+2)))
	if -64 <= yb {
		goto aL
	}
	yc = int32(*(*int8)(unsafe.Add(a, uint32(af)+3)))
	if -64 <= yc {
		goto bw
	}
	iI = af + 4
	yd = int32(*(*int8)(unsafe.Add(a, uint32(af)+4)))
	if -64 <= yd {
		goto ex
	}
	if dt&56|base.B2i32(bg != -8) != 0 {
		iK = iI
		iL = -13
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = iI - V - 4
	ah = -20
	goto c
dH:
	x9 = int32(*(*int8)(unsafe.Add(a, uint32(af)+2)))
	if -64 <= x9 {
		goto aL
	}
	gH = af + 3
	ya = int32(*(*int8)(unsafe.Add(a, uint32(af)+3)))
	if -64 <= ya {
		goto ey
	}
	if dt&48|base.B2i32(bg != -16) == 0 {
		goto ez
	}
	nl = -12
	if (base.B2i32(bg != nl)|base.B2i32(uint32(dt) < 144))&base.B2i32(uint32(bg) <= uint32(nl)) != 0 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = gH - V - 3
	ah = -15
	goto c
dG:
	gG = af + 2
	x8 = int32(*(*int8)(unsafe.Add(a, uint32(af)+2)))
	if -64 <= x8 {
		goto eA
	}
	if dt&32|base.B2i32(bg != -32) == 0 {
		goto eB
	}
	if base.B2i32(bg != -19)|base.B2i32(uint32(dt) < 160) != 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = gG - V - 2
	ah = -16
	goto c
dF:
	if nj&62 != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = gF + (V ^ -1)
	ah = -17
	goto c
eA:
	*(*int32)(unsafe.Add(a, uint32(l4))) = gG - V - 2
	ah = -9
	goto c
eB:
	*(*int32)(unsafe.Add(a, uint32(l4))) = gG - V - 2
	ah = -18
	goto c
ey:
	*(*int32)(unsafe.Add(a, uint32(l4))) = gH - V - 3
	ah = -10
	goto c
ez:
	*(*int32)(unsafe.Add(a, uint32(l4))) = gH - V - 3
	ah = -19
	goto c
ex:
	*(*int32)(unsafe.Add(a, uint32(l4))) = iI - V - 4
	ah = -11
	goto c
ev:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af - V
	ah = -11
	goto c
ew:
	*(*int32)(unsafe.Add(a, uint32(l4))) = iJ - V - 5
	ah = -12
	goto c
dK:
	it = 175
	mW = gC
	goto aK
dL:
	yj = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+32)))
	gK = yj
	goto dM
dN:
	yk = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+34)))
	ff = yk
	goto dO
D:
	np = bE - d2
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+40)))
	if yp&12 != 0 {
		goto eC
	}
	iM = np
eD:
	nq = 5
	if l2&4 != 0 {
		goto eE
	}
	gL = iM
eF:
	if uint32(gL) <= 1023 {
		goto eG
	}
	yr = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ys = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.StepsLeft = c - 1
	iN = m.T0[ys].(func(*base.Module, int32, int32) int32)(m, gL<<2+4, yr)
	a = m.M
	c = m.StepsLeft
	yt = m.ExcPending
	if yt != 0 {
		goto g
	}
	if iN == 0 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = iN
	yu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	d6 = iN
	d7 = yu
eI:
	nr = 4
	gM = d6 + gL<<2 + nr
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = gM
	*(*int32)(unsafe.Add(a, uint32(g))) = gC
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))) = ns
	yv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	gN = *(*int32)(unsafe.Add(a, uint32(yv)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = ns
	nt = d7 & nr
	iO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	if gN&8 != 0 {
		goto eJ
	}
	if gN&4 == 0 {
		iP = d6
		goto eK
	}
	nu = -2145910779
eL:
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = -2145779712
	*(*int32)(unsafe.Add(a, uint32(d6))) = nu
	iP = d6 + 8
eK:
	iQ = d7 & 524288
	iR = int32(uint32(nt) >> 2)
	if d7&33554432 != 0 {
		goto eM
	}
	nH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	yK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	j = V
	k = bE
	l = l3
	n = l4
	b = g
	R = iP
	f = iO
	T = int32(uint32(d7)>>17)&128 | d7
	bG = W
	aj = W
	S = W
	ag = 0
	Y = gN
	X = W
	a4 = W
	o = aw
	bH = W
	aF = W
	d9 = iQ
	p = dp
	q = dq
	cz = int32(uint32(iQ) >> 19)
	r = dr
	ak = W
	s = ds
	t = ff
	u = gD
	v = cy
	w = gK
	x = du
	iV = iR
	aG = W
	nI = gM
	iW = nH + yK - nH&15
	nJ = iO - 1
	al = W
	aR = W
	aU = W
	h = W
	y = gy
	yL = g + 17488
	yM = g + 17588
	aV = W
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(am) < uint32(f) {
		goto eN
	}
	if ak == 0 {
		hP = j
		hQ = k
		l7 = am
		hR = l
		hS = n
		bV = b
		di = R
		l8 = Y
		vh = X
		hT = o
		hU = p
		hV = q
		hW = r
		hX = s
		hY = t
		hZ = u
		h0 = v
		h1 = w
		h2 = x
		vi = iV
		vj = nI
		h3 = h
		h4 = y
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 160
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
a:
	Gw = *(*int32)(unsafe.Add(a, uint32(z)))
	Gx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12]))) = Gw - Gx
	mb = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3]))) = mb
	if mb != 0 {
		dm = A
		dT = B
		dU = C
		dV = mb
		dn = z
		dW = 0
		dX = D
		goto o
	}
	dH = A
	vn = E
	dI = B
	dJ = C
	e = z
	as = D
	vo = F
	vp = G
	vq = H
	vr = I
	vs = J
	e3 = K
	vt = L
	vu = N
	vv = O
	vw = P
	vx = Q
eO:
	if vw != 0 {
		goto eP
	}
eQ:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = vn
	GI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = GI
	GJ = 135
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(GJ)
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = e - -64
	dK = 0
	GK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	GL = *(*int32)(unsafe.Add(a, uint32(as)+40))
	m.StepsLeft = c - 1
	GM = Fn12143(m, GK, GL, e+17692, e+17688, e+17436, dK, e+17676, e+17684, e+17672, e+17680, dK, dK, e+17444, e+17440)
	a = m.M
	c = m.StepsLeft
	GN = m.ExcPending
	if GN != 0 {
		goto g
	}
	vI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	if vI != 0 {
		dm = dH
		dT = dI
		dU = dJ
		dV = vI
		dn = e
		dW = dK
		dX = as
		goto o
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	if 65537 <= uint32(h6) {
		goto eR
	}
	GO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	GP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	mf = h6 + GO*GP + 112
	GQ = *(*int32)(unsafe.Add(a, uint32(as)+28))
	if uint32(GQ) < uint32(mf) {
		goto eS
	}
	GR = *(*int32)(unsafe.Add(a, uint32(as)+8))
	GS = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = c - 1
	i = m.T0[GS].(func(*base.Module, int32, int32) int32)(m, mf, GR)
	a = m.M
	c = m.StepsLeft
	GT = m.ExcPending
	if GT != 0 {
		goto g
	}
	if i == 0 {
		goto eT
	}
	iu = 0
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = iu
	Jc = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(i))) = Jc
	GU = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = GU
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = vt
	gc = 0
	base.MemoryFill(m, i+16, gc, int32(36))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = vx
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 1346589253
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = mf
	GV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(as)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = GW
	GX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = iu
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = vr
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = vp
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = vo
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = GX | vq | 1
	*(*int64)(unsafe.Add(a, uint32(i)+100)) = iu
	*(*uint16)(unsafe.Add(a, uint32(i)+98)) = uint16(vs)
	*(*uint16)(unsafe.Add(a, uint32(i)+96)) = uint16(vu)
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+108)) = uint16(vM)
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+110)) = uint16(h7)
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = gc
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = gc
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = iu
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = gc
	vN = i + 112
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = vN
	aX = vN + vM*h7
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = aX
	if h7 == gc {
		goto by
	}
	GY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	vO = h7
	gd = GY
	ge = 0
eU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(vO&65535) <= uint32(ge) {
		goto by
	}
	mg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	vP = ge * mh
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(gd)+8)))
	vQ = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	vR = *(*int32)(unsafe.Add(a, uint32(gd)))
	mi = ge
	gf = 0
eV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if mi == 0 {
		goto eW
	}
	gg = gf + mg
	mj = 0
	if dL == mj {
		h8 = mj
		goto bz
	}
	mk = vR
	ml = gg + 2
	vS = dL
eX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(mk))))
	vU = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	if vT == vU {
		goto eY
	}
	h8 = vT - vU
bz:
	if h8 == 0 {
		goto eZ
	}
	if 0 <= h8 {
		goto bA
	}
e0:
	vW = vP - gf
	if vW == 0 {
		h9 = gg
		goto bB
	}
	base.MemoryCopy(m, gg+mh, gg, vW)
	h9 = gg
bB:
	vX = 8
	G1 = vQ<<(uint(vX)%32) | int32(uint32(vQ&65280)>>(uint(vX)%32))
	*(*uint16)(unsafe.Add(a, uint32(h9))) = uint16(G1)
	vY = h9 + 2
	if dL != 0 {
		goto e1
	}
e2:
	G2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
	vZ = G2 - dL - 2
	if vZ != 0 {
		goto e3
	}
e4:
	G3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
	vO = G3
	gd = gd + 12
	ge = ge + 1
	goto eU
dP:
	yo = 13
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))) = uint8(yo)
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = 1
	goto D
dT:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = 2
	goto D
dS:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = 1
	goto D
dR:
	yn = 2573
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))) = uint16(yn)
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = 2
	goto D
dU:
	ym = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))) = uint8(ym)
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = 1
	goto D
dQ:
	yl = 10
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[40]))) = uint8(yl)
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = 1
	goto D
o:
	IZ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[12])))
	mX = dm
	mY = dT
	mZ = dU
	m0 = dV
	m1 = dn
	m2 = dm + IZ
	m3 = dW
	m4 = dX
	goto aJ
i:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[34]))) = 114
	A = cd
	E = ce
	B = cf
	C = cg
	z = bW
	D = ch
	F = ci
	G = cj
	H = ck
	I = cl
	J = cm
	K = cn
	L = co
	N = cp
	O = cq
	P = cr
	Q = cs
	goto a
bx:
	dG = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[33])))
	if dG != 0 {
		goto e5
	}
e6:
	if vi == 0 {
		goto e7
	}
	if base.B2i32(dG == 0)|base.B2i32(dG != di-16) != 0 {
		goto bC
	}
	Gu = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	if Gu != 255 {
		goto bC
	}
	vk = di
	l9 = dG
e8:
	Gv = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(l9)+4)) = l7 - Gv
	ga = vk
	vl = l9
e9:
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[33]))) = vl
	if l8&8 != 0 {
		goto fa
	}
	if l8&4 == 0 {
		ma = ga
		goto fb
	}
	vm = -2145910779
fc:
	*(*int32)(unsafe.Add(a, uint32(ga)+4)) = vm
	*(*int32)(unsafe.Add(a, uint32(ga))) = -2145845248
	ma = ga + 8
fb:
	if uint32(vj) <= uint32(ma) {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(ma))) = -2147483648
	if vh&65535 != 0 {
		cd = hP
		ce = hQ
		cf = hR
		cg = hS
		bW = bV
		ch = hT
		ci = hU
		cj = hV
		ck = hW
		cl = hX
		cm = hY
		cn = hZ
		co = h0
		cp = h1
		cq = h2
		cr = h3
		cs = h4
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[3]))) = 0
	dH = hP
	vn = hQ
	dI = hR
	dJ = hS
	e = bV
	as = hT
	vo = hU
	vp = hV
	vq = hW
	vr = hX
	vs = hY
	e3 = hZ
	vt = h0
	vu = h1
	vv = h2
	vw = h3
	vx = h4
	goto eO
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 128
	*(*int32)(unsafe.Add(a, uint32(b))) = ec - 1
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
eH:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 121
	xJ = g
	xK = aw
	goto bn
eC:
	iM = np + 4
	goto eD
eE:
	gL = iM*nq + nq
	goto eF
eG:
	yq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	d6 = yq
	d7 = du
	goto eI
g:
	m.StepsLeft = c
	return 0
eJ:
	nu = -2146893824
	goto eL
eM:
	bh = iP
fe:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(iO) <= uint32(at) {
		hP = V
		hQ = bE
		l7 = at
		hR = l3
		hS = l4
		bV = g
		di = bh
		l8 = gN
		vh = W
		hT = aw
		hU = dp
		hV = dq
		hW = dr
		hX = ds
		hY = ff
		hZ = gD
		h0 = cy
		h1 = gK
		h2 = du
		vi = iR
		vj = gM
		h3 = W
		h4 = gy
		goto bx
	}
	if uint32(gM) <= uint32(bh) {
		goto ff
	}
	nv = at + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = nv
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))) = a3
	nw = 0
	if base.B2i32(iQ == nw)|base.B2i32(uint32(a3) < 192) == nw {
		goto fg
	}
	nC = a3
fh:
	if nt != 0 {
		goto fi
	}
	nG = nC
	iU = bh
fj:
	*(*int32)(unsafe.Add(a, uint32(iU))) = nG
	bh = iU + 4
	goto fe
ff:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = 163
	A = V
	E = bE
	B = l3
	C = l4
	z = g
	D = aw
	F = dp
	G = dq
	H = dr
	I = ds
	J = ff
	K = gD
	L = cy
	N = gK
	O = du
	P = W
	Q = gy
	goto a
fg:
	if a3&32 == 0 {
		goto fk
	}
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(nv))))
	gO = yx & 63
	if a3&16 == 0 {
		goto fl
	}
	if a3&8 == 0 {
		goto fm
	}
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	iS = 63
	ny = yB & iS
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(at)+3)))
	nz = yC & iS
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(at)+2)))
	nA = yD & iS
	if a3&4 == 0 {
		goto fn
	}
	nB = 6
	*(*int32)(unsafe.Add(a, uint32(g))) = at + nB
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(at)+5)))
	d8 = yE&63 | (a3<<30&1073741824 | gO<<24 | nA<<18 | nz<<12 | ny<<(uint(nB)%32))
as:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))) = d8
	nC = d8
	goto fh
fk:
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 2
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	d8 = a3<<6&1984 | yw&63
	goto as
fl:
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(at)+2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 3
	d8 = yy&63 | (a3<<12&61440 | gO<<6)
	goto as
fm:
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(at)+3)))
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(at)+2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 4
	nx = 63
	d8 = yz&nx | (a3<<18&1835008 | gO<<12 | yA&nx<<6)
	goto as
fn:
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 5
	d8 = a3<<24&50331648 | gO<<18 | nA<<12 | nz<<6 | ny
	goto as
fi:
	dv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	if dv != 0 {
		goto fo
	}
fp:
	if iR == 0 {
		goto fq
	}
	if base.B2i32(dv == 0)|base.B2i32(dv != bh-16) != 0 {
		goto bD
	}
	yH = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if yH != 255 {
		goto bD
	}
	nD = bh
	iT = dv
fr:
	yI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = at - yI
	nE = nD
	nF = iT
fs:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))) = nF
	yJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	nG = yJ
	iU = nE
	goto fj
fo:
	yF = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	yG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(dv)+8)) = at - (yF + yG)
	goto fp
fq:
	nE = bh
	nF = 0
	goto fs
bD:
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(bh))) = -2147090432
	nD = bh + 16
	iT = bh
	goto fr
F:
	if T&128 != 0 {
		goto ft
	}
	switch aS - 40 {
	case 0:
		goto bE
	case 1:
		goto p
	case 2, 3:
		aW = au
		d = R
		b1 = ax
		b2 = aF
		goto aM
	default:
	}
	if aS == 63 {
		gR = aF
		goto at
	}
	if aS != 123 {
		goto p
	}
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aM
	ox = 0
	m.StepsLeft = c - 1
	zu = Fn12134(m, b+17644, f, ox, ox, b+17680)
	a = m.M
	c = m.StepsLeft
	if zu != 0 {
		gR = aF
		goto at
	}
p:
	oy = aF - 1
	if 0 < aF {
		goto fv
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if dx != 0 {
		goto fw
	}
fx:
	if iV == 0 {
		goto fy
	}
	if base.B2i32(dx == 0)|base.B2i32(dx != R-16) != 0 {
		goto bF
	}
	zx = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	if zx != 255 {
		goto bF
	}
	oz = R
	i8 = dx
fz:
	zy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(i8)+4)) = am - zy
	i9 = oz
	oA = i8
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = oA
	zz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	aW = zz
	d = i9
	b1 = i9
	b2 = oy
aM:
	zA = base.B2i32(a4 <= 0)
	if a4 <= 0 {
		goto q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(aW != 40)|base.B2i32(f-ec < 3) != 0 {
		goto E
	}
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if oB != 63 {
		goto fB
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+1)))
	switch ja - 60 {
	case 0:
		goto fC
	case 1:
		goto q
	default:
	}
	if ja == 33 {
		goto q
	}
	if ja != 67 {
		goto E
	}
	if a4 == 2 {
		goto q
	}
	goto E
bG:
	R = R + 4
	aj = 0
	ag = ax
	ak = 1
	al = ai
	goto b
bH:
	of = 0
	R = oe
	aj = of
	ag = ax
	ak = n7
	aG = of
	al = ai
	goto b
eN:
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = nK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = nK
	if uint32(nI) <= uint32(R) {
		goto fD
	}
	fg = X & 65535
	yN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	yO = *(*int32)(unsafe.Add(a, uint32(yN)+36))
	if uint32(yO) < uint32(fg) {
		goto fE
	}
	iX = am + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = iX
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a5
	nL = 0
	if base.B2i32(d9 == nL)|base.B2i32(uint32(a5) < 192) == nL {
		goto fF
	}
	au = a5
	aM = iX
fG:
	yY = base.B2i32(R == ag)
	if R == ag {
		goto fH
	}
	ax = R
fI:
	if R == ag {
		goto fJ
	}
	ai = ag
fK:
	if aj != 0 {
		goto fL
	}
	if ak == 0 {
		goto aN
	}
	n4 = 4194432
	if T&n4 != n4 {
		goto bI
	}
	if 256 <= uint32(au) {
		goto fM
	}
	n6 = 35
	if au == n6 {
		aS = n6
		goto F
	}
	if au == 133 {
		goto aN
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	y6 = int32(*(*uint8)(unsafe.Add(a, uint32(y5+au))))
	if y6&1 != 0 {
		goto aN
	}
bI:
	if au != 41 {
		goto fN
	}
	if aV-aM <= -257 {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = (R-aR)>>2 - 1
	n7 = 0
	if aG == n7 {
		oe = R
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG
	oe = R + 4
	goto bH
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 163
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 119
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
fF:
	if a5&32 == 0 {
		goto fP
	}
	yQ = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	gP = yQ & 63
	if a5&16 == 0 {
		goto fQ
	}
	if a5&8 == 0 {
		goto fR
	}
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	iY = 63
	nQ = yU & iY
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(am)+3)))
	nR = yV & iY
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	nS = yW & iY
	if a5&4 == 0 {
		goto fS
	}
	nU = 6
	nV = am + nU
	*(*int32)(unsafe.Add(a, uint32(b))) = nV
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(am)+5)))
	fh = nV
	ea = yX&63 | (a5<<30&1073741824 | gP<<24 | nS<<18 | nR<<12 | nQ<<(uint(nU)%32))
au:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ea
	au = ea
	aM = fh
	goto fG
fP:
	nM = am + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = nM
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	fh = nM
	ea = a5<<6&1984 | yP&63
	goto au
fQ:
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	nN = am + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = nN
	fh = nN
	ea = yR&63 | (a5<<12&61440 | gP<<6)
	goto au
fR:
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(am)+3)))
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(am)+2)))
	nO = am + 4
	*(*int32)(unsafe.Add(a, uint32(b))) = nO
	nP = 63
	fh = nO
	ea = yS&nP | (a5<<18&1835008 | gP<<12 | yT&nP<<6)
	goto au
fS:
	nT = am + 5
	*(*int32)(unsafe.Add(a, uint32(b))) = nT
	fh = nT
	ea = a5<<24&50331648 | gP<<18 | nS<<12 | nR<<6 | nQ
	goto au
fH:
	ax = ag
	goto fI
fJ:
	ai = al
	goto fK
fL:
	if base.B2i32(au != 92)|base.B2i32(uint32(f) <= uint32(aM)) != 0 {
		goto fT
	}
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if yZ == 69 {
		*(*int32)(unsafe.Add(a, uint32(b))) = aM + 1
		aj = 0
		ag = ax
		al = ai
		goto b
	}
fT:
	if 0 < a4 {
		goto fU
	}
	if ak != 0 {
		goto fV
	}
	if aF <= 0 {
		goto fW
	}
	nZ = au
	i0 = R
fX:
	n0 = 1
	*(*int32)(unsafe.Add(a, uint32(i0))) = nZ
	n1 = i0
	n2 = n0
	n3 = aF - n0
fY:
	R = n1 + 4
	bG = 0
	aj = 1
	ag = ax
	bH = n2
	aF = n3
	al = ai
	goto b
fU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 128
	*(*int32)(unsafe.Add(a, uint32(b))) = aM - 1
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
fV:
	*(*int32)(unsafe.Add(a, uint32(R))) = au
	n1 = R
	n2 = bH
	n3 = aF
	goto fY
fW:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if dw != 0 {
		goto fZ
	}
f0:
	if iV == 0 {
		goto f1
	}
	if base.B2i32(dw == 0)|base.B2i32(dw != R-16) != 0 {
		goto bJ
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if y2 != 255 {
		goto bJ
	}
	nW = R
	iZ = dw
f2:
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(iZ)+4)) = am - y3
	nX = nW
	nY = iZ
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = nY
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	nZ = y4
	i0 = nX
	goto fX
fZ:
	y0 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	y1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(dw)+8)) = am - (y0 + y1)
	goto f0
f1:
	nX = R
	nY = 0
	goto f3
bJ:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(R))) = -2147090432
	nW = R + 16
	iZ = R
	goto f2
f4:
	*(*int64)(unsafe.Add(a, uint32(R))) = 528280977525
	R = R + 8
	aj = n9
	ag = ax
	bH = 1
	ak = i1
	al = ai
	goto b
aN:
	if au != 92 {
		aS = au
		goto F
	}
	ob = 92
	if uint32(f) <= uint32(aM) {
		aS = ob
		goto F
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	od = base.B2i32(oc == 81)
	if base.B2i32(od == 0)&base.B2i32(oc != 69) != 0 {
		aS = ob
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 1
	aj = od
	ag = ax
	al = ai
	goto b
fM:
	n5 = au | 1
	if n5 == 8207 {
		aS = au
		goto F
	}
	if n5 != 8233 {
		goto bI
	}
	aS = au
	goto F
f5:
	if T&4194304 != 0 {
		goto f6
	}
	oa = 92
f7:
	*(*int32)(unsafe.Add(a, uint32(R))) = oa
	goto bG
fN:
	if au == 92 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au
	goto bG
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 176
	*(*int32)(unsafe.Add(a, uint32(b))) = aM - 1
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 140
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
f8:
	aj = 1
	ag = ax
	ak = i1
	al = ai
	goto b
f6:
	m.StepsLeft = c - 1
	n8 = Fn12133(m, b, f, b+17692, b+17680, T, Y, 0, b+17444)
	a = m.M
	c = m.StepsLeft
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if y7 != 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	n9 = 0
	i1 = 1
	switch n8 - 25 {
	case 0:
		aj = n9
		ag = ax
		ak = i1
		al = ai
		goto b
	case 1:
		goto f8
	case 2, 3:
		goto bK
	case 4:
		goto f4
	default:
	}
	if n8 != 0 {
		goto bK
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	oa = y8
	goto f7
at:
	aW = au
	d = R
	b1 = ax
	b2 = gR
	goto aM
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 118
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
ga:
	if aS == 123 {
		goto fu
	}
	goto p
bE:
	if f-aM < 2 {
		goto p
	}
	zr = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if zr != 63 {
		goto p
	}
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+1)))
	if zs != 35 {
		goto p
	}
	fk = aM + 1
gb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	if uint32(f) <= uint32(fk) {
		goto f9
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	ow = fk + 1
	if zt != 41 {
		fk = ow
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ow
	aj = 0
	ag = ax
	al = ai
	goto b
ft:
	if uint32(aS) <= 255 {
		goto gc
	}
gd:
	i2 = 0
	oh = aS | 1
	if base.B2i32(oh == 8207)|base.B2i32(oh == 8233) != 0 {
		aj = i2
		ag = ax
		al = ai
		goto b
	}
	switch aS - 35 {
	case 0:
		goto ge
	case 1, 2, 3, 4, 6:
		goto p
	case 5:
		goto bE
	case 7, 8:
		aW = au
		d = R
		b1 = ax
		b2 = aF
		goto aM
	default:
	}
	if aS != 63 {
		goto ga
	}
	gR = aF
	goto at
gc:
	og = 0
	if aS == 133 {
		aj = og
		ag = ax
		al = ai
		goto b
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	za = int32(*(*uint8)(unsafe.Add(a, uint32(y9+aS))))
	if za&1 != 0 {
		aj = og
		ag = ax
		al = ai
		goto b
	}
	goto gd
ge:
	ab = aM
aO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(ab) {
		aj = i2
		ag = ax
		al = ai
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if oi != 0 {
		goto gf
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	if uint32(gQ-i4) < uint32(ab) {
		fj = ab
		goto N
	}
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	zn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))))
	if zm != zn {
		fj = ab
		goto N
	}
	if i4 == 1 {
		goto gg
	}
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))))
	if zo != zp {
		fj = ab
		goto N
	}
	i5 = i4
	i6 = ab
bL:
	*(*int32)(unsafe.Add(a, uint32(b))) = i5 + i6
	aj = i2
	ag = ax
	al = ai
	goto b
N:
	i7 = fj + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i7
	if d9 == 0 {
		ab = i7
		goto aO
	}
	eb = i7
gh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(eb) {
		ab = eb
		goto aO
	}
	zq = int32(*(*int8)(unsafe.Add(a, uint32(eb))))
	if -65 < zq {
		ab = eb
		goto aO
	}
	ov = eb + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ov
	eb = ov
	goto gh
gf:
	if uint32(gQ) <= uint32(ab) {
		fj = ab
		goto N
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(cz == 0)|base.B2i32(uint32(bi) < 192) != 0 {
		b0 = bi
		goto O
	}
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	fi = zb & 63
	if bi&32 == 0 {
		goto gi
	}
	if bi&16 == 0 {
		goto gj
	}
	if bi&8 == 0 {
		goto gk
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	i3 = 63
	ok = zf & i3
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	ol = zg & i3
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	om = zh & i3
	if bi&4 == 0 {
		goto gl
	}
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	b0 = zi&63 | (bi<<30&1073741824 | fi<<24 | om<<18 | ol<<12 | ok<<6)
O:
	if oi == 2 {
		goto gm
	}
	op = 1
	switch b0 - 10 {
	case 0, 1, 2:
		cA = op
		goto l
	case 3:
		goto gn
	default:
	}
	if uint32(b0-8232) < 2 {
		goto gp
	}
	if b0 == 133 {
		goto gq
	}
	ot = 0
gr:
	ou = *(*int32)(unsafe.Add(a, uint32(b)))
	if ot == 0 {
		fj = ou
		goto N
	}
	zl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	i5 = zl
	i6 = ou
	goto bL
gi:
	b0 = bi<<6&1984 | fi
	goto O
gj:
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	b0 = zc&63 | (bi<<12&61440 | fi<<6)
	goto O
gk:
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	oj = 63
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	b0 = zd&oj | (bi<<18&1835008 | fi<<12 | ze&oj<<6)
	goto O
gl:
	b0 = bi<<24&50331648 | fi<<18 | om<<12 | ol<<6 | ok
	goto O
bM:
	ot = os
	goto gr
l:
	*(*int32)(unsafe.Add(a, uint32(yM))) = cA
	os = 1
	goto bM
gm:
	on = 1
	switch b0 - 10 {
	case 0:
		cA = on
		goto l
	default:
		os = 0
		goto bM
	case 3:
	}
	if uint32(gQ-1) <= uint32(ab) {
		cA = on
		goto l
	}
	zj = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if zj == 10 {
		goto gs
	}
	oo = 1
gt:
	cA = oo
	goto l
gs:
	oo = 2
	goto gt
gp:
	cA = 3
	goto l
gq:
	if cz != 0 {
		goto gu
	}
	or = 1
gv:
	cA = or
	goto l
gn:
	if uint32(gQ-1) <= uint32(ab) {
		cA = op
		goto l
	}
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if zk == 10 {
		goto gw
	}
	oq = 1
gx:
	cA = oq
	goto l
gw:
	oq = 2
	goto gx
gu:
	or = 2
	goto gv
gg:
	i5 = 1
	i6 = ab
	goto bL
fv:
	gR = oy
	goto at
fw:
	zv = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	zw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = am - (zv + zw)
	goto fx
fy:
	i9 = R
	oA = 0
	goto fA
bF:
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(R))) = -2147090432
	oz = R + 16
	i8 = R
	goto fz
q:
	if bG != 0 {
		goto gy
	}
	switch aW - 36 {
	case 0:
		goto bN
	case 1, 2, 3, 8, 9:
		goto P
	case 4:
		goto bO
	case 5:
		goto bP
	case 6:
		ed = -2144075776
		goto Q
	case 7:
		goto gz
	case 10:
		goto bQ
	default:
	}
	switch aW - 91 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto P
	case 3:
		goto bT
	default:
	}
	switch aW - 123 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	if aW == 63 {
		goto gA
	}
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
R:
	fV = h
	fW = d + 4
av:
	c6 = fW
	c7 = T
	c8 = S
	c9 = Y
	da = X
	db = 1
	dc = ak
	dd = aG
	de = aR
	df = aU
	dg = fV
	dh = aV
r:
	fX = c6
	fY = c7
	fZ = 0
	f0 = c8
	f1 = c9
	f2 = da
	f3 = db
	f4 = dc
	f5 = dd
	f6 = de
	f7 = df
	f8 = dg
	f9 = dh
aw:
	vg = 0
	R = fX
	T = fY
	bG = vg
	aj = fZ
	S = f0
	ag = b1
	Y = f1
	X = f2
	a4 = vg
	bH = f3
	aF = b2
	ak = f4
	aG = f5
	al = ai
	aR = f6
	aU = f7
	h = f8
	aV = f9
	goto b
fB:
	if oB != 42 {
		goto E
	}
	zB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+1)))
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(zB+zC))))
	if zD&4 == 0 {
		goto E
	}
	goto q
fC:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+2)))
	if oC == 61 {
		goto q
	}
	if oC != 33 {
		goto E
	}
	goto q
aP:
	fV = h
	fW = d + 8
	goto av
S:
	fX = fQ
	fY = T
	fZ = fR
	f0 = fS
	f1 = Y
	f2 = fT
	f3 = 0
	f4 = ak
	f5 = aG
	f6 = aR
	f7 = aU
	f8 = fU
	f9 = aV
	goto aw
bW:
	fQ = ve
	fR = 0
	fS = S
	fT = vf
	fU = h
	goto S
T:
	ve = d + 4
	vf = fP
	goto bW
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fO
	Gr = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Gr - 1
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
bX:
	vd = 0
	R = vc
	bG = ed
	aj = 0
	ag = b1
	a4 = vd
	bH = vd
	aF = b2
	al = ai
	goto b
ax:
	l6 = 0
	R = hL
	bG = l6
	aj = hM
	S = hN
	ag = b1
	X = hO
	a4 = l6
	bH = l6
	aF = b2
	al = ai
	goto b
bY:
	Gq = 4
	*(*uint16)(unsafe.Add(a, uint32(e2)+6)) = uint16(Gq)
	*(*uint16)(unsafe.Add(a, uint32(e2))) = uint16(kt)
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = Y & 8064
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = T & 17048808
	c6 = d + 8
	c7 = T
	c8 = e2
	c9 = Y
	da = kt
	db = rL
	dc = ak
	dd = aG
	de = aR
	df = aU
	dg = h
	dh = aV
	goto r
bZ:
	lU = X + 1
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(lU)
	FQ = 0
	*(*uint16)(unsafe.Add(a, uint32(aT)+6)) = uint16(FQ)
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = Y & 8064
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = T & 17048808
	FR = *(*int32)(unsafe.Add(a, uint32(b)))
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(FR))))
	if FS == 124 {
		goto gB
	}
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(aT)+2)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = fN
	hI = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= uint32(hI) {
		goto b0
	}
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	if FX != 94 {
		goto b0
	}
	uV = hI + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = uV
	uW = uV
	uX = 0
	uY = Y & -129
	uZ = T & -16786601
gC:
	Z = b + 17660
	bA = uW
	aa = b + 17652
	aE = uX
gD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	FY = base.B2i32(uint32(f) <= uint32(bA))
	if uint32(f) <= uint32(bA) {
		goto b1
	}
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if base.B2i32(u0 == 41)|base.B2i32(u0 == 58) != 0 {
		goto b1
	}
	lV = bA + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = lV
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	switch e1 - 109 {
	case 0:
		goto gE
	case 1:
		goto gF
	case 2, 3, 4, 7, 8, 9, 10:
		goto b2
	case 5:
		goto gG
	case 6:
		goto gH
	case 11:
		goto gI
	default:
	}
	if e1 != 105 {
		goto gJ
	}
	Ga = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Ga | 8
	aI = Z
	aJ = aa
	aK = aE
d:
	Gk = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = aI
	bA = Gk
	aa = aJ
	aE = aK
	goto gD
aQ:
	FO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = FO
	FP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = FP
	fV = h
	fW = d + 12
	goto av
aR:
	lT = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(lT) < uint32(f) {
		goto gK
	}
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 124
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
b3:
	FM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(lR))) = FM
	lS = lR + 4
	goto aR
b4:
	FL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = FL
	lR = d + 8
	goto b3
aS:
	*(*int32)(unsafe.Add(a, uint32(d))) = lQ
	FJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = FJ - 1
	FK = *(*int32)(unsafe.Add(a, uint32(d)))
	if FK != -2146435072 {
		goto b4
	}
	lR = d + 4
	goto b3
gM:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2146369536
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147352576
	FI = *(*int32)(unsafe.Add(a, uint32(b)))
	uT = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = FI + uT
	fP = X + uT
	goto T
ay:
	*(*int32)(unsafe.Add(a, uint32(b))) = hG
	lP = X + 1
	uR = 0
	if a4 <= 0 {
		fQ = fM
		fR = uR
		fS = S
		fT = lP
		fU = eZ
		goto S
	}
	if S == 0 {
		goto gN
	}
	uS = S + 16
	if uint32(uS) < uint32(iW) {
		e0 = uS
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 184
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = eZ
	Q = y
	goto a
b7:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2145189888
	FF = *(*int32)(unsafe.Add(a, uint32(b)))
	hG = FF + 1
	eZ = h
	fM = d + 4
	goto ay
b8:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2144927744
	FE = *(*int32)(unsafe.Add(a, uint32(b)))
	hG = FE + 1
	eZ = h
	fM = d + 4
	goto ay
b9:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2145124352
	FD = *(*int32)(unsafe.Add(a, uint32(b)))
	hG = FD + 1
	eZ = h
	fM = d + 4
	goto ay
az:
	ub = *(*int32)(unsafe.Add(a, uint32(b)))
	uc = ub + 1
	if eU != 125 {
		ar = uc
		goto aT
	}
	eV = uc
gO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(eV) {
		ar = eV
		goto aT
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if base.B2i32(ud != 32)&base.B2i32(ud != 9) != 0 {
		ar = eV
		goto aT
	}
	eV = eV + 1
	goto gO
ca:
	EF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	t9 = 2
	ua = lC - EF - t9
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ua
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ua
	hG = lC + t9
	eZ = 1
	fM = d + 8
	goto ay
gP:
	t5 = 62
	if f-ev < 2 {
		eU = t5
		goto az
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+2)))
	t6 = lB - 33
	if base.B2i32(28 < uint32(t6))|base.B2i32(int32(1)<<(uint(t6)%32)&268435969 == 0) != 0 {
		eU = t5
		goto az
	}
	if lB == 33 {
		goto gQ
	}
	t7 = -2144862208
gR:
	if lB == 61 {
		goto gS
	}
	t8 = t7
gT:
	*(*int32)(unsafe.Add(a, uint32(d))) = t8
	EE = *(*int32)(unsafe.Add(a, uint32(b)))
	lC = EE
	goto ca
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 179
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 195
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
gU:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	k0 = 65535
	ca = 0
	eG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ca
	if base.B2i32(eF < ca)|base.B2i32(uint32(f) <= uint32(eG)) == ca {
		goto gV
	}
	td = eG
	te = 0
gW:
	k2 = k0
	fE = td
	k3 = te
	k4 = ca
cc:
	if uint32(f) <= uint32(fE) {
		k7 = ca
		goto cd
	}
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if 9 < uint32((DQ-48)&255) {
		k7 = ca
		goto cd
	}
	cb = fE
	cV = ca
gX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(cb) {
		goto ce
	}
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if 9 < uint32((tf-48)&255) {
		goto ce
	}
	tg = cb + 1
	k5 = cV*10 + tf - 48
	if uint32(k5) <= uint32(k2) {
		cb = tg
		cV = k5
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 161
	eH = tg
	eI = k5
	eJ = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = eI
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	k7 = eJ
cd:
	if k7 != 0 {
		goto gY
	}
	DV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if DV != 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if f-k8 < 10 {
		dD = k8
		goto aU
	}
	k9 = k8
	la = 8852587
	lb = 7
gZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if lb == 0 {
		goto g0
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(k9))))
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(la))))
	if tk != tl {
		goto g1
	}
	lc = 1
	k9 = k9 + lc
	la = la + lc
	lb = lb - lc
	goto gZ
cf:
	tb = 0
	R = s6
	bG = tb
	aj = ta
	ag = b1
	X = s7
	a4 = s8
	bH = tb
	aF = s9
	al = ai
	goto b
g2:
	kZ = bb + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = kZ
	if uint32(f) <= uint32(kZ) {
		cd = j
		ce = k
		cf = l
		cg = n
		bW = b
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = h
		cs = y
		goto i
	}
	s4 = X + 1
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	if base.B2i32(s5 != 63)&base.B2i32(s5 != 42) != 0 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2146500608
	DO = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = DO - 1
	s6 = d + 4
	s7 = s4
	s8 = 2
	s9 = b2
	ta = 0
	goto cf
g3:
	eC = bb + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = eC
	if uint32(f) <= uint32(eC) {
		cd = j
		ce = k
		cf = l
		cg = n
		bW = b
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = h
		cs = y
		goto i
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	kT = 0
	if base.B2i32(kS == kT)|base.B2i32(T&4 == kT)|base.B2i32(kS != d-16) == kT {
		goto g4
	}
	b9 = d
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b9
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if base.B2i32(kU == 41)|base.B2i32(uint32((kU-48)&255) < 10) == 0 {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = -2147090432
	DJ = *(*int32)(unsafe.Add(a, uint32(b)))
	eE = DJ
	kX = 0
g7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(eE) {
		goto cg
	}
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if 9 < uint32((DK-48)&255) {
		goto cg
	}
	sY = eE + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = sY
	DL = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	sZ = DL + kX*10
	if sZ <= 303 {
		eE = sY
		kX = sZ - 48
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 138
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
ch:
	sC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = sC + 1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(sC))))
	if uint32(f) <= uint32(aD) {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aD
	Db = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aD - Db
	sE = 0
	if base.B2i32(cz == sE)|base.B2i32(hm == 42) == sE {
		goto g9
	}
	if hm == 42 {
		goto ci
	}
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if 9 < uint32((Dy-48)&255) {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	cT = aD
	cU = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	if cU == 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2145320960
	goto aQ
aV:
	*(*int32)(unsafe.Add(a, uint32(d))) = kN | -2145386496
	sz = *(*int32)(unsafe.Add(a, uint32(b)))
	Da = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	sA = sz - Da
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = sA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = sA
	sB = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = sz + sB
	c6 = d + 8
	c7 = T
	c8 = S
	c9 = Y
	da = X
	db = sB
	dc = ak
	dd = aG
	de = aR
	df = aU
	dg = h
	dh = aV
	goto r
bO:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= uint32(bb) {
		cd = j
		ce = k
		cf = l
		cg = n
		bW = b
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = h
		cs = y
		goto i
	}
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if rc != 42 {
		goto ha
	}
	rd = 0
	if f-bb < 2 {
		hL = d
		hM = rd
		hN = S
		hO = X
		goto ax
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = kj
	if kj == 41 {
		hL = d
		hM = rd
		hN = S
		hO = X
		goto ax
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(BQ+kj))))
	re = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = re + 1
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(re))))
	if uint32(f) <= uint32(aB) {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aB
	BS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aB - BS
	rg = 0
	if base.B2i32(cz == rg)|base.B2i32(hg == 42) == rg {
		goto hc
	}
	if hg == 42 {
		goto cj
	}
	Cf = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if 9 < uint32((Cf-48)&255) {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	cL = aB
	b5 = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	if BR&4 != 0 {
		goto hd
	}
	if b5 == 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	rN = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(rN) < uint32(f) {
		goto he
	}
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 160
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
bV:
	if S == 0 {
		goto aW
	}
	BM = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if BM != fg {
		goto aW
	}
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+6)))
	if BN&1 == 0 {
		goto aW
	}
	rb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	BO = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if uint32(BO) < uint32(rb) {
		goto hg
	}
hh:
	BP = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = BP
aW:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147418112
	fP = X
	goto T
bP:
	q6 = 1
	if S == 0 {
		goto hi
	}
	BG = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if BG != fg {
		hf = d
		ke = T
		kf = S
		kg = Y
		kh = q6
		goto ck
	}
	BH = *(*int32)(unsafe.Add(a, uint32(S)+12))
	BI = *(*int32)(unsafe.Add(a, uint32(S)+8))
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	if kd&1 == 0 {
		he = kd
		goto cl
	}
	q7 = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if uint32(q7) <= uint32(BJ) {
		he = kd
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = q7
	BK = int32(*(*uint16)(unsafe.Add(a, uint32(S)+6)))
	he = BK
cl:
	if he&4 != 0 {
		goto hj
	}
	q8 = d
hk:
	q9 = 0
	BL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if S != BL {
		goto hl
	}
	ra = q9
hm:
	hf = q8
	ke = BI | T&-17048809
	kf = ra
	kg = BH | Y&-8065
	kh = base.B2i32(he&2 == q9)
ck:
	if fg == 0 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = -2145845248
	c6 = hf + 4
	c7 = ke
	c8 = kf
	c9 = kg
	da = X - 1
	db = kh
	dc = ak
	dd = aG
	de = aR
	df = aU
	dg = h
	dh = aV
	goto r
cm:
	jU = qa
	aH = zE
cn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if jU == 0 {
		goto ho
	}
	if aH == 0 {
		goto hp
	}
	if aH < 0 {
		goto hq
	}
	switch aH - 6 {
	case 0, 1, 2, 3, 4, 5:
		goto hr
	case 6, 11, 12, 13, 14, 15, 16:
		goto hs
	default:
	case 8:
		goto ht
	case 9, 10:
		goto hu
	case 21, 22:
		goto hv
	case 23:
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH - 2145910784
	fP = X
	goto T
hx:
	qa = 1
	goto cm
bR:
	jb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 6 <= f-jb {
		goto hy
	}
	cB = jb
hz:
	if uint32(f) <= uint32(cB) {
		gT = cB
		goto aA
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	switch oP - 58 {
	case 0, 3:
		goto hA
	case 1, 2:
		gT = cB
		goto aA
	default:
	}
	if oP != 46 {
		gT = cB
		goto aA
	}
hA:
	jl = 0
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	cC = cB
aX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fn = cC + 1
	if f-fn < 2 {
		gS = jl
		goto aY
	}
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	switch oV - 91 {
	case 0:
		goto hB
	case 1:
		goto hC
	case 2:
		gS = jl
		goto aY
	default:
	}
co:
	if oU != oV {
		cC = fn
		goto aX
	}
	zS = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+2)))
	if zS != 93 {
		cC = fn
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fn
	gS = 1
aY:
	jm = *(*int32)(unsafe.Add(a, uint32(b)))
	if gS == 0 {
		gT = jm
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = jm - 1
	zT = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	if zT == 58 {
		goto hD
	}
	oW = 113
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = oW
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
Q:
	if bH == 0 {
		goto hF
	}
	zI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if zI == -2144731136 {
		goto hG
	}
	ee = d
hH:
	*(*int32)(unsafe.Add(a, uint32(ee))) = ed
	zK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	if zK != 123 {
		goto hI
	}
	zL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = zL
	zM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(ee)+8)) = zM
	vc = ee + 12
	goto bX
gz:
	ed = -2143879168
	goto Q
bU:
	m.StepsLeft = c - 1
	zG = Fn12134(m, b, f, b+17668, b+17664, b+17680)
	a = m.M
	c = m.StepsLeft
	if zG != 0 {
		goto hJ
	}
	zH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if zH != 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 123
	goto R
gA:
	ed = -2143682560
	goto Q
bQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2145976320
	goto R
bN:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2146041856
	fP = X
	goto T
bT:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2146893824
	fP = X
	goto T
bS:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = ay
	oF = 0
	m.StepsLeft = c - 1
	zE = Fn12133(m, b, f, b+17692, b+17680, T, Y, oF, b+17444)
	a = m.M
	c = m.StepsLeft
	zF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if zF == oF {
		goto hx
	}
	qa = 0
	goto cm
gy:
	switch aW - 36 {
	case 0:
		goto bN
	case 1, 2, 3, 8, 9:
		goto P
	case 4:
		goto bO
	case 5:
		goto bP
	case 6:
		ed = -2144075776
		goto Q
	case 7:
		goto hK
	case 10:
		goto bQ
	default:
	}
	switch aW - 91 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto P
	case 3:
		goto bT
	default:
	}
	switch aW - 123 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	}
	if aW != 63 {
		goto P
	}
hK:
	if bG == -2143485952 {
		goto hL
	}
	oD = -4
hM:
	if aW == 63 {
		goto hN
	}
	oE = 65536
hO:
	*(*int32)(unsafe.Add(a, uint32(d+oD))) = oE + bG
	hL = d
	hM = 0
	hN = S
	hO = X
	goto ax
hL:
	oD = -12
	goto hM
hN:
	oE = 131072
	goto hO
hJ:
	ed = -2143485952
	goto Q
hF:
	fO = 109
	goto U
hG:
	fl = d - 4
hP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(aU) <= uint32(fl)) {
		*(*int32)(unsafe.Add(a, uint32(aU))) = -2145779712
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = -2145845248
		ee = d + 8
		goto hH
	}
	oG = 4
	zJ = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fl+oG))) = zJ
	fl = fl - oG
	goto hP
hI:
	vc = ee + 4
	goto bX
aA:
	oX = T & 16777216
	oY = gT
	gU = 1
	oZ = 91
hQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	az = oY
	gV = oZ
cp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(az) < uint32(f) {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gV
	ju = gV
cq:
	if ju != 93 {
		goto aZ
	}
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))))
	if z6&1 == 0 {
		goto aZ
	}
	pg = 1
	if gU&pg != 0 {
		goto hS
	}
	ph = -2146697216
hT:
	*(*int32)(unsafe.Add(a, uint32(d))) = ph
	c6 = d + 4
	c7 = T
	c8 = S
	c9 = Y
	da = X
	db = pg
	dc = ak
	dd = aG
	de = aR
	df = aU
	dg = h
	dh = aV
	goto r
cr:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2145910779
	oQ = *(*int32)(unsafe.Add(a, uint32(b)))
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(oQ)+2)))
	if zP == 60 {
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	fm = d + 12
	oR = 1
	oS = -2145058816
hV:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oS
	if T&131072 == 0 {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(fm)+4)) = 589824
	oT = -2145910768
	jk = fm + 8
hX:
	*(*int32)(unsafe.Add(a, uint32(fm))) = oT
	*(*int32)(unsafe.Add(a, uint32(jk))) = -2145845248
	*(*int32)(unsafe.Add(a, uint32(b))) = oQ + 6
	fV = oR
	fW = jk + 4
	goto av
hy:
	jc = jb
	jd = 8809406
	je = 6
hY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if je == 0 {
		goto hZ
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(jc))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	if oH != oI {
		goto h0
	}
	jf = 1
	jc = jc + jf
	jd = jd + jf
	je = je - jf
	goto hY
cs:
	if oK == 0 {
		goto cr
	}
	zN = *(*int32)(unsafe.Add(a, uint32(b)))
	jg = zN
	jh = 8809399
	ji = 6
h1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ji == 0 {
		goto h2
	}
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(jg))))
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	if oL != oM {
		goto h3
	}
	jj = 1
	jg = jg + jj
	jh = jh + jj
	ji = ji - jj
	goto h1
h4:
	oK = oJ
	goto cs
hZ:
	oK = 0
	goto cs
h0:
	if uint32(oI) < uint32(oH) {
		goto h5
	}
	oJ = -1
h6:
	goto h4
h5:
	oJ = 1
	goto h6
ct:
	if oO == 0 {
		goto cr
	}
	zO = *(*int32)(unsafe.Add(a, uint32(b)))
	cB = zO
	goto hz
h7:
	oO = oN
	goto ct
h2:
	oO = 0
	goto ct
h3:
	if uint32(oM) < uint32(oL) {
		goto h8
	}
	oN = -1
h9:
	goto h7
h8:
	oN = 1
	goto h9
hU:
	fm = d + 8
	oR = h
	oS = -2145189888
	goto hV
hW:
	oT = -2145910773
	jk = fm + 4
	goto hX
hB:
	zR = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+2)))
	if zR == oU {
		gS = jl
		goto aY
	}
	goto co
hC:
	zQ = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+2)))
	if zQ&254 == 92 {
		cC = cC + 2
		goto aX
	}
	goto co
hD:
	oW = 112
	goto hE
aZ:
	if gU&1 != 0 {
		goto ia
	}
	pi = -2146566144
ib:
	*(*int32)(unsafe.Add(a, uint32(d))) = pi
	jv = 0
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	gX = jv
	bI = z7
	U = d + 4
	bJ = jv
ic:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if gX != 0 {
		goto id
	}
	if oX != 0 {
		goto ie
	}
	if bI != 91 {
		goto cu
	}
ig:
	fo = 3
	gZ = 0
	g0 = 91
	g1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if f-g1 < fo {
		aN = gZ
		ao = g0
		aO = fo
		goto e
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	switch pk - 58 {
	case 0, 3:
		goto ih
	case 1, 2:
		aN = gZ
		ao = g0
		aO = fo
		goto e
	default:
	}
	if pk != 46 {
		aN = gZ
		ao = g0
		aO = fo
		goto e
	}
ih:
	jy = 0
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	cD = g1
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fp = cD + 1
	if f-fp < 2 {
		g2 = jy
		goto a1
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	switch pm - 91 {
	case 0:
		goto ii
	case 1:
		goto ij
	case 2:
		g2 = jy
		goto a1
	default:
	}
cv:
	if pl != pm {
		cD = fp
		goto a0
	}
	Ab = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+2)))
	if Ab != 93 {
		cD = fp
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = fp
	g2 = 1
a1:
	if g2 == 0 {
		aN = gZ
		ao = g0
		aO = fo
		goto e
	}
	pn = 150
	if bJ == 1 {
		jI = pn
		goto a2
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b)))
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	if Ac != 58 {
		goto ik
	}
	po = g3 + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = po
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+1)))
	if g4 == 94 {
		goto il
	}
	jz = po
im:
	jA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	pq = jA - jz
	jB = 11084400
	g5 = 11083760
	ef = -6
in:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ef == 8 {
		goto io
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[54]))))
	if pr == pq {
		goto ip
	}
iq:
	pw = 1
	jB = jB + pr + pw
	g5 = g5 + 8
	ef = ef + pw
	goto in
G:
	if a7 == 92 {
		goto ir
	}
	if base.B2i32(a7 == 9)|base.B2i32(a7 == 32) != 0 {
		goto is
	}
	pe = 0
it:
	if pe != 0 {
		az = a6
		gV = a7
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a7
	pf = 94
	if gU&base.B2i32(a7 == pf) != 0 {
		oY = a6
		gU = 0
		oZ = pf
		goto hQ
	}
	ju = a7
	goto cq
iu:
	a6 = jn
	a7 = bj
	goto G
hR:
	jn = az + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = jn
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if base.B2i32(d9 == 0)|base.B2i32(uint32(bj) < 192) != 0 {
		goto iu
	}
	if bj&32 == 0 {
		goto iv
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(jn))))
	gW = zV & 63
	if bj&16 == 0 {
		goto iw
	}
	if bj&8 == 0 {
		goto ix
	}
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	jo = 63
	o4 = zZ & jo
	z0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+3)))
	o5 = z0 & jo
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+2)))
	o6 = z1 & jo
	if bj&4 == 0 {
		goto iy
	}
	o8 = 6
	o9 = az + o8
	*(*int32)(unsafe.Add(a, uint32(b))) = o9
	z2 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+5)))
	a6 = o9
	a7 = z2&63 | (bj<<30&1073741824 | gW<<24 | o6<<18 | o5<<12 | o4<<(uint(o8)%32))
	goto G
iv:
	o0 = az + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = o0
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	a6 = o0
	a7 = bj<<6&1984 | zU&63
	goto G
iw:
	zW = int32(*(*uint8)(unsafe.Add(a, uint32(az)+2)))
	o1 = az + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = o1
	a6 = o1
	a7 = zW&63 | (bj<<12&61440 | gW<<6)
	goto G
ix:
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(az)+3)))
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(az)+2)))
	o2 = az + 4
	*(*int32)(unsafe.Add(a, uint32(b))) = o2
	o3 = 63
	a6 = o2
	a7 = zX&o3 | (bj<<18&1835008 | gW<<12 | zY&o3<<6)
	goto G
iy:
	o7 = az + 5
	*(*int32)(unsafe.Add(a, uint32(b))) = o7
	a6 = o7
	a7 = bj<<24&50331648 | gW<<18 | o6<<12 | o5<<6 | o4
	goto G
cw:
	*(*int32)(unsafe.Add(a, uint32(b))) = jt
	az = jt
	gV = 92
	goto cp
iz:
	z5 = *(*int32)(unsafe.Add(a, uint32(b)))
	jt = z5 + 3
	goto cw
ir:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 92
	if uint32(f) <= uint32(a6) {
		goto iA
	}
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if z3 == 69 {
		jt = a6 + 1
		goto cw
	}
iA:
	if f-a6 < 3 {
		goto aZ
	}
	jp = a6
	jq = 8871562
	jr = 3
iB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if jr == 0 {
		goto iC
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	if pa != pb {
		goto iD
	}
	js = 1
	jp = jp + js
	jq = jq + js
	jr = jr - js
	goto iB
cx:
	if pd == 0 {
		goto iz
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	ju = z4
	goto cq
iE:
	pd = pc
	goto cx
iC:
	pd = 0
	goto cx
iD:
	if uint32(pb) < uint32(pa) {
		goto iF
	}
	pc = -1
iG:
	goto iE
iF:
	pc = 1
	goto iG
is:
	pe = oX
	goto it
hS:
	ph = -2146762752
	goto hT
ia:
	pi = -2146828288
	goto ib
iH:
	if bM == 1 {
		goto iI
	}
iJ:
	*(*int32)(unsafe.Add(a, uint32(a9))) = -2146631680
	fV = h
	fW = a9 + 4
	goto av
j:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= uint32(aP) {
		goto iK
	}
	p3 = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p3
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ba
	p4 = 0
	if base.B2i32(d9 == p4)|base.B2i32(uint32(ba) < 192) == p4 {
		goto iL
	}
	jT = ba
iM:
	if bL|base.B2i32(jT != 93) != 0 {
		gX = bL
		bI = jT
		U = a9
		bJ = bM
		goto ic
	}
	goto iH
e:
	if bJ == 1 {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao
	bL = gX
	a9 = U + 4
	bM = aO
	goto j
id:
	gY = 0
	jw = 3
	if bI != 92 {
		aN = gY
		ao = bI
		aO = jw
		goto e
	}
	pj = 92
	jx = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= uint32(jx) {
		aN = gY
		ao = pj
		aO = jw
		goto e
	}
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(jx))))
	if z8 != 69 {
		aN = gY
		ao = pj
		aO = jw
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = jx + 1
	bL = gY
	a9 = U
	bM = bJ
	goto j
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = jQ
	aN = 1
	ao = jQ
	aO = 2
	goto e
a3:
	bL = jO
	a9 = jP
	bM = 0
	goto j
cu:
	if base.B2i32(bI != 45)|base.B2i32(uint32(bJ) < 2) == 0 {
		goto iO
	}
	if bI != 92 {
		goto iP
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = aA
	m.StepsLeft = c - 1
	bK = Fn12133(m, b, f, b+17692, b+17680, T, Y, 1, b+17444)
	a = m.M
	c = m.StepsLeft
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if Ag != 0 {
		goto iQ
	}
	g7 = 0
	switch bK - 17 {
	case 0, 5:
		goto cz
	case 1, 2, 3, 4, 6, 7:
		goto iR
	case 8:
		bL = g7
		a9 = U
		bM = bJ
		goto j
	case 9:
		goto iS
	default:
	}
	switch bK {
	case 0:
		goto iT
	default:
	case 4:
		goto cz
	case 5:
		goto iU
	}
iR:
	if bJ == 1 {
		goto iV
	}
	switch bK - 6 {
	case 0, 1, 2, 3, 4, 5:
		goto iW
	case 6:
		goto iX
	default:
	case 9, 10:
		goto iY
	case 12, 13, 14, 15:
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 107
	Ax = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Ax - 1
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
ie:
	if base.B2i32(bI == 9)|base.B2i32(bI == 32) != 0 {
		bL = 0
		a9 = U
		bM = bJ
		goto j
	}
	if bI == 91 {
		goto ig
	}
	goto cu
ii:
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+2)))
	if Aa == pl {
		g2 = jy
		goto a1
	}
	goto cv
ij:
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+2)))
	if z9&254 == 92 {
		cD = cD + 2
		goto a0
	}
	goto cv
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = jI
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
ik:
	fO = 113
	goto U
il:
	pp = g3 + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = pp
	jz = pp
	goto im
i0:
	jG = jA + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = jG
	if uint32(nJ) <= uint32(jG) {
		goto cA
	}
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	if Ad != 45 {
		goto cA
	}
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+3)))
	if Ae != 93 {
		jI = pn
		goto a2
	}
cA:
	px = 0
	jH = ef + 6
	if base.B2i32(jH == 7)|base.B2i32(jH == 13) != 0 {
		goto i1
	}
	py = px
i2:
	if base.B2i32(base.B2i32(Y&2048 == jv)&int32(uint32(T)>>17) == px)|py != 0 {
		goto cB
	}
	pz = *(*int32)(unsafe.Add(a, uint32(g5+4)))
	if uint32(ef) <= 4294967293 {
		goto i3
	}
	if pz == 0 {
		goto cB
	}
	if g4 == 94 {
		goto i4
	}
	pB = -2145910765
i5:
	*(*int32)(unsafe.Add(a, uint32(U))) = pB
	pD = U + 4
i6:
	jO = 0
	jP = pD
	goto a3
io:
	jI = 130
	goto a2
ip:
	jC = jz
	jD = jB
	jE = pq
i7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if jE == 0 {
		goto i8
	}
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if ps != pt {
		goto i9
	}
	jF = 1
	jC = jC + jF
	jD = jD + jF
	jE = jE - jF
	goto i7
cC:
	if pv == 0 {
		goto i0
	}
	goto iq
ja:
	pv = pu
	goto cC
i8:
	pv = 0
	goto cC
i9:
	if uint32(pt) < uint32(ps) {
		goto jb
	}
	pu = -1
jc:
	goto ja
jb:
	pu = 1
	goto jc
cD:
	pD = U + 8
	goto i6
cB:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = jH
	if g4 == 94 {
		goto jd
	}
	pC = -2145648640
je:
	*(*int32)(unsafe.Add(a, uint32(U))) = pC
	goto cD
i1:
	py = Y & 4096
	goto i2
i3:
	if g4 == 94 {
		goto jf
	}
	pA = -2145910768
jg:
	*(*int32)(unsafe.Add(a, uint32(U))) = pA
	Af = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Af<<16 | pz
	goto cD
jf:
	pA = -2145910769
	goto jg
i4:
	pB = -2145910766
	goto i5
jd:
	pC = -2145583104
	goto je
iO:
	if bJ == 3 {
		goto jh
	}
	pE = -2145517568
ji:
	*(*int32)(unsafe.Add(a, uint32(U))) = pE
	bL = 0
	a9 = U + 4
	bM = 1
	goto j
jh:
	pE = -2145452032
	goto ji
iP:
	aN = 0
	ao = bI
	aO = 3
	goto e
iQ:
	if Y&2 == 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if uint32(f) <= uint32(aA) {
		goto jj
	}
	dy = 1
	pF = aA + dy
	*(*int32)(unsafe.Add(a, uint32(b))) = pF
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a8
	eg = 2
	if base.B2i32(d9 == 0)|base.B2i32(uint32(a8) < 192) != 0 {
		aN = dy
		ao = a8
		aO = eg
		goto e
	}
	if a8&32 == 0 {
		goto jk
	}
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(pF))))
	g6 = Ai & 63
	if a8&16 == 0 {
		goto jl
	}
	if a8&8 == 0 {
		goto jm
	}
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	jJ = 63
	pK = Am & jJ
	An = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+3)))
	pL = An & jJ
	Ao = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	pM = Ao & jJ
	if a8&4 == 0 {
		goto jn
	}
	pO = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + pO
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+5)))
	pP = Ap&63 | (a8<<30&1073741824 | g6<<24 | pM<<18 | pL<<12 | pK<<(uint(pO)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = pP
	aN = dy
	ao = pP
	aO = eg
	goto e
jj:
	jQ = 92
	goto cy
jk:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 2
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	pG = a8<<6&1984 | Ah&63
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = pG
	aN = dy
	ao = pG
	aO = eg
	goto e
jl:
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 3
	pH = Aj&63 | (a8<<12&61440 | g6<<6)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = pH
	aN = dy
	ao = pH
	aO = eg
	goto e
jm:
	Ak = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+3)))
	Al = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 4
	pI = 63
	pJ = Ak&pI | (a8<<18&1835008 | g6<<12 | Al&pI<<6)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = pJ
	aN = dy
	ao = pJ
	aO = eg
	goto e
jn:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 5
	pN = a8<<24&50331648 | g6<<18 | pM<<12 | pL<<6 | pK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = pN
	aN = dy
	ao = pN
	aO = eg
	goto e
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 107
	AA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = AA - 1
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
iS:
	bL = 1
	a9 = U
	bM = bJ
	goto j
iU:
	jQ = 8
	goto cy
iT:
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	aN = 1
	ao = Aq
	aO = 2
	goto e
iV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 150
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
a4:
	jN = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(nJ) <= uint32(jN) {
		jO = g7
		jP = fq
		goto a3
	}
	Ay = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	if Ay != 45 {
		jO = g7
		jP = fq
		goto a3
	}
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+1)))
	if Az == 93 {
		bL = g7
		a9 = fq
		bM = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 150
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
iZ:
	*(*int32)(unsafe.Add(a, uint32(U))) = bK - 2145910784
	fq = U + 4
	goto a4
iY:
	jM = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = uint16(jM)
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint16(jM)
	m.StepsLeft = c - 1
	At = Fn12140(m, b, b+17636, b+17634, b+17632, b+17680, b+17444)
	a = m.M
	c = m.StepsLeft
	if At == jM {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	Au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))))
	Av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))))
	pW = 16
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = Au | Av<<(uint(pW)%32)
	pX = 15
	if bK == pX {
		goto jo
	}
	pY = pX
jp:
	Aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if Aw != 0 {
		goto jq
	}
	pZ = bK
jr:
	*(*int32)(unsafe.Add(a, uint32(U))) = pZ - 2145910784
	fq = U + 8
	goto a4
iW:
	pQ = bK - 6
	if 5 < uint32(pQ) {
		goto js
	}
	pR = pQ << 2
	Ar = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[58])))
	As = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[59])))
	pS = Ar
	pT = base.B2i32(As&Y == 0)
jt:
	if pT != 0 {
		goto ju
	}
	pU = 0
jv:
	if pU == 0 {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = pS
	pV = U + 4
	if 11 < uint32(bK) {
		jL = pV
		goto a5
	}
	jK = int32(1) << (uint(bK) % 32)
	if jK&192 == 0 {
		goto jx
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 196621
	g8 = U + 8
a6:
	fq = g8
	goto a4
iX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 171
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
js:
	pS = -2145910768
	pT = 1
	goto jt
ju:
	pU = T & 131072
	goto jv
jw:
	*(*int32)(unsafe.Add(a, uint32(U))) = bK - 2145910784
	g8 = U + 4
	goto a6
a5:
	g8 = jL
	goto a6
jy:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 458752
	jL = U + 8
	goto a5
jx:
	if jK&768 != 0 {
		goto jy
	}
	if jK&3072 == 0 {
		jL = pV
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 589824
	g8 = U + 8
	goto a6
jo:
	pY = pW
	goto jp
jq:
	pZ = pY
	goto jr
cE:
	bL = gX
	a9 = p2
	bM = 0
	goto j
iN:
	p0 = *(*int32)(unsafe.Add(a, uint32(U-8)))
	if p0 == ao {
		goto jz
	}
	if uint32(ao) < uint32(p0) {
		goto jA
	}
	if aN == 0 {
		jR = ao
		goto cF
	}
	p1 = U - 4
	AB = *(*int32)(unsafe.Add(a, uint32(p1)))
	if AB != -2145452032 {
		jR = ao
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(p1))) = -2145517568
	AC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	jR = AC
cF:
	*(*int32)(unsafe.Add(a, uint32(U))) = jR
	p2 = U + 4
	goto cE
jz:
	p2 = U - 4
	goto cE
jA:
	fO = 108
	goto U
iK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 106
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
iL:
	if ba&32 == 0 {
		goto jB
	}
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(p3))))
	g9 = AE & 63
	if ba&16 == 0 {
		goto jC
	}
	if ba&8 == 0 {
		goto jD
	}
	AI = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	jS = 63
	p6 = AI & jS
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+3)))
	p7 = AJ & jS
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	p8 = AK & jS
	if ba&4 == 0 {
		goto jE
	}
	p9 = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + p9
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+5)))
	eh = AL&63 | (ba<<30&1073741824 | g9<<24 | p8<<18 | p7<<12 | p6<<(uint(p9)%32))
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = eh
	jT = eh
	goto iM
jB:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 2
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	eh = ba<<6&1984 | AD&63
	goto aB
jC:
	AF = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 3
	eh = AF&63 | (ba<<12&61440 | g9<<6)
	goto aB
jD:
	AG = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+3)))
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 4
	p5 = 63
	eh = AG&p5 | (ba<<18&1835008 | g9<<12 | AH&p5<<6)
	goto aB
jE:
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 5
	eh = ba<<24&50331648 | g9<<18 | p8<<12 | p7<<6 | p6
	goto aB
iI:
	*(*int32)(unsafe.Add(a, uint32(a9-4))) = 45
	goto iJ
ho:
	if Y&2 == 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if uint32(f) <= uint32(ay) {
		goto jF
	}
	qb = ay + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = qb
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bk
	dz = 0
	if base.B2i32(d9 == dz)|base.B2i32(uint32(bk) < 192) != 0 {
		dA = dz
		goto H
	}
	if bk&32 == 0 {
		goto jG
	}
	AN = int32(*(*uint8)(unsafe.Add(a, uint32(qb))))
	ha = AN & 63
	if bk&16 == 0 {
		goto jH
	}
	if bk&8 == 0 {
		goto jI
	}
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	jV = 63
	qd = AR & jV
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+3)))
	qe = AS & jV
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	qf = AT & jV
	if bk&4 == 0 {
		goto jJ
	}
	qg = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + qg
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+5)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = AU&63 | (bk<<30&1073741824 | ha<<24 | qf<<18 | qe<<12 | qd<<(uint(qg)%32))
	dA = dz
H:
	jU = 1
	aH = dA
	goto cn
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = 92
	dA = 0
	goto H
jG:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 2
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bk<<6&1984 | AM&63
	dA = dz
	goto H
jH:
	AO = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = AO&63 | (bk<<12&61440 | ha<<6)
	dA = dz
	goto H
jI:
	AP = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+3)))
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 4
	qc = 63
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = AP&qc | (bk<<18&1835008 | ha<<12 | AQ&qc<<6)
	dA = dz
	goto H
jJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay + 5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = bk<<24&50331648 | ha<<18 | qf<<12 | qe<<6 | qd
	dA = dz
	goto H
hp:
	AV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(d))) = AV
	goto R
hq:
	AW = *(*int32)(unsafe.Add(a, uint32(b)))
	AX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = AW + (AX ^ -1)
	qh = 0 - aH
	*(*int32)(unsafe.Add(a, uint32(d))) = qh | -2147287040
	if !(4294967287 <= uint32(aH)) {
		A0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = A0
		goto aP
	}
	qi = d + 4
	qj = 1
	qk = 0
	ql = yL + qh<<2
	AY = *(*int32)(unsafe.Add(a, uint32(ql)))
	if AY != -1 {
		fX = qi
		fY = T
		fZ = qk
		f0 = S
		f1 = Y
		f2 = X
		f3 = qj
		f4 = ak
		f5 = aG
		f6 = aR
		f7 = aU
		f8 = h
		f9 = aV
		goto aw
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(ql))) = AZ
	fX = qi
	fY = T
	fZ = qk
	f0 = S
	f1 = Y
	f2 = X
	f3 = qj
	f4 = ak
	f5 = aG
	f6 = aR
	f7 = aU
	f8 = h
	f9 = aV
	goto aw
I:
	jU = 0
	goto cn
hv:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(jZ) < uint32(f) {
		goto jK
	}
jL:
	if aH == 27 {
		goto jM
	}
	qy = 169
jN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qy
	goto I
hu:
	jY = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = uint16(jY)
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = uint16(jY)
	m.StepsLeft = c - 1
	A3 = Fn12140(m, b, b+17636, b+17634, b+17632, b+17680, b+17444)
	a = m.M
	c = m.StepsLeft
	if A3 == jY {
		goto I
	}
	A4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))))
	A5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))))
	qt = 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A4 | A5<<(uint(qt)%32)
	qu = 15
	if aH == qu {
		goto jO
	}
	qv = qu
jP:
	A6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if A6 != 0 {
		goto jQ
	}
	qw = aH
jR:
	*(*int32)(unsafe.Add(a, uint32(d))) = qw - 2145910784
	goto aP
hr:
	qm = 0
	qn = aH - 6
	if 5 < uint32(qn) {
		goto jS
	}
	qo = qn << 2
	A1 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[58])))
	A2 = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[59])))
	qp = A1
	qq = base.B2i32(A2&Y == 0)
jT:
	if qq != 0 {
		goto jU
	}
	qr = qm
jV:
	if qr == 0 {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = qp
	qs = d + 4
	if 11 < uint32(aH) {
		jX = qs
		goto a7
	}
	jW = int32(1) << (uint(aH) % 32)
	if jW&192 == 0 {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 196621
	hb = d + 8
a8:
	fX = hb
	fY = T
	fZ = qm
	f0 = S
	f1 = Y
	f2 = X
	f3 = 1
	f4 = ak
	f5 = aG
	f6 = aR
	f7 = aU
	f8 = h
	f9 = aV
	goto aw
hs:
	*(*int32)(unsafe.Add(a, uint32(d))) = aH - 2145910784
	goto R
hw:
	*(*int64)(unsafe.Add(a, uint32(d))) = 528280977525
	goto aP
ht:
	if T&1048576 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = -2145910770
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 183
	goto I
jS:
	qp = -2145910768
	qq = 1
	goto jT
jU:
	qr = T & 131072
	goto jV
jW:
	*(*int32)(unsafe.Add(a, uint32(d))) = aH - 2145910784
	hb = d + 4
	goto a8
a7:
	hb = jX
	goto a8
jY:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 458752
	jX = d + 8
	goto a7
jX:
	if jW&768 != 0 {
		goto jY
	}
	if jW&3072 == 0 {
		jX = qs
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 589824
	hb = d + 8
	goto a8
jO:
	qv = qt
	goto jP
jQ:
	qw = qv
	goto jR
jZ:
	if ei == 39 {
		goto j0
	}
	qz = 125
j1:
	A7 = base.B2i32(ei == 60)
	if ei == 60 {
		goto j2
	}
	ej = qz
j3:
	qA = 0
	if base.B2i32(qx|A7 == qA)|base.B2i32(aH != 27) == qA {
		goto j4
	}
j5:
	qI = *(*int32)(unsafe.Add(a, uint32(b)))
	qJ = qI + 1
	if ej != 125 {
		ap = qJ
		goto a9
	}
	ep = qJ
j6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(ep) {
		ap = ep
		goto a9
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if base.B2i32(qK != 32)&base.B2i32(qK != 9) != 0 {
		ap = ep
		goto a9
	}
	ep = ep + 1
	goto j6
jK:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	qx = base.B2i32(ei == 39)
	if qx|base.B2i32(ei == 60)|base.B2i32(ei == 123) != 0 {
		goto jZ
	}
	goto jL
jM:
	qy = 157
	goto jN
j0:
	qz = 39
	goto j1
j2:
	ej = 62
	goto j3
j7:
	*(*int32)(unsafe.Add(a, uint32(b))) = j8
	BF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	kN = BF
	goto aV
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = jZ + 1
	ek = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	j0 = 65535
	b3 = 0
	el = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = b3
	if base.B2i32(ek < b3)|base.B2i32(uint32(f) <= uint32(el)) == b3 {
		goto j8
	}
	qC = el
	qD = 0
j9:
	j2 = j0
	fr = qC
	j3 = qD
	j4 = b3
cG:
	if uint32(f) <= uint32(fr) {
		j7 = b3
		goto cH
	}
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(fr))))
	if 9 < uint32((A9-48)&255) {
		j7 = b3
		goto cH
	}
	b4 = fr
	cE = b3
ka:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(b4) {
		goto cI
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if 9 < uint32((qE-48)&255) {
		goto cI
	}
	qF = b4 + 1
	j5 = cE*10 + qE - 48
	if uint32(j5) <= uint32(j2) {
		b4 = qF
		cE = j5
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 161
	em = qF
	en = j5
	eo = 0
W:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = en
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = em
	j7 = eo
cH:
	if j7 != 0 {
		goto kb
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if Bb != 0 {
		goto I
	}
	goto j5
j8:
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	switch A8 - 43 {
	case 0:
		goto kc
	default:
		j2 = j0
		fr = el
		j3 = b3
		j4 = b3
		goto cG
	case 2:
	}
	qB = 1
	qC = el + qB
	qD = qB
	goto j9
kc:
	j1 = 1
	j2 = j0 - ek
	fr = el + j1
	j3 = j1
	j4 = j1
	goto cG
cI:
	j6 = 1
	qG = 0
	if base.B2i32(j3 == qG)|base.B2i32(ek < qG) != 0 {
		em = b4
		en = cE
		eo = j6
		goto W
	}
	if cE == 0 {
		goto kd
	}
	if j4 != 0 {
		goto ke
	}
	if ek < cE {
		goto kf
	}
	em = b4
	en = ek - cE + 1
	eo = j6
	goto W
kd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 126
	qH = 0
	em = b4
	en = qH
	eo = qH
	goto W
ke:
	em = b4
	en = ek + cE
	eo = j6
	goto W
kf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 115
	em = b4
	en = cE
	eo = 0
	goto W
kb:
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if uint32(j8) < uint32(f) {
		goto kg
	}
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 157
	goto I
kg:
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(j8))))
	if ej == Ba {
		goto j7
	}
	goto kh
ki:
	if cI == 0 {
		goto I
	}
	q3 = -2147221504
	if ej == 125 {
		goto kj
	}
	q4 = -2145320960
kk:
	if aH == 28 {
		goto kl
	}
	q5 = q4
km:
	*(*int32)(unsafe.Add(a, uint32(d))) = q5
	goto aQ
a9:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	if uint32(f) <= uint32(ap) {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ap
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ap - Bc
	qM = 0
	if base.B2i32(cz == qM)|base.B2i32(hc == 42) == qM {
		goto ko
	}
	if hc == 42 {
		goto cJ
	}
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 9 < uint32((Bz-48)&255) {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	cH = ap
	cI = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	goto ki
kn:
	if hc != 42 {
		goto kp
	}
	qL = 160
kq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = qL
	cH = ap
	cI = 0
	goto u
kp:
	qL = 162
	goto kq
aC:
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if uint32(q0+128) < uint32(bn) {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bn - q0
	if hc == 42 {
		cH = bn
		cI = 1
		goto u
	}
	BD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if BD == bn {
		goto ks
	}
	if ej != 125 {
		es = bn
		goto ba
	}
	er = bn
kt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(er) {
		es = er
		goto ba
	}
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if base.B2i32(q1 != 32)&base.B2i32(q1 != 9) != 0 {
		es = er
		goto ba
	}
	er = er + 1
	goto kt
ku:
	bn = bm + 1
	goto aC
ko:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32(bl) < 192 {
		cF = bl
		goto X
	}
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	fs = Bd & 63
	if bl&32 == 0 {
		goto kv
	}
	if bl&16 == 0 {
		goto kw
	}
	if bl&8 == 0 {
		goto kx
	}
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	j9 = 63
	qO = Bh & j9
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	qP = Bi & j9
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	qQ = Bj & j9
	if bl&4 == 0 {
		goto ky
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+5)))
	cF = Bk&63 | (bl<<30&1073741824 | fs<<24 | qQ<<18 | qP<<12 | qO<<6)
X:
	Bl = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cF)>>6)&33554430)+uint32(_consts[60]))))
	Bm = int32(*(*uint16)(unsafe.Add(a, uint32(Bl<<8+11004208+cF&127<<1))))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(Bm*12)+uint32(_consts[61]))))
	if qR != 13 {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	cH = ap
	cI = 0
	goto u
kv:
	cF = bl<<6&1984 | fs
	goto X
kw:
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	cF = Be&63 | (bl<<12&61440 | fs<<6)
	goto X
kx:
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+3)))
	qN = 63
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+2)))
	cF = Bf&qN | (bl<<18&1835008 | fs<<12 | Bg&qN<<6)
	goto X
ky:
	cF = bl<<24&50331648 | fs<<18 | qQ<<12 | qP<<6 | qO
	goto X
kz:
	qS = cF
	qT = qR
	ka = ap
kA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qU = qT & 255
	if base.B2i32(qU == 13)|base.B2i32(qS == 95) == 0 {
		goto kB
	}
kC:
	bm = ka
kD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hd = bm + 1
	if uint32(f) <= uint32(hd) {
		goto ku
	}
	kb = int32(*(*int8)(unsafe.Add(a, uint32(hd))))
	if kb < -64 {
		bm = hd
		goto kD
	}
	bN = kb & 255
	if uint32(kb) < 4294967232 {
		cG = bN
		goto Y
	}
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(bm+2))))
	ft = Bo & 63
	if bN&32 == 0 {
		cG = ft | bN<<6&1984
		goto Y
	}
	if bN&16 == 0 {
		goto kE
	}
	if bN&8 == 0 {
		goto kF
	}
	qW = 4
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(bm+5))))
	kc = 63
	qX = Bs & kc
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(bm+3))))
	qY = Bt & kc
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(bm+qW))))
	qZ = Bu & kc
	if bN&qW == 0 {
		cG = qX | (bN<<24&50331648 | ft<<18 | qY<<12 | qZ<<6)
		goto Y
	}
	xN = 6
	Bv = int32(*(*uint8)(unsafe.Add(a, uint32(bm+xN))))
	cG = Bv&63 | (bN<<30&1073741824 | ft<<24 | qY<<18 | qZ<<12 | qX<<(uint(xN)%32))
Y:
	Bw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cG)>>6)&33554430)+uint32(_consts[60]))))
	Bx = int32(*(*uint16)(unsafe.Add(a, uint32(Bw<<8+11004208+cG&127<<1))))
	By = int32(*(*uint8)(unsafe.Add(a, uint32(Bx*12)+uint32(_consts[61]))))
	qS = cG
	qT = By
	ka = hd
	goto kA
kB:
	Bn = *(*int32)(unsafe.Add(a, uint32(qU<<2)+uint32(_consts[62])))
	if Bn != 1 {
		bn = ka
		goto aC
	}
	goto kC
kE:
	Bp = int32(*(*uint8)(unsafe.Add(a, uint32(bm+3))))
	cG = Bp&63 | (bN<<12&61440 | ft<<6)
	goto Y
kF:
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(bm+4))))
	qV = 63
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(bm+3))))
	cG = Bq&qV | (bN<<18&1835008 | ft<<12 | Br&qV<<6)
	goto Y
cJ:
	eq = ap
kG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(eq) {
		bn = eq
		goto aC
	}
	BA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(BA+BB))))
	if BC&16 == 0 {
		bn = eq
		goto aC
	}
	eq = eq + 1
	goto kG
kr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 148
	cH = bn
	cI = 0
	goto u
ks:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 162
	cH = bn
	cI = 0
	goto u
ba:
	if uint32(es) < uint32(f) {
		goto kH
	}
kI:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 142
	cH = es
	cI = 0
	goto u
kJ:
	q2 = 1
	cH = es + q2
	cI = q2
	goto u
kH:
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	if ej == BE {
		goto kJ
	}
	goto kI
kj:
	q4 = q3
	goto kk
kl:
	q5 = q3
	goto km
hi:
	hf = d
	ke = T
	kf = 0
	kg = Y
	kh = q6
	goto ck
hj:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2145845248
	q8 = d + 4
	goto hk
hl:
	ra = S - 16
	goto hm
hn:
	fO = 122
	goto U
hg:
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(rb)
	goto hh
kK:
	ev = bb + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ev
	if uint32(f) <= uint32(ev) {
		cd = j
		ce = k
		cf = l
		cg = n
		bW = b
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = h
		cs = y
		goto i
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	switch r6 - 33 {
	case 0:
		goto b9
	default:
	case 5:
		goto ch
	case 6:
		eU = r6
		goto az
	case 7:
		goto g2
	case 9:
		goto b8
	case 10:
		goto kL
	case 12:
		goto kM
	case 15, 16, 17, 18, 19, 20, 21, 22, 23, 24:
		dB = -1
		goto cK
	case 27:
		goto gP
	case 28:
		goto b7
	case 29:
		goto b5
	case 34:
		goto g3
	case 47:
		goto kN
	case 49:
		goto kO
	}
cL:
	if S == 0 {
		goto kP
	}
	r7 = S + 16
	if uint32(r7) < uint32(iW) {
		aT = r7
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 184
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
ha:
	if rc == 63 {
		goto kK
	}
	if T&8192 == 0 {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2145779712
kR:
	c6 = d + 4
	c7 = T
	c8 = S
	c9 = Y
	da = X + 1
	db = 0
	dc = ak
	dd = aG
	de = aR
	df = aU
	dg = h
	dh = aV
	goto r
kQ:
	ki = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if !(65535 <= uint32(ki)) {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = ki + 1
		*(*int32)(unsafe.Add(a, uint32(d))) = ki - 2146959359
		goto kR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 197
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
hb:
	if hg != 42 {
		goto kS
	}
	rf = 160
kT:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = rf
	cL = aB
	b5 = 0
	goto t
kS:
	rf = 162
	goto kT
aD:
	ru = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if uint32(ru+128) < uint32(aZ) {
		goto kU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aZ - ru
	if hg == 42 {
		cL = aZ
		b5 = 1
		goto t
	}
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if Cj == aZ {
		goto kV
	}
	if uint32(aZ) < uint32(f) {
		goto kW
	}
kX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 142
	cL = aZ
	b5 = 0
	goto t
kY:
	aZ = bp + 1
	goto aD
hc:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32(bo) < 192 {
		cJ = bo
		goto Z
	}
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	fu = BT & 63
	if bo&32 == 0 {
		goto kZ
	}
	if bo&16 == 0 {
		goto k0
	}
	if bo&8 == 0 {
		goto k1
	}
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	kk = 63
	ri = BX & kk
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+3)))
	rj = BY & kk
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+2)))
	rk = BZ & kk
	if bo&4 == 0 {
		goto k2
	}
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+5)))
	cJ = B0&63 | (bo<<30&1073741824 | fu<<24 | rk<<18 | rj<<12 | ri<<6)
Z:
	B1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cJ)>>6)&33554430)+uint32(_consts[60]))))
	B2 = int32(*(*uint16)(unsafe.Add(a, uint32(B1<<8+11004208+cJ&127<<1))))
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(B2*12)+uint32(_consts[61]))))
	if rl != 13 {
		goto k3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	cL = aB
	b5 = 0
	goto t
kZ:
	cJ = bo<<6&1984 | fu
	goto Z
k0:
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+2)))
	cJ = BU&63 | (bo<<12&61440 | fu<<6)
	goto Z
k1:
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+3)))
	rh = 63
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+2)))
	cJ = BV&rh | (bo<<18&1835008 | fu<<12 | BW&rh<<6)
	goto Z
k2:
	cJ = bo<<24&50331648 | fu<<18 | rk<<12 | rj<<6 | ri
	goto Z
k3:
	rm = cJ
	rn = rl
	kl = aB
k4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ro = rn & 255
	if base.B2i32(ro == 13)|base.B2i32(rm == 95) == 0 {
		goto k5
	}
k6:
	bp = kl
k7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hh = bp + 1
	if uint32(f) <= uint32(hh) {
		goto kY
	}
	km = int32(*(*int8)(unsafe.Add(a, uint32(hh))))
	if km < -64 {
		bp = hh
		goto k7
	}
	bO = km & 255
	if uint32(km) < 4294967232 {
		cK = bO
		goto aa
	}
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+2))))
	fv = B4 & 63
	if bO&32 == 0 {
		cK = fv | bO<<6&1984
		goto aa
	}
	if bO&16 == 0 {
		goto k8
	}
	if bO&8 == 0 {
		goto k9
	}
	rq = 4
	B8 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+5))))
	kn = 63
	rr = B8 & kn
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+3))))
	rs = B9 & kn
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(bp+rq))))
	rt = Ca & kn
	if bO&rq == 0 {
		cK = rr | (bO<<24&50331648 | fv<<18 | rs<<12 | rt<<6)
		goto aa
	}
	xO = 6
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(bp+xO))))
	cK = Cb&63 | (bO<<30&1073741824 | fv<<24 | rs<<18 | rt<<12 | rr<<(uint(xO)%32))
aa:
	Cc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cK)>>6)&33554430)+uint32(_consts[60]))))
	Cd = int32(*(*uint16)(unsafe.Add(a, uint32(Cc<<8+11004208+cK&127<<1))))
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(Cd*12)+uint32(_consts[61]))))
	rm = cK
	rn = Ce
	kl = hh
	goto k4
k5:
	B3 = *(*int32)(unsafe.Add(a, uint32(ro<<2)+uint32(_consts[62])))
	if B3 != 1 {
		aZ = kl
		goto aD
	}
	goto k6
k8:
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+3))))
	cK = B5&63 | (bO<<12&61440 | fv<<6)
	goto aa
k9:
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+4))))
	rp = 63
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+3))))
	cK = B6&rp | (bO<<18&1835008 | fv<<12 | B7&rp<<6)
	goto aa
cj:
	et = aB
la:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(et) {
		aZ = et
		goto aD
	}
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(Cg+Ch))))
	if Ci&16 == 0 {
		aZ = et
		goto aD
	}
	et = et + 1
	goto la
kU:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 148
	cL = aZ
	b5 = 0
	goto t
kV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 162
	cL = aZ
	b5 = 0
	goto t
lb:
	rv = 1
	cL = aZ + rv
	b5 = rv
	goto t
kW:
	Ck = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if 0 == Ck {
		goto lb
	}
	goto kX
cM:
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	Cx = *(*int32)(unsafe.Add(a, uint32(b)))
	lC = Cx - 1
	goto ca
hd:
	if b5 == 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	rw = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= uint32(rw) {
		goto cb
	}
	Cl = int32(*(*uint8)(unsafe.Add(a, uint32(rw))))
	if Cl != 58 {
		goto cb
	}
	rx = 0
	Cm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	ry = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	ko = 11083872
	fw = rx
	b6 = rx
lc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if b6 != 136 {
		goto ld
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 195
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
le:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = fw
	bP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[63])))
	rF = 0
	if zA|base.B2i32(int32(1)<<(uint(fw)%32)&127756 == rF) == rF {
		goto lf
	}
	if bP == -2147352576 {
		goto b5
	}
	if bP == -2145255424 {
		goto cN
	}
	if bP == -2145189888 {
		goto b7
	}
	if bP == -2145124352 {
		goto b9
	}
	if base.B2i32(bP == -2145058816)|base.B2i32(bP == -2144993280) != 0 {
		goto cM
	}
	if bP == -2144927744 {
		goto b8
	}
	if bP == -2144862208 {
		goto cM
	}
	if bP == -1879113728 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 189
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
ld:
	rz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[64])))
	if rz == ry {
		goto lg
	}
lh:
	rE = 1
	ko = ko + rz + rE
	fw = fw + rE
	b6 = b6 + 8
	goto lc
lg:
	kp = Cm
	kq = ko
	kr = ry
li:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if kr == 0 {
		goto lj
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(kp))))
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(kq))))
	if rA != rB {
		goto lk
	}
	ks = 1
	kp = kp + ks
	kq = kq + ks
	kr = kr - ks
	goto li
cO:
	if rD == 0 {
		goto le
	}
	goto lh
ll:
	rD = rC
	goto cO
lj:
	rD = 0
	goto cO
lk:
	if uint32(rB) < uint32(rA) {
		goto lm
	}
	rC = -1
ln:
	goto ll
lm:
	rC = 1
	goto ln
lf:
	hi = 198
	if b6 == 72 {
		goto lo
	}
	rG = 128
lp:
	if b6 == 24 {
		goto lq
	}
	rH = rG
lr:
	if b6 == 64 {
		goto ls
	}
	rI = rH
lt:
	if b6 == 16 {
		goto lu
	}
	rJ = rI
lv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = rJ
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
lo:
	rG = hi
	goto lp
lq:
	rH = hi
	goto lr
ls:
	rI = hi
	goto lt
lu:
	rJ = hi
	goto lv
cN:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2145255424
	Cn = *(*int32)(unsafe.Add(a, uint32(b)))
	rK = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Cn + rK
	kt = X + rK
	rL = 0
	switch fw - 14 {
	case 0, 2:
	default:
		c6 = d + 4
		c7 = T
		c8 = S
		c9 = Y
		da = kt
		db = rL
		dc = ak
		dd = aG
		de = aR
		df = aU
		dg = h
		dh = aV
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -2147352576
	if S == 0 {
		goto lw
	}
	rM = S + 16
	if uint32(rM) < uint32(iW) {
		e2 = rM
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 184
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
lw:
	Co = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	e2 = Co
	goto bY
lx:
	Cp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	rP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	fx = 11084288
	ku = 11084240
	bQ = 0
ly:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bQ != 9 {
		goto lz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 160
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
he:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(rN))))
	if base.B2i32(rO == 41)|base.B2i32(rO == 58) != 0 {
		goto lx
	}
	goto hf
lA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = bQ
	fy = *(*int32)(unsafe.Add(a, uint32(b)))
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	if Cq != 58 {
		eu = fy
		goto bb
	}
	hj = fy + 1
	if uint32(f) <= uint32(hj) {
		eu = fy
		goto bb
	}
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	if Cr != 41 {
		eu = fy
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = hj
	eu = hj
bb:
	if 1 < uint32(bQ) {
		goto cP
	}
	Cs = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if Cs == 58 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 166
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
lz:
	rQ = *(*int32)(unsafe.Add(a, uint32(fx)))
	if rQ == rP {
		goto lB
	}
lC:
	rV = 1
	fx = fx + 12
	ku = ku + rQ + rV
	bQ = bQ + rV
	goto ly
lB:
	kv = Cp
	kw = ku
	kx = rP
lD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if kx == 0 {
		goto lE
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	if rR != rS {
		goto lF
	}
	ky = 1
	kv = kv + ky
	kw = kw + ky
	kx = kx - ky
	goto lD
cQ:
	if rU == 0 {
		goto lA
	}
	goto lC
lG:
	rU = rT
	goto cQ
lE:
	rU = 0
	goto cQ
lF:
	if uint32(rS) < uint32(rR) {
		goto lH
	}
	rT = -1
lI:
	goto lG
lH:
	rT = 1
	goto lI
cP:
	*(*int32)(unsafe.Add(a, uint32(b))) = eu + 1
	Ct = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if Ct == 58 {
		goto lJ
	}
	r0 = 4
	Cw = *(*int32)(unsafe.Add(a, uint32(fx+r0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Cw
	r1 = ak
	r2 = aG
	r3 = aR
	r4 = aV
	r5 = d + r0
lK:
	c6 = r5
	c7 = T
	c8 = S
	c9 = Y
	da = X
	db = base.B2i32(bQ == 2)
	dc = r1
	dd = r2
	de = r3
	df = d
	dg = h
	dh = r4
	goto r
lJ:
	rW = *(*int32)(unsafe.Add(a, uint32(fx+4)))
	if 2 <= uint32(bQ) {
		goto lL
	}
	rX = 0
lM:
	Cu = base.B2i32(uint32(bQ-2) < 3)
	if uint32(bQ-2) < 3 {
		goto lN
	}
	rY = rW + rX
lO:
	*(*int32)(unsafe.Add(a, uint32(d))) = rY
	if uint32(bQ-2) < 3 {
		goto lP
	}
	rZ = aG
lQ:
	Cv = *(*int32)(unsafe.Add(a, uint32(b)))
	r1 = 1
	r2 = rZ
	r3 = d + 4
	r4 = Cv
	r5 = d + 8
	goto lK
lL:
	rX = 65536
	goto lM
lN:
	rY = -2144796672
	goto lO
lP:
	rZ = rW
	goto lQ
cK:
	kF = 65535
	b7 = 0
	ex = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = b7
	if base.B2i32(dB < b7)|base.B2i32(uint32(f) <= uint32(ex)) == b7 {
		goto lR
	}
	sr = ex
	ss = 0
lS:
	kH = kF
	fB = sr
	kI = ss
	kJ = b7
cR:
	if uint32(f) <= uint32(fB) {
		kM = b7
		goto cS
	}
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	if 9 < uint32((C8-48)&255) {
		kM = b7
		goto cS
	}
	b8 = fB
	cQ = b7
lT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(b8) {
		goto cT
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if 9 < uint32((st-48)&255) {
		goto cT
	}
	su = b8 + 1
	kK = cQ*10 + st - 48
	if uint32(kK) <= uint32(kH) {
		b8 = su
		cQ = kK
		goto lT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 161
	ey = su
	ez = kK
	eA = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ez
	*(*int32)(unsafe.Add(a, uint32(b))) = ey
	kM = eA
cS:
	if kM == 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	sx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if sx < 0 {
		goto lU
	}
	sy = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= uint32(sy) {
		cd = j
		ce = k
		cf = l
		cg = n
		bW = b
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = h
		cs = y
		goto i
	}
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(sy))))
	if C9 != 41 {
		cd = j
		ce = k
		cf = l
		cg = n
		bW = b
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = h
		cs = y
		goto i
	}
	kN = sx
	goto aV
cU:
	C6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	dB = C6
	goto cK
kL:
	if 2 <= f-ev {
		goto lV
	}
lW:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 129
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
kO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 0
	kE = bb + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = kE
	if uint32(kE) < uint32(f) {
		goto lX
	}
lY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 158
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
kN:
	kz = bb + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = kz
	if uint32(f) <= uint32(kz) {
		cd = j
		ce = k
		cf = l
		cg = n
		bW = b
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = h
		cs = y
		goto i
	}
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	switch CA - 60 {
	case 0:
		eU = 62
		goto az
	case 1:
		goto lZ
	case 2:
		goto ch
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 141
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
kM:
	if f-ev < 2 {
		goto cL
	}
	Cy = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+2)))
	if uint32((Cy-48)&255) < 10 {
		goto cU
	}
	goto cL
kP:
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	aT = Cz
	goto bZ
lZ:
	r8 = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = r8 + 1
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(r8))))
	if uint32(f) <= uint32(aC) {
		goto l0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aC
	CB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aC - CB
	sa = 0
	if base.B2i32(cz == sa)|base.B2i32(hk == 42) == sa {
		goto l1
	}
	if hk == 42 {
		goto cV
	}
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if 9 < uint32((CY-48)&255) {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	cO = aC
	cP = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = cO
	if cP == 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147221504
	goto aQ
l0:
	if hk != 42 {
		goto l2
	}
	r9 = 160
l3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = r9
	cO = aC
	cP = 0
	goto v
l2:
	r9 = 162
	goto l3
aE:
	so = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if uint32(so+128) < uint32(a0) {
		goto l4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a0 - so
	if hk == 42 {
		cO = a0
		cP = 1
		goto v
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if C2 == a0 {
		goto l5
	}
	if uint32(a0) < uint32(f) {
		goto l6
	}
l7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 142
	cO = a0
	cP = 0
	goto v
l8:
	a0 = br + 1
	goto aE
l1:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if uint32(bq) < 192 {
		cM = bq
		goto ac
	}
	CC = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	fz = CC & 63
	if bq&32 == 0 {
		goto l9
	}
	if bq&16 == 0 {
		goto ma
	}
	if bq&8 == 0 {
		goto mb
	}
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	kA = 63
	sc = CG & kA
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+3)))
	sd = CH & kA
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+2)))
	se = CI & kA
	if bq&4 == 0 {
		goto mc
	}
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+5)))
	cM = CJ&63 | (bq<<30&1073741824 | fz<<24 | se<<18 | sd<<12 | sc<<6)
ac:
	CK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cM)>>6)&33554430)+uint32(_consts[60]))))
	CL = int32(*(*uint16)(unsafe.Add(a, uint32(CK<<8+11004208+cM&127<<1))))
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(CL*12)+uint32(_consts[61]))))
	if sf != 13 {
		goto md
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	cO = aC
	cP = 0
	goto v
l9:
	cM = bq<<6&1984 | fz
	goto ac
ma:
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+2)))
	cM = CD&63 | (bq<<12&61440 | fz<<6)
	goto ac
mb:
	CE = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+3)))
	sb = 63
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+2)))
	cM = CE&sb | (bq<<18&1835008 | fz<<12 | CF&sb<<6)
	goto ac
mc:
	cM = bq<<24&50331648 | fz<<18 | se<<12 | sd<<6 | sc
	goto ac
md:
	sg = cM
	sh = sf
	kB = aC
me:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	si = sh & 255
	if base.B2i32(si == 13)|base.B2i32(sg == 95) == 0 {
		goto mf
	}
mg:
	br = kB
mh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hl = br + 1
	if uint32(f) <= uint32(hl) {
		goto l8
	}
	kC = int32(*(*int8)(unsafe.Add(a, uint32(hl))))
	if kC < -64 {
		br = hl
		goto mh
	}
	bR = kC & 255
	if uint32(kC) < 4294967232 {
		cN = bR
		goto ad
	}
	CN = int32(*(*uint8)(unsafe.Add(a, uint32(br+2))))
	fA = CN & 63
	if bR&32 == 0 {
		cN = fA | bR<<6&1984
		goto ad
	}
	if bR&16 == 0 {
		goto mi
	}
	if bR&8 == 0 {
		goto mj
	}
	sk = 4
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(br+5))))
	kD = 63
	sl = CR & kD
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(br+3))))
	sm = CS & kD
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(br+sk))))
	sn = CT & kD
	if bR&sk == 0 {
		cN = sl | (bR<<24&50331648 | fA<<18 | sm<<12 | sn<<6)
		goto ad
	}
	xP = 6
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(br+xP))))
	cN = CU&63 | (bR<<30&1073741824 | fA<<24 | sm<<18 | sn<<12 | sl<<(uint(xP)%32))
ad:
	CV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cN)>>6)&33554430)+uint32(_consts[60]))))
	CW = int32(*(*uint16)(unsafe.Add(a, uint32(CV<<8+11004208+cN&127<<1))))
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(CW*12)+uint32(_consts[61]))))
	sg = cN
	sh = CX
	kB = hl
	goto me
mf:
	CM = *(*int32)(unsafe.Add(a, uint32(si<<2)+uint32(_consts[62])))
	if CM != 1 {
		a0 = kB
		goto aE
	}
	goto mg
mi:
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(br+3))))
	cN = CO&63 | (bR<<12&61440 | fA<<6)
	goto ad
mj:
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(br+4))))
	sj = 63
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(br+3))))
	cN = CP&sj | (bR<<18&1835008 | fA<<12 | CQ&sj<<6)
	goto ad
cV:
	ew = aC
mk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(ew) {
		a0 = ew
		goto aE
	}
	CZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	C1 = int32(*(*uint8)(unsafe.Add(a, uint32(CZ+C0))))
	if C1&16 == 0 {
		a0 = ew
		goto aE
	}
	ew = ew + 1
	goto mk
l4:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 148
	cO = a0
	cP = 0
	goto v
l5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 162
	cO = a0
	cP = 0
	goto v
ml:
	sp = 1
	cO = a0 + sp
	cP = sp
	goto v
l6:
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if 41 == C3 {
		goto ml
	}
	goto l7
lX:
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(kE))))
	if C4 == 41 {
		kN = 0
		goto aV
	}
	goto lY
lV:
	C5 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+2)))
	if uint32((C5-48)&255) < 10 {
		goto cU
	}
	goto lW
lR:
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	switch C7 - 43 {
	case 0:
		goto mm
	default:
		kH = kF
		fB = ex
		kI = b7
		kJ = b7
		goto cR
	case 2:
	}
	sq = 1
	sr = ex + sq
	ss = sq
	goto lS
mm:
	kG = 1
	kH = kF - dB
	fB = ex + kG
	kI = kG
	kJ = kG
	goto cR
cT:
	kL = 1
	sv = 0
	if base.B2i32(kI == sv)|base.B2i32(dB < sv) != 0 {
		ey = b8
		ez = cQ
		eA = kL
		goto ab
	}
	if cQ == 0 {
		goto mn
	}
	if kJ != 0 {
		goto mo
	}
	if dB < cQ {
		goto mp
	}
	ey = b8
	ez = dB - cQ + 1
	eA = kL
	goto ab
mn:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 126
	sw = 0
	ey = b8
	ez = sw
	eA = sw
	goto ab
mo:
	ey = b8
	ez = dB + cQ
	eA = kL
	goto ab
mp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 115
	ey = b8
	ez = cQ
	eA = 0
	goto ab
lU:
	fO = 115
	goto U
g8:
	if hm != 42 {
		goto mq
	}
	sD = 160
mr:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = sD
	cT = aD
	cU = 0
	goto s
mq:
	sD = 162
	goto mr
aF:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if uint32(sS+128) < uint32(a1) {
		goto ms
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a1 - sS
	if hm == 42 {
		cT = a1
		cU = 1
		goto s
	}
	DC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if DC == a1 {
		goto mt
	}
	if uint32(a1) < uint32(f) {
		goto mu
	}
mv:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 142
	cT = a1
	cU = 0
	goto s
mw:
	a1 = bt + 1
	goto aF
g9:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if uint32(bs) < 192 {
		cR = bs
		goto ae
	}
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	fC = Dc & 63
	if bs&32 == 0 {
		goto mx
	}
	if bs&16 == 0 {
		goto my
	}
	if bs&8 == 0 {
		goto mz
	}
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	kO = 63
	sG = Dg & kO
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+3)))
	sH = Dh & kO
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	sI = Di & kO
	if bs&4 == 0 {
		goto mA
	}
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+5)))
	cR = Dj&63 | (bs<<30&1073741824 | fC<<24 | sI<<18 | sH<<12 | sG<<6)
ae:
	Dk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cR)>>6)&33554430)+uint32(_consts[60]))))
	Dl = int32(*(*uint16)(unsafe.Add(a, uint32(Dk<<8+11004208+cR&127<<1))))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(Dl*12)+uint32(_consts[61]))))
	if sJ != 13 {
		goto mB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	cT = aD
	cU = 0
	goto s
mx:
	cR = bs<<6&1984 | fC
	goto ae
my:
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	cR = Dd&63 | (bs<<12&61440 | fC<<6)
	goto ae
mz:
	De = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+3)))
	sF = 63
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+2)))
	cR = De&sF | (bs<<18&1835008 | fC<<12 | Df&sF<<6)
	goto ae
mA:
	cR = bs<<24&50331648 | fC<<18 | sI<<12 | sH<<6 | sG
	goto ae
mB:
	sK = cR
	sL = sJ
	kP = aD
mC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sM = sL & 255
	if base.B2i32(sM == 13)|base.B2i32(sK == 95) == 0 {
		goto mD
	}
mE:
	bt = kP
mF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hn = bt + 1
	if uint32(f) <= uint32(hn) {
		goto mw
	}
	kQ = int32(*(*int8)(unsafe.Add(a, uint32(hn))))
	if kQ < -64 {
		bt = hn
		goto mF
	}
	bS = kQ & 255
	if uint32(kQ) < 4294967232 {
		cS = bS
		goto af
	}
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(bt+2))))
	fD = Dn & 63
	if bS&32 == 0 {
		cS = fD | bS<<6&1984
		goto af
	}
	if bS&16 == 0 {
		goto mG
	}
	if bS&8 == 0 {
		goto mH
	}
	sO = 4
	Dr = int32(*(*uint8)(unsafe.Add(a, uint32(bt+5))))
	kR = 63
	sP = Dr & kR
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(bt+3))))
	sQ = Ds & kR
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(bt+sO))))
	sR = Dt & kR
	if bS&sO == 0 {
		cS = sP | (bS<<24&50331648 | fD<<18 | sQ<<12 | sR<<6)
		goto af
	}
	xQ = 6
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(bt+xQ))))
	cS = Du&63 | (bS<<30&1073741824 | fD<<24 | sQ<<18 | sR<<12 | sP<<(uint(xQ)%32))
af:
	Dv = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cS)>>6)&33554430)+uint32(_consts[60]))))
	Dw = int32(*(*uint16)(unsafe.Add(a, uint32(Dv<<8+11004208+cS&127<<1))))
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(Dw*12)+uint32(_consts[61]))))
	sK = cS
	sL = Dx
	kP = hn
	goto mC
mD:
	Dm = *(*int32)(unsafe.Add(a, uint32(sM<<2)+uint32(_consts[62])))
	if Dm != 1 {
		a1 = kP
		goto aF
	}
	goto mE
mG:
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(bt+3))))
	cS = Do&63 | (bS<<12&61440 | fD<<6)
	goto af
mH:
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(bt+4))))
	sN = 63
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(bt+3))))
	cS = Dp&sN | (bS<<18&1835008 | fD<<12 | Dq&sN<<6)
	goto af
ci:
	eB = aD
mI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(eB) {
		a1 = eB
		goto aF
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	DB = int32(*(*uint8)(unsafe.Add(a, uint32(Dz+DA))))
	if DB&16 == 0 {
		a1 = eB
		goto aF
	}
	eB = eB + 1
	goto mI
ms:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 148
	cT = a1
	cU = 0
	goto s
mt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 162
	cT = a1
	cU = 0
	goto s
mJ:
	sT = 1
	cT = a1 + sT
	cU = sT
	goto s
mu:
	DD = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if 41 == DD {
		goto mJ
	}
	goto mv
g4:
	DE = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if DE == 255 {
		goto mK
	}
	sU = d
mL:
	b9 = sU
	goto g5
mK:
	sU = kS
	goto mL
cW:
	if uint32(hr) < uint32(f) {
		goto mM
	}
mN:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 139
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
g6:
	sV = 0
	kV = sV
	ho = sV
mO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sW = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[65])))
	if sW == 0 {
		goto mP
	}
	if kU != sW {
		goto mQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[66])))
	if kW != 0 {
		goto mR
	}
mP:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 182
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
mR:
	*(*int32)(unsafe.Add(a, uint32(b9))) = -2147024896
	DF = *(*int32)(unsafe.Add(a, uint32(b)))
	hp = DF
cX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hq = hp + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = hq
	if uint32(f) <= uint32(hq) {
		goto mS
	}
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	if kW != DG {
		hp = hq
		goto cX
	}
	eD = hp + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	if uint32(eD) < uint32(f) {
		goto mT
	}
mU:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = eD - eC
	DI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	sX = eC - DI
	*(*int32)(unsafe.Add(a, uint32(b9)+16)) = sX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = sX
	hr = eD
	s0 = b9 + 20
	goto cW
mQ:
	kV = kV + 1
	ho = ho + 4
	goto mO
mS:
	*(*int32)(unsafe.Add(a, uint32(b))) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 181
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
mT:
	DH = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if kW == DH {
		hp = eD
		goto cX
	}
	goto mU
cg:
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = kX
	hr = eE
	s0 = b9 + 16
	goto cW
mV:
	kY = 1
	DN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	s2 = 0
	*(*int32)(unsafe.Add(a, uint32(s1)+8)) = s2
	s3 = hr + kY
	*(*int32)(unsafe.Add(a, uint32(b))) = s3
	*(*int32)(unsafe.Add(a, uint32(s1)+4)) = s3 - DN
	s6 = s0
	s7 = X
	s8 = a4 - kY
	s9 = kY
	ta = s2
	goto cf
mM:
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	if DM == 41 {
		goto mV
	}
	goto mN
gV:
	DP = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	switch DP - 43 {
	case 0:
		goto mW
	default:
		k2 = k0
		fE = eG
		k3 = ca
		k4 = ca
		goto cc
	case 2:
	}
	tc = 1
	td = eG + tc
	te = tc
	goto gW
mW:
	k1 = 1
	k2 = k0 - eF
	fE = eG + k1
	k3 = k1
	k4 = k1
	goto cc
ce:
	k6 = 1
	th = 0
	if base.B2i32(k3 == th)|base.B2i32(eF < th) != 0 {
		eH = cb
		eI = cV
		eJ = k6
		goto V
	}
	if cV == 0 {
		goto mX
	}
	if k4 != 0 {
		goto mY
	}
	if eF < cV {
		goto mZ
	}
	eH = cb
	eI = eF - cV + 1
	eJ = k6
	goto V
mX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 126
	ti = 0
	eH = cb
	eI = ti
	eJ = ti
	goto V
mY:
	eH = cb
	eI = eF + cV
	eJ = k6
	goto V
mZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 115
	eH = cb
	eI = cV
	eJ = 0
	goto V
gY:
	DR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if !(DR <= 0) {
		*(*int32)(unsafe.Add(a, uint32(d))) = -2146304000
		DS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		DT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = DT
		DU = *(*int32)(unsafe.Add(a, uint32(b)))
		tj = DU - DS - 2
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = tj
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = tj
		lS = d + 12
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 115
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
aU:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if base.B2i32(ln != 82)|base.B2i32(f-dD < 2) == 0 {
		goto m0
	}
	tB = 1
	tC = 0
	if ln == 60 {
		hv = tB
		hw = tC
		eP = 62
		goto bc
	}
	if ln != 39 {
		goto cY
	}
	hv = tB
	hw = tC
	eP = 39
bc:
	tD = *(*int32)(unsafe.Add(a, uint32(b)))
	tE = tD + 1
	if eP != 125 {
		aq = tE
		goto bd
	}
	eQ = tE
m1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(eQ) {
		aq = eQ
		goto bd
	}
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if base.B2i32(tF != 32)&base.B2i32(tF != 9) != 0 {
		aq = eQ
		goto bd
	}
	eQ = eQ + 1
	goto m1
cZ:
	eK = *(*int32)(unsafe.Add(a, uint32(b)))
	if tn != 0 {
		dD = eK
		goto aU
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+7)))
	if hs == 41 {
		dD = eK
		goto aU
	}
	DW = base.B2i32(hs == 62)
	if hs == 62 {
		goto m2
	}
	ht = eK + 7
m3:
	*(*int32)(unsafe.Add(a, uint32(b))) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = 0
	if hs == 62 {
		goto m4
	}
	to = 7
m5:
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(eK+to))))
	if DX != 61 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ht + 1
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(ht)+1)))
	if uint32((DY-58)&255) < 246 {
		goto m
	}
	ld = -1
	tp = 1000
	cW = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = cW
	if 1|base.B2i32(uint32(f) <= uint32(eL)) == cW {
		goto m6
	}
	tr = eL
	ts = 0
m7:
	lf = tp
	fF = tr
	lg = ts
	lh = cW
c0:
	if uint32(f) <= uint32(fF) {
		lk = cW
		goto c1
	}
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if 9 < uint32((D0-48)&255) {
		lk = cW
		goto c1
	}
	cc = fF
	cX = cW
m8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(cc) {
		goto c2
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if 9 < uint32((tt-48)&255) {
		goto c2
	}
	tu = cc + 1
	li = cX*10 + tt - 48
	if uint32(li) <= uint32(lf) {
		cc = tu
		cX = li
		goto m8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 179
	eM = tu
	eN = li
	eO = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = eN
	*(*int32)(unsafe.Add(a, uint32(b))) = eM
	lk = eO
c1:
	if lk == 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= uint32(dC) {
		goto m
	}
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if D1 == 46 {
		goto m9
	}
	tz = 0
na:
	*(*int32)(unsafe.Add(a, uint32(d))) = -2146107392
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = DW
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = tz
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D7
	lS = d + 16
	goto aR
nb:
	tn = tm
	goto cZ
g0:
	tn = 0
	goto cZ
g1:
	if uint32(tl) < uint32(tk) {
		goto nc
	}
	tm = -1
nd:
	goto nb
nc:
	tm = 1
	goto nd
m2:
	ht = eK + 8
	goto m3
m4:
	to = 8
	goto m5
m6:
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	switch DZ - 43 {
	case 0:
		goto ne
	default:
		lf = tp
		fF = eL
		lg = cW
		lh = cW
		goto c0
	case 2:
	}
	tq = 1
	tr = eL + tq
	ts = tq
	goto m7
ne:
	le = 1
	lf = 1001
	fF = eL + le
	lg = le
	lh = le
	goto c0
c2:
	lj = 1
	if base.B2i32(lg == 0)|1 != 0 {
		eM = cc
		eN = cX
		eO = lj
		goto ag
	}
	if cX == 0 {
		goto nf
	}
	if lh != 0 {
		goto ng
	}
	if ld < cX {
		goto nh
	}
	eM = cc
	eN = ld - cX + 1
	eO = lj
	goto ag
nf:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 126
	tv = 0
	eM = cc
	eN = tv
	eO = tv
	goto ag
ng:
	eM = cc
	eN = ld + cX
	eO = lj
	goto ag
nh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 115
	eM = cc
	eN = cX
	eO = 0
	goto ag
m9:
	ll = dC + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ll
	if uint32(f) <= uint32(ll) {
		goto m
	}
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(ll))))
	if 9 < uint32((D2-48)&255) {
		goto m
	}
	hu = dC + 2
	*(*int32)(unsafe.Add(a, uint32(b))) = hu
	if uint32(f) <= uint32(hu) {
		goto m
	}
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+1)))
	tw = D3 * 10
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(hu))))
	if 9 < uint32((D4-48)&255) {
		goto ni
	}
	tx = dC + 3
	*(*int32)(unsafe.Add(a, uint32(b))) = tx
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+2)))
	lm = tx
	ty = tw + D5 - 528
nj:
	if uint32(f) <= uint32(lm) {
		goto m
	}
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	if D6 != 41 {
		goto m
	}
	tz = ty
	goto na
ni:
	lm = hu
	ty = tw - 480
	goto nj
cY:
	lo = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dD - lo
	hv = lo
	hw = lo
	eP = 41
	goto bc
m0:
	D8 = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+1)))
	if D8 != 38 {
		goto cY
	}
	tA = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = dD + tA
	hv = 0
	hw = tA
	eP = 41
	goto bc
nk:
	if c1 == 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	if hv == 0 {
		goto nl
	}
	if hw == 0 {
		goto gM
	}
	lt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if hz != 6 {
		goto c3
	}
	lu = lt
	lv = 8875873
	lw = 6
nm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if lw == 0 {
		goto nn
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(lv))))
	if tY != tZ {
		goto no
	}
	lx = 1
	lu = lu + lx
	lv = lv + lx
	lw = lw - lx
	goto nm
bd:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(tD))))
	if uint32(f) <= uint32(aq) {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = aq
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = aq - D9
	tH = 0
	if base.B2i32(cz == tH)|base.B2i32(hx == 42) == tH {
		goto nq
	}
	if hx == 42 {
		goto c4
	}
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if 9 < uint32((Ew-48)&255) {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	c0 = aq
	c1 = 0
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = c0
	goto nk
np:
	if hx != 42 {
		goto nr
	}
	tG = 160
ns:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = tG
	c0 = aq
	c1 = 0
	goto w
nr:
	tG = 162
	goto ns
aG:
	tV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if uint32(tV+128) < uint32(bw) {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bw - tV
	if hx == 42 {
		c0 = bw
		c1 = 1
		goto w
	}
	EA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if EA == bw {
		goto nu
	}
	if eP != 125 {
		eT = bw
		goto be
	}
	eS = bw
nv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(eS) {
		eT = eS
		goto be
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	if base.B2i32(tW != 32)&base.B2i32(tW != 9) != 0 {
		eT = eS
		goto be
	}
	eS = eS + 1
	goto nv
nw:
	bw = bv + 1
	goto aG
nq:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if uint32(bu) < 192 {
		cY = bu
		goto ah
	}
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	fG = Ea & 63
	if bu&32 == 0 {
		goto nx
	}
	if bu&16 == 0 {
		goto ny
	}
	if bu&8 == 0 {
		goto nz
	}
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	lp = 63
	tJ = Ee & lp
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+3)))
	tK = Ef & lp
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	tL = Eg & lp
	if bu&4 == 0 {
		goto nA
	}
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+5)))
	cY = Eh&63 | (bu<<30&1073741824 | fG<<24 | tL<<18 | tK<<12 | tJ<<6)
ah:
	Ei = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cY)>>6)&33554430)+uint32(_consts[60]))))
	Ej = int32(*(*uint16)(unsafe.Add(a, uint32(Ei<<8+11004208+cY&127<<1))))
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(Ej*12)+uint32(_consts[61]))))
	if tM != 13 {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	c0 = aq
	c1 = 0
	goto w
nx:
	cY = bu<<6&1984 | fG
	goto ah
ny:
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	cY = Eb&63 | (bu<<12&61440 | fG<<6)
	goto ah
nz:
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+3)))
	tI = 63
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	cY = Ec&tI | (bu<<18&1835008 | fG<<12 | Ed&tI<<6)
	goto ah
nA:
	cY = bu<<24&50331648 | fG<<18 | tL<<12 | tK<<6 | tJ
	goto ah
nB:
	tN = cY
	tO = tM
	lq = aq
nC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tP = tO & 255
	if base.B2i32(tP == 13)|base.B2i32(tN == 95) == 0 {
		goto nD
	}
nE:
	bv = lq
nF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hy = bv + 1
	if uint32(f) <= uint32(hy) {
		goto nw
	}
	lr = int32(*(*int8)(unsafe.Add(a, uint32(hy))))
	if lr < -64 {
		bv = hy
		goto nF
	}
	bT = lr & 255
	if uint32(lr) < 4294967232 {
		cZ = bT
		goto ai
	}
	El = int32(*(*uint8)(unsafe.Add(a, uint32(bv+2))))
	fH = El & 63
	if bT&32 == 0 {
		cZ = fH | bT<<6&1984
		goto ai
	}
	if bT&16 == 0 {
		goto nG
	}
	if bT&8 == 0 {
		goto nH
	}
	tR = 4
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(bv+5))))
	ls = 63
	tS = Ep & ls
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(bv+3))))
	tT = Eq & ls
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(bv+tR))))
	tU = Er & ls
	if bT&tR == 0 {
		cZ = tS | (bT<<24&50331648 | fH<<18 | tT<<12 | tU<<6)
		goto ai
	}
	xR = 6
	Es = int32(*(*uint8)(unsafe.Add(a, uint32(bv+xR))))
	cZ = Es&63 | (bT<<30&1073741824 | fH<<24 | tT<<18 | tU<<12 | tS<<(uint(xR)%32))
ai:
	Et = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(cZ)>>6)&33554430)+uint32(_consts[60]))))
	Eu = int32(*(*uint16)(unsafe.Add(a, uint32(Et<<8+11004208+cZ&127<<1))))
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(Eu*12)+uint32(_consts[61]))))
	tN = cZ
	tO = Ev
	lq = hy
	goto nC
nD:
	Ek = *(*int32)(unsafe.Add(a, uint32(tP<<2)+uint32(_consts[62])))
	if Ek != 1 {
		bw = lq
		goto aG
	}
	goto nE
nG:
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(bv+3))))
	cZ = Em&63 | (bT<<12&61440 | fH<<6)
	goto ai
nH:
	En = int32(*(*uint8)(unsafe.Add(a, uint32(bv+4))))
	tQ = 63
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(bv+3))))
	cZ = En&tQ | (bT<<18&1835008 | fH<<12 | Eo&tQ<<6)
	goto ai
c4:
	eR = aq
nI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(eR) {
		bw = eR
		goto aG
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(Ex+Ey))))
	if Ez&16 == 0 {
		bw = eR
		goto aG
	}
	eR = eR + 1
	goto nI
nt:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 148
	c0 = bw
	c1 = 0
	goto w
nu:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 162
	c0 = bw
	c1 = 0
	goto w
be:
	if uint32(eT) < uint32(f) {
		goto nJ
	}
nK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 142
	c0 = eT
	c1 = 0
	goto w
nL:
	tX = 1
	c0 = eT + tX
	c1 = tX
	goto w
nJ:
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if eP == EB {
		goto nL
	}
	goto nK
nl:
	lQ = -2146238464
	goto aS
c3:
	ly = 1
	if hz <= ly {
		goto nM
	}
	lz = hz
nN:
	fI = ly
nO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if lz != fI {
		goto nP
	}
	lA = lz
nQ:
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(lt))))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = lA
	t2 = -2146369536
	if ED == 82 {
		goto nR
	}
	t3 = t2
nS:
	if lA < hz {
		goto nT
	}
	t4 = t3
nU:
	lQ = t4
	goto aS
c5:
	if t1 != 0 {
		goto c3
	}
	lQ = -2146435072
	goto aS
nV:
	t1 = t0
	goto c5
nn:
	t1 = 0
	goto c5
no:
	if uint32(tZ) < uint32(tY) {
		goto nW
	}
	t0 = -1
nX:
	goto nV
nW:
	t0 = 1
	goto nX
nM:
	lz = ly
	goto nN
nY:
	fI = fI + 1
	goto nO
nP:
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(lt+fI))))
	if uint32((EC-48)&255) <= 9 {
		goto nY
	}
	lA = fI
	goto nQ
nR:
	t3 = -2146172928
	goto nS
nT:
	t4 = t2
	goto nU
gQ:
	t7 = -2144993280
	goto gR
gS:
	t8 = -2145058816
	goto gT
nZ:
	if c5 == 0 {
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if 65535 <= uint32(lH) {
		goto n0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = lH + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = lH - 2146959359
	uw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))))
	if 10000 <= uint32(uw) {
		goto n1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	ux = hC + 3
	E9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))))
	if uint32(E9) < uint32(ux) {
		goto n2
	}
n3:
	uy = X + 1
	uz = d + 4
	uA = 0
	uB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	Fa = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	dE = Fa
	fL = uA
	lI = uA
	uC = uw
n4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	uD = uC & 65535
	if uint32(fL) < uint32(uD) {
		goto n5
	}
	hD = uD
n6:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = fL
	uJ = 0
	if uint32(fL) < uint32(hD) {
		fQ = uz
		fR = uJ
		fS = S
		fT = uy
		fU = h
		goto S
	}
	lN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if uint32(lN) <= uint32(hD) {
		goto n7
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	uN = Fg
	uO = hD
n8:
	hF = 12
	*(*int32)(unsafe.Add(a, uint32(uN+uO*hF))) = uB
	Fs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Ft = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(Fs+Ft*hF)+8)) = uint16(hC)
	Fu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Fv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))))
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(Fu+Fv*hF)+4)) = Fw
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	Fy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(Fx+Fy*hF)+10)) = uint16(lI)
	Fz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))))
	FA = Fz + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = uint16(FA)
	fQ = uz
	fR = uJ
	fS = S
	fT = uy
	fU = h
	goto S
aT:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ub))))
	if uint32(f) <= uint32(ar) {
		goto n9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = ar
	EG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = ar - EG
	uf = 0
	if base.B2i32(cz == uf)|base.B2i32(hA == 42) == uf {
		goto oa
	}
	if hA == 42 {
		goto c6
	}
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if 9 < uint32((E3-48)&255) {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	c4 = ar
	c5 = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = c4
	goto nZ
n9:
	if hA != 42 {
		goto ob
	}
	ue = 160
oc:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ue
	c4 = ar
	c5 = 0
	goto x
ob:
	ue = 162
	goto oc
aH:
	ut = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if uint32(ut+128) < uint32(bz) {
		goto od
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = bz - ut
	if hA == 42 {
		c4 = bz
		c5 = 1
		goto x
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if E7 == bz {
		goto oe
	}
	if eU != 125 {
		eY = bz
		goto bf
	}
	eX = bz
of:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(eX) {
		eY = eX
		goto bf
	}
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	if base.B2i32(uu != 32)&base.B2i32(uu != 9) != 0 {
		eY = eX
		goto bf
	}
	eX = eX + 1
	goto of
og:
	bz = by + 1
	goto aH
oa:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if uint32(bx) < 192 {
		c2 = bx
		goto aj
	}
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	fJ = EH & 63
	if bx&32 == 0 {
		goto oh
	}
	if bx&16 == 0 {
		goto oi
	}
	if bx&8 == 0 {
		goto oj
	}
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	lD = 63
	uh = EL & lD
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+3)))
	ui = EM & lD
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	uj = EN & lD
	if bx&4 == 0 {
		goto ok
	}
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+5)))
	c2 = EO&63 | (bx<<30&1073741824 | fJ<<24 | uj<<18 | ui<<12 | uh<<6)
aj:
	EP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c2)>>6)&33554430)+uint32(_consts[60]))))
	EQ = int32(*(*uint16)(unsafe.Add(a, uint32(EP<<8+11004208+c2&127<<1))))
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(EQ*12)+uint32(_consts[61]))))
	if uk != 13 {
		goto ol
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 144
	c4 = ar
	c5 = 0
	goto x
oh:
	c2 = bx<<6&1984 | fJ
	goto aj
oi:
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	c2 = EI&63 | (bx<<12&61440 | fJ<<6)
	goto aj
oj:
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+3)))
	ug = 63
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+2)))
	c2 = EJ&ug | (bx<<18&1835008 | fJ<<12 | EK&ug<<6)
	goto aj
ok:
	c2 = bx<<24&50331648 | fJ<<18 | uj<<12 | ui<<6 | uh
	goto aj
ol:
	ul = c2
	um = uk
	lE = ar
om:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	un = um & 255
	if base.B2i32(un == 13)|base.B2i32(ul == 95) == 0 {
		goto on
	}
oo:
	by = lE
op:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hB = by + 1
	if uint32(f) <= uint32(hB) {
		goto og
	}
	lF = int32(*(*int8)(unsafe.Add(a, uint32(hB))))
	if lF < -64 {
		by = hB
		goto op
	}
	bU = lF & 255
	if uint32(lF) < 4294967232 {
		c3 = bU
		goto ak
	}
	ES = int32(*(*uint8)(unsafe.Add(a, uint32(by+2))))
	fK = ES & 63
	if bU&32 == 0 {
		c3 = fK | bU<<6&1984
		goto ak
	}
	if bU&16 == 0 {
		goto oq
	}
	if bU&8 == 0 {
		goto or
	}
	up = 4
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(by+5))))
	lG = 63
	uq = EW & lG
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(by+3))))
	ur = EX & lG
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(by+up))))
	us = EY & lG
	if bU&up == 0 {
		c3 = uq | (bU<<24&50331648 | fK<<18 | ur<<12 | us<<6)
		goto ak
	}
	xS = 6
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(by+xS))))
	c3 = EZ&63 | (bU<<30&1073741824 | fK<<24 | ur<<18 | us<<12 | uq<<(uint(xS)%32))
ak:
	E0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c3)>>6)&33554430)+uint32(_consts[60]))))
	E1 = int32(*(*uint16)(unsafe.Add(a, uint32(E0<<8+11004208+c3&127<<1))))
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(E1*12)+uint32(_consts[61]))))
	ul = c3
	um = E2
	lE = hB
	goto om
on:
	ER = *(*int32)(unsafe.Add(a, uint32(un<<2)+uint32(_consts[62])))
	if ER != 1 {
		bz = lE
		goto aH
	}
	goto oo
oq:
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(by+3))))
	c3 = ET&63 | (bU<<12&61440 | fK<<6)
	goto ak
or:
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(by+4))))
	uo = 63
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(by+3))))
	c3 = EU&uo | (bU<<18&1835008 | fK<<12 | EV&uo<<6)
	goto ak
c6:
	eW = ar
os:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(eW) {
		bz = eW
		goto aH
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(E4+E5))))
	if E6&16 == 0 {
		bz = eW
		goto aH
	}
	eW = eW + 1
	goto os
od:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 148
	c4 = bz
	c5 = 0
	goto x
oe:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 162
	c4 = bz
	c5 = 0
	goto x
bf:
	if uint32(eY) < uint32(f) {
		goto ot
	}
ou:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 142
	c4 = eY
	c5 = 0
	goto x
ov:
	uv = 1
	c4 = eY + uv
	c5 = uv
	goto x
ot:
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if eU == E8 {
		goto ov
	}
	goto ou
n0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 197
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
n1:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 149
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
n2:
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = uint16(ux)
	goto n3
c7:
	FC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))))
	dE = dE + 12
	fL = fL + 1
	lI = uQ
	uC = FC
	goto n4
c8:
	FB = *(*int32)(unsafe.Add(a, uint32(dE+4)))
	if FB != uP {
		uQ = lI
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 165
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
n7:
	uK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	Fh = *(*int32)(unsafe.Add(a, uint32(uK)+8))
	Fi = *(*int32)(unsafe.Add(a, uint32(uK)))
	m.StepsLeft = c - 1
	hE = m.T0[Fi].(func(*base.Module, int32, int32) int32)(m, lN*24, Fh)
	a = m.M
	c = m.StepsLeft
	Fj = m.ExcPending
	if Fj != 0 {
		goto g
	}
	if hE == 0 {
		goto ow
	}
	Fk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	uL = Fk * 12
	if uL != 0 {
		goto ox
	}
oy:
	Fm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if 21 <= uint32(Fm) {
		goto oz
	}
oA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = lN << 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = hE
	Fr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))))
	uN = hE
	uO = Fr
	goto n8
oB:
	if T&64 == 0 {
		goto oC
	}
	lO = 1
	*(*uint16)(unsafe.Add(a, uint32(dE+10))) = uint16(lO)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = lO
	uQ = lO
	goto c7
n5:
	Fb = int32(*(*uint16)(unsafe.Add(a, uint32(dE+8))))
	if Fb != hC {
		goto oD
	}
	Fd = *(*int32)(unsafe.Add(a, uint32(dE)))
	lJ = uB
	lK = Fd
	lL = hC
oE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if lL == 0 {
		goto oF
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	if uE != uF {
		goto oG
	}
	lM = 1
	lJ = lJ + lM
	lK = lK + lM
	lL = lL - lM
	goto oE
oD:
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	uP = Fc
	goto c8
c9:
	uI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	if uH != 0 {
		uP = uI
		goto c8
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(dE+4)))
	if Fe != uI {
		goto oB
	}
	Ff = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))))
	hD = Ff
	goto n6
oH:
	uH = uG
	goto c9
oF:
	uH = 0
	goto c9
oG:
	if uint32(uF) < uint32(uE) {
		goto oI
	}
	uG = -1
oJ:
	goto oH
oI:
	uG = 1
	goto oJ
oC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 143
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
ow:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 121
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
ox:
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	base.MemoryCopy(m, hE, Fl, uL)
	goto oy
oz:
	Fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	Fo = *(*int32)(unsafe.Add(a, uint32(uM)+8))
	Fp = *(*int32)(unsafe.Add(a, uint32(uM)+4))
	m.StepsLeft = c - 1
	m.T0[Fp].(func(*base.Module, int32, int32))(m, Fn, Fo)
	a = m.M
	c = m.StepsLeft
	Fq = m.ExcPending
	if Fq != 0 {
		goto g
	}
	goto oA
b6:
	FH = 2
	*(*uint16)(unsafe.Add(a, uint32(e0)+6)) = uint16(FH)
	*(*uint16)(unsafe.Add(a, uint32(e0))) = uint16(lP)
	*(*int32)(unsafe.Add(a, uint32(e0)+12)) = Y & 8064
	*(*int32)(unsafe.Add(a, uint32(e0)+8)) = T & 17048808
	fQ = fM
	fR = uR
	fS = e0
	fT = lP
	fU = eZ
	goto S
gN:
	FG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	e0 = FG
	goto b6
oK:
	*(*int32)(unsafe.Add(a, uint32(b))) = lT + 1
	ve = lS
	vf = s4
	goto bW
gK:
	FN = int32(*(*uint8)(unsafe.Add(a, uint32(lT))))
	if FN == 41 {
		goto oK
	}
	goto gL
gB:
	FT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(aT)+2)) = uint16(FT)
	FU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	uU = 1
	*(*uint16)(unsafe.Add(a, uint32(aT)+6)) = uint16(uU)
	*(*uint16)(unsafe.Add(a, uint32(aT)+4)) = uint16(FU)
	FV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = FV | 2097152
	*(*int32)(unsafe.Add(a, uint32(d))) = -2145779712
	FW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = FW + uU
	hH = 0
	R = d + 4
	bG = hH
	aj = hH
	S = aT
	ag = b1
	X = lU
	a4 = hH
	bH = hH
	aF = b2
	al = ai
	goto b
b0:
	uW = hI
	uX = 1
	uY = Y
	uZ = T
	goto gC
oL:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	u4 = 128
	u5 = 0
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	if base.B2i32(lW&u4 == u5)&base.B2i32(u6&16777344 != u4) == u5 {
		goto oM
	}
	u8 = lW
oN:
	if uint32(f) <= uint32(bA) {
		cd = j
		ce = k
		cf = l
		cg = n
		bW = b
		ch = o
		ci = p
		cj = q
		ck = r
		cl = s
		cm = t
		cn = u
		co = v
		cp = w
		cq = x
		cr = h
		cs = y
		goto i
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	u9 = -1
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	lX = (u6 | uZ) & (u8 ^ u9)
	*(*int32)(unsafe.Add(a, uint32(b))) = bA + 1
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if Gn == 41 {
		goto oO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2145779712
	dF = d + 4
	hJ = aT
	hK = lU
da:
	vb = 0
	lY = (Gl ^ u9) & (Gm | uY)
	if base.B2i32(lX == T)&base.B2i32(lY == Y) != 0 {
		hL = dF
		hM = vb
		hN = hJ
		hO = hK
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(dF)+8)) = lY
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = lX
	*(*int32)(unsafe.Add(a, uint32(dF))) = -2145714176
	lZ = 0
	R = dF + 12
	T = lX
	bG = lZ
	aj = vb
	S = hJ
	ag = b1
	Y = lY
	X = hK
	a4 = lZ
	bH = lZ
	aF = b2
	al = ai
	goto b
b1:
	goto oL
oP:
	Gi = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Gi | 6144
	Gj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Gj + 1
	aI = Z
	aJ = aa
	aK = aE
	goto d
b2:
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 111
	A = j
	E = k
	B = l
	C = n
	z = b
	D = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	L = v
	N = w
	O = x
	P = h
	Q = y
	goto a
gI:
	u2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = u2 | 128
	u3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(f) <= uint32(u3) {
		aI = Z
		aJ = aa
		aK = aE
		goto d
	}
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(u3))))
	if Gg != 120 {
		aI = Z
		aJ = aa
		aK = aE
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = u2 | 16777344
	Gh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Gh + 1
	aI = Z
	aJ = aa
	aK = aE
	goto d
oQ:
	Gf = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Gf | 262144
	aI = Z
	aJ = aa
	aK = aE
	goto d
gH:
	Ge = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Ge | 32
	aI = Z
	aJ = aa
	aK = aE
	goto d
gG:
	Gd = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Gd | 128
	aI = Z
	aJ = aa
	aK = aE
	goto d
gF:
	Gc = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Gc | 8192
	aI = Z
	aJ = aa
	aK = aE
	goto d
gE:
	Gb = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Gb | 1024
	aI = Z
	aJ = aa
	aK = aE
	goto d
gJ:
	if e1 == 74 {
		F8 = *(*int32)(unsafe.Add(a, uint32(Z)))
		*(*int32)(unsafe.Add(a, uint32(Z))) = F8 | 64
		F9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = F9 | 1024
		aI = Z
		aJ = aa
		aK = aE
		goto d
	}
	if e1 == 85 {
		goto oQ
	}
	if e1 != 97 {
		goto oR
	}
	if uint32(f) <= uint32(lV) {
		goto bg
	}
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(lV))))
	switch u1 - 80 {
	case 0:
		goto oP
	case 1, 2, 5, 6:
		goto bg
	case 3:
		goto oS
	case 4:
		goto oT
	case 7:
		goto oU
	default:
	}
	if u1 != 68 {
		goto bg
	}
	FZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = FZ | 256
	F0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F0 + 1
	aI = Z
	aJ = aa
	aK = aE
	goto d
oR:
	if e1 != 45 {
		goto b2
	}
	if aE == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = bA
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 194
		A = j
		E = k
		B = l
		C = n
		z = b
		D = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		L = v
		N = w
		O = x
		P = h
		Q = y
		goto a
	}
	aI = b + 17656
	aJ = b + 17648
	aK = 0
	goto d
bg:
	F7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = F7 | 7936
	aI = Z
	aJ = aa
	aK = aE
	goto d
oU:
	F5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = F5 | 1024
	F6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F6 + 1
	aI = Z
	aJ = aa
	aK = aE
	goto d
oT:
	F3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = F3 | 4096
	F4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F4 + 1
	aI = Z
	aJ = aa
	aK = aE
	goto d
oS:
	F1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = F1 | 512
	F2 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F2 + 1
	aI = Z
	aJ = aa
	aK = aE
	goto d
oM:
	u7 = lW | 16777216
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = u7
	u8 = u7
	goto oN
oO:
	Go = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if uint32(aT) <= uint32(Go) {
		goto oV
	}
	va = aT - 16
	Gp = int32(*(*uint16)(unsafe.Add(a, uint32(va))))
	if Gp == fg {
		dF = d
		hJ = va
		hK = X
		goto da
	}
oV:
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(X)
	dF = d
	hJ = aT
	hK = X
	goto da
e5:
	Gs = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	Gt = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = l7 - (Gs + Gt)
	goto e6
e7:
	ga = di
	vl = 0
	goto e9
bC:
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = 1095216660480
	*(*int32)(unsafe.Add(a, uint32(di))) = -2147090432
	vk = di + 16
	l9 = di
	goto e8
fa:
	vm = -2146041856
	goto fc
fd:
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[34]))) = 163
	A = hP
	E = hQ
	B = hR
	C = hS
	z = bV
	D = hT
	F = hU
	G = hV
	H = hW
	I = hX
	J = hY
	K = hZ
	L = h0
	N = h1
	O = h2
	P = h3
	Q = h4
	goto a
db:
	dm = dH
	dT = dI
	dU = dJ
	dV = xB
	dn = e
	dW = 0
	dX = as
	goto o
by:
	G4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	G5 = 135
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(G5)
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = G4
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = aX
	G6 = *(*int32)(unsafe.Add(a, uint32(i)+64))
	G7 = *(*int32)(unsafe.Add(a, uint32(as)+40))
	ia = 0
	m.StepsLeft = c - 1
	G8 = Fn12143(m, G6, G7, e+17692, e+17688, e+17436, ia, e+17676, e+17684, e+17672, e+17680, ia, ia, e+17444, ia)
	a = m.M
	c = m.StepsLeft
	G9 = m.ExcPending
	if G9 != 0 {
		goto g
	}
	if G8 < 0 {
		goto oW
	}
oX:
	Hb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(i)+104)) = uint16(Hb)
	Hc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(i)+106)) = uint16(Hc)
	Hd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(i)+100)) = uint16(Hd)
	He = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	if He != 0 {
		goto oY
	}
oZ:
	v1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	Hg = 0
	*(*uint8)(unsafe.Add(a, uint32(v1))) = uint8(Hg)
	v2 = v1 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = v2
	v3 = v2 - aX
	if uint32(h6) < uint32(v3) {
		goto o0
	}
	Hh = *(*int32)(unsafe.Add(a, uint32(i)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = Hh + (v3 - h6)
	Hi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	ib = Hi
o1:
	if ib != 0 {
		gk = ib
		goto bh
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	if Hj == 0 {
		gk = ib
		goto bh
	}
	v5 = int32(uint32(e3) >> 19)
	v6 = aX
	e4 = 0
	e5 = 8
o2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = v6
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	switch gh - 85 {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto o3
	case 6, 7, 8, 12:
		goto o4
	case 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 33:
		gi = an
		goto am
	case 27:
		goto o5
	case 32:
		e6 = an
		goto o6
	case 34:
		goto o7
	default:
	}
	v7 = gh - 154
	if uint32(v7) <= 8 {
		goto o8
	}
o9:
	if gh != 0 {
		gi = an
		goto am
	}
	e6 = 0
o6:
	if e6 != 0 {
		goto pa
	}
	HK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	gk = HK
bh:
	if gk == 0 {
		goto pb
	}
	xA = gk
pc:
	dm = dH
	dT = dI
	dU = dJ
	dV = xA
	dn = e
	dW = i
	dX = as
	goto o
pd:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = 0
	v0 = 121
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = v0
	xB = v0
	goto db
eP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	mc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	if uint32(mc) <= 127 {
		goto pe
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(as)+8))
	GA = *(*int32)(unsafe.Add(a, uint32(as)))
	m.StepsLeft = c - 1
	md = m.T0[GA].(func(*base.Module, int32, int32) int32)(m, mc<<3+8, Gz)
	a = m.M
	c = m.StepsLeft
	GB = m.ExcPending
	if GB != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = md
	if md == 0 {
		goto pd
	}
	GC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	vy = md
	vz = GC
pf:
	vA = vz<<3 | 4
	if vA != 0 {
		goto pg
	}
ph:
	vB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	me = 0
	GD = m.G0
	ct = GD - 16
	m.G0 = ct
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = vB
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = -1
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = me
	bc = vB
	aQ = me
pi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if h5 == -2147483648 {
		goto dc
	}
	if 0 <= h5 {
		bB = bc
		bC = aQ
		goto h
	}
	switch int32(uint32(h5+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		bB = bc
		bC = aQ
		goto h
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto pj
	case 3, 26, 32, 60, 61, 62:
		vD = aQ
		goto dd
	case 4, 27, 28, 31:
		vC = aQ
		goto de
	case 5:
		vE = aQ
		goto df
	case 6:
		goto pk
	case 15:
		goto pl
	case 16, 17, 18, 19:
		goto pm
	case 20:
		goto pn
	case 23:
		goto po
	case 24:
		goto pp
	case 36, 37, 39:
		goto pq
	case 40, 44, 46, 48, 50:
		goto pr
	default:
		gb = 170
	}
dg:
	m.G0 = ct + 16
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = gb
	if gb != 0 {
		xB = gb
		goto db
	}
	goto eQ
pe:
	Gy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	vy = Gy
	vz = mc
	goto pf
pg:
	base.MemoryFill(m, vy, int32(0), vA)
	goto ph
dc:
	gb = 0
	goto dg
ps:
	GH = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	gb = GH
	goto dg
h:
	vH = bB + 4
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = vH
	bc = vH
	aQ = bC
	goto pi
po:
	if uint32(h5+2145910769) < 2 {
		goto pt
	}
	vG = 0
pu:
	bB = bc + vG
	bC = aQ
	goto h
pq:
	m.StepsLeft = c - 1
	GF = Fn12147(m, ct+12, ct+8, e, me, e+17444)
	a = m.M
	c = m.StepsLeft
	if GF == 0 {
		goto ps
	}
	GG = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	bB = GG
	bC = aQ
	goto h
pr:
	vF = bc + 4
	GE = *(*int32)(unsafe.Add(a, uint32(vF)))
	bB = vF + GE<<2
	bC = aQ
	goto h
df:
	bB = bc + 12
	bC = vE
	goto h
pn:
	vE = aQ + 1
	goto df
pk:
	bB = bc + 16
	bC = aQ
	goto h
dd:
	bB = bc + 8
	bC = vD
	goto h
pm:
	vD = aQ + 1
	goto dd
de:
	bB = bc + 4
	bC = vC
	goto h
pl:
	vC = aQ + 1
	goto de
pj:
	bB = bc
	bC = aQ + 1
	goto h
pp:
	if !(0 < aQ) {
		goto dc
	}
	bB = bc
	bC = aQ - 1
	goto h
pt:
	vG = 4
	goto pu
eR:
	vJ = 120
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = vJ
	dm = dH
	dT = dI
	dU = dJ
	dV = vJ
	dn = e
	dW = dK
	dX = as
	goto o
eS:
	vK = 201
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = vK
	dm = dH
	dT = dI
	dU = dJ
	dV = vK
	dn = e
	dW = dK
	dX = as
	goto o
eT:
	vL = 121
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = vL
	dm = dH
	dT = dI
	dU = dJ
	dV = vL
	dn = e
	dW = dK
	dX = as
	goto o
bA:
	mi = mi - 1
	gf = gf + mh
	goto eV
eW:
	h9 = mg + vP
	goto bB
eY:
	mm = 1
	vV = vS - mm
	if vV != 0 {
		mk = mk + mm
		ml = ml + mm
		vS = vV
		goto eX
	}
	h8 = mj
	goto bz
eZ:
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(gf+(dL+mg+2)))))
	if GZ != 0 {
		goto e0
	}
	goto bA
e1:
	base.MemoryCopy(m, vY, vR, dL)
	goto e2
e3:
	base.MemoryFill(m, vY+dL, int32(0), vZ)
	goto e4
oW:
	Ha = *(*int32)(unsafe.Add(a, uint32(i)+72))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = Ha | 8192
	goto oX
oY:
	Hf = *(*int32)(unsafe.Add(a, uint32(i)+72))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = Hf | 8388608
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = -2
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = 0
	goto oZ
o0:
	v4 = 123
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = v4
	ib = v4
	goto o1
pv:
	wt = 153
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = wt
	gk = wt
	goto bh
am:
	Hr = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+uint32(_consts[68]))))
	ic = gi + Hr
	if base.B2i32(v5 == 0)|base.B2i32(55 < uint32((gh-29)&255)) != 0 {
		an = ic
		goto al
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(ic-1))))
	if uint32(wc) < 192 {
		an = ic
		goto al
	}
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(wc&63)+uint32(_consts[8]))))
	an = ic + Hs
	goto al
o8:
	if int32(1)<<(uint(v7)%32)&341 == 0 {
		goto o9
	}
	Hq = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	gi = an + Hq
	goto am
o4:
	wa = 2
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(an)+3)))
	if uint32((Hp-15)&255) < uint32(wa) {
		goto pw
	}
	wb = 0
px:
	gi = an + wb
	goto am
o3:
	v8 = 2
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if uint32((Ho-15)&255) < uint32(v8) {
		goto py
	}
	v9 = 0
pz:
	gi = an + v9
	goto am
o7:
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(an)+6)))
	Hn = int32(*(*uint8)(unsafe.Add(a, uint32(an)+5)))
	an = Hm + (an + Hn<<8)
	goto al
o5:
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(an)+2)))
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	an = Hk + (an + Hl<<8)
	goto al
py:
	v9 = v8
	goto pz
pw:
	wb = wa
	goto px
pa:
	Ht = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+2)))
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+1)))
	e7 = Ht | Hu<<8
	if e7 == 0 {
		goto pA
	}
	mn = e5
	mo = e4
	mp = aX
pB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if mo == 0 {
		goto pC
	}
	mq = e + mn<<3
	wd = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	if wd != e7 {
		goto pD
	}
	wg = *(*int32)(unsafe.Add(a, uint32(mq)))
	if wg != 0 {
		ms = wg
		mt = e4
		mu = e5
		goto bi
	}
pC:
	wh = 0
	ac = mp
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bX != 112 {
		goto pE
	}
	Hx = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	Hy = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	ac = Hx + (ac + Hy<<8)
	goto y
bi:
	wr = ms - aX
	ws = 8
	HJ = wr<<(uint(ws)%32) | int32(uint32(wr&65280)>>(uint(ws)%32))
	*(*uint16)(unsafe.Add(a, uint32(e6)+1)) = uint16(HJ)
	v6 = e6 + 3
	e4 = mt
	e5 = mu
	goto o2
pA:
	ms = aX
	mt = e4
	mu = e5
	goto bi
pD:
	if wd < e7 {
		goto pF
	}
	we = mp
pG:
	wf = 1
	mn = (mn + wf) & 7
	mo = mo - wf
	mp = we
	goto pB
pF:
	Hv = *(*int32)(unsafe.Add(a, uint32(mq)))
	we = Hv
	goto pG
pH:
	if id == 0 {
		goto pv
	}
	if e5 <= 0 {
		goto pI
	}
	mr = e5 - 1
pJ:
	wq = e + mr<<3
	*(*int32)(unsafe.Add(a, uint32(wq))) = id
	*(*int32)(unsafe.Add(a, uint32(wq)+4)) = e7
	ms = id
	mt = e4 + base.B2i32(uint32(e4) < 8)
	mu = mr
	goto bi
an:
	HH = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[68]))))
	ie = gj + HH
	if base.B2i32(v5 == 0)|base.B2i32(55 < uint32((bX-29)&255)) != 0 {
		ac = ie
		goto y
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(ie-1))))
	if uint32(wp) < 192 {
		ac = ie
		goto y
	}
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(wp&63)+uint32(_consts[8]))))
	ac = ie + HI
	goto y
pK:
	wn = 2
	HG = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if uint32((HG-15)&255) < uint32(wn) {
		goto pL
	}
	wo = 0
pM:
	gj = ac + wo
	goto an
pN:
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	gj = ac + HF
	goto an
pO:
	if int32(1)<<(uint(wi)%32)&3647 != 0 {
		goto pK
	}
	wl = 2
	HE = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	if uint32((HE-15)&255) < uint32(wl) {
		goto pP
	}
	wm = 0
pQ:
	gj = ac + wm
	goto an
pR:
	HD = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[68]))))
	ac = ac + HD
	goto y
dh:
	goto pH
di:
	id = ac
	goto dh
pS:
	wi = bX - 85
	if uint32(wi) <= 12 {
		goto pO
	}
	wj = bX - 137
	if 25 < uint32(wj) {
		gj = ac
		goto an
	}
	wk = int32(1) << (uint(wj) % 32)
	if wk&44695552 != 0 {
		goto pN
	}
	if wk&99 == 0 {
		gj = ac
		goto an
	}
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	HC = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	if HB|HC<<8 != e7 {
		goto pR
	}
	goto di
pT:
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+6)))
	HA = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+5)))
	ac = Hz + (ac + HA<<8)
	goto y
pE:
	if bX == 119 {
		goto pT
	}
	if bX == 0 {
		id = wh
		goto dh
	}
	if 1 < uint32((bX-125)&255) {
		goto pS
	}
	if e7 < wh {
		goto di
	}
	Hw = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[68]))))
	ac = ac + Hw
	goto y
pP:
	wm = wl
	goto pQ
pL:
	wo = wn
	goto pM
pI:
	mr = 7
	goto pJ
pb:
	wu = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if wu&16384 == 0 {
		goto pU
	}
	gl = wu
pV:
	if gl < 0 {
		my = gl
		goto dj
	}
	ae = 0
	gm = e + 17444
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	gn = aX
	wQ = H6
pW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H7 = int32(*(*uint8)(unsafe.Add(a, uint32(wQ)+uint32(_consts[68]))))
	m.StepsLeft = c - 1
	be = Fn12152(m, gn+H7, 0)
	a = m.M
	c = m.StepsLeft
	il = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	switch il - 127 {
	case 0, 4:
		goto pX
	case 1, 2, 3, 5, 7:
		a2 = ae
		goto f
	case 6:
		goto pY
	case 8, 9, 13, 14:
		goto pZ
	case 10, 11, 15, 16:
		goto p0
	case 12, 17:
		goto p1
	default:
	}
	if uint32(il) <= 27 {
		goto p2
	}
p3:
	wU = il - 85
	if base.B2i32(9 < uint32(wU))|base.B2i32(int32(1)<<(uint(wU)%32)&515 == 0) != 0 {
		a2 = ae
		goto f
	}
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(be)+1)))
	if base.B2i32(Ii != 13)|0 != 0 {
		a2 = ae
		goto f
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	if Ij&ae != 0 {
		a2 = ae
		goto f
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	if Ik|ae != 0 {
		a2 = ae
		goto f
	}
	Il = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))))
	if Il&128 != 0 {
		a2 = ae
		goto f
	}
J:
	wV = 120
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+2)))
	In = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+1)))
	wW = Im + (gn + In<<8)
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(wW))))
	if Io == wV {
		gn = wW
		wQ = wV
		goto pW
	}
	a2 = 1
f:
	if a2 == 0 {
		my = gl
		goto dj
	}
	wX = gl | -2147483648
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = wX
	my = wX
dj:
	if my&65536 != 0 {
		bD = e
		gv = i
		cx = as
		goto aq
	}
	im = vv & 131072
	wY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if uint32(wY) <= 4294967293 {
		goto p4
	}
	in = 0
	Iq = m.G0
	io = Iq - 16
	m.G0 = io
	wZ = -2
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = wZ
	Ir = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	gp = aX
	w0 = Ir + 119
	ip = wZ
	mz = in
p5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w1 = w0 & 255
	if uint32(w1) <= 6 {
		goto p6
	}
	w2 = 0
p7:
	w3 = 1
	m.StepsLeft = c - 1
	w4 = Fn12152(m, w2+gp+3, w3)
	a = m.M
	c = m.StepsLeft
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(w4))))
	w5 = cu - 127
	w6 = 0
	if base.B2i32(16 < uint32(w5))|base.B2i32(w3<<(uint(w5)%32)&102353 == w6) == w6 {
		goto p8
	}
	switch cu - 48 {
	case 0, 1, 8:
		goto bj
	case 2, 3, 4, 5, 7:
		goto z
	case 6:
		goto bj
	default:
	}
	if base.B2i32(cu == 29)|base.B2i32(uint32(cu-35) < 2) != 0 {
		goto z
	}
	if cu == 30 {
		goto bj
	}
	if cu != 41 {
		goto p9
	}
z:
	e8 = 0
qa:
	m.G0 = io + 16
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))) = e8
	gq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	if 4294967293 < uint32(gq) {
		goto qb
	}
	aY = e8
	dj = gq
qc:
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aY
	mD = *(*int32)(unsafe.Add(a, uint32(i)+72))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = mD | 16
	gr = 1
	if dj&gr == 0 {
		dO = aY
		cv = gr
		dP = dj
		goto K
	}
	if im|e3|base.B2i32(254 < uint32(aY)) != 0 {
		goto qd
	}
	w9 = 0
qe:
	if w9 == 0 {
		goto qf
	}
	if e3|base.B2i32(im == 0) != 0 {
		dO = aY
		cv = gr
		dP = dj
		goto K
	}
	xa = base.I32_div_s(aY, int32(128))
	xb = 1
	Iy = int32(*(*uint16)(unsafe.Add(a, uint32(xa<<(uint(xb)%32))+uint32(_consts[60]))))
	Iz = int32(*(*uint16)(unsafe.Add(a, uint32(Iy<<8+11004208+(aY-xa<<7)<<(uint(xb)%32)))))
	IA = *(*int32)(unsafe.Add(a, uint32(Iz*12)+uint32(_consts[72])))
	if IA == 0 {
		dO = aY
		cv = gr
		dP = dj
		goto K
	}
	mE = aY
	mF = dj
	mG = mD | 48
	mH = 1
dk:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = mG
	dO = mE
	cv = mH
	dP = mF
K:
	mI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if 4294967293 < uint32(mI) {
		cw = cv
		goto L
	}
	mJ = 0
	xc = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if base.B2i32(dO&128 == mJ)|(base.B2i32(xc&524288 == mJ)|base.B2i32(4294967293 < uint32(dP))) == mJ {
		goto qg
	}
qh:
	dQ = cv + 1
qi:
	xd = 0
	if base.B2i32(mI&2 == xd)&base.B2i32(xc < xd) != 0 {
		cw = dQ
		goto L
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = dR
	xe = *(*int32)(unsafe.Add(a, uint32(i)+72))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = xe | 128
	if mI&1 == 0 {
		cw = dQ
		goto L
	}
	if im|e3|base.B2i32(254 < uint32(dR)) != 0 {
		goto qj
	}
	xf = 0
qk:
	if xf == 0 {
		goto ql
	}
	if e3|base.B2i32(im == 0) != 0 {
		cw = dQ
		goto L
	}
	xg = base.I32_div_s(dR, int32(128))
	xh = 1
	IH = int32(*(*uint16)(unsafe.Add(a, uint32(xg<<(uint(xh)%32))+uint32(_consts[60]))))
	II = int32(*(*uint16)(unsafe.Add(a, uint32(IH<<8+11004208+(dR-xg<<7)<<(uint(xh)%32)))))
	IJ = *(*int32)(unsafe.Add(a, uint32(II*12)+uint32(_consts[72])))
	if IJ == 0 {
		cw = dQ
		goto L
	}
qm:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = xe | 384
	cw = dQ
L:
	mK = 0
	IK = m.G0
	xi = 528
	dk = IK - xi
	m.G0 = dk
	*(*int32)(unsafe.Add(a, uint32(dk)+524)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(i)+64))
	xj = mL & 524288
	xk = int32(uint32(xj) >> 19)
	IL = int32(*(*uint16)(unsafe.Add(a, uint32(i)+110)))
	IM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+108)))
	mM = i + IL*IM + 112
	xl = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if xl&xi != 0 {
		mS = xl
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	xm = 1
	m.StepsLeft = c - 1
	IN = Fn12126(m, i, mM, xk, int32(uint32(mL)>>17)&xm, dk)
	a = m.M
	c = m.StepsLeft
	switch IN - xm {
	case 0:
		goto qn
	default:
	case 2:
		goto qo
	}
	IO = *(*int32)(unsafe.Add(a, uint32(i)+72))
	mS = IO
dl:
	if mS&8396800 != 0 {
		e9 = mK
		goto ao
	}
	IW = int32(*(*uint16)(unsafe.Add(a, uint32(i)+106)))
	if 128 < uint32(IW) {
		e9 = mK
		goto ao
	}
	xw = 0
	*(*int32)(unsafe.Add(a, uint32(dk))) = xw
	m.StepsLeft = c - 1
	mT = Fn12127(m, i, mM, mM, xk, xw, dk+524, dk)
	a = m.M
	c = m.StepsLeft
	switch mT + 3 {
	case 0:
		goto qp
	case 1:
		e9 = 2
		goto ao
	case 2:
		goto qq
	default:
	}
	xx = 65535
	if xx <= mT {
		goto qr
	}
	xy = mT
qs:
	*(*uint16)(unsafe.Add(a, uint32(i)+102)) = uint16(xy)
qq:
	e9 = 0
ao:
	m.G0 = dk + 528
	if e9 == 0 {
		goto qt
	}
	mV = 131
qu:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = mV
	xA = mV
	goto pc
pU:
	HL = m.G0
	bY = HL - 48
	m.G0 = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = 1000
	wv = e + 17444
	ww = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	ig = int32(uint32(ww)>>17) & 1
	wx = ww & 524288
	ih = int32(uint32(wx) >> 19)
	ad = aX
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 170 < uint32(bd) {
		goto qv
	}
	if uint32((bd-33)&255) <= 64 {
		goto qw
	}
	if 2 < uint32((bd-110)&255) {
		dM = bd
		goto qx
	}
	if bd == 112 {
		goto qy
	}
	mw = ad + 33
qz:
	wG = int32(*(*uint8)(unsafe.Add(a, uint32(mw))))
	wH = wG - 98
	if 7 < uint32(wH&255) {
		goto A
	}
	HT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	wI = bY + 16
	m.StepsLeft = c - 1
	mx = Fn12123(m, ad, ih, ig, HT, wI)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = (wG ^ -1) & 1
	if mx == 0 {
		goto A
	}
	m.StepsLeft = c - 1
	HU = Fn12124(m, mx, ih, ig, wv, wI, mx, bY+12)
	a = m.M
	c = m.StepsLeft
	if HU == 0 {
		goto A
	}
	Jd = int64(base.Ui64(int64(7885077735510076010)) >> (uint(base.I64_extend_i32_u(wH)&255<<3) % 64))
	*(*uint8)(unsafe.Add(a, uint32(mw))) = uint8(Jd)
A:
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	dM = HV
qx:
	switch dM - 85 {
	case 0, 1, 2, 3, 4, 5, 9, 10, 11:
		goto qA
	case 6, 7, 8, 12:
		goto qB
	case 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 32, 33:
		dN = ad
		goto B
	case 27:
		goto qC
	case 34:
		goto qD
	default:
	}
	wJ = dM - 154
	if uint32(wJ) <= 8 {
		goto qE
	}
qF:
	if dM != 0 {
		dN = ad
		goto B
	}
	wO = dM
qG:
	m.G0 = bY + 48
	if wO != 0 {
		mV = 180
		goto qu
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(i)+64))
	gl = H5
	goto pV
B:
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+uint32(_consts[68]))))
	ik = dN + H3
	if base.B2i32(wx == 0)|base.B2i32(55 < uint32((dM-29)&255)) != 0 {
		ad = ik
		goto bk
	}
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(ik-1))))
	if uint32(wP) < 192 {
		ad = ik
		goto bk
	}
	H4 = int32(*(*uint8)(unsafe.Add(a, uint32(wP&63)+uint32(_consts[8]))))
	ad = ik + H4
	goto bk
qv:
	wO = -1
	goto qG
qw:
	if uint32(bd) <= 97 {
		goto qH
	}
	wA = bd
qI:
	ii = wA
bl:
	wB = bd - ii + 33
	mv = wB & 255
	if uint32(mv) <= 40 {
		goto qJ
	}
	ij = 0
qK:
	wC = mv - 33
	if uint32(wC) <= 4 {
		goto qL
	}
qM:
	wE = base.B2i32(mv == 39)
qN:
	*(*int32)(unsafe.Add(a, uint32(bY)+20)) = wE
	if ij == 0 {
		goto A
	}
	m.StepsLeft = c - 1
	HO = Fn12124(m, ij, ih, ig, wv, bY+16, ij, bY+12)
	a = m.M
	c = m.StepsLeft
	if HO == 0 {
		goto A
	}
	wF = wB - 33
	if 7 < uint32(wF&255) {
		goto A
	}
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	HQ = HP + base.I32_wrap_i64(int64(base.Ui64(int64(361983447302408201))>>(uint(base.I64_extend_i32_u(wF<<3)&248)%64)))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(HQ)
	goto A
qH:
	if 84 < uint32(bd) {
		goto qO
	}
	if 71 < uint32(bd) {
		goto qP
	}
	if 58 < uint32(bd) {
		goto qQ
	}
	wy = 46
	if uint32(bd) < uint32(wy) {
		goto qR
	}
	wz = wy
qS:
	wA = wz
	goto qI
qO:
	ii = 85
	goto bl
qP:
	ii = 72
	goto bl
qQ:
	ii = 59
	goto bl
qR:
	wz = 33
	goto qS
qJ:
	HM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	m.StepsLeft = c - 1
	HN = Fn12123(m, ad, ih, ig, HM, bY+16)
	a = m.M
	c = m.StepsLeft
	ij = HN
	goto qK
qL:
	wD = 1
	if wD<<(uint(wC)%32)&21 != 0 {
		wE = wD
		goto qN
	}
	goto qM
qy:
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	mw = HR + (ad + HS<<8)
	goto qz
qE:
	if int32(1)<<(uint(wJ)%32)&341 == 0 {
		goto qF
	}
	H2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	dN = ad + H2
	goto B
qC:
	H0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	H1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	dN = H0 + (ad + H1<<8)
	goto B
qD:
	HY = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+6)))
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+5)))
	dN = HY + (ad + HZ<<8)
	goto B
qB:
	wM = 2
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	if uint32((HX-15)&255) < uint32(wM) {
		goto qT
	}
	wN = 0
qU:
	dN = ad + wN
	goto B
qA:
	wK = 2
	HW = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if uint32((HW-15)&255) < uint32(wK) {
		goto qV
	}
	wL = 0
qW:
	dN = ad + wL
	goto B
qV:
	wL = wK
	goto qW
qT:
	wN = wM
	goto qU
p2:
	if int32(1)<<(uint(il)%32)&134217734 != 0 {
		goto J
	}
	goto p3
pY:
	m.StepsLeft = c - 1
	Ih = Fn12144(m, be, ae, gm, 1, ae)
	a = m.M
	c = m.StepsLeft
	if Ih == 0 {
		a2 = ae
		goto f
	}
	goto J
p1:
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(be)+2)))
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(be)+1)))
	If = int32(*(*uint8)(unsafe.Add(a, uint32(Id+(be+Ie<<8)))))
	if If != 120 {
		a2 = ae
		goto f
	}
	m.StepsLeft = c - 1
	Ig = Fn12144(m, be, ae, gm, ae, ae)
	a = m.M
	c = m.StepsLeft
	if Ig != 0 {
		goto J
	}
	a2 = ae
	goto f
pX:
	m.StepsLeft = c - 1
	Ic = Fn12144(m, be, ae, gm, ae, 1)
	a = m.M
	c = m.StepsLeft
	if Ic != 0 {
		goto J
	}
	a2 = ae
	goto f
p0:
	wR = 1
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+4)))
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(be)+3)))
	wS = H9 | Ia<<8
	if 32 <= uint32(wS) {
		goto qX
	}
	wT = wR << (uint(wS) % 32)
qY:
	m.StepsLeft = c - 1
	Ib = Fn12144(m, be, wT|ae, gm, ae, ae)
	a = m.M
	c = m.StepsLeft
	if Ib != 0 {
		goto J
	}
	a2 = ae
	goto f
pZ:
	m.StepsLeft = c - 1
	H8 = Fn12144(m, be, ae, gm, ae, ae)
	a = m.M
	c = m.StepsLeft
	if H8 != 0 {
		goto J
	}
	a2 = ae
	goto f
qX:
	wT = wR
	goto qY
qb:
	IB = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if IB < 0 {
		dO = e8
		cv = in
		dP = gq
		goto K
	}
	iq = 0
	m.StepsLeft = c - 1
	IC = Fn12146(m, aX, iq, e+17444, iq, iq)
	a = m.M
	c = m.StepsLeft
	if IC == iq {
		dO = e8
		cv = in
		dP = gq
		goto K
	}
	ID = *(*int32)(unsafe.Add(a, uint32(i)+72))
	mE = e8
	mF = gq
	mG = ID | 512
	mH = 0
	goto dk
p4:
	Ip = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	aY = Ip
	dj = wY
	goto qc
qZ:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = mB
	e8 = mC
	goto qa
dm:
	It = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+2)))
	Iu = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+1)))
	w8 = It + (gp + Iu<<8)
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(w8))))
	if Iv == 120 {
		gp = w8
		w0 = 239
		ip = mB
		mz = mC
		goto p5
	}
	goto qZ
p6:
	Is = *(*int32)(unsafe.Add(a, uint32(w1<<2)+uint32(_consts[73])))
	w2 = Is
	goto p7
p8:
	m.StepsLeft = c - 1
	w7 = Fn12145(m, w4, io+12, in+(base.B2i32(cu == 127)|base.B2i32(cu == 131)))
	a = m.M
	c = m.StepsLeft
	mA = *(*int32)(unsafe.Add(a, uint32(io)+12))
	if 4294967293 < uint32(mA) {
		goto z
	}
	if 4294967293 < uint32(ip) {
		goto q0
	}
	if base.B2i32(w7 != mz)|base.B2i32(mA != ip) != 0 {
		goto z
	}
	mB = ip
	mC = mz
	goto dm
q0:
	mB = mA
	mC = w7
	goto dm
bj:
	goto z
p9:
	if cu == 43 {
		goto z
	}
	goto z
qd:
	w9 = base.B2i32(128 <= uint32(aY))
	goto qe
qf:
	Iw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	Ix = int32(*(*uint8)(unsafe.Add(a, uint32(Iw+aY))))
	if aY == Ix {
		dO = aY
		cv = gr
		dP = dj
		goto K
	}
	mE = aY
	mF = dj
	mG = mD | 48
	mH = 1
	goto dk
qg:
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))))
	if IE&128 != 0 {
		dQ = cv
		goto qi
	}
	goto qh
qj:
	xf = base.B2i32(128 <= uint32(dR))
	goto qk
ql:
	IF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	IG = int32(*(*uint8)(unsafe.Add(a, uint32(IF+dR))))
	if dR != IG {
		goto qm
	}
	cw = dQ
	goto L
qo:
	e9 = 1
	goto ao
qn:
	xn = -1
	dl = xn
	dS = xn
	bf = 0
	mN = i + 20
q1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bf) <= 255 {
		goto q2
	}
	gs = *(*int32)(unsafe.Add(a, uint32(i)+72))
	mR = 64
	if dl < 0 {
		gt = mR
		gu = gs
		goto aI
	}
	if gs&128 == 0 {
		goto dn
	}
	xt = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if xt == dl {
		gt = mR
		gu = gs
		goto aI
	}
	if dS < 0 {
		goto dn
	}
	if dS == xt {
		gt = mR
		gu = gs
		goto aI
	}
dn:
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = dl
	if 0 <= dS {
		goto q3
	}
	xu = 16
q4:
	gt = xu
	gu = gs
aI:
	xv = gt | gu
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = xv
	mS = xv
	goto dl
ap:
	IV = *(*int32)(unsafe.Add(a, uint32(i)+72))
	gt = 64
	gu = IV
	goto aI
q2:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(mN))))
	if ir == 0 {
		mP = dl
		mQ = dS
		goto do
	}
	xo = ir & (ir - 1)
	if xo != 0 {
		goto ap
	}
	if xo != 0 {
		av = bf
		goto n
	}
	switch base.I32_ctz(ir) - 1 {
	case 0:
		goto q5
	case 1:
		goto q6
	case 2:
		goto q7
	case 3:
		goto q8
	case 4:
		goto q9
	case 5:
		goto ra
	case 6:
		goto rb
	default:
	}
	av = bf
n:
	if 127 < uint32(av) {
		goto rc
	}
	xp = 0
rd:
	if xp != 0 {
		goto ap
	}
	if dl < 0 {
		goto re
	}
	if 0 <= dS {
		goto ap
	}
	IP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	xq = int32(*(*uint8)(unsafe.Add(a, uint32(IP+av)+256)))
	if mL&655360 == 0 {
		mO = xq
		goto dp
	}
	IQ = int32(*(*uint16)(unsafe.Add(a, uint32(base.B2i32(127 < uint32(av))<<1)+uint32(_consts[60]))))
	is = 128
	IR = base.B2i32(uint32(av) < uint32(is))
	if uint32(av) < uint32(is) {
		goto rf
	}
	xr = av - is
rg:
	IS = int32(*(*uint16)(unsafe.Add(a, uint32(IQ<<8+11004208+xr<<1))))
	xs = IS * 12
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(xs)+uint32(_consts[74]))))
	if IT != 0 {
		goto ap
	}
	if uint32(av) < uint32(is) {
		mO = xq
		goto dp
	}
	IU = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[72])))
	mO = IU + av
dp:
	if dl != mO {
		goto ap
	}
	mP = dl
	mQ = av
do:
	dl = mP
	dS = mQ
	bf = bf + 8
	mN = mN + 1
	goto q1
rb:
	av = bf | 7
	goto n
ra:
	av = bf | 6
	goto n
q9:
	av = bf | 5
	goto n
q8:
	av = bf | 4
	goto n
q7:
	av = bf | 3
	goto n
q6:
	av = bf | 2
	goto n
q5:
	av = bf | 1
	goto n
rc:
	xp = xj
	goto rd
re:
	mP = av
	mQ = dS
	goto do
rf:
	xr = av
	goto rg
q3:
	xu = 48
	goto q4
qp:
	e9 = 3
	goto ao
qr:
	xy = xx
	goto qs
qt:
	if cw != 0 {
		goto rh
	}
	xz = 1
ri:
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+72)))
	if int32(uint32(IX&64)>>6) != 0 {
		goto rj
	}
	mU = cw
rk:
	IY = int32(*(*uint16)(unsafe.Add(a, uint32(i)+102)))
	if uint32(mU) <= uint32(IY) {
		bD = e
		gv = i
		cx = as
		goto aq
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+102)) = uint16(mU)
	bD = e
	gv = i
	cx = as
	goto aq
rh:
	xz = cw
	goto ri
rj:
	mU = xz
	goto rk
du:
	I1 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	I2 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	m.StepsLeft = c - 1
	m.T0[I2].(func(*base.Module, int32, int32))(m, xL, I1)
	a = m.M
	c = m.StepsLeft
	I3 = m.ExcPending
	if I3 != 0 {
		goto g
	}
	goto dv
dw:
	I5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[29])))
	I6 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	I7 = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	m.StepsLeft = c - 1
	m.T0[I7].(func(*base.Module, int32, int32))(m, I5, I6)
	a = m.M
	c = m.StepsLeft
	I8 = m.ExcPending
	if I8 != 0 {
		goto g
	}
	goto bm
	goto bm
}
func Fn13808(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z0, d, j, fF, g, h, r, fG, ks, kt, k, z1, e, z2, fH, ku int32
	var fI, z3, kv, z4, kw, l, n, cH, w, c, kx, cI, fJ, cJ, ky, a9 int32
	var fK, cK, kz, kA, kB, z5, z6, kC, fL, fM, z7, z8, z9, kD, Aa, Ab int32
	var Ac, Ad, Ae, aA, kE, Af, kF, Ag, Ah, Ai, kG, kH, kI, Aj, kJ, kK int32
	var kL, kM, kN, kO, fN, kP, x, L, kQ, ba, kR, kS, bb, kT, kU, cL int32
	var kV, kW, bc, cM, cN, kX, kY, fO, kZ, cO, cP, bd, fP, be, bf, Ak int32
	var k0, k1, k2, k3, k4, Al, Am, k5, An, Ao, Ap, Aq, cQ, k6, bg, fQ int32
	var cR, k7, k8, k9, Ar, As, la, fR, fS, At, Au, Av, lb, Aw, Ax, Ay int32
	var Az, AA, aB, lc, AB, ld, AC, AD, AE, le, lf, lg, AF, lh, li, lj int32
	var lk, ll, lm, fT, ln, y, N, lo, bh, lp, lq, bi, lr, ls, cS, lt int32
	var lu, bj, cT, cU, lv, lw, fU, lx, cV, cW, bk, fV, bl, bm, AG, ly int32
	var lz, lA, lB, lC, AH, AI, lD, AJ, AK, AL, cX, lE, bn, fW, cY, lF int32
	var lG, lH, AM, AN, lI, fX, fY, AO, AP, AQ, lJ, AR, AS, AT, AU, AV int32
	var aC, ad, O, lK, bo, lL, lM, bp, lN, lO, cZ, lP, lQ, bq, c0, c1 int32
	var lR, lS, fZ, lT, c2, c3, br, f0, bs, bt, AW, lU, lV, lW, lX, lY int32
	var AX, AY, lZ, AZ, A0, A1, A2, c4, l1, bu, f1, c5, l2, l3, l4, A3 int32
	var A4, l5, f2, f3, A5, A6, A7, l6, A8, A9, Ba, Bb, Bc, aD, ae, P int32
	var l7, bv, l8, l9, bw, ma, mb, c6, mc, md, bx, c7, c8, me, mf, f4 int32
	var mg, c9, da, by, f5, bz, bA, Bd, mh, mi, mj, mk, ml, Be, Bf, mm int32
	var Bg, Bh, Bi, db, mn, bB, f6, dc, mo, mp, mq, Bj, Bk, mr, f7, f8 int32
	var Bl, Bm, Bn, ms, Bo, Bp, Bq, Br, Bs, aE, Bt, Bu, Bv, Bw, Bx, dd int32
	var mt, bC, f9, de, mu, mv, mw, By, Bz, mx, ga, gb, BA, BB, BC, my int32
	var BD, BE, BF, BG, BH, aF, mz, mA, mB, mC, mD, mE, bD, BI, BJ, mF int32
	var df, mG, mH, mI, mJ, mK, BK, mL, gc, mM, mN, mO, mP, BL, BM, mQ int32
	var z, mR, BN, mS, dg, aG, gd, mT, mU, mV, mW, A, B, ge, mX, mY int32
	var mZ, m0, s, m1, gf, m2, m3, m4, m5, gg, m6, m7, m8, m9, na, nb int32
	var gh, gi, nc, nd, ne, nf, gj, gk, ng, nh, ni, nj, aH, dh, BO, gl int32
	var gm, nk, gn, nl, nm, di, BP, gp, gq, nn, gr, no, np, nq, BQ, nr int32
	var BR, BS, ns, nt, nu, BT, nv, nw, BU, nx, BV, ny, BW, nz, BX, BY int32
	var BZ, B0, B1, B2, nA, nB, B3, nC, B4, B5, B6, B7, B8, B9, Ca, nD int32
	var dj, Cb, Cc, Cd, Ce, nE, dk, Cf, Cg, Ch, Ci, nF, dl, Cj, Ck, Cl int32
	var Cm, nG, Q, nH, Cn, gs, bE, Co, nI, nJ, nK, nL, Cp, Cq, nM, nN int32
	var gt, gu, bF, aI, dm, gv, nO, Cr, nP, gw, nQ, gx, gy, nR, Cs, gz int32
	var nS, Ct, nT, Cu, Cv, nU, Cw, Cx, nV, Cy, bG, Cz, CA, CB, CC, gA int32
	var nW, nX, CD, CE, nY, gB, nZ, CF, n0, gC, CG, n1, gD, CH, gE, CI int32
	var CJ, CK, n2, n3, CL, CM, n4, CN, CO, CP, CQ, CR, CS, n5, CT, CU int32
	var CV, CW, gF, n6, af, CX, bH, CY, gG, CZ, gH, C0, n7, dn, C1, C2 int32
	var gI, n8, n9, oa, ob, oc, aJ, aK, od, C3, C4, C5, oe, C6, C7, gJ int32
	var C8, of, C9, gK, do, Da, og, aL, oh, oi, Db, dp, dq, Dc, gL, dr int32
	var bI, Dd, gM, De, oj, Df, Dg, ok, ds, Dh, ol, Di, dt, gN, gO, om int32
	var on, oo, op, Dj, du, dv, dw, Dk, oq, Dl, bJ, dx, R, dy, Dm, gP int32
	var aM, gQ, or, Dn, os, dz, dA, Do, gR, gS, dB, bK, Dp, gT, Dq, gU int32
	var Dr, ot, dC, Ds, Dt, gV, ou, ov, ow, ox, C, D, Du, dD, Dv, oy int32
	var gW, gX, dE, Dw, gY, dF, oz, oA, oB, Dx, bL, aN, gZ, Dy, oC, Dz int32
	var oD, oE, oF, aO, bM, g0, oG, DA, oH, oI, dG, g1, oJ, oK, DB, bN int32
	var oL, DC, DD, g2, oM, oN, oO, oP, oQ, oR, oS, oT, bO, bP, bQ, DE int32
	var DF, g3, DG, oU, DH, DI, DJ, oV, DK, DL, DM, DN, DO, g4, DP, DQ int32
	var oW, oX, DR, oY, DS, DT, g5, DU, DV, g6, g7, dH, oZ, DW, o0, i int32
	var g8, DX, o1, DY, DZ, o2, o3, p, D0, o4, o5, o6, o7, bR, t, g9 int32
	var dI, dJ, ha, D1, o, dK, D2, E, ag, D3, D4, o8, bS, hb, o9, hc int32
	var pa, dL, dM, pb, pc, pd, hd, dN, pe, pf, he, hf, hg, pg, ph, bT int32
	var hh, pi, pj, hi, pk, hj, dO, pl, pm, pn, po, pp, pq, bU, dP, dQ int32
	var dR, dS, D5, dT, D6, D7, D8, hk, pr, hl, D9, hm, hn, dU, ho, hp int32
	var ps, q, bV, bW, pt, pu, u, pv, dV, Ea, pw, px, py, ah, pz, Eb int32
	var pA, Ec, pB, Ed, pC, Ee, pD, pE, hq, pF, pG, Ef, pH, pI, pJ, pK int32
	var hr, dW, pL, Eg, pM, Eh, pN, Ei, pO, pP, Ej, pQ, bX, pR, hs, pS int32
	var dX, dY, pT, pU, pV, ht, dZ, pW, pX, hu, hv, hw, pY, pZ, bY, hx int32
	var p0, p1, hy, p2, hz, d0, p3, p4, p5, p6, p7, p8, bZ, d1, d2, d3 int32
	var d4, Ek, d5, El, Em, En, hA, p9, hB, Eo, hC, hD, d6, hE, hF, qa int32
	var hG, qb, hH, qc, d7, d8, qd, qe, qf, hI, d9, qg, qh, hJ, hK, hL int32
	var qi, qj, b0, hM, qk, ql, hN, qm, hO, ea, qn, qo, qp, qq, qr, qs int32
	var b1, eb, ec, ed, ee, Ep, ef, Eq, Er, Es, hP, qt, hQ, Et, hR, hS int32
	var eg, hT, hU, qu, hV, qv, qw, qx, S, qy, Eu, eh, Ev, qz, qA, qB int32
	var qC, hW, Ew, Ex, qD, Ey, qE, Ez, EA, qF, EB, EC, ED, EE, EF, EG int32
	var qG, hX, b2, EH, EI, EJ, EK, EL, qH, EM, EN, qI, EO, EP, EQ, ER int32
	var ES, qJ, ET, EU, qK, EV, EW, qL, ei, EX, EY, qM, EZ, qN, qO, hY int32
	var qP, hZ, E0, E1, E2, qQ, qR, qS, E3, E4, qT, E5, E6, E7, E8, E9 int32
	var Fa, Fb, qU, Fc, Fd, ej, Fe, Ff, Fg, qV, Fh, Fi, h0, qW, ek, b3 int32
	var Fj, Fk, Fl, qX, Fm, Fn, qY, Fo, Fp, Fq, Fr, Fs, qZ, Ft, Fu, q0 int32
	var Fv, Fw, q1, Fx, q2, q3, q4, Fy, F, q5, q6, q7, h1, q8, h2, Fz int32
	var FA, b4, q9, ra, rb, FB, FC, rc, FD, FE, FF, FG, FH, FI, el, ai int32
	var em, FJ, b5, b6, FK, rd, FL, re, h3, rf, FM, FN, b7, b8, rg, FO int32
	var FP, rh, h4, ri, FQ, FR, h5, FS, FT, FU, h6, en, FV, h7, rj, aj int32
	var FW, FX, rk, FY, FZ, F0, F1, F2, F3, rl, F4, F5, F6, F7, F8, F9 int32
	var rm, Ga, Gb, rn, Gc, Gd, Ge, Gf, Gg, ro, Gh, Gi, rp, Gj, Gk, rq int32
	var eo, Gl, h8, Gm, Gn, Go, Gp, Gq, rr, Gr, rs, Gs, ep, rt, Gt, ru int32
	var rv, Gu, h9, Gv, ak, ia, ib, Gw, rw, Gx, rx, Gy, Gz, GA, GB, GC int32
	var GD, GE, ry, rz, GF, rA, GG, GH, GI, GJ, GK, GL, GM, GN, rB, GO int32
	var GP, GQ, GR, GS, GT, GU, b9, ic, id, ie, GV, GW, rC, GX, GY, GZ int32
	var G1, G2, G3, G4, eq, T, al, ig, ca, rD, ih, aP, G5, G6, G7, rE int32
	var G8, G9, Ha, Hb, Hc, Hd, He, rF, rG, Hf, rH, Hg, Hh, Hi, Hj, Hk int32
	var Hl, Hm, Hn, rI, Ho, Hp, Hq, Hr, Hs, Ht, Hu, am, Hv, rJ, Hw, Hx int32
	var Hy, Hz, HA, HB, HC, rK, er, HD, ii, ij, rL, ik, rM, rN, rO, HE int32
	var HF, rP, an, HG, il, HH, HI, HJ, rQ, im, HK, HL, HM, HN, HO, HP int32
	var HQ, HR, rR, HS, rS, rT, HT, HU, rU, HV, HW, HX, HY, HZ, H0, H1 int32
	var H2, H3, H4, H5, es, H6, H7, H8, rV, in, io, H9, Ia, Ib, rW, rX int32
	var Ic, Id, Ie, rY, If, Ig, Ih, Ii, Ij, Ik, Il, Im, rZ, aQ, In, r0 int32
	var Io, Ip, Iq, et, Ir, Is, r1, It, ip, Iu, Iv, r2, Iw, Ix, Iy, iq int32
	var Iz, IA, r3, r4, r5, r6, r7, ir, IB, IC, ID, is, IE, IF, it, cb int32
	var r8, ao, IG, r9, sa, aR, iu, eu, IH, iv, II, IJ, IK, ev, sb, sc int32
	var sd, se, iw, ix, sf, IL, sg, sh, si, sj, IM, sk, sl, sm, cc, sn int32
	var ap, IN, so, ew, sp, ex, ey, sq, IO, iy, IP, iz, IQ, IR, iA, sr int32
	var iB, ss, st, su, IS, IT, sv, IU, sw, sx, sy, sz, IV, iC, IW, sA int32
	var IX, IY, sB, IZ, iD, sC, sD, I0, sE, iE, I1, sF, I2, I3, I4, I5 int32
	var sG, sH, I6, I7, I8, I9, Ja, sI, Jb, Jc, Jd, Je, Jf, sJ, iF, Jg int32
	var sK, Jh, Ji, sL, Jj, Jk, Jl, Jm, Jn, Jo, sM, Jp, Jq, Jr, Js, Jt int32
	var sN, iG, Ju, Jv, iH, Jw, sO, Jx, Jy, Jz, JA, JB, JC, JD, JE, JF int32
	var JG, JH, ez, JI, eA, JJ, sP, JK, JL, sQ, sR, JM, JN, sS, JO, JP int32
	var JQ, JR, JS, JT, JU, JV, JW, sT, sU, JX, JY, sV, JZ, J0, J1, J2 int32
	var J3, J4, J5, sW, eB, J6, eC, sX, sY, J7, J8, J9, Ka, Kb, Kc, Kd int32
	var Ke, Kf, Kg, Kh, Ki, Kj, Kk, sZ, Kl, Km, Kn, Ko, Kp, Kq, Kr, Ks int32
	var Kt, Ku, Kv, Kw, s0, Kx, Ky, Kz, KA, KB, KC, KD, KE, KF, KG, KH int32
	var KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, s1, KS, iI, eD, aS, s2 int32
	var iJ, cd, iK, s3, KT, s4, iL, iM, s5, iN, iO, s6, aT, KU, s7, s8 int32
	var s9, KV, ta, KW, KX, KY, KZ, K0, K1, iP, eE, tb, iQ, tc, K2, td int32
	var te, aU, K3, tf, tg, K4, iR, K5, th, K6, K7, K8, K9, ti, tj, tk int32
	var La, tl, Lb, Lc, tm, Ld, Le, Lf, Lg, eF, Lh, Li, tn, Lj, Lk, Ll int32
	var to, Lm, Ln, Lo, Lp, Lq, Lr, tp, tq, Ls, aq, aV, ce, Lt, Lu, Lv int32
	var tr, ts, tt, tu, tv, tw, tx, cf, ty, tz, tA, tB, Lw, Lx, Ly, Lz int32
	var tC, tD, tE, tF, cg, G, LA, LB, tG, iS, tH, tI, tJ, iT, LC, LD int32
	var LE, LF, ar, LG, iU, LH, LI, LJ, LK, LL, tK, tL, LM, LN, tM, LO int32
	var LP, LQ, LR, LS, LT, LU, tN, eG, LV, eH, tO, tP, LW, LX, LY, LZ int32
	var L0, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi, as, iV, eI, tQ, tR, v int32
	var aW, ch, Mj, tS, tT, tU, tV, Mk, Ml, Mm, Mn, tW, tX, tY, tZ, H int32
	var ci, Mo, Mp, t0, iW, t1, t2, t3, iX, Mq, t4, t5, Mr, Ms, Mt, t6 int32
	var Mu, Mv, Mw, Mx, My, Mz, MA, MB, MC, MD, t7, ME, eJ, iY, eK, MF int32
	var MG, iZ, eL, i0, t8, eM, MH, i1, t9, MI, i2, MJ, MK, i3, i4, i5 int32
	var ua, ub, uc, ML, MM, i6, ud, MN, i7, eN, cj, MO, MP, ue, uf, ug int32
	var aX, i8, eO, MQ, i9, MR, MS, MT, eP, uh, ui, uj, ja, jb, uk, MU int32
	var ul, um, un, jc, jd, uo, je, up, MV, at, MW, MX, eQ, jf, MY, jg int32
	var MZ, uq, eR, M0, M1, jh, ur, us, ut, uu, uv, U, V, M2, M3, ji int32
	var uw, jj, ux, M4, au, M5, M6, eS, jk, M7, jl, M8, uy, eT, M9, Na int32
	var jm, uz, uA, uB, uC, uD, W, X, Nb, jn, Y, Nc, jo, uE, uF, eU int32
	var uG, eV, eW, Nd, eX, jp, Ne, uH, Nf, uI, Ng, jq, uJ, uK, uL, jr int32
	var js, uM, Nh, uN, uO, uP, Ni, jt, uQ, ju, uR, Nj, av, Nk, Nl, eY int32
	var jv, Nm, jw, Nn, uS, eZ, No, Np, jx, uT, uU, uV, uW, uX, Z, aa int32
	var jy, uY, aw, Nq, ck, Nr, jz, Ns, jA, Nt, uZ, e0, Nu, Nv, jB, u0 int32
	var u1, u2, u3, u4, aY, aZ, jC, Nw, e1, u5, u6, u7, Nx, u8, Ny, Nz int32
	var u9, va, NA, NB, vb, vc, cl, NC, ND, NE, NF, cm, NG, vd, ve, NH int32
	var vf, NI, NJ, NK, e2, vg, jD, NL, e3, NM, jE, e4, vh, vi, NN, a0 int32
	var vj, jF, vk, NO, vl, NP, vm, vn, vo, a1, cn, jG, vp, NQ, vq, vr int32
	var vs, I, NR, NS, NT, e5, NU, vt, e6, NV, vu, e7, NW, NX, vv, e8 int32
	var NY, vw, e9, co, NZ, N0, jH, vx, jI, vy, vz, jJ, N1, vA, vB, jK int32
	var N2, vC, N3, fa, vD, N4, vE, N5, fb, vF, fc, vG, fd, vH, N6, vI int32
	var N7, N8, vJ, vK, N9, vL, vM, vN, Oa, vO, vP, vQ, vR, vS, vT, jL int32
	var jM, J, ab, vU, cp, vV, vW, cq, vX, vY, fe, vZ, v0, cr, ff, fg int32
	var v1, v2, jN, v3, fh, fi, cs, jO, ct, cu, Ob, v4, v5, v6, v7, v8 int32
	var Oc, Od, v9, Oe, Of, Og, Oh, wa, wb, Oi, wc, wd, we, wf, wg, wh int32
	var jP, wi, K, ac, wj, cv, wk, wl, cw, wm, wn, fj, wo, wp, cx, fk int32
	var fl, wq, wr, jQ, ws, fm, fn, cy, jR, cz, cA, Oj, wt, wu, wv, ww int32
	var wx, Ok, Ol, wy, Om, On, Oo, fo, wz, cB, jS, fp, wA, wB, wC, Op int32
	var Oq, wD, jT, jU, Or, Os, Ot, wE, Ou, Ov, Ow, Ox, Oy, a2, ax, wF int32
	var fq, Oz, OA, OB, OC, OD, OE, OF, OG, OH, OI, OJ, OK, OL, jV, wG int32
	var ay, OM, cC, ON, jW, OO, jX, OP, wH, fr, OQ, OR, jY, wI, wJ, wK int32
	var wL, wM, a3, a4, OS, jZ, wN, fs, wO, wP, OT, wQ, OU, OV, wR, wS int32
	var OW, OX, j0, wT, ft, wU, wV, OY, wW, OZ, wX, O0, wY, wZ, O1, fu int32
	var O2, O3, w0, j1, w1, O4, O5, O6, w2, O7, O8, w3, j2, w4, az, O9 int32
	var cD, Pa, j3, Pb, j4, Pc, w5, fv, Pd, Pe, j5, w6, w7, w8, w9, xa int32
	var a5, a6, Pf, j6, xb, Pg, j7, xc, Ph, xd, Pi, Pj, xe, Pk, Pl, xf int32
	var Pm, cE, Pn, j8, xg, Po, j9, xh, Pp, xi, Pq, Pr, xj, Ps, Pt, xk int32
	var Pu, cF, xl, xm, a7, xn, fw, xo, Pv, xp, xq, xr, xs, a8, xt, fx int32
	var xu, xv, ka, xw, xx, Pw, fy, Px, Py, Pz, PA, kb, PB, fz, PC, xy int32
	var fA, xz, PD, PE, xA, xB, xC, PF, PG, xD, PH, xE, xF, PI, PJ, xG int32
	var PK, PL, PM, xH, PN, kc, xI, xJ, PO, PP, xK, PQ, xL, kd, xM, xN int32
	var xO, xP, PR, xQ, ke, xR, xS, xT, xU, PS, PT, PU, PV, PW, PX, PY int32
	var PZ, xV, kf, kg, kh, xW, xX, xY, xZ, cG, x0, ki, fB, P0, kj, x1 int32
	var x2, x3, P1, P2, P3, P4, x4, x5, P5, P6, P7, P8, P9, x6, Qa, Qb int32
	var Qc, x7, Qd, Qe, Qf, x8, Qg, Qh, x9, Qi, ya, yb, yc, yd, ye, f int32
	var kk, yf, yg, yh, yi, Qj, kl, yj, yk, yl, ym, Qk, km, yn, yo, yp int64
	var yq, Ql, kn, yr, ys, yt, yu, Qm, ko, yv, yw, yx, yy, Qn, kp, yz int64
	var yA, yB, yC, Qo, yD, fC, yE, yF, yG, yH, Qp, yI, fD, yJ, yK, yL int64
	var yM, Qq, Qr, Qs, Qt, Qu, Qv, Qw, Qx, Qy, Qz, yN, yO, yP, QA, QB int64
	var QC, QD, QE, yQ, QF, QG, yR, yS, yT, yU, QH, yV, yW, yX, yY, QI int64
	var yZ, QJ, QK, y0, y1, y2, y3, y4, y5, y6, QL, y7, QM, y8, y9, QN int64
	var za, zb, zc, zd, QO, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo int64
	var zp, fE, zq, zr, zs, zt, QP, QQ, QR, zu, QS, zv, zw, zx, zy, QT int64
	var QU, zz, QV, QW, QX, QY, zA, QZ, zB, zC, zD, zE, zF, zG, Q0, zH int64
	var zI, zJ, zK, Q1, zL, Q2, Q3, zM, zN, zO, zP, zQ, zR, Q4, Q5, Q6 int64
	var zS, Q7, kq, zT, zU, zV, zW, Q8, zX, kr, zY, zZ, Q9 int64
	_, _, _, _, _, _, _, _, _, _, _ = Al, AH, AX, Be, BO, BP, Co, HD, Oc, Ok, P0
	z0 = m.G0
	d = z0 - 16
	m.G0 = d
	j = l0 + 40
	fF = l0 + 264
	g = l0 + 96
	h = l0 + 68
	r = l0 + 400
	fG = 0
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fG == 1000000 {
		goto bP
	}
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = kt
	k = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	z1 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(k+z1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+328)) = uint8(e)
	z2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))))
	ku = int32(uint32(fH) >> 4)
	fI = z2 - ku
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fI
	if fI < kt {
		goto bQ
	}
	l = fI
bR:
	n = l + fH&15
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cH < n {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = w + l<<2
	switch e {
	case 0, 1, 2, 3, 4, 5:
		goto bS
	case 6, 7:
		goto bT
	case 8, 9:
		goto bU
	case 10:
		goto bV
	case 11:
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
	case 21:
		goto b6
	case 22:
		goto b7
	case 23:
		goto b8
	case 24:
		goto b9
	case 25:
		goto ca
	case 26:
		goto cb
	case 27:
		goto cc
	case 28:
		goto cd
	case 29:
		goto ce
	case 30:
		goto cf
	case 31:
		goto cg
	case 32:
		goto ch
	case 33, 89, 126, 127:
		goto a
	case 34:
		goto ci
	case 35:
		goto cj
	case 36:
		goto ck
	case 37:
		goto cl
	case 38:
		goto cm
	case 39:
		goto cn
	case 40:
		goto co
	case 41:
		goto cp
	case 42:
		goto cq
	case 43:
		goto cr
	case 44:
		goto cs
	case 45:
		goto ct
	case 46, 47:
		goto cu
	case 48, 49:
		goto cv
	case 50, 51:
		goto cw
	case 52, 53:
		goto cx
	case 54, 55:
		goto cy
	case 56:
		goto cz
	case 57:
		goto cA
	case 58, 59:
		goto cB
	case 60:
		goto cC
	case 61:
		goto cD
	case 62, 63:
		goto cE
	case 64:
		goto cF
	case 65:
		goto cG
	case 66:
		goto cH
	case 67:
		goto cI
	case 68:
		goto cJ
	case 69:
		goto cK
	case 70, 71:
		goto cL
	case 72:
		goto cM
	case 73, 74:
		goto cN
	case 75:
		goto cO
	case 76:
		goto cP
	case 77:
		goto cQ
	case 78:
		goto cR
	case 79:
		goto cS
	case 80:
		goto cT
	case 81:
		goto cU
	case 82:
		goto cV
	case 83:
		goto cW
	case 84:
		goto cX
	case 85:
		goto cY
	case 86:
		goto cZ
	case 87:
		goto c0
	case 88:
		goto c1
	case 90:
		goto c2
	case 91:
		goto c3
	case 92:
		goto c4
	case 93:
		goto c5
	case 94:
		goto c6
	case 95:
		goto c7
	case 96:
		goto c8
	case 97:
		goto c9
	case 98:
		goto da
	case 99:
		goto db
	case 100:
		goto dc
	case 101:
		goto dd
	case 102:
		goto de
	case 103:
		goto df
	case 104, 105, 106, 107:
		goto dg
	case 108, 109, 110, 111:
		goto dh
	case 112:
		goto di
	case 113, 114:
		goto dj
	case 115, 116, 117:
		goto dk
	case 118:
		goto dl
	case 119:
		goto dm
	case 120:
		goto dn
	case 121:
		goto do
	case 122:
		goto dp
	case 123:
		goto dq
	case 124:
		goto dr
	case 125:
		goto ds
	case 128:
		goto dt
	case 129:
		goto du
	case 130:
		goto dv
	case 131, 132:
		goto dw
	case 133:
		goto dx
	case 134, 135:
		goto dy
	case 136:
		goto dz
	case 137:
		goto dA
	case 138:
		goto dB
	case 139:
		goto dC
	case 140:
		goto dD
	case 141:
		goto dE
	case 142:
		goto dF
	case 143, 144:
		goto dG
	case 145:
		goto dH
	case 146:
		goto dI
	default:
	}
	if 224 <= uint32(e) {
		goto dJ
	}
	if 192 <= uint32(e) {
		goto dK
	}
	if 184 <= uint32(e) {
		goto dL
	}
	if 176 <= uint32(e) {
		goto dM
	}
	jd = 128
	uo = 16
	je = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if je == 0 {
		U = jd
		V = uo
		goto g
	}
	up = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if up == 0 {
		U = jd
		V = uo
		goto g
	}
	MV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	at = je
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MW = int32(*(*uint8)(unsafe.Add(a, uint32(at+12))))
	if MV != MW {
		goto ah
	}
	MX = int32(*(*uint8)(unsafe.Add(a, uint32(at+16))))
	if MX == 0 {
		goto ah
	}
	eQ = 16
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	MY = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if MY <= jf {
		goto dO
	}
	jg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = jf + jg
	MZ = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	uq = 4
	eR = MZ + jf<<(uint(uq)%32)
	M0 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(eR))) = M0
	*(*int32)(unsafe.Add(a, uint32(eR)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = jg
	M1 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(eR)+4)) = M1 + jg
	jh = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(jh-uq) < 4294967293 {
		goto dP
	}
	ur = l0 + 400 + jh<<3
	us = *(*int32)(unsafe.Add(a, uint32(ur)))
	if us == 0 {
		goto dQ
	}
	ut = *(*int32)(unsafe.Add(a, uint32(at+4)))
	uu = *(*int32)(unsafe.Add(a, uint32(ur)+4))
	if uu < ut {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = uu
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = us
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = ut
	U = jh
	V = 312
g:
	*(*int32)(unsafe.Add(a, uint32(l0+V))) = U
a:
	x7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x7 != 0 {
		f = x7
		goto d
	}
	Qd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Qd
	Qe = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	Qf = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	x8 = Qe + Qf
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = x8
	Qg = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if x8 < Qg {
		goto dS
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if Qh <= 0 {
		goto ai
	}
e:
	x9 = 131
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x9
	f = x9
d:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
z:
	ye = 130
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ye
	f = ye
	goto d
c:
	yd = 134
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = yd
	f = yd
	goto d
aj:
	yc = 156
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = yc
	f = yc
	goto d
ak:
	yb = 140
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = yb
	f = yb
	goto d
A:
	ya = 137
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ya
	f = ya
	goto d
dT:
	f = 0
	goto d
bP:
	ks = 139
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ks
	f = ks
	goto d
ai:
	goto dT
dS:
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+460)))
	if Qi == 0 {
		fG = fG + 1
		goto bO
	}
	goto ai
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	goto a
dU:
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Qc == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 134
	goto k
c2:
	Qa = *(*int32)(unsafe.Add(a, uint32(c)))
	if Qa == 0 {
		goto dV
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.B2i32(Qb != 0)
	goto a
c3:
	P8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if P8 != 0 {
		goto dW
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x6 = base.B2i32(P9 != 0)
dX:
	*(*int32)(unsafe.Add(a, uint32(c))) = x6
	goto a
c4:
	P7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.B2i32(P7 == 0)
	goto a
c5:
	m.StepsLeft = b - 1
	Fn13826(m, l0, c)
	a = m.M
	b = m.StepsLeft
	P6 = m.ExcPending
	if P6 != 0 {
		goto b
	}
	goto a
c6:
	P5 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+296)) = uint16(P5)
	goto a
c7:
	x4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 7 <= uint32(x4) {
		goto dY
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+298)) = uint16(x4)
	goto a
c8:
	P3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P3 + P4
	goto a
c9:
	P1 = *(*int32)(unsafe.Add(a, uint32(c)))
	P2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = P1 - P2
	goto a
da:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cG == 0 {
		goto dZ
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)))
	fB = 0
	zX = base.I64_extend_i32_s(cG)
	P0 = base.B2i32(cG < fB)
	if cG < fB {
		goto d0
	}
	kr = zX
d1:
	if kr == 0 {
		goto d2
	}
	zY = base.I64_extend_i32_s(ki)
	if ki < 0 {
		goto d3
	}
	zZ = zY
d4:
	Q9 = base.I64_div_u_s(zZ<<6, kr)
	kj = base.I32_wrap_i64(Q9)
d5:
	x1 = ki>>31 | 1
	if cG < fB {
		goto d6
	}
	x2 = x1
d7:
	if x2 < 0 {
		goto d8
	}
	x3 = kj
d9:
	*(*int32)(unsafe.Add(a, uint32(c))) = x3
	goto a
db:
	kf = *(*int32)(unsafe.Add(a, uint32(c)))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kq = base.I64_extend_i32_s(int32(64))
	if kq == 0 {
		goto ea
	}
	zT = base.I64_extend_i32_s(kg)
	if kg < 0 {
		goto eb
	}
	zU = zT
ec:
	zV = base.I64_extend_i32_s(kf)
	if kf < 0 {
		goto ed
	}
	zW = zV
ee:
	Q8 = base.I64_div_u_s(zU*zW+int64(uint64(kq)>>1), kq)
	kh = base.I32_wrap_i64(Q8)
ef:
	xW = 0
	xX = kf>>31 | 1
	if kg < xW {
		goto eg
	}
	xY = xX
eh:
	if xY < 0 {
		goto ei
	}
	xZ = kh
ej:
	*(*int32)(unsafe.Add(a, uint32(c))) = xZ
	goto a
dc:
	xV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= xV {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - xV
	goto a
dd:
	PZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0 - PZ
	goto a
de:
	PY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = PY & -64
	goto a
df:
	PX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = (PX + 63) & -64
	goto a
dg:
	PR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+513)))
	if PR != 0 {
		goto ek
	}
	PS = *(*int32)(unsafe.Add(a, uint32(c)))
	PT = *(*int32)(unsafe.Add(a, uint32(fF+e&3<<2)))
	PU = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	m.StepsLeft = b - 1
	PV = m.T0[PU].(func(*base.Module, int32, int32, int32) int32)(m, l0, PS, PT)
	a = m.M
	b = m.StepsLeft
	PW = m.ExcPending
	if PW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = PV
	goto a
dh:
	xL = *(*int32)(unsafe.Add(a, uint32(fF+e&3<<2)))
	kd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= kd {
		goto el
	}
	xP = kd - xL
	*(*int32)(unsafe.Add(a, uint32(c))) = xP >> 31 & xP
	goto a
di:
	xE = *(*int32)(unsafe.Add(a, uint32(c)))
	xF = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(xF) <= uint32(xE) {
		goto em
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if PJ != 3 {
		goto al
	}
	xG = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	PK = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if xG == PK {
		goto al
	}
	PL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	PM = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	m.StepsLeft = b - 1
	xH = Fn13680(m, PL, 4, PM, xF, xG, d)
	a = m.M
	b = m.StepsLeft
	PN = m.ExcPending
	if PN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = xH
	kc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = kc
	if kc != 0 {
		f = kc
		goto d
	}
	xI = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = xI
	xJ = xI << 2
	if xJ != 0 {
		goto en
	}
eo:
	PP = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = PP
	xK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if xK != 0 {
		f = xK
		goto d
	}
al:
	PQ = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	Q5 = int64(*(*int32)(unsafe.Add(a, uint32(l0)+224)))
	Q6 = int64(*(*int32)(unsafe.Add(a, uint32(c)+4)))
	zS = Q5 * Q6
	Q7 = int64(uint64(zS+zS>>63+32768) >> 16)
	*(*uint32)(unsafe.Add(a, uint32(PQ+xE<<2))) = uint32(Q7)
	goto a
dj:
	m.StepsLeft = b - 1
	Fn13826(m, l0, c)
	a = m.M
	b = m.StepsLeft
	PH = m.ExcPending
	if PH != 0 {
		goto b
	}
	goto a
dk:
	ka = *(*int32)(unsafe.Add(a, uint32(c)))
	xw = 0
	xx = int32(uint32(n) >> 1)
	if base.B2i32(xw <= ka)&base.B2i32(uint32(ka) <= uint32(xx)) == xw {
		goto ep
	}
	fy = ka
eq:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n - fy<<1
	Px = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	m.StepsLeft = b - 1
	Py = m.T0[Px].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	Pz = m.ExcPending
	if Pz != 0 {
		goto b
	}
	PA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+296)))
	kb = Py - PA
	PB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	switch PB - 116 {
	case 0:
		goto er
	case 1:
		goto es
	default:
		fz = kb
	}
am:
	if base.B2i32(fy == 0)|base.B2i32(15 < uint32(fz)) != 0 {
		goto a
	}
	PC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+298)))
	xy = fy
	fA = w + l<<2 - 8
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xz = *(*int32)(unsafe.Add(a, uint32(fA+4)))
	PD = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(PD) <= uint32(xz) {
		goto eu
	}
	xA = *(*int32)(unsafe.Add(a, uint32(fA)))
	if xA&240 != fz<<4 {
		goto an
	}
	xB = xA & 15
	if 7 < uint32(xB) {
		goto ev
	}
	xC = -8
ew:
	PF = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	m.StepsLeft = b - 1
	m.T0[PF].(func(*base.Module, int32, int32, int32))(m, l0, xz, (xC+xB)<<(uint(6-PC)%32))
	a = m.M
	b = m.StepsLeft
	PG = m.ExcPending
	if PG != 0 {
		goto b
	}
an:
	xD = xy - 1
	if xD != 0 {
		xy = xD
		fA = fA - 8
		goto et
	}
	goto a
dl:
	xr = *(*int32)(unsafe.Add(a, uint32(c)))
	xs = int32(uint32(xr) >> 4)
	a8 = *(*int32)(unsafe.Add(a, uint32(xs&12)+uint32(_consts[76])))
	xt = xs & 3
	switch xt - 1 {
	case 0:
		goto ex
	case 1:
		goto ey
	case 2:
		goto ez
	default:
		fx = xt
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = fx
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 8829
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = int32(uint32(a8) >> 8)
	xu = xr & 15
	if xu != 0 {
		goto eA
	}
	xv = a8 - 1
eB:
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = xv >> 8
	goto a
dm:
	xl = *(*int32)(unsafe.Add(a, uint32(c)))
	xm = int32(uint32(xl) >> 4)
	a7 = *(*int32)(unsafe.Add(a, uint32(xm&12)+uint32(_consts[77])))
	xn = xm & 3
	switch xn - 1 {
	case 0:
		goto eC
	case 1:
		goto eD
	case 2:
		goto eE
	default:
		fw = xn
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = fw
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 8828
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 7
	xo = xl & 15
	if xo != 0 {
		goto eF
	}
	xp = a7 - 1
eG:
	xq = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = xp >> (uint(xq) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = int32(uint32(a7) >> (uint(xq) % 32))
	goto a
dn:
	Pn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Pn == 0 {
		goto a
	}
	j8 = 132
	xg = *(*int32)(unsafe.Add(a, uint32(c)))
	if l|xg == 0 {
		cF = j8
		goto K
	}
	Po = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	j9 = Po + xg
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = j9
	if j9 < 0 {
		cF = j8
		goto K
	}
	xh = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if 0 < xh {
		goto eH
	}
eI:
	xj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = xj
	Ps = *(*int32)(unsafe.Add(a, uint32(c)))
	if xj <= Ps {
		goto a
	}
	Pt = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	xk = Pt + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = xk
	Pu = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if uint32(xk) <= uint32(Pu) {
		goto a
	}
	cF = 139
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cF
	f = cF
	goto d
do:
	Pf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Pf != 0 {
		goto a
	}
	j6 = 132
	xb = *(*int32)(unsafe.Add(a, uint32(c)))
	if l|xb == 0 {
		cE = j6
		goto L
	}
	Pg = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	j7 = Pg + xb
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = j7
	if j7 < 0 {
		cE = j6
		goto L
	}
	xc = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if 0 < xc {
		goto eJ
	}
eK:
	xe = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = xe
	Pk = *(*int32)(unsafe.Add(a, uint32(c)))
	if xe <= Pk {
		goto a
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	xf = Pl + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = xf
	Pm = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if uint32(xf) <= uint32(Pm) {
		goto a
	}
	cE = 139
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cE
	f = cE
	goto d
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 8827
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 5
	goto a
dq:
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if j2 == 0 {
		goto M
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if w4 == 0 {
		goto M
	}
	az = j2
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O9 = int32(*(*uint8)(unsafe.Add(a, uint32(az+12))))
	if O9 != 123 {
		goto ao
	}
	cD = 16
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(az+cD))))
	if Pa == 0 {
		goto ao
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	Pb = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if Pb <= j3 {
		goto eM
	}
	j4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = j3 + j4
	Pc = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	w5 = 4
	fv = Pc + j3<<(uint(w5)%32)
	Pd = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(fv))) = Pd
	*(*int32)(unsafe.Add(a, uint32(fv)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(fv)+8)) = j4
	Pe = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(fv)+4)) = Pe + j4
	j5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(j5-w5) < 4294967293 {
		goto eN
	}
	w6 = r + j5<<3
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	if w7 == 0 {
		goto eO
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	w9 = *(*int32)(unsafe.Add(a, uint32(w6)+4))
	if w9 < w8 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = w9
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = w7
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = w8
	a5 = 312
	a6 = j5
l:
	*(*int32)(unsafe.Add(a, uint32(l0+a5))) = a6
	goto a
dr:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 8826
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 4
	goto a
ds:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 8825
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 3
	goto a
dt:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if n < fu {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n - fu
	if fu == 0 {
		goto B
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if O3 == 7 {
		goto B
	}
	w0 = fu
	j1 = w + l<<2 - 4
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w1 = int32(*(*uint16)(unsafe.Add(a, uint32(j1))))
	O4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if uint32(O4) <= uint32(w1) {
		goto eS
	}
	O6 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	w2 = O6 + w1
	O7 = int32(*(*uint8)(unsafe.Add(a, uint32(w2))))
	O8 = O7 ^ 1
	*(*uint8)(unsafe.Add(a, uint32(w2))) = uint8(O8)
eT:
	w3 = w0 - 1
	if w3 != 0 {
		w0 = w3
		j1 = j1 - 4
		goto eR
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	goto a
du:
	OX = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if OX == 7 {
		goto a
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	wT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if uint32(wT) <= uint32(j0) {
		goto ap
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(wT) <= uint32(ft) {
		goto ap
	}
	if uint32(j0) < uint32(ft) {
		goto a
	}
	wU = ft
	wV = ft
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OY = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	wW = OY + wU
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(wW))))
	wX = 1
	O0 = OZ | wX
	*(*uint8)(unsafe.Add(a, uint32(wW))) = uint8(O0)
	wY = wV + wX
	wZ = wY & 65535
	if uint32(wZ) <= uint32(j0) {
		wU = wZ
		wV = wY
		goto eU
	}
	goto a
dv:
	OS = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if OS == 7 {
		goto a
	}
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if uint32(wN) <= uint32(jZ) {
		goto aq
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(wN) <= uint32(fs) {
		goto aq
	}
	if uint32(jZ) < uint32(fs) {
		goto a
	}
	wO = fs
	wP = fs
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	wQ = OT + wO
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(wQ))))
	OV = OU & 254
	*(*uint8)(unsafe.Add(a, uint32(wQ))) = uint8(OV)
	wR = wP + 1
	wS = wR & 65535
	if uint32(wS) <= uint32(jZ) {
		wO = wS
		wP = wR
		goto eV
	}
	goto a
dw:
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if jV == 0 {
		goto N
	}
	wG = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if wG == 0 {
		goto N
	}
	ay = jV
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	OM = int32(*(*uint8)(unsafe.Add(a, uint32(ay+12))))
	if e != OM {
		goto ar
	}
	cC = 16
	ON = int32(*(*uint8)(unsafe.Add(a, uint32(ay+cC))))
	if ON == 0 {
		goto ar
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	OO = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if OO <= jW {
		goto eX
	}
	jX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = jW + jX
	OP = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	wH = 4
	fr = OP + jW<<(uint(wH)%32)
	OQ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(fr))) = OQ
	*(*int32)(unsafe.Add(a, uint32(fr)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(fr)+8)) = jX
	OR = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(fr)+4)) = OR + jX
	jY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(jY-wH) < 4294967293 {
		goto eY
	}
	wI = r + jY<<3
	wJ = *(*int32)(unsafe.Add(a, uint32(wI)))
	if wJ == 0 {
		goto eZ
	}
	wK = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	wL = *(*int32)(unsafe.Add(a, uint32(wI)+4))
	if wL < wK {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = wL
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = wJ
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = wK
	a3 = 312
	a4 = jY
m:
	*(*int32)(unsafe.Add(a, uint32(l0+a3))) = a4
	goto a
dx:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	wF = 255
	fq = ax & wF
	if fq == wF {
		goto e1
	}
	if fq != 0 {
		goto e2
	}
e3:
	OL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+302)) = uint8(OL)
	goto a
dy:
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	N6 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(vH) < uint32(N6) {
		goto e4
	}
e5:
	N8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if N8 == 0 {
		goto a
	}
	goto c
dz:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&1 != 0 {
		goto e6
	}
	e5 = 0
e7:
	if I&2 != 0 {
		goto e8
	}
	e6 = e5
e9:
	if I&4 != 0 {
		goto fa
	}
	e7 = e6
fb:
	if I&8 != 0 {
		goto fc
	}
	e8 = e7
fd:
	if I&32 != 0 {
		goto fe
	}
	e9 = e8
ff:
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	NZ = *(*int32)(unsafe.Add(a, uint32(co)+96))
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)+56))
	if N0 != 40 {
		fd = e9
		goto O
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if jH == 2 {
		fd = e9
		goto O
	}
	vx = I << 7
	jI = e9 | vx&8192
	if jH == 4 {
		goto fg
	}
	vy = jI
fh:
	if I&256 != 0 {
		goto fi
	}
	vz = jI
fj:
	jJ = vz | vx&131072
	if I&2048 != 0 {
		goto fk
	}
	fc = jJ
fl:
	if I&4096 == 0 {
		fd = fc
		goto O
	}
	if uint32(jH-2) < 3 {
		goto fm
	}
	vG = fc | 524288
fn:
	fd = vG
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	goto a
dA:
	NK = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if NK == 3 {
		goto aj
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if e2 == 0 {
		goto fo
	}
	vg = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	jD = e2 + vg*20
	if vg == 0 {
		e4 = e2
		goto as
	}
	NL = *(*int32)(unsafe.Add(a, uint32(c)))
	e3 = e2
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	NM = *(*int32)(unsafe.Add(a, uint32(e3+12)))
	if NM == NL {
		e4 = e3
		goto as
	}
	jE = e3 + 20
	if uint32(jE) < uint32(jD) {
		e3 = jE
		goto fp
	}
	e4 = jE
as:
	if jD != e4 {
		a0 = e4
		goto fq
	}
	vh = jD
fr:
	vi = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	NN = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if uint32(NN) <= uint32(vi) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = vi + 1
	a0 = vh
fq:
	vj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 256 <= uint32(vj) {
		goto at
	}
	jF = 1
	vk = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = vk + jF
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = vj
	*(*uint8)(unsafe.Add(a, uint32(a0)+16)) = uint8(jF)
	NO = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(a0))) = NO
	vl = *(*int32)(unsafe.Add(a, uint32(c)))
	NP = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if uint32(NP) < uint32(vl) {
		goto fs
	}
ft:
	vm = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	vn = vk
	vo = jF
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = vn + vo
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = a1
	if vm <= a1 {
		goto e
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a1+k))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+328)) = uint8(cn)
	jG = int32(*(*int8)(unsafe.Add(a, uint32(cn)+uint32(_consts[78]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = jG
	if cn&254 == 64 {
		goto fv
	}
	vr = jG
fw:
	switch cn - 44 {
	case 0:
		goto A
	case 1:
		goto fx
	default:
	}
	if cn == 137 {
		goto A
	}
	vn = a1
	vo = vr
	goto fu
dB:
	Q4 = *(*int64)(unsafe.Add(a, uint32(c)+4))
	NJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = NJ
	*(*int64)(unsafe.Add(a, uint32(c))) = Q4
	goto a
dC:
	vf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NI = *(*int32)(unsafe.Add(a, uint32(c)))
	if vf <= NI {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = vf
	goto a
dD:
	ve = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NH = *(*int32)(unsafe.Add(a, uint32(c)))
	if NH <= ve {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ve
	goto a
dE:
	vd = *(*int32)(unsafe.Add(a, uint32(c)))
	if vd < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = vd & 65535
	goto a
dF:
	jC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(jC-4) <= 4294967292 {
		goto fy
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	u5 = 0
	u6 = 1
	u7 = u6 << (uint(jC-u6) % 32)
	if base.B2i32(e1 == u5)|base.B2i32(e1 == u7) == u5 {
		goto fz
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if u8 == 2 {
		goto fA
	}
	u9 = 3
	if base.B2i32(jC != u9)|base.B2i32(u8 != u9) == 0 {
		goto fB
	}
	NG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if NG == 0 {
		goto a
	}
	goto c
dG:
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if jy == 0 {
		goto P
	}
	uY = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if uY == 0 {
		goto P
	}
	aw = jy
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(aw+12))))
	if e != Nq {
		goto au
	}
	ck = 16
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(aw+ck))))
	if Nr == 0 {
		goto au
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	Ns = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if Ns <= jz {
		goto fD
	}
	jA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = jz + jA
	Nt = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	uZ = 4
	e0 = Nt + jz<<(uint(uZ)%32)
	Nu = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(e0))) = Nu
	*(*int32)(unsafe.Add(a, uint32(e0)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(e0)+8)) = jA
	Nv = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = Nv + jA
	jB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(jB-uZ) < 4294967293 {
		goto fE
	}
	u0 = r + jB<<3
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	if u1 == 0 {
		goto fF
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	u3 = *(*int32)(unsafe.Add(a, uint32(u0)+4))
	if u3 < u2 {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = u3
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = u1
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = u2
	aY = 312
	aZ = jB
n:
	*(*int32)(unsafe.Add(a, uint32(l0+aY))) = aZ
	goto a
dH:
	Nb = *(*int32)(unsafe.Add(a, uint32(l0)))
	jn = *(*int32)(unsafe.Add(a, uint32(Nb)+784))
	if jn != 0 {
		goto fH
	}
	jt = 128
	uQ = 16
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if ju == 0 {
		Z = jt
		aa = uQ
		goto h
	}
	uR = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if uR == 0 {
		Z = jt
		aa = uQ
		goto h
	}
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	av = ju
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(av+12))))
	if Nj != Nk {
		goto av
	}
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(av+16))))
	if Nl == 0 {
		goto av
	}
	eY = 16
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	Nm = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if Nm <= jv {
		goto fJ
	}
	jw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = jv + jw
	Nn = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	uS = 4
	eZ = Nn + jv<<(uint(uS)%32)
	No = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = No
	*(*int32)(unsafe.Add(a, uint32(eZ)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(eZ)+8)) = jw
	Np = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = Np + jw
	jx = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(jx-uS) < 4294967293 {
		goto fK
	}
	uT = l0 + 400 + jx<<3
	uU = *(*int32)(unsafe.Add(a, uint32(uT)))
	if uU == 0 {
		goto fL
	}
	uV = *(*int32)(unsafe.Add(a, uint32(av+4)))
	uW = *(*int32)(unsafe.Add(a, uint32(uT)+4))
	if uW < uV {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = uW
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = uU
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = uV
	Z = jx
	aa = 312
h:
	*(*int32)(unsafe.Add(a, uint32(l0+aa))) = Z
	goto a
dI:
	M2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	M3 = *(*int32)(unsafe.Add(a, uint32(M2)+784))
	if M3 != 0 {
		goto fN
	}
	ji = 128
	uw = 16
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if jj == 0 {
		W = ji
		X = uw
		goto i
	}
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if ux == 0 {
		W = ji
		X = uw
		goto i
	}
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	au = jj
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(au+12))))
	if M4 != M5 {
		goto aw
	}
	M6 = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if M6 == 0 {
		goto aw
	}
	eS = 16
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	M7 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if M7 <= jk {
		goto fP
	}
	jl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = jk + jl
	M8 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	uy = 4
	eT = M8 + jk<<(uint(uy)%32)
	M9 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(eT))) = M9
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = jl
	Na = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(eT)+4)) = Na + jl
	jm = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(jm-uy) < 4294967293 {
		goto fQ
	}
	uz = l0 + 400 + jm<<3
	uA = *(*int32)(unsafe.Add(a, uint32(uz)))
	if uA == 0 {
		goto fR
	}
	uB = *(*int32)(unsafe.Add(a, uint32(au+4)))
	uC = *(*int32)(unsafe.Add(a, uint32(uz)+4))
	if uC < uB {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = uC
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = uA
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = uB
	W = jm
	X = 312
i:
	*(*int32)(unsafe.Add(a, uint32(l0+X))) = W
	goto a
fT:
	s6 = 129
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s6
	f = s6
	goto d
bQ:
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if z3 != 0 {
		goto fT
	}
	if ku == 0 {
		goto ax
	}
	kv = int32(uint32(fH)>>2) & 60
	if kv == 0 {
		goto ax
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryFill(m, z4, int32(0), kv)
ax:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = kw
	l = kw
	goto bR
c1:
	KR = *(*int32)(unsafe.Add(a, uint32(c)))
	if KR != 0 {
		goto a
	}
	s1 = 1
	KS = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	iI = KS + s1
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = iI
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if eD <= iI {
		goto e
	}
	aS = iI
	s2 = 1
	iJ = s1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aS+k))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+328)) = uint8(cd)
	iK = int32(*(*int8)(unsafe.Add(a, uint32(cd)+uint32(_consts[78]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = iK
	if cd&254 == 64 {
		goto fU
	}
	iL = iK
fV:
	if cd != 27 {
		goto fW
	}
	if s2&1 != 0 {
		goto a
	}
fX:
	iM = iL + aS
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = iM
	if iM < eD {
		aS = iM
		goto ay
	}
	goto e
c0:
	KN = *(*int32)(unsafe.Add(a, uint32(c)))
	KO = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	m.StepsLeft = b - 1
	KP = m.T0[KO].(func(*base.Module, int32, int32, int32) int32)(m, l0, KN, 0)
	a = m.M
	b = m.StepsLeft
	KQ = m.ExcPending
	if KQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(KP^-1)>>6) & 1
	goto a
cZ:
	KJ = *(*int32)(unsafe.Add(a, uint32(c)))
	KK = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	m.StepsLeft = b - 1
	KL = m.T0[KK].(func(*base.Module, int32, int32, int32) int32)(m, l0, KJ, 0)
	a = m.M
	b = m.StepsLeft
	KM = m.ExcPending
	if KM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(KL)>>6) & 1
	goto a
cY:
	KH = *(*int32)(unsafe.Add(a, uint32(c)))
	KI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.B2i32(KH != KI)
	goto a
cX:
	KF = *(*int32)(unsafe.Add(a, uint32(c)))
	KG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.B2i32(KF == KG)
	goto a
cW:
	KD = *(*int32)(unsafe.Add(a, uint32(c)))
	KE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.B2i32(KE <= KD)
	goto a
cV:
	KB = *(*int32)(unsafe.Add(a, uint32(c)))
	KC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.B2i32(KC < KB)
	goto a
cU:
	Kz = *(*int32)(unsafe.Add(a, uint32(c)))
	KA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.B2i32(Kz <= KA)
	goto a
cT:
	Kx = *(*int32)(unsafe.Add(a, uint32(c)))
	Ky = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.B2i32(Kx < Ky)
	goto a
cS:
	s0 = 135
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s0
	f = s0
	goto d
cR:
	Kw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+300)) = uint8(Kw)
	goto a
cQ:
	Kv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+300)) = uint8(Kv)
	goto a
cP:
	Ko = *(*int32)(unsafe.Add(a, uint32(l0)))
	Kp = *(*int32)(unsafe.Add(a, uint32(Ko)+96))
	Kq = *(*int32)(unsafe.Add(a, uint32(Kp)+56))
	if Kq == 35 {
		goto fY
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	*(*int32)(unsafe.Add(a, uint32(c))) = Ku
	goto a
cO:
	Kl = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	m.StepsLeft = b - 1
	Km = m.T0[Kl].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	Kn = m.ExcPending
	if Kn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Km
	goto a
cN:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	JI = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(ez) < uint32(JI) {
		goto fZ
	}
f0:
	sP = 0
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if JK == sP {
		sZ = sP
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 134
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
cM:
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Ju = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(Ju) <= uint32(iG) {
		goto f1
	}
	iH = iG << 3
	Jw = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	sO = iH + Jw
	Jx = *(*int32)(unsafe.Add(a, uint32(sO)))
	Jy = *(*int32)(unsafe.Add(a, uint32(sO)+4))
	Jz = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	JA = m.T0[Jz].(func(*base.Module, int32, int32, int32) int32)(m, l0, Jx, Jy)
	a = m.M
	b = m.StepsLeft
	JB = m.ExcPending
	if JB != 0 {
		goto b
	}
	JC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	JD = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	m.StepsLeft = b - 1
	m.T0[JD].(func(*base.Module, int32, int32, int32, int32))(m, l0, g, iG, JC-JA)
	a = m.M
	b = m.StepsLeft
	JE = m.ExcPending
	if JE != 0 {
		goto b
	}
	JF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+242)))
	if JF != 0 {
		goto a
	}
	JG = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	JH = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	QX = *(*int64)(unsafe.Add(a, uint32(JH+iH)))
	*(*int64)(unsafe.Add(a, uint32(JG+iH))) = QX
	goto a
cL:
	iF = *(*int32)(unsafe.Add(a, uint32(c)))
	Jg = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(Jg) <= uint32(iF) {
		goto f2
	}
	if e&1 != 0 {
		goto f3
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	sM = Jo + iF<<3
	Jp = *(*int32)(unsafe.Add(a, uint32(sM)))
	Jq = *(*int32)(unsafe.Add(a, uint32(sM)+4))
	Jr = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	Js = m.T0[Jr].(func(*base.Module, int32, int32, int32) int32)(m, l0, Jp, Jq)
	a = m.M
	b = m.StepsLeft
	Jt = m.ExcPending
	if Jt != 0 {
		goto b
	}
	sN = Js
f4:
	*(*int32)(unsafe.Add(a, uint32(c))) = sN
	goto a
cK:
	sI = *(*int32)(unsafe.Add(a, uint32(c)))
	Jb = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(Jb) <= uint32(sI) {
		goto f5
	}
	Jd = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	m.StepsLeft = b - 1
	Je = m.T0[Jd].(func(*base.Module, int32, int32) int32)(m, l0, sI)
	a = m.M
	b = m.StepsLeft
	Jf = m.ExcPending
	if Jf != 0 {
		goto b
	}
	sJ = Je
f6:
	*(*int32)(unsafe.Add(a, uint32(c))) = sJ
	goto a
cJ:
	sH = *(*int32)(unsafe.Add(a, uint32(c)))
	I6 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(I6) <= uint32(sH) {
		goto f7
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I9 = *(*int32)(unsafe.Add(a, uint32(l0)+504))
	m.StepsLeft = b - 1
	m.T0[I9].(func(*base.Module, int32, int32, int32))(m, l0, sH, I8)
	a = m.M
	b = m.StepsLeft
	Ja = m.ExcPending
	if Ja != 0 {
		goto b
	}
	goto a
cI:
	sF = *(*int32)(unsafe.Add(a, uint32(c)))
	I2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if uint32(I2) <= uint32(sF) {
		goto f8
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	I5 = *(*int32)(unsafe.Add(a, uint32(I4+sF<<2)))
	sG = I5
f9:
	*(*int32)(unsafe.Add(a, uint32(c))) = sG
	goto a
cH:
	sy = *(*int32)(unsafe.Add(a, uint32(c)))
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	if uint32(sz) <= uint32(sy) {
		goto ga
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	IW = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if IW != 3 {
		iE = iC
		goto aA
	}
	sA = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if iC == sA {
		iE = iC
		goto aA
	}
	IX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	IY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+440)))
	m.StepsLeft = b - 1
	sB = Fn13680(m, IX, 4, IY, sz, sA, d)
	a = m.M
	b = m.StepsLeft
	IZ = m.ExcPending
	if IZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = sB
	iD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = iD
	if iD != 0 {
		f = iD
		goto d
	}
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+432)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+440)) = uint16(sC)
	sD = sC << 2
	if sD != 0 {
		goto gb
	}
gc:
	sE = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	*(*int32)(unsafe.Add(a, uint32(l0)+436)) = sE
	iE = sE
aA:
	I1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(iE+sy<<2))) = I1
	goto a
cG:
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cc = sm + 1
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if sn <= cc {
		goto e
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(cc+k))))
	if sn <= ap<<1+cc {
		goto e
	}
	IN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cH-IN+1) <= uint32(ap) {
		goto z
	}
	if ap != 0 {
		goto gd
	}
	sw = cc
	sx = n
ge:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = sw
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ap + sx
	goto a
cF:
	it = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cb = it + 1
	r8 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if r8 <= cb {
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(cb+k))))
	if r8 <= cb+ao {
		goto e
	}
	IG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cH-IG+1) <= uint32(ao) {
		goto z
	}
	if ao != 0 {
		goto gf
	}
	sk = cb
	sl = n
gg:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = sk
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao + sl
	goto a
cE:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	In = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(aQ) < uint32(In) {
		goto gh
	}
gi:
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Ip == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 134
aB:
	*(*uint16)(unsafe.Add(a, uint32(l0)+234)) = uint16(aQ)
	*(*uint16)(unsafe.Add(a, uint32(l0)+232)) = uint16(aQ)
	goto a
cD:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 8824
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	goto a
cC:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if n < es {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n - es
	H7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	H8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if uint32(H8) <= uint32(H7) {
		goto dU
	}
	if es == 0 {
		goto k
	}
	rV = es
	in = w + l<<2 - 4
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = int32(*(*uint16)(unsafe.Add(a, uint32(in))))
	H9 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(H9) <= uint32(io) {
		goto gl
	}
	Ib = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	rW = 3
	rX = Ib + io<<(uint(rW)%32)
	Ic = *(*int32)(unsafe.Add(a, uint32(rX)))
	Id = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Ie = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	rY = Id + Ie<<(uint(rW)%32)
	If = *(*int32)(unsafe.Add(a, uint32(rY)))
	Ig = *(*int32)(unsafe.Add(a, uint32(rX)+4))
	Ih = *(*int32)(unsafe.Add(a, uint32(rY)+4))
	Ii = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	Ij = m.T0[Ii].(func(*base.Module, int32, int32, int32) int32)(m, l0, Ic-If, Ig-Ih)
	a = m.M
	b = m.StepsLeft
	Ik = m.ExcPending
	if Ik != 0 {
		goto b
	}
	Il = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	m.StepsLeft = b - 1
	m.T0[Il].(func(*base.Module, int32, int32, int32, int32))(m, l0, h, io, 0-Ij)
	a = m.M
	b = m.StepsLeft
	Im = m.ExcPending
	if Im != 0 {
		goto b
	}
gm:
	rZ = rV - 1
	if rZ != 0 {
		rV = rZ
		in = in - 4
		goto gk
	}
	goto k
cB:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	HG = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(an) < uint32(HG) {
		goto gn
	}
gp:
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if HI == 0 {
		goto a
	}
	goto c
cA:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if n < eo {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n - eo
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+234)))
	Gm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if uint32(Gm) <= uint32(h8) {
		goto gr
	}
	Go = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+238)))
	if Go == 0 {
		goto aC
	}
	Gp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	if Gp == 0 {
		goto aC
	}
	Gq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+242)))
	if Gq != 0 {
		goto gs
	}
aC:
	rr = h8 << 3
	Gr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	rs = rr + Gr
	Gs = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ep = Gs + rr
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	Gt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	if uint32(rt) < uint32(Gt) {
		goto gt
	}
	ru = 0
	eq = rs
	T = ep
	al = ru
	ig = 1
	ca = ru
aD:
	if eo == 0 {
		goto o
	}
	rD = eo
	ih = w + l<<2 - 4
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ih)))
	G5 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(G5) <= uint32(aP) {
		goto gv
	}
	if ig != 0 {
		goto gw
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	rG = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if rF == rG {
		goto gx
	}
	Hn = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	rI = Hn + aP<<3
	Ho = *(*int32)(unsafe.Add(a, uint32(rI)))
	Hp = *(*int32)(unsafe.Add(a, uint32(T)))
	zk = base.I64_extend_i32_s(Ho-Hp) * base.I64_extend_i32_s(rF)
	zl = 63
	zm = 32768
	zn = 16
	Hq = *(*int32)(unsafe.Add(a, uint32(rI)+4))
	Hr = *(*int32)(unsafe.Add(a, uint32(T)+4))
	zo = base.I64_extend_i32_s(Hq-Hr) * base.I64_extend_i32_s(rG)
	Hs = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	Ht = m.T0[Hs].(func(*base.Module, int32, int32, int32) int32)(m, l0, base.I32_wrap_i64(int64(uint64(zk+zk>>(uint(zl)%64)+zm)>>(uint(zn)%64))), base.I32_wrap_i64(int64(uint64(zo+zo>>(uint(zl)%64)+zm)>>(uint(zn)%64))))
	a = m.M
	b = m.StepsLeft
	Hu = m.ExcPending
	if Hu != 0 {
		goto b
	}
	am = Ht
aE:
	Hv = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	rJ = Hv + aP<<3
	Hw = *(*int32)(unsafe.Add(a, uint32(rJ)))
	Hx = *(*int32)(unsafe.Add(a, uint32(eq)))
	Hy = *(*int32)(unsafe.Add(a, uint32(rJ)+4))
	Hz = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	HA = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	HB = m.T0[HA].(func(*base.Module, int32, int32, int32) int32)(m, l0, Hw-Hx, Hy-Hz)
	a = m.M
	b = m.StepsLeft
	HC = m.ExcPending
	if HC != 0 {
		goto b
	}
	rK = 0
	if base.B2i32(am == rK)|base.B2i32(al == rK) != 0 {
		goto gy
	}
	er = 0
	zp = base.I64_extend_i32_s(al)
	HD = base.B2i32(al < er)
	if al < er {
		goto gz
	}
	fE = zp
gA:
	if fE == 0 {
		goto gB
	}
	zq = base.I64_extend_i32_s(ca)
	if ca < 0 {
		goto gC
	}
	zr = zq
gD:
	zs = base.I64_extend_i32_s(am)
	if am < 0 {
		goto gE
	}
	zt = zs
gF:
	QP = base.I64_div_u_s(zr*zt+int64(uint64(fE)>>1), fE)
	ii = base.I32_wrap_i64(QP)
gG:
	ij = 0
	rL = am>>31 | 1
	if ca < ij {
		goto gH
	}
	ik = rL
gI:
	if al < er {
		goto gJ
	}
	rM = ik
gK:
	if rM < 0 {
		goto gL
	}
	rN = ii
gM:
	rO = rN
gN:
	HE = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	m.StepsLeft = b - 1
	m.T0[HE].(func(*base.Module, int32, int32, int32, int32))(m, l0, g, aP, rO-HB)
	a = m.M
	b = m.StepsLeft
	HF = m.ExcPending
	if HF != 0 {
		goto b
	}
gO:
	rP = rD - 1
	if rP != 0 {
		rD = rP
		ih = ih - 4
		goto gu
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	goto a
cz:
	h5 = 0
	FS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+238)))
	if FS == h5 {
		h6 = h5
		goto aF
	}
	FT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	if FT == 0 {
		h6 = h5
		goto aF
	}
	FU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+242)))
	h6 = base.B2i32(FU != 0)
aF:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if n < en {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n - en
	if en == 0 {
		goto Q
	}
	y9 = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	QN = int64(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	za = y9 * QN
	zb = 63
	zc = -8192
	zd = 14
	QO = int64(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	ze = QO * y9
	h7 = w + l<<2 - 4
	rj = en
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h7)))
	FW = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(FW) <= uint32(aj) {
		goto gR
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if rk != 0 {
		goto gS
	}
	F8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+252)))
	if F8 != 0 {
		goto gT
	}
gU:
	Ge = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+254)))
	if Ge == 0 {
		goto p
	}
	Gf = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if Gf == 7 {
		goto aG
	}
gV:
	Gg = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ro = Gg + aj<<3
	Gh = *(*int32)(unsafe.Add(a, uint32(ro)+4))
	*(*int32)(unsafe.Add(a, uint32(ro)+4)) = Gh + base.I32_wrap_i64(int64(uint64(za+za>>(uint(zb)%64)-zc)>>(uint(zd)%64)))
aG:
	Gi = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	rp = Gi + aj
	Gj = int32(*(*uint8)(unsafe.Add(a, uint32(rp))))
	Gk = Gj | 16
	*(*uint8)(unsafe.Add(a, uint32(rp))) = uint8(Gk)
p:
	rq = rj - 1
	if rq != 0 {
		h7 = h7 - 4
		rj = rq
		goto gQ
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	goto a
cy:
	Fx = *(*int32)(unsafe.Add(a, uint32(c)))
	switch Fx {
	case 0:
		goto gW
	case 1:
		goto gX
	default:
	}
	FR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if FR == 0 {
		goto a
	}
	goto c
cx:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	EX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+242)))
	if EX != 0 {
		goto gY
	}
	qM = 1
gZ:
	if uint32(qM) <= uint32(ei) {
		goto g0
	}
	qN = e & 1
	if qN != 0 {
		goto g1
	}
	qO = 236
g2:
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(l0+qO))))
	if qN != 0 {
		goto g3
	}
	qP = 68
g4:
	hZ = l0 + qP
	E0 = int32(*(*uint16)(unsafe.Add(a, uint32(hZ))))
	if uint32(E0) <= uint32(hY) {
		goto g5
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	qQ = *(*int32)(unsafe.Add(a, uint32(hZ)+8))
	qR = hY << 3
	qS = qQ + qR
	E3 = *(*int32)(unsafe.Add(a, uint32(qS)))
	E4 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	qT = E4 + qR
	E5 = *(*int32)(unsafe.Add(a, uint32(qT)))
	E6 = *(*int32)(unsafe.Add(a, uint32(qS)+4))
	E7 = *(*int32)(unsafe.Add(a, uint32(qT)+4))
	E8 = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	E9 = m.T0[E8].(func(*base.Module, int32, int32, int32) int32)(m, l0, E3-E5, E6-E7)
	a = m.M
	b = m.StepsLeft
	Fa = m.ExcPending
	if Fa != 0 {
		goto b
	}
	QJ = int64(*(*int32)(unsafe.Add(a, uint32(l0)+472)))
	QK = int64(*(*int32)(unsafe.Add(a, uint32(l0)+468)))
	if ei != 0 {
		goto g6
	}
	ej = 0
g7:
	Fe = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+242)))
	if Fe == 0 {
		goto g8
	}
	Fg = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	qV = 1
	Fh = int32(*(*uint16)(unsafe.Add(a, uint32(Fg+ei<<(uint(qV)%32)))))
	Fi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+120)))
	h0 = Fh - Fi + qV
g9:
	if uint32(h0) <= uint32(ej) {
		goto a
	}
	y0 = base.I64_extend_i32_s(E9)
	y1 = QJ * y0
	y2 = 63
	y3 = 32768
	y4 = 16
	y5 = QK * y0
	if E2 != qQ {
		goto ha
	}
	qW = hY
hb:
	ek = ej << 3
	b3 = ej
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qW == b3 {
		goto aH
	}
	Fj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+252)))
	if Fj != 0 {
		goto hd
	}
he:
	Fq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+254)))
	if Fq == 0 {
		goto aH
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if Fr != 7 {
		goto hf
	}
hg:
	Fu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q0 = Fu + b3
	Fv = int32(*(*uint8)(unsafe.Add(a, uint32(q0))))
	Fw = Fv | 16
	*(*uint8)(unsafe.Add(a, uint32(q0))) = uint8(Fw)
aH:
	q1 = b3 + 1
	if h0 != q1 {
		ek = ek + 8
		b3 = q1
		goto hc
	}
	goto a
cw:
	eh = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if n < eh {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n - eh
	qz = e & 1
	if qz != 0 {
		goto hi
	}
	qA = 236
hj:
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(l0+qA))))
	if qz != 0 {
		goto hk
	}
	qC = 68
hl:
	hW = l0 + qC
	Ew = int32(*(*uint16)(unsafe.Add(a, uint32(hW))))
	if uint32(Ew) <= uint32(qB) {
		goto hm
	}
	qD = qB << 3
	Ey = *(*int32)(unsafe.Add(a, uint32(hW)+8))
	qE = qD + Ey
	Ez = *(*int32)(unsafe.Add(a, uint32(qE)))
	EA = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	qF = EA + qD
	EB = *(*int32)(unsafe.Add(a, uint32(qF)))
	EC = *(*int32)(unsafe.Add(a, uint32(qE)+4))
	ED = *(*int32)(unsafe.Add(a, uint32(qF)+4))
	EE = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	EF = m.T0[EE].(func(*base.Module, int32, int32, int32) int32)(m, l0, Ez-EB, EC-ED)
	a = m.M
	b = m.StepsLeft
	EG = m.ExcPending
	if EG != 0 {
		goto b
	}
	if eh == 0 {
		goto R
	}
	yU = base.I64_extend_i32_s(EF)
	QH = int64(*(*int32)(unsafe.Add(a, uint32(l0)+472)))
	yV = yU * QH
	yW = 63
	yX = 32768
	yY = 16
	QI = int64(*(*int32)(unsafe.Add(a, uint32(l0)+468)))
	yZ = QI * yU
	qG = eh
	hX = w + l<<2 - 4
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(hX)))
	EH = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(EH) <= uint32(b2) {
		goto ho
	}
	EJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+252)))
	if EJ != 0 {
		goto hp
	}
hq:
	EQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+254)))
	if EQ == 0 {
		goto aI
	}
	ER = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if ER != 7 {
		goto hr
	}
hs:
	EU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	qK = EU + b2
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(qK))))
	EW = EV | 16
	*(*uint8)(unsafe.Add(a, uint32(qK))) = uint8(EW)
aI:
	qL = qG - 1
	if qL != 0 {
		qG = qL
		hX = hX - 4
		goto hn
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	goto a
cv:
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	switch oW {
	case 0:
		goto ht
	default:
	case 7:
		goto a
	}
	oX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = int32(int64(oW) | int64(oX<<(uint(e&oX)%32)))
ht:
	DR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+126)))
	if DR == 0 {
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e&1 != 0 {
		goto hu
	}
	g5 = 4
	DU = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	DV = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	g6 = 16
	g7 = oY + g5
	dH = DU + g5
	oZ = DV + g5
hv:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = oZ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(d))) = g7
	DW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = DW
	o0 = 0
	i = o0
	g8 = o0
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DX = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	o1 = 1
	DY = int32(*(*uint16)(unsafe.Add(a, uint32(DX+g8<<(uint(o1)%32)))))
	DZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+148)))
	o2 = DY - DZ
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	if uint32(o2) < uint32(o3) {
		goto hx
	}
	p = o3 - o1
hy:
	if uint32(p) < uint32(i) {
		S = i
		goto j
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	o4 = i << 3
	o5 = 0
	o6 = p - i
	o7 = o4 + dH
	bR = o7
	t = o5
	g9 = g7 + o4
	dI = o5
	dJ = o6
	ha = o6
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+(D0+i)))))
	if g6&D1 != 0 {
		goto hA
	}
	hV = 1
	qv = 8
	qw = t + hV
	qx = i + qw
	if uint32(qx) <= uint32(p) {
		bR = bR + qv
		t = qw
		g9 = g9 + qv
		dI = dI + hV
		dJ = dJ + 3
		ha = ha - hV
		goto hz
	}
	S = qx
j:
	qy = g8 + 1
	Eu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+126)))
	if uint32(qy) < uint32(Eu) {
		i = S
		g8 = qy
		goto hw
	}
	goto a
cu:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	DE = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(DE) <= uint32(bQ) {
		goto hB
	}
	g3 = 0
	if e&1 == g3 {
		g4 = g3
		goto aJ
	}
	DG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	oU = DG + bQ<<3
	DH = *(*int32)(unsafe.Add(a, uint32(oU)))
	DI = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	DJ = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	oV = m.T0[DJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, DH, DI)
	a = m.M
	b = m.StepsLeft
	DK = m.ExcPending
	if DK != 0 {
		goto b
	}
	DL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+513)))
	if DL != 0 {
		g4 = g3
		goto aJ
	}
	DM = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	m.StepsLeft = b - 1
	DN = m.T0[DM].(func(*base.Module, int32, int32, int32) int32)(m, l0, oV, 0)
	a = m.M
	b = m.StepsLeft
	DO = m.ExcPending
	if DO != 0 {
		goto b
	}
	g4 = DN - oV
aJ:
	DP = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	m.StepsLeft = b - 1
	m.T0[DP].(func(*base.Module, int32, int32, int32, int32))(m, l0, j, bQ, g4)
	a = m.M
	b = m.StepsLeft
	DQ = m.ExcPending
	if DQ != 0 {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+234)) = uint16(bQ)
	*(*uint16)(unsafe.Add(a, uint32(l0)+232)) = uint16(bQ)
	goto a
ct:
	dG = 16
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if g1 <= 0 {
		goto hC
	}
	oJ = 1
	oK = g1 - oJ
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = oK
	DB = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	bN = DB + oK<<4
	oL = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = oL - oJ
	if 2 <= oL {
		goto hD
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if uint32(g2-4) < 4294967293 {
		goto hE
	}
	oM = r + g2<<3
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	if oN == 0 {
		goto hF
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	oP = *(*int32)(unsafe.Add(a, uint32(oM)+4))
	if oP < oO {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = oP
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = oN
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = oO
	oQ = 0
	oR = g2
	oS = 332
	oT = 312
hH:
	*(*int32)(unsafe.Add(a, uint32(l0+oS))) = oQ
	bO = oT
	bP = oR
C:
	*(*int32)(unsafe.Add(a, uint32(l0+bO))) = bP
	goto a
cs:
	Du = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if Du == 3 {
		goto aj
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if dD == 0 {
		goto hI
	}
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	gW = dD + oy*20
	gX = *(*int32)(unsafe.Add(a, uint32(c)))
	if oy == 0 {
		dF = dD
		goto aK
	}
	dE = dD
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(dE+12)))
	if Dw == gX {
		dF = dE
		goto aK
	}
	gY = dE + 20
	if uint32(gY) < uint32(gW) {
		dE = gY
		goto hJ
	}
	dF = gY
aK:
	if dF != gW {
		bL = gX
		aN = dF
		goto hK
	}
	oz = gX
	oA = gW
hL:
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	Dx = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(Dx) <= uint32(oB) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = oB + 1
	bL = oz
	aN = oA
hK:
	if 65536 <= uint32(bL) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bL
	gZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aN)+16)) = uint8(gZ)
	Dy = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(aN))) = Dy
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = oC + gZ
	Dz = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if uint32(Dz) < uint32(bL) {
		goto hM
	}
hN:
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	oE = oC
	oF = gZ
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = oE + oF
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = aO
	if oD <= aO {
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aO+k))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+328)) = uint8(bM)
	g0 = int32(*(*int8)(unsafe.Add(a, uint32(bM)+uint32(_consts[78]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = g0
	if bM&254 == 64 {
		goto hP
	}
	oI = g0
hQ:
	switch bM - 44 {
	case 0:
		goto A
	case 1:
		goto hR
	default:
	}
	if bM != 137 {
		oE = aO
		oF = oI
		goto hO
	}
	goto A
cr:
	dx = 134
	R = 16
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	Dm = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	gP = Dm + 1
	if uint32(gP) <= uint32(dy) {
		C = dx
		D = R
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if aM == 0 {
		C = dx
		D = R
		goto f
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if gQ == gP {
		goto hS
	}
	os = aM + gQ*20
	if gQ == 0 {
		gS = os
		dB = aM
		goto aL
	}
	dz = os
hT:
	dA = aM
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Do = *(*int32)(unsafe.Add(a, uint32(dA+12)))
	if Do == dy {
		gS = dz
		dB = dA
		goto aL
	}
	gR = dA + 20
	if uint32(gR) < uint32(dz) {
		dA = gR
		goto hU
	}
	gS = dz
	dB = gR
aL:
	if dB == gS {
		C = dx
		D = R
		goto f
	}
	bK = dB
hV:
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	if Dp == 0 {
		C = dx
		D = R
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	Dq = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if Dq <= gT {
		goto hW
	}
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = gT + gU
	Dr = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ot = 4
	dC = Dr + gT<<(uint(ot)%32)
	Ds = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(dC))) = Ds
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = gU
	Dt = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = Dt + gU
	gV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(gV-ot) < 4294967293 {
		goto hX
	}
	ou = r + gV<<3
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	if ov == 0 {
		goto hY
	}
	ow = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ox = *(*int32)(unsafe.Add(a, uint32(ou)+4))
	if ox < ow {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = ox
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = ov
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = ow
	C = gV
	D = 312
f:
	*(*int32)(unsafe.Add(a, uint32(l0+D))) = C
	goto a
cq:
	gK = 134
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Da = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	og = Da + 1
	if uint32(og) <= uint32(do) {
		bJ = gK
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if oh == og {
		goto h0
	}
h1:
	if aL != 0 {
		goto h2
	}
	dp = 0
h3:
	if uint32(dp) <= uint32(aL) {
		goto h4
	}
	dq = aL
h5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	if Dc == do {
		dr = dq
		goto aM
	}
	gL = dq + 20
	if uint32(gL) < uint32(dp) {
		dq = gL
		goto h5
	}
	dr = gL
aM:
	if dr == dp {
		bJ = gK
		goto S
	}
	bI = dr
h6:
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+16)))
	if Dd == 0 {
		bJ = gK
		goto S
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	De = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if De <= gM {
		goto h7
	}
	Df = *(*int32)(unsafe.Add(a, uint32(c)))
	if Df <= 0 {
		goto a
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	ok = 4
	ds = Dg + gM<<(uint(ok)%32)
	Dh = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	ol = 1
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = Dh + ol
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = gM + ol
	Di = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(ds))) = Di
	*(*int32)(unsafe.Add(a, uint32(ds)+12)) = bI
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = dt
	gN = 16
	gO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(gO-ok) < 4294967293 {
		goto h8
	}
	om = r + gO<<3
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	if on == 0 {
		goto h9
	}
	oo = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	op = *(*int32)(unsafe.Add(a, uint32(om)+4))
	if op < oo {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = op
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = oo
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = on
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	Dj = *(*int32)(unsafe.Add(a, uint32(c)))
	du = gO
	dv = Dj
	dw = 312
T:
	*(*int32)(unsafe.Add(a, uint32(l0+dw))) = du
	Dk = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	oq = Dk + dv
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = oq
	Dl = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if uint32(oq) <= uint32(Dl) {
		goto a
	}
	bJ = 139
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bJ
	f = bJ
	goto d
cp:
	od = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	C3 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(C3) <= uint32(od) {
		goto ib
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	oe = C5 + od
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	C7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+252)))
	if C7 != 0 {
		goto ic
	}
	gJ = -1
id:
	C8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+254)))
	if C8 != 0 {
		goto ie
	}
	of = gJ
ig:
	C9 = C6 & of
	*(*uint8)(unsafe.Add(a, uint32(oe))) = uint8(C9)
	goto a
co:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if gF == 0 {
		goto U
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if n6 == 0 {
		goto U
	}
	af = gF
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(af+12))))
	if CX != 40 {
		goto aN
	}
	bH = 16
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(af+bH))))
	if CY == 0 {
		goto aN
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	CZ = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if CZ <= gG {
		goto ii
	}
	gH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = gG + gH
	C0 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	n7 = 4
	dn = C0 + gG<<(uint(n7)%32)
	C1 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(dn))) = C1
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(dn)+8)) = gH
	C2 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = C2 + gH
	gI = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(gI-n7) < 4294967293 {
		goto ij
	}
	n8 = r + gI<<3
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	if n9 == 0 {
		goto ik
	}
	oa = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ob = *(*int32)(unsafe.Add(a, uint32(n8)+4))
	if ob < oa {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = ob
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = n9
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = oa
	aJ = 312
	aK = gI
q:
	*(*int32)(unsafe.Add(a, uint32(l0+aJ))) = aK
	goto a
cn:
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	CH = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(gD) < uint32(CH) {
		goto im
	}
in:
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if CJ == 0 {
		goto a
	}
	goto c
cm:
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	nZ = 0
	if base.B2i32(nZ < gB)&base.B2i32(uint32(gB) <= uint32(l)) == nZ {
		goto io
	}
	n0 = gB << 2
	gC = c - n0
	CG = *(*int32)(unsafe.Add(a, uint32(gC)))
	n1 = n0 - 4
	if n1 != 0 {
		goto ip
	}
iq:
	*(*int32)(unsafe.Add(a, uint32(c-4))) = CG
	goto a
cl:
	gA = *(*int32)(unsafe.Add(a, uint32(c)))
	nW = 0
	if base.B2i32(nW < gA)&base.B2i32(uint32(gA) <= uint32(l)) == nW {
		goto ir
	}
	CE = *(*int32)(unsafe.Add(a, uint32(c-gA<<2)))
	nY = CE
is:
	*(*int32)(unsafe.Add(a, uint32(c))) = nY
	goto a
ck:
	CC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = CC
	goto a
cj:
	QG = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_rotl(QG, int64(32))
	goto a
ci:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto a
ch:
	CB = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = CB
	goto a
cg:
	QD = int64(*(*int32)(unsafe.Add(a, uint32(l0)+224)))
	QE = int64(*(*int32)(unsafe.Add(a, uint32(c))))
	yQ = QD * QE
	QF = int64(uint64(yQ+yQ>>63+32768) >> 16)
	*(*uint32)(unsafe.Add(a, uint32(l0)+292)) = uint32(QF)
	goto a
cf:
	CA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = CA
	goto a
ce:
	Cz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = Cz
	goto a
cd:
	gy = 132
	nR = *(*int32)(unsafe.Add(a, uint32(c)))
	if l|nR == 0 {
		bG = gy
		goto V
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	gz = Cs + nR
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = gz
	if gz < 0 {
		bG = gy
		goto V
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if 0 < nS {
		goto it
	}
iu:
	nU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = nU
	Cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if nU <= Cw {
		goto a
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(l0)+532))
	nV = Cx + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+532)) = nV
	Cy = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if uint32(nV) <= uint32(Cy) {
		goto a
	}
	bG = 139
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bG
	f = bG
	goto d
cc:
	Cq = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	nN = 1
	gt = nN
	gu = Cq
	bF = nN
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = gt + gu
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = aI
	if nM <= aI {
		goto e
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aI+k))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+328)) = uint8(dm)
	gv = int32(*(*int8)(unsafe.Add(a, uint32(dm)+uint32(_consts[78]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = gv
	if dm&254 == 64 {
		goto iv
	}
	gw = gv
iw:
	switch dm - 88 {
	case 0:
		goto ix
	case 1:
		goto iy
	default:
		gx = bF
	}
iz:
	if gx != 0 {
		gt = gw
		gu = aI
		bF = gx
		goto aO
	}
	goto a
cb:
	Cp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = Cp
	goto a
ca:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 8823
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 0
	goto a
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = 8822
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	goto a
b8:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	Co = base.B2i32(bE < 0)
	if bE < 0 {
		goto iA
	}
	nI = 256
iB:
	nJ = 65535
	if uint32(nJ) <= uint32(bE) {
		goto iC
	}
	nK = bE
iD:
	if bE < 0 {
		goto iE
	}
	nL = nK
iF:
	*(*int32)(unsafe.Add(a, uint32(l0+nI))) = nL
	goto a
b7:
	Cl = *(*int32)(unsafe.Add(a, uint32(c)))
	switch Cl {
	case 0:
		nG = 152
		goto aP
	case 1:
		goto iG
	default:
	}
	Cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Cm == 0 {
		goto a
	}
	goto c
b6:
	Ch = *(*int32)(unsafe.Add(a, uint32(c)))
	switch Ch {
	case 0:
		nF = 152
		goto aQ
	case 1:
		goto iH
	default:
	}
	Ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Ci == 0 {
		goto a
	}
	goto c
b5:
	Cd = *(*int32)(unsafe.Add(a, uint32(c)))
	switch Cd {
	case 0:
		nE = 152
		goto aR
	case 1:
		goto iI
	default:
	}
	Ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Ce != 0 {
		goto c
	}
	goto a
b4:
	B9 = *(*int32)(unsafe.Add(a, uint32(c)))
	switch B9 {
	case 0:
		nD = 152
		goto aS
	case 1:
		goto iJ
	default:
	}
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Ca != 0 {
		goto c
	}
	goto a
b3:
	B8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(B8)
	goto a
b2:
	B7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+234)) = uint16(B7)
	goto a
b1:
	B6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+232)) = uint16(B6)
	goto a
b0:
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(mA) <= uint32(mz) {
		goto D
	}
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if uint32(mA) <= uint32(mB) {
		goto D
	}
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(mD) <= uint32(mC) {
		goto D
	}
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if uint32(mD) <= uint32(mE) {
		goto D
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	BI = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(bD) < uint32(BI) {
		goto iK
	}
D:
	BJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if BJ != 0 {
		goto c
	}
	goto a
bZ:
	Bx = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = Bx
	dd = int32(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	mt = int32(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
	bC = int32(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	f9 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
	de = (dd*mt + bC*f9 - -8192) >> 14
	if de <= 16381 {
		goto iL
	}
	mv = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = bC << (uint(mv) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = dd << (uint(mv) % 32)
	if dd == 16384 {
		goto iM
	}
	if bC != 16384 {
		goto aT
	}
	ga = 8841
	gb = 8840
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = gb
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = ga
	if mt == 16384 {
		goto iN
	}
	if f9 == 16384 {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8846
aV:
	BA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+244)))
	if BA == 16384 {
		goto iP
	}
	BB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+246)))
	if BB == 16384 {
		goto iQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8847
aW:
	if bC|f9 != 0 {
		aF = 0
		goto r
	}
	BC = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if BC != 0 {
		aF = 0
		goto r
	}
	my = *(*int32)(unsafe.Add(a, uint32(l0)))
	BD = *(*int32)(unsafe.Add(a, uint32(my)+96))
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+56))
	if BE != 40 {
		aF = 0
		goto r
	}
	BF = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if BF != 3 {
		aF = 0
		goto r
	}
	BG = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if BG == 2 {
		aF = 0
		goto r
	}
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(my)+9)))
	aF = base.B2i32(BH&32 == 0)
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+513)) = uint8(aF)
	goto a
bY:
	Bv = int32(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Bv
	Bw = int32(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Bw
	goto a
bX:
	Bt = int32(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Bt
	Bu = int32(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Bu
	goto a
bW:
	ae = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	P = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ae|P != 0 {
		goto iR
	}
iS:
	db = int32(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	mn = int32(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
	bB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	f6 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
	dc = (db*mn + bB*f6 - -8192) >> 14
	if dc <= 16381 {
		goto iT
	}
	mp = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = bB << (uint(mp) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = db << (uint(mp) % 32)
	if db == 16384 {
		goto iU
	}
	if bB != 16384 {
		goto aX
	}
	f7 = 8841
	f8 = 8840
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = f8
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = f7
	if mn == 16384 {
		goto iV
	}
	if f6 == 16384 {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8846
aZ:
	Bl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+244)))
	if Bl == 16384 {
		goto iX
	}
	Bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+246)))
	if Bm == 16384 {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8847
a0:
	if bB|f6 != 0 {
		aE = 0
		goto s
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if Bn != 0 {
		aE = 0
		goto s
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l0)))
	Bo = *(*int32)(unsafe.Add(a, uint32(ms)+96))
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+56))
	if Bp != 40 {
		aE = 0
		goto s
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if Bq != 3 {
		aE = 0
		goto s
	}
	Br = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if Br == 2 {
		aE = 0
		goto s
	}
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(ms)+9)))
	aE = base.B2i32(Bs&32 == 0)
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+513)) = uint8(aE)
	goto a
bV:
	ad = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	O = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ad|O != 0 {
		goto iZ
	}
i0:
	A2 = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = A2
	c4 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	l1 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
	bu = int32(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	f1 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
	c5 = (c4*l1 + bu*f1 - -8192) >> 14
	if c5 <= 16381 {
		goto i1
	}
	l3 = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = bu << (uint(l3) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = c4 << (uint(l3) % 32)
	if c4 == 16384 {
		goto i2
	}
	if bu != 16384 {
		goto a1
	}
	f2 = 8841
	f3 = 8840
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = f3
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = f2
	if l1 == 16384 {
		goto i3
	}
	if f1 == 16384 {
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8846
a3:
	A5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+244)))
	if A5 == 16384 {
		goto i5
	}
	A6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+246)))
	if A6 == 16384 {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8847
a4:
	if bu|f1 != 0 {
		aD = 0
		goto t
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if A7 != 0 {
		aD = 0
		goto t
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	A8 = *(*int32)(unsafe.Add(a, uint32(l6)+96))
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+56))
	if A9 != 40 {
		aD = 0
		goto t
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if Ba != 3 {
		aD = 0
		goto t
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if Bb == 2 {
		aD = 0
		goto t
	}
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(l6)+9)))
	aD = base.B2i32(Bc&32 == 0)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+513)) = uint8(aD)
	goto a
bU:
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	AB = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(lc) < uint32(AB) {
		goto i7
	}
i8:
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if AD != 0 {
		goto c
	}
	goto a
bT:
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	Af = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(kE) < uint32(Af) {
		goto i9
	}
ja:
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Ah == 0 {
		goto a
	}
	goto c
bS:
	kx = 16384
	cI = e << 14 & kx
	fJ = cI ^ kx
	if uint32(e) <= 3 {
		goto jb
	}
jc:
	if e&2 == 0 {
		goto jd
	}
je:
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	ky = int32(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	fK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
	cK = (cJ*ky + a9*fK - -8192) >> 14
	if cK <= 16381 {
		goto jf
	}
	kA = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = a9 << (uint(kA) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = cJ << (uint(kA) % 32)
	if cJ == 16384 {
		goto jg
	}
	if a9 != 16384 {
		goto a5
	}
	fL = 8841
	fM = 8840
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = fM
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = fL
	if ky == 16384 {
		goto jh
	}
	if fK == 16384 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8846
a7:
	z7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+244)))
	if z7 == 16384 {
		goto jj
	}
	z8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+246)))
	if z8 == 16384 {
		goto jk
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8847
a8:
	if a9|fK != 0 {
		aA = 0
		goto u
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if z9 != 0 {
		aA = 0
		goto u
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l0)))
	Aa = *(*int32)(unsafe.Add(a, uint32(kD)+96))
	Ab = *(*int32)(unsafe.Add(a, uint32(Aa)+56))
	if Ab != 40 {
		aA = 0
		goto u
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if Ac != 3 {
		aA = 0
		goto u
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if Ad == 2 {
		aA = 0
		goto u
	}
	Ae = int32(*(*uint8)(unsafe.Add(a, uint32(kD)+9)))
	aA = base.B2i32(Ae&32 == 0)
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+513)) = uint8(aA)
	goto a
jb:
	*(*uint16)(unsafe.Add(a, uint32(l0)+250)) = uint16(fJ)
	*(*uint16)(unsafe.Add(a, uint32(l0)+248)) = uint16(cI)
	*(*uint16)(unsafe.Add(a, uint32(l0)+246)) = uint16(fJ)
	*(*uint16)(unsafe.Add(a, uint32(l0)+244)) = uint16(cI)
	goto jc
jd:
	*(*uint16)(unsafe.Add(a, uint32(l0)+254)) = uint16(fJ)
	*(*uint16)(unsafe.Add(a, uint32(l0)+252)) = uint16(cI)
	goto je
a5:
	fL = 8843
	fM = 8842
	goto a6
a9:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = kC
	goto a5
jl:
	kB = 16
	z5 = base.I32_div_s(cJ<<(uint(kB)%32), cK)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = z5
	z6 = base.I32_div_s(a9<<(uint(kB)%32), cK)
	kC = z6
	goto a9
jf:
	if 10920 < uint32(cK+5460) {
		goto jl
	}
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = kz
	kC = kz
	goto a9
jg:
	fL = 8839
	fM = 8838
	goto a6
jh:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8844
	goto a7
ji:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8845
	goto a7
jj:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8844
	goto a8
jk:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8845
	goto a8
jm:
	Ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	kG = 3
	kH = Ai + kF<<(uint(kG)%32)
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	Aj = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	kJ = Aj + kE<<(uint(kG)%32)
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	kL = kI - kK
	kM = *(*int32)(unsafe.Add(a, uint32(kH)))
	kN = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kO = base.B2i32(kN == kM) & base.B2i32(kI == kK)
	if kO != 0 {
		goto jn
	}
	fN = kM - kN
jo:
	kP = base.B2i32(e&1 == 0) | kO
	if kP != 0 {
		goto jp
	}
	x = fN
jq:
	if kP != 0 {
		goto jr
	}
	L = 0 - kL
js:
	if x|L != 0 {
		goto jt
	}
ju:
	Aq = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = Aq
	cQ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	k6 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	fQ = int32(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
	cR = (cQ*k6 + bg*fQ - -8192) >> 14
	if cR <= 16381 {
		goto jv
	}
	k8 = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = bg << (uint(k8) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = cQ << (uint(k8) % 32)
	if cQ == 16384 {
		goto jw
	}
	if bg != 16384 {
		goto ba
	}
	fR = 8841
	fS = 8840
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = fS
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = fR
	if k6 == 16384 {
		goto jx
	}
	if fQ == 16384 {
		goto jy
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8846
bc:
	At = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+244)))
	if At == 16384 {
		goto jz
	}
	Au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+246)))
	if Au == 16384 {
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8847
bd:
	if bg|fQ != 0 {
		aB = 0
		goto v
	}
	Av = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if Av != 0 {
		aB = 0
		goto v
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l0)))
	Aw = *(*int32)(unsafe.Add(a, uint32(lb)+96))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+56))
	if Ax != 40 {
		aB = 0
		goto v
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if Ay != 3 {
		aB = 0
		goto v
	}
	Az = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if Az == 2 {
		aB = 0
		goto v
	}
	AA = int32(*(*uint8)(unsafe.Add(a, uint32(lb)+9)))
	aB = base.B2i32(AA&32 == 0)
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+513)) = uint8(aB)
	goto a
i9:
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	Ag = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(kF) < uint32(Ag) {
		goto jm
	}
	goto ja
jn:
	fN = 16384
	goto jo
jp:
	x = kL
	goto jq
jr:
	L = fN
	goto js
jt:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	kQ = x >> 31
	ba = x ^ kQ - kQ
	if L == 0 {
		goto jB
	}
	kS = L >> 31
	bb = L ^ kS - kS
	if x == 0 {
		goto jC
	}
	kU = 1
	if uint32(ba) < uint32(bb) {
		goto jD
	}
	cL = ba + int32(uint32(bb)>>(uint(kU)%32))
jE:
	kV = base.I32_clz(cL)
	if uint32(cL) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(kV)%32))) {
		goto jF
	}
	kW = -16
jG:
	bc = kW + kV
	if 0 < bc {
		goto jH
	}
	fO = 0 - bc
	kZ = int32(uint32(cL) >> (uint(fO) % 32))
	cO = int32(uint32(ba) >> (uint(fO) % 32))
	cP = int32(uint32(bb) >> (uint(fO) % 32))
jI:
	bd = 65536 - kZ
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = 16
	be = bd*cP>>(uint(fP)%32) + cP
	bf = bd*cO>>(uint(fP)%32) + cO
	Ak = base.I32_div_s(be*be+bf*bf, int32(-512))
	k0 = Ak * ((bd + 65536) >> 8)
	if 65535 < k0 {
		bd = int32(uint32(k0)>>(uint(fP)%32)) + bd
		goto jJ
	}
	k1 = 0
	if x < k1 {
		goto jK
	}
	k2 = bf
jL:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k2
	k3 = 0
	if L < k3 {
		goto jM
	}
	k4 = be
jN:
	*(*int32)(unsafe.Add(a, uint32(d))) = k4
	Al = base.I32_div_s(cP*be+cO*bf, int32(65536))
	if !(0 < bc) {
	}
W:
	Am = *(*int32)(unsafe.Add(a, uint32(d)))
	k5 = 4
	An = base.I32_div_s(Am, k5)
	*(*uint16)(unsafe.Add(a, uint32(l0)+248)) = uint16(An)
	Ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ap = base.I32_div_s(Ao, k5)
	*(*uint16)(unsafe.Add(a, uint32(l0)+250)) = uint16(Ap)
	goto ju
jB:
	if x == 0 {
		goto W
	}
	if x < 0 {
		goto jO
	}
	kR = 65536
jP:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = kR
	goto W
jO:
	kR = -65536
	goto jP
jC:
	if L < 0 {
		goto jQ
	}
	kT = 65536
jR:
	*(*int32)(unsafe.Add(a, uint32(d))) = kT
	goto W
jQ:
	kT = -65536
	goto jR
jD:
	cL = int32(uint32(ba)>>(uint(kU)%32)) + bb
	goto jE
jF:
	kW = -15
	goto jG
jH:
	cM = bb << (uint(bc) % 32)
	cN = ba << (uint(bc) % 32)
	kX = 1
	if uint32(cN) < uint32(cM) {
		goto jS
	}
	kY = int32(int64(int32(uint32(cM)>>(uint(kX)%32))) + int64(cN))
jT:
	kZ = kY
	cO = cN
	cP = cM
	goto jI
jS:
	kY = int32(int64(cM) + int64(int32(uint32(cN)>>(uint(kX)%32))))
	goto jT
jK:
	k2 = k1 - bf
	goto jL
jM:
	k4 = k3 - be
	goto jN
ba:
	fR = 8843
	fS = 8842
	goto bb
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = la
	goto ba
jU:
	k9 = 16
	Ar = base.I32_div_s(cQ<<(uint(k9)%32), cR)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = Ar
	As = base.I32_div_s(bg<<(uint(k9)%32), cR)
	la = As
	goto be
jv:
	if 10920 < uint32(cR+5460) {
		goto jU
	}
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = k7
	la = k7
	goto be
jw:
	fR = 8839
	fS = 8838
	goto bb
jx:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8844
	goto bc
jy:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8845
	goto bc
jz:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8844
	goto bd
jA:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8845
	goto bd
jV:
	AE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	le = 3
	lf = AE + ld<<(uint(le)%32)
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+4))
	AF = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	lh = AF + lc<<(uint(le)%32)
	li = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	lj = lg - li
	lk = *(*int32)(unsafe.Add(a, uint32(lf)))
	ll = *(*int32)(unsafe.Add(a, uint32(lh)))
	lm = base.B2i32(ll == lk) & base.B2i32(lg == li)
	if lm != 0 {
		goto jW
	}
	fT = lk - ll
jX:
	ln = base.B2i32(e&1 == 0) | lm
	if ln != 0 {
		goto jY
	}
	y = fT
jZ:
	if ln != 0 {
		goto j0
	}
	N = 0 - lj
j1:
	if y|N != 0 {
		goto j2
	}
j3:
	cX = int32(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	lE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
	bn = int32(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	fW = int32(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
	cY = (cX*lE + bn*fW - -8192) >> 14
	if cY <= 16381 {
		goto j4
	}
	lG = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = bn << (uint(lG) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = cX << (uint(lG) % 32)
	if cX == 16384 {
		goto j5
	}
	if bn != 16384 {
		goto bf
	}
	fX = 8841
	fY = 8840
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = fY
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = fX
	if lE == 16384 {
		goto j6
	}
	if fW == 16384 {
		goto j7
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8846
bh:
	AO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+244)))
	if AO == 16384 {
		goto j8
	}
	AP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+246)))
	if AP == 16384 {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8847
bi:
	if bn|fW != 0 {
		aC = 0
		goto w
	}
	AQ = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if AQ != 0 {
		aC = 0
		goto w
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	AR = *(*int32)(unsafe.Add(a, uint32(lJ)+96))
	AS = *(*int32)(unsafe.Add(a, uint32(AR)+56))
	if AS != 40 {
		aC = 0
		goto w
	}
	AT = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if AT != 3 {
		aC = 0
		goto w
	}
	AU = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if AU == 2 {
		aC = 0
		goto w
	}
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(lJ)+9)))
	aC = base.B2i32(AV&32 == 0)
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+513)) = uint8(aC)
	goto a
i7:
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	AC = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(ld) < uint32(AC) {
		goto jV
	}
	goto i8
jW:
	fT = 16384
	goto jX
jY:
	y = lj
	goto jZ
j0:
	N = fT
	goto j1
j2:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	lo = y >> 31
	bh = y ^ lo - lo
	if N == 0 {
		goto ka
	}
	lq = N >> 31
	bi = N ^ lq - lq
	if y == 0 {
		goto kb
	}
	ls = 1
	if uint32(bh) < uint32(bi) {
		goto kc
	}
	cS = bh + int32(uint32(bi)>>(uint(ls)%32))
kd:
	lt = base.I32_clz(cS)
	if uint32(cS) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(lt)%32))) {
		goto ke
	}
	lu = -16
kf:
	bj = lu + lt
	if 0 < bj {
		goto kg
	}
	fU = 0 - bj
	lx = int32(uint32(cS) >> (uint(fU) % 32))
	cV = int32(uint32(bh) >> (uint(fU) % 32))
	cW = int32(uint32(bi) >> (uint(fU) % 32))
kh:
	bk = 65536 - lx
ki:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = 16
	bl = bk*cW>>(uint(fV)%32) + cW
	bm = bk*cV>>(uint(fV)%32) + cV
	AG = base.I32_div_s(bl*bl+bm*bm, int32(-512))
	ly = AG * ((bk + 65536) >> 8)
	if 65535 < ly {
		bk = int32(uint32(ly)>>(uint(fV)%32)) + bk
		goto ki
	}
	lz = 0
	if y < lz {
		goto kj
	}
	lA = bm
kk:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lA
	lB = 0
	if N < lB {
		goto kl
	}
	lC = bl
km:
	*(*int32)(unsafe.Add(a, uint32(d))) = lC
	AH = base.I32_div_s(cW*bl+cV*bm, int32(65536))
	if !(0 < bj) {
	}
X:
	AI = *(*int32)(unsafe.Add(a, uint32(d)))
	lD = 4
	AJ = base.I32_div_s(AI, lD)
	*(*uint16)(unsafe.Add(a, uint32(l0)+252)) = uint16(AJ)
	AK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	AL = base.I32_div_s(AK, lD)
	*(*uint16)(unsafe.Add(a, uint32(l0)+254)) = uint16(AL)
	goto j3
ka:
	if y == 0 {
		goto X
	}
	if y < 0 {
		goto kn
	}
	lp = 65536
ko:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lp
	goto X
kn:
	lp = -65536
	goto ko
kb:
	if N < 0 {
		goto kp
	}
	lr = 65536
kq:
	*(*int32)(unsafe.Add(a, uint32(d))) = lr
	goto X
kp:
	lr = -65536
	goto kq
kc:
	cS = int32(uint32(bh)>>(uint(ls)%32)) + bi
	goto kd
ke:
	lu = -15
	goto kf
kg:
	cT = bi << (uint(bj) % 32)
	cU = bh << (uint(bj) % 32)
	lv = 1
	if uint32(cU) < uint32(cT) {
		goto kr
	}
	lw = int32(int64(int32(uint32(cT)>>(uint(lv)%32))) + int64(cU))
ks:
	lx = lw
	cV = cU
	cW = cT
	goto kh
kr:
	lw = int32(int64(cT) + int64(int32(uint32(cU)>>(uint(lv)%32))))
	goto ks
kj:
	lA = lz - bm
	goto kk
kl:
	lC = lB - bl
	goto km
bf:
	fX = 8843
	fY = 8842
	goto bg
bj:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = lI
	goto bf
kt:
	lH = 16
	AM = base.I32_div_s(cX<<(uint(lH)%32), cY)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = AM
	AN = base.I32_div_s(bn<<(uint(lH)%32), cY)
	lI = AN
	goto bj
j4:
	if 10920 < uint32(cY+5460) {
		goto kt
	}
	lF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = lF
	lI = lF
	goto bj
j5:
	fX = 8839
	fY = 8838
	goto bg
j6:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8844
	goto bh
j7:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8845
	goto bh
j8:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8844
	goto bi
j9:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8845
	goto bi
iZ:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	lK = O >> 31
	bo = O ^ lK - lK
	if ad == 0 {
		goto ku
	}
	lM = ad >> 31
	bp = ad ^ lM - lM
	if O == 0 {
		goto kv
	}
	lO = 1
	if uint32(bo) < uint32(bp) {
		goto kw
	}
	cZ = bo + int32(uint32(bp)>>(uint(lO)%32))
kx:
	lP = base.I32_clz(cZ)
	if uint32(cZ) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(lP)%32))) {
		goto ky
	}
	lQ = -16
kz:
	bq = lQ + lP
	if 0 < bq {
		goto kA
	}
	fZ = 0 - bq
	lT = int32(uint32(cZ) >> (uint(fZ) % 32))
	c2 = int32(uint32(bo) >> (uint(fZ) % 32))
	c3 = int32(uint32(bp) >> (uint(fZ) % 32))
kB:
	br = 65536 - lT
kC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = 16
	bs = br*c3>>(uint(f0)%32) + c3
	bt = br*c2>>(uint(f0)%32) + c2
	AW = base.I32_div_s(bs*bs+bt*bt, int32(-512))
	lU = AW * ((br + 65536) >> 8)
	if 65535 < lU {
		br = int32(uint32(lU)>>(uint(f0)%32)) + br
		goto kC
	}
	lV = 0
	if O < lV {
		goto kD
	}
	lW = bt
kE:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lW
	lX = 0
	if ad < lX {
		goto kF
	}
	lY = bs
kG:
	*(*int32)(unsafe.Add(a, uint32(d))) = lY
	AX = base.I32_div_s(c3*bs+c2*bt, int32(65536))
	if !(0 < bq) {
	}
Y:
	AY = *(*int32)(unsafe.Add(a, uint32(d)))
	lZ = 4
	AZ = base.I32_div_s(AY, lZ)
	*(*uint16)(unsafe.Add(a, uint32(l0)+248)) = uint16(AZ)
	A0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A1 = base.I32_div_s(A0, lZ)
	*(*uint16)(unsafe.Add(a, uint32(l0)+250)) = uint16(A1)
	goto i0
ku:
	if O == 0 {
		goto Y
	}
	if O < 0 {
		goto kH
	}
	lL = 65536
kI:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = lL
	goto Y
kH:
	lL = -65536
	goto kI
kv:
	if ad < 0 {
		goto kJ
	}
	lN = 65536
kK:
	*(*int32)(unsafe.Add(a, uint32(d))) = lN
	goto Y
kJ:
	lN = -65536
	goto kK
kw:
	cZ = int32(uint32(bo)>>(uint(lO)%32)) + bp
	goto kx
ky:
	lQ = -15
	goto kz
kA:
	c0 = bp << (uint(bq) % 32)
	c1 = bo << (uint(bq) % 32)
	lR = 1
	if uint32(c1) < uint32(c0) {
		goto kL
	}
	lS = int32(int64(int32(uint32(c0)>>(uint(lR)%32))) + int64(c1))
kM:
	lT = lS
	c2 = c1
	c3 = c0
	goto kB
kL:
	lS = int32(int64(c0) + int64(int32(uint32(c1)>>(uint(lR)%32))))
	goto kM
kD:
	lW = lV - bt
	goto kE
kF:
	lY = lX - bs
	goto kG
a1:
	f2 = 8843
	f3 = 8842
	goto a2
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = l5
	goto a1
kN:
	l4 = 16
	A3 = base.I32_div_s(c4<<(uint(l4)%32), c5)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = A3
	A4 = base.I32_div_s(bu<<(uint(l4)%32), c5)
	l5 = A4
	goto bk
i1:
	if 10920 < uint32(c5+5460) {
		goto kN
	}
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = l2
	l5 = l2
	goto bk
i2:
	f2 = 8839
	f3 = 8838
	goto a2
i3:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8844
	goto a3
i4:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8845
	goto a3
i5:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8844
	goto a4
i6:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8845
	goto a4
iR:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	l7 = P >> 31
	bv = P ^ l7 - l7
	if ae == 0 {
		goto kO
	}
	l9 = ae >> 31
	bw = ae ^ l9 - l9
	if P == 0 {
		goto kP
	}
	mb = 1
	if uint32(bv) < uint32(bw) {
		goto kQ
	}
	c6 = bv + int32(uint32(bw)>>(uint(mb)%32))
kR:
	mc = base.I32_clz(c6)
	if uint32(c6) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(mc)%32))) {
		goto kS
	}
	md = -16
kT:
	bx = md + mc
	if 0 < bx {
		goto kU
	}
	f4 = 0 - bx
	mg = int32(uint32(c6) >> (uint(f4) % 32))
	c9 = int32(uint32(bv) >> (uint(f4) % 32))
	da = int32(uint32(bw) >> (uint(f4) % 32))
kV:
	by = 65536 - mg
kW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = 16
	bz = by*da>>(uint(f5)%32) + da
	bA = by*c9>>(uint(f5)%32) + c9
	Bd = base.I32_div_s(bz*bz+bA*bA, int32(-512))
	mh = Bd * ((by + 65536) >> 8)
	if 65535 < mh {
		by = int32(uint32(mh)>>(uint(f5)%32)) + by
		goto kW
	}
	mi = 0
	if P < mi {
		goto kX
	}
	mj = bA
kY:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = mj
	mk = 0
	if ae < mk {
		goto kZ
	}
	ml = bz
k0:
	*(*int32)(unsafe.Add(a, uint32(d))) = ml
	Be = base.I32_div_s(da*bz+c9*bA, int32(65536))
	if !(0 < bx) {
	}
Z:
	Bf = *(*int32)(unsafe.Add(a, uint32(d)))
	mm = 4
	Bg = base.I32_div_s(Bf, mm)
	*(*uint16)(unsafe.Add(a, uint32(l0)+252)) = uint16(Bg)
	Bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Bi = base.I32_div_s(Bh, mm)
	*(*uint16)(unsafe.Add(a, uint32(l0)+254)) = uint16(Bi)
	goto iS
kO:
	if P == 0 {
		goto Z
	}
	if P < 0 {
		goto k1
	}
	l8 = 65536
k2:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l8
	goto Z
k1:
	l8 = -65536
	goto k2
kP:
	if ae < 0 {
		goto k3
	}
	ma = 65536
k4:
	*(*int32)(unsafe.Add(a, uint32(d))) = ma
	goto Z
k3:
	ma = -65536
	goto k4
kQ:
	c6 = int32(uint32(bv)>>(uint(mb)%32)) + bw
	goto kR
kS:
	md = -15
	goto kT
kU:
	c7 = bw << (uint(bx) % 32)
	c8 = bv << (uint(bx) % 32)
	me = 1
	if uint32(c8) < uint32(c7) {
		goto k5
	}
	mf = int32(int64(int32(uint32(c7)>>(uint(me)%32))) + int64(c8))
k6:
	mg = mf
	c9 = c8
	da = c7
	goto kV
k5:
	mf = int32(int64(c7) + int64(int32(uint32(c8)>>(uint(me)%32))))
	goto k6
kX:
	mj = mi - bA
	goto kY
kZ:
	ml = mk - bz
	goto k0
aX:
	f7 = 8843
	f8 = 8842
	goto aY
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = mr
	goto aX
k7:
	mq = 16
	Bj = base.I32_div_s(db<<(uint(mq)%32), dc)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = Bj
	Bk = base.I32_div_s(bB<<(uint(mq)%32), dc)
	mr = Bk
	goto bl
iT:
	if 10920 < uint32(dc+5460) {
		goto k7
	}
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = mo
	mr = mo
	goto bl
iU:
	f7 = 8839
	f8 = 8838
	goto aY
iV:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8844
	goto aZ
iW:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8845
	goto aZ
iX:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8844
	goto a0
iY:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8845
	goto a0
aT:
	ga = 8843
	gb = 8842
	goto aU
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = mx
	goto aT
k8:
	mw = 16
	By = base.I32_div_s(dd<<(uint(mw)%32), de)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = By
	Bz = base.I32_div_s(bC<<(uint(mw)%32), de)
	mx = Bz
	goto bm
iL:
	if 10920 < uint32(de+5460) {
		goto k8
	}
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = mu
	mx = mu
	goto bm
iM:
	ga = 8839
	gb = 8838
	goto aU
iN:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8844
	goto aV
iO:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8845
	goto aV
iP:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8844
	goto aW
iQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8845
	goto aW
iK:
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	df = 3
	mG = mz << (uint(df) % 32)
	mH = mF + mG
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = mB << (uint(df) % 32)
	mK = mF + mJ
	BK = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	gc = mC << (uint(df) % 32)
	mM = mL + gc
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	mO = mE << (uint(df) % 32)
	mP = mL + mO
	BL = *(*int32)(unsafe.Add(a, uint32(mP)+4))
	BM = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mM)))
	z = BM - mQ
	mR = 0
	BN = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(mH)+4))
	dg = BN - mS
	aG = mR - dg
	kk = base.I64_extend_i32_s(int32(64))
	if kk == 0 {
		goto k9
	}
	yf = base.I64_extend_i32_s(aG)
	if aG < 0 {
		goto la
	}
	yg = yf
lb:
	yh = base.I64_extend_i32_s(z)
	if z < 0 {
		goto lc
	}
	yi = yh
ld:
	Qj = base.I64_div_u_s(yg*yi+int64(uint64(kk)>>1), kk)
	gd = base.I32_wrap_i64(Qj)
le:
	mT = 0
	mU = z>>31 | 1
	if aG < mT {
		goto lf
	}
	mV = mU
lg:
	if mV < 0 {
		goto lh
	}
	mW = gd
li:
	A = BL - mN
	B = BK - mI
	kl = base.I64_extend_i32_s(int32(64))
	if kl == 0 {
		goto lj
	}
	yj = base.I64_extend_i32_s(B)
	if B < 0 {
		goto lk
	}
	yk = yj
ll:
	yl = base.I64_extend_i32_s(A)
	if A < 0 {
		goto lm
	}
	ym = yl
ln:
	Qk = base.I64_div_u_s(yk*ym+int64(uint64(kl)>>1), kl)
	ge = base.I32_wrap_i64(Qk)
lo:
	mX = 0
	mY = A>>31 | 1
	if B < mX {
		goto lp
	}
	mZ = mY
lq:
	if mZ < 0 {
		goto lr
	}
	m0 = ge
ls:
	s = mW + m0
	m1 = s >> 31
	km = base.I64_extend_i32_s(int32(64))
	if km == 0 {
		goto lt
	}
	yn = base.I64_extend_i32_s(B)
	if B < 0 {
		goto lu
	}
	yo = yn
lv:
	yp = base.I64_extend_i32_s(z)
	if z < 0 {
		goto lw
	}
	yq = yp
lx:
	Ql = base.I64_div_u_s(yo*yq+int64(uint64(km)>>1), km)
	gf = base.I32_wrap_i64(Ql)
ly:
	m2 = 0
	m3 = z>>31 | 1
	if B < m2 {
		goto lz
	}
	m4 = m3
lA:
	if m4 < 0 {
		goto lB
	}
	m5 = gf
lC:
	kn = base.I64_extend_i32_s(int32(64))
	if kn == 0 {
		goto lD
	}
	yr = base.I64_extend_i32_s(dg)
	if dg < 0 {
		goto lE
	}
	ys = yr
lF:
	yt = base.I64_extend_i32_s(A)
	if A < 0 {
		goto lG
	}
	yu = yt
lH:
	Qm = base.I64_div_u_s(ys*yu+int64(uint64(kn)>>1), kn)
	gg = base.I32_wrap_i64(Qm)
lI:
	m6 = 0
	m7 = A>>31 | 1
	if dg < m6 {
		goto lJ
	}
	m8 = m7
lK:
	if m8 < 0 {
		goto lL
	}
	m9 = gg
lM:
	na = m5 + m9
	nb = na >> 31
	if na^nb-nb < (s^m1-m1)*19 {
		goto lN
	}
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	nu = nt + mG
	BT = *(*int32)(unsafe.Add(a, uint32(nu)))
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	nw = nv + mO
	BU = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = gc + nv
	BV = *(*int32)(unsafe.Add(a, uint32(nx)))
	ny = nt + mJ
	BW = *(*int32)(unsafe.Add(a, uint32(ny)))
	nz = 4
	BX = base.I32_div_s(BT+(BU+BV)+BW, nz)
	*(*int32)(unsafe.Add(a, uint32(ns+bD<<3))) = BX
	BY = *(*int32)(unsafe.Add(a, uint32(ny)+4))
	BZ = *(*int32)(unsafe.Add(a, uint32(nu)+4))
	B0 = *(*int32)(unsafe.Add(a, uint32(nw)+4))
	B1 = *(*int32)(unsafe.Add(a, uint32(nx)+4))
	B2 = base.I32_div_s(BY+(BZ+(B0+B1)), nz)
	nA = ns
	nB = B2
lO:
	*(*int32)(unsafe.Add(a, uint32(nA+bD<<3)+4)) = nB
	B3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	nC = B3 + bD
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(nC))))
	B5 = B4 | 24
	*(*uint8)(unsafe.Add(a, uint32(nC))) = uint8(B5)
	goto a
k9:
	gd = 2147483647
	goto le
la:
	yg = 0 - yf
	goto lb
lc:
	yi = 0 - yh
	goto ld
lf:
	mV = mT - mU
	goto lg
lh:
	mW = mR - gd
	goto li
lj:
	ge = 2147483647
	goto lo
lk:
	yk = 0 - yj
	goto ll
lm:
	ym = 0 - yl
	goto ln
lp:
	mZ = mX - mY
	goto lq
lr:
	m0 = 0 - ge
	goto ls
lt:
	gf = 2147483647
	goto ly
lu:
	yo = 0 - yn
	goto lv
lw:
	yq = 0 - yp
	goto lx
lz:
	m4 = m2 - m3
	goto lA
lB:
	m5 = 0 - gf
	goto lC
lD:
	gg = 2147483647
	goto lI
lE:
	ys = 0 - yr
	goto lF
lG:
	yu = 0 - yt
	goto lH
lJ:
	m8 = m6 - m7
	goto lK
lL:
	m9 = 0 - gg
	goto lM
lN:
	gh = mI - mQ
	ko = base.I64_extend_i32_s(int32(64))
	if ko == 0 {
		goto lP
	}
	yv = base.I64_extend_i32_s(aG)
	if aG < 0 {
		goto lQ
	}
	yw = yv
lR:
	yx = base.I64_extend_i32_s(gh)
	if gh < 0 {
		goto lS
	}
	yy = yx
lT:
	Qn = base.I64_div_u_s(yw*yy+int64(uint64(ko)>>1), ko)
	gi = base.I32_wrap_i64(Qn)
lU:
	nc = 0
	nd = gh>>31 | 1
	if aG < nc {
		goto lV
	}
	ne = nd
lW:
	if ne < 0 {
		goto lX
	}
	nf = gi
lY:
	gj = mS - mN
	kp = base.I64_extend_i32_s(int32(64))
	if kp == 0 {
		goto lZ
	}
	yz = base.I64_extend_i32_s(B)
	if B < 0 {
		goto l0
	}
	yA = yz
l1:
	yB = base.I64_extend_i32_s(gj)
	if gj < 0 {
		goto l2
	}
	yC = yB
l3:
	Qo = base.I64_div_u_s(yA*yC+int64(uint64(kp)>>1), kp)
	gk = base.I32_wrap_i64(Qo)
l4:
	ng = 0
	nh = gj>>31 | 1
	if B < ng {
		goto l5
	}
	ni = nh
l6:
	if ni < 0 {
		goto l7
	}
	nj = gk
l8:
	aH = nf + nj
	dh = 0
	yD = base.I64_extend_i32_s(s)
	BO = base.B2i32(s < dh)
	if s < dh {
		goto l9
	}
	fC = yD
ma:
	if fC == 0 {
		goto mb
	}
	yE = base.I64_extend_i32_s(z)
	if z < 0 {
		goto mc
	}
	yF = yE
md:
	yG = base.I64_extend_i32_s(aH)
	if aH < 0 {
		goto me
	}
	yH = yG
mf:
	Qp = base.I64_div_u_s(yF*yH+int64(uint64(fC)>>1), fC)
	gl = base.I32_wrap_i64(Qp)
mg:
	gm = 0
	nk = aH>>31 | 1
	if z < gm {
		goto mh
	}
	gn = nk
mi:
	if s < dh {
		goto mj
	}
	nl = gn
mk:
	if nl < 0 {
		goto ml
	}
	nm = gl
mm:
	di = 0
	yI = base.I64_extend_i32_s(s)
	BP = base.B2i32(s < di)
	if s < di {
		goto mn
	}
	fD = yI
mo:
	if fD == 0 {
		goto mp
	}
	yJ = base.I64_extend_i32_s(A)
	if A < 0 {
		goto mq
	}
	yK = yJ
mr:
	yL = base.I64_extend_i32_s(aH)
	if aH < 0 {
		goto ms
	}
	yM = yL
mt:
	Qq = base.I64_div_u_s(yK*yM+int64(uint64(fD)>>1), fD)
	gp = base.I32_wrap_i64(Qq)
mu:
	gq = 0
	nn = aH>>31 | 1
	if A < gq {
		goto mv
	}
	gr = nn
mw:
	if s < di {
		goto mx
	}
	no = gr
my:
	if no < 0 {
		goto mz
	}
	np = gp
mA:
	nq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	BQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	nr = BQ + gc
	BR = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq+bD<<3))) = nm + BR
	BS = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	nA = nq
	nB = np + BS
	goto lO
lP:
	gi = 2147483647
	goto lU
lQ:
	yw = 0 - yv
	goto lR
lS:
	yy = 0 - yx
	goto lT
lV:
	ne = nc - nd
	goto lW
lX:
	nf = 0 - gi
	goto lY
lZ:
	gk = 2147483647
	goto l4
l0:
	yA = 0 - yz
	goto l1
l2:
	yC = 0 - yB
	goto l3
l5:
	ni = ng - nh
	goto l6
l7:
	nj = 0 - gk
	goto l8
l9:
	fC = 0 - yD
	goto ma
mb:
	gl = 2147483647
	goto mg
mc:
	yF = 0 - yE
	goto md
me:
	yH = 0 - yG
	goto mf
mh:
	gn = gm - nk
	goto mi
mj:
	nl = gm - gn
	goto mk
ml:
	nm = dh - gl
	goto mm
mn:
	fD = 0 - yI
	goto mo
mp:
	gp = 2147483647
	goto mu
mq:
	yK = 0 - yJ
	goto mr
ms:
	yM = 0 - yL
	goto mt
mv:
	gr = gq - nn
	goto mw
mx:
	no = gq - gr
	goto my
mz:
	np = di - gp
	goto mA
aS:
	dj = l0 + nD
	Cb = *(*int32)(unsafe.Add(a, uint32(dj)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = Cb
	Qr = *(*int64)(unsafe.Add(a, uint32(dj)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = Qr
	Qs = *(*int64)(unsafe.Add(a, uint32(dj)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = Qs
	Qt = *(*int64)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(j))) = Qt
	Cc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+238)) = uint16(Cc)
	goto a
iJ:
	nD = 124
	goto aS
aR:
	dk = l0 + nE
	Cf = *(*int32)(unsafe.Add(a, uint32(dk)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Cf
	Qu = *(*int64)(unsafe.Add(a, uint32(dk)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Qv
	Qw = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(h))) = Qw
	Cg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(Cg)
	goto a
iI:
	nE = 124
	goto aR
aQ:
	dl = l0 + nF
	Cj = *(*int32)(unsafe.Add(a, uint32(dl)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Cj
	Qx = *(*int64)(unsafe.Add(a, uint32(dl)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = Qx
	Qy = *(*int64)(unsafe.Add(a, uint32(dl)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Qy
	Qz = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(g))) = Qz
	Ck = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+242)) = uint16(Ck)
	goto a
iH:
	nF = 124
	goto aQ
aP:
	Q = l0 + nG
	nH = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = nH
	yN = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(j))) = yP
	QA = *(*int64)(unsafe.Add(a, uint32(Q)))
	QB = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	QC = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	Cn = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(g))) = yP
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Cn
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = QC
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = QB
	*(*int64)(unsafe.Add(a, uint32(h))) = QA
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = yO
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = yN
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = nH
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+242)) = uint16(gs)
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(gs)
	*(*uint16)(unsafe.Add(a, uint32(l0)+238)) = uint16(gs)
	goto a
iG:
	nG = 124
	goto aP
iA:
	nI = 16
	goto iB
iC:
	nK = nJ
	goto iD
iE:
	nL = 132
	goto iF
iv:
	nO = aI + 1
	if nM <= nO {
		goto e
	}
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(nO+k))))
	nP = 2 - Cr*gv
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = nP
	gw = nP
	goto iw
iy:
	gx = bF - 1
	goto iz
ix:
	nQ = bF + 1
	if nQ != 0 {
		gt = gw
		gu = aI
		bF = nQ
		goto aO
	}
	goto a
it:
	Ct = *(*int32)(unsafe.Add(a, uint32(r)))
	nT = 4
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct+nS<<(uint(nT)%32)-nT)))
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+8))
	if Cv < gz {
		bG = gy
		goto V
	}
	goto iu
ir:
	nX = 0
	CD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if CD == nX {
		nY = nX
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 134
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
io:
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if CF == 0 {
		goto a
	}
	goto c
ip:
	base.MemoryCopy(m, gC, gC+4, n1)
	goto iq
mB:
	CK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n2 = 3
	n3 = CK + gE<<(uint(n2)%32)
	CL = *(*int32)(unsafe.Add(a, uint32(n3)))
	CM = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n4 = CM + gD<<(uint(n2)%32)
	CN = *(*int32)(unsafe.Add(a, uint32(n4)))
	CO = *(*int32)(unsafe.Add(a, uint32(n3)+4))
	CP = *(*int32)(unsafe.Add(a, uint32(n4)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	CR = m.T0[CQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, CL-CN, CO-CP)
	a = m.M
	b = m.StepsLeft
	CS = m.ExcPending
	if CS != 0 {
		goto b
	}
	n5 = base.I32_div_s(CR, int32(2))
	CT = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	m.StepsLeft = b - 1
	m.T0[CT].(func(*base.Module, int32, int32, int32, int32))(m, l0, h, gD, n5)
	a = m.M
	b = m.StepsLeft
	CU = m.ExcPending
	if CU != 0 {
		goto b
	}
	CV = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	m.StepsLeft = b - 1
	m.T0[CV].(func(*base.Module, int32, int32, int32, int32))(m, l0, j, gE, 0-n5)
	a = m.M
	b = m.StepsLeft
	CW = m.ExcPending
	if CW != 0 {
		goto b
	}
	goto a
im:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	CI = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(gE) < uint32(CI) {
		goto mB
	}
	goto in
b:
	m.StepsLeft = b
	return 0
U:
	aJ = 16
	aK = 128
	goto q
aN:
	oc = af + 20
	if uint32(oc) < uint32(gF+n6*20) {
		af = oc
		goto ih
	}
	goto U
ii:
	aJ = bH
	aK = 130
	goto q
ij:
	aJ = bH
	aK = 132
	goto q
ik:
	aJ = bH
	aK = 138
	goto q
il:
	aJ = bH
	aK = 131
	goto q
ib:
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if C4 == 0 {
		goto a
	}
	goto c
ic:
	gJ = -9
	goto id
ie:
	of = gJ & 239
	goto ig
h0:
	oi = aL + do*20
	Db = *(*int32)(unsafe.Add(a, uint32(oi)+12))
	if Db == do {
		bI = oi
		goto h6
	}
	goto h1
h2:
	dp = aL + oh*20
	goto h3
h4:
	dr = aL
	goto aM
h7:
	oj = 130
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = oj
	f = oj
	goto d
h8:
	du = 132
	dv = dt
	dw = gN
	goto T
h9:
	du = 138
	dv = dt
	dw = gN
	goto T
ia:
	du = 131
	dv = dt
	dw = gN
	goto T
hS:
	or = aM + dy*20
	Dn = *(*int32)(unsafe.Add(a, uint32(or)+12))
	if Dn == dy {
		bK = or
		goto hV
	}
	dz = aM + gP*20
	goto hT
hW:
	C = 130
	D = R
	goto f
hX:
	C = 132
	D = R
	goto f
hY:
	C = 138
	D = R
	goto f
hZ:
	C = 131
	D = R
	goto f
hI:
	Dv = *(*int32)(unsafe.Add(a, uint32(c)))
	oz = Dv
	oA = 0
	goto hL
hM:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = bL
	goto hN
hR:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aO
	goto a
hP:
	oG = aO + 1
	if oD <= oG {
		goto e
	}
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(oG+k))))
	oH = 2 - DA*g0
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = oH
	oI = oH
	goto hQ
hC:
	bO = dG
	bP = 136
	goto C
hD:
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = g1
	DC = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	DD = *(*int32)(unsafe.Add(a, uint32(DC)+4))
	oQ = DD
	oR = 0
	oS = 320
	oT = 332
	goto hH
hE:
	bO = dG
	bP = 132
	goto C
hF:
	bO = dG
	bP = 138
	goto C
hG:
	bO = dG
	bP = 131
	goto C
hB:
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if DF == 0 {
		goto a
	}
	goto c
hu:
	DS = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	DT = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	g6 = 8
	g7 = oY
	dH = DS
	oZ = DT
	goto hv
hx:
	p = o2
	goto hy
hA:
	o = i + t
	dK = o + 1
	D2 = base.B2i32(uint32(p) < uint32(dK))
	if D2 == 0 {
		goto mC
	}
	bW = dK
mD:
	pt = *(*int32)(unsafe.Add(a, uint32(bR)))
	pu = *(*int32)(unsafe.Add(a, uint32(g9)))
	if pt == pu {
		goto mE
	}
	u = pt - pu
	if uint32(o) <= uint32(i) {
		goto bn
	}
	if t&3 != 0 {
		goto mF
	}
mG:
	if uint32(t-1) < 3 {
		goto bn
	}
	px = 3
	py = dI & px
	ah = dH + (i+py)<<(uint(px)%32)
	pz = py
mH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = Eb + u
	pA = ah + 8
	Ec = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pA))) = Ec + u
	pB = ah + 16
	Ed = *(*int32)(unsafe.Add(a, uint32(pB)))
	*(*int32)(unsafe.Add(a, uint32(pB))) = Ed + u
	pC = ah + 24
	Ee = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = Ee + u
	pD = pz + 4
	if t != pD {
		ah = ah + 32
		pz = pD
		goto mH
	}
bn:
	if uint32(p) < uint32(dK) {
		goto mI
	}
	if (p-i-t)&3 != 0 {
		goto mJ
	}
mK:
	if 4294967292 < uint32(i-p+t) {
		goto mL
	}
	pI = 3
	pJ = dJ & pI
	pK = ha - pJ
	hr = pJ << (uint(pI) % 32)
mM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = bR + hr
	pL = dW + 8
	Eg = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = Eg + u
	pM = dW + 16
	Eh = *(*int32)(unsafe.Add(a, uint32(pM)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = Eh + u
	pN = dW + 24
	Ei = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pN))) = Ei + u
	pO = 32
	pP = dW + pO
	Ej = *(*int32)(unsafe.Add(a, uint32(pP)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = Ej + u
	pQ = pK - 4
	if pQ != 0 {
		pK = pQ
		hr = hr + pO
		goto mM
	}
	S = bW
	goto j
mN:
	bX = (q + 1) & 65535
	if uint32(p) < uint32(bX) {
		goto aa
	}
	pR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(uint32(pR) <= uint32(q))|base.B2i32(uint32(pR) <= uint32(o)) != 0 {
		goto aa
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pS = 3
	dX = *(*int32)(unsafe.Add(a, uint32(hs+q<<(uint(pS)%32))))
	dY = *(*int32)(unsafe.Add(a, uint32(hs+o<<(uint(pS)%32))))
	if dX <= dY {
		goto mO
	}
	pT = o
	pU = q
	pV = dX
	ht = dY
mP:
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pW = 3
	pX = pU << (uint(pW) % 32)
	hu = *(*int32)(unsafe.Add(a, uint32(dZ+pX)))
	hv = *(*int32)(unsafe.Add(a, uint32(d)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv+pX)))
	pY = hu - hw
	pZ = pT << (uint(pW) % 32)
	bY = *(*int32)(unsafe.Add(a, uint32(dZ+pZ)))
	hx = *(*int32)(unsafe.Add(a, uint32(pZ+hv)))
	p0 = bY - hx
	if base.B2i32(dX != dY)&base.B2i32(hu != bY) == 0 {
		goto mQ
	}
	p7 = 0
	p8 = bX
	bZ = bX << 3
	d1 = p7
	d2 = p7
	d3 = dZ
	d4 = hs
mR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(d)))
	d5 = *(*int32)(unsafe.Add(a, uint32(Ek+bZ)))
	if d5 <= hx {
		goto mS
	}
	if hw <= d5 {
		hC = d1
		hD = d2
		d6 = d3
		hE = d4
		hF = d5 + pY
		goto bo
	}
	if d2 == 0 {
		goto mT
	}
	hA = d1
	p9 = d3
	hB = d4
mU:
	Eo = *(*int32)(unsafe.Add(a, uint32(bZ+hB)))
	yS = base.I64_extend_i32_s(Eo-ht) * base.I64_extend_i32_s(hA)
	hC = hA
	hD = 1
	d6 = p9
	hE = hB
	hF = bY + base.I32_wrap_i64(int64(uint64(yS+yS>>63+32768)>>16))
bo:
	*(*int32)(unsafe.Add(a, uint32(bZ+d6))) = hF
	qa = p8 + 1
	if uint32(qa) <= uint32(p) {
		p8 = qa
		bZ = bZ + 8
		d1 = hC
		d2 = hD
		d3 = d6
		d4 = hE
		goto mR
	}
aa:
	if o == 0 {
		goto mV
	}
	hG = o - 1
	if uint32(hG) < uint32(i) {
		goto ab
	}
	qb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(uint32(qb) <= uint32(q))|base.B2i32(uint32(qb) <= uint32(o)) != 0 {
		goto ab
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qc = 3
	d7 = *(*int32)(unsafe.Add(a, uint32(hH+q<<(uint(qc)%32))))
	d8 = *(*int32)(unsafe.Add(a, uint32(hH+o<<(uint(qc)%32))))
	if d7 <= d8 {
		goto mW
	}
	qd = o
	qe = q
	qf = d7
	hI = d8
mX:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qg = 3
	qh = qe << (uint(qg) % 32)
	hJ = *(*int32)(unsafe.Add(a, uint32(d9+qh)))
	hK = *(*int32)(unsafe.Add(a, uint32(d)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK+qh)))
	qi = hJ - hL
	qj = qd << (uint(qg) % 32)
	b0 = *(*int32)(unsafe.Add(a, uint32(d9+qj)))
	hM = *(*int32)(unsafe.Add(a, uint32(qj+hK)))
	qk = b0 - hM
	if base.B2i32(d7 != d8)&base.B2i32(hJ != b0) == 0 {
		goto mY
	}
	qr = 0
	qs = i
	b1 = i << 3
	eb = qr
	ec = qr
	ed = d9
	ee = hH
mZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(d)))
	ef = *(*int32)(unsafe.Add(a, uint32(Ep+b1)))
	if ef <= hM {
		goto m0
	}
	if hL <= ef {
		hR = eb
		hS = ec
		eg = ed
		hT = ee
		hU = ef + qi
		goto bp
	}
	if ec == 0 {
		goto m1
	}
	hP = eb
	qt = ed
	hQ = ee
m2:
	Et = *(*int32)(unsafe.Add(a, uint32(b1+hQ)))
	yT = base.I64_extend_i32_s(Et-hI) * base.I64_extend_i32_s(hP)
	hR = hP
	hS = 1
	eg = qt
	hT = hQ
	hU = b0 + base.I32_wrap_i64(int64(uint64(yT+yT>>63+32768)>>16))
bp:
	*(*int32)(unsafe.Add(a, uint32(b1+eg))) = hU
	qu = qs + 1
	if uint32(qu) <= uint32(hG) {
		qs = qu
		b1 = b1 + 8
		eb = hR
		ec = hS
		ed = eg
		ee = hT
		goto mZ
	}
ab:
	S = bV
	goto j
mC:
	E = dK
	ag = o
m3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(D3+E))))
	if g6&D4 != 0 {
		goto m4
	}
	q = ag
m5:
	bV = E + 1
	if uint32(bV) <= uint32(p) {
		E = bV
		ag = q
		goto m3
	}
	if i-q+t != 0 {
		goto mN
	}
	bW = bV
	goto mD
m4:
	o8 = 1
	bS = ag + o8
	hb = E - o8
	if uint32(hb) < uint32(bS) {
		goto ac
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.B2i32(uint32(o9) <= uint32(ag))|base.B2i32(uint32(o9) <= uint32(E)) != 0 {
		goto ac
	}
	hc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pa = 3
	dL = *(*int32)(unsafe.Add(a, uint32(hc+ag<<(uint(pa)%32))))
	dM = *(*int32)(unsafe.Add(a, uint32(hc+E<<(uint(pa)%32))))
	if dL <= dM {
		goto m6
	}
	pb = E
	pc = ag
	pd = dL
	hd = dM
m7:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pe = 3
	pf = pc << (uint(pe) % 32)
	he = *(*int32)(unsafe.Add(a, uint32(dN+pf)))
	hf = *(*int32)(unsafe.Add(a, uint32(d)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf+pf)))
	pg = he - hg
	ph = pb << (uint(pe) % 32)
	bT = *(*int32)(unsafe.Add(a, uint32(dN+ph)))
	hh = *(*int32)(unsafe.Add(a, uint32(ph+hf)))
	pi = bT - hh
	if base.B2i32(dL != dM)&base.B2i32(he != bT) == 0 {
		goto m8
	}
	pp = 0
	pq = bS
	bU = bS << 3
	dP = pp
	dQ = pp
	dR = dN
	dS = hc
m9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(d)))
	dT = *(*int32)(unsafe.Add(a, uint32(D5+bU)))
	if dT <= hh {
		goto na
	}
	if hg <= dT {
		hm = dP
		hn = dQ
		dU = dR
		ho = dS
		hp = dT + pg
		goto bq
	}
	if dQ == 0 {
		goto nb
	}
	hk = dP
	pr = dR
	hl = dS
nc:
	D9 = *(*int32)(unsafe.Add(a, uint32(bU+hl)))
	yR = base.I64_extend_i32_s(D9-hd) * base.I64_extend_i32_s(hk)
	hm = hk
	hn = 1
	dU = pr
	ho = hl
	hp = bT + base.I32_wrap_i64(int64(uint64(yR+yR>>63+32768)>>16))
bq:
	*(*int32)(unsafe.Add(a, uint32(bU+dU))) = hp
	ps = pq + 1
	if uint32(ps) <= uint32(hb) {
		pq = ps
		bU = bU + 8
		dP = hm
		dQ = hn
		dR = dU
		dS = ho
		goto m9
	}
ac:
	q = E
	goto m5
m6:
	pb = ag
	pc = E
	pd = dM
	hd = dL
	goto m7
m8:
	pj = bS << 3
	hi = pj + dN
	pk = bS
	hj = hf + pj
nd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(hj)))
	if dO < hg {
		goto ne
	}
	pl = dO + pg
nf:
	if hh < dO {
		goto ng
	}
	pm = dO + pi
nh:
	*(*int32)(unsafe.Add(a, uint32(hi))) = pm
	pn = 8
	po = pk + 1
	if uint32(po) <= uint32(hb) {
		hi = hi + pn
		pk = po
		hj = hj + pn
		goto nd
	}
	goto ac
ne:
	pl = bT
	goto nf
ng:
	pm = pl
	goto nh
na:
	hm = dP
	hn = dQ
	dU = dR
	ho = dS
	hp = dT + pi
	goto bq
nb:
	m.StepsLeft = b - 1
	D6 = Fn13674(m, he-bT, pd-hd)
	a = m.M
	b = m.StepsLeft
	D7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hk = D6
	pr = D8
	hl = D7
	goto nc
mE:
	S = bW
	goto j
mF:
	pv = dI & 3
	dV = o7
ni:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = Ea + u
	pw = pv - 1
	if pw != 0 {
		pv = pw
		dV = dV + 8
		goto ni
	}
	goto mG
mI:
	S = bW
	goto j
mJ:
	pE = 3
	hq = 0
nj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pF = 8
	pG = bR + hq + pF
	Ef = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pG))) = Ef + u
	pH = hq + pF
	if dJ&pE<<(uint(pE)%32) != pH {
		hq = pH
		goto nj
	}
	goto mK
mL:
	S = bW
	goto j
mO:
	pT = q
	pU = o
	pV = dY
	ht = dX
	goto mP
mQ:
	p1 = bX << 3
	hy = p1 + dZ
	p2 = bX
	hz = hv + p1
nk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(hz)))
	if d0 < hw {
		goto nl
	}
	p3 = d0 + pY
nm:
	if hx < d0 {
		goto nn
	}
	p4 = d0 + p0
no:
	*(*int32)(unsafe.Add(a, uint32(hy))) = p4
	p5 = 8
	p6 = p2 + 1
	if uint32(p6) <= uint32(p) {
		hy = hy + p5
		p2 = p6
		hz = hz + p5
		goto nk
	}
	goto aa
nl:
	p3 = bY
	goto nm
nn:
	p4 = p3
	goto no
mS:
	hC = d1
	hD = d2
	d6 = d3
	hE = d4
	hF = d5 + p0
	goto bo
mT:
	m.StepsLeft = b - 1
	El = Fn13674(m, hu-bY, pV-ht)
	a = m.M
	b = m.StepsLeft
	Em = *(*int32)(unsafe.Add(a, uint32(d)+8))
	En = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hA = El
	p9 = En
	hB = Em
	goto mU
mV:
	S = bV
	goto j
mW:
	qd = q
	qe = o
	qf = d8
	hI = d7
	goto mX
mY:
	ql = i << 3
	hN = ql + d9
	qm = i
	hO = hK + ql
np:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(hO)))
	if ea < hL {
		goto nq
	}
	qn = ea + qi
nr:
	if hM < ea {
		goto ns
	}
	qo = ea + qk
nt:
	*(*int32)(unsafe.Add(a, uint32(hN))) = qo
	qp = 8
	qq = qm + 1
	if uint32(qq) <= uint32(hG) {
		hN = hN + qp
		qm = qq
		hO = hO + qp
		goto np
	}
	goto ab
nq:
	qn = b0
	goto nr
ns:
	qo = qn
	goto nt
m0:
	hR = eb
	hS = ec
	eg = ed
	hT = ee
	hU = ef + qk
	goto bp
m1:
	m.StepsLeft = b - 1
	Eq = Fn13674(m, hJ-b0, qf-hI)
	a = m.M
	b = m.StepsLeft
	Er = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hP = Eq
	qt = Es
	hQ = Er
	goto m2
hh:
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Ev == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 129
	goto R
hi:
	qA = 234
	goto hj
hk:
	qC = 40
	goto hl
hm:
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Ex == 0 {
		goto a
	}
	goto c
ho:
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if EI != 0 {
		goto c
	}
	goto aI
hp:
	EK = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if EK == 0 {
		goto nu
	}
nv:
	EN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	qI = EN + b2
	EO = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	EP = EO | 8
	*(*uint8)(unsafe.Add(a, uint32(qI))) = uint8(EP)
	goto hq
nu:
	EL = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	qH = EL + b2<<3
	EM = *(*int32)(unsafe.Add(a, uint32(qH)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = EM + base.I32_wrap_i64(int64(uint64(yZ+yZ>>(uint(yW)%64)+yX)>>(uint(yY)%64)))
	goto nv
hr:
	ES = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	qJ = ES + b2<<3
	ET = *(*int32)(unsafe.Add(a, uint32(qJ)+4))
	*(*int32)(unsafe.Add(a, uint32(qJ)+4)) = ET + base.I32_wrap_i64(int64(uint64(yV+yV>>(uint(yW)%64)+yX)>>(uint(yY)%64)))
	goto hs
gY:
	EY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+98)))
	qM = EY
	goto gZ
g0:
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if EZ != 0 {
		goto c
	}
	goto a
g1:
	qO = 234
	goto g2
g3:
	qP = 40
	goto g4
g5:
	E1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if E1 != 0 {
		goto c
	}
	goto a
g6:
	Fb = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	qU = 1
	Fc = int32(*(*uint16)(unsafe.Add(a, uint32(Fb+ei<<(uint(qU)%32)-2))))
	Fd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+120)))
	ej = Fc - Fd + qU
	goto g7
g8:
	Ff = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	h0 = Ff
	goto g9
ha:
	qW = -1
	goto hb
hd:
	Fk = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if Fk == 0 {
		goto nw
	}
nx:
	Fn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	qY = Fn + b3
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(qY))))
	Fp = Fo | 8
	*(*uint8)(unsafe.Add(a, uint32(qY))) = uint8(Fp)
	goto he
nw:
	Fl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	qX = Fl + ek
	Fm = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = Fm + base.I32_wrap_i64(int64(uint64(y5+y5>>(uint(y2)%64)+y3)>>(uint(y4)%64)))
	goto nx
hf:
	Fs = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	qZ = Fs + ek + 4
	Ft = *(*int32)(unsafe.Add(a, uint32(qZ)))
	*(*int32)(unsafe.Add(a, uint32(qZ))) = Ft + base.I32_wrap_i64(int64(uint64(y1+y1>>(uint(y2)%64)+y3)>>(uint(y4)%64)))
	goto hg
br:
	q6 = e & 1
	if q6 != 0 {
		goto ny
	}
	q7 = 236
nz:
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0+q7))))
	if q6 != 0 {
		goto nA
	}
	q8 = 68
nB:
	h2 = l0 + q8
	Fz = int32(*(*uint16)(unsafe.Add(a, uint32(h2))))
	if uint32(Fz) <= uint32(h1) {
		goto nC
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q9 = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	ra = h1 << 3
	rb = q9 + ra
	FB = *(*int32)(unsafe.Add(a, uint32(rb)))
	FC = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	rc = FC + ra
	FD = *(*int32)(unsafe.Add(a, uint32(rc)))
	FE = *(*int32)(unsafe.Add(a, uint32(rb)+4))
	FF = *(*int32)(unsafe.Add(a, uint32(rc)+4))
	FG = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	FH = m.T0[FG].(func(*base.Module, int32, int32, int32) int32)(m, l0, FB-FD, FE-FF)
	a = m.M
	b = m.StepsLeft
	FI = m.ExcPending
	if FI != 0 {
		goto b
	}
	y6 = base.I64_extend_i32_s(FH)
	QL = int64(*(*int32)(unsafe.Add(a, uint32(l0)+472)))
	y7 = y6 * QL
	el = base.I32_wrap_i64(int64(uint64(y7+y7>>63+32768) >> 16))
	if b4 != q9 {
		goto nD
	}
	ai = h1
nE:
	QM = int64(*(*int32)(unsafe.Add(a, uint32(l0)+468)))
	y8 = QM * y6
	em = base.I32_wrap_i64(int64(uint64(y8+y8>>63+32768) >> 16))
	if em == 0 {
		goto E
	}
	FJ = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if FJ|base.B2i32(F == 0) != 0 {
		goto E
	}
	if F != 1 {
		goto nF
	}
	h3 = 0
nG:
	if h3 == ai {
		goto E
	}
	rf = b4 + h3<<3
	FM = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(rf))) = FM + em
E:
	if el == 0 {
		goto a
	}
	FN = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if base.B2i32(F == 0)|base.B2i32(FN == 7) != 0 {
		goto a
	}
	if F != 1 {
		goto nH
	}
	h4 = 0
nI:
	if h4 == ai {
		goto a
	}
	ri = b4 + h4<<3
	FQ = *(*int32)(unsafe.Add(a, uint32(ri)+4))
	*(*int32)(unsafe.Add(a, uint32(ri)+4)) = FQ + el
	goto a
gW:
	Fy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+152)))
	F = Fy
	q5 = l0 + 160
	goto br
gX:
	q2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+124)))
	q3 = 4
	if uint32(q3) < uint32(q2) {
		goto nJ
	}
	q4 = 0
nK:
	F = q4
	q5 = l0 + 132
	goto br
nJ:
	q4 = q2 - q3
	goto nK
ny:
	q7 = 234
	goto nz
nA:
	q8 = 40
	goto nB
nC:
	FA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if FA != 0 {
		goto c
	}
	goto a
nD:
	ai = -1
	goto nE
nF:
	b5 = b4
	b6 = 0
nL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b6 != ai {
		goto nM
	}
nN:
	if b6+1 != ai {
		goto nO
	}
nP:
	re = b6 + 2
	if re != F&-2 {
		b5 = b5 + 16
		b6 = re
		goto nL
	}
	if F&1 == 0 {
		goto E
	}
	h3 = b6 + 2
	goto nG
nM:
	FK = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = FK + em
	goto nN
nO:
	rd = b5 + 8
	FL = *(*int32)(unsafe.Add(a, uint32(rd)))
	*(*int32)(unsafe.Add(a, uint32(rd))) = FL + em
	goto nP
nH:
	b7 = b4 + 12
	b8 = 0
nQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b8 != ai {
		goto nR
	}
nS:
	if b8+1 != ai {
		goto nT
	}
nU:
	rh = b8 + 2
	if rh != F&-2 {
		b7 = b7 + 16
		b8 = rh
		goto nQ
	}
	if F&1 == 0 {
		goto a
	}
	h4 = b8 + 2
	goto nI
nR:
	rg = b7 - 8
	FO = *(*int32)(unsafe.Add(a, uint32(rg)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = FO + el
	goto nS
nT:
	FP = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = FP + el
	goto nU
gP:
	FV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if FV == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 129
	goto Q
gR:
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if FX != 0 {
		goto c
	}
	goto p
gS:
	if h6 == 0 {
		goto bs
	}
	if rk == 7 {
		goto p
	}
	FY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+461)))
	if FY != 0 {
		goto nV
	}
nW:
	F0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(F0+aj))))
	if F1&16 == 0 {
		goto p
	}
bs:
	F2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+252)))
	if F2 != 0 {
		goto nX
	}
nY:
	F6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+254)))
	if F6 == 0 {
		goto p
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if F7 != 7 {
		goto gV
	}
	goto aG
nV:
	FZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+254)))
	if FZ != 0 {
		goto bs
	}
	goto nW
nX:
	F3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	rl = F3 + aj
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(rl))))
	F5 = F4 | 8
	*(*uint8)(unsafe.Add(a, uint32(rl))) = uint8(F5)
	goto nY
gT:
	F9 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	rm = F9 + aj<<3
	Ga = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rm))) = Ga + base.I32_wrap_i64(int64(uint64(ze+ze>>(uint(zb)%64)-zc)>>(uint(zd)%64)))
	Gb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	rn = Gb + aj
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(rn))))
	Gd = Gc | 8
	*(*uint8)(unsafe.Add(a, uint32(rn))) = uint8(Gd)
	goto gU
gq:
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Gl == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 129
	goto o
gr:
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Gn == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 134
	goto o
ad:
	GV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	GW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	rC = GV + GW<<3
	GX = *(*int32)(unsafe.Add(a, uint32(rC)))
	GY = *(*int32)(unsafe.Add(a, uint32(b9)))
	GZ = *(*int32)(unsafe.Add(a, uint32(rC)+4))
	G1 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	G2 = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	G3 = m.T0[G2].(func(*base.Module, int32, int32, int32) int32)(m, l0, GX-GY, GZ-G1)
	a = m.M
	b = m.StepsLeft
	G4 = m.ExcPending
	if G4 != 0 {
		goto b
	}
	eq = b9
	T = ic
	al = ie
	ig = id
	ca = G3
	goto aD
nZ:
	ry = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if ry == rz {
		goto n0
	}
	GN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	rB = GN + ib<<3
	GO = *(*int32)(unsafe.Add(a, uint32(rB)))
	GP = *(*int32)(unsafe.Add(a, uint32(ak)))
	zf = base.I64_extend_i32_s(GO-GP) * base.I64_extend_i32_s(ry)
	zg = 63
	zh = 32768
	zi = 16
	GQ = *(*int32)(unsafe.Add(a, uint32(rB)+4))
	GR = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	zj = base.I64_extend_i32_s(GQ-GR) * base.I64_extend_i32_s(rz)
	GS = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	GT = m.T0[GS].(func(*base.Module, int32, int32, int32) int32)(m, l0, base.I32_wrap_i64(int64(uint64(zf+zf>>(uint(zg)%64)+zh)>>(uint(zi)%64))), base.I32_wrap_i64(int64(uint64(zj+zj>>(uint(zg)%64)+zh)>>(uint(zi)%64))))
	a = m.M
	b = m.StepsLeft
	GU = m.ExcPending
	if GU != 0 {
		goto b
	}
	b9 = h9
	ic = ak
	id = ia
	ie = GT
	goto ad
gt:
	Gx = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	rx = Gx + rt<<3
	Gy = *(*int32)(unsafe.Add(a, uint32(rx)))
	Gz = *(*int32)(unsafe.Add(a, uint32(ep)))
	GA = *(*int32)(unsafe.Add(a, uint32(rx)+4))
	GB = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	GC = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	GD = m.T0[GC].(func(*base.Module, int32, int32, int32) int32)(m, l0, Gy-Gz, GA-GB)
	a = m.M
	b = m.StepsLeft
	GE = m.ExcPending
	if GE != 0 {
		goto b
	}
	b9 = rs
	ic = ep
	id = 1
	ie = GD
	goto ad
gs:
	rv = h8 << 3
	Gu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h9 = rv + Gu
	Gv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ak = Gv + rv
	ia = 0
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+236)))
	Gw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	if uint32(ib) < uint32(Gw) {
		goto nZ
	}
	rw = 0
	eq = h9
	T = ak
	al = rw
	ig = ia
	ca = rw
	goto aD
n0:
	GF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	rA = GF + ib<<3
	GG = *(*int32)(unsafe.Add(a, uint32(rA)))
	GH = *(*int32)(unsafe.Add(a, uint32(ak)))
	GI = *(*int32)(unsafe.Add(a, uint32(rA)+4))
	GJ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	GK = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	GL = m.T0[GK].(func(*base.Module, int32, int32, int32) int32)(m, l0, GG-GH, GI-GJ)
	a = m.M
	b = m.StepsLeft
	GM = m.ExcPending
	if GM != 0 {
		goto b
	}
	b9 = h9
	ic = ak
	id = ia
	ie = GL
	goto ad
gv:
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if G6 != 0 {
		goto c
	}
	goto gO
gw:
	G7 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	rE = G7 + aP<<3
	G8 = *(*int32)(unsafe.Add(a, uint32(rE)))
	G9 = *(*int32)(unsafe.Add(a, uint32(T)))
	Ha = *(*int32)(unsafe.Add(a, uint32(rE)+4))
	Hb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Hc = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	Hd = m.T0[Hc].(func(*base.Module, int32, int32, int32) int32)(m, l0, G8-G9, Ha-Hb)
	a = m.M
	b = m.StepsLeft
	He = m.ExcPending
	if He != 0 {
		goto b
	}
	am = Hd
	goto aE
gx:
	Hf = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	rH = Hf + aP<<3
	Hg = *(*int32)(unsafe.Add(a, uint32(rH)))
	Hh = *(*int32)(unsafe.Add(a, uint32(T)))
	Hi = *(*int32)(unsafe.Add(a, uint32(rH)+4))
	Hj = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Hk = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	Hl = m.T0[Hk].(func(*base.Module, int32, int32, int32) int32)(m, l0, Hg-Hh, Hi-Hj)
	a = m.M
	b = m.StepsLeft
	Hm = m.ExcPending
	if Hm != 0 {
		goto b
	}
	am = Hl
	goto aE
gy:
	rO = am
	goto gN
gz:
	fE = 0 - zp
	goto gA
gB:
	ii = 2147483647
	goto gG
gC:
	zr = 0 - zq
	goto gD
gE:
	zt = 0 - zs
	goto gF
gH:
	ik = ij - rL
	goto gI
gJ:
	rM = ij - ik
	goto gK
gL:
	rN = er - ii
	goto gM
n1:
	HJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	if HJ == 0 {
		goto n2
	}
	rR = il
n3:
	HS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	rS = 3
	rT = HS + an<<(uint(rS)%32)
	HT = *(*int32)(unsafe.Add(a, uint32(rT)))
	HU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	rU = HU + rR<<(uint(rS)%32)
	HV = *(*int32)(unsafe.Add(a, uint32(rU)))
	HW = *(*int32)(unsafe.Add(a, uint32(rT)+4))
	HX = *(*int32)(unsafe.Add(a, uint32(rU)+4))
	HY = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	HZ = m.T0[HY].(func(*base.Module, int32, int32, int32) int32)(m, l0, HT-HV, HW-HX)
	a = m.M
	b = m.StepsLeft
	H0 = m.ExcPending
	if H0 != 0 {
		goto b
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H2 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	m.StepsLeft = b - 1
	m.T0[H2].(func(*base.Module, int32, int32, int32, int32))(m, l0, h, an, H1-HZ)
	a = m.M
	b = m.StepsLeft
	H3 = m.ExcPending
	if H3 != 0 {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(an)
	H4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+234)) = uint16(H4)
	H5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	if H5&1 == 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+232)) = uint16(an)
	goto a
gn:
	il = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	HH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if uint32(il) < uint32(HH) {
		goto n1
	}
	goto gp
n2:
	rQ = 3
	im = an << (uint(rQ) % 32)
	HK = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	HL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	QQ = *(*int64)(unsafe.Add(a, uint32(HL+il<<(uint(rQ)%32))))
	*(*int64)(unsafe.Add(a, uint32(im+HK))) = QQ
	HM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	HN = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	m.StepsLeft = b - 1
	m.T0[HN].(func(*base.Module, int32, int32, int32, int32))(m, l0, h, an, HM)
	a = m.M
	b = m.StepsLeft
	HO = m.ExcPending
	if HO != 0 {
		goto b
	}
	HP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	HQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	QR = *(*int64)(unsafe.Add(a, uint32(HQ+im)))
	*(*int64)(unsafe.Add(a, uint32(HP+im))) = QR
	HR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	rR = HR
	goto n3
gj:
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if H6 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 129
	goto k
gl:
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Ia != 0 {
		goto c
	}
	goto gm
n4:
	Iq = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	m.StepsLeft = b - 1
	et = m.T0[Iq].(func(*base.Module, int32, int32) int32)(m, l0, r0)
	a = m.M
	b = m.StepsLeft
	Ir = m.ExcPending
	if Ir != 0 {
		goto b
	}
	Is = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+238)))
	if Is == 0 {
		goto n5
	}
n6:
	Iv = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r2 = Iv + aQ<<3
	Iw = *(*int32)(unsafe.Add(a, uint32(r2)))
	Ix = *(*int32)(unsafe.Add(a, uint32(r2)+4))
	Iy = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	iq = m.T0[Iy].(func(*base.Module, int32, int32, int32) int32)(m, l0, Iw, Ix)
	a = m.M
	b = m.StepsLeft
	Iz = m.ExcPending
	if Iz != 0 {
		goto b
	}
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	if IA&1 == 0 {
		is = et
		goto bt
	}
	r3 = et - iq
	r4 = r3 >> 31
	r5 = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+513)))
	if r6 != 0 {
		goto n7
	}
	r7 = r5
n8:
	if r7 < r3^r4-r4 {
		goto n9
	}
	ir = et
oa:
	if r6 != 0 {
		is = ir
		goto bt
	}
	IB = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	m.StepsLeft = b - 1
	IC = m.T0[IB].(func(*base.Module, int32, int32, int32) int32)(m, l0, ir, 0)
	a = m.M
	b = m.StepsLeft
	ID = m.ExcPending
	if ID != 0 {
		goto b
	}
	is = IC
bt:
	IE = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	m.StepsLeft = b - 1
	m.T0[IE].(func(*base.Module, int32, int32, int32, int32))(m, l0, j, aQ, is-iq)
	a = m.M
	b = m.StepsLeft
	IF = m.ExcPending
	if IF != 0 {
		goto b
	}
	goto aB
gh:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Io = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(r0) < uint32(Io) {
		goto n4
	}
	goto gi
n5:
	r1 = aQ << 3
	It = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ip = r1 + It
	zu = base.I64_extend_i32_s(et)
	QS = int64(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	zv = zu * QS
	zw = 63
	zx = -8192
	zy = 14
	QT = int64(uint64(zv+zv>>(uint(zw)%64)-zx) >> (uint(zy) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ip))) = uint32(QT)
	QU = int64(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	zz = QU * zu
	QV = int64(uint64(zz+zz>>(uint(zw)%64)-zx) >> (uint(zy) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ip)+4)) = uint32(QV)
	Iu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	QW = *(*int64)(unsafe.Add(a, uint32(ip)))
	*(*int64)(unsafe.Add(a, uint32(Iu+r1))) = QW
	goto n6
n7:
	r7 = r5 >> 4
	goto n8
n9:
	ir = iq
	goto oa
gf:
	r9 = ao & 3
	sa = 0
	if 4 <= uint32(ao) {
		goto ob
	}
	sc = cb
	sd = sa
oc:
	se = 2
	iw = w + (sd<<(uint(se)%32) + l<<(uint(se)%32))
	ix = sc
	sf = r9
od:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IL = int32(*(*uint8)(unsafe.Add(a, uint32(k+1+ix))))
	*(*int32)(unsafe.Add(a, uint32(iw))) = IL
	sg = 1
	sh = ix + sg
	si = sf - sg
	if si != 0 {
		iw = iw + 4
		ix = sh
		sf = si
		goto od
	}
	sj = sh
oe:
	IM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	sk = sj
	sl = IM
	goto gg
ob:
	aR = c
	iu = sa
of:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = iu + (k + it)
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(eu+2))))
	*(*int32)(unsafe.Add(a, uint32(aR))) = IH
	iv = 4
	II = int32(*(*uint8)(unsafe.Add(a, uint32(eu+3))))
	*(*int32)(unsafe.Add(a, uint32(aR+iv))) = II
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(eu+iv))))
	*(*int32)(unsafe.Add(a, uint32(aR+8))) = IJ
	IK = int32(*(*uint8)(unsafe.Add(a, uint32(eu+5))))
	*(*int32)(unsafe.Add(a, uint32(aR+12))) = IK
	ev = iu + iv
	if ao&252 != ev {
		aR = aR + 16
		iu = ev
		goto of
	}
	sb = ev + it + 1
	if r9 == 0 {
		sj = sb
		goto oe
	}
	sc = sb
	sd = ev
	goto oc
gd:
	so = 0
	if ap != 1 {
		goto og
	}
	iB = cc
	ss = so
oh:
	st = 2
	su = iB + st
	IS = int32(*(*uint8)(unsafe.Add(a, uint32(k+su))))
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(iB+k+1))))
	*(*int32)(unsafe.Add(a, uint32(c+ss<<(uint(st)%32)))) = IS | base.I32_extend16_s(IT<<8)
	sv = su
oi:
	IU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	sw = sv
	sx = IU
	goto ge
og:
	ew = c
	sp = so
	ex = sm
oj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = k + ex
	sq = 2
	IO = int32(*(*uint8)(unsafe.Add(a, uint32(ey+sq))))
	iy = 8
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(ey+3))))
	*(*int32)(unsafe.Add(a, uint32(ew))) = base.I32_extend16_s(IO<<(uint(iy)%32)) | IP
	iz = 4
	IQ = int32(*(*uint8)(unsafe.Add(a, uint32(ey+5))))
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(ey+iz))))
	*(*int32)(unsafe.Add(a, uint32(ew+iz))) = IQ | base.I32_extend16_s(IR<<(uint(iy)%32))
	iA = sp + sq
	if ap&254 != iA {
		ew = ew + iy
		sp = iA
		ex = ex + iz
		goto oj
	}
	sr = ex + 5
	if ap&1 == 0 {
		sv = sr
		goto oi
	}
	iB = sr
	ss = iA
	goto oh
ga:
	IV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if IV == 0 {
		goto a
	}
	goto c
gb:
	I0 = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	base.MemoryCopy(m, sB, I0, sD)
	goto gc
f8:
	I3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if I3 != 0 {
		goto c
	}
	sG = 0
	goto f9
f7:
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if I7 == 0 {
		goto a
	}
	goto c
f5:
	Jc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Jc != 0 {
		goto c
	}
	sJ = 0
	goto f6
f2:
	sK = 0
	Jh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Jh == sK {
		sN = sK
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 134
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
f3:
	Ji = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	sL = Ji + iF<<3
	Jj = *(*int32)(unsafe.Add(a, uint32(sL)))
	Jk = *(*int32)(unsafe.Add(a, uint32(sL)+4))
	Jl = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	Jm = m.T0[Jl].(func(*base.Module, int32, int32, int32) int32)(m, l0, Jj, Jk)
	a = m.M
	b = m.StepsLeft
	Jn = m.ExcPending
	if Jn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Jm
	goto a
f1:
	Jv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Jv == 0 {
		goto a
	}
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = sZ
	goto a
ok:
	if e&1 != 0 {
		goto ol
	}
	JU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+238)))
	if JU != 0 {
		goto om
	}
on:
	JW = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	sT = 3
	sU = JW + ez<<(uint(sT)%32)
	JX = *(*int32)(unsafe.Add(a, uint32(sU)))
	JY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	sV = JY + eA<<(uint(sT)%32)
	JZ = *(*int32)(unsafe.Add(a, uint32(sV)))
	J0 = *(*int32)(unsafe.Add(a, uint32(sU)+4))
	J1 = *(*int32)(unsafe.Add(a, uint32(sV)+4))
	J2 = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	J3 = m.T0[J2].(func(*base.Module, int32, int32, int32) int32)(m, l0, JX-JZ, J0-J1)
	a = m.M
	b = m.StepsLeft
	J4 = m.ExcPending
	if J4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J3
	goto a
fZ:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	JJ = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(eA) < uint32(JJ) {
		goto ok
	}
	goto f0
ol:
	JL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	sQ = 3
	sR = JL + ez<<(uint(sQ)%32)
	JM = *(*int32)(unsafe.Add(a, uint32(sR)))
	JN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	sS = JN + eA<<(uint(sQ)%32)
	JO = *(*int32)(unsafe.Add(a, uint32(sS)))
	JP = *(*int32)(unsafe.Add(a, uint32(sR)+4))
	JQ = *(*int32)(unsafe.Add(a, uint32(sS)+4))
	JR = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	JS = m.T0[JR].(func(*base.Module, int32, int32, int32) int32)(m, l0, JM-JO, JP-JQ)
	a = m.M
	b = m.StepsLeft
	JT = m.ExcPending
	if JT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = JS
	goto a
oo:
	J5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	sW = 3
	eB = J5 + eA<<(uint(sW)%32)
	J6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eC = J6 + ez<<(uint(sW)%32)
	sX = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if sX == sY {
		goto op
	}
	Ke = *(*int32)(unsafe.Add(a, uint32(eC)))
	Kf = *(*int32)(unsafe.Add(a, uint32(eB)))
	zB = base.I64_extend_i32_s(Ke-Kf) * base.I64_extend_i32_s(sX)
	zC = 63
	zD = 32768
	zE = 16
	Kg = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	Kh = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	zF = base.I64_extend_i32_s(Kg-Kh) * base.I64_extend_i32_s(sY)
	Ki = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	Kj = m.T0[Ki].(func(*base.Module, int32, int32, int32) int32)(m, l0, base.I32_wrap_i64(int64(uint64(zB+zB>>(uint(zC)%64)+zD)>>(uint(zE)%64))), base.I32_wrap_i64(int64(uint64(zF+zF>>(uint(zC)%64)+zD)>>(uint(zE)%64))))
	a = m.M
	b = m.StepsLeft
	Kk = m.ExcPending
	if Kk != 0 {
		goto b
	}
	sZ = Kj
	goto az
om:
	JV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	if JV != 0 {
		goto oo
	}
	goto on
op:
	J7 = *(*int32)(unsafe.Add(a, uint32(eC)))
	J8 = *(*int32)(unsafe.Add(a, uint32(eB)))
	J9 = *(*int32)(unsafe.Add(a, uint32(eC)+4))
	Ka = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	Kb = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	Kc = m.T0[Kb].(func(*base.Module, int32, int32, int32) int32)(m, l0, J7-J8, J9-Ka)
	a = m.M
	b = m.StepsLeft
	Kd = m.ExcPending
	if Kd != 0 {
		goto b
	}
	QY = int64(*(*int32)(unsafe.Add(a, uint32(l0)+188)))
	zA = QY * base.I64_extend_i32_s(Kc)
	QZ = int64(uint64(zA+zA>>63+32768) >> 16)
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(QZ)
	goto a
fY:
	Kr = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	m.StepsLeft = b - 1
	Ks = m.T0[Kr].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	Kt = m.ExcPending
	if Kt != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Ks
	goto a
fU:
	s3 = aS + 1
	if eD <= s3 {
		goto e
	}
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(s3+k))))
	s4 = 2 - KT*iK
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = s4
	iL = s4
	goto fV
bu:
	iO = iL + aS
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = iO
	if iO < eD {
		aS = iO
		s2 = base.B2i32(iN == 1)
		iJ = iN
		goto ay
	}
	goto e
oq:
	s5 = iJ - 1
	if s5 == 0 {
		goto a
	}
	iN = s5
	goto bu
fW:
	switch cd - 88 {
	case 0:
	case 1:
		goto oq
	default:
		goto fX
	}
	iN = iJ + 1
	goto bu
dJ:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	KU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	if uint32(KU) <= uint32(aT) {
		goto bv
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s8 = 1
	s9 = s7 + s8
	KV = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if uint32(KV+s8) <= uint32(s9) {
		goto bv
	}
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	KW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if uint32(ta) < uint32(KW) {
		goto or
	}
bv:
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if KX == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 134
bw:
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(aT)
	LE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+234)) = uint16(LE)
	LF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	if LF&16 != 0 {
		goto os
	}
ot:
	goto a
or:
	if s9 != 0 {
		goto ou
	}
	iP = ta
	eE = 0
ov:
	tb = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if eE < tb {
		goto ow
	}
	tc = iQ
ox:
	K2 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	td = eE - iQ
	te = td >> 31
	if td^te-te < K2 {
		goto oy
	}
	aU = eE
oz:
	K3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	if K3 == 0 {
		goto oA
	}
	ti = iP
oB:
	tj = 3
	tk = aT << (uint(tj) % 32)
	La = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	tl = tk + La
	Lb = *(*int32)(unsafe.Add(a, uint32(tl)))
	Lc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	tm = Lc + ti<<(uint(tj)%32)
	Ld = *(*int32)(unsafe.Add(a, uint32(tm)))
	Le = *(*int32)(unsafe.Add(a, uint32(tl)+4))
	Lf = *(*int32)(unsafe.Add(a, uint32(tm)+4))
	Lg = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	eF = m.T0[Lg].(func(*base.Module, int32, int32, int32) int32)(m, l0, Lb-Ld, Le-Lf)
	a = m.M
	b = m.StepsLeft
	Lh = m.ExcPending
	if Lh != 0 {
		goto b
	}
	Li = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	tn = Li + tk
	Lj = *(*int32)(unsafe.Add(a, uint32(tn)))
	Lk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Ll = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	to = Lk + Ll<<3
	Lm = *(*int32)(unsafe.Add(a, uint32(to)))
	Ln = *(*int32)(unsafe.Add(a, uint32(tn)+4))
	Lo = *(*int32)(unsafe.Add(a, uint32(to)+4))
	Lp = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	Lq = m.T0[Lp].(func(*base.Module, int32, int32, int32) int32)(m, l0, Lj-Lm, Ln-Lo)
	a = m.M
	b = m.StepsLeft
	Lr = m.ExcPending
	if Lr != 0 {
		goto b
	}
	tp = 0
	if aU^eF < tp {
		goto oC
	}
	tq = aU
oD:
	Ls = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+300)))
	if Ls != 0 {
		goto oE
	}
	aq = aU
oF:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0+aV&3<<2)+264))
	if aV&4 != 0 {
		goto oG
	}
	if 0 <= aq {
		goto oH
	}
	tF = aq - ce
	cg = aV
	G = tF >> 31 & tF
F:
	if cg&8 == 0 {
		iT = G
		goto bx
	}
	LA = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+513)))
	tG = 0
	iS = LA >> (uint(base.B2i32(LB != tG)) % 32)
	if tG <= eF {
		goto oI
	}
	tI = 0 - iS
	if G < tI {
		goto oJ
	}
	tJ = tI
oK:
	iT = tJ
bx:
	LC = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	m.StepsLeft = b - 1
	m.T0[LC].(func(*base.Module, int32, int32, int32, int32))(m, l0, l0+68, aT, iT-Lq)
	a = m.M
	b = m.StepsLeft
	LD = m.ExcPending
	if LD != 0 {
		goto b
	}
	goto bw
ou:
	KY = *(*int32)(unsafe.Add(a, uint32(l0)+500))
	m.StepsLeft = b - 1
	KZ = m.T0[KY].(func(*base.Module, int32, int32) int32)(m, l0, s7)
	a = m.M
	b = m.StepsLeft
	K0 = m.ExcPending
	if K0 != 0 {
		goto b
	}
	K1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	iP = K1
	eE = KZ
	goto ov
ow:
	tc = tb - iQ
	goto ox
oy:
	aU = tc
	goto oz
oA:
	tf = 3
	tg = aT << (uint(tf) % 32)
	K4 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	iR = tg + K4
	K5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	th = K5 + iP<<(uint(tf)%32)
	K6 = *(*int32)(unsafe.Add(a, uint32(th)))
	zG = base.I64_extend_i32_s(aU)
	Q0 = int64(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	zH = zG * Q0
	zI = 63
	zJ = -8192
	zK = 14
	*(*int32)(unsafe.Add(a, uint32(iR))) = K6 + base.I32_wrap_i64(int64(uint64(zH+zH>>(uint(zI)%64)-zJ)>>(uint(zK)%64)))
	K7 = *(*int32)(unsafe.Add(a, uint32(th)+4))
	Q1 = int64(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	zL = Q1 * zG
	*(*int32)(unsafe.Add(a, uint32(iR)+4)) = K7 + base.I32_wrap_i64(int64(uint64(zL+zL>>(uint(zI)%64)-zJ)>>(uint(zK)%64)))
	K8 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q2 = *(*int64)(unsafe.Add(a, uint32(iR)))
	*(*int64)(unsafe.Add(a, uint32(K8+tg))) = Q2
	K9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	ti = K9
	goto oB
oC:
	tq = tp - aU
	goto oD
oE:
	aq = tq
	goto oF
oG:
	Lt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+238)))
	Lu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	if Lt != Lu {
		goto oL
	}
	tr = aq - eF
	ts = tr >> 31
	tt = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+513)))
	if tu != 0 {
		goto oM
	}
	tv = tt
oN:
	if tv < tr^ts-ts {
		goto oO
	}
	tw = aq
oP:
	tx = tu
	cf = tw
oQ:
	if tx != 0 {
		goto oR
	}
	Lw = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	m.StepsLeft = b - 1
	Lx = m.T0[Lw].(func(*base.Module, int32, int32, int32) int32)(m, l0, cf, ce)
	a = m.M
	b = m.StepsLeft
	Ly = m.ExcPending
	if Ly != 0 {
		goto b
	}
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	cg = Lz
	G = Lx
	goto F
oL:
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+513)))
	tx = Lv
	cf = aq
	goto oQ
oM:
	tv = tt >> 4
	goto oN
oO:
	tw = eF
	goto oP
oR:
	if !(0 <= cf) {
		tB = cf - ce
		cg = aV
		G = tB >> 31 & tB
		goto F
	}
	ty = ce + cf
	tz = 0
	if tz < ty {
		goto oS
	}
	tA = tz
oT:
	cg = aV
	G = tA
	goto F
oS:
	tA = ty
	goto oT
oH:
	tC = ce + aq
	tD = 0
	if tD < tC {
		goto oU
	}
	tE = tD
oV:
	cg = aV
	G = tE
	goto F
oU:
	tE = tC
	goto oV
oI:
	if iS < G {
		goto oW
	}
	tH = iS
oX:
	iT = tH
	goto bx
oW:
	tH = G
	goto oX
oJ:
	tJ = G
	goto oK
os:
	*(*uint16)(unsafe.Add(a, uint32(l0)+232)) = uint16(aT)
	goto ot
dK:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	LG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+68)))
	if uint32(ar) < uint32(LG) {
		goto oY
	}
oZ:
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if LI == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 134
by:
	*(*uint16)(unsafe.Add(a, uint32(l0)+236)) = uint16(ar)
	MC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+234)) = uint16(MC)
	MD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	if MD&16 != 0 {
		goto o0
	}
o1:
	goto a
o2:
	LJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+238)))
	if LJ != 0 {
		goto o3
	}
o4:
	LL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	tK = 3
	tL = LL + ar<<(uint(tK)%32)
	LM = *(*int32)(unsafe.Add(a, uint32(tL)))
	LN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	tM = LN + iU<<(uint(tK)%32)
	LO = *(*int32)(unsafe.Add(a, uint32(tM)))
	LP = *(*int32)(unsafe.Add(a, uint32(tL)+4))
	LQ = *(*int32)(unsafe.Add(a, uint32(tM)+4))
	LR = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	LS = m.T0[LR].(func(*base.Module, int32, int32, int32) int32)(m, l0, LM-LO, LP-LQ)
	a = m.M
	b = m.StepsLeft
	LT = m.ExcPending
	if LT != 0 {
		goto b
	}
	as = LS
bz:
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if iV <= 0 {
		v = as
		goto bA
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if base.B2i32(eI+iV <= as)|base.B2i32(as <= eI-iV) != 0 {
		v = as
		goto bA
	}
	tQ = 0
	if as < tQ {
		goto o5
	}
	tR = eI
o6:
	v = tR
bA:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	ch = *(*int32)(unsafe.Add(a, uint32(l0+aW&3<<2)+264))
	if aW&4 != 0 {
		goto o7
	}
	if 0 <= v {
		goto o8
	}
	tZ = v - ch
	H = tZ >> 31 & tZ
	ci = aW
G:
	if ci&8 == 0 {
		iX = H
		goto bB
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	Mp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+513)))
	t0 = 0
	iW = Mo >> (uint(base.B2i32(Mp != t0)) % 32)
	if t0 <= v {
		goto o9
	}
	t2 = 0 - iW
	if H < t2 {
		goto pa
	}
	t3 = t2
pb:
	iX = t3
bB:
	Mq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	t4 = 3
	t5 = Mq + ar<<(uint(t4)%32)
	Mr = *(*int32)(unsafe.Add(a, uint32(t5)))
	Ms = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Mt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	t6 = Ms + Mt<<(uint(t4)%32)
	Mu = *(*int32)(unsafe.Add(a, uint32(t6)))
	Mv = *(*int32)(unsafe.Add(a, uint32(t5)+4))
	Mw = *(*int32)(unsafe.Add(a, uint32(t6)+4))
	Mx = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	m.StepsLeft = b - 1
	My = m.T0[Mx].(func(*base.Module, int32, int32, int32) int32)(m, l0, Mr-Mu, Mv-Mw)
	a = m.M
	b = m.StepsLeft
	Mz = m.ExcPending
	if Mz != 0 {
		goto b
	}
	MA = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	m.StepsLeft = b - 1
	m.T0[MA].(func(*base.Module, int32, int32, int32, int32))(m, l0, l0+68, ar, iX-My)
	a = m.M
	b = m.StepsLeft
	MB = m.ExcPending
	if MB != 0 {
		goto b
	}
	goto by
oY:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+232)))
	LH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	if uint32(iU) < uint32(LH) {
		goto o2
	}
	goto oZ
pc:
	LU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	tN = 3
	eG = LU + iU<<(uint(tN)%32)
	LV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eH = LV + ar<<(uint(tN)%32)
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	tP = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if tO == tP {
		goto pd
	}
	Mc = *(*int32)(unsafe.Add(a, uint32(eH)))
	Md = *(*int32)(unsafe.Add(a, uint32(eG)))
	zN = base.I64_extend_i32_s(Mc-Md) * base.I64_extend_i32_s(tO)
	zO = 63
	zP = 32768
	zQ = 16
	Me = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	Mf = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	zR = base.I64_extend_i32_s(Me-Mf) * base.I64_extend_i32_s(tP)
	Mg = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	Mh = m.T0[Mg].(func(*base.Module, int32, int32, int32) int32)(m, l0, base.I32_wrap_i64(int64(uint64(zN+zN>>(uint(zO)%64)+zP)>>(uint(zQ)%64))), base.I32_wrap_i64(int64(uint64(zR+zR>>(uint(zO)%64)+zP)>>(uint(zQ)%64))))
	a = m.M
	b = m.StepsLeft
	Mi = m.ExcPending
	if Mi != 0 {
		goto b
	}
	as = Mh
	goto bz
o3:
	LK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	if LK != 0 {
		goto pc
	}
	goto o4
pd:
	LW = *(*int32)(unsafe.Add(a, uint32(eH)))
	LX = *(*int32)(unsafe.Add(a, uint32(eG)))
	LY = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	LZ = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	L0 = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	m.StepsLeft = b - 1
	Ma = m.T0[L0].(func(*base.Module, int32, int32, int32) int32)(m, l0, LW-LX, LY-LZ)
	a = m.M
	b = m.StepsLeft
	Mb = m.ExcPending
	if Mb != 0 {
		goto b
	}
	Q3 = int64(*(*int32)(unsafe.Add(a, uint32(l0)+188)))
	zM = Q3 * base.I64_extend_i32_s(Ma)
	as = base.I32_wrap_i64(int64(uint64(zM+zM>>63+32768) >> 16))
	goto bz
o5:
	tR = tQ - eI
	goto o6
o7:
	Mj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+513)))
	if Mj != 0 {
		goto pe
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	m.StepsLeft = b - 1
	Ml = m.T0[Mk].(func(*base.Module, int32, int32, int32) int32)(m, l0, v, ch)
	a = m.M
	b = m.StepsLeft
	Mm = m.ExcPending
	if Mm != 0 {
		goto b
	}
	Mn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	H = Ml
	ci = Mn
	goto G
pe:
	if !(0 <= v) {
		tV = v - ch
		H = tV >> 31 & tV
		ci = aW
		goto G
	}
	tS = ch + v
	tT = 0
	if tT < tS {
		goto pf
	}
	tU = tT
pg:
	H = tU
	ci = aW
	goto G
pf:
	tU = tS
	goto pg
o8:
	tW = ch + v
	tX = 0
	if tX < tW {
		goto ph
	}
	tY = tX
pi:
	H = tY
	ci = aW
	goto G
ph:
	tY = tW
	goto pi
o9:
	if iW < H {
		goto pj
	}
	t1 = iW
pk:
	iX = t1
	goto bB
pj:
	t1 = H
	goto pk
pa:
	t3 = H
	goto pb
o0:
	*(*uint16)(unsafe.Add(a, uint32(l0)+232)) = uint16(ar)
	goto o1
dL:
	t7 = 0
	ME = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	eK = iY - 183
	if ME <= eJ+eK<<1 {
		goto pl
	}
	MF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	MG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(eK) < uint32(MF-MG+1) {
		goto pm
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 130
	goto a
pl:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 131
	goto a
pm:
	if uint32(iY) < 184 {
		i6 = eJ
		goto bC
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if iY != 184 {
		goto pn
	}
	i5 = eJ
	ua = t7
po:
	ub = 2
	uc = i5 + ub
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(iZ+uc))))
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(i5+iZ+1))))
	*(*int32)(unsafe.Add(a, uint32(c+ua<<(uint(ub)%32)))) = ML | base.I32_extend16_s(MM<<8)
	i6 = uc
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = i6
	goto a
pn:
	eL = c
	i0 = eJ
	t8 = t7
pp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = i0 + iZ
	MH = int32(*(*uint8)(unsafe.Add(a, uint32(eM+1))))
	i1 = 8
	t9 = 2
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(eM+t9))))
	*(*int32)(unsafe.Add(a, uint32(eL))) = base.I32_extend16_s(MH<<(uint(i1)%32)) | MI
	i2 = 4
	MJ = int32(*(*uint8)(unsafe.Add(a, uint32(eM+i2))))
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(eM+3))))
	*(*int32)(unsafe.Add(a, uint32(eL+i2))) = MJ | base.I32_extend16_s(MK<<(uint(i1)%32))
	i3 = i0 + i2
	i4 = t8 + t9
	if eK&-2 != i4 {
		eL = eL + i1
		i0 = i3
		t8 = i4
		goto pp
	}
	if eK&1 == 0 {
		i6 = i3
		goto bC
	}
	i5 = i3
	ua = i4
	goto po
dM:
	ud = 0
	MN = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+328)))
	eN = i7 - 175
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if MN <= eN+cj {
		goto pq
	}
	MO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	MP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(eN) < uint32(MO-MP+1) {
		goto pr
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 130
	goto a
pq:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 131
	goto a
pr:
	if uint32(i7) < 176 {
		jc = cj
		goto bD
	}
	ue = 3
	uf = eN & ue
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	if uint32(ue) <= uint32((i7+80)&255) {
		goto ps
	}
	ui = cj
	uj = ud
pt:
	ja = c + uj<<2
	jb = ui
	uk = uf
pu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(jb+(ug+1)))))
	*(*int32)(unsafe.Add(a, uint32(ja))) = MU
	ul = 1
	um = jb + ul
	un = uk - ul
	if un != 0 {
		ja = ja + 4
		jb = um
		uk = un
		goto pu
	}
	jc = um
bD:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = jc
	goto a
ps:
	aX = c
	i8 = ud
pv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = i8 + (cj + ug)
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(eO+1))))
	*(*int32)(unsafe.Add(a, uint32(aX))) = MQ
	i9 = 4
	MR = int32(*(*uint8)(unsafe.Add(a, uint32(eO+2))))
	*(*int32)(unsafe.Add(a, uint32(aX+i9))) = MR
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(eO+3))))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = MS
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(eO+i9))))
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = MT
	eP = i8 + i9
	if eN&-4 != eP {
		aX = aX + 16
		i8 = eP
		goto pv
	}
	uh = cj + eP
	if uf == 0 {
		jc = uh
		goto bD
	}
	ui = uh
	uj = eP
	goto pt
pw:
	U = jd
	V = 16
	goto g
ah:
	uv = at + 20
	if uint32(uv) < uint32(je+up*20) {
		at = uv
		goto dN
	}
	goto pw
dO:
	U = 130
	V = eQ
	goto g
dP:
	U = 132
	V = eQ
	goto g
dQ:
	U = 138
	V = eQ
	goto g
dR:
	U = 131
	V = eQ
	goto g
fN:
	*(*int32)(unsafe.Add(a, uint32(c))) = 17
	goto a
px:
	W = ji
	X = 16
	goto i
aw:
	uD = au + 20
	if uint32(uD) < uint32(jj+ux*20) {
		au = uD
		goto fO
	}
	goto px
fP:
	W = 130
	X = eS
	goto i
fQ:
	W = 132
	X = eS
	goto i
fR:
	W = 138
	X = eS
	goto i
fS:
	W = 131
	X = eS
	goto i
fH:
	Y = *(*int32)(unsafe.Add(a, uint32(jn)))
	Nc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cH-Nc+1) <= uint32(Y) {
		goto z
	}
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+8))
	if jo != 0 {
		goto py
	}
	if Y == 0 {
		goto x
	}
	uP = Y << 2
	if uP == 0 {
		goto x
	}
	base.MemoryFill(m, c, int32(0), uP)
x:
	Ni = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Ni + Y
	goto a
py:
	if Y == 0 {
		goto x
	}
	uE = Y & 3
	uF = 0
	if 4 <= uint32(Y) {
		goto pz
	}
	uJ = uF
pA:
	uK = 2
	uL = uJ << (uint(uK) % 32)
	jr = uL + jo
	js = w + (uL + l<<(uint(uK)%32))
	uM = uE
pB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nh = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = Nh >> 2
	uN = 4
	uO = uM - 1
	if uO != 0 {
		jr = jr + uN
		js = js + uN
		uM = uO
		goto pB
	}
	goto x
pz:
	eU = 0
	uG = uF
pC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = c + eU
	eW = eU + jo
	Nd = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = 2
	*(*int32)(unsafe.Add(a, uint32(eV))) = Nd >> (uint(eX) % 32)
	jp = 4
	Ne = *(*int32)(unsafe.Add(a, uint32(eW+jp)))
	*(*int32)(unsafe.Add(a, uint32(eV+jp))) = Ne >> (uint(eX) % 32)
	uH = 8
	Nf = *(*int32)(unsafe.Add(a, uint32(eW+uH)))
	*(*int32)(unsafe.Add(a, uint32(eV+uH))) = Nf >> (uint(eX) % 32)
	uI = 12
	Ng = *(*int32)(unsafe.Add(a, uint32(eW+uI)))
	*(*int32)(unsafe.Add(a, uint32(eV+uI))) = Ng >> (uint(eX) % 32)
	jq = uG + jp
	if Y&-4 != jq {
		eU = eU + 16
		uG = jq
		goto pC
	}
	if uE == 0 {
		goto x
	}
	uJ = jq
	goto pA
pD:
	Z = jt
	aa = 16
	goto h
av:
	uX = av + 20
	if uint32(uX) < uint32(ju+uR*20) {
		av = uX
		goto fI
	}
	goto pD
fJ:
	Z = 130
	aa = eY
	goto h
fK:
	Z = 132
	aa = eY
	goto h
fL:
	Z = 138
	aa = eY
	goto h
fM:
	Z = 131
	aa = eY
	goto h
P:
	aY = 16
	aZ = 128
	goto n
au:
	u4 = aw + 20
	if uint32(u4) < uint32(jy+uY*20) {
		aw = u4
		goto fC
	}
	goto P
fD:
	aY = ck
	aZ = 130
	goto n
fE:
	aY = ck
	aZ = 132
	goto n
fF:
	aY = ck
	aZ = 138
	goto n
fG:
	aY = ck
	aZ = 131
	goto n
fy:
	Nw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Nw == 0 {
		goto a
	}
	goto c
fz:
	Nx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Nx == 0 {
		goto a
	}
	goto c
fA:
	Ny = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+301)))
	Nz = Ny&int32(int64(u7)^int64(int32(-1))) | e1
	*(*uint8)(unsafe.Add(a, uint32(l0)+301)) = uint8(Nz)
	goto a
fB:
	va = *(*int32)(unsafe.Add(a, uint32(l0)))
	NA = *(*int32)(unsafe.Add(a, uint32(va)+96))
	NB = *(*int32)(unsafe.Add(a, uint32(NA)+56))
	if NB != 40 {
		goto a
	}
	vb = 4
	vc = e1 & vb
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = vc ^ vb
	cl = 0
	if vc == cl {
		cm = cl
		goto H
	}
	NC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+250)))
	if NC != 0 {
		cm = cl
		goto H
	}
	ND = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+254)))
	if ND != 0 {
		cm = cl
		goto H
	}
	NE = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if NE == 2 {
		cm = cl
		goto H
	}
	NF = int32(*(*uint8)(unsafe.Add(a, uint32(va)+9)))
	cm = base.B2i32(NF&32 == 0)
H:
	*(*uint8)(unsafe.Add(a, uint32(l0)+513)) = uint8(cm)
	goto a
at:
	vs = 141
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = vs
	f = vs
	goto d
fo:
	vh = 0
	goto fr
fs:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = vl & 255
	goto ft
fx:
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = a1
	goto a
fv:
	vp = a1 + 1
	if vm <= vp {
		goto e
	}
	NQ = int32(*(*uint8)(unsafe.Add(a, uint32(vp+k))))
	vq = 2 - NQ*jG
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = vq
	vr = vq
	goto fw
e6:
	NR = *(*int32)(unsafe.Add(a, uint32(l0)))
	NS = *(*int32)(unsafe.Add(a, uint32(NR)+96))
	NT = *(*int32)(unsafe.Add(a, uint32(NS)+56))
	e5 = NT
	goto e7
e8:
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+230)))
	if NU != 0 {
		goto pE
	}
	vt = e5
pF:
	e6 = vt
	goto e9
pE:
	vt = e5 | 256
	goto pF
fa:
	NV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+231)))
	if NV != 0 {
		goto pG
	}
	vu = e6
pH:
	e7 = vu
	goto fb
pG:
	vu = e6 | 512
	goto pH
fc:
	NW = *(*int32)(unsafe.Add(a, uint32(l0)))
	NX = *(*int32)(unsafe.Add(a, uint32(NW)+784))
	if NX != 0 {
		goto pI
	}
	vv = e7
pJ:
	e8 = vv
	goto fd
pI:
	vv = e7 | 1024
	goto pJ
fe:
	NY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+512)))
	if NY != 0 {
		goto pK
	}
	vw = e8
pL:
	e9 = vw
	goto ff
pK:
	vw = e8 | 4096
	goto pL
fg:
	vy = jI | 32768
	goto fh
fi:
	vz = vy
	goto fj
fk:
	N1 = int32(*(*uint16)(unsafe.Add(a, uint32(co)+294)))
	vA = 0
	vB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+186)))
	jK = base.B2i32(N1 != vA) & base.B2i32(uint32(vB) < 21)
	N2 = int32(*(*uint16)(unsafe.Add(a, uint32(co)+612)))
	if N2 == vA {
		fb = jK
		goto ae
	}
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(co)+614)))
	if vC == 0 {
		fb = jK
		goto ae
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(co)+616))
	fa = N3
	vD = vC
pM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N4 = int32(*(*uint16)(unsafe.Add(a, uint32(fa))))
	if uint32(N4) < uint32(vB) {
		goto pN
	}
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(fa+2))))
	fb = base.B2i32(N5&8 == 0)
ae:
	if fb != 0 {
		goto pO
	}
	vF = jJ | 262144
pP:
	fc = vF
	goto fl
pN:
	vE = vD - 1
	if vE != 0 {
		fa = fa + 4
		vD = vE
		goto pM
	}
	fb = jK
	goto ae
pO:
	vF = jJ
	goto pP
fm:
	vG = fc
	goto fn
pQ:
	vJ = 3
	vK = vH << (uint(vJ) % 32)
	N9 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	vL = vK + N9
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+4))
	vN = vI << (uint(vJ) % 32)
	Oa = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	vO = vN + Oa
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+4))
	vQ = vM - vP
	vR = *(*int32)(unsafe.Add(a, uint32(vL)))
	vS = *(*int32)(unsafe.Add(a, uint32(vO)))
	vT = base.B2i32(vR == vS) & base.B2i32(vM == vP)
	if vT != 0 {
		goto pR
	}
	jL = vR - vS
pS:
	jM = base.B2i32(e&1 == 0) | vT
	if jM != 0 {
		goto pT
	}
	J = jL
pU:
	if jM != 0 {
		goto pV
	}
	ab = 0 - vQ
pW:
	if J|ab != 0 {
		goto pX
	}
pY:
	Oh = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	wa = Oh + vK
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	Oi = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	wc = Oi + vN
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+4))
	we = wb - wd
	wf = *(*int32)(unsafe.Add(a, uint32(wa)))
	wg = *(*int32)(unsafe.Add(a, uint32(wc)))
	wh = base.B2i32(wg == wf) & base.B2i32(wb == wd)
	if wh != 0 {
		goto pZ
	}
	jP = wf - wg
p0:
	wi = jM | wh
	if wi != 0 {
		goto p1
	}
	K = jP
p2:
	if wi != 0 {
		goto p3
	}
	ac = 0 - we
p4:
	if K|ac != 0 {
		goto p5
	}
p6:
	fo = int32(*(*int16)(unsafe.Add(a, uint32(l0)+252)))
	wz = int32(*(*int16)(unsafe.Add(a, uint32(l0)+248)))
	cB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+254)))
	jS = int32(*(*int16)(unsafe.Add(a, uint32(l0)+250)))
	fp = (fo*wz + cB*jS - -8192) >> 14
	if fp <= 16381 {
		goto p7
	}
	wB = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = cB << (uint(wB) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = fo << (uint(wB) % 32)
	if fo == 16384 {
		goto p8
	}
	if cB != 16384 {
		goto bE
	}
	jT = 8841
	jU = 8840
bF:
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = jU
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = jT
	if wz == 16384 {
		goto p9
	}
	if jS == 16384 {
		goto qa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8846
bG:
	Or = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+244)))
	if Or == 16384 {
		goto qb
	}
	Os = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+246)))
	if Os == 16384 {
		goto qc
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8847
bH:
	if cB|jS != 0 {
		a2 = 0
		goto y
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(l0)+516))
	if Ot != 0 {
		a2 = 0
		goto y
	}
	wE = *(*int32)(unsafe.Add(a, uint32(l0)))
	Ou = *(*int32)(unsafe.Add(a, uint32(wE)+96))
	Ov = *(*int32)(unsafe.Add(a, uint32(Ou)+56))
	if Ov != 40 {
		a2 = 0
		goto y
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if Ow != 3 {
		a2 = 0
		goto y
	}
	Ox = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if Ox == 2 {
		a2 = 0
		goto y
	}
	Oy = int32(*(*uint8)(unsafe.Add(a, uint32(wE)+9)))
	a2 = base.B2i32(Oy&32 == 0)
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+513)) = uint8(a2)
	goto a
e4:
	vI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	N7 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(vI) < uint32(N7) {
		goto pQ
	}
	goto e5
pR:
	jL = 16384
	goto pS
pT:
	J = vQ
	goto pU
pV:
	ab = jL
	goto pW
pX:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	vU = J >> 31
	cp = J ^ vU - vU
	if ab == 0 {
		goto qd
	}
	vW = ab >> 31
	cq = ab ^ vW - vW
	if J == 0 {
		goto qe
	}
	vY = 1
	if uint32(cp) < uint32(cq) {
		goto qf
	}
	fe = cp + int32(uint32(cq)>>(uint(vY)%32))
qg:
	vZ = base.I32_clz(fe)
	if uint32(fe) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(vZ)%32))) {
		goto qh
	}
	v0 = -16
qi:
	cr = v0 + vZ
	if 0 < cr {
		goto qj
	}
	jN = 0 - cr
	v3 = int32(uint32(fe) >> (uint(jN) % 32))
	fh = int32(uint32(cp) >> (uint(jN) % 32))
	fi = int32(uint32(cq) >> (uint(jN) % 32))
qk:
	cs = 65536 - v3
ql:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jO = 16
	ct = cs*fi>>(uint(jO)%32) + fi
	cu = cs*fh>>(uint(jO)%32) + fh
	Ob = base.I32_div_s(ct*ct+cu*cu, int32(-512))
	v4 = Ob * ((cs + 65536) >> 8)
	if 65535 < v4 {
		cs = int32(uint32(v4)>>(uint(jO)%32)) + cs
		goto ql
	}
	v5 = 0
	if J < v5 {
		goto qm
	}
	v6 = cu
qn:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v6
	v7 = 0
	if ab < v7 {
		goto qo
	}
	v8 = ct
qp:
	*(*int32)(unsafe.Add(a, uint32(d))) = v8
	Oc = base.I32_div_s(fi*ct+fh*cu, int32(65536))
	if !(0 < cr) {
	}
af:
	Od = *(*int32)(unsafe.Add(a, uint32(d)))
	v9 = 4
	Oe = base.I32_div_s(Od, v9)
	*(*uint16)(unsafe.Add(a, uint32(l0)+244)) = uint16(Oe)
	Of = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Og = base.I32_div_s(Of, v9)
	*(*uint16)(unsafe.Add(a, uint32(l0)+246)) = uint16(Og)
	goto pY
qd:
	if J == 0 {
		goto af
	}
	if J < 0 {
		goto qq
	}
	vV = 65536
qr:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = vV
	goto af
qq:
	vV = -65536
	goto qr
qe:
	if ab < 0 {
		goto qs
	}
	vX = 65536
qt:
	*(*int32)(unsafe.Add(a, uint32(d))) = vX
	goto af
qs:
	vX = -65536
	goto qt
qf:
	fe = int32(uint32(cp)>>(uint(vY)%32)) + cq
	goto qg
qh:
	v0 = -15
	goto qi
qj:
	ff = cq << (uint(cr) % 32)
	fg = cp << (uint(cr) % 32)
	v1 = 1
	if uint32(fg) < uint32(ff) {
		goto qu
	}
	v2 = int32(int64(int32(uint32(ff)>>(uint(v1)%32))) + int64(fg))
qv:
	v3 = v2
	fh = fg
	fi = ff
	goto qk
qu:
	v2 = int32(int64(ff) + int64(int32(uint32(fg)>>(uint(v1)%32))))
	goto qv
qm:
	v6 = v5 - cu
	goto qn
qo:
	v8 = v7 - ct
	goto qp
pZ:
	jP = 16384
	goto p0
p1:
	K = we
	goto p2
p3:
	ac = jP
	goto p4
p5:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	wj = K >> 31
	cv = K ^ wj - wj
	if ac == 0 {
		goto qw
	}
	wl = ac >> 31
	cw = ac ^ wl - wl
	if K == 0 {
		goto qx
	}
	wn = 1
	if uint32(cv) < uint32(cw) {
		goto qy
	}
	fj = cv + int32(uint32(cw)>>(uint(wn)%32))
qz:
	wo = base.I32_clz(fj)
	if uint32(fj) < uint32(int32(base.Ui32(int32(-1431655766))>>(uint(wo)%32))) {
		goto qA
	}
	wp = -16
qB:
	cx = wp + wo
	if 0 < cx {
		goto qC
	}
	jQ = 0 - cx
	ws = int32(uint32(fj) >> (uint(jQ) % 32))
	fm = int32(uint32(cv) >> (uint(jQ) % 32))
	fn = int32(uint32(cw) >> (uint(jQ) % 32))
qD:
	cy = 65536 - ws
qE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = 16
	cz = cy*fn>>(uint(jR)%32) + fn
	cA = cy*fm>>(uint(jR)%32) + fm
	Oj = base.I32_div_s(cz*cz+cA*cA, int32(-512))
	wt = Oj * ((cy + 65536) >> 8)
	if 65535 < wt {
		cy = int32(uint32(wt)>>(uint(jR)%32)) + cy
		goto qE
	}
	wu = 0
	if K < wu {
		goto qF
	}
	wv = cA
qG:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = wv
	ww = 0
	if ac < ww {
		goto qH
	}
	wx = cz
qI:
	*(*int32)(unsafe.Add(a, uint32(d))) = wx
	Ok = base.I32_div_s(fn*cz+fm*cA, int32(65536))
	if !(0 < cx) {
	}
ag:
	Ol = *(*int32)(unsafe.Add(a, uint32(d)))
	wy = 4
	Om = base.I32_div_s(Ol, wy)
	*(*uint16)(unsafe.Add(a, uint32(l0)+248)) = uint16(Om)
	On = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Oo = base.I32_div_s(On, wy)
	*(*uint16)(unsafe.Add(a, uint32(l0)+250)) = uint16(Oo)
	goto p6
qw:
	if K == 0 {
		goto ag
	}
	if K < 0 {
		goto qJ
	}
	wk = 65536
qK:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = wk
	goto ag
qJ:
	wk = -65536
	goto qK
qx:
	if ac < 0 {
		goto qL
	}
	wm = 65536
qM:
	*(*int32)(unsafe.Add(a, uint32(d))) = wm
	goto ag
qL:
	wm = -65536
	goto qM
qy:
	fj = int32(uint32(cv)>>(uint(wn)%32)) + cw
	goto qz
qA:
	wp = -15
	goto qB
qC:
	fk = cw << (uint(cx) % 32)
	fl = cv << (uint(cx) % 32)
	wq = 1
	if uint32(fl) < uint32(fk) {
		goto qN
	}
	wr = int32(int64(int32(uint32(fk)>>(uint(wq)%32))) + int64(fl))
qO:
	ws = wr
	fm = fl
	fn = fk
	goto qD
qN:
	wr = int32(int64(fk) + int64(int32(uint32(fl)>>(uint(wq)%32))))
	goto qO
qF:
	wv = wu - cA
	goto qG
qH:
	wx = ww - cz
	goto qI
bE:
	jT = 8843
	jU = 8842
	goto bF
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = wD
	goto bE
qP:
	wC = 16
	Op = base.I32_div_s(fo<<(uint(wC)%32), fp)
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = Op
	Oq = base.I32_div_s(cB<<(uint(wC)%32), fp)
	wD = Oq
	goto bI
p7:
	if 10920 < uint32(fp+5460) {
		goto qP
	}
	wA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = wA
	wD = wA
	goto bI
p8:
	jT = 8839
	jU = 8838
	goto bF
p9:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8844
	goto bG
qa:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = 8845
	goto bG
qb:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8844
	goto bH
qc:
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = 8845
	goto bH
e1:
	Oz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+302)) = uint8(Oz)
	goto a
e2:
	if ax&256 == 0 {
		goto bJ
	}
	OA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	if uint32(fq) < uint32(OA) {
		goto bJ
	}
	OB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+302)) = uint8(OB)
bJ:
	if ax&512 == 0 {
		goto bK
	}
	OC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+230)))
	if OC == 0 {
		goto bK
	}
	OD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+302)) = uint8(OD)
bK:
	if ax&1024 == 0 {
		goto bL
	}
	OE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+231)))
	if OE == 0 {
		goto bL
	}
	OF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+302)) = uint8(OF)
bL:
	if ax&2048 == 0 {
		goto bM
	}
	OG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	if uint32(OG) <= uint32(fq) {
		goto bM
	}
	OH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+302)) = uint8(OH)
bM:
	if ax&4096 == 0 {
		goto bN
	}
	OI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+230)))
	if OI == 0 {
		goto bN
	}
	OJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+302)) = uint8(OJ)
bN:
	if ax&8192 == 0 {
		goto a
	}
	OK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+231)))
	if OK == 0 {
		goto a
	}
	goto e3
N:
	a3 = 16
	a4 = 128
	goto m
ar:
	wM = ay + 20
	if uint32(wM) < uint32(jV+wG*20) {
		ay = wM
		goto eW
	}
	goto N
eX:
	a3 = cC
	a4 = 130
	goto m
eY:
	a3 = cC
	a4 = 132
	goto m
eZ:
	a3 = cC
	a4 = 138
	goto m
e0:
	a3 = cC
	a4 = 131
	goto m
aq:
	OW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if OW == 0 {
		goto a
	}
	goto c
ap:
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if O1 == 0 {
		goto a
	}
	goto c
eQ:
	O2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if O2 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 129
	goto B
eS:
	O5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if O5 != 0 {
		goto c
	}
	goto eT
M:
	a5 = 16
	a6 = 128
	goto l
ao:
	xa = az + 20
	if uint32(xa) < uint32(j2+w4*20) {
		az = xa
		goto eL
	}
	goto M
eM:
	a5 = cD
	a6 = 130
	goto l
eN:
	a5 = cD
	a6 = 132
	goto l
eO:
	a5 = cD
	a6 = 138
	goto l
eP:
	a5 = cD
	a6 = 131
	goto l
eJ:
	Ph = *(*int32)(unsafe.Add(a, uint32(r)))
	xd = 4
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph+xc<<(uint(xd)%32)-xd)))
	Pj = *(*int32)(unsafe.Add(a, uint32(Pi)+8))
	if Pj < j7 {
		cE = j6
		goto L
	}
	goto eK
eH:
	Pp = *(*int32)(unsafe.Add(a, uint32(r)))
	xi = 4
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp+xh<<(uint(xi)%32)-xi)))
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+8))
	if Pr < j9 {
		cF = j8
		goto K
	}
	goto eI
eE:
	fw = int32(uint32(a7*3) >> 10)
	goto J
eD:
	fw = int32(uint32(a7) >> 9)
	goto J
eC:
	fw = int32(uint32(a7) >> 10)
	goto J
eF:
	Pv = base.I32_div_s(a7*(xo-4), int32(8))
	xp = Pv
	goto eG
ez:
	fx = int32(uint32(a8*3) >> 10)
	goto I
ey:
	fx = int32(uint32(a8) >> 9)
	goto I
ex:
	fx = int32(uint32(a8) >> 10)
	goto I
eA:
	xv = a8 * (xu - 4) >> 3
	goto eB
ep:
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if Pw != 0 {
		goto qQ
	}
qR:
	fy = xx
	goto eq
qQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 129
	goto qR
es:
	fz = kb - 32
	goto am
er:
	fz = kb - 16
	goto am
eu:
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if PE != 0 {
		goto c
	}
	goto an
ev:
	xC = -7
	goto ew
em:
	PI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+462)))
	if PI == 0 {
		goto a
	}
	goto c
en:
	PO = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	base.MemoryCopy(m, xH, PO, xJ)
	goto eo
el:
	xM = xL + kd
	xN = 0
	if xN < xM {
		goto qS
	}
	xO = xN
qT:
	*(*int32)(unsafe.Add(a, uint32(c))) = xO
	goto a
qS:
	xO = xM
	goto qT
ek:
	xQ = *(*int32)(unsafe.Add(a, uint32(fF+e&3<<2)))
	ke = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(0 <= ke) {
		xU = ke - xQ
		*(*int32)(unsafe.Add(a, uint32(c))) = xU >> 31 & xU
		goto a
	}
	xR = xQ + ke
	xS = 0
	if xS < xR {
		goto qU
	}
	xT = xS
qV:
	*(*int32)(unsafe.Add(a, uint32(c))) = xT
	goto a
qU:
	xT = xR
	goto qV
ea:
	kh = 2147483647
	goto ef
eb:
	zU = 0 - zT
	goto ec
ed:
	zW = 0 - zV
	goto ee
eg:
	xY = xW - xX
	goto eh
ei:
	xZ = 0 - kh
	goto ej
dZ:
	x0 = 133
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x0
	f = x0
	goto d
d0:
	kr = 0 - zX
	goto d1
d2:
	kj = 2147483647
	goto d5
d3:
	zZ = 0 - zY
	goto d4
d6:
	x2 = 0 - x1
	goto d7
d8:
	x3 = fB - kj
	goto d9
dY:
	x5 = 132
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x5
	f = x5
	goto d
dW:
	x6 = 1
	goto dX
dV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a
}
func Fn16056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, a5, c, e, a6, a7, a8, af, a9, f, ag, ah, q, J, ai, K int32
	var ba, bb, bc, o, aj, L, bd, v, be, j, ak, bf, bg, bh, w, x int32
	var al, am, an, y, bi, bj, r, ao, bk, bl, ap, bm, N, bn, O, z int32
	var aq, P, bo, bp, ar, A, as, at, au, av, aw, s, t, B, C, Q int32
	var R, S, ax, T, d, h, u, ay, U, bq, br, bs, p, az, V, bt int32
	var i, bu, g, W, bv, aA, bw, aB, aC, bx, by, aD, aE, aF, bz, aG int32
	var aH, bA, bB, aI, X, bC, bD, aJ, bE, k, aK, aL, aM, bF, aN, bG int32
	var bH, aO, aP, aQ, aR, aS, aT, l, D, aU, E, Y, aV, bI, bJ, Z int32
	var bK, aW, bL, bM, aX, aY, F, aZ, G, aa, a0, bN, bO, ab, bP, a1 int32
	var bQ, bR, bS, bT, a2, bU, bV, a3, bW, ac, bX, H, bY, I, bZ, b0 int32
	var b1, n, a4, b2, b3, b4 int32
	var ad int64
	_, _, _ = a7, bL, bQ
	ae = 0
	a5 = m.G0
	c = a5 - 16
	m.G0 = c
	m.StepsLeft = b - 1
	e = Fn16068(m, l0+4, ae, 1114111)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = ad
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = ad
	*(*uint8)(unsafe.Add(a, uint32(l0)+188)) = uint8(base.B2i32(l3 == 63))
	m.StepsLeft = b - 1
	a7 = Fn16115(m, e, l1)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	af = l3 & 1
	if af != 0 {
		goto r
	}
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	f = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if 0 < f {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = 0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return l0
a:
	m.StepsLeft = b
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = e
	goto s
v:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if bk == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn16129(m, e)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if ap == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	O = ap
	z = bm + f<<3
g:
	if z <= 128 {
		goto w
	}
	m.StepsLeft = b - 1
	P = Fn15493(m, z)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = P
	if P == 0 {
		goto x
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	ar = bp
	A = P
y:
	if ar&255 != 0 {
		goto z
	}
	if l3&4 != 0 {
		goto A
	}
	s = A
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = s
	t = s
	B = s
	C = s
C:
	Q = l3 & 16
	R = l3 & 32
	S = l3 & 2
	ax = l3 & 4
	T = 0
	d = T
	h = T
	u = T
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	U = 0
	if d < U {
		p = U
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bq <= d {
		p = U
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br+d<<2)))
	p = bs
h:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	V = base.I32_extend16_s(az)
	if az&17 != 0 {
		i = 0
		goto i
	}
	if V&2 != 0 {
		i = p + 6
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i = bt
i:
	bu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if V < 0 {
		goto E
	}
	g = V >> 5
F:
	m.StepsLeft = b - 1
	W = Fn16096(m, e, i, g, 1)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aA = 0
	if base.B2i32(g <= W)|base.B2i32(g <= aA) == aA {
		goto G
	}
	if ax == 0 {
		H = h
		goto j
	}
	if S != 0 {
		goto H
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(bX+u))) = 0
	H = h
j:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if bY != 0 {
		goto I
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	b1 = 255
	*(*uint8)(unsafe.Add(a, uint32(b0+d))) = uint8(b1)
	n = H
b:
	a4 = d + 1
	if f != a4 {
		d = a4
		h = n
		u = u + 4
		goto D
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if b2 == 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	Fn16129(m, b3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto c
t:
	ag = l0 + 164
	ah = 0
	q = ah
	J = ae
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	K = 0
	if q < K {
		o = K
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if ba <= q {
		o = K
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+q<<2)))
	o = bc
k:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	L = base.I32_extend16_s(aj)
	if aj&17 != 0 {
		v = 0
		goto l
	}
	if L&2 != 0 {
		v = o + 6
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	v = bd
l:
	be = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if L < 0 {
		goto K
	}
	j = L >> 5
L:
	if j == 0 {
		r = J
		goto d
	}
	m.StepsLeft = b - 1
	ak = Fn16096(m, e, v, j, 1)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = base.B2i32(j <= ak)
	if l3&8 == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if j <= bh {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = j
m:
	if j <= ak {
		goto M
	}
	w = 1
N:
	if base.B2i32(l3&4 == 0)|bg&base.B2i32(l3&2 == ah) != 0 {
		r = w
		goto d
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	m.StepsLeft = b - 1
	Fn15584(m, x, x, c+8, v, j, -1, c+12)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am == 15 {
		goto O
	}
	an = 0
P:
	if am <= 0 {
		goto Q
	}
	y = an
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = y + bi
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if y <= bj {
		r = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = y
	r = w
d:
	ao = q + 1
	if f != ao {
		q = ao
		J = r
		goto J
	}
	if r&255 != 0 {
		goto v
	}
	goto u
K:
	j = be
	goto L
M:
	w = J
	goto N
O:
	an = al
	goto P
Q:
	y = al
	goto R
x:
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto c
f:
	N = 0
	if l3&4 == N {
		O = N
		z = f
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	O = N
	z = bn + f*5
	goto g
w:
	aq = l0 + 192
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aq
	ar = O
	A = aq
	goto y
z:
	as = A + f<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = as
	at = as + f
	au = at + f
	av = au + f
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = av + f
	t = av
	B = au
	C = at
	goto C
A:
	aw = A + f<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = aw + f
	s = aw
	goto B
E:
	g = bu
	goto F
G:
	if l3&8 == 0 {
		goto n
	}
	if S != 0 {
		goto S
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(d+C))) = uint8(aF)
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aG = aF
	aH = bz
T:
	*(*uint8)(unsafe.Add(a, uint32(aH+d))) = uint8(aG)
n:
	if ax == 0 {
		l = h
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	X = bA + h
	m.StepsLeft = b - 1
	Fn15584(m, X, bB-h, c+8, i, g, -1, c+12)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = 0
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bE <= aJ {
		goto U
	}
	k = aJ
V:
	*(*int32)(unsafe.Add(a, uint32(bC+u))) = k
	aK = k + h
	if k == 0 {
		goto W
	}
	if S != 0 {
		goto X
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(aQ)
	aR = aQ
Y:
	aS = aR
	aT = B
Z:
	*(*uint8)(unsafe.Add(a, uint32(aT+d))) = uint8(aS)
	l = aK
o:
	if af == 0 {
		n = l
		goto b
	}
	if R == 0 {
		goto e
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if base.B2i32(g == 1)|base.B2i32(D&64512 != 55296) != 0 {
		E = D
		goto p
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	if aU&64512 != 56320 {
		E = D
		goto p
	}
	E = D<<10 + aU - 56613888
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if e != Y {
		goto aa
	}
	aV = 0
ab:
	if aV == 0 {
		goto ac
	}
	aW = Y
ad:
	m.StepsLeft = b - 1
	bL = Fn16072(m, aW, E)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
e:
	if Q == 0 {
		n = l
		goto b
	}
	aX = i + g<<1
	aY = 2
	F = int32(*(*uint16)(unsafe.Add(a, uint32(aX-aY))))
	if base.B2i32(F&64512 != 56320)|base.B2i32(uint32(g) < uint32(aY)) != 0 {
		G = F
		goto q
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(aX-4))))
	if aZ&64512 != 55296 {
		G = F
		goto q
	}
	G = F + aZ<<10 - 56613888
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if aa != e {
		goto ae
	}
	a0 = 0
af:
	if a0 == 0 {
		goto ag
	}
	a1 = aa
ah:
	m.StepsLeft = b - 1
	bQ = Fn16072(m, a1, G)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	n = l
	goto b
S:
	if R != 0 {
		goto ai
	}
aj:
	if Q == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	bx = Fn16130(m, e, i, g, 1)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aD = g - bx
	if 254 <= aD {
		goto ak
	}
	aE = aD
al:
	aG = aE
	aH = C
	goto T
ai:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aB = 254
	if aB <= W {
		goto am
	}
	aC = W
an:
	*(*uint8)(unsafe.Add(a, uint32(bw+d))) = uint8(aC)
	goto aj
am:
	aC = aB
	goto an
ak:
	aE = 254
	goto al
U:
	k = bD
	goto V
W:
	aL = 255
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(aL)
	aR = aL
	goto Y
X:
	if R != 0 {
		goto ao
	}
ap:
	if Q == 0 {
		l = aK
		goto o
	}
	m.StepsLeft = b - 1
	bG = Fn16132(m, e, X, k, 1)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aO = k - bG
	if 254 <= aO {
		goto aq
	}
	aP = aO
ar:
	aS = aP
	aT = t
	goto Z
ao:
	m.StepsLeft = b - 1
	aM = Fn16131(m, e, X, k, 1)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if 254 <= aM {
		goto as
	}
	aN = aM
at:
	*(*uint8)(unsafe.Add(a, uint32(d+B))) = uint8(aN)
	goto ap
as:
	aN = 254
	goto at
aq:
	aP = 254
	goto ar
aa:
	aV = Y
	goto ab
ac:
	m.StepsLeft = b - 1
	bI = Fn16092(m, e, E)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Z = Fn16084(m, e)
	a = m.M
	b = m.StepsLeft
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if Z == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = Z
	aW = Z
	goto ad
ae:
	a0 = aa
	goto af
ag:
	m.StepsLeft = b - 1
	bN = Fn16092(m, e, G)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		n = l
		goto b
	}
	m.StepsLeft = b - 1
	ab = Fn16084(m, e)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if ab == 0 {
		n = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = ab
	a1 = ab
	goto ah
H:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2
	m.StepsLeft = b - 1
	Fn15584(m, bS+h, bT-h, c+8, i, g, -1, c+12)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = 0
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bW <= a3 {
		goto au
	}
	ac = a3
av:
	*(*int32)(unsafe.Add(a, uint32(bU+u))) = ac
	H = ac + h
	goto j
au:
	ac = bV
	goto av
I:
	I = 255
	*(*uint8)(unsafe.Add(a, uint32(d+t))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d+B))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d+C))) = uint8(I)
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*uint8)(unsafe.Add(a, uint32(bZ+d))) = uint8(I)
	n = H
	goto b
}
func Fn16058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, bI, e, aJ, bJ, aK, I, Z, bK, aa, bL, g, l, ab, ac, aL int32
	var bM, bN, bO, bP, ad, n, bQ, bR, aM, ae, bS, bT, bU, o, aN, af int32
	var bV, ag, bW, A, ah, ai, aO, bX, bY, aP, aQ, aR, bZ, b0, aS, b1 int32
	var b2, aT, aU, p, aV, J, b3, aj, K, aW, ak, b4, b5, b6, al, L int32
	var b7, b8, N, am, B, c, f, d, i, b9, O, an, ca, aX, q, cb int32
	var ao, aY, ap, cc, cd, ce, r, aZ, aq, cf, C, cg, h, P, ch, ci int32
	var a0, D, ar, a1, E, Q, cj, ck, a2, a3, a4, a5, cl, as, R, at int32
	var a6, au, cm, cn, a7, a8, a9, co, cp, ba, cq, cr, bb, cs, bc, bd int32
	var av, s, j, t, ct, be, bf, aw, cu, cv, cw, u, bg, ax, cx, ay int32
	var cy, k, az, S, bh, F, v, cz, aA, T, aB, bi, aC, cA, cB, bj int32
	var bk, bl, cC, cD, bm, cE, cF, bn, w, x, bo, U, bp, bq, br, bs int32
	var bt, aD, y, cG, bu, bv, bw, bx, aE, by, cH, cI, cJ, cK, G, cL int32
	var bz, bA, bB, bC, cM, bD, cN, cO, cP, V, bE, bF, aF, H, aG, bG int32
	var W, cQ, cR, cS, cT, cU, cV, cW, aH, z, bH, cX, X, Y int32
	aI = 0
	bI = m.G0
	e = bI - 32
	m.G0 = e
	if l3 == aI {
		goto D
	}
	aV = l0 + 4
	m.StepsLeft = b - 1
	J = Fn16096(m, aV, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if l2 == J {
		X = l2
		Y = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	aj = e + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if l3 != 1 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if K <= 16 {
		goto E
	}
	m.StepsLeft = b - 1
	ak = Fn15493(m, K)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if ak == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	al = ak
	L = K
o:
	if L == 0 {
		goto n
	}
	base.MemoryFill(m, al, int32(0), L)
n:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	N = l0
	am = l1
	B = l2
	c = e
	f = J
	d = l2 - J
	i = J
	b9 = aj
	O = b8
	an = aV
	ca = base.B2i32(l3 == 1)
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ca == 0 {
		goto G
	}
	if O <= 0 {
		goto p
	}
	q = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)+168))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(cb+q))))
	if ao == 255 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(N)+160))
	ap = 0
	if q < ap {
		r = ap
		goto q
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cc <= q {
		r = ap
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+q<<2)))
	r = ce
q:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	aq = base.I32_extend16_s(aZ)
	if aZ&17 != 0 {
		C = 0
		goto r
	}
	if aq&2 != 0 {
		C = r + 6
		goto r
	}
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	C = cf
r:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aq < 0 {
		goto I
	}
	h = aq >> 5
J:
	if ao != 254 {
		D = ao
		goto j
	}
	P = h - 1
	if h < 2 {
		D = P
		goto j
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(C+P<<1))))
	if ch&-1024 != 56320 {
		D = P
		goto j
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(C+h<<1-4))))
	if ci&64512 == 55296 {
		goto K
	}
	a0 = P
L:
	D = a0
j:
	if D < i {
		goto M
	}
	ar = i
N:
	a1 = h - ar
	if d < a1 {
		goto i
	}
	E = a1
	Q = ar
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = ck + E
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a3 <= a2 {
		goto P
	}
	a4 = 0
Q:
	a5 = cj + (a2 - a4)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cl != 0 {
		goto e
	}
	as = f - Q
	R = am + as<<1
	at = R
	a6 = h + 1
	au = C
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if cm != cn {
		goto e
	}
	a7 = 2
	a8 = 1
	a9 = a6 - a8
	if a8 < a9 {
		at = at + a7
		a6 = a9
		au = au + a7
		goto R
	}
	if as <= 0 {
		goto s
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(R-2))))
	if co&64512 != 55296 {
		goto s
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if cp&64512 == 56320 {
		goto e
	}
s:
	if B-as <= h {
		goto t
	}
	ba = R + h<<1
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(ba-2))))
	if cq&64512 != 55296 {
		goto t
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if cr&64512 == 56320 {
		goto e
	}
t:
	if E == d {
		z = B
		goto b
	}
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(bb)
	cs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cs + bb
e:
	if Q == 0 {
		goto i
	}
	bc = 1
	if E != d {
		E = E + bc
		Q = Q - bc
		goto O
	}
i:
	bd = q + 1
	if bd != O {
		q = bd
		goto H
	}
p:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 0 {
		goto S
	}
	bt = 1
T:
	if bt != 0 {
		goto U
	}
	aD = am + f<<1
	if bs != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	y = Fn16096(m, an, aD, d, 1)
	a = m.M
	b = m.StepsLeft
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if y != 0 {
		goto W
	}
	bu = 0
X:
	if bu == 0 {
		goto Y
	}
	bv = y
	bw = d - y
	bx = y
Z:
	f = bv + f
	d = bw
	i = bx
	goto h
d:
	m.G0 = Y + 32
	m.StepsLeft = b
	return X
D:
	aJ = l0 + 4
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	I = l2
	Z = aI
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	aa = Fn16096(m, bK, l1+Z<<1, I, 0)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if aa != I {
		goto ab
	}
ac:
	p = l2
c:
	X = p
	Y = e
	goto d
a:
	m.StepsLeft = b
	return 0
ab:
	g = Z + aa
	l = l1 + g<<1
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	ac = I - aa
	if base.B2i32(ab&64512 != 55296)|base.B2i32(ac < 2) != 0 {
		goto u
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l)+2)))
	if aL&64512 != 56320 {
		goto u
	}
	m.StepsLeft = b - 1
	bM = Fn16092(m, aJ, ab<<10+aL-56613888)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		p = g
		goto c
	}
	ad = -2
ad:
	if 0 < aK {
		goto ae
	}
af:
	aU = ad + ac
	if aU != 0 {
		I = aU
		Z = g - ad
		goto aa
	}
	goto ac
u:
	m.StepsLeft = b - 1
	bO = Fn16092(m, aJ, ab)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		p = g
		goto c
	}
	ad = -1
	goto ad
ae:
	n = 0
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+n))))
	if bR == 255 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ae = 0
	if n < ae {
		o = ae
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if bS <= n {
		o = ae
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+n<<2)))
	o = bU
v:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	af = base.I32_extend16_s(aN)
	if aN&17 != 0 {
		ag = 0
		goto w
	}
	if af&2 != 0 {
		ag = o + 6
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ag = bV
w:
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if af < 0 {
		goto ah
	}
	A = af >> 5
ai:
	if ac < A {
		goto f
	}
	ah = ag
	ai = l
	aO = A + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if bX != bY {
		goto f
	}
	aP = 2
	aQ = 1
	aR = aO - aQ
	if aQ < aR {
		ah = ah + aP
		ai = ai + aP
		aO = aR
		goto aj
	}
	if g <= 0 {
		goto x
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(l-2))))
	if bZ&64512 != 55296 {
		goto x
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if b0&64512 == 56320 {
		goto f
	}
x:
	if l2-g <= A {
		p = g
		goto c
	}
	aS = l + A<<1
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(aS-2))))
	if b1&64512 != 55296 {
		p = g
		goto c
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if b2&64512 != 56320 {
		p = g
		goto c
	}
f:
	aT = n + 1
	if aT != aK {
		n = aT
		goto ag
	}
	goto af
ah:
	A = bW
	goto ai
E:
	aW = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aW
	al = aj
	L = aW
	goto o
F:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = b5
	L = b6
	goto o
ak:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH == b9 {
		X = z
		Y = c
		goto d
	}
	m.StepsLeft = b - 1
	Fn15495(m, bH)
	a = m.M
	b = m.StepsLeft
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	X = z
	Y = c
	goto d
b:
	goto ak
k:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = bF
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = aF + 1
	if bE <= H {
		goto am
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aF+V+1))))
	if cT == 0 {
		aF = H
		goto al
	}
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(H+V))) = uint8(cU)
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cW - 1
	aH = H - cV
an:
	f = aH + f
	d = d - aH
	i = 0
	goto h
V:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if base.B2i32(aE&64512 != 55296)|base.B2i32(d < 2) != 0 {
		goto y
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+2)))
	if by&64512 != 56320 {
		goto y
	}
	m.StepsLeft = b - 1
	cH = Fn16092(m, an, aE<<10+by-56613888)
	a = m.M
	b = m.StepsLeft
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH == 0 {
		goto k
	}
	G = 2
ao:
	if d == G {
		z = B
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = cL + G
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bA <= bz {
		goto ap
	}
	bB = 0
aq:
	bC = bz - bB
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = bC + cM
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if cN != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	f = G + f
	d = d - G
	i = 0
	goto h
z:
	if bp|U == 0 {
		goto p
	}
	bq = 0
	br = d - U
	if br == bq {
		z = B
		goto b
	}
	bv = U
	bw = br
	bx = bq
	goto Z
at:
	av = 0
	s = av
	j = av
	t = av
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(N)+168))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ct+t))))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+160))
	aw = 0
	if t < aw {
		u = aw
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if cu <= t {
		u = aw
		goto A
	}
	cv = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+t<<2)))
	u = cw
A:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	ax = base.I32_extend16_s(bg)
	if bg&17 != 0 {
		ay = 0
		goto B
	}
	if ax&2 != 0 {
		ay = u + 6
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ay = cx
B:
	cy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ax < 0 {
		goto av
	}
	k = ax >> 5
aw:
	if k == 0 {
		w = s
		x = j
		goto g
	}
	if 253 < uint32(be) {
		goto ax
	}
	az = be
ay:
	if az < i {
		goto az
	}
	S = i
aA:
	bh = k - S
	if base.B2i32(d < bh)|base.B2i32(S < j) != 0 {
		w = s
		x = j
		goto g
	}
	F = bh
	v = S
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = base.B2i32(j < v)
	if base.B2i32(cz == 0)&base.B2i32(F <= s) != 0 {
		goto l
	}
	aA = f - v
	T = am + aA<<1
	aB = T
	bi = k + 1
	aC = ay
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if cA != cB {
		goto l
	}
	bj = 2
	bk = 1
	bl = bi - bk
	if bk < bl {
		aB = aB + bj
		bi = bl
		aC = aC + bj
		goto aC
	}
	if aA <= 0 {
		goto C
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(T-2))))
	if cC&64512 != 55296 {
		goto C
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if cD&64512 == 56320 {
		goto l
	}
C:
	if B-aA <= k {
		goto m
	}
	bm = T + k<<1
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(bm-2))))
	if cE&64512 != 55296 {
		goto m
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if cF&64512 != 56320 {
		goto m
	}
l:
	if d <= F {
		w = s
		x = j
		goto g
	}
	bn = 1
	if j < v {
		F = F + bn
		v = v - bn
		goto aB
	}
	w = s
	x = j
g:
	bo = t + 1
	if bo != O {
		s = w
		j = x
		t = bo
		goto au
	}
	U = w
	bp = base.B2i32(x != 0)
	goto z
G:
	if 0 < O {
		goto at
	}
	aX = 0
	U = aX
	bp = aX
	goto z
I:
	h = cg
	goto J
K:
	a0 = h - 2
	goto L
M:
	ar = D
	goto N
P:
	a4 = a3
	goto Q
av:
	k = cy
	goto aw
ax:
	az = k
	goto ay
az:
	S = az
	goto aA
aD:
	w = F
	x = v
	goto g
m:
	goto aD
S:
	bt = i
	goto T
U:
	if bs != 0 {
		goto k
	}
	z = f
	goto b
W:
	bu = base.B2i32(y != d)
	goto X
Y:
	z = y + f
	goto b
y:
	m.StepsLeft = b - 1
	cJ = Fn16092(m, an, aE)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto k
	}
	G = 1
	goto ao
ap:
	bB = bA
	goto aq
ar:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cP - 1
	goto as
am:
	aG = -1
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 1
	W = aG + bG
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aG+V+bG))))
	if cQ == 0 {
		aG = W
		goto aE
	}
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(W+V))) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cS - 1
	aH = bE - bF + W
	goto an
}
func Fn16059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bG, c, aB, bH, aC, aD, bI, e, bJ, P, aE, aF, Q, aG, bK, bL int32
	var bM, bN, aH, j, bO, bP, aI, R, bQ, bR, bS, k, aJ, S, bT, T int32
	var bU, w, aK, U, V, W, X, aL, bV, bW, aM, aN, aO, bX, bY, bZ int32
	var b0, aP, aQ, l, D, Y, b1, Z, E, aR, aa, b2, b3, b4, ab, F int32
	var b5, b6, x, b7, aS, aT, d, f, aU, n, ac, aV, ad, b8, b9, ca int32
	var o, aW, ae, cb, y, cc, h, aX, cd, ce, aY, af, ag, ah, aZ, ai int32
	var p, a0, cf, a1, a2, a3, a4, cg, aj, G, ak, a5, al, ch, ci, a6 int32
	var a7, a8, cj, ck, a9, cl, cm, ba, cn, bb, bc, am, g, q, r, bd int32
	var be, an, co, cp, cq, s, bf, ao, cr, ap, cs, i, aq, H, bg, z int32
	var t, ct, ar, I, as, bh, at, cu, cv, bi, bj, bk, cw, cx, bl, cy int32
	var cz, bm, u, v, bn, au, bo, bp, bq, br, bs, A, cA, bt, bu, bv int32
	var av, bw, cB, cC, cD, cE, J, cF, bx, by, bz, bA, cG, bB, cH, cI int32
	var cJ, K, bC, bD, aw, B, ax, bE, L, cK, cL, cM, cN, cO, cP, cQ int32
	var bF, C, cR, ay, az, aA, cS, N, O int32
	bG = m.G0
	c = bG - 32
	m.G0 = c
	if l3 == 0 {
		goto E
	}
	D = l0 + 4
	m.StepsLeft = b - 1
	Y = Fn16130(m, D, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if Y == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	Z = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if l3 != 1 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if E <= 16 {
		goto G
	}
	m.StepsLeft = b - 1
	aa = Fn15493(m, E)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if aa == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	ab = aa
	F = E
n:
	if F == 0 {
		goto m
	}
	base.MemoryFill(m, ab, int32(0), F)
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	x = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if b7 != 0 {
		goto I
	}
	aS = 0
J:
	aT = b5 + aS
	d = Y
	f = l2 - Y
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(l3 == 1) == 0 {
		goto K
	}
	if x <= 0 {
		goto o
	}
	n = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+aT))))
	if ac == 255 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ad = 0
	if n < ad {
		o = ad
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if b8 <= n {
		o = ad
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(b9+n<<2)))
	o = ca
p:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	ae = base.I32_extend16_s(aW)
	if aW&17 != 0 {
		y = 0
		goto q
	}
	if ae&2 != 0 {
		y = o + 6
		goto q
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = cb
q:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ae < 0 {
		goto M
	}
	h = ae >> 5
N:
	if ac == 254 {
		goto O
	}
	ag = ac
P:
	if ag < f {
		goto Q
	}
	ah = f
R:
	aZ = h - ah
	if d < aZ {
		goto i
	}
	ai = ah
	p = aZ
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a1 = cf + p
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a2 <= a1 {
		goto T
	}
	a3 = 0
U:
	a4 = a0 + (a1 - a3)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cg != 0 {
		goto e
	}
	aj = d - p
	G = l1 + aj<<1
	ak = G
	a5 = h + 1
	al = y
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if ch != ci {
		goto e
	}
	a6 = 2
	a7 = 1
	a8 = a5 - a7
	if a7 < a8 {
		ak = ak + a6
		a5 = a8
		al = al + a6
		goto V
	}
	if aj <= 0 {
		goto r
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(G-2))))
	if cj&64512 != 55296 {
		goto r
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if ck&64512 == 56320 {
		goto e
	}
r:
	if l2-aj <= h {
		goto s
	}
	a9 = G + h<<1
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(a9-2))))
	if cl&64512 != 55296 {
		goto s
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if cm&64512 == 56320 {
		goto e
	}
s:
	if d == p {
		goto W
	}
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(ba)
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cn + ba
e:
	if ai == 0 {
		goto i
	}
	bb = 1
	if d != p {
		ai = ai - bb
		p = p + bb
		goto S
	}
i:
	bc = n + 1
	if bc != x {
		n = bc
		goto L
	}
o:
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bs = 0
	if base.B2i32(f == bs)&base.B2i32(l2 != d) == bs {
		goto X
	}
	if br == 0 {
		goto Y
	}
	bu = l1 + d<<1
	bv = 2
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bu-bv))))
	if base.B2i32(av&64512 != 56320)|base.B2i32(d < bv) != 0 {
		goto t
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bu-4))))
	if bw&64512 != 55296 {
		goto t
	}
	m.StepsLeft = b - 1
	cB = Fn16092(m, D, av+bw<<10-56613888)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto j
	}
	J = 2
Z:
	if d == J {
		goto aa
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = cF + J
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if by <= bx {
		goto ab
	}
	bz = 0
ac:
	bA = bx - bz
	cG = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = bA + cG
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if cH != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bA
	d = d - J
	f = 0
	goto d
f:
	m.G0 = O + 32
	m.StepsLeft = b
	return N
E:
	aB = l0 + 4
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aC = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aD = l2
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	e = Fn16130(m, bI, l1, aD, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if e != 0 {
		goto ag
	}
ah:
	l = 0
b:
	N = l
	O = c
	goto f
a:
	m.StepsLeft = b
	return 0
ag:
	P = l1 + e<<1
	aE = 2
	aF = P - aE
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if base.B2i32(Q&64512 != 56320)|base.B2i32(e < aE) != 0 {
		goto u
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(P-4))))
	if aG&64512 != 55296 {
		goto u
	}
	m.StepsLeft = b - 1
	bK = Fn16092(m, aB, Q+aG<<10-56613888)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK != 0 {
		l = e
		goto b
	}
	aH = -2
ai:
	if 0 < aC {
		goto aj
	}
ak:
	aQ = e + aH
	if aQ != 0 {
		aD = aQ
		goto af
	}
	goto ah
u:
	m.StepsLeft = b - 1
	bM = Fn16092(m, aB, Q)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		l = e
		goto b
	}
	aH = -1
	goto ai
aj:
	j = 0
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO+j))))
	if bP == 255 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	R = 0
	if j < R {
		k = R
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if bQ <= j {
		k = R
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+j<<2)))
	k = bS
v:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	S = base.I32_extend16_s(aJ)
	if aJ&17 != 0 {
		T = 0
		goto w
	}
	if S&2 != 0 {
		T = k + 6
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	T = bT
w:
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if S < 0 {
		goto am
	}
	w = S >> 5
an:
	if e < w {
		goto g
	}
	aK = 1
	U = e - w
	V = l1 + U<<(uint(aK)%32)
	W = T
	X = V
	aL = w + aK
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if bV != bW {
		goto g
	}
	aM = 2
	aN = 1
	aO = aL - aN
	if aN < aO {
		W = W + aM
		X = X + aM
		aL = aO
		goto ao
	}
	if U <= 0 {
		goto x
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(V-2))))
	if bX&64512 != 55296 {
		goto x
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if bY&64512 == 56320 {
		goto g
	}
x:
	if l2-U <= w {
		l = e
		goto b
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if bZ&64512 != 55296 {
		l = e
		goto b
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if b0&64512 != 56320 {
		l = e
		goto b
	}
g:
	aP = j + 1
	if aP != aC {
		j = aP
		goto al
	}
	goto ak
am:
	w = bU
	goto an
F:
	N = 0
	O = c
	goto f
G:
	aR = 16
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aR
	ab = Z
	F = aR
	goto n
H:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = b3
	F = b4
	goto n
I:
	aS = x
	goto J
y:
	if aA == Z {
		N = ay
		O = az
		goto f
	}
	m.StepsLeft = b - 1
	Fn15495(m, aA)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	N = ay
	O = az
	goto f
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = C
	az = c
	aA = cR
	goto y
c:
	goto ap
z:
	if bo|au == 0 {
		goto o
	}
	bp = 0
	bq = d - au
	if bq != 0 {
		d = bq
		f = bp
		goto d
	}
	C = bp
	goto c
aq:
	am = 0
	g = am
	q = am
	r = am
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r+aT))))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	an = 0
	if r < an {
		s = an
		goto A
	}
	co = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if co <= r {
		s = an
		goto A
	}
	cp = *(*int32)(unsafe.Add(a, uint32(be)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+r<<2)))
	s = cq
A:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	ao = base.I32_extend16_s(bf)
	if bf&17 != 0 {
		ap = 0
		goto B
	}
	if ao&2 != 0 {
		ap = s + 6
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ap = cr
B:
	cs = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ao < 0 {
		goto as
	}
	i = ao >> 5
at:
	if i == 0 {
		u = g
		v = q
		goto h
	}
	if 253 < uint32(bd) {
		goto au
	}
	aq = bd
av:
	if aq < f {
		goto aw
	}
	H = f
ax:
	bg = i - H
	if base.B2i32(d < bg)|base.B2i32(H < g) != 0 {
		u = g
		v = q
		goto h
	}
	z = H
	t = bg
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = base.B2i32(g < z)
	if base.B2i32(ct == 0)&base.B2i32(t <= q) != 0 {
		goto k
	}
	ar = d - t
	I = l1 + ar<<1
	as = I
	bh = i + 1
	at = ap
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if cu != cv {
		goto k
	}
	bi = 2
	bj = 1
	bk = bh - bj
	if bj < bk {
		as = as + bi
		bh = bk
		at = at + bi
		goto az
	}
	if ar <= 0 {
		goto C
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(I-2))))
	if cw&64512 != 55296 {
		goto C
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if cx&64512 == 56320 {
		goto k
	}
C:
	if l2-ar <= i {
		goto l
	}
	bl = I + i<<1
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(bl-2))))
	if cy&64512 != 55296 {
		goto l
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if cz&64512 != 56320 {
		goto l
	}
k:
	if d <= t {
		u = g
		v = q
		goto h
	}
	bm = 1
	if g < z {
		z = z - bm
		t = t + bm
		goto ay
	}
	u = g
	v = q
h:
	bn = r + 1
	if bn != x {
		g = u
		q = v
		r = bn
		goto ar
	}
	au = v
	bo = base.B2i32(u != 0)
	goto z
K:
	if 0 < x {
		goto aq
	}
	aU = 0
	au = aU
	bo = aU
	goto z
M:
	h = cc
	goto N
O:
	aX = -1
	if h == 1 {
		af = aX
		goto D
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cd&-1024 != 55296 {
		af = aX
		goto D
	}
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if ce&64512 == 56320 {
		goto aA
	}
	aY = -1
aB:
	af = aY
D:
	ag = af + h
	goto P
aA:
	aY = -2
	goto aB
Q:
	ah = ag
	goto R
T:
	a3 = a2
	goto U
W:
	ay = 0
	az = c
	aA = a0
	goto y
as:
	i = cs
	goto at
au:
	aq = i
	goto av
aw:
	H = aq
	goto ax
aC:
	u = z
	v = t
	goto h
l:
	goto aC
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = bD
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = aw + 1
	if bC <= B {
		goto aE
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aw+K+1))))
	if cN == 0 {
		aw = B
		goto aD
	}
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(B+K))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cQ - 1
	bF = B - cP
aF:
	d = d - bF
	f = 0
	goto d
X:
	if br != 0 {
		goto j
	}
	C = d
	goto c
Y:
	m.StepsLeft = b - 1
	A = Fn16130(m, D, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if A == 0 {
		C = A
		goto c
	}
	bt = d - A
	if bt != 0 {
		d = A
		f = bt
		goto d
	}
	C = A
	goto c
t:
	m.StepsLeft = b - 1
	cD = Fn16092(m, D, av)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		goto j
	}
	J = 1
	goto Z
aa:
	C = 0
	goto c
ab:
	bz = by
	goto ac
ad:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cJ - 1
	goto ae
aE:
	ax = -1
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 1
	L = ax + bE
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ax+K+bE))))
	if cK == 0 {
		ax = L
		goto aG
	}
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(L+K))) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cM - 1
	bF = bC - bD + L
	goto aF
}
func Fn16060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, bO, f, bP, bQ, ai, bR, aK, I, aj, bS, ak, bT, J, aL, al int32
	var am, bU, bV, bW, an, K, L, bX, ao, ap, aM, bY, bZ, N, aN, aO int32
	var aP, aq, aQ, O, b0, ar, P, aR, as, b1, b2, b3, Q, at, b4, b5 int32
	var aS, b6, aT, s, j, t, R, c, o, g, d, k, p, y, z, aU int32
	var h, S, b7, A, au, e, b8, av, T, l, aV, aW, b9, aw, u, aX int32
	var aY, ca, aZ, a0, cb, U, i, V, ax, a1, B, C, cc, cd, ce, a2 int32
	var a3, a4, a5, cf, ay, a6, az, cg, ch, W, a7, a8, ci, a9, ba, bb int32
	var cj, aA, X, v, n, Y, D, bc, aB, Z, bd, q, E, ck, aC, be int32
	var aD, cl, cm, aa, bf, bg, ab, ac, bh, aE, aF, bi, bj, ad, bk, bl int32
	var bm, bn, bo, bp, w, cn, bq, F, co, cp, br, bs, bt, bu, cq, bv int32
	var cr, cs, ct, ae, bw, bx, aG, G, aH, by, af, cu, cv, cw, cx, cy int32
	var cz, cA, aI, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, x, r, H, bN, cB, ag, ah int32
	aJ = 0
	bO = m.G0
	f = bO - 32
	m.G0 = f
	if l3 == aJ {
		goto t
	}
	aQ = l0 + 4
	m.StepsLeft = b - 1
	O = Fn16131(m, aQ, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if l2 == O {
		ag = l2
		ah = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	ar = f + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if l3 != 1 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if P <= 16 {
		goto u
	}
	m.StepsLeft = b - 1
	as = Fn15493(m, P)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	if as == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	Q = P
	at = as
k:
	if Q == 0 {
		goto j
	}
	base.MemoryFill(m, at, int32(0), Q)
j:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if b6 != 0 {
		goto w
	}
	aT = 0
x:
	s = l0
	j = l1
	t = l2
	R = l3
	c = f
	o = O
	g = O
	d = l2 - O
	k = ar
	p = aS
	y = aQ
	z = b4 + aT
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if R != 1 {
		goto y
	}
	if p <= 0 {
		goto m
	}
	h = aU
	S = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+164))
	A = *(*int32)(unsafe.Add(a, uint32(b7+S<<2)))
	if A != 0 {
		goto A
	}
	ba = h
B:
	bb = S + 1
	if bb != p {
		h = ba
		S = bb
		goto z
	}
m:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 0 {
		goto C
	}
	bo = 1
D:
	if bo != 0 {
		goto E
	}
	bp = j + g
	if bn == 0 {
		goto F
	}
	m.StepsLeft = b - 1
	F = Fn16061(m, y, bp, d)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	if F <= 0 {
		goto n
	}
	if d == F {
		x = t
		r = c
		H = k
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = cp + F
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bs <= br {
		goto G
	}
	bt = 0
H:
	bu = br - bt
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = bu + cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if cr != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bu
	bz = F
	bA = d - F
K:
	bB = s
	bC = j
	bD = t
	bE = R
	bF = c
	bG = 0
	bH = bA
	bI = bz
	bJ = k
	bK = p
	bL = y
	bM = z
L:
	s = bB
	j = bC
	t = bD
	R = bE
	c = bF
	o = bG
	g = g + bI
	d = bH
	k = bJ
	p = bK
	y = bL
	z = bM
	goto l
d:
	m.G0 = ah + 32
	m.StepsLeft = b
	return ag
t:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if bR != 0 {
		goto M
	}
	aK = 0
N:
	I = l2
	aj = aJ
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	ak = Fn16131(m, bS, l1+aj, I, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	if ak != I {
		goto P
	}
Q:
	aq = l2
o:
	ag = aq
	ah = f
	goto d
M:
	aK = ai << 1
	goto N
b:
	m.StepsLeft = b
	return 0
P:
	J = ak + aj
	aL = l1 + J
	al = I - ak
	m.StepsLeft = b - 1
	am = Fn16061(m, l0+4, aL, al)
	a = m.M
	b = m.StepsLeft
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	if 0 < am {
		goto R
	}
	if 0 < ai {
		goto S
	}
T:
	aP = al + am
	if aP != 0 {
		I = aP
		aj = J - am
		goto O
	}
	goto Q
R:
	aq = J
	goto o
S:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	an = bW
	K = 0
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(bV+K<<2)))
	if base.B2i32(L == 0)|base.B2i32(al < L) != 0 {
		goto f
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(K+(bP+aK)))))
	if bX == 255 {
		goto f
	}
	ao = aL
	ap = an
	aM = L + 1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bY != bZ {
		goto f
	}
	N = 1
	aN = aM - N
	if N < aN {
		ao = ao + N
		ap = ap + N
		aM = aN
		goto V
	}
	aq = J
	goto o
f:
	aO = K + 1
	if aO != ai {
		an = an + L
		K = aO
		goto U
	}
	goto T
u:
	aR = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aR
	Q = aR
	at = ar
	goto k
v:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = b3
	at = b2
	goto k
w:
	aT = aS << 1
	goto x
W:
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if bN == H {
		ag = x
		ah = r
		goto d
	}
	m.StepsLeft = b - 1
	Fn15495(m, bN)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	ag = x
	ah = r
	goto d
c:
	goto W
p:
	if bj != 0 {
		goto X
	}
	bk = 1
Y:
	if bk == 0 {
		goto m
	}
	bl = 0
	bm = d - ad
	if bm == bl {
		x = t
		r = c
		H = k
		goto c
	}
	bB = s
	bC = j
	bD = t
	bE = R
	bF = c
	bG = bl
	bH = bm
	bI = ad
	bJ = k
	bK = p
	bL = y
	bM = z
	goto L
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(s)+164))
	aA = 0
	X = aU
	v = aA
	n = aA
	Y = aA
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(cj+Y<<2)))
	if D != 0 {
		goto ab
	}
	bh = X
	aE = v
	aF = n
ac:
	bi = Y + 1
	if bi != p {
		X = bh
		v = aE
		n = aF
		Y = bi
		goto aa
	}
	bj = base.B2i32(aF == 0)
	ad = aE
	goto p
y:
	if 0 < p {
		goto Z
	}
	bj = 1
	ad = 0
	goto p
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(S+z))))
	if au == 255 {
		goto g
	}
	if au != 254 {
		V = au
		goto q
	}
	e = A - 1
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(h+e))))
	if -65 < b8 {
		V = e
		goto q
	}
	if e <= 0 {
		i = e
		goto a
	}
	av = int32(*(*int8)(unsafe.Add(a, uint32(h+e))))
	if -65 < av {
		i = e
		goto a
	}
	T = e - 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h+T))))
	if uint32((l+62)&255) <= 50 {
		goto ad
	}
	if base.B2i32(T <= 0)|base.B2i32(-65 < base.I32_extend8_s(l)) != 0 {
		i = e
		goto a
	}
	aw = e - 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+aw))))
	if uint32((u+32)&255) <= 20 {
		goto ae
	}
	if base.B2i32(aw <= 0)|base.B2i32(-65 < base.I32_extend8_s(u)) != 0 {
		i = e
		goto a
	}
	aX = e - 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h+aX))))
	if 4 < uint32((aY+16)&255) {
		i = e
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4))+uint32(_consts[79]))))
	if int32(uint32(ca)>>(uint(aY&7)%32))&1 != 0 {
		U = aX
		goto e
	}
	i = e
a:
	V = i
q:
	if V < o {
		goto af
	}
	ax = o
ag:
	a1 = A - ax
	if d < a1 {
		goto g
	}
	B = ax
	C = a1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(j+(g-B)))))
	if cc < -64 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = ce + C
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a3 <= a2 {
		goto ai
	}
	a4 = 0
aj:
	a5 = cd + (a2 - a4)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cf != 0 {
		goto h
	}
	ay = j + g - B
	a6 = A + 1
	az = h
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cg != ch {
		goto h
	}
	W = 1
	a7 = a6 - W
	if W < a7 {
		ay = ay + W
		a6 = a7
		az = az + W
		goto ak
	}
	if d == C {
		x = t
		r = c
		H = k
		goto c
	}
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a8)
	ci = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ci + a8
h:
	if B == 0 {
		goto g
	}
	a9 = 1
	if d != C {
		B = B - a9
		C = C + a9
		goto ah
	}
g:
	ba = h + A
	goto B
e:
	i = U
	goto a
ad:
	if uint32(l) < 224 {
		U = T
		goto e
	}
	if uint32(l) <= 239 {
		goto al
	}
	aV = int32(uint32(av&240)>>4) + 11519472
	aW = l & 7
am:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if int32(uint32(b9)>>(uint(aW)%32))&1 != 0 {
		U = T
		goto e
	}
	i = e
	goto a
al:
	aV = l&15 + 8957455
	aW = int32(uint32(av&224) >> 5)
	goto am
r:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if int32(uint32(cb)>>(uint(a0)%32))&1 == 0 {
		i = e
		goto a
	}
	U = aw
	goto e
an:
	aZ = int32(uint32(l)>>4) + 11519472
	a0 = u & 7
	goto r
ae:
	if 239 < uint32(u) {
		goto an
	}
	aZ = u&15 + 8957455
	a0 = int32(uint32(l) >> 5)
	goto r
af:
	ax = V
	goto ag
ai:
	a4 = a3
	goto aj
ab:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(Y+z))))
	if 253 < uint32(bc) {
		goto ao
	}
	aB = bc
ap:
	if aB < o {
		goto aq
	}
	Z = o
ar:
	bd = D - Z
	if base.B2i32(d < bd)|base.B2i32(Z < n) != 0 {
		ab = v
		ac = n
		goto i
	}
	q = Z
	E = bd
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(j+(g-q)))))
	if base.B2i32(q <= n)&base.B2i32(E <= v)|base.B2i32(ck < -64) != 0 {
		goto s
	}
	aC = j + g - q
	be = D + 1
	aD = X
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cl != cm {
		goto s
	}
	aa = 1
	bf = be - aa
	if aa < bf {
		aC = aC + aa
		be = bf
		aD = aD + aa
		goto at
	}
	ab = E
	ac = q
i:
	bh = X + D
	aE = ab
	aF = ac
	goto ac
ao:
	aB = D
	goto ap
aq:
	Z = aB
	goto ar
au:
	ab = v
	ac = n
	goto i
s:
	if d <= E {
		ab = v
		ac = n
		goto i
	}
	bg = 1
	if n < q {
		q = q - bg
		E = E + bg
		goto as
	}
	goto au
X:
	bk = ad
	goto Y
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = bx
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = aG + 1
	if bw <= G {
		goto aw
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aG+ae+1))))
	if cx == 0 {
		aG = G
		goto av
	}
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(G+ae))) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cA - 1
	aI = G - cz
ax:
	bz = aI
	bA = d - aI
	goto K
C:
	bo = o
	goto D
E:
	if bn != 0 {
		goto n
	}
	x = g
	r = c
	H = k
	goto c
F:
	m.StepsLeft = b - 1
	w = Fn16131(m, y, bp, d, 1)
	a = m.M
	b = m.StepsLeft
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if w != 0 {
		goto ay
	}
	bq = 0
az:
	if bq == 0 {
		goto aA
	}
	o = w
	g = w + g
	d = d - w
	goto l
ay:
	bq = base.B2i32(w != d)
	goto az
aA:
	x = w + g
	r = c
	H = k
	goto c
G:
	bt = bs
	goto H
I:
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ct - 1
	goto J
aw:
	aH = -1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 1
	af = aH + by
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aH+ae+by))))
	if cu == 0 {
		aH = af
		goto aB
	}
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(af+ae))) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cw - 1
	aI = bw - bx + af
	goto ax
}
func Fn16062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cp, e, aq, cq, A, aX, cr, cs, ar, ct, aY, aZ, cu, i, cv, a0 int32
	var a1, t, cw, cx, u, P, Q, f, a2, a3, a4, cy, a5, R, p, a6 int32
	var cz, B, a7, a8, a9, ba, cA, bb, bc, cB, bd, be, S, bf, as, C int32
	var cC, bg, cD, cE, at, bh, cF, cG, au, T, D, cH, av, aw, bi, cI int32
	var cJ, U, bj, bk, bl, E, bm, ax, cK, ay, V, bn, az, cL, cM, cN int32
	var W, aA, cO, cP, bo, cQ, bp, aB, j, cR, d, c, k, X, v, aC int32
	var bq, cS, br, l, Y, cT, n, aD, Z, F, bs, bt, cU, cV, bu, bv int32
	var cW, bw, cX, cY, bx, g, aE, aF, by, q, aG, cZ, bz, c0, bA, bB int32
	var bC, bD, c1, aH, aI, bE, c2, c3, aa, bF, bG, c4, bH, bI, bJ, c5 int32
	var aJ, ab, w, ac, o, G, bK, aK, ad, bL, r, H, c6, aL, aM, bM int32
	var c7, c8, ae, bN, bO, af, ag, bP, aN, aO, bQ, bR, aP, bS, bT, bU int32
	var bV, bW, I, c9, bX, bY, bZ, x, da, db, y, ah, ai, h, b0, b1 int32
	var b2, dc, b3, aj, s, b4, dd, J, b5, b6, b7, b8, de, b9, ca, df int32
	var cb, cc, ak, cd, aQ, K, dg, ce, dh, di, aR, al, dj, cf, cg, ch int32
	var ci, dk, cj, dl, dm, dn, am, ck, cl, aS, L, aT, cm, an, do, dp int32
	var dq, dr, ds, dt, du, cn, N, z, O, dv, aU, aV, aW, co, dw, ao int32
	var ap int32
	cp = m.G0
	e = cp - 48
	m.G0 = e
	if l3 == 0 {
		goto A
	}
	bm = l0 + 4
	m.StepsLeft = b - 1
	ax = Fn16132(m, bm, l1, l2, 1)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	if ax == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	ay = e + 28
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	if l3 != 1 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if V <= 16 {
		goto C
	}
	m.StepsLeft = b - 1
	az = Fn15493(m, V)
	a = m.M
	b = m.StepsLeft
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	if az == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = az
	W = V
	aA = az
s:
	if W == 0 {
		goto r
	}
	base.MemoryFill(m, aA, int32(0), W)
r:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bo = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if cQ != 0 {
		goto E
	}
	bp = 0
F:
	aB = l0
	j = l1
	cR = l2
	d = ax
	c = e
	k = l2 - ax
	X = bo
	v = ay
	aC = bm
	bq = cO + bp
	cS = base.B2i32(l3 == 1)
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(aB)+172))
	if cS == 0 {
		goto G
	}
	if X <= 0 {
		goto t
	}
	l = br
	Y = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aB)+164))
	n = *(*int32)(unsafe.Add(a, uint32(cT+Y<<2)))
	if n != 0 {
		goto I
	}
	bI = l
J:
	bJ = Y + 1
	if bJ != X {
		l = bI
		Y = bJ
		goto H
	}
t:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bW = 0
	if base.B2i32(k == bW)&base.B2i32(cR != d) == bW {
		goto K
	}
	if bV == 0 {
		goto L
	}
	bY = d - 1
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(j+bY))))
	x = bZ & 255
	if 0 <= bZ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bY
	y = c + 44
	if x&192 != 128 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if ah <= 0 {
		goto c
	}
	ai = ah - 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(j+ai))))
	if uint32((h+62)&255) <= 50 {
		goto N
	}
	if base.B2i32(ai <= 0)|base.B2i32(-65 < base.I32_extend8_s(h)) != 0 {
		goto c
	}
	b3 = x & 63
	aj = ah - 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j+aj))))
	if uint32((s+32)&255) <= 20 {
		goto O
	}
	if base.B2i32(aj <= 0)|base.B2i32(-65 < base.I32_extend8_s(s)) != 0 {
		goto c
	}
	b9 = ah - 3
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j+b9))))
	if 4 < uint32((ca+16)&255) {
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>4))+uint32(_consts[79]))))
	cb = ca & 7
	if int32(uint32(df)>>(uint(cb)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	cc = s<<12&258048 | cb<<18
	ak = cc | (h<<6&4032 | b3)
	cd = 65534
	if base.B2i32(uint32(ak) < 64976)|1|(base.B2i32(ak&cd != cd)|base.B2i32(1114111 < uint32(cc)))&base.B2i32(65008 <= uint32(ak)) != 0 {
		aQ = ak
		goto k
	}
	K = 1114111
g:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ce = d - dg
	m.StepsLeft = b - 1
	dh = Fn16092(m, aC, K)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	if dh != 0 {
		goto P
	}
	aR = 0 - ce
Q:
	if aR <= 0 {
		goto l
	}
	al = aR
R:
	if al == d {
		goto S
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cf = dj + al
	cg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cg <= cf {
		goto T
	}
	ch = 0
U:
	ci = cf - ch
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cj = ci + dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if dl != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ci
	d = d - al
	k = 0
	goto f
h:
	m.G0 = ap + 48
	m.StepsLeft = b
	return ao
A:
	aq = 0
	cq = m.G0
	A = cq - 16
	m.G0 = A
	aX = l0 + 4
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ar = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if ct != 0 {
		goto X
	}
	aY = aq
Y:
	aZ = l2
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	m.StepsLeft = b - 1
	i = Fn16132(m, cu, l1, aZ, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	if i == 0 {
		E = aq
		goto i
	}
	a0 = i - 1
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(l1+a0))))
	t = a1 & 255
	if 0 <= a1 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a0
	u = A + 12
	if t&192 != 128 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if P <= 0 {
		goto d
	}
	Q = P - 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q))))
	if uint32((f+62)&255) <= 50 {
		goto ab
	}
	if base.B2i32(Q <= 0)|base.B2i32(-65 < base.I32_extend8_s(f)) != 0 {
		goto d
	}
	a5 = t & 63
	R = P - 2
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+R))))
	if uint32((p+32)&255) <= 20 {
		goto ac
	}
	if base.B2i32(R <= 0)|base.B2i32(-65 < base.I32_extend8_s(p)) != 0 {
		goto d
	}
	bb = P - 3
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bb))))
	if 4 < uint32((bc+16)&255) {
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[79]))))
	bd = bc & 7
	if int32(uint32(cB)>>(uint(bd)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bb
	be = p<<12&258048 | bd<<18
	S = be | (f<<6&4032 | a5)
	bf = 65534
	if base.B2i32(uint32(S) < 64976)|1|(base.B2i32(S&bf != bf)|base.B2i32(1114111 < uint32(be)))&base.B2i32(65008 <= uint32(S)) != 0 {
		as = S
		goto m
	}
	C = 1114111
j:
	cC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bg = i - cC
	m.StepsLeft = b - 1
	cD = Fn16092(m, aX, C)
	a = m.M
	b = m.StepsLeft
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	if cD != 0 {
		goto ad
	}
	at = 0 - bg
ae:
	if at <= 0 {
		bh = at
		goto u
	}
	E = i
i:
	m.G0 = A + 16
	ao = E
	ap = e
	goto h
X:
	aY = ar * 3
	goto Y
b:
	m.StepsLeft = b
	return 0
u:
	if base.B2i32(ar <= 0) == 0 {
		goto af
	}
ag:
	bl = i + bh
	if bl != 0 {
		aZ = bl
		goto Z
	}
	E = aq
	goto i
aa:
	m.StepsLeft = b - 1
	cw = Fn16092(m, aX, t)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	if cw == 0 {
		bh = -1
		goto u
	}
	E = i
	goto i
v:
	C = 65533
	goto j
m:
	C = as
	goto j
ah:
	as = 65533
	goto m
d:
	goto ah
ab:
	if uint32(f) <= 223 {
		goto ai
	}
	if uint32(f) <= 239 {
		goto aj
	}
	a3 = f & 7
	a4 = int32(uint32(t)>>4)&11 + 11519472
ak:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if int32(uint32(cy)>>(uint(a3)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	goto v
ai:
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	C = t&63 | f<<6 - 12288
	goto j
aj:
	a2 = 5
	a3 = int32(uint32(t)>>(uint(a2)%32)) & a2
	a4 = f&15 + 8957455
	goto ak
ac:
	if uint32(p) <= 239 {
		goto al
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>4))+uint32(_consts[79]))))
	if int32(uint32(cA)>>(uint(p&7)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	goto v
al:
	a6 = p & 15
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[80]))))
	if int32(uint32(cz)>>(uint(int32(uint32(f)>>5))%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	B = f<<6&4032 | a6<<12 | a5
	if base.B2i32(uint32(B) < 64976)|1 != 0 {
		as = B
		goto m
	}
	a7 = 65535
	a8 = 65534
	if B&a8 == a8 {
		goto am
	}
	a9 = B
an:
	if uint32(B) < 65008 {
		goto ao
	}
	ba = a9
ap:
	C = ba
	goto j
am:
	a9 = a7
	goto an
ao:
	ba = a7
	goto ap
ad:
	at = bg
	goto ae
af:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	au = cG
	T = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(cF+T<<2)))
	if base.B2i32(D == 0)|base.B2i32(i < D) != 0 {
		goto n
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(T+(cr+aY)))))
	if cH == 255 {
		goto n
	}
	av = i + l1 - D
	aw = au
	bi = D + 1
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cI != cJ {
		goto n
	}
	U = 1
	bj = bi - U
	if U < bj {
		av = av + U
		aw = aw + U
		bi = bj
		goto ar
	}
	E = i
	goto i
n:
	bk = T + 1
	if bk != ar {
		au = au + D
		T = bk
		goto aq
	}
	goto ag
B:
	ao = 0
	ap = e
	goto h
C:
	bn = 16
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bn
	W = bn
	aA = ay
	goto s
D:
	cM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = cN
	aA = cM
	goto s
E:
	bp = bo * 3
	goto F
w:
	if aW == co {
		ao = aU
		ap = aV
		goto h
	}
	m.StepsLeft = b - 1
	Fn15495(m, aW)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto b
	}
	ao = aU
	ap = aV
	goto h
as:
	dv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aU = N
	aV = z
	aW = dv
	co = O
	goto w
e:
	goto as
x:
	if bR != 0 {
		goto at
	}
	bS = 1
au:
	if bS == 0 {
		goto t
	}
	bT = 0
	bU = d - aP
	if bU != 0 {
		d = bU
		k = bT
		goto f
	}
	N = bT
	z = c
	O = v
	goto e
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(aB)+164))
	aJ = 0
	ab = br
	w = aJ
	ac = aJ
	o = aJ
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(c5+ac<<2)))
	if G != 0 {
		goto ax
	}
	bP = ab
	aN = w
	aO = o
ay:
	bQ = ac + 1
	if bQ != X {
		ab = bP
		w = aN
		ac = bQ
		o = aO
		goto aw
	}
	bR = base.B2i32(aO == 0)
	aP = aN
	goto x
G:
	if 0 < X {
		goto av
	}
	bR = 1
	aP = 0
	goto x
I:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bq))))
	if aD == 255 {
		goto o
	}
	if aD == 254 {
		goto az
	}
	aE = aD
aA:
	if aE < k {
		goto aB
	}
	aF = k
aC:
	by = n - aF
	if d < by {
		goto o
	}
	q = by
	aG = aF
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(j+(d-q)))))
	if cZ < -64 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = c0 + q
	bB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bB <= bA {
		goto aE
	}
	bC = 0
aF:
	bD = bz + (bA - bC)
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if c1 != 0 {
		goto p
	}
	aH = j + d - q
	aI = l
	bE = n + 1
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if c2 != c3 {
		goto p
	}
	aa = 1
	bF = bE - aa
	if aa < bF {
		aH = aH + aa
		aI = aI + aa
		bE = bF
		goto aG
	}
	if d == q {
		goto aH
	}
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bG)
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c4 + bG
p:
	if aG == 0 {
		goto o
	}
	bH = 1
	if d != q {
		q = q + bH
		aG = aG - bH
		goto aD
	}
o:
	bI = l + n
	goto J
az:
	Z = -1
	if n == 1 {
		g = Z
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((F+11)&255) < 205 {
		g = Z
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	bt = base.I32_extend8_s(bs)
	if F&240 == 224 {
		goto aI
	}
	if uint32(F) <= 223 {
		goto aJ
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bs)>>4))+uint32(_consts[81]))))
	if int32(uint32(cW)>>(uint(F&7)%32))&1 == 0 {
		g = Z
		goto a
	}
	bw = -2
	if n == 2 {
		g = bw
		goto a
	}
	cX = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if -65 < cX {
		g = bw
		goto a
	}
	if n == 3 {
		goto aK
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	if cY < -64 {
		goto aL
	}
	bx = -3
aM:
	g = bx
a:
	aE = g + n
	goto aA
aI:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(F&15)+uint32(_consts[80]))))
	if int32(uint32(cU)>>(uint(int32(uint32(bt&224)>>5))%32))&1 == 0 {
		g = Z
		goto a
	}
	if n == 2 {
		goto aN
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if cV < -64 {
		goto aO
	}
	bu = -2
aP:
	g = bu
	goto a
aN:
	g = -2
	goto a
aO:
	bu = -3
	goto aP
aJ:
	if bt < -64 {
		goto aQ
	}
	bv = -1
aR:
	g = bv
	goto a
aQ:
	bv = -2
	goto aR
aK:
	g = -3
	goto a
aL:
	bx = -4
	goto aM
aB:
	aF = aE
	goto aC
aE:
	bC = bB
	goto aF
aH:
	aU = 0
	aV = c
	aW = bz
	co = v
	goto w
ax:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ac+bq))))
	if 253 < uint32(bK) {
		goto aS
	}
	aK = bK
aT:
	if aK < k {
		goto aU
	}
	ad = k
aV:
	bL = G - ad
	if base.B2i32(d < bL)|base.B2i32(ad < o) != 0 {
		af = w
		ag = o
		goto q
	}
	r = bL
	H = ad
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(j+(d-r)))))
	if base.B2i32(H <= o)&base.B2i32(r <= w)|base.B2i32(c6 < -64) != 0 {
		goto y
	}
	aL = j + d - r
	aM = ab
	bM = G + 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if c7 != c8 {
		goto y
	}
	ae = 1
	bN = bM - ae
	if ae < bN {
		aL = aL + ae
		aM = aM + ae
		bM = bN
		goto aX
	}
	af = r
	ag = H
q:
	bP = ab + G
	aN = af
	aO = ag
	goto ay
aS:
	aK = G
	goto aT
aU:
	ad = aK
	goto aV
aY:
	af = w
	ag = o
	goto q
y:
	if d <= r {
		af = w
		ag = o
		goto q
	}
	bO = 1
	if o < H {
		r = r + bO
		H = H - bO
		goto aW
	}
	goto aY
at:
	bS = aP
	goto au
l:
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = cl
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = aS + 1
	if ck <= L {
		goto a0
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aS+am+1))))
	if dr == 0 {
		aS = L
		goto aZ
	}
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(L+am))) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	du = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = du - 1
	cn = L - dt
a1:
	d = d - cn
	k = 0
	goto f
K:
	if bV != 0 {
		goto l
	}
	N = d
	z = c
	O = v
	goto e
L:
	m.StepsLeft = b - 1
	I = Fn16132(m, aC, j, d, 1)
	a = m.M
	b = m.StepsLeft
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	if I == 0 {
		N = I
		z = c
		O = v
		goto e
	}
	bX = d - I
	if bX != 0 {
		d = I
		k = bX
		goto f
	}
	N = I
	z = c
	O = v
	goto e
M:
	m.StepsLeft = b - 1
	da = Fn16092(m, aC, x)
	a = m.M
	b = m.StepsLeft
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	if da != 0 {
		al = 1
		goto R
	}
	goto l
z:
	K = 65533
	goto g
k:
	K = aQ
	goto g
a2:
	aQ = 65533
	goto k
c:
	goto a2
N:
	if uint32(h) <= 223 {
		goto a3
	}
	if uint32(h) <= 239 {
		goto a4
	}
	b1 = h & 7
	b2 = int32(uint32(x)>>4)&11 + 11519472
a5:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if int32(uint32(dc)>>(uint(b1)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	goto z
a3:
	*(*int32)(unsafe.Add(a, uint32(y))) = ai
	K = x&63 | h<<6 - 12288
	goto g
a4:
	b0 = 5
	b1 = int32(uint32(x)>>(uint(b0)%32)) & b0
	b2 = h&15 + 8957455
	goto a5
O:
	if uint32(s) <= 239 {
		goto a6
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[79]))))
	if int32(uint32(de)>>(uint(s&7)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	goto z
a6:
	b4 = s & 15
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[80]))))
	if int32(uint32(dd)>>(uint(int32(uint32(h)>>5))%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	J = h<<6&4032 | b4<<12 | b3
	if base.B2i32(uint32(J) < 64976)|1 != 0 {
		aQ = J
		goto k
	}
	b5 = 65535
	b6 = 65534
	if J&b6 == b6 {
		goto a7
	}
	b7 = J
a8:
	if uint32(J) < 65008 {
		goto a9
	}
	b8 = b7
ba:
	K = b8
	goto g
a7:
	b7 = b5
	goto a8
a9:
	b8 = b5
	goto ba
P:
	aR = ce
	goto Q
S:
	N = 0
	z = c
	O = v
	goto e
T:
	ch = cg
	goto U
V:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dn - 1
	goto W
a0:
	aT = -1
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = 1
	an = aT + cm
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aT+am+cm))))
	if do == 0 {
		aT = an
		goto bb
	}
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(an+am))) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	dq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dq - 1
	cn = ck - cl + an
	goto a1
}
func Fn16096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var F, bF, ak, i, al, G, aJ, aK, am, aL, aM, j, k, H, e, I int32
	var aN, l, n, J, aO, aP, aQ, f, c, bG, bH, bI, aR, aS, aT, aU int32
	var s, bJ, p, bK, aV, aW, aX, K, an, bL, L, N, aY, y, ao, aZ int32
	var a0, bM, a1, bN, O, a2, a3, ap, bO, P, Q, a4, aq, t, a5, bP int32
	var a6, bQ, a7, a8, R, ar, bR, S, T, a9, as, u, at, g, d, bS int32
	var bT, bU, ba, bb, bc, bd, v, bV, q, bW, be, bf, bg, U, au, bX int32
	var V, W, bh, z, av, bi, bj, bY, bk, bZ, X, bl, bm, aw, b0, Y int32
	var Z, bn, ax, w, bo, b1, bp, b2, bq, br, aa, ay, b3, ab, ac, bs int32
	var az, x, aA, h, aB, bt, b4, bu, A, bv, b5, b6, aC, b7, bw, ad int32
	var b8, b9, ca, cb, B, bx, ae, af, by, o, C, bz, ag, aD, bA, aE int32
	var cc, cd, ce, cf, aF, cg, aG, D, ch, bB, ah, bC, bD, aH, ci, ai int32
	var aj, bE, E, aI, cj, ck, cl, cm, r int32
	_, _, _, _, _, _, _, _, _ = bL, bO, bR, bX, b0, b3, ca, ci, cl
	F = 0
	bF = m.G0
	ak = bF - 320
	m.G0 = ak
	if F < l2 {
		goto r
	}
	if 0 <= l2 {
		r = F
		goto b
	}
	aB = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = aB + 2
	b4 = int32(*(*uint16)(unsafe.Add(b, uint32(l1+aB))))
	if b4 != 0 {
		aB = bt
		goto s
	}
	bu = (bt - 2) >> 1
	if bu == 0 {
		r = F
		goto b
	}
	A = bu
t:
	bv = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if bv != 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if aC == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(aC)+4))
	if b7 == 0 {
		goto i
	}
	if l3 != 0 {
		goto v
	}
	bw = 41
w:
	m.StepsLeft = a - 1
	ad = Fn16056(m, ak, l0, aC, bw)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(ad)+180))
	if b9 != 0 {
		goto x
	}
	m.StepsLeft = a - 1
	ca = Fn16057(m, ad)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto e
	}
i:
	B = F
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = 1
	ae = B + bx
	af = int32(*(*uint16)(unsafe.Add(b, uint32(l1+B<<(uint(bx)%32)))))
	if base.B2i32(ae == A)|base.B2i32(af&64512 != 55296) != 0 {
		o = af
		C = ae
		goto j
	}
	by = int32(*(*uint16)(unsafe.Add(b, uint32(l1+ae<<1))))
	if by&64512 != 56320 {
		o = af
		C = ae
		goto j
	}
	o = af<<10 + by - 56613888
	C = B + 2
j:
	bz = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if bz == 0 {
		goto z
	}
	aE = bz
A:
	cc = *(*int32)(unsafe.Add(b, uint32(aE)))
	cd = *(*int32)(unsafe.Add(b, uint32(cc)+8))
	m.StepsLeft = a - 1
	ce = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, aE, o)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto e
	}
	aI = ce
k:
	if aI != base.B2i32(l3 != 0) {
		r = B
		goto b
	}
	if C < A {
		B = C
		goto y
	}
	r = C
b:
	m.G0 = ak + 320
	m.StepsLeft = a
	return r
r:
	i = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if i == 0 {
		A = l2
		goto t
	}
	al = 1
	G = l2<<(uint(al)%32) + l1
	aJ = i + 776
	aK = i + 520
	am = 4
	aL = i + am
	aM = i + 264
	j = *(*int32)(unsafe.Add(b, uint32(i)+832))
	k = *(*int32)(unsafe.Add(b, uint32(i)+828))
	H = (j + k) >> (uint(al) % 32)
	e = *(*int32)(unsafe.Add(b, uint32(i)+848))
	I = 2
	aN = e + k<<(uint(I)%32)
	l = *(*int32)(unsafe.Add(b, uint32(i)+844))
	n = *(*int32)(unsafe.Add(b, uint32(i)+840))
	J = (l + n) >> (uint(al) % 32)
	aO = e + n<<(uint(I)%32)
	aP = e + j<<(uint(I)%32) - am
	aQ = e + l<<(uint(I)%32) - am
	if l3 == 0 {
		goto B
	}
	g = l1
C:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if uint32(d) <= 255 {
		goto D
	}
	if uint32(d) <= 2047 {
		goto E
	}
	if uint32((d - -8192)&65535) <= 63487 {
		goto F
	}
	if 56319 < uint32(d) {
		goto l
	}
	av = g + 2
	if av == G {
		goto l
	}
	bi = int32(*(*uint16)(unsafe.Add(b, uint32(av))))
	if 64511 < uint32((bi - -8192)&65535) {
		goto G
	}
l:
	bj = *(*int32)(unsafe.Add(b, uint32(aN)))
	bY = base.B2i32(d < bj)
	if d < bj {
		goto H
	}
	bk = j
I:
	if bY|base.B2i32(j <= k) != 0 {
		ax = bk
		goto m
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(aP)))
	if base.B2i32(k == H)|base.B2i32(bZ <= d) != 0 {
		ax = j
		goto m
	}
	X = H
	bl = j
	bm = k
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aw = *(*int32)(unsafe.Add(b, uint32(e+X<<2)))
	b0 = base.B2i32(d < aw)
	if d < aw {
		goto K
	}
	Y = X
L:
	if d < aw {
		goto M
	}
	Z = bl
N:
	bn = (Y + Z) >> 1
	if Y != bn {
		X = bn
		bl = Z
		bm = Y
		goto J
	}
	ax = Z
m:
	if ax&1 != 0 {
		x = g
		goto c
	}
	h = g
a:
	r = (h - l1) >> 1
	goto b
B:
	f = l1
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint32(f))))
	if uint32(c) <= 255 {
		goto P
	}
	if uint32(c) <= 2047 {
		goto Q
	}
	if uint32((c - -8192)&65535) <= 63487 {
		goto R
	}
	if 56319 < uint32(c) {
		goto n
	}
	ao = f + 2
	if ao == G {
		goto n
	}
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(ao))))
	if 64511 < uint32((aZ - -8192)&65535) {
		goto S
	}
n:
	a0 = *(*int32)(unsafe.Add(b, uint32(aN)))
	bM = base.B2i32(c < a0)
	if c < a0 {
		goto T
	}
	a1 = j
U:
	if bM|base.B2i32(j <= k) != 0 {
		aq = a1
		goto o
	}
	bN = *(*int32)(unsafe.Add(b, uint32(aP)))
	if base.B2i32(k == H)|base.B2i32(bN <= c) != 0 {
		aq = j
		goto o
	}
	O = H
	a2 = j
	a3 = k
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = *(*int32)(unsafe.Add(b, uint32(e+O<<2)))
	bO = base.B2i32(c < ap)
	if c < ap {
		goto W
	}
	P = O
X:
	if c < ap {
		goto Y
	}
	Q = a2
Z:
	a4 = (P + Q) >> 1
	if P != a4 {
		O = a4
		a2 = Q
		a3 = P
		goto V
	}
	aq = Q
o:
	if aq&1 == 0 {
		u = f
		goto d
	}
	h = f
	goto a
d:
	at = u + 2
	if uint32(at) < uint32(G) {
		f = at
		goto O
	}
	h = at
	goto a
P:
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(c+aL))))
	if bG == 0 {
		u = f
		goto d
	}
	h = f
	goto a
Q:
	bH = *(*int32)(unsafe.Add(b, uint32(aM+c&63<<2)))
	if int32(uint32(bH)>>(uint(int32(uint32(c)>>6))%32))&1 == 0 {
		u = f
		goto d
	}
	h = f
	goto a
R:
	bI = *(*int32)(unsafe.Add(b, uint32(aK+int32(uint32(c)>>4)&252)))
	aR = int32(uint32(c) >> 12)
	aS = int32(uint32(bI)>>(uint(aR)%32)) & 65537
	if uint32(aS) <= 1 {
		goto aa
	}
	aT = 2
	aU = aJ + aR<<(uint(aT)%32)
	s = *(*int32)(unsafe.Add(b, uint32(aU)))
	bJ = *(*int32)(unsafe.Add(b, uint32(e+s<<(uint(aT)%32))))
	if c < bJ {
		goto ab
	}
	p = *(*int32)(unsafe.Add(b, uint32(aU)+4))
	if p <= s {
		y = p
		goto f
	}
	bK = *(*int32)(unsafe.Add(b, uint32(e+p<<2-4)))
	if bK <= c {
		y = p
		goto f
	}
	aV = (s + p) >> 1
	if aV == s {
		y = p
		goto f
	}
	aW = s
	aX = p
	K = aV
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = *(*int32)(unsafe.Add(b, uint32(e+K<<2)))
	bL = base.B2i32(c < an)
	if c < an {
		goto ad
	}
	L = K
ae:
	if c < an {
		goto af
	}
	N = aX
ag:
	aY = (L + N) >> 1
	if L != aY {
		aW = L
		aX = N
		K = aY
		goto ac
	}
	y = N
f:
	if y&1 == 0 {
		u = f
		goto d
	}
	h = f
	goto a
aa:
	if aS == 0 {
		u = f
		goto d
	}
	h = f
	goto a
ab:
	y = s
	goto f
ad:
	L = aW
	goto ae
af:
	N = K
	goto ag
S:
	t = c<<10 + aZ - 56613888
	a5 = *(*int32)(unsafe.Add(b, uint32(aO)))
	bP = base.B2i32(t < a5)
	if t < a5 {
		goto ah
	}
	a6 = l
ai:
	if bP|base.B2i32(l <= n) != 0 {
		as = a6
		goto p
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(aQ)))
	if base.B2i32(n == J)|base.B2i32(bQ <= t) != 0 {
		as = l
		goto p
	}
	a7 = l
	a8 = n
	R = J
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = *(*int32)(unsafe.Add(b, uint32(e+R<<2)))
	bR = base.B2i32(t < ar)
	if t < ar {
		goto ak
	}
	S = R
al:
	if t < ar {
		goto am
	}
	T = a7
an:
	a9 = (S + T) >> 1
	if S != a9 {
		a7 = T
		a8 = S
		R = a9
		goto aj
	}
	as = T
p:
	if as&1 != 0 {
		h = f
		goto a
	}
	u = ao
	goto d
T:
	a1 = k
	goto U
W:
	P = a3
	goto X
Y:
	Q = O
	goto Z
ah:
	a6 = n
	goto ai
ak:
	S = a8
	goto al
am:
	T = R
	goto an
ao:
	h = aA
	goto a
c:
	aA = x + 2
	if uint32(aA) < uint32(G) {
		g = aA
		goto C
	}
	goto ao
D:
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(d+aL))))
	if bS != 0 {
		x = g
		goto c
	}
	h = g
	goto a
E:
	bT = *(*int32)(unsafe.Add(b, uint32(aM+d&63<<2)))
	if int32(uint32(bT)>>(uint(int32(uint32(d)>>6))%32))&1 != 0 {
		x = g
		goto c
	}
	h = g
	goto a
F:
	bU = *(*int32)(unsafe.Add(b, uint32(aK+int32(uint32(d)>>4)&252)))
	ba = int32(uint32(d) >> 12)
	bb = int32(uint32(bU)>>(uint(ba)%32)) & 65537
	if uint32(bb) <= 1 {
		goto ap
	}
	bc = 2
	bd = aJ + ba<<(uint(bc)%32)
	v = *(*int32)(unsafe.Add(b, uint32(bd)))
	bV = *(*int32)(unsafe.Add(b, uint32(e+v<<(uint(bc)%32))))
	if d < bV {
		goto aq
	}
	q = *(*int32)(unsafe.Add(b, uint32(bd)+4))
	if q <= v {
		z = q
		goto g
	}
	bW = *(*int32)(unsafe.Add(b, uint32(e+q<<2-4)))
	if bW <= d {
		z = q
		goto g
	}
	be = (v + q) >> 1
	if be == v {
		z = q
		goto g
	}
	bf = v
	bg = q
	U = be
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = *(*int32)(unsafe.Add(b, uint32(e+U<<2)))
	bX = base.B2i32(d < au)
	if d < au {
		goto as
	}
	V = U
at:
	if d < au {
		goto au
	}
	W = bg
av:
	bh = (V + W) >> 1
	if V != bh {
		bf = V
		bg = W
		U = bh
		goto ar
	}
	z = W
g:
	if z&1 != 0 {
		x = g
		goto c
	}
	h = g
	goto a
ap:
	if bb != 0 {
		x = g
		goto c
	}
	h = g
	goto a
aq:
	z = v
	goto g
as:
	V = bf
	goto at
au:
	W = U
	goto av
G:
	w = d<<10 + bi - 56613888
	bo = *(*int32)(unsafe.Add(b, uint32(aO)))
	b1 = base.B2i32(w < bo)
	if w < bo {
		goto aw
	}
	bp = l
ax:
	if b1|base.B2i32(l <= n) != 0 {
		az = bp
		goto q
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(aQ)))
	if base.B2i32(n == J)|base.B2i32(b2 <= w) != 0 {
		az = l
		goto q
	}
	bq = l
	br = n
	aa = J
ay:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ay = *(*int32)(unsafe.Add(b, uint32(e+aa<<2)))
	b3 = base.B2i32(w < ay)
	if w < ay {
		goto az
	}
	ab = aa
aA:
	if w < ay {
		goto aB
	}
	ac = bq
aC:
	bs = (ab + ac) >> 1
	if ab != bs {
		bq = ac
		br = ab
		aa = bs
		goto ay
	}
	az = ac
q:
	if az&1 == 0 {
		h = g
		goto a
	}
	x = av
	goto c
H:
	bk = k
	goto I
K:
	Y = bm
	goto L
M:
	Z = X
	goto N
aw:
	bp = n
	goto ax
az:
	ab = br
	goto aA
aB:
	ac = aa
	goto aC
u:
	m.StepsLeft = a - 1
	b5 = Fn16058(m, bv, l1, A, l3)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 == 0 {
		r = b5
		goto b
	}
e:
	m.StepsLeft = a
	return 0
x:
	m.StepsLeft = a - 1
	cj = Fn16058(m, ad, l1, A, l3)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	cl = Fn16057(m, ad)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto e
	}
	r = cj
	goto b
v:
	bw = 42
	goto w
aD:
	if 1114111 < o {
		aI = 0
		goto k
	}
	aF = *(*int32)(unsafe.Add(b, uint32(ag)+8))
	cg = *(*int32)(unsafe.Add(b, uint32(aF)))
	if o < cg {
		E = 0
		goto h
	}
	aG = *(*int32)(unsafe.Add(b, uint32(ag)+16))
	D = aG - 1
	if aG < 2 {
		E = D
		goto h
	}
	ch = *(*int32)(unsafe.Add(b, uint32(aF+aG<<2-8)))
	if ch <= o {
		E = D
		goto h
	}
	bB = int32(uint32(D) >> 1)
	if bB == 0 {
		E = D
		goto h
	}
	ah = bB
	bC = 0
	bD = D
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aH = *(*int32)(unsafe.Add(b, uint32(aF+ah<<2)))
	ci = base.B2i32(o < aH)
	if o < aH {
		goto aF
	}
	ai = ah
aG:
	if o < aH {
		goto aH
	}
	aj = bD
aI:
	bE = int32(uint32(ai+aj) >> 1)
	if ai != bE {
		ah = bE
		bC = ai
		bD = aj
		goto aE
	}
	E = aj
h:
	aI = E & 1
	goto k
z:
	ag = l0
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = *(*int32)(unsafe.Add(b, uint32(ag)+48))
	if aD == 0 {
		goto aD
	}
	bA = *(*int32)(unsafe.Add(b, uint32(aD)+28))
	if bA == 0 {
		ag = aD + 4
		goto aJ
	}
	aE = bA
	goto A
aF:
	ai = bC
	goto aG
aH:
	aj = ah
	goto aI
}
func Fn16129(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dy, dz, dA, d, dB, bl, dC, bm, dD, dE, dF, bn, dG, bo, dH, dI int32
	var dJ, aH, dK, dL, dM, dN, dO, dP, c, dQ, j, aI, aJ, dR, v, dS int32
	var bp, bq, U, br, aK, dT, V, W, bs, E, X, F, bt, bu, w, dU int32
	var dV, n, dW, bv, bw, bx, Y, aL, dX, Z, aa, by, G, bz, dY, x int32
	var dZ, o, d0, bA, bB, bC, ab, aM, d1, ac, ad, bD, H, d2, ae, aN int32
	var I, aO, bE, bF, d3, af, bG, bH, bI, bJ, bK, bL, bM, d4, d5, bN int32
	var bO, ag, ah, bP, bQ, aP, aQ, bR, aR, aS, l, J, y, K, bS, p int32
	var e, bT, ai, f, bU, d6, L, z, aT, aj, bV, d7, bW, aU, q, bX int32
	var d8, bY, bZ, d9, b0, ea, b1, eb, b2, aV, ak, b3, ec, b4, b5, aW int32
	var N, ed, b6, ee, b7, ef, b8, eg, b9, aX, al, ca, am, aY, O, eh int32
	var cb, ei, cc, ej, cd, ek, ce, A, cf, cg, r, ch, el, ci, cj, em int32
	var ck, en, cl, eo, aZ, cm, an, cn, ep, co, cp, a0, a1, eq, cq, er int32
	var a2, a3, cr, a4, cs, ct, cu, cv, k, a5, P, a6, ao, s, cw, g int32
	var cx, es, cy, cz, a7, ap, cA, a8, Q, B, h, cB, aq, i, cC, et int32
	var R, C, a9, ar, cD, eu, cE, ba, t, cF, ev, cG, cH, ew, cI, ex int32
	var cJ, ey, cK, bb, as, cL, ez, cM, cN, bc, S, eA, cO, eB, cP, eC int32
	var cQ, eD, cR, bd, at, cS, au, be, T, eE, cT, eF, cU, eG, cV, eH int32
	var cW, D, cX, cY, u, cZ, eI, c0, c1, eJ, c2, eK, c3, eL, bf, c4 int32
	var av, c5, eM, c6, c7, eN, c8, aw, ax, c9, da, bg, eO, db, eP, dc int32
	var dd, eQ, bh, ay, de, eR, az, df, eS, dg, eT, dh, eU, di, bi, aA int32
	var dj, eV, aB, dk, eW, dl, eX, dm, eY, dn, bj, aC, do, eZ, aD, aE int32
	var dp, e0, dq, e1, dr, e2, ds, bk, aF, dt, e3, aG, du, e4, dv, e5 int32
	var dw, e6, dx, e7 int32
	_, _, _ = dT, dX, d1
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dy|dz != 0 {
		goto d
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if dA&1 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	d = Fn16123(m, l0)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bl == 0 {
		goto i
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if dC == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	bm = Fn15493(m, 320)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bm == 0 {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	aH = Fn16056(m, bm, d, dJ, 63)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aH
	dL = *(*int32)(unsafe.Add(a, uint32(aH)+180))
	if dL != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	dM = Fn16057(m, aH)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, dM)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
n:
	m.StepsLeft = b - 1
	c = Fn15493(m, 856)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	m.StepsLeft = b - 1
	Fn16077(m, d)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
d:
	m.StepsLeft = b
	return
i:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dP != 0 {
		goto d
	}
	goto n
a:
	m.StepsLeft = b
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dE != 0 {
		goto j
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	bn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bn != 0 {
		goto p
	}
q:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bo == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn15748(m, bo)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
j:
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(dI)
	m.StepsLeft = b
	return
p:
	m.StepsLeft = b - 1
	Fn15495(m, bn)
	a = m.M
	b = m.StepsLeft
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = 0
	goto q
o:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+852)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+848)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = 43451568
	base.MemoryFill(m, c+4, aI, int32(256))
	base.MemoryFill(m, c+264, aI, int32(512))
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2048 < dR {
		E = aI
		goto e
	}
	v = aJ - 1
	if aJ < 2 {
		E = v
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j+v<<2-4)))
	if dS < 2049 {
		E = v
		goto e
	}
	bp = int32(uint32(v) >> 1)
	if bp == 0 {
		E = v
		goto e
	}
	bq = v
	U = bp
	br = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j+U<<2)))
	dT = base.B2i32(2048 < aK)
	if 2048 < aK {
		goto s
	}
	V = U
t:
	if 2048 < aK {
		goto u
	}
	W = bq
v:
	bs = (V + W) >> 1
	if V != bs {
		bq = W
		U = bs
		br = V
		goto r
	}
	E = W
e:
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = E
	X = 1
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = X << 12
	bt = 2
	bu = c + 776 + X<<(uint(bt)%32)
	w = *(*int32)(unsafe.Add(a, uint32(bu-4)))
	dU = *(*int32)(unsafe.Add(a, uint32(j+w<<(uint(bt)%32))))
	if F < dU {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+852))
	n = dV - 1
	if n <= w {
		G = n
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(j+n<<2-4)))
	if dW <= F {
		G = n
		goto f
	}
	bv = (n + w) >> 1
	if bv == w {
		G = n
		goto f
	}
	bw = n
	bx = w
	Y = bv
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j+Y<<2)))
	dX = base.B2i32(F < aL)
	if F < aL {
		goto z
	}
	Z = Y
A:
	if F < aL {
		goto B
	}
	aa = bw
C:
	by = (Z + aa) >> 1
	if Z != by {
		bw = aa
		bx = Z
		Y = by
		goto y
	}
	G = aa
f:
	*(*int32)(unsafe.Add(a, uint32(bu))) = G
	bz = X + 1
	if bz != 17 {
		X = bz
		goto w
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+852))
	*(*int32)(unsafe.Add(a, uint32(c)+844)) = dY - 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+836))
	dZ = *(*int32)(unsafe.Add(a, uint32(j+x<<2)))
	if 65533 < dZ {
		goto D
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+840))
	if o <= x {
		H = o
		goto g
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(j+o<<2-4)))
	if d0 < 65534 {
		H = o
		goto g
	}
	bA = (o + x) >> 1
	if bA == x {
		H = o
		goto g
	}
	bB = o
	bC = x
	ab = bA
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j+ab<<2)))
	d1 = base.B2i32(65533 < aM)
	if 65533 < aM {
		goto F
	}
	ac = ab
G:
	if 65533 < aM {
		goto H
	}
	ad = bB
I:
	bD = (ac + ad) >> 1
	if ac != bD {
		bB = ad
		bC = ac
		ab = bD
		goto E
	}
	H = ad
g:
	d2 = H & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(d2)
	ae = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+848))
	I = *(*int32)(unsafe.Add(a, uint32(aN+ae<<2)))
	aO = ae + 1
	bE = *(*int32)(unsafe.Add(a, uint32(c)+852))
	if bE <= aO {
		goto K
	}
	bF = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(aN+aO<<(uint(bF)%32))))
	af = d3
	bG = ae + bF
L:
	if 255 < I {
		bN = aN
		bO = bE
		goto M
	}
	bH = I + 1
	if bH < af {
		goto N
	}
	bI = bH
O:
	bJ = I ^ -1 + bI
	bK = 255 - I
	if uint32(bJ) < uint32(bK) {
		goto P
	}
	bL = bK
Q:
	bM = bL + 1
	if bM != 0 {
		goto R
	}
S:
	if af < 257 {
		ae = bG
		goto J
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+852))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+848))
	bN = d5
	bO = d4
M:
	ag = bN
	ah = 1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO <= ah {
		goto U
	}
	bP = ah + 2
	bQ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if bQ < 129 {
		ag = ag + 8
		ah = bP
		goto T
	}
	aP = bQ
	aQ = bP - 1
V:
	bR = 128
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aR <= bR {
		goto W
	}
	aS = aR
X:
	if aR <= 2047 {
		goto Y
	}
	cr = aP
	a4 = aS
	cs = aQ
Z:
	if 65535 < uint32(a4) {
		goto k
	}
	ct = cr
	cu = a4
	cv = cs
aa:
	k = c + 520
	a5 = ct
	P = 2048
	a6 = cu
	ao = cv
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P < a6 {
		goto ac
	}
	s = P
ad:
	cw = 65536
	if cw <= a5 {
		goto ae
	}
	g = a5
af:
	if g <= s {
		aw = g
		ax = P
		goto h
	}
	if s&63 != 0 {
		goto ag
	}
	a7 = P
	ap = s
ah:
	if g <= ap {
		aw = g
		ax = a7
		goto h
	}
	cA = g & -64
	if ap < cA {
		goto ai
	}
aj:
	if g&63 == 0 {
		aw = g
		ax = a7
		goto h
	}
	c7 = k + int32(uint32(g)>>4)&252
	eN = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = int32(int64(eN) | int64(int32(65537)<<(uint(int32(uint32(g)>>12))%32)))
	c8 = cA - -64
	aw = c8
	ax = c8
h:
	if aw == 65536 {
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+848))
	da = *(*int32)(unsafe.Add(a, uint32(c9+ao<<2)))
	bg = ao + 1
	eO = *(*int32)(unsafe.Add(a, uint32(c)+852))
	if eO <= bg {
		goto ak
	}
	db = 2
	eP = *(*int32)(unsafe.Add(a, uint32(c9+bg<<(uint(db)%32))))
	dc = eP
	dd = ao + db
al:
	if da < 65536 {
		a5 = dc
		P = ax
		a6 = da
		ao = dd
		goto ab
	}
k:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+260)))
	if eQ != 0 {
		goto am
	}
	bk = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = bk + c
	dt = aF + 648
	e3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	aG = -536879105
	*(*int32)(unsafe.Add(a, uint32(dt))) = e3 & aG
	du = aF + 652
	e4 = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(du))) = e4 & aG
	dv = aF + 656
	e5 = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = e5 & aG
	dw = aF + 660
	e6 = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = e6 & aG
	dx = bk + 16
	if dx != 128 {
		bk = dx
		goto an
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	m.StepsLeft = b
	return
s:
	V = br
	goto t
u:
	W = U
	goto v
x:
	G = w
	goto f
z:
	Z = bx
	goto A
B:
	aa = Y
	goto C
D:
	H = x
	goto g
F:
	ac = bC
	goto G
H:
	ad = ab
	goto I
K:
	af = 1114112
	bG = aO
	goto L
N:
	bI = af
	goto O
P:
	bL = bJ
	goto Q
R:
	base.MemoryFill(m, I+(c+4), int32(1), bM)
	goto S
U:
	aP = 1114112
	aQ = ah
	goto V
W:
	aS = bR
	goto X
Y:
	l = c + 264
	J = aP
	y = aS
	K = aQ
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 2048
	if bS <= J {
		goto ap
	}
	p = J
aq:
	e = y & 63
	bT = 1
	ai = y >> 6
	f = bT << (uint(ai) % 32)
	if p == y+bT {
		goto ar
	}
	L = p & 63
	z = p >> 6
	if z == ai {
		goto as
	}
	if e != 0 {
		goto at
	}
	aX = ai
au:
	if aX < z {
		goto av
	}
aw:
	if L == 0 {
		goto b
	}
	if z == 32 {
		goto ax
	}
	A = int32(1) << (uint(z) % 32)
ay:
	cf = p & 3
	cg = 0
	if 4 <= uint32(L) {
		goto az
	}
	cm = cg
aA:
	an = l + cm<<2
	cn = cf
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ep | A
	co = cn - 1
	if co != 0 {
		an = an + 4
		cn = co
		goto aB
	}
b:
	if 2048 < J {
		goto aC
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+848))
	a0 = *(*int32)(unsafe.Add(a, uint32(cp+K<<2)))
	a1 = K + 1
	eq = *(*int32)(unsafe.Add(a, uint32(c)+852))
	if eq <= a1 {
		goto aD
	}
	cq = 2
	er = *(*int32)(unsafe.Add(a, uint32(cp+a1<<(uint(cq)%32))))
	a2 = er
	a3 = K + cq
aE:
	if a0 < 2048 {
		J = a2
		y = a0
		K = a3
		goto ao
	}
	cr = a2
	a4 = a0
	cs = a3
	goto Z
ap:
	p = bS
	goto aq
ar:
	bU = l + e<<2
	d6 = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = int32(int64(d6) | int64(f))
	goto b
as:
	if uint32(L) <= uint32(e) {
		goto b
	}
	aT = (p - y) & 3
	if aT != 0 {
		goto aF
	}
	aU = e
aG:
	if 4294967292 < uint32(e-L) {
		goto b
	}
	q = l + aU<<2
	bX = L - aU
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(int64(d8) | int64(f))
	bY = 4
	bZ = q + bY
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = int32(int64(d9) | int64(f))
	b0 = q + 8
	ea = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = int32(int64(ea) | int64(f))
	b1 = q + 12
	eb = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = int32(int64(eb) | int64(f))
	b2 = bX - bY
	if b2 != 0 {
		q = q + 16
		bX = b2
		goto aH
	}
	goto b
aF:
	aj = l + e<<2
	bV = aT
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = int32(int64(d7) | int64(f))
	bW = bV - 1
	if bW != 0 {
		aj = aj + 4
		bV = bW
		goto aI
	}
	aU = e + aT
	goto aG
at:
	aV = (0 - y) & 3
	if aV != 0 {
		goto aJ
	}
	b5 = e
aK:
	if 3 <= uint32(e^63) {
		goto aL
	}
aM:
	aX = ai + 1
	goto au
aJ:
	ak = l + e<<2
	b3 = aV
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = int32(int64(ec) | int64(f))
	b4 = b3 - 1
	if b4 != 0 {
		ak = ak + 4
		b3 = b4
		goto aN
	}
	b5 = e + aV
	goto aK
aL:
	aW = b5 << 2
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = l + aW
	ed = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = int32(int64(ed) | int64(f))
	b6 = N + 4
	ee = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = int32(int64(ee) | int64(f))
	b7 = N + 8
	ef = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = int32(int64(ef) | int64(f))
	b8 = N + 12
	eg = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = int32(int64(eg) | int64(f))
	b9 = aW + 16
	if b9 != 256 {
		aW = b9
		goto aO
	}
	goto aM
av:
	al = -1
	if 32 <= z {
		goto aP
	}
	ca = int32(int64(al<<(uint(z)%32)) ^ int64(al))
aQ:
	am = al << (uint(aX) % 32) & ca
	aY = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = l + aY
	eh = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = eh | am
	cb = O + 4
	ei = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ei | am
	cc = O + 8
	ej = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ej | am
	cd = O + 12
	ek = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ek | am
	ce = aY + 16
	if ce != 256 {
		aY = ce
		goto aR
	}
	goto aw
aP:
	ca = al
	goto aQ
ax:
	A = -2147483648
	goto ay
az:
	r = l
	ch = cg
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = el | A
	ci = 4
	cj = r + ci
	em = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = em | A
	ck = r + 8
	en = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = en | A
	cl = r + 12
	eo = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = eo | A
	aZ = ch + ci
	if p&60 != aZ {
		r = r + 16
		ch = aZ
		goto aS
	}
	if cf == 0 {
		goto b
	}
	cm = aZ
	goto aA
aC:
	ct = J
	cu = 2048
	cv = K
	goto aa
aD:
	a2 = 1114112
	a3 = a1
	goto aE
ac:
	s = a6
	goto ad
ae:
	g = cw
	goto af
ag:
	cx = k + int32(uint32(s)>>4)&252
	es = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = int32(int64(es) | int64(int32(65537)<<(uint(int32(uint32(s)>>12))%32)))
	cy = -64
	cz = s&cy - cy
	a7 = cz
	ap = cz
	goto ah
ai:
	a8 = 6
	Q = int32(uint32(ap) >> (uint(a8) % 32))
	B = int32(uint32(g) >> (uint(a8) % 32))
	h = Q & 63
	cB = 1
	aq = Q >> (uint(a8) % 32)
	i = cB << (uint(aq) % 32)
	if B == Q+cB {
		goto aT
	}
	R = B & 63
	C = B >> 6
	if C == aq {
		goto aU
	}
	if h != 0 {
		goto aV
	}
	bd = aq
aW:
	if bd < C {
		goto aX
	}
aY:
	if R == 0 {
		goto c
	}
	if C == 32 {
		goto aZ
	}
	D = int32(1) << (uint(C) % 32)
a0:
	cX = B & 3
	cY = 0
	if 4 <= uint32(R) {
		goto a1
	}
	c4 = cY
a2:
	av = k + c4<<2
	c5 = cX
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = eM | D
	c6 = c5 - 1
	if c6 != 0 {
		av = av + 4
		c5 = c6
		goto a3
	}
c:
	goto aj
aT:
	cC = k + h<<2
	et = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = int32(int64(et) | int64(i))
	goto c
aU:
	if uint32(R) <= uint32(h) {
		goto c
	}
	a9 = (B - Q) & 3
	if a9 != 0 {
		goto a4
	}
	ba = h
a5:
	if 4294967292 < uint32(h-R) {
		goto c
	}
	t = k + ba<<2
	cF = R - ba
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = int32(int64(ev) | int64(i))
	cG = 4
	cH = t + cG
	ew = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = int32(int64(ew) | int64(i))
	cI = t + 8
	ex = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = int32(int64(ex) | int64(i))
	cJ = t + 12
	ey = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = int32(int64(ey) | int64(i))
	cK = cF - cG
	if cK != 0 {
		t = t + 16
		cF = cK
		goto a6
	}
	goto c
a4:
	ar = k + h<<2
	cD = a9
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = int32(int64(eu) | int64(i))
	cE = cD - 1
	if cE != 0 {
		ar = ar + 4
		cD = cE
		goto a7
	}
	ba = h + a9
	goto a5
aV:
	bb = (0 - Q) & 3
	if bb != 0 {
		goto a8
	}
	cN = h
a9:
	if 3 <= uint32(h^63) {
		goto ba
	}
bb:
	bd = aq + 1
	goto aW
a8:
	as = k + h<<2
	cL = bb
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = int32(int64(ez) | int64(i))
	cM = cL - 1
	if cM != 0 {
		as = as + 4
		cL = cM
		goto bc
	}
	cN = h + bb
	goto a9
ba:
	bc = cN << 2
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = k + bc
	eA = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(int64(eA) | int64(i))
	cO = S + 4
	eB = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = int32(int64(eB) | int64(i))
	cP = S + 8
	eC = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = int32(int64(eC) | int64(i))
	cQ = S + 12
	eD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = int32(int64(eD) | int64(i))
	cR = bc + 16
	if cR != 256 {
		bc = cR
		goto bd
	}
	goto bb
aX:
	at = -1
	if 32 <= C {
		goto be
	}
	cS = int32(int64(at<<(uint(C)%32)) ^ int64(at))
bf:
	au = at << (uint(bd) % 32) & cS
	be = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = k + be
	eE = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = eE | au
	cT = T + 4
	eF = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = eF | au
	cU = T + 8
	eG = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = eG | au
	cV = T + 12
	eH = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = eH | au
	cW = be + 16
	if cW != 256 {
		be = cW
		goto bg
	}
	goto aY
be:
	cS = at
	goto bf
aZ:
	D = -2147483648
	goto a0
a1:
	u = k
	cZ = cY
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = eI | D
	c0 = 4
	c1 = u + c0
	eJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = eJ | D
	c2 = u + 8
	eK = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = eK | D
	c3 = u + 12
	eL = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = eL | D
	bf = cZ + c0
	if B&60 != bf {
		u = u + 16
		cZ = bf
		goto bh
	}
	if cX == 0 {
		goto c
	}
	c4 = bf
	goto a2
ak:
	dc = 1114112
	dd = bg
	goto al
am:
	bh = 0
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = bh + c
	de = ay + 264
	eR = *(*int32)(unsafe.Add(a, uint32(de)))
	az = 3
	*(*int32)(unsafe.Add(a, uint32(de))) = eR | az
	df = ay + 268
	eS = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(df))) = eS | az
	dg = ay + 272
	eT = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = eT | az
	dh = ay + 276
	eU = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = eU | az
	di = bh + 16
	if di != 256 {
		bh = di
		goto bi
	}
	bi = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = bi + c
	dj = aA + 520
	eV = *(*int32)(unsafe.Add(a, uint32(dj)))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = eV | aB
	dk = aA + 524
	eW = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = eW | aB
	dl = aA + 528
	eX = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = eX | aB
	dm = aA + 532
	eY = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = eY | aB
	dn = bi + 16
	if dn != 128 {
		bi = dn
		goto bj
	}
	bj = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = bj + c
	do = aC + 648
	eZ = *(*int32)(unsafe.Add(a, uint32(do)))
	aD = -536879105
	aE = 8192
	*(*int32)(unsafe.Add(a, uint32(do))) = eZ&aD | aE
	dp = aC + 652
	e0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = e0&aD | aE
	dq = aC + 656
	e1 = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = e1&aD | aE
	dr = aC + 660
	e2 = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = e2&aD | aE
	ds = bj + 16
	if ds != 128 {
		bj = ds
		goto bk
	}
	goto l
	goto l
}
func Fn16130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aj, bF, ak, g, al, aG, am, aH, aI, aJ, aK, h, i, G, e, H int32
	var aL, j, k, I, aM, aN, aO, l, p, c, bG, bH, bI, aP, aQ, aR int32
	var aS, w, bJ, q, bK, aT, aU, aV, J, an, bL, K, L, aW, B, aX int32
	var aY, aZ, bM, a0, bN, a1, N, a2, ao, bO, O, P, a3, ap, x, a4 int32
	var bP, a5, bQ, Q, a6, a7, aq, bR, R, S, a8, ar, r, n, s, d int32
	var bS, bT, bU, a9, ba, bb, bc, y, bV, t, bW, bd, be, bf, T, as int32
	var bX, U, V, bg, C, bh, bi, bj, bY, bk, bZ, bl, W, bm, at, b0 int32
	var X, Y, bn, au, z, bo, b1, bp, b2, Z, bq, br, av, b3, aa, ab int32
	var bs, aw, u, f, ax, bt, b4, bu, ac, bv, b5, b6, ay, b7, bw, ad int32
	var b8, b9, ca, cb, A, bx, az, ae, by, D, o, bz, af, aA, bA, aB int32
	var cc, cd, ce, cf, aC, cg, aD, E, ch, bB, ag, bC, bD, aE, ci, ah int32
	var ai, bE, F, aF, cj, ck, cl, cm, v int32
	_, _, _, _, _, _, _, _, _ = bL, bO, bR, bX, b0, b3, ca, ci, cl
	aj = 0
	bF = m.G0
	ak = bF - 320
	m.G0 = ak
	if aj < l2 {
		goto q
	}
	if 0 <= l2 {
		v = aj
		goto b
	}
	ax = 0
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = ax + 2
	b4 = int32(*(*uint16)(unsafe.Add(b, uint32(l1+ax))))
	if b4 != 0 {
		ax = bt
		goto r
	}
	bu = (bt - 2) >> 1
	if bu == 0 {
		v = aj
		goto b
	}
	ac = bu
s:
	bv = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	if bv != 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+44))
	if ay == 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(ay)+4))
	if b7 == 0 {
		goto i
	}
	if l3 != 0 {
		goto u
	}
	bw = 25
v:
	m.StepsLeft = a - 1
	ad = Fn16056(m, ak, l0, ay, bw)
	b = m.M
	a = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(ad)+180))
	if b9 != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	ca = Fn16057(m, ad)
	b = m.M
	a = m.StepsLeft
	cb = m.ExcPending
	if cb != 0 {
		goto e
	}
i:
	A = ac
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = 1
	az = A - bx
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(l1+az<<(uint(bx)%32)))))
	if base.B2i32(ae&64512 != 56320)|base.B2i32(A < 2) != 0 {
		D = az
		o = ae
		goto j
	}
	by = int32(*(*uint16)(unsafe.Add(b, uint32(l1+A<<1-4))))
	if by&64512 != 55296 {
		D = az
		o = ae
		goto j
	}
	D = A - 2
	o = ae + by<<10 - 56613888
j:
	bz = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if bz == 0 {
		goto y
	}
	aB = bz
z:
	cc = *(*int32)(unsafe.Add(b, uint32(aB)))
	cd = *(*int32)(unsafe.Add(b, uint32(cc)+8))
	m.StepsLeft = a - 1
	ce = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, aB, o)
	b = m.M
	a = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto e
	}
	aF = ce
k:
	if aF != base.B2i32(l3 != 0) {
		v = A
		goto b
	}
	if 0 < D {
		A = D
		goto x
	}
	v = D
b:
	m.G0 = ak + 320
	m.StepsLeft = a
	return v
q:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	if g == 0 {
		ac = l2
		goto s
	}
	al = 1
	aG = l1 + l2<<(uint(al)%32)
	am = 4
	aH = g + am
	aI = g + 264
	aJ = g + 776
	aK = g + 520
	h = *(*int32)(unsafe.Add(b, uint32(g)+832))
	i = *(*int32)(unsafe.Add(b, uint32(g)+828))
	G = (h + i) >> (uint(al) % 32)
	e = *(*int32)(unsafe.Add(b, uint32(g)+848))
	H = 2
	aL = e + i<<(uint(H)%32)
	j = *(*int32)(unsafe.Add(b, uint32(g)+844))
	k = *(*int32)(unsafe.Add(b, uint32(g)+840))
	I = (j + k) >> (uint(al) % 32)
	aM = e + k<<(uint(H)%32)
	aN = e + h<<(uint(H)%32) - am
	aO = e + j<<(uint(H)%32) - am
	if l3 == 0 {
		goto A
	}
	n = aG
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	s = n - 2
	d = int32(*(*uint16)(unsafe.Add(b, uint32(s))))
	if uint32(d) <= 255 {
		goto C
	}
	if uint32(d) <= 2047 {
		goto D
	}
	if uint32((d - -8192)&65535) <= 63487 {
		goto E
	}
	if base.B2i32(s == l1)|base.B2i32(uint32(d) < 56320) == 0 {
		goto F
	}
G:
	bj = *(*int32)(unsafe.Add(b, uint32(aL)))
	bY = base.B2i32(d < bj)
	if d < bj {
		goto H
	}
	bk = h
I:
	if bY|base.B2i32(h <= i) != 0 {
		au = bk
		goto l
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(aN)))
	if base.B2i32(i == G)|base.B2i32(bZ <= d) != 0 {
		au = h
		goto l
	}
	bl = h
	W = G
	bm = i
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = *(*int32)(unsafe.Add(b, uint32(e+W<<2)))
	b0 = base.B2i32(d < at)
	if d < at {
		goto K
	}
	X = W
L:
	if d < at {
		goto M
	}
	Y = bl
N:
	bn = (X + Y) >> 1
	if X != bn {
		bl = Y
		W = bn
		bm = X
		goto J
	}
	au = Y
l:
	if au&1 != 0 {
		u = s
		goto c
	}
	f = n
a:
	v = (f - l1) >> 1
	goto b
m:
	f = l1
	goto a
A:
	l = aG
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = l - 2
	c = int32(*(*uint16)(unsafe.Add(b, uint32(p))))
	if uint32(c) <= 255 {
		goto P
	}
	if uint32(c) <= 2047 {
		goto Q
	}
	if uint32((c - -8192)&65535) <= 63487 {
		goto R
	}
	if base.B2i32(p == l1)|base.B2i32(uint32(c) < 56320) == 0 {
		goto S
	}
T:
	aZ = *(*int32)(unsafe.Add(b, uint32(aL)))
	bM = base.B2i32(c < aZ)
	if c < aZ {
		goto U
	}
	a0 = h
V:
	if bM|base.B2i32(h <= i) != 0 {
		ap = a0
		goto n
	}
	bN = *(*int32)(unsafe.Add(b, uint32(aN)))
	if base.B2i32(i == G)|base.B2i32(bN <= c) != 0 {
		ap = h
		goto n
	}
	a1 = h
	N = G
	a2 = i
W:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ao = *(*int32)(unsafe.Add(b, uint32(e+N<<2)))
	bO = base.B2i32(c < ao)
	if c < ao {
		goto X
	}
	O = N
Y:
	if c < ao {
		goto Z
	}
	P = a1
aa:
	a3 = (O + P) >> 1
	if O != a3 {
		a1 = P
		N = a3
		a2 = O
		goto W
	}
	ap = P
n:
	if ap&1 == 0 {
		r = p
		goto d
	}
	f = l
	goto a
d:
	if r != l1 {
		l = r
		goto O
	}
	goto m
P:
	bG = int32(*(*uint8)(unsafe.Add(b, uint32(c+aH))))
	if bG == 0 {
		r = p
		goto d
	}
	f = l
	goto a
Q:
	bH = *(*int32)(unsafe.Add(b, uint32(aI+c&63<<2)))
	if int32(uint32(bH)>>(uint(int32(uint32(c)>>6))%32))&1 == 0 {
		r = p
		goto d
	}
	f = l
	goto a
R:
	bI = *(*int32)(unsafe.Add(b, uint32(aK+int32(uint32(c)>>4)&252)))
	aP = int32(uint32(c) >> 12)
	aQ = int32(uint32(bI)>>(uint(aP)%32)) & 65537
	if uint32(aQ) <= 1 {
		goto ab
	}
	aR = 2
	aS = aJ + aP<<(uint(aR)%32)
	w = *(*int32)(unsafe.Add(b, uint32(aS)))
	bJ = *(*int32)(unsafe.Add(b, uint32(e+w<<(uint(aR)%32))))
	if c < bJ {
		goto ac
	}
	q = *(*int32)(unsafe.Add(b, uint32(aS)+4))
	if q <= w {
		B = q
		goto f
	}
	bK = *(*int32)(unsafe.Add(b, uint32(e+q<<2-4)))
	if bK <= c {
		B = q
		goto f
	}
	aT = (q + w) >> 1
	if aT == w {
		B = q
		goto f
	}
	aU = q
	aV = w
	J = aT
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = *(*int32)(unsafe.Add(b, uint32(e+J<<2)))
	bL = base.B2i32(c < an)
	if c < an {
		goto ae
	}
	K = J
af:
	if c < an {
		goto ag
	}
	L = aU
ah:
	aW = (K + L) >> 1
	if K != aW {
		aU = L
		aV = K
		J = aW
		goto ad
	}
	B = L
f:
	if B&1 == 0 {
		r = p
		goto d
	}
	f = l
	goto a
ab:
	if aQ == 0 {
		r = p
		goto d
	}
	f = l
	goto a
ac:
	B = w
	goto f
ae:
	K = aV
	goto af
ag:
	L = J
	goto ah
ai:
	x = c + aY<<10 - 56613888
	a4 = *(*int32)(unsafe.Add(b, uint32(aM)))
	bP = base.B2i32(x < a4)
	if x < a4 {
		goto aj
	}
	a5 = j
ak:
	if bP|base.B2i32(j <= k) != 0 {
		ar = a5
		goto o
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(aO)))
	if base.B2i32(k == I)|base.B2i32(bQ <= x) != 0 {
		ar = j
		goto o
	}
	Q = I
	a6 = k
	a7 = j
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aq = *(*int32)(unsafe.Add(b, uint32(e+Q<<2)))
	bR = base.B2i32(x < aq)
	if x < aq {
		goto am
	}
	R = Q
an:
	if x < aq {
		goto ao
	}
	S = a7
ap:
	a8 = (R + S) >> 1
	if R != a8 {
		Q = a8
		a6 = R
		a7 = S
		goto al
	}
	ar = S
o:
	if ar&1 != 0 {
		f = l
		goto a
	}
	r = aX
	goto d
S:
	aX = l - 4
	aY = int32(*(*uint16)(unsafe.Add(b, uint32(aX))))
	if 64511 < uint32((aY+9216)&65535) {
		goto ai
	}
	goto T
U:
	a0 = i
	goto V
X:
	O = a2
	goto Y
Z:
	P = N
	goto aa
aj:
	a5 = k
	goto ak
am:
	R = a6
	goto an
ao:
	S = Q
	goto ap
c:
	if u != l1 {
		n = u
		goto B
	}
	goto m
C:
	bS = int32(*(*uint8)(unsafe.Add(b, uint32(d+aH))))
	if bS != 0 {
		u = s
		goto c
	}
	f = n
	goto a
D:
	bT = *(*int32)(unsafe.Add(b, uint32(aI+d&63<<2)))
	if int32(uint32(bT)>>(uint(int32(uint32(d)>>6))%32))&1 != 0 {
		u = s
		goto c
	}
	f = n
	goto a
E:
	bU = *(*int32)(unsafe.Add(b, uint32(aK+int32(uint32(d)>>4)&252)))
	a9 = int32(uint32(d) >> 12)
	ba = int32(uint32(bU)>>(uint(a9)%32)) & 65537
	if uint32(ba) <= 1 {
		goto aq
	}
	bb = 2
	bc = aJ + a9<<(uint(bb)%32)
	y = *(*int32)(unsafe.Add(b, uint32(bc)))
	bV = *(*int32)(unsafe.Add(b, uint32(e+y<<(uint(bb)%32))))
	if d < bV {
		goto ar
	}
	t = *(*int32)(unsafe.Add(b, uint32(bc)+4))
	if t <= y {
		C = t
		goto g
	}
	bW = *(*int32)(unsafe.Add(b, uint32(e+t<<2-4)))
	if bW <= d {
		C = t
		goto g
	}
	bd = (t + y) >> 1
	if bd == y {
		C = t
		goto g
	}
	be = t
	bf = y
	T = bd
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = *(*int32)(unsafe.Add(b, uint32(e+T<<2)))
	bX = base.B2i32(d < as)
	if d < as {
		goto at
	}
	U = T
au:
	if d < as {
		goto av
	}
	V = be
aw:
	bg = (U + V) >> 1
	if U != bg {
		be = V
		bf = U
		T = bg
		goto as
	}
	C = V
g:
	if C&1 != 0 {
		u = s
		goto c
	}
	f = n
	goto a
aq:
	if ba != 0 {
		u = s
		goto c
	}
	f = n
	goto a
ar:
	C = y
	goto g
at:
	U = bf
	goto au
av:
	V = T
	goto aw
ax:
	z = d + bi<<10 - 56613888
	bo = *(*int32)(unsafe.Add(b, uint32(aM)))
	b1 = base.B2i32(z < bo)
	if z < bo {
		goto ay
	}
	bp = j
az:
	if b1|base.B2i32(j <= k) != 0 {
		aw = bp
		goto p
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(aO)))
	if base.B2i32(k == I)|base.B2i32(b2 <= z) != 0 {
		aw = j
		goto p
	}
	Z = I
	bq = k
	br = j
aA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = *(*int32)(unsafe.Add(b, uint32(e+Z<<2)))
	b3 = base.B2i32(z < av)
	if z < av {
		goto aB
	}
	aa = Z
aC:
	if z < av {
		goto aD
	}
	ab = br
aE:
	bs = (aa + ab) >> 1
	if aa != bs {
		Z = bs
		bq = aa
		br = ab
		goto aA
	}
	aw = ab
p:
	if aw&1 == 0 {
		f = n
		goto a
	}
	u = bh
	goto c
F:
	bh = n - 4
	bi = int32(*(*uint16)(unsafe.Add(b, uint32(bh))))
	if 64511 < uint32((bi+9216)&65535) {
		goto ax
	}
	goto G
H:
	bk = i
	goto I
K:
	X = bm
	goto L
M:
	Y = W
	goto N
ay:
	bp = k
	goto az
aB:
	aa = bq
	goto aC
aD:
	ab = Z
	goto aE
t:
	m.StepsLeft = a - 1
	b5 = Fn16059(m, bv, l1, ac, l3)
	b = m.M
	a = m.StepsLeft
	b6 = m.ExcPending
	if b6 == 0 {
		v = b5
		goto b
	}
e:
	m.StepsLeft = a
	return 0
w:
	m.StepsLeft = a - 1
	cj = Fn16059(m, ad, l1, ac, l3)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	cl = Fn16057(m, ad)
	b = m.M
	a = m.StepsLeft
	cm = m.ExcPending
	if cm != 0 {
		goto e
	}
	v = cj
	goto b
u:
	bw = 26
	goto v
aF:
	if 1114111 < o {
		aF = 0
		goto k
	}
	aC = *(*int32)(unsafe.Add(b, uint32(af)+8))
	cg = *(*int32)(unsafe.Add(b, uint32(aC)))
	if o < cg {
		F = 0
		goto h
	}
	aD = *(*int32)(unsafe.Add(b, uint32(af)+16))
	E = aD - 1
	if aD < 2 {
		F = E
		goto h
	}
	ch = *(*int32)(unsafe.Add(b, uint32(aC+aD<<2-8)))
	if ch <= o {
		F = E
		goto h
	}
	bB = int32(uint32(E) >> 1)
	if bB == 0 {
		F = E
		goto h
	}
	ag = bB
	bC = 0
	bD = E
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aE = *(*int32)(unsafe.Add(b, uint32(aC+ag<<2)))
	ci = base.B2i32(o < aE)
	if o < aE {
		goto aH
	}
	ah = ag
aI:
	if o < aE {
		goto aJ
	}
	ai = bD
aK:
	bE = int32(uint32(ah+ai) >> 1)
	if ah != bE {
		ag = bE
		bC = ah
		bD = ai
		goto aG
	}
	F = ai
h:
	aF = F & 1
	goto k
y:
	af = l0
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aA = *(*int32)(unsafe.Add(b, uint32(af)+48))
	if aA == 0 {
		goto aF
	}
	bA = *(*int32)(unsafe.Add(b, uint32(aA)+28))
	if bA == 0 {
		af = aA + 4
		goto aL
	}
	aB = bA
	goto z
aH:
	ah = bC
	goto aI
aJ:
	ai = ag
	goto aK
}
func Fn16131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bw, Z, d, c, aa, aC, ab, ac, aD, bx, aE, ad, aF, ae, af int32
	var aG, by, aH, ag, aI, ah, ai, aj, aJ, r, ak, aK, al, aL, bz, aM int32
	var am, bA, bB, aN, bC, aO, g, h, aP, w, J, x, aQ, bD, an, aR int32
	var y, aS, bE, ao, aT, n, f, aU, ap, bF, z, bG, aV, bH, aq, aW int32
	var A, ar, aX, aY, s, bI, o, bJ, aZ, a0, a1, K, as, bK, L, N int32
	var a2, B, bL, a3, bM, a4, a5, p, C, at, t, bN, bO, a6, a7, a8 int32
	var O, au, bP, P, Q, a9, D, bQ, ba, bR, bb, bS, bT, u, E, j int32
	var bc, l, bd, bU, bV, av, bW, be, R, bX, bY, bZ, b0, F, k, v int32
	var S, bf, b1, bg, bh, b2, bi, T, b3, bj, bk, bl, bm, bn, U, bo int32
	var b4, bp, i, e, bq, V, aw, br, ax, b5, b6, b7, b8, ay, b9, az int32
	var G, ca, bs, W, bt, bu, aA, cb, X, Y, bv, H, aB, cc, cd, ce int32
	var cf, q int32
	_, _, _, _, _ = bK, bP, bZ, cb, ce
	I = 0
	bw = m.G0
	Z = bw - 320
	m.G0 = Z
	if I < l2 {
		goto p
	}
	if 0 <= l2 {
		q = I
		goto e
	}
	m.StepsLeft = b - 1
	bc = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		q = I
		goto e
	}
	l = bc
q:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bd != 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if av == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bW == 0 {
		goto m
	}
	if l3 != 0 {
		goto s
	}
	be = 37
t:
	m.StepsLeft = b - 1
	R = Fn16056(m, Z, l0, av, be)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)+184))
	if bY != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	bZ = Fn16057(m, R)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto g
	}
m:
	F = I
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = F + 1
	v = int32(*(*int8)(unsafe.Add(a, uint32(l1+F))))
	S = v & 255
	if 0 <= v {
		i = k
		e = S
		goto b
	}
	if l == k {
		goto k
	}
	if 4294967264 <= uint32(v) {
		goto w
	}
	if uint32(v) < 4294967234 {
		goto x
	}
	U = k
	bo = S & 31
y:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+U))))
	bp = (b4 ^ -128) & 255
	if 63 < uint32(bp) {
		goto z
	}
	i = U + 1
	e = bo<<6 | bp
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bq == 0 {
		goto A
	}
	ax = bq
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	m.StepsLeft = b - 1
	b7 = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, ax, e)
	a = m.M
	b = m.StepsLeft
	b8 = m.ExcPending
	if b8 != 0 {
		goto g
	}
	aB = b7
n:
	if aB != base.B2i32(l3 != 0) {
		q = F
		goto e
	}
	if i < l {
		F = i
		goto v
	}
	q = i
e:
	m.G0 = Z + 320
	m.StepsLeft = b
	return q
p:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d == 0 {
		l = l2
		goto q
	}
	c = l1 + l2
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if 0 <= aa {
		goto C
	}
	ai = l1
	aj = l2
D:
	aJ = 0
	r = base.B2i32(l3 != aJ)
	ak = c - 1
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if aJ <= aK {
		goto E
	}
	if uint32(aK) <= 4294967231 {
		goto F
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(d)+260)))
	if bC == r {
		goto G
	}
	aO = ak
H:
	g = ak
	h = aO
c:
	if uint32(g) <= uint32(ai) {
		j = h
		goto a
	}
	aP = d + 4
	w = ai
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if J < 0 {
		n = J
		f = w
		goto o
	}
	if l3 == 0 {
		goto J
	}
	x = w + 1
	aQ = J
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aQ&255))))
	if bD == 0 {
		goto L
	}
	if g == x {
		j = h
		goto a
	}
	an = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	aR = x + 1
	if 0 <= an {
		x = aR
		aQ = an
		goto K
	}
	n = an
	f = aR - 1
o:
	aU = n & 255
	ap = f + 1
	if 4294967264 <= uint32(n) {
		goto M
	}
	if uint32(n) < 4294967232 {
		goto d
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bb = (bR ^ -128) & 255
	if 63 < uint32(bb) {
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d+264+bb<<2)))
	if (int32(uint32(bS)>>(uint(aU)%32))^base.B2i32(l3 != 0))&1 != 0 {
		u = f
		goto f
	}
	E = f + 2
l:
	if uint32(E) < uint32(g) {
		w = E
		goto I
	}
	j = h
a:
	q = j - l1
	goto e
C:
	aC = d + 4
	if l3 != 0 {
		goto N
	}
	ae = l2 - 1
	af = l1
	aG = aa
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aC+aG&255))))
	if by != 0 {
		j = af
		goto a
	}
	if ae == 0 {
		j = c
		goto a
	}
	aH = 1
	ag = af + aH
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if 0 <= aI {
		ae = ae - aH
		af = ag
		aG = aI
		goto O
	}
	ah = ag
P:
	ai = ah
	aj = c - ah
	goto D
N:
	ab = l2 - 1
	ac = l1
	aD = aa
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aC+aD&255))))
	if bx == 0 {
		j = ac
		goto a
	}
	if ab == 0 {
		j = c
		goto a
	}
	aE = 1
	ad = ac + aE
	aF = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if 0 <= aF {
		ab = ab - aE
		ac = ad
		aD = aF
		goto Q
	}
	ah = ad
	goto P
E:
	g = c
	h = c
	goto c
F:
	if aj < 2 {
		goto R
	}
	al = c - 2
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if 224 <= uint32(aL) {
		goto S
	}
	if -65 < base.I32_extend8_s(aL) {
		goto T
	}
	if aj == 2 {
		goto U
	}
	am = c - 3
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(bA) < 240 {
		goto V
	}
	bB = int32(*(*int8)(unsafe.Add(a, uint32(d)+260)))
	if bB == r {
		goto W
	}
	aN = am
X:
	g = am
	h = aN
	goto c
R:
	g = c
	h = c
	goto c
S:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(d)+260)))
	if bz == r {
		goto Y
	}
	aM = al
Z:
	g = al
	h = aM
	goto c
Y:
	aM = c
	goto Z
T:
	g = c
	h = c
	goto c
U:
	g = c
	h = c
	goto c
V:
	g = c
	h = c
	goto c
W:
	aN = c
	goto X
G:
	aO = c
	goto H
f:
	j = u
	goto a
aa:
	u = y - 1
	goto f
J:
	y = w + 1
	aS = J
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aS&255))))
	if bE != 0 {
		goto aa
	}
	if g != y {
		goto ac
	}
	j = h
	goto a
L:
	j = x - 1
	goto a
ad:
	n = ao
	f = aT - 1
	goto o
ac:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	aT = y + 1
	if ao < 0 {
		goto ad
	}
	y = aT
	aS = ao
	goto ab
d:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(d)+260)))
	if bT == r {
		E = ap
		goto l
	}
	u = f
	goto f
M:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	z = bF ^ 128
	if uint32(n) <= 4294967279 {
		goto ae
	}
	if 63 < uint32(z) {
		goto d
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	a3 = bL ^ 128
	if 63 < uint32(a3) {
		goto d
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	a4 = (bM ^ -128) & 255
	if 63 < uint32(a4) {
		goto d
	}
	a5 = aU<<18 + z<<12
	if uint32(a5-62980096) <= 1048575 {
		goto af
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+260)))
	ba = bQ
ag:
	if base.I32_extend8_s(ba) != r {
		u = f
		goto f
	}
	E = f + 4
	goto l
ae:
	if 63 < uint32(z) {
		goto d
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aV = bG ^ 128
	if 63 < uint32(aV) {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+520+z<<2)))
	aq = n & 15
	aW = int32(uint32(bH)>>(uint(aq)%32)) & 65537
	if uint32(aW) <= 1 {
		goto ah
	}
	A = z<<6 | aq<<12 | aV
	ar = *(*int32)(unsafe.Add(a, uint32(d)+848))
	aX = 2
	aY = d + 776 + aq<<(uint(aX)%32)
	s = *(*int32)(unsafe.Add(a, uint32(aY)))
	bI = *(*int32)(unsafe.Add(a, uint32(ar+s<<(uint(aX)%32))))
	if A < bI {
		goto ai
	}
	o = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if o <= s {
		B = o
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ar+o<<2-4)))
	if bJ <= A {
		B = o
		goto h
	}
	aZ = (s + o) >> 1
	if aZ == s {
		B = o
		goto h
	}
	a0 = s
	a1 = o
	K = aZ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar+K<<2)))
	bK = base.B2i32(A < as)
	if A < as {
		goto ak
	}
	L = K
al:
	if A < as {
		goto am
	}
	N = a1
an:
	a2 = (L + N) >> 1
	if L != a2 {
		a0 = L
		a1 = N
		K = a2
		goto aj
	}
	B = N
h:
	if (base.B2i32(l3 != 0)^B)&1 != 0 {
		u = f
		goto f
	}
ao:
	E = f + 3
	goto l
ah:
	if aW == r {
		goto ao
	}
	u = f
	goto f
ai:
	B = s
	goto h
ak:
	L = a0
	goto al
am:
	N = K
	goto an
af:
	p = *(*int32)(unsafe.Add(a, uint32(d)+844))
	C = a5 - 62914560 | (a3<<6 | a4)
	at = *(*int32)(unsafe.Add(a, uint32(d)+848))
	t = *(*int32)(unsafe.Add(a, uint32(d)+840))
	bN = *(*int32)(unsafe.Add(a, uint32(at+t<<2)))
	if C < bN {
		goto ap
	}
	if p <= t {
		D = p
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(at+p<<2-4)))
	if bO <= C {
		D = p
		goto i
	}
	a6 = (t + p) >> 1
	if a6 == t {
		D = p
		goto i
	}
	a7 = t
	a8 = p
	O = a6
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(at+O<<2)))
	bP = base.B2i32(C < au)
	if C < au {
		goto ar
	}
	P = O
as:
	if C < au {
		goto at
	}
	Q = a8
au:
	a9 = (P + Q) >> 1
	if P != a9 {
		a7 = P
		a8 = Q
		O = a9
		goto aq
	}
	D = Q
i:
	ba = D & 1
	goto ag
ap:
	D = t
	goto i
ar:
	P = a7
	goto as
at:
	Q = O
	goto au
r:
	m.StepsLeft = b - 1
	bU = Fn16060(m, bd, l1, l, l3)
	a = m.M
	b = m.StepsLeft
	bV = m.ExcPending
	if bV == 0 {
		q = bU
		goto e
	}
g:
	m.StepsLeft = b
	return 0
u:
	m.StepsLeft = b - 1
	cc = Fn16060(m, R, l1, l, l3)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ce = Fn16057(m, R)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto g
	}
	q = cc
	goto e
s:
	be = 38
	goto t
k:
	i = l
	e = 65533
	goto b
w:
	if uint32(v) <= 4294967279 {
		goto av
	}
	if 4294967284 < uint32(v) {
		goto aw
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bh)>>4))+uint32(_consts[82]))))
	bi = S - 240
	if int32(uint32(b2)>>(uint(bi)%32))&1 == 0 {
		goto ax
	}
	T = F + 2
	if T == l {
		goto k
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+T))))
	bj = b3 ^ -128
	if 63 < uint32(bj&255) {
		goto ay
	}
	bk = bj
	bl = T
	bm = bh&63 | bi<<6
az:
	bn = bl + 1
	if bn == l {
		goto k
	}
	U = bn
	bo = bk&255 | bm<<6
	goto y
av:
	bf = S & 15
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[80]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+k))))
	if int32(uint32(b1)>>(uint(int32(uint32(bg)>>5))%32))&1 != 0 {
		bk = bg & 63
		bl = k
		bm = bf
		goto az
	}
	i = k
	e = 65533
	goto b
aw:
	i = k
	e = 65533
	goto b
ax:
	i = k
	e = 65533
	goto b
ay:
	i = T
	e = 65533
	goto b
x:
	i = k
	e = 65533
	goto b
z:
	i = U
	e = 65533
	goto b
aA:
	if 1114111 < e {
		aB = 0
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(V)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if e < b9 {
		H = 0
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(V)+16))
	G = az - 1
	if az < 2 {
		H = G
		goto j
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ay+az<<2-8)))
	if ca <= e {
		H = G
		goto j
	}
	bs = int32(uint32(G) >> 1)
	if bs == 0 {
		H = G
		goto j
	}
	W = bs
	bt = G
	bu = 0
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ay+W<<2)))
	cb = base.B2i32(e < aA)
	if e < aA {
		goto aC
	}
	X = W
aD:
	if e < aA {
		goto aE
	}
	Y = bt
aF:
	bv = int32(uint32(X+Y) >> 1)
	if X != bv {
		W = bv
		bt = Y
		bu = X
		goto aB
	}
	H = Y
j:
	aB = H & 1
	goto n
A:
	V = l0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(V)+48))
	if aw == 0 {
		goto aA
	}
	br = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	if br == 0 {
		V = aw + 4
		goto aG
	}
	ax = br
	goto B
aC:
	X = bu
	goto aD
aE:
	Y = W
	goto aF
}
func Fn16132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, bw, p, f, bx, q, ax, ay, H, v, az, I, aA, w, by, aB int32
	var af, aC, x, bz, aD, ag, ah, aE, y, aF, r, z, J, K, d, aG int32
	var aH, aI, bA, aJ, L, i, aK, bB, A, aL, aM, aN, aO, bC, aP, aQ int32
	var bD, aR, aS, N, aT, ai, c, bE, aU, aV, aj, aW, aX, s, bF, j int32
	var bG, aY, aZ, a0, O, ak, bH, P, Q, a1, B, al, t, bI, k, bJ int32
	var a2, a3, a4, R, am, bK, S, T, a5, C, bL, a6, a7, g, a8, U int32
	var a9, bM, bN, an, bO, ba, V, bP, bQ, bR, bS, ao, bb, l, u, W int32
	var X, e, bc, bd, be, bT, bf, Y, n, bg, bU, D, bh, bi, bj, bk int32
	var bV, bl, bm, bW, bn, bo, Z, bp, ap, E, h, bq, aa, aq, br, ar int32
	var bX, bY, bZ, b0, as, b1, at, F, b2, bs, ab, bt, bu, au, b3, ac int32
	var ad, bv, G, av, aw, b4, b5, b6, b7, o int32
	_, _, _, _, _ = bH, bK, bR, b3, b6
	ae = 0
	bw = m.G0
	p = bw - 336
	m.G0 = p
	if ae < l2 {
		goto t
	}
	if 0 <= l2 {
		o = ae
		goto d
	}
	m.StepsLeft = b - 1
	a8 = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		o = ae
		goto d
	}
	U = a8
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a9 != 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if an == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bO == 0 {
		goto n
	}
	if l3 != 0 {
		goto w
	}
	ba = 21
x:
	m.StepsLeft = b - 1
	V = Fn16056(m, p+12, l0, an, ba)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V)+184))
	if bQ != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	bR = Fn16057(m, V)
	a = m.M
	b = m.StepsLeft
	bS = m.ExcPending
	if bS != 0 {
		goto e
	}
n:
	ao = U
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = ao - 1
	*(*int32)(unsafe.Add(a, uint32(p)+332)) = bb
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bb))))
	if base.I32_extend8_s(l) < 0 {
		goto A
	}
	h = l
B:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bq == 0 {
		goto C
	}
	ar = bq
D:
	bX = *(*int32)(unsafe.Add(a, uint32(ar)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	m.StepsLeft = b - 1
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, ar, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto e
	}
	av = bZ
o:
	if av != base.B2i32(l3 != 0) {
		o = ao
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)+332))
	if 0 < aw {
		ao = aw
		goto z
	}
	o = aw
d:
	m.G0 = p + 336
	m.StepsLeft = b
	return o
t:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		U = l2
		goto u
	}
	bx = m.G0
	q = bx - 16
	m.G0 = q
	ax = l1 - 2
	ay = f + 4
	H = base.B2i32(l3 != 0)
	v = l2
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = v - 1
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = az
	I = int32(*(*int8)(unsafe.Add(a, uint32(az+l1))))
	if I < 0 {
		goto F
	}
	if l3 != 0 {
		goto G
	}
	aC = I
	x = v
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ay+aC&255))))
	if bz != 0 {
		goto I
	}
	if x != 1 {
		goto J
	}
	g = 0
c:
	m.G0 = q + 16
	o = g
	goto d
p:
	r = q + 12
	z = aF & 255
	if z&192 != 128 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J <= 0 {
		goto a
	}
	K = J - 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1+K))))
	if uint32((d+62)&255) <= 50 {
		goto K
	}
	if base.B2i32(K <= 0)|base.B2i32(-65 < base.I32_extend8_s(d)) != 0 {
		goto a
	}
	aJ = z & 63
	L = J - 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+L))))
	if uint32((i+32)&255) <= 20 {
		goto L
	}
	if base.B2i32(L <= 0)|base.B2i32(-65 < base.I32_extend8_s(i)) != 0 {
		goto a
	}
	aP = J - 3
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aP))))
	if 4 < uint32((aQ+16)&255) {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>4))+uint32(_consts[79]))))
	aR = aQ & 7
	if int32(uint32(bD)>>(uint(aR)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	aS = i<<12&258048 | aR<<18
	N = aS | (d<<6&4032 | aJ)
	aT = 65534
	if base.B2i32(uint32(N) < 64976)|1|(base.B2i32(N&aT != aT)|base.B2i32(1114111 < uint32(aS)))&base.B2i32(65008 <= uint32(N)) != 0 {
		ai = N
		goto k
	}
	c = 1114111
f:
	if 2048 <= c {
		goto M
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f+264+c&63<<2)))
	if (H^int32(uint32(bL)>>(uint(c>>6)%32)))&1 != 0 {
		g = y
		goto c
	}
l:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if a6 < a7 {
		v = a7
		goto E
	}
	g = a6
	goto c
F:
	y = v
	aF = I
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ah - 1
	y = ah
	aF = aE
	goto p
G:
	aA = I
	w = v
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ay+aA&255))))
	if by == 0 {
		goto O
	}
	if w == 1 {
		goto P
	}
	aB = w - 1
	af = int32(*(*int8)(unsafe.Add(a, uint32(w+ax))))
	if 0 <= af {
		aA = af
		w = aB
		goto N
	}
	ah = aB
	aE = af
	goto q
O:
	g = w
	goto c
P:
	g = 0
	goto c
I:
	g = x
	goto c
J:
	aD = x - 1
	ag = int32(*(*int8)(unsafe.Add(a, uint32(x+ax))))
	if ag < 0 {
		ah = aD
		aE = ag
		goto q
	}
	aC = ag
	x = aD
	goto H
r:
	c = 65533
	goto f
k:
	c = ai
	goto f
Q:
	ai = 65533
	goto k
a:
	goto Q
K:
	if uint32(d) <= 223 {
		goto R
	}
	if uint32(d) <= 239 {
		goto S
	}
	aH = d & 7
	aI = int32(uint32(z)>>4)&11 + 11519472
T:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if int32(uint32(bA)>>(uint(aH)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	goto r
R:
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	c = z&63 | d<<6 - 12288
	goto f
S:
	aG = 5
	aH = int32(uint32(z)>>(uint(aG)%32)) & aG
	aI = d&15 + 8957455
	goto T
L:
	if uint32(i) <= 239 {
		goto U
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[79]))))
	if int32(uint32(bC)>>(uint(i&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	goto r
U:
	aK = i & 15
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[80]))))
	if int32(uint32(bB)>>(uint(int32(uint32(d)>>5))%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	A = d<<6&4032 | aK<<12 | aJ
	if base.B2i32(uint32(A) < 64976)|1 != 0 {
		ai = A
		goto k
	}
	aL = 65535
	aM = 65534
	if A&aM == aM {
		goto V
	}
	aN = A
W:
	if uint32(A) < 65008 {
		goto X
	}
	aO = aN
Y:
	c = aO
	goto f
V:
	aN = aL
	goto W
X:
	aO = aL
	goto Y
M:
	if uint32(c) <= 65535 {
		goto Z
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+848))
	t = *(*int32)(unsafe.Add(a, uint32(f)+840))
	bI = *(*int32)(unsafe.Add(a, uint32(al+t<<2)))
	if c < bI {
		goto aa
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+844))
	if k <= t {
		C = k
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(al+k<<2-4)))
	if bJ <= c {
		C = k
		goto g
	}
	a2 = (t + k) >> 1
	if a2 == t {
		C = k
		goto g
	}
	a3 = t
	a4 = k
	R = a2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al+R<<2)))
	bK = base.B2i32(c < am)
	if c < am {
		goto ac
	}
	S = R
ad:
	if c < am {
		goto ae
	}
	T = a4
af:
	a5 = (S + T) >> 1
	if S != a5 {
		a3 = S
		a4 = T
		R = a5
		goto ab
	}
	C = T
g:
	if (C^H)&1 == 0 {
		goto l
	}
	g = y
	goto c
Z:
	bE = *(*int32)(unsafe.Add(a, uint32(f+520+int32(uint32(c)>>4)&252)))
	aU = int32(uint32(c) >> 12)
	aV = int32(uint32(bE)>>(uint(aU)%32)) & 65537
	if uint32(aV) <= 1 {
		goto ag
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+848))
	aW = 2
	aX = f + 776 + aU<<(uint(aW)%32)
	s = *(*int32)(unsafe.Add(a, uint32(aX)))
	bF = *(*int32)(unsafe.Add(a, uint32(aj+s<<(uint(aW)%32))))
	if c < bF {
		goto ah
	}
	j = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if j <= s {
		B = j
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aj+j<<2-4)))
	if bG <= c {
		B = j
		goto h
	}
	aY = (s + j) >> 1
	if aY == s {
		B = j
		goto h
	}
	aZ = s
	a0 = j
	O = aY
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj+O<<2)))
	bH = base.B2i32(c < ak)
	if c < ak {
		goto aj
	}
	P = O
ak:
	if c < ak {
		goto al
	}
	Q = a0
am:
	a1 = (P + Q) >> 1
	if P != a1 {
		aZ = P
		a0 = Q
		O = a1
		goto ai
	}
	B = Q
h:
	if (B^H)&1 == 0 {
		goto l
	}
	g = y
	goto c
ag:
	if aV == H {
		goto l
	}
	g = y
	goto c
ah:
	B = s
	goto h
aj:
	P = aZ
	goto ak
al:
	Q = O
	goto am
aa:
	C = t
	goto g
ac:
	S = a3
	goto ad
ae:
	T = R
	goto af
v:
	m.StepsLeft = b - 1
	bM = Fn16062(m, a9, l1, U, l3)
	a = m.M
	b = m.StepsLeft
	bN = m.ExcPending
	if bN == 0 {
		o = bM
		goto d
	}
e:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	b4 = Fn16062(m, V, l1, U, l3)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	b6 = Fn16057(m, V)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto e
	}
	o = b4
	goto d
w:
	ba = 22
	goto x
A:
	u = p + 332
	if l&192 != 128 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if W <= 0 {
		goto b
	}
	X = W - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+X))))
	if uint32((e+62)&255) <= 50 {
		goto an
	}
	if base.B2i32(X <= 0)|base.B2i32(-65 < base.I32_extend8_s(e)) != 0 {
		goto b
	}
	bf = l & 63
	Y = W - 2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Y))))
	if uint32((n+32)&255) <= 20 {
		goto ao
	}
	if base.B2i32(Y <= 0)|base.B2i32(-65 < base.I32_extend8_s(n)) != 0 {
		goto b
	}
	bl = W - 3
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bl))))
	if 4 < uint32((bm+16)&255) {
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[79]))))
	bn = bm & 7
	if int32(uint32(bW)>>(uint(bn)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	bo = n<<12&258048 | bn<<18
	Z = bo | (e<<6&4032 | bf)
	bp = 65534
	if base.B2i32(uint32(Z) < 64976)|1|(base.B2i32(Z&bp != bp)|base.B2i32(1114111 < uint32(bo)))&base.B2i32(65008 <= uint32(Z)) != 0 {
		ap = Z
		goto m
	}
	E = 1114111
i:
	h = E
	goto B
s:
	E = 65533
	goto i
m:
	E = ap
	goto i
ap:
	ap = 65533
	goto m
b:
	goto ap
an:
	if uint32(e) <= 223 {
		goto aq
	}
	if uint32(e) <= 239 {
		goto ar
	}
	bd = e & 7
	be = int32(uint32(l)>>4)&11 + 11519472
as:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if int32(uint32(bT)>>(uint(bd)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	goto s
aq:
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	E = l&63 | e<<6 - 12288
	goto i
ar:
	bc = 5
	bd = int32(uint32(l)>>(uint(bc)%32)) & bc
	be = e&15 + 8957455
	goto as
ao:
	if uint32(n) <= 239 {
		goto at
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[79]))))
	if int32(uint32(bV)>>(uint(n&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	goto s
at:
	bg = n & 15
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[80]))))
	if int32(uint32(bU)>>(uint(int32(uint32(e)>>5))%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	D = e<<6&4032 | bg<<12 | bf
	if base.B2i32(uint32(D) < 64976)|1 != 0 {
		ap = D
		goto m
	}
	bh = 65535
	bi = 65534
	if D&bi == bi {
		goto au
	}
	bj = D
av:
	if uint32(D) < 65008 {
		goto aw
	}
	bk = bj
ax:
	E = bk
	goto i
au:
	bj = bh
	goto av
aw:
	bk = bh
	goto ax
ay:
	if 1114111 < h {
		av = 0
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if h < b1 {
		G = 0
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	F = at - 1
	if at < 2 {
		G = F
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(as+at<<2-8)))
	if b2 <= h {
		G = F
		goto j
	}
	bs = int32(uint32(F) >> 1)
	if bs == 0 {
		G = F
		goto j
	}
	ab = bs
	bt = 0
	bu = F
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(as+ab<<2)))
	b3 = base.B2i32(h < au)
	if h < au {
		goto aA
	}
	ac = ab
aB:
	if h < au {
		goto aC
	}
	ad = bu
aD:
	bv = int32(uint32(ac+ad) >> 1)
	if ac != bv {
		ab = bv
		bt = ac
		bu = ad
		goto az
	}
	G = ad
j:
	av = G & 1
	goto o
C:
	aa = l0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	if aq == 0 {
		goto ay
	}
	br = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	if br == 0 {
		aa = aq + 4
		goto aE
	}
	ar = br
	goto D
aA:
	ac = bt
	goto aB
aC:
	ad = ab
	goto aD
}
func Fn22346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(al&63)+uint32(_consts[83]))))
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
	am = 8786709
	an = 0
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = int32(*(*int8)(unsafe.Add(a, uint32(am)+1)))
	lO = int32(*(*int8)(unsafe.Add(a, uint32(am)+2)))
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(lO<<1)+uint32(_consts[84]))))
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
	lq = Fn22358(m, l0)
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
	uq = Fn21369(m, x)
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
	lJ = Fn21370(m, x, 1)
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
	mt = Fn22360(m, s, l3, 1)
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
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[85]))))
	if cH == fP {
		goto ba
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[86]))))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[86]))))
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
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[87]))))
	if lU&fy|base.B2i32(fz == 84) != 0 {
		fx = bb
		goto bf
	}
	m.StepsLeft = b - 1
	lV = Fn22360(m, bb, l3, 1)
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
	mJ = Fn21580(m, s, c+168)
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
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[88]))))
	if cI == fV {
		goto bw
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[86]))))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+uint32(_consts[86]))))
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
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[89]))))
	if cJ == fW {
		goto by
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[86]))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[86]))))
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
	mu = Fn22358(m, l0)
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
	mO = Fn22358(m, l0)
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
	nc = Fn21476(m, aP, 1)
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
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))))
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
	m8 = Fn21370(m, ar, 1)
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
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[90]))))
	if ed == kM {
		goto b1
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[86]))))
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(kM)+uint32(_consts[86]))))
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
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[91]))))
	if ee == kN {
		goto b3
	}
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[86]))))
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+uint32(_consts[86]))))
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
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[92]))))
	if ef == kO {
		goto b5
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(ef)+uint32(_consts[86]))))
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(kO)+uint32(_consts[86]))))
	if tW != tX {
		d = f
		goto a
	}
b6:
	ci = ci + 1
	goto b4
f:
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(tF)+uint32(_consts[86]))))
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
		q = 9013399
		goto f
	}
	if d5&223 != 68 {
		goto b9
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if d6 == 0 {
		p = B
		q = 9013400
		goto f
	}
	if d6 != 32 {
		goto ca
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if d7 == 0 {
		p = B
		q = 9013401
		goto f
	}
	if d7&223 != 79 {
		goto cb
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if d8 == 0 {
		p = B
		q = 9013402
		goto f
	}
	if d8&223 != 70 {
		goto cc
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if d9 == 0 {
		p = B
		q = 9013403
		goto f
	}
	if d9 == 32 {
		goto as
	}
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[86]))))
	p = tE
	q = 9013403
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
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[93]))))
	if d1 == kh {
		goto ce
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[86]))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(kh)+uint32(_consts[86]))))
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
	sl = Fn21580(m, jQ, c+168)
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
	ke = Fn23705(m, jQ, kd)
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
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(sj)+uint32(_consts[86]))))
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
		n = 9011305
		goto e
	}
	if dQ&223 != 69 {
		goto cz
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if dR == 0 {
		l = w
		n = 9011306
		goto e
	}
	if dR&223 != 75 {
		goto cA
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dS == 0 {
		l = w
		n = 9011307
		goto e
	}
	if dS&223 != 68 {
		goto cB
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if dT == 0 {
		l = w
		n = 9011308
		goto e
	}
	if dT&223 != 65 {
		goto cC
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if dU == 0 {
		l = w
		n = 9011309
		goto e
	}
	if dU&223 != 89 {
		goto cD
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if dV == 0 {
		l = w
		n = 9011310
		goto e
	}
	if dV == 32 {
		goto aw
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[86]))))
	l = si
	n = 9011310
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
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[90]))))
	if dN == jN {
		goto cM
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[86]))))
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+uint32(_consts[86]))))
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
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[91]))))
	if dO == jO {
		goto cO
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[86]))))
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+uint32(_consts[86]))))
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
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[92]))))
	if dP == jP {
		goto cQ
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[86]))))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+uint32(_consts[86]))))
	if r8 != r9 {
		d = f
		goto a
	}
cR:
	b5 = b5 + 1
	goto cP
d:
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(rJ)+uint32(_consts[86]))))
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
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[88]))))
	if dI == jA {
		goto cT
	}
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[86]))))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(jA)+uint32(_consts[86]))))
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
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[89]))))
	if dJ == jC {
		goto cV
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[86]))))
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+uint32(_consts[86]))))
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
		j = 9013286
		goto d
	}
	if dB&223 != 65 {
		goto cZ
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if dC == 0 {
		i = t
		j = 9013287
		goto d
	}
	if dC&223 != 82 {
		goto c0
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dD == 0 {
		i = t
		j = 9013288
		goto d
	}
	if dD&223 != 84 {
		goto c1
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if dE == 0 {
		i = t
		j = 9013289
		goto d
	}
	if dE != 32 {
		goto c2
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if dF == 0 {
		i = t
		j = 9013290
		goto d
	}
	if dF&223 != 79 {
		goto c3
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if dG == 0 {
		i = t
		j = 9013291
		goto d
	}
	if dG&223 != 70 {
		goto c4
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if dH == 0 {
		i = t
		j = 9013292
		goto d
	}
	if dH == 32 {
		goto ay
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[86]))))
	i = rI
	j = 9013292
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
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[87]))))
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
	j = 9013285
	goto d
c9:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cV != 0 {
		goto cx
	}
	l = w
	n = 9011304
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
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[94]))))
	if cU == gI {
		goto db
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[86]))))
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+uint32(_consts[86]))))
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
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[95]))))
	if cT == gC {
		goto de
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[86]))))
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[86]))))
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
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[96]))))
	if cS == gz {
		goto dh
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[86]))))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(gz)+uint32(_consts[86]))))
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
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[97]))))
	if cP == gn {
		goto dk
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[86]))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+uint32(_consts[86]))))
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
	q = 9013398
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
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[98]))))
	if cM == gc {
		goto do
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[86]))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[86]))))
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
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[99]))))
	if cL == f7 {
		goto dr
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[86]))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+uint32(_consts[86]))))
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
	q = 9013397
	goto f
bR:
	w = 0
	if k != 0 {
		goto c9
	}
	l = w
	n = 9011303
	goto e
bP:
	t = 0
	if k != 0 {
		goto c8
	}
	i = t
	j = 9013284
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
	n4 = Fn22358(m, l0)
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
	n6 = Fn22361(m, l3, l0)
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
	o = Fn21377(m, r, cw)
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
	oz = Fn21580(m, o, c+168)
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
	au = 8655173
	av = 0
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	os = int32(*(*int8)(unsafe.Add(a, uint32(au)+1)))
	ot = int32(*(*int8)(unsafe.Add(a, uint32(au)+2)))
	ou = int32(*(*uint16)(unsafe.Add(a, uint32(ot<<1)+uint32(_consts[84]))))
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
	as = 8655169
	at = 0
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = int32(*(*int8)(unsafe.Add(a, uint32(as)+1)))
	om = int32(*(*int8)(unsafe.Add(a, uint32(as)+2)))
	on = int32(*(*uint16)(unsafe.Add(a, uint32(om<<1)+uint32(_consts[84]))))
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
	oH = *(*int32)(unsafe.Add(a, _consts[100]))
	if oH != 0 {
		goto dZ
	}
d0:
	oP = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn21357(m, r, o)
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
	oI = *(*int32)(unsafe.Add(a, _consts[102]))
	m.StepsLeft = b - 1
	oJ = m.T0[oI].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto b
	}
	oL = 46129364
	oM = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = oM - oJ
	oN = 46129400
	oO = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, _consts[104])) = oO - 1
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
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp)+uint32(_consts[87]))))
	if qq&iz != 0 {
		iy = a4
		goto d2
	}
	m.StepsLeft = b - 1
	qr = Fn23713(m, a4)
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
	dr = 44664193
	bV = iJ
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = bV << 4
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+uint32(_consts[105]))))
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
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+uint32(_consts[86]))))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(iL))))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(qL)+uint32(_consts[86]))))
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
	k3 = *(*float32)(unsafe.Add(a, uint32(ds)+uint32(_consts[106])))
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
	uG = *(*float32)(unsafe.Add(a, uint32(ds)+uint32(_consts[107])))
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
	ay = 8786721
	az = 0
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o0 = int32(*(*int8)(unsafe.Add(a, uint32(ay)+1)))
	o1 = int32(*(*int8)(unsafe.Add(a, uint32(ay)+2)))
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(o1<<1)+uint32(_consts[84]))))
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
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[87]))))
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
	aA = 8732692
	aB = 0
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = int32(*(*int8)(unsafe.Add(a, uint32(aA)+1)))
	pH = int32(*(*int8)(unsafe.Add(a, uint32(aA)+2)))
	pI = int32(*(*uint16)(unsafe.Add(a, uint32(pH<<1)+uint32(_consts[84]))))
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
	aw = 8786733
	ax = 0
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oT = int32(*(*int8)(unsafe.Add(a, uint32(aw)+1)))
	oU = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	oV = int32(*(*uint16)(unsafe.Add(a, uint32(oU<<1)+uint32(_consts[84]))))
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
	Fn22347(m, l3)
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
	pO = Fn22360(m, a3+base.B2i32(uint32((pN-58)&255) < 246), g, 0)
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
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(qM)+uint32(_consts[86]))))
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
	Fn22347(m, l3)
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
	Fn22347(m, l3)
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
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[86]))))
	i = rB
	j = 9013285
	goto d
cZ:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+uint32(_consts[86]))))
	i = rC
	j = 9013286
	goto d
c0:
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+uint32(_consts[86]))))
	i = rD
	j = 9013287
	goto d
c1:
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[86]))))
	i = rE
	j = 9013288
	goto d
c2:
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[86]))))
	i = rF
	j = 9013289
	goto d
c3:
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[86]))))
	i = rG
	j = 9013290
	goto d
c4:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[86]))))
	i = rH
	j = 9013291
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
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[86]))))
	l = sc
	n = 9011304
	goto e
cz:
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+uint32(_consts[86]))))
	l = sd
	n = 9011305
	goto e
cA:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[86]))))
	l = se
	n = 9011306
	goto e
cB:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[86]))))
	l = sf
	n = 9011307
	goto e
cC:
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[86]))))
	l = sg
	n = 9011308
	goto e
cD:
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[86]))))
	l = sh
	n = 9011309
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
	Fn22347(m, l3)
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
	sQ = Fn22358(m, l0)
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
	s9 = Fn22361(m, c+120, l0)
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
	tz = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[86]))))
	p = tz
	q = 9013398
	goto f
b9:
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[86]))))
	p = tA
	q = 9013399
	goto f
ca:
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[86]))))
	p = tB
	q = 9013400
	goto f
cb:
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[86]))))
	p = tC
	q = 9013401
	goto f
cc:
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(d8)+uint32(_consts[86]))))
	p = tD
	q = 9013402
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
