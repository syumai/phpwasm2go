//go:build !arm64 && !amd64

package p18

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p12"
	"unsafe"
)

func Fn51(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	Fn43(m, 8712873, 0)
	a = m.StepsLeft
	b = m.ExcPending
	if b != 0 {
		m.StepsLeft = a
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2081(m *base.Module, l0 int32, l1 int32) int32 {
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
	Su = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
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
	SZ = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[1])))
	GN = GC << (uint(bg) % 32) & bh
	S0 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[2])))
	GO = GE << (uint(bg) % 32) & bh
	S1 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[3])))
	GP = GG << (uint(bg) % 32) & bh
	S2 = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[4])))
	GQ = GI << (uint(bg) % 32) & bh
	S3 = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[5])))
	GR = GJ << (uint(bg) % 32) & bh
	S4 = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[6])))
	GS = GK << (uint(bg) % 32) & bh
	S5 = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[7])))
	GT = GL << (uint(bg) % 32) & bh
	S6 = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[8])))
	GU = SZ | (S0 | (S1 | (S2 | (S3 | (S4 | (S5 | S6))))))
	S7 = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[9])))
	S8 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[10])))
	S9 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[11])))
	Ta = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[12])))
	Tb = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[13])))
	Tc = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[14])))
	Td = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[15])))
	Te = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[16])))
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
	Tf = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+uint32(_consts[17]))))
	kh = GW + Tf
	GY = 28 - kh
	ki = int32(int64(int32(uint32(GV)>>(uint(GY)%32))) | int64(GV<<(uint(kh)%32)))
	GZ = 12
	dj = 508
	G1 = int32(uint32(ki)>>(uint(GZ)%32)) & dj
	Tg = *(*int32)(unsafe.Add(a, uint32(G1)+uint32(_consts[18])))
	G2 = 19
	G3 = int32(uint32(ki)>>(uint(G2)%32)) & dj
	Th = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[19])))
	G4 = 5
	G5 = int32(uint32(ki)>>(uint(G4)%32)) & dj
	Ti = *(*int32)(unsafe.Add(a, uint32(G5)+uint32(_consts[20])))
	G6 = 127
	G7 = 2
	G8 = ki & G6 << (uint(G7) % 32)
	Tj = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[21])))
	kj = int32(int64(GU<<(uint(kh)%32)) | int64(int32(uint32(GU)>>(uint(GY)%32))))
	G9 = int32(uint32(kj)>>(uint(G2)%32)) & dj
	Tk = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[22])))
	Ha = int32(uint32(kj)>>(uint(GZ)%32)) & dj
	Tl = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[23])))
	Hb = int32(uint32(kj)>>(uint(G4)%32)) & dj
	Tm = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[24])))
	Hc = kj & G6 << (uint(G7) % 32)
	Tn = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[25])))
	Hd = Tg | Th | Ti | Tj | Tk | Tl | Tm | Tn
	*(*int32)(unsafe.Add(a, uint32(kf+GX))) = Hd
	*(*int32)(unsafe.Add(a, uint32(kg+GX))) = Hd
	To = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[26])))
	Tp = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[27])))
	Tq = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[28])))
	Tr = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[29])))
	Ts = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[30])))
	Tt = *(*int32)(unsafe.Add(a, uint32(G5)+uint32(_consts[31])))
	Tu = *(*int32)(unsafe.Add(a, uint32(G1)+uint32(_consts[32])))
	Tv = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[33])))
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
	E4 = Fn2078(m, l0, l1, v, 124, 16)
	a = m.M
	b = m.StepsLeft
	Wf = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(z)+320)) = Wf
	Wg = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(z)+328)) = Wg
	Wh = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(z)+336)) = Wh
	Wi = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(z)+342)) = Wi
	if E4 != 0 {
		goto bX
	}
	E6 = 9691096
bY:
	E7 = *(*int32)(unsafe.Add(a, _consts[38]))
	rQ = z + 350
	base.MemoryFill(m, rQ, int32(85), int32(62))
	Sb = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+412)) = uint8(Sb)
	E8 = z + 320
	m.StepsLeft = b - 1
	rR = Fn2078(m, 8388608, E8, rQ, 61, 1)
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
	Fj = 8928949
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
	Fv = 8928949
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
	*(*int32)(unsafe.Add(a, _consts[38])) = E7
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
	aV = Fn5014(m)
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
	z4 = 9689845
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
	Ae = Fn23696(m, em+7, e+180, 10)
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
	QF = 8997923
	QG = m.G0
	aW = QG - 32
	m.G0 = aW
	o6 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if o6 != 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	QI = Fn23705(m, au, base.I32_extend8_s(o6))
	a = m.M
	b = m.StepsLeft
	hI = QI
g:
	m.G0 = aW + 32
	Ap = hI - au
	m.StepsLeft = b - 1
	i = Fn23713(m, l0)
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
	Fn2073(m, pU, ic+8, l)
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
	Fn2073(m, qn, iD+8, bZ)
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
	Fn2073(m, qw, iL+8, b1)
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
	Fn2073(m, qG, iT+8, b4)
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
	Eb = 9689841
	ro = 123
	m.StepsLeft = b - 1
	Ec = Fn23713(m, Eb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ra = Fn23716(m, aV, Eb, ro)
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
	Ei = Fn23713(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Rc = Fn23716(m, Eg, L, et)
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
	Fn2073(m, rO, jS+8, bf)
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
	Fn4982(m, I)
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
	ev = Fn23713(m, aV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ew = Fn5030(m, ev&-8+24)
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
	Fn4982(m, aV)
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
	aA = Fn5014(m)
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
	v2 = 9690244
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
	wc = Fn23696(m, eb+7, d+360, 10)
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
	OL = 8997923
	OM = m.G0
	aB = OM - 32
	m.G0 = aB
	ma = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if ma != 0 {
		goto e3
	}
e4:
	m.StepsLeft = b - 1
	OO = Fn23705(m, at, base.I32_extend8_s(ma))
	a = m.M
	b = m.StepsLeft
	fl = OO
h:
	m.G0 = aB + 32
	wn = fl - at
	m.StepsLeft = b - 1
	h = Fn23713(m, l0)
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
	Fn2076(m, mT, fN+16, k)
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
	Fn2076(m, ni, gb+16, bL)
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
	Fn2076(m, nq, gh+16, bN)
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
	Fn2076(m, nz, gp+16, bP)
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
	yY = 9690240
	ob = 123
	m.StepsLeft = b - 1
	yZ = Fn23713(m, yY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	OZ = Fn23716(m, aA, yY, ob)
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
	y5 = Fn23713(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	O1 = Fn23716(m, y3, K, ei)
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
	Fn2076(m, oY, hG+16, aU)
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
	Fn4982(m, H)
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
	ek = Fn23713(m, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	el = Fn5030(m, ek&-8+24)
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
	Fn4982(m, aA)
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
	j = Fn23713(m, l0)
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
	Mg = Fn3226(m, w, kH, dw&-64)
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
	eS = 8997885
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
	Mj = Fn3226(m, w, kL, dz&-64)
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
	Mm = Fn3226(m, w, kP, dB&-64)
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
	Mp = Fn3226(m, c, kT, dD&-64)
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
	Ms = Fn3226(m, c, kX, dF&-64)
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
	Mv = Fn3226(m, c, k1, dH&-64)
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
	Mx = Fn3226(m, c, dI, uA)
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
	MA = Fn3226(m, c, dI, 64)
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
	Fn23698(m, c, 152)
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
	M1 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(M1)
	M2 = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, _consts[43])) = uint16(M2)
	eX = 46095795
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
	M5 = Fn23713(m, u7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	M6 = Fn23713(m, 46095792)
	a = m.M
	b = m.StepsLeft
	M7 = 36
	*(*uint16)(unsafe.Add(a, uint32(M6)+uint32(_consts[43]))) = uint16(M7)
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
	M9 = Fn3226(m, t, dS, vb)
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
	Nc = Fn3226(m, t, dS, 64)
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
	Fn23698(m, t, 152)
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
	lK = n + 46095796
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
	lN = n + 46095800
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
	lQ = n + 46095804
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
	lT = n + 46095808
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
	lW = n + 46095812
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
	lZ = n + 46095816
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
	*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = uint8(OC)
	*(*int32)(unsafe.Add(a, _consts[45])) = n + 46095818
	base.MemoryFill(m, c+304, int32(0), int32(16))
	m.G0 = c + 320
	m.StepsLeft = b - 1
	d9 = Fn23713(m, 46095792)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ea = Fn5030(m, d9&-8+24)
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
	Mf = Fn3226(m, w, ua, 64)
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
	Mi = Fn3226(m, w, ue, 64)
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
	Ml = Fn3226(m, w, ui, 64)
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
	Mo = Fn3226(m, c, um, 64)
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
	Mr = Fn3226(m, c, uq, 64)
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
	Mu = Fn3226(m, c, uu, 64)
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
	MX = Fn3226(m, cb, k6, dL&-64)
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
	MW = Fn3226(m, cb, uI, 64)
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
	M0 = Fn3226(m, cc, la, dP&-64)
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
	MZ = Fn3226(m, cc, uM, 64)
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
	*(*uint8)(unsafe.Add(a, _consts[46])) = uint8(uP)
	if uP == 0 {
		goto ju
	}
	eZ = cd - 2
	lc = 0
	uQ = 46095796
	e0 = u + 1
	if base.B2i32(e0&3 == lc)|base.B2i32(eZ == lc) != 0 {
		az = e0
		bz = eZ
		dR = base.B2i32(eZ != lc)
		bA = uQ
		goto d
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(e0))))
	*(*uint8)(unsafe.Add(a, _consts[47])) = uint8(uR)
	if uR == 0 {
		ce = e0
		cf = uQ
		cg = eZ
		goto c
	}
	uS = 3
	e1 = cd - uS
	ld = 0
	uT = 46095797
	e2 = u + 2
	if base.B2i32(e2&uS == ld)|base.B2i32(e1 == ld) != 0 {
		az = e2
		bz = e1
		dR = base.B2i32(e1 != ld)
		bA = uT
		goto d
	}
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	*(*uint8)(unsafe.Add(a, _consts[48])) = uint8(uU)
	if uU == 0 {
		ce = e2
		cf = uT
		cg = e1
		goto c
	}
	e3 = cd - 4
	le = 0
	uV = 3
	uW = 46095798
	e4 = u + uV
	if base.B2i32(e4&uV == le)|base.B2i32(e3 == le) != 0 {
		az = e4
		bz = e3
		dR = base.B2i32(e3 != le)
		bA = uW
		goto d
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(uX)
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
	bA = 46095799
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
	NC = Fn3226(m, c, lr, dY&-64)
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
	NQ = Fn3226(m, c, lH, d7&-64)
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
	NS = Fn3226(m, c, d8, vL)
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
	NV = Fn3226(m, c, d8, 64)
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
	Fn23698(m, c, 152)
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
	Nz = Fn3226(m, c, ln, dV&-64)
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
	Ny = Fn3226(m, c, vj, 64)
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
	NB = Fn3226(m, c, vn, 64)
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
	NG = Fn3226(m, c, lv, d0&-64)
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
	NF = Fn3226(m, c, vs, 64)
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
	NK = Fn3226(m, c, lz, d2&-64)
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
	NJ = Fn3226(m, c, vw, 64)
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
	NN = Fn3226(m, c, lD, d5&-64)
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
	NM = Fn3226(m, c, vA, 64)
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
	NP = Fn3226(m, c, vE, 64)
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
	Oj = int32(*(*uint8)(unsafe.Add(a, uint32(lL&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lK))) = uint8(Oj)
	vR = 1
	lK = lK + vR
	lL = int32(uint32(lL) >> 6)
	lM = lM - vR
	goto iG
iJ:
	On = int32(*(*uint8)(unsafe.Add(a, uint32(lO&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lN))) = uint8(On)
	vS = 1
	lN = lN + vS
	lO = int32(uint32(lO) >> 6)
	lP = lP - vS
	goto iI
iL:
	Or = int32(*(*uint8)(unsafe.Add(a, uint32(lR&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lQ))) = uint8(Or)
	vT = 1
	lQ = lQ + vT
	lR = int32(uint32(lR) >> 6)
	lS = lS - vT
	goto iK
iN:
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(lU&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lT))) = uint8(Ov)
	vU = 1
	lT = lT + vU
	lU = int32(uint32(lU) >> 6)
	lV = lV - vU
	goto iM
iP:
	Oz = int32(*(*uint8)(unsafe.Add(a, uint32(lX&63)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(lW))) = uint8(Oz)
	vV = 1
	lW = lW + vV
	lX = int32(uint32(lX) >> 6)
	lY = lY - vV
	goto iO
iR:
	OB = int32(*(*uint8)(unsafe.Add(a, uint32(l2&63)+uint32(_consts[17]))))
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
	base.MemoryCopy(m, vX, int32(46095792), d9)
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
	mb = 8997924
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
	ON = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
	OR = Fn5030(m, wo)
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
	Fn2076(m, fo, base.I32_wrap_i64(tp)&-128, x)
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
	Fn2076(m, ms, wA, x)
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
		Fn2076(m, ch, ww, x)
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
	Fn2076(m, wv, fq, x)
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
	Fn2076(m, ft, base.I32_wrap_i64(tr)&-128, x)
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
	Fn2076(m, my, wI, x)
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
		Fn2076(m, ci, wE, x)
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
	Fn2076(m, wD, fv, x)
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
	Fn2076(m, fy, base.I32_wrap_i64(tt)&-128, k)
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
	Fn2076(m, mE, wQ, k)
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
		Fn2076(m, cj, wM, k)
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
	Fn2076(m, wL, fA, k)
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
	Fn2076(m, fD, base.I32_wrap_i64(tv)&-128, k)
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
	Fn2076(m, mK, wY, k)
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
		Fn2076(m, ck, wU, k)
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
	Fn2076(m, wT, fF, k)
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
	Fn2076(m, fI, base.I32_wrap_i64(tx)&-128, k)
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
	Fn2076(m, mQ, w6, k)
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
		Fn2076(m, cl, w2, k)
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
	Fn2076(m, w1, fK, k)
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
	base.MemoryCopy(m, mT+w7, int32(9690960), w8)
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
	Fn2076(m, fP, base.I32_wrap_i64(tA)&-128, V)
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
	Fn2076(m, mX, xh, V)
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
		Fn2076(m, co, xd, V)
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
	Fn2076(m, xc, fR, V)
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
	Fn2076(m, fU, base.I32_wrap_i64(tC)&-128, W)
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
	Fn2076(m, m3, xp, W)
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
		Fn2076(m, cp, xl, W)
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
	Fn2076(m, xk, fW, W)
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
	Fn2076(m, f1, base.I32_wrap_i64(tE)&-128, X)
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
	Fn2076(m, m9, xx, X)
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
		Fn2076(m, cq, xt, X)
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
	Fn2076(m, xs, f3, X)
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
	Fn2076(m, f6, base.I32_wrap_i64(tG)&-128, Y)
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
	Fn2076(m, nf, xF, Y)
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
		Fn2076(m, cr, xB, Y)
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
	Fn2076(m, xA, f8, Y)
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
	base.MemoryCopy(m, ni+xG, int32(9690960), xH)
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
	Fn2076(m, gc, base.I32_wrap_i64(tK)&-128, Z)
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
	Fn2076(m, nn, xQ, Z)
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
		Fn2076(m, cs, xM, Z)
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
	Fn2076(m, xL, ge, Z)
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
	base.MemoryCopy(m, nq+xR, int32(9690960), xS)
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
	OU = Fn5030(m, h)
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
	Fn2076(m, gj, base.I32_wrap_i64(tO)&-128, aa)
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
	Fn2076(m, nw, x3, aa)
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
		Fn2076(m, cu, xZ, aa)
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
	Fn2076(m, xY, gl, aa)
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
	base.MemoryCopy(m, nz+x4, int32(9690960), x5)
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
	Fn2076(m, oa, gW+16, bW)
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
	Fn2076(m, gq, base.I32_wrap_i64(tS)&-128, ab)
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
	Fn2076(m, nD, yg, ab)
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
		Fn2076(m, cw, yc, ab)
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
	Fn2076(m, yb, gs, ab)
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
	Fn2076(m, gw, base.I32_wrap_i64(tU)&-128, ac)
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
	Fn2076(m, nJ, yo, ac)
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
		Fn2076(m, cx, yk, ac)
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
	Fn2076(m, yj, gy, ac)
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
	Fn2076(m, gB, base.I32_wrap_i64(tW)&-128, ad)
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
	Fn2076(m, nP, yw, ad)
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
		Fn2076(m, cy, ys, ad)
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
	Fn2076(m, yr, gD, ad)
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
	Fn2076(m, gG, base.I32_wrap_i64(tY)&-128, ae)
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
	Fn2076(m, nV, yE, ae)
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
		Fn2076(m, cz, yA, ae)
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
	Fn2076(m, yz, gI, ae)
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
	Fn2076(m, gM, base.I32_wrap_i64(t0)&-128, af)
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
	Fn2076(m, n1, yM, af)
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
		Fn2076(m, cA, yI, af)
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
	Fn2076(m, yH, gO, af)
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
	Fn2076(m, gR, base.I32_wrap_i64(t2)&-128, ag)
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
	Fn2076(m, n7, yU, ag)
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
		Fn2076(m, cB, yQ, ag)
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
	Fn2076(m, yP, gT, ag)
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
	base.MemoryCopy(m, oa+yV, int32(9690960), yW)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 9690244
	y1 = 120
	m.StepsLeft = b - 1
	y2 = Fn903(m, oc, y1, 8997843, d)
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
	O6 = int32(*(*uint8)(unsafe.Add(a, uint32(oh&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(gY))) = uint8(O6)
	gY = gY + oj
	og = og - oj
	gZ = gZ - oj
	oh = int32(uint32(oh) >> 6)
	goto gI
gL:
	Pa = int32(*(*uint8)(unsafe.Add(a, uint32(ok&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(g0))) = uint8(Pa)
	zc = 1
	g0 = g0 + zc
	g1 = g1 - zc
	ok = int32(uint32(ok) >> 6)
	goto gK
gN:
	Pe = int32(*(*uint8)(unsafe.Add(a, uint32(ol&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(g2))) = uint8(Pe)
	zf = 1
	g2 = g2 + zf
	g3 = g3 - zf
	ol = int32(uint32(ol) >> 6)
	goto gM
gP:
	op = 1
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(on&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(g4))) = uint8(Pi)
	g4 = g4 + op
	om = om - op
	g5 = g5 - op
	on = int32(uint32(on) >> 6)
	goto gO
gR:
	Pm = int32(*(*uint8)(unsafe.Add(a, uint32(oq&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(g6))) = uint8(Pm)
	zi = 1
	g6 = g6 + zi
	g7 = g7 - zi
	oq = int32(uint32(oq) >> 6)
	goto gQ
gT:
	Pq = int32(*(*uint8)(unsafe.Add(a, uint32(or&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(g8))) = uint8(Pq)
	zl = 1
	g8 = g8 + zl
	g9 = g9 - zl
	or = int32(uint32(or) >> 6)
	goto gS
gV:
	ov = 1
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(ot&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(ha))) = uint8(Pu)
	ha = ha + ov
	os = os - ov
	hb = hb - ov
	ot = int32(uint32(ot) >> 6)
	goto gU
gX:
	Py = int32(*(*uint8)(unsafe.Add(a, uint32(ow&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hc))) = uint8(Py)
	zo = 1
	hc = hc + zo
	hd = hd - zo
	ow = int32(uint32(ow) >> 6)
	goto gW
gZ:
	PC = int32(*(*uint8)(unsafe.Add(a, uint32(ox&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(he))) = uint8(PC)
	zr = 1
	he = he + zr
	hf = hf - zr
	ox = int32(uint32(ox) >> 6)
	goto gY
g1:
	oB = 1
	PG = int32(*(*uint8)(unsafe.Add(a, uint32(oz&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hg))) = uint8(PG)
	hg = hg + oB
	oy = oy - oB
	hh = hh - oB
	oz = int32(uint32(oz) >> 6)
	goto g0
g3:
	PK = int32(*(*uint8)(unsafe.Add(a, uint32(oC&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hi))) = uint8(PK)
	zu = 1
	hi = hi + zu
	hj = hj - zu
	oC = int32(uint32(oC) >> 6)
	goto g2
g5:
	PO = int32(*(*uint8)(unsafe.Add(a, uint32(oD&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(PO)
	zx = 1
	hk = hk + zx
	hl = hl - zx
	oD = int32(uint32(oD) >> 6)
	goto g4
g7:
	oH = 1
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(oF&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hm))) = uint8(PS)
	hm = hm + oH
	oE = oE - oH
	hn = hn - oH
	oF = int32(uint32(oF) >> 6)
	goto g6
g9:
	PW = int32(*(*uint8)(unsafe.Add(a, uint32(oI&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(ho))) = uint8(PW)
	zA = 1
	ho = ho + zA
	hp = hp - zA
	oI = int32(uint32(oI) >> 6)
	goto g8
hb:
	P0 = int32(*(*uint8)(unsafe.Add(a, uint32(oJ&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hq))) = uint8(P0)
	zD = 1
	hq = hq + zD
	hr = hr - zD
	oJ = int32(uint32(oJ) >> 6)
	goto ha
hd:
	oN = 1
	P4 = int32(*(*uint8)(unsafe.Add(a, uint32(oL&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(P4)
	hs = hs + oN
	oK = oK - oN
	ht = ht - oN
	oL = int32(uint32(oL) >> 6)
	goto hc
hf:
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(oO&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hu))) = uint8(P8)
	zG = 1
	hu = hu + zG
	hv = hv - zG
	oO = int32(uint32(oO) >> 6)
	goto he
hh:
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(oP&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hw))) = uint8(Qc)
	zJ = 1
	hw = hw + zJ
	hx = hx - zJ
	oP = int32(uint32(oP) >> 6)
	goto hg
hj:
	oT = 1
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(oR&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hy))) = uint8(Qg)
	hy = hy + oT
	oQ = oQ - oT
	hz = hz - oT
	oR = int32(uint32(oR) >> 6)
	goto hi
hl:
	Qk = int32(*(*uint8)(unsafe.Add(a, uint32(oU&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hA))) = uint8(Qk)
	zM = 1
	hA = hA + zM
	hB = hB - zM
	oU = int32(uint32(oU) >> 6)
	goto hk
hn:
	Qo = int32(*(*uint8)(unsafe.Add(a, uint32(oV&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(hC))) = uint8(Qo)
	zP = 1
	hC = hC + zP
	hD = hD - zP
	oV = int32(uint32(oV) >> 6)
	goto hm
hp:
	Qq = int32(*(*uint8)(unsafe.Add(a, uint32(oW&63)+uint32(_consts[51]))))
	*(*uint8)(unsafe.Add(a, uint32(zQ))) = uint8(Qq)
	zS = 1
	hE = hE + zS
	hF = hF - zS
	oW = int32(uint32(oW) >> 6)
	goto ho
hq:
	*(*int32)(unsafe.Add(a, _consts[38])) = 68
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
	base.MemoryCopy(m, oY+zU, int32(9690960), zV)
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
	Fn4982(m, ml)
	a = m.M
	b = m.StepsLeft
	Qs = m.ExcPending
	if Qs != 0 {
		goto a
	}
	goto hJ
hK:
	m.StepsLeft = b - 1
	Fn4982(m, mo)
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
	Fn4982(m, aA)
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
	o7 = 8997924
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
	QH = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
	QL = Fn5030(m, Aq)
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
	Fn2073(m, hM, Aw, y)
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
	Fn2073(m, pp, 64, y)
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
		Fn2073(m, cD, AA, y)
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
	Fn2073(m, Ax, Ay, y)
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
	Fn2073(m, hR, AF, y)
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
	Fn2073(m, pw, 64, y)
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
		Fn2073(m, cF, AJ, y)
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
	Fn2073(m, AG, AH, y)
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
	Fn2073(m, hW, AO, l)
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
	Fn2073(m, pD, 64, l)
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
		Fn2073(m, cH, AS, l)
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
	Fn2073(m, AP, AQ, l)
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
	Fn2073(m, h1, AX, l)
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
	Fn2073(m, pK, 64, l)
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
		Fn2073(m, cJ, A1, l)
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
	Fn2073(m, AY, AZ, l)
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
	Fn2073(m, h6, A6, l)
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
	Fn2073(m, pR, 64, l)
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
		Fn2073(m, cL, Ba, l)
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
	Fn2073(m, A7, A8, l)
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
	base.MemoryCopy(m, pU+ia, int32(9690176), Bi)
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
	Fn2073(m, ig, Bt, ah)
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
	Fn2073(m, pZ, 64, ah)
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
		Fn2073(m, cN, Bx, ah)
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
	Fn2073(m, Bu, Bv, ah)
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
	Fn2073(m, il, BC, ai)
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
	Fn2073(m, p6, 64, ai)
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
		Fn2073(m, cP, BG, ai)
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
	Fn2073(m, BD, BE, ai)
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
	Fn2073(m, is, BL, aj)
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
	Fn2073(m, qd, 64, aj)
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
		Fn2073(m, cR, BP, aj)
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
	Fn2073(m, BM, BN, aj)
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
	Fn2073(m, ix, BU, ak)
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
	Fn2073(m, qk, 64, ak)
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
		Fn2073(m, cT, BY, ak)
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
	Fn2073(m, BV, BW, ak)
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
	base.MemoryCopy(m, qn+iB, int32(9690176), B6)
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
	Fn2073(m, iF, Ch, al)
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
	Fn2073(m, qt, 64, al)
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
		Fn2073(m, cV, Cl, al)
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
	Fn2073(m, Ci, Cj, al)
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
	base.MemoryCopy(m, qw+iJ, int32(9690176), Ct)
	goto dx
dz:
	CB = *(*int32)(unsafe.Add(a, uint32(b1+ep)))
	CC = 16711935
	*(*int32)(unsafe.Add(a, uint32(av+ep))) = base.I32_rotr(CB&CC, int32(8)) | base.I32_rotr(CB, int32(24))&CC
	ep = ep + 4
	goto dy
dA:
	m.StepsLeft = b - 1
	QY = Fn5030(m, i)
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
	Fn2073(m, iN, CH, am)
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
	Fn2073(m, qD, 64, am)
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
		Fn2073(m, cX, CL, am)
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
	Fn2073(m, CI, CJ, am)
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
	base.MemoryCopy(m, qG+iR, int32(9690176), CT)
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
	Fn2073(m, rn, js+8, b6)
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
	Fn2073(m, iV, C6, an)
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
	Fn2073(m, qL, 64, an)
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
		Fn2073(m, c0, Da, an)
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
	Fn2073(m, C7, C8, an)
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
	Fn2073(m, i1, Df, ao)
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
	Fn2073(m, qS, 64, ao)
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
		Fn2073(m, c2, Dj, ao)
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
	Fn2073(m, Dg, Dh, ao)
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
	Fn2073(m, i6, Do, ap)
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
	Fn2073(m, qZ, 64, ap)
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
		Fn2073(m, c4, Ds, ap)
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
	Fn2073(m, Dp, Dq, ap)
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
	Fn2073(m, jb, Dx, aq)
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
	Fn2073(m, q6, 64, aq)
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
		Fn2073(m, c6, DB, aq)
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
	Fn2073(m, Dy, Dz, aq)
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
	Fn2073(m, jh, DG, ar)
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
	Fn2073(m, rd, 64, ar)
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
		Fn2073(m, c8, DK, ar)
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
	Fn2073(m, DH, DI, ar)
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
	Fn2073(m, jm, DP, as)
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
	Fn2073(m, rk, 64, as)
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
		Fn2073(m, da, DT, as)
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
	Fn2073(m, DQ, DR, as)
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
	base.MemoryCopy(m, rn+jq, int32(9690176), D1)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 9689845
	Ee = 120
	m.StepsLeft = b - 1
	Ef = Fn903(m, rp, Ee, 8997843, e)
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
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(rt&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(ju))) = uint8(Rh)
	Ep = 1
	ju = ju + Ep
	rt = int32(uint32(rt) >> 6)
	jv = jv - Ep
	goto d6
d9:
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(ru&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jw))) = uint8(Rl)
	Es = 1
	jw = jw + Es
	jx = jx - Es
	ru = int32(uint32(ru) >> 6)
	goto d8
eb:
	ry = 1
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(rw&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jy))) = uint8(Rp)
	jy = jy + ry
	rv = rv - ry
	jz = jz - ry
	rw = int32(uint32(rw) >> 6)
	goto ea
ed:
	Rt = int32(*(*uint8)(unsafe.Add(a, uint32(rz&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jA))) = uint8(Rt)
	Ev = 1
	jA = jA + Ev
	jB = jB - Ev
	rz = int32(uint32(rz) >> 6)
	goto ec
ef:
	Rx = int32(*(*uint8)(unsafe.Add(a, uint32(rA&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jC))) = uint8(Rx)
	Ey = 1
	jC = jC + Ey
	jD = jD - Ey
	rA = int32(uint32(rA) >> 6)
	goto ee
eh:
	rE = 1
	RB = int32(*(*uint8)(unsafe.Add(a, uint32(rC&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jE))) = uint8(RB)
	jE = jE + rE
	rB = rB - rE
	jF = jF - rE
	rC = int32(uint32(rC) >> 6)
	goto eg
ej:
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(rF&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jG))) = uint8(RF)
	EB = 1
	jG = jG + EB
	jH = jH - EB
	rF = int32(uint32(rF) >> 6)
	goto ei
el:
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(rG&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jI))) = uint8(RJ)
	EE = 1
	jI = jI + EE
	jJ = jJ - EE
	rG = int32(uint32(rG) >> 6)
	goto ek
en:
	rK = 1
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(rI&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jK))) = uint8(RN)
	jK = jK + rK
	rH = rH - rK
	jL = jL - rK
	rI = int32(uint32(rI) >> 6)
	goto em
ep:
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(rL&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(RR)
	EH = 1
	jM = jM + EH
	jN = jN - EH
	rL = int32(uint32(rL) >> 6)
	goto eo
er:
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(rM&63)+uint32(_consts[52]))))
	*(*uint8)(unsafe.Add(a, uint32(jO))) = uint8(RT)
	EK = 1
	jO = jO + EK
	rM = int32(uint32(rM) >> 6)
	jP = jP - EK
	goto eq
es:
	*(*int32)(unsafe.Add(a, _consts[38])) = 68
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
	base.MemoryCopy(m, rO+jQ, int32(9690176), EQ)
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
	Fn4982(m, ph)
	a = m.M
	b = m.StepsLeft
	RV = m.ExcPending
	if RV != 0 {
		goto a
	}
	goto eL
eM:
	m.StepsLeft = b - 1
	Fn4982(m, pk)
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
	Fn4982(m, aV)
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
	R9 = int32(*(*uint8)(unsafe.Add(a, uint32(E5)+uint32(_consts[53]))))
	Sa = *(*int32)(unsafe.Add(a, uint32(R9&1<<2)+uint32(_consts[54])))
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
		Sf = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[55])))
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
		Sk = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, _consts[38])) = 28
	FT = 0
	goto cf
f:
	*(*int32)(unsafe.Add(a, _consts[38])) = E7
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
	ex = Fn23713(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ey = Fn5030(m, ex&-8+24)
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
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(Sv)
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
	sn = 46026144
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
	Sx = int32(*(*uint8)(unsafe.Add(a, uint32(j0<<6+9688944+df&32+sl&F0+int32(uint32(df)>>(uint(F1)%32))&15))))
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
	SP = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[56]))))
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
	SB = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[57]))))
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
		SN = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[58]))))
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
	F5 = j3 + 46050720 + j5
	*(*int32)(unsafe.Add(a, uint32(F5))) = aw
	F6 = j5 + (j3 + 46042528)
	*(*int32)(unsafe.Add(a, uint32(F6))) = aw
	F7 = j5 + (j3 + 46058912)
	*(*int32)(unsafe.Add(a, uint32(F7))) = aw
	F8 = j5 + (j3 + 46067104)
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
	SC = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[59]))))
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
	SE = *(*int32)(unsafe.Add(a, uint32(Ga+9688816-128)))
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
	SG = *(*int32)(unsafe.Add(a, uint32(Ge+9688816-128)))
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
	SD = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[60])))
	Gb = j8 | SD
	*(*int32)(unsafe.Add(a, uint32(F6))) = Gb
	st = j6
	su = Gb
	goto r0
r1:
	SF = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[60])))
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
	Gh = j4 + 46079392 + ka
	*(*int32)(unsafe.Add(a, uint32(Gh))) = eD
	Gi = ka + (j4 + 46075296)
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
	Go = ka + (j4 + 46087584)
	*(*int32)(unsafe.Add(a, uint32(Go))) = eG
	Gp = ka + (j4 + 46083488)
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
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[61]))))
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
	SM = *(*int32)(unsafe.Add(a, uint32(Gq+9688848-96)))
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
	SH = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[61]))))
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
	SJ = *(*int32)(unsafe.Add(a, uint32(Gj+9688832-112)))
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
	SI = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[62])))
	Gk = sz | SI
	*(*int32)(unsafe.Add(a, uint32(Gi))) = Gk
	Gm = Gk
	Gn = sA
	goto r7
r4:
	SL = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[63])))
	Gr = sD | SL
	*(*int32)(unsafe.Add(a, uint32(Gp))) = Gr
	Gt = sC
	Gu = Gr
	goto r5
rN:
	SQ = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+uint32(_consts[64]))))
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
	Gw = kb<<10 + 46091680 + eK<<2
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
	SR = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[59]))))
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
	ST = *(*int32)(unsafe.Add(a, uint32(SS<<2)+uint32(_consts[60])))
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
	UW = *(*int32)(unsafe.Add(a, _consts[65]))
	UX = *(*int32)(unsafe.Add(a, _consts[66]))
	UY = *(*int32)(unsafe.Add(a, _consts[67]))
	UZ = *(*int32)(unsafe.Add(a, _consts[68]))
	U0 = *(*int32)(unsafe.Add(a, _consts[69]))
	U1 = *(*int32)(unsafe.Add(a, _consts[70]))
	U2 = *(*int32)(unsafe.Add(a, _consts[71]))
	U3 = *(*int32)(unsafe.Add(a, _consts[72]))
	U4 = *(*int32)(unsafe.Add(a, _consts[73]))
	U5 = *(*int32)(unsafe.Add(a, _consts[74]))
	U6 = *(*int32)(unsafe.Add(a, _consts[75]))
	U7 = *(*int32)(unsafe.Add(a, _consts[76]))
	U8 = *(*int32)(unsafe.Add(a, _consts[77]))
	U9 = *(*int32)(unsafe.Add(a, _consts[78]))
	Va = *(*int32)(unsafe.Add(a, _consts[79]))
	Vb = *(*int32)(unsafe.Add(a, _consts[80]))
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
	Vo = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[81])))
	Je = 6
	Jf = int32(uint32(dr)>>(uint(Je)%32)) & bm
	Vp = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[82])))
	Jg = 14
	Jh = int32(uint32(dr)>>(uint(Jg)%32)) & bm
	Vq = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[83])))
	Ji = 22
	Jj = int32(uint32(dr)>>(uint(Ji)%32)) & bm
	Vr = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[84])))
	Jk = dq << (uint(Jc) % 32) & bm
	Vs = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[85])))
	Jl = int32(uint32(dq)>>(uint(Je)%32)) & bm
	Vt = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[86])))
	Jm = int32(uint32(dq)>>(uint(Jg)%32)) & bm
	Vu = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[87])))
	Jn = int32(uint32(dq)>>(uint(Ji)%32)) & bm
	Vv = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = Vo | (Vp | (Vq | (Vr | (Vs | (Vt | (Vu | Vv))))))
	Vw = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[89])))
	Vx = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[90])))
	Vy = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[91])))
	Vz = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[92])))
	VA = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[93])))
	VB = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[94])))
	VC = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[95])))
	VD = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = Vw | (Vx | (Vy | (Vz | (VA | (VB | (VC | VD))))))
	VE = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+11)) = uint8(VE)
	ds = *(*int32)(unsafe.Add(a, uint32(o)+12))
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>26))+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(VF)
	ax = 63
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>8)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+3)) = uint8(VG)
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>14)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(VH)
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>20)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(VI)
	eP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Jo = 2
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(eP<<(uint(Jo)%32)&60)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+10)) = uint8(VJ)
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>4)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+9)) = uint8(VK)
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>10)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+8)) = uint8(VL)
	Jp = 16
	Jq = ds<<(uint(Jp)%32) | int32(uint32(eP)>>(uint(Jp)%32))
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(Jq&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+7)) = uint8(VM)
	VN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eP)>>22)&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+6)) = uint8(VN)
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ds)>>(uint(Jo)%32))&ax)+uint32(_consts[97]))))
	*(*uint8)(unsafe.Add(a, uint32(J)+4)) = uint8(VO)
	VP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Jq)>>12)&ax)+uint32(_consts[97]))))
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
	eQ = Fn23713(m, dt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eR = Fn5030(m, eQ&-8+24)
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
	Tw = int32(*(*uint8)(unsafe.Add(a, uint32(Hj)+uint32(_consts[97]))))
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
	Tx = int32(*(*uint8)(unsafe.Add(a, uint32(Ho)+uint32(_consts[97]))))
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
	Un = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[1])))
	Ip = Ie << (uint(bk) % 32) & bl
	Uo = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[2])))
	Iq = Ig << (uint(bk) % 32) & bl
	Up = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[3])))
	Ir = Ii << (uint(bk) % 32) & bl
	Uq = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[4])))
	Is = Ik << (uint(bk) % 32) & bl
	Ur = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[5])))
	It = Il << (uint(bk) % 32) & bl
	Us = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[6])))
	Iu = Im << (uint(bk) % 32) & bl
	Ut = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[7])))
	Iv = In << (uint(bk) % 32) & bl
	Uu = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[8])))
	Iw = Un | (Uo | (Up | (Uq | (Ur | (Us | (Ut | Uu))))))
	Uv = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[9])))
	Uw = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[10])))
	Ux = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[11])))
	Uy = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[12])))
	Uz = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[13])))
	UA = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[14])))
	UB = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[15])))
	UC = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[16])))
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
	UD = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+uint32(_consts[17]))))
	kv = Iy + UD
	IA = 28 - kv
	kw = int32(int64(int32(uint32(Ix)>>(uint(IA)%32))) | int64(Ix<<(uint(kv)%32)))
	IB = 12
	dn = 508
	IC = int32(uint32(kw)>>(uint(IB)%32)) & dn
	UE = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[18])))
	ID = 19
	IE = int32(uint32(kw)>>(uint(ID)%32)) & dn
	UF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[19])))
	IF = 5
	IG = int32(uint32(kw)>>(uint(IF)%32)) & dn
	UG = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[20])))
	IH = 127
	II = 2
	IJ = kw & IH << (uint(II) % 32)
	UH = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[21])))
	kx = int32(int64(Iw<<(uint(kv)%32)) | int64(int32(uint32(Iw)>>(uint(IA)%32))))
	IK = int32(uint32(kx)>>(uint(ID)%32)) & dn
	UI = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[22])))
	IL = int32(uint32(kx)>>(uint(IB)%32)) & dn
	UJ = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[23])))
	IM = int32(uint32(kx)>>(uint(IF)%32)) & dn
	UK = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[24])))
	IN = kx & IH << (uint(II) % 32)
	UL = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[25])))
	IO = UE | UF | UG | UH | UI | UJ | UK | UL
	*(*int32)(unsafe.Add(a, uint32(kt+Iz))) = IO
	*(*int32)(unsafe.Add(a, uint32(ku+Iz))) = IO
	UM = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[26])))
	UN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[27])))
	UO = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[28])))
	UP = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[29])))
	UQ = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[30])))
	UR = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[31])))
	US = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[32])))
	UT = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[33])))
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
	TA = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[65])))
	Hx = 6
	dk = 1020
	Hy = int32(uint32(kp)>>(uint(Hx)%32)) & dk
	TB = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[66])))
	Hz = 14
	HA = int32(uint32(kp)>>(uint(Hz)%32)) & dk
	TC = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[67])))
	HB = 22
	HC = int32(uint32(kp)>>(uint(HB)%32)) & dk
	TD = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[68])))
	HD = ko & Hu << (uint(Hv) % 32)
	TE = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[69])))
	HE = int32(uint32(ko)>>(uint(Hx)%32)) & dk
	TF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[70])))
	HF = int32(uint32(ko)>>(uint(Hz)%32)) & dk
	TG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[71])))
	HG = int32(uint32(ko)>>(uint(HB)%32)) & dk
	TH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[72])))
	TI = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[73])))
	TJ = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[74])))
	TK = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[75])))
	TL = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[76])))
	TM = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[77])))
	TN = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[78])))
	TO = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[79])))
	TP = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[80])))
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
	T1 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[81])))
	HV = 6
	HW = int32(uint32(dm)>>(uint(HV)%32)) & bj
	T2 = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[82])))
	HX = 14
	HY = int32(uint32(dm)>>(uint(HX)%32)) & bj
	T3 = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[83])))
	HZ = 22
	H0 = int32(uint32(dm)>>(uint(HZ)%32)) & bj
	T4 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[84])))
	H1 = dl << (uint(HT) % 32) & bj
	T5 = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[85])))
	H2 = int32(uint32(dl)>>(uint(HV)%32)) & bj
	T6 = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[86])))
	H3 = int32(uint32(dl)>>(uint(HX)%32)) & bj
	T7 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[87])))
	H4 = int32(uint32(dl)>>(uint(HZ)%32)) & bj
	T8 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = T1 | (T2 | (T3 | (T4 | (T5 | (T6 | (T7 | T8))))))
	T9 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[89])))
	Ua = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[90])))
	Ub = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[91])))
	Uc = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[92])))
	Ud = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[93])))
	Ue = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[94])))
	Uf = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[95])))
	Ug = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[96])))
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
		TS = int32(*(*uint8)(unsafe.Add(a, uint32(HO&HP)+uint32(_consts[98]))))
		kq = 2
		TT = *(*int32)(unsafe.Add(a, uint32(TS<<(uint(kq)%32))+uint32(_consts[99])))
		HQ = 12
		TU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(HO)>>(uint(HQ)%32)))+uint32(_consts[100]))))
		TV = *(*int32)(unsafe.Add(a, uint32(TU<<(uint(kq)%32))+uint32(_consts[101])))
		TW = *(*int32)(unsafe.Add(a, uint32(eM+(v+208))))
		HR = HM ^ TW ^ HN
		TX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(HR)>>(uint(HQ)%32)))+uint32(_consts[102]))))
		TY = *(*int32)(unsafe.Add(a, uint32(TX<<(uint(kq)%32))+uint32(_consts[103])))
		TZ = int32(*(*uint8)(unsafe.Add(a, uint32(HR&HP)+uint32(_consts[104]))))
		T0 = *(*int32)(unsafe.Add(a, uint32(TZ<<(uint(kq)%32))+uint32(_consts[105])))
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
		Vf = int32(*(*uint8)(unsafe.Add(a, uint32(I7&I8)+uint32(_consts[98]))))
		kz = 2
		Vg = *(*int32)(unsafe.Add(a, uint32(Vf<<(uint(kz)%32))+uint32(_consts[99])))
		I9 = 12
		Vh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I7)>>(uint(I9)%32)))+uint32(_consts[100]))))
		Vi = *(*int32)(unsafe.Add(a, uint32(Vh<<(uint(kz)%32))+uint32(_consts[101])))
		Vj = *(*int32)(unsafe.Add(a, uint32(eO+(s+IY))))
		Ja = I5 ^ Vj ^ I6
		Vk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Ja)>>(uint(I9)%32)))+uint32(_consts[102]))))
		Vl = *(*int32)(unsafe.Add(a, uint32(Vk<<(uint(kz)%32))+uint32(_consts[103])))
		Vm = int32(*(*uint8)(unsafe.Add(a, uint32(Ja&I8)+uint32(_consts[104]))))
		Vn = *(*int32)(unsafe.Add(a, uint32(Vm<<(uint(kz)%32))+uint32(_consts[105])))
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
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	dc = Fn3215(m, l4, 8556461, 8477248)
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
	ri = Fn2720(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = ri
bp:
	if bL == 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	rn = Fn23713(m, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	d = Fn2722(m, bL, l1, rn)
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
	h1 = 8390017
	rv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rw = Fn23713(m, h0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h2 = Fn4552(m, rv, h0, rw)
	a = m.M
	b = m.StepsLeft
	if h2 == 0 {
		goto bv
	}
	rx = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.StepsLeft = b - 1
	ry = Fn23713(m, h1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rz = Fn4552(m, rx, h1, ry)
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
	Fn2723(m, d)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rD = Fn3211(m, l1, l2, 8, 0, l4)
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
	Fn3110(m, l0, l4, l3, 65, 8641031, 0)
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
	de = *(*int32)(unsafe.Add(a, _consts[106]))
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
	df = Fn3240(m, de)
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
	Fn4525(m, 8571434, c)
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
	hL = 8593089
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
	Fn3216(m, iS, 8612402, 8694110, iT)
	a = m.M
	b = m.StepsLeft
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4698(m, iT)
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
	sK = Fn5063(m, c+1392, dH, 0)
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
	s6 = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, uint32(jj)+23)) = s6
	CW = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(jj)+16)) = CW
	if j == 0 {
		goto f
	}
	jk = 8556461
	jl = 8549632
	s7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	s8 = Fn23713(m, jk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jm = Fn4552(m, s7, jk, s8)
	a = m.M
	b = m.StepsLeft
	if jm == 0 {
		goto b0
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(jm)))
	m.StepsLeft = b - 1
	ta = Fn23713(m, jl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tb = Fn4552(m, s9, jl, ta)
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
	to = Fn5063(m, c+1392, dR, 0)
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
	ts = Fn3181(m, E, js+16, dS)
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
	Fn3110(m, l0, l4, l3, 60, 8389978, dT)
	a = m.M
	b = m.StepsLeft
	tx = m.ExcPending
	if tx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ty = Fn3171(m, E, 3)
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
	Fn4982(m, aO)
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
	tD = Fn3186(m, P, c+208, 1023, 0)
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
	tG = Fn838(m, P, 57, 0)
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
	tI = Fn839(m, P, 1)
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
	Fn3212(m, f, l4)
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
	jI = 8556461
	jJ = 8474135
	tT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	tU = Fn23713(m, jI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jK = Fn4552(m, tT, jI, tU)
	a = m.M
	b = m.StepsLeft
	if jK == 0 {
		goto cm
	}
	tV = *(*int32)(unsafe.Add(a, uint32(jK)))
	m.StepsLeft = b - 1
	tW = Fn23713(m, jJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tX = Fn4552(m, tV, jJ, tW)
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
	t0 = Fn4711(m, aQ, 0)
	a = m.M
	b = m.StepsLeft
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	v = t0
w:
	jL = 8556461
	jM = 8735458
	t2 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	t3 = Fn23713(m, jL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jN = Fn4552(m, t2, jL, t3)
	a = m.M
	b = m.StepsLeft
	if jN == 0 {
		goto cp
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(jN)))
	m.StepsLeft = b - 1
	t5 = Fn23713(m, jM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	t6 = Fn4552(m, t4, jM, t5)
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
	uj = Fn5063(m, c+1232, d3, 0)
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
	km = 8556461
	kn = 8588842
	uJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	uK = Fn23713(m, km)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ko = Fn4552(m, uJ, km, uK)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		goto cF
	}
	uL = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.StepsLeft = b - 1
	uM = Fn23713(m, kn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uN = Fn4552(m, uL, kn, uM)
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
	u5 = Fn5063(m, c+1232, eg, 0)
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
	u8 = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(kE)+23)) = u8
	CX = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(kE)+16)) = CX
	if j == ei {
		Z = ei
		aa = ei
		goto z
	}
cK:
	kF = 8556461
	kG = 8549632
	u9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	va = Fn23713(m, kF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kH = Fn4552(m, u9, kF, va)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		goto cL
	}
	vb = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.StepsLeft = b - 1
	vc = Fn23713(m, kG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	vd = Fn4552(m, vb, kG, vc)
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
	eX = Fn2817(m, wD)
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
	wG = Fn5063(m, c+208, e0, 0)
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
	Fn4982(m, eX)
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
	wN = Fn5063(m, c+208, e3, 0)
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
	a9 = Fn5035(m, s, 1, H, 24)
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
	ba = Fn931(m, cp+16, w9)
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
	xb = Fn5063(m, c+1232, fg, 0)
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
	CY = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(fh)+29)) = CY
	CZ = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(fh)+24)) = CZ
	C0 = *(*int64)(unsafe.Add(a, _consts[113]))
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
	Fn3176(m, l4, 3, bc, bc, bc, bc, bc)
	a = m.M
	b = m.StepsLeft
	xp = m.ExcPending
	if xp != 0 {
		goto a
	}
ae:
	m.StepsLeft = b - 1
	Fn4982(m, cp)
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
	Fn4982(m, ba)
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
	xs = *(*int32)(unsafe.Add(a, _consts[114]))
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
	xu = Fn5063(m, c+1232, fm, 0)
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
	xx = int32(*(*uint16)(unsafe.Add(a, _consts[115])))
	*(*uint16)(unsafe.Add(a, uint32(mE)+20)) = uint16(xx)
	xy = *(*int32)(unsafe.Add(a, _consts[116]))
	*(*int32)(unsafe.Add(a, uint32(mE)+16)) = xy
	xz = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(xz)+12)) = mC
	xA = *(*int32)(unsafe.Add(a, _consts[114]))
	m.StepsLeft = b - 1
	Fn2818(m, c+1232, xA, 8606236)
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
	xD = Fn5063(m, c+1232, fp, 0)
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
	nf = 8556461
	ng = 8445924
	ye = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	yf = Fn23713(m, nf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nh = Fn4552(m, ye, nf, yf)
	a = m.M
	b = m.StepsLeft
	if nh == 0 {
		goto dl
	}
	yg = *(*int32)(unsafe.Add(a, uint32(nh)))
	m.StepsLeft = b - 1
	yh = Fn23713(m, ng)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yi = Fn4552(m, yg, ng, yh)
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
	ni = 46097900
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
	ym = Fn5063(m, c+1232, fG, 0)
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
	yp = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(nn)+24)) = yp
	C3 = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(nn)+16)) = C3
	m.StepsLeft = b - 1
	Fn2818(m, c+1232, fD, 8445935)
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
	ys = Fn5063(m, c+1232, fK, 0)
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
	n1 = 8556461
	n2 = 8438704
	y7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	y8 = Fn23713(m, n1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n3 = Fn4552(m, y7, n1, y8)
	a = m.M
	b = m.StepsLeft
	if n3 == 0 {
		goto dw
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(n3)))
	m.StepsLeft = b - 1
	za = Fn23713(m, n2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	zb = Fn4552(m, y9, n2, za)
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
	zC = Fn5063(m, c+1232, f3, 0)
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
	zP = Fn3181(m, f, oJ+16, cK)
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
	zU = Fn3179(m, f)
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
	zW = Fn3186(m, f, oK, 127, c+204)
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
	oZ = 8556461
	o0 = 8479532
	z1 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	z2 = Fn23713(m, oZ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o1 = Fn4552(m, z1, oZ, z2)
	a = m.M
	b = m.StepsLeft
	if o1 == 0 {
		goto dL
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(o1)))
	m.StepsLeft = b - 1
	z4 = Fn23713(m, o0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	z5 = Fn4552(m, z3, o0, z4)
	a = m.M
	b = m.StepsLeft
	gd = z5
dM:
	if gd == 0 {
		ge = f8
		goto aj
	}
	m.StepsLeft = b - 1
	z6 = Fn4737(m, gd)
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
	Fn3176(m, l4, 9, 2, c+1264, gs, pq, pq)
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
	bp = Fn5030(m, T&-8+24)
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
	Az = Fn4602(m, Ay, c+208)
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
	AB = Fn3179(m, f)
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
	k = Fn3186(m, f, pv, pv, c+208)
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
	AI = Fn2819(m, l0, f, l4, l3, c+1416, k, c+208, bo, l7, c+1392)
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
	AL = Fn3171(m, f, 3)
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
	Fn2723(m, ad)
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
	Fn1405(m, q9)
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
	Fn4982(m, O)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto l
i:
	m.StepsLeft = b - 1
	Fn2723(m, d)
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
	Fn4982(m, D)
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
	E = Fn837(m, O+16, sn, l3, 2, iF, iG, l4, c+1260, iF)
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
	Fn23726(m, O)
	a = m.M
	b = m.StepsLeft
	goto l
eh:
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+8)))
	if sj == 5 {
		goto ei
	}
	m.StepsLeft = b - 1
	C9 = Fn4722(m, aL)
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
	CV = int64(*(*int32)(unsafe.Add(a, _consts[119])))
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
	iv = 8422637
	se = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	sf = Fn23713(m, iu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iw = Fn4552(m, se, iu, sf)
	a = m.M
	b = m.StepsLeft
	if iw == 0 {
		goto el
	}
	sg = *(*int32)(unsafe.Add(a, uint32(iw)))
	m.StepsLeft = b - 1
	sh = Fn23713(m, iv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	si = Fn4552(m, sg, iv, sh)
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
	in = Fn23705(m, l1, im)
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
	iq = Fn23705(m, l1, ip)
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
	rH = Fn23708(m, l2, 8966690)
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
	h6 = 8556461
	h7 = 8626767
	rK = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rL = Fn23713(m, h6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h8 = Fn4552(m, rK, h6, rL)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		goto eu
	}
	rM = *(*int32)(unsafe.Add(a, uint32(h8)))
	m.StepsLeft = b - 1
	rN = Fn23713(m, h7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rO = Fn4552(m, rM, h7, rN)
	a = m.M
	b = m.StepsLeft
	dt = rO
ev:
	if dt == 0 {
		aI = ds
		goto av
	}
	m.StepsLeft = b - 1
	rP = Fn4737(m, dt)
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
	ib = 8485294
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
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(rT)+uint32(_consts[120]))))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(rS)+uint32(_consts[120]))))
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
	ih = 8390017
	rX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	rY = Fn23713(m, ig)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ii = Fn4552(m, rX, ig, rY)
	a = m.M
	b = m.StepsLeft
	if ii == 0 {
		goto ez
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ii)))
	m.StepsLeft = b - 1
	r0 = Fn23713(m, ih)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	r1 = Fn4552(m, rZ, ih, r0)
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
	hQ = 8556461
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
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(rq)+uint32(_consts[120]))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(rp)+uint32(_consts[120]))))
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
	hX = 8485294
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
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[120]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(rs)+uint32(_consts[120]))))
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
	Fn3110(m, l0, l4, l3, 36, 8487324, 0)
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
	ik = 8559402
eJ:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ik
	m.StepsLeft = b - 1
	il = Fn4498(m, 0, 8787202, c+192)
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
	ik = 8612402
	goto eJ
at:
	m.StepsLeft = b - 1
	Fn3110(m, l0, l4, l3, 61, 8482222, 0)
	a = m.M
	b = m.StepsLeft
	r9 = m.ExcPending
	if r9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2723(m, d)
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
	Fn4982(m, t)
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
	Fn23726(m, t)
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
	Fn3110(m, l0, l4, l3, 64, 8418850, c+176)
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
	Fn23726(m, D)
	a = m.M
	b = m.StepsLeft
	goto i
ed:
	m.StepsLeft = b - 1
	sp = Fn3180(m, E, 4, 0, iG)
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
	Fn3110(m, l0, l4, l3, 60, 8524179, c+160)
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
	Fn4982(m, bT)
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
	iM = 8612402
	iN = 8694110
	sz = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	sA = Fn23713(m, iM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iO = Fn4552(m, sz, iM, sA)
	a = m.M
	b = m.StepsLeft
	if iO == 0 {
		goto eL
	}
	sB = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.StepsLeft = b - 1
	sC = Fn23713(m, iN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sD = Fn4552(m, sB, iN, sC)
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
	sO = Fn5063(m, c+1392, bW, 0)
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
	sS = Fn5063(m, c+1392, bX, 0)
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
	sZ = Fn5063(m, c+1392, aM, 0)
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
	s3 = Fn5063(m, c+1392, dL, 0)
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
	tl = Fn2814(m, jn+16, c+1392)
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
	ti = Fn2814(m, th+16, c+1392)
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
	Fn3217(m, jv)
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
	Fn3110(m, l0, l4, l3, 56, 8389978, jB)
	a = m.M
	b = m.StepsLeft
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	tL = Fn3171(m, P, 3)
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
	Fn3217(m, jA)
	a = m.M
	b = m.StepsLeft
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	goto cg
aB:
	m.StepsLeft = b - 1
	Cp = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	Cq = m.ExcPending
	if Cq != 0 {
		goto a
	}
	qF = 0
	m.StepsLeft = b - 1
	Fn3110(m, l0, l4, l3, 62, qE, qF)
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
	BO = Fn23713(m, g1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	K = Fn2722(m, bL, g1, BO)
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
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(BU)+uint32(_consts[120]))))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(BT)+uint32(_consts[120]))))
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
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(BX)+uint32(_consts[120]))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(BW)+uint32(_consts[120]))))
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
	Fn2723(m, d)
	a = m.M
	b = m.StepsLeft
	BY = m.ExcPending
	if BY != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+208))
	qq = 8961346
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
	B1 = Fn23599(m, hm)
	a = m.M
	b = m.StepsLeft
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(hl))))
	m.StepsLeft = b - 1
	B3 = Fn23599(m, B2)
	a = m.M
	b = m.StepsLeft
	if B1-B3 == 0 {
		goto e7
	}
e8:
	B9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	Ca = Fn2821(m, B9)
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
	Cd = Fn2821(m, Cc)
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
	Cg = Fn2821(m, Cf)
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
	Cj = Fn2813(m, l0, qC, l2, l3, l4, d4-1, qD, l7)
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
	Fn4982(m, Cn)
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
	Fn4982(m, BL)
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
	BJ = Fn4496(m, c+208, 0, 8512008, c - -64)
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
	tO = Fn3180(m, f, 5, 1, 0)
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
	Fn3176(m, l4, 2, aP, aP, aP, aP, aP)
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
	ua = Fn5063(m, c+1232, dZ, 0)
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
	dV = 8823195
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
	ue = Fn5063(m, c+1232, b3, 0)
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
	d5 = Fn23713(m, l1)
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
	un = Fn5063(m, c+1232, b5, 0)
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
	ur = Fn5063(m, c+1232, b7, 0)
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
	uv = Fn5063(m, c+1232, b8, 0)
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
	uB = Fn5063(m, c+1232, al, 0)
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
	uG = Fn5063(m, c+1232, ca, 0)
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
	uP = Fn5063(m, c+1232, ea, 0)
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
	uS = int32(*(*uint16)(unsafe.Add(a, _consts[121])))
	*(*uint16)(unsafe.Add(a, uint32(ku)+20)) = uint16(uS)
	uT = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(ku)+16)) = uT
	uU = *(*int32)(unsafe.Add(a, uint32(c)+1232))
	*(*int32)(unsafe.Add(a, uint32(uU)+12)) = ks
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+8)))
	if uV == 5 {
		goto fv
	}
	m.StepsLeft = b - 1
	Db = Fn4722(m, aR)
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
	Fn5066(m, c+1232, 8871373, c+144)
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
	uZ = Fn5063(m, c+1232, ed, 0)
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
	o = Fn5040(m, ep, kY)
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
	aW = Fn5030(m, an&-8+24)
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
	lb = 8578843
	m.StepsLeft = b - 1
	lc = Fn23713(m, lb)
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
	lf = 8706279
	m.StepsLeft = b - 1
	lg = Fn23713(m, lf)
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
	lj = 8578837
	m.StepsLeft = b - 1
	lk = Fn23713(m, lj)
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
	at = Fn23721(m, ln, 8912388)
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
	au = Fn23721(m, lp, 8912336)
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
	av = Fn23721(m, ls, 8912736)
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
	aw = Fn23721(m, lv, 8912690)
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
	ax = Fn23721(m, ly, 8912808)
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
	ay = Fn23721(m, lB, 8912911)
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
	az = Fn23721(m, lE, 8912672)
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
	aA = Fn23721(m, e, 8912684)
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
	vy = Fn1587(m, kX, 3)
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
	cf = Fn1587(m, kV, 3)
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
	Fn4982(m, aU)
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
	vk = Fn5063(m, c+208, em, 0)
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
	vo = Fn5063(m, c+208, en, 0)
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
	Fn4982(m, r)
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
	aV = Fn5030(m, am&-8+24)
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
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(vH)+uint32(_consts[120]))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(vI)
	aX = aX + 1
	goto fF
fH:
	k3 = 8630569
	m.StepsLeft = b - 1
	k4 = Fn23713(m, k3)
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
	k7 = 8681493
	m.StepsLeft = b - 1
	k8 = Fn23713(m, k7)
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
	vO = Fn2822(m, w)
	a = m.M
	b = m.StepsLeft
	w = vO
	goto L
gD:
	m.StepsLeft = b - 1
	vK = Fn23715(m, w, k3, k4)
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
	aY = Fn2822(m, k5)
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
	vM = Fn23713(m, aY)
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
	vU = Fn2822(m, x)
	a = m.M
	b = m.StepsLeft
	x = vU
	goto M
gE:
	m.StepsLeft = b - 1
	vQ = Fn23715(m, x, k7, k8)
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
	a0 = Fn2822(m, k9)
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
	vS = Fn23713(m, a0)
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
	v0 = Fn2822(m, y)
	a = m.M
	b = m.StepsLeft
	y = v0
	goto I
fJ:
	m.StepsLeft = b - 1
	vW = Fn23715(m, y, lb, lc)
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
	a2 = Fn2822(m, ld)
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
	vY = Fn23713(m, a2)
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
	v6 = Fn2822(m, z)
	a = m.M
	b = m.StepsLeft
	z = v6
	goto J
fK:
	m.StepsLeft = b - 1
	v2 = Fn23715(m, z, lf, lg)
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
	a4 = Fn2822(m, lh)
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
	v4 = Fn23713(m, a4)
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
	wc = Fn2822(m, A)
	a = m.M
	b = m.StepsLeft
	A = wc
	goto K
fL:
	m.StepsLeft = b - 1
	v8 = Fn23715(m, A, lj, lk)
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
	a6 = Fn2822(m, ll)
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
	wa = Fn23713(m, a6)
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
	Fn4982(m, o)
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
	wv = Fn23713(m, eT)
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
	Fn4982(m, F)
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
	w8 = *(*int32)(unsafe.Add(a, _consts[123]))
	cp = w8
	goto c0
cX:
	m.StepsLeft = b - 1
	e5 = Fn2817(m, l9)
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
	wT = Fn5063(m, c+208, e8, 0)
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
	Fn4982(m, e5)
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
	ab = Fn5030(m, H&-8+24)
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
	xf = Fn5063(m, c+1232, bb, 0)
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
	xj = Fn5063(m, c+1232, fj, 0)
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
	Fn23726(m, ba)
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
	xJ = Fn5063(m, c+1232, fs, 0)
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
	xM = int32(*(*uint16)(unsafe.Add(a, _consts[124])))
	*(*uint16)(unsafe.Add(a, uint32(mO)+20)) = uint16(xM)
	xN = *(*int32)(unsafe.Add(a, _consts[125]))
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
	xP = Fn5063(m, c+1232, ct, 0)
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
	xT = Fn5063(m, c+1232, cv, 0)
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
	x0 = Fn5063(m, c+1232, fw, 0)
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
	x4 = Fn5063(m, c+1232, fx, 0)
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
	ya = Fn5063(m, c+1232, fA, 0)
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
	yd = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, uint32(fC)+31)) = yd
	C1 = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(fC)+24)) = C1
	C2 = *(*int64)(unsafe.Add(a, _consts[128]))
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
	nu = 8556461
	nv = 8438704
	yx = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	m.StepsLeft = b - 1
	yy = Fn23713(m, nu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nw = Fn4552(m, yx, nu, yy)
	a = m.M
	b = m.StepsLeft
	if nw == 0 {
		goto hQ
	}
	yz = *(*int32)(unsafe.Add(a, uint32(nw)))
	m.StepsLeft = b - 1
	yA = Fn23713(m, nv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	yB = Fn4552(m, yz, nv, yA)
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
	yG = Fn5063(m, c+1232, fO, 0)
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
	C4 = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(nC)+24)) = C4
	C5 = *(*int64)(unsafe.Add(a, _consts[130]))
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
	cC = Fn23713(m, S)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto h3
	}
	fS = cC
h4:
	m.StepsLeft = b - 1
	yX = Fn5063(m, c+1232, fS, 0)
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
	Fn4982(m, S)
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
	yN = Fn5063(m, c+1232, bh, 0)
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
	yR = Fn5063(m, c+1232, fQ, 0)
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
	y1 = Fn5063(m, c+1232, fT, 0)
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
	zL = Fn5063(m, c+1232, f7, 0)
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
	zg = Fn5063(m, c+1232, fW, 0)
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
	C6 = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(oa)+24)) = C6
	C7 = *(*int64)(unsafe.Add(a, _consts[130]))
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
	zn = Fn5063(m, c+1232, bj, 0)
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
	zr = Fn5063(m, c+1232, fY, 0)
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
	zw = Fn5063(m, c+1232, f0, 0)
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
	base.MemoryCopy(m, os+f1+16, int32(9058781), int32(49))
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = or
	ot = 0
	m.StepsLeft = b - 1
	Fn3108(m, l0, l4, l3, 8, ot, 63, 8776124, ot)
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
	zH = Fn5063(m, c+1232, cJ, 0)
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
	zS = Fn4556(m)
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
	BD = Fn3171(m, f, 3)
	a = m.M
	b = m.StepsLeft
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	qa = 0
	m.StepsLeft = b - 1
	Fn3110(m, l0, l4, l3, 60, 9010620, qa)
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
	Fn3176(m, l4, 10, 2, c+1264, 403, pr, pr)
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
	z8 = Fn3179(m, f)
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
	Aa = Fn3186(m, f, o2, 127, c+204)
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
	o4 = 8953215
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
	Ae = Fn23599(m, gl)
	a = m.M
	b = m.StepsLeft
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	m.StepsLeft = b - 1
	Ag = Fn23599(m, Af)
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
	Ac = Fn23599(m, bm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Ad = Fn23599(m, gi)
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
	As = Fn3186(m, f, gw, gw, gw)
	a = m.M
	b = m.StepsLeft
	At = m.ExcPending
	if At != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4982(m, As)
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
	Fn3176(m, l4, 6, cT, pG, cT, cT, cT)
	a = m.M
	b = m.StepsLeft
	A1 = m.ExcPending
	if A1 != 0 {
		goto a
	}
a9:
	m.StepsLeft = b - 1
	A2 = Fn3171(m, f, 3)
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
	Fn3110(m, l0, l4, l3, 60, 8523923, c+16)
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
	Fn4982(m, bq)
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
	AQ = Fn5063(m, c+1416, gA, 0)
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
		qE = 9010838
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
	qE = 9010898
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
	AV = Fn2819(m, l0, f, l4, l3, c+1416, pE, pE, bo, l7, c+1392)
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
	Fn1405(m, pH)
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
	BA = Fn4496(m, c+208, 0, 8512239, c+80)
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
	pJ = 8961346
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
	A7 = Fn23599(m, gG)
	a = m.M
	b = m.StepsLeft
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	m.StepsLeft = b - 1
	A9 = Fn23599(m, A8)
	a = m.M
	b = m.StepsLeft
	if A7-A9 == 0 {
		goto r
	}
	pP = 8961205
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
	Bc = Fn23599(m, gM)
	a = m.M
	b = m.StepsLeft
	Bd = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	m.StepsLeft = b - 1
	Be = Fn23599(m, Bd)
	a = m.M
	b = m.StepsLeft
	if Bc-Be == 0 {
		goto r
	}
	pV = 8961354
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
	Bh = Fn23599(m, gS)
	a = m.M
	b = m.StepsLeft
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	m.StepsLeft = b - 1
	Bj = Fn23599(m, Bi)
	a = m.M
	b = m.StepsLeft
	if Bh-Bj == 0 {
		goto r
	}
	p1 = 8961214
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
	Bm = Fn23599(m, gY)
	a = m.M
	b = m.StepsLeft
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(gX))))
	m.StepsLeft = b - 1
	Bo = Fn23599(m, Bn)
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
	A5 = Fn23599(m, bt)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A6 = Fn23599(m, gD)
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
	Ba = Fn23599(m, bv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bb = Fn23599(m, gJ)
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
	Bf = Fn23599(m, bx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bg = Fn23599(m, gP)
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
	Bk = Fn23599(m, bz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Bl = Fn23599(m, gV)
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
	Bq = Fn23713(m, bA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gZ = Fn23701(m, bA, 47, Bq+1)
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
	Bt = Fn4496(m, c+204, 0, 8514001, c+128)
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
	Bv = Fn4496(m, c+204, 0, 8514041, c+96)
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
	Br = Fn4496(m, c+204, 0, 8514041, c+112)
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
	Fn3110(m, l0, l4, l3, 61, 8523947, c+32)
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
	Fn3110(m, l0, l4, l3, 61, 8523947, c+48)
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
	BZ = Fn23599(m, bD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B0 = Fn23599(m, hj)
	a = m.M
	b = m.StepsLeft
	if BZ != B0 {
		hl = bC
		hm = bD
		goto aF
	}
	goto jB
e7:
	qw = 8961205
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
	B6 = Fn23599(m, hs)
	a = m.M
	b = m.StepsLeft
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(hr))))
	m.StepsLeft = b - 1
	B8 = Fn23599(m, B7)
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
	B4 = Fn23599(m, bF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	B5 = Fn23599(m, hp)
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
	Fn4982(m, bG)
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
	Fn4982(m, bH)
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
	Fn4982(m, V)
	a = m.M
	b = m.StepsLeft
	Cy = m.ExcPending
	if Cy != 0 {
		goto a
	}
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn4982(m, qI)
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
	Fn3176(m, l4, 7, cX, cX, cX, cX, qM)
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
	CM = Fn23713(m, c8)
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
	Fn3176(m, l4, 7, hG, hG, hG, CQ, CR)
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
	CH = Fn3180(m, g, 5, af, 0)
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
	Fn1408(m, g+8, q5)
	a = m.M
	b = m.StepsLeft
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
	goto bn
	goto bn
}
func Fn4855(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, kM, c, kN, kO, F, kP, p, bq, br, kQ, kR, kS, at, kT, kU int32
	var kV, kW, kX, au, kY, bs, kZ, k0, bt, k1, bu, eG, k2, eH, k3, W int32
	var eI, eJ, k4, k5, k6, k7, eK, eL, k8, k9, la, bv, lb, lc, ld, le int32
	var lf, lg, lh, li, f, lj, bw, bx, lk, eM, by, bz, bA, eN, eO, eP int32
	var bB, eQ, bC, eR, eS, bD, ll, eT, lm, ln, bE, eU, lo, lp, bF, bG int32
	var lq, eV, bH, eW, av, aw, lr, eX, ls, lt, eY, bI, eZ, bJ, e0, lu int32
	var ax, lv, ay, lw, e1, lx, ly, lz, lA, lB, lC, e2, lD, lE, lF, bK int32
	var lG, lH, lI, lJ, e3, e4, lK, e5, bL, lL, lM, lN, lO, e6, lP, e7 int32
	var lQ, e8, lR, j, lS, lT, lU, lV, e9, fa, lW, lX, lY, lZ, fb, l1 int32
	var l2, l3, az, l4, bM, l5, l6, bN, l7, bO, fc, l8, fd, l9, X, fe int32
	var ff, ma, mb, fg, mc, md, fh, me, mf, mg, fi, mh, mi, mj, fj, mk int32
	var ml, mm, bP, mn, mo, mp, mq, fk, Y, k, fl, mr, ms, fm, mt, fn int32
	var mu, mv, mw, mx, my, fo, mz, fp, mA, fq, mB, mC, fr, mD, fs, ft int32
	var bQ, bR, bS, bT, mE, mF, fu, fv, bU, mG, mH, mI, mJ, mK, fw, mL int32
	var mM, fx, mN, mO, bV, mP, aA, aB, fy, fz, fA, mQ, mR, fB, mS, mT int32
	var aC, mU, fC, mV, mW, mX, bW, mY, fD, mZ, fE, m0, bX, bY, m1, m2 int32
	var fF, m3, m4, aD, fG, m5, m6, bZ, fH, fI, b0, fJ, m7, fK, b1, fL int32
	var m8, m9, fM, na, nb, aE, nc, nd, fN, l, ne, nf, ng, fO, fP, nh int32
	var b2, b3, ni, fQ, nj, fR, nk, fS, nl, nm, nn, no, b4, np, fT, nq int32
	var fU, nr, ns, nt, nu, nv, fV, fW, nw, nx, ny, nz, nA, fX, fY, fZ int32
	var nB, nC, nD, b5, nE, nF, nG, f0, nH, nI, nJ, nK, nL, nM, nN, aF int32
	var nO, nP, nQ, nR, b6, nS, nT, nU, nV, f1, nW, f2, nX, f3, f4, f5 int32
	var nY, nZ, n0, n1, n2, n3, b7, n4, n5, n6, n7, n8, b8, n9, oa, ob int32
	var oc, od, oe, f6, of, og, oh, oi, oj, ok, b9, ol, om, on, oo, op int32
	var oq, G, or, os, ot, ou, ov, ca, ow, ox, oy, oz, oA, oB, oC, oD int32
	var f7, oE, f8, oF, f9, oG, oH, oI, oJ, oK, oL, oM, oN, cb, oO, oP int32
	var oQ, cc, aG, oR, aH, H, ga, Z, aI, aJ, gb, oS, oT, gc, oU, cd int32
	var ce, gd, ge, oV, oW, gf, oX, n, gg, gh, cf, aK, cg, oY, aL, gi int32
	var oZ, o0, gj, gk, gl, I, gm, o1, o2, o3, o4, gn, o5, o6, o7, o8 int32
	var gp, gq, gr, o9, pa, aM, gs, J, pb, aN, pc, ch, pd, pe, ci, pf int32
	var cj, gt, pg, gu, ph, aa, gv, pi, pj, pk, gw, pl, pm, pn, gx, gy int32
	var aO, gz, gA, po, pp, gB, pq, gC, pr, gD, ps, pt, pu, pv, gE, pw int32
	var px, py, pz, pA, pB, pC, pD, gF, pE, gG, pF, gH, pG, pH, pI, pJ int32
	var pK, ck, pL, pM, pN, gI, pO, pP, gJ, pQ, pR, aP, ab, aQ, cl, cm int32
	var gK, cn, pS, pT, gL, pU, pV, pW, pX, pY, pZ, p0, p1, gM, p2, gN int32
	var p3, gO, p4, p5, co, gP, cp, p6, gQ, p7, gR, p8, gS, p9, qa, qb int32
	var K, gT, qc, qd, qe, gU, gV, qf, cq, ac, cr, cs, gW, gX, qg, gY int32
	var qh, aR, ct, qi, aS, gZ, cu, cv, qj, qk, ad, ql, qm, cw, aT, qn int32
	var aU, qo, g0, cx, qp, qq, g1, qr, qs, g2, cy, qt, cz, qu, qv, qw int32
	var g3, qx, g4, qy, qz, cA, qA, qB, o, t, qC, cB, qD, g5, aV, cC int32
	var aW, qE, aX, g6, qF, qG, qH, g7, qI, qJ, qK, g8, qL, qM, qN, qO int32
	var qP, g9, aY, qQ, ha, qR, qS, qT, hb, qU, qV, qW, qX, hc, qY, hd int32
	var qZ, q0, q1, cD, he, hf, hg, q2, aZ, cE, q3, hh, q4, a0, q5, hi int32
	var q6, hj, q7, hk, q8, q9, ra, hl, rb, rc, rd, re, rf, rg, rh, hm int32
	var ri, hn, rj, ho, rk, hp, rl, rm, rn, hq, ro, hr, rp, hs, rq, ht int32
	var rr, rs, rt, hu, ru, rv, rw, cF, rx, hv, hw, ry, rz, rA, hx, rB int32
	var hy, rC, rD, rE, cG, rF, hz, hA, rG, hB, rH, hC, rI, hD, rJ, rK int32
	var rL, rM, rN, rO, hE, rP, rQ, hF, rR, hG, rS, rT, rU, rV, rW, rX int32
	var rY, rZ, hH, r0, h, r1, hI, hJ, r2, r3, cH, cI, r4, hK, cJ, hL int32
	var a1, a2, r5, hM, r6, r7, hN, cK, hO, cL, hP, r8, hQ, r9, sa, sb int32
	var sc, hR, sd, se, ae, hS, sf, A, hT, sg, sh, si, sj, hU, hV, sk int32
	var hW, cM, cN, cO, sl, cP, sm, sn, hX, so, v, sp, hY, hZ, cQ, cR int32
	var cS, cT, sq, sr, h0, h1, cU, ss, st, cV, su, sv, sw, sx, sy, sz int32
	var sA, sB, cW, cX, cY, cZ, h2, a3, sC, sD, q, h3, sE, h4, r, L int32
	var af, sF, sG, sH, sI, sJ, sK, sL, sM, ag, sN, sO, sP, sQ, sR, s int32
	var c0, sS, sT, sU, B, sV, c1, h5, sW, sX, c2, c3, sY, h6, c4, h7 int32
	var a4, a5, sZ, h8, s0, s1, h9, c5, ia, c6, c7, c8, c9, s2, ib, da int32
	var db, dc, ic, id, ie, dd, ig, de, s3, s4, s5, ih, s6, s7, ii, ij int32
	var df, s8, s9, ta, tb, tc, td, te, ik, tf, tg, th, ti, tj, il, tk int32
	var im, dg, dh, tl, tm, di, dj, N, tn, in, to, tp, tq, io, tr, ts int32
	var ip, iq, tt, ir, tu, is, tv, it, tw, dk, i, tx, dl, ty, tz, tA int32
	var tB, dm, dn, tC, iu, tD, tE, tF, tG, tH, iv, tI, tJ, tK, tL, tM int32
	var tN, tO, tP, iw, a6, tQ, a7, O, ix, tR, iy, tS, a8, tT, tU, iz int32
	var a9, iA, do, tV, tW, tX, tY, dp, ba, tZ, t0, ah, t1, t2, dq, iB int32
	var iC, t3, iD, dr, ds, iE, iF, t4, iG, iH, iI, t5, iJ, t6, t7, t8 int32
	var t9, ua, iK, w, iL, iM, ub, iN, iO, dt, du, dv, iP, uc, bb, ud int32
	var iQ, ai, ue, uf, dw, ug, iR, iS, iT, uh, iU, ui, uj, uk, P, ul int32
	var iV, iW, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, dx, iX, iY, uD, iZ, bc, uE, uF, uG, uH, dy, uI, uJ int32
	var g, i0, Q, i1, i2, dz, i3, uK, i4, i5, dA, aj, dB, bd, i6, ak int32
	var uL, e, uM, uN, uO, uP, uQ, uR, uS, uT, i7, uU, i8, R, al, uV int32
	var uW, dC, i9, uX, uY, dD, dE, uZ, ja, dF, jb, be, bf, u0, jc, u1 int32
	var u2, jd, dG, je, dH, jf, jg, u3, jh, u4, u5, u6, u7, ji, u8, u9 int32
	var dI, jj, jk, va, jl, dJ, vb, vc, vd, ve, jm, bg, vf, vg, vh, jn int32
	var dK, am, vi, vj, jo, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu int32
	var vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, u, vI, vJ int32
	var C, vK, S, vL, vM, jp, vN, vO, dL, vP, vQ, jq, jr, bh, dM, vR int32
	var js, vS, vT, vU, vV, jt, vW, vX, vY, vZ, ju, v0, v1, dN, jv, jw int32
	var jx, jy, v2, v3, jz, v4, jA, an, v5, v6, dO, x, v7, v8, v9, wa int32
	var jB, jC, jD, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn int32
	var jE, jF, jG, dP, dQ, wo, dR, wp, y, wq, wr, jH, jI, jJ, jK, dS int32
	var dT, dU, dV, ws, wt, jL, jM, dW, wu, wv, ww, wx, wy, jN, wz, jO int32
	var wA, jP, wB, wC, wD, dX, jQ, jR, dY, dZ, d0, d1, wE, wF, jS, jT int32
	var d2, wG, jU, jV, jW, d3, d4, d5, d6, wH, wI, jX, jY, d7, wJ, jZ int32
	var wK, d8, d9, ea, eb, wL, bi, wM, j0, wN, j1, ec, ed, ee, wO, ef int32
	var wP, wQ, wR, j2, j3, wS, wT, wU, wV, wW, wX, ao, wY, D, wZ, bj int32
	var w0, j4, w1, w2, eg, j5, w3, eh, j6, j7, w4, j8, w5, w6, w7, w8 int32
	var w9, xa, xb, ap, E, j9, xc, xd, ka, xe, ei, ej, kb, xf, ek, el int32
	var xg, xh, xi, xj, xk, xl, xm, T, em, en, eo, kc, xn, kd, xo, ke int32
	var xp, kf, xq, xr, bk, xs, bl, kg, kh, xt, xu, xv, U, ep, xw, eq int32
	var xx, xy, aq, er, bm, ki, bn, es, et, kj, xz, kk, xA, kl, xB, km int32
	var xC, xD, bo, xE, xF, xG, xH, kn, ko, eu, kp, ev, kq, xI, z, xJ int32
	var xK, xL, xM, xN, xO, kr, ks, xP, ew, ex, xQ, ey, ez, eA, kt, ku int32
	var kv, eB, kw, eC, xR, xS, xT, xU, kx, xV, xW, xX, ky, xY, xZ, x0 int32
	var x1, x2, x3, kz, x4, x5, x6, kA, x7, x8, x9, ya, yb, yc, yd, bp int32
	var ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, kB, yp, yq, yr, kC int32
	var ys, yt, eD, yu, yv, yw, kD, yx, kE, yy, kF, yz, yA, yB, yC, yD int32
	var kG, V, kH, kI, yE, yF, kJ, yG, yH, yI, yJ, yK, yL int32
	var yM, kK, ar, eE, yN, yO, as, eF, yP, yQ, kL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lo, mc, mu, mM, mQ, mS, nZ, n2, og, oj, oJ, oM, o1, pB, pD, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pO, qo, rd, rg, rv, r2, r9, sW, td, uP, uX, wm, xh, x7, yb, yl
	_, _ = yp, yA
	d = 0
	kM = m.G0
	c = kM - 592
	m.G0 = c
	if l0 == d {
		goto f
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[131])) = kN
	kO = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if kO&1 == 0 {
		goto C
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(F == 70)|base.B2i32(F == 132)|(base.B2i32(F == 138)|base.B2i32(F == 279))|(base.B2i32(F == 539)|base.B2i32(F == 776)) != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn4865(m, 0)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
C:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	switch p - 262 {
	case 0:
		goto aJ
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 18:
		goto h
	case 14:
		goto aK
	case 15:
		goto aL
	case 16:
		goto aM
	case 17:
		goto aN
	case 19:
		goto aO
	case 20:
		goto aP
	case 21:
		goto aQ
	case 22:
		goto aR
	case 23, 24:
		goto aS
	default:
	}
	switch p - 532 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	case 3, 5, 8, 9, 11, 12:
		goto h
	case 4:
		goto aW
	case 6:
		goto aX
	case 7:
		goto aY
	case 10:
		goto aZ
	case 13:
		goto a0
	default:
	}
	switch p - 68 {
	case 0, 2:
		goto a1
	case 1:
		goto h
	case 3:
		goto a2
	default:
	}
	switch p - 772 {
	case 0:
		goto a3
	case 1, 3:
		goto h
	case 2:
		goto a4
	case 4:
		goto a5
	default:
	}
	switch p - 1024 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	switch p - 132 {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	switch p - 139 {
	case 0:
		goto bb
	case 1, 2, 3:
		goto h
	case 4:
		goto bc
	default:
	}
	switch p - 518 {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
h:
	hE = c + 568
	m.StepsLeft = b - 1
	Fn4866(m, hE, l0)
	a = m.M
	b = m.StepsLeft
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4895(m, hE)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
b:
	yD = *(*int32)(unsafe.Add(a, _consts[133]))
	kG = yD
bf:
	if kG == 0 {
		goto f
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if base.B2i32(V == 70)|base.B2i32(V == 132)|(base.B2i32(V == 138)|base.B2i32(V == 279))|(base.B2i32(V == 539)|base.B2i32(V == 776)) != 0 {
		goto f
	}
	kH = *(*int32)(unsafe.Add(a, _consts[134]))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+64))
	if kI != 0 {
		goto bg
	}
D:
	m.StepsLeft = b - 1
	kJ = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	yH = 105
	*(*uint8)(unsafe.Add(a, uint32(kJ)+24)) = uint8(yH)
	yI = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(kJ)+16)) = yI
f:
	m.G0 = c + 592
	m.StepsLeft = b
	return
E:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8494492, 0)
	a = m.M
	b = m.StepsLeft
	yL = m.ExcPending
	if yL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8444145, 0)
	a = m.M
	b = m.StepsLeft
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8400079, 0)
	a = m.M
	b = m.StepsLeft
	yJ = m.ExcPending
	if yJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = b
	return
a3:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	wY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	wZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	bj = Fn5033(m, 4, wZ, 0)
	a = m.M
	b = m.StepsLeft
	w0 = m.ExcPending
	if w0 != 0 {
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, _consts[135]))
	w1 = *(*int32)(unsafe.Add(a, _consts[136]))
	w2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if w2|ao == 0 {
		goto bh
	}
	eg = *(*int32)(unsafe.Add(a, _consts[137]))
	if eg == 0 {
		goto s
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(eg)+20))
	w3 = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	eh = w3 + j5*24 - 16
	j6 = j5 + 1
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = j6 - 1
	if j7 == 0 {
		goto s
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	j8 = eh - 24
	if w4 == 0 {
		eh = j8
		j6 = j7
		goto bi
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(j8+16)))
	w6 = *(*int32)(unsafe.Add(a, uint32(w5)+4))
	w7 = *(*int32)(unsafe.Add(a, _consts[134]))
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+64))
	if w6 != w8 {
		goto s
	}
	m.StepsLeft = b - 1
	w9 = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	xa = m.ExcPending
	if xa != 0 {
		goto a
	}
	xb = 0
	*(*uint8)(unsafe.Add(a, uint32(w9)+24)) = uint8(xb)
s:
	ap = *(*int32)(unsafe.Add(a, _consts[134]))
	E = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	j9 = E + 1
	*(*int32)(unsafe.Add(a, uint32(ap)+92)) = j9
	xc = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	xd = *(*int32)(unsafe.Add(a, uint32(ap)+100))
	m.StepsLeft = b - 1
	ka = Fn5035(m, xd, 16, j9, 0)
	a = m.M
	b = m.StepsLeft
	xe = m.ExcPending
	if xe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+100)) = ka
	ei = ka + E<<4
	*(*int32)(unsafe.Add(a, uint32(ei)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(ei)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ei))) = xc
	if ao != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, _consts[135])) = E
	m.StepsLeft = b - 1
	Fn4855(m, wY)
	a = m.M
	b = m.StepsLeft
	xj = m.ExcPending
	if xj != 0 {
		goto a
	}
	xk = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if xk != 0 {
		goto bl
	}
bm:
	T = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(em) <= uint32(T) {
		goto bn
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D+12+T<<2)))
	xs = *(*int32)(unsafe.Add(a, uint32(bk)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	kg = 0
	kh = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if kh != 0 {
		goto bo
	}
	U = kg
	ep = em
bp:
	xw = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	m.StepsLeft = b - 1
	eq = Fn5033(m, 4, xw-1, 0)
	a = m.M
	b = m.StepsLeft
	xx = m.ExcPending
	if xx != 0 {
		goto a
	}
	xy = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, _consts[131])) = xy
	aq = T + 1
	er = 0
	bm = kg
	ki = -1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(bn) <= uint32(er) {
		goto br
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bm+(bl+12))))
	xE = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if xE != 64 {
		goto F
	}
	xF = int32(*(*uint16)(unsafe.Add(a, uint32(bo)+2)))
	if xF == 0 {
		goto bs
	}
	xG = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	m.StepsLeft = b - 1
	xH = Fn4820(m, xG)
	a = m.M
	b = m.StepsLeft
	kn = xH
bt:
	if kn != 0 {
		goto F
	}
	ko = *(*int32)(unsafe.Add(a, _consts[134]))
	eu = *(*int32)(unsafe.Add(a, uint32(ko)+64))
	kp = 1
	ev = er + kp
	kq = ev - kp
	if kq|T == 0 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	z = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	xJ = m.ExcPending
	if xJ != 0 {
		goto a
	}
	xK = 363
	*(*uint16)(unsafe.Add(a, uint32(z)+24)) = uint16(xK)
	m.StepsLeft = b - 1
	xL = Fn4846(m, bo)
	a = m.M
	b = m.StepsLeft
	xM = m.ExcPending
	if xM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	xN = Fn4914(m, xL)
	a = m.M
	b = m.StepsLeft
	xO = m.ExcPending
	if xO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = xN
	kr = *(*int32)(unsafe.Add(a, _consts[134]))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+56))
	*(*int32)(unsafe.Add(a, uint32(kr)+56)) = ks + 4
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ks
	if U != 0 {
		goto bw
	}
	xU = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+27)) = uint8(xU)
	kx = -1
bx:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = kx
	if base.B2i32(aq != ep)|base.B2i32(bn != ev) == 0 {
		goto by
	}
bz:
	if bn != ev {
		goto bA
	}
bB:
	er = kq + 1
	bm = bm + 4
	ki = eu
	goto bq
aX:
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jF = *(*int32)(unsafe.Add(a, _consts[133]))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dP = jE + 12
	dQ = d
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wo = *(*int32)(unsafe.Add(a, uint32(jE)+8))
	if uint32(dQ) < uint32(wo) {
		goto bD
	}
	if jG == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4855(m, jG)
	a = m.M
	b = m.StepsLeft
	wT = m.ExcPending
	if wT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = jF
	kG = jF
	goto bf
a1:
	m.StepsLeft = b - 1
	wm = Fn4852(m, 0, l0, 1)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	goto b
a8:
	u = *(*int32)(unsafe.Add(a, _consts[138]))
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+19)))
	if vI&16 != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8489403, 0)
	a = m.M
	b = m.StepsLeft
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	g = *(*int32)(unsafe.Add(a, _consts[138]))
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if i0&268435456 == 0 {
		goto bF
	}
	vo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = vo
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8505265, c+336)
	a = m.M
	b = m.StepsLeft
	vp = m.ExcPending
	if vp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, _consts[138]))
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ub = *(*int32)(unsafe.Add(a, uint32(iK)+8))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	iO = 36
	dt = iK + 12
	du = ub
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(dt)))
	iP = *(*int32)(unsafe.Add(a, uint32(dv)+16))
	uc = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	m.StepsLeft = b - 1
	bb = Fn4803(m, uc+8)
	a = m.M
	b = m.StepsLeft
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	iQ = 0
	if iP == iQ {
		dw = iQ
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(iP)+8))
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if ue&64 != 0 {
		dw = ai
		goto H
	}
	uf = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = uf + 1
	dw = ai
H:
	kK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = kK
	if iL != 0 {
		goto bH
	}
	iS = 0
	eE = kK
bI:
	if base.B2i32(iN&iO != iO) == 0 {
		goto bJ
	}
	iT = c + 568
	m.StepsLeft = b - 1
	Fn4836(m, iT, dv+12, 0)
	a = m.M
	b = m.StepsLeft
	uh = m.ExcPending
	if uh != 0 {
		goto a
	}
	iU = 0
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if base.B2i32(iS&33554431 == iU)|base.B2i32(ui == 11) == iU {
		goto bK
	}
bL:
	yO = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = yO
	m.StepsLeft = b - 1
	P = Fn805(m, w, bb, c+568, iN, dw, c+360)
	a = m.M
	b = m.StepsLeft
	ul = m.ExcPending
	if ul != 0 {
		goto a
	}
	if iM == 0 {
		goto I
	}
	iV = P + 20
	iW = 0
	m.StepsLeft = b - 1
	Fn4860(m, iV, iM, iW, 16, iW)
	a = m.M
	b = m.StepsLeft
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	un = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.StepsLeft = b - 1
	uo = Fn261(m, un, 8760944, 10, 0)
	a = m.M
	b = m.StepsLeft
	if uo != 0 {
		goto bM
	}
bN:
	ur = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.StepsLeft = b - 1
	us = Fn261(m, ur, 8726092, 8, 0)
	a = m.M
	b = m.StepsLeft
	if us == 0 {
		goto I
	}
	ut = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ut | 268435456
	uu = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = uu&-16781313 | 16777216
I:
	dt = dt + 4
	du = du - 1
	goto bG
aY:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, _consts[138]))
	tx = *(*int32)(unsafe.Add(a, uint32(i)+292))
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ty = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(i)+276))
	m.StepsLeft = b - 1
	tA = Fn5031(m, tx, (ty+tz)<<3)
	a = m.M
	b = m.StepsLeft
	tB = m.ExcPending
	if tB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+292)) = tA
	dm = dl + 12
	dn = d
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if uint32(dn) < uint32(tC) {
		goto bP
	}
	if dk == 0 {
		goto b
	}
	a6 = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if uint32(tQ) <= uint32(a6) {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(dk+12+a6<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	tR = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if tR == 540 {
		goto bR
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+2)))
	if dp&16 != 0 {
		goto bS
	}
	if dp&64 != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	ba = Fn5004(m)
	a = m.M
	b = m.StepsLeft
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4909(m, ix, ba)
	a = m.M
	b = m.StepsLeft
	t0 = m.ExcPending
	if t0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = dp
	if O == 0 {
		goto bU
	}
	ah = *(*int32)(unsafe.Add(a, uint32(O)+8))
	t1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+4)))
	if t1&64 != 0 {
		dq = ah
		goto J
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = t2 + 1
	dq = ah
J:
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = dq
	iB = ba
	iC = 296
bV:
	t3 = *(*int32)(unsafe.Add(a, _consts[138]))
	iD = iC + t3
	dr = *(*int32)(unsafe.Add(a, uint32(iD)))
	if dr == 0 {
		goto bW
	}
	ds = dr
	iE = -1
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = iE + 1
	t4 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if t4 != 0 {
		ds = ds + 4
		iE = iF
		goto bX
	}
	iG = iF
bY:
	iH = iG << 2
	m.StepsLeft = b - 1
	iI = Fn5031(m, dr, iH+8)
	a = m.M
	b = m.StepsLeft
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	iJ = iI + iH
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iB
	*(*int32)(unsafe.Add(a, uint32(iJ+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(iD))) = iI
	a6 = a6 + 1
	goto bQ
a2:
	it = 0
	m.StepsLeft = b - 1
	Fn4854(m, it, l0, it)
	a = m.M
	b = m.StepsLeft
	tw = m.ExcPending
	if tw != 0 {
		goto a
	}
	goto b
a0:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	tk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	im = *(*int32)(unsafe.Add(a, uint32(tk)+8))
	dg = il + 12
	dh = d
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = *(*int32)(unsafe.Add(a, uint32(il)+8))
	if uint32(tl) <= uint32(dh) {
		goto b
	}
	tm = *(*int32)(unsafe.Add(a, uint32(im)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dg)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+8))
	N = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	tn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.StepsLeft = b - 1
	in = Fn4908(m, im+16, tm, N+16, tn)
	a = m.M
	b = m.StepsLeft
	to = m.ExcPending
	if to != 0 {
		goto a
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if tp&64 != 0 {
		goto K
	}
	tq = *(*int32)(unsafe.Add(a, uint32(N)))
	io = tq - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = io
	if io != 0 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn4982(m, N)
	a = m.M
	b = m.StepsLeft
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = in
	ts = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if ts&64 != 0 {
		goto b0
	}
	ip = 262
b1:
	*(*int32)(unsafe.Add(a, uint32(dj)+16)) = ip
	m.StepsLeft = b - 1
	iq = Fn610(m, 143, di)
	a = m.M
	b = m.StepsLeft
	tt = m.ExcPending
	if tt != 0 {
		goto a
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if ir != 0 {
		goto b2
	}
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(di)+2)))
	is = tu
b3:
	*(*uint16)(unsafe.Add(a, uint32(iq)+2)) = uint16(is)
	m.StepsLeft = b - 1
	Fn4907(m, iq)
	a = m.M
	b = m.StepsLeft
	tv = m.ExcPending
	if tv != 0 {
		goto a
	}
	dg = dg + 4
	dh = dh + 1
	goto bZ
bc:
	m.StepsLeft = b - 1
	Fn4907(m, l0)
	a = m.M
	b = m.StepsLeft
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	goto b
bb:
	cW = d
	cX = d
	cY = d
	cZ = l0 + 12
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(cW) < uint32(h2) {
		goto b5
	}
	if cY == 0 {
		goto b
	}
	if 3 <= uint32(h2) {
		goto b6
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = df
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn4860(m, c+544, s8, df, 64, df)
	a = m.M
	b = m.StepsLeft
	s9 = m.ExcPending
	if s9 != 0 {
		goto a
	}
	ta = 210
	*(*uint8)(unsafe.Add(a, uint32(cX)+24)) = uint8(ta)
	tb = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(tb)
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 13
	tc = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = tc
	m.StepsLeft = b - 1
	td = Fn4906(m, c+568)
	a = m.M
	b = m.StepsLeft
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, _consts[134]))
	tf = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	*(*int32)(unsafe.Add(a, uint32(ik)+4)) = tf | 268435456
	goto b
aZ:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	sf = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if sf == 0 {
		goto b7
	}
	if ae == 0 {
		goto b8
	}
	sh = *(*int32)(unsafe.Add(a, _consts[140]))
	if sh == 0 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8749631, 0)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	rW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+8))
	rY = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if rY == 1 {
		goto cb
	}
cc:
	hH = *(*int32)(unsafe.Add(a, _consts[141]))
	r0 = *(*int32)(unsafe.Add(a, uint32(hH)+12))
	m.StepsLeft = b - 1
	h = Fn4818(m, 10697904, 24, hH+16, r0, 0)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, _consts[142]))
	hJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hJ == 0 {
		goto cd
	}
	cH = hJ
ce:
	cI = *(*int32)(unsafe.Add(a, uint32(hI)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(cI+(r4|cH)<<2)))
	if hK == -1 {
		goto L
	}
	cJ = hK + cI
	hL = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if hL == h {
		cL = cJ
		goto M
	}
	a1 = cJ
	a2 = hL
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if base.B2i32(a2 == 0)|base.B2i32(r5 != cH) != 0 {
		goto N
	}
	hM = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	r6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hM != r6 {
		goto N
	}
	m.StepsLeft = b - 1
	r7 = Fn23700(m, a2+16, h+16, hM)
	a = m.M
	b = m.StepsLeft
	if r7 == 0 {
		cL = a1
		goto M
	}
N:
	hN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if hN == -1 {
		goto L
	}
	cK = hN + cI
	hO = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if hO != h {
		a1 = cK
		a2 = hO
		goto cf
	}
	cL = cK
M:
	hP = cL
cg:
	if hP == 0 {
		goto ch
	}
ci:
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if sb&64 != 0 {
		goto b
	}
	sc = *(*int32)(unsafe.Add(a, uint32(h)))
	hR = sc - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = hR
	if hR != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, h)
	a = m.M
	b = m.StepsLeft
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	goto b
aQ:
	m.StepsLeft = b - 1
	Fn4866(m, 0, l0)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	goto b
aJ:
	m.StepsLeft = b - 1
	Fn4904(m, l0)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	goto b
bd:
	hG = c + 568
	m.StepsLeft = b - 1
	Fn4903(m, hG, l0, 1, 0)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4895(m, hG)
	a = m.M
	b = m.StepsLeft
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	goto f
be:
	hF = 0
	m.StepsLeft = b - 1
	Fn4902(m, hF, l0, hF)
	a = m.M
	b = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto f
cj:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8704761, 0)
	a = m.M
	b = m.StepsLeft
	rO = m.ExcPending
	if rO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8704844, 0)
	a = m.M
	b = m.StepsLeft
	rN = m.ExcPending
	if rN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8838719, c)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8640561, 0)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8494473, 0)
	a = m.M
	b = m.StepsLeft
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	if p == 285 {
		goto co
	}
	hD = 8660856
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = hD
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8752368, c+112)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if p == 285 {
		goto cq
	}
	hC = 8660856
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hC
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8483586, c+96)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	if p == 285 {
		goto ct
	}
	hB = 8660856
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hB
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8420926, c+16)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l
	if l == 1 {
		goto cw
	}
	hz = 8524199
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = hz
	if fO == 285 {
		goto cy
	}
	hA = 8660856
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hA
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8512216, c+80)
	a = m.M
	b = m.StepsLeft
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8494492, 0)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gT = c + 568
	qc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4866(m, gT, qc)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4891(m, 70, gT, 1)
	a = m.M
	b = m.StepsLeft
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, _consts[134]))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+44))
	*(*int32)(unsafe.Add(a, uint32(gU)+44)) = gV + 1
	qf = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(qf)
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = gV
	cq = K + 12
	ac = 0
	cr = d
	cs = cq
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cr) < uint32(gW) {
		goto cC
	}
	cw = -1
	aT = ac & 255
	if aT == 0 {
		o = d
		t = cw
		goto e
	}
	qn = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if qn&1 != 0 {
		o = d
		t = cw
		goto e
	}
	aU = 4
	qo = base.B2i32(aT == aU)
	if aT == aU {
		goto cD
	}
	g0 = 1
cE:
	if uint32(gW) <= uint32(g0) {
		o = d
		t = cw
		goto e
	}
	m.StepsLeft = b - 1
	cx = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	g1 = 0
	m.StepsLeft = b - 1
	Fn4555(m, cx, qq, g1, g1)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = cx
	qs = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(qs)
	if aT == aU {
		goto cF
	}
	g2 = 188
cG:
	m.StepsLeft = b - 1
	cy = Fn4828(m, 0, g2, c+568, c+512)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, _consts[134]))
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+25)))
	if qu != 1 {
		cA = cz
		goto Q
	}
	qv = *(*int32)(unsafe.Add(a, uint32(cz)+124))
	qw = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	g3 = qv + qw<<4
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+9)))
	if qx == 0 {
		cA = cz
		goto Q
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	qy = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = qy + 1
	qz = *(*int32)(unsafe.Add(a, _consts[134]))
	cA = qz
Q:
	qA = *(*int32)(unsafe.Add(a, uint32(cA)+68))
	qB = base.I32_div_s(cy-qA, int32(28))
	o = cx
	t = qB
e:
	qC = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.StepsLeft = b - 1
	cB = Fn5033(m, 4, qC, 0)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	g5 = 0
	aV = g5
	cC = g5
	aW = d
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cC) < uint32(qE) {
		goto cI
	}
	hf = 0
	m.StepsLeft = b - 1
	hg = Fn4890(m, hf)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	aZ = hf
	cE = 0
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(cE) < uint32(q3) {
		goto cK
	}
	if aW&1 != 0 {
		goto R
	}
	hq = *(*int32)(unsafe.Add(a, _consts[134]))
	ro = *(*int32)(unsafe.Add(a, uint32(hq)+68))
	hr = ro + hg*28
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+24)))
	if rp == 42 {
		goto cL
	}
	hs = 8
cM:
	rq = *(*int32)(unsafe.Add(a, uint32(hq)+64))
	*(*int32)(unsafe.Add(a, uint32(hr+hs))) = rq
	if o == 0 {
		goto R
	}
	ht = *(*int32)(unsafe.Add(a, _consts[134]))
	rr = *(*int32)(unsafe.Add(a, uint32(ht)+68))
	rs = *(*int32)(unsafe.Add(a, uint32(ht)+64))
	*(*int32)(unsafe.Add(a, uint32(rr+t*28)+16)) = rs
R:
	rt = *(*int32)(unsafe.Add(a, _consts[134]))
	hu = *(*int32)(unsafe.Add(a, uint32(rt)+64))
	ru = *(*int32)(unsafe.Add(a, _consts[144]))
	rv = 46101176
	rw = *(*int32)(unsafe.Add(a, _consts[145]))
	cF = ru + rw*20
	*(*int32)(unsafe.Add(a, uint32(cF)+8)) = hu
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = hu
	rx = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	*(*int32)(unsafe.Add(a, _consts[145])) = rx
	m.StepsLeft = b - 1
	Fn434(m, 46101048)
	a = m.M
	b = m.StepsLeft
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if hv&6 != 0 {
		goto cN
	}
	if hv != 1 {
		goto l
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+585)))
	if rA == 0 {
		goto l
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+576))
	rB = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = rB - 1
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy
	if hy != 0 {
		goto l
	}
	rC = *(*int32)(unsafe.Add(a, uint32(c)+576))
	m.StepsLeft = b - 1
	Fn4697(m, rC)
	a = m.M
	b = m.StepsLeft
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
l:
	m.StepsLeft = b - 1
	Fn4982(m, cB)
	a = m.M
	b = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	goto b
ba:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= uint32(gJ) {
		goto cO
	}
	aP = d
cP:
	ab = d
	aQ = d
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ab) < uint32(cl) {
		goto cR
	}
	if uint32(cl) < 2 {
		goto b
	}
	co = 0
	gP = cl
	cp = aP
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(co) < uint32(gP-1) {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn4982(m, aP)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	goto b
a7:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if base.B2i32(uint32(ga-512) < 4)|base.B2i32(ga == 256) != 0 {
		goto cU
	}
cV:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	gd = base.B2i32(uint32(ce-768) < 3) | base.B2i32(ce == 516) | base.B2i32(ce == 550)
cW:
	if aH == 0 {
		goto S
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if ge != 129 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8444771, 0)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	op = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = c + 568
	or = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4894(m, G, or)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4895(m, G)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ou = Fn4890(m, 0)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ca = 0
	m.StepsLeft = b - 1
	Fn4891(m, ca, ca, ca)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	ox = *(*int32)(unsafe.Add(a, _consts[134]))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+64))
	m.StepsLeft = b - 1
	Fn4855(m, oq)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, _consts[134]))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+64))
	m.StepsLeft = b - 1
	Fn4894(m, G, op)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4895(m, G)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[134]))
	oE = *(*int32)(unsafe.Add(a, uint32(f7)+68))
	f8 = oE + ou*28
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+24)))
	if oF == 42 {
		goto cY
	}
	f9 = 8
cZ:
	oG = *(*int32)(unsafe.Add(a, uint32(f7)+64))
	*(*int32)(unsafe.Add(a, uint32(f8+f9))) = oG
	m.StepsLeft = b - 1
	Fn4894(m, G, oo)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4865(m, 0)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oJ = Fn4892(m, 44, G, oy)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	oL = *(*int32)(unsafe.Add(a, _consts[144]))
	oM = 46101176
	oN = *(*int32)(unsafe.Add(a, _consts[145]))
	cb = oL + oN*20
	oO = *(*int32)(unsafe.Add(a, _consts[134]))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+64))
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = oP
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = oB
	oQ = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	*(*int32)(unsafe.Add(a, _consts[145])) = oQ
	m.StepsLeft = b - 1
	Fn434(m, 46101048)
	a = m.M
	b = m.StepsLeft
	goto b
aV:
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b8 = 0
	m.StepsLeft = b - 1
	Fn4891(m, b8, b8, b8)
	a = m.M
	b = m.StepsLeft
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	oa = *(*int32)(unsafe.Add(a, _consts[134]))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+64))
	m.StepsLeft = b - 1
	Fn4855(m, n8)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, _consts[134]))
	oe = *(*int32)(unsafe.Add(a, uint32(od)+64))
	f6 = c + 568
	m.StepsLeft = b - 1
	Fn4866(m, f6, n7)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	og = Fn4892(m, 44, f6, ob)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, _consts[144]))
	oj = 46101176
	ok = *(*int32)(unsafe.Add(a, _consts[145]))
	b9 = oi + ok*20
	ol = *(*int32)(unsafe.Add(a, _consts[134]))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+64))
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = om
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = oe
	on = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	*(*int32)(unsafe.Add(a, _consts[145])) = on
	m.StepsLeft = b - 1
	Fn434(m, 46101048)
	a = m.M
	b = m.StepsLeft
	goto b
aU:
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	nQ = Fn4890(m, 0)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	b6 = 0
	m.StepsLeft = b - 1
	Fn4891(m, b6, b6, b6)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, _consts[134]))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+64))
	m.StepsLeft = b - 1
	Fn4855(m, nP)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[134]))
	nW = *(*int32)(unsafe.Add(a, uint32(f1)+68))
	f2 = nW + nQ*28
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+24)))
	if nX == 42 {
		goto c0
	}
	f3 = 8
c1:
	f4 = *(*int32)(unsafe.Add(a, uint32(f1)+64))
	*(*int32)(unsafe.Add(a, uint32(f2+f3))) = f4
	f5 = c + 568
	m.StepsLeft = b - 1
	Fn4866(m, f5, nO)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nZ = Fn4892(m, 44, f5, nU)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, _consts[144]))
	n2 = 46101176
	n3 = *(*int32)(unsafe.Add(a, _consts[145]))
	b7 = n1 + n3*20
	n4 = *(*int32)(unsafe.Add(a, _consts[134]))
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+64))
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = n5
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = f4
	n6 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	*(*int32)(unsafe.Add(a, _consts[145])) = n6
	m.StepsLeft = b - 1
	Fn434(m, 46101048)
	a = m.M
	b = m.StepsLeft
	goto b
aN:
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(nA)+8))
	fY = *(*int32)(unsafe.Add(a, _consts[137]))
	if fY == 0 {
		goto c2
	}
	b5 = fY
c3:
	nE = *(*int32)(unsafe.Add(a, _consts[145]))
	nF = *(*int32)(unsafe.Add(a, _consts[134]))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = 0
	m.StepsLeft = b - 1
	f0 = Fn4587(m, b5, fX, c+568)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if f0 != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fX
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8766257, c+128)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	fU = c + 568
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4866(m, fU, nr)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, _consts[134]))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+64))
	m.StepsLeft = b - 1
	Fn4884(m, 0)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	fV = 0
	m.StepsLeft = b - 1
	fW = Fn4828(m, fV, 253, fV, fU)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, _consts[134]))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+64))
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = ny + (nu ^ -1)
	nz = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(fW)+16)) = nz
	goto b
aS:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aE == 0 {
		goto c5
	}
	nc = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if nc != 64 {
		goto cn
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+16)))
	if nd != 4 {
		goto P
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if fN <= 0 {
		goto P
	}
	l = fN
c6:
	ne = *(*int32)(unsafe.Add(a, _consts[145]))
	if ne == -1 {
		goto cs
	}
	m.StepsLeft = b - 1
	nf = Fn4888(m, l, 0)
	a = m.M
	b = m.StepsLeft
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if nf == 0 {
		goto cv
	}
	if fO != 286 {
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, _consts[144]))
	nh = *(*int32)(unsafe.Add(a, _consts[145]))
	b2 = l
	b3 = nh
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= b2 {
		goto c8
	}
	fQ = fP + b3*20
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+16)))
	if nj != 1 {
		goto i
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	if l == 1 {
		goto c9
	}
	if fR == -1 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l + 1
	m.StepsLeft = b - 1
	Fn4515(m, 2, 8895562, c - -64)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
i:
	no = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	b4 = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	if no == 285 {
		goto db
	}
	fT = -1
dc:
	*(*uint8)(unsafe.Add(a, uint32(b4)+24)) = uint8(fT)
	nq = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = nq
	goto b
aP:
	fL = c + 568
	m8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4866(m, fL, m8)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	fM = 0
	m.StepsLeft = b - 1
	na = Fn4828(m, fM, 136, fL, fM)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(na)+16)) = 0
	goto b
aM:
	mq = *(*int32)(unsafe.Add(a, _consts[134]))
	fk = *(*int32)(unsafe.Add(a, uint32(mq)+4))
	Y = fk & 16781312
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto dd
	}
	if Y != 4096 {
		goto T
	}
	m.StepsLeft = b - 1
	mr = Fn4886(m, k)
	a = m.M
	b = m.StepsLeft
	if mr != 0 {
		goto de
	}
	m.StepsLeft = b - 1
	ms = Fn4885(m, k)
	a = m.M
	b = m.StepsLeft
	fm = ms
df:
	if fm == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn4880(m, k)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	fn = 1
	m.StepsLeft = b - 1
	mu = Fn4881(m, c+568, k, fn, fn)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
dg:
	mx = *(*int32)(unsafe.Add(a, _consts[138]))
	if mx == 0 {
		goto j
	}
	my = *(*int32)(unsafe.Add(a, _consts[134]))
	fo = *(*int32)(unsafe.Add(a, uint32(my)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	if mz == 11 {
		goto dh
	}
	fq = 1
di:
	if fq == 0 {
		goto dj
	}
	mC = *(*int32)(unsafe.Add(a, _consts[134]))
	fr = *(*int32)(unsafe.Add(a, uint32(mC)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	if mD != 10 {
		goto j
	}
	fs = fr + 16
	ft = 8457734
	if fs == ft {
		goto dk
	}
	bQ = fs
	bR = ft
	bS = 10
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == 0 {
		goto dm
	}
	bT = 1
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+uint32(_consts[120]))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(mE)+uint32(_consts[120]))))
	if fu == fv {
		bQ = bQ + bT
		bR = bR + bT
		bS = bS - bT
		goto dl
	}
	bU = fu - fv
U:
	if bU != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8758377, 0)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
j:
	mH = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if mH == 1 {
		goto dn
	}
do:
	mJ = *(*int32)(unsafe.Add(a, _consts[134]))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ)+5)))
	if mK&128 == 0 {
		goto d
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if base.B2i32(fw != 8)&base.B2i32(base.B2i32(Y == 4096)&base.B2i32(fw == 4) == 0) != 0 {
		goto d
	}
	mL = *(*int32)(unsafe.Add(a, _consts[147]))
	mM = 46101048
	fx = *(*int32)(unsafe.Add(a, _consts[147]))
	if fx <= 0 {
		goto dp
	}
	mN = *(*int32)(unsafe.Add(a, _consts[148]))
	mO = *(*int32)(unsafe.Add(a, _consts[149]))
	bV = mN + mO*(fx-1)
dq:
	if bV == 0 {
		goto d
	}
	mP = *(*int32)(unsafe.Add(a, _consts[148]))
	aA = bV
	aB = mL + 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aA) < uint32(mP) {
		goto d
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	switch fy - 159 {
	case 0:
		fz = aB
		goto ds
	case 1, 2:
		goto dt
	case 3:
		goto du
	default:
	}
	if fy == 62 {
		goto d
	}
dt:
	if aB < 2 {
		goto d
	}
	fz = aB - 1
ds:
	aA = aA - 12
	aB = fz
	goto dr
aL:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	Fn4873(m, j)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	lT = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if lT == 512 {
		goto dv
	}
	e9 = 0
dw:
	if e9 != 0 {
		goto dx
	}
	l3 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	switch l3 - 512 {
	case 0:
		goto dy
	case 1, 2:
		goto dz
	case 3:
		goto dA
	default:
	}
	az = 0
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if l4 != 256 {
		X = az
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if l5 != 64 {
		X = az
		goto m
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	if l6 != 6 {
		X = az
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	l7 = *(*int32)(unsafe.Add(a, _consts[150]))
	bO = *(*int32)(unsafe.Add(a, uint32(l7)+88))
	if bN == bO {
		goto dB
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	l8 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	if fc != l8 {
		X = az
		goto m
	}
	fd = 16
	m.StepsLeft = b - 1
	l9 = Fn23700(m, bN+fd, bO+fd, fc)
	a = m.M
	b = m.StepsLeft
	X = base.B2i32(l9 == 0)
m:
	fe = X
dC:
	if fe != 0 {
		goto cm
	}
	ff = c + 568
	m.StepsLeft = b - 1
	ma = Fn4868(m, ff, j, 5)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if ma == 0 {
		goto dD
	}
	fh = 0
	m.StepsLeft = b - 1
	me = Fn4875(m, fh, j, 5, fh)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = 74
	*(*uint8)(unsafe.Add(a, uint32(me)+24)) = uint8(mg)
	goto b
aT:
	li = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(li)+8))
	lj = *(*int32)(unsafe.Add(a, _consts[150]))
	bw = *(*int32)(unsafe.Add(a, uint32(lj)+88))
	if f == bw {
		goto O
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	lk = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if bx == lk {
		goto dE
	}
dF:
	eR = *(*int32)(unsafe.Add(a, _consts[134]))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+76))
	if eS == 0 {
		goto dG
	}
	bE = eS
dH:
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eU == 0 {
		goto dI
	}
	bF = eU
dJ:
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	lq = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(bG+(lq|bF)<<2)))
	if eV == -1 {
		goto V
	}
	bH = eV + bG
	eW = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	if eW == f {
		bJ = bH
		goto W
	}
	av = bH
	aw = eW
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if base.B2i32(aw == 0)|base.B2i32(lr != bF) != 0 {
		goto X
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eX != ls {
		goto X
	}
	m.StepsLeft = b - 1
	lt = Fn23700(m, aw+16, f+16, eX)
	a = m.M
	b = m.StepsLeft
	if lt == 0 {
		bJ = av
		goto W
	}
X:
	eY = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if eY == -1 {
		goto V
	}
	bI = eY + bG
	eZ = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if eZ != f {
		av = bI
		aw = eZ
		goto dK
	}
	bJ = bI
W:
	e0 = bJ
dL:
	if e0 != 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn4837(m, l0+12)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ax != 0 {
		goto dM
	}
	ay = 46101488
dN:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+9)))
	if lw != 0 {
		goto dO
	}
dP:
	m.StepsLeft = b - 1
	Fn4870(m, f, ay, 1)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto b
aK:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(at)+8))
	m.StepsLeft = b - 1
	Fn4866(m, c+568, kT)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if kV != 1 {
		goto Y
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if kW == 6 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn4716(m, c+576)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
Y:
	au = 0
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if kY != 256 {
		W = au
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if kZ != 64 {
		W = au
		goto n
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+16)))
	if k0 != 6 {
		W = au
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	k1 = *(*int32)(unsafe.Add(a, _consts[150]))
	bu = *(*int32)(unsafe.Add(a, uint32(k1)+88))
	if bt == bu {
		goto dQ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	k2 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if eG != k2 {
		W = au
		goto n
	}
	eH = 16
	m.StepsLeft = b - 1
	k3 = Fn23700(m, bt+eH, bu+eH, eG)
	a = m.M
	b = m.StepsLeft
	W = base.B2i32(k3 == 0)
n:
	eI = W
dR:
	if eI != 0 {
		goto cj
	}
	eJ = c + 544
	m.StepsLeft = b - 1
	k4 = Fn4868(m, eJ, at, 0)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if k4 == 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	k8 = Fn4828(m, c+544, 83, c+568, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k8)+16)) = 8
	la = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if la != 1 {
		goto Z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+576))
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+4)))
	if lb&64 != 0 {
		goto Z
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = lc + 1
Z:
	m.StepsLeft = b - 1
	ld = Fn594(m, c+568)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lf = Fn601(m, 256, ld)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4869(m, lf, c+544)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto b
a9:
	bq = d
	br = l0 + 12
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(kQ) <= uint32(bq) {
		goto b
	}
	kR = *(*int32)(unsafe.Add(a, uint32(br)))
	m.StepsLeft = b - 1
	Fn4855(m, kR)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	bq = bq + 1
	br = br + 4
	goto dT
dQ:
	eI = 1
	goto dR
dS:
	m.StepsLeft = b - 1
	k6 = Fn4828(m, 0, 168, eJ, c+568)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, _consts[134]))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+56))
	*(*int32)(unsafe.Add(a, uint32(eK)+56)) = eL + 4
	*(*int32)(unsafe.Add(a, uint32(k6)+16)) = eL
	goto b
dE:
	eM = 16
	by = 0
	if bx == by {
		bC = by
		goto aa
	}
	bz = f + eM
	bA = bw + eM
	eN = bx
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if eO == eP {
		goto dV
	}
	bC = eO - eP
aa:
	if bC == 0 {
		goto O
	}
	goto dF
dV:
	bB = 1
	eQ = eN - bB
	if eQ != 0 {
		bz = bz + bB
		bA = bA + bB
		eN = eQ
		goto dU
	}
	bC = by
	goto aa
dG:
	bD = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if bD != 0 {
		goto dW
	}
dX:
	m.StepsLeft = b - 1
	eT = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(ln)+76)) = eT
	bE = eT
	goto dH
dW:
	ll = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	*(*int32)(unsafe.Add(a, uint32(bD)+16)) = ll | 16384
	goto dX
dI:
	m.StepsLeft = b - 1
	lo = Fn4536(m, f)
	a = m.M
	b = m.StepsLeft
	lp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = lp
	goto dJ
V:
	e0 = 0
	goto dL
dY:
	lz = *(*int32)(unsafe.Add(a, _consts[134]))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+76))
	m.StepsLeft = b - 1
	lB = Fn4588(m, lA, f, 46101488)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[134]))
	lD = *(*int32)(unsafe.Add(a, uint32(e2)+64))
	lE = *(*int32)(unsafe.Add(a, uint32(e2)+76))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+16))
	m.StepsLeft = b - 1
	bK = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = 2251
	*(*uint16)(unsafe.Add(a, uint32(bK)+24)) = uint16(lH)
	m.StepsLeft = b - 1
	lI = Fn4871(m, f)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	e3 = lB - lF
	*(*int32)(unsafe.Add(a, uint32(bK)+16)) = e3
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = lI
	e4 = c + 568
	m.StepsLeft = b - 1
	Fn4866(m, e4, ax)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	e5 = 0
	m.StepsLeft = b - 1
	bL = Fn4828(m, e5, 183, e5, e4)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = 8
	*(*uint8)(unsafe.Add(a, uint32(bL)+25)) = uint8(lM)
	m.StepsLeft = b - 1
	lN = Fn4871(m, f)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = e3 | 1
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = lN
	e6 = *(*int32)(unsafe.Add(a, _consts[134]))
	lP = *(*int32)(unsafe.Add(a, uint32(e6)+68))
	e7 = lP + lD*28
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+24)))
	if lQ == 42 {
		goto dZ
	}
	e8 = 8
d0:
	lR = *(*int32)(unsafe.Add(a, uint32(e6)+64))
	*(*int32)(unsafe.Add(a, uint32(e7+e8))) = lR
	goto b
dM:
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if lv != 64 {
		goto dY
	}
	ay = ax + 8
	goto dN
dO:
	e1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	lx = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = lx + 1
	goto dP
dZ:
	e8 = 4
	goto d0
dv:
	lU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = b - 1
	lV = Fn4940(m, lU)
	a = m.M
	b = m.StepsLeft
	e9 = lV
	goto dw
dx:
	fa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if fa == 0 {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn4866(m, c+568, fa)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if lX != 1 {
		goto ab
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if lY == 6 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn4716(m, c+576)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
ab:
	fb = 0
	m.StepsLeft = b - 1
	l1 = Fn4828(m, fb, 74, c+568, fb)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	goto b
dA:
	bP = 0
	m.StepsLeft = b - 1
	mn = Fn4878(m, bP, j, 5, bP, bP)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	mp = 179
	*(*uint8)(unsafe.Add(a, uint32(mn)+24)) = uint8(mp)
	goto b
dz:
	fj = 0
	m.StepsLeft = b - 1
	mk = Fn4877(m, fj, j, 5, fj)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	mm = 76
	*(*uint8)(unsafe.Add(a, uint32(mk)+24)) = uint8(mm)
	goto b
dy:
	fi = 0
	m.StepsLeft = b - 1
	mh = Fn4876(m, fi, j, 5, fi)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	mj = 75
	*(*uint8)(unsafe.Add(a, uint32(mh)+24)) = uint8(mj)
	goto b
dB:
	fe = 1
	goto dC
dD:
	fg = 0
	m.StepsLeft = b - 1
	mc = Fn4828(m, fg, 153, ff, fg)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto b
dd:
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = fl
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(fl)
	goto j
T:
	m.StepsLeft = b - 1
	Fn4866(m, c+568, k)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	goto dg
de:
	fm = 1
	goto df
dh:
	fp = 11
	m.StepsLeft = b - 1
	mA = Fn4747(m, fo+16, fp, 8457722, fp)
	a = m.M
	b = m.StepsLeft
	fq = mA
	goto di
dj:
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8758326, 0)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	goto j
dk:
	bU = 0
	goto U
dm:
	bU = 0
	goto U
dn:
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8758789, 0)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto do
d:
	aC = *(*int32)(unsafe.Add(a, _consts[134]))
	if fk&16777216 != 0 {
		bW = aC
		goto ac
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+5)))
	if mU&32 == 0 {
		bW = aC
		goto ac
	}
	if k != 0 {
		goto d1
	}
	fC = 0
d2:
	mV = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	m.StepsLeft = b - 1
	Fn4827(m, fC, mV-20, 0)
	a = m.M
	b = m.StepsLeft
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, _consts[134]))
	bW = mX
ac:
	mY = *(*int32)(unsafe.Add(a, uint32(bW)+64))
	fD = c + 568
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if mZ&6 != 0 {
		goto d3
	}
	fE = 0
d4:
	m.StepsLeft = b - 1
	Fn4884(m, fE)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	if Y != 4096 {
		aD = 62
		goto t
	}
	bX = 111
	bY = *(*int32)(unsafe.Add(a, _consts[134]))
	m1 = *(*int32)(unsafe.Add(a, uint32(bY)+64))
	if mY == m1 {
		aD = bX
		goto t
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+5)))
	if m2&32 == 0 {
		aD = bX
		goto t
	}
	if k != 0 {
		goto d5
	}
	fF = 0
d6:
	m3 = *(*int32)(unsafe.Add(a, uint32(bY)+28))
	m.StepsLeft = b - 1
	Fn4827(m, fF, m3-20, 0)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	aD = bX
t:
	fG = 0
	m.StepsLeft = b - 1
	m5 = Fn4828(m, fG, aD, c+568, fG)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if base.B2i32(k == 0)|base.B2i32(Y != 4096) != 0 {
		goto b
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if base.B2i32(uint32(bZ-768) < 3)|base.B2i32(bZ == 516)|base.B2i32(bZ == 550) != 0 {
		b1 = 1
		goto ad
	}
	fH = 2
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if base.B2i32(uint32(fI-512) < 4)|base.B2i32(fI == 256) == 0 {
		b1 = fH
		goto ad
	}
	b0 = k
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	switch fJ - 512 {
	case 0, 1, 3:
		goto ae
	case 2:
		goto af
	default:
	}
	switch fJ - 768 {
	case 0, 2:
		goto ae
	case 1:
		goto af
	default:
	}
	fK = 0
d8:
	if fK == 0 {
		goto b
	}
	b1 = fH
ad:
	*(*int32)(unsafe.Add(a, uint32(m5)+16)) = b1
	goto b
dp:
	bV = 0
	goto dq
du:
	if Y == 4096 {
		goto d9
	}
	fB = c + 568
	m.StepsLeft = b - 1
	mS = Fn4883(m, fB, 31, fB, 0)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto d
d9:
	fA = c + 568
	m.StepsLeft = b - 1
	mQ = Fn4828(m, fA, 140, fA, 0)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto d
d1:
	fC = c + 568
	goto d2
d3:
	fE = fD
	goto d4
d5:
	fF = fD
	goto d6
ea:
	fK = 1
	goto d8
af:
	goto ea
ae:
	m7 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	b0 = m7
	goto d7
c5:
	l = 1
	goto c6
c8:
	ni = *(*int32)(unsafe.Add(a, uint32(fP+b3*20)+12))
	b2 = b2 - 1
	b3 = ni
	goto c7
c9:
	if fR == -1 {
		goto eb
	}
	fS = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fS
	m.StepsLeft = b - 1
	Fn4515(m, fS, 8895473, c+32)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto i
eb:
	m.StepsLeft = b - 1
	Fn4515(m, 2, 9005482, 0)
	a = m.M
	b = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	goto i
da:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l
	m.StepsLeft = b - 1
	Fn4515(m, 2, 9005752, c+48)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	goto i
db:
	fT = -2
	goto dc
c2:
	m.StepsLeft = b - 1
	fZ = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = fZ
	m.StepsLeft = b - 1
	Fn4555(m, fZ, 8, 2817, 0)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, _consts[137]))
	b5 = nD
	goto c3
ag:
	*(*int32)(unsafe.Add(a, uint32(f0))) = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = nG
	*(*int32)(unsafe.Add(a, uint32(aF))) = nE
	goto b
ec:
	m.StepsLeft = b - 1
	nM = Fn5003(m)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	aF = nM
	goto ag
c4:
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+4)))
	if nI&128 == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	nJ = Fn4980(m, 8)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	aF = nJ
	goto ag
c0:
	f3 = 4
	goto c1
cY:
	f9 = 4
	goto cZ
cU:
	Z = H
	aI = 0
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if 2 <= uint32(aJ-512) {
		goto ee
	}
	oU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	Z = oU
	aI = aI | base.B2i32(aJ == 513)
	goto ed
u:
	if cd != 0 {
		gd = 1
		goto cW
	}
	goto cV
ef:
	cd = gc
	goto u
ee:
	if aJ != 257 {
		goto eg
	}
	gb = 1
	if aI&gb != 0 {
		gc = gb
		goto eh
	}
ei:
	m.StepsLeft = b - 1
	oS = Fn4879(m, Z)
	a = m.M
	b = m.StepsLeft
	if oS == 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	oT = Fn4887(m, Z)
	a = m.M
	b = m.StepsLeft
	gc = oT ^ 1
eh:
	goto ef
eg:
	if base.B2i32(aJ == 517)&aI == 0 {
		goto ei
	}
	cd = 1
	goto u
ej:
	cd = 0
	goto u
S:
	if aG != 280 {
		goto ek
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	n = gf
	gg = oX
el:
	if gg&65535 != 129 {
		goto em
	}
	gh = 0
	cf = n + 12
	aK = gh
	cg = gh
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(cg) < uint32(oY) {
		goto eo
	}
	I = aK | base.B2i32(aG == 280)
ep:
	if gd&I == 1 {
		goto eq
	}
	m.StepsLeft = b - 1
	Fn4866(m, c+568, H)
	a = m.M
	b = m.StepsLeft
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
er:
	if I != 0 {
		goto es
	}
	gn = 77
et:
	o5 = *(*int32)(unsafe.Add(a, _consts[134]))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+64))
	m.StepsLeft = b - 1
	o7 = Fn4828(m, c+544, gn, c+568, 0)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	if I == 0 {
		goto eu
	}
	gq = 126
ev:
	gr = c + 544
	m.StepsLeft = b - 1
	Fn4891(m, 127, gr, 0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	pa = *(*int32)(unsafe.Add(a, _consts[134]))
	aM = *(*int32)(unsafe.Add(a, uint32(pa)+64))
	gs = 0
	m.StepsLeft = b - 1
	J = Fn4828(m, gs, gq, gr, gs)
	a = m.M
	b = m.StepsLeft
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	aN = 0
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pc != 256 {
		aa = aN
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	if pd != 64 {
		aa = aN
		goto o
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	if pe != 6 {
		aa = aN
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	pf = *(*int32)(unsafe.Add(a, _consts[150]))
	cj = *(*int32)(unsafe.Add(a, uint32(pf)+88))
	if ci == cj {
		goto ew
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	pg = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	if gt != pg {
		aa = aN
		goto o
	}
	gu = 16
	m.StepsLeft = b - 1
	ph = Fn23700(m, ci+gu, cj+gu, gt)
	a = m.M
	b = m.StepsLeft
	aa = base.B2i32(ph == 0)
o:
	gv = aa
ex:
	if gv != 0 {
		goto cA
	}
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pi != 256 {
		goto ah
	}
	m.StepsLeft = b - 1
	pj = Fn4868(m, c+512, n, 0)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if pj != 0 {
		goto ah
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	*(*uint8)(unsafe.Add(a, uint32(J)+26)) = uint8(gw)
	if gw == 1 {
		goto ey
	}
	pn = *(*int32)(unsafe.Add(a, uint32(c)+520))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = pn
p:
	if aH != 0 {
		goto ez
	}
eA:
	m.StepsLeft = b - 1
	Fn4855(m, oR)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, _consts[131])) = pA
	m.StepsLeft = b - 1
	pB = Fn4890(m, aM)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	pD = 46101076
	gF = *(*int32)(unsafe.Add(a, _consts[134]))
	pE = *(*int32)(unsafe.Add(a, uint32(gF)+68))
	gG = 28
	pF = *(*int32)(unsafe.Add(a, uint32(gF)+64))
	*(*int32)(unsafe.Add(a, uint32(pE+o6*gG)+8)) = pF
	gH = *(*int32)(unsafe.Add(a, _consts[134]))
	pG = *(*int32)(unsafe.Add(a, uint32(gH)+68))
	pH = *(*int32)(unsafe.Add(a, uint32(gH)+64))
	*(*int32)(unsafe.Add(a, uint32(pG+aM*gG)+16)) = pH
	pI = *(*int32)(unsafe.Add(a, _consts[144]))
	pJ = 46101176
	pK = *(*int32)(unsafe.Add(a, _consts[145]))
	ck = pI + pK*20
	pL = *(*int32)(unsafe.Add(a, _consts[134]))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+64))
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = pM
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = aM
	pN = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	*(*int32)(unsafe.Add(a, _consts[145])) = pN
	m.StepsLeft = b - 1
	Fn434(m, 46101048)
	a = m.M
	b = m.StepsLeft
	gI = 0
	m.StepsLeft = b - 1
	pO = Fn4828(m, gI, 127, c+544, gI)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	goto b
cX:
	if ge != 280 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8728758, 0)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	n = cc
	gg = aG
	goto el
em:
	I = base.B2i32(aG == 280)
	goto ep
eo:
	aL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if aL != 0 {
		goto eB
	}
	gl = aK
eC:
	cf = cf + 4
	aK = gl
	cg = cg + 1
	goto en
eB:
	gi = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(gi))))
	if oZ != 129 {
		goto eD
	}
	m.StepsLeft = b - 1
	gj = Fn4897(m, gi)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(aL)+2)) = uint16(gj)
	gk = gj
eE:
	gl = base.B2i32((gk|aK)&65535 != 0)
	goto eC
eD:
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+2)))
	gk = o0
	goto eE
eq:
	gm = 1
	m.StepsLeft = b - 1
	o1 = Fn4881(m, c+568, H, gm, gm)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	goto er
es:
	m.StepsLeft = b - 1
	Fn4898(m, c+568, H, 1)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	gn = 125
	goto et
eu:
	gp = 2
	*(*uint8)(unsafe.Add(a, uint32(o7)+27)) = uint8(gp)
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(gp)
	gq = 78
	goto ev
ew:
	gv = 1
	goto ex
ah:
	if I != 0 {
		goto eF
	}
	gx = 2
eG:
	*(*uint8)(unsafe.Add(a, uint32(J)+26)) = uint8(gx)
	gy = *(*int32)(unsafe.Add(a, _consts[134]))
	aO = *(*int32)(unsafe.Add(a, uint32(gy)+44))
	gz = 1
	*(*int32)(unsafe.Add(a, uint32(gy)+44)) = aO + gz
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aO
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+26)))
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(gA)
	if gA == gz {
		goto eH
	}
	gC = aO
eI:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = gC
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if pr == 129 {
		goto eJ
	}
	if I != 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	Fn4900(m, n, c+512)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	goto p
ey:
	m.StepsLeft = b - 1
	pl = Fn4830(m, c+520)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = pl
	goto p
eF:
	gx = 4
	goto eG
eH:
	po = *(*int32)(unsafe.Add(a, _consts[134]))
	pp = *(*int32)(unsafe.Add(a, uint32(po)+124))
	gB = pp + aO<<4
	pq = *(*int32)(unsafe.Add(a, uint32(gB)))
	yM = *(*int64)(unsafe.Add(a, uint32(gB)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+524)) = yM
	gC = pq
	goto eI
eJ:
	gD = 0
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	m.StepsLeft = b - 1
	Fn4899(m, gD, n, c+512, ps, gD)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	goto p
eK:
	m.StepsLeft = b - 1
	Fn4869(m, n, c+512)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto p
ez:
	gE = c + 488
	pw = *(*int32)(unsafe.Add(a, _consts[134]))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+68))
	m.StepsLeft = b - 1
	Fn24000(m, gE, px+aM*28, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4900(m, aH, gE)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	goto eA
cO:
	m.StepsLeft = b - 1
	pQ = Fn5033(m, 4, gJ-1, 0)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	aP = pQ
	goto cP
cR:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+12+aQ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if cn != 0 {
		goto eL
	}
	m.StepsLeft = b - 1
	Fn4855(m, gK)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
eM:
	ab = ab + 1
	aQ = aQ + 4
	goto cQ
eL:
	if ab != 0 {
		goto eN
	}
eO:
	gL = c + 568
	m.StepsLeft = b - 1
	Fn4866(m, gL, cn)
	a = m.M
	b = m.StepsLeft
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pV = Fn4892(m, 43, gL, 0)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4855(m, gK)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if pY-1 != ab {
		goto eP
	}
eQ:
	gM = *(*int32)(unsafe.Add(a, _consts[134]))
	p2 = *(*int32)(unsafe.Add(a, uint32(gM)+68))
	gN = p2 + pV*28
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(gN)+24)))
	if p3 == 42 {
		goto eR
	}
	gO = 8
eS:
	p4 = *(*int32)(unsafe.Add(a, uint32(gM)+64))
	*(*int32)(unsafe.Add(a, uint32(gN+gO))) = p4
	goto eM
eN:
	pS = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	*(*int32)(unsafe.Add(a, _consts[131])) = pS
	m.StepsLeft = b - 1
	Fn4865(m, 0)
	a = m.M
	b = m.StepsLeft
	pT = m.ExcPending
	if pT != 0 {
		goto a
	}
	goto eO
eP:
	pZ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	*(*int32)(unsafe.Add(a, _consts[131])) = pZ
	m.StepsLeft = b - 1
	p0 = Fn4890(m, 0)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP+aQ))) = p0
	goto eQ
eR:
	gO = 4
	goto eS
cT:
	p6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	gQ = *(*int32)(unsafe.Add(a, _consts[134]))
	p7 = *(*int32)(unsafe.Add(a, uint32(gQ)+68))
	gR = p7 + p6*28
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+24)))
	if p8 == 42 {
		goto eT
	}
	gS = 8
eU:
	p9 = *(*int32)(unsafe.Add(a, uint32(gQ)+64))
	*(*int32)(unsafe.Add(a, uint32(gR+gS))) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	co = co + 1
	gP = qa
	cp = cp + 4
	goto cS
eT:
	gS = 4
	goto eU
v:
	ac = cG
	cr = cr + 1
	cs = cs + 4
	goto cB
ai:
	cG = cu
	goto v
cC:
	gX = *(*int32)(unsafe.Add(a, uint32(cs)))
	qg = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	if qg == 0 {
		cG = ac
		goto v
	}
	gY = gX + 8
	m.StepsLeft = b - 1
	Fn4837(m, gY)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	aR = -1
	ct = *(*int32)(unsafe.Add(a, uint32(gY)))
	qi = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if qi != 64 {
		o = d
		t = aR
		goto e
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+16)))
	switch aS - 4 {
	case 0, 2:
	default:
		o = d
		t = aR
		goto e
	}
	gZ = ac & 255
	if gZ != 0 {
		goto eV
	}
	cu = aS
eW:
	if aS != 6 {
		goto ai
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	qj = int32(*(*int8)(unsafe.Add(a, uint32(cv)+16)))
	if 57 < qj {
		goto ai
	}
	qk = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	ad = 0
	m.StepsLeft = b - 1
	ql = Fn4704(m, cv+16, qk, ad, ad, ad, ad, ad)
	a = m.M
	b = m.StepsLeft
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if ql != 0 {
		o = d
		t = aR
		goto e
	}
	cG = cu
	goto v
eV:
	if aS != gZ {
		o = d
		t = aR
		goto e
	}
	cu = ac
	goto eW
cD:
	g0 = aU
	goto cE
cF:
	g2 = 187
	goto cG
cI:
	aX = *(*int32)(unsafe.Add(a, uint32(aV+cq)))
	g6 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+2)))
	if qF == 2 {
		goto eX
	}
eY:
	if g6 == 0 {
		goto eZ
	}
	m.StepsLeft = b - 1
	Fn4866(m, c+512, g6)
	a = m.M
	b = m.StepsLeft
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+568)))
	if g8 != 1 {
		goto e0
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	switch qL - 2 {
	case 0:
		goto e1
	case 1:
		goto e2
	default:
	}
e0:
	if g8&6 != 0 {
		goto e3
	}
	g9 = 18
e4:
	m.StepsLeft = b - 1
	aY = Fn4828(m, 0, g9, c+568, c+512)
	a = m.M
	b = m.StepsLeft
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*uint8)(unsafe.Add(a, uint32(aY)+27)) = uint8(ha)
	if ha == 1 {
		goto e5
	}
	qT = *(*int32)(unsafe.Add(a, uint32(c)+552))
	hb = qT
e6:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = hb
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+25)))
	if qU != 1 {
		goto aj
	}
	qV = *(*int32)(unsafe.Add(a, _consts[134]))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+124))
	qX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	hc = qW + qX<<4
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+9)))
	if qY == 0 {
		goto aj
	}
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	qZ = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = qZ + 1
aj:
	m.StepsLeft = b - 1
	q0 = Fn4892(m, 44, c+544, 0)
	a = m.M
	b = m.StepsLeft
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	cD = q0
ak:
	*(*int32)(unsafe.Add(a, uint32(aV+cB))) = cD
	he = aW
e7:
	aV = aV + 4
	cC = cC + 1
	aW = he
	goto cH
eX:
	qG = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, _consts[131])) = qG
	m.StepsLeft = b - 1
	Fn4515(m, 8192, 8782757, 0)
	a = m.M
	b = m.StepsLeft
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	goto eY
eZ:
	g7 = 1
	if aW&g7 == 0 {
		he = g7
		goto e7
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, _consts[131])) = qI
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8672618, 0)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	m.StepsLeft = b - 1
	qO = Fn4892(m, 44, c+512, 0)
	a = m.M
	b = m.StepsLeft
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	cD = qO
	goto ak
e1:
	m.StepsLeft = b - 1
	qM = Fn4892(m, 43, c+512, 0)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	cD = qM
	goto ak
e3:
	g9 = 48
	goto e4
e5:
	m.StepsLeft = b - 1
	qR = Fn4830(m, c+552)
	a = m.M
	b = m.StepsLeft
	qS = m.ExcPending
	if qS != 0 {
		goto a
	}
	hb = qR
	goto e6
cK:
	hh = *(*int32)(unsafe.Add(a, uint32(aZ+cq)))
	q4 = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	if a0 != 0 {
		goto e8
	}
	hm = *(*int32)(unsafe.Add(a, _consts[134]))
	ri = *(*int32)(unsafe.Add(a, uint32(hm)+68))
	hn = ri + hg*28
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(hn)+24)))
	if rj == 42 {
		goto e9
	}
	ho = 8
fa:
	rk = *(*int32)(unsafe.Add(a, uint32(hm)+64))
	*(*int32)(unsafe.Add(a, uint32(hn+ho))) = rk
	if o == 0 {
		goto q
	}
	hp = *(*int32)(unsafe.Add(a, _consts[134]))
	rl = *(*int32)(unsafe.Add(a, uint32(hp)+68))
	rm = *(*int32)(unsafe.Add(a, uint32(hp)+64))
	*(*int32)(unsafe.Add(a, uint32(rl+t*28)+16)) = rm
q:
	m.StepsLeft = b - 1
	Fn4855(m, q4)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	aZ = aZ + 4
	cE = cE + 1
	goto cJ
e8:
	q5 = *(*int32)(unsafe.Add(a, uint32(aZ+cB)))
	hi = *(*int32)(unsafe.Add(a, _consts[134]))
	q6 = *(*int32)(unsafe.Add(a, uint32(hi)+68))
	hj = q6 + q5*28
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+24)))
	if q7 == 42 {
		goto fb
	}
	hk = 8
fc:
	q8 = *(*int32)(unsafe.Add(a, uint32(hi)+64))
	*(*int32)(unsafe.Add(a, uint32(hj+hk))) = q8
	if o == 0 {
		goto q
	}
	q9 = *(*int32)(unsafe.Add(a, _consts[134]))
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = ra
	hl = 4
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = hl
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+16)))
	if rb == hl {
		goto fd
	}
	rf = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	rg = Fn4587(m, o, rf, c+512)
	a = m.M
	b = m.StepsLeft
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	goto q
fb:
	hk = 4
	goto fc
fd:
	rc = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	m.StepsLeft = b - 1
	rd = Fn4599(m, o, rc, c+512)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	goto q
e9:
	ho = 4
	goto fa
cL:
	hs = 4
	goto cM
cN:
	hw = 0
	m.StepsLeft = b - 1
	ry = Fn4828(m, hw, 70, c+568, hw)
	a = m.M
	b = m.StepsLeft
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ry)+16)) = 2
	goto l
cw:
	hz = 9059171
	goto cx
cy:
	hA = 8626186
	goto cz
ct:
	hB = 8626186
	goto cu
cq:
	hC = 8626186
	goto cr
co:
	hD = 8626186
	goto cp
fe:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8687989, 0)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	rZ = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if rZ&1 != 0 {
		goto fe
	}
	goto cc
cd:
	m.StepsLeft = b - 1
	r2 = Fn4536(m, h)
	a = m.M
	b = m.StepsLeft
	r3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = r3
	goto ce
L:
	hP = 0
	goto cg
ch:
	r8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hQ = 0
	m.StepsLeft = b - 1
	r9 = Fn417(m, h+16, r8, rX, hQ, hQ)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	goto ci
ff:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = v
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8696197, c+480)
	a = m.M
	b = m.StepsLeft
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fg:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8434178, 0)
	a = m.M
	b = m.StepsLeft
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8487900, 0)
	a = m.M
	b = m.StepsLeft
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if hS == 0 {
		cV = d
		goto al
	}
	v = *(*int32)(unsafe.Add(a, uint32(hS)+8))
	sp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if sp == 9 {
		goto fh
	}
fi:
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ss&64 != 0 {
		cV = v
		goto al
	}
	st = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = st + 1
	cV = v
al:
	*(*int32)(unsafe.Add(a, _consts[140])) = cV
	m.StepsLeft = b - 1
	Fn4798(m)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	sv = 1
	*(*uint8)(unsafe.Add(a, _consts[151])) = uint8(sv)
	if ae == 0 {
		goto b
	}
	sw = 1
	*(*uint8)(unsafe.Add(a, _consts[139])) = uint8(sw)
	m.StepsLeft = b - 1
	Fn4853(m, ae)
	a = m.M
	b = m.StepsLeft
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4797(m)
	a = m.M
	b = m.StepsLeft
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto b
fj:
	if A != 0 {
		goto fk
	}
	hU = 1
fl:
	if hU != 0 {
		goto fm
	}
fn:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if sm&64 != 0 {
		goto k
	}
	sn = *(*int32)(unsafe.Add(a, uint32(A)))
	hX = sn - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = hX
	if hX != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn4982(m, A)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	goto k
b7:
	A = *(*int32)(unsafe.Add(a, _consts[140]))
	hT = 0
	if base.B2i32(A == hT)|base.B2i32(ae == hT) != 0 {
		goto fj
	}
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8487900, 0)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	si = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if si&1 == 0 {
		goto k
	}
	goto ca
fk:
	hU = ae
	goto fl
fm:
	hV = *(*int32)(unsafe.Add(a, _consts[152]))
	sk = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	hW = -1
	cM = sk
	cN = hV + 12
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cM == 0 {
		cP = hW
		goto w
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if l0 == cO {
		goto fp
	}
	if cO == 0 {
		goto fq
	}
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	if sl != 538 {
		cP = hW
		goto w
	}
fq:
	cM = cM - 1
	cN = cN + 4
	goto fo
fr:
	if cP == -1 {
		goto fg
	}
	if A == 0 {
		goto k
	}
	goto fn
w:
	goto fr
fp:
	cP = 0
	goto w
fh:
	hY = v + 16
	hZ = 8731247
	if hY == hZ {
		goto fs
	}
	cQ = hY
	cR = hZ
	cS = 9
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cS == 0 {
		goto fu
	}
	cT = 1
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(sr)+uint32(_consts[120]))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(sq)+uint32(_consts[120]))))
	if h0 == h1 {
		cQ = cQ + cT
		cR = cR + cT
		cS = cS - cT
		goto ft
	}
	cU = h0 - h1
am:
	if cU == 0 {
		goto ff
	}
	goto fi
fs:
	cU = 0
	goto am
fu:
	cU = 0
	goto am
b6:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8727089, 0)
	a = m.M
	b = m.StepsLeft
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = B
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8673188, c+448)
	a = m.M
	b = m.StepsLeft
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fv:
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = q
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8996366, c+464)
	a = m.M
	b = m.StepsLeft
	tg = m.ExcPending
	if tg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	a3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	sC = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if sC == 146 {
		goto fw
	}
	sD = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	q = *(*int32)(unsafe.Add(a, uint32(sD)+8))
	h3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+544)) = uint8(h3)
	m.StepsLeft = b - 1
	Fn4836(m, c+552, a3+12, h3)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h4&-2 == 4 {
		goto fx
	}
fy:
	m.StepsLeft = b - 1
	sS = Fn4857(m, q)
	a = m.M
	b = m.StepsLeft
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	sU = *(*int32)(unsafe.Add(a, _consts[153]))
	m.StepsLeft = b - 1
	B = m.T0[sU].(func(*base.Module, int32) int32)(m, sS)
	a = m.M
	b = m.StepsLeft
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[154]))
	if c1 == 0 {
		goto x
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if h5 == 0 {
		goto fz
	}
	c2 = h5
fA:
	c3 = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	sY = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(c3+(sY|c2)<<2)))
	if h6 == -1 {
		goto ao
	}
	c4 = h6 + c3
	h7 = *(*int32)(unsafe.Add(a, uint32(c4)+20))
	if h7 == q {
		c6 = c4
		goto ap
	}
	a4 = c4
	a5 = h7
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if base.B2i32(a5 == 0)|base.B2i32(sZ != c2) != 0 {
		goto aq
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	s0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h8 != s0 {
		goto aq
	}
	m.StepsLeft = b - 1
	s1 = Fn23700(m, a5+16, q+16, h8)
	a = m.M
	b = m.StepsLeft
	if s1 == 0 {
		c6 = a4
		goto ap
	}
aq:
	h9 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	if h9 == -1 {
		goto ao
	}
	c5 = h9 + c3
	ia = *(*int32)(unsafe.Add(a, uint32(c5)+20))
	if ia != q {
		a4 = c5
		a5 = ia
		goto fB
	}
	c6 = c5
ap:
	c7 = c6
fC:
	if c7 == 0 {
		goto x
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if c8 == B {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	s2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if c9 != s2 {
		goto an
	}
	ib = 16
	da = 0
	if c9 == da {
		de = da
		goto ar
	}
	db = c8 + ib
	dc = B + ib
	ic = c9
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if id == ie {
		goto fE
	}
	de = id - ie
ar:
	if de != 0 {
		goto an
	}
x:
	m.StepsLeft = b - 1
	Fn4858(m, B, 4)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = B
	s4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+568)) = uint8(s4)
	s5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if s5&64 != 0 {
		goto fF
	}
	ih = 262
fG:
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = ih
	m.StepsLeft = b - 1
	s6 = Fn4828(m, 0, 143, c+568, c+544)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	ii = s6
	ij = cY
fH:
	cW = cW + 1
	cX = ii
	cY = ij
	cZ = cZ + 4
	goto b4
fw:
	ii = cX
	ij = a3
	goto fH
fx:
	r = q + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if h4 == 4 {
		goto fI
	}
	ag = 0
	if L|32 != 102 {
		s = ag
		goto c
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sN|32 != 97 {
		s = ag
		goto c
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sO|32 != 108 {
		s = ag
		goto c
	}
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sP|32 != 115 {
		s = ag
		goto c
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if sQ|32 != 101 {
		s = ag
		goto c
	}
	sR = *(*int32)(unsafe.Add(a, _consts[155]))
	s = sR
c:
	c0 = s
as:
	if c0 != 0 {
		goto fv
	}
	goto fy
fI:
	af = 0
	if L != 78 {
		goto fJ
	}
fK:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sF|32 != 117 {
		goto y
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sG|32 != 108 {
		goto y
	}
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sH|32 != 108 {
		goto y
	}
	sI = *(*int32)(unsafe.Add(a, _consts[156]))
	c0 = sI
	goto as
at:
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if sJ|32 != 114 {
		s = af
		goto c
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if sK|32 != 117 {
		s = af
		goto c
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	if sL|32 != 101 {
		s = af
		goto c
	}
	sM = *(*int32)(unsafe.Add(a, _consts[157]))
	c0 = sM
	goto as
fJ:
	if base.B2i32(L == 84)|base.B2i32(L == 116) != 0 {
		goto at
	}
	if L != 110 {
		s = af
		goto c
	}
	goto fK
y:
	if L != 84 {
		s = af
		goto c
	}
	goto at
fz:
	m.StepsLeft = b - 1
	sW = Fn4536(m, q)
	a = m.M
	b = m.StepsLeft
	sX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c2 = sX
	goto fA
ao:
	c7 = 0
	goto fC
fE:
	dd = 1
	ig = ic - dd
	if ig != 0 {
		db = db + dd
		dc = dc + dd
		ic = ig
		goto fD
	}
	de = da
	goto ar
fF:
	ih = 6
	goto fG
b0:
	ip = 6
	goto b1
b2:
	is = ir
	goto b3
bT:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8509921, 0)
	a = m.M
	b = m.StepsLeft
	ua = m.ExcPending
	if ua != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8509977, 0)
	a = m.M
	b = m.StepsLeft
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	t6 = *(*int32)(unsafe.Add(a, uint32(iu)+8))
	t7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = t7
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = t6
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8828590, c+432)
	a = m.M
	b = m.StepsLeft
	t8 = m.ExcPending
	if t8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	iu = *(*int32)(unsafe.Add(a, uint32(dm)))
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if tD&1 != 0 {
		goto fL
	}
	m.StepsLeft = b - 1
	tE = Fn4859(m, iu, 8695229)
	a = m.M
	b = m.StepsLeft
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	tG = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tH = *(*int32)(unsafe.Add(a, uint32(i)+276))
	iv = 3
	*(*int32)(unsafe.Add(a, uint32(tG+tH<<(uint(iv)%32)))) = tE
	tI = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tJ = *(*int32)(unsafe.Add(a, uint32(i)+276))
	tK = *(*int32)(unsafe.Add(a, uint32(tI+tJ<<(uint(iv)%32))))
	m.StepsLeft = b - 1
	tL = Fn4781(m, tK, 0)
	a = m.M
	b = m.StepsLeft
	tM = m.ExcPending
	if tM != 0 {
		goto a
	}
	tN = *(*int32)(unsafe.Add(a, uint32(i)+292))
	tO = *(*int32)(unsafe.Add(a, uint32(i)+276))
	*(*int32)(unsafe.Add(a, uint32(tN+tO<<3)+4)) = tL
	tP = *(*int32)(unsafe.Add(a, uint32(i)+276))
	iw = 1
	*(*int32)(unsafe.Add(a, uint32(i)+276)) = tP + iw
	dm = dm + 4
	dn = dn + iw
	goto bO
bR:
	iy = 12
	tS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	m.StepsLeft = b - 1
	a8 = Fn5030(m, tS<<2+iy)
	a = m.M
	b = m.StepsLeft
	tT = m.ExcPending
	if tT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4909(m, ix, a8)
	a = m.M
	b = m.StepsLeft
	tU = m.ExcPending
	if tU != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = iz
	a9 = iy
	iA = iz
	do = 0
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(iA) <= uint32(do) {
		iB = a8
		iC = 300
		goto bV
	}
	tV = *(*int32)(unsafe.Add(a, uint32(a9+O)))
	m.StepsLeft = b - 1
	tW = Fn4859(m, tV, 8695229)
	a = m.M
	b = m.StepsLeft
	tX = m.ExcPending
	if tX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8+a9))) = tW
	tY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a9 = a9 + 4
	iA = tY
	do = do + 1
	goto fM
bU:
	dq = 0
	goto J
bW:
	iG = 0
	goto bY
fN:
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = eE
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = eE
	m.StepsLeft = b - 1
	uB = Fn4813(m, c+384, 0)
	a = m.M
	b = m.StepsLeft
	uC = m.ExcPending
	if uC != 0 {
		goto a
	}
	dx = c + 568
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+8)))
	if iX == 10 {
		goto fO
	}
	iZ = dx
	bc = iX
fP:
	if bc == 0 {
		goto fQ
	}
	if bc == 8 {
		goto fR
	}
	m.StepsLeft = b - 1
	uH = Fn686(m, bc)
	a = m.M
	b = m.StepsLeft
	dy = uH
au:
	uI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = uB
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = uI
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = dy
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8829886, c+368)
	a = m.M
	b = m.StepsLeft
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	uz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = uz
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8500734, c+352)
	a = m.M
	b = m.StepsLeft
	uA = m.ExcPending
	if uA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fS:
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = ar
	m.StepsLeft = b - 1
	uv = Fn4813(m, c+424, 0)
	a = m.M
	b = m.StepsLeft
	uw = m.ExcPending
	if uw != 0 {
		goto a
	}
	ux = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = uv
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = ux
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8830195, c+400)
	a = m.M
	b = m.StepsLeft
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fT:
	goto fS
bH:
	m.StepsLeft = b - 1
	Fn4861(m, c+568, iL)
	a = m.M
	b = m.StepsLeft
	ug = m.ExcPending
	if ug != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = ar
	iR = base.I32_wrap_i64(int64(uint64(ar) >> 32))
	if iR&151552 != 0 {
		goto fT
	}
	iS = iR
	eE = ar
	goto bI
bK:
	yN = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = yN
	m.StepsLeft = b - 1
	uj = Fn4910(m, c+392, iT)
	a = m.M
	b = m.StepsLeft
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	if uj == 0 {
		goto fN
	}
	goto bL
bM:
	up = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = up | 2048
	uq = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = uq&-16781313 | 16777216
	goto bN
fO:
	iY = *(*int32)(unsafe.Add(a, uint32(dx)))
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(iY)+16)))
	iZ = iY + 8
	bc = uD
	goto fP
fQ:
	dy = 8615200
	goto au
fR:
	uE = *(*int32)(unsafe.Add(a, uint32(iZ)))
	uF = *(*int32)(unsafe.Add(a, uint32(uE)+16))
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+4))
	dy = uG + 16
	goto au
fU:
	vG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = vG
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8399178, c+224)
	a = m.M
	b = m.StepsLeft
	vH = m.ExcPending
	if vH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fV:
	vE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = vE
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8684564, c+208)
	a = m.M
	b = m.StepsLeft
	vF = m.ExcPending
	if vF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = R | 2
	kL = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = kL
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = kL
	m.StepsLeft = b - 1
	vB = Fn4813(m, c+248, 0)
	a = m.M
	b = m.StepsLeft
	vC = m.ExcPending
	if vC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = ji
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = vB
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8661313, c+240)
	a = m.M
	b = m.StepsLeft
	vD = m.ExcPending
	if vD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fX:
	vz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = vz
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8826393, c+288)
	a = m.M
	b = m.StepsLeft
	vA = m.ExcPending
	if vA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fY:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = as
	m.StepsLeft = b - 1
	vv = Fn4813(m, c+328, 0)
	a = m.M
	b = m.StepsLeft
	vw = m.ExcPending
	if vw != 0 {
		goto a
	}
	vx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = vv
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = vx
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8830240, c+304)
	a = m.M
	b = m.StepsLeft
	vy = m.ExcPending
	if vy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fZ:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8505405, 0)
	a = m.M
	b = m.StepsLeft
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f0:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8461729, 0)
	a = m.M
	b = m.StepsLeft
	vt = m.ExcPending
	if vt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f1:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8667371, 0)
	a = m.M
	b = m.StepsLeft
	vs = m.ExcPending
	if vs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8620649, 0)
	a = m.M
	b = m.StepsLeft
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f3:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8667669, 0)
	a = m.M
	b = m.StepsLeft
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	i1 = 36
	if Q&i1 == i1 {
		goto f3
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uK = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if i0&1 != 0 {
		goto f4
	}
	i4 = Q
f5:
	i5 = g + 88
	dA = i3 + 12
	aj = i4
	dB = uK
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dB == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(dA)))
	i6 = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	uL = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	m.StepsLeft = b - 1
	e = Fn4803(m, uL+8)
	a = m.M
	b = m.StepsLeft
	uM = m.ExcPending
	if uM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = 0
	m.StepsLeft = b - 1
	uN = Fn4911(m, g, e, ak)
	a = m.M
	b = m.StepsLeft
	uO = m.ExcPending
	if uO != 0 {
		goto a
	}
	uP = 46101192
	uQ = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, _consts[158])) = e
	if ak == 0 {
		goto f7
	}
	if aj&64 == 0 {
		goto av
	}
	uT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = uT | 16
av:
	i7 = 0
	if dz == i7 {
		goto f8
	}
	m.StepsLeft = b - 1
	Fn4861(m, c+568, dz)
	a = m.M
	b = m.StepsLeft
	uU = m.ExcPending
	if uU != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(c)+568))
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = as
	i8 = base.I32_wrap_i64(int64(uint64(as) >> 32))
	if i8&151552 != 0 {
		goto fY
	}
	R = i8
	eF = as
f9:
	if i6 == 0 {
		dC = i7
		goto aw
	}
	al = *(*int32)(unsafe.Add(a, uint32(i6)+8))
	uV = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if uV&64 != 0 {
		dC = al
		goto aw
	}
	uW = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = uW + 1
	dC = al
aw:
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i9 == 0 {
		goto ga
	}
	dD = i9
gb:
	dE = *(*int32)(unsafe.Add(a, uint32(i5)+16))
	uZ = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(dE+(uZ|dD)<<2)))
	if ja == -1 {
		goto ax
	}
	dF = ja + dE
	jb = *(*int32)(unsafe.Add(a, uint32(dF)+20))
	if jb == e {
		dH = dF
		goto ay
	}
	be = dF
	bf = jb
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if base.B2i32(bf == 0)|base.B2i32(u0 != dD) != 0 {
		goto az
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	u1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jc != u1 {
		goto az
	}
	m.StepsLeft = b - 1
	u2 = Fn23700(m, bf+16, e+16, jc)
	a = m.M
	b = m.StepsLeft
	if u2 == 0 {
		dH = be
		goto ay
	}
az:
	jd = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if jd == -1 {
		goto ax
	}
	dG = jd + dE
	je = *(*int32)(unsafe.Add(a, uint32(dG)+20))
	if je != e {
		be = dG
		bf = je
		goto gc
	}
	dH = dG
ay:
	jf = dH
gd:
	if jf != 0 {
		goto fX
	}
	jg = bd + 12
	u3 = *(*int32)(unsafe.Add(a, uint32(jg)))
	if u3 != 0 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = base.B2i32(ak|R&33554431 == 0)
z:
	vh = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uN != 0 {
		goto gf
	}
	jn = 0
gg:
	dK = int32(uint32(vh)>>9)&128 | jn | aj
	if dK&128 != 0 {
		goto gh
	}
gi:
	yQ = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = yQ
	m.StepsLeft = b - 1
	am = Fn792(m, g, e, c+568, dK, dC, c+200)
	a = m.M
	b = m.StepsLeft
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	if ak != 0 {
		goto gj
	}
gk:
	if i2 == 0 {
		goto aA
	}
	jo = 0
	m.StepsLeft = b - 1
	Fn4860(m, am+16, i2, jo, 8, jo)
	a = m.M
	b = m.StepsLeft
	vk = m.ExcPending
	if vk != 0 {
		goto a
	}
	vl = *(*int32)(unsafe.Add(a, uint32(am)+16))
	m.StepsLeft = b - 1
	vm = Fn261(m, vl, 8726092, 8, 0)
	a = m.M
	b = m.StepsLeft
	if vm == 0 {
		goto aA
	}
	vn = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = vn | 268435456
aA:
	*(*int32)(unsafe.Add(a, _consts[158])) = uQ
	dA = dA + 4
	aj = dK
	dB = dB - 1
	goto f6
f4:
	if Q&32 != 0 {
		goto f2
	}
	if Q&6 != 0 {
		goto f1
	}
	if Q&64 != 0 {
		goto f0
	}
	i4 = Q | 64
	goto f5
f7:
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if uR&1 != 0 {
		goto fZ
	}
	if aj&64 == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8462032, 0)
	a = m.M
	b = m.StepsLeft
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f8:
	R = 0
	eF = 0
	goto f9
ga:
	m.StepsLeft = b - 1
	uX = Fn4536(m, e)
	a = m.M
	b = m.StepsLeft
	uY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dD = uY
	goto gb
ax:
	jf = 0
	goto gd
ge:
	jh = c + 568
	m.StepsLeft = b - 1
	Fn4836(m, jh, jg, 0)
	a = m.M
	b = m.StepsLeft
	u4 = m.ExcPending
	if u4 != 0 {
		goto a
	}
	if R&33554431 == 0 {
		goto z
	}
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if u5 == 11 {
		goto z
	}
	yP = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = yP
	m.StepsLeft = b - 1
	u6 = Fn4910(m, c+280, jh)
	a = m.M
	b = m.StepsLeft
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	if u6 != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = eF
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = eF
	m.StepsLeft = b - 1
	ji = Fn4813(m, c+272, 0)
	a = m.M
	b = m.StepsLeft
	u8 = m.ExcPending
	if u8 != 0 {
		goto a
	}
	if R&524288 == 0 {
		goto gl
	}
gm:
	dI = c + 568
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+8)))
	if jj == 10 {
		goto gn
	}
	jl = dI
	dJ = jj
gp:
	switch dJ {
	case 0:
		jm = 8615200
		goto aB
	default:
	case 2:
		goto gq
	case 3:
		goto gr
	case 8:
		goto gs
	}
	m.StepsLeft = b - 1
	ve = Fn686(m, dJ)
	a = m.M
	b = m.StepsLeft
	bg = ve
A:
	vf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = ji
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = vf
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bg
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8830067, c+256)
	a = m.M
	b = m.StepsLeft
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gl:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if u9 == 1 {
		goto fW
	}
	goto gm
gn:
	jk = *(*int32)(unsafe.Add(a, uint32(dI)))
	va = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+16)))
	jl = jk + 8
	dJ = va
	goto gp
aB:
	bg = jm
	goto A
gr:
	jm = 8660671
	goto aB
gq:
	bg = 8674610
	goto A
gs:
	vb = *(*int32)(unsafe.Add(a, uint32(jl)))
	vc = *(*int32)(unsafe.Add(a, uint32(vb)+16))
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+4))
	bg = vd + 16
	goto A
gf:
	jn = 512
	goto gg
gh:
	if R&33554431 == 0 {
		goto fV
	}
	if aj&16 != 0 {
		goto fU
	}
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn4912(m, am, e, dz, ak)
	a = m.M
	b = m.StepsLeft
	vj = m.ExcPending
	if vj != 0 {
		goto a
	}
	goto gk
gt:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = C
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8663915, c+192)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = C
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8663869, c+176)
	a = m.M
	b = m.StepsLeft
	wk = m.ExcPending
	if wk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	vJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	C = Fn4803(m, vJ+8)
	a = m.M
	b = m.StepsLeft
	vK = m.ExcPending
	if vK != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = S
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if vL&64 != 0 {
		goto gv
	}
	vM = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = vM + 1
	jp = 262
gw:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = jp
	m.StepsLeft = b - 1
	vN = Fn597(m, c+568)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	dL = 1
	vP = *(*int32)(unsafe.Add(a, uint32(u)+148))
	vQ = *(*int32)(unsafe.Add(a, uint32(u)+140))
	jq = vQ<<(uint(dL)%32)&8 ^ 24
	jr = *(*int32)(unsafe.Add(a, uint32(u)+152))
	bh = vP + jq*(jr-dL)
	dM = jr
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM == 0 {
		jt = dL
		goto aC
	}
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(bh+8))))
	if vR != 0 {
		goto gy
	}
gz:
	bh = bh + (0 - jq)
	dM = dM - 1
	goto gx
gv:
	jp = 6
	goto gw
gA:
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = jt
	m.StepsLeft = b - 1
	vW = Fn597(m, c+544)
	a = m.M
	b = m.StepsLeft
	vX = m.ExcPending
	if vX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = C
	vY = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if vY&64 != 0 {
		goto gB
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = vZ + 1
	ju = 262
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = ju
	m.StepsLeft = b - 1
	v0 = Fn597(m, c+512)
	a = m.M
	b = m.StepsLeft
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(u)+308))
	if dN != 0 {
		goto gD
	}
	jx = jw
gE:
	if jx != 0 {
		goto gu
	}
	if dN != 0 {
		goto gF
	}
	jy = 1
gG:
	if jy == 0 {
		goto gt
	}
	m.StepsLeft = b - 1
	v2 = Fn606(m, 1028, vN, vW, v0, dN)
	a = m.M
	b = m.StepsLeft
	v3 = m.ExcPending
	if v3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = v2
	jz = 0
	m.StepsLeft = b - 1
	Fn4836(m, c+488, c+540, jz)
	a = m.M
	b = m.StepsLeft
	v4 = m.ExcPending
	if v4 != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if jA == 0 {
		dO = jz
		goto aD
	}
	an = *(*int32)(unsafe.Add(a, uint32(jA)+8))
	v5 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	if v5&64 != 0 {
		dO = an
		goto aD
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v6 + 1
	dO = an
aD:
	m.StepsLeft = b - 1
	x = Fn806(m, u, C, c+488, 1, dO)
	a = m.M
	b = m.StepsLeft
	v7 = m.ExcPending
	if v7 != 0 {
		goto a
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v8 | 64
	v9 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	m.StepsLeft = b - 1
	Fn621(m, v9)
	a = m.M
	b = m.StepsLeft
	wa = m.ExcPending
	if wa != 0 {
		goto a
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jB == 0 {
		goto b
	}
	jC = x + 20
	jD = 0
	m.StepsLeft = b - 1
	Fn4860(m, jC, jB, jD, 16, jD)
	a = m.M
	b = m.StepsLeft
	wb = m.ExcPending
	if wb != 0 {
		goto a
	}
	wc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	m.StepsLeft = b - 1
	wd = Fn261(m, wc, 8760944, 10, 0)
	a = m.M
	b = m.StepsLeft
	if wd != 0 {
		goto gH
	}
gI:
	wf = *(*int32)(unsafe.Add(a, uint32(jC)))
	m.StepsLeft = b - 1
	wg = Fn261(m, wf, 8726092, 8, 0)
	a = m.M
	b = m.StepsLeft
	if wg == 0 {
		goto b
	}
	wh = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = wh | 268435456
	wi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = wi&-16781313 | 16777216
	goto b
aC:
	goto gA
gJ:
	vT = *(*int32)(unsafe.Add(a, uint32(js)))
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+20))
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+8))
	jt = vV + 1
	goto aC
gy:
	js = *(*int32)(unsafe.Add(a, uint32(bh)))
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(js)+12)))
	if vS&64 != 0 {
		goto gJ
	}
	goto gz
gB:
	ju = 6
	goto gC
gD:
	jx = jv
	goto gE
gF:
	jy = jw
	goto gG
gH:
	we = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = we | 2048
	goto gI
aE:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8661721, 0)
	a = m.M
	b = m.StepsLeft
	wX = m.ExcPending
	if wX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gK:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8713053, 0)
	a = m.M
	b = m.StepsLeft
	wW = m.ExcPending
	if wW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gL:
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8434031, 0)
	a = m.M
	b = m.StepsLeft
	wV = m.ExcPending
	if wV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
gM:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = y
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8619598, c+160)
	a = m.M
	b = m.StepsLeft
	wU = m.ExcPending
	if wU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	dR = *(*int32)(unsafe.Add(a, uint32(dP)))
	wp = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	y = *(*int32)(unsafe.Add(a, uint32(wp)+8))
	wq = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	wr = int32(*(*uint16)(unsafe.Add(a, uint32(wq))))
	if wr != 64 {
		goto gM
	}
	jH = dR + 12
	jI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if jI == 5 {
		goto gN
	}
	dX = jI
gO:
	if dX == 8 {
		goto gP
	}
	jU = dX
gQ:
	if jU == 12 {
		goto gR
	}
gS:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = y
	m.StepsLeft = b - 1
	Fn4515(m, 128, 8996476, c+144)
	a = m.M
	b = m.StepsLeft
	wJ = m.ExcPending
	if wJ != 0 {
		goto a
	}
g:
	dP = dP + 4
	dQ = dQ + 1
	goto bC
gN:
	jJ = y + 16
	jK = 8493763
	if jJ == jK {
		goto gT
	}
	dS = jJ
	dT = jK
	dU = 5
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dU == 0 {
		goto gV
	}
	dV = 1
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	wt = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(wt)+uint32(_consts[120]))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(ws)+uint32(_consts[120]))))
	if jL == jM {
		dS = dS + dV
		dT = dT + dV
		dU = dU - dV
		goto gU
	}
	dW = jL - jM
aF:
	if dW == 0 {
		goto gW
	}
	wD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dX = wD
	goto gO
gT:
	dW = 0
	goto aF
gV:
	dW = 0
	goto aF
gW:
	m.StepsLeft = b - 1
	Fn4836(m, c+568, jH, 0)
	a = m.M
	b = m.StepsLeft
	wu = m.ExcPending
	if wu != 0 {
		goto a
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if wv == 4 {
		goto gX
	}
	m.StepsLeft = b - 1
	wx = Fn4711(m, c+568, 0)
	a = m.M
	b = m.StepsLeft
	wy = m.ExcPending
	if wy != 0 {
		goto a
	}
	jN = wx
gY:
	*(*int32)(unsafe.Add(a, _consts[133])) = jN
	wz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+577)))
	if wz == 0 {
		goto g
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+568))
	wA = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = wA - 1
	*(*int32)(unsafe.Add(a, uint32(jO))) = jP
	if jP != 0 {
		goto g
	}
	wB = *(*int32)(unsafe.Add(a, uint32(c)+568))
	m.StepsLeft = b - 1
	Fn4697(m, wB)
	a = m.M
	b = m.StepsLeft
	wC = m.ExcPending
	if wC != 0 {
		goto a
	}
	goto g
gX:
	ww = *(*int32)(unsafe.Add(a, uint32(c)+568))
	jN = ww
	goto gY
gZ:
	j0 = *(*int32)(unsafe.Add(a, _consts[152]))
	wN = *(*int32)(unsafe.Add(a, uint32(j0)+8))
	j1 = -1
	ec = wN
	ed = j0 + 12
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ec == 0 {
		ef = j1
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	if l0 == ee {
		goto g1
	}
	if ee == 0 {
		goto g2
	}
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	if wO != 538 {
		ef = j1
		goto B
	}
g2:
	ec = ec - 1
	ed = ed + 4
	goto g0
g3:
	jZ = *(*int32)(unsafe.Add(a, _consts[152]))
	wK = *(*int32)(unsafe.Add(a, uint32(jZ)+8))
	d8 = -1
	d9 = wK
	ea = jZ + 12
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d9 == 0 {
		bi = d8
		goto r
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if l0 == eb {
		goto g5
	}
	if eb == 0 {
		goto g6
	}
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	if wL != 538 {
		bi = d8
		goto r
	}
	d9 = d9 - 1
	ea = ea + 4
	goto g4
gP:
	jQ = y + 16
	jR = 8649479
	if jQ == jR {
		goto g7
	}
	dY = jQ
	dZ = jR
	d0 = 8
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d0 == 0 {
		goto g9
	}
	d1 = 1
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(wF)+uint32(_consts[120]))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(wE)+uint32(_consts[120]))))
	if jS == jT {
		dY = dY + d1
		dZ = dZ + d1
		d0 = d0 - d1
		goto g8
	}
	d2 = jS - jT
aG:
	if d2 == 0 {
		goto g3
	}
	wG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jU = wG
	goto gQ
g7:
	d2 = 0
	goto aG
g9:
	d2 = 0
	goto aG
gR:
	jV = y + 16
	jW = 8501419
	if jV == jW {
		goto ha
	}
	d3 = jV
	d4 = jW
	d5 = 12
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d5 == 0 {
		goto hc
	}
	d6 = 1
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(wI)+uint32(_consts[120]))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(wH)+uint32(_consts[120]))))
	if jX == jY {
		d3 = d3 + d6
		d4 = d4 + d6
		d5 = d5 - d6
		goto hb
	}
	d7 = jX - jY
aH:
	if d7 == 0 {
		goto gZ
	}
	goto gS
ha:
	d7 = 0
	goto aH
hc:
	d7 = 0
	goto aH
hd:
	if bi != -1 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn4517(m, 64, 8434103, 0)
	a = m.M
	b = m.StepsLeft
	wM = m.ExcPending
	if wM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
he:
	goto hd
r:
	goto he
g5:
	bi = 0
	goto r
g6:
	bi = d8
	goto r
hf:
	if ef == -1 {
		goto gL
	}
	wP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if wP != 0 {
		goto gK
	}
	m.StepsLeft = b - 1
	Fn4836(m, c+568, jH, 0)
	a = m.M
	b = m.StepsLeft
	wQ = m.ExcPending
	if wQ != 0 {
		goto a
	}
	wR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+576)))
	if wR != 4 {
		goto aE
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+568))
	if 2 <= uint32(j2) {
		goto aE
	}
	if j2 != 1 {
		goto g
	}
	j3 = *(*int32)(unsafe.Add(a, _consts[134]))
	wS = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	*(*int32)(unsafe.Add(a, uint32(j3)+4)) = wS | -2147483648
	goto g
B:
	goto hf
g1:
	ef = 0
	goto B
bj:
	ej = *(*int32)(unsafe.Add(a, _consts[134]))
	kb = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if kb&32768 == 0 {
		goto hg
	}
	ek = ej
hh:
	el = *(*int32)(unsafe.Add(a, uint32(ek)+44))
	*(*int32)(unsafe.Add(a, uint32(ek)+44)) = el + 1
	*(*int32)(unsafe.Add(a, _consts[136])) = el
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = E
	xg = 674
	*(*uint16)(unsafe.Add(a, uint32(c)+568)) = uint16(xg)
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = el
	m.StepsLeft = b - 1
	xh = Fn432(m, 46101048, c+568)
	a = m.M
	b = m.StepsLeft
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	goto bk
hg:
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = kb | 32768
	xf = *(*int32)(unsafe.Add(a, _consts[134]))
	ek = xf
	goto hh
bl:
	m.StepsLeft = b - 1
	xl = Fn4890(m, 0)
	a = m.M
	b = m.StepsLeft
	xm = m.ExcPending
	if xm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = xl
	goto bm
hi:
	if ao != 0 {
		goto hj
	}
hk:
	*(*int32)(unsafe.Add(a, _consts[135])) = j4
	m.StepsLeft = b - 1
	Fn4982(m, bj)
	a = m.M
	b = m.StepsLeft
	yC = m.ExcPending
	if yC != 0 {
		goto a
	}
	goto b
bn:
	en = 0
	eo = bj
	kc = em
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kc) <= uint32(en) {
		goto hi
	}
	xn = *(*int32)(unsafe.Add(a, uint32(eo)))
	kd = *(*int32)(unsafe.Add(a, _consts[134]))
	xo = *(*int32)(unsafe.Add(a, uint32(kd)+68))
	ke = xo + xn*28
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+24)))
	if xp == 42 {
		goto hm
	}
	kf = 8
hn:
	xq = *(*int32)(unsafe.Add(a, uint32(kd)+64))
	*(*int32)(unsafe.Add(a, uint32(ke+kf))) = xq
	xr = *(*int32)(unsafe.Add(a, uint32(D)+8))
	en = en + 1
	eo = eo + 4
	kc = xr
	goto hl
hm:
	kf = 4
	goto hn
bo:
	m.StepsLeft = b - 1
	xt = Fn4803(m, kh+8)
	a = m.M
	b = m.StepsLeft
	xu = m.ExcPending
	if xu != 0 {
		goto a
	}
	xv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	U = xt
	ep = xv
	goto bp
ho:
	m.StepsLeft = b - 1
	Fn4982(m, eq)
	a = m.M
	b = m.StepsLeft
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn4855(m, xs)
	a = m.M
	b = m.StepsLeft
	x1 = m.ExcPending
	if x1 != 0 {
		goto a
	}
	if aq == ep {
		T = aq
		goto G
	}
	m.StepsLeft = b - 1
	x2 = Fn4890(m, 0)
	a = m.M
	b = m.StepsLeft
	x3 = m.ExcPending
	if x3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bj+aq<<2))) = x2
	kz = *(*int32)(unsafe.Add(a, _consts[134]))
	x4 = *(*int32)(unsafe.Add(a, uint32(kz)+68))
	x5 = *(*int32)(unsafe.Add(a, uint32(kz)+64))
	*(*int32)(unsafe.Add(a, uint32(x4+ki*28)+8)) = x5
	T = aq
	goto G
br:
	es = 0
	et = eq
	kj = bn
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kj-1) <= uint32(es) {
		goto ho
	}
	xz = *(*int32)(unsafe.Add(a, uint32(et)))
	kk = *(*int32)(unsafe.Add(a, _consts[134]))
	xA = *(*int32)(unsafe.Add(a, uint32(kk)+68))
	kl = xA + xz*28
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(kl)+24)))
	if xB == 42 {
		goto hq
	}
	km = 8
hr:
	xC = *(*int32)(unsafe.Add(a, uint32(kk)+64))
	*(*int32)(unsafe.Add(a, uint32(kl+km))) = xC
	xD = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	es = es + 1
	et = et + 4
	kj = xD
	goto hp
hq:
	km = 4
	goto hr
bs:
	kn = 0
	goto bt
bu:
	xI = *(*int32)(unsafe.Add(a, uint32(ko)+100))
	*(*int32)(unsafe.Add(a, uint32(xI+E<<4)+4)) = eu
	goto bv
bw:
	xP = *(*int32)(unsafe.Add(a, _consts[150]))
	ew = *(*int32)(unsafe.Add(a, uint32(xP)+88))
	if U == ew {
		goto E
	}
	ex = *(*int32)(unsafe.Add(a, uint32(U)+12))
	xQ = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	if ex == xQ {
		goto hs
	}
ht:
	xR = 8
	*(*uint8)(unsafe.Add(a, uint32(z)+27)) = uint8(xR)
	m.StepsLeft = b - 1
	xS = Fn4871(m, U)
	a = m.M
	b = m.StepsLeft
	xT = m.ExcPending
	if xT != 0 {
		goto a
	}
	kx = xS
	goto bx
hs:
	ey = 0
	if ex == ey {
		eC = ey
		goto aI
	}
	ez = U + 16
	eA = ew + 16
	kt = ex
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if ku == kv {
		goto hv
	}
	eC = ku - kv
aI:
	if eC == 0 {
		goto E
	}
	goto ht
hv:
	eB = 1
	kw = kt - eB
	if kw != 0 {
		ez = ez + eB
		eA = eA + eB
		kt = kw
		goto hu
	}
	eC = ey
	goto aI
by:
	xV = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = xV | 1
	goto bz
bA:
	m.StepsLeft = b - 1
	xW = Fn4890(m, 0)
	a = m.M
	b = m.StepsLeft
	xX = m.ExcPending
	if xX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bm+eq))) = xW
	ky = *(*int32)(unsafe.Add(a, _consts[134]))
	xY = *(*int32)(unsafe.Add(a, uint32(ky)+68))
	xZ = *(*int32)(unsafe.Add(a, uint32(ky)+64))
	*(*int32)(unsafe.Add(a, uint32(xY+eu*28)+8)) = xZ
	goto bB
hj:
	x6 = *(*int32)(unsafe.Add(a, _consts[134]))
	kA = *(*int32)(unsafe.Add(a, uint32(x6)+64))
	x7 = 46101048
	x8 = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = x8 - 1
	x9 = 671
	*(*uint16)(unsafe.Add(a, uint32(c)+568)) = uint16(x9)
	ya = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = ya
	m.StepsLeft = b - 1
	yb = Fn432(m, 46101048, c+568)
	a = m.M
	b = m.StepsLeft
	yc = m.ExcPending
	if yc != 0 {
		goto a
	}
	yd = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, _consts[131])) = yd
	m.StepsLeft = b - 1
	bp = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	ye = m.ExcPending
	if ye != 0 {
		goto a
	}
	yf = 2
	*(*uint8)(unsafe.Add(a, uint32(bp)+27)) = uint8(yf)
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = E
	yg = 162
	*(*uint8)(unsafe.Add(a, uint32(bp)+24)) = uint8(yg)
	yh = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = yh
	m.StepsLeft = b - 1
	yi = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	yj = m.ExcPending
	if yj != 0 {
		goto a
	}
	yk = 42
	*(*uint8)(unsafe.Add(a, uint32(yi)+24)) = uint8(yk)
	yl = 46101201
	ym = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	yn = 1
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(yn)
	m.StepsLeft = b - 1
	Fn4855(m, ao)
	a = m.M
	b = m.StepsLeft
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[146])) = uint8(ym)
	kB = E << 4
	yp = 46101076
	yq = *(*int32)(unsafe.Add(a, _consts[134]))
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+100))
	*(*int32)(unsafe.Add(a, uint32(kB+yr)+8)) = kA + 2
	kC = *(*int32)(unsafe.Add(a, _consts[134]))
	ys = *(*int32)(unsafe.Add(a, uint32(kC)+100))
	yt = *(*int32)(unsafe.Add(a, uint32(kC)+64))
	*(*int32)(unsafe.Add(a, uint32(kB+ys)+12)) = yt
	m.StepsLeft = b - 1
	eD = Fn4829(m)
	a = m.M
	b = m.StepsLeft
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	yv = 675
	*(*uint16)(unsafe.Add(a, uint32(eD)+24)) = uint16(yv)
	yw = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*int32)(unsafe.Add(a, uint32(eD)+8)) = j4
	*(*int32)(unsafe.Add(a, uint32(eD)+4)) = yw
	kD = *(*int32)(unsafe.Add(a, _consts[134]))
	yx = *(*int32)(unsafe.Add(a, uint32(kD)+68))
	kE = yx + (kA+1)*28
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+24)))
	if yy == 42 {
		goto hw
	}
	kF = 8
hx:
	yz = *(*int32)(unsafe.Add(a, uint32(kD)+64))
	*(*int32)(unsafe.Add(a, uint32(kE+kF))) = yz
	*(*int32)(unsafe.Add(a, _consts[136])) = w1
	yA = 46101048
	yB = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = yB - 1
	goto hk
hw:
	kF = 4
	goto hx
bg:
	yE = *(*int32)(unsafe.Add(a, uint32(kH)+68))
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(yE+kI*28-4))))
	if yF == 105 {
		goto f
	}
	goto D
	goto D
}
func Fn12143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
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
	mY = *(*int32)(unsafe.Add(a, _consts[159]))
	if hd < mY {
		goto b9
	}
	he = hd
ca:
	eN = hd
	hf = 10959920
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
	tc = *(*int32)(unsafe.Add(a, uint32(eO<<2)+uint32(_consts[160])))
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
	cq = Fn12143(m, l, n, c+132, c+140, i, g5, c+84, c+76, c+88, c+80, c+12, C, e, R)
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
	sw = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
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
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+uint32(_consts[162]))))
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
	gS = *(*int32)(unsafe.Add(a, uint32(bH<<2)+uint32(_consts[163])))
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
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(kY<<(uint(kZ)%32))+uint32(_consts[164]))))
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(rL<<8+11004208+(co-kY<<7)<<(uint(kZ)%32)))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(rM*12)+uint32(_consts[165]))))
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
	qT = int32(*(*uint8)(unsafe.Add(a, _consts[166])))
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
	pd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[167])))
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
	o9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB+2144796672)>>14)&262140)+uint32(_consts[167])))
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
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[164]))))
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(o0<<8+11004208+bl&127<<1))))
	iN = o1 * 12
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+uint32(_consts[165]))))
	if o2 != 0 {
		goto d7
	}
	if base.B2i32(E == 0)|base.B2i32(uint32(bl) < 128) != 0 {
		goto R
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[168])))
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
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(bl)>>6)&67108862)+uint32(_consts[164]))))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(oR<<8+11004208+bl&127<<1))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(oS*12)+uint32(_consts[165]))))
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
	oT = *(*int32)(unsafe.Add(a, uint32(fv<<2)+uint32(_consts[169])))
	if uint32(oT) < 128 {
		goto E
	}
	goto ep
eq:
	iI = 32
	goto er
es:
	fw = 0
	iL = *(*int32)(unsafe.Add(a, _consts[159]))
	if fw < iL {
		goto eu
	}
	fx = fw
ev:
	dM = fw
	fy = 10959920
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
	oX = *(*int32)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[160])))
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
	i2 = *(*int32)(unsafe.Add(a, _consts[159]))
	if fC < i2 {
		goto eH
	}
	fD = fC
eI:
	dT = fC
	fE = 10959920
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
	ph = *(*int32)(unsafe.Add(a, uint32(dU<<2)+uint32(_consts[160])))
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
	pA = Fn12114(m, dY, cZ+2, b9)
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
	pL = Fn12114(m, dY, jo, b9)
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
	qp = Fn12114(m, d5, c3+2, cB)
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
	qA = Fn12114(m, d5, jL, cB)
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
	rN = *(*int32)(unsafe.Add(a, uint32(gA<<2)+uint32(_consts[169])))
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
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[170]))))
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
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(mg&63)+uint32(_consts[171]))))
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
	t7 = Fn12156(m, c+96, c+92, l, n, e, ci, ci)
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
	tf = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[172])))
	eT = y + tf
	uB = *(*int64)(unsafe.Add(a, uint32(eT)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(eT)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(eT)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(eT)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = uE
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[173])))
	ng = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[174])))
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
	tX = 10959792
	nN = *(*int32)(unsafe.Add(a, _consts[175]))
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
	eX = 10959792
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
	tR = 10959712
	nA = *(*int32)(unsafe.Add(a, _consts[176]))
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
	eU = 10959712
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
	tQ = Fn12156(m, c+96, c+92, ch, n, e, tP, nx)
	a = m.M
	b = m.StepsLeft
	eU = eV
	goto in
ih:
	m.StepsLeft = b - 1
	tS = Fn12151(m, ny, nz, ch, n, e, 0, nA-1)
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
	tT = Fn12151(m, ny, nz, ch, n, e, nF, nG)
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
	tW = Fn12156(m, c+96, c+92, ch, n, e, tV, nK)
	a = m.M
	b = m.StepsLeft
	eX = eY
	goto ie
h8:
	m.StepsLeft = b - 1
	tY = Fn12151(m, nL, nM, ch, n, e, 0, nN-1)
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
	tZ = Fn12151(m, nL, nM, ch, n, e, nS, nT)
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
	t6 = Fn12156(m, c+96, c+92, l, n, e, ci, e0)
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
	n8 = *(*int32)(unsafe.Add(a, _consts[159]))
	if ht < n8 {
		goto iL
	}
	hu = ht
iM:
	e3 = ht
	hv = 10959920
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
	uf = *(*int32)(unsafe.Add(a, uint32(e4<<2)+uint32(_consts[160])))
	ug = uf | e5
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(ug)
	uh = *(*int32)(unsafe.Add(a, uint32(c)+92))
	hw = e4 + 1 + uh
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = hw
	n9 = 1114111
	hx = 0
	oa = *(*int32)(unsafe.Add(a, _consts[159]))
	if hx < oa {
		goto iS
	}
	hy = hx
iT:
	e7 = hx
	hz = 10959920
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
	uk = *(*int32)(unsafe.Add(a, uint32(e8<<2)+uint32(_consts[160])))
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
func Fn15151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cb, oB, o, fc, fd, fe, aF, ff, fg, aG, y, ao, f, as, cc, t int32
	var oC, oD, oE, oF, oG, aH, cd, ce, aI, fh, fi, cf, fj, fk, fl, fm int32
	var fn, fo, fp, cg, fq, fr, aJ, fs, ch, ft, aK, fu, fv, A, fw, B int32
	var oH, ci, oI, fx, oJ, fy, oK, fz, oL, fA, oM, fB, oN, fC, fD, fE int32
	var fF, cj, ck, fG, fH, oO, oP, oQ, oR, fI, fJ, fK, fL, oS, oT, l int32
	var cl, e, j, i, cm, cn, aL, fM, fN, co, fO, fP, fQ, fR, fS, fT int32
	var fU, cp, fV, fW, aM, fX, cq, fY, aN, fZ, f0, C, f1, D, oU, cr int32
	var oV, f2, oW, f3, oX, f4, oY, f5, oZ, f6, o0, f7, f8, f9, ga, cs int32
	var ct, cu, cv, aO, gb, gc, cw, gd, ge, gf, gg, gh, gi, gj, cx, gk int32
	var gl, aP, gm, cy, gn, aQ, gp, gq, E, gr, F, o1, cz, o2, gs, o3 int32
	var gt, o4, gu, o5, gv, o6, gw, o7, gx, gy, gz, gA, cA, cB, ag, ah int32
	var c, ap, gB, cC, aR, gC, gD, aS, aT, gE, ai, gF, cD, o8, o9, cE int32
	var gG, gH, gI, gJ, pa, gK, gL, cF, gM, gN, gO, cG, gP, pb, pc, d int32
	var pd, gQ, cH, pe, gR, cI, aU, gS, gT, gU, gV, gW, cJ, gX, gY, gZ int32
	var g0, cK, g1, g2, g3, cL, g4, aV, g5, g6, aW, G, g7, H, pf, cM int32
	var pg, g8, ph, g9, pi, ha, pj, hb, pk, hc, pl, hd, he, hf, hg, cN int32
	var cO, hh, hi, pm, hj, pn, hk, po, hl, I, aX, aY, hm, hn, ho, g int32
	var k, hp, at, hq, hr, hs, ht, hu, v, hv, pp, pq, pr, cP, cQ, cR int32
	var aZ, hw, cS, hx, hy, hz, hA, hB, hC, hD, hE, cT, hF, hG, a0, cU int32
	var hH, hI, a1, hJ, hK, J, hL, K, ps, cV, pt, hM, pu, hN, pv, hO int32
	var pw, hP, px, hQ, py, hR, hS, hT, hU, cW, cX, cY, cZ, c0, a2, hV int32
	var c1, hW, hX, hY, hZ, h0, h1, h2, h3, c2, h4, h5, a3, c3, h6, h7 int32
	var a4, h8, h9, L, ia, N, pz, c4, pA, ib, pB, ic, pC, id, pD, ie int32
	var pE, ig, pF, ih, ii, ij, ik, c5, c6, pG, a5, c7, il, im, in, pH int32
	var pI, io, ip, pJ, iq, pK, pL, pM, c8, a6, p, au, O, a7, ir, c9 int32
	var is, av, it, iu, iv, iw, ix, pN, iy, pO, da, a8, iz, iA, a9, iB int32
	var iC, iD, iE, ba, db, iF, bb, iG, iH, bc, iI, P, iJ, Q, pP, dc int32
	var pQ, iK, pR, iL, pS, iM, pT, iN, pU, iO, pV, iP, iQ, iR, iS, dd int32
	var de, R, iT, df, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7 int32
	var p8, dg, iU, bd, be, bf, iV, iW, iX, p9, dh, iY, di, iZ, qa, dj int32
	var i0, dk, dl, i1, i2, i3, i4, i5, i6, i7, i8, i9, qb, dm, ja, dn int32
	var jb, do, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, dp int32
	var jc, bg, bh, bi, jd, je, jf, qp, dq, jg, dr, jh, qq, ds, ji, dt int32
	var du, jj, jk, jl, jm, jn, jo, jp, jq, jr, qr, dv, js, dw, qs, aw int32
	var jt, dx, dy, ju, jv, qt, qu, jw, jx, qv, jy, qw, qx, qy, jz, bj int32
	var ax, n, h, jA, bk, jB, qz, qA, qB, jC, qC, jD, qD, dz, bl, jE int32
	var jF, jG, jH, jI, dA, jJ, jK, jL, jM, dB, jN, jO, dC, jP, jQ, bm int32
	var jR, bn, jS, S, jT, T, qE, dD, qF, jU, qG, jV, qH, jW, qI, jX int32
	var qJ, jY, qK, jZ, j0, j1, j2, dE, dF, j3, dG, j4, j5, j6, j7, dH int32
	var dI, j8, aj, qL, j9, ka, dJ, kb, kc, kd, dK, ke, kf, dL, kg, dM int32
	var dN, kh, ki, bo, kj, kk, bp, U, kl, V, qM, dO, qN, km, qO, kn int32
	var qP, ko, qQ, kp, qR, kq, qS, kr, ks, kt, ku, dP, dQ, dR, bq, qT int32
	var kv, br, dS, bs, kw, kx, ky, kz, kA, dT, kB, kC, kD, kE, dU, kF int32
	var kG, dV, kH, kI, bt, kJ, bu, kK, ay, kL, az, qU, dW, kM, kN, kO int32
	var kP, kQ, kR, dX, dY, dZ, d0, kS, qV, kT, w, d1, ak, kU, kV, kW int32
	var kX, bv, kY, kZ, k0, bw, d2, k1, k2, bx, k3, k4, by, W, k5, X int32
	var qW, d3, qX, k6, qY, k7, qZ, k8, q0, k9, q1, la, q2, lb, lc, ld int32
	var le, lf, lg, d4, lh, li, lj, bz, lk, ll, lm, ln, bA, d5, lo, bB int32
	var lp, lq, bC, lr, Y, ls, Z, q3, d6, q4, lt, q5, lu, q6, lv, q7 int32
	var lw, q8, lx, q9, ly, lz, lA, lB, ra, d7, d8, lC, q, rb, d9, bD int32
	var rc, lD, ea, lE, aq, lF, eb, bE, lG, lH, lI, lJ, lK, ec, lL, lM int32
	var lN, lO, ed, lP, lQ, ee, lR, lS, bF, lT, lU, bG, aA, lV, aB, rd int32
	var ef, lW, lX, lY, lZ, l5, l6, eg, eh, ei, aC, al, l7, bH, x, bI int32
	var ej, re, l8, aD, rf, rg, ek, rh, ri, el, z, l9, bJ, bK, bL, ma int32
	var em, mb, mc, md, en, me, mf, mg, mh, eo, ep, mi, mj, mk, ml, mm int32
	var mn, mo, eq, mp, mq, mr, ms, mt, mu, mv, bM, mw, mx, my, mz, mA int32
	var er, bN, rj, mB, mC, bO, bP, bQ, mD, mE, mF, rk, es, mG, et, mH int32
	var rl, eu, mI, ev, ew, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, rm, ex int32
	var mS, mT, mU, mV, bR, mW, mX, rn, mY, ro, bS, ey, bT, rp, mZ, bU int32
	var rq, m0, rr, am, bV, m1, bW, ez, bX, rs, m2, ar, rt, ru, rv, rw int32
	var rx, m3, ry, m4, s, rz, rA, rB, rC, m5, rD, u, m6, rE, m7, m8 int32
	var eA, eB, eC, rF, m9, na, nb, nc, aa, eD, nd, eE, ne, eF, rG, nf int32
	var ng, eG, nh, eH, eI, ni, bY, bZ, rH, eJ, rI, nj, rJ, nk, rK, nl int32
	var nm, nn, no, rL, np, nq, eK, eL, eM, rM, nr, ns, nt, nu, ab, eN int32
	var nv, eO, nw, eP, rN, nx, ny, eQ, nz, eR, eS, nA, b0, b1, rO, eT int32
	var rP, nB, rQ, nC, rR, nD, nE, nF, eU, eV, eW, nG, nH, nI, rS, r int32
	var nJ, an, rT, eX, nK, aE, b2, rU, rV, rW, rX, rY, rZ, r0, b3, eY int32
	var b4, nL, nM, nN, eZ, nO, nP, nQ, nR, nS, nT, nU, e0, nV, nW, b5 int32
	var e1, nX, nY, b6, nZ, n0, ac, n1, ad, r1, e2, r2, n2, r3, n3, r4 int32
	var n4, r5, n5, r6, n6, r7, n7, n8, n9, oa, e3, e4, r8, r9, sa, sb int32
	var sc, b7, e5, b8, ob, oc, e6, od, oe, of, og, oh, oi, oj, e7, ok int32
	var ol, b9, e8, om, on, ca, oo, op, ae, oq, af, sd, e9, se, or, sf int32
	var os, sg, ot, sh, ou, si, ov, sj, ow, ox, oy, oz, fa, fb, oA, sk int32
	var sl, sm, sn, so, sp, sq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = pW, p0, p2, p6, qc, qg, qi, qm, rf, rh, rt, rv, rz, rB
	cb = 0
	oB = m.G0
	o = oB - 48
	m.G0 = o
	fc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	fd = 31
	fe = fc >> (uint(fd) % 32)
	aF = fc ^ fe - fe
	ff = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	fg = ff >> (uint(fd) % 32)
	aG = ff ^ fg - fg
	if uint32(aG) <= uint32(aF) {
		goto M
	}
	y = l2
	ao = l4
	f = aF
	as = l1
	cc = l3
	t = aG
N:
	if f == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 0
	fJ = (aF+aG)<<2 + f<<3
	fK = fJ + 4
	if uint32(fK) <= 32512 {
		goto P
	}
	m.StepsLeft = b - 1
	oS = Fn14981(m, o+40, fK)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	l = oS
Q:
	cl = f << 2
	e = l + cl
	j = e + cl + 4
	i = j + cl
	if t != 0 {
		goto R
	}
S:
	cu = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aO = f - 1
	if aO == 0 {
		goto T
	}
	gb = aO & 7
	if gb == 0 {
		goto U
	}
	gc = 0 - gb
	cw = j
	gd = cu
	ge = cv
	gf = aO
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ge
	gg = 1
	gh = gf - gg
	gi = 4
	gj = cw + gi
	cx = gd + gi
	gk = *(*int32)(unsafe.Add(a, uint32(cx)))
	gl = gc + gg
	if gl != 0 {
		gc = gl
		cw = gj
		gd = cx
		ge = gk
		gf = gh
		goto V
	}
	aP = gj
	gm = cx
	cy = gk
	gn = gh
W:
	if uint32(f-2) < 7 {
		cA = aP
		cB = cy
		goto g
	}
	aQ = 0
	gp = cy
	gq = gn
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = aQ + aP
	*(*int32)(unsafe.Add(a, uint32(E))) = gp
	gr = 4
	F = aQ + gm
	o1 = *(*int32)(unsafe.Add(a, uint32(F+gr)))
	*(*int32)(unsafe.Add(a, uint32(E+gr))) = o1
	cz = 8
	o2 = *(*int32)(unsafe.Add(a, uint32(F+cz)))
	*(*int32)(unsafe.Add(a, uint32(E+cz))) = o2
	gs = 12
	o3 = *(*int32)(unsafe.Add(a, uint32(F+gs)))
	*(*int32)(unsafe.Add(a, uint32(E+gs))) = o3
	gt = 16
	o4 = *(*int32)(unsafe.Add(a, uint32(F+gt)))
	*(*int32)(unsafe.Add(a, uint32(E+gt))) = o4
	gu = 20
	o5 = *(*int32)(unsafe.Add(a, uint32(F+gu)))
	*(*int32)(unsafe.Add(a, uint32(E+gu))) = o5
	gv = 24
	o6 = *(*int32)(unsafe.Add(a, uint32(F+gv)))
	*(*int32)(unsafe.Add(a, uint32(E+gv))) = o6
	gw = 28
	o7 = *(*int32)(unsafe.Add(a, uint32(F+gw)))
	*(*int32)(unsafe.Add(a, uint32(E+gw))) = o7
	gx = 32
	gy = aQ + gx
	gz = *(*int32)(unsafe.Add(a, uint32(F+gx)))
	gA = gq - cz
	if gA != 0 {
		aQ = gy
		gp = gz
		gq = gA
		goto X
	}
	cA = gy + aP
	cB = gz
g:
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	ag = o + 44
	ah = m.G0
	c = ah + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ap = f << 2
	gB = ap | 3
	cC = t - f + 1
	if cC < gB {
		goto Y
	}
	aR = cC
Z:
	gC = f + 1
	if 600 <= f {
		goto aa
	}
	gN = cC
	gO = aR
ab:
	cG = gO << 2
	if uint32(cG) <= 32512 {
		goto ac
	}
	m.StepsLeft = b - 1
	pb = Fn14981(m, ah+-36, cG)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	d = pb
ad:
	if t <= f {
		goto h
	}
	m.StepsLeft = b - 1
	Fn15069(m, d, i, i, t, j, f)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	gQ = f
	cH = i + ap - 4
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = *(*int32)(unsafe.Add(a, uint32(cH)))
	if pe != 0 {
		goto h
	}
	gR = gQ - 1
	if gR != 0 {
		gQ = gR
		cH = cH - 4
		goto ae
	}
	if f != 0 {
		goto af
	}
ag:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if hi == hh {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn14982(m, hi)
	a = m.M
	b = m.StepsLeft
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	r = f
b:
	m.G0 = c - -64
	nJ = 0
	an = *(*int32)(unsafe.Add(a, uint32(o)+44))
	rT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if rT < nJ {
		goto ai
	}
	eX = an
aj:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = eX
	nK = an >> 31
	aE = an ^ nK - nK
	if as != 0 {
		goto ak
	}
al:
	if y != 0 {
		goto am
	}
an:
	if l0 != 0 {
		goto ao
	}
ap:
	oA = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if oA == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn14982(m, oA)
	a = m.M
	b = m.StepsLeft
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
c:
	m.G0 = o + 48
	m.StepsLeft = b
	return
M:
	y = l1
	ao = l3
	f = aG
	as = l2
	cc = l4
	t = aF
	goto N
O:
	oC = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if l0 != 0 {
		goto aq
	}
ar:
	if as != 0 {
		goto as
	}
at:
	if y == 0 {
		goto c
	}
	fG = 0
	if oC < fG {
		goto au
	}
	fH = base.B2i32(t != fG)
av:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = fH
	oO = *(*int32)(unsafe.Add(a, uint32(y)))
	if oO <= 0 {
		goto aw
	}
	oR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fI = oR
ax:
	*(*int32)(unsafe.Add(a, uint32(fI))) = 1
	goto c
aq:
	oD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oD < t {
		goto ay
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aH = oG
az:
	if t != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto ar
ay:
	m.StepsLeft = b - 1
	oE = Fn14974(m, l0, t)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF == 0 {
		aH = oE
		goto az
	}
a:
	m.StepsLeft = b
	return
aA:
	cd = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aI = t - 1
	if aI == 0 {
		cj = aH
		ck = ce
		goto i
	}
	fh = aI & 7
	if fh != 0 {
		goto aC
	}
	aJ = aH
	fs = cd
	ch = ce
	ft = aI
aD:
	if uint32(t-2) < 7 {
		cj = aJ
		ck = ch
		goto i
	}
	aK = 0
	fu = ch
	fv = ft
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = aK + aJ
	*(*int32)(unsafe.Add(a, uint32(A))) = fu
	fw = 4
	B = aK + fs
	oH = *(*int32)(unsafe.Add(a, uint32(B+fw)))
	*(*int32)(unsafe.Add(a, uint32(A+fw))) = oH
	ci = 8
	oI = *(*int32)(unsafe.Add(a, uint32(B+ci)))
	*(*int32)(unsafe.Add(a, uint32(A+ci))) = oI
	fx = 12
	oJ = *(*int32)(unsafe.Add(a, uint32(B+fx)))
	*(*int32)(unsafe.Add(a, uint32(A+fx))) = oJ
	fy = 16
	oK = *(*int32)(unsafe.Add(a, uint32(B+fy)))
	*(*int32)(unsafe.Add(a, uint32(A+fy))) = oK
	fz = 20
	oL = *(*int32)(unsafe.Add(a, uint32(B+fz)))
	*(*int32)(unsafe.Add(a, uint32(A+fz))) = oL
	fA = 24
	oM = *(*int32)(unsafe.Add(a, uint32(B+fA)))
	*(*int32)(unsafe.Add(a, uint32(A+fA))) = oM
	fB = 28
	oN = *(*int32)(unsafe.Add(a, uint32(B+fB)))
	*(*int32)(unsafe.Add(a, uint32(A+fB))) = oN
	fC = 32
	fD = aK + fC
	fE = *(*int32)(unsafe.Add(a, uint32(B+fC)))
	fF = fv - ci
	if fF != 0 {
		aK = fD
		fu = fE
		fv = fF
		goto aE
	}
	cj = fD + aJ
	ck = fE
i:
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	goto aB
aC:
	fi = 0 - fh
	cf = aH
	fj = cd
	fk = ce
	fl = aI
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fk
	fm = 1
	fn = fl - fm
	fo = 4
	fp = cf + fo
	cg = fj + fo
	fq = *(*int32)(unsafe.Add(a, uint32(cg)))
	fr = fi + fm
	if fr != 0 {
		fi = fr
		cf = fp
		fj = cg
		fk = fq
		fl = fn
		goto aF
	}
	aJ = fp
	fs = cg
	ch = fq
	ft = fn
	goto aD
as:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 0
	goto at
au:
	fH = -1
	goto av
aw:
	m.StepsLeft = b - 1
	oP = Fn14974(m, y, 1)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	fI = oP
	goto ax
P:
	fL = o - (fJ+19)&-16
	m.G0 = fL
	l = fL
	goto Q
R:
	cm = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aL = t - 1
	if aL == 0 {
		goto aG
	}
	fM = aL & 7
	if fM == 0 {
		goto aH
	}
	fN = 0 - fM
	co = i
	fO = cm
	fP = cn
	fQ = aL
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fP
	fR = 1
	fS = fQ - fR
	fT = 4
	fU = co + fT
	cp = fO + fT
	fV = *(*int32)(unsafe.Add(a, uint32(cp)))
	fW = fN + fR
	if fW != 0 {
		fN = fW
		co = fU
		fO = cp
		fP = fV
		fQ = fS
		goto aI
	}
	aM = fU
	fX = cp
	cq = fV
	fY = fS
aJ:
	if uint32(t-2) < 7 {
		cs = aM
		ct = cq
		goto j
	}
	aN = 0
	fZ = cq
	f0 = fY
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = aN + aM
	*(*int32)(unsafe.Add(a, uint32(C))) = fZ
	f1 = 4
	D = aN + fX
	oU = *(*int32)(unsafe.Add(a, uint32(D+f1)))
	*(*int32)(unsafe.Add(a, uint32(C+f1))) = oU
	cr = 8
	oV = *(*int32)(unsafe.Add(a, uint32(D+cr)))
	*(*int32)(unsafe.Add(a, uint32(C+cr))) = oV
	f2 = 12
	oW = *(*int32)(unsafe.Add(a, uint32(D+f2)))
	*(*int32)(unsafe.Add(a, uint32(C+f2))) = oW
	f3 = 16
	oX = *(*int32)(unsafe.Add(a, uint32(D+f3)))
	*(*int32)(unsafe.Add(a, uint32(C+f3))) = oX
	f4 = 20
	oY = *(*int32)(unsafe.Add(a, uint32(D+f4)))
	*(*int32)(unsafe.Add(a, uint32(C+f4))) = oY
	f5 = 24
	oZ = *(*int32)(unsafe.Add(a, uint32(D+f5)))
	*(*int32)(unsafe.Add(a, uint32(C+f5))) = oZ
	f6 = 28
	o0 = *(*int32)(unsafe.Add(a, uint32(D+f6)))
	*(*int32)(unsafe.Add(a, uint32(C+f6))) = o0
	f7 = 32
	f8 = aN + f7
	f9 = *(*int32)(unsafe.Add(a, uint32(D+f7)))
	ga = f0 - cr
	if ga != 0 {
		aN = f8
		fZ = f9
		f0 = ga
		goto aK
	}
	cs = f8 + aM
	ct = f9
j:
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	goto S
aG:
	cs = i
	ct = cn
	goto j
aH:
	aM = i
	fX = cm
	cq = cn
	fY = aL
	goto aJ
T:
	cA = j
	cB = cv
	goto g
U:
	aP = j
	gm = cu
	cy = cv
	gn = aO
	goto W
Y:
	aR = gB
	goto Z
aa:
	gD = 1
	aS = int32(uint32(f) >> (uint(gD) % 32))
	aT = base.I32_div_u_s(f, int32(3))
	if uint32(aS) < uint32(aT) {
		goto aL
	}
	gE = aT
aM:
	ai = f - gE
	if 400 <= ai {
		goto aN
	}
	cE = ai
aO:
	if uint32(aT) < uint32(aS) {
		goto aP
	}
	gG = aT
aQ:
	gH = f + gG - 1
	if gH < cE {
		goto aR
	}
	gI = gH
aS:
	gJ = 2
	pa = base.I32_div_s(ai+1, gJ)
	gK = pa<<(uint(gJ)%32) + 4
	gL = gI + gK
	if aR < gL {
		goto aT
	}
	cF = aR
aU:
	if cF <= 4203 {
		goto aV
	}
	gM = cF
aW:
	gN = gK
	gO = gC<<(uint(gD)%32) + gM
	goto ab
aL:
	gE = aS
	goto aM
aN:
	if uint32(ai) < 102145 {
		goto aX
	}
	gF = 9
aY:
	if 26148865 <= uint32(ai) {
		goto aZ
	}
	cD = gF
a0:
	o8 = base.I32_div_u_s(ai-1, int32(399))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o8)>>(uint(cD)%32)))+uint32(_consts[177]))))
	cE = int32(uint32(ai+3)>>2)*20 + (cD+o9)*22 + 378
	goto aO
aX:
	gF = 1
	goto aY
aZ:
	cD = 17
	goto a0
aP:
	gG = aS
	goto aQ
aR:
	gI = cE
	goto aS
aT:
	cF = gL
	goto aU
aV:
	gM = 4203
	goto aW
ac:
	gP = c - (cG+15)&-16
	m.G0 = gP
	d = gP
	goto ad
h:
	if f <= 599 {
		goto a1
	}
	hl = f<<3 + 8
	if hl != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	I = ah + -60
	aX = 1
	aY = int32(uint32(f) >> (uint(aX) % 32))
	hm = f - aY
	hn = 2
	ho = gC << (uint(hn) % 32)
	g = d + ho
	k = g + ho
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aX
	hp = base.I32_div_s(hm+aX, hn)
	at = hp + aX
	*(*int32)(unsafe.Add(a, uint32(I))) = at
	if at == 0 {
		goto k
	}
	hq = hp<<4 + 16
	if hq == 0 {
		goto k
	}
	base.MemoryFill(m, k, int32(0), hq)
k:
	hr = k + at*12
	hs = 1
	*(*int32)(unsafe.Add(a, uint32(hr))) = hs
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = hr
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = k + at<<3
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k + at<<2
	*(*int32)(unsafe.Add(a, uint32(k))) = hs
	ht = 2
	hu = aY << (uint(ht) % 32)
	v = k + gN<<(uint(ht)%32)
	m.StepsLeft = b - 1
	hv = Fn15148(m, i+hu, hu+j, hm, I, v)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if 0 < hv {
		goto a4
	}
	io = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = io
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = io
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k + f<<2
	m.StepsLeft = b - 1
	ip = Fn15141(m, i, j, f, 0, 9671, ah+-32, k)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	if ip == 0 {
		goto a5
	}
	pM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c8 = pM
	a6 = ip
a6:
	if 600 <= a6 {
		goto a7
	}
	n = c8
	h = a6
a8:
	jA = h + 1
	bk = h<<2 - 4
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = jA - 1
	if jB <= 0 {
		goto ba
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bk+i)))
	qA = *(*int32)(unsafe.Add(a, uint32(bk+j)))
	if qz == qA {
		jA = jB
		bk = bk - 4
		goto a9
	}
	qB = *(*int32)(unsafe.Add(a, uint32(d)))
	if qB|base.B2i32(n != 1) != 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	jC = Fn15150(m, l, e, ag, i, j, h, k)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	jD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if jD == 0 {
		r = jC
		goto b
	}
	m.StepsLeft = b - 1
	Fn14982(m, jD)
	a = m.M
	b = m.StepsLeft
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	r = jC
	goto b
af:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = f - 1
	if aU == 0 {
		cN = cI
		cO = l
		goto l
	}
	gS = aU & 7
	if gS != 0 {
		goto bc
	}
	g3 = aU
	cL = cI
	g4 = j
	aV = l
bd:
	if uint32(f-2) < 7 {
		cN = cL
		cO = aV
		goto l
	}
	g5 = g3
	g6 = cL
	aW = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = aW + aV
	*(*int32)(unsafe.Add(a, uint32(G))) = g6
	g7 = 4
	H = aW + g4
	pf = *(*int32)(unsafe.Add(a, uint32(H+g7)))
	*(*int32)(unsafe.Add(a, uint32(G+g7))) = pf
	cM = 8
	pg = *(*int32)(unsafe.Add(a, uint32(H+cM)))
	*(*int32)(unsafe.Add(a, uint32(G+cM))) = pg
	g8 = 12
	ph = *(*int32)(unsafe.Add(a, uint32(H+g8)))
	*(*int32)(unsafe.Add(a, uint32(G+g8))) = ph
	g9 = 16
	pi = *(*int32)(unsafe.Add(a, uint32(H+g9)))
	*(*int32)(unsafe.Add(a, uint32(G+g9))) = pi
	ha = 20
	pj = *(*int32)(unsafe.Add(a, uint32(H+ha)))
	*(*int32)(unsafe.Add(a, uint32(G+ha))) = pj
	hb = 24
	pk = *(*int32)(unsafe.Add(a, uint32(H+hb)))
	*(*int32)(unsafe.Add(a, uint32(G+hb))) = pk
	hc = 28
	pl = *(*int32)(unsafe.Add(a, uint32(H+hc)))
	*(*int32)(unsafe.Add(a, uint32(G+hc))) = pl
	hd = 32
	he = aW + hd
	hf = *(*int32)(unsafe.Add(a, uint32(H+hd)))
	hg = g5 - cM
	if hg != 0 {
		g5 = hg
		g6 = hf
		aW = he
		goto be
	}
	cN = hf
	cO = he + aV
l:
	*(*int32)(unsafe.Add(a, uint32(cO))) = cN
	goto ag
bc:
	gT = aU
	gU = cI
	gV = gS
	gW = j
	cJ = l
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gU
	gX = 1
	gY = gT - gX
	gZ = 4
	g0 = cJ + gZ
	cK = gW + gZ
	g1 = *(*int32)(unsafe.Add(a, uint32(cK)))
	g2 = gV - gX
	if g2 != 0 {
		gT = gY
		gU = g1
		gV = g2
		gW = cK
		cJ = g0
		goto bf
	}
	g3 = gY
	cL = g1
	g4 = cK
	aV = g0
	goto bd
ah:
	r = f
	goto b
a1:
	m.StepsLeft = b - 1
	hj = Fn15150(m, l, e, ag, i, j, f, d)
	a = m.M
	b = m.StepsLeft
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if hk == 0 {
		r = hj
		goto b
	}
	m.StepsLeft = b - 1
	Fn14982(m, hk)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	r = hj
	goto b
a2:
	base.MemoryFill(m, d, int32(0), hl)
	goto a3
a4:
	m.StepsLeft = b - 1
	pq = Fn15139(m, I, aY+hv, i, j, aY, v)
	a = m.M
	b = m.StepsLeft
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cP == 0 {
		a5 = cb
		goto m
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aZ = cP - 1
	if aZ == 0 {
		goto bg
	}
	hw = aZ & 7
	if hw == 0 {
		goto bh
	}
	cS = d
	hx = cR
	hy = hw
	hz = aZ
	hA = cQ
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hx
	hB = 1
	hC = hz - hB
	hD = 4
	hE = cS + hD
	cT = hA + hD
	hF = *(*int32)(unsafe.Add(a, uint32(cT)))
	hG = hy - hB
	if hG != 0 {
		cS = hE
		hx = hF
		hy = hG
		hz = hC
		hA = cT
		goto bi
	}
	a0 = hE
	cU = hF
	hH = hC
	hI = cT
bj:
	if uint32(cP-2) < 7 {
		cW = a0
		cX = cU
		goto n
	}
	a1 = 0
	hJ = cU
	hK = hH
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = a0 + a1
	*(*int32)(unsafe.Add(a, uint32(J))) = hJ
	hL = 4
	K = a1 + hI
	ps = *(*int32)(unsafe.Add(a, uint32(K+hL)))
	*(*int32)(unsafe.Add(a, uint32(J+hL))) = ps
	cV = 8
	pt = *(*int32)(unsafe.Add(a, uint32(K+cV)))
	*(*int32)(unsafe.Add(a, uint32(J+cV))) = pt
	hM = 12
	pu = *(*int32)(unsafe.Add(a, uint32(K+hM)))
	*(*int32)(unsafe.Add(a, uint32(J+hM))) = pu
	hN = 16
	pv = *(*int32)(unsafe.Add(a, uint32(K+hN)))
	*(*int32)(unsafe.Add(a, uint32(J+hN))) = pv
	hO = 20
	pw = *(*int32)(unsafe.Add(a, uint32(K+hO)))
	*(*int32)(unsafe.Add(a, uint32(J+hO))) = pw
	hP = 24
	px = *(*int32)(unsafe.Add(a, uint32(K+hP)))
	*(*int32)(unsafe.Add(a, uint32(J+hP))) = px
	hQ = 28
	py = *(*int32)(unsafe.Add(a, uint32(K+hQ)))
	*(*int32)(unsafe.Add(a, uint32(J+hQ))) = py
	hR = 32
	hS = a1 + hR
	hT = *(*int32)(unsafe.Add(a, uint32(K+hR)))
	hU = hK - cV
	if hU != 0 {
		a1 = hS
		hJ = hT
		hK = hU
		goto bk
	}
	cW = a0 + hS
	cX = hT
n:
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cY == 0 {
		a5 = cb
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a2 = cY - 1
	if a2 == 0 {
		goto bl
	}
	hV = a2 & 7
	if hV == 0 {
		goto bm
	}
	c1 = g
	hW = c0
	hX = hV
	hY = a2
	hZ = cZ
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = hW
	h0 = 1
	h1 = hY - h0
	h2 = 4
	h3 = c1 + h2
	c2 = hZ + h2
	h4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	h5 = hX - h0
	if h5 != 0 {
		c1 = h3
		hW = h4
		hX = h5
		hY = h1
		hZ = c2
		goto bn
	}
	a3 = h3
	c3 = h4
	h6 = h1
	h7 = c2
bo:
	if uint32(cY-2) < 7 {
		c5 = a3
		c6 = c3
		goto o
	}
	a4 = 0
	h8 = c3
	h9 = h6
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = a3 + a4
	*(*int32)(unsafe.Add(a, uint32(L))) = h8
	ia = 4
	N = a4 + h7
	pz = *(*int32)(unsafe.Add(a, uint32(N+ia)))
	*(*int32)(unsafe.Add(a, uint32(L+ia))) = pz
	c4 = 8
	pA = *(*int32)(unsafe.Add(a, uint32(N+c4)))
	*(*int32)(unsafe.Add(a, uint32(L+c4))) = pA
	ib = 12
	pB = *(*int32)(unsafe.Add(a, uint32(N+ib)))
	*(*int32)(unsafe.Add(a, uint32(L+ib))) = pB
	ic = 16
	pC = *(*int32)(unsafe.Add(a, uint32(N+ic)))
	*(*int32)(unsafe.Add(a, uint32(L+ic))) = pC
	id = 20
	pD = *(*int32)(unsafe.Add(a, uint32(N+id)))
	*(*int32)(unsafe.Add(a, uint32(L+id))) = pD
	ie = 24
	pE = *(*int32)(unsafe.Add(a, uint32(N+ie)))
	*(*int32)(unsafe.Add(a, uint32(L+ie))) = pE
	ig = 28
	pF = *(*int32)(unsafe.Add(a, uint32(N+ig)))
	*(*int32)(unsafe.Add(a, uint32(L+ig))) = pF
	ih = 32
	ii = a4 + ih
	ij = *(*int32)(unsafe.Add(a, uint32(N+ih)))
	ik = h9 - c4
	if ik != 0 {
		a4 = ii
		h8 = ij
		h9 = ik
		goto bp
	}
	c5 = a3 + ii
	c6 = ij
o:
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	pG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = pG
m:
	c7 = d + a5<<2
	il = a5 + 1
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = il - 1
	in = c7 - 4
	pH = *(*int32)(unsafe.Add(a, uint32(c7+ap)))
	pI = *(*int32)(unsafe.Add(a, uint32(in)))
	if pH|pI == 0 {
		c7 = in
		il = im
		goto bq
	}
	c8 = im
	a6 = pq
	goto a6
bg:
	cW = d
	cX = cR
	goto n
bh:
	a0 = d
	cU = cR
	hH = aZ
	hI = cQ
	goto bj
bl:
	c5 = g
	c6 = c0
	goto o
bm:
	a3 = g
	c3 = c0
	h6 = a2
	h7 = cZ
	goto bo
a5:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if iq != 0 {
		goto br
	}
bs:
	pL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	r = pL
	goto b
br:
	m.StepsLeft = b - 1
	Fn14982(m, iq)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	goto bs
a7:
	p = c8
	au = a6
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ah + -60
	a7 = base.I32_div_u_s(au, int32(3))
	ir = au - a7
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c9
	is = base.I32_div_s(ir+c9, int32(2))
	av = is + c9
	*(*int32)(unsafe.Add(a, uint32(O))) = av
	if av == 0 {
		goto p
	}
	it = is<<4 + 16
	if it == 0 {
		goto p
	}
	base.MemoryFill(m, k, int32(0), it)
p:
	iu = k + av*12
	iv = 1
	*(*int32)(unsafe.Add(a, uint32(iu))) = iv
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = iu
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = k + av<<3
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = k + av<<2
	*(*int32)(unsafe.Add(a, uint32(k))) = iv
	iw = a7 << 2
	m.StepsLeft = b - 1
	ix = Fn15148(m, i+iw, iw+j, ir, O, v)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if 0 < ix {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k + au<<2
	m.StepsLeft = b - 1
	jx = Fn15141(m, i, j, au, 0, 9671, ah+-32, k)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	if jx == 0 {
		goto bv
	}
	qy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bj = qy
	ax = jx
q:
	if 599 < ax {
		p = bj
		au = ax
		goto bt
	}
	n = bj
	h = ax
	goto a8
bw:
	jz = aw << 2
	*(*int32)(unsafe.Add(a, uint32(d+jz))) = dn
	*(*int32)(unsafe.Add(a, uint32(jz+g))) = dw
	bj = aw + 1
	ax = iy
	goto q
bu:
	m.StepsLeft = b - 1
	iy = Fn15139(m, O, a7+ix, i, j, a7, v)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if p != 0 {
		goto bx
	}
by:
	R = v + p<<2
	iT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= df {
		goto bz
	}
	m.StepsLeft = b - 1
	p2 = Fn15015(m, R, v, p, iT, df)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	p6 = Fn15015(m, d, g, p, p4, p5)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
bA:
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dg = p8 + p
	iU = 0
	if dg != 1 {
		goto bB
	}
	i5 = d
	i6 = d
	i7 = R
	i8 = iU
bC:
	i9 = *(*int32)(unsafe.Add(a, uint32(i7)))
	qb = *(*int32)(unsafe.Add(a, uint32(i6)))
	dm = i9 + qb
	ja = dm + i8
	*(*int32)(unsafe.Add(a, uint32(i5))) = ja
	dn = base.B2i32(uint32(dm) < uint32(i9)) | base.B2i32(uint32(ja) < uint32(dm))
bD:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= do {
		goto bE
	}
	m.StepsLeft = b - 1
	qi = Fn15015(m, R, g, p, jb, do)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	qk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ql = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	qm = Fn15015(m, g, v, p, qk, ql)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
bF:
	qo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dp = qo + p
	jc = 0
	if dp != 1 {
		goto bG
	}
	jn = g
	jo = g
	jp = R
	jq = jc
bH:
	jr = *(*int32)(unsafe.Add(a, uint32(jp)))
	qr = *(*int32)(unsafe.Add(a, uint32(jo)))
	dv = jr + qr
	js = dv + jq
	*(*int32)(unsafe.Add(a, uint32(jn))) = js
	dw = base.B2i32(uint32(dv) < uint32(jr)) | base.B2i32(uint32(js) < uint32(dv))
bI:
	qs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = qs + p
	if dn|dw != 0 {
		goto bw
	}
	jt = 2
	dx = d + (aw+f)<<(uint(jt)%32)
	dy = d - 4 + aw<<(uint(jt)%32)
	ju = aw + 1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = ju - 1
	qt = *(*int32)(unsafe.Add(a, uint32(dy)))
	qu = *(*int32)(unsafe.Add(a, uint32(dx)))
	jw = 4
	if qt|qu == 0 {
		dx = dx - jw
		dy = dy - jw
		ju = jv
		goto bJ
	}
	bj = jv
	ax = iy
	goto q
bx:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = p - 1
	if a8 == 0 {
		goto bK
	}
	iz = a8 & 7
	if iz == 0 {
		goto bL
	}
	iA = da
	a9 = 0
	iB = a8
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a9+v))) = iA
	iC = iB - 1
	iD = 4
	iE = *(*int32)(unsafe.Add(a, uint32(a9+d+iD)))
	ba = a9 + iD
	if ba != iz<<2 {
		iA = iE
		a9 = ba
		iB = iC
		goto bM
	}
	db = iE
	iF = iC
	bb = ba + v
	iG = ba + d
bN:
	if uint32(p-2) < 7 {
		dd = db
		de = bb
		goto r
	}
	iH = db
	bc = 0
	iI = iF
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = bc + bb
	*(*int32)(unsafe.Add(a, uint32(P))) = iH
	iJ = 4
	Q = bc + iG
	pP = *(*int32)(unsafe.Add(a, uint32(Q+iJ)))
	*(*int32)(unsafe.Add(a, uint32(P+iJ))) = pP
	dc = 8
	pQ = *(*int32)(unsafe.Add(a, uint32(Q+dc)))
	*(*int32)(unsafe.Add(a, uint32(P+dc))) = pQ
	iK = 12
	pR = *(*int32)(unsafe.Add(a, uint32(Q+iK)))
	*(*int32)(unsafe.Add(a, uint32(P+iK))) = pR
	iL = 16
	pS = *(*int32)(unsafe.Add(a, uint32(Q+iL)))
	*(*int32)(unsafe.Add(a, uint32(P+iL))) = pS
	iM = 20
	pT = *(*int32)(unsafe.Add(a, uint32(Q+iM)))
	*(*int32)(unsafe.Add(a, uint32(P+iM))) = pT
	iN = 24
	pU = *(*int32)(unsafe.Add(a, uint32(Q+iN)))
	*(*int32)(unsafe.Add(a, uint32(P+iN))) = pU
	iO = 28
	pV = *(*int32)(unsafe.Add(a, uint32(Q+iO)))
	*(*int32)(unsafe.Add(a, uint32(P+iO))) = pV
	iP = 32
	iQ = bc + iP
	iR = *(*int32)(unsafe.Add(a, uint32(Q+iP)))
	iS = iI - dc
	if iS != 0 {
		iH = iR
		bc = iQ
		iI = iS
		goto bO
	}
	dd = iR
	de = iQ + bb
r:
	*(*int32)(unsafe.Add(a, uint32(de))) = dd
	goto by
bK:
	dd = da
	de = v
	goto r
bL:
	db = da
	iF = a8
	bb = v
	iG = d
	goto bN
bz:
	m.StepsLeft = b - 1
	pW = Fn15015(m, R, iT, df, v, p)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	p0 = Fn15015(m, d, pY, pZ, g, p)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto bA
bB:
	bd = d
	be = d
	bf = R
	iV = dg & -2
	iW = iU
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bf)))
	p9 = *(*int32)(unsafe.Add(a, uint32(be)))
	dh = iX + p9
	iY = iW + dh
	*(*int32)(unsafe.Add(a, uint32(bd))) = iY
	di = 4
	iZ = *(*int32)(unsafe.Add(a, uint32(bf+di)))
	qa = *(*int32)(unsafe.Add(a, uint32(be+di)))
	dj = iZ + qa
	i0 = dj + (base.B2i32(uint32(dh) < uint32(iX)) | base.B2i32(uint32(iY) < uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bd+di))) = i0
	dk = base.B2i32(uint32(dj) < uint32(iZ)) | base.B2i32(uint32(i0) < uint32(dj))
	dl = 8
	i1 = bd + dl
	i2 = bf + dl
	i3 = be + dl
	i4 = iV - 2
	if i4 != 0 {
		bd = i1
		be = i3
		bf = i2
		iV = i4
		iW = dk
		goto bP
	}
	if dg&1 == 0 {
		dn = dk
		goto bD
	}
	i5 = i1
	i6 = i3
	i7 = i2
	i8 = dk
	goto bC
bE:
	m.StepsLeft = b - 1
	qc = Fn15015(m, R, jb, do, g, p)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	qe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	qg = Fn15015(m, g, qe, qf, v, p)
	a = m.M
	b = m.StepsLeft
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	goto bF
bG:
	bg = g
	bh = g
	bi = R
	jd = dp & -2
	je = jc
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = *(*int32)(unsafe.Add(a, uint32(bi)))
	qp = *(*int32)(unsafe.Add(a, uint32(bh)))
	dq = jf + qp
	jg = je + dq
	*(*int32)(unsafe.Add(a, uint32(bg))) = jg
	dr = 4
	jh = *(*int32)(unsafe.Add(a, uint32(bi+dr)))
	qq = *(*int32)(unsafe.Add(a, uint32(bh+dr)))
	ds = jh + qq
	ji = ds + (base.B2i32(uint32(dq) < uint32(jf)) | base.B2i32(uint32(jg) < uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(bg+dr))) = ji
	dt = base.B2i32(uint32(ds) < uint32(jh)) | base.B2i32(uint32(ji) < uint32(ds))
	du = 8
	jj = bg + du
	jk = bi + du
	jl = bh + du
	jm = jd - 2
	if jm != 0 {
		bg = jj
		bh = jl
		bi = jk
		jd = jm
		je = dt
		goto bQ
	}
	if dp&1 == 0 {
		dw = dt
		goto bI
	}
	jn = jj
	jo = jl
	jp = jk
	jq = dt
	goto bH
bv:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if jy != 0 {
		goto bR
	}
bS:
	qx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	r = qx
	goto b
bR:
	m.StepsLeft = b - 1
	Fn14982(m, jy)
	a = m.M
	b = m.StepsLeft
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	goto bS
bb:
	kT = h << 2
	w = k + kT
	if h != 0 {
		goto bT
	}
bU:
	lC = w + kT
	m.StepsLeft = b - 1
	q = Fn15150(m, l, k, ah+-60, w, lC, h, w+h<<3)
	a = m.M
	b = m.StepsLeft
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	if n <= 0 {
		aq = n
		goto s
	}
	d9 = n<<2 + d - 4
	bD = n
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rc = *(*int32)(unsafe.Add(a, uint32(d9)))
	if rc != 0 {
		aq = bD
		goto s
	}
	lD = 1
	if lD < bD {
		d9 = d9 - 4
		bD = bD - lD
		goto bV
	}
	ea = 0
	lE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if lE == ea {
		ei = ea
		goto d
	}
	aC = ea
	al = lE
bW:
	l7 = al >> 31
	bH = al ^ l7 - l7
	x = lC + 4
	if h <= 0 {
		aD = h
		goto t
	}
	bI = h
	ej = h<<2 + i - 4
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	re = *(*int32)(unsafe.Add(a, uint32(ej)))
	if re != 0 {
		aD = bI
		goto t
	}
	l8 = 1
	if l8 < bI {
		bI = bI - l8
		ej = ej - 4
		goto bX
	}
	ek = 0
bY:
	m.StepsLeft = b - 1
	rh = Fn15015(m, x, k, bH, i, ek)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	el = ek
bZ:
	z = el + bH
	if 0 < al {
		goto b0
	}
	if q == 0 {
		goto e
	}
	mC = 0
	if q != 1 {
		goto b1
	}
	mN = x
	mO = x
	mP = l
	mQ = mC
b2:
	mR = *(*int32)(unsafe.Add(a, uint32(mP)))
	rm = *(*int32)(unsafe.Add(a, uint32(mO)))
	ex = mR + rm
	mS = ex + mQ
	*(*int32)(unsafe.Add(a, uint32(mN))) = mS
	mT = base.B2i32(uint32(ex) < uint32(mR)) | base.B2i32(uint32(mS) < uint32(ex))
b3:
	if mT == 0 {
		goto e
	}
	mU = 3
	if z < q {
		goto b4
	}
	mV = z
b5:
	bR = h<<(uint(mU)%32) + f<<(uint(mU)%32) + q<<2 + d + 12
	mW = mV - q + 1
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mX = mW - 1
	if mX == 0 {
		goto e
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bR)))
	mY = rn + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = mY
	if mY == 0 {
		bR = bR + 4
		mW = mX
		goto b6
	}
e:
	ro = *(*int32)(unsafe.Add(a, uint32(x+z<<2-4)))
	bS = z - base.B2i32(ro == 0)
u:
	if h <= 0 {
		bU = h
		goto v
	}
	ey = h<<2 + j - 4
	bT = h
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ey)))
	if rp != 0 {
		bU = bT
		goto v
	}
	mZ = 1
	if mZ < bT {
		ey = ey - 4
		bT = bT - mZ
		goto b7
	}
	bU = 0
v:
	m.StepsLeft = b - 1
	Fn15100(m, w, x, bS, j, bU)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	m0 = bS - bU + 1
	rr = *(*int32)(unsafe.Add(a, uint32(w+m0<<2-4)))
	am = m0 - base.B2i32(rr == 0)
w:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bV <= 0 {
		goto b8
	}
	bW = bV
b9:
	if n <= 0 {
		ar = n
		goto x
	}
	ez = d + (n<<2 + ap)
	bX = n
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rs = *(*int32)(unsafe.Add(a, uint32(ez)))
	if rs != 0 {
		ar = bX
		goto x
	}
	m2 = 1
	if m2 < bX {
		ez = ez - 4
		bX = bX - m2
		goto ca
	}
	ar = 0
x:
	if bW <= ar {
		goto cb
	}
	m.StepsLeft = b - 1
	rv = Fn15015(m, e, k, bW, g, ar)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
cc:
	rx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m3 = rx + ar
	ry = *(*int32)(unsafe.Add(a, uint32(e+m3<<2-4)))
	m4 = 0
	s = m3 - base.B2i32(ry == m4)
	if m4 < am {
		goto cd
	}
	eW = s
ce:
	nG = 0
	if nG < bV {
		goto cf
	}
	nH = nG - eW
cg:
	*(*int32)(unsafe.Add(a, uint32(ag))) = nH
ch:
	nI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if nI == 0 {
		r = q
		goto b
	}
	m.StepsLeft = b - 1
	Fn14982(m, nI)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	r = q
	goto b
ba:
	if h != 0 {
		goto ci
	}
cj:
	j3 = n + 1
	dG = d + n<<2
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = j3 - 1
	if j4 <= 0 {
		goto cl
	}
	j5 = dG - 4
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(dG+ap)))
	if j6 == j7 {
		j3 = j4
		dG = j5
		goto ck
	}
	if uint32(j6) <= uint32(j7) {
		goto cm
	}
cl:
	dH = n + 7
	dI = d + (n<<2 + ap)
	j8 = n
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = j8 - 1
	qL = *(*int32)(unsafe.Add(a, uint32(dI)))
	if qL == 0 {
		dH = dH + 7
		dI = dI - 4
		j8 = aj
		goto cn
	}
	j9 = 0
	ka = aj + 1
	if ka == j9 {
		d0 = j9
		goto y
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj == 0 {
		dP = dJ
		dQ = e
		goto z
	}
	if aj&7 != 0 {
		goto co
	}
	dN = dJ
	kh = aj
	ki = g
	bo = e
cp:
	if uint32(aj-1) < 7 {
		dP = dN
		dQ = bo
		goto z
	}
	kj = dN
	kk = kh
	bp = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = bp + bo
	*(*int32)(unsafe.Add(a, uint32(U))) = kj
	kl = 4
	V = bp + ki
	qM = *(*int32)(unsafe.Add(a, uint32(V+kl)))
	*(*int32)(unsafe.Add(a, uint32(U+kl))) = qM
	dO = 8
	qN = *(*int32)(unsafe.Add(a, uint32(V+dO)))
	*(*int32)(unsafe.Add(a, uint32(U+dO))) = qN
	km = 12
	qO = *(*int32)(unsafe.Add(a, uint32(V+km)))
	*(*int32)(unsafe.Add(a, uint32(U+km))) = qO
	kn = 16
	qP = *(*int32)(unsafe.Add(a, uint32(V+kn)))
	*(*int32)(unsafe.Add(a, uint32(U+kn))) = qP
	ko = 20
	qQ = *(*int32)(unsafe.Add(a, uint32(V+ko)))
	*(*int32)(unsafe.Add(a, uint32(U+ko))) = qQ
	kp = 24
	qR = *(*int32)(unsafe.Add(a, uint32(V+kp)))
	*(*int32)(unsafe.Add(a, uint32(U+kp))) = qR
	kq = 28
	qS = *(*int32)(unsafe.Add(a, uint32(V+kq)))
	*(*int32)(unsafe.Add(a, uint32(U+kq))) = qS
	kr = 32
	ks = bp + kr
	kt = *(*int32)(unsafe.Add(a, uint32(V+kr)))
	ku = kk - dO
	if ku != 0 {
		kj = kt
		kk = ku
		bp = ks
		goto cq
	}
	dP = kt
	dQ = ks + bo
z:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP
	d0 = ka
y:
	*(*int32)(unsafe.Add(a, uint32(ag))) = d0
	kS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if kS == 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	Fn14982(m, kS)
	a = m.M
	b = m.StepsLeft
	qV = m.ExcPending
	if qV != 0 {
		goto a
	}
	r = h
	goto b
ci:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = h - 1
	if bl == 0 {
		dE = dz
		dF = l
		goto A
	}
	jE = bl & 7
	if jE != 0 {
		goto cs
	}
	dC = dz
	jP = bl
	jQ = i
	bm = l
ct:
	if uint32(h-2) < 7 {
		dE = dC
		dF = bm
		goto A
	}
	jR = dC
	bn = 0
	jS = jP
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = bn + bm
	*(*int32)(unsafe.Add(a, uint32(S))) = jR
	jT = 4
	T = bn + jQ
	qE = *(*int32)(unsafe.Add(a, uint32(T+jT)))
	*(*int32)(unsafe.Add(a, uint32(S+jT))) = qE
	dD = 8
	qF = *(*int32)(unsafe.Add(a, uint32(T+dD)))
	*(*int32)(unsafe.Add(a, uint32(S+dD))) = qF
	jU = 12
	qG = *(*int32)(unsafe.Add(a, uint32(T+jU)))
	*(*int32)(unsafe.Add(a, uint32(S+jU))) = qG
	jV = 16
	qH = *(*int32)(unsafe.Add(a, uint32(T+jV)))
	*(*int32)(unsafe.Add(a, uint32(S+jV))) = qH
	jW = 20
	qI = *(*int32)(unsafe.Add(a, uint32(T+jW)))
	*(*int32)(unsafe.Add(a, uint32(S+jW))) = qI
	jX = 24
	qJ = *(*int32)(unsafe.Add(a, uint32(T+jX)))
	*(*int32)(unsafe.Add(a, uint32(S+jX))) = qJ
	jY = 28
	qK = *(*int32)(unsafe.Add(a, uint32(T+jY)))
	*(*int32)(unsafe.Add(a, uint32(S+jY))) = qK
	jZ = 32
	j0 = bn + jZ
	j1 = *(*int32)(unsafe.Add(a, uint32(T+jZ)))
	j2 = jS - dD
	if j2 != 0 {
		jR = j1
		bn = j0
		jS = j2
		goto cu
	}
	dE = j1
	dF = j0 + bm
A:
	*(*int32)(unsafe.Add(a, uint32(dF))) = dE
	goto cj
cs:
	jF = dz
	jG = jE
	jH = bl
	jI = i
	dA = l
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = jF
	jJ = 1
	jK = jH - jJ
	jL = 4
	jM = dA + jL
	dB = jI + jL
	jN = *(*int32)(unsafe.Add(a, uint32(dB)))
	jO = jG - jJ
	if jO != 0 {
		jF = jN
		jG = jO
		jH = jK
		jI = dB
		dA = jM
		goto cv
	}
	dC = jN
	jP = jK
	jQ = dB
	bm = jM
	goto ct
cm:
	if 0 < n {
		goto cw
	}
	if n != 0 {
		br = n
		goto B
	}
	dZ = 0
C:
	d0 = 0 - dZ
	goto y
co:
	kb = dJ
	kc = 0
	kd = g
	dK = e
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kb
	ke = 4
	kf = dK + ke
	dL = kd + ke
	kg = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = kc + 1
	if dH&7 != dM {
		kb = kg
		kc = dM
		kd = dL
		dK = kf
		goto cx
	}
	dN = kg
	kh = aj - dM
	ki = dL
	bo = kf
	goto cp
B:
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	bs = br - 1
	if bs == 0 {
		dX = dS
		dY = e
		goto D
	}
	kw = bs & 7
	if kw != 0 {
		goto cy
	}
	dV = dS
	kH = d
	kI = bs
	bt = e
cz:
	if uint32(br-2) < 7 {
		dX = dV
		dY = bt
		goto D
	}
	kJ = dV
	bu = 0
	kK = kI
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = bu + bt
	*(*int32)(unsafe.Add(a, uint32(ay))) = kJ
	kL = 4
	az = bu + kH
	qU = *(*int32)(unsafe.Add(a, uint32(az+kL)))
	*(*int32)(unsafe.Add(a, uint32(ay+kL))) = qU
	dW = 8
	sl = *(*int64)(unsafe.Add(a, uint32(az+dW)))
	*(*int64)(unsafe.Add(a, uint32(ay+dW))) = sl
	kM = 16
	sm = *(*int64)(unsafe.Add(a, uint32(az+kM)))
	*(*int64)(unsafe.Add(a, uint32(ay+kM))) = sm
	kN = 24
	sn = *(*int64)(unsafe.Add(a, uint32(az+kN)))
	*(*int64)(unsafe.Add(a, uint32(ay+kN))) = sn
	kO = 32
	kP = bu + kO
	kQ = *(*int32)(unsafe.Add(a, uint32(az+kO)))
	kR = kK - dW
	if kR != 0 {
		kJ = kQ
		bu = kP
		kK = kR
		goto cA
	}
	dX = kQ
	dY = kP + bt
D:
	*(*int32)(unsafe.Add(a, uint32(dY))) = dX
	dZ = br
	goto C
cw:
	dR = n<<2 + d - 4
	bq = n
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if qT != 0 {
		br = bq
		goto B
	}
	kv = 1
	if kv < bq {
		dR = dR - 4
		bq = bq - kv
		goto cB
	}
	dZ = 0
	goto C
cy:
	kx = dS
	ky = kw
	kz = d
	kA = bs
	dT = e
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = kx
	kB = 1
	kC = kA - kB
	kD = 4
	kE = dT + kD
	dU = kz + kD
	kF = *(*int32)(unsafe.Add(a, uint32(dU)))
	kG = ky - kB
	if kG != 0 {
		kx = kF
		ky = kG
		kz = dU
		kA = kC
		dT = kE
		goto cC
	}
	dV = kF
	kH = dU
	kI = kC
	bt = kE
	goto cz
cr:
	r = h
	goto b
bT:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = h - 1
	if ak != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	ra = *(*int32)(unsafe.Add(a, uint32(j)))
	d7 = ra
	d8 = w + h<<2
E:
	*(*int32)(unsafe.Add(a, uint32(d8))) = d7
	goto bU
cD:
	kU = h - 2
	kV = ak & 7
	if kV == 0 {
		goto cE
	}
	kW = d1
	kX = ak
	bv = 0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bv+w))) = kW
	kY = kX - 1
	kZ = 4
	k0 = *(*int32)(unsafe.Add(a, uint32(bv+i+kZ)))
	bw = bv + kZ
	if bw != kV<<2 {
		kW = k0
		kX = kY
		bv = bw
		goto cF
	}
	d2 = k0
	k1 = kY
	k2 = bw + i
	bx = bw + w
cG:
	if 7 <= uint32(kU) {
		goto cH
	}
	lf = d2
	lg = bx
cI:
	*(*int32)(unsafe.Add(a, uint32(lg))) = lf
	d4 = w + h<<2
	lh = *(*int32)(unsafe.Add(a, uint32(j)))
	li = ak & 7
	if li != 0 {
		goto cJ
	}
	d5 = lh
	lo = ak
	bB = d4
	lp = j
cK:
	if uint32(kU) < 7 {
		d7 = d5
		d8 = bB
		goto E
	}
	lq = d5
	bC = 0
	lr = lo
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = bC + bB
	*(*int32)(unsafe.Add(a, uint32(Y))) = lq
	ls = 4
	Z = bC + lp
	q3 = *(*int32)(unsafe.Add(a, uint32(Z+ls)))
	*(*int32)(unsafe.Add(a, uint32(Y+ls))) = q3
	d6 = 8
	q4 = *(*int32)(unsafe.Add(a, uint32(Z+d6)))
	*(*int32)(unsafe.Add(a, uint32(Y+d6))) = q4
	lt = 12
	q5 = *(*int32)(unsafe.Add(a, uint32(Z+lt)))
	*(*int32)(unsafe.Add(a, uint32(Y+lt))) = q5
	lu = 16
	q6 = *(*int32)(unsafe.Add(a, uint32(Z+lu)))
	*(*int32)(unsafe.Add(a, uint32(Y+lu))) = q6
	lv = 20
	q7 = *(*int32)(unsafe.Add(a, uint32(Z+lv)))
	*(*int32)(unsafe.Add(a, uint32(Y+lv))) = q7
	lw = 24
	q8 = *(*int32)(unsafe.Add(a, uint32(Z+lw)))
	*(*int32)(unsafe.Add(a, uint32(Y+lw))) = q8
	lx = 28
	q9 = *(*int32)(unsafe.Add(a, uint32(Z+lx)))
	*(*int32)(unsafe.Add(a, uint32(Y+lx))) = q9
	ly = 32
	lz = bC + ly
	lA = *(*int32)(unsafe.Add(a, uint32(Z+ly)))
	lB = lr - d6
	if lB != 0 {
		lq = lA
		bC = lz
		lr = lB
		goto cL
	}
	d7 = lA
	d8 = lz + bB
	goto E
cE:
	d2 = d1
	k1 = ak
	k2 = i
	bx = w
	goto cG
cH:
	k3 = d2
	k4 = k1
	by = cb
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = by + bx
	*(*int32)(unsafe.Add(a, uint32(W))) = k3
	k5 = 4
	X = k2 + by
	qW = *(*int32)(unsafe.Add(a, uint32(X+k5)))
	*(*int32)(unsafe.Add(a, uint32(W+k5))) = qW
	d3 = 8
	qX = *(*int32)(unsafe.Add(a, uint32(X+d3)))
	*(*int32)(unsafe.Add(a, uint32(W+d3))) = qX
	k6 = 12
	qY = *(*int32)(unsafe.Add(a, uint32(X+k6)))
	*(*int32)(unsafe.Add(a, uint32(W+k6))) = qY
	k7 = 16
	qZ = *(*int32)(unsafe.Add(a, uint32(X+k7)))
	*(*int32)(unsafe.Add(a, uint32(W+k7))) = qZ
	k8 = 20
	q0 = *(*int32)(unsafe.Add(a, uint32(X+k8)))
	*(*int32)(unsafe.Add(a, uint32(W+k8))) = q0
	k9 = 24
	q1 = *(*int32)(unsafe.Add(a, uint32(X+k9)))
	*(*int32)(unsafe.Add(a, uint32(W+k9))) = q1
	la = 28
	q2 = *(*int32)(unsafe.Add(a, uint32(X+la)))
	*(*int32)(unsafe.Add(a, uint32(W+la))) = q2
	lb = 32
	lc = by + lb
	ld = *(*int32)(unsafe.Add(a, uint32(X+lb)))
	le = k4 - d3
	if le != 0 {
		k3 = ld
		k4 = le
		by = lc
		goto cM
	}
	lf = ld
	lg = lc + bx
	goto cI
cJ:
	lj = lh
	bz = 0
	lk = ak
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bz+d4))) = lj
	ll = lk - 1
	lm = 4
	ln = *(*int32)(unsafe.Add(a, uint32(bz+j+lm)))
	bA = bz + lm
	if bA != li<<2 {
		lj = ln
		bz = bA
		lk = ll
		goto cN
	}
	d5 = ln
	lo = ll
	bB = bA + d4
	lp = bA + j
	goto cK
d:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0 - ei
	goto ch
s:
	lF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if lF != 0 {
		aC = aq
		al = lF
		goto bW
	}
	if aq == 0 {
		goto cO
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = aq - 1
	if bE == 0 {
		eg = eb
		eh = e
		goto F
	}
	lG = bE & 7
	if lG != 0 {
		goto cP
	}
	ee = eb
	lR = d
	lS = bE
	bF = e
cQ:
	if uint32(aq-2) < 7 {
		eg = ee
		eh = bF
		goto F
	}
	lT = ee
	lU = lS
	bG = 0
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = bF + bG
	*(*int32)(unsafe.Add(a, uint32(aA))) = lT
	lV = 4
	aB = lR + bG
	rd = *(*int32)(unsafe.Add(a, uint32(aB+lV)))
	*(*int32)(unsafe.Add(a, uint32(aA+lV))) = rd
	ef = 8
	so = *(*int64)(unsafe.Add(a, uint32(aB+ef)))
	*(*int64)(unsafe.Add(a, uint32(aA+ef))) = so
	lW = 16
	sp = *(*int64)(unsafe.Add(a, uint32(aB+lW)))
	*(*int64)(unsafe.Add(a, uint32(aA+lW))) = sp
	lX = 24
	sq = *(*int64)(unsafe.Add(a, uint32(aB+lX)))
	*(*int64)(unsafe.Add(a, uint32(aA+lX))) = sq
	lY = 32
	lZ = bG + lY
	l5 = *(*int32)(unsafe.Add(a, uint32(aB+lY)))
	l6 = lU - ef
	if l6 != 0 {
		lT = l5
		lU = l6
		bG = lZ
		goto cR
	}
	eg = l5
	eh = bF + lZ
F:
	*(*int32)(unsafe.Add(a, uint32(eh))) = eg
	ei = aq
	goto d
cO:
	ei = 0
	goto d
cP:
	lH = eb
	lI = lG
	lJ = d
	lK = bE
	ec = e
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = lH
	lL = 1
	lM = lK - lL
	lN = 4
	lO = ec + lN
	ed = lJ + lN
	lP = *(*int32)(unsafe.Add(a, uint32(ed)))
	lQ = lI - lL
	if lQ != 0 {
		lH = lP
		lI = lQ
		lJ = ed
		lK = lM
		ec = lO
		goto cS
	}
	ee = lP
	lR = ed
	lS = lM
	bF = lO
	goto cQ
t:
	if aD < bH {
		ek = aD
		goto bY
	}
	m.StepsLeft = b - 1
	rf = Fn15015(m, x, i, aD, k, bH)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	el = aD
	goto bZ
b0:
	if q == 0 {
		goto f
	}
	l9 = 0
	if q != 1 {
		goto cT
	}
	mm = x
	mn = x
	mo = l
	eq = l9
cU:
	mp = *(*int32)(unsafe.Add(a, uint32(mn)))
	mq = *(*int32)(unsafe.Add(a, uint32(mo)))
	mr = mp - mq
	*(*int32)(unsafe.Add(a, uint32(mm))) = mr - eq
	ms = base.B2i32(uint32(mp) < uint32(mq)) | base.B2i32(uint32(mr) < uint32(eq))
cV:
	if ms == 0 {
		goto f
	}
	mt = 3
	if z < q {
		goto cW
	}
	mu = z
cX:
	mv = mu - q + 1
	bM = h<<(uint(mt)%32) + f<<(uint(mt)%32) + q<<2 + d + 12
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = mv - 1
	if mw == 0 {
		goto f
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = mx - 1
	if mx == 0 {
		mv = mw
		bM = bM + 4
		goto cY
	}
f:
	if 0 < z {
		goto cZ
	}
	if z != 0 {
		bS = z
		goto u
	}
	am = 0
	goto w
cT:
	bJ = x
	bK = x
	bL = l
	ma = q & -2
	em = l9
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = *(*int32)(unsafe.Add(a, uint32(bK)))
	mc = *(*int32)(unsafe.Add(a, uint32(bL)))
	md = mb - mc
	*(*int32)(unsafe.Add(a, uint32(bJ))) = md - em
	en = 4
	me = *(*int32)(unsafe.Add(a, uint32(bK+en)))
	mf = *(*int32)(unsafe.Add(a, uint32(bL+en)))
	mg = me - mf
	mh = base.B2i32(uint32(mb) < uint32(mc)) | base.B2i32(uint32(md) < uint32(em))
	*(*int32)(unsafe.Add(a, uint32(bJ+en))) = mg - mh
	eo = base.B2i32(uint32(me) < uint32(mf)) | base.B2i32(uint32(mg) < uint32(mh))
	ep = 8
	mi = bJ + ep
	mj = bL + ep
	mk = bK + ep
	ml = ma - 2
	if ml != 0 {
		bJ = mi
		bK = mk
		bL = mj
		ma = ml
		em = eo
		goto c0
	}
	if q&1 == 0 {
		ms = eo
		goto cV
	}
	mm = mi
	mn = mk
	mo = mj
	eq = eo
	goto cU
cW:
	mu = q
	goto cX
cZ:
	my = 3
	mz = 0 - al
	if mz < al {
		goto c1
	}
	mA = mz
c2:
	er = h<<(uint(my)%32) + f<<(uint(my)%32) + (el+mA)<<2 + d + 8
	bN = z
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rj = *(*int32)(unsafe.Add(a, uint32(er)))
	if rj != 0 {
		bS = bN
		goto u
	}
	mB = 1
	if mB < bN {
		er = er - 4
		bN = bN - mB
		goto c3
	}
	am = 0
	goto w
c1:
	mA = al
	goto c2
b1:
	bO = x
	bP = x
	bQ = l
	mD = q & -2
	mE = mC
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	rk = *(*int32)(unsafe.Add(a, uint32(bP)))
	es = mF + rk
	mG = mE + es
	*(*int32)(unsafe.Add(a, uint32(bO))) = mG
	et = 4
	mH = *(*int32)(unsafe.Add(a, uint32(bQ+et)))
	rl = *(*int32)(unsafe.Add(a, uint32(bP+et)))
	eu = mH + rl
	mI = eu + (base.B2i32(uint32(es) < uint32(mF)) | base.B2i32(uint32(mG) < uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bO+et))) = mI
	ev = base.B2i32(uint32(eu) < uint32(mH)) | base.B2i32(uint32(mI) < uint32(eu))
	ew = 8
	mJ = bO + ew
	mK = bQ + ew
	mL = bP + ew
	mM = mD - 2
	if mM != 0 {
		bO = mJ
		bP = mL
		bQ = mK
		mD = mM
		mE = ev
		goto c4
	}
	if q&1 == 0 {
		mT = ev
		goto b3
	}
	mN = mJ
	mO = mL
	mP = mK
	mQ = ev
	goto b2
b4:
	mV = q
	goto b5
b8:
	m1 = 0 - bV
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = m1
	bW = m1
	goto b9
cb:
	m.StepsLeft = b - 1
	rt = Fn15015(m, e, g, ar, k, bW)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	goto cc
cd:
	if am <= aC {
		goto c5
	}
	m.StepsLeft = b - 1
	rB = Fn15015(m, g, w, am, d, aC)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
c6:
	m5 = aC + am
	rD = *(*int32)(unsafe.Add(a, uint32(g+m5<<2-4)))
	u = m5 - base.B2i32(rD == 0)
	if u <= s {
		goto c7
	}
	no = 0
	if s == no {
		ab = no
		goto G
	}
	m.StepsLeft = b - 1
	rL = Fn14977(m, e, g, e, s)
	a = m.M
	b = m.StepsLeft
	if rL == 0 {
		goto c8
	}
	if u < s {
		goto c9
	}
	np = u
da:
	nq = s << 2
	eK = e + nq
	eL = s
	eM = g + nq
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL == np {
		nF = 1
		goto dc
	}
	rM = *(*int32)(unsafe.Add(a, uint32(eM)))
	nr = 1
	ns = rM + nr
	*(*int32)(unsafe.Add(a, uint32(eK))) = ns
	nt = 4
	nu = eL + nr
	if ns == 0 {
		eK = eK + nt
		eL = nu
		eM = eM + nt
		goto db
	}
	ab = nu
G:
	if base.B2i32(e == g)|base.B2i32(u <= ab) != 0 {
		goto H
	}
	eN = (u - ab) & 3
	if eN != 0 {
		goto dd
	}
	eQ = ab
de:
	if 4294967292 < uint32(ab-u) {
		goto H
	}
	nz = eQ << 2
	eR = e
	eS = g
	nA = u - eQ
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = eR + nz
	b1 = eS + nz
	rO = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = rO
	eT = 4
	rP = *(*int32)(unsafe.Add(a, uint32(b1+eT)))
	*(*int32)(unsafe.Add(a, uint32(b0+eT))) = rP
	nB = 8
	rQ = *(*int32)(unsafe.Add(a, uint32(b1+nB)))
	*(*int32)(unsafe.Add(a, uint32(b0+nB))) = rQ
	nC = 12
	rR = *(*int32)(unsafe.Add(a, uint32(b1+nC)))
	*(*int32)(unsafe.Add(a, uint32(b0+nC))) = rR
	nD = 16
	nE = nA - eT
	if nE != 0 {
		eR = eR + nD
		eS = eS + nD
		nA = nE
		goto df
	}
H:
	nF = 0
dc:
	eU = nF
	eV = u
dg:
	*(*int32)(unsafe.Add(a, uint32(e+eV<<2))) = eU
	eW = eV + base.B2i32(eU != 0)
	goto ce
c5:
	m.StepsLeft = b - 1
	rz = Fn15015(m, g, d, aC, w, am)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	goto c6
c7:
	m6 = 0
	if u == m6 {
		aa = m6
		goto I
	}
	m.StepsLeft = b - 1
	rE = Fn14977(m, e, e, g, u)
	a = m.M
	b = m.StepsLeft
	if rE == 0 {
		goto dh
	}
	if s < u {
		goto di
	}
	m7 = s
dj:
	m8 = e + u<<2
	eA = m8
	eB = u
	eC = m8
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == m7 {
		nn = 1
		goto dl
	}
	rF = *(*int32)(unsafe.Add(a, uint32(eC)))
	m9 = 1
	na = rF + m9
	*(*int32)(unsafe.Add(a, uint32(eA))) = na
	nb = 4
	nc = eB + m9
	if na == 0 {
		eA = eA + nb
		eB = nc
		eC = eC + nb
		goto dk
	}
	aa = nc
I:
	if base.B2i32(e == e)|base.B2i32(s <= aa) != 0 {
		goto J
	}
	eD = (s - aa) & 3
	if eD != 0 {
		goto dm
	}
	eG = aa
dn:
	if 4294967292 < uint32(aa-s) {
		goto J
	}
	nh = eG << 2
	eH = e
	eI = e
	ni = s - eG
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = eH + nh
	bZ = eI + nh
	rH = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = rH
	eJ = 4
	rI = *(*int32)(unsafe.Add(a, uint32(bZ+eJ)))
	*(*int32)(unsafe.Add(a, uint32(bY+eJ))) = rI
	nj = 8
	rJ = *(*int32)(unsafe.Add(a, uint32(bZ+nj)))
	*(*int32)(unsafe.Add(a, uint32(bY+nj))) = rJ
	nk = 12
	rK = *(*int32)(unsafe.Add(a, uint32(bZ+nk)))
	*(*int32)(unsafe.Add(a, uint32(bY+nk))) = rK
	nl = 16
	nm = ni - eJ
	if nm != 0 {
		eH = eH + nl
		eI = eI + nl
		ni = nm
		goto do
	}
J:
	nn = 0
dl:
	eU = nn
	eV = s
	goto dg
dh:
	aa = u
	goto I
di:
	m7 = u
	goto dj
dm:
	nd = e + aa<<2
	eE = nd
	ne = eD
	eF = nd
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rG = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = rG
	nf = 4
	ng = ne - 1
	if ng != 0 {
		eE = eE + nf
		ne = ng
		eF = eF + nf
		goto dp
	}
	eG = eD + aa
	goto dn
c8:
	ab = s
	goto G
c9:
	np = s
	goto da
dd:
	nv = ab << 2
	eO = g + nv
	nw = eN
	eP = e + nv
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rN = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = rN
	nx = 4
	ny = nw - 1
	if ny != 0 {
		eO = eO + nx
		nw = ny
		eP = eP + nx
		goto dq
	}
	eQ = eN + ab
	goto de
cf:
	nH = eW
	goto cg
ai:
	eX = nJ - an
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aE + t + 1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = e + aE<<2
	b2 = o + 28
	m.StepsLeft = b - 1
	Fn15043(m, b2, o+4, ao)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn14979(m, b2, o+16, b2)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15101(m, as, b2, cc)
	a = m.M
	b = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	goto al
am:
	rX = *(*int32)(unsafe.Add(a, uint32(y)))
	if rX < aE {
		goto dr
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b3 = r0
ds:
	if an != 0 {
		goto dt
	}
du:
	r8 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = r8
	goto an
dr:
	m.StepsLeft = b - 1
	rY = Fn14974(m, y, aE)
	a = m.M
	b = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	b3 = rY
	goto ds
dt:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = aE - 1
	if b4 == 0 {
		e3 = b3
		e4 = eY
		goto K
	}
	nL = an >> 31
	nM = b4 & 7
	if nM != 0 {
		goto dv
	}
	b5 = b3
	e1 = eY
	nX = b4
	nY = e
dw:
	if uint32(an^nL-nL-2) < 7 {
		e3 = b5
		e4 = e1
		goto K
	}
	b6 = 0
	nZ = e1
	n0 = nX
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = b6 + b5
	*(*int32)(unsafe.Add(a, uint32(ac))) = nZ
	n1 = 4
	ad = b6 + nY
	r1 = *(*int32)(unsafe.Add(a, uint32(ad+n1)))
	*(*int32)(unsafe.Add(a, uint32(ac+n1))) = r1
	e2 = 8
	r2 = *(*int32)(unsafe.Add(a, uint32(ad+e2)))
	*(*int32)(unsafe.Add(a, uint32(ac+e2))) = r2
	n2 = 12
	r3 = *(*int32)(unsafe.Add(a, uint32(ad+n2)))
	*(*int32)(unsafe.Add(a, uint32(ac+n2))) = r3
	n3 = 16
	r4 = *(*int32)(unsafe.Add(a, uint32(ad+n3)))
	*(*int32)(unsafe.Add(a, uint32(ac+n3))) = r4
	n4 = 20
	r5 = *(*int32)(unsafe.Add(a, uint32(ad+n4)))
	*(*int32)(unsafe.Add(a, uint32(ac+n4))) = r5
	n5 = 24
	r6 = *(*int32)(unsafe.Add(a, uint32(ad+n5)))
	*(*int32)(unsafe.Add(a, uint32(ac+n5))) = r6
	n6 = 28
	r7 = *(*int32)(unsafe.Add(a, uint32(ad+n6)))
	*(*int32)(unsafe.Add(a, uint32(ac+n6))) = r7
	n7 = 32
	n8 = b6 + n7
	n9 = *(*int32)(unsafe.Add(a, uint32(ad+n7)))
	oa = n0 - e2
	if oa != 0 {
		b6 = n8
		nZ = n9
		n0 = oa
		goto dx
	}
	e3 = n8 + b5
	e4 = n9
K:
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	goto du
dv:
	nN = nM
	eZ = b3
	nO = eY
	nP = b4
	nQ = e
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = nO
	nR = 1
	nS = nP - nR
	nT = 4
	nU = eZ + nT
	e0 = nQ + nT
	nV = *(*int32)(unsafe.Add(a, uint32(e0)))
	nW = nN - nR
	if nW != 0 {
		nN = nW
		eZ = nU
		nO = nV
		nP = nS
		nQ = e0
		goto dy
	}
	b5 = nU
	e1 = nV
	nX = nS
	nY = e0
	goto dw
ao:
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r9 < r {
		goto dz
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b7 = sc
dA:
	if r != 0 {
		goto dB
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto ap
dz:
	m.StepsLeft = b - 1
	sa = Fn14974(m, l0, r)
	a = m.M
	b = m.StepsLeft
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	b7 = sa
	goto dA
dB:
	e5 = *(*int32)(unsafe.Add(a, uint32(l)))
	b8 = r - 1
	if b8 == 0 {
		fa = b7
		fb = e5
		goto L
	}
	ob = b8 & 7
	if ob != 0 {
		goto dD
	}
	b9 = b7
	e8 = e5
	om = b8
	on = l
dE:
	if uint32(r-2) < 7 {
		fa = b9
		fb = e8
		goto L
	}
	ca = 0
	oo = e8
	op = om
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ca + b9
	*(*int32)(unsafe.Add(a, uint32(ae))) = oo
	oq = 4
	af = ca + on
	sd = *(*int32)(unsafe.Add(a, uint32(af+oq)))
	*(*int32)(unsafe.Add(a, uint32(ae+oq))) = sd
	e9 = 8
	se = *(*int32)(unsafe.Add(a, uint32(af+e9)))
	*(*int32)(unsafe.Add(a, uint32(ae+e9))) = se
	or = 12
	sf = *(*int32)(unsafe.Add(a, uint32(af+or)))
	*(*int32)(unsafe.Add(a, uint32(ae+or))) = sf
	os = 16
	sg = *(*int32)(unsafe.Add(a, uint32(af+os)))
	*(*int32)(unsafe.Add(a, uint32(ae+os))) = sg
	ot = 20
	sh = *(*int32)(unsafe.Add(a, uint32(af+ot)))
	*(*int32)(unsafe.Add(a, uint32(ae+ot))) = sh
	ou = 24
	si = *(*int32)(unsafe.Add(a, uint32(af+ou)))
	*(*int32)(unsafe.Add(a, uint32(ae+ou))) = si
	ov = 28
	sj = *(*int32)(unsafe.Add(a, uint32(af+ov)))
	*(*int32)(unsafe.Add(a, uint32(ae+ov))) = sj
	ow = 32
	ox = ca + ow
	oy = *(*int32)(unsafe.Add(a, uint32(af+ow)))
	oz = op - e9
	if oz != 0 {
		ca = ox
		oo = oy
		op = oz
		goto dF
	}
	fa = ox + b9
	fb = oy
L:
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	goto dC
dD:
	oc = ob
	e6 = b7
	od = e5
	oe = b8
	of = l
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = od
	og = 1
	oh = oe - og
	oi = 4
	oj = e6 + oi
	e7 = of + oi
	ok = *(*int32)(unsafe.Add(a, uint32(e7)))
	ol = oc - og
	if ol != 0 {
		oc = ol
		e6 = oj
		od = ok
		oe = oh
		of = e7
		goto dG
	}
	b9 = oj
	e8 = ok
	om = oh
	on = e7
	goto dE
}
func Fn16053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, tl, e, tm, tn, to, tp, tq, b5, jw, eZ, bc, jx, tr, ts, tt int32
	var jy, tu, e0, e1, tv, jz, tw, tx, ty, b6, jA, tz, jB, tA, tB, tC int32
	var tD, tE, b7, jC, e2, bd, jD, tF, tG, tH, jE, tI, e3, e4, tJ, jF int32
	var tK, tL, tM, b8, jG, tN, jH, tO, X, x, jI, tP, tQ, jJ, tR, jK int32
	var tS, aC, e5, k, be, b9, jL, tT, e6, e7, e8, jM, tU, p, tV, tW int32
	var tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, e9, jN int32
	var bf, jO, jP, aD, bg, jQ, aE, fa, ca, cb, jR, jS, ub, jT, jU, fb int32
	var cc, N, uc, bh, fc, jV, jW, ud, ue, jX, fd, uf, jY, jZ, bi, j0 int32
	var bj, bk, u, j1, j2, fe, ug, Y, cd, uh, ce, cf, ff, ui, uj, j3 int32
	var fg, j4, fh, cg, uk, fi, j5, ul, fj, j6, j7, um, un, uo, Z, fk int32
	var up, bl, fl, ch, uq, j8, j9, ur, ka, kb, kc, kd, us, ke, ut, an int32
	var kf, ci, uu, uv, cj, kg, ck, kh, aF, aG, bm, ki, cl, cm, cn, co int32
	var uw, bn, ux, bo, uy, bp, uz, fm, kj, kk, kl, cp, fn, fo, km, kn int32
	var fp, fq, bq, ko, kp, cq, uA, kq, fr, kr, ks, br, kt, ku, bs, aH int32
	var aI, kv, cr, cs, ct, cu, uB, bt, uC, bu, uD, bv, uE, fs, kw, kx int32
	var ky, cv, ft, kz, fu, kA, bw, fv, fw, kB, kC, cw, uF, kD, fx, kE int32
	var kF, cx, fy, fz, uG, kG, j, kH, i, uH, bx, kI, cy, kJ, aJ, kK int32
	var by, aK, cz, cA, cB, cC, uI, bz, uJ, bA, uK, bB, uL, fA, kL, kM int32
	var kN, cD, fB, fC, kO, kP, fD, kQ, bC, fE, kR, cE, uM, kS, fF, kT int32
	var kU, fG, uN, cF, kV, uO, kW, kX, kY, cG, aa, cH, uP, fH, bD, uQ int32
	var kZ, k0, fI, bE, fJ, cI, k1, uR, fK, fL, k2, k3, uS, fM, k4, uT int32
	var k5, k6, k7, uU, cJ, k8, k9, fN, cK, fO, fP, la, uV, uW, lb, lc int32
	var ld, fQ, le, lf, cL, uX, lg, uY, lh, uZ, li, u0, fR, lj, lk, fS int32
	var ll, lm, ao, fT, ln, lo, lp, h, lq, lr, cM, ls, O, lt, cN, lu int32
	var u1, fU, u2, fV, lv, fW, lw, fX, bF, fY, cO, lx, u3, fZ, f0, ly int32
	var lz, u4, f1, lA, u5, lB, lC, lD, u6, cP, lE, lF, f2, cQ, f3, f4 int32
	var lG, u7, u8, lH, lI, lJ, f5, lK, lL, cR, cS, ab, aL, P, cT, n int32
	var f6, f7, u9, lM, f8, l, lN, lO, ac, lP, lQ, lR, lS, f9, lT, lU int32
	var va, cU, lV, ga, gb, lW, lX, cV, vb, gc, lY, gd, lZ, l4, l5, l6 int32
	var cW, vc, l7, ge, vd, cX, cY, l8, l9, ma, gf, cZ, mb, ve, c0, vf int32
	var vg, mc, vh, md, me, mf, mg, mh, mi, gg, mj, vi, gh, mk, ml, vj int32
	var c1, mm, gi, gj, gk, gl, mn, vk, vl, mo, mp, mq, gm, mr, ms, mt int32
	var mu, vm, vn, mv, gn, vo, mw, c2, gp, gq, gr, mx, vp, vq, my, mz int32
	var mA, ad, c3, mB, gs, gt, mC, vr, mD, mE, c4, gu, mF, aM, mG, aN int32
	var mH, vs, c5, vt, mI, vu, mJ, vv, mK, mL, mM, c6, mN, mO, c7, mP int32
	var gv, bG, gw, c8, mQ, vw, gx, gy, mR, mS, vx, gz, mT, vy, mU, mV int32
	var mW, vz, c9, mX, mY, gA, da, gB, gC, mZ, vA, vB, m0, m1, m2, gD int32
	var m3, m4, db, m5, gE, vC, aO, m6, m7, aP, gF, gG, m8, aQ, aR, vD int32
	var gH, gI, vE, m9, gJ, na, gK, gL, nb, gM, gN, gO, vF, nc, ap, nd int32
	var ne, gP, nf, ng, nh, gQ, ni, nj, nk, dc, aS, nl, nm, gR, nn, no int32
	var dd, np, nq, de, nr, gS, bH, gT, df, ns, vG, gU, gV, nt, nu, vH int32
	var gW, nv, vI, nw, nx, ny, vJ, dg, nz, nA, gX, dh, gY, gZ, nB, vK int32
	var vL, nC, nD, nE, g0, nF, nG, di, aT, nH, f, C, D, q, g1, d int32
	var E, nI, ae, v, g2, F, g3, vM, vN, vO, vP, nJ, nK, vQ, nL, nM int32
	var bI, vR, nN, vS, aU, bJ, g4, dj, bK, vT, vU, nO, g5, nP, nQ, g6 int32
	var nR, nS, nT, g7, dk, g8, dl, nU, nV, vV, dm, g9, nW, nX, vW, ha int32
	var nY, vX, nZ, n0, n1, vY, dn, n2, n3, hb, do, hc, hd, n4, vZ, v0 int32
	var n5, n6, n7, he, n8, n9, dp, hf, v1, bL, bM, v2, oa, v3, aV, aq int32
	var bN, aW, bO, dq, ob, oc, hg, od, dr, oe, of, og, oh, ds, oi, oj int32
	var ok, v4, ol, om, v5, dt, on, du, v6, hh, v7, v8, hi, v9, wa, hj int32
	var oo, hk, op, hl, aX, hm, dv, wb, wc, wd, we, wf, wg, wh, wi, oq int32
	var or, os, ot, ou, ov, wj, wk, bP, aY, aZ, ow, ox, bQ, oy, oz, r int32
	var G, hn, wl, oA, wm, oB, oC, oD, y, af, bR, wn, oE, ho, wo, hp int32
	var Q, hq, ar, dw, dx, wp, hr, dy, wq, oF, as, hs, ht, oG, dz, hu int32
	var hv, oH, oI, g, a0, at, hw, hx, wr, oJ, oK, oL, oM, oN, ws, wt int32
	var dA, dB, wu, ag, dC, oO, dD, wv, hy, ww, wx, hz, oP, wy, wz, dE int32
	var oQ, hA, hB, a1, hC, wA, dF, wB, wC, wD, wE, wF, wG, wH, oR, hD int32
	var oS, wI, ah, oT, H, oU, hE, R, oV, oW, hF, oX, oY, dG, oZ, dH int32
	var o0, o1, hG, o2, o3, o4, o5, o6, wJ, o7, a2, wK, hH, o8, o9, wL int32
	var hI, pa, wM, dI, pb, hJ, dJ, hK, hL, pc, wN, wO, pd, pe, pf, hM int32
	var pg, ph, dK, wP, pi, hN, hO, au, hP, dL, pj, wQ, wR, pk, dM, pl int32
	var wS, wT, pm, pn, po, pp, pq, pr, bS, ai, dN, ps, dO, wU, pt, hQ int32
	var dP, hR, a3, pu, a4, pv, wV, pw, wW, dQ, wX, px, wY, py, pz, pA int32
	var hS, a5, dR, pB, pC, dS, pD, pE, hT, dT, hU, dU, pF, pG, wZ, dV int32
	var hV, pH, pI, w0, hW, pJ, w1, pK, pL, pM, w2, dW, pN, pO, hX, dX int32
	var hY, hZ, pP, w3, w4, pQ, pR, pS, h0, pT, pU, dY, h1, pV, pW, dZ int32
	var pX, pY, h2, d0, h3, d1, pZ, p0, w5, d2, h4, p1, p2, w6, h5, p3 int32
	var w7, p4, p5, p6, w8, d3, p7, p8, h6, d4, h7, h8, p9, w9, xa, qa int32
	var qb, qc, h9, qd, qe, d5, qf, qg, qh, ia, xb, qi, av, ib, qj, ic int32
	var id, qk, xc, xd, ql, qm, qn, qo, qp, ie, ig, qq, xe, xf, qr, qs int32
	var qt, ih, ii, d6, aw, d7, ij, ik, qu, xg, qv, d8, il, a6, qw, a7 int32
	var qx, xh, d9, xi, qy, xj, xk, qz, qA, a8, ea, qB, qC, eb, qD, qE int32
	var im, ec, in, ed, qF, qG, xl, ee, io, qH, qI, xm, ip, qJ, xn, qK int32
	var qL, qM, xo, ef, qN, qO, iq, eg, ir, is, qP, xp, xq, qQ, qR, qS int32
	var it, qT, qU, eh, iu, qV, qW, ei, qX, qY, iv, ej, iw, ek, qZ, q0 int32
	var xr, el, ix, q1, q2, xs, iy, q3, xt, q4, q5, q6, xu, em, q7, q8 int32
	var iz, en, iA, iB, q9, xv, xw, ra, rb, rc, iC, rd, re, eo, aj, ax int32
	var iD, iE, rf, iF, rg, rh, ri, rj, rk, rl, rm, rn, iG, ro, rp, rq int32
	var rr, rs, ep, eq, rt, xx, ru, xy, xz, xA, er, z, A, S, bT, iH int32
	var es, ak, xB, xC, xD, xE, xF, xG, rv, xH, xI, rw, xJ, et, iI, xK int32
	var eu, rx, ev, xL, iJ, xM, xN, iK, ry, xO, xP, ew, rz, iL, iM, ex int32
	var ey, xQ, ez, xR, rA, xS, xT, rB, xU, xV, rC, xW, xX, rD, iN, rE int32
	var rF, bU, iO, iP, rG, xY, xZ, rH, rI, rJ, rK, iQ, x0, iR, iS, T int32
	var iT, bV, iU, iV, iW, rL, x1, x2, rM, rN, rO, rP, eA, rQ, eB, rR int32
	var rS, rT, rU, iX, rV, rW, eC, rX, rY, iY, eD, iZ, eE, rZ, r0, x3 int32
	var eF, i0, r1, r2, x4, i1, r3, x5, r4, r5, r6, x6, eG, r7, r8, i2 int32
	var eH, i3, i4, r9, x7, x8, sa, sb, sc, i5, sd, se, eI, x9, sf, i6 int32
	var i7, i8, sg, sh, bW, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, ya int32
	var c, ay, B, al, U, t, az, aA, V, yb, yc, si, sj, yd, i9, ye int32
	var sk, bX, sl, ja, eT, yf, eU, sm, jb, yg, yh, sn, so, yi, yj, sp int32
	var jc, sq, jd, sr, eV, je, ss, st, yk, yl, ym, jf, su, yn, sv, bY int32
	var bZ, sw, jg, sx, yo, yp, yq, sy, sz, yr, ys, yt, eW, jh, sA, ji int32
	var yu, jj, sB, sC, yv, sD, yw, yx, b0, am, jk, o, yy, sE, sF, yz int32
	var yA, w, jl, yB, yC, yD, yE, aB, sG, sH, sI, a9, ba, sJ, yF, yG int32
	var sK, yH, yI, jm, sL, sM, sN, sO, jn, jo, yJ, sP, sQ, yK, bb, jp int32
	var b1, b2, sR, sS, jq, jr, yL, sT, sU, sV, sW, sX, sY, sZ, I, J int32
	var yM, s0, yN, eX, yO, s1, yP, s2, yQ, yR, yS, yT, s3, s4, s5, js int32
	var s6, jt, yU, s7, s8, s9, ta, tb, tc, td, K, te, L, yV, tf, yW int32
	var eY, yX, yY, yZ, y0, y1, y2, tg, th, y3, y4, W, ti, tj, tk, y5 int32
	var y6, b3, b4 int32
	var ju, jv int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ug, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uI, uJ, uK, uL, uM
	_, _, _, _, _ = uO, uY, uZ, u0, wm
	s = 0
	tl = m.G0
	e = tl - 7360
	m.G0 = e
	tm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s < tm {
		b3 = s
		b4 = e
		goto i
	}
	if base.B2i32(uint32(l2) < 3)&base.B2i32(uint32(l1) <= 1) == 0 {
		goto aI
	}
	switch l2 {
	case 0:
		goto aJ
	default:
	case 2:
		goto aK
	}
j:
	if l1 != 0 {
		goto aL
	}
	X = 65536
aM:
	x = int32(uint32(X) >> 4)
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if jI <= 1114111 {
		goto aN
	}
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[178]))))
	if tQ == 0 {
		goto aO
	}
	tR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(l0)))
	tS = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[179])))
	aC = jK
	e5 = tR + tS<<2 + 60
y:
	k = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	be = l0 + 44
	b9 = jI >> 4
	if b9 <= 0 {
		aD = k
		bg = s
		goto z
	}
	jL = 4
	tT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e6 = b9<<2 + aC - jL
	e7 = b9
	e8 = b9<<(uint(jL)%32) + 511
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = *(*int32)(unsafe.Add(a, uint32(e6)))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(e7+(l0+51)))))
	if tU != 0 {
		goto aQ
	}
	if jM != k {
		goto b
	}
aR:
	e9 = 1
	jN = e7 - e9
	if uint32(e9) < uint32(jN+e9) {
		e6 = e6 - 4
		e7 = jN
		e8 = e8 - 16
		goto aP
	}
	aD = k
	bg = s
z:
	jQ = int32(uint32(bg) >> 4)
	if uint32(jQ) < uint32(x) {
		goto aS
	}
	jT = aC
aT:
	jU = jT
	fb = bg
	cc = X
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cc
	N = l0 + 52
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = 0
	fc = e + 416
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cc) <= uint32(bh) {
		fd = be
		goto A
	}
	jV = int32(uint32(bh) >> 4)
	jW = jU + jV<<2
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(jV+N))))
	if ud == 0 {
		fd = jW
		goto A
	}
	ue = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = 2
	fd = uc + ue<<(uint(jX)%32) + bh&15<<(uint(jX)%32)
A:
	uf = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = uf
	jY = bh + 1
	if jY != 128 {
		bh = jY
		fc = fc + 4
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = -4294967296
	jZ = 4
	bi = e + 288
	j0 = e + 300
	bj = e + 32
	bk = e + 160
	u = 0
	j1 = 64
	j2 = jZ
	fe = 148
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ug = base.B2i32(u == x)
	if u == x {
		goto aX
	}
	Y = j2
aY:
	if u == x {
		goto aZ
	}
	cd = j1
a0:
	uh = *(*int32)(unsafe.Add(a, uint32(l0)))
	ce = uh + u<<2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ff = u + N
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(ff))))
	if ui == 1 {
		goto a1
	}
	if uint32(Y) < 2 {
		Z = cf
		goto o
	}
	fj = ce + 4
	j6 = u
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = j6 + 1
	if uint32(u+Y) <= uint32(j7) {
		Z = cf
		goto o
	}
	um = *(*int32)(unsafe.Add(a, uint32(fj)))
	if um == cf {
		fj = fj + 4
		j6 = j7
		goto a2
	}
	m.StepsLeft = b - 1
	un = Fn16052(m, l0, u)
	a = m.M
	b = m.StepsLeft
	uo = m.ExcPending
	if uo != 0 {
		goto a
	}
	if 0 <= un {
		goto k
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	W = l0
	ti = e
a3:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(W)+20)) = -4294967296
	tj = 0
	*(*int32)(unsafe.Add(a, uint32(W)+40)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(W)+28))
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = tk
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = tk
	y5 = *(*int32)(unsafe.Add(a, uint32(W)+48))
	m.StepsLeft = b - 1
	Fn15495(m, y5)
	a = m.M
	b = m.StepsLeft
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+48)) = 0
	b3 = tj
	b4 = ti
i:
	m.G0 = b4 + 7360
	m.StepsLeft = b
	return b3
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	b3 = s
	b4 = e
	goto i
aK:
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = tB
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = tC
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b7 = tE >> 4
	if b7 <= 0 {
		goto p
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b7 != 1 {
		goto a4
	}
	e4 = s
a5:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+52+e4))))
	if tJ != 0 {
		goto p
	}
	jF = jC + e4<<2
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(jF))))
	*(*int32)(unsafe.Add(a, uint32(jF))) = tK
p:
	tL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if tL <= 0 {
		goto j
	}
	tM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b8 = tM
	jG = 0
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	*(*int32)(unsafe.Add(a, uint32(b8))) = tN
	jH = jG + 1
	tO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jH < tO {
		b8 = b8 + 4
		jG = jH
		goto a6
	}
	goto j
aJ:
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = tn
	to = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+36)))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = to
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+44)))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = tp
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b5 = tq >> 4
	if b5 <= 0 {
		goto q
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b5 != 1 {
		goto a7
	}
	e1 = s
a8:
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+52+e1))))
	if tv != 0 {
		goto q
	}
	jz = jw + e1<<2
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(jz))))
	*(*int32)(unsafe.Add(a, uint32(jz))) = tw
q:
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if tx <= 0 {
		goto j
	}
	ty = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b6 = ty
	jA = 0
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	*(*int32)(unsafe.Add(a, uint32(b6))) = tz
	jB = jA + 1
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if jB < tA {
		b6 = b6 + 4
		jA = jB
		goto a9
	}
	goto j
a7:
	eZ = s
	bc = jw
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = l0 + eZ
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(jx+52))))
	if tr == 0 {
		goto bb
	}
bc:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(jx+53))))
	if tt == 0 {
		goto bd
	}
be:
	e0 = eZ + 2
	if b5&2147483646 != e0 {
		eZ = e0
		bc = bc + 8
		goto ba
	}
	if b5&1 == 0 {
		goto q
	}
	e1 = e0
	goto a8
bb:
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ts
	goto bc
bd:
	jy = bc + 4
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(jy))))
	*(*int32)(unsafe.Add(a, uint32(jy))) = tu
	goto be
a4:
	e2 = s
	bd = jC
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = l0 + e2
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(jD+52))))
	if tF == 0 {
		goto bg
	}
bh:
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(jD+53))))
	if tH == 0 {
		goto bi
	}
bj:
	e3 = e2 + 2
	if b7&2147483646 != e3 {
		e2 = e3
		bd = bd + 8
		goto bf
	}
	if b7&1 == 0 {
		goto p
	}
	e4 = e3
	goto a5
bg:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*int32)(unsafe.Add(a, uint32(bd))) = tG
	goto bh
bi:
	jE = bd + 4
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	*(*int32)(unsafe.Add(a, uint32(jE))) = tI
	goto bj
aL:
	X = 4096
	goto aM
aN:
	tP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = tP
	e5 = l0 + 44
	goto y
aO:
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = jJ
	e5 = jJ + 278524
	goto y
bk:
	bf = e8 & 2147483136
	if bf == 1114112 {
		goto bl
	}
	jP = k
bm:
	if uint32(bf) < uint32(X) {
		aD = jP
		bg = bf
		goto z
	}
	jU = aC
	fb = bf
	cc = bf
	goto aU
b:
	goto bk
aQ:
	p = tT + jM<<2
	tV = *(*int32)(unsafe.Add(a, uint32(p)))
	if tV != k {
		goto b
	}
	tW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if tW != k {
		goto b
	}
	tX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if tX != k {
		goto b
	}
	tY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if tY != k {
		goto b
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if tZ != k {
		goto b
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if t0 != k {
		goto b
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if t1 != k {
		goto b
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if t2 != k {
		goto b
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if t3 != k {
		goto b
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if t4 != k {
		goto b
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if t5 != k {
		goto b
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if t6 != k {
		goto b
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if t7 != k {
		goto b
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if t8 != k {
		goto b
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if t9 != k {
		goto b
	}
	ua = *(*int32)(unsafe.Add(a, uint32(p)+60))
	if ua == k {
		goto aR
	}
	goto b
bl:
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = jO
	jP = jO
	goto bm
aS:
	aE = aC + int32(uint32(bg)>>2)
	fa = jQ
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = l0 + fa
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(ca+52))) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	*(*uint8)(unsafe.Add(a, uint32(ca+53))) = uint8(cb)
	jR = 4
	*(*int32)(unsafe.Add(a, uint32(aE+jR))) = aD
	*(*uint8)(unsafe.Add(a, uint32(ca+54))) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(aE+8))) = aD
	*(*uint8)(unsafe.Add(a, uint32(ca+55))) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(aE+12))) = aD
	jS = fa + jR
	if x != jS {
		aE = aE + 16
		fa = jS
		goto bn
	}
	ub = *(*int32)(unsafe.Add(a, uint32(l0)))
	jT = ub
	goto aT
bo:
	if j < 0 {
		goto B
	}
	m.StepsLeft = b - 1
	i = Fn15493(m, j<<2)
	a = m.M
	b = m.StepsLeft
	uH = m.ExcPending
	if uH != 0 {
		goto a
	}
	if i == 0 {
		goto B
	}
	base.MemoryCopy(m, i, e+416, int32(512))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bx != 0 {
		goto bp
	}
	cF = -1
bq:
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(kV)+16)) = 64
	*(*int32)(unsafe.Add(a, uint32(kV))) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	if uint32(j) < 4159 {
		goto br
	}
	if uint32(j) < 32831 {
		goto bs
	}
	uO = base.B2i32(uint32(j) < 131135)
	if uint32(j) < 131135 {
		goto bt
	}
	kW = 1500007
bu:
	if uint32(j) < 131135 {
		goto bv
	}
	kX = 2097151
bw:
	if uint32(j) < 131135 {
		goto bx
	}
	kY = 21
by:
	cG = kX
	aa = kW
	cH = kY
C:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cH
	m.StepsLeft = b - 1
	Fn15495(m, 0)
	a = m.M
	b = m.StepsLeft
	uP = m.ExcPending
	if uP != 0 {
		goto a
	}
	fH = aa << 2
	m.StepsLeft = b - 1
	bD = Fn15493(m, fH)
	a = m.M
	b = m.StepsLeft
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD == 0 {
		rl = l0
		rm = l1
		rn = l2
		iG = l3
		ro = e
		rp = X
		rq = be
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	if fH != 0 {
		goto bz
	}
bA:
	kZ = 64
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = kZ
	k0 = 128
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = 0
	fJ = i + 4
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k1 = i + bE<<2
	uR = *(*int32)(unsafe.Add(a, uint32(k1)))
	fK = bE + 1
	fL = fJ
	k2 = uR
	k3 = fK
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uS = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = uS + k2*37
	k4 = k3 + 1
	if k4 < cI+bE {
		fL = fL + 4
		k2 = fM
		k3 = k4
		goto bC
	}
	uT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k5 = fM << (uint(uT) % 32)
	k6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k7 = 1
	uU = base.I32_rem_u_s(fM, k6-k7)
	cJ = uU + k7
	k8 = *(*int32)(unsafe.Add(a, uint32(fI+cJ<<2)))
	if k8 == 0 {
		goto bD
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fN = k8
	cK = cJ
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fN&(k9^-1) != k5 {
		goto E
	}
	if 0 < cI {
		goto bF
	}
	if cI == 0 {
		cL = cK
		goto F
	}
E:
	fQ = base.I32_rem_s(cJ+cK, k6)
	le = *(*int32)(unsafe.Add(a, uint32(fI+fQ<<2)))
	if le != 0 {
		fN = le
		cK = fQ
		goto bE
	}
	lf = fQ
bG:
	cL = lf ^ -1
F:
	if cL < 0 {
		goto bH
	}
bI:
	if bE < 64 {
		bE = fK
		fJ = fJ + 4
		goto bB
	}
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	lg = uX >> 4
	if lg < 9 {
		goto bJ
	}
	uY = base.B2i32(uint32(j) < 4111)
	if uint32(j) < 4111 {
		goto bK
	}
	lh = 32767
bL:
	uZ = base.B2i32(uint32(j) < 131087)
	if uint32(j) < 131087 {
		goto bM
	}
	li = 2097151
bN:
	u0 = base.B2i32(uint32(j) < 32783)
	if uint32(j) < 32783 {
		goto bO
	}
	fR = li
bP:
	if uint32(j) < 4111 {
		goto bQ
	}
	lj = 15
bR:
	if uint32(j) < 131087 {
		goto bS
	}
	lk = 21
bT:
	if uint32(j) < 32783 {
		goto bU
	}
	fS = lk
bV:
	if uint32(j) < 4111 {
		goto bW
	}
	ll = 50021
bX:
	if uint32(j) < 131087 {
		goto bY
	}
	lm = 1500007
bZ:
	if uint32(j) < 32783 {
		goto b0
	}
	ao = lm
b1:
	fT = ao << 2
	ln = 4
	lo = 8
	lp = cH
	h = k0
	lq = cG
	lr = aa
	cM = bD
	ls = 0
	O = lo
	lt = kZ
	cN = aa
	lu = ln
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == x {
		goto b3
	}
	cS = lp
	ab = lq
	aL = lr
	P = cM
	cT = ls
	n = lt
	f6 = cN
	f7 = lu
b4:
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	switch u9 {
	case 0:
		goto b5
	case 1:
		goto b6
	default:
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l0)))
	mt = 2
	mu = ms + O<<(uint(mt)%32)
	vm = *(*int32)(unsafe.Add(a, uint32(mu)))
	vn = *(*int32)(unsafe.Add(a, uint32(ms+vm<<(uint(mt)%32))))
	*(*int32)(unsafe.Add(a, uint32(mu))) = vn
	aT = h
l:
	nH = O + f7
	if nH < lg {
		lp = cS
		h = aT
		lq = ab
		lr = aL
		cM = P
		ls = cT
		O = nH
		lt = n
		cN = f6
		lu = f7
		goto b2
	}
	f = l0
	C = l1
	D = l2
	q = l3
	g1 = aT
	d = e
	E = P
	nI = f6
	ae = fb
	v = X
	g2 = s
	F = be
b7:
	g3 = 0
	vM = *(*int32)(unsafe.Add(a, uint32(q)))
	if g3 < vM {
		c = f
		ay = C
		B = D
		al = q
		U = d
		t = g3
		az = E
		aA = v
		V = F
		goto d
	}
	vN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	Fn15495(m, vN)
	a = m.M
	b = m.StepsLeft
	vO = m.ExcPending
	if vO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = g1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	if 262160 <= uint32(g1) {
		goto b8
	}
	if cF < 0 {
		goto b9
	}
	vP = *(*int32)(unsafe.Add(a, uint32(f)))
	nJ = 2
	nK = *(*int32)(unsafe.Add(a, uint32(vP+cF<<(uint(nJ)%32))))
	vQ = *(*int32)(unsafe.Add(a, uint32(i+nK<<(uint(nJ)%32))))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = vQ
	nL = nK
ca:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = nL
	nM = 6
	bI = int32(uint32(v) >> (uint(nM) % 32))
	vR = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if vR>>(uint(nM)%32) <= bI {
		goto cb
	}
	nN = 1
	vS = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = vS
	bJ = -1
	g4 = d + 5312
	dj = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*uint16)(unsafe.Add(a, uint32(g4))) = uint16(bK)
	vT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bK != vT {
		g5 = -1
		goto G
	}
	if bJ < 0 {
		g5 = dj
		goto G
	}
	vU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	nO = 0
	if base.B2i32(bJ+31 != dj)|base.B2i32(nO <= vU) == nO {
		goto cd
	}
ce:
	g5 = bJ
G:
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = bK + 48
	*(*int32)(unsafe.Add(a, uint32(aU+8))) = bK + 32
	nP = 16
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = bK + nP
	nQ = dj + 1
	if int32(uint32(x-nN)>>2)+nN != nQ {
		aU = aU + nP
		bJ = g5
		g4 = g4 + 2
		dj = nQ
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4095
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 51539613559
	g6 = 0
	base.MemoryFill(m, E, g6, int32(24028))
	nR = 32
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = nR
	nS = d + 5312
	nT = bI - nR
	if g6 <= nT {
		goto cf
	}
cg:
	hf = 0
	v1 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bL = v1 >> 4
	bM = x & 4096
	v2 = base.B2i32(bL <= bM)
	if v2 == hf {
		goto ch
	}
	ox = hf
	bQ = s
ci:
	oy = 5
	oz = (bL - bM) >> (uint(oy) % 32)
	r = (oz+31)>>(uint(oy)%32) + bI
	G = r + oz + ox
	m.StepsLeft = b - 1
	hn = Fn15493(m, G<<1+2)
	a = m.M
	b = m.StepsLeft
	wl = m.ExcPending
	if wl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = hn
	if hn == 0 {
		goto cj
	}
	oA = int32(uint32(v) >> 5)
	if oA != 0 {
		goto ck
	}
cl:
	if G < 4126 {
		goto cm
	}
	if uint32(G) < 32798 {
		goto cn
	}
	wm = base.B2i32(uint32(G) < 131102)
	if uint32(G) < 131102 {
		goto co
	}
	oB = 1500007
cp:
	if uint32(G) < 131102 {
		goto cq
	}
	oC = 2097151
cr:
	if uint32(G) < 131102 {
		goto cs
	}
	oD = 21
ct:
	y = oB
	af = oC
	bR = oD
H:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bR
	if uint32(y) <= uint32(nI) {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn15495(m, E)
	a = m.M
	b = m.StepsLeft
	wn = m.ExcPending
	if wn != 0 {
		goto a
	}
	oE = y << 2
	m.StepsLeft = b - 1
	ho = Fn15493(m, oE)
	a = m.M
	b = m.StepsLeft
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ho
	if ho == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	hp = oE
	Q = ho
cw:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	if hp != 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 32
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[180]))) = ju
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[181]))) = ju
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[182]))) = ju
	hq = 0
	if bQ&1 != 0 {
		goto cz
	}
	as = hq
	hs = hq
	ht = s
	oG = hq
	dz = s
cA:
	hu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bL <= bM {
		goto cB
	}
	hv = 1
	oH = -1
	oI = hu
	g = r
	a0 = int32(uint32(v)>>2) & 16384
	at = bM
	hw = hu
	hx = g2
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wr = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if wr < 65536 {
		goto cD
	}
	oJ = 3
cE:
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(at+N))))
	oL = 0
	oM = base.B2i32(oK == oL) & base.B2i32(hw < oL)
	if oM != 0 {
		goto cF
	}
	oN = oK
cG:
	switch oN {
	case 0:
		aj = oI
		ax = g
		goto e
	case 1:
		goto cH
	case 2:
		goto cI
	default:
	}
	wI = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+48))
	oT = g << 1
	H = wI + a0
	oU = at
	hE = oT
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = hE + ah
	oV = 2
	oW = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*uint16)(unsafe.Add(a, uint32(R+oV))) = uint16(oW)
	hF = 4
	oX = *(*int32)(unsafe.Add(a, uint32(H+hF)))
	*(*uint16)(unsafe.Add(a, uint32(R+hF))) = uint16(oX)
	oY = 6
	dG = 8
	oZ = *(*int32)(unsafe.Add(a, uint32(H+dG)))
	*(*uint16)(unsafe.Add(a, uint32(R+oY))) = uint16(oZ)
	dH = 12
	o0 = *(*int32)(unsafe.Add(a, uint32(H+dH)))
	*(*uint16)(unsafe.Add(a, uint32(R+dG))) = uint16(o0)
	o1 = 10
	hG = 16
	o2 = *(*int32)(unsafe.Add(a, uint32(H+hG)))
	*(*uint16)(unsafe.Add(a, uint32(R+o1))) = uint16(o2)
	o3 = *(*int32)(unsafe.Add(a, uint32(H+20)))
	*(*uint16)(unsafe.Add(a, uint32(R+dH))) = uint16(o3)
	o4 = 14
	o5 = *(*int32)(unsafe.Add(a, uint32(H+24)))
	*(*uint16)(unsafe.Add(a, uint32(R+o4))) = uint16(o5)
	o6 = *(*int32)(unsafe.Add(a, uint32(H+28)))
	*(*uint16)(unsafe.Add(a, uint32(R+hG))) = uint16(o6)
	wJ = int32(uint32(o6)>>(uint(hG)%32))&3 | (int32(uint32(o5)>>(uint(o4)%32))&dH | (int32(uint32(o3)>>(uint(dH)%32))&48 | (int32(uint32(o2)>>(uint(o1)%32))&192 | (int32(uint32(o0)>>(uint(dG)%32))&768 | (int32(uint32(oZ)>>(uint(oY)%32))&3072 | (int32(uint32(oX)>>(uint(hF)%32))&12288 | int32(uint32(oW)>>(uint(oV)%32))&49152))))))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(wJ)
	o7 = oU + dG
	if uint32(o7) < uint32(at+32) {
		H = H + 32
		oU = o7
		hE = hE + 18
		goto cJ
	}
	a2 = ah + oT
	wK = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	hH = a2 + 2
	o8 = wK
	o9 = g + 1
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wL = int32(*(*uint16)(unsafe.Add(a, uint32(hH))))
	hI = wL + o8*37
	pa = o9 + 1
	if pa < g+hs {
		hH = hH + 2
		o8 = hI
		o9 = pa
		goto cK
	}
	wM = base.I32_rem_u_s(hI, ht-hv)
	dI = wM + 1
	pb = *(*int32)(unsafe.Add(a, uint32(as+dI<<2)))
	if pb == 0 {
		goto cL
	}
	hJ = pb
	dJ = dI
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hJ&(dz^oH) != hI<<(uint(oG)%32) {
		goto I
	}
	if bQ&1 == 0 {
		dK = dJ
		goto J
	}
	hK = ah + hJ&dz<<1 - 2
	hL = a2
	pc = hs + hv
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wN = int32(*(*uint16)(unsafe.Add(a, uint32(hK))))
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(hL))))
	if wN != wO {
		goto I
	}
	pd = 2
	pe = 1
	pf = pc - pe
	if pe < pf {
		hK = hK + pd
		hL = hL + pd
		pc = pf
		goto cN
	}
	dK = dJ
J:
	if dK < 0 {
		goto K
	}
	wP = *(*int32)(unsafe.Add(a, uint32(as+dK<<2)))
	pi = wP & dz
	if pi == 0 {
		goto K
	}
	qf = g
	qg = pi - 1
cO:
	aj = qg | 32768
	ax = qf
e:
	if oM != 0 {
		goto cP
	}
	iD = hw
cQ:
	iE = 0
	rf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if base.B2i32(iD < iE)|base.B2i32(iE <= rf) == iE {
		goto cR
	}
	iF = rf
cS:
	rg = 1
	*(*uint16)(unsafe.Add(a, uint32(d+928+hx<<(uint(rg)%32)))) = uint16(aj)
	rh = hx + rg
	ri = at + 32
	if ri < bL {
		oI = iF
		g = ax
		a0 = a0 + 128
		at = ri
		hw = iD
		hx = rh
		goto cC
	}
	rs = iF
	ep = ax
	eq = rh
cT:
	if rs < 0 {
		goto cU
	}
cV:
	if ep <= 32798 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 8
	bW = f
	eJ = C
	eK = D
	eL = q
	eM = d
	eN = 0
	eO = Q
	eP = as
	eQ = ae
	eR = v
	eS = F
r:
	m.StepsLeft = b - 1
	Fn15495(m, eP)
	a = m.M
	b = m.StepsLeft
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+40)) = eQ
	c = bW
	ay = eJ
	B = eK
	al = eL
	U = eM
	t = eN
	az = eO
	aA = eR
	V = eS
d:
	m.StepsLeft = b - 1
	Fn15495(m, az)
	a = m.M
	b = m.StepsLeft
	yb = m.ExcPending
	if yb != 0 {
		goto a
	}
	yc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 0 < yc {
		W = c
		ti = U
		goto a3
	}
	si = 1
	sj = 0
	if base.B2i32(t&si == sj)|base.B2i32(B != si) == sj {
		goto cX
	}
	bX = t << 1
	if B == 0 {
		goto cY
	}
	if B != 1 {
		goto cZ
	}
	jc = bX
	sq = t
c0:
	jd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	je = sr + eV<<2
	ss = *(*int32)(unsafe.Add(a, uint32(je-4)))
	st = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ss == st {
		goto c1
	}
c2:
	if ss != jd {
		goto c3
	}
	jf = eV
	su = st
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jf + 1
	*(*int32)(unsafe.Add(a, uint32(sr+jf<<2))) = su
	yn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sv = yn
c5:
	b0 = jc
	am = sq
	jk = sv<<2 + jc
L:
	m.StepsLeft = b - 1
	o = Fn15493(m, jk+40)
	a = m.M
	b = m.StepsLeft
	yy = m.ExcPending
	if yy != 0 {
		goto a
	}
	if o == 0 {
		goto c6
	}
	jv = 0
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = jv
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = jv
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = jv
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = am
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	*(*uint8)(unsafe.Add(a, uint32(o)+23)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(o)+22)) = uint8(ay)
	jl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = jl
	yB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint16)(unsafe.Add(a, uint32(o)+30)) = uint16(yB)
	yC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = yC
	yD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = yD
	yE = int32(uint32(jl+4095) >> 12)
	*(*uint16)(unsafe.Add(a, uint32(o)+20)) = uint16(yE)
	aB = o + 40
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if jl <= aA {
		goto c7
	}
	if b0 != 0 {
		goto c8
	}
c9:
	bb = aB + am<<1
s:
	jp = o + 4
	b1 = aB + b0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch B - 1 {
	case 0:
		goto da
	case 1:
		goto db
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = bb
	if w <= 0 {
		goto c
	}
	sR = w & 7
	if sR == 0 {
		goto dc
	}
	sS = sR
	jq = bb
	jr = b2
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yL = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*uint16)(unsafe.Add(a, uint32(jq))) = uint16(yL)
	sT = jq + 2
	sU = jr + 4
	sV = sS - 1
	if sV != 0 {
		sS = sV
		jq = sT
		jr = sU
		goto dd
	}
	sW = sT
	sX = sU
	sY = w & -8
de:
	if uint32(w) < 8 {
		goto c
	}
	sZ = sY + 8
	I = sW
	J = sX
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yM = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(yM)
	s0 = 4
	yN = *(*int32)(unsafe.Add(a, uint32(J+s0)))
	*(*uint16)(unsafe.Add(a, uint32(I+2))) = uint16(yN)
	eX = 8
	yO = *(*int32)(unsafe.Add(a, uint32(J+eX)))
	*(*uint16)(unsafe.Add(a, uint32(I+s0))) = uint16(yO)
	s1 = 12
	yP = *(*int32)(unsafe.Add(a, uint32(J+s1)))
	*(*uint16)(unsafe.Add(a, uint32(I+6))) = uint16(yP)
	s2 = 16
	yQ = *(*int32)(unsafe.Add(a, uint32(J+s2)))
	*(*uint16)(unsafe.Add(a, uint32(I+eX))) = uint16(yQ)
	yR = *(*int32)(unsafe.Add(a, uint32(J+20)))
	*(*uint16)(unsafe.Add(a, uint32(I+10))) = uint16(yR)
	yS = *(*int32)(unsafe.Add(a, uint32(J+24)))
	*(*uint16)(unsafe.Add(a, uint32(I+s1))) = uint16(yS)
	yT = *(*int32)(unsafe.Add(a, uint32(J+28)))
	*(*uint16)(unsafe.Add(a, uint32(I+14))) = uint16(yT)
	s3 = sZ - eX
	if eX < s3 {
		sZ = s3
		I = I + s2
		J = J + 32
		goto df
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	th = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = th
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = th
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn15495(m, y3)
	a = m.M
	b = m.StepsLeft
	y4 = m.ExcPending
	if y4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	b3 = o
	b4 = U
	goto i
aX:
	Y = 1
	goto aY
aZ:
	cd = 16
	goto a0
M:
	kH = u + Y
	if uint32(kH) < uint32(int32(uint32(cc)>>(uint(jZ)%32))) {
		u = kH
		j1 = cd
		j2 = Y
		fe = j
		goto aW
	}
	goto bo
k:
	j = cd + fe
	goto M
o:
	fk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if 0 <= fk {
		goto dg
	}
dh:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 0 < bl {
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bl
	j9 = 2
	*(*int32)(unsafe.Add(a, uint32(bj+bl<<(uint(j9)%32)))) = u
	ur = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(bk+ur<<(uint(j9)%32)))) = Z
	ka = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ka + 1
	kG = ka
dk:
	*(*int32)(unsafe.Add(a, uint32(bi+kG<<2))) = Y
	goto k
a1:
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j3 = 2
	fg = uj + cf<<(uint(j3)%32)
	j4 = fg + cd<<(uint(j3)%32)
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	cg = fg + 4
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if fh == uk {
		goto dm
	}
	j5 = cg
dn:
	if j5 != j4 {
		goto k
	}
	ul = 0
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(ul)
	*(*int32)(unsafe.Add(a, uint32(ce))) = fh
	Z = fh
	goto o
dm:
	fi = cg + 4
	if uint32(fi) < uint32(j4) {
		cg = fi
		goto dl
	}
	j5 = fi
	goto dn
a:
	m.StepsLeft = b
	return 0
N:
	if fz < 0 {
		goto k
	}
	uG = 2
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(uG)
	*(*int32)(unsafe.Add(a, uint32(ce))) = fz
	j = fe
	goto M
O:
	if u != 0 {
		goto do
	}
dp:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ck <= 0 {
		goto dq
	}
	kh = ck & 3
	if uint32(ck) < 4 {
		goto dr
	}
	aF = 0
	aG = j0
	bm = 69632
	ki = -1
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aG)))
	cm = *(*int32)(unsafe.Add(a, uint32(aG-4)))
	cn = *(*int32)(unsafe.Add(a, uint32(aG-8)))
	co = *(*int32)(unsafe.Add(a, uint32(aG-12)))
	uw = base.B2i32(co < bm)
	if co < bm {
		goto dt
	}
	bn = bm
du:
	ux = base.B2i32(cn < bn)
	if cn < bn {
		goto dv
	}
	bo = bn
dw:
	uy = base.B2i32(cm < bo)
	if cm < bo {
		goto dx
	}
	bp = bo
dy:
	uz = base.B2i32(cl < bp)
	if cl < bp {
		goto dz
	}
	fm = bp
dA:
	if co < bm {
		goto dB
	}
	kj = ki
dC:
	if cn < bn {
		goto dD
	}
	kk = kj
dE:
	if cm < bo {
		goto dF
	}
	kl = kk
dG:
	if cl < bp {
		goto dH
	}
	cp = kl
dI:
	fn = aF + 4
	if fn != ck&2147483644 {
		aF = fn
		aG = aG + 16
		bm = fm
		ki = cp
		goto ds
	}
	if kh == 0 {
		br = cp
		goto P
	}
	fo = fn
	km = fm
	kn = cp
dJ:
	fp = fo
	fq = bi + fo<<2
	bq = km
	ko = kn
	kp = kh
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(fq)))
	uA = base.B2i32(cq < bq)
	if cq < bq {
		goto dL
	}
	kq = bq
dM:
	if cq < bq {
		goto dN
	}
	fr = ko
dO:
	kr = 1
	ks = kp - kr
	if ks != 0 {
		fp = fp + kr
		fq = fq + 4
		bq = kq
		ko = fr
		kp = ks
		goto dK
	}
	br = fr
P:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = br
	kt = br << 2
	*(*int32)(unsafe.Add(a, uint32(bk+kt))) = Z
	*(*int32)(unsafe.Add(a, uint32(kt+bj))) = u
	kG = br
	goto dk
Q:
	kc = kb << 2
	kd = bi + kc
	us = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = us + Y
	ke = *(*int32)(unsafe.Add(a, uint32(kc+bj)))
	if ke != -2 {
		fz = ke
		goto N
	}
	goto O
dg:
	up = *(*int32)(unsafe.Add(a, uint32(bk+fk<<2)))
	if up == Z {
		kb = fk
		goto Q
	}
	goto dh
dP:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ch
	kb = ch
	goto Q
di:
	fl = bk
	ch = 0
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uq = *(*int32)(unsafe.Add(a, uint32(fl)))
	if uq == Z {
		goto dP
	}
	j8 = ch + 1
	if bl != j8 {
		fl = fl + 4
		ch = j8
		goto dQ
	}
	if bl == 32 {
		goto O
	}
	goto dj
t:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cx
	fy = cx << 2
	*(*int32)(unsafe.Add(a, uint32(bk+fy))) = Z
	*(*int32)(unsafe.Add(a, uint32(fy+bj))) = an
	*(*int32)(unsafe.Add(a, uint32(fy+bi))) = ci + Y
	fz = an
	goto N
dR:
	ku = cj & 3
	if uint32(cj) < 4 {
		goto dS
	}
	bs = 69632
	aH = 0
	aI = j0
	kv = -1
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aI)))
	cs = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	ct = *(*int32)(unsafe.Add(a, uint32(aI-8)))
	cu = *(*int32)(unsafe.Add(a, uint32(aI-12)))
	uB = base.B2i32(cu < bs)
	if cu < bs {
		goto dU
	}
	bt = bs
dV:
	uC = base.B2i32(ct < bt)
	if ct < bt {
		goto dW
	}
	bu = bt
dX:
	uD = base.B2i32(cs < bu)
	if cs < bu {
		goto dY
	}
	bv = bu
dZ:
	uE = base.B2i32(cr < bv)
	if cr < bv {
		goto d0
	}
	fs = bv
d1:
	if cu < bs {
		goto d2
	}
	kw = kv
d3:
	if ct < bt {
		goto d4
	}
	kx = kw
d5:
	if cs < bu {
		goto d6
	}
	ky = kx
d7:
	if cr < bv {
		goto d8
	}
	cv = ky
d9:
	ft = aH + 4
	if ft != cj&2147483644 {
		bs = fs
		aH = ft
		aI = aI + 16
		kv = cv
		goto dT
	}
	if ku == 0 {
		cx = cv
		goto t
	}
	kz = fs
	fu = ft
	kA = cv
ea:
	bw = kz
	fv = fu
	fw = bi + fu<<2
	kB = kA
	kC = ku
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = *(*int32)(unsafe.Add(a, uint32(fw)))
	uF = base.B2i32(cw < bw)
	if cw < bw {
		goto ec
	}
	kD = bw
ed:
	if cw < bw {
		goto ee
	}
	fx = kB
ef:
	kE = 1
	kF = kC - kE
	if kF != 0 {
		bw = kD
		fv = fv + kE
		fw = fw + 4
		kB = fx
		kC = kF
		goto eb
	}
	cx = fx
	goto t
do:
	ut = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = 0
	kf = 4
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == x {
		goto eh
	}
	ci = kf
ei:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(an+N))))
	if uu != 0 {
		goto R
	}
	uv = *(*int32)(unsafe.Add(a, uint32(ut+an<<2)))
	if uv != Z {
		goto R
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 0 < cj {
		goto dR
	}
	cx = -1
	goto t
eh:
	ci = 1
	goto ei
R:
	kg = an + ci
	if kg != u {
		an = kg
		kf = ci
		goto eg
	}
	goto dp
dq:
	br = -1
	goto P
dr:
	fo = 0
	km = 69632
	kn = -1
	goto dJ
dt:
	bn = co
	goto du
dv:
	bo = cn
	goto dw
dx:
	bp = cm
	goto dy
dz:
	fm = cl
	goto dA
dB:
	kj = aF
	goto dC
dD:
	kk = aF + 1
	goto dE
dF:
	kl = aF + 2
	goto dG
dH:
	cp = aF + 3
	goto dI
dL:
	kq = cq
	goto dM
dN:
	fr = fp
	goto dO
dS:
	kz = 69632
	fu = 0
	kA = -1
	goto ea
dU:
	bt = cu
	goto dV
dW:
	bu = ct
	goto dX
dY:
	bv = cs
	goto dZ
d0:
	fs = cr
	goto d1
d2:
	kw = aH
	goto d3
d4:
	kx = aH + 1
	goto d5
d6:
	ky = aH + 2
	goto d7
d8:
	cv = aH + 3
	goto d9
ec:
	kD = cw
	goto ed
ee:
	fx = fv
	goto ef
bp:
	if bx <= 0 {
		goto ej
	}
	kI = bx & 3
	cy = 0
	kJ = -1
	if 4 <= uint32(bx) {
		goto ek
	}
	fC = cy
	kO = kJ
	kP = cy
el:
	fD = fC
	kQ = kO
	bC = kP
	fE = fC<<2 + e + 288
	kR = kI
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(fE)))
	uM = base.B2i32(bC < cE)
	if bC < cE {
		goto en
	}
	kS = bC
eo:
	if bC < cE {
		goto ep
	}
	fF = kQ
eq:
	kT = 1
	kU = kR - kT
	if kU != 0 {
		fD = fD + kT
		kQ = fF
		bC = kS
		fE = fE + 4
		kR = kU
		goto em
	}
	fG = fF
S:
	uN = *(*int32)(unsafe.Add(a, uint32(bj+fG<<2)))
	cF = uN
	goto bq
ej:
	fG = -1
	goto S
ek:
	aJ = cy
	kK = kJ
	by = cy
	aK = e + 300
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aK)))
	cA = *(*int32)(unsafe.Add(a, uint32(aK-4)))
	cB = *(*int32)(unsafe.Add(a, uint32(aK-8)))
	cC = *(*int32)(unsafe.Add(a, uint32(aK-12)))
	uI = base.B2i32(by < cC)
	if by < cC {
		goto es
	}
	bz = by
et:
	uJ = base.B2i32(bz < cB)
	if bz < cB {
		goto eu
	}
	bA = bz
ev:
	uK = base.B2i32(bA < cA)
	if bA < cA {
		goto ew
	}
	bB = bA
ex:
	uL = base.B2i32(bB < cz)
	if bB < cz {
		goto ey
	}
	fA = bB
ez:
	if by < cC {
		goto eA
	}
	kL = kK
eB:
	if bz < cB {
		goto eC
	}
	kM = kL
eD:
	if bA < cA {
		goto eE
	}
	kN = kM
eF:
	if bB < cz {
		goto eG
	}
	cD = kN
eH:
	fB = aJ + 4
	if fB != bx&2147483644 {
		aJ = fB
		kK = cD
		by = fA
		aK = aK + 16
		goto er
	}
	if kI == 0 {
		fG = cD
		goto S
	}
	fC = fB
	kO = cD
	kP = fA
	goto el
es:
	bz = cC
	goto et
eu:
	bA = cB
	goto ev
ew:
	bB = cA
	goto ex
ey:
	fA = cz
	goto ez
eA:
	kL = aJ
	goto eB
eC:
	kM = aJ + 1
	goto eD
eE:
	kN = aJ + 2
	goto eF
eG:
	cD = aJ + 3
	goto eH
en:
	kS = cE
	goto eo
ep:
	fF = fD
	goto eq
br:
	cG = 4095
	aa = 6007
	cH = 12
	goto C
bs:
	cG = 32767
	aa = 50021
	cH = 15
	goto C
bt:
	kW = 200003
	goto bu
bv:
	kX = 131071
	goto bw
bx:
	kY = 17
	goto by
D:
	*(*int32)(unsafe.Add(a, uint32(iG))) = 7
	rr = 0
	c = rl
	ay = rm
	B = rn
	al = iG
	U = ro
	t = rr
	az = rr
	aA = rp
	V = rq
	goto d
bz:
	base.MemoryFill(m, bD, int32(0), fH)
	goto bA
bD:
	lf = cJ
	goto bG
bF:
	fO = i + fN&k9<<2 - 4
	fP = k1
	la = cI + 1
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uV = *(*int32)(unsafe.Add(a, uint32(fO)))
	uW = *(*int32)(unsafe.Add(a, uint32(fP)))
	if uV != uW {
		goto E
	}
	lb = 4
	lc = 1
	ld = la - lc
	if lc < ld {
		fO = fO + lb
		fP = fP + lb
		la = ld
		goto eI
	}
	cL = cK
	goto F
bH:
	*(*int32)(unsafe.Add(a, uint32(fI+(cL^-1)<<2))) = int32(int64(fK) | int64(k5))
	goto bI
bJ:
	f = l0
	C = l1
	D = l2
	q = l3
	g1 = k0
	d = e
	E = bD
	nI = aa
	ae = fb
	v = X
	g2 = s
	F = be
	goto b7
bK:
	lh = 4095
	goto bL
bM:
	li = 131071
	goto bN
bO:
	fR = lh
	goto bP
bQ:
	lj = 12
	goto bR
bS:
	lk = 17
	goto bT
bU:
	fS = lj
	goto bV
bW:
	ll = 6007
	goto bX
bY:
	lm = 200003
	goto bZ
b0:
	ao = ll
	goto b1
b3:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fS
	if cN < ao {
		goto eJ
	}
	fV = cM
	lv = cN
eK:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	if fT != 0 {
		goto eL
	}
eM:
	fW = 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fW
	lw = h - fW
	if -1 < lw {
		goto eN
	}
eO:
	cS = fS
	ab = fR
	aL = ao
	P = fV
	cT = h
	n = fW
	f6 = lv
	f7 = 1
	goto b4
eJ:
	m.StepsLeft = b - 1
	Fn15495(m, cM)
	a = m.M
	b = m.StepsLeft
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fU = Fn15493(m, fT)
	a = m.M
	b = m.StepsLeft
	u2 = m.ExcPending
	if u2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU == 0 {
		rl = l0
		rm = l1
		rn = l2
		iG = l3
		ro = e
		rp = X
		rq = be
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ao
	fV = fU
	lv = ao
	goto eK
eL:
	base.MemoryFill(m, fV, int32(0), fT)
	goto eM
eN:
	fX = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = 0
	fY = i + 4
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	lx = i + bF<<2
	u3 = *(*int32)(unsafe.Add(a, uint32(lx)))
	fZ = bF + 1
	f0 = fY
	ly = u3
	lz = fZ
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = u4 + ly*37
	lA = lz + 1
	if lA < cO+bF {
		f0 = f0 + 4
		ly = f1
		lz = lA
		goto eQ
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lB = f1 << (uint(u5) % 32)
	lC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lD = 1
	u6 = base.I32_rem_u_s(f1, lC-lD)
	cP = u6 + lD
	lE = *(*int32)(unsafe.Add(a, uint32(fX+cP<<2)))
	if lE == 0 {
		goto eR
	}
	lF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f2 = lE
	cQ = cP
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f2&(lF^-1) != lB {
		goto T
	}
	if 0 < cO {
		goto eT
	}
	if cO == 0 {
		cR = cQ
		goto U
	}
T:
	f5 = base.I32_rem_s(cP+cQ, lC)
	lK = *(*int32)(unsafe.Add(a, uint32(fX+f5<<2)))
	if lK != 0 {
		f2 = lK
		cQ = f5
		goto eS
	}
	lL = f5
eU:
	cR = lL ^ -1
U:
	if cR < 0 {
		goto eV
	}
eW:
	if bF < lw {
		bF = fZ
		fY = fY + 4
		goto eP
	}
	goto eO
eR:
	lL = cP
	goto eU
eT:
	f3 = i + f2&lF<<2 - 4
	f4 = lx
	lG = cO + 1
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(f3)))
	u8 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if u7 != u8 {
		goto T
	}
	lH = 4
	lI = 1
	lJ = lG - lI
	if lI < lJ {
		f3 = f3 + lH
		f4 = f4 + lH
		lG = lJ
		goto eX
	}
	cR = cQ
	goto U
eV:
	*(*int32)(unsafe.Add(a, uint32(fX+(cR^-1)<<2))) = int32(int64(fZ) | int64(lB))
	goto eW
V:
	if gE < 0 {
		goto eY
	}
	vC = *(*int32)(unsafe.Add(a, uint32(P+gE<<2)))
	aO = vC&ab - 1
eZ:
	m6 = 0
	if base.B2i32(O != cF)|base.B2i32(aO < m6)|(base.B2i32(uint32(O) < uint32(x))|base.B2i32(cT <= aO)) != 0 {
		gK = base.B2i32(m6 <= aO)
		gL = aO
		goto u
	}
	m7 = h - n
	aP = aO
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = lM
	gG = 4
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if aP != m8 {
		goto e2
	}
e3:
	if m8 != aP {
		nb = aP
		goto W
	}
	if uint32(m7) <= uint32(aP) {
		goto X
	}
	aQ = aP
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ + 1
	vD = *(*int32)(unsafe.Add(a, uint32(i+aR<<2)))
	if l != vD {
		goto e5
	}
	gH = i + lo + aQ<<2
	gI = 0
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vE = *(*int32)(unsafe.Add(a, uint32(gH)))
	if l == vE {
		goto e7
	}
	gJ = aQ - gI + 2
e8:
	if gJ < m7 {
		aQ = gJ
		goto e4
	}
X:
	gM = h - n + 1
	if uint32(h) <= uint32(gM) {
		ap = h
		goto Y
	}
	gN = h
	gO = i - ln + h<<2
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vF = *(*int32)(unsafe.Add(a, uint32(gO)))
	if vF != l {
		ap = gN
		goto Y
	}
	nc = gN - 1
	if gM < nc {
		gN = nc
		gO = gO - 4
		goto e9
	}
	ap = gM
Y:
	*(*int32)(unsafe.Add(a, uint32(f8))) = ap
	nd = h - ap
	if n <= nd {
		dd = h
		goto Z
	}
	ne = (ap - h) & 3
	if ne != 0 {
		goto fa
	}
	nk = nd
	dc = h
fb:
	if uint32(ap+n+(h^-1)) < 3 {
		dd = dc
		goto Z
	}
	aS = i + dc<<2
	nl = n - nk
	nm = dc
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = l
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = l
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = l
	gR = 4
	*(*int32)(unsafe.Add(a, uint32(aS+gR))) = l
	nn = nm + gR
	no = nl - gR
	if no != 0 {
		aS = aS + 16
		nl = no
		nm = nn
		goto fc
	}
	dd = nn
Z:
	np = *(*int32)(unsafe.Add(a, uint32(e)+20))
	nq = h - np
	if nq < 0 {
		goto fd
	}
	de = nq
fe:
	nr = dd - np
	if de < nr {
		goto ff
	}
fg:
	aT = dd
	goto l
aa:
	gE = m5 ^ -1
	goto V
ab:
	if gn < 0 {
		goto ac
	}
	vo = *(*int32)(unsafe.Add(a, uint32(P+gn<<2)))
	mw = vo & ab
	if mw <= 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = mw - 1
	aT = h
	goto l
ad:
	gn = mv ^ -1
	goto ab
b6:
	l4 = 2
	if uint32(n) <= uint32(l4) {
		goto fh
	}
	l5 = n
fi:
	l6 = l5 - 1
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vc = *(*int32)(unsafe.Add(a, uint32(l0)))
	l7 = 2
	ge = vc + O<<(uint(l7)%32)
	vd = *(*int32)(unsafe.Add(a, uint32(ge)))
	cX = vd << (uint(l7) % 32)
	cY = cW + cX
	l8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if n == 0 {
		goto fj
	}
	l9 = l8
	ma = 1
	gf = 0
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = gf + cY
	mb = 4
	ve = *(*int32)(unsafe.Add(a, uint32(cZ+mb)))
	c0 = 37
	vf = *(*int32)(unsafe.Add(a, uint32(cZ+8)))
	vg = *(*int32)(unsafe.Add(a, uint32(cZ+12)))
	mc = 16
	vh = *(*int32)(unsafe.Add(a, uint32(cZ+mc)))
	md = (((ve+l9*c0)*c0+vf)*c0+vg)*c0 + vh
	me = ma + mb
	mf = gf + mc
	if l6<<2&-16 != mf {
		l9 = md
		ma = me
		gf = mf
		goto fk
	}
	mg = md
	mh = me
fl:
	mi = mg
	gg = cW + (mh<<2 + cX)
	mj = l6 & 3
fm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vi = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = vi + mi*37
	mk = mj - 1
	if mk != 0 {
		mi = gh
		gg = gg + 4
		mj = mk
		goto fm
	}
	ml = 1
	vj = base.I32_rem_u_s(gh, aL-ml)
	c1 = vj + ml
	mm = *(*int32)(unsafe.Add(a, uint32(P+c1<<2)))
	if mm == 0 {
		goto fn
	}
	gi = c1
	gj = mm
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gj&(ab^-1) != gh<<(uint(cS)%32) {
		goto ae
	}
	gk = i + gj&ab<<2 - 4
	gl = cY
	mn = n + 1
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vk = *(*int32)(unsafe.Add(a, uint32(gk)))
	vl = *(*int32)(unsafe.Add(a, uint32(gl)))
	if vk != vl {
		goto ae
	}
	mo = 4
	mp = 1
	mq = mn - mp
	if mp < mq {
		gk = gk + mo
		gl = gl + mo
		mn = mq
		goto fp
	}
	gn = gi
	goto ab
b5:
	lM = *(*int32)(unsafe.Add(a, uint32(l0)))
	f8 = lM + O<<2
	l = *(*int32)(unsafe.Add(a, uint32(f8)))
	lN = l
	lO = n - 8
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 37
	lP = (((((((lN*ac+l)*ac+l)*ac+l)*ac+l)*ac+l)*ac+l)*ac+l)*ac + l
	lQ = lO - 8
	if lQ != 0 {
		lN = lP
		lO = lQ
		goto fq
	}
	lR = lP
	lS = 7
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = lR*37 + l
	lT = lS - 1
	if lT != 0 {
		lR = f9
		lS = lT
		goto fr
	}
	lU = 1
	va = base.I32_rem_u_s(f9, aL-lU)
	cU = va + lU
	lV = *(*int32)(unsafe.Add(a, uint32(P+cU<<2)))
	if lV == 0 {
		goto fs
	}
	ga = cU
	gb = lV
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f9<<(uint(cS)%32) == (ab^-1)&gb {
		goto fu
	}
fv:
	gd = base.I32_rem_u_s(ga+cU, aL)
	lZ = *(*int32)(unsafe.Add(a, uint32(P+gd<<2)))
	if lZ != 0 {
		ga = gd
		gb = lZ
		goto ft
	}
	m5 = gd
	goto aa
fs:
	m5 = cU
	goto aa
fu:
	lW = i + gb&ab<<2 - 4
	lX = lW + n<<2
	cV = lW
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vb = *(*int32)(unsafe.Add(a, uint32(cV)))
	if l == vb {
		goto fx
	}
	lY = cV
fy:
	if lY == lX {
		gE = ga
		goto V
	}
	goto fv
fx:
	gc = cV + 4
	if uint32(gc) < uint32(lX) {
		cV = gc
		goto fw
	}
	lY = gc
	goto fy
fh:
	l5 = l4
	goto fi
fj:
	mg = l8
	mh = 1
	goto fl
fn:
	mv = c1
	goto ad
fz:
	mv = gm
	goto ad
ae:
	gm = base.I32_rem_u_s(gi+c1, aL)
	mr = *(*int32)(unsafe.Add(a, uint32(P+gm<<2)))
	if mr != 0 {
		gi = gm
		gj = mr
		goto fo
	}
	goto fz
ac:
	c2 = n
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = c2 - 1
	gq = i + (h-gp)<<2
	gr = cY
	mx = c2
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vp = *(*int32)(unsafe.Add(a, uint32(gq)))
	vq = *(*int32)(unsafe.Add(a, uint32(gr)))
	if vp == vq {
		goto fC
	}
	if base.B2i32(c2 < 3) == 0 {
		c2 = gp
		goto fA
	}
	ad = 0
fD:
	*(*int32)(unsafe.Add(a, uint32(ge))) = h - ad
	if n <= ad {
		c6 = h
		goto af
	}
	c3 = (0 - ad) & 3
	if c3 != 0 {
		goto fE
	}
	c4 = h
	gu = ad
fF:
	if 4294967292 < uint32(ad-n) {
		c6 = c4
		goto af
	}
	mF = 2
	aM = i + c4<<(uint(mF)%32)
	mG = c4
	aN = cW + (cX + gu<<(uint(mF)%32))
	mH = n - gu
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vs = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = vs
	c5 = 4
	vt = *(*int32)(unsafe.Add(a, uint32(aN+c5)))
	*(*int32)(unsafe.Add(a, uint32(aM+c5))) = vt
	mI = 8
	vu = *(*int32)(unsafe.Add(a, uint32(aN+mI)))
	*(*int32)(unsafe.Add(a, uint32(aM+mI))) = vu
	mJ = 12
	vv = *(*int32)(unsafe.Add(a, uint32(aN+mJ)))
	*(*int32)(unsafe.Add(a, uint32(aM+mJ))) = vv
	mK = 16
	mL = mG + c5
	mM = mH - c5
	if mM != 0 {
		aM = aM + mK
		mG = mL
		aN = aN + mK
		mH = mM
		goto fG
	}
	c6 = mL
af:
	mN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	mO = h - mN
	if mO < 0 {
		goto fH
	}
	c7 = mO
fI:
	mP = c6 - mN
	if c7 < mP {
		goto fJ
	}
fK:
	aT = c6
	goto l
fC:
	my = 4
	mz = 1
	mA = mx - mz
	if mz < mA {
		gq = gq + my
		gr = gr + my
		mx = mA
		goto fB
	}
	ad = gp
	goto fD
fE:
	mB = 2
	gs = i + h<<(uint(mB)%32)
	gt = cW + (ad<<(uint(mB)%32) + cX)
	mC = c3
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vr = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = vr
	mD = 4
	mE = mC - 1
	if mE != 0 {
		gs = gs + mD
		gt = gt + mD
		mC = mE
		goto fL
	}
	c4 = h + c3
	gu = c3 + ad
	goto fF
fH:
	c7 = -1
	goto fI
fJ:
	gv = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = c7 + 1
	gw = c7<<2 + i + 8
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	mQ = i + bG<<2
	vw = *(*int32)(unsafe.Add(a, uint32(mQ)))
	gx = bG + 1
	gy = gw
	mR = vw
	mS = gx
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vx = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = vx + mR*37
	mT = mS + 1
	if mT < c8+bG {
		gy = gy + 4
		mR = gz
		mS = mT
		goto fN
	}
	vy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mU = gz << (uint(vy) % 32)
	mV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	mW = 1
	vz = base.I32_rem_u_s(gz, mV-mW)
	c9 = vz + mW
	mX = *(*int32)(unsafe.Add(a, uint32(gv+c9<<2)))
	if mX == 0 {
		goto fO
	}
	mY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gA = mX
	da = c9
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gA&(mY^-1) != mU {
		goto ag
	}
	if 0 < c8 {
		goto fQ
	}
	if c8 == 0 {
		db = da
		goto ah
	}
ag:
	gD = base.I32_rem_s(c9+da, mV)
	m3 = *(*int32)(unsafe.Add(a, uint32(gv+gD<<2)))
	if m3 != 0 {
		gA = m3
		da = gD
		goto fP
	}
	m4 = gD
fR:
	db = m4 ^ -1
ah:
	if db < 0 {
		goto fS
	}
fT:
	if bG < mP {
		bG = gx
		gw = gw + 4
		goto fM
	}
	goto fK
fO:
	m4 = c9
	goto fR
fQ:
	gB = i + gA&mY<<2 - 4
	gC = mQ
	mZ = c8 + 1
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vA = *(*int32)(unsafe.Add(a, uint32(gB)))
	vB = *(*int32)(unsafe.Add(a, uint32(gC)))
	if vA != vB {
		goto ag
	}
	m0 = 4
	m1 = 1
	m2 = mZ - m1
	if m1 < m2 {
		gB = gB + m0
		gC = gC + m0
		mZ = m2
		goto fU
	}
	db = da
	goto ah
fS:
	*(*int32)(unsafe.Add(a, uint32(gv+(db^-1)<<2))) = int32(int64(gx) | int64(mU))
	goto fT
eY:
	aO = -1
	goto eZ
W:
	*(*int32)(unsafe.Add(a, uint32(f8))) = nb
	aT = h
	goto l
u:
	if gK == 0 {
		goto X
	}
	nb = gL
	goto W
fV:
	gK = na
	gL = aR
	goto u
e2:
	if uint32(gG) < uint32(x) {
		gF = gF + 16
		gG = gG + 4
		goto e1
	}
	goto e3
fW:
	na = base.B2i32(-2 < aQ)
	if aQ < -1 {
		gK = na
		gL = aR
		goto u
	}
	if aR < cT {
		aP = aR
		goto e0
	}
	goto fV
e5:
	gJ = aR
	goto e8
e7:
	m9 = gI - 1
	if m9 != 1-n {
		gH = gH + 4
		gI = m9
		goto e6
	}
	goto fW
fa:
	gP = i + h<<2
	nf = 0 - h
	ng = ne
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = l
	nh = 1
	gQ = nf - nh
	ni = ng - nh
	if ni != 0 {
		gP = gP + 4
		nf = gQ
		ng = ni
		goto fX
	}
	nj = 0
	nk = nj - (ap + gQ)
	dc = nj - gQ
	goto fb
fd:
	de = -1
	goto fe
ff:
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = de + 1
	gT = de<<2 + i + 8
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ns = i + bH<<2
	vG = *(*int32)(unsafe.Add(a, uint32(ns)))
	gU = bH + 1
	gV = gT
	nt = vG
	nu = gU
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vH = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = vH + nt*37
	nv = nu + 1
	if nv < df+bH {
		gV = gV + 4
		nt = gW
		nu = nv
		goto fZ
	}
	vI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	nw = gW << (uint(vI) % 32)
	nx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ny = 1
	vJ = base.I32_rem_u_s(gW, nx-ny)
	dg = vJ + ny
	nz = *(*int32)(unsafe.Add(a, uint32(gS+dg<<2)))
	if nz == 0 {
		goto f0
	}
	nA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gX = nz
	dh = dg
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gX&(nA^-1) != nw {
		goto ai
	}
	if 0 < df {
		goto f2
	}
	if df == 0 {
		di = dh
		goto aj
	}
ai:
	g0 = base.I32_rem_s(dg+dh, nx)
	nF = *(*int32)(unsafe.Add(a, uint32(gS+g0<<2)))
	if nF != 0 {
		gX = nF
		dh = g0
		goto f1
	}
	nG = g0
f3:
	di = nG ^ -1
aj:
	if di < 0 {
		goto f4
	}
f5:
	if bH < nr {
		bH = gU
		gT = gT + 4
		goto fY
	}
	goto fg
f0:
	nG = dg
	goto f3
f2:
	gY = i + gX&nA<<2 - 4
	gZ = ns
	nB = df + 1
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vK = *(*int32)(unsafe.Add(a, uint32(gY)))
	vL = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if vK != vL {
		goto ai
	}
	nC = 4
	nD = 1
	nE = nB - nD
	if nD < nE {
		gY = gY + nC
		gZ = gZ + nC
		nB = nE
		goto f6
	}
	di = dh
	goto aj
f4:
	*(*int32)(unsafe.Add(a, uint32(gS+(di^-1)<<2))) = int32(int64(gU) | int64(nw))
	goto f5
b8:
	*(*int32)(unsafe.Add(a, uint32(q))) = 8
	c = f
	ay = C
	B = D
	al = q
	U = d
	t = g3
	az = E
	aA = v
	V = F
	goto d
b9:
	nL = 1048575
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 32767
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ae
	c = f
	ay = C
	B = D
	al = q
	U = d
	t = bI
	az = E
	aA = v
	V = F
	goto d
cd:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bJ
	goto ce
cf:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	dk = g6
	g8 = d + 5314
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nU = 1
	nV = nS + dk<<(uint(nU)%32)
	vV = int32(*(*uint16)(unsafe.Add(a, uint32(nV))))
	dm = dk + nU
	g9 = g8
	nW = vV
	nX = dm
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vW = int32(*(*uint16)(unsafe.Add(a, uint32(g9))))
	ha = vW + nW*37
	nY = nX + 1
	if nY < dk+dl {
		g9 = g9 + 2
		nW = ha
		nX = nY
		goto f8
	}
	vX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	nZ = ha << (uint(vX) % 32)
	n0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n1 = 1
	vY = base.I32_rem_u_s(ha, n0-n1)
	dn = vY + n1
	n2 = *(*int32)(unsafe.Add(a, uint32(g7+dn<<2)))
	if n2 == 0 {
		goto f9
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hb = n2
	do = dn
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hb&(n3^-1) != nZ {
		goto ak
	}
	if 0 < dl {
		goto gb
	}
	if dl == 0 {
		dp = do
		goto al
	}
ak:
	he = base.I32_rem_s(do+dn, n0)
	n8 = *(*int32)(unsafe.Add(a, uint32(g7+he<<2)))
	if n8 != 0 {
		hb = n8
		do = he
		goto ga
	}
	n9 = he
gc:
	dp = n9 ^ -1
al:
	if dp < 0 {
		goto gd
	}
ge:
	if dm != nT+1 {
		dk = dm
		g8 = g8 + 2
		goto f7
	}
	goto cg
f9:
	n9 = dn
	goto gc
gb:
	hc = nS + hb&n3<<1 - 2
	hd = nV
	n4 = dl + 1
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vZ = int32(*(*uint16)(unsafe.Add(a, uint32(hc))))
	v0 = int32(*(*uint16)(unsafe.Add(a, uint32(hd))))
	if vZ != v0 {
		goto ak
	}
	n5 = 2
	n6 = 1
	n7 = n4 - n6
	if n6 < n7 {
		hc = hc + n5
		hd = hd + n5
		n4 = n7
		goto gf
	}
	dp = do
	goto al
gd:
	*(*int32)(unsafe.Add(a, uint32(g7+(dp^-1)<<2))) = int32(int64(dm) | int64(nZ))
	goto ge
ch:
	oa = *(*int32)(unsafe.Add(a, uint32(f)))
	v3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = v3
	aq = bM
	bN = oa + int32(uint32(v)>>2)&16384
	aW = hf
	bO = s
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ob = 0
	oc = 1
	hg = ob
	od = ob
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = hg + bN
	oe = *(*int32)(unsafe.Add(a, uint32(dr+12)))
	of = *(*int32)(unsafe.Add(a, uint32(dr+8)))
	og = *(*int32)(unsafe.Add(a, uint32(dr+4)))
	oh = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = oe | (of | (og | (oh | od)))
	oi = base.B2i32(oe == dq) & base.B2i32(of == dq) & base.B2i32(og == dq) & base.B2i32(oh == dq) & oc
	oj = hg + 16
	if oj != 128 {
		oc = oi
		hg = oj
		od = ds
		goto gh
	}
	if oi != 0 {
		goto gi
	}
	if uint32(ds) <= 65535 {
		goto gj
	}
	wk = 3
	*(*uint8)(unsafe.Add(a, uint32(aq+N))) = uint8(wk)
	bP = aV
	aY = aW + 36
	aZ = 1
m:
	ow = aq + 32
	if ow < bL {
		aV = bP
		aq = ow
		bN = bN + 128
		aW = aY
		bO = aZ
		goto gg
	}
	ox = aY
	bQ = aZ
	goto ci
gi:
	ok = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+N))) = uint8(ok)
	if ok <= aV {
		bP = aV
		aY = aW
		aZ = bO
		goto m
	}
	v4 = base.B2i32(65535 < uint32(ds))
	if 65535 < uint32(ds) {
		goto gk
	}
	ol = 32
gl:
	bP = 0
	aY = ol + aW
	aZ = v4 | bO
	goto m
gk:
	ol = 36
	goto gl
gj:
	om = oa + aq<<2
	v5 = *(*int32)(unsafe.Add(a, uint32(om)))
	dt = -112
	on = v5
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = dt + bN
	v6 = *(*int32)(unsafe.Add(a, uint32(du+116)))
	hh = 37
	v7 = *(*int32)(unsafe.Add(a, uint32(du+120)))
	v8 = *(*int32)(unsafe.Add(a, uint32(du+124)))
	hi = ((v6+on*hh)*hh+v7)*hh + v8
	if dt != 0 {
		goto gn
	}
	wa = base.I32_rem_u_s(hi, int32(6006))
	hj = wa + 1
	oo = *(*int32)(unsafe.Add(a, uint32(E+hj<<2)))
	if oo != 0 {
		goto gp
	}
gq:
	ov = aq + N
gr:
	wj = 2
	*(*uint8)(unsafe.Add(a, uint32(ov))) = uint8(wj)
	bP = aV
	aY = aW + 32
	aZ = bO
	goto m
gn:
	v9 = *(*int32)(unsafe.Add(a, uint32(du+128)))
	dt = dt + 16
	on = v9 + hi*37
	goto gm
gp:
	hk = oo
	op = hj
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hk&-4096 != hi<<12 {
		goto f
	}
	hl = hk & 4095
	aX = hl<<1 + d + 5310
	hm = 0
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = hm + bN
	wb = *(*int32)(unsafe.Add(a, uint32(dv)))
	wc = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if wb != wc {
		goto f
	}
	wd = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	we = int32(*(*uint16)(unsafe.Add(a, uint32(aX+2))))
	if wd != we {
		goto f
	}
	wf = *(*int32)(unsafe.Add(a, uint32(dv+8)))
	wg = int32(*(*uint16)(unsafe.Add(a, uint32(aX+4))))
	if wf != wg {
		goto f
	}
	wh = *(*int32)(unsafe.Add(a, uint32(dv+12)))
	wi = int32(*(*uint16)(unsafe.Add(a, uint32(aX+6))))
	if wh != wi {
		goto f
	}
	oq = hm + 16
	if oq != 128 {
		aX = aX + 8
		hm = oq
		goto gt
	}
	or = aq + N
	if hl == 0 {
		ov = or
		goto gr
	}
	os = 1
	*(*uint8)(unsafe.Add(a, uint32(or))) = uint8(os)
	*(*int32)(unsafe.Add(a, uint32(om))) = hl - os
	bP = aV
	aY = aW
	aZ = bO
	goto m
f:
	ot = base.I32_rem_u_s(op+hj, int32(6007))
	ou = *(*int32)(unsafe.Add(a, uint32(E+ot<<2)))
	if ou != 0 {
		hk = ou
		op = ot
		goto gs
	}
	goto gq
cj:
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ae
	c = f
	ay = C
	B = D
	al = q
	U = d
	t = 0
	az = E
	aA = v
	V = F
	goto d
ck:
	base.MemoryCopy(m, hn, d+5312, oA)
	goto cl
cm:
	y = 6007
	af = 4095
	bR = 12
	goto H
cn:
	y = 50021
	af = 32767
	bR = 15
	goto H
co:
	oB = 200003
	goto cp
cq:
	oC = 131071
	goto cr
cs:
	oD = 17
	goto ct
cv:
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ae
	c = f
	ay = C
	B = D
	al = q
	U = d
	t = rk
	az = rk
	aA = v
	V = F
	goto d
cu:
	hp = y << 2
	Q = E
	goto cw
cx:
	base.MemoryFill(m, Q, int32(0), hp)
	goto cy
gu:
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	rj = 0
	bW = f
	eJ = C
	eK = D
	eL = q
	eM = d
	eN = rj
	eO = Q
	eP = rj
	eQ = ae
	eR = v
	eS = F
	goto r
cz:
	if G <= 4129 {
		goto gv
	}
	if uint32(G) <= 32801 {
		goto gw
	}
	if uint32(G) <= 131105 {
		goto gx
	}
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[183]))) = 9007194959773717
	ar = 1500007
	dw = 2097151
	dx = 21
v:
	m.StepsLeft = b - 1
	Fn15495(m, 0)
	a = m.M
	b = m.StepsLeft
	wp = m.ExcPending
	if wp != 0 {
		goto a
	}
	hr = ar << 2
	m.StepsLeft = b - 1
	dy = Fn15493(m, hr)
	a = m.M
	b = m.StepsLeft
	wq = m.ExcPending
	if wq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182]))) = dy
	if dy == 0 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181]))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184]))) = ar
	if hr != 0 {
		goto gy
	}
gz:
	oF = 36
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185]))) = oF
	as = dy
	hs = oF
	ht = ar
	oG = dx
	dz = dw
	goto cA
gv:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[183]))) = 17587891077132
	ar = 6007
	dw = 4095
	dx = 12
	goto v
gw:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[183]))) = 140733193388047
	ar = 50021
	dw = 32767
	dx = 15
	goto v
gx:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[183]))) = 562945658454033
	ar = 200003
	dw = 131071
	dx = 17
	goto v
gy:
	base.MemoryFill(m, dy, int32(0), hr)
	goto gz
cB:
	rs = hu
	ep = r
	eq = g2
	goto cT
am:
	if ia < 0 {
		goto an
	}
	xb = *(*int32)(unsafe.Add(a, uint32(Q+ia<<2)))
	qi = xb & af
	if qi == 0 {
		goto an
	}
	aj = qi - 1
	ax = g
	goto e
ao:
	ia = qh ^ -1
	goto am
cI:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	dB = dA + at<<2
	wu = *(*int32)(unsafe.Add(a, uint32(dB)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dC = 0
	oO = wu
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = dC + (dA + a0)
	wv = *(*int32)(unsafe.Add(a, uint32(dD+4)))
	hy = 37
	ww = *(*int32)(unsafe.Add(a, uint32(dD+8)))
	wx = *(*int32)(unsafe.Add(a, uint32(dD+12)))
	hz = ((wv+oO*hy)*hy+ww)*hy + wx
	if dC != 112 {
		goto gB
	}
	wz = base.I32_rem_u_s(hz, y-hv)
	dE = wz + 1
	oQ = *(*int32)(unsafe.Add(a, uint32(Q+dE<<2)))
	if oQ == 0 {
		goto gC
	}
	hA = oQ
	hB = dE
gD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hA&(af^oH) != hz<<(uint(bR)%32) {
		goto g
	}
	a1 = dB
	hC = -2
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wA = *(*int32)(unsafe.Add(a, uint32(a1)))
	dF = ag + hA&af<<1 + hC
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(dF))))
	if wA != wB {
		goto g
	}
	wC = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(dF+2))))
	if wC != wD {
		goto g
	}
	wE = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	wF = int32(*(*uint16)(unsafe.Add(a, uint32(dF+4))))
	if wE != wF {
		goto g
	}
	wG = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	wH = int32(*(*uint16)(unsafe.Add(a, uint32(dF+6))))
	if wG != wH {
		goto g
	}
	oR = hC + 8
	if oR != 62 {
		a1 = a1 + 16
		hC = oR
		goto gE
	}
	ia = hB
	goto am
cH:
	ws = *(*int32)(unsafe.Add(a, uint32(f)))
	wt = *(*int32)(unsafe.Add(a, uint32(ws+at<<2)))
	aj = wt
	ax = g
	goto e
cD:
	oJ = 2
	goto cE
cF:
	oN = oJ
	goto cG
gB:
	oP = 16
	wy = *(*int32)(unsafe.Add(a, uint32(dD+oP)))
	dC = dC + oP
	oO = wy + hz*37
	goto gA
gC:
	qh = dE
	goto ao
gF:
	qh = hD
	goto ao
g:
	hD = base.I32_rem_u_s(dE+hB, y)
	oS = *(*int32)(unsafe.Add(a, uint32(Q+hD<<2)))
	if oS != 0 {
		hA = oS
		hB = hD
		goto gD
	}
	goto gF
ap:
	dK = ph ^ -1
	goto J
cL:
	ph = dI
	goto ap
gG:
	ph = hM
	goto ap
I:
	hM = base.I32_rem_s(dJ+dI, ht)
	pg = *(*int32)(unsafe.Add(a, uint32(as+hM<<2)))
	if pg != 0 {
		hJ = pg
		dJ = hM
		goto cM
	}
	goto gG
K:
	if r == g {
		hS = r
		goto w
	}
	hN = -68
	hO = -70
	au = 35
	hP = 36
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = a2
	pj = hP
gI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wQ = int32(*(*uint16)(unsafe.Add(a, uint32(dL+hO))))
	wR = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if wQ != wR {
		goto gJ
	}
	pq = 1
	pr = pj - pq
	if pq < pr {
		dL = dL + 2
		pj = pr
		goto gI
	}
	bS = g - au
	ai = au
gK:
	if ai <= 0 {
		hS = bS
		goto w
	}
	if 35 < uint32(ai) {
		goto gL
	}
	dN = (0 - ai) & 3
	if dN != 0 {
		goto gM
	}
	hQ = ai
	dP = g
gN:
	if 32 < uint32(ai) {
		a5 = dP
		dR = bS
		goto x
	}
	hR = 1
	a3 = ah + (g<<(uint(hR)%32) + hQ<<(uint(hR)%32))
	pu = 36 - hQ
	a4 = ah + dP<<(uint(hR)%32)
	pv = dP
gO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wV = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(wV)
	pw = 2
	wW = int32(*(*uint16)(unsafe.Add(a, uint32(a3+pw))))
	*(*uint16)(unsafe.Add(a, uint32(a4+pw))) = uint16(wW)
	dQ = 4
	wX = int32(*(*uint16)(unsafe.Add(a, uint32(a3+dQ))))
	*(*uint16)(unsafe.Add(a, uint32(a4+dQ))) = uint16(wX)
	px = 6
	wY = int32(*(*uint16)(unsafe.Add(a, uint32(a3+px))))
	*(*uint16)(unsafe.Add(a, uint32(a4+px))) = uint16(wY)
	py = 8
	pz = pv + dQ
	pA = pu - dQ
	if pA != 0 {
		a3 = a3 + py
		pu = pA
		a4 = a4 + py
		pv = pz
		goto gO
	}
	a5 = pz
	dR = bS
x:
	pB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	pC = g - pB + 1
	if pC < r {
		goto gP
	}
	dS = pC
gQ:
	pD = a5 - pB
	if dS <= pD {
		goto gR
	}
gS:
	if bQ&1 != 0 {
		goto gT
	}
gU:
	qf = a5
	qg = dR
	goto cO
w:
	a5 = g + 36
	dR = hS
	goto x
gJ:
	if uint32(au) < 2 {
		goto gV
	}
	pk = au - 1
	dM = a2
	pl = au
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wS = int32(*(*uint16)(unsafe.Add(a, uint32(dM+hN))))
	wT = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if wS != wT {
		goto gX
	}
	po = 1
	pp = pl - po
	if po < pp {
		dM = dM + 2
		pl = pp
		goto gW
	}
	bS = g - pk
	ai = pk
	goto gK
gV:
	hS = g
	goto w
gX:
	pm = 4
	pn = 2
	hN = hN + pm
	hO = hO + pm
	au = au - pn
	hP = hP - pn
	goto gH
gL:
	a5 = g
	dR = bS
	goto x
gM:
	ps = dN
	dO = a2
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wU = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1+dO))))
	*(*uint16)(unsafe.Add(a, uint32(dO))) = uint16(wU)
	pt = ps - 1
	if pt != 0 {
		ps = pt
		dO = dO + 2
		goto gY
	}
	hQ = dN + ai
	dP = dN + g
	goto gN
gP:
	dS = r
	goto gQ
gR:
	pE = 1
	hT = *(*int32)(unsafe.Add(a, uint32(d)))
	dT = dS
	hU = dS<<(uint(pE)%32) + ah + 2
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	pF = 1
	pG = ah + dT<<(uint(pF)%32)
	wZ = int32(*(*uint16)(unsafe.Add(a, uint32(pG))))
	dV = dT + pF
	hV = hU
	pH = wZ
	pI = dV
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w0 = int32(*(*uint16)(unsafe.Add(a, uint32(hV))))
	hW = w0 + pH*37
	pJ = pI + 1
	if pJ < dT+dU {
		hV = hV + 2
		pH = hW
		pI = pJ
		goto g0
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	pK = hW << (uint(w1) % 32)
	pL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pM = 1
	w2 = base.I32_rem_u_s(hW, pL-pM)
	dW = w2 + pM
	pN = *(*int32)(unsafe.Add(a, uint32(hT+dW<<2)))
	if pN == 0 {
		goto g1
	}
	pO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hX = pN
	dX = dW
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hX&(pO^-1) != pK {
		goto aq
	}
	if 0 < dU {
		goto g3
	}
	if dU == 0 {
		dY = dX
		goto ar
	}
aq:
	h0 = base.I32_rem_s(dX+dW, pL)
	pT = *(*int32)(unsafe.Add(a, uint32(hT+h0<<2)))
	if pT != 0 {
		hX = pT
		dX = h0
		goto g2
	}
	pU = h0
g4:
	dY = pU ^ -1
ar:
	if dY < 0 {
		goto g5
	}
g6:
	if dV != pD+pE {
		dT = dV
		hU = hU + 2
		goto gZ
	}
	goto gS
g1:
	pU = dW
	goto g4
g3:
	hY = ah + hX&pO<<1 - 2
	hZ = pG
	pP = dU + 1
g7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w3 = int32(*(*uint16)(unsafe.Add(a, uint32(hY))))
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(hZ))))
	if w3 != w4 {
		goto aq
	}
	pQ = 2
	pR = 1
	pS = pP - pR
	if pR < pS {
		hY = hY + pQ
		hZ = hZ + pQ
		pP = pS
		goto g7
	}
	dY = dX
	goto ar
g5:
	*(*int32)(unsafe.Add(a, uint32(hT+(dY^-1)<<2))) = int32(int64(dV) | int64(pK))
	goto g6
gT:
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	pV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	pW = g - pV + 1
	if pW < r {
		goto g8
	}
	dZ = pW
g9:
	pX = a5 - pV
	if dZ <= pX {
		goto ha
	}
hb:
	goto gU
g8:
	dZ = r
	goto g9
ha:
	pY = 1
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	d0 = dZ
	h3 = dZ<<(uint(pY)%32) + h1 + 2
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	pZ = 1
	p0 = h1 + d0<<(uint(pZ)%32)
	w5 = int32(*(*uint16)(unsafe.Add(a, uint32(p0))))
	d2 = d0 + pZ
	h4 = h3
	p1 = w5
	p2 = d2
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w6 = int32(*(*uint16)(unsafe.Add(a, uint32(h4))))
	h5 = w6 + p1*37
	p3 = p2 + 1
	if p3 < d0+d1 {
		h4 = h4 + 2
		p1 = h5
		p2 = p3
		goto hd
	}
	w7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	p4 = h5 << (uint(w7) % 32)
	p5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	p6 = 1
	w8 = base.I32_rem_u_s(h5, p5-p6)
	d3 = w8 + p6
	p7 = *(*int32)(unsafe.Add(a, uint32(h2+d3<<2)))
	if p7 == 0 {
		goto he
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	h6 = p7
	d4 = d3
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h6&(p8^-1) != p4 {
		goto as
	}
	if 0 < d1 {
		goto hg
	}
	if d1 == 0 {
		d5 = d4
		goto at
	}
as:
	h9 = base.I32_rem_s(d4+d3, p5)
	qd = *(*int32)(unsafe.Add(a, uint32(h2+h9<<2)))
	if qd != 0 {
		h6 = qd
		d4 = h9
		goto hf
	}
	qe = h9
hh:
	d5 = qe ^ -1
at:
	if d5 < 0 {
		goto hi
	}
hj:
	if d2 != pX+pY {
		d0 = d2
		h3 = h3 + 2
		goto hc
	}
	goto hb
he:
	qe = d3
	goto hh
hg:
	h7 = h1 + h6&p8<<1 - 2
	h8 = p0
	p9 = d1 + 1
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w9 = int32(*(*uint16)(unsafe.Add(a, uint32(h7))))
	xa = int32(*(*uint16)(unsafe.Add(a, uint32(h8))))
	if w9 != xa {
		goto as
	}
	qa = 2
	qb = 1
	qc = p9 - qb
	if qb < qc {
		h7 = h7 + qa
		h8 = h8 + qa
		p9 = qc
		goto hk
	}
	d5 = d4
	goto at
hi:
	*(*int32)(unsafe.Add(a, uint32(h2+(d5^-1)<<2))) = int32(int64(d2) | int64(p4))
	goto hj
an:
	if g == r {
		goto hl
	}
	av = 31
	ib = 32
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qj = g - av
	ic = ag + qj<<1
	id = dB
	qk = ib
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xc = *(*int32)(unsafe.Add(a, uint32(id)))
	xd = int32(*(*uint16)(unsafe.Add(a, uint32(ic))))
	if xc != xd {
		goto ho
	}
	ql = 1
	qm = qk - ql
	if ql < qm {
		ic = ic + 2
		id = id + 4
		qk = qm
		goto hn
	}
	ih = qj
	ii = av
hp:
	if 31 < ii {
		a8 = g
		ea = ih
		goto au
	}
	d6 = ih
	aw = ii
av:
	d7 = (0 - aw) & 3
	if d7 != 0 {
		goto hq
	}
	d8 = g
	il = aw
hr:
	if uint32(aw-29) < 3 {
		a8 = d8
		ea = d6
		goto au
	}
	a6 = ag + d8<<1
	qw = d8
	a7 = dA + (a0 + il<<2)
	qx = 32 - il
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xh = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(xh)
	d9 = 4
	xi = *(*int32)(unsafe.Add(a, uint32(a7+d9)))
	*(*uint16)(unsafe.Add(a, uint32(a6+2))) = uint16(xi)
	qy = 8
	xj = *(*int32)(unsafe.Add(a, uint32(a7+qy)))
	*(*uint16)(unsafe.Add(a, uint32(a6+d9))) = uint16(xj)
	xk = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	*(*uint16)(unsafe.Add(a, uint32(a6+6))) = uint16(xk)
	qz = qw + d9
	qA = qx - d9
	if qA != 0 {
		a6 = a6 + qy
		qw = qz
		a7 = a7 + 16
		qx = qA
		goto hs
	}
	a8 = qz
	ea = d6
au:
	qB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qC = g - qB + 1
	if qC < r {
		goto ht
	}
	eb = qC
hu:
	qD = a8 - qB
	if eb <= qD {
		goto hv
	}
hw:
	if bQ&1 == 0 {
		goto hx
	}
	iu = *(*int32)(unsafe.Add(a, uint32(f)+48))
	qV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	qW = g - qV + 1
	if qW < r {
		goto hy
	}
	ei = qW
hz:
	qX = a8 - qV
	if ei <= qX {
		goto hA
	}
hB:
	aj = ea
	ax = a8
	goto e
hl:
	d6 = r
	aw = 0
	goto av
ho:
	if uint32(av) < 2 {
		goto hC
	}
	qn = 1
	qo = av - qn
	qp = g - qo
	ie = ag + qp<<(uint(qn)%32)
	ig = dB
	qq = av
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xe = *(*int32)(unsafe.Add(a, uint32(ig)))
	xf = int32(*(*uint16)(unsafe.Add(a, uint32(ie))))
	if xe != xf {
		goto hE
	}
	qs = 1
	qt = qq - qs
	if qs < qt {
		ie = ie + 2
		ig = ig + 4
		qq = qt
		goto hD
	}
	ih = qp
	ii = qo
	goto hp
hC:
	d6 = g
	aw = 0
	goto av
hE:
	qr = 2
	av = av - qr
	ib = ib - qr
	goto hm
hq:
	ij = ag + g<<1
	ik = dA + (a0 + aw<<2)
	qu = d7
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xg = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*uint16)(unsafe.Add(a, uint32(ij))) = uint16(xg)
	qv = qu - 1
	if qv != 0 {
		ij = ij + 2
		ik = ik + 4
		qu = qv
		goto hF
	}
	d8 = g + d7
	il = d7 + aw
	goto hr
ht:
	eb = r
	goto hu
hv:
	qE = 1
	im = *(*int32)(unsafe.Add(a, uint32(d)))
	ec = eb
	in = eb<<(uint(qE)%32) + ag + 2
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(d)+20))
	qF = 1
	qG = ag + ec<<(uint(qF)%32)
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(qG))))
	ee = ec + qF
	io = in
	qH = xl
	qI = ee
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xm = int32(*(*uint16)(unsafe.Add(a, uint32(io))))
	ip = xm + qH*37
	qJ = qI + 1
	if qJ < ec+ed {
		io = io + 2
		qH = ip
		qI = qJ
		goto hH
	}
	xn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	qK = ip << (uint(xn) % 32)
	qL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	qM = 1
	xo = base.I32_rem_u_s(ip, qL-qM)
	ef = xo + qM
	qN = *(*int32)(unsafe.Add(a, uint32(im+ef<<2)))
	if qN == 0 {
		goto hI
	}
	qO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iq = qN
	eg = ef
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iq&(qO^-1) != qK {
		goto aw
	}
	if 0 < ed {
		goto hK
	}
	if ed == 0 {
		eh = eg
		goto ax
	}
aw:
	it = base.I32_rem_s(eg+ef, qL)
	qT = *(*int32)(unsafe.Add(a, uint32(im+it<<2)))
	if qT != 0 {
		iq = qT
		eg = it
		goto hJ
	}
	qU = it
hL:
	eh = qU ^ -1
ax:
	if eh < 0 {
		goto hM
	}
hN:
	if ee != qD+qE {
		ec = ee
		in = in + 2
		goto hG
	}
	goto hw
hI:
	qU = ef
	goto hL
hK:
	ir = ag + iq&qO<<1 - 2
	is = qG
	qP = ed + 1
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xp = int32(*(*uint16)(unsafe.Add(a, uint32(ir))))
	xq = int32(*(*uint16)(unsafe.Add(a, uint32(is))))
	if xp != xq {
		goto aw
	}
	qQ = 2
	qR = 1
	qS = qP - qR
	if qR < qS {
		ir = ir + qQ
		is = is + qQ
		qP = qS
		goto hO
	}
	eh = eg
	goto ax
hM:
	*(*int32)(unsafe.Add(a, uint32(im+(eh^-1)<<2))) = int32(int64(ee) | int64(qK))
	goto hN
hx:
	aj = ea
	ax = a8
	goto e
hy:
	ei = r
	goto hz
hA:
	qY = 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	ej = ei
	iw = ei<<(uint(qY)%32) + iu + 2
hP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	qZ = 1
	q0 = iu + ej<<(uint(qZ)%32)
	xr = int32(*(*uint16)(unsafe.Add(a, uint32(q0))))
	el = ej + qZ
	ix = iw
	q1 = xr
	q2 = el
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xs = int32(*(*uint16)(unsafe.Add(a, uint32(ix))))
	iy = xs + q1*37
	q3 = q2 + 1
	if q3 < ej+ek {
		ix = ix + 2
		q1 = iy
		q2 = q3
		goto hQ
	}
	xt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	q4 = iy << (uint(xt) % 32)
	q5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	q6 = 1
	xu = base.I32_rem_u_s(iy, q5-q6)
	em = xu + q6
	q7 = *(*int32)(unsafe.Add(a, uint32(iv+em<<2)))
	if q7 == 0 {
		goto hR
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	iz = q7
	en = em
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iz&(q8^-1) != q4 {
		goto ay
	}
	if 0 < ek {
		goto hT
	}
	if ek == 0 {
		eo = en
		goto az
	}
ay:
	iC = base.I32_rem_s(en+em, q5)
	rd = *(*int32)(unsafe.Add(a, uint32(iv+iC<<2)))
	if rd != 0 {
		iz = rd
		en = iC
		goto hS
	}
	re = iC
hU:
	eo = re ^ -1
az:
	if eo < 0 {
		goto hV
	}
hW:
	if el != qX+qY {
		ej = el
		iw = iw + 2
		goto hP
	}
	goto hB
hR:
	re = em
	goto hU
hT:
	iA = iu + iz&q8<<1 - 2
	iB = q0
	q9 = ek + 1
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xv = int32(*(*uint16)(unsafe.Add(a, uint32(iA))))
	xw = int32(*(*uint16)(unsafe.Add(a, uint32(iB))))
	if xv != xw {
		goto ay
	}
	ra = 2
	rb = 1
	rc = q9 - rb
	if rb < rc {
		iA = iA + ra
		iB = iB + ra
		q9 = rc
		goto hX
	}
	eo = en
	goto az
hV:
	*(*int32)(unsafe.Add(a, uint32(iv+(eo^-1)<<2))) = int32(int64(el) | int64(q4))
	goto hW
cP:
	iD = 0
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aj
	iF = aj
	goto cS
cU:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 32767
	goto cV
hY:
	rt = 1
	xx = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ru = f
	xy = C
	xz = D
	xA = q
	er = 32
	z = d
	A = ep
	S = xx
	bT = r
	iH = bI
	es = Q
	ak = 0
	xB = y - rt
	xC = af ^ -1
	xD = as
	xE = y
	xF = bR
	xG = eq + rt
	rv = af
	xH = ae
	xI = v
	rw = eq
	xJ = F
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = rw - ak
	if er <= et {
		goto h0
	}
	rF = A - et
	if bT <= rF {
		goto h1
	}
h2:
	T = et
aA:
	if A != bT {
		goto h3
	}
h4:
	eA = 0
h5:
	rQ = A - eA
	if T <= eA {
		rU = rQ
		iX = A
		goto h6
	}
	eB = eA
	rR = rQ
h7:
	rS = (T - eB) << 1
	if rS != 0 {
		goto h8
	}
h9:
	rU = rR
	iX = T + A - eB
h6:
	rV = *(*int32)(unsafe.Add(a, uint32(z)+20))
	rW = A - rV + 1
	if rW < bT {
		goto ia
	}
	eC = rW
ib:
	rX = iX - rV
	if eC <= rX {
		goto ic
	}
id:
	x9 = *(*int32)(unsafe.Add(a, uint32(ru)+48))
	sf = rU
	i6 = T
	i7 = iX
	i8 = x9
ie:
	sg = 1
	*(*uint16)(unsafe.Add(a, uint32(i8+iH<<(uint(sg)%32)))) = uint16(sf)
	sh = i6 + ak
	if sh < rw {
		er = i6
		A = i7
		S = i8
		iH = iH + sg
		ak = sh
		goto hZ
	}
	bW = ru
	eJ = xy
	eK = xz
	eL = xA
	eM = z
	eN = i7
	eO = es
	eP = xD
	eQ = xH
	eR = xI
	eS = xJ
	goto r
cW:
	if 0 < eq {
		goto hY
	}
	bW = f
	eJ = C
	eK = D
	eL = q
	eM = d
	eN = ep
	eO = Q
	eP = as
	eQ = ae
	eR = v
	eS = F
	goto r
aB:
	if 0 <= iR {
		sf = iR
		i6 = iS
		i7 = A
		i8 = S
		goto ie
	}
	T = iS
	goto aA
aC:
	if iQ < 0 {
		T = er
		goto aA
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(es+iQ<<2)))
	iR = x0&rv - 1
	iS = er
	goto aB
aD:
	iQ = rK ^ -1
	goto aC
h0:
	iI = z + 928 + ak<<1
	xK = int32(*(*uint16)(unsafe.Add(a, uint32(iI))))
	eu = 0
	rx = xK
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = eu + iI
	xL = int32(*(*uint16)(unsafe.Add(a, uint32(ev+2))))
	iJ = 37
	xM = int32(*(*uint16)(unsafe.Add(a, uint32(ev+4))))
	xN = int32(*(*uint16)(unsafe.Add(a, uint32(ev+6))))
	iK = ((xL+rx*iJ)*iJ+xM)*iJ + xN
	if eu != 56 {
		goto ih
	}
	xP = base.I32_rem_u_s(iK, xB)
	ew = xP + 1
	rz = *(*int32)(unsafe.Add(a, uint32(es+ew<<2)))
	if rz == 0 {
		goto ii
	}
	iL = rz
	iM = ew
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iL&xC != iK<<(uint(xF)%32) {
		goto h
	}
	ex = 0
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = ex + (S + iL&rv<<1 - 2)
	xQ = int32(*(*uint16)(unsafe.Add(a, uint32(ey))))
	ez = ex + iI
	xR = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if xQ != xR {
		goto h
	}
	rA = 2
	xS = int32(*(*uint16)(unsafe.Add(a, uint32(ey+rA))))
	xT = int32(*(*uint16)(unsafe.Add(a, uint32(ez+rA))))
	if xS != xT {
		goto h
	}
	rB = 4
	xU = int32(*(*uint16)(unsafe.Add(a, uint32(ey+rB))))
	xV = int32(*(*uint16)(unsafe.Add(a, uint32(ez+rB))))
	if xU != xV {
		goto h
	}
	rC = 6
	xW = int32(*(*uint16)(unsafe.Add(a, uint32(ey+rC))))
	xX = int32(*(*uint16)(unsafe.Add(a, uint32(ez+rC))))
	if xW != xX {
		goto h
	}
	rD = ex + 8
	if rD != 64 {
		ex = rD
		goto ik
	}
	iQ = iM
	goto aC
ih:
	ry = 8
	xO = int32(*(*uint16)(unsafe.Add(a, uint32(ev+ry))))
	eu = eu + ry
	rx = xO + iK*37
	goto ig
ii:
	rK = ew
	goto aD
il:
	rK = iN
	goto aD
h:
	iN = base.I32_rem_u_s(ew+iM, xE)
	rE = *(*int32)(unsafe.Add(a, uint32(es+iN<<2)))
	if rE != 0 {
		iL = rE
		iM = iN
		goto ij
	}
	goto il
h1:
	bU = bT
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = S + bU<<1
	iP = z + 928 + ak<<1
	rG = xG - ak
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xY = int32(*(*uint16)(unsafe.Add(a, uint32(iO))))
	xZ = int32(*(*uint16)(unsafe.Add(a, uint32(iP))))
	if xY != xZ {
		goto io
	}
	rH = 2
	rI = 1
	rJ = rG - rI
	if rI < rJ {
		iO = iO + rH
		iP = iP + rH
		rG = rJ
		goto in
	}
	iR = bU
	iS = et
	goto aB
io:
	if base.B2i32(bU == rF) == 0 {
		bU = bU + 1
		goto im
	}
	goto h2
ip:
	eB = iT
	rR = A - iT
	goto h7
h3:
	iT = T - 1
	if T < 2 {
		goto ip
	}
	bV = iT
	iU = T
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = S + (A-bV)<<1
	iW = z + 928 + ak<<1
	rL = iU
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(iV))))
	x2 = int32(*(*uint16)(unsafe.Add(a, uint32(iW))))
	if x1 != x2 {
		goto is
	}
	rM = 2
	rN = 1
	rO = rL - rN
	if rN < rO {
		iV = iV + rM
		iW = iW + rM
		rL = rO
		goto ir
	}
	eA = bV
	goto h5
is:
	rP = 1
	if 2 <= bV {
		bV = bV - rP
		iU = iU - rP
		goto iq
	}
	goto h4
h8:
	rT = 1
	base.MemoryCopy(m, S+A<<(uint(rT)%32), z+928+(eB+ak)<<(uint(rT)%32), rS)
	goto h9
ia:
	eC = bT
	goto ib
ic:
	rY = 1
	iY = *(*int32)(unsafe.Add(a, uint32(z)))
	eD = eC
	iZ = eC<<(uint(rY)%32) + S + 2
it:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(z)+20))
	rZ = 1
	r0 = S + eD<<(uint(rZ)%32)
	x3 = int32(*(*uint16)(unsafe.Add(a, uint32(r0))))
	eF = eD + rZ
	i0 = iZ
	r1 = x3
	r2 = eF
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x4 = int32(*(*uint16)(unsafe.Add(a, uint32(i0))))
	i1 = x4 + r1*37
	r3 = r2 + 1
	if r3 < eD+eE {
		i0 = i0 + 2
		r1 = i1
		r2 = r3
		goto iu
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	r4 = i1 << (uint(x5) % 32)
	r5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	r6 = 1
	x6 = base.I32_rem_u_s(i1, r5-r6)
	eG = x6 + r6
	r7 = *(*int32)(unsafe.Add(a, uint32(iY+eG<<2)))
	if r7 == 0 {
		goto iv
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	i2 = r7
	eH = eG
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i2&(r8^-1) != r4 {
		goto aE
	}
	if 0 < eE {
		goto ix
	}
	if eE == 0 {
		eI = eH
		goto aF
	}
aE:
	i5 = base.I32_rem_s(eH+eG, r5)
	sd = *(*int32)(unsafe.Add(a, uint32(iY+i5<<2)))
	if sd != 0 {
		i2 = sd
		eH = i5
		goto iw
	}
	se = i5
iy:
	eI = se ^ -1
aF:
	if eI < 0 {
		goto iz
	}
iA:
	if eF != rX+rY {
		eD = eF
		iZ = iZ + 2
		goto it
	}
	goto id
iv:
	se = eG
	goto iy
ix:
	i3 = S + i2&r8<<1 - 2
	i4 = r0
	r9 = eE + 1
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x7 = int32(*(*uint16)(unsafe.Add(a, uint32(i3))))
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(i4))))
	if x7 != x8 {
		goto aE
	}
	sa = 2
	sb = 1
	sc = r9 - sb
	if sb < sc {
		i3 = i3 + sa
		i4 = i4 + sa
		r9 = sc
		goto iB
	}
	eI = eH
	goto aF
iz:
	*(*int32)(unsafe.Add(a, uint32(iY+(eI^-1)<<2))) = int32(int64(eF) | int64(r4))
	goto iA
cZ:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sw = (bZ + bX) & 3
	switch sw - 1 {
	case 0:
		goto iC
	case 1:
		jj = bZ
		goto aG
	case 2:
		goto iD
	default:
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	sx = bY + bZ<<2
	yo = *(*int32)(unsafe.Add(a, uint32(sx-4)))
	yp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if yo != yp {
		eW = jg
		goto n
	}
	yq = *(*int32)(unsafe.Add(a, uint32(sx-8)))
	if yq != jg {
		eW = jg
		goto n
	}
aH:
	yx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b0 = bX
	am = t
	jk = yx + bX
	goto L
cX:
	yd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i9 = 1
	ye = 65518
	*(*uint16)(unsafe.Add(a, uint32(yd+t<<(uint(i9)%32)))) = uint16(ye)
	sk = t + i9
	jc = sk << (uint(i9) % 32)
	sq = sk
	goto c0
cY:
	sl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if (eT^t)&1 != 0 {
		goto iE
	}
	eU = eT
iF:
	sm = *(*int32)(unsafe.Add(a, uint32(V)))
	jb = ja + eU<<2
	yg = *(*int32)(unsafe.Add(a, uint32(jb-4)))
	if sl == yg {
		goto iG
	}
iH:
	sn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eU + sn
	*(*int32)(unsafe.Add(a, uint32(jb))) = sm
	so = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = so + sn
	yi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(ja+so<<2))) = yi
	yj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	sp = yj
iI:
	b0 = bX
	am = t
	jk = (sp + t) << 1
	goto L
iE:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eT + 1
	*(*int32)(unsafe.Add(a, uint32(ja+eT<<2))) = sl
	yf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eU = yf
	goto iF
iG:
	yh = *(*int32)(unsafe.Add(a, uint32(jb-8)))
	if yh == sm {
		sp = eU
		goto iI
	}
	goto iH
c1:
	yk = *(*int32)(unsafe.Add(a, uint32(je-8)))
	if yk == jd {
		sv = eV
		goto c5
	}
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eV + 1
	*(*int32)(unsafe.Add(a, uint32(je))) = jd
	yl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ym = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jf = yl
	su = ym
	goto c4
aG:
	sB = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jj + sB
	sC = 2
	yv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(bY+jj<<(uint(sC)%32)))) = yv
	sD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = sD + sB
	yw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bY+sD<<(uint(sC)%32)))) = yw
	goto aH
n:
	jh = sw
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ji = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = sA + ji
	*(*int32)(unsafe.Add(a, uint32(bY+sA<<2))) = eW
	if jh != ji {
		jh = (jh + ji) & 3
		goto iJ
	}
	yu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jj = yu
	goto aG
iC:
	yt = *(*int32)(unsafe.Add(a, uint32(V)))
	eW = yt
	goto n
iD:
	sy = *(*int32)(unsafe.Add(a, uint32(V)))
	sz = bY + bZ<<2
	yr = *(*int32)(unsafe.Add(a, uint32(sz-4)))
	if sy != yr {
		eW = sy
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bZ + 1
	ys = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(sz))) = ys
	goto aH
c6:
	*(*int32)(unsafe.Add(a, uint32(al))) = 7
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	sE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = sE
	sF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = sF
	yz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn15495(m, yz)
	a = m.M
	b = m.StepsLeft
	yA = m.ExcPending
	if yA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	b3 = sE
	b4 = U
	goto i
c7:
	if am <= 0 {
		bb = aB
		goto s
	}
	sG = am & 3
	sH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4 <= uint32(am) {
		goto iK
	}
	sM = aB
	sN = 0
iL:
	sO = sG
	jn = sM
	jo = sH + sN<<2
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*uint16)(unsafe.Add(a, uint32(jn))) = uint16(yJ)
	sP = jn + 2
	sQ = sO - 1
	if sQ != 0 {
		sO = sQ
		jn = sP
		jo = jo + 16
		goto iM
	}
	bb = sP
	goto s
iK:
	sI = am & 2147483644
	a9 = aB
	ba = sH
	sJ = sI
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yF = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*uint16)(unsafe.Add(a, uint32(a9))) = uint16(yF)
	yG = *(*int32)(unsafe.Add(a, uint32(ba+16)))
	*(*uint16)(unsafe.Add(a, uint32(a9+2))) = uint16(yG)
	sK = 4
	yH = *(*int32)(unsafe.Add(a, uint32(ba+32)))
	*(*uint16)(unsafe.Add(a, uint32(a9+sK))) = uint16(yH)
	yI = *(*int32)(unsafe.Add(a, uint32(ba+48)))
	*(*uint16)(unsafe.Add(a, uint32(a9+6))) = uint16(yI)
	jm = a9 + 8
	sL = sJ - sK
	if sL != 0 {
		a9 = jm
		ba = ba - -64
		sJ = sL
		goto iN
	}
	if sG == 0 {
		bb = jm
		goto s
	}
	sM = jm
	sN = sI << 2
	goto iL
c8:
	yK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	base.MemoryCopy(m, aB, yK, b0)
	goto c9
db:
	*(*int32)(unsafe.Add(a, uint32(jp))) = b1
	if w <= 0 {
		goto c
	}
	s5 = w & 7
	if s5 == 0 {
		goto iO
	}
	js = b1
	s6 = s5
	jt = b2
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yU = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*uint8)(unsafe.Add(a, uint32(js))) = uint8(yU)
	s7 = 1
	s8 = js + s7
	s9 = jt + 4
	ta = s6 - s7
	if ta != 0 {
		js = s8
		s6 = ta
		jt = s9
		goto iP
	}
	tb = s8
	tc = s9
	td = w & -8
iQ:
	if uint32(w) < 8 {
		goto c
	}
	K = tb
	te = td + 8
	L = tc
iR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yV = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(yV)
	tf = 4
	yW = *(*int32)(unsafe.Add(a, uint32(L+tf)))
	*(*uint8)(unsafe.Add(a, uint32(K+1))) = uint8(yW)
	eY = 8
	yX = *(*int32)(unsafe.Add(a, uint32(L+eY)))
	*(*uint8)(unsafe.Add(a, uint32(K+2))) = uint8(yX)
	yY = *(*int32)(unsafe.Add(a, uint32(L+12)))
	*(*uint8)(unsafe.Add(a, uint32(K+3))) = uint8(yY)
	yZ = *(*int32)(unsafe.Add(a, uint32(L+16)))
	*(*uint8)(unsafe.Add(a, uint32(K+tf))) = uint8(yZ)
	y0 = *(*int32)(unsafe.Add(a, uint32(L+20)))
	*(*uint8)(unsafe.Add(a, uint32(K+5))) = uint8(y0)
	y1 = *(*int32)(unsafe.Add(a, uint32(L+24)))
	*(*uint8)(unsafe.Add(a, uint32(K+6))) = uint8(y1)
	y2 = *(*int32)(unsafe.Add(a, uint32(L+28)))
	*(*uint8)(unsafe.Add(a, uint32(K+7))) = uint8(y2)
	tg = te - eY
	if eY < tg {
		K = K + eY
		te = tg
		L = L + 32
		goto iR
	}
	goto c
da:
	*(*int32)(unsafe.Add(a, uint32(jp))) = b1
	s4 = w << 2
	if s4 == 0 {
		goto c
	}
	base.MemoryCopy(m, b1, b2, s4)
	goto c
dc:
	sW = bb
	sX = b2
	sY = w
	goto de
iO:
	tb = b1
	tc = b2
	td = w
	goto iQ
}
