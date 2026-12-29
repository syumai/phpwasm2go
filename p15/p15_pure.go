//go:build !arm64 && !amd64

package p15

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p9"
	"unsafe"
)

func Fn55(m *base.Module) int32 {
	return 0
}
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aC, CX, nG, O, fT, fU, fV, nH, bq, nI, nJ, fW, fX, br, nK, nL int32
	var nM, nN, nO, nP, fY, nQ, aD, fZ, aq, bs, CY, nR, CZ, bt, f0, bu int32
	var nS, nT, f1, nU, nV, C0, nW, C1, nX, C2, f2, bv, nY, nZ, f3, n0 int32
	var n1, n2, f4, n3, bw, bx, f5, n4, C3, n5, C4, by, f6, n6, f7, n7 int32
	var n8, n9, f8, oa, ob, k, t, u, oc, ae, od, f9, ai, oe, ga, aE int32
	var bz, of, aF, P, og, oh, oi, gb, aG, bA, gc, oj, ok, c, gd, ge int32
	var ol, C5, gf, C6, C7, C8, om, C9, Da, gg, Db, Dc, Dd, bB, bC, on int32
	var gh, gi, bD, gj, oo, De, Df, op, F, gk, bE, oq, or, Dg, Dh, v int32
	var gl, Di, gm, os, ot, ou, Dj, gn, ov, gp, bF, bG, ow, gq, Dk, bH int32
	var ox, oy, oz, oA, oB, Dl, gr, oC, gs, gt, Dm, bI, oD, oE, oF, oG int32
	var oH, oI, Dn, gu, Do, bJ, oJ, oK, oL, oM, Dp, oN, Dq, oO, oP, Dr int32
	var bK, Ds, oQ, Dt, oR, oS, Du, gv, Dv, bL, oT, oU, oV, oW, Dw, gw int32
	var Dx, bM, oX, oY, oZ, o0, Dy, aH, o1, gx, gy, gz, o2, Dz, o3, gA int32
	var DA, gB, o4, DB, gC, gD, gE, o5, aI, gF, o6, gG, DC, bN, o7, o8 int32
	var o9, pa, pb, DD, pc, g, DE, pd, DF, gH, bO, bP, pe, gI, DG, bQ int32
	var pf, pg, ph, pi, pj, DH, pk, pl, gJ, DI, bR, gK, pm, gL, gM, pn int32
	var bS, DJ, po, pp, DK, DL, pq, gN, gO, DM, bT, gP, pr, gQ, gR, ps int32
	var bU, DN, pt, pu, DO, DP, DQ, bV, gS, pv, pw, px, gT, DR, py, DS int32
	var pz, DT, pA, G, pB, aJ, bW, pC, DU, DV, bX, DW, DX, DY, pD, pE int32
	var pF, gU, gV, gW, bY, pG, DZ, D0, pH, Q, bZ, gX, pI, pJ, D1, D2 int32
	var gY, b0, pK, D3, gZ, pL, D4, g0, g1, b1, b2, pM, g2, D5, b3, pN int32
	var pO, pP, pQ, pR, D6, g3, pS, g4, g5, D7, b4, pT, pU, pV, pW, pX int32
	var pY, D8, g6, D9, b5, pZ, p0, p1, p2, Ea, g7, g8, g9, p3, aK, ha int32
	var p4, hb, Eb, b6, p5, p6, p7, p8, p9, Ec, qa, aj, aL, qb, aM, hc int32
	var qc, hd, b7, Ed, qd, Ee, qe, he, hf, b8, Ef, hg, hh, b9, aN, qf int32
	var Eg, ca, qg, ay, cb, Eh, l, hi, Ei, hj, qh, qi, qj, Ej, hk, qk int32
	var hl, cc, cd, ql, hm, Ek, ce, qm, qn, qo, qp, qq, El, hn, qr, ho int32
	var hp, Em, cf, qs, qt, qu, qv, qw, qx, En, hq, Eo, cg, qy, qz, qA int32
	var qB, Ep, hr, hs, ht, qC, Eq, qD, hu, qE, Er, qF, qG, Es, ch, Et int32
	var qH, Eu, qI, qJ, Ev, hv, Ew, ci, qK, qL, qM, qN, Ex, hw, Ey, cj int32
	var qO, qP, qQ, qR, Ez, hx, hy, ck, hz, qS, EA, qT, qU, hA, cl, aO int32
	var EB, qV, R, hB, hC, hD, qW, cm, qX, qY, hE, hF, cn, qZ, q0, q1 int32
	var q2, q3, q4, hG, ar, co, EC, q5, ED, cp, hH, cq, q6, q7, hI, q8 int32
	var q9, EE, ra, EF, rb, EG, hJ, cr, rc, rd, hK, re, rf, rg, hL, rh int32
	var cs, ct, hM, ri, EH, rj, EI, rk, EJ, rl, S, hN, hO, hP, rm, cu int32
	var rn, ro, hQ, hR, cv, rp, rq, rr, rs, rt, ru, hS, rv, aP, hT, as int32
	var cw, EK, rw, EL, cx, hU, cy, rx, ry, hV, rz, rA, EM, rB, EN, rC int32
	var EO, hW, cz, rD, rE, hX, rF, rG, rH, hY, rI, cA, cB, hZ, rJ, EP int32
	var rK, EQ, cC, h0, rL, h1, rM, rN, rO, h2, rP, rQ, n, w, x, rR int32
	var af, rS, h3, ak, rT, h4, aQ, cD, rU, aR, T, rV, rW, rX, h5, aS int32
	var cE, h6, rY, rZ, d, h7, h8, r0, ER, h9, ES, ET, EU, r1, EV, EW int32
	var ia, EX, EY, EZ, cF, cG, r2, ib, ic, cH, id, r3, E0, E1, r4, H int32
	var ie, cI, r5, r6, E2, E3, y, ig, E4, ih, r7, r8, r9, E5, ii, sa int32
	var ij, cJ, cK, sb, ik, E6, cL, sc, sd, se, sf, sg, E7, il, sh, im int32
	var in, E8, cM, si, sj, sk, sl, sm, sn, E9, io, Fa, cN, so, sp, sq int32
	var sr, Fb, ss, Fc, st, su, Fd, cO, Fe, sv, Ff, sw, sx, Fg, ip, Fh int32
	var cP, sy, sz, sA, sB, Fi, iq, Fj, cQ, sC, sD, sE, sF, Fk, aT, sG int32
	var ir, is, it, sH, Fl, sI, iu, Fm, iv, sJ, Fn, iw, ix, iy, sK, aU int32
	var iz, sL, iA, Fo, cR, sM, sN, sO, sP, sQ, Fp, sR, h, Fq, sS, Fr int32
	var iB, cS, cT, sT, iC, Fs, cU, sU, sV, sW, sX, sY, Ft, sZ, s0, iD int32
	var Fu, cV, iE, s1, iF, iG, s2, cW, Fv, s3, s4, Fw, Fx, s5, iH, iI int32
	var Fy, cX, iJ, s6, iK, iL, s7, cY, Fz, s8, s9, FA, FB, FC, cZ, iM int32
	var ta, tb, tc, iN, FD, td, FE, te, FF, tf, I, tg, aV, c0, th, FG int32
	var FH, c1, FI, FJ, FK, ti, tj, tk, iO, iP, iQ, c2, tl, FL, FM, tm int32
	var U, c3, iR, tn, to, FN, FO, iS, c4, tp, FP, iT, tq, FQ, iU, iV int32
	var c5, c6, tr, iW, FR, c7, ts, tt, tu, tv, tw, FS, iX, tx, iY, iZ int32
	var FT, c8, ty, tz, tA, tB, tC, tD, FU, i0, FV, c9, tE, tF, tG, tH int32
	var FW, i1, i2, i3, tI, aW, i4, tJ, i5, FX, da, tK, tL, tM, tN, tO int32
	var FY, tP, al, aX, tQ, aY, i6, tR, i7, db, FZ, tS, F0, tT, i8, i9 int32
	var dc, F1, ja, jb, dd, aZ, tU, F2, de, tV, az, df, F3, o, jc, F4 int32
	var jd, tW, tX, tY, F5, je, tZ, jf, dg, dh, t0, jg, F6, di, t1, t2 int32
	var t3, t4, t5, F7, jh, t6, ji, jj, F8, dj, t7, t8, t9, ua, ub, uc int32
	var F9, jk, Ga, dk, ud, ue, uf, ug, Gb, jl, jm, jn, uh, Gc, ui, jo int32
	var uj, Gd, uk, ul, Ge, dl, Gf, um, Gg, un, uo, Gh, jp, Gi, dm, up int32
	var uq, ur, us, Gj, jq, Gk, dn, ut, uu, uv, uw, Gl, jr, js, do, jt int32
	var ux, Gm, uy, uz, ju, dp, a0, Gn, uA, V, jv, jw, jx, uB, dq, uC int32
	var uD, jy, jz, dr, uE, uF, uG, uH, uI, uJ, jA, at, ds, Go, uK, Gp int32
	var dt, jB, du, uL, uM, jC, uN, uO, Gq, uP, Gr, uQ, Gs, jD, dv, uR int32
	var uS, jE, uT, uU, uV, jF, uW, dw, dx, jG, uX, Gt, uY, Gu, uZ, Gv int32
	var u0, W, jH, jI, jJ, u1, dy, u2, u3, jK, jL, dz, u4, u5, u6, u7 int32
	var u8, u9, jM, va, a1, jN, au, dA, Gw, vb, Gx, dB, jO, dC, vc, vd int32
	var jP, ve, vf, Gy, vg, Gz, vh, GA, jQ, dD, vi, vj, jR, vk, vl, vm int32
	var jS, vn, dE, dF, jT, vo, GB, vp, GC, dG, jU, vq, jV, vr, vs, vt int32
	var jW, vu, vv, p, z, A, vw, ag, vx, jX, am, vy, jY, a2, dH, vz int32
	var a3, X, vA, vB, vC, jZ, a4, dI, j0, vD, vE, e, j1, j2, vF, GD int32
	var j3, GE, GF, GG, vG, GH, GI, j4, GJ, GK, GL, dJ, dK, vH, j5, j6 int32
	var dL, j7, vI, GM, GN, vJ, J, j8, dM, vK, vL, GO, GP, B, j9, GQ int32
	var ka, vM, vN, vO, GR, kb, vP, kc, dN, dO, vQ, kd, GS, dP, vR, vS int32
	var vT, vU, vV, GT, ke, vW, kf, kg, GU, dQ, vX, vY, vZ, v0, v1, v2 int32
	var GV, kh, GW, dR, v3, v4, v5, v6, GX, v7, GY, v8, v9, GZ, dS, G0 int32
	var wa, G1, wb, wc, G2, ki, G3, dT, wd, we, wf, wg, G4, kj, G5, dU int32
	var wh, wi, wj, wk, G6, a5, wl, kk, kl, km, wm, G7, wn, kn, G8, ko int32
	var wo, G9, kp, kq, kr, wp, a6, ks, wq, kt, Ha, dV, wr, ws, wt, wu int32
	var wv, Hb, ww, i, Hc, wx, Hd, ku, dW, dX, wy, kv, He, dY, wz, wA int32
	var wB, wC, wD, Hf, wE, wF, kw, Hg, dZ, kx, wG, ky, kz, wH, d0, Hh int32
	var wI, wJ, Hi, Hj, wK, kA, kB, Hk, d1, kC, wL, kD, kE, wM, d2, Hl int32
	var wN, wO, Hm, Hn, Ho, d3, kF, wP, wQ, wR, kG, Hp, wS, Hq, wT, Hr int32
	var wU, K, wV, a7, d4, wW, Hs, Ht, d5, Hu, Hv, Hw, wX, wY, wZ, kH int32
	var kI, kJ, d6, w0, Hx, Hy, w1, Y, d7, kK, w2, w3, Hz, HA, kL, d8 int32
	var w4, HB, kM, w5, HC, kN, kO, d9, ea, w6, kP, HD, eb, w7, w8, w9 int32
	var xa, xb, HE, kQ, xc, kR, kS, HF, ec, xd, xe, xf, xg, xh, xi, HG int32
	var kT, HH, ed, xj, xk, xl, xm, HI, kU, kV, kW, xn, a8, kX, xo, kY int32
	var HJ, ee, xp, xq, xr, xs, xt, HK, xu, an, a9, xv, ba, kZ, xw, k0 int32
	var ef, HL, xx, HM, xy, k1, k2, eg, HN, k3, k4, eh, bb, xz, HO, ei int32
	var xA, aA, ej, HP, q, k5, HQ, k6, xB, xC, xD, HR, k7, xE, k8, ek int32
	var el, xF, k9, HS, em, xG, xH, xI, xJ, xK, HT, la, xL, lb, lc, HU int32
	var en, xM, xN, xO, xP, xQ, xR, HV, ld, HW, eo, xS, xT, xU, xV, HX int32
	var le, lf, lg, xW, HY, xX, lh, xY, HZ, xZ, x0, H0, ep, H1, x1, H2 int32
	var x2, x3, H3, li, H4, eq, x4, x5, x6, x7, H5, lj, H6, er, x8, x9 int32
	var ya, yb, H7, lk, ll, es, lm, yc, H8, yd, ye, ln, et, bc, H9, yf int32
	var Z, lo, lp, lq, yg, eu, yh, yi, lr, ls, ev, yj, yk, yl, ym, yn int32
	var yo, lt, av, ew, Ia, yp, Ib, ex, lu, ey, yq, yr, lv, ys, yt, Ic int32
	var yu, Id, yv, Ie, lw, ez, yw, yx, lx, yy, yz, yA, ly, yB, eA, eB int32
	var lz, yC, If, yD, Ig, yE, Ih, yF, aa, lA, lB, lC, yG, eC, yH, yI int32
	var lD, lE, eD, yJ, yK, yL, yM, yN, yO, lF, yP, bd, lG, aw, eE, Ii int32
	var yQ, Ij, eF, lH, eG, yR, yS, lI, yT, yU, Ik, yV, Il, yW, Im, lJ int32
	var eH, yX, yY, lK, yZ, y0, y1, lL, y2, eI, eJ, lM, y3, In, y4, Io int32
	var eK, lN, y5, lO, y6, y7, y8, lP, y9, za, r, C, D, zb, ah, zc int32
	var lQ, ao, zd, lR, be, eL, ze, bf, ab, zf, zg, zh, lS, bg, eM, lT int32
	var zi, zj, f, lU, lV, zk, Ip, lW, Iq, Ir, Is, zl, It, Iu, lX, Iv int32
	var Iw, Ix, eN, eO, zm, lY, lZ, eP, l8, zn, Iy, Iz, zo, L, l9, eQ int32
	var zp, zq, IA, IB, E, ma, IC, mb, zr, zs, zt, ID, mc, zu, md, eR int32
	var eS, zv, me, IE, eT, zw, zx, zy, zz, zA, IF, mf, zB, mg, mh, IG int32
	var eU, zC, zD, zE, zF, zG, zH, IH, mi, II, eV, zI, zJ, zK, zL, IJ int32
	var zM, IK, zN, zO, IL, eW, IM, zP, IN, zQ, zR, IO, mj, IP, eX, zS int32
	var zT, zU, zV, IQ, mk, IR, eY, zW, zX, zY, zZ, IS, bh, z0, ml, mm int32
	var mn, z1, IT, z2, mo, IU, mp, z3, IV, mq, mr, ms, z4, bi, mt, z5 int32
	var mu, IW, eZ, z6, z7, z8, z9, Aa, IX, Ab, j, IY, Ac, IZ, mv, e0 int32
	var e1, Ad, mw, I0, e2, Ae, Af, Ag, Ah, Ai, I1, Aj, Ak, mx, I2, e3 int32
	var my, Al, mz, mA, Am, e4, I3, An, Ao, I4, I5, Ap, mB, mC, I6, e5 int32
	var mD, Aq, mE, mF, Ar, e6, I7, As, At, I8, I9, Ja, e7, mG, Au, Av int32
	var Aw, mH, Jb, Ax, Jc, Ay, Jd, Az, N, AA, bj, e8, AB, Je, Jf, e9 int32
	var Jg, Jh, Ji, AC, AD, AE, mI, mJ, mK, fa, AF, Jj, Jk, AG, ac, fb int32
	var mL, AH, AI, Jl, Jm, mM, fc, AJ, Jn, mN, AK, Jo, mO, mP, fd, fe int32
	var AL, mQ, Jp, ff, AM, AN, AO, AP, AQ, Jq, mR, AR, mS, mT, Jr, fg int32
	var AS, AT, AU, AV, AW, AX, Js, mU, Jt, fh, AY, AZ, A0, A1, Ju, mV int32
	var mW, mX, A2, bk, mY, A3, mZ, Jv, fi, A4, A5, A6, A7, A8, Jw, A9 int32
	var ap, bl, Ba, bm, m0, Bb, m1, fj, Jx, Bc, Jy, Bd, m2, m3, fk, Jz int32
	var m4, m5, fl, bn, Be, JA, fm, Bf, aB, fn, JB, s, m6, JC, m7, Bg int32
	var Bh, Bi, JD, m8, Bj, m9, fo, fp, Bk, na, JE, fq, Bl, Bm, Bn, Bo int32
	var Bp, JF, nb, Bq, nc, nd, JG, fr, Br, Bs, Bt, Bu, Bv, Bw, JH, ne int32
	var JI, fs, Bx, By, Bz, BA, JJ, nf, ng, nh, BB, JK, BC, ni, BD, JL int32
	var BE, BF, JM, ft, JN, BG, JO, BH, BI, JP, nj, JQ, fu, BJ, BK, BL int32
	var BM, JR, nk, JS, fv, BN, BO, BP, BQ, JT, nl, nm, fw, nn, BR, JU int32
	var BS, BT, no, fx, bo, JV, BU, ad, np, nq, nr, BV, fy, BW, BX, ns int32
	var nt, fz, BY, BZ, B0, B1, B2, B3, nu, ax, fA, JW, B4, JX, fB, nv int32
	var fC, B5, B6, nw, B7, B8, JY, B9, JZ, Ca, J0, nx, fD, Cb, Cc, ny int32
	var Cd, Ce, Cf, nz, Cg, fE, fF, nA, Ch, J1, Ci, J2, Cj, J3, Ck, J4 int32
	var Cl, Cm, J5, fG, J6, Cn, J7, Co, Cp, J8, J9, bp, Cq, Cr, Cs, nB int32
	var Ct int32
	var Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj, Cu, Kk, Kl, Km, Kn, Ko int64
	var Kp, Kq, Kr, Ks, Kt, Ku, Kv, Kw, Kx, Ky, Kz, KA, KB, KC, KD, KE int64
	var KF, KG, KH, KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU int64
	var KV, KW, KX, KY, KZ, K0, Cv, K1, K2, fH, fI, fJ, K3, K4, K5, K6 int64
	var K7, K8, K9, La, Lb, Lc, Ld, Le, Lf, Lg, Lh, Li, Lj, Lk, Ll, Lm int64
	var Ln, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, Ly, Lz, LA, LB, LC int64
	var LD, LE, LF, LG, LH, LI, LJ, LK, LL, LM, LN, LO, LP, LQ, Cw, LR int64
	var LS, LT, LU, LV, LW, LX, LY, LZ, L0, L3, Ma, Mb, Mc, Md, Me, Mf int64
	var Mg, Mh, Mi, Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv int64
	var Mw, Mx, My, Mz, MA, MB, MC, MD, ME, MF, Cx, MG, MH, fK, fL, fM int64
	var MI, MJ, MK, ML, MM, MN, MO, MP, MQ, MR, MS, MT, MU, MV, MW, MX int64
	var MY, MZ, M0, M1, M2, M3, M4, M5, M6, M7, M8, M9, Na, Nb, Nc, Nd int64
	var Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr, Ns, Nt int64
	var Nu, Nv, Cy, Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG, NH, NI int64
	var NJ, NK, NL, NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY int64
	var NZ, N0, N1, N2, N3, N4, N5, N6, N7, N8, N9, Oa, Ob, Oc, Cz, Od int64
	var Oe, fN, fO, fP, Of, Og, Oh, Oi, Oj, Ok, Ol, Om, On, Oo, Op, Oq int64
	var Or, Os, Ot, Ou, Ov, Ow, Ox, Oy, Oz, OA, OB, OC, OD, OE, OF, OG int64
	var OH, OI, OJ, OK, OL, OM, ON, OO, OP, OQ, OR, OS, OT, OU, OV, OW int64
	var OX, OY, OZ, O0, O1, O2, CA, O3, O4, O5, O6, O7, O8, O9, Pa, Pb int64
	var Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq, Pr int64
	var Ps, Pt, Pu, Pv, Pw, Px, Py, Pz, PA, PB, PC, PD, PE, PF, PG, PH int64
	var PI, PJ, CB, PK, PL, fQ, fR, fS, PM, PN, PO, PP, PQ, PR, PS, PT int64
	var PU, PV, PW, PX, PY, PZ, P0, P1, P2, P3, P4, P5, P6, P7, P8, P9 int64
	var Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm, Qn, Qo, Qp int64
	var Qq, CC, Qr int64
	var Qs, CD, Qt, CE, CF, nC, CG, Qu, Qv, CH, Qw, CI, Qx, CJ, CK, nD float64
	var CL, Qy, Qz, CM, QA, CN, QB, CO, CP, nE, CQ, QC, QD, CR, QE, CS float64
	var QF, CT, CU, nF, CV, QG, QH, CW float64
	aC = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l2 != 0 {
		goto av
	}
	bp = aC
aw:
	Cq = 3
	Cr = l7 + int32(uint32(bp)>>(uint(Cq)%32))
	Qq = int64(*(*uint8)(unsafe.Add(a, uint32(Cr))))
	CC = 1
	Cs = 7
	*(*int64)(unsafe.Add(a, uint32(Cr))) = Qq | CC<<(uint(base.I64_extend_i32_u(bp&Cs))%64)
	nB = bp + 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = nB
	Ct = l7 + int32(uint32(nB)>>(uint(Cq)%32))
	Qr = int64(*(*uint8)(unsafe.Add(a, uint32(Ct))))
	*(*int64)(unsafe.Add(a, uint32(Ct))) = Qr | CC<<(uint(base.I64_extend_i32_u(nB&Cs))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = (bp + 9) & -8
ax:
	m.StepsLeft = b
	return
av:
	switch base.I32_clz(l5) - 16 {
	case 0:
		goto ay
	default:
	case 2:
		goto az
	case 4:
		goto aA
	case 6:
		goto aB
	}
e:
	J3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if uint32(l2<<3+31) < uint32(J3-aC) {
		goto aC
	}
aD:
	if l3 == 0 {
		goto ax
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	bp = J9
	goto aw
ay:
	Ih = *(*int32)(unsafe.Add(a, uint32(l6)))
	yF = 98304
	if uint32(yF) <= uint32(l2) {
		goto aE
	}
	aa = l2
aF:
	lA = *(*int32)(unsafe.Add(a, uint32(l6)))
	lB = lA + 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = lB
	lC = 3
	yG = l7 + int32(uint32(lA)>>(uint(lC)%32))
	OT = int64(*(*uint8)(unsafe.Add(a, uint32(yG))))
	*(*int64)(unsafe.Add(a, uint32(yG))) = OT
	eC = lA + lC
	*(*int32)(unsafe.Add(a, uint32(l6))) = eC
	yH = l7 + int32(uint32(lB)>>(uint(lC)%32))
	OU = int64(*(*uint8)(unsafe.Add(a, uint32(yH))))
	if uint32(aa) < 1048577 {
		goto aG
	}
	yI = 6
aH:
	if uint32(aa) < 65537 {
		goto aI
	}
	lD = yI
aJ:
	lE = 7
	*(*int64)(unsafe.Add(a, uint32(yH))) = OU | base.I64_extend_i32_u(lD-4)<<(uint(base.I64_extend_i32_u(lB&lE))%64)
	eD = eC + lD<<2
	*(*int32)(unsafe.Add(a, uint32(l6))) = eD
	yJ = 3
	yK = l7 + int32(uint32(eC)>>(uint(yJ)%32))
	OV = int64(*(*uint8)(unsafe.Add(a, uint32(yK))))
	yL = 1
	*(*int64)(unsafe.Add(a, uint32(yK))) = OV | base.I64_extend_i32_u(aa-yL)<<(uint(base.I64_extend_i32_u(eC&lE))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = eD + yL
	yM = l7 + int32(uint32(eD)>>(uint(yJ)%32))
	OW = int64(*(*uint8)(unsafe.Add(a, uint32(yM))))
	*(*int64)(unsafe.Add(a, uint32(yM))) = OW | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(eD&lE))%64)
	yN = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = yN + 13
	yO = l7 + int32(uint32(yN)>>3)
	OX = int64(*(*uint8)(unsafe.Add(a, uint32(yO))))
	*(*int64)(unsafe.Add(a, uint32(yO))) = OX
	lF = l0 + 1664
	yP = l0 + 2176
	bd = l0 + 256
	lG = 0
	aw = l0 + 6284
	base.MemoryFill(m, aw, lG, int32(1024))
	if 32768 <= uint32(aa) {
		goto aK
	}
	eF = lG
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == eF {
		goto aM
	}
	Ik = int32(*(*uint8)(unsafe.Add(a, uint32(l1+eF))))
	yV = aw + Ik<<2
	Il = *(*int32)(unsafe.Add(a, uint32(yV)))
	yW = 1
	*(*int32)(unsafe.Add(a, uint32(yV))) = Il + yW
	eF = eF + yW
	goto aL
az:
	Gv = *(*int32)(unsafe.Add(a, uint32(l6)))
	u0 = 98304
	if uint32(u0) <= uint32(l2) {
		goto aN
	}
	W = l2
aO:
	jH = *(*int32)(unsafe.Add(a, uint32(l6)))
	jI = jH + 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = jI
	jJ = 3
	u1 = l7 + int32(uint32(jH)>>(uint(jJ)%32))
	Nm = int64(*(*uint8)(unsafe.Add(a, uint32(u1))))
	*(*int64)(unsafe.Add(a, uint32(u1))) = Nm
	dy = jH + jJ
	*(*int32)(unsafe.Add(a, uint32(l6))) = dy
	u2 = l7 + int32(uint32(jI)>>(uint(jJ)%32))
	Nn = int64(*(*uint8)(unsafe.Add(a, uint32(u2))))
	if uint32(W) < 1048577 {
		goto aP
	}
	u3 = 6
aQ:
	if uint32(W) < 65537 {
		goto aR
	}
	jK = u3
aS:
	jL = 7
	*(*int64)(unsafe.Add(a, uint32(u2))) = Nn | base.I64_extend_i32_u(jK-4)<<(uint(base.I64_extend_i32_u(jI&jL))%64)
	dz = dy + jK<<2
	*(*int32)(unsafe.Add(a, uint32(l6))) = dz
	u4 = 3
	u5 = l7 + int32(uint32(dy)>>(uint(u4)%32))
	No = int64(*(*uint8)(unsafe.Add(a, uint32(u5))))
	u6 = 1
	*(*int64)(unsafe.Add(a, uint32(u5))) = No | base.I64_extend_i32_u(W-u6)<<(uint(base.I64_extend_i32_u(dy&jL))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = dz + u6
	u7 = l7 + int32(uint32(dz)>>(uint(u4)%32))
	Np = int64(*(*uint8)(unsafe.Add(a, uint32(u7))))
	*(*int64)(unsafe.Add(a, uint32(u7))) = Np | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(dz&jL))%64)
	u8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = u8 + 13
	u9 = l7 + int32(uint32(u8)>>3)
	Nq = int64(*(*uint8)(unsafe.Add(a, uint32(u9))))
	*(*int64)(unsafe.Add(a, uint32(u9))) = Nq
	jM = l0 + 1664
	va = l0 + 2176
	a1 = l0 + 256
	jN = 0
	au = l0 + 6284
	base.MemoryFill(m, au, jN, int32(1024))
	if 32768 <= uint32(W) {
		goto aT
	}
	dB = jN
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == dB {
		goto aV
	}
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(l1+dB))))
	vg = au + Gy<<2
	Gz = *(*int32)(unsafe.Add(a, uint32(vg)))
	vh = 1
	*(*int32)(unsafe.Add(a, uint32(vg))) = Gz + vh
	dB = dB + vh
	goto aU
aA:
	EJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	rl = 98304
	if uint32(rl) <= uint32(l2) {
		goto aW
	}
	S = l2
aX:
	hN = *(*int32)(unsafe.Add(a, uint32(l6)))
	hO = hN + 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = hO
	hP = 3
	rm = l7 + int32(uint32(hN)>>(uint(hP)%32))
	LH = int64(*(*uint8)(unsafe.Add(a, uint32(rm))))
	*(*int64)(unsafe.Add(a, uint32(rm))) = LH
	cu = hN + hP
	*(*int32)(unsafe.Add(a, uint32(l6))) = cu
	rn = l7 + int32(uint32(hO)>>(uint(hP)%32))
	LI = int64(*(*uint8)(unsafe.Add(a, uint32(rn))))
	if uint32(S) < 1048577 {
		goto aY
	}
	ro = 6
aZ:
	if uint32(S) < 65537 {
		goto a0
	}
	hQ = ro
a1:
	hR = 7
	*(*int64)(unsafe.Add(a, uint32(rn))) = LI | base.I64_extend_i32_u(hQ-4)<<(uint(base.I64_extend_i32_u(hO&hR))%64)
	cv = cu + hQ<<2
	*(*int32)(unsafe.Add(a, uint32(l6))) = cv
	rp = 3
	rq = l7 + int32(uint32(cu)>>(uint(rp)%32))
	LJ = int64(*(*uint8)(unsafe.Add(a, uint32(rq))))
	rr = 1
	*(*int64)(unsafe.Add(a, uint32(rq))) = LJ | base.I64_extend_i32_u(S-rr)<<(uint(base.I64_extend_i32_u(cu&hR))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = cv + rr
	rs = l7 + int32(uint32(cv)>>(uint(rp)%32))
	LK = int64(*(*uint8)(unsafe.Add(a, uint32(rs))))
	*(*int64)(unsafe.Add(a, uint32(rs))) = LK | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(cv&hR))%64)
	rt = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = rt + 13
	ru = l7 + int32(uint32(rt)>>3)
	LL = int64(*(*uint8)(unsafe.Add(a, uint32(ru))))
	*(*int64)(unsafe.Add(a, uint32(ru))) = LL
	hS = l0 + 1664
	rv = l0 + 2176
	aP = l0 + 256
	hT = 0
	as = l0 + 6284
	base.MemoryFill(m, as, hT, int32(1024))
	if 32768 <= uint32(S) {
		goto a2
	}
	cx = hT
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == cx {
		goto a4
	}
	EM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cx))))
	rB = as + EM<<2
	EN = *(*int32)(unsafe.Add(a, uint32(rB)))
	rC = 1
	*(*int32)(unsafe.Add(a, uint32(rB))) = EN + rC
	cx = cx + rC
	goto a3
aB:
	CX = *(*int32)(unsafe.Add(a, uint32(l6)))
	nG = 98304
	if uint32(nG) <= uint32(l2) {
		goto a5
	}
	O = l2
a6:
	fT = *(*int32)(unsafe.Add(a, uint32(l6)))
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = fU
	fV = 3
	nH = l7 + int32(uint32(fT)>>(uint(fV)%32))
	Ka = int64(*(*uint8)(unsafe.Add(a, uint32(nH))))
	*(*int64)(unsafe.Add(a, uint32(nH))) = Ka
	bq = fT + fV
	*(*int32)(unsafe.Add(a, uint32(l6))) = bq
	nI = l7 + int32(uint32(fU)>>(uint(fV)%32))
	Kb = int64(*(*uint8)(unsafe.Add(a, uint32(nI))))
	if uint32(O) < 1048577 {
		goto a7
	}
	nJ = 6
a8:
	if uint32(O) < 65537 {
		goto a9
	}
	fW = nJ
ba:
	fX = 7
	*(*int64)(unsafe.Add(a, uint32(nI))) = Kb | base.I64_extend_i32_u(fW-4)<<(uint(base.I64_extend_i32_u(fU&fX))%64)
	br = bq + fW<<2
	*(*int32)(unsafe.Add(a, uint32(l6))) = br
	nK = 3
	nL = l7 + int32(uint32(bq)>>(uint(nK)%32))
	Kc = int64(*(*uint8)(unsafe.Add(a, uint32(nL))))
	nM = 1
	*(*int64)(unsafe.Add(a, uint32(nL))) = Kc | base.I64_extend_i32_u(O-nM)<<(uint(base.I64_extend_i32_u(bq&fX))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = br + nM
	nN = l7 + int32(uint32(br)>>(uint(nK)%32))
	Kd = int64(*(*uint8)(unsafe.Add(a, uint32(nN))))
	*(*int64)(unsafe.Add(a, uint32(nN))) = Kd | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(br&fX))%64)
	nO = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = nO + 13
	nP = l7 + int32(uint32(nO)>>3)
	Ke = int64(*(*uint8)(unsafe.Add(a, uint32(nP))))
	*(*int64)(unsafe.Add(a, uint32(nP))) = Ke
	fY = l0 + 1664
	nQ = l0 + 2176
	aD = l0 + 256
	fZ = 0
	aq = l0 + 6284
	base.MemoryFill(m, aq, fZ, int32(1024))
	if 32768 <= uint32(O) {
		goto bb
	}
	bt = fZ
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == bt {
		goto bd
	}
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bt))))
	nW = aq + C0<<2
	C1 = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = 1
	*(*int32)(unsafe.Add(a, uint32(nW))) = C1 + nX
	bt = bt + nX
	goto bc
a5:
	O = nG
	goto a6
a7:
	nJ = 5
	goto a8
a9:
	fW = 4
	goto ba
be:
	by = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if uint32(by+7) < uint32(f6) {
		goto bg
	}
	n9 = 3
	Kh = int64(*(*uint8)(unsafe.Add(a, uint32(fY+int32(uint32(f6)>>(uint(n9)%32))))))
	f8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	oa = 7
	*(*int32)(unsafe.Add(a, uint32(l6))) = f8 + f6&oa
	ob = l7 + int32(uint32(f8)>>(uint(n9)%32))
	Ki = int64(*(*uint8)(unsafe.Add(a, uint32(ob))))
	*(*int64)(unsafe.Add(a, uint32(ob))) = Ki | Kh<<(uint(base.I64_extend_i32_u(f8&oa))%64)
	k = l0 + 1152
	t = l0 + 896
	u = l0 + 768
	oc = C4
	ae = l1
	od = l2
	f9 = O
	ai = CX
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oe = base.B2i32(uint32(oc) < 981)
	ga = ae
	aE = ae
	bz = od
	of = f9
	aF = f9
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryCopy(m, k, int32(9314896), int32(512))
	P = aE + aF
	if uint32(aF) < 16 {
		qa = ga
		goto H
	}
	og = aF - 5
	oh = bz - 16
	if uint32(og) < uint32(oh) {
		goto bj
	}
	oi = oh
bk:
	gb = aE + oi
	aG = ga
	bA = -1
	gc = aE
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Kj = *(*int64)(unsafe.Add(a, uint32(gc)+1))
	oj = 0
	ok = oj - bA
	c = gc + 1
	gd = 32
	Cu = Kj
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = c + int32(uint32(gd)>>5)
	if uint32(gb) < uint32(ge) {
		qa = aG
		goto H
	}
	ol = base.I32_wrap_i64(int64(uint64(Cu*8503243848024064) >> 55))
	Kk = *(*int64)(unsafe.Add(a, uint32(ge)))
	C5 = *(*int32)(unsafe.Add(a, uint32(c)))
	gf = c + ok
	C6 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if base.B2i32(C5 != C6)|base.B2i32(oj <= ok) != 0 {
		goto I
	}
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+4)))
	if C7 != C8 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l4+ol<<2))) = c - l1
	bB = gf
bn:
	bC = c - bB
	if bC < 262129 {
		goto bo
	}
J:
	c = ge
	gd = gd + 1
	Cu = Kk
	goto bm
K:
	m.StepsLeft = b - 1
	Fn1676(m, l0+2180, aq, f4, 8, l0, aD, l6, l7)
	a = m.M
	b = m.StepsLeft
	n3 = 0
	bw = n3
	bx = n3
	f5 = aq
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx != 256 {
		goto bq
	}
	C4 = base.I32_div_u_s(bw*125, f4)
	goto be
br:
	C2 = base.I32_div_u_s(O+28, int32(29))
	f2 = C2
	bv = 0
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv == 1024 {
		f4 = f2
		goto K
	}
	nY = bv + aq
	nZ = 11
	f3 = *(*int32)(unsafe.Add(a, uint32(nY)))
	if uint32(nZ) <= uint32(f3) {
		goto bt
	}
	n0 = f3
bu:
	n1 = 1
	n2 = n0<<(uint(n1)%32) | n1
	*(*int32)(unsafe.Add(a, uint32(nY))) = n2 + f3
	f2 = f2 + n2
	bv = bv + 4
	goto bs
bb:
	bs = fZ
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(O) <= uint32(bs) {
		goto br
	}
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(l1+bs))))
	nR = aq + CY<<2
	CZ = *(*int32)(unsafe.Add(a, uint32(nR)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = CZ + 1
	bs = bs + 29
	goto bv
bd:
	f0 = O
	bu = 0
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bu == 1024 {
		f4 = f0
		goto K
	}
	nS = bu + aq
	nT = 11
	f1 = *(*int32)(unsafe.Add(a, uint32(nS)))
	if uint32(nT) <= uint32(f1) {
		goto bx
	}
	nU = f1
by:
	nV = nU << 1
	*(*int32)(unsafe.Add(a, uint32(nS))) = nV + f1
	f0 = f0 + nV
	bu = bu + 4
	goto bw
bx:
	nU = nT
	goto by
bt:
	n0 = nZ
	goto bu
bq:
	n4 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if n4 != 0 {
		goto bz
	}
	n5 = bw
bA:
	bw = n5
	bx = bx + 1
	f5 = f5 + 4
	goto bp
bz:
	C3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bx))))
	n5 = n4*C3 + bw
	goto bA
bg:
	n6 = 3
	Kf = int64(*(*uint8)(unsafe.Add(a, uint32(fY+int32(uint32(by)>>(uint(n6)%32))))))
	f7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	n7 = 8
	*(*int32)(unsafe.Add(a, uint32(l6))) = f7 + n7
	n8 = l7 + int32(uint32(f7)>>(uint(n6)%32))
	Kg = int64(*(*uint8)(unsafe.Add(a, uint32(n8))))
	*(*int64)(unsafe.Add(a, uint32(n8))) = Kg | Kf<<(uint(base.I64_extend_i32_u(f7&7))%64)
	by = by + n7
	goto bf
bB:
	if l3 == 0 {
		goto bC
	}
bD:
	goto e
L:
	if aO != 0 {
		goto bE
	}
	goto bB
bF:
	if uint32(P) <= uint32(aj) {
		goto f
	}
	l = P - aj
	if uint32(l) <= 6209 {
		goto bG
	}
	if base.B2i32(uint32(l) < uint32((aj-ae)*50))|oe == 0 {
		goto bH
	}
	if uint32(l) <= 22593 {
		goto bI
	}
	hw = *(*int32)(unsafe.Add(a, uint32(l6)))
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+831)))
	cj = hw + Ey
	*(*int32)(unsafe.Add(a, uint32(l6))) = cj
	qO = 3
	qP = l7 + int32(uint32(hw)>>(uint(qO)%32))
	Lx = int64(*(*uint8)(unsafe.Add(a, uint32(qP))))
	Ly = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1022)))
	qQ = 7
	*(*int64)(unsafe.Add(a, uint32(qP))) = Lx | Ly<<(uint(base.I64_extend_i32_u(hw&qQ))%64)
	qR = l7 + int32(uint32(cj)>>(uint(qO)%32))
	Lz = int64(*(*uint8)(unsafe.Add(a, uint32(qR))))
	*(*int64)(unsafe.Add(a, uint32(qR))) = Lz | base.I64_extend_i32_u(l-22594)<<(uint(base.I64_extend_i32_u(cj&qQ))%64)
	Ez = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
	*(*int32)(unsafe.Add(a, uint32(l0)+1404)) = Ez + 1
	hx = cj + 24
bJ:
	*(*int32)(unsafe.Add(a, uint32(l6))) = hx
	hy = l
	ck = hx
	hz = aj
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hy == 0 {
		goto f
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	EA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+qS))))
	qT = ck + EA
	*(*int32)(unsafe.Add(a, uint32(l6))) = qT
	qU = l7 + int32(uint32(ck)>>3)
	LA = int64(*(*uint8)(unsafe.Add(a, uint32(qU))))
	hA = 1
	LB = int64(*(*uint16)(unsafe.Add(a, uint32(aD+qS<<(uint(hA)%32)))))
	*(*int64)(unsafe.Add(a, uint32(qU))) = LA | LB<<(uint(base.I64_extend_i32_u(ck&7))%64)
	hy = hy - hA
	ck = qT
	hz = hz + hA
	goto bK
n:
	aL = bz - aF
	if aL == 0 {
		goto o
	}
	qb = 65536
	if uint32(qb) <= uint32(aL) {
		goto bL
	}
	aM = aL
bM:
	hc = aM + of
	if 1048576 < uint32(hc) {
		goto o
	}
	qc = 0
	hd = l0 + 6284
	base.MemoryFill(m, hd, qc, int32(1024))
	b7 = qc
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b7) < uint32(aM) {
		goto bO
	}
	qe = aM + 42
	he = base.I32_div_u_s(qe, int32(43))
	if uint32(qe) <= 11007 {
		goto bP
	}
	CD = base.F64_convert_i32_u(he)
	m.StepsLeft = b - 1
	Qt = Fn26201(m, CD)
	a = m.M
	b = m.StepsLeft
	CE = CD
	CF = Qt
bQ:
	hf = hd
	b8 = 0
	nC = base.F64_add(base.F64_mul(base.F64_add(CF, float64(0.5)), CE), float64(200))
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b8 != 256 {
		goto bS
	}
	if base.F64_ge(nC, float64(0)) == 0 {
		goto o
	}
	hh = hc - 1
	b9 = ai + 3
	aN = 20
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN != 0 {
		goto bU
	}
	ga = aj
	aE = P
	bz = aL
	of = hc
	aF = aM
	goto bi
H:
	aj = qa
	goto n
bj:
	oi = og
	goto bk
bo:
	on = 5
	gh = -2115
	gi = l0 + 898
	bD = on
	gj = l0 + 1156
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = c + bD
	if uint32(c+(P-c)-4) < uint32(oo) {
		goto M
	}
	De = *(*int32)(unsafe.Add(a, uint32(oo)))
	Df = *(*int32)(unsafe.Add(a, uint32(bD+bB)))
	if De != Df {
		goto M
	}
	op = 4
	gh = gh + op
	gi = gi + 8
	bD = bD + op
	gj = gj + 16
	goto bV
I:
	om = l4 + ol<<2
	C9 = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(om))) = c - l1
	Da = *(*int32)(unsafe.Add(a, uint32(c)))
	gg = l1 + C9
	Db = *(*int32)(unsafe.Add(a, uint32(gg)))
	if Da != Db {
		goto J
	}
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Dd = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+4)))
	if Dc != Dd {
		goto J
	}
	bB = gg
	goto bn
bW:
	F = gh
	gk = gi
	bE = gj
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oq = c + F + 2120
	if uint32(P) <= uint32(oq) {
		goto N
	}
	or = 2115
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(F+(bB+on)+or))))
	Dh = int32(*(*uint8)(unsafe.Add(a, uint32(F+(c+5)+or))))
	if Dg != Dh {
		goto N
	}
	F = F + 1
	gk = gk + 2
	bE = bE + 4
	goto bX
M:
	goto bW
bY:
	v = c - aG
	if uint32(v) <= 6209 {
		goto bZ
	}
	if base.B2i32(uint32(v) < uint32((aG-ae)*50))|oe == 0 {
		goto b0
	}
	if uint32(v) <= 22593 {
		goto b1
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l6)))
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+831)))
	bM = gw + Dx
	*(*int32)(unsafe.Add(a, uint32(l6))) = bM
	oX = 3
	oY = l7 + int32(uint32(gw)>>(uint(oX)%32))
	Kz = int64(*(*uint8)(unsafe.Add(a, uint32(oY))))
	KA = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1022)))
	oZ = 7
	*(*int64)(unsafe.Add(a, uint32(oY))) = Kz | KA<<(uint(base.I64_extend_i32_u(gw&oZ))%64)
	o0 = l7 + int32(uint32(bM)>>(uint(oX)%32))
	KB = int64(*(*uint8)(unsafe.Add(a, uint32(o0))))
	*(*int64)(unsafe.Add(a, uint32(o0))) = KB | base.I64_extend_i32_u(v-22594)<<(uint(base.I64_extend_i32_u(bM&oZ))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = bM + 24
	Dy = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
	*(*int32)(unsafe.Add(a, uint32(l0)+1404)) = Dy + 1
a:
	aH = F + 2120
	o1 = c + aH
	gx = aG
	gy = v
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gy != 0 {
		goto b3
	}
	if bA == bC {
		goto b4
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l6)))
	gD = 3
	gE = bC + gD
	o5 = base.I32_clz(gE) ^ 31
	aI = 1
	gF = o5 - aI
	o6 = int32(uint32(gE)>>(uint(gF)%32)) & aI
	gG = o5<<(uint(aI)%32) | o6 + 76
	DC = int32(*(*uint8)(unsafe.Add(a, uint32(u+gG))))
	bN = gC + DC
	*(*int32)(unsafe.Add(a, uint32(l6))) = bN
	o7 = l7 + int32(uint32(gC)>>(uint(gD)%32))
	KG = int64(*(*uint8)(unsafe.Add(a, uint32(o7))))
	KH = int64(*(*uint16)(unsafe.Add(a, uint32(t+gG<<(uint(aI)%32)))))
	o8 = 7
	*(*int64)(unsafe.Add(a, uint32(o7))) = KG | KH<<(uint(base.I64_extend_i32_u(gC&o8))%64)
	o9 = l7 + int32(uint32(bN)>>(uint(gD)%32))
	KI = int64(*(*uint8)(unsafe.Add(a, uint32(o9))))
	pa = 2
	*(*int64)(unsafe.Add(a, uint32(o9))) = KI | base.I64_extend_i32_u(gE-(o6|pa)<<(uint(gF)%32))<<(uint(base.I64_extend_i32_u(bN&o8))%64)
	pb = k + gG<<(uint(pa)%32)
	DD = *(*int32)(unsafe.Add(a, uint32(pb)))
	*(*int32)(unsafe.Add(a, uint32(pb))) = DD + aI
	pc = bC
	g = gF + bN
b5:
	*(*int32)(unsafe.Add(a, uint32(l6))) = g
	if uint32(aH) <= 11 {
		goto b6
	}
	if uint32(aH) <= 71 {
		goto b7
	}
	if uint32(aH) <= 135 {
		goto b8
	}
	if uint32(aH) <= 2119 {
		goto b9
	}
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+807)))
	bV = g + DQ
	*(*int32)(unsafe.Add(a, uint32(l6))) = bV
	gS = 3
	pv = l7 + int32(uint32(g)>>(uint(gS)%32))
	KY = int64(*(*uint8)(unsafe.Add(a, uint32(pv))))
	KZ = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+974)))
	pw = 7
	*(*int64)(unsafe.Add(a, uint32(pv))) = KY | KZ<<(uint(base.I64_extend_i32_u(g&pw))%64)
	px = l7 + int32(uint32(bV)>>(uint(gS)%32))
	K0 = int64(*(*uint8)(unsafe.Add(a, uint32(px))))
	Cv = base.I64_extend_i32_u(bV & pw)
	*(*int64)(unsafe.Add(a, uint32(px))) = K0 | base.I64_extend_i32_u(F)<<(uint(Cv)%64)
	gT = bV + 24
	*(*int32)(unsafe.Add(a, uint32(l6))) = gT
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	py = l7 + int32(uint32(gT)>>(uint(gS)%32))
	K1 = int64(*(*uint8)(unsafe.Add(a, uint32(py))))
	K2 = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(py))) = K1 | K2<<(uint(Cv)%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = DR + gT
	DS = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	pz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = DS + pz
	DT = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = DT + pz
g:
	if uint32(gb) <= uint32(o1) {
		aj = oq
		goto n
	}
	pA = pc
	G = o1
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pB = 3
	fH = *(*int64)(unsafe.Add(a, uint32(G-pB)))
	fI = 8503243848024064
	fJ = 55
	aJ = 2
	bW = G - l1
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(fH*fI)>>(uint(fJ)%64)))<<(uint(aJ)%32)))) = bW - pB
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(int64(uint64(fH)>>8)*fI)>>(uint(fJ)%64)))<<(uint(aJ)%32)))) = bW - aJ
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(int64(uint64(fH)>>16)*fI)>>(uint(fJ)%64)))<<(uint(aJ)%32)))) = bW - 1
	pC = l4 + base.I32_wrap_i64(int64(uint64(int64(uint64(fH)>>24)*fI)>>(uint(fJ)%64)))<<(uint(aJ)%32)
	DU = *(*int32)(unsafe.Add(a, uint32(pC)))
	*(*int32)(unsafe.Add(a, uint32(pC))) = bW
	DV = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = l1 + DU
	DW = *(*int32)(unsafe.Add(a, uint32(bX)))
	if DV != DW {
		goto p
	}
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	if DX != DY {
		goto p
	}
	pD = 5
	pE = G + pD
	pF = bX + pD
	gU = -2113
	gV = l0 + 1228
	gW = l0 + 934
	bY = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pG = bY + pE
	if uint32(P-4) < uint32(pG) {
		goto O
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(pG)))
	D0 = *(*int32)(unsafe.Add(a, uint32(bY+pF)))
	if DZ != D0 {
		goto O
	}
	pH = 4
	gU = gU + pH
	gV = gV + 16
	gW = gW + 8
	bY = bY + pH
	goto cb
N:
	goto bY
bZ:
	if uint32(v) <= 5 {
		goto cc
	}
	if uint32(v) <= 129 {
		goto cd
	}
	if uint32(v) <= 2113 {
		goto ce
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l6)))
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+829)))
	bJ = gu + Do
	*(*int32)(unsafe.Add(a, uint32(l6))) = bJ
	oJ = 3
	oK = l7 + int32(uint32(gu)>>(uint(oJ)%32))
	Kt = int64(*(*uint8)(unsafe.Add(a, uint32(oK))))
	Ku = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1018)))
	oL = 7
	*(*int64)(unsafe.Add(a, uint32(oK))) = Kt | Ku<<(uint(base.I64_extend_i32_u(gu&oL))%64)
	oM = l7 + int32(uint32(bJ)>>(uint(oJ)%32))
	Kv = int64(*(*uint8)(unsafe.Add(a, uint32(oM))))
	*(*int64)(unsafe.Add(a, uint32(oM))) = Kv | base.I64_extend_i32_u(v-2114)<<(uint(base.I64_extend_i32_u(bJ&oL))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = bJ + 12
	Dp = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
	*(*int32)(unsafe.Add(a, uint32(l0)+1396)) = Dp + 1
	goto a
cc:
	gl = v | 40
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(u+gl))))
	gm = *(*int32)(unsafe.Add(a, uint32(l6)))
	os = l7 + int32(uint32(gm)>>3)
	Kl = int64(*(*uint8)(unsafe.Add(a, uint32(os))))
	ot = 1
	Km = int64(*(*uint16)(unsafe.Add(a, uint32(t+gl<<(uint(ot)%32)))))
	*(*int64)(unsafe.Add(a, uint32(os))) = Kl | Km<<(uint(base.I64_extend_i32_u(gm&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = gm + Di
	ou = k + gl<<2
	Dj = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ou))) = Dj + ot
	goto a
cd:
	gn = *(*int32)(unsafe.Add(a, uint32(l6)))
	ov = 2
	gp = v - ov
	bF = 1
	bG = base.I32_clz(gp) ^ 31 - bF
	ow = int32(uint32(gp) >> (uint(bG) % 32))
	gq = ow + bG<<(uint(bF)%32) + 42
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(u+gq))))
	bH = gn + Dk
	*(*int32)(unsafe.Add(a, uint32(l6))) = bH
	ox = 3
	oy = l7 + int32(uint32(gn)>>(uint(ox)%32))
	Kn = int64(*(*uint8)(unsafe.Add(a, uint32(oy))))
	Ko = int64(*(*uint16)(unsafe.Add(a, uint32(t+gq<<(uint(bF)%32)))))
	oz = 7
	*(*int64)(unsafe.Add(a, uint32(oy))) = Kn | Ko<<(uint(base.I64_extend_i32_u(gn&oz))%64)
	oA = l7 + int32(uint32(bH)>>(uint(ox)%32))
	Kp = int64(*(*uint8)(unsafe.Add(a, uint32(oA))))
	*(*int64)(unsafe.Add(a, uint32(oA))) = Kp | base.I64_extend_i32_u(gp-ow<<(uint(bG)%32))<<(uint(base.I64_extend_i32_u(bH&oz))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = bH + bG
	oB = k + gq<<(uint(ov)%32)
	Dl = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = Dl + bF
	goto a
ce:
	gr = *(*int32)(unsafe.Add(a, uint32(l6)))
	oC = v - 66
	gs = base.I32_clz(oC) ^ 31
	gt = gs + 50
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(u+gt))))
	bI = gr + Dm
	*(*int32)(unsafe.Add(a, uint32(l6))) = bI
	oD = 3
	oE = l7 + int32(uint32(gr)>>(uint(oD)%32))
	Kq = int64(*(*uint8)(unsafe.Add(a, uint32(oE))))
	oF = 1
	Kr = int64(*(*uint16)(unsafe.Add(a, uint32(t+gt<<(uint(oF)%32)))))
	oG = 7
	*(*int64)(unsafe.Add(a, uint32(oE))) = Kq | Kr<<(uint(base.I64_extend_i32_u(gr&oG))%64)
	oH = l7 + int32(uint32(bI)>>(uint(oD)%32))
	Ks = int64(*(*uint8)(unsafe.Add(a, uint32(oH))))
	*(*int64)(unsafe.Add(a, uint32(oH))) = Ks | base.I64_extend_i32_u(int32(int64(int32(-1)<<(uint(gs)%32))+int64(oC)))<<(uint(base.I64_extend_i32_u(bI&oG))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = gs + bI
	oI = k + gt<<2
	Dn = *(*int32)(unsafe.Add(a, uint32(oI)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = Dn + oF
	goto a
b0:
	oN = l7 + int32(uint32(ai)>>3)
	Dq = int32(*(*uint8)(unsafe.Add(a, uint32(oN))))
	oO = -1
	oP = 7
	Dr = Dq & int32(int64(oO<<(uint(ai&oP)%32))^int64(oO))
	*(*uint8)(unsafe.Add(a, uint32(oN))) = uint8(Dr)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ai
	bK = c - ae
	m.StepsLeft = b - 1
	Fn1704(m, bK, 1, l6, l7)
	a = m.M
	b = m.StepsLeft
	Ds = *(*int32)(unsafe.Add(a, uint32(l6)))
	oQ = Ds + oP
	*(*int32)(unsafe.Add(a, uint32(l6))) = oQ & -8
	if bK != 0 {
		goto cf
	}
cg:
	Dt = *(*int32)(unsafe.Add(a, uint32(l6)))
	oR = 3
	oS = Dt + bK<<(uint(oR)%32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = oS
	Du = 0
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(oS)>>(uint(oR)%32))))) = uint8(Du)
	cl = c
	aO = aE + bz - c
	goto L
cf:
	base.MemoryCopy(m, l7+int32(uint32(oQ)>>3), ae, bK)
	goto cg
b1:
	gv = *(*int32)(unsafe.Add(a, uint32(l6)))
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+830)))
	bL = gv + Dv
	*(*int32)(unsafe.Add(a, uint32(l6))) = bL
	oT = 3
	oU = l7 + int32(uint32(gv)>>(uint(oT)%32))
	Kw = int64(*(*uint8)(unsafe.Add(a, uint32(oU))))
	Kx = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1020)))
	oV = 7
	*(*int64)(unsafe.Add(a, uint32(oU))) = Kw | Kx<<(uint(base.I64_extend_i32_u(gv&oV))%64)
	oW = l7 + int32(uint32(bL)>>(uint(oT)%32))
	Ky = int64(*(*uint8)(unsafe.Add(a, uint32(oW))))
	*(*int64)(unsafe.Add(a, uint32(oW))) = Ky | base.I64_extend_i32_u(v-6210)<<(uint(base.I64_extend_i32_u(bL&oV))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = bL + 14
	Dw = *(*int32)(unsafe.Add(a, uint32(l0)+1400))
	*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = Dw + 1
	goto a
b3:
	gz = *(*int32)(unsafe.Add(a, uint32(l6)))
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o2))))
	*(*int32)(unsafe.Add(a, uint32(l6))) = gz + Dz
	o3 = l7 + int32(uint32(gz)>>3)
	KC = int64(*(*uint8)(unsafe.Add(a, uint32(o3))))
	gA = 1
	KD = int64(*(*uint16)(unsafe.Add(a, uint32(aD+o2<<(uint(gA)%32)))))
	*(*int64)(unsafe.Add(a, uint32(o3))) = KC | KD<<(uint(base.I64_extend_i32_u(gz&7))%64)
	gx = gx + gA
	gy = gy - gA
	goto b2
b4:
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	gB = *(*int32)(unsafe.Add(a, uint32(l6)))
	o4 = l7 + int32(uint32(gB)>>3)
	KE = int64(*(*uint8)(unsafe.Add(a, uint32(o4))))
	KF = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(o4))) = KE | KF<<(uint(base.I64_extend_i32_u(gB&7))%64)
	DB = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = DB + 1
	pc = bA
	g = DA + gB
	goto b5
b6:
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+F+2884))))
	pd = l7 + int32(uint32(g)>>3)
	KJ = int64(*(*uint8)(unsafe.Add(a, uint32(pd))))
	KK = int64(*(*uint16)(unsafe.Add(a, uint32(gk))))
	*(*int64)(unsafe.Add(a, uint32(pd))) = KJ | KK<<(uint(base.I64_extend_i32_u(g&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = DE + g
	DF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = DF + 1
	goto g
b7:
	gH = F + 2112
	bO = 1
	bP = base.I32_clz(gH) ^ 31 - bO
	pe = int32(uint32(gH) >> (uint(bP) % 32))
	gI = pe + bP<<(uint(bO)%32) + 4
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(u+gI))))
	bQ = g + DG
	*(*int32)(unsafe.Add(a, uint32(l6))) = bQ
	pf = 3
	pg = l7 + int32(uint32(g)>>(uint(pf)%32))
	KL = int64(*(*uint8)(unsafe.Add(a, uint32(pg))))
	KM = int64(*(*uint16)(unsafe.Add(a, uint32(t+gI<<(uint(bO)%32)))))
	ph = 7
	*(*int64)(unsafe.Add(a, uint32(pg))) = KL | KM<<(uint(base.I64_extend_i32_u(g&ph))%64)
	pi = l7 + int32(uint32(bQ)>>(uint(pf)%32))
	KN = int64(*(*uint8)(unsafe.Add(a, uint32(pi))))
	*(*int64)(unsafe.Add(a, uint32(pi))) = KN | base.I64_extend_i32_u(gH-pe<<(uint(bP)%32))<<(uint(base.I64_extend_i32_u(bQ&ph))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = bP + bQ
	pj = k + gI<<2
	DH = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(pj))) = DH + bO
	goto g
b8:
	pk = F + 2112
	pl = 5
	gJ = int32(uint32(pk)>>(uint(pl)%32)) + 30
	DI = int32(*(*uint8)(unsafe.Add(a, uint32(u+gJ))))
	bR = g + DI
	*(*int32)(unsafe.Add(a, uint32(l6))) = bR
	gK = 3
	pm = l7 + int32(uint32(g)>>(uint(gK)%32))
	KO = int64(*(*uint8)(unsafe.Add(a, uint32(pm))))
	gL = 1
	KP = int64(*(*uint16)(unsafe.Add(a, uint32(t+gJ<<(uint(gL)%32)))))
	gM = 7
	*(*int64)(unsafe.Add(a, uint32(pm))) = KO | KP<<(uint(base.I64_extend_i32_u(g&gM))%64)
	pn = l7 + int32(uint32(bR)>>(uint(gK)%32))
	KQ = int64(*(*uint8)(unsafe.Add(a, uint32(pn))))
	*(*int64)(unsafe.Add(a, uint32(pn))) = KQ | base.I64_extend_i32_u(pk&31)<<(uint(base.I64_extend_i32_u(bR&gM))%64)
	bS = bR + pl
	*(*int32)(unsafe.Add(a, uint32(l6))) = bS
	DJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	po = l7 + int32(uint32(bS)>>(uint(gK)%32))
	KR = int64(*(*uint8)(unsafe.Add(a, uint32(po))))
	KS = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(po))) = KR | KS<<(uint(base.I64_extend_i32_u(bS&gM))%64)
	pp = k + gJ<<2
	DK = *(*int32)(unsafe.Add(a, uint32(pp)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = DK + gL
	*(*int32)(unsafe.Add(a, uint32(l6))) = DJ + bS
	DL = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = DL + gL
	goto g
b9:
	pq = F + 2048
	gN = base.I32_clz(pq) ^ 31
	gO = gN + 28
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(u+gO))))
	bT = g + DM
	*(*int32)(unsafe.Add(a, uint32(l6))) = bT
	gP = 3
	pr = l7 + int32(uint32(g)>>(uint(gP)%32))
	KT = int64(*(*uint8)(unsafe.Add(a, uint32(pr))))
	gQ = 1
	KU = int64(*(*uint16)(unsafe.Add(a, uint32(t+gO<<(uint(gQ)%32)))))
	gR = 7
	*(*int64)(unsafe.Add(a, uint32(pr))) = KT | KU<<(uint(base.I64_extend_i32_u(g&gR))%64)
	ps = l7 + int32(uint32(bT)>>(uint(gP)%32))
	KV = int64(*(*uint8)(unsafe.Add(a, uint32(ps))))
	*(*int64)(unsafe.Add(a, uint32(ps))) = KV | base.I64_extend_i32_u(int32(int64(pq)+int64(int32(-1)<<(uint(gN)%32))))<<(uint(base.I64_extend_i32_u(bT&gR))%64)
	bU = gN + bT
	*(*int32)(unsafe.Add(a, uint32(l6))) = bU
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	pt = l7 + int32(uint32(bU)>>(uint(gP)%32))
	KW = int64(*(*uint8)(unsafe.Add(a, uint32(pt))))
	KX = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(pt))) = KW | KX<<(uint(base.I64_extend_i32_u(bU&gR))%64)
	pu = k + gO<<2
	DO = *(*int32)(unsafe.Add(a, uint32(pu)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = DO + gQ
	*(*int32)(unsafe.Add(a, uint32(l6))) = DN + bU
	DP = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = DP + gQ
	goto g
ch:
	aG = G
	bA = pA
	gc = G
	goto bl
p:
	goto ch
ci:
	Q = gU
	bZ = gV
	gX = gW
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pI = Q + G + 2118
	if uint32(P) <= uint32(pI) {
		goto P
	}
	pJ = 2113
	D1 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+pF+pJ))))
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+pE+pJ))))
	if D1 != D2 {
		goto P
	}
	Q = Q + 1
	bZ = bZ + 4
	gX = gX + 2
	goto cj
O:
	goto ci
ck:
	gY = G - bX
	if 262128 < gY {
		goto p
	}
	b0 = Q + 2118
	pK = b0 + G
	if uint32(b0) <= 9 {
		goto cl
	}
	if uint32(b0) <= 133 {
		goto cm
	}
	if uint32(b0) <= 2117 {
		goto cn
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+807)))
	b5 = g6 + D9
	*(*int32)(unsafe.Add(a, uint32(l6))) = b5
	pZ = 3
	p0 = l7 + int32(uint32(g6)>>(uint(pZ)%32))
	Lb = int64(*(*uint8)(unsafe.Add(a, uint32(p0))))
	Lc = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+974)))
	p1 = 7
	*(*int64)(unsafe.Add(a, uint32(p0))) = Lb | Lc<<(uint(base.I64_extend_i32_u(g6&p1))%64)
	p2 = l7 + int32(uint32(b5)>>(uint(pZ)%32))
	Ld = int64(*(*uint8)(unsafe.Add(a, uint32(p2))))
	*(*int64)(unsafe.Add(a, uint32(p2))) = Ld | base.I64_extend_i32_u(Q)<<(uint(base.I64_extend_i32_u(b5&p1))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = b5 + 24
	Ea = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = Ea + 1
q:
	g7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	g8 = 3
	g9 = gY + g8
	p3 = base.I32_clz(g9) ^ 31
	aK = 1
	ha = p3 - aK
	p4 = int32(uint32(g9)>>(uint(ha)%32)) & aK
	hb = p3<<(uint(aK)%32) | p4 + 76
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(u+hb))))
	b6 = g7 + Eb
	*(*int32)(unsafe.Add(a, uint32(l6))) = b6
	p5 = l7 + int32(uint32(g7)>>(uint(g8)%32))
	Le = int64(*(*uint8)(unsafe.Add(a, uint32(p5))))
	Lf = int64(*(*uint16)(unsafe.Add(a, uint32(t+hb<<(uint(aK)%32)))))
	p6 = 7
	*(*int64)(unsafe.Add(a, uint32(p5))) = Le | Lf<<(uint(base.I64_extend_i32_u(g7&p6))%64)
	p7 = l7 + int32(uint32(b6)>>(uint(g8)%32))
	Lg = int64(*(*uint8)(unsafe.Add(a, uint32(p7))))
	p8 = 2
	*(*int64)(unsafe.Add(a, uint32(p7))) = Lg | base.I64_extend_i32_u(g9-(p4|p8)<<(uint(ha)%32))<<(uint(base.I64_extend_i32_u(b6&p6))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ha + b6
	p9 = k + hb<<(uint(p8)%32)
	Ec = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = Ec + aK
	if uint32(pK) < uint32(gb) {
		pA = gY
		G = pK
		goto ca
	}
	aj = pI
	goto n
P:
	goto ck
cl:
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+l0+2900))))
	gZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	pL = l7 + int32(uint32(gZ)>>3)
	K3 = int64(*(*uint8)(unsafe.Add(a, uint32(pL))))
	K4 = int64(*(*uint16)(unsafe.Add(a, uint32(gX))))
	*(*int64)(unsafe.Add(a, uint32(pL))) = K3 | K4<<(uint(base.I64_extend_i32_u(gZ&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = D3 + gZ
	D4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = D4 + 1
	goto q
cm:
	g0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	g1 = Q + 2112
	b1 = 1
	b2 = base.I32_clz(g1) ^ 31 - b1
	pM = int32(uint32(g1) >> (uint(b2) % 32))
	g2 = pM + b2<<(uint(b1)%32) + 20
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+g2))))
	b3 = g0 + D5
	*(*int32)(unsafe.Add(a, uint32(l6))) = b3
	pN = 3
	pO = l7 + int32(uint32(g0)>>(uint(pN)%32))
	K5 = int64(*(*uint8)(unsafe.Add(a, uint32(pO))))
	K6 = int64(*(*uint16)(unsafe.Add(a, uint32(t+g2<<(uint(b1)%32)))))
	pP = 7
	*(*int64)(unsafe.Add(a, uint32(pO))) = K5 | K6<<(uint(base.I64_extend_i32_u(g0&pP))%64)
	pQ = l7 + int32(uint32(b3)>>(uint(pN)%32))
	K7 = int64(*(*uint8)(unsafe.Add(a, uint32(pQ))))
	*(*int64)(unsafe.Add(a, uint32(pQ))) = K7 | base.I64_extend_i32_u(g1-pM<<(uint(b2)%32))<<(uint(base.I64_extend_i32_u(b3&pP))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = b3 + b2
	pR = k + g2<<2
	D6 = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pR))) = D6 + b1
	goto q
cn:
	g3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	pS = Q + 2048
	g4 = base.I32_clz(pS) ^ 31
	g5 = g4 + 28
	D7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+g5))))
	b4 = g3 + D7
	*(*int32)(unsafe.Add(a, uint32(l6))) = b4
	pT = 3
	pU = l7 + int32(uint32(g3)>>(uint(pT)%32))
	K8 = int64(*(*uint8)(unsafe.Add(a, uint32(pU))))
	pV = 1
	K9 = int64(*(*uint16)(unsafe.Add(a, uint32(t+g5<<(uint(pV)%32)))))
	pW = 7
	*(*int64)(unsafe.Add(a, uint32(pU))) = K8 | K9<<(uint(base.I64_extend_i32_u(g3&pW))%64)
	pX = l7 + int32(uint32(b4)>>(uint(pT)%32))
	La = int64(*(*uint8)(unsafe.Add(a, uint32(pX))))
	*(*int64)(unsafe.Add(a, uint32(pX))) = La | base.I64_extend_i32_u(int32(int64(pS)+int64(int32(-1)<<(uint(g4)%32))))<<(uint(base.I64_extend_i32_u(b4&pW))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = g4 + b4
	pY = k + g5<<2
	D8 = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = D8 + pV
	goto q
o:
	goto bF
bL:
	aM = qb
	goto bM
bO:
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(P+b7))))
	qd = hd + Ed<<2
	Ee = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = Ee + 1
	b7 = b7 + 43
	goto bN
bP:
	Qs = *(*float64)(unsafe.Add(a, uint32(he<<3)+uint32(_consts[0])))
	CE = base.F64_convert_i32_u(he)
	CF = Qs
	goto bQ
bS:
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b8))))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	CG = base.F64_convert_i32_u(hg)
	if uint32(hg) <= 255 {
		goto co
	}
	m.StepsLeft = b - 1
	Qv = Fn26201(m, CG)
	a = m.M
	b = m.StepsLeft
	CH = Qv
cp:
	hf = hf + 4
	b8 = b8 + 1
	nC = base.F64_sub(nC, base.F64_mul(base.F64_add(CH, base.F64_convert_i32_u(Ef)), CG))
	goto bR
co:
	Qu = *(*float64)(unsafe.Add(a, uint32(hg<<3)+uint32(_consts[0])))
	CH = Qu
	goto cp
bU:
	qf = l7 + int32(uint32(b9)>>3)
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(qf))))
	ca = b9 & 7
	qg = 8 - ca
	if uint32(aN) < uint32(qg) {
		goto cq
	}
	ay = qg
cr:
	cb = -1
	Eh = int32(int64(Eg&int32(int64(int32(-1)<<(uint(ay+ca)%32))|int64(int32(int64(cb<<(uint(ca)%32))^int64(cb))))) | int64(hh&int32(int64(cb<<(uint(ay)%32))^int64(cb))<<(uint(ca)%32)))
	*(*uint8)(unsafe.Add(a, uint32(qf))) = uint8(Eh)
	hh = int32(uint32(hh) >> (uint(ay) % 32))
	b9 = b9 + ay
	aN = aN - ay
	goto bT
cq:
	ay = aN
	goto cr
f:
	cl = P
	aO = aL
	goto L
bG:
	if uint32(l) <= 5 {
		goto cs
	}
	if uint32(l) <= 129 {
		goto ct
	}
	if uint32(l) <= 2113 {
		goto cu
	}
	hq = *(*int32)(unsafe.Add(a, uint32(l6)))
	Eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+829)))
	cg = hq + Eo
	*(*int32)(unsafe.Add(a, uint32(l6))) = cg
	qy = 3
	qz = l7 + int32(uint32(hq)>>(uint(qy)%32))
	Lp = int64(*(*uint8)(unsafe.Add(a, uint32(qz))))
	Lq = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1018)))
	qA = 7
	*(*int64)(unsafe.Add(a, uint32(qz))) = Lp | Lq<<(uint(base.I64_extend_i32_u(hq&qA))%64)
	qB = l7 + int32(uint32(cg)>>(uint(qy)%32))
	Lr = int64(*(*uint8)(unsafe.Add(a, uint32(qB))))
	*(*int64)(unsafe.Add(a, uint32(qB))) = Lr | base.I64_extend_i32_u(l-2114)<<(uint(base.I64_extend_i32_u(cg&qA))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = cg + 12
	Ep = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
	*(*int32)(unsafe.Add(a, uint32(l0)+1396)) = Ep + 1
r:
	hr = l
	hs = aj
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hr == 0 {
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l6)))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+qC))))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ht + Eq
	qD = l7 + int32(uint32(ht)>>3)
	Ls = int64(*(*uint8)(unsafe.Add(a, uint32(qD))))
	hu = 1
	Lt = int64(*(*uint16)(unsafe.Add(a, uint32(aD+qC<<(uint(hu)%32)))))
	*(*int64)(unsafe.Add(a, uint32(qD))) = Ls | Lt<<(uint(base.I64_extend_i32_u(ht&7))%64)
	hr = hr - hu
	hs = hs + hu
	goto cv
cs:
	hi = l | 40
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(u+hi))))
	hj = *(*int32)(unsafe.Add(a, uint32(l6)))
	qh = l7 + int32(uint32(hj)>>3)
	Lh = int64(*(*uint8)(unsafe.Add(a, uint32(qh))))
	qi = 1
	Li = int64(*(*uint16)(unsafe.Add(a, uint32(t+hi<<(uint(qi)%32)))))
	*(*int64)(unsafe.Add(a, uint32(qh))) = Lh | Li<<(uint(base.I64_extend_i32_u(hj&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = Ei + hj
	qj = k + hi<<2
	Ej = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = Ej + qi
	goto r
ct:
	hk = *(*int32)(unsafe.Add(a, uint32(l6)))
	qk = 2
	hl = l - qk
	cc = 1
	cd = base.I32_clz(hl) ^ 31 - cc
	ql = int32(uint32(hl) >> (uint(cd) % 32))
	hm = ql + cd<<(uint(cc)%32) + 42
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(u+hm))))
	ce = hk + Ek
	*(*int32)(unsafe.Add(a, uint32(l6))) = ce
	qm = 3
	qn = l7 + int32(uint32(hk)>>(uint(qm)%32))
	Lj = int64(*(*uint8)(unsafe.Add(a, uint32(qn))))
	Lk = int64(*(*uint16)(unsafe.Add(a, uint32(t+hm<<(uint(cc)%32)))))
	qo = 7
	*(*int64)(unsafe.Add(a, uint32(qn))) = Lj | Lk<<(uint(base.I64_extend_i32_u(hk&qo))%64)
	qp = l7 + int32(uint32(ce)>>(uint(qm)%32))
	Ll = int64(*(*uint8)(unsafe.Add(a, uint32(qp))))
	*(*int64)(unsafe.Add(a, uint32(qp))) = Ll | base.I64_extend_i32_u(hl-ql<<(uint(cd)%32))<<(uint(base.I64_extend_i32_u(ce&qo))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ce + cd
	qq = k + hm<<(uint(qk)%32)
	El = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = El + cc
	goto r
cu:
	hn = *(*int32)(unsafe.Add(a, uint32(l6)))
	qr = l - 66
	ho = base.I32_clz(qr) ^ 31
	hp = ho + 50
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(u+hp))))
	cf = hn + Em
	*(*int32)(unsafe.Add(a, uint32(l6))) = cf
	qs = 3
	qt = l7 + int32(uint32(hn)>>(uint(qs)%32))
	Lm = int64(*(*uint8)(unsafe.Add(a, uint32(qt))))
	qu = 1
	Ln = int64(*(*uint16)(unsafe.Add(a, uint32(t+hp<<(uint(qu)%32)))))
	qv = 7
	*(*int64)(unsafe.Add(a, uint32(qt))) = Lm | Ln<<(uint(base.I64_extend_i32_u(hn&qv))%64)
	qw = l7 + int32(uint32(cf)>>(uint(qs)%32))
	Lo = int64(*(*uint8)(unsafe.Add(a, uint32(qw))))
	*(*int64)(unsafe.Add(a, uint32(qw))) = Lo | base.I64_extend_i32_u(int32(int64(int32(-1)<<(uint(ho)%32))+int64(qr)))<<(uint(base.I64_extend_i32_u(cf&qv))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = cf + ho
	qx = k + hp<<2
	En = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = En + qu
	goto r
bH:
	qE = l7 + int32(uint32(ai)>>3)
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(qE))))
	qF = -1
	qG = 7
	Es = Er & int32(int64(qF<<(uint(ai&qG)%32))^int64(qF))
	*(*uint8)(unsafe.Add(a, uint32(qE))) = uint8(Es)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ai
	ch = P - ae
	m.StepsLeft = b - 1
	Fn1704(m, ch, 1, l6, l7)
	a = m.M
	b = m.StepsLeft
	Et = *(*int32)(unsafe.Add(a, uint32(l6)))
	qH = Et + qG
	*(*int32)(unsafe.Add(a, uint32(l6))) = qH & -8
	if ch != 0 {
		goto cw
	}
cx:
	Eu = *(*int32)(unsafe.Add(a, uint32(l6)))
	qI = 3
	qJ = Eu + ch<<(uint(qI)%32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = qJ
	Ev = 0
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(qJ)>>(uint(qI)%32))))) = uint8(Ev)
	goto f
cw:
	base.MemoryCopy(m, l7+int32(uint32(qH)>>3), ae, ch)
	goto cx
bI:
	hv = *(*int32)(unsafe.Add(a, uint32(l6)))
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+830)))
	ci = hv + Ew
	*(*int32)(unsafe.Add(a, uint32(l6))) = ci
	qK = 3
	qL = l7 + int32(uint32(hv)>>(uint(qK)%32))
	Lu = int64(*(*uint8)(unsafe.Add(a, uint32(qL))))
	Lv = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1020)))
	qM = 7
	*(*int64)(unsafe.Add(a, uint32(qL))) = Lu | Lv<<(uint(base.I64_extend_i32_u(hv&qM))%64)
	qN = l7 + int32(uint32(ci)>>(uint(qK)%32))
	Lw = int64(*(*uint8)(unsafe.Add(a, uint32(qN))))
	*(*int64)(unsafe.Add(a, uint32(qN))) = Lw | base.I64_extend_i32_u(l-6210)<<(uint(base.I64_extend_i32_u(ci&qM))%64)
	Ex = *(*int32)(unsafe.Add(a, uint32(l0)+1400))
	*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = Ex + 1
	hx = ci + 14
	goto bJ
bE:
	EB = *(*int32)(unsafe.Add(a, uint32(l6)))
	qV = 98304
	if uint32(qV) <= uint32(aO) {
		goto cy
	}
	R = aO
cz:
	hB = *(*int32)(unsafe.Add(a, uint32(l6)))
	hC = hB + 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = hC
	hD = 3
	qW = l7 + int32(uint32(hB)>>(uint(hD)%32))
	LC = int64(*(*uint8)(unsafe.Add(a, uint32(qW))))
	*(*int64)(unsafe.Add(a, uint32(qW))) = LC
	cm = hB + hD
	*(*int32)(unsafe.Add(a, uint32(l6))) = cm
	qX = l7 + int32(uint32(hC)>>(uint(hD)%32))
	LD = int64(*(*uint8)(unsafe.Add(a, uint32(qX))))
	if uint32(R) < 1048577 {
		goto cA
	}
	qY = 6
cB:
	if uint32(R) < 65537 {
		goto cC
	}
	hE = qY
cD:
	hF = 7
	*(*int64)(unsafe.Add(a, uint32(qX))) = LD | base.I64_extend_i32_u(hE-4)<<(uint(base.I64_extend_i32_u(hC&hF))%64)
	cn = cm + hE<<2
	*(*int32)(unsafe.Add(a, uint32(l6))) = cn
	qZ = 3
	q0 = l7 + int32(uint32(cm)>>(uint(qZ)%32))
	LE = int64(*(*uint8)(unsafe.Add(a, uint32(q0))))
	q1 = 1
	*(*int64)(unsafe.Add(a, uint32(q0))) = LE | base.I64_extend_i32_u(R-q1)<<(uint(base.I64_extend_i32_u(cm&hF))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = cn + q1
	q2 = l7 + int32(uint32(cn)>>(uint(qZ)%32))
	LF = int64(*(*uint8)(unsafe.Add(a, uint32(q2))))
	*(*int64)(unsafe.Add(a, uint32(q2))) = LF | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(cn&hF))%64)
	q3 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = q3 + 13
	q4 = l7 + int32(uint32(q3)>>3)
	LG = int64(*(*uint8)(unsafe.Add(a, uint32(q4))))
	*(*int64)(unsafe.Add(a, uint32(q4))) = LG
	hG = 0
	ar = l0 + 6284
	base.MemoryFill(m, ar, hG, int32(1024))
	if 32768 <= uint32(R) {
		goto cE
	}
	cp = hG
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == cp {
		goto cG
	}
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(cl+cp))))
	ra = ar + EE<<2
	EF = *(*int32)(unsafe.Add(a, uint32(ra)))
	rb = 1
	*(*int32)(unsafe.Add(a, uint32(ra))) = EF + rb
	cp = cp + rb
	goto cF
cy:
	R = qV
	goto cz
cA:
	qY = 5
	goto cB
cC:
	hE = 4
	goto cD
cH:
	m.StepsLeft = b - 1
	Fn1708(m, l0, l6, l7)
	a = m.M
	b = m.StepsLeft
	oc = EI
	ae = cl
	od = aO
	f9 = R
	ai = EB
	goto bh
Q:
	m.StepsLeft = b - 1
	Fn1676(m, l0+2180, ar, hL, 8, l0, aD, l6, l7)
	a = m.M
	b = m.StepsLeft
	rh = 0
	cs = rh
	ct = rh
	hM = ar
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct != 256 {
		goto cJ
	}
	EI = base.I32_div_u_s(cs*125, hL)
	goto cH
cK:
	EG = base.I32_div_u_s(R+28, int32(29))
	hJ = EG
	cr = 0
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cr == 1024 {
		hL = hJ
		goto Q
	}
	rc = cr + ar
	rd = 11
	hK = *(*int32)(unsafe.Add(a, uint32(rc)))
	if uint32(rd) <= uint32(hK) {
		goto cM
	}
	re = hK
cN:
	rf = 1
	rg = re<<(uint(rf)%32) | rf
	*(*int32)(unsafe.Add(a, uint32(rc))) = rg + hK
	hJ = hJ + rg
	cr = cr + 4
	goto cL
cE:
	co = hG
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(co) {
		goto cK
	}
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(cl+co))))
	q5 = ar + EC<<2
	ED = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q5))) = ED + 1
	co = co + 29
	goto cO
cG:
	hH = R
	cq = 0
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq == 1024 {
		hL = hH
		goto Q
	}
	q6 = cq + ar
	q7 = 11
	hI = *(*int32)(unsafe.Add(a, uint32(q6)))
	if uint32(q7) <= uint32(hI) {
		goto cQ
	}
	q8 = hI
cR:
	q9 = q8 << 1
	*(*int32)(unsafe.Add(a, uint32(q6))) = q9 + hI
	hH = hH + q9
	cq = cq + 4
	goto cP
cQ:
	q8 = q7
	goto cR
cM:
	re = rd
	goto cN
cJ:
	ri = *(*int32)(unsafe.Add(a, uint32(hM)))
	if ri != 0 {
		goto cS
	}
	rj = cs
cT:
	cs = rj
	ct = ct + 1
	hM = hM + 4
	goto cI
cS:
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ct))))
	rj = ri*EH + cs
	goto cT
bC:
	rk = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2176)) = rk
	*(*uint8)(unsafe.Add(a, uint32(l0)+1664)) = uint8(rk)
	m.StepsLeft = b - 1
	Fn1708(m, l0, nQ, fY)
	a = m.M
	b = m.StepsLeft
	goto bD
aW:
	S = rl
	goto aX
aY:
	ro = 5
	goto aZ
a0:
	hQ = 4
	goto a1
cU:
	cC = 0
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(rv)))
	if uint32(cC+7) < uint32(h0) {
		goto cW
	}
	rO = 3
	LO = int64(*(*uint8)(unsafe.Add(a, uint32(hS+int32(uint32(h0)>>(uint(rO)%32))))))
	h2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	rP = 7
	*(*int32)(unsafe.Add(a, uint32(l6))) = h2 + h0&rP
	rQ = l7 + int32(uint32(h2)>>(uint(rO)%32))
	LP = int64(*(*uint8)(unsafe.Add(a, uint32(rQ))))
	*(*int64)(unsafe.Add(a, uint32(rQ))) = LP | LO<<(uint(base.I64_extend_i32_u(h2&rP))%64)
	n = l0 + 1152
	w = l0 + 896
	x = l0 + 768
	rR = EQ
	af = l1
	rS = l2
	h3 = S
	ak = EJ
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rT = base.B2i32(uint32(rR) < 981)
	h4 = af
	aQ = af
	cD = rS
	rU = h3
	aR = h3
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryCopy(m, n, int32(9314896), int32(512))
	T = aQ + aR
	if uint32(aR) < 16 {
		tP = h4
		goto R
	}
	rV = aR - 5
	rW = cD - 16
	if uint32(rV) < uint32(rW) {
		goto cZ
	}
	rX = rW
c0:
	h5 = aQ + rX
	aS = h4
	cE = -1
	h6 = aQ
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	LQ = *(*int64)(unsafe.Add(a, uint32(h6)+1))
	rY = 0
	rZ = rY - cE
	d = h6 + 1
	h7 = 32
	Cw = LQ
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = d + int32(uint32(h7)>>5)
	if uint32(h5) < uint32(h8) {
		tP = aS
		goto R
	}
	r0 = base.I32_wrap_i64(int64(uint64(Cw*8503243848024064) >> 53))
	LR = *(*int64)(unsafe.Add(a, uint32(h8)))
	ER = *(*int32)(unsafe.Add(a, uint32(d)))
	h9 = d + rZ
	ES = *(*int32)(unsafe.Add(a, uint32(h9)))
	if base.B2i32(ER != ES)|base.B2i32(rY <= rZ) != 0 {
		goto S
	}
	ET = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+4)))
	if ET != EU {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l4+r0<<2))) = d - l1
	cF = h9
c3:
	cG = d - cF
	if cG < 262129 {
		goto c4
	}
T:
	d = h8
	h7 = h7 + 1
	Cw = LR
	goto c2
U:
	m.StepsLeft = b - 1
	Fn1676(m, l0+2180, as, hY, 8, l0, aP, l6, l7)
	a = m.M
	b = m.StepsLeft
	rI = 0
	cA = rI
	cB = rI
	hZ = as
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cB != 256 {
		goto c6
	}
	EQ = base.I32_div_u_s(cA*125, hY)
	goto cU
c7:
	EO = base.I32_div_u_s(S+28, int32(29))
	hW = EO
	cz = 0
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz == 1024 {
		hY = hW
		goto U
	}
	rD = cz + as
	rE = 11
	hX = *(*int32)(unsafe.Add(a, uint32(rD)))
	if uint32(rE) <= uint32(hX) {
		goto c9
	}
	rF = hX
da:
	rG = 1
	rH = rF<<(uint(rG)%32) | rG
	*(*int32)(unsafe.Add(a, uint32(rD))) = rH + hX
	hW = hW + rH
	cz = cz + 4
	goto c8
a2:
	cw = hT
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S) <= uint32(cw) {
		goto c7
	}
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+cw))))
	rw = as + EK<<2
	EL = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rw))) = EL + 1
	cw = cw + 29
	goto db
a4:
	hU = S
	cy = 0
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cy == 1024 {
		hY = hU
		goto U
	}
	rx = cy + as
	ry = 11
	hV = *(*int32)(unsafe.Add(a, uint32(rx)))
	if uint32(ry) <= uint32(hV) {
		goto dd
	}
	rz = hV
de:
	rA = rz << 1
	*(*int32)(unsafe.Add(a, uint32(rx))) = rA + hV
	hU = hU + rA
	cy = cy + 4
	goto dc
dd:
	rz = ry
	goto de
c9:
	rF = rE
	goto da
c6:
	rJ = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if rJ != 0 {
		goto df
	}
	rK = cA
dg:
	cA = rK
	cB = cB + 1
	hZ = hZ + 4
	goto c5
df:
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cB))))
	rK = rJ*EP + cA
	goto dg
cW:
	rL = 3
	LM = int64(*(*uint8)(unsafe.Add(a, uint32(hS+int32(uint32(cC)>>(uint(rL)%32))))))
	h1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	rM = 8
	*(*int32)(unsafe.Add(a, uint32(l6))) = h1 + rM
	rN = l7 + int32(uint32(h1)>>(uint(rL)%32))
	LN = int64(*(*uint8)(unsafe.Add(a, uint32(rN))))
	*(*int64)(unsafe.Add(a, uint32(rN))) = LN | LM<<(uint(base.I64_extend_i32_u(h1&7))%64)
	cC = cC + rM
	goto cV
dh:
	if l3 == 0 {
		goto di
	}
dj:
	goto e
V:
	if a0 != 0 {
		goto dk
	}
	goto dh
dl:
	if uint32(T) <= uint32(al) {
		goto h
	}
	o = T - al
	if uint32(o) <= 6209 {
		goto dm
	}
	if base.B2i32(uint32(o) < uint32((al-af)*50))|rT == 0 {
		goto dn
	}
	if uint32(o) <= 22593 {
		goto do
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l6)))
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+831)))
	dn = jq + Gk
	*(*int32)(unsafe.Add(a, uint32(l6))) = dn
	ut = 3
	uu = l7 + int32(uint32(jq)>>(uint(ut)%32))
	Nc = int64(*(*uint8)(unsafe.Add(a, uint32(uu))))
	Nd = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1022)))
	uv = 7
	*(*int64)(unsafe.Add(a, uint32(uu))) = Nc | Nd<<(uint(base.I64_extend_i32_u(jq&uv))%64)
	uw = l7 + int32(uint32(dn)>>(uint(ut)%32))
	Ne = int64(*(*uint8)(unsafe.Add(a, uint32(uw))))
	*(*int64)(unsafe.Add(a, uint32(uw))) = Ne | base.I64_extend_i32_u(o-22594)<<(uint(base.I64_extend_i32_u(dn&uv))%64)
	Gl = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
	*(*int32)(unsafe.Add(a, uint32(l0)+1404)) = Gl + 1
	jr = dn + 24
dp:
	*(*int32)(unsafe.Add(a, uint32(l6))) = jr
	js = o
	do = jr
	jt = al
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if js == 0 {
		goto h
	}
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(jt))))
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ux))))
	uy = do + Gm
	*(*int32)(unsafe.Add(a, uint32(l6))) = uy
	uz = l7 + int32(uint32(do)>>3)
	Nf = int64(*(*uint8)(unsafe.Add(a, uint32(uz))))
	ju = 1
	Ng = int64(*(*uint16)(unsafe.Add(a, uint32(aP+ux<<(uint(ju)%32)))))
	*(*int64)(unsafe.Add(a, uint32(uz))) = Nf | Ng<<(uint(base.I64_extend_i32_u(do&7))%64)
	js = js - ju
	do = uy
	jt = jt + ju
	goto dq
s:
	aX = cD - aR
	if aX == 0 {
		goto t
	}
	tQ = 65536
	if uint32(tQ) <= uint32(aX) {
		goto dr
	}
	aY = aX
ds:
	i6 = aY + rU
	if 1048576 < uint32(i6) {
		goto t
	}
	tR = 0
	i7 = l0 + 6284
	base.MemoryFill(m, i7, tR, int32(1024))
	db = tR
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(db) < uint32(aY) {
		goto du
	}
	tT = aY + 42
	i8 = base.I32_div_u_s(tT, int32(43))
	if uint32(tT) <= 11007 {
		goto dv
	}
	CI = base.F64_convert_i32_u(i8)
	m.StepsLeft = b - 1
	Qx = Fn26201(m, CI)
	a = m.M
	b = m.StepsLeft
	CJ = CI
	CK = Qx
dw:
	i9 = i7
	dc = 0
	nD = base.F64_add(base.F64_mul(base.F64_add(CK, float64(0.5)), CJ), float64(200))
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dc != 256 {
		goto dy
	}
	if base.F64_ge(nD, float64(0)) == 0 {
		goto t
	}
	jb = i6 - 1
	dd = ak + 3
	aZ = 20
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aZ != 0 {
		goto dA
	}
	h4 = al
	aQ = T
	cD = aX
	rU = i6
	aR = aY
	goto cY
R:
	al = tP
	goto s
cZ:
	rX = rV
	goto c0
c4:
	r2 = 5
	ib = -2115
	ic = l0 + 898
	cH = r2
	id = l0 + 1156
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = d + cH
	if uint32(d+(T-d)-4) < uint32(r3) {
		goto W
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(r3)))
	E1 = *(*int32)(unsafe.Add(a, uint32(cH+cF)))
	if E0 != E1 {
		goto W
	}
	r4 = 4
	ib = ib + r4
	ic = ic + 8
	cH = cH + r4
	id = id + 16
	goto dB
S:
	r1 = l4 + r0<<2
	EV = *(*int32)(unsafe.Add(a, uint32(r1)))
	*(*int32)(unsafe.Add(a, uint32(r1))) = d - l1
	EW = *(*int32)(unsafe.Add(a, uint32(d)))
	ia = l1 + EV
	EX = *(*int32)(unsafe.Add(a, uint32(ia)))
	if EW != EX {
		goto T
	}
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+4)))
	if EY != EZ {
		goto T
	}
	cF = ia
	goto c3
dC:
	H = ib
	ie = ic
	cI = id
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = d + H + 2120
	if uint32(T) <= uint32(r5) {
		goto X
	}
	r6 = 2115
	E2 = int32(*(*uint8)(unsafe.Add(a, uint32(H+(cF+r2)+r6))))
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(H+(d+5)+r6))))
	if E2 != E3 {
		goto X
	}
	H = H + 1
	ie = ie + 2
	cI = cI + 4
	goto dD
W:
	goto dC
dE:
	y = d - aS
	if uint32(y) <= 6209 {
		goto dF
	}
	if base.B2i32(uint32(y) < uint32((aS-af)*50))|rT == 0 {
		goto dG
	}
	if uint32(y) <= 22593 {
		goto dH
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l6)))
	Fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+831)))
	cQ = iq + Fj
	*(*int32)(unsafe.Add(a, uint32(l6))) = cQ
	sC = 3
	sD = l7 + int32(uint32(iq)>>(uint(sC)%32))
	Me = int64(*(*uint8)(unsafe.Add(a, uint32(sD))))
	Mf = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1022)))
	sE = 7
	*(*int64)(unsafe.Add(a, uint32(sD))) = Me | Mf<<(uint(base.I64_extend_i32_u(iq&sE))%64)
	sF = l7 + int32(uint32(cQ)>>(uint(sC)%32))
	Mg = int64(*(*uint8)(unsafe.Add(a, uint32(sF))))
	*(*int64)(unsafe.Add(a, uint32(sF))) = Mg | base.I64_extend_i32_u(y-22594)<<(uint(base.I64_extend_i32_u(cQ&sE))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = cQ + 24
	Fk = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
	*(*int32)(unsafe.Add(a, uint32(l0)+1404)) = Fk + 1
b:
	aT = H + 2120
	sG = d + aT
	ir = aS
	is = y
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if is != 0 {
		goto dJ
	}
	if cE == cG {
		goto dK
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l6)))
	ix = 3
	iy = cG + ix
	sK = base.I32_clz(iy) ^ 31
	aU = 1
	iz = sK - aU
	sL = int32(uint32(iy)>>(uint(iz)%32)) & aU
	iA = sK<<(uint(aU)%32) | sL + 76
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(x+iA))))
	cR = iw + Fo
	*(*int32)(unsafe.Add(a, uint32(l6))) = cR
	sM = l7 + int32(uint32(iw)>>(uint(ix)%32))
	Ml = int64(*(*uint8)(unsafe.Add(a, uint32(sM))))
	Mm = int64(*(*uint16)(unsafe.Add(a, uint32(w+iA<<(uint(aU)%32)))))
	sN = 7
	*(*int64)(unsafe.Add(a, uint32(sM))) = Ml | Mm<<(uint(base.I64_extend_i32_u(iw&sN))%64)
	sO = l7 + int32(uint32(cR)>>(uint(ix)%32))
	Mn = int64(*(*uint8)(unsafe.Add(a, uint32(sO))))
	sP = 2
	*(*int64)(unsafe.Add(a, uint32(sO))) = Mn | base.I64_extend_i32_u(iy-(sL|sP)<<(uint(iz)%32))<<(uint(base.I64_extend_i32_u(cR&sN))%64)
	sQ = n + iA<<(uint(sP)%32)
	Fp = *(*int32)(unsafe.Add(a, uint32(sQ)))
	*(*int32)(unsafe.Add(a, uint32(sQ))) = Fp + aU
	sR = cG
	h = iz + cR
dL:
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	if uint32(aT) <= 11 {
		goto dM
	}
	if uint32(aT) <= 71 {
		goto dN
	}
	if uint32(aT) <= 135 {
		goto dO
	}
	if uint32(aT) <= 2119 {
		goto dP
	}
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+807)))
	cZ = h + FC
	*(*int32)(unsafe.Add(a, uint32(l6))) = cZ
	iM = 3
	ta = l7 + int32(uint32(h)>>(uint(iM)%32))
	MD = int64(*(*uint8)(unsafe.Add(a, uint32(ta))))
	ME = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+974)))
	tb = 7
	*(*int64)(unsafe.Add(a, uint32(ta))) = MD | ME<<(uint(base.I64_extend_i32_u(h&tb))%64)
	tc = l7 + int32(uint32(cZ)>>(uint(iM)%32))
	MF = int64(*(*uint8)(unsafe.Add(a, uint32(tc))))
	Cx = base.I64_extend_i32_u(cZ & tb)
	*(*int64)(unsafe.Add(a, uint32(tc))) = MF | base.I64_extend_i32_u(H)<<(uint(Cx)%64)
	iN = cZ + 24
	*(*int32)(unsafe.Add(a, uint32(l6))) = iN
	FD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	td = l7 + int32(uint32(iN)>>(uint(iM)%32))
	MG = int64(*(*uint8)(unsafe.Add(a, uint32(td))))
	MH = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(td))) = MG | MH<<(uint(Cx)%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = FD + iN
	FE = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	te = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = FE + te
	FF = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = FF + te
i:
	if uint32(h5) <= uint32(sG) {
		al = r5
		goto s
	}
	tf = sR
	I = sG
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tg = 3
	fK = *(*int64)(unsafe.Add(a, uint32(I-tg)))
	fL = 8503243848024064
	fM = 53
	aV = 2
	c0 = I - l1
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(fK*fL)>>(uint(fM)%64)))<<(uint(aV)%32)))) = c0 - tg
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(int64(uint64(fK)>>8)*fL)>>(uint(fM)%64)))<<(uint(aV)%32)))) = c0 - aV
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(int64(uint64(fK)>>16)*fL)>>(uint(fM)%64)))<<(uint(aV)%32)))) = c0 - 1
	th = l4 + base.I32_wrap_i64(int64(uint64(int64(uint64(fK)>>24)*fL)>>(uint(fM)%64)))<<(uint(aV)%32)
	FG = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(th))) = c0
	FH = *(*int32)(unsafe.Add(a, uint32(I)))
	c1 = l1 + FG
	FI = *(*int32)(unsafe.Add(a, uint32(c1)))
	if FH != FI {
		goto u
	}
	FJ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+4)))
	if FJ != FK {
		goto u
	}
	ti = 5
	tj = I + ti
	tk = c1 + ti
	iO = -2113
	iP = l0 + 1228
	iQ = l0 + 934
	c2 = 0
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = c2 + tj
	if uint32(T-4) < uint32(tl) {
		goto Y
	}
	FL = *(*int32)(unsafe.Add(a, uint32(tl)))
	FM = *(*int32)(unsafe.Add(a, uint32(c2+tk)))
	if FL != FM {
		goto Y
	}
	tm = 4
	iO = iO + tm
	iP = iP + 16
	iQ = iQ + 8
	c2 = c2 + tm
	goto dR
X:
	goto dE
dF:
	if uint32(y) <= 5 {
		goto dS
	}
	if uint32(y) <= 129 {
		goto dT
	}
	if uint32(y) <= 2113 {
		goto dU
	}
	io = *(*int32)(unsafe.Add(a, uint32(l6)))
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+829)))
	cN = io + Fa
	*(*int32)(unsafe.Add(a, uint32(l6))) = cN
	so = 3
	sp = l7 + int32(uint32(io)>>(uint(so)%32))
	L0 = int64(*(*uint8)(unsafe.Add(a, uint32(sp))))
	L3 = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1018)))
	sq = 7
	*(*int64)(unsafe.Add(a, uint32(sp))) = L0 | L3<<(uint(base.I64_extend_i32_u(io&sq))%64)
	sr = l7 + int32(uint32(cN)>>(uint(so)%32))
	Ma = int64(*(*uint8)(unsafe.Add(a, uint32(sr))))
	*(*int64)(unsafe.Add(a, uint32(sr))) = Ma | base.I64_extend_i32_u(y-2114)<<(uint(base.I64_extend_i32_u(cN&sq))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = cN + 12
	Fb = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
	*(*int32)(unsafe.Add(a, uint32(l0)+1396)) = Fb + 1
	goto b
dS:
	ig = y | 40
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(x+ig))))
	ih = *(*int32)(unsafe.Add(a, uint32(l6)))
	r7 = l7 + int32(uint32(ih)>>3)
	LS = int64(*(*uint8)(unsafe.Add(a, uint32(r7))))
	r8 = 1
	LT = int64(*(*uint16)(unsafe.Add(a, uint32(w+ig<<(uint(r8)%32)))))
	*(*int64)(unsafe.Add(a, uint32(r7))) = LS | LT<<(uint(base.I64_extend_i32_u(ih&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ih + E4
	r9 = n + ig<<2
	E5 = *(*int32)(unsafe.Add(a, uint32(r9)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = E5 + r8
	goto b
dT:
	ii = *(*int32)(unsafe.Add(a, uint32(l6)))
	sa = 2
	ij = y - sa
	cJ = 1
	cK = base.I32_clz(ij) ^ 31 - cJ
	sb = int32(uint32(ij) >> (uint(cK) % 32))
	ik = sb + cK<<(uint(cJ)%32) + 42
	E6 = int32(*(*uint8)(unsafe.Add(a, uint32(x+ik))))
	cL = ii + E6
	*(*int32)(unsafe.Add(a, uint32(l6))) = cL
	sc = 3
	sd = l7 + int32(uint32(ii)>>(uint(sc)%32))
	LU = int64(*(*uint8)(unsafe.Add(a, uint32(sd))))
	LV = int64(*(*uint16)(unsafe.Add(a, uint32(w+ik<<(uint(cJ)%32)))))
	se = 7
	*(*int64)(unsafe.Add(a, uint32(sd))) = LU | LV<<(uint(base.I64_extend_i32_u(ii&se))%64)
	sf = l7 + int32(uint32(cL)>>(uint(sc)%32))
	LW = int64(*(*uint8)(unsafe.Add(a, uint32(sf))))
	*(*int64)(unsafe.Add(a, uint32(sf))) = LW | base.I64_extend_i32_u(ij-sb<<(uint(cK)%32))<<(uint(base.I64_extend_i32_u(cL&se))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = cL + cK
	sg = n + ik<<(uint(sa)%32)
	E7 = *(*int32)(unsafe.Add(a, uint32(sg)))
	*(*int32)(unsafe.Add(a, uint32(sg))) = E7 + cJ
	goto b
dU:
	il = *(*int32)(unsafe.Add(a, uint32(l6)))
	sh = y - 66
	im = base.I32_clz(sh) ^ 31
	in = im + 50
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(x+in))))
	cM = il + E8
	*(*int32)(unsafe.Add(a, uint32(l6))) = cM
	si = 3
	sj = l7 + int32(uint32(il)>>(uint(si)%32))
	LX = int64(*(*uint8)(unsafe.Add(a, uint32(sj))))
	sk = 1
	LY = int64(*(*uint16)(unsafe.Add(a, uint32(w+in<<(uint(sk)%32)))))
	sl = 7
	*(*int64)(unsafe.Add(a, uint32(sj))) = LX | LY<<(uint(base.I64_extend_i32_u(il&sl))%64)
	sm = l7 + int32(uint32(cM)>>(uint(si)%32))
	LZ = int64(*(*uint8)(unsafe.Add(a, uint32(sm))))
	*(*int64)(unsafe.Add(a, uint32(sm))) = LZ | base.I64_extend_i32_u(int32(int64(int32(-1)<<(uint(im)%32))+int64(sh)))<<(uint(base.I64_extend_i32_u(cM&sl))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = im + cM
	sn = n + in<<2
	E9 = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sn))) = E9 + sk
	goto b
dG:
	ss = l7 + int32(uint32(ak)>>3)
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(ss))))
	st = -1
	su = 7
	Fd = Fc & int32(int64(st<<(uint(ak&su)%32))^int64(st))
	*(*uint8)(unsafe.Add(a, uint32(ss))) = uint8(Fd)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ak
	cO = d - af
	m.StepsLeft = b - 1
	Fn1704(m, cO, 1, l6, l7)
	a = m.M
	b = m.StepsLeft
	Fe = *(*int32)(unsafe.Add(a, uint32(l6)))
	sv = Fe + su
	*(*int32)(unsafe.Add(a, uint32(l6))) = sv & -8
	if cO != 0 {
		goto dV
	}
dW:
	Ff = *(*int32)(unsafe.Add(a, uint32(l6)))
	sw = 3
	sx = Ff + cO<<(uint(sw)%32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = sx
	Fg = 0
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(sx)>>(uint(sw)%32))))) = uint8(Fg)
	dp = d
	a0 = aQ + cD - d
	goto V
dV:
	base.MemoryCopy(m, l7+int32(uint32(sv)>>3), af, cO)
	goto dW
dH:
	ip = *(*int32)(unsafe.Add(a, uint32(l6)))
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+830)))
	cP = ip + Fh
	*(*int32)(unsafe.Add(a, uint32(l6))) = cP
	sy = 3
	sz = l7 + int32(uint32(ip)>>(uint(sy)%32))
	Mb = int64(*(*uint8)(unsafe.Add(a, uint32(sz))))
	Mc = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1020)))
	sA = 7
	*(*int64)(unsafe.Add(a, uint32(sz))) = Mb | Mc<<(uint(base.I64_extend_i32_u(ip&sA))%64)
	sB = l7 + int32(uint32(cP)>>(uint(sy)%32))
	Md = int64(*(*uint8)(unsafe.Add(a, uint32(sB))))
	*(*int64)(unsafe.Add(a, uint32(sB))) = Md | base.I64_extend_i32_u(y-6210)<<(uint(base.I64_extend_i32_u(cP&sA))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = cP + 14
	Fi = *(*int32)(unsafe.Add(a, uint32(l0)+1400))
	*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = Fi + 1
	goto b
dJ:
	it = *(*int32)(unsafe.Add(a, uint32(l6)))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	Fl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+sH))))
	*(*int32)(unsafe.Add(a, uint32(l6))) = it + Fl
	sI = l7 + int32(uint32(it)>>3)
	Mh = int64(*(*uint8)(unsafe.Add(a, uint32(sI))))
	iu = 1
	Mi = int64(*(*uint16)(unsafe.Add(a, uint32(aP+sH<<(uint(iu)%32)))))
	*(*int64)(unsafe.Add(a, uint32(sI))) = Mh | Mi<<(uint(base.I64_extend_i32_u(it&7))%64)
	ir = ir + iu
	is = is - iu
	goto dI
dK:
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	iv = *(*int32)(unsafe.Add(a, uint32(l6)))
	sJ = l7 + int32(uint32(iv)>>3)
	Mj = int64(*(*uint8)(unsafe.Add(a, uint32(sJ))))
	Mk = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(sJ))) = Mj | Mk<<(uint(base.I64_extend_i32_u(iv&7))%64)
	Fn = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = Fn + 1
	sR = cE
	h = Fm + iv
	goto dL
dM:
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+H+2884))))
	sS = l7 + int32(uint32(h)>>3)
	Mo = int64(*(*uint8)(unsafe.Add(a, uint32(sS))))
	Mp = int64(*(*uint16)(unsafe.Add(a, uint32(ie))))
	*(*int64)(unsafe.Add(a, uint32(sS))) = Mo | Mp<<(uint(base.I64_extend_i32_u(h&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = Fq + h
	Fr = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = Fr + 1
	goto i
dN:
	iB = H + 2112
	cS = 1
	cT = base.I32_clz(iB) ^ 31 - cS
	sT = int32(uint32(iB) >> (uint(cT) % 32))
	iC = sT + cT<<(uint(cS)%32) + 4
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(x+iC))))
	cU = h + Fs
	*(*int32)(unsafe.Add(a, uint32(l6))) = cU
	sU = 3
	sV = l7 + int32(uint32(h)>>(uint(sU)%32))
	Mq = int64(*(*uint8)(unsafe.Add(a, uint32(sV))))
	Mr = int64(*(*uint16)(unsafe.Add(a, uint32(w+iC<<(uint(cS)%32)))))
	sW = 7
	*(*int64)(unsafe.Add(a, uint32(sV))) = Mq | Mr<<(uint(base.I64_extend_i32_u(h&sW))%64)
	sX = l7 + int32(uint32(cU)>>(uint(sU)%32))
	Ms = int64(*(*uint8)(unsafe.Add(a, uint32(sX))))
	*(*int64)(unsafe.Add(a, uint32(sX))) = Ms | base.I64_extend_i32_u(iB-sT<<(uint(cT)%32))<<(uint(base.I64_extend_i32_u(cU&sW))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = cT + cU
	sY = n + iC<<2
	Ft = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sY))) = Ft + cS
	goto i
dO:
	sZ = H + 2112
	s0 = 5
	iD = int32(uint32(sZ)>>(uint(s0)%32)) + 30
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(x+iD))))
	cV = h + Fu
	*(*int32)(unsafe.Add(a, uint32(l6))) = cV
	iE = 3
	s1 = l7 + int32(uint32(h)>>(uint(iE)%32))
	Mt = int64(*(*uint8)(unsafe.Add(a, uint32(s1))))
	iF = 1
	Mu = int64(*(*uint16)(unsafe.Add(a, uint32(w+iD<<(uint(iF)%32)))))
	iG = 7
	*(*int64)(unsafe.Add(a, uint32(s1))) = Mt | Mu<<(uint(base.I64_extend_i32_u(h&iG))%64)
	s2 = l7 + int32(uint32(cV)>>(uint(iE)%32))
	Mv = int64(*(*uint8)(unsafe.Add(a, uint32(s2))))
	*(*int64)(unsafe.Add(a, uint32(s2))) = Mv | base.I64_extend_i32_u(sZ&31)<<(uint(base.I64_extend_i32_u(cV&iG))%64)
	cW = cV + s0
	*(*int32)(unsafe.Add(a, uint32(l6))) = cW
	Fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	s3 = l7 + int32(uint32(cW)>>(uint(iE)%32))
	Mw = int64(*(*uint8)(unsafe.Add(a, uint32(s3))))
	Mx = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(s3))) = Mw | Mx<<(uint(base.I64_extend_i32_u(cW&iG))%64)
	s4 = n + iD<<2
	Fw = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = Fw + iF
	*(*int32)(unsafe.Add(a, uint32(l6))) = Fv + cW
	Fx = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = Fx + iF
	goto i
dP:
	s5 = H + 2048
	iH = base.I32_clz(s5) ^ 31
	iI = iH + 28
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(x+iI))))
	cX = h + Fy
	*(*int32)(unsafe.Add(a, uint32(l6))) = cX
	iJ = 3
	s6 = l7 + int32(uint32(h)>>(uint(iJ)%32))
	My = int64(*(*uint8)(unsafe.Add(a, uint32(s6))))
	iK = 1
	Mz = int64(*(*uint16)(unsafe.Add(a, uint32(w+iI<<(uint(iK)%32)))))
	iL = 7
	*(*int64)(unsafe.Add(a, uint32(s6))) = My | Mz<<(uint(base.I64_extend_i32_u(h&iL))%64)
	s7 = l7 + int32(uint32(cX)>>(uint(iJ)%32))
	MA = int64(*(*uint8)(unsafe.Add(a, uint32(s7))))
	*(*int64)(unsafe.Add(a, uint32(s7))) = MA | base.I64_extend_i32_u(int32(int64(s5)+int64(int32(-1)<<(uint(iH)%32))))<<(uint(base.I64_extend_i32_u(cX&iL))%64)
	cY = iH + cX
	*(*int32)(unsafe.Add(a, uint32(l6))) = cY
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	s8 = l7 + int32(uint32(cY)>>(uint(iJ)%32))
	MB = int64(*(*uint8)(unsafe.Add(a, uint32(s8))))
	MC = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(s8))) = MB | MC<<(uint(base.I64_extend_i32_u(cY&iL))%64)
	s9 = n + iI<<2
	FA = *(*int32)(unsafe.Add(a, uint32(s9)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = FA + iK
	*(*int32)(unsafe.Add(a, uint32(l6))) = Fz + cY
	FB = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = FB + iK
	goto i
dX:
	aS = I
	cE = tf
	h6 = I
	goto c1
u:
	goto dX
dY:
	U = iO
	c3 = iP
	iR = iQ
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tn = U + I + 2118
	if uint32(T) <= uint32(tn) {
		goto Z
	}
	to = 2113
	FN = int32(*(*uint8)(unsafe.Add(a, uint32(U+tk+to))))
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(U+tj+to))))
	if FN != FO {
		goto Z
	}
	U = U + 1
	c3 = c3 + 4
	iR = iR + 2
	goto dZ
Y:
	goto dY
d0:
	iS = I - c1
	if 262128 < iS {
		goto u
	}
	c4 = U + 2118
	tp = c4 + I
	if uint32(c4) <= 9 {
		goto d1
	}
	if uint32(c4) <= 133 {
		goto d2
	}
	if uint32(c4) <= 2117 {
		goto d3
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	FV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+807)))
	c9 = i0 + FV
	*(*int32)(unsafe.Add(a, uint32(l6))) = c9
	tE = 3
	tF = l7 + int32(uint32(i0)>>(uint(tE)%32))
	MQ = int64(*(*uint8)(unsafe.Add(a, uint32(tF))))
	MR = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+974)))
	tG = 7
	*(*int64)(unsafe.Add(a, uint32(tF))) = MQ | MR<<(uint(base.I64_extend_i32_u(i0&tG))%64)
	tH = l7 + int32(uint32(c9)>>(uint(tE)%32))
	MS = int64(*(*uint8)(unsafe.Add(a, uint32(tH))))
	*(*int64)(unsafe.Add(a, uint32(tH))) = MS | base.I64_extend_i32_u(U)<<(uint(base.I64_extend_i32_u(c9&tG))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = c9 + 24
	FW = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = FW + 1
v:
	i1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	i2 = 3
	i3 = iS + i2
	tI = base.I32_clz(i3) ^ 31
	aW = 1
	i4 = tI - aW
	tJ = int32(uint32(i3)>>(uint(i4)%32)) & aW
	i5 = tI<<(uint(aW)%32) | tJ + 76
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(x+i5))))
	da = i1 + FX
	*(*int32)(unsafe.Add(a, uint32(l6))) = da
	tK = l7 + int32(uint32(i1)>>(uint(i2)%32))
	MT = int64(*(*uint8)(unsafe.Add(a, uint32(tK))))
	MU = int64(*(*uint16)(unsafe.Add(a, uint32(w+i5<<(uint(aW)%32)))))
	tL = 7
	*(*int64)(unsafe.Add(a, uint32(tK))) = MT | MU<<(uint(base.I64_extend_i32_u(i1&tL))%64)
	tM = l7 + int32(uint32(da)>>(uint(i2)%32))
	MV = int64(*(*uint8)(unsafe.Add(a, uint32(tM))))
	tN = 2
	*(*int64)(unsafe.Add(a, uint32(tM))) = MV | base.I64_extend_i32_u(i3-(tJ|tN)<<(uint(i4)%32))<<(uint(base.I64_extend_i32_u(da&tL))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = i4 + da
	tO = n + i5<<(uint(tN)%32)
	FY = *(*int32)(unsafe.Add(a, uint32(tO)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = FY + aW
	if uint32(tp) < uint32(h5) {
		tf = iS
		I = tp
		goto dQ
	}
	al = tn
	goto s
Z:
	goto d0
d1:
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(U+l0+2900))))
	iT = *(*int32)(unsafe.Add(a, uint32(l6)))
	tq = l7 + int32(uint32(iT)>>3)
	MI = int64(*(*uint8)(unsafe.Add(a, uint32(tq))))
	MJ = int64(*(*uint16)(unsafe.Add(a, uint32(iR))))
	*(*int64)(unsafe.Add(a, uint32(tq))) = MI | MJ<<(uint(base.I64_extend_i32_u(iT&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = FP + iT
	FQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = FQ + 1
	goto v
d2:
	iU = *(*int32)(unsafe.Add(a, uint32(l6)))
	iV = U + 2112
	c5 = 1
	c6 = base.I32_clz(iV) ^ 31 - c5
	tr = int32(uint32(iV) >> (uint(c6) % 32))
	iW = tr + c6<<(uint(c5)%32) + 20
	FR = int32(*(*uint8)(unsafe.Add(a, uint32(x+iW))))
	c7 = iU + FR
	*(*int32)(unsafe.Add(a, uint32(l6))) = c7
	ts = 3
	tt = l7 + int32(uint32(iU)>>(uint(ts)%32))
	MK = int64(*(*uint8)(unsafe.Add(a, uint32(tt))))
	ML = int64(*(*uint16)(unsafe.Add(a, uint32(w+iW<<(uint(c5)%32)))))
	tu = 7
	*(*int64)(unsafe.Add(a, uint32(tt))) = MK | ML<<(uint(base.I64_extend_i32_u(iU&tu))%64)
	tv = l7 + int32(uint32(c7)>>(uint(ts)%32))
	MM = int64(*(*uint8)(unsafe.Add(a, uint32(tv))))
	*(*int64)(unsafe.Add(a, uint32(tv))) = MM | base.I64_extend_i32_u(iV-tr<<(uint(c6)%32))<<(uint(base.I64_extend_i32_u(c7&tu))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = c7 + c6
	tw = n + iW<<2
	FS = *(*int32)(unsafe.Add(a, uint32(tw)))
	*(*int32)(unsafe.Add(a, uint32(tw))) = FS + c5
	goto v
d3:
	iX = *(*int32)(unsafe.Add(a, uint32(l6)))
	tx = U + 2048
	iY = base.I32_clz(tx) ^ 31
	iZ = iY + 28
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(x+iZ))))
	c8 = iX + FT
	*(*int32)(unsafe.Add(a, uint32(l6))) = c8
	ty = 3
	tz = l7 + int32(uint32(iX)>>(uint(ty)%32))
	MN = int64(*(*uint8)(unsafe.Add(a, uint32(tz))))
	tA = 1
	MO = int64(*(*uint16)(unsafe.Add(a, uint32(w+iZ<<(uint(tA)%32)))))
	tB = 7
	*(*int64)(unsafe.Add(a, uint32(tz))) = MN | MO<<(uint(base.I64_extend_i32_u(iX&tB))%64)
	tC = l7 + int32(uint32(c8)>>(uint(ty)%32))
	MP = int64(*(*uint8)(unsafe.Add(a, uint32(tC))))
	*(*int64)(unsafe.Add(a, uint32(tC))) = MP | base.I64_extend_i32_u(int32(int64(tx)+int64(int32(-1)<<(uint(iY)%32))))<<(uint(base.I64_extend_i32_u(c8&tB))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = iY + c8
	tD = n + iZ<<2
	FU = *(*int32)(unsafe.Add(a, uint32(tD)))
	*(*int32)(unsafe.Add(a, uint32(tD))) = FU + tA
	goto v
t:
	goto dl
dr:
	aY = tQ
	goto ds
du:
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(T+db))))
	tS = i7 + FZ<<2
	F0 = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = F0 + 1
	db = db + 43
	goto dt
dv:
	Qw = *(*float64)(unsafe.Add(a, uint32(i8<<3)+uint32(_consts[0])))
	CJ = base.F64_convert_i32_u(i8)
	CK = Qw
	goto dw
dy:
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dc))))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	CL = base.F64_convert_i32_u(ja)
	if uint32(ja) <= 255 {
		goto d4
	}
	m.StepsLeft = b - 1
	Qz = Fn26201(m, CL)
	a = m.M
	b = m.StepsLeft
	CM = Qz
d5:
	i9 = i9 + 4
	dc = dc + 1
	nD = base.F64_sub(nD, base.F64_mul(base.F64_add(CM, base.F64_convert_i32_u(F1)), CL))
	goto dx
d4:
	Qy = *(*float64)(unsafe.Add(a, uint32(ja<<3)+uint32(_consts[0])))
	CM = Qy
	goto d5
dA:
	tU = l7 + int32(uint32(dd)>>3)
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(tU))))
	de = dd & 7
	tV = 8 - de
	if uint32(aZ) < uint32(tV) {
		goto d6
	}
	az = tV
d7:
	df = -1
	F3 = int32(int64(F2&int32(int64(int32(-1)<<(uint(az+de)%32))|int64(int32(int64(df<<(uint(de)%32))^int64(df))))) | int64(jb&int32(int64(df<<(uint(az)%32))^int64(df))<<(uint(de)%32)))
	*(*uint8)(unsafe.Add(a, uint32(tU))) = uint8(F3)
	jb = int32(uint32(jb) >> (uint(az) % 32))
	dd = dd + az
	aZ = aZ - az
	goto dz
d6:
	az = aZ
	goto d7
h:
	dp = T
	a0 = aX
	goto V
dm:
	if uint32(o) <= 5 {
		goto d8
	}
	if uint32(o) <= 129 {
		goto d9
	}
	if uint32(o) <= 2113 {
		goto ea
	}
	jk = *(*int32)(unsafe.Add(a, uint32(l6)))
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+829)))
	dk = jk + Ga
	*(*int32)(unsafe.Add(a, uint32(l6))) = dk
	ud = 3
	ue = l7 + int32(uint32(jk)>>(uint(ud)%32))
	M4 = int64(*(*uint8)(unsafe.Add(a, uint32(ue))))
	M5 = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1018)))
	uf = 7
	*(*int64)(unsafe.Add(a, uint32(ue))) = M4 | M5<<(uint(base.I64_extend_i32_u(jk&uf))%64)
	ug = l7 + int32(uint32(dk)>>(uint(ud)%32))
	M6 = int64(*(*uint8)(unsafe.Add(a, uint32(ug))))
	*(*int64)(unsafe.Add(a, uint32(ug))) = M6 | base.I64_extend_i32_u(o-2114)<<(uint(base.I64_extend_i32_u(dk&uf))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = dk + 12
	Gb = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
	*(*int32)(unsafe.Add(a, uint32(l0)+1396)) = Gb + 1
w:
	jl = o
	jm = al
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jl == 0 {
		goto h
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l6)))
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+uh))))
	*(*int32)(unsafe.Add(a, uint32(l6))) = jn + Gc
	ui = l7 + int32(uint32(jn)>>3)
	M7 = int64(*(*uint8)(unsafe.Add(a, uint32(ui))))
	jo = 1
	M8 = int64(*(*uint16)(unsafe.Add(a, uint32(aP+uh<<(uint(jo)%32)))))
	*(*int64)(unsafe.Add(a, uint32(ui))) = M7 | M8<<(uint(base.I64_extend_i32_u(jn&7))%64)
	jl = jl - jo
	jm = jm + jo
	goto eb
d8:
	jc = o | 40
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(x+jc))))
	jd = *(*int32)(unsafe.Add(a, uint32(l6)))
	tW = l7 + int32(uint32(jd)>>3)
	MW = int64(*(*uint8)(unsafe.Add(a, uint32(tW))))
	tX = 1
	MX = int64(*(*uint16)(unsafe.Add(a, uint32(w+jc<<(uint(tX)%32)))))
	*(*int64)(unsafe.Add(a, uint32(tW))) = MW | MX<<(uint(base.I64_extend_i32_u(jd&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = F4 + jd
	tY = n + jc<<2
	F5 = *(*int32)(unsafe.Add(a, uint32(tY)))
	*(*int32)(unsafe.Add(a, uint32(tY))) = F5 + tX
	goto w
d9:
	je = *(*int32)(unsafe.Add(a, uint32(l6)))
	tZ = 2
	jf = o - tZ
	dg = 1
	dh = base.I32_clz(jf) ^ 31 - dg
	t0 = int32(uint32(jf) >> (uint(dh) % 32))
	jg = t0 + dh<<(uint(dg)%32) + 42
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(x+jg))))
	di = je + F6
	*(*int32)(unsafe.Add(a, uint32(l6))) = di
	t1 = 3
	t2 = l7 + int32(uint32(je)>>(uint(t1)%32))
	MY = int64(*(*uint8)(unsafe.Add(a, uint32(t2))))
	MZ = int64(*(*uint16)(unsafe.Add(a, uint32(w+jg<<(uint(dg)%32)))))
	t3 = 7
	*(*int64)(unsafe.Add(a, uint32(t2))) = MY | MZ<<(uint(base.I64_extend_i32_u(je&t3))%64)
	t4 = l7 + int32(uint32(di)>>(uint(t1)%32))
	M0 = int64(*(*uint8)(unsafe.Add(a, uint32(t4))))
	*(*int64)(unsafe.Add(a, uint32(t4))) = M0 | base.I64_extend_i32_u(jf-t0<<(uint(dh)%32))<<(uint(base.I64_extend_i32_u(di&t3))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = di + dh
	t5 = n + jg<<(uint(tZ)%32)
	F7 = *(*int32)(unsafe.Add(a, uint32(t5)))
	*(*int32)(unsafe.Add(a, uint32(t5))) = F7 + dg
	goto w
ea:
	jh = *(*int32)(unsafe.Add(a, uint32(l6)))
	t6 = o - 66
	ji = base.I32_clz(t6) ^ 31
	jj = ji + 50
	F8 = int32(*(*uint8)(unsafe.Add(a, uint32(x+jj))))
	dj = jh + F8
	*(*int32)(unsafe.Add(a, uint32(l6))) = dj
	t7 = 3
	t8 = l7 + int32(uint32(jh)>>(uint(t7)%32))
	M1 = int64(*(*uint8)(unsafe.Add(a, uint32(t8))))
	t9 = 1
	M2 = int64(*(*uint16)(unsafe.Add(a, uint32(w+jj<<(uint(t9)%32)))))
	ua = 7
	*(*int64)(unsafe.Add(a, uint32(t8))) = M1 | M2<<(uint(base.I64_extend_i32_u(jh&ua))%64)
	ub = l7 + int32(uint32(dj)>>(uint(t7)%32))
	M3 = int64(*(*uint8)(unsafe.Add(a, uint32(ub))))
	*(*int64)(unsafe.Add(a, uint32(ub))) = M3 | base.I64_extend_i32_u(int32(int64(int32(-1)<<(uint(ji)%32))+int64(t6)))<<(uint(base.I64_extend_i32_u(dj&ua))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = dj + ji
	uc = n + jj<<2
	F9 = *(*int32)(unsafe.Add(a, uint32(uc)))
	*(*int32)(unsafe.Add(a, uint32(uc))) = F9 + t9
	goto w
dn:
	uj = l7 + int32(uint32(ak)>>3)
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(uj))))
	uk = -1
	ul = 7
	Ge = Gd & int32(int64(uk<<(uint(ak&ul)%32))^int64(uk))
	*(*uint8)(unsafe.Add(a, uint32(uj))) = uint8(Ge)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ak
	dl = T - af
	m.StepsLeft = b - 1
	Fn1704(m, dl, 1, l6, l7)
	a = m.M
	b = m.StepsLeft
	Gf = *(*int32)(unsafe.Add(a, uint32(l6)))
	um = Gf + ul
	*(*int32)(unsafe.Add(a, uint32(l6))) = um & -8
	if dl != 0 {
		goto ec
	}
ed:
	Gg = *(*int32)(unsafe.Add(a, uint32(l6)))
	un = 3
	uo = Gg + dl<<(uint(un)%32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = uo
	Gh = 0
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(uo)>>(uint(un)%32))))) = uint8(Gh)
	goto h
ec:
	base.MemoryCopy(m, l7+int32(uint32(um)>>3), af, dl)
	goto ed
do:
	jp = *(*int32)(unsafe.Add(a, uint32(l6)))
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+830)))
	dm = jp + Gi
	*(*int32)(unsafe.Add(a, uint32(l6))) = dm
	up = 3
	uq = l7 + int32(uint32(jp)>>(uint(up)%32))
	M9 = int64(*(*uint8)(unsafe.Add(a, uint32(uq))))
	Na = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1020)))
	ur = 7
	*(*int64)(unsafe.Add(a, uint32(uq))) = M9 | Na<<(uint(base.I64_extend_i32_u(jp&ur))%64)
	us = l7 + int32(uint32(dm)>>(uint(up)%32))
	Nb = int64(*(*uint8)(unsafe.Add(a, uint32(us))))
	*(*int64)(unsafe.Add(a, uint32(us))) = Nb | base.I64_extend_i32_u(o-6210)<<(uint(base.I64_extend_i32_u(dm&ur))%64)
	Gj = *(*int32)(unsafe.Add(a, uint32(l0)+1400))
	*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = Gj + 1
	jr = dm + 14
	goto dp
dk:
	Gn = *(*int32)(unsafe.Add(a, uint32(l6)))
	uA = 98304
	if uint32(uA) <= uint32(a0) {
		goto ee
	}
	V = a0
ef:
	jv = *(*int32)(unsafe.Add(a, uint32(l6)))
	jw = jv + 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = jw
	jx = 3
	uB = l7 + int32(uint32(jv)>>(uint(jx)%32))
	Nh = int64(*(*uint8)(unsafe.Add(a, uint32(uB))))
	*(*int64)(unsafe.Add(a, uint32(uB))) = Nh
	dq = jv + jx
	*(*int32)(unsafe.Add(a, uint32(l6))) = dq
	uC = l7 + int32(uint32(jw)>>(uint(jx)%32))
	Ni = int64(*(*uint8)(unsafe.Add(a, uint32(uC))))
	if uint32(V) < 1048577 {
		goto eg
	}
	uD = 6
eh:
	if uint32(V) < 65537 {
		goto ei
	}
	jy = uD
ej:
	jz = 7
	*(*int64)(unsafe.Add(a, uint32(uC))) = Ni | base.I64_extend_i32_u(jy-4)<<(uint(base.I64_extend_i32_u(jw&jz))%64)
	dr = dq + jy<<2
	*(*int32)(unsafe.Add(a, uint32(l6))) = dr
	uE = 3
	uF = l7 + int32(uint32(dq)>>(uint(uE)%32))
	Nj = int64(*(*uint8)(unsafe.Add(a, uint32(uF))))
	uG = 1
	*(*int64)(unsafe.Add(a, uint32(uF))) = Nj | base.I64_extend_i32_u(V-uG)<<(uint(base.I64_extend_i32_u(dq&jz))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = dr + uG
	uH = l7 + int32(uint32(dr)>>(uint(uE)%32))
	Nk = int64(*(*uint8)(unsafe.Add(a, uint32(uH))))
	*(*int64)(unsafe.Add(a, uint32(uH))) = Nk | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(dr&jz))%64)
	uI = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = uI + 13
	uJ = l7 + int32(uint32(uI)>>3)
	Nl = int64(*(*uint8)(unsafe.Add(a, uint32(uJ))))
	*(*int64)(unsafe.Add(a, uint32(uJ))) = Nl
	jA = 0
	at = l0 + 6284
	base.MemoryFill(m, at, jA, int32(1024))
	if 32768 <= uint32(V) {
		goto ek
	}
	dt = jA
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == dt {
		goto em
	}
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+dt))))
	uP = at + Gq<<2
	Gr = *(*int32)(unsafe.Add(a, uint32(uP)))
	uQ = 1
	*(*int32)(unsafe.Add(a, uint32(uP))) = Gr + uQ
	dt = dt + uQ
	goto el
ee:
	V = uA
	goto ef
eg:
	uD = 5
	goto eh
ei:
	jy = 4
	goto ej
en:
	m.StepsLeft = b - 1
	Fn1708(m, l0, l6, l7)
	a = m.M
	b = m.StepsLeft
	rR = Gu
	af = dp
	rS = a0
	h3 = V
	ak = Gn
	goto cX
aa:
	m.StepsLeft = b - 1
	Fn1676(m, l0+2180, at, jF, 8, l0, aP, l6, l7)
	a = m.M
	b = m.StepsLeft
	uW = 0
	dw = uW
	dx = uW
	jG = at
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dx != 256 {
		goto ep
	}
	Gu = base.I32_div_u_s(dw*125, jF)
	goto en
eq:
	Gs = base.I32_div_u_s(V+28, int32(29))
	jD = Gs
	dv = 0
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dv == 1024 {
		jF = jD
		goto aa
	}
	uR = dv + at
	uS = 11
	jE = *(*int32)(unsafe.Add(a, uint32(uR)))
	if uint32(uS) <= uint32(jE) {
		goto es
	}
	uT = jE
et:
	uU = 1
	uV = uT<<(uint(uU)%32) | uU
	*(*int32)(unsafe.Add(a, uint32(uR))) = uV + jE
	jD = jD + uV
	dv = dv + 4
	goto er
ek:
	ds = jA
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V) <= uint32(ds) {
		goto eq
	}
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(dp+ds))))
	uK = at + Go<<2
	Gp = *(*int32)(unsafe.Add(a, uint32(uK)))
	*(*int32)(unsafe.Add(a, uint32(uK))) = Gp + 1
	ds = ds + 29
	goto eu
em:
	jB = V
	du = 0
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if du == 1024 {
		jF = jB
		goto aa
	}
	uL = du + at
	uM = 11
	jC = *(*int32)(unsafe.Add(a, uint32(uL)))
	if uint32(uM) <= uint32(jC) {
		goto ew
	}
	uN = jC
ex:
	uO = uN << 1
	*(*int32)(unsafe.Add(a, uint32(uL))) = uO + jC
	jB = jB + uO
	du = du + 4
	goto ev
ew:
	uN = uM
	goto ex
es:
	uT = uS
	goto et
ep:
	uX = *(*int32)(unsafe.Add(a, uint32(jG)))
	if uX != 0 {
		goto ey
	}
	uY = dw
ez:
	dw = uY
	dx = dx + 1
	jG = jG + 4
	goto eo
ey:
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dx))))
	uY = uX*Gt + dw
	goto ez
di:
	uZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2176)) = uZ
	*(*uint8)(unsafe.Add(a, uint32(l0)+1664)) = uint8(uZ)
	m.StepsLeft = b - 1
	Fn1708(m, l0, rv, hS)
	a = m.M
	b = m.StepsLeft
	goto dj
aN:
	W = u0
	goto aO
aP:
	u3 = 5
	goto aQ
aR:
	jK = 4
	goto aS
eA:
	dG = 0
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = *(*int32)(unsafe.Add(a, uint32(va)))
	if uint32(dG+7) < uint32(jU) {
		goto eC
	}
	vt = 3
	Nt = int64(*(*uint8)(unsafe.Add(a, uint32(jM+int32(uint32(jU)>>(uint(vt)%32))))))
	jW = *(*int32)(unsafe.Add(a, uint32(l6)))
	vu = 7
	*(*int32)(unsafe.Add(a, uint32(l6))) = jW + jU&vu
	vv = l7 + int32(uint32(jW)>>(uint(vt)%32))
	Nu = int64(*(*uint8)(unsafe.Add(a, uint32(vv))))
	*(*int64)(unsafe.Add(a, uint32(vv))) = Nu | Nt<<(uint(base.I64_extend_i32_u(jW&vu))%64)
	p = l0 + 1152
	z = l0 + 896
	A = l0 + 768
	vw = GC
	ag = l1
	vx = l2
	jX = W
	am = Gv
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vy = base.B2i32(uint32(vw) < 981)
	jY = ag
	a2 = ag
	dH = vx
	vz = jX
	a3 = jX
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryCopy(m, p, int32(9314896), int32(512))
	X = a2 + a3
	if uint32(a3) < 16 {
		xu = jY
		goto ab
	}
	vA = a3 - 5
	vB = dH - 16
	if uint32(vA) < uint32(vB) {
		goto eF
	}
	vC = vB
eG:
	jZ = a2 + vC
	a4 = jY
	dI = -1
	j0 = a2
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Nv = *(*int64)(unsafe.Add(a, uint32(j0)+1))
	vD = 0
	vE = vD - dI
	e = j0 + 1
	j1 = 32
	Cy = Nv
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = e + int32(uint32(j1)>>5)
	if uint32(jZ) < uint32(j2) {
		xu = a4
		goto ab
	}
	vF = base.I32_wrap_i64(int64(uint64(Cy*8503243848024064) >> 51))
	Nw = *(*int64)(unsafe.Add(a, uint32(j2)))
	GD = *(*int32)(unsafe.Add(a, uint32(e)))
	j3 = e + vE
	GE = *(*int32)(unsafe.Add(a, uint32(j3)))
	if base.B2i32(GD != GE)|base.B2i32(vD <= vE) != 0 {
		goto ac
	}
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+4)))
	if GF != GG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l4+vF<<2))) = e - l1
	dJ = j3
eJ:
	dK = e - dJ
	if dK < 262129 {
		goto eK
	}
ad:
	e = j2
	j1 = j1 + 1
	Cy = Nw
	goto eI
ae:
	m.StepsLeft = b - 1
	Fn1676(m, l0+2180, au, jS, 8, l0, a1, l6, l7)
	a = m.M
	b = m.StepsLeft
	vn = 0
	dE = vn
	dF = vn
	jT = au
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dF != 256 {
		goto eM
	}
	GC = base.I32_div_u_s(dE*125, jS)
	goto eA
eN:
	GA = base.I32_div_u_s(W+28, int32(29))
	jQ = GA
	dD = 0
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dD == 1024 {
		jS = jQ
		goto ae
	}
	vi = dD + au
	vj = 11
	jR = *(*int32)(unsafe.Add(a, uint32(vi)))
	if uint32(vj) <= uint32(jR) {
		goto eP
	}
	vk = jR
eQ:
	vl = 1
	vm = vk<<(uint(vl)%32) | vl
	*(*int32)(unsafe.Add(a, uint32(vi))) = vm + jR
	jQ = jQ + vm
	dD = dD + 4
	goto eO
aT:
	dA = jN
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(W) <= uint32(dA) {
		goto eN
	}
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+dA))))
	vb = au + Gw<<2
	Gx = *(*int32)(unsafe.Add(a, uint32(vb)))
	*(*int32)(unsafe.Add(a, uint32(vb))) = Gx + 1
	dA = dA + 29
	goto eR
aV:
	jO = W
	dC = 0
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dC == 1024 {
		jS = jO
		goto ae
	}
	vc = dC + au
	vd = 11
	jP = *(*int32)(unsafe.Add(a, uint32(vc)))
	if uint32(vd) <= uint32(jP) {
		goto eT
	}
	ve = jP
eU:
	vf = ve << 1
	*(*int32)(unsafe.Add(a, uint32(vc))) = vf + jP
	jO = jO + vf
	dC = dC + 4
	goto eS
eT:
	ve = vd
	goto eU
eP:
	vk = vj
	goto eQ
eM:
	vo = *(*int32)(unsafe.Add(a, uint32(jT)))
	if vo != 0 {
		goto eV
	}
	vp = dE
eW:
	dE = vp
	dF = dF + 1
	jT = jT + 4
	goto eL
eV:
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dF))))
	vp = vo*GB + dE
	goto eW
eC:
	vq = 3
	Nr = int64(*(*uint8)(unsafe.Add(a, uint32(jM+int32(uint32(dG)>>(uint(vq)%32))))))
	jV = *(*int32)(unsafe.Add(a, uint32(l6)))
	vr = 8
	*(*int32)(unsafe.Add(a, uint32(l6))) = jV + vr
	vs = l7 + int32(uint32(jV)>>(uint(vq)%32))
	Ns = int64(*(*uint8)(unsafe.Add(a, uint32(vs))))
	*(*int64)(unsafe.Add(a, uint32(vs))) = Ns | Nr<<(uint(base.I64_extend_i32_u(jV&7))%64)
	dG = dG + vr
	goto eB
eX:
	if l3 == 0 {
		goto eY
	}
eZ:
	goto e
af:
	if bc != 0 {
		goto e0
	}
	goto eX
e1:
	if uint32(X) <= uint32(an) {
		goto j
	}
	q = X - an
	if uint32(q) <= 6209 {
		goto e2
	}
	if base.B2i32(uint32(q) < uint32((an-ag)*50))|vy == 0 {
		goto e3
	}
	if uint32(q) <= 22593 {
		goto e4
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l6)))
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+831)))
	er = lj + H6
	*(*int32)(unsafe.Add(a, uint32(l6))) = er
	x8 = 3
	x9 = l7 + int32(uint32(lj)>>(uint(x8)%32))
	OJ = int64(*(*uint8)(unsafe.Add(a, uint32(x9))))
	OK = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1022)))
	ya = 7
	*(*int64)(unsafe.Add(a, uint32(x9))) = OJ | OK<<(uint(base.I64_extend_i32_u(lj&ya))%64)
	yb = l7 + int32(uint32(er)>>(uint(x8)%32))
	OL = int64(*(*uint8)(unsafe.Add(a, uint32(yb))))
	*(*int64)(unsafe.Add(a, uint32(yb))) = OL | base.I64_extend_i32_u(q-22594)<<(uint(base.I64_extend_i32_u(er&ya))%64)
	H7 = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
	*(*int32)(unsafe.Add(a, uint32(l0)+1404)) = H7 + 1
	lk = er + 24
e5:
	*(*int32)(unsafe.Add(a, uint32(l6))) = lk
	ll = q
	es = lk
	lm = an
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ll == 0 {
		goto j
	}
	yc = int32(*(*uint8)(unsafe.Add(a, uint32(lm))))
	H8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+yc))))
	yd = es + H8
	*(*int32)(unsafe.Add(a, uint32(l6))) = yd
	ye = l7 + int32(uint32(es)>>3)
	OM = int64(*(*uint8)(unsafe.Add(a, uint32(ye))))
	ln = 1
	ON = int64(*(*uint16)(unsafe.Add(a, uint32(a1+yc<<(uint(ln)%32)))))
	*(*int64)(unsafe.Add(a, uint32(ye))) = OM | ON<<(uint(base.I64_extend_i32_u(es&7))%64)
	ll = ll - ln
	es = yd
	lm = lm + ln
	goto e6
x:
	a9 = dH - a3
	if a9 == 0 {
		goto y
	}
	xv = 65536
	if uint32(xv) <= uint32(a9) {
		goto e7
	}
	ba = a9
e8:
	kZ = ba + vz
	if 1048576 < uint32(kZ) {
		goto y
	}
	xw = 0
	k0 = l0 + 6284
	base.MemoryFill(m, k0, xw, int32(1024))
	ef = xw
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ef) < uint32(ba) {
		goto fa
	}
	xy = ba + 42
	k1 = base.I32_div_u_s(xy, int32(43))
	if uint32(xy) <= 11007 {
		goto fb
	}
	CN = base.F64_convert_i32_u(k1)
	m.StepsLeft = b - 1
	QB = Fn26201(m, CN)
	a = m.M
	b = m.StepsLeft
	CO = CN
	CP = QB
fc:
	k2 = k0
	eg = 0
	nE = base.F64_add(base.F64_mul(base.F64_add(CP, float64(0.5)), CO), float64(200))
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eg != 256 {
		goto fe
	}
	if base.F64_ge(nE, float64(0)) == 0 {
		goto y
	}
	k4 = kZ - 1
	eh = am + 3
	bb = 20
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bb != 0 {
		goto fg
	}
	jY = an
	a2 = X
	dH = a9
	vz = kZ
	a3 = ba
	goto eE
ab:
	an = xu
	goto x
eF:
	vC = vA
	goto eG
eK:
	vH = 5
	j5 = -2115
	j6 = l0 + 898
	dL = vH
	j7 = l0 + 1156
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vI = e + dL
	if uint32(e+(X-e)-4) < uint32(vI) {
		goto ag
	}
	GM = *(*int32)(unsafe.Add(a, uint32(vI)))
	GN = *(*int32)(unsafe.Add(a, uint32(dL+dJ)))
	if GM != GN {
		goto ag
	}
	vJ = 4
	j5 = j5 + vJ
	j6 = j6 + 8
	dL = dL + vJ
	j7 = j7 + 16
	goto fh
ac:
	vG = l4 + vF<<2
	GH = *(*int32)(unsafe.Add(a, uint32(vG)))
	*(*int32)(unsafe.Add(a, uint32(vG))) = e - l1
	GI = *(*int32)(unsafe.Add(a, uint32(e)))
	j4 = l1 + GH
	GJ = *(*int32)(unsafe.Add(a, uint32(j4)))
	if GI != GJ {
		goto ad
	}
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(j4)+4)))
	if GK != GL {
		goto ad
	}
	dJ = j4
	goto eJ
fi:
	J = j5
	j8 = j6
	dM = j7
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vK = e + J + 2120
	if uint32(X) <= uint32(vK) {
		goto ah
	}
	vL = 2115
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(J+(dJ+vH)+vL))))
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(J+(e+5)+vL))))
	if GO != GP {
		goto ah
	}
	J = J + 1
	j8 = j8 + 2
	dM = dM + 4
	goto fj
ag:
	goto fi
fk:
	B = e - a4
	if uint32(B) <= 6209 {
		goto fl
	}
	if base.B2i32(uint32(B) < uint32((a4-ag)*50))|vy == 0 {
		goto fm
	}
	if uint32(B) <= 22593 {
		goto fn
	}
	kj = *(*int32)(unsafe.Add(a, uint32(l6)))
	G5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+831)))
	dU = kj + G5
	*(*int32)(unsafe.Add(a, uint32(l6))) = dU
	wh = 3
	wi = l7 + int32(uint32(kj)>>(uint(wh)%32))
	NL = int64(*(*uint8)(unsafe.Add(a, uint32(wi))))
	NM = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1022)))
	wj = 7
	*(*int64)(unsafe.Add(a, uint32(wi))) = NL | NM<<(uint(base.I64_extend_i32_u(kj&wj))%64)
	wk = l7 + int32(uint32(dU)>>(uint(wh)%32))
	NN = int64(*(*uint8)(unsafe.Add(a, uint32(wk))))
	*(*int64)(unsafe.Add(a, uint32(wk))) = NN | base.I64_extend_i32_u(B-22594)<<(uint(base.I64_extend_i32_u(dU&wj))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = dU + 24
	G6 = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
	*(*int32)(unsafe.Add(a, uint32(l0)+1404)) = G6 + 1
c:
	a5 = J + 2120
	wl = e + a5
	kk = a4
	kl = B
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kl != 0 {
		goto fp
	}
	if dI == dK {
		goto fq
	}
	kp = *(*int32)(unsafe.Add(a, uint32(l6)))
	kq = 3
	kr = dK + kq
	wp = base.I32_clz(kr) ^ 31
	a6 = 1
	ks = wp - a6
	wq = int32(uint32(kr)>>(uint(ks)%32)) & a6
	kt = wp<<(uint(a6)%32) | wq + 76
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(A+kt))))
	dV = kp + Ha
	*(*int32)(unsafe.Add(a, uint32(l6))) = dV
	wr = l7 + int32(uint32(kp)>>(uint(kq)%32))
	NS = int64(*(*uint8)(unsafe.Add(a, uint32(wr))))
	NT = int64(*(*uint16)(unsafe.Add(a, uint32(z+kt<<(uint(a6)%32)))))
	ws = 7
	*(*int64)(unsafe.Add(a, uint32(wr))) = NS | NT<<(uint(base.I64_extend_i32_u(kp&ws))%64)
	wt = l7 + int32(uint32(dV)>>(uint(kq)%32))
	NU = int64(*(*uint8)(unsafe.Add(a, uint32(wt))))
	wu = 2
	*(*int64)(unsafe.Add(a, uint32(wt))) = NU | base.I64_extend_i32_u(kr-(wq|wu)<<(uint(ks)%32))<<(uint(base.I64_extend_i32_u(dV&ws))%64)
	wv = p + kt<<(uint(wu)%32)
	Hb = *(*int32)(unsafe.Add(a, uint32(wv)))
	*(*int32)(unsafe.Add(a, uint32(wv))) = Hb + a6
	ww = dK
	i = ks + dV
fr:
	*(*int32)(unsafe.Add(a, uint32(l6))) = i
	if uint32(a5) <= 11 {
		goto fs
	}
	if uint32(a5) <= 71 {
		goto ft
	}
	if uint32(a5) <= 135 {
		goto fu
	}
	if uint32(a5) <= 2119 {
		goto fv
	}
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+807)))
	d3 = i + Ho
	*(*int32)(unsafe.Add(a, uint32(l6))) = d3
	kF = 3
	wP = l7 + int32(uint32(i)>>(uint(kF)%32))
	Oa = int64(*(*uint8)(unsafe.Add(a, uint32(wP))))
	Ob = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+974)))
	wQ = 7
	*(*int64)(unsafe.Add(a, uint32(wP))) = Oa | Ob<<(uint(base.I64_extend_i32_u(i&wQ))%64)
	wR = l7 + int32(uint32(d3)>>(uint(kF)%32))
	Oc = int64(*(*uint8)(unsafe.Add(a, uint32(wR))))
	Cz = base.I64_extend_i32_u(d3 & wQ)
	*(*int64)(unsafe.Add(a, uint32(wR))) = Oc | base.I64_extend_i32_u(J)<<(uint(Cz)%64)
	kG = d3 + 24
	*(*int32)(unsafe.Add(a, uint32(l6))) = kG
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	wS = l7 + int32(uint32(kG)>>(uint(kF)%32))
	Od = int64(*(*uint8)(unsafe.Add(a, uint32(wS))))
	Oe = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(wS))) = Od | Oe<<(uint(Cz)%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = Hp + kG
	Hq = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	wT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = Hq + wT
	Hr = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = Hr + wT
k:
	if uint32(jZ) <= uint32(wl) {
		an = vK
		goto x
	}
	wU = ww
	K = wl
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wV = 3
	fN = *(*int64)(unsafe.Add(a, uint32(K-wV)))
	fO = 8503243848024064
	fP = 51
	a7 = 2
	d4 = K - l1
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(fN*fO)>>(uint(fP)%64)))<<(uint(a7)%32)))) = d4 - wV
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(int64(uint64(fN)>>8)*fO)>>(uint(fP)%64)))<<(uint(a7)%32)))) = d4 - a7
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(int64(uint64(fN)>>16)*fO)>>(uint(fP)%64)))<<(uint(a7)%32)))) = d4 - 1
	wW = l4 + base.I32_wrap_i64(int64(uint64(int64(uint64(fN)>>24)*fO)>>(uint(fP)%64)))<<(uint(a7)%32)
	Hs = *(*int32)(unsafe.Add(a, uint32(wW)))
	*(*int32)(unsafe.Add(a, uint32(wW))) = d4
	Ht = *(*int32)(unsafe.Add(a, uint32(K)))
	d5 = l1 + Hs
	Hu = *(*int32)(unsafe.Add(a, uint32(d5)))
	if Ht != Hu {
		goto z
	}
	Hv = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	Hw = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+4)))
	if Hv != Hw {
		goto z
	}
	wX = 5
	wY = K + wX
	wZ = d5 + wX
	kH = -2113
	kI = l0 + 1228
	kJ = l0 + 934
	d6 = 0
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w0 = d6 + wY
	if uint32(X-4) < uint32(w0) {
		goto ai
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(w0)))
	Hy = *(*int32)(unsafe.Add(a, uint32(d6+wZ)))
	if Hx != Hy {
		goto ai
	}
	w1 = 4
	kH = kH + w1
	kI = kI + 16
	kJ = kJ + 8
	d6 = d6 + w1
	goto fx
ah:
	goto fk
fl:
	if uint32(B) <= 5 {
		goto fy
	}
	if uint32(B) <= 129 {
		goto fz
	}
	if uint32(B) <= 2113 {
		goto fA
	}
	kh = *(*int32)(unsafe.Add(a, uint32(l6)))
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+829)))
	dR = kh + GW
	*(*int32)(unsafe.Add(a, uint32(l6))) = dR
	v3 = 3
	v4 = l7 + int32(uint32(kh)>>(uint(v3)%32))
	NF = int64(*(*uint8)(unsafe.Add(a, uint32(v4))))
	NG = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1018)))
	v5 = 7
	*(*int64)(unsafe.Add(a, uint32(v4))) = NF | NG<<(uint(base.I64_extend_i32_u(kh&v5))%64)
	v6 = l7 + int32(uint32(dR)>>(uint(v3)%32))
	NH = int64(*(*uint8)(unsafe.Add(a, uint32(v6))))
	*(*int64)(unsafe.Add(a, uint32(v6))) = NH | base.I64_extend_i32_u(B-2114)<<(uint(base.I64_extend_i32_u(dR&v5))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = dR + 12
	GX = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
	*(*int32)(unsafe.Add(a, uint32(l0)+1396)) = GX + 1
	goto c
fy:
	j9 = B | 40
	GQ = int32(*(*uint8)(unsafe.Add(a, uint32(A+j9))))
	ka = *(*int32)(unsafe.Add(a, uint32(l6)))
	vM = l7 + int32(uint32(ka)>>3)
	Nx = int64(*(*uint8)(unsafe.Add(a, uint32(vM))))
	vN = 1
	Ny = int64(*(*uint16)(unsafe.Add(a, uint32(z+j9<<(uint(vN)%32)))))
	*(*int64)(unsafe.Add(a, uint32(vM))) = Nx | Ny<<(uint(base.I64_extend_i32_u(ka&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ka + GQ
	vO = p + j9<<2
	GR = *(*int32)(unsafe.Add(a, uint32(vO)))
	*(*int32)(unsafe.Add(a, uint32(vO))) = GR + vN
	goto c
fz:
	kb = *(*int32)(unsafe.Add(a, uint32(l6)))
	vP = 2
	kc = B - vP
	dN = 1
	dO = base.I32_clz(kc) ^ 31 - dN
	vQ = int32(uint32(kc) >> (uint(dO) % 32))
	kd = vQ + dO<<(uint(dN)%32) + 42
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(A+kd))))
	dP = kb + GS
	*(*int32)(unsafe.Add(a, uint32(l6))) = dP
	vR = 3
	vS = l7 + int32(uint32(kb)>>(uint(vR)%32))
	Nz = int64(*(*uint8)(unsafe.Add(a, uint32(vS))))
	NA = int64(*(*uint16)(unsafe.Add(a, uint32(z+kd<<(uint(dN)%32)))))
	vT = 7
	*(*int64)(unsafe.Add(a, uint32(vS))) = Nz | NA<<(uint(base.I64_extend_i32_u(kb&vT))%64)
	vU = l7 + int32(uint32(dP)>>(uint(vR)%32))
	NB = int64(*(*uint8)(unsafe.Add(a, uint32(vU))))
	*(*int64)(unsafe.Add(a, uint32(vU))) = NB | base.I64_extend_i32_u(kc-vQ<<(uint(dO)%32))<<(uint(base.I64_extend_i32_u(dP&vT))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = dP + dO
	vV = p + kd<<(uint(vP)%32)
	GT = *(*int32)(unsafe.Add(a, uint32(vV)))
	*(*int32)(unsafe.Add(a, uint32(vV))) = GT + dN
	goto c
fA:
	ke = *(*int32)(unsafe.Add(a, uint32(l6)))
	vW = B - 66
	kf = base.I32_clz(vW) ^ 31
	kg = kf + 50
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(A+kg))))
	dQ = ke + GU
	*(*int32)(unsafe.Add(a, uint32(l6))) = dQ
	vX = 3
	vY = l7 + int32(uint32(ke)>>(uint(vX)%32))
	NC = int64(*(*uint8)(unsafe.Add(a, uint32(vY))))
	vZ = 1
	ND = int64(*(*uint16)(unsafe.Add(a, uint32(z+kg<<(uint(vZ)%32)))))
	v0 = 7
	*(*int64)(unsafe.Add(a, uint32(vY))) = NC | ND<<(uint(base.I64_extend_i32_u(ke&v0))%64)
	v1 = l7 + int32(uint32(dQ)>>(uint(vX)%32))
	NE = int64(*(*uint8)(unsafe.Add(a, uint32(v1))))
	*(*int64)(unsafe.Add(a, uint32(v1))) = NE | base.I64_extend_i32_u(int32(int64(int32(-1)<<(uint(kf)%32))+int64(vW)))<<(uint(base.I64_extend_i32_u(dQ&v0))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = kf + dQ
	v2 = p + kg<<2
	GV = *(*int32)(unsafe.Add(a, uint32(v2)))
	*(*int32)(unsafe.Add(a, uint32(v2))) = GV + vZ
	goto c
fm:
	v7 = l7 + int32(uint32(am)>>3)
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(v7))))
	v8 = -1
	v9 = 7
	GZ = GY & int32(int64(v8<<(uint(am&v9)%32))^int64(v8))
	*(*uint8)(unsafe.Add(a, uint32(v7))) = uint8(GZ)
	*(*int32)(unsafe.Add(a, uint32(l6))) = am
	dS = e - ag
	m.StepsLeft = b - 1
	Fn1704(m, dS, 1, l6, l7)
	a = m.M
	b = m.StepsLeft
	G0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	wa = G0 + v9
	*(*int32)(unsafe.Add(a, uint32(l6))) = wa & -8
	if dS != 0 {
		goto fB
	}
fC:
	G1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	wb = 3
	wc = G1 + dS<<(uint(wb)%32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = wc
	G2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(wc)>>(uint(wb)%32))))) = uint8(G2)
	et = e
	bc = a2 + dH - e
	goto af
fB:
	base.MemoryCopy(m, l7+int32(uint32(wa)>>3), ag, dS)
	goto fC
fn:
	ki = *(*int32)(unsafe.Add(a, uint32(l6)))
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+830)))
	dT = ki + G3
	*(*int32)(unsafe.Add(a, uint32(l6))) = dT
	wd = 3
	we = l7 + int32(uint32(ki)>>(uint(wd)%32))
	NI = int64(*(*uint8)(unsafe.Add(a, uint32(we))))
	NJ = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1020)))
	wf = 7
	*(*int64)(unsafe.Add(a, uint32(we))) = NI | NJ<<(uint(base.I64_extend_i32_u(ki&wf))%64)
	wg = l7 + int32(uint32(dT)>>(uint(wd)%32))
	NK = int64(*(*uint8)(unsafe.Add(a, uint32(wg))))
	*(*int64)(unsafe.Add(a, uint32(wg))) = NK | base.I64_extend_i32_u(B-6210)<<(uint(base.I64_extend_i32_u(dT&wf))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = dT + 14
	G4 = *(*int32)(unsafe.Add(a, uint32(l0)+1400))
	*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = G4 + 1
	goto c
fp:
	km = *(*int32)(unsafe.Add(a, uint32(l6)))
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	G7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+wm))))
	*(*int32)(unsafe.Add(a, uint32(l6))) = km + G7
	wn = l7 + int32(uint32(km)>>3)
	NO = int64(*(*uint8)(unsafe.Add(a, uint32(wn))))
	kn = 1
	NP = int64(*(*uint16)(unsafe.Add(a, uint32(a1+wm<<(uint(kn)%32)))))
	*(*int64)(unsafe.Add(a, uint32(wn))) = NO | NP<<(uint(base.I64_extend_i32_u(km&7))%64)
	kk = kk + kn
	kl = kl - kn
	goto fo
fq:
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	ko = *(*int32)(unsafe.Add(a, uint32(l6)))
	wo = l7 + int32(uint32(ko)>>3)
	NQ = int64(*(*uint8)(unsafe.Add(a, uint32(wo))))
	NR = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(wo))) = NQ | NR<<(uint(base.I64_extend_i32_u(ko&7))%64)
	G9 = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = G9 + 1
	ww = dI
	i = G8 + ko
	goto fr
fs:
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J+2884))))
	wx = l7 + int32(uint32(i)>>3)
	NV = int64(*(*uint8)(unsafe.Add(a, uint32(wx))))
	NW = int64(*(*uint16)(unsafe.Add(a, uint32(j8))))
	*(*int64)(unsafe.Add(a, uint32(wx))) = NV | NW<<(uint(base.I64_extend_i32_u(i&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = Hc + i
	Hd = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = Hd + 1
	goto k
ft:
	ku = J + 2112
	dW = 1
	dX = base.I32_clz(ku) ^ 31 - dW
	wy = int32(uint32(ku) >> (uint(dX) % 32))
	kv = wy + dX<<(uint(dW)%32) + 4
	He = int32(*(*uint8)(unsafe.Add(a, uint32(A+kv))))
	dY = i + He
	*(*int32)(unsafe.Add(a, uint32(l6))) = dY
	wz = 3
	wA = l7 + int32(uint32(i)>>(uint(wz)%32))
	NX = int64(*(*uint8)(unsafe.Add(a, uint32(wA))))
	NY = int64(*(*uint16)(unsafe.Add(a, uint32(z+kv<<(uint(dW)%32)))))
	wB = 7
	*(*int64)(unsafe.Add(a, uint32(wA))) = NX | NY<<(uint(base.I64_extend_i32_u(i&wB))%64)
	wC = l7 + int32(uint32(dY)>>(uint(wz)%32))
	NZ = int64(*(*uint8)(unsafe.Add(a, uint32(wC))))
	*(*int64)(unsafe.Add(a, uint32(wC))) = NZ | base.I64_extend_i32_u(ku-wy<<(uint(dX)%32))<<(uint(base.I64_extend_i32_u(dY&wB))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = dX + dY
	wD = p + kv<<2
	Hf = *(*int32)(unsafe.Add(a, uint32(wD)))
	*(*int32)(unsafe.Add(a, uint32(wD))) = Hf + dW
	goto k
fu:
	wE = J + 2112
	wF = 5
	kw = int32(uint32(wE)>>(uint(wF)%32)) + 30
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(A+kw))))
	dZ = i + Hg
	*(*int32)(unsafe.Add(a, uint32(l6))) = dZ
	kx = 3
	wG = l7 + int32(uint32(i)>>(uint(kx)%32))
	N0 = int64(*(*uint8)(unsafe.Add(a, uint32(wG))))
	ky = 1
	N1 = int64(*(*uint16)(unsafe.Add(a, uint32(z+kw<<(uint(ky)%32)))))
	kz = 7
	*(*int64)(unsafe.Add(a, uint32(wG))) = N0 | N1<<(uint(base.I64_extend_i32_u(i&kz))%64)
	wH = l7 + int32(uint32(dZ)>>(uint(kx)%32))
	N2 = int64(*(*uint8)(unsafe.Add(a, uint32(wH))))
	*(*int64)(unsafe.Add(a, uint32(wH))) = N2 | base.I64_extend_i32_u(wE&31)<<(uint(base.I64_extend_i32_u(dZ&kz))%64)
	d0 = dZ + wF
	*(*int32)(unsafe.Add(a, uint32(l6))) = d0
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	wI = l7 + int32(uint32(d0)>>(uint(kx)%32))
	N3 = int64(*(*uint8)(unsafe.Add(a, uint32(wI))))
	N4 = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(wI))) = N3 | N4<<(uint(base.I64_extend_i32_u(d0&kz))%64)
	wJ = p + kw<<2
	Hi = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = Hi + ky
	*(*int32)(unsafe.Add(a, uint32(l6))) = Hh + d0
	Hj = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = Hj + ky
	goto k
fv:
	wK = J + 2048
	kA = base.I32_clz(wK) ^ 31
	kB = kA + 28
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(A+kB))))
	d1 = i + Hk
	*(*int32)(unsafe.Add(a, uint32(l6))) = d1
	kC = 3
	wL = l7 + int32(uint32(i)>>(uint(kC)%32))
	N5 = int64(*(*uint8)(unsafe.Add(a, uint32(wL))))
	kD = 1
	N6 = int64(*(*uint16)(unsafe.Add(a, uint32(z+kB<<(uint(kD)%32)))))
	kE = 7
	*(*int64)(unsafe.Add(a, uint32(wL))) = N5 | N6<<(uint(base.I64_extend_i32_u(i&kE))%64)
	wM = l7 + int32(uint32(d1)>>(uint(kC)%32))
	N7 = int64(*(*uint8)(unsafe.Add(a, uint32(wM))))
	*(*int64)(unsafe.Add(a, uint32(wM))) = N7 | base.I64_extend_i32_u(int32(int64(wK)+int64(int32(-1)<<(uint(kA)%32))))<<(uint(base.I64_extend_i32_u(d1&kE))%64)
	d2 = kA + d1
	*(*int32)(unsafe.Add(a, uint32(l6))) = d2
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	wN = l7 + int32(uint32(d2)>>(uint(kC)%32))
	N8 = int64(*(*uint8)(unsafe.Add(a, uint32(wN))))
	N9 = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(wN))) = N8 | N9<<(uint(base.I64_extend_i32_u(d2&kE))%64)
	wO = p + kB<<2
	Hm = *(*int32)(unsafe.Add(a, uint32(wO)))
	*(*int32)(unsafe.Add(a, uint32(wO))) = Hm + kD
	*(*int32)(unsafe.Add(a, uint32(l6))) = Hl + d2
	Hn = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = Hn + kD
	goto k
fD:
	a4 = K
	dI = wU
	j0 = K
	goto eH
z:
	goto fD
fE:
	Y = kH
	d7 = kI
	kK = kJ
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w2 = Y + K + 2118
	if uint32(X) <= uint32(w2) {
		goto aj
	}
	w3 = 2113
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(Y+wZ+w3))))
	HA = int32(*(*uint8)(unsafe.Add(a, uint32(Y+wY+w3))))
	if Hz != HA {
		goto aj
	}
	Y = Y + 1
	d7 = d7 + 4
	kK = kK + 2
	goto fF
ai:
	goto fE
fG:
	kL = K - d5
	if 262128 < kL {
		goto z
	}
	d8 = Y + 2118
	w4 = d8 + K
	if uint32(d8) <= 9 {
		goto fH
	}
	if uint32(d8) <= 133 {
		goto fI
	}
	if uint32(d8) <= 2117 {
		goto fJ
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l6)))
	HH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+807)))
	ed = kT + HH
	*(*int32)(unsafe.Add(a, uint32(l6))) = ed
	xj = 3
	xk = l7 + int32(uint32(kT)>>(uint(xj)%32))
	On = int64(*(*uint8)(unsafe.Add(a, uint32(xk))))
	Oo = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+974)))
	xl = 7
	*(*int64)(unsafe.Add(a, uint32(xk))) = On | Oo<<(uint(base.I64_extend_i32_u(kT&xl))%64)
	xm = l7 + int32(uint32(ed)>>(uint(xj)%32))
	Op = int64(*(*uint8)(unsafe.Add(a, uint32(xm))))
	*(*int64)(unsafe.Add(a, uint32(xm))) = Op | base.I64_extend_i32_u(Y)<<(uint(base.I64_extend_i32_u(ed&xl))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ed + 24
	HI = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = HI + 1
A:
	kU = *(*int32)(unsafe.Add(a, uint32(l6)))
	kV = 3
	kW = kL + kV
	xn = base.I32_clz(kW) ^ 31
	a8 = 1
	kX = xn - a8
	xo = int32(uint32(kW)>>(uint(kX)%32)) & a8
	kY = xn<<(uint(a8)%32) | xo + 76
	HJ = int32(*(*uint8)(unsafe.Add(a, uint32(A+kY))))
	ee = kU + HJ
	*(*int32)(unsafe.Add(a, uint32(l6))) = ee
	xp = l7 + int32(uint32(kU)>>(uint(kV)%32))
	Oq = int64(*(*uint8)(unsafe.Add(a, uint32(xp))))
	Or = int64(*(*uint16)(unsafe.Add(a, uint32(z+kY<<(uint(a8)%32)))))
	xq = 7
	*(*int64)(unsafe.Add(a, uint32(xp))) = Oq | Or<<(uint(base.I64_extend_i32_u(kU&xq))%64)
	xr = l7 + int32(uint32(ee)>>(uint(kV)%32))
	Os = int64(*(*uint8)(unsafe.Add(a, uint32(xr))))
	xs = 2
	*(*int64)(unsafe.Add(a, uint32(xr))) = Os | base.I64_extend_i32_u(kW-(xo|xs)<<(uint(kX)%32))<<(uint(base.I64_extend_i32_u(ee&xq))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = kX + ee
	xt = p + kY<<(uint(xs)%32)
	HK = *(*int32)(unsafe.Add(a, uint32(xt)))
	*(*int32)(unsafe.Add(a, uint32(xt))) = HK + a8
	if uint32(w4) < uint32(jZ) {
		wU = kL
		K = w4
		goto fw
	}
	an = w2
	goto x
aj:
	goto fG
fH:
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(Y+l0+2900))))
	kM = *(*int32)(unsafe.Add(a, uint32(l6)))
	w5 = l7 + int32(uint32(kM)>>3)
	Of = int64(*(*uint8)(unsafe.Add(a, uint32(w5))))
	Og = int64(*(*uint16)(unsafe.Add(a, uint32(kK))))
	*(*int64)(unsafe.Add(a, uint32(w5))) = Of | Og<<(uint(base.I64_extend_i32_u(kM&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = HB + kM
	HC = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = HC + 1
	goto A
fI:
	kN = *(*int32)(unsafe.Add(a, uint32(l6)))
	kO = Y + 2112
	d9 = 1
	ea = base.I32_clz(kO) ^ 31 - d9
	w6 = int32(uint32(kO) >> (uint(ea) % 32))
	kP = w6 + ea<<(uint(d9)%32) + 20
	HD = int32(*(*uint8)(unsafe.Add(a, uint32(A+kP))))
	eb = kN + HD
	*(*int32)(unsafe.Add(a, uint32(l6))) = eb
	w7 = 3
	w8 = l7 + int32(uint32(kN)>>(uint(w7)%32))
	Oh = int64(*(*uint8)(unsafe.Add(a, uint32(w8))))
	Oi = int64(*(*uint16)(unsafe.Add(a, uint32(z+kP<<(uint(d9)%32)))))
	w9 = 7
	*(*int64)(unsafe.Add(a, uint32(w8))) = Oh | Oi<<(uint(base.I64_extend_i32_u(kN&w9))%64)
	xa = l7 + int32(uint32(eb)>>(uint(w7)%32))
	Oj = int64(*(*uint8)(unsafe.Add(a, uint32(xa))))
	*(*int64)(unsafe.Add(a, uint32(xa))) = Oj | base.I64_extend_i32_u(kO-w6<<(uint(ea)%32))<<(uint(base.I64_extend_i32_u(eb&w9))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = eb + ea
	xb = p + kP<<2
	HE = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = HE + d9
	goto A
fJ:
	kQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	xc = Y + 2048
	kR = base.I32_clz(xc) ^ 31
	kS = kR + 28
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(A+kS))))
	ec = kQ + HF
	*(*int32)(unsafe.Add(a, uint32(l6))) = ec
	xd = 3
	xe = l7 + int32(uint32(kQ)>>(uint(xd)%32))
	Ok = int64(*(*uint8)(unsafe.Add(a, uint32(xe))))
	xf = 1
	Ol = int64(*(*uint16)(unsafe.Add(a, uint32(z+kS<<(uint(xf)%32)))))
	xg = 7
	*(*int64)(unsafe.Add(a, uint32(xe))) = Ok | Ol<<(uint(base.I64_extend_i32_u(kQ&xg))%64)
	xh = l7 + int32(uint32(ec)>>(uint(xd)%32))
	Om = int64(*(*uint8)(unsafe.Add(a, uint32(xh))))
	*(*int64)(unsafe.Add(a, uint32(xh))) = Om | base.I64_extend_i32_u(int32(int64(xc)+int64(int32(-1)<<(uint(kR)%32))))<<(uint(base.I64_extend_i32_u(ec&xg))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = kR + ec
	xi = p + kS<<2
	HG = *(*int32)(unsafe.Add(a, uint32(xi)))
	*(*int32)(unsafe.Add(a, uint32(xi))) = HG + xf
	goto A
y:
	goto e1
e7:
	ba = xv
	goto e8
fa:
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(X+ef))))
	xx = k0 + HL<<2
	HM = *(*int32)(unsafe.Add(a, uint32(xx)))
	*(*int32)(unsafe.Add(a, uint32(xx))) = HM + 1
	ef = ef + 43
	goto e9
fb:
	QA = *(*float64)(unsafe.Add(a, uint32(k1<<3)+uint32(_consts[0])))
	CO = base.F64_convert_i32_u(k1)
	CP = QA
	goto fc
fe:
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eg))))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	CQ = base.F64_convert_i32_u(k3)
	if uint32(k3) <= 255 {
		goto fK
	}
	m.StepsLeft = b - 1
	QD = Fn26201(m, CQ)
	a = m.M
	b = m.StepsLeft
	CR = QD
fL:
	k2 = k2 + 4
	eg = eg + 1
	nE = base.F64_sub(nE, base.F64_mul(base.F64_add(CR, base.F64_convert_i32_u(HN)), CQ))
	goto fd
fK:
	QC = *(*float64)(unsafe.Add(a, uint32(k3<<3)+uint32(_consts[0])))
	CR = QC
	goto fL
fg:
	xz = l7 + int32(uint32(eh)>>3)
	HO = int32(*(*uint8)(unsafe.Add(a, uint32(xz))))
	ei = eh & 7
	xA = 8 - ei
	if uint32(bb) < uint32(xA) {
		goto fM
	}
	aA = xA
fN:
	ej = -1
	HP = int32(int64(HO&int32(int64(int32(-1)<<(uint(aA+ei)%32))|int64(int32(int64(ej<<(uint(ei)%32))^int64(ej))))) | int64(k4&int32(int64(ej<<(uint(aA)%32))^int64(ej))<<(uint(ei)%32)))
	*(*uint8)(unsafe.Add(a, uint32(xz))) = uint8(HP)
	k4 = int32(uint32(k4) >> (uint(aA) % 32))
	eh = eh + aA
	bb = bb - aA
	goto ff
fM:
	aA = bb
	goto fN
j:
	et = X
	bc = a9
	goto af
e2:
	if uint32(q) <= 5 {
		goto fO
	}
	if uint32(q) <= 129 {
		goto fP
	}
	if uint32(q) <= 2113 {
		goto fQ
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l6)))
	HW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+829)))
	eo = ld + HW
	*(*int32)(unsafe.Add(a, uint32(l6))) = eo
	xS = 3
	xT = l7 + int32(uint32(ld)>>(uint(xS)%32))
	OB = int64(*(*uint8)(unsafe.Add(a, uint32(xT))))
	OC = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1018)))
	xU = 7
	*(*int64)(unsafe.Add(a, uint32(xT))) = OB | OC<<(uint(base.I64_extend_i32_u(ld&xU))%64)
	xV = l7 + int32(uint32(eo)>>(uint(xS)%32))
	OD = int64(*(*uint8)(unsafe.Add(a, uint32(xV))))
	*(*int64)(unsafe.Add(a, uint32(xV))) = OD | base.I64_extend_i32_u(q-2114)<<(uint(base.I64_extend_i32_u(eo&xU))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = eo + 12
	HX = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
	*(*int32)(unsafe.Add(a, uint32(l0)+1396)) = HX + 1
B:
	le = q
	lf = an
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if le == 0 {
		goto j
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l6)))
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	HY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+xW))))
	*(*int32)(unsafe.Add(a, uint32(l6))) = lg + HY
	xX = l7 + int32(uint32(lg)>>3)
	OE = int64(*(*uint8)(unsafe.Add(a, uint32(xX))))
	lh = 1
	OF = int64(*(*uint16)(unsafe.Add(a, uint32(a1+xW<<(uint(lh)%32)))))
	*(*int64)(unsafe.Add(a, uint32(xX))) = OE | OF<<(uint(base.I64_extend_i32_u(lg&7))%64)
	le = le - lh
	lf = lf + lh
	goto fR
fO:
	k5 = q | 40
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(A+k5))))
	k6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	xB = l7 + int32(uint32(k6)>>3)
	Ot = int64(*(*uint8)(unsafe.Add(a, uint32(xB))))
	xC = 1
	Ou = int64(*(*uint16)(unsafe.Add(a, uint32(z+k5<<(uint(xC)%32)))))
	*(*int64)(unsafe.Add(a, uint32(xB))) = Ot | Ou<<(uint(base.I64_extend_i32_u(k6&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = HQ + k6
	xD = p + k5<<2
	HR = *(*int32)(unsafe.Add(a, uint32(xD)))
	*(*int32)(unsafe.Add(a, uint32(xD))) = HR + xC
	goto B
fP:
	k7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	xE = 2
	k8 = q - xE
	ek = 1
	el = base.I32_clz(k8) ^ 31 - ek
	xF = int32(uint32(k8) >> (uint(el) % 32))
	k9 = xF + el<<(uint(ek)%32) + 42
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(A+k9))))
	em = k7 + HS
	*(*int32)(unsafe.Add(a, uint32(l6))) = em
	xG = 3
	xH = l7 + int32(uint32(k7)>>(uint(xG)%32))
	Ov = int64(*(*uint8)(unsafe.Add(a, uint32(xH))))
	Ow = int64(*(*uint16)(unsafe.Add(a, uint32(z+k9<<(uint(ek)%32)))))
	xI = 7
	*(*int64)(unsafe.Add(a, uint32(xH))) = Ov | Ow<<(uint(base.I64_extend_i32_u(k7&xI))%64)
	xJ = l7 + int32(uint32(em)>>(uint(xG)%32))
	Ox = int64(*(*uint8)(unsafe.Add(a, uint32(xJ))))
	*(*int64)(unsafe.Add(a, uint32(xJ))) = Ox | base.I64_extend_i32_u(k8-xF<<(uint(el)%32))<<(uint(base.I64_extend_i32_u(em&xI))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = em + el
	xK = p + k9<<(uint(xE)%32)
	HT = *(*int32)(unsafe.Add(a, uint32(xK)))
	*(*int32)(unsafe.Add(a, uint32(xK))) = HT + ek
	goto B
fQ:
	la = *(*int32)(unsafe.Add(a, uint32(l6)))
	xL = q - 66
	lb = base.I32_clz(xL) ^ 31
	lc = lb + 50
	HU = int32(*(*uint8)(unsafe.Add(a, uint32(A+lc))))
	en = la + HU
	*(*int32)(unsafe.Add(a, uint32(l6))) = en
	xM = 3
	xN = l7 + int32(uint32(la)>>(uint(xM)%32))
	Oy = int64(*(*uint8)(unsafe.Add(a, uint32(xN))))
	xO = 1
	Oz = int64(*(*uint16)(unsafe.Add(a, uint32(z+lc<<(uint(xO)%32)))))
	xP = 7
	*(*int64)(unsafe.Add(a, uint32(xN))) = Oy | Oz<<(uint(base.I64_extend_i32_u(la&xP))%64)
	xQ = l7 + int32(uint32(en)>>(uint(xM)%32))
	OA = int64(*(*uint8)(unsafe.Add(a, uint32(xQ))))
	*(*int64)(unsafe.Add(a, uint32(xQ))) = OA | base.I64_extend_i32_u(int32(int64(int32(-1)<<(uint(lb)%32))+int64(xL)))<<(uint(base.I64_extend_i32_u(en&xP))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = en + lb
	xR = p + lc<<2
	HV = *(*int32)(unsafe.Add(a, uint32(xR)))
	*(*int32)(unsafe.Add(a, uint32(xR))) = HV + xO
	goto B
e3:
	xY = l7 + int32(uint32(am)>>3)
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(xY))))
	xZ = -1
	x0 = 7
	H0 = HZ & int32(int64(xZ<<(uint(am&x0)%32))^int64(xZ))
	*(*uint8)(unsafe.Add(a, uint32(xY))) = uint8(H0)
	*(*int32)(unsafe.Add(a, uint32(l6))) = am
	ep = X - ag
	m.StepsLeft = b - 1
	Fn1704(m, ep, 1, l6, l7)
	a = m.M
	b = m.StepsLeft
	H1 = *(*int32)(unsafe.Add(a, uint32(l6)))
	x1 = H1 + x0
	*(*int32)(unsafe.Add(a, uint32(l6))) = x1 & -8
	if ep != 0 {
		goto fS
	}
fT:
	H2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	x2 = 3
	x3 = H2 + ep<<(uint(x2)%32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = x3
	H3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(x3)>>(uint(x2)%32))))) = uint8(H3)
	goto j
fS:
	base.MemoryCopy(m, l7+int32(uint32(x1)>>3), ag, ep)
	goto fT
e4:
	li = *(*int32)(unsafe.Add(a, uint32(l6)))
	H4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+830)))
	eq = li + H4
	*(*int32)(unsafe.Add(a, uint32(l6))) = eq
	x4 = 3
	x5 = l7 + int32(uint32(li)>>(uint(x4)%32))
	OG = int64(*(*uint8)(unsafe.Add(a, uint32(x5))))
	OH = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1020)))
	x6 = 7
	*(*int64)(unsafe.Add(a, uint32(x5))) = OG | OH<<(uint(base.I64_extend_i32_u(li&x6))%64)
	x7 = l7 + int32(uint32(eq)>>(uint(x4)%32))
	OI = int64(*(*uint8)(unsafe.Add(a, uint32(x7))))
	*(*int64)(unsafe.Add(a, uint32(x7))) = OI | base.I64_extend_i32_u(q-6210)<<(uint(base.I64_extend_i32_u(eq&x6))%64)
	H5 = *(*int32)(unsafe.Add(a, uint32(l0)+1400))
	*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = H5 + 1
	lk = eq + 14
	goto e5
e0:
	H9 = *(*int32)(unsafe.Add(a, uint32(l6)))
	yf = 98304
	if uint32(yf) <= uint32(bc) {
		goto fU
	}
	Z = bc
fV:
	lo = *(*int32)(unsafe.Add(a, uint32(l6)))
	lp = lo + 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = lp
	lq = 3
	yg = l7 + int32(uint32(lo)>>(uint(lq)%32))
	OO = int64(*(*uint8)(unsafe.Add(a, uint32(yg))))
	*(*int64)(unsafe.Add(a, uint32(yg))) = OO
	eu = lo + lq
	*(*int32)(unsafe.Add(a, uint32(l6))) = eu
	yh = l7 + int32(uint32(lp)>>(uint(lq)%32))
	OP = int64(*(*uint8)(unsafe.Add(a, uint32(yh))))
	if uint32(Z) < 1048577 {
		goto fW
	}
	yi = 6
fX:
	if uint32(Z) < 65537 {
		goto fY
	}
	lr = yi
fZ:
	ls = 7
	*(*int64)(unsafe.Add(a, uint32(yh))) = OP | base.I64_extend_i32_u(lr-4)<<(uint(base.I64_extend_i32_u(lp&ls))%64)
	ev = eu + lr<<2
	*(*int32)(unsafe.Add(a, uint32(l6))) = ev
	yj = 3
	yk = l7 + int32(uint32(eu)>>(uint(yj)%32))
	OQ = int64(*(*uint8)(unsafe.Add(a, uint32(yk))))
	yl = 1
	*(*int64)(unsafe.Add(a, uint32(yk))) = OQ | base.I64_extend_i32_u(Z-yl)<<(uint(base.I64_extend_i32_u(eu&ls))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ev + yl
	ym = l7 + int32(uint32(ev)>>(uint(yj)%32))
	OR = int64(*(*uint8)(unsafe.Add(a, uint32(ym))))
	*(*int64)(unsafe.Add(a, uint32(ym))) = OR | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(ev&ls))%64)
	yn = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = yn + 13
	yo = l7 + int32(uint32(yn)>>3)
	OS = int64(*(*uint8)(unsafe.Add(a, uint32(yo))))
	*(*int64)(unsafe.Add(a, uint32(yo))) = OS
	lt = 0
	av = l0 + 6284
	base.MemoryFill(m, av, lt, int32(1024))
	if 32768 <= uint32(Z) {
		goto f0
	}
	ex = lt
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == ex {
		goto f2
	}
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(et+ex))))
	yu = av + Ic<<2
	Id = *(*int32)(unsafe.Add(a, uint32(yu)))
	yv = 1
	*(*int32)(unsafe.Add(a, uint32(yu))) = Id + yv
	ex = ex + yv
	goto f1
fU:
	Z = yf
	goto fV
fW:
	yi = 5
	goto fX
fY:
	lr = 4
	goto fZ
f3:
	m.StepsLeft = b - 1
	Fn1708(m, l0, l6, l7)
	a = m.M
	b = m.StepsLeft
	vw = Ig
	ag = et
	vx = bc
	jX = Z
	am = H9
	goto eD
ak:
	m.StepsLeft = b - 1
	Fn1676(m, l0+2180, av, ly, 8, l0, a1, l6, l7)
	a = m.M
	b = m.StepsLeft
	yB = 0
	eA = yB
	eB = yB
	lz = av
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB != 256 {
		goto f5
	}
	Ig = base.I32_div_u_s(eA*125, ly)
	goto f3
f6:
	Ie = base.I32_div_u_s(Z+28, int32(29))
	lw = Ie
	ez = 0
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ez == 1024 {
		ly = lw
		goto ak
	}
	yw = ez + av
	yx = 11
	lx = *(*int32)(unsafe.Add(a, uint32(yw)))
	if uint32(yx) <= uint32(lx) {
		goto f8
	}
	yy = lx
f9:
	yz = 1
	yA = yy<<(uint(yz)%32) | yz
	*(*int32)(unsafe.Add(a, uint32(yw))) = yA + lx
	lw = lw + yA
	ez = ez + 4
	goto f7
f0:
	ew = lt
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Z) <= uint32(ew) {
		goto f6
	}
	Ia = int32(*(*uint8)(unsafe.Add(a, uint32(et+ew))))
	yp = av + Ia<<2
	Ib = *(*int32)(unsafe.Add(a, uint32(yp)))
	*(*int32)(unsafe.Add(a, uint32(yp))) = Ib + 1
	ew = ew + 29
	goto ga
f2:
	lu = Z
	ey = 0
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ey == 1024 {
		ly = lu
		goto ak
	}
	yq = ey + av
	yr = 11
	lv = *(*int32)(unsafe.Add(a, uint32(yq)))
	if uint32(yr) <= uint32(lv) {
		goto gc
	}
	ys = lv
gd:
	yt = ys << 1
	*(*int32)(unsafe.Add(a, uint32(yq))) = yt + lv
	lu = lu + yt
	ey = ey + 4
	goto gb
gc:
	ys = yr
	goto gd
f8:
	yy = yx
	goto f9
f5:
	yC = *(*int32)(unsafe.Add(a, uint32(lz)))
	if yC != 0 {
		goto ge
	}
	yD = eA
gf:
	eA = yD
	eB = eB + 1
	lz = lz + 4
	goto f4
ge:
	If = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eB))))
	yD = yC*If + eA
	goto gf
eY:
	yE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2176)) = yE
	*(*uint8)(unsafe.Add(a, uint32(l0)+1664)) = uint8(yE)
	m.StepsLeft = b - 1
	Fn1708(m, l0, va, jM)
	a = m.M
	b = m.StepsLeft
	goto eZ
aE:
	aa = yF
	goto aF
aG:
	yI = 5
	goto aH
aI:
	lD = 4
	goto aJ
gg:
	eK = 0
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lN = *(*int32)(unsafe.Add(a, uint32(yP)))
	if uint32(eK+7) < uint32(lN) {
		goto gi
	}
	y8 = 3
	O0 = int64(*(*uint8)(unsafe.Add(a, uint32(lF+int32(uint32(lN)>>(uint(y8)%32))))))
	lP = *(*int32)(unsafe.Add(a, uint32(l6)))
	y9 = 7
	*(*int32)(unsafe.Add(a, uint32(l6))) = lP + lN&y9
	za = l7 + int32(uint32(lP)>>(uint(y8)%32))
	O1 = int64(*(*uint8)(unsafe.Add(a, uint32(za))))
	*(*int64)(unsafe.Add(a, uint32(za))) = O1 | O0<<(uint(base.I64_extend_i32_u(lP&y9))%64)
	r = l0 + 1152
	C = l0 + 896
	D = l0 + 768
	zb = Io
	ah = l1
	zc = l2
	lQ = aa
	ao = Ih
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zd = base.B2i32(uint32(zb) < 981)
	lR = ah
	be = ah
	eL = zc
	ze = lQ
	bf = lQ
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryCopy(m, r, int32(9314896), int32(512))
	ab = be + bf
	if uint32(bf) < 16 {
		A9 = lR
		goto al
	}
	zf = bf - 5
	zg = eL - 16
	if uint32(zf) < uint32(zg) {
		goto gl
	}
	zh = zg
gm:
	lS = be + zh
	bg = lR
	eM = -1
	lT = be
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O2 = *(*int64)(unsafe.Add(a, uint32(lT)+1))
	zi = 0
	zj = zi - eM
	f = lT + 1
	lU = 32
	CA = O2
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = f + int32(uint32(lU)>>5)
	if uint32(lS) < uint32(lV) {
		A9 = bg
		goto al
	}
	zk = base.I32_wrap_i64(int64(uint64(CA*8503243848024064) >> 49))
	O3 = *(*int64)(unsafe.Add(a, uint32(lV)))
	Ip = *(*int32)(unsafe.Add(a, uint32(f)))
	lW = f + zj
	Iq = *(*int32)(unsafe.Add(a, uint32(lW)))
	if base.B2i32(Ip != Iq)|base.B2i32(zi <= zj) != 0 {
		goto am
	}
	Ir = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+4)))
	if Ir != Is {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l4+zk<<2))) = f - l1
	eN = lW
gq:
	eO = f - eN
	if eO < 262129 {
		goto gr
	}
an:
	f = lV
	lU = lU + 1
	CA = O3
	goto gp
ao:
	m.StepsLeft = b - 1
	Fn1676(m, l0+2180, aw, lL, 8, l0, bd, l6, l7)
	a = m.M
	b = m.StepsLeft
	y2 = 0
	eI = y2
	eJ = y2
	lM = aw
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ != 256 {
		goto gt
	}
	Io = base.I32_div_u_s(eI*125, lL)
	goto gg
gu:
	Im = base.I32_div_u_s(aa+28, int32(29))
	lJ = Im
	eH = 0
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eH == 1024 {
		lL = lJ
		goto ao
	}
	yX = eH + aw
	yY = 11
	lK = *(*int32)(unsafe.Add(a, uint32(yX)))
	if uint32(yY) <= uint32(lK) {
		goto gw
	}
	yZ = lK
gx:
	y0 = 1
	y1 = yZ<<(uint(y0)%32) | y0
	*(*int32)(unsafe.Add(a, uint32(yX))) = y1 + lK
	lJ = lJ + y1
	eH = eH + 4
	goto gv
aK:
	eE = lG
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aa) <= uint32(eE) {
		goto gu
	}
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(l1+eE))))
	yQ = aw + Ii<<2
	Ij = *(*int32)(unsafe.Add(a, uint32(yQ)))
	*(*int32)(unsafe.Add(a, uint32(yQ))) = Ij + 1
	eE = eE + 29
	goto gy
aM:
	lH = aa
	eG = 0
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eG == 1024 {
		lL = lH
		goto ao
	}
	yR = eG + aw
	yS = 11
	lI = *(*int32)(unsafe.Add(a, uint32(yR)))
	if uint32(yS) <= uint32(lI) {
		goto gA
	}
	yT = lI
gB:
	yU = yT << 1
	*(*int32)(unsafe.Add(a, uint32(yR))) = yU + lI
	lH = lH + yU
	eG = eG + 4
	goto gz
gA:
	yT = yS
	goto gB
gw:
	yZ = yY
	goto gx
gt:
	y3 = *(*int32)(unsafe.Add(a, uint32(lM)))
	if y3 != 0 {
		goto gC
	}
	y4 = eI
gD:
	eI = y4
	eJ = eJ + 1
	lM = lM + 4
	goto gs
gC:
	In = int32(*(*uint8)(unsafe.Add(a, uint32(l0+eJ))))
	y4 = y3*In + eI
	goto gD
gi:
	y5 = 3
	OY = int64(*(*uint8)(unsafe.Add(a, uint32(lF+int32(uint32(eK)>>(uint(y5)%32))))))
	lO = *(*int32)(unsafe.Add(a, uint32(l6)))
	y6 = 8
	*(*int32)(unsafe.Add(a, uint32(l6))) = lO + y6
	y7 = l7 + int32(uint32(lO)>>(uint(y5)%32))
	OZ = int64(*(*uint8)(unsafe.Add(a, uint32(y7))))
	*(*int64)(unsafe.Add(a, uint32(y7))) = OZ | OY<<(uint(base.I64_extend_i32_u(lO&7))%64)
	eK = eK + y6
	goto gh
gE:
	if l3 == 0 {
		goto gF
	}
gG:
	goto e
ap:
	if bo != 0 {
		goto gH
	}
	goto gE
gI:
	if uint32(ab) <= uint32(ap) {
		goto l
	}
	s = ab - ap
	if uint32(s) <= 6209 {
		goto gJ
	}
	if base.B2i32(uint32(s) < uint32((ap-ah)*50))|zd == 0 {
		goto gK
	}
	if uint32(s) <= 22593 {
		goto gL
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l6)))
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+831)))
	fv = nk + JS
	*(*int32)(unsafe.Add(a, uint32(l6))) = fv
	BN = 3
	BO = l7 + int32(uint32(nk)>>(uint(BN)%32))
	Qg = int64(*(*uint8)(unsafe.Add(a, uint32(BO))))
	Qh = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1022)))
	BP = 7
	*(*int64)(unsafe.Add(a, uint32(BO))) = Qg | Qh<<(uint(base.I64_extend_i32_u(nk&BP))%64)
	BQ = l7 + int32(uint32(fv)>>(uint(BN)%32))
	Qi = int64(*(*uint8)(unsafe.Add(a, uint32(BQ))))
	*(*int64)(unsafe.Add(a, uint32(BQ))) = Qi | base.I64_extend_i32_u(s-22594)<<(uint(base.I64_extend_i32_u(fv&BP))%64)
	JT = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
	*(*int32)(unsafe.Add(a, uint32(l0)+1404)) = JT + 1
	nl = fv + 24
gM:
	*(*int32)(unsafe.Add(a, uint32(l6))) = nl
	nm = s
	fw = nl
	nn = ap
gN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nm == 0 {
		goto l
	}
	BR = int32(*(*uint8)(unsafe.Add(a, uint32(nn))))
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(l0+BR))))
	BS = fw + JU
	*(*int32)(unsafe.Add(a, uint32(l6))) = BS
	BT = l7 + int32(uint32(fw)>>3)
	Qj = int64(*(*uint8)(unsafe.Add(a, uint32(BT))))
	no = 1
	Qk = int64(*(*uint16)(unsafe.Add(a, uint32(bd+BR<<(uint(no)%32)))))
	*(*int64)(unsafe.Add(a, uint32(BT))) = Qj | Qk<<(uint(base.I64_extend_i32_u(fw&7))%64)
	nm = nm - no
	fw = BS
	nn = nn + no
	goto gN
C:
	bl = eL - bf
	if bl == 0 {
		goto D
	}
	Ba = 65536
	if uint32(Ba) <= uint32(bl) {
		goto gO
	}
	bm = bl
gP:
	m0 = bm + ze
	if 1048576 < uint32(m0) {
		goto D
	}
	Bb = 0
	m1 = l0 + 6284
	base.MemoryFill(m, m1, Bb, int32(1024))
	fj = Bb
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fj) < uint32(bm) {
		goto gR
	}
	Bd = bm + 42
	m2 = base.I32_div_u_s(Bd, int32(43))
	if uint32(Bd) <= 11007 {
		goto gS
	}
	CS = base.F64_convert_i32_u(m2)
	m.StepsLeft = b - 1
	QF = Fn26201(m, CS)
	a = m.M
	b = m.StepsLeft
	CT = CS
	CU = QF
gT:
	m3 = m1
	fk = 0
	nF = base.F64_add(base.F64_mul(base.F64_add(CU, float64(0.5)), CT), float64(200))
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fk != 256 {
		goto gV
	}
	if base.F64_ge(nF, float64(0)) == 0 {
		goto D
	}
	m5 = m0 - 1
	fl = ao + 3
	bn = 20
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bn != 0 {
		goto gX
	}
	lR = ap
	be = ab
	eL = bl
	ze = m0
	bf = bm
	goto gk
al:
	ap = A9
	goto C
gl:
	zh = zf
	goto gm
gr:
	zm = 5
	lY = -2115
	lZ = l0 + 898
	eP = zm
	l8 = l0 + 1156
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zn = f + eP
	if uint32(f+(ab-f)-4) < uint32(zn) {
		goto aq
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(zn)))
	Iz = *(*int32)(unsafe.Add(a, uint32(eP+eN)))
	if Iy != Iz {
		goto aq
	}
	zo = 4
	lY = lY + zo
	lZ = lZ + 8
	eP = eP + zo
	l8 = l8 + 16
	goto gY
am:
	zl = l4 + zk<<2
	It = *(*int32)(unsafe.Add(a, uint32(zl)))
	*(*int32)(unsafe.Add(a, uint32(zl))) = f - l1
	Iu = *(*int32)(unsafe.Add(a, uint32(f)))
	lX = l1 + It
	Iv = *(*int32)(unsafe.Add(a, uint32(lX)))
	if Iu != Iv {
		goto an
	}
	Iw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	Ix = int32(*(*uint8)(unsafe.Add(a, uint32(lX)+4)))
	if Iw != Ix {
		goto an
	}
	eN = lX
	goto gq
gZ:
	L = lY
	l9 = lZ
	eQ = l8
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zp = f + L + 2120
	if uint32(ab) <= uint32(zp) {
		goto ar
	}
	zq = 2115
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(L+(eN+zm)+zq))))
	IB = int32(*(*uint8)(unsafe.Add(a, uint32(L+(f+5)+zq))))
	if IA != IB {
		goto ar
	}
	L = L + 1
	l9 = l9 + 2
	eQ = eQ + 4
	goto g0
aq:
	goto gZ
g1:
	E = f - bg
	if uint32(E) <= 6209 {
		goto g2
	}
	if base.B2i32(uint32(E) < uint32((bg-ah)*50))|zd == 0 {
		goto g3
	}
	if uint32(E) <= 22593 {
		goto g4
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l6)))
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+831)))
	eY = mk + IR
	*(*int32)(unsafe.Add(a, uint32(l6))) = eY
	zW = 3
	zX = l7 + int32(uint32(mk)>>(uint(zW)%32))
	Pi = int64(*(*uint8)(unsafe.Add(a, uint32(zX))))
	Pj = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1022)))
	zY = 7
	*(*int64)(unsafe.Add(a, uint32(zX))) = Pi | Pj<<(uint(base.I64_extend_i32_u(mk&zY))%64)
	zZ = l7 + int32(uint32(eY)>>(uint(zW)%32))
	Pk = int64(*(*uint8)(unsafe.Add(a, uint32(zZ))))
	*(*int64)(unsafe.Add(a, uint32(zZ))) = Pk | base.I64_extend_i32_u(E-22594)<<(uint(base.I64_extend_i32_u(eY&zY))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = eY + 24
	IS = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
	*(*int32)(unsafe.Add(a, uint32(l0)+1404)) = IS + 1
d:
	bh = L + 2120
	z0 = f + bh
	ml = bg
	mm = E
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mm != 0 {
		goto g6
	}
	if eM == eO {
		goto g7
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l6)))
	mr = 3
	ms = eO + mr
	z4 = base.I32_clz(ms) ^ 31
	bi = 1
	mt = z4 - bi
	z5 = int32(uint32(ms)>>(uint(mt)%32)) & bi
	mu = z4<<(uint(bi)%32) | z5 + 76
	IW = int32(*(*uint8)(unsafe.Add(a, uint32(D+mu))))
	eZ = mq + IW
	*(*int32)(unsafe.Add(a, uint32(l6))) = eZ
	z6 = l7 + int32(uint32(mq)>>(uint(mr)%32))
	Pp = int64(*(*uint8)(unsafe.Add(a, uint32(z6))))
	Pq = int64(*(*uint16)(unsafe.Add(a, uint32(C+mu<<(uint(bi)%32)))))
	z7 = 7
	*(*int64)(unsafe.Add(a, uint32(z6))) = Pp | Pq<<(uint(base.I64_extend_i32_u(mq&z7))%64)
	z8 = l7 + int32(uint32(eZ)>>(uint(mr)%32))
	Pr = int64(*(*uint8)(unsafe.Add(a, uint32(z8))))
	z9 = 2
	*(*int64)(unsafe.Add(a, uint32(z8))) = Pr | base.I64_extend_i32_u(ms-(z5|z9)<<(uint(mt)%32))<<(uint(base.I64_extend_i32_u(eZ&z7))%64)
	Aa = r + mu<<(uint(z9)%32)
	IX = *(*int32)(unsafe.Add(a, uint32(Aa)))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = IX + bi
	Ab = eO
	j = mt + eZ
g8:
	*(*int32)(unsafe.Add(a, uint32(l6))) = j
	if uint32(bh) <= 11 {
		goto g9
	}
	if uint32(bh) <= 71 {
		goto ha
	}
	if uint32(bh) <= 135 {
		goto hb
	}
	if uint32(bh) <= 2119 {
		goto hc
	}
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+807)))
	e7 = j + Ja
	*(*int32)(unsafe.Add(a, uint32(l6))) = e7
	mG = 3
	Au = l7 + int32(uint32(j)>>(uint(mG)%32))
	PH = int64(*(*uint8)(unsafe.Add(a, uint32(Au))))
	PI = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+974)))
	Av = 7
	*(*int64)(unsafe.Add(a, uint32(Au))) = PH | PI<<(uint(base.I64_extend_i32_u(j&Av))%64)
	Aw = l7 + int32(uint32(e7)>>(uint(mG)%32))
	PJ = int64(*(*uint8)(unsafe.Add(a, uint32(Aw))))
	CB = base.I64_extend_i32_u(e7 & Av)
	*(*int64)(unsafe.Add(a, uint32(Aw))) = PJ | base.I64_extend_i32_u(L)<<(uint(CB)%64)
	mH = e7 + 24
	*(*int32)(unsafe.Add(a, uint32(l6))) = mH
	Jb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	Ax = l7 + int32(uint32(mH)>>(uint(mG)%32))
	PK = int64(*(*uint8)(unsafe.Add(a, uint32(Ax))))
	PL = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(Ax))) = PK | PL<<(uint(CB)%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = Jb + mH
	Jc = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	Ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = Jc + Ay
	Jd = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = Jd + Ay
m:
	if uint32(lS) <= uint32(z0) {
		ap = zp
		goto C
	}
	Az = Ab
	N = z0
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AA = 3
	fQ = *(*int64)(unsafe.Add(a, uint32(N-AA)))
	fR = 8503243848024064
	fS = 49
	bj = 2
	e8 = N - l1
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(fQ*fR)>>(uint(fS)%64)))<<(uint(bj)%32)))) = e8 - AA
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(int64(uint64(fQ)>>8)*fR)>>(uint(fS)%64)))<<(uint(bj)%32)))) = e8 - bj
	*(*int32)(unsafe.Add(a, uint32(l4+base.I32_wrap_i64(int64(uint64(int64(uint64(fQ)>>16)*fR)>>(uint(fS)%64)))<<(uint(bj)%32)))) = e8 - 1
	AB = l4 + base.I32_wrap_i64(int64(uint64(int64(uint64(fQ)>>24)*fR)>>(uint(fS)%64)))<<(uint(bj)%32)
	Je = *(*int32)(unsafe.Add(a, uint32(AB)))
	*(*int32)(unsafe.Add(a, uint32(AB))) = e8
	Jf = *(*int32)(unsafe.Add(a, uint32(N)))
	e9 = l1 + Je
	Jg = *(*int32)(unsafe.Add(a, uint32(e9)))
	if Jf != Jg {
		goto E
	}
	Jh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	Ji = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+4)))
	if Jh != Ji {
		goto E
	}
	AC = 5
	AD = N + AC
	AE = e9 + AC
	mI = -2113
	mJ = l0 + 1228
	mK = l0 + 934
	fa = 0
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AF = fa + AD
	if uint32(ab-4) < uint32(AF) {
		goto as
	}
	Jj = *(*int32)(unsafe.Add(a, uint32(AF)))
	Jk = *(*int32)(unsafe.Add(a, uint32(fa+AE)))
	if Jj != Jk {
		goto as
	}
	AG = 4
	mI = mI + AG
	mJ = mJ + 16
	mK = mK + 8
	fa = fa + AG
	goto he
ar:
	goto g1
g2:
	if uint32(E) <= 5 {
		goto hf
	}
	if uint32(E) <= 129 {
		goto hg
	}
	if uint32(E) <= 2113 {
		goto hh
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l6)))
	II = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+829)))
	eV = mi + II
	*(*int32)(unsafe.Add(a, uint32(l6))) = eV
	zI = 3
	zJ = l7 + int32(uint32(mi)>>(uint(zI)%32))
	Pc = int64(*(*uint8)(unsafe.Add(a, uint32(zJ))))
	Pd = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1018)))
	zK = 7
	*(*int64)(unsafe.Add(a, uint32(zJ))) = Pc | Pd<<(uint(base.I64_extend_i32_u(mi&zK))%64)
	zL = l7 + int32(uint32(eV)>>(uint(zI)%32))
	Pe = int64(*(*uint8)(unsafe.Add(a, uint32(zL))))
	*(*int64)(unsafe.Add(a, uint32(zL))) = Pe | base.I64_extend_i32_u(E-2114)<<(uint(base.I64_extend_i32_u(eV&zK))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = eV + 12
	IJ = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
	*(*int32)(unsafe.Add(a, uint32(l0)+1396)) = IJ + 1
	goto d
hf:
	ma = E | 40
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(D+ma))))
	mb = *(*int32)(unsafe.Add(a, uint32(l6)))
	zr = l7 + int32(uint32(mb)>>3)
	O4 = int64(*(*uint8)(unsafe.Add(a, uint32(zr))))
	zs = 1
	O5 = int64(*(*uint16)(unsafe.Add(a, uint32(C+ma<<(uint(zs)%32)))))
	*(*int64)(unsafe.Add(a, uint32(zr))) = O4 | O5<<(uint(base.I64_extend_i32_u(mb&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = mb + IC
	zt = r + ma<<2
	ID = *(*int32)(unsafe.Add(a, uint32(zt)))
	*(*int32)(unsafe.Add(a, uint32(zt))) = ID + zs
	goto d
hg:
	mc = *(*int32)(unsafe.Add(a, uint32(l6)))
	zu = 2
	md = E - zu
	eR = 1
	eS = base.I32_clz(md) ^ 31 - eR
	zv = int32(uint32(md) >> (uint(eS) % 32))
	me = zv + eS<<(uint(eR)%32) + 42
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(D+me))))
	eT = mc + IE
	*(*int32)(unsafe.Add(a, uint32(l6))) = eT
	zw = 3
	zx = l7 + int32(uint32(mc)>>(uint(zw)%32))
	O6 = int64(*(*uint8)(unsafe.Add(a, uint32(zx))))
	O7 = int64(*(*uint16)(unsafe.Add(a, uint32(C+me<<(uint(eR)%32)))))
	zy = 7
	*(*int64)(unsafe.Add(a, uint32(zx))) = O6 | O7<<(uint(base.I64_extend_i32_u(mc&zy))%64)
	zz = l7 + int32(uint32(eT)>>(uint(zw)%32))
	O8 = int64(*(*uint8)(unsafe.Add(a, uint32(zz))))
	*(*int64)(unsafe.Add(a, uint32(zz))) = O8 | base.I64_extend_i32_u(md-zv<<(uint(eS)%32))<<(uint(base.I64_extend_i32_u(eT&zy))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = eT + eS
	zA = r + me<<(uint(zu)%32)
	IF = *(*int32)(unsafe.Add(a, uint32(zA)))
	*(*int32)(unsafe.Add(a, uint32(zA))) = IF + eR
	goto d
hh:
	mf = *(*int32)(unsafe.Add(a, uint32(l6)))
	zB = E - 66
	mg = base.I32_clz(zB) ^ 31
	mh = mg + 50
	IG = int32(*(*uint8)(unsafe.Add(a, uint32(D+mh))))
	eU = mf + IG
	*(*int32)(unsafe.Add(a, uint32(l6))) = eU
	zC = 3
	zD = l7 + int32(uint32(mf)>>(uint(zC)%32))
	O9 = int64(*(*uint8)(unsafe.Add(a, uint32(zD))))
	zE = 1
	Pa = int64(*(*uint16)(unsafe.Add(a, uint32(C+mh<<(uint(zE)%32)))))
	zF = 7
	*(*int64)(unsafe.Add(a, uint32(zD))) = O9 | Pa<<(uint(base.I64_extend_i32_u(mf&zF))%64)
	zG = l7 + int32(uint32(eU)>>(uint(zC)%32))
	Pb = int64(*(*uint8)(unsafe.Add(a, uint32(zG))))
	*(*int64)(unsafe.Add(a, uint32(zG))) = Pb | base.I64_extend_i32_u(int32(int64(int32(-1)<<(uint(mg)%32))+int64(zB)))<<(uint(base.I64_extend_i32_u(eU&zF))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = mg + eU
	zH = r + mh<<2
	IH = *(*int32)(unsafe.Add(a, uint32(zH)))
	*(*int32)(unsafe.Add(a, uint32(zH))) = IH + zE
	goto d
g3:
	zM = l7 + int32(uint32(ao)>>3)
	IK = int32(*(*uint8)(unsafe.Add(a, uint32(zM))))
	zN = -1
	zO = 7
	IL = IK & int32(int64(zN<<(uint(ao&zO)%32))^int64(zN))
	*(*uint8)(unsafe.Add(a, uint32(zM))) = uint8(IL)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ao
	eW = f - ah
	m.StepsLeft = b - 1
	Fn1704(m, eW, 1, l6, l7)
	a = m.M
	b = m.StepsLeft
	IM = *(*int32)(unsafe.Add(a, uint32(l6)))
	zP = IM + zO
	*(*int32)(unsafe.Add(a, uint32(l6))) = zP & -8
	if eW != 0 {
		goto hi
	}
hj:
	IN = *(*int32)(unsafe.Add(a, uint32(l6)))
	zQ = 3
	zR = IN + eW<<(uint(zQ)%32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = zR
	IO = 0
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(zR)>>(uint(zQ)%32))))) = uint8(IO)
	fx = f
	bo = be + eL - f
	goto ap
hi:
	base.MemoryCopy(m, l7+int32(uint32(zP)>>3), ah, eW)
	goto hj
g4:
	mj = *(*int32)(unsafe.Add(a, uint32(l6)))
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+830)))
	eX = mj + IP
	*(*int32)(unsafe.Add(a, uint32(l6))) = eX
	zS = 3
	zT = l7 + int32(uint32(mj)>>(uint(zS)%32))
	Pf = int64(*(*uint8)(unsafe.Add(a, uint32(zT))))
	Pg = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1020)))
	zU = 7
	*(*int64)(unsafe.Add(a, uint32(zT))) = Pf | Pg<<(uint(base.I64_extend_i32_u(mj&zU))%64)
	zV = l7 + int32(uint32(eX)>>(uint(zS)%32))
	Ph = int64(*(*uint8)(unsafe.Add(a, uint32(zV))))
	*(*int64)(unsafe.Add(a, uint32(zV))) = Ph | base.I64_extend_i32_u(E-6210)<<(uint(base.I64_extend_i32_u(eX&zU))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = eX + 14
	IQ = *(*int32)(unsafe.Add(a, uint32(l0)+1400))
	*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = IQ + 1
	goto d
g6:
	mn = *(*int32)(unsafe.Add(a, uint32(l6)))
	z1 = int32(*(*uint8)(unsafe.Add(a, uint32(ml))))
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z1))))
	*(*int32)(unsafe.Add(a, uint32(l6))) = mn + IT
	z2 = l7 + int32(uint32(mn)>>3)
	Pl = int64(*(*uint8)(unsafe.Add(a, uint32(z2))))
	mo = 1
	Pm = int64(*(*uint16)(unsafe.Add(a, uint32(bd+z1<<(uint(mo)%32)))))
	*(*int64)(unsafe.Add(a, uint32(z2))) = Pl | Pm<<(uint(base.I64_extend_i32_u(mn&7))%64)
	ml = ml + mo
	mm = mm - mo
	goto g5
g7:
	IU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	mp = *(*int32)(unsafe.Add(a, uint32(l6)))
	z3 = l7 + int32(uint32(mp)>>3)
	Pn = int64(*(*uint8)(unsafe.Add(a, uint32(z3))))
	Po = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(z3))) = Pn | Po<<(uint(base.I64_extend_i32_u(mp&7))%64)
	IV = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = IV + 1
	Ab = eM
	j = IU + mp
	goto g8
g9:
	IY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+L+2884))))
	Ac = l7 + int32(uint32(j)>>3)
	Ps = int64(*(*uint8)(unsafe.Add(a, uint32(Ac))))
	Pt = int64(*(*uint16)(unsafe.Add(a, uint32(l9))))
	*(*int64)(unsafe.Add(a, uint32(Ac))) = Ps | Pt<<(uint(base.I64_extend_i32_u(j&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = IY + j
	IZ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = IZ + 1
	goto m
ha:
	mv = L + 2112
	e0 = 1
	e1 = base.I32_clz(mv) ^ 31 - e0
	Ad = int32(uint32(mv) >> (uint(e1) % 32))
	mw = Ad + e1<<(uint(e0)%32) + 4
	I0 = int32(*(*uint8)(unsafe.Add(a, uint32(D+mw))))
	e2 = j + I0
	*(*int32)(unsafe.Add(a, uint32(l6))) = e2
	Ae = 3
	Af = l7 + int32(uint32(j)>>(uint(Ae)%32))
	Pu = int64(*(*uint8)(unsafe.Add(a, uint32(Af))))
	Pv = int64(*(*uint16)(unsafe.Add(a, uint32(C+mw<<(uint(e0)%32)))))
	Ag = 7
	*(*int64)(unsafe.Add(a, uint32(Af))) = Pu | Pv<<(uint(base.I64_extend_i32_u(j&Ag))%64)
	Ah = l7 + int32(uint32(e2)>>(uint(Ae)%32))
	Pw = int64(*(*uint8)(unsafe.Add(a, uint32(Ah))))
	*(*int64)(unsafe.Add(a, uint32(Ah))) = Pw | base.I64_extend_i32_u(mv-Ad<<(uint(e1)%32))<<(uint(base.I64_extend_i32_u(e2&Ag))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = e1 + e2
	Ai = r + mw<<2
	I1 = *(*int32)(unsafe.Add(a, uint32(Ai)))
	*(*int32)(unsafe.Add(a, uint32(Ai))) = I1 + e0
	goto m
hb:
	Aj = L + 2112
	Ak = 5
	mx = int32(uint32(Aj)>>(uint(Ak)%32)) + 30
	I2 = int32(*(*uint8)(unsafe.Add(a, uint32(D+mx))))
	e3 = j + I2
	*(*int32)(unsafe.Add(a, uint32(l6))) = e3
	my = 3
	Al = l7 + int32(uint32(j)>>(uint(my)%32))
	Px = int64(*(*uint8)(unsafe.Add(a, uint32(Al))))
	mz = 1
	Py = int64(*(*uint16)(unsafe.Add(a, uint32(C+mx<<(uint(mz)%32)))))
	mA = 7
	*(*int64)(unsafe.Add(a, uint32(Al))) = Px | Py<<(uint(base.I64_extend_i32_u(j&mA))%64)
	Am = l7 + int32(uint32(e3)>>(uint(my)%32))
	Pz = int64(*(*uint8)(unsafe.Add(a, uint32(Am))))
	*(*int64)(unsafe.Add(a, uint32(Am))) = Pz | base.I64_extend_i32_u(Aj&31)<<(uint(base.I64_extend_i32_u(e3&mA))%64)
	e4 = e3 + Ak
	*(*int32)(unsafe.Add(a, uint32(l6))) = e4
	I3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	An = l7 + int32(uint32(e4)>>(uint(my)%32))
	PA = int64(*(*uint8)(unsafe.Add(a, uint32(An))))
	PB = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(An))) = PA | PB<<(uint(base.I64_extend_i32_u(e4&mA))%64)
	Ao = r + mx<<2
	I4 = *(*int32)(unsafe.Add(a, uint32(Ao)))
	*(*int32)(unsafe.Add(a, uint32(Ao))) = I4 + mz
	*(*int32)(unsafe.Add(a, uint32(l6))) = I3 + e4
	I5 = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = I5 + mz
	goto m
hc:
	Ap = L + 2048
	mB = base.I32_clz(Ap) ^ 31
	mC = mB + 28
	I6 = int32(*(*uint8)(unsafe.Add(a, uint32(D+mC))))
	e5 = j + I6
	*(*int32)(unsafe.Add(a, uint32(l6))) = e5
	mD = 3
	Aq = l7 + int32(uint32(j)>>(uint(mD)%32))
	PC = int64(*(*uint8)(unsafe.Add(a, uint32(Aq))))
	mE = 1
	PD = int64(*(*uint16)(unsafe.Add(a, uint32(C+mC<<(uint(mE)%32)))))
	mF = 7
	*(*int64)(unsafe.Add(a, uint32(Aq))) = PC | PD<<(uint(base.I64_extend_i32_u(j&mF))%64)
	Ar = l7 + int32(uint32(e5)>>(uint(mD)%32))
	PE = int64(*(*uint8)(unsafe.Add(a, uint32(Ar))))
	*(*int64)(unsafe.Add(a, uint32(Ar))) = PE | base.I64_extend_i32_u(int32(int64(Ap)+int64(int32(-1)<<(uint(mB)%32))))<<(uint(base.I64_extend_i32_u(e5&mF))%64)
	e6 = mB + e5
	*(*int32)(unsafe.Add(a, uint32(l6))) = e6
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	As = l7 + int32(uint32(e6)>>(uint(mD)%32))
	PF = int64(*(*uint8)(unsafe.Add(a, uint32(As))))
	PG = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1024)))
	*(*int64)(unsafe.Add(a, uint32(As))) = PF | PG<<(uint(base.I64_extend_i32_u(e6&mF))%64)
	At = r + mC<<2
	I8 = *(*int32)(unsafe.Add(a, uint32(At)))
	*(*int32)(unsafe.Add(a, uint32(At))) = I8 + mE
	*(*int32)(unsafe.Add(a, uint32(l6))) = I7 + e6
	I9 = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
	*(*int32)(unsafe.Add(a, uint32(l0)+1408)) = I9 + mE
	goto m
hk:
	bg = N
	eM = Az
	lT = N
	goto gn
E:
	goto hk
hl:
	ac = mI
	fb = mJ
	mL = mK
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AH = ac + N + 2118
	if uint32(ab) <= uint32(AH) {
		goto at
	}
	AI = 2113
	Jl = int32(*(*uint8)(unsafe.Add(a, uint32(ac+AE+AI))))
	Jm = int32(*(*uint8)(unsafe.Add(a, uint32(ac+AD+AI))))
	if Jl != Jm {
		goto at
	}
	ac = ac + 1
	fb = fb + 4
	mL = mL + 2
	goto hm
as:
	goto hl
hn:
	mM = N - e9
	if 262128 < mM {
		goto E
	}
	fc = ac + 2118
	AJ = fc + N
	if uint32(fc) <= 9 {
		goto ho
	}
	if uint32(fc) <= 133 {
		goto hp
	}
	if uint32(fc) <= 2117 {
		goto hq
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l6)))
	Jt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+807)))
	fh = mU + Jt
	*(*int32)(unsafe.Add(a, uint32(l6))) = fh
	AY = 3
	AZ = l7 + int32(uint32(mU)>>(uint(AY)%32))
	PU = int64(*(*uint8)(unsafe.Add(a, uint32(AZ))))
	PV = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+974)))
	A0 = 7
	*(*int64)(unsafe.Add(a, uint32(AZ))) = PU | PV<<(uint(base.I64_extend_i32_u(mU&A0))%64)
	A1 = l7 + int32(uint32(fh)>>(uint(AY)%32))
	PW = int64(*(*uint8)(unsafe.Add(a, uint32(A1))))
	*(*int64)(unsafe.Add(a, uint32(A1))) = PW | base.I64_extend_i32_u(ac)<<(uint(base.I64_extend_i32_u(fh&A0))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = fh + 24
	Ju = *(*int32)(unsafe.Add(a, uint32(l0)+1308))
	*(*int32)(unsafe.Add(a, uint32(l0)+1308)) = Ju + 1
F:
	mV = *(*int32)(unsafe.Add(a, uint32(l6)))
	mW = 3
	mX = mM + mW
	A2 = base.I32_clz(mX) ^ 31
	bk = 1
	mY = A2 - bk
	A3 = int32(uint32(mX)>>(uint(mY)%32)) & bk
	mZ = A2<<(uint(bk)%32) | A3 + 76
	Jv = int32(*(*uint8)(unsafe.Add(a, uint32(D+mZ))))
	fi = mV + Jv
	*(*int32)(unsafe.Add(a, uint32(l6))) = fi
	A4 = l7 + int32(uint32(mV)>>(uint(mW)%32))
	PX = int64(*(*uint8)(unsafe.Add(a, uint32(A4))))
	PY = int64(*(*uint16)(unsafe.Add(a, uint32(C+mZ<<(uint(bk)%32)))))
	A5 = 7
	*(*int64)(unsafe.Add(a, uint32(A4))) = PX | PY<<(uint(base.I64_extend_i32_u(mV&A5))%64)
	A6 = l7 + int32(uint32(fi)>>(uint(mW)%32))
	PZ = int64(*(*uint8)(unsafe.Add(a, uint32(A6))))
	A7 = 2
	*(*int64)(unsafe.Add(a, uint32(A6))) = PZ | base.I64_extend_i32_u(mX-(A3|A7)<<(uint(mY)%32))<<(uint(base.I64_extend_i32_u(fi&A5))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = mY + fi
	A8 = r + mZ<<(uint(A7)%32)
	Jw = *(*int32)(unsafe.Add(a, uint32(A8)))
	*(*int32)(unsafe.Add(a, uint32(A8))) = Jw + bk
	if uint32(AJ) < uint32(lS) {
		Az = mM
		N = AJ
		goto hd
	}
	ap = AH
	goto C
at:
	goto hn
ho:
	Jn = int32(*(*uint8)(unsafe.Add(a, uint32(ac+l0+2900))))
	mN = *(*int32)(unsafe.Add(a, uint32(l6)))
	AK = l7 + int32(uint32(mN)>>3)
	PM = int64(*(*uint8)(unsafe.Add(a, uint32(AK))))
	PN = int64(*(*uint16)(unsafe.Add(a, uint32(mL))))
	*(*int64)(unsafe.Add(a, uint32(AK))) = PM | PN<<(uint(base.I64_extend_i32_u(mN&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = Jn + mN
	Jo = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = Jo + 1
	goto F
hp:
	mO = *(*int32)(unsafe.Add(a, uint32(l6)))
	mP = ac + 2112
	fd = 1
	fe = base.I32_clz(mP) ^ 31 - fd
	AL = int32(uint32(mP) >> (uint(fe) % 32))
	mQ = AL + fe<<(uint(fd)%32) + 20
	Jp = int32(*(*uint8)(unsafe.Add(a, uint32(D+mQ))))
	ff = mO + Jp
	*(*int32)(unsafe.Add(a, uint32(l6))) = ff
	AM = 3
	AN = l7 + int32(uint32(mO)>>(uint(AM)%32))
	PO = int64(*(*uint8)(unsafe.Add(a, uint32(AN))))
	PP = int64(*(*uint16)(unsafe.Add(a, uint32(C+mQ<<(uint(fd)%32)))))
	AO = 7
	*(*int64)(unsafe.Add(a, uint32(AN))) = PO | PP<<(uint(base.I64_extend_i32_u(mO&AO))%64)
	AP = l7 + int32(uint32(ff)>>(uint(AM)%32))
	PQ = int64(*(*uint8)(unsafe.Add(a, uint32(AP))))
	*(*int64)(unsafe.Add(a, uint32(AP))) = PQ | base.I64_extend_i32_u(mP-AL<<(uint(fe)%32))<<(uint(base.I64_extend_i32_u(ff&AO))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ff + fe
	AQ = r + mQ<<2
	Jq = *(*int32)(unsafe.Add(a, uint32(AQ)))
	*(*int32)(unsafe.Add(a, uint32(AQ))) = Jq + fd
	goto F
hq:
	mR = *(*int32)(unsafe.Add(a, uint32(l6)))
	AR = ac + 2048
	mS = base.I32_clz(AR) ^ 31
	mT = mS + 28
	Jr = int32(*(*uint8)(unsafe.Add(a, uint32(D+mT))))
	fg = mR + Jr
	*(*int32)(unsafe.Add(a, uint32(l6))) = fg
	AS = 3
	AT = l7 + int32(uint32(mR)>>(uint(AS)%32))
	PR = int64(*(*uint8)(unsafe.Add(a, uint32(AT))))
	AU = 1
	PS = int64(*(*uint16)(unsafe.Add(a, uint32(C+mT<<(uint(AU)%32)))))
	AV = 7
	*(*int64)(unsafe.Add(a, uint32(AT))) = PR | PS<<(uint(base.I64_extend_i32_u(mR&AV))%64)
	AW = l7 + int32(uint32(fg)>>(uint(AS)%32))
	PT = int64(*(*uint8)(unsafe.Add(a, uint32(AW))))
	*(*int64)(unsafe.Add(a, uint32(AW))) = PT | base.I64_extend_i32_u(int32(int64(AR)+int64(int32(-1)<<(uint(mS)%32))))<<(uint(base.I64_extend_i32_u(fg&AV))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = mS + fg
	AX = r + mT<<2
	Js = *(*int32)(unsafe.Add(a, uint32(AX)))
	*(*int32)(unsafe.Add(a, uint32(AX))) = Js + AU
	goto F
D:
	goto gI
gO:
	bm = Ba
	goto gP
gR:
	Jx = int32(*(*uint8)(unsafe.Add(a, uint32(ab+fj))))
	Bc = m1 + Jx<<2
	Jy = *(*int32)(unsafe.Add(a, uint32(Bc)))
	*(*int32)(unsafe.Add(a, uint32(Bc))) = Jy + 1
	fj = fj + 43
	goto gQ
gS:
	QE = *(*float64)(unsafe.Add(a, uint32(m2<<3)+uint32(_consts[0])))
	CT = base.F64_convert_i32_u(m2)
	CU = QE
	goto gT
gV:
	Jz = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fk))))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	CV = base.F64_convert_i32_u(m4)
	if uint32(m4) <= 255 {
		goto hr
	}
	m.StepsLeft = b - 1
	QH = Fn26201(m, CV)
	a = m.M
	b = m.StepsLeft
	CW = QH
hs:
	m3 = m3 + 4
	fk = fk + 1
	nF = base.F64_sub(nF, base.F64_mul(base.F64_add(CW, base.F64_convert_i32_u(Jz)), CV))
	goto gU
hr:
	QG = *(*float64)(unsafe.Add(a, uint32(m4<<3)+uint32(_consts[0])))
	CW = QG
	goto hs
gX:
	Be = l7 + int32(uint32(fl)>>3)
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(Be))))
	fm = fl & 7
	Bf = 8 - fm
	if uint32(bn) < uint32(Bf) {
		goto ht
	}
	aB = Bf
hu:
	fn = -1
	JB = int32(int64(JA&int32(int64(int32(-1)<<(uint(aB+fm)%32))|int64(int32(int64(fn<<(uint(fm)%32))^int64(fn))))) | int64(m5&int32(int64(fn<<(uint(aB)%32))^int64(fn))<<(uint(fm)%32)))
	*(*uint8)(unsafe.Add(a, uint32(Be))) = uint8(JB)
	m5 = int32(uint32(m5) >> (uint(aB) % 32))
	fl = fl + aB
	bn = bn - aB
	goto gW
ht:
	aB = bn
	goto hu
l:
	fx = ab
	bo = bl
	goto ap
gJ:
	if uint32(s) <= 5 {
		goto hv
	}
	if uint32(s) <= 129 {
		goto hw
	}
	if uint32(s) <= 2113 {
		goto hx
	}
	ne = *(*int32)(unsafe.Add(a, uint32(l6)))
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+829)))
	fs = ne + JI
	*(*int32)(unsafe.Add(a, uint32(l6))) = fs
	Bx = 3
	By = l7 + int32(uint32(ne)>>(uint(Bx)%32))
	P8 = int64(*(*uint8)(unsafe.Add(a, uint32(By))))
	P9 = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1018)))
	Bz = 7
	*(*int64)(unsafe.Add(a, uint32(By))) = P8 | P9<<(uint(base.I64_extend_i32_u(ne&Bz))%64)
	BA = l7 + int32(uint32(fs)>>(uint(Bx)%32))
	Qa = int64(*(*uint8)(unsafe.Add(a, uint32(BA))))
	*(*int64)(unsafe.Add(a, uint32(BA))) = Qa | base.I64_extend_i32_u(s-2114)<<(uint(base.I64_extend_i32_u(fs&Bz))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = fs + 12
	JJ = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
	*(*int32)(unsafe.Add(a, uint32(l0)+1396)) = JJ + 1
G:
	nf = s
	ng = ap
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nf == 0 {
		goto l
	}
	nh = *(*int32)(unsafe.Add(a, uint32(l6)))
	BB = int32(*(*uint8)(unsafe.Add(a, uint32(ng))))
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+BB))))
	*(*int32)(unsafe.Add(a, uint32(l6))) = nh + JK
	BC = l7 + int32(uint32(nh)>>3)
	Qb = int64(*(*uint8)(unsafe.Add(a, uint32(BC))))
	ni = 1
	Qc = int64(*(*uint16)(unsafe.Add(a, uint32(bd+BB<<(uint(ni)%32)))))
	*(*int64)(unsafe.Add(a, uint32(BC))) = Qb | Qc<<(uint(base.I64_extend_i32_u(nh&7))%64)
	nf = nf - ni
	ng = ng + ni
	goto hy
hv:
	m6 = s | 40
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(D+m6))))
	m7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	Bg = l7 + int32(uint32(m7)>>3)
	P0 = int64(*(*uint8)(unsafe.Add(a, uint32(Bg))))
	Bh = 1
	P1 = int64(*(*uint16)(unsafe.Add(a, uint32(C+m6<<(uint(Bh)%32)))))
	*(*int64)(unsafe.Add(a, uint32(Bg))) = P0 | P1<<(uint(base.I64_extend_i32_u(m7&7))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = JC + m7
	Bi = r + m6<<2
	JD = *(*int32)(unsafe.Add(a, uint32(Bi)))
	*(*int32)(unsafe.Add(a, uint32(Bi))) = JD + Bh
	goto G
hw:
	m8 = *(*int32)(unsafe.Add(a, uint32(l6)))
	Bj = 2
	m9 = s - Bj
	fo = 1
	fp = base.I32_clz(m9) ^ 31 - fo
	Bk = int32(uint32(m9) >> (uint(fp) % 32))
	na = Bk + fp<<(uint(fo)%32) + 42
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(D+na))))
	fq = m8 + JE
	*(*int32)(unsafe.Add(a, uint32(l6))) = fq
	Bl = 3
	Bm = l7 + int32(uint32(m8)>>(uint(Bl)%32))
	P2 = int64(*(*uint8)(unsafe.Add(a, uint32(Bm))))
	P3 = int64(*(*uint16)(unsafe.Add(a, uint32(C+na<<(uint(fo)%32)))))
	Bn = 7
	*(*int64)(unsafe.Add(a, uint32(Bm))) = P2 | P3<<(uint(base.I64_extend_i32_u(m8&Bn))%64)
	Bo = l7 + int32(uint32(fq)>>(uint(Bl)%32))
	P4 = int64(*(*uint8)(unsafe.Add(a, uint32(Bo))))
	*(*int64)(unsafe.Add(a, uint32(Bo))) = P4 | base.I64_extend_i32_u(m9-Bk<<(uint(fp)%32))<<(uint(base.I64_extend_i32_u(fq&Bn))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = fq + fp
	Bp = r + na<<(uint(Bj)%32)
	JF = *(*int32)(unsafe.Add(a, uint32(Bp)))
	*(*int32)(unsafe.Add(a, uint32(Bp))) = JF + fo
	goto G
hx:
	nb = *(*int32)(unsafe.Add(a, uint32(l6)))
	Bq = s - 66
	nc = base.I32_clz(Bq) ^ 31
	nd = nc + 50
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(D+nd))))
	fr = nb + JG
	*(*int32)(unsafe.Add(a, uint32(l6))) = fr
	Br = 3
	Bs = l7 + int32(uint32(nb)>>(uint(Br)%32))
	P5 = int64(*(*uint8)(unsafe.Add(a, uint32(Bs))))
	Bt = 1
	P6 = int64(*(*uint16)(unsafe.Add(a, uint32(C+nd<<(uint(Bt)%32)))))
	Bu = 7
	*(*int64)(unsafe.Add(a, uint32(Bs))) = P5 | P6<<(uint(base.I64_extend_i32_u(nb&Bu))%64)
	Bv = l7 + int32(uint32(fr)>>(uint(Br)%32))
	P7 = int64(*(*uint8)(unsafe.Add(a, uint32(Bv))))
	*(*int64)(unsafe.Add(a, uint32(Bv))) = P7 | base.I64_extend_i32_u(int32(int64(int32(-1)<<(uint(nc)%32))+int64(Bq)))<<(uint(base.I64_extend_i32_u(fr&Bu))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = fr + nc
	Bw = r + nd<<2
	JH = *(*int32)(unsafe.Add(a, uint32(Bw)))
	*(*int32)(unsafe.Add(a, uint32(Bw))) = JH + Bt
	goto G
gK:
	BD = l7 + int32(uint32(ao)>>3)
	JL = int32(*(*uint8)(unsafe.Add(a, uint32(BD))))
	BE = -1
	BF = 7
	JM = JL & int32(int64(BE<<(uint(ao&BF)%32))^int64(BE))
	*(*uint8)(unsafe.Add(a, uint32(BD))) = uint8(JM)
	*(*int32)(unsafe.Add(a, uint32(l6))) = ao
	ft = ab - ah
	m.StepsLeft = b - 1
	Fn1704(m, ft, 1, l6, l7)
	a = m.M
	b = m.StepsLeft
	JN = *(*int32)(unsafe.Add(a, uint32(l6)))
	BG = JN + BF
	*(*int32)(unsafe.Add(a, uint32(l6))) = BG & -8
	if ft != 0 {
		goto hz
	}
hA:
	JO = *(*int32)(unsafe.Add(a, uint32(l6)))
	BH = 3
	BI = JO + ft<<(uint(BH)%32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = BI
	JP = 0
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(BI)>>(uint(BH)%32))))) = uint8(JP)
	goto l
hz:
	base.MemoryCopy(m, l7+int32(uint32(BG)>>3), ah, ft)
	goto hA
gL:
	nj = *(*int32)(unsafe.Add(a, uint32(l6)))
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+830)))
	fu = nj + JQ
	*(*int32)(unsafe.Add(a, uint32(l6))) = fu
	BJ = 3
	BK = l7 + int32(uint32(nj)>>(uint(BJ)%32))
	Qd = int64(*(*uint8)(unsafe.Add(a, uint32(BK))))
	Qe = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+1020)))
	BL = 7
	*(*int64)(unsafe.Add(a, uint32(BK))) = Qd | Qe<<(uint(base.I64_extend_i32_u(nj&BL))%64)
	BM = l7 + int32(uint32(fu)>>(uint(BJ)%32))
	Qf = int64(*(*uint8)(unsafe.Add(a, uint32(BM))))
	*(*int64)(unsafe.Add(a, uint32(BM))) = Qf | base.I64_extend_i32_u(s-6210)<<(uint(base.I64_extend_i32_u(fu&BL))%64)
	JR = *(*int32)(unsafe.Add(a, uint32(l0)+1400))
	*(*int32)(unsafe.Add(a, uint32(l0)+1400)) = JR + 1
	nl = fu + 14
	goto gM
gH:
	JV = *(*int32)(unsafe.Add(a, uint32(l6)))
	BU = 98304
	if uint32(BU) <= uint32(bo) {
		goto hB
	}
	ad = bo
hC:
	np = *(*int32)(unsafe.Add(a, uint32(l6)))
	nq = np + 1
	*(*int32)(unsafe.Add(a, uint32(l6))) = nq
	nr = 3
	BV = l7 + int32(uint32(np)>>(uint(nr)%32))
	Ql = int64(*(*uint8)(unsafe.Add(a, uint32(BV))))
	*(*int64)(unsafe.Add(a, uint32(BV))) = Ql
	fy = np + nr
	*(*int32)(unsafe.Add(a, uint32(l6))) = fy
	BW = l7 + int32(uint32(nq)>>(uint(nr)%32))
	Qm = int64(*(*uint8)(unsafe.Add(a, uint32(BW))))
	if uint32(ad) < 1048577 {
		goto hD
	}
	BX = 6
hE:
	if uint32(ad) < 65537 {
		goto hF
	}
	ns = BX
hG:
	nt = 7
	*(*int64)(unsafe.Add(a, uint32(BW))) = Qm | base.I64_extend_i32_u(ns-4)<<(uint(base.I64_extend_i32_u(nq&nt))%64)
	fz = fy + ns<<2
	*(*int32)(unsafe.Add(a, uint32(l6))) = fz
	BY = 3
	BZ = l7 + int32(uint32(fy)>>(uint(BY)%32))
	Qn = int64(*(*uint8)(unsafe.Add(a, uint32(BZ))))
	B0 = 1
	*(*int64)(unsafe.Add(a, uint32(BZ))) = Qn | base.I64_extend_i32_u(ad-B0)<<(uint(base.I64_extend_i32_u(fy&nt))%64)
	*(*int32)(unsafe.Add(a, uint32(l6))) = fz + B0
	B1 = l7 + int32(uint32(fz)>>(uint(BY)%32))
	Qo = int64(*(*uint8)(unsafe.Add(a, uint32(B1))))
	*(*int64)(unsafe.Add(a, uint32(B1))) = Qo | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(fz&nt))%64)
	B2 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = B2 + 13
	B3 = l7 + int32(uint32(B2)>>3)
	Qp = int64(*(*uint8)(unsafe.Add(a, uint32(B3))))
	*(*int64)(unsafe.Add(a, uint32(B3))) = Qp
	nu = 0
	ax = l0 + 6284
	base.MemoryFill(m, ax, nu, int32(1024))
	if 32768 <= uint32(ad) {
		goto hH
	}
	fB = nu
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == fB {
		goto hJ
	}
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(fx+fB))))
	B9 = ax + JY<<2
	JZ = *(*int32)(unsafe.Add(a, uint32(B9)))
	Ca = 1
	*(*int32)(unsafe.Add(a, uint32(B9))) = JZ + Ca
	fB = fB + Ca
	goto hI
hB:
	ad = BU
	goto hC
hD:
	BX = 5
	goto hE
hF:
	ns = 4
	goto hG
hK:
	m.StepsLeft = b - 1
	Fn1708(m, l0, l6, l7)
	a = m.M
	b = m.StepsLeft
	zb = J2
	ah = fx
	zc = bo
	lQ = ad
	ao = JV
	goto gj
au:
	m.StepsLeft = b - 1
	Fn1676(m, l0+2180, ax, nz, 8, l0, bd, l6, l7)
	a = m.M
	b = m.StepsLeft
	Cg = 0
	fE = Cg
	fF = Cg
	nA = ax
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fF != 256 {
		goto hM
	}
	J2 = base.I32_div_u_s(fE*125, nz)
	goto hK
hN:
	J0 = base.I32_div_u_s(ad+28, int32(29))
	nx = J0
	fD = 0
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fD == 1024 {
		nz = nx
		goto au
	}
	Cb = fD + ax
	Cc = 11
	ny = *(*int32)(unsafe.Add(a, uint32(Cb)))
	if uint32(Cc) <= uint32(ny) {
		goto hP
	}
	Cd = ny
hQ:
	Ce = 1
	Cf = Cd<<(uint(Ce)%32) | Ce
	*(*int32)(unsafe.Add(a, uint32(Cb))) = Cf + ny
	nx = nx + Cf
	fD = fD + 4
	goto hO
hH:
	fA = nu
hR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ad) <= uint32(fA) {
		goto hN
	}
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(fx+fA))))
	B4 = ax + JW<<2
	JX = *(*int32)(unsafe.Add(a, uint32(B4)))
	*(*int32)(unsafe.Add(a, uint32(B4))) = JX + 1
	fA = fA + 29
	goto hR
hJ:
	nv = ad
	fC = 0
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fC == 1024 {
		nz = nv
		goto au
	}
	B5 = fC + ax
	B6 = 11
	nw = *(*int32)(unsafe.Add(a, uint32(B5)))
	if uint32(B6) <= uint32(nw) {
		goto hT
	}
	B7 = nw
hU:
	B8 = B7 << 1
	*(*int32)(unsafe.Add(a, uint32(B5))) = B8 + nw
	nv = nv + B8
	fC = fC + 4
	goto hS
hT:
	B7 = B6
	goto hU
hP:
	Cd = Cc
	goto hQ
hM:
	Ch = *(*int32)(unsafe.Add(a, uint32(nA)))
	if Ch != 0 {
		goto hV
	}
	Ci = fE
hW:
	fE = Ci
	fF = fF + 1
	nA = nA + 4
	goto hL
hV:
	J1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fF))))
	Ci = Ch*J1 + fE
	goto hW
gF:
	Cj = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2176)) = Cj
	*(*uint8)(unsafe.Add(a, uint32(l0)+1664)) = uint8(Cj)
	m.StepsLeft = b - 1
	Fn1708(m, l0, yP, lF)
	a = m.M
	b = m.StepsLeft
	goto gG
aC:
	Ck = l7 + int32(uint32(aC)>>3)
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(Ck))))
	Cl = -1
	Cm = 7
	J5 = J4 & int32(int64(Cl<<(uint(aC&Cm)%32))^int64(Cl))
	*(*uint8)(unsafe.Add(a, uint32(Ck))) = uint8(J5)
	*(*int32)(unsafe.Add(a, uint32(l6))) = aC
	fG = l1 + l2 - l1
	m.StepsLeft = b - 1
	Fn1704(m, fG, 1, l6, l7)
	a = m.M
	b = m.StepsLeft
	J6 = *(*int32)(unsafe.Add(a, uint32(l6)))
	Cn = J6 + Cm
	*(*int32)(unsafe.Add(a, uint32(l6))) = Cn & -8
	if fG != 0 {
		goto hX
	}
hY:
	J7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	Co = 3
	Cp = J7 + fG<<(uint(Co)%32)
	*(*int32)(unsafe.Add(a, uint32(l6))) = Cp
	J8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l7+int32(uint32(Cp)>>(uint(Co)%32))))) = uint8(J8)
	goto aD
hX:
	base.MemoryCopy(m, l7+int32(uint32(Cn)>>3), l1, fG)
	goto hY
}
func Fn1709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cQ, kR, aI, aJ, kS, n, cR, kT, kU, kV, fm, kW, ce, aK, e, cf int32
	var kX, kY, fn, o, fo, kZ, yu, k0, yv, k1, yw, yx, k2, yy, cS, cT int32
	var fp, k3, k4, cU, fq, fr, k5, yz, yA, k6, ae, cg, fs, ft, yB, yC int32
	var p, k7, fu, k8, fv, k9, la, lb, lc, ba, fw, ld, fx, le, lf, lg int32
	var lh, ch, li, cV, lj, lk, ll, fy, lm, ln, fz, lo, lp, fA, fB, ao int32
	var lq, bb, lr, yD, cW, fC, yE, yF, fD, ls, lt, cX, fE, fF, lu, yG int32
	var yH, lv, ap, cY, fG, fH, yI, yJ, cZ, lw, lx, ly, lz, fI, lA, lB int32
	var c0, fJ, lC, fK, lD, lE, lF, lG, lH, fL, c1, bc, bd, be, q, lI int32
	var fM, lJ, fN, lK, lL, lM, lN, bf, lO, lP, lQ, lR, c2, yK, lS, yL int32
	var lT, fO, fP, fQ, lU, c3, lV, lW, fR, fS, c4, lX, lY, lZ, ma, mb int32
	var mc, yM, md, yN, me, mf, yO, mg, aL, aM, mh, r, c5, mi, mj, mk int32
	var fT, ml, ci, aN, f, cj, mm, mn, fU, s, fV, mo, yP, mp, yQ, mq int32
	var yR, yS, mr, yT, c6, c7, fW, ms, mt, c8, fX, fY, mu, yU, yV, mv int32
	var af, ck, fZ, f0, yW, yX, t, mw, f1, mx, f2, my, mz, mA, mB, bg int32
	var f3, mC, f4, mD, mE, mF, mG, cl, mH, c9, mI, mJ, mK, f5, mL, mM int32
	var f6, mN, mO, f7, f8, aq, mP, bh, mQ, yY, da, f9, yZ, y0, ga, mR int32
	var mS, db, gb, gc, mT, y1, y2, mU, ar, dc, gd, ge, y3, y4, dd, mV int32
	var mW, mX, mY, gf, mZ, m0, de, gg, m1, gh, m2, m3, m4, m5, m6, gi int32
	var df, bi, bj, bk, u, m7, gj, m8, gk, m9, na, nb, nc, bl, nd, ne int32
	var nf, ng, dg, y5, nh, y6, ni, gl, gm, gn, nj, dh, nk, nl, gp, gq int32
	var di, nm, nn, no, np, nq, nr, y7, ns, y8, nt, nu, y9, nv, aO, aP int32
	var nw, v, dj, nx, ny, nz, gr, nA, cm, aQ, g, cn, nB, nC, gs, w int32
	var gt, nD, za, nE, zb, nF, zc, zd, nG, ze, dk, dl, gu, nH, nI, dm int32
	var gv, gw, nJ, zf, zg, nK, ag, co, gx, gy, zh, zi, x, nL, gz, nM int32
	var gA, nN, nO, nP, nQ, bm, gB, nR, gC, nS, nT, nU, nV, cp, nW, dn int32
	var nX, nY, nZ, gD, n0, n1, gE, n2, n3, gF, gG, as, n4, bn, n5, zj int32
	var do, gH, zk, zl, gI, n6, n7, dp, gJ, gK, n8, zm, zn, n9, at, dq int32
	var gL, gM, zo, zp, dr, oa, ob, oc, od, gN, oe, of, ds, gO, og, gP int32
	var oh, oi, oj, ok, ol, gQ, dt, bo, bp, bq, y, om, gR, on, gS, oo int32
	var op, oq, or, br, os, ot, ou, ov, du, zq, ow, zr, ox, gT, gU, gV int32
	var oy, dv, oz, oA, gW, gX, dw, oB, oC, oD, oE, oF, oG, zs, oH, zt int32
	var oI, oJ, zu, oK, aR, aS, oL, z, dx, oM, oN, oO, gY, oP, cq, aT int32
	var h, cr, oQ, oR, gZ, A, g0, oS, zv, oT, zw, oU, zx, zy, oV, zz int32
	var dy, dz, g1, oW, oX, dA, g2, g3, oY, zA, zB, oZ, ah, cs, g4, g5 int32
	var zC, zD, B, o0, g6, o1, g7, o2, o3, o4, o5, bs, g8, o6, g9, o7 int32
	var o8, o9, pa, ct, pb, dB, pc, pd, pe, ha, pf, pg, hb, ph, pi, hc int32
	var hd, au, pj, bt, pk, zE, dC, he, zF, zG, hf, pl, pm, dD, hg, hh int32
	var pn, zH, zI, po, av, dE, hi, hj, zJ, zK, dF, pp, pq, pr, ps, hk int32
	var pt, pu, dG, hl, pv, hm, pw, px, py, pz, pA, hn, dH, bu, bv, bw int32
	var C, pB, ho, pC, hp, pD, pE, pF, pG, bx, pH, pI, pJ, pK, dI, zL int32
	var pL, zM, pM, hq, hr, hs, pN, dJ, pO, pP, ht, hu, dK, pQ, pR, pS int32
	var pT, pU, pV, zN, pW, zO, pX, pY, zP, pZ, aU, aV, p0, D, dL, p1 int32
	var p2, p3, hv, p4, cu, aW, i, cv, p5, p6, hw, E, hx, p7, zQ, p8 int32
	var zR, p9, zS, zT, qa, zU, dM, dN, hy, qb, qc, dO, hz, hA, qd, zV int32
	var zW, qe, ai, cw, hB, hC, zX, zY, F, qf, hD, qg, hE, qh, qi, qj int32
	var qk, by, hF, ql, hG, qm, qn, qo, qp, cx, qq, dP, qr, qs, qt, hH int32
	var qu, qv, hI, qw, qx, hJ, hK, aw, qy, bz, qz, zZ, dQ, hL, z0, z1 int32
	var hM, qA, qB, dR, hN, hO, qC, z2, z3, qD, ax, dS, hP, hQ, z4, z5 int32
	var dT, qE, qF, qG, qH, hR, qI, qJ, dU, hS, qK, hT, qL, qM, qN, qO int32
	var qP, hU, dV, bA, bB, bC, G, qQ, hV, qR, hW, qS, qT, qU, qV, bD int32
	var qW, qX, qY, qZ, dW, z6, q0, z7, q1, hX, hY, hZ, q2, dX, q3, q4 int32
	var h0, h1, dY, q5, q6, q7, q8, q9, ra, z8, rb, z9, rc, rd, Aa, re int32
	var aX, aY, rf, H, dZ, rg, rh, ri, h2, rj, cy, aZ, j, cz, rk, rl int32
	var h3, I, h4, rm, Ab, rn, Ac, ro, Ad, Ae, rp, Af, d0, d1, h5, rq int32
	var rr, d2, h6, h7, rs, Ag, Ah, rt, aj, cA, h8, h9, Ai, Aj, J, ru int32
	var ia, rv, ib, rw, rx, ry, rz, bE, ic, rA, id, rB, rC, rD, rE, cB int32
	var rF, d3, rG, rH, rI, ie, rJ, rK, ig, rL, rM, ih, ii, ay, rN, bF int32
	var rO, Ak, d4, ij, Al, Am, ik, rP, rQ, d5, il, im, rR, An, Ao, rS int32
	var az, d6, in, io, Ap, Aq, d7, rT, rU, rV, rW, ip, rX, rY, d8, iq int32
	var rZ, ir, r0, r1, r2, r3, r4, is, d9, bG, bH, bI, K, r5, it, r6 int32
	var iu, r7, r8, r9, sa, bJ, sb, sc, sd, se, ea, Ar, sf, As, sg, iv int32
	var iw, ix, sh, eb, si, sj, iy, iz, ec, sk, sl, sm, sn, so, sp, At int32
	var sq, Au, sr, ss, Av, st, a0, a1, su, L, ed, sv, sw, sx, iA, sy int32
	var cC, a2, k, cD, sz, sA, iB, N, iC, sB, Aw, sC, Ax, sD, Ay, Az int32
	var sE, AA, ee, ef, iD, sF, sG, eg, iE, iF, sH, AB, AC, sI, ak, cE int32
	var iG, iH, AD, AE, O, sJ, iI, sK, iJ, sL, sM, sN, sO, bK, iK, sP int32
	var iL, sQ, sR, sS, sT, cF, sU, eh, sV, sW, sX, iM, sY, sZ, iN, s0 int32
	var s1, iO, iP, aA, s2, bL, s3, AF, ei, iQ, AG, AH, iR, s4, s5, ej int32
	var iS, iT, s6, AI, AJ, s7, aB, ek, iU, iV, AK, AL, el, s8, s9, ta int32
	var tb, iW, tc, td, em, iX, te, iY, tf, tg, th, ti, tj, iZ, en, bM int32
	var bN, bO, P, tk, i0, tl, i1, tm, tn, to, tp, bP, tq, tr, ts, tt int32
	var eo, AM, tu, AN, tv, i2, i3, i4, tw, ep, tx, ty, i5, i6, eq, tz int32
	var tA, tB, tC, tD, tE, AO, tF, AP, tG, tH, AQ, tI, a3, a4, tJ, Q int32
	var er, tK, tL, tM, i7, tN, cG, a5, l, cH, tO, tP, i8, R, i9, tQ int32
	var AR, tR, AS, tS, AT, AU, tT, AV, es, et, ja, tU, tV, eu, jb, jc int32
	var tW, AW, AX, tX, al, cI, jd, je, AY, AZ, S, tY, jf, tZ, jg, t0 int32
	var t1, t2, t3, bQ, jh, t4, ji, t5, t6, t7, t8, cJ, t9, ev, ua, ub int32
	var uc, jj, ud, ue, jk, uf, ug, jl, jm, aC, uh, bR, ui, A0, ew, jn int32
	var A1, A2, jo, uj, uk, ex, jp, jq, ul, A3, A4, um, aD, ey, jr, js int32
	var A5, A6, ez, un, uo, up, uq, jt, ur, us, eA, ju, ut, jv, uu, uv int32
	var uw, ux, uy, jw, eB, bS, bT, bU, T, uz, jx, uA, jy, uB, uC, uD int32
	var uE, bV, uF, uG, uH, uI, eC, A7, uJ, A8, uK, jz, jA, jB, uL, eD int32
	var uM, uN, jC, jD, eE, uO, uP, uQ, uR, uS, uT, A9, uU, Ba, uV, uW int32
	var Bb, a6, a7, uX, U, eF, uY, uZ, u0, jE, u1, eG, bW, V, eH, u2 int32
	var u3, jF, c, jG, u4, Bc, eI, Bd, Be, Bf, Bg, Bh, u5, Bi, Bj, eJ int32
	var Bk, Bl, Bm, Bn, Bo, eK, eL, u6, u7, u8, eM, jH, jI, u9, Bp, Bq int32
	var va, am, cK, jJ, Br, Bs, W, vb, jK, vc, jL, vd, ve, vf, vg, bX int32
	var jM, vh, jN, vi, vj, vk, vl, cL, vm, jO, vn, vo, vp, jP, vq, vr int32
	var jQ, vs, vt, X, cM, vu, aG, bY, vv, Bt, bZ, jR, Bu, Bv, Bw, Bx int32
	var By, Bz, vw, vx, vy, vz, jS, eN, jT, vA, BA, BB, vB, eO, aE, jU int32
	var BC, BD, eP, vC, vD, vE, vF, jV, vG, vH, eQ, jW, vI, jX, vJ, vK int32
	var vL, vM, b0, b1, b2, Y, vN, jY, vO, jZ, vP, vQ, vR, vS, b3, vT int32
	var vU, vV, vW, eR, BE, vX, BF, vY, j0, j1, j2, vZ, eS, v0, v1, j3 int32
	var j4, eT, v2, v3, v4, v5, v6, v7, BG, v8, BH, v9, wa, BI, a8, a9 int32
	var wb, Z, eU, wc, wd, we, j5, wf, eV, b4, aa, eW, wg, wh, j6, d int32
	var j7, wi, BJ, eX, BK, BL, BM, BN, BO, wj, BP, BQ, eY, BR, BS, BT int32
	var BU, BV, eZ, e0, wk, wl, wm, e1, j8, j9, wn, BW, BX, wo, an, cN int32
	var ka, BY, BZ, ab, wp, kb, wq, kc, wr, ws, wt, wu, b5, kd, wv, ke int32
	var ww, wx, wy, wz, cO, wA, kf, wB, wC, wD, kg, wE, wF, kh, wG, wH int32
	var ac, cP, wI, aH, b6, wJ, B0, b7, ki, B1, B2, B3, B4, B5, B6, wK int32
	var wL, wM, wN, kj, e2, kk, wO, B7, B8, wP, e3, aF, kl, B9, Ca, e4 int32
	var wQ, wR, wS, wT, km, wU, wV, e5, kn, wW, ko, wX, wY, wZ, w0, b8 int32
	var b9, ca, ad, w1, kp, w2, kq, w3, w4, w5, w6, cb, w7, w8, w9, xa int32
	var e6, Cb, xb, Cc, xc, kr, ks, kt, xd, e7, xe, xf, ku, kv, e8, xg int32
	var xh, xi, xj, xk, xl, Cd, xm, Ce, xn, xo, Cf, Cg, xp, Ch, xq, xr int32
	var Ci, Cj, xs, Ck, xt, xu, Cl, e9, kw, xv, xw, xx, xy int32
	var Cm, xz, Cn, kx, xA, xB, fa, ky, xC, xD, Co, Cp, Cq, Cr, Cs, Ct int64
	var xE, Cu, kz, xF, xG, fb, kA, xH, xI, Cv, Cw, Cx, Cy, Cz, CA, xJ int64
	var CB, kB, xK, xL, fc, kC, xM, xN, CC, CD, CE, CF, CG, CH, xO, CI int64
	var kD, xP, xQ, fd, kE, xR, xS, CJ, CK, CL, CM, CN, CO, xT, CP, kF int64
	var xU, xV, fe, kG, xW, xX, CQ, CR, CS, CT, CU, CV, xY, CW, kH, xZ int64
	var x0, ff, kI, x1, x2, CX, CY, CZ, C0, C1, C2, x3, C3, kJ, x4, x5 int64
	var fg, kK, x6, x7, C4, C5, C6, C7, C8, C9, x8, Da, kL, x9, ya, fh int64
	var kM, yb, yc, Db, Dc, Dd, De, Df, Dg, yd, Dh, kN, ye, cc, yf, fi int64
	var fj, kO, Di, Dj, Dk, Dl, Dm, Dn, yg, Do, kP, yh, cd, yi, fk, fl int64
	var kQ, Dp, Dq, Dr, Ds, Dt, Du, yj, Dv int64
	var yk, Dw, yl, Dx, ym, Dy, yn, Dz, yo, DA, yp, DB, yq, DC, yr, DD float64
	var ys, DE, yt, DF float64
	cQ = *(*int32)(unsafe.Add(a, uint32(l8)))
	switch base.I32_clz(l7) - 14 {
	case 0:
		goto br
	case 1:
		goto bs
	case 2:
		goto bt
	case 3:
		goto bu
	case 4:
		goto bv
	case 5:
		goto bw
	case 6:
		goto bx
	case 7:
		goto by
	case 8:
		goto bz
	case 9:
		goto bA
	default:
	}
a:
	Cg = *(*int32)(unsafe.Add(a, uint32(l8)))
	if uint32(l2<<3+31) < uint32(Cg-cQ) {
		goto bB
	}
bC:
	if l3 != 0 {
		goto bD
	}
bE:
	m.StepsLeft = b
	return
br:
	a8 = l1
	a9 = l2
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a9 != 0 {
		goto bG
	}
	goto a
bs:
	a6 = l1
	a7 = l2
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a7 != 0 {
		goto bI
	}
	goto a
bt:
	tI = 0 - l1
	a3 = l1
	a4 = l2
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 != 0 {
		goto bK
	}
	goto a
bu:
	st = 0 - l1
	a0 = l1
	a1 = l2
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 != 0 {
		goto bM
	}
	goto a
bv:
	re = 0 - l1
	aX = l1
	aY = l2
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY != 0 {
		goto bO
	}
	goto a
bw:
	pZ = 0 - l1
	aU = l1
	aV = l2
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 0 {
		goto bQ
	}
	goto a
bx:
	oK = 0 - l1
	aR = l1
	aS = l2
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS != 0 {
		goto bS
	}
	goto a
by:
	nv = 0 - l1
	aO = l1
	aP = l2
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP != 0 {
		goto bU
	}
	goto a
bz:
	mg = 0 - l1
	aL = l1
	aM = l2
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != 0 {
		goto bW
	}
	goto a
bA:
	kR = 0 - l1
	aI = l1
	aJ = l2
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ != 0 {
		goto bY
	}
	goto a
v:
	if uint32(bc) < uint32(cR) {
		goto bZ
	}
	lO = bd
	lP = be
b0:
	lQ = lP - l5
	yk = base.F64_convert_i32_u(n)
	if base.F64_lt(base.F64_convert_i32_u(lQ), base.F64_mul(yk, float64(0.98))) != 0 {
		goto b1
	}
	lR = 0
	base.MemoryFill(m, l0, lR, int32(1024))
	c2 = lR
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c2) < uint32(n) {
		goto b3
	}
	m.StepsLeft = b - 1
	Dw = Fn1669(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	lT = base.F64_lt(Dw, base.F64_div(base.F64_mul(base.F64_mul(yk, float64(8)), float64(0.98)), float64(43)))
b4:
	if lT != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn1704(m, n, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	yM = *(*int32)(unsafe.Add(a, uint32(l8)))
	md = yM + 7
	*(*int32)(unsafe.Add(a, uint32(l8))) = md & -8
	if n != 0 {
		goto b6
	}
b7:
	yN = *(*int32)(unsafe.Add(a, uint32(l8)))
	me = 3
	mf = yN + n<<(uint(me)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = mf
	yO = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(mf)>>(uint(me)%32))))) = uint8(yO)
b8:
	aI = cR
	aJ = aJ - n
	goto bX
bY:
	kS = 131072
	if uint32(kS) <= uint32(aJ) {
		goto b9
	}
	n = aJ
ca:
	cR = aI + n
	if uint32(aJ) < 16 {
		bc = aI
		bd = l4
		be = l5
		goto v
	}
	kT = n - 4
	kU = aJ - 16
	if uint32(kT) < uint32(kU) {
		goto cb
	}
	kV = kU
cc:
	fm = aI + kV
	kW = cR - 4
	ce = -1
	aK = aI
	e = l4
	cf = l5
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Cm = *(*int64)(unsafe.Add(a, uint32(aK)+1))
	kX = 0
	kY = kX - ce
	fn = 32
	o = aK + 1
	xz = Cm
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = o + int32(uint32(fn)>>5)
	if uint32(fm) < uint32(fo) {
		goto ce
	}
	kZ = base.I32_wrap_i64(int64(uint64(xz*2176830425094160384) >> 56))
	Cn = *(*int64)(unsafe.Add(a, uint32(fo)))
	if kX <= kY {
		goto W
	}
	yu = *(*int32)(unsafe.Add(a, uint32(o)))
	k0 = o + kY
	yv = *(*int32)(unsafe.Add(a, uint32(k0)))
	if yu != yv {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l6+kZ<<2))) = o - l1
	cS = k0
cf:
	cT = o - cS
	if 262128 < cT {
		goto X
	}
	fp = 4
	k3 = o + fp
	k4 = k3 + (kW - o)
	cU = 0
	fq = 24
	fr = -1024
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = cU + k3
	if uint32(k4-fp) < uint32(k5) {
		goto Y
	}
	yz = *(*int32)(unsafe.Add(a, uint32(k5)))
	yA = *(*int32)(unsafe.Add(a, uint32(cU+(cS+fp))))
	if yz != yA {
		goto Y
	}
	k6 = 4
	cU = cU + k6
	fq = fq + k6
	fr = fr + 1024
	goto cg
b9:
	n = kS
	goto ca
cb:
	kV = kT
	goto cc
ch:
	ae = fq
	cg = fr
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = o + ae
	ft = fs - 20
	if uint32(k4) <= uint32(ft) {
		goto Z
	}
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(cS+ae-20))))
	yC = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	if yB != yC {
		goto Z
	}
	ae = ae + 1
	cg = cg + 256
	goto ci
ce:
	bc = aK
	bd = e
	be = cf
	goto v
Y:
	goto ch
X:
	fn = fn + 1
	o = fo
	xz = Cn
	goto cd
W:
	k1 = l6 + kZ<<2
	yw = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = o - l1
	yx = *(*int32)(unsafe.Add(a, uint32(o)))
	k2 = l1 + yw
	yy = *(*int32)(unsafe.Add(a, uint32(k2)))
	if yx != yy {
		goto X
	}
	cS = k2
	goto cf
cj:
	p = o - aK
	if uint32(p) < 6 {
		ba = p
		goto b
	}
	if uint32(p) <= 129 {
		goto ck
	}
	if uint32(p) <= 2113 {
		goto cl
	}
	if uint32(p) <= 6209 {
		goto cm
	}
	lc = p << 8
	if uint32(p) <= 22593 {
		goto cn
	}
	ba = lc - 5784041
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if p != 0 {
		goto co
	}
cp:
	if ce != cT {
		goto cq
	}
	lg = ce
	lh = 64
cr:
	ch = ae - 20
	li = o + ch
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = lh
	cV = p + cf
	if uint32(ch) <= 11 {
		goto cs
	}
	if uint32(ch) <= 71 {
		goto ct
	}
	if uint32(ch) <= 135 {
		goto cu
	}
	if uint32(ch) <= 2119 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cg - 540609
aa:
	fz = 16
ab:
	lo = fz + e
	if uint32(fm) <= uint32(li) {
		bc = ft
		bd = lo
		be = cV
		goto v
	}
	kx = *(*int64)(unsafe.Add(a, uint32(fs-23)))
	xA = 56
	lp = 2
	fA = fs + kR
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kx<<24&-4294967296*506832829)>>(uint(xA)%64)))<<(uint(lp)%32)))) = fA - 22
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kx*2176830425094160384)>>(uint(xA)%64)))<<(uint(lp)%32)))) = fA - 21
	fB = lg
	ao = li
	lq = fA - 20
	bb = lo
	xB = kx
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lr = l6 + base.I32_wrap_i64(int64(uint64(xB<<8&-4294967296*506832829)>>56))<<2
	yD = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = lq
	cW = l1 + yD
	fC = ao - cW
	if 262128 < fC {
		ce = fB
		aK = ao
		e = bb
		cf = cV
		goto V
	}
	yE = *(*int32)(unsafe.Add(a, uint32(ao)))
	yF = *(*int32)(unsafe.Add(a, uint32(cW)))
	if yE != yF {
		ce = fB
		aK = ao
		e = bb
		cf = cV
		goto V
	}
	fD = 4
	ls = ao + fD
	lt = ls + (kW - ao)
	cX = 0
	fE = 42
	fF = -512
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = cX + ls
	if uint32(lt-fD) < uint32(lu) {
		goto ac
	}
	yG = *(*int32)(unsafe.Add(a, uint32(lu)))
	yH = *(*int32)(unsafe.Add(a, uint32(cX+(cW+fD))))
	if yG != yH {
		goto ac
	}
	lv = 4
	cX = cX + lv
	fE = fE + lv
	fF = fF + 1024
	goto cx
Z:
	goto cj
ck:
	k7 = 2
	fu = p - k7
	k8 = 1
	fv = base.I32_clz(fu) ^ 31 - k8
	k9 = int32(uint32(fu) >> (uint(fv) % 32))
	ba = (fu-k9<<(uint(fv)%32))<<8 | (k9 + fv<<(uint(k8)%32) + k7)
	goto b
cl:
	la = p - 66
	lb = base.I32_clz(la) ^ 31
	ba = lb | int32(int64(int32(-1)<<(uint(lb)%32))+int64(la))<<8 + 10
	goto b
cm:
	ba = p<<8 - 541163
	goto b
cn:
	ba = lc - 1589738
	goto b
co:
	base.MemoryCopy(m, cf, aK, p)
	goto cp
cq:
	fw = cT + 3
	ld = base.I32_clz(fw) ^ 31
	fx = 1
	le = ld - fx
	lf = int32(uint32(fw)>>(uint(le)%32)) & fx
	lg = cT
	lh = ld<<(uint(fx)%32) | (fw-(lf|2)<<(uint(le)%32))<<8 | lf + 76
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	fz = 12
	goto ab
ct:
	lj = 28
	lk = ae - lj
	ll = 1
	fy = base.I32_clz(lk) ^ 31 - ll
	lm = int32(uint32(lk) >> (uint(fy) % 32))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cg - lm<<(uint(fy)%32)<<8 | (lm + fy<<(uint(ll)%32) + lj)
	fz = 12
	goto ab
cu:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32(ae-28)>>5) + 54 | cg&7936
	goto aa
cv:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 64
	ln = base.I32_clz(ae-92) ^ 31
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(int64(int32(-1)<<(uint(ln)%32))+int64(ae))<<8 | ln - 23500
	goto aa
cy:
	ap = fE
	cY = fF
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = ao + ap
	fH = fG - 38
	if uint32(lt) <= uint32(fH) {
		goto ad
	}
	yI = int32(*(*uint8)(unsafe.Add(a, uint32(ap+cW-38))))
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if yI != yJ {
		goto ad
	}
	ap = ap + 1
	cY = cY + 256
	goto cz
ac:
	goto cy
cA:
	cZ = ap - 38
	lw = cZ + ao
	if uint32(cZ) < 10 {
		c0 = ap
		goto H
	}
	if uint32(cZ) <= 133 {
		goto cB
	}
	if uint32(cZ) <= 2117 {
		goto cC
	}
	c0 = cY - 540609
H:
	*(*int32)(unsafe.Add(a, uint32(bb))) = c0
	fJ = fC + 3
	lC = base.I32_clz(fJ) ^ 31
	fK = 1
	lD = lC - fK
	lE = int32(uint32(fJ)>>(uint(lD)%32)) & fK
	lF = 8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = lC<<(uint(fK)%32) | (fJ-(lE|2)<<(uint(lD)%32))<<(uint(lF)%32) | lE + 76
	lG = bb + lF
	if uint32(fm) <= uint32(lw) {
		bc = fH
		bd = lG
		be = cV
		goto v
	}
	lH = 41
	fa = *(*int64)(unsafe.Add(a, uint32(fG-lH)))
	ky = 56
	fL = 2
	c1 = fG + kR
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fa*2176830425094160384)>>(uint(ky)%64)))<<(uint(fL)%32)))) = c1 - lH
	xC = -4294967296
	xD = 506832829
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fa<<24&xC*xD)>>(uint(ky)%64)))<<(uint(fL)%32)))) = c1 - 40
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fa<<16&xC*xD)>>(uint(ky)%64)))<<(uint(fL)%32)))) = c1 - 39
	fB = fC
	ao = lw
	lq = c1 - 38
	bb = lG
	xB = fa
	goto cw
ad:
	goto cA
cB:
	lx = 44
	ly = ap - lx
	lz = 1
	fI = base.I32_clz(ly) ^ 31 - lz
	lA = int32(uint32(ly) >> (uint(fI) % 32))
	c0 = cY - lA<<(uint(fI)%32)<<8 | (lA + fI<<(uint(lz)%32) + lx)
	goto H
cC:
	lB = base.I32_clz(ap-108) ^ 31
	c0 = int32(int64(int32(-1)<<(uint(lB)%32))+int64(ap))<<8 | lB - 27596
	goto H
bZ:
	q = cR - bc
	if uint32(q) < 6 {
		bf = q
		goto c
	}
	if uint32(q) <= 129 {
		goto cD
	}
	if uint32(q) <= 2113 {
		goto cE
	}
	if uint32(q) <= 6209 {
		goto cF
	}
	lN = q << 8
	if uint32(q) <= 22593 {
		goto cG
	}
	bf = lN - 5784041
c:
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	if q != 0 {
		goto cH
	}
cI:
	lO = bd + 4
	lP = q + be
	goto b0
cD:
	lI = 2
	fM = q - lI
	lJ = 1
	fN = base.I32_clz(fM) ^ 31 - lJ
	lK = int32(uint32(fM) >> (uint(fN) % 32))
	bf = (fM-lK<<(uint(fN)%32))<<8 | (lK + fN<<(uint(lJ)%32) + lI)
	goto c
cE:
	lL = q - 66
	lM = base.I32_clz(lL) ^ 31
	bf = lM | int32(int64(int32(-1)<<(uint(lM)%32))+int64(lL))<<8 + 10
	goto c
cF:
	bf = q<<8 - 541163
	goto c
cG:
	bf = lN - 1589738
	goto c
cH:
	base.MemoryCopy(m, be, bc, q)
	goto cI
b1:
	lT = 1
	goto b4
b3:
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(aI+c2))))
	lS = l0 + yK<<2
	yL = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = yL + 1
	c2 = c2 + 43
	goto b2
b5:
	fO = *(*int32)(unsafe.Add(a, uint32(l8)))
	fP = fO + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = fP
	fQ = 3
	lU = l9 + int32(uint32(fO)>>(uint(fQ)%32))
	Co = int64(*(*uint8)(unsafe.Add(a, uint32(lU))))
	*(*int64)(unsafe.Add(a, uint32(lU))) = Co
	c3 = fO + fQ
	*(*int32)(unsafe.Add(a, uint32(l8))) = c3
	lV = l9 + int32(uint32(fP)>>(uint(fQ)%32))
	Cp = int64(*(*uint8)(unsafe.Add(a, uint32(lV))))
	if uint32(n) < 1048577 {
		goto cJ
	}
	lW = 6
cK:
	if uint32(n) < 65537 {
		goto cL
	}
	fR = lW
cM:
	fS = 7
	*(*int64)(unsafe.Add(a, uint32(lV))) = Cp | base.I64_extend_i32_u(fR-4)<<(uint(base.I64_extend_i32_u(fP&fS))%64)
	c4 = c3 + fR<<2
	*(*int32)(unsafe.Add(a, uint32(l8))) = c4
	lX = 3
	lY = l9 + int32(uint32(c3)>>(uint(lX)%32))
	Cq = int64(*(*uint8)(unsafe.Add(a, uint32(lY))))
	lZ = 1
	*(*int64)(unsafe.Add(a, uint32(lY))) = Cq | base.I64_extend_i32_u(n-lZ)<<(uint(base.I64_extend_i32_u(c3&fS))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = c4 + lZ
	ma = l9 + int32(uint32(c4)>>(uint(lX)%32))
	Cr = int64(*(*uint8)(unsafe.Add(a, uint32(ma))))
	*(*int64)(unsafe.Add(a, uint32(ma))) = Cr | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(c4&fS))%64)
	mb = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = mb + 13
	mc = l9 + int32(uint32(mb)>>3)
	Cs = int64(*(*uint8)(unsafe.Add(a, uint32(mc))))
	*(*int64)(unsafe.Add(a, uint32(mc))) = Cs
	m.StepsLeft = b - 1
	Fn1712(m, l0, l5, lQ, l4, (lO-l4)>>2, l8, l9)
	a = m.M
	b = m.StepsLeft
	goto b8
cJ:
	lW = 5
	goto cK
cL:
	fR = 4
	goto cM
b6:
	base.MemoryCopy(m, l9+int32(uint32(md)>>3), aI, n)
	goto b7
w:
	if uint32(bi) < uint32(c5) {
		goto cN
	}
	nd = bj
	ne = bk
cO:
	nf = ne - l5
	yl = base.F64_convert_i32_u(r)
	if base.F64_lt(base.F64_convert_i32_u(nf), base.F64_mul(yl, float64(0.98))) != 0 {
		goto cP
	}
	ng = 0
	base.MemoryFill(m, l0, ng, int32(1024))
	dg = ng
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dg) < uint32(r) {
		goto cR
	}
	m.StepsLeft = b - 1
	Dx = Fn1669(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	ni = base.F64_lt(Dx, base.F64_div(base.F64_mul(base.F64_mul(yl, float64(8)), float64(0.98)), float64(43)))
cS:
	if ni != 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	Fn1704(m, r, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	y7 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ns = y7 + 7
	*(*int32)(unsafe.Add(a, uint32(l8))) = ns & -8
	if r != 0 {
		goto cU
	}
cV:
	y8 = *(*int32)(unsafe.Add(a, uint32(l8)))
	nt = 3
	nu = y8 + r<<(uint(nt)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = nu
	y9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(nu)>>(uint(nt)%32))))) = uint8(y9)
cW:
	aL = c5
	aM = aM - r
	goto bV
bW:
	mh = 131072
	if uint32(mh) <= uint32(aM) {
		goto cX
	}
	r = aM
cY:
	c5 = aL + r
	if uint32(aM) < 16 {
		bi = aL
		bj = l4
		bk = l5
		goto w
	}
	mi = r - 4
	mj = aM - 16
	if uint32(mi) < uint32(mj) {
		goto cZ
	}
	mk = mj
c0:
	fT = aL + mk
	ml = c5 - 4
	ci = -1
	aN = aL
	f = l4
	cj = l5
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Ct = *(*int64)(unsafe.Add(a, uint32(aN)+1))
	mm = 0
	mn = mm - ci
	fU = 32
	s = aN + 1
	xE = Ct
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = s + int32(uint32(fU)>>5)
	if uint32(fT) < uint32(fV) {
		goto c2
	}
	mo = base.I32_wrap_i64(int64(uint64(xE*2176830425094160384) >> 55))
	Cu = *(*int64)(unsafe.Add(a, uint32(fV)))
	if mm <= mn {
		goto af
	}
	yP = *(*int32)(unsafe.Add(a, uint32(s)))
	mp = s + mn
	yQ = *(*int32)(unsafe.Add(a, uint32(mp)))
	if yP != yQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l6+mo<<2))) = s - l1
	c6 = mp
c3:
	c7 = s - c6
	if 262128 < c7 {
		goto ag
	}
	fW = 4
	ms = s + fW
	mt = ms + (ml - s)
	c8 = 0
	fX = 24
	fY = -1024
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mu = c8 + ms
	if uint32(mt-fW) < uint32(mu) {
		goto ah
	}
	yU = *(*int32)(unsafe.Add(a, uint32(mu)))
	yV = *(*int32)(unsafe.Add(a, uint32(c8+(c6+fW))))
	if yU != yV {
		goto ah
	}
	mv = 4
	c8 = c8 + mv
	fX = fX + mv
	fY = fY + 1024
	goto c4
cX:
	r = mh
	goto cY
cZ:
	mk = mi
	goto c0
c5:
	af = fX
	ck = fY
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = s + af
	f0 = fZ - 20
	if uint32(mt) <= uint32(f0) {
		goto ai
	}
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(c6+af-20))))
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(f0))))
	if yW != yX {
		goto ai
	}
	af = af + 1
	ck = ck + 256
	goto c6
c2:
	bi = aN
	bj = f
	bk = cj
	goto w
ah:
	goto c5
ag:
	fU = fU + 1
	s = fV
	xE = Cu
	goto c1
af:
	mq = l6 + mo<<2
	yR = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = s - l1
	yS = *(*int32)(unsafe.Add(a, uint32(s)))
	mr = l1 + yR
	yT = *(*int32)(unsafe.Add(a, uint32(mr)))
	if yS != yT {
		goto ag
	}
	c6 = mr
	goto c3
c7:
	t = s - aN
	if uint32(t) < 6 {
		bg = t
		goto d
	}
	if uint32(t) <= 129 {
		goto c8
	}
	if uint32(t) <= 2113 {
		goto c9
	}
	if uint32(t) <= 6209 {
		goto da
	}
	mB = t << 8
	if uint32(t) <= 22593 {
		goto db
	}
	bg = mB - 5784041
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if t != 0 {
		goto dc
	}
dd:
	if ci != c7 {
		goto de
	}
	mF = ci
	mG = 64
df:
	cl = af - 20
	mH = s + cl
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = mG
	c9 = t + cj
	if uint32(cl) <= 11 {
		goto dg
	}
	if uint32(cl) <= 71 {
		goto dh
	}
	if uint32(cl) <= 135 {
		goto di
	}
	if uint32(cl) <= 2119 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ck - 540609
aj:
	f6 = 16
ak:
	mN = f6 + f
	if uint32(fT) <= uint32(mH) {
		bi = f0
		bj = mN
		bk = c9
		goto w
	}
	kz = *(*int64)(unsafe.Add(a, uint32(fZ-23)))
	xF = 55
	mO = 2
	f7 = fZ + mg
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kz<<24&-4294967296*506832829)>>(uint(xF)%64)))<<(uint(mO)%32)))) = f7 - 22
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kz*2176830425094160384)>>(uint(xF)%64)))<<(uint(mO)%32)))) = f7 - 21
	f8 = mF
	aq = mH
	mP = f7 - 20
	bh = mN
	xG = kz
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = l6 + base.I32_wrap_i64(int64(uint64(xG<<8&-4294967296*506832829)>>55))<<2
	yY = *(*int32)(unsafe.Add(a, uint32(mQ)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mP
	da = l1 + yY
	f9 = aq - da
	if 262128 < f9 {
		ci = f8
		aN = aq
		f = bh
		cj = c9
		goto ae
	}
	yZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	y0 = *(*int32)(unsafe.Add(a, uint32(da)))
	if yZ != y0 {
		ci = f8
		aN = aq
		f = bh
		cj = c9
		goto ae
	}
	ga = 4
	mR = aq + ga
	mS = mR + (ml - aq)
	db = 0
	gb = 42
	gc = -512
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = db + mR
	if uint32(mS-ga) < uint32(mT) {
		goto al
	}
	y1 = *(*int32)(unsafe.Add(a, uint32(mT)))
	y2 = *(*int32)(unsafe.Add(a, uint32(db+(da+ga))))
	if y1 != y2 {
		goto al
	}
	mU = 4
	db = db + mU
	gb = gb + mU
	gc = gc + 1024
	goto dl
ai:
	goto c7
c8:
	mw = 2
	f1 = t - mw
	mx = 1
	f2 = base.I32_clz(f1) ^ 31 - mx
	my = int32(uint32(f1) >> (uint(f2) % 32))
	bg = (f1-my<<(uint(f2)%32))<<8 | (my + f2<<(uint(mx)%32) + mw)
	goto d
c9:
	mz = t - 66
	mA = base.I32_clz(mz) ^ 31
	bg = mA | int32(int64(int32(-1)<<(uint(mA)%32))+int64(mz))<<8 + 10
	goto d
da:
	bg = t<<8 - 541163
	goto d
db:
	bg = mB - 1589738
	goto d
dc:
	base.MemoryCopy(m, cj, aN, t)
	goto dd
de:
	f3 = c7 + 3
	mC = base.I32_clz(f3) ^ 31
	f4 = 1
	mD = mC - f4
	mE = int32(uint32(f3)>>(uint(mD)%32)) & f4
	mF = c7
	mG = mC<<(uint(f4)%32) | (f3-(mE|2)<<(uint(mD)%32))<<8 | mE + 76
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af
	f6 = 12
	goto ak
dh:
	mI = 28
	mJ = af - mI
	mK = 1
	f5 = base.I32_clz(mJ) ^ 31 - mK
	mL = int32(uint32(mJ) >> (uint(f5) % 32))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ck - mL<<(uint(f5)%32)<<8 | (mL + f5<<(uint(mK)%32) + mI)
	f6 = 12
	goto ak
di:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(uint32(af-28)>>5) + 54 | ck&7936
	goto aj
dj:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 64
	mM = base.I32_clz(af-92) ^ 31
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(int64(int32(-1)<<(uint(mM)%32))+int64(af))<<8 | mM - 23500
	goto aj
dm:
	ar = gb
	dc = gc
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = aq + ar
	ge = gd - 38
	if uint32(mS) <= uint32(ge) {
		goto am
	}
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+da-38))))
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	if y3 != y4 {
		goto am
	}
	ar = ar + 1
	dc = dc + 256
	goto dn
al:
	goto dm
do:
	dd = ar - 38
	mV = dd + aq
	if uint32(dd) < 10 {
		de = ar
		goto I
	}
	if uint32(dd) <= 133 {
		goto dp
	}
	if uint32(dd) <= 2117 {
		goto dq
	}
	de = dc - 540609
I:
	*(*int32)(unsafe.Add(a, uint32(bh))) = de
	gg = f9 + 3
	m1 = base.I32_clz(gg) ^ 31
	gh = 1
	m2 = m1 - gh
	m3 = int32(uint32(gg)>>(uint(m2)%32)) & gh
	m4 = 8
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = m1<<(uint(gh)%32) | (gg-(m3|2)<<(uint(m2)%32))<<(uint(m4)%32) | m3 + 76
	m5 = bh + m4
	if uint32(fT) <= uint32(mV) {
		bi = ge
		bj = m5
		bk = c9
		goto w
	}
	m6 = 41
	fb = *(*int64)(unsafe.Add(a, uint32(gd-m6)))
	kA = 55
	gi = 2
	df = gd + mg
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fb*2176830425094160384)>>(uint(kA)%64)))<<(uint(gi)%32)))) = df - m6
	xH = -4294967296
	xI = 506832829
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fb<<24&xH*xI)>>(uint(kA)%64)))<<(uint(gi)%32)))) = df - 40
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fb<<16&xH*xI)>>(uint(kA)%64)))<<(uint(gi)%32)))) = df - 39
	f8 = f9
	aq = mV
	mP = df - 38
	bh = m5
	xG = fb
	goto dk
am:
	goto do
dp:
	mW = 44
	mX = ar - mW
	mY = 1
	gf = base.I32_clz(mX) ^ 31 - mY
	mZ = int32(uint32(mX) >> (uint(gf) % 32))
	de = dc - mZ<<(uint(gf)%32)<<8 | (mZ + gf<<(uint(mY)%32) + mW)
	goto I
dq:
	m0 = base.I32_clz(ar-108) ^ 31
	de = int32(int64(int32(-1)<<(uint(m0)%32))+int64(ar))<<8 | m0 - 27596
	goto I
cN:
	u = c5 - bi
	if uint32(u) < 6 {
		bl = u
		goto e
	}
	if uint32(u) <= 129 {
		goto dr
	}
	if uint32(u) <= 2113 {
		goto ds
	}
	if uint32(u) <= 6209 {
		goto dt
	}
	nc = u << 8
	if uint32(u) <= 22593 {
		goto du
	}
	bl = nc - 5784041
e:
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl
	if u != 0 {
		goto dv
	}
dw:
	nd = bj + 4
	ne = u + bk
	goto cO
dr:
	m7 = 2
	gj = u - m7
	m8 = 1
	gk = base.I32_clz(gj) ^ 31 - m8
	m9 = int32(uint32(gj) >> (uint(gk) % 32))
	bl = (gj-m9<<(uint(gk)%32))<<8 | (m9 + gk<<(uint(m8)%32) + m7)
	goto e
ds:
	na = u - 66
	nb = base.I32_clz(na) ^ 31
	bl = nb | int32(int64(int32(-1)<<(uint(nb)%32))+int64(na))<<8 + 10
	goto e
dt:
	bl = u<<8 - 541163
	goto e
du:
	bl = nc - 1589738
	goto e
dv:
	base.MemoryCopy(m, bk, bi, u)
	goto dw
cP:
	ni = 1
	goto cS
cR:
	y5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+dg))))
	nh = l0 + y5<<2
	y6 = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = y6 + 1
	dg = dg + 43
	goto cQ
cT:
	gl = *(*int32)(unsafe.Add(a, uint32(l8)))
	gm = gl + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = gm
	gn = 3
	nj = l9 + int32(uint32(gl)>>(uint(gn)%32))
	Cv = int64(*(*uint8)(unsafe.Add(a, uint32(nj))))
	*(*int64)(unsafe.Add(a, uint32(nj))) = Cv
	dh = gl + gn
	*(*int32)(unsafe.Add(a, uint32(l8))) = dh
	nk = l9 + int32(uint32(gm)>>(uint(gn)%32))
	Cw = int64(*(*uint8)(unsafe.Add(a, uint32(nk))))
	if uint32(r) < 1048577 {
		goto dx
	}
	nl = 6
dy:
	if uint32(r) < 65537 {
		goto dz
	}
	gp = nl
dA:
	gq = 7
	*(*int64)(unsafe.Add(a, uint32(nk))) = Cw | base.I64_extend_i32_u(gp-4)<<(uint(base.I64_extend_i32_u(gm&gq))%64)
	di = dh + gp<<2
	*(*int32)(unsafe.Add(a, uint32(l8))) = di
	nm = 3
	nn = l9 + int32(uint32(dh)>>(uint(nm)%32))
	Cx = int64(*(*uint8)(unsafe.Add(a, uint32(nn))))
	no = 1
	*(*int64)(unsafe.Add(a, uint32(nn))) = Cx | base.I64_extend_i32_u(r-no)<<(uint(base.I64_extend_i32_u(dh&gq))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = di + no
	np = l9 + int32(uint32(di)>>(uint(nm)%32))
	Cy = int64(*(*uint8)(unsafe.Add(a, uint32(np))))
	*(*int64)(unsafe.Add(a, uint32(np))) = Cy | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(di&gq))%64)
	nq = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = nq + 13
	nr = l9 + int32(uint32(nq)>>3)
	Cz = int64(*(*uint8)(unsafe.Add(a, uint32(nr))))
	*(*int64)(unsafe.Add(a, uint32(nr))) = Cz
	m.StepsLeft = b - 1
	Fn1712(m, l0, l5, nf, l4, (nd-l4)>>2, l8, l9)
	a = m.M
	b = m.StepsLeft
	goto cW
dx:
	nl = 5
	goto dy
dz:
	gp = 4
	goto dA
cU:
	base.MemoryCopy(m, l9+int32(uint32(ns)>>3), aL, r)
	goto cV
x:
	if uint32(bo) < uint32(dj) {
		goto dB
	}
	os = bp
	ot = bq
dC:
	ou = ot - l5
	ym = base.F64_convert_i32_u(v)
	if base.F64_lt(base.F64_convert_i32_u(ou), base.F64_mul(ym, float64(0.98))) != 0 {
		goto dD
	}
	ov = 0
	base.MemoryFill(m, l0, ov, int32(1024))
	du = ov
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(du) < uint32(v) {
		goto dF
	}
	m.StepsLeft = b - 1
	Dy = Fn1669(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	ox = base.F64_lt(Dy, base.F64_div(base.F64_mul(base.F64_mul(ym, float64(8)), float64(0.98)), float64(43)))
dG:
	if ox != 0 {
		goto dH
	}
	m.StepsLeft = b - 1
	Fn1704(m, v, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	zs = *(*int32)(unsafe.Add(a, uint32(l8)))
	oH = zs + 7
	*(*int32)(unsafe.Add(a, uint32(l8))) = oH & -8
	if v != 0 {
		goto dI
	}
dJ:
	zt = *(*int32)(unsafe.Add(a, uint32(l8)))
	oI = 3
	oJ = zt + v<<(uint(oI)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = oJ
	zu = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(oJ)>>(uint(oI)%32))))) = uint8(zu)
dK:
	aO = dj
	aP = aP - v
	goto bT
bU:
	nw = 131072
	if uint32(nw) <= uint32(aP) {
		goto dL
	}
	v = aP
dM:
	dj = aO + v
	if uint32(aP) < 16 {
		bo = aO
		bp = l4
		bq = l5
		goto x
	}
	nx = v - 4
	ny = aP - 16
	if uint32(nx) < uint32(ny) {
		goto dN
	}
	nz = ny
dO:
	gr = aO + nz
	nA = dj - 4
	cm = -1
	aQ = aO
	g = l4
	cn = l5
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CA = *(*int64)(unsafe.Add(a, uint32(aQ)+1))
	nB = 0
	nC = nB - cm
	gs = 32
	w = aQ + 1
	xJ = CA
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = w + int32(uint32(gs)>>5)
	if uint32(gr) < uint32(gt) {
		goto dQ
	}
	nD = base.I32_wrap_i64(int64(uint64(xJ*2176830425094160384) >> 54))
	CB = *(*int64)(unsafe.Add(a, uint32(gt)))
	if nB <= nC {
		goto ao
	}
	za = *(*int32)(unsafe.Add(a, uint32(w)))
	nE = w + nC
	zb = *(*int32)(unsafe.Add(a, uint32(nE)))
	if za != zb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l6+nD<<2))) = w - l1
	dk = nE
dR:
	dl = w - dk
	if 262128 < dl {
		goto ap
	}
	gu = 4
	nH = w + gu
	nI = nH + (nA - w)
	dm = 0
	gv = 24
	gw = -1024
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nJ = dm + nH
	if uint32(nI-gu) < uint32(nJ) {
		goto aq
	}
	zf = *(*int32)(unsafe.Add(a, uint32(nJ)))
	zg = *(*int32)(unsafe.Add(a, uint32(dm+(dk+gu))))
	if zf != zg {
		goto aq
	}
	nK = 4
	dm = dm + nK
	gv = gv + nK
	gw = gw + 1024
	goto dS
dL:
	v = nw
	goto dM
dN:
	nz = nx
	goto dO
dT:
	ag = gv
	co = gw
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = w + ag
	gy = gx - 20
	if uint32(nI) <= uint32(gy) {
		goto ar
	}
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(dk+ag-20))))
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	if zh != zi {
		goto ar
	}
	ag = ag + 1
	co = co + 256
	goto dU
dQ:
	bo = aQ
	bp = g
	bq = cn
	goto x
aq:
	goto dT
ap:
	gs = gs + 1
	w = gt
	xJ = CB
	goto dP
ao:
	nF = l6 + nD<<2
	zc = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nF))) = w - l1
	zd = *(*int32)(unsafe.Add(a, uint32(w)))
	nG = l1 + zc
	ze = *(*int32)(unsafe.Add(a, uint32(nG)))
	if zd != ze {
		goto ap
	}
	dk = nG
	goto dR
dV:
	x = w - aQ
	if uint32(x) < 6 {
		bm = x
		goto f
	}
	if uint32(x) <= 129 {
		goto dW
	}
	if uint32(x) <= 2113 {
		goto dX
	}
	if uint32(x) <= 6209 {
		goto dY
	}
	nQ = x << 8
	if uint32(x) <= 22593 {
		goto dZ
	}
	bm = nQ - 5784041
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if x != 0 {
		goto d0
	}
d1:
	if cm != dl {
		goto d2
	}
	nU = cm
	nV = 64
d3:
	cp = ag - 20
	nW = w + cp
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = nV
	dn = x + cn
	if uint32(cp) <= 11 {
		goto d4
	}
	if uint32(cp) <= 71 {
		goto d5
	}
	if uint32(cp) <= 135 {
		goto d6
	}
	if uint32(cp) <= 2119 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = co - 540609
as:
	gE = 16
at:
	n2 = gE + g
	if uint32(gr) <= uint32(nW) {
		bo = gy
		bp = n2
		bq = dn
		goto x
	}
	kB = *(*int64)(unsafe.Add(a, uint32(gx-23)))
	xK = 54
	n3 = 2
	gF = gx + nv
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kB<<24&-4294967296*506832829)>>(uint(xK)%64)))<<(uint(n3)%32)))) = gF - 22
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kB*2176830425094160384)>>(uint(xK)%64)))<<(uint(n3)%32)))) = gF - 21
	gG = nU
	as = nW
	n4 = gF - 20
	bn = n2
	xL = kB
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n5 = l6 + base.I32_wrap_i64(int64(uint64(xL<<8&-4294967296*506832829)>>54))<<2
	zj = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n4
	do = l1 + zj
	gH = as - do
	if 262128 < gH {
		cm = gG
		aQ = as
		g = bn
		cn = dn
		goto an
	}
	zk = *(*int32)(unsafe.Add(a, uint32(as)))
	zl = *(*int32)(unsafe.Add(a, uint32(do)))
	if zk != zl {
		cm = gG
		aQ = as
		g = bn
		cn = dn
		goto an
	}
	gI = 4
	n6 = as + gI
	n7 = n6 + (nA - as)
	dp = 0
	gJ = 42
	gK = -512
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n8 = dp + n6
	if uint32(n7-gI) < uint32(n8) {
		goto au
	}
	zm = *(*int32)(unsafe.Add(a, uint32(n8)))
	zn = *(*int32)(unsafe.Add(a, uint32(dp+(do+gI))))
	if zm != zn {
		goto au
	}
	n9 = 4
	dp = dp + n9
	gJ = gJ + n9
	gK = gK + 1024
	goto d9
ar:
	goto dV
dW:
	nL = 2
	gz = x - nL
	nM = 1
	gA = base.I32_clz(gz) ^ 31 - nM
	nN = int32(uint32(gz) >> (uint(gA) % 32))
	bm = (gz-nN<<(uint(gA)%32))<<8 | (nN + gA<<(uint(nM)%32) + nL)
	goto f
dX:
	nO = x - 66
	nP = base.I32_clz(nO) ^ 31
	bm = nP | int32(int64(int32(-1)<<(uint(nP)%32))+int64(nO))<<8 + 10
	goto f
dY:
	bm = x<<8 - 541163
	goto f
dZ:
	bm = nQ - 1589738
	goto f
d0:
	base.MemoryCopy(m, cn, aQ, x)
	goto d1
d2:
	gB = dl + 3
	nR = base.I32_clz(gB) ^ 31
	gC = 1
	nS = nR - gC
	nT = int32(uint32(gB)>>(uint(nS)%32)) & gC
	nU = dl
	nV = nR<<(uint(gC)%32) | (gB-(nT|2)<<(uint(nS)%32))<<8 | nT + 76
	goto d3
d4:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	gE = 12
	goto at
d5:
	nX = 28
	nY = ag - nX
	nZ = 1
	gD = base.I32_clz(nY) ^ 31 - nZ
	n0 = int32(uint32(nY) >> (uint(gD) % 32))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = co - n0<<(uint(gD)%32)<<8 | (n0 + gD<<(uint(nZ)%32) + nX)
	gE = 12
	goto at
d6:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = int32(uint32(ag-28)>>5) + 54 | co&7936
	goto as
d7:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 64
	n1 = base.I32_clz(ag-92) ^ 31
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = int32(int64(int32(-1)<<(uint(n1)%32))+int64(ag))<<8 | n1 - 23500
	goto as
ea:
	at = gJ
	dq = gK
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = as + at
	gM = gL - 38
	if uint32(n7) <= uint32(gM) {
		goto av
	}
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(at+do-38))))
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if zo != zp {
		goto av
	}
	at = at + 1
	dq = dq + 256
	goto eb
au:
	goto ea
ec:
	dr = at - 38
	oa = dr + as
	if uint32(dr) < 10 {
		ds = at
		goto J
	}
	if uint32(dr) <= 133 {
		goto ed
	}
	if uint32(dr) <= 2117 {
		goto ee
	}
	ds = dq - 540609
J:
	*(*int32)(unsafe.Add(a, uint32(bn))) = ds
	gO = gH + 3
	og = base.I32_clz(gO) ^ 31
	gP = 1
	oh = og - gP
	oi = int32(uint32(gO)>>(uint(oh)%32)) & gP
	oj = 8
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = og<<(uint(gP)%32) | (gO-(oi|2)<<(uint(oh)%32))<<(uint(oj)%32) | oi + 76
	ok = bn + oj
	if uint32(gr) <= uint32(oa) {
		bo = gM
		bp = ok
		bq = dn
		goto x
	}
	ol = 41
	fc = *(*int64)(unsafe.Add(a, uint32(gL-ol)))
	kC = 54
	gQ = 2
	dt = gL + nv
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fc*2176830425094160384)>>(uint(kC)%64)))<<(uint(gQ)%32)))) = dt - ol
	xM = -4294967296
	xN = 506832829
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fc<<24&xM*xN)>>(uint(kC)%64)))<<(uint(gQ)%32)))) = dt - 40
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fc<<16&xM*xN)>>(uint(kC)%64)))<<(uint(gQ)%32)))) = dt - 39
	gG = gH
	as = oa
	n4 = dt - 38
	bn = ok
	xL = fc
	goto d8
av:
	goto ec
ed:
	ob = 44
	oc = at - ob
	od = 1
	gN = base.I32_clz(oc) ^ 31 - od
	oe = int32(uint32(oc) >> (uint(gN) % 32))
	ds = dq - oe<<(uint(gN)%32)<<8 | (oe + gN<<(uint(od)%32) + ob)
	goto J
ee:
	of = base.I32_clz(at-108) ^ 31
	ds = int32(int64(int32(-1)<<(uint(of)%32))+int64(at))<<8 | of - 27596
	goto J
dB:
	y = dj - bo
	if uint32(y) < 6 {
		br = y
		goto g
	}
	if uint32(y) <= 129 {
		goto ef
	}
	if uint32(y) <= 2113 {
		goto eg
	}
	if uint32(y) <= 6209 {
		goto eh
	}
	or = y << 8
	if uint32(y) <= 22593 {
		goto ei
	}
	br = or - 5784041
g:
	*(*int32)(unsafe.Add(a, uint32(bp))) = br
	if y != 0 {
		goto ej
	}
ek:
	os = bp + 4
	ot = y + bq
	goto dC
ef:
	om = 2
	gR = y - om
	on = 1
	gS = base.I32_clz(gR) ^ 31 - on
	oo = int32(uint32(gR) >> (uint(gS) % 32))
	br = (gR-oo<<(uint(gS)%32))<<8 | (oo + gS<<(uint(on)%32) + om)
	goto g
eg:
	op = y - 66
	oq = base.I32_clz(op) ^ 31
	br = oq | int32(int64(int32(-1)<<(uint(oq)%32))+int64(op))<<8 + 10
	goto g
eh:
	br = y<<8 - 541163
	goto g
ei:
	br = or - 1589738
	goto g
ej:
	base.MemoryCopy(m, bq, bo, y)
	goto ek
dD:
	ox = 1
	goto dG
dF:
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(aO+du))))
	ow = l0 + zq<<2
	zr = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = zr + 1
	du = du + 43
	goto dE
dH:
	gT = *(*int32)(unsafe.Add(a, uint32(l8)))
	gU = gT + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = gU
	gV = 3
	oy = l9 + int32(uint32(gT)>>(uint(gV)%32))
	CC = int64(*(*uint8)(unsafe.Add(a, uint32(oy))))
	*(*int64)(unsafe.Add(a, uint32(oy))) = CC
	dv = gT + gV
	*(*int32)(unsafe.Add(a, uint32(l8))) = dv
	oz = l9 + int32(uint32(gU)>>(uint(gV)%32))
	CD = int64(*(*uint8)(unsafe.Add(a, uint32(oz))))
	if uint32(v) < 1048577 {
		goto el
	}
	oA = 6
em:
	if uint32(v) < 65537 {
		goto en
	}
	gW = oA
eo:
	gX = 7
	*(*int64)(unsafe.Add(a, uint32(oz))) = CD | base.I64_extend_i32_u(gW-4)<<(uint(base.I64_extend_i32_u(gU&gX))%64)
	dw = dv + gW<<2
	*(*int32)(unsafe.Add(a, uint32(l8))) = dw
	oB = 3
	oC = l9 + int32(uint32(dv)>>(uint(oB)%32))
	CE = int64(*(*uint8)(unsafe.Add(a, uint32(oC))))
	oD = 1
	*(*int64)(unsafe.Add(a, uint32(oC))) = CE | base.I64_extend_i32_u(v-oD)<<(uint(base.I64_extend_i32_u(dv&gX))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = dw + oD
	oE = l9 + int32(uint32(dw)>>(uint(oB)%32))
	CF = int64(*(*uint8)(unsafe.Add(a, uint32(oE))))
	*(*int64)(unsafe.Add(a, uint32(oE))) = CF | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(dw&gX))%64)
	oF = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = oF + 13
	oG = l9 + int32(uint32(oF)>>3)
	CG = int64(*(*uint8)(unsafe.Add(a, uint32(oG))))
	*(*int64)(unsafe.Add(a, uint32(oG))) = CG
	m.StepsLeft = b - 1
	Fn1712(m, l0, l5, ou, l4, (os-l4)>>2, l8, l9)
	a = m.M
	b = m.StepsLeft
	goto dK
el:
	oA = 5
	goto em
en:
	gW = 4
	goto eo
dI:
	base.MemoryCopy(m, l9+int32(uint32(oH)>>3), aO, v)
	goto dJ
y:
	if uint32(bu) < uint32(dx) {
		goto ep
	}
	pH = bv
	pI = bw
eq:
	pJ = pI - l5
	yn = base.F64_convert_i32_u(z)
	if base.F64_lt(base.F64_convert_i32_u(pJ), base.F64_mul(yn, float64(0.98))) != 0 {
		goto er
	}
	pK = 0
	base.MemoryFill(m, l0, pK, int32(1024))
	dI = pK
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dI) < uint32(z) {
		goto et
	}
	m.StepsLeft = b - 1
	Dz = Fn1669(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	pM = base.F64_lt(Dz, base.F64_div(base.F64_mul(base.F64_mul(yn, float64(8)), float64(0.98)), float64(43)))
eu:
	if pM != 0 {
		goto ev
	}
	m.StepsLeft = b - 1
	Fn1704(m, z, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	zN = *(*int32)(unsafe.Add(a, uint32(l8)))
	pW = zN + 7
	*(*int32)(unsafe.Add(a, uint32(l8))) = pW & -8
	if z != 0 {
		goto ew
	}
ex:
	zO = *(*int32)(unsafe.Add(a, uint32(l8)))
	pX = 3
	pY = zO + z<<(uint(pX)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = pY
	zP = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(pY)>>(uint(pX)%32))))) = uint8(zP)
ey:
	aR = dx
	aS = aS - z
	goto bR
bS:
	oL = 131072
	if uint32(oL) <= uint32(aS) {
		goto ez
	}
	z = aS
eA:
	dx = aR + z
	if uint32(aS) < 16 {
		bu = aR
		bv = l4
		bw = l5
		goto y
	}
	oM = z - 4
	oN = aS - 16
	if uint32(oM) < uint32(oN) {
		goto eB
	}
	oO = oN
eC:
	gY = aR + oO
	oP = dx - 4
	cq = -1
	aT = aR
	h = l4
	cr = l5
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CH = *(*int64)(unsafe.Add(a, uint32(aT)+1))
	oQ = 0
	oR = oQ - cq
	gZ = 32
	A = aT + 1
	xO = CH
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = A + int32(uint32(gZ)>>5)
	if uint32(gY) < uint32(g0) {
		goto eE
	}
	oS = base.I32_wrap_i64(int64(uint64(xO*2176830425094160384) >> 53))
	CI = *(*int64)(unsafe.Add(a, uint32(g0)))
	if oQ <= oR {
		goto ax
	}
	zv = *(*int32)(unsafe.Add(a, uint32(A)))
	oT = A + oR
	zw = *(*int32)(unsafe.Add(a, uint32(oT)))
	if zv != zw {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l6+oS<<2))) = A - l1
	dy = oT
eF:
	dz = A - dy
	if 262128 < dz {
		goto ay
	}
	g1 = 4
	oW = A + g1
	oX = oW + (oP - A)
	dA = 0
	g2 = 24
	g3 = -1024
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = dA + oW
	if uint32(oX-g1) < uint32(oY) {
		goto az
	}
	zA = *(*int32)(unsafe.Add(a, uint32(oY)))
	zB = *(*int32)(unsafe.Add(a, uint32(dA+(dy+g1))))
	if zA != zB {
		goto az
	}
	oZ = 4
	dA = dA + oZ
	g2 = g2 + oZ
	g3 = g3 + 1024
	goto eG
ez:
	z = oL
	goto eA
eB:
	oO = oM
	goto eC
eH:
	ah = g2
	cs = g3
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = A + ah
	g5 = g4 - 20
	if uint32(oX) <= uint32(g5) {
		goto aA
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(dy+ah-20))))
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	if zC != zD {
		goto aA
	}
	ah = ah + 1
	cs = cs + 256
	goto eI
eE:
	bu = aT
	bv = h
	bw = cr
	goto y
az:
	goto eH
ay:
	gZ = gZ + 1
	A = g0
	xO = CI
	goto eD
ax:
	oU = l6 + oS<<2
	zx = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = A - l1
	zy = *(*int32)(unsafe.Add(a, uint32(A)))
	oV = l1 + zx
	zz = *(*int32)(unsafe.Add(a, uint32(oV)))
	if zy != zz {
		goto ay
	}
	dy = oV
	goto eF
eJ:
	B = A - aT
	if uint32(B) < 6 {
		bs = B
		goto h
	}
	if uint32(B) <= 129 {
		goto eK
	}
	if uint32(B) <= 2113 {
		goto eL
	}
	if uint32(B) <= 6209 {
		goto eM
	}
	o5 = B << 8
	if uint32(B) <= 22593 {
		goto eN
	}
	bs = o5 - 5784041
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if B != 0 {
		goto eO
	}
eP:
	if cq != dz {
		goto eQ
	}
	o9 = cq
	pa = 64
eR:
	ct = ah - 20
	pb = A + ct
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = pa
	dB = B + cr
	if uint32(ct) <= 11 {
		goto eS
	}
	if uint32(ct) <= 71 {
		goto eT
	}
	if uint32(ct) <= 135 {
		goto eU
	}
	if uint32(ct) <= 2119 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cs - 540609
aB:
	hb = 16
aC:
	ph = hb + h
	if uint32(gY) <= uint32(pb) {
		bu = g5
		bv = ph
		bw = dB
		goto y
	}
	kD = *(*int64)(unsafe.Add(a, uint32(g4-23)))
	xP = 53
	pi = 2
	hc = g4 + oK
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kD<<24&-4294967296*506832829)>>(uint(xP)%64)))<<(uint(pi)%32)))) = hc - 22
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kD*2176830425094160384)>>(uint(xP)%64)))<<(uint(pi)%32)))) = hc - 21
	hd = o9
	au = pb
	pj = hc - 20
	bt = ph
	xQ = kD
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pk = l6 + base.I32_wrap_i64(int64(uint64(xQ<<8&-4294967296*506832829)>>53))<<2
	zE = *(*int32)(unsafe.Add(a, uint32(pk)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pj
	dC = l1 + zE
	he = au - dC
	if 262128 < he {
		cq = hd
		aT = au
		h = bt
		cr = dB
		goto aw
	}
	zF = *(*int32)(unsafe.Add(a, uint32(au)))
	zG = *(*int32)(unsafe.Add(a, uint32(dC)))
	if zF != zG {
		cq = hd
		aT = au
		h = bt
		cr = dB
		goto aw
	}
	hf = 4
	pl = au + hf
	pm = pl + (oP - au)
	dD = 0
	hg = 42
	hh = -512
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pn = dD + pl
	if uint32(pm-hf) < uint32(pn) {
		goto aD
	}
	zH = *(*int32)(unsafe.Add(a, uint32(pn)))
	zI = *(*int32)(unsafe.Add(a, uint32(dD+(dC+hf))))
	if zH != zI {
		goto aD
	}
	po = 4
	dD = dD + po
	hg = hg + po
	hh = hh + 1024
	goto eX
aA:
	goto eJ
eK:
	o0 = 2
	g6 = B - o0
	o1 = 1
	g7 = base.I32_clz(g6) ^ 31 - o1
	o2 = int32(uint32(g6) >> (uint(g7) % 32))
	bs = (g6-o2<<(uint(g7)%32))<<8 | (o2 + g7<<(uint(o1)%32) + o0)
	goto h
eL:
	o3 = B - 66
	o4 = base.I32_clz(o3) ^ 31
	bs = o4 | int32(int64(int32(-1)<<(uint(o4)%32))+int64(o3))<<8 + 10
	goto h
eM:
	bs = B<<8 - 541163
	goto h
eN:
	bs = o5 - 1589738
	goto h
eO:
	base.MemoryCopy(m, cr, aT, B)
	goto eP
eQ:
	g8 = dz + 3
	o6 = base.I32_clz(g8) ^ 31
	g9 = 1
	o7 = o6 - g9
	o8 = int32(uint32(g8)>>(uint(o7)%32)) & g9
	o9 = dz
	pa = o6<<(uint(g9)%32) | (g8-(o8|2)<<(uint(o7)%32))<<8 | o8 + 76
	goto eR
eS:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah
	hb = 12
	goto aC
eT:
	pc = 28
	pd = ah - pc
	pe = 1
	ha = base.I32_clz(pd) ^ 31 - pe
	pf = int32(uint32(pd) >> (uint(ha) % 32))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cs - pf<<(uint(ha)%32)<<8 | (pf + ha<<(uint(pe)%32) + pc)
	hb = 12
	goto aC
eU:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = int32(uint32(ah-28)>>5) + 54 | cs&7936
	goto aB
eV:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 64
	pg = base.I32_clz(ah-92) ^ 31
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = int32(int64(int32(-1)<<(uint(pg)%32))+int64(ah))<<8 | pg - 23500
	goto aB
eY:
	av = hg
	dE = hh
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = au + av
	hj = hi - 38
	if uint32(pm) <= uint32(hj) {
		goto aE
	}
	zJ = int32(*(*uint8)(unsafe.Add(a, uint32(av+dC-38))))
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	if zJ != zK {
		goto aE
	}
	av = av + 1
	dE = dE + 256
	goto eZ
aD:
	goto eY
e0:
	dF = av - 38
	pp = dF + au
	if uint32(dF) < 10 {
		dG = av
		goto K
	}
	if uint32(dF) <= 133 {
		goto e1
	}
	if uint32(dF) <= 2117 {
		goto e2
	}
	dG = dE - 540609
K:
	*(*int32)(unsafe.Add(a, uint32(bt))) = dG
	hl = he + 3
	pv = base.I32_clz(hl) ^ 31
	hm = 1
	pw = pv - hm
	px = int32(uint32(hl)>>(uint(pw)%32)) & hm
	py = 8
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = pv<<(uint(hm)%32) | (hl-(px|2)<<(uint(pw)%32))<<(uint(py)%32) | px + 76
	pz = bt + py
	if uint32(gY) <= uint32(pp) {
		bu = hj
		bv = pz
		bw = dB
		goto y
	}
	pA = 41
	fd = *(*int64)(unsafe.Add(a, uint32(hi-pA)))
	kE = 53
	hn = 2
	dH = hi + oK
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fd*2176830425094160384)>>(uint(kE)%64)))<<(uint(hn)%32)))) = dH - pA
	xR = -4294967296
	xS = 506832829
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fd<<24&xR*xS)>>(uint(kE)%64)))<<(uint(hn)%32)))) = dH - 40
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fd<<16&xR*xS)>>(uint(kE)%64)))<<(uint(hn)%32)))) = dH - 39
	hd = he
	au = pp
	pj = dH - 38
	bt = pz
	xQ = fd
	goto eW
aE:
	goto e0
e1:
	pq = 44
	pr = av - pq
	ps = 1
	hk = base.I32_clz(pr) ^ 31 - ps
	pt = int32(uint32(pr) >> (uint(hk) % 32))
	dG = dE - pt<<(uint(hk)%32)<<8 | (pt + hk<<(uint(ps)%32) + pq)
	goto K
e2:
	pu = base.I32_clz(av-108) ^ 31
	dG = int32(int64(int32(-1)<<(uint(pu)%32))+int64(av))<<8 | pu - 27596
	goto K
ep:
	C = dx - bu
	if uint32(C) < 6 {
		bx = C
		goto i
	}
	if uint32(C) <= 129 {
		goto e3
	}
	if uint32(C) <= 2113 {
		goto e4
	}
	if uint32(C) <= 6209 {
		goto e5
	}
	pG = C << 8
	if uint32(C) <= 22593 {
		goto e6
	}
	bx = pG - 5784041
i:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx
	if C != 0 {
		goto e7
	}
e8:
	pH = bv + 4
	pI = C + bw
	goto eq
e3:
	pB = 2
	ho = C - pB
	pC = 1
	hp = base.I32_clz(ho) ^ 31 - pC
	pD = int32(uint32(ho) >> (uint(hp) % 32))
	bx = (ho-pD<<(uint(hp)%32))<<8 | (pD + hp<<(uint(pC)%32) + pB)
	goto i
e4:
	pE = C - 66
	pF = base.I32_clz(pE) ^ 31
	bx = pF | int32(int64(int32(-1)<<(uint(pF)%32))+int64(pE))<<8 + 10
	goto i
e5:
	bx = C<<8 - 541163
	goto i
e6:
	bx = pG - 1589738
	goto i
e7:
	base.MemoryCopy(m, bw, bu, C)
	goto e8
er:
	pM = 1
	goto eu
et:
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(aR+dI))))
	pL = l0 + zL<<2
	zM = *(*int32)(unsafe.Add(a, uint32(pL)))
	*(*int32)(unsafe.Add(a, uint32(pL))) = zM + 1
	dI = dI + 43
	goto es
ev:
	hq = *(*int32)(unsafe.Add(a, uint32(l8)))
	hr = hq + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = hr
	hs = 3
	pN = l9 + int32(uint32(hq)>>(uint(hs)%32))
	CJ = int64(*(*uint8)(unsafe.Add(a, uint32(pN))))
	*(*int64)(unsafe.Add(a, uint32(pN))) = CJ
	dJ = hq + hs
	*(*int32)(unsafe.Add(a, uint32(l8))) = dJ
	pO = l9 + int32(uint32(hr)>>(uint(hs)%32))
	CK = int64(*(*uint8)(unsafe.Add(a, uint32(pO))))
	if uint32(z) < 1048577 {
		goto e9
	}
	pP = 6
fa:
	if uint32(z) < 65537 {
		goto fb
	}
	ht = pP
fc:
	hu = 7
	*(*int64)(unsafe.Add(a, uint32(pO))) = CK | base.I64_extend_i32_u(ht-4)<<(uint(base.I64_extend_i32_u(hr&hu))%64)
	dK = dJ + ht<<2
	*(*int32)(unsafe.Add(a, uint32(l8))) = dK
	pQ = 3
	pR = l9 + int32(uint32(dJ)>>(uint(pQ)%32))
	CL = int64(*(*uint8)(unsafe.Add(a, uint32(pR))))
	pS = 1
	*(*int64)(unsafe.Add(a, uint32(pR))) = CL | base.I64_extend_i32_u(z-pS)<<(uint(base.I64_extend_i32_u(dJ&hu))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = dK + pS
	pT = l9 + int32(uint32(dK)>>(uint(pQ)%32))
	CM = int64(*(*uint8)(unsafe.Add(a, uint32(pT))))
	*(*int64)(unsafe.Add(a, uint32(pT))) = CM | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(dK&hu))%64)
	pU = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = pU + 13
	pV = l9 + int32(uint32(pU)>>3)
	CN = int64(*(*uint8)(unsafe.Add(a, uint32(pV))))
	*(*int64)(unsafe.Add(a, uint32(pV))) = CN
	m.StepsLeft = b - 1
	Fn1712(m, l0, l5, pJ, l4, (pH-l4)>>2, l8, l9)
	a = m.M
	b = m.StepsLeft
	goto ey
e9:
	pP = 5
	goto fa
fb:
	ht = 4
	goto fc
ew:
	base.MemoryCopy(m, l9+int32(uint32(pW)>>3), aR, z)
	goto ex
z:
	if uint32(bA) < uint32(dL) {
		goto fd
	}
	qW = bB
	qX = bC
fe:
	qY = qX - l5
	yo = base.F64_convert_i32_u(D)
	if base.F64_lt(base.F64_convert_i32_u(qY), base.F64_mul(yo, float64(0.98))) != 0 {
		goto ff
	}
	qZ = 0
	base.MemoryFill(m, l0, qZ, int32(1024))
	dW = qZ
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dW) < uint32(D) {
		goto fh
	}
	m.StepsLeft = b - 1
	DA = Fn1669(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	q1 = base.F64_lt(DA, base.F64_div(base.F64_mul(base.F64_mul(yo, float64(8)), float64(0.98)), float64(43)))
fi:
	if q1 != 0 {
		goto fj
	}
	m.StepsLeft = b - 1
	Fn1704(m, D, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	z8 = *(*int32)(unsafe.Add(a, uint32(l8)))
	rb = z8 + 7
	*(*int32)(unsafe.Add(a, uint32(l8))) = rb & -8
	if D != 0 {
		goto fk
	}
fl:
	z9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	rc = 3
	rd = z9 + D<<(uint(rc)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = rd
	Aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(rd)>>(uint(rc)%32))))) = uint8(Aa)
fm:
	aU = dL
	aV = aV - D
	goto bP
bQ:
	p0 = 131072
	if uint32(p0) <= uint32(aV) {
		goto fn
	}
	D = aV
fo:
	dL = aU + D
	if uint32(aV) < 16 {
		bA = aU
		bB = l4
		bC = l5
		goto z
	}
	p1 = D - 4
	p2 = aV - 16
	if uint32(p1) < uint32(p2) {
		goto fp
	}
	p3 = p2
fq:
	hv = aU + p3
	p4 = dL - 4
	cu = -1
	aW = aU
	i = l4
	cv = l5
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CO = *(*int64)(unsafe.Add(a, uint32(aW)+1))
	p5 = 0
	p6 = p5 - cu
	hw = 32
	E = aW + 1
	xT = CO
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = E + int32(uint32(hw)>>5)
	if uint32(hv) < uint32(hx) {
		goto fs
	}
	p7 = base.I32_wrap_i64(int64(uint64(xT*2176830425094160384) >> 52))
	CP = *(*int64)(unsafe.Add(a, uint32(hx)))
	if p5 <= p6 {
		goto aG
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(E)))
	p8 = E + p6
	zR = *(*int32)(unsafe.Add(a, uint32(p8)))
	if zQ != zR {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l6+p7<<2))) = E - l1
	dM = p8
ft:
	dN = E - dM
	if 262128 < dN {
		goto aH
	}
	hy = 4
	qb = E + hy
	qc = qb + (p4 - E)
	dO = 0
	hz = 24
	hA = -1024
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qd = dO + qb
	if uint32(qc-hy) < uint32(qd) {
		goto aI
	}
	zV = *(*int32)(unsafe.Add(a, uint32(qd)))
	zW = *(*int32)(unsafe.Add(a, uint32(dO+(dM+hy))))
	if zV != zW {
		goto aI
	}
	qe = 4
	dO = dO + qe
	hz = hz + qe
	hA = hA + 1024
	goto fu
fn:
	D = p0
	goto fo
fp:
	p3 = p1
	goto fq
fv:
	ai = hz
	cw = hA
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = E + ai
	hC = hB - 20
	if uint32(qc) <= uint32(hC) {
		goto aJ
	}
	zX = int32(*(*uint8)(unsafe.Add(a, uint32(dM+ai-20))))
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	if zX != zY {
		goto aJ
	}
	ai = ai + 1
	cw = cw + 256
	goto fw
fs:
	bA = aW
	bB = i
	bC = cv
	goto z
aI:
	goto fv
aH:
	hw = hw + 1
	E = hx
	xT = CP
	goto fr
aG:
	p9 = l6 + p7<<2
	zS = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = E - l1
	zT = *(*int32)(unsafe.Add(a, uint32(E)))
	qa = l1 + zS
	zU = *(*int32)(unsafe.Add(a, uint32(qa)))
	if zT != zU {
		goto aH
	}
	dM = qa
	goto ft
fx:
	F = E - aW
	if uint32(F) < 6 {
		by = F
		goto j
	}
	if uint32(F) <= 129 {
		goto fy
	}
	if uint32(F) <= 2113 {
		goto fz
	}
	if uint32(F) <= 6209 {
		goto fA
	}
	qk = F << 8
	if uint32(F) <= 22593 {
		goto fB
	}
	by = qk - 5784041
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if F != 0 {
		goto fC
	}
fD:
	if cu != dN {
		goto fE
	}
	qo = cu
	qp = 64
fF:
	cx = ai - 20
	qq = E + cx
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = qp
	dP = F + cv
	if uint32(cx) <= 11 {
		goto fG
	}
	if uint32(cx) <= 71 {
		goto fH
	}
	if uint32(cx) <= 135 {
		goto fI
	}
	if uint32(cx) <= 2119 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cw - 540609
aK:
	hI = 16
aL:
	qw = hI + i
	if uint32(hv) <= uint32(qq) {
		bA = hC
		bB = qw
		bC = dP
		goto z
	}
	kF = *(*int64)(unsafe.Add(a, uint32(hB-23)))
	xU = 52
	qx = 2
	hJ = hB + pZ
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kF<<24&-4294967296*506832829)>>(uint(xU)%64)))<<(uint(qx)%32)))) = hJ - 22
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kF*2176830425094160384)>>(uint(xU)%64)))<<(uint(qx)%32)))) = hJ - 21
	hK = qo
	aw = qq
	qy = hJ - 20
	bz = qw
	xV = kF
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qz = l6 + base.I32_wrap_i64(int64(uint64(xV<<8&-4294967296*506832829)>>52))<<2
	zZ = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qz))) = qy
	dQ = l1 + zZ
	hL = aw - dQ
	if 262128 < hL {
		cu = hK
		aW = aw
		i = bz
		cv = dP
		goto aF
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	z1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if z0 != z1 {
		cu = hK
		aW = aw
		i = bz
		cv = dP
		goto aF
	}
	hM = 4
	qA = aw + hM
	qB = qA + (p4 - aw)
	dR = 0
	hN = 42
	hO = -512
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qC = dR + qA
	if uint32(qB-hM) < uint32(qC) {
		goto aM
	}
	z2 = *(*int32)(unsafe.Add(a, uint32(qC)))
	z3 = *(*int32)(unsafe.Add(a, uint32(dR+(dQ+hM))))
	if z2 != z3 {
		goto aM
	}
	qD = 4
	dR = dR + qD
	hN = hN + qD
	hO = hO + 1024
	goto fL
aJ:
	goto fx
fy:
	qf = 2
	hD = F - qf
	qg = 1
	hE = base.I32_clz(hD) ^ 31 - qg
	qh = int32(uint32(hD) >> (uint(hE) % 32))
	by = (hD-qh<<(uint(hE)%32))<<8 | (qh + hE<<(uint(qg)%32) + qf)
	goto j
fz:
	qi = F - 66
	qj = base.I32_clz(qi) ^ 31
	by = qj | int32(int64(int32(-1)<<(uint(qj)%32))+int64(qi))<<8 + 10
	goto j
fA:
	by = F<<8 - 541163
	goto j
fB:
	by = qk - 1589738
	goto j
fC:
	base.MemoryCopy(m, cv, aW, F)
	goto fD
fE:
	hF = dN + 3
	ql = base.I32_clz(hF) ^ 31
	hG = 1
	qm = ql - hG
	qn = int32(uint32(hF)>>(uint(qm)%32)) & hG
	qo = dN
	qp = ql<<(uint(hG)%32) | (hF-(qn|2)<<(uint(qm)%32))<<8 | qn + 76
	goto fF
fG:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai
	hI = 12
	goto aL
fH:
	qr = 28
	qs = ai - qr
	qt = 1
	hH = base.I32_clz(qs) ^ 31 - qt
	qu = int32(uint32(qs) >> (uint(hH) % 32))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cw - qu<<(uint(hH)%32)<<8 | (qu + hH<<(uint(qt)%32) + qr)
	hI = 12
	goto aL
fI:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = int32(uint32(ai-28)>>5) + 54 | cw&7936
	goto aK
fJ:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 64
	qv = base.I32_clz(ai-92) ^ 31
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = int32(int64(int32(-1)<<(uint(qv)%32))+int64(ai))<<8 | qv - 23500
	goto aK
fM:
	ax = hN
	dS = hO
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = aw + ax
	hQ = hP - 38
	if uint32(qB) <= uint32(hQ) {
		goto aN
	}
	z4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+dQ-38))))
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(hQ))))
	if z4 != z5 {
		goto aN
	}
	ax = ax + 1
	dS = dS + 256
	goto fN
aM:
	goto fM
fO:
	dT = ax - 38
	qE = dT + aw
	if uint32(dT) < 10 {
		dU = ax
		goto L
	}
	if uint32(dT) <= 133 {
		goto fP
	}
	if uint32(dT) <= 2117 {
		goto fQ
	}
	dU = dS - 540609
L:
	*(*int32)(unsafe.Add(a, uint32(bz))) = dU
	hS = hL + 3
	qK = base.I32_clz(hS) ^ 31
	hT = 1
	qL = qK - hT
	qM = int32(uint32(hS)>>(uint(qL)%32)) & hT
	qN = 8
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = qK<<(uint(hT)%32) | (hS-(qM|2)<<(uint(qL)%32))<<(uint(qN)%32) | qM + 76
	qO = bz + qN
	if uint32(hv) <= uint32(qE) {
		bA = hQ
		bB = qO
		bC = dP
		goto z
	}
	qP = 41
	fe = *(*int64)(unsafe.Add(a, uint32(hP-qP)))
	kG = 52
	hU = 2
	dV = hP + pZ
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fe*2176830425094160384)>>(uint(kG)%64)))<<(uint(hU)%32)))) = dV - qP
	xW = -4294967296
	xX = 506832829
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fe<<24&xW*xX)>>(uint(kG)%64)))<<(uint(hU)%32)))) = dV - 40
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fe<<16&xW*xX)>>(uint(kG)%64)))<<(uint(hU)%32)))) = dV - 39
	hK = hL
	aw = qE
	qy = dV - 38
	bz = qO
	xV = fe
	goto fK
aN:
	goto fO
fP:
	qF = 44
	qG = ax - qF
	qH = 1
	hR = base.I32_clz(qG) ^ 31 - qH
	qI = int32(uint32(qG) >> (uint(hR) % 32))
	dU = dS - qI<<(uint(hR)%32)<<8 | (qI + hR<<(uint(qH)%32) + qF)
	goto L
fQ:
	qJ = base.I32_clz(ax-108) ^ 31
	dU = int32(int64(int32(-1)<<(uint(qJ)%32))+int64(ax))<<8 | qJ - 27596
	goto L
fd:
	G = dL - bA
	if uint32(G) < 6 {
		bD = G
		goto k
	}
	if uint32(G) <= 129 {
		goto fR
	}
	if uint32(G) <= 2113 {
		goto fS
	}
	if uint32(G) <= 6209 {
		goto fT
	}
	qV = G << 8
	if uint32(G) <= 22593 {
		goto fU
	}
	bD = qV - 5784041
k:
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD
	if G != 0 {
		goto fV
	}
fW:
	qW = bB + 4
	qX = G + bC
	goto fe
fR:
	qQ = 2
	hV = G - qQ
	qR = 1
	hW = base.I32_clz(hV) ^ 31 - qR
	qS = int32(uint32(hV) >> (uint(hW) % 32))
	bD = (hV-qS<<(uint(hW)%32))<<8 | (qS + hW<<(uint(qR)%32) + qQ)
	goto k
fS:
	qT = G - 66
	qU = base.I32_clz(qT) ^ 31
	bD = qU | int32(int64(int32(-1)<<(uint(qU)%32))+int64(qT))<<8 + 10
	goto k
fT:
	bD = G<<8 - 541163
	goto k
fU:
	bD = qV - 1589738
	goto k
fV:
	base.MemoryCopy(m, bC, bA, G)
	goto fW
ff:
	q1 = 1
	goto fi
fh:
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+dW))))
	q0 = l0 + z6<<2
	z7 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q0))) = z7 + 1
	dW = dW + 43
	goto fg
fj:
	hX = *(*int32)(unsafe.Add(a, uint32(l8)))
	hY = hX + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = hY
	hZ = 3
	q2 = l9 + int32(uint32(hX)>>(uint(hZ)%32))
	CQ = int64(*(*uint8)(unsafe.Add(a, uint32(q2))))
	*(*int64)(unsafe.Add(a, uint32(q2))) = CQ
	dX = hX + hZ
	*(*int32)(unsafe.Add(a, uint32(l8))) = dX
	q3 = l9 + int32(uint32(hY)>>(uint(hZ)%32))
	CR = int64(*(*uint8)(unsafe.Add(a, uint32(q3))))
	if uint32(D) < 1048577 {
		goto fX
	}
	q4 = 6
fY:
	if uint32(D) < 65537 {
		goto fZ
	}
	h0 = q4
f0:
	h1 = 7
	*(*int64)(unsafe.Add(a, uint32(q3))) = CR | base.I64_extend_i32_u(h0-4)<<(uint(base.I64_extend_i32_u(hY&h1))%64)
	dY = dX + h0<<2
	*(*int32)(unsafe.Add(a, uint32(l8))) = dY
	q5 = 3
	q6 = l9 + int32(uint32(dX)>>(uint(q5)%32))
	CS = int64(*(*uint8)(unsafe.Add(a, uint32(q6))))
	q7 = 1
	*(*int64)(unsafe.Add(a, uint32(q6))) = CS | base.I64_extend_i32_u(D-q7)<<(uint(base.I64_extend_i32_u(dX&h1))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = dY + q7
	q8 = l9 + int32(uint32(dY)>>(uint(q5)%32))
	CT = int64(*(*uint8)(unsafe.Add(a, uint32(q8))))
	*(*int64)(unsafe.Add(a, uint32(q8))) = CT | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(dY&h1))%64)
	q9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = q9 + 13
	ra = l9 + int32(uint32(q9)>>3)
	CU = int64(*(*uint8)(unsafe.Add(a, uint32(ra))))
	*(*int64)(unsafe.Add(a, uint32(ra))) = CU
	m.StepsLeft = b - 1
	Fn1712(m, l0, l5, qY, l4, (qW-l4)>>2, l8, l9)
	a = m.M
	b = m.StepsLeft
	goto fm
fX:
	q4 = 5
	goto fY
fZ:
	h0 = 4
	goto f0
fk:
	base.MemoryCopy(m, l9+int32(uint32(rb)>>3), aU, D)
	goto fl
A:
	if uint32(bG) < uint32(dZ) {
		goto f1
	}
	sb = bH
	sc = bI
f2:
	sd = sc - l5
	yp = base.F64_convert_i32_u(H)
	if base.F64_lt(base.F64_convert_i32_u(sd), base.F64_mul(yp, float64(0.98))) != 0 {
		goto f3
	}
	se = 0
	base.MemoryFill(m, l0, se, int32(1024))
	ea = se
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ea) < uint32(H) {
		goto f5
	}
	m.StepsLeft = b - 1
	DB = Fn1669(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	sg = base.F64_lt(DB, base.F64_div(base.F64_mul(base.F64_mul(yp, float64(8)), float64(0.98)), float64(43)))
f6:
	if sg != 0 {
		goto f7
	}
	m.StepsLeft = b - 1
	Fn1704(m, H, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	At = *(*int32)(unsafe.Add(a, uint32(l8)))
	sq = At + 7
	*(*int32)(unsafe.Add(a, uint32(l8))) = sq & -8
	if H != 0 {
		goto f8
	}
f9:
	Au = *(*int32)(unsafe.Add(a, uint32(l8)))
	sr = 3
	ss = Au + H<<(uint(sr)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = ss
	Av = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(ss)>>(uint(sr)%32))))) = uint8(Av)
ga:
	aX = dZ
	aY = aY - H
	goto bN
bO:
	rf = 131072
	if uint32(rf) <= uint32(aY) {
		goto gb
	}
	H = aY
gc:
	dZ = aX + H
	if uint32(aY) < 16 {
		bG = aX
		bH = l4
		bI = l5
		goto A
	}
	rg = H - 4
	rh = aY - 16
	if uint32(rg) < uint32(rh) {
		goto gd
	}
	ri = rh
ge:
	h2 = aX + ri
	rj = dZ - 4
	cy = -1
	aZ = aX
	j = l4
	cz = l5
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CV = *(*int64)(unsafe.Add(a, uint32(aZ)+1))
	rk = 0
	rl = rk - cy
	h3 = 32
	I = aZ + 1
	xY = CV
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = I + int32(uint32(h3)>>5)
	if uint32(h2) < uint32(h4) {
		goto gg
	}
	rm = base.I32_wrap_i64(int64(uint64(xY*2176830425094160384) >> 51))
	CW = *(*int64)(unsafe.Add(a, uint32(h4)))
	if rk <= rl {
		goto aP
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(I)))
	rn = I + rl
	Ac = *(*int32)(unsafe.Add(a, uint32(rn)))
	if Ab != Ac {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l6+rm<<2))) = I - l1
	d0 = rn
gh:
	d1 = I - d0
	if 262128 < d1 {
		goto aQ
	}
	h5 = 4
	rq = I + h5
	rr = rq + (rj - I)
	d2 = 0
	h6 = 24
	h7 = -1024
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rs = d2 + rq
	if uint32(rr-h5) < uint32(rs) {
		goto aR
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(rs)))
	Ah = *(*int32)(unsafe.Add(a, uint32(d2+(d0+h5))))
	if Ag != Ah {
		goto aR
	}
	rt = 4
	d2 = d2 + rt
	h6 = h6 + rt
	h7 = h7 + 1024
	goto gi
gb:
	H = rf
	goto gc
gd:
	ri = rg
	goto ge
gj:
	aj = h6
	cA = h7
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = I + aj
	h9 = h8 - 20
	if uint32(rr) <= uint32(h9) {
		goto aS
	}
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(d0+aj-20))))
	Aj = int32(*(*uint8)(unsafe.Add(a, uint32(h9))))
	if Ai != Aj {
		goto aS
	}
	aj = aj + 1
	cA = cA + 256
	goto gk
gg:
	bG = aZ
	bH = j
	bI = cz
	goto A
aR:
	goto gj
aQ:
	h3 = h3 + 1
	I = h4
	xY = CW
	goto gf
aP:
	ro = l6 + rm<<2
	Ad = *(*int32)(unsafe.Add(a, uint32(ro)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = I - l1
	Ae = *(*int32)(unsafe.Add(a, uint32(I)))
	rp = l1 + Ad
	Af = *(*int32)(unsafe.Add(a, uint32(rp)))
	if Ae != Af {
		goto aQ
	}
	d0 = rp
	goto gh
gl:
	J = I - aZ
	if uint32(J) < 6 {
		bE = J
		goto l
	}
	if uint32(J) <= 129 {
		goto gm
	}
	if uint32(J) <= 2113 {
		goto gn
	}
	if uint32(J) <= 6209 {
		goto gp
	}
	rz = J << 8
	if uint32(J) <= 22593 {
		goto gq
	}
	bE = rz - 5784041
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if J != 0 {
		goto gr
	}
gs:
	if cy != d1 {
		goto gt
	}
	rD = cy
	rE = 64
gu:
	cB = aj - 20
	rF = I + cB
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = rE
	d3 = J + cz
	if uint32(cB) <= 11 {
		goto gv
	}
	if uint32(cB) <= 71 {
		goto gw
	}
	if uint32(cB) <= 135 {
		goto gx
	}
	if uint32(cB) <= 2119 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cA - 540609
aT:
	ig = 16
aU:
	rL = ig + j
	if uint32(h2) <= uint32(rF) {
		bG = h9
		bH = rL
		bI = d3
		goto A
	}
	kH = *(*int64)(unsafe.Add(a, uint32(h8-23)))
	xZ = 51
	rM = 2
	ih = h8 + re
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kH<<24&-4294967296*506832829)>>(uint(xZ)%64)))<<(uint(rM)%32)))) = ih - 22
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kH*2176830425094160384)>>(uint(xZ)%64)))<<(uint(rM)%32)))) = ih - 21
	ii = rD
	ay = rF
	rN = ih - 20
	bF = rL
	x0 = kH
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rO = l6 + base.I32_wrap_i64(int64(uint64(x0<<8&-4294967296*506832829)>>51))<<2
	Ak = *(*int32)(unsafe.Add(a, uint32(rO)))
	*(*int32)(unsafe.Add(a, uint32(rO))) = rN
	d4 = l1 + Ak
	ij = ay - d4
	if 262128 < ij {
		cy = ii
		aZ = ay
		j = bF
		cz = d3
		goto aO
	}
	Al = *(*int32)(unsafe.Add(a, uint32(ay)))
	Am = *(*int32)(unsafe.Add(a, uint32(d4)))
	if Al != Am {
		cy = ii
		aZ = ay
		j = bF
		cz = d3
		goto aO
	}
	ik = 4
	rP = ay + ik
	rQ = rP + (rj - ay)
	d5 = 0
	il = 42
	im = -512
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rR = d5 + rP
	if uint32(rQ-ik) < uint32(rR) {
		goto aV
	}
	An = *(*int32)(unsafe.Add(a, uint32(rR)))
	Ao = *(*int32)(unsafe.Add(a, uint32(d5+(d4+ik))))
	if An != Ao {
		goto aV
	}
	rS = 4
	d5 = d5 + rS
	il = il + rS
	im = im + 1024
	goto gA
aS:
	goto gl
gm:
	ru = 2
	ia = J - ru
	rv = 1
	ib = base.I32_clz(ia) ^ 31 - rv
	rw = int32(uint32(ia) >> (uint(ib) % 32))
	bE = (ia-rw<<(uint(ib)%32))<<8 | (rw + ib<<(uint(rv)%32) + ru)
	goto l
gn:
	rx = J - 66
	ry = base.I32_clz(rx) ^ 31
	bE = ry | int32(int64(int32(-1)<<(uint(ry)%32))+int64(rx))<<8 + 10
	goto l
gp:
	bE = J<<8 - 541163
	goto l
gq:
	bE = rz - 1589738
	goto l
gr:
	base.MemoryCopy(m, cz, aZ, J)
	goto gs
gt:
	ic = d1 + 3
	rA = base.I32_clz(ic) ^ 31
	id = 1
	rB = rA - id
	rC = int32(uint32(ic)>>(uint(rB)%32)) & id
	rD = d1
	rE = rA<<(uint(id)%32) | (ic-(rC|2)<<(uint(rB)%32))<<8 | rC + 76
	goto gu
gv:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aj
	ig = 12
	goto aU
gw:
	rG = 28
	rH = aj - rG
	rI = 1
	ie = base.I32_clz(rH) ^ 31 - rI
	rJ = int32(uint32(rH) >> (uint(ie) % 32))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cA - rJ<<(uint(ie)%32)<<8 | (rJ + ie<<(uint(rI)%32) + rG)
	ig = 12
	goto aU
gx:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = int32(uint32(aj-28)>>5) + 54 | cA&7936
	goto aT
gy:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 64
	rK = base.I32_clz(aj-92) ^ 31
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = int32(int64(int32(-1)<<(uint(rK)%32))+int64(aj))<<8 | rK - 23500
	goto aT
gB:
	az = il
	d6 = im
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	in = ay + az
	io = in - 38
	if uint32(rQ) <= uint32(io) {
		goto aW
	}
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(az+d4-38))))
	Aq = int32(*(*uint8)(unsafe.Add(a, uint32(io))))
	if Ap != Aq {
		goto aW
	}
	az = az + 1
	d6 = d6 + 256
	goto gC
aV:
	goto gB
gD:
	d7 = az - 38
	rT = d7 + ay
	if uint32(d7) < 10 {
		d8 = az
		goto M
	}
	if uint32(d7) <= 133 {
		goto gE
	}
	if uint32(d7) <= 2117 {
		goto gF
	}
	d8 = d6 - 540609
M:
	*(*int32)(unsafe.Add(a, uint32(bF))) = d8
	iq = ij + 3
	rZ = base.I32_clz(iq) ^ 31
	ir = 1
	r0 = rZ - ir
	r1 = int32(uint32(iq)>>(uint(r0)%32)) & ir
	r2 = 8
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = rZ<<(uint(ir)%32) | (iq-(r1|2)<<(uint(r0)%32))<<(uint(r2)%32) | r1 + 76
	r3 = bF + r2
	if uint32(h2) <= uint32(rT) {
		bG = io
		bH = r3
		bI = d3
		goto A
	}
	r4 = 41
	ff = *(*int64)(unsafe.Add(a, uint32(in-r4)))
	kI = 51
	is = 2
	d9 = in + re
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(ff*2176830425094160384)>>(uint(kI)%64)))<<(uint(is)%32)))) = d9 - r4
	x1 = -4294967296
	x2 = 506832829
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(ff<<24&x1*x2)>>(uint(kI)%64)))<<(uint(is)%32)))) = d9 - 40
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(ff<<16&x1*x2)>>(uint(kI)%64)))<<(uint(is)%32)))) = d9 - 39
	ii = ij
	ay = rT
	rN = d9 - 38
	bF = r3
	x0 = ff
	goto gz
aW:
	goto gD
gE:
	rU = 44
	rV = az - rU
	rW = 1
	ip = base.I32_clz(rV) ^ 31 - rW
	rX = int32(uint32(rV) >> (uint(ip) % 32))
	d8 = d6 - rX<<(uint(ip)%32)<<8 | (rX + ip<<(uint(rW)%32) + rU)
	goto M
gF:
	rY = base.I32_clz(az-108) ^ 31
	d8 = int32(int64(int32(-1)<<(uint(rY)%32))+int64(az))<<8 | rY - 27596
	goto M
f1:
	K = dZ - bG
	if uint32(K) < 6 {
		bJ = K
		goto m
	}
	if uint32(K) <= 129 {
		goto gG
	}
	if uint32(K) <= 2113 {
		goto gH
	}
	if uint32(K) <= 6209 {
		goto gI
	}
	sa = K << 8
	if uint32(K) <= 22593 {
		goto gJ
	}
	bJ = sa - 5784041
m:
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ
	if K != 0 {
		goto gK
	}
gL:
	sb = bH + 4
	sc = K + bI
	goto f2
gG:
	r5 = 2
	it = K - r5
	r6 = 1
	iu = base.I32_clz(it) ^ 31 - r6
	r7 = int32(uint32(it) >> (uint(iu) % 32))
	bJ = (it-r7<<(uint(iu)%32))<<8 | (r7 + iu<<(uint(r6)%32) + r5)
	goto m
gH:
	r8 = K - 66
	r9 = base.I32_clz(r8) ^ 31
	bJ = r9 | int32(int64(int32(-1)<<(uint(r9)%32))+int64(r8))<<8 + 10
	goto m
gI:
	bJ = K<<8 - 541163
	goto m
gJ:
	bJ = sa - 1589738
	goto m
gK:
	base.MemoryCopy(m, bI, bG, K)
	goto gL
f3:
	sg = 1
	goto f6
f5:
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(aX+ea))))
	sf = l0 + Ar<<2
	As = *(*int32)(unsafe.Add(a, uint32(sf)))
	*(*int32)(unsafe.Add(a, uint32(sf))) = As + 1
	ea = ea + 43
	goto f4
f7:
	iv = *(*int32)(unsafe.Add(a, uint32(l8)))
	iw = iv + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = iw
	ix = 3
	sh = l9 + int32(uint32(iv)>>(uint(ix)%32))
	CX = int64(*(*uint8)(unsafe.Add(a, uint32(sh))))
	*(*int64)(unsafe.Add(a, uint32(sh))) = CX
	eb = iv + ix
	*(*int32)(unsafe.Add(a, uint32(l8))) = eb
	si = l9 + int32(uint32(iw)>>(uint(ix)%32))
	CY = int64(*(*uint8)(unsafe.Add(a, uint32(si))))
	if uint32(H) < 1048577 {
		goto gM
	}
	sj = 6
gN:
	if uint32(H) < 65537 {
		goto gO
	}
	iy = sj
gP:
	iz = 7
	*(*int64)(unsafe.Add(a, uint32(si))) = CY | base.I64_extend_i32_u(iy-4)<<(uint(base.I64_extend_i32_u(iw&iz))%64)
	ec = eb + iy<<2
	*(*int32)(unsafe.Add(a, uint32(l8))) = ec
	sk = 3
	sl = l9 + int32(uint32(eb)>>(uint(sk)%32))
	CZ = int64(*(*uint8)(unsafe.Add(a, uint32(sl))))
	sm = 1
	*(*int64)(unsafe.Add(a, uint32(sl))) = CZ | base.I64_extend_i32_u(H-sm)<<(uint(base.I64_extend_i32_u(eb&iz))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = ec + sm
	sn = l9 + int32(uint32(ec)>>(uint(sk)%32))
	C0 = int64(*(*uint8)(unsafe.Add(a, uint32(sn))))
	*(*int64)(unsafe.Add(a, uint32(sn))) = C0 | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(ec&iz))%64)
	so = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = so + 13
	sp = l9 + int32(uint32(so)>>3)
	C1 = int64(*(*uint8)(unsafe.Add(a, uint32(sp))))
	*(*int64)(unsafe.Add(a, uint32(sp))) = C1
	m.StepsLeft = b - 1
	Fn1712(m, l0, l5, sd, l4, (sb-l4)>>2, l8, l9)
	a = m.M
	b = m.StepsLeft
	goto ga
gM:
	sj = 5
	goto gN
gO:
	iy = 4
	goto gP
f8:
	base.MemoryCopy(m, l9+int32(uint32(sq)>>3), aX, H)
	goto f9
B:
	if uint32(bM) < uint32(ed) {
		goto gQ
	}
	tq = bN
	tr = bO
gR:
	ts = tr - l5
	yq = base.F64_convert_i32_u(L)
	if base.F64_lt(base.F64_convert_i32_u(ts), base.F64_mul(yq, float64(0.98))) != 0 {
		goto gS
	}
	tt = 0
	base.MemoryFill(m, l0, tt, int32(1024))
	eo = tt
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eo) < uint32(L) {
		goto gU
	}
	m.StepsLeft = b - 1
	DC = Fn1669(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	tv = base.F64_lt(DC, base.F64_div(base.F64_mul(base.F64_mul(yq, float64(8)), float64(0.98)), float64(43)))
gV:
	if tv != 0 {
		goto gW
	}
	m.StepsLeft = b - 1
	Fn1704(m, L, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	AO = *(*int32)(unsafe.Add(a, uint32(l8)))
	tF = AO + 7
	*(*int32)(unsafe.Add(a, uint32(l8))) = tF & -8
	if L != 0 {
		goto gX
	}
gY:
	AP = *(*int32)(unsafe.Add(a, uint32(l8)))
	tG = 3
	tH = AP + L<<(uint(tG)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = tH
	AQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(tH)>>(uint(tG)%32))))) = uint8(AQ)
gZ:
	a0 = ed
	a1 = a1 - L
	goto bL
bM:
	su = 131072
	if uint32(su) <= uint32(a1) {
		goto g0
	}
	L = a1
g1:
	ed = a0 + L
	if uint32(a1) < 16 {
		bM = a0
		bN = l4
		bO = l5
		goto B
	}
	sv = L - 4
	sw = a1 - 16
	if uint32(sv) < uint32(sw) {
		goto g2
	}
	sx = sw
g3:
	iA = a0 + sx
	sy = ed - 4
	cC = -1
	a2 = a0
	k = l4
	cD = l5
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C2 = *(*int64)(unsafe.Add(a, uint32(a2)+1))
	sz = 0
	sA = sz - cC
	iB = 32
	N = a2 + 1
	x3 = C2
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = N + int32(uint32(iB)>>5)
	if uint32(iA) < uint32(iC) {
		goto g5
	}
	sB = base.I32_wrap_i64(int64(uint64(x3*2176830425094160384) >> 50))
	C3 = *(*int64)(unsafe.Add(a, uint32(iC)))
	if sz <= sA {
		goto aY
	}
	Aw = *(*int32)(unsafe.Add(a, uint32(N)))
	sC = N + sA
	Ax = *(*int32)(unsafe.Add(a, uint32(sC)))
	if Aw != Ax {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l6+sB<<2))) = N - l1
	ee = sC
g6:
	ef = N - ee
	if 262128 < ef {
		goto aZ
	}
	iD = 4
	sF = N + iD
	sG = sF + (sy - N)
	eg = 0
	iE = 24
	iF = -1024
g7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sH = eg + sF
	if uint32(sG-iD) < uint32(sH) {
		goto a0
	}
	AB = *(*int32)(unsafe.Add(a, uint32(sH)))
	AC = *(*int32)(unsafe.Add(a, uint32(eg+(ee+iD))))
	if AB != AC {
		goto a0
	}
	sI = 4
	eg = eg + sI
	iE = iE + sI
	iF = iF + 1024
	goto g7
g0:
	L = su
	goto g1
g2:
	sx = sv
	goto g3
g8:
	ak = iE
	cE = iF
g9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = N + ak
	iH = iG - 20
	if uint32(sG) <= uint32(iH) {
		goto a1
	}
	AD = int32(*(*uint8)(unsafe.Add(a, uint32(ee+ak-20))))
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if AD != AE {
		goto a1
	}
	ak = ak + 1
	cE = cE + 256
	goto g9
g5:
	bM = a2
	bN = k
	bO = cD
	goto B
a0:
	goto g8
aZ:
	iB = iB + 1
	N = iC
	x3 = C3
	goto g4
aY:
	sD = l6 + sB<<2
	Ay = *(*int32)(unsafe.Add(a, uint32(sD)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = N - l1
	Az = *(*int32)(unsafe.Add(a, uint32(N)))
	sE = l1 + Ay
	AA = *(*int32)(unsafe.Add(a, uint32(sE)))
	if Az != AA {
		goto aZ
	}
	ee = sE
	goto g6
ha:
	O = N - a2
	if uint32(O) < 6 {
		bK = O
		goto n
	}
	if uint32(O) <= 129 {
		goto hb
	}
	if uint32(O) <= 2113 {
		goto hc
	}
	if uint32(O) <= 6209 {
		goto hd
	}
	sO = O << 8
	if uint32(O) <= 22593 {
		goto he
	}
	bK = sO - 5784041
n:
	*(*int32)(unsafe.Add(a, uint32(k))) = bK
	if O != 0 {
		goto hf
	}
hg:
	if cC != ef {
		goto hh
	}
	sS = cC
	sT = 64
hi:
	cF = ak - 20
	sU = N + cF
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = sT
	eh = O + cD
	if uint32(cF) <= 11 {
		goto hj
	}
	if uint32(cF) <= 71 {
		goto hk
	}
	if uint32(cF) <= 135 {
		goto hl
	}
	if uint32(cF) <= 2119 {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cE - 540609
a2:
	iN = 16
a3:
	s0 = iN + k
	if uint32(iA) <= uint32(sU) {
		bM = iH
		bN = s0
		bO = eh
		goto B
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(iG-23)))
	x4 = 50
	s1 = 2
	iO = iG + st
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kJ<<24&-4294967296*506832829)>>(uint(x4)%64)))<<(uint(s1)%32)))) = iO - 22
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kJ*2176830425094160384)>>(uint(x4)%64)))<<(uint(s1)%32)))) = iO - 21
	iP = sS
	aA = sU
	s2 = iO - 20
	bL = s0
	x5 = kJ
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s3 = l6 + base.I32_wrap_i64(int64(uint64(x5<<8&-4294967296*506832829)>>50))<<2
	AF = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s3))) = s2
	ei = l1 + AF
	iQ = aA - ei
	if 262128 < iQ {
		cC = iP
		a2 = aA
		k = bL
		cD = eh
		goto aX
	}
	AG = *(*int32)(unsafe.Add(a, uint32(aA)))
	AH = *(*int32)(unsafe.Add(a, uint32(ei)))
	if AG != AH {
		cC = iP
		a2 = aA
		k = bL
		cD = eh
		goto aX
	}
	iR = 4
	s4 = aA + iR
	s5 = s4 + (sy - aA)
	ej = 0
	iS = 42
	iT = -512
ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = ej + s4
	if uint32(s5-iR) < uint32(s6) {
		goto a4
	}
	AI = *(*int32)(unsafe.Add(a, uint32(s6)))
	AJ = *(*int32)(unsafe.Add(a, uint32(ej+(ei+iR))))
	if AI != AJ {
		goto a4
	}
	s7 = 4
	ej = ej + s7
	iS = iS + s7
	iT = iT + 1024
	goto ho
a1:
	goto ha
hb:
	sJ = 2
	iI = O - sJ
	sK = 1
	iJ = base.I32_clz(iI) ^ 31 - sK
	sL = int32(uint32(iI) >> (uint(iJ) % 32))
	bK = (iI-sL<<(uint(iJ)%32))<<8 | (sL + iJ<<(uint(sK)%32) + sJ)
	goto n
hc:
	sM = O - 66
	sN = base.I32_clz(sM) ^ 31
	bK = sN | int32(int64(int32(-1)<<(uint(sN)%32))+int64(sM))<<8 + 10
	goto n
hd:
	bK = O<<8 - 541163
	goto n
he:
	bK = sO - 1589738
	goto n
hf:
	base.MemoryCopy(m, cD, a2, O)
	goto hg
hh:
	iK = ef + 3
	sP = base.I32_clz(iK) ^ 31
	iL = 1
	sQ = sP - iL
	sR = int32(uint32(iK)>>(uint(sQ)%32)) & iL
	sS = ef
	sT = sP<<(uint(iL)%32) | (iK-(sR|2)<<(uint(sQ)%32))<<8 | sR + 76
	goto hi
hj:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	iN = 12
	goto a3
hk:
	sV = 28
	sW = ak - sV
	sX = 1
	iM = base.I32_clz(sW) ^ 31 - sX
	sY = int32(uint32(sW) >> (uint(iM) % 32))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cE - sY<<(uint(iM)%32)<<8 | (sY + iM<<(uint(sX)%32) + sV)
	iN = 12
	goto a3
hl:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = int32(uint32(ak-28)>>5) + 54 | cE&7936
	goto a2
hm:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 64
	sZ = base.I32_clz(ak-92) ^ 31
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = int32(int64(int32(-1)<<(uint(sZ)%32))+int64(ak))<<8 | sZ - 23500
	goto a2
hp:
	aB = iS
	ek = iT
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = aA + aB
	iV = iU - 38
	if uint32(s5) <= uint32(iV) {
		goto a5
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint32(aB+ei-38))))
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(iV))))
	if AK != AL {
		goto a5
	}
	aB = aB + 1
	ek = ek + 256
	goto hq
a4:
	goto hp
hr:
	el = aB - 38
	s8 = el + aA
	if uint32(el) < 10 {
		em = aB
		goto N
	}
	if uint32(el) <= 133 {
		goto hs
	}
	if uint32(el) <= 2117 {
		goto ht
	}
	em = ek - 540609
N:
	*(*int32)(unsafe.Add(a, uint32(bL))) = em
	iX = iQ + 3
	te = base.I32_clz(iX) ^ 31
	iY = 1
	tf = te - iY
	tg = int32(uint32(iX)>>(uint(tf)%32)) & iY
	th = 8
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = te<<(uint(iY)%32) | (iX-(tg|2)<<(uint(tf)%32))<<(uint(th)%32) | tg + 76
	ti = bL + th
	if uint32(iA) <= uint32(s8) {
		bM = iV
		bN = ti
		bO = eh
		goto B
	}
	tj = 41
	fg = *(*int64)(unsafe.Add(a, uint32(iU-tj)))
	kK = 50
	iZ = 2
	en = iU + st
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fg*2176830425094160384)>>(uint(kK)%64)))<<(uint(iZ)%32)))) = en - tj
	x6 = -4294967296
	x7 = 506832829
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fg<<24&x6*x7)>>(uint(kK)%64)))<<(uint(iZ)%32)))) = en - 40
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fg<<16&x6*x7)>>(uint(kK)%64)))<<(uint(iZ)%32)))) = en - 39
	iP = iQ
	aA = s8
	s2 = en - 38
	bL = ti
	x5 = fg
	goto hn
a5:
	goto hr
hs:
	s9 = 44
	ta = aB - s9
	tb = 1
	iW = base.I32_clz(ta) ^ 31 - tb
	tc = int32(uint32(ta) >> (uint(iW) % 32))
	em = ek - tc<<(uint(iW)%32)<<8 | (tc + iW<<(uint(tb)%32) + s9)
	goto N
ht:
	td = base.I32_clz(aB-108) ^ 31
	em = int32(int64(int32(-1)<<(uint(td)%32))+int64(aB))<<8 | td - 27596
	goto N
gQ:
	P = ed - bM
	if uint32(P) < 6 {
		bP = P
		goto o
	}
	if uint32(P) <= 129 {
		goto hu
	}
	if uint32(P) <= 2113 {
		goto hv
	}
	if uint32(P) <= 6209 {
		goto hw
	}
	tp = P << 8
	if uint32(P) <= 22593 {
		goto hx
	}
	bP = tp - 5784041
o:
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP
	if P != 0 {
		goto hy
	}
hz:
	tq = bN + 4
	tr = P + bO
	goto gR
hu:
	tk = 2
	i0 = P - tk
	tl = 1
	i1 = base.I32_clz(i0) ^ 31 - tl
	tm = int32(uint32(i0) >> (uint(i1) % 32))
	bP = (i0-tm<<(uint(i1)%32))<<8 | (tm + i1<<(uint(tl)%32) + tk)
	goto o
hv:
	tn = P - 66
	to = base.I32_clz(tn) ^ 31
	bP = to | int32(int64(int32(-1)<<(uint(to)%32))+int64(tn))<<8 + 10
	goto o
hw:
	bP = P<<8 - 541163
	goto o
hx:
	bP = tp - 1589738
	goto o
hy:
	base.MemoryCopy(m, bO, bM, P)
	goto hz
gS:
	tv = 1
	goto gV
gU:
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(a0+eo))))
	tu = l0 + AM<<2
	AN = *(*int32)(unsafe.Add(a, uint32(tu)))
	*(*int32)(unsafe.Add(a, uint32(tu))) = AN + 1
	eo = eo + 43
	goto gT
gW:
	i2 = *(*int32)(unsafe.Add(a, uint32(l8)))
	i3 = i2 + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = i3
	i4 = 3
	tw = l9 + int32(uint32(i2)>>(uint(i4)%32))
	C4 = int64(*(*uint8)(unsafe.Add(a, uint32(tw))))
	*(*int64)(unsafe.Add(a, uint32(tw))) = C4
	ep = i2 + i4
	*(*int32)(unsafe.Add(a, uint32(l8))) = ep
	tx = l9 + int32(uint32(i3)>>(uint(i4)%32))
	C5 = int64(*(*uint8)(unsafe.Add(a, uint32(tx))))
	if uint32(L) < 1048577 {
		goto hA
	}
	ty = 6
hB:
	if uint32(L) < 65537 {
		goto hC
	}
	i5 = ty
hD:
	i6 = 7
	*(*int64)(unsafe.Add(a, uint32(tx))) = C5 | base.I64_extend_i32_u(i5-4)<<(uint(base.I64_extend_i32_u(i3&i6))%64)
	eq = ep + i5<<2
	*(*int32)(unsafe.Add(a, uint32(l8))) = eq
	tz = 3
	tA = l9 + int32(uint32(ep)>>(uint(tz)%32))
	C6 = int64(*(*uint8)(unsafe.Add(a, uint32(tA))))
	tB = 1
	*(*int64)(unsafe.Add(a, uint32(tA))) = C6 | base.I64_extend_i32_u(L-tB)<<(uint(base.I64_extend_i32_u(ep&i6))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = eq + tB
	tC = l9 + int32(uint32(eq)>>(uint(tz)%32))
	C7 = int64(*(*uint8)(unsafe.Add(a, uint32(tC))))
	*(*int64)(unsafe.Add(a, uint32(tC))) = C7 | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(eq&i6))%64)
	tD = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = tD + 13
	tE = l9 + int32(uint32(tD)>>3)
	C8 = int64(*(*uint8)(unsafe.Add(a, uint32(tE))))
	*(*int64)(unsafe.Add(a, uint32(tE))) = C8
	m.StepsLeft = b - 1
	Fn1712(m, l0, l5, ts, l4, (tq-l4)>>2, l8, l9)
	a = m.M
	b = m.StepsLeft
	goto gZ
hA:
	ty = 5
	goto hB
hC:
	i5 = 4
	goto hD
gX:
	base.MemoryCopy(m, l9+int32(uint32(tF)>>3), a0, L)
	goto gY
C:
	if uint32(bS) < uint32(er) {
		goto hE
	}
	uF = bT
	uG = bU
hF:
	uH = uG - l5
	yr = base.F64_convert_i32_u(Q)
	if base.F64_lt(base.F64_convert_i32_u(uH), base.F64_mul(yr, float64(0.98))) != 0 {
		goto hG
	}
	uI = 0
	base.MemoryFill(m, l0, uI, int32(1024))
	eC = uI
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eC) < uint32(Q) {
		goto hI
	}
	m.StepsLeft = b - 1
	DD = Fn1669(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	uK = base.F64_lt(DD, base.F64_div(base.F64_mul(base.F64_mul(yr, float64(8)), float64(0.98)), float64(43)))
hJ:
	if uK != 0 {
		goto hK
	}
	m.StepsLeft = b - 1
	Fn1704(m, Q, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	A9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	uU = A9 + 7
	*(*int32)(unsafe.Add(a, uint32(l8))) = uU & -8
	if Q != 0 {
		goto hL
	}
hM:
	Ba = *(*int32)(unsafe.Add(a, uint32(l8)))
	uV = 3
	uW = Ba + Q<<(uint(uV)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = uW
	Bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(uW)>>(uint(uV)%32))))) = uint8(Bb)
hN:
	a3 = er
	a4 = a4 - Q
	goto bJ
bK:
	tJ = 131072
	if uint32(tJ) <= uint32(a4) {
		goto hO
	}
	Q = a4
hP:
	er = a3 + Q
	if uint32(a4) < 16 {
		bS = a3
		bT = l4
		bU = l5
		goto C
	}
	tK = Q - 4
	tL = a4 - 16
	if uint32(tK) < uint32(tL) {
		goto hQ
	}
	tM = tL
hR:
	i7 = a3 + tM
	tN = er - 4
	cG = -1
	a5 = a3
	l = l4
	cH = l5
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C9 = *(*int64)(unsafe.Add(a, uint32(a5)+1))
	tO = 0
	tP = tO - cG
	i8 = 32
	R = a5 + 1
	x8 = C9
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i9 = R + int32(uint32(i8)>>5)
	if uint32(i7) < uint32(i9) {
		goto hT
	}
	tQ = base.I32_wrap_i64(int64(uint64(x8*2176830425094160384) >> 49))
	Da = *(*int64)(unsafe.Add(a, uint32(i9)))
	if tO <= tP {
		goto a7
	}
	AR = *(*int32)(unsafe.Add(a, uint32(R)))
	tR = R + tP
	AS = *(*int32)(unsafe.Add(a, uint32(tR)))
	if AR != AS {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l6+tQ<<2))) = R - l1
	es = tR
hU:
	et = R - es
	if 262128 < et {
		goto a8
	}
	ja = 4
	tU = R + ja
	tV = tU + (tN - R)
	eu = 0
	jb = 24
	jc = -1024
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tW = eu + tU
	if uint32(tV-ja) < uint32(tW) {
		goto a9
	}
	AW = *(*int32)(unsafe.Add(a, uint32(tW)))
	AX = *(*int32)(unsafe.Add(a, uint32(eu+(es+ja))))
	if AW != AX {
		goto a9
	}
	tX = 4
	eu = eu + tX
	jb = jb + tX
	jc = jc + 1024
	goto hV
hO:
	Q = tJ
	goto hP
hQ:
	tM = tK
	goto hR
hW:
	al = jb
	cI = jc
hX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jd = R + al
	je = jd - 20
	if uint32(tV) <= uint32(je) {
		goto ba
	}
	AY = int32(*(*uint8)(unsafe.Add(a, uint32(es+al-20))))
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(je))))
	if AY != AZ {
		goto ba
	}
	al = al + 1
	cI = cI + 256
	goto hX
hT:
	bS = a5
	bT = l
	bU = cH
	goto C
a9:
	goto hW
a8:
	i8 = i8 + 1
	R = i9
	x8 = Da
	goto hS
a7:
	tS = l6 + tQ<<2
	AT = *(*int32)(unsafe.Add(a, uint32(tS)))
	*(*int32)(unsafe.Add(a, uint32(tS))) = R - l1
	AU = *(*int32)(unsafe.Add(a, uint32(R)))
	tT = l1 + AT
	AV = *(*int32)(unsafe.Add(a, uint32(tT)))
	if AU != AV {
		goto a8
	}
	es = tT
	goto hU
hY:
	S = R - a5
	if uint32(S) < 6 {
		bQ = S
		goto p
	}
	if uint32(S) <= 129 {
		goto hZ
	}
	if uint32(S) <= 2113 {
		goto h0
	}
	if uint32(S) <= 6209 {
		goto h1
	}
	t3 = S << 8
	if uint32(S) <= 22593 {
		goto h2
	}
	bQ = t3 - 5784041
p:
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ
	if S != 0 {
		goto h3
	}
h4:
	if cG != et {
		goto h5
	}
	t7 = cG
	t8 = 64
h6:
	cJ = al - 20
	t9 = R + cJ
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t8
	ev = S + cH
	if uint32(cJ) <= 11 {
		goto h7
	}
	if uint32(cJ) <= 71 {
		goto h8
	}
	if uint32(cJ) <= 135 {
		goto h9
	}
	if uint32(cJ) <= 2119 {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cI - 540609
bb:
	jk = 16
bc:
	uf = jk + l
	if uint32(i7) <= uint32(t9) {
		bS = je
		bT = uf
		bU = ev
		goto C
	}
	kL = *(*int64)(unsafe.Add(a, uint32(jd-23)))
	x9 = 49
	ug = 2
	jl = jd + tI
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kL<<24&-4294967296*506832829)>>(uint(x9)%64)))<<(uint(ug)%32)))) = jl - 22
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kL*2176830425094160384)>>(uint(x9)%64)))<<(uint(ug)%32)))) = jl - 21
	jm = t7
	aC = t9
	uh = jl - 20
	bR = uf
	ya = kL
ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ui = l6 + base.I32_wrap_i64(int64(uint64(ya<<8&-4294967296*506832829)>>49))<<2
	A0 = *(*int32)(unsafe.Add(a, uint32(ui)))
	*(*int32)(unsafe.Add(a, uint32(ui))) = uh
	ew = l1 + A0
	jn = aC - ew
	if 262128 < jn {
		cG = jm
		a5 = aC
		l = bR
		cH = ev
		goto a6
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	A2 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if A1 != A2 {
		cG = jm
		a5 = aC
		l = bR
		cH = ev
		goto a6
	}
	jo = 4
	uj = aC + jo
	uk = uj + (tN - aC)
	ex = 0
	jp = 42
	jq = -512
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ul = ex + uj
	if uint32(uk-jo) < uint32(ul) {
		goto bd
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(ul)))
	A4 = *(*int32)(unsafe.Add(a, uint32(ex+(ew+jo))))
	if A3 != A4 {
		goto bd
	}
	um = 4
	ex = ex + um
	jp = jp + um
	jq = jq + 1024
	goto ic
ba:
	goto hY
hZ:
	tY = 2
	jf = S - tY
	tZ = 1
	jg = base.I32_clz(jf) ^ 31 - tZ
	t0 = int32(uint32(jf) >> (uint(jg) % 32))
	bQ = (jf-t0<<(uint(jg)%32))<<8 | (t0 + jg<<(uint(tZ)%32) + tY)
	goto p
h0:
	t1 = S - 66
	t2 = base.I32_clz(t1) ^ 31
	bQ = t2 | int32(int64(int32(-1)<<(uint(t2)%32))+int64(t1))<<8 + 10
	goto p
h1:
	bQ = S<<8 - 541163
	goto p
h2:
	bQ = t3 - 1589738
	goto p
h3:
	base.MemoryCopy(m, cH, a5, S)
	goto h4
h5:
	jh = et + 3
	t4 = base.I32_clz(jh) ^ 31
	ji = 1
	t5 = t4 - ji
	t6 = int32(uint32(jh)>>(uint(t5)%32)) & ji
	t7 = et
	t8 = t4<<(uint(ji)%32) | (jh-(t6|2)<<(uint(t5)%32))<<8 | t6 + 76
	goto h6
h7:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = al
	jk = 12
	goto bc
h8:
	ua = 28
	ub = al - ua
	uc = 1
	jj = base.I32_clz(ub) ^ 31 - uc
	ud = int32(uint32(ub) >> (uint(jj) % 32))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cI - ud<<(uint(jj)%32)<<8 | (ud + jj<<(uint(uc)%32) + ua)
	jk = 12
	goto bc
h9:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = int32(uint32(al-28)>>5) + 54 | cI&7936
	goto bb
ia:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 64
	ue = base.I32_clz(al-92) ^ 31
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = int32(int64(int32(-1)<<(uint(ue)%32))+int64(al))<<8 | ue - 23500
	goto bb
id:
	aD = jp
	ey = jq
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = aC + aD
	js = jr - 38
	if uint32(uk) <= uint32(js) {
		goto be
	}
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(aD+ew-38))))
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	if A5 != A6 {
		goto be
	}
	aD = aD + 1
	ey = ey + 256
	goto ie
bd:
	goto id
ig:
	ez = aD - 38
	un = ez + aC
	if uint32(ez) < 10 {
		eA = aD
		goto O
	}
	if uint32(ez) <= 133 {
		goto ih
	}
	if uint32(ez) <= 2117 {
		goto ii
	}
	eA = ey - 540609
O:
	*(*int32)(unsafe.Add(a, uint32(bR))) = eA
	ju = jn + 3
	ut = base.I32_clz(ju) ^ 31
	jv = 1
	uu = ut - jv
	uv = int32(uint32(ju)>>(uint(uu)%32)) & jv
	uw = 8
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = ut<<(uint(jv)%32) | (ju-(uv|2)<<(uint(uu)%32))<<(uint(uw)%32) | uv + 76
	ux = bR + uw
	if uint32(i7) <= uint32(un) {
		bS = js
		bT = ux
		bU = ev
		goto C
	}
	uy = 41
	fh = *(*int64)(unsafe.Add(a, uint32(jr-uy)))
	kM = 49
	jw = 2
	eB = jr + tI
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fh*2176830425094160384)>>(uint(kM)%64)))<<(uint(jw)%32)))) = eB - uy
	yb = -4294967296
	yc = 506832829
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fh<<24&yb*yc)>>(uint(kM)%64)))<<(uint(jw)%32)))) = eB - 40
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(fh<<16&yb*yc)>>(uint(kM)%64)))<<(uint(jw)%32)))) = eB - 39
	jm = jn
	aC = un
	uh = eB - 38
	bR = ux
	ya = fh
	goto ib
be:
	goto ig
ih:
	uo = 44
	up = aD - uo
	uq = 1
	jt = base.I32_clz(up) ^ 31 - uq
	ur = int32(uint32(up) >> (uint(jt) % 32))
	eA = ey - ur<<(uint(jt)%32)<<8 | (ur + jt<<(uint(uq)%32) + uo)
	goto O
ii:
	us = base.I32_clz(aD-108) ^ 31
	eA = int32(int64(int32(-1)<<(uint(us)%32))+int64(aD))<<8 | us - 27596
	goto O
hE:
	T = er - bS
	if uint32(T) < 6 {
		bV = T
		goto q
	}
	if uint32(T) <= 129 {
		goto ij
	}
	if uint32(T) <= 2113 {
		goto ik
	}
	if uint32(T) <= 6209 {
		goto il
	}
	uE = T << 8
	if uint32(T) <= 22593 {
		goto im
	}
	bV = uE - 5784041
q:
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV
	if T != 0 {
		goto in
	}
io:
	uF = bT + 4
	uG = T + bU
	goto hF
ij:
	uz = 2
	jx = T - uz
	uA = 1
	jy = base.I32_clz(jx) ^ 31 - uA
	uB = int32(uint32(jx) >> (uint(jy) % 32))
	bV = (jx-uB<<(uint(jy)%32))<<8 | (uB + jy<<(uint(uA)%32) + uz)
	goto q
ik:
	uC = T - 66
	uD = base.I32_clz(uC) ^ 31
	bV = uD | int32(int64(int32(-1)<<(uint(uD)%32))+int64(uC))<<8 + 10
	goto q
il:
	bV = T<<8 - 541163
	goto q
im:
	bV = uE - 1589738
	goto q
in:
	base.MemoryCopy(m, bU, bS, T)
	goto io
hG:
	uK = 1
	goto hJ
hI:
	A7 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+eC))))
	uJ = l0 + A7<<2
	A8 = *(*int32)(unsafe.Add(a, uint32(uJ)))
	*(*int32)(unsafe.Add(a, uint32(uJ))) = A8 + 1
	eC = eC + 43
	goto hH
hK:
	jz = *(*int32)(unsafe.Add(a, uint32(l8)))
	jA = jz + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = jA
	jB = 3
	uL = l9 + int32(uint32(jz)>>(uint(jB)%32))
	Db = int64(*(*uint8)(unsafe.Add(a, uint32(uL))))
	*(*int64)(unsafe.Add(a, uint32(uL))) = Db
	eD = jz + jB
	*(*int32)(unsafe.Add(a, uint32(l8))) = eD
	uM = l9 + int32(uint32(jA)>>(uint(jB)%32))
	Dc = int64(*(*uint8)(unsafe.Add(a, uint32(uM))))
	if uint32(Q) < 1048577 {
		goto ip
	}
	uN = 6
iq:
	if uint32(Q) < 65537 {
		goto ir
	}
	jC = uN
is:
	jD = 7
	*(*int64)(unsafe.Add(a, uint32(uM))) = Dc | base.I64_extend_i32_u(jC-4)<<(uint(base.I64_extend_i32_u(jA&jD))%64)
	eE = eD + jC<<2
	*(*int32)(unsafe.Add(a, uint32(l8))) = eE
	uO = 3
	uP = l9 + int32(uint32(eD)>>(uint(uO)%32))
	Dd = int64(*(*uint8)(unsafe.Add(a, uint32(uP))))
	uQ = 1
	*(*int64)(unsafe.Add(a, uint32(uP))) = Dd | base.I64_extend_i32_u(Q-uQ)<<(uint(base.I64_extend_i32_u(eD&jD))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = eE + uQ
	uR = l9 + int32(uint32(eE)>>(uint(uO)%32))
	De = int64(*(*uint8)(unsafe.Add(a, uint32(uR))))
	*(*int64)(unsafe.Add(a, uint32(uR))) = De | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(eE&jD))%64)
	uS = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = uS + 13
	uT = l9 + int32(uint32(uS)>>3)
	Df = int64(*(*uint8)(unsafe.Add(a, uint32(uT))))
	*(*int64)(unsafe.Add(a, uint32(uT))) = Df
	m.StepsLeft = b - 1
	Fn1712(m, l0, l5, uH, l4, (uF-l4)>>2, l8, l9)
	a = m.M
	b = m.StepsLeft
	goto hN
ip:
	uN = 5
	goto iq
ir:
	jC = 4
	goto is
hL:
	base.MemoryCopy(m, l9+int32(uint32(uU)>>3), a3, Q)
	goto hM
D:
	if uint32(b0) < uint32(eF) {
		goto it
	}
	vT = b1
	vU = b2
iu:
	vV = vU - l5
	ys = base.F64_convert_i32_u(U)
	if base.F64_lt(base.F64_convert_i32_u(vV), base.F64_mul(ys, float64(0.98))) != 0 {
		goto iv
	}
	vW = 0
	base.MemoryFill(m, l0, vW, int32(1024))
	eR = vW
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eR) < uint32(U) {
		goto ix
	}
	m.StepsLeft = b - 1
	DE = Fn1669(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	vY = base.F64_lt(DE, base.F64_div(base.F64_mul(base.F64_mul(ys, float64(8)), float64(0.98)), float64(43)))
iy:
	if vY != 0 {
		goto iz
	}
	m.StepsLeft = b - 1
	Fn1704(m, U, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	BG = *(*int32)(unsafe.Add(a, uint32(l8)))
	v8 = BG + 7
	*(*int32)(unsafe.Add(a, uint32(l8))) = v8 & -8
	if U != 0 {
		goto iA
	}
iB:
	BH = *(*int32)(unsafe.Add(a, uint32(l8)))
	v9 = 3
	wa = BH + U<<(uint(v9)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = wa
	BI = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(wa)>>(uint(v9)%32))))) = uint8(BI)
iC:
	a6 = eF
	a7 = a7 - U
	goto bH
bI:
	uX = 131072
	if uint32(uX) <= uint32(a7) {
		goto iD
	}
	U = a7
iE:
	eF = a6 + U
	if uint32(a7) < 16 {
		b0 = a6
		b1 = l4
		b2 = l5
		goto D
	}
	uY = U - 6
	uZ = a7 - 16
	if uint32(uY) < uint32(uZ) {
		goto iF
	}
	u0 = uZ
iG:
	jE = a6 + u0
	u1 = eF - 6
	eG = -1
	bW = a6
	V = l4
	eH = l5
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dg = *(*int64)(unsafe.Add(a, uint32(bW)+1))
	u2 = 0
	u3 = u2 - eG
	jF = 32
	c = bW + 1
	yd = Dg
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = c + int32(uint32(jF)>>5)
	if uint32(jE) < uint32(jG) {
		goto iJ
	}
	u4 = base.I32_wrap_i64(int64(uint64(yd*33215796281344) >> 48))
	Dh = *(*int64)(unsafe.Add(a, uint32(jG)))
	Bc = *(*int32)(unsafe.Add(a, uint32(c)))
	eI = u3 + c
	Bd = *(*int32)(unsafe.Add(a, uint32(eI)))
	if Bc != Bd {
		goto P
	}
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Bf = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+4)))
	if base.B2i32(Be != Bf)|base.B2i32(u2 <= u3) != 0 {
		goto P
	}
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	Bh = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+5)))
	if Bg != Bh {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l6+u4<<2))) = c - l1
	eK = eI
iK:
	eL = c - eK
	if eL < 262129 {
		goto iL
	}
Q:
	jF = jF + 1
	c = jG
	yd = Dh
	goto iI
iD:
	U = uX
	goto iE
iF:
	u0 = uY
	goto iG
iL:
	u6 = 6
	u7 = c + u6
	u8 = u7 + (u1 - c)
	eM = 0
	jH = 26
	jI = -512
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u9 = eM + u7
	if uint32(u8-4) < uint32(u9) {
		goto bf
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(u9)))
	Bq = *(*int32)(unsafe.Add(a, uint32(eM+(eK+u6))))
	if Bp != Bq {
		goto bf
	}
	va = 4
	eM = eM + va
	jH = jH + va
	jI = jI + 1024
	goto iM
iJ:
	b0 = bW
	b1 = V
	b2 = eH
	goto D
P:
	u5 = l6 + u4<<2
	Bi = *(*int32)(unsafe.Add(a, uint32(u5)))
	*(*int32)(unsafe.Add(a, uint32(u5))) = c - l1
	Bj = *(*int32)(unsafe.Add(a, uint32(c)))
	eJ = l1 + Bi
	Bk = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if Bj != Bk {
		goto Q
	}
	Bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+4)))
	if Bl != Bm {
		goto Q
	}
	Bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+5)))
	if Bn != Bo {
		goto Q
	}
	eK = eJ
	goto iK
iN:
	am = jH
	cK = jI
iO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = am + c - 20
	if uint32(u8) <= uint32(jJ) {
		goto bg
	}
	Br = int32(*(*uint8)(unsafe.Add(a, uint32(am+eK-20))))
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	if Br != Bs {
		goto bg
	}
	am = am + 1
	cK = cK + 256
	goto iO
bf:
	goto iN
iP:
	W = c - bW
	if uint32(W) < 6 {
		bX = W
		goto r
	}
	if uint32(W) <= 129 {
		goto iQ
	}
	if uint32(W) <= 2113 {
		goto iR
	}
	if uint32(W) <= 6209 {
		goto iS
	}
	vg = W << 8
	if uint32(W) <= 22593 {
		goto iT
	}
	bX = vg - 5784041
r:
	*(*int32)(unsafe.Add(a, uint32(V))) = bX
	if W != 0 {
		goto iU
	}
iV:
	if eG != eL {
		goto iW
	}
	vk = eG
	vl = 64
iX:
	cL = am - 20
	vm = c + cL
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = vl
	jO = W + eH
	if uint32(cL) <= 11 {
		goto iY
	}
	if uint32(cL) <= 71 {
		goto iZ
	}
	if uint32(cL) <= 135 {
		goto i0
	}
	if uint32(cL) <= 2119 {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cK - 540609
bh:
	jQ = 16
bi:
	vs = jQ + V
	if uint32(jE) <= uint32(vm) {
		b0 = jJ
		b1 = vs
		b2 = jO
		goto D
	}
	vt = vk
	X = vm
	cM = vs
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vu = 5
	kN = *(*int64)(unsafe.Add(a, uint32(X-vu)))
	ye = 33215796281344
	cc = 48
	aG = 2
	bY = X - l1
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kN*ye)>>(uint(cc)%64)))<<(uint(aG)%32)))) = bY - vu
	yf = 8
	fi = -65536
	fj = 506832829
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kN<<(uint(yf)%64)&fi*fj)>>(uint(cc)%64)))<<(uint(aG)%32)))) = bY - 4
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kN&fi*fj)>>(uint(cc)%64)))<<(uint(aG)%32)))) = bY - 3
	kO = *(*int64)(unsafe.Add(a, uint32(X-aG)))
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kO*ye)>>(uint(cc)%64)))<<(uint(aG)%32)))) = bY - aG
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kO<<(uint(yf)%64)&fi*fj)>>(uint(cc)%64)))<<(uint(aG)%32)))) = bY - 1
	vv = l6 + base.I32_wrap_i64(int64(uint64(kO&fi*fj)>>(uint(cc)%64)))<<(uint(aG)%32)
	Bt = *(*int32)(unsafe.Add(a, uint32(vv)))
	*(*int32)(unsafe.Add(a, uint32(vv))) = bY
	bZ = l1 + Bt
	jR = X - bZ
	if 262128 < jR {
		goto E
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(X)))
	Bv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if Bu != Bv {
		goto E
	}
	Bw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	Bx = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+4)))
	if Bw != Bx {
		goto E
	}
	By = int32(*(*uint8)(unsafe.Add(a, uint32(X)+5)))
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+5)))
	if By != Bz {
		goto E
	}
	vw = 6
	vx = X + vw
	vy = vx + (u1 - X)
	vz = 0
	jS = vz
	eN = vz
	jT = 44
i3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vA = vx + eN
	if uint32(vy-4) < uint32(vA) {
		goto bj
	}
	BA = *(*int32)(unsafe.Add(a, uint32(vA)))
	BB = *(*int32)(unsafe.Add(a, uint32(eN+(bZ+vw))))
	if BA != BB {
		goto bj
	}
	vB = 4
	jS = jS + 1024
	eN = eN + vB
	jT = jT + vB
	goto i3
bg:
	goto iP
iQ:
	vb = 2
	jK = W - vb
	vc = 1
	jL = base.I32_clz(jK) ^ 31 - vc
	vd = int32(uint32(jK) >> (uint(jL) % 32))
	bX = (jK-vd<<(uint(jL)%32))<<8 | (vd + jL<<(uint(vc)%32) + vb)
	goto r
iR:
	ve = W - 66
	vf = base.I32_clz(ve) ^ 31
	bX = vf | int32(int64(int32(-1)<<(uint(vf)%32))+int64(ve))<<8 + 10
	goto r
iS:
	bX = W<<8 - 541163
	goto r
iT:
	bX = vg - 1589738
	goto r
iU:
	base.MemoryCopy(m, eH, bW, W)
	goto iV
iW:
	jM = eL + 3
	vh = base.I32_clz(jM) ^ 31
	jN = 1
	vi = vh - jN
	vj = int32(uint32(jM)>>(uint(vi)%32)) & jN
	vk = eL
	vl = vh<<(uint(jN)%32) | (jM-(vj|2)<<(uint(vi)%32))<<8 | vj + 76
	goto iX
iY:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = am
	jQ = 12
	goto bi
iZ:
	vn = 28
	vo = am - vn
	vp = 1
	jP = base.I32_clz(vo) ^ 31 - vp
	vq = int32(uint32(vo) >> (uint(jP) % 32))
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = cK - vq<<(uint(jP)%32)<<8 | (vq + jP<<(uint(vp)%32) + vn)
	jQ = 12
	goto bi
i0:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = int32(uint32(am-28)>>5) + 54 | cK&7936
	goto bh
i1:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 64
	vr = base.I32_clz(am-92) ^ 31
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = int32(int64(am)+int64(int32(-1)<<(uint(vr)%32)))<<8 | vr - 23500
	goto bh
i4:
	eG = vt
	bW = X
	V = cM
	eH = jO
	goto iH
E:
	goto i4
i5:
	eO = jS
	aE = jT
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jU = X + aE - 38
	if uint32(vy) <= uint32(jU) {
		goto bk
	}
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(aE+bZ-38))))
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(jU))))
	if BC != BD {
		goto bk
	}
	eO = eO + 256
	aE = aE + 1
	goto i6
bj:
	goto i5
i7:
	eP = aE - 38
	vC = eP + X
	if uint32(eP) < 10 {
		eQ = aE
		goto R
	}
	if uint32(eP) <= 133 {
		goto i8
	}
	if uint32(eP) <= 2117 {
		goto i9
	}
	eQ = eO - 540609
R:
	*(*int32)(unsafe.Add(a, uint32(cM))) = eQ
	jW = jR + 3
	vI = base.I32_clz(jW) ^ 31
	jX = 1
	vJ = vI - jX
	vK = int32(uint32(jW)>>(uint(vJ)%32)) & jX
	vL = 8
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = vI<<(uint(jX)%32) | (jW-(vK|2)<<(uint(vJ)%32))<<(uint(vL)%32) | vK + 76
	vM = cM + vL
	if uint32(vC) < uint32(jE) {
		vt = jR
		X = vC
		cM = vM
		goto i2
	}
	b0 = jU
	b1 = vM
	b2 = jO
	goto D
bk:
	goto i7
i8:
	vD = 44
	vE = aE - vD
	vF = 1
	jV = base.I32_clz(vE) ^ 31 - vF
	vG = int32(uint32(vE) >> (uint(jV) % 32))
	eQ = eO - vG<<(uint(jV)%32)<<8 | (vG + jV<<(uint(vF)%32) + vD)
	goto R
i9:
	vH = base.I32_clz(aE-108) ^ 31
	eQ = int32(int64(int32(-1)<<(uint(vH)%32))+int64(aE))<<8 | vH - 27596
	goto R
it:
	Y = eF - b0
	if uint32(Y) < 6 {
		b3 = Y
		goto s
	}
	if uint32(Y) <= 129 {
		goto ja
	}
	if uint32(Y) <= 2113 {
		goto jb
	}
	if uint32(Y) <= 6209 {
		goto jc
	}
	vS = Y << 8
	if uint32(Y) <= 22593 {
		goto jd
	}
	b3 = vS - 5784041
s:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3
	if Y != 0 {
		goto je
	}
jf:
	vT = b1 + 4
	vU = Y + b2
	goto iu
ja:
	vN = 2
	jY = Y - vN
	vO = 1
	jZ = base.I32_clz(jY) ^ 31 - vO
	vP = int32(uint32(jY) >> (uint(jZ) % 32))
	b3 = (jY-vP<<(uint(jZ)%32))<<8 | (vP + jZ<<(uint(vO)%32) + vN)
	goto s
jb:
	vQ = Y - 66
	vR = base.I32_clz(vQ) ^ 31
	b3 = vR | int32(int64(int32(-1)<<(uint(vR)%32))+int64(vQ))<<8 + 10
	goto s
jc:
	b3 = Y<<8 - 541163
	goto s
jd:
	b3 = vS - 1589738
	goto s
je:
	base.MemoryCopy(m, b2, b0, Y)
	goto jf
iv:
	vY = 1
	goto iy
ix:
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(a6+eR))))
	vX = l0 + BE<<2
	BF = *(*int32)(unsafe.Add(a, uint32(vX)))
	*(*int32)(unsafe.Add(a, uint32(vX))) = BF + 1
	eR = eR + 43
	goto iw
iz:
	j0 = *(*int32)(unsafe.Add(a, uint32(l8)))
	j1 = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = j1
	j2 = 3
	vZ = l9 + int32(uint32(j0)>>(uint(j2)%32))
	Di = int64(*(*uint8)(unsafe.Add(a, uint32(vZ))))
	*(*int64)(unsafe.Add(a, uint32(vZ))) = Di
	eS = j0 + j2
	*(*int32)(unsafe.Add(a, uint32(l8))) = eS
	v0 = l9 + int32(uint32(j1)>>(uint(j2)%32))
	Dj = int64(*(*uint8)(unsafe.Add(a, uint32(v0))))
	if uint32(U) < 1048577 {
		goto jg
	}
	v1 = 6
jh:
	if uint32(U) < 65537 {
		goto ji
	}
	j3 = v1
jj:
	j4 = 7
	*(*int64)(unsafe.Add(a, uint32(v0))) = Dj | base.I64_extend_i32_u(j3-4)<<(uint(base.I64_extend_i32_u(j1&j4))%64)
	eT = eS + j3<<2
	*(*int32)(unsafe.Add(a, uint32(l8))) = eT
	v2 = 3
	v3 = l9 + int32(uint32(eS)>>(uint(v2)%32))
	Dk = int64(*(*uint8)(unsafe.Add(a, uint32(v3))))
	v4 = 1
	*(*int64)(unsafe.Add(a, uint32(v3))) = Dk | base.I64_extend_i32_u(U-v4)<<(uint(base.I64_extend_i32_u(eS&j4))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = eT + v4
	v5 = l9 + int32(uint32(eT)>>(uint(v2)%32))
	Dl = int64(*(*uint8)(unsafe.Add(a, uint32(v5))))
	*(*int64)(unsafe.Add(a, uint32(v5))) = Dl | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(eT&j4))%64)
	v6 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = v6 + 13
	v7 = l9 + int32(uint32(v6)>>3)
	Dm = int64(*(*uint8)(unsafe.Add(a, uint32(v7))))
	*(*int64)(unsafe.Add(a, uint32(v7))) = Dm
	m.StepsLeft = b - 1
	Fn1712(m, l0, l5, vV, l4, (vT-l4)>>2, l8, l9)
	a = m.M
	b = m.StepsLeft
	goto iC
jg:
	v1 = 5
	goto jh
ji:
	j3 = 4
	goto jj
iA:
	base.MemoryCopy(m, l9+int32(uint32(v8)>>3), a6, U)
	goto iB
F:
	if uint32(b8) < uint32(eU) {
		goto jk
	}
	w7 = b9
	w8 = ca
jl:
	w9 = w8 - l5
	yt = base.F64_convert_i32_u(Z)
	if base.F64_lt(base.F64_convert_i32_u(w9), base.F64_mul(yt, float64(0.98))) != 0 {
		goto jm
	}
	xa = 0
	base.MemoryFill(m, l0, xa, int32(1024))
	e6 = xa
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e6) < uint32(Z) {
		goto jo
	}
	m.StepsLeft = b - 1
	DF = Fn1669(m, l0, 256)
	a = m.M
	b = m.StepsLeft
	xc = base.F64_lt(DF, base.F64_div(base.F64_mul(base.F64_mul(yt, float64(8)), float64(0.98)), float64(43)))
jp:
	if xc != 0 {
		goto jq
	}
	m.StepsLeft = b - 1
	Fn1704(m, Z, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	Cd = *(*int32)(unsafe.Add(a, uint32(l8)))
	xm = Cd + 7
	*(*int32)(unsafe.Add(a, uint32(l8))) = xm & -8
	if Z != 0 {
		goto jr
	}
js:
	Ce = *(*int32)(unsafe.Add(a, uint32(l8)))
	xn = 3
	xo = Ce + Z<<(uint(xn)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = xo
	Cf = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(xo)>>(uint(xn)%32))))) = uint8(Cf)
jt:
	a8 = eU
	a9 = a9 - Z
	goto bF
bG:
	wb = 131072
	if uint32(wb) <= uint32(a9) {
		goto ju
	}
	Z = a9
jv:
	eU = a8 + Z
	if uint32(a9) < 16 {
		b8 = a8
		b9 = l4
		ca = l5
		goto F
	}
	wc = Z - 6
	wd = a9 - 16
	if uint32(wc) < uint32(wd) {
		goto jw
	}
	we = wd
jx:
	j5 = a8 + we
	wf = eU - 6
	eV = -1
	b4 = a8
	aa = l4
	eW = l5
jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Dn = *(*int64)(unsafe.Add(a, uint32(b4)+1))
	wg = 0
	wh = wg - eV
	j6 = 32
	d = b4 + 1
	yg = Dn
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = d + int32(uint32(j6)>>5)
	if uint32(j5) < uint32(j7) {
		goto jA
	}
	wi = base.I32_wrap_i64(int64(uint64(yg*33215796281344) >> 47))
	Do = *(*int64)(unsafe.Add(a, uint32(j7)))
	BJ = *(*int32)(unsafe.Add(a, uint32(d)))
	eX = wh + d
	BK = *(*int32)(unsafe.Add(a, uint32(eX)))
	if BJ != BK {
		goto S
	}
	BL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+4)))
	if base.B2i32(BL != BM)|base.B2i32(wg <= wh) != 0 {
		goto S
	}
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+5)))
	if BN != BO {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l6+wi<<2))) = d - l1
	eZ = eX
jB:
	e0 = d - eZ
	if e0 < 262129 {
		goto jC
	}
T:
	j6 = j6 + 1
	d = j7
	yg = Do
	goto jz
ju:
	Z = wb
	goto jv
jw:
	we = wc
	goto jx
jC:
	wk = 6
	wl = d + wk
	wm = wl + (wf - d)
	e1 = 0
	j8 = 26
	j9 = -512
jD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wn = e1 + wl
	if uint32(wm-4) < uint32(wn) {
		goto bl
	}
	BW = *(*int32)(unsafe.Add(a, uint32(wn)))
	BX = *(*int32)(unsafe.Add(a, uint32(e1+(eZ+wk))))
	if BW != BX {
		goto bl
	}
	wo = 4
	e1 = e1 + wo
	j8 = j8 + wo
	j9 = j9 + 1024
	goto jD
jA:
	b8 = b4
	b9 = aa
	ca = eW
	goto F
S:
	wj = l6 + wi<<2
	BP = *(*int32)(unsafe.Add(a, uint32(wj)))
	*(*int32)(unsafe.Add(a, uint32(wj))) = d - l1
	BQ = *(*int32)(unsafe.Add(a, uint32(d)))
	eY = l1 + BP
	BR = *(*int32)(unsafe.Add(a, uint32(eY)))
	if BQ != BR {
		goto T
	}
	BS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+4)))
	if BS != BT {
		goto T
	}
	BU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+5)))
	if BU != BV {
		goto T
	}
	eZ = eY
	goto jB
jE:
	an = j8
	cN = j9
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = an + d - 20
	if uint32(wm) <= uint32(ka) {
		goto bm
	}
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(an+eZ-20))))
	BZ = int32(*(*uint8)(unsafe.Add(a, uint32(ka))))
	if BY != BZ {
		goto bm
	}
	an = an + 1
	cN = cN + 256
	goto jF
bl:
	goto jE
jG:
	ab = d - b4
	if uint32(ab) < 6 {
		b5 = ab
		goto t
	}
	if uint32(ab) <= 129 {
		goto jH
	}
	if uint32(ab) <= 2113 {
		goto jI
	}
	if uint32(ab) <= 6209 {
		goto jJ
	}
	wu = ab << 8
	if uint32(ab) <= 22593 {
		goto jK
	}
	b5 = wu - 5784041
t:
	*(*int32)(unsafe.Add(a, uint32(aa))) = b5
	if ab != 0 {
		goto jL
	}
jM:
	if eV != e0 {
		goto jN
	}
	wy = eV
	wz = 64
jO:
	cO = an - 20
	wA = d + cO
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = wz
	kf = ab + eW
	if uint32(cO) <= 11 {
		goto jP
	}
	if uint32(cO) <= 71 {
		goto jQ
	}
	if uint32(cO) <= 135 {
		goto jR
	}
	if uint32(cO) <= 2119 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cN - 540609
bn:
	kh = 16
bo:
	wG = kh + aa
	if uint32(j5) <= uint32(wA) {
		b8 = ka
		b9 = wG
		ca = kf
		goto F
	}
	wH = wy
	ac = wA
	cP = wG
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wI = 5
	kP = *(*int64)(unsafe.Add(a, uint32(ac-wI)))
	yh = 33215796281344
	cd = 47
	aH = 2
	b6 = ac - l1
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kP*yh)>>(uint(cd)%64)))<<(uint(aH)%32)))) = b6 - wI
	yi = 8
	fk = -65536
	fl = 506832829
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kP<<(uint(yi)%64)&fk*fl)>>(uint(cd)%64)))<<(uint(aH)%32)))) = b6 - 4
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kP&fk*fl)>>(uint(cd)%64)))<<(uint(aH)%32)))) = b6 - 3
	kQ = *(*int64)(unsafe.Add(a, uint32(ac-aH)))
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kQ*yh)>>(uint(cd)%64)))<<(uint(aH)%32)))) = b6 - aH
	*(*int32)(unsafe.Add(a, uint32(l6+base.I32_wrap_i64(int64(uint64(kQ<<(uint(yi)%64)&fk*fl)>>(uint(cd)%64)))<<(uint(aH)%32)))) = b6 - 1
	wJ = l6 + base.I32_wrap_i64(int64(uint64(kQ&fk*fl)>>(uint(cd)%64)))<<(uint(aH)%32)
	B0 = *(*int32)(unsafe.Add(a, uint32(wJ)))
	*(*int32)(unsafe.Add(a, uint32(wJ))) = b6
	b7 = l1 + B0
	ki = ac - b7
	if 262128 < ki {
		goto G
	}
	B1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	B2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if B1 != B2 {
		goto G
	}
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	B4 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+4)))
	if B3 != B4 {
		goto G
	}
	B5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+5)))
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+5)))
	if B5 != B6 {
		goto G
	}
	wK = 6
	wL = ac + wK
	wM = wL + (wf - ac)
	wN = 0
	kj = wN
	e2 = wN
	kk = 44
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wO = wL + e2
	if uint32(wM-4) < uint32(wO) {
		goto bp
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(wO)))
	B8 = *(*int32)(unsafe.Add(a, uint32(e2+(b7+wK))))
	if B7 != B8 {
		goto bp
	}
	wP = 4
	kj = kj + 1024
	e2 = e2 + wP
	kk = kk + wP
	goto jU
bm:
	goto jG
jH:
	wp = 2
	kb = ab - wp
	wq = 1
	kc = base.I32_clz(kb) ^ 31 - wq
	wr = int32(uint32(kb) >> (uint(kc) % 32))
	b5 = (kb-wr<<(uint(kc)%32))<<8 | (wr + kc<<(uint(wq)%32) + wp)
	goto t
jI:
	ws = ab - 66
	wt = base.I32_clz(ws) ^ 31
	b5 = wt | int32(int64(int32(-1)<<(uint(wt)%32))+int64(ws))<<8 + 10
	goto t
jJ:
	b5 = ab<<8 - 541163
	goto t
jK:
	b5 = wu - 1589738
	goto t
jL:
	base.MemoryCopy(m, eW, b4, ab)
	goto jM
jN:
	kd = e0 + 3
	wv = base.I32_clz(kd) ^ 31
	ke = 1
	ww = wv - ke
	wx = int32(uint32(kd)>>(uint(ww)%32)) & ke
	wy = e0
	wz = wv<<(uint(ke)%32) | (kd-(wx|2)<<(uint(ww)%32))<<8 | wx + 76
	goto jO
jP:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = an
	kh = 12
	goto bo
jQ:
	wB = 28
	wC = an - wB
	wD = 1
	kg = base.I32_clz(wC) ^ 31 - wD
	wE = int32(uint32(wC) >> (uint(kg) % 32))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cN - wE<<(uint(kg)%32)<<8 | (wE + kg<<(uint(wD)%32) + wB)
	kh = 12
	goto bo
jR:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = int32(uint32(an-28)>>5) + 54 | cN&7936
	goto bn
jS:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 64
	wF = base.I32_clz(an-92) ^ 31
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = int32(int64(an)+int64(int32(-1)<<(uint(wF)%32)))<<8 | wF - 23500
	goto bn
jV:
	eV = wH
	b4 = ac
	aa = cP
	eW = kf
	goto jy
G:
	goto jV
jW:
	e3 = kj
	aF = kk
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = ac + aF - 38
	if uint32(wM) <= uint32(kl) {
		goto bq
	}
	B9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+b7-38))))
	Ca = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	if B9 != Ca {
		goto bq
	}
	e3 = e3 + 256
	aF = aF + 1
	goto jX
bp:
	goto jW
jY:
	e4 = aF - 38
	wQ = e4 + ac
	if uint32(e4) < 10 {
		e5 = aF
		goto U
	}
	if uint32(e4) <= 133 {
		goto jZ
	}
	if uint32(e4) <= 2117 {
		goto j0
	}
	e5 = e3 - 540609
U:
	*(*int32)(unsafe.Add(a, uint32(cP))) = e5
	kn = ki + 3
	wW = base.I32_clz(kn) ^ 31
	ko = 1
	wX = wW - ko
	wY = int32(uint32(kn)>>(uint(wX)%32)) & ko
	wZ = 8
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = wW<<(uint(ko)%32) | (kn-(wY|2)<<(uint(wX)%32))<<(uint(wZ)%32) | wY + 76
	w0 = cP + wZ
	if uint32(wQ) < uint32(j5) {
		wH = ki
		ac = wQ
		cP = w0
		goto jT
	}
	b8 = kl
	b9 = w0
	ca = kf
	goto F
bq:
	goto jY
jZ:
	wR = 44
	wS = aF - wR
	wT = 1
	km = base.I32_clz(wS) ^ 31 - wT
	wU = int32(uint32(wS) >> (uint(km) % 32))
	e5 = e3 - wU<<(uint(km)%32)<<8 | (wU + km<<(uint(wT)%32) + wR)
	goto U
j0:
	wV = base.I32_clz(aF-108) ^ 31
	e5 = int32(int64(int32(-1)<<(uint(wV)%32))+int64(aF))<<8 | wV - 27596
	goto U
jk:
	ad = eU - b8
	if uint32(ad) < 6 {
		cb = ad
		goto u
	}
	if uint32(ad) <= 129 {
		goto j1
	}
	if uint32(ad) <= 2113 {
		goto j2
	}
	if uint32(ad) <= 6209 {
		goto j3
	}
	w6 = ad << 8
	if uint32(ad) <= 22593 {
		goto j4
	}
	cb = w6 - 5784041
u:
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb
	if ad != 0 {
		goto j5
	}
j6:
	w7 = b9 + 4
	w8 = ad + ca
	goto jl
j1:
	w1 = 2
	kp = ad - w1
	w2 = 1
	kq = base.I32_clz(kp) ^ 31 - w2
	w3 = int32(uint32(kp) >> (uint(kq) % 32))
	cb = (kp-w3<<(uint(kq)%32))<<8 | (w3 + kq<<(uint(w2)%32) + w1)
	goto u
j2:
	w4 = ad - 66
	w5 = base.I32_clz(w4) ^ 31
	cb = w5 | int32(int64(int32(-1)<<(uint(w5)%32))+int64(w4))<<8 + 10
	goto u
j3:
	cb = ad<<8 - 541163
	goto u
j4:
	cb = w6 - 1589738
	goto u
j5:
	base.MemoryCopy(m, ca, b8, ad)
	goto j6
jm:
	xc = 1
	goto jp
jo:
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(a8+e6))))
	xb = l0 + Cb<<2
	Cc = *(*int32)(unsafe.Add(a, uint32(xb)))
	*(*int32)(unsafe.Add(a, uint32(xb))) = Cc + 1
	e6 = e6 + 43
	goto jn
jq:
	kr = *(*int32)(unsafe.Add(a, uint32(l8)))
	ks = kr + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = ks
	kt = 3
	xd = l9 + int32(uint32(kr)>>(uint(kt)%32))
	Dp = int64(*(*uint8)(unsafe.Add(a, uint32(xd))))
	*(*int64)(unsafe.Add(a, uint32(xd))) = Dp
	e7 = kr + kt
	*(*int32)(unsafe.Add(a, uint32(l8))) = e7
	xe = l9 + int32(uint32(ks)>>(uint(kt)%32))
	Dq = int64(*(*uint8)(unsafe.Add(a, uint32(xe))))
	if uint32(Z) < 1048577 {
		goto j7
	}
	xf = 6
j8:
	if uint32(Z) < 65537 {
		goto j9
	}
	ku = xf
ka:
	kv = 7
	*(*int64)(unsafe.Add(a, uint32(xe))) = Dq | base.I64_extend_i32_u(ku-4)<<(uint(base.I64_extend_i32_u(ks&kv))%64)
	e8 = e7 + ku<<2
	*(*int32)(unsafe.Add(a, uint32(l8))) = e8
	xg = 3
	xh = l9 + int32(uint32(e7)>>(uint(xg)%32))
	Dr = int64(*(*uint8)(unsafe.Add(a, uint32(xh))))
	xi = 1
	*(*int64)(unsafe.Add(a, uint32(xh))) = Dr | base.I64_extend_i32_u(Z-xi)<<(uint(base.I64_extend_i32_u(e7&kv))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = e8 + xi
	xj = l9 + int32(uint32(e8)>>(uint(xg)%32))
	Ds = int64(*(*uint8)(unsafe.Add(a, uint32(xj))))
	*(*int64)(unsafe.Add(a, uint32(xj))) = Ds | base.I64_extend_i32_u(int32(0))<<(uint(base.I64_extend_i32_u(e8&kv))%64)
	xk = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = xk + 13
	xl = l9 + int32(uint32(xk)>>3)
	Dt = int64(*(*uint8)(unsafe.Add(a, uint32(xl))))
	*(*int64)(unsafe.Add(a, uint32(xl))) = Dt
	m.StepsLeft = b - 1
	Fn1712(m, l0, l5, w9, l4, (w7-l4)>>2, l8, l9)
	a = m.M
	b = m.StepsLeft
	goto jt
j7:
	xf = 5
	goto j8
j9:
	ku = 4
	goto ka
jr:
	base.MemoryCopy(m, l9+int32(uint32(xm)>>3), a8, Z)
	goto js
bB:
	xp = l9 + int32(uint32(cQ)>>3)
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(xp))))
	xq = -1
	xr = 7
	Ci = Ch & int32(int64(xq<<(uint(cQ&xr)%32))^int64(xq))
	*(*uint8)(unsafe.Add(a, uint32(xp))) = uint8(Ci)
	*(*int32)(unsafe.Add(a, uint32(l8))) = cQ
	m.StepsLeft = b - 1
	Fn1704(m, l2, 1, l8, l9)
	a = m.M
	b = m.StepsLeft
	Cj = *(*int32)(unsafe.Add(a, uint32(l8)))
	xs = Cj + xr
	*(*int32)(unsafe.Add(a, uint32(l8))) = xs & -8
	if l2 != 0 {
		goto kb
	}
kc:
	Ck = *(*int32)(unsafe.Add(a, uint32(l8)))
	xt = 3
	xu = Ck + l2<<(uint(xt)%32)
	*(*int32)(unsafe.Add(a, uint32(l8))) = xu
	Cl = 0
	*(*uint8)(unsafe.Add(a, uint32(l9+int32(uint32(xu)>>(uint(xt)%32))))) = uint8(Cl)
	goto bC
kb:
	base.MemoryCopy(m, l9+int32(uint32(xs)>>3), l1, l2)
	goto kc
bD:
	e9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	kw = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(l8))) = kw
	xv = 3
	xw = l9 + int32(uint32(e9)>>(uint(xv)%32))
	Du = int64(*(*uint8)(unsafe.Add(a, uint32(xw))))
	yj = 1
	xx = 7
	*(*int64)(unsafe.Add(a, uint32(xw))) = Du | yj<<(uint(base.I64_extend_i32_u(e9&xx))%64)
	xy = l9 + int32(uint32(kw)>>(uint(xv)%32))
	Dv = int64(*(*uint8)(unsafe.Add(a, uint32(xy))))
	*(*int64)(unsafe.Add(a, uint32(xy))) = Dv | yj<<(uint(base.I64_extend_i32_u(kw&xx))%64)
	*(*int32)(unsafe.Add(a, uint32(l8))) = (e9 + 9) & -8
	goto bE
}
func Fn4648(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d2, ym, q, yn, lC, lD, yo, gG, yp, yq, lE, lF, yr, E, lG, ys int32
	var lH, lI, lJ, yt, gH, gI, gJ, gK, yu, O, ad, lK, yv, yw, lL, yx int32
	var yy, yz, yA, yB, yC, yD, yE, ah, yF, lM, gL, F, ba, yG, yH, yI int32
	var f, yJ, yK, gM, yL, gN, yM, yN, yO, gO, yP, yQ, yR, g, yS, yT int32
	var k, yU, gP, aC, aD, yV, aE, yW, aF, yX, aG, yY, aW, yZ, aX, y0 int32
	var aY, y1, aZ, y2, a0, y3, bu, y4, y5, y6, ai, y7, d3, y8, lN, y9 int32
	var za, zb, zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp int32
	var zq, zr, lO, zs, zt, zu, zv, zw, zx, zy, zz, zA, lP, zB, zC, zD int32
	var zE, zF, zG, zH, zI, zJ, lQ, zK, zL, zM, zN, zO, zP, lR, lS, a1 int32
	var zQ, zR, zS, lT, gQ, zT, zU, gR, lU, zV, zW, zX, lV, zY, zZ, z0 int32
	var a2, z1, lW, z2, z3, z4, z5, z6, an, gS, z7, c, z8, z9, Aa, lX int32
	var Ab, Ac, Ad, Ae, lY, lZ, l2, l3, gT, gU, l4, d4, d5, bv, d6, bb int32
	var gV, l5, Af, Ag, Ah, Ai, cC, bZ, l6, gW, aH, Aj, I, Ak, e, l7 int32
	var l8, Al, l9, d7, ma, mb, Am, An, Ao, Ap, Aq, Ar, As, At, d8, gX int32
	var mc, md, me, gY, cD, mf, cE, mg, mh, mi, mj, gZ, mk, ml, mm, Au int32
	var d9, mn, Av, cF, cG, cH, mo, mp, Aw, ea, mq, mr, Ax, ms, Ay, Az int32
	var AA, AB, AC, b0, bw, bx, AD, AE, AF, eb, g0, mt, mu, mv, g1, cI int32
	var mw, cJ, mx, my, mz, mA, g2, mB, mC, mD, AG, ec, mE, AH, cK, cL int32
	var cM, mF, mG, AI, ed, mH, mI, AJ, mJ, AK, AL, AM, AN, AO, b1, by int32
	var bz, AP, AQ, AR, mK, mL, AS, mM, ee, mN, mO, AT, AU, AV, AW, AX int32
	var AY, AZ, A0, g3, A1, A2, mP, mQ, A3, ef, mR, mS, A4, A5, A6, A7 int32
	var A8, A9, Ba, Bb, mT, Bc, Bd, Be, g4, b2, mU, mV, mW, cN, mX, Bf int32
	var Bg, Bh, mY, Bi, Bj, Bk, Bl, Bm, mZ, Bn, Bo, eg, m0, Bp, Bq, Br int32
	var Bs, Bt, Bu, Bv, Bw, Bx, By, Bz, m1, BA, BB, m2, BC, m3, BD, g5 int32
	var BE, eh, BF, m4, BG, BH, BI, BJ, BK, m5, m6, b3, ei, BL, BM, BN int32
	var BO, BP, BQ, g6, g7, cO, BR, BS, BT, BU, m7, m8, m9, na, nb, BV int32
	var ej, nc, nd, ne, BW, ek, nf, el, ng, nh, BX, em, ni, g8, nj, nk int32
	var BY, BZ, B0, B1, g9, B2, B3, B4, B5, B6, en, nl, nm, B7, eo, nn int32
	var ha, no, np, B8, B9, Ca, Cb, hb, Cc, Cd, Ce, Cf, Cg, ep, nq, nr int32
	var Ch, eq, ns, hc, nt, nu, Ci, Cj, Ck, Cl, hd, Cm, Cn, Co, Cp, Cq int32
	var nv, nw, Cr, nx, er, ny, nz, Cs, Ct, Cu, Cv, cP, Cw, Cx, Cy, Cz int32
	var CA, bA, cQ, CB, CC, nA, nB, nC, CD, CE, CF, nD, nE, CG, nF, CH int32
	var CI, CJ, nG, nH, CK, nI, es, nJ, nK, CL, CM, CN, CO, cR, CP, CQ int32
	var CR, CS, CT, aI, CU, he, CV, CW, CX, CY, CZ, C0, C1, C2, nL, nM int32
	var C3, nN, C4, C5, C6, nO, nP, C7, nQ, et, nR, nS, C8, C9, Da, Db int32
	var cS, Dc, Dd, nT, De, Df, Dg, nU, nV, nW, Dh, Di, Dj, Dk, nX, nY int32
	var Dl, nZ, eu, n0, n1, Dm, Dn, Do, Dp, hf, Dq, Dr, Ds, Dt, Du, Dv int32
	var n2, ao, Dw, n3, Dx, Dy, Dz, ev, n4, n5, n6, n7, n8, DA, ew, n9 int32
	var DB, hg, oa, DC, ob, DD, DE, DF, DG, oc, od, DH, ex, oe, DI, DJ int32
	var DK, of, DL, i, DM, U, DN, hh, DO, DP, DQ, DR, og, DS, oh, DT int32
	var oi, hi, DU, hj, oj, DV, ok, DW, DX, ol, DY, om, DZ, D0, D1, D2 int32
	var D3, D4, D5, D6, D7, D8, V, D9, hk, Ea, Eb, Ec, Ed, on, oo, Ee int32
	var op, Ef, oq, hl, Eg, or, os, Eh, Ei, ot, Ej, hm, ou, Ek, El, Em int32
	var ov, En, Eo, W, Ep, hn, Eq, Er, Es, Et, ow, ox, Eu, oy, Ev, oz int32
	var ho, Ew, oA, oB, Ex, Ey, oC, Ez, hp, oD, EA, EB, EC, oE, ED, EE int32
	var X, EF, hq, EG, EH, EI, EJ, oF, oG, EK, oH, EL, oI, hr, EM, oJ int32
	var oK, EN, EO, oL, EP, hs, oM, EQ, ER, ES, oN, ET, EU, Y, EV, ht int32
	var EW, EX, EY, EZ, oO, oP, E0, oQ, E1, oR, hu, E2, oS, oT, E3, E4 int32
	var oU, E5, hv, oV, E6, E7, E8, oW, E9, Fa, Z, Fb, hw, Fc, Fd, Fe int32
	var Ff, oX, oY, Fg, oZ, Fh, o0, hx, Fi, o1, o2, Fj, Fk, o3, Fl, hy int32
	var o4, Fm, Fn, Fo, Fp, Fq, Fr, Fs, aa, Ft, hz, Fu, Fv, Fw, Fx, o5 int32
	var o6, Fy, o7, Fz, o8, hA, FA, o9, pa, FB, FC, pb, FD, hB, pc, FE int32
	var FF, FG, FH, FI, FJ, FK, P, FL, hC, FM, FN, FO, FP, pd, pe, FQ int32
	var pf, FR, pg, hD, FS, ph, pi, FT, FU, pj, FV, hE, pk, FW, FX, FY int32
	var pl, FZ, F0, F1, F2, F3, F4, F5, F6, pm, pn, F7, ey, po, F8, F9 int32
	var Ga, pp, pq, Gb, pr, ez, ps, pt, Gc, Gd, Ge, Gf, pu, Gg, Gh, Gi int32
	var Gj, Gk, Gl, Gm, b4, Gn, pv, pw, Go, eA, px, py, Gp, pz, Gq, pA int32
	var Gr, Gs, Gt, pB, Gu, Gv, Gw, Gx, Gy, Gz, GA, pC, pD, GB, eB, pE int32
	var pF, pG, GC, eC, pH, GD, ap, GE, GF, GG, hF, Q, GH, pI, pJ, GI int32
	var eD, pK, GJ, GK, GL, GM, GN, pL, pM, pN, GO, eE, pO, cT, GP, GQ int32
	var GR, GS, pP, GT, hG, pQ, pR, GU, eF, pS, GV, GW, pT, pU, pV, pW int32
	var GX, pX, GY, hH, GZ, pY, pZ, b5, hI, p0, G1, eG, p1, G2, G3, G4 int32
	var G5, G6, p2, G7, p3, G8, p4, p5, G9, cU, hJ, Ha, Hb, Hc, p6, p7 int32
	var p8, Hd, eH, eI, He, p9, Hf, Hg, Hh, Hi, Hj, Hk, Hl, qa, qb, qc int32
	var Hm, Hn, Ho, Hp, Hq, Hr, qd, qe, Hs, eJ, qf, Ht, Hu, Hv, Hw, G int32
	var qg, qh, Hx, qi, eK, qj, qk, ql, Hy, eL, qm, qn, Hz, HA, qo, HB int32
	var eM, qp, qq, eN, qr, HC, eO, qs, cV, eP, hK, hL, eQ, hM, hN, HD int32
	var eR, qt, s, t, o, l, u, v, w, x, y, qu, HE, j, HF, z int32
	var bc, HG, hO, HH, qv, HI, HJ, HK, HL, HM, HN, HO, qw, qx, HP, HQ int32
	var HR, hP, qy, eS, hQ, HS, qz, HT, eT, cW, HU, cX, HV, HW, eU, qA int32
	var qB, hR, qC, R, qD, HX, hS, qE, HY, b6, HZ, H0, hT, H1, H2, H3 int32
	var H4, H5, H6, H7, hU, qF, H8, b7, H9, Ia, hV, Ib, Ic, Id, Ie, If int32
	var Ig, Ih, Ii, Ij, Ik, Il, Im, In, Io, Ip, Iq, Ir, qG, hW, Is, qH int32
	var eV, hX, It, Iu, Iv, eW, qI, ab, eX, qJ, cY, Iw, Ix, Iy, Iz, IA int32
	var IB, qK, IC, ID, hY, IE, cZ, hZ, h0, IF, IG, IH, h1, qL, b8, II int32
	var h2, h3, IJ, qM, eY, qN, IK, h4, eZ, h5, qO, qP, qQ, c0, IL, qR int32
	var e0, IM, h6, h7, qS, qT, h8, qU, h9, qV, qW, qX, qY, qZ, c1, q0 int32
	var ia, IN, q1, q2, q3, IO, q4, q5, c2, q6, q7, q8, bB, IP, IQ, IR int32
	var q9, ra, IS, IT, IU, rb, IV, rc, ib, ic, IW, IX, IY, IZ, I0, rd int32
	var re, I1, I2, I3, id, ac, c3, rf, I4, I5, rg, I6, I7, c4, I8, I9 int32
	var rh, Ja, Jb, b9, Jc, ri, Jd, Je, rj, Jf, Jg, c5, Jh, Ji, rk, Jj int32
	var Jk, ca, Jl, rl, Jm, Jn, rm, ie, Jo, Jp, Jq, e1, Jr, Js, Jt, Ju int32
	var d, Jv, rn, Jw, ro, Jx, Jy, Jz, rp, JA, rq, JB, JC, rr, JD, JE int32
	var JF, JG, JH, JI, JJ, JK, a3, JL, JM, JN, rs, JO, JP, JQ, JR, JS int32
	var e2, JT, rt, JU, ru, JV, JW, bd, JX, JY, rv, rw, JZ, ig, J0, J1 int32
	var J2, J3, aJ, ih, J4, J5, rx, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke int32
	var bC, Kf, Kg, Kh, Ki, Kj, Kk, Kl, Km, Kn, Ko, ry, Kp, Kq, rz, Kr int32
	var c6, Ks, cb, Kt, rA, Ku, Kv, rB, Kw, cc, Kx, Ky, Kz, cd, KA, KB int32
	var c7, ii, KC, KD, KE, e3, KF, KG, KH, rC, KI, KJ, KK, KL, c8, ij int32
	var KM, KN, KO, c9, KP, KQ, KR, KS, da, ik, KT, KU, KV, db, KW, KX int32
	var KY, KZ, K0, K1, rD, K2, rE, K3, K4, K5, K6, K7, K8, K9, La, rF int32
	var Lb, Lc, Ld, Le, Lf, Lg, rG, Lh, e4, Li, rH, dc, il, Lj, Lk, Ll int32
	var dd, Lm, Ln, Lo, Lp, Lq, Lr, rI, Ls, Lt, Lu, Lv, Lw, Lx, bD, J int32
	var Ly, de, Lz, rJ, LA, rK, LB, LC, LD, rL, LE, rM, LF, LG, LH, LI int32
	var LJ, rN, LK, LL, LM, LN, LO, K, LP, df, LQ, rO, LR, rP, rQ, LS int32
	var LT, LU, rR, LV, LW, LX, rS, LY, rT, rU, LZ, L0, L2, L9, Ma, Mb int32
	var Mc, Md, Me, Mf, Mg, Mh, rV, Mi, e5, ce, im, Mj, Mk, Ml, bE, Mm int32
	var rW, rX, Mn, Mo, cf, rY, Mp, rZ, in, dg, dh, io, Mq, Mr, Ms, di int32
	var Mt, Mu, r0, Mv, r1, Mw, Mx, ip, My, Mz, be, r2, r3, MA, r4, MB int32
	var iq, cg, ir, MC, MD, ME, is, MF, MG, MH, r5, r6, MI, a4, MJ, e6 int32
	var MK, r7, ML, r8, MM, MN, MO, r9, MP, sa, MQ, MR, MS, MT, MU, MV int32
	var MW, MX, MY, MZ, sb, sc, M0, M1, sd, se, sf, M2, it, M3, M4, M5 int32
	var iu, M6, M7, M8, iv, M9, Na, Nb, Nc, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, iw, Nd, Ne, Nf, ix, Ng, Nh, Ni, iy, Nj, Nk, Nl, Nm int32
	var aq, ar, h, as, at, au, av, aw, ax, ay, sg, Nn, No, Np, Nq, Nr int32
	var Ns, sh, Nt, Nu, Nv, Nw, Nx, Ny, Nz, si, NA, iz, dt, iA, NB, NC int32
	var ND, ch, sj, NE, iB, bF, e7, du, sk, iC, NF, NG, NH, e8, NI, iD int32
	var iE, sl, NJ, NK, NL, e9, sm, iF, sn, so, iG, sp, sq, iH, sr, ss int32
	var iI, st, NM, su, sv, dv, iJ, iK, NN, NO, NP, fa, NQ, sw, iL, NR int32
	var NS, sx, sy, NT, sz, sA, NU, sB, NV, iM, sC, NW, ci, NX, sD, NY int32
	var NZ, N0, N1, N2, N3, N4, dw, iN, N5, N6, N7, dx, sE, N8, iO, dy int32
	var iP, N9, Oa, Ob, cj, Oc, Od, Oe, sF, iQ, sG, Of, Og, sH, iR, sI int32
	var fb, iS, sJ, Oh, Oi, Oj, iT, sK, sL, Ok, sM, Ol, Om, On, sN, sO int32
	var Oo, iU, sP, Op, ck, Oq, Or, Os, Ot, Ou, Ov, Ow, Ox, dz, iV, Oy int32
	var Oz, OA, fc, sQ, OB, dA, iW, iX, OC, OD, OE, fd, OF, OG, OH, iY int32
	var iZ, sR, OI, OJ, OK, i0, sS, sT, OL, sU, OM, ON, OO, sV, OP, bG int32
	var sW, OQ, cl, OR, sX, OS, OT, OU, OV, OW, OX, OY, OZ, O0, cm, dB int32
	var fe, O1, O2, O3, O4, O5, O6, O7, O8, i1, O9, Pa, Pb, ff, sY, Pc int32
	var i2, dC, i3, Pd, Pe, Pf, fg, Pg, Ph, Pi, i4, i5, sZ, s0, Pj, Pk int32
	var s1, Pl, S, i6, s2, Pm, i7, cn, fh, Pn, Po, Pp, fi, s3, i8, s4 int32
	var s5, Pq, co, dD, Pr, fj, i9, s6, s7, s8, fk, Ps, s9, Pt, Pu, dE int32
	var ta, ja, tb, Pv, tc, td, Pw, te, tf, Px, Py, Pz, tg, th, PA, ti int32
	var PB, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, PC, PD, tj int32
	var tk, T, tl, tm, tn, to, tp, tq, tr, ts, tt, PE, tu, PF, PG, PH int32
	var PI, PJ, PK, PL, tv, PM, jb, dF, jc, PN, PO, PP, bf, az, PQ, tw int32
	var PR, jd, aK, tx, je, PS, PT, PU, jf, PV, PW, ty, jg, PX, PY, PZ int32
	var jh, ji, tz, bH, jj, P0, P1, P2, jk, P3, tA, jl, jm, P4, P5, P6 int32
	var jn, jo, jp, jq, jr, tB, P7, tC, P8, P9, tD, Qa, tE, Qb, Qc, Qd int32
	var Qe, Qf, dG, Qg, Qh, js, Qi, Qj, Qk, jt, Ql, Qm, tF, Qn, tG, tH int32
	var Qo, tI, Qp, Qq, Qr, Qs, aL, aM, B, C, aN, aO, aP, aQ, aR, Qt int32
	var aS, fx, bI, Qu, tJ, Qv, Qw, tK, tL, tM, tN, Qx, Qy, tO, tP, tQ int32
	var ju, tR, fy, fz, jv, Qz, QA, jw, tS, fA, QB, QC, jx, fB, QD, QE int32
	var tT, tU, jy, jz, dH, tV, jA, tW, QF, fC, jB, tX, tY, QG, tZ, fD int32
	var t0, t1, QH, t2, dI, t3, jC, QI, QJ, QK, jD, fE, QL, t4, QM, t5 int32
	var jE, t6, QN, t7, t8, QO, t9, ua, ub, fF, bJ, QP, uc, QQ, QR, ud int32
	var ue, uf, ug, QS, QT, uh, ui, uj, jF, uk, fG, fH, jG, QU, QV, jH int32
	var ul, fI, QW, QX, jI, fJ, QY, QZ, um, un, jJ, uo, Q0, Q1, Q2, Q3 int32
	var Q4, Q5, D, Q6, A, Q7, Q8, Q9, jK, bK, Ra, up, dJ, dK, dL, fK int32
	var dM, uq, jL, Rb, Rc, Rd, jM, ur, Re, Rf, Rg, fL, us, jN, Rh, Ri int32
	var Rj, jO, ut, Rk, Rl, Rm, fM, Rn, jP, uu, uv, Ro, Rp, Rq, Rr, uw int32
	var ux, uy, Rs, Rt, dN, jQ, Ru, Rv, uz, uA, uB, jR, Rw, Rx, Ry, Rz int32
	var RA, RB, uC, RC, uD, RD, RE, RF, jS, fN, RG, uE, uF, uG, dO, uH int32
	var jT, RH, RI, RJ, jU, RK, RL, uI, RM, jV, jW, uJ, jX, jY, uK, RN int32
	var uL, uM, RO, uN, RP, fO, jZ, RQ, RR, RS, j0, RT, uO, RU, j1, j2 int32
	var bg, uP, RV, j3, uQ, uR, RW, fP, RX, fQ, uS, RY, fR, RZ, j4, j5 int32
	var uT, R0, uU, uV, uW, R1, uX, fS, j6, j7, R2, uY, R3, fT, j8, uZ int32
	var u0, u1, j9, u2, u3, fU, fV, u4, R4, R5, ka, R6, R7, u5, dP, u6 int32
	var kb, R8, R9, Sa, a5, Sb, u7, kc, u8, fW, kd, Sc, ke, u9, Sd, va int32
	var Se, fX, vb, Sf, vc, vd, bh, ve, Sg, kf, vf, vg, Sh, fY, Si, fZ int32
	var vh, Sj, f0, Sk, kg, kh, vi, Sl, vj, vk, vl, Sm, vm, f1, ki, kj int32
	var Sn, vn, So, f2, kk, vo, vp, vq, kl, vr, vs, f3, f4, Sp, Sq, Sr int32
	var Ss, St, dQ, Su, Sv, Sw, vt, dR, f5, Sx, L, bL, dS, r, Sy, Sz int32
	var vu, vv, vw, km, vx, vy, SA, kn, SB, vz, vA, SC, ko, kp, SD, SE int32
	var SF, vB, f6, dT, vC, SG, SH, f7, vD, vE, vF, vG, kq, vH, vI, vJ int32
	var f8, bi, vK, vL, vM, kr, vN, dU, vO, SI, vP, SJ, vQ, ks, f9, SK int32
	var SL, N, kt, vR, vS, vT, SM, SN, vU, vV, ku, vW, vX, vY, kv, kw int32
	var p, ga, kx, ky, kz, kA, kB, gb, SO, aj, SP, SQ, SR, a6, SS, vZ int32
	var kC, bj, ST, kD, kE, SU, kF, v0, a7, v1, v2, v3, bM, kG, SV, SW int32
	var SX, SY, SZ, v4, v5, cp, v6, v7, v8, S0, gc, bk, v9, S1, wa, wb int32
	var dV, S2, wc, gd, wd, we, ge, S3, S4, S5, S6, gf, S7, S8, S9, Ta int32
	var Tb, Tc, wf, Td, Te, wg, wh, kH, wi, Tf, Tg, Th, wj, Ti, Tj, wk int32
	var wl, wm, a8, wn, Tk, Tl, Tm, Tn, wo, To, wp, ak, Tp, kI, kJ, Tq int32
	var wq, gg, kK, wr, kL, ws, dW, a9, wt, Tr, Ts, Tt, Tu, wu, Tv, Tw int32
	var wv, ww, gh, wx, wy, wz, dX, wA, cq, wB, Tx, kM, wC, Ty, Tz, gi int32
	var gj, gk, wD, wE, wF, wG, gl, TA, kN, TB, wH, TC, TD, wI, wJ, wK int32
	var wL, TE, wM, gm, n, TF, TG, wN, TH, TI, wO, TJ, ae, wP, aA, TK int32
	var TL, TM, TN, TO, TP, wQ, bN, TQ, wR, TR, TS, TT, TU, wS, kO, wT int32
	var wU, TV, TW, wV, wW, wX, TX, TY, TZ, T1, T2, wY, wZ, w0, w1, cr int32
	var bO, w2, kP, T3, T4, T5, af, T6, kQ, bl, w3, T7, T8, T9, Ua, cs int32
	var gn, w4, w5, Ub, Uc, Ud, w6, w7, kR, w8, Ue, Uf, Ug, w9, xa, gp int32
	var xb, xc, Uh, Ui, Uj, xd, Uk, Ul, dY, gq, gr, xe, Um, Un, Uo, xf int32
	var xg, Up, Uq, Ur, xh, xi, gs, xj, Us, Ut, Uu, xk, ct, xl, Uv, Uw int32
	var aT, xm, bP, Ux, Uy, Uz, UA, UB, xn, bQ, UC, gt, UD, UE, cu, xo int32
	var kS, UF, UG, UH, aU, UI, kT, gu, UJ, UK, xp, xq, gv, kU, UL, kV int32
	var xr, UM, xs, UN, xt, xu, xv, xw, gw, kW, UO, kX, xx, UP, xy, UQ int32
	var xz, xA, xB, UR, kY, aB, US, aV, kZ, k0, UT, xC, gx, k1, xD, k2 int32
	var xE, dZ, k3, xF, UU, UV, UW, UX, xG, UY, UZ, xH, xI, gy, xJ, xK int32
	var xL, xM, xN, U0, U1, k4, d0, k5, k6, U2, U3, U4, k7, xO, xP, U5 int32
	var xQ, k8, U6, U7, k9, U8, xR, U9, gz, Va, la, Vb, xS, xT, xU, xV int32
	var Vc, xW, xX, Vd, xY, bm, bn, bo, H, bR, bp, bq, br, bs, gA, Ve int32
	var xZ, Vf, cv, Vg, al, Vh, Vi, x0, Vj, Vk, Vl, Vm, x1, x2, Vn, x3 int32
	var Vo, Vp, Vq, Vr, Vs, Vt, bS, bT, bU, cw, bt, bV, bW, bX, cx, Vu int32
	var Vv, Vw, Vx, Vy, Vz, VA, lb, lc, ld, le, lf, d1, am, x4, x5, x6 int32
	var VB, VC, VD, bY, x7, VE, VF, VG, VH, VI, x8, VJ, VK, VL, VM, gB int32
	var VN, VO, x9, VP, lg, ya, cy, cz, VQ, VR, yb, VS, ag, VT, VU, yc int32
	var VV, VW, VX, VY, VZ, yd, ye, V0, yf, V1, lh, V2, V3, V4, V5, V6 int32
	var V7, V8, V9, Wa, li, gC, lj, cA, gD, Wb, Wc, Wd, We, cB, yg, yh int32
	var gE, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, gF, Wf, Wg, Wh, Wi int64
	var yi, Wj, Wk, Wl, Wm, Wn, Wo, Wp, Wq, Wr, Ws, Wt, Wu, Wv, Ww, Wx int64
	var Wy, Wz, WA, WB, yj, WC, WD, WE, WF, WG, WH, WI, WJ, lu, WK, WL int64
	var WM, WN, WO, WP, WQ, lv, WR, WS, lw, lx, ly, yk, yl, lz, lA, lB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yD, yJ, yN, yQ, zb, zd, zn, zu, zw, zD, zF, zM, zO, z7, CE, C0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = DZ, D4, D6, Ek, En, EA, ED, EQ, ET, E6, E9, Fm, Fr, FE, FH, FJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = FW, F3, F5, F8, GQ, Hh, Hq, Jr, Jt, JM, K4, K6, K8, Om, ON, PC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ro, Rq, Rx, RK, Ss, SX, S3, S5, UE, Vb, Vu, VF, VN, V4, V9
	d2 = 0
	ym = m.G0
	q = ym - 160
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = d2
	m.StepsLeft = b - 1
	Fn4267(m, d2)
	a = m.M
	b = m.StepsLeft
	yn = m.ExcPending
	if yn != 0 {
		goto a
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(lC-3) <= 4294967293 {
		goto cg
	}
	gG = l0 + 48
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if yp == 6 {
		goto ch
	}
	lE = 1
	m.StepsLeft = b - 1
	lF = Fn9632(m, gG, lE)
	a = m.M
	b = m.StepsLeft
	yr = m.ExcPending
	if yr != 0 {
		goto a
	}
	if lF != 0 {
		E = lF
		goto ar
	}
	gH = 9
	gI = lE
	gJ = gG
	gK = 4
as:
	m.StepsLeft = b - 1
	Fn9615(m, gH, gI, 0, gK, gJ)
	a = m.M
	b = m.StepsLeft
	yu = m.ExcPending
	if yu != 0 {
		goto a
	}
	cB = q
k:
	m.G0 = cB + 160
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
J:
	ad = l0 + 16
	lK = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	Fn4267(m, lK-40)
	a = m.M
	b = m.StepsLeft
	yv = m.ExcPending
	if yv != 0 {
		goto a
	}
	yw = *(*int32)(unsafe.Add(a, uint32(lK-32)))
	if yw != 0 {
		goto ci
	}
	if O == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	x9 = Fn21883(m, 672)
	a = m.M
	b = m.StepsLeft
	VP = m.ExcPending
	if VP != 0 {
		goto a
	}
	if x9 == 0 {
		goto ck
	}
	lg = E + 16
	ya = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cy = q + 156
	m.StepsLeft = b - 1
	cz = Fn22230(m, x9, cy)
	a = m.M
	b = m.StepsLeft
	VQ = m.ExcPending
	if VQ != 0 {
		goto a
	}
	VR = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 0 < VR {
		goto l
	}
	yb = 1
	if base.B2i32(lg == 0)|base.B2i32(uint32(ya) < 80) != 0 {
		lh = yb
		goto at
	}
	VS = *(*int32)(unsafe.Add(a, uint32(lg)+8))
	if uint32(ya) < uint32(VS) {
		lh = yb
		goto at
	}
	m.StepsLeft = b - 1
	ag = Fn21883(m, 104)
	a = m.M
	b = m.StepsLeft
	VT = m.ExcPending
	if VT != 0 {
		goto a
	}
	if ag != 0 {
		goto cl
	}
	yf = 0
	*(*int32)(unsafe.Add(a, uint32(cz)+592)) = yf
	V1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if yf < V1 {
		goto l
	}
cm:
	lh = 7
at:
	*(*int32)(unsafe.Add(a, uint32(cy))) = lh
l:
	V2 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if V2 <= 0 {
		li = cz
		gC = q
		lj = O
		cA = E
		gD = ad
		goto K
	}
	V3 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	V4 = Fn10159(m, V3, 8512521, 0)
	a = m.M
	b = m.StepsLeft
	V5 = m.ExcPending
	if V5 != 0 {
		goto a
	}
	V6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	V7 = *(*int32)(unsafe.Add(a, uint32(V6)+4))
	m.StepsLeft = b - 1
	m.T0[V7].(func(*base.Module, int32))(m, cz)
	a = m.M
	b = m.StepsLeft
	V8 = m.ExcPending
	if V8 != 0 {
		goto a
	}
	cB = q
	goto k
cn:
	O = base.B2i32(lJ != 0)
	goto J
au:
	O = 0
	goto J
cg:
	lD = 1
	m.StepsLeft = b - 1
	Fn9614(m, lD, 2)
	a = m.M
	b = m.StepsLeft
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	gH = lD
	gI = d2
	gJ = d2
	gK = 0
	goto as
ar:
	lG = 1
	if lC == lG {
		goto au
	}
	ys = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch ys - 2 {
	case 0:
		goto au
	case 1:
		O = lG
		goto J
	default:
	}
	lH = 2
	lI = l0 - -64
	m.StepsLeft = b - 1
	lJ = Fn9636(m, lI, lH)
	a = m.M
	b = m.StepsLeft
	yt = m.ExcPending
	if yt != 0 {
		goto a
	}
	if lJ != 2 {
		goto cn
	}
	gH = 9
	gI = lH
	gJ = lI
	gK = 2
	goto as
ch:
	yq = *(*int32)(unsafe.Add(a, uint32(gG)))
	E = yq
	goto ar
ci:
	lL = 0
	m.StepsLeft = b - 1
	Fn12112(m, lL, 8779091, lL)
	a = m.M
	b = m.StepsLeft
	yx = m.ExcPending
	if yx != 0 {
		goto a
	}
	cB = q
	goto k
K:
	m.StepsLeft = b - 1
	Fn4609(m, gD, li, 0)
	a = m.M
	b = m.StepsLeft
	Wb = m.ExcPending
	if Wb != 0 {
		goto a
	}
	if lj == 0 {
		cB = gC
		goto k
	}
	Wc = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+4)))
	if Wc&64 == 0 {
		goto co
	}
cp:
	We = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(We-8))) = cA
	cB = gC
	goto k
cq:
	m.StepsLeft = b - 1
	V9 = Fn23022(m, am+92)
	a = m.M
	b = m.StepsLeft
	Wa = m.ExcPending
	if Wa != 0 {
		goto a
	}
	li = d1
	gC = am
	lj = x4
	cA = x5
	gD = x6
	goto K
cj:
	yy = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+96)) = uint16(yy)
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = 25677816
	base.MemoryFill(m, q+20, int32(0), int32(72))
	yz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.StepsLeft = b - 1
	yA = Fn4390(m, q+92, E+16, yz, q+156)
	a = m.M
	b = m.StepsLeft
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
	if yA == -1 {
		goto cr
	}
	m.StepsLeft = b - 1
	ah = Fn21883(m, 672)
	a = m.M
	b = m.StepsLeft
	yF = m.ExcPending
	if yF != 0 {
		goto a
	}
	if ah != 0 {
		goto cs
	}
	d1 = ah
	am = q
	x4 = O
	x5 = E
	x6 = ad
ct:
	VB = *(*int32)(unsafe.Add(a, uint32(am)+156))
	*(*int32)(unsafe.Add(a, _consts[2])) = VB
	VC = *(*int32)(unsafe.Add(a, uint32(am)+156))
	if VC <= 0 {
		goto cq
	}
	m.StepsLeft = b - 1
	Fn4278(m, am+12, am+20)
	a = m.M
	b = m.StepsLeft
	VD = m.ExcPending
	if VD != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bY != 0 {
		goto cu
	}
	x7 = 9104388
cv:
	*(*int32)(unsafe.Add(a, uint32(am))) = x7
	VE = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	VF = Fn10180(m, VE, 0, 9009479, am)
	a = m.M
	b = m.StepsLeft
	VG = m.ExcPending
	if VG != 0 {
		goto a
	}
	if bY == 0 {
		goto L
	}
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+4)))
	if VH&64 != 0 {
		goto L
	}
	VI = *(*int32)(unsafe.Add(a, uint32(bY)))
	x8 = VI - 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = x8
	if x8 != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn9527(m, bY)
	a = m.M
	b = m.StepsLeft
	VJ = m.ExcPending
	if VJ != 0 {
		goto a
	}
L:
	if d1 == 0 {
		gB = am
		goto av
	}
	VK = *(*int32)(unsafe.Add(a, uint32(d1)))
	VL = *(*int32)(unsafe.Add(a, uint32(VK)+4))
	m.StepsLeft = b - 1
	m.T0[VL].(func(*base.Module, int32))(m, d1)
	a = m.M
	b = m.StepsLeft
	VM = m.ExcPending
	if VM != 0 {
		goto a
	}
	gB = am
av:
	m.StepsLeft = b - 1
	VN = Fn23022(m, gB+92)
	a = m.M
	b = m.StepsLeft
	VO = m.ExcPending
	if VO != 0 {
		goto a
	}
	cB = gB
	goto k
cr:
	yC = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	yD = Fn10159(m, yC, 8663169, 0)
	a = m.M
	b = m.StepsLeft
	yE = m.ExcPending
	if yE != 0 {
		goto a
	}
	gB = q
	goto av
cs:
	lM = q + 92
	gL = q + 20
	F = q + 156
	m.StepsLeft = b - 1
	ba = Fn22230(m, ah, F)
	a = m.M
	b = m.StepsLeft
	yG = m.ExcPending
	if yG != 0 {
		goto a
	}
	yH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < yH {
		lb = ah
		lc = q
		ld = O
		le = E
		lf = ad
		goto aw
	}
	yI = m.G0
	f = yI - 128
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = lM
	*(*int32)(unsafe.Add(a, uint32(f))) = 25436584
	m.StepsLeft = b - 1
	yJ = Fn23016(m, f+20, lM)
	a = m.M
	b = m.StepsLeft
	yK = m.ExcPending
	if yK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = gL
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	gE = 0
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = gE
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gM
	*(*int64)(unsafe.Add(a, uint32(f)+96)) = gE
	*(*uint16)(unsafe.Add(a, uint32(f)+108)) = uint16(gM)
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = f + 88
	*(*int64)(unsafe.Add(a, uint32(f)+112)) = gE
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = gM
	*(*int64)(unsafe.Add(a, uint32(f)+120)) = gE
	if gL != 0 {
		goto cw
	}
cx:
	yL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < yL {
		goto M
	}
	m.StepsLeft = b - 1
	gN = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	yM = m.ExcPending
	if yM != 0 {
		goto a
	}
	if gN != 0 {
		goto cy
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = gN
	m.StepsLeft = b - 1
	gO = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	yP = m.ExcPending
	if yP != 0 {
		goto a
	}
	if gO != 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = gO
	m.StepsLeft = b - 1
	g = Fn21883(m, 2272)
	a = m.M
	b = m.StepsLeft
	yS = m.ExcPending
	if yS != 0 {
		goto a
	}
	if g != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = g
	m.StepsLeft = b - 1
	a2 = Fn21883(m, 36)
	a = m.M
	b = m.StepsLeft
	z1 = m.ExcPending
	if z1 != 0 {
		goto a
	}
	if a2 != 0 {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(f+112))) = a2
	z3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < z3 {
		goto M
	}
	if a2 == 0 {
		goto N
	}
	z4 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if z4 == 0 {
		goto N
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(f)+116))
	if z5 == 0 {
		goto N
	}
	z6 = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if z6 != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(F))) = 7
M:
	an = 0
	gS = *(*int32)(unsafe.Add(a, uint32(F)))
	z7 = base.B2i32(an < gS)
	if an < gS {
		bS = ah
		bT = q
		bU = f
		cw = F
		bt = an
		bV = O
		bW = E
		bX = ad
		cx = ba
		goto m
	}
	if an < gS {
		bm = ah
		bn = q
		bo = f
		H = F
		bR = an
		bp = O
		bq = E
		br = ad
		bs = ba
		gA = 0
		goto O
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+84))
	z8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+8))
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)))
	if 0 < Aa {
		s = ah
		t = q
		o = f
		l = F
		u = an
		v = O
		w = E
		x = ad
		y = ba
		goto n
	}
	lX = c + 32
	m.StepsLeft = b - 1
	Fn22290(m, c, lX)
	a = m.M
	b = m.StepsLeft
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ad = *(*int32)(unsafe.Add(a, uint32(Ac)+8))
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)))
	if 0 < Ae {
		s = ah
		t = q
		o = f
		l = F
		u = an
		v = O
		w = E
		x = ad
		y = ba
		goto n
	}
	lY = c + 108
	lZ = 1
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l2 = lZ << 3 & 524280
	l3 = l2 + 25437024
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[3]))))
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if base.B2i32(gT|base.B2i32(126 < uint32(gU)) == 0)&base.B2i32(l4 == gU) != 0 {
		aH = l3
		goto f
	}
	d4 = gU
	d5 = base.B2i32(gT == 0)
	bv = l4
	d6 = gT
	bb = l3
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = d4 & 255
	switch gV - 254 {
	case 0:
		goto cI
	case 1:
		aH = bb
		goto f
	default:
	}
	if (base.B2i32(gV != 253)|d5)&1 == 0 {
		goto cJ
	}
	l5 = base.B2i32(bv == -1)
	if l5&base.B2i32(gV == 252) != 0 {
		aH = bb
		goto f
	}
	if l5|base.B2i32(base.B2i32(base.I32_extend8_s(d4) < -16)&d5 == 0) != 0 {
		cC = bv
		bZ = d6
		goto P
	}
	m.StepsLeft = b - 1
	Af = Fn22921(m, c-18728+d4*152, bv)
	a = m.M
	b = m.StepsLeft
	Ag = m.ExcPending
	if Ag != 0 {
		goto a
	}
	if Af != 0 {
		aH = bb
		goto f
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	cC = Ah
	bZ = Ai
P:
	l6 = bb + 8
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bb+12))))
	if base.B2i32(126 < uint32(gW))|(base.B2i32(gW != cC)|bZ) != 0 {
		d4 = gW
		d5 = base.B2i32(bZ == 0)
		bv = cC
		d6 = bZ
		bb = l6
		goto cH
	}
	aH = l6
f:
	Aj = *(*int32)(unsafe.Add(a, uint32(aH)))
	I = 0
	Ak = m.G0
	e = Ak - 208
	m.G0 = e
	switch Aj {
	case 0:
		goto cK
	case 1:
		goto cL
	case 2:
		goto cM
	case 3:
		goto cN
	case 4:
		goto cO
	case 5:
		G = I
		goto c
	case 6:
		goto cP
	case 7, 12:
		goto b
	case 8:
		goto cQ
	case 9:
		goto cR
	case 10:
		goto cS
	case 11:
		goto cT
	case 13:
		goto cU
	case 14:
		goto cV
	case 15:
		goto cW
	case 16:
		goto cX
	case 17:
		goto cY
	case 18:
		goto cZ
	case 19:
		goto c0
	case 20:
		goto c1
	case 21:
		goto c2
	case 22:
		goto c3
	case 23:
		goto c4
	case 24:
		goto c5
	case 25:
		goto c6
	case 26:
		goto c7
	case 27:
		goto c8
	case 28:
		goto c9
	case 29:
		goto da
	case 30:
		goto db
	case 31:
		goto dc
	default:
	}
	qd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+8))
	Hs = *(*int32)(unsafe.Add(a, uint32(qe)))
	if 0 < Hs {
		G = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(qe))) = 66048
	eJ = *(*int32)(unsafe.Add(a, uint32(qd)+12))
	if eJ == 0 {
		G = I
		goto c
	}
	qf = 0
	*(*uint16)(unsafe.Add(a, uint32(eJ)+40)) = uint16(qf)
	*(*uint16)(unsafe.Add(a, uint32(eJ)+8)) = uint16(qf)
	WN = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eJ))) = WN
	G = I
c:
	m.G0 = e + 208
	if G == 0 {
		goto dd
	}
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+6)))
	if qi != 0 {
		goto de
	}
df:
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+7)))
	if Hz != 0 {
		goto dg
	}
dh:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+5)))
	if qo != 255 {
		goto di
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+308))
	qp = 1
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = eM - qp
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(lY+eM<<(uint(qp)%32)))))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < eM {
		cV = eN
		eP = qq
		goto ax
	}
	qr = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	HC = *(*int32)(unsafe.Add(a, uint32(qr)))
	if 0 < HC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(qr))) = 66048
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	if eO == 0 {
		goto ay
	}
	qs = 0
	*(*uint16)(unsafe.Add(a, uint32(eO)+40)) = uint16(qs)
	*(*uint16)(unsafe.Add(a, uint32(eO)+8)) = uint16(qs)
	WP = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eO))) = WP
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = eM
	cV = eN
	eP = qq
ax:
	hK = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 0 < hL {
		eQ = cV
		hM = hL
		hN = hK
		goto az
	}
	if eP&65535 != 0 {
		lZ = eP
		goto cG
	}
	eQ = cV
	hM = hL
	hN = hK
az:
	if 0 < hM {
		s = ah
		t = q
		o = f
		l = F
		u = an
		v = O
		w = E
		x = ad
		y = ba
		goto n
	}
	HD = *(*int32)(unsafe.Add(a, uint32(eQ)+88))
	if HD != 0 {
		s = ah
		t = q
		o = f
		l = F
		u = an
		v = O
		w = E
		x = ad
		y = ba
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = 66051
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	if eR == 0 {
		s = ah
		t = q
		o = f
		l = F
		u = an
		v = O
		w = E
		x = ad
		y = ba
		goto n
	}
	qt = 0
	*(*uint16)(unsafe.Add(a, uint32(eR)+40)) = uint16(qt)
	*(*uint16)(unsafe.Add(a, uint32(eR)+8)) = uint16(qt)
	WQ = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eR))) = WQ
	s = ah
	t = q
	o = f
	l = F
	u = an
	v = O
	w = E
	x = ad
	y = ba
n:
	qu = 0
	HE = *(*int32)(unsafe.Add(a, uint32(l)))
	if qu < HE {
		bm = s
		bn = t
		bo = o
		H = l
		bR = u
		bp = v
		bq = w
		br = x
		bs = y
		gA = qu
		goto O
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)+112))
	HF = m.G0
	z = HF - 160
	m.G0 = z
	m.StepsLeft = b - 1
	bc = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	HG = m.ExcPending
	if HG != 0 {
		goto a
	}
	if bc != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	HL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(HL))) = 7
o:
	m.G0 = z + 160
	m.StepsLeft = b - 1
	d = Fn21883(m, 28)
	a = m.M
	b = m.StepsLeft
	Jv = m.ExcPending
	if Jv != 0 {
		goto a
	}
	if d == 0 {
		goto dk
	}
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o + 88
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	Jw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < Jw {
		goto Q
	}
	m.StepsLeft = b - 1
	ro = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	Jx = m.ExcPending
	if Jx != 0 {
		goto a
	}
	if ro != 0 {
		goto dl
	}
	rp = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = rp
	JA = *(*int32)(unsafe.Add(a, uint32(l)))
	if rp < JA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
Q:
	*(*int32)(unsafe.Add(a, uint32(o)+120)) = d
	rq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	JB = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 0 < JB {
		aL = s
		aM = t
		B = o
		C = l
		aN = u
		aO = v
		aP = w
		aQ = x
		aR = y
		goto d
	}
	JC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(JC)))
	if rr == 0 {
		aL = s
		aM = t
		B = o
		C = l
		aN = u
		aO = v
		aP = w
		aQ = x
		aR = y
		goto d
	}
	m.StepsLeft = b - 1
	JD = Fn22277(m, rr, rq, 0)
	a = m.M
	b = m.StepsLeft
	JE = m.ExcPending
	if JE != 0 {
		goto a
	}
	JF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(JF))) = JD
	JG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	JH = *(*int32)(unsafe.Add(a, uint32(JG)))
	if 0 < JH {
		aL = s
		aM = t
		B = o
		C = l
		aN = u
		aO = v
		aP = w
		aQ = x
		aR = y
		goto d
	}
	JI = *(*int32)(unsafe.Add(a, uint32(d)))
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)+112))
	JK = int32(*(*int8)(unsafe.Add(a, uint32(JJ)+32)))
	if JK != 0 {
		goto dm
	}
dn:
	m.StepsLeft = b - 1
	ru = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	JV = m.ExcPending
	if JV != 0 {
		goto a
	}
	if ru == 0 {
		goto do
	}
	m.StepsLeft = b - 1
	bd = Fn22273(m, ru, 8)
	a = m.M
	b = m.StepsLeft
	JX = m.ExcPending
	if JX != 0 {
		goto a
	}
	JY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rv = *(*int32)(unsafe.Add(a, uint32(JY)))
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = rv
	*(*int32)(unsafe.Add(a, uint32(rv)+4)) = bd
	m.StepsLeft = b - 1
	rw = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	JZ = m.ExcPending
	if JZ != 0 {
		goto a
	}
	if rw == 0 {
		goto dp
	}
	m.StepsLeft = b - 1
	ig = Fn22273(m, rw, 6)
	a = m.M
	b = m.StepsLeft
	J0 = m.ExcPending
	if J0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ig)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = ig
	J1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(J1))) = bd
	m.StepsLeft = b - 1
	Fn22278(m, bd)
	a = m.M
	b = m.StepsLeft
	J2 = m.ExcPending
	if J2 != 0 {
		goto a
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(J3)))
	if aJ != 0 {
		goto dq
	}
dr:
	Kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Kh = *(*int32)(unsafe.Add(a, uint32(Kg)))
	m.StepsLeft = b - 1
	Fn22303(m, d, Kh)
	a = m.M
	b = m.StepsLeft
	Ki = m.ExcPending
	if Ki != 0 {
		goto a
	}
	Kj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)))
	m.StepsLeft = b - 1
	Fn22304(m, d, Kk)
	a = m.M
	b = m.StepsLeft
	Kl = m.ExcPending
	if Kl != 0 {
		goto a
	}
	Km = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)))
	m.StepsLeft = b - 1
	Fn22305(m, d, Kn)
	a = m.M
	b = m.StepsLeft
	Ko = m.ExcPending
	if Ko != 0 {
		goto a
	}
	ry = *(*int32)(unsafe.Add(a, uint32(d)))
	Kp = int32(*(*uint8)(unsafe.Add(a, uint32(ry)+108)))
	if Kp != 0 {
		goto ds
	}
	rF = ry
dt:
	Lb = *(*int32)(unsafe.Add(a, uint32(rF)+112))
	Lc = int32(*(*int8)(unsafe.Add(a, uint32(Lb)+32)))
	if Lc != 0 {
		goto du
	}
dv:
	Lt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Lu = *(*int32)(unsafe.Add(a, uint32(Lt)))
	if 0 < Lu {
		aq = s
		ar = t
		h = d
		as = o
		at = l
		au = u
		av = v
		aw = w
		ax = x
		ay = y
		goto g
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(d)))
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)+112))
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+24))
	bD = Lx + 3
	m.StepsLeft = b - 1
	J = Fn21883(m, 28)
	a = m.M
	b = m.StepsLeft
	Ly = m.ExcPending
	if Ly != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = 7
	aq = s
	ar = t
	h = d
	as = o
	at = l
	au = u
	av = v
	aw = w
	ax = x
	ay = y
g:
	m.StepsLeft = b - 1
	sg = Fn21883(m, 20)
	a = m.M
	b = m.StepsLeft
	Nn = m.ExcPending
	if Nn != 0 {
		goto a
	}
	if sg == 0 {
		goto dx
	}
	Np = *(*int32)(unsafe.Add(a, uint32(h)))
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)+84))
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+2248))
	Ns = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	sh = Fn23395(m, sg, Nr+1, Ns)
	a = m.M
	b = m.StepsLeft
	Nt = m.ExcPending
	if Nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = sh
	Nu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Nv = *(*int32)(unsafe.Add(a, uint32(Nu)))
	if 0 < Nv {
		goto R
	}
	Nw = *(*int32)(unsafe.Add(a, uint32(h)))
	Nx = *(*int32)(unsafe.Add(a, uint32(Nw)+84))
	Ny = *(*int32)(unsafe.Add(a, uint32(Nx)+2248))
	m.StepsLeft = b - 1
	Fn23398(m, sh, Ny+1)
	a = m.M
	b = m.StepsLeft
	Nz = m.ExcPending
	if Nz != 0 {
		goto a
	}
	si = *(*int32)(unsafe.Add(a, uint32(h)+12))
	NA = *(*int32)(unsafe.Add(a, uint32(si)+4))
	if NA <= 0 {
		goto R
	}
	iz = si
	dt = 0
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = 0
	if dt < iA {
		ch = iA
		goto aA
	}
	NB = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	if NB <= dt {
		ch = iA
		goto aA
	}
	NC = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	ND = *(*int32)(unsafe.Add(a, uint32(NC+dt<<2)))
	ch = ND
aA:
	sj = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	NE = *(*int32)(unsafe.Add(a, uint32(sj)+4))
	if NE <= 0 {
		goto S
	}
	iB = 0
	bF = iB
	e7 = sj
	du = iB
	sk = iB
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = 0
	if bF < iC {
		e8 = iC
		goto aC
	}
	NF = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	if NF <= bF {
		e8 = iC
		goto aC
	}
	NG = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	NH = *(*int32)(unsafe.Add(a, uint32(NG+bF<<2)))
	e8 = NH
aC:
	NI = *(*int32)(unsafe.Add(a, uint32(e8)))
	if NI == 4 {
		goto dz
	}
	sq = bF + 1
	iH = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	sr = *(*int32)(unsafe.Add(a, uint32(iH)+4))
	if sq < sr {
		bF = sq
		e7 = iH
		goto aB
	}
	if sk == 0 {
		goto S
	}
	ss = iH
	iI = du
	st = sr
dA:
	if iI == 0 {
		goto dB
	}
	sv = iI
dC:
	if st <= 0 {
		goto S
	}
	dv = 0
	iJ = ss
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = 0
	if dv < iK {
		fa = iK
		goto aD
	}
	NN = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	if NN <= dv {
		fa = iK
		goto aD
	}
	NO = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	NP = *(*int32)(unsafe.Add(a, uint32(NO+dv<<2)))
	fa = NP
aD:
	NQ = *(*int32)(unsafe.Add(a, uint32(fa)))
	if NQ == 4 {
		goto dE
	}
dF:
	sx = dv + 1
	sy = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	NT = *(*int32)(unsafe.Add(a, uint32(sy)+4))
	if sx < NT {
		dv = sx
		iJ = sy
		goto dD
	}
S:
	sz = dt + 1
	sA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	NU = *(*int32)(unsafe.Add(a, uint32(sA)+4))
	if sz < NU {
		iz = sA
		dt = sz
		goto dy
	}
R:
	sB = 0
	NV = m.G0
	iM = NV - 32
	m.G0 = iM
	sC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	NW = *(*int32)(unsafe.Add(a, uint32(sC)))
	if NW <= sB {
		goto dG
	}
dH:
	sN = 32
	m.G0 = iM + sN
	sO = 0
	Oo = m.G0
	iU = Oo - sN
	m.G0 = iU
	sP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Op = *(*int32)(unsafe.Add(a, uint32(sP)))
	if Op <= sO {
		goto dI
	}
dJ:
	sV = 32
	m.G0 = iU + sV
	OP = m.G0
	bG = OP - sV
	m.G0 = bG
	sW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	OQ = *(*int32)(unsafe.Add(a, uint32(sW)))
	if OQ <= 0 {
		goto dK
	}
	tj = aq
	tk = ar
	T = h
	tl = as
	tm = bG
	tn = at
	to = au
	tp = av
	tq = aw
	tr = ax
	ts = ay
dL:
	m.G0 = tm + 32
	tt = 0
	PE = *(*int32)(unsafe.Add(a, uint32(T)))
	tu = *(*int32)(unsafe.Add(a, uint32(PE)+124))
	PF = *(*int32)(unsafe.Add(a, uint32(tu)+4))
	if PF == tt {
		goto dM
	}
dN:
	tv = *(*int32)(unsafe.Add(a, uint32(T)+12))
	PM = *(*int32)(unsafe.Add(a, uint32(tv)+4))
	if 0 < PM {
		goto dO
	}
dP:
	aL = tj
	aM = tk
	B = tl
	C = tn
	aN = to
	aO = tp
	aP = tq
	aQ = tr
	aR = ts
d:
	Qt = m.G0
	aS = Qt - 32
	m.G0 = aS
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = 3
	fx = *(*int32)(unsafe.Add(a, uint32(B)+120))
	bI = aS + 24
	Qu = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	tJ = *(*int32)(unsafe.Add(a, uint32(Qu)+4))
	Qv = *(*int32)(unsafe.Add(a, uint32(fx)))
	Qw = *(*int32)(unsafe.Add(a, uint32(Qv)+112))
	m.StepsLeft = b - 1
	tK = Fn22293(m, Qw)
	a = m.M
	b = m.StepsLeft
	tL = *(*int32)(unsafe.Add(a, uint32(bI)))
	tM = tK - 1
	if tL < tM {
		goto dQ
	}
dR:
	jz = 0
dS:
	if jz != 0 {
		goto aF
	}
dT:
	Q0 = *(*int32)(unsafe.Add(a, uint32(B)+120))
	m.StepsLeft = b - 1
	Q1 = Fn22311(m, Q0)
	a = m.M
	b = m.StepsLeft
	Q2 = m.ExcPending
	if Q2 != 0 {
		goto a
	}
	if 0 < Q1 {
		goto aG
	}
	if jz != 0 {
		goto aE
	}
	m.G0 = aS + 32
	D = *(*int32)(unsafe.Add(a, uint32(B)+120))
	Q6 = m.G0
	A = Q6 - 96
	m.G0 = A
	Q7 = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+36)) = uint16(Q7)
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = 25677816
	Q8 = *(*int32)(unsafe.Add(a, uint32(D)))
	Q9 = *(*int32)(unsafe.Add(a, uint32(Q8)+112))
	jK = *(*int32)(unsafe.Add(a, uint32(Q9)+24))
	bK = jK + 3
	if 0 < bK {
		goto dU
	}
dV:
	m.StepsLeft = b - 1
	uy = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	Rs = m.ExcPending
	if Rs != 0 {
		goto a
	}
	if uy == 0 {
		goto dW
	}
	dN = jK + 5
	m.StepsLeft = b - 1
	jQ = Fn23370(m, uy, 14264, 14265, dN, C)
	a = m.M
	b = m.StepsLeft
	Ru = m.ExcPending
	if Ru != 0 {
		goto a
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(C)))
	if Rv <= 0 {
		goto dX
	}
	Sp = *(*int32)(unsafe.Add(a, uint32(jQ)))
	Sq = *(*int32)(unsafe.Add(a, uint32(Sp)+4))
	m.StepsLeft = b - 1
	m.T0[Sq].(func(*base.Module, int32))(m, jQ)
	a = m.M
	b = m.StepsLeft
	Sr = m.ExcPending
	if Sr != 0 {
		goto a
	}
p:
	m.StepsLeft = b - 1
	Ss = Fn23022(m, A+32)
	a = m.M
	b = m.StepsLeft
	St = m.ExcPending
	if St != 0 {
		goto a
	}
	m.G0 = A + 96
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+112))
	Su = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	m.StepsLeft = b - 1
	Sv = Fn22864(m, Su)
	a = m.M
	b = m.StepsLeft
	Sw = m.ExcPending
	if Sw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = Sv
	vt = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	if vt == 0 {
		kv = aL
		kw = aM
		p = B
		ga = C
		kx = aN
		ky = aO
		kz = aP
		kA = aQ
		kB = aR
		goto aH
	}
	dR = vt
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	Sx = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 0 < Sx {
		kv = aL
		kw = aM
		p = B
		ga = C
		kx = aN
		ky = aO
		kz = aP
		kA = aQ
		kB = aR
		goto aH
	}
	L = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	r = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	Sy = *(*int32)(unsafe.Add(a, uint32(f5)))
	if Sy <= 0 {
		goto dZ
	}
d0:
	vY = *(*int32)(unsafe.Add(a, uint32(dR)+20))
	if vY != 0 {
		dR = vY
		goto dY
	}
	kv = aL
	kw = aM
	p = B
	ga = C
	kx = aN
	ky = aO
	kz = aP
	kA = aQ
	kB = aR
aH:
	gb = 0
	SO = m.G0
	aj = SO + -64
	m.G0 = aj
	SP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	SQ = *(*int32)(unsafe.Add(a, uint32(SP)))
	if SQ <= gb {
		goto d1
	}
	xW = gb
d2:
	m.G0 = aj - -64
	xX = 0
	Vd = *(*int32)(unsafe.Add(a, uint32(ga)))
	if Vd <= xX {
		goto d3
	}
	xY = xX
d4:
	bm = kv
	bn = kw
	bo = p
	H = ga
	bR = kx
	bp = ky
	bq = kz
	br = kA
	bs = kB
	gA = xY
O:
	Ve = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < Ve {
		bS = bm
		bT = bn
		bU = bo
		cw = H
		bt = bR
		bV = bp
		bW = bq
		bX = br
		cx = bs
		goto m
	}
	m.StepsLeft = b - 1
	xZ = Fn21883(m, 672)
	a = m.M
	b = m.StepsLeft
	Vf = m.ExcPending
	if Vf != 0 {
		goto a
	}
	if xZ != 0 {
		goto d5
	}
	Vq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < Vq {
		bS = bm
		bT = bn
		bU = bo
		cw = H
		bt = bR
		bV = bp
		bW = bq
		bX = br
		cx = bs
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 7
	bS = bm
	bT = bn
	bU = bo
	cw = H
	bt = bR
	bV = bp
	bW = bq
	bX = br
	cx = bs
m:
	m.StepsLeft = b - 1
	Vu = Fn22280(m, bU)
	a = m.M
	b = m.StepsLeft
	Vv = m.ExcPending
	if Vv != 0 {
		goto a
	}
	m.G0 = bU + 128
	Vw = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 0 < Vw {
		lb = bS
		lc = bT
		ld = bV
		le = bW
		lf = bX
		goto aw
	}
	m.StepsLeft = b - 1
	Fn22231(m, cx, bt)
	a = m.M
	b = m.StepsLeft
	Vx = m.ExcPending
	if Vx != 0 {
		goto a
	}
	Vy = *(*int32)(unsafe.Add(a, uint32(bt)))
	Vz = *(*int32)(unsafe.Add(a, uint32(Vy)+4))
	m.StepsLeft = b - 1
	m.T0[Vz].(func(*base.Module, int32))(m, bt)
	a = m.M
	b = m.StepsLeft
	VA = m.ExcPending
	if VA != 0 {
		goto a
	}
	lb = bS
	lc = bT
	ld = bV
	le = bW
	lf = bX
aw:
	d1 = lb
	am = lc
	x4 = ld
	x5 = le
	x6 = lf
	goto ct
cw:
	base.MemoryFill(m, gL, int32(0), int32(72))
	goto cx
cy:
	m.StepsLeft = b - 1
	yN = Fn23369(m, gN, F)
	a = m.M
	b = m.StepsLeft
	yO = m.ExcPending
	if yO != 0 {
		goto a
	}
	goto cz
cA:
	m.StepsLeft = b - 1
	yQ = Fn23369(m, gO, F)
	a = m.M
	b = m.StepsLeft
	yR = m.ExcPending
	if yR != 0 {
		goto a
	}
	goto cB
cC:
	yT = m.G0
	k = yT - 256
	m.G0 = k
	yU = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+44)) = uint16(yU)
	gP = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(gP)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = gP
	*(*int32)(unsafe.Add(a, uint32(g))) = 25436640
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 25677816
	aC = g + 728
	lk = 0
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = lk
	*(*uint8)(unsafe.Add(a, uint32(aC)+20)) = uint8(gP)
	*(*int64)(unsafe.Add(a, uint32(aC)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(aC))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(aC)+32)) = lk
	*(*int64)(unsafe.Add(a, uint32(aC)+40)) = lk
	*(*int64)(unsafe.Add(a, uint32(aC)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = g + 780
	aD = g + 880
	ll = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = ll
	yV = 0
	*(*uint8)(unsafe.Add(a, uint32(aD)+20)) = uint8(yV)
	*(*int64)(unsafe.Add(a, uint32(aD)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(aD))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(aD)+32)) = ll
	*(*int64)(unsafe.Add(a, uint32(aD)+40)) = ll
	*(*int64)(unsafe.Add(a, uint32(aD)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = g + 932
	aE = g + 1032
	lm = 0
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = lm
	yW = 0
	*(*uint8)(unsafe.Add(a, uint32(aE)+20)) = uint8(yW)
	*(*int64)(unsafe.Add(a, uint32(aE)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(aE))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(aE)+32)) = lm
	*(*int64)(unsafe.Add(a, uint32(aE)+40)) = lm
	*(*int64)(unsafe.Add(a, uint32(aE)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = g + 1084
	aF = g + 1184
	ln = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = ln
	yX = 0
	*(*uint8)(unsafe.Add(a, uint32(aF)+20)) = uint8(yX)
	*(*int64)(unsafe.Add(a, uint32(aF)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(aF))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(aF)+32)) = ln
	*(*int64)(unsafe.Add(a, uint32(aF)+40)) = ln
	*(*int64)(unsafe.Add(a, uint32(aF)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = g + 1236
	aG = g + 1336
	lo = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = lo
	yY = 0
	*(*uint8)(unsafe.Add(a, uint32(aG)+20)) = uint8(yY)
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(aG))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(aG)+32)) = lo
	*(*int64)(unsafe.Add(a, uint32(aG)+40)) = lo
	*(*int64)(unsafe.Add(a, uint32(aG)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = g + 1388
	aW = g + 1488
	lp = 0
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = lp
	yZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aW)+20)) = uint8(yZ)
	*(*int64)(unsafe.Add(a, uint32(aW)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(aW))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(aW)+32)) = lp
	*(*int64)(unsafe.Add(a, uint32(aW)+40)) = lp
	*(*int64)(unsafe.Add(a, uint32(aW)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = g + 1540
	aX = g + 1640
	lq = 0
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = lq
	y0 = 0
	*(*uint8)(unsafe.Add(a, uint32(aX)+20)) = uint8(y0)
	*(*int64)(unsafe.Add(a, uint32(aX)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(aX))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(aX)+32)) = lq
	*(*int64)(unsafe.Add(a, uint32(aX)+40)) = lq
	*(*int64)(unsafe.Add(a, uint32(aX)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = g + 1692
	aY = g + 1792
	lr = 0
	*(*int64)(unsafe.Add(a, uint32(aY)+24)) = lr
	y1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+20)) = uint8(y1)
	*(*int64)(unsafe.Add(a, uint32(aY)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(aY))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(aY)+32)) = lr
	*(*int64)(unsafe.Add(a, uint32(aY)+40)) = lr
	*(*int64)(unsafe.Add(a, uint32(aY)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = g + 1844
	aZ = g + 1944
	ls = 0
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = ls
	y2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ)+20)) = uint8(y2)
	*(*int64)(unsafe.Add(a, uint32(aZ)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(aZ))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(aZ)+32)) = ls
	*(*int64)(unsafe.Add(a, uint32(aZ)+40)) = ls
	*(*int64)(unsafe.Add(a, uint32(aZ)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = g + 1996
	a0 = g + 2096
	lt = 0
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = lt
	y3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+20)) = uint8(y3)
	*(*int64)(unsafe.Add(a, uint32(a0)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(a0))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(a0)+32)) = lt
	*(*int64)(unsafe.Add(a, uint32(a0)+40)) = lt
	*(*int64)(unsafe.Add(a, uint32(a0)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = g + 2148
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(g)+712)) = bu
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(bu)
	gF = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gF
	*(*int32)(unsafe.Add(a, uint32(g)+715)) = bu
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(g)+2248)) = gF
	*(*int64)(unsafe.Add(a, uint32(g)+720)) = gF
	*(*int64)(unsafe.Add(a, uint32(g)+308)) = gF
	*(*uint16)(unsafe.Add(a, uint32(g)+108)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = bu
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bu
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 1
	y4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y5 = *(*int32)(unsafe.Add(a, uint32(y4)))
	if bu < y5 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = 39
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = 25436656
	y6 = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+44)) = uint16(y6)
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 25677816
	Wf = *(*int64)(unsafe.Add(a, uint32(k)+104))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = Wf
	ai = k + 40
	m.StepsLeft = b - 1
	Fn23061(m, ai, k+32)
	a = m.M
	b = m.StepsLeft
	y7 = m.ExcPending
	if y7 != 0 {
		goto a
	}
	d3 = k + 104
	y8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	lN = Fn22981(m, d3, ai, y8)
	a = m.M
	b = m.StepsLeft
	y9 = m.ExcPending
	if y9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22904(m, aF, lN)
	a = m.M
	b = m.StepsLeft
	za = m.ExcPending
	if za != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zb = Fn22908(m, lN)
	a = m.M
	b = m.StepsLeft
	zc = m.ExcPending
	if zc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zd = Fn23022(m, ai)
	a = m.M
	b = m.StepsLeft
	ze = m.ExcPending
	if ze != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zf = Fn22898(m, aG, 9, 13)
	a = m.M
	b = m.StepsLeft
	zg = m.ExcPending
	if zg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zh = Fn22901(m, zf, 32)
	a = m.M
	b = m.StepsLeft
	zi = m.ExcPending
	if zi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zj = Fn22901(m, zh, 133)
	a = m.M
	b = m.StepsLeft
	zk = m.ExcPending
	if zk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zl = Fn22898(m, zj, 8206, 8207)
	a = m.M
	b = m.StepsLeft
	zm = m.ExcPending
	if zm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zn = Fn22898(m, zl, 8232, 8233)
	a = m.M
	b = m.StepsLeft
	zo = m.ExcPending
	if zo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = 13
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = 25436736
	zp = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+44)) = uint16(zp)
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 25677816
	Wg = *(*int64)(unsafe.Add(a, uint32(k)+104))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = Wg
	m.StepsLeft = b - 1
	Fn23061(m, ai, k+24)
	a = m.M
	b = m.StepsLeft
	zq = m.ExcPending
	if zq != 0 {
		goto a
	}
	zr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	lO = Fn22981(m, d3, ai, zr)
	a = m.M
	b = m.StepsLeft
	zs = m.ExcPending
	if zs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22904(m, aD, lO)
	a = m.M
	b = m.StepsLeft
	zt = m.ExcPending
	if zt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zu = Fn22908(m, lO)
	a = m.M
	b = m.StepsLeft
	zv = m.ExcPending
	if zv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zw = Fn23022(m, ai)
	a = m.M
	b = m.StepsLeft
	zx = m.ExcPending
	if zx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = 8
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = 25436768
	zy = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+44)) = uint16(zy)
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 25677816
	Wh = *(*int64)(unsafe.Add(a, uint32(k)+104))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = Wh
	m.StepsLeft = b - 1
	Fn23061(m, ai, k+16)
	a = m.M
	b = m.StepsLeft
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	zA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	lP = Fn22981(m, d3, ai, zA)
	a = m.M
	b = m.StepsLeft
	zB = m.ExcPending
	if zB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22904(m, aE, lP)
	a = m.M
	b = m.StepsLeft
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zD = Fn22908(m, lP)
	a = m.M
	b = m.StepsLeft
	zE = m.ExcPending
	if zE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zF = Fn23022(m, ai)
	a = m.M
	b = m.StepsLeft
	zG = m.ExcPending
	if zG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+108)) = 5
	*(*int32)(unsafe.Add(a, uint32(k)+104)) = 25436786
	zH = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+44)) = uint16(zH)
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 25677816
	Wi = *(*int64)(unsafe.Add(a, uint32(k)+104))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = Wi
	m.StepsLeft = b - 1
	Fn23061(m, ai, k+8)
	a = m.M
	b = m.StepsLeft
	zI = m.ExcPending
	if zI != 0 {
		goto a
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	lQ = Fn22981(m, d3, ai, zJ)
	a = m.M
	b = m.StepsLeft
	zK = m.ExcPending
	if zK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22904(m, aC, lQ)
	a = m.M
	b = m.StepsLeft
	zL = m.ExcPending
	if zL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zM = Fn22908(m, lQ)
	a = m.M
	b = m.StepsLeft
	zN = m.ExcPending
	if zN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	zO = Fn23022(m, ai)
	a = m.M
	b = m.StepsLeft
	zP = m.ExcPending
	if zP != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	if lS == 1 {
		goto d6
	}
	if 0 < lS {
		goto z
	}
	m.StepsLeft = b - 1
	a1 = Fn21883(m, 88)
	a = m.M
	b = m.StepsLeft
	zQ = m.ExcPending
	if zQ != 0 {
		goto a
	}
	if a1 == 0 {
		goto d7
	}
	zS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	lT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = zS
	*(*int32)(unsafe.Add(a, uint32(a1))) = 25437944
	gQ = a1 + 16
	zT = 65535
	*(*uint16)(unsafe.Add(a, uint32(gQ)+6)) = uint16(zT)
	zU = 34
	*(*uint16)(unsafe.Add(a, uint32(gQ)+4)) = uint16(zU)
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 25677816
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+80)) = gR
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = gR
	m.StepsLeft = b - 1
	lU = Fn22777(m, 14426, 14265, gR, lT)
	a = m.M
	b = m.StepsLeft
	zV = m.ExcPending
	if zV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = lU
	zW = *(*int32)(unsafe.Add(a, uint32(lT)))
	if zW <= 0 {
		goto d8
	}
d9:
	*(*int32)(unsafe.Add(a, uint32(g)+720)) = a1
	zX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	lV = Fn22777(m, 14426, 14265, 0, zX)
	a = m.M
	b = m.StepsLeft
	zY = m.ExcPending
	if zY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+724)) = lV
	zZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)))
	if !(0 < z0) {
		*(*int32)(unsafe.Add(a, uint32(lV)+20)) = 14526
	}
z:
	m.G0 = k + 256
	goto cD
d6:
	*(*int32)(unsafe.Add(a, uint32(lR))) = 66058
	goto z
d7:
	*(*int32)(unsafe.Add(a, uint32(g)+720)) = 0
	zR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(zR))) = 7
	goto z
d8:
	*(*int32)(unsafe.Add(a, uint32(lU)+20)) = 14529
	goto d9
cE:
	*(*int32)(unsafe.Add(a, uint32(a2))) = f
	lW = 0
	*(*uint8)(unsafe.Add(a, uint32(a2)+32)) = uint8(lW)
	z2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+24)) = lW
	yi = 0
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = yi
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = yi
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = z2
	goto cF
cI:
	if d5&1 != 0 {
		cC = bv
		bZ = d6
		goto P
	}
	aH = bb
	goto f
cJ:
	if bv|32 != 112 {
		cC = bv
		bZ = d6
		goto P
	}
	aH = bb
	goto f
b:
	Hu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hv = *(*int32)(unsafe.Add(a, uint32(Hu)+8))
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)))
	G = base.B2i32(Hw <= 0)
	goto c
cU:
	Ht = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+718)) = uint8(Ht)
	goto b
c1:
	GD = m.G0
	ap = GD - 176
	m.G0 = ap
	*(*int64)(unsafe.Add(a, uint32(ap)+168)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(ap)+164)) = 25386908
	GE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GF = *(*int32)(unsafe.Add(a, uint32(GE)+8))
	GG = *(*int32)(unsafe.Add(a, uint32(GF)))
	if 0 < GG {
		goto q
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ap)+168)) = hF
	*(*int32)(unsafe.Add(a, uint32(ap)+160)) = 0
	m.StepsLeft = b - 1
	Q = Fn21883(m, 152)
	a = m.M
	b = m.StepsLeft
	GH = m.ExcPending
	if GH != 0 {
		goto a
	}
	if Q == 0 {
		goto ea
	}
	lu = 0
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = lu
	GJ = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+20)) = uint8(GJ)
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 25677588
	*(*int32)(unsafe.Add(a, uint32(Q))) = 25677448
	*(*int64)(unsafe.Add(a, uint32(Q)+32)) = lu
	*(*int64)(unsafe.Add(a, uint32(Q)+40)) = lu
	*(*int64)(unsafe.Add(a, uint32(Q)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Q + 52
	GK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+16))
	GM = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	Fn22982(m, Q, GL, ap+164, GM, ap+160)
	a = m.M
	b = m.StepsLeft
	GN = m.ExcPending
	if GN != 0 {
		goto a
	}
	pL = *(*int32)(unsafe.Add(a, uint32(ap)+160))
	if 0 < pL {
		goto eb
	}
	m.StepsLeft = b - 1
	cT = Fn22902(m, ap+8, Q)
	a = m.M
	b = m.StepsLeft
	GP = m.ExcPending
	if GP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	GQ = Fn22946(m, cT)
	a = m.M
	b = m.StepsLeft
	GR = m.ExcPending
	if GR != 0 {
		goto a
	}
	GS = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	if GS != 1 {
		hG = 0
		goto aI
	}
	pP = *(*int32)(unsafe.Add(a, uint32(cT)+44))
	if pP == 0 {
		hG = 1
		goto aI
	}
	GT = *(*int32)(unsafe.Add(a, uint32(pP)+4))
	hG = base.B2i32(GT == 0)
aI:
	if hG != 0 {
		goto ec
	}
	GV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+8))
	pT = *(*int32)(unsafe.Add(a, uint32(GW)))
	pU = 0
	pV = base.B2i32(pT <= pU)
	if pU < pT {
		eH = pV
		goto T
	}
	pW = *(*int32)(unsafe.Add(a, uint32(ap)+168))
	GX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if pW <= GX {
		eH = pV
		goto T
	}
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	GY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(GY)+16))
	GZ = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	pY = int32(*(*int16)(unsafe.Add(a, uint32(hH)+4)))
	if pY < 0 {
		goto ee
	}
	pZ = pY >> 5
ef:
	if pZ <= pX {
		goto r
	}
	m.StepsLeft = b - 1
	b5 = Fn23039(m, hH, pX)
	a = m.M
	b = m.StepsLeft
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b5&-2048 == 55296 {
		goto eg
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(hI)+16))
	G3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	G4 = Fn23042(m, G2, G3, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G4
	switch b5 - 10 {
	case 0:
		goto eh
	case 1, 2:
		goto ei
	case 3:
		goto U
	default:
	}
	if base.B2i32(b5 == 133)|base.B2i32(b5 == 8232) != 0 {
		goto U
	}
ei:
	G5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G5 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b5
r:
	Hb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hc = *(*int32)(unsafe.Add(a, uint32(Hb)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(Hc)))
	p7 = 0
	p8 = base.B2i32(p6 <= p7)
	if p7 < p6 {
		eH = p8
		goto T
	}
	Hd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Hd < pW {
		goto ed
	}
	eH = p8
T:
	if eH == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	eI = Fn22287(m, c, 0)
	a = m.M
	b = m.StepsLeft
	He = m.ExcPending
	if He != 0 {
		goto a
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Hf = *(*int32)(unsafe.Add(a, uint32(p9)+8))
	Hg = *(*int32)(unsafe.Add(a, uint32(Hf)))
	if Hg <= 0 {
		goto ej
	}
A:
	m.StepsLeft = b - 1
	Hh = Fn22908(m, cT)
	a = m.M
	b = m.StepsLeft
	Hi = m.ExcPending
	if Hi != 0 {
		goto a
	}
V:
	m.StepsLeft = b - 1
	Hj = Fn22908(m, Q)
	a = m.M
	b = m.StepsLeft
	Hk = m.ExcPending
	if Hk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, Hj)
	a = m.M
	b = m.StepsLeft
	Hl = m.ExcPending
	if Hl != 0 {
		goto a
	}
q:
	m.G0 = ap + 176
	goto b
c0:
	pF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+8))
	GC = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 0 < GC {
		G = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pG))) = 66053
	eC = *(*int32)(unsafe.Add(a, uint32(pF)+12))
	if eC == 0 {
		G = I
		goto c
	}
	pH = 0
	*(*uint16)(unsafe.Add(a, uint32(eC)+40)) = uint16(pH)
	*(*uint16)(unsafe.Add(a, uint32(eC)+8)) = uint16(pH)
	WI = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eC))) = WI
	G = I
	goto c
cK:
	Gy = *(*int32)(unsafe.Add(a, uint32(c)+712))
	Gz = *(*int32)(unsafe.Add(a, uint32(c+Gy<<2+312)))
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+8))
	if GA != 0 {
		goto b
	}
	pC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+8))
	GB = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 0 < GB {
		G = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(pD))) = 66057
	eB = *(*int32)(unsafe.Add(a, uint32(pC)+12))
	if eB == 0 {
		G = I
		goto c
	}
	pE = 0
	*(*uint16)(unsafe.Add(a, uint32(eB)+40)) = uint16(pE)
	*(*uint16)(unsafe.Add(a, uint32(eB)+8)) = uint16(pE)
	WH = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eB))) = WH
	G = I
	goto c
cO:
	Gm = *(*int32)(unsafe.Add(a, uint32(c)+712))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+Gm<<2+312)))
	if b4 != 0 {
		goto ek
	}
el:
	pv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+8))
	Go = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 0 < Go {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(pw))) = 66048
	eA = *(*int32)(unsafe.Add(a, uint32(pv)+12))
	if eA == 0 {
		goto b
	}
	px = 0
	*(*uint16)(unsafe.Add(a, uint32(eA)+40)) = uint16(px)
	*(*uint16)(unsafe.Add(a, uint32(eA)+8)) = uint16(px)
	WG = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eA))) = WG
	goto b
c5:
	pp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+8))
	Gb = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 0 < Gb {
		goto b
	}
	pr = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if 99 <= pr {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = pr + 1
	m.StepsLeft = b - 1
	pt = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	Gc = m.ExcPending
	if Gc != 0 {
		goto a
	}
	if pt == 0 {
		goto en
	}
	m.StepsLeft = b - 1
	pu = Fn22273(m, pt, 2)
	a = m.M
	b = m.StepsLeft
	Gg = m.ExcPending
	if Gg != 0 {
		goto a
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+Gh<<2+312))) = pu
	Gi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)+8))
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)))
	if 0 < Gk {
		goto b
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(pu)+88)) = Gl
	goto b
cX:
	Ga = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+716)) = uint8(Ga)
	goto b
cV:
	DJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	DK = *(*int32)(unsafe.Add(a, uint32(DJ)+16))
	of = *(*int32)(unsafe.Add(a, uint32(c)+2252))
	DL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	i = Fn23020(m, e+144, DK, of, DL-of)
	a = m.M
	b = m.StepsLeft
	DM = m.ExcPending
	if DM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 25436806
	U = e + 76
	DN = 8
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(DN)
	*(*int32)(unsafe.Add(a, uint32(U))) = 25677816
	hh = *(*int32)(unsafe.Add(a, uint32(e+72)))
	if hh == 0 {
		goto eo
	}
	DP = int32(*(*uint16)(unsafe.Add(a, uint32(hh+10))))
	if DP != 0 {
		goto ep
	}
	DR = 168
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = hh
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(DR)
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 6
aJ:
	og = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if og&1 != 0 {
		goto eq
	}
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if oh&1 != 0 {
		goto aK
	}
	DT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	oi = base.I32_extend16_s(og)
	if oi < 0 {
		goto er
	}
	hi = oi >> 5
es:
	DU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hj = base.I32_extend16_s(oh)
	if hj < 0 {
		goto et
	}
	oj = hj >> 5
eu:
	if hi != oj {
		goto aK
	}
	DV = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if hj&2 != 0 {
		goto ev
	}
	ok = DV
ew:
	DW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	DX = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if DX&2 != 0 {
		goto ex
	}
	ol = DW
ey:
	m.StepsLeft = b - 1
	DY = Fn26274(m, ol, ok, hi<<1)
	a = m.M
	b = m.StepsLeft
	om = base.B2i32(base.B2i32(DY == 0) != 0)
ez:
	m.StepsLeft = b - 1
	DZ = Fn23022(m, U)
	a = m.M
	b = m.StepsLeft
	D0 = m.ExcPending
	if D0 != 0 {
		goto a
	}
	D1 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = D1
	if om == 0 {
		goto aL
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D3 = 1
	*(*uint8)(unsafe.Add(a, uint32(D2)+108)) = uint8(D3)
	m.StepsLeft = b - 1
	D4 = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	D5 = m.ExcPending
	if D5 != 0 {
		goto a
	}
	goto b
cW:
	DI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+2252)) = DI
	goto b
c7:
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+8))
	DH = *(*int32)(unsafe.Add(a, uint32(od)))
	if 0 < DH {
		G = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(od))) = 66061
	ex = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	if ex == 0 {
		G = I
		goto c
	}
	oe = 0
	*(*uint16)(unsafe.Add(a, uint32(ex)+40)) = uint16(oe)
	*(*uint16)(unsafe.Add(a, uint32(ex)+8)) = uint16(oe)
	WD = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ex))) = WD
	G = I
	goto c
c8:
	DB = *(*int32)(unsafe.Add(a, uint32(c)+712))
	hg = *(*int32)(unsafe.Add(a, uint32(c+DB<<2+312)))
	oa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hg)+92)) = oa
	DC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(DC)+16))
	DD = *(*int32)(unsafe.Add(a, uint32(hg)+88))
	DE = *(*int32)(unsafe.Add(a, uint32(ob)))
	DF = *(*int32)(unsafe.Add(a, uint32(DE)+12))
	m.StepsLeft = b - 1
	m.T0[DF].(func(*base.Module, int32, int32, int32, int32))(m, ob, DD, oa, hg+24)
	a = m.M
	b = m.StepsLeft
	DG = m.ExcPending
	if DG != 0 {
		goto a
	}
	goto b
c6:
	Dv = *(*int32)(unsafe.Add(a, uint32(c)+712))
	n2 = *(*int32)(unsafe.Add(a, uint32(c+Dv<<2+312)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(ao) <= 55295 {
		goto eA
	}
	if uint32(ao) <= 65535 {
		goto eB
	}
	if 1114111 < uint32(ao) {
		ev = 4876
		goto W
	}
	Dy = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ao)>>10)&4194302)+uint32(_consts[4]))))
	Dz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ao)>>4)&126+Dy<<1)+uint32(_consts[5]))))
	ev = ao&31 + Dz<<2
W:
	n4 = 1
	n5 = int32(*(*uint16)(unsafe.Add(a, uint32(ev<<(uint(n4)%32))+uint32(_consts[5]))))
	if 704 <= uint32(n5) {
		goto eC
	}
	n6 = int32(uint32(n5)>>6) - n4
eD:
	WB = int64(*(*int32)(unsafe.Add(a, uint32(n2)+100)))
	yj = base.I64_extend_i32_u(n6) + WB*10
	if 2147483648 <= yj {
		goto eE
	}
	*(*uint32)(unsafe.Add(a, uint32(n2)+100)) = uint32(yj)
	goto b
c4:
	nX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+8))
	Dl = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 0 < Dl {
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if 99 <= nZ {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = nZ + 1
	m.StepsLeft = b - 1
	n1 = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	Dm = m.ExcPending
	if Dm != 0 {
		goto a
	}
	if n1 == 0 {
		goto eG
	}
	m.StepsLeft = b - 1
	hf = Fn22273(m, n1, 5)
	a = m.M
	b = m.StepsLeft
	Dq = m.ExcPending
	if Dq != 0 {
		goto a
	}
	Dr = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+Dr<<2+312))) = hf
	Ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+8))
	Du = *(*int32)(unsafe.Add(a, uint32(Dt)))
	if 0 < Du {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(hf)+100)) = 0
	WA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(hf)+88)) = WA
	goto b
c2:
	nO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+8))
	C7 = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 0 < C7 {
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if 99 <= nQ {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = nQ + 1
	m.StepsLeft = b - 1
	nS = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	C8 = m.ExcPending
	if C8 != 0 {
		goto a
	}
	if nS == 0 {
		goto eI
	}
	m.StepsLeft = b - 1
	cS = Fn22273(m, nS, 4)
	a = m.M
	b = m.StepsLeft
	Dc = m.ExcPending
	if Dc != 0 {
		goto a
	}
	Dd = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+Dd<<2+312))) = cS
	nT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	De = *(*int32)(unsafe.Add(a, uint32(nT)+8))
	Df = *(*int32)(unsafe.Add(a, uint32(De)))
	if 0 < Df {
		goto b
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(c)+2248))
	*(*int32)(unsafe.Add(a, uint32(cS)+100)) = Dg
	nU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cS)+88)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cS)+92)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(nT)+16))
	Dh = *(*int32)(unsafe.Add(a, uint32(nW)))
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+12))
	m.StepsLeft = b - 1
	m.T0[Di].(func(*base.Module, int32, int32, int32, int32))(m, nW, nU, nV, cS+24)
	a = m.M
	b = m.StepsLeft
	Dj = m.ExcPending
	if Dj != 0 {
		goto a
	}
	Dk = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+717)) = uint8(Dk)
	goto b
cL:
	nG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+8))
	CK = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 0 < CK {
		goto b
	}
	nI = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if 99 <= nI {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = nI + 1
	m.StepsLeft = b - 1
	nK = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	CL = m.ExcPending
	if CL != 0 {
		goto a
	}
	if nK == 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	cR = Fn22273(m, nK, 0)
	a = m.M
	b = m.StepsLeft
	CP = m.ExcPending
	if CP != 0 {
		goto a
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+CQ<<2+312))) = cR
	CR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CS = *(*int32)(unsafe.Add(a, uint32(CR)+8))
	CT = *(*int32)(unsafe.Add(a, uint32(CS)))
	if 0 < CT {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = 25436798
	aI = e + 144
	CU = 8
	*(*uint16)(unsafe.Add(a, uint32(aI)+4)) = uint16(CU)
	*(*int32)(unsafe.Add(a, uint32(aI))) = 25677816
	he = *(*int32)(unsafe.Add(a, uint32(e+140)))
	if he == 0 {
		goto eL
	}
	CW = int32(*(*uint16)(unsafe.Add(a, uint32(he+6))))
	if CW != 0 {
		goto eM
	}
	CY = 104
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = he
	*(*uint16)(unsafe.Add(a, uint32(aI)+4)) = uint16(CY)
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = 4
aM:
	m.StepsLeft = b - 1
	Fn22288(m, c, aI, cR, 0)
	a = m.M
	b = m.StepsLeft
	CZ = m.ExcPending
	if CZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	C0 = Fn23022(m, aI)
	a = m.M
	b = m.StepsLeft
	C1 = m.ExcPending
	if C1 != 0 {
		goto a
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(e)+140))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C2
	nL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cR)+88)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cR)+92)) = nM
	C3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(C3)+16))
	C4 = *(*int32)(unsafe.Add(a, uint32(nN)))
	C5 = *(*int32)(unsafe.Add(a, uint32(C4)+12))
	m.StepsLeft = b - 1
	m.T0[C5].(func(*base.Module, int32, int32, int32, int32))(m, nN, nL, nM, cR+24)
	a = m.M
	b = m.StepsLeft
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	goto b
cY:
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+8))
	Cr = *(*int32)(unsafe.Add(a, uint32(nw)))
	if 0 < Cr {
		goto b
	}
	nx = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if 99 <= nx {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = nx + 1
	m.StepsLeft = b - 1
	nz = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	Cs = m.ExcPending
	if Cs != 0 {
		goto a
	}
	if nz == 0 {
		goto eO
	}
	m.StepsLeft = b - 1
	cP = Fn22273(m, nz, 0)
	a = m.M
	b = m.StepsLeft
	Cw = m.ExcPending
	if Cw != 0 {
		goto a
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+Cx<<2+312))) = cP
	Cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+8))
	CA = *(*int32)(unsafe.Add(a, uint32(Cz)))
	if 0 < CA {
		goto b
	}
	bA = e + 144
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	CB = 2
	*(*uint16)(unsafe.Add(a, uint32(bA)+4)) = uint16(CB)
	*(*int32)(unsafe.Add(a, uint32(bA))) = 25677816
	if uint32(cQ) <= 65535 {
		goto eP
	}
	if 1114111 < uint32(cQ) {
		goto eQ
	}
	CC = int32(uint32(cQ)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(bA)+6)) = uint16(CC)
	nA = cQ&1023 | -9216
	nB = 8
	nC = 66
eR:
	*(*uint16)(unsafe.Add(a, uint32(bA+nB))) = uint16(nA)
	*(*uint16)(unsafe.Add(a, uint32(bA)+4)) = uint16(nC)
eQ:
	m.StepsLeft = b - 1
	Fn22288(m, c, bA, cP, 0)
	a = m.M
	b = m.StepsLeft
	CD = m.ExcPending
	if CD != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	CE = Fn23022(m, bA)
	a = m.M
	b = m.StepsLeft
	CF = m.ExcPending
	if CF != 0 {
		goto a
	}
	nD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(cP)+88)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cP)+92)) = nE
	CG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(CG)+16))
	CH = *(*int32)(unsafe.Add(a, uint32(nF)))
	CI = *(*int32)(unsafe.Add(a, uint32(CH)+12))
	m.StepsLeft = b - 1
	m.T0[CI].(func(*base.Module, int32, int32, int32, int32))(m, nF, nD, nE, cP+24)
	a = m.M
	b = m.StepsLeft
	CJ = m.ExcPending
	if CJ != 0 {
		goto a
	}
	goto b
db:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = ep - 1
	nq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+8))
	Ch = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 0 < Ch {
		goto b
	}
	if 100 <= ep {
		goto eS
	}
	hc = c + 312
	nt = *(*int32)(unsafe.Add(a, uint32(hc+ep<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = ep
	m.StepsLeft = b - 1
	nu = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	Ci = m.ExcPending
	if Ci != 0 {
		goto a
	}
	if nu == 0 {
		goto eT
	}
	m.StepsLeft = b - 1
	hd = Fn22273(m, nu, 10)
	a = m.M
	b = m.StepsLeft
	Cm = m.ExcPending
	if Cm != 0 {
		goto a
	}
	Cn = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(hc+Cn<<2))) = hd
	Co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)+8))
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)))
	if 0 < Cq {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(nt)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(hd)+8)) = nt
	goto b
da:
	en = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = en - 1
	nl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+8))
	B7 = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 0 < B7 {
		goto b
	}
	if 100 <= en {
		goto eU
	}
	ha = c + 312
	no = *(*int32)(unsafe.Add(a, uint32(ha+en<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = en
	m.StepsLeft = b - 1
	np = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	B8 = m.ExcPending
	if B8 != 0 {
		goto a
	}
	if np == 0 {
		goto eV
	}
	m.StepsLeft = b - 1
	hb = Fn22273(m, np, 12)
	a = m.M
	b = m.StepsLeft
	Cc = m.ExcPending
	if Cc != 0 {
		goto a
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(ha+Cd<<2))) = hb
	Ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+8))
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)))
	if 0 < Cg {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(no)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(hb)+8)) = no
	goto b
c9:
	el = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = el - 1
	ng = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+8))
	BX = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 0 < BX {
		goto b
	}
	if 100 <= el {
		goto eW
	}
	g8 = c + 312
	nj = *(*int32)(unsafe.Add(a, uint32(g8+el<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = el
	m.StepsLeft = b - 1
	nk = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	BY = m.ExcPending
	if BY != 0 {
		goto a
	}
	if nk == 0 {
		goto eX
	}
	m.StepsLeft = b - 1
	g9 = Fn22273(m, nk, 11)
	a = m.M
	b = m.StepsLeft
	B2 = m.ExcPending
	if B2 != 0 {
		goto a
	}
	B3 = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(g8+B3<<2))) = g9
	B4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)+8))
	B6 = *(*int32)(unsafe.Add(a, uint32(B5)))
	if 0 < B6 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(nj)+4)) = g9
	*(*int32)(unsafe.Add(a, uint32(g9)+8)) = nj
	goto b
dc:
	nd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+8))
	BW = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 0 < BW {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ne))) = 66051
	ek = *(*int32)(unsafe.Add(a, uint32(nd)+12))
	if ek == 0 {
		goto b
	}
	nf = 0
	*(*uint16)(unsafe.Add(a, uint32(ek)+40)) = uint16(nf)
	*(*uint16)(unsafe.Add(a, uint32(ek)+8)) = uint16(nf)
	Ws = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ek))) = Ws
	goto b
cZ:
	na = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+8))
	BV = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 0 < BV {
		G = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(nb))) = 66051
	ej = *(*int32)(unsafe.Add(a, uint32(na)+12))
	if ej == 0 {
		G = I
		goto c
	}
	nc = 0
	*(*uint16)(unsafe.Add(a, uint32(ej)+40)) = uint16(nc)
	*(*uint16)(unsafe.Add(a, uint32(ej)+8)) = uint16(nc)
	Wr = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ej))) = Wr
	G = I
	goto c
cN:
	m.StepsLeft = b - 1
	Fn22286(m, c, 1)
	a = m.M
	b = m.StepsLeft
	Bz = m.ExcPending
	if Bz != 0 {
		goto a
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BA = *(*int32)(unsafe.Add(a, uint32(m1)+8))
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	if 0 < BB {
		goto b
	}
	m2 = c + 312
	BC = *(*int32)(unsafe.Add(a, uint32(c)+712))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2+BC<<2)))
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+717)))
	if BD == 0 {
		goto eY
	}
	m.StepsLeft = b - 1
	g5 = Fn22287(m, c, 6)
	a = m.M
	b = m.StepsLeft
	BE = m.ExcPending
	if BE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eh = Fn22287(m, c, 8)
	a = m.M
	b = m.StepsLeft
	BF = m.ExcPending
	if BF != 0 {
		goto a
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(m4)+8))
	BH = *(*int32)(unsafe.Add(a, uint32(BG)))
	if 0 < BH {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = g5
	*(*int32)(unsafe.Add(a, uint32(eh)+8)) = m3
	BI = 1
	*(*uint8)(unsafe.Add(a, uint32(g5)+104)) = uint8(BI)
	BJ = *(*int32)(unsafe.Add(a, uint32(c)+2248))
	*(*int32)(unsafe.Add(a, uint32(g5)+100)) = BJ
	BK = *(*int32)(unsafe.Add(a, uint32(c)+712))
	m5 = 2
	m6 = BK - m5
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = m6
	*(*int32)(unsafe.Add(a, uint32(m2+m6<<(uint(m5)%32)))) = eh
	b3 = eh
	ei = m4
eZ:
	BL = 1
	*(*uint8)(unsafe.Add(a, uint32(b3)+105)) = uint8(BL)
	BM = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+108)))
	if BM == 0 {
		goto aN
	}
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+718)))
	if BN != 0 {
		goto aN
	}
	BO = 1
	*(*uint8)(unsafe.Add(a, uint32(b3)+106)) = uint8(BO)
aN:
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+716)))
	if BP != 0 {
		goto e0
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(ei)+104))
	g6 = BQ
e1:
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if g7 == 0 {
		goto e2
	}
	m.StepsLeft = b - 1
	cO = Fn22287(m, c, 9)
	a = m.M
	b = m.StepsLeft
	BR = m.ExcPending
	if BR != 0 {
		goto a
	}
	BS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+8))
	BU = *(*int32)(unsafe.Add(a, uint32(BT)))
	if 0 < BU {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = g7
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = cO
	m7 = cO
e3:
	*(*int32)(unsafe.Add(a, uint32(g6))) = m7
	m8 = c + 712
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(m8)+3)) = m9
	*(*int32)(unsafe.Add(a, uint32(m8))) = m9
	goto b
cM:
	m.StepsLeft = b - 1
	Fn22286(m, c, 1)
	a = m.M
	b = m.StepsLeft
	Bb = m.ExcPending
	if Bb != 0 {
		goto a
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bc = *(*int32)(unsafe.Add(a, uint32(mT)+8))
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)))
	if 0 < Bd {
		goto b
	}
	Be = *(*int32)(unsafe.Add(a, uint32(c)+712))
	g4 = c + Be<<2
	b2 = *(*int32)(unsafe.Add(a, uint32(g4+312)))
	mU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b2)+92)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(g4+304)))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+88))
	*(*int32)(unsafe.Add(a, uint32(b2)+88)) = mW
	cN = *(*int32)(unsafe.Add(a, uint32(g4+308)))
	mX = *(*int32)(unsafe.Add(a, uint32(mT)+16))
	Bf = *(*int32)(unsafe.Add(a, uint32(mX)))
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+12))
	m.StepsLeft = b - 1
	m.T0[Bg].(func(*base.Module, int32, int32, int32, int32))(m, mX, mW, mU, b2+24)
	a = m.M
	b = m.StepsLeft
	Bh = m.ExcPending
	if Bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+8)) = b2
	mY = *(*int32)(unsafe.Add(a, uint32(c)+720))
	Bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+8))
	Bk = *(*int32)(unsafe.Add(a, uint32(mY)))
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+24))
	m.StepsLeft = b - 1
	m.T0[Bl].(func(*base.Module, int32, int32, int32, int32))(m, mY, cN+24, cN, Bj)
	a = m.M
	b = m.StepsLeft
	Bm = m.ExcPending
	if Bm != 0 {
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bn = *(*int32)(unsafe.Add(a, uint32(mZ)+8))
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)))
	if 0 < Bo {
		goto e4
	}
e5:
	m.StepsLeft = b - 1
	Bv = Fn22274(m, mV)
	a = m.M
	b = m.StepsLeft
	Bw = m.ExcPending
	if Bw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, Bv)
	a = m.M
	b = m.StepsLeft
	Bx = m.ExcPending
	if Bx != 0 {
		goto a
	}
	By = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = By - 3
	goto b
c3:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+712))
	A1 = *(*int32)(unsafe.Add(a, uint32(c+g3<<2+308)))
	A2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(A1)+88)) = A2
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+8))
	A3 = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 0 < A3 {
		goto b
	}
	if 99 <= g3 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = g3 + 1
	m.StepsLeft = b - 1
	mS = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	if mS != 0 {
		goto e7
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+8))
	*(*int32)(unsafe.Add(a, uint32(A9))) = 7
	Ba = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+Ba<<2+312))) = 0
	goto b
cR:
	m.StepsLeft = b - 1
	Fn22286(m, c, 2)
	a = m.M
	b = m.StepsLeft
	A0 = m.ExcPending
	if A0 != 0 {
		goto a
	}
	goto b
cT:
	mK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+8))
	AS = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 0 < AS {
		goto b
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if 99 <= mM {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = mM + 1
	m.StepsLeft = b - 1
	mO = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	AT = m.ExcPending
	if AT != 0 {
		goto a
	}
	if mO != 0 {
		goto e9
	}
	AX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+8))
	*(*int32)(unsafe.Add(a, uint32(AY))) = 7
	AZ = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+AZ<<2+312))) = 0
	goto b
cP:
	eb = c + 312
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+712))
	mt = eb + g0<<2
	mu = *(*int32)(unsafe.Add(a, uint32(mt-4)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+20))
	if mv != 0 {
		goto fa
	}
	g2 = g0
fb:
	mB = 0
	mC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+8))
	AG = *(*int32)(unsafe.Add(a, uint32(mD)))
	if mB < AG {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(mD))) = 66048
	ec = *(*int32)(unsafe.Add(a, uint32(mC)+12))
	if ec == 0 {
		goto aO
	}
	mE = 0
	*(*uint16)(unsafe.Add(a, uint32(ec)+40)) = uint16(mE)
	*(*uint16)(unsafe.Add(a, uint32(ec)+8)) = uint16(mE)
	Wm = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ec))) = Wm
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = g2 - 1
	AH = *(*int32)(unsafe.Add(a, uint32(eb+g2<<2)))
	b1 = c + 4
	by = mB
	bz = AH
s:
	AP = *(*int32)(unsafe.Add(a, uint32(b1)))
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+8))
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)))
	if 0 < AR {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bz
	goto b
cQ:
	d8 = c + 312
	gX = *(*int32)(unsafe.Add(a, uint32(c)+712))
	mc = d8 + gX<<2
	md = *(*int32)(unsafe.Add(a, uint32(mc-4)))
	me = *(*int32)(unsafe.Add(a, uint32(md)+20))
	if me != 0 {
		goto fc
	}
	gZ = gX
fd:
	mk = 0
	ml = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+8))
	Au = *(*int32)(unsafe.Add(a, uint32(mm)))
	if mk < Au {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(mm))) = 66048
	d9 = *(*int32)(unsafe.Add(a, uint32(ml)+12))
	if d9 == 0 {
		goto aP
	}
	mn = 0
	*(*uint16)(unsafe.Add(a, uint32(d9)+40)) = uint16(mn)
	*(*uint16)(unsafe.Add(a, uint32(d9)+8)) = uint16(mn)
	Wk = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d9))) = Wk
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = gZ - 1
	Av = *(*int32)(unsafe.Add(a, uint32(d8+gZ<<2)))
	b0 = c + 4
	bw = mk
	bx = Av
t:
	AD = *(*int32)(unsafe.Add(a, uint32(b0)))
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+8))
	AF = *(*int32)(unsafe.Add(a, uint32(AE)))
	if 0 < AF {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bx
	goto b
cS:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	Al = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < Al {
		goto B
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if 99 <= l9 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = l9 + 1
	m.StepsLeft = b - 1
	mb = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	Am = m.ExcPending
	if Am != 0 {
		goto a
	}
	if mb != 0 {
		goto ff
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+8))
	*(*int32)(unsafe.Add(a, uint32(Ar))) = 7
	As = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+As<<2+312))) = 0
B:
	At = *(*int32)(unsafe.Add(a, uint32(c)+2248))
	*(*int32)(unsafe.Add(a, uint32(c)+2248)) = At + 1
	goto b
fe:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 66051
	d7 = *(*int32)(unsafe.Add(a, uint32(l7)+12))
	if d7 == 0 {
		goto B
	}
	ma = 0
	*(*uint16)(unsafe.Add(a, uint32(d7)+40)) = uint16(ma)
	*(*uint16)(unsafe.Add(a, uint32(d7)+8)) = uint16(ma)
	Wj = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(d7))) = Wj
	goto B
ff:
	m.StepsLeft = b - 1
	An = Fn22273(m, mb, 7)
	a = m.M
	b = m.StepsLeft
	Ao = m.ExcPending
	if Ao != 0 {
		goto a
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+Ap<<2+312))) = An
	goto B
fg:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = cD - 1
	cF = c + 4
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(cE)))
	mo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+8))
	Aw = *(*int32)(unsafe.Add(a, uint32(mp)))
	if cG < Aw {
		b0 = cF
		bw = cG
		bx = cH
		goto t
	}
	if 100 <= cD {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = cD
	m.StepsLeft = b - 1
	mr = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	Ax = m.ExcPending
	if Ax != 0 {
		goto a
	}
	if mr != 0 {
		goto fi
	}
	AA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+8))
	*(*int32)(unsafe.Add(a, uint32(AB))) = 7
	AC = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(d8+AC<<2))) = 0
	b0 = cF
	bw = cG
	bx = cH
	goto t
fc:
	gY = md
	cD = gX
	mf = me
	cE = mc
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mf < 4 {
		goto fg
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(mg)+4)) = gY
	*(*int32)(unsafe.Add(a, uint32(gY)+12)) = mg
	mh = cD - 1
	mi = *(*int32)(unsafe.Add(a, uint32(cE-8)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+20))
	if mj != 0 {
		gY = mi
		cD = mh
		mf = mj
		cE = cE - 4
		goto fj
	}
	gZ = mh
	goto fd
fh:
	*(*int32)(unsafe.Add(a, uint32(mp))) = 66051
	ea = *(*int32)(unsafe.Add(a, uint32(mo)+12))
	if ea == 0 {
		b0 = cF
		bw = cG
		bx = cH
		goto t
	}
	mq = 0
	*(*uint16)(unsafe.Add(a, uint32(ea)+40)) = uint16(mq)
	*(*uint16)(unsafe.Add(a, uint32(ea)+8)) = uint16(mq)
	Wl = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ea))) = Wl
	b0 = cF
	bw = cG
	bx = cH
	goto t
fi:
	m.StepsLeft = b - 1
	ms = Fn22273(m, mr, 9)
	a = m.M
	b = m.StepsLeft
	Ay = m.ExcPending
	if Ay != 0 {
		goto a
	}
	Az = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(d8+Az<<2))) = ms
	b0 = cF
	bw = ms
	bx = cH
	goto t
fk:
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = cI - 1
	cK = c + 4
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	mF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+8))
	AI = *(*int32)(unsafe.Add(a, uint32(mG)))
	if cL < AI {
		b1 = cK
		by = cL
		bz = cM
		goto s
	}
	if 100 <= cI {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = cI
	m.StepsLeft = b - 1
	mI = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	AJ = m.ExcPending
	if AJ != 0 {
		goto a
	}
	if mI != 0 {
		goto fm
	}
	AM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+8))
	*(*int32)(unsafe.Add(a, uint32(AN))) = 7
	AO = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(eb+AO<<2))) = 0
	b1 = cK
	by = cL
	bz = cM
	goto s
fa:
	g1 = mu
	cI = g0
	mw = mv
	cJ = mt
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mw < 4 {
		goto fk
	}
	mx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(mx)+4)) = g1
	*(*int32)(unsafe.Add(a, uint32(g1)+12)) = mx
	my = cI - 1
	mz = *(*int32)(unsafe.Add(a, uint32(cJ-8)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+20))
	if mA != 0 {
		g1 = mz
		cI = my
		mw = mA
		cJ = cJ - 4
		goto fn
	}
	g2 = my
	goto fb
fl:
	*(*int32)(unsafe.Add(a, uint32(mG))) = 66051
	ed = *(*int32)(unsafe.Add(a, uint32(mF)+12))
	if ed == 0 {
		b1 = cK
		by = cL
		bz = cM
		goto s
	}
	mH = 0
	*(*uint16)(unsafe.Add(a, uint32(ed)+40)) = uint16(mH)
	*(*uint16)(unsafe.Add(a, uint32(ed)+8)) = uint16(mH)
	Wn = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ed))) = Wn
	b1 = cK
	by = cL
	bz = cM
	goto s
fm:
	m.StepsLeft = b - 1
	mJ = Fn22273(m, mI, 8)
	a = m.M
	b = m.StepsLeft
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	AL = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(eb+AL<<2))) = mJ
	b1 = cK
	by = mJ
	bz = cM
	goto s
e8:
	*(*int32)(unsafe.Add(a, uint32(mL))) = 66051
	ee = *(*int32)(unsafe.Add(a, uint32(mK)+12))
	if ee == 0 {
		goto b
	}
	mN = 0
	*(*uint16)(unsafe.Add(a, uint32(ee)+40)) = uint16(mN)
	*(*uint16)(unsafe.Add(a, uint32(ee)+8)) = uint16(mN)
	Wo = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ee))) = Wo
	goto b
e9:
	m.StepsLeft = b - 1
	AU = Fn22273(m, mO, 15)
	a = m.M
	b = m.StepsLeft
	AV = m.ExcPending
	if AV != 0 {
		goto a
	}
	AW = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+AW<<2+312))) = AU
	goto b
e6:
	*(*int32)(unsafe.Add(a, uint32(mQ))) = 66051
	ef = *(*int32)(unsafe.Add(a, uint32(mP)+12))
	if ef == 0 {
		goto b
	}
	mR = 0
	*(*uint16)(unsafe.Add(a, uint32(ef)+40)) = uint16(mR)
	*(*uint16)(unsafe.Add(a, uint32(ef)+8)) = uint16(mR)
	Wp = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ef))) = Wp
	goto b
e7:
	m.StepsLeft = b - 1
	A5 = Fn22273(m, mS, 7)
	a = m.M
	b = m.StepsLeft
	A6 = m.ExcPending
	if A6 != 0 {
		goto a
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+A7<<2+312))) = A5
	goto b
e4:
	eg = *(*int32)(unsafe.Add(a, uint32(mZ)+12))
	if eg != 0 {
		goto fo
	}
fp:
	m.StepsLeft = b - 1
	Bp = Fn22274(m, b2)
	a = m.M
	b = m.StepsLeft
	Bq = m.ExcPending
	if Bq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, Bp)
	a = m.M
	b = m.StepsLeft
	Br = m.ExcPending
	if Br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Bs = Fn22274(m, cN)
	a = m.M
	b = m.StepsLeft
	Bt = m.ExcPending
	if Bt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, Bs)
	a = m.M
	b = m.StepsLeft
	Bu = m.ExcPending
	if Bu != 0 {
		goto a
	}
	goto e5
fo:
	m0 = 0
	*(*uint16)(unsafe.Add(a, uint32(eg)+40)) = uint16(m0)
	*(*uint16)(unsafe.Add(a, uint32(eg)+8)) = uint16(m0)
	Wq = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eg))) = Wq
	goto fp
eY:
	b3 = m3
	ei = m1
	goto eZ
e0:
	g6 = ei + 100
	goto e1
e2:
	m7 = b3
	goto e3
eW:
	*(*int32)(unsafe.Add(a, uint32(nh))) = 66051
	em = *(*int32)(unsafe.Add(a, uint32(ng)+12))
	if em == 0 {
		goto b
	}
	ni = 0
	*(*uint16)(unsafe.Add(a, uint32(em)+40)) = uint16(ni)
	*(*uint16)(unsafe.Add(a, uint32(em)+8)) = uint16(ni)
	Wt = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(em))) = Wt
	goto b
eX:
	BZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+8))
	*(*int32)(unsafe.Add(a, uint32(B0))) = 7
	B1 = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(g8+B1<<2))) = 0
	goto b
eU:
	*(*int32)(unsafe.Add(a, uint32(nm))) = 66051
	eo = *(*int32)(unsafe.Add(a, uint32(nl)+12))
	if eo == 0 {
		goto b
	}
	nn = 0
	*(*uint16)(unsafe.Add(a, uint32(eo)+40)) = uint16(nn)
	*(*uint16)(unsafe.Add(a, uint32(eo)+8)) = uint16(nn)
	Wu = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eo))) = Wu
	goto b
eV:
	B9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+8))
	*(*int32)(unsafe.Add(a, uint32(Ca))) = 7
	Cb = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(ha+Cb<<2))) = 0
	goto b
eS:
	*(*int32)(unsafe.Add(a, uint32(nr))) = 66051
	eq = *(*int32)(unsafe.Add(a, uint32(nq)+12))
	if eq == 0 {
		goto b
	}
	ns = 0
	*(*uint16)(unsafe.Add(a, uint32(eq)+40)) = uint16(ns)
	*(*uint16)(unsafe.Add(a, uint32(eq)+8)) = uint16(ns)
	Wv = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eq))) = Wv
	goto b
eT:
	Cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+8))
	*(*int32)(unsafe.Add(a, uint32(Ck))) = 7
	Cl = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(hc+Cl<<2))) = 0
	goto b
eN:
	*(*int32)(unsafe.Add(a, uint32(nw))) = 66051
	er = *(*int32)(unsafe.Add(a, uint32(nv)+12))
	if er == 0 {
		goto b
	}
	ny = 0
	*(*uint16)(unsafe.Add(a, uint32(er)+40)) = uint16(ny)
	*(*uint16)(unsafe.Add(a, uint32(er)+8)) = uint16(ny)
	Ww = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(er))) = Ww
	goto b
eO:
	Ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)+8))
	*(*int32)(unsafe.Add(a, uint32(Cu))) = 7
	Cv = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+Cv<<2+312))) = 0
	goto b
eP:
	nA = cQ
	nB = 6
	nC = 34
	goto eR
eJ:
	*(*int32)(unsafe.Add(a, uint32(nH))) = 66051
	es = *(*int32)(unsafe.Add(a, uint32(nG)+12))
	if es == 0 {
		goto b
	}
	nJ = 0
	*(*uint16)(unsafe.Add(a, uint32(es)+40)) = uint16(nJ)
	*(*uint16)(unsafe.Add(a, uint32(es)+8)) = uint16(nJ)
	Wx = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(es))) = Wx
	goto b
eK:
	CM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+8))
	*(*int32)(unsafe.Add(a, uint32(CN))) = 7
	CO = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+CO<<2+312))) = 0
	goto b
eL:
	CV = 2
	*(*uint16)(unsafe.Add(a, uint32(aI)+4)) = uint16(CV)
	goto aM
eM:
	CX = 1
	*(*uint16)(unsafe.Add(a, uint32(aI)+4)) = uint16(CX)
	*(*int64)(unsafe.Add(a, uint32(aI)+12)) = 0
	goto aM
eH:
	*(*int32)(unsafe.Add(a, uint32(nP))) = 66051
	et = *(*int32)(unsafe.Add(a, uint32(nO)+12))
	if et == 0 {
		goto b
	}
	nR = 0
	*(*uint16)(unsafe.Add(a, uint32(et)+40)) = uint16(nR)
	*(*uint16)(unsafe.Add(a, uint32(et)+8)) = uint16(nR)
	Wy = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(et))) = Wy
	goto b
eI:
	C9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Da = *(*int32)(unsafe.Add(a, uint32(C9)+8))
	*(*int32)(unsafe.Add(a, uint32(Da))) = 7
	Db = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+Db<<2+312))) = 0
	goto b
eF:
	*(*int32)(unsafe.Add(a, uint32(nY))) = 66051
	eu = *(*int32)(unsafe.Add(a, uint32(nX)+12))
	if eu == 0 {
		goto b
	}
	n0 = 0
	*(*uint16)(unsafe.Add(a, uint32(eu)+40)) = uint16(n0)
	*(*uint16)(unsafe.Add(a, uint32(eu)+8)) = uint16(n0)
	Wz = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eu))) = Wz
	goto b
eG:
	Dn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+8))
	*(*int32)(unsafe.Add(a, uint32(Do))) = 7
	Dp = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+Dp<<2+312))) = 0
	goto b
eA:
	Dw = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ao)>>4)&268435454)+uint32(_consts[5]))))
	ev = ao&31 + Dw<<2
	goto W
eB:
	if uint32(ao) < 56320 {
		goto fq
	}
	n3 = 0
fr:
	Dx = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(ao)>>4)&268435454+n3)+uint32(_consts[5]))))
	ev = ao&31 + Dx<<2
	goto W
fq:
	n3 = 640
	goto fr
eC:
	n6 = -1
	goto eD
eE:
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+8))
	DA = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 0 < DA {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n8))) = 66051
	ew = *(*int32)(unsafe.Add(a, uint32(n7)+12))
	if ew == 0 {
		goto b
	}
	n9 = 0
	*(*uint16)(unsafe.Add(a, uint32(ew)+40)) = uint16(n9)
	*(*uint16)(unsafe.Add(a, uint32(ew)+8)) = uint16(n9)
	WC = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ew))) = WC
	goto b
eo:
	DO = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(DO)
	goto aJ
ep:
	DQ = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(DQ)
	*(*int64)(unsafe.Add(a, uint32(U)+12)) = 0
	goto aJ
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 25436818
	V = e + 76
	D9 = 8
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(D9)
	*(*int32)(unsafe.Add(a, uint32(V))) = 25677816
	hk = *(*int32)(unsafe.Add(a, uint32(e+68)))
	if hk == 0 {
		goto fs
	}
	Eb = int32(*(*uint16)(unsafe.Add(a, uint32(hk+14))))
	if Eb != 0 {
		goto ft
	}
	Ed = 232
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = hk
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(Ed)
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 8
aQ:
	on = 0
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if oo&1 != 0 {
		goto fu
	}
	op = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if op&1 != 0 {
		hm = on
		goto aR
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(i)+8))
	oq = base.I32_extend16_s(oo)
	if oq < 0 {
		goto fv
	}
	hl = oq >> 5
fw:
	Eg = *(*int32)(unsafe.Add(a, uint32(V)+8))
	or = base.I32_extend16_s(op)
	if or < 0 {
		goto fx
	}
	os = or >> 5
fy:
	if hl != os {
		hm = on
		goto aR
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(V)+16))
	Ei = int32(*(*uint16)(unsafe.Add(a, uint32(V)+4)))
	if Ei&2 != 0 {
		goto fz
	}
	ot = Eh
fA:
	m.StepsLeft = b - 1
	Ej = Fn23034(m, i, ot, hl)
	a = m.M
	b = m.StepsLeft
	hm = base.B2i32(Ej != 0)
aR:
	ou = hm
fB:
	m.StepsLeft = b - 1
	Ek = Fn23022(m, V)
	a = m.M
	b = m.StepsLeft
	El = m.ExcPending
	if El != 0 {
		goto a
	}
	Em = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Em
	if ou != 0 {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 25436834
	W = e + 76
	Ep = 8
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(Ep)
	*(*int32)(unsafe.Add(a, uint32(W))) = 25677816
	hn = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	if hn == 0 {
		goto fD
	}
	Er = int32(*(*uint16)(unsafe.Add(a, uint32(hn+14))))
	if Er != 0 {
		goto fE
	}
	Et = 232
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = hn
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(Et)
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 8
aS:
	ow = 0
	ox = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if ox&1 != 0 {
		goto fF
	}
	oy = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	if oy&1 != 0 {
		hp = ow
		goto aT
	}
	Ev = *(*int32)(unsafe.Add(a, uint32(i)+8))
	oz = base.I32_extend16_s(ox)
	if oz < 0 {
		goto fG
	}
	ho = oz >> 5
fH:
	Ew = *(*int32)(unsafe.Add(a, uint32(W)+8))
	oA = base.I32_extend16_s(oy)
	if oA < 0 {
		goto fI
	}
	oB = oA >> 5
fJ:
	if ho != oB {
		hp = ow
		goto aT
	}
	Ex = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Ey = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	if Ey&2 != 0 {
		goto fK
	}
	oC = Ex
fL:
	m.StepsLeft = b - 1
	Ez = Fn23034(m, i, oC, ho)
	a = m.M
	b = m.StepsLeft
	hp = base.B2i32(Ez != 0)
aT:
	oD = hp
fM:
	m.StepsLeft = b - 1
	EA = Fn23022(m, W)
	a = m.M
	b = m.StepsLeft
	EB = m.ExcPending
	if EB != 0 {
		goto a
	}
	EC = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = EC
	if oD != 0 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 25436850
	X = e + 76
	EF = 8
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(EF)
	*(*int32)(unsafe.Add(a, uint32(X))) = 25677816
	hq = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if hq == 0 {
		goto fO
	}
	EH = int32(*(*uint16)(unsafe.Add(a, uint32(hq+24))))
	if EH != 0 {
		goto fP
	}
	EJ = 392
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = hq
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(EJ)
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 13
aU:
	oF = 0
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if oG&1 != 0 {
		goto fQ
	}
	oH = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if oH&1 != 0 {
		hs = oF
		goto aV
	}
	EL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	oI = base.I32_extend16_s(oG)
	if oI < 0 {
		goto fR
	}
	hr = oI >> 5
fS:
	EM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	oJ = base.I32_extend16_s(oH)
	if oJ < 0 {
		goto fT
	}
	oK = oJ >> 5
fU:
	if hr != oK {
		hs = oF
		goto aV
	}
	EN = *(*int32)(unsafe.Add(a, uint32(X)+16))
	EO = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if EO&2 != 0 {
		goto fV
	}
	oL = EN
fW:
	m.StepsLeft = b - 1
	EP = Fn23034(m, i, oL, hr)
	a = m.M
	b = m.StepsLeft
	hs = base.B2i32(EP != 0)
aV:
	oM = hs
fX:
	m.StepsLeft = b - 1
	EQ = Fn23022(m, X)
	a = m.M
	b = m.StepsLeft
	ER = m.ExcPending
	if ER != 0 {
		goto a
	}
	ES = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ES
	if oM != 0 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 25436876
	Y = e + 76
	EV = 8
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(EV)
	*(*int32)(unsafe.Add(a, uint32(Y))) = 25677816
	ht = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if ht == 0 {
		goto fZ
	}
	EX = int32(*(*uint16)(unsafe.Add(a, uint32(ht+24))))
	if EX != 0 {
		goto f0
	}
	EZ = 392
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = ht
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(EZ)
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 13
aW:
	oO = 0
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if oP&1 != 0 {
		goto f1
	}
	oQ = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if oQ&1 != 0 {
		hv = oO
		goto aX
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	oR = base.I32_extend16_s(oP)
	if oR < 0 {
		goto f2
	}
	hu = oR >> 5
f3:
	E2 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	oS = base.I32_extend16_s(oQ)
	if oS < 0 {
		goto f4
	}
	oT = oS >> 5
f5:
	if hu != oT {
		hv = oO
		goto aX
	}
	E3 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	E4 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if E4&2 != 0 {
		goto f6
	}
	oU = E3
f7:
	m.StepsLeft = b - 1
	E5 = Fn23034(m, i, oU, hu)
	a = m.M
	b = m.StepsLeft
	hv = base.B2i32(E5 != 0)
aX:
	oV = hv
f8:
	m.StepsLeft = b - 1
	E6 = Fn23022(m, Y)
	a = m.M
	b = m.StepsLeft
	E7 = m.ExcPending
	if E7 != 0 {
		goto a
	}
	E8 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E8
	if oV != 0 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 25436902
	Z = e + 76
	Fb = 8
	*(*uint16)(unsafe.Add(a, uint32(Z)+4)) = uint16(Fb)
	*(*int32)(unsafe.Add(a, uint32(Z))) = 25677816
	hw = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if hw == 0 {
		goto ga
	}
	Fd = int32(*(*uint16)(unsafe.Add(a, uint32(hw+36))))
	if Fd != 0 {
		goto gb
	}
	Ff = 584
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = hw
	*(*uint16)(unsafe.Add(a, uint32(Z)+4)) = uint16(Ff)
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 19
aY:
	oX = 0
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if oY&1 != 0 {
		goto gc
	}
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if oZ&1 != 0 {
		hy = oX
		goto aZ
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	o0 = base.I32_extend16_s(oY)
	if o0 < 0 {
		goto gd
	}
	hx = o0 >> 5
ge:
	Fi = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	o1 = base.I32_extend16_s(oZ)
	if o1 < 0 {
		goto gf
	}
	o2 = o1 >> 5
gg:
	if hx != o2 {
		hy = oX
		goto aZ
	}
	Fj = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	Fk = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if Fk&2 != 0 {
		goto gh
	}
	o3 = Fj
gi:
	m.StepsLeft = b - 1
	Fl = Fn23034(m, i, o3, hx)
	a = m.M
	b = m.StepsLeft
	hy = base.B2i32(Fl != 0)
aZ:
	o4 = hy
gj:
	m.StepsLeft = b - 1
	Fm = Fn23022(m, Z)
	a = m.M
	b = m.StepsLeft
	Fn = m.ExcPending
	if Fn != 0 {
		goto a
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Fo
	if o4 != 0 {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 25436940
	aa = e + 76
	Ft = 8
	*(*uint16)(unsafe.Add(a, uint32(aa)+4)) = uint16(Ft)
	*(*int32)(unsafe.Add(a, uint32(aa))) = 25677816
	hz = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if hz == 0 {
		goto gl
	}
	Fv = int32(*(*uint16)(unsafe.Add(a, uint32(hz+40))))
	if Fv != 0 {
		goto gm
	}
	Fx = 648
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = hz
	*(*uint16)(unsafe.Add(a, uint32(aa)+4)) = uint16(Fx)
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 21
a0:
	o5 = 0
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if o6&1 != 0 {
		goto gn
	}
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if o7&1 != 0 {
		hB = o5
		goto a1
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(i)+8))
	o8 = base.I32_extend16_s(o6)
	if o8 < 0 {
		goto gp
	}
	hA = o8 >> 5
gq:
	FA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	o9 = base.I32_extend16_s(o7)
	if o9 < 0 {
		goto gr
	}
	pa = o9 >> 5
gs:
	if hA != pa {
		hB = o5
		goto a1
	}
	FB = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	FC = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if FC&2 != 0 {
		goto gt
	}
	pb = FB
gu:
	m.StepsLeft = b - 1
	FD = Fn23034(m, i, pb, hA)
	a = m.M
	b = m.StepsLeft
	hB = base.B2i32(FD != 0)
a1:
	pc = hB
gv:
	m.StepsLeft = b - 1
	FE = Fn23022(m, aa)
	a = m.M
	b = m.StepsLeft
	FF = m.ExcPending
	if FF != 0 {
		goto a
	}
	FG = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = FG
	if pc != 0 {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 25436982
	P = e + 76
	FL = 8
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(FL)
	*(*int32)(unsafe.Add(a, uint32(P))) = 25677816
	hC = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if hC == 0 {
		goto gx
	}
	FN = int32(*(*uint16)(unsafe.Add(a, uint32(hC+34))))
	if FN != 0 {
		goto gy
	}
	FP = 552
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = hC
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(FP)
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 18
a2:
	pd = 0
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if pe&1 != 0 {
		goto gz
	}
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if pf&1 != 0 {
		hE = pd
		goto a3
	}
	FR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	pg = base.I32_extend16_s(pe)
	if pg < 0 {
		goto gA
	}
	hD = pg >> 5
gB:
	FS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ph = base.I32_extend16_s(pf)
	if ph < 0 {
		goto gC
	}
	pi = ph >> 5
gD:
	if hD != pi {
		hE = pd
		goto a3
	}
	FT = *(*int32)(unsafe.Add(a, uint32(P)+16))
	FU = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if FU&2 != 0 {
		goto gE
	}
	pj = FT
gF:
	m.StepsLeft = b - 1
	FV = Fn23034(m, i, pj, hD)
	a = m.M
	b = m.StepsLeft
	hE = base.B2i32(FV != 0)
a3:
	pk = hE
gG:
	m.StepsLeft = b - 1
	FW = Fn23022(m, P)
	a = m.M
	b = m.StepsLeft
	FX = m.ExcPending
	if FX != 0 {
		goto a
	}
	FY = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = FY
	if pk != 0 {
		goto gH
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+8))
	F7 = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 0 < F7 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(pn))) = 66060
	ey = *(*int32)(unsafe.Add(a, uint32(pm)+12))
	if ey == 0 {
		goto a4
	}
	po = 0
	*(*uint16)(unsafe.Add(a, uint32(ey)+40)) = uint16(po)
	*(*uint16)(unsafe.Add(a, uint32(ey)+8)) = uint16(po)
	WE = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ey))) = WE
a4:
	m.StepsLeft = b - 1
	F8 = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	F9 = m.ExcPending
	if F9 != 0 {
		goto a
	}
	goto b
aK:
	m.StepsLeft = b - 1
	D6 = Fn23022(m, U)
	a = m.M
	b = m.StepsLeft
	D7 = m.ExcPending
	if D7 != 0 {
		goto a
	}
	D8 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D8
	goto aL
eq:
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	om = DS & 1
	goto ez
er:
	hi = DT
	goto es
et:
	oj = DU
	goto eu
ev:
	ok = e + 82
	goto ew
ex:
	ol = i + 6
	goto ey
fs:
	Ea = 2
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(Ea)
	goto aQ
ft:
	Ec = 1
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(Ec)
	*(*int64)(unsafe.Add(a, uint32(V)+12)) = 0
	goto aQ
fu:
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	ou = Ee & 1
	goto fB
fv:
	hl = Ef
	goto fw
fx:
	os = Eg
	goto fy
fz:
	ot = e + 82
	goto fA
fC:
	ov = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ov)+104)) = ov + 88
	m.StepsLeft = b - 1
	En = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	Eo = m.ExcPending
	if Eo != 0 {
		goto a
	}
	goto b
fD:
	Eq = 2
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(Eq)
	goto aS
fE:
	Es = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(Es)
	*(*int64)(unsafe.Add(a, uint32(W)+12)) = 0
	goto aS
fF:
	Eu = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	oD = Eu & 1
	goto fM
fG:
	ho = Ev
	goto fH
fI:
	oB = Ew
	goto fJ
fK:
	oC = e + 82
	goto fL
fN:
	oE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(oE)+104)) = oE + 92
	m.StepsLeft = b - 1
	ED = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	EE = m.ExcPending
	if EE != 0 {
		goto a
	}
	goto b
fO:
	EG = 2
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(EG)
	goto aU
fP:
	EI = 1
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(EI)
	*(*int64)(unsafe.Add(a, uint32(X)+12)) = 0
	goto aU
fQ:
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	oM = EK & 1
	goto fX
fR:
	hr = EL
	goto fS
fT:
	oK = EM
	goto fU
fV:
	oL = e + 82
	goto fW
fY:
	oN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(oN)+104)) = oN + 96
	m.StepsLeft = b - 1
	ET = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	EU = m.ExcPending
	if EU != 0 {
		goto a
	}
	goto b
fZ:
	EW = 2
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(EW)
	goto aW
f0:
	EY = 1
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(EY)
	*(*int64)(unsafe.Add(a, uint32(Y)+12)) = 0
	goto aW
f1:
	E0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	oV = E0 & 1
	goto f8
f2:
	hu = E1
	goto f3
f4:
	oT = E2
	goto f5
f6:
	oU = e + 82
	goto f7
f9:
	oW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(oW)+104)) = oW + 100
	m.StepsLeft = b - 1
	E9 = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	Fa = m.ExcPending
	if Fa != 0 {
		goto a
	}
	goto b
ga:
	Fc = 2
	*(*uint16)(unsafe.Add(a, uint32(Z)+4)) = uint16(Fc)
	goto aY
gb:
	Fe = 1
	*(*uint16)(unsafe.Add(a, uint32(Z)+4)) = uint16(Fe)
	*(*int64)(unsafe.Add(a, uint32(Z)+12)) = 0
	goto aY
gc:
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	o4 = Fg & 1
	goto gj
gd:
	hx = Fh
	goto ge
gf:
	o2 = Fi
	goto gg
gh:
	o3 = e + 82
	goto gi
gk:
	Fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fq = 1
	*(*uint8)(unsafe.Add(a, uint32(Fp)+109)) = uint8(Fq)
	m.StepsLeft = b - 1
	Fr = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	Fs = m.ExcPending
	if Fs != 0 {
		goto a
	}
	goto b
gl:
	Fu = 2
	*(*uint16)(unsafe.Add(a, uint32(aa)+4)) = uint16(Fu)
	goto a0
gm:
	Fw = 1
	*(*uint16)(unsafe.Add(a, uint32(aa)+4)) = uint16(Fw)
	*(*int64)(unsafe.Add(a, uint32(aa)+12)) = 0
	goto a0
gn:
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	pc = Fy & 1
	goto gv
gp:
	hA = Fz
	goto gq
gr:
	pa = FA
	goto gs
gt:
	pb = e + 82
	goto gu
gw:
	m.StepsLeft = b - 1
	FH = Fn22937(m, c+1184)
	a = m.M
	b = m.StepsLeft
	FI = m.ExcPending
	if FI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	FJ = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	FK = m.ExcPending
	if FK != 0 {
		goto a
	}
	goto b
gx:
	FM = 2
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(FM)
	goto a2
gy:
	FO = 1
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(FO)
	*(*int64)(unsafe.Add(a, uint32(P)+12)) = 0
	goto a2
gz:
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	pk = FQ & 1
	goto gG
gA:
	hD = FR
	goto gB
gC:
	pi = FS
	goto gD
gE:
	pj = e + 82
	goto gF
gH:
	m.StepsLeft = b - 1
	pl = Fn22283(m, P, 25436656)
	a = m.M
	b = m.StepsLeft
	FZ = m.ExcPending
	if FZ != 0 {
		goto a
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+8))
	m.StepsLeft = b - 1
	Fn22983(m, c+1184, pl, F1)
	a = m.M
	b = m.StepsLeft
	F2 = m.ExcPending
	if F2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F3 = Fn23022(m, pl)
	a = m.M
	b = m.StepsLeft
	F4 = m.ExcPending
	if F4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	F5 = Fn23022(m, i)
	a = m.M
	b = m.StepsLeft
	F6 = m.ExcPending
	if F6 != 0 {
		goto a
	}
	goto b
em:
	*(*int32)(unsafe.Add(a, uint32(pq))) = 66051
	ez = *(*int32)(unsafe.Add(a, uint32(pp)+12))
	if ez == 0 {
		goto b
	}
	ps = 0
	*(*uint16)(unsafe.Add(a, uint32(ez)+40)) = uint16(ps)
	*(*uint16)(unsafe.Add(a, uint32(ez)+8)) = uint16(ps)
	WF = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(ez))) = WF
	goto b
en:
	Gd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+8))
	*(*int32)(unsafe.Add(a, uint32(Ge))) = 7
	Gf = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*int32)(unsafe.Add(a, uint32(c+Gf<<2+312))) = 0
	goto b
gI:
	py = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b4)+92)) = py
	Gp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(Gp)+16))
	Gq = *(*int32)(unsafe.Add(a, uint32(b4)+88))
	pA = b4 + 24
	Gr = *(*int32)(unsafe.Add(a, uint32(pz)))
	Gs = *(*int32)(unsafe.Add(a, uint32(Gr)+12))
	m.StepsLeft = b - 1
	m.T0[Gs].(func(*base.Module, int32, int32, int32, int32))(m, pz, Gq+1, py, pA)
	a = m.M
	b = m.StepsLeft
	Gt = m.ExcPending
	if Gt != 0 {
		goto a
	}
	pB = *(*int32)(unsafe.Add(a, uint32(c)+720))
	Gu = *(*int32)(unsafe.Add(a, uint32(pB)))
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+20))
	m.StepsLeft = b - 1
	Gw = m.T0[Gv].(func(*base.Module, int32, int32) int32)(m, pB, pA)
	a = m.M
	b = m.StepsLeft
	Gx = m.ExcPending
	if Gx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = Gw
	goto b
ek:
	Gn = *(*int32)(unsafe.Add(a, uint32(b4)))
	if Gn == 2 {
		goto gI
	}
	goto el
ea:
	pI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+8))
	GI = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 0 < GI {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(pJ))) = 7
	eD = *(*int32)(unsafe.Add(a, uint32(pI)+12))
	if eD == 0 {
		goto q
	}
	pK = 0
	*(*uint16)(unsafe.Add(a, uint32(eD)+40)) = uint16(pK)
	*(*uint16)(unsafe.Add(a, uint32(eD)+8)) = uint16(pK)
	WJ = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eD))) = WJ
	goto q
ej:
	*(*int32)(unsafe.Add(a, uint32(eI)+88)) = hF
	qa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(eI)+92)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(p9)+16))
	qc = eI + 24
	Hm = *(*int32)(unsafe.Add(a, uint32(qb)))
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+12))
	m.StepsLeft = b - 1
	m.T0[Hn].(func(*base.Module, int32, int32, int32, int32))(m, qb, hF, qa, qc)
	a = m.M
	b = m.StepsLeft
	Ho = m.ExcPending
	if Ho != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22288(m, c, qc, eI, Q)
	a = m.M
	b = m.StepsLeft
	Hp = m.ExcPending
	if Hp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Hq = Fn22908(m, cT)
	a = m.M
	b = m.StepsLeft
	Hr = m.ExcPending
	if Hr != 0 {
		goto a
	}
	goto q
eb:
	pM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+8))
	GO = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 0 < GO {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(pN))) = pL
	eE = *(*int32)(unsafe.Add(a, uint32(pM)+12))
	if eE == 0 {
		goto V
	}
	pO = 0
	*(*uint16)(unsafe.Add(a, uint32(eE)+40)) = uint16(pO)
	*(*uint16)(unsafe.Add(a, uint32(eE)+8)) = uint16(pO)
	WK = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eE))) = WK
	goto V
ec:
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+8))
	GU = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 0 < GU {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(pR))) = 66059
	eF = *(*int32)(unsafe.Add(a, uint32(pQ)+12))
	if eF == 0 {
		goto A
	}
	pS = 0
	*(*uint16)(unsafe.Add(a, uint32(eF)+40)) = uint16(pS)
	*(*uint16)(unsafe.Add(a, uint32(eF)+8)) = uint16(pS)
	WL = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eF))) = WL
	goto A
ee:
	pZ = GZ
	goto ef
eg:
	p0 = *(*int32)(unsafe.Add(a, uint32(hI)+8))
	G1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 0 < G1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p0))) = 12
	eG = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	if eG == 0 {
		goto r
	}
	p1 = 0
	*(*uint16)(unsafe.Add(a, uint32(eG)+40)) = uint16(p1)
	*(*uint16)(unsafe.Add(a, uint32(eG)+8)) = uint16(p1)
	WM = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eG))) = WM
	goto r
X:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b5
	goto r
U:
	p2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p2
	G7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p3 = G7 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p3
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if G8 == p2 {
		goto X
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+8))
	G9 = *(*int32)(unsafe.Add(a, uint32(p5)))
	if 0 < G9 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(p5))) = 66056
	cU = *(*int32)(unsafe.Add(a, uint32(p4)+12))
	if cU == 0 {
		goto a5
	}
	hJ = 0
	*(*uint16)(unsafe.Add(a, uint32(cU)+40)) = uint16(hJ)
	*(*uint16)(unsafe.Add(a, uint32(cU)+8)) = uint16(hJ)
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = hJ
	*(*int32)(unsafe.Add(a, uint32(cU))) = p3
a5:
	Ha = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Ha)
	goto X
eh:
	G6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if G6 == 13 {
		goto X
	}
	goto U
dd:
	qg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+8))
	Hx = *(*int32)(unsafe.Add(a, uint32(qh)))
	eQ = qg
	hM = Hx
	hN = qh
	goto az
de:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+308))
	qj = eK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = qj
	if 99 <= eK {
		goto gJ
	}
	qn = qj
gK:
	*(*uint16)(unsafe.Add(a, uint32(lY+qn<<1))) = uint16(qi)
	goto df
gJ:
	qk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+8))
	Hy = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 0 < Hy {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ql))) = 66048
	eL = *(*int32)(unsafe.Add(a, uint32(qk)+12))
	if eL == 0 {
		goto a6
	}
	qm = 0
	*(*uint16)(unsafe.Add(a, uint32(eL)+40)) = uint16(qm)
	*(*uint16)(unsafe.Add(a, uint32(eL)+8)) = uint16(qm)
	WO = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(eL))) = WO
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = eK
	qn = eK
	goto gK
dg:
	m.StepsLeft = b - 1
	Fn22290(m, c, lX)
	a = m.M
	b = m.StepsLeft
	HA = m.ExcPending
	if HA != 0 {
		goto a
	}
	goto dh
di:
	HB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = HB
	eP = qo
	goto ax
Y:
	*(*int64)(unsafe.Add(a, uint32(bc))) = 4785070309113856
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bc
	HM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	HN = *(*int32)(unsafe.Add(a, uint32(HM)))
	if 0 < HN {
		goto o
	}
	HO = *(*int32)(unsafe.Add(a, uint32(j)))
	qw = *(*int32)(unsafe.Add(a, uint32(HO)+116))
	qx = 0
	HP = *(*int32)(unsafe.Add(a, uint32(qw)+4))
	if HP <= qx {
		hP = qx
		goto gL
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(qw)+12))
	HR = *(*int32)(unsafe.Add(a, uint32(HQ+0)))
	hP = HR
gL:
	if hP != 0 {
		goto gM
	}
gN:
	qI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if qI != 0 {
		goto gO
	}
	rc = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = rc + 3
	ib = 0
	ic = rc
a7:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ib + ic
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 3
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 25437896
	IW = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+92)) = uint16(IW)
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = 25677816
	WR = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = WR
	m.StepsLeft = b - 1
	Fn23061(m, z+88, z+8)
	a = m.M
	b = m.StepsLeft
	IX = m.ExcPending
	if IX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+156)) = 3
	*(*int32)(unsafe.Add(a, uint32(z)+152)) = 25437904
	IY = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+28)) = uint16(IY)
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 25677816
	WS = *(*int64)(unsafe.Add(a, uint32(z)+152))
	*(*int64)(unsafe.Add(a, uint32(z))) = WS
	m.StepsLeft = b - 1
	Fn23061(m, z+24, z)
	a = m.M
	b = m.StepsLeft
	IZ = m.ExcPending
	if IZ != 0 {
		goto a
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(j)))
	rd = *(*int32)(unsafe.Add(a, uint32(I0)+116))
	re = 0
	I1 = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	if I1 <= re {
		id = re
		goto gP
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(rd)+12))
	I3 = *(*int32)(unsafe.Add(a, uint32(I2+0)))
	id = I3
gP:
	if id != 0 {
		goto gQ
	}
gR:
	m.StepsLeft = b - 1
	Jr = Fn23022(m, z+24)
	a = m.M
	b = m.StepsLeft
	Js = m.ExcPending
	if Js != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Jt = Fn23022(m, z+88)
	a = m.M
	b = m.StepsLeft
	Ju = m.ExcPending
	if Ju != 0 {
		goto a
	}
	goto o
gS:
	*(*int32)(unsafe.Add(a, uint32(hO))) = 7
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = 0
	goto Y
dj:
	hO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lv = 0
	*(*int64)(unsafe.Add(a, uint32(bc))) = lv
	*(*int64)(unsafe.Add(a, uint32(bc)+6)) = lv
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = lv
	HH = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 0 < HH {
		goto Y
	}
	m.StepsLeft = b - 1
	qv = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	HI = m.ExcPending
	if HI != 0 {
		goto a
	}
	if qv == 0 {
		goto gS
	}
	m.StepsLeft = b - 1
	HJ = Fn23369(m, qv, hO)
	a = m.M
	b = m.StepsLeft
	HK = m.ExcPending
	if HK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = HJ
	goto Y
gM:
	qy = 0
	eS = hP
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(eS)+16))
	HS = *(*int32)(unsafe.Add(a, uint32(hQ)+16))
	qz = base.I32_div_s(HS, int32(2))
	if 0 < qz {
		goto gU
	}
gV:
	Is = *(*int32)(unsafe.Add(a, uint32(j)))
	qH = *(*int32)(unsafe.Add(a, uint32(Is)+116))
	eV = qy + 1
	hX = 0
	if eV < hX {
		eW = hX
		goto a8
	}
	It = *(*int32)(unsafe.Add(a, uint32(qH)+4))
	if It <= eV {
		eW = hX
		goto a8
	}
	Iu = *(*int32)(unsafe.Add(a, uint32(qH)+12))
	Iv = *(*int32)(unsafe.Add(a, uint32(Iu+eV<<2)))
	eW = Iv
a8:
	if eW != 0 {
		qy = eV
		eS = eW
		goto gT
	}
	goto gN
gU:
	HT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eT = HT
	cW = 0
gW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	HU = *(*int32)(unsafe.Add(a, uint32(hQ)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(HU+cW<<3)))
	HV = *(*int32)(unsafe.Add(a, uint32(hQ)+8))
	HW = *(*int32)(unsafe.Add(a, uint32(HV+cW<<3+4)))
	eU = HW - 1
	qA = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if qA < cX {
		goto gX
	}
	R = eT
	qD = qA
gY:
	HX = *(*int32)(unsafe.Add(a, uint32(R)))
	if HX < cX {
		goto gZ
	}
	if eU < qD {
		goto g0
	}
g1:
	Ii = *(*int32)(unsafe.Add(a, uint32(R)+16))
	m.StepsLeft = b - 1
	Ij = Fn23387(m, Ii, eS)
	a = m.M
	b = m.StepsLeft
	Ik = m.ExcPending
	if Ik != 0 {
		goto a
	}
	if Ij == -1 {
		goto g2
	}
g3:
	Iq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	Ir = *(*int32)(unsafe.Add(a, uint32(R)+20))
	qG = Ir
	hW = cW + base.B2i32(eU == Iq)
g4:
	if hW < qz {
		eT = qG
		cW = hW
		goto gW
	}
	goto gV
gX:
	qB = eT
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = *(*int32)(unsafe.Add(a, uint32(qB)+20))
	qC = *(*int32)(unsafe.Add(a, uint32(hR)+4))
	if qC < cX {
		qB = hR
		goto g5
	}
	R = hR
	qD = qC
	goto gY
gZ:
	hS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	qE = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	HY = m.ExcPending
	if HY != 0 {
		goto a
	}
	if qE == 0 {
		goto g6
	}
	m.StepsLeft = b - 1
	b6 = Fn22291(m, qE, R, hS)
	a = m.M
	b = m.StepsLeft
	HZ = m.ExcPending
	if HZ != 0 {
		goto a
	}
	H0 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 0 < H0 {
		goto g7
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = H5
	*(*int32)(unsafe.Add(a, uint32(b6))) = cX
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cX - 1
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = b6
a9:
	H6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)))
	if H7 <= 0 {
		qG = R
		hW = cW
		goto g4
	}
	goto o
g6:
	*(*int32)(unsafe.Add(a, uint32(hS))) = 7
	goto a9
g7:
	hT = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	if hT != 0 {
		goto g8
	}
g9:
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = 0
	m.StepsLeft = b - 1
	Fn23075(m, b6)
	a = m.M
	b = m.StepsLeft
	H4 = m.ExcPending
	if H4 != 0 {
		goto a
	}
	goto a9
g8:
	H1 = *(*int32)(unsafe.Add(a, uint32(hT)))
	H2 = *(*int32)(unsafe.Add(a, uint32(H1)+4))
	m.StepsLeft = b - 1
	m.T0[H2].(func(*base.Module, int32))(m, hT)
	a = m.M
	b = m.StepsLeft
	H3 = m.ExcPending
	if H3 != 0 {
		goto a
	}
	goto g9
g0:
	hU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	qF = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	H8 = m.ExcPending
	if H8 != 0 {
		goto a
	}
	if qF == 0 {
		goto ha
	}
	m.StepsLeft = b - 1
	b7 = Fn22291(m, qF, R, hU)
	a = m.M
	b = m.StepsLeft
	H9 = m.ExcPending
	if H9 != 0 {
		goto a
	}
	Ia = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 0 < Ia {
		goto hb
	}
	If = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = If
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = eU
	*(*int32)(unsafe.Add(a, uint32(b7))) = eU + 1
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = b7
ba:
	Ig = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)))
	if 0 < Ih {
		goto o
	}
	goto g1
ha:
	*(*int32)(unsafe.Add(a, uint32(hU))) = 7
	goto ba
hb:
	hV = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	if hV != 0 {
		goto hc
	}
hd:
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = 0
	m.StepsLeft = b - 1
	Fn23075(m, b7)
	a = m.M
	b = m.StepsLeft
	Ie = m.ExcPending
	if Ie != 0 {
		goto a
	}
	goto ba
hc:
	Ib = *(*int32)(unsafe.Add(a, uint32(hV)))
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+4))
	m.StepsLeft = b - 1
	m.T0[Ic].(func(*base.Module, int32))(m, hV)
	a = m.M
	b = m.StepsLeft
	Id = m.ExcPending
	if Id != 0 {
		goto a
	}
	goto hd
g2:
	Il = *(*int32)(unsafe.Add(a, uint32(R)+16))
	Im = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.StepsLeft = b - 1
	Fn23378(m, Il, eS, Im)
	a = m.M
	b = m.StepsLeft
	In = m.ExcPending
	if In != 0 {
		goto a
	}
	Io = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)))
	if 0 < Ip {
		goto o
	}
	goto g3
gO:
	ab = qI
	eX = 0
he:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if qJ == ab {
		goto bb
	}
	cY = qJ
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	Ix = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	m.StepsLeft = b - 1
	Iy = Fn23388(m, Iw, Ix)
	a = m.M
	b = m.StepsLeft
	Iz = m.ExcPending
	if Iz != 0 {
		goto a
	}
	if Iy != 0 {
		goto hg
	}
	qK = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	if qK != ab {
		cY = qK
		goto hf
	}
bb:
	IC = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if IC != 0 {
		c2 = eX
		goto bc
	}
	ID = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+13)) = uint8(ID)
	hY = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	IE = *(*int32)(unsafe.Add(a, uint32(hY)+4))
	if 0 < IE {
		goto hh
	}
	q1 = hY
hi:
	q2 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	q3 = q2 + 3
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = q3
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q2 + 1
	m.StepsLeft = b - 1
	Fn22292(m, j, q1, q3)
	a = m.M
	b = m.StepsLeft
	IO = m.ExcPending
	if IO != 0 {
		goto a
	}
	c2 = eX
bc:
	q6 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if q6 != 0 {
		ab = q6
		eX = c2
		goto he
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = q7 + 3
	q8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if q8 == 0 {
		ib = c2
		ic = q7
		goto a7
	}
	bB = q8
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+12)))
	if IP != 1 {
		goto bd
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	IR = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	q9 = 1
	ra = IQ + IR - q9
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = ra
	IS = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+13)))
	if IS != q9 {
		goto bd
	}
	IT = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	m.StepsLeft = b - 1
	Fn22292(m, j, IT, ra)
	a = m.M
	b = m.StepsLeft
	IU = m.ExcPending
	if IU != 0 {
		goto a
	}
bd:
	rb = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if rb != 0 {
		bB = rb
		goto hj
	}
	IV = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ib = c2
	ic = IV
	goto a7
hg:
	IA = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = IA
	IB = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+12)))
	*(*uint8)(unsafe.Add(a, uint32(ab)+12)) = uint8(IB)
	goto bb
hk:
	q4 = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+12)) = uint8(q4)
	q5 = eX + q4
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = q5
	c2 = q5
	goto bc
hh:
	cZ = 0
	hZ = hY
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = 0
	if cZ < h0 {
		h1 = h0
		goto be
	}
	IF = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	if IF <= cZ {
		h1 = h0
		goto be
	}
	IG = *(*int32)(unsafe.Add(a, uint32(hZ)+12))
	IH = *(*int32)(unsafe.Add(a, uint32(IG+cZ<<2)))
	h1 = IH
be:
	qL = *(*int32)(unsafe.Add(a, uint32(h1)+4))
	if qL == 0 {
		goto Z
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(qL)+4))
	if b8 == 0 {
		goto Z
	}
	II = *(*int32)(unsafe.Add(a, uint32(b8)))
	if II != 2 {
		goto Z
	}
	h2 = b8 + 24
	h3 = 0
	IJ = *(*int32)(unsafe.Add(a, uint32(b8)+32))
	qM = int32(*(*int16)(unsafe.Add(a, uint32(b8)+28)))
	if qM < h3 {
		goto hm
	}
	eY = qM >> 5
hn:
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(h2)+4)))
	if qN&1 != 0 {
		c1 = 255
		goto C
	}
	IK = *(*int32)(unsafe.Add(a, uint32(h2)+8))
	h4 = base.I32_extend16_s(qN)
	if h4 < 0 {
		goto ho
	}
	eZ = h4 >> 5
hp:
	if h3 < eZ {
		goto hq
	}
	h5 = eZ
hr:
	qO = eZ - h5
	if eY < qO {
		goto hs
	}
	qP = qO
ht:
	qQ = 0
	if qQ <= eY {
		goto hu
	}
	c0 = qQ
hv:
	IL = *(*int32)(unsafe.Add(a, uint32(h2)+16))
	qR = 25437912
	m.StepsLeft = b - 1
	e0 = Fn23271(m, 25437912)
	a = m.M
	b = m.StepsLeft
	IM = base.B2i32(c0 < e0)
	h6 = base.B2i32(e0 < c0) - IM
	if c0 < e0 {
		goto hw
	}
	h7 = e0
hx:
	if h7 <= 0 {
		c1 = h6
		goto C
	}
	if h4&2 != 0 {
		goto hy
	}
	qS = IL
hz:
	qT = h5<<1 + qS
	if qT == qR {
		c1 = h6
		goto C
	}
	h8 = qT
	qU = h7 + 1
	h9 = qR
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qV = int32(*(*uint16)(unsafe.Add(a, uint32(h8))))
	qW = int32(*(*uint16)(unsafe.Add(a, uint32(h9))))
	if qV == qW {
		goto hB
	}
	c1 = int32(uint32(qV-qW)>>15) | 1
C:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 25437912
	if base.I32_extend8_s(c1) == 0 {
		goto hk
	}
Z:
	q0 = cZ + 1
	ia = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	IN = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	if q0 < IN {
		cZ = q0
		hZ = ia
		goto hl
	}
	q1 = ia
	goto hi
hm:
	eY = IJ
	goto hn
ho:
	eZ = IK
	goto hp
hq:
	h5 = h3
	goto hr
hs:
	qP = eY
	goto ht
hu:
	c0 = qP
	goto hv
hw:
	h7 = c0
	goto hx
hy:
	qS = b8 + 30
	goto hz
hB:
	qX = 2
	qY = 1
	qZ = qU - qY
	if qY < qZ {
		h8 = h8 + qX
		qU = qZ
		h9 = h9 + qX
		goto hA
	}
	c1 = h6
	goto C
gQ:
	ac = id
	c3 = 1
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rf = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	m.StepsLeft = b - 1
	I4 = Fn22923(m, rf, z+88)
	a = m.M
	b = m.StepsLeft
	I5 = m.ExcPending
	if I5 != 0 {
		goto a
	}
	if I4 == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	rg = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	I6 = m.ExcPending
	if I6 != 0 {
		goto a
	}
	if rg == 0 {
		goto hD
	}
	m.StepsLeft = b - 1
	c4 = Fn22273(m, rg, 3)
	a = m.M
	b = m.StepsLeft
	I8 = m.ExcPending
	if I8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c4)+100)) = 1
	I9 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if I9 == 0 {
		goto hE
	}
	m.StepsLeft = b - 1
	rh = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	Ja = m.ExcPending
	if Ja != 0 {
		goto a
	}
	if rh == 0 {
		goto hF
	}
	m.StepsLeft = b - 1
	b9 = Fn22273(m, rh, 9)
	a = m.M
	b = m.StepsLeft
	Jc = m.ExcPending
	if Jc != 0 {
		goto a
	}
	ri = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(ri)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = ri
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = ac
D:
	m.StepsLeft = b - 1
	Jd = Fn22923(m, rf, z+24)
	a = m.M
	b = m.StepsLeft
	Je = m.ExcPending
	if Je != 0 {
		goto a
	}
	if Jd != 0 {
		goto hG
	}
hH:
	Jn = *(*int32)(unsafe.Add(a, uint32(j)))
	rm = *(*int32)(unsafe.Add(a, uint32(Jn)+116))
	ie = 0
	if c3 < ie {
		e1 = ie
		goto bf
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(rm)+4))
	if Jo <= c3 {
		e1 = ie
		goto bf
	}
	Jp = *(*int32)(unsafe.Add(a, uint32(rm)+12))
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp+c3<<2)))
	e1 = Jq
bf:
	if e1 != 0 {
		ac = e1
		c3 = c3 + 1
		goto hC
	}
	goto gR
hD:
	I7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(I7))) = 7
	goto D
hE:
	*(*int32)(unsafe.Add(a, uint32(c4)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = c4
	goto D
hF:
	Jb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(Jb))) = 7
	goto D
hG:
	m.StepsLeft = b - 1
	rj = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	Jf = m.ExcPending
	if Jf != 0 {
		goto a
	}
	if rj == 0 {
		goto hI
	}
	m.StepsLeft = b - 1
	c5 = Fn22273(m, rj, 3)
	a = m.M
	b = m.StepsLeft
	Jh = m.ExcPending
	if Jh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c5)+100)) = 2
	Ji = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if Ji == 0 {
		goto hJ
	}
	m.StepsLeft = b - 1
	rk = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	Jj = m.ExcPending
	if Jj != 0 {
		goto a
	}
	if rk == 0 {
		goto hK
	}
	m.StepsLeft = b - 1
	ca = Fn22273(m, rk, 9)
	a = m.M
	b = m.StepsLeft
	Jl = m.ExcPending
	if Jl != 0 {
		goto a
	}
	rl = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(rl)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = rl
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ac
aa:
	Jm = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+32)) = uint8(Jm)
	goto hH
hI:
	Jg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(Jg))) = 7
	goto aa
hJ:
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = c5
	goto aa
hK:
	Jk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(Jk))) = 7
	goto aa
dk:
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(o)+120)) = rn
	bm = s
	bn = t
	bo = o
	H = l
	bR = u
	bp = v
	bq = w
	br = x
	bs = y
	gA = rn
	goto O
dl:
	m.StepsLeft = b - 1
	Jy = Fn23369(m, ro, l)
	a = m.M
	b = m.StepsLeft
	Jz = m.ExcPending
	if Jz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Jy
	goto Q
bg:
	Qp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(Qp))) = 7
	m.StepsLeft = b - 1
	Qq = Fn22274(m, tI)
	a = m.M
	b = m.StepsLeft
	Qr = m.ExcPending
	if Qr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, Qq)
	a = m.M
	b = m.StepsLeft
	Qs = m.ExcPending
	if Qs != 0 {
		goto a
	}
	aL = s
	aM = t
	B = o
	C = l
	aN = u
	aO = v
	aP = w
	aQ = x
	aR = y
	goto d
dm:
	m.StepsLeft = b - 1
	a3 = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	JL = m.ExcPending
	if JL != 0 {
		goto a
	}
	if a3 != 0 {
		goto hL
	}
hM:
	m.StepsLeft = b - 1
	rs = Fn21883(m, 120)
	a = m.M
	b = m.StepsLeft
	JO = m.ExcPending
	if JO != 0 {
		goto a
	}
	if rs == 0 {
		goto hN
	}
	m.StepsLeft = b - 1
	e2 = Fn22273(m, rs, 3)
	a = m.M
	b = m.StepsLeft
	JT = m.ExcPending
	if JT != 0 {
		goto a
	}
	if a3 == 0 {
		tI = e2
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = e2
	rt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	JU = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = JU
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(e2)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(rt))) = a3
	goto dn
hL:
	m.StepsLeft = b - 1
	JM = Fn22273(m, a3, 8)
	a = m.M
	b = m.StepsLeft
	JN = m.ExcPending
	if JN != 0 {
		goto a
	}
	goto hM
hN:
	JP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(JP))) = 7
	if a3 == 0 {
		aL = s
		aM = t
		B = o
		C = l
		aN = u
		aO = v
		aP = w
		aQ = x
		aR = y
		goto d
	}
	m.StepsLeft = b - 1
	JQ = Fn22274(m, a3)
	a = m.M
	b = m.StepsLeft
	JR = m.ExcPending
	if JR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn23075(m, JQ)
	a = m.M
	b = m.StepsLeft
	JS = m.ExcPending
	if JS != 0 {
		goto a
	}
	aL = s
	aM = t
	B = o
	C = l
	aN = u
	aO = v
	aP = w
	aQ = x
	aR = y
	goto d
do:
	JW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(JW))) = 7
	aL = s
	aM = t
	B = o
	C = l
	aN = u
	aO = v
	aP = w
	aQ = x
	aR = y
	goto d
dp:
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 0
	tI = bd
	goto bg
dq:
	ih = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if base.B2i32(uint32(ih) <= 6)&(int32(base.Ui32(int32(113))>>(uint(ih)%32))&1) == 0 {
		goto hO
	}
	bC = int32(base.Ui32(int32(48)) >> (uint(ih) % 32))
h:
	Kf = bC & 1
	*(*uint8)(unsafe.Add(a, uint32(aJ)+96)) = uint8(Kf)
	goto dr
hO:
	J4 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	m.StepsLeft = b - 1
	Fn22302(m, d, J4)
	a = m.M
	b = m.StepsLeft
	J5 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	m.StepsLeft = b - 1
	Fn22302(m, d, J5)
	a = m.M
	b = m.StepsLeft
	rx = 1
	J6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	switch J6 - 8 {
	case 0:
		goto hP
	case 1:
		goto hQ
	case 2, 4:
		bC = rx
		goto h
	default:
	}
	bC = 0
	goto h
hP:
	Kb = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(Kb)+96)))
	if Kc == 0 {
		goto hR
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Ke = int32(*(*uint8)(unsafe.Add(a, uint32(Kd)+96)))
	bC = base.B2i32(Ke != 0)
	goto h
hQ:
	J7 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	J8 = int32(*(*uint8)(unsafe.Add(a, uint32(J7)+96)))
	if J8 != 0 {
		bC = rx
		goto h
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Ka = int32(*(*uint8)(unsafe.Add(a, uint32(J9)+96)))
	bC = base.B2i32(Ka != 0)
	goto h
hR:
	bC = 0
	goto h
ds:
	Kq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(Kq)))
	Kr = m.G0
	c6 = Kr - 80
	m.G0 = c6
	Ks = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	cb = Fn23369(m, c6+56, Ks)
	a = m.M
	b = m.StepsLeft
	Kt = m.ExcPending
	if Kt != 0 {
		goto a
	}
	rA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Ku = *(*int32)(unsafe.Add(a, uint32(rA)))
	if 0 < Ku {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn22279(m, rz, cb, 3, rA)
	a = m.M
	b = m.StepsLeft
	Kv = m.ExcPending
	if Kv != 0 {
		goto a
	}
	rB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Kw = *(*int32)(unsafe.Add(a, uint32(rB)))
	if 0 < Kw {
		goto bh
	}
	m.StepsLeft = b - 1
	cc = Fn23369(m, c6+32, rB)
	a = m.M
	b = m.StepsLeft
	Kx = m.ExcPending
	if Kx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn22307(m, d, cc, rz)
	a = m.M
	b = m.StepsLeft
	Ky = m.ExcPending
	if Ky != 0 {
		goto a
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	cd = Fn23369(m, c6+8, Kz)
	a = m.M
	b = m.StepsLeft
	KA = m.ExcPending
	if KA != 0 {
		goto a
	}
	KB = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if 0 < KB {
		goto hS
	}
hT:
	KJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)))
	if 0 < KK {
		goto bi
	}
	KL = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if KL <= 0 {
		goto bi
	}
	c8 = 0
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = 0
	if c8 < ij {
		c9 = ij
		goto bj
	}
	KM = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if KM <= c8 {
		c9 = ij
		goto bj
	}
	KN = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	KO = *(*int32)(unsafe.Add(a, uint32(KN+c8<<2)))
	c9 = KO
bj:
	KP = *(*int32)(unsafe.Add(a, uint32(c9)+116))
	m.StepsLeft = b - 1
	KQ = Fn23387(m, KP, ig)
	a = m.M
	b = m.StepsLeft
	KR = m.ExcPending
	if KR != 0 {
		goto a
	}
	if KQ < 0 {
		goto bk
	}
	KS = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if KS <= 0 {
		goto bk
	}
	da = 0
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = 0
	if da < ik {
		db = ik
		goto bl
	}
	KT = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if KT <= da {
		db = ik
		goto bl
	}
	KU = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	KV = *(*int32)(unsafe.Add(a, uint32(KU+da<<2)))
	db = KV
bl:
	KW = *(*int32)(unsafe.Add(a, uint32(db)))
	if KW != 3 {
		goto bm
	}
	KX = *(*int32)(unsafe.Add(a, uint32(c9)+100))
	KY = *(*int32)(unsafe.Add(a, uint32(db)+100))
	if KX != KY {
		goto bm
	}
	KZ = *(*int32)(unsafe.Add(a, uint32(c9)+116))
	K0 = *(*int32)(unsafe.Add(a, uint32(db)+116))
	m.StepsLeft = b - 1
	Fn22306(m, d, KZ, K0)
	a = m.M
	b = m.StepsLeft
	K1 = m.ExcPending
	if K1 != 0 {
		goto a
	}
bm:
	rD = da + 1
	K2 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if rD < K2 {
		da = rD
		goto hV
	}
bk:
	rE = c8 + 1
	K3 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if rE < K3 {
		c8 = rE
		goto hU
	}
bi:
	m.StepsLeft = b - 1
	K4 = Fn23373(m, cd)
	a = m.M
	b = m.StepsLeft
	K5 = m.ExcPending
	if K5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	K6 = Fn23373(m, cc)
	a = m.M
	b = m.StepsLeft
	K7 = m.ExcPending
	if K7 != 0 {
		goto a
	}
bh:
	m.StepsLeft = b - 1
	K8 = Fn23373(m, cb)
	a = m.M
	b = m.StepsLeft
	K9 = m.ExcPending
	if K9 != 0 {
		goto a
	}
	m.G0 = c6 + 80
	La = *(*int32)(unsafe.Add(a, uint32(d)))
	rF = La
	goto dt
hS:
	c7 = 0
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ii = 0
	if c7 < ii {
		e3 = ii
		goto bn
	}
	KC = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if KC <= c7 {
		e3 = ii
		goto bn
	}
	KD = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	KE = *(*int32)(unsafe.Add(a, uint32(KD+c7<<2)))
	e3 = KE
bn:
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+106)))
	if KF != 0 {
		goto hX
	}
hY:
	rC = c7 + 1
	KI = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if rC < KI {
		c7 = rC
		goto hW
	}
	goto hT
hX:
	KG = *(*int32)(unsafe.Add(a, uint32(e3)+108))
	m.StepsLeft = b - 1
	Fn22306(m, d, cd, KG)
	a = m.M
	b = m.StepsLeft
	KH = m.ExcPending
	if KH != 0 {
		goto a
	}
	goto hY
du:
	Ld = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Le = *(*int32)(unsafe.Add(a, uint32(Ld)))
	if 0 < Le {
		goto bo
	}
	Lf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Lg = *(*int32)(unsafe.Add(a, uint32(Lf)))
	rG = *(*int32)(unsafe.Add(a, uint32(Lg)+8))
	Lh = *(*int32)(unsafe.Add(a, uint32(rG)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(Lh)+108))
	Li = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	if Li <= 0 {
		goto bo
	}
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+8))
	dc = 0
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = 0
	if dc < il {
		dd = il
		goto bp
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	if Lj <= dc {
		dd = il
		goto bp
	}
	Lk = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	Ll = *(*int32)(unsafe.Add(a, uint32(Lk+dc<<2)))
	dd = Ll
bp:
	Lm = *(*int32)(unsafe.Add(a, uint32(dd)))
	if Lm != 3 {
		goto bq
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(dd)+100))
	Lo = *(*int32)(unsafe.Add(a, uint32(rH)+100))
	if Ln != Lo {
		goto bq
	}
	Lp = *(*int32)(unsafe.Add(a, uint32(rH)+116))
	Lq = *(*int32)(unsafe.Add(a, uint32(dd)+116))
	m.StepsLeft = b - 1
	Fn22306(m, d, Lp, Lq)
	a = m.M
	b = m.StepsLeft
	Lr = m.ExcPending
	if Lr != 0 {
		goto a
	}
bq:
	rI = dc + 1
	Ls = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	if rI < Ls {
		dc = rI
		goto hZ
	}
bo:
	goto dv
u:
	iw = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if iw != 0 {
		goto h0
	}
h1:
	ix = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ix != 0 {
		goto h2
	}
h3:
	iy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if iy != 0 {
		goto h4
	}
h5:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(J)+20)) = 0
	m.StepsLeft = b - 1
	Fn23075(m, J)
	a = m.M
	b = m.StepsLeft
	Nm = m.ExcPending
	if Nm != 0 {
		goto a
	}
	aq = dj
	ar = dk
	h = dl
	as = dm
	at = dn
	au = do
	av = dp
	aw = dq
	ax = dr
	ay = ds
	goto g
i:
	it = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if it != 0 {
		goto h6
	}
h7:
	iu = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if iu != 0 {
		goto h8
	}
h9:
	iv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if iv != 0 {
		goto ia
	}
ib:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+20)) = 0
	m.StepsLeft = b - 1
	Fn23075(m, K)
	a = m.M
	b = m.StepsLeft
	Nc = m.ExcPending
	if Nc != 0 {
		goto a
	}
	dj = s
	dk = t
	dl = d
	dm = o
	dn = l
	do = u
	dp = v
	dq = w
	dr = x
	ds = y
	goto u
dw:
	lw = 0
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = lw
	Lz = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(Lz)
	*(*int64)(unsafe.Add(a, uint32(J)+12)) = lw
	*(*int64)(unsafe.Add(a, uint32(J)+20)) = lw
	m.StepsLeft = b - 1
	rJ = Fn21883(m, 20)
	a = m.M
	b = m.StepsLeft
	LA = m.ExcPending
	if LA != 0 {
		goto a
	}
	if rJ != 0 {
		goto ic
	}
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = rL
	LE = *(*int32)(unsafe.Add(a, uint32(de)))
	if rL < LE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = 7
ab:
	m.StepsLeft = b - 1
	rM = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	LF = m.ExcPending
	if LF != 0 {
		goto a
	}
	if rM == 0 {
		goto id
	}
	LH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	LI = Fn23369(m, rM, LH)
	a = m.M
	b = m.StepsLeft
	LJ = m.ExcPending
	if LJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = LI
	rN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	LK = *(*int32)(unsafe.Add(a, uint32(rN)))
	if 0 < LK {
		dj = s
		dk = t
		dl = d
		dm = o
		dn = l
		do = u
		dp = v
		dq = w
		dr = x
		ds = y
		goto u
	}
	LL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn23378(m, LL, J, rN)
	a = m.M
	b = m.StepsLeft
	LM = m.ExcPending
	if LM != 0 {
		goto a
	}
	LN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	LO = *(*int32)(unsafe.Add(a, uint32(LN)))
	if 0 < LO {
		dj = s
		dk = t
		dl = d
		dm = o
		dn = l
		do = u
		dp = v
		dq = w
		dr = x
		ds = y
		goto u
	}
	m.StepsLeft = b - 1
	K = Fn21883(m, 28)
	a = m.M
	b = m.StepsLeft
	LP = m.ExcPending
	if LP != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if K == 0 {
		goto ie
	}
	lx = 0
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = lx
	LQ = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(LQ)
	*(*int64)(unsafe.Add(a, uint32(K)+12)) = lx
	*(*int64)(unsafe.Add(a, uint32(K)+20)) = lx
	m.StepsLeft = b - 1
	rO = Fn21883(m, 20)
	a = m.M
	b = m.StepsLeft
	LR = m.ExcPending
	if LR != 0 {
		goto a
	}
	if rO != 0 {
		goto ig
	}
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = rR
	LV = *(*int32)(unsafe.Add(a, uint32(df)))
	if rR < LV {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = 7
ac:
	LW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	LX = *(*int32)(unsafe.Add(a, uint32(LW)))
	if 0 < LX {
		goto i
	}
	m.StepsLeft = b - 1
	rS = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	LY = m.ExcPending
	if LY != 0 {
		goto a
	}
	rT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rS == 0 {
		goto ih
	}
	m.StepsLeft = b - 1
	rU = Fn23369(m, rS, rT)
	a = m.M
	b = m.StepsLeft
	LZ = m.ExcPending
	if LZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = rU
	L0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L2 = *(*int32)(unsafe.Add(a, uint32(L0)))
	if 0 < L2 {
		goto i
	}
	L9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ma = *(*int32)(unsafe.Add(a, uint32(L9)))
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+108))
	m.StepsLeft = b - 1
	Fn22306(m, d, rU, Mb)
	a = m.M
	b = m.StepsLeft
	Mc = m.ExcPending
	if Mc != 0 {
		goto a
	}
	Md = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Me = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.StepsLeft = b - 1
	Fn23378(m, Md, K, Me)
	a = m.M
	b = m.StepsLeft
	Mf = m.ExcPending
	if Mf != 0 {
		goto a
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Mh = *(*int32)(unsafe.Add(a, uint32(Mg)))
	if 0 < Mh {
		goto i
	}
	rV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Mi = *(*int32)(unsafe.Add(a, uint32(rV)+4))
	if Mi < 2 {
		aq = s
		ar = t
		h = d
		as = o
		at = l
		au = u
		av = v
		aw = w
		ax = x
		ay = y
		goto g
	}
	e5 = rV
	ce = 1
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = 0
	if ce < im {
		bE = im
		goto bs
	}
	Mj = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	if Mj <= ce {
		bE = im
		goto bs
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk+ce<<2)))
	bE = Ml
bs:
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if Mm != 0 {
		goto ii
	}
	Mo = 1
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(Mo)
	if base.B2i32(bD < 2) == 0 {
		goto ij
	}
ik:
	se = 1
	sf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	M2 = *(*int32)(unsafe.Add(a, uint32(sf)+4))
	if se < M2 {
		e5 = sf
		ce = se
		goto br
	}
	aq = s
	ar = t
	h = d
	as = o
	at = l
	au = u
	av = v
	aw = w
	ax = x
	ay = y
	goto g
ic:
	m.StepsLeft = b - 1
	rK = Fn23395(m, rJ, bD, de)
	a = m.M
	b = m.StepsLeft
	LB = m.ExcPending
	if LB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = rK
	LC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 0 < LC {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn23398(m, rK, bD)
	a = m.M
	b = m.StepsLeft
	LD = m.ExcPending
	if LD != 0 {
		goto a
	}
	goto ab
id:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 0
	LG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(LG))) = 7
	dj = s
	dk = t
	dl = d
	dm = o
	dn = l
	do = u
	dp = v
	dq = w
	dr = x
	ds = y
	goto u
ie:
	*(*int32)(unsafe.Add(a, uint32(df))) = 7
	dj = s
	dk = t
	dl = d
	dm = o
	dn = l
	do = u
	dp = v
	dq = w
	dr = x
	ds = y
	goto u
ig:
	rP = bD - 1 + 1
	m.StepsLeft = b - 1
	rQ = Fn23395(m, rO, rP, df)
	a = m.M
	b = m.StepsLeft
	LS = m.ExcPending
	if LS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = rQ
	LT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 0 < LT {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn23398(m, rQ, rP)
	a = m.M
	b = m.StepsLeft
	LU = m.ExcPending
	if LU != 0 {
		goto a
	}
	goto ac
ih:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(rT))) = 7
	goto i
ii:
	rW = ce + 1
	rX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Mn = *(*int32)(unsafe.Add(a, uint32(rX)+4))
	if Mn <= rW {
		aq = s
		ar = t
		h = d
		as = o
		at = l
		au = u
		av = v
		aw = w
		ax = x
		ay = y
		goto g
	}
	e5 = rX
	ce = rW
	goto br
ij:
	cf = 1
il:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rY = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	Mp = *(*int32)(unsafe.Add(a, uint32(rY)+4))
	if Mp <= 0 {
		goto E
	}
	rZ = 0
	in = rY
	dg = rZ
	dh = rZ
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = 0
	if dg < io {
		di = io
		goto bt
	}
	Mq = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if Mq <= dg {
		di = io
		goto bt
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(in)+12))
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr+dg<<2)))
	di = Ms
bt:
	Mt = *(*int32)(unsafe.Add(a, uint32(di)))
	if Mt != 3 {
		be = dh
		goto bu
	}
	Mu = *(*int32)(unsafe.Add(a, uint32(di)+100))
	if Mu != cf {
		be = dh
		goto bu
	}
	if dh == 0 {
		goto in
	}
	ip = dh
io:
	My = *(*int32)(unsafe.Add(a, uint32(di)+116))
	m.StepsLeft = b - 1
	Fn22306(m, d, ip, My)
	a = m.M
	b = m.StepsLeft
	Mz = m.ExcPending
	if Mz != 0 {
		goto a
	}
	be = ip
bu:
	r2 = dg + 1
	r3 = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	MA = *(*int32)(unsafe.Add(a, uint32(r3)+4))
	if r2 < MA {
		in = r3
		dg = r2
		dh = be
		goto im
	}
	if be == 0 {
		goto E
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	MB = *(*int32)(unsafe.Add(a, uint32(r4)+4))
	if 0 < MB {
		goto ip
	}
iq:
	m.StepsLeft = b - 1
	a4 = Fn21883(m, 28)
	a = m.M
	b = m.StepsLeft
	MJ = m.ExcPending
	if MJ != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 != 0 {
		goto ir
	}
is:
	*(*int32)(unsafe.Add(a, uint32(e6))) = 7
ad:
	sa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	MQ = *(*int32)(unsafe.Add(a, uint32(sa)))
	if 0 < MQ {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = be
	MR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn23378(m, MR, a4, sa)
	a = m.M
	b = m.StepsLeft
	MS = m.ExcPending
	if MS != 0 {
		goto a
	}
	MT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	MU = *(*int32)(unsafe.Add(a, uint32(MT)))
	if 0 < MU {
		aq = s
		ar = t
		h = d
		as = o
		at = l
		au = u
		av = v
		aw = w
		ax = x
		ay = y
		goto g
	}
	MV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	MW = *(*int32)(unsafe.Add(a, uint32(MV)+4))
	sb = MW - 1
it:
	sc = *(*int32)(unsafe.Add(a, uint32(bE)+24))
	if cf < 0 {
		goto E
	}
	M0 = *(*int32)(unsafe.Add(a, uint32(sc)+4))
	if M0 <= cf {
		goto E
	}
	M1 = *(*int32)(unsafe.Add(a, uint32(sc)+16))
	*(*int32)(unsafe.Add(a, uint32(M1+cf<<2))) = sb
E:
	sd = cf + 1
	if sd != bD {
		cf = sd
		goto il
	}
	goto ik
iu:
	MX = *(*int32)(unsafe.Add(a, uint32(be)))
	MY = *(*int32)(unsafe.Add(a, uint32(MX)+4))
	m.StepsLeft = b - 1
	m.T0[MY].(func(*base.Module, int32))(m, be)
	a = m.M
	b = m.StepsLeft
	MZ = m.ExcPending
	if MZ != 0 {
		goto a
	}
	sb = cg
	goto it
iv:
	*(*int32)(unsafe.Add(a, uint32(r1))) = 7
	goto i
in:
	m.StepsLeft = b - 1
	r0 = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	Mv = m.ExcPending
	if Mv != 0 {
		goto a
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r0 == 0 {
		goto iv
	}
	m.StepsLeft = b - 1
	Mw = Fn23369(m, r0, r1)
	a = m.M
	b = m.StepsLeft
	Mx = m.ExcPending
	if Mx != 0 {
		goto a
	}
	ip = Mw
	goto io
ip:
	iq = r4
	cg = 0
iw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = 0
	if cg < ir {
		is = ir
		goto bv
	}
	MC = *(*int32)(unsafe.Add(a, uint32(iq)+4))
	if MC <= cg {
		is = ir
		goto bv
	}
	MD = *(*int32)(unsafe.Add(a, uint32(iq)+12))
	ME = *(*int32)(unsafe.Add(a, uint32(MD+cg<<2)))
	is = ME
bv:
	MF = *(*int32)(unsafe.Add(a, uint32(is)+20))
	m.StepsLeft = b - 1
	MG = Fn23388(m, be, MF)
	a = m.M
	b = m.StepsLeft
	MH = m.ExcPending
	if MH != 0 {
		goto a
	}
	if MG != 0 {
		goto iu
	}
	r5 = cg + 1
	r6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	MI = *(*int32)(unsafe.Add(a, uint32(r6)+4))
	if r5 < MI {
		iq = r6
		cg = r5
		goto iw
	}
	goto iq
ir:
	ly = 0
	*(*int64)(unsafe.Add(a, uint32(a4)+4)) = ly
	MK = 0
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(MK)
	*(*int64)(unsafe.Add(a, uint32(a4)+12)) = ly
	*(*int64)(unsafe.Add(a, uint32(a4)+20)) = ly
	m.StepsLeft = b - 1
	r7 = Fn21883(m, 20)
	a = m.M
	b = m.StepsLeft
	ML = m.ExcPending
	if ML != 0 {
		goto a
	}
	if r7 != 0 {
		goto ix
	}
	r9 = 0
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = r9
	MP = *(*int32)(unsafe.Add(a, uint32(e6)))
	if r9 < MP {
		goto ad
	}
	goto is
ix:
	m.StepsLeft = b - 1
	r8 = Fn23395(m, r7, bD, e6)
	a = m.M
	b = m.StepsLeft
	MM = m.ExcPending
	if MM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = r8
	MN = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 0 < MN {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn23398(m, r8, bD)
	a = m.M
	b = m.StepsLeft
	MO = m.ExcPending
	if MO != 0 {
		goto a
	}
	goto ad
h6:
	M3 = *(*int32)(unsafe.Add(a, uint32(it)))
	M4 = *(*int32)(unsafe.Add(a, uint32(M3)+4))
	m.StepsLeft = b - 1
	m.T0[M4].(func(*base.Module, int32))(m, it)
	a = m.M
	b = m.StepsLeft
	M5 = m.ExcPending
	if M5 != 0 {
		goto a
	}
	goto h7
h8:
	M6 = *(*int32)(unsafe.Add(a, uint32(iu)))
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)+4))
	m.StepsLeft = b - 1
	m.T0[M7].(func(*base.Module, int32))(m, iu)
	a = m.M
	b = m.StepsLeft
	M8 = m.ExcPending
	if M8 != 0 {
		goto a
	}
	goto h9
ia:
	M9 = *(*int32)(unsafe.Add(a, uint32(iv)))
	Na = *(*int32)(unsafe.Add(a, uint32(M9)+4))
	m.StepsLeft = b - 1
	m.T0[Na].(func(*base.Module, int32))(m, iv)
	a = m.M
	b = m.StepsLeft
	Nb = m.ExcPending
	if Nb != 0 {
		goto a
	}
	goto ib
h0:
	Nd = *(*int32)(unsafe.Add(a, uint32(iw)))
	Ne = *(*int32)(unsafe.Add(a, uint32(Nd)+4))
	m.StepsLeft = b - 1
	m.T0[Ne].(func(*base.Module, int32))(m, iw)
	a = m.M
	b = m.StepsLeft
	Nf = m.ExcPending
	if Nf != 0 {
		goto a
	}
	goto h1
h2:
	Ng = *(*int32)(unsafe.Add(a, uint32(ix)))
	Nh = *(*int32)(unsafe.Add(a, uint32(Ng)+4))
	m.StepsLeft = b - 1
	m.T0[Nh].(func(*base.Module, int32))(m, ix)
	a = m.M
	b = m.StepsLeft
	Ni = m.ExcPending
	if Ni != 0 {
		goto a
	}
	goto h3
h4:
	Nj = *(*int32)(unsafe.Add(a, uint32(iy)))
	Nk = *(*int32)(unsafe.Add(a, uint32(Nj)+4))
	m.StepsLeft = b - 1
	m.T0[Nk].(func(*base.Module, int32))(m, iy)
	a = m.M
	b = m.StepsLeft
	Nl = m.ExcPending
	if Nl != 0 {
		goto a
	}
	goto h5
dx:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	No = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(No))) = 7
	goto R
dz:
	iD = 0
	iE = *(*int32)(unsafe.Add(a, uint32(e8)+100))
	if iE < iD {
		e9 = iD
		goto bw
	}
	sl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	NJ = *(*int32)(unsafe.Add(a, uint32(sl)+4))
	if NJ <= iE {
		e9 = iD
		goto bw
	}
	NK = *(*int32)(unsafe.Add(a, uint32(sl)+16))
	NL = *(*int32)(unsafe.Add(a, uint32(NK+iE<<2)))
	e9 = NL
bw:
	if du != 0 {
		goto iy
	}
	sm = e9
iz:
	if e9 != 0 {
		goto iA
	}
	iF = du
iB:
	sn = 1
	so = bF + sn
	iG = *(*int32)(unsafe.Add(a, uint32(ch)+20))
	sp = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	if so < sp {
		bF = so
		e7 = iG
		du = iF
		sk = sn
		goto aB
	}
	ss = iG
	iI = iF
	st = sp
	goto dA
iy:
	sm = du
	goto iz
iA:
	iF = sm
	goto iB
dB:
	NM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	su = NM + 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = su
	sv = su
	goto dC
dE:
	sw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	iL = *(*int32)(unsafe.Add(a, uint32(fa)+100))
	if iL < 0 {
		goto bx
	}
	NR = *(*int32)(unsafe.Add(a, uint32(sw)+4))
	if NR <= iL {
		goto bx
	}
	NS = *(*int32)(unsafe.Add(a, uint32(sw)+16))
	*(*int32)(unsafe.Add(a, uint32(NS+iL<<2))) = sv
bx:
	goto dF
dG:
	m.StepsLeft = b - 1
	ci = Fn23369(m, iM+8, sC)
	a = m.M
	b = m.StepsLeft
	NX = m.ExcPending
	if NX != 0 {
		goto a
	}
	sD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	NY = *(*int32)(unsafe.Add(a, uint32(sD)))
	if 0 < NY {
		goto ae
	}
	NZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)))
	m.StepsLeft = b - 1
	Fn22279(m, N0, ci, 6, sD)
	a = m.M
	b = m.StepsLeft
	N1 = m.ExcPending
	if N1 != 0 {
		goto a
	}
	N2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	N3 = *(*int32)(unsafe.Add(a, uint32(N2)))
	if 0 < N3 {
		goto ae
	}
	N4 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if N4 <= 0 {
		goto ae
	}
	dw = sB
iC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = 0
	if dw < iN {
		dx = iN
		goto by
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if N5 <= dw {
		dx = iN
		goto by
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	N7 = *(*int32)(unsafe.Add(a, uint32(N6+dw<<2)))
	dx = N7
by:
	sE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N8 = *(*int32)(unsafe.Add(a, uint32(sE)+4))
	if 0 < N8 {
		goto iD
	}
iE:
	sM = dw + 1
	Ol = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if sM < Ol {
		dw = sM
		goto iC
	}
ae:
	m.StepsLeft = b - 1
	Om = Fn23373(m, ci)
	a = m.M
	b = m.StepsLeft
	On = m.ExcPending
	if On != 0 {
		goto a
	}
	goto dH
iD:
	iO = sE
	dy = 0
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iP = 0
	if dy < iP {
		cj = iP
		goto bz
	}
	N9 = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	if N9 <= dy {
		cj = iP
		goto bz
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(iO)+12))
	Ob = *(*int32)(unsafe.Add(a, uint32(Oa+dy<<2)))
	cj = Ob
bz:
	Oc = *(*int32)(unsafe.Add(a, uint32(cj)+20))
	m.StepsLeft = b - 1
	Od = Fn23387(m, Oc, dx)
	a = m.M
	b = m.StepsLeft
	Oe = m.ExcPending
	if Oe != 0 {
		goto a
	}
	if Od < 0 {
		goto af
	}
	sF = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if sF == 0 {
		goto iG
	}
	sI = sF
iH:
	if sI != 1 {
		goto af
	}
	fb = *(*int32)(unsafe.Add(a, uint32(dx)+100))
	if fb == 0 {
		goto af
	}
	iS = 0
	if fb < iS {
		iT = iS
		goto bA
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Oh = *(*int32)(unsafe.Add(a, uint32(sJ)+4))
	if Oh <= fb {
		iT = iS
		goto bA
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(sJ)+16))
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi+fb<<2)))
	iT = Oj
bA:
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = iT
af:
	sK = dy + 1
	sL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Ok = *(*int32)(unsafe.Add(a, uint32(sL)+4))
	if sK < Ok {
		iO = sL
		dy = sK
		goto iF
	}
	goto iE
iG:
	iQ = *(*int32)(unsafe.Add(a, uint32(dx)+100))
	if iQ < 0 {
		goto bB
	}
	sG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Of = *(*int32)(unsafe.Add(a, uint32(sG)+4))
	if Of <= iQ {
		goto bB
	}
	Og = *(*int32)(unsafe.Add(a, uint32(sG)+16))
	sH = *(*int32)(unsafe.Add(a, uint32(Og+iQ<<2)))
	if sH != 0 {
		iR = sH
		goto iI
	}
bB:
	iR = 1
iI:
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = iR
	sI = iR
	goto iH
dI:
	m.StepsLeft = b - 1
	ck = Fn23369(m, iU+8, sP)
	a = m.M
	b = m.StepsLeft
	Oq = m.ExcPending
	if Oq != 0 {
		goto a
	}
	Or = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Os = *(*int32)(unsafe.Add(a, uint32(Or)))
	Ot = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.StepsLeft = b - 1
	Fn22279(m, Os, ck, 4, Ot)
	a = m.M
	b = m.StepsLeft
	Ou = m.ExcPending
	if Ou != 0 {
		goto a
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)))
	if 0 < Ow {
		goto bC
	}
	Ox = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if Ox <= 0 {
		goto bC
	}
	dz = sO
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = 0
	if dz < iV {
		fc = iV
		goto bD
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if Oy <= dz {
		fc = iV
		goto bD
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	OA = *(*int32)(unsafe.Add(a, uint32(Oz+dz<<2)))
	fc = OA
bD:
	sQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	OB = *(*int32)(unsafe.Add(a, uint32(sQ)+4))
	if 0 < OB {
		goto iK
	}
iL:
	sU = dz + 1
	OM = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if sU < OM {
		dz = sU
		goto iJ
	}
bC:
	m.StepsLeft = b - 1
	ON = Fn23373(m, ck)
	a = m.M
	b = m.StepsLeft
	OO = m.ExcPending
	if OO != 0 {
		goto a
	}
	goto dJ
iK:
	dA = 0
	iW = sQ
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = 0
	if dA < iX {
		fd = iX
		goto bE
	}
	OC = *(*int32)(unsafe.Add(a, uint32(iW)+4))
	if OC <= dA {
		fd = iX
		goto bE
	}
	OD = *(*int32)(unsafe.Add(a, uint32(iW)+12))
	OE = *(*int32)(unsafe.Add(a, uint32(OD+dA<<2)))
	fd = OE
bE:
	OF = *(*int32)(unsafe.Add(a, uint32(fd)+20))
	m.StepsLeft = b - 1
	OG = Fn23387(m, OF, fc)
	a = m.M
	b = m.StepsLeft
	OH = m.ExcPending
	if OH != 0 {
		goto a
	}
	if 0 <= OG {
		goto iN
	}
iO:
	sS = dA + 1
	sT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	OL = *(*int32)(unsafe.Add(a, uint32(sT)+4))
	if sS < OL {
		dA = sS
		iW = sT
		goto iM
	}
	goto iL
iN:
	iY = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(fc)+100))
	if iZ < iY {
		i0 = iY
		goto bF
	}
	sR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	OI = *(*int32)(unsafe.Add(a, uint32(sR)+4))
	if OI <= iZ {
		i0 = iY
		goto bF
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(sR)+16))
	OK = *(*int32)(unsafe.Add(a, uint32(OJ+iZ<<2)))
	i0 = OK
bF:
	*(*int32)(unsafe.Add(a, uint32(fd)+8)) = i0
	goto iO
dK:
	m.StepsLeft = b - 1
	cl = Fn23369(m, bG+8, sW)
	a = m.M
	b = m.StepsLeft
	OR = m.ExcPending
	if OR != 0 {
		goto a
	}
	sX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	OS = *(*int32)(unsafe.Add(a, uint32(sX)))
	if 0 < OS {
		fl = aq
		fm = ar
		fn = h
		fo = cl
		fp = as
		fq = bG
		fr = at
		fs = au
		ft = av
		fu = aw
		fv = ax
		fw = ay
		goto ag
	}
	OT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	OU = *(*int32)(unsafe.Add(a, uint32(OT)))
	m.StepsLeft = b - 1
	Fn22279(m, OU, cl, 5, sX)
	a = m.M
	b = m.StepsLeft
	OV = m.ExcPending
	if OV != 0 {
		goto a
	}
	OW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	OX = *(*int32)(unsafe.Add(a, uint32(OW)))
	if 0 < OX {
		fl = aq
		fm = ar
		fn = h
		fo = cl
		fp = as
		fq = bG
		fr = at
		fs = au
		ft = av
		fu = aw
		fv = ax
		fw = ay
		goto ag
	}
	OY = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if OY <= 0 {
		fl = aq
		fm = ar
		fn = h
		fo = cl
		fp = as
		fq = bG
		fr = at
		fs = au
		ft = av
		fu = aw
		fv = ax
		fw = ay
		goto ag
	}
	OZ = aq
	O0 = ar
	cm = h
	dB = 0
	fe = cl
	O1 = as
	O2 = bG
	O3 = at
	O4 = au
	O5 = av
	O6 = aw
	O7 = ax
	O8 = ay
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = 0
	if dB < i1 {
		ff = i1
		goto bG
	}
	O9 = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if O9 <= dB {
		ff = i1
		goto bG
	}
	Pa = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	Pb = *(*int32)(unsafe.Add(a, uint32(Pa+dB<<2)))
	ff = Pb
bG:
	sY = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	Pc = *(*int32)(unsafe.Add(a, uint32(sY)+4))
	if 0 < Pc {
		goto iQ
	}
iR:
	ti = dB + 1
	PB = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	if ti < PB {
		dB = ti
		goto iP
	}
	fl = OZ
	fm = O0
	fn = cm
	fo = fe
	fp = O1
	fq = O2
	fr = O3
	fs = O4
	ft = O5
	fu = O6
	fv = O7
	fw = O8
ag:
	m.StepsLeft = b - 1
	PC = Fn23373(m, fo)
	a = m.M
	b = m.StepsLeft
	PD = m.ExcPending
	if PD != 0 {
		goto a
	}
	tj = fl
	tk = fm
	T = fn
	tl = fp
	tm = fq
	tn = fr
	to = fs
	tp = ft
	tq = fu
	tr = fv
	ts = fw
	goto dL
iQ:
	i2 = sY
	dC = 0
iS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = 0
	if dC < i3 {
		fg = i3
		goto bH
	}
	Pd = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	if Pd <= dC {
		fg = i3
		goto bH
	}
	Pe = *(*int32)(unsafe.Add(a, uint32(i2)+12))
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe+dC<<2)))
	fg = Pf
bH:
	Pg = *(*int32)(unsafe.Add(a, uint32(fg)+20))
	m.StepsLeft = b - 1
	Ph = Fn23387(m, Pg, ff)
	a = m.M
	b = m.StepsLeft
	Pi = m.ExcPending
	if Pi != 0 {
		goto a
	}
	if 0 <= Ph {
		goto iT
	}
iU:
	tg = dC + 1
	th = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	PA = *(*int32)(unsafe.Add(a, uint32(th)+4))
	if tg < PA {
		i2 = th
		dC = tg
		goto iS
	}
	goto iR
iT:
	i4 = *(*int32)(unsafe.Add(a, uint32(ff)+100))
	i5 = fg + 12
	sZ = *(*int32)(unsafe.Add(a, uint32(i5)))
	if sZ == 0 {
		goto iV
	}
	S = sZ
iW:
	i6 = 0
	s2 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	Pm = *(*int32)(unsafe.Add(a, uint32(s2)))
	if i6 < Pm {
		goto e
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if 0 < i7 {
		goto iX
	}
	co = i6
	dD = s2
iY:
	Pr = *(*int32)(unsafe.Add(a, uint32(dD)))
	if Pr <= 0 {
		goto iZ
	}
e:
	goto iU
iV:
	m.StepsLeft = b - 1
	s0 = Fn21883(m, 24)
	a = m.M
	b = m.StepsLeft
	Pj = m.ExcPending
	if Pj != 0 {
		goto a
	}
	if s0 == 0 {
		goto i0
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	m.StepsLeft = b - 1
	s1 = Fn23369(m, s0, Pk)
	a = m.M
	b = m.StepsLeft
	Pl = m.ExcPending
	if Pl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i5))) = s1
	S = s1
	goto iW
i0:
	*(*int32)(unsafe.Add(a, uint32(i5))) = 0
	goto e
iX:
	cn = i6
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = 0
	if cn < fh {
		fi = fh
		goto bI
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if Pn <= cn {
		fi = fh
		goto bI
	}
	Po = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Pp = *(*int32)(unsafe.Add(a, uint32(Po+cn<<2)))
	fi = Pp
bI:
	if i4 < fi {
		goto i2
	}
	s3 = fh
i3:
	if fi == i4 {
		goto i4
	}
	i8 = s3
i5:
	if i8 != 0 {
		goto i6
	}
	s4 = cn + 1
	if i7 != s4 {
		cn = s4
		goto i1
	}
	s5 = i7
i7:
	Pq = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	co = s5
	dD = Pq
	goto iY
i2:
	s3 = 2
	goto i3
i4:
	i8 = 1
	goto i5
i6:
	if i8 == 2 {
		s5 = cn
		goto i7
	}
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(dD))) = 1
	goto e
iZ:
	fj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if fj <= -2 {
		goto ah
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if i9 <= fj {
		goto i8
	}
	dE = fj
i9:
	ta = 0
	if base.B2i32(co < ta)|base.B2i32(dE < co) == ta {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = 1
	goto e
i8:
	if 1073741824 <= i9 {
		goto ah
	}
	s6 = 1
	s7 = i9 << (uint(s6) % 32)
	s8 = fj + s6
	if s8 < s7 {
		goto jb
	}
	fk = s8
jc:
	if 536870912 <= uint32(fk) {
		goto ah
	}
	Ps = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	s9 = Fn21884(m, Ps, fk<<2)
	a = m.M
	b = m.StepsLeft
	Pt = m.ExcPending
	if Pt != 0 {
		goto a
	}
	if s9 == 0 {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = s9
	Pu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dE = Pu
	goto i9
jb:
	fk = s7
	goto jc
jd:
	*(*int32)(unsafe.Add(a, uint32(dD))) = 7
	goto e
ja:
	if co < dE {
		goto je
	}
jf:
	tf = co << 2
	Px = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(tf+Px))) = 0
	Py = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(Py+tf))) = i4
	Pz = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Pz + 1
	goto e
je:
	ja = dE << 2
	tb = dE
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Pv = *(*int32)(unsafe.Add(a, uint32(S)+12))
	tc = Pv + ja
	td = 4
	Pw = *(*int32)(unsafe.Add(a, uint32(tc-td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = Pw
	te = tb - 1
	if uint32(co) < uint32(te) {
		ja = ja - td
		tb = te
		goto jg
	}
	goto jf
dM:
	PG = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	Fn23380(m, tu, 1, PG)
	a = m.M
	b = m.StepsLeft
	PH = m.ExcPending
	if PH != 0 {
		goto a
	}
	PI = *(*int32)(unsafe.Add(a, uint32(T)))
	PJ = *(*int32)(unsafe.Add(a, uint32(PI)+124))
	PK = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	Fn23380(m, PJ, 0, PK)
	a = m.M
	b = m.StepsLeft
	PL = m.ExcPending
	if PL != 0 {
		goto a
	}
	goto dN
dO:
	jb = tv
	dF = tt
jh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = 0
	if dF < jc {
		bf = jc
		goto bJ
	}
	PN = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	if PN <= dF {
		bf = jc
		goto bJ
	}
	PO = *(*int32)(unsafe.Add(a, uint32(jb)+12))
	PP = *(*int32)(unsafe.Add(a, uint32(PO+dF<<2)))
	bf = PP
bJ:
	az = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if az == 0 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = -1
	PQ = *(*int32)(unsafe.Add(a, uint32(T)))
	tw = *(*int32)(unsafe.Add(a, uint32(PQ)+124))
	PR = *(*int32)(unsafe.Add(a, uint32(tw)+4))
	if 0 < PR {
		goto jj
	}
jk:
	Qa = *(*int32)(unsafe.Add(a, uint32(T)))
	tE = *(*int32)(unsafe.Add(a, uint32(Qa)+124))
	Qb = *(*int32)(unsafe.Add(a, uint32(tE)+4))
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = Qb
	Qc = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Qd = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	Fn23380(m, tE, Qc, Qd)
	a = m.M
	b = m.StepsLeft
	Qe = m.ExcPending
	if Qe != 0 {
		goto a
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if Qf <= 0 {
		goto ai
	}
	dG = 0
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qg = *(*int32)(unsafe.Add(a, uint32(T)))
	Qh = *(*int32)(unsafe.Add(a, uint32(Qg)+124))
	js = 0
	if dG < js {
		jt = js
		goto bK
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if Qi <= dG {
		jt = js
		goto bK
	}
	Qj = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Qk = *(*int32)(unsafe.Add(a, uint32(Qj+dG<<2)))
	jt = Qk
bK:
	Ql = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	Fn23380(m, Qh, jt, Ql)
	a = m.M
	b = m.StepsLeft
	Qm = m.ExcPending
	if Qm != 0 {
		goto a
	}
	tF = dG + 1
	Qn = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if tF < Qn {
		dG = tF
		goto jl
	}
ai:
	tG = dF + 1
	tH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Qo = *(*int32)(unsafe.Add(a, uint32(tH)+4))
	if tG < Qo {
		jb = tH
		dF = tG
		goto jh
	}
	goto dP
ji:
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = 0
	goto ai
jj:
	jd = tw
	aK = 0
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tx = aK + 1
	je = 0
	if aK < je {
		jf = je
		goto bL
	}
	PS = *(*int32)(unsafe.Add(a, uint32(jd)+4))
	if PS <= aK {
		jf = je
		goto bL
	}
	PT = *(*int32)(unsafe.Add(a, uint32(jd)+12))
	PU = *(*int32)(unsafe.Add(a, uint32(PT+aK<<2)))
	jf = PU
bL:
	PV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	PW = *(*int32)(unsafe.Add(a, uint32(T)))
	ty = *(*int32)(unsafe.Add(a, uint32(PW)+124))
	jg = 0
	if aK < jg {
		jh = jg
		goto bM
	}
	PX = *(*int32)(unsafe.Add(a, uint32(ty)+4))
	if PX <= aK {
		jh = jg
		goto bM
	}
	PY = *(*int32)(unsafe.Add(a, uint32(ty)+12))
	PZ = *(*int32)(unsafe.Add(a, uint32(PY+aK<<2)))
	jh = PZ
bM:
	if PV != jh {
		goto bN
	}
	ji = 0
	tz = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if tz <= ji {
		jq = ji
		jr = tz
		goto bO
	}
	bH = ji
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = 0
	if bH < jj {
		jk = jj
		goto bP
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if P0 <= bH {
		jk = jj
		goto bP
	}
	P1 = *(*int32)(unsafe.Add(a, uint32(az)+12))
	P2 = *(*int32)(unsafe.Add(a, uint32(P1+bH<<2)))
	jk = P2
bP:
	P3 = *(*int32)(unsafe.Add(a, uint32(T)))
	tA = *(*int32)(unsafe.Add(a, uint32(P3)+124))
	jl = bH + tx
	jm = 0
	if jl < jm {
		jn = jm
		goto bQ
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(tA)+4))
	if P4 <= jl {
		jn = jm
		goto bQ
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(tA)+12))
	P6 = *(*int32)(unsafe.Add(a, uint32(P5+jl<<2)))
	jn = P6
bQ:
	jo = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if jk != jn {
		jq = bH
		jr = jo
		goto bO
	}
	jp = bH + 1
	if jp < jo {
		bH = jp
		goto jn
	}
	jq = jp
	jr = jo
bO:
	if jq != jr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+16)) = aK
	tD = aK
jo:
	if tD != -1 {
		goto ai
	}
	goto jk
jp:
	P9 = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	tD = P9
	goto jo
bN:
	tB = tx + jf
	P7 = *(*int32)(unsafe.Add(a, uint32(T)))
	tC = *(*int32)(unsafe.Add(a, uint32(P7)+124))
	P8 = *(*int32)(unsafe.Add(a, uint32(tC)+4))
	if tB < P8 {
		jd = tC
		aK = tB
		goto jm
	}
	goto jp
dQ:
	tN = tL
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Qx = *(*int32)(unsafe.Add(a, uint32(fx)))
	Qy = *(*int32)(unsafe.Add(a, uint32(Qx)+112))
	tO = *(*int32)(unsafe.Add(a, uint32(Qy)+28))
	if tN < tO {
		goto jr
	}
	tP = tK
js:
	tQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ju = tQ
	tR = tQ
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = ju + 1
	if tP <= fy {
		goto jt
	}
	if tJ <= 0 {
		ju = fy
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fy
	fz = 1
ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = 0
	Qz = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	m.StepsLeft = b - 1
	QA = Fn23383(m, Qz, fz-1)
	a = m.M
	b = m.StepsLeft
	jw = *(*int32)(unsafe.Add(a, uint32(QA)+24))
	tS = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if base.B2i32(fA < jv)|base.B2i32(tS <= fA) == jv {
		goto jv
	}
	jx = jv
jw:
	fB = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if base.B2i32(fB < 0)|base.B2i32(tS <= fB) != 0 {
		goto jx
	}
	QD = *(*int32)(unsafe.Add(a, uint32(jw)+16))
	QE = *(*int32)(unsafe.Add(a, uint32(QD+fB<<2)))
	tT = QE ^ jx
jy:
	tU = tT & 65535
	if tU == 0 {
		goto jz
	}
jA:
	if tU != 0 {
		ju = fB
		tR = fA
		goto bR
	}
	jz = 1
	goto dS
jr:
	tP = tO
	goto js
jt:
	jy = tR + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jy
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = fy
	if jy < tM {
		tN = jy
		goto jq
	}
	goto dR
jv:
	QB = *(*int32)(unsafe.Add(a, uint32(jw)+16))
	QC = *(*int32)(unsafe.Add(a, uint32(QB+fA<<2)))
	jx = QC
	goto jw
jx:
	tT = jx
	goto jy
jz:
	if fz < tJ {
		fz = fz + 1
		goto ju
	}
	goto jA
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yk = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = yk
	dH = *(*int32)(unsafe.Add(a, uint32(B)+112))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = yk
	tV = aS + 8
	jA = *(*int32)(unsafe.Add(a, uint32(tV)+4))
	tW = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	if tW != 0 {
		goto jB
	}
jC:
	QG = *(*int32)(unsafe.Add(a, uint32(dH)+24))
	*(*int32)(unsafe.Add(a, uint32(dH)+24)) = QG - 1
	tZ = *(*int32)(unsafe.Add(a, uint32(dH)+28))
	if jA <= tZ {
		goto jD
	}
jE:
	fD = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	t0 = 0
	t1 = *(*int32)(unsafe.Add(a, uint32(B)+120))
	QH = *(*int32)(unsafe.Add(a, uint32(t1)+12))
	t2 = *(*int32)(unsafe.Add(a, uint32(QH)+4))
	if t0 < t2 {
		goto jF
	}
jG:
	fF = *(*int32)(unsafe.Add(a, uint32(B)+120))
	bJ = aS + 24
	QP = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	uc = *(*int32)(unsafe.Add(a, uint32(QP)+4))
	QQ = *(*int32)(unsafe.Add(a, uint32(fF)))
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)+112))
	m.StepsLeft = b - 1
	ud = Fn22293(m, QR)
	a = m.M
	b = m.StepsLeft
	ue = *(*int32)(unsafe.Add(a, uint32(bJ)))
	uf = ud - 1
	if ue < uf {
		goto jH
	}
jI:
	uo = 0
jJ:
	if uo != 0 {
		goto aF
	}
	goto dT
jB:
	QF = *(*int32)(unsafe.Add(a, uint32(tV)))
	fC = tW
jK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = *(*int32)(unsafe.Add(a, uint32(fC)+8))
	if jA != jB {
		goto jL
	}
	tX = QF
jM:
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = tX
jN:
	tY = *(*int32)(unsafe.Add(a, uint32(fC)+20))
	if tY != 0 {
		fC = tY
		goto jK
	}
	goto jC
jL:
	if jB <= jA {
		goto jN
	}
	tX = jB - 1
	goto jM
jD:
	*(*int32)(unsafe.Add(a, uint32(dH)+28)) = tZ - 1
	goto jE
jF:
	dI = t0
jO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(t1)+12))
	jC = 0
	if dI < jC {
		jD = jC
		goto bS
	}
	QI = *(*int32)(unsafe.Add(a, uint32(t3)+4))
	if QI <= dI {
		jD = jC
		goto bS
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(t3)+12))
	QK = *(*int32)(unsafe.Add(a, uint32(QJ+dI<<2)))
	jD = QK
bS:
	fE = *(*int32)(unsafe.Add(a, uint32(jD)+24))
	if 0 <= fD {
		goto jP
	}
jQ:
	ub = dI + 1
	if t2 != ub {
		dI = ub
		goto jO
	}
	goto jG
jP:
	QL = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	t4 = QL - 1
	if fD < t4 {
		goto jR
	}
	ua = t4
jS:
	*(*int32)(unsafe.Add(a, uint32(fE)+4)) = ua
	goto jQ
jR:
	QM = *(*int32)(unsafe.Add(a, uint32(fE)+16))
	t5 = fD
	jE = QM + fD<<2
jT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t6 = jE + 4
	QN = *(*int32)(unsafe.Add(a, uint32(t6)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = QN
	t7 = 1
	t8 = t5 + t7
	QO = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	t9 = QO - t7
	if t8 < t9 {
		t5 = t8
		jE = t6
		goto jT
	}
	ua = t9
	goto jS
jH:
	ug = ue
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	QS = *(*int32)(unsafe.Add(a, uint32(fF)))
	QT = *(*int32)(unsafe.Add(a, uint32(QS)+112))
	uh = *(*int32)(unsafe.Add(a, uint32(QT)+28))
	if ug < uh {
		goto jV
	}
	ui = ud
jW:
	uj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	jF = uj
	uk = uj
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = jF + 1
	if ui <= fG {
		goto jX
	}
	if uc <= 0 {
		jF = fG
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = fG
	fH = 1
jY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = 0
	QU = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	m.StepsLeft = b - 1
	QV = Fn23383(m, QU, fH-1)
	a = m.M
	b = m.StepsLeft
	jH = *(*int32)(unsafe.Add(a, uint32(QV)+24))
	ul = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if base.B2i32(fI < jG)|base.B2i32(ul <= fI) == jG {
		goto jZ
	}
	jI = jG
j0:
	fJ = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if base.B2i32(fJ < 0)|base.B2i32(ul <= fJ) != 0 {
		goto j1
	}
	QY = *(*int32)(unsafe.Add(a, uint32(jH)+16))
	QZ = *(*int32)(unsafe.Add(a, uint32(QY+fJ<<2)))
	um = QZ ^ jI
j2:
	un = um & 65535
	if un == 0 {
		goto j3
	}
j4:
	if un != 0 {
		jF = fJ
		uk = fI
		goto bT
	}
	uo = 1
	goto jJ
jV:
	ui = uh
	goto jW
jX:
	jJ = uk + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = fG
	if jJ < uf {
		ug = jJ
		goto jU
	}
	goto jI
jZ:
	QW = *(*int32)(unsafe.Add(a, uint32(jH)+16))
	QX = *(*int32)(unsafe.Add(a, uint32(QW+fI<<2)))
	jI = QX
	goto j0
j1:
	um = jI
	goto j2
j3:
	if fH < uc {
		fH = fH + 1
		goto jY
	}
	goto j4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q3 = *(*int32)(unsafe.Add(a, uint32(B)+120))
	m.StepsLeft = b - 1
	Q4 = Fn22311(m, Q3)
	a = m.M
	b = m.StepsLeft
	Q5 = m.ExcPending
	if Q5 != 0 {
		goto a
	}
	if 0 < Q4 {
		goto aG
	}
	goto aE
dU:
	Ra = *(*int32)(unsafe.Add(a, uint32(D)+12))
	up = *(*int32)(unsafe.Add(a, uint32(Ra)+4))
	dJ = 0
j5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = 0
j6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if up < 2 {
		goto bU
	}
	dL = -1
	fK = 2
j7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = 0
	uq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	jL = fK - 1
	if jL < dM {
		jM = dM
		goto bV
	}
	Rb = *(*int32)(unsafe.Add(a, uint32(uq)+4))
	if Rb <= jL {
		jM = dM
		goto bV
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(uq)+12))
	Rd = *(*int32)(unsafe.Add(a, uint32(Rc+jL<<2)))
	jM = Rd
bV:
	ur = *(*int32)(unsafe.Add(a, uint32(jM)+24))
	Re = *(*int32)(unsafe.Add(a, uint32(ur)+4))
	if dJ < Re {
		goto j8
	}
	fL = dM
j9:
	us = *(*int32)(unsafe.Add(a, uint32(D)+12))
	jN = 0
	if fL < jN {
		jO = jN
		goto bW
	}
	Rh = *(*int32)(unsafe.Add(a, uint32(us)+4))
	if Rh <= fL {
		jO = jN
		goto bW
	}
	Ri = *(*int32)(unsafe.Add(a, uint32(us)+12))
	Rj = *(*int32)(unsafe.Add(a, uint32(Ri+fL<<2)))
	jO = Rj
bW:
	ut = *(*int32)(unsafe.Add(a, uint32(jO)+24))
	Rk = *(*int32)(unsafe.Add(a, uint32(ut)+4))
	if dK < Rk {
		goto ka
	}
	fM = dM
kb:
	Rn = base.B2i32(dL < 0)
	if dL < 0 {
		goto kc
	}
	jP = dL
kd:
	if base.B2i32(dL == fM)|Rn != 0 {
		goto ke
	}
kf:
	if jP != fM {
		goto bU
	}
	*(*uint16)(unsafe.Add(a, uint32(A)+24)) = uint16(dJ)
	uu = A + 32
	uv = A + 24
	m.StepsLeft = b - 1
	Ro = Fn23003(m, uu, uv, 0, 1)
	a = m.M
	b = m.StepsLeft
	Rp = m.ExcPending
	if Rp != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(A)+24)) = uint16(dK)
	m.StepsLeft = b - 1
	Rq = Fn23003(m, uu, uv, 0, 1)
	a = m.M
	b = m.StepsLeft
	Rr = m.ExcPending
	if Rr != 0 {
		goto a
	}
bU:
	uw = dK + 1
	if uw != bK {
		dK = uw
		goto j6
	}
	ux = dJ + 1
	if ux != bK {
		dJ = ux
		goto j5
	}
	goto dV
j8:
	Rf = *(*int32)(unsafe.Add(a, uint32(ur)+16))
	Rg = *(*int32)(unsafe.Add(a, uint32(Rf+dJ<<2)))
	fL = Rg
	goto j9
ka:
	Rl = *(*int32)(unsafe.Add(a, uint32(ut)+16))
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl+dK<<2)))
	fM = Rm
	goto kb
kc:
	jP = fM
	goto kd
ke:
	if fK < up {
		dL = jP
		fK = fK + 1
		goto j7
	}
	goto kf
dW:
	Rt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < Rt {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 7
	goto p
dX:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = jQ
	if -1 <= bK {
		goto kg
	}
kh:
	RC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < RC {
		goto p
	}
	uD = *(*int32)(unsafe.Add(a, uint32(D)+16))
	RD = *(*int32)(unsafe.Add(a, uint32(uD)+4))
	if RD <= 1 {
		jS = 0
		goto ki
	}
	RE = *(*int32)(unsafe.Add(a, uint32(uD)+12))
	RF = *(*int32)(unsafe.Add(a, uint32(RE+4)))
	jS = RF
ki:
	if 0 < bK {
		goto kj
	}
kk:
	RM = *(*int32)(unsafe.Add(a, uint32(A)+40))
	jV = int32(*(*int16)(unsafe.Add(a, uint32(A)+36)))
	if jV < 0 {
		goto kl
	}
	jW = jV >> 5
km:
	if 0 < jW {
		goto kn
	}
ko:
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 1
	bg = A + 24
	uP = *(*int32)(unsafe.Add(a, uint32(bg)))
	RV = *(*int32)(unsafe.Add(a, uint32(D)+16))
	j3 = *(*int32)(unsafe.Add(a, uint32(RV)+4))
	uQ = j3 - 1
	if uQ <= uP {
		fV = 0
		goto aj
	}
	uR = uP
kp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RW = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	fP = Fn23383(m, RW, uR)
	a = m.M
	b = m.StepsLeft
	RX = *(*int32)(unsafe.Add(a, uint32(bg)))
	fQ = RX + 1
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = fQ
	if j3 <= fQ {
		fU = fQ
		goto kq
	}
	uS = fQ
kr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RY = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	fR = Fn23383(m, RY, uS)
	a = m.M
	b = m.StepsLeft
	RZ = *(*int32)(unsafe.Add(a, uint32(fP)+8))
	j4 = int32(*(*int16)(unsafe.Add(a, uint32(fP)+4)))
	if j4 < 0 {
		goto ks
	}
	j5 = j4 >> 5
kt:
	if j5 <= 0 {
		fV = 1
		goto aj
	}
	uT = 0
	R0 = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	uU = int32(*(*uint16)(unsafe.Add(a, uint32(fR)+4)))
	uV = base.I32_extend16_s(uU)
	if uV < uT {
		goto ku
	}
	uW = uV >> 5
kv:
	R1 = *(*int32)(unsafe.Add(a, uint32(fP)+16))
	if j4&2 != 0 {
		goto kw
	}
	uX = R1
kx:
	fS = uT
	j6 = 0
ky:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(fS+uX))))
	if uint32(j6) < uint32(uW) {
		goto kz
	}
	fT = 65535
kA:
	if fT == j7 {
		goto ak
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if j7 != j8 {
		goto kB
	}
kC:
	if fT == j8 {
		goto ak
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if u0 == fT {
		goto ak
	}
	u1 = u0
kD:
	j9 = u1 + 1
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = j9
	if j9 < j3 {
		uS = j9
		goto kr
	}
	fU = j8 + 1
kq:
	*(*int32)(unsafe.Add(a, uint32(bg))) = fU
	if fU < uQ {
		uR = fU
		goto kp
	}
	fV = 0
aj:
	if fV == 0 {
		goto p
	}
kE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	yl = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = yl
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = yl
	u4 = A + 8
	R4 = *(*int32)(unsafe.Add(a, uint32(u4)))
	R5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(u4)+4))
	m.StepsLeft = b - 1
	Fn23384(m, R5, ka)
	a = m.M
	b = m.StepsLeft
	R6 = m.ExcPending
	if R6 != 0 {
		goto a
	}
	R7 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	u5 = *(*int32)(unsafe.Add(a, uint32(R7)+4))
	if 0 < u5 {
		goto kF
	}
kG:
	bh = A + 24
	ve = *(*int32)(unsafe.Add(a, uint32(bh)))
	Sg = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kf = *(*int32)(unsafe.Add(a, uint32(Sg)+4))
	vf = kf - 1
	if vf <= ve {
		f4 = 0
		goto al
	}
	vg = ve
kH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sh = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	fY = Fn23383(m, Sh, vg)
	a = m.M
	b = m.StepsLeft
	Si = *(*int32)(unsafe.Add(a, uint32(bh)))
	fZ = Si + 1
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = fZ
	if kf <= fZ {
		f3 = fZ
		goto kI
	}
	vh = fZ
kJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	f0 = Fn23383(m, Sj, vh)
	a = m.M
	b = m.StepsLeft
	Sk = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	kg = int32(*(*int16)(unsafe.Add(a, uint32(fY)+4)))
	if kg < 0 {
		goto kK
	}
	kh = kg >> 5
kL:
	if kh <= 0 {
		f4 = 1
		goto al
	}
	vi = 0
	Sl = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	vj = int32(*(*uint16)(unsafe.Add(a, uint32(f0)+4)))
	vk = base.I32_extend16_s(vj)
	if vk < vi {
		goto kM
	}
	vl = vk >> 5
kN:
	Sm = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	if kg&2 != 0 {
		goto kO
	}
	vm = Sm
kP:
	f1 = vi
	ki = 0
kQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(f1+vm))))
	if uint32(ki) < uint32(vl) {
		goto kR
	}
	f2 = 65535
kS:
	if f2 == kj {
		goto am
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bh)))
	if kj != kk {
		goto kT
	}
kU:
	if f2 == kk {
		goto am
	}
	vp = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if vp == f2 {
		goto am
	}
	vq = vp
kV:
	kl = vq + 1
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = kl
	if kl < kf {
		vh = kl
		goto kJ
	}
	f3 = kk + 1
kI:
	*(*int32)(unsafe.Add(a, uint32(bh))) = f3
	if f3 < vf {
		vg = f3
		goto kH
	}
	f4 = 0
al:
	if f4 != 0 {
		goto kE
	}
	goto p
kg:
	uz = 1
	if dN <= uz {
		goto kW
	}
	uA = dN
kX:
	uB = uA
kY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	jR = Fn21883(m, 64)
	a = m.M
	b = m.StepsLeft
	Rw = m.ExcPending
	if Rw != 0 {
		goto a
	}
	if jR != 0 {
		goto kZ
	}
	Rz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < Rz {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 7
bX:
	RA = *(*int32)(unsafe.Add(a, uint32(D)+16))
	m.StepsLeft = b - 1
	Fn23379(m, RA, jR, C)
	a = m.M
	b = m.StepsLeft
	RB = m.ExcPending
	if RB != 0 {
		goto a
	}
	uC = uB - 1
	if uC != 0 {
		uB = uC
		goto kY
	}
	goto kh
kW:
	uA = uz
	goto kX
kZ:
	m.StepsLeft = b - 1
	Rx = Fn23007(m, jR, bK, jK+7)
	a = m.M
	b = m.StepsLeft
	Ry = m.ExcPending
	if Ry != 0 {
		goto a
	}
	goto bX
kj:
	fN = 0
k0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn23056(m, jS, fN, (fN+2)&65535)
	a = m.M
	b = m.StepsLeft
	RG = m.ExcPending
	if RG != 0 {
		goto a
	}
	uE = fN + 1
	if bK != uE {
		fN = uE
		goto k0
	}
	uF = 3
	if dN <= uF {
		goto k1
	}
	uG = dN
k2:
	dO = 2
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uH = *(*int32)(unsafe.Add(a, uint32(D)+16))
	jT = 0
	if dO < jT {
		jU = jT
		goto bY
	}
	RH = *(*int32)(unsafe.Add(a, uint32(uH)+4))
	if RH <= dO {
		jU = jT
		goto bY
	}
	RI = *(*int32)(unsafe.Add(a, uint32(uH)+12))
	RJ = *(*int32)(unsafe.Add(a, uint32(RI+dO<<2)))
	jU = RJ
bY:
	m.StepsLeft = b - 1
	RK = Fn23028(m, jU, jS)
	a = m.M
	b = m.StepsLeft
	RL = m.ExcPending
	if RL != 0 {
		goto a
	}
	uI = dO + 1
	if uG != uI {
		dO = uI
		goto k3
	}
	goto kk
k1:
	uG = uF
	goto k2
kl:
	jW = RM
	goto km
kn:
	uJ = jV
	jX = 2
	jY = 0
	uK = jW
k4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	RN = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if uJ&2 != 0 {
		goto k5
	}
	uL = RN
k6:
	uM = uL + jX
	RO = int32(*(*uint16)(unsafe.Add(a, uint32(uM-2))))
	uN = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if uint32(jY+1) < uint32(uK) {
		goto k7
	}
	fO = 65537
k8:
	jZ = 0
	if fO < jZ {
		j0 = jZ
		goto bZ
	}
	RQ = *(*int32)(unsafe.Add(a, uint32(uN)+4))
	if RQ <= fO {
		j0 = jZ
		goto bZ
	}
	RR = *(*int32)(unsafe.Add(a, uint32(uN)+12))
	RS = *(*int32)(unsafe.Add(a, uint32(RR+fO<<2)))
	j0 = RS
bZ:
	m.StepsLeft = b - 1
	Fn23056(m, j0, RO, 0)
	a = m.M
	b = m.StepsLeft
	RT = m.ExcPending
	if RT != 0 {
		goto a
	}
	uO = jY + 2
	RU = *(*int32)(unsafe.Add(a, uint32(A)+40))
	j1 = int32(*(*int16)(unsafe.Add(a, uint32(A)+36)))
	if j1 < 0 {
		goto k9
	}
	j2 = j1 >> 5
la:
	if uO < j2 {
		uJ = j1
		jX = jX + 4
		jY = uO
		uK = j2
		goto k4
	}
	goto ko
k5:
	uL = A + 38
	goto k6
k7:
	RP = int32(*(*uint16)(unsafe.Add(a, uint32(uM))))
	fO = RP + 2
	goto k8
k9:
	j2 = RU
	goto la
lb:
	fV = u2
	goto aj
ks:
	j5 = RZ
	goto kt
ku:
	uW = R0
	goto kv
kw:
	uX = fP + 6
	goto kx
kz:
	R2 = *(*int32)(unsafe.Add(a, uint32(fR)+16))
	if uU&2 != 0 {
		goto lc
	}
	uY = R2
ld:
	R3 = int32(*(*uint16)(unsafe.Add(a, uint32(uY+fS))))
	fT = R3
	goto kA
lc:
	uY = fR + 6
	goto ld
ak:
	u2 = 1
	u3 = j6 + u2
	if j5 != u3 {
		fS = fS + 2
		j6 = u3
		goto ky
	}
	goto lb
kB:
	uZ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if j7 != uZ {
		u1 = uZ
		goto kD
	}
	goto kC
kF:
	dP = 0
le:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	kb = 0
	if dP < kb {
		a5 = kb
		goto b0
	}
	R8 = *(*int32)(unsafe.Add(a, uint32(u6)+4))
	if R8 <= dP {
		a5 = kb
		goto b0
	}
	R9 = *(*int32)(unsafe.Add(a, uint32(u6)+12))
	Sa = *(*int32)(unsafe.Add(a, uint32(R9+dP<<2)))
	a5 = Sa
b0:
	Sb = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	u7 = int32(*(*int16)(unsafe.Add(a, uint32(a5)+4)))
	if u7 < 0 {
		goto lf
	}
	kc = u7 >> 5
lg:
	if 0 < kc {
		goto lh
	}
li:
	vd = dP + 1
	if vd != u5 {
		dP = vd
		goto le
	}
	goto kG
lf:
	kc = Sb
	goto lg
lh:
	u8 = 0
	fW = u8
	kd = u8
lj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Sc = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ke = int32(*(*int16)(unsafe.Add(a, uint32(a5)+4)))
	if ke < 0 {
		goto lk
	}
	u9 = ke >> 5
ll:
	if uint32(fW) < uint32(u9) {
		goto lm
	}
	fX = 65535
ln:
	if fX == ka {
		goto lo
	}
	vb = fX - base.B2i32(ka < fX)
lp:
	m.StepsLeft = b - 1
	Fn23056(m, a5, fW, vb&65535)
	a = m.M
	b = m.StepsLeft
	Sf = m.ExcPending
	if Sf != 0 {
		goto a
	}
	vc = fW + 1
	if kc != vc {
		fW = vc
		kd = kd + 2
		goto lj
	}
	goto li
lk:
	u9 = Sc
	goto ll
lm:
	Sd = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if ke&2 != 0 {
		goto lq
	}
	va = Sd
lr:
	Se = int32(*(*uint16)(unsafe.Add(a, uint32(va+kd))))
	fX = Se
	goto ln
lq:
	va = a5 + 6
	goto lr
lo:
	vb = R4
	goto lp
ls:
	f4 = vr
	goto al
kK:
	kh = Sk
	goto kL
kM:
	vl = Sl
	goto kN
kO:
	vm = fY + 6
	goto kP
kR:
	Sn = *(*int32)(unsafe.Add(a, uint32(f0)+16))
	if vj&2 != 0 {
		goto lt
	}
	vn = Sn
lu:
	So = int32(*(*uint16)(unsafe.Add(a, uint32(vn+f1))))
	f2 = So
	goto kS
lt:
	vn = f0 + 6
	goto lu
am:
	vr = 1
	vs = ki + vr
	if kh != vs {
		f1 = f1 + 2
		ki = vs
		goto kQ
	}
	goto ls
kT:
	vo = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if kj != vo {
		vq = vo
		goto kV
	}
	goto kU
dZ:
	Sz = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 0 < Sz {
		goto v
	}
	vu = 1114111
	if base.B2i32(dS < bL)|base.B2i32(uint32(vu) < uint32(bL))|base.B2i32(uint32(vu) < uint32(dS)) != 0 {
		vX = 1
		goto b1
	}
	vv = *(*int32)(unsafe.Add(a, uint32(L)+40))
	if vv <= dS {
		goto lv
	}
lw:
	f6 = dS + 1
	dT = bL & 15
	if dT != 0 {
		goto lx
	}
	dU = bL
ly:
	vO = f6 & 4194288
	if uint32(dU) < uint32(vO) {
		goto lz
	}
	vR = dU
lA:
	vS = f6 & 15
	if vS == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	vT = Fn22868(m, L, int32(uint32(vR)>>4))
	a = m.M
	b = m.StepsLeft
	SM = m.ExcPending
	if SM != 0 {
		goto a
	}
	if vT < 0 {
		goto an
	}
	SN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	vU = 2
	vV = SN + vT<<(uint(vU)%32)
	ku = vV
lB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = r
	vW = ku + 4
	if uint32(vW) < uint32(vV+vS<<(uint(vU)%32)) {
		ku = vW
		goto lB
	}
v:
	goto d0
b1:
	*(*int32)(unsafe.Add(a, uint32(f5))) = vX
	goto v
an:
	vX = 7
	goto b1
lv:
	vw = 4
	km = vv >> (uint(vw) % 32)
	vx = (dS + 512) & 4193792
	vy = int32(uint32(vx) >> (uint(vw) % 32))
	SA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if SA < vy {
		goto lC
	}
lD:
	ko = km
	kp = km << 2
lE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SD = 0
	*(*uint8)(unsafe.Add(a, uint32(ko+L+52))) = uint8(SD)
	SE = *(*int32)(unsafe.Add(a, uint32(L)))
	SF = *(*int32)(unsafe.Add(a, uint32(L)+32))
	*(*int32)(unsafe.Add(a, uint32(SE+kp))) = SF
	vB = ko + 1
	if vB < vy {
		ko = vB
		kp = kp + 4
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(L)+40)) = vx
	goto lw
lC:
	m.StepsLeft = b - 1
	kn = Fn21883(m, 278528)
	a = m.M
	b = m.StepsLeft
	SB = m.ExcPending
	if SB != 0 {
		goto a
	}
	if kn == 0 {
		goto an
	}
	vz = *(*int32)(unsafe.Add(a, uint32(L)))
	vA = km << 2
	if vA != 0 {
		goto lF
	}
lG:
	m.StepsLeft = b - 1
	Fn21885(m, vz)
	a = m.M
	b = m.StepsLeft
	SC = m.ExcPending
	if SC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 69632
	*(*int32)(unsafe.Add(a, uint32(L))) = kn
	goto lD
lF:
	base.MemoryCopy(m, kn, vz, vA)
	goto lG
lx:
	m.StepsLeft = b - 1
	vC = Fn22868(m, L, int32(uint32(bL)>>4))
	a = m.M
	b = m.StepsLeft
	SG = m.ExcPending
	if SG != 0 {
		goto a
	}
	if vC < 0 {
		goto an
	}
	SH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	f7 = SH + vC<<2
	vD = (bL + 15) & 4194288
	if uint32(vD) <= uint32(f6) {
		goto lH
	}
	vL = f6 & 15
	if uint32(vL) <= uint32(dT) {
		goto v
	}
	vM = 2
	kr = f7 + dT<<(uint(vM)%32)
lI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(kr))) = r
	vN = kr + 4
	if uint32(vN) < uint32(f7+vL<<(uint(vM)%32)) {
		kr = vN
		goto lI
	}
	goto v
b2:
	dU = vD
	goto ly
lH:
	vE = dT << 2
	vF = (0 - bL) & 7
	if vF != 0 {
		goto lJ
	}
	vJ = vE
lK:
	if uint32(dT^15) < 7 {
		goto b2
	}
	f8 = vJ
lL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = f8 + f7
	*(*int32)(unsafe.Add(a, uint32(bi))) = r
	*(*int32)(unsafe.Add(a, uint32(bi+28))) = r
	*(*int32)(unsafe.Add(a, uint32(bi+24))) = r
	*(*int32)(unsafe.Add(a, uint32(bi+20))) = r
	*(*int32)(unsafe.Add(a, uint32(bi+16))) = r
	*(*int32)(unsafe.Add(a, uint32(bi+12))) = r
	*(*int32)(unsafe.Add(a, uint32(bi+8))) = r
	*(*int32)(unsafe.Add(a, uint32(bi+4))) = r
	vK = 32
	if uint32(f8) < uint32(vK) {
		f8 = f8 + vK
		goto lL
	}
	goto b2
lJ:
	vG = vF
	kq = vE
lM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(kq+f7))) = r
	vH = kq + 4
	vI = vG - 1
	if vI != 0 {
		vG = vI
		kq = vH
		goto lM
	}
	vJ = vH
	goto lK
lz:
	SI = *(*int32)(unsafe.Add(a, uint32(L)))
	vP = int32(uint32(dU) >> 4)
	SJ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	vQ = dU
	ks = vP + L + 52
	f9 = SI + vP<<2
lN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(ks))))
	if SK == 0 {
		goto lO
	}
	SL = *(*int32)(unsafe.Add(a, uint32(f9)))
	N = SJ + SL<<2
	*(*int32)(unsafe.Add(a, uint32(N)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(N))) = r
lP:
	kt = vQ + 16
	if kt < vO {
		vQ = kt
		ks = ks + 1
		f9 = f9 + 4
		goto lN
	}
	vR = kt
	goto lA
lO:
	*(*int32)(unsafe.Add(a, uint32(f9))) = r
	goto lP
d1:
	SR = 2
	*(*uint16)(unsafe.Add(a, uint32(aj)+4)) = uint16(SR)
	*(*int32)(unsafe.Add(a, uint32(aj))) = 25677816
	a6 = p + 20
	SS = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	vZ = int32(*(*int16)(unsafe.Add(a, uint32(a6)+4)))
	if vZ < 0 {
		goto lQ
	}
	kC = vZ >> 5
lR:
	if 0 < kC {
		goto lS
	}
lT:
	m.StepsLeft = b - 1
	S3 = Fn23030(m, a6, aj)
	a = m.M
	b = m.StepsLeft
	S4 = m.ExcPending
	if S4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	S5 = Fn23022(m, aj)
	a = m.M
	b = m.StepsLeft
	S6 = m.ExcPending
	if S6 != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(p)+120))
	S7 = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	S8 = *(*int32)(unsafe.Add(a, uint32(S7)))
	if S8 != 0 {
		goto lU
	}
	wh = 0
lV:
	kH = *(*int32)(unsafe.Add(a, uint32(p)+120))
	wi = *(*int32)(unsafe.Add(a, uint32(kH)+16))
	if wi != 0 {
		goto lW
	}
	wl = 0
lX:
	wm = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+112))
	wn = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	Tk = *(*int32)(unsafe.Add(a, uint32(wn)))
	if wm < Tk {
		kM = wm
		goto b3
	}
	Tl = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if Tl != 0 {
		goto lY
	}
	Tn = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	wo = 0
	To = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	if To < 253 {
		goto lZ
	}
	wp = wo
l0:
	m.StepsLeft = b - 1
	ak = Fn22869(m, Tn, wo, wp, wn)
	a = m.M
	b = m.StepsLeft
	Tp = m.ExcPending
	if Tp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = ak
	kI = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	Tq = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if kI < Tq {
		dX = kI
		goto w
	}
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+22)))
	if 1 < uint32(wq) {
		goto b4
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+23)))
	if 2 < uint32(gg) {
		goto b4
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	wr = 1
	kL = kK << (uint(wr) % 32)
	ws = kL + 16
	dW = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	switch gg - wr {
	case 0:
		goto l1
	case 1:
		goto l2
	default:
	}
	a9 = (dW+kK)<<1 + 16
b5:
	if kI < a9 {
		goto l3
	}
	*(*int32)(unsafe.Add(a, 0)) = 1416784179
	*(*uint16)(unsafe.Add(a, 8)) = uint16(dW)
	*(*uint16)(unsafe.Add(a, 6)) = uint16(kK)
	wt = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	*(*uint16)(unsafe.Add(a, 12)) = uint16(wt)
	Tr = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+30)))
	*(*uint16)(unsafe.Add(a, 10)) = uint16(Tr)
	Ts = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	Tt = int32(uint32(Ts) >> 9)
	*(*uint16)(unsafe.Add(a, 14)) = uint16(Tt)
	Tu = int32(uint32(wt)>>8)&3840 | (int32(uint32(dW)>>4)&61440 | (gg|wq<<6)&255)
	*(*uint16)(unsafe.Add(a, 4)) = uint16(Tu)
	wu = 16
	if kL != 0 {
		goto l4
	}
l5:
	Tw = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	wv = 1
	ww = wu + Tw<<(uint(wv)%32)
	gh = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	wx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	switch gg - wv {
	case 0:
		goto l6
	case 1:
		goto l7
	default:
	}
	wy = gh << 1
	if wy == 0 {
		dX = a9
		goto w
	}
	wA = wy
l8:
	base.MemoryCopy(m, ww, wx, wA)
	cq = a9
ao:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = cq
	wB = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	Tx = *(*int32)(unsafe.Add(a, uint32(wB)))
	if Tx != 15 {
		kM = cq
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(wB))) = 0
	kM = cq
b3:
	wC = kM
l9:
	Ty = *(*int32)(unsafe.Add(a, uint32(p)+124))
	Tz = *(*int32)(unsafe.Add(a, uint32(Ty)+4))
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = gi
	gj = 7
	gk = -8
	wD = (wh + gj) & gk
	wE = (wl + gj) & gk
	wF = (wC + gj) & gk
	wG = (Tz<<2 + gj) & gk
	gl = int32(*(*int16)(unsafe.Add(a, uint32(p)+24)))
	if gl&17 != 0 {
		kN = gi
		goto b6
	}
	if gl&2 != 0 {
		kN = p + 26
		goto b6
	}
	TA = *(*int32)(unsafe.Add(a, uint32(p)+36))
	kN = TA
b6:
	TB = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if gl < 0 {
		goto ma
	}
	wH = gl >> 5
mb:
	TC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn23291(m, gi, gi, aj, kN, wH, 65533, TC)
	a = m.M
	b = m.StepsLeft
	TD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(TD))) = 0
	wI = wD + 80
	wJ = wE + wI
	wK = wF + wJ
	wL = wK + wG
	TE = *(*int32)(unsafe.Add(a, uint32(aj)))
	wM = TE&-8 + 8
	gm = wL + wM
	m.StepsLeft = b - 1
	n = Fn21883(m, gm)
	a = m.M
	b = m.StepsLeft
	TF = m.ExcPending
	if TF != 0 {
		goto a
	}
	if n == 0 {
		goto mc
	}
	if gm != 0 {
		goto md
	}
me:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = gm
	*(*int64)(unsafe.Add(a, uint32(n))) = 25769849248
	TH = *(*int32)(unsafe.Add(a, uint32(p)+112))
	TI = *(*int32)(unsafe.Add(a, uint32(TH)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = wG
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = wK
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = wF
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = wJ
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = wE
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = wI
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = wD
	wO = 80
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = wO
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = TI + 3
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = wL
	lz = 0
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = lz
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = lz
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = lz
	TJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = TJ
	ae = n + wO
	wP = 0
	aA = *(*int32)(unsafe.Add(a, uint32(p)+120))
	TK = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	TL = *(*int32)(unsafe.Add(a, uint32(TK)))
	if wP < TL {
		goto F
	}
	TM = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	TN = *(*int32)(unsafe.Add(a, uint32(TM)))
	if TN == 0 {
		goto F
	}
	TO = *(*int32)(unsafe.Add(a, uint32(aA)))
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+112))
	wQ = *(*int32)(unsafe.Add(a, uint32(TP)+24))
	bN = wQ + 3
	if bN <= 32767 {
		goto mf
	}
mg:
	TR = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(TR))) = 66048
F:
	Uw = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aT = n + Uw
	xm = 0
	bP = *(*int32)(unsafe.Add(a, uint32(p)+120))
	Ux = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)))
	if xm < Uy {
		goto G
	}
	Uz = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	if Uz == 0 {
		goto G
	}
	UA = *(*int32)(unsafe.Add(a, uint32(bP)))
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+112))
	xn = *(*int32)(unsafe.Add(a, uint32(UB)+24))
	bQ = xn + 3
	if bQ <= 32767 {
		goto mh
	}
mi:
	UD = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	*(*int32)(unsafe.Add(a, uint32(UD))) = 66048
G:
	kY = *(*int32)(unsafe.Add(a, uint32(p)+112))
	aB = *(*int32)(unsafe.Add(a, uint32(kY)+16))
	US = *(*int32)(unsafe.Add(a, uint32(n)+32))
	aV = n + US
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+20))
	k0 = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	UT = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 0 < UT {
		goto x
	}
	if kZ < 0 {
		goto H
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+22)))
	if 1 < uint32(xC) {
		goto H
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+23)))
	if 2 < uint32(gx) {
		goto H
	}
	if kZ == 0 {
		goto b7
	}
	if aV == 0 {
		goto H
	}
	if aV&3 == 0 {
		goto b7
	}
H:
	*(*int32)(unsafe.Add(a, uint32(k0))) = 1
ap:
	xN = *(*int32)(unsafe.Add(a, uint32(p)+124))
	U0 = *(*int32)(unsafe.Add(a, uint32(xN)+4))
	if 0 < U0 {
		goto mj
	}
mk:
	xQ = int32(*(*uint16)(unsafe.Add(a, uint32(p)+24)))
	k8 = base.I32_extend16_s(xQ)
	U6 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if xQ&17 != 0 {
		k9 = 0
		goto b8
	}
	if k8&2 != 0 {
		k9 = p + 26
		goto b8
	}
	U7 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	k9 = U7
b8:
	U8 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if k8 < 0 {
		goto ml
	}
	xR = k8 >> 5
mm:
	U9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn23291(m, n+U6, wM, aj, k9, xR, 65533, U9)
	a = m.M
	b = m.StepsLeft
	gz = 0
	Va = *(*int32)(unsafe.Add(a, uint32(p)+8))
	la = *(*int32)(unsafe.Add(a, uint32(Va)))
	Vb = base.B2i32(la <= gz)
	if la <= gz {
		goto mn
	}
	xS = gz
mo:
	if la <= gz {
		goto mp
	}
	xT = n
mq:
	xU = xS
	xV = xT
mr:
	m.StepsLeft = b - 1
	Fn21885(m, xV)
	a = m.M
	b = m.StepsLeft
	Vc = m.ExcPending
	if Vc != 0 {
		goto a
	}
	xW = xU
	goto d2
lQ:
	kC = SS
	goto lR
lS:
	bj = gb
ms:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ST = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	kD = int32(*(*int16)(unsafe.Add(a, uint32(a6)+4)))
	if kD < 0 {
		goto mt
	}
	kE = kD >> 5
mu:
	if uint32(kE) <= uint32(bj) {
		bM = 65535
		goto j
	}
	SU = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if kD&2 != 0 {
		goto mv
	}
	kF = SU
mw:
	v0 = kF + bj<<1
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(v0))))
	if a7&63488 != 55296 {
		bM = a7
		goto j
	}
	if a7&1024 == 0 {
		goto mx
	}
	if bj <= 0 {
		bM = a7
		goto j
	}
	v3 = int32(*(*uint16)(unsafe.Add(a, uint32(v0-2))))
	if v3&64512 != 55296 {
		bM = a7
		goto j
	}
	bM = a7 + v3<<10 - 56613888
j:
	kG = bM
my:
	m.StepsLeft = b - 1
	SV = Fn23081(m, kG, 43)
	a = m.M
	b = m.StepsLeft
	SW = m.ExcPending
	if SW != 0 {
		goto a
	}
	if SV == 0 {
		goto mz
	}
mA:
	SZ = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	v4 = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+4)))
	v5 = base.I32_extend16_s(v4)
	if v5 < 0 {
		goto mB
	}
	cp = v5 >> 5
mC:
	if bj < cp {
		goto mD
	}
	v6 = cp
mE:
	v7 = 0
	if v7 <= bj {
		goto mF
	}
	v8 = v7
mG:
	S0 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if v4&2 != 0 {
		goto mH
	}
	gc = S0
mI:
	bk = v8
	v9 = 2
mJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk < cp {
		goto mK
	}
	if 0 <= cp {
		ge = bk
		goto b9
	}
	wa = int32(*(*uint16)(unsafe.Add(a, uint32(gc+bk<<1))))
	if wa == 0 {
		ge = bk
		goto b9
	}
	wb = wa
mL:
	dV = bk + 1
	if wb&64512 != 55296 {
		gd = dV
		goto ca
	}
	if dV == cp {
		gd = dV
		goto ca
	}
	S2 = int32(*(*uint16)(unsafe.Add(a, uint32(gc+dV<<1))))
	if S2&64512 == 56320 {
		goto mM
	}
	wc = dV
mN:
	gd = wc
ca:
	wd = 1
	we = v9 - wd
	if wd < we {
		bk = gd
		v9 = we
		goto mJ
	}
	ge = gd
b9:
	if ge < kC {
		bj = ge
		goto ms
	}
	goto lT
mt:
	kE = ST
	goto mu
mv:
	kF = p + 26
	goto mw
mx:
	v1 = bj + 1
	if v1 == kE {
		bM = a7
		goto j
	}
	v2 = int32(*(*uint16)(unsafe.Add(a, uint32(kF+v1<<1))))
	if v2&64512 != 56320 {
		bM = a7
		goto j
	}
	kG = a7<<10 + v2 - 56613888
	goto my
mz:
	m.StepsLeft = b - 1
	SX = Fn23033(m, aj, kG)
	a = m.M
	b = m.StepsLeft
	SY = m.ExcPending
	if SY != 0 {
		goto a
	}
	goto mA
mB:
	cp = SZ
	goto mC
mD:
	v6 = bj
	goto mE
mF:
	v8 = v6
	goto mG
mH:
	gc = p + 26
	goto mI
mK:
	S1 = int32(*(*uint16)(unsafe.Add(a, uint32(gc+bk<<1))))
	wb = S1
	goto mL
mM:
	wc = bk + 2
	goto mN
lU:
	S9 = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	Ta = *(*int32)(unsafe.Add(a, uint32(S9)+4))
	Tb = *(*int32)(unsafe.Add(a, uint32(gf)))
	Tc = *(*int32)(unsafe.Add(a, uint32(Tb)+112))
	wf = *(*int32)(unsafe.Add(a, uint32(Tc)+24))
	yg = 6
	Td = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	Te = *(*int32)(unsafe.Add(a, uint32(Td)+4))
	if Te < 256 {
		goto mO
	}
	wg = (wf+3)<<1 + yg
mP:
	wh = Ta*wg + 20
	goto lV
mO:
	wg = wf + yg
	goto mP
lW:
	Tf = *(*int32)(unsafe.Add(a, uint32(wi)+4))
	Tg = *(*int32)(unsafe.Add(a, uint32(kH)))
	Th = *(*int32)(unsafe.Add(a, uint32(Tg)+112))
	wj = *(*int32)(unsafe.Add(a, uint32(Th)+24))
	yh = 6
	Ti = *(*int32)(unsafe.Add(a, uint32(kH)+16))
	Tj = *(*int32)(unsafe.Add(a, uint32(Ti)+4))
	if Tj < 256 {
		goto mQ
	}
	wk = (wj+3)<<1 + yh
mR:
	wl = Tf*wk + 20
	goto lX
mQ:
	wk = wj + yh
	goto mR
lY:
	Tm = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	wC = Tm
	goto l9
lZ:
	wp = 2
	goto l0
w:
	cq = dX
	goto ao
b4:
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 1
	cq = 0
	goto ao
l2:
	a9 = ws + dW
	goto b5
l1:
	a9 = dW<<2 + ws
	goto b5
l3:
	*(*int32)(unsafe.Add(a, uint32(kJ))) = 15
	cq = a9
	goto ao
l4:
	Tv = *(*int32)(unsafe.Add(a, uint32(ak)))
	base.MemoryCopy(m, wu, Tv, kL)
	goto l5
l7:
	if gh == 0 {
		dX = a9
		goto w
	}
	base.MemoryCopy(m, ww, wx, gh)
	dX = a9
	goto w
l6:
	wz = gh << 2
	if wz == 0 {
		dX = a9
		goto w
	}
	wA = wz
	goto l8
ma:
	wH = TB
	goto mb
mc:
	TG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(TG))) = 7
	wN = 0
	xU = wN
	xV = wN
	goto mr
md:
	base.MemoryFill(m, n, int32(0), gm)
	goto me
mS:
	*(*int32)(unsafe.Add(a, uint32(ae))) = wR
	TS = *(*int32)(unsafe.Add(a, uint32(aA)))
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+112))
	TU = *(*int32)(unsafe.Add(a, uint32(TT)+28))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = TU
	wS = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = wS
	kO = 1
	wT = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if wT != kO {
		goto mT
	}
	wU = wS
mU:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = wU
	TV = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	TW = *(*int32)(unsafe.Add(a, uint32(TV)+4))
	if TW <= 255 {
		goto mV
	}
	wV = kO
	wW = bN<<1 + 6
mW:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = wW
	wX = *(*int32)(unsafe.Add(a, uint32(aA)))
	TX = int32(*(*uint8)(unsafe.Add(a, uint32(wX)+109)))
	if TX != 0 {
		goto mX
	}
mY:
	TY = *(*int32)(unsafe.Add(a, uint32(wX)+112))
	TZ = int32(*(*int8)(unsafe.Add(a, uint32(TY)+32)))
	if TZ != 0 {
		goto mZ
	}
m0:
	T2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if T2 == 0 {
		goto F
	}
	wY = bN & 2147483646
	wZ = 1
	w0 = bN & wZ
	w1 = bN - wZ
	cr = wP
	bO = gb
m1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	kP = 0
	if cr < kP {
		af = kP
		goto cb
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(w2)+4))
	if T3 <= cr {
		af = kP
		goto cb
	}
	T4 = *(*int32)(unsafe.Add(a, uint32(w2)+12))
	T5 = *(*int32)(unsafe.Add(a, uint32(T4+cr<<2)))
	af = T5
cb:
	T6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kQ = T6 * cr
	bl = n + 100 + kQ
	w3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	T7 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	T8 = *(*int32)(unsafe.Add(a, uint32(T7)+4))
	if T8 <= 255 {
		goto m2
	}
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(w3)
	Uk = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*uint16)(unsafe.Add(a, uint32(bl)+2)) = uint16(Uk)
	Ul = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*uint16)(unsafe.Add(a, uint32(bl)+4)) = uint16(Ul)
	if bN <= 0 {
		ct = bO
		goto y
	}
	if w1 != 0 {
		goto m3
	}
	gs = 0
m4:
	xj = *(*int32)(unsafe.Add(a, uint32(af)+24))
	Us = *(*int32)(unsafe.Add(a, uint32(xj)+4))
	if gs < Us {
		goto m5
	}
	xk = 0
m6:
	*(*uint16)(unsafe.Add(a, uint32(bl+6+gs<<1))) = uint16(xk)
	ct = bO
y:
	xl = cr + 1
	Uv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(xl) < uint32(Uv) {
		cr = xl
		bO = ct
		goto m1
	}
	goto F
mf:
	TQ = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	wR = *(*int32)(unsafe.Add(a, uint32(TQ)+4))
	if wR < 32768 {
		goto mS
	}
	goto mg
mT:
	wU = wT + kO
	goto mU
mV:
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 4
	wV = 5
	wW = wQ + 6
	goto mW
mX:
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = wV
	goto mY
mZ:
	T1 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = T1 | 2
	goto m0
m2:
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(w3)
	T9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	*(*uint8)(unsafe.Add(a, uint32(bl)+1)) = uint8(T9)
	Ua = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*uint8)(unsafe.Add(a, uint32(bl)+2)) = uint8(Ua)
	if bN <= 0 {
		ct = bO
		goto y
	}
	if w1 != 0 {
		goto m7
	}
	gp = 0
	xb = bO
m8:
	xc = *(*int32)(unsafe.Add(a, uint32(af)+24))
	Uh = *(*int32)(unsafe.Add(a, uint32(xc)+4))
	if gp < Uh {
		goto m9
	}
	xd = 0
na:
	*(*uint8)(unsafe.Add(a, uint32(bl+3+gp))) = uint8(xd)
	ct = xb
	goto y
m7:
	cs = 0
	gn = 4
	w4 = bO
nb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(af)+24))
	Ub = *(*int32)(unsafe.Add(a, uint32(w5)+4))
	if cs < Ub {
		goto nc
	}
	w6 = w4
nd:
	w7 = cs + (kQ + ae)
	*(*uint8)(unsafe.Add(a, uint32(w7+23))) = uint8(w6)
	kR = 0
	w8 = *(*int32)(unsafe.Add(a, uint32(af)+24))
	Ue = *(*int32)(unsafe.Add(a, uint32(w8)+4))
	if cs+1 < Ue {
		goto ne
	}
	w9 = 0
nf:
	*(*uint8)(unsafe.Add(a, uint32(w7+24))) = uint8(w9)
	xa = cs + 2
	if xa != wY {
		cs = xa
		gn = gn + 8
		w4 = kR
		goto nb
	}
	if w0 == 0 {
		ct = kR
		goto y
	}
	gp = cs + 2
	xb = kR
	goto m8
nc:
	Uc = *(*int32)(unsafe.Add(a, uint32(w5)+16))
	Ud = *(*int32)(unsafe.Add(a, uint32(Uc+gn-4)))
	w6 = Ud
	goto nd
ne:
	Uf = *(*int32)(unsafe.Add(a, uint32(w8)+16))
	Ug = *(*int32)(unsafe.Add(a, uint32(Uf+gn)))
	w9 = Ug
	goto nf
m9:
	Ui = *(*int32)(unsafe.Add(a, uint32(xc)+16))
	Uj = *(*int32)(unsafe.Add(a, uint32(Ui+gp<<2)))
	xd = Uj
	goto na
m3:
	dY = 0
	gq = kQ + (n + 108)
	gr = 4
ng:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xe = *(*int32)(unsafe.Add(a, uint32(af)+24))
	Um = *(*int32)(unsafe.Add(a, uint32(xe)+4))
	if dY < Um {
		goto nh
	}
	xf = 0
ni:
	*(*uint16)(unsafe.Add(a, uint32(gq-2))) = uint16(xf)
	xg = *(*int32)(unsafe.Add(a, uint32(af)+24))
	Up = *(*int32)(unsafe.Add(a, uint32(xg)+4))
	if dY+1 < Up {
		goto nj
	}
	xh = 0
nk:
	*(*uint16)(unsafe.Add(a, uint32(gq))) = uint16(xh)
	xi = dY + 2
	if xi != wY {
		dY = xi
		gq = gq + 4
		gr = gr + 8
		goto ng
	}
	if w0 == 0 {
		ct = bO
		goto y
	}
	gs = dY + 2
	goto m4
nh:
	Un = *(*int32)(unsafe.Add(a, uint32(xe)+16))
	Uo = *(*int32)(unsafe.Add(a, uint32(Un+gr-4)))
	xf = Uo
	goto ni
nj:
	Uq = *(*int32)(unsafe.Add(a, uint32(xg)+16))
	Ur = *(*int32)(unsafe.Add(a, uint32(Uq+gr)))
	xh = Ur
	goto nk
m5:
	Ut = *(*int32)(unsafe.Add(a, uint32(xj)+16))
	Uu = *(*int32)(unsafe.Add(a, uint32(Ut+gs<<2)))
	xk = Uu
	goto m6
nl:
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aT))) = gt
	if 256 <= gt {
		goto nm
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = xn + 6
	if gt == 0 {
		goto G
	}
nn:
	UE = base.B2i32(bQ <= 0)
	cu = xm
no:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xo = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	kS = 0
	if cu < kS {
		aU = kS
		goto cc
	}
	UF = *(*int32)(unsafe.Add(a, uint32(xo)+4))
	if UF <= cu {
		aU = kS
		goto cc
	}
	UG = *(*int32)(unsafe.Add(a, uint32(xo)+12))
	UH = *(*int32)(unsafe.Add(a, uint32(UG+cu<<2)))
	aU = UH
cc:
	UI = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	kT = UI * cu
	gu = aT + 20 + kT
	UJ = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	UK = *(*int32)(unsafe.Add(a, uint32(UJ)+4))
	if UK <= 255 {
		goto np
	}
	xv = 0
	*(*uint16)(unsafe.Add(a, uint32(gu)+4)) = uint16(xv)
	*(*int32)(unsafe.Add(a, uint32(gu))) = xv
	if bQ <= 0 {
		goto aq
	}
	xw = 0
	gw = xw
	kW = xw
nq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UO = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	kX = int32(*(*int16)(unsafe.Add(a, uint32(aU)+4)))
	if kX < 0 {
		goto nr
	}
	xx = kX >> 5
ns:
	if uint32(kW) < uint32(xx) {
		goto nt
	}
	xz = 65535
nu:
	*(*uint16)(unsafe.Add(a, uint32(gw+(kT+(aT+26))))) = uint16(xz)
	xA = kW + 1
	if bQ != xA {
		gw = gw + 2
		kW = xA
		goto nq
	}
aq:
	xB = cu + 1
	UR = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(xB) < uint32(UR) {
		cu = xB
		goto no
	}
	goto G
mh:
	UC = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(UC)+4))
	if gt < 32768 {
		goto nl
	}
	goto mi
nm:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = bQ<<1 + 6
	goto nn
np:
	xp = 0
	*(*uint8)(unsafe.Add(a, uint32(gu)+2)) = uint8(xp)
	*(*uint16)(unsafe.Add(a, uint32(gu))) = uint16(xp)
	if bQ <= 0 {
		goto aq
	}
	xq = 0
	gv = xq
	kU = xq
nv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	UL = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	kV = int32(*(*int16)(unsafe.Add(a, uint32(aU)+4)))
	if kV < 0 {
		goto nw
	}
	xr = kV >> 5
nx:
	if uint32(gv) < uint32(xr) {
		goto ny
	}
	xt = 255
nz:
	*(*uint8)(unsafe.Add(a, uint32(gv+(kT+(aT+23))))) = uint8(xt)
	xu = gv + 1
	if bQ != xu {
		gv = xu
		kU = kU + 2
		goto nv
	}
	goto aq
nw:
	xr = UL
	goto nx
ny:
	UM = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if kV&2 != 0 {
		goto nA
	}
	xs = UM
nB:
	UN = int32(*(*uint8)(unsafe.Add(a, uint32(xs+kU))))
	xt = UN
	goto nz
nA:
	xs = aU + 6
	goto nB
nr:
	xx = UO
	goto ns
nt:
	UP = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if kX&2 != 0 {
		goto nC
	}
	xy = UP
nD:
	UQ = int32(*(*uint16)(unsafe.Add(a, uint32(xy+gw))))
	xz = UQ
	goto nu
nC:
	xy = aU + 6
	goto nD
cd:
	base.MemoryCopy(m, xI, xJ, xM)
	goto ap
x:
	goto ap
b7:
	k1 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	xD = 1
	k2 = k1 << (uint(xD) % 32)
	xE = k2 + 16
	dZ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	switch gx - xD {
	case 0:
		goto nE
	case 1:
		goto nF
	default:
	}
	k3 = (dZ+k1)<<1 + 16
ce:
	if kZ < k3 {
		goto nG
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 1416784179
	*(*uint16)(unsafe.Add(a, uint32(aV)+8)) = uint16(dZ)
	*(*uint16)(unsafe.Add(a, uint32(aV)+6)) = uint16(k1)
	xF = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	*(*uint16)(unsafe.Add(a, uint32(aV)+12)) = uint16(xF)
	UU = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+30)))
	*(*uint16)(unsafe.Add(a, uint32(aV)+10)) = uint16(UU)
	UV = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	UW = int32(uint32(UV) >> 9)
	*(*uint16)(unsafe.Add(a, uint32(aV)+14)) = uint16(UW)
	UX = int32(uint32(xF)>>8)&3840 | (int32(uint32(dZ)>>4)&61440 | (gx|xC<<6)&255)
	*(*uint16)(unsafe.Add(a, uint32(aV)+4)) = uint16(UX)
	xG = aV + 16
	if k2 != 0 {
		goto nH
	}
nI:
	UZ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	xH = 1
	xI = xG + UZ<<(uint(xH)%32)
	gy = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	xJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	switch gx - xH {
	case 0:
		goto nJ
	case 1:
		goto nK
	default:
	}
	xK = gy << 1
	if xK == 0 {
		goto x
	}
	xM = xK
	goto cd
nF:
	k3 = xE + dZ
	goto ce
nE:
	k3 = dZ<<2 + xE
	goto ce
nG:
	*(*int32)(unsafe.Add(a, uint32(k0))) = 15
	goto ap
nH:
	UY = *(*int32)(unsafe.Add(a, uint32(aB)))
	base.MemoryCopy(m, xG, UY, k2)
	goto nI
nK:
	if gy == 0 {
		goto x
	}
	base.MemoryCopy(m, xI, xJ, gy)
	goto x
nJ:
	xL = gy << 2
	if xL == 0 {
		goto x
	}
	xM = xL
	goto cd
mj:
	U1 = *(*int32)(unsafe.Add(a, uint32(n)+48))
	k4 = n + U1
	d0 = 0
	k5 = xN
nL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = 0
	if d0 < k6 {
		k7 = k6
		goto cf
	}
	U2 = *(*int32)(unsafe.Add(a, uint32(k5)+4))
	if U2 <= d0 {
		k7 = k6
		goto cf
	}
	U3 = *(*int32)(unsafe.Add(a, uint32(k5)+12))
	U4 = *(*int32)(unsafe.Add(a, uint32(U3+d0<<2)))
	k7 = U4
cf:
	*(*int32)(unsafe.Add(a, uint32(k4))) = k7
	xO = d0 + 1
	xP = *(*int32)(unsafe.Add(a, uint32(p)+124))
	U5 = *(*int32)(unsafe.Add(a, uint32(xP)+4))
	if xO < U5 {
		k4 = k4 + 4
		d0 = xO
		k5 = xP
		goto nL
	}
	goto mk
ml:
	xR = U8
	goto mm
mn:
	xS = n
	goto mo
mp:
	xT = 0
	goto mq
d3:
	xY = xW
	goto d4
nM:
	Vr = *(*int32)(unsafe.Add(a, uint32(cv)))
	Vs = *(*int32)(unsafe.Add(a, uint32(Vr)+4))
	m.StepsLeft = b - 1
	m.T0[Vs].(func(*base.Module, int32))(m, cv)
	a = m.M
	b = m.StepsLeft
	Vt = m.ExcPending
	if Vt != 0 {
		goto a
	}
	bS = bm
	bT = bn
	bU = bo
	cw = H
	bt = bR
	bV = bp
	bW = bq
	bX = br
	cx = bs
	goto m
d5:
	m.StepsLeft = b - 1
	cv = Fn22230(m, xZ, H)
	a = m.M
	b = m.StepsLeft
	Vg = m.ExcPending
	if Vg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn21883(m, 104)
	a = m.M
	b = m.StepsLeft
	Vh = m.ExcPending
	if Vh != 0 {
		goto a
	}
	if al != 0 {
		goto nN
	}
	x3 = 0
	*(*int32)(unsafe.Add(a, uint32(cv)+592)) = x3
	Vo = *(*int32)(unsafe.Add(a, uint32(H)))
	if x3 < Vo {
		goto I
	}
nO:
	*(*int32)(unsafe.Add(a, uint32(H))) = 7
I:
	Vp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < Vp {
		goto nM
	}
	bS = bm
	bT = bn
	bU = bo
	cw = H
	bt = cv
	bV = bp
	bW = bq
	bX = br
	cx = bs
	goto m
nN:
	Vi = 2
	*(*uint16)(unsafe.Add(a, uint32(al)+40)) = uint16(Vi)
	x0 = 0
	*(*int32)(unsafe.Add(a, uint32(al)+32)) = x0
	lA = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = lA
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = lA
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = x0
	Vj = 1
	*(*uint8)(unsafe.Add(a, uint32(al)+100)) = uint8(Vj)
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = lA
	*(*int32)(unsafe.Add(a, uint32(al)+36)) = 25677816
	m.StepsLeft = b - 1
	Fn22271(m, al, gA, H)
	a = m.M
	b = m.StepsLeft
	Vk = m.ExcPending
	if Vk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cv)+592)) = al
	Vl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 0 < Vl {
		goto I
	}
	Vm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(Vm)+12))
	if x1 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	x2 = Fn21883(m, x1<<2)
	a = m.M
	b = m.StepsLeft
	Vn = m.ExcPending
	if Vn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cv)+660)) = x2
	if x2 != 0 {
		goto I
	}
	goto nO
cu:
	x7 = bY + 16
	goto cv
ck:
	li = 0
	gC = q
	lj = O
	cA = E
	gD = ad
	goto K
cl:
	VU = 2
	*(*uint16)(unsafe.Add(a, uint32(ag)+40)) = uint16(VU)
	yc = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+32)) = yc
	lB = 0
	*(*int64)(unsafe.Add(a, uint32(ag))) = lB
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = lB
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = yc
	VV = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+100)) = uint8(VV)
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = lB
	*(*int32)(unsafe.Add(a, uint32(ag)+36)) = 25677816
	m.StepsLeft = b - 1
	Fn22271(m, ag, lg, cy)
	a = m.M
	b = m.StepsLeft
	VW = m.ExcPending
	if VW != 0 {
		goto a
	}
	VX = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+100)) = uint8(VX)
	*(*int32)(unsafe.Add(a, uint32(cz)+592)) = ag
	VY = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 0 < VY {
		goto l
	}
	VZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	yd = *(*int32)(unsafe.Add(a, uint32(VZ)+12))
	if yd == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ye = Fn21883(m, yd<<2)
	a = m.M
	b = m.StepsLeft
	V0 = m.ExcPending
	if V0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+660)) = ye
	if ye == 0 {
		goto cm
	}
	goto l
co:
	Wd = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = Wd + 1
	goto cp
}
func Fn14551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ag, d, ah, e, w, ai, aj, x, j, y, ak, s, z, A, al int32
	var B, am, C, l, an, ao, t, D, c, E, ap, aq, ar, F, k, G int32
	var as, H, at, f, n, o, I, J, h, K, g, au, L, N, av, aw int32
	var O, P, Q, R, ax, ay, az, S, aA, aB, T, aC, aD, aE, aF, i int32
	var U, aG, aH, u, V, W, aI, aJ, X, aK, aL, v, Y, Z, aa, aM int32
	var aN, p, aO int32
	var ab, ac, aP, ad, ae, af, q int64
	r = 0
	ag = m.G0
	d = ag - 16
	m.G0 = d
	if l3 != 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	af = 56
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if al&8 != 0 {
		l = r
		q = af
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B == 0 {
		l = r
		q = af
		goto c
	}
	m.StepsLeft = b - 1
	am = Fn26287(m, B)
	a = m.M
	b = m.StepsLeft
	C = am & 1073741823
	l = C + 1
	q = base.I64_extend_i32_u((C + 60) & 2147483640)
c:
	m.StepsLeft = b - 1
	an = Fn13946(m, l0, q)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	t = l
	D = r
	c = an
n:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	if c == 0 {
		goto g
	}
	E = 52
	if l2 == 0 {
		k = E
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if ap&2 != 0 {
		k = E
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aq != 0 {
		k = 16412
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ar != 0 {
		goto o
	}
	F = 65548
p:
	k = F
d:
	if 0 <= t {
		f = t
		goto e
	}
	G = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if as&8 != 0 {
		f = G
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H == 0 {
		f = G
		goto e
	}
	m.StepsLeft = b - 1
	at = Fn26287(m, H)
	a = m.M
	b = m.StepsLeft
	f = at&1073741823 + 1
e:
	if l2 != 0 {
		goto q
	}
	o = 52
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if I&16384 != 0 {
		goto r
	}
	J = o
s:
	if I&65536 != 0 {
		goto t
	}
	h = J
u:
	if h != 0 {
		goto v
	}
w:
	if 51 < uint32(h) {
		g = o
		goto b
	}
	K = 52 - h
	if K == 0 {
		g = o
		goto b
	}
	base.MemoryFill(m, c+h, int32(0), K)
	g = o
b:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = au&-134299649 | (k&81920 | D)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	if f != 0 {
		goto x
	}
	O = L
	P = g
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c + (P+7)&-8
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if (O|Q)&8454144 != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Q&4096 != 0 {
		goto z
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if az != 146 {
		goto A
	}
	S = 0
B:
	m.StepsLeft = b - 1
	aA = Fn14570(m, l0, R, S)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	T = aA
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = T
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if aC&1 != 0 {
		goto D
	}
E:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l2 != 0 {
		goto F
	}
	if U == 178 {
		v = i
		goto h
	}
	if i == 0 {
		goto G
	}
	X = 0
	m.StepsLeft = b - 1
	aK = Fn14551(m, l0, i, X, X)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	v = aK
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Z == Y {
		p = Y
		goto f
	}
	aa = 0
	m.StepsLeft = b - 1
	aM = Fn14551(m, l0, Z, aa, aa)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	p = aM
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
g:
	if l3 != 0 {
		goto H
	}
I:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = -1
	D = 134217728
	c = ah
	goto n
m:
	e = l1
	ab = 0
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w&131072 != 0 {
		j = 52
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ai != 0 {
		j = 28
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aj != 0 {
		goto K
	}
	x = 12
L:
	j = x
i:
	if w&2048 != 0 {
		s = j
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y == 0 {
		s = j
		goto j
	}
	m.StepsLeft = b - 1
	ak = Fn26287(m, y)
	a = m.M
	b = m.StepsLeft
	s = ak&1073741823 + j + 1
j:
	ac = base.I64_extend_i32_u((s + 7) & -8)
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != 0 {
		goto M
	}
	ad = ac
N:
	ae = ad + ab
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if A != 0 {
		e = A
		ab = ae
		goto J
	}
	l = -1
	q = ae
	goto c
K:
	x = 28
	goto L
M:
	m.StepsLeft = b - 1
	aP = Fn14732(m, z)
	a = m.M
	b = m.StepsLeft
	ad = aP + ac
	goto N
a:
	m.StepsLeft = b
	return 0
o:
	F = 16412
	goto p
q:
	n = k & 60
	if n == 0 {
		g = n
		goto b
	}
	base.MemoryCopy(m, c, l1, n)
	g = n
	goto b
r:
	J = 28
	goto s
t:
	h = 12
	goto u
v:
	base.MemoryCopy(m, c, l1, h)
	goto w
x:
	N = c + g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	if f != 0 {
		goto O
	}
P:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = aw
	P = f + g
	goto y
O:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, N, av, f)
	goto P
z:
	m.StepsLeft = b - 1
	ax = Fn14569(m, l0, R, l2)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	T = ax
	goto C
A:
	S = l2
	goto B
D:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	m.StepsLeft = b - 1
	aE = Fn14727(m, l0, c, aD)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aE
	goto E
F:
	if U == 178 {
		u = i
		goto k
	}
	if i == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	aG = Fn14551(m, l0, i, 1, d+12)
	a = m.M
	b = m.StepsLeft
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	u = aG
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if W == V {
		p = V
		goto f
	}
	m.StepsLeft = b - 1
	aI = Fn14551(m, l0, W, 1, d+12)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	p = aI
	goto f
Q:
	u = 0
	goto k
G:
	v = 0
	goto h
H:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aO
	goto I
}
func Fn14569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, A, e, d, i, j, c, B, C, D, E, F, G, H, k, I int32
	var J, l, K, L, N, n, O, P, o, Q, R, S, T, p, U, V int32
	var q, W, X, Y, Z, aa, r, s, g, t, h, ab, u, ac, v, w int32
	var ad, ae, x, af, ag, ah, y, ai, aj, z, ak int32
	_ = af
	f = 0
	A = m.G0
	e = A - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if l1 == f {
		goto b
	}
	d = l1
	i = f
	j = e
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	c = Fn13946(m, l0, 68)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	D = Fn14570(m, l0, C, l2)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	F = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.StepsLeft = b - 1
	G = Fn14682(m, l0, F, l2)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	k = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if k != 0 {
		goto d
	}
	l = 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	K = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	L = Fn14570(m, l0, K, l2)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = L
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n != 0 {
		goto f
	}
	o = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = o
	Q = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = b - 1
	R = Fn14570(m, l0, Q, l2)
	a = m.M
	b = m.StepsLeft
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(T)
	p = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if p != 0 {
		goto h
	}
	q = 0
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = q
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(X)
	Y = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = b - 1
	Z = Fn14726(m, l0, Y)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Z
	s = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	if s != 0 {
		goto j
	}
	v = 0
k:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ad != 0 {
		goto l
	}
	y = w
m:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	if y&255 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	m.StepsLeft = b - 1
	Fn14363(m, l0, c, 1)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	m.G0 = e + 32
	m.StepsLeft = b
	return ak
a:
	m.StepsLeft = b
	return 0
d:
	m.StepsLeft = b - 1
	I = Fn14551(m, l0, k, l2, 0)
	a = m.M
	b = m.StepsLeft
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = I
	goto e
f:
	m.StepsLeft = b - 1
	O = Fn14551(m, l0, n, l2, 0)
	a = m.M
	b = m.StepsLeft
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = O
	goto g
h:
	m.StepsLeft = b - 1
	U = Fn14551(m, l0, p, l2, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = U
	goto i
j:
	g = s
	t = e + 4
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	h = Fn14727(m, l0, 0, g)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	if h == 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if u != 0 {
		g = u
		t = h + 36
		goto p
	}
q:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = ac
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if z != 0 {
		d = z
		i = c
		j = c + 44
		goto c
	}
	goto b
l:
	if w&255 != 0 {
		goto r
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 8650
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8651
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	m.StepsLeft = b - 1
	af = Fn14402(m, e+4, c)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	y = ah
	goto m
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ae
	goto o
}
func Fn14570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, F, G, H, I, J, K, L, q, e, N, O, P, Q, i, j int32
	var f, z, g, k, h, d, R, S, r, T, l, U, V, s, t, A int32
	var n, o, u, v, W, w, X, Y, Z, aa, p, x, B, C, ab, ac int32
	var D, ad, y int32
	var E int64
	c = 0
	if l1 == c {
		y = c
		goto d
	}
	if l0 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if uint32(F) <= uint32(l1) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(G) <= uint32(l1) {
		q = 128
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(l1) < uint32(H) {
		goto b
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+318)))
	q = I
e:
	m.StepsLeft = b - 1
	e = Fn13946(m, l0, base.I64_extend_i32_s(q))
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if e == 0 {
		y = c
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < Q {
		goto g
	}
h:
	y = e
d:
	m.StepsLeft = b
	return y
b:
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	L = m.ExcPending
	if L == 0 {
		q = K
		goto e
	}
a:
	m.StepsLeft = b
	return 0
g:
	i = c
	j = c
	f = c
	z = c
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = e + j
	k = j + (l1 + 8)
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	d = Fn14551(m, l0, h, l2, 0)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(d == 0)|base.B2i32(S != 178) != 0 {
		n = i
		o = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r != 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if f != l {
		goto l
	}
	t = i
	A = f
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	n = t
	o = A
c:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if v == u {
		x = u
		goto f
	}
	m.StepsLeft = b - 1
	W = Fn26287(m, v)
	a = m.M
	b = m.StepsLeft
	w = W + 1
	E = base.I64_extend_i32_u(w)
	if l0 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Z = Fn13932(m, E)
	a = m.M
	b = m.StepsLeft
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = Z
o:
	if p == 0 {
		x = u
		goto f
	}
	if w != 0 {
		goto p
	}
q:
	x = p
f:
	B = 12
	*(*int32)(unsafe.Add(a, uint32(g+B))) = x
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(g+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ac
	D = z + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D < ad {
		i = n
		j = j + C
		f = o
		z = D
		goto i
	}
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	n = i
	o = f
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	T = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = r
	o = T
	goto c
l:
	if l != 0 {
		goto r
	}
	s = 0
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	t = s
	A = l
	goto m
r:
	m.StepsLeft = b - 1
	U = Fn14551(m, l0, l, l2, 0)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = U
	goto s
n:
	m.StepsLeft = b - 1
	X = Fn13946(m, l0, E)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = X
	goto o
p:
	base.MemoryCopy(m, p, v, w)
	goto q
}
func Fn14682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, an, h, ao, L, ap, i, N, e, O, c, aq, ar, as, at, au int32
	var av, P, aw, ax, ay, j, az, aA, aB, aC, aD, s, aE, aF, aG, t int32
	var aH, aI, aJ, aK, u, d, Q, R, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, S, a3, a4, k, a5, v int32
	var a6, w, a7, a8, a9, ba, l, f, n, T, x, bb, y, bc, bd, be int32
	var bf, o, z, A, bg, B, bh, bi, bj, bk, p, C, U, bl, V, D int32
	var E, bm, F, bn, bo, bp, bq, q, G, W, br, bs, bt, X, bu, Y int32
	var H, bv, bw, Z, r, bx, aa, I, by, bz, bA, ab, bB, bC, J, ac int32
	var ad, bD, K int32
	var ae, af, ag, ah, bE, ai, aj, ak, al, am, bF int64
	_, _, _ = aF, aX, aZ
	g = 0
	if l1 == g {
		K = g
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	h = Fn13946(m, l0, base.I64_extend_i32_u(an*48|8))
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if h == 0 {
		K = g
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ap {
		goto n
	}
o:
	K = h
d:
	m.StepsLeft = b
	return K
a:
	m.StepsLeft = b
	return 0
n:
	i = g
	N = g
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = h + i
	O = 20
	c = l1 + i
	aq = *(*int32)(unsafe.Add(a, uint32(c+O)))
	*(*int32)(unsafe.Add(a, uint32(e+O))) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+21))))
	if ar&4 != 0 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+52)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+23))))
	if a5&1 != 0 {
		goto r
	}
	v = 0
	if k == v {
		f = v
		goto c
	}
	m.StepsLeft = b - 1
	a6 = Fn26287(m, k)
	a = m.M
	b = m.StepsLeft
	w = a6 + 1
	aj = base.I64_extend_i32_u(w)
	if l0 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	a9 = Fn13932(m, aj)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	l = a9
t:
	if l == 0 {
		f = v
		goto c
	}
	if w != 0 {
		goto u
	}
v:
	f = l
c:
	*(*int32)(unsafe.Add(a, uint32(e+52))) = f
	n = 0
	T = 8
	x = *(*int32)(unsafe.Add(a, uint32(c+T)))
	if x == n {
		z = n
		goto e
	}
	m.StepsLeft = b - 1
	bb = Fn26287(m, x)
	a = m.M
	b = m.StepsLeft
	y = bb + 1
	ak = base.I64_extend_i32_u(y)
	if l0 != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	be = Fn13932(m, ak)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = be
x:
	if o == 0 {
		z = 0
		goto e
	}
	if y != 0 {
		goto y
	}
z:
	z = o
e:
	*(*int32)(unsafe.Add(a, uint32(e+T))) = z
	A = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if A == 0 {
		C = n
		goto f
	}
	m.StepsLeft = b - 1
	bg = Fn26287(m, A)
	a = m.M
	b = m.StepsLeft
	B = bg + 1
	al = base.I64_extend_i32_u(B)
	if l0 != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bj = Fn13932(m, al)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	p = bj
B:
	if p == 0 {
		C = n
		goto f
	}
	if B != 0 {
		goto C
	}
D:
	C = p
f:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = C
	U = 24
	bl = *(*int32)(unsafe.Add(a, uint32(c+U)))
	*(*int32)(unsafe.Add(a, uint32(e+U))) = bl
	V = int32(*(*uint16)(unsafe.Add(a, uint32(e+21))))
	if V&2 != 0 {
		goto E
	}
	if V&8 != 0 {
		goto F
	}
	X = 40
	bu = *(*int32)(unsafe.Add(a, uint32(c+X)))
	*(*int32)(unsafe.Add(a, uint32(e+X))) = bu
g:
	Y = 44
	H = *(*int32)(unsafe.Add(a, uint32(c+Y)))
	*(*int32)(unsafe.Add(a, uint32(e+Y))) = H
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+22))))
	if bv&2 != 0 {
		goto G
	}
H:
	Z = 16
	r = *(*int32)(unsafe.Add(a, uint32(c+Z)))
	*(*int32)(unsafe.Add(a, uint32(e+Z))) = r
	if r != 0 {
		goto I
	}
J:
	aa = 48
	I = *(*int32)(unsafe.Add(a, uint32(c+aa)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+22))))
	if by&8 != 0 {
		goto K
	}
	ab = 0
	if I == ab {
		J = ab
		goto h
	}
	m.StepsLeft = b - 1
	bB = Fn14551(m, l0, I, l2, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	J = bB
h:
	*(*int32)(unsafe.Add(a, uint32(e+aa))) = J
	ac = 32
	bF = *(*int64)(unsafe.Add(a, uint32(c+ac)))
	*(*int64)(unsafe.Add(a, uint32(e+ac))) = bF
	ad = N + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ad < bD {
		i = i + 48
		N = ad
		goto p
	}
	goto o
q:
	if l0 != 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, _consts[7]))
	if au != 0 {
		goto M
	}
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	u = aJ
N:
	if u == 0 {
		goto b
	}
	d = u
i:
	Q = *(*int32)(unsafe.Add(a, uint32(c+52)))
	bE = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bE
	ai = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	m.StepsLeft = b - 1
	R = Fn14569(m, l0, base.I32_wrap_i64(ai), l2)
	a = m.M
	b = m.StepsLeft
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		f = d
		goto c
	}
	if l0 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if uint32(aM) <= uint32(d) {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aN) <= uint32(d) {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if uint32(d) < uint32(aP) {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
b:
	S = e + 21
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	a4 = a3 & 65531
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(a4)
	f = 0
	goto c
L:
	m.StepsLeft = b - 1
	as = Fn13946(m, l0, 16)
	a = m.M
	b = m.StepsLeft
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = as
	goto N
M:
	av = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	P = m.T0[av].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(ax) <= 15 {
		goto P
	}
Q:
	ae = *(*int64)(unsafe.Add(a, _consts[11]))
	if ae <= 0 {
		goto l
	}
	af = int64(*(*uint32)(unsafe.Add(a, _consts[12])))
	ag = base.I64_extend_i32_s(P)
	if ae-ag <= af {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
l:
	ay = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	j = m.T0[ay].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	s = aB + aD
	*(*int32)(unsafe.Add(a, _consts[12])) = s
	aE = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(aE) < uint32(s) {
		goto S
	}
T:
	aF = 75669876
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	t = aG + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = t
	aH = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(t) <= uint32(aH) {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = t
	d = j
	goto i
P:
	*(*int32)(unsafe.Add(a, _consts[10])) = 16
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[13])) = 1
	ah = *(*int64)(unsafe.Add(a, _consts[17]))
	if base.B2i32(ah == 0)|base.B2i32(af < ah-ag) != 0 {
		goto l
	}
	goto b
S:
	*(*int32)(unsafe.Add(a, _consts[14])) = s
	goto T
j:
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	if aT != 0 {
		goto U
	}
V:
	a1 = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	m.T0[a1].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
k:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if aR == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn13926(m, l0, d)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
O:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = d
	goto b
U:
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 75669840
	aY = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = aY - aV
	aZ = 75669876
	a0 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = a0 - 1
	goto V
r:
	f = k
	goto c
s:
	m.StepsLeft = b - 1
	a7 = Fn13946(m, l0, aj)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	l = a7
	goto t
u:
	base.MemoryCopy(m, l, k, w)
	goto v
w:
	m.StepsLeft = b - 1
	bc = Fn13946(m, l0, ak)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	o = bc
	goto x
y:
	base.MemoryCopy(m, o, x, y)
	goto z
A:
	m.StepsLeft = b - 1
	bh = Fn13946(m, l0, al)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	p = bh
	goto B
C:
	base.MemoryCopy(m, p, A, B)
	goto D
E:
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if E == D {
		G = D
		goto m
	}
	m.StepsLeft = b - 1
	bm = Fn26287(m, E)
	a = m.M
	b = m.StepsLeft
	F = bm + 1
	am = base.I64_extend_i32_u(F)
	if l0 != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	bp = Fn13932(m, am)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	q = bp
X:
	if q == 0 {
		G = D
		goto m
	}
	if F != 0 {
		goto Y
	}
Z:
	G = q
m:
	*(*int32)(unsafe.Add(a, uint32(e+40))) = G
	goto g
W:
	m.StepsLeft = b - 1
	bn = Fn13946(m, l0, am)
	a = m.M
	b = m.StepsLeft
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	q = bn
	goto X
Y:
	base.MemoryCopy(m, q, E, F)
	goto Z
F:
	W = 40
	br = *(*int32)(unsafe.Add(a, uint32(c+W)))
	m.StepsLeft = b - 1
	bs = Fn14570(m, l0, br, l2)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+W))) = bs
	goto g
G:
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
	goto H
I:
	bx = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = bx + 1
	goto J
K:
	m.StepsLeft = b - 1
	bz = Fn14730(m, l0, I)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	J = bz
	goto h
}
func Fn14726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, y, i, z, A, B, C, c, o, e, p, f, q, g, D, E int32
	var F, r, G, H, I, s, t, j, J, k, K, L, N, O, h, l int32
	var u, P, v, Q, n int32
	var w, x int64
	d = 0
	if l1 == d {
		n = d
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = y*24 + 12
	w = base.I64_extend_i32_u(i)
	if l0 != 0 {
		goto d
	}
	m.StepsLeft = a - 1
	B = Fn13932(m, w)
	b = m.M
	a = m.StepsLeft
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
e:
	if c == 0 {
		n = d
		goto b
	}
	if i != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	*(*int32)(unsafe.Add(b, uint32(c))) = o
	if 0 < o {
		goto h
	}
i:
	n = c
b:
	m.StepsLeft = a
	return n
d:
	m.StepsLeft = a - 1
	z = Fn13946(m, l0, w)
	b = m.M
	a = m.StepsLeft
	A = m.ExcPending
	if A == 0 {
		c = z
		goto e
	}
a:
	m.StepsLeft = a
	return 0
f:
	base.MemoryFill(m, c, int32(0), i)
	goto g
h:
	e = 0
	p = d
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = e + c
	q = 20
	g = l1 + e
	D = *(*int32)(unsafe.Add(b, uint32(g+q)))
	m.StepsLeft = a - 1
	E = Fn14569(m, l0, D, 0)
	b = m.M
	a = m.StepsLeft
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f+q))) = E
	r = 16
	G = *(*int32)(unsafe.Add(b, uint32(g+r)))
	m.StepsLeft = a - 1
	H = Fn14570(m, l0, G, 0)
	b = m.M
	a = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f+r))) = H
	s = 12
	t = 0
	j = *(*int32)(unsafe.Add(b, uint32(g+s)))
	if j == t {
		l = t
		goto c
	}
	m.StepsLeft = a - 1
	J = Fn26287(m, j)
	b = m.M
	a = m.StepsLeft
	k = J + 1
	x = base.I64_extend_i32_u(k)
	if l0 != 0 {
		goto k
	}
	m.StepsLeft = a - 1
	N = Fn13932(m, x)
	b = m.M
	a = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = N
l:
	if h == 0 {
		l = 0
		goto c
	}
	if k != 0 {
		goto m
	}
n:
	l = h
c:
	*(*int32)(unsafe.Add(b, uint32(f+s))) = l
	u = 32
	P = int32(*(*uint8)(unsafe.Add(b, uint32(g+u))))
	*(*uint8)(unsafe.Add(b, uint32(f+u))) = uint8(P)
	v = p + 1
	Q = *(*int32)(unsafe.Add(b, uint32(l1)))
	if v < Q {
		e = e + 24
		p = v
		goto j
	}
	goto i
k:
	m.StepsLeft = a - 1
	K = Fn13946(m, l0, x)
	b = m.M
	a = m.StepsLeft
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = K
	goto l
m:
	base.MemoryCopy(m, h, j, k)
	goto n
}
func Fn14727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, J, K, L, N, t, O, P, Q, f, R, S, T, U, V, i int32
	var W, X, Y, j, Z, aa, ab, ac, k, c, l, n, ad, o, ae, af int32
	var ag, ah, g, p, q, ai, r, aj, ak, al, am, h, s, u, v, an int32
	var ao, w, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, x int32
	var y, aC, aD, z, A, B, aE, aF, C, aG, e int32
	var D, E, F, G, H, I, aH int64
	_ = X
	d = 0
	if l2 == d {
		e = d
		goto b
	}
	if l0 != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	if L != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = ab
i:
	if k == 0 {
		e = d
		goto b
	}
	c = k
c:
	l = 0
	base.MemoryFill(m, c, l, int32(100))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == l {
		p = l
		goto d
	}
	m.StepsLeft = b - 1
	ad = Fn26287(m, n)
	a = m.M
	b = m.StepsLeft
	o = ad + 1
	H = base.I64_extend_i32_u(o)
	if l0 != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	ag = Fn13932(m, H)
	a = m.M
	b = m.StepsLeft
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	g = ag
k:
	if g == 0 {
		p = 0
		goto d
	}
	if o != 0 {
		goto l
	}
m:
	p = g
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if q == 0 {
		s = d
		goto e
	}
	m.StepsLeft = b - 1
	ai = Fn26287(m, q)
	a = m.M
	b = m.StepsLeft
	r = ai + 1
	I = base.I64_extend_i32_u(r)
	if l0 != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	al = Fn13932(m, I)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = al
o:
	if h == 0 {
		s = d
		goto e
	}
	if r != 0 {
		goto p
	}
q:
	s = h
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	u = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if u != 0 {
		goto r
	}
	w = 0
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = w
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	m.StepsLeft = b - 1
	ar = Fn14570(m, l0, aq, 0)
	a = m.M
	b = m.StepsLeft
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	at = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	m.StepsLeft = b - 1
	au = Fn14570(m, l0, at, 0)
	a = m.M
	b = m.StepsLeft
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = au
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aw)
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+17)))
	*(*uint16)(unsafe.Add(a, uint32(c)+17)) = uint16(ax)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l2)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+96)))
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(aB)
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if x != 0 {
		goto t
	}
	z = 0
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if A != 0 {
		goto v
	}
	C = 0
w:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+19)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(aG)
	e = c
b:
	m.StepsLeft = b
	return e
g:
	m.StepsLeft = b - 1
	J = Fn13946(m, l0, 100)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K == 0 {
		k = J
		goto i
	}
a:
	m.StepsLeft = b
	return 0
h:
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	t = m.T0[N].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(P) <= 99 {
		goto x
	}
y:
	D = *(*int64)(unsafe.Add(a, _consts[11]))
	if D <= 0 {
		goto f
	}
	E = int64(*(*uint32)(unsafe.Add(a, _consts[12])))
	F = base.I64_extend_i32_s(t)
	if D-F <= E {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
f:
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	f = m.T0[Q].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		e = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	i = T + V
	*(*int32)(unsafe.Add(a, _consts[12])) = i
	W = *(*int32)(unsafe.Add(a, _consts[14]))
	if uint32(W) < uint32(i) {
		goto A
	}
B:
	X = 75669876
	Y = *(*int32)(unsafe.Add(a, _consts[15]))
	j = Y + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = j
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(j) <= uint32(Z) {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = j
	c = f
	goto c
x:
	*(*int32)(unsafe.Add(a, _consts[10])) = 100
	goto y
z:
	*(*int32)(unsafe.Add(a, _consts[13])) = 1
	G = *(*int64)(unsafe.Add(a, _consts[17]))
	if base.B2i32(G == 0)|base.B2i32(E < G-F) != 0 {
		goto f
	}
	e = d
	goto b
A:
	*(*int32)(unsafe.Add(a, _consts[14])) = i
	goto B
j:
	m.StepsLeft = b - 1
	ae = Fn13946(m, l0, H)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = ae
	goto k
l:
	base.MemoryCopy(m, g, n, o)
	goto m
n:
	m.StepsLeft = b - 1
	aj = Fn13946(m, l0, I)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = aj
	goto o
p:
	base.MemoryCopy(m, h, q, r)
	goto q
r:
	v = 0
	m.StepsLeft = b - 1
	an = Fn14551(m, l0, u, v, v)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = an
	goto s
t:
	y = 0
	m.StepsLeft = b - 1
	aC = Fn14551(m, l0, x, y, y)
	a = m.M
	b = m.StepsLeft
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = aC
	goto u
v:
	B = 0
	m.StepsLeft = b - 1
	aE = Fn14551(m, l0, A, B, B)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	C = aE
	goto w
}
