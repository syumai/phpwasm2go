package p2

import (
	base "github.com/syumai/phpwasm2go/base"
	"unsafe"
)

func Fn642(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var fu, aes, vu, aet, F, g, hw, U, dy, d, p, cT, T, s, q, f int32
	var c1, dp, dg, aeu, b, hx, bW, a3, bz, By, aev, pM, vv, aew, aex, Bz int32
	var gD, vw, BA, dJ, j8, hy, BB, aey, vx, aez, aeA, aeB, aeC, aeD, BC, pN int32
	var aeE, aeF, BD, aeG, aeH, BE, BF, aeI, aeJ, BG, BH, BI, aeK, BJ, aeL, BK int32
	var BL, aeM, pO, lG, BM, iK, vy, iL, aeN, aeO, BN, BO, aeP, aeQ, vz, lH int32
	var gd, lI, lJ, aeR, aeS, BP, j9, BQ, vA, vB, hz, hA, gE, vC, vD, BR int32
	var ge, aeT, lK, pP, aeU, aeV, BS, vE, BT, BU, pQ, aeW, vF, vG, vH, BV int32
	var BW, BX, vI, BY, vJ, pR, BZ, aeX, aeY, aeZ, ae0, pS, ae1, ae2, B0, ae3 int32
	var ae4, ae5, ae6, vK, B1, B2, pT, vL, B3, lL, lM, ae7, B4, B5, ae8, B6 int32
	var ae9, B7, afa, afb, B8, afc, afd, lN, pU, afe, aff, B9, vM, iM, afg, lO int32
	var afh, afi, afj, Ca, Cb, lP, vN, Cc, afk, afl, afm, vO, pV, afn, Cd, Ce int32
	var afo, Cf, Cg, vP, afp, afq, afr, afs, Ch, vQ, aft, eQ, hB, pW, afu, Ci int32
	var pX, vR, pY, afv, Cj, pZ, vS, p0, afw, vT, p1, vU, p2, afx, Ck, Cl int32
	var iN, iO, lQ, afy, p3, vV, afz, Cm, Cn, Co, Cp, vW, Cq, vX, ka, kb int32
	var p4, Cr, afA, Cs, Ct, vY, er, afB, afC, Cu, Cv, vZ, lR, v0, lS, v1 int32
	var Cw, afD, afE, v2, Cx, Cy, Cz, v3, v4, afF, afG, afH, CA, afI, CB, CC int32
	var CD, hC, CE, CF, v5, afJ, afK, lT, lU, afL, CG, afM, afN, afO, afP, afQ int32
	var afR, afS, lV, afT, CH, afU, CI, afV, afW, lW, p5, afX, afY, CJ, v6, afZ int32
	var af0, CK, p6, CL, CM, CN, af1, af2, af3, eR, c2, es, eS, lX, v7, CO int32
	var CP, CQ, p7, lY, CR, iP, v8, iQ, CS, CT, af4, af5, CU, CV, CW, CX int32
	var v9, p8, CY, CZ, wa, af6, iR, wb, wc, C0, p9, C1, wd, af7, af8, we int32
	var kc, C2, af9, qa, C3, wf, aga, wg, kd, C4, qb, C5, wh, agb, wi, ke int32
	var C6, kf, qc, hD, qd, wj, C7, wk, wl, wm, qe, C8, wn, wo, agc, agd int32
	var age, agf, agg, wp, iS, lZ, agh, C9, agi, kg, iT, agj, agk, l2, agl, Da int32
	var agm, Db, Dc, qf, agn, wq, wr, Dd, ago, agp, De, agq, agr, Df, Dg, ags int32
	var agt, Dh, Di, Dj, l3, Dk, Dl, fv, l4, Dm, qg, agu, Dn, Do, agv, Dp int32
	var agw, agx, Dq, agy, Dr, agz, agA, agB, Ds, qh, hE, Dt, l5, Du, ws, iU int32
	var l6, agC, eT, Dv, agD, Dw, l7, agE, agF, agG, agH, Dx, agI, agJ, Dy, agK int32
	var Dz, agL, DA, DB, agM, DC, l8, DD, agN, agO, DE, DF, agP, agQ, qi, dh int32
	var eh, qj, agR, agS, DG, kh, DH, wt, wu, hF, qk, gF, wv, ww, DI, l9 int32
	var agT, ma, ql, agU, agV, DJ, wx, DK, DL, qm, agW, wy, wz, wA, DM, DN int32
	var DO, wB, DP, wC, qn, DQ, agX, agY, agZ, ag0, mb, ag1, ag2, DR, DS, ag3 int32
	var DT, DU, ag4, DV, wD, ag5, DW, qo, wE, mc, DX, md, iV, ag6, wF, DY int32
	var wG, ag7, ag8, DZ, ag9, aha, D0, ahb, ahc, ahd, ahe, ahf, ahg, ahh, ahi, me int32
	var qp, ahj, ahk, D1, wH, qq, D2, D3, D4, mf, hG, D5, mg, D6, wI, iW int32
	var mh, ahl, eU, D7, ahm, D8, mi, ahn, aho, D9, ahp, ahq, Ea, ahr, ahs, Eb int32
	var aht, Ec, ahu, Ed, Ee, ahv, Ef, mj, Eg, gG, Eh, Ei, ahw, ahx, Ej, Ek int32
	var ahy, El, Em, En, wJ, wK, Eo, Ep, eV, gf, wL, ahz, Eq, wM, wN, Er int32
	var ahA, ahB, Es, qr, mk, hH, Et, Eu, Ev, ml, Ew, wO, iX, mm, ahC, eW int32
	var Ex, ahD, Ey, mn, ahE, ahF, Ez, ahG, ahH, EA, ahI, ahJ, EB, ahK, EC, ED int32
	var ahL, EE, mo, EF, EG, ahM, EH, dP, dQ, qs, ahN, gH, ahO, ahP, EI, EJ int32
	var ahQ, EK, EL, EM, qt, wP, EN, EO, ki, qu, kj, wQ, EP, wR, ahR, ahS int32
	var ahT, EQ, qv, ER, eX, ahU, qw, wS, ahV, ahW, ES, ahX, ahY, ET, EU, wT int32
	var wU, EV, ahZ, ah0, EW, ah1, ah2, EX, EY, ah3, EZ, qx, ah4, qy, kk, E0 int32
	var qz, mp, qA, ah5, mq, ah6, ah7, E1, ah8, ah9, aia, qB, wV, kl, mr, aib int32
	var aic, wW, E2, aid, aie, aif, aig, aih, wX, wY, E3, aii, ms, qC, aij, aik int32
	var E4, wZ, E5, ail, aim, E6, w0, E7, mt, w1, w2, E8, ain, E9, Fa, Fb int32
	var qD, Fc, gI, Fd, Fe, Ff, Fg, Fh, Fi, Fj, qE, mu, Fk, aio, Fl, Fm int32
	var Fn, Fo, Fp, Fq, Fr, Fs, Ft, Fu, Fv, qF, mv, Fw, aip, Fx, Fy, Fz int32
	var FA, FB, FC, FD, qG, mw, FE, aiq, FF, FG, FH, FI, FJ, FK, FL, FM int32
	var FN, FO, FP, FQ, FR, FS, FT, qH, mx, FU, air, FV, FW, FX, FY, FZ int32
	var F0, F1, F2, F3, F4, F5, F6, F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf int32
	var Gg, Gh, Gi, qI, my, Gj, ais, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr, Gs int32
	var qJ, mz, Gt, ait, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, GF int32
	var GG, qK, mA, GH, aiu, GI, GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS int32
	var GT, GU, GV, GW, GX, GY, GZ, G1, qL, mB, G2, aiv, G3, G4, G5, G6 int32
	var G7, G8, G9, Ha, Hb, Hc, Hd, He, Hf, Hg, Hh, Hi, Hj, qM, mC, Hk int32
	var aiw, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs, Ht, Hu, Hv, qN, mD, Hw, aix int32
	var Hx, Hy, Hz, HA, HB, HC, HD, mE, gJ, gg, aiy, HE, HF, w3, w4, w5 int32
	var G, t, qO, iY, H, aB, eY, E, I, k, J, K, L, N, O, u int32
	var P, Q, R, w6, mF, HG, gK, w7, qP, HH, cm, w8, km, mG, mH, dK int32
	var bx, fw, c3, et, mI, hI, iZ, qQ, bs, bw, mJ, mK, HI, w9, qR, gL int32
	var fx, i0, HJ, cU, bX, dL, eu, xa, aS, gM, i1, dz, ei, cR, dM, mL int32
	var gh, gN, gi, mM, i2, gj, gO, i3, gP, bu, eZ, i4, mN, HK, HL, ev int32
	var HM, HN, xb, xc, HO, HP, HQ, gQ, gR, gS, gk, HR, HS, gl, di, mO int32
	var kn, aiz, ko, qS, kp, qT, hJ, qU, ej, gT, HT, HU, HV, qV, HW, HX int32
	var HY, qW, gm, mP, i5, qX, qY, i6, i7, hK, i8, hL, i9, c4, fy, HZ int32
	var aiA, qZ, H0, H1, gU, H2, aiB, H3, H4, H5, H6, H7, H8, H9, Ia, Ib int32
	var Ic, Id, Ie, If, Ig, Ih, Ii, Ij, Ik, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, q0, q1, Il, q2, Im int32
	var q3, In, q4, kq, q5, q6, q7, q8, q9, ra, rb, rc, rd, Io, xd, re int32
	var aiC, rf, xe, Ip, Iq, aiD, kr, Ir, rg, ks, hM, e0, e1, hN, hO, hP int32
	var e2, hQ, hR, hS, hT, hU, e3, hV, hW, hX, aiE, aiF, aiG, Is, ja, jb int32
	var jc, jd, je, b1, b2, ct, b3, cn, b4, co, b5, bZ, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, aiH, jf, rh, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, It, Iu, Iv, ri, mQ, Iw int32
	var aiI, Ix, Iy, Iz, IA, IB, IC, ID, rj, mR, IE, aiJ, IF, IG, IH, rk int32
	var mS, II, aiK, IJ, IK, IL, fz, IM, IN, IO, IP, IQ, IR, IS, IT, IU int32
	var rl, mT, IV, aiL, IW, IX, IY, IZ, I0, I1, I2, kt, gn, hY, I3, I4 int32
	var I5, I6, I7, rm, mU, I8, aiM, I9, Ja, Jb, Jc, Jd, Je, Jf, rn, mV int32
	var Jg, aiN, Jh, ro, mW, Ji, aiO, Jj, Jk, Jl, Jm, Jn, Jo, Jp, rp, mX int32
	var Jq, aiP, Jr, Js, Jt, Ju, Jv, rq, mY, Jw, aiQ, hZ, h0, Jx, aiR, Jy int32
	var mZ, aiS, aiT, Jz, aiU, aiV, JA, aiW, aiX, JB, aiY, aiZ, JC, JD, xf, rr int32
	var JE, JF, JG, JH, ai0, JI, ai1, JJ, JK, ai2, JL, JM, m0, JN, gV, fA int32
	var m1, h1, m2, JO, JP, JQ, JR, gW, JS, JT, JU, JV, JW, rs, m3, JX int32
	var ai3, JY, rt, m4, JZ, ai4, J0, gX, J1, J2, J3, J4, J5, ru, m5, J6 int32
	var ai5, J7, fB, J8, J9, Ka, rv, m6, Kb, ai6, m7, Kc, ai7, Kd, h2, Ke int32
	var Kf, Kg, Kh, Ki, Kj, Kk, rw, m8, Kl, ai8, Km, Kn, Ko, Kp, Kq, Kr int32
	var Ks, rx, m9, Kt, ai9, Ku, h3, Kv, gY, Kw, gZ, Kx, Ky, Kz, KA, KB int32
	var KC, KD, ry, g0, xg, aja, KE, rz, na, KF, ajb, KG, KH, KI, KJ, KK int32
	var KL, KM, KN, KO, KP, KQ, rA, g1, xh, ajc, KR, KS, KT, KU, KV, rB int32
	var g2, xi, ajd, rC, aje, ajf, ajg, ajh, KW, rD, aji, ajj, ajk, ajl, KX, rE int32
	var ajm, ajn, ajo, ajp, KY, KZ, h4, K0, K1, K2, K3, K4, K5, K6, K7, K8 int32
	var K9, La, Lb, Lc, xj, nb, Ld, ajq, Le, rF, nc, Lf, ajr, ku, rG, Lg int32
	var Lh, nd, Li, ew, ne, h5, Lj, dA, Lk, Ll, Lm, Ln, Lo, Lp, Lq, Lr int32
	var Ls, Lt, Lu, Lv, Lw, Lx, Ly, rH, nf, Lz, ajs, LA, LB, LC, LD, LE int32
	var rI, ng, LF, ajt, LG, ex, LH, LI, LJ, LK, LL, LM, LN, kv, gp, h6 int32
	var LO, LP, LQ, LR, LS, LT, LU, LV, LW, LX, LY, rJ, nh, LZ, aju, L0 int32
	var L2, Ma, Mb, Mc, Md, Me, rK, ni, Mf, ajv, Mg, Mh, Mi, h7, Mj, Mk int32
	var Ml, Mm, Mn, Mo, Mp, Mq, Mr, rL, nj, Ms, ajw, Mt, Mu, Mv, Mw, Mx int32
	var My, Mz, rM, nk, MA, ajx, nl, MB, ajy, MC, h8, MD, ME, MF, MG, MH int32
	var MI, MJ, rN, nm, MK, ajz, ML, MM, MN, rO, nn, MO, ajA, MP, dB, no int32
	var MQ, ajB, MR, MS, MT, MU, MV, MW, MX, MY, MZ, M0, M1, rP, np, M2 int32
	var ajC, M3, h9, ey, e4, M4, M5, M6, M7, M8, rQ, nq, M9, ajD, Na, Nb int32
	var Nc, Nd, Ne, ia, ez, e5, Nf, rR, nr, Ng, ajE, Nh, g3, Ni, Nj, Nk int32
	var rS, ns, Nl, ajF, Nm, g4, Nn, ib, No, g5, Np, rT, nt, Nq, ajG, Nr int32
	var Ns, Nt, ic, eA, e6, Nu, Nv, Nw, Nx, Ny, rU, nu, Nz, ajH, NA, NB int32
	var xk, e7, NC, ND, NE, rV, nv, NF, ajI, NG, NH, NI, NJ, NK, NL, NM int32
	var rW, nw, NN, ajJ, NO, NP, NQ, NR, NS, NT, NU, NV, NW, NX, NY, NZ int32
	var rX, nx, N0, ajK, N1, N2, N3, id, eB, e8, N4, rY, ny, N5, ajL, N6 int32
	var N7, N8, N9, Oa, Ob, Oc, Od, Oe, rZ, nz, Of, ajM, Og, Oh, Oi, Oj int32
	var Ok, Ol, Om, r0, nA, On, ajN, Oo, r1, nB, Op, ajO, Oq, Or, Os, Ot int32
	var Ou, r2, nC, Ov, ajP, Ow, xl, xm, ah, w, r3, ie, aT, nD, d9, aj int32
	var ea, j, aU, aV, aW, aX, aY, x, aZ, a0, a1, da, nE, dj, Ox, nF int32
	var nG, ig, ajQ, Oy, nH, ajR, Oz, ajS, OA, ajT, OB, OC, ajU, OD, bt, dq int32
	var al, OE, cv, fC, ba, dk, jg, r4, OF, r5, nI, OG, OH, OI, OJ, cf int32
	var jh, ih, ji, jj, OK, OL, OM, kw, a9, jk, ii, jl, ajV, az, aC, aD int32
	var aE, kx, nJ, ON, OO, xn, OP, ij, ik, il, OQ, ay, l, eb, bo, cV int32
	var aI, db, jm, ky, OR, nK, r6, OS, ajW, OT, OU, im, OV, OW, r7, dr int32
	var kz, r8, kA, OX, in, r9, OY, xo, bT, kB, sa, cw, ek, aL, c5, nL int32
	var OZ, nM, fD, nN, xp, dC, g6, O0, O1, O2, e9, g7, xq, jn, O3, O4 int32
	var dD, g8, xr, O5, O6, fa, g9, xs, O7, O8, dE, ha, xt, O9, Pa, fb int32
	var hb, xu, Pb, Pc, ds, hc, xv, Pd, Pe, hd, xw, Pf, Pg, kC, sb, kD int32
	var sc, kE, sd, kF, se, jo, sf, sg, kG, sh, jp, si, sj, sk, Ph, nO int32
	var nP, kH, Pi, sl, Pj, Pk, sm, dN, dO, dF, he, Pl, Pm, Pn, Po, fc int32
	var hf, xx, Pp, Pq, dc, hg, xy, Pr, Ps, el, hh, xz, Pt, Pu, hi, xA int32
	var Pv, Pw, nQ, eC, fd, hj, xB, Px, Py, nR, Pz, xC, dd, de, df, nS int32
	var nT, io, PA, PB, fe, jq, ip, jr, iq, js, ir, jt, is, ju, gq, jv int32
	var jw, it, jx, gr, jy, jz, kI, hk, jA, iu, jB, sn, PC, PD, so, PE int32
	var xD, xE, xF, bp, bq, br, aJ, aF, aG, xG, jC, sp, PF, PG, sq, sr int32
	var xH, ss, ajX, st, xI, PH, PI, PJ, kJ, PK, su, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, fE, ajY, PL int32
	var iv, ajZ, PM, aj0, PN, aj1, PO, aj2, PP, aj3, PQ, aj4, PR, PS, aj5, PT int32
	var PU, PV, PW, aj6, hl, hm, aN, aO, aM, aP, aQ, aR, PX, ec, PY, iw int32
	var nU, PZ, aj7, P0, P1, P2, P3, P4, P5, P6, sv, nV, P7, aj8, P8, P9 int32
	var Qa, Qb, Qc, Qd, Qe, sw, nW, Qf, aj9, Qg, sx, nX, Qh, aka, Qi, fF int32
	var Qj, eD, Qk, Ql, Qm, Qn, Qo, Qp, Qq, Qr, Qs, sy, nY, Qt, akb, Qu int32
	var Qv, Qw, sz, nZ, Qx, akc, Qy, hn, Qz, QA, QB, sA, n0, QC, akd, QD int32
	var QE, QF, sB, n1, QG, ake, QH, QI, QJ, ho, QK, QL, QM, QN, QO, QP int32
	var QQ, sC, n2, QR, akf, QS, sD, n3, QT, akg, QU, sE, n4, QV, akh, xJ int32
	var ed, aki, QW, QX, QY, QZ, Q0, sF, n5, Q1, akj, Q2, Q3, akk, Q4, dl int32
	var Q5, sG, n6, Q6, akl, n7, Q7, akm, Q8, Q9, Ra, Rb, Rc, sH, n8, Rd int32
	var akn, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, Rn, Ro, sI, n9, Rp, ako int32
	var e, at, au, dm, dn, Rq, Rr, Rs, xK, xL, sJ, xM, akp, akq, akr, aks int32
	var Rt, aw, av, ax, akt, Ru, sK, sL, Rv, oa, Rw, fG, ix, Rx, sM, Ry int32
	var aku, Rz, akv, RA, RB, akw, akx, RC, RD, aky, RE, RF, RG, sN, akz, akA int32
	var RH, xN, xO, akB, RI, RJ, xP, xQ, RK, akC, RL, sO, sP, ob, xR, akD int32
	var RM, RN, RO, RP, sQ, c6, c7, c8, sR, jD, xS, fH, xT, RQ, xU, RR int32
	var jE, hp, RS, kK, oc, xV, RT, akE, RU, xW, kL, od, xX, RV, akF, RW int32
	var RX, xY, RY, akG, xZ, x0, akH, x1, RZ, R0, R1, fI, akI, akJ, akK, R2 int32
	var akL, R3, R4, akM, sS, R5, x2, oe, of, R6, R7, R8, R9, Sa, Sb, Sc int32
	var Sd, x3, akN, akO, Se, x4, x5, x6, akP, x7, Sf, Sg, x8, akQ, Sh, akR int32
	var akS, akT, akU, akV, x9, Si, Sj, ya, Sk, yb, yc, yd, ye, jF, yf, sT int32
	var yg, yh, Sl, Sm, sU, yi, yj, yk, Sn, So, Sp, yl, Sq, ym, sV, Sr int32
	var akW, akX, akY, Ss, akZ, ak0, cg, ak1, ak2, ak3, ak4, ak5, ak6, ak7, ak8, ak9 int32
	var ala, alb, alc, ald, ale, alf, alg, alh, ali, alj, alk, all, alm, aln, og, alo int32
	var yn, yo, alp, alq, alr, als, alt, alu, St, oh, oi, Su, yp, alv, alw, Sv int32
	var alx, Sw, aly, alz, alA, alB, yq, Sx, alC, alD, alE, alF, Sy, alG, alH, Sz int32
	var SA, SB, sW, SC, SD, alI, SE, kM, eE, yr, SF, ys, alJ, yt, kN, SG int32
	var yu, SH, yv, alK, alL, yw, kO, SI, alM, yx, SJ, yy, alN, yz, kP, SK int32
	var SL, SM, SN, iy, yA, yB, fJ, sX, alO, alP, yC, alQ, alR, sY, SO, SP int32
	var SQ, sZ, yD, alS, SR, SS, s0, jG, s1, kQ, s2, ST, alT, SU, SV, SW int32
	var SX, yE, SY, SZ, yF, fK, s3, gs, s4, alU, s5, alV, S0, yG, s6, s7 int32
	var s8, s9, ta, S1, tb, S2, yH, oj, S3, S4, yI, alW, kR, tc, yJ, S5 int32
	var yK, td, S6, S7, alX, S8, S9, Ta, Tb, Tc, Td, Te, Tf, Tg, alY, Th int32
	var Ti, alZ, al0, al1, Tj, al2, al3, eF, cP, eG, aK, yL, Tk, yM, te, Tl int32
	var tf, al4, Tm, kS, al5, Tn, al6, To, al7, Tp, al8, Tq, tg, yN, Tr, th int32
	var Ts, Tt, ok, al9, Tu, ama, Tv, amb, ti, yO, Tw, tj, Tx, Ty, kT, amc int32
	var Tz, amd, TA, ame, TB, amf, TC, tk, yP, TD, tl, TE, TF, jH, amg, TG int32
	var amh, TH, ami, TI, amj, TJ, amk, TK, tm, yQ, TL, tn, TM, TN, ol, aml int32
	var TO, amm, TP, amn, TQ, to, yR, TR, tp, TS, amo, amp, amq, TT, jI, amr int32
	var TU, ams, TV, amt, TW, amu, TX, amv, TY, tq, yS, TZ, tr, T1, T2, hq int32
	var amw, T3, amx, T4, T5, T6, amy, T7, amz, T8, amA, T9, ts, yT, Ua, tt int32
	var Ub, amB, amC, Uc, om, tu, yU, amD, Ud, kU, amE, Ue, amF, Uf, amG, Ug int32
	var amH, Uh, tv, yV, Ui, tw, Uj, Uk, jJ, amI, Ul, amJ, Um, amK, Un, amL int32
	var Uo, amM, Up, tx, yW, Uq, ty, Ur, amN, amO, Us, kV, Ut, kW, amP, Uu int32
	var amQ, Uv, amR, Uw, amS, Ux, tz, yX, Uy, tA, Uz, amT, amU, UA, iz, amV int32
	var UB, amW, UC, UD, UE, amX, UF, amY, UG, tB, yY, UH, tC, UI, amZ, am0 int32
	var on, UJ, tD, yZ, am1, y, z, A, B, C, D, UK, UL, y0, am2, y1 int32
	var jK, am3, tE, UM, UN, jL, kX, am4, tF, am5, UO, am6, am7, UP, am8, UQ int32
	var am9, ana, anb, UR, kY, oo, US, kZ, gt, UT, y2, y3, anc, and, op, y4 int32
	var ane, anf, ang, anh, ani, UU, anj, UV, tG, UW, UX, UY, UZ, U0, U1, U2 int32
	var ank, anl, anm, ann, oq, k0, ano, U3, anp, U4, anq, tH, anr, ans, U5, ant int32
	var anu, U6, jM, fL, U7, U8, bb, bc, fM, bd, k1, dt, bv, ch, be, aH int32
	var bf, bg, bh, bi, bj, a4, bk, bl, bm, y5, U9, Va, or, y6, os, anv int32
	var anw, tI, Vb, gu, cu, fN, du, ff, Vc, anx, ot, jN, ou, ov, bU, bY int32
	var tJ, y7, anz, y8, gv, aA, fO, jO, fg, bV, eH, anA, jP, k2, tK, jQ int32
	var y9, anB, fP, em, dv, ee, gw, za, anC, jR, zb, anD, gx, jS, jT, zc int32
	var k3, zd, anE, Vd, tL, tM, jU, jV, ze, anF, fh, fi, zf, anG, tN, ow int32
	var Ve, Vf, anH, tO, zg, zh, zi, zj, ox, Vg, Vh, anI, tP, tQ, eI, en int32
	var tR, zk, Vi, anJ, zl, Vj, fj, fk, fl, Vk, Vl, tS, Vm, zm, Vn, Vo int32
	var tT, zn, Vp, anK, tU, zo, zp, anL, Vq, fQ, fR, fm, fS, fT, fn, fU int32
	var fV, fo, fW, fX, fY, fZ, f0, f1, f2, f3, f4, zq, anM, V, r, W int32
	var v, X, n, Y, Z, aa, ab, ac, o, ad, ae, af, cp, gy, cW, cq int32
	var Vr, dw, Vs, cr, Vt, Vu, Vv, Vw, Vx, cs, Vy, Vz, VA, anN, anO, zr int32
	var a5, a8, by, a6, a7, anP, anQ, anR, anS, anT, anU, anV, anW, VB, VC, VD int32
	var VE, VF, k4, k5, VG, anX, anY, fp, iA, dx, fq, iB, iC, f5, tV, anZ int32
	var VH, tW, zs, tX, an0, VI, tY, zt, tZ, an1, zu, t0, zv, t1, an2, VJ int32
	var VK, jW, jX, oy, an3, t2, zw, an4, VL, VM, VN, VO, zx, VP, zy, k6 int32
	var k7, t3, VQ, an5, VR, VS, VT, t4, an6, VU, zz, oz, zA, an7, VV, an8 int32
	var an9, aoa, aob, oA, k8, k9, oB, oC, iD, oD, oE, oF, oG, oH, la, oI int32
	var oJ, oK, aoc, zB, oL, aod, aoe, VW, aof, aog, zC, VX, jY, lb, aoh, aoi int32
	var zD, zE, VY, aoj, aok, aol, aom, aon, zF, zG, VZ, aoo, oM, t5, aop, aoq int32
	var V0, zH, f6, oN, V1, hr, oO, lc, V2, V3, oP, hs, t6, aor, t7, zI int32
	var t8, aos, t9, zJ, ua, aot, V4, ub, zK, uc, aou, V5, jZ, j0, oQ, aov int32
	var ud, zL, aow, V6, V7, V8, V9, zM, Wa, zN, ld, le, ue, Wb, aox, Wc int32
	var Wd, uf, oR, oS, We, Wf, zO, zP, zQ, zR, Wg, Wh, Wi, Wj, Wk, Wl int32
	var Wm, Wn, Wo, Wp, Wq, Wr, Ws, Wt, Wu, Wv, Ww, Wx, Wy, Wz, WA, WB int32
	var WC, WD, WE, WF, WG, WH, WI, WJ, WK, WL, WM, WN, WO, WP, zS, WQ int32
	var WR, WS, oT, oU, oV, oW, oX, aoy, zT, aoz, WT, zU, oY, zV, aoA, WU int32
	var aoB, lf, aoC, aoD, aoE, WV, WW, WX, zW, zX, zY, zZ, WY, aoF, WZ, W0 int32
	var W1, aoG, W2, W3, W4, W5, W6, oZ, o0, o1, o2, o3, aoH, W7, W8, W9 int32
	var Xa, Xb, lg, lh, li, lj, Xc, Xd, Xe, Xf, Xg, Xh, Xi, Xj, Xk, Xl int32
	var Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv, Xw, Xx, Xy, Xz, XA, XB int32
	var XC, XD, XE, XF, XG, XH, XI, XJ, XK, XL, lk, ll, lm, ln, XM, XN int32
	var XO, XP, XQ, XR, XS, XT, XU, XV, XW, XX, XY, XZ, X0, X1, X2, X3 int32
	var X4, X5, X6, X7, X8, X9, Ya, Yb, Yc, Yd, Ye, Yf, Yg, Yh, z0, Yi int32
	var Yj, Yk, Yl, Ym, Yn, Yo, Yp, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, Yy int32
	var Yz, YA, z1, YB, YC, YD, YE, YF, YG, YH, YI, YJ, YK, YL, YM, YN int32
	var YO, YP, YQ, YR, YS, YT, YU, YV, YW, YX, YY, YZ, Y0, Y1, Y2, Y3 int32
	var Y4, Y5, Y6, Y7, Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj int32
	var Zk, Zl, Zm, Zn, Zo, Zp, Zq, Zr, Zs, Zt, Zu, Zv, Zw, o4, o5, o6 int32
	var o7, Zx, aoI, lo, lp, lq, lr, Zy, Zz, ZA, ZB, ZC, ZD, ZE, ZF, ZG int32
	var ZH, ZI, ZJ, ZK, ZL, ZM, ZN, ZO, ZP, ZQ, ZR, ZS, ZT, ZU, ZV, ZW int32
	var ZX, ZY, ZZ, Z0, Z1, Z2, Z3, Z4, Z5, Z6, Z7, o8, o9, pa, pb, Z8 int32
	var Z9, z2, aaa, aab, aac, ls, lt, lu, lv, aad, dG, dH, dI, aae, aaf, aag int32
	var aah, aai, aaj, aak, aal, z3, aam, aan, aao, aap, aaq, aar, aas, aat, aau, aav int32
	var aaw, aax, aay, aaz, aaA, aaB, aaC, aaD, aaE, aaF, aaG, aaH, aaI, aaJ, aaK, aaL int32
	var aaM, aaN, aaO, aaP, aaQ, aaR, aaS, aaT, aaU, aaV, aaW, aaX, aaY, aaZ, aa0, aa1 int32
	var aa2, aa3, aa4, aa5, aa6, aa7, pc, pd, pe, pf, aa8, aa9, z4, aba, abb, abc int32
	var abd, z5, abe, abf, abg, pg, ph, pi, pj, abh, abi, abj, abk, abl, abm, abn int32
	var abo, abp, abq, abr, abs, abt, abu, abv, abw, abx, aby, abz, abA, abB, abC, abD int32
	var abE, abF, abG, aoJ, abH, z6, abI, abJ, abK, aoK, abL, z7, abM, abN, abO, abP int32
	var abQ, abR, abS, abT, pk, pl, pm, pn, po, pp, fr, eJ, fs, ft, ug, abU int32
	var aoL, pq, uh, aoM, aoN, abV, z8, abW, z9, abX, abY, abZ, lw, ab0, Aa, ab1 int32
	var ab2, ab3, ab4, ab5, Ab, ab6, ab7, ab8, pr, aoO, ab9, aoP, aca, acb, acc, acd int32
	var ace, acf, cS, acg, ach, aci, acj, ack, acl, acm, acn, aco, acp, aoQ, ui, uj int32
	var uk, ul, eo, iE, ht, ef, iF, iG, acq, acr, aoR, aoS, aoT, aoU, aoV, ps int32
	var pt, aoW, acs, aoX, aoY, aoZ, ao0, act, ao1, lx, ao2, ao3, pu, ao4, acu, ao5 int32
	var acv, acw, acx, acy, acz, an, ao, ap, aq, ar, as, Ac, acA, Ad, Ae, Af int32
	var acB, acC, acD, acE, acF, um, Ag, acG, acH, ao6, ao7, ao8, acI, gz, un, eK int32
	var acJ, f7, uo, f8, Ah, up, ao9, acK, uq, Ai, ur, apa, acL, us, Aj, ut int32
	var apb, Ak, uu, Al, uv, apc, acM, acN, j1, j2, pv, apd, uw, Am, ape, acO int32
	var acP, acQ, acR, An, acS, Ao, ly, lz, ux, acT, apf, acU, acV, uy, Ap, apg int32
	var acW, Aq, pw, Ar, aph, acX, api, gA, acY, lA, apj, apk, apl, apm, apn, acZ int32
	var ac0, apo, app, As, apq, apr, aps, ac1, At, Au, Av, Aw, ac2, apt, ac3, apu int32
	var Ax, apv, j3, Ay, Az, iH, AA, ac4, ac5, ac6, ep, uz, ac7, ac8, f9, uA int32
	var apw, ac9, uB, AB, uC, apx, ada, uD, AC, uE, apy, AD, uF, AE, uG, apz int32
	var adb, adc, j4, j5, px, apA, uH, AF, apB, add, ade, adf, adg, AG, adh, AH int32
	var lB, lC, uI, adi, apC, adj, adk, AI, AJ, apD, adl, AK, py, AL, apE, adm int32
	var apF, apG, uJ, gB, apH, adn, apI, apJ, AM, ado, AN, lD, adp, AO, adq, apK int32
	var apL, adr, AP, apM, iI, uK, AQ, hu, uL, ads, adt, adu, eq, uM, adv, adw int32
	var ga, uN, apN, adx, uO, AR, uP, apO, ady, uQ, AS, uR, apP, AT, uS, AU int32
	var uT, apQ, adz, adA, j6, j7, pz, apR, uU, AV, apS, adB, adC, adD, adE, AW int32
	var adF, AX, lE, lF, uV, adG, apT, adH, adI, uW, AY, apU, adJ, AZ, pA, A0 int32
	var apV, adK, apW, apX, A1, hv, apY, apZ, adL, adM, adN, ap0, ap1, A2, adO, A3 int32
	var adP, adQ, adR, adS, ap2, eL, eM, eN, eO, eP, adT, ap3, ap4, ap5, ap6, pB int32
	var pC, pD, pE, adU, ap7, adV, A4, adW, pF, A5, A6, adX, ap8, uX, pG, uY int32
	var uZ, u0, pH, u1, u2, u3, u4, u5, pI, u6, u7, u8, adY, u9, va, vb int32
	var vc, A7, vd, ve, vf, vg, vh, vi, vj, A8, vk, vl, vm, adZ, ap9, aqa int32
	var aqb, ad0, vn, ad1, ad2, gb, gC, A9, aqc, ad3, ad4, aqd, aqe, ad5, ad6, Ba int32
	var ad7, c9, cX, cY, cZ, c0, Bb, ad8, ad9, aea, Bc, pJ, aqf, aqg, b0, ci int32
	var cj, ck, aqh, ai, ak, am, aeb, aqi, aqj, aqk, aec, aed, aee, aql, pK, vo int32
	var aqm, aqn, aef, Bd, aeg, aqo, h, i, Be, Bf, Bg, Bh, Bi, Bj, Bk, Bl int32
	var Bm, Bn, Bo, Bp, Bq, Br, aqp, aeh, aei int32
	var do, S, aej, bS, vp, iJ, cl, eg, a2, cQ, bn, gc, ag, vq, aqq, aqr float64
	var pL, aek, Bs, Bt, ael, aem, aen, Bu, Bv, aeo, aqs, aep, aeq, Bw, aer, vr float64
	var vs, vt, Bx float64
	var aqt, aqu, aqv, aqw, aqx, aqy, aqz, aqA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aeu, aey, aez, aeA, aeC, aeY, ae4, afm, afq, af2, agY, ah5, aif, akJ, akQ, akX
	_, _, _, _, _, _, _, _, _, _ = alc, alt, alD, amp, am9, ang, anl, aol, aoT, apl
	fu = 0
	aes = m.G0
	vu = aes - 192
	m.G0 = vu
	aet = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fu
	F = l0
	g = l1
	hw = fu
	U = fu
	dy = fu
	d = vu
	p = fu
	cT = fu
	T = fu
	s = fu
	q = fu
	f = aet
	c1 = fu
	dp = fu
	dg = vu + 100
	do = float64(0)
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aeu = 11202012
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[2])) = b
	hx = *(*int32)(unsafe.Add(a, _consts[3]))
	if hx <= 4 {
		goto hy
	}
	if uint32(hx) <= 7 {
		goto hz
	}
	if hx == 8 {
		goto hA
	}
	j8 = b + 1
	hy = *(*int32)(unsafe.Add(a, _consts[4]))
	BB = hy + 32
	if 10 <= uint32(hx) {
		goto hB
	}
	if uint32(BB) <= uint32(j8) {
		cS = d
		goto u
	}
	aey = 11202000
	vx = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = vx
	aez = 11202012
	*(*int32)(unsafe.Add(a, _consts[1])) = j8
	aeA = 11202044
	aeB = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = aeB - vx
	aeC = 11202056
	aeD = *(*int32)(unsafe.Add(a, _consts[7]))
	BC = aeD - 4
	*(*int32)(unsafe.Add(a, _consts[7])) = BC
	pN = *(*int32)(unsafe.Add(a, uint32(BC)))
	aeE = *(*int32)(unsafe.Add(a, uint32(pN)+4))
	aeF = *(*int32)(unsafe.Add(a, uint32(pN)+8))
	BD = aeE + aeF
	*(*int32)(unsafe.Add(a, _consts[5])) = BD
	*(*int32)(unsafe.Add(a, _consts[1])) = BD + j8 - vx
	m.StepsLeft = c - 1
	Fn389(m, pN)
	a = m.M
	c = m.StepsLeft
	aeG = m.ExcPending
	if aeG != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4827(m, pN)
	a = m.M
	c = m.StepsLeft
	aeH = m.ExcPending
	if aeH != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	ai = 399
	ak = d
	am = f
f:
	aeb = *(*int32)(unsafe.Add(a, _consts[8]))
	if aeb == 0 {
		h = ai
		i = ak
		goto b
	}
	aqi = *(*int32)(unsafe.Add(a, _consts[2]))
	aqj = *(*int32)(unsafe.Add(a, _consts[5]))
	aqk = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = c - 1
	m.T0[aeb].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, ai, am, aqi, aqj, aqk)
	a = m.M
	c = m.StepsLeft
	h = ai
	i = ak
b:
	m.G0 = i + 192
	m.StepsLeft = c
	return h
bq:
	aqp = *(*int32)(unsafe.Add(a, _consts[0]))
	F = Be
	g = Bf
	hw = Bg
	U = Bh
	dy = Bi
	d = Bj
	p = Bk
	cT = Bl
	T = Bm
	s = Bn
	q = Bo
	f = aqp
	c1 = Bp
	dp = Bq
	dg = Br
	do = Bx
	goto at
cb:
	aed = aec - 1
	aee = aed - b
	*(*int32)(unsafe.Add(a, _consts[5])) = aee
	aql = *(*int32)(unsafe.Add(a, _consts[0]))
	pK = b
	vo = aql
hC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(pK) < uint32(aed) {
		goto hD
	}
	aeg = *(*int32)(unsafe.Add(a, _consts[8]))
	if aeg != 0 {
		goto hE
	}
hF:
	if g != 0 {
		Be = F
		Bf = g
		Bg = hw
		Bh = U
		Bi = dy
		Bj = d
		Bk = p
		Bl = cT
		Bm = T
		Bn = s
		Bo = q
		Bp = c1
		Bq = dp
		Br = dg
		Bx = do
		goto bq
	}
	h = 397
	i = d
	goto b
cc:
	ai = 411
	ak = d
	am = f
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[5])) = cj - b0
	aqh = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	ai = aqh
	ak = ci
	am = ck
	goto f
hG:
	b0 = b
	ci = d
	cj = b + 1
	ck = f
	goto r
aU:
	*(*int32)(unsafe.Add(a, _consts[3])) = 3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + ad1
	*(*int32)(unsafe.Add(a, _consts[10])) = gb - vn
	ai = 34
	ak = d
	am = f
	goto f
cd:
	m.StepsLeft = c - 1
	pJ = Fn566(m, 24)
	a = m.M
	c = m.StepsLeft
	aqf = m.ExcPending
	if aqf != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(pJ))) = 64
	aqA = *(*int64)(unsafe.Add(a, uint32(Bb)))
	aqg = *(*int32)(unsafe.Add(a, uint32(Bb)+8))
	*(*int32)(unsafe.Add(a, uint32(pJ)+20)) = Bc
	*(*int32)(unsafe.Add(a, uint32(pJ)+16)) = aqg
	*(*int64)(unsafe.Add(a, uint32(pJ)+8)) = aqA
	*(*int32)(unsafe.Add(a, uint32(ad8))) = pJ
	ai = ad9
	ak = aea
	am = Bc
	goto f
v:
	if cX == 0 {
		ai = cY
		ak = cZ
		am = c0
		goto f
	}
	Bb = c9
	ad8 = cX
	ad9 = cY
	aea = cZ
	Bc = c0
	goto cd
ce:
	vn = ad0 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = vn
	ad1 = vn - b
	*(*int32)(unsafe.Add(a, _consts[5])) = ad1
	ad2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	gb = vn
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bW) <= uint32(gb) {
		goto aU
	}
	gC = gb + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gC
	A9 = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	switch A9 - 34 {
	case 0:
		goto hH
	case 1:
		gb = gC
		goto ad
	case 2:
		goto hI
	default:
	}
	if A9 == 92 {
		goto hJ
	}
	if A9 != 123 {
		gb = gC
		goto ad
	}
	aqc = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	if aqc != 36 {
		gb = gC
		goto ad
	}
	goto aU
br:
	adZ = *(*int32)(unsafe.Add(a, _consts[8]))
	if adZ == 0 {
		Be = u9
		Bf = va
		Bg = vb
		Bh = vc
		Bi = vd
		Bj = ve
		Bk = vf
		Bl = vg
		Bm = vh
		Bn = vi
		Bo = vj
		Bp = vk
		Bq = vl
		Br = vm
		Bx = vt
		goto bq
	}
	ap9 = *(*int32)(unsafe.Add(a, _consts[2]))
	aqa = *(*int32)(unsafe.Add(a, _consts[5]))
	aqb = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = c - 1
	m.T0[adZ].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, A7, A8, ap9, aqa, aqb)
	a = m.M
	c = m.StepsLeft
	Be = u9
	Bf = va
	Bg = vb
	Bh = vc
	Bi = vd
	Bj = ve
	Bk = vf
	Bl = vg
	Bm = vh
	Bn = vi
	Bo = vj
	Bp = vk
	Bq = vl
	Br = vm
	Bx = vt
	goto bq
aV:
	adY = 392
	if pG == 0 {
		ai = adY
		ak = pH
		am = pI
		goto f
	}
	u9 = uX
	va = pG
	vb = uY
	vc = uZ
	A7 = adY
	vd = u0
	ve = pH
	vf = u1
	vg = u2
	vh = u3
	vi = u4
	vj = u5
	A8 = pI
	vk = u6
	vl = u7
	vm = u8
	vt = vs
	goto br
cf:
	adW = A4 - b
	*(*int32)(unsafe.Add(a, _consts[5])) = adW
	pF = A4
	A5 = adW
hK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bW) <= uint32(pF) {
		goto cg
	}
	A6 = pF + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = A6
	adX = int32(*(*uint8)(unsafe.Add(a, uint32(pF))))
	if adX != 63 {
		goto hL
	}
	ap8 = int32(*(*uint8)(unsafe.Add(a, uint32(A6))))
	if ap8 == 62 {
		goto ch
	}
hM:
	pF = A6
	A5 = A5 + 1
	goto hK
hN:
	adU = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = adU
	ap7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ap7 != 61 {
		b0 = b
		ci = d
		cj = adU
		ck = f
		goto r
	}
	adV = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = adV
	*(*int32)(unsafe.Add(a, _consts[1])) = b + adV
	ai = 361
	ak = d
	am = f
	goto f
au:
	*(*int32)(unsafe.Add(a, _consts[5])) = pC - pB
	ai = 410
	ak = pD
	am = pE
	goto f
D:
	adT = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = eN - adT
	ap3 = int32(*(*int8)(unsafe.Add(a, uint32(adT))))
	m.StepsLeft = c - 1
	Fn647(m, ap3)
	a = m.M
	c = m.StepsLeft
	ap4 = m.ExcPending
	if ap4 != 0 {
		goto d
	}
	ap5 = *(*int32)(unsafe.Add(a, _consts[2]))
	ap6 = int32(*(*int8)(unsafe.Add(a, uint32(ap5))))
	ai = ap6
	ak = eO
	am = eP
	goto f
E:
	ai = 412
	ak = eL
	am = eM
	goto f
ci:
	ads = *(*int32)(unsafe.Add(a, _consts[2]))
	adt = AQ - ads
	*(*int32)(unsafe.Add(a, _consts[5])) = adt
	adu = 2
	eq = adt - adu
	uM = ads + adu
hO:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if eq == 0 {
		goto hP
	}
	adv = int32(*(*uint8)(unsafe.Add(a, uint32(uM))))
	if base.B2i32(adv != 95)&base.B2i32(adv != 48) != 0 {
		ga = uM
		goto cj
	}
	adw = 1
	eq = eq - adw
	uM = uM + adw
	goto hO
ck:
	ac4 = *(*int32)(unsafe.Add(a, _consts[2]))
	ac5 = Az - ac4
	*(*int32)(unsafe.Add(a, _consts[5])) = ac5
	ac6 = 2
	ep = ac5 - ac6
	uz = ac4 + ac6
hQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ep == 0 {
		goto hR
	}
	ac7 = int32(*(*uint8)(unsafe.Add(a, uint32(uz))))
	if base.B2i32(ac7 != 95)&base.B2i32(ac7 != 48) != 0 {
		f9 = uz
		goto cl
	}
	ac8 = 1
	ep = ep - ac8
	uz = uz + ac8
	goto hQ
cm:
	f8 = acJ - eK
	*(*int32)(unsafe.Add(a, _consts[5])) = f8
	*(*int32)(unsafe.Add(a, uint32(f7)+56)) = f8
	Ah = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	up = 0
	if base.B2i32(eK&3 == up)|base.B2i32(f8 == up) == up {
		goto hS
	}
	j1 = eK
	j2 = f8
	pv = base.B2i32(f8 != up)
aW:
	if pv == 0 {
		goto cn
	}
	apd = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	if base.B2i32(95 == apd)|base.B2i32(uint32(j2) < 4) == 0 {
		goto hT
	}
	acS = j1
	Ao = j2
hU:
	if Ao == 0 {
		goto cn
	}
	ly = acS
	lz = Ao
av:
	ux = ly
	acT = lz
hV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apf = int32(*(*uint8)(unsafe.Add(a, uint32(ux))))
	if 95 == apf {
		goto hW
	}
	acU = 1
	acV = acT - acU
	if acV != 0 {
		ux = ux + acU
		acT = acV
		goto hV
	}
cn:
	uy = 0
hX:
	if uy != 0 {
		goto hY
	}
	gA = eK
hZ:
	acY = *(*int32)(unsafe.Add(a, uint32(f7)+56))
	if Ah != 48 {
		goto co
	}
	lA = 0
h0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if acY == lA {
		goto co
	}
	apj = int32(*(*uint8)(unsafe.Add(a, uint32(gA+lA))))
	if apj&254 == 56 {
		goto h1
	}
	lA = lA + 1
	goto h0
h2:
	acI = *(*int32)(unsafe.Add(a, _consts[2]))
	if dw == 2 {
		b0 = acI
		ci = cr
		cj = cq
		ck = cs
		goto r
	}
	gz = gy
	un = cW
	eK = acI
	acJ = cq
	f7 = cr
	uo = cs
	goto cm
cp:
	acH = *(*int32)(unsafe.Add(a, _consts[8]))
	if acH == 0 {
		h = um
		i = Ag
		goto b
	}
	ao6 = *(*int32)(unsafe.Add(a, _consts[2]))
	ao7 = *(*int32)(unsafe.Add(a, _consts[5]))
	ao8 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = c - 1
	m.T0[acH].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, um, acG, ao6, ao7, ao8)
	a = m.M
	c = m.StepsLeft
	h = um
	i = Ag
	goto b
cq:
	*(*int32)(unsafe.Add(a, uint32(acB))) = acC
	um = acD
	Ag = acE
	acG = acF
	goto cp
cr:
	if Ac == 0 {
		um = Ad
		Ag = Ae
		acG = Af
		goto cp
	}
	acB = Ac
	acC = acA
	acD = Ad
	acE = Ae
	acF = Af
	goto cq
g:
	*(*int32)(unsafe.Add(a, _consts[5])) = as
	Ac = an
	acA = ao
	Ad = ap
	Ae = aq
	Af = ar
	goto cr
cs:
	acz = *(*int32)(unsafe.Add(a, _consts[2]))
	an = acv
	ao = acz
	ap = 310
	aq = acx
	ar = acy
	as = acw - acz
	goto g
ae:
	acq = *(*int32)(unsafe.Add(a, _consts[11]))
	if acq != 0 {
		goto h3
	}
	ao0 = *(*int32)(unsafe.Add(a, _consts[2]))
	act = ao0 + ht
	ao1 = *(*int32)(unsafe.Add(a, _consts[5]))
	lx = ao1 - ht
	if lx == 1 {
		goto h4
	}
	m.StepsLeft = c - 1
	pu = Fn4873(m, lx&-8+24)
	a = m.M
	c = m.StepsLeft
	ao4 = m.ExcPending
	if ao4 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(pu)+12)) = lx
	*(*int32)(unsafe.Add(a, uint32(pu)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(pu))) = 94489280513
	acu = pu + 16
	if lx != 0 {
		goto h5
	}
h6:
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(eo))) = pu
	ao5 = 0
	*(*uint8)(unsafe.Add(a, uint32(lx+acu))) = uint8(ao5)
	c9 = eo
	cX = iE
	cY = iG
	cZ = ef
	c0 = iF
	goto v
aX:
	eo = ui
	iE = uj
	ht = 0
	ef = uk
	iF = ul
	iG = 262
	goto ae
ct:
	aoQ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = acn - aoQ
	ui = acl
	uj = acm
	uk = aco
	ul = acp
	goto aX
cu:
	ack = *(*int32)(unsafe.Add(a, _consts[2]))
	an = acg
	ao = ack
	ap = 341
	aq = aci
	ar = acj
	as = ach - ack
	goto g
u:
	h = 0
	i = cS
	goto b
cv:
	acf = *(*int32)(unsafe.Add(a, _consts[2]))
	an = acb
	ao = acf
	ap = 301
	aq = acd
	ar = ace
	as = acc - acf
	goto g
cw:
	m.StepsLeft = c - 1
	pr = Fn4873(m, lw&-8+24)
	a = m.M
	c = m.StepsLeft
	aoO = m.ExcPending
	if aoO != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(pr)+12)) = lw
	*(*int32)(unsafe.Add(a, uint32(pr)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(pr))) = 94489280513
	ab9 = pr + 16
	if lw != 0 {
		goto h7
	}
h8:
	*(*int32)(unsafe.Add(a, _consts[12])) = pr
	aoP = 0
	*(*uint8)(unsafe.Add(a, uint32(ab9+lw))) = uint8(aoP)
	aca = 393
	if z9 != 0 {
		u9 = abW
		va = z9
		vb = abX
		vc = abY
		A7 = aca
		vd = ab0
		ve = Aa
		vf = ab1
		vg = ab2
		vh = ab3
		vi = ab4
		vj = ab5
		A8 = Ab
		vk = ab6
		vl = ab7
		vm = ab8
		vt = aem
		goto br
	}
	ai = aca
	ak = Aa
	am = Ab
	goto f
G:
	ug = *(*int32)(unsafe.Add(a, _consts[2]))
	abU = ug ^ -1 + eJ
	*(*int32)(unsafe.Add(a, _consts[5])) = abU
	*(*int32)(unsafe.Add(a, _consts[1])) = abU + ug
	aoL = *(*int32)(unsafe.Add(a, _consts[0]))
	pq = ug
	uh = aoL
h9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(eJ-1) <= uint32(pq) {
		goto ia
	}
	aoM = int32(*(*uint8)(unsafe.Add(a, uint32(pq))))
	switch aoM - 10 {
	case 0:
		goto cx
	default:
		z8 = uh
	case 3:
		goto ib
	}
cy:
	pq = pq + 1
	uh = z8
	goto h9
aw:
	*(*int32)(unsafe.Add(a, _consts[5])) = pn - pm
	eo = pk
	iE = pl
	ht = 10
	ef = po
	iF = pp
	iG = 264
	goto ae
cz:
	abT = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abP
	ao = abT
	ap = 350
	aq = abR
	ar = abS
	as = abQ - abT
	goto g
cA:
	an = abL
	ao = z7
	ap = 325
	aq = abN
	ar = abO
	as = abM - z7
	goto g
ic:
	aoK = *(*int32)(unsafe.Add(a, _consts[2]))
	abL = a5
	z7 = aoK
	abM = a8
	abN = a6
	abO = a7
	goto cA
cB:
	an = abH
	ao = z6
	ap = 342
	aq = abJ
	ar = abK
	as = abI - z6
	goto g
id:
	aoJ = *(*int32)(unsafe.Add(a, _consts[2]))
	abH = a5
	z6 = aoJ
	abI = a8
	abJ = a6
	abK = a7
	goto cB
cC:
	abG = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abC
	ao = abG
	ap = 298
	aq = abE
	ar = abF
	as = abD - abG
	goto g
cD:
	abB = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abx
	ao = abB
	ap = 308
	aq = abz
	ar = abA
	as = aby - abB
	goto g
cE:
	abw = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abs
	ao = abw
	ap = 345
	aq = abu
	ar = abv
	as = abt - abw
	goto g
cF:
	abr = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abn
	ao = abr
	ap = 322
	aq = abp
	ar = abq
	as = abo - abr
	goto g
cG:
	abm = *(*int32)(unsafe.Add(a, _consts[2]))
	an = abi
	ao = abm
	ap = 348
	aq = abk
	ar = abl
	as = abj - abm
	goto g
ax:
	abh = *(*int32)(unsafe.Add(a, _consts[2]))
	an = pg
	ao = abh
	ap = 275
	aq = pi
	ar = pj
	as = ph - abh
	goto g
cH:
	an = abd
	ao = z5
	ap = 276
	aq = abf
	ar = abg
	as = abe - z5
	goto g
cI:
	an = aa9
	ao = z4
	ap = 324
	aq = abb
	ar = abc
	as = aba - z4
	goto g
ay:
	aa8 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = pc
	ao = aa8
	ap = 272
	aq = pe
	ar = pf
	as = pd - aa8
	goto g
cJ:
	aa7 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aa3
	ao = aa7
	ap = 273
	aq = aa5
	ar = aa6
	as = aa4 - aa7
	goto g
cK:
	aa2 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaY
	ao = aa2
	ap = 297
	aq = aa0
	ar = aa1
	as = aaZ - aa2
	goto g
cL:
	aaX = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaT
	ao = aaX
	ap = 316
	aq = aaV
	ar = aaW
	as = aaU - aaX
	goto g
cM:
	aaS = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaO
	ao = aaS
	ap = 340
	aq = aaQ
	ar = aaR
	as = aaP - aaS
	goto g
cN:
	aaN = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaJ
	ao = aaN
	ap = 305
	aq = aaL
	ar = aaM
	as = aaK - aaN
	goto g
cO:
	aaI = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaE
	ao = aaI
	ap = 299
	aq = aaG
	ar = aaH
	as = aaF - aaI
	goto g
cP:
	aaD = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aaz
	ao = aaD
	ap = 302
	aq = aaB
	ar = aaC
	as = aaA - aaD
	goto g
cQ:
	aay = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aau
	ao = aay
	ap = 321
	aq = aaw
	ar = aax
	as = aav - aay
	goto g
cR:
	aat = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aap
	ao = aat
	ap = 313
	aq = aar
	ar = aas
	as = aaq - aat
	goto g
cS:
	an = aal
	ao = z3
	ap = 326
	aq = aan
	ar = aao
	as = aam - z3
	goto g
cT:
	aak = *(*int32)(unsafe.Add(a, _consts[2]))
	an = aag
	ao = aak
	ap = 320
	aq = aai
	ar = aaj
	as = aah - aak
	goto g
z:
	aae = *(*int32)(unsafe.Add(a, _consts[2]))
	aaf = 4
	*(*int32)(unsafe.Add(a, _consts[1])) = aae + aaf
	an = dG
	ao = aae
	ap = 339
	aq = dH
	ar = dI
	as = aaf
	goto g
af:
	aad = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ls
	ao = aad
	ap = 296
	aq = lu
	ar = lv
	as = lt - aad
	goto g
cU:
	an = Z9
	ao = z2
	ap = 288
	aq = aab
	ar = aac
	as = aaa - z2
	goto g
az:
	Z8 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = o8
	ao = Z8
	ap = 281
	aq = pa
	ar = pb
	as = o9 - Z8
	goto g
cV:
	Z7 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Z3
	ao = Z7
	ap = 332
	aq = Z5
	ar = Z6
	as = Z4 - Z7
	goto g
cW:
	Z2 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ZY
	ao = Z2
	ap = 337
	aq = Z0
	ar = Z1
	as = ZZ - Z2
	goto g
cX:
	ZX = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ZT
	ao = ZX
	ap = 317
	aq = ZV
	ar = ZW
	as = ZU - ZX
	goto g
cY:
	ZS = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ZO
	ao = ZS
	ap = 280
	aq = ZQ
	ar = ZR
	as = ZP - ZS
	goto g
cZ:
	ZN = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ZJ
	ao = ZN
	ap = 306
	aq = ZL
	ar = ZM
	as = ZK - ZN
	goto g
c0:
	ZI = *(*int32)(unsafe.Add(a, _consts[2]))
	an = ZE
	ao = ZI
	ap = 333
	aq = ZG
	ar = ZH
	as = ZF - ZI
	goto g
c1:
	ZD = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Zz
	ao = ZD
	ap = 319
	aq = ZB
	ar = ZC
	as = ZA - ZD
	goto g
ag:
	Zy = *(*int32)(unsafe.Add(a, _consts[2]))
	an = lo
	ao = Zy
	ap = 323
	aq = lq
	ar = lr
	as = lp - Zy
	goto g
aA:
	Zx = 4
	*(*int32)(unsafe.Add(a, _consts[5])) = Zx
	aoI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aoI + Zx
	ui = o4
	uj = o5
	uk = o6
	ul = o7
	goto aX
c2:
	Zw = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Zs
	ao = Zw
	ap = 294
	aq = Zu
	ar = Zv
	as = Zt - Zw
	goto g
c3:
	Zr = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Zn
	ao = Zr
	ap = 303
	aq = Zp
	ar = Zq
	as = Zo - Zr
	goto g
c4:
	Zm = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Zi
	ao = Zm
	ap = 290
	aq = Zk
	ar = Zl
	as = Zj - Zm
	goto g
c5:
	Zh = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Zd
	ao = Zh
	ap = 300
	aq = Zf
	ar = Zg
	as = Ze - Zh
	goto g
c6:
	Zc = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Y8
	ao = Zc
	ap = 334
	aq = Za
	ar = Zb
	as = Y9 - Zc
	goto g
c7:
	Y7 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Y3
	ao = Y7
	ap = 312
	aq = Y5
	ar = Y6
	as = Y4 - Y7
	goto g
c8:
	Y2 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = YY
	ao = Y2
	ap = 285
	aq = Y0
	ar = Y1
	as = YZ - Y2
	goto g
c9:
	YX = *(*int32)(unsafe.Add(a, _consts[2]))
	an = YT
	ao = YX
	ap = 336
	aq = YV
	ar = YW
	as = YU - YX
	goto g
da:
	YS = *(*int32)(unsafe.Add(a, _consts[2]))
	an = YO
	ao = YS
	ap = 315
	aq = YQ
	ar = YR
	as = YP - YS
	goto g
db:
	YN = *(*int32)(unsafe.Add(a, _consts[2]))
	an = YJ
	ao = YN
	ap = 307
	aq = YL
	ar = YM
	as = YK - YN
	goto g
dc:
	YI = *(*int32)(unsafe.Add(a, _consts[2]))
	an = YE
	ao = YI
	ap = 344
	aq = YG
	ar = YH
	as = YF - YI
	goto g
dd:
	an = YA
	ao = z1
	ap = 353
	aq = YC
	ar = YD
	as = YB - z1
	goto g
de:
	Yz = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Yv
	ao = Yz
	ap = 351
	aq = Yx
	ar = Yy
	as = Yw - Yz
	goto g
df:
	Yu = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Yq
	ao = Yu
	ap = 346
	aq = Ys
	ar = Yt
	as = Yr - Yu
	goto g
dg:
	Yp = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Yl
	ao = Yp
	ap = 335
	aq = Yn
	ar = Yo
	as = Ym - Yp
	goto g
dh:
	an = Yh
	ao = z0
	ap = 352
	aq = Yj
	ar = Yk
	as = Yi - z0
	goto g
di:
	Yg = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Yc
	ao = Yg
	ap = 349
	aq = Ye
	ar = Yf
	as = Yd - Yg
	goto g
dj:
	Yb = *(*int32)(unsafe.Add(a, _consts[2]))
	an = X7
	ao = Yb
	ap = 343
	aq = X9
	ar = Ya
	as = X8 - Yb
	goto g
dk:
	X6 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = X2
	ao = X6
	ap = 283
	aq = X4
	ar = X5
	as = X3 - X6
	goto g
dl:
	X1 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = XX
	ao = X1
	ap = 309
	aq = XZ
	ar = X0
	as = XY - X1
	goto g
dm:
	XW = *(*int32)(unsafe.Add(a, _consts[2]))
	an = XS
	ao = XW
	ap = 286
	aq = XU
	ar = XV
	as = XT - XW
	goto g
dn:
	XR = *(*int32)(unsafe.Add(a, _consts[2]))
	an = XN
	ao = XR
	ap = 274
	aq = XP
	ar = XQ
	as = XO - XR
	goto g
ah:
	XM = *(*int32)(unsafe.Add(a, _consts[2]))
	an = lk
	ao = XM
	ap = 289
	aq = lm
	ar = ln
	as = ll - XM
	goto g
do:
	XL = *(*int32)(unsafe.Add(a, _consts[2]))
	an = XH
	ao = XL
	ap = 291
	aq = XJ
	ar = XK
	as = XI - XL
	goto g
dp:
	XG = *(*int32)(unsafe.Add(a, _consts[2]))
	an = XC
	ao = XG
	ap = 304
	aq = XE
	ar = XF
	as = XD - XG
	goto g
dq:
	XB = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Xx
	ao = XB
	ap = 347
	aq = Xz
	ar = XA
	as = Xy - XB
	goto g
dr:
	Xw = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Xs
	ao = Xw
	ap = 278
	aq = Xu
	ar = Xv
	as = Xt - Xw
	goto g
ds:
	Xr = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Xn
	ao = Xr
	ap = 318
	aq = Xp
	ar = Xq
	as = Xo - Xr
	goto g
dt:
	Xm = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Xi
	ao = Xm
	ap = 314
	aq = Xk
	ar = Xl
	as = Xj - Xm
	goto g
du:
	Xh = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Xd
	ao = Xh
	ap = 284
	aq = Xf
	ar = Xg
	as = Xe - Xh
	goto g
ai:
	Xc = *(*int32)(unsafe.Add(a, _consts[2]))
	an = lg
	ao = Xc
	ap = 295
	aq = li
	ar = lj
	as = lh - Xc
	goto g
dv:
	Xb = *(*int32)(unsafe.Add(a, _consts[2]))
	an = W7
	ao = Xb
	ap = 286
	aq = W9
	ar = Xa
	as = W8 - Xb
	goto g
aB:
	aoH = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = o1 - aoH
	eo = oZ
	iE = o0
	ht = 0
	ef = o2
	iF = o3
	iG = 265
	goto ae
dw:
	W6 = *(*int32)(unsafe.Add(a, _consts[2]))
	an = W2
	ao = W6
	ap = 279
	aq = W4
	ar = W5
	as = W3 - W6
	goto g
ie:
	*(*int32)(unsafe.Add(a, uint32(hr)+56)) = oR
	if uf != 0 {
		goto ig
	}
	lf = oS
ih:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	m.StepsLeft = c - 1
	aoC = Fn6377(m, lf, hr+40, 8)
	a = m.M
	c = m.StepsLeft
	aoD = m.ExcPending
	if aoD != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = aoC
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = 4
	aoE = *(*int32)(unsafe.Add(a, _consts[13]))
	if aoE == 0 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	WW = hr + 40
	aek = float64(0)
	WX = int32(*(*uint8)(unsafe.Add(a, uint32(lf))))
	if WX != 0 {
		goto ij
	}
	WZ = lf
	ael = aek
ik:
	if WW != 0 {
		goto il
	}
im:
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(f6))) = ael
	W0 = 261
	if uf == 0 {
		c9 = f6
		cX = oN
		cY = W0
		cZ = hr
		c0 = oO
		goto v
	}
	W1 = W0
in:
	m.StepsLeft = c - 1
	Fn4827(m, lf)
	a = m.M
	c = m.StepsLeft
	aoG = m.ExcPending
	if aoG != 0 {
		goto d
	}
	c9 = f6
	cX = oN
	cY = W1
	cZ = hr
	c0 = oO
	goto v
io:
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	c9 = f6
	cX = oN
	cY = 260
	cZ = hr
	c0 = oO
	goto v
aC:
	aoy = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[5])) = oV - aoy
	eo = oT
	iE = oU
	ht = 1
	ef = oW
	iF = oX
	iG = 263
	goto ae
dx:
	an = WP
	ao = zS
	ap = 293
	aq = WR
	ar = WS
	as = WQ - zS
	goto g
dy:
	WO = *(*int32)(unsafe.Add(a, _consts[2]))
	an = WK
	ao = WO
	ap = 331
	aq = WM
	ar = WN
	as = WL - WO
	goto g
dz:
	WJ = *(*int32)(unsafe.Add(a, _consts[2]))
	an = WF
	ao = WJ
	ap = 330
	aq = WH
	ar = WI
	as = WG - WJ
	goto g
dA:
	WE = *(*int32)(unsafe.Add(a, _consts[2]))
	an = WA
	ao = WE
	ap = 277
	aq = WC
	ar = WD
	as = WB - WE
	goto g
dB:
	Wz = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Wv
	ao = Wz
	ap = 338
	aq = Wx
	ar = Wy
	as = Ww - Wz
	goto g
dC:
	Wu = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Wq
	ao = Wu
	ap = 287
	aq = Ws
	ar = Wt
	as = Wr - Wu
	goto g
dD:
	Wp = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Wl
	ao = Wp
	ap = 311
	aq = Wn
	ar = Wo
	as = Wm - Wp
	goto g
dE:
	Wk = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Wg
	ao = Wk
	ap = 292
	aq = Wi
	ar = Wj
	as = Wh - Wk
	goto g
bs:
	*(*int32)(unsafe.Add(a, _consts[5])) = zP - zO
	ai = 377
	ak = zQ
	am = zR
	goto f
dF:
	lc = *(*int32)(unsafe.Add(a, _consts[2]))
	V2 = V1 - lc
	*(*int32)(unsafe.Add(a, _consts[5])) = V2
	V3 = 2
	oP = lc + V3
	hs = V2 - V3
	t6 = 0
	if base.B2i32(oP&3 == t6)|base.B2i32(hs == t6) == t6 {
		goto ip
	}
	jZ = oP
	j0 = hs
	oQ = base.B2i32(hs != t6)
aY:
	if oQ == 0 {
		goto dG
	}
	aov = int32(*(*uint8)(unsafe.Add(a, uint32(jZ))))
	if base.B2i32(95 == aov)|base.B2i32(uint32(j0) < 4) == 0 {
		goto iq
	}
	Wa = jZ
	zN = j0
ir:
	if zN == 0 {
		goto dG
	}
	ld = Wa
	le = zN
aD:
	ue = ld
	Wb = le
is:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aox = int32(*(*uint8)(unsafe.Add(a, uint32(ue))))
	if 95 == aox {
		goto it
	}
	Wc = 1
	Wd = Wb - Wc
	if Wd != 0 {
		ue = ue + Wc
		Wb = Wd
		goto is
	}
dG:
	uf = 0
iu:
	oR = hs
	oS = oP
iv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if oR == 0 {
		goto io
	}
	We = int32(*(*uint8)(unsafe.Add(a, uint32(oS))))
	if base.B2i32(We != 95)&base.B2i32(We != 48) != 0 {
		goto ie
	}
	Wf = 1
	oR = oR - Wf
	oS = oS + Wf
	goto iv
aZ:
	aoc = *(*int32)(unsafe.Add(a, _consts[2]))
	zB = k9 - aoc
	*(*int32)(unsafe.Add(a, _consts[5])) = zB
	if uint32(zB) < 3 {
		zC = k9
		goto dH
	}
	oL = *(*int32)(unsafe.Add(a, _consts[12]))
	if oL == 0 {
		zC = k9
		goto dH
	}
	aod = int32(*(*uint8)(unsafe.Add(a, uint32(oL)+4)))
	if aod&64 != 0 {
		goto dI
	}
	aoe = *(*int32)(unsafe.Add(a, uint32(oL)))
	VW = aoe - 1
	*(*int32)(unsafe.Add(a, uint32(oL))) = VW
	if VW != 0 {
		goto dI
	}
	m.StepsLeft = c - 1
	Fn4827(m, oL)
	a = m.M
	c = m.StepsLeft
	aof = m.ExcPending
	if aof != 0 {
		goto d
	}
dI:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	aog = *(*int32)(unsafe.Add(a, _consts[1]))
	zC = aog
dH:
	VX = *(*int32)(unsafe.Add(a, _consts[4]))
	jY = zC
dJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(VX) <= uint32(jY) {
		zD = jY
		zE = jY
		goto iw
	}
	lb = jY + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = lb
	aoh = int32(*(*uint8)(unsafe.Add(a, uint32(jY))))
	if aoh != 42 {
		jY = lb
		goto dJ
	}
	aoi = int32(*(*uint8)(unsafe.Add(a, uint32(lb))))
	if aoi != 47 {
		jY = lb
		goto dJ
	}
	zD = lb
	zE = lb
iw:
	if uint32(zD) < uint32(VX) {
		goto ix
	}
	aoj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(iD)+16)) = aoj
	aok = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	aol = Fn519(m, aok, 0, 8397902, iD+16)
	a = m.M
	c = m.StepsLeft
	aom = m.ExcPending
	if aom != 0 {
		goto d
	}
	if k8 != 0 {
		eL = iD
		eM = la
		goto E
	}
	aon = *(*int32)(unsafe.Add(a, _consts[1]))
	zF = aon
iy:
	zG = *(*int32)(unsafe.Add(a, _consts[2]))
	VZ = zF - zG
	*(*int32)(unsafe.Add(a, _consts[5])) = VZ
	aoo = *(*int32)(unsafe.Add(a, _consts[0]))
	oM = zG
	t5 = aoo
iz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(oM) < uint32(zF) {
		goto iA
	}
	if uint32(zB) < 3 {
		uX = oA
		pG = k8
		uY = zE
		uZ = oB
		u0 = oC
		pH = iD
		u1 = oD
		u2 = oE
		u3 = oF
		u4 = oG
		u5 = oH
		pI = la
		u6 = oI
		u7 = oJ
		u8 = oK
		vs = pL
		goto aV
	}
	abW = oA
	z9 = k8
	abX = zE
	abY = oB
	abZ = zG
	lw = VZ
	ab0 = oC
	Aa = iD
	ab1 = oD
	ab2 = oE
	ab3 = oF
	ab4 = oG
	ab5 = oH
	Ab = la
	ab6 = oI
	ab7 = oJ
	ab8 = oK
	aem = pL
	goto cw
S:
	f5 = iB - dx
	*(*int32)(unsafe.Add(a, _consts[5])) = f5
	*(*int32)(unsafe.Add(a, uint32(fq)+40)) = f5
	tV = 0
	if base.B2i32(dx&3 == tV)|base.B2i32(f5 == tV) == tV {
		goto iB
	}
	jW = dx
	jX = f5
	oy = base.B2i32(f5 != tV)
a0:
	if oy == 0 {
		goto dK
	}
	an3 = int32(*(*uint8)(unsafe.Add(a, uint32(jW))))
	if base.B2i32(95 == an3)|base.B2i32(uint32(jX) < 4) == 0 {
		goto iC
	}
	VP = jW
	zy = jX
iD:
	if zy == 0 {
		goto dK
	}
	k6 = VP
	k7 = zy
aE:
	t3 = k6
	VQ = k7
iE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an5 = int32(*(*uint8)(unsafe.Add(a, uint32(t3))))
	if 95 == an5 {
		goto iF
	}
	VR = 1
	VS = VQ - VR
	if VS != 0 {
		t3 = t3 + VR
		VQ = VS
		goto iE
	}
dK:
	VT = 0
iG:
	if VT != 0 {
		goto iH
	}
	m.StepsLeft = c - 1
	aqr = Fn286(m, dx, fq+56)
	a = m.M
	c = m.StepsLeft
	aob = m.ExcPending
	if aob != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(fp))) = aqr
iI:
	c9 = fp
	cX = iA
	cY = 261
	cZ = fq
	c0 = iC
	goto v
iJ:
	anY = *(*int32)(unsafe.Add(a, _consts[2]))
	fp = gy
	iA = cW
	dx = anY
	fq = cr
	iB = cq
	iC = cs
	goto S
aj:
	VG = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = VG
	anX = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = anX + VG
	ai = 409
	ak = k4
	am = k5
	goto f
dL:
	VF = *(*int32)(unsafe.Add(a, _consts[2]))
	an = VB
	ao = VF
	ap = 354
	aq = VD
	ar = VE
	as = VC - VF
	goto g
dM:
	if uint32(by) <= 72 {
		goto iK
	}
	if uint32(by) <= 84 {
		goto iL
	}
	if uint32(by) <= 90 {
		goto iM
	}
	if uint32(by) <= 93 {
		goto iN
	}
	if 95 < uint32(by) {
		Yl = a5
		Ym = a8
		Yn = a6
		Yo = a7
		goto dg
	}
	if by == 94 {
		o4 = zr
		o5 = a5
		o6 = a6
		o7 = a7
		goto aA
	}
	VB = a5
	VC = a8
	VD = a6
	VE = a7
	goto dL
iO:
	if uint32(v) <= 36 {
		goto iP
	}
	if uint32(v) <= 42 {
		goto iQ
	}
	if uint32(v) <= 45 {
		goto iR
	}
	switch v - 46 {
	case 0:
		ZT = r
		ZU = cp
		ZV = n
		ZW = o
		goto cX
	default:
		ZY = r
		ZZ = cp
		Z0 = n
		Z1 = o
		goto cW
	case 2:
		Z3 = r
		Z4 = cp
		Z5 = n
		Z6 = o
		goto cV
	}
dN:
	if uint32(dw) <= 12 {
		goto iS
	}
	if uint32(dw) <= 18 {
		goto iT
	}
	if uint32(dw) <= 21 {
		goto iU
	}
	switch dw - 22 {
	case 0:
		Xi = cW
		Xj = cq
		Xk = cr
		Xl = cs
		goto dt
	default:
		Xn = cW
		Xo = cq
		Xp = cr
		Xq = cs
		goto ds
	case 2:
		WK = cW
		WL = cq
		WM = cr
		WN = cs
		goto dy
	}
e:
	cp = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[1])) = cp
	if 48 < uint32(v) {
		zr = V
		a5 = r
		a8 = cp
		by = v
		a6 = n
		a7 = o
		goto dM
	}
	if 24 < uint32(v) {
		goto iO
	}
	gy = V
	cW = r
	cq = cp
	Vr = W
	dw = v
	Vs = X
	cr = n
	Vt = Y
	Vu = Z
	Vv = aa
	Vw = ab
	Vx = ac
	cs = o
	Vy = ad
	Vz = ae
	VA = af
	vq = ag
	goto dN
iV:
	jM = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = jM
	*(*int32)(unsafe.Add(a, _consts[1])) = jM
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(fL) <= 34 {
		goto iW
	}
	if uint32(fL) <= 45 {
		goto iX
	}
	if uint32(fL) < 48 {
		goto aF
	}
	if fL != 61 {
		pB = b
		pC = jM
		pD = d
		pE = f
		goto au
	}
	U8 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = U8
	*(*int32)(unsafe.Add(a, _consts[1])) = b + U8
	ai = 362
	ak = d
	am = f
	goto f
T:
	c9 = F
	cX = g
	cY = 268
	cZ = d
	c0 = f
	goto v
dO:
	y0 = UL + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = y0
	*(*int32)(unsafe.Add(a, _consts[5])) = y0 - b
	am2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y1 = base.B2i32(am2 != 39)
	jK = y0
dP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(jK) < uint32(bW) {
		goto iY
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = bW - b
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	goto T
iZ:
	UL = b
	goto dO
c:
	UK = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[1])) = UK
	gy = F
	cW = g
	cq = UK
	Vr = y
	dw = z
	Vs = dy
	cr = d
	Vt = A
	Vu = cT
	Vv = B
	Vw = C
	Vx = D
	cs = f
	Vy = c1
	Vz = dp
	VA = dg
	vq = do
	goto dN
i0:
	eF = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = eF
	*(*int32)(unsafe.Add(a, _consts[1])) = eF
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(cP) <= 83 {
		goto i1
	}
	if uint32(cP) <= 102 {
		goto i2
	}
	if uint32(cP) <= 111 {
		goto i3
	}
	if uint32(cP) <= 115 {
		goto i4
	}
	if base.B2i32(cP == 116)|base.B2i32(119 <= uint32(cP)) != 0 {
		eN = eF
		eO = d
		eP = f
		goto D
	}
L:
	eG = 0
	aK = b
	yL = 6
	Tk = cP
	yM = 5
i5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	te = Tk & 255
	if base.B2i32(te != 9)&base.B2i32(te != 32) == 0 {
		goto i6
	}
	switch te - 65 {
	case 0:
		goto dQ
	case 1:
		goto dR
	case 2, 4, 6, 7, 9, 10, 11, 12, 13, 15, 16, 19:
		goto a1
	case 3:
		goto dS
	case 5:
		goto dT
	case 8:
		goto dU
	case 14:
		goto dV
	case 17:
		goto dW
	case 18:
		goto dX
	case 20:
		goto dY
	case 21:
		goto dZ
	default:
	}
	switch te - 97 {
	case 0:
		goto dQ
	case 1:
		goto dR
	default:
	case 3:
		goto dS
	case 5:
		goto dT
	case 8:
		goto dU
	case 14:
		goto dV
	case 17:
		goto dW
	case 18:
		goto dX
	case 20:
		goto dY
	case 21:
		goto dZ
	}
a1:
	y = U
	z = 1
	A = p
	B = T
	C = s
	D = q
	goto c
i7:
	Ti = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Ti
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Ti
	alZ = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c - 1
	al0 = Fn649(m, alZ)
	a = m.M
	c = m.StepsLeft
	al1 = m.ExcPending
	if al1 != 0 {
		goto d
	}
	if al0 != 0 {
		goto i8
	}
	Tj = 0
i9:
	if Tj != 0 {
		eL = d
		eM = f
		goto E
	}
	al2 = *(*int32)(unsafe.Add(a, _consts[2]))
	al3 = int32(*(*int8)(unsafe.Add(a, uint32(al2))))
	ai = al3
	ak = d
	am = f
	goto f
ja:
	Te = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Te
	Tf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Tf != 42 {
		goto jb
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	alY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if alY != 61 {
		goto jc
	}
	Th = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = Th
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Th
	ai = 407
	ak = d
	am = f
	goto f
jd:
	Ta = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ta
	Tb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Tb != 43 {
		goto je
	}
	Td = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Td
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Td
	ai = 379
	ak = d
	am = f
	goto f
jf:
	S9 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = S9
	b0 = b
	ci = d
	cj = S9
	ck = f
	goto r
jg:
	yK = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yK
	td = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(td) <= 60 {
		goto jh
	}
	if td != 61 {
		goto ji
	}
	S8 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = S8
	*(*int32)(unsafe.Add(a, _consts[1])) = b + S8
	ai = 357
	ak = d
	am = f
	goto f
d0:
	S1 = yG + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = S1
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(yG)+1)))
	if uint32(tb) <= 44 {
		goto jj
	}
	if tb == 45 {
		goto d1
	}
	if 10 <= uint32((tb-48)&255) {
		y = U
		z = ta
		A = s6
		B = s7
		C = s8
		D = s9
		goto c
	}
	S2 = 1
jk:
	yH = S2
	oj = S1
	S3 = ta
	S4 = s6
d2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if yH == 0 {
		goto jl
	}
	kR = oj + 1
jm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = kR
	*(*int32)(unsafe.Add(a, _consts[1])) = kR
	tc = kR + 1
	if uint32(a3) <= uint32(tc) {
		h = bz
		i = d
		goto b
	}
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(kR))))
	if uint32(yJ) < 48 {
		fp = F
		iA = g
		dx = b
		fq = d
		iB = kR
		iC = f
		goto S
	}
	if uint32(yJ) < 58 {
		kR = tc
		goto jm
	}
	S5 = tc - 1
	if yJ != 95 {
		goto jn
	}
	yH = 0
	oj = S5
	S3 = 5
	S4 = tc
	goto d2
d3:
	yF = SZ
	fK = SW
	s3 = SX
	gs = SY
d4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if yF == 0 {
		goto jo
	}
	if uint32(gs) <= 69 {
		goto jp
	}
	if uint32(gs) <= 95 {
		goto jq
	}
	if gs == 101 {
		goto d5
	}
	fp = F
	iA = g
	dx = b
	fq = d
	iB = fK
	iC = f
	goto S
jr:
	kQ = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kQ
	*(*int32)(unsafe.Add(a, _consts[1])) = kQ
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(s2) <= 47 {
		goto js
	}
	if 58 <= uint32(s2) {
		goto jt
	}
	SW = p
	SX = kQ
	yE = s
	SY = q
	SZ = 0
	goto d3
ju:
	SQ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = SQ
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(sZ) <= 46 {
		goto jv
	}
	if sZ == 47 {
		goto jw
	}
	if sZ == 61 {
		goto jx
	}
	b0 = b
	ci = d
	cj = b + 1
	ck = f
	goto r
d6:
	iy = SL
	yA = SN
	yB = b
	fJ = SM
d7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if yA == 0 {
		goto jy
	}
	alP = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[16]))))
	if alP&64 != 0 {
		goto jz
	}
	if uint32(fJ) <= 69 {
		goto jA
	}
	if uint32(fJ) <= 95 {
		goto jB
	}
	if fJ == 101 {
		goto d8
	}
d9:
	gz = F
	un = g
	eK = b
	acJ = iy
	f7 = d
	uo = f
	goto cm
jC:
	kM = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kM
	*(*int32)(unsafe.Add(a, _consts[1])) = kM
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(eE) <= 88 {
		goto jD
	}
	if 110 < uint32(eE) {
		goto jE
	}
	if eE != 98 {
		goto a2
	}
jF:
	yr = kM
	SF = 3
jG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ys = yr + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ys
	if uint32(a3) <= uint32(yr+2) {
		h = bz
		i = d
		goto b
	}
	alJ = int32(*(*uint8)(unsafe.Add(a, uint32(ys))))
	if uint32((alJ-50)&255) < 254 {
		y = U
		z = SF
		A = p
		B = T
		C = eE
		D = q
		goto c
	}
	yt = ys
jH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kN = yt + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kN
	*(*int32)(unsafe.Add(a, _consts[1])) = kN
	if uint32(a3) <= uint32(yt+2) {
		h = bz
		i = d
		goto b
	}
	SG = int32(*(*uint8)(unsafe.Add(a, uint32(kN))))
	if 253 < uint32((SG-50)&255) {
		yt = kN
		goto jH
	}
	if SG == 95 {
		yr = kN
		SF = 14
		goto jG
	}
	iI = F
	uK = g
	AQ = kN
	hu = d
	uL = f
	aer = do
	goto ci
jI:
	SD = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = SD
	alI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if alI != 58 {
		b0 = b
		ci = d
		cj = SD
		ck = f
		goto r
	}
	SE = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = SE
	*(*int32)(unsafe.Add(a, _consts[1])) = b + SE
	ai = 402
	ak = d
	am = f
	goto f
ea:
	sR = sQ + 3
	jD = sQ + 1
	xS = sQ + 2
jJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jD
	if uint32(a3) <= uint32(jD+2) {
		h = bz
		i = d
		goto b
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if 39 < uint32(fH) {
		goto jK
	}
	if uint32(fH) <= 32 {
		goto jL
	}
	if fH == 34 {
		goto jM
	}
	if fH != 39 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	RQ = jD + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = RQ
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(RQ))))
	if base.B2i32(xU == 39)|base.B2i32(uint32((xU-48)&255) < 10) != 0 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	kK = sR
	oc = xU
jN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	xV = oc & 255
	if uint32(xV) <= 90 {
		goto jO
	}
	RT = oc & 255
	if uint32(RT) <= 96 {
		goto jP
	}
	if 122 < base.I32_extend8_s(oc) {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
eb:
	*(*int32)(unsafe.Add(a, _consts[1])) = kK
	if uint32(a3) <= uint32(kK+3) {
		h = bz
		i = d
		goto b
	}
	akE = int32(*(*uint8)(unsafe.Add(a, uint32(kK))))
	kK = kK + 1
	oc = akE
	goto jN
jQ:
	RP = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = RP
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RP
	ai = 376
	ak = d
	am = f
	goto f
jR:
	RO = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = RO
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RO
	ai = 365
	ak = d
	am = f
	goto f
ec:
	*(*int32)(unsafe.Add(a, _consts[5])) = RN - b
	ai = 371
	ak = d
	am = f
	goto f
jS:
	sO = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = sO
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(sP) < 60 {
		b0 = b
		ci = d
		cj = sO
		ck = f
		goto r
	}
	if sP != 60 {
		goto jT
	}
	ob = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = ob
	*(*int32)(unsafe.Add(a, _consts[1])) = ob
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(xR) < 60 {
		zO = b
		zP = ob
		zQ = d
		zR = f
		goto bs
	}
	if xR == 60 {
		sQ = ob
		c6 = U
		c7 = 7
		c8 = sO
		goto ea
	}
	if uint32(xR) < 62 {
		goto jR
	}
	zO = b
	zP = ob
	zQ = d
	zR = f
	goto bs
jU:
	xP = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = xP
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(xQ) < 61 {
		b0 = b
		ci = d
		cj = xP
		ck = f
		goto r
	}
	if xQ != 61 {
		goto jV
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	akC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if akC != 61 {
		goto jW
	}
	RL = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = RL
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RL
	ai = 372
	ak = d
	am = f
	goto f
jX:
	xN = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = xN
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(xO) < 61 {
		b0 = b
		ci = d
		cj = xN
		ck = f
		goto r
	}
	if xO != 61 {
		goto jY
	}
	RI = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = RI
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RI
	ai = 375
	ak = d
	am = f
	goto f
jZ:
	Rx = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Rx
	*(*int32)(unsafe.Add(a, _consts[1])) = Rx
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(sM) <= 61 {
		goto j0
	}
	if sM != 62 {
		goto j1
	}
	RA = 2
	RB = b + RA
	*(*int32)(unsafe.Add(a, _consts[1])) = RB
	akw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch akw - 10 {
	case 0:
		RE = RA
		goto ed
	default:
		sN = RB
	case 3:
		goto j2
	}
ee:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = sN - b
	akz = int32(*(*uint8)(unsafe.Add(a, uint32(sN-1))))
	if akz != 62 {
		goto j3
	}
j4:
	if g != 0 {
		goto j5
	}
	RH = 396
j6:
	ai = RH
	ak = d
	am = f
	goto f
i:
	akt = *(*int32)(unsafe.Add(a, _consts[4]))
	Ru = akt + 32
	sK = aw
	sL = ax
j7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Rv = sK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Rv
	if uint32(Ru) <= uint32(sK+2) {
		h = bz
		i = d
		goto b
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(Rv))))
	if uint32(oa) <= 95 {
		goto j8
	}
	Rw = oa - 96
	if 31 < uint32(Rw) {
		goto bt
	}
	if int32(1)<<(uint(Rw)%32)&-134217727 != 0 {
		V = F
		r = g
		W = av
		v = sL
		X = dy
		n = d
		Y = p
		Z = cT
		aa = T
		ab = s
		ac = q
		o = f
		ad = c1
		ae = dp
		af = dg
		ag = do
		goto e
	}
bt:
	fG = sK + 2
j9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = fG
	*(*int32)(unsafe.Add(a, _consts[1])) = fG
	if uint32(Ru) <= uint32(fG+1) {
		h = bz
		i = d
		goto b
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if uint32(ix) <= 92 {
		goto ka
	}
	if uint32(ix) <= 96 {
		goto kb
	}
	if 123 <= base.I32_extend8_s(ix) {
		oZ = F
		o0 = g
		o1 = fG
		o2 = d
		o3 = f
		goto aB
	}
bu:
	fG = fG + 1
	goto j9
ef:
	xK = Rq
	xL = Rs
	sJ = Rr
eg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if xL == 0 {
		goto kc
	}
	akr = int32(*(*int8)(unsafe.Add(a, uint32(sJ)+uint32(_consts[16]))))
	if akr < 0 {
		goto kd
	}
	Rt = *(*int32)(unsafe.Add(a, _consts[1]))
	if sJ != 92 {
		acl = F
		acm = g
		acn = Rt
		aco = d
		acp = f
		goto ct
	}
	aw = Rt
	av = sJ
	ax = 4
	goto i
y:
	Rq = dm
	Rr = dn
	Rs = 0
	goto ef
h:
	dm = at
	dn = au
	goto y
a:
	Rq = b
	Rr = e
	Rs = 1
	goto ef
ke:
	Q4 = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Q4
	*(*int32)(unsafe.Add(a, _consts[1])) = Q4
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(dl) <= 83 {
		goto kf
	}
	if 110 < uint32(dl) {
		goto kg
	}
	if dl == 98 {
		goto eh
	}
	if dl != 110 {
		e = dl
		goto a
	}
kh:
	Q5 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Q5
	*(*int32)(unsafe.Add(a, _consts[1])) = Q5
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if sG&223 != 68 {
		e = sG
		goto a
	}
	n6 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = n6
	*(*int32)(unsafe.Add(a, _consts[1])) = n6
	Q6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	akl = int32(*(*int8)(unsafe.Add(a, uint32(Q6)+uint32(_consts[16]))))
	if akl < 0 {
		at = n6
		au = sG
		goto h
	}
	if Q6 != 92 {
		W2 = g
		W3 = n6
		W4 = d
		W5 = f
		goto dw
	}
	aw = n6
	av = sG
	ax = 17
	goto i
ki:
	xJ = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = xJ
	*(*int32)(unsafe.Add(a, _consts[1])) = xJ
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(ed) <= 59 {
		goto kj
	}
	if uint32(ed) <= 82 {
		goto kk
	}
	if ed != 114 {
		e = ed
		goto a
	}
kl:
	QW = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = QW
	*(*int32)(unsafe.Add(a, _consts[1])) = QW
	QX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if QX&223 != 69 {
		e = QX
		goto a
	}
	QY = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = QY
	*(*int32)(unsafe.Add(a, _consts[1])) = QY
	QZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if QZ&223 != 65 {
		e = QZ
		goto a
	}
	Q0 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Q0
	*(*int32)(unsafe.Add(a, _consts[1])) = Q0
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sF&223 != 75 {
		e = sF
		goto a
	}
	n5 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = n5
	*(*int32)(unsafe.Add(a, _consts[1])) = n5
	Q1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akj = int32(*(*int8)(unsafe.Add(a, uint32(Q1)+uint32(_consts[16]))))
	if akj < 0 {
		at = n5
		au = sF
		goto h
	}
	if Q1 != 92 {
		YJ = g
		YK = n5
		YL = d
		YM = f
		goto db
	}
	aw = n5
	av = sF
	ax = 35
	goto i
km:
	Qi = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Qi
	*(*int32)(unsafe.Add(a, _consts[1])) = Qi
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(fF) <= 79 {
		goto kn
	}
	if 107 < uint32(fF) {
		goto ko
	}
	if fF != 97 {
		e = fF
		goto a
	}
kp:
	Qj = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Qj
	*(*int32)(unsafe.Add(a, _consts[1])) = Qj
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 84 < uint32(eD) {
		goto kq
	}
	if 76 < uint32(eD) {
		goto kr
	}
	if eD != 76 {
		e = eD
		goto a
	}
ks:
	Qk = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Qk
	*(*int32)(unsafe.Add(a, _consts[1])) = Qk
	Ql = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Ql&223 != 76 {
		e = Ql
		goto a
	}
	Qm = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Qm
	*(*int32)(unsafe.Add(a, _consts[1])) = Qm
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Qn&223 != 65 {
		e = Qn
		goto a
	}
	Qo = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Qo
	*(*int32)(unsafe.Add(a, _consts[1])) = Qo
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Qp&223 != 66 {
		e = Qp
		goto a
	}
	Qq = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Qq
	*(*int32)(unsafe.Add(a, _consts[1])) = Qq
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Qr&223 != 76 {
		e = Qr
		goto a
	}
	Qs = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Qs
	*(*int32)(unsafe.Add(a, _consts[1])) = Qs
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if sy&223 != 69 {
		e = sy
		goto a
	}
	nY = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = nY
	*(*int32)(unsafe.Add(a, _consts[1])) = nY
	Qt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	akb = int32(*(*int8)(unsafe.Add(a, uint32(Qt)+uint32(_consts[16]))))
	if akb < 0 {
		at = nY
		au = sy
		goto h
	}
	if Qt != 92 {
		abs = g
		abt = nY
		abu = d
		abv = f
		goto cE
	}
	aw = nY
	av = sy
	ax = 69
	goto i
kt:
	PX = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = PX
	*(*int32)(unsafe.Add(a, _consts[1])) = PX
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(ec) <= 79 {
		goto ku
	}
	if 104 < uint32(ec) {
		goto kv
	}
	if ec != 101 {
		e = ec
		goto a
	}
kw:
	PY = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = PY
	*(*int32)(unsafe.Add(a, _consts[1])) = PY
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 70 < uint32(iw) {
		goto kx
	}
	switch iw - 67 {
	case 0:
		goto ei
	default:
		e = iw
		goto a
	case 3:
		goto ej
	}
l:
	*(*int32)(unsafe.Add(a, _consts[1])) = aM
	zr = aN
	a5 = aO
	a8 = aM
	by = aP
	a6 = aQ
	a7 = aR
	goto dM
ky:
	Nh = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Nh
	*(*int32)(unsafe.Add(a, _consts[1])) = Nh
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch g3 - 76 {
	case 0:
		goto ek
	case 1:
		goto el
	case 2:
		goto em
	default:
	}
	switch g3 - 108 {
	case 0:
		goto ek
	case 1:
		goto el
	case 2:
		goto em
	default:
	}
	switch g3 - 86 {
	case 0:
		goto en
	case 1:
		e = g3
		goto a
	case 2:
		goto eo
	default:
	}
	switch g3 - 118 {
	case 0:
		goto en
	case 1:
		e = g3
		goto a
	case 2:
		goto eo
	default:
	}
	if base.B2i32(g3 != 67)&base.B2i32(g3 != 99) != 0 {
		e = g3
		goto a
	}
	Ni = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Ni
	*(*int32)(unsafe.Add(a, _consts[1])) = Ni
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Nj&223 != 72 {
		e = Nj
		goto a
	}
	Nk = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Nk
	*(*int32)(unsafe.Add(a, _consts[1])) = Nk
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if rS&223 != 79 {
		e = rS
		goto a
	}
	ns = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = ns
	*(*int32)(unsafe.Add(a, _consts[1])) = ns
	Nl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ajF = int32(*(*int8)(unsafe.Add(a, uint32(Nl)+uint32(_consts[16]))))
	if ajF < 0 {
		at = ns
		au = rS
		goto h
	}
	if Nl != 92 {
		XH = g
		XI = ns
		XJ = d
		XK = f
		goto do
	}
	aw = ns
	av = rS
	ax = 28
	goto i
kz:
	MP = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = MP
	*(*int32)(unsafe.Add(a, _consts[1])) = MP
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(dB) <= 85 {
		goto kA
	}
	if 110 < uint32(dB) {
		goto kB
	}
	if dB == 105 {
		goto ep
	}
	if dB != 110 {
		e = dB
		goto a
	}
kC:
	no = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = no
	*(*int32)(unsafe.Add(a, _consts[1])) = no
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ajB = int32(*(*int8)(unsafe.Add(a, uint32(MQ)+uint32(_consts[16]))))
	if ajB < 0 {
		at = no
		au = dB
		goto h
	}
	if MQ != 92 {
		Wl = g
		Wm = no
		Wn = d
		Wo = f
		goto dD
	}
	aw = no
	av = dB
	ax = 10
	goto i
kD:
	MC = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = MC
	*(*int32)(unsafe.Add(a, _consts[1])) = MC
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h8) <= 79 {
		goto kE
	}
	if 108 < uint32(h8) {
		goto kF
	}
	if h8 != 108 {
		e = h8
		goto a
	}
kG:
	MD = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = MD
	*(*int32)(unsafe.Add(a, _consts[1])) = MD
	ME = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ME&223 != 79 {
		e = ME
		goto a
	}
	MF = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = MF
	*(*int32)(unsafe.Add(a, _consts[1])) = MF
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if MG&223 != 66 {
		e = MG
		goto a
	}
	MH = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = MH
	*(*int32)(unsafe.Add(a, _consts[1])) = MH
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if MI&223 != 65 {
		e = MI
		goto a
	}
	MJ = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = MJ
	*(*int32)(unsafe.Add(a, _consts[1])) = MJ
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if rN&223 != 76 {
		e = rN
		goto a
	}
	nm = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = nm
	*(*int32)(unsafe.Add(a, _consts[1])) = nm
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ajz = int32(*(*int8)(unsafe.Add(a, uint32(MK)+uint32(_consts[16]))))
	if ajz < 0 {
		at = nm
		au = rN
		goto h
	}
	if MK != 92 {
		aag = g
		aah = nm
		aai = d
		aaj = f
		goto cT
	}
	aw = nm
	av = rN
	ax = 54
	goto i
kH:
	Lj = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Lj
	*(*int32)(unsafe.Add(a, _consts[1])) = Lj
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(dA) <= 83 {
		goto kI
	}
	if 109 < uint32(dA) {
		goto kJ
	}
	if dA == 102 {
		goto eq
	}
	if dA != 109 {
		e = dA
		goto a
	}
kK:
	Lk = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Lk
	*(*int32)(unsafe.Add(a, _consts[1])) = Lk
	Ll = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Ll&223 != 80 {
		e = Ll
		goto a
	}
	Lm = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Lm
	*(*int32)(unsafe.Add(a, _consts[1])) = Lm
	Ln = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Ln&223 != 76 {
		e = Ln
		goto a
	}
	Lo = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Lo
	*(*int32)(unsafe.Add(a, _consts[1])) = Lo
	Lp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Lp&223 != 69 {
		e = Lp
		goto a
	}
	Lq = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Lq
	*(*int32)(unsafe.Add(a, _consts[1])) = Lq
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Lr&223 != 77 {
		e = Lr
		goto a
	}
	Ls = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Ls
	*(*int32)(unsafe.Add(a, _consts[1])) = Ls
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Lt&223 != 69 {
		e = Lt
		goto a
	}
	Lu = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Lu
	*(*int32)(unsafe.Add(a, _consts[1])) = Lu
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Lv&223 != 78 {
		e = Lv
		goto a
	}
	Lw = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Lw
	*(*int32)(unsafe.Add(a, _consts[1])) = Lw
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Lx&223 != 84 {
		e = Lx
		goto a
	}
	Ly = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Ly
	*(*int32)(unsafe.Add(a, _consts[1])) = Ly
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if rH&223 != 83 {
		e = rH
		goto a
	}
	nf = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = nf
	*(*int32)(unsafe.Add(a, _consts[1])) = nf
	Lz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ajs = int32(*(*int8)(unsafe.Add(a, uint32(Lz)+uint32(_consts[16]))))
	if ajs < 0 {
		at = nf
		au = rH
		goto h
	}
	if Lz == 92 {
		goto kL
	}
	acg = g
	ach = nf
	aci = d
	acj = f
	goto cu
kM:
	KZ = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = KZ
	*(*int32)(unsafe.Add(a, _consts[1])) = KZ
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h4) <= 69 {
		goto kN
	}
	if 97 < uint32(h4) {
		goto kO
	}
	if h4 != 97 {
		e = h4
		goto a
	}
kP:
	K0 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = K0
	*(*int32)(unsafe.Add(a, _consts[1])) = K0
	K1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if K1&223 != 77 {
		e = K1
		goto a
	}
	K2 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = K2
	*(*int32)(unsafe.Add(a, _consts[1])) = K2
	K3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if K3&223 != 69 {
		e = K3
		goto a
	}
	K4 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = K4
	*(*int32)(unsafe.Add(a, _consts[1])) = K4
	K5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if K5&223 != 83 {
		e = K5
		goto a
	}
	K6 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = K6
	*(*int32)(unsafe.Add(a, _consts[1])) = K6
	K7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if K7&223 != 80 {
		e = K7
		goto a
	}
	K8 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = K8
	*(*int32)(unsafe.Add(a, _consts[1])) = K8
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if K9&223 != 65 {
		e = K9
		goto a
	}
	La = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = La
	*(*int32)(unsafe.Add(a, _consts[1])) = La
	Lb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Lb&223 != 67 {
		e = Lb
		goto a
	}
	Lc = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Lc
	*(*int32)(unsafe.Add(a, _consts[1])) = Lc
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if xj&223 != 69 {
		e = xj
		goto a
	}
	nb = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = nb
	*(*int32)(unsafe.Add(a, _consts[1])) = nb
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ajq = int32(*(*int8)(unsafe.Add(a, uint32(Ld)+uint32(_consts[16]))))
	if 0 <= ajq {
		goto kQ
	}
	dm = nb
	dn = xj
	goto y
kR:
	Ku = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Ku
	*(*int32)(unsafe.Add(a, _consts[1])) = Ku
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h3) <= 85 {
		goto kS
	}
	if 114 < uint32(h3) {
		goto kT
	}
	if h3 != 114 {
		e = h3
		goto a
	}
kU:
	Kv = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Kv
	*(*int32)(unsafe.Add(a, _consts[1])) = Kv
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(gY) <= 79 {
		goto kV
	}
	if 105 < uint32(gY) {
		goto kW
	}
	if gY != 105 {
		e = gY
		goto a
	}
kX:
	Kw = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Kw
	*(*int32)(unsafe.Add(a, _consts[1])) = Kw
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 86 < uint32(gZ) {
		goto kY
	}
	if gZ == 78 {
		goto er
	}
	if gZ == 86 {
		goto es
	}
	e = gZ
	goto a
kZ:
	Kd = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Kd
	*(*int32)(unsafe.Add(a, _consts[1])) = Kd
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(h2) <= 87 {
		goto k0
	}
	if 116 < uint32(h2) {
		goto k1
	}
	if h2 != 116 {
		e = h2
		goto a
	}
k2:
	Ke = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Ke
	*(*int32)(unsafe.Add(a, _consts[1])) = Ke
	Kf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Kf&223 != 65 {
		e = Kf
		goto a
	}
	Kg = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Kg
	*(*int32)(unsafe.Add(a, _consts[1])) = Kg
	Kh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Kh&223 != 84 {
		e = Kh
		goto a
	}
	Ki = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Ki
	*(*int32)(unsafe.Add(a, _consts[1])) = Ki
	Kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Kj&223 != 73 {
		e = Kj
		goto a
	}
	Kk = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Kk
	*(*int32)(unsafe.Add(a, _consts[1])) = Kk
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if rw&223 != 67 {
		e = rw
		goto a
	}
	m8 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = m8
	*(*int32)(unsafe.Add(a, _consts[1])) = m8
	Kl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ai8 = int32(*(*int8)(unsafe.Add(a, uint32(Kl)+uint32(_consts[16]))))
	if ai8 < 0 {
		at = m8
		au = rw
		goto h
	}
	if Kl != 92 {
		aau = g
		aav = m8
		aaw = d
		aax = f
		goto cQ
	}
	aw = m8
	av = rw
	ax = 57
	goto i
k3:
	J0 = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = J0
	*(*int32)(unsafe.Add(a, _consts[1])) = J0
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(gX) <= 82 {
		goto k4
	}
	if 104 < uint32(gX) {
		goto k5
	}
	if gX != 104 {
		e = gX
		goto a
	}
k6:
	J1 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = J1
	*(*int32)(unsafe.Add(a, _consts[1])) = J1
	J2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if J2&223 != 82 {
		e = J2
		goto a
	}
	J3 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = J3
	*(*int32)(unsafe.Add(a, _consts[1])) = J3
	J4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if J4&223 != 79 {
		e = J4
		goto a
	}
	J5 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = J5
	*(*int32)(unsafe.Add(a, _consts[1])) = J5
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ru&223 != 87 {
		e = ru
		goto a
	}
	m5 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = m5
	*(*int32)(unsafe.Add(a, _consts[1])) = m5
	J6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ai5 = int32(*(*int8)(unsafe.Add(a, uint32(J6)+uint32(_consts[16]))))
	if ai5 < 0 {
		at = m5
		au = ru
		goto h
	}
	if J6 != 92 {
		ZT = g
		ZU = m5
		ZV = d
		ZW = f
		goto cX
	}
	aw = m5
	av = ru
	ax = 46
	goto i
k7:
	JR = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = JR
	*(*int32)(unsafe.Add(a, _consts[1])) = JR
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(gW) <= 83 {
		goto k8
	}
	if 110 < uint32(gW) {
		goto k9
	}
	if gW != 110 {
		e = gW
		goto a
	}
la:
	JS = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = JS
	*(*int32)(unsafe.Add(a, _consts[1])) = JS
	JT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if JT&223 != 83 {
		e = JT
		goto a
	}
	JU = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = JU
	*(*int32)(unsafe.Add(a, _consts[1])) = JU
	JV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if JV&223 != 69 {
		e = JV
		goto a
	}
	JW = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = JW
	*(*int32)(unsafe.Add(a, _consts[1])) = JW
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rs&223 != 84 {
		e = rs
		goto a
	}
	m3 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = m3
	*(*int32)(unsafe.Add(a, _consts[1])) = m3
	JX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ai3 = int32(*(*int8)(unsafe.Add(a, uint32(JX)+uint32(_consts[16]))))
	if ai3 < 0 {
		at = m3
		au = rs
		goto h
	}
	if JX != 92 {
		Z3 = g
		Z4 = m3
		Z5 = d
		Z6 = f
		goto cV
	}
	aw = m3
	av = rs
	ax = 48
	goto i
lb:
	JQ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = JQ
	eN = JQ
	eO = d
	eP = f
	goto D
lc:
	JM = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = JM
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(m0) <= 95 {
		goto ld
	}
	JN = m0 - 96
	if base.B2i32(31 < uint32(JN))|base.B2i32(int32(1)<<(uint(JN)%32)&-134217727 == 0) != 0 {
		goto bv
	}
et:
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	ai = 403
	ak = d
	am = f
	goto f
le:
	JK = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = JK
	ai2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ai2 != 61 {
		b0 = b
		ci = d
		cj = JK
		ck = f
		goto r
	}
	JL = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = JL
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JL
	ai = 364
	ak = d
	am = f
	goto f
lf:
	*(*int32)(unsafe.Add(a, _consts[3])) = 2
	JJ = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = JJ
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JJ
	ai = 96
	ak = d
	am = f
	goto f
lg:
	JH = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = JH
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JH
	m.StepsLeft = c - 1
	Fn646(m, 0)
	a = m.M
	c = m.StepsLeft
	ai0 = m.ExcPending
	if ai0 != 0 {
		goto d
	}
	JI = 123
	m.StepsLeft = c - 1
	Fn647(m, JI)
	a = m.M
	c = m.StepsLeft
	ai1 = m.ExcPending
	if ai1 != 0 {
		goto d
	}
	ai = JI
	ak = d
	am = f
	goto f
lh:
	xf = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = xf
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(rr) <= 62 {
		goto li
	}
	if rr != 124 {
		b0 = b
		ci = d
		cj = xf
		ck = f
		goto r
	}
	JG = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = JG
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JG
	ai = 368
	ak = d
	am = f
	goto f
lj:
	Jy = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Jy
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jy
	mZ = *(*int32)(unsafe.Add(a, _consts[12]))
	if mZ != 0 {
		goto lk
	}
ll:
	aiV = *(*int32)(unsafe.Add(a, _consts[17]))
	if base.B2i32(aiV == 0) == 0 {
		goto lm
	}
ln:
	JB = 125
	m.StepsLeft = c - 1
	aiY = Fn649(m, JB)
	a = m.M
	c = m.StepsLeft
	aiZ = m.ExcPending
	if aiZ != 0 {
		goto d
	}
	if aiY != 0 {
		goto lo
	}
	JC = JB
lp:
	if g != 0 {
		goto lq
	}
	JD = 125
lr:
	ai = JD
	ak = d
	am = f
	goto f
ls:
	Jx = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Jx
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Jx
	m.StepsLeft = c - 1
	Fn647(m, 91)
	a = m.M
	c = m.StepsLeft
	aiR = m.ExcPending
	if aiR != 0 {
		goto d
	}
	ai = 355
	ak = d
	am = f
	goto f
U:
	eo = F
	iE = g
	ht = h0
	ef = d
	iF = f
	iG = 266
	goto ae
V:
	*(*int32)(unsafe.Add(a, _consts[5])) = hZ
	h0 = 1
	goto U
lt:
	Jr = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Jr
	*(*int32)(unsafe.Add(a, _consts[1])) = Jr
	Js = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Js&223 != 73 {
		e = Js
		goto a
	}
	Jt = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Jt
	*(*int32)(unsafe.Add(a, _consts[1])) = Jt
	Ju = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Ju&223 != 83 {
		e = Ju
		goto a
	}
	Jv = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Jv
	*(*int32)(unsafe.Add(a, _consts[1])) = Jv
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if rq&223 != 84 {
		e = rq
		goto a
	}
	mY = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = mY
	*(*int32)(unsafe.Add(a, _consts[1])) = mY
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aiQ = int32(*(*int8)(unsafe.Add(a, uint32(Jw)+uint32(_consts[16]))))
	if aiQ < 0 {
		at = mY
		au = rq
		goto h
	}
	if Jw != 92 {
		X7 = g
		X8 = mY
		X9 = d
		Ya = f
		goto dj
	}
	aw = mY
	av = rq
	ax = 33
	goto i
lu:
	Jj = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Jj
	*(*int32)(unsafe.Add(a, _consts[1])) = Jj
	Jk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Jk&223 != 65 {
		e = Jk
		goto a
	}
	Jl = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Jl
	*(*int32)(unsafe.Add(a, _consts[1])) = Jl
	Jm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Jm&223 != 84 {
		e = Jm
		goto a
	}
	Jn = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Jn
	*(*int32)(unsafe.Add(a, _consts[1])) = Jn
	Jo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Jo&223 != 67 {
		e = Jo
		goto a
	}
	Jp = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Jp
	*(*int32)(unsafe.Add(a, _consts[1])) = Jp
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rp&223 != 72 {
		e = rp
		goto a
	}
	mX = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = mX
	*(*int32)(unsafe.Add(a, _consts[1])) = mX
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aiP = int32(*(*int8)(unsafe.Add(a, uint32(Jq)+uint32(_consts[16]))))
	if aiP < 0 {
		at = mX
		au = rp
		goto h
	}
	if Jq != 92 {
		ZJ = g
		ZK = mX
		ZL = d
		ZM = f
		goto cZ
	}
	aw = mX
	av = rp
	ax = 44
	goto i
lv:
	Jh = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Jh
	*(*int32)(unsafe.Add(a, _consts[1])) = Jh
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ro&223 != 82 {
		e = ro
		goto a
	}
	mW = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = mW
	*(*int32)(unsafe.Add(a, _consts[1])) = mW
	Ji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aiO = int32(*(*int8)(unsafe.Add(a, uint32(Ji)+uint32(_consts[16]))))
	if aiO < 0 {
		at = mW
		au = ro
		goto h
	}
	if Ji != 92 {
		WA = g
		WB = mW
		WC = d
		WD = f
		goto dA
	}
	aw = mW
	av = ro
	ax = 12
	goto i
lw:
	IJ = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = IJ
	*(*int32)(unsafe.Add(a, _consts[1])) = IJ
	IK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if IK&223 != 69 {
		e = IK
		goto a
	}
	IL = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = IL
	*(*int32)(unsafe.Add(a, _consts[1])) = IL
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(fz) <= 84 {
		goto lx
	}
	if 112 < uint32(fz) {
		goto ly
	}
	if fz != 97 {
		e = fz
		goto a
	}
lz:
	IM = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = IM
	*(*int32)(unsafe.Add(a, _consts[1])) = IM
	IN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if IN&223 != 68 {
		e = IN
		goto a
	}
	IO = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = IO
	*(*int32)(unsafe.Add(a, _consts[1])) = IO
	IP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if IP&223 != 79 {
		e = IP
		goto a
	}
	IQ = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = IQ
	*(*int32)(unsafe.Add(a, _consts[1])) = IQ
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if IR&223 != 78 {
		e = IR
		goto a
	}
	IS = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = IS
	*(*int32)(unsafe.Add(a, _consts[1])) = IS
	IT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if IT&223 != 76 {
		e = IT
		goto a
	}
	IU = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = IU
	*(*int32)(unsafe.Add(a, _consts[1])) = IU
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if rl&223 != 89 {
		e = rl
		goto a
	}
	mT = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = mT
	*(*int32)(unsafe.Add(a, _consts[1])) = mT
	IV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aiL = int32(*(*int8)(unsafe.Add(a, uint32(IV)+uint32(_consts[16]))))
	if aiL < 0 {
		at = mT
		au = rl
		goto h
	}
	if IV == 92 {
		goto lA
	}
	WF = g
	WG = mT
	WH = d
	WI = f
	goto dz
lB:
	IF = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = IF
	*(*int32)(unsafe.Add(a, _consts[1])) = IF
	IG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if IG&223 != 65 {
		e = IG
		goto a
	}
	IH = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = IH
	*(*int32)(unsafe.Add(a, _consts[1])) = IH
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if rk&223 != 82 {
		e = rk
		goto a
	}
	mS = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = mS
	*(*int32)(unsafe.Add(a, _consts[1])) = mS
	II = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aiK = int32(*(*int8)(unsafe.Add(a, uint32(II)+uint32(_consts[16]))))
	if aiK < 0 {
		at = mS
		au = rk
		goto h
	}
	if II == 92 {
		aw = mS
		av = rk
		ax = 24
		goto i
	}
	WK = g
	WL = mS
	WM = d
	WN = f
	goto dy
lC:
	Ix = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Ix
	*(*int32)(unsafe.Add(a, _consts[1])) = Ix
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Iy&223 != 72 {
		e = Iy
		goto a
	}
	Iz = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Iz
	*(*int32)(unsafe.Add(a, _consts[1])) = Iz
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if IA&223 != 73 {
		e = IA
		goto a
	}
	IB = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = IB
	*(*int32)(unsafe.Add(a, _consts[1])) = IB
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if IC&223 != 76 {
		e = IC
		goto a
	}
	ID = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = ID
	*(*int32)(unsafe.Add(a, _consts[1])) = ID
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rj&223 != 69 {
		e = rj
		goto a
	}
	mR = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = mR
	*(*int32)(unsafe.Add(a, _consts[1])) = mR
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aiJ = int32(*(*int8)(unsafe.Add(a, uint32(IE)+uint32(_consts[16]))))
	if aiJ < 0 {
		at = mR
		au = rj
		goto h
	}
	if IE != 92 {
		WP = g
		zS = b
		WQ = mR
		WR = d
		WS = f
		goto dx
	}
	aw = mR
	av = rj
	ax = 49
	goto i
lD:
	It = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = It
	*(*int32)(unsafe.Add(a, _consts[1])) = It
	Iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Iu&223 != 79 {
		e = Iu
		goto a
	}
	Iv = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Iv
	*(*int32)(unsafe.Add(a, _consts[1])) = Iv
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ri&223 != 82 {
		e = ri
		goto a
	}
	mQ = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = mQ
	*(*int32)(unsafe.Add(a, _consts[1])) = mQ
	Iw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aiI = int32(*(*int8)(unsafe.Add(a, uint32(Iw)+uint32(_consts[16]))))
	if aiI < 0 {
		at = mQ
		au = ri
		goto h
	}
	if Iw != 92 {
		Xs = g
		Xt = mQ
		Xu = d
		Xv = f
		goto dr
	}
	aw = mQ
	av = ri
	ax = 25
	goto i
lE:
	Hx = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Hx
	*(*int32)(unsafe.Add(a, _consts[1])) = Hx
	Hy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Hy&223 != 73 {
		e = Hy
		goto a
	}
	Hz = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Hz
	*(*int32)(unsafe.Add(a, _consts[1])) = Hz
	HA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if HA&223 != 69 {
		e = HA
		goto a
	}
	HB = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = HB
	*(*int32)(unsafe.Add(a, _consts[1])) = HB
	HC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if HC&223 != 76 {
		e = HC
		goto a
	}
	HD = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = HD
	*(*int32)(unsafe.Add(a, _consts[1])) = HD
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if mE&223 != 68 {
		e = mE
		goto a
	}
	gJ = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = gJ
	*(*int32)(unsafe.Add(a, _consts[1])) = gJ
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aiy = int32(*(*int8)(unsafe.Add(a, uint32(gg)+uint32(_consts[16]))))
	if aiy < 0 {
		at = gJ
		au = mE
		goto h
	}
	if uint32(gg) <= 32 {
		goto lF
	}
	if uint32(gg) <= 46 {
		goto lG
	}
	HF = 50
	if gg == 47 {
		goto lH
	}
	if gg == 92 {
		aw = gJ
		av = mE
		ax = HF
		goto i
	}
	o8 = g
	o9 = gJ
	pa = d
	pb = f
	goto az
lI:
	E9 = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = E9
	*(*int32)(unsafe.Add(a, _consts[1])) = E9
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Fa != 95 {
		e = Fa
		goto a
	}
	Fb = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Fb
	*(*int32)(unsafe.Add(a, _consts[1])) = Fb
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch qD - 67 {
	case 0:
		goto eu
	case 1:
		goto ev
	case 2, 4, 6, 7, 8, 12, 14, 15, 16:
		e = qD
		goto a
	case 3:
		goto ew
	case 5:
		goto ex
	case 9:
		goto ey
	case 10:
		goto ez
	case 11:
		goto eA
	case 13:
		goto eB
	case 17:
		goto eC
	default:
	}
	switch qD - 99 {
	case 0:
		goto eu
	case 1:
		goto ev
	default:
		e = qD
		goto a
	case 3:
		goto ew
	case 5:
		goto ex
	case 9:
		goto ey
	case 10:
		goto ez
	case 11:
		goto eA
	case 13:
		goto eB
	case 17:
		goto eC
	}
lJ:
	qv = 0
	ER = b + 4
	if uint32(a3) <= uint32(ER) {
		h = qv
		i = d
		goto b
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ahU = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[18]))))
	if ahU&64 != 0 {
		goto lK
	}
	if uint32(eX) <= 63 {
		goto lL
	}
	if uint32(eX) <= 95 {
		goto lM
	}
	EU = eX - 96
	if 31 < uint32(EU) {
		goto eD
	}
	if int32(1)<<(uint(EU)%32)&-134217727 != 0 {
		goto M
	}
eD:
	wT = 1
lN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wU = b + wT
	*(*int32)(unsafe.Add(a, _consts[1])) = wU
	if uint32(a3) <= uint32(wU+1) {
		h = qv
		i = d
		goto b
	}
	EV = wT + 1
	ahZ = int32(*(*uint8)(unsafe.Add(a, uint32(wU))))
	ah0 = int32(*(*int8)(unsafe.Add(a, uint32(ahZ)+uint32(_consts[18]))))
	if ah0 < 0 {
		wT = EV
		goto lN
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = EV - 1
	EW = 11202028
	m.StepsLeft = c - 1
	ah1 = Fn409(m, EW)
	a = m.M
	c = m.StepsLeft
	ah2 = *(*int32)(unsafe.Add(a, uint32(ah1)))
	*(*int32)(unsafe.Add(a, _consts[3])) = ah2
	m.StepsLeft = c - 1
	Fn410(m, EW)
	a = m.M
	c = m.StepsLeft
	ui = F
	uj = g
	uk = d
	ul = f
	goto aX
ak:
	*(*int32)(unsafe.Add(a, _consts[5])) = gH - b
	if uint32(bW) < uint32(gH) {
		goto lO
	}
	if uint32(bW) <= uint32(gH) {
		EK = cT
		goto eE
	}
	ahQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ahQ != 92 {
		EK = b
		goto eE
	}
	EL = b
	EM = 0
lP:
	qt = gH
	wP = EM
	EN = EL
eF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if wP == 0 {
		goto lQ
	}
	ki = qt
	qu = qt - b
lR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ki) < uint32(bW) {
		goto lS
	}
lT:
	*(*int32)(unsafe.Add(a, _consts[5])) = qu
	m.StepsLeft = c - 1
	ahS = Fn648(m, F, b, qu, 96)
	a = m.M
	c = m.StepsLeft
	ahT = m.ExcPending
	if ahT != 0 {
		goto d
	}
	if ahS == 0 {
		goto T
	}
	if g != 0 {
		goto lU
	}
	EQ = 268
lV:
	ai = EQ
	ak = d
	am = f
	goto f
bw:
	*(*int32)(unsafe.Add(a, _consts[5])) = ml + 2
	h0 = 1
	goto U
N:
	*(*int32)(unsafe.Add(a, _consts[1])) = eW + 1
	goto bw
B:
	qs = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = dQ + qs
	*(*int32)(unsafe.Add(a, _consts[1])) = dP + qs
	m.StepsLeft = c - 1
	Fn646(m, qs)
	a = m.M
	c = m.StepsLeft
	ahN = m.ExcPending
	if ahN != 0 {
		goto d
	}
	h0 = qs
	goto U
lW:
	if uint32(a3) <= uint32(gD) {
		cS = d
		goto u
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(qr) <= 95 {
		goto lX
	}
	Et = 96
	if qr == Et {
		goto lY
	}
	if qr == 123 {
		goto lZ
	}
l0:
	Eu = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Eu
	gH = Eu
	goto ak
l1:
	if uint32(a3) <= uint32(gD) {
		cS = d
		goto u
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(qq) <= 35 {
		goto l2
	}
	if qq == 36 {
		goto l3
	}
	if qq == 123 {
		goto l4
	}
l5:
	D4 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = D4
	gG = D4
aG:
	*(*int32)(unsafe.Add(a, _consts[5])) = gG - b
	Eh = *(*int32)(unsafe.Add(a, _consts[10]))
	if Eh != 0 {
		goto l6
	}
	if uint32(bW) < uint32(gG) {
		goto l7
	}
	if uint32(bW) <= uint32(gG) {
		El = cT
		goto eG
	}
	ahy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ahy != 92 {
		El = b
		goto eG
	}
	Em = b
	En = 0
l8:
	wJ = gG
	wK = En
	Eo = Em
eH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if wK == 0 {
		goto l9
	}
	eV = wJ
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bW) <= uint32(eV) {
		wN = eV
		goto eI
	}
	gf = eV + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gf
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	switch wL - 34 {
	case 0:
		goto bx
	case 1:
		eV = gf
		goto aH
	case 2:
		goto ma
	default:
	}
	if wL == 92 {
		goto mb
	}
	if wL != 123 {
		eV = gf
		goto aH
	}
	ahz = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	if ahz != 36 {
		eV = gf
		goto aH
	}
bx:
	*(*int32)(unsafe.Add(a, _consts[1])) = eV
	wN = eV
eI:
	Er = wN - b
	*(*int32)(unsafe.Add(a, _consts[5])) = Er
	m.StepsLeft = c - 1
	ahA = Fn648(m, F, b, Er, 34)
	a = m.M
	c = m.StepsLeft
	ahB = m.ExcPending
	if ahB != 0 {
		goto d
	}
	if ahA == 0 {
		goto T
	}
	if g != 0 {
		goto mc
	}
	Es = 268
md:
	ai = Es
	ak = d
	am = f
	goto f
me:
	if uint32(a3) <= uint32(gD) {
		cS = d
		goto u
	}
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	qh = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qh
	if Ds != 36 {
		goto mf
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(qh))))
	if uint32(hE) <= 95 {
		goto mg
	}
	if uint32(hE) <= 122 {
		goto mh
	}
	if hE == 123 {
		goto mi
	}
	if 0 <= base.I32_extend8_s(hE) {
		goto al
	}
by:
	Dt = 0
	l5 = Dt
mj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Du = b + l5
	ws = Du + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = ws
	*(*int32)(unsafe.Add(a, _consts[1])) = ws
	if uint32(a3) <= uint32(Du+6) {
		h = Dt
		i = d
		goto b
	}
	iU = l5 + 1
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(ws))))
	agC = int32(*(*int8)(unsafe.Add(a, uint32(l6)+uint32(_consts[19]))))
	if agC < 0 {
		l5 = iU
		goto mj
	}
	eT = b + iU
	if uint32(l6) <= 62 {
		goto mk
	}
	if l6 == 63 {
		goto ml
	}
	if uint32((l6-65)&255) < 27 {
		goto mm
	}
eJ:
	*(*int32)(unsafe.Add(a, _consts[5])) = l5 + 2
	h0 = 1
	goto U
mn:
	Dj = 0
	if uint32(dJ) <= uint32(vw) {
		h = Dj
		i = d
		goto b
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(l3) <= 95 {
		goto mo
	}
	Dk = l3 - 96
	if 31 < uint32(Dk) {
		goto bz
	}
	if int32(1)<<(uint(Dk)%32)&-134217727 != 0 {
		goto W
	}
bz:
	Dl = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = Dl
	*(*int32)(unsafe.Add(a, _consts[1])) = Dl
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(fv) <= 95 {
		goto mp
	}
	if uint32(fv) <= 124 {
		goto mq
	}
	if fv == 125 {
		goto aI
	}
	if 0 <= base.I32_extend8_s(fv) {
		goto W
	}
aI:
	l4 = 1
	Dm = fv
mr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	qg = Dm & 255
	agu = int32(*(*int8)(unsafe.Add(a, uint32(qg)+uint32(_consts[19]))))
	if agu < 0 {
		goto ms
	}
	if base.B2i32(qg != 125)&base.B2i32(92 <= uint32(qg))|base.B2i32(uint32(qg) < 65) != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = l4
	*(*int32)(unsafe.Add(a, _consts[1])) = b + l4
	Dp = 11202028
	m.StepsLeft = c - 1
	agw = Fn409(m, Dp)
	a = m.M
	c = m.StepsLeft
	agx = *(*int32)(unsafe.Add(a, uint32(agw)))
	*(*int32)(unsafe.Add(a, _consts[3])) = agx
	m.StepsLeft = c - 1
	Fn410(m, Dp)
	a = m.M
	c = m.StepsLeft
	Dq = 0
	m.StepsLeft = c - 1
	Fn646(m, Dq)
	a = m.M
	c = m.StepsLeft
	agy = m.ExcPending
	if agy != 0 {
		goto d
	}
	eo = F
	iE = g
	ht = Dq
	ef = d
	iF = f
	iG = 270
	goto ae
mt:
	eR = 0
	if uint32(dJ) <= uint32(vw) {
		h = eR
		i = d
		goto b
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(c2) <= 48 {
		goto mu
	}
	if uint32(c2) <= 93 {
		goto mv
	}
	if uint32(c2) <= 96 {
		goto mw
	}
	if uint32(c2) < 123 {
		goto bA
	}
	if uint32(c2) < 127 {
		goto am
	}
	if 0 <= base.I32_extend8_s(c2) {
		goto bB
	}
bA:
	wq = 1
mx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wr = b + wq
	*(*int32)(unsafe.Add(a, _consts[1])) = wr
	if uint32(dJ) <= uint32(wr+1) {
		h = eR
		i = d
		goto b
	}
	Dd = wq + 1
	ago = int32(*(*uint8)(unsafe.Add(a, uint32(wr))))
	agp = int32(*(*uint8)(unsafe.Add(a, uint32(ago)+uint32(_consts[20]))))
	if agp&16 != 0 {
		wq = Dd
		goto mx
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = Dd - 1
	ui = F
	uj = g
	uk = d
	ul = f
	goto aX
my:
	if uint32(dJ) <= uint32(vw) {
		cS = d
		goto u
	}
	afZ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if afZ != 35 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	af0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if af0 != 33 {
		goto eK
	}
	CK = 0
	p6 = CK
mz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	CL = b + p6
	CM = CL + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = CM
	if uint32(dJ) <= uint32(CL+3) {
		h = CK
		i = d
		goto b
	}
	CN = p6 + 1
	af1 = int32(*(*uint8)(unsafe.Add(a, uint32(CM))))
	if af1 != 10 {
		p6 = CN
		goto mz
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = p6 + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + CN + 2
	af2 = 11294912
	af3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = af3 + 1
	goto at
hA:
	iM = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(iM+32) <= uint32(b+7) {
		cS = d
		goto u
	}
	afg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	lO = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = lO
	if afg == 60 {
		goto mA
	}
mB:
	*(*int32)(unsafe.Add(a, _consts[5])) = lO - b
	if uint32(lO) <= uint32(iM) {
		vQ = lO
		goto bC
	}
	m.StepsLeft = c - 1
	afi = Fn643(m)
	a = m.M
	c = m.StepsLeft
	afj = m.ExcPending
	if afj != 0 {
		goto d
	}
	if afi != 0 {
		goto mC
	}
	Ca = 0
mD:
	if g != 0 {
		goto mE
	}
	Cb = 0
mF:
	ai = Cb
	ak = d
	am = f
	goto f
hB:
	if uint32(BB) <= uint32(j8) {
		cS = d
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = j8
	if uint32(hy) < uint32(j8) {
		goto mG
	}
	aeP = *(*int32)(unsafe.Add(a, _consts[21]))
	aeQ = *(*int32)(unsafe.Add(a, _consts[6]))
	vz = *(*int32)(unsafe.Add(a, uint32(aeP+aeQ<<2-4)))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	lH = 0
	gd = b
	lI = -1
aJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(hy) <= uint32(gd) {
		goto mH
	}
	lJ = gd + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = lJ
	aeR = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	switch aeR - 10 {
	case 0:
		j9 = lJ
		goto bD
	default:
		gd = lJ
		goto aJ
	case 3:
		goto mI
	}
mJ:
	switch By {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 127:
		goto mK
	case 32, 33:
		goto mL
	case 34:
		goto mM
	case 35:
		goto mN
	case 36:
		goto mO
	case 37:
		goto hN
	case 38:
		goto iV
	case 39:
		goto iZ
	case 40:
		goto i0
	case 41, 93:
		goto i7
	case 42:
		goto ja
	case 43:
		goto jd
	case 44, 59, 64, 126:
		goto jf
	case 45:
		goto jg
	case 46:
		goto jr
	case 47:
		goto ju
	case 48:
		goto jC
	case 49, 50, 51, 52, 53, 54, 55, 56, 57:
		goto mP
	case 58:
		goto jI
	case 60:
		goto jS
	case 61:
		goto jU
	case 62:
		goto jX
	case 63:
		goto jZ
	case 65, 97:
		goto ke
	case 66, 98:
		goto ki
	case 67, 99:
		goto km
	case 68, 100:
		goto kt
	case 69, 101:
		goto ky
	case 70, 102:
		goto kz
	case 71, 103:
		goto kD
	default:
		dm = b
		dn = U
		goto y
	case 73, 105:
		goto kH
	case 76, 108:
		goto lt
	case 77, 109:
		goto lu
	case 78, 110:
		goto kM
	case 79, 111:
		goto lv
	case 80, 112:
		goto kR
	case 82, 114:
		goto lw
	case 83, 115:
		goto kZ
	case 84, 116:
		goto k3
	case 85, 117:
		goto k7
	case 86, 118:
		goto lB
	case 87, 119:
		goto lC
	case 88, 120:
		goto lD
	case 89, 121:
		goto lE
	case 91:
		goto lb
	case 92:
		goto lc
	case 94:
		goto le
	case 95:
		goto lI
	case 96:
		goto lf
	case 123:
		goto lg
	case 124:
		goto lh
	case 125:
		goto lj
	}
hy:
	bW = *(*int32)(unsafe.Add(a, _consts[4]))
	a3 = bW + 32
	if hx <= 1 {
		goto mQ
	}
	Bz = 2
	gD = b + Bz
	switch hx - Bz {
	case 0:
		goto lW
	default:
		goto l1
	case 2:
		goto me
	}
mQ:
	if hx == 1 {
		goto lJ
	}
	bz = 0
	if uint32(a3) <= uint32(b+16) {
		h = bz
		i = d
		goto b
	}
	By = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aev = int32(*(*uint8)(unsafe.Add(a, uint32(By)+uint32(_consts[16]))))
	if aev&32 == 0 {
		goto mJ
	}
	pM = b + 1
mR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = pM
	vv = pM + 1
	if uint32(a3) <= uint32(vv) {
		h = bz
		i = d
		goto b
	}
	aew = int32(*(*uint8)(unsafe.Add(a, uint32(pM))))
	aex = int32(*(*uint8)(unsafe.Add(a, uint32(aew)+uint32(_consts[16]))))
	if aex&32 != 0 {
		pM = vv
		goto mR
	}
	aec = vv
	goto cb
hz:
	vw = b + 2
	BA = *(*int32)(unsafe.Add(a, _consts[4]))
	dJ = BA + 32
	switch hx - 5 {
	case 0:
		goto mn
	default:
		goto mt
	case 2:
		goto my
	}
d:
	m.StepsLeft = c
	return 0
mP:
	SL = hw
	SM = s
	SN = 0
	goto d6
mO:
	pO = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = pO
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(lG) <= 95 {
		goto mS
	}
	BM = lG - 96
	if 31 < uint32(BM) {
		goto bE
	}
	if int32(1)<<(uint(BM)%32)&-134217727 != 0 {
		b0 = b
		ci = d
		cj = pO
		ck = f
		goto r
	}
bE:
	iK = 2
mT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	vy = b + iK
	*(*int32)(unsafe.Add(a, _consts[1])) = vy
	if uint32(a3) <= uint32(vy+1) {
		h = bz
		i = d
		goto b
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(vy))))
	if uint32(iL) <= 94 {
		goto mU
	}
	if uint32(iL) <= 96 {
		goto mV
	}
	if base.I32_extend8_s(iL) < 123 {
		goto a3
	}
	hZ = iK
	goto V
mN:
	BL = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = BL
	aeM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aeM == 91 {
		goto ls
	}
	A4 = BL
	goto cf
mM:
	ad0 = b
	goto ce
mL:
	BI = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = BI
	aeK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aeK != 61 {
		b0 = b
		ci = d
		cj = BI
		ck = f
		goto r
	}
	BJ = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = BJ
	aeL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aeL != 61 {
		RN = BJ
		goto ec
	}
	BK = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = BK
	*(*int32)(unsafe.Add(a, _consts[1])) = b + BK
	ai = 373
	ak = d
	am = f
	goto f
mK:
	BE = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = BE
	BF = b + BE
	*(*int32)(unsafe.Add(a, _consts[1])) = BF
	if uint32(BF) <= uint32(bW) {
		goto cc
	}
	m.StepsLeft = c - 1
	aeI = Fn643(m)
	a = m.M
	c = m.StepsLeft
	aeJ = m.ExcPending
	if aeJ != 0 {
		goto d
	}
	if aeI != 0 {
		goto mW
	}
	BG = 0
mX:
	if g != 0 {
		goto mY
	}
	BH = 0
mZ:
	ai = BH
	ak = d
	am = f
	goto f
mW:
	BG = 412
	goto mX
mY:
	BH = BG
	goto mZ
mS:
	if uint32(lG) < 65 {
		b0 = b
		ci = d
		cj = pO
		ck = f
		goto r
	}
	if uint32(lG) < 91 {
		goto bE
	}
	if lG != 95 {
		b0 = b
		ci = d
		cj = pO
		ck = f
		goto r
	}
	goto bE
a3:
	iK = iK + 1
	goto mT
mU:
	if uint32(iL) <= 57 {
		goto m0
	}
	if uint32((iL-65)&255) < 26 {
		goto a3
	}
	hZ = iK
	goto V
m0:
	if 48 <= uint32(iL) {
		goto a3
	}
	hZ = iK
	goto V
mV:
	if iL != 95 {
		hZ = iK
		goto V
	}
	goto a3
mG:
	m.StepsLeft = c - 1
	aeN = Fn643(m)
	a = m.M
	c = m.StepsLeft
	aeO = m.ExcPending
	if aeO != 0 {
		goto d
	}
	if aeN != 0 {
		goto m1
	}
	BN = 0
m2:
	if g != 0 {
		goto m3
	}
	BO = 0
m4:
	ai = BO
	ak = d
	am = f
	goto f
m1:
	BN = 412
	goto m2
m3:
	BO = BN
	goto m4
eL:
	B3 = B2 - vK
	*(*int32)(unsafe.Add(a, _consts[5])) = B3
	lL = B3 - pT
	m.StepsLeft = c - 1
	lM = Fn4873(m, lL&-8+24)
	a = m.M
	c = m.StepsLeft
	ae7 = m.ExcPending
	if ae7 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(lM)+12)) = lL
	*(*int32)(unsafe.Add(a, uint32(lM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lM))) = 94489280513
	B4 = lM + 16
	if lL != 0 {
		goto m5
	}
m6:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = lM
	B5 = 0
	*(*uint8)(unsafe.Add(a, uint32(lL+B4))) = uint8(B5)
	if g == B5 {
		goto eM
	}
	ae8 = *(*int32)(unsafe.Add(a, _consts[22]))
	if ae8|base.B2i32(vL == -1) != 0 {
		goto eM
	}
	B6 = 1
	ae9 = *(*int32)(unsafe.Add(a, _consts[2]))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae9-B6))))
	m.StepsLeft = c - 1
	afa = Fn644(m, F, B1, base.B2i32(vL == B6), base.B2i32(B7 == 10)|base.B2i32(B7 == 13), base.B2i32(pT != 0))
	a = m.M
	c = m.StepsLeft
	afb = m.ExcPending
	if afb != 0 {
		goto d
	}
	if afa == 0 {
		eL = d
		eM = f
		goto E
	}
eM:
	B8 = *(*int32)(unsafe.Add(a, _consts[2]))
	afc = *(*int32)(unsafe.Add(a, _consts[5]))
	afd = *(*int32)(unsafe.Add(a, _consts[0]))
	lN = B8
	pU = afd
m7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(B8+(afc-pT)) <= uint32(lN) {
		goto T
	}
	afe = int32(*(*uint8)(unsafe.Add(a, uint32(lN))))
	switch afe - 10 {
	case 0:
		goto eN
	default:
		vM = pU
	case 3:
		goto m8
	}
eO:
	lN = lN + 1
	pU = vM
	goto m7
m9:
	if hA != 3 {
		goto na
	}
	aeX = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	aeY = Fn498(m, aeX, 8500754, 0)
	a = m.M
	c = m.StepsLeft
	aeZ = m.ExcPending
	if aeZ != 0 {
		goto d
	}
	if g != 0 {
		eL = d
		eM = f
		goto E
	}
	ae0 = *(*int32)(unsafe.Add(a, _consts[1]))
	pS = ae0
nb:
	ae1 = int32(*(*uint8)(unsafe.Add(a, uint32(pS-ge-2))))
	if ae1 == 13 {
		goto nc
	}
nd:
	B0 = 1
ne:
	ae3 = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(ae3)
	ae4 = 11202012
	*(*int32)(unsafe.Add(a, _consts[1])) = pS + (0 - ge)
	*(*int32)(unsafe.Add(a, uint32(vz)+8)) = ge
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	ae5 = *(*int32)(unsafe.Add(a, _consts[2]))
	ae6 = *(*int32)(unsafe.Add(a, _consts[1]))
	vK = ae5
	B1 = ge
	B2 = ae6
	pT = B0
	vL = hA
	goto eL
mH:
	vK = b
	B1 = lH
	B2 = gd
	pT = 0
	vL = lI
	goto eL
bD:
	BQ = 0
	vA = hy - j9
	if uint32(vA) <= uint32(hy) {
		goto nf
	}
	vB = BQ
ng:
	hz = BQ
	hA = 0
nh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gE = hz + j9
	if vB == hz {
		ge = vB
		goto ni
	}
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	if base.B2i32(vC != 32)&base.B2i32(vC != 9) == 0 {
		goto nj
	}
	ge = hz
ni:
	if gE == hy {
		goto nk
	}
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	if uint32((BT&223-65)&255) < 26 {
		goto eP
	}
	BU = base.I32_extend8_s(BT)
	if BU == 95 {
		goto eP
	}
	if 0 <= BU {
		lH = ge
		gd = gE
		lI = hA
		goto aJ
	}
eP:
	pQ = *(*int32)(unsafe.Add(a, uint32(vz)+4))
	if vA-hz <= pQ {
		lH = ge
		gd = gE
		lI = hA
		goto aJ
	}
	aeW = *(*int32)(unsafe.Add(a, uint32(vz)))
	vF = 0
	if pQ == vF {
		vJ = vF
		goto eQ
	}
	vG = gE
	vH = aeW
	BV = pQ
nl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(vG))))
	BX = int32(*(*uint8)(unsafe.Add(a, uint32(vH))))
	if BW == BX {
		goto nm
	}
	vJ = BW - BX
eQ:
	if vJ != 0 {
		lH = ge
		gd = gE
		lI = hA
		goto aJ
	}
	pR = int32(*(*int8)(unsafe.Add(a, uint32(j9+pQ+hz))))
	BZ = 255
	if base.B2i32(uint32((pR-48)&BZ) < 10)|base.B2i32(uint32((pR&-33-65)&BZ) < 26)|(base.B2i32(pR == 95)|base.B2i32(pR < 0)) != 0 {
		lH = ge
		gd = gE
		lI = hA
		goto aJ
	}
	goto m9
mI:
	aeS = int32(*(*uint8)(unsafe.Add(a, uint32(lJ))))
	if aeS != 10 {
		j9 = lJ
		goto bD
	}
	BP = gd + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = BP
	j9 = BP
	goto bD
nf:
	vB = vA
	goto ng
nj:
	vD = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gE + vD
	if vC == 9 {
		goto nn
	}
	BR = vD
no:
	hz = hz + vD
	hA = BR | hA
	goto nh
nn:
	BR = 2
	goto no
nk:
	*(*int32)(unsafe.Add(a, _consts[5])) = hy - b
	aeT = *(*int32)(unsafe.Add(a, _consts[0]))
	lK = b
	pP = aeT
np:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(lK) < uint32(hy)) {
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
		goto T
	}
	aeU = int32(*(*uint8)(unsafe.Add(a, uint32(lK))))
	switch aeU - 10 {
	case 0:
		goto eR
	default:
		vE = pP
	case 3:
		goto nq
	}
eS:
	lK = lK + 1
	pP = vE
	goto np
eR:
	BS = pP + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = BS
	vE = BS
	goto eS
nq:
	aeV = int32(*(*uint8)(unsafe.Add(a, uint32(lK+1))))
	if aeV == 10 {
		vE = pP
		goto eS
	}
	goto eR
nm:
	vI = 1
	BY = BV - vI
	if BY != 0 {
		vG = vG + vI
		vH = vH + vI
		BV = BY
		goto nl
	}
	vJ = vF
	goto eQ
na:
	pS = hz + j9
	goto nb
nc:
	ae2 = int32(*(*uint8)(unsafe.Add(a, uint32(pS+(ge^-1)))))
	if ae2 == 10 {
		B0 = 2
		goto ne
	}
	goto nd
m5:
	base.MemoryCopy(m, B4, vK, lL)
	goto m6
eN:
	B9 = pU + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = B9
	vM = B9
	goto eO
m8:
	aff = int32(*(*uint8)(unsafe.Add(a, uint32(lN+1))))
	if aff == 10 {
		vM = pU
		goto eO
	}
	goto eN
bC:
	aft = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	eQ = vQ
bF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hB = iM - eQ
	pW = 0
	if base.B2i32(eQ&3 == pW)|base.B2i32(hB == pW) == pW {
		goto nr
	}
	iN = eQ
	iO = hB
	lQ = base.B2i32(hB != pW)
a4:
	if lQ == 0 {
		goto eT
	}
	afy = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	if base.B2i32(60 == afy)|base.B2i32(uint32(iO) < 4) == 0 {
		goto ns
	}
	Cq = iN
	vX = iO
nt:
	if vX == 0 {
		goto eT
	}
	ka = Cq
	kb = vX
aK:
	p4 = ka
	Cr = kb
nu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	afA = int32(*(*uint8)(unsafe.Add(a, uint32(p4))))
	if 60 == afA {
		goto nv
	}
	Cs = 1
	Ct = Cr - Cs
	if Ct != 0 {
		p4 = p4 + Cs
		Cr = Ct
		goto nu
	}
eT:
	vY = 0
nw:
	if vY != 0 {
		goto nx
	}
	er = iM
ny:
	*(*int32)(unsafe.Add(a, _consts[1])) = er
	if uint32(iM) <= uint32(er) {
		CD = er
		goto nz
	}
	afB = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if afB != 63 {
		eQ = er
		goto bF
	}
	if aft&1 != 0 {
		goto bG
	}
	afC = int32(*(*uint8)(unsafe.Add(a, uint32(er)+1)))
	if afC == 61 {
		goto bG
	}
	Cu = 8445475
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(er+1))))
	if Cv != 0 {
		goto nA
	}
	Cz = Cu
nB:
	v3 = Cz
	v4 = 0
eU:
	m.StepsLeft = c - 1
	afF = Fn6299(m, v4)
	a = m.M
	c = m.StepsLeft
	afG = int32(*(*uint8)(unsafe.Add(a, uint32(v3))))
	m.StepsLeft = c - 1
	afH = Fn6299(m, afG)
	a = m.M
	c = m.StepsLeft
	if afF-afH != 0 {
		eQ = er
		goto bF
	}
	CA = er + 4
	if CA == iM {
		goto bG
	}
	afI = int32(*(*uint8)(unsafe.Add(a, uint32(CA))))
	CB = afI - 9
	if base.B2i32(23 < uint32(CB))|base.B2i32(int32(1)<<(uint(CB)%32)&8388627 == 0) != 0 {
		eQ = er
		goto bF
	}
bG:
	CC = er - 1
	*(*int32)(unsafe.Add(a, _consts[1])) = CC
	CD = CC
nz:
	hC = CD - b
	*(*int32)(unsafe.Add(a, _consts[5])) = hC
	CE = *(*int32)(unsafe.Add(a, _consts[11]))
	if CE != 0 {
		goto nC
	}
	if hC == 1 {
		goto nD
	}
	m.StepsLeft = c - 1
	lV = Fn4873(m, hC&-8+24)
	a = m.M
	c = m.StepsLeft
	afT = m.ExcPending
	if afT != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(lV)+12)) = hC
	*(*int32)(unsafe.Add(a, uint32(lV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lV))) = 94489280513
	CH = lV + 16
	if hC != 0 {
		goto nE
	}
nF:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = lV
	afU = 0
	*(*uint8)(unsafe.Add(a, uint32(hC+CH))) = uint8(afU)
bH:
	CI = *(*int32)(unsafe.Add(a, _consts[2]))
	afV = *(*int32)(unsafe.Add(a, _consts[5]))
	afW = *(*int32)(unsafe.Add(a, _consts[0]))
	lW = CI
	p5 = afW
nG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(CI+afV) <= uint32(lW) {
		goto nH
	}
	afX = int32(*(*uint8)(unsafe.Add(a, uint32(lW))))
	switch afX - 10 {
	case 0:
		goto eV
	default:
		v6 = p5
	case 3:
		goto nI
	}
eW:
	lW = lW + 1
	p5 = v6
	goto nG
nJ:
	lP = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = lP
	*(*int32)(unsafe.Add(a, _consts[1])) = lP
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(vN) <= 79 {
		goto nK
	}
	if vN&223 != 80 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	afk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if afk&223 != 72 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 4
	afl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if afl&223 != 80 {
		goto eX
	}
	afm = 11202012
	vO = b + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = vO
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if uint32(pV) <= 12 {
		goto nL
	}
	if pV == 13 {
		goto nM
	}
	if pV == 32 {
		goto eY
	}
nN:
	*(*int32)(unsafe.Add(a, _consts[5])) = 5
	if vO == iM {
		goto a5
	}
	afn = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if afn != 1 {
		vQ = vO
		goto bC
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = lP
nO:
	Ch = 394
	if g != 0 {
		u9 = F
		va = g
		vb = hw
		vc = U
		A7 = Ch
		vd = dy
		ve = d
		vf = p
		vg = cT
		vh = T
		vi = s
		vj = q
		A8 = f
		vk = c1
		vl = dp
		vm = dg
		vt = do
		goto br
	}
	ai = Ch
	ak = d
	am = f
	goto f
mA:
	afh = int32(*(*uint8)(unsafe.Add(a, uint32(lO))))
	if afh == 63 {
		goto nJ
	}
	goto mB
mC:
	Ca = 412
	goto mD
mE:
	Cb = Ca
	goto mF
a5:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	goto nO
bI:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	afs = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if afs != 1 {
		vQ = lP
		goto bC
	}
	goto a5
nK:
	if vN != 61 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	Cc = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = Cc
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Cc
	if g != 0 {
		acB = g
		acC = b
		acD = 291
		acE = d
		acF = f
		goto cq
	}
	ai = 395
	ak = d
	am = f
	goto f
eX:
	*(*int32)(unsafe.Add(a, _consts[1])) = lP
	goto bI
eZ:
	*(*int32)(unsafe.Add(a, _consts[5])) = vP - b
	afp = int32(*(*uint8)(unsafe.Add(a, uint32(vP-1))))
	switch afp - 10 {
	case 0, 3:
		goto nP
	default:
		goto a5
	}
e0:
	Cg = Cf + b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Cg
	vP = Cg
	goto eZ
eY:
	Cf = 5
	goto e0
nM:
	Cd = 6
	Ce = b + Cd
	*(*int32)(unsafe.Add(a, _consts[1])) = Ce
	afo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if afo == 10 {
		Cf = Cd
		goto e0
	}
	vP = Ce
	goto eZ
nL:
	if 2 <= uint32((pV-9)&255) {
		goto nN
	}
	goto eY
nP:
	afq = 11294912
	afr = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = afr + 1
	goto a5
nr:
	afu = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if afu == 60 {
		goto nQ
	}
	Ci = 1
	pX = hB - Ci
	vR = 0
	pY = eQ + Ci
	if base.B2i32(pY&3 == vR)|base.B2i32(pX == vR) != 0 {
		iN = pY
		iO = pX
		lQ = base.B2i32(pX != vR)
		goto a4
	}
	afv = int32(*(*uint8)(unsafe.Add(a, uint32(pY))))
	if afv == 60 {
		ka = pY
		kb = pX
		goto aK
	}
	Cj = 2
	pZ = hB - Cj
	vS = 0
	p0 = eQ + Cj
	if base.B2i32(p0&3 == vS)|base.B2i32(pZ == vS) != 0 {
		iN = p0
		iO = pZ
		lQ = base.B2i32(pZ != vS)
		goto a4
	}
	afw = int32(*(*uint8)(unsafe.Add(a, uint32(p0))))
	if afw == 60 {
		ka = p0
		kb = pZ
		goto aK
	}
	vT = 3
	p1 = hB - vT
	vU = 0
	p2 = eQ + vT
	if base.B2i32(p2&vT == vU)|base.B2i32(p1 == vU) != 0 {
		iN = p2
		iO = p1
		lQ = base.B2i32(p1 != vU)
		goto a4
	}
	afx = int32(*(*uint8)(unsafe.Add(a, uint32(p2))))
	if afx == 60 {
		ka = p2
		kb = p1
		goto aK
	}
	Ck = 4
	Cl = hB - Ck
	iN = eQ + Ck
	iO = Cl
	lQ = base.B2i32(Cl != 0)
	goto a4
nQ:
	ka = eQ
	kb = hB
	goto aK
ns:
	p3 = iN
	vV = iO
nR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	afz = *(*int32)(unsafe.Add(a, uint32(p3)))
	Cm = afz ^ 1010580540
	Cn = -2139062144
	if (16843008-Cm|Cm)&Cn != Cn {
		ka = p3
		kb = vV
		goto aK
	}
	Co = 4
	Cp = p3 + Co
	vW = vV - Co
	if 3 < uint32(vW) {
		p3 = Cp
		vV = vW
		goto nR
	}
	Cq = Cp
	vX = vW
	goto nt
nv:
	vY = p4
	goto nw
nx:
	er = vY + 1
	goto ny
nA:
	aeh = 2
	vZ = er + aeh
	lR = Cu
	v0 = aeh
	lS = Cv
nS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v1 = int32(*(*uint8)(unsafe.Add(a, uint32(lR))))
	Cw = 0
	if base.B2i32(v1 == Cw)|base.B2i32(v0 == Cw) != 0 {
		v3 = lR
		v4 = lS
		goto eU
	}
	if lS != v1 {
		goto nT
	}
nU:
	v2 = 1
	Cx = lR + v2
	Cy = int32(*(*uint8)(unsafe.Add(a, uint32(vZ))))
	if Cy != 0 {
		vZ = vZ + v2
		lR = Cx
		v0 = v0 - v2
		lS = Cy
		goto nS
	}
	Cz = Cx
	goto nB
nT:
	m.StepsLeft = c - 1
	afD = Fn6299(m, lS)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	afE = Fn6299(m, v1)
	a = m.M
	c = m.StepsLeft
	if afD != afE {
		v3 = lR
		v4 = lS
		goto eU
	}
	goto nU
nC:
	CF = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = CF
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = CF
	m.StepsLeft = c - 1
	v5 = m.T0[CE].(func(*base.Module, int32, int32, int32, int32) int32)(m, d+56, d+40, b, hC)
	a = m.M
	c = m.StepsLeft
	afJ = m.ExcPending
	if afJ != 0 {
		goto d
	}
	afK = *(*int32)(unsafe.Add(a, uint32(d)+56))
	lT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = c - 1
	lU = Fn4873(m, lT&-8+24)
	a = m.M
	c = m.StepsLeft
	afL = m.ExcPending
	if afL != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(lU)+12)) = lT
	*(*int32)(unsafe.Add(a, uint32(lU)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lU))) = 94489280513
	CG = lU + 16
	if lT != 0 {
		goto nV
	}
nW:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = lU
	afM = 0
	*(*uint8)(unsafe.Add(a, uint32(lT+CG))) = uint8(afM)
	afN = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = c - 1
	Fn4827(m, afN)
	a = m.M
	c = m.StepsLeft
	afO = m.ExcPending
	if afO != 0 {
		goto d
	}
	afP = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(afP) <= uint32(v5) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = v5
	afQ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = afQ + v5
	goto bH
nV:
	base.MemoryCopy(m, CG, afK, lT)
	goto nW
nD:
	afR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	afS = *(*int32)(unsafe.Add(a, uint32(afR<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(F))) = afS
	goto bH
nE:
	base.MemoryCopy(m, CH, b, hC)
	goto nF
nH:
	c9 = F
	cX = g
	cY = 267
	cZ = d
	c0 = f
	goto v
eV:
	CJ = p5 + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = CJ
	v6 = CJ
	goto eW
nI:
	afY = int32(*(*uint8)(unsafe.Add(a, uint32(lW+1))))
	if afY == 10 {
		v6 = p5
		goto eW
	}
	goto eV
eK:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	goto at
bB:
	Df = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Df
	Dg = b + Df
	*(*int32)(unsafe.Add(a, _consts[1])) = Dg
	if uint32(Dg) <= uint32(BA) {
		goto cc
	}
	m.StepsLeft = c - 1
	ags = Fn643(m)
	a = m.M
	c = m.StepsLeft
	agt = m.ExcPending
	if agt != 0 {
		goto d
	}
	if ags != 0 {
		goto nX
	}
	Dh = 0
nY:
	if g != 0 {
		goto nZ
	}
	Di = 0
n0:
	ai = Di
	ak = d
	am = f
	goto f
aL:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	De = 11202028
	m.StepsLeft = c - 1
	agq = Fn409(m, De)
	a = m.M
	c = m.StepsLeft
	agr = *(*int32)(unsafe.Add(a, uint32(agq)))
	*(*int32)(unsafe.Add(a, _consts[3])) = agr
	m.StepsLeft = c - 1
	Fn410(m, De)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	goto T
a6:
	*(*int32)(unsafe.Add(a, _consts[5])) = qf - b
	agn = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	ai = agn
	ak = d
	am = f
	goto f
bJ:
	c9 = F
	cX = g
	cY = 271
	cZ = d
	c0 = f
	goto v
an:
	iT = kg - b
	*(*int32)(unsafe.Add(a, _consts[5])) = iT
	if iT == 1 {
		goto n1
	}
	m.StepsLeft = c - 1
	l2 = Fn4873(m, iT&-8+24)
	a = m.M
	c = m.StepsLeft
	agl = m.ExcPending
	if agl != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = iT
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = 94489280513
	Da = l2 + 16
	if iT != 0 {
		goto n2
	}
n3:
	agm = 0
	*(*uint8)(unsafe.Add(a, uint32(iT+Da))) = uint8(agm)
	Db = l2
	Dc = 262
n4:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Dc
	*(*int32)(unsafe.Add(a, uint32(F))) = Db
	goto bJ
X:
	qd = hD - b
	*(*int32)(unsafe.Add(a, _consts[5])) = qd
	if 10 <= uint32(qd) {
		goto n5
	}
n6:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	m.StepsLeft = c - 1
	agc = Fn6377(m, b, d+56, 10)
	a = m.M
	c = m.StepsLeft
	agd = m.ExcPending
	if agd != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = agc
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 4
	age = *(*int32)(unsafe.Add(a, _consts[13]))
	if age != 68 {
		goto bJ
	}
	agf = *(*int32)(unsafe.Add(a, _consts[5]))
	agg = *(*int32)(unsafe.Add(a, _consts[2]))
	wp = agg
	iS = agf
e1:
	m.StepsLeft = c - 1
	lZ = Fn4873(m, iS&-8+24)
	a = m.M
	c = m.StepsLeft
	agh = m.ExcPending
	if agh != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(lZ)+12)) = iS
	*(*int32)(unsafe.Add(a, uint32(lZ)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(lZ))) = 94489280513
	C9 = lZ + 16
	if iS != 0 {
		goto n7
	}
n8:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = lZ
	agi = 0
	*(*uint8)(unsafe.Add(a, uint32(iS+C9))) = uint8(agi)
	goto bJ
a7:
	*(*int32)(unsafe.Add(a, _consts[1])) = kf
	if qc != 0 {
		kg = kf
		goto an
	}
	hD = kf
	goto X
e2:
	qb = es
	C5 = c1
n9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wh = qb + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wh
	if uint32(dJ) <= uint32(qb+2) {
		h = eR
		i = d
		goto b
	}
	agb = int32(*(*uint8)(unsafe.Add(a, uint32(wh))))
	if uint32((agb-50)&255) < 254 {
		kf = qb
		qc = C5
		goto a7
	}
	wi = wh
oa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ke = wi + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ke
	*(*int32)(unsafe.Add(a, _consts[1])) = ke
	if uint32(dJ) <= uint32(wi+2) {
		h = eR
		i = d
		goto b
	}
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(ke))))
	if 253 < uint32((C6-50)&255) {
		wi = ke
		goto oa
	}
	if C6 == 95 {
		qb = ke
		C5 = 1
		goto n9
	}
	kg = ke
	goto an
ob:
	if eS != 66 {
		hD = es
		goto X
	}
	goto e2
e3:
	qa = es
	C3 = c1
oc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wf = qa + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wf
	if uint32(dJ) <= uint32(qa+2) {
		h = eR
		i = d
		goto b
	}
	aga = int32(*(*uint8)(unsafe.Add(a, uint32(wf))))
	if aga&248 != 48 {
		kf = qa
		qc = C3
		goto a7
	}
	wg = wf
od:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kd = wg + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kd
	*(*int32)(unsafe.Add(a, _consts[1])) = kd
	if uint32(dJ) <= uint32(wg+2) {
		h = eR
		i = d
		goto b
	}
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(kd))))
	if C4&248 == 48 {
		wg = kd
		goto od
	}
	if C4 == 95 {
		qa = kd
		C3 = 1
		goto oc
	}
	kg = kd
	goto an
e4:
	p9 = es
	C1 = c1
oe:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wd = p9 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wd
	if uint32(dJ) <= uint32(p9+2) {
		h = eR
		i = d
		goto b
	}
	af7 = int32(*(*uint8)(unsafe.Add(a, uint32(wd))))
	af8 = int32(*(*int8)(unsafe.Add(a, uint32(af7)+uint32(_consts[20]))))
	if 0 <= af8 {
		kf = p9
		qc = C1
		goto a7
	}
	we = wd
of:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kc = we + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kc
	*(*int32)(unsafe.Add(a, _consts[1])) = kc
	if uint32(dJ) <= uint32(we+2) {
		h = eR
		i = d
		goto b
	}
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(kc))))
	af9 = int32(*(*int8)(unsafe.Add(a, uint32(C2)+uint32(_consts[20]))))
	if af9 < 0 {
		we = kc
		goto of
	}
	if C2 == 95 {
		p9 = kc
		C1 = 1
		goto oe
	}
	kg = kc
	goto an
og:
	if eS == 79 {
		goto e3
	}
	if eS != 88 {
		hD = es
		goto X
	}
	goto e4
e5:
	v9 = CX
	p8 = CV
	CY = c1
	CZ = CW
e6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if v9 == 0 {
		goto oh
	}
	iR = CZ + 1
oi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = iR
	*(*int32)(unsafe.Add(a, _consts[1])) = iR
	wb = iR + 1
	if uint32(dJ) <= uint32(wb) {
		h = eR
		i = d
		goto b
	}
	wc = int32(*(*uint8)(unsafe.Add(a, uint32(iR))))
	if uint32(wc) < 48 {
		kg = iR
		goto an
	}
	if uint32(wc) < 58 {
		iR = wb
		goto oi
	}
	C0 = 1
	if wc != 95 {
		kg = iR
		goto an
	}
	v9 = 0
	p8 = wb - C0
	CY = C0
	goto e6
e7:
	CV = CU
	CW = dp
	CX = 0
	goto e5
oj:
	if uint32(eS) <= 98 {
		goto ok
	}
	if uint32(eS) <= 111 {
		goto ol
	}
	if eS == 120 {
		goto e4
	}
	hD = es
	goto X
om:
	CS = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = CS
	*(*int32)(unsafe.Add(a, _consts[1])) = b + CS
	CT = 11202028
	m.StepsLeft = c - 1
	af4 = Fn409(m, CT)
	a = m.M
	c = m.StepsLeft
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)))
	*(*int32)(unsafe.Add(a, _consts[3])) = af5
	m.StepsLeft = c - 1
	Fn410(m, CT)
	a = m.M
	c = m.StepsLeft
	ai = 93
	ak = d
	am = f
	goto f
on:
	CV = cT
	CW = es
	CX = 1
	goto e5
oo:
	p7 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = p7
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(lY) <= 95 {
		goto op
	}
	CR = lY - 96
	if 31 < uint32(CR) {
		goto bK
	}
	if int32(1)<<(uint(CR)%32)&-134217727 != 0 {
		qf = p7
		goto a6
	}
bK:
	iP = 2
oq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v8 = b + iP
	*(*int32)(unsafe.Add(a, _consts[1])) = v8
	if uint32(dJ) <= uint32(v8+1) {
		h = eR
		i = d
		goto b
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(v8))))
	if uint32(iQ) <= 94 {
		goto or
	}
	if uint32(iQ) <= 96 {
		goto os
	}
	if base.I32_extend8_s(iQ) < 123 {
		goto a8
	}
	hZ = iP
	goto V
am:
	CQ = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = CQ
	qf = CQ
	goto a6
mu:
	if uint32(c2) <= 32 {
		goto ot
	}
	if uint32(c2) <= 36 {
		goto ou
	}
	if c2 == 39 {
		goto aL
	}
	if c2 != 48 {
		goto am
	}
	es = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = es
	*(*int32)(unsafe.Add(a, _consts[1])) = es
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 88 < uint32(eS) {
		goto oj
	}
	if 66 < uint32(eS) {
		goto og
	}
	if uint32(eS) < 48 {
		hD = es
		goto X
	}
	if 58 <= uint32(eS) {
		goto ob
	}
	goto on
ot:
	if uint32(c2) <= 12 {
		goto ov
	}
	if base.B2i32(c2 == 13)|base.B2i32(c2 == 32) != 0 {
		goto aL
	}
	goto bB
ov:
	if 2 <= uint32((c2-9)&255) {
		goto bB
	}
	goto aL
ou:
	if uint32(c2) < 35 {
		goto am
	}
	if c2 == 36 {
		goto oo
	}
	goto aL
ow:
	if 65 <= uint32(c2) {
		goto bA
	}
	goto am
mv:
	if uint32(c2) <= 90 {
		goto ox
	}
	switch c2 - 91 {
	case 0:
		goto am
	default:
		goto aL
	case 2:
		goto om
	}
ox:
	if 57 < uint32(c2) {
		goto ow
	}
	lX = b + 1
oy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = lX
	*(*int32)(unsafe.Add(a, _consts[1])) = lX
	v7 = lX + 1
	if uint32(dJ) <= uint32(v7) {
		h = eR
		i = d
		goto b
	}
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(lX))))
	if 245 < uint32((CO-58)&255) {
		lX = v7
		goto oy
	}
	CP = v7 - 1
	if CO != 95 {
		hD = CP
		goto X
	}
	CU = CP
	goto e7
mw:
	if c2 == 95 {
		goto bA
	}
	goto am
op:
	if uint32(lY) < 65 {
		qf = p7
		goto a6
	}
	if uint32(lY) < 91 {
		goto bK
	}
	if lY != 95 {
		qf = p7
		goto a6
	}
	goto bK
a8:
	iP = iP + 1
	goto oq
or:
	if uint32(iQ) <= 57 {
		goto oz
	}
	if uint32((iQ-65)&255) < 26 {
		goto a8
	}
	hZ = iP
	goto V
oz:
	if 48 <= uint32(iQ) {
		goto a8
	}
	hZ = iP
	goto V
os:
	if iQ != 95 {
		hZ = iP
		goto V
	}
	goto a8
oA:
	CU = es
	goto e7
ok:
	switch eS - 95 {
	case 0:
		goto oA
	default:
		hD = es
		goto X
	case 3:
		goto e2
	}
ol:
	if eS != 111 {
		hD = es
		goto X
	}
	goto e3
oh:
	wa = p8 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = wa
	if uint32(dJ) <= uint32(p8+2) {
		h = eR
		i = d
		goto b
	}
	af6 = int32(*(*uint8)(unsafe.Add(a, uint32(wa))))
	if 9 < uint32((af6-48)&255) {
		kf = p8
		qc = CY
		goto a7
	}
	v9 = 1
	CZ = wa
	goto e6
n5:
	if qd != 10 {
		wp = b
		iS = qd
		goto e1
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C7 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if base.B2i32(wj == 0)|base.B2i32(wj != C7) != 0 {
		wn = wj
		wo = C7
		goto e8
	}
	wk = b + 1
	wl = 8660977
oB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(wl))))
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(wk))))
	if qe == 0 {
		wn = qe
		wo = wm
		goto e8
	}
	C8 = 1
	if qe == wm {
		wk = wk + C8
		wl = wl + C8
		goto oB
	}
	wn = qe
	wo = wm
e8:
	if 0 <= wn-wo {
		wp = b
		iS = 10
		goto e1
	}
	goto n6
n7:
	base.MemoryCopy(m, C9, wp, iS)
	goto n8
n1:
	agj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	agk = *(*int32)(unsafe.Add(a, uint32(agj<<2)+uint32(_consts[25])))
	Db = agk
	Dc = 6
	goto n4
n2:
	base.MemoryCopy(m, Da, b, iT)
	goto n3
nX:
	Dh = 412
	goto nY
nZ:
	Di = Dh
	goto n0
W:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	Dr = 11202028
	m.StepsLeft = c - 1
	agz = Fn409(m, Dr)
	a = m.M
	c = m.StepsLeft
	agA = *(*int32)(unsafe.Add(a, uint32(agz)))
	*(*int32)(unsafe.Add(a, _consts[3])) = agA
	m.StepsLeft = c - 1
	Fn410(m, Dr)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn646(m, 0)
	a = m.M
	c = m.StepsLeft
	agB = m.ExcPending
	if agB != 0 {
		goto d
	}
	goto at
mo:
	if uint32(l3) < 65 {
		goto W
	}
	if uint32(l3) < 91 {
		goto bz
	}
	if l3 != 95 {
		goto W
	}
	goto bz
mp:
	if uint32(fv) <= 64 {
		goto oC
	}
	if uint32(fv) < 92 {
		goto aI
	}
	if fv != 95 {
		goto W
	}
	goto aI
oC:
	if 10 <= uint32((fv-48)&255) {
		goto W
	}
	goto aI
mq:
	if base.B2i32(fv == 96)|base.B2i32(123 <= uint32(fv)) != 0 {
		goto W
	}
	goto aI
ms:
	Dn = b + l4
	Do = Dn + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Do
	if uint32(dJ) <= uint32(Dn+2) {
		h = Dj
		i = d
		goto b
	}
	agv = int32(*(*uint8)(unsafe.Add(a, uint32(Do))))
	l4 = l4 + 1
	Dm = agv
	goto mr
al:
	*(*int32)(unsafe.Add(a, _consts[5])) = 1
	if uint32(bW) < uint32(qh) {
		goto oD
	}
	agP = *(*int32)(unsafe.Add(a, _consts[21]))
	agQ = *(*int32)(unsafe.Add(a, _consts[6]))
	qi = *(*int32)(unsafe.Add(a, uint32(agP+agQ<<2-4)))
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	dh = b
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bW) <= uint32(dh) {
		qo = b
		wE = dh
		mc = cT
		goto e9
	}
	eh = dh + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = eh
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	switch qj - 10 {
	case 0:
		kh = eh
		goto bL
	case 1, 2:
		dh = eh
		goto J
	case 3:
		goto oE
	default:
	}
	if qj == 36 {
		goto oF
	}
	if qj == 92 {
		goto oG
	}
	if qj != 123 {
		dh = eh
		goto J
	}
	agR = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if agR != 36 {
		dh = eh
		goto J
	}
fa:
	*(*int32)(unsafe.Add(a, _consts[1])) = dh
	qo = b
	wE = dh
	mc = cT
e9:
	DX = wE - qo
	*(*int32)(unsafe.Add(a, _consts[5])) = DX
	md = DX - mc
	m.StepsLeft = c - 1
	iV = Fn4873(m, md&-8+24)
	a = m.M
	c = m.StepsLeft
	ag6 = m.ExcPending
	if ag6 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(iV)+12)) = md
	*(*int32)(unsafe.Add(a, uint32(iV)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(iV))) = 94489280513
	wF = iV + 16
	if md != 0 {
		goto oH
	}
oI:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = iV
	DY = 0
	*(*uint8)(unsafe.Add(a, uint32(md+wF))) = uint8(DY)
	wG = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == DY {
		goto bM
	}
	ag7 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ag7&1 != 0 {
		goto bM
	}
	ag8 = *(*int32)(unsafe.Add(a, _consts[22]))
	if ag8 != 0 {
		goto bM
	}
	DZ = 412
	ag9 = *(*int32)(unsafe.Add(a, uint32(qi)+8))
	aha = int32(*(*uint8)(unsafe.Add(a, uint32(qi)+12)))
	D0 = int32(*(*uint8)(unsafe.Add(a, uint32(wG-1))))
	m.StepsLeft = c - 1
	ahb = Fn644(m, F, ag9, aha, base.B2i32(D0 == 10)|base.B2i32(D0 == 13), base.B2i32(mc != 0))
	a = m.M
	c = m.StepsLeft
	ahc = m.ExcPending
	if ahc != 0 {
		goto d
	}
	if ahb == 0 {
		ai = DZ
		ak = d
		am = f
		goto f
	}
	ahd = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	m.StepsLeft = c - 1
	ahe = Fn648(m, F, wF, ahd, 0)
	a = m.M
	c = m.StepsLeft
	ahf = m.ExcPending
	if ahf != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4827(m, iV)
	a = m.M
	c = m.StepsLeft
	ahg = m.ExcPending
	if ahg != 0 {
		goto d
	}
	if ahe != 0 {
		ai = DZ
		ak = d
		am = f
		goto f
	}
	Bb = F
	ad8 = g
	ad9 = 268
	aea = d
	Bc = f
	goto cd
O:
	*(*int32)(unsafe.Add(a, _consts[1])) = eT + 1
	goto eJ
oJ:
	DB = eT + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = DB
	agM = int32(*(*uint8)(unsafe.Add(a, uint32(DB))))
	if agM != 62 {
		goto O
	}
	DC = eT + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = DC
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(DC))))
	if uint32(l8) <= 95 {
		goto oK
	}
	DD = l8 - 96
	if 31 < uint32(DD) {
		goto bN
	}
	if int32(1)<<(uint(DD)%32)&-134217727 != 0 {
		goto O
	}
bN:
	dP = eT
	dQ = iU
	goto B
oL:
	DA = l7 - 96
	if 31 < uint32(DA) {
		dP = eT
		dQ = iU
		goto B
	}
	if int32(1)<<(uint(DA)%32)&-134217727 != 0 {
		goto O
	}
	dP = eT
	dQ = iU
	goto B
mm:
	Dz = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = l5 + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = eT + Dz
	m.StepsLeft = c - 1
	Fn646(m, 6)
	a = m.M
	c = m.StepsLeft
	agL = m.ExcPending
	if agL != 0 {
		goto d
	}
	h0 = Dz
	goto U
ml:
	Dy = eT + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Dy
	agK = int32(*(*uint8)(unsafe.Add(a, uint32(Dy))))
	if agK == 45 {
		goto oJ
	}
	goto O
oM:
	agG = int32(*(*uint8)(unsafe.Add(a, uint32(qh))))
	if agG != 36 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn646(m, 0)
	a = m.M
	c = m.StepsLeft
	agH = m.ExcPending
	if agH != 0 {
		goto d
	}
	Dx = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Dx
	agI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = agI + Dx
	m.StepsLeft = c - 1
	Fn647(m, 123)
	a = m.M
	c = m.StepsLeft
	agJ = m.ExcPending
	if agJ != 0 {
		goto d
	}
	ai = 401
	ak = d
	am = f
	goto f
mf:
	if Ds == 123 {
		goto oM
	}
	goto al
mi:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn646(m, 5)
	a = m.M
	c = m.StepsLeft
	agE = m.ExcPending
	if agE != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn647(m, 123)
	a = m.M
	c = m.StepsLeft
	agF = m.ExcPending
	if agF != 0 {
		goto d
	}
	ai = 400
	ak = d
	am = f
	goto f
mg:
	if uint32(hE) < 65 {
		goto al
	}
	if uint32(hE) < 91 {
		goto by
	}
	if hE != 95 {
		goto al
	}
	goto by
mh:
	if hE == 96 {
		goto al
	}
	goto by
mk:
	if l6 != 45 {
		goto eJ
	}
	Dv = eT + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Dv
	agD = int32(*(*uint8)(unsafe.Add(a, uint32(Dv))))
	if agD != 62 {
		goto O
	}
	Dw = eT + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Dw
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(Dw))))
	if 95 < uint32(l7) {
		goto oL
	}
	if uint32(l7) < 65 {
		goto O
	}
	if uint32(l7) < 91 {
		dP = eT
		dQ = iU
		goto B
	}
	if l7 != 95 {
		goto O
	}
	dP = eT
	dQ = iU
	goto B
oK:
	if uint32(l8) < 65 {
		goto O
	}
	if uint32(l8) < 91 {
		goto bN
	}
	if l8 != 95 {
		goto O
	}
	goto bN
oD:
	m.StepsLeft = c - 1
	agN = Fn643(m)
	a = m.M
	c = m.StepsLeft
	agO = m.ExcPending
	if agO != 0 {
		goto d
	}
	if agN != 0 {
		goto oN
	}
	DE = 0
oO:
	if g != 0 {
		goto oP
	}
	DF = 0
oQ:
	ai = DF
	ak = d
	am = f
	goto f
oN:
	DE = 412
	goto oO
oP:
	DF = DE
	goto oQ
oG:
	if uint32(bW) <= uint32(eh) {
		dh = eh
		goto J
	}
	ag5 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	switch ag5 - 10 {
	case 0, 3:
		dh = eh
		goto J
	default:
	}
	DW = dh + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = DW
	dh = DW
	goto J
oF:
	DV = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	wD = base.I32_extend8_s(DV)
	if base.B2i32(wD < 0)|base.B2i32(uint32((DV&-33-65)&255) < 26)|base.B2i32(wD == 95) != 0 {
		goto fa
	}
	if wD&255 != 123 {
		dh = eh
		goto J
	}
	goto fa
bL:
	DH = 0
	wt = bW - kh
	if uint32(wt) <= uint32(bW) {
		goto oR
	}
	wu = DH
oS:
	hF = DH
	qk = 0
oT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gF = hF + kh
	if wu == hF {
		l9 = wu
		goto oU
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if base.B2i32(wv != 32)&base.B2i32(wv != 9) == 0 {
		goto oV
	}
	l9 = hF
oU:
	if gF == bW {
		goto oW
	}
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if uint32((DK&223-65)&255) < 26 {
		goto fb
	}
	DL = base.I32_extend8_s(DK)
	if DL == 95 {
		goto fb
	}
	if 0 <= DL {
		dh = gF
		goto J
	}
fb:
	qm = *(*int32)(unsafe.Add(a, uint32(qi)+4))
	if wt-hF <= qm {
		dh = gF
		goto J
	}
	agW = *(*int32)(unsafe.Add(a, uint32(qi)))
	wy = 0
	if qm == wy {
		wC = wy
		goto fc
	}
	wz = gF
	wA = agW
	DM = qm
oX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	DN = int32(*(*uint8)(unsafe.Add(a, uint32(wz))))
	DO = int32(*(*uint8)(unsafe.Add(a, uint32(wA))))
	if DN == DO {
		goto oY
	}
	wC = DN - DO
fc:
	if wC != 0 {
		dh = gF
		goto J
	}
	qn = int32(*(*int8)(unsafe.Add(a, uint32(qm+kh+hF))))
	DQ = 255
	if base.B2i32(uint32((qn-48)&DQ) < 10)|base.B2i32(uint32((qn&-33-65)&DQ) < 26)|(base.B2i32(qn == 95)|base.B2i32(qn < 0)) != 0 {
		dh = gF
		goto J
	}
	if qk != 3 {
		goto oZ
	}
	agX = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	agY = Fn498(m, agX, 8500754, 0)
	a = m.M
	c = m.StepsLeft
	agZ = m.ExcPending
	if agZ != 0 {
		goto d
	}
	if g != 0 {
		eL = d
		eM = f
		goto E
	}
	ag0 = *(*int32)(unsafe.Add(a, _consts[1]))
	mb = ag0
o0:
	ag1 = int32(*(*uint8)(unsafe.Add(a, uint32(mb-l9-2))))
	if ag1 == 13 {
		goto o1
	}
o2:
	DR = 1
o3:
	DS = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(DS)
	ag3 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ag3 == DS {
		goto o4
	}
	DT = mb - l9
	*(*int32)(unsafe.Add(a, _consts[1])) = DT
	DU = DT
o5:
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	ag4 = *(*int32)(unsafe.Add(a, _consts[2]))
	qo = ag4
	wE = DU
	mc = DR
	goto e9
oE:
	agS = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if agS != 10 {
		kh = eh
		goto bL
	}
	DG = dh + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = DG
	kh = DG
	goto bL
oR:
	wu = wt
	goto oS
oV:
	ww = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gF + ww
	if wv == 9 {
		goto o6
	}
	DI = ww
o7:
	hF = hF + ww
	qk = DI | qk
	goto oT
o6:
	DI = 2
	goto o7
oW:
	*(*int32)(unsafe.Add(a, _consts[5])) = bW - b
	agT = *(*int32)(unsafe.Add(a, _consts[0]))
	ma = b
	ql = agT
o8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(uint32(ma) < uint32(bW)) {
		*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
		goto T
	}
	agU = int32(*(*uint8)(unsafe.Add(a, uint32(ma))))
	switch agU - 10 {
	case 0:
		goto fd
	default:
		wx = ql
	case 3:
		goto o9
	}
fe:
	ma = ma + 1
	ql = wx
	goto o8
fd:
	DJ = ql + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = DJ
	wx = DJ
	goto fe
o9:
	agV = int32(*(*uint8)(unsafe.Add(a, uint32(ma+1))))
	if agV == 10 {
		wx = ql
		goto fe
	}
	goto fd
oY:
	wB = 1
	DP = DM - wB
	if DP != 0 {
		wz = wz + wB
		wA = wA + wB
		DM = DP
		goto oX
	}
	wC = wy
	goto fc
oZ:
	mb = hF + kh
	goto o0
o1:
	ag2 = int32(*(*uint8)(unsafe.Add(a, uint32(mb+(l9^-1)))))
	if ag2 == 10 {
		DR = 2
		goto o3
	}
	goto o2
o4:
	*(*int32)(unsafe.Add(a, _consts[28])) = l9
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(base.B2i32(qk == 1))
	DU = mb
	goto o5
oH:
	base.MemoryCopy(m, wF, qo, md)
	goto oI
bM:
	ahh = *(*int32)(unsafe.Add(a, _consts[5]))
	ahi = *(*int32)(unsafe.Add(a, _consts[0]))
	me = wG
	qp = ahi
pa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(wG+(ahh-mc)) <= uint32(me) {
		goto T
	}
	ahj = int32(*(*uint8)(unsafe.Add(a, uint32(me))))
	switch ahj - 10 {
	case 0:
		goto ff
	default:
		wH = qp
	case 3:
		goto pb
	}
fg:
	me = me + 1
	qp = wH
	goto pa
ff:
	D1 = qp + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = D1
	wH = D1
	goto fg
pb:
	ahk = int32(*(*uint8)(unsafe.Add(a, uint32(me+1))))
	if ahk == 10 {
		wH = qp
		goto fg
	}
	goto ff
bO:
	*(*int32)(unsafe.Add(a, _consts[5])) = mg + 2
	h0 = 1
	goto U
P:
	*(*int32)(unsafe.Add(a, _consts[1])) = eU + 1
	goto bO
pc:
	Ee = eU + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ee
	ahv = int32(*(*uint8)(unsafe.Add(a, uint32(Ee))))
	if ahv != 62 {
		goto P
	}
	Ef = eU + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Ef
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(Ef))))
	if uint32(mj) <= 95 {
		goto pd
	}
	Eg = mj - 96
	if 31 < uint32(Eg) {
		goto bP
	}
	if int32(1)<<(uint(Eg)%32)&-134217727 != 0 {
		goto P
	}
bP:
	dP = eU
	dQ = iW
	goto B
pe:
	Ed = mi - 96
	if 31 < uint32(Ed) {
		dP = eU
		dQ = iW
		goto B
	}
	if int32(1)<<(uint(Ed)%32)&-134217727 != 0 {
		goto P
	}
	dP = eU
	dQ = iW
	goto B
pf:
	Ec = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = mg + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = eU + Ec
	m.StepsLeft = c - 1
	Fn646(m, 6)
	a = m.M
	c = m.StepsLeft
	ahu = m.ExcPending
	if ahu != 0 {
		goto d
	}
	h0 = Ec
	goto U
pg:
	Eb = eU + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Eb
	aht = int32(*(*uint8)(unsafe.Add(a, uint32(Eb))))
	if aht == 45 {
		goto pc
	}
	goto P
l4:
	D9 = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = D9
	ahp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ahp != 36 {
		gG = D9
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn646(m, 0)
	a = m.M
	c = m.StepsLeft
	ahq = m.ExcPending
	if ahq != 0 {
		goto d
	}
	Ea = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = Ea
	ahr = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ahr + Ea
	m.StepsLeft = c - 1
	Fn647(m, 123)
	a = m.M
	c = m.StepsLeft
	ahs = m.ExcPending
	if ahs != 0 {
		goto d
	}
	ai = 401
	ak = d
	am = f
	goto f
l3:
	mf = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mf
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32(hG) <= 95 {
		goto ph
	}
	if uint32(hG) <= 122 {
		goto pi
	}
	if hG == 123 {
		goto pj
	}
	if 0 <= base.I32_extend8_s(hG) {
		gG = mf
		goto aG
	}
bQ:
	D5 = 0
	mg = D5
pk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D6 = b + mg
	wI = D6 + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = wI
	*(*int32)(unsafe.Add(a, _consts[1])) = wI
	if uint32(a3) <= uint32(D6+6) {
		h = D5
		i = d
		goto b
	}
	iW = mg + 1
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(wI))))
	ahl = int32(*(*int8)(unsafe.Add(a, uint32(mh)+uint32(_consts[19]))))
	if ahl < 0 {
		mg = iW
		goto pk
	}
	eU = b + iW
	if uint32(mh) <= 62 {
		goto pl
	}
	if mh == 63 {
		goto pg
	}
	if uint32((mh-65)&255) < 27 {
		goto pf
	}
	goto bO
l2:
	D2 = 34
	if qq != D2 {
		goto l5
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	D3 = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = D3
	*(*int32)(unsafe.Add(a, _consts[1])) = b + D3
	ai = D2
	ak = d
	am = f
	goto f
pj:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn646(m, 5)
	a = m.M
	c = m.StepsLeft
	ahn = m.ExcPending
	if ahn != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn647(m, 123)
	a = m.M
	c = m.StepsLeft
	aho = m.ExcPending
	if aho != 0 {
		goto d
	}
	ai = 400
	ak = d
	am = f
	goto f
ph:
	if uint32(hG) < 65 {
		gG = mf
		goto aG
	}
	if uint32(hG) < 91 {
		goto bQ
	}
	if hG != 95 {
		gG = mf
		goto aG
	}
	goto bQ
pi:
	if hG == 96 {
		gG = mf
		goto aG
	}
	goto bQ
pl:
	if mh != 45 {
		goto bO
	}
	D7 = eU + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = D7
	ahm = int32(*(*uint8)(unsafe.Add(a, uint32(D7))))
	if ahm != 62 {
		goto P
	}
	D8 = eU + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = D8
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(D8))))
	if 95 < uint32(mi) {
		goto pe
	}
	if uint32(mi) < 65 {
		goto P
	}
	if uint32(mi) < 91 {
		dP = eU
		dQ = iW
		goto B
	}
	if mi != 95 {
		goto P
	}
	dP = eU
	dQ = iW
	goto B
pd:
	if uint32(mj) < 65 {
		goto P
	}
	if uint32(mj) < 91 {
		goto bP
	}
	if mj != 95 {
		goto P
	}
	goto bP
l6:
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	Ei = b + Eh
	*(*int32)(unsafe.Add(a, _consts[1])) = Ei
	wN = Ei
	goto eI
l7:
	m.StepsLeft = c - 1
	ahw = Fn643(m)
	a = m.M
	c = m.StepsLeft
	ahx = m.ExcPending
	if ahx != 0 {
		goto d
	}
	if ahw != 0 {
		goto pm
	}
	Ej = 0
pn:
	if g != 0 {
		goto po
	}
	Ek = 0
pp:
	ai = Ek
	ak = d
	am = f
	goto f
pm:
	Ej = 412
	goto pn
po:
	Ek = Ej
	goto pp
eG:
	Em = El
	En = 1
	goto l8
l9:
	Ep = Eo + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ep
	wJ = Ep
	wK = 1
	goto eH
pq:
	wJ = gf
	wK = 0
	Eo = eV
	goto eH
mb:
	if uint32(bW) <= uint32(gf) {
		eV = gf
		goto aH
	}
	goto pq
ma:
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	wM = base.I32_extend8_s(Eq)
	if base.B2i32(wM < 0)|base.B2i32(uint32((Eq&-33-65)&255) < 26)|base.B2i32(wM == 95) != 0 {
		goto bx
	}
	if wM&255 != 123 {
		eV = gf
		goto aH
	}
	goto bx
mc:
	Es = 412
	goto md
lY:
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	EH = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = EH
	*(*int32)(unsafe.Add(a, _consts[1])) = b + EH
	ai = Et
	ak = d
	am = f
	goto f
pr:
	EG = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = ml + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = eW + EG
	m.StepsLeft = c - 1
	Fn646(m, 6)
	a = m.M
	c = m.StepsLeft
	ahM = m.ExcPending
	if ahM != 0 {
		goto d
	}
	h0 = EG
	goto U
ps:
	ED = eW + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = ED
	ahL = int32(*(*uint8)(unsafe.Add(a, uint32(ED))))
	if ahL != 62 {
		goto N
	}
	EE = eW + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = EE
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(EE))))
	if uint32(mo) <= 95 {
		goto pt
	}
	EF = mo - 96
	if 31 < uint32(EF) {
		goto bR
	}
	if int32(1)<<(uint(EF)%32)&-134217727 != 0 {
		goto N
	}
bR:
	dP = eW
	dQ = iX
	goto B
pu:
	EC = mn - 96
	if 31 < uint32(EC) {
		dP = eW
		dQ = iX
		goto B
	}
	if int32(1)<<(uint(EC)%32)&-134217727 != 0 {
		goto N
	}
	dP = eW
	dQ = iX
	goto B
pv:
	EB = eW + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = EB
	ahK = int32(*(*uint8)(unsafe.Add(a, uint32(EB))))
	if ahK == 45 {
		goto ps
	}
	goto N
lZ:
	Ez = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Ez
	ahG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ahG != 36 {
		gH = Ez
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn646(m, 0)
	a = m.M
	c = m.StepsLeft
	ahH = m.ExcPending
	if ahH != 0 {
		goto d
	}
	EA = 1
	*(*int32)(unsafe.Add(a, _consts[5])) = EA
	ahI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ahI + EA
	m.StepsLeft = c - 1
	Fn647(m, 123)
	a = m.M
	c = m.StepsLeft
	ahJ = m.ExcPending
	if ahJ != 0 {
		goto d
	}
	ai = 401
	ak = d
	am = f
	goto f
pw:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = gD
	m.StepsLeft = c - 1
	Fn646(m, 5)
	a = m.M
	c = m.StepsLeft
	ahE = m.ExcPending
	if ahE != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn647(m, 123)
	a = m.M
	c = m.StepsLeft
	ahF = m.ExcPending
	if ahF != 0 {
		goto d
	}
	ai = 400
	ak = d
	am = f
	goto f
a9:
	Ev = 0
	ml = Ev
px:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ew = b + ml
	wO = Ew + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = wO
	*(*int32)(unsafe.Add(a, _consts[1])) = wO
	if uint32(a3) <= uint32(Ew+6) {
		h = Ev
		i = d
		goto b
	}
	iX = ml + 1
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(wO))))
	ahC = int32(*(*int8)(unsafe.Add(a, uint32(mm)+uint32(_consts[19]))))
	if ahC < 0 {
		ml = iX
		goto px
	}
	eW = b + iX
	if uint32(mm) <= 62 {
		goto py
	}
	if mm == 63 {
		goto pv
	}
	if uint32((mm-65)&255) < 27 {
		goto pr
	}
	goto bw
pz:
	if uint32(hH) <= 122 {
		goto pA
	}
	if hH == 123 {
		goto pw
	}
	if 0 <= base.I32_extend8_s(hH) {
		gH = mk
		goto ak
	}
	goto a9
lX:
	if qr != 36 {
		goto l0
	}
	mk = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mk
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 95 < uint32(hH) {
		goto pz
	}
	if uint32(hH) < 65 {
		gH = mk
		goto ak
	}
	if uint32(hH) < 91 {
		goto a9
	}
	if hH != 95 {
		gH = mk
		goto ak
	}
	goto a9
pA:
	if hH == 96 {
		gH = mk
		goto ak
	}
	goto a9
py:
	if mm != 45 {
		goto bw
	}
	Ex = eW + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ex
	ahD = int32(*(*uint8)(unsafe.Add(a, uint32(Ex))))
	if ahD != 62 {
		goto N
	}
	Ey = eW + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ey
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(Ey))))
	if 95 < uint32(mn) {
		goto pu
	}
	if uint32(mn) < 65 {
		goto N
	}
	if uint32(mn) < 91 {
		dP = eW
		dQ = iX
		goto B
	}
	if mn != 95 {
		goto N
	}
	dP = eW
	dQ = iX
	goto B
pt:
	if uint32(mo) < 65 {
		goto N
	}
	if uint32(mo) < 91 {
		goto bR
	}
	if mo != 95 {
		goto N
	}
	goto bR
lO:
	m.StepsLeft = c - 1
	ahO = Fn643(m)
	a = m.M
	c = m.StepsLeft
	ahP = m.ExcPending
	if ahP != 0 {
		goto d
	}
	if ahO != 0 {
		goto pB
	}
	EI = 0
pC:
	if g != 0 {
		goto pD
	}
	EJ = 0
pE:
	ai = EJ
	ak = d
	am = f
	goto f
pB:
	EI = 412
	goto pC
pD:
	EJ = EI
	goto pE
eE:
	EL = EK
	EM = 1
	goto lP
lQ:
	EO = EN + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = EO
	qt = EO
	wP = 1
	goto eF
aM:
	ki = kj
	qu = qu + 1
	goto lR
pF:
	qt = kj
	wP = 0
	EN = ki
	goto eF
lS:
	kj = ki + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = kj
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(ki))))
	switch wQ - 92 {
	case 0:
		goto pG
	case 1, 2, 3:
		goto aM
	case 4:
		goto bS
	default:
	}
	if wQ != 36 {
		goto pH
	}
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	wR = base.I32_extend8_s(EP)
	if base.B2i32(wR < 0)|base.B2i32(uint32((EP&-33-65)&255) < 26)|base.B2i32(wR == 95) != 0 {
		goto bS
	}
	if wR&255 != 123 {
		goto aM
	}
bS:
	*(*int32)(unsafe.Add(a, _consts[1])) = ki
	goto lT
pI:
	ahR = int32(*(*uint8)(unsafe.Add(a, uint32(kj))))
	if ahR != 36 {
		goto aM
	}
	goto bS
pG:
	if uint32(kj) < uint32(bW) {
		goto pF
	}
	goto aM
pH:
	if wQ == 123 {
		goto pI
	}
	goto aM
lU:
	EQ = 412
	goto lV
lK:
	qw = b + 1
pJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = qw
	wS = qw + 1
	if uint32(a3) <= uint32(wS) {
		h = qv
		i = d
		goto b
	}
	ahV = int32(*(*uint8)(unsafe.Add(a, uint32(qw))))
	ahW = int32(*(*uint8)(unsafe.Add(a, uint32(ahV)+uint32(_consts[18]))))
	if ahW&64 != 0 {
		qw = wS
		goto pJ
	}
	aec = wS
	goto cb
fh:
	w0 = E6 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = w0
	E7 = w0 - b
	*(*int32)(unsafe.Add(a, _consts[5])) = E7
	mt = w0
	w1 = E7
pK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(bW) <= uint32(mt) {
		goto fi
	}
	w2 = mt + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = w2
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(mt))))
	if E8 != 63 {
		goto pL
	}
	ain = int32(*(*uint8)(unsafe.Add(a, uint32(w2))))
	if ain == 62 {
		goto fj
	}
pM:
	mt = w2
	w1 = w1 + 1
	goto pK
M:
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = b
	E5 = 11202028
	m.StepsLeft = c - 1
	ail = Fn409(m, E5)
	a = m.M
	c = m.StepsLeft
	aim = *(*int32)(unsafe.Add(a, uint32(ail)))
	*(*int32)(unsafe.Add(a, _consts[3])) = aim
	m.StepsLeft = c - 1
	Fn410(m, E5)
	a = m.M
	c = m.StepsLeft
	goto at
pN:
	qx = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = qx
	*(*int32)(unsafe.Add(a, _consts[1])) = qx
	ah4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ah4 == 42 {
		goto pO
	}
pP:
	mp = qx
fk:
	qA = mp - b
	*(*int32)(unsafe.Add(a, _consts[5])) = qA
	ah5 = base.B2i32(uint32(qA) < 3)
	if uint32(qA) < 3 {
		qB = bW
		wV = mp
		goto fl
	}
	mq = *(*int32)(unsafe.Add(a, _consts[12]))
	if mq == 0 {
		qB = bW
		wV = mp
		goto fl
	}
	ah6 = int32(*(*uint8)(unsafe.Add(a, uint32(mq)+4)))
	if ah6&64 != 0 {
		goto fm
	}
	ah7 = *(*int32)(unsafe.Add(a, uint32(mq)))
	E1 = ah7 - 1
	*(*int32)(unsafe.Add(a, uint32(mq))) = E1
	if E1 != 0 {
		goto fm
	}
	m.StepsLeft = c - 1
	Fn4827(m, mq)
	a = m.M
	c = m.StepsLeft
	ah8 = m.ExcPending
	if ah8 != 0 {
		goto d
	}
fm:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	ah9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aia = *(*int32)(unsafe.Add(a, _consts[4]))
	qB = aia
	wV = ah9
fl:
	kl = wV
fn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(qB) <= uint32(kl) {
		wW = kl
		goto pQ
	}
	mr = kl + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mr
	aib = int32(*(*uint8)(unsafe.Add(a, uint32(kl))))
	if aib != 42 {
		kl = mr
		goto fn
	}
	aic = int32(*(*uint8)(unsafe.Add(a, uint32(mr))))
	if aic != 47 {
		kl = mr
		goto fn
	}
	wW = mr
pQ:
	if uint32(wW) < uint32(qB) {
		goto pR
	}
	aid = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d))) = aid
	aie = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	aif = Fn519(m, aie, 0, 8397902, d)
	a = m.M
	c = m.StepsLeft
	aig = m.ExcPending
	if aig != 0 {
		goto d
	}
	if g != 0 {
		eL = d
		eM = f
		goto E
	}
	aih = *(*int32)(unsafe.Add(a, _consts[1]))
	wX = aih
pS:
	wY = *(*int32)(unsafe.Add(a, _consts[2]))
	E3 = wX - wY
	*(*int32)(unsafe.Add(a, _consts[5])) = E3
	aii = *(*int32)(unsafe.Add(a, _consts[0]))
	ms = wY
	qC = aii
pT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ms) < uint32(wX) {
		goto pU
	}
	if uint32(qA) < 3 {
		uX = F
		pG = g
		uY = hw
		uZ = U
		u0 = dy
		pH = d
		u1 = p
		u2 = cT
		u3 = T
		u4 = s
		u5 = q
		pI = f
		u6 = c1
		u7 = dp
		u8 = dg
		vs = do
		goto aV
	}
	abW = F
	z9 = g
	abX = hw
	abY = U
	abZ = wY
	lw = E3
	ab0 = dy
	Aa = d
	ab1 = p
	ab2 = cT
	ab3 = T
	ab4 = s
	ab5 = q
	Ab = f
	ab6 = c1
	ab7 = dp
	ab8 = dg
	aem = do
	goto cw
pV:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 1
	ah3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ah3 != 62 {
		goto M
	}
	EZ = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = EZ
	*(*int32)(unsafe.Add(a, _consts[1])) = b + EZ
	ai = 389
	ak = d
	am = f
	goto f
pW:
	EX = b + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = EX
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if EY == 42 {
		goto pN
	}
	if EY == 47 {
		E6 = EX
		goto fh
	}
	goto M
lL:
	if uint32(eX) <= 45 {
		goto pX
	}
	if eX == 47 {
		goto pW
	}
	if eX != 63 {
		goto M
	}
	ES = b + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ES
	*(*int32)(unsafe.Add(a, _consts[1])) = ES
	ahX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ahX != 45 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	ahY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ahY != 62 {
		goto M
	}
	ET = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = ET
	*(*int32)(unsafe.Add(a, _consts[1])) = b + ET
	ai = 390
	ak = d
	am = f
	goto f
pX:
	if eX == 45 {
		goto pV
	}
	if eX != 35 {
		goto M
	}
	E6 = b
	goto fh
lM:
	if eX == 64 {
		goto M
	}
	if base.B2i32(eX == 95)|base.B2i32(uint32(eX) < 91) != 0 {
		goto eD
	}
	goto M
pO:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(qy) <= 12 {
		goto pY
	}
	if qy == 32 {
		goto fo
	}
	if qy != 13 {
		goto fp
	}
fo:
	kk = ER
pZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kk
	E0 = kk + 1
	if uint32(a3) <= uint32(E0) {
		h = qv
		i = d
		goto b
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(kk))))
	if uint32(qz) <= 12 {
		goto p0
	}
	if qz == 13 {
		goto fq
	}
	if qz != 32 {
		mp = kk
		goto fk
	}
fq:
	kk = E0
	goto pZ
fp:
	*(*int32)(unsafe.Add(a, _consts[1])) = qx
	goto pP
pY:
	if uint32((qy-9)&255) < 2 {
		goto fo
	}
	goto fp
p0:
	if 1 < uint32((qz-9)&255) {
		mp = kk
		goto fk
	}
	goto fq
pR:
	E2 = wW + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = E2
	wX = E2
	goto pS
pU:
	aij = int32(*(*uint8)(unsafe.Add(a, uint32(ms))))
	switch aij - 10 {
	case 0:
		goto fr
	default:
		wZ = qC
	case 3:
		goto p1
	}
fs:
	ms = ms + 1
	qC = wZ
	goto pT
fr:
	E4 = qC + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = E4
	wZ = E4
	goto fs
p1:
	aik = int32(*(*uint8)(unsafe.Add(a, uint32(ms+1))))
	if aik == 10 {
		wZ = qC
		goto fs
	}
	goto fr
fi:
	*(*int32)(unsafe.Add(a, _consts[5])) = w1
	uX = F
	pG = g
	uY = hw
	uZ = U
	u0 = dy
	pH = d
	u1 = p
	u2 = cT
	u3 = T
	u4 = s
	u5 = q
	pI = f
	u6 = c1
	u7 = dp
	u8 = dg
	vs = do
	goto aV
p2:
	*(*int32)(unsafe.Add(a, _consts[1])) = mt
	goto fi
fj:
	goto p2
pL:
	switch E8 - 10 {
	case 0, 3:
		goto fj
	default:
		goto pM
	}
p3:
	aw = mD
	av = qN
	ax = 82
	goto i
p4:
	aw = my
	av = qI
	ax = 96
	goto i
p5:
	aw = mB
	av = qL
	ax = 95
	goto i
p6:
	aw = mC
	av = qM
	ax = 93
	goto i
p7:
	aw = mA
	av = qK
	ax = 87
	goto i
p8:
	if Hw == 92 {
		goto p3
	}
	abP = g
	abQ = mD
	abR = d
	abS = f
	goto cz
p9:
	aw = mv
	av = qF
	ax = 81
	goto i
qa:
	aw = mz
	av = qJ
	ax = 75
	goto i
qb:
	aw = mu
	av = qE
	ax = 74
	goto i
eC:
	Hl = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Hl
	*(*int32)(unsafe.Add(a, _consts[1])) = Hl
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Hm&223 != 82 {
		e = Hm
		goto a
	}
	Hn = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Hn
	*(*int32)(unsafe.Add(a, _consts[1])) = Hn
	Ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ho&223 != 65 {
		e = Ho
		goto a
	}
	Hp = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Hp
	*(*int32)(unsafe.Add(a, _consts[1])) = Hp
	Hq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Hq&223 != 73 {
		e = Hq
		goto a
	}
	Hr = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Hr
	*(*int32)(unsafe.Add(a, _consts[1])) = Hr
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Hs&223 != 84 {
		e = Hs
		goto a
	}
	Ht = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Ht
	*(*int32)(unsafe.Add(a, _consts[1])) = Ht
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Hu != 95 {
		e = Hu
		goto a
	}
	Hv = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Hv
	*(*int32)(unsafe.Add(a, _consts[1])) = Hv
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if qN != 95 {
		e = qN
		goto a
	}
	mD = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = mD
	*(*int32)(unsafe.Add(a, _consts[1])) = mD
	Hw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aix = int32(*(*int8)(unsafe.Add(a, uint32(Hw)+uint32(_consts[16]))))
	if 0 <= aix {
		goto p8
	}
	at = mD
	au = qN
	goto h
eB:
	G3 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = G3
	*(*int32)(unsafe.Add(a, _consts[1])) = G3
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if G4&223 != 82 {
		e = G4
		goto a
	}
	G5 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = G5
	*(*int32)(unsafe.Add(a, _consts[1])) = G5
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G6&223 != 79 {
		e = G6
		goto a
	}
	G7 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = G7
	*(*int32)(unsafe.Add(a, _consts[1])) = G7
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if G8&223 != 80 {
		e = G8
		goto a
	}
	G9 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = G9
	*(*int32)(unsafe.Add(a, _consts[1])) = G9
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Ha&223 != 69 {
		e = Ha
		goto a
	}
	Hb = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Hb
	*(*int32)(unsafe.Add(a, _consts[1])) = Hb
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Hc&223 != 82 {
		e = Hc
		goto a
	}
	Hd = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Hd
	*(*int32)(unsafe.Add(a, _consts[1])) = Hd
	He = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if He&223 != 84 {
		e = He
		goto a
	}
	Hf = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Hf
	*(*int32)(unsafe.Add(a, _consts[1])) = Hf
	Hg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Hg&223 != 89 {
		e = Hg
		goto a
	}
	Hh = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = Hh
	*(*int32)(unsafe.Add(a, _consts[1])) = Hh
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Hi != 95 {
		e = Hi
		goto a
	}
	Hj = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = Hj
	*(*int32)(unsafe.Add(a, _consts[1])) = Hj
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if qM != 95 {
		e = qM
		goto a
	}
	mC = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = mC
	*(*int32)(unsafe.Add(a, _consts[1])) = mC
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aiw = int32(*(*int8)(unsafe.Add(a, uint32(Hk)+uint32(_consts[16]))))
	if aiw < 0 {
		at = mC
		au = qM
		goto h
	}
	if Hk == 92 {
		goto p6
	}
	YA = g
	z1 = b
	YB = mC
	YC = d
	YD = f
	goto dd
eA:
	GI = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = GI
	*(*int32)(unsafe.Add(a, _consts[1])) = GI
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if GJ&223 != 65 {
		e = GJ
		goto a
	}
	GK = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = GK
	*(*int32)(unsafe.Add(a, _consts[1])) = GK
	GL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if GL&223 != 77 {
		e = GL
		goto a
	}
	GM = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = GM
	*(*int32)(unsafe.Add(a, _consts[1])) = GM
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if GN&223 != 69 {
		e = GN
		goto a
	}
	GO = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = GO
	*(*int32)(unsafe.Add(a, _consts[1])) = GO
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if GP&223 != 83 {
		e = GP
		goto a
	}
	GQ = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = GQ
	*(*int32)(unsafe.Add(a, _consts[1])) = GQ
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if GR&223 != 80 {
		e = GR
		goto a
	}
	GS = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = GS
	*(*int32)(unsafe.Add(a, _consts[1])) = GS
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if GT&223 != 65 {
		e = GT
		goto a
	}
	GU = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = GU
	*(*int32)(unsafe.Add(a, _consts[1])) = GU
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if GV&223 != 67 {
		e = GV
		goto a
	}
	GW = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = GW
	*(*int32)(unsafe.Add(a, _consts[1])) = GW
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if GX&223 != 69 {
		e = GX
		goto a
	}
	GY = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = GY
	*(*int32)(unsafe.Add(a, _consts[1])) = GY
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if GZ != 95 {
		e = GZ
		goto a
	}
	G1 = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = G1
	*(*int32)(unsafe.Add(a, _consts[1])) = G1
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if qL != 95 {
		e = qL
		goto a
	}
	mB = b + 13
	*(*int32)(unsafe.Add(a, _consts[15])) = mB
	*(*int32)(unsafe.Add(a, _consts[1])) = mB
	G2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	aiv = int32(*(*int8)(unsafe.Add(a, uint32(G2)+uint32(_consts[16]))))
	if aiv < 0 {
		at = mB
		au = qL
		goto h
	}
	if G2 == 92 {
		goto p5
	}
	VB = g
	VC = mB
	VD = d
	VE = f
	goto dL
ez:
	Gu = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Gu
	*(*int32)(unsafe.Add(a, _consts[1])) = Gu
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Gv&223 != 69 {
		e = Gv
		goto a
	}
	Gw = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Gw
	*(*int32)(unsafe.Add(a, _consts[1])) = Gw
	Gx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Gx&223 != 84 {
		e = Gx
		goto a
	}
	Gy = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Gy
	*(*int32)(unsafe.Add(a, _consts[1])) = Gy
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Gz&223 != 72 {
		e = Gz
		goto a
	}
	GA = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = GA
	*(*int32)(unsafe.Add(a, _consts[1])) = GA
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if GB&223 != 79 {
		e = GB
		goto a
	}
	GC = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = GC
	*(*int32)(unsafe.Add(a, _consts[1])) = GC
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if GD&223 != 68 {
		e = GD
		goto a
	}
	GE = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = GE
	*(*int32)(unsafe.Add(a, _consts[1])) = GE
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if GF != 95 {
		e = GF
		goto a
	}
	GG = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = GG
	*(*int32)(unsafe.Add(a, _consts[1])) = GG
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if qK != 95 {
		e = qK
		goto a
	}
	mA = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = mA
	*(*int32)(unsafe.Add(a, _consts[1])) = mA
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aiu = int32(*(*int8)(unsafe.Add(a, uint32(GH)+uint32(_consts[16]))))
	if aiu < 0 {
		at = mA
		au = qK
		goto h
	}
	if GH == 92 {
		goto p7
	}
	Yv = g
	Yw = mA
	Yx = d
	Yy = f
	goto de
ey:
	Gk = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Gk
	*(*int32)(unsafe.Add(a, _consts[1])) = Gk
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Gl&223 != 73 {
		e = Gl
		goto a
	}
	Gm = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Gm
	*(*int32)(unsafe.Add(a, _consts[1])) = Gm
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Gn&223 != 78 {
		e = Gn
		goto a
	}
	Go = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Go
	*(*int32)(unsafe.Add(a, _consts[1])) = Go
	Gp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Gp&223 != 69 {
		e = Gp
		goto a
	}
	Gq = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Gq
	*(*int32)(unsafe.Add(a, _consts[1])) = Gq
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Gr != 95 {
		e = Gr
		goto a
	}
	Gs = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Gs
	*(*int32)(unsafe.Add(a, _consts[1])) = Gs
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if qJ != 95 {
		e = qJ
		goto a
	}
	mz = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = mz
	*(*int32)(unsafe.Add(a, _consts[1])) = mz
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ait = int32(*(*int8)(unsafe.Add(a, uint32(Gt)+uint32(_consts[16]))))
	if ait < 0 {
		at = mz
		au = qJ
		goto h
	}
	if Gt == 92 {
		goto qa
	}
	Yq = g
	Yr = mz
	Ys = d
	Yt = f
	goto df
ex:
	FW = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = FW
	*(*int32)(unsafe.Add(a, _consts[1])) = FW
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if FX&223 != 65 {
		e = FX
		goto a
	}
	FY = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = FY
	*(*int32)(unsafe.Add(a, _consts[1])) = FY
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if FZ&223 != 76 {
		e = FZ
		goto a
	}
	F0 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = F0
	*(*int32)(unsafe.Add(a, _consts[1])) = F0
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if F1&223 != 84 {
		e = F1
		goto a
	}
	F2 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = F2
	*(*int32)(unsafe.Add(a, _consts[1])) = F2
	F3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if F3 != 95 {
		e = F3
		goto a
	}
	F4 = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = F4
	*(*int32)(unsafe.Add(a, _consts[1])) = F4
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if F5&223 != 67 {
		e = F5
		goto a
	}
	F6 = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = F6
	*(*int32)(unsafe.Add(a, _consts[1])) = F6
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F7&223 != 79 {
		e = F7
		goto a
	}
	F8 = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = F8
	*(*int32)(unsafe.Add(a, _consts[1])) = F8
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if F9&223 != 77 {
		e = F9
		goto a
	}
	Ga = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = Ga
	*(*int32)(unsafe.Add(a, _consts[1])) = Ga
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Gb&223 != 80 {
		e = Gb
		goto a
	}
	Gc = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = Gc
	*(*int32)(unsafe.Add(a, _consts[1])) = Gc
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if Gd&223 != 73 {
		e = Gd
		goto a
	}
	Ge = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = Ge
	*(*int32)(unsafe.Add(a, _consts[1])) = Ge
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Gf&223 != 76 {
		e = Gf
		goto a
	}
	Gg = b + 13
	*(*int32)(unsafe.Add(a, _consts[15])) = Gg
	*(*int32)(unsafe.Add(a, _consts[1])) = Gg
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if Gh&223 != 69 {
		e = Gh
		goto a
	}
	Gi = b + 14
	*(*int32)(unsafe.Add(a, _consts[15])) = Gi
	*(*int32)(unsafe.Add(a, _consts[1])) = Gi
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if qI&223 != 82 {
		e = qI
		goto a
	}
	my = b + 15
	*(*int32)(unsafe.Add(a, _consts[15])) = my
	*(*int32)(unsafe.Add(a, _consts[1])) = my
	Gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	ais = int32(*(*int8)(unsafe.Add(a, uint32(Gj)+uint32(_consts[16]))))
	if ais < 0 {
		at = my
		au = qI
		goto h
	}
	if Gj == 92 {
		goto p4
	}
	Yl = g
	Ym = my
	Yn = d
	Yo = f
	goto dg
ft:
	FF = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = FF
	*(*int32)(unsafe.Add(a, _consts[1])) = FF
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if FG&223 != 78 {
		e = FG
		goto a
	}
	FH = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = FH
	*(*int32)(unsafe.Add(a, _consts[1])) = FH
	FI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if FI&223 != 67 {
		e = FI
		goto a
	}
	FJ = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = FJ
	*(*int32)(unsafe.Add(a, _consts[1])) = FJ
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if FK&223 != 84 {
		e = FK
		goto a
	}
	FL = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = FL
	*(*int32)(unsafe.Add(a, _consts[1])) = FL
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if FM&223 != 73 {
		e = FM
		goto a
	}
	FN = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = FN
	*(*int32)(unsafe.Add(a, _consts[1])) = FN
	FO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if FO&223 != 79 {
		e = FO
		goto a
	}
	FP = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = FP
	*(*int32)(unsafe.Add(a, _consts[1])) = FP
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if FQ&223 != 78 {
		e = FQ
		goto a
	}
	FR = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = FR
	*(*int32)(unsafe.Add(a, _consts[1])) = FR
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if FS != 95 {
		e = FS
		goto a
	}
	FT = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = FT
	*(*int32)(unsafe.Add(a, _consts[1])) = FT
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if qH != 95 {
		e = qH
		goto a
	}
	mx = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = mx
	*(*int32)(unsafe.Add(a, _consts[1])) = mx
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	air = int32(*(*int8)(unsafe.Add(a, uint32(FU)+uint32(_consts[16]))))
	if air < 0 {
		at = mx
		au = qH
		goto h
	}
	FV = 92
	if FU == FV {
		aw = mx
		av = qH
		ax = FV
		goto i
	}
	Yh = g
	z0 = b
	Yi = mx
	Yj = d
	Yk = f
	goto dh
qc:
	if gI != 117 {
		e = gI
		goto a
	}
	goto ft
ev:
	Fx = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Fx
	*(*int32)(unsafe.Add(a, _consts[1])) = Fx
	Fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Fy&223 != 73 {
		e = Fy
		goto a
	}
	Fz = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Fz
	*(*int32)(unsafe.Add(a, _consts[1])) = Fz
	FA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if FA&223 != 82 {
		e = FA
		goto a
	}
	FB = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = FB
	*(*int32)(unsafe.Add(a, _consts[1])) = FB
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if FC != 95 {
		e = FC
		goto a
	}
	FD = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = FD
	*(*int32)(unsafe.Add(a, _consts[1])) = FD
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if qG != 95 {
		e = qG
		goto a
	}
	mw = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = mw
	*(*int32)(unsafe.Add(a, _consts[1])) = mw
	FE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aiq = int32(*(*int8)(unsafe.Add(a, uint32(FE)+uint32(_consts[16]))))
	if aiq < 0 {
		at = mw
		au = qG
		goto h
	}
	if FE != 92 {
		abi = g
		abj = mw
		abk = d
		abl = f
		goto cG
	}
	aw = mw
	av = qG
	ax = 67
	goto i
eu:
	Fl = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Fl
	*(*int32)(unsafe.Add(a, _consts[1])) = Fl
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Fm&223 != 76 {
		e = Fm
		goto a
	}
	Fn = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Fn
	*(*int32)(unsafe.Add(a, _consts[1])) = Fn
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Fo&223 != 65 {
		e = Fo
		goto a
	}
	Fp = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Fp
	*(*int32)(unsafe.Add(a, _consts[1])) = Fp
	Fq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Fq&223 != 83 {
		e = Fq
		goto a
	}
	Fr = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Fr
	*(*int32)(unsafe.Add(a, _consts[1])) = Fr
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Fs&223 != 83 {
		e = Fs
		goto a
	}
	Ft = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Ft
	*(*int32)(unsafe.Add(a, _consts[1])) = Ft
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Fu != 95 {
		e = Fu
		goto a
	}
	Fv = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Fv
	*(*int32)(unsafe.Add(a, _consts[1])) = Fv
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if qF != 95 {
		e = qF
		goto a
	}
	mv = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = mv
	*(*int32)(unsafe.Add(a, _consts[1])) = mv
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aip = int32(*(*int8)(unsafe.Add(a, uint32(Fw)+uint32(_consts[16]))))
	if aip < 0 {
		at = mv
		au = qF
		goto h
	}
	if Fw == 92 {
		goto p9
	}
	Yc = g
	Yd = mv
	Ye = d
	Yf = f
	goto di
ew:
	Fc = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Fc
	*(*int32)(unsafe.Add(a, _consts[1])) = Fc
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(gI) <= 85 {
		goto qd
	}
	if 105 < uint32(gI) {
		goto qc
	}
	if gI != 105 {
		e = gI
		goto a
	}
qe:
	Fd = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Fd
	*(*int32)(unsafe.Add(a, _consts[1])) = Fd
	Fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Fe&223 != 76 {
		e = Fe
		goto a
	}
	Ff = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Ff
	*(*int32)(unsafe.Add(a, _consts[1])) = Ff
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Fg&223 != 69 {
		e = Fg
		goto a
	}
	Fh = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Fh
	*(*int32)(unsafe.Add(a, _consts[1])) = Fh
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Fi != 95 {
		e = Fi
		goto a
	}
	Fj = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Fj
	*(*int32)(unsafe.Add(a, _consts[1])) = Fj
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if qE != 95 {
		e = qE
		goto a
	}
	mu = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = mu
	*(*int32)(unsafe.Add(a, _consts[1])) = mu
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aio = int32(*(*int8)(unsafe.Add(a, uint32(Fk)+uint32(_consts[16]))))
	if aio < 0 {
		at = mu
		au = qE
		goto h
	}
	if Fk == 92 {
		goto qb
	}
	Xx = g
	Xy = mu
	Xz = d
	XA = f
	goto dq
qd:
	if gI == 73 {
		goto qe
	}
	if gI == 85 {
		goto ft
	}
	e = gI
	goto a
bT:
	G = F
	t = g
	qO = w5
	iY = gJ
	H = mE
	aB = bW
	eY = w4
	E = bz
	I = dy
	k = d
	J = p
	K = cT
	L = T
	N = s
	O = q
	u = f
	P = c1
	Q = dp
	R = dg
	S = do
bU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch qO {
	case 0:
		goto qf
	case 1:
		goto qg
	default:
	}
	qP = iY + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = qP
	if uint32(aB+32) <= uint32(iY+2) {
		cS = k
		goto u
	}
	HH = int32(*(*uint8)(unsafe.Add(a, uint32(qP))))
	if HH == 42 {
		goto qh
	}
	if HH != 47 {
		V = G
		r = t
		W = H
		v = eY
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = qP
	b3 = H
	cn = aB
	b4 = eY
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
s:
	aiH = *(*int32)(unsafe.Add(a, _consts[4]))
	jf = ct + 1
qi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jf
	if uint32(aiH+32) <= uint32(jf+1) {
		cS = bZ
		goto u
	}
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(jf))))
	if uint32(rh) <= 10 {
		goto qj
	}
	if rh == 13 {
		dR = b1
		dS = b2
		dT = jf
		dU = b3
		dV = cn
		dW = b4
		dX = co
		dY = b5
		dZ = bZ
		d0 = b6
		d1 = b7
		d2 = b8
		d3 = b9
		d4 = ca
		d5 = cb
		d6 = cc
		d7 = cd
		d8 = ce
		eg = cl
		goto C
	}
qk:
	jf = jf + 1
	goto qi
lH:
	w4 = HF
	w5 = 2
	goto bT
ql:
	w4 = 50
	w5 = 1
	goto bT
bV:
	w4 = w3
	w5 = 0
	goto bT
lF:
	if uint32(gg) <= 12 {
		goto qm
	}
	HE = 50
	if gg == 13 {
		w3 = HE
		goto bV
	}
	if gg != 32 {
		o8 = g
		o9 = gJ
		pa = d
		pb = f
		goto az
	}
	w3 = HE
	goto bV
qm:
	if 2 <= uint32((gg-9)&255) {
		o8 = g
		o9 = gJ
		pa = d
		pb = f
		goto az
	}
	w3 = 50
	goto bV
lG:
	if gg != 35 {
		o8 = g
		o9 = gJ
		pa = d
		pb = f
		goto az
	}
	goto ql
C:
	G = dR
	t = dS
	qO = 0
	iY = dT
	H = dU
	aB = dV
	eY = dW
	E = dX
	I = dY
	k = dZ
	J = d0
	K = d1
	L = d2
	N = d3
	O = d4
	u = d5
	P = d6
	Q = d7
	R = d8
	S = eg
	goto bU
qn:
	if mI != 13 {
		b1 = G
		b2 = t
		ct = c3
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	dR = G
	dS = t
	dT = c3
	dU = H
	dV = aB
	dW = bx
	dX = E
	dY = I
	dZ = k
	d0 = J
	d1 = K
	d2 = L
	d3 = N
	d4 = O
	d5 = u
	d6 = P
	d7 = Q
	d8 = R
	eg = S
	goto C
Y:
	fr = jb
	eJ = jc + 1
	fs = jd
	ft = je
	goto G
fu:
	*(*int32)(unsafe.Add(a, _consts[1])) = e1 + 1
	aiE = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+1)))
	if aiE&223 != 82 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = e1 + 2
	aiF = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+2)))
	if aiF&223 != 79 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = e1 + 3
	aiG = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+3)))
	if aiG&223 != 77 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	Is = e1 + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Is
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+4)))
	if uint32(ja) <= 94 {
		goto qo
	}
	if 96 < uint32(ja) {
		goto qp
	}
	if ja == 95 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	jb = e0
	jc = e1 + 4
	jd = e2
	je = e3
	goto Y
ao:
	b1 = G
	b2 = t
	ct = ks
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
fv:
	xd = Io
	re = Il
fw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if xd == 0 {
		goto qq
	}
	aiD = *(*int32)(unsafe.Add(a, _consts[4]))
	kr = re + 1
qr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kr
	Ir = kr + 1
	if uint32(aiD+32) <= uint32(Ir) {
		cS = kq
		goto u
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(kr))))
	if 42 < uint32(rg) {
		goto qs
	}
	if rg == 42 {
		kr = Ir
		goto qr
	}
	if rg == 0 {
		V = q0
		r = q1
		W = q2
		v = q3
		X = q4
		n = kq
		Y = q5
		Z = q6
		aa = q7
		ab = q8
		ac = q9
		o = ra
		ad = rb
		ae = rc
		af = rd
		ag = vp
		goto e
	}
qt:
	xd = 0
	re = kr
	goto fw
p:
	q0 = bA
	q1 = bB
	Il = bC
	q2 = bD
	Im = bE
	q3 = bF
	In = bG
	q4 = bH
	kq = bI
	q5 = bJ
	q6 = bK
	q7 = bL
	q8 = bM
	q9 = bN
	ra = bO
	rb = bP
	rc = bQ
	rd = bR
	vp = bS
	Io = 0
	goto fv
qu:
	switch iZ - 10 {
	case 0, 3:
		dR = G
		dS = t
		dT = c3
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	default:
		b1 = G
		b2 = t
		ct = c3
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
qv:
	if gU&223 == 70 {
		hM = G
		e0 = t
		e1 = c4
		hN = H
		hO = 91
		hP = I
		e2 = k
		hQ = J
		hR = K
		hS = L
		hT = N
		hU = O
		e3 = u
		hV = P
		hW = Q
		hX = R
		iJ = S
		goto fu
	}
	fr = t
	eJ = c4
	fs = k
	ft = u
	goto G
fx:
	G = H3
	t = H4
	qO = 2
	iY = H5
	H = H6
	aB = H7
	eY = H8
	E = H9
	I = Ia
	k = Ib
	J = Ic
	K = Id
	L = Ie
	N = If
	O = Ig
	u = Ih
	P = Ii
	Q = Ij
	R = Ik
	S = aej
	goto bU
qg:
	cm = aB + 32
	w8 = iY
	km = eY
qw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mG = w8 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mG
	if uint32(cm) <= uint32(w8+2) {
		h = E
		i = k
		goto b
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(mG))))
	if uint32(mH) <= 12 {
		goto qx
	}
	if mH == 13 {
		goto fy
	}
	if mH == 91 {
		V = G
		r = t
		W = H
		v = km
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = mG
	b3 = H
	cn = aB
	b4 = km
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qf:
	w6 = *(*int32)(unsafe.Add(a, _consts[4]))
	mF = iY + 6
qy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	HG = mF - 5
	*(*int32)(unsafe.Add(a, _consts[1])) = HG
	if uint32(w6+32) <= uint32(mF) {
		cS = k
		goto u
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(HG))))
	if uint32(gK) <= 34 {
		goto qz
	}
	w7 = mF - 5
	if uint32(gK) <= 69 {
		goto qA
	}
	if gK&223 != 70 {
		V = G
		r = t
		W = H
		v = eY
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	hM = G
	e0 = t
	e1 = w7
	hN = H
	hO = eY
	hP = I
	e2 = k
	hQ = J
	hR = K
	hS = L
	hT = N
	hU = O
	e3 = u
	hV = P
	hW = Q
	hX = R
	iJ = S
	goto fu
bW:
	mF = mF + 1
	goto qy
qz:
	if uint32(gK) <= 12 {
		goto qB
	}
	if gK == 13 {
		goto bW
	}
	if gK != 32 {
		V = G
		r = t
		W = H
		v = eY
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	goto bW
qB:
	if 1 < uint32((gK-9)&255) {
		V = G
		r = t
		W = H
		v = eY
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	goto bW
qA:
	if gK == 47 {
		H3 = G
		H4 = t
		H5 = w7
		H6 = H
		H7 = w6
		H8 = eY
		H9 = E
		Ia = I
		Ib = k
		Ic = J
		Id = K
		Ie = L
		If = N
		Ig = O
		Ih = u
		Ii = P
		Ij = Q
		Ik = R
		aej = S
		goto fx
	}
	if gK != 35 {
		V = G
		r = t
		W = H
		v = eY
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	qO = 1
	iY = w7
	aB = w6
	goto bU
qh:
	bA = G
	bB = t
	bC = qP
	bD = H
	bE = aB
	bF = eY
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
qC:
	if gU != 47 {
		fr = t
		eJ = c4
		fs = k
		ft = u
		goto G
	}
	aiB = *(*int32)(unsafe.Add(a, _consts[4]))
	H3 = G
	H4 = t
	H5 = c4
	H6 = H
	H7 = aiB
	H8 = H2
	H9 = E
	Ia = I
	Ib = k
	Ic = J
	Id = K
	Ie = L
	If = N
	Ig = O
	Ih = u
	Ii = P
	Ij = Q
	Ik = R
	aej = S
	goto fx
fy:
	dK = mG
	bx = km
ap:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fw = dK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fw
	c3 = dK + 2
	if uint32(cm) <= uint32(c3) {
		h = E
		i = k
		goto b
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	if uint32(et) <= 32 {
		goto qD
	}
	if uint32(et) <= 47 {
		goto qE
	}
	if uint32(et) <= 70 {
		goto qF
	}
	if et != 102 {
		ks = fw
		goto ao
	}
qG:
	*(*int32)(unsafe.Add(a, _consts[1])) = c3
	hI = dK + 3
	if uint32(cm) <= uint32(hI) {
		h = E
		i = k
		goto b
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if 13 < uint32(iZ) {
		goto qH
	}
	if 9 < uint32(iZ) {
		goto qu
	}
	if iZ == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = c3
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qx:
	if mH == 10 {
		goto fy
	}
	if mH == 0 {
		V = G
		r = t
		W = H
		v = km
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = mG
	b3 = H
	cn = aB
	b4 = km
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qH:
	if uint32(iZ) <= 82 {
		goto qI
	}
	if iZ != 114 {
		b1 = G
		b2 = t
		ct = c3
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
qJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = hI
	hK = dK + 4
	if uint32(cm) <= uint32(hK) {
		h = E
		i = k
		goto b
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	if uint32(i8) <= 13 {
		goto qK
	}
	if uint32(i8) <= 79 {
		goto qL
	}
	if i8 != 111 {
		ks = hI
		goto ao
	}
qM:
	*(*int32)(unsafe.Add(a, _consts[1])) = hK
	hL = dK + 5
	if uint32(cm) <= uint32(hL) {
		h = E
		i = k
		goto b
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	if uint32(i9) <= 13 {
		goto qN
	}
	if uint32(i9) <= 77 {
		goto qO
	}
	if i9 != 109 {
		b1 = G
		b2 = t
		ct = hK
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
qP:
	*(*int32)(unsafe.Add(a, _consts[1])) = hL
	c4 = dK + 6
	if uint32(cm) <= uint32(c4) {
		h = E
		i = k
		goto b
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(hL))))
	if uint32(fy) <= 57 {
		goto qQ
	}
	if uint32(fy) <= 95 {
		goto qR
	}
	HZ = fy - 96
	if uint32(HZ) <= 31 {
		goto qS
	}
qT:
	b1 = G
	b2 = t
	ct = hL
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qD:
	if uint32(et) <= 10 {
		goto qU
	}
	if et == 32 {
		dK = fw
		goto ap
	}
	if et == 13 {
		dR = G
		dS = t
		dT = fw
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	b1 = G
	b2 = t
	ct = fw
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qU:
	if et == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if uint32(et) < 9 {
		ks = fw
		goto ao
	}
	if et == 10 {
		dR = G
		dS = t
		dT = fw
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	dK = fw
	goto ap
qV:
	if mI != 42 {
		goto qn
	}
	bs = c3
	bw = bx
o:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mJ = bs + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mJ
	if uint32(cm) <= uint32(bs+2) {
		h = E
		i = k
		goto b
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(mJ))))
	if uint32(mK) <= 12 {
		goto qW
	}
	if mK == 13 {
		goto fz
	}
	if mK != 42 {
		bs = mJ
		goto o
	}
	HI = 1
qX:
	w9 = HI
	qR = mJ
	gL = bw
fA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if w9 == 0 {
		goto qY
	}
	fx = qR + 1
qZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fx
	if uint32(cm) <= uint32(fx+1) {
		h = E
		i = k
		goto b
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(fx))))
	if uint32(i0) <= 13 {
		goto q0
	}
	if 42 < uint32(i0) {
		goto q1
	}
	if i0 == 42 {
		fx = fx + 1
		goto qZ
	}
	bs = fx
	bw = gL
	goto o
q2:
	*(*int32)(unsafe.Add(a, _consts[1])) = c3
	if uint32(cm) <= uint32(dK+3) {
		h = E
		i = k
		goto b
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if uint32(qQ) <= 10 {
		goto q3
	}
	if qQ != 13 {
		b1 = G
		b2 = t
		ct = c3
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	dK = c3
	goto ap
qE:
	if et == 35 {
		goto q2
	}
	if et != 47 {
		ks = fw
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = c3
	if uint32(cm) <= uint32(dK+3) {
		h = E
		i = k
		goto b
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if 12 < uint32(mI) {
		goto qV
	}
	if mI == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if mI == 10 {
		dR = G
		dS = t
		dT = c3
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	b1 = G
	b2 = t
	ct = c3
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qF:
	if et != 70 {
		ks = fw
		goto ao
	}
	goto qG
q3:
	if qQ == 10 {
		dK = c3
		goto ap
	}
	if qQ == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = c3
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
q4:
	dK = fx
	bx = gL
	goto ap
fz:
	HI = 0
	goto qX
qW:
	if mK == 10 {
		goto fz
	}
	if mK == 0 {
		V = G
		r = t
		W = H
		v = bw
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = mJ
	goto o
q1:
	if i0 != 47 {
		bs = fx
		bw = gL
		goto o
	}
	goto q4
q5:
	bA = G
	bB = t
	bC = bu
	bD = H
	bE = aB
	bF = xb
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
fB:
	cU = HJ
	bX = gL
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dL = cU + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = dL
	if uint32(cm) <= uint32(cU+2) {
		h = E
		i = k
		goto b
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if uint32(eu) <= 35 {
		goto q6
	}
	if uint32(eu) <= 47 {
		goto q7
	}
	if 70 < uint32(eu) {
		goto q8
	}
	if eu != 70 {
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	gl = dL
	di = bX
bX:
	mO = gl + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mO
	kn = gl + 2
	aiz = *(*int32)(unsafe.Add(a, _consts[4]))
	ko = aiz + 32
	if uint32(ko) <= uint32(kn) {
		h = E
		i = k
		goto b
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(mO))))
	if uint32(qS) <= 81 {
		goto q9
	}
	if qS&223 != 82 {
		bA = G
		bB = t
		bC = mO
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kn
	kp = gl + 3
	if uint32(ko) <= uint32(kp) {
		h = E
		i = k
		goto b
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(kn))))
	if uint32(qT) <= 78 {
		goto ra
	}
	if qT&223 != 79 {
		goto rb
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kp
	hJ = gl + 4
	if uint32(ko) <= uint32(hJ) {
		h = E
		i = k
		goto b
	}
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(kp))))
	if uint32(qU) <= 76 {
		goto rc
	}
	if qU&223 != 77 {
		bA = G
		bB = t
		bC = kp
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = hJ
	ej = gl + 5
	if uint32(ko) <= uint32(ej) {
		h = E
		i = k
		goto b
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if uint32(gT) <= 64 {
		goto rd
	}
	if uint32(gT) <= 95 {
		goto re
	}
	HT = gT - 96
	if uint32(HT) <= 31 {
		goto rf
	}
rg:
	bA = G
	bB = t
	bC = hJ
	bD = H
	bE = aB
	bF = di
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
qY:
	HJ = qR
	goto fB
q0:
	if uint32(i0) <= 9 {
		goto rh
	}
	switch i0 - 10 {
	case 0, 3:
		HJ = fx
		goto fB
	default:
		bs = fx
		bw = gL
		goto o
	}
rh:
	if i0 == 0 {
		V = G
		r = t
		W = H
		v = gL
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = fx
	bw = gL
	goto o
ri:
	w9 = 0
	qR = bu
	gL = xb
	goto fA
rj:
	q0 = G
	q1 = t
	Il = i6
	q2 = H
	Im = aB
	q3 = i7
	In = E
	q4 = I
	kq = k
	q5 = J
	q6 = K
	q7 = L
	q8 = N
	q9 = O
	ra = u
	rb = P
	rc = Q
	rd = R
	vp = S
	Io = 1
	goto fv
Z:
	goto rj
fC:
	mP = qW + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = mP
	i5 = qW + 2
	if uint32(cm) <= uint32(i5) {
		h = E
		i = k
		goto b
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(mP))))
	if uint32(qX) <= 42 {
		goto rk
	}
	if qX != 47 {
		bA = G
		bB = t
		bC = mP
		bD = H
		bE = aB
		bF = gm
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	bs = mP
	bw = gm
	goto o
q8:
	if eu != 102 {
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	gl = dL
	di = bX
	goto bX
rl:
	xa = dL
	aS = bX
rm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gM = xa + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = gM
	if uint32(cm) <= uint32(xa+2) {
		h = E
		i = k
		goto b
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if uint32(i1) <= 13 {
		goto rn
	}
	if uint32(i1) <= 42 {
		goto ro
	}
	if i1 == 91 {
		bA = G
		bB = t
		bC = gM
		bD = H
		bE = aB
		bF = aS
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	bs = gM
	bw = aS
	goto o
q6:
	if uint32(eu) <= 12 {
		goto rp
	}
	if uint32(eu) <= 31 {
		goto rq
	}
	switch eu - 32 {
	case 0:
		cU = dL
		goto w
	default:
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	case 3:
		goto rl
	}
rp:
	if eu == 0 {
		V = G
		r = t
		W = H
		v = bX
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if 2 <= uint32((eu-9)&255) {
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	cU = dL
	goto w
rq:
	if eu != 13 {
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	cU = dL
	goto w
q7:
	if eu == 47 {
		qW = dL
		gm = bX
		goto fC
	}
	if eu != 42 {
		bA = G
		bB = t
		bC = dL
		bD = H
		bE = aB
		bF = bX
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = dL
	i7 = bX
	goto Z
fD:
	bs = HS
	bw = aS
	goto o
rr:
	HR = 91
	if i4 == 47 {
		dK = bu
		bx = HR
		goto ap
	}
	bs = bu
	bw = HR
	goto o
Q:
	if gS != 42 {
		bs = gQ
		bw = gk
		goto o
	}
	w9 = 1
	qR = gR
	gL = gk
	goto fA
rs:
	if 42 < uint32(i4) {
		goto rr
	}
	gQ = bu
	gR = bu
	gS = i4
	gk = 91
	goto Q
rt:
	HQ = 91
	switch i4 - 10 {
	case 0, 3:
		cU = bu
		bX = HQ
		goto w
	default:
		bs = bu
		bw = HQ
		goto o
	}
ru:
	if uint32(ev) <= 47 {
		goto rv
	}
	if uint32(ev) <= 70 {
		goto rw
	}
	HP = 91
	if ev != 102 {
		bA = G
		bB = t
		bC = bu
		bD = H
		bE = aB
		bF = HP
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	gl = bu
	di = HP
	goto bX
rx:
	dz = gM
aN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ei = dz + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ei
	cR = dz + 2
	if uint32(cm) <= uint32(cR) {
		h = E
		i = k
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if uint32(dM) <= 34 {
		goto ry
	}
	if uint32(dM) <= 47 {
		goto rz
	}
	if uint32(dM) <= 70 {
		goto rA
	}
	if dM != 102 {
		bs = ei
		bw = aS
		goto o
	}
rB:
	*(*int32)(unsafe.Add(a, _consts[1])) = cR
	gh = dz + 3
	if uint32(cm) <= uint32(gh) {
		h = E
		i = k
		goto b
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if 41 < uint32(gN) {
		goto rC
	}
	if 10 < uint32(gN) {
		goto rD
	}
	if gN == 10 {
		cU = cR
		bX = aS
		goto w
	}
	if gN == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = cR
	bw = aS
	goto o
rn:
	if uint32(i1) <= 9 {
		goto rE
	}
	switch i1 - 10 {
	case 0, 3:
		goto rx
	default:
		bs = gM
		bw = aS
		goto o
	}
rE:
	if i1 == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = gM
	bw = aS
	goto o
ro:
	gQ = gM
	gR = gM
	gS = i1
	gk = aS
	goto Q
rF:
	*(*int32)(unsafe.Add(a, _consts[1])) = gh
	gj = dz + 4
	if uint32(cm) <= uint32(gj) {
		h = E
		i = k
		goto b
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if uint32(gO) <= 41 {
		goto rG
	}
	if uint32(gO) <= 79 {
		goto rH
	}
	if gO != 111 {
		bs = gh
		bw = aS
		goto o
	}
rI:
	*(*int32)(unsafe.Add(a, _consts[1])) = gj
	i3 = dz + 5
	if uint32(cm) <= uint32(i3) {
		h = E
		i = k
		goto b
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	if uint32(gP) <= 41 {
		goto rJ
	}
	if uint32(gP) <= 77 {
		goto rK
	}
	if gP != 109 {
		HS = gj
		goto fD
	}
rL:
	*(*int32)(unsafe.Add(a, _consts[1])) = i3
	bu = dz + 6
	if uint32(cm) <= uint32(bu) {
		h = E
		i = k
		goto b
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	if uint32(eZ) <= 47 {
		goto rM
	}
	if uint32(eZ) <= 94 {
		goto rN
	}
	if uint32(eZ) <= 96 {
		goto rO
	}
	if base.I32_extend8_s(eZ) <= 122 {
		bs = i3
		bw = aS
		goto o
	}
ba:
	*(*int32)(unsafe.Add(a, _consts[15])) = bu
	*(*int32)(unsafe.Add(a, _consts[1])) = bu
	if uint32(cm) <= uint32(dz+7) {
		h = E
		i = k
		goto b
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32(mN) <= 12 {
		goto rP
	}
	HL = 91
	if mN == 13 {
		cU = bu
		bX = HL
		goto w
	}
	gQ = bu
	gR = bu
	gS = mN
	gk = HL
	goto Q
ry:
	if uint32(dM) <= 10 {
		goto rQ
	}
	if uint32(dM) <= 13 {
		goto rR
	}
	if dM != 32 {
		bs = ei
		bw = aS
		goto o
	}
	dz = ei
	goto aN
rQ:
	if dM == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if uint32(dM) < 9 {
		bs = ei
		bw = aS
		goto o
	}
	if dM == 10 {
		cU = ei
		bX = aS
		goto w
	}
	dz = ei
	goto aN
rR:
	if dM != 13 {
		bs = ei
		bw = aS
		goto o
	}
	cU = ei
	bX = aS
	goto w
fE:
	goto rF
rS:
	*(*int32)(unsafe.Add(a, _consts[1])) = gi
	if uint32(cm) <= uint32(dz+4) {
		h = E
		i = k
		goto b
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	if uint32(i2) <= 13 {
		goto rT
	}
	if uint32(i2) <= 42 {
		goto rU
	}
	if i2 != 47 {
		bs = gi
		bw = aS
		goto o
	}
	dz = gi
	goto aN
rC:
	if uint32(gN) <= 82 {
		goto rV
	}
	if gN == 114 {
		goto fE
	}
	HS = cR
	goto fD
rD:
	if gN != 13 {
		bs = cR
		bw = aS
		goto o
	}
	cU = cR
	bX = aS
	goto w
rW:
	*(*int32)(unsafe.Add(a, _consts[1])) = cR
	gi = dz + 3
	if uint32(cm) <= uint32(gi) {
		h = E
		i = k
		goto b
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if uint32(mM) <= 12 {
		goto rX
	}
	if mM == 42 {
		goto rS
	}
	if mM != 13 {
		bs = cR
		bw = aS
		goto o
	}
	cU = cR
	bX = aS
	goto w
rY:
	if mL == 13 {
		dz = cR
		goto aN
	}
	gQ = cR
	gR = cR
	gS = mL
	gk = aS
	goto Q
rz:
	if uint32(dM) <= 41 {
		goto rZ
	}
	if dM == 47 {
		goto rW
	}
	gQ = ei
	gR = ei
	gS = dM
	gk = aS
	goto Q
rZ:
	if dM != 35 {
		bs = ei
		bw = aS
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = cR
	if uint32(cm) <= uint32(dz+3) {
		h = E
		i = k
		goto b
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if 12 < uint32(mL) {
		goto rY
	}
	if mL == 10 {
		dz = cR
		goto aN
	}
	if mL == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = cR
	bw = aS
	goto o
rA:
	if dM != 70 {
		bs = ei
		bw = aS
		goto o
	}
	goto rB
rX:
	if mM == 10 {
		cU = cR
		bX = aS
		goto w
	}
	if mM == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = cR
	bw = aS
	goto o
rV:
	if gN == 82 {
		goto fE
	}
	gQ = cR
	gR = cR
	gS = gN
	gk = aS
	goto Q
rT:
	if uint32(i2) <= 9 {
		goto r0
	}
	switch i2 - 10 {
	case 0, 3:
		cU = gi
		bX = aS
		goto w
	default:
		bs = gi
		bw = aS
		goto o
	}
r0:
	if i2 == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = gi
	bw = aS
	goto o
rU:
	gQ = gi
	gR = gi
	gS = i2
	gk = aS
	goto Q
rG:
	if uint32(gO) <= 10 {
		goto r1
	}
	if gO != 13 {
		bs = gh
		bw = aS
		goto o
	}
	cU = gh
	bX = aS
	goto w
r1:
	if gO == 10 {
		cU = gh
		bX = aS
		goto w
	}
	if gO == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = gh
	bw = aS
	goto o
rH:
	if gO == 79 {
		goto rI
	}
	gQ = gh
	gR = gh
	gS = gO
	gk = aS
	goto Q
rJ:
	if uint32(gP) <= 10 {
		goto r2
	}
	if gP != 13 {
		bs = gj
		bw = aS
		goto o
	}
	cU = gj
	bX = aS
	goto w
r2:
	if gP == 10 {
		cU = gj
		bX = aS
		goto w
	}
	if gP == 0 {
		V = G
		r = t
		W = H
		v = aS
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bs = gj
	bw = aS
	goto o
rK:
	if gP == 77 {
		goto rL
	}
	gQ = gj
	gR = gj
	gS = gP
	gk = aS
	goto Q
fF:
	*(*int32)(unsafe.Add(a, _consts[15])) = bu
	*(*int32)(unsafe.Add(a, _consts[1])) = bu
	if uint32(cm) <= uint32(dz+7) {
		h = E
		i = k
		goto b
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if uint32(ev) <= 35 {
		goto r3
	}
	goto ru
rM:
	if uint32(eZ) <= 12 {
		goto r4
	}
	if eZ == 13 {
		goto fF
	}
	if eZ != 42 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = bu
	*(*int32)(unsafe.Add(a, _consts[1])) = bu
	if uint32(cm) <= uint32(dz+7) {
		h = E
		i = k
		goto b
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if 13 < uint32(i4) {
		goto rs
	}
	if 9 < uint32(i4) {
		goto rt
	}
	if i4 != 0 {
		bs = bu
		bw = 91
		goto o
	}
	fr = t
	eJ = bu
	fs = k
	ft = u
	goto G
r4:
	if eZ == 10 {
		goto fF
	}
	if eZ == 0 {
		jb = t
		jc = i3
		jd = k
		je = u
		goto Y
	}
	goto ba
rN:
	if base.B2i32(uint32(eZ) < 58)|base.B2i32(uint32((eZ-65)&255) < 26) != 0 {
		bs = i3
		bw = aS
		goto o
	}
	goto ba
rO:
	if eZ == 95 {
		bs = i3
		bw = aS
		goto o
	}
	goto ba
rP:
	HK = 91
	if mN == 10 {
		cU = bu
		bX = HK
		goto w
	}
	if mN != 0 {
		bs = bu
		bw = HK
		goto o
	}
	fr = t
	eJ = bu
	fs = k
	ft = u
	goto G
r3:
	if uint32(ev) <= 12 {
		goto r5
	}
	if uint32(ev) <= 31 {
		goto r6
	}
	xb = 91
	switch ev - 32 {
	case 0:
		goto ri
	default:
		goto q5
	case 3:
		xa = bu
		aS = xb
		goto rm
	}
r5:
	if ev == 0 {
		fr = t
		eJ = bu
		fs = k
		ft = u
		goto G
	}
	HM = 91
	if 2 <= uint32((ev-9)&255) {
		bA = G
		bB = t
		bC = bu
		bD = H
		bE = aB
		bF = HM
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	cU = bu
	bX = HM
	goto w
r6:
	HN = 91
	if ev != 13 {
		bA = G
		bB = t
		bC = bu
		bD = H
		bE = aB
		bF = HN
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	cU = bu
	bX = HN
	goto w
rv:
	xc = 91
	if ev == 47 {
		qW = bu
		gm = xc
		goto fC
	}
	if ev != 42 {
		bA = G
		bB = t
		bC = bu
		bD = H
		bE = aB
		bF = xc
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = bu
	i7 = xc
	goto Z
rw:
	HO = 91
	if ev != 70 {
		bA = G
		bB = t
		bC = bu
		bD = H
		bE = aB
		bF = HO
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	gl = bu
	di = HO
	goto bX
q9:
	if qS == 0 {
		V = G
		r = t
		W = H
		v = di
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if qS != 42 {
		bA = G
		bB = t
		bC = mO
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = mO
	i7 = di
	goto Z
ra:
	if qT == 0 {
		V = G
		r = t
		W = H
		v = di
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if qT != 42 {
		bA = G
		bB = t
		bC = kn
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = kn
	i7 = di
	goto Z
rb:
	bA = G
	bB = t
	bC = kn
	bD = H
	bE = aB
	bF = di
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
rc:
	if qU == 0 {
		V = G
		r = t
		W = H
		v = di
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if qU != 42 {
		bA = G
		bB = t
		bC = kp
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = kp
	i7 = di
	goto Z
r7:
	HY = 91
	if qV == 47 {
		dR = G
		dS = t
		dT = ej
		dU = H
		dV = aB
		dW = HY
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	bA = G
	bB = t
	bC = ej
	bD = H
	bE = aB
	bF = HY
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
r8:
	if qV != 0 {
		bA = G
		bB = t
		bC = ej
		bD = H
		bE = aB
		bF = HW
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	fr = t
	eJ = ej
	fs = k
	ft = u
	goto G
fG:
	i6 = ej
	i7 = HX
	goto Z
r9:
	*(*int32)(unsafe.Add(a, _consts[15])) = ej
	*(*int32)(unsafe.Add(a, _consts[1])) = ej
	if uint32(ko) <= uint32(gl+6) {
		h = E
		i = k
		goto b
	}
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if 42 < uint32(qV) {
		goto r7
	}
	HW = 91
	if qV != 42 {
		goto r8
	}
	HX = HW
	goto fG
bb:
	*(*int32)(unsafe.Add(a, _consts[15])) = ej
	*(*int32)(unsafe.Add(a, _consts[1])) = ej
	if uint32(ko) <= uint32(gl+6) {
		h = E
		i = k
		goto b
	}
	HU = 91
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	if HV == 42 {
		HX = HU
		goto fG
	}
	if HV != 0 {
		bA = G
		bB = t
		bC = ej
		bD = H
		bE = aB
		bF = HU
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	fr = t
	eJ = ej
	fs = k
	ft = u
	goto G
sa:
	if uint32((gT-48)&255) < 10 {
		bA = G
		bB = t
		bC = hJ
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	goto bb
rd:
	if 42 < uint32(gT) {
		goto sa
	}
	if gT == 42 {
		goto r9
	}
	if gT == 0 {
		jb = t
		jc = hJ
		jd = k
		je = u
		goto Y
	}
	goto bb
rf:
	if int32(1)<<(uint(HT)%32)&-134217727 == 0 {
		bA = G
		bB = t
		bC = hJ
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	goto bb
re:
	if uint32(gT) < 91 {
		goto rg
	}
	if gT == 95 {
		bA = G
		bB = t
		bC = hJ
		bD = H
		bE = aB
		bF = di
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	goto bb
sb:
	*(*int32)(unsafe.Add(a, _consts[1])) = i5
	if uint32(cm) <= uint32(qW+3) {
		h = E
		i = k
		goto b
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	if uint32(qY) <= 42 {
		goto sc
	}
	if qY != 47 {
		bA = G
		bB = t
		bC = i5
		bD = H
		bE = aB
		bF = gm
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	cU = i5
	bX = gm
	goto w
rk:
	if qX == 42 {
		goto sb
	}
	if qX == 0 {
		V = G
		r = t
		W = H
		v = gm
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	bA = G
	bB = t
	bC = mP
	bD = H
	bE = aB
	bF = gm
	bG = E
	bH = I
	bI = k
	bJ = J
	bK = K
	bL = L
	bM = N
	bN = O
	bO = u
	bP = P
	bQ = Q
	bR = R
	bS = S
	goto p
sc:
	if qY == 0 {
		V = G
		r = t
		W = H
		v = gm
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	if qY != 42 {
		bA = G
		bB = t
		bC = i5
		bD = H
		bE = aB
		bF = gm
		bG = E
		bH = I
		bI = k
		bJ = J
		bK = K
		bL = L
		bM = N
		bN = O
		bO = u
		bP = P
		bQ = Q
		bR = R
		bS = S
		goto p
	}
	i6 = i5
	i7 = gm
	goto Z
qI:
	if iZ != 82 {
		b1 = G
		b2 = t
		ct = c3
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	goto qJ
qK:
	if uint32(i8) <= 9 {
		goto sd
	}
	switch i8 - 10 {
	case 0, 3:
		dR = G
		dS = t
		dT = hI
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	default:
		b1 = G
		b2 = t
		ct = hI
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
sd:
	if i8 == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = hI
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qL:
	if i8 != 79 {
		ks = hI
		goto ao
	}
	goto qM
qN:
	if uint32(i9) <= 9 {
		goto se
	}
	switch i9 - 10 {
	case 0, 3:
		dR = G
		dS = t
		dT = hK
		dU = H
		dV = aB
		dW = bx
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	default:
		b1 = G
		b2 = t
		ct = hK
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
se:
	if i9 == 0 {
		V = G
		r = t
		W = H
		v = bx
		X = I
		n = k
		Y = J
		Z = K
		aa = L
		ab = N
		ac = O
		o = u
		ad = P
		ae = Q
		af = R
		ag = S
		goto e
	}
	b1 = G
	b2 = t
	ct = hK
	b3 = H
	cn = aB
	b4 = bx
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qO:
	if i9 != 77 {
		b1 = G
		b2 = t
		ct = hK
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	goto qP
fH:
	*(*int32)(unsafe.Add(a, _consts[15])) = c4
	*(*int32)(unsafe.Add(a, _consts[1])) = c4
	if uint32(cm) <= uint32(dK+11) {
		h = E
		i = k
		goto b
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if uint32(gU) <= 34 {
		goto sf
	}
	if 69 < uint32(gU) {
		goto qv
	}
	H2 = 91
	if gU == 35 {
		w8 = c4
		km = H2
		goto qw
	}
	goto qC
aO:
	*(*int32)(unsafe.Add(a, _consts[15])) = c4
	*(*int32)(unsafe.Add(a, _consts[1])) = c4
	aiA = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(aiA+32) <= uint32(dK+7) {
		h = E
		i = k
		goto b
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if uint32(qZ) <= 10 {
		goto sg
	}
	H1 = 91
	if qZ == 13 {
		dR = G
		dS = t
		dT = c4
		dU = H
		dV = aB
		dW = H1
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	b1 = G
	b2 = t
	ct = c4
	b3 = H
	cn = aB
	b4 = H1
	co = E
	b5 = I
	bZ = k
	b6 = J
	b7 = K
	b8 = L
	b9 = N
	ca = O
	cb = u
	cc = P
	cd = Q
	ce = R
	cl = S
	goto s
qQ:
	if uint32(fy) <= 10 {
		goto sh
	}
	if fy == 13 {
		goto fH
	}
	if 48 <= uint32(fy) {
		b1 = G
		b2 = t
		ct = hL
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	goto aO
sh:
	if fy == 10 {
		goto fH
	}
	if fy != 0 {
		goto aO
	}
	jb = t
	jc = hL
	jd = k
	je = u
	goto Y
qS:
	if int32(1)<<(uint(HZ)%32)&-134217727 == 0 {
		b1 = G
		b2 = t
		ct = hL
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	goto aO
qR:
	if uint32(fy) < 65 {
		goto aO
	}
	if uint32(fy) < 91 {
		goto qT
	}
	if fy == 95 {
		b1 = G
		b2 = t
		ct = hL
		b3 = H
		cn = aB
		b4 = bx
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	goto aO
sg:
	H0 = 91
	if qZ == 10 {
		dR = G
		dS = t
		dT = c4
		dU = H
		dV = aB
		dW = H0
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	if qZ != 0 {
		b1 = G
		b2 = t
		ct = c4
		b3 = H
		cn = aB
		b4 = H0
		co = E
		b5 = I
		bZ = k
		b6 = J
		b7 = K
		b8 = L
		b9 = N
		ca = O
		cb = u
		cc = P
		cd = Q
		ce = R
		cl = S
		goto s
	}
	fr = t
	eJ = c4
	fs = k
	ft = u
	goto G
sf:
	if uint32(gU) <= 12 {
		goto si
	}
	if base.B2i32(gU == 13)|base.B2i32(gU == 32) != 0 {
		dR = G
		dS = t
		dT = c4
		dU = H
		dV = aB
		dW = 91
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	fr = t
	eJ = c4
	fs = k
	ft = u
	goto G
si:
	if uint32((gU-9)&255) < 2 {
		dR = G
		dS = t
		dT = c4
		dU = H
		dV = aB
		dW = 91
		dX = E
		dY = I
		dZ = k
		d0 = J
		d1 = K
		d2 = L
		d3 = N
		d4 = O
		d5 = u
		d6 = P
		d7 = Q
		d8 = R
		eg = S
		goto C
	}
	fr = t
	eJ = c4
	fs = k
	ft = u
	goto G
qq:
	aiC = *(*int32)(unsafe.Add(a, _consts[4]))
	rf = re + 1
sj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = rf
	xe = rf + 1
	if uint32(aiC+32) <= uint32(xe) {
		cS = kq
		goto u
	}
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(rf))))
	if Ip == 0 {
		V = q0
		r = q1
		W = q2
		v = q3
		X = q4
		n = kq
		Y = q5
		Z = q6
		aa = q7
		ab = q8
		ac = q9
		o = ra
		ad = rb
		ae = rc
		af = rd
		ag = vp
		goto e
	}
	if Ip != 42 {
		rf = xe
		goto sj
	}
	Iq = 1
	xd = Iq
	re = xe - Iq
	goto fw
qs:
	if rg == 47 {
		dR = q0
		dS = q1
		dT = kr
		dU = q2
		dV = Im
		dW = q3
		dX = In
		dY = q4
		dZ = kq
		d0 = q5
		d1 = q6
		d2 = q7
		d3 = q8
		d4 = q9
		d5 = ra
		d6 = rb
		d7 = rc
		d8 = rd
		eg = vp
		goto C
	}
	goto qt
qp:
	if base.I32_extend8_s(ja) <= 122 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	jb = e0
	jc = e1 + 4
	jd = e2
	je = e3
	goto Y
sk:
	if uint32((ja-65)&255) < 26 {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	jb = e0
	jc = e1 + 4
	jd = e2
	je = e3
	goto Y
qo:
	if 57 < uint32(ja) {
		goto sk
	}
	if 48 <= uint32(ja) {
		V = hM
		r = e0
		W = hN
		v = hO
		X = hP
		n = e2
		Y = hQ
		Z = hR
		aa = hS
		ab = hT
		ac = hU
		o = e3
		ad = hV
		ae = hW
		af = hX
		ag = iJ
		goto e
	}
	jb = e0
	jc = Is
	jd = e2
	je = e3
	goto Y
qj:
	if rh == 0 {
		V = b1
		r = b2
		W = b3
		v = b4
		X = b5
		n = bZ
		Y = b6
		Z = b7
		aa = b8
		ab = b9
		ac = ca
		o = cb
		ad = cc
		ae = cd
		af = ce
		ag = cl
		goto e
	}
	if rh == 10 {
		dR = b1
		dS = b2
		dT = jf
		dU = b3
		dV = cn
		dW = b4
		dX = co
		dY = b5
		dZ = bZ
		d0 = b6
		d1 = b7
		d2 = b8
		d3 = b9
		d4 = ca
		d5 = cb
		d6 = cc
		d7 = cd
		d8 = ce
		eg = cl
		goto C
	}
	goto qk
sl:
	aw = mV
	av = rn
	ax = 90
	goto i
lA:
	aw = mT
	av = rl
	ax = 73
	goto i
sm:
	if uint32(hY) <= 96 {
		goto sn
	}
	if base.I32_extend8_s(hY) < 123 {
		dm = gn
		dn = kt
		goto y
	}
	pg = g
	ph = gn
	pi = d
	pj = f
	goto ax
so:
	if uint32(hY) < 91 {
		at = gn
		au = kt
		goto h
	}
	if hY != 92 {
		pg = g
		ph = gn
		pi = d
		pj = f
		goto ax
	}
	aw = gn
	av = kt
	ax = 66
	goto i
fI:
	I3 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = I3
	*(*int32)(unsafe.Add(a, _consts[1])) = I3
	I4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if I4&223 != 85 {
		e = I4
		goto a
	}
	I5 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = I5
	*(*int32)(unsafe.Add(a, _consts[1])) = I5
	I6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I6&223 != 82 {
		e = I6
		goto a
	}
	I7 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = I7
	*(*int32)(unsafe.Add(a, _consts[1])) = I7
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if rm&223 != 78 {
		e = rm
		goto a
	}
	mU = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = mU
	*(*int32)(unsafe.Add(a, _consts[1])) = mU
	I8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aiM = int32(*(*int8)(unsafe.Add(a, uint32(I8)+uint32(_consts[16]))))
	if aiM < 0 {
		at = mU
		au = rm
		goto h
	}
	if I8 != 92 {
		aap = g
		aaq = mU
		aar = d
		aas = f
		goto cR
	}
	aw = mU
	av = rm
	ax = 56
	goto i
fJ:
	IW = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = IW
	*(*int32)(unsafe.Add(a, _consts[1])) = IW
	IX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if IX&223 != 85 {
		e = IX
		goto a
	}
	IY = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = IY
	*(*int32)(unsafe.Add(a, _consts[1])) = IY
	IZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if IZ&223 != 73 {
		e = IZ
		goto a
	}
	I0 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = I0
	*(*int32)(unsafe.Add(a, _consts[1])) = I0
	I1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if I1&223 != 82 {
		e = I1
		goto a
	}
	I2 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = I2
	*(*int32)(unsafe.Add(a, _consts[1])) = I2
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if kt&223 != 69 {
		e = kt
		goto a
	}
	gn = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = gn
	*(*int32)(unsafe.Add(a, _consts[1])) = gn
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if 92 < uint32(hY) {
		goto sm
	}
	if 64 < uint32(hY) {
		goto so
	}
	if uint32((hY-48)&255) < 10 {
		dm = gn
		dn = kt
		goto y
	}
	pg = g
	ph = gn
	pi = d
	pj = f
	goto ax
ly:
	switch fz - 113 {
	case 0:
		goto fJ
	default:
		e = fz
		goto a
	case 3:
		goto fI
	}
lx:
	if uint32(fz) <= 80 {
		goto sp
	}
	switch fz - 81 {
	case 0:
		goto fJ
	default:
		e = fz
		goto a
	case 3:
		goto fI
	}
sp:
	if fz == 65 {
		goto lz
	}
	e = fz
	goto a
sn:
	if hY != 95 {
		pg = g
		ph = gn
		pi = d
		pj = f
		goto ax
	}
	I9 = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = I9
	*(*int32)(unsafe.Add(a, _consts[1])) = I9
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Ja&223 != 79 {
		e = Ja
		goto a
	}
	Jb = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Jb
	*(*int32)(unsafe.Add(a, _consts[1])) = Jb
	Jc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Jc&223 != 78 {
		e = Jc
		goto a
	}
	Jd = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = Jd
	*(*int32)(unsafe.Add(a, _consts[1])) = Jd
	Je = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Je&223 != 67 {
		e = Je
		goto a
	}
	Jf = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = Jf
	*(*int32)(unsafe.Add(a, _consts[1])) = Jf
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if rn&223 != 69 {
		e = rn
		goto a
	}
	mV = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = mV
	*(*int32)(unsafe.Add(a, _consts[1])) = mV
	Jg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aiN = int32(*(*int8)(unsafe.Add(a, uint32(Jg)+uint32(_consts[16]))))
	if aiN < 0 {
		at = mV
		au = rn
		goto h
	}
	if Jg == 92 {
		goto sl
	}
	abd = g
	z5 = b
	abe = mV
	abf = d
	abg = f
	goto cH
lk:
	aiS = int32(*(*uint8)(unsafe.Add(a, uint32(mZ)+4)))
	if aiS&64 != 0 {
		goto fK
	}
	aiT = *(*int32)(unsafe.Add(a, uint32(mZ)))
	Jz = aiT - 1
	*(*int32)(unsafe.Add(a, uint32(mZ))) = Jz
	if Jz != 0 {
		goto fK
	}
	m.StepsLeft = c - 1
	Fn4827(m, mZ)
	a = m.M
	c = m.StepsLeft
	aiU = m.ExcPending
	if aiU != 0 {
		goto d
	}
fK:
	*(*int32)(unsafe.Add(a, _consts[12])) = 0
	goto ll
lm:
	JA = 11202028
	m.StepsLeft = c - 1
	aiW = Fn409(m, JA)
	a = m.M
	c = m.StepsLeft
	aiX = *(*int32)(unsafe.Add(a, uint32(aiW)))
	*(*int32)(unsafe.Add(a, _consts[3])) = aiX
	m.StepsLeft = c - 1
	Fn410(m, JA)
	a = m.M
	c = m.StepsLeft
	goto ln
lo:
	JC = 412
	goto lp
lq:
	JD = JC
	goto lr
li:
	if uint32(rr) < 61 {
		b0 = b
		ci = d
		cj = xf
		ck = f
		goto r
	}
	JE = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = JE
	*(*int32)(unsafe.Add(a, _consts[1])) = b + JE
	if rr == 62 {
		goto sq
	}
	JF = 363
sr:
	ai = JF
	ak = d
	am = f
	goto f
sq:
	JF = 408
	goto sr
bv:
	gV = JM
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fA = gV + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = fA
	*(*int32)(unsafe.Add(a, _consts[1])) = fA
	m1 = gV + 2
	if uint32(a3) <= uint32(m1) {
		h = bz
		i = d
		goto b
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	if uint32(h1) <= 92 {
		goto ss
	}
	if uint32(h1) <= 96 {
		goto st
	}
	if base.I32_extend8_s(h1) < 123 {
		gV = fA
		goto aq
	}
	oT = F
	oU = g
	oV = fA
	oW = d
	oX = f
	goto aC
ld:
	if uint32(m0) < 65 {
		goto et
	}
	if uint32(m0) < 91 {
		goto bv
	}
	if m0 != 95 {
		goto et
	}
	goto bv
su:
	y = U
	z = 13
	A = p
	B = T
	C = s
	D = q
	goto c
sv:
	JP = m2 - 96
	if base.B2i32(31 < uint32(JP))|base.B2i32(int32(1)<<(uint(JP)%32)&-134217727 == 0) != 0 {
		gV = m1
		goto aq
	}
	goto su
ss:
	if uint32(h1) <= 64 {
		goto sw
	}
	if uint32(h1) < 91 {
		gV = fA
		goto aq
	}
	if h1 != 92 {
		oT = F
		oU = g
		oV = fA
		oW = d
		oX = f
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = m1
	if uint32(a3) <= uint32(gV+3) {
		h = bz
		i = d
		goto b
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(m1))))
	if 95 < uint32(m2) {
		goto sv
	}
	JO = 13
	if uint32(m2) < 65 {
		y = U
		z = JO
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	if base.B2i32(m2 == 95)|base.B2i32(uint32(m2) < 91) != 0 {
		gV = m1
		goto aq
	}
	y = U
	z = JO
	A = p
	B = T
	C = s
	D = q
	goto c
sw:
	if uint32((h1-48)&255) < 10 {
		gV = fA
		goto aq
	}
	oT = F
	oU = g
	oV = fA
	oW = d
	oX = f
	goto aC
st:
	if h1 == 95 {
		gV = fA
		goto aq
	}
	oT = F
	oU = g
	oV = fA
	oW = d
	oX = f
	goto aC
fL:
	JY = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = JY
	*(*int32)(unsafe.Add(a, _consts[1])) = JY
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if rt&223 != 69 {
		e = rt
		goto a
	}
	m4 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = m4
	*(*int32)(unsafe.Add(a, _consts[1])) = m4
	JZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ai4 = int32(*(*int8)(unsafe.Add(a, uint32(JZ)+uint32(_consts[16]))))
	if ai4 < 0 {
		at = m4
		au = rt
		goto h
	}
	if JZ != 92 {
		Xn = g
		Xo = m4
		Xp = d
		Xq = f
		goto ds
	}
	aw = m4
	av = rt
	ax = 23
	goto i
k9:
	if gW != 115 {
		e = gW
		goto a
	}
	goto fL
k8:
	if gW == 78 {
		goto la
	}
	if gW == 83 {
		goto fL
	}
	e = gW
	goto a
fM:
	J7 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = J7
	*(*int32)(unsafe.Add(a, _consts[1])) = J7
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(fB) <= 89 {
		goto sx
	}
	if 97 < uint32(fB) {
		goto sy
	}
	if fB != 97 {
		e = fB
		goto a
	}
sz:
	J8 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = J8
	*(*int32)(unsafe.Add(a, _consts[1])) = J8
	J9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if J9&223 != 73 {
		e = J9
		goto a
	}
	Ka = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Ka
	*(*int32)(unsafe.Add(a, _consts[1])) = Ka
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rv&223 != 84 {
		e = rv
		goto a
	}
	m6 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = m6
	*(*int32)(unsafe.Add(a, _consts[1])) = m6
	Kb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ai6 = int32(*(*int8)(unsafe.Add(a, uint32(Kb)+uint32(_consts[16]))))
	if ai6 < 0 {
		at = m6
		au = rv
		goto h
	}
	if Kb != 92 {
		ZY = g
		ZZ = m6
		Z0 = d
		Z1 = f
		goto cW
	}
	aw = m6
	av = rv
	ax = 47
	goto i
k5:
	if gX != 114 {
		e = gX
		goto a
	}
	goto fM
k4:
	if gX == 72 {
		goto k6
	}
	if gX == 82 {
		goto fM
	}
	e = gX
	goto a
fN:
	m7 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = m7
	*(*int32)(unsafe.Add(a, _consts[1])) = m7
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ai7 = int32(*(*int8)(unsafe.Add(a, uint32(Kc)+uint32(_consts[16]))))
	if ai7 < 0 {
		at = m7
		au = fB
		goto h
	}
	if Kc != 92 {
		Xi = g
		Xj = m7
		Xk = d
		Xl = f
		goto dt
	}
	aw = m7
	av = fB
	ax = 22
	goto i
sy:
	if fB != 121 {
		e = fB
		goto a
	}
	goto fN
sx:
	if fB == 65 {
		goto sz
	}
	if fB == 89 {
		goto fN
	}
	e = fB
	goto a
fO:
	Km = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Km
	*(*int32)(unsafe.Add(a, _consts[1])) = Km
	Kn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Kn&223 != 73 {
		e = Kn
		goto a
	}
	Ko = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Ko
	*(*int32)(unsafe.Add(a, _consts[1])) = Ko
	Kp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Kp&223 != 84 {
		e = Kp
		goto a
	}
	Kq = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Kq
	*(*int32)(unsafe.Add(a, _consts[1])) = Kq
	Kr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Kr&223 != 67 {
		e = Kr
		goto a
	}
	Ks = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Ks
	*(*int32)(unsafe.Add(a, _consts[1])) = Ks
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if rx&223 != 72 {
		e = rx
		goto a
	}
	m9 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = m9
	*(*int32)(unsafe.Add(a, _consts[1])) = m9
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ai9 = int32(*(*int8)(unsafe.Add(a, uint32(Kt)+uint32(_consts[16]))))
	if ai9 < 0 {
		at = m9
		au = rx
		goto h
	}
	if Kt != 92 {
		aaz = g
		aaA = m9
		aaB = d
		aaC = f
		goto cP
	}
	aw = m9
	av = rx
	ax = 58
	goto i
k1:
	if h2 != 119 {
		e = h2
		goto a
	}
	goto fO
k0:
	switch h2 - 84 {
	case 0:
		goto k2
	default:
		e = h2
		goto a
	case 3:
		goto fO
	}
sA:
	if xh != 40 {
		abL = g
		z7 = b
		abM = g1
		abN = d
		abO = f
		goto cA
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	rE = 80
	ajm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ajm&223 != 83 {
		aN = F
		aO = g
		aM = g1
		aP = rE
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 11
	ajn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if ajn&223 != 69 {
		aN = F
		aO = g
		aM = g1
		aP = rE
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 12
	ajo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ajo&223 != 84 {
		aN = F
		aO = g
		aM = g1
		aP = rE
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 13
	ajp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if ajp != 41 {
		aN = F
		aO = g
		aM = g1
		aP = rE
		aQ = d
		aR = f
		goto l
	}
	KY = 14
	*(*int32)(unsafe.Add(a, _consts[1])) = b + KY
	an = g
	ao = b
	ap = 328
	aq = d
	ar = f
	as = KY
	goto g
sB:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	rD = 65
	aji = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aji&223 != 83 {
		aN = F
		aO = g
		aM = g2
		aP = rD
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 9
	ajj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ajj&223 != 69 {
		aN = F
		aO = g
		aM = g2
		aP = rD
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	ajk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ajk&223 != 84 {
		aN = F
		aO = g
		aM = g2
		aP = rD
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 11
	ajl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if ajl != 41 {
		aN = F
		aO = g
		aM = g2
		aP = rD
		aQ = d
		aR = f
		goto l
	}
	KX = 12
	*(*int32)(unsafe.Add(a, _consts[1])) = b + KX
	an = g
	ao = b
	ap = 327
	aq = d
	ar = f
	as = KX
	goto g
sC:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 7
	rC = 55
	aje = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aje&223 != 83 {
		aN = F
		aO = g
		aM = g0
		aP = rC
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 8
	ajf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ajf&223 != 69 {
		aN = F
		aO = g
		aM = g0
		aP = rC
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 9
	ajg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ajg&223 != 84 {
		aN = F
		aO = g
		aM = g0
		aP = rC
		aQ = d
		aR = f
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 10
	ajh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ajh != 41 {
		aN = F
		aO = g
		aM = g0
		aP = rC
		aQ = d
		aR = f
		goto l
	}
	KW = 11
	*(*int32)(unsafe.Add(a, _consts[1])) = b + KW
	an = g
	ao = b
	ap = 329
	aq = d
	ar = f
	as = KW
	goto g
sD:
	if xi == 40 {
		goto sB
	}
	aa9 = g
	z4 = b
	aba = g2
	abb = d
	abc = f
	goto cI
sE:
	if xg == 40 {
		goto sC
	}
	aal = g
	z3 = b
	aam = g0
	aan = d
	aao = f
	goto cS
es:
	KR = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = KR
	*(*int32)(unsafe.Add(a, _consts[1])) = KR
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KS&223 != 65 {
		e = KS
		goto a
	}
	KT = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = KT
	*(*int32)(unsafe.Add(a, _consts[1])) = KT
	KU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if KU&223 != 84 {
		e = KU
		goto a
	}
	KV = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = KV
	*(*int32)(unsafe.Add(a, _consts[1])) = KV
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if rB&223 != 69 {
		e = rB
		goto a
	}
	g2 = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = g2
	*(*int32)(unsafe.Add(a, _consts[1])) = g2
	xi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ajd = int32(*(*int8)(unsafe.Add(a, uint32(xi)+uint32(_consts[16]))))
	if ajd < 0 {
		at = g2
		au = rB
		goto h
	}
	if xi != 92 {
		goto sD
	}
	aw = g2
	av = rB
	ax = 65
	goto i
sF:
	if gZ != 118 {
		e = gZ
		goto a
	}
	goto es
fP:
	KG = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = KG
	*(*int32)(unsafe.Add(a, _consts[1])) = KG
	KH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if KH&223 != 84 {
		e = KH
		goto a
	}
	KI = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = KI
	*(*int32)(unsafe.Add(a, _consts[1])) = KI
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KJ&223 != 69 {
		e = KJ
		goto a
	}
	KK = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = KK
	*(*int32)(unsafe.Add(a, _consts[1])) = KK
	KL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if KL&223 != 67 {
		e = KL
		goto a
	}
	KM = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = KM
	*(*int32)(unsafe.Add(a, _consts[1])) = KM
	KN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if KN&223 != 84 {
		e = KN
		goto a
	}
	KO = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = KO
	*(*int32)(unsafe.Add(a, _consts[1])) = KO
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if KP&223 != 69 {
		e = KP
		goto a
	}
	KQ = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = KQ
	*(*int32)(unsafe.Add(a, _consts[1])) = KQ
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if rA&223 != 68 {
		e = rA
		goto a
	}
	g1 = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = g1
	*(*int32)(unsafe.Add(a, _consts[1])) = g1
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ajc = int32(*(*int8)(unsafe.Add(a, uint32(xh)+uint32(_consts[16]))))
	if ajc < 0 {
		at = g1
		au = rA
		goto h
	}
	if xh != 92 {
		goto sA
	}
	aw = g1
	av = rA
	ax = 80
	goto i
kW:
	if gY != 111 {
		e = gY
		goto a
	}
	goto fP
er:
	KE = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = KE
	*(*int32)(unsafe.Add(a, _consts[1])) = KE
	rz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rz&223 != 84 {
		e = rz
		goto a
	}
	na = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = na
	*(*int32)(unsafe.Add(a, _consts[1])) = na
	KF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajb = int32(*(*int8)(unsafe.Add(a, uint32(KF)+uint32(_consts[16]))))
	if ajb < 0 {
		at = na
		au = rz
		goto h
	}
	if KF != 92 {
		ZO = g
		ZP = na
		ZQ = d
		ZR = f
		goto cY
	}
	aw = na
	av = rz
	ax = 45
	goto i
kY:
	if 110 < uint32(gZ) {
		goto sF
	}
	if gZ != 110 {
		e = gZ
		goto a
	}
	goto er
fQ:
	Kx = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Kx
	*(*int32)(unsafe.Add(a, _consts[1])) = Kx
	Ky = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Ky&223 != 66 {
		e = Ky
		goto a
	}
	Kz = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Kz
	*(*int32)(unsafe.Add(a, _consts[1])) = Kz
	KA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if KA&223 != 76 {
		e = KA
		goto a
	}
	KB = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = KB
	*(*int32)(unsafe.Add(a, _consts[1])) = KB
	KC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KC&223 != 73 {
		e = KC
		goto a
	}
	KD = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = KD
	*(*int32)(unsafe.Add(a, _consts[1])) = KD
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ry&223 != 67 {
		e = ry
		goto a
	}
	g0 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = g0
	*(*int32)(unsafe.Add(a, _consts[1])) = g0
	xg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	aja = int32(*(*int8)(unsafe.Add(a, uint32(xg)+uint32(_consts[16]))))
	if aja < 0 {
		at = g0
		au = ry
		goto h
	}
	if xg != 92 {
		goto sE
	}
	aw = g0
	av = ry
	ax = 55
	goto i
kT:
	if h3 != 117 {
		e = h3
		goto a
	}
	goto fQ
kS:
	switch h3 - 82 {
	case 0:
		goto kU
	default:
		e = h3
		goto a
	case 3:
		goto fQ
	}
kV:
	if gY == 73 {
		goto kX
	}
	if gY == 79 {
		goto fP
	}
	e = gY
	goto a
kQ:
	if Ld != 92 {
		abH = g
		z6 = b
		abI = nb
		abJ = d
		abK = f
		goto cB
	}
	ku = nb
	rG = 79
sG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Lg = ku + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = Lg
	Lh = ku + 2
	if uint32(a3) <= uint32(Lh) {
		h = bz
		i = d
		goto b
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(Lg))))
	if uint32(nd) <= 95 {
		goto sH
	}
	Li = nd - 96
	if 31 < uint32(Li) {
		goto fR
	}
	if int32(1)<<(uint(Li)%32)&-134217727 != 0 {
		aN = F
		aO = g
		aM = ku
		aP = rG
		aQ = d
		aR = f
		goto l
	}
fR:
	ew = Lh
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ew
	*(*int32)(unsafe.Add(a, _consts[1])) = ew
	ne = ew + 1
	if uint32(a3) <= uint32(ne) {
		h = bz
		i = d
		goto b
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if uint32(h5) <= 92 {
		goto sI
	}
	if uint32(h5) <= 96 {
		goto sJ
	}
	if base.I32_extend8_s(h5) < 123 {
		ew = ne
		goto bc
	}
	pk = F
	pl = g
	pm = b
	pn = ew
	po = d
	pp = f
	goto aw
fS:
	Le = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Le
	*(*int32)(unsafe.Add(a, _consts[1])) = Le
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if rF&223 != 87 {
		e = rF
		goto a
	}
	nc = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = nc
	*(*int32)(unsafe.Add(a, _consts[1])) = nc
	Lf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ajr = int32(*(*int8)(unsafe.Add(a, uint32(Lf)+uint32(_consts[16]))))
	if ajr < 0 {
		at = nc
		au = rF
		goto h
	}
	if Lf != 92 {
		Xd = g
		Xe = nc
		Xf = d
		Xg = f
		goto du
	}
	aw = nc
	av = rF
	ax = 21
	goto i
kO:
	if h4 != 101 {
		e = h4
		goto a
	}
	goto fS
kN:
	switch h4 - 65 {
	case 0:
		goto kP
	default:
		e = h4
		goto a
	case 4:
		goto fS
	}
sH:
	if uint32(nd) < 65 {
		aN = F
		aO = g
		aM = ku
		aP = rG
		aQ = d
		aR = f
		goto l
	}
	if base.B2i32(nd == 95)|base.B2i32(uint32(nd) < 91) != 0 {
		goto fR
	}
	aN = F
	aO = g
	aM = ku
	aP = rG
	aQ = d
	aR = f
	goto l
sI:
	if uint32(h5) <= 64 {
		goto sK
	}
	if uint32(h5) <= 90 {
		ew = ne
		goto bc
	}
	if h5 == 92 {
		ku = ew
		rG = 88
		goto sG
	}
	pk = F
	pl = g
	pm = b
	pn = ew
	po = d
	pp = f
	goto aw
sK:
	if uint32((h5-48)&255) < 10 {
		ew = ne
		goto bc
	}
	pk = F
	pl = g
	pm = b
	pn = ew
	po = d
	pp = f
	goto aw
sJ:
	if h5 == 95 {
		ew = ne
		goto bc
	}
	pk = F
	pl = g
	pm = b
	pn = ew
	po = d
	pp = f
	goto aw
eq:
	nl = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = nl
	*(*int32)(unsafe.Add(a, _consts[1])) = nl
	MB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ajy = int32(*(*int8)(unsafe.Add(a, uint32(MB)+uint32(_consts[16]))))
	if ajy < 0 {
		at = nl
		au = dA
		goto h
	}
	if MB != 92 {
		Wq = g
		Wr = nl
		Ws = d
		Wt = f
		goto dC
	}
	aw = nl
	av = dA
	ax = 11
	goto i
fT:
	Mg = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Mg
	*(*int32)(unsafe.Add(a, _consts[1])) = Mg
	Mh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Mh&223 != 84 {
		e = Mh
		goto a
	}
	Mi = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Mi
	*(*int32)(unsafe.Add(a, _consts[1])) = Mi
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if uint32(h7) <= 69 {
		goto sL
	}
	if 97 < uint32(h7) {
		goto sM
	}
	if h7 != 97 {
		e = h7
		goto a
	}
sN:
	Mj = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Mj
	*(*int32)(unsafe.Add(a, _consts[1])) = Mj
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Mk&223 != 78 {
		e = Mk
		goto a
	}
	Ml = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Ml
	*(*int32)(unsafe.Add(a, _consts[1])) = Ml
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Mm&223 != 67 {
		e = Mm
		goto a
	}
	Mn = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Mn
	*(*int32)(unsafe.Add(a, _consts[1])) = Mn
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Mo&223 != 69 {
		e = Mo
		goto a
	}
	Mp = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Mp
	*(*int32)(unsafe.Add(a, _consts[1])) = Mp
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Mq&223 != 79 {
		e = Mq
		goto a
	}
	Mr = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Mr
	*(*int32)(unsafe.Add(a, _consts[1])) = Mr
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if rL&223 != 70 {
		e = rL
		goto a
	}
	nj = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = nj
	*(*int32)(unsafe.Add(a, _consts[1])) = nj
	Ms = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ajw = int32(*(*int8)(unsafe.Add(a, uint32(Ms)+uint32(_consts[16]))))
	if ajw < 0 {
		at = nj
		au = rL
		goto h
	}
	if Ms == 92 {
		goto sO
	}
	X2 = g
	X3 = nj
	X4 = d
	X5 = f
	goto dk
sP:
	aw = ni
	av = rK
	ax = 89
	goto i
kL:
	aw = nf
	av = rH
	ax = 85
	goto i
fU:
	LG = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = LG
	*(*int32)(unsafe.Add(a, _consts[1])) = LG
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(ex) <= 84 {
		goto sQ
	}
	if 114 < uint32(ex) {
		goto sR
	}
	if ex != 99 {
		e = ex
		goto a
	}
sS:
	LH = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = LH
	*(*int32)(unsafe.Add(a, _consts[1])) = LH
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if LI&223 != 76 {
		e = LI
		goto a
	}
	LJ = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = LJ
	*(*int32)(unsafe.Add(a, _consts[1])) = LJ
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if LK&223 != 85 {
		e = LK
		goto a
	}
	LL = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = LL
	*(*int32)(unsafe.Add(a, _consts[1])) = LL
	LM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if LM&223 != 68 {
		e = LM
		goto a
	}
	LN = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = LN
	*(*int32)(unsafe.Add(a, _consts[1])) = LN
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if kv&223 != 69 {
		e = kv
		goto a
	}
	gp = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = gp
	*(*int32)(unsafe.Add(a, _consts[1])) = gp
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if 92 < uint32(h6) {
		goto sT
	}
	if 64 < uint32(h6) {
		goto sU
	}
	if uint32((h6-48)&255) < 10 {
		dm = gp
		dn = kv
		goto y
	}
	pc = g
	pd = gp
	pe = d
	pf = f
	goto ay
fV:
	LA = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = LA
	*(*int32)(unsafe.Add(a, _consts[1])) = LA
	LB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if LB&223 != 83 {
		e = LB
		goto a
	}
	LC = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = LC
	*(*int32)(unsafe.Add(a, _consts[1])) = LC
	LD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if LD&223 != 69 {
		e = LD
		goto a
	}
	LE = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = LE
	*(*int32)(unsafe.Add(a, _consts[1])) = LE
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rI&223 != 84 {
		e = rI
		goto a
	}
	ng = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = ng
	*(*int32)(unsafe.Add(a, _consts[1])) = ng
	LF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajt = int32(*(*int8)(unsafe.Add(a, uint32(LF)+uint32(_consts[16]))))
	if ajt < 0 {
		at = ng
		au = rI
		goto h
	}
	if LF != 92 {
		ZE = g
		ZF = ng
		ZG = d
		ZH = f
		goto c0
	}
	aw = ng
	av = rI
	ax = 43
	goto i
kJ:
	if dA == 110 {
		goto fU
	}
	if dA != 115 {
		e = dA
		goto a
	}
	goto fV
kI:
	if uint32(dA) <= 76 {
		goto sV
	}
	if dA == 77 {
		goto kK
	}
	if uint32(dA) < 79 {
		goto fU
	}
	if dA == 83 {
		goto fV
	}
	e = dA
	goto a
sV:
	if dA != 70 {
		e = dA
		goto a
	}
	goto eq
sW:
	aw = nh
	av = rJ
	ax = 78
	goto i
sT:
	if uint32(h6) <= 96 {
		goto sX
	}
	if base.I32_extend8_s(h6) < 123 {
		dm = gp
		dn = kv
		goto y
	}
	pc = g
	pd = gp
	pe = d
	pf = f
	goto ay
sU:
	if uint32(h6) < 91 {
		at = gp
		au = kv
		goto h
	}
	if h6 != 92 {
		pc = g
		pd = gp
		pe = d
		pf = f
		goto ay
	}
	aw = gp
	av = kv
	ax = 64
	goto i
fW:
	LO = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = LO
	*(*int32)(unsafe.Add(a, _consts[1])) = LO
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if LP&223 != 69 {
		e = LP
		goto a
	}
	LQ = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = LQ
	*(*int32)(unsafe.Add(a, _consts[1])) = LQ
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if LR&223 != 82 {
		e = LR
		goto a
	}
	LS = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = LS
	*(*int32)(unsafe.Add(a, _consts[1])) = LS
	LT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if LT&223 != 70 {
		e = LT
		goto a
	}
	LU = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = LU
	*(*int32)(unsafe.Add(a, _consts[1])) = LU
	LV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if LV&223 != 65 {
		e = LV
		goto a
	}
	LW = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = LW
	*(*int32)(unsafe.Add(a, _consts[1])) = LW
	LX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if LX&223 != 67 {
		e = LX
		goto a
	}
	LY = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = LY
	*(*int32)(unsafe.Add(a, _consts[1])) = LY
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if rJ&223 != 69 {
		e = rJ
		goto a
	}
	nh = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = nh
	*(*int32)(unsafe.Add(a, _consts[1])) = nh
	LZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aju = int32(*(*int8)(unsafe.Add(a, uint32(LZ)+uint32(_consts[16]))))
	if aju < 0 {
		at = nh
		au = rJ
		goto h
	}
	if LZ == 92 {
		goto sW
	}
	Wv = g
	Ww = nh
	Wx = d
	Wy = f
	goto dB
sR:
	if ex == 115 {
		goto fT
	}
	if 117 <= uint32(ex) {
		e = ex
		goto a
	}
	goto fW
sQ:
	if uint32(ex) <= 67 {
		goto sY
	}
	if uint32(ex) < 83 {
		e = ex
		goto a
	}
	if ex == 84 {
		goto fW
	}
	goto fT
sY:
	if ex == 67 {
		goto sS
	}
	e = ex
	goto a
sX:
	if h6 != 95 {
		pc = g
		pd = gp
		pe = d
		pf = f
		goto ay
	}
	L0 = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = L0
	*(*int32)(unsafe.Add(a, _consts[1])) = L0
	L2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L2&223 != 79 {
		e = L2
		goto a
	}
	Ma = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Ma
	*(*int32)(unsafe.Add(a, _consts[1])) = Ma
	Mb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if Mb&223 != 78 {
		e = Mb
		goto a
	}
	Mc = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = Mc
	*(*int32)(unsafe.Add(a, _consts[1])) = Mc
	Md = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if Md&223 != 67 {
		e = Md
		goto a
	}
	Me = b + 11
	*(*int32)(unsafe.Add(a, _consts[15])) = Me
	*(*int32)(unsafe.Add(a, _consts[1])) = Me
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if rK&223 != 69 {
		e = rK
		goto a
	}
	ni = b + 12
	*(*int32)(unsafe.Add(a, _consts[15])) = ni
	*(*int32)(unsafe.Add(a, _consts[1])) = ni
	Mf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ajv = int32(*(*int8)(unsafe.Add(a, uint32(Mf)+uint32(_consts[16]))))
	if ajv < 0 {
		at = ni
		au = rK
		goto h
	}
	if Mf == 92 {
		goto sP
	}
	aa3 = g
	aa4 = ni
	aa5 = d
	aa6 = f
	goto cJ
sO:
	aw = nj
	av = rL
	ax = 86
	goto i
fX:
	Mt = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Mt
	*(*int32)(unsafe.Add(a, _consts[1])) = Mt
	Mu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Mu&223 != 65 {
		e = Mu
		goto a
	}
	Mv = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Mv
	*(*int32)(unsafe.Add(a, _consts[1])) = Mv
	Mw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Mw&223 != 68 {
		e = Mw
		goto a
	}
	Mx = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Mx
	*(*int32)(unsafe.Add(a, _consts[1])) = Mx
	My = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if My&223 != 79 {
		e = My
		goto a
	}
	Mz = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Mz
	*(*int32)(unsafe.Add(a, _consts[1])) = Mz
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if rM&223 != 70 {
		e = rM
		goto a
	}
	nk = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = nk
	*(*int32)(unsafe.Add(a, _consts[1])) = nk
	MA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ajx = int32(*(*int8)(unsafe.Add(a, uint32(MA)+uint32(_consts[16]))))
	if ajx < 0 {
		at = nk
		au = rM
		goto h
	}
	if MA != 92 {
		goto sZ
	}
	aw = nk
	av = rM
	ax = 77
	goto i
sM:
	if h7 != 101 {
		e = h7
		goto a
	}
	goto fX
sL:
	switch h7 - 65 {
	case 0:
		goto sN
	default:
		e = h7
		goto a
	case 4:
		goto fX
	}
sZ:
	Zz = g
	ZA = nk
	ZB = d
	ZC = f
	goto c1
fY:
	ML = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = ML
	*(*int32)(unsafe.Add(a, _consts[1])) = ML
	MM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if MM&223 != 84 {
		e = MM
		goto a
	}
	MN = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = MN
	*(*int32)(unsafe.Add(a, _consts[1])) = MN
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if rO&223 != 79 {
		e = rO
		goto a
	}
	nn = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = nn
	*(*int32)(unsafe.Add(a, _consts[1])) = nn
	MO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ajA = int32(*(*int8)(unsafe.Add(a, uint32(MO)+uint32(_consts[16]))))
	if ajA < 0 {
		at = nn
		au = rO
		goto h
	}
	if MO != 92 {
		XX = g
		XY = nn
		XZ = d
		X0 = f
		goto dl
	}
	aw = nn
	av = rO
	ax = 32
	goto i
kF:
	if h8 != 111 {
		e = h8
		goto a
	}
	goto fY
kE:
	switch h8 - 76 {
	case 0:
		goto kG
	default:
		e = h8
		goto a
	case 3:
		goto fY
	}
ep:
	Na = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Na
	*(*int32)(unsafe.Add(a, _consts[1])) = Na
	Nb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Nb&223 != 78 {
		e = Nb
		goto a
	}
	Nc = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Nc
	*(*int32)(unsafe.Add(a, _consts[1])) = Nc
	Nd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Nd&223 != 65 {
		e = Nd
		goto a
	}
	Ne = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Ne
	*(*int32)(unsafe.Add(a, _consts[1])) = Ne
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ia&223 != 76 {
		e = ia
		goto a
	}
	ez = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = ez
	*(*int32)(unsafe.Add(a, _consts[1])) = ez
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if uint32(e5) <= 92 {
		goto s0
	}
	if uint32(e5) <= 107 {
		goto s1
	}
	if e5 == 108 {
		goto fZ
	}
	if base.I32_extend8_s(e5) < 123 {
		dm = ez
		dn = ia
		goto y
	}
	lo = g
	lp = ez
	lq = d
	lr = f
	goto ag
s2:
	aw = np
	av = rP
	ax = 72
	goto i
f0:
	M3 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = M3
	*(*int32)(unsafe.Add(a, _consts[1])) = M3
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if h9&223 != 82 {
		e = h9
		goto a
	}
	ey = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = ey
	*(*int32)(unsafe.Add(a, _consts[1])) = ey
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(e4) <= 92 {
		goto s3
	}
	if uint32(e4) <= 100 {
		goto s4
	}
	if e4 == 101 {
		goto f1
	}
	if base.I32_extend8_s(e4) < 123 {
		dm = ey
		dn = h9
		goto y
	}
	lg = g
	lh = ey
	li = d
	lj = f
	goto ai
f2:
	MR = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = MR
	*(*int32)(unsafe.Add(a, _consts[1])) = MR
	MS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if MS&223 != 78 {
		e = MS
		goto a
	}
	MT = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = MT
	*(*int32)(unsafe.Add(a, _consts[1])) = MT
	MU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if MU&223 != 67 {
		e = MU
		goto a
	}
	MV = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = MV
	*(*int32)(unsafe.Add(a, _consts[1])) = MV
	MW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if MW&223 != 84 {
		e = MW
		goto a
	}
	MX = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = MX
	*(*int32)(unsafe.Add(a, _consts[1])) = MX
	MY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if MY&223 != 73 {
		e = MY
		goto a
	}
	MZ = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = MZ
	*(*int32)(unsafe.Add(a, _consts[1])) = MZ
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if M0&223 != 79 {
		e = M0
		goto a
	}
	M1 = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = M1
	*(*int32)(unsafe.Add(a, _consts[1])) = M1
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if rP&223 != 78 {
		e = rP
		goto a
	}
	np = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = np
	*(*int32)(unsafe.Add(a, _consts[1])) = np
	M2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ajC = int32(*(*int8)(unsafe.Add(a, uint32(M2)+uint32(_consts[16]))))
	if ajC < 0 {
		at = np
		au = rP
		goto h
	}
	if M2 == 92 {
		goto s2
	}
	acv = g
	acw = np
	acx = d
	acy = f
	goto cs
kB:
	if dB == 111 {
		goto f0
	}
	if dB != 117 {
		e = dB
		goto a
	}
	goto f2
kA:
	if uint32(dB) <= 77 {
		goto s5
	}
	if dB == 78 {
		goto kC
	}
	if uint32(dB) < 80 {
		goto f0
	}
	if dB == 85 {
		goto f2
	}
	e = dB
	goto a
s5:
	if dB != 73 {
		e = dB
		goto a
	}
	goto ep
f1:
	M4 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = M4
	*(*int32)(unsafe.Add(a, _consts[1])) = M4
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if M5&223 != 65 {
		e = M5
		goto a
	}
	M6 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = M6
	*(*int32)(unsafe.Add(a, _consts[1])) = M6
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if M7&223 != 67 {
		e = M7
		goto a
	}
	M8 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = M8
	*(*int32)(unsafe.Add(a, _consts[1])) = M8
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if rQ&223 != 72 {
		e = rQ
		goto a
	}
	nq = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = nq
	*(*int32)(unsafe.Add(a, _consts[1])) = nq
	M9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ajD = int32(*(*int8)(unsafe.Add(a, uint32(M9)+uint32(_consts[16]))))
	if ajD < 0 {
		at = nq
		au = rQ
		goto h
	}
	if M9 != 92 {
		aaY = g
		aaZ = nq
		aa0 = d
		aa1 = f
		goto cK
	}
	aw = nq
	av = rQ
	ax = 63
	goto i
s3:
	if uint32(e4) <= 68 {
		goto s6
	}
	if e4 == 69 {
		goto f1
	}
	if uint32(e4) < 91 {
		at = ey
		au = h9
		goto h
	}
	if e4 != 92 {
		lg = g
		lh = ey
		li = d
		lj = f
		goto ai
	}
	aw = ey
	av = h9
	ax = 20
	goto i
s6:
	if uint32(e4) < 48 {
		lg = g
		lh = ey
		li = d
		lj = f
		goto ai
	}
	if uint32((e4-65)&255) < 249 {
		dm = ey
		dn = h9
		goto y
	}
	lg = g
	lh = ey
	li = d
	lj = f
	goto ai
s4:
	if e4 == 95 {
		at = ey
		au = h9
		goto h
	}
	if 96 < uint32(e4) {
		dm = ey
		dn = h9
		goto y
	}
	lg = g
	lh = ey
	li = d
	lj = f
	goto ai
fZ:
	Nf = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Nf
	*(*int32)(unsafe.Add(a, _consts[1])) = Nf
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if rR&223 != 89 {
		e = rR
		goto a
	}
	nr = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = nr
	*(*int32)(unsafe.Add(a, _consts[1])) = nr
	Ng = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ajE = int32(*(*int8)(unsafe.Add(a, uint32(Ng)+uint32(_consts[16]))))
	if ajE < 0 {
		at = nr
		au = rR
		goto h
	}
	if Ng != 92 {
		aaT = g
		aaU = nr
		aaV = d
		aaW = f
		goto cL
	}
	aw = nr
	av = rR
	ax = 62
	goto i
s0:
	if uint32(e5) <= 75 {
		goto s7
	}
	if e5 == 76 {
		goto fZ
	}
	if uint32(e5) < 91 {
		at = ez
		au = ia
		goto h
	}
	if e5 != 92 {
		lo = g
		lp = ez
		lq = d
		lr = f
		goto ag
	}
	aw = ez
	av = ia
	ax = 42
	goto i
s7:
	if uint32(e5) < 48 {
		lo = g
		lp = ez
		lq = d
		lr = f
		goto ag
	}
	if 249 <= uint32((e5-65)&255) {
		lo = g
		lp = ez
		lq = d
		lr = f
		goto ag
	}
	dm = ez
	dn = ia
	goto y
s1:
	if e5 == 95 {
		at = ez
		au = ia
		goto h
	}
	if 96 < uint32(e5) {
		dm = ez
		dn = ia
		goto y
	}
	lo = g
	lp = ez
	lq = d
	lr = f
	goto ag
bY:
	ah = F
	w = g
	r3 = xm
	ie = xk
	aT = e7
	nD = bW
	d9 = xl
	aj = bz
	ea = dy
	j = d
	aU = p
	aV = cT
	aW = T
	aX = s
	aY = q
	x = f
	aZ = c1
	a0 = dp
	a1 = dg
	a2 = do
bZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch r3 {
	case 0:
		goto s8
	case 1:
		goto s9
	default:
	}
	so = ie + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = so
	if uint32(nD+32) <= uint32(ie+2) {
		h = aj
		i = j
		goto b
	}
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(so))))
	if PE != 42 {
		goto ta
	}
	xD = so
	xE = d9
	xF = ea
f3:
	bp = xD
	bq = xE
	br = xF
m:
	PF = 0
	PG = bp
	sq = bq
	sr = br
tb:
	xH = PF
	ss = PG
f4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if xH == 0 {
		goto tc
	}
	PJ = *(*int32)(unsafe.Add(a, _consts[4]))
	kJ = ss + 1
td:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kJ
	PK = kJ + 1
	if uint32(PJ+32) <= uint32(PK) {
		h = aj
		i = j
		goto b
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint32(kJ))))
	if 42 < uint32(su) {
		goto te
	}
	if su == 42 {
		kJ = PK
		goto td
	}
	if su == 0 {
		V = ah
		r = w
		W = aT
		v = sq
		X = sr
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
tf:
	xH = 0
	ss = kJ
	goto f4
f5:
	xl = Ow
	xm = 0
	goto bY
f6:
	Ow = 4
	goto f5
tg:
	xl = NO
	xm = 1
	goto bY
th:
	aw = nB
	av = r1
	ax = 51
	goto i
ti:
	aw = nC
	av = r2
	ax = 84
	goto i
tj:
	aw = nx
	av = rX
	ax = 83
	goto i
tk:
	aw = nz
	av = rZ
	ax = 76
	goto i
tl:
	aw = nA
	av = r0
	ax = 71
	goto i
f7:
	Oq = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Oq
	*(*int32)(unsafe.Add(a, _consts[1])) = Oq
	Or = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Or&223 != 65 {
		e = Or
		goto a
	}
	Os = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Os
	*(*int32)(unsafe.Add(a, _consts[1])) = Os
	Ot = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Ot&223 != 67 {
		e = Ot
		goto a
	}
	Ou = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = Ou
	*(*int32)(unsafe.Add(a, _consts[1])) = Ou
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if r2&223 != 72 {
		e = r2
		goto a
	}
	nC = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = nC
	*(*int32)(unsafe.Add(a, _consts[1])) = nC
	Ov = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ajP = int32(*(*int8)(unsafe.Add(a, uint32(Ov)+uint32(_consts[16]))))
	if ajP < 0 {
		at = nC
		au = r2
		goto h
	}
	if Ov == 92 {
		goto ti
	}
	abC = g
	abD = nC
	abE = d
	abF = f
	goto cC
tm:
	if uint32(e8) <= 100 {
		goto tn
	}
	if e8 == 101 {
		goto f7
	}
	if base.I32_extend8_s(e8) < 123 {
		dm = eB
		dn = id
		goto y
	}
	ls = g
	lt = eB
	lu = d
	lv = f
	goto af
to:
	if e8 == 69 {
		goto f7
	}
	if uint32(e8) < 91 {
		at = eB
		au = id
		goto h
	}
	if e8 != 92 {
		ls = g
		lt = eB
		lu = d
		lv = f
		goto af
	}
	aw = eB
	av = id
	ax = 52
	goto i
f8:
	Oo = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Oo
	*(*int32)(unsafe.Add(a, _consts[1])) = Oo
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if r1&223 != 70 {
		e = r1
		goto a
	}
	nB = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = nB
	*(*int32)(unsafe.Add(a, _consts[1])) = nB
	Op = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	ajO = int32(*(*int8)(unsafe.Add(a, uint32(Op)+uint32(_consts[16]))))
	if ajO < 0 {
		at = nB
		au = r1
		goto h
	}
	if Op == 92 {
		goto th
	}
	Z9 = g
	z2 = b
	aaa = nB
	aab = d
	aac = f
	goto cU
tp:
	if e7 != 47 {
		e = e7
		goto a
	}
	xl = 4
	xm = 2
	goto bY
f9:
	Og = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Og
	*(*int32)(unsafe.Add(a, _consts[1])) = Og
	Oh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Oh&223 != 72 {
		e = Oh
		goto a
	}
	Oi = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Oi
	*(*int32)(unsafe.Add(a, _consts[1])) = Oi
	Oj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Oj&223 != 73 {
		e = Oj
		goto a
	}
	Ok = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Ok
	*(*int32)(unsafe.Add(a, _consts[1])) = Ok
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Ol&223 != 76 {
		e = Ol
		goto a
	}
	Om = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Om
	*(*int32)(unsafe.Add(a, _consts[1])) = Om
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if r0&223 != 69 {
		e = r0
		goto a
	}
	nA = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = nA
	*(*int32)(unsafe.Add(a, _consts[1])) = nA
	On = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ajN = int32(*(*int8)(unsafe.Add(a, uint32(On)+uint32(_consts[16]))))
	if ajN < 0 {
		at = nA
		au = r0
		goto h
	}
	if On == 92 {
		goto tl
	}
	Zs = g
	Zt = nA
	Zu = d
	Zv = f
	goto c2
ga:
	N6 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = N6
	*(*int32)(unsafe.Add(a, _consts[1])) = N6
	N7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N7&223 != 87 {
		e = N7
		goto a
	}
	N8 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = N8
	*(*int32)(unsafe.Add(a, _consts[1])) = N8
	N9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if N9&223 != 73 {
		e = N9
		goto a
	}
	Oa = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Oa
	*(*int32)(unsafe.Add(a, _consts[1])) = Oa
	Ob = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Ob&223 != 84 {
		e = Ob
		goto a
	}
	Oc = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Oc
	*(*int32)(unsafe.Add(a, _consts[1])) = Oc
	Od = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if Od&223 != 67 {
		e = Od
		goto a
	}
	Oe = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = Oe
	*(*int32)(unsafe.Add(a, _consts[1])) = Oe
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if rZ&223 != 72 {
		e = rZ
		goto a
	}
	nz = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = nz
	*(*int32)(unsafe.Add(a, _consts[1])) = nz
	Of = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ajM = int32(*(*int8)(unsafe.Add(a, uint32(Of)+uint32(_consts[16]))))
	if ajM < 0 {
		at = nz
		au = rZ
		goto h
	}
	if Of == 92 {
		goto tk
	}
	Zn = g
	Zo = nz
	Zp = d
	Zq = f
	goto c3
gb:
	N4 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = N4
	*(*int32)(unsafe.Add(a, _consts[1])) = N4
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rY&223 != 70 {
		e = rY
		goto a
	}
	ny = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = ny
	*(*int32)(unsafe.Add(a, _consts[1])) = ny
	N5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajL = int32(*(*int8)(unsafe.Add(a, uint32(N5)+uint32(_consts[16]))))
	if ajL < 0 {
		at = ny
		au = rY
		goto h
	}
	if N5 != 92 {
		Zi = g
		Zj = ny
		Zk = d
		Zl = f
		goto c4
	}
	aw = ny
	av = rY
	ax = 41
	goto i
gc:
	N1 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = N1
	*(*int32)(unsafe.Add(a, _consts[1])) = N1
	N2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N2&223 != 79 {
		e = N2
		goto a
	}
	N3 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = N3
	*(*int32)(unsafe.Add(a, _consts[1])) = N3
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if id&223 != 82 {
		e = id
		goto a
	}
	eB = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = eB
	*(*int32)(unsafe.Add(a, _consts[1])) = eB
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if 92 < uint32(e8) {
		goto tm
	}
	if 68 < uint32(e8) {
		goto to
	}
	if uint32(e8) < 48 {
		ls = g
		lt = eB
		lu = d
		lv = f
		goto af
	}
	if uint32((e8-65)&255) < 249 {
		dm = eB
		dn = id
		goto y
	}
	ls = g
	lt = eB
	lu = d
	lv = f
	goto af
gd:
	NP = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = NP
	*(*int32)(unsafe.Add(a, _consts[1])) = NP
	NQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if NQ&223 != 69 {
		e = NQ
		goto a
	}
	NR = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = NR
	*(*int32)(unsafe.Add(a, _consts[1])) = NR
	NS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if NS&223 != 67 {
		e = NS
		goto a
	}
	NT = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = NT
	*(*int32)(unsafe.Add(a, _consts[1])) = NT
	NU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if NU&223 != 76 {
		e = NU
		goto a
	}
	NV = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = NV
	*(*int32)(unsafe.Add(a, _consts[1])) = NV
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if NW&223 != 65 {
		e = NW
		goto a
	}
	NX = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = NX
	*(*int32)(unsafe.Add(a, _consts[1])) = NX
	NY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if NY&223 != 82 {
		e = NY
		goto a
	}
	NZ = b + 9
	*(*int32)(unsafe.Add(a, _consts[15])) = NZ
	*(*int32)(unsafe.Add(a, _consts[1])) = NZ
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if rX&223 != 69 {
		e = rX
		goto a
	}
	nx = b + 10
	*(*int32)(unsafe.Add(a, _consts[15])) = nx
	*(*int32)(unsafe.Add(a, _consts[1])) = nx
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	ajK = int32(*(*int8)(unsafe.Add(a, uint32(N0)+uint32(_consts[16]))))
	if ajK < 0 {
		at = nx
		au = rX
		goto h
	}
	if N0 == 92 {
		goto tj
	}
	Zd = g
	Ze = nx
	Zf = d
	Zg = f
	goto c5
tq:
	if 35 < uint32(e7) {
		goto tp
	}
	NO = 4
	switch e7 - 32 {
	case 0:
		Ow = NO
		goto f5
	default:
		e = e7
		goto a
	case 3:
		goto tg
	}
tr:
	if e7 == 13 {
		goto f6
	}
	e = e7
	goto a
ts:
	if uint32(e6) <= 104 {
		goto tt
	}
	if e6 == 105 {
		goto f8
	}
	if base.I32_extend8_s(e6) < 123 {
		dm = eA
		dn = ic
		goto y
	}
	lk = g
	ll = eA
	lm = d
	ln = f
	goto ah
tu:
	if e6 == 73 {
		goto f8
	}
	if uint32(e6) < 91 {
		at = eA
		au = ic
		goto h
	}
	if e6 != 92 {
		lk = g
		ll = eA
		lm = d
		ln = f
		goto ah
	}
	aw = eA
	av = ic
	ax = 29
	goto i
ge:
	NG = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = NG
	*(*int32)(unsafe.Add(a, _consts[1])) = NG
	NH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if NH&223 != 69 {
		e = NH
		goto a
	}
	NI = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = NI
	*(*int32)(unsafe.Add(a, _consts[1])) = NI
	NJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if NJ&223 != 78 {
		e = NJ
		goto a
	}
	NK = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = NK
	*(*int32)(unsafe.Add(a, _consts[1])) = NK
	NL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if NL&223 != 68 {
		e = NL
		goto a
	}
	NM = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = NM
	*(*int32)(unsafe.Add(a, _consts[1])) = NM
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if rW&223 != 83 {
		e = rW
		goto a
	}
	nw = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = nw
	*(*int32)(unsafe.Add(a, _consts[1])) = nw
	NN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ajJ = int32(*(*int8)(unsafe.Add(a, uint32(NN)+uint32(_consts[16]))))
	if ajJ < 0 {
		at = nw
		au = rW
		goto h
	}
	if NN != 92 {
		aaO = g
		aaP = nw
		aaQ = d
		aaR = f
		goto cM
	}
	aw = nw
	av = rW
	ax = 61
	goto i
tv:
	if g5 != 116 {
		e = g5
		goto a
	}
	goto ge
en:
	NC = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = NC
	*(*int32)(unsafe.Add(a, _consts[1])) = NC
	ND = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ND&223 != 65 {
		e = ND
		goto a
	}
	NE = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = NE
	*(*int32)(unsafe.Add(a, _consts[1])) = NE
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if rV&223 != 76 {
		e = rV
		goto a
	}
	nv = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = nv
	*(*int32)(unsafe.Add(a, _consts[1])) = nv
	NF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ajI = int32(*(*int8)(unsafe.Add(a, uint32(NF)+uint32(_consts[16]))))
	if ajI < 0 {
		at = nv
		au = rV
		goto h
	}
	if NF != 92 {
		XN = g
		XO = nv
		XP = d
		XQ = f
		goto dn
	}
	aw = nv
	av = rV
	ax = 30
	goto i
gf:
	NA = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = NA
	*(*int32)(unsafe.Add(a, _consts[1])) = NA
	NB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if NB&223 != 77 {
		e = NB
		goto a
	}
	xk = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = xk
	*(*int32)(unsafe.Add(a, _consts[1])) = xk
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 31 < uint32(e7) {
		goto tq
	}
	if 10 < uint32(e7) {
		goto tr
	}
	if uint32(e7) < 9 {
		e = e7
		goto a
	}
	goto f6
tw:
	if g4 != 117 {
		e = g4
		goto a
	}
	goto gf
tx:
	switch ib - 100 {
	case 0:
		goto gd
	case 1, 3, 4:
		e = ib
		goto a
	case 2:
		goto gc
	case 5:
		goto gb
	default:
	}
	switch ib - 83 {
	case 0:
		goto ga
	case 1, 2, 3:
		e = ib
		goto a
	case 4:
		goto f9
	default:
	}
	switch ib - 115 {
	case 0:
		goto ga
	default:
		e = ib
		goto a
	case 4:
		goto f9
	}
el:
	Nu = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Nu
	*(*int32)(unsafe.Add(a, _consts[1])) = Nu
	Nv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Nv&223 != 80 {
		e = Nv
		goto a
	}
	Nw = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Nw
	*(*int32)(unsafe.Add(a, _consts[1])) = Nw
	Nx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Nx&223 != 84 {
		e = Nx
		goto a
	}
	Ny = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Ny
	*(*int32)(unsafe.Add(a, _consts[1])) = Ny
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if rU&223 != 89 {
		e = rU
		goto a
	}
	nu = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = nu
	*(*int32)(unsafe.Add(a, _consts[1])) = nu
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ajH = int32(*(*int8)(unsafe.Add(a, uint32(Nz)+uint32(_consts[16]))))
	if ajH < 0 {
		at = nu
		au = rU
		goto h
	}
	if Nz != 92 {
		Y8 = g
		Y9 = nu
		Za = d
		Zb = f
		goto c6
	}
	aw = nu
	av = rU
	ax = 40
	goto i
ek:
	Nr = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Nr
	*(*int32)(unsafe.Add(a, _consts[1])) = Nr
	Ns = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Ns&223 != 83 {
		e = Ns
		goto a
	}
	Nt = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Nt
	*(*int32)(unsafe.Add(a, _consts[1])) = Nt
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ic&223 != 69 {
		e = ic
		goto a
	}
	eA = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = eA
	*(*int32)(unsafe.Add(a, _consts[1])) = eA
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 92 < uint32(e6) {
		goto ts
	}
	if 72 < uint32(e6) {
		goto tu
	}
	if uint32(e6) < 48 {
		lk = g
		ll = eA
		lm = d
		ln = f
		goto ah
	}
	if uint32((e6-65)&255) < 249 {
		dm = eA
		dn = ic
		goto y
	}
	lk = g
	ll = eA
	lm = d
	ln = f
	goto ah
eo:
	No = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = No
	*(*int32)(unsafe.Add(a, _consts[1])) = No
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(g5) <= 84 {
		goto ty
	}
	if 105 < uint32(g5) {
		goto tv
	}
	if g5 != 105 {
		e = g5
		goto a
	}
tz:
	Np = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Np
	*(*int32)(unsafe.Add(a, _consts[1])) = Np
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if rT&223 != 84 {
		e = rT
		goto a
	}
	nt = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = nt
	*(*int32)(unsafe.Add(a, _consts[1])) = nt
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ajG = int32(*(*int8)(unsafe.Add(a, uint32(Nq)+uint32(_consts[16]))))
	if ajG < 0 {
		at = nt
		au = rT
		goto h
	}
	if Nq != 92 {
		XS = g
		XT = nt
		XU = d
		XV = f
		goto dm
	}
	aw = nt
	av = rT
	ax = 31
	goto i
em:
	Nm = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Nm
	*(*int32)(unsafe.Add(a, _consts[1])) = Nm
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(g4) <= 85 {
		goto tA
	}
	if 100 < uint32(g4) {
		goto tw
	}
	if g4 != 100 {
		e = g4
		goto a
	}
tB:
	Nn = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Nn
	*(*int32)(unsafe.Add(a, _consts[1])) = Nn
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	switch ib - 68 {
	case 0:
		goto gd
	case 1, 3, 4:
		e = ib
		goto a
	case 2:
		goto gc
	case 5:
		goto gb
	default:
		goto tx
	}
tA:
	if g4 == 68 {
		goto tB
	}
	if g4 == 85 {
		goto gf
	}
	e = g4
	goto a
ty:
	if g5 == 73 {
		goto tz
	}
	if g5 == 84 {
		goto ge
	}
	e = g5
	goto a
tt:
	if e6 == 95 {
		at = eA
		au = ic
		goto h
	}
	if 96 < uint32(e6) {
		dm = eA
		dn = ic
		goto y
	}
	lk = g
	ll = eA
	lm = d
	ln = f
	goto ah
tn:
	if e8 == 95 {
		at = eB
		au = id
		goto h
	}
	if 96 < uint32(e8) {
		dm = eB
		dn = id
		goto y
	}
	ls = g
	lt = eB
	lu = d
	lv = f
	goto af
R:
	aN = ah
	aO = w
	aM = hl
	aP = hm
	aQ = j
	aR = x
	goto l
gg:
	PW = da + PU + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = PW
	aj6 = int32(*(*uint8)(unsafe.Add(a, uint32(PW))))
	if aj6&223 != 83 {
		aN = ah
		aO = w
		aM = PT
		aP = PV
		aQ = j
		aR = x
		goto l
	}
	o4 = ah
	o5 = w
	o6 = j
	o7 = x
	goto aA
tC:
	fE = da + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = fE
	*(*int32)(unsafe.Add(a, _consts[1])) = fE
	ajY = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if ajY&223 != 77 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	PL = da + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = PL
	iv = 53
	ajZ = int32(*(*uint8)(unsafe.Add(a, uint32(PL))))
	if ajZ&223 != 80 {
		hl = fE
		hm = iv
		goto R
	}
	PM = da + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = PM
	aj0 = int32(*(*uint8)(unsafe.Add(a, uint32(PM))))
	if aj0&223 != 76 {
		hl = fE
		hm = iv
		goto R
	}
	PN = da + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = PN
	aj1 = int32(*(*uint8)(unsafe.Add(a, uint32(PN))))
	if aj1&223 != 69 {
		hl = fE
		hm = iv
		goto R
	}
	PO = da + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = PO
	aj2 = int32(*(*uint8)(unsafe.Add(a, uint32(PO))))
	if aj2&223 != 77 {
		hl = fE
		hm = iv
		goto R
	}
	PP = da + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = PP
	aj3 = int32(*(*uint8)(unsafe.Add(a, uint32(PP))))
	if aj3&223 != 69 {
		hl = fE
		hm = iv
		goto R
	}
	PQ = da + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = PQ
	aj4 = int32(*(*uint8)(unsafe.Add(a, uint32(PQ))))
	if aj4&223 != 78 {
		hl = fE
		hm = iv
		goto R
	}
	PR = 9
	PS = da + PR
	*(*int32)(unsafe.Add(a, _consts[1])) = PS
	aj5 = int32(*(*uint8)(unsafe.Add(a, uint32(PS))))
	if aj5&223 != 84 {
		aN = ah
		aO = w
		aM = fE
		aP = iv
		aQ = j
		aR = x
		goto l
	}
	PT = fE
	PU = PR
	PV = iv
	goto gg
gh:
	goto tC
t:
	ah = cx
	w = cy
	r3 = 0
	ie = cz
	aT = cA
	nD = cB
	d9 = cC
	aj = cD
	ea = cE
	j = cF
	aU = cG
	aV = cH
	aW = cI
	aX = cJ
	aY = cK
	x = cL
	aZ = cM
	a0 = cN
	a1 = cO
	a2 = cQ
	goto bZ
k:
	xG = *(*int32)(unsafe.Add(a, _consts[4]))
	jC = aJ + 1
tD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jC
	if uint32(xG+32) <= uint32(jC+1) {
		h = aj
		i = j
		goto b
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(jC))))
	if uint32(sp) <= 10 {
		goto tE
	}
	if sp == 13 {
		cx = ah
		cy = w
		cz = jC
		cA = aT
		cB = xG
		cC = aF
		cD = aj
		cE = aG
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
tF:
	jC = jC + 1
	goto tD
ta:
	if PE != 47 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	aJ = so
	aF = d9
	aG = ea
	goto k
tG:
	if dj != 95 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	dG = w
	dH = j
	dI = x
	goto z
tH:
	switch ji - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = jh
		cA = aT
		cB = bt
		cC = cf
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = jh
		aF = cf
		aG = al
		goto k
	}
bd:
	jA = kI + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = jA
	iu = kI + 2
	if uint32(bt+32) <= uint32(iu) {
		h = aj
		i = j
		goto b
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(jA))))
	if uint32(jB) <= 13 {
		goto tI
	}
	if uint32(jB) <= 83 {
		goto tJ
	}
	if jB != 115 {
		aJ = jA
		aF = hk
		aG = al
		goto k
	}
tK:
	*(*int32)(unsafe.Add(a, _consts[15])) = iu
	*(*int32)(unsafe.Add(a, _consts[1])) = iu
	if uint32(bt+32) <= uint32(kI+3) {
		h = aj
		i = j
		goto b
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	if uint32(sn) <= 10 {
		goto tL
	}
	PD = 94
	if sn == 13 {
		cx = ah
		cy = w
		cz = iu
		cA = aT
		cB = bt
		cC = PD
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	aJ = iu
	aF = PD
	aG = al
	goto k
tM:
	if uint32(ji) <= 84 {
		goto tN
	}
	if ji != 116 {
		aJ = jh
		aF = cf
		aG = al
		goto k
	}
tO:
	*(*int32)(unsafe.Add(a, _consts[1])) = ih
	it = cv + 5
	if uint32(bt+32) <= uint32(it) {
		h = aj
		i = j
		goto b
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	if uint32(jx) <= 13 {
		goto tP
	}
	if uint32(jx) <= 69 {
		goto tQ
	}
	if jx != 101 {
		aJ = ih
		aF = cf
		aG = al
		goto k
	}
tR:
	*(*int32)(unsafe.Add(a, _consts[1])) = it
	gr = cv + 6
	if uint32(bt+32) <= uint32(gr) {
		h = aj
		i = j
		goto b
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(it))))
	if uint32(jy) <= 13 {
		goto tS
	}
	if uint32(jy) <= 78 {
		goto tT
	}
	if jy != 110 {
		aJ = it
		aF = cf
		aG = al
		goto k
	}
tU:
	*(*int32)(unsafe.Add(a, _consts[1])) = gr
	if uint32(bt+32) <= uint32(cv+7) {
		h = aj
		i = j
		goto b
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	if uint32(jz) <= 13 {
		goto tV
	}
	if uint32(jz) <= 68 {
		goto tW
	}
	if jz != 100 {
		aJ = gr
		aF = cf
		aG = al
		goto k
	}
	kI = gr
	hk = cf
	goto bd
tX:
	switch jl - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = jk
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = jk
		aF = a9
		aG = al
		goto k
	}
tY:
	if uint32(jl) <= 80 {
		goto tZ
	}
	if jl != 112 {
		aJ = jk
		aF = a9
		aG = al
		goto k
	}
t0:
	*(*int32)(unsafe.Add(a, _consts[1])) = ii
	ip = cv + 5
	if uint32(bt+32) <= uint32(ip) {
		h = aj
		i = j
		goto b
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	if uint32(jr) <= 13 {
		goto t1
	}
	if uint32(jr) <= 76 {
		goto t2
	}
	if jr != 108 {
		aJ = ii
		aF = a9
		aG = al
		goto k
	}
t3:
	*(*int32)(unsafe.Add(a, _consts[1])) = ip
	iq = cv + 6
	if uint32(bt+32) <= uint32(iq) {
		h = aj
		i = j
		goto b
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ip))))
	if uint32(js) <= 13 {
		goto t4
	}
	if uint32(js) <= 69 {
		goto t5
	}
	if js != 101 {
		aJ = ip
		aF = a9
		aG = al
		goto k
	}
t6:
	*(*int32)(unsafe.Add(a, _consts[1])) = iq
	ir = cv + 7
	if uint32(bt+32) <= uint32(ir) {
		h = aj
		i = j
		goto b
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(iq))))
	if uint32(jt) <= 13 {
		goto t7
	}
	if uint32(jt) <= 77 {
		goto t8
	}
	if jt != 109 {
		aJ = iq
		aF = a9
		aG = al
		goto k
	}
t9:
	*(*int32)(unsafe.Add(a, _consts[1])) = ir
	is = cv + 8
	if uint32(bt+32) <= uint32(is) {
		h = aj
		i = j
		goto b
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(ir))))
	if uint32(ju) <= 13 {
		goto ua
	}
	if uint32(ju) <= 69 {
		goto ub
	}
	if ju != 101 {
		aJ = ir
		aF = a9
		aG = al
		goto k
	}
uc:
	*(*int32)(unsafe.Add(a, _consts[1])) = is
	gq = cv + 9
	if uint32(bt+32) <= uint32(gq) {
		h = aj
		i = j
		goto b
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(is))))
	if uint32(jv) <= 13 {
		goto ud
	}
	if uint32(jv) <= 78 {
		goto ue
	}
	if jv != 110 {
		aJ = is
		aF = a9
		aG = al
		goto k
	}
uf:
	*(*int32)(unsafe.Add(a, _consts[1])) = gq
	if uint32(bt+32) <= uint32(cv+10) {
		h = aj
		i = j
		goto b
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	if uint32(jw) <= 13 {
		goto ug
	}
	if uint32(jw) <= 84 {
		goto uh
	}
	if jw != 116 {
		aJ = gq
		aF = a9
		aG = al
		goto k
	}
	kI = gq
	hk = a9
	goto bd
ui:
	r3 = 2
	ie = Ox
	goto bZ
gi:
	OD = nF
	bt = nD
	dq = d9
	al = ea
uj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	OE = bt + 32
	cv = OD
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fC = cv + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fC
	ba = cv + 2
	if uint32(OE) <= uint32(ba) {
		h = aj
		i = j
		goto b
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if uint32(dk) <= 68 {
		goto uk
	}
	if uint32(dk) <= 96 {
		goto ul
	}
	if 104 < uint32(dk) {
		goto um
	}
	if dk != 101 {
		goto ar
	}
un:
	*(*int32)(unsafe.Add(a, _consts[15])) = ba
	*(*int32)(unsafe.Add(a, _consts[1])) = ba
	if uint32(bt+32) <= uint32(cv+3) {
		h = aj
		i = j
		goto b
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if 13 < uint32(jg) {
		goto uo
	}
	if 9 < uint32(jg) {
		goto up
	}
	if jg != 0 {
		aJ = ba
		aF = 53
		aG = al
		goto k
	}
	dG = w
	dH = j
	dI = x
	goto z
uq:
	if nG == 91 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if nG != 13 {
		aJ = nF
		aF = d9
		aG = ea
		goto k
	}
	goto gi
ur:
	if dj == 105 {
		goto gh
	}
	if 122 < base.I32_extend8_s(dj) {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	dG = w
	dH = j
	dI = x
	goto z
gj:
	ig = da + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = ig
	*(*int32)(unsafe.Add(a, _consts[1])) = ig
	ajQ = int32(*(*uint8)(unsafe.Add(a, uint32(ig))))
	if ajQ&223 != 88 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	Oy = da + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Oy
	nH = 53
	ajR = int32(*(*uint8)(unsafe.Add(a, uint32(Oy))))
	if ajR&223 != 84 {
		hl = ig
		hm = nH
		goto R
	}
	Oz = da + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Oz
	ajS = int32(*(*uint8)(unsafe.Add(a, uint32(Oz))))
	if ajS&223 != 69 {
		hl = ig
		hm = nH
		goto R
	}
	OA = da + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = OA
	ajT = int32(*(*uint8)(unsafe.Add(a, uint32(OA))))
	if ajT&223 != 78 {
		hl = ig
		hm = nH
		goto R
	}
	OB = 6
	OC = da + OB
	*(*int32)(unsafe.Add(a, _consts[1])) = OC
	ajU = int32(*(*uint8)(unsafe.Add(a, uint32(OC))))
	if ajU&223 != 68 {
		aN = ah
		aO = w
		aM = ig
		aP = nH
		aQ = j
		aR = x
		goto l
	}
	PT = ig
	PU = OB
	PV = nH
	goto gg
us:
	if uint32(dj) <= 96 {
		goto ut
	}
	if 104 < uint32(dj) {
		goto ur
	}
	if dj != 101 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	goto gj
uu:
	if dj == 47 {
		goto ui
	}
	if uint32(dj) < 65 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if dj == 69 {
		goto gj
	}
	dG = w
	dH = j
	dI = x
	goto z
s9:
	nF = ie + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = nF
	if uint32(nD+32) <= uint32(ie+2) {
		h = aj
		i = j
		goto b
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(nF))))
	if 12 < uint32(nG) {
		goto uq
	}
	if nG == 0 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if nG == 10 {
		goto gi
	}
	aJ = nF
	aF = d9
	aG = ea
	goto k
s8:
	da = ie
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nE = da + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = nE
	if uint32(nD+32) <= uint32(da+11) {
		h = aj
		i = j
		goto b
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(nE))))
	if 69 < uint32(dj) {
		goto us
	}
	if uint32(dj) <= 32 {
		goto uv
	}
	Ox = da + 1
	if 46 < uint32(dj) {
		goto uu
	}
	if dj != 35 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	r3 = 1
	ie = Ox
	goto bZ
uv:
	if uint32(dj) <= 12 {
		goto uw
	}
	if dj == 13 {
		da = nE
		goto b0
	}
	if dj != 32 {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	da = nE
	goto b0
uw:
	if 2 <= uint32((dj-9)&255) {
		V = ah
		r = w
		W = aT
		v = d9
		X = ea
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	da = nE
	goto b0
ut:
	if 90 < uint32(dj) {
		goto tG
	}
	if dj != 73 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	goto gh
ux:
	ajV = *(*int32)(unsafe.Add(a, _consts[4]))
	az = ba
	aC = ajV
	aD = dq
	aE = al
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kx = az + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = kx
	if uint32(aC+32) <= uint32(az+2) {
		h = aj
		i = j
		goto b
	}
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	if uint32(nJ) <= 12 {
		goto uy
	}
	if nJ != 13 {
		goto uz
	}
uA:
	ON = kx
	OO = 0
uB:
	xn = OO
	OP = kx
	ij = aC
	ik = aD
	il = ON
gk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if xn == 0 {
		goto uC
	}
	fe = OP + 1
uD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fe
	if uint32(ij+32) <= uint32(fe+1) {
		h = aj
		i = j
		goto b
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	if uint32(jq) <= 13 {
		goto uE
	}
	if uint32(jq) <= 42 {
		goto uF
	}
	if jq == 47 {
		OD = fe
		bt = ij
		dq = ik
		al = il
		goto uj
	}
	az = fe
	aC = ij
	aD = ik
	aE = il
	goto j
gl:
	jk = cv + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = jk
	ii = cv + 4
	if uint32(bt+32) <= uint32(ii) {
		h = aj
		i = j
		goto b
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	if 13 < uint32(jl) {
		goto tY
	}
	if 9 < uint32(jl) {
		goto tX
	}
	if jl != 0 {
		aJ = jk
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
as:
	aJ = ba
	aF = kw
	aG = al
	goto k
gm:
	*(*int32)(unsafe.Add(a, _consts[15])) = ba
	*(*int32)(unsafe.Add(a, _consts[1])) = ba
	if uint32(bt+32) <= uint32(cv+3) {
		h = aj
		i = j
		goto b
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32(jj) <= 13 {
		goto uG
	}
	if uint32(jj) <= 77 {
		goto uH
	}
	OM = 53
	if jj == 109 {
		a9 = OM
		goto gl
	}
	kw = OM
	goto as
uo:
	if uint32(jg) <= 88 {
		goto uI
	}
	OJ = 53
	if jg != 120 {
		kw = OJ
		goto as
	}
	cf = OJ
uJ:
	jh = cv + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = jh
	ih = cv + 4
	if uint32(bt+32) <= uint32(ih) {
		h = aj
		i = j
		goto b
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	if 13 < uint32(ji) {
		goto tM
	}
	if 9 < uint32(ji) {
		goto tH
	}
	if ji != 0 {
		aJ = jh
		aF = cf
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = cf
	aQ = j
	aR = x
	goto l
up:
	OH = 53
	switch jg - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = OH
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ba
		aF = OH
		aG = al
		goto k
	}
uK:
	OG = 53
	if r4 == 13 {
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = OG
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	aJ = ba
	aF = OG
	aG = al
	goto k
uL:
	*(*int32)(unsafe.Add(a, _consts[1])) = ba
	if uint32(bt+32) <= uint32(cv+3) {
		h = aj
		i = j
		goto b
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32(nI) <= 12 {
		goto uM
	}
	if nI == 42 {
		goto ux
	}
	if nI == 13 {
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = dq
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	kw = dq
	goto as
uN:
	*(*int32)(unsafe.Add(a, _consts[1])) = ba
	if uint32(OE) <= uint32(cv+3) {
		h = aj
		i = j
		goto b
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if uint32(r5) <= 10 {
		goto uO
	}
	if r5 == 13 {
		cv = ba
		goto be
	}
	kw = dq
	goto as
ar:
	*(*int32)(unsafe.Add(a, _consts[15])) = ba
	*(*int32)(unsafe.Add(a, _consts[1])) = ba
	if uint32(bt+32) <= uint32(cv+3) {
		h = aj
		i = j
		goto b
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if 10 < uint32(r4) {
		goto uK
	}
	OF = 53
	if r4 == 10 {
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = OF
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	if r4 != 0 {
		aJ = ba
		aF = OF
		aG = al
		goto k
	}
	dG = w
	dH = j
	dI = x
	goto z
uk:
	if uint32(dk) <= 31 {
		goto uP
	}
	if uint32(dk) <= 35 {
		goto uQ
	}
	if dk == 47 {
		goto uL
	}
	if uint32(dk) < 65 {
		aJ = fC
		aF = dq
		aG = al
		goto k
	}
	goto ar
uP:
	if uint32(dk) <= 9 {
		goto uR
	}
	switch dk - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = fC
		cA = aT
		cB = bt
		cC = dq
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = fC
		aF = dq
		aG = al
		goto k
	}
uR:
	if dk == 9 {
		cv = fC
		goto be
	}
	if dk == 0 {
		V = ah
		r = w
		W = aT
		v = dq
		X = al
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	aJ = fC
	aF = dq
	aG = al
	goto k
uQ:
	switch dk - 32 {
	case 0:
		cv = fC
		goto be
	default:
		aJ = fC
		aF = dq
		aG = al
		goto k
	case 3:
		goto uN
	}
um:
	if dk == 105 {
		goto gm
	}
	if 122 < base.I32_extend8_s(dk) {
		aJ = fC
		aF = dq
		aG = al
		goto k
	}
	goto ar
ul:
	if uint32(dk) <= 73 {
		goto uS
	}
	if uint32(dk) < 91 {
		goto ar
	}
	if dk != 95 {
		aJ = fC
		aF = dq
		aG = al
		goto k
	}
	goto ar
uS:
	switch dk - 69 {
	case 0:
		goto un
	default:
		goto ar
	case 4:
		goto gm
	}
uO:
	if r5 == 10 {
		cv = ba
		goto be
	}
	if r5 == 0 {
		V = ah
		r = w
		W = aT
		v = dq
		X = al
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	aJ = ba
	aF = dq
	aG = al
	goto k
uM:
	if nI == 0 {
		V = ah
		r = w
		W = aT
		v = dq
		X = al
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if nI == 10 {
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = dq
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	aJ = ba
	aF = dq
	aG = al
	goto k
uI:
	OI = 53
	if jg != 88 {
		kw = OI
		goto as
	}
	cf = OI
	goto uJ
uG:
	if uint32(jj) <= 9 {
		goto uT
	}
	OK = 53
	switch jj - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ba
		cA = aT
		cB = bt
		cC = OK
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ba
		aF = OK
		aG = al
		goto k
	}
uT:
	if jj != 0 {
		aJ = ba
		aF = 53
		aG = al
		goto k
	}
	dG = w
	dH = j
	dI = x
	goto z
uH:
	OL = 53
	if jj != 77 {
		kw = OL
		goto as
	}
	a9 = OL
	goto gl
uz:
	if nJ != 42 {
		az = kx
		goto j
	}
	ON = aE
	OO = 1
	goto uB
uy:
	if nJ == 10 {
		goto uA
	}
	if nJ == 0 {
		V = ah
		r = w
		W = aT
		v = aD
		X = aE
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = kx
	goto j
uC:
	OQ = ij + 32
	ay = ik
	l = il
n:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eb = l + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = eb
	bo = l + 2
	if uint32(OQ) <= uint32(bo) {
		h = aj
		i = j
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if uint32(cV) <= 64 {
		goto uU
	}
	if uint32(cV) <= 95 {
		goto uV
	}
	if 104 < uint32(cV) {
		goto uW
	}
	if cV == 96 {
		bp = eb
		bq = ay
		br = l
		goto m
	}
	if cV != 101 {
		goto aP
	}
uX:
	*(*int32)(unsafe.Add(a, _consts[15])) = bo
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	ky = l + 3
	OR = *(*int32)(unsafe.Add(a, _consts[4]))
	nK = OR + 32
	if uint32(nK) <= uint32(ky) {
		h = aj
		i = j
		goto b
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if 87 < uint32(r6) {
		goto uY
	}
	OS = 53
	if r6 == 42 {
		xo = OS
		goto b1
	}
	if r6 != 0 {
		bp = bo
		bq = OS
		br = l
		goto m
	}
	dG = w
	dH = j
	dI = x
	goto z
gn:
	az = aL
	aC = aI
	aD = PA
	aE = PB
	goto j
aa:
	az = io
	aC = aI
	aD = 53
	aE = io
	goto j
aQ:
	az = nS
	aC = aI
	aD = 53
	aE = nT
	goto j
x:
	xn = 1
	OP = dd
	ij = aI
	ik = de
	il = df
	goto gk
uZ:
	if nR != 42 {
		az = fd
		aC = aI
		aD = xC
		aE = fd
		goto j
	}
	dd = fd
	de = xC
	df = fd
	goto x
b2:
	eC = nQ + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = eC
	fd = nQ + 2
	if uint32(OQ) <= uint32(fd) {
		h = aj
		i = j
		goto b
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if uint32(hj) <= 41 {
		goto u0
	}
	if uint32(hj) <= 83 {
		goto u1
	}
	if hj != 115 {
		io = eC
		goto aa
	}
u2:
	*(*int32)(unsafe.Add(a, _consts[15])) = fd
	*(*int32)(unsafe.Add(a, _consts[1])) = fd
	if uint32(db) <= uint32(nQ+3) {
		h = aj
		i = j
		goto b
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(fd))))
	if uint32(nR) <= 12 {
		goto u3
	}
	xC = 94
	if nR == 13 {
		ay = xC
		l = fd
		goto n
	}
	goto uZ
gp:
	*(*int32)(unsafe.Add(a, _consts[1])) = dF
	fc = cw + 4
	if uint32(db) <= uint32(fc) {
		h = aj
		i = j
		goto b
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if uint32(hf) <= 41 {
		goto u4
	}
	if uint32(hf) <= 84 {
		goto u5
	}
	if hf != 116 {
		io = dF
		goto aa
	}
u6:
	*(*int32)(unsafe.Add(a, _consts[1])) = fc
	dc = cw + 5
	if uint32(db) <= uint32(dc) {
		h = aj
		i = j
		goto b
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if uint32(hg) <= 41 {
		goto u7
	}
	if uint32(hg) <= 69 {
		goto u8
	}
	if hg != 101 {
		nS = fc
		nT = dc
		goto aQ
	}
u9:
	*(*int32)(unsafe.Add(a, _consts[1])) = dc
	el = cw + 6
	if uint32(db) <= uint32(el) {
		h = aj
		i = j
		goto b
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if uint32(hh) <= 41 {
		goto va
	}
	if uint32(hh) <= 78 {
		goto vb
	}
	if hh != 110 {
		io = dc
		goto aa
	}
vc:
	*(*int32)(unsafe.Add(a, _consts[1])) = el
	if uint32(db) <= uint32(cw+7) {
		h = aj
		i = j
		goto b
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	if uint32(hi) <= 41 {
		goto vd
	}
	if uint32(hi) <= 68 {
		goto ve
	}
	if hi != 100 {
		nS = el
		nT = dc
		goto aQ
	}
	nQ = el
	goto b2
gq:
	PA = 53
	PB = Po
	goto gn
gr:
	*(*int32)(unsafe.Add(a, _consts[15])) = aL
	*(*int32)(unsafe.Add(a, _consts[1])) = aL
	dF = cw + 3
	if uint32(db) <= uint32(dF) {
		h = aj
		i = j
		goto b
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32(he) <= 41 {
		goto vf
	}
	if uint32(he) <= 88 {
		goto vg
	}
	if he == 120 {
		goto gp
	}
	Po = dF
	goto gq
A:
	PF = 1
	PG = dN
	sq = dO
	sr = l
	goto tb
vh:
	*(*int32)(unsafe.Add(a, _consts[1])) = im
	if uint32(OW) <= uint32(l+4) {
		h = aj
		i = j
		goto b
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	if 42 < uint32(sm) {
		goto vi
	}
	if sm == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if sm != 42 {
		bp = im
		bq = ay
		br = l
		goto m
	}
	dN = im
	dO = ay
	goto A
gs:
	nP = sk + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = nP
	kH = sk + 2
	Pi = Ph + 32
	if uint32(Pi) <= uint32(kH) {
		h = aj
		i = j
		goto b
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(nP))))
	if uint32(sl) <= 82 {
		goto vj
	}
	if sl&223 != 83 {
		bp = nP
		bq = nO
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = kH
	*(*int32)(unsafe.Add(a, _consts[1])) = kH
	if uint32(Pi) <= uint32(sk+3) {
		h = aj
		i = j
		goto b
	}
	Pj = 94
	Pk = int32(*(*uint8)(unsafe.Add(a, uint32(kH))))
	if Pk == 42 {
		goto vk
	}
	if Pk == 0 {
		o4 = ah
		o5 = w
		o6 = j
		o7 = x
		goto aA
	}
	bp = kH
	bq = Pj
	br = l
	goto m
vl:
	if r8&223 != 84 {
		bp = ky
		bq = dr
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kz
	kG = l + 5
	if uint32(nK) <= uint32(kG) {
		h = aj
		i = j
		goto b
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(kz))))
	if uint32(sh) <= 68 {
		goto vm
	}
	if sh&223 != 69 {
		goto vn
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kG
	jp = l + 6
	if uint32(nK) <= uint32(jp) {
		h = aj
		i = j
		goto b
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(kG))))
	if uint32(si) <= 77 {
		goto vo
	}
	if si&223 != 78 {
		bp = kG
		bq = dr
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jp
	if uint32(nK) <= uint32(l+7) {
		h = aj
		i = j
		goto b
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(jp))))
	if uint32(sj) <= 67 {
		goto vp
	}
	if sj&223 != 68 {
		bp = jp
		bq = dr
		br = l
		goto m
	}
	sk = jp
	Ph = OR
	nO = dr
	goto gs
vq:
	if sa&223 != 80 {
		bp = kA
		bq = bT
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kB
	kC = l + 5
	if uint32(in) <= uint32(kC) {
		h = aj
		i = j
		goto b
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	if uint32(sb) <= 75 {
		goto vr
	}
	if sb&223 != 76 {
		goto vs
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kC
	kD = l + 6
	if uint32(in) <= uint32(kD) {
		h = aj
		i = j
		goto b
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	if uint32(sc) <= 68 {
		goto vt
	}
	if sc&223 != 69 {
		bp = kC
		bq = bT
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kD
	kE = l + 7
	if uint32(in) <= uint32(kE) {
		h = aj
		i = j
		goto b
	}
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(kD))))
	if uint32(sd) <= 76 {
		goto vu
	}
	if sd&223 != 77 {
		goto vv
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kE
	kF = l + 8
	if uint32(in) <= uint32(kF) {
		h = aj
		i = j
		goto b
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(kE))))
	if uint32(se) <= 68 {
		goto vw
	}
	if se&223 != 69 {
		bp = kE
		bq = bT
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kF
	jo = l + 9
	if uint32(in) <= uint32(jo) {
		h = aj
		i = j
		goto b
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(kF))))
	if uint32(sf) <= 77 {
		goto vx
	}
	if sf&223 != 78 {
		goto vy
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jo
	if uint32(in) <= uint32(l+10) {
		h = aj
		i = j
		goto b
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(jo))))
	if uint32(sg) <= 83 {
		goto vz
	}
	if sg&223 != 84 {
		bp = jo
		bq = bT
		br = l
		goto m
	}
	sk = jo
	Ph = OX
	nO = bT
	goto gs
vA:
	cw = bo
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ek = cw + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = ek
	aL = cw + 2
	if uint32(db) <= uint32(aL) {
		h = aj
		i = j
		goto b
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if uint32(c5) <= 64 {
		goto vB
	}
	if uint32(c5) <= 95 {
		goto vC
	}
	if uint32(c5) <= 104 {
		goto vD
	}
	if c5 == 105 {
		goto gt
	}
	if 122 < base.I32_extend8_s(c5) {
		az = ek
		aC = aI
		aD = ay
		aE = l
		goto j
	}
bf:
	*(*int32)(unsafe.Add(a, _consts[15])) = aL
	*(*int32)(unsafe.Add(a, _consts[1])) = aL
	if uint32(db) <= uint32(cw+3) {
		h = aj
		i = j
		goto b
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if 12 < uint32(nL) {
		goto vE
	}
	OZ = 53
	if nL == 10 {
		ay = OZ
		l = aL
		goto n
	}
	if nL == 0 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	az = aL
	aC = aI
	aD = OZ
	aE = aL
	goto j
vF:
	bT = 53
	if r9&223 != 77 {
		xD = bo
		xE = bT
		xF = l
		goto f3
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = kA
	kB = l + 4
	if uint32(in) <= uint32(kB) {
		h = aj
		i = j
		goto b
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(kA))))
	if 79 < uint32(sa) {
		goto vq
	}
	if sa == 42 {
		dN = kA
		dO = bT
		goto A
	}
	if sa != 0 {
		bp = kA
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
vG:
	if r9 != 0 {
		bp = bo
		bq = OY
		br = l
		goto m
	}
	dG = w
	dH = j
	dI = x
	goto z
b1:
	dN = bo
	dO = xo
	goto A
gu:
	*(*int32)(unsafe.Add(a, _consts[15])) = bo
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	kA = l + 3
	OX = *(*int32)(unsafe.Add(a, _consts[4]))
	in = OX + 32
	if uint32(in) <= uint32(kA) {
		h = aj
		i = j
		goto b
	}
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if 76 < uint32(r9) {
		goto vF
	}
	OY = 53
	if r9 != 42 {
		goto vG
	}
	xo = OY
	goto b1
uY:
	dr = 53
	if r6&223 != 88 {
		xD = bo
		xE = dr
		xF = l
		goto f3
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = ky
	kz = l + 4
	if uint32(nK) <= uint32(kz) {
		h = aj
		i = j
		goto b
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	if 83 < uint32(r8) {
		goto vl
	}
	if r8 == 42 {
		dN = ky
		dO = dr
		goto A
	}
	if r8 != 0 {
		bp = ky
		bq = dr
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = dr
	aQ = j
	aR = x
	goto l
vH:
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	im = l + 3
	OV = *(*int32)(unsafe.Add(a, _consts[4]))
	OW = OV + 32
	if uint32(OW) <= uint32(im) {
		h = aj
		i = j
		goto b
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if uint32(r7) <= 42 {
		goto vI
	}
	if r7 != 47 {
		bp = bo
		bq = ay
		br = l
		goto m
	}
	az = bo
	aC = OV
	aD = ay
	aE = l
	goto j
vJ:
	if uint32(jm) <= 42 {
		goto vK
	}
	if jm == 91 {
		bp = bo
		bq = ay
		br = l
		goto m
	}
	az = bo
	aC = aI
	aD = ay
	aE = l
	goto j
vL:
	switch jm - 10 {
	case 0, 3:
		goto vA
	default:
		az = bo
		aC = aI
		aD = ay
		aE = l
		goto j
	}
uU:
	if uint32(cV) <= 32 {
		goto vM
	}
	if uint32(cV) <= 41 {
		goto vN
	}
	if cV == 47 {
		goto vH
	}
	if cV != 42 {
		bp = eb
		bq = ay
		br = l
		goto m
	}
	dN = eb
	dO = ay
	goto A
vM:
	if uint32(cV) <= 10 {
		goto vO
	}
	if cV == 13 {
		l = eb
		goto n
	}
	if cV != 32 {
		bp = eb
		bq = ay
		br = eb
		goto m
	}
	l = eb
	goto n
vO:
	if cV == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if uint32(cV) < 9 {
		bp = eb
		bq = ay
		br = eb
		goto m
	}
	l = eb
	goto n
vN:
	if cV != 35 {
		bp = eb
		bq = ay
		br = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	db = aI + 32
	if uint32(db) <= uint32(l+3) {
		h = aj
		i = j
		goto b
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if 13 < uint32(jm) {
		goto vJ
	}
	if 9 < uint32(jm) {
		goto vL
	}
	if jm == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = bo
	aC = aI
	aD = ay
	aE = l
	goto j
aP:
	*(*int32)(unsafe.Add(a, _consts[15])) = bo
	*(*int32)(unsafe.Add(a, _consts[1])) = bo
	ajW = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(ajW+32) <= uint32(l+3) {
		h = aj
		i = j
		goto b
	}
	OT = 53
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if OU == 42 {
		xo = OT
		goto b1
	}
	if OU != 0 {
		bp = bo
		bq = OT
		br = l
		goto m
	}
	dG = w
	dH = j
	dI = x
	goto z
uW:
	if cV == 105 {
		goto gu
	}
	if 122 < base.I32_extend8_s(cV) {
		bp = eb
		bq = ay
		br = l
		goto m
	}
	goto aP
uV:
	if uint32(cV) <= 72 {
		goto vP
	}
	if cV == 73 {
		goto gu
	}
	if uint32(cV) < 91 {
		goto aP
	}
	if cV != 95 {
		bp = eb
		bq = ay
		br = l
		goto m
	}
	goto aP
vP:
	if cV == 69 {
		goto uX
	}
	goto aP
vK:
	if jm != 42 {
		az = bo
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	dd = bo
	de = ay
	df = l
	goto x
vI:
	if r7 == 42 {
		goto vh
	}
	if r7 == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	bp = bo
	bq = ay
	br = l
	goto m
vQ:
	if uint32(g7) <= 80 {
		goto vR
	}
	if g7 != 112 {
		io = dC
		goto aa
	}
vS:
	*(*int32)(unsafe.Add(a, _consts[1])) = e9
	dD = cw + 5
	if uint32(db) <= uint32(dD) {
		h = aj
		i = j
		goto b
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(e9))))
	if uint32(g8) <= 41 {
		goto vT
	}
	if uint32(g8) <= 76 {
		goto vU
	}
	if g8 != 108 {
		nS = e9
		nT = dD
		goto aQ
	}
vV:
	*(*int32)(unsafe.Add(a, _consts[1])) = dD
	fa = cw + 6
	if uint32(db) <= uint32(fa) {
		h = aj
		i = j
		goto b
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if uint32(g9) <= 41 {
		goto vW
	}
	if uint32(g9) <= 69 {
		goto vX
	}
	if g9 != 101 {
		io = dD
		goto aa
	}
vY:
	*(*int32)(unsafe.Add(a, _consts[1])) = fa
	dE = cw + 7
	if uint32(db) <= uint32(dE) {
		h = aj
		i = j
		goto b
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if uint32(ha) <= 41 {
		goto vZ
	}
	if uint32(ha) <= 77 {
		goto v0
	}
	if ha != 109 {
		nS = fa
		nT = dE
		goto aQ
	}
v1:
	*(*int32)(unsafe.Add(a, _consts[1])) = dE
	fb = cw + 8
	if uint32(db) <= uint32(fb) {
		h = aj
		i = j
		goto b
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if uint32(hb) <= 41 {
		goto v2
	}
	if uint32(hb) <= 69 {
		goto v3
	}
	if hb != 101 {
		io = dE
		goto aa
	}
v4:
	*(*int32)(unsafe.Add(a, _consts[1])) = fb
	ds = cw + 9
	if uint32(db) <= uint32(ds) {
		h = aj
		i = j
		goto b
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if uint32(hc) <= 41 {
		goto v5
	}
	if uint32(hc) <= 78 {
		goto v6
	}
	if hc != 110 {
		nS = fb
		nT = ds
		goto aQ
	}
v7:
	*(*int32)(unsafe.Add(a, _consts[1])) = ds
	if uint32(db) <= uint32(cw+10) {
		h = aj
		i = j
		goto b
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if uint32(hd) <= 41 {
		goto v8
	}
	if uint32(hd) <= 84 {
		goto v9
	}
	if hd != 116 {
		io = ds
		goto aa
	}
wa:
	nQ = ds
	goto b2
wb:
	O3 = 53
	if g7 != 13 {
		az = dC
		aC = aI
		aD = O3
		aE = dC
		goto j
	}
	ay = O3
	l = dC
	goto n
wc:
	if jn != 42 {
		az = fD
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	dd = fD
	de = ay
	df = l
	goto x
wd:
	*(*int32)(unsafe.Add(a, _consts[1])) = fD
	if uint32(db) <= uint32(cw+4) {
		h = aj
		i = j
		goto b
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if uint32(jn) <= 13 {
		goto we
	}
	if 42 < uint32(jn) {
		goto wf
	}
	goto wc
gt:
	*(*int32)(unsafe.Add(a, _consts[15])) = aL
	*(*int32)(unsafe.Add(a, _consts[1])) = aL
	dC = cw + 3
	if uint32(db) <= uint32(dC) {
		h = aj
		i = j
		goto b
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32(g6) <= 41 {
		goto wg
	}
	if uint32(g6) <= 77 {
		goto wh
	}
	if g6 != 109 {
		Po = dC
		goto gq
	}
wi:
	*(*int32)(unsafe.Add(a, _consts[1])) = dC
	e9 = cw + 4
	if uint32(db) <= uint32(e9) {
		h = aj
		i = j
		goto b
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if 41 < uint32(g7) {
		goto vQ
	}
	if 10 < uint32(g7) {
		goto wb
	}
	xq = 53
	if g7 == 10 {
		ay = xq
		l = dC
		goto n
	}
	if g7 != 0 {
		az = dC
		aC = aI
		aD = xq
		aE = dC
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xq
	aQ = j
	aR = x
	goto l
vE:
	xp = 53
	if nL == 13 {
		ay = xp
		l = aL
		goto n
	}
	if nL != 42 {
		az = aL
		aC = aI
		aD = xp
		aE = aL
		goto j
	}
	dd = aL
	de = xp
	df = aL
	goto x
wj:
	*(*int32)(unsafe.Add(a, _consts[1])) = aL
	fD = cw + 3
	if uint32(db) <= uint32(fD) {
		h = aj
		i = j
		goto b
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32(nN) <= 12 {
		goto wk
	}
	if nN == 42 {
		goto wd
	}
	if nN != 13 {
		az = aL
		aC = aI
		aD = ay
		aE = aL
		goto j
	}
	l = aL
	goto n
wl:
	*(*int32)(unsafe.Add(a, _consts[1])) = aL
	if uint32(db) <= uint32(cw+3) {
		h = aj
		i = j
		goto b
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32(nM) <= 12 {
		goto wm
	}
	if nM == 13 {
		cw = aL
		goto aR
	}
	if nM != 42 {
		az = aL
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	dd = aL
	de = ay
	df = l
	goto x
vB:
	if uint32(c5) <= 31 {
		goto wn
	}
	if uint32(c5) <= 41 {
		goto wo
	}
	if c5 == 47 {
		goto wj
	}
	if c5 != 42 {
		az = ek
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	dd = ek
	de = ay
	df = l
	goto x
wn:
	if uint32(c5) <= 9 {
		goto wp
	}
	switch c5 - 10 {
	case 0, 3:
		l = ek
		goto n
	default:
		az = ek
		aC = aI
		aD = ay
		aE = ek
		goto j
	}
wp:
	if c5 == 9 {
		cw = ek
		goto aR
	}
	if c5 == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = ek
	aC = aI
	aD = ay
	aE = l
	goto j
wo:
	switch c5 - 32 {
	case 0:
		cw = ek
		goto aR
	default:
		az = ek
		aC = aI
		aD = ay
		aE = l
		goto j
	case 3:
		goto wl
	}
vC:
	if uint32(c5) <= 72 {
		goto wq
	}
	if c5 == 73 {
		goto gt
	}
	if uint32(c5) < 91 {
		goto bf
	}
	if c5 != 95 {
		az = ek
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	goto bf
wq:
	if c5 != 69 {
		goto bf
	}
	goto gr
vD:
	if c5 == 101 {
		goto gr
	}
	if c5 == 96 {
		az = ek
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	goto bf
wm:
	if nM == 10 {
		cw = aL
		goto aR
	}
	if nM == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = aL
	aC = aI
	aD = ay
	aE = l
	goto j
wk:
	if nN == 10 {
		l = aL
		goto n
	}
	if nN == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = aL
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = aL
	aC = aI
	aD = ay
	aE = aL
	goto j
wg:
	if uint32(g6) <= 10 {
		goto wr
	}
	O1 = 53
	if g6 != 13 {
		az = aL
		aC = aI
		aD = O1
		aE = aL
		goto j
	}
	ay = O1
	l = aL
	goto n
wr:
	O0 = 53
	if g6 == 10 {
		ay = O0
		l = aL
		goto n
	}
	if g6 == 0 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	az = aL
	aC = aI
	aD = O0
	aE = aL
	goto j
wh:
	if g6 == 77 {
		goto wi
	}
	O2 = 53
	if g6 != 42 {
		az = aL
		aC = aI
		aD = O2
		aE = dC
		goto j
	}
	dd = aL
	de = O2
	df = dC
	goto x
we:
	if uint32(jn) <= 9 {
		goto ws
	}
	switch jn - 10 {
	case 0, 3:
		l = fD
		goto n
	default:
		az = fD
		aC = aI
		aD = ay
		aE = fD
		goto j
	}
ws:
	if jn == 0 {
		V = ah
		r = w
		W = aT
		v = ay
		X = l
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = fD
	aC = aI
	aD = ay
	aE = l
	goto j
wf:
	if jn != 47 {
		az = fD
		aC = aI
		aD = ay
		aE = l
		goto j
	}
	cw = fD
	goto aR
vR:
	if g7 == 80 {
		goto vS
	}
	O4 = 53
	if g7 != 42 {
		az = dC
		aC = aI
		aD = O4
		aE = dC
		goto j
	}
	dd = dC
	de = O4
	df = dC
	goto x
vT:
	if uint32(g8) <= 10 {
		goto wt
	}
	O5 = 53
	if g8 != 13 {
		az = e9
		aC = aI
		aD = O5
		aE = e9
		goto j
	}
	ay = O5
	l = e9
	goto n
wt:
	xr = 53
	if g8 == 10 {
		ay = xr
		l = e9
		goto n
	}
	if g8 != 0 {
		az = e9
		aC = aI
		aD = xr
		aE = e9
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xr
	aQ = j
	aR = x
	goto l
vU:
	if g8 == 76 {
		goto vV
	}
	O6 = 53
	if g8 != 42 {
		az = e9
		aC = aI
		aD = O6
		aE = dD
		goto j
	}
	dd = e9
	de = O6
	df = dD
	goto x
vW:
	if uint32(g9) <= 10 {
		goto wu
	}
	O7 = 53
	if g9 != 13 {
		az = dD
		aC = aI
		aD = O7
		aE = dD
		goto j
	}
	ay = O7
	l = dD
	goto n
wu:
	xs = 53
	if g9 == 10 {
		ay = xs
		l = dD
		goto n
	}
	if g9 != 0 {
		az = dD
		aC = aI
		aD = xs
		aE = dD
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xs
	aQ = j
	aR = x
	goto l
vX:
	if g9 == 69 {
		goto vY
	}
	O8 = 53
	if g9 != 42 {
		az = dD
		aC = aI
		aD = O8
		aE = dD
		goto j
	}
	dd = dD
	de = O8
	df = dD
	goto x
vZ:
	if uint32(ha) <= 10 {
		goto wv
	}
	O9 = 53
	if ha != 13 {
		az = fa
		aC = aI
		aD = O9
		aE = fa
		goto j
	}
	ay = O9
	l = fa
	goto n
wv:
	xt = 53
	if ha == 10 {
		ay = xt
		l = fa
		goto n
	}
	if ha != 0 {
		az = fa
		aC = aI
		aD = xt
		aE = fa
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xt
	aQ = j
	aR = x
	goto l
v0:
	if ha == 77 {
		goto v1
	}
	Pa = 53
	if ha != 42 {
		az = fa
		aC = aI
		aD = Pa
		aE = dE
		goto j
	}
	dd = fa
	de = Pa
	df = dE
	goto x
v2:
	if uint32(hb) <= 10 {
		goto ww
	}
	Pb = 53
	if hb != 13 {
		az = dE
		aC = aI
		aD = Pb
		aE = dE
		goto j
	}
	ay = Pb
	l = dE
	goto n
ww:
	xu = 53
	if hb == 10 {
		ay = xu
		l = dE
		goto n
	}
	if hb != 0 {
		az = dE
		aC = aI
		aD = xu
		aE = dE
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xu
	aQ = j
	aR = x
	goto l
v3:
	if hb == 69 {
		goto v4
	}
	Pc = 53
	if hb != 42 {
		az = dE
		aC = aI
		aD = Pc
		aE = dE
		goto j
	}
	dd = dE
	de = Pc
	df = dE
	goto x
v5:
	if uint32(hc) <= 10 {
		goto wx
	}
	Pd = 53
	if hc != 13 {
		az = fb
		aC = aI
		aD = Pd
		aE = fb
		goto j
	}
	ay = Pd
	l = fb
	goto n
wx:
	xv = 53
	if hc == 10 {
		ay = xv
		l = fb
		goto n
	}
	if hc != 0 {
		az = fb
		aC = aI
		aD = xv
		aE = fb
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xv
	aQ = j
	aR = x
	goto l
v6:
	if hc == 78 {
		goto v7
	}
	Pe = 53
	if hc != 42 {
		az = fb
		aC = aI
		aD = Pe
		aE = ds
		goto j
	}
	dd = fb
	de = Pe
	df = ds
	goto x
v8:
	if uint32(hd) <= 10 {
		goto wy
	}
	Pf = 53
	if hd != 13 {
		az = ds
		aC = aI
		aD = Pf
		aE = ds
		goto j
	}
	ay = Pf
	l = ds
	goto n
wy:
	xw = 53
	if hd == 10 {
		ay = xw
		l = ds
		goto n
	}
	if hd != 0 {
		az = ds
		aC = aI
		aD = xw
		aE = ds
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xw
	aQ = j
	aR = x
	goto l
v9:
	if hd == 84 {
		goto wa
	}
	Pg = 53
	if hd != 42 {
		az = ds
		aC = aI
		aD = Pg
		aE = ds
		goto j
	}
	dd = ds
	de = Pg
	df = ds
	goto x
vr:
	if sb == 42 {
		goto wz
	}
	if sb != 0 {
		bp = kB
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
wz:
	dN = kB
	dO = bT
	goto A
vs:
	bp = kB
	bq = bT
	br = l
	goto m
vt:
	if sc == 42 {
		dN = kC
		dO = bT
		goto A
	}
	if sc != 0 {
		bp = kC
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
vu:
	if sd == 42 {
		goto wA
	}
	if sd != 0 {
		bp = kD
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
wA:
	dN = kD
	dO = bT
	goto A
vv:
	bp = kD
	bq = bT
	br = l
	goto m
vw:
	if se == 42 {
		dN = kE
		dO = bT
		goto A
	}
	if se != 0 {
		bp = kE
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
vx:
	if sf == 42 {
		goto wB
	}
	if sf != 0 {
		bp = kF
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
wB:
	dN = kF
	dO = bT
	goto A
vy:
	bp = kF
	bq = bT
	br = l
	goto m
vz:
	if sg == 42 {
		dN = jo
		dO = bT
		goto A
	}
	if sg != 0 {
		bp = jo
		bq = bT
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = bT
	aQ = j
	aR = x
	goto l
vm:
	if sh == 42 {
		goto wC
	}
	if sh != 0 {
		bp = kz
		bq = dr
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = dr
	aQ = j
	aR = x
	goto l
wC:
	dN = kz
	dO = dr
	goto A
vn:
	bp = kz
	bq = dr
	br = l
	goto m
vo:
	if si == 42 {
		dN = kG
		dO = dr
		goto A
	}
	if si != 0 {
		bp = kG
		bq = dr
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = dr
	aQ = j
	aR = x
	goto l
vp:
	if sj == 42 {
		goto wD
	}
	if sj != 0 {
		bp = jp
		bq = dr
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = dr
	aQ = j
	aR = x
	goto l
wD:
	dN = jp
	dO = dr
	goto A
vj:
	if sl == 42 {
		dN = nP
		dO = nO
		goto A
	}
	if sl != 0 {
		bp = nP
		bq = nO
		br = l
		goto m
	}
	aN = ah
	aO = w
	aM = bo
	aP = nO
	aQ = j
	aR = x
	goto l
vk:
	dN = kH
	dO = Pj
	goto A
vi:
	if sm != 47 {
		bp = im
		bq = ay
		br = im
		goto m
	}
	l = im
	goto n
vf:
	if uint32(he) <= 10 {
		goto wE
	}
	Pm = 53
	if he == 13 {
		ay = Pm
		l = aL
		goto n
	}
	PA = Pm
	PB = aL
	goto gn
wE:
	Pl = 53
	if he == 10 {
		ay = Pl
		l = aL
		goto n
	}
	if he == 0 {
		dG = w
		dH = j
		dI = x
		goto z
	}
	az = aL
	aC = aI
	aD = Pl
	aE = aL
	goto j
vg:
	if he == 88 {
		goto gp
	}
	Pn = 53
	if he != 42 {
		az = aL
		aC = aI
		aD = Pn
		aE = dF
		goto j
	}
	dd = aL
	de = Pn
	df = dF
	goto x
u4:
	if uint32(hf) <= 10 {
		goto wF
	}
	Pp = 53
	if hf != 13 {
		az = dF
		aC = aI
		aD = Pp
		aE = dF
		goto j
	}
	ay = Pp
	l = dF
	goto n
wF:
	xx = 53
	if hf == 10 {
		ay = xx
		l = dF
		goto n
	}
	if hf != 0 {
		az = dF
		aC = aI
		aD = xx
		aE = dF
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xx
	aQ = j
	aR = x
	goto l
u5:
	if hf == 84 {
		goto u6
	}
	Pq = 53
	if hf != 42 {
		az = dF
		aC = aI
		aD = Pq
		aE = dF
		goto j
	}
	dd = dF
	de = Pq
	df = dF
	goto x
u7:
	if uint32(hg) <= 10 {
		goto wG
	}
	Pr = 53
	if hg != 13 {
		az = fc
		aC = aI
		aD = Pr
		aE = fc
		goto j
	}
	ay = Pr
	l = fc
	goto n
wG:
	xy = 53
	if hg == 10 {
		ay = xy
		l = fc
		goto n
	}
	if hg != 0 {
		az = fc
		aC = aI
		aD = xy
		aE = fc
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xy
	aQ = j
	aR = x
	goto l
u8:
	if hg == 69 {
		goto u9
	}
	Ps = 53
	if hg != 42 {
		az = fc
		aC = aI
		aD = Ps
		aE = dc
		goto j
	}
	dd = fc
	de = Ps
	df = dc
	goto x
va:
	if uint32(hh) <= 10 {
		goto wH
	}
	Pt = 53
	if hh != 13 {
		az = dc
		aC = aI
		aD = Pt
		aE = dc
		goto j
	}
	ay = Pt
	l = dc
	goto n
wH:
	xz = 53
	if hh == 10 {
		ay = xz
		l = dc
		goto n
	}
	if hh != 0 {
		az = dc
		aC = aI
		aD = xz
		aE = dc
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xz
	aQ = j
	aR = x
	goto l
vb:
	if hh == 78 {
		goto vc
	}
	Pu = 53
	if hh != 42 {
		az = dc
		aC = aI
		aD = Pu
		aE = dc
		goto j
	}
	dd = dc
	de = Pu
	df = dc
	goto x
vd:
	if uint32(hi) <= 10 {
		goto wI
	}
	Pv = 53
	if hi != 13 {
		az = el
		aC = aI
		aD = Pv
		aE = el
		goto j
	}
	ay = Pv
	l = el
	goto n
wI:
	xA = 53
	if hi == 10 {
		ay = xA
		l = el
		goto n
	}
	if hi != 0 {
		az = el
		aC = aI
		aD = xA
		aE = el
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xA
	aQ = j
	aR = x
	goto l
ve:
	if hi == 68 {
		nQ = el
		goto b2
	}
	Pw = 53
	if hi != 42 {
		az = el
		aC = aI
		aD = Pw
		aE = dc
		goto j
	}
	dd = el
	de = Pw
	df = dc
	goto x
u0:
	if uint32(hj) <= 10 {
		goto wJ
	}
	Px = 53
	if hj != 13 {
		az = eC
		aC = aI
		aD = Px
		aE = eC
		goto j
	}
	ay = Px
	l = eC
	goto n
wJ:
	xB = 53
	if hj == 10 {
		ay = xB
		l = eC
		goto n
	}
	if hj != 0 {
		az = eC
		aC = aI
		aD = xB
		aE = eC
		goto j
	}
	aN = ah
	aO = w
	aM = aL
	aP = xB
	aQ = j
	aR = x
	goto l
u1:
	if hj == 83 {
		goto u2
	}
	Py = 53
	if hj != 42 {
		az = eC
		aC = aI
		aD = Py
		aE = eC
		goto j
	}
	dd = eC
	de = Py
	df = eC
	goto x
u3:
	Pz = 94
	if nR == 10 {
		ay = Pz
		l = fd
		goto n
	}
	if nR == 0 {
		o4 = ah
		o5 = w
		o6 = j
		o7 = x
		goto aA
	}
	az = fd
	aC = aI
	aD = Pz
	aE = fd
	goto j
wK:
	xn = 0
	il = fe
	goto gk
uE:
	if uint32(jq) <= 9 {
		goto wL
	}
	switch jq - 10 {
	case 0, 3:
		goto wK
	default:
		az = fe
		aC = ij
		aD = ik
		aE = fe
		goto j
	}
wL:
	if jq == 0 {
		V = ah
		r = w
		W = aT
		v = ik
		X = il
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	az = fe
	aC = ij
	aD = ik
	aE = il
	goto j
uF:
	if jq != 42 {
		az = fe
		aC = ij
		aD = ik
		aE = il
		goto j
	}
	fe = fe + 1
	goto uD
tZ:
	if jl != 80 {
		aJ = jk
		aF = a9
		aG = al
		goto k
	}
	goto t0
t1:
	if uint32(jr) <= 9 {
		goto wM
	}
	switch jr - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ii
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ii
		aF = a9
		aG = al
		goto k
	}
wM:
	if jr != 0 {
		aJ = ii
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
t2:
	if jr != 76 {
		aJ = ii
		aF = a9
		aG = al
		goto k
	}
	goto t3
t4:
	if uint32(js) <= 9 {
		goto wN
	}
	switch js - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ip
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ip
		aF = a9
		aG = al
		goto k
	}
wN:
	if js != 0 {
		aJ = ip
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
t5:
	if js != 69 {
		aJ = ip
		aF = a9
		aG = al
		goto k
	}
	goto t6
t7:
	if uint32(jt) <= 9 {
		goto wO
	}
	switch jt - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = iq
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = iq
		aF = a9
		aG = al
		goto k
	}
wO:
	if jt != 0 {
		aJ = iq
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
t8:
	if jt != 77 {
		aJ = iq
		aF = a9
		aG = al
		goto k
	}
	goto t9
ua:
	if uint32(ju) <= 9 {
		goto wP
	}
	switch ju - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ir
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ir
		aF = a9
		aG = al
		goto k
	}
wP:
	if ju != 0 {
		aJ = ir
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
ub:
	if ju != 69 {
		aJ = ir
		aF = a9
		aG = al
		goto k
	}
	goto uc
ud:
	if uint32(jv) <= 9 {
		goto wQ
	}
	switch jv - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = is
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = is
		aF = a9
		aG = al
		goto k
	}
wQ:
	if jv != 0 {
		aJ = is
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
ue:
	if jv != 78 {
		aJ = is
		aF = a9
		aG = al
		goto k
	}
	goto uf
ug:
	if uint32(jw) <= 9 {
		goto wR
	}
	switch jw - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = gq
		cA = aT
		cB = bt
		cC = a9
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = gq
		aF = a9
		aG = al
		goto k
	}
wR:
	if jw != 0 {
		aJ = gq
		aF = a9
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = a9
	aQ = j
	aR = x
	goto l
uh:
	if jw != 84 {
		aJ = gq
		aF = a9
		aG = al
		goto k
	}
	kI = gq
	hk = a9
	goto bd
tN:
	if ji != 84 {
		aJ = jh
		aF = cf
		aG = al
		goto k
	}
	goto tO
tP:
	if uint32(jx) <= 9 {
		goto wS
	}
	switch jx - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = ih
		cA = aT
		cB = bt
		cC = cf
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = ih
		aF = cf
		aG = al
		goto k
	}
wS:
	if jx != 0 {
		aJ = ih
		aF = cf
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = cf
	aQ = j
	aR = x
	goto l
tQ:
	if jx != 69 {
		aJ = ih
		aF = cf
		aG = al
		goto k
	}
	goto tR
tS:
	if uint32(jy) <= 9 {
		goto wT
	}
	switch jy - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = it
		cA = aT
		cB = bt
		cC = cf
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = it
		aF = cf
		aG = al
		goto k
	}
wT:
	if jy != 0 {
		aJ = it
		aF = cf
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = cf
	aQ = j
	aR = x
	goto l
tT:
	if jy != 78 {
		aJ = it
		aF = cf
		aG = al
		goto k
	}
	goto tU
tV:
	if uint32(jz) <= 9 {
		goto wU
	}
	switch jz - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = gr
		cA = aT
		cB = bt
		cC = cf
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = gr
		aF = cf
		aG = al
		goto k
	}
wU:
	if jz != 0 {
		aJ = gr
		aF = cf
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = cf
	aQ = j
	aR = x
	goto l
tW:
	if jz != 68 {
		aJ = gr
		aF = cf
		aG = al
		goto k
	}
	kI = gr
	hk = cf
	goto bd
tI:
	if uint32(jB) <= 9 {
		goto wV
	}
	switch jB - 10 {
	case 0, 3:
		cx = ah
		cy = w
		cz = jA
		cA = aT
		cB = bt
		cC = hk
		cD = aj
		cE = al
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	default:
		aJ = jA
		aF = hk
		aG = al
		goto k
	}
wV:
	if jB != 0 {
		aJ = jA
		aF = hk
		aG = al
		goto k
	}
	aN = ah
	aO = w
	aM = ba
	aP = hk
	aQ = j
	aR = x
	goto l
tJ:
	if jB != 83 {
		aJ = jA
		aF = hk
		aG = al
		goto k
	}
	goto tK
tL:
	PC = 94
	if sn == 10 {
		goto wW
	}
	if sn == 0 {
		o4 = ah
		o5 = w
		o6 = j
		o7 = x
		goto aA
	}
	aJ = iu
	aF = PC
	aG = al
	goto k
wW:
	cx = ah
	cy = w
	cz = iu
	cA = aT
	cB = bt
	cC = PC
	cD = aj
	cE = al
	cF = j
	cG = aU
	cH = aV
	cI = aW
	cJ = aX
	cK = aY
	cL = x
	cM = aZ
	cN = a0
	cO = a1
	cQ = a2
	goto t
tE:
	if sp == 0 {
		V = ah
		r = w
		W = aT
		v = aF
		X = aG
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if sp == 10 {
		cx = ah
		cy = w
		cz = jC
		cA = aT
		cB = xG
		cC = aF
		cD = aj
		cE = aG
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	goto tF
tc:
	ajX = *(*int32)(unsafe.Add(a, _consts[4]))
	st = ss + 1
wX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = st
	xI = st + 1
	if uint32(ajX+32) <= uint32(xI) {
		h = aj
		i = j
		goto b
	}
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(st))))
	if PH == 0 {
		V = ah
		r = w
		W = aT
		v = sq
		X = sr
		n = j
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = aY
		o = x
		ad = aZ
		ae = a0
		af = a1
		ag = a2
		goto e
	}
	if PH != 42 {
		st = xI
		goto wX
	}
	PI = 1
	xH = PI
	ss = xI - PI
	goto f4
te:
	if su == 47 {
		cx = ah
		cy = w
		cz = kJ
		cA = aT
		cB = PJ
		cC = sq
		cD = aj
		cE = sr
		cF = j
		cG = aU
		cH = aV
		cI = aW
		cJ = aX
		cK = aY
		cL = x
		cM = aZ
		cN = a0
		cO = a1
		cQ = a2
		goto t
	}
	goto tf
gv:
	Qg = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Qg
	*(*int32)(unsafe.Add(a, _consts[1])) = Qg
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if sx&223 != 69 {
		e = sx
		goto a
	}
	nX = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = nX
	*(*int32)(unsafe.Add(a, _consts[1])) = nX
	Qh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aka = int32(*(*int8)(unsafe.Add(a, uint32(Qh)+uint32(_consts[16]))))
	if aka < 0 {
		at = nX
		au = sx
		goto h
	}
	if Qh != 92 {
		W7 = g
		W8 = nX
		W9 = d
		Xa = f
		goto dv
	}
	aw = nX
	av = sx
	ax = 19
	goto i
ej:
	P8 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = P8
	*(*int32)(unsafe.Add(a, _consts[1])) = P8
	P9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if P9&223 != 65 {
		e = P9
		goto a
	}
	Qa = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Qa
	*(*int32)(unsafe.Add(a, _consts[1])) = Qa
	Qb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Qb&223 != 85 {
		e = Qb
		goto a
	}
	Qc = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Qc
	*(*int32)(unsafe.Add(a, _consts[1])) = Qc
	Qd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Qd&223 != 76 {
		e = Qd
		goto a
	}
	Qe = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Qe
	*(*int32)(unsafe.Add(a, _consts[1])) = Qe
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if sw&223 != 84 {
		e = sw
		goto a
	}
	nW = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = nW
	*(*int32)(unsafe.Add(a, _consts[1])) = nW
	Qf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aj9 = int32(*(*int8)(unsafe.Add(a, uint32(Qf)+uint32(_consts[16]))))
	if aj9 < 0 {
		at = nW
		au = sw
		goto h
	}
	if Qf != 92 {
		aaJ = g
		aaK = nW
		aaL = d
		aaM = f
		goto cN
	}
	aw = nW
	av = sw
	ax = 60
	goto i
wY:
	if iw != 102 {
		e = iw
		goto a
	}
	goto ej
ei:
	P0 = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = P0
	*(*int32)(unsafe.Add(a, _consts[1])) = P0
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if P1&223 != 76 {
		e = P1
		goto a
	}
	P2 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = P2
	*(*int32)(unsafe.Add(a, _consts[1])) = P2
	P3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P3&223 != 65 {
		e = P3
		goto a
	}
	P4 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = P4
	*(*int32)(unsafe.Add(a, _consts[1])) = P4
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if P5&223 != 82 {
		e = P5
		goto a
	}
	P6 = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = P6
	*(*int32)(unsafe.Add(a, _consts[1])) = P6
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if sv&223 != 69 {
		e = sv
		goto a
	}
	nV = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = nV
	*(*int32)(unsafe.Add(a, _consts[1])) = nV
	P7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aj8 = int32(*(*int8)(unsafe.Add(a, uint32(P7)+uint32(_consts[16]))))
	if aj8 < 0 {
		at = nV
		au = sv
		goto h
	}
	if P7 != 92 {
		aaE = g
		aaF = nV
		aaG = d
		aaH = f
		goto cO
	}
	aw = nV
	av = sv
	ax = 59
	goto i
kx:
	if 99 < uint32(iw) {
		goto wY
	}
	if iw != 99 {
		e = iw
		goto a
	}
	goto ei
gw:
	nU = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = nU
	*(*int32)(unsafe.Add(a, _consts[1])) = nU
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aj7 = int32(*(*int8)(unsafe.Add(a, uint32(PZ)+uint32(_consts[16]))))
	if aj7 < 0 {
		at = nU
		au = ec
		goto h
	}
	if PZ != 92 {
		Wg = g
		Wh = nU
		Wi = d
		Wj = f
		goto dE
	}
	aw = nU
	av = ec
	ax = 9
	goto i
kv:
	if ec == 105 {
		goto gv
	}
	if ec != 111 {
		e = ec
		goto a
	}
	goto gw
ku:
	if uint32(ec) <= 72 {
		goto wZ
	}
	if ec == 73 {
		goto gv
	}
	if ec == 79 {
		goto gw
	}
	e = ec
	goto a
wZ:
	if ec == 69 {
		goto kw
	}
	e = ec
	goto a
gx:
	QU = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = QU
	*(*int32)(unsafe.Add(a, _consts[1])) = QU
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if sE&223 != 69 {
		e = sE
		goto a
	}
	n4 = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = n4
	*(*int32)(unsafe.Add(a, _consts[1])) = n4
	QV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	akh = int32(*(*int8)(unsafe.Add(a, uint32(QV)+uint32(_consts[16]))))
	if akh < 0 {
		at = n4
		au = sE
		goto h
	}
	if QV != 92 {
		XC = g
		XD = n4
		XE = d
		XF = f
		goto dp
	}
	aw = n4
	av = sE
	ax = 27
	goto i
gy:
	QH = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = QH
	*(*int32)(unsafe.Add(a, _consts[1])) = QH
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if QI&223 != 78 {
		e = QI
		goto a
	}
	QJ = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = QJ
	*(*int32)(unsafe.Add(a, _consts[1])) = QJ
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(ho) <= 84 {
		goto w0
	}
	if uint32(ho) < 115 {
		e = ho
		goto a
	}
	if ho == 115 {
		goto gz
	}
	if 117 <= uint32(ho) {
		e = ho
		goto a
	}
w1:
	QK = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = QK
	*(*int32)(unsafe.Add(a, _consts[1])) = QK
	QL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if QL&223 != 73 {
		e = QL
		goto a
	}
	QM = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = QM
	*(*int32)(unsafe.Add(a, _consts[1])) = QM
	QN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if QN&223 != 78 {
		e = QN
		goto a
	}
	QO = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = QO
	*(*int32)(unsafe.Add(a, _consts[1])) = QO
	QP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if QP&223 != 85 {
		e = QP
		goto a
	}
	QQ = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = QQ
	*(*int32)(unsafe.Add(a, _consts[1])) = QQ
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if sC&223 != 69 {
		e = sC
		goto a
	}
	n2 = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = n2
	*(*int32)(unsafe.Add(a, _consts[1])) = n2
	QR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	akf = int32(*(*int8)(unsafe.Add(a, uint32(QR)+uint32(_consts[16]))))
	if akf < 0 {
		at = n2
		au = sC
		goto h
	}
	if QR != 92 {
		abx = g
		aby = n2
		abz = d
		abA = f
		goto cD
	}
	aw = n2
	av = sC
	ax = 70
	goto i
gA:
	Qy = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Qy
	*(*int32)(unsafe.Add(a, _consts[1])) = Qy
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32(hn) <= 79 {
		goto w2
	}
	if 97 < uint32(hn) {
		goto w3
	}
	if hn != 97 {
		e = hn
		goto a
	}
w4:
	Qz = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Qz
	*(*int32)(unsafe.Add(a, _consts[1])) = Qz
	QA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if QA&223 != 83 {
		e = QA
		goto a
	}
	QB = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = QB
	*(*int32)(unsafe.Add(a, _consts[1])) = QB
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sA&223 != 83 {
		e = sA
		goto a
	}
	n0 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = n0
	*(*int32)(unsafe.Add(a, _consts[1])) = n0
	QC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akd = int32(*(*int8)(unsafe.Add(a, uint32(QC)+uint32(_consts[16]))))
	if akd < 0 {
		at = n0
		au = sA
		goto h
	}
	if QC != 92 {
		YT = g
		YU = n0
		YV = d
		YW = f
		goto c9
	}
	aw = n0
	av = sA
	ax = 37
	goto i
gB:
	Qu = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Qu
	*(*int32)(unsafe.Add(a, _consts[1])) = Qu
	Qv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Qv&223 != 67 {
		e = Qv
		goto a
	}
	Qw = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Qw
	*(*int32)(unsafe.Add(a, _consts[1])) = Qw
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sz&223 != 72 {
		e = sz
		goto a
	}
	nZ = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = nZ
	*(*int32)(unsafe.Add(a, _consts[1])) = nZ
	Qx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akc = int32(*(*int8)(unsafe.Add(a, uint32(Qx)+uint32(_consts[16]))))
	if akc < 0 {
		at = nZ
		au = sz
		goto h
	}
	if Qx != 92 {
		YO = g
		YP = nZ
		YQ = d
		YR = f
		goto da
	}
	aw = nZ
	av = sz
	ax = 36
	goto i
w5:
	if eD == 115 {
		goto gx
	}
	if 117 <= uint32(eD) {
		e = eD
		goto a
	}
	goto gB
kq:
	if 114 < uint32(eD) {
		goto w5
	}
	if eD != 108 {
		e = eD
		goto a
	}
	goto ks
kr:
	if uint32(eD) < 83 {
		e = eD
		goto a
	}
	if eD == 84 {
		goto gB
	}
	goto gx
ko:
	switch fF - 108 {
	case 0:
		goto gA
	default:
		e = fF
		goto a
	case 3:
		goto gy
	}
kn:
	if uint32(fF) <= 75 {
		goto w6
	}
	switch fF - 76 {
	case 0:
		goto gA
	default:
		e = fF
		goto a
	case 3:
		goto gy
	}
w6:
	if fF == 65 {
		goto kp
	}
	e = fF
	goto a
gC:
	QD = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = QD
	*(*int32)(unsafe.Add(a, _consts[1])) = QD
	QE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if QE&223 != 78 {
		e = QE
		goto a
	}
	QF = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = QF
	*(*int32)(unsafe.Add(a, _consts[1])) = QF
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sB&223 != 69 {
		e = sB
		goto a
	}
	n1 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = n1
	*(*int32)(unsafe.Add(a, _consts[1])) = n1
	QG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	ake = int32(*(*int8)(unsafe.Add(a, uint32(QG)+uint32(_consts[16]))))
	if ake < 0 {
		at = n1
		au = sB
		goto h
	}
	if QG != 92 {
		YY = g
		YZ = n1
		Y0 = d
		Y1 = f
		goto c8
	}
	aw = n1
	av = sB
	ax = 38
	goto i
w3:
	if hn != 111 {
		e = hn
		goto a
	}
	goto gC
w2:
	if hn == 65 {
		goto w4
	}
	if hn != 79 {
		e = hn
		goto a
	}
	goto gC
gz:
	QS = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = QS
	*(*int32)(unsafe.Add(a, _consts[1])) = QS
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sD&223 != 84 {
		e = sD
		goto a
	}
	n3 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = n3
	*(*int32)(unsafe.Add(a, _consts[1])) = n3
	QT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akg = int32(*(*int8)(unsafe.Add(a, uint32(QT)+uint32(_consts[16]))))
	if akg < 0 {
		at = n3
		au = sD
		goto h
	}
	if QT != 92 {
		Y3 = g
		Y4 = n3
		Y5 = d
		Y6 = f
		goto c7
	}
	aw = n3
	av = sD
	ax = 39
	goto i
w0:
	if uint32(ho) < 83 {
		e = ho
		goto a
	}
	if ho == 84 {
		goto w1
	}
	goto gz
kj:
	if uint32(ed) <= 34 {
		goto w7
	}
	if ed != 39 {
		e = ed
		goto a
	}
	UL = b + 1
	goto dO
w7:
	if ed != 34 {
		e = ed
		goto a
	}
	ad0 = xJ
	goto ce
w8:
	Q2 = b + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Q2
	Q3 = 4
	akk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if akk != 60 {
		y = ed
		z = Q3
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	sQ = Q2
	c6 = ed
	c7 = Q3
	c8 = T
	goto ea
kk:
	if ed != 60 {
		goto w9
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	aki = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aki == 60 {
		goto w8
	}
	y = ed
	z = 4
	A = p
	B = T
	C = s
	D = q
	goto c
w9:
	if ed != 82 {
		e = ed
		goto a
	}
	goto kl
eh:
	Re = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Re
	*(*int32)(unsafe.Add(a, _consts[1])) = Re
	Rf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Rf&223 != 83 {
		e = Rf
		goto a
	}
	Rg = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Rg
	*(*int32)(unsafe.Add(a, _consts[1])) = Rg
	Rh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Rh&223 != 84 {
		e = Rh
		goto a
	}
	Ri = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Ri
	*(*int32)(unsafe.Add(a, _consts[1])) = Ri
	Rj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Rj&223 != 82 {
		e = Rj
		goto a
	}
	Rk = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = Rk
	*(*int32)(unsafe.Add(a, _consts[1])) = Rk
	Rl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Rl&223 != 65 {
		e = Rl
		goto a
	}
	Rm = b + 6
	*(*int32)(unsafe.Add(a, _consts[15])) = Rm
	*(*int32)(unsafe.Add(a, _consts[1])) = Rm
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Rn&223 != 67 {
		e = Rn
		goto a
	}
	Ro = b + 7
	*(*int32)(unsafe.Add(a, _consts[15])) = Ro
	*(*int32)(unsafe.Add(a, _consts[1])) = Ro
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if sI&223 != 84 {
		e = sI
		goto a
	}
	n9 = b + 8
	*(*int32)(unsafe.Add(a, _consts[15])) = n9
	*(*int32)(unsafe.Add(a, _consts[1])) = n9
	Rp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ako = int32(*(*int8)(unsafe.Add(a, uint32(Rp)+uint32(_consts[16]))))
	if ako < 0 {
		at = n9
		au = sI
		goto h
	}
	if Rp != 92 {
		abn = g
		abo = n9
		abp = d
		abq = f
		goto cF
	}
	aw = n9
	av = sI
	ax = 68
	goto i
gD:
	Q8 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = Q8
	*(*int32)(unsafe.Add(a, _consts[1])) = Q8
	Q9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Q9&223 != 82 {
		e = Q9
		goto a
	}
	Ra = b + 3
	*(*int32)(unsafe.Add(a, _consts[15])) = Ra
	*(*int32)(unsafe.Add(a, _consts[1])) = Ra
	Rb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Rb&223 != 65 {
		e = Rb
		goto a
	}
	Rc = b + 4
	*(*int32)(unsafe.Add(a, _consts[15])) = Rc
	*(*int32)(unsafe.Add(a, _consts[1])) = Rc
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if sH&223 != 89 {
		e = sH
		goto a
	}
	n8 = b + 5
	*(*int32)(unsafe.Add(a, _consts[15])) = n8
	*(*int32)(unsafe.Add(a, _consts[1])) = n8
	Rd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	akn = int32(*(*int8)(unsafe.Add(a, uint32(Rd)+uint32(_consts[16]))))
	if akn < 0 {
		at = n8
		au = sH
		goto h
	}
	if Rd != 92 {
		YE = g
		YF = n8
		YG = d
		YH = f
		goto dc
	}
	aw = n8
	av = sH
	ax = 34
	goto i
gE:
	n7 = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = n7
	*(*int32)(unsafe.Add(a, _consts[1])) = n7
	Q7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	akm = int32(*(*int8)(unsafe.Add(a, uint32(Q7)+uint32(_consts[16]))))
	if akm < 0 {
		at = n7
		au = dl
		goto h
	}
	if Q7 != 92 {
		acb = g
		acc = n7
		acd = d
		ace = f
		goto cv
	}
	aw = n7
	av = dl
	ax = 8
	goto i
kg:
	if uint32(dl) < 114 {
		e = dl
		goto a
	}
	if dl == 114 {
		goto gD
	}
	if 116 <= uint32(dl) {
		e = dl
		goto a
	}
	goto gE
kf:
	if uint32(dl) <= 77 {
		goto xa
	}
	if dl == 78 {
		goto kh
	}
	if uint32(dl) < 82 {
		e = dl
		goto a
	}
	if dl == 83 {
		goto gE
	}
	goto gD
xa:
	if dl != 66 {
		e = dl
		goto a
	}
	goto eh
xb:
	xL = 1
	sJ = akq
	goto eg
kc:
	xM = xK + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = xM
	*(*int32)(unsafe.Add(a, _consts[1])) = xM
	akp = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(akp+32) <= uint32(xK+2) {
		h = bz
		i = d
		goto b
	}
	akq = int32(*(*uint8)(unsafe.Add(a, uint32(xM))))
	goto xb
xc:
	xK = aks
	xL = 0
	goto eg
kd:
	aks = *(*int32)(unsafe.Add(a, _consts[1]))
	goto xc
xd:
	oZ = F
	o0 = g
	o1 = fG
	o2 = d
	o3 = f
	goto aB
j8:
	if uint32(oa) < 65 {
		V = F
		r = g
		W = av
		v = sL
		X = dy
		n = d
		Y = p
		Z = cT
		aa = T
		ab = s
		ac = q
		o = f
		ad = c1
		ae = dp
		af = dg
		ag = do
		goto e
	}
	if uint32(oa) < 91 {
		goto bt
	}
	if oa != 95 {
		V = F
		r = g
		W = av
		v = sL
		X = dy
		n = d
		Y = p
		Z = cT
		aa = T
		ab = s
		ac = q
		o = f
		ad = c1
		ae = dp
		af = dg
		ag = do
		goto e
	}
	goto bt
xe:
	if ix == 92 {
		sK = fG
		sL = 18
		goto j7
	}
	goto xd
ka:
	if uint32(ix) <= 64 {
		goto xf
	}
	if 90 < uint32(ix) {
		goto xe
	}
	goto bu
xf:
	if uint32((ix-48)&255) < 10 {
		goto bu
	}
	oZ = F
	o0 = g
	o1 = fG
	o2 = d
	o3 = f
	goto aB
kb:
	if ix == 95 {
		goto bu
	}
	oZ = F
	o0 = g
	o1 = fG
	o2 = d
	o3 = f
	goto aB
j0:
	if sM != 45 {
		goto hG
	}
	Ry = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Ry
	aku = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aku != 62 {
		y = U
		z = Ry
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Rz = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = Rz
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Rz
	m.StepsLeft = c - 1
	Fn646(m, 1)
	a = m.M
	c = m.StepsLeft
	akv = m.ExcPending
	if akv != 0 {
		goto d
	}
	ai = 390
	ak = d
	am = f
	goto f
xg:
	RG = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = RG
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RG
	ai = 367
	ak = d
	am = f
	goto f
ed:
	RF = b + RE + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = RF
	sN = RF
	goto ee
j2:
	RC = 3
	RD = b + RC
	*(*int32)(unsafe.Add(a, _consts[1])) = RD
	aky = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aky != 10 {
		sN = RD
		goto ee
	}
	RE = RC
	goto ed
xh:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	akx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if akx == 61 {
		goto xg
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	ai = 405
	ak = d
	am = f
	goto f
j1:
	if uint32(sM) < 64 {
		goto xh
	}
	b0 = b
	ci = d
	cj = b + 1
	ck = f
	goto r
j3:
	akA = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(akA)
	goto j4
j5:
	RH = 59
	goto j6
xi:
	RJ = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = RJ
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RJ
	ai = 366
	ak = d
	am = f
	goto f
jY:
	if 63 <= uint32(xO) {
		b0 = b
		ci = d
		cj = xN
		ck = f
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	akB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if akB == 61 {
		goto xi
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	ai = 378
	ak = d
	am = f
	goto f
jV:
	if 63 <= uint32(xQ) {
		b0 = b
		ci = d
		cj = xP
		ck = f
		goto r
	}
	RK = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = RK
	*(*int32)(unsafe.Add(a, _consts[1])) = b + RK
	ai = 391
	ak = d
	am = f
	goto f
jW:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	ai = 370
	ak = d
	am = f
	goto f
xj:
	RM = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = RM
	RN = RM
	goto ec
xk:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 2
	akD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if akD == 62 {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	ai = 374
	ak = d
	am = f
	goto f
jT:
	if uint32(sP) < 62 {
		goto xk
	}
	if sP == 62 {
		goto xj
	}
	b0 = b
	ci = d
	cj = sO
	ck = f
	goto r
gF:
	*(*int32)(unsafe.Add(a, _consts[5])) = R0 - b
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c - 1
	fI = Fn4849(m)
	a = m.M
	c = m.StepsLeft
	akI = m.ExcPending
	if akI != 0 {
		goto d
	}
	akJ = 11294912
	akK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = akK + 1
	R2 = *(*int32)(unsafe.Add(a, _consts[5]))
	akL = base.B2i32(R1 != 60)
	if R1 != 60 {
		goto xl
	}
	R3 = -4
xm:
	R4 = *(*int32)(unsafe.Add(a, _consts[2]))
	akM = int32(*(*uint8)(unsafe.Add(a, uint32(R2+R4-2))))
	sS = R2 + R3 - base.B2i32(akM == 13)
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = sS
	R5 = akL + R4
	x2 = 3
	oe = 0
xn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(x2+R5))))
	if base.B2i32(of != 32)&base.B2i32(of != 9) == 0 {
		goto xo
	}
	R8 = R5 - oe
	if of == 39 {
		Sa = 10
		goto gG
	}
	R9 = 4
	if of == 34 {
		Sa = R9
		goto gG
	}
	Sc = R9
	Sd = sS + oe
	x3 = R8 + 3
xp:
	*(*int32)(unsafe.Add(a, _consts[3])) = Sc
	m.StepsLeft = c - 1
	akN = Fn4882(m, x3, Sd)
	a = m.M
	c = m.StepsLeft
	akO = m.ExcPending
	if akO != 0 {
		goto d
	}
	Se = 0
	*(*uint8)(unsafe.Add(a, uint32(fI)+12)) = uint8(Se)
	*(*int32)(unsafe.Add(a, uint32(fI))) = akN
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = Se
	x4 = *(*int32)(unsafe.Add(a, _consts[1]))
	x5 = *(*int32)(unsafe.Add(a, _consts[6]))
	x6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if x5 < x6 {
		goto xq
	}
	x7 = x6 - -64
	Sf = x5 + 1
	if Sf < x7 {
		goto xr
	}
	Sg = Sf
xs:
	x8 = x7 + (x6^-1+Sg)&-64
	*(*int32)(unsafe.Add(a, _consts[30])) = x8
	akQ = 11202052
	Sh = *(*int32)(unsafe.Add(a, _consts[21]))
	akR = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if akR == 1 {
		goto xt
	}
	m.StepsLeft = c - 1
	akU = Fn4877(m, Sh, 4, x8, 0)
	a = m.M
	c = m.StepsLeft
	akV = m.ExcPending
	if akV != 0 {
		goto d
	}
	x9 = akU
xu:
	*(*int32)(unsafe.Add(a, _consts[21])) = x9
	Si = *(*int32)(unsafe.Add(a, _consts[6]))
	Sj = Si
	ya = x9 + Si<<2
xv:
	*(*int32)(unsafe.Add(a, _consts[7])) = ya + 4
	*(*int32)(unsafe.Add(a, _consts[6])) = Sj + 1
	*(*int32)(unsafe.Add(a, uint32(ya))) = fI
	Sk = 0
	yb = *(*int32)(unsafe.Add(a, _consts[4]))
	yc = *(*int32)(unsafe.Add(a, _consts[1]))
	yd = yb - yc
	if uint32(yd) <= uint32(yb) {
		goto xw
	}
	ye = Sk
xx:
	jF = Sk
	yf = bz
xy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	sT = jF + yc
	if jF == ye {
		Sm = ye
		goto xz
	}
	yg = int32(*(*uint8)(unsafe.Add(a, uint32(sT))))
	if base.B2i32(yg != 32)&base.B2i32(yg != 9) == 0 {
		goto xA
	}
	Sm = jF
xz:
	if sT == yb {
		goto xB
	}
	sU = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	if yd-jF <= sU {
		goto b3
	}
	yi = 0
	if sU == yi {
		ym = yi
		goto gH
	}
	yj = sT
	yk = x3
	Sn = sU
xC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	So = int32(*(*uint8)(unsafe.Add(a, uint32(yj))))
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(yk))))
	if So == Sp {
		goto xD
	}
	ym = So - Sp
gH:
	if ym != 0 {
		goto b3
	}
	sV = int32(*(*int8)(unsafe.Add(a, uint32(yc+sU+jF))))
	Sr = 255
	if base.B2i32(uint32((sV-48)&Sr) < 10)|base.B2i32(uint32((sV&-33-65)&Sr) < 26)|(base.B2i32(sV == 95)|base.B2i32(sV < 0)) != 0 {
		goto b3
	}
	if yf == 3 {
		goto xE
	}
xF:
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = Sm
	*(*int32)(unsafe.Add(a, _consts[1])) = x4
	*(*int32)(unsafe.Add(a, _consts[3])) = 9
	ai = 398
	ak = d
	am = f
	goto f
b4:
	RZ = x1 + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = RZ
	R0 = RZ
	goto gF
gI:
	x0 = xZ + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = x0
	akH = int32(*(*uint8)(unsafe.Add(a, uint32(xZ)+2)))
	if akH != 10 {
		R0 = x0
		goto gF
	}
	x1 = x0
	goto b4
gJ:
	RX = 1
	xY = RW - RX
	RY = xY + RX
	*(*int32)(unsafe.Add(a, _consts[1])) = RY
	akG = int32(*(*uint8)(unsafe.Add(a, uint32(xY)+1)))
	switch akG - 10 {
	case 0:
		x1 = RY
		goto b4
	default:
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	case 3:
		xZ = xY
		goto gI
	}
jM:
	RU = jD + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = RU
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(RU))))
	if base.B2i32(xW == 34)|base.B2i32(uint32((xW-48)&255) < 10) != 0 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	kL = sR
	od = xW
xG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	xX = od & 255
	if uint32(xX) <= 90 {
		goto xH
	}
	RV = od & 255
	if uint32(RV) <= 96 {
		goto xI
	}
	if 122 < base.I32_extend8_s(od) {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
gK:
	*(*int32)(unsafe.Add(a, _consts[1])) = kL
	if uint32(a3) <= uint32(kL+3) {
		h = bz
		i = d
		goto b
	}
	akF = int32(*(*uint8)(unsafe.Add(a, uint32(kL))))
	kL = kL + 1
	od = akF
	goto xG
jK:
	if uint32(fH) <= 95 {
		goto xJ
	}
	RR = fH - 96
	if 31 < uint32(RR) {
		goto gL
	}
	if int32(1)<<(uint(RR)%32)&-134217727 != 0 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
gL:
	jE = xS
xK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jE
	if uint32(a3) <= uint32(jE+2) {
		h = bz
		i = d
		goto b
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(jE))))
	if uint32(hp) <= 64 {
		goto xL
	}
	if uint32(hp) <= 95 {
		goto xM
	}
	RS = hp - 96
	if 31 < uint32(RS) {
		goto bg
	}
	if int32(1)<<(uint(RS)%32)&-134217727 != 0 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
bg:
	jE = jE + 1
	goto xK
jL:
	if base.B2i32(fH != 32)&base.B2i32(fH != 9) != 0 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	xT = 1
	sR = sR + xT
	jD = jD + xT
	xS = xS + xT
	goto jJ
xJ:
	if uint32(fH) < 65 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	if base.B2i32(fH == 95)|base.B2i32(uint32(fH) < 91) != 0 {
		goto gL
	}
	y = c6
	z = c7
	A = p
	B = c8
	C = s
	D = q
	goto c
xN:
	xZ = jE - 1
	goto gI
xL:
	if uint32(hp) <= 12 {
		goto xO
	}
	if hp == 13 {
		goto xN
	}
	if 10 <= uint32((hp-48)&255) {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	goto bg
xO:
	if hp != 10 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	x1 = jE
	goto b4
xM:
	if uint32(hp) < 91 {
		goto bg
	}
	if hp != 95 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	goto bg
jO:
	if 47 < uint32(xV) {
		goto xP
	}
	if xV != 39 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	RW = kK
	goto gJ
xP:
	if uint32((oc-58)&255) < 7 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	goto eb
jP:
	if RT != 95 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	goto eb
xH:
	if 47 < uint32(xX) {
		goto xQ
	}
	if xX != 34 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	RW = kL
	goto gJ
xQ:
	if uint32((od-58)&255) < 7 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	goto gK
xI:
	if RV != 95 {
		y = c6
		z = c7
		A = p
		B = c8
		C = s
		D = q
		goto c
	}
	goto gK
xl:
	R3 = -5
	goto xm
xo:
	R6 = 1
	R7 = oe - R6
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = R7 + sS
	x2 = x2 + R6
	oe = R7
	goto xn
gG:
	Sb = sS + oe - 2
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = Sb
	Sc = Sa
	Sd = Sb
	x3 = R8 + 4
	goto xp
xq:
	akP = *(*int32)(unsafe.Add(a, _consts[7]))
	Sj = x5
	ya = akP
	goto xv
xr:
	Sg = x7
	goto xs
xt:
	m.StepsLeft = c - 1
	akS = Fn4878(m, Sh, 4, x8, 0)
	a = m.M
	c = m.StepsLeft
	akT = m.ExcPending
	if akT != 0 {
		goto d
	}
	x9 = akS
	goto xu
xw:
	ye = yd
	goto xx
xA:
	yh = 1
	*(*int32)(unsafe.Add(a, _consts[1])) = sT + yh
	if yg == 9 {
		goto xR
	}
	Sl = yh
xS:
	jF = jF + yh
	yf = Sl | yf
	goto xy
xR:
	Sl = 2
	goto xS
xB:
	*(*int32)(unsafe.Add(a, _consts[1])) = x4
	ai = 398
	ak = d
	am = f
	goto f
b3:
	*(*int32)(unsafe.Add(a, _consts[1])) = x4
	Ss = 398
	if of == 39 {
		ai = Ss
		ak = d
		am = f
		goto f
	}
	akZ = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if akZ&1 != 0 {
		ai = Ss
		ak = d
		am = f
		goto f
	}
	ak0 = *(*int32)(unsafe.Add(a, _consts[12]))
	cg = d + 56
	ak1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ak1
	ak2 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = ak2
	ak3 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = ak3
	ak4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = ak4
	ak5 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cg)+16)) = ak5
	ak6 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(cg)+20)) = ak6
	ak7 = 11202028
	aqt = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(cg)+28)) = aqt
	aqu = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(cg)+36)) = aqu
	m.StepsLeft = c - 1
	Fn407(m, ak7, 4)
	a = m.M
	c = m.StepsLeft
	aqv = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(cg)+72)) = aqv
	ak8 = 11202064
	aqw = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(cg)+64)) = aqw
	m.StepsLeft = c - 1
	Fn407(m, ak8, 8)
	a = m.M
	c = m.StepsLeft
	ak9 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(cg)+60)) = ak9
	aqx = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(cg)+52)) = aqx
	aqy = *(*int64)(unsafe.Add(a, _consts[6]))
	*(*int64)(unsafe.Add(a, uint32(cg)+44)) = aqy
	m.StepsLeft = c - 1
	Fn523(m)
	a = m.M
	c = m.StepsLeft
	ala = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(cg)+24)) = ala
	alb = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(cg)+80)) = alb
	alc = 11294908
	aqz = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(cg)+84)) = base.I64_rotl(aqz, int64(32))
	ald = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(cg)+92)) = ald
	ale = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(cg)+96)) = ale
	alf = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(cg)+100)) = alf
	alg = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(cg)+104)) = alg
	alh = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(cg)+108)) = alh
	ali = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(cg)+112)) = ali
	alj = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(cg)+116)) = alj
	alk = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(cg)+120)) = alk
	all = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(cg)+124)) = all
	alm = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(cg)+128)) = alm
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	aln = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(cg)+132)) = aln
	og = 0
	*(*uint8)(unsafe.Add(a, _consts[29])) = uint8(og)
	*(*int32)(unsafe.Add(a, _consts[28])) = og
	alo = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(alo)
	*(*int64)(unsafe.Add(a, _consts[8])) = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = og
	yn = og
	yo = og
xT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	alp = *(*int32)(unsafe.Add(a, uint32(dg)))
	if yn < alp {
		goto xU
	}
	alt = 11296008
	alu = *(*int32)(unsafe.Add(a, _consts[22]))
	St = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = St
	oh = St
	oi = 1
xV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if oi != 0 {
		goto xW
	}
xX:
	*(*int32)(unsafe.Add(a, _consts[22])) = alu
	yq = *(*int32)(unsafe.Add(a, _consts[28]))
	Sx = base.B2i32(yq == 0) | base.B2i32(oh != 266)&base.B2i32(oh&-2 != 400)
	if Sx != 0 {
		goto xY
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = yq
	alC = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	alD = Fn519(m, alC, 0, 8570592, d+32)
	a = m.M
	c = m.StepsLeft
	alE = m.ExcPending
	if alE != 0 {
		goto d
	}
	alF = *(*int32)(unsafe.Add(a, _consts[28]))
	Sy = alF
xZ:
	*(*int32)(unsafe.Add(a, uint32(fI)+8)) = Sy
	alG = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(fI)+12)) = uint8(alG)
	m.StepsLeft = c - 1
	Fn628(m, d+56)
	a = m.M
	c = m.StepsLeft
	alH = m.ExcPending
	if alH != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = ak0
	Sz = 0
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(Sz)
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(Sz)
	if Sx != 0 {
		goto x0
	}
	SA = 412
x1:
	if g != 0 {
		goto x2
	}
	SB = 398
x3:
	ai = SB
	ak = d
	am = f
	goto f
xD:
	yl = 1
	Sq = Sn - yl
	if Sq != 0 {
		yj = yj + yl
		yk = yk + yl
		Sn = Sq
		goto xC
	}
	ym = yi
	goto gH
xE:
	akW = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	akX = Fn498(m, akW, 8500754, 0)
	a = m.M
	c = m.StepsLeft
	akY = m.ExcPending
	if akY != 0 {
		goto d
	}
	if g != 0 {
		eL = d
		eM = f
		goto E
	}
	goto xF
xU:
	alq = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	alr = *(*int32)(unsafe.Add(a, uint32(alq+yo)))
	m.StepsLeft = c - 1
	Fn650(m, alr)
	a = m.M
	c = m.StepsLeft
	als = m.ExcPending
	if als != 0 {
		goto d
	}
	yn = yn + 1
	yo = yo + 4
	goto xT
x4:
	switch yp - 398 {
	case 0:
		goto x5
	case 1:
		goto x6
	default:
	}
	if yp != 0 {
		sW = oi
		goto b5
	}
	sW = 0
b5:
	if oh != 0 {
		goto x7
	}
	SC = yp
x8:
	oh = SC
	oi = sW
	goto xV
xW:
	Su = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Su
	m.StepsLeft = c - 1
	yp = Fn642(m, d+40, Su)
	a = m.M
	c = m.StepsLeft
	alv = m.ExcPending
	if alv != 0 {
		goto d
	}
	alw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	if alw == 0 {
		goto gM
	}
	Sv = *(*int32)(unsafe.Add(a, uint32(d)+40))
	alx = *(*int32)(unsafe.Add(a, uint32(Sv)))
	Sw = alx - 1
	*(*int32)(unsafe.Add(a, uint32(Sv))) = Sw
	if Sw != 0 {
		goto gM
	}
	aly = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.StepsLeft = c - 1
	Fn4546(m, aly)
	a = m.M
	c = m.StepsLeft
	alz = m.ExcPending
	if alz != 0 {
		goto d
	}
gM:
	alA = *(*int32)(unsafe.Add(a, _consts[22]))
	if alA == 0 {
		goto x4
	}
	m.StepsLeft = c - 1
	Fn496(m)
	a = m.M
	c = m.StepsLeft
	alB = m.ExcPending
	if alB != 0 {
		goto d
	}
	goto xX
xY:
	Sy = yq
	goto xZ
x0:
	SA = 398
	goto x1
x2:
	SB = SA
	goto x3
x6:
	sW = oi - 1
	goto b5
x5:
	sW = oi + 1
	goto b5
x7:
	SC = oh
	goto x8
a2:
	SL = kM
	SM = eE
	SN = 1
	goto d6
gN:
	yx = kM
	SJ = 3
x9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yy = yx + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yy
	if uint32(a3) <= uint32(yx+2) {
		h = bz
		i = d
		goto b
	}
	alN = int32(*(*uint8)(unsafe.Add(a, uint32(yy))))
	if alN&248 != 48 {
		y = U
		z = SJ
		A = p
		B = T
		C = eE
		D = q
		goto c
	}
	yz = yy
ya:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kP = yz + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kP
	*(*int32)(unsafe.Add(a, _consts[1])) = kP
	if uint32(a3) <= uint32(yz+2) {
		h = bz
		i = d
		goto b
	}
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(kP))))
	if SK&248 == 48 {
		yz = kP
		goto ya
	}
	if SK == 95 {
		yx = kP
		SJ = 15
		goto x9
	}
	f6 = F
	oN = g
	V1 = kP
	hr = d
	oO = f
	goto dF
gO:
	yu = kM
	SH = 3
yb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yv = yu + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yv
	if uint32(a3) <= uint32(yu+2) {
		h = bz
		i = d
		goto b
	}
	alK = int32(*(*uint8)(unsafe.Add(a, uint32(yv))))
	alL = int32(*(*uint8)(unsafe.Add(a, uint32(alK)+uint32(_consts[47]))))
	if alL&32 == 0 {
		y = U
		z = SH
		A = p
		B = T
		C = eE
		D = q
		goto c
	}
	yw = yv
yc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kO = yw + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = kO
	*(*int32)(unsafe.Add(a, _consts[1])) = kO
	if uint32(a3) <= uint32(yw+2) {
		h = bz
		i = d
		goto b
	}
	SI = int32(*(*uint8)(unsafe.Add(a, uint32(kO))))
	alM = int32(*(*uint8)(unsafe.Add(a, uint32(SI)+uint32(_consts[47]))))
	if alM&32 != 0 {
		yw = kO
		goto yc
	}
	if SI == 95 {
		yu = kO
		SH = 16
		goto yb
	}
	j3 = F
	Ay = g
	Az = kO
	iH = d
	AA = f
	aeq = do
	goto ck
jE:
	if eE == 111 {
		goto gN
	}
	if eE != 120 {
		goto a2
	}
	goto gO
jD:
	if uint32(eE) <= 78 {
		goto yd
	}
	if eE == 79 {
		goto gN
	}
	if eE == 88 {
		goto gO
	}
	goto a2
yd:
	if eE == 66 {
		goto jF
	}
	goto a2
d8:
	yG = iy
	s6 = p
	s7 = T
	s8 = fJ
	s9 = q
	ta = 3
	goto d0
ye:
	SW = sY
	SX = T
	yE = fJ
	SY = SO
	SZ = 1
	goto d3
jy:
	sX = yB + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = sX
	*(*int32)(unsafe.Add(a, _consts[1])) = sX
	if uint32(a3) <= uint32(yB+4) {
		h = bz
		i = d
		goto b
	}
	alO = int32(*(*uint8)(unsafe.Add(a, uint32(sX))))
	iy = sX
	yA = 1
	fJ = alO
	goto d7
gP:
	yA = 0
	yB = SP
	goto d7
jz:
	SP = iy
	goto gP
yf:
	sY = iy + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = sY
	*(*int32)(unsafe.Add(a, _consts[1])) = sY
	SO = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+1)))
	if SO != 95 {
		goto ye
	}
	fp = F
	iA = g
	dx = b
	fq = d
	iB = sY
	iC = f
	goto S
jA:
	if fJ == 46 {
		goto yf
	}
	if fJ != 69 {
		goto d9
	}
	goto d8
jB:
	if fJ != 95 {
		goto d9
	}
	yC = iy + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yC
	if uint32(a3) <= uint32(iy+2) {
		h = bz
		i = d
		goto b
	}
	alQ = int32(*(*uint8)(unsafe.Add(a, uint32(yC))))
	alR = int32(*(*uint8)(unsafe.Add(a, uint32(alQ)+uint32(_consts[16]))))
	if alR&64 != 0 {
		SP = yC
		goto gP
	}
	y = U
	z = 3
	A = p
	B = T
	C = fJ
	D = q
	goto c
yg:
	*(*int32)(unsafe.Add(a, _consts[1])) = b + 3
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if uint32(s0) <= 12 {
		goto yh
	}
	if s0 == 32 {
		goto gQ
	}
	if s0 != 13 {
		goto gR
	}
gQ:
	jG = b + 4
yi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jG
	if uint32(a3) <= uint32(jG+1) {
		h = bz
		i = d
		goto b
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(jG))))
	if uint32(s1) <= 12 {
		goto yj
	}
	if s1 == 13 {
		goto gS
	}
	if s1 != 32 {
		oA = F
		k8 = g
		k9 = jG
		oB = U
		oC = dy
		iD = d
		oD = p
		oE = cT
		oF = T
		oG = s
		oH = q
		la = f
		oI = c1
		oJ = dp
		oK = dg
		pL = do
		goto aZ
	}
gS:
	jG = jG + 1
	goto yi
jx:
	SS = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = SS
	*(*int32)(unsafe.Add(a, _consts[1])) = b + SS
	ai = 359
	ak = d
	am = f
	goto f
jw:
	SR = b + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = SR
	A4 = SR
	goto cf
yk:
	yD = b + 2
	*(*int32)(unsafe.Add(a, _consts[15])) = yD
	*(*int32)(unsafe.Add(a, _consts[1])) = yD
	alS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if alS == 42 {
		goto yg
	}
	oA = F
	k8 = g
	k9 = yD
	oB = U
	oC = dy
	iD = d
	oD = p
	oE = cT
	oF = T
	oG = s
	oH = q
	la = f
	oI = c1
	oJ = dp
	oK = dg
	pL = do
	goto aZ
jv:
	if sZ == 42 {
		goto yk
	}
	b0 = b
	ci = d
	cj = SQ
	ck = f
	goto r
gR:
	y = U
	z = 6
	A = p
	B = T
	C = s
	D = q
	goto c
yh:
	if uint32((s0-9)&255) < 2 {
		goto gQ
	}
	goto gR
yj:
	if 1 < uint32((s1-9)&255) {
		oA = F
		k8 = g
		k9 = jG
		oB = U
		oC = dy
		iD = d
		oD = p
		oE = cT
		oF = T
		oG = s
		oH = q
		la = f
		oI = c1
		oJ = dp
		oK = dg
		pL = do
		goto aZ
	}
	goto gS
js:
	if s2 != 46 {
		b0 = b
		ci = d
		cj = kQ
		ck = f
		goto r
	}
	ST = 2
	*(*int32)(unsafe.Add(a, _consts[1])) = b + ST
	alT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if alT != 46 {
		y = U
		z = ST
		A = p
		B = kQ
		C = s
		D = q
		goto c
	}
	SU = 3
	*(*int32)(unsafe.Add(a, _consts[5])) = SU
	*(*int32)(unsafe.Add(a, _consts[1])) = b + SU
	ai = 404
	ak = d
	am = f
	goto f
jt:
	if s2 != 61 {
		b0 = b
		ci = d
		cj = kQ
		ck = f
		goto r
	}
	SV = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = SV
	*(*int32)(unsafe.Add(a, _consts[1])) = b + SV
	ai = 360
	ak = d
	am = f
	goto f
yl:
	yG = fK
	s6 = fK
	s7 = s3
	s8 = yE
	s9 = gs
	ta = 5
	goto d0
jo:
	s4 = s3 + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = s4
	*(*int32)(unsafe.Add(a, _consts[1])) = s4
	if uint32(a3) <= uint32(s3+3) {
		h = bz
		i = d
		goto b
	}
	alU = int32(*(*uint8)(unsafe.Add(a, uint32(s4))))
	yF = 1
	fK = s4
	gs = alU
	goto d4
d5:
	goto yl
gT:
	yF = 0
	s3 = S0
	goto d4
jp:
	if uint32(gs) < 48 {
		fp = F
		iA = g
		dx = b
		fq = d
		iB = fK
		iC = f
		goto S
	}
	if uint32(gs) < 58 {
		goto ym
	}
	if gs != 69 {
		fp = F
		iA = g
		dx = b
		fq = d
		iB = fK
		iC = f
		goto S
	}
	goto d5
ym:
	S0 = fK
	goto gT
jq:
	if gs != 95 {
		fp = F
		iA = g
		dx = b
		fq = d
		iB = fK
		iC = f
		goto S
	}
	s5 = fK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = s5
	if uint32(a3) <= uint32(fK+2) {
		h = bz
		i = d
		goto b
	}
	alV = int32(*(*uint8)(unsafe.Add(a, uint32(s5))))
	if uint32((alV-48)&255) < 10 {
		S0 = s5
		goto gT
	}
	y = U
	z = 5
	A = fK
	B = s5
	C = yE
	D = gs
	goto c
d1:
	S2 = 0
	goto jk
jj:
	if tb != 43 {
		y = U
		z = ta
		A = s6
		B = s7
		C = s8
		D = s9
		goto c
	}
	goto d1
yn:
	yH = 1
	oj = yI
	goto d2
jl:
	yI = oj + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = yI
	if uint32(a3) <= uint32(oj+2) {
		h = bz
		i = d
		goto b
	}
	alW = int32(*(*uint8)(unsafe.Add(a, uint32(yI))))
	if 246 <= uint32((alW-58)&255) {
		goto yn
	}
	y = U
	z = S3
	A = S4
	B = s7
	C = s8
	D = s9
	goto c
jn:
	fp = F
	iA = g
	dx = b
	fq = d
	iB = S5
	iC = f
	goto S
jh:
	if td != 45 {
		b0 = b
		ci = d
		cj = yK
		ck = f
		goto r
	}
	S6 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = S6
	*(*int32)(unsafe.Add(a, _consts[1])) = b + S6
	ai = 380
	ak = d
	am = f
	goto f
ji:
	if 63 <= uint32(td) {
		b0 = b
		ci = d
		cj = yK
		ck = f
		goto r
	}
	S7 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = S7
	*(*int32)(unsafe.Add(a, _consts[1])) = b + S7
	m.StepsLeft = c - 1
	Fn646(m, 1)
	a = m.M
	c = m.StepsLeft
	alX = m.ExcPending
	if alX != 0 {
		goto d
	}
	ai = 389
	ak = d
	am = f
	goto f
je:
	if Tb != 61 {
		b0 = b
		ci = d
		cj = Ta
		ck = f
		goto r
	}
	Tc = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Tc
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tc
	ai = 356
	ak = d
	am = f
	goto f
jb:
	if Tf != 61 {
		b0 = b
		ci = d
		cj = Te
		ck = f
		goto r
	}
	Tg = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = Tg
	*(*int32)(unsafe.Add(a, _consts[1])) = b + Tg
	ai = 358
	ak = d
	am = f
	goto f
jc:
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	ai = 406
	ak = d
	am = f
	goto f
i8:
	Tj = g
	goto i9
i1:
	if uint32(cP) <= 68 {
		goto yo
	}
	if uint32(cP) <= 73 {
		goto yp
	}
	if base.B2i32(cP == 79)|base.B2i32(81 < uint32(cP)) != 0 {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
yo:
	if uint32(cP) <= 32 {
		goto yq
	}
	if uint32(cP) < 65 {
		eN = eF
		eO = d
		eP = f
		goto D
	}
	if cP != 67 {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
yq:
	if base.B2i32(cP == 9)|base.B2i32(cP == 32) != 0 {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
yp:
	switch cP - 70 {
	case 0, 3:
		goto L
	default:
		eN = eF
		eO = d
		eP = f
		goto D
	}
i2:
	if uint32(cP) <= 98 {
		goto yr
	}
	if cP&125 == 100 {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
yr:
	if cP == 84 {
		eN = eF
		eO = d
		eP = f
		goto D
	}
	if uint32((cP-97)&255) < 246 {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
i3:
	if cP == 111 {
		goto L
	}
	if cP != 105 {
		eN = eF
		eO = d
		eP = f
		goto D
	}
	goto L
i4:
	if 113 < uint32(cP) {
		goto L
	}
	eN = eF
	eO = d
	eP = f
	goto D
i6:
	Tl = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Tl
	if uint32(a3) <= uint32(aK+9) {
		cS = d
		goto u
	}
	tf = 1
	al4 = int32(*(*uint8)(unsafe.Add(a, uint32(Tl))))
	eG = eG + tf
	aK = aK + tf
	yL = yL + tf
	Tk = al4
	yM = yM + tf
	goto i5
gU:
	UA = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = UA
	iz = 1
	amV = int32(*(*uint8)(unsafe.Add(a, uint32(UA))))
	if amV&223 != 79 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	UB = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = UB
	amW = int32(*(*uint8)(unsafe.Add(a, uint32(UB))))
	if amW&223 != 76 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	UC = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = UC
	UD = int32(*(*uint8)(unsafe.Add(a, uint32(UC))))
	if UD&223 == 69 {
		goto ys
	}
	on = yL
	UJ = UD
yt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tD = UJ & 255
	if uint32(tD) <= 31 {
		goto yu
	}
	if tD != 32 {
		goto yv
	}
yw:
	yZ = b + on
	*(*int32)(unsafe.Add(a, _consts[1])) = yZ
	if uint32(a3) <= uint32(yZ+1) {
		cS = d
		goto u
	}
	am1 = int32(*(*uint8)(unsafe.Add(a, uint32(yZ))))
	on = on + 1
	UJ = am1
	goto yt
yx:
	if kV == 111 {
		goto gU
	}
	goto a1
b6:
	ai = 383
	ak = d
	am = f
	goto f
dR:
	Us = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Us
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(Us))))
	if uint32(kV) <= 79 {
		goto yy
	}
	if 105 < uint32(kV) {
		goto yx
	}
	if kV != 105 {
		goto a1
	}
yz:
	Ut = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ut
	kW = 1
	amP = int32(*(*uint8)(unsafe.Add(a, uint32(Ut))))
	if amP&223 != 78 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Uu = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Uu
	amQ = int32(*(*uint8)(unsafe.Add(a, uint32(Uu))))
	if amQ&223 != 65 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Uv = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Uv
	amR = int32(*(*uint8)(unsafe.Add(a, uint32(Uv))))
	if amR&223 != 82 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Uw = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Uw
	amS = int32(*(*uint8)(unsafe.Add(a, uint32(Uw))))
	if amS&223 != 89 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Ux = 0
	tz = Ux
yA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yX = tz + aK
	Uy = yX + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Uy
	if uint32(a3) <= uint32(yX+8) {
		h = Ux
		i = d
		goto b
	}
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(Uy))))
	if uint32(tA) <= 31 {
		goto yB
	}
	if tA == 32 {
		goto gV
	}
	if tA != 41 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Uz = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = tz + eG + Uz
	*(*int32)(unsafe.Add(a, _consts[1])) = yX + Uz
	if g == 0 {
		goto b6
	}
	m.StepsLeft = c - 1
	Fn4365(m, 8192, 8512955, 0)
	a = m.M
	c = m.StepsLeft
	amT = m.ExcPending
	if amT != 0 {
		goto d
	}
	amU = *(*int32)(unsafe.Add(a, _consts[22]))
	if amU != 0 {
		eL = d
		eM = f
		goto E
	}
	goto b6
bh:
	ai = 382
	ak = d
	am = f
	goto f
dS:
	Uk = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Uk
	jJ = 1
	amI = int32(*(*uint8)(unsafe.Add(a, uint32(Uk))))
	if amI&223 != 79 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Ul = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ul
	amJ = int32(*(*uint8)(unsafe.Add(a, uint32(Ul))))
	if amJ&223 != 85 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Um = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Um
	amK = int32(*(*uint8)(unsafe.Add(a, uint32(Um))))
	if amK&223 != 66 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Un = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Un
	amL = int32(*(*uint8)(unsafe.Add(a, uint32(Un))))
	if amL&223 != 76 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Uo = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Uo
	amM = int32(*(*uint8)(unsafe.Add(a, uint32(Uo))))
	if amM&223 != 69 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Up = 0
	tx = Up
yC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yW = tx + aK
	Uq = yW + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = Uq
	if uint32(a3) <= uint32(yW+8) {
		h = Up
		i = d
		goto b
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(Uq))))
	if uint32(ty) <= 31 {
		goto yD
	}
	if ty == 32 {
		goto gW
	}
	if ty != 41 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Ur = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = tx + eG + Ur
	*(*int32)(unsafe.Add(a, _consts[1])) = yW + Ur
	if g == 0 {
		goto bh
	}
	m.StepsLeft = c - 1
	Fn4365(m, 8192, 8512811, 0)
	a = m.M
	c = m.StepsLeft
	amN = m.ExcPending
	if amN != 0 {
		goto d
	}
	amO = *(*int32)(unsafe.Add(a, _consts[22]))
	if amO != 0 {
		eL = d
		eM = f
		goto E
	}
	goto bh
dT:
	Ud = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ud
	kU = 1
	amE = int32(*(*uint8)(unsafe.Add(a, uint32(Ud))))
	if amE&223 != 76 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Ue = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Ue
	amF = int32(*(*uint8)(unsafe.Add(a, uint32(Ue))))
	if amF&223 != 79 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Uf = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Uf
	amG = int32(*(*uint8)(unsafe.Add(a, uint32(Uf))))
	if amG&223 != 65 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Ug = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Ug
	amH = int32(*(*uint8)(unsafe.Add(a, uint32(Ug))))
	if amH&223 != 84 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Uh = 0
	tv = Uh
yE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yV = tv + aK
	Ui = yV + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Ui
	if uint32(a3) <= uint32(yV+7) {
		h = Uh
		i = d
		goto b
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(Ui))))
	if uint32(tw) <= 31 {
		goto yF
	}
	if tw == 32 {
		goto gX
	}
	if tw != 41 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Uj = 7
	*(*int32)(unsafe.Add(a, _consts[5])) = tv + eG + Uj
	*(*int32)(unsafe.Add(a, _consts[1])) = yV + Uj
	goto bh
dU:
	T2 = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = T2
	hq = 1
	amw = int32(*(*uint8)(unsafe.Add(a, uint32(T2))))
	if amw&223 != 78 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	T3 = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = T3
	amx = int32(*(*uint8)(unsafe.Add(a, uint32(T3))))
	if amx&223 != 84 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	T4 = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = T4
	T5 = int32(*(*uint8)(unsafe.Add(a, uint32(T4))))
	if T5&223 == 69 {
		goto yG
	}
	Uc = T5
	om = yM
yH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tu = Uc & 255
	if uint32(tu) <= 31 {
		goto yI
	}
	if tu != 32 {
		goto yJ
	}
yK:
	yU = b + om
	*(*int32)(unsafe.Add(a, _consts[1])) = yU
	if uint32(a3) <= uint32(yU+1) {
		cS = d
		goto u
	}
	amD = int32(*(*uint8)(unsafe.Add(a, uint32(yU))))
	Uc = amD
	om = om + 1
	goto yH
dV:
	TT = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = TT
	jI = 1
	amr = int32(*(*uint8)(unsafe.Add(a, uint32(TT))))
	if amr&223 != 66 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TU = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = TU
	ams = int32(*(*uint8)(unsafe.Add(a, uint32(TU))))
	if ams&223 != 74 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TV = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = TV
	amt = int32(*(*uint8)(unsafe.Add(a, uint32(TV))))
	if amt&223 != 69 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TW = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TW
	amu = int32(*(*uint8)(unsafe.Add(a, uint32(TW))))
	if amu&223 != 67 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TX = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = TX
	amv = int32(*(*uint8)(unsafe.Add(a, uint32(TX))))
	if amv&223 != 84 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TY = 0
	tq = TY
yL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yS = tq + aK
	TZ = yS + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = TZ
	if uint32(a3) <= uint32(yS+8) {
		h = TY
		i = d
		goto b
	}
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(TZ))))
	if uint32(tr) <= 31 {
		goto yM
	}
	if tr == 32 {
		goto gY
	}
	if tr != 41 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	T1 = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = tq + eG + T1
	*(*int32)(unsafe.Add(a, _consts[1])) = yS + T1
	ai = 385
	ak = d
	am = f
	goto f
dW:
	TN = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = TN
	ol = 1
	aml = int32(*(*uint8)(unsafe.Add(a, uint32(TN))))
	if aml&223 != 69 {
		y = U
		z = ol
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TO = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = TO
	amm = int32(*(*uint8)(unsafe.Add(a, uint32(TO))))
	if amm&223 != 65 {
		y = U
		z = ol
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TP = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = TP
	amn = int32(*(*uint8)(unsafe.Add(a, uint32(TP))))
	if amn&223 != 76 {
		y = U
		z = ol
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TQ = 0
	to = TQ
yN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yR = to + aK
	TR = yR + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TR
	if uint32(a3) <= uint32(yR+6) {
		h = TQ
		i = d
		goto b
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(TR))))
	if uint32(tp) <= 31 {
		goto yO
	}
	if tp == 32 {
		goto gZ
	}
	if tp != 41 {
		y = U
		z = ol
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TS = 6
	*(*int32)(unsafe.Add(a, _consts[5])) = to + eG + TS
	*(*int32)(unsafe.Add(a, _consts[1])) = yR + TS
	if g == 0 {
		goto bh
	}
	amo = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	amp = Fn498(m, amo, 8513943, 0)
	a = m.M
	c = m.StepsLeft
	amq = m.ExcPending
	if amq != 0 {
		goto d
	}
	eL = d
	eM = f
	goto E
dX:
	TF = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = TF
	jH = 1
	amg = int32(*(*uint8)(unsafe.Add(a, uint32(TF))))
	if amg&223 != 84 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TG = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = TG
	amh = int32(*(*uint8)(unsafe.Add(a, uint32(TG))))
	if amh&223 != 82 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TH = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = TH
	ami = int32(*(*uint8)(unsafe.Add(a, uint32(TH))))
	if ami&223 != 73 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TI = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TI
	amj = int32(*(*uint8)(unsafe.Add(a, uint32(TI))))
	if amj&223 != 78 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TJ = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = TJ
	amk = int32(*(*uint8)(unsafe.Add(a, uint32(TJ))))
	if amk&223 != 71 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TK = 0
	tm = TK
yP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yQ = tm + aK
	TL = yQ + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = TL
	if uint32(a3) <= uint32(yQ+8) {
		h = TK
		i = d
		goto b
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(TL))))
	if uint32(tn) <= 31 {
		goto yQ
	}
	if tn == 32 {
		goto g0
	}
	if tn != 41 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TM = 8
	*(*int32)(unsafe.Add(a, _consts[5])) = tm + eG + TM
	*(*int32)(unsafe.Add(a, _consts[1])) = yQ + TM
	goto b6
dY:
	Ty = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Ty
	kT = 1
	amc = int32(*(*uint8)(unsafe.Add(a, uint32(Ty))))
	if amc&223 != 78 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Tz = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Tz
	amd = int32(*(*uint8)(unsafe.Add(a, uint32(Tz))))
	if amd&223 != 83 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TA = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = TA
	ame = int32(*(*uint8)(unsafe.Add(a, uint32(TA))))
	if ame&223 != 69 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TB = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = TB
	amf = int32(*(*uint8)(unsafe.Add(a, uint32(TB))))
	if amf&223 != 84 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TC = 0
	tk = TC
yR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yP = tk + aK
	TD = yP + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = TD
	if uint32(a3) <= uint32(yP+7) {
		h = TC
		i = d
		goto b
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(TD))))
	if uint32(tl) <= 31 {
		goto yS
	}
	if tl == 32 {
		goto g1
	}
	if tl != 41 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	TE = 7
	*(*int32)(unsafe.Add(a, _consts[5])) = tk + eG + TE
	*(*int32)(unsafe.Add(a, _consts[1])) = yP + TE
	ai = 387
	ak = d
	am = f
	goto f
dZ:
	Tt = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Tt
	ok = 1
	al9 = int32(*(*uint8)(unsafe.Add(a, uint32(Tt))))
	if al9&223 != 79 {
		y = U
		z = ok
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Tu = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Tu
	ama = int32(*(*uint8)(unsafe.Add(a, uint32(Tu))))
	if ama&223 != 73 {
		y = U
		z = ok
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Tv = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = Tv
	amb = int32(*(*uint8)(unsafe.Add(a, uint32(Tv))))
	if amb&223 != 68 {
		y = U
		z = ok
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	ti = eG
yT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yO = b + ti
	Tw = yO + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Tw
	if uint32(a3) <= uint32(yO+6) {
		cS = d
		goto u
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(Tw))))
	if uint32(tj) <= 31 {
		goto yU
	}
	if tj == 32 {
		goto g2
	}
	if tj != 41 {
		y = U
		z = ok
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Tx = 6
	*(*int32)(unsafe.Add(a, _consts[5])) = ti + Tx
	*(*int32)(unsafe.Add(a, _consts[1])) = yO + Tx
	ai = 388
	ak = d
	am = f
	goto f
dQ:
	Tm = aK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = Tm
	kS = 1
	al5 = int32(*(*uint8)(unsafe.Add(a, uint32(Tm))))
	if al5&223 != 82 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Tn = aK + 3
	*(*int32)(unsafe.Add(a, _consts[1])) = Tn
	al6 = int32(*(*uint8)(unsafe.Add(a, uint32(Tn))))
	if al6&223 != 82 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	To = aK + 4
	*(*int32)(unsafe.Add(a, _consts[1])) = To
	al7 = int32(*(*uint8)(unsafe.Add(a, uint32(To))))
	if al7&223 != 65 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Tp = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = Tp
	al8 = int32(*(*uint8)(unsafe.Add(a, uint32(Tp))))
	if al8&223 != 89 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Tq = 0
	tg = Tq
yV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yN = tg + aK
	Tr = yN + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = Tr
	if uint32(a3) <= uint32(yN+7) {
		h = Tq
		i = d
		goto b
	}
	th = int32(*(*uint8)(unsafe.Add(a, uint32(Tr))))
	if uint32(th) <= 31 {
		goto yW
	}
	if th == 32 {
		goto g3
	}
	if th != 41 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Ts = 7
	*(*int32)(unsafe.Add(a, _consts[5])) = tg + eG + Ts
	*(*int32)(unsafe.Add(a, _consts[1])) = yN + Ts
	ai = 384
	ak = d
	am = f
	goto f
g3:
	tg = tg + 1
	goto yV
yW:
	if th != 9 {
		y = U
		z = kS
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto g3
g2:
	ti = ti + 1
	goto yT
yU:
	if tj != 9 {
		y = U
		z = ok
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto g2
g1:
	tk = tk + 1
	goto yR
yS:
	if tl != 9 {
		y = U
		z = kT
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto g1
g0:
	tm = tm + 1
	goto yP
yQ:
	if tn != 9 {
		y = U
		z = jH
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto g0
gZ:
	to = to + 1
	goto yN
yO:
	if tp != 9 {
		y = U
		z = ol
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto gZ
gY:
	tq = tq + 1
	goto yL
yM:
	if tr != 9 {
		y = U
		z = jI
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto gY
b7:
	ai = 381
	ak = d
	am = f
	goto f
yG:
	T6 = aK + 5
	*(*int32)(unsafe.Add(a, _consts[1])) = T6
	amy = int32(*(*uint8)(unsafe.Add(a, uint32(T6))))
	if amy&223 != 71 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	T7 = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = T7
	amz = int32(*(*uint8)(unsafe.Add(a, uint32(T7))))
	if amz&223 != 69 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	T8 = aK + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = T8
	amA = int32(*(*uint8)(unsafe.Add(a, uint32(T8))))
	if amA&223 != 82 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	T9 = 0
	ts = T9
yX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yT = ts + aK
	Ua = yT + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = Ua
	if uint32(a3) <= uint32(yT+9) {
		h = T9
		i = d
		goto b
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(Ua))))
	if uint32(tt) <= 31 {
		goto yY
	}
	if tt == 32 {
		goto g4
	}
	if tt != 41 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	Ub = 9
	*(*int32)(unsafe.Add(a, _consts[5])) = ts + eG + Ub
	*(*int32)(unsafe.Add(a, _consts[1])) = yT + Ub
	if g == 0 {
		goto b7
	}
	m.StepsLeft = c - 1
	Fn4365(m, 8192, 8512740, 0)
	a = m.M
	c = m.StepsLeft
	amB = m.ExcPending
	if amB != 0 {
		goto d
	}
	amC = *(*int32)(unsafe.Add(a, _consts[22]))
	if amC != 0 {
		eL = d
		eM = f
		goto E
	}
	goto b7
g4:
	ts = ts + 1
	goto yX
yY:
	if tt != 9 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto g4
yJ:
	if tu != 41 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = om
	*(*int32)(unsafe.Add(a, _consts[1])) = b + om
	goto b7
yI:
	if tu != 9 {
		y = U
		z = hq
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto yK
gX:
	tv = tv + 1
	goto yE
yF:
	if tw != 9 {
		y = U
		z = kU
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto gX
gW:
	tx = tx + 1
	goto yC
yD:
	if ty != 9 {
		y = U
		z = jJ
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto gW
yy:
	if kV == 73 {
		goto yz
	}
	if kV != 79 {
		goto a1
	}
	goto gU
gV:
	tz = tz + 1
	goto yA
yB:
	if tA != 9 {
		y = U
		z = kW
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto gV
b8:
	ai = 386
	ak = d
	am = f
	goto f
ys:
	UE = aK + 6
	*(*int32)(unsafe.Add(a, _consts[1])) = UE
	amX = int32(*(*uint8)(unsafe.Add(a, uint32(UE))))
	if amX&223 != 65 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	UF = aK + 7
	*(*int32)(unsafe.Add(a, _consts[1])) = UF
	amY = int32(*(*uint8)(unsafe.Add(a, uint32(UF))))
	if amY&223 != 78 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	UG = 0
	tB = UG
yZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	yY = tB + aK
	UH = yY + 8
	*(*int32)(unsafe.Add(a, _consts[1])) = UH
	if uint32(a3) <= uint32(yY+9) {
		h = UG
		i = d
		goto b
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(UH))))
	if uint32(tC) <= 31 {
		goto y0
	}
	if tC == 32 {
		goto g5
	}
	if tC != 41 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	UI = 9
	*(*int32)(unsafe.Add(a, _consts[5])) = tB + eG + UI
	*(*int32)(unsafe.Add(a, _consts[1])) = yY + UI
	if g == 0 {
		goto b8
	}
	m.StepsLeft = c - 1
	Fn4365(m, 8192, 8512883, 0)
	a = m.M
	c = m.StepsLeft
	amZ = m.ExcPending
	if amZ != 0 {
		goto d
	}
	am0 = *(*int32)(unsafe.Add(a, _consts[22]))
	if am0 != 0 {
		eL = d
		eM = f
		goto E
	}
	goto b8
g5:
	tB = tB + 1
	goto yZ
y0:
	if tC != 9 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto g5
yv:
	if tD != 41 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = on
	*(*int32)(unsafe.Add(a, _consts[1])) = b + on
	goto b8
yu:
	if tD != 9 {
		y = U
		z = iz
		A = p
		B = T
		C = s
		D = q
		goto c
	}
	goto yw
bi:
	UY = 269
	UZ = *(*int32)(unsafe.Add(a, _consts[11]))
	if UZ == 0 {
		c9 = F
		cX = g
		cY = UY
		cZ = d
		c0 = f
		goto v
	}
	U0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = U0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = U0
	U1 = *(*int32)(unsafe.Add(a, uint32(F)))
	U2 = U1 + 16
	ank = *(*int32)(unsafe.Add(a, uint32(U1)+12))
	m.StepsLeft = c - 1
	anl = m.T0[UZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, d+40, d+56, U2, ank)
	a = m.M
	c = m.StepsLeft
	anm = m.ExcPending
	if anm != 0 {
		goto d
	}
	ann = *(*int32)(unsafe.Add(a, uint32(d)+40))
	oq = *(*int32)(unsafe.Add(a, uint32(d)+56))
	m.StepsLeft = c - 1
	k0 = Fn4873(m, oq&-8+24)
	a = m.M
	c = m.StepsLeft
	ano = m.ExcPending
	if ano != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k0)+12)) = oq
	*(*int32)(unsafe.Add(a, uint32(k0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k0))) = 94489280513
	U3 = k0 + 16
	if oq != 0 {
		goto y1
	}
y2:
	anp = 0
	*(*uint8)(unsafe.Add(a, uint32(oq+U3))) = uint8(anp)
	U4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if U2 != U4 {
		goto y3
	}
y4:
	tH = *(*int32)(unsafe.Add(a, uint32(F)))
	anr = int32(*(*uint8)(unsafe.Add(a, uint32(tH)+4)))
	if anr&64 != 0 {
		goto g6
	}
	ans = *(*int32)(unsafe.Add(a, uint32(tH)))
	U5 = ans - 1
	*(*int32)(unsafe.Add(a, uint32(tH))) = U5
	if U5 != 0 {
		goto g6
	}
	m.StepsLeft = c - 1
	Fn4827(m, tH)
	a = m.M
	c = m.StepsLeft
	ant = m.ExcPending
	if ant != 0 {
		goto d
	}
g6:
	*(*int32)(unsafe.Add(a, uint32(F))) = k0
	anu = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	if anu&64 != 0 {
		goto y5
	}
	U6 = 262
y6:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = U6
	c9 = F
	cX = g
	cY = UY
	cZ = d
	c0 = f
	goto v
y7:
	UR = UO
	kY = tF
	oo = am6
y8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	US = int32(*(*uint8)(unsafe.Add(a, uint32(kY))))
	switch US - 10 {
	case 0:
		goto g7
	case 1, 2:
		tG = oo
		goto bj
	case 3:
		goto y9
	default:
	}
	if US != 92 {
		tG = oo
		goto bj
	}
	kZ = kY
	gt = kY
za:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(kZ) < uint32(tF+UO) {
		goto zb
	}
	ani = 0
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(ani)
	UU = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(UU)+12)) = gt - UU - 16
	goto bi
zc:
	if jL == 0 {
		goto zd
	}
	UQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+y1)+1)))
	switch UQ - 10 {
	case 0, 3:
		goto ze
	default:
	}
zf:
	anb = *(*int32)(unsafe.Add(a, uint32(UQ<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(F))) = anb
	goto bi
iY:
	am3 = int32(*(*uint8)(unsafe.Add(a, uint32(jK))))
	tE = jK + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = tE
	if am3 == 39 {
		goto zg
	}
	am7 = int32(*(*uint8)(unsafe.Add(a, uint32(jK))))
	if base.B2i32(am7 != 92)|base.B2i32(uint32(bW) <= uint32(tE)) != 0 {
		jK = tE
		goto dP
	}
	UP = jK + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = UP
	jK = UP
	goto dP
zg:
	UM = tE - b
	*(*int32)(unsafe.Add(a, _consts[5])) = UM
	UN = 2
	jL = UM - y1 - UN
	if uint32(jL) < uint32(UN) {
		goto zc
	}
	m.StepsLeft = c - 1
	kX = Fn4873(m, jL&-8+24)
	a = m.M
	c = m.StepsLeft
	am4 = m.ExcPending
	if am4 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(kX)+12)) = jL
	*(*int32)(unsafe.Add(a, uint32(kX)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(kX))) = 94489280513
	tF = kX + 16
	if jL != 0 {
		goto zh
	}
zi:
	am5 = 0
	*(*uint8)(unsafe.Add(a, uint32(jL+tF))) = uint8(am5)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = kX
	UO = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	am6 = *(*int32)(unsafe.Add(a, _consts[0]))
	goto y7
zh:
	base.MemoryCopy(m, tF, b+y1+1, jL)
	goto zi
zd:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 6
	am8 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(F))) = am8
	goto bi
ze:
	am9 = 11294912
	ana = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = ana + 1
	goto zf
bj:
	UW = 1
	UX = UR - UW
	if UX != 0 {
		UR = UX
		kY = kY + UW
		oo = tG
		goto y8
	}
	goto bi
g7:
	UV = oo + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = UV
	tG = UV
	goto bj
y9:
	anj = int32(*(*uint8)(unsafe.Add(a, uint32(kY+1))))
	if anj == 10 {
		tG = oo
		goto bj
	}
	goto g7
zb:
	UT = int32(*(*uint8)(unsafe.Add(a, uint32(kZ))))
	if UT == 92 {
		goto zj
	}
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(UT)
	op = kZ
	y4 = gt + 1
g8:
	ane = int32(*(*uint8)(unsafe.Add(a, uint32(op))))
	switch ane - 10 {
	case 0:
		goto g9
	default:
	case 3:
		goto zk
	}
ha:
	kZ = op + 1
	gt = y4
	goto za
zj:
	y2 = kZ + 1
	y3 = int32(*(*uint8)(unsafe.Add(a, uint32(kZ)+1)))
	if base.B2i32(y3 != 92)&base.B2i32(y3 != 39) != 0 {
		anc = 92
		*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(anc)
		and = int32(*(*uint8)(unsafe.Add(a, uint32(y2))))
		*(*uint8)(unsafe.Add(a, uint32(gt)+1)) = uint8(and)
		op = y2
		y4 = gt + 2
		goto g8
	}
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(y3)
	op = y2
	y4 = gt + 1
	goto g8
g9:
	ang = 11294912
	anh = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = anh + 1
	goto ha
zk:
	anf = int32(*(*uint8)(unsafe.Add(a, uint32(op)+1)))
	if anf == 10 {
		goto ha
	}
	goto g9
y1:
	base.MemoryCopy(m, U3, ann, oq)
	goto y2
y3:
	m.StepsLeft = c - 1
	Fn4827(m, U4)
	a = m.M
	c = m.StepsLeft
	anq = m.ExcPending
	if anq != 0 {
		goto d
	}
	goto y4
y5:
	U6 = 6
	goto y6
aF:
	bb = F
	bc = g
	fM = jM
	bd = U
	k1 = fL
	dt = 0
	bv = a3
	ch = bz
	be = dy
	aH = d
	bf = p
	bg = cT
	bh = T
	bi = s
	bj = q
	a4 = f
	bk = c1
	bl = dp
	bm = dg
	bn = do
zl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	y5 = k1 & 255
	if uint32(y5) <= 32 {
		goto zm
	}
	if uint32(y5) <= 36 {
		goto zn
	}
	y6 = k1 & 255
	if uint32(y6) < 46 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if y6 == 46 {
		goto zo
	}
	if uint32(y6) < 48 {
		goto zp
	}
	V = bb
	r = bc
	W = bd
	v = dt
	X = be
	n = aH
	Y = bf
	Z = bg
	aa = bh
	ab = bi
	ac = bj
	o = a4
	ad = bk
	ae = bl
	af = bm
	ag = bn
	goto e
iW:
	if uint32(fL) <= 12 {
		goto zq
	}
	if fL == 32 {
		goto aF
	}
	if fL != 13 {
		pB = b
		pC = jM
		pD = d
		pE = f
		goto au
	}
	goto aF
zq:
	if uint32((fL-9)&255) < 2 {
		goto aF
	}
	pB = b
	pC = jM
	pD = d
	pE = f
	goto au
iX:
	if uint32(fL) < 37 {
		goto aF
	}
	if fL != 38 {
		pB = b
		pC = jM
		pD = d
		pE = f
		goto au
	}
	U7 = 2
	*(*int32)(unsafe.Add(a, _consts[5])) = U7
	*(*int32)(unsafe.Add(a, _consts[1])) = b + U7
	ai = 369
	ak = d
	am = f
	goto f
K:
	zq = fm + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = zq
	if uint32(fn) <= uint32(fm+4) {
		cS = fo
		goto u
	}
	anM = int32(*(*uint8)(unsafe.Add(a, uint32(zq))))
	bb = fQ
	bc = fR
	fM = zq
	bd = fS
	k1 = anM
	dt = fT
	bv = fn
	ch = fU
	be = fV
	aH = fo
	bf = fW
	bg = fX
	bh = fY
	bi = fZ
	bj = f0
	a4 = f1
	bk = f2
	bl = f3
	bm = f4
	bn = gc
	goto zl
zm:
	if uint32(y5) <= 12 {
		goto zr
	}
	U9 = k1 & 255
	if base.B2i32(U9 == 13)|base.B2i32(U9 == 32) != 0 {
		fQ = bb
		fR = bc
		fm = fM
		fS = bd
		fT = dt
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	V = bb
	r = bc
	W = bd
	v = dt
	X = be
	n = aH
	Y = bf
	Z = bg
	aa = bh
	ab = bi
	ac = bj
	o = a4
	ad = bk
	ae = bl
	af = bm
	ag = bn
	goto e
zr:
	if uint32((k1-9)&255) < 2 {
		fQ = bb
		fR = bc
		fm = fM
		fS = bd
		fT = dt
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	V = bb
	r = bc
	W = bd
	v = dt
	X = be
	n = aH
	Y = bf
	Z = bg
	aa = bh
	ab = bi
	ac = bj
	o = a4
	ad = bk
	ae = bl
	af = bm
	ag = bn
	goto e
ab:
	h = ch
	i = aH
	goto b
hb:
	zm = Vm
	Vn = Vk
	Vo = Vl
hc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if zm == 0 {
		goto zs
	}
	tU = Vo + 1
zt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = tU
	zo = tU + 1
	if uint32(bv) <= uint32(zo) {
		cS = aH
		goto u
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(tU))))
	anL = int32(*(*uint8)(unsafe.Add(a, uint32(zp)+uint32(_consts[47]))))
	if anL&64 != 0 {
		tU = zo
		goto zt
	}
	Vq = zo - 1
	if zp == 47 {
		fQ = bb
		fR = bc
		fm = Vq
		fS = bd
		fT = tS
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	if zp == 0 {
		V = bb
		r = bc
		W = bd
		v = tS
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	zm = 0
	Vn = Vq
	goto hc
H:
	Vk = fj
	Vl = fk
	tS = fl
	Vm = 0
	goto hb
hd:
	fj = zl
	fk = zl
	fl = Vj
	goto H
F:
	tR = eI + 1
zu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = tR
	zk = tR + 1
	if uint32(bv) <= uint32(zk) {
		cS = aH
		goto u
	}
	Vi = int32(*(*uint8)(unsafe.Add(a, uint32(tR))))
	anJ = int32(*(*uint8)(unsafe.Add(a, uint32(Vi)+uint32(_consts[47]))))
	if anJ&2 != 0 {
		tR = zk
		goto zu
	}
	if Vi == 0 {
		V = bb
		r = bc
		W = bd
		v = en
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	fQ = bb
	fR = bc
	fm = zk - 1
	fS = bd
	fT = en
	fn = bv
	fU = ch
	fV = be
	fo = aH
	fW = bf
	fX = bg
	fY = bh
	fZ = bi
	f0 = bj
	f1 = a4
	f2 = bk
	f3 = bl
	f4 = bm
	gc = bn
	goto K
he:
	gu = or
	cu = dt
bk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fN = gu + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fN
	du = gu + 2
	if uint32(bv) <= uint32(du) {
		goto ab
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	if uint32(ff) <= 31 {
		goto zv
	}
	if uint32(ff) <= 36 {
		goto zw
	}
	if uint32(ff) < 46 {
		eI = fN
		en = cu
		goto F
	}
	if ff != 46 {
		goto zx
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = du
	jN = gu + 3
	if uint32(bv) <= uint32(jN) {
		goto ab
	}
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if uint32(ou) <= 12 {
		goto zy
	}
	if ou == 13 {
		fQ = bb
		fR = bc
		fm = du
		fS = bd
		fT = cu
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	if ou != 46 {
		tP = du
		tQ = cu
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = jN
	if uint32(bv) <= uint32(gu+4) {
		goto ab
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	if 12 < uint32(ov) {
		goto zz
	}
	if ov == 10 {
		goto hf
	}
	if ov == 0 {
		V = bb
		r = bc
		W = bd
		v = cu
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = jN
	en = cu
	goto F
zp:
	tI = fM + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = tI
	if uint32(bv) <= uint32(fM+2) {
		cS = aH
		goto u
	}
	Vb = int32(*(*uint8)(unsafe.Add(a, uint32(tI))))
	if Vb == 42 {
		zl = tI
		Vj = dt
		goto hd
	}
	if Vb != 47 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = tI
	en = dt
	goto F
zo:
	*(*int32)(unsafe.Add(a, _consts[1])) = fM + 1
	anv = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+1)))
	if anv != 46 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fM + 2
	anw = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+2)))
	if anw != 46 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	k4 = aH
	k5 = a4
	goto aj
zA:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(or))))
	if uint32(os) <= 12 {
		goto zB
	}
	if os == 13 {
		goto he
	}
	if os == 91 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = or
	en = dt
	goto F
zn:
	Va = k1 & 255
	if uint32(Va) < 35 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if Va == 36 {
		k4 = aH
		k5 = a4
		goto aj
	}
	or = fM + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = or
	if uint32(fM+2) < uint32(bv) {
		goto zA
	}
	goto ab
zB:
	if os == 10 {
		goto he
	}
	if os == 0 {
		V = bb
		r = bc
		W = bd
		v = dt
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = or
	en = dt
	goto F
bl:
	eI = tP
	en = tQ
	goto F
hg:
	ox = zj + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ox
	*(*int32)(unsafe.Add(a, _consts[1])) = ox
	if uint32(bv) <= uint32(zj+2) {
		h = ch
		i = aH
		goto b
	}
	Vg = 26
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(ox))))
	anI = int32(*(*uint8)(unsafe.Add(a, uint32(Vh)+uint32(_consts[47]))))
	if anI&2 != 0 {
		tP = ox
		tQ = Vg
		goto bl
	}
	if Vh != 0 {
		fQ = bb
		fR = bc
		fm = ox
		fS = bd
		fT = Vg
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	k4 = aH
	k5 = a4
	goto aj
zC:
	if ot == 13 {
		fQ = bb
		fR = bc
		fm = du
		fS = bd
		fT = cu
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	tP = du
	tQ = cu
	goto bl
zD:
	if ov == 46 {
		zj = jN
		goto hg
	}
	eI = jN
	en = cu
	goto F
hf:
	fQ = bb
	fR = bc
	fm = jN
	fS = bd
	fT = cu
	fn = bv
	fU = ch
	fV = be
	fo = aH
	fW = bf
	fX = bg
	fY = bh
	fZ = bi
	f0 = bj
	f1 = a4
	f2 = bk
	f3 = bl
	f4 = bm
	gc = bn
	goto K
zz:
	if ov != 13 {
		goto zD
	}
	goto hf
zv:
	if uint32(ff) <= 9 {
		goto zE
	}
	switch ff - 10 {
	case 0, 3:
		fQ = bb
		fR = bc
		fm = fN
		fS = bd
		fT = cu
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	default:
		eI = fN
		en = cu
		goto F
	}
zE:
	if ff == 9 {
		gu = fN
		goto bk
	}
	if ff == 0 {
		V = bb
		r = bc
		W = bd
		v = cu
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = fN
	en = cu
	goto F
zw:
	if ff == 32 {
		gu = fN
		goto bk
	}
	if uint32(ff) < 35 {
		eI = fN
		en = cu
		goto F
	}
	if ff == 36 {
		zj = fN
		goto hg
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = du
	if uint32(bv) <= uint32(gu+3) {
		goto ab
	}
	Vc = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	anx = int32(*(*uint8)(unsafe.Add(a, uint32(Vc)+uint32(_consts[47]))))
	if anx&2 != 0 {
		tP = du
		tQ = cu
		goto bl
	}
	if Vc == 0 {
		V = bb
		r = bc
		W = bd
		v = cu
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	gu = du
	goto bk
zF:
	if ot != 42 {
		goto zC
	}
	bU = du
	bY = cu
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	tJ = bU + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = tJ
	if uint32(bv) <= uint32(bU+2) {
		goto ab
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint32(tJ))))
	anz = int32(*(*int8)(unsafe.Add(a, uint32(y7)+uint32(_consts[47]))))
	if anz < 0 {
		bU = tJ
		goto q
	}
	if y7 == 0 {
		V = bb
		r = bc
		W = bd
		v = bY
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	y8 = base.B2i32(uint32(y7) < 14)
	gv = tJ
	aA = bY
hh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if y8 == 0 {
		goto zG
	}
	fg = gv + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = fg
	bV = gv + 2
	if uint32(bv) <= uint32(bV) {
		h = ch
		i = aH
		goto b
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	anA = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[47]))))
	if anA&64 != 0 {
		tO = fg
		goto b9
	}
	if uint32(eH) <= 32 {
		goto zH
	}
	if uint32(eH) <= 36 {
		goto zI
	}
	if uint32(eH) < 46 {
		fj = fg
		fk = bV
		fl = aA
		goto H
	}
	if eH == 46 {
		goto zJ
	}
	if 48 <= uint32(eH) {
		fj = fg
		fk = bV
		fl = aA
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bV
	k2 = gv + 3
	if uint32(bv) <= uint32(k2) {
		h = ch
		i = aH
		goto b
	}
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if 42 < uint32(tK) {
		goto zK
	}
	if tK == 42 {
		goto zL
	}
	if tK == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	fj = bV
	fk = bV
	fl = aA
	goto H
zx:
	if 48 <= uint32(ff) {
		eI = fN
		en = cu
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = du
	if uint32(bv) <= uint32(gu+3) {
		goto ab
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if 12 < uint32(ot) {
		goto zF
	}
	if ot == 10 {
		fQ = bb
		fR = bc
		fm = du
		fS = bd
		fT = cu
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	if ot == 0 {
		V = bb
		r = bc
		W = bd
		v = cu
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = du
	en = cu
	goto F
zy:
	if ou == 10 {
		fQ = bb
		fR = bc
		fm = du
		fS = bd
		fT = cu
		fn = bv
		fU = ch
		fV = be
		fo = aH
		fW = bf
		fX = bg
		fY = bh
		fZ = bi
		f0 = bj
		f1 = a4
		f2 = bk
		f3 = bl
		f4 = bm
		gc = bn
		goto K
	}
	if ou == 0 {
		V = bb
		r = bc
		W = bd
		v = cu
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	eI = du
	en = cu
	goto F
zM:
	gu = fO
	cu = aA
	goto bk
zN:
	if jO != 47 {
		bU = fO
		bY = aA
		goto q
	}
	goto zM
ca:
	Vk = zg
	Vl = zh
	tS = zi
	Vm = 1
	goto hb
b9:
	zg = tO
	zh = tO
	zi = aA
	goto ca
hi:
	ow = tN + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = ow
	*(*int32)(unsafe.Add(a, _consts[1])) = ow
	if uint32(bv) <= uint32(tN+2) {
		h = ch
		i = aH
		goto b
	}
	Ve = 26
	Vf = int32(*(*uint8)(unsafe.Add(a, uint32(ow))))
	anH = int32(*(*uint8)(unsafe.Add(a, uint32(Vf)+uint32(_consts[47]))))
	if anH&4 != 0 {
		zl = ow
		Vj = Ve
		goto hd
	}
	if Vf == 0 {
		k4 = aH
		k5 = a4
		goto aj
	}
	zg = tN
	zh = ow
	zi = Ve
	goto ca
zO:
	*(*int32)(unsafe.Add(a, _consts[1])) = jQ
	if uint32(bv) <= uint32(gv+4) {
		h = ch
		i = aH
		goto b
	}
	zf = int32(*(*uint8)(unsafe.Add(a, uint32(jQ))))
	anG = int32(*(*uint8)(unsafe.Add(a, uint32(zf)+uint32(_consts[47]))))
	if anG&64 != 0 {
		tO = jQ
		goto b9
	}
	if zf == 46 {
		tN = jQ
		goto hi
	}
	if zf == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	fj = jQ
	fk = bV
	fl = aA
	goto H
I:
	y8 = 1
	gv = fh
	aA = fi
	goto hh
zG:
	fO = gv + 1
zP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = fO
	if uint32(bv) <= uint32(fO+1) {
		cS = aH
		goto u
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	if uint32(jO) <= 13 {
		goto zQ
	}
	if 42 < uint32(jO) {
		goto zN
	}
	if jO == 42 {
		fO = fO + 1
		goto zP
	}
	bU = fO
	bY = aA
	goto q
zQ:
	if uint32(jO) <= 9 {
		goto zR
	}
	switch jO - 10 {
	case 0, 3:
		fh = fO
		fi = aA
		goto I
	default:
		bU = fO
		bY = aA
		goto q
	}
zR:
	if jO == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	bU = fO
	bY = aA
	goto q
zH:
	if uint32(eH) <= 10 {
		goto zS
	}
	if eH == 13 {
		fh = fg
		fi = aA
		goto I
	}
	if eH != 32 {
		fj = fg
		fk = bV
		fl = aA
		goto H
	}
	fh = fg
	fi = aA
	goto I
zS:
	if eH == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if uint32(eH) < 9 {
		fj = fg
		fk = bV
		fl = aA
		goto H
	}
	fh = fg
	fi = aA
	goto I
zL:
	*(*int32)(unsafe.Add(a, _consts[1])) = k2
	if uint32(bv) <= uint32(gv+4) {
		h = ch
		i = aH
		goto b
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(k2))))
	anF = int32(*(*uint8)(unsafe.Add(a, uint32(ze)+uint32(_consts[47]))))
	if anF&64 != 0 {
		tO = k2
		goto b9
	}
	if ze == 47 {
		fh = k2
		fi = aA
		goto I
	}
	if ze == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	fj = k2
	fk = bV
	fl = aA
	goto H
ac:
	y8 = 0
	gv = jU
	aA = jV
	goto hh
zT:
	fP = bV
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	em = fP + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = em
	dv = fP + 2
	if uint32(bv) <= uint32(dv) {
		h = ch
		i = aH
		goto b
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if uint32(ee) <= 32 {
		goto zU
	}
	if uint32(ee) <= 41 {
		goto zV
	}
	if uint32(ee) <= 45 {
		goto zW
	}
	if ee == 46 {
		goto zX
	}
	if 48 <= uint32(ee) {
		bU = em
		bY = aA
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	gw = fP + 3
	if uint32(bv) <= uint32(gw) {
		h = ch
		i = aH
		goto b
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	anC = int32(*(*int8)(unsafe.Add(a, uint32(za)+uint32(_consts[47]))))
	if anC < 0 {
		tL = dv
		tM = aA
		goto bn
	}
	if za == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if uint32(za) < 14 {
		fh = dv
		fi = aA
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = gw
	if uint32(bv) <= uint32(fP+4) {
		cS = aH
		goto u
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if 13 < uint32(jR) {
		goto zY
	}
	if 9 < uint32(jR) {
		goto zZ
	}
	if jR == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	bU = gw
	bY = aA
	goto q
zK:
	if tK != 47 {
		fj = bV
		fk = bV
		fl = aA
		goto H
	}
	bU = bV
	bY = aA
	goto q
zJ:
	*(*int32)(unsafe.Add(a, _consts[1])) = bV
	jQ = gv + 3
	if uint32(bv) <= uint32(jQ) {
		h = ch
		i = aH
		goto b
	}
	y9 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	anB = int32(*(*uint8)(unsafe.Add(a, uint32(y9)+uint32(_consts[47]))))
	if anB&64 != 0 {
		zg = jQ
		zh = bV
		zi = aA
		goto ca
	}
	if y9 == 46 {
		goto zO
	}
	if y9 == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	fj = bV
	fk = bV
	fl = aA
	goto H
z0:
	if uint32(jP) <= 42 {
		goto z1
	}
	if jP == 91 {
		fj = bV
		fk = bV
		fl = aA
		goto H
	}
	bU = bV
	bY = aA
	goto q
z2:
	switch jP - 10 {
	case 0, 3:
		goto zT
	default:
		bU = bV
		bY = aA
		goto q
	}
zI:
	if uint32(eH) < 35 {
		fj = fg
		fk = bV
		fl = aA
		goto H
	}
	if eH == 36 {
		tN = fg
		goto hi
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = bV
	if uint32(bv) <= uint32(gv+3) {
		h = ch
		i = aH
		goto b
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if 13 < uint32(jP) {
		goto z0
	}
	if 9 < uint32(jP) {
		goto z2
	}
	if jP == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	bU = bV
	bY = aA
	goto q
z1:
	if jP != 42 {
		bU = bV
		bY = aA
		goto q
	}
	jU = bV
	jV = aA
	goto ac
z3:
	bU = gw
	bY = aA
	goto q
zU:
	if uint32(ee) <= 10 {
		goto z4
	}
	if ee == 32 {
		fP = em
		goto bm
	}
	if ee != 13 {
		bU = em
		bY = aA
		goto q
	}
	fh = em
	fi = aA
	goto I
z4:
	if ee == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if uint32(ee) < 9 {
		bU = em
		bY = aA
		goto q
	}
	if ee != 10 {
		fP = em
		goto bm
	}
	fh = em
	fi = aA
	goto I
zY:
	if uint32(jR) <= 42 {
		goto z5
	}
	if jR == 47 {
		fP = gw
		goto bm
	}
	goto z3
zZ:
	switch jR - 10 {
	case 0, 3:
		fh = gw
		fi = aA
		goto I
	default:
		bU = gw
		bY = aA
		goto q
	}
bn:
	bU = tL
	bY = tM
	goto q
hj:
	k3 = zc + 1
	*(*int32)(unsafe.Add(a, _consts[15])) = k3
	*(*int32)(unsafe.Add(a, _consts[1])) = k3
	if uint32(bv) <= uint32(zc+2) {
		h = ch
		i = aH
		goto b
	}
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(k3))))
	anE = int32(*(*int8)(unsafe.Add(a, uint32(zd)+uint32(_consts[47]))))
	if anE < 0 {
		goto z6
	}
	if zd == 0 {
		k4 = aH
		k5 = a4
		goto aj
	}
	Vd = 26
	if 14 <= uint32(zd) {
		jU = k3
		jV = Vd
		goto ac
	}
	fh = k3
	fi = Vd
	goto I
zX:
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	gx = fP + 3
	if uint32(bv) <= uint32(gx) {
		h = ch
		i = aH
		goto b
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if uint32(jS) <= 13 {
		goto z7
	}
	if uint32(jS) <= 42 {
		goto z8
	}
	if jS != 46 {
		tL = dv
		tM = aA
		goto bn
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = gx
	if uint32(bv) <= uint32(fP+4) {
		h = ch
		i = aH
		goto b
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	if uint32(jT) <= 13 {
		goto z9
	}
	if uint32(jT) <= 42 {
		goto Aa
	}
	if jT != 46 {
		bU = gx
		bY = aA
		goto q
	}
	zc = gx
	goto hj
Ab:
	*(*int32)(unsafe.Add(a, _consts[1])) = dv
	if uint32(bv) <= uint32(fP+3) {
		h = ch
		i = aH
		goto b
	}
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	anD = int32(*(*int8)(unsafe.Add(a, uint32(zb)+uint32(_consts[47]))))
	if anD < 0 {
		tL = dv
		tM = aA
		goto bn
	}
	if zb == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	if 14 <= uint32(zb) {
		jU = dv
		jV = aA
		goto ac
	}
	fP = dv
	goto bm
zV:
	if uint32(ee) < 35 {
		bU = em
		bY = aA
		goto q
	}
	if ee == 35 {
		goto Ab
	}
	if 37 <= uint32(ee) {
		bU = em
		bY = aA
		goto q
	}
	zc = em
	goto hj
zW:
	if ee != 42 {
		bU = em
		bY = aA
		goto q
	}
	jU = em
	jV = aA
	goto ac
z7:
	if uint32(jS) <= 9 {
		goto Ac
	}
	switch jS - 10 {
	case 0, 3:
		fh = dv
		fi = aA
		goto I
	default:
		bU = dv
		bY = aA
		goto q
	}
Ac:
	if jS == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	bU = dv
	bY = aA
	goto q
z8:
	if jS != 42 {
		bU = dv
		bY = aA
		goto q
	}
	jU = dv
	jV = aA
	goto ac
z9:
	if uint32(jT) <= 9 {
		goto Ad
	}
	switch jT - 10 {
	case 0, 3:
		fh = gx
		fi = aA
		goto I
	default:
		bU = gx
		bY = aA
		goto q
	}
Ad:
	if jT == 0 {
		V = bb
		r = bc
		W = bd
		v = aA
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	bU = gx
	bY = aA
	goto q
Aa:
	if jT != 42 {
		bU = gx
		bY = aA
		goto q
	}
	jU = gx
	jV = aA
	goto ac
z6:
	tL = k3
	tM = 26
	goto bn
z5:
	if jR != 42 {
		bU = gw
		bY = aA
		goto q
	}
	jU = gw
	jV = aA
	goto ac
zs:
	tT = Vn + 1
Ae:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = tT
	zn = tT + 1
	if uint32(bv) <= uint32(zn) {
		cS = aH
		goto u
	}
	Vp = int32(*(*uint8)(unsafe.Add(a, uint32(tT))))
	anK = int32(*(*uint8)(unsafe.Add(a, uint32(Vp)+uint32(_consts[47]))))
	if anK&4 != 0 {
		tT = zn
		goto Ae
	}
	if Vp == 0 {
		V = bb
		r = bc
		W = bd
		v = tS
		X = be
		n = aH
		Y = bf
		Z = bg
		aa = bh
		ab = bi
		ac = bj
		o = a4
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto e
	}
	zm = 1
	Vo = zn - 1
	goto hc
iS:
	if uint32(dw) <= 6 {
		goto Af
	}
	if uint32(dw) <= 9 {
		goto Ag
	}
	switch dw - 10 {
	case 0:
		Wl = cW
		Wm = cq
		Wn = cr
		Wo = cs
		goto dD
	default:
		Wq = cW
		Wr = cq
		Ws = cr
		Wt = cs
		goto dC
	case 2:
		WA = cW
		WB = cq
		WC = cr
		WD = cs
		goto dA
	}
Af:
	if uint32(dw) <= 3 {
		goto Ah
	}
	switch dw - 4 {
	case 0:
		acl = gy
		acm = cW
		acn = cq
		aco = cr
		acp = cs
		goto ct
	default:
		goto iJ
	case 2:
		oA = gy
		k8 = cW
		k9 = cq
		oB = Vr
		oC = Vs
		iD = cr
		oD = Vt
		oE = Vu
		oF = Vv
		oG = Vw
		oH = Vx
		la = cs
		oI = Vy
		oJ = Vz
		oK = VA
		pL = vq
		goto aZ
	}
Ah:
	if 1 < uint32(dw) {
		goto h2
	}
	if dw == 0 {
		anN = *(*int32)(unsafe.Add(a, _consts[2]))
		pB = anN
		pC = cq
		pD = cr
		pE = cs
		goto au
	}
	eN = cq
	eO = cr
	eP = cs
	goto D
Ag:
	switch dw - 7 {
	case 0:
	default:
		acb = cW
		acc = cq
		acd = cr
		ace = cs
		goto cv
	case 2:
		Wg = cW
		Wh = cq
		Wi = cr
		Wj = cs
		goto dE
	}
	anO = *(*int32)(unsafe.Add(a, _consts[2]))
	zO = anO
	zP = cq
	zQ = cr
	zR = cs
	goto bs
iT:
	if uint32(dw) <= 15 {
		goto Ai
	}
	switch dw - 16 {
	case 0:
		j3 = gy
		Ay = cW
		Az = cq
		iH = cr
		AA = cs
		aeq = vq
		goto ck
	default:
		W2 = cW
		W3 = cq
		W4 = cr
		W5 = cs
		goto dw
	case 2:
		oZ = gy
		o0 = cW
		o1 = cq
		o2 = cr
		o3 = cs
		goto aB
	}
Ai:
	switch dw - 13 {
	case 0:
		oT = gy
		oU = cW
		oV = cq
		oW = cr
		oX = cs
		goto aC
	default:
		iI = gy
		uK = cW
		AQ = cq
		hu = cr
		uL = cs
		aer = vq
		goto ci
	case 2:
		f6 = gy
		oN = cW
		V1 = cq
		hr = cr
		oO = cs
		goto dF
	}
iU:
	switch dw - 19 {
	case 0:
		W7 = cW
		W8 = cq
		W9 = cr
		Xa = cs
		goto dv
	default:
		lg = cW
		lh = cq
		li = cr
		lj = cs
		goto ai
	case 2:
		Xd = cW
		Xe = cq
		Xf = cr
		Xg = cs
		goto du
	}
iP:
	if uint32(v) <= 30 {
		goto Aj
	}
	if uint32(v) <= 33 {
		goto Ak
	}
	switch v - 34 {
	case 0:
		YE = r
		YF = cp
		YG = n
		YH = o
		goto dc
	default:
		YJ = r
		YK = cp
		YL = n
		YM = o
		goto db
	case 2:
		YO = r
		YP = cp
		YQ = n
		YR = o
		goto da
	}
Aj:
	if uint32(v) <= 27 {
		goto Al
	}
	switch v - 28 {
	case 0:
		XH = r
		XI = cp
		XJ = n
		XK = o
		goto do
	default:
		lk = r
		ll = cp
		lm = n
		ln = o
		goto ah
	case 2:
		XN = r
		XO = cp
		XP = n
		XQ = o
		goto dn
	}
Al:
	switch v - 25 {
	case 0:
		Xs = r
		Xt = cp
		Xu = n
		Xv = o
		goto dr
	default:
		k4 = n
		k5 = o
		goto aj
	case 2:
		XC = r
		XD = cp
		XE = n
		XF = o
		goto dp
	}
Ak:
	switch v - 31 {
	case 0:
		XS = r
		XT = cp
		XU = n
		XV = o
		goto dm
	default:
		XX = r
		XY = cp
		XZ = n
		X0 = o
		goto dl
	case 2:
		X7 = r
		X8 = cp
		X9 = n
		Ya = o
		goto dj
	}
iQ:
	if uint32(v) <= 39 {
		goto Am
	}
	switch v - 40 {
	case 0:
		Y8 = r
		Y9 = cp
		Za = n
		Zb = o
		goto c6
	default:
		Zi = r
		Zj = cp
		Zk = n
		Zl = o
		goto c4
	case 2:
		lo = r
		lp = cp
		lq = n
		lr = o
		goto ag
	}
Am:
	switch v - 37 {
	case 0:
		YT = r
		YU = cp
		YV = n
		YW = o
		goto c9
	default:
		YY = r
		YZ = cp
		Y0 = n
		Y1 = o
		goto c8
	case 2:
		Y3 = r
		Y4 = cp
		Y5 = n
		Y6 = o
		goto c7
	}
iR:
	switch v - 43 {
	case 0:
		ZE = r
		ZF = cp
		ZG = n
		ZH = o
		goto c0
	default:
		ZJ = r
		ZK = cp
		ZL = n
		ZM = o
		goto cZ
	case 2:
		ZO = r
		ZP = cp
		ZQ = n
		ZR = o
		goto cY
	}
iK:
	if uint32(by) <= 60 {
		goto An
	}
	if uint32(by) <= 66 {
		goto Ao
	}
	if uint32(by) <= 69 {
		goto Ap
	}
	switch by - 70 {
	case 0:
		abx = a5
		aby = a8
		abz = a6
		abA = a7
		goto cD
	default:
		Zs = a5
		Zt = a8
		Zu = a6
		Zv = a7
		goto c2
	case 2:
		acv = a5
		acw = a8
		acx = a6
		acy = a7
		goto cs
	}
An:
	if uint32(by) <= 54 {
		goto Aq
	}
	if uint32(by) <= 57 {
		goto Ar
	}
	switch by - 58 {
	case 0:
		aaz = a5
		aaA = a8
		aaB = a6
		aaC = a7
		goto cP
	default:
		aaE = a5
		aaF = a8
		aaG = a6
		aaH = a7
		goto cO
	case 2:
		aaJ = a5
		aaK = a8
		aaL = a6
		aaM = a7
		goto cN
	}
Aq:
	if uint32(by) <= 51 {
		goto As
	}
	switch by - 52 {
	case 0:
		ls = a5
		lt = a8
		lu = a6
		lv = a7
		goto af
	default:
		dG = a5
		dH = a6
		dI = a7
		goto z
	case 2:
		aag = a5
		aah = a8
		aai = a6
		aaj = a7
		goto cT
	}
As:
	switch by - 49 {
	case 0:
	default:
		o8 = a5
		o9 = a8
		pa = a6
		pb = a7
		goto az
	case 2:
		goto At
	}
	anQ = *(*int32)(unsafe.Add(a, _consts[2]))
	WP = a5
	zS = anQ
	WQ = a8
	WR = a6
	WS = a7
	goto dx
At:
	anP = *(*int32)(unsafe.Add(a, _consts[2]))
	Z9 = a5
	z2 = anP
	aaa = a8
	aab = a6
	aac = a7
	goto cU
Ar:
	switch by - 55 {
	case 0:
	default:
		aap = a5
		aaq = a8
		aar = a6
		aas = a7
		goto cR
	case 2:
		aau = a5
		aav = a8
		aaw = a6
		aax = a7
		goto cQ
	}
	anR = *(*int32)(unsafe.Add(a, _consts[2]))
	aal = a5
	z3 = anR
	aam = a8
	aan = a6
	aao = a7
	goto cS
Ao:
	if uint32(by) <= 63 {
		goto Au
	}
	switch by + -64 {
	case 0:
		pc = a5
		pd = a8
		pe = a6
		pf = a7
		goto ay
	default:
	case 2:
		pg = a5
		ph = a8
		pi = a6
		pj = a7
		goto ax
	}
	anS = *(*int32)(unsafe.Add(a, _consts[2]))
	aa9 = a5
	z4 = anS
	aba = a8
	abb = a6
	abc = a7
	goto cI
Au:
	switch by - 61 {
	case 0:
		aaO = a5
		aaP = a8
		aaQ = a6
		aaR = a7
		goto cM
	default:
		aaT = a5
		aaU = a8
		aaV = a6
		aaW = a7
		goto cL
	case 2:
		aaY = a5
		aaZ = a8
		aa0 = a6
		aa1 = a7
		goto cK
	}
Ap:
	switch by - 67 {
	case 0:
		abi = a5
		abj = a8
		abk = a6
		abl = a7
		goto cG
	default:
		abn = a5
		abo = a8
		abp = a6
		abq = a7
		goto cF
	case 2:
		abs = a5
		abt = a8
		abu = a6
		abv = a7
		goto cE
	}
iL:
	if uint32(by) <= 78 {
		goto Av
	}
	if uint32(by) <= 81 {
		goto Aw
	}
	switch by - 82 {
	case 0:
		abP = a5
		abQ = a8
		abR = a6
		abS = a7
		goto cz
	default:
		Zd = a5
		Ze = a8
		Zf = a6
		Zg = a7
		goto c5
	case 2:
		abC = a5
		abD = a8
		abE = a6
		abF = a7
		goto cC
	}
Av:
	if uint32(by) <= 75 {
		goto Ax
	}
	switch by - 76 {
	case 0:
		Zn = a5
		Zo = a8
		Zp = a6
		Zq = a7
		goto c3
	default:
		Zz = a5
		ZA = a8
		ZB = a6
		ZC = a7
		goto c1
	case 2:
		Wv = a5
		Ww = a8
		Wx = a6
		Wy = a7
		goto dB
	}
Ax:
	switch by - 73 {
	case 0:
		WF = a5
		WG = a8
		WH = a6
		WI = a7
		goto dz
	default:
		Xx = a5
		Xy = a8
		Xz = a6
		XA = a7
		goto dq
	case 2:
		Yq = a5
		Yr = a8
		Ys = a6
		Yt = a7
		goto df
	}
Aw:
	switch by - 79 {
	case 0:
		goto id
	default:
		goto ic
	case 2:
		Yc = a5
		Yd = a8
		Ye = a6
		Yf = a7
		goto di
	}
iM:
	if uint32(by) <= 87 {
		goto Ay
	}
	switch by - 88 {
	case 0:
		goto Az
	default:
		aa3 = a5
		aa4 = a8
		aa5 = a6
		aa6 = a7
		goto cJ
	case 2:
		goto AA
	}
Ay:
	switch by - 85 {
	case 0:
		acg = a5
		ach = a8
		aci = a6
		acj = a7
		goto cu
	default:
		X2 = a5
		X3 = a8
		X4 = a6
		X5 = a7
		goto dk
	case 2:
		Yv = a5
		Yw = a8
		Yx = a6
		Yy = a7
		goto de
	}
Az:
	anU = *(*int32)(unsafe.Add(a, _consts[2]))
	pk = zr
	pl = a5
	pm = anU
	pn = a8
	po = a6
	pp = a7
	goto aw
AA:
	anT = *(*int32)(unsafe.Add(a, _consts[2]))
	abd = a5
	z5 = anT
	abe = a8
	abf = a6
	abg = a7
	goto cH
iN:
	switch by - 91 {
	case 0:
		fr = a5
		eJ = a8
		fs = a6
		ft = a7
		goto G
	default:
	case 2:
		goto AB
	}
	anV = *(*int32)(unsafe.Add(a, _consts[2]))
	Yh = a5
	z0 = anV
	Yi = a8
	Yj = a6
	Yk = a7
	goto dh
AB:
	anW = *(*int32)(unsafe.Add(a, _consts[2]))
	YA = a5
	z1 = anW
	YB = a8
	YC = a6
	YD = a7
	goto dd
iB:
	anZ = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if anZ == 95 {
		goto AC
	}
	VH = 1
	tW = f5 - VH
	zs = 0
	tX = dx + VH
	if base.B2i32(tX&3 == zs)|base.B2i32(tW == zs) != 0 {
		jW = tX
		jX = tW
		oy = base.B2i32(tW != zs)
		goto a0
	}
	an0 = int32(*(*uint8)(unsafe.Add(a, uint32(tX))))
	if an0 == 95 {
		k6 = tX
		k7 = tW
		goto aE
	}
	VI = 2
	tY = f5 - VI
	zt = 0
	tZ = dx + VI
	if base.B2i32(tZ&3 == zt)|base.B2i32(tY == zt) != 0 {
		jW = tZ
		jX = tY
		oy = base.B2i32(tY != zt)
		goto a0
	}
	an1 = int32(*(*uint8)(unsafe.Add(a, uint32(tZ))))
	if an1 == 95 {
		k6 = tZ
		k7 = tY
		goto aE
	}
	zu = 3
	t0 = f5 - zu
	zv = 0
	t1 = dx + zu
	if base.B2i32(t1&zu == zv)|base.B2i32(t0 == zv) != 0 {
		jW = t1
		jX = t0
		oy = base.B2i32(t0 != zv)
		goto a0
	}
	an2 = int32(*(*uint8)(unsafe.Add(a, uint32(t1))))
	if an2 == 95 {
		k6 = t1
		k7 = t0
		goto aE
	}
	VJ = 4
	VK = f5 - VJ
	jW = dx + VJ
	jX = VK
	oy = base.B2i32(VK != 0)
	goto a0
AC:
	k6 = dx
	k7 = f5
	goto aE
iC:
	t2 = jW
	zw = jX
AD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an4 = *(*int32)(unsafe.Add(a, uint32(t2)))
	VL = an4 ^ 1600085855
	VM = -2139062144
	if (16843008-VL|VL)&VM != VM {
		k6 = t2
		k7 = zw
		goto aE
	}
	VN = 4
	VO = t2 + VN
	zx = zw - VN
	if 3 < uint32(zx) {
		t2 = VO
		zw = zx
		goto AD
	}
	VP = VO
	zy = zx
	goto iD
iF:
	VT = t3
	goto iG
iH:
	m.StepsLeft = c - 1
	t4 = Fn4882(m, dx, f5)
	a = m.M
	c = m.StepsLeft
	an6 = m.ExcPending
	if an6 != 0 {
		goto d
	}
	VU = fq + 40
	zz = t4
	oz = t4
AE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(zz))))
	if zA != 95 {
		goto AF
	}
	an7 = *(*int32)(unsafe.Add(a, uint32(VU)))
	*(*int32)(unsafe.Add(a, uint32(VU))) = an7 - 1
	VV = oz
AG:
	zz = zz + 1
	oz = VV
	goto AE
AH:
	m.StepsLeft = c - 1
	aqq = Fn286(m, t4, fq+56)
	a = m.M
	c = m.StepsLeft
	an9 = m.ExcPending
	if an9 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(fp)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(fp))) = aqq
	m.StepsLeft = c - 1
	Fn4827(m, t4)
	a = m.M
	c = m.StepsLeft
	aoa = m.ExcPending
	if aoa != 0 {
		goto d
	}
	goto iI
AI:
	an8 = 0
	*(*uint8)(unsafe.Add(a, uint32(oz))) = uint8(an8)
	goto AH
AF:
	if zA == 0 {
		goto AI
	}
	*(*uint8)(unsafe.Add(a, uint32(oz))) = uint8(zA)
	VV = oz + 1
	goto AG
ix:
	VY = zD + 1
	*(*int32)(unsafe.Add(a, _consts[1])) = VY
	zF = VY
	goto iy
iA:
	aop = int32(*(*uint8)(unsafe.Add(a, uint32(oM))))
	switch aop - 10 {
	case 0:
		goto hk
	default:
		zH = t5
	case 3:
		goto AJ
	}
hl:
	oM = oM + 1
	t5 = zH
	goto iz
hk:
	V0 = t5 + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = V0
	zH = V0
	goto hl
AJ:
	aoq = int32(*(*uint8)(unsafe.Add(a, uint32(oM+1))))
	if aoq == 10 {
		zH = t5
		goto hl
	}
	goto hk
ip:
	aor = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	if aor == 95 {
		goto AK
	}
	t7 = hs - 1
	zI = 0
	aei = 3
	t8 = lc + aei
	if base.B2i32(t8&aei == zI)|base.B2i32(t7 == zI) != 0 {
		jZ = t8
		j0 = t7
		oQ = base.B2i32(t7 != zI)
		goto aY
	}
	aos = int32(*(*uint8)(unsafe.Add(a, uint32(t8))))
	if aos == 95 {
		ld = t8
		le = t7
		goto aD
	}
	t9 = hs - 2
	zJ = 0
	ua = lc + 4
	if base.B2i32(ua&3 == zJ)|base.B2i32(t9 == zJ) != 0 {
		jZ = ua
		j0 = t9
		oQ = base.B2i32(t9 != zJ)
		goto aY
	}
	aot = int32(*(*uint8)(unsafe.Add(a, uint32(ua))))
	if aot == 95 {
		ld = ua
		le = t9
		goto aD
	}
	V4 = 3
	ub = hs - V4
	zK = 0
	uc = lc + 5
	if base.B2i32(uc&V4 == zK)|base.B2i32(ub == zK) != 0 {
		jZ = uc
		j0 = ub
		oQ = base.B2i32(ub != zK)
		goto aY
	}
	aou = int32(*(*uint8)(unsafe.Add(a, uint32(uc))))
	if aou == 95 {
		ld = uc
		le = ub
		goto aD
	}
	V5 = hs - 4
	jZ = lc + 6
	j0 = V5
	oQ = base.B2i32(V5 != 0)
	goto aY
AK:
	ld = oP
	le = hs
	goto aD
iq:
	ud = jZ
	zL = j0
AL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aow = *(*int32)(unsafe.Add(a, uint32(ud)))
	V6 = aow ^ 1600085855
	V7 = -2139062144
	if (16843008-V6|V6)&V7 != V7 {
		ld = ud
		le = zL
		goto aD
	}
	V8 = 4
	V9 = ud + V8
	zM = zL - V8
	if 3 < uint32(zM) {
		ud = V9
		zL = zM
		goto AL
	}
	Wa = V9
	zN = zM
	goto ir
it:
	uf = ue
	goto iu
ig:
	m.StepsLeft = c - 1
	zT = Fn4882(m, oS, oR)
	a = m.M
	c = m.StepsLeft
	aoz = m.ExcPending
	if aoz != 0 {
		goto d
	}
	WT = hr + 56
	zU = zT
	oY = zT
AM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	zV = int32(*(*uint8)(unsafe.Add(a, uint32(zU))))
	if zV != 95 {
		goto AN
	}
	aoA = *(*int32)(unsafe.Add(a, uint32(WT)))
	*(*int32)(unsafe.Add(a, uint32(WT))) = aoA - 1
	WU = oY
AO:
	zU = zU + 1
	oY = WU
	goto AM
AP:
	lf = zT
	goto ih
AQ:
	aoB = 0
	*(*uint8)(unsafe.Add(a, uint32(oY))) = uint8(aoB)
	goto AP
AN:
	if zV == 0 {
		goto AQ
	}
	*(*uint8)(unsafe.Add(a, uint32(oY))) = uint8(zV)
	WU = oY + 1
	goto AO
ii:
	WV = 260
	if uf != 0 {
		W1 = WV
		goto in
	}
	c9 = f6
	cX = oN
	cY = WV
	cZ = hr
	c0 = oO
	goto v
ij:
	zX = lf
	zZ = WX
	Bt = aek
	zW = zX
	zY = zZ
	Bs = Bt
AR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(248 <= uint32((zY-56)&255)) {
		WZ = zW
		ael = Bs
		goto ik
	}
	WY = zW + 1
	aoF = int32(*(*uint8)(unsafe.Add(a, uint32(WY))))
	zX = WY
	zZ = aoF
	Bt = base.F64_add(base.F64_add(base.F64_mul(Bs, float64(8)), base.F64_convert_i32_u(zY)), float64(-48))
	zW = zX
	zY = zZ
	Bs = Bt
	goto AR
il:
	*(*int32)(unsafe.Add(a, uint32(WW))) = WZ
	goto im
ia:
	Ac = fr
	acA = ug
	Ad = 282
	Ae = fs
	Af = ft
	goto cr
cx:
	abV = uh + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = abV
	z8 = abV
	goto cy
ib:
	aoN = int32(*(*uint8)(unsafe.Add(a, uint32(pq+1))))
	if aoN == 10 {
		z8 = uh
		goto cy
	}
	goto cx
h7:
	base.MemoryCopy(m, ab9, abZ, lw)
	goto h8
h3:
	acr = 0
	*(*int32)(unsafe.Add(a, uint32(ef)+56)) = acr
	*(*int32)(unsafe.Add(a, uint32(ef)+40)) = acr
	aoR = *(*int32)(unsafe.Add(a, _consts[2]))
	aoS = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = c - 1
	aoT = m.T0[acq].(func(*base.Module, int32, int32, int32, int32) int32)(m, ef+40, ef+56, aoR+ht, aoS-ht)
	a = m.M
	c = m.StepsLeft
	aoU = m.ExcPending
	if aoU != 0 {
		goto d
	}
	aoV = *(*int32)(unsafe.Add(a, uint32(ef)+40))
	ps = *(*int32)(unsafe.Add(a, uint32(ef)+56))
	m.StepsLeft = c - 1
	pt = Fn4873(m, ps&-8+24)
	a = m.M
	c = m.StepsLeft
	aoW = m.ExcPending
	if aoW != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(pt)+12)) = ps
	*(*int32)(unsafe.Add(a, uint32(pt)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(pt))) = 94489280513
	acs = pt + 16
	if ps != 0 {
		goto AS
	}
AT:
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(eo))) = pt
	aoX = 0
	*(*uint8)(unsafe.Add(a, uint32(ps+acs))) = uint8(aoX)
	aoY = *(*int32)(unsafe.Add(a, uint32(ef)+40))
	m.StepsLeft = c - 1
	Fn4827(m, aoY)
	a = m.M
	c = m.StepsLeft
	aoZ = m.ExcPending
	if aoZ != 0 {
		goto d
	}
	c9 = eo
	cX = iE
	cY = iG
	cZ = ef
	c0 = iF
	goto v
AS:
	base.MemoryCopy(m, acs, aoV, ps)
	goto AT
h4:
	ao2 = int32(*(*uint8)(unsafe.Add(a, uint32(act))))
	ao3 = *(*int32)(unsafe.Add(a, uint32(ao2<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(eo)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(eo))) = ao3
	c9 = eo
	cX = iE
	cY = iG
	cZ = ef
	c0 = iF
	goto v
h5:
	base.MemoryCopy(m, acu, act, lx)
	goto h6
hS:
	ao9 = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if ao9 == 95 {
		goto AU
	}
	acK = 1
	uq = f8 - acK
	Ai = 0
	ur = eK + acK
	if base.B2i32(ur&3 == Ai)|base.B2i32(uq == Ai) != 0 {
		j1 = ur
		j2 = uq
		pv = base.B2i32(uq != Ai)
		goto aW
	}
	apa = int32(*(*uint8)(unsafe.Add(a, uint32(ur))))
	if apa == 95 {
		ly = ur
		lz = uq
		goto av
	}
	acL = 2
	us = f8 - acL
	Aj = 0
	ut = eK + acL
	if base.B2i32(ut&3 == Aj)|base.B2i32(us == Aj) != 0 {
		j1 = ut
		j2 = us
		pv = base.B2i32(us != Aj)
		goto aW
	}
	apb = int32(*(*uint8)(unsafe.Add(a, uint32(ut))))
	if apb == 95 {
		ly = ut
		lz = us
		goto av
	}
	Ak = 3
	uu = f8 - Ak
	Al = 0
	uv = eK + Ak
	if base.B2i32(uv&Ak == Al)|base.B2i32(uu == Al) != 0 {
		j1 = uv
		j2 = uu
		pv = base.B2i32(uu != Al)
		goto aW
	}
	apc = int32(*(*uint8)(unsafe.Add(a, uint32(uv))))
	if apc == 95 {
		ly = uv
		lz = uu
		goto av
	}
	acM = 4
	acN = f8 - acM
	j1 = eK + acM
	j2 = acN
	pv = base.B2i32(acN != 0)
	goto aW
AU:
	ly = eK
	lz = f8
	goto av
hT:
	uw = j1
	Am = j2
AV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ape = *(*int32)(unsafe.Add(a, uint32(uw)))
	acO = ape ^ 1600085855
	acP = -2139062144
	if (16843008-acO|acO)&acP != acP {
		ly = uw
		lz = Am
		goto av
	}
	acQ = 4
	acR = uw + acQ
	An = Am - acQ
	if 3 < uint32(An) {
		uw = acR
		Am = An
		goto AV
	}
	acS = acR
	Ao = An
	goto hU
hW:
	uy = ux
	goto hX
hY:
	m.StepsLeft = c - 1
	Ap = Fn4882(m, eK, f8)
	a = m.M
	c = m.StepsLeft
	apg = m.ExcPending
	if apg != 0 {
		goto d
	}
	acW = f7 + 56
	Aq = Ap
	pw = Ap
AW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Ar = int32(*(*uint8)(unsafe.Add(a, uint32(Aq))))
	if Ar != 95 {
		goto AX
	}
	aph = *(*int32)(unsafe.Add(a, uint32(acW)))
	*(*int32)(unsafe.Add(a, uint32(acW))) = aph - 1
	acX = pw
AY:
	Aq = Aq + 1
	pw = acX
	goto AW
AZ:
	gA = Ap
	goto hZ
A0:
	api = 0
	*(*uint8)(unsafe.Add(a, uint32(pw))) = uint8(api)
	goto AZ
AX:
	if Ar == 0 {
		goto A0
	}
	*(*uint8)(unsafe.Add(a, uint32(pw))) = uint8(Ar)
	acX = pw + 1
	goto AY
hm:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	if uint32(acZ) <= 9 {
		goto A1
	}
	As = f7 + 40
	m.StepsLeft = c - 1
	apq = Fn6377(m, gA, As, 0)
	a = m.M
	c = m.StepsLeft
	apr = m.ExcPending
	if apr != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = apq
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = 4
	aps = *(*int32)(unsafe.Add(a, _consts[13]))
	if aps != 68 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	if Ah == 48 {
		goto A2
	}
	m.StepsLeft = c - 1
	aqs = Fn286(m, gA, f7+40)
	a = m.M
	c = m.StepsLeft
	apu = m.ExcPending
	if apu != 0 {
		goto d
	}
	aep = aqs
A3:
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(gz))) = aep
	Ax = 261
A4:
	if uy == 0 {
		c9 = gz
		cX = un
		cY = Ax
		cZ = f7
		c0 = uo
		goto v
	}
	m.StepsLeft = c - 1
	Fn4827(m, gA)
	a = m.M
	c = m.StepsLeft
	apv = m.ExcPending
	if apv != 0 {
		goto d
	}
	c9 = gz
	cX = un
	cY = Ax
	cZ = f7
	c0 = uo
	goto v
co:
	acZ = acY
	goto hm
A5:
	*(*int32)(unsafe.Add(a, uint32(f7)+56)) = lA
	acZ = lA
	goto hm
h1:
	apk = *(*int32)(unsafe.Add(a, _consts[14]))
	m.StepsLeft = c - 1
	apl = Fn498(m, apk, 8464940, 0)
	a = m.M
	c = m.StepsLeft
	apm = m.ExcPending
	if apm != 0 {
		goto d
	}
	if un == 0 {
		goto A5
	}
	if uy != 0 {
		goto A6
	}
A7:
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = 0
	eL = f7
	eM = uo
	goto E
A6:
	m.StepsLeft = c - 1
	Fn4827(m, gA)
	a = m.M
	c = m.StepsLeft
	apn = m.ExcPending
	if apn != 0 {
		goto d
	}
	goto A7
hn:
	Ax = 260
	goto A4
A1:
	if Ah == 48 {
		goto A8
	}
	ac0 = 10
A9:
	m.StepsLeft = c - 1
	apo = Fn6377(m, gA, f7+40, ac0)
	a = m.M
	c = m.StepsLeft
	app = m.ExcPending
	if app != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(gz)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(gz))) = apo
	goto hn
A8:
	ac0 = 8
	goto A9
A2:
	aen = float64(0)
	ac1 = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	if ac1 != 0 {
		goto Ba
	}
	ac3 = gA
	aeo = aen
Bb:
	if As != 0 {
		goto Bc
	}
Bd:
	aep = aeo
	goto A3
Ba:
	Au = gA
	Aw = ac1
	Bv = aen
	At = Au
	Av = Aw
	Bu = Bv
Be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !(248 <= uint32((Av-56)&255)) {
		ac3 = At
		aeo = Bu
		goto Bb
	}
	ac2 = At + 1
	apt = int32(*(*uint8)(unsafe.Add(a, uint32(ac2))))
	Au = ac2
	Aw = apt
	Bv = base.F64_add(base.F64_add(base.F64_mul(Bu, float64(8)), base.F64_convert_i32_u(Av)), float64(-48))
	At = Au
	Av = Aw
	Bu = Bv
	goto Be
Bc:
	*(*int32)(unsafe.Add(a, uint32(As))) = ac3
	goto Bd
Bf:
	*(*int32)(unsafe.Add(a, uint32(iH)+56)) = ep
	uA = 0
	if base.B2i32(f9&3 == uA)|base.B2i32(ep == uA) == uA {
		goto Bg
	}
	j4 = f9
	j5 = ep
	px = base.B2i32(ep != uA)
bo:
	if px == 0 {
		goto ho
	}
	apA = int32(*(*uint8)(unsafe.Add(a, uint32(j4))))
	if base.B2i32(95 == apA)|base.B2i32(uint32(j5) < 4) == 0 {
		goto Bh
	}
	adh = j4
	AH = j5
Bi:
	if AH == 0 {
		goto ho
	}
	lB = adh
	lC = AH
aS:
	uI = lB
	adi = lC
Bj:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apC = int32(*(*uint8)(unsafe.Add(a, uint32(uI))))
	if 95 == apC {
		goto Bk
	}
	adj = 1
	adk = adi - adj
	if adk != 0 {
		uI = uI + adj
		adi = adk
		goto Bj
	}
ho:
	AI = 0
Bl:
	if AI != 0 {
		goto Bm
	}
	uJ = ep
	gB = f9
Bn:
	if 8 <= uint32(uJ) {
		goto Bo
	}
	if uJ != 0 {
		goto hp
	}
	adr = 0
Bp:
	*(*int32)(unsafe.Add(a, uint32(j3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(j3))) = adr
	AP = 260
Bq:
	if AI == 0 {
		c9 = j3
		cX = Ay
		cY = AP
		cZ = iH
		c0 = AA
		goto v
	}
	m.StepsLeft = c - 1
	Fn4827(m, gB)
	a = m.M
	c = m.StepsLeft
	apM = m.ExcPending
	if apM != 0 {
		goto d
	}
	c9 = j3
	cX = Ay
	cY = AP
	cZ = iH
	c0 = AA
	goto v
cl:
	goto Bf
hR:
	f9 = Az
	goto cl
Bg:
	apw = int32(*(*uint8)(unsafe.Add(a, uint32(f9))))
	if apw == 95 {
		goto Br
	}
	ac9 = 1
	uB = ep - ac9
	AB = 0
	uC = f9 + ac9
	if base.B2i32(uC&3 == AB)|base.B2i32(uB == AB) != 0 {
		j4 = uC
		j5 = uB
		px = base.B2i32(uB != AB)
		goto bo
	}
	apx = int32(*(*uint8)(unsafe.Add(a, uint32(uC))))
	if apx == 95 {
		lB = uC
		lC = uB
		goto aS
	}
	ada = 2
	uD = ep - ada
	AC = 0
	uE = f9 + ada
	if base.B2i32(uE&3 == AC)|base.B2i32(uD == AC) != 0 {
		j4 = uE
		j5 = uD
		px = base.B2i32(uD != AC)
		goto bo
	}
	apy = int32(*(*uint8)(unsafe.Add(a, uint32(uE))))
	if apy == 95 {
		lB = uE
		lC = uD
		goto aS
	}
	AD = 3
	uF = ep - AD
	AE = 0
	uG = f9 + AD
	if base.B2i32(uG&AD == AE)|base.B2i32(uF == AE) != 0 {
		j4 = uG
		j5 = uF
		px = base.B2i32(uF != AE)
		goto bo
	}
	apz = int32(*(*uint8)(unsafe.Add(a, uint32(uG))))
	if apz == 95 {
		lB = uG
		lC = uF
		goto aS
	}
	adb = 4
	adc = ep - adb
	j4 = f9 + adb
	j5 = adc
	px = base.B2i32(adc != 0)
	goto bo
Br:
	lB = f9
	lC = ep
	goto aS
Bh:
	uH = j4
	AF = j5
Bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apB = *(*int32)(unsafe.Add(a, uint32(uH)))
	add = apB ^ 1600085855
	ade = -2139062144
	if (16843008-add|add)&ade != ade {
		lB = uH
		lC = AF
		goto aS
	}
	adf = 4
	adg = uH + adf
	AG = AF - adf
	if 3 < uint32(AG) {
		uH = adg
		AF = AG
		goto Bs
	}
	adh = adg
	AH = AG
	goto Bi
Bk:
	AI = uI
	goto Bl
Bm:
	m.StepsLeft = c - 1
	AJ = Fn4882(m, f9, ep)
	a = m.M
	c = m.StepsLeft
	apD = m.ExcPending
	if apD != 0 {
		goto d
	}
	adl = iH + 56
	AK = AJ
	py = AJ
Bt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(AK))))
	if AL != 95 {
		goto Bu
	}
	apE = *(*int32)(unsafe.Add(a, uint32(adl)))
	*(*int32)(unsafe.Add(a, uint32(adl))) = apE - 1
	adm = py
Bv:
	AK = AK + 1
	py = adm
	goto Bt
Bw:
	apG = *(*int32)(unsafe.Add(a, uint32(iH)+56))
	uJ = apG
	gB = AJ
	goto Bn
Bx:
	apF = 0
	*(*uint8)(unsafe.Add(a, uint32(py))) = uint8(apF)
	goto Bw
Bu:
	if AL == 0 {
		goto Bx
	}
	*(*uint8)(unsafe.Add(a, uint32(py))) = uint8(AL)
	adm = py + 1
	goto Bv
hp:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	m.StepsLeft = c - 1
	apK = Fn6377(m, gB, iH+40, 16)
	a = m.M
	c = m.StepsLeft
	apL = m.ExcPending
	if apL != 0 {
		goto d
	}
	adr = apK
	goto Bp
hq:
	adn = iH + 40
	apI = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if apI != 48 {
		AM = gB
		goto hr
	}
	apJ = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+1)))
	if apJ|32 != 120 {
		AM = gB
		goto hr
	}
	AM = gB + 2
hr:
	ado = gB
	AN = AM
	Bw = aeq
By:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(AN))))
	if lD == 0 {
		goto hs
	}
	adp = lD - 48
	if uint32(adp&255) < 10 {
		AO = adp
		goto ht
	}
	if uint32((lD-65)&255) <= 5 {
		goto Bz
	}
	if 5 < uint32((lD-97)&255) {
		goto hs
	}
	AO = lD - 87
ht:
	adq = AN + 1
	ado = adq
	AN = adq
	Bw = base.F64_add(base.F64_mul(Bw, float64(16)), base.F64_convert_i32_u(AO&255))
	goto By
Bo:
	if uJ != 8 {
		goto hq
	}
	apH = int32(*(*int8)(unsafe.Add(a, uint32(gB))))
	if 56 <= apH {
		goto hq
	}
	goto hp
BA:
	if adn != 0 {
		goto BB
	}
BC:
	*(*int32)(unsafe.Add(a, uint32(j3)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(j3))) = Bw
	AP = 261
	goto Bq
hs:
	goto BA
Bz:
	AO = lD - 55
	goto ht
BB:
	*(*int32)(unsafe.Add(a, uint32(adn))) = ado
	goto BC
BD:
	*(*int32)(unsafe.Add(a, uint32(hu)+56)) = eq
	uN = 0
	if base.B2i32(ga&3 == uN)|base.B2i32(eq == uN) == uN {
		goto BE
	}
	j6 = ga
	j7 = eq
	pz = base.B2i32(eq != uN)
bp:
	if pz == 0 {
		goto hu
	}
	apR = int32(*(*uint8)(unsafe.Add(a, uint32(j6))))
	if base.B2i32(95 == apR)|base.B2i32(uint32(j7) < 4) == 0 {
		goto BF
	}
	adF = j6
	AX = j7
BG:
	if AX == 0 {
		goto hu
	}
	lE = adF
	lF = AX
aT:
	uV = lE
	adG = lF
BH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apT = int32(*(*uint8)(unsafe.Add(a, uint32(uV))))
	if 95 == apT {
		goto BI
	}
	adH = 1
	adI = adG - adH
	if adI != 0 {
		uV = uV + adH
		adG = adI
		goto BH
	}
hu:
	uW = 0
BJ:
	if uW != 0 {
		goto BK
	}
	A1 = eq
	hv = ga
BL:
	if uint32(A1) <= 31 {
		goto BM
	}
	adN = hu + 40
	ap0 = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if ap0 != 48 {
		A2 = hv
		goto hv
	}
	ap1 = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+1)))
	if ap1|32 != 98 {
		A2 = hv
		goto hv
	}
	A2 = hv + 2
hv:
	adO = hv
	A3 = A2
	vr = aer
BN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	adP = int32(*(*uint8)(unsafe.Add(a, uint32(A3))))
	if adP&254 == 48 {
		goto BO
	}
	if adN != 0 {
		goto BP
	}
BQ:
	*(*int32)(unsafe.Add(a, uint32(iI)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(iI))) = vr
	adR = 261
	if uW == 0 {
		c9 = iI
		cX = uK
		cY = adR
		cZ = hu
		c0 = uL
		goto v
	}
	adS = adR
BR:
	m.StepsLeft = c - 1
	Fn4827(m, hv)
	a = m.M
	c = m.StepsLeft
	ap2 = m.ExcPending
	if ap2 != 0 {
		goto d
	}
	c9 = iI
	cX = uK
	cY = adS
	cZ = hu
	c0 = uL
	goto v
cj:
	goto BD
hP:
	ga = AQ
	goto cj
BE:
	apN = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if apN == 95 {
		goto BS
	}
	adx = 1
	uO = eq - adx
	AR = 0
	uP = ga + adx
	if base.B2i32(uP&3 == AR)|base.B2i32(uO == AR) != 0 {
		j6 = uP
		j7 = uO
		pz = base.B2i32(uO != AR)
		goto bp
	}
	apO = int32(*(*uint8)(unsafe.Add(a, uint32(uP))))
	if apO == 95 {
		lE = uP
		lF = uO
		goto aT
	}
	ady = 2
	uQ = eq - ady
	AS = 0
	uR = ga + ady
	if base.B2i32(uR&3 == AS)|base.B2i32(uQ == AS) != 0 {
		j6 = uR
		j7 = uQ
		pz = base.B2i32(uQ != AS)
		goto bp
	}
	apP = int32(*(*uint8)(unsafe.Add(a, uint32(uR))))
	if apP == 95 {
		lE = uR
		lF = uQ
		goto aT
	}
	AT = 3
	uS = eq - AT
	AU = 0
	uT = ga + AT
	if base.B2i32(uT&AT == AU)|base.B2i32(uS == AU) != 0 {
		j6 = uT
		j7 = uS
		pz = base.B2i32(uS != AU)
		goto bp
	}
	apQ = int32(*(*uint8)(unsafe.Add(a, uint32(uT))))
	if apQ == 95 {
		lE = uT
		lF = uS
		goto aT
	}
	adz = 4
	adA = eq - adz
	j6 = ga + adz
	j7 = adA
	pz = base.B2i32(adA != 0)
	goto bp
BS:
	lE = ga
	lF = eq
	goto aT
BF:
	uU = j6
	AV = j7
BT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	apS = *(*int32)(unsafe.Add(a, uint32(uU)))
	adB = apS ^ 1600085855
	adC = -2139062144
	if (16843008-adB|adB)&adC != adC {
		lE = uU
		lF = AV
		goto aT
	}
	adD = 4
	adE = uU + adD
	AW = AV - adD
	if 3 < uint32(AW) {
		uU = adE
		AV = AW
		goto BT
	}
	adF = adE
	AX = AW
	goto BG
BI:
	uW = uV
	goto BJ
BK:
	m.StepsLeft = c - 1
	AY = Fn4882(m, ga, eq)
	a = m.M
	c = m.StepsLeft
	apU = m.ExcPending
	if apU != 0 {
		goto d
	}
	adJ = hu + 56
	AZ = AY
	pA = AY
BU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A0 = int32(*(*uint8)(unsafe.Add(a, uint32(AZ))))
	if A0 != 95 {
		goto BV
	}
	apV = *(*int32)(unsafe.Add(a, uint32(adJ)))
	*(*int32)(unsafe.Add(a, uint32(adJ))) = apV - 1
	adK = pA
BW:
	AZ = AZ + 1
	pA = adK
	goto BU
BX:
	apX = *(*int32)(unsafe.Add(a, uint32(hu)+56))
	A1 = apX
	hv = AY
	goto BL
BY:
	apW = 0
	*(*uint8)(unsafe.Add(a, uint32(pA))) = uint8(apW)
	goto BX
BV:
	if A0 == 0 {
		goto BY
	}
	*(*uint8)(unsafe.Add(a, uint32(pA))) = uint8(A0)
	adK = pA + 1
	goto BW
BM:
	if A1 != 0 {
		goto BZ
	}
	adL = 0
B0:
	*(*int32)(unsafe.Add(a, uint32(iI)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(iI))) = adL
	adM = 260
	if uW != 0 {
		adS = adM
		goto BR
	}
	c9 = iI
	cX = uK
	cY = adM
	cZ = hu
	c0 = uL
	goto v
BZ:
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	m.StepsLeft = c - 1
	apY = Fn6377(m, hv, hu+40, 2)
	a = m.M
	c = m.StepsLeft
	apZ = m.ExcPending
	if apZ != 0 {
		goto d
	}
	adL = apY
	goto B0
BO:
	adQ = A3 + 1
	adO = adQ
	A3 = adQ
	vr = base.F64_add(base.F64_add(base.F64_add(vr, vr), base.F64_convert_i32_u(adP)), float64(-48))
	goto BN
BP:
	*(*int32)(unsafe.Add(a, uint32(adN))) = adO
	goto BQ
cg:
	*(*int32)(unsafe.Add(a, _consts[5])) = A5
	uX = F
	pG = g
	uY = hw
	uZ = U
	u0 = dy
	pH = d
	u1 = p
	u2 = cT
	u3 = T
	u4 = s
	u5 = q
	pI = f
	u6 = c1
	u7 = dp
	u8 = dg
	vs = do
	goto aV
B1:
	*(*int32)(unsafe.Add(a, _consts[1])) = pF
	goto cg
ch:
	goto B1
hL:
	switch adX - 10 {
	case 0, 3:
		goto ch
	default:
		goto hM
	}
hJ:
	if uint32(bW) <= uint32(gC) {
		gb = gC
		goto ad
	}
	ad7 = gb + 2
	*(*int32)(unsafe.Add(a, _consts[1])) = ad7
	gb = ad7
	goto ad
hI:
	ad6 = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	Ba = base.I32_extend8_s(ad6)
	if base.B2i32(Ba < 0)|base.B2i32(uint32((ad6&-33-65)&255) < 26)|base.B2i32(Ba == 95) != 0 {
		goto aU
	}
	if Ba&255 != 123 {
		gb = gC
		goto ad
	}
	goto aU
hH:
	ad3 = gC - b
	*(*int32)(unsafe.Add(a, _consts[5])) = ad3
	if ad2 != 34 {
		goto B2
	}
	ad4 = -2
B3:
	m.StepsLeft = c - 1
	aqd = Fn648(m, F, b+base.B2i32(ad2 != 34)+1, ad4+ad3, 34)
	a = m.M
	c = m.StepsLeft
	aqe = m.ExcPending
	if aqe != 0 {
		goto d
	}
	if aqd == 0 {
		goto B4
	}
	if g != 0 {
		goto B5
	}
	ad5 = 269
B6:
	ai = ad5
	ak = d
	am = f
	goto f
B2:
	ad4 = -3
	goto B3
B4:
	c9 = F
	cX = g
	cY = 269
	cZ = d
	c0 = f
	goto v
B5:
	ad5 = 412
	goto B6
hD:
	aqm = int32(*(*uint8)(unsafe.Add(a, uint32(pK))))
	switch aqm - 10 {
	case 0:
		goto hw
	default:
		Bd = vo
	case 3:
		goto B7
	}
hx:
	pK = pK + 1
	vo = Bd
	goto hC
hw:
	aef = vo + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = aef
	Bd = aef
	goto hx
B7:
	aqn = int32(*(*uint8)(unsafe.Add(a, uint32(pK+1))))
	if aqn == 10 {
		Bd = vo
		goto hx
	}
	goto hw
hE:
	aqo = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = c - 1
	m.T0[aeg].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, 397, f, b, aee, aqo)
	a = m.M
	c = m.StepsLeft
	goto hF
}
func Fn1574(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, aB, i, N, aC, u, aD, aE, O, P, aF, f, v, aG, aH, Q int32
	var R, aI, j, aJ, w, aK, S, T, aL, aM, aN, g, U, aO, V, W int32
	var aP, x, X, o, Y, Z, aa, aQ, e, d, c, p, aR, y, ab, ac int32
	var aS, ad, z, ae, af, ag, aT, ah, aU, ai, A, aj, ak, aV, h, aW int32
	var B, C, D, al, am, an, E, ao, F, q, aX, l, r, s, ap, aq int32
	var ar, k, G, H, I, J, aY, aZ, a0, a1, a2, t, K, L, as, at int32
	var au, av, aw, ax, ay, az, aA, a3 int32
	n = 0
	aB = m.G0
	i = aB - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = n
	N = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if N&-2 != 2 {
		goto m
	}
	u = l0 + 48
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if aD == 6 {
		goto n
	}
	O = 1
	m.StepsLeft = a - 1
	P = Fn678(m, u, O)
	b = m.M
	a = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if P == 0 {
		as = u
		at = O
		goto g
	}
	f = P
o:
	v = l0 - -64
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if aG == 6 {
		goto p
	}
	Q = 2
	m.StepsLeft = a - 1
	R = Fn678(m, v, Q)
	b = m.M
	a = m.StepsLeft
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if R == 0 {
		as = v
		at = Q
		goto g
	}
	j = R
q:
	if N == 2 {
		goto r
	}
	w = l0 + 80
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if aK == 4 {
		goto s
	}
	T = 3
	m.StepsLeft = a - 1
	aL = Fn685(m, w, i+12, T)
	b = m.M
	a = m.StepsLeft
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		au = w
		av = T
		aw = 0
		goto h
	}
	aN = *(*int32)(unsafe.Add(b, uint32(i)+12))
	g = aN
t:
	if 0 <= g {
		goto u
	}
	if g != -2147483648 {
		goto v
	}
w:
	m.StepsLeft = a - 1
	Fn668(m, 3, 8569574, 0)
	b = m.M
	a = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	m.G0 = i + 16
	m.StepsLeft = a
	return
i:
	m.StepsLeft = a - 1
	Fn661(m, aA, ay, 0, az, ax)
	b = m.M
	a = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
m:
	m.StepsLeft = a - 1
	Fn660(m, 2, 3)
	b = m.M
	a = m.StepsLeft
	aC = m.ExcPending
	if aC == 0 {
		ax = n
		ay = n
		az = n
		aA = 1
		goto i
	}
a:
	m.StepsLeft = a
	return
h:
	ax = au
	ay = av
	az = aw
	aA = 9
	goto i
g:
	au = as
	av = at
	aw = 4
	goto h
n:
	aE = *(*int32)(unsafe.Add(b, uint32(u)))
	f = aE
	goto o
p:
	aH = *(*int32)(unsafe.Add(b, uint32(v)))
	j = aH
	goto q
e:
	p = j + 16
	switch c {
	case 0:
		L = e
		goto f
	case 1:
		goto x
	default:
	}
	z = e - d
	ae = 0
	if ae < z {
		goto y
	}
	af = ae
z:
	if uint32(af) < uint32(c) {
		goto c
	}
	if base.B2i32(1023 < z)&base.B2i32(3 <= uint32(c)) == 0 {
		goto A
	}
	q = 0
	aX = m.G0
	l = aX - 1024
	m.G0 = l
	if uint32(e-d) <= uint32(c-1) {
		t = q
		goto d
	}
	r = q
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if r == 1024 {
		goto C
	}
	*(*int32)(unsafe.Add(b, uint32(r+l))) = c + 1
	r = r + 4
	goto B
j:
	aa = f + 16
	aQ = *(*int32)(unsafe.Add(b, uint32(j)+12))
	e = aa + Y
	d = aa + Z
	c = aQ
	goto e
r:
	aJ = *(*int32)(unsafe.Add(b, uint32(f)+12))
	Y = aJ
	Z = 0
	goto j
s:
	S = *(*int32)(unsafe.Add(b, uint32(w)))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = S
	g = S
	goto t
u:
	U = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if uint32(g) <= uint32(U) {
		Y = U
		Z = g
		goto j
	}
	m.StepsLeft = a - 1
	Fn668(m, 3, 8569574, 0)
	b = m.M
	a = m.StepsLeft
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
D:
	x = f + 16
	X = x + V
	o = *(*int32)(unsafe.Add(b, uint32(j)+12))
	if uint32(W) < uint32(o) {
		e = X
		d = x
		c = o
		goto e
	}
	e = X + g + o
	d = x
	c = o
	goto e
v:
	V = *(*int32)(unsafe.Add(b, uint32(f)+12))
	W = 0 - g
	if uint32(W) <= uint32(V) {
		goto D
	}
	goto w
f:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(b, uint32(l1))) = L - f - 16
	goto b
c:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto b
k:
	if K != 0 {
		L = K
		goto f
	}
	goto c
x:
	aR = int32(*(*int8)(unsafe.Add(b, uint32(p))))
	y = e - d
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 0 {
		goto F
	}
	ab = y - 1
	ac = ab + d
	aS = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if aS != aR&255 {
		y = ab
		goto E
	}
	ad = ac
G:
	K = ad
	goto k
F:
	ad = 0
	goto G
y:
	af = z
	goto z
A:
	ag = c - 2
	aT = int32(*(*int8)(unsafe.Add(b, uint32(j)+16)))
	ah = c - 1
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(p+ah))))
	ai = e - c
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	A = ai - d + 1
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if A == 0 {
		goto J
	}
	aj = A - 1
	ak = aj + d
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	if aV != aT&255 {
		A = aj
		goto I
	}
	h = ak
K:
	if h == 0 {
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(h+ah))))
	if aW == aU {
		goto L
	}
M:
	if uint32(d) <= uint32(h) {
		ai = h - 1
		goto H
	}
	goto c
J:
	h = 0
	goto K
L:
	B = 0
	if ag == B {
		F = B
		goto l
	}
	C = j + 17
	D = h + 1
	al = ag
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if am == an {
		goto O
	}
	F = am - an
l:
	if F == 0 {
		L = h
		goto f
	}
	goto M
O:
	E = 1
	ao = al - E
	if ao != 0 {
		C = C + E
		D = D + E
		al = ao
		goto N
	}
	F = B
	goto l
P:
	K = t
	goto k
d:
	m.G0 = l + 1024
	goto P
C:
	s = c
Q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ap = s - 1
	if !(ap < 0) {
		a2 = int32(*(*uint8)(unsafe.Add(b, uint32(s+(p-1)))))
		*(*int32)(unsafe.Add(b, uint32(l+a2<<2))) = s
		s = ap
		goto Q
	}
	aq = e
	ar = c
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = aq - ar
	if uint32(k) < uint32(d) {
		t = q
		goto d
	}
	G = c
	H = k
	I = p
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if G == 0 {
		goto T
	}
	J = 1
	aY = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	aZ = int32(*(*uint8)(unsafe.Add(b, uint32(I))))
	if aY == aZ {
		G = G - J
		H = H + J
		I = I + J
		goto S
	}
	if d == k {
		t = q
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(b, uint32(k-1))))
	a1 = *(*int32)(unsafe.Add(b, uint32(l+a0<<2)))
	aq = k
	ar = a1
	goto R
T:
	t = k
	goto d
}
