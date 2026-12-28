//go:build !arm64 && !amd64

package p17

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p11"
	"unsafe"
)

func Fn86(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fe, nI, c, ff, nJ, nK, z, fg, fh, nL, nM, nN, fi, fj, fk, nO int32
	var nP, bl, nQ, nR, nS, bm, A, fl, fm, B, nT, nU, fn, nV, nW, nX int32
	var nY, fo, cv, nZ, n0, cw, fp, n1, at, n2, n3, n4, au, n5, n6, n7 int32
	var n8, fq, n9, fr, oa, ob, fs, oc, od, oe, ft, of, cx, og, oh, oi int32
	var oj, ok, ol, fu, om, bn, on, oo, op, oq, or, os, fv, ot, fw, ou int32
	var ov, fx, fy, ow, ox, oy, fz, oz, cy, oA, oB, fA, oC, oD, oE, fB int32
	var oF, bo, oG, oH, oI, oJ, fC, oK, oL, oM, aj, b0, fD, cz, oN, oO int32
	var oP, fE, av, aw, fF, fG, oQ, fH, fI, N, oR, fJ, oS, oT, oU, fK int32
	var oV, fL, fM, oW, fN, b1, oX, oY, oZ, fO, o0, cA, fP, o1, fQ, o2 int32
	var o3, o4, o5, fR, o6, bp, o7, o8, o9, fS, pa, h, fT, fU, pb, fV int32
	var pc, pd, fW, fX, fY, pe, pf, pg, ph, pi, pj, pk, ax, O, pl, pm int32
	var pn, po, fZ, pp, f0, pq, f1, pr, ps, pt, f2, pu, cB, pv, pw, px int32
	var py, pz, f3, pA, bq, pB, f4, pC, pD, cC, pE, pF, f5, pG, ay, pH int32
	var cD, pI, pJ, pK, f6, pL, cE, pM, f7, cF, pN, pO, pP, f8, pQ, b2 int32
	var pR, pS, cG, pT, pU, pV, f9, pW, az, pX, pY, pZ, p0, cH, cI, cJ int32
	var p1, p2, p3, ga, gb, C, p4, p5, gc, p6, p7, p8, p9, gd, cK, qa int32
	var qb, cL, ge, qc, gf, qd, e, gg, gh, aA, qe, qf, qg, qh, gi, qi int32
	var gj, qj, qk, gk, ql, qm, qn, gl, qo, cM, qp, qq, qr, qs, qt, qu int32
	var gm, qv, br, qw, qx, qy, qz, qA, qB, qC, gn, qD, qE, cN, gp, qF int32
	var qG, gq, gr, gs, qH, qI, qJ, gt, gu, gv, gw, qK, qL, qM, D, qN int32
	var gx, qO, gy, qP, qQ, qR, qS, gz, cO, qT, qU, cP, gA, qV, cQ, g int32
	var gB, qW, gC, qX, qY, aB, qZ, q0, q1, q2, gD, q3, gE, q4, q5, gF int32
	var q6, q7, q8, gG, q9, cR, ra, rb, rc, rd, re, rf, gH, rg, bs, rh int32
	var ri, rj, rk, rl, gI, cS, rm, rn, ro, rp, gJ, rq, aC, r, gK, rr int32
	var rs, rt, ru, gL, rv, gM, rw, gN, gO, rx, ry, rz, gP, rA, cT, rB int32
	var rC, gQ, rD, rE, rF, gR, rG, bt, rH, rI, rJ, rK, cU, rL, cV, rM int32
	var rN, rO, rP, gS, rQ, rR, aD, P, rS, rT, rU, rV, gT, rW, gU, rX int32
	var rY, gV, rZ, r0, r1, gW, r2, cW, r3, r4, r5, r6, r7, r8, gX, r9 int32
	var bu, sa, sb, sc, sd, se, aE, ak, gY, sf, sg, sh, gZ, g0, g1, si int32
	var sj, cX, i, g2, g3, sk, sl, sm, g4, g5, g6, sn, so, sp, sq, sr int32
	var ss, st, aF, Q, g7, su, sv, sw, sx, g8, sy, g9, sz, ha, hb, sA int32
	var sB, sC, hc, sD, cY, sE, sF, hd, sG, sH, sI, he, sJ, bv, sK, hf int32
	var sL, sM, cZ, sN, sO, hg, sP, aG, hh, sQ, c0, sR, sS, sT, hi, sU int32
	var c1, sV, hj, hk, c2, sW, sX, sY, hl, sZ, b3, s0, s1, hm, c3, s2 int32
	var s3, s4, hn, s5, aH, s6, s7, s8, s9, c4, c5, c6, ta, tb, tc, td int32
	var ho, hp, te, hq, b4, tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp int32
	var tq, hr, hs, tr, ts, tt, ht, hu, hv, hw, tu, hx, c7, tv, tw, tx int32
	var ty, hy, tz, aI, s, hz, tA, tB, tC, tD, hA, tE, hB, tF, hC, hD int32
	var tG, tH, tI, hE, tJ, c8, tK, tL, hF, tM, tN, tO, hG, tP, bw, tQ int32
	var tR, tS, tT, c9, tU, da, tV, tW, tX, tY, hH, tZ, t0, aJ, R, t1 int32
	var t2, t3, t4, hI, t5, hJ, t6, t7, hK, t8, t9, ua, hL, ub, db, uc int32
	var ud, ue, uf, ug, uh, hM, ui, bx, uj, uk, ul, um, un, E, uo, up int32
	var hN, b5, F, uq, ur, us, ut, hO, uu, hP, uv, uw, hQ, hR, ux, uy int32
	var uz, hS, uA, dc, uB, uC, hT, uD, uE, uF, hU, uG, by, uH, uI, uJ int32
	var uK, hV, uL, uM, uN, al, dd, b6, hW, uO, uP, uQ, aK, hX, aL, hY int32
	var de, hZ, uR, h0, h1, h2, h3, uS, uT, uU, h4, h5, h6, uV, uW, h7 int32
	var S, uX, h8, uY, uZ, u0, h9, u1, ia, ib, u2, ic, b7, u3, u4, u5 int32
	var id, u6, df, ie, u7, ig, u8, u9, va, vb, ih, vc, bz, vd, ve, vf int32
	var ii, vg, j, ij, ik, vh, vi, vj, il, im, in, vk, vl, vm, vn, vo int32
	var vp, vq, aM, T, vr, vs, vt, vu, io, vv, ip, vw, iq, vx, vy, vz int32
	var ir, vA, dg, vB, vC, vD, vE, vF, is, vG, bA, vH, it, vI, vJ, dh int32
	var vK, vL, iu, vM, aN, vN, di, vO, vP, vQ, iv, vR, dj, vS, iw, dk int32
	var vT, vU, vV, ix, vW, b8, vX, vY, dl, vZ, v0, v1, iy, v2, aO, v3 int32
	var v4, v5, v6, dm, dn, do, v7, v8, v9, iz, iA, wa, wb, iB, dp, wc int32
	var wd, we, wf, iC, wg, aP, t, iD, wh, wi, wj, wk, iE, wl, iF, wm int32
	var iG, iH, wn, wo, wp, iI, wq, dq, wr, ws, iJ, wt, wu, wv, iK, ww int32
	var bB, wx, wy, wz, wA, dr, wB, ds, wC, wD, wE, wF, iL, wG, wH, aQ int32
	var U, wI, wJ, wK, wL, iM, wM, iN, wN, wO, iO, wP, wQ, wR, iP, wS int32
	var dt, wT, wU, wV, wW, wX, wY, iQ, wZ, bC, w0, w1, w2, w3, w4, G int32
	var V, iR, w5, w6, w7, w8, iS, w9, iT, xa, iU, iV, xb, xc, xd, iW int32
	var xe, du, xf, xg, iX, xh, xi, xj, iY, xk, bD, xl, xm, xn, xo, dv int32
	var xp, dw, xq, dx, xr, xs, xt, xu, dy, iZ, xv, xw, xx, xy, i0, i1 int32
	var i2, xz, xA, xB, i3, i4, i5, i6, xC, dz, xD, b9, i7, dA, xE, bE int32
	var xF, xG, aR, ar, xH, xI, bF, xJ, xK, u, bG, xL, xM, xN, xO, i8 int32
	var xP, aS, v, i9, xQ, xR, xS, xT, ja, xU, jb, xV, jc, jd, xW, xX int32
	var xY, je, xZ, dB, x0, x1, jf, x2, x3, x4, jg, x5, bH, x6, x7, x8 int32
	var x9, dC, ya, dD, yb, yc, yd, ye, jh, yf, yg, aT, W, yh, yi, yj int32
	var yk, ji, yl, jj, ym, yn, jk, yo, yp, yq, jl, yr, dE, ys, yt, yu int32
	var yv, yw, yx, jm, yy, bI, yz, yA, yB, yC, yD, yE, yF, jn, yG, yH int32
	var yI, aU, yJ, dF, yK, yL, yM, yN, yO, jo, yP, jp, yQ, yR, jq, yS int32
	var dG, yT, jr, yU, yV, yW, yX, aV, aW, H, yY, yZ, y0, y1, js, y2 int32
	var jt, y3, y4, ju, jv, y5, y6, y7, jw, y8, dH, y9, za, jx, zb, zc int32
	var zd, jy, ze, bJ, zf, zg, zh, zi, jz, zj, x, zk, zl, zm, zn, dI int32
	var ca, jA, jB, zo, jC, jD, zp, jE, zq, zr, f, jF, zs, zt, dJ, dK int32
	var zu, jG, dL, jH, cb, cc, zv, jI, zw, zx, jJ, dM, jK, dN, dO, k int32
	var jL, jM, zy, jN, zz, zA, jO, jP, jQ, zB, zC, zD, zE, zF, zG, zH int32
	var aX, X, zI, zJ, zK, zL, jR, zM, jS, zN, jT, zO, zP, zQ, jU, zR int32
	var dP, zS, zT, zU, zV, zW, jV, zX, bK, zY, jW, zZ, z0, dQ, z1, z2 int32
	var jX, z3, aY, z4, dR, z5, z6, z7, jY, z8, dS, z9, jZ, dT, Aa, Ab int32
	var Ac, j0, Ad, cd, Ae, Af, dU, Ag, Ah, Ai, j1, Aj, aZ, Ak, Al, Am int32
	var An, dV, dW, dX, Ao, Ap, Aq, j2, j3, Ar, ce, As, Y, At, j4, Au int32
	var Av, dY, dZ, Aw, j5, d0, j6, cf, cg, Ax, j7, Ay, Az, j8, d1, j9 int32
	var d2, d3, AA, AB, Z, AC, ka, AD, AE, d4, d5, AF, kb, d6, kc, ch int32
	var ci, AG, kd, AH, AI, ke, d7, kf, d8, d9, AJ, AK, l, kg, kh, AL int32
	var ki, AM, AN, kj, kk, kl, AO, AP, AQ, AR, AS, AT, AU, AV, a0, aa int32
	var AW, AX, AY, AZ, km, A0, kn, A1, ko, A2, A3, A4, kp, A5, ea, A6 int32
	var A7, A8, A9, Ba, kq, Bb, bL, Bc, kr, Bd, Be, eb, Bf, Bg, ks, Bh int32
	var a1, Bi, ec, Bj, Bk, Bl, kt, Bm, ed, Bn, ku, ee, Bo, Bp, Bq, kv int32
	var Br, cj, Bs, Bt, ef, Bu, Bv, Bw, kw, Bx, a2, By, Bz, BA, BB, eg int32
	var eh, ei, BC, ej, ek, kx, BD, ky, BE, BF, kz, el, em, BG, BH, am int32
	var kA, n, kB, kC, BI, BJ, BK, kD, kE, kF, BL, BM, BN, BO, BP, BQ int32
	var ck, BR, a3, ab, BS, BT, BU, BV, kG, BW, kH, BX, kI, BY, BZ, B0 int32
	var kJ, B1, en, B2, B3, B4, B5, B6, kK, B7, bM, B8, kL, B9, Ca, eo int32
	var Cb, Cc, kM, kN, Cd, a4, Ce, ep, Cf, Cg, Ch, kO, Ci, eq, Cj, kP int32
	var er, Ck, Cl, Cm, kQ, Cn, cl, Co, Cp, es, Cq, Cr, Cs, kR, Ct, a5 int32
	var Cu, Cv, Cw, Cx, et, eu, ev, Cy, as, Cz, CA, kS, CB, kT, CC, CD int32
	var kU, CE, CF, kV, CG, CH, CI, kW, CJ, ac, CK, CL, kX, kY, kZ, CM int32
	var CN, CO, k0, k1, k2, CP, CQ, k3, k4, k5, CR, CS, CT, k6, k7, k8 int32
	var CU, CV, k9, la, lb, CW, CX, CY, lc, ld, le, lf, CZ, bN, lg, ad int32
	var C0, lh, C1, C2, C3, li, C4, lj, lk, C5, ll, cm, C6, C7, C8, lm int32
	var C9, ew, ln, Da, lo, Db, Dc, Dd, De, lp, Df, bO, Dg, Dh, Di, lq int32
	var Dj, ex, o, lr, ls, lt, Dk, Dl, Dm, lu, lv, lw, Dn, Do, Dp, bP int32
	var Dq, Dr, Ds, Dt, a6, ae, lx, Du, Dv, Dw, Dx, ly, Dy, lz, Dz, lA int32
	var lB, DA, DB, DC, lC, DD, ey, DE, DF, lD, DG, DH, DI, lE, DJ, bQ int32
	var DK, lF, DL, DM, ez, DN, lG, DO, lH, DP, a7, lI, DQ, eA, DR, DS int32
	var DT, lJ, DU, eB, DV, lK, lL, eC, DW, DX, DY, lM, DZ, cn, D0, D1 int32
	var lN, eD, D2, D3, D4, lO, D5, a8, D6, D7, D8, D9, eE, eF, eG, Ea int32
	var bR, I, lP, lQ, J, Eb, lR, Ec, lS, Ed, Ee, Ef, Eg, lT, eH, Eh int32
	var Ei, eI, lU, Ej, a9, Ek, El, Em, En, lV, Eo, lW, Ep, Eq, ba, Er int32
	var Es, Et, Eu, lX, Ev, lY, Ew, Ex, lZ, Ey, Ez, EA, l2, EB, eJ, EC int32
	var ED, EE, EF, EG, EH, l3, EI, bS, EJ, EK, EL, EM, EN, l4, l5, EO int32
	var EP, EQ, l6, ER, eK, ES, ET, l7, EU, EV, EW, l8, EX, bT, EY, EZ int32
	var E0, E1, l9, E2, E3, E4, ma, an, co, mb, eL, E5, E6, E7, mc, bb int32
	var bc, md, me, E8, mf, mg, af, E9, mh, Fa, Fb, Fc, mi, Fd, mj, mk int32
	var Fe, ml, cp, Ff, Fg, Fh, mm, Fi, eM, mn, Fj, mo, Fk, Fl, Fm, Fn int32
	var mp, Fo, bU, Fp, Fq, Fr, mq, Fs, p, mr, ms, Ft, mt, Fu, Fv, mu int32
	var mv, mw, Fw, Fx, Fy, Fz, FA, FB, FC, bd, ag, FD, FE, FF, FG, mx int32
	var FH, my, FI, mz, FJ, FK, FL, mA, FM, eN, FN, FO, FP, FQ, FR, mB int32
	var FS, bV, FT, mC, FU, FV, eO, FW, FX, mD, FY, be, FZ, eP, F0, F1 int32
	var F2, mE, F3, eQ, F4, mF, eR, F5, F6, F7, mG, F8, cq, F9, Ga, eS int32
	var Gb, Gc, Gd, mH, Ge, bf, Gf, Gg, Gh, Gi, eT, eU, eV, Gj, Gk, Gl int32
	var Gm, Gn, mI, K, Go, Gp, eW, bg, L, Gq, Gr, Gs, Gt, mJ, Gu, mK int32
	var Gv, Gw, eX, mL, mM, Gx, Gy, Gz, mN, GA, eY, GB, GC, mO, GD, GE int32
	var GF, mP, GG, bW, GH, GI, GJ, GK, mQ, GL, GM, GN, mR, cr, mS, eZ int32
	var ao, GO, GP, GQ, bh, mT, ap, mU, mV, GR, e0, e1, mW, mX, mY, e2 int32
	var mZ, m0, m1, GS, m2, m3, GT, m4, GU, GV, m5, m6, m7, GW, GX, m8 int32
	var m9, ah, GY, na, GZ, G1, G2, nb, G3, nc, nd, G4, ne, cs, G5, G6 int32
	var G7, nf, G8, e3, ng, G9, nh, Ha, Hb, Hc, Hd, ni, He, bX, Hf, Hg int32
	var Hh, nj, Hi, q, nk, nl, Hj, nm, Hk, Hl, nn, no, np, Hm, Hn, Ho int32
	var Hp, Hq, Hr, Hs, bi, ai, Ht, Hu, Hv, Hw, nq, Hx, nr, Hy, ns, Hz int32
	var HA, HB, nt, HC, e4, HD, HE, HF, HG, HH, nu, HI, bY, HJ, nv, HK int32
	var HL, e5, HM, HN, nw, HO, bj, HP, e6, HQ, HR, HS, nx, HT, e7, HU int32
	var ny, e8, HV, HW, HX, nz, HY, ct, HZ, H0, e9, H1, H2, H3, nA, H4 int32
	var bk, H5, H6, H7, H8, fa, fb, fc, H9, Ia, Ib, cu, Ic, Id, nB, Ie int32
	var nC, If, Ig, nD, Ih, Ii, Ij, nE, Ik, Il, Im, y, In, Io, nF, Ip int32
	var w, Iq, fd, Ir, Is, nG, It, bZ, nH, Iu, Iv, Iw, Ix, Iy, d int32
	var Iz, IA, IB, aq, IC, ID, IE, IF, IG, IH, II int64
	_, _, _, _, _, _ = qX, tc, tg, zs, Au, AD
	fe = 0
	nI = m.G0
	c = nI - 112
	m.G0 = c
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ff == 10 {
		goto aR
	}
	e = l1
	gg = ff
aS:
	gh = gg & 255
	switch gh {
	case 0, 1:
		goto aT
	case 2:
		goto aU
	case 3:
		goto aV
	case 4:
		goto aW
	case 5:
		goto aX
	case 6:
		goto aY
	case 7:
		goto aZ
	case 8:
		goto a0
	case 9:
		goto a1
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh
	kU = 1
	m.StepsLeft = b - 1
	Fn12105(m, kU, 8816813, c)
	a = m.M
	b = m.StepsLeft
	CE = m.ExcPending
	if CE != 0 {
		goto a
	}
	d = kU
c:
	m.G0 = c + 112
	m.StepsLeft = b
	return d
b:
	d = 1
	goto c
d:
	d = 0
	goto c
i:
	m.StepsLeft = b - 1
	Fn12036(m, c+88)
	a = m.M
	b = m.StepsLeft
	Iy = m.ExcPending
	if Iy != 0 {
		goto a
	}
	goto b
R:
	m.StepsLeft = b - 1
	Fn12036(m, c+88)
	a = m.M
	b = m.StepsLeft
	Iw = m.ExcPending
	if Iw != 0 {
		goto a
	}
	Ix = *(*int32)(unsafe.Add(a, _consts[0]))
	d = base.B2i32(Ix != 0)
	goto c
e:
	m.StepsLeft = b - 1
	Fn12036(m, c+88)
	a = m.M
	b = m.StepsLeft
	Iv = m.ExcPending
	if Iv != 0 {
		goto a
	}
	goto b
r:
	nH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if nH == 0 {
		d = bZ
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, nH)
	a = m.M
	b = m.StepsLeft
	Iu = m.ExcPending
	if Iu != 0 {
		goto a
	}
	d = bZ
	goto c
g:
	bZ = 1
	goto r
j:
	fd = 1
	Ir = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if Ir&64 != 0 {
		d = fd
		goto c
	}
	Is = *(*int32)(unsafe.Add(a, uint32(u)))
	nG = Is - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = nG
	if nG != 0 {
		d = fd
		goto c
	}
	m.StepsLeft = b - 1
	Fn9526(m, u)
	a = m.M
	b = m.StepsLeft
	It = m.ExcPending
	if It != 0 {
		goto a
	}
	d = fd
	goto c
h:
	m.StepsLeft = b - 1
	Fn12036(m, c+88)
	a = m.M
	b = m.StepsLeft
	Iq = m.ExcPending
	if Iq != 0 {
		goto a
	}
	d = w
	goto c
k:
	if x == 0 {
		w = y
		goto h
	}
	In = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if In&64 != 0 {
		w = y
		goto h
	}
	Io = *(*int32)(unsafe.Add(a, uint32(x)))
	nF = Io - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = nF
	if nF != 0 {
		w = y
		goto h
	}
	m.StepsLeft = b - 1
	Fn11499(m, x)
	a = m.M
	b = m.StepsLeft
	Ip = m.ExcPending
	if Ip != 0 {
		goto a
	}
	w = y
	goto h
f:
	y = 1
	goto k
S:
	w = 0
	goto h
T:
	nC = 0
	m.StepsLeft = b - 1
	Fn9113(m, nC, 8, 8675104, nC)
	a = m.M
	b = m.StepsLeft
	If = m.ExcPending
	if If != 0 {
		goto a
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(Ig) <= uint32(nD+2) {
		goto a2
	}
	nE = nD
a3:
	Ik = *(*int32)(unsafe.Add(a, uint32(l0)))
	Il = 20
	*(*uint16)(unsafe.Add(a, uint32(nE+Ik))) = uint16(Il)
	Im = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Im + 2
	goto S
a4:
	if dG == 0 {
		w = dG
		goto h
	}
	goto T
U:
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Gm == 10 {
		goto a5
	}
	mI = e
a6:
	m.StepsLeft = b - 1
	K = Fn11805(m, mI, 2)
	a = m.M
	b = m.StepsLeft
	Go = m.ExcPending
	if Go != 0 {
		goto a
	}
	if K != 0 {
		goto a7
	}
	eW = 0
a8:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = eW - base.B2i32(dz == g)&base.B2i32(eW != 0)
	if uint32(L) <= 255 {
		goto a9
	}
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(L) <= 65535 {
		goto ba
	}
	mO = 5
	if uint32(mL) <= uint32(bg+mO) {
		goto bb
	}
	mP = bg
bc:
	GG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bW = mP + GG
	*(*uint8)(unsafe.Add(a, uint32(bW)+4)) = uint8(L)
	GH = int32(uint32(L) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bW)+3)) = uint8(GH)
	GI = int32(uint32(L) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bW)+2)) = uint8(GI)
	GJ = int32(uint32(L) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bW)+1)) = uint8(GJ)
	GK = 22
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(GK)
	mQ = mO
bd:
	GL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = GL + mQ
be:
	GM = *(*int32)(unsafe.Add(a, uint32(K)+20))
	GN = *(*int32)(unsafe.Add(a, uint32(K)+16))
	mR = 0
	cr = mR
	mS = mR
	eZ = GM
	ao = GN
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eZ == 0 {
		goto bg
	}
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if GO&4 != 0 {
		goto bh
	}
	GP = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	GQ = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bh = GQ
	mT = cr
	ap = GP
	mU = ao + 24
bi:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if mV == 0 {
		goto z
	}
	if g != dz {
		goto V
	}
	GR = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if GR != 27 {
		goto V
	}
	e0 = ap + 16
	e1 = 8718298
	mW = 27
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	if mX == mY {
		goto bk
	}
	m0 = mX - mY
bl:
	if m0 == 0 {
		goto z
	}
V:
	if mV != 12 {
		m8 = ao
		goto W
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(m1)+8)))
	if GS != 0 {
		m8 = m1
		goto W
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m3 = m2 + 1
	GT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(GT) <= uint32(m3) {
		goto bm
	}
	m6 = m2
	m7 = m3
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = m7
	GW = *(*int32)(unsafe.Add(a, uint32(l0)))
	GX = 0
	*(*uint8)(unsafe.Add(a, uint32(GW+m6))) = uint8(GX)
z:
	cr = mT
	mS = ap
	eZ = eZ - 1
	ao = mU
	goto bf
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	lP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if lP != 0 {
		goto bo
	}
	lQ = 75551796
bp:
	m.StepsLeft = b - 1
	J = Fn76(m, l0+28, lQ, lP)
	a = m.M
	b = m.StepsLeft
	Eb = m.ExcPending
	if Eb != 0 {
		goto a
	}
	if J == -1 {
		goto bq
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) <= 255 {
		goto br
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(J) <= 65535 {
		goto bs
	}
	if uint32(lZ) <= uint32(ba+5) {
		goto bt
	}
	l3 = ba
bu:
	EI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = l3 + EI
	*(*uint8)(unsafe.Add(a, uint32(bS)+4)) = uint8(J)
	EJ = int32(uint32(J) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bS)+3)) = uint8(EJ)
	EK = int32(uint32(J) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bS)+2)) = uint8(EK)
	EL = int32(uint32(J) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bS)+1)) = uint8(EL)
	EM = 3
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(EM)
	EN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = EN + 5
	goto d
aY:
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	if o == 0 {
		goto bv
	}
	Dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Dp != 0 {
		goto A
	}
	bP = 1
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if Dq != bP {
		goto A
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+88, l0+16, ex, Dr)
	a = m.M
	b = m.StepsLeft
	Ds = m.ExcPending
	if Ds != 0 {
		goto a
	}
	Dt = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch Dt {
	case 0:
		goto A
	case 1:
		goto bw
	default:
		d = bP
		goto c
	}
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	lg = bN >> 31
	ad = bN ^ lg - lg
	if uint32(ad) <= 255 {
		goto bx
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ad) <= 65535 {
		goto by
	}
	if uint32(ll) <= uint32(cm+5) {
		goto bz
	}
	lp = cm
bA:
	Df = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = lp + Df
	*(*uint8)(unsafe.Add(a, uint32(bO)+4)) = uint8(ad)
	Dg = int32(uint32(ad) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bO)+3)) = uint8(Dg)
	Dh = int32(uint32(ad) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bO)+2)) = uint8(Dh)
	Di = int32(uint32(ad) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bO)+1)) = uint8(Di)
	if 0 <= bN {
		goto bB
	}
	lq = 11
bC:
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(lq)
	Dj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Dj + 5
	goto d
aT:
	k9 = 1
	la = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lb = la + k9
	CW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(CW) <= uint32(lb) {
		goto bD
	}
	ld = la
	le = lb
bE:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = le
	lf = 0
	CZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(CZ+ld))) = uint8(lf)
	d = lf
	goto c
aV:
	k3 = 1
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k5 = k4 + k3
	CR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(CR) <= uint32(k5) {
		goto bF
	}
	k7 = k4
	k8 = k5
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k8
	CU = *(*int32)(unsafe.Add(a, uint32(l0)))
	CV = 5
	*(*uint8)(unsafe.Add(a, uint32(CU+k7))) = uint8(CV)
	goto d
aU:
	kX = 1
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kZ = kY + kX
	CM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(CM) <= uint32(kZ) {
		goto bH
	}
	k1 = kY
	k2 = kZ
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k2
	CP = *(*int32)(unsafe.Add(a, uint32(l0)))
	CQ = 4
	*(*uint8)(unsafe.Add(a, uint32(CP+k1))) = uint8(CQ)
	goto d
aX:
	aq = *(*int64)(unsafe.Add(a, uint32(e)))
	CF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(CF) <= uint32(kV+9) {
		goto bJ
	}
	kW = kV
bK:
	CJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = kW + CJ
	*(*uint8)(unsafe.Add(a, uint32(ac)+8)) = uint8(aq)
	IC = int64(uint64(aq) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ac)+7)) = uint8(IC)
	ID = int64(uint64(aq) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ac)+6)) = uint8(ID)
	IE = int64(uint64(aq) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ac)+5)) = uint8(IE)
	IF = int64(uint64(aq) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(ac)+4)) = uint8(IF)
	IG = int64(uint64(aq) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(ac)+3)) = uint8(IG)
	IH = int64(uint64(aq) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(ac)+2)) = uint8(IH)
	II = int64(uint64(aq) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(ac)+1)) = uint8(II)
	CK = 12
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(CK)
	CL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = CL + 9
	goto d
a0:
	qL = *(*int32)(unsafe.Add(a, uint32(e)))
	qM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.StepsLeft = b - 1
	D = Fn76(m, l0+28, qL, qM)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	if D == -1 {
		goto bL
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) <= 255 {
		goto bM
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(D) <= 65535 {
		goto bN
	}
	if uint32(gF) <= uint32(aB+5) {
		goto bO
	}
	gH = aB
bP:
	rg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = gH + rg
	*(*uint8)(unsafe.Add(a, uint32(bs)+4)) = uint8(D)
	rh = int32(uint32(D) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bs)+3)) = uint8(rh)
	ri = int32(uint32(D) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bs)+2)) = uint8(ri)
	rj = int32(uint32(D) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bs)+1)) = uint8(rj)
	rk = 36
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(rk)
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = rl + 5
	goto d
a1:
	qB = *(*int32)(unsafe.Add(a, uint32(e)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+12))
	m.StepsLeft = b - 1
	gn = Fn11509(m, 75662772, qC)
	a = m.M
	b = m.StepsLeft
	if gn == 0 {
		goto bQ
	}
	qD = *(*int32)(unsafe.Add(a, uint32(gn)))
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+8))
	cN = qE
bR:
	if cN != 0 {
		goto bS
	}
	gp = 8579897
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gp
	m.StepsLeft = b - 1
	Fn9113(m, 0, 8192, 8807373, c+16)
	a = m.M
	b = m.StepsLeft
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	qG = *(*int32)(unsafe.Add(a, _consts[0]))
	if qG != 0 {
		goto b
	}
	gq = 1
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = gr + gq
	qH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(qH) <= uint32(gs) {
		goto bU
	}
	gu = gr
	gv = gs
bV:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gv
	gw = 0
	qK = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(qK+gu))) = uint8(gw)
	d = gw
	goto c
bW:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) <= 255 {
		goto bX
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(C) <= 65535 {
		goto bY
	}
	if uint32(gk) <= uint32(aA+5) {
		goto bZ
	}
	gm = aA
b0:
	qv = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = gm + qv
	*(*uint8)(unsafe.Add(a, uint32(br)+4)) = uint8(C)
	qw = int32(uint32(C) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(br)+3)) = uint8(qw)
	qx = int32(uint32(C) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(br)+2)) = uint8(qx)
	qy = int32(uint32(C) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(br)+1)) = uint8(qy)
	qz = 3
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(qz)
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = qA + 5
	goto d
aR:
	nJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if uint32(nK) < 2 {
		goto q
	}
	z = 1
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fh = fg + z
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(nL) <= uint32(fh) {
		goto b1
	}
	fj = fg
	fk = fh
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fk
	nO = *(*int32)(unsafe.Add(a, uint32(l0)))
	nP = 37
	*(*uint8)(unsafe.Add(a, uint32(nO+fj))) = uint8(nP)
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+16)))
	switch nQ - 7 {
	case 0:
		goto b3
	case 1:
		goto q
	default:
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ga != 0 {
		goto b4
	}
	gb = 75551796
b5:
	m.StepsLeft = b - 1
	C = Fn76(m, l0+28, gb, ga)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	if C != -1 {
		goto bW
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gc = p5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = gc
	if gc == 0 {
		goto b6
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if p7 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	p8 = Fn84(m, l0+48)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	if p8 != 0 {
		goto q
	}
	gd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = gd + 1
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	qa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cL = qb + gd<<4
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(cL)+8)) = ge
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = qa
	*(*int32)(unsafe.Add(a, uint32(cL))) = cK
	if ge&65280 == 0 {
		goto q
	}
	qc = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = qc + 1
q:
	gf = *(*int32)(unsafe.Add(a, uint32(l1)))
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+16)))
	e = gf + 8
	gg = qd
	goto aS
b1:
	m.StepsLeft = b - 1
	nM = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	if nM != 0 {
		d = z
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fj = fi
	fk = fi + 1
	goto b2
a:
	m.StepsLeft = b
	return 0
b3:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if nR == 10 {
		goto b7
	}
	bm = bl
b8:
	A = *(*int32)(unsafe.Add(a, uint32(bm)+24))
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if fl != 0 {
		goto b9
	}
	fm = 75551796
ca:
	m.StepsLeft = b - 1
	B = Fn76(m, l0+28, fm, fl)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if B == -1 {
		goto cb
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) <= 255 {
		goto cc
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(B) <= 65535 {
		goto cd
	}
	if uint32(fs) <= uint32(au+5) {
		goto ce
	}
	fu = au
cf:
	om = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = fu + om
	*(*uint8)(unsafe.Add(a, uint32(bn)+4)) = uint8(B)
	on = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bn)+3)) = uint8(on)
	oo = int32(uint32(B) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bn)+2)) = uint8(oo)
	op = int32(uint32(B) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bn)+1)) = uint8(op)
	oq = 3
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(oq)
	or = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = or + 5
	goto d
b7:
	nS = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	bm = nS
	goto b8
X:
	oL = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	oM = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	aj = oM
	b0 = 0
	fD = fe
	cz = oL
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz == 0 {
		goto d
	}
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+8)))
	if oN&4 != 0 {
		goto ch
	}
	oO = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	oP = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	fE = b0
	av = oP
	aw = oO
	fF = aj + 24
ci:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if fG != 12 {
		goto cj
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	fH = oQ
ck:
	if aw == 0 {
		goto cl
	}
	h = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if h == 0 {
		goto cm
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if pg != 0 {
		goto B
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if ph != 1 {
		goto B
	}
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+88, l0+16, aw, pi)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	pk = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch pk {
	case 0:
		goto B
	case 1:
		goto cn
	default:
		goto b
	}
co:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(A) <= 65535 {
		goto cp
	}
	fA = 5
	if uint32(fx) <= uint32(at+fA) {
		goto cq
	}
	fB = at
cr:
	oF = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = fB + oF
	*(*uint8)(unsafe.Add(a, uint32(bo)+4)) = uint8(A)
	oG = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bo)+3)) = uint8(oG)
	oH = int32(uint32(A) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bo)+2)) = uint8(oH)
	oI = int32(uint32(A) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bo)+1)) = uint8(oI)
	oJ = 22
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(oJ)
	fC = fA
cs:
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oK + fC
	goto X
Y:
	ot = *(*int32)(unsafe.Add(a, uint32(l0)))
	fw = ot + fv
	*(*uint8)(unsafe.Add(a, uint32(fw)+1)) = uint8(A)
	ou = 20
	*(*uint8)(unsafe.Add(a, uint32(fw))) = uint8(ou)
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ov + 2
	if A != 0 {
		goto X
	}
	goto d
ct:
	os = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fv = os
	goto Y
b9:
	fm = bl
	goto ca
cb:
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fn = nU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fn
	if fn == 0 {
		goto cu
	}
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if nW == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	nX = Fn84(m, l0+48)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if nX != 0 {
		goto C
	}
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = fo + 1
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	nZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cw = n0 + fo<<4
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(cw)+8)) = fp
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = nZ
	*(*int32)(unsafe.Add(a, uint32(cw))) = cv
	if fp&65280 == 0 {
		goto C
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = n1 + 1
C:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 255 < uint32(A) {
		goto co
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(at+2) < uint32(n2) {
		fv = at
		goto Y
	}
	m.StepsLeft = b - 1
	n3 = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	if n3 == 0 {
		goto ct
	}
	goto b
cu:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8516753, 0)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	d = z
	goto c
cc:
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n5) <= uint32(au+2) {
		goto cv
	}
	fq = au
cw:
	n9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	fr = fq + n9
	*(*uint8)(unsafe.Add(a, uint32(fr)+1)) = uint8(B)
	oa = 1
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(oa)
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ob + 2
	goto d
cv:
	m.StepsLeft = b - 1
	n6 = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if n6 != 0 {
		d = z
		goto c
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fq = n8
	goto cw
cd:
	if uint32(fs) <= uint32(au+3) {
		goto cx
	}
	ft = au
cy:
	of = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = ft + of
	*(*uint8)(unsafe.Add(a, uint32(cx)+2)) = uint8(B)
	og = int32(uint32(B) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cx)+1)) = uint8(og)
	oh = 2
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(oh)
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oi + 3
	goto d
cx:
	m.StepsLeft = b - 1
	oc = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if oc != 0 {
		d = z
		goto c
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ft = oe
	goto cy
ce:
	m.StepsLeft = b - 1
	oj = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	if oj != 0 {
		d = z
		goto c
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fu = ol
	goto cf
cp:
	fy = 3
	if uint32(fx) <= uint32(at+fy) {
		goto cz
	}
	fz = at
cA:
	oz = *(*int32)(unsafe.Add(a, uint32(l0)))
	cy = fz + oz
	*(*uint8)(unsafe.Add(a, uint32(cy)+2)) = uint8(A)
	oA = int32(uint32(A) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cy)+1)) = uint8(oA)
	oB = 21
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(oB)
	fC = fy
	goto cs
cz:
	m.StepsLeft = b - 1
	ow = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow != 0 {
		goto b
	}
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fz = oy
	goto cA
cq:
	m.StepsLeft = b - 1
	oC = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	if oC != 0 {
		goto b
	}
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fB = oE
	goto cr
ch:
	fE = b0 + 1
	av = b0
	aw = fD
	fF = aj + 16
	goto ci
Z:
	aj = fF
	b0 = fE
	fD = aw
	cz = cz - 1
	goto cg
cj:
	if fG != 0 {
		fH = aj
		goto ck
	}
	goto Z
l:
	m.StepsLeft = b - 1
	p2 = Fn86(m, l0, fH)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	if p2 != 0 {
		goto b
	}
	goto Z
cl:
	fI = av >> 31
	N = av ^ fI - fI
	if uint32(N) <= 255 {
		goto cB
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(N) <= 65535 {
		goto cC
	}
	if uint32(fN) <= uint32(b1+5) {
		goto cD
	}
	fR = b1
cE:
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bp = fR + o6
	*(*uint8)(unsafe.Add(a, uint32(bp)+4)) = uint8(N)
	o7 = int32(uint32(N) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bp)+3)) = uint8(o7)
	o8 = int32(uint32(N) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bp)+2)) = uint8(o8)
	o9 = int32(uint32(N) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bp)+1)) = uint8(o9)
	if 0 <= av {
		goto cF
	}
	fS = 11
cG:
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(fS)
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pa + 5
	goto l
cB:
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(oR) <= uint32(fJ+2) {
		goto cH
	}
	fK = fJ
cI:
	oV = *(*int32)(unsafe.Add(a, uint32(l0)))
	fL = fK + oV
	*(*uint8)(unsafe.Add(a, uint32(fL)+1)) = uint8(N)
	if 0 <= av {
		goto cJ
	}
	fM = 7
cK:
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(fM)
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oW + 2
	goto l
cH:
	m.StepsLeft = b - 1
	oS = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if oS != 0 {
		goto b
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fK = oU
	goto cI
cJ:
	fM = 6
	goto cK
cC:
	if uint32(fN) <= uint32(b1+3) {
		goto cL
	}
	fO = b1
cM:
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cA = fO + o0
	*(*uint8)(unsafe.Add(a, uint32(cA)+2)) = uint8(N)
	fP = 8
	o1 = int32(uint32(N) >> (uint(fP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cA)+1)) = uint8(o1)
	if 0 <= av {
		goto cN
	}
	fQ = 9
cO:
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(fQ)
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o2 + 3
	goto l
cL:
	m.StepsLeft = b - 1
	oX = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	if oX != 0 {
		goto b
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = oZ
	goto cM
cN:
	fQ = fP
	goto cO
cD:
	m.StepsLeft = b - 1
	o3 = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	if o3 != 0 {
		goto b
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fR = o5
	goto cE
cF:
	fS = 10
	goto cG
cm:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fU = fT + 1
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(pb) <= uint32(fU) {
		goto cP
	}
	fX = fT
	fY = fU
cQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fY
	pe = *(*int32)(unsafe.Add(a, uint32(l0)))
	pf = 13
	*(*uint8)(unsafe.Add(a, uint32(pe+fX))) = uint8(pf)
	goto l
cP:
	fV = 1
	m.StepsLeft = b - 1
	pc = Fn85(m, l0, fV)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	if pc != 0 {
		d = fV
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fX = fW
	fY = fW + 1
	goto cQ
B:
	pF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f5 = pF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f5
	if f5 == 0 {
		goto cR
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) <= 255 {
		goto cS
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) <= 65535 {
		goto cT
	}
	cG = h + 5
	if uint32(f7) <= uint32(ay+cG) {
		goto cU
	}
	f9 = ay
cV:
	pW = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = f9 + pW
	*(*uint8)(unsafe.Add(a, uint32(az)+4)) = uint8(h)
	pX = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(az)+3)) = uint8(pX)
	pY = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(az)+2)) = uint8(pY)
	pZ = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(az)+1)) = uint8(pZ)
	p0 = 19
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(p0)
	cH = az
	cI = cG
	cJ = 5
aa:
	if h != 0 {
		goto cW
	}
cX:
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cI + p1
	goto l
cn:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(O) <= 255 {
		goto cY
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(O) <= 65535 {
		goto cZ
	}
	if uint32(f1) <= uint32(ax+5) {
		goto c0
	}
	f3 = ax
c1:
	pA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = f3 + pA
	*(*uint8)(unsafe.Add(a, uint32(bq)+4)) = uint8(O)
	pB = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bq)+3)) = uint8(pB)
	f4 = 16
	pC = int32(uint32(O) >> (uint(f4) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bq)+2)) = uint8(pC)
	pD = int32(uint32(O) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bq)+1)) = uint8(pD)
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(f4)
	cC = 5
ab:
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cC + pE
	goto l
cY:
	pl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(pl) <= uint32(ax+2) {
		goto c2
	}
	fZ = ax
c3:
	pp = *(*int32)(unsafe.Add(a, uint32(l0)))
	f0 = fZ + pp
	*(*uint8)(unsafe.Add(a, uint32(f0)+1)) = uint8(O)
	pq = 14
	*(*uint8)(unsafe.Add(a, uint32(f0))) = uint8(pq)
	cC = 2
	goto ab
c2:
	m.StepsLeft = b - 1
	pm = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	if pm != 0 {
		goto b
	}
	po = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fZ = po
	goto c3
cZ:
	if uint32(f1) <= uint32(ax+3) {
		goto c4
	}
	f2 = ax
c5:
	pu = *(*int32)(unsafe.Add(a, uint32(l0)))
	cB = f2 + pu
	*(*uint8)(unsafe.Add(a, uint32(cB)+2)) = uint8(O)
	pv = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cB)+1)) = uint8(pv)
	pw = 15
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(pw)
	cC = 3
	goto ab
c4:
	m.StepsLeft = b - 1
	pr = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	if pr != 0 {
		goto b
	}
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f2 = pt
	goto c5
c0:
	m.StepsLeft = b - 1
	px = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	if px != 0 {
		goto b
	}
	pz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f3 = pz
	goto c1
cR:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	goto b
cS:
	pH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cD = h + 2
	if uint32(pH) <= uint32(ay+cD) {
		goto c6
	}
	f6 = ay
c7:
	pL = *(*int32)(unsafe.Add(a, uint32(l0)))
	cE = f6 + pL
	*(*uint8)(unsafe.Add(a, uint32(cE)+1)) = uint8(h)
	pM = 17
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(pM)
	cH = cE
	cI = cD
	cJ = 2
	goto aa
c6:
	m.StepsLeft = b - 1
	pI = Fn85(m, l0, cD)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	if pI != 0 {
		goto b
	}
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f6 = pK
	goto c7
cT:
	cF = h + 3
	if uint32(f7) <= uint32(ay+cF) {
		goto c8
	}
	f8 = ay
c9:
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = f8 + pQ
	*(*uint8)(unsafe.Add(a, uint32(b2)+2)) = uint8(h)
	pR = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b2)+1)) = uint8(pR)
	pS = 18
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(pS)
	cH = b2
	cI = cF
	cJ = 3
	goto aa
c8:
	m.StepsLeft = b - 1
	pN = Fn85(m, l0, cF)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if pN != 0 {
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f8 = pP
	goto c9
cU:
	m.StepsLeft = b - 1
	pT = Fn85(m, l0, cG)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if pT != 0 {
		goto b
	}
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f9 = pV
	goto cV
cW:
	base.MemoryCopy(m, cH+cJ, aw+16, h)
	goto cX
b4:
	gb = bl
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8516753, 0)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	d = z
	goto c
bX:
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(qe) <= uint32(aA+2) {
		goto da
	}
	gi = aA
db:
	qi = *(*int32)(unsafe.Add(a, uint32(l0)))
	gj = gi + qi
	*(*uint8)(unsafe.Add(a, uint32(gj)+1)) = uint8(C)
	qj = 1
	*(*uint8)(unsafe.Add(a, uint32(gj))) = uint8(qj)
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = qk + 2
	goto d
da:
	m.StepsLeft = b - 1
	qf = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	if qf != 0 {
		d = z
		goto c
	}
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gi = qh
	goto db
bY:
	if uint32(gk) <= uint32(aA+3) {
		goto dc
	}
	gl = aA
dd:
	qo = *(*int32)(unsafe.Add(a, uint32(l0)))
	cM = gl + qo
	*(*uint8)(unsafe.Add(a, uint32(cM)+2)) = uint8(C)
	qp = int32(uint32(C) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cM)+1)) = uint8(qp)
	qq = 2
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(qq)
	qr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = qr + 3
	goto d
dc:
	m.StepsLeft = b - 1
	ql = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql != 0 {
		d = z
		goto c
	}
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gl = qn
	goto dd
bZ:
	m.StepsLeft = b - 1
	qs = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	if qs != 0 {
		d = z
		goto c
	}
	qu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gm = qu
	goto b0
bQ:
	cN = 0
	goto bR
bS:
	gp = cN
	goto bT
bU:
	m.StepsLeft = b - 1
	qI = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	if qI != 0 {
		d = gq
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gu = gt
	gv = gt + 1
	goto bV
de:
	if gB&268435456 != 0 {
		goto df
	}
	tb = *(*int32)(unsafe.Add(a, uint32(g)+232))
	if tb != 0 {
		goto dg
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g)+264))
	if iz != 0 {
		goto dh
	}
	dz = *(*int32)(unsafe.Add(a, _consts[1]))
	xD = base.B2i32(g != dz)
	if xD == 0 {
		goto di
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+4)))
	if xJ&64 != 0 {
		u = bF
		goto D
	}
	xK = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = xK + 1
	u = bF
D:
	bG = l0 + 16
	xL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+88, bG, u, xL)
	a = m.M
	b = m.StepsLeft
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	xN = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch xN {
	case 0:
		goto dj
	case 1:
		goto dk
	default:
		goto j
	}
bL:
	gx = 1
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	gy = qO + gx
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = gy
	if gy == 0 {
		goto dl
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if qQ == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	qR = Fn84(m, l0+48)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	if qR != 0 {
		goto E
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = gz + 1
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	qT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cP = qU + gz<<4
	gA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = qT
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO
	if gA&65280 == 0 {
		goto E
	}
	qV = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = qV + 1
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(cQ)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if gB&536870916 == 0 {
		goto de
	}
	qW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = qW + 16
	gC = 0
	m.StepsLeft = b - 1
	qX = Fn10179(m, gC, gC, 8771251, c - -64)
	a = m.M
	b = m.StepsLeft
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	goto b
dl:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8516753, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	d = gx
	goto c
bM:
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(qZ) <= uint32(aB+2) {
		goto dm
	}
	gD = aB
dn:
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	gE = gD + q3
	*(*uint8)(unsafe.Add(a, uint32(gE)+1)) = uint8(D)
	q4 = 34
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(q4)
	q5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q5 + 2
	goto d
dm:
	m.StepsLeft = b - 1
	q0 = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	if q0 != 0 {
		goto b
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gD = q2
	goto dn
bN:
	if uint32(gF) <= uint32(aB+3) {
		goto do
	}
	gG = aB
dp:
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = gG + q9
	*(*uint8)(unsafe.Add(a, uint32(cR)+2)) = uint8(D)
	ra = int32(uint32(D) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cR)+1)) = uint8(ra)
	rb = 35
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(rb)
	rc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = rc + 3
	goto d
do:
	m.StepsLeft = b - 1
	q6 = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	if q6 != 0 {
		goto b
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = q8
	goto dp
bO:
	m.StepsLeft = b - 1
	rd = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	if rd != 0 {
		goto b
	}
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gH = rf
	goto bP
df:
	gI = l0 + 16
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	rm = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+88, gI, cS, rm)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	ro = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch ro {
	case 0:
		goto dq
	case 1:
		goto dr
	default:
		goto b
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aE
	ak = 1
	gY = aE + ak
	sf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(sf) <= uint32(gY) {
		goto ds
	}
	g0 = aE
	g1 = gY
dt:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g1
	si = *(*int32)(unsafe.Add(a, uint32(l0)))
	sj = 39
	*(*uint8)(unsafe.Add(a, uint32(si+g0))) = uint8(sj)
	cX = *(*int32)(unsafe.Add(a, uint32(cQ)+32))
	i = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	if i == 0 {
		goto du
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if sp != 0 {
		goto F
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if sq != 1 {
		goto F
	}
	sr = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+88, gI, cX, sr)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	st = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch st {
	case 0:
		goto F
	case 1:
		goto dv
	default:
		d = ak
		goto c
	}
dr:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(P) <= 255 {
		goto dw
	}
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(P) <= 65535 {
		goto dx
	}
	if uint32(gV) <= uint32(aD+5) {
		goto dy
	}
	gX = aD
dz:
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = gX + r9
	*(*uint8)(unsafe.Add(a, uint32(bu)+4)) = uint8(P)
	sa = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bu)+3)) = uint8(sa)
	sb = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bu)+2)) = uint8(sb)
	sc = int32(uint32(P) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bu)+1)) = uint8(sc)
	sd = 28
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(sd)
	se = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = se + 5
	goto s
dq:
	rp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gJ = rp + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = gJ
	if gJ == 0 {
		goto dA
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	if uint32(r) <= 255 {
		goto dB
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= 65535 {
		goto dC
	}
	gQ = 5
	if uint32(gN) <= uint32(aC+gQ) {
		goto dD
	}
	gR = aC
dE:
	rG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = gR + rG
	*(*uint8)(unsafe.Add(a, uint32(bt)+4)) = uint8(r)
	rH = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bt)+3)) = uint8(rH)
	rI = int32(uint32(r) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bt)+2)) = uint8(rI)
	rJ = int32(uint32(r) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bt)+1)) = uint8(rJ)
	rK = 25
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(rK)
	cU = gQ
ac:
	rL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cV = rL + cU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cV
	rM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(rM) <= uint32(r+cV) {
		goto dF
	}
	gS = cV
dG:
	if r != 0 {
		goto dH
	}
dI:
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = rR + r
	goto s
dA:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	goto b
dB:
	gK = 2
	rr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(rr) <= uint32(aC+gK) {
		goto dJ
	}
	gL = aC
dK:
	rv = *(*int32)(unsafe.Add(a, uint32(l0)))
	gM = gL + rv
	*(*uint8)(unsafe.Add(a, uint32(gM)+1)) = uint8(r)
	rw = 23
	*(*uint8)(unsafe.Add(a, uint32(gM))) = uint8(rw)
	cU = gK
	goto ac
dJ:
	m.StepsLeft = b - 1
	rs = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	if rs != 0 {
		goto b
	}
	ru = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gL = ru
	goto dK
dC:
	gO = 3
	if uint32(gN) <= uint32(aC+gO) {
		goto dL
	}
	gP = aC
dM:
	rA = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = gP + rA
	*(*uint8)(unsafe.Add(a, uint32(cT)+2)) = uint8(r)
	rB = int32(uint32(r) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cT)+1)) = uint8(rB)
	rC = 24
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(rC)
	cU = gO
	goto ac
dL:
	m.StepsLeft = b - 1
	rx = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	if rx != 0 {
		goto b
	}
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gP = rz
	goto dM
dD:
	m.StepsLeft = b - 1
	rD = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	if rD != 0 {
		goto b
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gR = rF
	goto dE
dF:
	m.StepsLeft = b - 1
	rN = Fn85(m, l0, r)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	if rN != 0 {
		goto b
	}
	rP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gS = rP
	goto dG
dH:
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, rQ+gS, cS+16, r)
	goto dI
dw:
	rS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(rS) <= uint32(aD+2) {
		goto dN
	}
	gT = aD
dO:
	rW = *(*int32)(unsafe.Add(a, uint32(l0)))
	gU = gT + rW
	*(*uint8)(unsafe.Add(a, uint32(gU)+1)) = uint8(P)
	rX = 26
	*(*uint8)(unsafe.Add(a, uint32(gU))) = uint8(rX)
	rY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = rY + 2
	goto s
dN:
	m.StepsLeft = b - 1
	rT = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if rT != 0 {
		goto b
	}
	rV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gT = rV
	goto dO
dx:
	if uint32(gV) <= uint32(aD+3) {
		goto dP
	}
	gW = aD
dQ:
	r2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = gW + r2
	*(*uint8)(unsafe.Add(a, uint32(cW)+2)) = uint8(P)
	r3 = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cW)+1)) = uint8(r3)
	r4 = 27
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(r4)
	r5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = r5 + 3
	goto s
dP:
	m.StepsLeft = b - 1
	rZ = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	if rZ != 0 {
		goto b
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gW = r1
	goto dQ
dy:
	m.StepsLeft = b - 1
	r6 = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	if r6 != 0 {
		goto b
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gX = r8
	goto dz
ds:
	m.StepsLeft = b - 1
	sg = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	if sg != 0 {
		d = ak
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g0 = gZ
	g1 = gZ + 1
	goto dt
du:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g3 = g2 + 1
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(sk) <= uint32(g3) {
		goto dR
	}
	g5 = g2
	g6 = g3
dS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g6
	sn = *(*int32)(unsafe.Add(a, uint32(l0)))
	so = 13
	*(*uint8)(unsafe.Add(a, uint32(sn+g5))) = uint8(so)
	goto d
dR:
	m.StepsLeft = b - 1
	sl = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	if sl != 0 {
		d = ak
		goto c
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g5 = g4
	g6 = g4 + 1
	goto dS
F:
	sO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	hg = sO + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = hg
	if hg == 0 {
		goto dT
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) <= 255 {
		goto dU
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(i) <= 65535 {
		goto dV
	}
	hm = 5
	c3 = i + hm
	if uint32(hj) <= uint32(aG+c3) {
		goto dW
	}
	hn = aG
dX:
	s5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = hn + s5
	*(*uint8)(unsafe.Add(a, uint32(aH)+4)) = uint8(i)
	s6 = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aH)+3)) = uint8(s6)
	s7 = int32(uint32(i) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aH)+2)) = uint8(s7)
	s8 = int32(uint32(i) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aH)+1)) = uint8(s8)
	s9 = 19
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(s9)
	c4 = aH
	c5 = c3
	c6 = hm
ad:
	if i != 0 {
		goto dY
	}
dZ:
	ta = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ta + c5
	goto d
dv:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(Q) <= 255 {
		goto d0
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Q) <= 65535 {
		goto d1
	}
	hd = 5
	if uint32(ha) <= uint32(aF+hd) {
		goto d2
	}
	he = aF
d3:
	sJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = he + sJ
	*(*uint8)(unsafe.Add(a, uint32(bv)+4)) = uint8(Q)
	sK = int32(uint32(Q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bv)+3)) = uint8(sK)
	hf = 16
	sL = int32(uint32(Q) >> (uint(hf) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bv)+2)) = uint8(sL)
	sM = int32(uint32(Q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bv)+1)) = uint8(sM)
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(hf)
	cZ = hd
ae:
	sN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = sN + cZ
	goto d
d0:
	g7 = 2
	su = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(su) <= uint32(aF+g7) {
		goto d4
	}
	g8 = aF
d5:
	sy = *(*int32)(unsafe.Add(a, uint32(l0)))
	g9 = g8 + sy
	*(*uint8)(unsafe.Add(a, uint32(g9)+1)) = uint8(Q)
	sz = 14
	*(*uint8)(unsafe.Add(a, uint32(g9))) = uint8(sz)
	cZ = g7
	goto ae
d4:
	m.StepsLeft = b - 1
	sv = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	if sv != 0 {
		d = ak
		goto c
	}
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g8 = sx
	goto d5
d1:
	hb = 3
	if uint32(ha) <= uint32(aF+hb) {
		goto d6
	}
	hc = aF
d7:
	sD = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = hc + sD
	*(*uint8)(unsafe.Add(a, uint32(cY)+2)) = uint8(Q)
	sE = int32(uint32(Q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cY)+1)) = uint8(sE)
	sF = 15
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(sF)
	cZ = hb
	goto ae
d6:
	m.StepsLeft = b - 1
	sA = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	if sA != 0 {
		d = ak
		goto c
	}
	sC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hc = sC
	goto d7
d2:
	m.StepsLeft = b - 1
	sG = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if sG != 0 {
		d = ak
		goto c
	}
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	he = sI
	goto d3
dT:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	d = ak
	goto c
dU:
	hh = 2
	sQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c0 = i + hh
	if uint32(sQ) <= uint32(aG+c0) {
		goto d8
	}
	hi = aG
d9:
	sU = *(*int32)(unsafe.Add(a, uint32(l0)))
	c1 = hi + sU
	*(*uint8)(unsafe.Add(a, uint32(c1)+1)) = uint8(i)
	sV = 17
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(sV)
	c4 = c1
	c5 = c0
	c6 = hh
	goto ad
d8:
	m.StepsLeft = b - 1
	sR = Fn85(m, l0, c0)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	if sR != 0 {
		goto b
	}
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hi = sT
	goto d9
dV:
	hk = 3
	c2 = i + hk
	if uint32(hj) <= uint32(aG+c2) {
		goto ea
	}
	hl = aG
eb:
	sZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b3 = hl + sZ
	*(*uint8)(unsafe.Add(a, uint32(b3)+2)) = uint8(i)
	s0 = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b3)+1)) = uint8(s0)
	s1 = 18
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(s1)
	c4 = b3
	c5 = c2
	c6 = hk
	goto ad
ea:
	m.StepsLeft = b - 1
	sW = Fn85(m, l0, c2)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	if sW != 0 {
		goto b
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hl = sY
	goto eb
dW:
	m.StepsLeft = b - 1
	s2 = Fn85(m, l0, c3)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	if s2 != 0 {
		goto b
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hn = s4
	goto dX
dY:
	base.MemoryCopy(m, c4+c6, cX+16, i)
	goto dZ
dg:
	tc = 75574940
	td = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = td + 1
	ho = *(*int32)(unsafe.Add(a, uint32(e)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+16))
	te = *(*int32)(unsafe.Add(a, uint32(hp)+232))
	hq = c + 88
	b4 = 0
	m.StepsLeft = b - 1
	Fn10209(m, te, ho, hp, hq, b4, b4, b4, b4)
	a = m.M
	b = m.StepsLeft
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	tg = 75574940
	th = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[2])) = th - 1
	ti = *(*int32)(unsafe.Add(a, _consts[0]))
	if ti != 0 {
		goto ec
	}
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if tk == 7 {
		goto ed
	}
	m.StepsLeft = b - 1
	Fn12036(m, c+88)
	a = m.M
	b = m.StepsLeft
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	tm = *(*int32)(unsafe.Add(a, uint32(e)))
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+16))
	to = *(*int32)(unsafe.Add(a, uint32(tn)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = to + 16
	m.StepsLeft = b - 1
	Fn12113(m, 8410000, c+48)
	a = m.M
	b = m.StepsLeft
	tp = m.ExcPending
	if tp != 0 {
		goto a
	}
ee:
	tq = *(*int32)(unsafe.Add(a, _consts[0]))
	if tq != 0 {
		goto b
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hs = hr + 1
	tr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(tr) <= uint32(hs) {
		goto ef
	}
	hu = hr
	hv = hs
eg:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hv
	hw = 0
	tu = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(tu+hu))) = uint8(hw)
	d = hw
	goto c
ed:
	hx = l0 + 16
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tv = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+72, hx, c7, tv)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	tx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch tx {
	case 0:
		goto eh
	case 1:
		goto ei
	default:
		goto i
	}
ec:
	m.StepsLeft = b - 1
	Fn12036(m, hq)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	ts = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	if ts != 0 {
		goto d
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hu = ht
	hv = ht + 1
	goto eg
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	if uo == 10 {
		goto ej
	}
	hN = c + 88
ek:
	b5 = *(*int32)(unsafe.Add(a, uint32(hN)))
	F = *(*int32)(unsafe.Add(a, uint32(b5)+24))
	if uint32(F) <= 255 {
		goto el
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(F) <= 65535 {
		goto em
	}
	hT = 5
	if uint32(hQ) <= uint32(E+hT) {
		goto en
	}
	hU = E
eo:
	uG = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = hU + uG
	*(*uint8)(unsafe.Add(a, uint32(by)+4)) = uint8(F)
	uH = int32(uint32(F) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(by)+3)) = uint8(uH)
	uI = int32(uint32(F) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(by)+2)) = uint8(uI)
	uJ = int32(uint32(F) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(by)+1)) = uint8(uJ)
	uK = 22
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(uK)
	hV = hT
ep:
	uL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = uL + hV
eq:
	uM = *(*int32)(unsafe.Add(a, uint32(b5)+20))
	uN = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	al = uN
	dd = uM
	b6 = 0
	hW = fe
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dd == 0 {
		goto R
	}
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+8)))
	if uO&4 != 0 {
		goto es
	}
	uP = *(*int32)(unsafe.Add(a, uint32(al)+20))
	uQ = *(*int32)(unsafe.Add(a, uint32(al)+16))
	aK = uQ
	hX = b6
	aL = uP
	hY = al + 24
et:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if de != 12 {
		goto eu
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(al)))
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+8)))
	h0 = hZ
	h1 = uR
ev:
	if h1&255 == 0 {
		goto ew
	}
	if aL == 0 {
		goto ex
	}
	j = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if j == 0 {
		goto ey
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if vm != 0 {
		goto G
	}
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if vn != 1 {
		goto G
	}
	vo = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+72, hx, aL, vo)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	vq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch vq {
	case 0:
		goto G
	case 1:
		goto ez
	default:
		goto e
	}
ei:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(R) <= 255 {
		goto eA
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(R) <= 65535 {
		goto eB
	}
	if uint32(hK) <= uint32(aJ+5) {
		goto eC
	}
	hM = aJ
eD:
	ui = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = hM + ui
	*(*uint8)(unsafe.Add(a, uint32(bx)+4)) = uint8(R)
	uj = int32(uint32(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bx)+3)) = uint8(uj)
	uk = int32(uint32(R) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bx)+2)) = uint8(uk)
	ul = int32(uint32(R) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bx)+1)) = uint8(ul)
	um = 28
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(um)
	un = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = un + 5
	goto t
eh:
	ty = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	hy = ty + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = hy
	if hy == 0 {
		goto eE
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	if uint32(s) <= 255 {
		goto eF
	}
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(s) <= 65535 {
		goto eG
	}
	hF = 5
	if uint32(hC) <= uint32(aI+hF) {
		goto eH
	}
	hG = aI
eI:
	tP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = hG + tP
	*(*uint8)(unsafe.Add(a, uint32(bw)+4)) = uint8(s)
	tQ = int32(uint32(s) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bw)+3)) = uint8(tQ)
	tR = int32(uint32(s) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bw)+2)) = uint8(tR)
	tS = int32(uint32(s) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bw)+1)) = uint8(tS)
	tT = 25
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(tT)
	c9 = hF
af:
	tU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	da = tU + c9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = da
	tV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(tV) <= uint32(s+da) {
		goto eJ
	}
	hH = da
eK:
	if s != 0 {
		goto eL
	}
eM:
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = t0 + s
	goto t
eE:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	goto i
eF:
	hz = 2
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(tA) <= uint32(aI+hz) {
		goto eN
	}
	hA = aI
eO:
	tE = *(*int32)(unsafe.Add(a, uint32(l0)))
	hB = hA + tE
	*(*uint8)(unsafe.Add(a, uint32(hB)+1)) = uint8(s)
	tF = 23
	*(*uint8)(unsafe.Add(a, uint32(hB))) = uint8(tF)
	c9 = hz
	goto af
eN:
	m.StepsLeft = b - 1
	tB = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	tC = m.ExcPending
	if tC != 0 {
		goto a
	}
	if tB != 0 {
		goto i
	}
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hA = tD
	goto eO
eG:
	hD = 3
	if uint32(hC) <= uint32(aI+hD) {
		goto eP
	}
	hE = aI
eQ:
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	c8 = hE + tJ
	*(*uint8)(unsafe.Add(a, uint32(c8)+2)) = uint8(s)
	tK = int32(uint32(s) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c8)+1)) = uint8(tK)
	tL = 24
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(tL)
	c9 = hD
	goto af
eP:
	m.StepsLeft = b - 1
	tG = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	if tG != 0 {
		goto i
	}
	tI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hE = tI
	goto eQ
eH:
	m.StepsLeft = b - 1
	tM = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	if tM != 0 {
		goto i
	}
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hG = tO
	goto eI
eJ:
	m.StepsLeft = b - 1
	tW = Fn85(m, l0, s)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	if tW != 0 {
		goto i
	}
	tY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hH = tY
	goto eK
eL:
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, tZ+hH, c7+16, s)
	goto eM
eA:
	t1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t1) <= uint32(aJ+2) {
		goto eR
	}
	hI = aJ
eS:
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	hJ = hI + t5
	*(*uint8)(unsafe.Add(a, uint32(hJ)+1)) = uint8(R)
	t6 = 26
	*(*uint8)(unsafe.Add(a, uint32(hJ))) = uint8(t6)
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = t7 + 2
	goto t
eR:
	m.StepsLeft = b - 1
	t2 = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	if t2 != 0 {
		goto i
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hI = t4
	goto eS
eB:
	if uint32(hK) <= uint32(aJ+3) {
		goto eT
	}
	hL = aJ
eU:
	ub = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = hL + ub
	*(*uint8)(unsafe.Add(a, uint32(db)+2)) = uint8(R)
	uc = int32(uint32(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(db)+1)) = uint8(uc)
	ud = 27
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(ud)
	ue = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = ue + 3
	goto t
eT:
	m.StepsLeft = b - 1
	t8 = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	if t8 != 0 {
		goto i
	}
	ua = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hL = ua
	goto eU
eC:
	m.StepsLeft = b - 1
	uf = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	if uf != 0 {
		goto i
	}
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hM = uh
	goto eD
ej:
	up = *(*int32)(unsafe.Add(a, uint32(c)+88))
	hN = up + 8
	goto ek
el:
	uq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(uq) <= uint32(E+2) {
		goto eV
	}
	hO = E
eW:
	uu = *(*int32)(unsafe.Add(a, uint32(l0)))
	hP = hO + uu
	*(*uint8)(unsafe.Add(a, uint32(hP)+1)) = uint8(F)
	uv = 20
	*(*uint8)(unsafe.Add(a, uint32(hP))) = uint8(uv)
	uw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = uw + 2
	if F != 0 {
		goto eq
	}
	goto R
eV:
	m.StepsLeft = b - 1
	ur = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	if ur != 0 {
		goto e
	}
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hO = ut
	goto eW
em:
	hR = 3
	if uint32(hQ) <= uint32(E+hR) {
		goto eX
	}
	hS = E
eY:
	uA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dc = hS + uA
	*(*uint8)(unsafe.Add(a, uint32(dc)+2)) = uint8(F)
	uB = int32(uint32(F) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dc)+1)) = uint8(uB)
	uC = 21
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(uC)
	hV = hR
	goto ep
eX:
	m.StepsLeft = b - 1
	ux = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	if ux != 0 {
		goto e
	}
	uz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hS = uz
	goto eY
en:
	m.StepsLeft = b - 1
	uD = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	uE = m.ExcPending
	if uE != 0 {
		goto a
	}
	if uD != 0 {
		goto e
	}
	uF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hU = uF
	goto eo
es:
	aK = b6
	hX = b6 + 1
	aL = hW
	hY = al + 16
	goto et
H:
	al = hY
	dd = dd - 1
	b6 = hX
	hW = aL
	goto er
eu:
	if de != 0 {
		h0 = al
		h1 = de
		goto ev
	}
	goto H
ew:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h3 = h2 + 1
	uS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(uS) <= uint32(h3) {
		goto eZ
	}
	h5 = h2
	h6 = h3
e0:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h6
	uV = *(*int32)(unsafe.Add(a, uint32(l0)))
	uW = 0
	*(*uint8)(unsafe.Add(a, uint32(uV+h5))) = uint8(uW)
	goto H
eZ:
	m.StepsLeft = b - 1
	uT = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	if uT != 0 {
		goto e
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h5 = h4
	h6 = h4 + 1
	goto e0
m:
	m.StepsLeft = b - 1
	v8 = Fn86(m, l0, h0)
	a = m.M
	b = m.StepsLeft
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	if v8 != 0 {
		goto e
	}
	goto H
ex:
	h7 = aK >> 31
	S = aK ^ h7 - h7
	if uint32(S) <= 255 {
		goto e1
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(S) <= 65535 {
		goto e2
	}
	if uint32(ic) <= uint32(b7+5) {
		goto e3
	}
	ih = b7
e4:
	vc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = ih + vc
	*(*uint8)(unsafe.Add(a, uint32(bz)+4)) = uint8(S)
	vd = int32(uint32(S) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bz)+3)) = uint8(vd)
	ve = int32(uint32(S) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bz)+2)) = uint8(ve)
	vf = int32(uint32(S) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bz)+1)) = uint8(vf)
	if 0 <= aK {
		goto e5
	}
	ii = 11
e6:
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(ii)
	vg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = vg + 5
	goto m
e1:
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(uX) <= uint32(h8+2) {
		goto e7
	}
	h9 = h8
e8:
	u1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ia = h9 + u1
	*(*uint8)(unsafe.Add(a, uint32(ia)+1)) = uint8(S)
	if 0 <= aK {
		goto e9
	}
	ib = 7
fa:
	*(*uint8)(unsafe.Add(a, uint32(ia))) = uint8(ib)
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u2 + 2
	goto m
e7:
	m.StepsLeft = b - 1
	uY = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	if uY != 0 {
		goto e
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h9 = u0
	goto e8
e9:
	ib = 6
	goto fa
e2:
	if uint32(ic) <= uint32(b7+3) {
		goto fb
	}
	id = b7
fc:
	u6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	df = id + u6
	*(*uint8)(unsafe.Add(a, uint32(df)+2)) = uint8(S)
	ie = 8
	u7 = int32(uint32(S) >> (uint(ie) % 32))
	*(*uint8)(unsafe.Add(a, uint32(df)+1)) = uint8(u7)
	if 0 <= aK {
		goto fd
	}
	ig = 9
fe:
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(ig)
	u8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u8 + 3
	goto m
fb:
	m.StepsLeft = b - 1
	u3 = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	if u3 != 0 {
		goto e
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	id = u5
	goto fc
fd:
	ig = ie
	goto fe
e3:
	m.StepsLeft = b - 1
	u9 = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	if u9 != 0 {
		goto e
	}
	vb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ih = vb
	goto e4
e5:
	ii = 10
	goto e6
ey:
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ik = ij + 1
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(vh) <= uint32(ik) {
		goto ff
	}
	im = ij
	in = ik
fg:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = in
	vk = *(*int32)(unsafe.Add(a, uint32(l0)))
	vl = 13
	*(*uint8)(unsafe.Add(a, uint32(vk+im))) = uint8(vl)
	goto m
ff:
	m.StepsLeft = b - 1
	vi = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	if vi != 0 {
		goto e
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	im = il
	in = il + 1
	goto fg
G:
	vL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	iu = vL + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = iu
	if iu == 0 {
		goto fh
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) <= 255 {
		goto fi
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(j) <= 65535 {
		goto fj
	}
	dl = j + 5
	if uint32(iw) <= uint32(aN+dl) {
		goto fk
	}
	iy = aN
fl:
	v2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = iy + v2
	*(*uint8)(unsafe.Add(a, uint32(aO)+4)) = uint8(j)
	v3 = int32(uint32(j) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aO)+3)) = uint8(v3)
	v4 = int32(uint32(j) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aO)+2)) = uint8(v4)
	v5 = int32(uint32(j) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aO)+1)) = uint8(v5)
	v6 = 19
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(v6)
	dm = aO
	dn = dl
	do = 5
ag:
	if j != 0 {
		goto fm
	}
fn:
	v7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dn + v7
	goto m
ez:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(T) <= 255 {
		goto fo
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(T) <= 65535 {
		goto fp
	}
	if uint32(iq) <= uint32(aM+5) {
		goto fq
	}
	is = aM
fr:
	vG = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = is + vG
	*(*uint8)(unsafe.Add(a, uint32(bA)+4)) = uint8(T)
	vH = int32(uint32(T) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bA)+3)) = uint8(vH)
	it = 16
	vI = int32(uint32(T) >> (uint(it) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bA)+2)) = uint8(vI)
	vJ = int32(uint32(T) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bA)+1)) = uint8(vJ)
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(it)
	dh = 5
ah:
	vK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dh + vK
	goto m
fo:
	vr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(vr) <= uint32(aM+2) {
		goto fs
	}
	io = aM
ft:
	vv = *(*int32)(unsafe.Add(a, uint32(l0)))
	ip = io + vv
	*(*uint8)(unsafe.Add(a, uint32(ip)+1)) = uint8(T)
	vw = 14
	*(*uint8)(unsafe.Add(a, uint32(ip))) = uint8(vw)
	dh = 2
	goto ah
fs:
	m.StepsLeft = b - 1
	vs = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	if vs != 0 {
		goto e
	}
	vu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = vu
	goto ft
fp:
	if uint32(iq) <= uint32(aM+3) {
		goto fu
	}
	ir = aM
fv:
	vA = *(*int32)(unsafe.Add(a, uint32(l0)))
	dg = ir + vA
	*(*uint8)(unsafe.Add(a, uint32(dg)+2)) = uint8(T)
	vB = int32(uint32(T) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dg)+1)) = uint8(vB)
	vC = 15
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(vC)
	dh = 3
	goto ah
fu:
	m.StepsLeft = b - 1
	vx = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	if vx != 0 {
		goto e
	}
	vz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ir = vz
	goto fv
fq:
	m.StepsLeft = b - 1
	vD = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	vE = m.ExcPending
	if vE != 0 {
		goto a
	}
	if vD != 0 {
		goto e
	}
	vF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	is = vF
	goto fr
fh:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	vM = m.ExcPending
	if vM != 0 {
		goto a
	}
	goto e
fi:
	vN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	di = j + 2
	if uint32(vN) <= uint32(aN+di) {
		goto fw
	}
	iv = aN
fx:
	vR = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = iv + vR
	*(*uint8)(unsafe.Add(a, uint32(dj)+1)) = uint8(j)
	vS = 17
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(vS)
	dm = dj
	dn = di
	do = 2
	goto ag
fw:
	m.StepsLeft = b - 1
	vO = Fn85(m, l0, di)
	a = m.M
	b = m.StepsLeft
	vP = m.ExcPending
	if vP != 0 {
		goto a
	}
	if vO != 0 {
		goto e
	}
	vQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iv = vQ
	goto fx
fj:
	dk = j + 3
	if uint32(iw) <= uint32(aN+dk) {
		goto fy
	}
	ix = aN
fz:
	vW = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = ix + vW
	*(*uint8)(unsafe.Add(a, uint32(b8)+2)) = uint8(j)
	vX = int32(uint32(j) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b8)+1)) = uint8(vX)
	vY = 18
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(vY)
	dm = b8
	dn = dk
	do = 3
	goto ag
fy:
	m.StepsLeft = b - 1
	vT = Fn85(m, l0, dk)
	a = m.M
	b = m.StepsLeft
	vU = m.ExcPending
	if vU != 0 {
		goto a
	}
	if vT != 0 {
		goto e
	}
	vV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ix = vV
	goto fz
fk:
	m.StepsLeft = b - 1
	vZ = Fn85(m, l0, dl)
	a = m.M
	b = m.StepsLeft
	v0 = m.ExcPending
	if v0 != 0 {
		goto a
	}
	if vZ != 0 {
		goto e
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iy = v1
	goto fl
fm:
	base.MemoryCopy(m, dm+do, aL+16, j)
	goto fn
dh:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = iA
	m.StepsLeft = b - 1
	wa = m.T0[iz].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, c+72, c+104, iA)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	iB = *(*int32)(unsafe.Add(a, _consts[0]))
	if wa|iB == 0 {
		goto fA
	}
	if iB != 0 {
		goto g
	}
	i0 = 1
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i2 = i1 + i0
	xz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(xz) <= uint32(i2) {
		goto fB
	}
	i4 = i1
	i5 = i2
fC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i5
	i6 = 0
	xC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(xC+i4))) = uint8(i6)
	bZ = i6
	goto r
fA:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	wc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+88, l0+16, dp, wc)
	a = m.M
	b = m.StepsLeft
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	we = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch we {
	case 0:
		goto fD
	case 1:
		goto fE
	default:
		goto g
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	V = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if uint32(V) <= 255 {
		goto fF
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(V) <= 65535 {
		goto fG
	}
	iX = 5
	if uint32(iU) <= uint32(G+iX) {
		goto fH
	}
	iY = G
fI:
	xk = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = iY + xk
	*(*uint8)(unsafe.Add(a, uint32(bD)+4)) = uint8(V)
	xl = int32(uint32(V) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bD)+3)) = uint8(xl)
	xm = int32(uint32(V) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bD)+2)) = uint8(xm)
	xn = int32(uint32(V) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bD)+1)) = uint8(xn)
	xo = 31
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(xo)
	dv = iX
ai:
	xp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dw = xp + dv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dw
	xq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if uint32(xq) <= uint32(dx+dw) {
		goto fJ
	}
	dy = dx
	iZ = dw
fK:
	if dy != 0 {
		goto fL
	}
fM:
	xx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	xy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = xx + xy
	bZ = 0
	goto r
fE:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(U) <= 255 {
		goto fN
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(U) <= 65535 {
		goto fO
	}
	if uint32(iO) <= uint32(aQ+5) {
		goto fP
	}
	iQ = aQ
fQ:
	wZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = iQ + wZ
	*(*uint8)(unsafe.Add(a, uint32(bC)+4)) = uint8(U)
	w0 = int32(uint32(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bC)+3)) = uint8(w0)
	w1 = int32(uint32(U) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bC)+2)) = uint8(w1)
	w2 = int32(uint32(U) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bC)+1)) = uint8(w2)
	w3 = 28
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(w3)
	w4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = w4 + 5
	goto u
fD:
	wf = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	iC = wf + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = iC
	if iC == 0 {
		goto fR
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	if uint32(t) <= 255 {
		goto fS
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= 65535 {
		goto fT
	}
	iJ = 5
	if uint32(iG) <= uint32(aP+iJ) {
		goto fU
	}
	iK = aP
fV:
	ww = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = iK + ww
	*(*uint8)(unsafe.Add(a, uint32(bB)+4)) = uint8(t)
	wx = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bB)+3)) = uint8(wx)
	wy = int32(uint32(t) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bB)+2)) = uint8(wy)
	wz = int32(uint32(t) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bB)+1)) = uint8(wz)
	wA = 25
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(wA)
	dr = iJ
aj:
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ds = wB + dr
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ds
	wC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(wC) <= uint32(t+ds) {
		goto fW
	}
	iL = ds
fX:
	if t != 0 {
		goto fY
	}
fZ:
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = wH + t
	goto u
fR:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	wg = m.ExcPending
	if wg != 0 {
		goto a
	}
	goto g
fS:
	iD = 2
	wh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(wh) <= uint32(aP+iD) {
		goto f0
	}
	iE = aP
f1:
	wl = *(*int32)(unsafe.Add(a, uint32(l0)))
	iF = iE + wl
	*(*uint8)(unsafe.Add(a, uint32(iF)+1)) = uint8(t)
	wm = 23
	*(*uint8)(unsafe.Add(a, uint32(iF))) = uint8(wm)
	dr = iD
	goto aj
f0:
	m.StepsLeft = b - 1
	wi = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	if wi != 0 {
		goto g
	}
	wk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iE = wk
	goto f1
fT:
	iH = 3
	if uint32(iG) <= uint32(aP+iH) {
		goto f2
	}
	iI = aP
f3:
	wq = *(*int32)(unsafe.Add(a, uint32(l0)))
	dq = iI + wq
	*(*uint8)(unsafe.Add(a, uint32(dq)+2)) = uint8(t)
	wr = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dq)+1)) = uint8(wr)
	ws = 24
	*(*uint8)(unsafe.Add(a, uint32(dq))) = uint8(ws)
	dr = iH
	goto aj
f2:
	m.StepsLeft = b - 1
	wn = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	if wn != 0 {
		goto g
	}
	wp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iI = wp
	goto f3
fU:
	m.StepsLeft = b - 1
	wt = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	if wt != 0 {
		goto g
	}
	wv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iK = wv
	goto fV
fW:
	m.StepsLeft = b - 1
	wD = Fn85(m, l0, t)
	a = m.M
	b = m.StepsLeft
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	if wD != 0 {
		goto g
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iL = wF
	goto fX
fY:
	wG = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, wG+iL, dp+16, t)
	goto fZ
fN:
	wI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(wI) <= uint32(aQ+2) {
		goto f4
	}
	iM = aQ
f5:
	wM = *(*int32)(unsafe.Add(a, uint32(l0)))
	iN = iM + wM
	*(*uint8)(unsafe.Add(a, uint32(iN)+1)) = uint8(U)
	wN = 26
	*(*uint8)(unsafe.Add(a, uint32(iN))) = uint8(wN)
	wO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = wO + 2
	goto u
f4:
	m.StepsLeft = b - 1
	wJ = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	wK = m.ExcPending
	if wK != 0 {
		goto a
	}
	if wJ != 0 {
		goto g
	}
	wL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iM = wL
	goto f5
fO:
	if uint32(iO) <= uint32(aQ+3) {
		goto f6
	}
	iP = aQ
f7:
	wS = *(*int32)(unsafe.Add(a, uint32(l0)))
	dt = iP + wS
	*(*uint8)(unsafe.Add(a, uint32(dt)+2)) = uint8(U)
	wT = int32(uint32(U) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dt)+1)) = uint8(wT)
	wU = 27
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(wU)
	wV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = wV + 3
	goto u
f6:
	m.StepsLeft = b - 1
	wP = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	if wP != 0 {
		goto g
	}
	wR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iP = wR
	goto f7
fP:
	m.StepsLeft = b - 1
	wW = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	if wW != 0 {
		goto g
	}
	wY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iQ = wY
	goto fQ
fF:
	iR = 2
	w5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(w5) <= uint32(G+iR) {
		goto f8
	}
	iS = G
f9:
	w9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	iT = iS + w9
	*(*uint8)(unsafe.Add(a, uint32(iT)+1)) = uint8(V)
	xa = 29
	*(*uint8)(unsafe.Add(a, uint32(iT))) = uint8(xa)
	dv = iR
	goto ai
f8:
	m.StepsLeft = b - 1
	w6 = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	w7 = m.ExcPending
	if w7 != 0 {
		goto a
	}
	if w6 != 0 {
		goto g
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iS = w8
	goto f9
fG:
	iV = 3
	if uint32(iU) <= uint32(G+iV) {
		goto ga
	}
	iW = G
gb:
	xe = *(*int32)(unsafe.Add(a, uint32(l0)))
	du = iW + xe
	*(*uint8)(unsafe.Add(a, uint32(du)+2)) = uint8(V)
	xf = int32(uint32(V) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(du)+1)) = uint8(xf)
	xg = 30
	*(*uint8)(unsafe.Add(a, uint32(du))) = uint8(xg)
	dv = iV
	goto ai
ga:
	m.StepsLeft = b - 1
	xb = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	if xb != 0 {
		goto g
	}
	xd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iW = xd
	goto gb
fH:
	m.StepsLeft = b - 1
	xh = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	if xh != 0 {
		goto g
	}
	xj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iY = xj
	goto fI
fJ:
	m.StepsLeft = b - 1
	xr = Fn85(m, l0, dx)
	a = m.M
	b = m.StepsLeft
	xs = m.ExcPending
	if xs != 0 {
		goto a
	}
	if xr != 0 {
		goto g
	}
	xt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	xu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dy = xu
	iZ = xt
	goto fK
fL:
	xv = *(*int32)(unsafe.Add(a, uint32(l0)))
	xw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	base.MemoryCopy(m, xv+iZ, xw, dy)
	goto fM
fB:
	m.StepsLeft = b - 1
	xA = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	xB = m.ExcPending
	if xB != 0 {
		goto a
	}
	if xA != 0 {
		bZ = i0
		goto r
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i4 = i3
	i5 = i3 + 1
	goto fC
di:
	b9 = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(cQ)+24))
	if i7 == b9 {
		aR = b9
		goto v
	}
	m.StepsLeft = b - 1
	dA = Fn11433(m, i7, 8718298, 27)
	a = m.M
	b = m.StepsLeft
	if dA == 0 {
		aR = b9
		goto v
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+8)))
	if xE != 6 {
		aR = b9
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(dA)))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+4)))
	if xF&64 != 0 {
		aR = bE
		goto v
	}
	xG = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = xG + 1
	aR = bE
v:
	if aR != 0 {
		u = aR
		goto D
	}
	m.StepsLeft = b - 1
	ar = Fn9551(m)
	a = m.M
	b = m.StepsLeft
	xH = m.ExcPending
	if xH != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 94489280512
	*(*int64)(unsafe.Add(a, uint32(ar))) = 94489280513
	xI = 0
	*(*uint8)(unsafe.Add(a, uint32(ar)+38)) = uint8(xI)
	Iz = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = Iz
	IA = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = IA
	IB = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(ar)+30)) = IB
	u = ar
	goto D
w:
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if yE&64 != 0 {
		goto ak
	}
	yF = *(*int32)(unsafe.Add(a, uint32(u)))
	jn = yF - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = jn
	if jn != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn9526(m, u)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
ak:
	yH = *(*int32)(unsafe.Add(a, _consts[1]))
	if g == yH {
		goto U
	}
	m.StepsLeft = b - 1
	yI = Fn11433(m, g+44, 8571260, 7)
	a = m.M
	b = m.StepsLeft
	if yI == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	aU = Fn9549(m)
	a = m.M
	b = m.StepsLeft
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(aU))) = 94489280513
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(aU)+23)) = uint8(dF)
	yK = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = yK
	yL = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aU)+19)) = yL
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aU
	m.StepsLeft = b - 1
	yM = Fn10206(m, e, c+72, c+88, dF, dF)
	a = m.M
	b = m.StepsLeft
	yN = m.ExcPending
	if yN != 0 {
		goto a
	}
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if yO == 0 {
		goto al
	}
	jo = *(*int32)(unsafe.Add(a, uint32(c)+72))
	yP = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = yP - 1
	*(*int32)(unsafe.Add(a, uint32(jo))) = jp
	if jp != 0 {
		goto al
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn9526(m, yQ)
	a = m.M
	b = m.StepsLeft
	yR = m.ExcPending
	if yR != 0 {
		goto a
	}
al:
	jq = 1
	if yM != 0 {
		w = jq
		goto h
	}
	yS = *(*int32)(unsafe.Add(a, _consts[0]))
	if yS != 0 {
		w = jq
		goto h
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+96)))
	switch dG - 7 {
	case 0:
		goto gc
	case 1:
		goto gd
	default:
		goto a4
	}
dk:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(W) <= 255 {
		goto ge
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(W) <= 65535 {
		goto gf
	}
	if uint32(jk) <= uint32(aT+5) {
		goto gg
	}
	jm = aT
gh:
	yy = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = jm + yy
	*(*uint8)(unsafe.Add(a, uint32(bI)+4)) = uint8(W)
	yz = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bI)+3)) = uint8(yz)
	yA = int32(uint32(W) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bI)+2)) = uint8(yA)
	yB = int32(uint32(W) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bI)+1)) = uint8(yB)
	yC = 28
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(yC)
	yD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = yD + 5
	goto w
dj:
	xO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i8 = xO + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i8
	if i8 == 0 {
		goto gi
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if uint32(v) <= 255 {
		goto gj
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(v) <= 65535 {
		goto gk
	}
	jf = 5
	if uint32(jc) <= uint32(aS+jf) {
		goto gl
	}
	jg = aS
gm:
	x5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bH = jg + x5
	*(*uint8)(unsafe.Add(a, uint32(bH)+4)) = uint8(v)
	x6 = int32(uint32(v) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bH)+3)) = uint8(x6)
	x7 = int32(uint32(v) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bH)+2)) = uint8(x7)
	x8 = int32(uint32(v) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bH)+1)) = uint8(x8)
	x9 = 25
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(x9)
	dC = jf
am:
	ya = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = ya + dC
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dD
	yb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(yb) <= uint32(v+dD) {
		goto gn
	}
	jh = dD
gp:
	if v != 0 {
		goto gq
	}
gr:
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = yg + v
	goto w
gi:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	xP = m.ExcPending
	if xP != 0 {
		goto a
	}
	goto j
gj:
	i9 = 2
	xQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(xQ) <= uint32(aS+i9) {
		goto gs
	}
	ja = aS
gt:
	xU = *(*int32)(unsafe.Add(a, uint32(l0)))
	jb = ja + xU
	*(*uint8)(unsafe.Add(a, uint32(jb)+1)) = uint8(v)
	xV = 23
	*(*uint8)(unsafe.Add(a, uint32(jb))) = uint8(xV)
	dC = i9
	goto am
gs:
	m.StepsLeft = b - 1
	xR = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	xS = m.ExcPending
	if xS != 0 {
		goto a
	}
	if xR != 0 {
		goto j
	}
	xT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ja = xT
	goto gt
gk:
	jd = 3
	if uint32(jc) <= uint32(aS+jd) {
		goto gu
	}
	je = aS
gv:
	xZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = je + xZ
	*(*uint8)(unsafe.Add(a, uint32(dB)+2)) = uint8(v)
	x0 = int32(uint32(v) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dB)+1)) = uint8(x0)
	x1 = 24
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(x1)
	dC = jd
	goto am
gu:
	m.StepsLeft = b - 1
	xW = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	if xW != 0 {
		goto j
	}
	xY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	je = xY
	goto gv
gl:
	m.StepsLeft = b - 1
	x2 = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	if x2 != 0 {
		goto j
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jg = x4
	goto gm
gn:
	m.StepsLeft = b - 1
	yc = Fn85(m, l0, v)
	a = m.M
	b = m.StepsLeft
	yd = m.ExcPending
	if yd != 0 {
		goto a
	}
	if yc != 0 {
		goto j
	}
	ye = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jh = ye
	goto gp
gq:
	yf = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, yf+jh, u+16, v)
	goto gr
ge:
	yh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(yh) <= uint32(aT+2) {
		goto gw
	}
	ji = aT
gx:
	yl = *(*int32)(unsafe.Add(a, uint32(l0)))
	jj = ji + yl
	*(*uint8)(unsafe.Add(a, uint32(jj)+1)) = uint8(W)
	ym = 26
	*(*uint8)(unsafe.Add(a, uint32(jj))) = uint8(ym)
	yn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = yn + 2
	goto w
gw:
	m.StepsLeft = b - 1
	yi = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	if yi != 0 {
		goto j
	}
	yk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ji = yk
	goto gx
gf:
	if uint32(jk) <= uint32(aT+3) {
		goto gy
	}
	jl = aT
gz:
	yr = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = jl + yr
	*(*uint8)(unsafe.Add(a, uint32(dE)+2)) = uint8(W)
	ys = int32(uint32(W) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dE)+1)) = uint8(ys)
	yt = 27
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(yt)
	yu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = yu + 3
	goto w
gy:
	m.StepsLeft = b - 1
	yo = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	yp = m.ExcPending
	if yp != 0 {
		goto a
	}
	if yo != 0 {
		goto j
	}
	yq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jl = yq
	goto gz
gg:
	m.StepsLeft = b - 1
	yv = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	yw = m.ExcPending
	if yw != 0 {
		goto a
	}
	if yv != 0 {
		goto j
	}
	yx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jm = yx
	goto gh
an:
	if aV == 0 {
		goto T
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aV)+24))
	if uint32(H) <= 255 {
		goto gA
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(H) <= 65535 {
		goto gB
	}
	jx = 5
	if uint32(ju) <= uint32(aW+jx) {
		goto gC
	}
	jy = aW
gD:
	ze = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = jy + ze
	*(*uint8)(unsafe.Add(a, uint32(bJ)+4)) = uint8(H)
	zf = int32(uint32(H) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bJ)+3)) = uint8(zf)
	zg = int32(uint32(H) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bJ)+2)) = uint8(zg)
	zh = int32(uint32(H) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bJ)+1)) = uint8(zh)
	zi = 22
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(zi)
	jz = jx
gE:
	zj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = zj + jz
gF:
	m.StepsLeft = b - 1
	x = Fn11805(m, e, 2)
	a = m.M
	b = m.StepsLeft
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	zl = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	zm = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	zn = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	dI = zn
	ca = zm
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dI == 0 {
		goto gH
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(ca+8))))
	if jA != 6 {
		goto gI
	}
	f = *(*int32)(unsafe.Add(a, uint32(ca)))
	jF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if jF == 0 {
		goto gJ
	}
	dJ = jF
gK:
	dK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	zu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(dK+(zu|dJ)<<2)))
	if jG == -1 {
		goto ao
	}
	dL = jG + dK
	jH = *(*int32)(unsafe.Add(a, uint32(dL)+20))
	if jH == f {
		dN = dL
		goto ap
	}
	cb = dL
	cc = jH
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zv = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	if base.B2i32(cc == 0)|base.B2i32(zv != dJ) != 0 {
		goto aq
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	zw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if jI != zw {
		goto aq
	}
	m.StepsLeft = b - 1
	zx = Fn26273(m, cc+16, f+16, jI)
	a = m.M
	b = m.StepsLeft
	if zx == 0 {
		dN = cb
		goto ap
	}
aq:
	jJ = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if jJ == -1 {
		goto ao
	}
	dM = jJ + dK
	jK = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if jK != f {
		cb = dM
		cc = jK
		goto gL
	}
	dN = dM
ap:
	dO = dN
gM:
	if dO != 0 {
		goto gN
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j3 = 16
	Ar = *(*int32)(unsafe.Add(a, uint32(j2)+12))
	ce = f + j3
	As = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Y = Fn9958(m, j2+j3, Ar, ce, As, 0)
	a = m.M
	b = m.StepsLeft
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if j4 == 0 {
		goto gO
	}
	dY = j4
gP:
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	Aw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(dZ+(Aw|dY)<<2)))
	if j5 == -1 {
		goto ar
	}
	d0 = j5 + dZ
	j6 = *(*int32)(unsafe.Add(a, uint32(d0)+20))
	if j6 == Y {
		d2 = d0
		goto as
	}
	cf = d0
	cg = j6
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	if base.B2i32(cg == 0)|base.B2i32(Ax != dY) != 0 {
		goto at
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	Ay = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if j7 != Ay {
		goto at
	}
	m.StepsLeft = b - 1
	Az = Fn26273(m, cg+16, Y+16, j7)
	a = m.M
	b = m.StepsLeft
	if Az == 0 {
		d2 = cf
		goto as
	}
at:
	j8 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if j8 == -1 {
		goto ar
	}
	d1 = j8 + dZ
	j9 = *(*int32)(unsafe.Add(a, uint32(d1)+20))
	if j9 != Y {
		cf = d1
		cg = j9
		goto gQ
	}
	d2 = d1
as:
	d3 = d2
gR:
	if d3 != 0 {
		am = Y
		kA = d3
		goto au
	}
	m.StepsLeft = b - 1
	Fn9526(m, Y)
	a = m.M
	b = m.StepsLeft
	AA = m.ExcPending
	if AA != 0 {
		goto a
	}
	AB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Z = Fn9958(m, 9005166, 1, ce, AB, 0)
	a = m.M
	b = m.StepsLeft
	AC = m.ExcPending
	if AC != 0 {
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if ka == 0 {
		goto gS
	}
	d4 = ka
gT:
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	AF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(d5+(AF|d4)<<2)))
	if kb == -1 {
		goto av
	}
	d6 = kb + d5
	kc = *(*int32)(unsafe.Add(a, uint32(d6)+20))
	if kc == Z {
		d8 = d6
		goto aw
	}
	ch = d6
	ci = kc
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AG = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	if base.B2i32(ci == 0)|base.B2i32(AG != d4) != 0 {
		goto ax
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	AH = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if kd != AH {
		goto ax
	}
	m.StepsLeft = b - 1
	AI = Fn26273(m, ci+16, Z+16, kd)
	a = m.M
	b = m.StepsLeft
	if AI == 0 {
		d8 = ch
		goto aw
	}
ax:
	ke = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if ke == -1 {
		goto av
	}
	d7 = ke + d5
	kf = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	if kf != Z {
		ch = d7
		ci = kf
		goto gU
	}
	d8 = d7
aw:
	d9 = d8
gV:
	if d9 != 0 {
		am = Z
		kA = d9
		goto au
	}
	m.StepsLeft = b - 1
	Fn9526(m, Z)
	a = m.M
	b = m.StepsLeft
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ce
	m.StepsLeft = b - 1
	Fn9113(m, 0, 8, 8427715, c+32)
	a = m.M
	b = m.StepsLeft
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto gW
	}
	AR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if AR != 0 {
		goto I
	}
	AS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if AS != 1 {
		goto I
	}
	AT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+104, bG, f, AT)
	a = m.M
	b = m.StepsLeft
	AU = m.ExcPending
	if AU != 0 {
		goto a
	}
	AV = *(*int32)(unsafe.Add(a, uint32(c)+104))
	switch AV {
	case 0:
		goto I
	case 1:
		goto gX
	default:
		goto f
	}
gd:
	jr = *(*int32)(unsafe.Add(a, uint32(c)+88))
	yU = *(*int32)(unsafe.Add(a, uint32(jr)+20))
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+56))
	m.StepsLeft = b - 1
	yW = m.T0[yV].(func(*base.Module, int32) int32)(m, jr)
	a = m.M
	b = m.StepsLeft
	yX = m.ExcPending
	if yX != 0 {
		goto a
	}
	aV = yW
	goto an
gc:
	yT = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aV = yT
	goto an
gA:
	yY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(yY) <= uint32(aW+2) {
		goto gY
	}
	js = aW
gZ:
	y2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	jt = js + y2
	*(*uint8)(unsafe.Add(a, uint32(jt)+1)) = uint8(H)
	y3 = 20
	*(*uint8)(unsafe.Add(a, uint32(jt))) = uint8(y3)
	y4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y4 + 2
	if H != 0 {
		goto gF
	}
	goto S
gY:
	m.StepsLeft = b - 1
	yZ = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	y0 = m.ExcPending
	if y0 != 0 {
		goto a
	}
	if yZ != 0 {
		w = 1
		goto h
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	js = y1
	goto gZ
gB:
	jv = 3
	if uint32(ju) <= uint32(aW+jv) {
		goto g0
	}
	jw = aW
g1:
	y8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dH = jw + y8
	*(*uint8)(unsafe.Add(a, uint32(dH)+2)) = uint8(H)
	y9 = int32(uint32(H) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dH)+1)) = uint8(y9)
	za = 21
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(za)
	jz = jv
	goto gE
g0:
	m.StepsLeft = b - 1
	y5 = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	if y5 != 0 {
		w = 1
		goto h
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jw = y7
	goto g1
gC:
	m.StepsLeft = b - 1
	zb = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	if zb != 0 {
		w = 1
		goto h
	}
	zd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jy = zd
	goto gD
gH:
	y = 0
	goto k
x:
	dI = dI - 1
	ca = ca + (zl<<1&8 ^ 24)
	goto gG
au:
	n = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if n == 0 {
		goto g2
	}
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if BN != 0 {
		goto J
	}
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if BO != 1 {
		goto J
	}
	BP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+104, bG, am, BP)
	a = m.M
	b = m.StepsLeft
	BQ = m.ExcPending
	if BQ != 0 {
		goto a
	}
	ck = 0
	BR = *(*int32)(unsafe.Add(a, uint32(c)+104))
	switch BR {
	case 0:
		goto J
	case 1:
		goto g3
	default:
		as = ck
	}
n:
	Cz = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if Cz&64 != 0 {
		goto ay
	}
	CA = *(*int32)(unsafe.Add(a, uint32(am)))
	kS = CA - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = kS
	if kS != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn9526(m, am)
	a = m.M
	b = m.StepsLeft
	CB = m.ExcPending
	if CB != 0 {
		goto a
	}
ay:
	kT = 1
	if as == 0 {
		y = kT
		goto k
	}
	m.StepsLeft = b - 1
	CC = Fn90(m, l0, e, kA, g, f)
	a = m.M
	b = m.StepsLeft
	CD = m.ExcPending
	if CD != 0 {
		goto a
	}
	if CC != 0 {
		y = kT
		goto k
	}
	goto x
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = em
	BG = *(*int32)(unsafe.Add(a, uint32(l0)))
	BH = 0
	*(*uint8)(unsafe.Add(a, uint32(BG+el))) = uint8(BH)
	goto x
az:
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	el = kz
	em = kz + 1
	goto K
gI:
	if jA == 0 {
		goto x
	}
	jB = 0
	m.StepsLeft = b - 1
	Fn9113(m, jB, 8, 8675104, jB)
	a = m.M
	b = m.StepsLeft
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jD = jC + 1
	zp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(jD) < uint32(zp) {
		el = jC
		em = jD
		goto K
	}
	jE = 1
	m.StepsLeft = b - 1
	zq = Fn85(m, l0, jE)
	a = m.M
	b = m.StepsLeft
	zr = m.ExcPending
	if zr != 0 {
		goto a
	}
	if zq == 0 {
		goto az
	}
	y = jE
	goto k
gJ:
	m.StepsLeft = b - 1
	zs = Fn11996(m, f)
	a = m.M
	b = m.StepsLeft
	zt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dJ = zt
	goto gK
ao:
	dO = 0
	goto gM
gN:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if k == 0 {
		goto g4
	}
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if zD != 0 {
		goto L
	}
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if zE != 1 {
		goto L
	}
	zF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+104, bG, f, zF)
	a = m.M
	b = m.StepsLeft
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	zH = *(*int32)(unsafe.Add(a, uint32(c)+104))
	switch zH {
	case 0:
		goto L
	case 1:
		goto g5
	default:
		goto f
	}
M:
	m.StepsLeft = b - 1
	Ap = Fn90(m, l0, e, dO, g, f)
	a = m.M
	b = m.StepsLeft
	Aq = m.ExcPending
	if Aq != 0 {
		goto a
	}
	if Ap != 0 {
		goto f
	}
	goto x
g4:
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jM = jL + 1
	zy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(zy) <= uint32(jM) {
		goto g6
	}
	jP = jL
	jQ = jM
g7:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = jQ
	zB = *(*int32)(unsafe.Add(a, uint32(l0)))
	zC = 13
	*(*uint8)(unsafe.Add(a, uint32(zB+jP))) = uint8(zC)
	goto M
g6:
	jN = 1
	m.StepsLeft = b - 1
	zz = Fn85(m, l0, jN)
	a = m.M
	b = m.StepsLeft
	zA = m.ExcPending
	if zA != 0 {
		goto a
	}
	if zz != 0 {
		y = jN
		goto k
	}
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jP = jO
	jQ = jO + 1
	goto g7
L:
	z2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	jX = z2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = jX
	if jX == 0 {
		goto g8
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) <= 255 {
		goto g9
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(k) <= 65535 {
		goto ha
	}
	dU = k + 5
	if uint32(jZ) <= uint32(aY+dU) {
		goto hb
	}
	j1 = aY
hc:
	Aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = j1 + Aj
	*(*uint8)(unsafe.Add(a, uint32(aZ)+4)) = uint8(k)
	Ak = int32(uint32(k) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aZ)+3)) = uint8(Ak)
	Al = int32(uint32(k) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aZ)+2)) = uint8(Al)
	Am = int32(uint32(k) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aZ)+1)) = uint8(Am)
	An = 19
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(An)
	dV = dU
	dW = aZ
	dX = 5
aA:
	if k != 0 {
		goto hd
	}
he:
	Ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dV + Ao
	goto M
g5:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(X) <= 255 {
		goto hf
	}
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(X) <= 65535 {
		goto hg
	}
	if uint32(jT) <= uint32(aX+5) {
		goto hh
	}
	jV = aX
hi:
	zX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = jV + zX
	*(*uint8)(unsafe.Add(a, uint32(bK)+4)) = uint8(X)
	zY = int32(uint32(X) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bK)+3)) = uint8(zY)
	jW = 16
	zZ = int32(uint32(X) >> (uint(jW) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bK)+2)) = uint8(zZ)
	z0 = int32(uint32(X) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bK)+1)) = uint8(z0)
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(jW)
	dQ = 5
aB:
	z1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dQ + z1
	goto M
hf:
	zI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(zI) <= uint32(aX+2) {
		goto hj
	}
	jR = aX
hk:
	zM = *(*int32)(unsafe.Add(a, uint32(l0)))
	jS = jR + zM
	*(*uint8)(unsafe.Add(a, uint32(jS)+1)) = uint8(X)
	zN = 14
	*(*uint8)(unsafe.Add(a, uint32(jS))) = uint8(zN)
	dQ = 2
	goto aB
hj:
	m.StepsLeft = b - 1
	zJ = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	if zJ != 0 {
		goto f
	}
	zL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jR = zL
	goto hk
hg:
	if uint32(jT) <= uint32(aX+3) {
		goto hl
	}
	jU = aX
hm:
	zR = *(*int32)(unsafe.Add(a, uint32(l0)))
	dP = jU + zR
	*(*uint8)(unsafe.Add(a, uint32(dP)+2)) = uint8(X)
	zS = int32(uint32(X) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dP)+1)) = uint8(zS)
	zT = 15
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(zT)
	dQ = 3
	goto aB
hl:
	m.StepsLeft = b - 1
	zO = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
	if zO != 0 {
		goto f
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jU = zQ
	goto hm
hh:
	m.StepsLeft = b - 1
	zU = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	if zU != 0 {
		goto f
	}
	zW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jV = zW
	goto hi
g8:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	z3 = m.ExcPending
	if z3 != 0 {
		goto a
	}
	goto f
g9:
	z4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dR = k + 2
	if uint32(z4) <= uint32(aY+dR) {
		goto hn
	}
	jY = aY
ho:
	z8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dS = jY + z8
	*(*uint8)(unsafe.Add(a, uint32(dS)+1)) = uint8(k)
	z9 = 17
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(z9)
	dV = dR
	dW = dS
	dX = 2
	goto aA
hn:
	m.StepsLeft = b - 1
	z5 = Fn85(m, l0, dR)
	a = m.M
	b = m.StepsLeft
	z6 = m.ExcPending
	if z6 != 0 {
		goto a
	}
	if z5 != 0 {
		goto f
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jY = z7
	goto ho
ha:
	dT = k + 3
	if uint32(jZ) <= uint32(aY+dT) {
		goto hp
	}
	j0 = aY
hq:
	Ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = j0 + Ad
	*(*uint8)(unsafe.Add(a, uint32(cd)+2)) = uint8(k)
	Ae = int32(uint32(k) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cd)+1)) = uint8(Ae)
	Af = 18
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(Af)
	dV = dT
	dW = cd
	dX = 3
	goto aA
hp:
	m.StepsLeft = b - 1
	Aa = Fn85(m, l0, dT)
	a = m.M
	b = m.StepsLeft
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	if Aa != 0 {
		goto f
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j0 = Ac
	goto hq
hb:
	m.StepsLeft = b - 1
	Ag = Fn85(m, l0, dU)
	a = m.M
	b = m.StepsLeft
	Ah = m.ExcPending
	if Ah != 0 {
		goto a
	}
	if Ag != 0 {
		goto f
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j1 = Ai
	goto hc
hd:
	base.MemoryCopy(m, dX+dW, f+16, k)
	goto he
gO:
	m.StepsLeft = b - 1
	Au = Fn11996(m, Y)
	a = m.M
	b = m.StepsLeft
	Av = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dY = Av
	goto gP
ar:
	d3 = 0
	goto gR
gS:
	m.StepsLeft = b - 1
	AD = Fn11996(m, Z)
	a = m.M
	b = m.StepsLeft
	AE = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d4 = AE
	goto gT
av:
	d9 = 0
	goto gV
aC:
	kx = ek + 1
	BD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(kx) < uint32(BD) {
		el = ek
		em = kx
		goto K
	}
	ky = 1
	m.StepsLeft = b - 1
	BE = Fn85(m, l0, ky)
	a = m.M
	b = m.StepsLeft
	BF = m.ExcPending
	if BF != 0 {
		goto a
	}
	if BE != 0 {
		y = ky
		goto k
	}
	goto az
gW:
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kh = kg + 1
	AL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(AL) <= uint32(kh) {
		goto hr
	}
	kk = kg
	kl = kh
hs:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kl
	AO = *(*int32)(unsafe.Add(a, uint32(l0)))
	AP = 13
	*(*uint8)(unsafe.Add(a, uint32(AO+kk))) = uint8(AP)
	AQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ek = AQ
	goto aC
hr:
	ki = 1
	m.StepsLeft = b - 1
	AM = Fn85(m, l0, ki)
	a = m.M
	b = m.StepsLeft
	AN = m.ExcPending
	if AN != 0 {
		goto a
	}
	if AM != 0 {
		y = ki
		goto k
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kk = kj
	kl = kj + 1
	goto hs
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ej
	ek = ej
	goto aC
I:
	Bg = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ks = Bg + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ks
	if ks == 0 {
		goto ht
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) <= 255 {
		goto hu
	}
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l) <= 65535 {
		goto hv
	}
	ef = l + 5
	if uint32(ku) <= uint32(a1+ef) {
		goto hw
	}
	kw = a1
hx:
	Bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = kw + Bx
	*(*uint8)(unsafe.Add(a, uint32(a2)+4)) = uint8(l)
	By = int32(uint32(l) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a2)+3)) = uint8(By)
	Bz = int32(uint32(l) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a2)+2)) = uint8(Bz)
	BA = int32(uint32(l) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(a2)+1)) = uint8(BA)
	BB = 19
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(BB)
	eg = a2
	eh = ef
	ei = 5
aE:
	if l != 0 {
		goto hy
	}
hz:
	BC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = eh + BC
	goto aD
gX:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(aa) <= 255 {
		goto hA
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aa) <= 65535 {
		goto hB
	}
	if uint32(ko) <= uint32(a0+5) {
		goto hC
	}
	kq = a0
hD:
	Bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bL = kq + Bb
	*(*uint8)(unsafe.Add(a, uint32(bL)+4)) = uint8(aa)
	Bc = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bL)+3)) = uint8(Bc)
	kr = 16
	Bd = int32(uint32(aa) >> (uint(kr) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bL)+2)) = uint8(Bd)
	Be = int32(uint32(aa) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bL)+1)) = uint8(Be)
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(kr)
	eb = 5
aF:
	Bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = eb + Bf
	goto aD
hA:
	AW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(AW) <= uint32(a0+2) {
		goto hE
	}
	km = a0
hF:
	A0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	kn = km + A0
	*(*uint8)(unsafe.Add(a, uint32(kn)+1)) = uint8(aa)
	A1 = 14
	*(*uint8)(unsafe.Add(a, uint32(kn))) = uint8(A1)
	eb = 2
	goto aF
hE:
	m.StepsLeft = b - 1
	AX = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	AY = m.ExcPending
	if AY != 0 {
		goto a
	}
	if AX != 0 {
		goto f
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	km = AZ
	goto hF
hB:
	if uint32(ko) <= uint32(a0+3) {
		goto hG
	}
	kp = a0
hH:
	A5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ea = kp + A5
	*(*uint8)(unsafe.Add(a, uint32(ea)+2)) = uint8(aa)
	A6 = int32(uint32(aa) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ea)+1)) = uint8(A6)
	A7 = 15
	*(*uint8)(unsafe.Add(a, uint32(ea))) = uint8(A7)
	eb = 3
	goto aF
hG:
	m.StepsLeft = b - 1
	A2 = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	A3 = m.ExcPending
	if A3 != 0 {
		goto a
	}
	if A2 != 0 {
		goto f
	}
	A4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kp = A4
	goto hH
hC:
	m.StepsLeft = b - 1
	A8 = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	if A8 != 0 {
		goto f
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kq = Ba
	goto hD
ht:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	Bh = m.ExcPending
	if Bh != 0 {
		goto a
	}
	goto f
hu:
	Bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ec = l + 2
	if uint32(Bi) <= uint32(a1+ec) {
		goto hI
	}
	kt = a1
hJ:
	Bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	ed = kt + Bm
	*(*uint8)(unsafe.Add(a, uint32(ed)+1)) = uint8(l)
	Bn = 17
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(Bn)
	eg = ed
	eh = ec
	ei = 2
	goto aE
hI:
	m.StepsLeft = b - 1
	Bj = Fn85(m, l0, ec)
	a = m.M
	b = m.StepsLeft
	Bk = m.ExcPending
	if Bk != 0 {
		goto a
	}
	if Bj != 0 {
		goto f
	}
	Bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kt = Bl
	goto hJ
hv:
	ee = l + 3
	if uint32(ku) <= uint32(a1+ee) {
		goto hK
	}
	kv = a1
hL:
	Br = *(*int32)(unsafe.Add(a, uint32(l0)))
	cj = kv + Br
	*(*uint8)(unsafe.Add(a, uint32(cj)+2)) = uint8(l)
	Bs = int32(uint32(l) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cj)+1)) = uint8(Bs)
	Bt = 18
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(Bt)
	eg = cj
	eh = ee
	ei = 3
	goto aE
hK:
	m.StepsLeft = b - 1
	Bo = Fn85(m, l0, ee)
	a = m.M
	b = m.StepsLeft
	Bp = m.ExcPending
	if Bp != 0 {
		goto a
	}
	if Bo != 0 {
		goto f
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kv = Bq
	goto hL
hw:
	m.StepsLeft = b - 1
	Bu = Fn85(m, l0, ef)
	a = m.M
	b = m.StepsLeft
	Bv = m.ExcPending
	if Bv != 0 {
		goto a
	}
	if Bu != 0 {
		goto f
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kw = Bw
	goto hx
hy:
	base.MemoryCopy(m, ei+eg, ce, l)
	goto hz
y:
	as = 0
	goto n
N:
	as = 1
	goto n
g2:
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kC = kB + 1
	BI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(BI) <= uint32(kC) {
		goto hM
	}
	kE = kB
	kF = kC
hN:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kF
	BL = *(*int32)(unsafe.Add(a, uint32(l0)))
	BM = 13
	*(*uint8)(unsafe.Add(a, uint32(BL+kE))) = uint8(BM)
	goto N
hM:
	m.StepsLeft = b - 1
	BJ = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	if BJ != 0 {
		goto y
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kE = kD
	kF = kD + 1
	goto hN
J:
	Cc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	kM = Cc + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = kM
	if kM == 0 {
		goto hO
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) <= 255 {
		goto hP
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(n) <= 65535 {
		goto hQ
	}
	es = n + 5
	if uint32(kP) <= uint32(a4+es) {
		goto hR
	}
	kR = a4
hS:
	Ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = kR + Ct
	*(*uint8)(unsafe.Add(a, uint32(a5)+4)) = uint8(n)
	Cu = int32(uint32(n) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a5)+3)) = uint8(Cu)
	Cv = int32(uint32(n) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a5)+2)) = uint8(Cv)
	Cw = int32(uint32(n) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(a5)+1)) = uint8(Cw)
	Cx = 19
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(Cx)
	et = a5
	eu = es
	ev = 5
aG:
	if n != 0 {
		goto hT
	}
hU:
	Cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eu + Cy
	goto N
g3:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(ab) <= 255 {
		goto hV
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) <= 65535 {
		goto hW
	}
	if uint32(kI) <= uint32(a3+5) {
		goto hX
	}
	kK = a3
hY:
	B7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = kK + B7
	*(*uint8)(unsafe.Add(a, uint32(bM)+4)) = uint8(ab)
	B8 = int32(uint32(ab) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bM)+3)) = uint8(B8)
	kL = 16
	B9 = int32(uint32(ab) >> (uint(kL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bM)+2)) = uint8(B9)
	Ca = int32(uint32(ab) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bM)+1)) = uint8(Ca)
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(kL)
	eo = 5
aH:
	Cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eo + Cb
	goto N
hV:
	BS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(BS) <= uint32(a3+2) {
		goto hZ
	}
	kG = a3
h0:
	BW = *(*int32)(unsafe.Add(a, uint32(l0)))
	kH = kG + BW
	*(*uint8)(unsafe.Add(a, uint32(kH)+1)) = uint8(ab)
	BX = 14
	*(*uint8)(unsafe.Add(a, uint32(kH))) = uint8(BX)
	eo = 2
	goto aH
hZ:
	m.StepsLeft = b - 1
	BT = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	BU = m.ExcPending
	if BU != 0 {
		goto a
	}
	if BT != 0 {
		as = ck
		goto n
	}
	BV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kG = BV
	goto h0
hW:
	if uint32(kI) <= uint32(a3+3) {
		goto h1
	}
	kJ = a3
h2:
	B1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	en = kJ + B1
	*(*uint8)(unsafe.Add(a, uint32(en)+2)) = uint8(ab)
	B2 = int32(uint32(ab) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(en)+1)) = uint8(B2)
	B3 = 15
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(B3)
	eo = 3
	goto aH
h1:
	m.StepsLeft = b - 1
	BY = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	BZ = m.ExcPending
	if BZ != 0 {
		goto a
	}
	if BY != 0 {
		as = ck
		goto n
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kJ = B0
	goto h2
hX:
	m.StepsLeft = b - 1
	B4 = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	B5 = m.ExcPending
	if B5 != 0 {
		goto a
	}
	if B4 != 0 {
		as = ck
		goto n
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kK = B6
	goto hY
hO:
	kN = 0
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, kN)
	a = m.M
	b = m.StepsLeft
	Cd = m.ExcPending
	if Cd != 0 {
		goto a
	}
	as = kN
	goto n
hP:
	Ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ep = n + 2
	if uint32(Ce) <= uint32(a4+ep) {
		goto h3
	}
	kO = a4
h4:
	Ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	eq = kO + Ci
	*(*uint8)(unsafe.Add(a, uint32(eq)+1)) = uint8(n)
	Cj = 17
	*(*uint8)(unsafe.Add(a, uint32(eq))) = uint8(Cj)
	et = eq
	eu = ep
	ev = 2
	goto aG
h3:
	m.StepsLeft = b - 1
	Cf = Fn85(m, l0, ep)
	a = m.M
	b = m.StepsLeft
	Cg = m.ExcPending
	if Cg != 0 {
		goto a
	}
	if Cf != 0 {
		goto y
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kO = Ch
	goto h4
hQ:
	er = n + 3
	if uint32(kP) <= uint32(a4+er) {
		goto h5
	}
	kQ = a4
h6:
	Cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	cl = kQ + Cn
	*(*uint8)(unsafe.Add(a, uint32(cl)+2)) = uint8(n)
	Co = int32(uint32(n) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cl)+1)) = uint8(Co)
	Cp = 18
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(Cp)
	et = cl
	eu = er
	ev = 3
	goto aG
h5:
	m.StepsLeft = b - 1
	Ck = Fn85(m, l0, er)
	a = m.M
	b = m.StepsLeft
	Cl = m.ExcPending
	if Cl != 0 {
		goto a
	}
	if Ck != 0 {
		goto y
	}
	Cm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kQ = Cm
	goto h6
hR:
	m.StepsLeft = b - 1
	Cq = Fn85(m, l0, es)
	a = m.M
	b = m.StepsLeft
	Cr = m.ExcPending
	if Cr != 0 {
		goto a
	}
	if Cq != 0 {
		goto y
	}
	Cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kR = Cs
	goto hS
hT:
	base.MemoryCopy(m, et+ev, am+16, n)
	goto hU
bJ:
	m.StepsLeft = b - 1
	CG = Fn85(m, l0, 9)
	a = m.M
	b = m.StepsLeft
	CH = m.ExcPending
	if CH != 0 {
		goto a
	}
	if CG != 0 {
		goto b
	}
	CI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kW = CI
	goto bK
bH:
	m.StepsLeft = b - 1
	CN = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	CO = m.ExcPending
	if CO != 0 {
		goto a
	}
	if CN != 0 {
		d = kX
		goto c
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k1 = k0
	k2 = k0 + 1
	goto bI
bF:
	m.StepsLeft = b - 1
	CS = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	CT = m.ExcPending
	if CT != 0 {
		goto a
	}
	if CS != 0 {
		d = k3
		goto c
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k7 = k6
	k8 = k6 + 1
	goto bG
bD:
	m.StepsLeft = b - 1
	CX = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	CY = m.ExcPending
	if CY != 0 {
		goto a
	}
	if CX != 0 {
		d = k9
		goto c
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ld = lc
	le = lc + 1
	goto bE
bx:
	C0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C0) <= uint32(lh+2) {
		goto h7
	}
	li = lh
h8:
	C4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lj = li + C4
	*(*uint8)(unsafe.Add(a, uint32(lj)+1)) = uint8(ad)
	if 0 <= bN {
		goto h9
	}
	lk = 7
ia:
	*(*uint8)(unsafe.Add(a, uint32(lj))) = uint8(lk)
	C5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C5 + 2
	goto d
h7:
	m.StepsLeft = b - 1
	C1 = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	C2 = m.ExcPending
	if C2 != 0 {
		goto a
	}
	if C1 != 0 {
		goto b
	}
	C3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	li = C3
	goto h8
h9:
	lk = 6
	goto ia
by:
	if uint32(ll) <= uint32(cm+3) {
		goto ib
	}
	lm = cm
ic:
	C9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = lm + C9
	*(*uint8)(unsafe.Add(a, uint32(ew)+2)) = uint8(ad)
	ln = 8
	Da = int32(uint32(ad) >> (uint(ln) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ew)+1)) = uint8(Da)
	if 0 <= bN {
		goto id
	}
	lo = 9
ie:
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(lo)
	Db = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Db + 3
	goto d
ib:
	m.StepsLeft = b - 1
	C6 = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	C7 = m.ExcPending
	if C7 != 0 {
		goto a
	}
	if C6 != 0 {
		goto b
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lm = C8
	goto ic
id:
	lo = ln
	goto ie
bz:
	m.StepsLeft = b - 1
	Dc = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	Dd = m.ExcPending
	if Dd != 0 {
		goto a
	}
	if Dc != 0 {
		goto b
	}
	De = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lp = De
	goto bA
bB:
	lq = 10
	goto bC
bv:
	lr = 1
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lt = ls + lr
	Dk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Dk) <= uint32(lt) {
		goto ig
	}
	lv = ls
	lw = lt
ih:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = lw
	Dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	Do = 13
	*(*uint8)(unsafe.Add(a, uint32(Dn+lv))) = uint8(Do)
	goto d
ig:
	m.StepsLeft = b - 1
	Dl = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	Dm = m.ExcPending
	if Dm != 0 {
		goto a
	}
	if Dl != 0 {
		d = lr
		goto c
	}
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lv = lu
	lw = lu + 1
	goto ih
A:
	lG = 1
	DO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	lH = DO + lG
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = lH
	if lH == 0 {
		goto ii
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) <= 255 {
		goto ij
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(o) <= 65535 {
		goto ik
	}
	lN = 5
	eD = o + lN
	if uint32(lK) <= uint32(a7+eD) {
		goto il
	}
	lO = a7
im:
	D5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = lO + D5
	*(*uint8)(unsafe.Add(a, uint32(a8)+4)) = uint8(o)
	D6 = int32(uint32(o) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(a8)+3)) = uint8(D6)
	D7 = int32(uint32(o) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a8)+2)) = uint8(D7)
	D8 = int32(uint32(o) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(a8)+1)) = uint8(D8)
	D9 = 19
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(D9)
	eE = a8
	eF = eD
	eG = lN
aI:
	if o != 0 {
		goto in
	}
io:
	Ea = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eF + Ea
	goto d
bw:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(ae) <= 255 {
		goto ip
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ae) <= 65535 {
		goto iq
	}
	lD = 5
	if uint32(lA) <= uint32(a6+lD) {
		goto ir
	}
	lE = a6
is:
	DJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = lE + DJ
	*(*uint8)(unsafe.Add(a, uint32(bQ)+4)) = uint8(ae)
	DK = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bQ)+3)) = uint8(DK)
	lF = 16
	DL = int32(uint32(ae) >> (uint(lF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2)) = uint8(DL)
	DM = int32(uint32(ae) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bQ)+1)) = uint8(DM)
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(lF)
	ez = lD
aJ:
	DN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = DN + ez
	goto d
ip:
	lx = 2
	Du = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Du) <= uint32(a6+lx) {
		goto it
	}
	ly = a6
iu:
	Dy = *(*int32)(unsafe.Add(a, uint32(l0)))
	lz = ly + Dy
	*(*uint8)(unsafe.Add(a, uint32(lz)+1)) = uint8(ae)
	Dz = 14
	*(*uint8)(unsafe.Add(a, uint32(lz))) = uint8(Dz)
	ez = lx
	goto aJ
it:
	m.StepsLeft = b - 1
	Dv = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	Dw = m.ExcPending
	if Dw != 0 {
		goto a
	}
	if Dv != 0 {
		d = bP
		goto c
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ly = Dx
	goto iu
iq:
	lB = 3
	if uint32(lA) <= uint32(a6+lB) {
		goto iv
	}
	lC = a6
iw:
	DD = *(*int32)(unsafe.Add(a, uint32(l0)))
	ey = lC + DD
	*(*uint8)(unsafe.Add(a, uint32(ey)+2)) = uint8(ae)
	DE = int32(uint32(ae) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ey)+1)) = uint8(DE)
	DF = 15
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(DF)
	ez = lB
	goto aJ
iv:
	m.StepsLeft = b - 1
	DA = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	DB = m.ExcPending
	if DB != 0 {
		goto a
	}
	if DA != 0 {
		d = bP
		goto c
	}
	DC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lC = DC
	goto iw
ir:
	m.StepsLeft = b - 1
	DG = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	DH = m.ExcPending
	if DH != 0 {
		goto a
	}
	if DG != 0 {
		d = bP
		goto c
	}
	DI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lE = DI
	goto is
ii:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	DP = m.ExcPending
	if DP != 0 {
		goto a
	}
	d = lG
	goto c
ij:
	lI = 2
	DQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eA = o + lI
	if uint32(DQ) <= uint32(a7+eA) {
		goto ix
	}
	lJ = a7
iy:
	DU = *(*int32)(unsafe.Add(a, uint32(l0)))
	eB = lJ + DU
	*(*uint8)(unsafe.Add(a, uint32(eB)+1)) = uint8(o)
	DV = 17
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(DV)
	eE = eB
	eF = eA
	eG = lI
	goto aI
ix:
	m.StepsLeft = b - 1
	DR = Fn85(m, l0, eA)
	a = m.M
	b = m.StepsLeft
	DS = m.ExcPending
	if DS != 0 {
		goto a
	}
	if DR != 0 {
		goto b
	}
	DT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lJ = DT
	goto iy
ik:
	lL = 3
	eC = o + lL
	if uint32(lK) <= uint32(a7+eC) {
		goto iz
	}
	lM = a7
iA:
	DZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cn = lM + DZ
	*(*uint8)(unsafe.Add(a, uint32(cn)+2)) = uint8(o)
	D0 = int32(uint32(o) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cn)+1)) = uint8(D0)
	D1 = 18
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(D1)
	eE = cn
	eF = eC
	eG = lL
	goto aI
iz:
	m.StepsLeft = b - 1
	DW = Fn85(m, l0, eC)
	a = m.M
	b = m.StepsLeft
	DX = m.ExcPending
	if DX != 0 {
		goto a
	}
	if DW != 0 {
		goto b
	}
	DY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lM = DY
	goto iA
il:
	m.StepsLeft = b - 1
	D2 = Fn85(m, l0, eD)
	a = m.M
	b = m.StepsLeft
	D3 = m.ExcPending
	if D3 != 0 {
		goto a
	}
	if D2 != 0 {
		goto b
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lO = D4
	goto im
in:
	base.MemoryCopy(m, eE+eG, ex+16, o)
	goto io
aK:
	E3 = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	E4 = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	ma = 0
	an = E4
	co = ma
	mb = ma
	eL = E3
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL == 0 {
		goto d
	}
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+8)))
	if E5&4 != 0 {
		goto iC
	}
	E6 = *(*int32)(unsafe.Add(a, uint32(an)+20))
	E7 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	mc = co
	bb = E7
	bc = E6
	md = an + 24
iD:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if me != 12 {
		goto iE
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(an)))
	mf = E8
iF:
	if bc == 0 {
		goto iG
	}
	p = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if p == 0 {
		goto iH
	}
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Fy != 0 {
		goto O
	}
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if Fz != 1 {
		goto O
	}
	FA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+88, l0+16, bc, FA)
	a = m.M
	b = m.StepsLeft
	FB = m.ExcPending
	if FB != 0 {
		goto a
	}
	FC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch FC {
	case 0:
		goto O
	case 1:
		goto iI
	default:
		goto b
	}
iJ:
	l4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(I) <= 65535 {
		goto iK
	}
	l7 = 5
	if uint32(l4) <= uint32(a9+l7) {
		goto iL
	}
	l8 = a9
iM:
	EX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = l8 + EX
	*(*uint8)(unsafe.Add(a, uint32(bT)+4)) = uint8(I)
	EY = int32(uint32(I) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bT)+3)) = uint8(EY)
	EZ = int32(uint32(I) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bT)+2)) = uint8(EZ)
	E0 = int32(uint32(I) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bT)+1)) = uint8(E0)
	E1 = 22
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(E1)
	l9 = l7
iN:
	E2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E2 + l9
	goto aK
bo:
	lQ = bR
	goto bp
bq:
	lR = 1
	Ec = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	lS = Ec + lR
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = lS
	if lS == 0 {
		goto iO
	}
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if Ee == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Ef = Fn84(m, l0+48)
	a = m.M
	b = m.StepsLeft
	Eg = m.ExcPending
	if Eg != 0 {
		goto a
	}
	if Ef != 0 {
		goto P
	}
	lT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = lT + 1
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	Eh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ei = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	eI = Ei + lT<<4
	lU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(eI)+8)) = lU
	*(*int32)(unsafe.Add(a, uint32(eI)+4)) = Eh
	*(*int32)(unsafe.Add(a, uint32(eI))) = eH
	if lU&65280 == 0 {
		goto P
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = Ej + 1
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 255 < uint32(I) {
		goto iJ
	}
	Ek = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Ek) <= uint32(a9+2) {
		goto iP
	}
	lV = a9
iQ:
	Eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	lW = lV + Eo
	*(*uint8)(unsafe.Add(a, uint32(lW)+1)) = uint8(I)
	Ep = 20
	*(*uint8)(unsafe.Add(a, uint32(lW))) = uint8(Ep)
	Eq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Eq + 2
	if I == 0 {
		goto d
	}
	goto aK
iO:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8516753, 0)
	a = m.M
	b = m.StepsLeft
	Ed = m.ExcPending
	if Ed != 0 {
		goto a
	}
	d = lR
	goto c
iP:
	m.StepsLeft = b - 1
	El = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	if El != 0 {
		goto b
	}
	En = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lV = En
	goto iQ
br:
	Er = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Er) <= uint32(ba+2) {
		goto iR
	}
	lX = ba
iS:
	Ev = *(*int32)(unsafe.Add(a, uint32(l0)))
	lY = lX + Ev
	*(*uint8)(unsafe.Add(a, uint32(lY)+1)) = uint8(J)
	Ew = 1
	*(*uint8)(unsafe.Add(a, uint32(lY))) = uint8(Ew)
	Ex = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Ex + 2
	goto d
iR:
	m.StepsLeft = b - 1
	Es = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	Et = m.ExcPending
	if Et != 0 {
		goto a
	}
	if Es != 0 {
		goto b
	}
	Eu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lX = Eu
	goto iS
bs:
	if uint32(lZ) <= uint32(ba+3) {
		goto iT
	}
	l2 = ba
iU:
	EB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eJ = l2 + EB
	*(*uint8)(unsafe.Add(a, uint32(eJ)+2)) = uint8(J)
	EC = int32(uint32(J) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eJ)+1)) = uint8(EC)
	ED = 2
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(ED)
	EE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = EE + 3
	goto d
iT:
	m.StepsLeft = b - 1
	Ey = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	Ez = m.ExcPending
	if Ez != 0 {
		goto a
	}
	if Ey != 0 {
		goto b
	}
	EA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l2 = EA
	goto iU
bt:
	m.StepsLeft = b - 1
	EF = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	EG = m.ExcPending
	if EG != 0 {
		goto a
	}
	if EF != 0 {
		goto b
	}
	EH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l3 = EH
	goto bu
iK:
	l5 = 3
	if uint32(l4) <= uint32(a9+l5) {
		goto iV
	}
	l6 = a9
iW:
	ER = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = l6 + ER
	*(*uint8)(unsafe.Add(a, uint32(eK)+2)) = uint8(I)
	ES = int32(uint32(I) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eK)+1)) = uint8(ES)
	ET = 21
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(ET)
	l9 = l5
	goto iN
iV:
	m.StepsLeft = b - 1
	EO = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	EP = m.ExcPending
	if EP != 0 {
		goto a
	}
	if EO != 0 {
		goto b
	}
	EQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l6 = EQ
	goto iW
iL:
	m.StepsLeft = b - 1
	EU = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	EV = m.ExcPending
	if EV != 0 {
		goto a
	}
	if EU != 0 {
		goto b
	}
	EW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l8 = EW
	goto iM
iC:
	mc = co + 1
	bb = co
	bc = mb
	md = an + 16
	goto iD
aL:
	an = md
	co = mc
	mb = bc
	eL = eL - 1
	goto iB
iE:
	if me != 0 {
		mf = an
		goto iF
	}
	goto aL
o:
	m.StepsLeft = b - 1
	Gk = Fn86(m, l0, mf)
	a = m.M
	b = m.StepsLeft
	Gl = m.ExcPending
	if Gl != 0 {
		goto a
	}
	if Gk != 0 {
		goto b
	}
	goto aL
iG:
	mg = bb >> 31
	af = bb ^ mg - mg
	if uint32(af) <= 255 {
		goto iX
	}
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(af) <= 65535 {
		goto iY
	}
	if uint32(ml) <= uint32(cp+5) {
		goto iZ
	}
	mp = cp
i0:
	Fo = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = mp + Fo
	*(*uint8)(unsafe.Add(a, uint32(bU)+4)) = uint8(af)
	Fp = int32(uint32(af) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bU)+3)) = uint8(Fp)
	Fq = int32(uint32(af) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bU)+2)) = uint8(Fq)
	Fr = int32(uint32(af) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bU)+1)) = uint8(Fr)
	if 0 <= bb {
		goto i1
	}
	mq = 11
i2:
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(mq)
	Fs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Fs + 5
	goto o
iX:
	E9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E9) <= uint32(mh+2) {
		goto i3
	}
	mi = mh
i4:
	Fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	mj = mi + Fd
	*(*uint8)(unsafe.Add(a, uint32(mj)+1)) = uint8(af)
	if 0 <= bb {
		goto i5
	}
	mk = 7
i6:
	*(*uint8)(unsafe.Add(a, uint32(mj))) = uint8(mk)
	Fe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Fe + 2
	goto o
i3:
	m.StepsLeft = b - 1
	Fa = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	Fb = m.ExcPending
	if Fb != 0 {
		goto a
	}
	if Fa != 0 {
		goto b
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mi = Fc
	goto i4
i5:
	mk = 6
	goto i6
iY:
	if uint32(ml) <= uint32(cp+3) {
		goto i7
	}
	mm = cp
i8:
	Fi = *(*int32)(unsafe.Add(a, uint32(l0)))
	eM = mm + Fi
	*(*uint8)(unsafe.Add(a, uint32(eM)+2)) = uint8(af)
	mn = 8
	Fj = int32(uint32(af) >> (uint(mn) % 32))
	*(*uint8)(unsafe.Add(a, uint32(eM)+1)) = uint8(Fj)
	if 0 <= bb {
		goto i9
	}
	mo = 9
ja:
	*(*uint8)(unsafe.Add(a, uint32(eM))) = uint8(mo)
	Fk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Fk + 3
	goto o
i7:
	m.StepsLeft = b - 1
	Ff = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	Fg = m.ExcPending
	if Fg != 0 {
		goto a
	}
	if Ff != 0 {
		goto b
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mm = Fh
	goto i8
i9:
	mo = mn
	goto ja
iZ:
	m.StepsLeft = b - 1
	Fl = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	Fm = m.ExcPending
	if Fm != 0 {
		goto a
	}
	if Fl != 0 {
		goto b
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mp = Fn
	goto i0
i1:
	mq = 10
	goto i2
iH:
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ms = mr + 1
	Ft = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Ft) <= uint32(ms) {
		goto jb
	}
	mv = mr
	mw = ms
jc:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mw
	Fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fx = 13
	*(*uint8)(unsafe.Add(a, uint32(Fw+mv))) = uint8(Fx)
	goto o
jb:
	mt = 1
	m.StepsLeft = b - 1
	Fu = Fn85(m, l0, mt)
	a = m.M
	b = m.StepsLeft
	Fv = m.ExcPending
	if Fv != 0 {
		goto a
	}
	if Fu != 0 {
		d = mt
		goto c
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mv = mu
	mw = mu + 1
	goto jc
O:
	FX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	mD = FX + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = mD
	if mD == 0 {
		goto jd
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) <= 255 {
		goto je
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(p) <= 65535 {
		goto jf
	}
	eS = p + 5
	if uint32(mF) <= uint32(be+eS) {
		goto jg
	}
	mH = be
jh:
	Ge = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = mH + Ge
	*(*uint8)(unsafe.Add(a, uint32(bf)+4)) = uint8(p)
	Gf = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bf)+3)) = uint8(Gf)
	Gg = int32(uint32(p) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bf)+2)) = uint8(Gg)
	Gh = int32(uint32(p) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bf)+1)) = uint8(Gh)
	Gi = 19
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(Gi)
	eT = bf
	eU = eS
	eV = 5
aM:
	if p != 0 {
		goto ji
	}
jj:
	Gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eU + Gj
	goto o
iI:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(ag) <= 255 {
		goto jk
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ag) <= 65535 {
		goto jl
	}
	if uint32(mz) <= uint32(bd+5) {
		goto jm
	}
	mB = bd
jn:
	FS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = mB + FS
	*(*uint8)(unsafe.Add(a, uint32(bV)+4)) = uint8(ag)
	FT = int32(uint32(ag) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bV)+3)) = uint8(FT)
	mC = 16
	FU = int32(uint32(ag) >> (uint(mC) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bV)+2)) = uint8(FU)
	FV = int32(uint32(ag) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bV)+1)) = uint8(FV)
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(mC)
	eO = 5
aN:
	FW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eO + FW
	goto o
jk:
	FD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(FD) <= uint32(bd+2) {
		goto jo
	}
	mx = bd
jp:
	FH = *(*int32)(unsafe.Add(a, uint32(l0)))
	my = mx + FH
	*(*uint8)(unsafe.Add(a, uint32(my)+1)) = uint8(ag)
	FI = 14
	*(*uint8)(unsafe.Add(a, uint32(my))) = uint8(FI)
	eO = 2
	goto aN
jo:
	m.StepsLeft = b - 1
	FE = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	if FE != 0 {
		goto b
	}
	FG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mx = FG
	goto jp
jl:
	if uint32(mz) <= uint32(bd+3) {
		goto jq
	}
	mA = bd
jr:
	FM = *(*int32)(unsafe.Add(a, uint32(l0)))
	eN = mA + FM
	*(*uint8)(unsafe.Add(a, uint32(eN)+2)) = uint8(ag)
	FN = int32(uint32(ag) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eN)+1)) = uint8(FN)
	FO = 15
	*(*uint8)(unsafe.Add(a, uint32(eN))) = uint8(FO)
	eO = 3
	goto aN
jq:
	m.StepsLeft = b - 1
	FJ = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	FK = m.ExcPending
	if FK != 0 {
		goto a
	}
	if FJ != 0 {
		goto b
	}
	FL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mA = FL
	goto jr
jm:
	m.StepsLeft = b - 1
	FP = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	FQ = m.ExcPending
	if FQ != 0 {
		goto a
	}
	if FP != 0 {
		goto b
	}
	FR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mB = FR
	goto jn
jd:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	FY = m.ExcPending
	if FY != 0 {
		goto a
	}
	goto b
je:
	FZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eP = p + 2
	if uint32(FZ) <= uint32(be+eP) {
		goto js
	}
	mE = be
jt:
	F3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = mE + F3
	*(*uint8)(unsafe.Add(a, uint32(eQ)+1)) = uint8(p)
	F4 = 17
	*(*uint8)(unsafe.Add(a, uint32(eQ))) = uint8(F4)
	eT = eQ
	eU = eP
	eV = 2
	goto aM
js:
	m.StepsLeft = b - 1
	F0 = Fn85(m, l0, eP)
	a = m.M
	b = m.StepsLeft
	F1 = m.ExcPending
	if F1 != 0 {
		goto a
	}
	if F0 != 0 {
		goto b
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mE = F2
	goto jt
jf:
	eR = p + 3
	if uint32(mF) <= uint32(be+eR) {
		goto ju
	}
	mG = be
jv:
	F8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = mG + F8
	*(*uint8)(unsafe.Add(a, uint32(cq)+2)) = uint8(p)
	F9 = int32(uint32(p) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cq)+1)) = uint8(F9)
	Ga = 18
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(Ga)
	eT = cq
	eU = eR
	eV = 3
	goto aM
ju:
	m.StepsLeft = b - 1
	F5 = Fn85(m, l0, eR)
	a = m.M
	b = m.StepsLeft
	F6 = m.ExcPending
	if F6 != 0 {
		goto a
	}
	if F5 != 0 {
		goto b
	}
	F7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mG = F7
	goto jv
jg:
	m.StepsLeft = b - 1
	Gb = Fn85(m, l0, eS)
	a = m.M
	b = m.StepsLeft
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	if Gb != 0 {
		goto b
	}
	Gd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mH = Gd
	goto jh
ji:
	base.MemoryCopy(m, eT+eV, bc+16, p)
	goto jj
a5:
	Gn = *(*int32)(unsafe.Add(a, uint32(e)))
	mI = Gn + 8
	goto a6
a7:
	Gp = *(*int32)(unsafe.Add(a, uint32(K)+24))
	eW = Gp
	goto a8
aO:
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if Ic&64 != 0 {
		d = cu
		goto c
	}
	Id = *(*int32)(unsafe.Add(a, uint32(K)))
	nB = Id - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = nB
	if nB != 0 {
		d = cu
		goto c
	}
	m.StepsLeft = b - 1
	Fn11499(m, K)
	a = m.M
	b = m.StepsLeft
	Ie = m.ExcPending
	if Ie != 0 {
		goto a
	}
	d = cu
	goto c
a9:
	Gq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Gq) <= uint32(bg+2) {
		goto jw
	}
	mJ = bg
jx:
	Gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	mK = mJ + Gu
	*(*uint8)(unsafe.Add(a, uint32(mK)+1)) = uint8(L)
	Gv = 20
	*(*uint8)(unsafe.Add(a, uint32(mK))) = uint8(Gv)
	Gw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Gw + 2
	if L != 0 {
		goto be
	}
	eX = 0
	if K == eX {
		d = eX
		goto c
	}
	cu = eX
	goto aO
jw:
	m.StepsLeft = b - 1
	Gr = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	Gs = m.ExcPending
	if Gs != 0 {
		goto a
	}
	if Gr != 0 {
		goto b
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mJ = Gt
	goto jx
ba:
	mM = 3
	if uint32(mL) <= uint32(bg+mM) {
		goto jy
	}
	mN = bg
jz:
	GA = *(*int32)(unsafe.Add(a, uint32(l0)))
	eY = mN + GA
	*(*uint8)(unsafe.Add(a, uint32(eY)+2)) = uint8(L)
	GB = int32(uint32(L) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(eY)+1)) = uint8(GB)
	GC = 21
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(GC)
	mQ = mM
	goto bd
jy:
	m.StepsLeft = b - 1
	Gx = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	Gy = m.ExcPending
	if Gy != 0 {
		goto a
	}
	if Gx != 0 {
		goto b
	}
	Gz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mN = Gz
	goto jz
bb:
	m.StepsLeft = b - 1
	GD = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	GE = m.ExcPending
	if GE != 0 {
		goto a
	}
	if GD != 0 {
		goto b
	}
	GF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mP = GF
	goto bc
bg:
	cu = 0
	goto aO
bh:
	bh = cr
	mT = cr + 1
	ap = mS
	mU = ao + 16
	goto bi
bk:
	e2 = 1
	mZ = mW - e2
	if mZ != 0 {
		e0 = e0 + e2
		e1 = e1 + e2
		mW = mZ
		goto bj
	}
	m0 = 0
	goto bl
W:
	if ap == 0 {
		goto jA
	}
	q = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if q == 0 {
		goto jB
	}
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Ho != 0 {
		goto Q
	}
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if Hp != 1 {
		goto Q
	}
	Hq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	Fn73(m, c+88, bG, ap, Hq)
	a = m.M
	b = m.StepsLeft
	Hr = m.ExcPending
	if Hr != 0 {
		goto a
	}
	Hs = *(*int32)(unsafe.Add(a, uint32(c)+88))
	switch Hs {
	case 0:
		goto Q
	case 1:
		goto jC
	default:
		goto b
	}
bm:
	m4 = 1
	m.StepsLeft = b - 1
	GU = Fn85(m, l0, m4)
	a = m.M
	b = m.StepsLeft
	GV = m.ExcPending
	if GV != 0 {
		goto a
	}
	if GU != 0 {
		d = m4
		goto c
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m6 = m5
	m7 = m5 + 1
	goto bn
p:
	m.StepsLeft = b - 1
	Ia = Fn86(m, l0, m8)
	a = m.M
	b = m.StepsLeft
	Ib = m.ExcPending
	if Ib != 0 {
		goto a
	}
	if Ia != 0 {
		goto b
	}
	goto z
jA:
	m9 = bh >> 31
	ah = bh ^ m9 - m9
	if uint32(ah) <= 255 {
		goto jD
	}
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(ah) <= 65535 {
		goto jE
	}
	if uint32(ne) <= uint32(cs+5) {
		goto jF
	}
	ni = cs
jG:
	He = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = ni + He
	*(*uint8)(unsafe.Add(a, uint32(bX)+4)) = uint8(ah)
	Hf = int32(uint32(ah) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bX)+3)) = uint8(Hf)
	Hg = int32(uint32(ah) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bX)+2)) = uint8(Hg)
	Hh = int32(uint32(ah) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bX)+1)) = uint8(Hh)
	if 0 <= bh {
		goto jH
	}
	nj = 11
jI:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(nj)
	Hi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Hi + 5
	goto p
jD:
	GY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	na = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(GY) <= uint32(na+2) {
		goto jJ
	}
	nb = na
jK:
	G3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	nc = nb + G3
	*(*uint8)(unsafe.Add(a, uint32(nc)+1)) = uint8(ah)
	if 0 <= bh {
		goto jL
	}
	nd = 7
jM:
	*(*uint8)(unsafe.Add(a, uint32(nc))) = uint8(nd)
	G4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G4 + 2
	goto p
jJ:
	m.StepsLeft = b - 1
	GZ = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	G1 = m.ExcPending
	if G1 != 0 {
		goto a
	}
	if GZ != 0 {
		goto b
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nb = G2
	goto jK
jL:
	nd = 6
	goto jM
jE:
	if uint32(ne) <= uint32(cs+3) {
		goto jN
	}
	nf = cs
jO:
	G8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e3 = nf + G8
	*(*uint8)(unsafe.Add(a, uint32(e3)+2)) = uint8(ah)
	ng = 8
	G9 = int32(uint32(ah) >> (uint(ng) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e3)+1)) = uint8(G9)
	if 0 <= bh {
		goto jP
	}
	nh = 9
jQ:
	*(*uint8)(unsafe.Add(a, uint32(e3))) = uint8(nh)
	Ha = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Ha + 3
	goto p
jN:
	m.StepsLeft = b - 1
	G5 = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	G6 = m.ExcPending
	if G6 != 0 {
		goto a
	}
	if G5 != 0 {
		goto b
	}
	G7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nf = G7
	goto jO
jP:
	nh = ng
	goto jQ
jF:
	m.StepsLeft = b - 1
	Hb = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	Hc = m.ExcPending
	if Hc != 0 {
		goto a
	}
	if Hb != 0 {
		goto b
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ni = Hd
	goto jG
jH:
	nj = 10
	goto jI
jB:
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nl = nk + 1
	Hj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Hj) <= uint32(nl) {
		goto jR
	}
	no = nk
	np = nl
jS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = np
	Hm = *(*int32)(unsafe.Add(a, uint32(l0)))
	Hn = 13
	*(*uint8)(unsafe.Add(a, uint32(Hm+no))) = uint8(Hn)
	goto p
jR:
	nm = 1
	m.StepsLeft = b - 1
	Hk = Fn85(m, l0, nm)
	a = m.M
	b = m.StepsLeft
	Hl = m.ExcPending
	if Hl != 0 {
		goto a
	}
	if Hk != 0 {
		d = nm
		goto c
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	no = nn
	np = nn + 1
	goto jS
Q:
	HN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	nw = HN + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = nw
	if nw == 0 {
		goto jT
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(q) <= 255 {
		goto jU
	}
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= 65535 {
		goto jV
	}
	e9 = q + 5
	if uint32(ny) <= uint32(bj+e9) {
		goto jW
	}
	nA = bj
jX:
	H4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = nA + H4
	*(*uint8)(unsafe.Add(a, uint32(bk)+4)) = uint8(q)
	H5 = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bk)+3)) = uint8(H5)
	H6 = int32(uint32(q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bk)+2)) = uint8(H6)
	H7 = int32(uint32(q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bk)+1)) = uint8(H7)
	H8 = 19
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(H8)
	fa = bk
	fb = e9
	fc = 5
aP:
	if q != 0 {
		goto jY
	}
jZ:
	H9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fb + H9
	goto p
jC:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if uint32(ai) <= 255 {
		goto j0
	}
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ai) <= 65535 {
		goto j1
	}
	if uint32(ns) <= uint32(bi+5) {
		goto j2
	}
	nu = bi
j3:
	HI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = nu + HI
	*(*uint8)(unsafe.Add(a, uint32(bY)+4)) = uint8(ai)
	HJ = int32(uint32(ai) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bY)+3)) = uint8(HJ)
	nv = 16
	HK = int32(uint32(ai) >> (uint(nv) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bY)+2)) = uint8(HK)
	HL = int32(uint32(ai) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bY)+1)) = uint8(HL)
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(nv)
	e5 = 5
aQ:
	HM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e5 + HM
	goto p
j0:
	Ht = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Ht) <= uint32(bi+2) {
		goto j4
	}
	nq = bi
j5:
	Hx = *(*int32)(unsafe.Add(a, uint32(l0)))
	nr = nq + Hx
	*(*uint8)(unsafe.Add(a, uint32(nr)+1)) = uint8(ai)
	Hy = 14
	*(*uint8)(unsafe.Add(a, uint32(nr))) = uint8(Hy)
	e5 = 2
	goto aQ
j4:
	m.StepsLeft = b - 1
	Hu = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	Hv = m.ExcPending
	if Hv != 0 {
		goto a
	}
	if Hu != 0 {
		goto b
	}
	Hw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nq = Hw
	goto j5
j1:
	if uint32(ns) <= uint32(bi+3) {
		goto j6
	}
	nt = bi
j7:
	HC = *(*int32)(unsafe.Add(a, uint32(l0)))
	e4 = nt + HC
	*(*uint8)(unsafe.Add(a, uint32(e4)+2)) = uint8(ai)
	HD = int32(uint32(ai) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e4)+1)) = uint8(HD)
	HE = 15
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(HE)
	e5 = 3
	goto aQ
j6:
	m.StepsLeft = b - 1
	Hz = Fn85(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	HA = m.ExcPending
	if HA != 0 {
		goto a
	}
	if Hz != 0 {
		goto b
	}
	HB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nt = HB
	goto j7
j2:
	m.StepsLeft = b - 1
	HF = Fn85(m, l0, 5)
	a = m.M
	b = m.StepsLeft
	HG = m.ExcPending
	if HG != 0 {
		goto a
	}
	if HF != 0 {
		goto b
	}
	HH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nu = HH
	goto j3
jT:
	m.StepsLeft = b - 1
	Fn12105(m, 2, 8503413, 0)
	a = m.M
	b = m.StepsLeft
	HO = m.ExcPending
	if HO != 0 {
		goto a
	}
	goto b
jU:
	HP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e6 = q + 2
	if uint32(HP) <= uint32(bj+e6) {
		goto j8
	}
	nx = bj
j9:
	HT = *(*int32)(unsafe.Add(a, uint32(l0)))
	e7 = nx + HT
	*(*uint8)(unsafe.Add(a, uint32(e7)+1)) = uint8(q)
	HU = 17
	*(*uint8)(unsafe.Add(a, uint32(e7))) = uint8(HU)
	fa = e7
	fb = e6
	fc = 2
	goto aP
j8:
	m.StepsLeft = b - 1
	HQ = Fn85(m, l0, e6)
	a = m.M
	b = m.StepsLeft
	HR = m.ExcPending
	if HR != 0 {
		goto a
	}
	if HQ != 0 {
		goto b
	}
	HS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nx = HS
	goto j9
jV:
	e8 = q + 3
	if uint32(ny) <= uint32(bj+e8) {
		goto ka
	}
	nz = bj
kb:
	HY = *(*int32)(unsafe.Add(a, uint32(l0)))
	ct = nz + HY
	*(*uint8)(unsafe.Add(a, uint32(ct)+2)) = uint8(q)
	HZ = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ct)+1)) = uint8(HZ)
	H0 = 18
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(H0)
	fa = ct
	fb = e8
	fc = 3
	goto aP
ka:
	m.StepsLeft = b - 1
	HV = Fn85(m, l0, e8)
	a = m.M
	b = m.StepsLeft
	HW = m.ExcPending
	if HW != 0 {
		goto a
	}
	if HV != 0 {
		goto b
	}
	HX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nz = HX
	goto kb
jW:
	m.StepsLeft = b - 1
	H1 = Fn85(m, l0, e9)
	a = m.M
	b = m.StepsLeft
	H2 = m.ExcPending
	if H2 != 0 {
		goto a
	}
	if H1 != 0 {
		goto b
	}
	H3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nA = H3
	goto jX
jY:
	base.MemoryCopy(m, fa+fc, ap+16, q)
	goto jZ
a2:
	m.StepsLeft = b - 1
	Ih = Fn85(m, l0, 2)
	a = m.M
	b = m.StepsLeft
	Ii = m.ExcPending
	if Ii != 0 {
		goto a
	}
	if Ih != 0 {
		w = 1
		goto h
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nE = Ij
	goto a3
}
func Fn90(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c, j, d, w, e, x, y, z, A, k, B, g, h, C, l int32
	var D, i, E, n, F, G, H, o, p, q, I, J, K, r, s, t int32
	var L, u, f int32
	v = m.G0
	c = v - 32
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j != 12 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if w != 0 {
		n = d
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if x&64 != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+184))
	k = *(*int32)(unsafe.Add(a, uint32(A+(d-e-32)>>2)))
	if k != 0 {
		h = k
		goto g
	}
	m.StepsLeft = b - 1
	B = Fn11809(m, e, d)
	a = m.M
	b = m.StepsLeft
	g = B
h:
	if g == 0 {
		goto i
	}
	h = g
g:
	C = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if C&33554431 != 0 {
		l = h
		goto j
	}
i:
	l = 0
j:
	if l == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4 + i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D + i
	m.StepsLeft = b - 1
	Fn12111(m, 0, 9011309, c+i)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 1
b:
	m.G0 = c + 32
	m.StepsLeft = b
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4 + 16
	m.StepsLeft = b - 1
	Fn9113(m, 0, 8, 8427715, c)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = p + o
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(I) <= uint32(q) {
		goto k
	}
	s = p
	t = q
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(L+s))) = uint8(u)
	f = u
	goto b
c:
	m.StepsLeft = b - 1
	F = Fn86(m, l0, n)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = F
	goto b
e:
	if j != 0 {
		n = l2
		goto c
	}
	goto d
f:
	m.StepsLeft = b - 1
	y = Fn11710(m, e, d)
	a = m.M
	b = m.StepsLeft
	g = y
	goto h
a:
	m.StepsLeft = b
	return 0
k:
	m.StepsLeft = b - 1
	J = Fn85(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		f = o
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = r
	t = r + 1
	goto l
}
func Fn1470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, N, w, O, p, x, P, y, z, A, B, C, Q, g, R, q int32
	var S, T, c, U, V, W, X, r, h, D, E, Y, Z, f, s, F int32
	var aa, d, ab, ac, ad, l, e, t, u, i, ae, j, n, G, k, af int32
	var o, ag, ah, H, ai, aj, I, ak, J, al, am, an, K, ao, L int32
	v = 1
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N != v {
		goto e
	}
	x = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if P == 7 {
		goto f
	}
	y = x
	z = 1
	A = 9
	B = 6
g:
	C = 0
	m.StepsLeft = a - 1
	Fn9614(m, A, z, C, B, y)
	b = m.M
	a = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	L = C
h:
	m.StepsLeft = a
	return L
f:
	g = *(*int32)(unsafe.Add(b, uint32(x)))
	R = *(*int32)(unsafe.Add(b, uint32(g)+24))
	if R == 0 {
		goto i
	}
	m.StepsLeft = a - 1
	q = Fn9582(m, 1, 80)
	b = m.M
	a = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = l3
	T = *(*int32)(unsafe.Add(b, uint32(g)+24))
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = T
	m.StepsLeft = a - 1
	c = Fn1405(m, l2, l3, l4)
	b = m.M
	a = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 1163
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = q
	V = *(*int32)(unsafe.Add(b, uint32(g)+8))
	W = *(*int32)(unsafe.Add(b, uint32(g)+16))
	X = *(*int32)(unsafe.Add(b, uint32(g)+20))
	r = X
	h = W
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 0 {
		L = c
		goto h
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h+8))))
	if D != 6 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(b, uint32(h)))
	f = 0
	s = Z
l:
	F = *(*int32)(unsafe.Add(b, uint32(c)))
	if F == 0 {
		goto m
	}
	m.StepsLeft = a - 1
	d = Fn708(m, F, s)
	b = m.M
	a = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(b, uint32(c)))
	ad = *(*int32)(unsafe.Add(b, uint32(ac)))
	if ad == 2 {
		goto n
	}
o:
	m.StepsLeft = a - 1
	Fn1408(m, c, d)
	b = m.M
	a = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(d)+4))
	if I&64 != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(b, uint32(d)))
	J = ak - 1
	*(*int32)(unsafe.Add(b, uint32(d))) = J
	if J != 0 {
		goto b
	}
	if I&128 != 0 {
		goto p
	}
	m.StepsLeft = a - 1
	Fn9526(m, d)
	b = m.M
	a = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	if f == 0 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	if am&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(b, uint32(f)))
	K = an - 1
	*(*int32)(unsafe.Add(b, uint32(f))) = K
	if K != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn9526(m, f)
	b = m.M
	a = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	r = r - 1
	h = h + (V<<1&8 ^ 24)
	goto j
e:
	w = 1
	m.StepsLeft = a - 1
	Fn9613(m, w, w)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O == 0 {
		p = 0
		y = p
		z = p
		A = v
		B = p
		goto g
	}
a:
	m.StepsLeft = a
	return 0
i:
	m.StepsLeft = a
	return 0
k:
	if D == 0 {
		goto c
	}
	m.StepsLeft = a - 1
	E = Fn11869(m, h)
	b = m.M
	a = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = E
	s = E
	goto l
m:
	m.StepsLeft = a - 1
	Fn1408(m, c, s)
	b = m.M
	a = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
n:
	l = d + 16
	e = *(*int32)(unsafe.Add(b, uint32(d)+12))
	t = 0
	if t < e {
		goto q
	}
	u = t
r:
	i = t
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if i != u {
		goto t
	}
	j = u
u:
	if e == j {
		goto d
	}
	n = j + 1
	if n < e {
		goto v
	}
	G = n
w:
	k = n
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k < e {
		goto y
	}
	o = G
z:
	if base.B2i32(e == o)|base.B2i32(o == n) != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	ag = Fn500(m, l+j+1, o+(j^-1))
	b = m.M
	a = m.StepsLeft
	H = ag
A:
	ai = H & 16383
	*(*uint16)(unsafe.Add(b, uint32(c)+4)) = uint16(ai)
	goto o
q:
	u = e
	goto r
B:
	m.StepsLeft = a - 1
	ah = Fn500(m, l, e)
	b = m.M
	a = m.StepsLeft
	H = ah
	goto A
d:
	goto B
C:
	i = i + 1
	goto s
t:
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(l+i))))
	if ae != 123 {
		goto C
	}
	j = i
	goto u
v:
	G = e
	goto w
D:
	k = k + 1
	goto x
y:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(l+k))))
	if af != 125 {
		goto D
	}
	o = k
	goto z
p:
	m.StepsLeft = a - 1
	Fn26300(m, d)
	b = m.M
	a = m.StepsLeft
	goto b
}
func Fn6919(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gz, g, gA, j, gB, gC, gD, bH, bI, gE, gF, gG, gH, bJ, bK, gI int32
	var gJ, gK, gL, bL, gM, gN, gO, gP, gQ, gR, bM, gS, gT, gU, gV, gW int32
	var gX, bN, gY, gZ, g0, g1, g2, g3, bO, g4, g5, g6, g7, g8, g9, bP int32
	var ha, hb, hc, hd, he, hf, bQ, bR, hg, hh, hi, hj, bS, hk, hl, hm int32
	var hn, ho, hp, bT, hq, hr, hs, ht, hu, hv, bU, hw, hx, hy, hz, hA int32
	var hB, bV, hC, hD, hE, hF, hG, hH, bW, hI, hJ, hK, c, hL, C, hM int32
	var hN, hO, bX, hP, hQ, hR, hS, hT, hU, a9, hV, hW, hX, hY, hZ, bY int32
	var w, h0, h1, h2, R, h3, h4, h5, h6, h7, bZ, b0, h8, S, h9, ia int32
	var ib, ic, id, b1, ie, T, ig, ih, ii, ij, ik, b2, il, U, im, in int32
	var io, ip, iq, b3, b4, b5, b6, ba, ir, is, k, it, iu, iv, b7, V int32
	var iw, ix, iy, iz, iA, bb, iB, iC, iD, iE, iF, bc, iG, iH, iI, iJ int32
	var iK, iL, bd, iM, iN, iO, iP, iQ, be, iR, iS, iT, iU, iV, iW, b8 int32
	var iX, iY, iZ, i0, i1, b9, i2, i3, i4, i5, i6, i7, ca, i8, i9, ja int32
	var jb, jc, jd, je, jf, p, jg, jh, cb, ji, W, jj, jk, jl, jm, jn int32
	var cc, jo, X, jp, jq, jr, js, jt, cd, ju, Y, jv, jw, jx, jy, jz int32
	var ce, cf, jA, Z, jB, jC, jD, jE, jF, cg, jG, aa, jH, jI, jJ, jK int32
	var jL, ch, jM, ab, jN, jO, jP, jQ, jR, ci, jS, q, jT, jU, jV, bf int32
	var jW, jX, jY, jZ, j0, j1, cj, j2, j3, j4, j5, j6, ck, j7, j8, j9 int32
	var ka, kb, cl, kc, kd, ke, kf, kg, n, kh, cm, ki, ac, kj, kk, kl int32
	var km, kn, cn, ko, ad, kp, kq, kr, ks, kt, co, ku, ae, kv, kw, kx int32
	var ky, kz, cp, cq, kA, af, kB, kC, kD, kE, kF, cr, kG, ag, kH, kI int32
	var kJ, kK, kL, cs, kM, ah, kN, kO, kP, kQ, kR, ct, cu, kS, ai, kT int32
	var kU, kV, kW, kX, cv, r, kY, cw, kZ, k0, k1, k2, k3, cx, k4, D int32
	var k5, k6, k7, bg, k8, k9, la, lb, lc, ld, cy, cz, le, lf, lg, lh int32
	var li, lj, s, lk, cA, ll, aj, lm, ln, lo, lp, lq, cB, lr, ak, ls int32
	var lt, lu, lv, lw, cC, lx, al, ly, lz, lA, lB, lC, cD, cE, lD, am int32
	var lE, lF, lG, lH, lI, cF, lJ, an, lK, lL, lM, lN, lO, cG, lP, ao int32
	var lQ, lR, lS, lT, lU, cH, cI, lV, ap, lW, lX, lY, lZ, l2, cJ, l3 int32
	var aq, l4, l5, l6, l7, l8, cK, l9, e, ma, mb, mc, md, cL, me, mf int32
	var mg, cM, E, mh, mi, cN, mj, ar, mk, ml, mm, mn, mo, cO, mp, as int32
	var mq, mr, ms, mt, mu, cP, cQ, mv, mw, mx, my, cR, mz, mA, mB, cS int32
	var x, mC, mD, cT, mE, at, mF, mG, mH, mI, mJ, cU, mK, au, mL, mM int32
	var mN, mO, mP, cV, t, mQ, cW, mR, mS, mT, cX, bh, mU, cY, cZ, mV int32
	var c0, mW, mX, c1, mY, mZ, m0, c2, bi, m1, c3, c4, m2, c5, m3, m4 int32
	var c6, m5, m6, m7, c7, bj, m8, c8, c9, m9, da, na, nb, db, nc, nd int32
	var ne, dc, bk, nf, dd, de, ng, df, nh, ni, dg, nj, nk, nl, dh, bl int32
	var nm, di, dj, nn, dk, no, np, dl, nq, nr, ns, dm, bm, nt, dn, do int32
	var nu, dp, nv, nw, dq, nx, ny, nz, dr, bn, nA, ds, dt, nB, du, nC int32
	var nD, dv, nE, nF, nG, dw, bo, nH, dx, dy, nI, dz, nJ, nK, dA, nL int32
	var nM, nN, dB, bp, nO, dC, dD, nP, dE, nQ, nR, dF, nS, nT, nU, dG int32
	var bq, nV, dH, dI, nW, dJ, nX, nY, dK, nZ, n0, n1, av, n2, n3, dL int32
	var n4, aw, n5, n6, n7, n8, n9, dM, oa, d, ob, F, oc, od, oe, G int32
	var of, og, oh, dN, oi, oj, ok, dO, br, ol, dP, dQ, om, dR, on, dS int32
	var oo, op, oq, or, ax, os, ot, ou, ov, ow, l, ox, oy, ay, oz, oA int32
	var oB, oC, oD, dT, oE, az, oF, oG, oH, oI, oJ, dU, oK, aA, oL, oM int32
	var oN, oO, oP, dV, oQ, aB, oR, oS, oT, oU, oV, dW, oW, aC, oX, oY int32
	var oZ, o0, o1, dX, o2, aD, o3, o4, o5, o6, o7, dY, o8, aE, o9, pa int32
	var pb, pc, pd, dZ, pe, aF, pf, pg, ph, pi, pj, d0, pk, aG, pl, pm int32
	var pn, po, pp, d1, pq, aH, pr, ps, pt, pu, pv, d2, pw, aI, px, py int32
	var pz, pA, pB, d3, pC, aJ, pD, pE, pF, pG, pH, d4, pI, H, pJ, pK int32
	var pL, bs, pM, pN, d5, pO, pP, pQ, pR, pS, a6, pT, pU, pV, pW, pX int32
	var pY, pZ, p0, u, p1, p2, d6, p3, aK, p4, p5, p6, p7, p8, d7, p9 int32
	var aL, qa, qb, qc, qd, qe, d8, d9, qf, aM, qg, qh, qi, qj, qk, ea int32
	var eb, ql, aN, qm, qn, qo, qp, qq, ec, a7, qr, ed, qs, qt, qu, ee int32
	var bt, qv, ef, eg, qw, eh, qx, qy, ei, qz, qA, qB, ej, bu, qC, ek int32
	var el, qD, em, qE, qF, en, qG, qH, qI, eo, bv, qJ, ep, eq, qK, er int32
	var qL, qM, es, qN, qO, qP, et, bw, qQ, eu, ev, qR, ew, qS, ex, qT int32
	var qU, qV, ey, qW, qX, h, qY, qZ, q0, q1, ez, q2, q3, q4, eA, v int32
	var q5, q6, q7, aO, q8, q9, ra, rb, rc, eB, rd, aP, re, rf, rg, rh int32
	var ri, eC, eD, rj, aQ, rk, rl, rm, rn, ro, eE, rp, aR, rq, rr, rs int32
	var rt, ru, eF, eG, a8, rv, rw, rx, bx, ry, rz, rA, rB, rC, eH, by int32
	var rD, rE, i, rF, rG, y, rH, rI, rJ, I, rK, rL, eI, rM, rN, rO int32
	var bz, rP, rQ, rR, rS, rT, bA, rU, rV, rW, rX, rY, rZ, eJ, z, r0 int32
	var r1, r2, aS, r3, r4, r5, r6, r7, eK, r8, aT, r9, sa, sb, sc, sd int32
	var eL, eM, se, aU, sf, sg, sh, si, sj, eN, eO, sk, o, sl, sm, sn int32
	var so, eP, sp, sq, sr, eQ, J, ss, st, su, eR, sv, sw, eS, sx, eT int32
	var K, sy, eU, eV, sz, eW, sA, aV, sB, eX, eY, sC, sD, eZ, sE, f int32
	var A, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT int32
	var sU, sV, e0, aW, sW, sX, bB, sY, e1, sZ, s0, e2, s1, e3, L, s2 int32
	var e4, e5, s3, e6, s4, aX, s5, bC, s6, s7, s8, s9, e7, ta, tb, e8 int32
	var tc, N, td, e9, fa, te, fb, tf, aY, tg, bD, th, ti, tj, tk, fc int32
	var tl, tm, fd, tn, O, to, fe, ff, tp, fg, tq, aZ, tr, fh, fi, ts int32
	var tt, bE, fj, tu, tv, tw, tx, fk, B, ty, tz, tA, a0, tB, tC, tD int32
	var tE, tF, fl, fm, tG, a1, tH, tI, tJ, tK, tL, fn, tM, a2, tN, tO int32
	var tP, tQ, tR, fo, tS, a3, tT, tU, tV, tW, tX, fp, tY, tZ, fq, t0 int32
	var t1, fr, t2, fs, P, t3, a4, t4, t5, ft, bF, t6, fu, t7, fv, t8 int32
	var t9, ua, fw, ub, uc, fx, ud, fy, Q, ue, a5, uf, ug, fz, bG, uh int32
	var fA, ui, fB, uj int32
	var fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int64
	var fS, uk, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h4, ia, ih, in, jk, jq, jw, jC, jI, jO, kk, kq, kw, kC, kI, kO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kU, k0, ln, lt, lz, lF, lL, lR, lX, l5, ml, mr, mG, mM, n6, oA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oG, oM, oS, oY, o4, pa, pg, pm, ps, py, pE, p5, qb, qh, qn, q9
	_, _, _, _, _, _, _, _, _, _, _, _ = rf, rl, rr, r4, sa, sg, s6, th, tC, tI, tO, tU
	gz = m.G0
	g = gz - 336
	m.G0 = g
	gA = *(*int32)(unsafe.Add(a, _consts[8]))
	j = g + 4
	base.MemoryFill(m, j, int32(0), int32(332))
	gB = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	gC = m.T0[gB].(func(*base.Module, int32, int32, int32) int32)(m, 8585899, 14, 1)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bH
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gC
	m.StepsLeft = b - 1
	bI = Fn9707(m, j, gA, bH)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = bI
	base.MemoryFill(m, j, int32(0), int32(332))
	gF = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	gG = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, 8585402, 24, 1)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bJ
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gG
	m.StepsLeft = b - 1
	bK = Fn9707(m, j, bI, bJ)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = bK
	base.MemoryFill(m, j, int32(0), int32(332))
	gJ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	gK = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, 8585427, 22, 1)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bL
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gK
	m.StepsLeft = b - 1
	gM = Fn9707(m, j, bK, bL)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = gM
	gO = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, j, int32(0), int32(332))
	gP = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	gQ = m.T0[gP].(func(*base.Module, int32, int32, int32) int32)(m, 8585255, 15, 1)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bM
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gQ
	m.StepsLeft = b - 1
	gS = Fn9707(m, j, gO, bM)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = gS
	gU = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, j, int32(0), int32(332))
	gV = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	gW = m.T0[gV].(func(*base.Module, int32, int32, int32) int32)(m, 8584826, 24, 1)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bN
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gW
	m.StepsLeft = b - 1
	gY = Fn9707(m, j, gU, bN)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = gY
	g0 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, j, int32(0), int32(332))
	g1 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	g2 = m.T0[g1].(func(*base.Module, int32, int32, int32) int32)(m, 8585491, 15, 1)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g2
	m.StepsLeft = b - 1
	g4 = Fn9707(m, j, g0, bO)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = g4
	g6 = *(*int32)(unsafe.Add(a, _consts[10]))
	base.MemoryFill(m, j, int32(0), int32(332))
	g7 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	g8 = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, 8585779, 19, 1)
	a = m.M
	b = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bP
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g8
	m.StepsLeft = b - 1
	ha = Fn9707(m, j, g6, bP)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = ha
	hc = *(*int32)(unsafe.Add(a, _consts[8]))
	base.MemoryFill(m, j, int32(0), int32(332))
	hd = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	he = m.T0[hd].(func(*base.Module, int32, int32, int32) int32)(m, 8585676, 16, 1)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bQ
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = he
	m.StepsLeft = b - 1
	bR = Fn9707(m, j, hc, bQ)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = bR
	base.MemoryFill(m, j, int32(0), int32(332))
	hh = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	hi = m.T0[hh].(func(*base.Module, int32, int32, int32) int32)(m, 8584898, 20, 1)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bS
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hi
	m.StepsLeft = b - 1
	hk = Fn9707(m, j, bR, bS)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = hk
	hm = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, j, int32(0), int32(332))
	hn = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ho = m.T0[hn].(func(*base.Module, int32, int32, int32) int32)(m, 8584789, 17, 1)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bT
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ho
	m.StepsLeft = b - 1
	hq = Fn9707(m, j, hm, bT)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = hq
	hs = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, j, int32(0), int32(332))
	ht = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	hu = m.T0[ht].(func(*base.Module, int32, int32, int32) int32)(m, 8585784, 14, 1)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hu
	m.StepsLeft = b - 1
	hw = Fn9707(m, j, hs, bU)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = hw
	hy = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, j, int32(0), int32(332))
	hz = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	hA = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, 8584807, 18, 1)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bV
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hA
	m.StepsLeft = b - 1
	hC = Fn9707(m, j, hy, bV)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = hC
	hE = *(*int32)(unsafe.Add(a, _consts[17]))
	base.MemoryFill(m, j, int32(0), int32(332))
	hF = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	hG = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, 8585608, 24, 1)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(g)+324)) = bW
	*(*int32)(unsafe.Add(a, uint32(g)+244)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = hG
	m.StepsLeft = b - 1
	hI = Fn9707(m, j, hE, bW)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = hI
	m.G0 = g + 336
	hK = m.G0
	c = hK - 912
	m.G0 = c
	hL = *(*int32)(unsafe.Add(a, _consts[23]))
	C = c + 580
	base.MemoryFill(m, C, int32(0), int32(332))
	hM = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	hN = m.T0[hM].(func(*base.Module, int32, int32, int32) int32)(m, 8539651, 17, 1)
	a = m.M
	b = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22996464
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = hN
	m.StepsLeft = b - 1
	bX = Fn9711(m, C)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = hL
	m.StepsLeft = b - 1
	Fn9709(m, bX, 1, c+368)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = bX
	hR = *(*int32)(unsafe.Add(a, _consts[23]))
	base.MemoryFill(m, C, int32(0), int32(332))
	hS = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	hT = m.T0[hS].(func(*base.Module, int32, int32, int32) int32)(m, 8539082, 13, 1)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22996592
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = hT
	m.StepsLeft = b - 1
	a9 = Fn9711(m, C)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = hR
	m.StepsLeft = b - 1
	Fn9709(m, a9, 1, c+352)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = a9
	base.MemoryFill(m, C, int32(0), int32(332))
	hX = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	hY = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, 8539056, 25, 1)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22996672
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = hY
	bY = 0
	m.StepsLeft = b - 1
	w = Fn9707(m, C, bY, bY)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = a9
	m.StepsLeft = b - 1
	Fn9709(m, w, 1, c+336)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = 0
	h2 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	R = m.T0[h2].(func(*base.Module, int32, int32, int32) int32)(m, 8840441, 11, 1)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	fC = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = fC
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = fC
	m.StepsLeft = b - 1
	h4 = Fn9732(m, w, R, c+560, 1, 0, c+328)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if h6&64 != 0 {
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(R)))
	bZ = h7 - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn26300(m, R)
	a = m.M
	b = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 4
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = b0
	h8 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	S = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, 8847402, 10, b0)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	fD = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = fD
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = fD
	m.StepsLeft = b - 1
	ia = Fn9732(m, w, S, c+536, 1, 0, c+320)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if ic&64 != 0 {
		goto c
	}
	id = *(*int32)(unsafe.Add(a, uint32(S)))
	b1 = id - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn26300(m, S)
	a = m.M
	b = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 2
	ie = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	T = m.T0[ie].(func(*base.Module, int32, int32, int32) int32)(m, 8847439, 11, 1)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	fE = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = fE
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = fE
	m.StepsLeft = b - 1
	ih = Fn9732(m, w, T, c+512, 1, 0, c+312)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if ij&64 != 0 {
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(T)))
	b2 = ik - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = b2
	if b2 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn26300(m, T)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = 16
	il = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	U = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, 8917567, 15, 1)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	fF = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = fF
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = fF
	m.StepsLeft = b - 1
	in = Fn9732(m, w, U, c+488, 1, 0, c+304)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if ip&64 != 0 {
		goto e
	}
	iq = *(*int32)(unsafe.Add(a, uint32(U)))
	b3 = iq - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = b3
	if b3 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn26300(m, U)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, _consts[26])) = w
	*(*int32)(unsafe.Add(a, uint32(w)+252)) = 5135
	*(*int32)(unsafe.Add(a, uint32(w)+256)) = 5136
	b4 = 75573688
	*(*int32)(unsafe.Add(a, uint32(w)+240)) = b4
	b5 = 24074648
	b6 = 104
	base.MemoryCopy(m, b4, b5, b6)
	*(*int32)(unsafe.Add(a, _consts[27])) = 5137
	*(*int32)(unsafe.Add(a, _consts[28])) = 88
	*(*int32)(unsafe.Add(a, _consts[29])) = 5138
	*(*int32)(unsafe.Add(a, _consts[30])) = 5139
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = ba
	ir = 75573792
	base.MemoryCopy(m, ir, b5, b6)
	*(*int32)(unsafe.Add(a, _consts[32])) = 5140
	*(*int32)(unsafe.Add(a, _consts[33])) = 120
	*(*int32)(unsafe.Add(a, _consts[34])) = 5141
	*(*int32)(unsafe.Add(a, _consts[35])) = 5142
	*(*int32)(unsafe.Add(a, _consts[36])) = ba
	is = *(*int32)(unsafe.Add(a, _consts[25]))
	k = c + 580
	base.MemoryFill(m, k, ba, int32(332))
	it = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	iu = m.T0[it].(func(*base.Module, int32, int32, int32) int32)(m, 8539065, 16, 1)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22997520
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = iu
	b7 = 0
	m.StepsLeft = b - 1
	V = Fn9707(m, k, b7, b7)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = is
	m.StepsLeft = b - 1
	Fn9709(m, V, 1, c+288)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = V
	*(*int32)(unsafe.Add(a, uint32(V)+252)) = 5143
	*(*int32)(unsafe.Add(a, uint32(V)+240)) = 75573792
	base.MemoryFill(m, k, int32(0), int32(332))
	iy = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	iz = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, 8539137, 14, 1)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22997824
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = iz
	m.StepsLeft = b - 1
	bb = Fn9707(m, k, V, 64)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+252)) = 5143
	iC = *(*int32)(unsafe.Add(a, _consts[24]))
	base.MemoryFill(m, k, int32(0), int32(332))
	iD = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	iE = m.T0[iD].(func(*base.Module, int32, int32, int32) int32)(m, 8539128, 23, 1)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22998016
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = iE
	m.StepsLeft = b - 1
	bc = Fn9707(m, k, bb, 64)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = iC
	m.StepsLeft = b - 1
	Fn9709(m, bc, 1, c+272)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+252)) = 5143
	iI = *(*int32)(unsafe.Add(a, _consts[38]))
	base.MemoryFill(m, k, int32(0), int32(332))
	iJ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	iK = m.T0[iJ].(func(*base.Module, int32, int32, int32) int32)(m, 8539105, 22, 1)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22998192
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = iK
	m.StepsLeft = b - 1
	bd = Fn9707(m, k, iI, 0)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+252)) = 5143
	iN = *(*int32)(unsafe.Add(a, _consts[24]))
	base.MemoryFill(m, k, int32(0), int32(332))
	iO = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	iP = m.T0[iO].(func(*base.Module, int32, int32, int32) int32)(m, 8539096, 31, 1)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22998336
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = iP
	m.StepsLeft = b - 1
	be = Fn9707(m, k, bd, 0)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = iN
	m.StepsLeft = b - 1
	Fn9709(m, be, 1, c+256)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = be
	*(*int32)(unsafe.Add(a, uint32(be)+252)) = 5143
	iT = *(*int32)(unsafe.Add(a, _consts[39]))
	base.MemoryFill(m, k, int32(0), int32(332))
	iU = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	iV = m.T0[iU].(func(*base.Module, int32, int32, int32) int32)(m, 8538963, 14, 1)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22998528
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = iV
	m.StepsLeft = b - 1
	b8 = Fn9707(m, k, iT, 0)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+252)) = 5143
	iY = *(*int32)(unsafe.Add(a, _consts[23]))
	base.MemoryFill(m, k, int32(0), int32(332))
	iZ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	i0 = m.T0[iZ].(func(*base.Module, int32, int32, int32) int32)(m, 8539703, 16, 1)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22998624
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = i0
	m.StepsLeft = b - 1
	b9 = Fn9711(m, k)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = iY
	m.StepsLeft = b - 1
	Fn9709(m, b9, 1, c+240)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = b9
	i4 = *(*int32)(unsafe.Add(a, _consts[37]))
	base.MemoryFill(m, k, int32(0), int32(332))
	i5 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	i6 = m.T0[i5].(func(*base.Module, int32, int32, int32) int32)(m, 8538978, 13, 1)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22998720
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = i6
	m.StepsLeft = b - 1
	ca = Fn9707(m, k, i4, 0)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+252)) = 5143
	i9 = *(*int32)(unsafe.Add(a, _consts[45]))
	ja = *(*int32)(unsafe.Add(a, _consts[46]))
	jb = *(*int32)(unsafe.Add(a, _consts[47]))
	jc = *(*int32)(unsafe.Add(a, _consts[37]))
	base.MemoryFill(m, k, int32(0), int32(332))
	jd = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	je = m.T0[jd].(func(*base.Module, int32, int32, int32) int32)(m, 8539567, 15, 1)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22999040
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = je
	m.StepsLeft = b - 1
	p = Fn9707(m, k, jc, 0)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = jb
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = ja
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = i9
	m.StepsLeft = b - 1
	Fn9709(m, p, 3, c+224)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 4
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = cb
	ji = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	W = m.T0[ji].(func(*base.Module, int32, int32, int32) int32)(m, 8901795, 13, cb)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	fG = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = fG
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = fG
	m.StepsLeft = b - 1
	jk = Fn9732(m, p, W, c+560, 1, 0, c+216)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if jm&64 != 0 {
		goto f
	}
	jn = *(*int32)(unsafe.Add(a, uint32(W)))
	cc = jn - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn26300(m, W)
	a = m.M
	b = m.StepsLeft
f:
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 16
	jo = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	X = m.T0[jo].(func(*base.Module, int32, int32, int32) int32)(m, 8917567, 15, 1)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	fH = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = fH
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = fH
	m.StepsLeft = b - 1
	jq = Fn9732(m, p, X, c+536, 1, 0, c+208)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if js&64 != 0 {
		goto g
	}
	jt = *(*int32)(unsafe.Add(a, uint32(X)))
	cd = jt - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = cd
	if cd != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn26300(m, X)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 2
	ju = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Y = m.T0[ju].(func(*base.Module, int32, int32, int32) int32)(m, 8840968, 16, 1)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	fI = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = fI
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = fI
	m.StepsLeft = b - 1
	jw = Fn9732(m, p, Y, c+512, 1, 0, c+200)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if jy&64 != 0 {
		goto h
	}
	jz = *(*int32)(unsafe.Add(a, uint32(Y)))
	ce = jz - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn26300(m, Y)
	a = m.M
	b = m.StepsLeft
h:
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = cf
	jA = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	Z = m.T0[jA].(func(*base.Module, int32, int32, int32) int32)(m, 8849810, 20, 1)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	fJ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = fJ
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = fJ
	m.StepsLeft = b - 1
	jC = Fn9732(m, p, Z, c+488, 1, 0, c+192)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if jE&64 != 0 {
		goto i
	}
	jF = *(*int32)(unsafe.Add(a, uint32(Z)))
	cg = jF - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cg
	if cg != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn26300(m, Z)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 8
	jG = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aa = m.T0[jG].(func(*base.Module, int32, int32, int32) int32)(m, 8876722, 18, 1)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	fK = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = fK
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = fK
	m.StepsLeft = b - 1
	jI = Fn9732(m, p, aa, c+464, 1, 0, c+184)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if jK&64 != 0 {
		goto j
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aa)))
	ch = jL - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ch
	if ch != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn26300(m, aa)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 256
	jM = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ab = m.T0[jM].(func(*base.Module, int32, int32, int32) int32)(m, 8913395, 10, 1)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	fL = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = fL
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = fL
	m.StepsLeft = b - 1
	jO = Fn9732(m, p, ab, c+440, 1, 0, c+176)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if jQ&64 != 0 {
		goto k
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ab)))
	ci = jR - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ci
	if ci != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn26300(m, ab)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, _consts[48])) = p
	*(*int32)(unsafe.Add(a, uint32(p)+252)) = 5143
	jS = *(*int32)(unsafe.Add(a, _consts[24]))
	q = c + 580
	base.MemoryFill(m, q, int32(0), int32(332))
	jT = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	jU = m.T0[jT].(func(*base.Module, int32, int32, int32) int32)(m, 8539558, 24, 1)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22999776
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = jU
	m.StepsLeft = b - 1
	bf = Fn9707(m, q, p, 0)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = jS
	m.StepsLeft = b - 1
	Fn9709(m, bf, 1, c+160)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+252)) = 5143
	jY = *(*int32)(unsafe.Add(a, _consts[37]))
	base.MemoryFill(m, q, int32(0), int32(332))
	jZ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	j0 = m.T0[jZ].(func(*base.Module, int32, int32, int32) int32)(m, 8539742, 16, 1)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 22999968
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = j0
	m.StepsLeft = b - 1
	cj = Fn9707(m, q, jY, 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = cj
	*(*int32)(unsafe.Add(a, uint32(cj)+252)) = 5143
	j3 = *(*int32)(unsafe.Add(a, _consts[37]))
	base.MemoryFill(m, q, int32(0), int32(332))
	j4 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	j5 = m.T0[j4].(func(*base.Module, int32, int32, int32) int32)(m, 8539759, 14, 1)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 23000192
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = j5
	m.StepsLeft = b - 1
	ck = Fn9707(m, q, j3, 0)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = ck
	*(*int32)(unsafe.Add(a, uint32(ck)+252)) = 5143
	j8 = *(*int32)(unsafe.Add(a, _consts[37]))
	base.MemoryFill(m, q, int32(0), int32(332))
	j9 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ka = m.T0[j9].(func(*base.Module, int32, int32, int32) int32)(m, 8539669, 16, 1)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 23000560
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = ka
	m.StepsLeft = b - 1
	cl = Fn9707(m, q, j8, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = cl
	*(*int32)(unsafe.Add(a, uint32(cl)+252)) = 5143
	kd = *(*int32)(unsafe.Add(a, _consts[38]))
	base.MemoryFill(m, q, int32(0), int32(332))
	ke = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	kf = m.T0[ke].(func(*base.Module, int32, int32, int32) int32)(m, 8538949, 13, 1)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 23000656
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = kf
	m.StepsLeft = b - 1
	n = Fn9707(m, q, kd, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 4
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = cm
	ki = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ac = m.T0[ki].(func(*base.Module, int32, int32, int32) int32)(m, 8840977, 7, cm)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	fM = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = fM
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = fM
	m.StepsLeft = b - 1
	kk = Fn9732(m, n, ac, c+560, 1, 0, c+152)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if km&64 != 0 {
		goto l
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ac)))
	cn = kn - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn26300(m, ac)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 2
	ko = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ad = m.T0[ko].(func(*base.Module, int32, int32, int32) int32)(m, 8900150, 12, 1)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	fN = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = fN
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = fN
	m.StepsLeft = b - 1
	kq = Fn9732(m, n, ad, c+536, 1, 0, c+144)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if ks&64 != 0 {
		goto m
	}
	kt = *(*int32)(unsafe.Add(a, uint32(ad)))
	co = kt - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn26300(m, ad)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	ku = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ae = m.T0[ku].(func(*base.Module, int32, int32, int32) int32)(m, 8900324, 5, 1)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	fO = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = fO
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = fO
	m.StepsLeft = b - 1
	kw = Fn9732(m, n, ae, c+512, 1, 0, c+136)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if ky&64 != 0 {
		goto n
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ae)))
	cp = kz - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp
	if cp != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn26300(m, ae)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 4
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = cq
	kA = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	af = m.T0[kA].(func(*base.Module, int32, int32, int32) int32)(m, 8900163, 9, cq)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	fP = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = fP
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = fP
	m.StepsLeft = b - 1
	kC = Fn9732(m, n, af, c+488, 1, 0, c+128)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if kE&64 != 0 {
		goto o
	}
	kF = *(*int32)(unsafe.Add(a, uint32(af)))
	cr = kF - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = cr
	if cr != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn26300(m, af)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 2
	kG = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ag = m.T0[kG].(func(*base.Module, int32, int32, int32) int32)(m, 8869172, 11, 1)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	fQ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = fQ
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = fQ
	m.StepsLeft = b - 1
	kI = Fn9732(m, n, ag, c+464, 1, 0, c+120)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if kK&64 != 0 {
		goto p
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ag)))
	cs = kL - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn26300(m, ag)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 3
	kM = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ah = m.T0[kM].(func(*base.Module, int32, int32, int32) int32)(m, 8852777, 5, 1)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	fR = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = fR
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = fR
	m.StepsLeft = b - 1
	kO = Fn9732(m, n, ah, c+440, 1, 0, c+112)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if kQ&64 != 0 {
		goto q
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ah)))
	ct = kR - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn26300(m, ah)
	a = m.M
	b = m.StepsLeft
q:
	cu = 4
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = cu
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = cu
	kS = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ai = m.T0[kS].(func(*base.Module, int32, int32, int32) int32)(m, 8915711, 7, 1)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	fS = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = fS
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = fS
	m.StepsLeft = b - 1
	kU = Fn9732(m, n, ai, c+416, 1, 0, c+104)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if kW&64 != 0 {
		goto r
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ai)))
	cv = kX - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn26300(m, ai)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 1
	m.StepsLeft = b - 1
	r = Fn9524(m, 32)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(r))) = 644245094401
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(cw)
	kZ = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(r)+23)) = kZ
	uk = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = uk
	fT = 283467841536
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = fT
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = fT
	m.StepsLeft = b - 1
	k0 = Fn9719(m, n, r, c+392, 1, cw, c+96)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if k2&64 != 0 {
		goto s
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(r)))
	cx = k3 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn26300(m, r)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, _consts[55])) = n
	*(*int32)(unsafe.Add(a, uint32(n)+252)) = 5143
	k4 = *(*int32)(unsafe.Add(a, _consts[24]))
	D = c + 580
	base.MemoryFill(m, D, int32(0), int32(332))
	k5 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	k6 = m.T0[k5].(func(*base.Module, int32, int32, int32) int32)(m, 8538940, 22, 1)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 23001152
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = k6
	m.StepsLeft = b - 1
	bg = Fn9707(m, D, n, 0)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k4
	m.StepsLeft = b - 1
	Fn9709(m, bg, 1, c+80)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+252)) = 5143
	la = *(*int32)(unsafe.Add(a, _consts[23]))
	base.MemoryFill(m, D, int32(0), int32(332))
	lb = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	lc = m.T0[lb].(func(*base.Module, int32, int32, int32) int32)(m, 8538756, 13, 1)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 23001424
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = lc
	cy = 0
	m.StepsLeft = b - 1
	cz = Fn9707(m, D, cy, cy)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = la
	m.StepsLeft = b - 1
	Fn9709(m, cz, 1, c - -64)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = cz
	lg = *(*int32)(unsafe.Add(a, _consts[26]))
	base.MemoryFill(m, D, int32(0), int32(332))
	lh = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	li = m.T0[lh].(func(*base.Module, int32, int32, int32) int32)(m, 8539720, 21, 1)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+900)) = 23001648
	*(*int32)(unsafe.Add(a, uint32(c)+820)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = li
	m.StepsLeft = b - 1
	s = Fn9707(m, D, lg, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	cA = 4
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = cA
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = cA
	ll = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aj = m.T0[ll].(func(*base.Module, int32, int32, int32) int32)(m, 8849795, 14, 1)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	fU = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fU
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = fU
	m.StepsLeft = b - 1
	ln = Fn9732(m, s, aj, c+560, 1, 0, c+56)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	if lp&64 != 0 {
		goto t
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aj)))
	cB = lq - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cB
	if cB != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn26300(m, aj)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = 8
	lr = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ak = m.T0[lr].(func(*base.Module, int32, int32, int32) int32)(m, 8840936, 10, 1)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	fV = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fV
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = fV
	m.StepsLeft = b - 1
	lt = Fn9732(m, s, ak, c+536, 1, 0, c+48)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if lv&64 != 0 {
		goto u
	}
	lw = *(*int32)(unsafe.Add(a, uint32(ak)))
	cC = lw - 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cC
	if cC != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn26300(m, ak)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = 0
	lx = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	al = m.T0[lx].(func(*base.Module, int32, int32, int32) int32)(m, 8853169, 11, 1)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	fW = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fW
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = fW
	m.StepsLeft = b - 1
	lz = Fn9732(m, s, al, c+512, 1, 0, c+40)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if lB&64 != 0 {
		goto v
	}
	lC = *(*int32)(unsafe.Add(a, uint32(al)))
	cD = lC - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn26300(m, al)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = 4
	cE = 1
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = cE
	lD = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	am = m.T0[lD].(func(*base.Module, int32, int32, int32) int32)(m, 8847060, 19, cE)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	fX = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fX
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = fX
	m.StepsLeft = b - 1
	lF = Fn9732(m, s, am, c+488, 1, 0, c+32)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if lH&64 != 0 {
		goto w
	}
	lI = *(*int32)(unsafe.Add(a, uint32(am)))
	cF = lI - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = cF
	if cF != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn26300(m, am)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = 2
	lJ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	an = m.T0[lJ].(func(*base.Module, int32, int32, int32) int32)(m, 8847979, 15, 1)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	fY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fY
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = fY
	m.StepsLeft = b - 1
	lL = Fn9732(m, s, an, c+464, 1, 0, c+24)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if lN&64 != 0 {
		goto x
	}
	lO = *(*int32)(unsafe.Add(a, uint32(an)))
	cG = lO - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = cG
	if cG != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn26300(m, an)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = 3
	lP = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ao = m.T0[lP].(func(*base.Module, int32, int32, int32) int32)(m, 8847040, 19, 1)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	fZ = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fZ
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = fZ
	m.StepsLeft = b - 1
	lR = Fn9732(m, s, ao, c+440, 1, 0, c+16)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if lT&64 != 0 {
		goto y
	}
	lU = *(*int32)(unsafe.Add(a, uint32(ao)))
	cH = lU - 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cH
	if cH != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn26300(m, ao)
	a = m.M
	b = m.StepsLeft
y:
	cI = 4
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = cI
	lV = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ap = m.T0[lV].(func(*base.Module, int32, int32, int32) int32)(m, 8847963, 15, 1)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	f0 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f0
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = f0
	m.StepsLeft = b - 1
	lX = Fn9732(m, s, ap, c+416, 1, 0, c+8)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if lZ&64 != 0 {
		goto z
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	cJ = l2 - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cJ
	if cJ != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn26300(m, ap)
	a = m.M
	b = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 5
	l3 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aq = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, 8853027, 12, 1)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	f1 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(c))) = f1
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = f1
	m.StepsLeft = b - 1
	l5 = Fn9732(m, s, aq, c+392, 1, 0, c)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if l7&64 != 0 {
		goto A
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	cK = l8 - 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cK
	if cK != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn26300(m, aq)
	a = m.M
	b = m.StepsLeft
A:
	*(*int32)(unsafe.Add(a, _consts[58])) = s
	*(*int32)(unsafe.Add(a, uint32(s)+252)) = 5144
	m.G0 = c + 912
	l9 = m.G0
	e = l9 - 480
	m.G0 = e
	ma = *(*int32)(unsafe.Add(a, _consts[59]))
	mb = *(*int32)(unsafe.Add(a, _consts[45]))
	mc = *(*int32)(unsafe.Add(a, _consts[60]))
	md = *(*int32)(unsafe.Add(a, _consts[46]))
	cL = e + 148
	base.MemoryFill(m, cL, int32(0), int32(332))
	me = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	mf = m.T0[me].(func(*base.Module, int32, int32, int32) int32)(m, 8467111, 11, 1)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+468)) = 22985344
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = mf
	cM = 0
	m.StepsLeft = b - 1
	E = Fn9707(m, cL, cM, cM)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = md
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = mc
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = mb
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = ma
	m.StepsLeft = b - 1
	Fn9709(m, E, 4, e+80)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = 4
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = cN
	mj = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ar = m.T0[mj].(func(*base.Module, int32, int32, int32) int32)(m, 8847690, 13, cN)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	f2 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = f2
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = f2
	m.StepsLeft = b - 1
	ml = Fn9732(m, E, ar, e+128, 1, 0, e+72)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if mn&64 != 0 {
		goto B
	}
	mo = *(*int32)(unsafe.Add(a, uint32(ar)))
	cO = mo - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cO
	if cO != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn26300(m, ar)
	a = m.M
	b = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 2
	mp = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	as = m.T0[mp].(func(*base.Module, int32, int32, int32) int32)(m, 8865220, 14, 1)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	f3 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = f3
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = f3
	m.StepsLeft = b - 1
	mr = Fn9732(m, E, as, e+104, 1, 0, e - -64)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if mt&64 != 0 {
		goto C
	}
	mu = *(*int32)(unsafe.Add(a, uint32(as)))
	cP = mu - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn26300(m, as)
	a = m.M
	b = m.StepsLeft
C:
	*(*int32)(unsafe.Add(a, _consts[61])) = E
	*(*int32)(unsafe.Add(a, uint32(E)+252)) = 4849
	cQ = 75572772
	*(*int32)(unsafe.Add(a, uint32(E)+240)) = cQ
	base.MemoryCopy(m, cQ, int32(24074648), int32(96))
	*(*int32)(unsafe.Add(a, _consts[62])) = 4850
	*(*int32)(unsafe.Add(a, _consts[63])) = 4851
	*(*int32)(unsafe.Add(a, _consts[64])) = 4852
	*(*int32)(unsafe.Add(a, _consts[65])) = 4853
	*(*int32)(unsafe.Add(a, _consts[66])) = 56
	*(*int32)(unsafe.Add(a, _consts[67])) = 4854
	*(*int32)(unsafe.Add(a, _consts[68])) = 4855
	*(*int32)(unsafe.Add(a, _consts[69])) = 4856
	*(*int32)(unsafe.Add(a, _consts[70])) = 4857
	*(*int32)(unsafe.Add(a, _consts[71])) = 4858
	*(*int32)(unsafe.Add(a, _consts[72])) = 4859
	*(*int32)(unsafe.Add(a, _consts[73])) = 4860
	*(*int32)(unsafe.Add(a, _consts[74])) = 4861
	*(*int32)(unsafe.Add(a, _consts[75])) = 4862
	*(*int32)(unsafe.Add(a, _consts[76])) = 4863
	*(*int32)(unsafe.Add(a, _consts[77])) = 4864
	mv = *(*int32)(unsafe.Add(a, _consts[43]))
	mw = *(*int32)(unsafe.Add(a, _consts[45]))
	mx = *(*int32)(unsafe.Add(a, _consts[60]))
	my = *(*int32)(unsafe.Add(a, _consts[46]))
	cR = e + 148
	base.MemoryFill(m, cR, int32(0), int32(332))
	mz = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	mA = m.T0[mz].(func(*base.Module, int32, int32, int32) int32)(m, 8538926, 13, 1)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+468)) = 22986720
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = mA
	cS = 0
	m.StepsLeft = b - 1
	x = Fn9707(m, cR, cS, cS)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = my
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = mx
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = mw
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = mv
	m.StepsLeft = b - 1
	Fn9709(m, x, 4, e+48)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = 4
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = cT
	mE = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	at = m.T0[mE].(func(*base.Module, int32, int32, int32) int32)(m, 8847690, 13, cT)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	f4 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = f4
	*(*int64)(unsafe.Add(a, uint32(e)+120)) = f4
	m.StepsLeft = b - 1
	mG = Fn9732(m, x, at, e+128, 1, 0, e+40)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if mI&64 != 0 {
		goto D
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(at)))
	cU = mJ - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = cU
	if cU != 0 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn26300(m, at)
	a = m.M
	b = m.StepsLeft
D:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 2
	mK = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	au = m.T0[mK].(func(*base.Module, int32, int32, int32) int32)(m, 8865220, 14, 1)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	f5 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = f5
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = f5
	m.StepsLeft = b - 1
	mM = Fn9732(m, x, au, e+104, 1, 0, e+32)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if mO&64 != 0 {
		goto E
	}
	mP = *(*int32)(unsafe.Add(a, uint32(au)))
	cV = mP - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = cV
	if cV != 0 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn26300(m, au)
	a = m.M
	b = m.StepsLeft
E:
	t = x + 44
	m.StepsLeft = b - 1
	mQ = Fn11433(m, t, 8504371, 8)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mR = *(*int32)(unsafe.Add(a, _consts[78]))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+336))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	cX = 0
	m.StepsLeft = b - 1
	bh = Fn9819(m, cW+32, mS, 1, base.B2i32(mT != 2), cX, cX)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, _consts[78]))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+380))
	*(*int32)(unsafe.Add(a, uint32(bh)+40)) = cZ
	mV = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if mV&64 != 0 {
		goto ah
	}
	c0 = 262
ai:
	*(*int32)(unsafe.Add(a, uint32(bh)+48)) = c0
	mW = *(*int32)(unsafe.Add(a, uint32(cY)+340))
	*(*int32)(unsafe.Add(a, uint32(bh)+32)) = mW
	m.StepsLeft = b - 1
	mX = Fn11433(m, t, 8504362, 8)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(mX)))
	mY = *(*int32)(unsafe.Add(a, _consts[78]))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+336))
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	c2 = 0
	m.StepsLeft = b - 1
	bi = Fn9819(m, c1+32, mZ, 1, base.B2i32(m0 != 2), c2, c2)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[78]))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+380))
	*(*int32)(unsafe.Add(a, uint32(bi)+40)) = c4
	m2 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if m2&64 != 0 {
		goto aj
	}
	c5 = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(bi)+48)) = c5
	m3 = *(*int32)(unsafe.Add(a, uint32(c3)+340))
	*(*int32)(unsafe.Add(a, uint32(bi)+32)) = m3
	m.StepsLeft = b - 1
	m4 = Fn11433(m, t, 8433227, 5)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m5 = *(*int32)(unsafe.Add(a, _consts[78]))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+336))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	c7 = 0
	m.StepsLeft = b - 1
	bj = Fn9819(m, c6+32, m6, 1, base.B2i32(m7 != 2), c7, c7)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[78]))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+380))
	*(*int32)(unsafe.Add(a, uint32(bj)+40)) = c9
	m9 = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if m9&64 != 0 {
		goto al
	}
	da = 262
am:
	*(*int32)(unsafe.Add(a, uint32(bj)+48)) = da
	na = *(*int32)(unsafe.Add(a, uint32(c8)+340))
	*(*int32)(unsafe.Add(a, uint32(bj)+32)) = na
	m.StepsLeft = b - 1
	nb = Fn11433(m, t, 8433177, 5)
	a = m.M
	b = m.StepsLeft
	db = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, _consts[78]))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+336))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	dc = 0
	m.StepsLeft = b - 1
	bk = Fn9819(m, db+32, nd, 1, base.B2i32(ne != 2), dc, dc)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, _consts[78]))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+380))
	*(*int32)(unsafe.Add(a, uint32(bk)+40)) = de
	ng = *(*int32)(unsafe.Add(a, uint32(de)+4))
	if ng&64 != 0 {
		goto an
	}
	df = 262
ao:
	*(*int32)(unsafe.Add(a, uint32(bk)+48)) = df
	nh = *(*int32)(unsafe.Add(a, uint32(dd)+340))
	*(*int32)(unsafe.Add(a, uint32(bk)+32)) = nh
	m.StepsLeft = b - 1
	ni = Fn11433(m, t, 8433211, 6)
	a = m.M
	b = m.StepsLeft
	dg = *(*int32)(unsafe.Add(a, uint32(ni)))
	nj = *(*int32)(unsafe.Add(a, _consts[78]))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+336))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	dh = 0
	m.StepsLeft = b - 1
	bl = Fn9819(m, dg+32, nk, 1, base.B2i32(nl != 2), dh, dh)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, _consts[78]))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+380))
	*(*int32)(unsafe.Add(a, uint32(bl)+40)) = dj
	nn = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if nn&64 != 0 {
		goto ap
	}
	dk = 262
aq:
	*(*int32)(unsafe.Add(a, uint32(bl)+48)) = dk
	no = *(*int32)(unsafe.Add(a, uint32(di)+340))
	*(*int32)(unsafe.Add(a, uint32(bl)+32)) = no
	m.StepsLeft = b - 1
	np = Fn11433(m, t, 8433176, 6)
	a = m.M
	b = m.StepsLeft
	dl = *(*int32)(unsafe.Add(a, uint32(np)))
	nq = *(*int32)(unsafe.Add(a, _consts[78]))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+336))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	dm = 0
	m.StepsLeft = b - 1
	bm = Fn9819(m, dl+32, nr, 1, base.B2i32(ns != 2), dm, dm)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, _consts[78]))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+380))
	*(*int32)(unsafe.Add(a, uint32(bm)+40)) = do
	nu = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if nu&64 != 0 {
		goto ar
	}
	dp = 262
as:
	*(*int32)(unsafe.Add(a, uint32(bm)+48)) = dp
	nv = *(*int32)(unsafe.Add(a, uint32(dn)+340))
	*(*int32)(unsafe.Add(a, uint32(bm)+32)) = nv
	m.StepsLeft = b - 1
	nw = Fn11433(m, t, 8433154, 7)
	a = m.M
	b = m.StepsLeft
	dq = *(*int32)(unsafe.Add(a, uint32(nw)))
	nx = *(*int32)(unsafe.Add(a, _consts[78]))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+336))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	dr = 0
	m.StepsLeft = b - 1
	bn = Fn9819(m, dq+32, ny, 1, base.B2i32(nz != 2), dr, dr)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, _consts[78]))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+380))
	*(*int32)(unsafe.Add(a, uint32(bn)+40)) = dt
	nB = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if nB&64 != 0 {
		goto at
	}
	du = 262
au:
	*(*int32)(unsafe.Add(a, uint32(bn)+48)) = du
	nC = *(*int32)(unsafe.Add(a, uint32(ds)+340))
	*(*int32)(unsafe.Add(a, uint32(bn)+32)) = nC
	m.StepsLeft = b - 1
	nD = Fn11433(m, t, 8433199, 11)
	a = m.M
	b = m.StepsLeft
	dv = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = *(*int32)(unsafe.Add(a, _consts[78]))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+336))
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	dw = 0
	m.StepsLeft = b - 1
	bo = Fn9819(m, dv+32, nF, 1, base.B2i32(nG != 2), dw, dw)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, _consts[78]))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+380))
	*(*int32)(unsafe.Add(a, uint32(bo)+40)) = dy
	nI = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if nI&64 != 0 {
		goto av
	}
	dz = 262
aw:
	*(*int32)(unsafe.Add(a, uint32(bo)+48)) = dz
	nJ = *(*int32)(unsafe.Add(a, uint32(dx)+340))
	*(*int32)(unsafe.Add(a, uint32(bo)+32)) = nJ
	m.StepsLeft = b - 1
	nK = Fn11433(m, t, 8675000, 11)
	a = m.M
	b = m.StepsLeft
	dA = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, _consts[78]))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+336))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	dB = 0
	m.StepsLeft = b - 1
	bp = Fn9819(m, dA+32, nM, 1, base.B2i32(nN != 2), dB, dB)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, _consts[78]))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+380))
	*(*int32)(unsafe.Add(a, uint32(bp)+40)) = dD
	nP = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if nP&64 != 0 {
		goto ax
	}
	dE = 262
ay:
	*(*int32)(unsafe.Add(a, uint32(bp)+48)) = dE
	nQ = *(*int32)(unsafe.Add(a, uint32(dC)+340))
	*(*int32)(unsafe.Add(a, uint32(bp)+32)) = nQ
	m.StepsLeft = b - 1
	nR = Fn11433(m, t, 8675285, 9)
	a = m.M
	b = m.StepsLeft
	dF = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, _consts[78]))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+336))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	dG = 0
	m.StepsLeft = b - 1
	bq = Fn9819(m, dF+32, nT, 1, base.B2i32(nU != 2), dG, dG)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, _consts[78]))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+380))
	*(*int32)(unsafe.Add(a, uint32(bq)+40)) = dI
	nW = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if nW&64 != 0 {
		goto az
	}
	dJ = 262
aA:
	*(*int32)(unsafe.Add(a, uint32(bq)+48)) = dJ
	nX = *(*int32)(unsafe.Add(a, uint32(dH)+340))
	*(*int32)(unsafe.Add(a, uint32(bq)+32)) = nX
	*(*int32)(unsafe.Add(a, _consts[79])) = x
	*(*int32)(unsafe.Add(a, uint32(x)+252)) = 4849
	*(*int32)(unsafe.Add(a, uint32(x)+256)) = 4865
	*(*int32)(unsafe.Add(a, uint32(x)+240)) = 75572772
	nY = *(*int32)(unsafe.Add(a, _consts[24]))
	dK = e + 148
	base.MemoryFill(m, dK, int32(0), int32(332))
	nZ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	n0 = m.T0[nZ].(func(*base.Module, int32, int32, int32) int32)(m, 8538814, 22, 1)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+468)) = 22987792
	*(*int32)(unsafe.Add(a, uint32(e)+388)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = n0
	m.StepsLeft = b - 1
	av = Fn9707(m, dK, x, 0)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = nY
	m.StepsLeft = b - 1
	Fn9709(m, av, 1, e+16)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	dL = 4
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = dL
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = dL
	n4 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aw = m.T0[n4].(func(*base.Module, int32, int32, int32) int32)(m, 8840396, 17, 1)
	a = m.M
	b = m.StepsLeft
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	f6 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = f6
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = f6
	m.StepsLeft = b - 1
	n6 = Fn9732(m, av, aw, e+128, 1, 0, e+8)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	if n8&64 != 0 {
		goto F
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	dM = n9 - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dM
	if dM != 0 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn26300(m, aw)
	a = m.M
	b = m.StepsLeft
F:
	*(*int32)(unsafe.Add(a, _consts[80])) = av
	*(*int32)(unsafe.Add(a, uint32(av)+256)) = 4865
	*(*int32)(unsafe.Add(a, uint32(av)+252)) = 4849
	m.G0 = e + 480
	oa = m.G0
	d = oa - 832
	m.G0 = d
	ob = *(*int32)(unsafe.Add(a, _consts[47]))
	F = d + 500
	base.MemoryFill(m, F, int32(0), int32(332))
	oc = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	od = m.T0[oc].(func(*base.Module, int32, int32, int32) int32)(m, 8578962, 11, 1)
	a = m.M
	b = m.StepsLeft
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+820)) = 22987904
	*(*int32)(unsafe.Add(a, uint32(d)+740)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = od
	m.StepsLeft = b - 1
	G = Fn9707(m, F, 0, 536870912)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ob
	m.StepsLeft = b - 1
	Fn9709(m, G, 1, d+192)
	a = m.M
	b = m.StepsLeft
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oh = Fn11433(m, G+44, 8414737, 13)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, _consts[78]))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+336))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dO = 0
	m.StepsLeft = b - 1
	br = Fn9819(m, dN+32, oj, 1, base.B2i32(ok != 2), dO, dO)
	a = m.M
	b = m.StepsLeft
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, _consts[78]))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+364))
	*(*int32)(unsafe.Add(a, uint32(br)+40)) = dQ
	om = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if om&64 != 0 {
		goto aB
	}
	dR = 262
aC:
	*(*int32)(unsafe.Add(a, uint32(br)+48)) = dR
	on = *(*int32)(unsafe.Add(a, uint32(dP)+340))
	*(*int32)(unsafe.Add(a, uint32(br)+32)) = on
	*(*int32)(unsafe.Add(a, _consts[81])) = G
	*(*int32)(unsafe.Add(a, uint32(G)+252)) = 4907
	dS = 75572888
	*(*int32)(unsafe.Add(a, uint32(G)+240)) = dS
	base.MemoryCopy(m, dS, int32(24074648), int32(104))
	*(*int32)(unsafe.Add(a, _consts[82])) = 4908
	*(*int32)(unsafe.Add(a, _consts[83])) = 4168
	*(*int32)(unsafe.Add(a, _consts[84])) = 4909
	*(*int32)(unsafe.Add(a, _consts[85])) = 4910
	oo = *(*int32)(unsafe.Add(a, _consts[43]))
	base.MemoryFill(m, F, int32(0), int32(332))
	op = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	oq = m.T0[op].(func(*base.Module, int32, int32, int32) int32)(m, 8538779, 17, 1)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+820)) = 22989296
	*(*int32)(unsafe.Add(a, uint32(d)+740)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = oq
	m.StepsLeft = b - 1
	ax = Fn9707(m, F, G, 0)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = oo
	m.StepsLeft = b - 1
	Fn9709(m, ax, 1, d+176)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+256)) = 4911
	*(*int32)(unsafe.Add(a, uint32(ax)+252)) = 4907
	base.MemoryFill(m, F, int32(0), int32(332))
	ou = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ov = m.T0[ou].(func(*base.Module, int32, int32, int32) int32)(m, 8539210, 18, 1)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+820)) = 22989856
	*(*int32)(unsafe.Add(a, uint32(d)+740)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = ov
	m.StepsLeft = b - 1
	l = Fn9707(m, F, ax, 0)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+488)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = 240
	oy = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ay = m.T0[oy].(func(*base.Module, int32, int32, int32) int32)(m, 8894273, 17, 1)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	f7 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = f7
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = f7
	m.StepsLeft = b - 1
	oA = Fn9732(m, l, ay, d+480, 1, 0, d+168)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if oC&64 != 0 {
		goto G
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ay)))
	dT = oD - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT
	if dT != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn26300(m, ay)
	a = m.M
	b = m.StepsLeft
G:
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = 32
	oE = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	az = m.T0[oE].(func(*base.Module, int32, int32, int32) int32)(m, 8912024, 19, 1)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	f8 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = f8
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = f8
	m.StepsLeft = b - 1
	oG = Fn9732(m, l, az, d+464, 1, 0, d+160)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if oI&64 != 0 {
		goto H
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(az)))
	dU = oJ - 1
	*(*int32)(unsafe.Add(a, uint32(az))) = dU
	if dU != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn26300(m, az)
	a = m.M
	b = m.StepsLeft
H:
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = 0
	oK = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aA = m.T0[oK].(func(*base.Module, int32, int32, int32) int32)(m, 8882104, 19, 1)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	f9 = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = f9
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = f9
	m.StepsLeft = b - 1
	oM = Fn9732(m, l, aA, d+448, 1, 0, d+152)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+4)))
	if oO&64 != 0 {
		goto I
	}
	oP = *(*int32)(unsafe.Add(a, uint32(aA)))
	dV = oP - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dV
	if dV != 0 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn26300(m, aA)
	a = m.M
	b = m.StepsLeft
I:
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = 16
	oQ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aB = m.T0[oQ].(func(*base.Module, int32, int32, int32) int32)(m, 8904431, 15, 1)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	ga = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = ga
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = ga
	m.StepsLeft = b - 1
	oS = Fn9732(m, l, aB, d+432, 1, 0, d+144)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if oU&64 != 0 {
		goto J
	}
	oV = *(*int32)(unsafe.Add(a, uint32(aB)))
	dW = oV - 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dW
	if dW != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn26300(m, aB)
	a = m.M
	b = m.StepsLeft
J:
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = 3840
	oW = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aC = m.T0[oW].(func(*base.Module, int32, int32, int32) int32)(m, 8894259, 13, 1)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	gb = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = gb
	*(*int64)(unsafe.Add(a, uint32(d)+376)) = gb
	m.StepsLeft = b - 1
	oY = Fn9732(m, l, aC, d+384, 1, 0, d+136)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if o0&64 != 0 {
		goto K
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	dX = o1 - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn26300(m, aC)
	a = m.M
	b = m.StepsLeft
K:
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = 0
	o2 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aD = m.T0[o2].(func(*base.Module, int32, int32, int32) int32)(m, 8912008, 15, 1)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	gc = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = gc
	*(*int64)(unsafe.Add(a, uint32(d)+352)) = gc
	m.StepsLeft = b - 1
	o4 = Fn9732(m, l, aD, d+360, 1, 0, d+128)
	a = m.M
	b = m.StepsLeft
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	if o6&64 != 0 {
		goto L
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	dY = o7 - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dY
	if dY != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn26300(m, aD)
	a = m.M
	b = m.StepsLeft
L:
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = 16384
	o8 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aE = m.T0[o8].(func(*base.Module, int32, int32, int32) int32)(m, 8867350, 15, 1)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	gd = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = gd
	*(*int64)(unsafe.Add(a, uint32(d)+328)) = gd
	m.StepsLeft = b - 1
	pa = Fn9732(m, l, aE, d+336, 1, 0, d+120)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if pc&64 != 0 {
		goto M
	}
	pd = *(*int32)(unsafe.Add(a, uint32(aE)))
	dZ = pd - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dZ
	if dZ != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn26300(m, aE)
	a = m.M
	b = m.StepsLeft
M:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = 256
	pe = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aF = m.T0[pe].(func(*base.Module, int32, int32, int32) int32)(m, 8912093, 15, 1)
	a = m.M
	b = m.StepsLeft
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	ge = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = ge
	*(*int64)(unsafe.Add(a, uint32(d)+304)) = ge
	m.StepsLeft = b - 1
	pg = Fn9732(m, l, aF, d+312, 1, 0, d+112)
	a = m.M
	b = m.StepsLeft
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+4)))
	if pi&64 != 0 {
		goto N
	}
	pj = *(*int32)(unsafe.Add(a, uint32(aF)))
	d0 = pj - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d0
	if d0 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn26300(m, aF)
	a = m.M
	b = m.StepsLeft
N:
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = 256
	pk = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aG = m.T0[pk].(func(*base.Module, int32, int32, int32) int32)(m, 8840985, 19, 1)
	a = m.M
	b = m.StepsLeft
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	gf = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = gf
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = gf
	m.StepsLeft = b - 1
	pm = Fn9732(m, l, aG, d+288, 1, 0, d+104)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if po&64 != 0 {
		goto O
	}
	pp = *(*int32)(unsafe.Add(a, uint32(aG)))
	d1 = pp - 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d1
	if d1 != 0 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn26300(m, aG)
	a = m.M
	b = m.StepsLeft
O:
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+264)) = 28672
	pq = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aH = m.T0[pq].(func(*base.Module, int32, int32, int32) int32)(m, 8894291, 15, 1)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	gg = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = gg
	*(*int64)(unsafe.Add(a, uint32(d)+256)) = gg
	m.StepsLeft = b - 1
	ps = Fn9732(m, l, aH, d+264, 1, 0, d+96)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+4)))
	if pu&64 != 0 {
		goto P
	}
	pv = *(*int32)(unsafe.Add(a, uint32(aH)))
	d2 = pv - 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d2
	if d2 != 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn26300(m, aH)
	a = m.M
	b = m.StepsLeft
P:
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 4096
	pw = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aI = m.T0[pw].(func(*base.Module, int32, int32, int32) int32)(m, 8862732, 9, 1)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	gh = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = gh
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = gh
	m.StepsLeft = b - 1
	py = Fn9732(m, l, aI, d+240, 1, 0, d+88)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if pA&64 != 0 {
		goto Q
	}
	pB = *(*int32)(unsafe.Add(a, uint32(aI)))
	d3 = pB - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn26300(m, aI)
	a = m.M
	b = m.StepsLeft
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 8192
	pC = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aJ = m.T0[pC].(func(*base.Module, int32, int32, int32) int32)(m, 8867640, 10, 1)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	gi = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = gi
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = gi
	m.StepsLeft = b - 1
	pE = Fn9732(m, l, aJ, d+216, 1, 0, d+80)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+4)))
	if pG&64 != 0 {
		goto R
	}
	pH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	d4 = pH - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d4
	if d4 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn26300(m, aJ)
	a = m.M
	b = m.StepsLeft
R:
	*(*int32)(unsafe.Add(a, uint32(l)+256)) = 4912
	*(*int32)(unsafe.Add(a, uint32(l)+252)) = 4907
	*(*int32)(unsafe.Add(a, _consts[87])) = l
	pI = *(*int32)(unsafe.Add(a, _consts[24]))
	H = d + 500
	base.MemoryFill(m, H, int32(0), int32(332))
	pJ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	pK = m.T0[pJ].(func(*base.Module, int32, int32, int32) int32)(m, 8538770, 26, 1)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+820)) = 22990208
	*(*int32)(unsafe.Add(a, uint32(d)+740)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = pK
	m.StepsLeft = b - 1
	bs = Fn9707(m, H, l, 0)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = pI
	m.StepsLeft = b - 1
	Fn9709(m, bs, 1, d - -64)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+252)) = 4907
	base.MemoryCopy(m, int32(75573004), int32(75572888), int32(104))
	*(*int32)(unsafe.Add(a, _consts[89])) = 4913
	d5 = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = d5
	pO = *(*int32)(unsafe.Add(a, _consts[46]))
	pP = *(*int32)(unsafe.Add(a, _consts[87]))
	base.MemoryFill(m, H, d5, int32(332))
	pQ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	pR = m.T0[pQ].(func(*base.Module, int32, int32, int32) int32)(m, 8539789, 12, 1)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+820)) = 22990496
	*(*int32)(unsafe.Add(a, uint32(d)+740)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = pR
	m.StepsLeft = b - 1
	a6 = Fn9707(m, H, pP, 0)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = pO
	m.StepsLeft = b - 1
	Fn9709(m, a6, 1, d+48)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[91])) = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+252)) = 4907
	*(*int32)(unsafe.Add(a, uint32(a6)+240)) = 75573004
	pV = *(*int32)(unsafe.Add(a, _consts[24]))
	pW = *(*int32)(unsafe.Add(a, _consts[43]))
	pX = *(*int32)(unsafe.Add(a, _consts[81]))
	base.MemoryFill(m, H, int32(0), int32(332))
	pY = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	pZ = m.T0[pY].(func(*base.Module, int32, int32, int32) int32)(m, 8467278, 13, 1)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+820)) = 22990640
	*(*int32)(unsafe.Add(a, uint32(d)+740)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = pZ
	m.StepsLeft = b - 1
	u = Fn9707(m, H, pX, 0)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = pW
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = pV
	m.StepsLeft = b - 1
	Fn9709(m, u, 2, d+32)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+488)) = 4
	d6 = 1
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = d6
	p3 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aK = m.T0[p3].(func(*base.Module, int32, int32, int32) int32)(m, 8910441, 13, d6)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	gj = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gj
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = gj
	m.StepsLeft = b - 1
	p5 = Fn9732(m, u, aK, d+480, 1, 0, d+24)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if p7&64 != 0 {
		goto S
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	d7 = p8 - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d7
	if d7 != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn26300(m, aK)
	a = m.M
	b = m.StepsLeft
S:
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = 2
	p9 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aL = m.T0[p9].(func(*base.Module, int32, int32, int32) int32)(m, 8921230, 10, 1)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	gk = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gk
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = gk
	m.StepsLeft = b - 1
	qb = Fn9732(m, u, aL, d+464, 1, 0, d+16)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	if qd&64 != 0 {
		goto T
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aL)))
	d8 = qe - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d8
	if d8 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn26300(m, aL)
	a = m.M
	b = m.StepsLeft
T:
	d9 = 4
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = d9
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = d9
	qf = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aM = m.T0[qf].(func(*base.Module, int32, int32, int32) int32)(m, 8839371, 10, 1)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	gl = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gl
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = gl
	m.StepsLeft = b - 1
	qh = Fn9732(m, u, aM, d+448, 1, 0, d+8)
	a = m.M
	b = m.StepsLeft
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	if qj&64 != 0 {
		goto U
	}
	qk = *(*int32)(unsafe.Add(a, uint32(aM)))
	ea = qk - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ea
	if ea != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn26300(m, aM)
	a = m.M
	b = m.StepsLeft
U:
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = 4
	eb = 8
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = eb
	ql = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aN = m.T0[ql].(func(*base.Module, int32, int32, int32) int32)(m, 8846040, eb, 1)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	gm = 68719476736
	*(*int64)(unsafe.Add(a, uint32(d))) = gm
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = gm
	m.StepsLeft = b - 1
	qn = Fn9732(m, u, aN, d+432, 1, 0, d)
	a = m.M
	b = m.StepsLeft
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if qp&64 != 0 {
		goto V
	}
	qq = *(*int32)(unsafe.Add(a, uint32(aN)))
	ec = qq - 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ec
	if ec != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn26300(m, aN)
	a = m.M
	b = m.StepsLeft
V:
	a7 = u + 44
	m.StepsLeft = b - 1
	qr = Fn11433(m, a7, 8418602, 7)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(qr)))
	qs = *(*int32)(unsafe.Add(a, _consts[78]))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+336))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	ee = 0
	m.StepsLeft = b - 1
	bt = Fn9819(m, ed+32, qt, 1, base.B2i32(qu != 2), ee, ee)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, _consts[78]))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+380))
	*(*int32)(unsafe.Add(a, uint32(bt)+40)) = eg
	qw = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	if qw&64 != 0 {
		goto aD
	}
	eh = 262
aE:
	*(*int32)(unsafe.Add(a, uint32(bt)+48)) = eh
	qx = *(*int32)(unsafe.Add(a, uint32(ef)+340))
	*(*int32)(unsafe.Add(a, uint32(bt)+32)) = qx
	m.StepsLeft = b - 1
	qy = Fn11433(m, a7, 8418594, 7)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(qy)))
	qz = *(*int32)(unsafe.Add(a, _consts[78]))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+336))
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	ej = 0
	m.StepsLeft = b - 1
	bu = Fn9819(m, ei+32, qA, 1, base.B2i32(qB != 2), ej, ej)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, _consts[78]))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+380))
	*(*int32)(unsafe.Add(a, uint32(bu)+40)) = el
	qD = *(*int32)(unsafe.Add(a, uint32(el)+4))
	if qD&64 != 0 {
		goto aF
	}
	em = 262
aG:
	*(*int32)(unsafe.Add(a, uint32(bu)+48)) = em
	qE = *(*int32)(unsafe.Add(a, uint32(ek)+340))
	*(*int32)(unsafe.Add(a, uint32(bu)+32)) = qE
	m.StepsLeft = b - 1
	qF = Fn11433(m, a7, 8629061, 13)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(qF)))
	qG = *(*int32)(unsafe.Add(a, _consts[78]))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+336))
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	eo = 0
	m.StepsLeft = b - 1
	bv = Fn9819(m, en+32, qH, 1, base.B2i32(qI != 2), eo, eo)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, _consts[78]))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+380))
	*(*int32)(unsafe.Add(a, uint32(bv)+40)) = eq
	qK = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if qK&64 != 0 {
		goto aH
	}
	er = 262
aI:
	*(*int32)(unsafe.Add(a, uint32(bv)+48)) = er
	qL = *(*int32)(unsafe.Add(a, uint32(ep)+340))
	*(*int32)(unsafe.Add(a, uint32(bv)+32)) = qL
	m.StepsLeft = b - 1
	qM = Fn11433(m, a7, 8629075, 13)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(qM)))
	qN = *(*int32)(unsafe.Add(a, _consts[78]))
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+336))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	et = 0
	m.StepsLeft = b - 1
	bw = Fn9819(m, es+32, qO, 1, base.B2i32(qP != 2), et, et)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, _consts[78]))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+380))
	*(*int32)(unsafe.Add(a, uint32(bw)+40)) = ev
	qR = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if qR&64 != 0 {
		goto aJ
	}
	ew = 262
aK:
	*(*int32)(unsafe.Add(a, uint32(bw)+48)) = ew
	qS = *(*int32)(unsafe.Add(a, uint32(eu)+340))
	*(*int32)(unsafe.Add(a, uint32(bw)+32)) = qS
	*(*int32)(unsafe.Add(a, _consts[92])) = u
	*(*int32)(unsafe.Add(a, uint32(u)+252)) = 4907
	*(*int32)(unsafe.Add(a, uint32(u)+240)) = 75573004
	ex = d + 500
	base.MemoryFill(m, ex, int32(0), int32(332))
	qT = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	qU = m.T0[qT].(func(*base.Module, int32, int32, int32) int32)(m, 8467260, 17, 1)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+820)) = 22992368
	*(*int32)(unsafe.Add(a, uint32(d)+740)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = qU
	m.StepsLeft = b - 1
	ey = Fn9707(m, ex, u, 0)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = ey
	*(*int32)(unsafe.Add(a, uint32(ey)+252)) = 4907
	m.G0 = d + 832
	qX = m.G0
	h = qX - 480
	m.G0 = h
	qY = *(*int32)(unsafe.Add(a, _consts[23]))
	qZ = *(*int32)(unsafe.Add(a, _consts[46]))
	q0 = *(*int32)(unsafe.Add(a, _consts[45]))
	q1 = *(*int32)(unsafe.Add(a, _consts[60]))
	ez = h + 148
	base.MemoryFill(m, ez, int32(0), int32(332))
	q2 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	q3 = m.T0[q2].(func(*base.Module, int32, int32, int32) int32)(m, 8431273, 19, 1)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+468)) = 22992464
	*(*int32)(unsafe.Add(a, uint32(h)+388)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = q3
	eA = 0
	m.StepsLeft = b - 1
	v = Fn9707(m, ez, eA, eA)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = q1
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = q0
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = qZ
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = qY
	m.StepsLeft = b - 1
	Fn9709(m, v, 4, h+32)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+136)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = 2
	q7 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aO = m.T0[q7].(func(*base.Module, int32, int32, int32) int32)(m, 8882124, 12, 1)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	gn = 68719476736
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = gn
	*(*int64)(unsafe.Add(a, uint32(h)+120)) = gn
	m.StepsLeft = b - 1
	q9 = Fn9732(m, v, aO, h+128, 1, 0, h+24)
	a = m.M
	b = m.StepsLeft
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if rb&64 != 0 {
		goto W
	}
	rc = *(*int32)(unsafe.Add(a, uint32(aO)))
	eB = rc - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eB
	if eB != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn26300(m, aO)
	a = m.M
	b = m.StepsLeft
W:
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = 0
	rd = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aP = m.T0[rd].(func(*base.Module, int32, int32, int32) int32)(m, 8882137, 12, 1)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	gp = 68719476736
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = gp
	*(*int64)(unsafe.Add(a, uint32(h)+96)) = gp
	m.StepsLeft = b - 1
	rf = Fn9732(m, v, aP, h+104, 1, 0, h+16)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+4)))
	if rh&64 != 0 {
		goto X
	}
	ri = *(*int32)(unsafe.Add(a, uint32(aP)))
	eC = ri - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn26300(m, aP)
	a = m.M
	b = m.StepsLeft
X:
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 4
	eD = 1
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = eD
	rj = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aQ = m.T0[rj].(func(*base.Module, int32, int32, int32) int32)(m, 8907568, 14, eD)
	a = m.M
	b = m.StepsLeft
	rk = m.ExcPending
	if rk != 0 {
		goto a
	}
	gq = 68719476736
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = gq
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = gq
	m.StepsLeft = b - 1
	rl = Fn9732(m, v, aQ, h+80, 1, 0, h+8)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if rn&64 != 0 {
		goto Y
	}
	ro = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eE = ro - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eE
	if eE != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn26300(m, aQ)
	a = m.M
	b = m.StepsLeft
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 0
	rp = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aR = m.T0[rp].(func(*base.Module, int32, int32, int32) int32)(m, 8880788, 12, 1)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	gr = 68719476736
	*(*int64)(unsafe.Add(a, uint32(h))) = gr
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = gr
	m.StepsLeft = b - 1
	rr = Fn9732(m, v, aR, h+56, 1, 0, h)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if rt&64 != 0 {
		goto Z
	}
	ru = *(*int32)(unsafe.Add(a, uint32(aR)))
	eF = ru - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eF
	if eF != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn26300(m, aR)
	a = m.M
	b = m.StepsLeft
Z:
	*(*int32)(unsafe.Add(a, _consts[94])) = v
	*(*int32)(unsafe.Add(a, uint32(v)+252)) = 5011
	*(*int32)(unsafe.Add(a, uint32(v)+256)) = 5012
	eG = 75573120
	*(*int32)(unsafe.Add(a, uint32(v)+240)) = eG
	base.MemoryCopy(m, eG, int32(24074648), int32(104))
	*(*int32)(unsafe.Add(a, _consts[95])) = 5013
	*(*int32)(unsafe.Add(a, _consts[96])) = 5014
	*(*int32)(unsafe.Add(a, _consts[97])) = 5015
	*(*int32)(unsafe.Add(a, _consts[98])) = 24
	*(*int32)(unsafe.Add(a, _consts[99])) = 5016
	a8 = h + 148
	base.MemoryFill(m, a8, int32(0), int32(332))
	rv = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	rw = m.T0[rv].(func(*base.Module, int32, int32, int32) int32)(m, 8683735, 8, 1)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+468)) = 22993776
	*(*int32)(unsafe.Add(a, uint32(h)+388)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = rw
	m.StepsLeft = b - 1
	bx = Fn9707(m, a8, v, 0)
	a = m.M
	b = m.StepsLeft
	ry = m.ExcPending
	if ry != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+256)) = 5012
	*(*int32)(unsafe.Add(a, uint32(bx)+252)) = 5011
	rz = *(*int32)(unsafe.Add(a, _consts[94]))
	base.MemoryFill(m, a8, int32(0), int32(332))
	rA = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	rB = m.T0[rA].(func(*base.Module, int32, int32, int32) int32)(m, 8641888, 8, 1)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(h)+468)) = eH
	*(*int32)(unsafe.Add(a, uint32(h)+388)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = rB
	m.StepsLeft = b - 1
	by = Fn9707(m, a8, rz, eH)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = by
	*(*int32)(unsafe.Add(a, uint32(by)+256)) = 5012
	*(*int32)(unsafe.Add(a, uint32(by)+252)) = 5011
	m.G0 = h + 480
	rE = m.G0
	i = rE - 464
	m.G0 = i
	rF = *(*int32)(unsafe.Add(a, _consts[23]))
	rG = *(*int32)(unsafe.Add(a, _consts[46]))
	y = i + 132
	base.MemoryFill(m, y, int32(0), int32(332))
	rH = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	rI = m.T0[rH].(func(*base.Module, int32, int32, int32) int32)(m, 8572141, 7, 1)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+452)) = 22994784
	*(*int32)(unsafe.Add(a, uint32(i)+372)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = rI
	m.StepsLeft = b - 1
	I = Fn9707(m, y, 0, 64)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = rG
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = rF
	m.StepsLeft = b - 1
	Fn9709(m, I, 2, i+48)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = I
	*(*int32)(unsafe.Add(a, uint32(I)+252)) = 5083
	*(*int32)(unsafe.Add(a, uint32(I)+256)) = 5084
	eI = 75573400
	*(*int32)(unsafe.Add(a, uint32(I)+240)) = eI
	base.MemoryCopy(m, eI, int32(24074648), int32(104))
	*(*int32)(unsafe.Add(a, _consts[103])) = 5085
	*(*int32)(unsafe.Add(a, _consts[104])) = 5086
	*(*int32)(unsafe.Add(a, _consts[105])) = 5087
	*(*int32)(unsafe.Add(a, _consts[106])) = 16
	*(*int32)(unsafe.Add(a, _consts[107])) = 5088
	base.MemoryFill(m, y, int32(0), int32(332))
	rM = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	rN = m.T0[rM].(func(*base.Module, int32, int32, int32) int32)(m, 8572130, 10, 1)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+452)) = 22995568
	*(*int32)(unsafe.Add(a, uint32(i)+372)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = rN
	m.StepsLeft = b - 1
	bz = Fn9707(m, y, I, 0)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+256)) = 5084
	*(*int32)(unsafe.Add(a, uint32(bz)+252)) = 5083
	rQ = *(*int32)(unsafe.Add(a, _consts[102]))
	base.MemoryFill(m, y, int32(0), int32(332))
	rR = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	rS = m.T0[rR].(func(*base.Module, int32, int32, int32) int32)(m, 8572119, 10, 1)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+452)) = 22995632
	*(*int32)(unsafe.Add(a, uint32(i)+372)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = rS
	m.StepsLeft = b - 1
	bA = Fn9707(m, y, rQ, 0)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+256)) = 5084
	*(*int32)(unsafe.Add(a, uint32(bA)+252)) = 5083
	rV = *(*int32)(unsafe.Add(a, _consts[23]))
	rW = *(*int32)(unsafe.Add(a, _consts[46]))
	base.MemoryFill(m, y, int32(0), int32(332))
	rX = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	rY = m.T0[rX].(func(*base.Module, int32, int32, int32) int32)(m, 8683718, 16, 1)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+452)) = 22995696
	*(*int32)(unsafe.Add(a, uint32(i)+372)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(i)+136)) = rY
	eJ = 0
	m.StepsLeft = b - 1
	z = Fn9707(m, y, eJ, eJ)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = rW
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = rV
	m.StepsLeft = b - 1
	Fn9709(m, z, 2, i+32)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = 3
	r2 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aS = m.T0[r2].(func(*base.Module, int32, int32, int32) int32)(m, 8897431, 9, 1)
	a = m.M
	b = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	gs = 68719476736
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = gs
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = gs
	m.StepsLeft = b - 1
	r4 = Fn9732(m, z, aS, i+112, 1, 0, i+24)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+4)))
	if r6&64 != 0 {
		goto aa
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	eK = r7 - 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eK
	if eK != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn26300(m, aS)
	a = m.M
	b = m.StepsLeft
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = 4
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = 2
	r8 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aT = m.T0[r8].(func(*base.Module, int32, int32, int32) int32)(m, 8839513, 13, 1)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	gt = 68719476736
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = gt
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = gt
	m.StepsLeft = b - 1
	sa = Fn9732(m, z, aT, i+88, 1, 0, i+16)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	if sc&64 != 0 {
		goto ab
	}
	sd = *(*int32)(unsafe.Add(a, uint32(aT)))
	eL = sd - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL
	if eL != 0 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn26300(m, aT)
	a = m.M
	b = m.StepsLeft
ab:
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = 4
	eM = 1
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = eM
	se = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	aU = m.T0[se].(func(*base.Module, int32, int32, int32) int32)(m, 8926959, 9, eM)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	gu = 68719476736
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gu
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = gu
	m.StepsLeft = b - 1
	sg = Fn9732(m, z, aU, i - -64, 1, 0, i+8)
	a = m.M
	b = m.StepsLeft
	sh = m.ExcPending
	if sh != 0 {
		goto a
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if si&64 != 0 {
		goto ac
	}
	sj = *(*int32)(unsafe.Add(a, uint32(aU)))
	eN = sj - 1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eN
	if eN != 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn26300(m, aU)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, _consts[110])) = z
	*(*int32)(unsafe.Add(a, uint32(z)+252)) = 5083
	*(*int32)(unsafe.Add(a, uint32(z)+256)) = 5089
	eO = 75573512
	*(*int32)(unsafe.Add(a, uint32(z)+240)) = eO
	base.MemoryCopy(m, eO, int32(24074648), int32(104))
	*(*int32)(unsafe.Add(a, _consts[111])) = 5090
	*(*int32)(unsafe.Add(a, _consts[112])) = 5086
	*(*int32)(unsafe.Add(a, _consts[113])) = 5087
	*(*int32)(unsafe.Add(a, _consts[114])) = 16
	*(*int32)(unsafe.Add(a, _consts[115])) = 5088
	m.G0 = i + 464
	sk = m.G0
	o = sk - 352
	m.G0 = o
	sl = *(*int32)(unsafe.Add(a, _consts[59]))
	sm = *(*int32)(unsafe.Add(a, _consts[45]))
	sn = *(*int32)(unsafe.Add(a, _consts[46]))
	so = *(*int32)(unsafe.Add(a, _consts[116]))
	eP = o + 20
	base.MemoryFill(m, eP, int32(0), int32(332))
	sp = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	sq = m.T0[sp].(func(*base.Module, int32, int32, int32) int32)(m, 8410468, 13, 1)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+340)) = 22993872
	*(*int32)(unsafe.Add(a, uint32(o)+260)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = sq
	eQ = 0
	m.StepsLeft = b - 1
	J = Fn9707(m, eP, eQ, eQ)
	a = m.M
	b = m.StepsLeft
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = so
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = sn
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = sm
	*(*int32)(unsafe.Add(a, uint32(o))) = sl
	m.StepsLeft = b - 1
	Fn9709(m, J, 4, o)
	a = m.M
	b = m.StepsLeft
	st = m.ExcPending
	if st != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	su = Fn11433(m, J+44, 8568098, 8)
	a = m.M
	b = m.StepsLeft
	eR = *(*int32)(unsafe.Add(a, uint32(su)))
	sv = *(*int32)(unsafe.Add(a, _consts[78]))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+336))
	eS = 2
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	eT = 0
	m.StepsLeft = b - 1
	K = Fn9819(m, eR+32, sw, eS, base.B2i32(sx != eS), eT, eT)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	eU = *(*int32)(unsafe.Add(a, _consts[78]))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+372))
	*(*int32)(unsafe.Add(a, uint32(K)+40)) = eV
	sz = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	if sz&64 != 0 {
		goto aL
	}
	eW = 262
aM:
	*(*int32)(unsafe.Add(a, uint32(K)+48)) = eW
	sA = *(*int32)(unsafe.Add(a, uint32(eU)+340))
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = sA
	m.StepsLeft = b - 1
	aV = Fn9524(m, 120)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = 416611827712
	*(*int64)(unsafe.Add(a, uint32(aV))) = 644245094401
	eX = 16
	base.MemoryCopy(m, aV+eX, int32(9026391), int32(97))
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(aV)+113)) = uint8(eY)
	*(*int32)(unsafe.Add(a, uint32(K)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = aV
	sC = *(*int32)(unsafe.Add(a, _consts[78]))
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+112))
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = sD
	*(*int32)(unsafe.Add(a, _consts[117])) = J
	*(*int32)(unsafe.Add(a, uint32(J)+252)) = 5049
	*(*int32)(unsafe.Add(a, uint32(J)+256)) = 5050
	eZ = 75573288
	*(*int32)(unsafe.Add(a, uint32(J)+240)) = eZ
	base.MemoryCopy(m, eZ, int32(24074648), int32(100))
	*(*int32)(unsafe.Add(a, _consts[118])) = 5051
	*(*int32)(unsafe.Add(a, _consts[119])) = 5052
	*(*int32)(unsafe.Add(a, _consts[120])) = 5053
	*(*int32)(unsafe.Add(a, _consts[121])) = 5054
	*(*int32)(unsafe.Add(a, _consts[122])) = eX
	*(*int32)(unsafe.Add(a, _consts[123])) = 5055
	*(*int32)(unsafe.Add(a, _consts[124])) = 5056
	*(*int32)(unsafe.Add(a, _consts[125])) = 5057
	*(*int32)(unsafe.Add(a, _consts[126])) = 5058
	*(*int32)(unsafe.Add(a, _consts[127])) = 5059
	m.G0 = o + 352
	sE = m.G0
	f = sE - 496
	m.G0 = f
	A = f + 164
	base.MemoryFill(m, A, eY, int32(332))
	sF = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	sG = m.T0[sF].(func(*base.Module, int32, int32, int32) int32)(m, 8548229, 11, 1)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+484)) = 23002096
	*(*int32)(unsafe.Add(a, uint32(f)+404)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = sG
	m.StepsLeft = b - 1
	sI = Fn9711(m, A)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = sI
	base.MemoryFill(m, A, int32(0), int32(332))
	sK = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	sL = m.T0[sK].(func(*base.Module, int32, int32, int32) int32)(m, 8464653, 10, 1)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+484)) = 23002192
	*(*int32)(unsafe.Add(a, uint32(f)+404)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = sL
	m.StepsLeft = b - 1
	sN = Fn9711(m, A)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[129])) = sN
	sP = *(*int32)(unsafe.Add(a, _consts[46]))
	sQ = *(*int32)(unsafe.Add(a, _consts[43]))
	sR = *(*int32)(unsafe.Add(a, _consts[60]))
	sS = *(*int32)(unsafe.Add(a, _consts[45]))
	base.MemoryFill(m, A, int32(0), int32(332))
	sT = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	sU = m.T0[sT].(func(*base.Module, int32, int32, int32) int32)(m, 8731789, 16, 1)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+484)) = 23002368
	*(*int32)(unsafe.Add(a, uint32(f)+404)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = sU
	e0 = 0
	m.StepsLeft = b - 1
	aW = Fn9707(m, A, e0, e0)
	a = m.M
	b = m.StepsLeft
	sW = m.ExcPending
	if sW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = sS
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = sR
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = sQ
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = sP
	m.StepsLeft = b - 1
	Fn9709(m, aW, 4, f+48)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	bB = aW + 44
	m.StepsLeft = b - 1
	sY = Fn11433(m, bB, 8654976, 6)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(sY)))
	sZ = *(*int32)(unsafe.Add(a, _consts[78]))
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+336))
	e2 = 2
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	e3 = 0
	m.StepsLeft = b - 1
	L = Fn9819(m, e1+32, s0, e2, base.B2i32(s1 != e2), e3, e3)
	a = m.M
	b = m.StepsLeft
	s2 = m.ExcPending
	if s2 != 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[78]))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+376))
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = e5
	s3 = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if s3&64 != 0 {
		goto aN
	}
	e6 = 262
aO:
	*(*int32)(unsafe.Add(a, uint32(L)+48)) = e6
	s4 = *(*int32)(unsafe.Add(a, uint32(e4)+340))
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = s4
	m.StepsLeft = b - 1
	aX = Fn9524(m, 72)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 206158430208
	*(*int64)(unsafe.Add(a, uint32(aX))) = 644245094401
	base.MemoryCopy(m, aX+16, int32(8810385), int32(48))
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(aX)+64)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(L)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = aX
	s6 = 75663128
	s7 = *(*int32)(unsafe.Add(a, _consts[78]))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+112))
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = s8
	m.StepsLeft = b - 1
	s9 = Fn11433(m, bB, 8654990, 6)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(s9)))
	ta = *(*int32)(unsafe.Add(a, _consts[78]))
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+336))
	e8 = 2
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	m.StepsLeft = b - 1
	N = Fn9819(m, e7+32, tb, e8, base.B2i32(tc != e8), bC, bC)
	a = m.M
	b = m.StepsLeft
	td = m.ExcPending
	if td != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[78]))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+376))
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = fa
	te = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if te&64 != 0 {
		goto aP
	}
	fb = 262
aQ:
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = fb
	tf = *(*int32)(unsafe.Add(a, uint32(e9)+340))
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = tf
	m.StepsLeft = b - 1
	aY = Fn9524(m, 72)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 214748364800
	*(*int64)(unsafe.Add(a, uint32(aY))) = 644245094401
	base.MemoryCopy(m, aY+16, int32(8810334), int32(50))
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+66)) = uint8(bD)
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = aY
	th = 75663128
	ti = *(*int32)(unsafe.Add(a, _consts[78]))
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+112))
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = tj
	m.StepsLeft = b - 1
	tk = Fn11433(m, bB, 8496760, 8)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(tk)))
	tl = *(*int32)(unsafe.Add(a, _consts[78]))
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+336))
	fd = 2
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	m.StepsLeft = b - 1
	O = Fn9819(m, fc+32, tm, fd, base.B2i32(tn != fd), bD, bD)
	a = m.M
	b = m.StepsLeft
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, _consts[78]))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+376))
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = ff
	tp = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	if tp&64 != 0 {
		goto aR
	}
	fg = 262
aS:
	*(*int32)(unsafe.Add(a, uint32(O)+48)) = fg
	tq = *(*int32)(unsafe.Add(a, uint32(fe)+340))
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = tq
	m.StepsLeft = b - 1
	aZ = Fn9524(m, 72)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 219043332096
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 644245094401
	fh = 16
	base.MemoryCopy(m, aZ+fh, int32(8810606), int32(51))
	fi = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ)+67)) = uint8(fi)
	*(*int32)(unsafe.Add(a, uint32(O)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(O)+64)) = aZ
	ts = *(*int32)(unsafe.Add(a, _consts[78]))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+112))
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = tt
	*(*int32)(unsafe.Add(a, _consts[130])) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+252)) = 5251
	bE = 75573920
	*(*int32)(unsafe.Add(a, uint32(aW)+240)) = bE
	fj = 104
	base.MemoryCopy(m, bE, int32(24074648), fj)
	*(*int32)(unsafe.Add(a, _consts[131])) = 5252
	*(*int32)(unsafe.Add(a, _consts[132])) = 64
	*(*int32)(unsafe.Add(a, _consts[133])) = 5253
	*(*int32)(unsafe.Add(a, _consts[134])) = 5254
	*(*int32)(unsafe.Add(a, _consts[135])) = 5255
	*(*int32)(unsafe.Add(a, _consts[136])) = 5256
	*(*int32)(unsafe.Add(a, _consts[137])) = 5257
	*(*int32)(unsafe.Add(a, _consts[138])) = 5258
	*(*int32)(unsafe.Add(a, _consts[139])) = 5259
	base.MemoryCopy(m, int32(75574024), bE, fj)
	*(*int32)(unsafe.Add(a, _consts[140])) = 5260
	tu = *(*int32)(unsafe.Add(a, _consts[23]))
	base.MemoryFill(m, A, fi, int32(332))
	tv = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	tw = m.T0[tv].(func(*base.Module, int32, int32, int32) int32)(m, 8539686, fh, 1)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+484)) = 23003776
	*(*int32)(unsafe.Add(a, uint32(f)+404)) = 24074648
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = tw
	fk = 0
	m.StepsLeft = b - 1
	B = Fn9707(m, A, fk, fk)
	a = m.M
	b = m.StepsLeft
	ty = m.ExcPending
	if ty != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = tu
	m.StepsLeft = b - 1
	Fn9709(m, B, 1, f+32)
	a = m.M
	b = m.StepsLeft
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 0
	tA = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	a0 = m.T0[tA].(func(*base.Module, int32, int32, int32) int32)(m, 8840290, 12, 1)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	gv = 68719476736
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gv
	*(*int64)(unsafe.Add(a, uint32(f)+136)) = gv
	m.StepsLeft = b - 1
	tC = Fn9732(m, B, a0, f+144, 1, 0, f+24)
	a = m.M
	b = m.StepsLeft
	tD = m.ExcPending
	if tD != 0 {
		goto a
	}
	tE = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+4)))
	if tE&64 != 0 {
		goto ad
	}
	tF = *(*int32)(unsafe.Add(a, uint32(a0)))
	fl = tF - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fl
	if fl != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn26300(m, a0)
	a = m.M
	b = m.StepsLeft
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = 4
	fm = 1
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = fm
	tG = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	a1 = m.T0[tG].(func(*base.Module, int32, int32, int32) int32)(m, 8892048, 12, fm)
	a = m.M
	b = m.StepsLeft
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	gw = 68719476736
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gw
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = gw
	m.StepsLeft = b - 1
	tI = Fn9732(m, B, a1, f+120, 1, 0, f+16)
	a = m.M
	b = m.StepsLeft
	tJ = m.ExcPending
	if tJ != 0 {
		goto a
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if tK&64 != 0 {
		goto ae
	}
	tL = *(*int32)(unsafe.Add(a, uint32(a1)))
	fn = tL - 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fn
	if fn != 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn26300(m, a1)
	a = m.M
	b = m.StepsLeft
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = 0
	tM = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	a2 = m.T0[tM].(func(*base.Module, int32, int32, int32) int32)(m, 8922647, 16, 1)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	gx = 68719476736
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gx
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = gx
	m.StepsLeft = b - 1
	tO = Fn9732(m, B, a2, f+96, 1, 0, f+8)
	a = m.M
	b = m.StepsLeft
	tP = m.ExcPending
	if tP != 0 {
		goto a
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+4)))
	if tQ&64 != 0 {
		goto af
	}
	tR = *(*int32)(unsafe.Add(a, uint32(a2)))
	fo = tR - 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fo
	if fo != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn26300(m, a2)
	a = m.M
	b = m.StepsLeft
af:
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 2
	tS = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	a3 = m.T0[tS].(func(*base.Module, int32, int32, int32) int32)(m, 8921998, 14, 1)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	gy = 68719476736
	*(*int64)(unsafe.Add(a, uint32(f))) = gy
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = gy
	m.StepsLeft = b - 1
	tU = Fn9732(m, B, a3, f+72, 1, 0, f)
	a = m.M
	b = m.StepsLeft
	tV = m.ExcPending
	if tV != 0 {
		goto a
	}
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	if tW&64 != 0 {
		goto ag
	}
	tX = *(*int32)(unsafe.Add(a, uint32(a3)))
	fp = tX - 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fp
	if fp != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn26300(m, a3)
	a = m.M
	b = m.StepsLeft
ag:
	*(*int32)(unsafe.Add(a, _consts[141])) = B
	*(*int32)(unsafe.Add(a, uint32(B)+252)) = 5251
	*(*int32)(unsafe.Add(a, uint32(B)+240)) = 75574024
	m.G0 = f + 496
	tY = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	tZ = Fn11433(m, tY, 8509287, 11)
	a = m.M
	b = m.StepsLeft
	fq = *(*int32)(unsafe.Add(a, uint32(tZ)))
	t0 = *(*int32)(unsafe.Add(a, _consts[78]))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)+336))
	fr = 2
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	fs = 0
	m.StepsLeft = b - 1
	P = Fn9819(m, fq+32, t1, fr, base.B2i32(t2 != fr), fs, fs)
	a = m.M
	b = m.StepsLeft
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a4 = Fn9524(m, 72)
	a = m.M
	b = m.StepsLeft
	t4 = m.ExcPending
	if t4 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 206158430208
	*(*int64)(unsafe.Add(a, uint32(a4))) = 644245094401
	base.MemoryCopy(m, a4+16, int32(8811015), int32(48))
	t5 = 0
	*(*uint8)(unsafe.Add(a, uint32(a4)+64)) = uint8(t5)
	ft = 262
	*(*int32)(unsafe.Add(a, uint32(P)+48)) = ft
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = a4
	bF = *(*int32)(unsafe.Add(a, _consts[78]))
	t6 = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = t6
	fu = *(*int32)(unsafe.Add(a, uint32(bF)+380))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = fu
	t7 = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if t7&64 != 0 {
		goto aT
	}
	fv = ft
aU:
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = fv
	t8 = *(*int32)(unsafe.Add(a, uint32(bF)+340))
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = t8
	t9 = *(*int32)(unsafe.Add(a, _consts[142]))
	m.StepsLeft = b - 1
	ua = Fn11433(m, t9, 8650981, 15)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(ua)))
	ub = *(*int32)(unsafe.Add(a, _consts[78]))
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+336))
	fx = 2
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	fy = 0
	m.StepsLeft = b - 1
	Q = Fn9819(m, fw+32, uc, fx, base.B2i32(ud != fx), fy, fy)
	a = m.M
	b = m.StepsLeft
	ue = m.ExcPending
	if ue != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a5 = Fn9524(m, 56)
	a = m.M
	b = m.StepsLeft
	uf = m.ExcPending
	if uf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 163208757248
	*(*int64)(unsafe.Add(a, uint32(a5))) = 644245094401
	base.MemoryCopy(m, a5+16, int32(8812405), int32(38))
	ug = 0
	*(*uint8)(unsafe.Add(a, uint32(a5)+54)) = uint8(ug)
	fz = 262
	*(*int32)(unsafe.Add(a, uint32(Q)+48)) = fz
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = a5
	bG = *(*int32)(unsafe.Add(a, _consts[78]))
	uh = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = uh
	fA = *(*int32)(unsafe.Add(a, uint32(bG)+380))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = fA
	ui = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	if ui&64 != 0 {
		goto aV
	}
	fB = fz
aW:
	*(*int32)(unsafe.Add(a, uint32(Q)+72)) = fB
	uj = *(*int32)(unsafe.Add(a, uint32(bG)+340))
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = uj
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
ah:
	c0 = 6
	goto ai
aj:
	c5 = 6
	goto ak
al:
	da = 6
	goto am
an:
	df = 6
	goto ao
ap:
	dk = 6
	goto aq
ar:
	dp = 6
	goto as
at:
	du = 6
	goto au
av:
	dz = 6
	goto aw
ax:
	dE = 6
	goto ay
az:
	dJ = 6
	goto aA
aB:
	dR = 6
	goto aC
aD:
	eh = 6
	goto aE
aF:
	em = 6
	goto aG
aH:
	er = 6
	goto aI
aJ:
	ew = 6
	goto aK
aL:
	eW = 6
	goto aM
aN:
	e6 = 6
	goto aO
aP:
	fb = 6
	goto aQ
aR:
	fg = 6
	goto aS
aT:
	fv = 6
	goto aU
aV:
	fB = 6
	goto aW
}
func Fn13896(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var oS, Fx, bl, bG, Fy, Fz, aV, FA, hB, oT, oU, FB, oV, oW, FC, FD int32
	var oX, oY, f, av, l, aw, e, r, d, s, c, ax, G, p, g, t int32
	var h, u, j, ag, k, ah, n, Q, o, ai, i, ay, F, az, aj, aA int32
	var aJ, aB, P, aC, A, aD, q, aE, ak, aF, aK, aG, ap, aH, aL, aI int32
	var FE, FF, FG, FH, hC, oZ, o0, o1, FI, hD, o2, o3, o4, FJ, hE, hF int32
	var o5, o6, o7, FK, hG, hH, hI, o8, o9, pa, FL, hJ, pb, FM, d2, cm int32
	var cn, bm, pc, FN, fr, pd, FO, FP, pe, pf, pg, FQ, ph, FR, FS, pi int32
	var hK, hL, pj, FT, pk, pl, hM, pm, FU, fs, d3, d4, bn, FV, FW, pn int32
	var FX, po, FY, FZ, F0, pp, bH, bo, cX, hN, pq, pr, ps, F1, hO, pt int32
	var pu, pv, pw, F2, hP, px, py, pz, pA, F3, hQ, pB, pC, F4, d5, d6 int32
	var cY, pD, F5, F6, F7, F8, pE, d7, cZ, ft, hR, pF, pG, pH, F9, hS int32
	var pI, pJ, Ga, fu, fv, d8, hT, Gb, Gc, Gd, Ge, fw, pK, hU, hV, d9 int32
	var c0, hW, fx, pL, pM, pN, Gf, hX, pO, pP, Gg, hY, hZ, h0, ea, pQ int32
	var pR, Gh, Gi, Gj, pS, pT, pU, pV, Gk, h1, pW, pX, pY, pZ, Gl, h2 int32
	var p0, p1, Gm, eb, ec, c1, p2, p3, p4, h3, h4, fy, h5, Gn, Go, p5 int32
	var h6, h7, h8, h9, b2, c2, ed, ee, Gp, p6, Gq, ia, ib, ic, ef, id int32
	var p7, ie, p8, Gr, ig, c3, ih, p9, qa, qb, Gs, ii, ij, qc, qd, qe int32
	var Gt, ik, il, qf, qg, qh, Gu, im, qi, Gv, co, cp, cq, eg, qj, Gw int32
	var fz, qk, ql, qm, qn, fA, eh, c4, fB, in, io, bI, Gx, Gy, qo, qp int32
	var Gz, ip, fC, fD, c5, qq, qr, qs, qt, qu, qv, qw, GA, qx, iq, qy int32
	var qz, qA, ir, qB, qC, is, it, c6, ei, qD, fE, fF, qE, GB, qF, iu int32
	var iv, iw, qG, ix, GC, GD, qH, qI, qJ, GE, qK, qL, iy, iz, qM, qN int32
	var qO, GF, iA, iB, qP, qQ, qR, GG, iC, iD, qS, qT, qU, GH, iE, qV int32
	var GI, ej, c7, b3, c8, aW, GJ, GK, qW, cr, iF, GL, GM, c9, da, GN int32
	var iG, iH, qX, qY, qZ, iI, q0, q1, q2, q3, q4, iJ, aM, GO, q5, GP int32
	var q6, GQ, q7, GR, q8, GS, q9, GT, ra, GU, rb, GV, rc, GW, rd, GX int32
	var re, GY, rf, GZ, rg, G1, rh, G2, ri, G3, rj, G4, iK, rk, rl, rm int32
	var fG, fH, rn, iL, db, ro, rp, rq, rr, aq, rs, rt, ru, G5, rv, G6 int32
	var rw, G7, rx, G8, ry, G9, rz, Ha, rA, Hb, rB, Hc, rC, Hd, rD, He int32
	var rE, Hf, rF, Hg, rG, Hh, rH, Hi, rI, Hj, rJ, rK, Hk, fI, iM, rL int32
	var rM, fJ, iN, ek, iO, iP, rN, rO, rP, iQ, rQ, rR, rS, iR, rT, rU int32
	var Hl, iS, rV, rW, rX, rY, iT, iU, rZ, dc, r0, r1, Hm, r2, Hn, r3 int32
	var Ho, r4, Hp, iV, r5, r6, r7, el, iW, r8, Hq, r9, sa, iX, sb, sc int32
	var sd, iY, se, sf, Hr, iZ, sg, sh, si, sj, i0, i1, sk, dd, sl, sm int32
	var Hs, sn, Ht, so, Hu, sp, Hv, i2, sq, sr, ss, i3, i4, st, Hw, Hx int32
	var su, sv, sw, i5, i6, sx, sy, sz, Hy, sA, Hz, sB, HA, sC, sD, sE int32
	var sF, sG, sH, sI, sJ, i7, i8, cs, i9, ja, sK, sL, jb, sM, HB, sN int32
	var HC, jc, jd, sO, de, HD, fK, fL, HE, sP, HF, HG, sQ, je, df, v int32
	var dg, sR, fM, HH, b4, sS, HI, HJ, HK, sT, HL, HM, sU, HN, sV, HO int32
	var HP, HQ, sW, HR, HS, jf, jg, sX, HT, jh, sY, HU, HV, sZ, s0, s1 int32
	var aX, HW, HX, HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7, H8, H9, ji int32
	var jj, s2, s3, s4, jk, ar, aY, jl, jm, jn, Ia, s5, fN, s6, em, s7 int32
	var jo, bJ, s8, aO, fO, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj int32
	var tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz int32
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, Ib, fP int32
	var fQ, tO, jp, tP, tQ, Ic, tR, fR, tS, tT, Id, Ie, fS, tU, jq, tV int32
	var tW, If, bc, dh, fT, fU, fV, fW, tX, tY, Ig, jr, tZ, t0, en, t1 int32
	var t2, js, fX, t3, jt, ct, eo, fY, t4, fZ, t5, Ih, Ii, ju, jv, jw int32
	var jx, jy, t6, ep, t7, t8, di, jz, t9, Ij, ua, cu, f0, ub, Ik, Il int32
	var bK, jA, eq, uc, ud, jB, ue, jC, Im, uf, ug, uh, jD, ui, jE, jF int32
	var uj, jG, jH, uk, In, jI, Io, Ip, Iq, ul, al, Ir, um, jJ, jK, jL int32
	var jM, jN, dj, bL, Is, jO, un, It, uo, jP, er, f1, es, f2, bM, up int32
	var uq, jQ, jR, jS, jT, Iu, ur, us, ut, jU, jV, uu, uv, b5, b6, b7 int32
	var bk, bd, uw, jW, ux, uy, uz, f3, jX, jY, f4, uA, uB, Iv, uC, uD int32
	var jZ, j0, j1, uE, uF, uG, j2, Iw, uH, uI, Ix, uJ, f5, j3, j4, f6 int32
	var uK, uL, Iy, uM, uN, j5, uO, uP, uQ, uR, j6, uS, uT, f7, j7, j8 int32
	var f8, uU, uV, Iz, uW, uX, j9, uY, uZ, u0, u1, u2, u3, u4, u5, u6 int32
	var u7, u8, ka, kb, kc, kd, dk, dl, ke, kf, u9, va, vb, f9, dm, vc int32
	var vd, ve, vf, vg, kg, kh, ki, kj, kk, kl, dn, do, dp, dq, IA, IB int32
	var vh, dr, w, vi, ds, vj, ga, IC, b8, vk, ID, IE, IF, vl, IG, IH int32
	var vm, II, vn, IJ, IK, IL, vo, IM, IN, km, vp, kn, vq, IO, ko, vr int32
	var IP, IQ, vs, vt, vu, IR, aZ, a0, IS, IT, IU, IV, IW, IX, IY, IZ int32
	var I0, I1, I2, I3, I4, I5, kp, kq, vv, vw, vx, kr, aP, as, a1, ks int32
	var kt, ku, I6, vy, gb, vz, et, vA, kv, bN, vB, aQ, gc, vC, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, vT, vU int32
	var vV, vW, vX, vY, vZ, v0, v1, v2, v3, gd, v4, v5, v6, v7, v8, v9 int32
	var wa, wb, wc, wd, we, wf, I7, ge, gf, wg, kw, wh, wi, I8, wj, gg int32
	var wk, wl, I9, Ja, kx, ky, wm, kz, wn, wo, Jb, be, dt, gh, gi, gj int32
	var gk, wp, wq, Jc, kA, wr, ws, eu, wt, wu, kB, gl, wv, kC, cv, ev int32
	var gm, ww, gn, wx, Jd, Je, kD, kE, kF, kG, kH, wy, ew, wz, wA, du int32
	var kI, wB, Jf, wC, cw, gp, wD, Jg, Jh, bO, kJ, ex, wE, wF, kK, wG int32
	var kL, Ji, wH, wI, wJ, kM, wK, kN, kO, wL, kP, kQ, wM, Jj, kR, Jk int32
	var Jl, Jm, wN, am, Jn, Jo, Jp, ey, b9, wO, dv, x, wP, dw, wQ, gq int32
	var Jq, ca, wR, Jr, Js, Jt, wS, Ju, Jv, wT, Jw, wU, Jx, Jy, Jz, wV int32
	var JA, JB, kS, wW, kT, wX, JC, kU, wY, JD, JE, wZ, w0, w1, JF, a2 int32
	var a3, JG, JH, JI, JJ, JK, JL, JM, JN, JO, JP, JQ, JR, JS, JT, kV int32
	var kW, w2, w3, w4, kX, aR, at, a4, kY, kZ, k0, JU, w5, gr, w6, ez int32
	var w7, k1, bP, w8, aS, gs, w9, xa, xb, xc, xd, xe, xf, xg, xh, xi int32
	var xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy int32
	var xz, xA, gt, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, JV int32
	var gu, gv, xN, k2, xO, xP, JW, xQ, gw, xR, xS, JX, JY, k3, k4, xT int32
	var k5, xU, xV, JZ, bf, dx, gx, gy, gz, gA, xW, xX, J0, k6, xY, xZ int32
	var eA, x0, x1, k7, gB, x2, k8, cx, eB, gC, x3, gD, x4, J1, J2, k9 int32
	var la, lb, lc, ld, x5, eC, x6, x7, dy, le, x8, J3, x9, cy, gE, ya int32
	var J4, J5, bQ, lf, eD, yb, yc, lg, yd, lh, J6, ye, yf, yg, li, yh int32
	var lj, lk, yi, ll, lm, yj, J7, ln, J8, J9, Ka, yk, an, Kb, yl, ym int32
	var yn, yo, yp, R, bR, cz, eE, S, cA, eF, bS, cb, bT, a5, bU, cB int32
	var cC, cD, cE, cF, bV, cG, cH, cI, cJ, a6, bg, yq, gF, lo, gG, yr int32
	var ys, Kc, yt, gH, Kd, Ke, cK, yu, yv, yw, yx, Kf, Kg, Kh, T, eG int32
	var dz, lp, Ki, Kj, cc, lq, yy, yz, yA, eH, bp, bW, dA, Kk, yB, eI int32
	var Kl, yC, lr, yD, yE, eJ, dB, bh, ls, Km, Kn, lt, cL, yF, gI, yG int32
	var yH, yI, lu, lv, yJ, lw, gJ, Ko, yK, yL, gK, yM, yN, yO, lx, Kp int32
	var yP, yQ, yR, yS, yT, yU, dC, ly, eK, eL, Kq, yV, lz, Kr, lA, gL int32
	var bX, yW, eM, cM, cN, eN, yX, aT, Ks, lB, lC, lD, lE, yY, yZ, y0 int32
	var y1, gM, y2, gN, Kt, eO, y3, y4, lF, bq, br, y5, Ku, y6, Kv, y7 int32
	var Kw, y8, Kx, y9, Ky, za, Kz, zb, KA, zc, KB, lG, zd, ze, zf, eP int32
	var zg, zh, gO, KC, eQ, zi, lH, zj, bs, bt, zk, KD, zl, KE, zm, KF int32
	var zn, KG, zo, KH, zp, KI, zq, KJ, zr, KK, lI, zs, zt, gP, lJ, lK int32
	var lL, zu, KL, lM, zv, zw, zx, zy, lN, zz, bu, bv, zA, KM, zB, KN int32
	var zC, KO, zD, KP, zE, KQ, zF, KR, zG, KS, zH, KT, lO, zI, zJ, lP int32
	var gQ, zK, gR, KU, eR, zL, zM, lQ, bw, bx, zN, KV, zO, KW, zP, KX int32
	var zQ, KY, zR, KZ, zS, K0, zT, K1, zU, K2, lR, zV, zW, eS, cd, ce int32
	var by, gS, zX, zY, zZ, z0, eT, eU, z1, K3, lS, K4, z2, K5, z3, z4 int32
	var z5, z6, lT, lU, lV, a7, a8, z7, K6, z8, K7, lW, K8, z9, K9, Aa int32
	var La, Ab, Lb, Ac, Lc, Ad, Ld, Ae, Le, Af, Lf, Ag, Lg, Ah, Lh, lX int32
	var Ai, Aj, lY, gT, cO, gU, Li, Ak, Al, gV, Am, lZ, l2, Lj, An, Lk int32
	var l3, Ll, Ao, eV, Ap, gW, Aq, Lm, Ar, Ln, Lo, bz, bY, bZ, bA, gX int32
	var l4, gY, l5, As, At, Au, Av, Aw, Ax, Ay, Az, AA, Lp, Lq, l6, AB int32
	var Lr, AC, AD, AE, l7, l8, l9, ma, Ls, AF, AG, AH, mb, mc, AI, AJ int32
	var eW, dD, eX, dE, md, bB, AK, me, AL, AM, AN, AO, AP, AQ, mf, mg int32
	var mh, mi, Lt, AR, AS, AT, mj, mk, AU, AV, AW, AX, AY, AZ, A0, ml int32
	var Lu, Lv, A1, eY, eZ, A2, A3, A4, A5, gZ, g0, g1, g2, A6, A7, Lw int32
	var A8, mm, mn, dF, e0, bC, dG, g3, cf, mo, mp, mq, mr, ms, A9, Ba int32
	var Bb, Bc, Bd, mt, Be, Bf, Bg, Bh, Lx, mu, mv, mw, mx, Bi, Bj, Ly int32
	var Bk, Bl, my, Bm, Bn, Bo, mz, Lz, LA, Bp, Bq, Br, Bs, Bt, Bu, Bv int32
	var dH, e1, e2, g4, aU, e3, g5, e4, e5, e6, e7, e8, mA, mB, mC, mD int32
	var mE, e9, mF, mG, mH, mI, mJ, Bw, LB, Bx, By, Bz, mK, mL, mM, mN int32
	var LC, BA, BB, BC, mO, mP, BD, BE, fa, dI, fb, dJ, mQ, bD, BF, mR int32
	var LD, BG, BH, BI, BJ, BK, BL, mS, mT, mU, mV, LE, BM, BN, BO, mW int32
	var mX, BP, BQ, BR, BS, BT, BU, BV, mY, LF, LG, LH, mZ, m0, BW, m1 int32
	var BX, g6, BY, BZ, B0, B1, LI, B2, m2, m3, dK, fc, cg, dL, g7, ch int32
	var m4, m5, m6, m7, m8, B3, B4, B5, B6, B7, m9, B8, B9, Ca, Cb, na int32
	var nb, nc, nd, Cc, Cd, LJ, Ce, Cf, ne, Cg, Ch, Ci, nf, LK, LL, Cj int32
	var Ck, Cl, Cm, Cn, dM, fd, fe, ff, ao, fg, fh, cP, dN, fi, dO, fj int32
	var g8, g9, ha, hb, hc, fk, hd, he, hf, hg, Co, Cp, Cq, Cr, Cs, Ct int32
	var Cu, Cv, Cw, Cx, Cy, Cz, ng, CA, fl, LM, LN, LO, nh, LP, LQ, CB int32
	var LR, ni, CC, nj, CD, CE, nk, CF, nl, cQ, CG, CH, nm, nn, LS, no int32
	var CI, CJ, CK, CL, CM, np, bE, CN, bF, LT, CO, LU, CP, LV, CQ, LW int32
	var CR, LX, CS, LY, CT, LZ, CU, L0, nq, CV, CW, nr, CX, L2, CY, ns int32
	var nt, nu, nv, hh, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, nK, nL, nM, L3, L4, nN, nO, nP, CZ, C0, C1, C2, C3, C4 int32
	var C5, C6, C7, nQ, dP, dQ, nR, hi, hj, ci, hk, C8, nS, L5, hl, nT int32
	var L6, hm, L7, L8, Ma, Mb, C9, nU, Da, nV, Db, Dc, hn, cj, cR, ho int32
	var Mc, nW, nX, nY, Dd, nZ, Md, cS, De, Me, Mf, Mg, Mh, Df, n0, n1 int32
	var hp, ck, cT, hq, Mi, n2, n3, n4, Dg, n5, Mj, cU, Dh, Mk, Ml, Mm int32
	var Mn, Di, n6, n7, b0, cl, dR, fm, Dj, n8, Dk, Dl, Dm, Mo, n9, Dn int32
	var Mp, oa, hr, hs, ht, Mq, Mr, Ms, Do, Dp, Dq, Dr, Ds, ob, Dt, oc int32
	var Du, Dv, a9, bb, od, b1, dS, cV, Mt, oe, Dw, Dx, Dy, Mu, of, og int32
	var Dz, DA, DB, Mv, oh, oi, DC, DD, DE, Mw, oj, DF, Mx, dT, fn, dU int32
	var dV, My, Mz, DG, ok, ol, om, on, DH, DI, DJ, DK, DL, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, y, H, D, L, N, z, E int32
	var O, B, I, C, J, K, MA, DM, MB, MC, MD, ME, fo, dW, MF, ba int32
	var MG, MH, MI, DN, MJ, cW, oo, MK, ML, dX, dY, MM, op, oq, DO, DP int32
	var DQ, or, DR, DS, DT, DU, DV, os, aN, MN, DW, MO, DX, MP, DY, MQ int32
	var DZ, MR, D0, MS, D1, MT, D2, MU, D3, MV, D4, MW, D5, MX, D6, MY int32
	var D7, MZ, D8, M0, D9, M1, Ea, M2, ot, Eb, Ec, Ed, hu, hv, Ee, ou int32
	var dZ, Ef, Eg, Eh, Ei, au, Ej, Ek, El, M3, Em, M4, En, M5, Eo, M6 int32
	var Ep, M7, Eq, M8, Er, M9, Es, Na, Et, Nb, Eu, Nc, Ev, Nd, Ew, Ne int32
	var Ex, Nf, Ey, Ng, Ez, Nh, EA, EB, Ni, hw, ov, EC, ED, hx, ow, fp int32
	var ox, oy, EE, EF, EG, oz, EH, EI, EJ, oA, EK, EL, Nj, oB, EM, EN int32
	var EO, EP, oC, oD, EQ, d0, ER, ES, Nk, ET, Nl, EU, Nm, EV, Nn, oE int32
	var EW, EX, EY, fq, oF, EZ, No, E0, E1, oG, E2, E3, E4, oH, E5, E6 int32
	var Np, oI, E7, E8, E9, Fa, oJ, oK, Fb, d1, Fc, Fd, Nq, Fe, Nr, Ff int32
	var Ns, Fg, Nt, oL, Fh, Fi, Fj, oM, oN, Fk, Nu, Nv, Fl, Fm, Fn, oO int32
	var oP, Nw, Nx, Fo, oQ, Fp, Fq, Fr, Fs, oR, Ft, Fu, Fv, Fw, bi, bj int32
	var hy, hz, hA int64
	oS = 0
	Fx = m.G0
	bl = Fx - 16
	m.G0 = bl
	bG = -2
	if l0 == oS {
		bi = bl
		bj = bG
		goto j
	}
	Fy = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Fy == 0 {
		bi = bl
		bj = bG
		goto j
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Fz == 0 {
		bi = bl
		bj = bG
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aV == 0 {
		bi = bl
		bj = bG
		goto j
	}
	FA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if FA != l0 {
		bi = bl
		bj = bG
		goto j
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if 31 < uint32(hB-16180) {
		bi = bl
		bj = bG
		goto j
	}
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if oT == 0 {
		bi = bl
		bj = bG
		goto j
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oU == 0 {
		goto a0
	}
a1:
	if hB == 16191 {
		goto a2
	}
	oW = hB
a3:
	FC = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	FD = *(*int32)(unsafe.Add(a, uint32(aV)+68))
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = l0
	aw = l1
	r = FC
	s = oU
	ax = aV
	p = oW
	t = oX
	u = FD
	ag = oY
	ah = oT
	Q = oS
	ai = oY
	ay = bl
	az = aV + 124
	aA = aV + 1340
	aB = bG
	aC = aV + 764
	aD = aV + 120
	aE = oX
	aF = aV + 96
	aG = l1 - 5
	aH = aV + 100
	aI = aV + 122
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch G - 16180 {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		nQ = e
		dP = d
		dQ = g
		nR = h
		goto K
	case 6:
		hn = e
		cj = d
		cR = g
		ho = h
		goto L
	case 7:
		hp = e
		ck = d
		cT = g
		hq = h
		goto M
	case 8:
		b0 = e
		cl = d
		dR = g
		fm = h
		goto N
	case 9:
		goto a9
	case 10:
		h3 = e
		h4 = d
		fy = g
		h5 = h
		goto O
	case 11:
		h6 = e
		h7 = d
		h8 = g
		h9 = h
		goto P
	case 12:
		b2 = e
		c2 = d
		ed = g
		ee = h
		goto Q
	case 13:
		goto ba
	case 14:
		qk = e
		ql = d
		qm = g
		qn = h
		goto R
	case 15:
		fA = e
		eh = d
		c4 = g
		fB = h
		goto S
	case 16:
		goto bb
	case 17:
		goto bc
	case 18:
		goto bd
	case 19:
		yl = e
		ym = d
		yn = g
		yo = h
		yp = n
		goto T
	case 20:
		R = f
		bR = l
		cz = e
		eE = d
		S = c
		cA = g
		eF = h
		bS = j
		cb = k
		bT = n
		a5 = o
		bU = i
		cB = F
		cC = aj
		cD = aJ
		cE = P
		cF = A
		bV = q
		cG = ak
		cH = aK
		cI = ap
		cJ = aL
		goto U
	case 21:
		goto be
	case 22:
		dH = f
		e1 = l
		e2 = e
		g4 = d
		aU = c
		e3 = g
		g5 = h
		e4 = j
		e5 = k
		e6 = n
		e7 = o
		e8 = i
		mA = F
		mB = aj
		mC = aJ
		mD = P
		mE = A
		e9 = q
		mF = ak
		mG = aK
		mH = ap
		mI = aL
		goto V
	case 23:
		goto bf
	case 24:
		dM = f
		fd = l
		fe = e
		ff = d
		ao = c
		fg = g
		fh = h
		cP = j
		dN = k
		fi = n
		dO = o
		fj = i
		g8 = F
		g9 = aj
		ha = aJ
		hb = P
		hc = A
		fk = q
		hd = ak
		he = aK
		hf = ap
		hg = aL
		goto W
	case 25:
		goto bg
	case 26:
		goto bh
	case 27:
		goto bi
	case 28:
		DH = e
		DI = d
		DJ = g
		DK = h
		DL = o
		goto X
	case 29:
		y = f
		H = l
		D = -3
		L = e
		N = d
		z = c
		E = g
		O = h
		B = j
		I = k
		C = o
		J = i
		K = q
		goto b
	case 30:
		Fw = i
		goto Y
	default:
		bi = i
		bj = aJ
	}
j:
	m.G0 = bi + 16
	m.StepsLeft = b
	return bj
a0:
	FB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if FB != 0 {
		bi = bl
		bj = bG
		goto j
	}
	goto a1
a2:
	oV = 16192
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = oV
	oW = oV
	goto a3
Y:
	bi = Fw
	bj = -4
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = O
	MA = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if MA != 0 {
		goto Z
	}
	if B == C {
		fo = E
		dW = B
		goto r
	}
	DM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if 16208 < uint32(DM) {
		fo = E
		dW = B
		goto r
	}
	if H != 4 {
		goto Z
	}
	if 16205 < uint32(DM) {
		fo = E
		dW = B
		goto r
	}
Z:
	m.StepsLeft = b - 1
	MB = Fn13897(m, y, I, C-B)
	a = m.M
	b = m.StepsLeft
	MC = m.ExcPending
	if MC != 0 {
		goto bj
	}
	if MB != 0 {
		goto bk
	}
	MD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ME = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fo = ME
	dW = MD
r:
	MF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = MF + (K - fo)
	ba = C - dW
	MG = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ba + MG
	MH = *(*int32)(unsafe.Add(a, uint32(z)+36))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = MH + ba
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	DN = 0
	if base.B2i32(MI&4 == DN)|base.B2i32(dW == C) == DN {
		goto bl
	}
bm:
	Nw = *(*int32)(unsafe.Add(a, uint32(z)+72))
	Nx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if Nx != 0 {
		goto bn
	}
	Fo = 0
bo:
	oQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if oQ == 16191 {
		goto bp
	}
	Fp = 0
bq:
	Fq = 256
	if oQ == 16194 {
		goto br
	}
	Fr = 0
bs:
	if oQ == 16199 {
		goto bt
	}
	Fs = Fr
bu:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = Nw + Fo + Fp + Fs
	if D != 0 {
		goto bv
	}
	oR = -5
bw:
	if dW == C {
		goto bx
	}
	Ft = D
by:
	if fo == K {
		goto bz
	}
	Fu = D
bA:
	if H == 4 {
		goto bB
	}
	Fv = Fu
bC:
	bi = J
	bj = Fv
	goto j
c:
	y = U
	H = V
	D = ac
	L = W
	N = X
	z = Y
	E = 0
	O = Z
	B = aa
	I = ab
	C = ad
	J = ae
	K = af
	goto b
X:
	y = f
	H = l
	D = 1
	L = DH
	N = DI
	z = c
	E = DJ
	O = DK
	B = j
	I = k
	C = DL
	J = i
	K = q
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16208
	DH = ok
	DI = ol
	DJ = om
	DK = on
	DL = cV
	goto X
bD:
	DG = 0
	ok = DG
	ol = dT
	om = dU
	on = DG
	goto s
aa:
	if od == 0 {
		ok = a9
		ol = bb
		om = b1
		on = dS
		goto s
	}
	Mt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Mt == 0 {
		ok = a9
		ol = bb
		om = b1
		on = dS
		goto s
	}
	if 31 < uint32(a9) {
		goto bE
	}
	if b1 == 0 {
		U = f
		V = l
		W = a9
		X = bb
		Y = c
		Z = dS
		aa = j
		ab = k
		ac = n
		ad = cV
		ae = i
		af = q
		goto c
	}
	oe = a9 + 8
	Dw = 1
	Dx = bb + Dw
	Dy = b1 - Dw
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	of = int32(int64(Mu<<(uint(a9)%32)) + int64(dS))
	if 23 < uint32(a9) {
		goto bF
	}
	if Dy == 0 {
		goto bG
	}
	og = a9 + 16
	Dz = 2
	DA = bb + Dz
	DB = b1 - Dz
	Mv = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	oh = int32(int64(Mv<<(uint(oe)%32)) + int64(of))
	if 15 < uint32(a9) {
		goto bH
	}
	if DB == 0 {
		goto bI
	}
	oi = a9 + 24
	DC = 3
	DD = bb + DC
	DE = b1 - DC
	Mw = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+2)))
	oj = int32(int64(Mw<<(uint(og)%32)) + int64(oh))
	if 7 < uint32(a9) {
		goto bJ
	}
	if DE == 0 {
		goto bK
	}
	DF = 4
	Mx = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+3)))
	dT = bb + DF
	fn = a9 | 32
	dU = b1 - DF
	dV = int32(int64(Mx<<(uint(oi)%32)) + int64(oj))
o:
	if od&4 == 0 {
		goto ab
	}
	My = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dV == My {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8641634
	Mz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fn
	s = dT
	p = Mz
	t = dU
	u = dV
	ai = cV
	e = r
	d = s
	G = p
	g = t
	h = u
	o = ai
	goto a
N:
	Dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Dj&512 != 0 {
		goto bL
	}
	Dp = b0
	Dq = cl
	Dr = dR
	Ds = fm
bM:
	ob = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ob != 0 {
		goto bN
	}
bO:
	oc = 0
	m.StepsLeft = b - 1
	Du = Fn13881(m, oc, oc, oc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = Du
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Du
	Dv = 16191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Dv
	r = Dp
	s = Dq
	p = Dv
	t = Dr
	u = Ds
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
M:
	Mi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Mi&16 != 0 {
		goto bP
	}
	Di = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Di == 0 {
		n6 = ck
		n7 = cT
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Di)+36)) = 0
	n6 = ck
	n7 = cT
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16188
	b0 = hp
	cl = n6
	dR = n7
	fm = hq
	goto N
L:
	Mc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Mc&8 != 0 {
		goto bQ
	}
	Df = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if Df == 0 {
		n0 = cj
		n1 = cR
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Df)+28)) = 0
	n0 = cj
	n1 = cR
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16187
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	hp = hn
	ck = n0
	cT = n1
	hq = ho
	goto M
K:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hi&1024 == 0 {
		Db = dP
		Dc = dQ
		goto ae
	}
	hj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(hj) < uint32(dQ) {
		goto bR
	}
	ci = dQ
bS:
	if ci != 0 {
		goto bT
	}
	nU = dP
	Da = hj
	nV = dQ
bU:
	if Da == 0 {
		Db = nU
		Dc = nV
		goto ae
	}
	y = f
	H = l
	D = n
	L = nQ
	N = nU
	z = c
	E = nV
	O = nR
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
af:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16185
	nQ = C4
	dP = C5
	dQ = C6
	nR = C7
	goto K
ag:
	C3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if C3 != 0 {
		goto bV
	}
bW:
	C4 = C0
	C5 = CZ
	C6 = C1
	C7 = C2
	goto af
t:
	y = f
	H = l
	D = dj
	L = nP
	N = nN
	z = c
	E = 0
	O = nO
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8470208
	L4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = kb
	s = ka
	p = L4
	t = kc
	u = kd
	Q = dj
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
bY:
	U = R
	V = bR
	W = cz + cA<<3
	X = eE + cA
	Y = S
	Z = l9
	aa = bS
	ab = cb
	ac = bT
	ad = a5
	ae = bU
	af = bV
	goto c
bZ:
	U = R
	V = bR
	W = dE + dD<<3
	X = eW + dD
	Y = S
	Z = mh
	aa = bS
	ab = cb
	ac = bT
	ad = a5
	ae = bU
	af = bV
	goto c
b0:
	U = mm
	V = mn
	W = dF + dG<<3
	X = dG + e0
	Y = bC
	Z = mx
	aa = mo
	ab = mp
	ac = mq
	ad = mr
	ae = ms
	af = mt
	goto c
b1:
	U = dH
	V = e1
	W = e2 + e3<<3
	X = g4 + e3
	Y = aU
	Z = mM
	aa = e4
	ab = e5
	ac = e6
	ad = e7
	ae = e8
	af = e9
	goto c
b2:
	U = dH
	V = e1
	W = dJ + dI<<3
	X = fa + dI
	Y = aU
	Z = mV
	aa = e4
	ab = e5
	ac = e6
	ad = e7
	ae = e8
	af = e9
	goto c
b3:
	U = m2
	V = m3
	W = dK + dL<<3
	X = dL + fc
	Y = cg
	Z = nd
	aa = m4
	ab = m5
	ac = m6
	ad = m7
	ae = m8
	af = m9
	goto c
b4:
	U = f
	V = l
	W = er + es<<3
	X = f1 + es
	Y = c
	Z = jS
	aa = j
	ab = k
	ac = dj
	ad = o
	ae = i
	af = q
	goto c
u:
	L3 = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	av = ns
	aw = nt
	r = nu
	s = nv
	ax = hh
	p = L3
	t = nw
	u = nx
	ag = ny
	ah = nz
	Q = nA
	ai = nB
	ay = nC
	az = nD
	aA = nE
	aB = nF
	aC = nG
	aD = nH
	aE = nI
	aF = nJ
	aG = nK
	aH = nL
	aI = nM
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
b5:
	ng = *(*int32)(unsafe.Add(a, uint32(ao)+80))
	CA = dO - cP
	if uint32(CA) < uint32(ng) {
		goto b6
	}
	CE = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	nk = dN - ng
	CF = CE
	nl = CE
b7:
	if uint32(nl) < uint32(cP) {
		goto b8
	}
	cQ = cP
b9:
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = CF - cQ
	CG = cQ & 7
	if CG == 0 {
		goto ca
	}
	CH = CG
	nm = nk
	nn = dN
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(nm))))
	*(*uint8)(unsafe.Add(a, uint32(nn))) = uint8(LS)
	no = 1
	CI = nn + no
	CJ = nm + no
	CK = CH - no
	if CK != 0 {
		CH = CK
		nm = CJ
		nn = CI
		goto cb
	}
	CL = CJ
	CM = cQ & -8
	np = CI
cc:
	if 7 <= uint32(cQ-1) {
		goto cd
	}
	nr = np
ce:
	CX = cP - cQ
	L2 = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if L2 != 0 {
		ns = dM
		nt = fd
		nu = fe
		nv = ff
		hh = ao
		nw = fg
		nx = fh
		ny = CX
		nz = nr
		nA = fi
		nB = dO
		nC = fj
		nD = g8
		nE = g9
		nF = ha
		nG = hb
		nH = hc
		nI = fk
		nJ = hd
		nK = he
		nL = hf
		nM = hg
		goto u
	}
	CY = 16200
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = CY
	av = dM
	aw = fd
	r = fe
	s = ff
	ax = ao
	p = CY
	t = fg
	u = fh
	ag = CX
	ah = nr
	Q = fi
	ai = dO
	ay = fj
	az = g8
	aA = g9
	aB = ha
	aC = hb
	aD = hc
	aE = fk
	aF = hd
	aG = he
	aH = hf
	aI = hg
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
ah:
	y = Co
	H = Cp
	D = Cw
	L = Cq
	N = Cr
	z = Cs
	E = Ct
	O = Cu
	B = 0
	I = Cv
	C = Cx
	J = Cy
	K = Cz
	goto b
W:
	if cP != 0 {
		goto b5
	}
	Co = dM
	Cp = fd
	Cq = fe
	Cr = ff
	Cs = ao
	Ct = fg
	Cu = fh
	Cv = dN
	Cw = fi
	Cx = dO
	Cy = fj
	Cz = fk
	goto ah
ai:
	if ch != 0 {
		goto cf
	}
	Ck = dK
	Cl = fc
	Cm = dL
	Cn = g7
cg:
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 16204
	dM = m2
	fd = m3
	fe = Ck
	ff = Cl
	ao = cg
	fg = Cm
	fh = Cn
	cP = m4
	dN = m5
	fi = m6
	dO = m7
	fj = m8
	g8 = B3
	g9 = B4
	ha = B5
	hb = B6
	hc = B7
	fk = m9
	hd = B8
	he = B9
	hf = Ca
	hg = Cb
	goto W
V:
	mJ = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	Bw = -1
	LB = *(*int32)(unsafe.Add(a, uint32(aU)+100))
	Bx = int32(int64(Bw<<(uint(LB)%32)) ^ int64(Bw))
	By = mJ + g5&Bx<<2
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(By)+1)))
	if uint32(Bz) <= uint32(e2) {
		goto ch
	}
	mK = g4
	mL = e3
	mM = g5
	mN = e2
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mL == 0 {
		goto b1
	}
	LC = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	BA = 1
	BB = mK + BA
	BC = mL - BA
	mO = mN + 8
	mP = int32(int64(mM) + int64(LC<<(uint(mN)%32)))
	BD = mJ + mP&Bx<<2
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(BD)+1)))
	if uint32(mO) < uint32(BE) {
		mK = BB
		mL = BC
		mM = mP
		mN = mO
		goto ci
	}
	fa = BB
	dI = BC
	fb = mP
	dJ = mO
	mQ = BD
	bD = BE
cj:
	BF = int32(*(*uint16)(unsafe.Add(a, uint32(mQ)+2)))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(mQ))))
	if 16 <= uint32(mR) {
		goto ck
	}
	BG = 2
	BH = mJ + BF<<(uint(BG)%32)
	BI = -1
	BJ = int32(int64(BI<<(uint(mR+bD)%32)) ^ int64(BI))
	BK = BH + int32(uint32(fb&BJ)>>(uint(bD)%32))<<(uint(BG)%32)
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(BK)+1)))
	if uint32(bD+BL) <= uint32(dJ) {
		goto cl
	}
	mS = dJ
	mT = fa
	mU = dI
	mV = fb
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mU == 0 {
		goto b2
	}
	LE = int32(*(*uint8)(unsafe.Add(a, uint32(mT))))
	BM = 1
	BN = mT + BM
	BO = mU - BM
	mW = mS + 8
	mX = int32(int64(mV) + int64(LE<<(uint(mS)%32)))
	BP = BH + int32(uint32(mX&BJ)>>(uint(bD)%32))<<2
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(BP)+1)))
	if uint32(mW) < uint32(bD+BQ) {
		mS = mW
		mT = BN
		mU = BO
		mV = mX
		goto cm
	}
	BR = BN
	BS = BO
	BT = mX
	BU = mW
	BV = BQ
	mY = BP
cn:
	LF = int32(*(*uint8)(unsafe.Add(a, uint32(mY))))
	LG = int32(*(*uint16)(unsafe.Add(a, uint32(mY)+2)))
	LH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[143])))
	mZ = BR
	m0 = BS
	BW = int32(uint32(BT) >> (uint(bD) % 32))
	m1 = LF
	BX = BU - bD
	g6 = BV
	BY = LG
	BZ = LH + bD
co:
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[143]))) = BZ + g6
	B0 = BX - g6
	B1 = int32(uint32(BW) >> (uint(g6) % 32))
	if m1&64 != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 16203
	B2 = m1 & 15
	*(*int32)(unsafe.Add(a, uint32(aU)+84)) = B2
	*(*int32)(unsafe.Add(a, uint32(aU)+80)) = BY & 65535
	m2 = dH
	m3 = e1
	dK = B0
	fc = mZ
	cg = aU
	dL = m0
	g7 = B1
	ch = B2
	m4 = e4
	m5 = e5
	m6 = e6
	m7 = e7
	m8 = e8
	B3 = mA
	B4 = mB
	B5 = mC
	B6 = mD
	B7 = mE
	m9 = e9
	B8 = mF
	B9 = mG
	Ca = mH
	Cb = mI
	goto ai
aj:
	if cf == 0 {
		goto cq
	}
	if uint32(cf) <= uint32(dF) {
		goto cr
	}
	mu = e0
	mv = dF
	mw = dG
	mx = g3
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mw == 0 {
		goto b0
	}
	Bi = 1
	Bj = mw - Bi
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(mu))))
	Bk = int32(int64(Ly<<(uint(mv)%32)) + int64(mx))
	Bl = mu + Bi
	my = mv + 8
	if uint32(my) < uint32(cf) {
		mu = Bl
		mv = my
		mw = Bj
		mx = Bk
		goto cs
	}
	Bm = Bl
	Bn = my
	Bo = Bj
	mz = Bk
ct:
	Lz = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[143]))) = Lz + cf
	LA = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	Bp = -1
	Bq = LA + mz&int32(int64(Bp<<(uint(cf)%32))^int64(Bp))
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = Bq
	Br = Bq
	Bs = Bn - cf
	Bt = Bm
	Bu = Bo
	Bv = int32(uint32(mz) >> (uint(cf) % 32))
cu:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 16202
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[144]))) = Br
	dH = mm
	e1 = mn
	e2 = Bs
	g4 = Bt
	aU = bC
	e3 = Bu
	g5 = Bv
	e4 = mo
	e5 = mp
	e6 = mq
	e7 = mr
	e8 = ms
	mA = A9
	mB = Ba
	mC = Bb
	mD = Bc
	mE = Bd
	e9 = mt
	mF = Be
	mG = Bf
	mH = Bg
	mI = Bh
	goto V
U:
	if base.B2i32(uint32(cA) < 6)|base.B2i32(uint32(bS) < 258)|base.B2i32(7 < uint32(cz)) == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143]))) = 0
	l6 = *(*int32)(unsafe.Add(a, uint32(S)+88))
	AB = -1
	Lr = *(*int32)(unsafe.Add(a, uint32(S)+96))
	AC = int32(int64(AB<<(uint(Lr)%32)) ^ int64(AB))
	AD = l6 + eF&AC<<2
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(AD)+1)))
	if uint32(AE) <= uint32(cz) {
		goto cw
	}
	l7 = eE
	l8 = cA
	l9 = eF
	ma = cz
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l8 == 0 {
		goto bY
	}
	Ls = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	AF = 1
	AG = l7 + AF
	AH = l8 - AF
	mb = ma + 8
	mc = int32(int64(l9) + int64(Ls<<(uint(ma)%32)))
	AI = l6 + mc&AC<<2
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(AI)+1)))
	if uint32(mb) < uint32(AJ) {
		l7 = AG
		l8 = AH
		l9 = mc
		ma = mb
		goto cx
	}
	eW = AG
	dD = AH
	eX = mc
	dE = mb
	md = AI
	bB = AJ
cy:
	AK = int32(*(*uint16)(unsafe.Add(a, uint32(md)+2)))
	me = int32(*(*uint8)(unsafe.Add(a, uint32(md))))
	if 14 < uint32((me-1)&255) {
		goto cz
	}
	AL = 2
	AM = l6 + AK<<(uint(AL)%32)
	AN = -1
	AO = int32(int64(AN<<(uint(bB+me)%32)) ^ int64(AN))
	AP = AM + int32(uint32(eX&AO)>>(uint(bB)%32))<<(uint(AL)%32)
	AQ = int32(*(*uint8)(unsafe.Add(a, uint32(AP)+1)))
	if uint32(bB+AQ) <= uint32(dE) {
		goto cA
	}
	mf = eW
	mg = dD
	mh = eX
	mi = dE
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mg == 0 {
		goto bZ
	}
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	AR = 1
	AS = mf + AR
	AT = mg - AR
	mj = mi + 8
	mk = int32(int64(mh) + int64(Lt<<(uint(mi)%32)))
	AU = AM + int32(uint32(mk&AO)>>(uint(bB)%32))<<2
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(AU)+1)))
	if uint32(mj) < uint32(bB+AV) {
		mf = AS
		mg = AT
		mh = mk
		mi = mj
		goto cB
	}
	AW = AS
	AX = AT
	AY = mk
	AZ = mj
	A0 = AV
	ml = AU
cC:
	Lu = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	Lv = int32(*(*uint16)(unsafe.Add(a, uint32(ml)+2)))
	A1 = bB
	eY = AW
	eZ = AX
	A2 = int32(uint32(AY) >> (uint(bB) % 32))
	A3 = Lv
	A4 = AZ - bB
	A5 = Lu
	gZ = A0
cD:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = A3 & 65535
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143]))) = A1 + gZ
	g0 = A4 - gZ
	g1 = int32(uint32(A2) >> (uint(gZ) % 32))
	g2 = A5 & 255
	if g2 == 0 {
		goto cE
	}
	if g2&32 != 0 {
		goto cF
	}
	if g2&64 != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 16201
	A8 = g2 & 15
	*(*int32)(unsafe.Add(a, uint32(S)+84)) = A8
	mm = R
	mn = bR
	dF = g0
	e0 = eY
	bC = S
	dG = eZ
	g3 = g1
	cf = A8
	mo = bS
	mp = cb
	mq = bT
	mr = a5
	ms = bU
	A9 = cB
	Ba = cC
	Bb = cD
	Bc = cE
	Bd = cF
	mt = bV
	Be = cG
	Bf = cH
	Bg = cI
	Bh = cJ
	goto aj
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16200
	R = f
	bR = l
	cz = yl
	eE = ym
	S = c
	cA = yn
	eF = yo
	bS = j
	cb = k
	bT = yp
	a5 = o
	bU = i
	cB = F
	cC = aj
	cD = aJ
	cE = P
	cF = A
	bV = q
	cG = ak
	cH = aK
	cI = ap
	cJ = aL
	goto U
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+108))
	Is = *(*int32)(unsafe.Add(a, uint32(c)+112))
	jO = bL + Is
	if uint32(jN) < uint32(jO) {
		goto cH
	}
	dn = jJ
	do = jK
	dp = jL
	dq = jM
cI:
	IA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+636)))
	if IA == 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 9
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aj
	vh = 0
	dr = m.G0
	w = dr + -64
	hz = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = hz
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = hz
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = hz
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = hz
	if bL != 0 {
		goto cK
	}
	IR = *(*int32)(unsafe.Add(a, uint32(ak)))
	aZ = IR
cL:
	a0 = 0
	IS = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	if IS != 0 {
		goto cM
	}
	IT = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	if IT != 0 {
		goto cN
	}
	IU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	if IU != 0 {
		goto cO
	}
	IV = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	if IV != 0 {
		goto cP
	}
	IW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	if IW != 0 {
		goto cQ
	}
	IX = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if IX != 0 {
		goto cR
	}
	IY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	if IY != 0 {
		goto cS
	}
	IZ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	if IZ != 0 {
		goto cT
	}
	I0 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	if I0 != 0 {
		goto cU
	}
	I1 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	if I1 != 0 {
		goto cV
	}
	I2 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	if I2 != 0 {
		goto cW
	}
	I3 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	if I3 != 0 {
		goto cX
	}
	I4 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	if I4 != 0 {
		goto cY
	}
	I5 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if I5 != 0 {
		goto cZ
	}
	kq = *(*int32)(unsafe.Add(a, uint32(A)))
	vv = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = kq + vv
	vw = 320
	*(*uint16)(unsafe.Add(a, uint32(kq))) = uint16(vw)
	vx = 0
	*(*uint16)(unsafe.Add(a, uint32(kq)+2)) = uint16(vx)
	kr = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = kr + vv
	*(*uint16)(unsafe.Add(a, uint32(kr)+2)) = uint16(vx)
	*(*uint16)(unsafe.Add(a, uint32(kr))) = uint16(vw)
	wN = 1
c0:
	*(*int32)(unsafe.Add(a, uint32(ak))) = wN
	am = 0
e:
	if am != 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 6
	Jo = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Jo
	Jp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ey = F + Jp<<1
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	wO = 0
	dv = m.G0
	x = dv + -64
	hA = 0
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = hA
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = hA
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = hA
	*(*int64)(unsafe.Add(a, uint32(x)+56)) = hA
	if b9 != 0 {
		goto c2
	}
	JF = *(*int32)(unsafe.Add(a, uint32(ap)))
	a2 = JF
c3:
	a3 = 0
	JG = int32(*(*uint16)(unsafe.Add(a, uint32(x)+60)))
	if JG != 0 {
		goto c4
	}
	JH = int32(*(*uint16)(unsafe.Add(a, uint32(x)+58)))
	if JH != 0 {
		goto c5
	}
	JI = int32(*(*uint16)(unsafe.Add(a, uint32(x)+56)))
	if JI != 0 {
		goto c6
	}
	JJ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+54)))
	if JJ != 0 {
		goto c7
	}
	JK = int32(*(*uint16)(unsafe.Add(a, uint32(x)+52)))
	if JK != 0 {
		goto c8
	}
	JL = int32(*(*uint16)(unsafe.Add(a, uint32(x)+50)))
	if JL != 0 {
		goto c9
	}
	JM = int32(*(*uint16)(unsafe.Add(a, uint32(x)+48)))
	if JM != 0 {
		goto da
	}
	JN = int32(*(*uint16)(unsafe.Add(a, uint32(x)+46)))
	if JN != 0 {
		goto db
	}
	JO = int32(*(*uint16)(unsafe.Add(a, uint32(x)+44)))
	if JO != 0 {
		goto dc
	}
	JP = int32(*(*uint16)(unsafe.Add(a, uint32(x)+42)))
	if JP != 0 {
		goto dd
	}
	JQ = int32(*(*uint16)(unsafe.Add(a, uint32(x)+40)))
	if JQ != 0 {
		goto de
	}
	JR = int32(*(*uint16)(unsafe.Add(a, uint32(x)+38)))
	if JR != 0 {
		goto df
	}
	JS = int32(*(*uint16)(unsafe.Add(a, uint32(x)+36)))
	if JS != 0 {
		goto dg
	}
	JT = int32(*(*uint16)(unsafe.Add(a, uint32(x)+34)))
	if JT != 0 {
		goto dh
	}
	kW = *(*int32)(unsafe.Add(a, uint32(A)))
	w2 = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = kW + w2
	w3 = 320
	*(*uint16)(unsafe.Add(a, uint32(kW))) = uint16(w3)
	w4 = 0
	*(*uint16)(unsafe.Add(a, uint32(kW)+2)) = uint16(w4)
	kX = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = kX + w2
	*(*uint16)(unsafe.Add(a, uint32(kX)+2)) = uint16(w4)
	*(*uint16)(unsafe.Add(a, uint32(kX))) = uint16(w3)
	yk = 1
di:
	*(*int32)(unsafe.Add(a, uint32(ap))) = yk
	an = 0
f:
	if an != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16199
	if l != 6 {
		yl = dn
		ym = do
		yn = dp
		yo = dq
		yp = 0
		goto T
	}
	y = f
	H = l
	D = 0
	L = dn
	N = do
	z = c
	E = dp
	O = dq
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
al:
	if uint32(cs) <= 18 {
		goto dk
	}
dl:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aj
	je = 0
	df = m.G0
	v = df + -64
	hy = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = hy
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = hy
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = hy
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = hy
	dg = F
	sR = je
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = df + -32
	HH = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	b4 = 1
	sS = fM + HH<<(uint(b4)%32)
	HI = int32(*(*uint16)(unsafe.Add(a, uint32(sS))))
	HJ = HI + b4
	*(*uint16)(unsafe.Add(a, uint32(sS))) = uint16(HJ)
	HK = int32(*(*uint16)(unsafe.Add(a, uint32(dg+2))))
	sT = HK<<(uint(b4)%32) + fM
	HL = int32(*(*uint16)(unsafe.Add(a, uint32(sT))))
	HM = HL + b4
	*(*uint16)(unsafe.Add(a, uint32(sT))) = uint16(HM)
	sU = 4
	HN = int32(*(*uint16)(unsafe.Add(a, uint32(dg+sU))))
	sV = HN<<(uint(b4)%32) + fM
	HO = int32(*(*uint16)(unsafe.Add(a, uint32(sV))))
	HP = HO + b4
	*(*uint16)(unsafe.Add(a, uint32(sV))) = uint16(HP)
	HQ = int32(*(*uint16)(unsafe.Add(a, uint32(dg+6))))
	sW = HQ<<(uint(b4)%32) + fM
	HR = int32(*(*uint16)(unsafe.Add(a, uint32(sW))))
	HS = HR + b4
	*(*uint16)(unsafe.Add(a, uint32(sW))) = uint16(HS)
	jf = sR + sU
	if 16 != jf {
		dg = dg + 8
		sR = jf
		goto dm
	}
	jg = F + jf<<1
	sX = 3
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HT = int32(*(*uint16)(unsafe.Add(a, uint32(jg))))
	jh = 1
	sY = df + -32 + HT<<(uint(jh)%32)
	HU = int32(*(*uint16)(unsafe.Add(a, uint32(sY))))
	HV = HU + jh
	*(*uint16)(unsafe.Add(a, uint32(sY))) = uint16(HV)
	sZ = sX - jh
	if sZ != 0 {
		jg = jg + 2
		sX = sZ
		goto dn
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+62)))
	if s1 == 0 {
		goto do
	}
	ar = 15
	aY = s1
i:
	if uint32(s0) < uint32(ar) {
		goto dp
	}
	jl = ar
dq:
	jm = df + -32 | 2
	jn = 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ia = int32(*(*uint16)(unsafe.Add(a, uint32(jm))))
	if Ia != 0 {
		fN = jn
		goto ds
	}
	s5 = jn + 1
	if ar != s5 {
		jm = jm + 2
		jn = s5
		goto dr
	}
	fN = ar
ds:
	if uint32(fN) < uint32(jl) {
		goto dt
	}
	s6 = fN
du:
	em = ar
	s7 = fN
	jo = aY
	bJ = s6
	s8 = 1
dv:
	aO = -1
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if 2 < uint32(fO) {
		al = aO
		goto d
	}
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	ta = (4-fO<<1)&65534 - s9
	if ta < 0 {
		al = aO
		goto d
	}
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	tc = ta<<1 - tb
	if tc < 0 {
		al = aO
		goto d
	}
	td = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	te = tc<<1 - td
	if te < 0 {
		al = aO
		goto d
	}
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	tg = te<<1 - tf
	if tg < 0 {
		al = aO
		goto d
	}
	th = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	ti = tg<<1 - th
	if ti < 0 {
		al = aO
		goto d
	}
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	tk = ti<<1 - tj
	if tk < 0 {
		al = aO
		goto d
	}
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	tm = tk<<1 - tl
	if tm < 0 {
		al = aO
		goto d
	}
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	to = tm<<1 - tn
	if to < 0 {
		al = aO
		goto d
	}
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	tq = to<<1 - tp
	if tq < 0 {
		al = aO
		goto d
	}
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	ts = tq<<1 - tr
	if ts < 0 {
		al = aO
		goto d
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	tu = ts<<1 - tt
	if tu < 0 {
		al = aO
		goto d
	}
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	tw = tu<<1 - tv
	if tw < 0 {
		al = aO
		goto d
	}
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	ty = tw<<1 - tx
	if ty < 0 {
		al = aO
		goto d
	}
	tz = ty << 1
	if 1|s8 != 0 {
		goto dw
	}
	tA = 0
dx:
	if base.B2i32(uint32(tz) < uint32(jo))|tA != 0 {
		al = aO
		goto d
	}
	tB = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(tB)
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(fO)
	tC = fO + s9
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(tC)
	tD = tC + tb
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(tD)
	tE = tD + td
	*(*uint16)(unsafe.Add(a, uint32(v)+10)) = uint16(tE)
	tF = tE + tf
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(tF)
	tG = tF + th
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(tG)
	tH = tG + tj
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(tH)
	tI = tH + tl
	*(*uint16)(unsafe.Add(a, uint32(v)+18)) = uint16(tI)
	tJ = tI + tn
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(tJ)
	tK = tJ + tp
	*(*uint16)(unsafe.Add(a, uint32(v)+22)) = uint16(tK)
	tL = tK + tr
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(tL)
	tM = tL + tt
	*(*uint16)(unsafe.Add(a, uint32(v)+26)) = uint16(tM)
	tN = tM + tv
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(tN)
	Ib = tN + tx
	*(*uint16)(unsafe.Add(a, uint32(v)+30)) = uint16(Ib)
	fP = F
	fQ = tB
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	if tO != 0 {
		goto dz
	}
dA:
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(fP+2))))
	if tR != 0 {
		goto dB
	}
dC:
	fS = fQ + 2
	if 18 != fS {
		fP = fP + 4
		fQ = fS
		goto dy
	}
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(F+fS<<1))))
	if tU == 0 {
		goto dD
	}
	jq = 1
	tV = v + tU<<(uint(jq)%32)
	tW = int32(*(*uint16)(unsafe.Add(a, uint32(tV))))
	If = tW + jq
	*(*uint16)(unsafe.Add(a, uint32(tV))) = uint16(If)
	*(*uint16)(unsafe.Add(a, uint32(P+tW<<(uint(jq)%32)))) = uint16(fS)
dD:
	bc = 0
	switch je {
	case 0:
		goto dE
	case 1:
		goto dF
	case 2:
		goto dG
	default:
		dh = bc
		fT = bc
		fU = bc
		fV = bc
		fW = bc
	}
v:
	tX = 1
	tY = tX << (uint(bJ) % 32)
	Ig = *(*int32)(unsafe.Add(a, uint32(A)))
	jr = 0
	tZ = s7
	t0 = jr
	en = jr
	t1 = bJ
	t2 = -1
	js = tY
	fX = Ig
	t3 = jr
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = int32(1) << (uint(t1) % 32)
	ct = tZ
	eo = t0
	fY = t3
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t4 = 1
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(P+fY<<(uint(t4)%32)))))
	if uint32(fZ+t4) < uint32(dh) {
		ju = fZ
		jv = 0
		goto an
	}
	if uint32(fZ) < uint32(dh) {
		goto dI
	}
	t5 = (fZ - dh) << 1
	Ih = int32(*(*uint16)(unsafe.Add(a, uint32(fT+t5))))
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(t5+fU))))
	ju = Ih
	jv = Ii
an:
	jw = 2
	jx = ct - en
	jy = int32(-1) << (uint(jx) % 32)
	t6 = jt
	ep = fX + (int32(uint32(eo)>>(uint(en)%32))<<(uint(jw)%32) + int32(int64(jt)+int64(jy))<<(uint(jw)%32))
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(jv)
	*(*uint16)(unsafe.Add(a, uint32(ep+2))) = uint16(ju)
	*(*uint8)(unsafe.Add(a, uint32(ep+1))) = uint8(jx)
	t7 = int32(int64(t6) + int64(jy))
	if t7 != 0 {
		t6 = t7
		ep = ep + jy<<(uint(jw)%32)
		goto dJ
	}
	t8 = 1
	di = t8 << (uint(ct-t8) % 32)
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if di&eo != 0 {
		di = int32(uint32(di) >> 1)
		goto dK
	}
	jz = 1
	t9 = df + -32 + ct<<(uint(jz)%32)
	Ij = int32(*(*uint16)(unsafe.Add(a, uint32(t9))))
	ua = Ij - jz
	*(*uint16)(unsafe.Add(a, uint32(t9))) = uint16(ua)
	if di != 0 {
		goto dL
	}
	cu = 0
dM:
	f0 = fY + 1
	if ua&65535 == 0 {
		goto dN
	}
	bK = ct
dO:
	if uint32(bK) <= uint32(bJ) {
		ct = bK
		eo = cu
		fY = f0
		goto am
	}
	jA = cu & (tY - tX)
	if jA == t2 {
		ct = bK
		eo = cu
		fY = f0
		goto am
	}
	if en != 0 {
		goto dP
	}
	eq = bJ
dQ:
	uc = bK - eq
	ud = int32(1) << (uint(uc) % 32)
	if uint32(bK) < uint32(em) {
		goto dR
	}
	ui = ud
	jE = uc
dS:
	jF = ui + js
	if fW&base.B2i32(852 < uint32(jF))|fV&base.B2i32(592 < uint32(jF)) != 0 {
		al = 1
		goto d
	}
	uj = *(*int32)(unsafe.Add(a, uint32(A)))
	jG = 2
	jH = uj + jA<<(uint(jG)%32)
	*(*uint8)(unsafe.Add(a, uint32(jH)+1)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(jH))) = uint8(jE)
	uk = fX + jt<<(uint(jG)%32)
	In = int32(uint32(uk-uj) >> (uint(jG) % 32))
	*(*uint16)(unsafe.Add(a, uint32(jH)+2)) = uint16(In)
	tZ = bK
	t0 = cu
	en = eq
	t1 = jE
	t2 = jA
	js = jF
	fX = uk
	t3 = f0
	goto dH
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16207
	a9 = sE
	bb = sF
	od = sG
	b1 = sH
	dS = sI
	cV = sJ
	goto aa
ap:
	sD = 0
	sE = sD
	sF = c8
	sG = sy
	sH = c7
	sI = sD
	sJ = j
	goto ao
dT:
	sC = 16206
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = sC
	r = b2 & -8
	s = c2
	p = sC
	t = ed
	u = int32(uint32(ee) >> (uint(b2&7) % 32))
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16192
	ns = f
	nt = l
	nu = e
	nv = d
	hh = c
	nw = g
	nx = h
	ny = j
	nz = k
	nA = n
	nB = o
	nC = i
	nD = F
	nE = aj
	nF = aJ
	nG = P
	nH = A
	nI = q
	nJ = ak
	nK = aK
	nL = ap
	nM = aL
	goto u
bh:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if iy == 0 {
		goto dV
	}
	if 31 < uint32(e) {
		goto dW
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	iz = e + 8
	qM = 1
	qN = d + qM
	qO = g - qM
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	iA = int32(int64(GF<<(uint(e)%32)) + int64(h))
	if 23 < uint32(e) {
		goto dX
	}
	if qO == 0 {
		goto dY
	}
	iB = e + 16
	qP = 2
	qQ = d + qP
	qR = g - qP
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	iC = int32(int64(GG<<(uint(iz)%32)) + int64(iA))
	if 15 < uint32(e) {
		goto dZ
	}
	if qR == 0 {
		goto d0
	}
	iD = e + 24
	qS = 3
	qT = d + qS
	qU = g - qS
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	iE = int32(int64(GH<<(uint(iB)%32)) + int64(iC))
	if 7 < uint32(e) {
		goto d1
	}
	if qU == 0 {
		goto d2
	}
	qV = 4
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ej = e | 32
	c7 = g - qV
	b3 = int32(int64(GI<<(uint(iD)%32)) + int64(iE))
	c8 = d + qV
p:
	aW = o - j
	GJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aW + GJ
	GK = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = GK + aW
	qW = iy & 4
	if base.B2i32(qW == 0)|base.B2i32(j == o) != 0 {
		goto d3
	}
	cr = k - aW
	iF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	GL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if GL != 0 {
		goto d4
	}
	c9 = iF & 65535
	da = int32(uint32(iF) >> 16)
	if aW == 1 {
		goto d5
	}
	if cr != 0 {
		goto d6
	}
	sw = 1
d7:
	i5 = sw
aq:
	i6 = i5
d8:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = i6
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i6
	sx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sy = sx
	sz = sx & 4
d9:
	if sz == 0 {
		goto ap
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sA = 16711935
	Hz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Hz != 0 {
		goto ea
	}
	sB = base.I32_rotr(b3, int32(24))&sA | base.I32_rotr(b3&sA, int32(8))
eb:
	if Hy == sB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8641657
	HA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = ej
	s = c8
	p = HA
	t = c7
	u = b3
	ai = j
	e = r
	d = s
	G = p
	g = t
	h = u
	o = ai
	goto a
bg:
	if j == 0 {
		Co = f
		Cp = l
		Cq = e
		Cr = d
		Cs = c
		Ct = g
		Cu = h
		Cv = k
		Cw = n
		Cx = o
		Cy = i
		Cz = q
		goto ah
	}
	GE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(GE)
	qK = 16200
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qK
	qL = 1
	p = qK
	ag = j - qL
	ah = k + qL
	G = p
	j = ag
	k = ah
	goto a
ar:
	it = ir<<1 + 24989792
	c6 = qz
	ei = qA
	qD = ir
	fE = qB
	fF = qC
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c6) <= 2 {
		goto ed
	}
	qF = c6
	iu = ei
	iv = fE
	iw = fF
ee:
	qG = 1
	ix = qD + qG
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ix
	GC = int32(*(*uint16)(unsafe.Add(a, uint32(it))))
	GD = iw & 7
	*(*uint16)(unsafe.Add(a, uint32(F+GC<<(uint(qG)%32)))) = uint16(GD)
	qH = 3
	qI = qF - qH
	qJ = int32(uint32(iw) >> (uint(qH) % 32))
	if ix != is {
		it = it + 2
		c6 = qI
		ei = iu
		qD = ix
		fE = iv
		fF = qJ
		goto ec
	}
	i7 = qI
	i8 = iu
	cs = is
	i9 = iv
	ja = qJ
	goto al
bc:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+116))
	qy = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if uint32(qy) <= uint32(iq) {
		i7 = e
		i8 = d
		cs = iq
		i9 = g
		ja = h
		goto al
	}
	qz = e
	qA = d
	ir = iq
	qB = g
	qC = h
	is = qy
	goto ar
w:
	qq = 31
	qr = c5 & qq
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = qr + 257
	qs = int32(uint32(c5)>>5) & qq
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = qs + 1
	qt = int32(uint32(c5)>>10)&15 + 4
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = qt
	qu = 14
	qv = ip - qu
	qw = int32(uint32(c5) >> (uint(qu) % 32))
	if base.B2i32(uint32(qs) < 30)&base.B2i32(uint32(qr) <= 29) == 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16197
	qx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = qx
	qz = qv
	qA = fC
	ir = qx
	qB = fD
	qC = qw
	is = qt
	goto ar
eg:
	if o1 == 0 {
		goto eh
	}
	qp = 2
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ip = e | 16
	fC = d + qp
	fD = g - qp
	c5 = int32(int64(Gz<<(uint(hC)%32)) + int64(hD))
	goto w
S:
	in = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if in != 0 {
		goto ei
	}
	qo = 16191
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qo
	r = fA
	s = eh
	p = qo
	t = c4
	u = fB
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16195
	fA = qk
	eh = ql
	c4 = qm
	fB = qn
	goto S
ba:
	ig = int32(uint32(h) >> (uint(e&7) % 32))
	c3 = e & -8
	if 31 < uint32(e) {
		co = d
		cp = g
		cq = ig
		eg = c3
		goto q
	}
	if g == 0 {
		goto ej
	}
	ih = c3 + 8
	p9 = 1
	qa = d + p9
	qb = g - p9
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ii = int32(int64(Gs<<(uint(c3)%32)) + int64(ig))
	if 23 < uint32(e) {
		goto ek
	}
	if qb == 0 {
		goto el
	}
	ij = c3 + 16
	qc = 2
	qd = d + qc
	qe = g - qc
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ik = int32(int64(Gt<<(uint(ih)%32)) + int64(ii))
	if 15 < uint32(e) {
		goto em
	}
	if qe == 0 {
		goto en
	}
	il = c3 + 24
	qf = 3
	qg = d + qf
	qh = g - qf
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	im = int32(int64(Gu<<(uint(ij)%32)) + int64(ik))
	if 7 < uint32(e) {
		goto eo
	}
	if qh == 0 {
		goto ep
	}
	qi = 4
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	co = d + qi
	cp = g - qi
	cq = int32(int64(Gv<<(uint(il)%32)) + int64(im))
	eg = 32
q:
	qj = cq & 65535
	if qj != int32(uint32(cq^-1)>>16) {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16194
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = qj
	fz = 0
	if l != 6 {
		qk = fz
		ql = co
		qm = cp
		qn = fz
		goto R
	}
	y = f
	H = l
	D = n
	L = fz
	N = co
	z = c
	E = cp
	O = fz
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
Q:
	Gp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Gp != 0 {
		goto dT
	}
	if uint32(b2) <= 2 {
		goto er
	}
	ia = b2
	ib = c2
	ic = ed
	ef = ee
es:
	id = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ef & id
	switch int32(uint32(ef)>>(uint(id)%32))&3 - id {
	case 0:
		goto et
	case 1:
		goto eu
	case 2:
		goto ev
	default:
		ie = 16193
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ie
ew:
	p8 = 3
	Gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = ia - p8
	s = ib
	p = Gr
	t = ic
	u = int32(uint32(ef) >> (uint(p8) % 32))
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
P:
	if 2 <= uint32(aK) {
		b2 = h6
		c2 = h7
		ed = h8
		ee = h9
		goto Q
	}
	y = f
	H = l
	D = n
	L = h6
	N = h7
	z = c
	E = h8
	O = h9
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
O:
	Gn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Gn == 0 {
		goto ex
	}
	p5 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = p5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16191
	h6 = h3
	h7 = h4
	h8 = fy
	h9 = h5
	goto P
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16190
	p2 = 16711935
	p3 = base.I32_rotr(c1, int32(24))&p2 | base.I32_rotr(c1&p2, int32(8))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = p3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p3
	p4 = 0
	h3 = p4
	h4 = eb
	fy = ec
	h5 = p4
	goto O
ey:
	pS = e + 8
	if o4 == 0 {
		goto ez
	}
	pT = 2
	pU = d + pT
	pV = g - pT
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h1 = int32(int64(Gk<<(uint(pS)%32)) + int64(hE))
	if 15 < uint32(e) {
		goto eA
	}
	pW = e + 16
	if pV == 0 {
		goto eB
	}
	pX = 3
	pY = d + pX
	pZ = g - pX
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	h2 = int32(int64(Gl<<(uint(pW)%32)) + int64(h1))
	if 7 < uint32(e) {
		goto eC
	}
	p0 = e + 24
	if pZ == 0 {
		goto eD
	}
	p1 = 4
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	eb = d + p1
	ec = g - p1
	c1 = int32(int64(Gm<<(uint(p0)%32)) + int64(h2))
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ea
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pQ != 0 {
		goto eE
	}
eF:
	pR = 0
	if hY&512 == pR {
		goto at
	}
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Gh&4 == 0 {
		goto at
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(ea)
	Gi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Gj = Fn13881(m, Gi, i+12, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Gj
at:
	C4 = pR
	C5 = hZ
	C6 = h0
	C7 = 0
	goto af
au:
	if fx == 0 {
		goto eG
	}
	pL = 1
	pM = c0 + pL
	pN = fx - pL
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	hX = int32(int64(Gf<<(uint(d9)%32)) + int64(hW))
	if 7 < uint32(d9) {
		goto eH
	}
	pO = d9 + 8
	if pN == 0 {
		goto eI
	}
	pP = 2
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+1)))
	hY = hV
	hZ = c0 + pP
	h0 = fx - pP
	ea = int32(int64(Gg<<(uint(pO)%32)) + int64(hX))
	goto x
a8:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hU&1024 == 0 {
		goto eJ
	}
	if 15 < uint32(e) {
		hY = hU
		hZ = d
		h0 = g
		ea = h
		goto x
	}
	hV = hU
	d9 = e
	c0 = d
	hW = h
	fx = g
	goto au
y:
	hT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hT != 0 {
		goto eK
	}
eL:
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Gb&2 == 0 {
		goto av
	}
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Gc&4 == 0 {
		goto av
	}
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(d8)
	Gd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Ge = Fn13881(m, Gd, i+12, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Ge
av:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16184
	fw = 0
	pK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if pK&1024 != 0 {
		hV = pK
		d9 = fw
		c0 = fu
		hW = fw
		fx = fv
		goto au
	}
	CZ = fu
	C0 = fw
	C1 = fv
	C2 = fw
	goto ag
aw:
	if ft == 0 {
		U = f
		V = l
		W = d7
		X = cZ
		Y = c
		Z = hR
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	pF = 1
	pG = cZ + pF
	pH = ft - pF
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	hS = int32(int64(F9<<(uint(d7)%32)) + int64(hR))
	if 7 < uint32(d7) {
		goto eM
	}
	pI = d7 + 8
	if pH == 0 {
		goto eN
	}
	pJ = 2
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+1)))
	fu = cZ + pJ
	fv = ft - pJ
	d8 = int32(int64(Ga<<(uint(pI)%32)) + int64(hS))
	goto y
a7:
	if 15 < uint32(e) {
		fu = d
		fv = g
		d8 = h
		goto y
	}
	d7 = e
	cZ = d
	ft = g
	hR = h
	goto aw
m:
	pD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pD != 0 {
		goto eO
	}
eP:
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if F5&2 == 0 {
		goto ax
	}
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if F6&4 == 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cY
	F7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	F8 = Fn13881(m, F7, i+12, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F8
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16183
	pE = 0
	d7 = pE
	cZ = d5
	ft = d6
	hR = pE
	goto aw
ay:
	if cX == 0 {
		U = f
		V = l
		W = bH
		X = bo
		Y = c
		Z = hN
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	pq = 1
	pr = bo + pq
	ps = cX - pq
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	hO = int32(int64(F1<<(uint(bH)%32)) + int64(hN))
	if 23 < uint32(bH) {
		goto eQ
	}
	pt = bH + 8
	if ps == 0 {
		goto eR
	}
	pu = 2
	pv = bo + pu
	pw = cX - pu
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	hP = int32(int64(F2<<(uint(pt)%32)) + int64(hO))
	if 15 < uint32(bH) {
		goto eS
	}
	px = bH + 16
	if pw == 0 {
		goto eT
	}
	py = 3
	pz = bo + py
	pA = cX - py
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	hQ = int32(int64(F3<<(uint(px)%32)) + int64(hP))
	if 7 < uint32(bH) {
		goto eU
	}
	pB = bH + 24
	if pA == 0 {
		goto eV
	}
	pC = 4
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+3)))
	d5 = bo + pC
	d6 = cX - pC
	cY = int32(int64(F4<<(uint(pB)%32)) + int64(hQ))
	goto m
a6:
	if 31 < uint32(e) {
		d5 = d
		d6 = g
		cY = h
		goto m
	}
	bH = e
	bo = d
	cX = g
	hN = h
	goto ay
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bn
	if bn&255 != 8 {
		goto eW
	}
	if bn&57344 != 0 {
		goto eX
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pn != 0 {
		goto eY
	}
eZ:
	if bn&512 == 0 {
		goto az
	}
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if FX&4 == 0 {
		goto az
	}
	po = 8
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(po)
	FY = int32(uint32(bn) >> (uint(po) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(FY)
	FZ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	F0 = Fn13881(m, FZ, i+12, 2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F0
az:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16182
	pp = 0
	bH = pp
	bo = d3
	cX = d4
	hN = pp
	goto ay
e0:
	if o7 == 0 {
		goto e1
	}
	pm = 2
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	fs = e | 16
	d3 = d + pm
	d4 = g - pm
	bn = int32(int64(FU<<(uint(hF)%32)) + int64(hG))
	goto z
a4:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hH == 0 {
		goto dU
	}
	if 16 <= uint32(e) {
		d2 = e
		cm = d
		cn = g
		bm = h
		goto aA
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	hI = e + 8
	o8 = 1
	o9 = d + o8
	pa = g - o8
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hJ = int32(int64(FL<<(uint(e)%32)) + int64(h))
	if 7 < uint32(e) {
		goto e2
	}
	if pa == 0 {
		goto e3
	}
	pb = 2
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	d2 = e | 16
	cm = d + pb
	cn = g - pb
	bm = int32(int64(FM<<(uint(hI)%32)) + int64(hJ))
aA:
	pc = 0
	if base.B2i32(hH&2 == pc)|base.B2i32(bm != 35615) == pc {
		goto e4
	}
	pf = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if pf != 0 {
		goto e5
	}
e6:
	pg = 8
	FQ = base.I32_rem_u_s(bm<<(uint(pg)%32)&65280+int32(uint32(bm)>>(uint(pg)%32)), int32(31))
	ph = 0
	if base.B2i32(FQ == ph)&(hH&1) == ph {
		goto e7
	}
	if bm&15 != 8 {
		goto e8
	}
	pi = int32(uint32(bm) >> 4)
	hK = pi & 15
	if uint32(hK) <= 7 {
		goto e9
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8674411
	FT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = d2 - 4
	s = cm
	p = FT
	t = cn
	u = pi
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
a5:
	if 16 <= uint32(e) {
		fs = e
		d3 = d
		d4 = g
		bn = h
		goto z
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	hF = e + 8
	o5 = 1
	o6 = d + o5
	o7 = g - o5
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hG = int32(int64(FK<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 7 {
		goto e0
	}
	fs = hF
	d3 = o6
	d4 = o7
	bn = hG
	goto z
a9:
	if 32 <= uint32(e) {
		eb = d
		ec = g
		c1 = h
		goto l
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	o2 = 1
	o3 = d + o2
	o4 = g - o2
	FJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hE = int32(int64(FJ<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 23 {
		goto ey
	}
	eb = o3
	ec = o4
	c1 = hE
	goto l
bb:
	if 14 <= uint32(e) {
		ip = e
		fC = d
		fD = g
		c5 = h
		goto w
	}
	if g == 0 {
		U = f
		V = l
		W = e
		X = d
		Y = c
		Z = h
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	hC = e + 8
	oZ = 1
	o0 = d + oZ
	o1 = g - oZ
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	hD = int32(int64(FI<<(uint(e)%32)) + int64(h))
	if uint32(e) <= 5 {
		goto eg
	}
	ip = hC
	fC = o0
	fD = o1
	c5 = hD
	goto w
bi:
	FH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = e
	bb = d
	od = FH
	b1 = g
	dS = h
	cV = o
	goto aa
bd:
	FG = *(*int32)(unsafe.Add(a, uint32(c)+116))
	jJ = e
	jK = d
	jL = g
	jM = h
	jN = FG
	dj = n
	goto ak
be:
	FF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	mm = f
	mn = l
	dF = e
	e0 = d
	bC = c
	dG = g
	g3 = h
	cf = FF
	mo = j
	mp = k
	mq = n
	mr = o
	ms = i
	A9 = F
	Ba = aj
	Bb = aJ
	Bc = P
	Bd = A
	mt = q
	Be = ak
	Bf = aK
	Bg = ap
	Bh = aL
	goto aj
bf:
	FE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	m2 = f
	m3 = l
	dK = e
	fc = d
	cg = c
	dL = g
	g7 = h
	ch = FE
	m4 = j
	m5 = k
	m6 = n
	m7 = o
	m8 = i
	B3 = F
	B4 = aj
	B5 = aJ
	B6 = P
	B7 = A
	m9 = q
	B8 = ak
	B9 = aK
	Ca = ap
	Cb = aL
	goto ai
e2:
	d2 = hI
	cm = o9
	cn = pa
	bm = hJ
	goto aA
e3:
	y = f
	H = l
	D = n
	L = hI
	N = o9
	z = c
	E = 0
	O = hJ
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
e4:
	FN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if FN == 0 {
		goto fb
	}
fc:
	fr = 0
	m.StepsLeft = b - 1
	pd = Fn13881(m, fr, fr, fr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pd
	FO = 35615
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(FO)
	m.StepsLeft = b - 1
	FP = Fn13881(m, pd, i+12, 2)
	a = m.M
	b = m.StepsLeft
	pe = 16181
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = pe
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = FP
	r = 0
	s = cm
	p = pe
	t = cn
	u = fr
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
fb:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 15
	goto fc
e5:
	*(*int32)(unsafe.Add(a, uint32(pf)+48)) = -1
	goto e6
e7:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8641611
	FR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = d2
	s = cm
	p = FR
	t = cn
	u = bm
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
e8:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8757682
	FS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = d2
	s = cm
	p = FS
	t = cn
	u = bm
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
fd:
	if hL == 0 {
		goto fe
	}
ff:
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = pk
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = int32(256) << (uint(hK) % 32)
	pl = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = pl
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = pl
	if bm&8192 != 0 {
		goto fg
	}
	hM = 16191
fh:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hM
	r = pk
	s = cm
	p = hM
	t = cn
	u = 0
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
e9:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pj = hK + 8
	if base.B2i32(hL == 0)|base.B2i32(uint32(pj) <= uint32(hL)) != 0 {
		goto fd
	}
	goto fa
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pj
	goto ff
fg:
	hM = 16189
	goto fh
e1:
	y = f
	H = l
	D = n
	L = hF
	N = o6
	z = c
	E = 0
	O = hG
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eW:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8757682
	FV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fs
	s = d3
	p = FV
	t = d4
	u = bn
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
eX:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8460332
	FW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fs
	s = d3
	p = FW
	t = d4
	u = bn
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
eY:
	*(*int32)(unsafe.Add(a, uint32(pn))) = int32(uint32(bn)>>8) & 1
	goto eZ
eQ:
	d5 = pr
	d6 = ps
	cY = hO
	goto m
eR:
	y = f
	H = l
	D = n
	L = pt
	N = pr
	z = c
	E = 0
	O = hO
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eS:
	d5 = pv
	d6 = pw
	cY = hP
	goto m
eT:
	y = f
	H = l
	D = n
	L = px
	N = pv
	z = c
	E = 0
	O = hP
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eU:
	d5 = pz
	d6 = pA
	cY = hQ
	goto m
eV:
	U = f
	V = l
	W = pB
	X = pz
	Y = c
	Z = hQ
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
eO:
	*(*int32)(unsafe.Add(a, uint32(pD)+4)) = cY
	goto eP
eM:
	fu = pG
	fv = pH
	d8 = hS
	goto y
eN:
	U = f
	V = l
	W = pI
	X = pG
	Y = c
	Z = hS
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
eK:
	*(*int32)(unsafe.Add(a, uint32(hT)+12)) = int32(uint32(d8) >> 8)
	*(*int32)(unsafe.Add(a, uint32(hT)+8)) = d8 & 255
	goto eL
eJ:
	CZ = d
	C0 = e
	C1 = g
	C2 = h
	goto ag
eG:
	y = f
	H = l
	D = n
	L = d9
	N = c0
	z = c
	E = 0
	O = hW
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eH:
	hY = hV
	hZ = pM
	h0 = pN
	ea = hX
	goto x
eI:
	U = f
	V = l
	W = pO
	X = pM
	Y = c
	Z = hX
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
eE:
	*(*int32)(unsafe.Add(a, uint32(pQ)+20)) = ea
	goto eF
ez:
	y = f
	H = l
	D = n
	L = pS
	N = o3
	z = c
	E = 0
	O = hE
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eA:
	eb = pU
	ec = pV
	c1 = h1
	goto l
eB:
	y = f
	H = l
	D = n
	L = pW
	N = pU
	z = c
	E = 0
	O = h1
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eC:
	eb = pY
	ec = pZ
	c1 = h2
	goto l
eD:
	U = f
	V = l
	W = p0
	X = pY
	Y = c
	Z = h2
	aa = j
	ab = k
	ac = n
	ad = o
	ae = i
	af = q
	goto c
ex:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fy
	*(*int32)(unsafe.Add(a, uint32(f))) = h4
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = h5
	Go = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Go + (q - fy)
	bi = i
	bj = 2
	goto j
er:
	if ed == 0 {
		U = f
		V = l
		W = b2
		X = c2
		Y = c
		Z = ee
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	p6 = 1
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	ia = b2 | 8
	ib = c2 + p6
	ic = ed - p6
	ef = int32(int64(Gq<<(uint(b2)%32)) + int64(ee))
	goto es
ev:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8704577
	ie = 16209
	goto as
eu:
	ie = 16196
	goto as
et:
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 21474836489
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 24990096
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 24992144
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16199
	if l != 6 {
		goto ew
	}
	p7 = 3
	y = f
	H = l
	D = n
	L = ia - p7
	N = ib
	z = c
	E = ic
	O = int32(uint32(ef) >> (uint(p7) % 32))
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
ej:
	y = f
	H = l
	D = n
	L = c3
	N = d
	z = c
	E = 0
	O = ig
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
ek:
	co = qa
	cp = qb
	cq = ii
	eg = ih
	goto q
el:
	y = f
	H = l
	D = n
	L = ih
	N = qa
	z = c
	E = 0
	O = ii
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
em:
	co = qd
	cp = qe
	cq = ik
	eg = ij
	goto q
en:
	y = f
	H = l
	D = n
	L = ij
	N = qd
	z = c
	E = 0
	O = ik
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eo:
	co = qg
	cp = qh
	cq = im
	eg = il
	goto q
ep:
	y = f
	H = l
	D = n
	L = il
	N = qg
	z = c
	E = 0
	O = im
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
eq:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8502709
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = eg
	s = co
	p = Gw
	t = cp
	u = cq
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
ei:
	if uint32(in) < uint32(c4) {
		goto fi
	}
	io = c4
fj:
	if uint32(io) < uint32(j) {
		goto fk
	}
	bI = j
fl:
	if bI == 0 {
		goto fm
	}
	if bI != 0 {
		goto fn
	}
fo:
	Gx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Gx - bI
	Gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = fA
	s = bI + eh
	p = Gy
	t = c4 - bI
	u = fB
	ag = j - bI
	ah = bI + k
	e = r
	d = s
	G = p
	g = t
	h = u
	j = ag
	k = ah
	goto a
fi:
	io = in
	goto fj
fk:
	bI = io
	goto fl
fm:
	y = f
	H = l
	D = n
	L = fA
	N = eh
	z = c
	E = c4
	O = fB
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
fn:
	base.MemoryCopy(m, k, eh, bI)
	goto fo
eh:
	y = f
	H = l
	D = n
	L = hC
	N = o0
	z = c
	E = 0
	O = hD
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
ef:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8500429
	GA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = qv
	s = fC
	p = GA
	t = fD
	u = qw
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
ed:
	if fE == 0 {
		U = f
		V = l
		W = c6
		X = ei
		Y = c
		Z = fF
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	qE = 1
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	qF = c6 | 8
	iu = ei + qE
	iv = fE - qE
	iw = int32(int64(GB<<(uint(c6)%32)) + int64(fF))
	goto ee
dV:
	sE = e
	sF = d
	sG = 0
	sH = g
	sI = h
	sJ = o
	goto ao
dW:
	ej = e
	c7 = g
	b3 = h
	c8 = d
	goto p
dX:
	ej = iz
	c7 = qO
	b3 = iA
	c8 = qN
	goto p
dY:
	y = f
	H = l
	D = n
	L = iz
	N = qN
	z = c
	E = 0
	O = iA
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
dZ:
	ej = iB
	c7 = qR
	b3 = iC
	c8 = qQ
	goto p
d0:
	y = f
	H = l
	D = n
	L = iB
	N = qQ
	z = c
	E = 0
	O = iC
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
d1:
	ej = iD
	c7 = qU
	b3 = iE
	c8 = qT
	goto p
d2:
	y = f
	H = l
	D = n
	L = iD
	N = qT
	z = c
	E = 0
	O = iE
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
d3:
	sy = iy
	sz = qW
	goto d9
d4:
	m.StepsLeft = b - 1
	GM = Fn13881(m, iF, cr, aW)
	a = m.M
	b = m.StepsLeft
	i6 = GM
	goto d8
d5:
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	iG = c9 + GN
	if 65520 < uint32(iG) {
		goto fp
	}
	iH = iG
fq:
	qX = iH + da
	qY = qX << 16
	if 65520 < uint32(qX) {
		goto fr
	}
	qZ = qY
fs:
	i5 = qZ | iH
	goto aq
fp:
	iH = iG - 65521
	goto fq
fr:
	qZ = qY + 983040
	goto fs
d6:
	if 16 <= uint32(aW) {
		goto ft
	}
	if aW == 0 {
		el = c9
		iW = da
		goto aB
	}
	rO = aW & 3
	if rO == 0 {
		goto fu
	}
	rP = aW
	iQ = cr
	rQ = c9
	rR = da
	rS = rO
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iR = 1
	rT = iQ + iR
	rU = rP - iR
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(iQ))))
	iS = rQ + Hl
	rV = iS + rR
	rW = rS - iR
	if rW != 0 {
		rP = rU
		iQ = rT
		rQ = iS
		rR = rV
		rS = rW
		goto fv
	}
	rX = rU
	rY = rT
	iT = iS
	iU = rV
fw:
	if uint32(aW) < 4 {
		el = iT
		iW = iU
		goto aB
	}
	rZ = rX
	dc = rY
	r0 = iT
	r1 = iU
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	r2 = r0 + Hm
	Hn = int32(*(*uint8)(unsafe.Add(a, uint32(dc+1))))
	r3 = r2 + Hn
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(dc+2))))
	r4 = r3 + Ho
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(dc+3))))
	iV = r4 + Hp
	r5 = iV + (r4 + (r3 + (r2 + r1)))
	r6 = 4
	r7 = rZ - r6
	if r7 != 0 {
		rZ = r7
		dc = dc + r6
		r0 = iV
		r1 = r5
		goto fx
	}
	el = iV
	iW = r5
aB:
	r8 = 65521
	Hq = base.I32_rem_u_s(iW, r8)
	if 65520 < uint32(el) {
		goto fy
	}
	r9 = el
fz:
	i5 = Hq<<16 | r9
	goto aq
aC:
	sw = sv<<16 | su
	goto d7
A:
	st = 65521
	Hw = base.I32_rem_u_s(i4, st)
	Hx = base.I32_rem_u_s(i3, st)
	su = Hx
	sv = Hw
	goto aC
aD:
	if uint32(ek) < 4 {
		i3 = i0
		i4 = i1
		goto A
	}
	sk = si
	dd = sj
	sl = i0
	sm = i1
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	sn = sl + Hs
	Ht = int32(*(*uint8)(unsafe.Add(a, uint32(dd+1))))
	so = sn + Ht
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(dd+2))))
	sp = so + Hu
	Hv = int32(*(*uint8)(unsafe.Add(a, uint32(dd+3))))
	i2 = sp + Hv
	sq = i2 + (sp + (so + (sn + sm)))
	sr = 4
	ss = sk - sr
	if ss != 0 {
		sk = ss
		dd = dd + sr
		sl = i2
		sm = sq
		goto fA
	}
	i3 = i2
	i4 = sq
	goto A
fB:
	sa = ek
	iX = iN
	sb = iO
	sc = iP
	sd = rN
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iY = 1
	se = iX + iY
	sf = sa - iY
	Hr = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	iZ = sb + Hr
	sg = iZ + sc
	sh = sd - iY
	if sh != 0 {
		sa = sf
		iX = se
		sb = iZ
		sc = sg
		sd = sh
		goto fC
	}
	si = sf
	sj = se
	i0 = iZ
	i1 = sg
	goto aD
ft:
	if 5552 <= uint32(aW) {
		goto fD
	}
	ro = cr
	rp = aW
	rq = c9
	rr = da
fE:
	aq = ro
	rs = rp
	rt = rq
	ru = rr
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G5 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	rv = rt + G5
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	rw = rv + G6
	G7 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+2))))
	rx = rw + G7
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	ry = rx + G8
	G9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	rz = ry + G9
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	rA = rz + Ha
	Hb = int32(*(*uint8)(unsafe.Add(a, uint32(aq+6))))
	rB = rA + Hb
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(aq+7))))
	rC = rB + Hc
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(aq+8))))
	rD = rC + Hd
	He = int32(*(*uint8)(unsafe.Add(a, uint32(aq+9))))
	rE = rD + He
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(aq+10))))
	rF = rE + Hf
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(aq+11))))
	rG = rF + Hg
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(aq+12))))
	rH = rG + Hh
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(aq+13))))
	rI = rH + Hi
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(aq+14))))
	rJ = rI + Hj
	rK = 15
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+rK))))
	fI = rJ + Hk
	iM = rv + ru + rw + rx + ry + rz + rA + rB + rC + rD + rE + rF + rG + rH + rI + rJ + fI
	rL = 16
	rM = aq + rL
	fJ = rs - rL
	if uint32(rK) < uint32(fJ) {
		aq = rM
		rs = fJ
		rt = fI
		ru = iM
		goto fF
	}
	if fJ == 0 {
		i3 = fI
		i4 = iM
		goto A
	}
	iN = rM
	ek = fJ
	iO = fI
	iP = iM
fG:
	rN = ek & 3
	if rN != 0 {
		goto fB
	}
	si = ek
	sj = iN
	i0 = iO
	i1 = iP
	goto aD
fD:
	iI = cr
	q0 = aW
	q1 = c9
	q2 = da
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = q1
	q4 = q2
	iJ = 0
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = iI + iJ
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	q5 = q3 + GO
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	q6 = q5 + GP
	GQ = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2))))
	q7 = q6 + GQ
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(aM+3))))
	q8 = q7 + GR
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(aM+4))))
	q9 = q8 + GS
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(aM+5))))
	ra = q9 + GT
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(aM+6))))
	rb = ra + GU
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(aM+7))))
	rc = rb + GV
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(aM+8))))
	rd = rc + GW
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(aM+9))))
	re = rd + GX
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(aM+10))))
	rf = re + GY
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM+11))))
	rg = rf + GZ
	G1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+12))))
	rh = rg + G1
	G2 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+13))))
	ri = rh + G2
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+14))))
	rj = ri + G3
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(aM+15))))
	iK = rj + G4
	rk = q5 + q4 + q6 + q7 + q8 + q9 + ra + rb + rc + rd + re + rf + rg + rh + ri + rj + iK
	rl = iJ + 16
	if rl != 5552 {
		q3 = iK
		q4 = rk
		iJ = rl
		goto fI
	}
	rm = 65521
	fG = base.I32_rem_u_s(rk, rm)
	fH = base.I32_rem_u_s(iK, rm)
	rn = 5552
	iL = iI + rn
	db = q0 - rn
	if 5551 < uint32(db) {
		iI = iL
		q0 = db
		q1 = fH
		q2 = fG
		goto fH
	}
	if db == 0 {
		su = fH
		sv = fG
		goto aC
	}
	if uint32(db) < 16 {
		iN = iL
		ek = db
		iO = fH
		iP = fG
		goto fG
	}
	ro = iL
	rp = db
	rq = fH
	rr = fG
	goto fE
fu:
	rX = aW
	rY = cr
	iT = c9
	iU = da
	goto fw
fy:
	r9 = el - r8
	goto fz
ea:
	sB = b3
	goto eb
dk:
	sK = 3
	sL = cs & sK
	if sL != sK {
		goto fJ
	}
	jd = cs
fK:
	if uint32(cs) <= 15 {
		goto fL
	}
fM:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 19
	goto dl
fJ:
	jb = cs<<1 + 24989792
	sM = 0
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HB = int32(*(*uint16)(unsafe.Add(a, uint32(jb))))
	sN = 1
	HC = 0
	*(*uint16)(unsafe.Add(a, uint32(F+HB<<(uint(sN)%32)))) = uint16(HC)
	jc = sM + sN
	if sL^jc != 3 {
		jb = jb + 2
		sM = jc
		goto fN
	}
	jd = cs + jc
	goto fK
fL:
	sO = jd - 19
	de = jd<<1 + 24989792
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HD = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	fK = 1
	fL = 0
	*(*uint16)(unsafe.Add(a, uint32(F+HD<<(uint(fK)%32)))) = uint16(fL)
	HE = int32(*(*uint16)(unsafe.Add(a, uint32(de+2))))
	*(*uint16)(unsafe.Add(a, uint32(F+HE<<(uint(fK)%32)))) = uint16(fL)
	sP = 4
	HF = int32(*(*uint16)(unsafe.Add(a, uint32(de+sP))))
	*(*uint16)(unsafe.Add(a, uint32(F+HF<<(uint(fK)%32)))) = uint16(fL)
	HG = int32(*(*uint16)(unsafe.Add(a, uint32(de+6))))
	*(*uint16)(unsafe.Add(a, uint32(F+HG<<(uint(fK)%32)))) = uint16(fL)
	sQ = sO + sP
	if sQ != 0 {
		sO = sQ
		de = de + 8
		goto fO
	}
	goto fM
fP:
	if al != 0 {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16198
	um = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = um
	jJ = i7
	jK = i8
	jL = i9
	jM = ja
	jN = je
	dj = um
	goto ak
d:
	goto fP
aE:
	*(*int32)(unsafe.Add(a, uint32(ak))) = ul
	al = 0
	goto d
do:
	aX = 0
	HW = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	if HW != 0 {
		goto fR
	}
	HX = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	if HX != 0 {
		goto fS
	}
	HY = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	if HY != 0 {
		goto fT
	}
	HZ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	if HZ != 0 {
		goto fU
	}
	H0 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	if H0 != 0 {
		goto fV
	}
	H1 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	if H1 != 0 {
		goto fW
	}
	H2 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	if H2 != 0 {
		goto fX
	}
	H3 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	if H3 != 0 {
		goto fY
	}
	H4 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	if H4 != 0 {
		goto fZ
	}
	H5 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	if H5 != 0 {
		goto f0
	}
	H6 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	if H6 != 0 {
		goto f1
	}
	H7 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	if H7 != 0 {
		goto f2
	}
	H8 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	if H8 != 0 {
		goto f3
	}
	H9 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if H9 != 0 {
		goto f4
	}
	jj = *(*int32)(unsafe.Add(a, uint32(A)))
	s2 = 4
	*(*int32)(unsafe.Add(a, uint32(A))) = jj + s2
	s3 = 320
	*(*uint16)(unsafe.Add(a, uint32(jj))) = uint16(s3)
	s4 = 0
	*(*uint16)(unsafe.Add(a, uint32(jj)+2)) = uint16(s4)
	jk = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = jk + s2
	*(*uint16)(unsafe.Add(a, uint32(jk)+2)) = uint16(s4)
	*(*uint16)(unsafe.Add(a, uint32(jk))) = uint16(s3)
	ul = 1
	goto aE
fR:
	ar = 14
	aY = aX
	goto i
fS:
	ar = 13
	aY = aX
	goto i
fT:
	ar = 12
	aY = aX
	goto i
fU:
	ar = 11
	aY = aX
	goto i
fV:
	ar = 10
	aY = aX
	goto i
fW:
	ar = 9
	aY = aX
	goto i
fX:
	ar = 8
	aY = aX
	goto i
fY:
	ar = 7
	aY = aX
	goto i
fZ:
	ar = 6
	aY = aX
	goto i
f0:
	ar = 5
	aY = aX
	goto i
f1:
	ar = 4
	aY = aX
	goto i
f2:
	ar = 3
	aY = aX
	goto i
f3:
	ar = 2
	aY = aX
	goto i
f4:
	ji = 1
	em = ji
	s7 = ji
	jo = aX
	bJ = ji
	s8 = 0
	goto dv
dp:
	jl = s0
	goto dq
dt:
	s6 = jl
	goto du
dw:
	tA = base.B2i32(tz != jo)
	goto dx
dz:
	jp = 1
	tP = v + tO<<(uint(jp)%32)
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(tP))))
	Ic = tQ + jp
	*(*uint16)(unsafe.Add(a, uint32(tP))) = uint16(Ic)
	*(*uint16)(unsafe.Add(a, uint32(P+tQ<<(uint(jp)%32)))) = uint16(fQ)
	goto dA
dB:
	fR = 1
	tS = v + tR<<(uint(fR)%32)
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(tS))))
	Id = tT + fR
	*(*uint16)(unsafe.Add(a, uint32(tS))) = uint16(Id)
	Ie = fQ + fR
	*(*uint16)(unsafe.Add(a, uint32(P+tT<<(uint(fR)%32)))) = uint16(Ie)
	goto dC
dG:
	if 9 < uint32(bJ) {
		al = 1
		goto d
	}
	dh = bc
	fT = 24989968
	fU = 24990032
	fV = 1
	fW = bc
	goto v
dF:
	if 9 < uint32(bJ) {
		al = 1
		goto d
	}
	dh = 257
	fT = 24989840
	fU = 24989904
	fV = bc
	fW = 1
	goto v
dE:
	dh = 20
	fT = bc
	fU = bc
	fV = bc
	fW = bc
	goto v
f5:
	if cu != 0 {
		goto f6
	}
f7:
	Iq = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Iq + js<<2
	ul = bJ
	goto aE
dI:
	ju = 0
	jv = 96
	goto an
dL:
	cu = (di-jz)&eo + di
	goto dM
dN:
	if em == ct {
		goto f5
	}
	ub = 1
	Ik = int32(*(*uint16)(unsafe.Add(a, uint32(P+f0<<(uint(ub)%32)))))
	Il = int32(*(*uint16)(unsafe.Add(a, uint32(F+Ik<<(uint(ub)%32)))))
	bK = Il
	goto dO
dP:
	eq = en
	goto dQ
dR:
	jB = bK
	ue = ud
	jC = df + -32 + bK<<1
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Im = int32(*(*uint16)(unsafe.Add(a, uint32(jC))))
	uf = ue - Im
	if 0 < uf {
		goto f9
	}
	jD = jB - eq
ga:
	ui = int32(1) << (uint(jD) % 32)
	jE = jD
	goto dS
f9:
	ug = 1
	uh = jB + ug
	if uint32(uh) < uint32(em) {
		jB = uh
		ue = uf << (uint(ug) % 32)
		jC = jC + 2
		goto f8
	}
	jD = em - eq
	goto ga
f6:
	jI = fX + cu<<2
	Io = 0
	*(*uint16)(unsafe.Add(a, uint32(jI)+2)) = uint16(Io)
	*(*uint8)(unsafe.Add(a, uint32(jI)+1)) = uint8(jx)
	Ip = 64
	*(*uint8)(unsafe.Add(a, uint32(jI))) = uint8(Ip)
	goto f7
fQ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8460307
	Ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = i7
	s = i8
	p = Ir
	t = i9
	u = ja
	Q = al
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
cH:
	un = -1
	It = *(*int32)(unsafe.Add(a, uint32(c)+96))
	uo = int32(int64(un<<(uint(It)%32)) ^ int64(un))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	er = jJ
	f1 = jK
	es = jL
	f2 = jM
	bM = jN
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	up = f2 & uo
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(jP+up<<2)+1)))
	if uint32(uq) <= uint32(er) {
		goto gc
	}
	jQ = f1
	jR = es
	jS = f2
	jT = er
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jR == 0 {
		goto b4
	}
	Iu = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	ur = 1
	us = jQ + ur
	ut = jR - ur
	jU = jT + 8
	jV = int32(int64(jS) + int64(Iu<<(uint(jT)%32)))
	uu = jV & uo
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(jP+uu<<2)+1)))
	if uint32(jU) < uint32(uv) {
		jQ = us
		jR = ut
		jS = jV
		jT = jU
		goto gd
	}
	b5 = us
	b6 = ut
	b7 = jV
	bk = jU
	bd = uv
	uw = uu
ge:
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(jP+uw<<2)+2)))
	if uint32(jW) <= 15 {
		goto gf
	}
	switch jW - 16 {
	case 0:
		goto gg
	case 1:
		goto gh
	default:
	}
	uT = bd + 7
	if uint32(bk) < uint32(uT) {
		goto gi
	}
	uY = b5
	uZ = b6
	u0 = b7
	u1 = bk
gj:
	u2 = 7
	u3 = int32(uint32(u0) >> (uint(bd) % 32))
	u4 = uY
	u5 = u1 - bd - u2
	u6 = uZ
	u7 = int32(uint32(u3) >> (uint(u2) % 32))
	u8 = u3&127 + 11
gk:
	ka = u4
	kb = u5
	kc = u6
	kd = u7
	dk = u8
	dl = 0
gl:
	if uint32(jO) < uint32(bM+dk) {
		goto bX
	}
	ke = dk & 3
	if ke == 0 {
		goto gm
	}
	kf = F + bM<<1
	u9 = ke
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(kf))) = uint16(dl)
	va = u9 - 1
	if va != 0 {
		kf = kf + 2
		u9 = va
		goto gn
	}
	vb = dk & 252
	f9 = ke + bM
gp:
	if 4 <= uint32(dk) {
		goto gq
	}
	kg = f9
gr:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = kg
	kh = ka
	ki = kb
	kj = kc
	kk = kd
	kl = kg
gs:
	if uint32(kl) < uint32(jO) {
		er = ki
		f1 = kh
		es = kj
		f2 = kk
		bM = kl
		goto gb
	}
	dn = ki
	do = kh
	dp = kj
	dq = kk
	goto cI
gc:
	b5 = f1
	b6 = es
	b7 = f2
	bk = er
	bd = uq
	uw = up
	goto ge
gf:
	ux = 1
	uy = bM + ux
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = uy
	*(*uint16)(unsafe.Add(a, uint32(F+bM<<(uint(ux)%32)))) = uint16(jW)
	kh = b5
	ki = bk - bd
	kj = b6
	kk = int32(uint32(b7) >> (uint(bd) % 32))
	kl = uy
	goto gs
gh:
	uJ = bd + 3
	if uint32(bk) < uint32(uJ) {
		goto gt
	}
	uO = b5
	uP = b6
	uQ = b7
	uR = bk
gu:
	j6 = 3
	uS = int32(uint32(uQ) >> (uint(bd) % 32))
	u4 = uO
	u5 = uR - bd - j6
	u6 = uP
	u7 = int32(uint32(uS) >> (uint(j6) % 32))
	u8 = uS&7 + j6
	goto gk
gg:
	uz = bd + 2
	if uint32(bk) < uint32(uz) {
		goto gv
	}
	j0 = b5
	j1 = b6
	uE = b7
	uF = bk
gw:
	uG = uF - bd
	j2 = int32(uint32(uE) >> (uint(bd) % 32))
	if bM == 0 {
		goto gx
	}
	uH = 2
	uI = 3
	Ix = int32(*(*uint16)(unsafe.Add(a, uint32(aL+bM<<1))))
	ka = j0
	kb = uG - uH
	kc = j1
	kd = int32(uint32(j2) >> (uint(uH) % 32))
	dk = j2&uI + uI
	dl = Ix
	goto gl
gv:
	f3 = b5
	jX = b6
	jY = b7
	f4 = bk
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jX == 0 {
		nN = f3
		nO = jY
		nP = f4
		goto t
	}
	uA = 1
	uB = jX - uA
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	uC = int32(int64(Iv<<(uint(f4)%32)) + int64(jY))
	uD = f3 + uA
	jZ = f4 + 8
	if uint32(jZ) < uint32(uz) {
		f3 = uD
		jX = uB
		jY = uC
		f4 = jZ
		goto gy
	}
	j0 = uD
	j1 = uB
	uE = uC
	uF = jZ
	goto gw
gx:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8470208
	Iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = uG
	s = j0
	p = Iw
	t = j1
	u = j2
	Q = dj
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
gt:
	f5 = b5
	j3 = b6
	j4 = b7
	f6 = bk
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j3 == 0 {
		nN = f5
		nO = j4
		nP = f6
		goto t
	}
	uK = 1
	uL = j3 - uK
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	uM = int32(int64(Iy<<(uint(f6)%32)) + int64(j4))
	uN = f5 + uK
	j5 = f6 + 8
	if uint32(j5) < uint32(uJ) {
		f5 = uN
		j3 = uL
		j4 = uM
		f6 = j5
		goto gz
	}
	uO = uN
	uP = uL
	uQ = uM
	uR = j5
	goto gu
gi:
	f7 = b5
	j7 = b6
	j8 = b7
	f8 = bk
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j7 == 0 {
		nN = f7
		nO = j8
		nP = f8
		goto t
	}
	uU = 1
	uV = j7 - uU
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	uW = int32(int64(Iz<<(uint(f8)%32)) + int64(j8))
	uX = f7 + uU
	j9 = f8 + 8
	if uint32(j9) < uint32(uT) {
		f7 = uX
		j7 = uV
		j8 = uW
		f8 = j9
		goto gA
	}
	uY = uX
	uZ = uV
	u0 = uW
	u1 = j9
	goto gj
gm:
	vb = dk
	f9 = bM
	goto gp
gq:
	dm = c + f9<<1
	vc = vb
	vd = f9
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint16)(unsafe.Add(a, uint32(dm+130))) = uint16(dl)
	*(*uint16)(unsafe.Add(a, uint32(dm+128))) = uint16(dl)
	*(*uint16)(unsafe.Add(a, uint32(dm+126))) = uint16(dl)
	*(*uint16)(unsafe.Add(a, uint32(dm+124))) = uint16(dl)
	ve = 4
	vf = vd + ve
	vg = vc - ve
	if vg != 0 {
		dm = dm + 8
		vc = vg
		vd = vf
		goto gB
	}
	kg = vf
	goto gr
cJ:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8640731
	IB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = dn
	s = do
	p = IB
	t = dp
	u = dq
	Q = dj
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
aF:
	aQ = -1
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if 2 < uint32(gc) {
		am = aQ
		goto e
	}
	vC = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	vD = (4-gc<<1)&65534 - vC
	if vD < 0 {
		am = aQ
		goto e
	}
	vE = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	vF = vD<<1 - vE
	if vF < 0 {
		am = aQ
		goto e
	}
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	vH = vF<<1 - vG
	if vH < 0 {
		am = aQ
		goto e
	}
	vI = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	vJ = vH<<1 - vI
	if vJ < 0 {
		am = aQ
		goto e
	}
	vK = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	vL = vJ<<1 - vK
	if vL < 0 {
		am = aQ
		goto e
	}
	vM = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	vN = vL<<1 - vM
	if vN < 0 {
		am = aQ
		goto e
	}
	vO = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	vP = vN<<1 - vO
	if vP < 0 {
		am = aQ
		goto e
	}
	vQ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	vR = vP<<1 - vQ
	if vR < 0 {
		am = aQ
		goto e
	}
	vS = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	vT = vR<<1 - vS
	if vT < 0 {
		am = aQ
		goto e
	}
	vU = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	vV = vT<<1 - vU
	if vV < 0 {
		am = aQ
		goto e
	}
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	vX = vV<<1 - vW
	if vX < 0 {
		am = aQ
		goto e
	}
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	vZ = vX<<1 - vY
	if vZ < 0 {
		am = aQ
		goto e
	}
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	v1 = vZ<<1 - v0
	if v1 < 0 {
		am = aQ
		goto e
	}
	v2 = v1 << 1
	if 0|vB != 0 {
		goto gC
	}
	v3 = 0
gD:
	if base.B2i32(uint32(v2) < uint32(kv))|v3 != 0 {
		am = aQ
		goto e
	}
	gd = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(gd)
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(gc)
	v4 = gc + vC
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(v4)
	v5 = v4 + vE
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(v5)
	v6 = v5 + vG
	*(*uint16)(unsafe.Add(a, uint32(w)+10)) = uint16(v6)
	v7 = v6 + vI
	*(*uint16)(unsafe.Add(a, uint32(w)+12)) = uint16(v7)
	v8 = v7 + vK
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(v8)
	v9 = v8 + vM
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(v9)
	wa = v9 + vO
	*(*uint16)(unsafe.Add(a, uint32(w)+18)) = uint16(wa)
	wb = wa + vQ
	*(*uint16)(unsafe.Add(a, uint32(w)+20)) = uint16(wb)
	wc = wb + vS
	*(*uint16)(unsafe.Add(a, uint32(w)+22)) = uint16(wc)
	wd = wc + vU
	*(*uint16)(unsafe.Add(a, uint32(w)+24)) = uint16(wd)
	we = wd + vW
	*(*uint16)(unsafe.Add(a, uint32(w)+26)) = uint16(we)
	wf = we + vY
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(wf)
	I7 = wf + v0
	*(*uint16)(unsafe.Add(a, uint32(w)+30)) = uint16(I7)
	if bL == gd {
		goto B
	}
	if bL != 1 {
		goto gE
	}
	ky = gd
gF:
	wm = int32(*(*uint16)(unsafe.Add(a, uint32(F+ky<<1))))
	if wm == 0 {
		goto B
	}
	kz = 1
	wn = w + wm<<(uint(kz)%32)
	wo = int32(*(*uint16)(unsafe.Add(a, uint32(wn))))
	Jb = wo + kz
	*(*uint16)(unsafe.Add(a, uint32(wn))) = uint16(Jb)
	*(*uint16)(unsafe.Add(a, uint32(P+wo<<(uint(kz)%32)))) = uint16(ky)
B:
	be = 0
	switch int32(1) {
	case 0:
		goto gG
	case 1:
		goto gH
	case 2:
		goto gI
	default:
		dt = be
		gh = be
		gi = be
		gj = be
		gk = be
	}
C:
	wp = 1
	wq = wp << (uint(bN) % 32)
	Jc = *(*int32)(unsafe.Add(a, uint32(A)))
	kA = 0
	wr = vA
	ws = kA
	eu = kA
	wt = bN
	wu = -1
	kB = wq
	gl = Jc
	wv = kA
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kC = int32(1) << (uint(wt) % 32)
	cv = wr
	ev = ws
	gm = wv
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ww = 1
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(P+gm<<(uint(ww)%32)))))
	if uint32(gn+ww) < uint32(dt) {
		kD = gn
		kE = 0
		goto aH
	}
	if uint32(gn) < uint32(dt) {
		goto gK
	}
	wx = (gn - dt) << 1
	Jd = int32(*(*uint16)(unsafe.Add(a, uint32(gh+wx))))
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(wx+gi))))
	kD = Jd
	kE = Je
aH:
	kF = 2
	kG = cv - eu
	kH = int32(-1) << (uint(kG) % 32)
	wy = kC
	ew = gl + (int32(uint32(ev)>>(uint(eu)%32))<<(uint(kF)%32) + int32(int64(kC)+int64(kH))<<(uint(kF)%32))
gL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(kE)
	*(*uint16)(unsafe.Add(a, uint32(ew+2))) = uint16(kD)
	*(*uint8)(unsafe.Add(a, uint32(ew+1))) = uint8(kG)
	wz = int32(int64(wy) + int64(kH))
	if wz != 0 {
		wy = wz
		ew = ew + kH<<(uint(kF)%32)
		goto gL
	}
	wA = 1
	du = wA << (uint(cv-wA) % 32)
gM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du&ev != 0 {
		du = int32(uint32(du) >> 1)
		goto gM
	}
	kI = 1
	wB = dr + -32 + cv<<(uint(kI)%32)
	Jf = int32(*(*uint16)(unsafe.Add(a, uint32(wB))))
	wC = Jf - kI
	*(*uint16)(unsafe.Add(a, uint32(wB))) = uint16(wC)
	if du != 0 {
		goto gN
	}
	cw = 0
gO:
	gp = gm + 1
	if wC&65535 == 0 {
		goto gP
	}
	bO = cv
gQ:
	if uint32(bO) <= uint32(bN) {
		cv = bO
		ev = cw
		gm = gp
		goto aG
	}
	kJ = cw & (wq - wp)
	if kJ == wu {
		cv = bO
		ev = cw
		gm = gp
		goto aG
	}
	if eu != 0 {
		goto gR
	}
	ex = bN
gS:
	wE = bO - ex
	wF = int32(1) << (uint(wE) % 32)
	if uint32(bO) < uint32(et) {
		goto gT
	}
	wK = wF
	kN = wE
gU:
	kO = wK + kB
	if gk&base.B2i32(852 < uint32(kO))|gj&base.B2i32(592 < uint32(kO)) != 0 {
		am = 1
		goto e
	}
	wL = *(*int32)(unsafe.Add(a, uint32(A)))
	kP = 2
	kQ = wL + kJ<<(uint(kP)%32)
	*(*uint8)(unsafe.Add(a, uint32(kQ)+1)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(kQ))) = uint8(kN)
	wM = gl + kC<<(uint(kP)%32)
	Jj = int32(uint32(wM-wL) >> (uint(kP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(kQ)+2)) = uint16(Jj)
	wr = bO
	ws = cw
	eu = ex
	wt = kN
	wu = kJ
	kB = kO
	gl = wM
	wv = gp
	goto gJ
g:
	if uint32(aP) < uint32(as) {
		goto gV
	}
	ks = as
gW:
	kt = dr + -32 | 2
	ku = 1
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I6 = int32(*(*uint16)(unsafe.Add(a, uint32(kt))))
	if I6 != 0 {
		gb = ku
		goto gY
	}
	vy = ku + 1
	if as != vy {
		kt = kt + 2
		ku = vy
		goto gX
	}
	gb = as
gY:
	if uint32(gb) < uint32(ks) {
		goto gZ
	}
	vz = gb
g0:
	et = as
	vA = gb
	kv = a1
	bN = vz
	vB = 1
	goto aF
cK:
	vi = bL & 3
	if 4 <= uint32(bL) {
		goto g1
	}
	vp = vh
g2:
	kn = F + vp<<1
	vq = vi
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IO = int32(*(*uint16)(unsafe.Add(a, uint32(kn))))
	ko = 1
	vr = dr + -32 + IO<<(uint(ko)%32)
	IP = int32(*(*uint16)(unsafe.Add(a, uint32(vr))))
	IQ = IP + ko
	*(*uint16)(unsafe.Add(a, uint32(vr))) = uint16(IQ)
	vs = vq - ko
	if vs != 0 {
		kn = kn + 2
		vq = vs
		goto g3
	}
g4:
	vt = *(*int32)(unsafe.Add(a, uint32(ak)))
	vu = int32(*(*uint16)(unsafe.Add(a, uint32(w)+62)))
	if vu == 0 {
		aZ = vt
		goto cL
	}
	aP = vt
	as = 15
	a1 = vu
	goto g
g1:
	ds = F
	vj = vh
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = dr + -32
	IC = int32(*(*uint16)(unsafe.Add(a, uint32(ds))))
	b8 = 1
	vk = ga + IC<<(uint(b8)%32)
	ID = int32(*(*uint16)(unsafe.Add(a, uint32(vk))))
	IE = ID + b8
	*(*uint16)(unsafe.Add(a, uint32(vk))) = uint16(IE)
	IF = int32(*(*uint16)(unsafe.Add(a, uint32(ds+2))))
	vl = IF<<(uint(b8)%32) + ga
	IG = int32(*(*uint16)(unsafe.Add(a, uint32(vl))))
	IH = IG + b8
	*(*uint16)(unsafe.Add(a, uint32(vl))) = uint16(IH)
	vm = 4
	II = int32(*(*uint16)(unsafe.Add(a, uint32(ds+vm))))
	vn = II<<(uint(b8)%32) + ga
	IJ = int32(*(*uint16)(unsafe.Add(a, uint32(vn))))
	IK = IJ + b8
	*(*uint16)(unsafe.Add(a, uint32(vn))) = uint16(IK)
	IL = int32(*(*uint16)(unsafe.Add(a, uint32(ds+6))))
	vo = IL<<(uint(b8)%32) + ga
	IM = int32(*(*uint16)(unsafe.Add(a, uint32(vo))))
	IN = IM + b8
	*(*uint16)(unsafe.Add(a, uint32(vo))) = uint16(IN)
	km = vj + vm
	if bL&-4 != km {
		ds = ds + 8
		vj = km
		goto g5
	}
	if vi == 0 {
		goto g4
	}
	vp = km
	goto g2
cM:
	aP = aZ
	as = 14
	a1 = a0
	goto g
cN:
	aP = aZ
	as = 13
	a1 = a0
	goto g
cO:
	aP = aZ
	as = 12
	a1 = a0
	goto g
cP:
	aP = aZ
	as = 11
	a1 = a0
	goto g
cQ:
	aP = aZ
	as = 10
	a1 = a0
	goto g
cR:
	aP = aZ
	as = 9
	a1 = a0
	goto g
cS:
	aP = aZ
	as = 8
	a1 = a0
	goto g
cT:
	aP = aZ
	as = 7
	a1 = a0
	goto g
cU:
	aP = aZ
	as = 6
	a1 = a0
	goto g
cV:
	aP = aZ
	as = 5
	a1 = a0
	goto g
cW:
	aP = aZ
	as = 4
	a1 = a0
	goto g
cX:
	aP = aZ
	as = 3
	a1 = a0
	goto g
cY:
	aP = aZ
	as = 2
	a1 = a0
	goto g
cZ:
	kp = 1
	et = kp
	vA = kp
	kv = a0
	bN = kp
	vB = 0
	goto aF
gV:
	ks = aP
	goto gW
gZ:
	vz = ks
	goto g0
gC:
	v3 = base.B2i32(v2 != kv)
	goto gD
gE:
	ge = F
	gf = gd
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(ge))))
	if wg != 0 {
		goto g7
	}
g8:
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(ge+2))))
	if wj != 0 {
		goto g9
	}
ha:
	kx = gf + 2
	if bL&-2 != kx {
		ge = ge + 4
		gf = kx
		goto g6
	}
	if bL&1 == 0 {
		goto B
	}
	ky = kx
	goto gF
g7:
	kw = 1
	wh = w + wg<<(uint(kw)%32)
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(wh))))
	I8 = wi + kw
	*(*uint16)(unsafe.Add(a, uint32(wh))) = uint16(I8)
	*(*uint16)(unsafe.Add(a, uint32(P+wi<<(uint(kw)%32)))) = uint16(gf)
	goto g8
g9:
	gg = 1
	wk = w + wj<<(uint(gg)%32)
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(wk))))
	I9 = wl + gg
	*(*uint16)(unsafe.Add(a, uint32(wk))) = uint16(I9)
	Ja = gf + gg
	*(*uint16)(unsafe.Add(a, uint32(P+wl<<(uint(gg)%32)))) = uint16(Ja)
	goto ha
gI:
	if 9 < uint32(bN) {
		am = 1
		goto e
	}
	dt = be
	gh = 24989968
	gi = 24990032
	gj = 1
	gk = be
	goto C
gH:
	if 9 < uint32(bN) {
		am = 1
		goto e
	}
	dt = 257
	gh = 24989840
	gi = 24989904
	gj = be
	gk = 1
	goto C
gG:
	dt = 20
	gh = be
	gi = be
	gj = be
	gk = be
	goto C
hb:
	if cw != 0 {
		goto hc
	}
hd:
	Jm = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Jm + kB<<2
	wN = bN
	goto c0
gK:
	kD = 0
	kE = 96
	goto aH
gN:
	cw = (du-kI)&ev + du
	goto gO
gP:
	if et == cv {
		goto hb
	}
	wD = 1
	Jg = int32(*(*uint16)(unsafe.Add(a, uint32(P+gp<<(uint(wD)%32)))))
	Jh = int32(*(*uint16)(unsafe.Add(a, uint32(F+Jg<<(uint(wD)%32)))))
	bO = Jh
	goto gQ
gR:
	ex = eu
	goto gS
gT:
	kK = bO
	wG = wF
	kL = dr + -32 + bO<<1
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ji = int32(*(*uint16)(unsafe.Add(a, uint32(kL))))
	wH = wG - Ji
	if 0 < wH {
		goto hf
	}
	kM = kK - ex
hg:
	wK = int32(1) << (uint(kM) % 32)
	kN = kM
	goto gU
hf:
	wI = 1
	wJ = kK + wI
	if uint32(wJ) < uint32(et) {
		kK = wJ
		wG = wH << (uint(wI) % 32)
		kL = kL + 2
		goto he
	}
	kM = et - ex
	goto hg
hc:
	kR = gl + cw<<2
	Jk = 0
	*(*uint16)(unsafe.Add(a, uint32(kR)+2)) = uint16(Jk)
	*(*uint8)(unsafe.Add(a, uint32(kR)+1)) = uint8(kG)
	Jl = 64
	*(*uint8)(unsafe.Add(a, uint32(kR))) = uint8(Jl)
	goto hd
c1:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8460279
	Jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = dn
	s = do
	p = Jn
	t = dp
	u = dq
	Q = am
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
aI:
	aS = -1
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(x)+34)))
	if 2 < uint32(gs) {
		an = aS
		goto f
	}
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+36)))
	xa = (4-gs<<1)&65534 - w9
	if xa < 0 {
		an = aS
		goto f
	}
	xb = int32(*(*uint16)(unsafe.Add(a, uint32(x)+38)))
	xc = xa<<1 - xb
	if xc < 0 {
		an = aS
		goto f
	}
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(x)+40)))
	xe = xc<<1 - xd
	if xe < 0 {
		an = aS
		goto f
	}
	xf = int32(*(*uint16)(unsafe.Add(a, uint32(x)+42)))
	xg = xe<<1 - xf
	if xg < 0 {
		an = aS
		goto f
	}
	xh = int32(*(*uint16)(unsafe.Add(a, uint32(x)+44)))
	xi = xg<<1 - xh
	if xi < 0 {
		an = aS
		goto f
	}
	xj = int32(*(*uint16)(unsafe.Add(a, uint32(x)+46)))
	xk = xi<<1 - xj
	if xk < 0 {
		an = aS
		goto f
	}
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(x)+48)))
	xm = xk<<1 - xl
	if xm < 0 {
		an = aS
		goto f
	}
	xn = int32(*(*uint16)(unsafe.Add(a, uint32(x)+50)))
	xo = xm<<1 - xn
	if xo < 0 {
		an = aS
		goto f
	}
	xp = int32(*(*uint16)(unsafe.Add(a, uint32(x)+52)))
	xq = xo<<1 - xp
	if xq < 0 {
		an = aS
		goto f
	}
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(x)+54)))
	xs = xq<<1 - xr
	if xs < 0 {
		an = aS
		goto f
	}
	xt = int32(*(*uint16)(unsafe.Add(a, uint32(x)+56)))
	xu = xs<<1 - xt
	if xu < 0 {
		an = aS
		goto f
	}
	xv = int32(*(*uint16)(unsafe.Add(a, uint32(x)+58)))
	xw = xu<<1 - xv
	if xw < 0 {
		an = aS
		goto f
	}
	xx = int32(*(*uint16)(unsafe.Add(a, uint32(x)+60)))
	xy = xw<<1 - xx
	if xy < 0 {
		an = aS
		goto f
	}
	xz = xy << 1
	if 0|w8 != 0 {
		goto hh
	}
	xA = 0
hi:
	if base.B2i32(uint32(xz) < uint32(k1))|xA != 0 {
		an = aS
		goto f
	}
	gt = 0
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(gt)
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(gs)
	xB = gs + w9
	*(*uint16)(unsafe.Add(a, uint32(x)+6)) = uint16(xB)
	xC = xB + xb
	*(*uint16)(unsafe.Add(a, uint32(x)+8)) = uint16(xC)
	xD = xC + xd
	*(*uint16)(unsafe.Add(a, uint32(x)+10)) = uint16(xD)
	xE = xD + xf
	*(*uint16)(unsafe.Add(a, uint32(x)+12)) = uint16(xE)
	xF = xE + xh
	*(*uint16)(unsafe.Add(a, uint32(x)+14)) = uint16(xF)
	xG = xF + xj
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(xG)
	xH = xG + xl
	*(*uint16)(unsafe.Add(a, uint32(x)+18)) = uint16(xH)
	xI = xH + xn
	*(*uint16)(unsafe.Add(a, uint32(x)+20)) = uint16(xI)
	xJ = xI + xp
	*(*uint16)(unsafe.Add(a, uint32(x)+22)) = uint16(xJ)
	xK = xJ + xr
	*(*uint16)(unsafe.Add(a, uint32(x)+24)) = uint16(xK)
	xL = xK + xt
	*(*uint16)(unsafe.Add(a, uint32(x)+26)) = uint16(xL)
	xM = xL + xv
	*(*uint16)(unsafe.Add(a, uint32(x)+28)) = uint16(xM)
	JV = xM + xx
	*(*uint16)(unsafe.Add(a, uint32(x)+30)) = uint16(JV)
	if b9 == gt {
		goto D
	}
	if b9 != 1 {
		goto hj
	}
	k4 = gt
hk:
	xT = int32(*(*uint16)(unsafe.Add(a, uint32(ey+k4<<1))))
	if xT == 0 {
		goto D
	}
	k5 = 1
	xU = x + xT<<(uint(k5)%32)
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(xU))))
	JZ = xV + k5
	*(*uint16)(unsafe.Add(a, uint32(xU))) = uint16(JZ)
	*(*uint16)(unsafe.Add(a, uint32(P+xV<<(uint(k5)%32)))) = uint16(k4)
D:
	bf = 0
	switch int32(2) {
	case 0:
		goto hl
	case 1:
		goto hm
	case 2:
		goto hn
	default:
		dx = bf
		gx = bf
		gy = bf
		gz = bf
		gA = bf
	}
E:
	xW = 1
	xX = xW << (uint(bP) % 32)
	J0 = *(*int32)(unsafe.Add(a, uint32(A)))
	k6 = 0
	xY = w7
	xZ = k6
	eA = k6
	x0 = bP
	x1 = -1
	k7 = xX
	gB = J0
	x2 = k6
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k8 = int32(1) << (uint(x0) % 32)
	cx = xY
	eB = xZ
	gC = x2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x3 = 1
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(P+gC<<(uint(x3)%32)))))
	if uint32(gD+x3) < uint32(dx) {
		k9 = gD
		la = 0
		goto aK
	}
	if uint32(gD) < uint32(dx) {
		goto hp
	}
	x4 = (gD - dx) << 1
	J1 = int32(*(*uint16)(unsafe.Add(a, uint32(gx+x4))))
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(x4+gy))))
	k9 = J1
	la = J2
aK:
	lb = 2
	lc = cx - eA
	ld = int32(-1) << (uint(lc) % 32)
	x5 = k8
	eC = gB + (int32(uint32(eB)>>(uint(eA)%32))<<(uint(lb)%32) + int32(int64(k8)+int64(ld))<<(uint(lb)%32))
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*uint8)(unsafe.Add(a, uint32(eC))) = uint8(la)
	*(*uint16)(unsafe.Add(a, uint32(eC+2))) = uint16(k9)
	*(*uint8)(unsafe.Add(a, uint32(eC+1))) = uint8(lc)
	x6 = int32(int64(x5) + int64(ld))
	if x6 != 0 {
		x5 = x6
		eC = eC + ld<<(uint(lb)%32)
		goto hq
	}
	x7 = 1
	dy = x7 << (uint(cx-x7) % 32)
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy&eB != 0 {
		dy = int32(uint32(dy) >> 1)
		goto hr
	}
	le = 1
	x8 = dv + -32 + cx<<(uint(le)%32)
	J3 = int32(*(*uint16)(unsafe.Add(a, uint32(x8))))
	x9 = J3 - le
	*(*uint16)(unsafe.Add(a, uint32(x8))) = uint16(x9)
	if dy != 0 {
		goto hs
	}
	cy = 0
ht:
	gE = gC + 1
	if x9&65535 == 0 {
		goto hu
	}
	bQ = cx
hv:
	if uint32(bQ) <= uint32(bP) {
		cx = bQ
		eB = cy
		gC = gE
		goto aJ
	}
	lf = cy & (xX - xW)
	if lf == x1 {
		cx = bQ
		eB = cy
		gC = gE
		goto aJ
	}
	if eA != 0 {
		goto hw
	}
	eD = bP
hx:
	yb = bQ - eD
	yc = int32(1) << (uint(yb) % 32)
	if uint32(bQ) < uint32(ez) {
		goto hy
	}
	yh = yc
	lj = yb
hz:
	lk = yh + k7
	if gA&base.B2i32(852 < uint32(lk))|gz&base.B2i32(592 < uint32(lk)) != 0 {
		an = 1
		goto f
	}
	yi = *(*int32)(unsafe.Add(a, uint32(A)))
	ll = 2
	lm = yi + lf<<(uint(ll)%32)
	*(*uint8)(unsafe.Add(a, uint32(lm)+1)) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(lm))) = uint8(lj)
	yj = gB + k8<<(uint(ll)%32)
	J7 = int32(uint32(yj-yi) >> (uint(ll) % 32))
	*(*uint16)(unsafe.Add(a, uint32(lm)+2)) = uint16(J7)
	xY = bQ
	xZ = cy
	eA = eD
	x0 = lj
	x1 = lf
	k7 = lk
	gB = yj
	x2 = gE
	goto ho
h:
	if uint32(aR) < uint32(at) {
		goto hA
	}
	kY = at
hB:
	kZ = dv + -32 | 2
	k0 = 1
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JU = int32(*(*uint16)(unsafe.Add(a, uint32(kZ))))
	if JU != 0 {
		gr = k0
		goto hD
	}
	w5 = k0 + 1
	if at != w5 {
		kZ = kZ + 2
		k0 = w5
		goto hC
	}
	gr = at
hD:
	if uint32(gr) < uint32(kY) {
		goto hE
	}
	w6 = gr
hF:
	ez = at
	w7 = gr
	k1 = a4
	bP = w6
	w8 = 1
	goto aI
c2:
	wP = b9 & 3
	if 4 <= uint32(b9) {
		goto hG
	}
	wW = wO
hH:
	kT = ey + wW<<1
	wX = wP
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	JC = int32(*(*uint16)(unsafe.Add(a, uint32(kT))))
	kU = 1
	wY = dv + -32 + JC<<(uint(kU)%32)
	JD = int32(*(*uint16)(unsafe.Add(a, uint32(wY))))
	JE = JD + kU
	*(*uint16)(unsafe.Add(a, uint32(wY))) = uint16(JE)
	wZ = wX - kU
	if wZ != 0 {
		kT = kT + 2
		wX = wZ
		goto hI
	}
hJ:
	w0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	w1 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+62)))
	if w1 == 0 {
		a2 = w0
		goto c3
	}
	aR = w0
	at = 15
	a4 = w1
	goto h
hG:
	dw = ey
	wQ = wO
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = dv + -32
	Jq = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	ca = 1
	wR = gq + Jq<<(uint(ca)%32)
	Jr = int32(*(*uint16)(unsafe.Add(a, uint32(wR))))
	Js = Jr + ca
	*(*uint16)(unsafe.Add(a, uint32(wR))) = uint16(Js)
	Jt = int32(*(*uint16)(unsafe.Add(a, uint32(dw+2))))
	wS = Jt<<(uint(ca)%32) + gq
	Ju = int32(*(*uint16)(unsafe.Add(a, uint32(wS))))
	Jv = Ju + ca
	*(*uint16)(unsafe.Add(a, uint32(wS))) = uint16(Jv)
	wT = 4
	Jw = int32(*(*uint16)(unsafe.Add(a, uint32(dw+wT))))
	wU = Jw<<(uint(ca)%32) + gq
	Jx = int32(*(*uint16)(unsafe.Add(a, uint32(wU))))
	Jy = Jx + ca
	*(*uint16)(unsafe.Add(a, uint32(wU))) = uint16(Jy)
	Jz = int32(*(*uint16)(unsafe.Add(a, uint32(dw+6))))
	wV = Jz<<(uint(ca)%32) + gq
	JA = int32(*(*uint16)(unsafe.Add(a, uint32(wV))))
	JB = JA + ca
	*(*uint16)(unsafe.Add(a, uint32(wV))) = uint16(JB)
	kS = wQ + wT
	if b9&-4 != kS {
		dw = dw + 8
		wQ = kS
		goto hK
	}
	if wP == 0 {
		goto hJ
	}
	wW = kS
	goto hH
c4:
	aR = a2
	at = 14
	a4 = a3
	goto h
c5:
	aR = a2
	at = 13
	a4 = a3
	goto h
c6:
	aR = a2
	at = 12
	a4 = a3
	goto h
c7:
	aR = a2
	at = 11
	a4 = a3
	goto h
c8:
	aR = a2
	at = 10
	a4 = a3
	goto h
c9:
	aR = a2
	at = 9
	a4 = a3
	goto h
da:
	aR = a2
	at = 8
	a4 = a3
	goto h
db:
	aR = a2
	at = 7
	a4 = a3
	goto h
dc:
	aR = a2
	at = 6
	a4 = a3
	goto h
dd:
	aR = a2
	at = 5
	a4 = a3
	goto h
de:
	aR = a2
	at = 4
	a4 = a3
	goto h
df:
	aR = a2
	at = 3
	a4 = a3
	goto h
dg:
	aR = a2
	at = 2
	a4 = a3
	goto h
dh:
	kV = 1
	ez = kV
	w7 = kV
	k1 = a3
	bP = kV
	w8 = 0
	goto aI
hA:
	kY = aR
	goto hB
hE:
	w6 = kY
	goto hF
hh:
	xA = base.B2i32(xz != k1)
	goto hi
hj:
	gu = ey
	gv = gt
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(gu))))
	if xN != 0 {
		goto hM
	}
hN:
	xQ = int32(*(*uint16)(unsafe.Add(a, uint32(gu+2))))
	if xQ != 0 {
		goto hO
	}
hP:
	k3 = gv + 2
	if b9&-2 != k3 {
		gu = gu + 4
		gv = k3
		goto hL
	}
	if b9&1 == 0 {
		goto D
	}
	k4 = k3
	goto hk
hM:
	k2 = 1
	xO = x + xN<<(uint(k2)%32)
	xP = int32(*(*uint16)(unsafe.Add(a, uint32(xO))))
	JW = xP + k2
	*(*uint16)(unsafe.Add(a, uint32(xO))) = uint16(JW)
	*(*uint16)(unsafe.Add(a, uint32(P+xP<<(uint(k2)%32)))) = uint16(gv)
	goto hN
hO:
	gw = 1
	xR = x + xQ<<(uint(gw)%32)
	xS = int32(*(*uint16)(unsafe.Add(a, uint32(xR))))
	JX = xS + gw
	*(*uint16)(unsafe.Add(a, uint32(xR))) = uint16(JX)
	JY = gv + gw
	*(*uint16)(unsafe.Add(a, uint32(P+xS<<(uint(gw)%32)))) = uint16(JY)
	goto hP
hn:
	if 9 < uint32(bP) {
		an = 1
		goto f
	}
	dx = bf
	gx = 24989968
	gy = 24990032
	gz = 1
	gA = bf
	goto E
hm:
	if 9 < uint32(bP) {
		an = 1
		goto f
	}
	dx = 257
	gx = 24989840
	gy = 24989904
	gz = bf
	gA = 1
	goto E
hl:
	dx = 20
	gx = bf
	gy = bf
	gz = bf
	gA = bf
	goto E
hQ:
	if cy != 0 {
		goto hR
	}
hS:
	Ka = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Ka + k7<<2
	yk = bP
	goto di
hp:
	k9 = 0
	la = 96
	goto aK
hs:
	cy = (dy-le)&eB + dy
	goto ht
hu:
	if ez == cx {
		goto hQ
	}
	ya = 1
	J4 = int32(*(*uint16)(unsafe.Add(a, uint32(P+gE<<(uint(ya)%32)))))
	J5 = int32(*(*uint16)(unsafe.Add(a, uint32(ey+J4<<(uint(ya)%32)))))
	bQ = J5
	goto hv
hw:
	eD = eA
	goto hx
hy:
	lg = bQ
	yd = yc
	lh = dv + -32 + bQ<<1
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J6 = int32(*(*uint16)(unsafe.Add(a, uint32(lh))))
	ye = yd - J6
	if 0 < ye {
		goto hU
	}
	li = lg - eD
hV:
	yh = int32(1) << (uint(li) % 32)
	lj = li
	goto hz
hU:
	yf = 1
	yg = lg + yf
	if uint32(yg) < uint32(ez) {
		lg = yg
		yd = ye << (uint(yf) % 32)
		lh = lh + 2
		goto hT
	}
	li = ez - eD
	goto hV
hR:
	ln = gB + cy<<2
	J8 = 0
	*(*uint16)(unsafe.Add(a, uint32(ln)+2)) = uint16(J8)
	*(*uint8)(unsafe.Add(a, uint32(ln)+1)) = uint8(lc)
	J9 = 64
	*(*uint8)(unsafe.Add(a, uint32(ln))) = uint8(J9)
	goto hS
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8460357
	Kb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = dn
	s = do
	p = Kb
	t = dp
	u = dq
	Q = an
	e = r
	d = s
	G = p
	g = t
	h = u
	n = Q
	goto a
cv:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(R))) = eE
	*(*int32)(unsafe.Add(a, uint32(S)+72)) = cz
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = eF
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	yq = bg & 7
	gF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gG = gF + lo
	yr = gG - 257
	ys = *(*int32)(unsafe.Add(a, uint32(R)))
	Kc = *(*int32)(unsafe.Add(a, uint32(R)+4))
	yt = ys + Kc - 5
	gH = -1
	Kd = *(*int32)(unsafe.Add(a, uint32(a6)+100))
	Ke = *(*int32)(unsafe.Add(a, uint32(a6)+96))
	cK = *(*int32)(unsafe.Add(a, uint32(a6)+64))
	yu = *(*int32)(unsafe.Add(a, uint32(a6)+52))
	yv = bg + yu
	yw = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	yx = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	Kf = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	Kg = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	Kh = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	T = gF
	eG = ys
	dz = Kf
	lp = Kg
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dz) <= 14 {
		goto hX
	}
	cc = eG
	lq = lp
	yy = dz
hY:
	yz = yx + lq&int32(int64(gH<<(uint(Ke)%32))^int64(gH))<<2
	yA = int32(*(*uint8)(unsafe.Add(a, uint32(yz)+1)))
	eH = yz
	bp = yy - yA
	bW = int32(uint32(lq) >> (uint(yA) % 32))
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if dA == 0 {
		goto h0
	}
	if dA&16 != 0 {
		goto h1
	}
	if dA&64 == 0 {
		goto h2
	}
	if dA&32 != 0 {
		yY = cc
		yZ = bp
		y0 = bW
		y1 = 16191
		goto h3
	}
	lB = cc
	lC = bp
	lD = bW
	lE = 8747114
aL:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = lE
	yY = lB
	yZ = lC
	y0 = lD
	y1 = 16209
h3:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = y1
	gX = T
	l4 = yY
	gY = yZ
	l5 = y0
aM:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = gX
	As = gY & 7
	*(*int32)(unsafe.Add(a, uint32(a6)+72)) = As
	At = l4 - int32(uint32(gY)>>3)
	*(*int32)(unsafe.Add(a, uint32(R))) = At
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = yr - gX + 257
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = yt - At + 5
	Au = -1
	*(*int32)(unsafe.Add(a, uint32(a6)+68)) = l5 & int32(int64(Au<<(uint(As)%32))^int64(Au))
	Av = *(*int32)(unsafe.Add(a, uint32(S)+72))
	Aw = *(*int32)(unsafe.Add(a, uint32(S)+68))
	Ax = *(*int32)(unsafe.Add(a, uint32(R)+4))
	Ay = *(*int32)(unsafe.Add(a, uint32(R)))
	Az = *(*int32)(unsafe.Add(a, uint32(R)+16))
	AA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Lp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if Lp != 16191 {
		ns = R
		nt = bR
		nu = Av
		nv = Ay
		hh = S
		nw = Ax
		nx = Aw
		ny = Az
		nz = AA
		nA = bT
		nB = a5
		nC = bU
		nD = cB
		nE = cC
		nF = cD
		nG = cE
		nH = cF
		nI = bV
		nJ = cG
		nK = cH
		nL = cI
		nM = cJ
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143]))) = -1
	Lq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = R
	aw = bR
	r = Av
	s = Ay
	ax = S
	p = Lq
	t = Ax
	u = Aw
	ag = Az
	ah = AA
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
hX:
	Ki = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+1)))
	cc = eG + 2
	lq = int32(int64(int32(int64(Ki<<(uint(dz)%32))+int64(lp))) + int64(Kj<<(uint(dz+8)%32)))
	yy = dz | 16
	goto hY
k:
	if uint32(yt) <= uint32(bz) {
		gX = bA
		l4 = bz
		gY = bY
		l5 = bZ
		goto aM
	}
	if uint32(bA) < uint32(yr) {
		T = bA
		eG = bz
		dz = bY
		lp = bZ
		goto hW
	}
	gX = bA
	l4 = bz
	gY = bY
	l5 = bZ
	goto aM
h4:
	Lo = int32(*(*uint8)(unsafe.Add(a, uint32(gT)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cO)+1)) = uint8(Lo)
	bz = bX
	bY = cM
	bZ = cN
	bA = cO + 2
	goto k
h5:
	Ak = T - eN
	Al = 0
	gV = Al
	Am = Al
h6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = gV + T
	l2 = Ak + gV
	Lj = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(lZ))) = uint8(Lj)
	An = 1
	Lk = int32(*(*uint8)(unsafe.Add(a, uint32(l2+An))))
	*(*uint8)(unsafe.Add(a, uint32(lZ+An))) = uint8(Lk)
	l3 = 2
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l3))))
	*(*uint8)(unsafe.Add(a, uint32(lZ+l3))) = uint8(Ll)
	Ao = 3
	eV = gV + Ao
	Ap = Am - Ao
	if uint32(l3) < uint32(bh+Ap) {
		gV = eV
		Am = Ap
		goto h6
	}
	gW = eV + T
	if eV == bh {
		bz = bX
		bY = cM
		bZ = cN
		bA = gW
		goto k
	}
	Aq = Ak + eV
	Lm = int32(*(*uint8)(unsafe.Add(a, uint32(Aq))))
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(Lm)
	Ar = gW + 1
	if eV != bh-2 {
		bz = bX
		bY = cM
		bZ = cN
		bA = Ar
		goto k
	}
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(Aq+1))))
	*(*uint8)(unsafe.Add(a, uint32(Ar))) = uint8(Ln)
	bz = bX
	bY = cM
	bZ = cN
	bA = gW + 2
	goto k
aN:
	if bg == 0 {
		goto h7
	}
	if uint32(bg) < uint32(aT) {
		goto h8
	}
	gQ = cK + (bg - aT)
	if uint32(bh) <= uint32(aT) {
		goto h9
	}
	zK = aT & 7
	if zK == 0 {
		goto ia
	}
	gR = 0
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+gR))))
	*(*uint8)(unsafe.Add(a, uint32(gR+T))) = uint8(KU)
	eR = gR + 1
	if zK != eR {
		gR = eR
		goto ib
	}
	zL = gQ + eR
	zM = aT - eR
	lQ = eR + T
ic:
	if 4294967288 < uint32(a5-(eM+gG+eK)+T) {
		eS = lQ
		goto F
	}
	bw = zL
	bx = lQ
	zN = zM
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(KV)
	zO = 1
	KW = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zO))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zO))) = uint8(KW)
	zP = 2
	KX = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zP))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zP))) = uint8(KX)
	zQ = 3
	KY = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zQ))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zQ))) = uint8(KY)
	zR = 4
	KZ = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zR))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zR))) = uint8(KZ)
	zS = 5
	K0 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zS))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zS))) = uint8(K0)
	zT = 6
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zT))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zT))) = uint8(K1)
	zU = 7
	K2 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+zU))))
	*(*uint8)(unsafe.Add(a, uint32(bx+zU))) = uint8(K2)
	lR = 8
	zV = bx + lR
	zW = zN - lR
	if zW != 0 {
		bw = bw + lR
		bx = zV
		zN = zW
		goto id
	}
	eS = zV
F:
	cd = eS - eN
	ce = eS
	by = bh - aT
n:
	if uint32(by) < 3 {
		gT = cd
		cO = ce
		gU = by
		goto aO
	}
	gS = 3
	zX = by - gS
	zY = base.I32_div_u_s(zX, gS)
	if zY&gS != gS {
		goto ie
	}
	lT = cd
	lU = ce
	lV = by
ig:
	if uint32(zX) < 9 {
		gT = lT
		cO = lU
		gU = lV
		goto aO
	}
	a7 = lT
	a8 = lU
	z7 = lV
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(K6)
	z8 = 1
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+z8))))
	*(*uint8)(unsafe.Add(a, uint32(a8+z8))) = uint8(K7)
	lW = 2
	K8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+lW))))
	*(*uint8)(unsafe.Add(a, uint32(a8+lW))) = uint8(K8)
	z9 = 3
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(a7+z9))))
	*(*uint8)(unsafe.Add(a, uint32(a8+z9))) = uint8(K9)
	Aa = 4
	La = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Aa))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Aa))) = uint8(La)
	Ab = 5
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ab))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ab))) = uint8(Lb)
	Ac = 6
	Lc = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ac))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ac))) = uint8(Lc)
	Ad = 7
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ad))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ad))) = uint8(Ld)
	Ae = 8
	Le = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ae))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ae))) = uint8(Le)
	Af = 9
	Lf = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Af))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Af))) = uint8(Lf)
	Ag = 10
	Lg = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ag))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ag))) = uint8(Lg)
	Ah = 11
	Lh = int32(*(*uint8)(unsafe.Add(a, uint32(a7+Ah))))
	*(*uint8)(unsafe.Add(a, uint32(a8+Ah))) = uint8(Lh)
	lX = 12
	Ai = a8 + lX
	Aj = a7 + lX
	lY = z7 - lX
	if uint32(lW) < uint32(lY) {
		a7 = Aj
		a8 = Ai
		z7 = lY
		goto ih
	}
	gT = Aj
	cO = Ai
	gU = lY
aO:
	if gU == 0 {
		bz = bX
		bY = cM
		bZ = cN
		bA = cO
		goto k
	}
	Li = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(Li)
	if gU == 2 {
		goto h4
	}
	bz = bX
	bY = cM
	bZ = cN
	bA = cO + 1
	goto k
aP:
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(yU)+2)))
	eL = yT & 15
	if uint32(eL) <= uint32(dC) {
		goto ii
	}
	Kq = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	yV = int32(int64(Kq<<(uint(dC)%32)) + int64(ly))
	lz = dC + 8
	if uint32(eL) <= uint32(lz) {
		lA = lz
		gL = yV
		bX = cL + 1
		goto aQ
	}
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+1)))
	lA = dC + 16
	gL = int32(int64(Kr<<(uint(lz)%32)) + int64(yV))
	bX = cL + 2
aQ:
	yW = -1
	eM = gL & int32(int64(yW<<(uint(eL)%32))^int64(yW))
	cM = lA - eL
	cN = int32(uint32(gL) >> (uint(eL) % 32))
	eN = eK + eM
	yX = T - (gF + (lo - a5))
	if uint32(eN) <= uint32(yX) {
		goto h5
	}
	aT = eN - yX
	if uint32(aT) <= uint32(Kh) {
		goto aN
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[145])))
	if Ks == 0 {
		goto aN
	}
	lB = bX
	lC = cM
	lD = cN
	lE = 8642577
	goto aL
h0:
	Kk = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+2)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(Kk)
	bz = cc
	bY = bp
	bZ = bW
	bA = T + 1
	goto k
h1:
	yB = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+2)))
	eI = dA & 15
	if eI == 0 {
		goto ij
	}
	if uint32(eI) <= uint32(bp) {
		goto ik
	}
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	yC = bp + 8
	lr = int32(int64(Kl<<(uint(bp)%32)) + int64(bW))
	yD = cc + 1
il:
	yE = -1
	eJ = yD
	dB = yC - eI
	bh = lr&int32(int64(yE<<(uint(eI)%32))^int64(yE)) + yB
	ls = int32(uint32(lr) >> (uint(eI) % 32))
im:
	if uint32(dB) <= 14 {
		goto in
	}
	lt = ls
	cL = eJ
	yF = dB
io:
	gI = yw + lt&int32(int64(gH<<(uint(Kd)%32))^int64(gH))<<2
	yG = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+1)))
	yH = yF - yG
	yI = int32(uint32(lt) >> (uint(yG) % 32))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	if lu&16 != 0 {
		yT = lu
		yU = gI
		dC = yH
		ly = yI
		goto aP
	}
	lv = lu
	yJ = gI
	lw = yH
	gJ = yI
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lv&64 == 0 {
		goto iq
	}
	lB = cL
	lC = lw
	lD = gJ
	lE = 8747142
	goto aL
ij:
	eJ = cc
	dB = bp
	bh = yB
	ls = bW
	goto im
ik:
	yC = bp
	lr = bW
	yD = cc
	goto il
in:
	Km = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	Kn = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+1)))
	lt = int32(int64(int32(int64(Km<<(uint(dB)%32))+int64(ls))) + int64(Kn<<(uint(dB+8)%32)))
	cL = eJ + 2
	yF = dB | 16
	goto io
iq:
	Ko = int32(*(*uint16)(unsafe.Add(a, uint32(yJ)+2)))
	yK = 2
	yL = -1
	gK = yw + Ko<<(uint(yK)%32) + gJ&int32(int64(yL<<(uint(lv)%32))^int64(yL))<<(uint(yK)%32)
	yM = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+1)))
	yN = lw - yM
	yO = int32(uint32(gJ) >> (uint(yM) % 32))
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	if lx&16 == 0 {
		lv = lx
		yJ = gK
		lw = yN
		gJ = yO
		goto ip
	}
	yT = lx
	yU = gK
	dC = yN
	ly = yO
	goto aP
h2:
	Kp = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+2)))
	yP = 2
	yQ = -1
	yR = yx + Kp<<(uint(yP)%32) + bW&int32(int64(yQ<<(uint(dA)%32))^int64(yQ))<<(uint(yP)%32)
	yS = int32(*(*uint8)(unsafe.Add(a, uint32(yR)+1)))
	eH = yR
	bp = bp - yS
	bW = int32(uint32(bW) >> (uint(yS) % 32))
	goto hZ
ii:
	lA = dC
	gL = ly
	bX = cL
	goto aQ
h7:
	gM = cK + (yu - aT)
	if uint32(bh) <= uint32(aT) {
		goto ir
	}
	y2 = aT & 7
	if y2 == 0 {
		goto is
	}
	gN = 0
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(gM+gN))))
	*(*uint8)(unsafe.Add(a, uint32(gN+T))) = uint8(Kt)
	eO = gN + 1
	if y2 != eO {
		gN = eO
		goto it
	}
	y3 = gM + eO
	y4 = aT - eO
	lF = eO + T
iu:
	if 4294967288 < uint32(a5-(eM+gG+eK)+T) {
		eS = lF
		goto F
	}
	bq = y3
	br = lF
	y5 = y4
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ku = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(Ku)
	y6 = 1
	Kv = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y6))))
	*(*uint8)(unsafe.Add(a, uint32(br+y6))) = uint8(Kv)
	y7 = 2
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y7))))
	*(*uint8)(unsafe.Add(a, uint32(br+y7))) = uint8(Kw)
	y8 = 3
	Kx = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y8))))
	*(*uint8)(unsafe.Add(a, uint32(br+y8))) = uint8(Kx)
	y9 = 4
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(bq+y9))))
	*(*uint8)(unsafe.Add(a, uint32(br+y9))) = uint8(Ky)
	za = 5
	Kz = int32(*(*uint8)(unsafe.Add(a, uint32(bq+za))))
	*(*uint8)(unsafe.Add(a, uint32(br+za))) = uint8(Kz)
	zb = 6
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(bq+zb))))
	*(*uint8)(unsafe.Add(a, uint32(br+zb))) = uint8(KA)
	zc = 7
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(bq+zc))))
	*(*uint8)(unsafe.Add(a, uint32(br+zc))) = uint8(KB)
	lG = 8
	zd = br + lG
	ze = y5 - lG
	if ze != 0 {
		bq = bq + lG
		br = zd
		y5 = ze
		goto iv
	}
	eS = zd
	goto F
ir:
	cd = gM
	ce = T
	by = bh
	goto n
is:
	y3 = gM
	y4 = aT
	lF = T
	goto iu
h8:
	zf = cK + (yv - aT)
	eP = aT - bg
	if uint32(bh) <= uint32(eP) {
		goto iw
	}
	zg = eP & 7
	if zg != 0 {
		goto ix
	}
	zi = zf
	lH = T
	zj = eP
iy:
	if uint32(bg+a5-(eM+gG+eK)+T) <= 4294967288 {
		goto iz
	}
	gP = lH
iA:
	lJ = bh - eP
	if uint32(lJ) <= uint32(bg) {
		goto iB
	}
	if yq == 0 {
		goto iC
	}
	lK = cK
	lL = gP
	zu = yq
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KL = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	*(*uint8)(unsafe.Add(a, uint32(lL))) = uint8(KL)
	lM = 1
	zv = lL + lM
	zw = lK + lM
	zx = zu - lM
	if zx != 0 {
		lK = zw
		lL = zv
		zu = zx
		goto iD
	}
	zy = zw
	lN = zv
	zz = bg & -8
iE:
	if 8 <= uint32(bg) {
		goto iF
	}
	lP = lN
iG:
	cd = lP - eN
	ce = lP
	by = lJ - bg
	goto n
iw:
	cd = zf
	ce = T
	by = bh
	goto n
ix:
	zh = cK + (yv + a5 - lo - gF) + (T - eM - eK)
	gO = 0
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KC = int32(*(*uint8)(unsafe.Add(a, uint32(gO+zh))))
	*(*uint8)(unsafe.Add(a, uint32(gO+T))) = uint8(KC)
	eQ = gO + 1
	if zg != eQ {
		gO = eQ
		goto iH
	}
	zi = eQ + zh
	lH = eQ + T
	zj = eP - eQ
	goto iy
iz:
	bs = zi
	bt = lH
	zk = zj
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KD = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(KD)
	zl = 1
	KE = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zl))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zl))) = uint8(KE)
	zm = 2
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zm))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zm))) = uint8(KF)
	zn = 3
	KG = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zn))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zn))) = uint8(KG)
	zo = 4
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zo))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zo))) = uint8(KH)
	zp = 5
	KI = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zp))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zp))) = uint8(KI)
	zq = 6
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zq))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zq))) = uint8(KJ)
	zr = 7
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(bs+zr))))
	*(*uint8)(unsafe.Add(a, uint32(bt+zr))) = uint8(KK)
	lI = 8
	zs = bt + lI
	zt = zk - lI
	if zt != 0 {
		bs = bs + lI
		bt = zs
		zk = zt
		goto iI
	}
	gP = zs
	goto iA
iB:
	cd = cK
	ce = gP
	by = lJ
	goto n
iC:
	zy = cK
	lN = gP
	zz = bg
	goto iE
iF:
	bu = zy
	bv = lN
	zA = zz
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(KM)
	zB = 1
	KN = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zB))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zB))) = uint8(KN)
	zC = 2
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zC))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zC))) = uint8(KO)
	zD = 3
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zD))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zD))) = uint8(KP)
	zE = 4
	KQ = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zE))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zE))) = uint8(KQ)
	zF = 5
	KR = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zF))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zF))) = uint8(KR)
	zG = 6
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zG))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zG))) = uint8(KS)
	zH = 7
	KT = int32(*(*uint8)(unsafe.Add(a, uint32(bu+zH))))
	*(*uint8)(unsafe.Add(a, uint32(bv+zH))) = uint8(KT)
	lO = 8
	zI = bv + lO
	zJ = zA - lO
	if zJ != 0 {
		bu = bu + lO
		bv = zI
		zA = zJ
		goto iJ
	}
	lP = zI
	goto iG
h9:
	cd = gQ
	ce = T
	by = bh
	goto n
ia:
	zL = gQ
	zM = aT
	lQ = T
	goto ic
ie:
	zZ = 3
	z0 = (zY + 1) & zZ
	eT = cd
	eU = ce
	z1 = z0
iK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(K3)
	lS = 1
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(eT+lS))))
	*(*uint8)(unsafe.Add(a, uint32(eU+lS))) = uint8(K4)
	z2 = 2
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(eT+z2))))
	*(*uint8)(unsafe.Add(a, uint32(eU+z2))) = uint8(K5)
	z3 = 3
	z4 = eU + z3
	z5 = eT + z3
	z6 = z1 - lS
	if z6 != 0 {
		eT = z5
		eU = z4
		z1 = z6
		goto iK
	}
	lT = z5
	lU = z4
	lV = by - z0*zZ
	goto ig
cw:
	eW = eE
	dD = cA
	eX = eF
	dE = cz
	md = AD
	bB = AE
	goto cy
cz:
	A1 = 0
	eY = eW
	eZ = dD
	A2 = eX
	A3 = AK
	A4 = dE
	A5 = me
	gZ = bB
	goto cD
cA:
	AW = eW
	AX = dD
	AY = eX
	AZ = dE
	A0 = AQ
	ml = AP
	goto cC
cE:
	A6 = 16205
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = A6
	av = R
	aw = bR
	r = g0
	s = eY
	ax = S
	p = A6
	t = eZ
	u = g1
	ag = bS
	ah = cb
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cF:
	A7 = 16191
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = A7
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[143]))) = -1
	av = R
	aw = bR
	r = g0
	s = eY
	ax = S
	p = A7
	t = eZ
	u = g1
	ag = bS
	ah = cb
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cG:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 8747114
	Lw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = R
	aw = bR
	r = g0
	s = eY
	ax = S
	p = Lw
	t = eZ
	u = g1
	ag = bS
	ah = cb
	Q = bT
	ai = a5
	ay = bU
	az = cB
	aA = cC
	aB = cD
	aC = cE
	aD = cF
	aE = bV
	aF = cG
	aG = cH
	aH = cI
	aI = cJ
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cq:
	Lx = *(*int32)(unsafe.Add(a, uint32(bC)+76))
	Br = Lx
	Bs = dF
	Bt = e0
	Bu = dG
	Bv = g3
	goto cu
cr:
	Bm = e0
	Bn = dF
	Bo = dG
	mz = g3
	goto ct
ch:
	fa = g4
	dI = e3
	fb = g5
	dJ = e2
	mQ = By
	bD = Bz
	goto cj
ck:
	LD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[143])))
	mZ = fa
	m0 = dI
	BW = fb
	m1 = mR
	BX = dJ
	g6 = bD
	BY = BF
	BZ = LD
	goto co
cl:
	BR = fa
	BS = dI
	BT = fb
	BU = dJ
	BV = BL
	mY = BK
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(dH)+24)) = 8747142
	LI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	av = dH
	aw = e1
	r = B0
	s = mZ
	ax = aU
	p = LI
	t = m0
	u = B1
	ag = e4
	ah = e5
	Q = e6
	ai = e7
	ay = e8
	az = mA
	aA = mB
	aB = mC
	aC = mD
	aD = mE
	aE = e9
	aF = mF
	aG = mG
	aH = mH
	aI = mI
	f = av
	l = aw
	e = r
	d = s
	c = ax
	G = p
	g = t
	h = u
	j = ag
	k = ah
	n = Q
	o = ai
	i = ay
	F = az
	aj = aA
	aJ = aB
	P = aC
	A = aD
	q = aE
	ak = aF
	aK = aG
	ap = aH
	aL = aI
	goto a
cf:
	if uint32(ch) <= uint32(dK) {
		goto iL
	}
	na = fc
	nb = dK
	nc = dL
	nd = g7
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nc == 0 {
		goto b3
	}
	Cc = 1
	Cd = nc - Cc
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(na))))
	Ce = int32(int64(LJ<<(uint(nb)%32)) + int64(nd))
	Cf = na + Cc
	ne = nb + 8
	if uint32(ne) < uint32(ch) {
		na = Cf
		nb = ne
		nc = Cd
		nd = Ce
		goto iM
	}
	Cg = Cf
	Ch = ne
	Ci = Cd
	nf = Ce
iN:
	LK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[143]))) = LK + ch
	LL = *(*int32)(unsafe.Add(a, uint32(cg)+80))
	Cj = -1
	*(*int32)(unsafe.Add(a, uint32(cg)+80)) = LL + nf&int32(int64(Cj<<(uint(ch)%32))^int64(Cj))
	Ck = Ch - ch
	Cl = Cg
	Cm = Ci
	Cn = int32(uint32(nf) >> (uint(ch) % 32))
	goto cg
iL:
	Cg = fc
	Ch = dK
	Ci = dL
	nf = g7
	goto iN
b6:
	fl = ng - CA
	LM = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if uint32(fl) <= uint32(LM) {
		goto iO
	}
	LN = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[145])))
	if LN != 0 {
		*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(dM)+24)) = 8642577
		LO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
		av = dM
		aw = fd
		r = fe
		s = ff
		ax = ao
		p = LO
		t = fg
		u = fh
		ag = cP
		ah = dN
		Q = fi
		ai = dO
		ay = fj
		az = g8
		aA = g9
		aB = ha
		aC = hb
		aD = hc
		aE = fk
		aF = hd
		aG = he
		aH = hf
		aI = hg
		f = av
		l = aw
		e = r
		d = s
		c = ax
		G = p
		g = t
		h = u
		j = ag
		k = ah
		n = Q
		o = ai
		i = ay
		F = az
		aj = aA
		aJ = aB
		P = aC
		A = aD
		q = aE
		ak = aF
		aK = aG
		ap = aH
		aL = aI
		goto a
	}
iO:
	nh = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if uint32(nh) < uint32(fl) {
		goto iP
	}
	LR = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	ni = fl
	CC = LR + (nh - fl)
iQ:
	nj = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if uint32(ni) < uint32(nj) {
		goto iR
	}
	CD = nj
iS:
	nk = CC
	CF = nj
	nl = CD
	goto b7
iP:
	LP = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	LQ = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	CB = fl - nh
	ni = CB
	CC = LP + (LQ - CB)
	goto iQ
iR:
	CD = ni
	goto iS
b8:
	cQ = nl
	goto b9
ca:
	CL = nk
	CM = cQ
	np = dN
	goto cc
cd:
	bE = CL
	CN = CM
	bF = np
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LT = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(LT)
	CO = 1
	LU = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CO))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CO))) = uint8(LU)
	CP = 2
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CP))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CP))) = uint8(LV)
	CQ = 3
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CQ))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CQ))) = uint8(LW)
	CR = 4
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CR))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CR))) = uint8(LX)
	CS = 5
	LY = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CS))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CS))) = uint8(LY)
	CT = 6
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CT))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CT))) = uint8(LZ)
	CU = 7
	L0 = int32(*(*uint8)(unsafe.Add(a, uint32(bE+CU))))
	*(*uint8)(unsafe.Add(a, uint32(bF+CU))) = uint8(L0)
	nq = 8
	CV = bF + nq
	CW = CN - nq
	if CW != 0 {
		bE = bE + nq
		CN = CW
		bF = CV
		goto iT
	}
	nr = CV
	goto ce
bV:
	*(*int32)(unsafe.Add(a, uint32(C3)+16)) = 0
	goto bW
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16186
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	hn = nQ
	cj = Db
	cR = Dc
	ho = nR
	goto L
bR:
	ci = hj
	goto bS
bT:
	hk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hk == 0 {
		hm = hi
		goto G
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(hk)+16))
	if C8 == 0 {
		hm = hi
		goto G
	}
	nS = *(*int32)(unsafe.Add(a, uint32(hk)+24))
	L5 = *(*int32)(unsafe.Add(a, uint32(hk)+20))
	hl = L5 - hj
	if uint32(nS) <= uint32(hl) {
		hm = hi
		goto G
	}
	if uint32(nS) < uint32(ci+hl) {
		goto iU
	}
	nT = ci
iV:
	if nT != 0 {
		goto iW
	}
iX:
	L6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hm = L6
G:
	if hm&512 == 0 {
		goto aR
	}
	L7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if L7&4 == 0 {
		goto aR
	}
	L8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Ma = Fn13881(m, L8, dP, ci)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Ma
aR:
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+76))
	C9 = Mb - ci
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C9
	nU = ci + dP
	Da = C9
	nV = dQ - ci
	goto bU
iU:
	nT = nS - hl
	goto iV
iW:
	base.MemoryCopy(m, hl+C8, dP, nT)
	goto iX
bQ:
	if cR == 0 {
		U = f
		V = l
		W = hn
		X = cj
		Y = c
		Z = ho
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	nW = 0
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(cj+nW))))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if nY == 0 {
		goto H
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(nY)+28))
	if Dd == 0 {
		goto H
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Md = *(*int32)(unsafe.Add(a, uint32(nY)+32))
	if uint32(Md) <= uint32(nZ) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = nZ + 1
	*(*uint8)(unsafe.Add(a, uint32(nZ+Dd))) = uint8(nX)
H:
	cS = nW + 1
	if uint32(cS) < uint32(cR) {
		goto iZ
	}
	De = 0
i0:
	if De != 0 {
		nW = cS
		goto iY
	}
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Me&2 == 0 {
		goto aS
	}
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Mf&4 == 0 {
		goto aS
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Mh = Fn13881(m, Mg, cj, cS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Mh
aS:
	if nX == 0 {
		goto i1
	}
	y = f
	H = l
	D = n
	L = hn
	N = cj + cS
	z = c
	E = cR - cS
	O = ho
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
iZ:
	De = nX
	goto i0
i1:
	n0 = cj + cS
	n1 = cR - cS
	goto ad
bP:
	if cT == 0 {
		U = f
		V = l
		W = hp
		X = ck
		Y = c
		Z = hq
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	n2 = 0
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(ck+n2))))
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if n4 == 0 {
		goto I
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(n4)+36))
	if Dg == 0 {
		goto I
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Mj = *(*int32)(unsafe.Add(a, uint32(n4)+40))
	if uint32(Mj) <= uint32(n5) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = n5 + 1
	*(*uint8)(unsafe.Add(a, uint32(n5+Dg))) = uint8(n3)
I:
	cU = n2 + 1
	if uint32(cU) < uint32(cT) {
		goto i3
	}
	Dh = 0
i4:
	if Dh != 0 {
		n2 = cU
		goto i2
	}
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if Mk&2 == 0 {
		goto aT
	}
	Ml = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Ml&4 == 0 {
		goto aT
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	Mn = Fn13881(m, Mm, ck, cU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Mn
aT:
	if n3 == 0 {
		goto i5
	}
	y = f
	H = l
	D = n
	L = hp
	N = ck + cU
	z = c
	E = cT - cU
	O = hq
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
i3:
	Dh = n3
	goto i4
i5:
	n6 = ck + cU
	n7 = cT - cU
	goto ac
bL:
	if 15 < uint32(b0) {
		goto i6
	}
	if dR == 0 {
		U = f
		V = l
		W = b0
		X = cl
		Y = c
		Z = fm
		aa = j
		ab = k
		ac = n
		ad = o
		ae = i
		af = q
		goto c
	}
	n8 = b0 + 8
	Dk = 1
	Dl = cl + Dk
	Dm = dR - Dk
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	n9 = int32(int64(Mo<<(uint(b0)%32)) + int64(fm))
	if 7 < uint32(b0) {
		goto i7
	}
	if Dm == 0 {
		goto i8
	}
	Dn = 2
	Mp = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+1)))
	oa = b0 | 16
	hr = cl + Dn
	hs = dR - Dn
	ht = int32(int64(Mp<<(uint(n8)%32)) + int64(n9))
aU:
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Mq&4 == 0 {
		goto aV
	}
	Mr = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	if ht == Mr {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 8653099
	Ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = oa
	s = hr
	p = Ms
	t = hs
	u = ht
	e = r
	d = s
	G = p
	g = t
	h = u
	goto a
i6:
	oa = b0
	hr = cl
	hs = dR
	ht = fm
	goto aU
i7:
	oa = n8
	hr = Dl
	hs = Dm
	ht = n9
	goto aU
i8:
	y = f
	H = l
	D = n
	L = n8
	N = Dl
	z = c
	E = 0
	O = n9
	B = j
	I = k
	C = o
	J = i
	K = q
	goto b
aV:
	Do = 0
	Dp = Do
	Dq = hr
	Dr = hs
	Ds = Do
	goto bM
bN:
	Dt = 1
	*(*int32)(unsafe.Add(a, uint32(ob)+48)) = Dt
	*(*int32)(unsafe.Add(a, uint32(ob)+44)) = int32(uint32(Dj)>>9) & Dt
	goto bO
bE:
	dT = bb
	fn = a9
	dU = b1
	dV = dS
	goto o
bF:
	dT = Dx
	fn = oe
	dU = Dy
	dV = of
	goto o
bG:
	y = f
	H = l
	D = n
	L = oe
	N = Dx
	z = c
	E = 0
	O = of
	B = j
	I = k
	C = cV
	J = i
	K = q
	goto b
bH:
	dT = DA
	fn = og
	dU = DB
	dV = oh
	goto o
bI:
	y = f
	H = l
	D = n
	L = og
	N = DA
	z = c
	E = 0
	O = oh
	B = j
	I = k
	C = cV
	J = i
	K = q
	goto b
bJ:
	dT = DD
	fn = oi
	dU = DE
	dV = oj
	goto o
bK:
	y = f
	H = l
	D = n
	L = oi
	N = DD
	z = c
	E = 0
	O = oj
	B = j
	I = k
	C = cV
	J = i
	K = q
	goto b
ab:
	goto bD
bk:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 16210
	Fw = J
	goto Y
bj:
	m.StepsLeft = b
	return 0
bl:
	MJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cW = MJ - ba
	oo = *(*int32)(unsafe.Add(a, uint32(z)+32))
	MK = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if MK != 0 {
		goto i9
	}
	dX = oo & 65535
	dY = int32(uint32(oo) >> 16)
	if ba == 1 {
		goto ja
	}
	if cW != 0 {
		goto jb
	}
	Fn = 1
jc:
	oO = Fn
aW:
	oP = oO
jd:
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = oP
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = oP
	goto bm
i9:
	m.StepsLeft = b - 1
	ML = Fn13881(m, oo, cW, ba)
	a = m.M
	b = m.StepsLeft
	oP = ML
	goto jd
ja:
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	op = dX + MM
	if 65520 < uint32(op) {
		goto je
	}
	oq = op
jf:
	DO = oq + dY
	DP = DO << 16
	if 65520 < uint32(DO) {
		goto jg
	}
	DQ = DP
jh:
	oO = DQ | oq
	goto aW
je:
	oq = op - 65521
	goto jf
jg:
	DQ = DP + 983040
	goto jh
jb:
	if 16 <= uint32(ba) {
		goto ji
	}
	if ba == 0 {
		fq = dX
		oF = dY
		goto aX
	}
	EF = ba & 3
	if EF == 0 {
		goto jj
	}
	EG = ba
	oz = cW
	EH = dX
	EI = dY
	EJ = EF
jk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = 1
	EK = oz + oA
	EL = EG - oA
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(oz))))
	oB = EH + Nj
	EM = oB + EI
	EN = EJ - oA
	if EN != 0 {
		EG = EL
		oz = EK
		EH = oB
		EI = EM
		EJ = EN
		goto jk
	}
	EO = EL
	EP = EK
	oC = oB
	oD = EM
jl:
	if uint32(ba) < 4 {
		fq = oC
		oF = oD
		goto aX
	}
	EQ = EO
	d0 = EP
	ER = oC
	ES = oD
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	ET = ER + Nk
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(d0+1))))
	EU = ET + Nl
	Nm = int32(*(*uint8)(unsafe.Add(a, uint32(d0+2))))
	EV = EU + Nm
	Nn = int32(*(*uint8)(unsafe.Add(a, uint32(d0+3))))
	oE = EV + Nn
	EW = oE + (EV + (EU + (ET + ES)))
	EX = 4
	EY = EQ - EX
	if EY != 0 {
		EQ = EY
		d0 = d0 + EX
		ER = oE
		ES = EW
		goto jm
	}
	fq = oE
	oF = EW
aX:
	EZ = 65521
	No = base.I32_rem_u_s(oF, EZ)
	if 65520 < uint32(fq) {
		goto jn
	}
	E0 = fq
jo:
	oO = No<<16 | E0
	goto aW
aY:
	Fn = Fm<<16 | Fl
	goto jc
J:
	Fk = 65521
	Nu = base.I32_rem_u_s(oN, Fk)
	Nv = base.I32_rem_u_s(oM, Fk)
	Fl = Nv
	Fm = Nu
	goto aY
aZ:
	if uint32(fp) < 4 {
		oM = oJ
		oN = oK
		goto J
	}
	Fb = E9
	d1 = Fa
	Fc = oJ
	Fd = oK
jp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	Fe = Fc + Nq
	Nr = int32(*(*uint8)(unsafe.Add(a, uint32(d1+1))))
	Ff = Fe + Nr
	Ns = int32(*(*uint8)(unsafe.Add(a, uint32(d1+2))))
	Fg = Ff + Ns
	Nt = int32(*(*uint8)(unsafe.Add(a, uint32(d1+3))))
	oL = Fg + Nt
	Fh = oL + (Fg + (Ff + (Fe + Fd)))
	Fi = 4
	Fj = Fb - Fi
	if Fj != 0 {
		Fb = Fj
		d1 = d1 + Fi
		Fc = oL
		Fd = Fh
		goto jp
	}
	oM = oL
	oN = Fh
	goto J
jq:
	E1 = fp
	oG = ow
	E2 = ox
	E3 = oy
	E4 = EE
jr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oH = 1
	E5 = oG + oH
	E6 = E1 - oH
	Np = int32(*(*uint8)(unsafe.Add(a, uint32(oG))))
	oI = E2 + Np
	E7 = oI + E3
	E8 = E4 - oH
	if E8 != 0 {
		E1 = E6
		oG = E5
		E2 = oI
		E3 = E7
		E4 = E8
		goto jr
	}
	E9 = E6
	Fa = E5
	oJ = oI
	oK = E7
	goto aZ
ji:
	if 5552 <= uint32(ba) {
		goto js
	}
	Ef = cW
	Eg = ba
	Eh = dX
	Ei = dY
jt:
	au = Ef
	Ej = Eg
	Ek = Eh
	El = Ei
ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	Em = Ek + M3
	M4 = int32(*(*uint8)(unsafe.Add(a, uint32(au+1))))
	En = Em + M4
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	Eo = En + M5
	M6 = int32(*(*uint8)(unsafe.Add(a, uint32(au+3))))
	Ep = Eo + M6
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(au+4))))
	Eq = Ep + M7
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(au+5))))
	Er = Eq + M8
	M9 = int32(*(*uint8)(unsafe.Add(a, uint32(au+6))))
	Es = Er + M9
	Na = int32(*(*uint8)(unsafe.Add(a, uint32(au+7))))
	Et = Es + Na
	Nb = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	Eu = Et + Nb
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(au+9))))
	Ev = Eu + Nc
	Nd = int32(*(*uint8)(unsafe.Add(a, uint32(au+10))))
	Ew = Ev + Nd
	Ne = int32(*(*uint8)(unsafe.Add(a, uint32(au+11))))
	Ex = Ew + Ne
	Nf = int32(*(*uint8)(unsafe.Add(a, uint32(au+12))))
	Ey = Ex + Nf
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(au+13))))
	Ez = Ey + Ng
	Nh = int32(*(*uint8)(unsafe.Add(a, uint32(au+14))))
	EA = Ez + Nh
	EB = 15
	Ni = int32(*(*uint8)(unsafe.Add(a, uint32(au+EB))))
	hw = EA + Ni
	ov = Em + El + En + Eo + Ep + Eq + Er + Es + Et + Eu + Ev + Ew + Ex + Ey + Ez + EA + hw
	EC = 16
	ED = au + EC
	hx = Ej - EC
	if uint32(EB) < uint32(hx) {
		au = ED
		Ej = hx
		Ek = hw
		El = ov
		goto ju
	}
	if hx == 0 {
		oM = hw
		oN = ov
		goto J
	}
	ow = ED
	fp = hx
	ox = hw
	oy = ov
jv:
	EE = fp & 3
	if EE != 0 {
		goto jq
	}
	E9 = fp
	Fa = ow
	oJ = ox
	oK = oy
	goto aZ
js:
	or = cW
	DR = ba
	DS = dX
	DT = dY
jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	DU = DS
	DV = DT
	os = 0
jx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = or + os
	MN = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	DW = DU + MN
	MO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+1))))
	DX = DW + MO
	MP = int32(*(*uint8)(unsafe.Add(a, uint32(aN+2))))
	DY = DX + MP
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN+3))))
	DZ = DY + MQ
	MR = int32(*(*uint8)(unsafe.Add(a, uint32(aN+4))))
	D0 = DZ + MR
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(aN+5))))
	D1 = D0 + MS
	MT = int32(*(*uint8)(unsafe.Add(a, uint32(aN+6))))
	D2 = D1 + MT
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(aN+7))))
	D3 = D2 + MU
	MV = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	D4 = D3 + MV
	MW = int32(*(*uint8)(unsafe.Add(a, uint32(aN+9))))
	D5 = D4 + MW
	MX = int32(*(*uint8)(unsafe.Add(a, uint32(aN+10))))
	D6 = D5 + MX
	MY = int32(*(*uint8)(unsafe.Add(a, uint32(aN+11))))
	D7 = D6 + MY
	MZ = int32(*(*uint8)(unsafe.Add(a, uint32(aN+12))))
	D8 = D7 + MZ
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+13))))
	D9 = D8 + M0
	M1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+14))))
	Ea = D9 + M1
	M2 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+15))))
	ot = Ea + M2
	Eb = DW + DV + DX + DY + DZ + D0 + D1 + D2 + D3 + D4 + D5 + D6 + D7 + D8 + D9 + Ea + ot
	Ec = os + 16
	if Ec != 5552 {
		DU = ot
		DV = Eb
		os = Ec
		goto jx
	}
	Ed = 65521
	hu = base.I32_rem_u_s(Eb, Ed)
	hv = base.I32_rem_u_s(ot, Ed)
	Ee = 5552
	ou = or + Ee
	dZ = DR - Ee
	if 5551 < uint32(dZ) {
		or = ou
		DR = dZ
		DS = hv
		DT = hu
		goto jw
	}
	if dZ == 0 {
		Fl = hv
		Fm = hu
		goto aY
	}
	if uint32(dZ) < 16 {
		ow = ou
		fp = dZ
		ox = hv
		oy = hu
		goto jv
	}
	Ef = ou
	Eg = dZ
	Eh = hv
	Ei = hu
	goto jt
jj:
	EO = ba
	EP = cW
	oC = dX
	oD = dY
	goto jl
jn:
	E0 = fq - EZ
	goto jo
bn:
	Fo = 64
	goto bo
bp:
	Fp = 128
	goto bq
br:
	Fr = Fq
	goto bs
bt:
	Fs = Fq
	goto bu
bv:
	oR = D
	goto bw
bx:
	Ft = oR
	goto by
bz:
	Fu = Ft
	goto bA
bB:
	Fv = oR
	goto bC
}
func Fn22924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = Fn22993(m, ak, l0, aC, bw)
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
	ca = Fn22994(m, ad)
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
	b5 = Fn22995(m, bv, l1, A, l3)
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
	cj = Fn22995(m, ad, l1, A, l3)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	cl = Fn22994(m, ad)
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
func Fn22956(m *base.Module, l0 int32) {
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
	d = Fn22950(m, l0)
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
	bm = Fn21882(m, 320)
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
	aH = Fn22993(m, bm, d, dJ, 63)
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
	dM = Fn22994(m, aH)
	a = m.M
	b = m.StepsLeft
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23074(m, dM)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
n:
	m.StepsLeft = b - 1
	c = Fn21882(m, 856)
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
	Fn22905(m, d)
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
	Fn23373(m, bo)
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
	Fn21884(m, bn)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 25677396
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
func Fn22957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = Fn22993(m, ak, l0, ay, bw)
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
	ca = Fn22994(m, ad)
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
	b5 = Fn22996(m, bv, l1, ac, l3)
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
	cj = Fn22996(m, ad, l1, ac, l3)
	b = m.M
	a = m.StepsLeft
	ck = m.ExcPending
	if ck != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	cl = Fn22994(m, ad)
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
func Fn22958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = Fn26286(m, l1)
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
	R = Fn22993(m, Z, l0, av, be)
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
	bZ = Fn22994(m, R)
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
	bU = Fn22997(m, bd, l1, l, l3)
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
	cc = Fn22997(m, R, l1, l, l3)
	a = m.M
	b = m.StepsLeft
	cd = m.ExcPending
	if cd != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	ce = Fn22994(m, R)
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
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bh)>>4))+uint32(_consts[146]))))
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[147]))))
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
func Fn22959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a8 = Fn26286(m, l1)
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
	V = Fn22993(m, p+12, l0, an, ba)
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
	bR = Fn22994(m, V)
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
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>4))+uint32(_consts[148]))))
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
	aI = int32(uint32(z)>>4)&11 + 25698329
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
	aI = d&15 + 8994547
	goto T
L:
	if uint32(i) <= 239 {
		goto U
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4))+uint32(_consts[148]))))
	if int32(uint32(bC)>>(uint(i&7)%32))&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	goto r
U:
	aK = i & 15
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[147]))))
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
	bM = Fn22999(m, a9, l1, U, l3)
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
	b4 = Fn22999(m, V, l1, U, l3)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	b6 = Fn22994(m, V)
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
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>4))+uint32(_consts[148]))))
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
	be = int32(uint32(l)>>4)&11 + 25698329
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
	be = e&15 + 8994547
	goto as
ao:
	if uint32(n) <= 239 {
		goto at
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>4))+uint32(_consts[148]))))
	if int32(uint32(bV)>>(uint(n&7)%32))&1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	goto s
at:
	bg = n & 15
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[147]))))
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
func Fn22993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn22896(m, l0+4, ae, 1114111)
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
	a7 = Fn22942(m, e, l1)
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
	Fn22956(m, e)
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
	P = Fn21882(m, z)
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
	W = Fn22924(m, e, i, g, 1)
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
	Fn22956(m, b3)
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
	ak = Fn22924(m, e, v, j, 1)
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
	Fn23290(m, x, x, c+8, v, j, -1, c+12)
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
	Fn23290(m, X, bB-h, c+8, i, g, -1, c+12)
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
	bL = Fn22900(m, aW, E)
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
	bQ = Fn22900(m, a1, G)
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
	bx = Fn22957(m, e, i, g, 1)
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
	bG = Fn22959(m, e, X, k, 1)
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
	aM = Fn22958(m, e, X, k, 1)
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
	bI = Fn22920(m, e, E)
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
	Z = Fn22912(m, e)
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
	bN = Fn22920(m, e, G)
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
	ab = Fn22912(m, e)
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
	Fn23290(m, bS+h, bT-h, c+8, i, g, -1, c+12)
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
func Fn22995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	J = Fn22924(m, aV, l1, l2, 1)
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
	ak = Fn21882(m, K)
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
	y = Fn22924(m, an, aD, d, 1)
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
	aa = Fn22924(m, bK, l1+Z<<1, I, 0)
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
	bM = Fn22920(m, aJ, ab<<10+aL-56613888)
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
	bO = Fn22920(m, aJ, ab)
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
	Fn21884(m, bH)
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
	cH = Fn22920(m, an, aE<<10+by-56613888)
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
	cJ = Fn22920(m, an, aE)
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
func Fn22996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Y = Fn22957(m, D, l1, l2, 1)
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
	aa = Fn21882(m, E)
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
	cB = Fn22920(m, D, av+bw<<10-56613888)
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
	e = Fn22957(m, bI, l1, aD, 0)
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
	bK = Fn22920(m, aB, Q+aG<<10-56613888)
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
	bM = Fn22920(m, aB, Q)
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
	Fn21884(m, aA)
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
	A = Fn22957(m, D, l1, d, 1)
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
	cD = Fn22920(m, D, av)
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
func Fn22997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	O = Fn22958(m, aQ, l1, l2, 1)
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
	as = Fn21882(m, P)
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
	F = Fn22998(m, y, bp, d)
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
	ak = Fn22958(m, bS, l1+aj, I, 0)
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
	am = Fn22998(m, l0+4, aL, al)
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
	Fn21884(m, bN)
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
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4))+uint32(_consts[148]))))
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
	aV = int32(uint32(av&240)>>4) + 25698329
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
	aV = l&15 + 8994547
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
	aZ = int32(uint32(l)>>4) + 25698329
	a0 = u & 7
	goto r
ae:
	if 239 < uint32(u) {
		goto an
	}
	aZ = u&15 + 8994547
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
	w = Fn22958(m, y, bp, d, 1)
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
func Fn22999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = Fn22959(m, bm, l1, l2, 1)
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
	az = Fn21882(m, V)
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
	df = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>4))+uint32(_consts[148]))))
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
	dh = Fn22920(m, aC, K)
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
	i = Fn22959(m, cu, l1, aZ, 0)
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
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p)>>4))+uint32(_consts[148]))))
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
	cD = Fn22920(m, aX, C)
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
	cw = Fn22920(m, aX, t)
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
	a4 = int32(uint32(t)>>4)&11 + 25698329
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
	a4 = f&15 + 8994547
	goto ak
ac:
	if uint32(p) <= 239 {
		goto al
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>4))+uint32(_consts[148]))))
	if int32(uint32(cA)>>(uint(p&7)%32))&1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	goto v
al:
	a6 = p & 15
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[147]))))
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
	Fn21884(m, aW)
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
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bs)>>4))+uint32(_consts[149]))))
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
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(F&15)+uint32(_consts[147]))))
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
	I = Fn22959(m, aC, j, d, 1)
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
	da = Fn22920(m, aC, x)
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
	b2 = int32(uint32(x)>>4)&11 + 25698329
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
	b2 = h&15 + 8994547
	goto a5
O:
	if uint32(s) <= 239 {
		goto a6
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>4))+uint32(_consts[148]))))
	if int32(uint32(de)>>(uint(s&7)%32))&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj
	goto z
a6:
	b4 = s & 15
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[147]))))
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
