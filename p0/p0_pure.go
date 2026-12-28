//go:build !arm64 && !amd64

package p0

import (
	base "github.com/syumai/phpwasm2go/base"
	"unsafe"
)

func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fG, cgl, x, aeV, aTK, n, e, d, aeW, cgm, aTL, aTM, aeX, cgn, aTN, aTO int32
	var cgo, cgp, cgq, g, q, cgr, cgs, cgt, cgu, cgv, cgw, rB, cgx, cgy, cgz, aTP int32
	var cgA, aTQ, cgB, cgC, cgD, cgE, cgF, cgG, cgH, cgI, aTR, aTS, cgJ, cgK, cgL, cgM int32
	var cgN, aTT, aTU, cgO, aeY, cgP, cgQ, aeZ, aTV, cgR, aTW, cgS, cgT, f, ae0, bj int32
	var cgU, c1, a3, aTX, cgV, aTY, aTZ, aT0, aT1, cgW, aT2, aT3, cgX, aT4, aT5, aT6 int32
	var aT7, cgY, CJ, fH, aT8, a4, aT9, cgZ, aUa, cg0, aUb, aUc, cg1, ae1, aUd, aUe int32
	var aC, CK, aUf, cg2, cg3, Ov, cg4, cg5, cg6, aUg, cg7, aUh, ae2, aUi, fI, aUj int32
	var cg8, ae3, cg9, aUk, aUl, aUm, aUn, aUo, aUp, aUq, aUr, aUs, aUt, cha, aUu, aUv int32
	var aUw, chb, chc, aUx, chd, aUy, ae4, Ow, aUz, aUA, ae5, ae6, aUB, ae7, aUC, ae8 int32
	var ae9, aUD, aUE, aUF, aUG, aUH, aUI, Ox, Oy, aUJ, aUK, afa, afb, che, chf, afc int32
	var chg, aUL, afd, aUM, aUN, aUO, afe, aff, afg, chh, aUP, Oz, aUQ, aUR, afh, afi int32
	var chi, aUS, afj, chj, aUT, OA, aUU, aUV, afk, afl, chk, aUW, afm, chl, aUX, OB int32
	var aUY, aUZ, afn, afo, chm, aU0, afp, chn, aU1, aU2, aU3, OC, OD, cho, OE, afq int32
	var aU4, chp, OF, aU5, OG, afr, aU6, afs, aft, aU7, aU8, aU9, aVa, aVb, chq, OH int32
	var afu, chr, chs, OI, afv, aVc, cht, OJ, aVd, OK, aVe, aVf, OL, OM, aVg, chu int32
	var ON, afw, chv, chw, chx, OO, cx, chy, aVh, aVi, CL, aVj, chz, afx, chA, aVk int32
	var aVl, aVm, OP, aVn, aVo, aVp, afy, afz, afA, chB, aVq, aVr, chC, OQ, afB, chD int32
	var aVs, afC, OR, afD, aVt, OS, aVu, aVv, afE, afF, afG, afH, OT, afI, afJ, afK int32
	var afL, afM, afN, OU, afO, afP, aVw, afQ, aVx, chE, afR, chF, aVy, j7, aVz, aVA int32
	var chG, afS, chH, j8, chI, aVB, chJ, chK, aVC, aVD, aVE, chL, chM, chN, aVF, chO int32
	var chP, aVG, aVH, aVI, chQ, chR, chS, afT, aVJ, aVK, j9, aVL, aVM, chT, afU, chU int32
	var ka, chV, aVN, aVO, aVP, aVQ, chW, chX, chY, aVR, aVS, aVT, aVU, chZ, ch0, ch1 int32
	var aVV, afV, OV, afW, ch2, afX, ch3, OW, aVW, aVX, aVY, ch4, aVZ, aV0, aV1, aV2 int32
	var ch5, afY, afZ, af0, OX, OY, ch6, af1, ch7, aV3, aV4, ch8, aV5, aV6, aV7, aV8 int32
	var ch9, af2, cia, af3, OZ, af4, cib, af5, cic, af6, aV9, aWa, cid, aWb, aWc, aWd int32
	var aWe, cie, cif, aWf, af7, O0, af8, cig, af9, cih, O1, aWg, aWh, aWi, cii, aWj int32
	var aWk, aWl, aWm, cij, aga, agb, agc, O2, O3, cik, agd, cil, aWn, aWo, cim, aWp int32
	var aWq, aWr, aWs, cin, age, cio, agf, O4, agg, cip, agh, ciq, agi, aWt, aWu, cir int32
	var aWv, aWw, aWx, aWy, cis, cit, aWz, agj, O5, agk, ciu, O6, civ, aWA, aWB, agl int32
	var aWC, aWD, aWE, aWF, aWG, aWH, ciw, aWI, aWJ, agm, aWK, cix, ciy, agn, ago, O7 int32
	var agp, ciz, O8, ciA, aWL, aWM, aWN, aWO, aWP, aWQ, aWR, ciB, aWS, aWT, O9, aWU int32
	var ciC, ciD, agq, Pa, agr, ciE, Pb, ciF, aWV, aWW, aWX, aWY, aWZ, aW0, aW1, aW2 int32
	var ciG, aW3, aW4, aW5, aW6, ciH, ciI, ags, agt, agu, agv, Pc, agw, agx, agy, agz int32
	var agA, agB, Pd, agC, agD, aW7, aW8, aW9, aXa, agE, agF, aXb, aXc, aXd, aXe, ciJ int32
	var Pe, agG, ciK, agH, agI, agJ, agK, Pf, agL, agM, aXf, aXg, aXh, aXi, agN, agO int32
	var aXj, aXk, aXl, aXm, ciL, Pg, agP, ciM, aXn, aXo, aXp, dK, ciN, Ph, ciO, aXq int32
	var ciP, Pi, aXr, aXs, aXt, aXu, aXv, kb, aXw, Pj, fJ, Pk, Pl, agQ, CM, aXx int32
	var aXy, Pm, Pn, Po, agR, aXz, ciQ, ciR, aXA, fK, agS, ciS, ciT, aXB, ciU, ciV int32
	var aXC, agT, ciW, ciX, aXD, aXE, aXF, aXG, aXH, aXI, ciY, agU, aXJ, aXK, kc, aXL int32
	var aXM, ciZ, agV, ci0, kd, ci1, aXN, aXO, aXP, aXQ, ci2, ci3, ci4, aXR, aXS, aXT int32
	var aXU, ci5, ci6, ci7, aXV, aXW, aXX, aXY, ci8, Pp, agW, ci9, aXZ, v, cja, agX int32
	var aX0, aX1, agY, aX2, CN, agZ, ke, aX3, fL, aX4, ag0, aX5, aX6, aX7, aX8, aX9 int32
	var aYa, aYb, aYc, aYd, CO, rC, aYe, CP, az, ag1, cjb, cjc, CQ, ag2, aYf, ag3 int32
	var ag4, aYg, aYh, aYi, aYj, ag5, cjd, ag6, Pq, ag7, ag8, aYk, aYl, aYm, Pr, CR int32
	var Ps, cje, cjf, ag9, aYn, aYo, aYp, aha, aYq, aYr, aYs, aYt, aYu, ahb, aYv, aYw int32
	var aYx, aYy, ahc, aYz, cjg, ahd, Pt, Pu, Pv, aYA, cjh, cji, CS, Pw, ahe, ahf int32
	var aYB, ahg, cjj, cjk, cjl, Px, Py, Pz, ahh, PA, ahi, rD, fM, aYC, aYD, aYE int32
	var aYF, kf, aYG, aYH, kg, aYI, ahj, aYJ, aYK, cjm, o, i, D, w, u, c int32
	var cjn, y, cjo, ahk, cjp, cjq, aL, PB, ahl, cjr, kh, cjs, aYL, cjt, ki, cju int32
	var ahm, cjv, rE, cjw, aYM, cjx, aYN, aYO, aYP, aYQ, aYR, PC, ahn, aho, aYS, rF int32
	var kj, ag, aYT, ahp, ahq, cjy, aYU, aYV, aYW, aYX, aM, a5, aYY, cjz, ahr, aYZ int32
	var aY0, cjA, ahs, aht, cjB, cjC, cjD, aY1, CT, CU, rG, rH, kk, aY2, cjE, PD int32
	var cjF, aY3, cjG, cjH, aY4, CV, ahu, aY5, cjI, cjJ, rI, ahv, aY6, cjK, cjL, PE int32
	var aY7, cjM, cjN, aY8, cjO, kl, ahw, aY9, aZa, CW, fN, rJ, PF, dL, PG, PH int32
	var ahx, aZb, aZc, ahy, CX, aZd, ahz, ahA, PI, aZe, cjP, cjQ, aZf, c2, ahB, ahC int32
	var cjR, cjS, CY, CZ, aZg, cjT, cjU, aZh, aZi, aZj, cjV, cjW, aZk, aZl, aZm, aZn int32
	var aZo, aZp, aZq, aZr, cjX, cjY, cjZ, cj0, ahD, C0, cj1, cj2, PJ, ahE, aZs, aZt int32
	var cj3, cj4, aZu, aZv, C1, PK, PL, aZw, aZx, rK, ahF, cj5, C2, ahG, PM, cj6 int32
	var aZy, cj7, aZz, PN, cj8, C3, ahH, aZA, aZB, cj9, cka, ckb, aZC, aZD, ahI, aZE int32
	var aZF, PO, ahJ, km, ahK, ahL, aZG, ckc, aZH, aZI, ahM, aZJ, ahN, aZK, ckd, cke int32
	var aZL, ahO, PP, C4, rL, aZM, kn, aZN, PQ, aZO, aZP, aZQ, ckf, aZR, aZS, aZT int32
	var aZU, ckg, ckh, aZV, cki, ckj, aZW, aZX, ckk, ckl, C5, ahP, PR, aZY, aZZ, aZ0 int32
	var C6, rM, aZ1, C7, C8, ahQ, aZ2, aZ3, ahR, ckm, ahS, ckn, aZ4, aZ5, C9, ahT int32
	var aZ6, cko, ckp, rN, ahU, aZ7, ckq, ckr, aZ8, aZ9, Da, cks, a0a, ahV, Db, ko int32
	var Dc, kp, Dd, a0b, ckt, a0c, a0d, cku, a0e, ckv, ckw, a0f, a0g, a0h, a0i, ahW int32
	var PS, a0j, PT, ahX, PU, a0k, ckx, PV, a0l, De, cky, ahY, a0m, a0n, PW, a0o int32
	var a0p, PX, PY, fO, ckz, PZ, ckA, a0q, ckB, P0, a0r, a0s, kq, a0t, fP, P1 int32
	var P2, P3, Df, ahZ, a0u, a0v, P4, P5, ah0, P6, a0w, ckC, ckD, a0x, fQ, ah1 int32
	var ckE, ckF, a0y, ckG, ckH, a0z, ah2, ckI, ckJ, a0A, a0B, a0C, a0D, a0E, a0F, ckK int32
	var fR, ah3, Dg, fS, Dh, a0G, ah4, kr, Di, a0H, ah5, ckL, a0I, a0J, a0K, ckM int32
	var P7, a0L, P8, ah6, P9, a0M, ah7, ah8, ckN, ckO, ckP, ckQ, Qa, ah9, a0N, ckR int32
	var a0O, aia, aib, a0P, Qb, ckS, aic, a0Q, aid, aie, a0R, a0S, dM, a0T, dN, ckT int32
	var ckU, ckV, Qc, ckW, a0U, ckX, Qd, a0V, a0W, ks, a0X, fT, Qe, Qf, Dj, Qg int32
	var aif, a0Y, a0Z, Qh, Qi, aig, Qj, a00, ckY, ckZ, a01, fU, aih, ck0, ck1, a02 int32
	var ck2, ck3, a03, aii, ck4, ck5, a04, a05, a06, a07, a08, a09, ck6, aij, ck7, a1a int32
	var ck8, ck9, a1b, cla, clb, Qk, kt, aik, ail, a1c, Ql, aim, ain, a1d, aio, a1e int32
	var clc, cld, cy, a1f, ku, a1g, aip, Dk, a1h, a1i, Qm, Dl, a1j, Qn, aiq, a1k int32
	var a1l, a1m, air, a1n, a1o, a1p, a1q, a1r, a1s, a1t, a1u, kv, a1v, a1w, a1x, kw int32
	var a1y, ais, a1z, a1A, cle, a1B, clf, clg, clh, cli, ait, clj, cz, clk, cll, aiu int32
	var a1C, clm, a1D, a1E, aiv, Dm, aiw, aA, cln, clo, clp, a1F, Qo, clq, aix, aiy int32
	var fV, rO, kx, ky, ah, a1G, clr, aiz, a1H, a1I, cls, aiA, aiB, clt, clu, clv int32
	var a1J, aiC, a1K, Dn, a1L, clw, a1M, clx, a1N, Qp, aiD, aiE, cly, a1O, a1P, a1Q int32
	var a1R, aN, a6, a1S, Do, a1T, aiF, Qq, rP, Dp, rQ, kz, a1U, clz, Qr, clA int32
	var a1V, clB, clC, a1W, Dq, aiG, a1X, clD, clE, rR, aiH, a1Y, clF, clG, Qs, a1Z int32
	var clH, clI, a10, clJ, kA, aiI, a11, a12, rS, Qt, fW, Qu, Dr, dO, Qv, aiJ int32
	var a13, a14, aiK, Ds, a15, aiL, Qw, aiM, a16, clK, clL, a17, c3, aiN, aiO, clM int32
	var clN, Dt, Du, a18, clO, clP, a19, a2a, a2b, clQ, clR, a2c, a2d, a2e, a2f, a2g int32
	var a2h, a2i, a2j, clS, a2k, a2l, clT, aiP, clU, clV, aO, clW, a2m, Qx, Qy, Qz int32
	var QA, QB, aiQ, clX, a2n, aiR, QC, QD, a2o, clY, a2p, a2q, clZ, cl0, a2r, cl1 int32
	var aiS, aiT, cl2, a2s, cl3, aiU, a2t, fX, aiV, aiW, cl4, aiX, aiY, Dv, QE, a2u int32
	var a2v, aiZ, rT, ai0, ai1, cl5, Dw, ai2, ai3, cl6, ai4, ai5, Dx, QF, a2w, ai6 int32
	var cl7, rU, ai7, ai8, cl8, Dy, ai9, aja, cl9, ajb, ajc, Dz, QG, a2x, QH, a2y int32
	var cma, ajd, aje, ajf, ajg, ajh, aji, cmb, a2z, cmc, cmd, cme, cmf, cmg, cmh, cmi int32
	var cmj, QI, a2A, a2B, rV, ajj, a2C, a2D, cmk, a2E, DA, a2F, ajk, cml, ajl, a2G int32
	var a2H, ajm, DB, ajn, ajo, QJ, fY, DC, a2I, ajp, kB, DD, a2J, ajq, cmm, a2K int32
	var a2L, a2M, cmn, QK, a2N, QL, ajr, QM, a2O, ajs, ajt, cmo, cmp, cmq, cmr, QN int32
	var aju, a2P, cms, a2Q, ajv, ajw, a2R, QO, cmt, ajx, a2S, ajy, ajz, a2T, a2U, dP int32
	var a2V, dQ, cmu, cmv, cmw, ajA, ajB, ajC, DE, cmx, cmy, QP, ajD, a2W, a2X, cmz int32
	var cmA, a2Y, a2Z, cmB, a20, cmC, cmD, a21, cmE, cmF, QQ, kC, ajE, ajF, a22, QR int32
	var ajG, ajH, a23, ajI, a24, cmG, cmH, cA, a25, kD, a26, ajJ, DF, a27, a28, QS int32
	var DG, a29, QT, ajK, a3a, a3b, a3c, ajL, a3d, a3e, a3f, a3g, a3h, a3i, a3j, a3k int32
	var kE, a3l, a3m, a3n, kF, a3o, ajM, a3p, a3q, cmI, a3r, cmJ, cmK, cmL, QU, DH int32
	var QV, a3s, a3t, rW, ajN, cmM, DI, ajO, QW, cmN, a3u, cmO, a3v, QX, cmP, DJ int32
	var ajP, a3w, a3x, cmQ, cmR, cmS, a3y, a3z, ajQ, a3A, a3B, QY, ajR, ajS, kG, ajT int32
	var a3C, cmT, a3D, a3E, ajU, a3F, ajV, a3G, ajW, cmU, cmV, a3H, DK, ajX, QZ, rX int32
	var a3I, kH, a3J, Q0, a3K, a3L, a3M, cmW, a3N, a3O, a3P, a3Q, cmX, cmY, a3R, cmZ int32
	var cm0, a3S, a3T, cm1, cm2, ajY, DL, Q1, a3U, a3V, a3W, rY, DM, a3X, DN, DO int32
	var ajZ, a3Y, a3Z, aj0, cm3, aj1, cm4, a30, a31, DP, aj2, a32, cm5, cm6, rZ, aj3 int32
	var a33, cm7, cm8, a34, a35, DQ, cm9, a36, aj4, DR, kI, DS, kJ, DT, a37, cna int32
	var a38, a39, cnb, a4a, cnc, cnd, a4b, a4c, a4d, a4e, aj5, Q2, a4f, Q3, aj6, Q4 int32
	var aj7, a4g, a4h, a4i, Q5, a4j, a4k, a4l, a4m, Q6, Q7, fZ, cne, Q8, cnf, a4n int32
	var cng, Q9, a4o, a4p, kK, a4q, f0, Ra, Rb, DU, aj8, Rc, a4r, a4s, Rd, Re int32
	var aj9, Rf, a4t, cnh, cni, a4u, f1, aka, cnj, cnk, a4v, cnl, cnm, a4w, akb, cnn int32
	var cno, a4x, a4y, a4z, a4A, a4B, a4C, cnp, f2, cnq, Rg, cnr, a4D, cns, Rh, a4E int32
	var a4F, kL, a4G, f3, DV, Ri, Rj, akc, Rk, a4H, a4I, Rl, Rm, akd, Rn, a4J int32
	var cnt, cnu, a4K, f4, ake, cnv, cnw, a4L, cnx, cny, a4M, akf, cnz, cnA, a4N, a4O int32
	var a4P, a4Q, a4R, a4S, cnB, a4T, akg, akh, f5, cnC, a4U, r0, aki, cnD, cnE, Ro int32
	var akj, cnF, Rp, a4V, r1, a4W, a4X, a4Y, r2, a4Z, a40, a41, akk, bL, a42, a43 int32
	var a44, a45, a46, a47, a48, a49, a5a, akl, f6, a5b, Y, r3, a5c, akm, akn, DW int32
	var Rq, aP, cnG, cnH, a5d, cnI, a5e, cnJ, a5f, ako, a5g, a5h, cnK, akp, Rr, cnL int32
	var cnM, cnN, a5i, akq, DX, DY, Rs, kM, akr, a5j, cnO, Rt, dR, dS, cB, kN int32
	var bM, aks, a5k, a5l, a5m, a5n, cnP, cnQ, a5o, DZ, akt, a5p, cnR, cnS, f7, Ru int32
	var a5q, cnT, cnU, a5r, a5s, a5t, aku, f8, f9, ga, gb, a5u, D0, a5v, a5w, a5x int32
	var a5y, a5z, a5A, akv, akw, a5B, Rv, akx, a5C, r4, r5, a5D, aky, a5E, a5F, cnV int32
	var cnW, a5G, D1, akz, a5H, cnX, cnY, kO, akA, a5I, cnZ, cn0, a5J, cn1, a5K, Rw int32
	var a5L, a5M, cn2, cn3, a5N, kP, kQ, kR, gc, kS, Rx, akB, a5O, a5P, dT, akC int32
	var cn4, a5Q, cn5, cn6, a5R, akD, a5S, a5T, D2, akE, akF, akG, a5U, cn7, cn8, gd int32
	var akH, akI, akJ, a5V, cn9, coa, cob, coc, akK, a5W, a5X, r6, r7, r8, r9, sa int32
	var a5Y, a5Z, a50, a51, a52, a53, akL, a54, Ry, akM, Rz, akN, RA, sb, a55, kT int32
	var a56, RB, a57, a58, a59, cod, a6a, a6b, a6c, a6d, coe, cof, RC, akO, cog, a6e int32
	var coh, coi, akP, sc, dU, sd, ge, se, sf, RD, a6f, a6g, a6h, a6i, a6j, sg int32
	var akQ, akR, coj, cok, a6k, a6l, a6m, a6n, RE, akS, a6o, a6p, a6q, a6r, kU, sh int32
	var a6s, si, sj, akT, akU, a6t, akV, col, akW, com, a6u, D3, akX, a6v, con, coo int32
	var kV, akY, a6w, cop, coq, a6x, RF, D4, a6y, cor, cos, RG, a6z, akZ, a6A, D5 int32
	var D6, D7, D8, D9, cot, cou, cov, cow, ak0, a6B, sk, a6C, a6D, a6E, a6F, RH int32
	var ak1, ak2, ak3, ak4, a6G, dV, cC, a6H, Ea, a6I, cox, a6J, RI, aQ, coy, a6K int32
	var a6L, ak5, a6M, coz, coA, a6N, coB, coC, ak6, a6O, Eb, ak7, a6P, ak8, cD, dW int32
	var dX, kW, bN, ak9, a6Q, a6R, a6S, a6T, coD, coE, a6U, Ec, ala, a6V, coF, coG int32
	var gf, RJ, a6W, coH, coI, a6X, a6Y, a6Z, alb, gg, gh, gi, gj, a60, Ed, a61 int32
	var a62, a63, a64, RK, alc, ald, a65, ale, a66, sl, sm, coJ, a67, alf, a68, a69 int32
	var coK, coL, a7a, Ee, alg, a7b, coM, coN, kX, alh, a7c, coO, coP, a7d, coQ, a7e int32
	var RL, a7f, a7g, coR, coS, a7h, gk, kY, kZ, k0, RM, ali, a7i, k1, a7j, dY int32
	var alj, coT, a7k, coU, coV, a7l, alk, a7m, a7n, Ef, all, alm, aln, a7o, coW, coX int32
	var gl, alo, alp, alq, a7p, coY, coZ, co0, co1, alr, a7q, a7r, sn, so, sp, sq int32
	var sr, a7s, a7t, a7u, a7v, a7w, a7x, RN, ss, Eg, Eh, RO, st, a7y, k2, a7z int32
	var RP, a7A, a7B, a7C, co2, a7D, a7E, a7F, a7G, co3, co4, a7H, a7I, RQ, als, co5 int32
	var co6, alt, gm, su, sv, dZ, sw, sx, Ei, a7J, a7K, a7L, a7M, sy, alu, alv int32
	var co7, co8, a7N, a7O, alw, a7P, a7Q, RR, a7R, a7S, a7T, a7U, k3, sz, a7V, sA int32
	var sB, alx, aly, a7W, alz, co9, alA, cpa, a7X, Ej, alB, a7Y, cpb, cpc, k4, alC int32
	var a7Z, cpd, cpe, a70, RS, Ek, a71, cpf, cpg, RT, a72, alD, a73, El, Em, En int32
	var Eo, Ep, a74, a75, alE, a76, k5, ak, Eq, RU, bO, RV, cph, a77, a78, a79 int32
	var a8a, a8b, cpi, cpj, c4, k6, a8c, a8d, a8e, a8f, a8g, a8h, a8i, k7, a8j, a8k int32
	var RW, Er, a8l, RX, alF, a8m, a8n, a8o, alG, a8p, sC, cpk, a8q, a8r, a8s, a8t int32
	var a8u, k8, a8v, a8w, a8x, k9, a8y, alH, a8z, a8A, cpl, RY, Es, a8B, alI, a8C int32
	var alJ, a8D, RZ, a8E, Et, cpm, cpn, a8F, alK, a8G, a8H, cpo, cpp, a8I, cpq, a8J int32
	var alL, Eu, a8K, a8L, sD, alM, cpr, cps, a8M, a8N, a8O, a8P, cpt, cpu, a8Q, cpv int32
	var a8R, a8S, a8T, sE, alN, cpw, cpx, a8U, a8V, a8W, a8X, cpy, cpz, R0, cpA, cpB int32
	var a8Y, Ev, Ew, cpC, cpD, R1, alO, cpE, R2, a8Z, sF, a80, a81, a82, sG, a83 int32
	var a84, a85, alP, bP, a86, a87, a88, a89, a9a, a9b, a9c, a9d, alQ, gn, a9e, Z int32
	var sH, a9f, alR, alS, Ex, Ey, a7, a9g, cpF, a9h, cpG, a9i, alT, a9j, a9k, cpH int32
	var alU, R3, cpI, cpJ, cpK, a9l, alV, Ez, EA, R4, la, alW, a9m, cpL, R5, d0 int32
	var d1, cE, bQ, lb, alX, a9n, a9o, a9p, a9q, cpM, cpN, a9r, EB, alY, a9s, cpO int32
	var cpP, gp, R6, a9t, cpQ, cpR, a9u, a9v, a9w, alZ, gq, gr, gs, gt, a9x, EC int32
	var a9y, a9z, a9A, a9B, a9C, a9D, al0, al1, R7, a9E, al2, a9F, sI, sJ, a9G, al3 int32
	var a9H, a9I, cpS, cpT, al4, cpU, a9J, al5, R8, al6, a9K, cpV, cpW, a9L, sK, al7 int32
	var a9M, cpX, cpY, cpZ, a9N, R9, a9O, a9P, cp0, cp1, a9Q, lc, ld, le, gu, Sa int32
	var al8, a9R, lf, a9S, d2, al9, cp2, a9T, cp3, cp4, a9U, ama, a9V, a9W, ED, amb int32
	var amc, amd, a9X, cp5, cp6, gv, ame, amf, amg, a9Y, cp7, cp8, cp9, cqa, amh, a9Z int32
	var a90, sL, sM, sN, sO, sP, a91, a92, a93, a94, a95, a96, ami, a97, Sb, amj int32
	var amk, Sc, Sd, sQ, a98, lg, a99, Se, baa, bab, bac, cqb, bad, bae, baf, bag int32
	var cqc, cqd, Sf, aml, cqe, bah, cqf, cqg, amm, sR, d3, sS, sT, gw, sU, Sg int32
	var bai, baj, bak, bal, bam, sV, amn, amo, cqh, cqi, ban, bao, bap, baq, bar, amp int32
	var Sh, bas, bat, bau, lh, sW, bav, sX, sY, amq, amr, baw, ams, cqj, amt, cqk int32
	var bax, EE, amu, bay, cql, cqm, li, amv, baz, cqn, cqo, baA, EF, Si, baB, cqp int32
	var cqq, Sj, baC, amw, baD, EG, EH, EI, EJ, EK, cqr, cqs, cqt, amx, baE, baF int32
	var sZ, baG, amy, amz, baH, amA, Sk, amB, amC, baI, d4, cF, baJ, EL, baK, cqu int32
	var baL, Sl, aR, baM, baN, amD, baO, cqv, cqw, baP, cqx, cqy, baQ, amE, EM, baR int32
	var amF, cG, d5, d6, bR, lj, amG, baS, baT, baU, baV, cqz, cqA, baW, EN, amH int32
	var baX, cqB, cqC, gx, Sm, baY, cqD, cqE, baZ, ba0, ba1, amI, gy, gz, gA, gB int32
	var ba2, EO, ba3, ba4, ba5, ba6, ba7, ba8, Sn, amJ, amK, ba9, amL, bba, s0, s1 int32
	var cqF, bbb, amM, bbc, bbd, cqG, cqH, amN, cqI, bbe, amO, So, amP, bbf, cqJ, cqK int32
	var bbg, s2, amQ, bbh, cqL, cqM, cqN, bbi, Sp, bbj, bbk, cqO, cqP, bbl, gC, lk int32
	var ll, lm, bbm, Sq, amR, ln, bbn, d7, amS, cqQ, bbo, cqR, cqS, bbp, amT, bbq int32
	var bbr, EP, amU, amV, amW, bbs, cqT, cqU, gD, amX, amY, amZ, bbt, cqV, cqW, cqX int32
	var cqY, am0, bbu, bbv, s3, s4, s5, s6, s7, bbw, bbx, bby, bbz, bbA, bbB, Sr int32
	var s8, EQ, ER, Ss, s9, bbC, lo, bbD, St, bbE, bbF, bbG, cqZ, bbH, bbI, bbJ int32
	var bbK, cq0, cq1, bbL, bbM, Su, am1, cq2, cq3, am2, gE, ta, tb, tc, d8, td int32
	var ES, bbN, bbO, bbP, bbQ, te, am3, am4, cq4, cq5, bbR, bbS, am5, bbT, bbU, Sv int32
	var bbV, bbW, bbX, bbY, tf, lp, bbZ, tg, th, am6, am7, bb0, am8, cq6, am9, cq7 int32
	var bb1, ET, ana, bb2, cq8, cq9, lq, anb, bb3, cra, crb, bb4, EU, Sw, bb5, crc int32
	var crd, Sx, bb6, anc, bb7, EV, EW, EX, EY, EZ, bb8, bb9, and, bca, lr, al int32
	var E0, Sy, bS, Sz, cre, bcb, bcc, bcd, bce, bcf, crf, crg, c5, ls, bcg, bch int32
	var bci, bcj, bck, bcl, bcm, lt, bcn, bco, SA, E1, bcp, SB, ane, bcq, bcr, bcs int32
	var anf, bct, ti, crh, bcu, bcv, bcw, bcx, bcy, lu, bcz, bcA, bcB, lv, bcC, ang int32
	var bcD, bcE, cri, SC, E2, bcF, anh, bcG, ani, bcH, SD, bcI, E3, bcJ, anj, bcK int32
	var bcL, crj, crk, bcM, crl, bcN, bcO, ank, E4, bcP, bcQ, tj, anl, bcR, bcS, bcT int32
	var bcU, crm, crn, bcV, cro, bcW, bcX, bcY, tk, anm, bcZ, bc0, bc1, bc2, crp, crq int32
	var SE, crr, bc3, crs, tl, bc4, ann, ano, bc5, bc6, bc7, bc8, bc9, SF, anp, bda int32
	var anq, bdb, crt, bT, cru, SG, crv, bdc, anr, bdd, gF, N, tm, bde, ans, ant int32
	var anu, bdf, anv, aS, lw, anw, bdg, crw, SH, crx, bdh, anx, bdi, bdj, cry, anz int32
	var SI, crz, crA, crB, bdk, anA, E5, bdl, crC, anB, lx, ly, lz, d9, gG, anC int32
	var anD, crD, bdm, E6, anE, bdn, crE, crF, lA, SJ, bdo, crG, crH, bdp, anF, tn int32
	var to, tp, tq, bdq, bdr, anG, crI, crJ, bds, crK, anH, anI, anJ, bdt, SK, bdu int32
	var anK, bdv, bdw, bdx, tr, lB, ts, tt, c6, tu, bdy, tv, tw, bdz, bdA, crL int32
	var crM, bdB, E7, anL, bdC, crN, crO, lC, anM, bdD, crP, crQ, bdE, anN, anO, bdF int32
	var bdG, crR, crS, bdH, SL, bdI, bdJ, crT, crU, bdK, lD, lE, lF, gH, lG, anP int32
	var SM, bdL, bdM, ea, anQ, crV, bdN, crW, crX, bdO, anR, bdP, bdQ, E8, anS, anT int32
	var anU, bdR, crY, crZ, gI, anV, anW, anX, bdS, cr0, cr1, cr2, cr3, anY, bdT, bdU int32
	var tx, ty, tz, tA, tB, bdV, bdW, bdX, bdY, bdZ, bd0, cr4, cr5, bd1, SN, anZ int32
	var SO, an0, SP, tC, bd2, lH, bd3, SQ, bd4, bd5, bd6, cr6, bd7, bd8, bd9, bea int32
	var cr7, cr8, SR, an1, cr9, beb, csa, csb, an2, tD, tE, eb, gJ, tF, tG, SS int32
	var bec, bed, bee, bef, beg, tH, an3, an4, csc, csd, beh, bei, bej, bek, ST, an5 int32
	var bel, bem, ben, beo, lI, tI, bep, tJ, tK, an6, an7, beq, an8, cse, an9, csf int32
	var ber, E9, aoa, bes, csg, csh, lJ, aob, bet, csi, csj, beu, SU, Fa, bev, csk int32
	var csl, SV, bew, aoc, bex, Fb, Fc, Fd, Fe, Ff, csm, aod, bey, tL, bez, beA int32
	var aoe, SW, beB, aof, aog, SX, beC, beD, bk, beE, Fg, beF, beG, ec, beH, csn int32
	var beI, aoh, beJ, aoi, aT, aoj, beK, aok, beL, cso, csp, beM, csq, csr, beN, aol int32
	var Fh, beO, aom, css, SY, lK, lL, ed, lM, gK, aon, aoo, cst, beP, Fi, aop int32
	var beQ, csu, csv, lN, SZ, beR, csw, csx, beS, aoq, tM, tN, tO, tP, beT, beU int32
	var aor, csy, csz, beV, csA, aos, aot, aou, S0, beW, beX, aov, beY, beZ, be0, tQ int32
	var lO, tR, tS, c7, tT, be1, tU, tV, be2, be3, csB, csC, be4, Fj, aow, be5 int32
	var csD, csE, lP, aox, be6, csF, csG, be7, S1, be8, be9, csH, bfa, bfb, S2, bfc int32
	var bfd, csI, csJ, bfe, lQ, lR, gL, lS, aoy, S3, bff, lT, bfg, ee, aoz, csK int32
	var bfh, csL, csM, bfi, aoA, bfj, bfk, Fk, aoB, aoC, aoD, bfl, csN, csO, gM, aoE int32
	var aoF, aoG, bfm, csP, csQ, csR, csS, aoH, bfn, bfo, tW, tX, tY, tZ, t0, bfp int32
	var bfq, bfr, bfs, bft, bfu, bfv, csT, bfw, Fl, t1, S4, Fm, S5, t2, bfx, lU int32
	var bfy, S6, bfz, bfA, bfB, csU, bfC, bfD, bfE, bfF, csV, csW, bfG, bfH, S7, aoI int32
	var csX, csY, aoJ, t3, t4, gN, ef, t5, t6, Fn, bfI, bfJ, bfK, bfL, t7, aoK int32
	var aoL, csZ, cs0, bfM, bfN, bfO, bfP, aoM, S8, bfQ, bfR, bfS, bfT, lV, t8, bfU int32
	var t9, ua, aoN, aoO, bfV, aoP, cs1, aoQ, cs2, bfW, Fo, aoR, bfX, cs3, cs4, lW int32
	var aoS, bfY, cs5, cs6, bfZ, S9, Fp, bf0, cs7, cs8, Ta, bf1, aoT, bf2, Fq, Fr int32
	var Fs, Ft, Fu, bf3, bf4, aoU, bf5, bl, lX, Fv, Tb, bU, Tc, cs9, bf6, bf7 int32
	var bf8, bf9, bga, cta, ctb, gO, ctc, Fw, bgb, bgc, Td, Fx, bgd, Te, aoV, bge int32
	var bgf, bgg, aoW, bgh, ub, ctd, bgi, bgj, bgk, bgl, bgm, lY, bgn, bgo, bgp, lZ int32
	var bgq, aoX, bgr, bgs, cte, Tf, Fy, bgt, aoY, bgu, aoZ, bgv, Tg, bgw, l5, ao0 int32
	var ao1, ctf, ao2, ctg, ao3, bgx, bgy, bgz, cth, bgA, bgB, ao4, bgC, cti, ctj, bgD int32
	var ao5, Fz, bgE, bgF, gP, ao6, ao7, ao8, ctk, ao9, ctl, apa, bgG, bgH, bgI, ctm int32
	var bgJ, bgK, bgL, bgM, ctn, cto, bgN, bgO, bgP, gQ, apb, apc, apd, ctp, ape, ctq int32
	var apf, bgQ, bgR, bgS, ctr, bgT, bgU, bgV, bgW, cts, ctt, bgX, ctu, ctv, ctw, uc int32
	var Th, bgY, bgZ, ud, apg, aph, bg0, bg1, bg2, bg3, bg4, Ti, api, bg5, apj, bg6 int32
	var bV, Tj, ctx, bg7, apk, bg8, gR, O, ue, bg9, apl, apm, apn, bha, apo, aU int32
	var l6, app, bhb, cty, Tk, ctz, bhc, apq, bhd, bhe, ctA, apr, Tl, ctB, ctC, ctD int32
	var bhf, aps, FA, bhg, ctE, apt, l7, l8, l9, eg, gS, apu, apv, ctF, bhh, FB int32
	var apw, bhi, ctG, ctH, ma, Tm, bhj, ctI, ctJ, bhk, bhl, apx, uf, ug, uh, ui int32
	var bhm, bhn, apy, ctK, ctL, bho, ctM, apz, apA, apB, bhp, Tn, bhq, bhr, apC, bhs int32
	var bht, uj, uk, mb, ul, c8, um, bhu, un, uo, bhv, bhw, ctN, ctO, bhx, FC int32
	var apD, bhy, ctP, ctQ, mc, apE, bhz, ctR, ctS, bhA, apF, apG, bhB, bhC, ctT, ctU int32
	var bhD, To, bhE, bhF, ctV, ctW, bhG, md, me, mf, gT, mg, Tp, bhH, apH, bhI int32
	var eh, apI, ctX, bhJ, ctY, ctZ, bhK, apJ, bhL, bhM, FD, apK, apL, apM, bhN, ct0 int32
	var ct1, gU, apN, apO, apP, bhO, ct2, ct3, ct4, ct5, apQ, bhP, bhQ, up, uq, ur int32
	var us, ut, bhR, bhS, bhT, bhU, bhV, bhW, ct6, ct7, bhX, Tq, apR, Tr, apS, Ts int32
	var uu, bhY, mh, bhZ, Tt, bh0, bh1, bh2, ct8, bh3, bh4, bh5, bh6, ct9, cua, Tu int32
	var apT, cub, bh7, cuc, cud, apU, uv, ei, uw, gV, ux, uy, Tv, bh8, bh9, bia int32
	var bib, bic, uz, apV, apW, cue, cuf, bid, bie, bif, big, Tw, apX, bih, bii, bij int32
	var bik, mi, uA, bil, uB, uC, apY, apZ, bim, ap0, cug, ap1, cuh, bin, FE, ap2 int32
	var bio, cui, cuj, mj, ap3, bip, cuk, cul, biq, Tx, FF, bir, cum, cun, Ty, bis int32
	var ap4, bit, FG, FH, FI, FJ, FK, cuo, ap5, biu, uD, biv, ap6, biw, bix, Tz int32
	var biy, ap7, ap8, TA, biz, bm, biA, FL, biB, biC, ej, biD, cup, biE, ap9, biF int32
	var aqa, aV, aqb, biG, aqc, biH, cuq, cur, biI, cus, cut, aqd, biJ, FM, biK, aqe int32
	var cuu, TB, ek, mk, ml, mm, gW, aqf, aqg, cuv, biL, FN, aqh, biM, cuw, cux int32
	var mn, TC, biN, cuy, cuz, biO, biP, aqi, uE, uF, uG, uH, biQ, biR, aqj, cuA int32
	var cuB, biS, cuC, aqk, TD, aql, aqm, biT, biU, biV, aqn, biW, biX, uI, uJ, mo int32
	var uK, c9, uL, biY, uM, uN, biZ, bi0, cuD, cuE, bi1, FO, aqo, bi2, cuF, cuG int32
	var mp, aqp, bi3, cuH, cuI, bi4, TE, bi5, bi6, cuJ, bi7, bi8, TF, bi9, bja, cuK int32
	var cuL, bjb, gX, mq, mr, ms, TG, bjc, aqq, mt, bjd, el, aqr, cuM, bje, cuN int32
	var cuO, bjf, aqs, bjg, bjh, FP, aqt, aqu, aqv, bji, cuP, cuQ, gY, aqw, aqx, aqy int32
	var bjj, cuR, cuS, cuT, cuU, aqz, bjk, bjl, uO, uP, uQ, uR, uS, bjm, bjn, bjo int32
	var bjp, bjq, bjr, bjs, cuV, bjt, TH, uT, FQ, FR, TI, uU, bju, mu, bjv, TJ int32
	var bjw, bjx, bjy, cuW, bjz, bjA, bjB, bjC, cuX, cuY, bjD, bjE, TK, aqA, cuZ, cu0 int32
	var aqB, gZ, uV, uW, em, uX, uY, FS, bjF, bjG, bjH, bjI, uZ, aqC, aqD, cu1 int32
	var cu2, bjJ, bjK, aqE, bjL, bjM, TL, bjN, bjO, bjP, bjQ, mv, u0, bjR, u1, u2 int32
	var aqF, aqG, bjS, aqH, cu3, aqI, cu4, bjT, FT, aqJ, bjU, cu5, cu6, mw, aqK, bjV int32
	var cu7, cu8, bjW, TM, FU, bjX, cu9, cva, TN, bjY, aqL, bjZ, FV, FW, FX, FY int32
	var FZ, bj0, bj1, aqM, bj2, mx, am, F0, TO, bW, TP, cvb, bj3, bj4, bj5, bj6 int32
	var bj7, cvc, cvd, g0, cve, bj8, bj9, bka, F1, bkb, bkc, TQ, F2, bkd, TR, aqN int32
	var bke, bkf, bkg, aqO, bkh, u3, cvf, bki, bkj, bkk, bkl, bkm, my, bkn, bko, bkp int32
	var mz, bkq, aqP, bkr, bks, cvg, TS, F3, bkt, aqQ, bku, aqR, bkv, TT, bkw, mA int32
	var aqS, aqT, cvh, aqU, cvi, aqV, bkx, bky, bkz, cvj, bkA, bkB, aqW, bkC, cvk, cvl int32
	var bkD, aqX, F4, bkE, bkF, g1, aqY, aqZ, aq0, cvm, aq1, cvn, aq2, bkG, bkH, bkI int32
	var cvo, bkJ, bkK, bkL, bkM, cvp, cvq, bkN, bkO, bkP, g2, aq3, aq4, aq5, cvr, aq6 int32
	var cvs, aq7, bkQ, bkR, bkS, cvt, bkT, bkU, bkV, bkW, cvu, cvv, bkX, cvw, cvx, cvy int32
	var u4, u5, TU, TV, u6, u7, aq8, aq9, bkY, bkZ, bk0, bk1, bk2, F5, TW, ara int32
	var bk3, arb, bk4, bX, TX, cvz, bk5, bk6, arc, g3, P, u8, bk7, ard, are, arf int32
	var bk8, arg, aW, mB, arh, bk9, cvA, F6, cvB, bla, ari, blb, blc, cvC, arj, TY int32
	var cvD, cvE, cvF, bld, ark, F7, cvG, cvH, arl, mC, mD, mE, en, g4, arm, arn int32
	var cvI, ble, F8, aro, blf, cvJ, cvK, mF, TZ, blg, cvL, cvM, blh, bli, arp, u9 int32
	var va, vb, vc, blj, blk, bll, blm, arq, cvN, cvO, bln, cvP, arr, ars, art, blo int32
	var T0, blp, blq, blr, aru, bls, vd, ve, vf, mG, da, vg, blt, vh, vi, blu int32
	var blv, cvQ, cvR, blw, F9, arv, blx, cvS, cvT, mH, arw, bly, cvU, cvV, blz, arx int32
	var blA, blB, blC, blD, blE, cvW, cvX, blF, T1, blG, blH, cvY, cvZ, blI, mI, mJ int32
	var mK, g5, ary, T2, mL, blJ, blK, eo, arz, cv0, blL, cv1, cv2, blM, arA, blN int32
	var blO, Ga, arB, arC, arD, blP, cv3, cv4, g6, arE, arF, arG, blQ, cv5, cv6, cv7 int32
	var cv8, arH, blR, blS, vj, vk, vl, vm, vn, blT, blU, blV, blW, blX, blY, cv9 int32
	var cwa, blZ, T3, arI, T4, arJ, T5, vo, bl0, mM, bl1, T6, bl2, bl3, bl4, cwb int32
	var bl5, bl6, bl7, bl8, cwc, cwd, T7, arK, cwe, bl9, cwf, cwg, arL, vp, ep, vq int32
	var g7, vr, vs, T8, bma, bmb, bmc, bmd, bme, vt, arM, arN, cwh, cwi, bmf, bmg int32
	var bmh, bmi, T9, arO, bmj, bmk, bml, bmm, mN, vu, bmn, vv, vw, arP, arQ, bmo int32
	var arR, cwj, arS, cwk, bmp, Gb, arT, bmq, cwl, cwm, mO, arU, bmr, cwn, cwo, bms int32
	var Ua, Gc, bmt, cwp, cwq, Ub, bmu, arV, bmv, Gd, Ge, Gf, Gg, Gh, arW, bmw int32
	var vx, bmx, bmy, arX, bmz, bmA, bmB, arY, arZ, Uc, bn, bmC, Gi, bmD, bmE, eq int32
	var bmF, cwr, bmG, ar0, bmH, ar1, aX, ar2, bmI, ar3, bmJ, cws, cwt, bmK, cwu, cwv int32
	var ar4, bmL, Gj, cww, ar5, cwx, Gk, er, mP, mQ, mR, g8, ar6, ar7, cwy, bmM int32
	var Gl, ar8, bmN, cwz, cwA, mS, Ud, bmO, cwB, cwC, bmP, bmQ, ar9, vy, vz, vA int32
	var vB, bmR, bmS, bmT, bmU, asa, cwD, cwE, bmV, cwF, asb, Ue, asc, asd, bmW, bmX int32
	var bmY, bmZ, ase, bm0, vC, vD, vE, mT, db, vF, bm1, vG, vH, bm2, bm3, cwG int32
	var cwH, bm4, Gm, asf, bm5, cwI, cwJ, mU, asg, bm6, cwK, cwL, bm7, ash, bm8, bm9 int32
	var bna, bnb, bnc, cwM, cwN, bnd, Uf, bne, bnf, cwO, cwP, bng, g9, mV, mW, mX int32
	var asi, Ug, bnh, mY, bni, es, asj, cwQ, bnj, cwR, cwS, bnk, ask, bnl, bnm, Gn int32
	var asl, asm, asn, bnn, cwT, cwU, ha, aso, asp, asq, bno, cwV, cwW, cwX, cwY, asr int32
	var bnp, bnq, vI, vJ, vK, vL, vM, bnr, bns, bnt, bnu, bnv, bnw, bnx, cwZ, bny int32
	var Uh, vN, Go, Gp, Ui, vO, bnz, mZ, bnA, Uj, bnB, bnC, bnD, cw0, bnE, bnF int32
	var bnG, bnH, cw1, cw2, bnI, bnJ, Uk, ass, cw3, cw4, ast, hb, vP, vQ, vR, et int32
	var vS, Gq, bnK, bnL, bnM, bnN, vT, asu, asv, cw5, cw6, bnO, bnP, asw, bnQ, bnR int32
	var Ul, bnS, bnT, bnU, bnV, m0, vU, bnW, vV, vW, asx, asy, bnX, asz, cw7, asA int32
	var cw8, bnY, Gr, asB, bnZ, cw9, cxa, m1, asC, bn0, cxb, cxc, bn1, Um, Gs, bn2 int32
	var cxd, cxe, Un, bn3, asD, bn4, Gt, Gu, Gv, Gw, Gx, bn5, bn6, asE, bn7, m2 int32
	var an, Uo, Gy, bY, Up, cxf, bn8, bn9, boa, bob, boc, cxg, cxh, hc, m3, Uq int32
	var Ur, Us, Gz, bod, boe, Ut, GA, bof, Uu, asF, bog, boh, boi, asG, boj, vX int32
	var cxi, bok, bol, bom, bon, boo, m4, bop, boq, bor, m5, bos, asH, bot, bou, cxj int32
	var Uv, GB, bov, asI, bow, asJ, box, Uw, boy, m6, asK, asL, cxk, Ux, cxl, boz int32
	var boA, boB, boC, boD, boE, boF, boG, cxm, boH, boI, asM, boJ, cxn, cxo, boK, asN int32
	var GC, boL, boM, hd, asO, asP, asQ, cxp, Uy, cxq, boN, boO, boP, boQ, boR, boS int32
	var boT, boU, cxr, boV, boW, boX, boY, cxs, cxt, boZ, bo0, bo1, he, asR, asS, asT int32
	var cxu, Uz, cxv, bo2, bo3, bo4, bo5, bo6, bo7, bo8, bo9, cxw, bpa, bpb, bpc, bpd int32
	var cxx, cxy, bpe, cxz, cxA, vY, GD, bpf, GE, asU, bpg, bph, UA, bpi, cxB, bZ int32
	var cxC, UB, bpj, cxD, bpk, hf, bpl, asV, J, vZ, bpm, hg, bpn, aD, asW, bpo int32
	var bpp, bpq, asX, cxE, bpr, asY, GF, bps, cxF, cxG, UC, v0, asZ, cxH, cxI, bpt int32
	var cxJ, cxK, bpu, as0, as1, as2, as3, as4, m7, UD, as5, as6, bpv, cxL, m8, hh int32
	var hi, UE, v1, bpw, cxM, as7, as8, cxN, as9, GG, ata, bpx, cxO, cxP, v2, atb int32
	var atc, cxQ, cxR, bpy, cxS, GH, GI, GJ, GK, cxT, m9, hj, hk, na, cxU, bpz int32
	var cxV, cxW, cxX, bpA, cxY, bpB, atd, ate, bpC, GL, atf, bpD, cxZ, cx0, nb, atg int32
	var bpE, cx1, cx2, bpF, v3, v4, v5, bpG, bpH, bpI, ath, bpJ, bpK, bpL, ati, UF int32
	var UG, UH, v6, bpM, nc, bpN, UI, bpO, bpP, bpQ, cx3, bpR, bpS, bpT, bpU, cx4 int32
	var cx5, UJ, atj, cx6, bpV, cx7, cx8, atk, eu, v7, v8, hl, v9, UK, bpW, bpX int32
	var bpY, bpZ, bp0, wa, atl, atm, cx9, cya, bp1, bp2, bp3, bp4, atn, bp5, UL, bp6 int32
	var bp7, wb, nd, bp8, wc, wd, ato, atp, bp9, atq, cyb, atr, cyc, bqa, GM, ats int32
	var bqb, cyd, cye, ne, att, bqc, cyf, cyg, bqd, UM, GN, bqe, cyh, cyi, UN, bqf int32
	var atu, bqg, GO, GP, GQ, GR, bqh, atv, bqi, we, UO, atw, bqj, atx, aty, aB int32
	var bqk, bql, aE, bqm, dc, bqn, cyj, GS, atz, bqo, bqp, bqq, atA, cyk, bqr, GT int32
	var atB, bqs, cyl, cym, wf, UP, atC, cyn, cyo, cyp, atD, atE, atF, atG, atH, UQ int32
	var UR, atI, atJ, bqt, cyq, hm, hn, nf, US, wg, bqu, cyr, atK, atL, cys, atM int32
	var GU, atN, bqv, cyt, cyu, wh, atO, atP, cyv, cyw, bqw, cyx, GV, GW, GX, GY int32
	var cyy, ho, hp, ng, nh, cyz, bqx, cyA, cyB, cyC, bqy, cyD, bqz, atQ, atR, bqA int32
	var GZ, atS, bqB, cyE, cyF, ni, atT, bqC, cyG, cyH, bqD, wi, wj, wk, bqE, bqF int32
	var bqG, bqH, wl, UT, G1, UU, wm, bqI, nj, bqJ, UV, bqK, bqL, bqM, cyI, bqN int32
	var bqO, bqP, bqQ, cyJ, cyK, bqR, bqS, UW, atU, cyL, cyM, atV, wn, hq, wo, ev int32
	var wp, G2, bqT, bqU, bqV, bqW, wq, atW, atX, cyN, cyO, bqX, bqY, bqZ, atY, bq0 int32
	var bq1, UX, bq2, bq3, wr, nk, bq4, ws, wt, atZ, at0, bq5, at1, cyP, at2, cyQ int32
	var bq6, G3, at3, bq7, cyR, cyS, nl, at4, bq8, cyT, cyU, bq9, UY, G4, bra, cyV int32
	var cyW, UZ, brb, at5, brc, G5, G6, G7, G8, brd, bre, at6, brf, b0, G9, bo int32
	var U0, b1, cyX, brg, brh, bri, brj, brk, cyY, cyZ, hr, cy0, Ha, brl, brm, U1 int32
	var Hb, brn, U2, at7, bro, brp, brq, at8, brr, cy1, brs, brt, bru, brv, brw, nm int32
	var brx, bry, brz, nn, brA, at9, brB, brC, cy2, U3, Hc, brD, aua, brE, aub, brF int32
	var U4, brG, wu, brH, auc, Hd, brI, brJ, no, aud, brK, brL, brM, np, aue, auf int32
	var brN, He, Hf, cy3, cy4, U5, aug, cy5, U6, brO, wv, brP, brQ, brR, ww, brS int32
	var brT, brU, auh, b2, brV, brW, brX, brY, brZ, br0, br1, br2, hs, br3, aui, H int32
	var wx, br4, auj, U7, Hg, Hh, aY, br5, cy6, br6, cy7, br7, auk, br8, br9, cy8 int32
	var aul, U8, cy9, cza, czb, bsa, aum, Hi, bsb, Hj, U9, ht, Va, aun, czc, Vb int32
	var ew, ex, cH, nq, b3, auo, bsc, bsd, bse, bsf, czd, cze, bsg, Hk, aup, bsh int32
	var czf, czg, hu, Vc, bsi, czh, czi, bsj, bsk, bsl, auq, hv, hw, hx, hy, bsm int32
	var Hl, bsn, bso, bsp, bsq, bsr, bss, Vd, Ve, Vf, bst, aur, bsu, wy, wz, bsv int32
	var aus, bsw, bsx, czj, czk, aut, czl, bsy, auu, Vg, auv, bsz, czm, czn, bsA, wA int32
	var auw, bsB, czo, czp, czq, aux, bsC, Vh, bsD, bsE, czr, nr, ns, nt, hz, nu int32
	var Vi, auy, bsF, bsG, ey, auz, czs, bsH, czt, czu, bsI, auA, bsJ, bsK, Hm, auB int32
	var auC, auD, bsL, czv, czw, hA, auE, auF, auG, bsM, czx, czy, czz, czA, auH, bsN int32
	var bsO, wB, wC, wD, wE, wF, bsP, Vj, Vk, Vl, Vm, czB, hB, nv, nw, hC int32
	var nx, czC, bsQ, czD, czE, czF, bsR, czG, bsS, auI, auJ, bsT, Hn, auK, bsU, czH int32
	var czI, ny, auL, bsV, czJ, czK, bsW, wG, wH, wI, wJ, bsX, bsY, bsZ, bs0, auM int32
	var bs1, Vn, auN, auO, Vo, Vp, wK, bs2, nz, bs3, Vq, bs4, bs5, bs6, czL, bs7 int32
	var bs8, bs9, bta, czM, czN, Vr, auP, czO, btb, czP, czQ, auQ, wL, wM, ez, wN int32
	var hD, wO, Vs, btc, btd, bte, btf, btg, wP, auR, auS, czR, czS, bth, bti, btj int32
	var btk, btl, auT, Vt, btm, btn, bto, wQ, nA, btp, wR, wS, auU, auV, btq, auW int32
	var czT, auX, czU, btr, Ho, auY, bts, czV, czW, nB, auZ, btt, czX, czY, btu, Hp int32
	var Vu, btv, czZ, cz0, Vv, btw, au0, btx, Hq, Hr, Hs, Ht, Hu, au1, bty, btz int32
	var nC, btA, au2, au3, au4, btB, Vw, au5, au6, btC, dd, a8, btD, Hv, btE, cz1 int32
	var btF, Vx, aF, btG, cz2, btH, Vy, btI, cz3, cz4, btJ, cz5, cz6, btK, au7, Hw int32
	var btL, au8, btM, cz7, au9, eA, eB, cI, nD, b4, ava, btN, btO, btP, btQ, cz8 int32
	var cz9, btR, Hx, avb, btS, cAa, cAb, hE, Vz, btT, cAc, cAd, btU, btV, btW, avc int32
	var hF, hG, hH, hI, btX, Hy, btY, btZ, bt0, bt1, bt2, bt3, bt4, VA, VB, VC int32
	var avd, bt5, bt6, wT, wU, bt7, ave, bt8, bt9, cAe, cAf, avf, cAg, bua, avg, VD int32
	var avh, bub, cAh, cAi, buc, wV, avi, bud, cAj, cAk, cAl, avj, bue, VE, buf, bug int32
	var cAm, nE, nF, hJ, nG, VF, avk, buh, nH, bui, eC, avl, cAn, buj, cAo, cAp int32
	var buk, avm, bul, bum, Hz, avn, avo, avp, bun, cAq, cAr, hK, avq, avr, avs, buo int32
	var cAs, cAt, cAu, cAv, avt, bup, buq, wW, wX, wY, wZ, w0, bur, VG, VH, VI int32
	var VJ, cAw, nI, hL, hM, nJ, nK, cAx, bus, cAy, cAz, cAA, but, cAB, buu, avu int32
	var avv, buv, HA, avw, buw, cAC, cAD, nL, avx, bux, cAE, cAF, buy, w1, w2, w3 int32
	var w4, buz, buA, buB, buC, HB, w5, VK, HC, VL, w6, buD, nM, buE, VM, buF int32
	var buG, buH, cAG, buI, buJ, buK, buL, cAH, cAI, buM, buN, VN, avy, cAJ, cAK, avz int32
	var w7, w8, hN, eD, w9, xa, HD, buO, buP, buQ, buR, xb, avA, avB, cAL, cAM int32
	var buS, buT, buU, buV, avC, VO, buW, buX, buY, buZ, xc, nN, bu0, xd, xe, avD int32
	var avE, bu1, avF, cAN, avG, cAO, bu2, HE, avH, bu3, cAP, cAQ, nO, avI, bu4, cAR int32
	var cAS, bu5, HF, VP, bu6, cAT, cAU, VQ, bu7, avJ, bu8, HG, HH, HI, HJ, HK int32
	var bu9, bva, avK, bvb, ao, nP, HL, VR, b5, VS, cAV, bvc, bvd, bve, bvf, bvg int32
	var cAW, cAX, de, nQ, bvh, bvi, bvj, bvk, bvl, bvm, bvn, nR, bvo, bvp, VT, HM int32
	var bvq, VU, avL, bvr, bvs, bvt, avM, bvu, xf, cAY, bvv, bvw, bvx, bvy, bvz, nS int32
	var bvA, bvB, bvC, nT, bvD, avN, bvE, bvF, cAZ, VV, HN, bvG, avO, bvH, avP, bvI int32
	var VW, bvJ, HO, bvK, avQ, bvL, bvM, cA0, cA1, bvN, cA2, bvO, bvP, avR, HP, bvQ int32
	var bvR, xg, avS, bvS, bvT, bvU, bvV, cA3, cA4, bvW, cA5, bvX, bvY, bvZ, xh, avT int32
	var bv0, bv1, bv2, bv3, cA6, cA7, VX, cA8, bv4, cA9, HQ, bv5, HR, avU, bv6, bv7 int32
	var bv8, avV, bv9, bwa, cBa, df, cBb, VY, cBc, avW, bwb, hO, bwc, avX, R, xi int32
	var VZ, cJ, bwd, cBd, bwe, avY, bwf, bwg, cBe, avZ, V0, cBf, cBg, cBh, bwh, av0 int32
	var HS, bwi, nU, bwj, bwk, bwl, av1, cBi, bwm, HT, av2, bwn, cBj, cBk, xj, V1 int32
	var bwo, cBl, cBm, bwp, av3, av4, cBn, av5, bwq, bwr, bws, bwt, av6, HU, bwu, cBo int32
	var cBp, av7, xk, bwv, cBq, cBr, bww, bwx, bwy, bwz, V2, bwA, bwB, cBs, av8, bwC int32
	var nV, nW, nX, nY, V3, eE, bwD, bwE, cBt, eF, av9, cBu, bwF, cBv, cBw, bwG int32
	var awa, bwH, bwI, HV, awb, awc, awd, bwJ, cBx, cBy, hP, awe, awf, awg, bwK, cBz int32
	var cBA, cBB, cBC, awh, bwL, bwM, xl, xm, xn, xo, xp, bwN, bwO, bwP, bwQ, bwR int32
	var awi, bwS, xq, bwT, awj, bwU, awk, bwV, awl, bwW, awm, bp, bwX, bwY, xr, bwZ int32
	var cBD, xs, V4, cBE, cBF, bw0, cBG, cBH, bw1, awn, HW, cK, bw2, bw3, bw4, awo int32
	var cBI, bw5, HX, awp, bw6, cBJ, cBK, xt, V5, bw7, cBL, cBM, bw8, awq, bw9, bxa int32
	var awr, cBN, aws, bxb, bxc, awt, HY, bxd, cBO, cBP, awu, xu, bxe, cBQ, cBR, bxf int32
	var V6, bxg, bxh, cBS, bxi, bxj, nZ, n0, n1, hQ, V7, n2, bxk, bxl, cBT, eG int32
	var awv, cBU, bxm, cBV, cBW, bxn, aww, bxo, bxp, HZ, awx, awy, awz, bxq, cBX, cBY int32
	var hR, awA, awB, awC, bxr, cBZ, cB0, cB1, cB2, awD, bxs, bxt, xv, xw, xx, xy int32
	var xz, awE, awF, bxu, bxv, bxw, bxx, H0, H1, H2, V8, bxy, bxz, awG, bq, n3 int32
	var V9, H3, Wa, b6, cB3, bxA, bxB, bxC, bxD, bxE, cB4, cB5, hS, cB6, H4, bxF int32
	var bxG, Wb, H5, bxH, Wc, awH, bxI, bxJ, bxK, awI, bxL, xA, cB7, bxM, bxN, bxO int32
	var bxP, bxQ, n4, bxR, bxS, bxT, n5, bxU, awJ, bxV, bxW, cB8, Wd, H6, bxX, awK int32
	var bxY, awL, bxZ, We, bx0, H7, cB9, bx1, awM, H8, bx2, bx3, xB, awN, bx4, bx5 int32
	var bx6, xC, awO, awP, cCa, hT, H9, bx7, Ia, awQ, cCb, xD, cCc, Wf, bx8, cCd int32
	var cCe, bx9, bya, hU, awR, ap, xE, awS, hV, awT, byb, byc, byd, bye, awU, cCf int32
	var byf, Ib, awV, byg, cCg, cCh, xF, Wg, awW, cCi, cCj, byh, cCk, cCl, byi, awX int32
	var awY, awZ, aw0, byj, n6, byk, byl, bym, cCm, xG, n7, hW, xH, Wh, byn, cCn int32
	var aw1, aw2, cCo, aw3, Ic, aw4, byo, cCp, cCq, xI, aw5, aw6, cCr, cCs, byp, cCt int32
	var Id, Ie, If, Ig, byq, byr, aw7, bys, Wi, aw8, byt, aw9, axa, b7, hX, byu int32
	var Ih, byv, cCu, Ii, axb, byw, byx, byy, axc, cCv, byz, Ij, axd, byA, cCw, cCx int32
	var xJ, Wj, axe, cCy, cCz, cCA, axf, axg, axh, axi, byB, byC, byD, byE, cCB, eH int32
	var hY, hZ, Wk, xK, byF, cCC, axj, axk, cCD, axl, Ik, axm, byG, cCE, cCF, xL int32
	var axn, axo, cCG, cCH, byH, cCI, Il, Im, In, Io, axp, b8, xM, br, b9, byI int32
	var axq, cCJ, byJ, byK, byL, byM, byN, cCK, cCL, h0, cCM, Ip, byO, byP, Wl, Iq int32
	var byQ, Wm, axr, byR, byS, byT, axs, byU, cCN, byV, byW, byX, byY, byZ, n8, by0 int32
	var by1, by2, n9, by3, axt, by4, by5, cCO, Wn, Ir, by6, axu, by7, axv, by8, Wo int32
	var by9, xN, bza, axw, Is, bzb, bzc, oa, axx, bzd, bze, bzf, ob, axy, axz, cCP int32
	var xO, It, bzg, Iu, axA, bzh, bzi, bzj, axB, bzk, bzl, cCQ, dg, cCR, Wp, cCS int32
	var axC, bzm, bzn, axD, h1, Q, xP, axE, bzo, Wq, dh, axF, cCT, bzp, axG, bzq int32
	var bzr, cCU, axH, Wr, cCV, cCW, cCX, bzs, axI, bzt, bzu, bzv, axJ, cCY, bzw, Iv int32
	var axK, bzx, cCZ, cC0, xQ, Ws, axL, cC1, cC2, bzy, cC3, cC4, axM, axN, axO, axP int32
	var axQ, bzz, bzA, Iw, h2, bzB, Wt, axR, bzC, bzD, oc, h3, h4, xR, Wu, bzE int32
	var cC5, axS, axT, cC6, axU, Ix, axV, bzF, cC7, cC8, xS, axW, axX, cC9, cDa, bzG int32
	var cDb, Iy, Iz, IA, IB, bzH, Wv, bzI, bzJ, bzK, od, oe, h5, of, Ww, bzL int32
	var og, bzM, cDc, eI, axY, cDd, bzN, cDe, cDf, bzO, axZ, bzP, bzQ, IC, ax0, ax1 int32
	var ax2, bzR, cDg, cDh, h6, ax3, ax4, ax5, bzS, cDi, cDj, cDk, cDl, ax6, bzT, bzU int32
	var xT, xU, xV, xW, xX, bzV, bzW, ax7, bzX, bzY, bzZ, ax8, bz0, bz1, xY, ax9 int32
	var aya, ayb, bz2, bz3, ayc, bs, bz4, bz5, xZ, bz6, cDm, ID, cDn, cDo, bz7, cDp int32
	var cDq, bz8, ayd, di, aye, bz9, bAa, ayf, cDr, bAb, IE, ayg, bAc, cDs, cDt, x0 int32
	var Wx, ayh, cDu, cDv, cDw, ayi, ayj, ayk, ayl, bAd, Wy, IF, Wz, aym, bAe, cDx int32
	var h7, eJ, h8, x1, WA, bAf, cDy, ayn, ayo, cDz, ayp, IG, ayq, bAg, cDA, cDB int32
	var x2, ayr, ays, cDC, cDD, bAh, cDE, IH, II, IJ, IK, ayt, bAi, WB, bAj, bAk int32
	var bAl, h9, oh, oi, oj, WC, bAm, ok, bAn, cDF, eK, ayu, cDG, bAo, cDH, cDI int32
	var bAp, ayv, bAq, bAr, IL, ayw, ayx, ayy, bAs, cDJ, cDK, ia, ayz, ayA, ayB, bAt int32
	var cDL, cDM, cDN, cDO, ayC, bAu, bAv, x3, x4, x5, x6, x7, WD, IM, IN, IO int32
	var bAw, bAx, ayD, ol, bt, IP, WE, ca, WF, cDP, bAy, bAz, bAA, bAB, bAC, cDQ int32
	var cDR, ib, cDS, IQ, bAD, bAE, WG, IR, bAF, WH, ayE, bAG, bAH, bAI, ayF, bAJ int32
	var x8, cDT, bAK, bAL, bAM, bAN, bAO, om, bAP, bAQ, bAR, on, bAS, ayG, bAT, bAU int32
	var cDU, WI, IS, bAV, ayH, bAW, ayI, bAX, WJ, bAY, x9, bAZ, ayJ, IT, bA0, bA1 int32
	var oo, ayK, bA2, bA3, bA4, op, ayL, ayM, bA5, ya, ayN, cDV, cDW, WK, ayO, cDX int32
	var ayP, bA6, yb, bA7, bA8, bA9, yc, bBa, bBb, bBc, ayQ, dj, bBd, bBe, bBf, bBg int32
	var bBh, bBi, bBj, ic, ayR, aa, yd, bBk, bBl, ayS, IU, ayT, eL, cDY, cDZ, bBm int32
	var cD0, bBn, cD1, bBo, ayU, bBp, bBq, cD2, ayV, WL, cD3, cD4, cD5, bBr, ayW, IV int32
	var IW, bBs, ayX, ayY, bBt, cD6, WM, eM, eN, cL, cb, oq, ayZ, bBu, bBv, bBw int32
	var bBx, cD7, cD8, bBy, IX, ay0, bBz, cD9, cEa, id, WN, bBA, cEb, cEc, bBB, bBC int32
	var bBD, ay1, ie, ig, ih, ii, bBE, IY, bBF, bBG, bBH, bBI, bBJ, bBK, ay2, ay3 int32
	var WO, bBL, ay4, bBM, ye, yf, bBN, ay5, bBO, bBP, cEd, cEe, bBQ, IZ, ay6, bBR int32
	var cEf, cEg, or, ay7, bBS, cEh, cEi, bBT, cEj, bBU, WP, bBV, bBW, cEk, cEl, os int32
	var ot, ou, ij, ay8, WQ, ov, bBX, bBY, eO, ay9, cEm, bBZ, cEn, cEo, bB0, aza int32
	var bB1, bB2, I0, azb, azc, azd, bB3, cEp, cEq, ik, aze, azf, azg, bB4, cEr, cEs int32
	var cEt, cEu, azh, bB5, bB6, yg, yh, yi, yj, yk, bB7, bB8, bB9, bCa, azi, bCb int32
	var cEv, cEw, cEx, bCc, azj, bCd, yl, bCe, azk, bCf, azl, bCg, azm, azn, bCh, I1 int32
	var cM, bCi, WR, bCj, cEy, bCk, azo, eP, cEz, bCl, bCm, azp, cEA, cEB, bCn, cEC int32
	var cED, azq, bCo, I2, azr, bCp, azs, eQ, eR, cN, cc, ow, azt, bCq, bCr, bCs int32
	var bCt, cEE, cEF, bCu, I3, azu, bCv, cEG, cEH, il, WS, bCw, cEI, cEJ, bCx, bCy int32
	var bCz, azv, im, in, io, ip, bCA, I4, bCB, bCC, bCD, bCE, WT, WU, WV, bCF int32
	var azw, bCG, ym, yn, bCH, azx, bCI, bCJ, cEK, cEL, bCK, I5, azy, bCL, cEM, cEN int32
	var ox, azz, bCM, cEO, cEP, bCN, cEQ, azA, bCO, WW, bCP, bCQ, cER, cES, oy, oz int32
	var iq, oA, WX, azB, oB, bCR, bCS, eS, azC, cET, bCT, cEU, cEV, bCU, azD, bCV int32
	var bCW, I6, azE, azF, azG, bCX, cEW, cEX, ir, azH, azI, azJ, bCY, cEY, cEZ, cE0 int32
	var cE1, azK, bCZ, bC0, yo, yp, yq, yr, ys, bC1, I7, I8, WY, I9, bC2, bC3 int32
	var azL, aq, oC, WZ, Ja, cd, W0, cE2, bC4, bC5, bC6, bC7, bC8, cE3, cE4, dk int32
	var oD, bC9, bDa, bDb, bDc, bDd, bDe, bDf, oE, bDg, bDh, W1, Jb, bDi, W2, azM int32
	var bDj, bDk, bDl, azN, bDm, yt, cE5, bDn, bDo, bDp, bDq, bDr, oF, bDs, bDt, bDu int32
	var oG, bDv, azO, bDw, bDx, cE6, W3, Jc, bDy, azP, bDz, azQ, bDA, W4, bDB, Jd int32
	var cE7, cE8, bDC, azR, bDD, bDE, cE9, cFa, bDF, cFb, bDG, azS, Je, bDH, bDI, yu int32
	var azT, cFc, cFd, bDJ, bDK, bDL, bDM, cFe, cFf, bDN, cFg, bDO, bDP, bDQ, yv, azU int32
	var cFh, cFi, bDR, bDS, bDT, bDU, cFj, cFk, W5, cFl, cFm, bDV, Jf, Jg, cFn, cFo int32
	var W6, azV, cFp, azW, bDW, yw, bDX, bDY, bDZ, yx, bD0, bD1, bD2, azX, dl, bD3 int32
	var bD4, bD5, bD6, bD7, azY, is, bD8, ab, yy, bD9, bEa, azZ, Jh, W7, it, bEb int32
	var cFq, bEc, cFr, bEd, az0, bEe, bEf, cFs, az1, W8, cFt, cFu, cFv, bEg, az2, Ji int32
	var Jj, bEh, az3, az4, bEi, cFw, W9, eT, eU, cO, ce, oH, az5, bEj, bEk, bEl int32
	var bEm, cFx, cFy, bEn, Jk, az6, bEo, cFz, cFA, iu, Xa, bEp, cFB, cFC, bEq, bEr int32
	var bEs, az7, iv, iw, ix, iy, bEt, Jl, bEu, bEv, bEw, bEx, bEy, bEz, az8, az9 int32
	var Xb, bEA, aAa, bEB, yz, yA, bEC, aAb, bED, bEE, cFD, cFE, aAc, cFF, bEF, aAd int32
	var aAe, Xc, bEG, cFG, cFH, bEH, yB, aAf, bEI, cFI, cFJ, cFK, bEJ, Xd, bEK, bEL int32
	var cFL, cFM, oI, oJ, iz, oK, aAg, oL, Xe, bEM, bEN, eV, aAh, cFN, bEO, cFO int32
	var cFP, bEP, aAi, bEQ, bER, Jm, aAj, aAk, aAl, bES, cFQ, cFR, iA, aAm, aAn, aAo int32
	var bET, cFS, cFT, cFU, cFV, aAp, bEU, bEV, yC, yD, yE, yF, yG, bEW, bEX, bEY int32
	var aAq, bEZ, bE0, cFW, cFX, bE1, aAr, bE2, yH, aAs, bE3, bE4, aAt, aAu, aAv, aAw int32
	var bE5, Jn, cP, bE6, Xf, bE7, cFY, bE8, aAx, eW, bE9, bFa, aAy, cFZ, cF0, bFb int32
	var cF1, cF2, aAz, bFc, Jo, bFd, aAA, eX, eY, cQ, cf, oM, aAB, bFe, bFf, bFg int32
	var bFh, cF3, cF4, bFi, Jp, aAC, bFj, cF5, cF6, iB, Xg, bFk, cF7, cF8, bFl, bFm int32
	var bFn, aAD, iC, iD, iE, iF, bFo, Jq, bFp, bFq, bFr, bFs, bFt, bFu, Xh, Xi int32
	var bFv, Xj, aAE, bFw, yI, yJ, bFx, aAF, bFy, bFz, cF9, cGa, aAG, cGb, bFA, aAH int32
	var aAI, Xk, bFB, cGc, cGd, bFC, yK, aAJ, bFD, cGe, cGf, cGg, aAK, bFE, Xl, bFF int32
	var bFG, cGh, cGi, oN, oO, oP, iG, Xm, bFH, oQ, aAL, bFI, eZ, aAM, cGj, bFJ int32
	var cGk, cGl, bFK, aAN, bFL, bFM, Jr, aAO, aAP, aAQ, bFN, cGm, cGn, iH, aAR, aAS int32
	var aAT, bFO, cGo, cGp, cGq, cGr, aAU, bFP, bFQ, yL, yM, yN, yO, yP, bFR, Js int32
	var Jt, Ju, Xn, bFS, bFT, aAV, ar, oR, Xo, Jv, cg, Xp, cGs, bFU, bFV, bFW int32
	var bFX, bFY, cGt, cGu, dm, oS, bFZ, bF0, bF1, bF2, bF3, bF4, bF5, oT, bF6, bF7 int32
	var Xq, Jw, bF8, Xr, aAW, bF9, bGa, bGb, aAX, bGc, yQ, cGv, bGd, bGe, bGf, bGg int32
	var bGh, oU, bGi, bGj, bGk, oV, bGl, aAY, bGm, bGn, cGw, Xs, Jx, bGo, aAZ, bGp int32
	var aA0, bGq, Xt, bGr, Jy, bGs, aA1, bGt, bGu, cGx, cGy, bGv, cGz, bGw, bGx, aA2 int32
	var Jz, bGy, bGz, yR, aA3, bGA, bGB, bGC, bGD, cGA, cGB, bGE, cGC, bGF, bGG, bGH int32
	var yS, aA4, bGI, bGJ, bGK, bGL, cGD, cGE, Xu, cGF, bGM, cGG, yT, bGN, aA5, aA6 int32
	var bGO, bGP, bGQ, bGR, aA7, bGS, bGT, cGH, dn, cGI, Xv, cGJ, aA8, bGU, bGV, iI int32
	var aA9, S, yU, bGW, bGX, aBa, aBb, bGY, bGZ, e0, aBc, aBd, bG0, cGK, Xw, cGL int32
	var bG1, aBe, bG2, bG3, cGM, aBf, Xx, cGN, cGO, cGP, bG4, aBg, JA, bG5, cGQ, aBh int32
	var oW, oX, oY, e1, iJ, aBi, aBj, cGR, bG6, JB, aBk, bG7, cGS, cGT, oZ, Xy int32
	var bG8, cGU, cGV, bG9, aBl, yV, yW, yX, yY, bHa, bHb, aBm, cGW, cGX, bHc, cGY int32
	var aBn, aBo, aBp, bHd, aBq, Xz, bHe, bHf, bHg, bHh, yZ, y0, o0, y1, do, y2 int32
	var bHi, y3, y4, bHj, bHk, cGZ, cG0, bHl, JC, aBr, bHm, cG1, cG2, o1, aBs, bHn int32
	var cG3, cG4, bHo, aBt, aBu, bHp, bHq, cG5, cG6, bHr, XA, bHs, bHt, cG7, cG8, o2 int32
	var o3, iK, o4, o5, bHu, XB, aBv, bHv, e2, aBw, cG9, bHw, cHa, cHb, bHx, aBx int32
	var bHy, bHz, JD, aBy, aBz, aBA, bHA, cHc, cHd, iL, aBB, aBC, aBD, bHB, cHe, cHf int32
	var cHg, cHh, aBE, bHC, bHD, y5, y6, y7, y8, y9, bHE, bHF, bHG, aBF, bHH, cHi int32
	var bHI, aBG, za, bHJ, XC, bHK, bHL, aBH, aBI, bHM, aBJ, bu, bHN, XD, bHO, bHP int32
	var JE, bHQ, cHj, bHR, aBK, bHS, bHT, e3, aBL, bHU, aBM, cHk, cHl, bHV, cHm, cHn int32
	var aBN, bHW, JF, bHX, cHo, aBO, cHp, XE, o6, o7, o8, e4, iM, aBP, aBQ, cHq int32
	var bHY, JG, aBR, bHZ, cHr, cHs, o9, XF, bH0, cHt, cHu, bH1, aBS, zb, zc, zd int32
	var ze, bH2, bH3, aBT, cHv, cHw, bH4, cHx, aBU, XG, XH, bH5, XI, bH6, bH7, aBV int32
	var bH8, bH9, zf, zg, pa, zh, dp, zi, bIa, zj, zk, bIb, bIc, cHy, cHz, bId int32
	var JH, aBW, bIe, cHA, cHB, pb, aBX, bIf, cHC, cHD, bIg, XJ, bIh, bIi, cHE, bIj int32
	var aBY, bIk, XK, bIl, bIm, cHF, cHG, pc, pd, pe, iN, XL, aBZ, pf, bIn, bIo int32
	var e5, aB0, cHH, bIp, cHI, cHJ, bIq, aB1, bIr, bIs, JI, aB2, aB3, aB4, bIt, cHK int32
	var cHL, iO, aB5, aB6, aB7, bIu, cHM, cHN, cHO, cHP, aB8, bIv, bIw, zl, zm, zn int32
	var zo, zp, bIx, JJ, JK, JL, XM, bIy, bIz, aB9, bv, pg, XN, JM, ch, XO int32
	var cHQ, bIA, bIB, bIC, bID, bIE, cHR, cHS, iP, cHT, JN, bIF, bIG, XP, JO, bIH int32
	var XQ, aCa, bII, bIJ, bIK, aCb, bIL, zq, cHU, bIM, bIN, bIO, bIP, bIQ, ph, bIR int32
	var bIS, bIT, pi, bIU, aCc, bIV, bIW, cHV, XR, JP, bIX, aCd, bIY, aCe, bIZ, XS int32
	var bI0, pj, aCf, aCg, cHW, aCh, cHX, aCi, bI1, bI2, bI3, cHY, bI4, bI5, aCj, bI6 int32
	var cHZ, cH0, bI7, aCk, JQ, bI8, bI9, iQ, aCl, aCm, aCn, cH1, aCo, cH2, aCp, bJa int32
	var bJb, bJc, cH3, bJd, bJe, bJf, bJg, cH4, cH5, bJh, bJi, bJj, iR, aCq, aCr, aCs int32
	var cH6, aCt, cH7, aCu, bJk, bJl, bJm, cH8, bJn, bJo, bJp, bJq, cH9, cIa, bJr, cIb int32
	var cIc, cId, zr, XT, bJs, bJt, zs, aCv, aCw, bJu, bJv, bJw, bJx, aCx, bJy, bJz int32
	var dq, XU, cIe, aCy, bJA, aCz, bJB, iS, T, zt, bJC, bJD, aCA, aCB, bJE, bJF int32
	var e6, aCC, aCD, bJG, cIf, XV, cIg, bJH, aCE, bJI, bJJ, cIh, aCF, XW, cIi, cIj int32
	var cIk, bJK, aCG, JR, bJL, cIl, aCH, pk, pl, pm, e7, iT, aCI, aCJ, cIm, bJM int32
	var JS, aCK, bJN, cIn, cIo, pn, XX, bJO, cIp, cIq, bJP, bJQ, aCL, zu, zv, zw int32
	var zx, bJR, bJS, aCM, cIr, cIs, bJT, cIt, aCN, aCO, aCP, bJU, aCQ, XY, bJV, bJW int32
	var bJX, bJY, zy, po, zz, zA, dr, zB, bJZ, zC, zD, bJ0, bJ1, cIu, cIv, bJ2 int32
	var JT, aCR, bJ3, cIw, cIx, pp, aCS, bJ4, cIy, cIz, bJ5, aCT, aCU, bJ6, bJ7, cIA int32
	var cIB, bJ8, XZ, bJ9, bKa, cIC, cID, pq, pr, iU, ps, bKb, pt, aCV, X0, bKc int32
	var e8, aCW, cIE, bKd, cIF, cIG, bKe, aCX, bKf, bKg, JU, aCY, aCZ, aC0, bKh, cIH int32
	var cII, iV, aC1, aC2, aC3, bKi, cIJ, cIK, cIL, cIM, aC4, bKj, bKk, zE, zF, zG int32
	var zH, zI, bKl, bKm, bKn, aC5, bKo, cIN, bKp, aC6, zJ, bKq, bKr, bKs, aC7, X1 int32
	var aC8, bKt, aC9, bw, bKu, X2, bKv, bKw, JV, bKx, cIO, bKy, aDa, bKz, bKA, e9 int32
	var aDb, bKB, aDc, cIP, cIQ, bKC, cIR, cIS, aDd, bKD, JW, bKE, cIT, aDe, cIU, X3 int32
	var pu, pv, pw, fa, iW, aDf, aDg, cIV, bKF, JX, aDh, bKG, cIW, cIX, px, X4 int32
	var bKH, cIY, cIZ, bKI, bKJ, aDi, zK, zL, zM, zN, bKK, bKL, aDj, cI0, cI1, bKM int32
	var cI2, aDk, X5, X6, bKN, X7, bKO, bKP, aDl, bKQ, bKR, zO, zP, zQ, py, ds int32
	var zR, bKS, zS, zT, bKT, bKU, cI3, cI4, bKV, JY, aDm, bKW, cI5, cI6, pz, aDn int32
	var bKX, cI7, cI8, bKY, X8, bKZ, bK0, cI9, bK1, aDo, bK2, X9, bK3, bK4, cJa, cJb int32
	var pA, pB, pC, iX, pD, aDp, Ya, bK5, bK6, fb, aDq, cJc, bK7, cJd, cJe, bK8 int32
	var aDr, bK9, bLa, JZ, aDs, aDt, aDu, bLb, cJf, cJg, iY, aDv, aDw, aDx, bLc, cJh int32
	var cJi, cJj, cJk, aDy, bLd, bLe, zU, zV, zW, zX, zY, bLf, J0, J1, J2, Yb int32
	var bLg, bLh, aDz, as, pE, Yc, J3, ci, Yd, cJl, bLi, bLj, bLk, bLl, bLm, cJm int32
	var cJn, iZ, cJo, bLn, bLo, bLp, J4, bLq, bLr, Ye, J5, bLs, Yf, aDA, bLt, bLu int32
	var bLv, aDB, bLw, zZ, cJp, bLx, bLy, bLz, bLA, bLB, pF, bLC, bLD, bLE, pG, bLF int32
	var aDC, bLG, bLH, cJq, Yg, J6, bLI, aDD, bLJ, aDE, bLK, Yh, bLL, pH, aDF, aDG int32
	var cJr, aDH, cJs, aDI, bLM, bLN, bLO, cJt, bLP, bLQ, aDJ, bLR, cJu, cJv, bLS, aDK int32
	var J7, bLT, bLU, i0, aDL, aDM, aDN, cJw, aDO, cJx, aDP, bLV, bLW, bLX, cJy, bLY int32
	var bLZ, bL0, bL1, cJz, cJA, bL2, bL3, bL4, i1, aDQ, aDR, aDS, cJB, aDT, cJC, aDU int32
	var bL5, bL6, bL7, cJD, bL8, bL9, bMa, bMb, cJE, cJF, bMc, cJG, cJH, cJI, z0, z1 int32
	var Yi, Yj, z2, z3, aDV, aDW, bMd, bMe, bMf, J8, bMg, aDX, bMh, bMi, dt, Yk int32
	var cJJ, aDY, bMj, bMk, i2, aDZ, U, z4, bMl, bMm, aD0, aD1, bMn, bMo, fc, aD2 int32
	var aD3, bMp, cJK, J9, cJL, bMq, aD4, bMr, bMs, cJM, aD5, Yl, cJN, cJO, cJP, bMt int32
	var aD6, Ka, cJQ, cJR, aD7, pI, pJ, pK, fd, i3, aD8, aD9, cJS, bMu, Kb, aEa int32
	var bMv, cJT, cJU, pL, Ym, bMw, cJV, cJW, bMx, bMy, aEb, z5, z6, z7, z8, bMz int32
	var bMA, bMB, bMC, aEc, cJX, cJY, bMD, cJZ, aEd, aEe, aEf, bME, aEg, Yn, bMF, bMG int32
	var bMH, bMI, z9, pM, Aa, Ab, du, Ac, bMJ, Ad, Ae, bMK, bML, cJ0, cJ1, bMM int32
	var Kc, aEh, bMN, cJ2, cJ3, pN, aEi, bMO, cJ4, cJ5, bMP, aEj, bMQ, bMR, bMS, bMT int32
	var bMU, cJ6, cJ7, bMV, Yo, bMW, bMX, cJ8, cJ9, pO, pP, i4, pQ, bMY, Yp, pR int32
	var aEk, bMZ, fe, aEl, cKa, bM0, cKb, cKc, bM1, aEm, bM2, bM3, Kd, aEn, aEo, aEp int32
	var bM4, cKd, cKe, i5, aEq, aEr, aEs, bM5, cKf, cKg, cKh, cKi, aEt, bM6, bM7, Af int32
	var Ag, Ah, Ai, Aj, bM8, bM9, bNa, aEu, bNb, bNc, aEv, Ak, bNd, bNe, bNf, aEw int32
	var aEx, bNg, aEy, bx, bNh, Yq, bNi, bNj, Ke, bNk, cKj, bNl, aEz, bNm, bNn, ff int32
	var aEA, bNo, aEB, cKk, cKl, bNp, cKm, cKn, aEC, bNq, Kf, cKo, cKp, aED, cKq, Kg int32
	var pS, pT, pU, fg, i6, aEE, aEF, cKr, bNr, Kh, aEG, bNs, cKs, cKt, pV, Yr int32
	var bNt, cKu, cKv, bNu, bNv, aEH, Al, Am, An, Ao, bNw, bNx, bNy, bNz, aEI, cKw int32
	var cKx, bNA, cKy, aEJ, Ys, Yt, bNB, Yu, aEK, bNC, bND, bNE, bNF, Ap, Aq, pW int32
	var Ar, dv, As, bNG, At, Au, bNH, bNI, cKz, cKA, bNJ, Ki, aEL, bNK, cKB, cKC int32
	var pX, aEM, bNL, cKD, cKE, bNM, aEN, bNN, bNO, bNP, bNQ, bNR, cKF, cKG, aEO, bNS int32
	var Yv, bNT, bNU, cKH, cKI, pY, pZ, p0, i7, aEP, Yw, p1, bNV, bNW, fh, aEQ int32
	var cKJ, bNX, cKK, cKL, bNY, aER, bNZ, bN0, Kj, aES, aET, aEU, bN1, cKM, cKN, i8 int32
	var aEV, aEW, aEX, bN2, cKO, cKP, cKQ, cKR, aEY, bN3, bN4, Av, Aw, Ax, Ay, Az int32
	var bN5, Kk, Kl, Km, Yx, bN6, bN7, aEZ, at, p2, Yy, Kn, Yz, cj, cKS, bN8 int32
	var bN9, bOa, bOb, bOc, cKT, cKU, i9, p3, YA, YB, YC, Ko, bOd, bOe, YD, Kp int32
	var bOf, YE, aE0, bOg, bOh, bOi, aE1, bOj, AA, cKV, bOk, bOl, bOm, bOn, bOo, p4 int32
	var bOp, bOq, bOr, p5, bOs, aE2, bOt, bOu, cKW, YF, Kq, bOv, aE3, bOw, aE4, bOx int32
	var YG, bOy, p6, aE5, aE6, cKX, YH, cKY, bOz, bOA, bOB, bOC, bOD, bOE, bOF, bOG int32
	var cKZ, bOH, bOI, aE7, bOJ, cK0, cK1, bOK, aE8, Kr, bOL, bOM, ja, aE9, aFa, aFb int32
	var cK2, YI, cK3, bON, bOO, bOP, bOQ, bOR, bOS, bOT, bOU, cK4, bOV, bOW, bOX, bOY int32
	var cK5, cK6, bOZ, bO0, bO1, jb, aFc, aFd, aFe, cK7, YJ, cK8, bO2, bO3, bO4, bO5 int32
	var bO6, bO7, bO8, bO9, cK9, bPa, bPb, bPc, bPd, cLa, cLb, bPe, cLc, cLd, AB, Ks int32
	var bPf, Kt, aFf, cLe, AC, cLf, YK, bPg, cLg, cLh, bPh, bPi, jc, aFg, au, AD int32
	var aFh, jd, aFi, bPj, bPk, bPl, aFj, cLi, bPm, aFk, Ku, bPn, cLj, cLk, YL, AE int32
	var aFl, cLl, cLm, bPo, cLn, cLo, bPp, aFm, aFn, aFo, aFp, bPq, p7, YM, aFq, bPr int32
	var cLp, AF, p8, je, AG, YN, bPs, cLq, aFr, aFs, cLr, aFt, Kv, aFu, bPt, cLs int32
	var cLt, AH, aFv, aFw, cLu, cLv, bPu, cLw, Kw, Kx, Ky, Kz, bPv, bPw, aFx, bPx int32
	var YO, aFy, bPy, aFz, aFA, ck, jf, bPz, KA, bPA, cLx, KB, aFB, bPB, bPC, aFC int32
	var cLy, bPD, KC, aFD, bPE, cLz, cLA, AI, YP, aFE, cLB, cLC, cLD, aFF, aFG, aFH int32
	var aFI, bPF, YQ, aFJ, bPG, cLE, jg, fi, jh, AJ, YR, bPH, cLF, aFK, aFL, cLG int32
	var aFM, KD, aFN, bPI, cLH, cLI, AK, aFO, aFP, cLJ, cLK, bPJ, cLL, KE, KF, KG int32
	var KH, aFQ, cl, AL, by, cm, bPK, aFR, cLM, bPL, bPM, bPN, bPO, bPP, cLN, cLO int32
	var ji, cLP, KI, bPQ, bPR, YS, KJ, bPS, YT, aFS, bPT, bPU, bPV, aFT, bPW, cLQ int32
	var bPX, bPY, bPZ, bP0, bP1, p9, bP2, bP3, bP4, qa, bP5, aFU, bP6, bP7, cLR, YU int32
	var KK, bP8, aFV, bP9, aFW, bQa, YV, bQb, AM, bQc, aFX, KL, bQd, bQe, qb, aFY int32
	var bQf, bQg, bQh, qc, aFZ, aF0, cLS, jj, KM, bQi, KN, aF1, cLT, AN, cLU, YW int32
	var bQj, cLV, cLW, bQk, jk, bQl, aF2, V, AO, YX, dw, aF3, bQm, bQn, bQo, bQp int32
	var aF4, cLX, bQq, KO, aF5, bQr, cLY, cLZ, AP, YY, aF6, cL0, cL1, bQs, cL2, cL3 int32
	var bQt, aF7, aF8, aF9, aGa, aGb, qd, bQu, aGc, bQv, bQw, cL4, qe, jl, jm, AQ int32
	var YZ, bQx, cL5, aGd, aGe, cL6, aGf, KP, aGg, bQy, cL7, cL8, AR, aGh, aGi, cL9 int32
	var cMa, bQz, cMb, KQ, KR, KS, KT, cMc, qf, jn, jo, qg, cMd, bQA, cMe, cMf int32
	var cMg, bQB, cMh, bQC, aGj, aGk, bQD, KU, aGl, bQE, cMi, cMj, qh, aGm, bQF, cMk int32
	var cMl, bQG, AS, AT, AU, bQH, bQI, aGn, bQJ, bQK, aGo, bQL, KV, aGp, bQM, aGq int32
	var aGr, aG, dx, bQN, AV, bQO, cMm, KW, aGs, bQP, bQQ, bQR, aGt, cMn, bQS, KX int32
	var aGu, bQT, cMo, cMp, AW, Y0, aGv, cMq, cMr, cMs, aGw, aGx, aGy, aGz, aGA, bQU int32
	var aGB, bQV, bQW, cMt, jp, jq, qi, Y1, AX, bQX, cMu, aGC, aGD, cMv, aGE, KY int32
	var aGF, bQY, cMw, cMx, AY, aGG, aGH, cMy, cMz, bQZ, cMA, KZ, K0, K1, K2, cMB int32
	var jr, js, qj, qk, cMC, bQ0, cMD, cME, cMF, bQ1, cMG, bQ2, aGI, aGJ, bQ3, K3 int32
	var aGK, bQ4, cMH, cMI, ql, aGL, bQ5, cMJ, cMK, bQ6, AZ, A0, A1, Y2, aGM, Y3 int32
	var aGN, cn, A2, bz, co, bQ7, aGO, cML, bQ8, bQ9, bRa, bRb, bRc, cMM, cMN, jt int32
	var cMO, K4, bRd, bRe, Y4, K5, bRf, Y5, aGP, bRg, bRh, bRi, aGQ, bRj, cMP, bRk int32
	var bRl, bRm, bRn, bRo, qm, bRp, bRq, bRr, qn, bRs, aGR, bRt, bRu, cMQ, Y6, K6 int32
	var bRv, aGS, bRw, aGT, bRx, Y7, bRy, A3, bRz, aGU, K7, bRA, bRB, qo, aGV, bRC int32
	var bRD, bRE, qp, aGW, aGX, cMR, A4, K8, bRF, K9, aGY, cMS, A5, cMT, Y8, bRG int32
	var cMU, cMV, bRH, aGZ, ju, bRI, W, A6, Y9, dy, aG0, bRJ, bRK, bRL, aG1, cMW int32
	var bRM, La, aG2, bRN, cMX, cMY, A7, Za, aG3, cMZ, cM0, bRO, cM1, cM2, bRP, aG4 int32
	var aG5, aG6, aG7, aG8, qq, Zb, aG9, aHa, bRQ, cM3, qr, jv, jw, A8, Zc, bRR int32
	var cM4, aHb, aHc, cM5, aHd, Lb, aHe, bRS, cM6, cM7, A9, aHf, aHg, cM8, cM9, bRT int32
	var cNa, Lc, Ld, Le, Lf, cNb, qs, jx, jy, qt, cNc, bRU, cNd, cNe, cNf, bRV int32
	var cNg, bRW, aHh, aHi, bRX, Lg, aHj, bRY, cNh, cNi, qu, aHk, bRZ, cNj, cNk, bR0 int32
	var Ba, Bb, Bc, bR1, aHl, bR2, bR3, bR4, aHm, Lh, aHn, bR5, aHo, aHp, aH, dz int32
	var bR6, Bd, bR7, cNl, Li, aHq, bR8, bR9, bSa, aHr, cNm, bSb, Lj, aHs, bSc, cNn int32
	var cNo, Be, Zd, aHt, cNp, cNq, cNr, aHu, aHv, aHw, aHx, aHy, Ze, aHz, aHA, bSd int32
	var cNs, jz, jA, qv, Zf, Bf, bSe, cNt, aHB, aHC, cNu, aHD, Lk, aHE, bSf, cNv int32
	var cNw, Bg, aHF, aHG, cNx, cNy, bSg, cNz, Ll, Lm, Ln, Lo, cNA, jB, jC, qw int32
	var qx, cNB, bSh, cNC, cND, cNE, bSi, cNF, bSj, aHH, aHI, bSk, Lp, aHJ, bSl, cNG int32
	var cNH, qy, aHK, bSm, cNI, cNJ, bSn, Bh, Bi, Bj, Zg, aHL, Zh, aHM, cp, Bk int32
	var bA, cq, bSo, aHN, cNK, bSp, bSq, bSr, bSs, bSt, cNL, cNM, jD, cNN, Lq, bSu int32
	var bSv, Zi, Lr, bSw, Zj, aHO, bSx, bSy, bSz, aHP, bSA, cNO, bSB, bSC, bSD, bSE int32
	var bSF, qz, bSG, bSH, bSI, qA, bSJ, aHQ, bSK, bSL, cNP, Zk, Ls, bSM, aHR, bSN int32
	var aHS, bSO, Zl, bSP, Bl, bSQ, aHT, Lt, bSR, bSS, qB, aHU, bST, bSU, bSV, qC int32
	var aHV, aHW, bSW, Lu, Lv, cNQ, cNR, Zm, aHX, cNS, aHY, bSX, Bm, bSY, bSZ, bS0 int32
	var Bn, bS1, bS2, bS3, aHZ, dA, bS4, bS5, bS6, bS7, bS8, aH0, bS9, jE, K, Bo int32
	var bTa, bTb, Zn, Lw, Zo, fj, bTc, cNT, bTd, cNU, bTe, aH1, bTf, bTg, cNV, aH2 int32
	var Zp, cNW, cNX, cNY, bTh, aH3, Lx, bTi, Ly, bTj, Zq, Zr, aH4, cNZ, aH5, fk int32
	var bB, cR, qD, aH6, bTk, bTl, bTm, bTn, cN0, cN1, bTo, Lz, aH7, bTp, cN2, cN3 int32
	var qE, Zs, bTq, cN4, cN5, bTr, bTs, bTt, aH8, jF, jG, jH, bTu, LA, bTv, bTw int32
	var bTx, bTy, bTz, bTA, Zt, Zu, bTB, Zv, aH9, bTC, Bp, Bq, bTD, aIa, bTE, bTF int32
	var cN6, cN7, aIb, cN8, bTG, aIc, aId, Zw, bTH, cN9, cOa, bTI, Br, aIe, bTJ, cOb int32
	var cOc, cOd, aIf, bTK, Zx, bTL, bTM, cOe, qF, qG, qH, jI, qI, Zy, bTN, aIg int32
	var bTO, fl, aIh, cOf, bTP, cOg, cOh, bTQ, aIi, bTR, bTS, LB, aIj, aIk, aIl, bTT int32
	var cOi, cOj, jJ, aIm, aIn, aIo, bTU, cOk, cOl, cOm, cOn, aIp, bTV, bTW, Bs, Bt int32
	var Bu, Bv, Bw, bTX, Zz, ZA, ZB, ZC, cOo, qJ, jK, qK, jL, qL, cOp, bTY int32
	var cOq, cOr, cOs, bTZ, cOt, bT0, aIq, aIr, bT1, LC, aIs, bT2, cOu, cOv, qM, aIt int32
	var bT3, cOw, cOx, bT4, Bx, By, Bz, BA, bT5, bT6, bT7, aIu, bT8, aIv, qN, bT9 int32
	var bUa, aIw, aIx, aIy, bUb, aIz, aIA, bUc, BB, a9, bUd, ZD, bUe, cOy, bUf, aIB int32
	var dB, bUg, cOz, bUh, ZE, cOA, cOB, bUi, cOC, cOD, bUj, aIC, LD, bUk, aID, bUl int32
	var cOE, aIE, fm, fn, cS, qO, cr, aIF, bUm, bUn, bUo, bUp, cOF, cOG, bUq, LE int32
	var aIG, bUr, cOH, cOI, jM, ZF, bUs, cOJ, cOK, bUt, bUu, bUv, aIH, jN, jO, jP int32
	var jQ, bUw, LF, bUx, bUy, bUz, bUA, bUB, bUC, bUD, ZG, ZH, ZI, bUE, aII, bUF int32
	var BC, BD, bUG, aIJ, bUH, bUI, cOL, cOM, aIK, cON, bUJ, aIL, aIM, ZJ, bUK, cOO int32
	var cOP, bUL, BE, aIN, bUM, cOQ, cOR, cOS, aIO, bUN, ZK, bUO, bUP, cOT, qP, qQ int32
	var jR, qR, bUQ, aIP, qS, ZL, bUR, fo, aIQ, cOU, bUS, cOV, cOW, bUT, aIR, bUU int32
	var bUV, LG, aIS, aIT, aIU, bUW, cOX, cOY, jS, aIV, aIW, aIX, bUX, cOZ, cO0, cO1 int32
	var cO2, aIY, bUY, bUZ, BF, BG, BH, BI, BJ, bU0, ZM, ZN, ZO, ZP, cO3, jT int32
	var qT, jU, qU, qV, cO4, bU1, cO5, cO6, cO7, bU2, cO8, bU3, aIZ, aI0, bU4, LH int32
	var aI1, bU5, cO9, cPa, qW, aI2, bU6, cPb, cPc, bU7, BK, BL, BM, BN, ZQ, ZR int32
	var aI3, ZS, bU8, bU9, aI4, qX, av, LI, ZT, cs, ZU, cPd, bVa, bVb, bVc, bVd int32
	var bVe, cPe, cPf, dC, qY, bVf, bVg, bVh, bVi, bVj, bVk, bVl, qZ, bVm, bVn, ZV int32
	var LJ, bVo, ZW, aI5, bVp, bVq, bVr, aI6, bVs, BO, cPg, bVt, bVu, bVv, bVw, bVx int32
	var q0, bVy, bVz, bVA, q1, bVB, aI7, bVC, bVD, cPh, ZX, LK, bVE, aI8, bVF, aI9 int32
	var bVG, ZY, bVH, LL, bVI, aJa, bVJ, bVK, cPi, cPj, bVL, cPk, bVM, bVN, aJb, LM int32
	var bVO, bVP, BP, aJc, bVQ, bVR, bVS, bVT, cPl, cPm, bVU, cPn, bVV, bVW, bVX, BQ int32
	var aJd, bVY, bVZ, bV0, bV1, cPo, cPp, ZZ, cPq, bV2, cPr, k, X, cPs, cPt, cPu int32
	var bV3, bV4, aJe, bV5, aJf, bV6, bV7, bV8, cPv, cPw, cPx, cPy, cT, bV9, cPz, Z0 int32
	var cPA, cPB, bWa, bWb, bWc, bWd, BR, aJg, bWe, cPC, h, cPD, cPE, cPF, cPG, aw int32
	var t, cPH, aJh, aJi, aJj, bWf, ay, BS, BT, aJk, bWg, cPI, aJl, aJm, cPJ, bWh int32
	var cPK, bWi, bWj, bWk, Z1, aJn, aJo, LN, jV, LO, aJp, aJq, Z2, Z3, Z4, cPL int32
	var cPM, jW, aJr, bWl, aJs, BU, bWm, bWn, bWo, aJt, aJu, bWp, cPN, aJv, bWq, bWr int32
	var bWs, bWt, bWu, Z5, Z6, bWv, Z7, Z8, bWw, Z9, bWx, cPO, bWy, bWz, bWA, bWB int32
	var bWC, cPP, cPQ, cPR, cPS, bWD, F, cPT, LP, L, cPU, cPV, cPW, ba, BV, aaa int32
	var bWE, aJw, aJx, bWF, aab, bWG, bWH, bWI, cPX, aac, aad, bWJ, bWK, cPY, aJy, bWL int32
	var bWM, bWN, bWO, bWP, bWQ, bWR, aae, aJz, bWS, cPZ, bWT, aaf, aJA, cP0, bWU, cP1 int32
	var aJB, bWV, bWW, LQ, bWX, aJC, bWY, bWZ, aJD, bW0, bW1, bW2, aag, aJE, LR, aJF int32
	var cP2, aah, bW3, dD, aJG, bW4, aJH, q2, bW5, bW6, bW7, bW8, bW9, LS, bXa, bXb int32
	var bXc, aai, bXd, bXe, cP3, bXf, bXg, bXh, bXi, cP4, cP5, aaj, q3, aJI, bXj, cP6 int32
	var bXk, bXl, aJJ, bXm, bXn, cP7, aak, bXo, bXp, bXq, bXr, aal, LT, aJK, bXs, aam int32
	var cP8, bXt, aan, cP9, cQa, bXu, bXv, cQb, cQc, aao, aJL, cQd, cQe, aap, bXw, cQf int32
	var bXx, bXy, cQg, bXz, bXA, cQh, aJM, cQi, bXB, bXC, cQj, bXD, bXE, cQk, bXF, bXG int32
	var bXH, bXI, aaq, aJN, LU, aJO, cQl, aar, bXJ, dE, aJP, bXK, aJQ, q4, bXL, bXM int32
	var bXN, bXO, bXP, LV, bXQ, bXR, bXS, aas, bXT, bXU, cQm, bXV, bXW, bXX, bXY, cQn int32
	var cQo, aat, q5, aJR, bXZ, cQp, bX0, bX1, aJS, bX2, bX3, cQq, aau, bX4, bX5, bX6 int32
	var bX7, cQr, cQs, bX8, cQt, ai, aj, cQu, cQv, cQw, bb, BW, aav, bX9, aJT, aJU int32
	var bYa, aaw, bYb, bYc, bYd, cQx, aax, aay, bYe, bYf, cQy, aJV, bYg, bYh, bYi, aaz int32
	var LW, aJW, bYj, aaA, cQz, bYk, aaB, cQA, cQB, bYl, bYm, cQC, cQD, aaC, aJX, cQE int32
	var cQF, aaD, bYn, cQG, bYo, bYp, cQH, bYq, bYr, cQI, bYs, bYt, bYu, aJY, bYv, bYw int32
	var bYx, bYy, bYz, bYA, bYB, bYC, aaE, aJZ, LX, aJ0, cQJ, aaF, bYD, dF, aJ1, bYE int32
	var aJ2, q6, bYF, bYG, bYH, bYI, bYJ, LY, bYK, bYL, bYM, aaG, bYN, bYO, cQK, bYP int32
	var bYQ, bYR, bYS, cQL, cQM, aaH, q7, aJ3, bYT, cQN, bYU, bYV, aJ4, bYW, bYX, cQO int32
	var aaI, bYY, bYZ, bY0, bY1, cQP, cQQ, bY2, cQR, aJ5, aaJ, aaK, LZ, cQS, aJ6, cQT int32
	var dG, cQU, bY3, bY4, cQV, bY5, BX, aJ7, bY6, cQW, cQX, aJ8, aJ9, aaL, aKa, bY7 int32
	var aKb, bY8, bY9, aaM, bZa, bZb, cQY, bZc, cQZ, cQ0, cQ1, bZd, cQ2, aKc, aKd, L0 int32
	var aaN, aaO, aKe, aKf, L1, aaP, aaQ, aKg, bZe, cQ3, bZf, aaR, cQ4, bZg, cQ5, bZh int32
	var cQ6, bZi, cQ7, bZj, bZk, bZl, aKh, q8, cQ8, bZm, bZn, cQ9, bZo, bZp, bZq, cRa int32
	var bZr, aKi, aKj, L3, aaS, bZs, aKk, aKl, L8, aaT, aKm, aKn, Ma, aaU, aaV, aKo int32
	var aKp, Mb, aaW, cRb, cRc, cRd, aKq, BY, BZ, cRe, q9, aKr, C, bZt, r, cRf int32
	var aKs, aKt, aKu, cRg, aKv, aKw, aKx, cRh, aKy, bZu, Mc, Md, aKz, bZv, Me, bZw int32
	var cRi, bZx, bZy, bZz, cRj, cRk, cRl, aKA, bZA, Mf, bZB, cRm, bZC, bZD, cRn, cRo int32
	var cRp, cRq, bZE, aKB, aaX, cRr, aaY, cRs, aKC, cRt, aaZ, bZF, aa0, cRu, cRv, cRw int32
	var bZG, cRx, aKD, bZH, cRy, cRz, aKE, cRA, bZI, cRB, cRC, aKF, aa1, cRD, cRE, aKG int32
	var bZJ, cRF, cRG, aKH, cRH, bZK, cRI, cRJ, bZL, bZM, bZN, cRK, aKI, bZO, cRL, cRM int32
	var aKJ, cRN, bZP, cRO, cRP, aKK, bZQ, bZR, Mg, bZS, Mh, bZT, aKL, bZU, Mi, bZV int32
	var cRQ, bZW, bZX, bZY, cRR, cRS, cRT, aKM, bZZ, Mj, bZ0, cRU, bZ1, bZ2, cRV, cRW int32
	var cRX, bZ3, aKN, cRY, cRZ, aa2, aKO, aa3, aa4, cR0, aKP, cR1, aa5, bZ4, bZ5, aKQ int32
	var aa6, cR2, cR3, cR4, bZ6, cR5, aKR, bZ7, cR6, cR7, aKS, cR8, bZ8, cR9, cSa, B0 int32
	var aKT, aa7, aKU, aKV, aKW, bZ9, b0a, cSb, cSc, cSd, aKX, b0b, cSe, cSf, b0c, b0d int32
	var cSg, aKY, cSh, b0e, cSi, cSj, cSk, b0f, b0g, b0h, b0i, b0j, cSl, aKZ, b0k, cSm int32
	var cSn, aK0, cSo, b0l, cSp, cSq, aK1, aK2, cSr, b0m, aK3, b0n, b0o, cSs, cSt, cSu int32
	var aK4, b0p, aa8, aK5, Mk, cSv, aK6, cSw, p, B1, aZ, cU, cSx, jX, cV, cSy int32
	var aa9, Ml, bC, aba, aK7, b0q, aK8, B2, abb, dH, fp, cSz, aK9, b0r, b0s, b0t int32
	var aLa, b0u, b0v, b0w, b0x, abc, aLb, b0y, aLc, aLd, b0z, b0A, b0B, b0C, abd, abe int32
	var b0D, cSA, cSB, cSC, cSD, b0E, B3, aLe, abf, cSE, cSF, aLf, aLg, b0F, b0G, b0H int32
	var b0I, aLh, cSG, Mm, cSH, b0J, b0K, abg, abh, aLi, b0L, b0M, b0N, abi, b0O, b0P int32
	var b0Q, cSI, aLj, b0R, cSJ, ra, b0S, b0T, b0U, b0V, B4, aLk, abj, cSK, cSL, aLl int32
	var aLm, b0W, b0X, b0Y, b0Z, aLn, cSM, Mn, cSN, b00, b01, abk, abl, aLo, b02, b03 int32
	var b04, abm, b05, b06, b07, cSO, aLp, cSP, cSQ, cSR, cSS, b08, b09, aLq, rb, cST int32
	var cSU, b1a, b1b, aLr, b1c, cSV, abn, b1d, b1e, abo, Mo, b1f, abp, aLs, b1g, b1h int32
	var b1i, b1j, b1k, rc, aLt, aLu, I, cSW, cSX, cSY, dI, A, z, abq, b1l, abr int32
	var aLv, aLw, abs, abt, B5, aLx, abu, b1m, cSZ, cS0, aLy, b1n, abv, b1o, Mp, b1p int32
	var cS1, b1q, b1r, b1s, cS2, cS3, cS4, b1t, abw, b1u, aLz, b1v, Mq, b1w, cS5, b1x int32
	var b1y, cS6, cS7, cS8, cS9, b1z, b1A, cTa, cTb, b1B, cTc, bc, b1C, b1D, fq, cTd int32
	var abx, cTe, aLA, B6, b1E, b1F, cTf, aLB, b1G, aLC, cTg, b1H, b1I, aby, cTh, b1J int32
	var cTi, b1K, cTj, b1L, cTk, Mr, abz, b1M, b1N, cTl, aLD, aLE, cTm, b1O, cTn, aLF int32
	var cTo, aLG, cTp, b1P, abA, aLH, b1Q, cTq, cTr, fr, cTs, Ms, cTt, abB, cTu, b1R int32
	var cTv, cTw, Mt, abC, cTx, b1S, cTy, b1T, b1U, b1V, ct, ad, aLI, aLJ, aLK, cTz int32
	var b1W, b1X, abD, aLL, aLM, aLN, aLO, aLP, aLQ, aLR, aLS, abE, aLT, aLU, abF, b1Y int32
	var rd, cTA, abG, abH, aLV, b1Z, Mu, Mv, b10, cTB, cTC, cTD, Mw, Mx, aLW, abI int32
	var cTE, b11, aLX, b12, cTF, cTG, cTH, cTI, cTJ, b13, cTK, b14, b15, b16, b17, b18 int32
	var cTL, cTM, aLY, re, bD, aLZ, My, cTN, cTO, cTP, cTQ, b19, b2a, b2b, b2c, cTR int32
	var cTS, Mz, aL0, cTT, cu, cTU, abJ, b2d, b2e, b2f, aL1, b2g, MA, b2h, b2i, aL2 int32
	var b2j, b2k, aL3, b2l, aL4, cTV, b2m, b2n, cTW, cTX, B7, rf, jY, rg, aL5, b2o int32
	var abK, bE, abL, MB, abM, b2p, aL6, rh, abN, abO, b2q, b2r, B8, abP, cTY, b2s int32
	var b2t, b2u, cTZ, b2v, b2w, b2x, aL7, abQ, aL8, b2y, MC, b2z, cT0, b2A, cT1, b2B int32
	var aL9, aMa, b2C, MD, b2D, cT2, b2E, cT3, b2F, aMb, ME, B9, aMc, aMd, aMe, aMf int32
	var aMg, cT4, cT5, b2G, cT6, aMh, cT7, b2H, cT8, cT9, b2I, cUa, b2J, b2K, abR, cUb int32
	var b2L, cUc, cUd, aMi, b2M, cUe, cUf, MF, abS, aMj, cUg, cUh, cUi, cUj, cUk, MG int32
	var aMk, aMl, dJ, aMm, MH, aMn, abT, b2N, b2O, MI, cUl, cUm, b2P, b2Q, b2R, cUn int32
	var b2S, b2T, b2U, aMo, cUo, cUp, cUq, MJ, b2V, cUr, cUs, abU, aMp, abV, cUt, aMq int32
	var cUu, cUv, cUw, MK, b2W, cUx, cUy, cUz, b2X, b2Y, cUA, b2Z, cUB, cUC, cUD, aMr int32
	var b20, ML, b21, cUE, b22, b23, b24, cUF, cUG, cUH, aMs, b25, MM, b26, cUI, b27 int32
	var b28, cUJ, cUK, cUL, aMt, aMu, aMv, MN, abW, abX, b29, cUM, b3a, b3b, b3c, b3d int32
	var b3e, cUN, cUO, b3f, aMw, cUP, b3g, b3h, b3i, cUQ, cUR, cUS, cUT, b3j, b3k, aMx int32
	var aMy, cUU, b3l, abY, MO, abZ, b3m, cUV, b3n, cUW, cUX, b3o, cUY, b3p, b3q, ab0 int32
	var aMz, aMA, aMB, aMC, cUZ, cU0, aMD, cU1, MP, b3r, cU2, b3s, cU3, cU4, cU5, fs int32
	var aME, aMF, aMG, cU6, cU7, aMH, b3t, ab1, b3u, MQ, b3v, cU8, b3w, b3x, b3y, cU9 int32
	var cVa, cVb, b3z, ab2, b3A, aMI, b3B, MR, b3C, cVc, b3D, b3E, cVd, cVe, cVf, cVg int32
	var b3F, b3G, cVh, cVi, b3H, cVj, bd, b3I, b3J, ft, cVk, ab3, cVl, Ca, aMJ, b3K int32
	var b3L, cVm, aMK, b3M, aML, cVn, b3N, b3O, ab4, cVo, b3P, b3Q, cVp, cVq, b3R, cVr int32
	var MS, b3S, ab5, b3T, cVs, aMM, aMN, cVt, b3U, b3V, cVu, b3W, cVv, aMO, cVw, b3X int32
	var ab6, aMP, b3Y, cVx, cVy, fu, cVz, MT, cVA, ab7, cVB, b3Z, cVC, cVD, MU, ab8 int32
	var cVE, b30, cVF, b31, b32, b33, b34, cv, aMQ, ae, aMR, aMS, cVG, b35, b36, ab9 int32
	var aMT, aMU, aMV, aMW, aMX, aMY, aMZ, aM0, aca, aM1, aM2, acb, b37, ri, cVH, acc int32
	var acd, aM3, b38, MV, MW, b39, cVI, cVJ, cVK, MX, MY, aM4, ace, cVL, b4a, aM5 int32
	var b4b, cVM, cVN, cVO, cVP, cVQ, b4c, cVR, b4d, b4e, b4f, b4g, b4h, cVS, cVT, aM6 int32
	var rj, bF, aM7, MZ, cVU, cVV, cVW, cVX, b4i, b4j, b4k, b4l, cVY, cVZ, M0, aM8 int32
	var cV0, aI, cV1, acf, b4m, b4n, b4o, aM9, b4p, M1, b4q, b4r, aNa, b4s, b4t, aNb int32
	var b4u, acg, cV2, b4v, b4w, cV3, cV4, Cb, rk, jZ, rl, aNc, b4x, ach, bG, aci int32
	var M2, acj, b4y, aNd, rm, ack, acl, b4z, b4A, Cc, aNe, aNf, b4B, b4C, cV5, b4D int32
	var b4E, cV6, b4F, b4G, b4H, aNg, acm, aNh, b4I, M3, b4J, cV7, b4K, cV8, b4L, aNi int32
	var aNj, b4M, M4, b4N, cV9, b4O, cWa, b4P, aNk, M5, Cd, aNl, aNm, aNn, aNo, aNp int32
	var cWb, cWc, b4Q, cWd, aNq, cWe, b4R, cWf, cWg, b4S, cWh, b4T, b4U, acn, cWi, b4V int32
	var cWj, cWk, aNr, b4W, cWl, cWm, M6, aco, aNs, cWn, cWo, cWp, cWq, cWr, M7, aNt int32
	var aNu, Ce, aNv, M8, aNw, acp, b4X, b4Y, acq, aNx, cWs, b4Z, b40, cWt, b41, b42 int32
	var cWu, b43, b44, b45, aNy, cWv, cWw, cWx, M9, b46, cWy, cWz, acr, aNz, acs, cWA int32
	var aNA, cWB, cWC, cWD, Na, b47, cWE, cWF, cWG, b48, b49, cWH, b5a, cWI, cWJ, cWK int32
	var aNB, b5b, Nb, b5c, cWL, b5d, b5e, b5f, cWM, cWN, cWO, aNC, b5g, Nc, b5h, cWP int32
	var b5i, b5j, cWQ, cWR, cWS, aND, aNE, aNF, Nd, act, acu, b5k, cWT, b5l, b5m, b5n int32
	var b5o, b5p, cWU, cWV, b5q, aNG, cWW, b5r, b5s, b5t, cWX, cWY, cWZ, cW0, b5u, b5v int32
	var aNH, aNI, cW1, b5w, acv, Ne, acw, b5x, cW2, b5y, cW3, cW4, b5z, cW5, b5A, b5B int32
	var acx, aNJ, aNK, aNL, aNM, cW6, aNN, cW7, acy, cW8, b5C, b5D, cW9, b5E, cXa, b5F int32
	var cXb, cXc, fv, Nf, aNO, G, cXd, cXe, b5G, cXf, cXg, aNP, cXh, aNQ, b5H, acz int32
	var b5I, Ng, b5J, cXi, b5K, b5L, b5M, cXj, cXk, cXl, b5N, acA, b5O, aNR, b5P, Nh int32
	var b5Q, cXm, b5R, b5S, cXn, cXo, cXp, cXq, b5T, b5U, cXr, cXs, b5V, cXt, be, b5W int32
	var b5X, fw, cXu, acB, cXv, aNS, Cf, b5Y, b5Z, cXw, aNT, b50, aNU, cXx, b51, b52 int32
	var acC, cXy, b53, b54, cXz, cXA, b55, cXB, Ni, acD, b56, b57, cXC, aNV, aNW, cXD int32
	var b58, b59, cXE, b6a, cXF, aNX, cXG, b6b, acE, aNY, b6c, cXH, cXI, fx, cXJ, Nj int32
	var cXK, acF, cXL, b6d, cXM, cXN, Nk, acG, cXO, b6e, cXP, b6f, b6g, b6h, b6i, cw int32
	var aNZ, af, aN0, aN1, cXQ, b6j, b6k, acH, aN2, aN3, aN4, aN5, aN6, aN7, aN8, aN9 int32
	var acI, aOa, aOb, acJ, b6l, rn, cXR, acK, acL, aOc, b6m, Nl, Nm, b6n, cXS, cXT int32
	var cXU, Nn, No, aOd, acM, cXV, b6o, aOe, b6p, cXW, cXX, cXY, cXZ, cX0, b6q, cX1 int32
	var b6r, b6s, b6t, b6u, b6v, cX2, cX3, aOf, ro, bH, aOg, Np, cX4, cX5, cX6, cX7 int32
	var b6w, b6x, b6y, b6z, cX8, cX9, Nq, aOh, cYa, aJ, cYb, acN, b6A, b6B, b6C, aOi int32
	var b6D, Nr, b6E, b6F, aOj, b6G, b6H, aOk, b6I, acO, cYc, b6J, b6K, cYd, cYe, rp int32
	var acP, b6L, Cg, aOl, bI, Ns, j0, acQ, rq, acR, b6M, aOm, rr, acS, acT, b6N int32
	var b6O, Ch, aOn, aOo, b6P, b6Q, cYf, b6R, b6S, cYg, b6T, b6U, b6V, aOp, acU, aOq int32
	var b6W, Nt, b6X, cYh, b6Y, cYi, b6Z, aOr, aOs, b60, Nu, b61, cYj, b62, cYk, b63 int32
	var aOt, Nv, Ci, aOu, aOv, aOw, aOx, aOy, cYl, cYm, b64, cYn, aOz, cYo, b65, cYp int32
	var cYq, b66, cYr, b67, b68, acV, cYs, b69, cYt, cYu, aOA, b7a, cYv, cYw, Nw, acW int32
	var aOB, cYx, cYy, cYz, cYA, cYB, Nx, aOC, aOD, Cj, aOE, Ny, aOF, acX, b7b, b7c int32
	var acY, aOG, cYC, b7d, b7e, cYD, b7f, b7g, cYE, b7h, b7i, b7j, aOH, cYF, cYG, cYH int32
	var Nz, b7k, cYI, cYJ, acZ, aOI, ac0, cYK, aOJ, cYL, cYM, cYN, NA, b7l, cYO, cYP int32
	var cYQ, b7m, b7n, cYR, b7o, cYS, cYT, cYU, aOK, b7p, NB, b7q, cYV, b7r, b7s, b7t int32
	var cYW, cYX, cYY, aOL, b7u, NC, b7v, cYZ, b7w, b7x, cY0, cY1, cY2, aOM, aON, aOO int32
	var ND, ac1, ac2, b7y, cY3, b7z, b7A, b7B, b7C, b7D, cY4, cY5, b7E, aOP, cY6, b7F int32
	var b7G, b7H, cY7, cY8, cY9, cZa, b7I, b7J, aOQ, aOR, cZb, b7K, ac3, NE, ac4, b7L int32
	var cZc, b7M, cZd, cZe, b7N, cZf, b7O, b7P, ac5, aOS, aOT, aOU, aOV, cZg, aOW, cZh int32
	var ac6, cZi, b7Q, b7R, cZj, b7S, cZk, aOX, cZl, b7T, cZm, cZn, cZo, aOY, aOZ, aO0 int32
	var aO1, ac7, ax, cZp, cZq, j1, aO2, ac8, b7U, b7V, cZr, cZs, j2, aO3, ac9, aO4 int32
	var b7W, cZt, cZu, cZv, aO5, b7X, aO6, ada, cZw, b7Y, cZx, ac, b7Z, cZy, b70, b71 int32
	var cZz, b72, b73, cZA, b74, b75, b76, b77, adb, Ck, b78, cZB, aO7, b79, cZC, cZD int32
	var cZE, cZF, b8a, cZG, aO8, adc, NF, b8b, cZH, b8c, cZI, cZJ, add, aO9, aPa, aPb int32
	var NG, aPc, aPd, aPe, Cl, b8d, cZK, aPf, b8e, cZL, cZM, cZN, cZO, b8f, aPg, cZP int32
	var b8g, b8h, cZQ, cZR, b8i, b8j, cZS, aPh, cZT, ade, b8k, cZU, cZV, cZW, aPi, b8l int32
	var b8m, b8n, b8o, cZX, aPj, b8p, cZY, cZZ, cZ0, cZ1, b8q, cZ2, b8r, b8s, adf, b8t int32
	var b8u, b8v, b8w, aPk, cZ3, b8x, cZ4, b8y, cZ5, aPl, aPm, cZ6, b8z, b8A, aPn, b8B int32
	var cZ7, aPo, b8C, aPp, b8D, b8E, b8F, cZ8, cZ9, c0a, b8G, fy, cW, b8H, b8I, b8J int32
	var c0b, c0c, c0d, c0e, NH, Cm, adg, c0f, bJ, c0g, aPq, aPr, b8K, b8L, adh, adi int32
	var aPs, adj, Cn, rs, b8M, b8N, b8O, adk, aPt, b8P, b8Q, aPu, c0h, b8R, b8S, b8T int32
	var adl, adm, b8U, c0i, c0j, aPv, b8V, c0k, c0l, Co, adn, b8W, b8X, b8Y, aPw, c0m int32
	var c0n, c0o, NI, b8Z, c0p, c0q, ado, aPx, aPy, c0r, aPz, c0s, c0t, c0u, NJ, b80 int32
	var c0v, c0w, c0x, b81, aPA, aPB, c0y, b82, aPC, NK, c0z, b83, aPD, c0A, c0B, NL int32
	var b84, c0C, c0D, c0E, c0F, c0G, c0H, Cp, aPE, aPF, aPG, aPH, Cq, c0I, b85, c0J int32
	var b86, b87, c0K, c0L, adp, rt, NM, aPI, b88, b89, aPJ, c0M, c0N, b9a, b9b, c0O int32
	var adq, aPK, b9c, c0P, b9d, b9e, b9f, c0Q, c0R, b9g, aPL, aPM, b9h, b9i, adr, c0S int32
	var b9j, b9k, aPN, b9l, c0T, aPO, b9m, b9n, b9o, b9p, c0U, c0V, c0W, c0X, fz, cX int32
	var b9q, aK, b9r, b9s, c0Y, c0Z, c00, c01, NN, Cr, ads, c02, bK, c03, aPP, aPQ int32
	var b9t, b9u, adt, aPR, adu, adv, Cs, ru, b9v, b9w, b9x, adw, aPS, b9y, b9z, aPT int32
	var c04, b9A, b9B, b9C, adx, ady, b9D, c05, c06, aPU, b9E, c07, c08, Ct, adz, b9F int32
	var b9G, b9H, aPV, c09, c1a, c1b, NO, b9I, c1c, c1d, adA, aPW, aPX, c1e, aPY, c1f int32
	var c1g, c1h, NP, b9J, c1i, c1j, c1k, b9K, aPZ, aP0, c1l, b9L, aP1, NQ, c1m, b9M int32
	var aP2, c1n, c1o, NR, b9N, c1p, c1q, c1r, c1s, c1t, c1u, Cu, aP3, aP4, aP5, aP6 int32
	var Cv, c1v, b9O, c1w, b9P, b9Q, c1x, c1y, adB, rv, aP7, NS, b9R, b9S, aP8, c1z int32
	var c1A, b9T, b9U, c1B, aP9, adC, b9V, c1C, b9W, b9X, b9Y, c1D, adD, aQa, b9Z, b90 int32
	var c1E, aQb, Cw, b91, c1F, cY, aQc, aQd, c1G, b92, aQe, aQf, c1H, b93, aQg, aQh int32
	var c1I, c1J, a0, b94, aQi, aQj, aQk, c1K, aQl, fA, c1L, fB, aQm, NT, aQn, NU int32
	var adE, b95, b96, b97, b98, b99, NV, aQo, c1M, caa, c1N, c1O, c1P, aQp, NW, rw int32
	var NX, c1Q, c1R, cab, cac, aQq, aQr, aQs, cad, c1S, aQt, aQu, cae, caf, c1T, c1U int32
	var c1V, c1W, aQv, bf, j3, NY, aQw, aQx, c1X, cag, c1Y, c1Z, cah, cai, caj, cak int32
	var cal, c10, cam, can, aQy, aQz, aQA, c11, c12, cao, c13, c14, c15, adF, caq, c16 int32
	var aQB, Cx, car, cas, adG, adH, adI, c17, a1, cat, aQC, aQD, aQE, c18, aQF, fC int32
	var c19, fD, aQG, NZ, aQH, N0, adJ, cau, cav, caw, cax, cay, N1, aQI, c2a, caz int32
	var c2b, c2c, c2d, aQJ, N2, rx, N3, c2e, c2f, caA, caB, aQK, aQL, aQM, caC, c2g int32
	var aQN, aQO, caD, caE, c2h, c2i, c2j, c2k, aQP, bg, j4, N4, aQQ, aQR, c2l, caF int32
	var c2m, c2n, caG, caH, caI, caJ, caK, c2o, caL, caM, aQS, aQT, aQU, c2p, c2q, caN int32
	var c2r, c2s, c2t, adK, caO, c2u, aQV, Cy, caP, caQ, adL, adM, adN, c2v, a2, caR int32
	var aQW, aQX, aQY, c2w, aQZ, fE, c2x, fF, aQ0, N5, aQ1, N6, adO, caS, caT, caU int32
	var caV, caW, N7, aQ2, c2y, caX, c2z, c2A, c2B, aQ3, N8, ry, N9, c2C, c2D, caY int32
	var caZ, aQ4, aQ5, aQ6, ca0, c2E, aQ7, aQ8, ca1, ca2, c2F, c2G, c2H, c2I, aQ9, bh int32
	var j5, Oa, aRa, aRb, c2J, ca3, c2K, c2L, ca4, ca5, ca6, ca7, ca8, c2M, ca9, cba int32
	var aRc, aRd, aRe, c2N, c2O, cbb, c2P, c2Q, c2R, adP, cbc, c2S, aRf, Cz, cbd, cbe int32
	var adQ, adR, adS, E, Ob, c2T, c2U, l, c2V, bi, CA, adT, cbf, aRg, aRh, cbg int32
	var adU, cbh, cbi, cbj, c2W, adV, adW, cbk, cbl, c2X, aRi, cbm, cbn, cbo, cZ, c2Y int32
	var j, c2Z, c20, c21, cbp, cbq, cbr, c22, cbs, B, c23, c24, cbt, cbu, cbv, c25 int32
	var cbw, s, c26, c27, cbx, cby, cbz, c28, cbA, adX, aRj, cbB, cbC, cbD, cbE, cbF int32
	var c29, c3a, aRk, adY, c3b, cbG, cbH, adZ, cbI, Oc, aRl, cbJ, ad0, cbK, ad1, cbL int32
	var aRm, cbM, cbN, cbO, cbP, cbQ, aRn, aRo, cbR, cbS, cbT, Od, aRp, aRq, c3c, ad2 int32
	var aRr, cbU, cbV, aRs, c3d, ad3, cbW, cbX, aRt, cbY, c3e, c3f, c3g, ad4, cbZ, Oe int32
	var aRu, cb0, ad5, cb1, ad6, cb2, aRv, cb3, cb4, cb5, cb6, cb7, cb8, aRw, aRx, cb9 int32
	var cca, ccb, ccc, Of, aRy, aRz, c3h, ad7, aRA, ccd, cce, aRB, c3i, ad8, ccf, ccg int32
	var aRC, cch, c3j, c3k, c3l, cci, c3m, ccj, c3n, aRD, cck, c3o, c3p, c3q, c3r, ccl int32
	var aRE, ad9, ccm, ccn, c3s, c3t, cco, c3u, ccp, c3v, aRF, ccq, c3w, c3x, c3y, c3z int32
	var ccr, aRG, aea, ccs, cct, c3A, c3B, ccu, c3C, ccv, c3D, aRH, ccw, c3E, c3F, c3G int32
	var c3H, ccx, aRI, aeb, ccy, ccz, c3I, c3J, ccA, c3K, aRJ, aRK, aRL, aec, Og, ccB int32
	var c0, aRM, Oh, ccC, c3L, aRN, aRO, c3M, Oi, c3N, CB, c3O, ccD, c3P, ccE, aRP int32
	var aRQ, c3Q, aed, ccF, ccG, ccH, aee, aRR, aef, aeg, ccI, c3R, c3S, aeh, ccJ, ccK int32
	var ccL, c3T, ccM, c3U, c3V, ccN, ccO, aRS, c3W, ccP, c3X, c3Y, ccQ, c3Z, aRT, rz int32
	var aRU, ccR, ccS, ccT, ccU, ccV, Oj, ccW, ccX, ccY, ccZ, cc0, aei, cc1, c30, cc2 int32
	var c31, c32, c33, aRV, aej, c34, cc3, c35, aRW, aRX, c36, Ok, c37, CC, c38, cc4 int32
	var c39, cc5, aRY, aRZ, c4a, aek, cc6, cc7, cc8, ael, aR0, aem, aen, cc9, c4b, c4c int32
	var aeo, cda, cdb, cdc, c4d, cdd, c4e, c4f, cde, cdf, aR1, c4g, cdg, c4h, c4i, cdh int32
	var c4j, cdi, aep, aR2, aR3, aR4, aeq, aR5, aR6, aR7, cdj, cdk, c4k, c4l, c4m, cdl int32
	var c4n, aR8, aR9, c4o, Ol, c4p, CD, cdm, c4q, cdn, aSa, aSb, c4r, aer, cdo, cdp int32
	var cdq, aes, aet, aeu, aSc, cdr, c4s, c4t, aev, cds, cdt, cdu, c4u, cdv, c4v, c4w int32
	var cdw, cdx, aSd, c4x, c4y, cdy, c4z, cdz, c4A, c4B, cdA, c4C, cdB, cdC, cdD, cdE int32
	var aSe, cdF, cdG, cdH, c4D, cdI, c4E, aSf, aSg, c4F, Om, c4G, CE, c4H, cdJ, c4I int32
	var cdK, aSh, aSi, c4J, aew, cdL, cdM, cdN, aex, aSj, aey, aez, cdO, c4K, c4L, aeA int32
	var cdP, cdQ, cdR, c4M, cdS, c4N, c4O, cdT, cdU, aSk, c4P, cdV, c4Q, c4R, cdW, c4S int32
	var cdX, cdY, aeB, cdZ, cd0, cd1, cd2, c4T, cd3, c4U, aSl, aSm, c4V, On, c4W, CF int32
	var cd4, c4X, cd5, aSn, aSo, c4Y, aeC, cd6, cd7, cd8, aeD, aeE, aeF, aSp, cd9, c4Z int32
	var c40, aeG, cea, ceb, cec, c41, ced, c42, c43, cee, cef, aSq, c44, c45, ceg, c46 int32
	var ceh, c47, c48, cei, c49, aSr, cej, aSs, aSt, c5a, c5b, c5c, c5d, c5e, cek, c5f int32
	var c5g, c5h, c5i, c5j, c5k, c5l, c5m, c5n, c5o, c5p, c5q, c5r, c5s, c5t, aeH, c5u int32
	var c5v, j6, aSu, cel, aSv, CG, cem, cen, ceo, aSw, aSx, cep, c5w, aSy, ceq, cer int32
	var ces, cet, ceu, aeI, aeJ, cev, aeK, aeL, cew, aeM, cex, c5x, cey, cez, ceA, ceB int32
	var ceC, c5y, ceD, ceE, c5z, c5A, c5B, c5C, ceF, c5D, c5E, rA, aeN, aeO int32
	var CH, aeP, ceG, c5F, ceH, ceI, c5G, c5H, c5I, c5J, c5K, c5L, c5M, c5N, c5O, c5P int64
	var c5Q, c5R, c5S, c5T, c5U, c5V, c5W, c5X, c5Y, ceJ, c5Z, c50, ceK, c51, c52, ceL int64
	var c53, c54, c55, c56, c57, c58, aSz, aSA, c59, c6a, c6b, aSB, aSC, c6c, c6d, c6e int64
	var aSD, aSE, c6f, c6g, aSF, c6h, aSG, c6i, c6j, c6k, aSH, aSI, c6l, c6m, c6n, aSJ int64
	var aSK, c6o, c6p, c6q, aSL, aSM, c6r, c6s, aSN, c6t, aSO, c6u, c6v, aSP, c6w, c6x int64
	var c6y, aSQ, ceM, ceN, ceO, aSR, aSS, c6z, c6A, c6B, c6C, c6D, c6E, c6F, c6G, c6H int64
	var c6I, c6J, c6K, c6L, c6M, c6N, c6O, c6P, c6Q, c6R, c6S, c6T, c6U, c6V, c6W, c6X int64
	var c6Y, c6Z, c60, c61, c62, c63, c64, c65, c66, c67, c68, c69, c7a, c7b, c7c, c7d int64
	var ceP, Oo, c7e, c7f, ceQ, c7g, c7h, c7i, c7j, c7k, c7l, c7m, c7n, c7o, c7p, c7q int64
	var c7r, c7s, c7t, c7u, c7v, c7w, c7x, c7y, c7z, c7A, c7B, c7C, c7D, c7E, c7F, c7G int64
	var c7H, c7I, ceR, Op, c7J, c7K, ceS, c7L, c7M, c7N, c7O, c7P, c7Q, c7R, c7S, c7T int64
	var c7U, c7V, c7W, c7X, c7Y, c7Z, c70, c71, c72, c73, c74, ceT, c75, ceU, c76, c77 int64
	var c78, c79, c8a, c8b, c8c, c8d, ceV, Oq, c8e, ceW, c8f, c8g, c8h, c8i, c8j, c8k int64
	var c8l, c8m, c8n, c8o, c8p, c8q, c8r, c8s, c8t, c8u, c8v, c8w, c8x, c8y, c8z, c8A int64
	var c8B, c8C, c8D, c8E, c8F, c8G, c8H, c8I, c8J, c8K, ceX, Or, c8L, ceY, c8M, c8N int64
	var c8O, c8P, c8Q, ceZ, ce0, c8R, ce1, aST, c8S, c8T, c8U, c8V, c8W, c8X, c8Y, c8Z int64
	var c80, ce2, c81, c82, c83, c84, c85, c86, c87, c88, c89, c9a, c9b, c9c, c9d, c9e int64
	var c9f, c9g, c9h, c9i, c9j, c9k, c9l, c9m, c9n, c9o, c9p, aSU, c9q, c9r, c9s, c9t int64
	var c9u, c9v, c9w, c9x, c9y, c9z, c9A, c9B, c9C, c9D, c9E, c9F, c9G, c9H, c9I, c9J int64
	var aSV, c9K, c9L, c9M, c9N, c9O, c9P, c9Q, c9R, c9S, c9T, aSW, aSX, aSY, aeQ, c9U int64
	var c9V, c9W, c9X, c9Y, c9Z, c90, c91, c92, c93, c94, c95, c96, c97, c98, c99, daa int64
	var dab, dac, dad, dae, daf, dag, dah, dai, daj, dak, dal, dam, dan, dao, dap, daq int64
	var dar, das, dat, dau, dav, daw, dax, day, daz, daA, daB, daC, daD, daE, daF, daG int64
	var daH, daI, daJ, daK, daL, daM, daN, daO, daP, daQ, daR, daS, daT, daU, daV, daW int64
	var daX, daY, daZ, da0, da1, da2, da3, da4, da5, da6, da7, da8, da9, dba, dbb, dbc int64
	var dbd, dbe, ce3, dbf, dbg, dbh, ce4, aSZ, dbi, dbj int64
	var aS0, dbk, dbl, ce5, dbm, dbn, ce6, ce7, ce8, aeR, ce9, cfa, cfb, aS1, aS2, cfc float32
	var aS3, dbo, cfd, aS4, aS5, dbp, dbq, cfe, dbr, dbs float32
	var dbt, dbu, cff, dbv, dbw, cfg, dbx, dby, cfh, dbz, dbA, cfi, dbB, dbC, cfj, dbD float64
	var dbE, cfk, dbF, dbG, cfl, dbH, dbI, cfm, dbJ, dbK, cfn, cfo, CI, Os, cfp, dbL float64
	var dbM, cfq, cfr, dbN, dbO, cfs, aS6, dbP, dbQ, cft, aS7, aS8, cfu, aS9, cfv, dbR float64
	var dbS, cfw, cfx, dbT, dbU, cfy, aTa, aTb, cfz, dbV, dbW, cfA, cfB, dbX, dbY, cfC float64
	var cfD, cfE, cfF, aTc, cfG, dbZ, db0, cfH, cfI, db1, db2, cfJ, aTd, cfK, db3, db4 float64
	var cfL, cfM, db5, db6, cfN, aTe, cfO, db7, db8, cfP, cfQ, db9, dca, cfR, aTf, aTg float64
	var cfS, dcb, dcc, cfT, cfU, dcd, dce, cfV, aTh, aTi, aTj, cfW, cfX, aTk, aTl, Ot float64
	var aTm, dcf, cfY, Ou, aTn, dcg, dch, dci, dcj, cfZ, dck, dcl, dcm, aTo, aTp, aeS float64
	var dcn, dco, aTq, cf0, cf1, aTr, dcp, cf2, dcq, dcr, dcs, cf3, aTs, dct, dcu, aTt float64
	var cf4, dcv, dcw, cf5, dcx, dcy, dcz, aTu, aTv, aeT, dcA, dcB, aTw, cf6, cf7, aTx float64
	var dcC, cf8, dcD, dcE, dcF, cf9, aTy, dcG, dcH, aTz, cga, dcI, dcJ, cgb, dcK, dcL float64
	var dcM, aTA, aTB, aeU, dcN, dcO, aTC, cgc, cgd, aTD, dcP, cge, dcQ, dcR, dcS, cgf float64
	var aTE, dcT, dcU, aTF, cgg, dcV, dcW, cgh, aTG, dcX, dcY, aTH, cgi, dcZ, dc0, dc1 float64
	var cgj, aTI, dc2, dc3, aTJ, cgk, dc4 float64
	_, _, _, _, _, _ = cgL, cgM, cgX, c1X, c2l, c2J
	fG = 0
	cgl = m.G0
	x = cgl - 1888
	m.G0 = x
	CH = *(*int64)(unsafe.Add(a, uint32(l0)+888))
	aeV = base.I32_wrap_i64(CH)
	aTK = 1
	if 3221225472 <= uint64(CH) {
		goto nv
	}
	n = aeV
nw:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	aeW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aeP = *(*int64)(unsafe.Add(a, uint32(l0)+816))
	if aeP != CH {
		goto eb
	}
	if d == 0 {
		goto nx
	}
	if 1 < uint32(aeW) {
		goto ny
	}
	aTO = 0
nz:
	if aTO|l1 != 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	rA = x
t:
	aeN = 1
	aeO = rA
cD:
	m.G0 = aeO + 1888
	m.StepsLeft = b
	return aeN
nv:
	n = aeV<<(uint(aTK)%32)>>(uint(aTK)%32)&-1073741824 | aeV&1073741823 ^ -2147483648
	goto nw
eb:
	cgo = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if cgo < aeW {
		aeN = fG
		aeO = x
		goto cD
	}
	cgp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0])))
	if cgp != 0 {
		aeN = fG
		aeO = x
		goto cD
	}
	if l1 != 0 {
		goto nA
	}
nB:
	ceG = aeP - CH
	cgq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint64(base.I64_extend_i32_u(int32(1)<<(uint(cgq)%32))) < uint64(ceG) {
		aeN = fG
		aeO = x
		goto cD
	}
	g = l0 + 800
	q = base.I32_wrap_i64(ceG)
	switch aeW {
	case 0:
		goto cE
	case 1:
		goto nC
	default:
	}
	cgN = *(*int32)(unsafe.Add(a, uint32(l0)+864))
	aTT = 1
	aTU = cgN + int32(uint32(q)>>(uint(aTT)%32)) + aTT
	cgO = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	if uint32(cgO) < uint32(aTU) {
		goto nD
	}
nE:
	f = l0 + 992
	ae0 = 0
	bj = base.B2i32(n == ae0) & base.B2i32(l1 != ae0)
	cgU = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	if cgU == ae0 {
		goto nF
	}
	aT7 = l0 + 1036
	cgY = *(*int32)(unsafe.Add(a, uint32(l0)+1036))
	if cgY != 0 {
		afC = aT7
		goto ec
	}
	ae4 = aT7
nG:
	Ow = *(*int32)(unsafe.Add(a, uint32(l0)+1020))
	switch Ow - 2 {
	case 0:
		goto nH
	case 1:
		goto nI
	case 2:
		goto nJ
	case 3:
		goto nK
	case 4:
		goto nL
	case 5, 6, 7:
		goto d
	case 8:
		goto nM
	default:
	}
	switch Ow - 35 {
	case 0:
		goto nN
	case 1, 2, 3, 4:
		goto d
	case 5:
		goto nO
	case 6:
		goto nP
	case 7:
		goto nQ
	default:
	}
	switch Ow - 54 {
	case 0:
		goto nR
	case 1:
		goto nS
	default:
	}
	if Ow != 65 {
		goto d
	}
	cx = l0 + 1040
	chy = *(*int32)(unsafe.Add(a, uint32(l0)+1204))
	if chy == 0 {
		goto ed
	}
	aVh = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1204)) = aVh
	ceL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1112)) = ceL
	*(*int64)(unsafe.Add(a, uint32(l0)+1160)) = ceL
	aVi = *(*int32)(unsafe.Add(a, uint32(l0)+1200))
	c53 = *(*int64)(unsafe.Add(a, uint32(aVi)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1104)) = c53
	c54 = *(*int64)(unsafe.Add(a, uint32(aVi)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1152)) = c54
	CL = l0 + 1104
	*(*int64)(unsafe.Add(a, uint32(cx)+8)) = 8922571613522624512
	*(*int32)(unsafe.Add(a, uint32(cx)+28)) = CL
	aVj = *(*int32)(unsafe.Add(a, uint32(CL)+36))
	*(*int32)(unsafe.Add(a, uint32(cx)+20)) = aVj
	chz = *(*int32)(unsafe.Add(a, uint32(CL)+40))
	*(*int32)(unsafe.Add(a, uint32(cx)+24)) = chz
	c55 = *(*int64)(unsafe.Add(a, uint32(CL)))
	*(*int64)(unsafe.Add(a, uint32(cx)+32)) = c55
	afx = 1
	chA = *(*int32)(unsafe.Add(a, uint32(CL)+32))
	*(*int32)(unsafe.Add(a, uint32(cx))) = afx << (uint(chA) % 32)
	aVk = afx << (uint(aVj) % 32)
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = aVk
	*(*int32)(unsafe.Add(a, uint32(cx)+16)) = aVk - afx
	*(*int64)(unsafe.Add(a, uint32(l0)+1096)) = -1014452854200398387
	aVl = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1088)) = aVl
	*(*int32)(unsafe.Add(a, uint32(l0)+1080)) = aVl
	aVm = *(*int32)(unsafe.Add(a, uint32(l0)+1152))
	*(*int32)(unsafe.Add(a, uint32(l0)+1084)) = aVm
	OP = aVh
nT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if OP == 67108864 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(OP+aVm))) = -1
	OP = OP + 4
	goto nT
nx:
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 0
		rA = x
		goto t
	}
	cgm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+976)))
	aTL = 3
	aTM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+978)))
	aeX = int32(int64(cgm) | int64(aTL<<(uint(aTM)%32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[1]))) = uint8(aeX)
	cgn = int32(uint32(aeX) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[2]))) = uint8(cgn)
	aTN = aTM + 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+978)) = uint8(aTN)
	*(*uint16)(unsafe.Add(a, uint32(l0)+976)) = uint16(aeX)
	*(*int32)(unsafe.Add(a, uint32(l4))) = l0 + 6224
	*(*int32)(unsafe.Add(a, uint32(l3))) = int32(uint32(aTN&255+7) >> (uint(aTL) % 32))
	rA = x
	goto t
ny:
	aTO = l2
	goto nz
nA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[0]))) = 1
	goto nB
cE:
	cgw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+978)))
	*(*int32)(unsafe.Add(a, uint32(x)+816)) = cgw
	m.StepsLeft = b - 1
	rB = Fn1719(m, l0, q<<1+503)
	a = m.M
	b = m.StepsLeft
	cgx = m.ExcPending
	if cgx != 0 {
		goto a
	}
	cgy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+976)))
	*(*uint8)(unsafe.Add(a, uint32(rB))) = uint8(cgy)
	cgz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+977)))
	*(*uint8)(unsafe.Add(a, uint32(rB)+1)) = uint8(cgz)
	aTP = d + n&e
	cgA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	aTQ = Fn1720(m, l0, cgA, q, x+16)
	a = m.M
	b = m.StepsLeft
	cgB = m.ExcPending
	if cgB != 0 {
		goto a
	}
	cgC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cgC == 0 {
		goto nU
	}
	cgF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	cgG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	cgH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5])))
	cgI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	Fn1708(m, cgF, aTP, q, l1, cgG, cgH, aTQ, cgI, x+816, rB)
	a = m.M
	b = m.StepsLeft
nV:
	aTR = *(*int32)(unsafe.Add(a, uint32(x)+816))
	aTS = int32(uint32(aTR) >> 3)
	cgJ = int32(*(*uint8)(unsafe.Add(a, uint32(rB+aTS))))
	cgK = aTR & 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+978)) = uint8(cgK)
	*(*uint16)(unsafe.Add(a, uint32(l0)+976)) = uint16(cgJ)
	c5F = *(*int64)(unsafe.Add(a, uint32(l0)+888))
	m.StepsLeft = b - 1
	cgL = Fn1722(m, c5F)
	a = m.M
	b = m.StepsLeft
	ceH = *(*int64)(unsafe.Add(a, uint32(l0)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+888)) = ceH
	m.StepsLeft = b - 1
	cgM = Fn1722(m, ceH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = aTS
	*(*int32)(unsafe.Add(a, uint32(l4))) = rB
	rA = x
	goto t
nC:
	cgr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4])))
	if cgr != 0 {
		goto cE
	}
	m.StepsLeft = b - 1
	cgs = Fn1742(m, g, 524288)
	a = m.M
	b = m.StepsLeft
	cgt = m.ExcPending
	if cgt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[4]))) = cgs
	m.StepsLeft = b - 1
	cgu = Fn1742(m, g, 131072)
	a = m.M
	b = m.StepsLeft
	cgv = m.ExcPending
	if cgv == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[5]))) = cgu
		goto cE
	}
a:
	m.StepsLeft = b
	return 0
nU:
	cgD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6])))
	cgE = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	Fn1701(m, cgD, aTP, q, l1, aTQ, cgE, x+816, rB)
	a = m.M
	b = m.StepsLeft
	goto nV
nD:
	aeY = int32(uint32(q)>>2) + aTU + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+856)) = aeY
	if aeY != 0 {
		goto nW
	}
	aeZ = 0
nX:
	aTV = *(*int32)(unsafe.Add(a, uint32(l0)+860))
	if aTV != 0 {
		goto nY
	}
nZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+860)) = aeZ
	goto nE
nW:
	m.StepsLeft = b - 1
	cgP = Fn1742(m, g, aeY<<4)
	a = m.M
	b = m.StepsLeft
	cgQ = m.ExcPending
	if cgQ != 0 {
		goto a
	}
	aeZ = cgP
	goto nX
nY:
	cgR = *(*int32)(unsafe.Add(a, uint32(l0)+864))
	aTW = cgR << 4
	if aTW != 0 {
		goto n0
	}
n1:
	cgS = *(*int32)(unsafe.Add(a, uint32(l0)+860))
	m.StepsLeft = b - 1
	Fn1743(m, g, cgS)
	a = m.M
	b = m.StepsLeft
	cgT = m.ExcPending
	if cgT != 0 {
		goto a
	}
	goto nZ
n0:
	base.MemoryCopy(m, aeZ, aTV, aTW)
	goto n1
ec:
	OR = *(*int32)(unsafe.Add(a, uint32(l0)+1020))
	switch OR - 2 {
	case 0:
		goto n2
	case 1:
		goto n3
	case 2:
		goto n4
	case 3:
		goto n5
	case 4:
		goto n6
	case 5, 6, 7:
		goto b
	case 8:
		goto n7
	default:
	}
	switch OR - 35 {
	case 0:
		goto n8
	case 1, 2, 3, 4:
		goto b
	case 5:
		goto n9
	case 6:
		goto oa
	case 7:
		goto ob
	default:
	}
	switch OR - 54 {
	case 0:
		goto oc
	case 1:
		goto od
	default:
	}
	if OR != 65 {
		goto b
	}
	if base.B2i32(uint32(n) < 3)|base.B2i32(uint32(q) < 7) == 0 {
		goto oe
	}
of:
	aXV = l0 + 1080
	aXW = n & e
	aXX = e - aXW
	if uint32(aXX) < uint32(q) {
		goto og
	}
	aXY = q
oh:
	if 32 <= uint32(aXY) {
		goto oi
	}
oj:
	*(*int32)(unsafe.Add(a, uint32(l0)+1088)) = n
b:
	v = l0 + 864
	cja = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cja < 10 {
		goto ee
	}
	aSP = *(*int64)(unsafe.Add(a, uint32(l0)+880))
	agX = base.I32_wrap_i64(aSP)
	aX0 = 1
	if 3221225472 <= uint64(aSP) {
		goto ok
	}
	aX1 = agX
ol:
	c6w = *(*int64)(unsafe.Add(a, uint32(l0)+816))
	agY = base.I32_wrap_i64(c6w - aSP)
	aX2 = 0
	CN = aX2
	agZ = aX2
om:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(CN) < uint32(agY) {
		goto on
	}
	if base.F64_gt(base.F64_convert_i32_u(agZ), base.F64_mul(base.F64_convert_i32_u(agY), float64(0.75))) != 0 {
		goto ee
	}
	CP = 3
oo:
	az = CP << 9
	ag1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag1 == 0 {
		goto cF
	}
	cjb = *(*int32)(unsafe.Add(a, uint32(l0)+872))
	if cjb != 0 {
		goto cF
	}
	cjc = *(*int32)(unsafe.Add(a, uint32(l0)+860))
	CQ = cjc + ag1<<4
	ag2 = CQ - 12
	aYf = *(*int32)(unsafe.Add(a, uint32(l0)+896))
	ag3 = int32(*(*uint16)(unsafe.Add(a, uint32(CQ-2))))
	ag4 = ag3 & 1023
	aYg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aYh = aYg + 16
	if uint32(aYh) <= uint32(ag4) {
		goto op
	}
	ag6 = ag4
oq:
	Pq = *(*int32)(unsafe.Add(a, uint32(ag2)))
	c6x = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	c6y = *(*int64)(unsafe.Add(a, uint32(l0)+888))
	ag7 = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	ag8 = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	aYk = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aSQ = base.I64_extend_i32_s(aYf)
	if base.B2i32(16 <= uint32(ag6))&base.B2i32(aSQ != base.I64_extend_i32_u(ag6-15)) != 0 {
		goto cF
	}
	aYl = Pq & 33554431
	ceM = base.I64_extend_i32_u(aYl)
	ceN = c6y - ceM
	ceO = int64(1)<<(uint(c6x)%64) - 16
	if uint64(ceN) < uint64(ceO) {
		goto or
	}
	aSR = ceO
os:
	if uint64(aSQ) <= uint64(aSR) {
		goto ot
	}
	aSS = aSQ - aSR
	if base.B2i32(uint64(base.I64_extend_i32_u(aYk)) <= uint64(aSS-1))|base.B2i32(uint64(aSS) <= uint64(ceM)) != 0 {
		Px = Pq
		Py = n
		Pz = q
		goto bF
	}
	aYo = l0 + 212
	aYp = aYk - base.I32_wrap_i64(aSS) + aYl
	aha = l0 + 208
	aYq = -1
ou:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aYr = aYq + 1
	aYs = aha + 4
	aYt = *(*int32)(unsafe.Add(a, uint32(aha+8)))
	if uint32(aYt) <= uint32(aYp) {
		aha = aYs
		aYq = aYr
		goto ou
	}
	aYu = *(*int32)(unsafe.Add(a, uint32(aYs)))
	ahb = aYp - aYu
	aYv = Pq
	aYw = n
	aYx = q
	aYy = aYt - aYu
	ahc = aYr
ov:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aYz = ahc << 2
	cjg = *(*int32)(unsafe.Add(a, uint32(l0+148+aYz)))
	ahd = cjg + ahb
	Pt = aYv
	Pu = aYw
	Pv = aYx
	aYA = aYy - ahb
ow:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Pv == 0 {
		goto ox
	}
	cjh = int32(*(*uint8)(unsafe.Add(a, uint32(ag8+Pu&ag7))))
	cji = int32(*(*uint8)(unsafe.Add(a, uint32(ahd))))
	if cjh != cji {
		Px = Pt
		Py = Pu
		Pz = Pv
		goto bF
	}
	CS = 1
	Pw = Pt + CS
	*(*int32)(unsafe.Add(a, uint32(ag2))) = Pw
	ahe = Pu + CS
	ahf = Pv - CS
	aYB = aYA - CS
	if aYB != 0 {
		ahd = ahd + CS
		Pt = Pw
		Pu = ahe
		Pv = ahf
		aYA = aYB
		goto ow
	}
	ahg = ahc + 1
	cjj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ahg == cjj {
		Px = Pw
		Py = ahe
		Pz = ahf
		goto bF
	}
	cjk = *(*int32)(unsafe.Add(a, uint32(aYz+aYo+8)))
	cjl = *(*int32)(unsafe.Add(a, uint32(aYo+ahg<<2)))
	ahb = 0
	aYv = Pw
	aYw = ahe
	aYx = ahf
	aYy = cjk - cjl
	ahc = ahg
	goto ov
bG:
	aT8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aT8 < 25 {
		goto ef
	}
	switch fH - 3 {
	case 0:
		goto oy
	case 1, 2:
		goto ef
	case 3:
		goto oz
	default:
	}
	if fH == 54 {
		goto oA
	}
ef:
	*(*int64)(unsafe.Add(a, uint32(l0)+1012)) = 0
	c5G = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1028)) = c5G
	c5H = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1020)) = c5H
	a4 = l0 + 1020
	switch fH - 2 {
	case 0:
		goto oB
	case 1:
		goto oC
	case 2:
		goto oD
	case 3:
		goto oE
	case 4:
		goto oF
	case 5, 6, 7:
		aC = a4
		goto e
	case 8:
		goto oG
	default:
	}
	switch fH - 35 {
	case 0:
		aUb = a4
		goto eg
	case 1, 2, 3, 4:
		aC = a4
		goto e
	case 5:
		goto oH
	case 6:
		goto oI
	case 7:
		goto oJ
	default:
	}
	if fH != 54 {
		aC = a4
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x)+816)) = 4194304
	aC = a4
e:
	CK = 0
oK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if CK != 16 {
		goto oL
	}
	Ov = *(*int32)(unsafe.Add(a, uint32(aC)))
	switch Ov - 2 {
	case 0:
		goto oM
	case 1:
		goto oN
	case 2:
		goto oO
	case 3:
		goto oP
	case 4:
		goto oQ
	case 5, 6, 7:
		goto f
	case 8:
		goto oR
	default:
	}
	switch Ov - 35 {
	case 0:
		goto oS
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto oT
	case 6:
		goto oU
	case 7:
		goto oV
	default:
	}
	switch Ov - 54 {
	case 0:
		goto oW
	case 1:
		goto oX
	default:
	}
	if Ov != 65 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1200)) = f
	aUw = 48
	base.MemoryCopy(m, l0+1104, f, aUw)
	base.MemoryCopy(m, l0+1152, f, aUw)
	*(*int32)(unsafe.Add(a, uint32(l0)+1204)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1208)) = l0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+1008)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1036)) = 0
	ae4 = l0 + 1036
	goto nG
bH:
	*(*int32)(unsafe.Add(a, uint32(c1))) = CJ
	fH = CJ
	goto bG
nF:
	ceI = 0
	*(*int64)(unsafe.Add(a, uint32(x)+824)) = ceI
	*(*int64)(unsafe.Add(a, uint32(x)+816)) = ceI
	c1 = l0 + 32
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 10 <= a3 {
		goto oY
	}
	if a3 == 4 {
		goto oZ
	}
	if a3 <= 4 {
		CJ = a3
		goto bH
	}
	aTY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aTY <= 16 {
		goto o0
	}
	aT1 = a3 - 1
	if uint32(aTY) < 19 {
		goto eh
	}
	cgW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cgW) < 1048576 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aT1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 64424509446
	if uint32(a3) < 9 {
		goto o1
	}
	aT2 = 16
o2:
	if uint32(a3) < 7 {
		goto o3
	}
	aT3 = aT2
o4:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aT3
	fH = 6
	goto bG
oY:
	aTX = 10
	*(*int32)(unsafe.Add(a, uint32(c1))) = aTX
	fH = aTX
	goto bG
oZ:
	cgV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cgV) < 1048576 {
		CJ = a3
		goto bH
	}
	CJ = 54
	goto bH
o0:
	if uint32(a3) < 9 {
		goto o5
	}
	aTZ = 42
o6:
	if uint32(a3) < 7 {
		goto o7
	}
	aT0 = aTZ
o8:
	CJ = aT0
	goto bH
o5:
	aTZ = 41
	goto o6
o7:
	aT0 = 40
	goto o8
eh:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aT1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 5
	cgX = base.B2i32(uint32(a3) < 7)
	if uint32(a3) < 7 {
		goto o9
	}
	aT4 = 15
pa:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aT4
	if uint32(a3) < 9 {
		goto pb
	}
	aT5 = 16
pc:
	if uint32(a3) < 7 {
		goto pd
	}
	aT6 = aT5
pe:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aT6
	fH = 5
	goto bG
o1:
	aT2 = 10
	goto o2
o3:
	aT3 = 4
	goto o4
o9:
	aT4 = 14
	goto pa
pb:
	aT5 = 10
	goto pc
pd:
	aT6 = 4
	goto pe
oG:
	*(*int32)(unsafe.Add(a, uint32(x)+816)) = 524288
	ae1 = int32(1) << (uint(aT8) % 32)
	if uint32(ae1) < uint32(q) {
		goto pf
	}
	aUd = q
pg:
	if bj != 0 {
		goto ph
	}
	aUe = ae1
pi:
	*(*int32)(unsafe.Add(a, uint32(x)+820)) = aUe << 3
	aC = a4
	goto e
oz:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 65
	*(*int64)(unsafe.Add(a, uint32(l0)+1012)) = 0
	c5M = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1020)) = c5M
	c5N = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1028)) = c5N
	*(*int64)(unsafe.Add(a, uint32(x)+824)) = 67108864
	aUc = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(x)+816)) = int32(2) << (uint(aUc) % 32)
	cg1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(x)+820)) = int32(4) << (uint(aUc) % 32) << (uint(cg1) % 32)
	aC = l0 + 1020
	goto e
oA:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 55
	*(*int64)(unsafe.Add(a, uint32(l0)+1012)) = 0
	c5K = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1020)) = c5K
	c5L = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1028)) = c5L
	*(*int64)(unsafe.Add(a, uint32(x)+824)) = 67108864
	*(*int64)(unsafe.Add(a, uint32(x)+816)) = 4194304
	aC = l0 + 1020
	goto e
eg:
	*(*int64)(unsafe.Add(a, uint32(x)+824)) = 67108864
	*(*int64)(unsafe.Add(a, uint32(x)+816)) = 262144
	aC = aUb
	goto e
oy:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 35
	*(*int64)(unsafe.Add(a, uint32(l0)+1012)) = 0
	c5I = *(*int64)(unsafe.Add(a, uint32(c1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+1020)) = c5I
	c5J = *(*int64)(unsafe.Add(a, uint32(c1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1028)) = c5J
	aUb = l0 + 1020
	goto eg
oJ:
	*(*int64)(unsafe.Add(a, uint32(x)+816)) = 4503599627632640
	aC = a4
	goto e
oI:
	*(*int64)(unsafe.Add(a, uint32(x)+816)) = 1125899907104768
	aC = a4
	goto e
oH:
	*(*int64)(unsafe.Add(a, uint32(x)+816)) = 1125899907104768
	aC = a4
	goto e
oF:
	aUa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(x)+816)) = int32(2) << (uint(aUa) % 32)
	cg0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(x)+820)) = int32(4) << (uint(aUa) % 32) << (uint(cg0) % 32)
	aC = a4
	goto e
oE:
	aT9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(x)+816)) = int32(2) << (uint(aT9) % 32)
	cgZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(x)+820)) = int32(4) << (uint(aT9) % 32) << (uint(cgZ) % 32)
	aC = a4
	goto e
oD:
	*(*int32)(unsafe.Add(a, uint32(x)+816)) = 524288
	aC = a4
	goto e
oC:
	*(*int32)(unsafe.Add(a, uint32(x)+816)) = 262144
	aC = a4
	goto e
oB:
	*(*int32)(unsafe.Add(a, uint32(x)+816)) = 262144
	aC = a4
	goto e
pf:
	aUd = ae1
	goto pg
ph:
	aUe = aUd
	goto pi
oL:
	aUf = *(*int32)(unsafe.Add(a, uint32(x+816+CK)))
	if aUf != 0 {
		goto pj
	}
pk:
	CK = CK + 4
	goto oK
pj:
	m.StepsLeft = b - 1
	cg2 = Fn1742(m, g, aUf)
	a = m.M
	b = m.StepsLeft
	cg3 = m.ExcPending
	if cg3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+CK+992))) = cg2
	goto pk
oR:
	chb = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = chb
	chc = *(*int32)(unsafe.Add(a, uint32(l0)+996))
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = chc
	aUx = -1
	chd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aUy = aUx << (uint(chd) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+1048)) = int32(int64(aUy) + int64(int32(1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = int32(int64(aUy) ^ int64(aUx))
	goto f
oX:
	*(*int32)(unsafe.Add(a, uint32(l0)+1168)) = f
	aUv = 48
	base.MemoryCopy(m, l0+1072, f, aUv)
	base.MemoryCopy(m, l0+1120, f, aUv)
	*(*int32)(unsafe.Add(a, uint32(l0)+1172)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1176)) = l0
	goto f
oS:
	*(*int32)(unsafe.Add(a, uint32(l0)+1168)) = f
	aUu = 48
	base.MemoryCopy(m, l0+1072, f, aUu)
	base.MemoryCopy(m, l0+1120, f, aUu)
	*(*int32)(unsafe.Add(a, uint32(l0)+1172)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1176)) = l0
	goto f
oW:
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = f
	cha = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = cha
	goto f
oV:
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = f
	c5S = *(*int64)(unsafe.Add(a, uint32(l0)+992))
	*(*int64)(unsafe.Add(a, uint32(l0)+2068)) = c5S
	aUr = 7
	aUs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aUs < aUr {
		goto pl
	}
	aUt = aUr
pm:
	*(*int32)(unsafe.Add(a, uint32(l0)+2064)) = aUt << (uint(aUs-4) % 32)
	goto f
oU:
	*(*int32)(unsafe.Add(a, uint32(l0)+1056)) = f
	c5R = *(*int64)(unsafe.Add(a, uint32(l0)+992))
	*(*int64)(unsafe.Add(a, uint32(l0)+1048)) = c5R
	aUo = 7
	aUp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aUp < aUo {
		goto pn
	}
	aUq = aUo
po:
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = aUq << (uint(aUp-4) % 32)
	goto f
oT:
	*(*int32)(unsafe.Add(a, uint32(l0)+1056)) = f
	c5Q = *(*int64)(unsafe.Add(a, uint32(l0)+992))
	*(*int64)(unsafe.Add(a, uint32(l0)+1048)) = c5Q
	aUl = 7
	aUm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aUm < aUl {
		goto pp
	}
	aUn = aUl
pq:
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = aUn << (uint(aUm-4) % 32)
	goto f
oQ:
	fI = l0 + 1040
	*(*int64)(unsafe.Add(a, uint32(fI)+8)) = 8922571613522624512
	*(*int32)(unsafe.Add(a, uint32(fI)+28)) = f
	aUj = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(fI)+20)) = aUj
	cg8 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(fI)+24)) = cg8
	c5P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(fI)+32)) = c5P
	ae3 = 1
	cg9 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(fI))) = ae3 << (uint(cg9) % 32)
	aUk = ae3 << (uint(aUj) % 32)
	*(*int32)(unsafe.Add(a, uint32(fI)+4)) = aUk
	*(*int32)(unsafe.Add(a, uint32(fI)+16)) = aUk - ae3
	goto f
oP:
	*(*int32)(unsafe.Add(a, uint32(l0)+1064)) = f
	c5O = *(*int64)(unsafe.Add(a, uint32(l0)+992))
	*(*int64)(unsafe.Add(a, uint32(l0)+1068)) = c5O
	aUg = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	*(*int32)(unsafe.Add(a, uint32(l0)+1056)) = aUg
	cg7 = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	*(*int32)(unsafe.Add(a, uint32(l0)+1060)) = cg7
	aUh = *(*int32)(unsafe.Add(a, uint32(l0)+1024))
	*(*int32)(unsafe.Add(a, uint32(l0)+1048)) = 32 - aUh
	ae2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = ae2 << (uint(aUh) % 32)
	aUi = ae2 << (uint(aUg) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = aUi
	*(*int32)(unsafe.Add(a, uint32(l0)+1052)) = aUi - ae2
	goto f
oO:
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = f
	cg6 = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = cg6
	goto f
oN:
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = f
	cg5 = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = cg5
	goto f
oM:
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = f
	cg4 = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = cg4
	goto f
pp:
	aUn = 8
	goto pq
pn:
	aUq = 8
	goto po
pl:
	aUt = 8
	goto pm
d:
	*(*int32)(unsafe.Add(a, uint32(ae4))) = 1
	afC = ae4
	goto ec
nM:
	chw = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	chx = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	OO = 0
pr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if OO == 524288 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(chw+OO))) = chx
	OO = OO + 4
	goto pr
nS:
	chs = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
	if chs != 0 {
		goto ps
	}
pt:
	aVe = 0
	aVf = *(*int32)(unsafe.Add(a, uint32(l0+1040)+4))
	if base.B2i32(bj == aVe)|base.B2i32(32768 < uint32(q)) == aVe {
		goto pu
	}
	base.MemoryFill(m, aVf, int32(0), int32(4194304))
pv:
	aVg = l0 + 1048
	if 32 <= uint32(q) {
		goto pw
	}
px:
	goto d
nN:
	cho = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
	if cho != 0 {
		goto py
	}
pz:
	afr = *(*int32)(unsafe.Add(a, uint32(l0+1040)+4))
	aU6 = 0
	if base.B2i32(bj == aU6)|base.B2i32(2048 < uint32(q)) == aU6 {
		goto pA
	}
	base.MemoryFill(m, afr, int32(0), int32(262144))
pB:
	aVb = l0 + 1048
	if 32 <= uint32(q) {
		goto pC
	}
pD:
	goto d
nR:
	aU2 = 0
	aU3 = *(*int32)(unsafe.Add(a, uint32(l0+1040)+4))
	if base.B2i32(bj == aU2)|base.B2i32(32768 < uint32(q)) == aU2 {
		goto pE
	}
	base.MemoryFill(m, aU3, int32(0), int32(4194304))
pF:
	goto d
nQ:
	OB = *(*int32)(unsafe.Add(a, uint32(l0)+2068))
	aUY = OB + 131072
	aUZ = 0
	if base.B2i32(bj == aUZ)|base.B2i32(512 < uint32(q)) == aUZ {
		goto pG
	}
	base.MemoryFill(m, OB, int32(204), int32(131072))
	base.MemoryFill(m, aUY, int32(0), int32(65536))
pH:
	aU1 = 0
	base.MemoryFill(m, OB+196608, aU1, int32(65536))
	base.MemoryFill(m, l0+1040, aU1, int32(1024))
	goto d
nP:
	OA = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	aUU = OA + 131072
	aUV = 0
	if base.B2i32(bj == aUV)|base.B2i32(512 < uint32(q)) == aUV {
		goto pI
	}
	base.MemoryFill(m, OA, int32(204), int32(131072))
	base.MemoryFill(m, aUU, int32(0), int32(65536))
pJ:
	aUX = 0
	base.MemoryFill(m, OA+196608, aUX, int32(65536))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1040)) = uint16(aUX)
	goto d
nO:
	Oz = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	aUQ = Oz + 131072
	aUR = 0
	if base.B2i32(bj == aUR)|base.B2i32(512 < uint32(q)) == aUR {
		goto pK
	}
	base.MemoryFill(m, Oz, int32(204), int32(131072))
	base.MemoryFill(m, aUQ, int32(0), int32(65536))
pL:
	aUT = 0
	base.MemoryFill(m, Oz+196608, aUT, int32(65536))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1040)) = uint16(aUT)
	goto d
nL:
	afd = l0 + 1040
	aUM = 0
	aUN = *(*int32)(unsafe.Add(a, uint32(afd)+32))
	aUO = *(*int32)(unsafe.Add(a, uint32(afd)))
	if base.B2i32(bj == aUM)|base.B2i32(uint32(int32(uint32(aUO)>>6)) < uint32(q)) == aUM {
		goto pM
	}
	aUP = aUO << 1
	if aUP == 0 {
		goto ei
	}
	base.MemoryFill(m, aUN, int32(0), aUP)
ei:
	goto d
nK:
	aUJ = *(*int32)(unsafe.Add(a, uint32(l0)+1068))
	aUK = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if bj&base.B2i32(uint32(q) <= uint32(int32(uint32(aUK)>>6))) != 0 {
		goto pN
	}
	aUL = aUK << 1
	if aUL == 0 {
		goto d
	}
	base.MemoryFill(m, aUJ, int32(0), aUL)
	goto d
nJ:
	aUH = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	aUI = 0
	if base.B2i32(bj == aUI)|base.B2i32(4096 < uint32(q)) == aUI {
		goto pO
	}
	base.MemoryFill(m, aUH, int32(0), int32(524288))
	goto d
nI:
	ae7 = *(*int32)(unsafe.Add(a, uint32(l0+1040)+4))
	aUC = 0
	if base.B2i32(bj == aUC)|base.B2i32(2048 < uint32(q)) == aUC {
		goto pP
	}
	base.MemoryFill(m, ae7, int32(0), int32(262144))
pQ:
	goto d
nH:
	aUz = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	aUA = 0
	if base.B2i32(bj == aUA)|base.B2i32(2048 < uint32(q)) != aUA {
		base.MemoryFill(m, aUz, int32(0), int32(262144))
		goto d
	}
	ae5 = d
	ae6 = q
pR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae6 == 0 {
		goto d
	}
	c5T = *(*int64)(unsafe.Add(a, uint32(ae5)))
	*(*int32)(unsafe.Add(a, uint32(aUz+base.I32_wrap_i64(int64(uint64(c5T*8922571613522624512)>>48))<<2))) = 0
	aUB = 1
	ae5 = ae5 + aUB
	ae6 = ae6 - aUB
	goto pR
pP:
	ae8 = q
	ae9 = d
pS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae8 == 0 {
		goto pQ
	}
	c5U = *(*int64)(unsafe.Add(a, uint32(ae9)))
	aUD = base.I32_wrap_i64(int64(uint64(c5U*8922571613522624512) >> 48))
	aUE = 2
	aUF = 0
	*(*int32)(unsafe.Add(a, uint32(ae7+aUD<<(uint(aUE)%32)))) = aUF
	*(*int32)(unsafe.Add(a, uint32(ae7+(aUD+8)&65535<<(uint(aUE)%32)))) = aUF
	aUG = 1
	ae8 = ae8 - aUG
	ae9 = ae9 + aUG
	goto pS
pO:
	Ox = fG
pT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == Ox {
		goto d
	}
	c5V = *(*int64)(unsafe.Add(a, uint32(Ox+d)))
	Oy = 0
pU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Oy == 32 {
		Ox = Ox + 1
		goto pT
	}
	*(*int32)(unsafe.Add(a, uint32(aUH+(base.I32_wrap_i64(int64(uint64(c5V*8922571613522624512)>>47))+Oy)&131071<<2))) = 0
	Oy = Oy + 8
	goto pU
pN:
	afa = d
	afb = q
pV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if afb == 0 {
		goto d
	}
	che = *(*int32)(unsafe.Add(a, uint32(afa)))
	chf = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	afc = 1
	chg = 0
	*(*uint16)(unsafe.Add(a, uint32(aUJ+int32(uint32(che*506832829)>>(uint(chf)%32))<<(uint(afc)%32)))) = uint16(chg)
	afa = afa + afc
	afb = afb - afc
	goto pV
pM:
	afe = q
	aff = d
pW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if afe == 0 {
		goto ei
	}
	c5W = *(*int64)(unsafe.Add(a, uint32(aff)))
	c5X = *(*int64)(unsafe.Add(a, uint32(afd)+8))
	afg = 1
	chh = 0
	*(*uint16)(unsafe.Add(a, uint32(aUN+base.I32_wrap_i64(int64(uint64(c5W*c5X)>>49))<<(uint(afg)%32)))) = uint16(chh)
	afe = afe - afg
	aff = aff + afg
	goto pW
pK:
	afh = d
	afi = q
pX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if afi == 0 {
		goto pL
	}
	chi = *(*int32)(unsafe.Add(a, uint32(afh)))
	aUS = int32(uint32(chi*506832829) >> 17)
	*(*int32)(unsafe.Add(a, uint32(Oz+aUS<<2))) = -858993460
	afj = 1
	chj = 52428
	*(*uint16)(unsafe.Add(a, uint32(aUQ+aUS<<(uint(afj)%32)))) = uint16(chj)
	afh = afh + afj
	afi = afi - afj
	goto pX
pI:
	afk = d
	afl = q
pY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if afl == 0 {
		goto pJ
	}
	chk = *(*int32)(unsafe.Add(a, uint32(afk)))
	aUW = int32(uint32(chk*506832829) >> 17)
	*(*int32)(unsafe.Add(a, uint32(OA+aUW<<2))) = -858993460
	afm = 1
	chl = 52428
	*(*uint16)(unsafe.Add(a, uint32(aUU+aUW<<(uint(afm)%32)))) = uint16(chl)
	afk = afk + afm
	afl = afl - afm
	goto pY
pG:
	afn = d
	afo = q
pZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if afo == 0 {
		goto pH
	}
	chm = *(*int32)(unsafe.Add(a, uint32(afn)))
	aU0 = int32(uint32(chm*506832829) >> 17)
	*(*int32)(unsafe.Add(a, uint32(OB+aU0<<2))) = -858993460
	afp = 1
	chn = 52428
	*(*uint16)(unsafe.Add(a, uint32(aUY+aU0<<(uint(afp)%32)))) = uint16(chn)
	afn = afn + afp
	afo = afo - afp
	goto pZ
pE:
	OC = 0
p0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if OC == q {
		goto pF
	}
	c5Y = *(*int64)(unsafe.Add(a, uint32(OC+d)))
	OD = 0
p1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if OD == 32 {
		OC = OC + 1
		goto p0
	}
	*(*int32)(unsafe.Add(a, uint32(aU3+(OD+base.I32_wrap_i64(int64(uint64(c5Y*-2064201331557805312)>>44)))&1048575<<2))) = 0
	OD = OD + 8
	goto p1
py:
	OE = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1172)) = OE
	ceJ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1080)) = ceJ
	*(*int64)(unsafe.Add(a, uint32(l0)+1128)) = ceJ
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = l0 + 1072
	afq = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	aU4 = *(*int32)(unsafe.Add(a, uint32(afq)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1072)) = aU4
	chp = *(*int32)(unsafe.Add(a, uint32(afq)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+1076)) = chp
	c5Z = *(*int64)(unsafe.Add(a, uint32(afq)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = c5Z
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = aU4
	OF = l0 + 1048
	*(*int64)(unsafe.Add(a, uint32(OF)+16)) = 1640495679631592909
	*(*int32)(unsafe.Add(a, uint32(OF)+8)) = OE
	*(*int32)(unsafe.Add(a, uint32(OF))) = OE
	aU5 = *(*int32)(unsafe.Add(a, uint32(l0+1120)))
	*(*int32)(unsafe.Add(a, uint32(OF)+4)) = aU5
	OG = OE
p2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if OG == 67108864 {
		goto pz
	}
	*(*int32)(unsafe.Add(a, uint32(aU5+OG))) = -1
	OG = OG + 4
	goto p2
pA:
	afs = q
	aft = d
p3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if afs == 0 {
		goto pB
	}
	c50 = *(*int64)(unsafe.Add(a, uint32(aft)))
	aU7 = base.I32_wrap_i64(int64(uint64(c50*8922571613522624512) >> 48))
	aU8 = 2
	aU9 = 0
	*(*int32)(unsafe.Add(a, uint32(afr+aU7<<(uint(aU8)%32)))) = aU9
	*(*int32)(unsafe.Add(a, uint32(afr+(aU7+8)&65535<<(uint(aU8)%32)))) = aU9
	aVa = 1
	afs = afs - aVa
	aft = aft + aVa
	goto p3
pC:
	chq = *(*int32)(unsafe.Add(a, uint32(aVb)+16))
	OH = 0
	afu = 0
p4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(OH) <= 31) {
		*(*int32)(unsafe.Add(a, uint32(aVb))) = afu
		goto pD
	}
	chr = int32(*(*uint8)(unsafe.Add(a, uint32(OH+d))))
	OH = OH + 4
	afu = chr + afu*chq + 1
	goto p4
ps:
	OI = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1172)) = OI
	ceK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1080)) = ceK
	*(*int64)(unsafe.Add(a, uint32(l0)+1128)) = ceK
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = l0 + 1072
	afv = *(*int32)(unsafe.Add(a, uint32(l0)+1168))
	aVc = *(*int32)(unsafe.Add(a, uint32(afv)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1072)) = aVc
	cht = *(*int32)(unsafe.Add(a, uint32(afv)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+1076)) = cht
	c51 = *(*int64)(unsafe.Add(a, uint32(afv)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = c51
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = aVc
	OJ = l0 + 1048
	*(*int64)(unsafe.Add(a, uint32(OJ)+16)) = 1640495679631592909
	*(*int32)(unsafe.Add(a, uint32(OJ)+8)) = OI
	*(*int32)(unsafe.Add(a, uint32(OJ))) = OI
	aVd = *(*int32)(unsafe.Add(a, uint32(l0+1120)))
	*(*int32)(unsafe.Add(a, uint32(OJ)+4)) = aVd
	OK = OI
p5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if OK == 67108864 {
		goto pt
	}
	*(*int32)(unsafe.Add(a, uint32(aVd+OK))) = -1
	OK = OK + 4
	goto p5
pu:
	OL = 0
p6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if OL == q {
		goto pv
	}
	c52 = *(*int64)(unsafe.Add(a, uint32(OL+d)))
	OM = 0
p7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if OM == 32 {
		OL = OL + 1
		goto p6
	}
	*(*int32)(unsafe.Add(a, uint32(aVf+(OM+base.I32_wrap_i64(int64(uint64(c52*-2064201331557805312)>>44)))&1048575<<2))) = 0
	OM = OM + 8
	goto p7
pw:
	chu = *(*int32)(unsafe.Add(a, uint32(aVg)+16))
	ON = 0
	afw = 0
p8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(ON) <= 31) {
		*(*int32)(unsafe.Add(a, uint32(aVg))) = afw
		goto px
	}
	chv = int32(*(*uint8)(unsafe.Add(a, uint32(ON+d))))
	ON = ON + 4
	afw = chv + afw*chu + 1
	goto p8
ed:
	aVn = 0
	aVo = *(*int32)(unsafe.Add(a, uint32(cx)+32))
	aVp = *(*int32)(unsafe.Add(a, uint32(cx)))
	if base.B2i32(bj == aVn)|base.B2i32(uint32(int32(uint32(aVp)>>6)) < uint32(q)) == aVn {
		goto p9
	}
	aVq = aVp << 1
	if aVq == 0 {
		goto ej
	}
	base.MemoryFill(m, aVo, int32(0), aVq)
ej:
	aVr = l0 + 1080
	if 32 <= uint32(q) {
		goto qa
	}
qb:
	goto d
p9:
	afy = q
	afz = d
qc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if afy == 0 {
		goto ej
	}
	c56 = *(*int64)(unsafe.Add(a, uint32(afz)))
	c57 = *(*int64)(unsafe.Add(a, uint32(cx)+8))
	afA = 1
	chB = 0
	*(*uint16)(unsafe.Add(a, uint32(aVo+base.I32_wrap_i64(int64(uint64(c56*c57)>>49))<<(uint(afA)%32)))) = uint16(chB)
	afy = afy - afA
	afz = afz + afA
	goto qc
qa:
	chC = *(*int32)(unsafe.Add(a, uint32(aVr)+16))
	OQ = 0
	afB = 0
qd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if OQ == 32 {
		*(*int32)(unsafe.Add(a, uint32(aVr))) = afB
		goto qb
	}
	chD = int32(*(*uint8)(unsafe.Add(a, uint32(OQ+d))))
	aVs = 1
	OQ = OQ + aVs
	afB = chD + afB*chC + aVs
	goto qd
n7:
	if base.B2i32(uint32(n) < 128)|base.B2i32(uint32(q) < 3) != 0 {
		goto b
	}
	aXn = n - 127
	aXo = aXn + q
	if uint32(n) < uint32(aXo) {
		goto qe
	}
	aXp = aXo
qf:
	dK = aXn
qg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aXp) <= uint32(dK) {
		goto b
	}
	ciN = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	Ph = d + dK&e
	ciO = *(*int32)(unsafe.Add(a, uint32(Ph)))
	aXq = ciN + int32(uint32(ciO*506832829)>>13)&524284
	ciP = *(*int32)(unsafe.Add(a, uint32(aXq)))
	*(*int32)(unsafe.Add(a, uint32(aXq))) = dK
	Pi = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	aXr = 15
	aXs = n - dK
	if uint32(aXs) <= uint32(aXr) {
		goto qh
	}
	aXt = aXs
qi:
	aXu = 1
	aXv = dK & Pi << (uint(aXu) % 32)
	kb = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	aXw = 0
	Pj = aXw
	fJ = ciP
	Pk = aXw
	Pl = aXv | aXu
	agQ = 64
	CM = aXv
qj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if agQ != 0 {
		goto qk
	}
	aXx = 1
ql:
	if aXx != 0 {
		goto qm
	}
	Pm = d + fJ&e
	if uint32(Pj) < uint32(Pk) {
		goto qn
	}
	Pn = Pk
qo:
	Po = 0
	agR = Pn
qp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aXz = Po + (Pm + Pn)
	if uint32(Pm+124) < uint32(aXz) {
		goto ek
	}
	ciQ = *(*int32)(unsafe.Add(a, uint32(aXz)))
	ciR = *(*int32)(unsafe.Add(a, uint32(Po+(Pn+Ph))))
	if ciQ != ciR {
		goto ek
	}
	aXA = 4
	Po = Po + aXA
	agR = agR + aXA
	goto qp
od:
	if base.B2i32(uint32(n) < 3)|base.B2i32(uint32(q) < 7) == 0 {
		goto qq
	}
qr:
	aXf = n & 3
	if aXf != 0 {
		goto qs
	}
	agN = n
	agO = q
qt:
	aXj = l0 + 1048
	aXk = agN & e
	aXl = e - aXk
	if uint32(agO) < uint32(aXl) {
		goto qu
	}
	aXm = aXl
qv:
	if 32 <= uint32(aXm) {
		goto qw
	}
qx:
	*(*int32)(unsafe.Add(a, uint32(l0)+1056)) = agN
	goto b
n8:
	if base.B2i32(uint32(n) < 3)|base.B2i32(uint32(q) < 7) == 0 {
		goto qy
	}
qz:
	aW7 = n & 3
	if aW7 != 0 {
		goto qA
	}
	agE = n
	agF = q
qB:
	aXb = l0 + 1048
	aXc = agE & e
	aXd = e - aXc
	if uint32(agF) < uint32(aXd) {
		goto qC
	}
	aXe = aXd
qD:
	if 32 <= uint32(aXe) {
		goto qE
	}
qF:
	*(*int32)(unsafe.Add(a, uint32(l0)+1056)) = agE
	goto b
oc:
	if base.B2i32(uint32(n) < 3)|base.B2i32(uint32(q) < 7) != 0 {
		goto b
	}
	ags = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	agt = n - 3
	agu = 24
	c6k = *(*int64)(unsafe.Add(a, uint32(d+agt&e)))
	aSH = -2064201331557805312
	aSI = 44
	agv = 1048575
	Pc = 2
	*(*int32)(unsafe.Add(a, uint32(ags+(agt&agu+base.I32_wrap_i64(int64(uint64(c6k*aSH)>>(uint(aSI)%64))))&agv<<(uint(Pc)%32)))) = agt
	agw = n - Pc
	c6l = *(*int64)(unsafe.Add(a, uint32(d+agw&e)))
	*(*int32)(unsafe.Add(a, uint32(ags+(agw&agu+base.I32_wrap_i64(int64(uint64(c6l*aSH)>>(uint(aSI)%64))))&agv<<(uint(Pc)%32)))) = agw
	agx = n - 1
	c6m = *(*int64)(unsafe.Add(a, uint32(d+agx&e)))
	*(*int32)(unsafe.Add(a, uint32(ags+(agx&agu+base.I32_wrap_i64(int64(uint64(c6m*aSH)>>(uint(aSI)%64))))&agv<<(uint(Pc)%32)))) = agx
	goto b
ob:
	aWz = 3
	if base.B2i32(uint32(n) < uint32(aWz))|base.B2i32(uint32(q) < uint32(aWz)) != 0 {
		goto b
	}
	agj = *(*int32)(unsafe.Add(a, uint32(l0)+2068))
	O5 = n - 3
	agk = 65535
	ciu = *(*int32)(unsafe.Add(a, uint32(d+O5&e)))
	O6 = int32(uint32(ciu*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(agj+O5&agk)+uint32(_consts[7]))) = uint8(O6)
	civ = *(*int32)(unsafe.Add(a, uint32(l0)+2072))
	aWA = 511
	aWB = O6 & aWA
	agl = l0 + 1040
	aWC = agl + aWB<<1
	aWD = int32(*(*uint16)(unsafe.Add(a, uint32(aWC))))
	aWE = aWD & aWA
	aWF = 2
	aWG = civ + aWB<<11 + aWE<<(uint(aWF)%32)
	aWH = agj + O6<<(uint(aWF)%32)
	ciw = *(*int32)(unsafe.Add(a, uint32(aWH)))
	aWI = O5 - ciw
	if uint32(agk) <= uint32(aWI) {
		goto qG
	}
	aWJ = aWI
qH:
	*(*uint16)(unsafe.Add(a, uint32(aWG))) = uint16(aWJ)
	agm = 1
	aWK = agj + O6<<(uint(agm)%32)
	cix = int32(*(*uint16)(unsafe.Add(a, uint32(aWK)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(aWG)+2)) = uint16(cix)
	*(*int32)(unsafe.Add(a, uint32(aWH))) = O5
	ciy = aWD + agm
	*(*uint16)(unsafe.Add(a, uint32(aWC))) = uint16(ciy)
	*(*uint16)(unsafe.Add(a, uint32(aWK)+uint32(_consts[8]))) = uint16(aWE)
	agn = *(*int32)(unsafe.Add(a, uint32(l0)+2068))
	ago = 2
	O7 = n - ago
	agp = 65535
	ciz = *(*int32)(unsafe.Add(a, uint32(d+O7&e)))
	O8 = int32(uint32(ciz*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(agn+O7&agp)+uint32(_consts[7]))) = uint8(O8)
	ciA = *(*int32)(unsafe.Add(a, uint32(l0)+2072))
	aWL = 511
	aWM = O8 & aWL
	aWN = agl + aWM<<(uint(agm)%32)
	aWO = int32(*(*uint16)(unsafe.Add(a, uint32(aWN))))
	aWP = aWO & aWL
	aWQ = ciA + aWM<<11 + aWP<<(uint(ago)%32)
	aWR = agn + O8<<(uint(ago)%32)
	ciB = *(*int32)(unsafe.Add(a, uint32(aWR)))
	aWS = O7 - ciB
	if uint32(agp) <= uint32(aWS) {
		goto qI
	}
	aWT = aWS
qJ:
	*(*uint16)(unsafe.Add(a, uint32(aWQ))) = uint16(aWT)
	O9 = 1
	aWU = agn + O8<<(uint(O9)%32)
	ciC = int32(*(*uint16)(unsafe.Add(a, uint32(aWU)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(aWQ)+2)) = uint16(ciC)
	*(*int32)(unsafe.Add(a, uint32(aWR))) = O7
	ciD = aWO + O9
	*(*uint16)(unsafe.Add(a, uint32(aWN))) = uint16(ciD)
	*(*uint16)(unsafe.Add(a, uint32(aWU)+uint32(_consts[8]))) = uint16(aWP)
	agq = *(*int32)(unsafe.Add(a, uint32(l0)+2068))
	Pa = n - O9
	agr = 65535
	ciE = *(*int32)(unsafe.Add(a, uint32(d+Pa&e)))
	Pb = int32(uint32(ciE*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(agq+Pa&agr)+uint32(_consts[7]))) = uint8(Pb)
	ciF = *(*int32)(unsafe.Add(a, uint32(l0)+2072))
	aWV = 511
	aWW = Pb & aWV
	aWX = agl + aWW<<(uint(O9)%32)
	aWY = int32(*(*uint16)(unsafe.Add(a, uint32(aWX))))
	aWZ = aWY & aWV
	aW0 = 2
	aW1 = ciF + aWW<<11 + aWZ<<(uint(aW0)%32)
	aW2 = agq + Pb<<(uint(aW0)%32)
	ciG = *(*int32)(unsafe.Add(a, uint32(aW2)))
	aW3 = Pa - ciG
	if uint32(agr) <= uint32(aW3) {
		goto qK
	}
	aW4 = aW3
qL:
	*(*uint16)(unsafe.Add(a, uint32(aW1))) = uint16(aW4)
	aW5 = 1
	aW6 = agq + Pb<<(uint(aW5)%32)
	ciH = int32(*(*uint16)(unsafe.Add(a, uint32(aW6)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(aW1)+2)) = uint16(ciH)
	*(*int32)(unsafe.Add(a, uint32(aW2))) = Pa
	ciI = aWY + aW5
	*(*uint16)(unsafe.Add(a, uint32(aWX))) = uint16(ciI)
	*(*uint16)(unsafe.Add(a, uint32(aW6)+uint32(_consts[8]))) = uint16(aWZ)
	goto b
oa:
	aWf = 3
	if base.B2i32(uint32(n) < uint32(aWf))|base.B2i32(uint32(q) < uint32(aWf)) != 0 {
		goto b
	}
	af7 = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	O0 = n - 3
	af8 = 65535
	cig = *(*int32)(unsafe.Add(a, uint32(d+O0&e)))
	af9 = int32(uint32(cig*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(af7+O0&af8)+uint32(_consts[7]))) = uint8(af9)
	cih = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	O1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1040)))
	aWg = 2
	aWh = cih + O1<<(uint(aWg)%32)
	aWi = af7 + af9<<(uint(aWg)%32)
	cii = *(*int32)(unsafe.Add(a, uint32(aWi)))
	aWj = O0 - cii
	if uint32(af8) <= uint32(aWj) {
		goto qM
	}
	aWk = aWj
qN:
	*(*uint16)(unsafe.Add(a, uint32(aWh))) = uint16(aWk)
	aWl = 1
	aWm = af7 + af9<<(uint(aWl)%32)
	cij = int32(*(*uint16)(unsafe.Add(a, uint32(aWm)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(aWh)+2)) = uint16(cij)
	aga = O1 + aWl
	*(*uint16)(unsafe.Add(a, uint32(l0)+1040)) = uint16(aga)
	*(*int32)(unsafe.Add(a, uint32(aWi))) = O0
	*(*uint16)(unsafe.Add(a, uint32(aWm)+uint32(_consts[8]))) = uint16(O1)
	agb = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	agc = 2
	O2 = n - agc
	O3 = 65535
	cik = *(*int32)(unsafe.Add(a, uint32(d+O2&e)))
	agd = int32(uint32(cik*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(agb+O2&O3)+uint32(_consts[7]))) = uint8(agd)
	cil = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	aWn = cil + aga&O3<<(uint(agc)%32)
	aWo = agb + agd<<(uint(agc)%32)
	cim = *(*int32)(unsafe.Add(a, uint32(aWo)))
	aWp = O2 - cim
	if uint32(O3) <= uint32(aWp) {
		goto qO
	}
	aWq = aWp
qP:
	*(*uint16)(unsafe.Add(a, uint32(aWn))) = uint16(aWq)
	aWr = 1
	aWs = agb + agd<<(uint(aWr)%32)
	cin = int32(*(*uint16)(unsafe.Add(a, uint32(aWs)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(aWn)+2)) = uint16(cin)
	age = 2
	cio = O1 + age
	*(*uint16)(unsafe.Add(a, uint32(l0)+1040)) = uint16(cio)
	*(*int32)(unsafe.Add(a, uint32(aWo))) = O2
	*(*uint16)(unsafe.Add(a, uint32(aWs)+uint32(_consts[8]))) = uint16(aga)
	agf = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	O4 = n - aWr
	agg = 65535
	cip = *(*int32)(unsafe.Add(a, uint32(d+O4&e)))
	agh = int32(uint32(cip*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(agf+O4&agg)+uint32(_consts[7]))) = uint8(agh)
	ciq = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	agi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1040)))
	aWt = ciq + agi<<(uint(age)%32)
	aWu = agf + agh<<(uint(age)%32)
	cir = *(*int32)(unsafe.Add(a, uint32(aWu)))
	aWv = O4 - cir
	if uint32(agg) <= uint32(aWv) {
		goto qQ
	}
	aWw = aWv
qR:
	*(*uint16)(unsafe.Add(a, uint32(aWt))) = uint16(aWw)
	aWx = 1
	aWy = agf + agh<<(uint(aWx)%32)
	cis = int32(*(*uint16)(unsafe.Add(a, uint32(aWy)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(aWt)+2)) = uint16(cis)
	cit = agi + aWx
	*(*uint16)(unsafe.Add(a, uint32(l0)+1040)) = uint16(cit)
	*(*int32)(unsafe.Add(a, uint32(aWu))) = O4
	*(*uint16)(unsafe.Add(a, uint32(aWy)+uint32(_consts[8]))) = uint16(agi)
	goto b
n9:
	aVV = 3
	if base.B2i32(uint32(n) < uint32(aVV))|base.B2i32(uint32(q) < uint32(aVV)) != 0 {
		goto b
	}
	afV = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	OV = n - 3
	afW = 65535
	ch2 = *(*int32)(unsafe.Add(a, uint32(d+OV&e)))
	afX = int32(uint32(ch2*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(afV+OV&afW)+uint32(_consts[7]))) = uint8(afX)
	ch3 = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	OW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1040)))
	aVW = 2
	aVX = ch3 + OW<<(uint(aVW)%32)
	aVY = afV + afX<<(uint(aVW)%32)
	ch4 = *(*int32)(unsafe.Add(a, uint32(aVY)))
	aVZ = OV - ch4
	if uint32(afW) <= uint32(aVZ) {
		goto qS
	}
	aV0 = aVZ
qT:
	*(*uint16)(unsafe.Add(a, uint32(aVX))) = uint16(aV0)
	aV1 = 1
	aV2 = afV + afX<<(uint(aV1)%32)
	ch5 = int32(*(*uint16)(unsafe.Add(a, uint32(aV2)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(aVX)+2)) = uint16(ch5)
	afY = OW + aV1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1040)) = uint16(afY)
	*(*int32)(unsafe.Add(a, uint32(aVY))) = OV
	*(*uint16)(unsafe.Add(a, uint32(aV2)+uint32(_consts[8]))) = uint16(OW)
	afZ = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	af0 = 2
	OX = n - af0
	OY = 65535
	ch6 = *(*int32)(unsafe.Add(a, uint32(d+OX&e)))
	af1 = int32(uint32(ch6*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(afZ+OX&OY)+uint32(_consts[7]))) = uint8(af1)
	ch7 = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	aV3 = ch7 + afY&OY<<(uint(af0)%32)
	aV4 = afZ + af1<<(uint(af0)%32)
	ch8 = *(*int32)(unsafe.Add(a, uint32(aV4)))
	aV5 = OX - ch8
	if uint32(OY) <= uint32(aV5) {
		goto qU
	}
	aV6 = aV5
qV:
	*(*uint16)(unsafe.Add(a, uint32(aV3))) = uint16(aV6)
	aV7 = 1
	aV8 = afZ + af1<<(uint(aV7)%32)
	ch9 = int32(*(*uint16)(unsafe.Add(a, uint32(aV8)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(aV3)+2)) = uint16(ch9)
	af2 = 2
	cia = OW + af2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1040)) = uint16(cia)
	*(*int32)(unsafe.Add(a, uint32(aV4))) = OX
	*(*uint16)(unsafe.Add(a, uint32(aV8)+uint32(_consts[8]))) = uint16(afY)
	af3 = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	OZ = n - aV7
	af4 = 65535
	cib = *(*int32)(unsafe.Add(a, uint32(d+OZ&e)))
	af5 = int32(uint32(cib*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(af3+OZ&af4)+uint32(_consts[7]))) = uint8(af5)
	cic = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	af6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1040)))
	aV9 = cic + af6<<(uint(af2)%32)
	aWa = af3 + af5<<(uint(af2)%32)
	cid = *(*int32)(unsafe.Add(a, uint32(aWa)))
	aWb = OZ - cid
	if uint32(af4) <= uint32(aWb) {
		goto qW
	}
	aWc = aWb
qX:
	*(*uint16)(unsafe.Add(a, uint32(aV9))) = uint16(aWc)
	aWd = 1
	aWe = af3 + af5<<(uint(aWd)%32)
	cie = int32(*(*uint16)(unsafe.Add(a, uint32(aWe)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(aV9)+2)) = uint16(cie)
	cif = af6 + aWd
	*(*uint16)(unsafe.Add(a, uint32(l0)+1040)) = uint16(cif)
	*(*int32)(unsafe.Add(a, uint32(aWa))) = OZ
	*(*uint16)(unsafe.Add(a, uint32(aWe)+uint32(_consts[8]))) = uint16(af6)
	goto b
n6:
	if base.B2i32(uint32(n) < 3)|base.B2i32(uint32(q) < 7) != 0 {
		goto b
	}
	afT = *(*int32)(unsafe.Add(a, uint32(l0)+1072))
	aSF = *(*int64)(unsafe.Add(a, uint32(l0)+1048))
	aVJ = n - 3
	c6h = *(*int64)(unsafe.Add(a, uint32(d+e&aVJ)))
	aSG = 49
	aVK = base.I32_wrap_i64(int64(uint64(aSF*c6h) >> (uint(aSG) % 64)))
	j9 = 1
	aVL = afT + aVK<<(uint(j9)%32)
	aVM = int32(*(*uint16)(unsafe.Add(a, uint32(aVL))))
	chT = aVM + j9
	*(*uint16)(unsafe.Add(a, uint32(aVL))) = uint16(chT)
	afU = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	chU = *(*int32)(unsafe.Add(a, uint32(l0)+1056))
	ka = 2
	chV = *(*int32)(unsafe.Add(a, uint32(l0)+1060))
	*(*int32)(unsafe.Add(a, uint32(afU+aVM&chU<<(uint(ka)%32)+aVK<<(uint(chV)%32)<<(uint(ka)%32)))) = aVJ
	aVN = n - ka
	c6i = *(*int64)(unsafe.Add(a, uint32(d+e&aVN)))
	aVO = base.I32_wrap_i64(int64(uint64(aSF*c6i) >> (uint(aSG) % 64)))
	aVP = afT + aVO<<(uint(j9)%32)
	aVQ = int32(*(*uint16)(unsafe.Add(a, uint32(aVP))))
	chW = aVQ + j9
	*(*uint16)(unsafe.Add(a, uint32(aVP))) = uint16(chW)
	chX = *(*int32)(unsafe.Add(a, uint32(l0)+1056))
	chY = *(*int32)(unsafe.Add(a, uint32(l0)+1060))
	*(*int32)(unsafe.Add(a, uint32(afU+aVQ&chX<<(uint(ka)%32)+aVO<<(uint(chY)%32)<<(uint(ka)%32)))) = aVN
	aVR = n - j9
	c6j = *(*int64)(unsafe.Add(a, uint32(d+e&aVR)))
	aVS = base.I32_wrap_i64(int64(uint64(aSF*c6j) >> (uint(aSG) % 64)))
	aVT = afT + aVS<<(uint(j9)%32)
	aVU = int32(*(*uint16)(unsafe.Add(a, uint32(aVT))))
	chZ = aVU + j9
	*(*uint16)(unsafe.Add(a, uint32(aVT))) = uint16(chZ)
	ch0 = *(*int32)(unsafe.Add(a, uint32(l0)+1056))
	ch1 = *(*int32)(unsafe.Add(a, uint32(l0)+1060))
	*(*int32)(unsafe.Add(a, uint32(afU+aVU&ch0<<(uint(ka)%32)+aVS<<(uint(ch1)%32)<<(uint(ka)%32)))) = aVR
	goto b
n5:
	aVw = 3
	if base.B2i32(uint32(n) < uint32(aVw))|base.B2i32(uint32(q) < uint32(aVw)) != 0 {
		goto b
	}
	afQ = *(*int32)(unsafe.Add(a, uint32(l0)+1068))
	aVx = n - 3
	chE = *(*int32)(unsafe.Add(a, uint32(d+e&aVx)))
	afR = 506832829
	chF = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	aVy = int32(uint32(chE*afR) >> (uint(chF) % 32))
	j7 = 1
	aVz = afQ + aVy<<(uint(j7)%32)
	aVA = int32(*(*uint16)(unsafe.Add(a, uint32(aVz))))
	chG = aVA + j7
	*(*uint16)(unsafe.Add(a, uint32(aVz))) = uint16(chG)
	afS = *(*int32)(unsafe.Add(a, uint32(l0)+1072))
	chH = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	j8 = 2
	chI = *(*int32)(unsafe.Add(a, uint32(l0)+1056))
	*(*int32)(unsafe.Add(a, uint32(afS+aVA&chH<<(uint(j8)%32)+aVy<<(uint(chI)%32)<<(uint(j8)%32)))) = aVx
	aVB = n - j8
	chJ = *(*int32)(unsafe.Add(a, uint32(d+e&aVB)))
	chK = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	aVC = int32(uint32(chJ*afR) >> (uint(chK) % 32))
	aVD = afQ + aVC<<(uint(j7)%32)
	aVE = int32(*(*uint16)(unsafe.Add(a, uint32(aVD))))
	chL = aVE + j7
	*(*uint16)(unsafe.Add(a, uint32(aVD))) = uint16(chL)
	chM = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	chN = *(*int32)(unsafe.Add(a, uint32(l0)+1056))
	*(*int32)(unsafe.Add(a, uint32(afS+aVE&chM<<(uint(j8)%32)+aVC<<(uint(chN)%32)<<(uint(j8)%32)))) = aVB
	aVF = n - j7
	chO = *(*int32)(unsafe.Add(a, uint32(d+e&aVF)))
	chP = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	aVG = int32(uint32(chO*afR) >> (uint(chP) % 32))
	aVH = afQ + aVG<<(uint(j7)%32)
	aVI = int32(*(*uint16)(unsafe.Add(a, uint32(aVH))))
	chQ = aVI + j7
	*(*uint16)(unsafe.Add(a, uint32(aVH))) = uint16(chQ)
	chR = *(*int32)(unsafe.Add(a, uint32(l0)+1052))
	chS = *(*int32)(unsafe.Add(a, uint32(l0)+1056))
	*(*int32)(unsafe.Add(a, uint32(afS+aVI&chR<<(uint(j8)%32)+aVG<<(uint(chS)%32)<<(uint(j8)%32)))) = aVF
	goto b
n4:
	if base.B2i32(uint32(n) < 3)|base.B2i32(uint32(q) < 7) != 0 {
		goto b
	}
	afK = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	afL = n - 3
	afM = 24
	c6e = *(*int64)(unsafe.Add(a, uint32(d+afL&e)))
	aSD = 8922571613522624512
	aSE = 47
	afN = 131071
	OU = 2
	*(*int32)(unsafe.Add(a, uint32(afK+(afL&afM+base.I32_wrap_i64(int64(uint64(c6e*aSD)>>(uint(aSE)%64))))&afN<<(uint(OU)%32)))) = afL
	afO = n - OU
	c6f = *(*int64)(unsafe.Add(a, uint32(d+afO&e)))
	*(*int32)(unsafe.Add(a, uint32(afK+(afO&afM+base.I32_wrap_i64(int64(uint64(c6f*aSD)>>(uint(aSE)%64))))&afN<<(uint(OU)%32)))) = afO
	afP = n - 1
	c6g = *(*int64)(unsafe.Add(a, uint32(d+afP&e)))
	*(*int32)(unsafe.Add(a, uint32(afK+(afP&afM+base.I32_wrap_i64(int64(uint64(c6g*aSD)>>(uint(aSE)%64))))&afN<<(uint(OU)%32)))) = afP
	goto b
n3:
	if base.B2i32(uint32(n) < 3)|base.B2i32(uint32(q) < 7) != 0 {
		goto b
	}
	afE = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	afF = n - 3
	afG = 8
	c6b = *(*int64)(unsafe.Add(a, uint32(d+afF&e)))
	aSB = 8922571613522624512
	aSC = 48
	afH = 65535
	OT = 2
	*(*int32)(unsafe.Add(a, uint32(afE+(afF&afG+base.I32_wrap_i64(int64(uint64(c6b*aSB)>>(uint(aSC)%64))))&afH<<(uint(OT)%32)))) = afF
	afI = n - OT
	c6c = *(*int64)(unsafe.Add(a, uint32(d+afI&e)))
	*(*int32)(unsafe.Add(a, uint32(afE+(afI&afG+base.I32_wrap_i64(int64(uint64(c6c*aSB)>>(uint(aSC)%64))))&afH<<(uint(OT)%32)))) = afI
	afJ = n - 1
	c6d = *(*int64)(unsafe.Add(a, uint32(d+afJ&e)))
	*(*int32)(unsafe.Add(a, uint32(afE+(afJ&afG+base.I32_wrap_i64(int64(uint64(c6d*aSB)>>(uint(aSC)%64))))&afH<<(uint(OT)%32)))) = afJ
	goto b
n2:
	if base.B2i32(uint32(n) < 3)|base.B2i32(uint32(q) < 7) != 0 {
		goto b
	}
	afD = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	aVt = n - 3
	c58 = *(*int64)(unsafe.Add(a, uint32(d+e&aVt)))
	aSz = 8922571613522624512
	aSA = 48
	OS = 2
	*(*int32)(unsafe.Add(a, uint32(afD+base.I32_wrap_i64(int64(uint64(c58*aSz)>>(uint(aSA)%64)))<<(uint(OS)%32)))) = aVt
	aVu = n - OS
	c59 = *(*int64)(unsafe.Add(a, uint32(d+e&aVu)))
	*(*int32)(unsafe.Add(a, uint32(afD+base.I32_wrap_i64(int64(uint64(c59*aSz)>>(uint(aSA)%64)))<<(uint(OS)%32)))) = aVu
	aVv = n - 1
	c6a = *(*int64)(unsafe.Add(a, uint32(d+e&aVv)))
	*(*int32)(unsafe.Add(a, uint32(afD+base.I32_wrap_i64(int64(uint64(c6a*aSz)>>(uint(aSA)%64)))<<(uint(OS)%32)))) = aVv
	goto b
qS:
	aV0 = afW
	goto qT
qU:
	aV6 = OY
	goto qV
qW:
	aWc = af4
	goto qX
qM:
	aWk = af8
	goto qN
qO:
	aWq = O3
	goto qP
qQ:
	aWw = agg
	goto qR
qG:
	aWJ = agk
	goto qH
qI:
	aWT = agp
	goto qJ
qK:
	aW4 = agr
	goto qL
qy:
	agy = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	agz = n - 3
	agA = 8
	c6n = *(*int64)(unsafe.Add(a, uint32(d+agz&e)))
	aSJ = 8922571613522624512
	aSK = 48
	agB = 65535
	Pd = 2
	*(*int32)(unsafe.Add(a, uint32(agy+(agz&agA+base.I32_wrap_i64(int64(uint64(c6n*aSJ)>>(uint(aSK)%64))))&agB<<(uint(Pd)%32)))) = agz
	agC = n - Pd
	c6o = *(*int64)(unsafe.Add(a, uint32(d+agC&e)))
	*(*int32)(unsafe.Add(a, uint32(agy+(agC&agA+base.I32_wrap_i64(int64(uint64(c6o*aSJ)>>(uint(aSK)%64))))&agB<<(uint(Pd)%32)))) = agC
	agD = n - 1
	c6p = *(*int64)(unsafe.Add(a, uint32(d+agD&e)))
	*(*int32)(unsafe.Add(a, uint32(agy+(agD&agA+base.I32_wrap_i64(int64(uint64(c6p*aSJ)>>(uint(aSK)%64))))&agB<<(uint(Pd)%32)))) = agD
	goto qz
qA:
	aW8 = 4 - aW7
	aW9 = q - aW8
	if uint32(aW9) <= uint32(q) {
		goto qY
	}
	aXa = 0
qZ:
	agE = n + aW8
	agF = aXa
	goto qB
qY:
	aXa = aW9
	goto qZ
qC:
	aXe = agF
	goto qD
qE:
	ciJ = *(*int32)(unsafe.Add(a, uint32(aXb)+16))
	Pe = 0
	agG = 0
q0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(Pe) <= 31) {
		*(*int32)(unsafe.Add(a, uint32(aXb))) = agG
		goto qF
	}
	ciK = int32(*(*uint8)(unsafe.Add(a, uint32(Pe+(aXc+d)))))
	Pe = Pe + 4
	agG = ciK + agG*ciJ + 1
	goto q0
qq:
	agH = *(*int32)(unsafe.Add(a, uint32(l0)+1044))
	agI = n - 3
	agJ = 24
	c6q = *(*int64)(unsafe.Add(a, uint32(d+agI&e)))
	aSL = -2064201331557805312
	aSM = 44
	agK = 1048575
	Pf = 2
	*(*int32)(unsafe.Add(a, uint32(agH+(agI&agJ+base.I32_wrap_i64(int64(uint64(c6q*aSL)>>(uint(aSM)%64))))&agK<<(uint(Pf)%32)))) = agI
	agL = n - Pf
	c6r = *(*int64)(unsafe.Add(a, uint32(d+agL&e)))
	*(*int32)(unsafe.Add(a, uint32(agH+(agL&agJ+base.I32_wrap_i64(int64(uint64(c6r*aSL)>>(uint(aSM)%64))))&agK<<(uint(Pf)%32)))) = agL
	agM = n - 1
	c6s = *(*int64)(unsafe.Add(a, uint32(d+agM&e)))
	*(*int32)(unsafe.Add(a, uint32(agH+(agM&agJ+base.I32_wrap_i64(int64(uint64(c6s*aSL)>>(uint(aSM)%64))))&agK<<(uint(Pf)%32)))) = agM
	goto qr
qs:
	aXg = 4 - aXf
	aXh = q - aXg
	if uint32(aXh) <= uint32(q) {
		goto q1
	}
	aXi = 0
q2:
	agN = n + aXg
	agO = aXi
	goto qt
q1:
	aXi = aXh
	goto q2
qu:
	aXm = agO
	goto qv
qw:
	ciL = *(*int32)(unsafe.Add(a, uint32(aXj)+16))
	Pg = 0
	agP = 0
q3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(Pg) <= 31) {
		*(*int32)(unsafe.Add(a, uint32(aXj))) = agP
		goto qx
	}
	ciM = int32(*(*uint8)(unsafe.Add(a, uint32(Pg+(aXk+d)))))
	Pg = Pg + 4
	agP = ciM + agP*ciL + 1
	goto q3
qe:
	aXp = n
	goto qf
qh:
	aXt = aXr
	goto qi
q4:
	agT = fJ & Pi << 1
	ciW = int32(*(*uint8)(unsafe.Add(a, uint32(fK+Ph))))
	ciX = int32(*(*uint8)(unsafe.Add(a, uint32(agS))))
	if uint32(ciX) < uint32(ciW) {
		goto q5
	}
	*(*int32)(unsafe.Add(a, uint32(kb+Pl<<2))) = fJ
	aXE = agT
	aXF = Pj
	aXG = fK
	aXH = agT
	aXI = CM
q6:
	ciY = *(*int32)(unsafe.Add(a, uint32(kb+aXE<<2)))
	Pj = aXF
	fJ = ciY
	Pk = aXG
	Pl = aXH
	agQ = agQ - 1
	CM = aXI
	goto qj
el:
	*(*int32)(unsafe.Add(a, uint32(kb+Pl<<2))) = aXC
	dK = dK + 1
	goto qg
qk:
	aXx = base.B2i32(fJ == dK) | base.B2i32(uint32(Pi-aXt) < uint32(dK-fJ))
	goto ql
qm:
	aXy = *(*int32)(unsafe.Add(a, uint32(l0)+1048))
	*(*int32)(unsafe.Add(a, uint32(kb+CM<<2))) = aXy
	aXC = aXy
	goto el
qn:
	Pn = Pj
	goto qo
q7:
	fK = agR
q8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	agS = fK + Pm
	if uint32(Pm+128) <= uint32(agS) {
		goto em
	}
	ciS = int32(*(*uint8)(unsafe.Add(a, uint32(fK+Ph))))
	ciT = int32(*(*uint8)(unsafe.Add(a, uint32(agS))))
	if ciS != ciT {
		goto em
	}
	fK = fK + 1
	goto q8
ek:
	goto q7
q9:
	if uint32(fK) < 128 {
		goto q4
	}
	aXB = kb + fJ&Pi<<3
	ciU = *(*int32)(unsafe.Add(a, uint32(aXB)))
	*(*int32)(unsafe.Add(a, uint32(kb+CM<<2))) = ciU
	ciV = *(*int32)(unsafe.Add(a, uint32(aXB)+4))
	aXC = ciV
	goto el
em:
	goto q9
q5:
	*(*int32)(unsafe.Add(a, uint32(kb+CM<<2))) = fJ
	aXD = agT | 1
	aXE = aXD
	aXF = fK
	aXG = Pk
	aXH = Pl
	aXI = aXD
	goto q6
oe:
	agU = *(*int32)(unsafe.Add(a, uint32(l0)+1072))
	aSN = *(*int64)(unsafe.Add(a, uint32(l0)+1048))
	aXJ = n - 3
	c6t = *(*int64)(unsafe.Add(a, uint32(d+e&aXJ)))
	aSO = 49
	aXK = base.I32_wrap_i64(int64(uint64(aSN*c6t) >> (uint(aSO) % 64)))
	kc = 1
	aXL = agU + aXK<<(uint(kc)%32)
	aXM = int32(*(*uint16)(unsafe.Add(a, uint32(aXL))))
	ciZ = aXM + kc
	*(*uint16)(unsafe.Add(a, uint32(aXL))) = uint16(ciZ)
	agV = *(*int32)(unsafe.Add(a, uint32(l0)+1076))
	ci0 = *(*int32)(unsafe.Add(a, uint32(l0)+1056))
	kd = 2
	ci1 = *(*int32)(unsafe.Add(a, uint32(l0)+1060))
	*(*int32)(unsafe.Add(a, uint32(agV+aXM&ci0<<(uint(kd)%32)+aXK<<(uint(ci1)%32)<<(uint(kd)%32)))) = aXJ
	aXN = n - kd
	c6u = *(*int64)(unsafe.Add(a, uint32(d+e&aXN)))
	aXO = base.I32_wrap_i64(int64(uint64(aSN*c6u) >> (uint(aSO) % 64)))
	aXP = agU + aXO<<(uint(kc)%32)
	aXQ = int32(*(*uint16)(unsafe.Add(a, uint32(aXP))))
	ci2 = aXQ + kc
	*(*uint16)(unsafe.Add(a, uint32(aXP))) = uint16(ci2)
	ci3 = *(*int32)(unsafe.Add(a, uint32(l0)+1056))
	ci4 = *(*int32)(unsafe.Add(a, uint32(l0)+1060))
	*(*int32)(unsafe.Add(a, uint32(agV+aXQ&ci3<<(uint(kd)%32)+aXO<<(uint(ci4)%32)<<(uint(kd)%32)))) = aXN
	aXR = n - kc
	c6v = *(*int64)(unsafe.Add(a, uint32(d+e&aXR)))
	aXS = base.I32_wrap_i64(int64(uint64(aSN*c6v) >> (uint(aSO) % 64)))
	aXT = agU + aXS<<(uint(kc)%32)
	aXU = int32(*(*uint16)(unsafe.Add(a, uint32(aXT))))
	ci5 = aXU + kc
	*(*uint16)(unsafe.Add(a, uint32(aXT))) = uint16(ci5)
	ci6 = *(*int32)(unsafe.Add(a, uint32(l0)+1056))
	ci7 = *(*int32)(unsafe.Add(a, uint32(l0)+1060))
	*(*int32)(unsafe.Add(a, uint32(agV+aXU&ci6<<(uint(kd)%32)+aXS<<(uint(ci7)%32)<<(uint(kd)%32)))) = aXR
	goto of
og:
	aXY = aXX
	goto oh
oi:
	ci8 = *(*int32)(unsafe.Add(a, uint32(aXV)+16))
	Pp = 0
	agW = 0
ra:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Pp == 32 {
		*(*int32)(unsafe.Add(a, uint32(aXV))) = agW
		goto oj
	}
	ci9 = int32(*(*uint8)(unsafe.Add(a, uint32(Pp+(aXW+d)))))
	aXZ = 1
	Pp = Pp + aXZ
	agW = ci9 + agW*ci8 + aXZ
	goto ra
ee:
	CP = 2
	goto oo
ok:
	aX1 = agX<<(uint(aX0)%32)>>(uint(aX0)%32)&-1073741824 | agX&1073741823 ^ -2147483648
	goto ol
on:
	ke = d + (aX1+CN)&e
	aX3 = int32(*(*int8)(unsafe.Add(a, uint32(ke))))
	fL = aX3 & 255
	aX4 = 1
	if 0 < aX3 {
		CO = fL
		rC = aX4
		goto bI
	}
	ag0 = agY - CN
	if uint32(ag0) < 2 {
		goto s
	}
	if fL&224 != 192 {
		goto cG
	}
	aX5 = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+1)))
	if aX5&192 != 128 {
		goto cG
	}
	aX6 = fL << 6 & 1984
	if uint32(aX6) <= 127 {
		goto cG
	}
	CO = aX5&63 | aX6
	rC = 2
bI:
	if uint32(CO) < 1114112 {
		goto rb
	}
	aYe = 0
rc:
	CN = rC + CN
	agZ = aYe + agZ
	goto om
s:
	CO = fL | 1114112
	rC = aX4
	goto bI
cG:
	if ag0 == 2 {
		goto s
	}
	if fL&240 != 224 {
		goto cH
	}
	aX7 = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+1)))
	if aX7&192 != 128 {
		goto cH
	}
	aX8 = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+2)))
	if aX8&192 != 128 {
		goto cH
	}
	aX9 = aX7<<6&4032 | fL<<12&61440
	if !(uint32(aX9) <= 2047) {
		CO = aX8&63 | aX9
		rC = 3
		goto bI
	}
cH:
	if base.B2i32(fL&248 != 240)|base.B2i32(uint32(ag0) < 4) != 0 {
		goto s
	}
	aYa = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+1)))
	if aYa&192 != 128 {
		goto s
	}
	aYb = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+2)))
	if aYb&192 != 128 {
		goto s
	}
	aYc = int32(*(*uint8)(unsafe.Add(a, uint32(ke)+3)))
	if aYc&192 != 128 {
		goto s
	}
	aYd = aYa<<12&258048 | fL<<18&1835008
	if 1048576 <= uint32(aYd-65536) {
		goto s
	}
	CO = aYb<<6&4032 | aYc&63 | aYd
	rC = 4
	goto bI
rb:
	aYe = rC
	goto rc
en:
	D = az + 9163184
	w = l0 + 868
	u = l0 + 872
	c = l0 + 896
	cjn = *(*int32)(unsafe.Add(a, uint32(l0)+860))
	y = cjn + ag1<<4
	cjo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch cjo - 10 {
	case 0:
		goto rd
	case 1:
		goto re
	default:
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cnC = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cnC != 0 {
		goto rf
	}
	switch f5 - 2 {
	case 0:
		goto eo
	case 1:
		goto ep
	case 2:
		goto eq
	case 3:
		goto rg
	case 4:
		goto rh
	default:
	}
	switch f5 - 35 {
	case 0:
		goto er
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto ri
	case 6:
		goto rj
	case 7:
		goto rk
	default:
	}
	switch f5 - 54 {
	case 0:
		goto es
	case 1:
		goto rl
	default:
	}
	if f5 != 65 {
		goto c
	}
	bSW = 7
	Lu = i + o
	Lv = Lu - bSW
	cNQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cNR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cNR < 9 {
		goto rm
	}
	Zm = 512
rn:
	aHX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cNS = *(*int32)(unsafe.Add(a, uint32(u)))
	aHY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bSX = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if bSX < 5 {
		goto et
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(c)))
	bSY = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Bm + bSY
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Bm - bSY
	bSZ = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Bm + bSZ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Bm - bSZ
	bS0 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Bm + bS0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Bm - bS0
	if uint32(bSX) < 11 {
		goto et
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS1 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = Bn + bS1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = Bn - bS1
	bS2 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Bn + bS2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Bn - bS2
	bS3 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Bn + bS3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Bn - bS3
et:
	if uint32(bSW) < uint32(o) {
		goto ro
	}
	aHZ = i
rp:
	dA = int32(1)<<(uint(cNQ)%32) - 16
	bS4 = aHX + 1
	bS5 = l0 + 416
	bS6 = az + 9163440
	bS7 = l0 + 349
	bS8 = i
	aH0 = i + Zm
	bS9 = cNS
	jE = y
rq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = bS8
	Bo = bS9
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(K+8) < uint32(Lu) {
		goto rr
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Bo + Lu - K
	cPr = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cPr + (jE-y)>>4
c:
	k = x
eu:
	ceZ = *(*int64)(unsafe.Add(a, uint32(l0)+816))
	ce0 = *(*int64)(unsafe.Add(a, uint32(l0)+880))
	X = base.I32_wrap_i64(ceZ - ce0)
	cPs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cPs <= 3 {
		goto rs
	}
	bV3 = 0
rt:
	if bV3|(l1|l2) != 0 {
		goto bJ
	}
	bV4 = 1
	aJe = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJe < bV5 {
		goto ru
	}
	aJf = aJe
rv:
	if 23 <= aJf {
		goto rw
	}
	bV6 = aJf
rx:
	bV7 = bV4 << (uint(bV6+1) % 32)
	if uint32(bV7) < uint32(int32(int64(bV4<<(uint(aJe)%32))+int64(X))) {
		goto bJ
	}
	bV8 = int32(uint32(bV7) >> 3)
	cPv = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	if uint32(bV8) <= uint32(cPv) {
		goto bJ
	}
	cPw = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bV8) <= uint32(cPw) {
		goto bJ
	}
	c8R = *(*int64)(unsafe.Add(a, uint32(l0)+888))
	m.StepsLeft = b - 1
	cPx = Fn1722(m, c8R)
	a = m.M
	b = m.StepsLeft
	ce1 = *(*int64)(unsafe.Add(a, uint32(l0)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+888)) = ce1
	m.StepsLeft = b - 1
	cPy = Fn1722(m, ce1)
	a = m.M
	b = m.StepsLeft
	if uint32(cPy) < uint32(cPx) {
		goto ry
	}
rz:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	rA = k
	goto t
cF:
	o = q
	i = n
	goto en
op:
	aYi = ag4 - aYg - 16
	aYj = -1
	ag5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cjd = *(*int32)(unsafe.Add(a, uint32(CQ-8)))
	ag6 = int32(int64(aYh+aYi&int32(int64(aYj<<(uint(ag5)%32))^int64(aYj))) + int64((int32(int64(cjd)+int64((int32(uint32(aYi)>>(uint(ag5)%32))&1|2)<<(uint(int32(uint32(ag3)>>10))%32)))-4)<<(uint(ag5)%32)))
	goto oq
cJ:
	rD = PA&33554431 + int32(uint32(PA)>>25)
	fM = *(*int32)(unsafe.Add(a, uint32(CQ-16)))
	if uint32(fM) <= 5 {
		goto rA
	}
	if uint32(fM) <= 129 {
		goto rB
	}
	if uint32(fM) <= 2113 {
		kf = 41 - base.I32_clz(fM-66)
		goto bK
	}
	if uint32(fM) < 6210 {
		kf = 21
		goto bK
	}
	if uint32(fM) < 22594 {
		goto rC
	}
	aYF = 23
rD:
	kf = aYF
bK:
	if uint32(rD) <= 9 {
		kg = rD - 2
		goto cK
	}
	if uint32(rD) <= 133 {
		goto rE
	}
	if 2117 < uint32(rD) {
		kg = 23
		goto cK
	}
	kg = 43 - base.I32_clz(rD-70)
cK:
	if ag3&1023|base.B2i32(7 < uint32(kf&65535))|base.B2i32(15 < uint32(kg&65535)) != 0 {
		goto rF
	}
	aYK = kg << 3 & 64
rG:
	cjm = aYK | (kg&7 | kf<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(CQ-4))) = uint16(cjm)
	o = ahh
	i = ahi
	goto en
bF:
	ahh = Pz
	PA = Px
	ahi = Py
	goto cJ
or:
	aSR = ceN
	goto os
ot:
	aYm = 0
	Pr = Pq
	CR = n
	Ps = q
rH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Ps == 0 {
		ahh = aYm
		PA = Pr
		ahi = n + base.I32_wrap_i64(aeP) - base.I32_wrap_i64(CH)
		goto cJ
	}
	cje = int32(*(*uint8)(unsafe.Add(a, uint32(ag8+CR&ag7))))
	cjf = int32(*(*uint8)(unsafe.Add(a, uint32(ag8+(CR+(aYm-aYf))&ag7))))
	if cje != cjf {
		Px = Pr
		Py = CR
		Pz = Ps
		goto bF
	}
	ag9 = 1
	aYn = Pr + ag9
	*(*int32)(unsafe.Add(a, uint32(ag2))) = aYn
	Pr = aYn
	CR = CR + ag9
	Ps = Ps - ag9
	goto rH
ox:
	ahh = 0
	PA = Pt
	ahi = n + base.I32_wrap_i64(aeP) - base.I32_wrap_i64(CH)
	goto cJ
rA:
	kf = fM
	goto bK
rB:
	aYC = 2
	aYD = fM - aYC
	aYE = 30 - base.I32_clz(aYD)
	kf = aYE<<1 + int32(uint32(aYD)>>(uint(aYE)%32)) + aYC
	goto bK
rC:
	aYF = 22
	goto rD
rE:
	aYG = rD - 6
	aYH = 30 - base.I32_clz(aYG)
	kg = aYH<<1 + int32(uint32(aYG)>>(uint(aYH)%32)) + 4
	goto cK
rF:
	aYI = 65528
	ahj = 3
	aYJ = int32(uint32(kf&aYI)>>(uint(ahj)%32))*ahj + int32(uint32(kg&aYI)>>(uint(ahj)%32))
	aYK = aYJ<<6 + int32(base.Ui32(int32(5377344))>>(uint(aYJ<<1)%32))&192 - -64
	goto rG
re:
	ait = 0
	clj = m.G0
	cz = clj - 256
	m.G0 = cz
	clk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cll = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o != 0 {
		goto rI
	}
	a1D = ait
	a1E = fG
rJ:
	aiv = a1D
	Dm = a1E
	aiw = i
rK:
	m.StepsLeft = b - 1
	aA = Fn1742(m, g, 9876)
	a = m.M
	b = m.StepsLeft
	cln = m.ExcPending
	if cln != 0 {
		goto a
	}
	if aiv != 0 {
		goto rL
	}
	a1F = ait
rM:
	Qo = int32(1)<<(uint(clk)%32) - 16
	clq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if clq != 0 {
		goto rN
	}
	aix = 0
rO:
	aiy = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	fV = fG
	rO = ait
	kx = aiv
	ky = a1F
rP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(fV+3) < uint32(o) {
		goto rQ
	}
	c6P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(cz))) = c6P
	c6Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = c6Q
	a2k = *(*int32)(unsafe.Add(a, uint32(v)))
	a2l = *(*int32)(unsafe.Add(a, uint32(u)))
	clT = *(*int32)(unsafe.Add(a, uint32(w)))
	aiP = o + 1
	if aiP != 0 {
		goto rR
	}
	aO = 0
rS:
	m.StepsLeft = b - 1
	Fn1660(m, g, aA, l0+48, o)
	a = m.M
	b = m.StepsLeft
	clW = m.ExcPending
	if clW != 0 {
		goto a
	}
	a2m = aA + 8852
	Qx = aA + 6676
	Qy = aA + 3860
	Qz = aA + 2836
	QA = 0
rT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if QA != 2 {
		goto rU
	}
	m.StepsLeft = b - 1
	Fn1662(m, g, aA)
	a = m.M
	b = m.StepsLeft
	cmc = m.ExcPending
	if cmc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, aA)
	a = m.M
	b = m.StepsLeft
	cmd = m.ExcPending
	if cmd != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, aO)
	a = m.M
	b = m.StepsLeft
	cme = m.ExcPending
	if cme != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, ky)
	a = m.M
	b = m.StepsLeft
	cmf = m.ExcPending
	if cmf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Dm)
	a = m.M
	b = m.StepsLeft
	cmg = m.ExcPending
	if cmg != 0 {
		goto a
	}
	m.G0 = cz + 256
	k = x
	goto eu
rd:
	ahk = o + 1
	if ahk != 0 {
		goto rV
	}
	aL = fG
rW:
	PB = aL
	ahl = ahk
rX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ahl != 0 {
		goto rY
	}
	cjr = m.G0
	kh = cjr - 400
	m.G0 = kh
	cjs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aYL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cjt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	ki = Fn1742(m, g, 3072)
	a = m.M
	b = m.StepsLeft
	cju = m.ExcPending
	if cju != 0 {
		goto a
	}
	ahm = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cjv = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	rE = Fn1742(m, g, 9876)
	a = m.M
	b = m.StepsLeft
	cjw = m.ExcPending
	if cjw != 0 {
		goto a
	}
	aYM = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aYM
	*(*int32)(unsafe.Add(a, uint32(aL))) = aYM
	m.StepsLeft = b - 1
	Fn1660(m, g, rE, l0+48, o)
	a = m.M
	b = m.StepsLeft
	cjx = m.ExcPending
	if cjx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1661(m, rE, i, d, e)
	a = m.M
	b = m.StepsLeft
	aYN = 0
	*(*int32)(unsafe.Add(a, uint32(kh)+236)) = aYN
	aYO = o - 127
	if uint32(aYO) <= uint32(o) {
		goto rZ
	}
	aYP = aYN
r0:
	aYQ = i + aYP
	if cjv != 0 {
		goto r1
	}
	aYR = 0
r2:
	PC = ki + aYR
	ahn = PC - 512
	if cjt < 11 {
		goto r3
	}
	aho = 325
r4:
	aYS = 1
	rF = aYS<<(uint(cjs)%32) - 16
	kj = fG
r5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(kj+3) < uint32(o) {
		goto r6
	}
	m.StepsLeft = b - 1
	Fn1662(m, g, rE)
	a = m.M
	b = m.StepsLeft
	cjY = m.ExcPending
	if cjY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, rE)
	a = m.M
	b = m.StepsLeft
	cjZ = m.ExcPending
	if cjZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, ki)
	a = m.M
	b = m.StepsLeft
	cj0 = m.ExcPending
	if cj0 != 0 {
		goto a
	}
	ahD = o
	C0 = aL + o<<4
r7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj1 = *(*int32)(unsafe.Add(a, uint32(C0+8)))
	if cj1&134217727 != 0 {
		goto ev
	}
	cj2 = *(*int32)(unsafe.Add(a, uint32(C0)))
	if cj2 != 1 {
		goto ev
	}
	ahD = ahD - 1
	C0 = C0 - 16
	goto r7
rV:
	m.StepsLeft = b - 1
	cjp = Fn1742(m, g, ahk<<4)
	a = m.M
	b = m.StepsLeft
	cjq = m.ExcPending
	if cjq != 0 {
		goto a
	}
	aL = cjp
	goto rW
rY:
	*(*int64)(unsafe.Add(a, uint32(PB))) = 1
	*(*int64)(unsafe.Add(a, uint32(PB+8))) = 9151254648282152960
	PB = PB + 16
	ahl = ahl - 1
	goto rX
r8:
	ck7 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ahE + ck7
	a1a = 0
	ck8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ck9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1b = int32(1)<<(uint(ck9)%32) - 16
	cla = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	clb = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Qk = a1a
	kt = y
	aik = clb
	ail = a1a
r9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aik != -1 {
		goto sa
	}
	clh = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = clh + (o - Qk)
	m.StepsLeft = b - 1
	Fn1743(m, g, aL)
	a = m.M
	b = m.StepsLeft
	cli = m.ExcPending
	if cli != 0 {
		goto a
	}
	k = x
	goto eu
rZ:
	aYP = aYO
	goto r0
r1:
	aYR = 2048
	goto r2
r3:
	aho = 150
	goto r4
bL:
	PL = 0
sb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if PL != 152 {
		goto sc
	}
	aZw = 4
	aZx = PK + 1
	if uint32(aZx) <= uint32(aZw) {
		goto sd
	}
	rK = aZx
se:
	ahF = kh + 240
	cj5 = m.G0
	C2 = cj5 - 160
	m.G0 = C2
	m.StepsLeft = b - 1
	ahG = Fn1756(m, CT, aM, rK, a5, ahF)
	a = m.M
	b = m.StepsLeft
	PM = *(*int32)(unsafe.Add(a, uint32(CT)+68))
	if PM == 0 {
		ahI = ahG
		goto ew
	}
	cj6 = int32(*(*uint8)(unsafe.Add(a, uint32(PM)+4)))
	if uint32(cj6) < 2 {
		ahI = ahG
		goto ew
	}
	aZy = *(*int32)(unsafe.Add(a, uint32(PM)+72))
	if CT == aZy {
		goto sf
	}
	aZz = aZy
sg:
	PN = 0
sh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if PN != 152 {
		goto si
	}
	m.StepsLeft = b - 1
	cj8 = Fn1756(m, aZz, aM, rK, a5, C2)
	a = m.M
	b = m.StepsLeft
	C3 = 0
sj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C3 != 152 {
		goto sk
	}
	ahI = cj8 | ahG
ew:
	m.G0 = C2 + 160
	if ahI == 0 {
		aZJ = C1
		goto ex
	}
	aZE = 37
	if uint32(aZE) <= uint32(a5) {
		goto sl
	}
	aZF = a5
sm:
	PO = rK
	ahJ = rK << 5
	km = C1
	ahK = rK<<2 + ahF
sn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aZF) < uint32(PO) {
		aZJ = km
		goto ex
	}
	ahL = *(*int32)(unsafe.Add(a, uint32(ahK)))
	if 268435454 < uint32(ahL) {
		ahM = km
		goto ey
	}
	aZG = ahq + (ahm + aYS) + int32(uint32(ahL)>>5)
	ckc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(ckc) < uint32(aZG) {
		ahM = km
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = aZG
	aZH = ahL & 31
	if PO != aZH {
		goto so
	}
	aZI = 0
sp:
	*(*int32)(unsafe.Add(a, uint32(km)+4)) = aZI + ahJ
	ahM = km + 8
ey:
	PO = PO + 1
	ahJ = ahJ + 32
	km = ahM
	ahK = ahK + 4
	goto sn
r6:
	ag = i + kj
	aYT = ag + aYL
	if uint32(ag) < uint32(rF) {
		goto sq
	}
	ahp = rF
sr:
	if uint32(aYT) < uint32(rF) {
		goto ss
	}
	ahq = rF
st:
	cjy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cjy == 11 {
		goto su
	}
	aYU = 16
sv:
	aYV = ag - aYU
	if uint32(aYV) <= uint32(ag) {
		goto sw
	}
	aYW = 0
sx:
	aYX = ag & e
	aM = d + aYX
	a5 = o - kj
	aYY = aM + a5
	cjz = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cjz != 0 {
		goto sy
	}
	aY1 = 0
sz:
	CT = *(*int32)(unsafe.Add(a, uint32(l0+416+aY1<<2)))
	CU = ag
	rG = PC
	rH = 1
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = CU - 1
	if base.B2i32(uint32(kk) <= uint32(aYW))|base.B2i32(2 < uint32(rH)) != 0 {
		goto ez
	}
	aY2 = ag - kk
	if uint32(ahp) < uint32(aY2) {
		goto ez
	}
	cjE = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	PD = d + kk&e
	cjF = int32(*(*uint8)(unsafe.Add(a, uint32(PD))))
	if cjE != cjF {
		CU = kk
		goto bM
	}
	aY3 = 1
	cjG = int32(*(*uint8)(unsafe.Add(a, uint32(aM+aY3))))
	cjH = int32(*(*uint8)(unsafe.Add(a, uint32(PD+aY3))))
	if cjG != cjH {
		CU = kk
		goto bM
	}
	aY4 = 0
	CV = aY4
	ahu = aY4
sA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY5 = CV + aM
	if uint32(aYY-4) < uint32(aY5) {
		goto eA
	}
	cjI = *(*int32)(unsafe.Add(a, uint32(aY5)))
	cjJ = *(*int32)(unsafe.Add(a, uint32(CV+PD)))
	if cjI != cjJ {
		goto eA
	}
	CV = CV + 4
	ahu = ahu + 128
	goto sA
sq:
	ahp = ag
	goto sr
ss:
	ahq = aYT
	goto st
su:
	aYU = 64
	goto sv
sw:
	aYW = aYV
	goto sx
sy:
	ahr = 0
	if ag == ahr {
		goto sB
	}
	aYZ = 1
	aY0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ag-aYZ)&e))))
	if ag == aYZ {
		ahs = aY0
		aht = ahr
		goto eB
	}
	cjA = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ag-2)&e))))
	ahs = aY0
	aht = cjA
eB:
	cjB = int32(*(*uint8)(unsafe.Add(a, uint32(aht+(az+9163440)))))
	cjC = int32(*(*uint8)(unsafe.Add(a, uint32(ahs+D))))
	cjD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+349+(cjB|cjC)))))
	aY1 = cjD
	goto sz
sB:
	ahs = 0
	aht = ahr
	goto eB
sC:
	if uint32(a5) <= uint32(rH) {
		C1 = rG
		PK = rH
		goto bL
	}
	PE = *(*int32)(unsafe.Add(a, uint32(f)+48))
	aY7 = PE & ag << 1
	cjM = *(*int32)(unsafe.Add(a, uint32(f)+52))
	cjN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aY8 = cjM + int32(uint32(cjN*506832829)>>13)&524284
	cjO = *(*int32)(unsafe.Add(a, uint32(aY8)))
	kl = *(*int32)(unsafe.Add(a, uint32(f)+60))
	ahw = base.B2i32(uint32(a5) < 128)
	if ahw == 0 {
		goto sD
	}
sE:
	if uint32(a5) < 128 {
		goto sF
	}
	aY9 = 128
sG:
	aZa = 0
	CW = aY7
	fN = rG
	rJ = rH
	PF = aZa
	dL = cjO
	PG = aZa
	PH = aY7 | 1
	ahx = 64
sH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dL == ag {
		goto eC
	}
	aZb = ag - dL
	if uint32(ahp) < uint32(aZb) {
		goto eC
	}
	if ahx != 0 {
		goto sI
	}
eC:
	if uint32(a5) < 128 {
		C1 = fN
		PK = rJ
		goto bL
	}
	aZc = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(kl+CW<<2))) = aZc
	aZh = aZc
	aZi = fN
	aZj = rJ
sJ:
	*(*int32)(unsafe.Add(a, uint32(kl+PH<<2))) = aZh
	C1 = aZi
	PK = aZj
	goto bL
ez:
	goto sC
sK:
	rI = CV
	ahv = ahu
sL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY6 = rI + aM
	if uint32(aYY) <= uint32(aY6) {
		goto eD
	}
	cjK = int32(*(*uint8)(unsafe.Add(a, uint32(rI+PD))))
	cjL = int32(*(*uint8)(unsafe.Add(a, uint32(aY6))))
	if cjK != cjL {
		goto eD
	}
	rI = rI + 1
	ahv = ahv + 32
	goto sL
eA:
	goto sK
sM:
	if uint32(rI) <= uint32(rH) {
		CU = kk
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(rG)+4)) = ahv
	*(*int32)(unsafe.Add(a, uint32(rG))) = aY2
	CU = kk
	rG = rG + 8
	rH = rI
	goto bM
eD:
	goto sM
sD:
	*(*int32)(unsafe.Add(a, uint32(aY8))) = ag
	goto sE
sF:
	aY9 = a5
	goto sG
sN:
	cjV = int32(*(*uint8)(unsafe.Add(a, uint32(c2+aM))))
	cjW = int32(*(*uint8)(unsafe.Add(a, uint32(ahC))))
	if uint32(cjW) < uint32(cjV) {
		goto sO
	}
	if ahw == 0 {
		goto sP
	}
sQ:
	aZm = dL & PE << 1
	aZn = CW
	aZo = PF
	aZp = c2
	aZq = aZm
	aZr = aZm
sR:
	cjX = *(*int32)(unsafe.Add(a, uint32(kl+aZr<<2)))
	CW = aZn
	fN = CY
	rJ = CZ
	PF = aZo
	dL = cjX
	PG = aZp
	PH = aZq
	ahx = ahx - 1
	goto sH
sI:
	ahy = d + dL&e
	if uint32(PF) < uint32(PG) {
		goto sS
	}
	CX = PG
sT:
	aZd = a5 + ahy
	ahz = CX
	ahA = CX << 5
	PI = 0
sU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZe = PI + (ahy + CX)
	if uint32(aZd-4) < uint32(aZe) {
		goto eE
	}
	cjP = *(*int32)(unsafe.Add(a, uint32(aZe)))
	cjQ = *(*int32)(unsafe.Add(a, uint32(PI+(CX+aM))))
	if cjP != cjQ {
		goto eE
	}
	aZf = 4
	ahz = ahz + aZf
	ahA = ahA + 128
	PI = PI + aZf
	goto sU
sS:
	CX = PF
	goto sT
sV:
	c2 = ahz
	ahB = ahA
sW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ahC = c2 + ahy
	if uint32(aZd) <= uint32(ahC) {
		goto eF
	}
	cjR = int32(*(*uint8)(unsafe.Add(a, uint32(c2+aM))))
	cjS = int32(*(*uint8)(unsafe.Add(a, uint32(ahC))))
	if cjR != cjS {
		goto eF
	}
	c2 = c2 + 1
	ahB = ahB + 32
	goto sW
eE:
	goto sV
sX:
	if fN == 0 {
		goto sY
	}
	if uint32(c2) <= uint32(rJ) {
		CY = fN
		CZ = rJ
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = ahB
	*(*int32)(unsafe.Add(a, uint32(fN))) = aZb
	CY = fN + 8
	CZ = c2
eG:
	if uint32(c2) < uint32(aY9) {
		goto sN
	}
	if uint32(a5) < 128 {
		C1 = CY
		PK = CZ
		goto bL
	}
	aZg = kl + dL&PE<<3
	cjT = *(*int32)(unsafe.Add(a, uint32(aZg)))
	*(*int32)(unsafe.Add(a, uint32(kl+CW<<2))) = cjT
	cjU = *(*int32)(unsafe.Add(a, uint32(aZg)+4))
	aZh = cjU
	aZi = CY
	aZj = CZ
	goto sJ
eF:
	goto sX
sY:
	CY = 0
	CZ = rJ
	goto eG
sO:
	if ahw == 0 {
		goto sZ
	}
s0:
	aZk = 1
	aZl = dL&PE<<(uint(aZk)%32) | aZk
	aZn = aZl
	aZo = c2
	aZp = PG
	aZq = PH
	aZr = aZl
	goto sR
sZ:
	*(*int32)(unsafe.Add(a, uint32(kl+CW<<2))) = dL
	goto s0
sP:
	*(*int32)(unsafe.Add(a, uint32(kl+PH<<2))) = dL
	goto sQ
s1:
	m.G0 = kh + 400
	goto r8
s2:
	*(*int32)(unsafe.Add(a, uint32(C0+12))) = -1
	PJ = ahD
	ahE = 0
s3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if PJ != 0 {
		goto s4
	}
	goto s1
ev:
	goto s2
s4:
	aZs = 4
	aZt = aL + PJ<<(uint(aZs)%32)
	cj3 = *(*int32)(unsafe.Add(a, uint32(aZt)+8))
	cj4 = *(*int32)(unsafe.Add(a, uint32(aZt)))
	aZu = cj3&134217727 + cj4&33554431
	aZv = PJ - aZu
	*(*int32)(unsafe.Add(a, uint32(aL+aZv<<(uint(aZs)%32))+12)) = aZu
	PJ = aZv
	ahE = ahE + 1
	goto s3
sc:
	*(*int32)(unsafe.Add(a, uint32(kh+240+PL))) = 268435455
	PL = PL + 4
	goto sb
ex:
	ahN = (aZJ - PC) >> 3
	aZK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aZK != 0 {
		goto s5
	}
	PU = ahN
s6:
	if PU == 0 {
		goto s7
	}
	a0k = ki + PU<<3
	ckx = *(*int32)(unsafe.Add(a, uint32(a0k-4)))
	if uint32(int32(uint32(ckx)>>5)) <= uint32(aho) {
		PV = PU
		goto eH
	}
	c6E = *(*int64)(unsafe.Add(a, uint32(a0k-8)))
	*(*int64)(unsafe.Add(a, uint32(ki))) = c6E
	PV = 1
eH:
	m.StepsLeft = b - 1
	a0l = Fn1665(m, o, i, kj, d, e, l0, rF, c, PV, ki, rE, kh+12, aL)
	a = m.M
	b = m.StepsLeft
	if 16384 <= uint32(a0l) {
		goto s8
	}
	De = 0
s9:
	if PV == 1 {
		goto ta
	}
	PW = De
tb:
	if uint32(PW) < 2 {
		aij = kj
		goto cL
	}
	a0o = ag + 1
	a0p = ag + PW
	if uint32(a0p) < uint32(aYQ) {
		goto tc
	}
	PX = aYQ
td:
	if uint32(PX) < uint32(ag - -64) {
		goto te
	}
	PY = PX - 63
tf:
	if uint32(PY) < uint32(ag+513) {
		goto eI
	}
	fO = a0o
tg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(PY) <= uint32(fO) {
		goto eI
	}
	ckz = *(*int32)(unsafe.Add(a, uint32(f)+52))
	PZ = d + fO&e
	ckA = *(*int32)(unsafe.Add(a, uint32(PZ)))
	a0q = ckz + int32(uint32(ckA*506832829)>>13)&524284
	ckB = *(*int32)(unsafe.Add(a, uint32(a0q)))
	*(*int32)(unsafe.Add(a, uint32(a0q))) = fO
	P0 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	a0r = 1
	a0s = fO & P0 << (uint(a0r) % 32)
	kq = *(*int32)(unsafe.Add(a, uint32(f)+60))
	a0t = 0
	fP = ckB
	P1 = a0t
	P2 = a0s | a0r
	P3 = a0t
	Df = a0s
	ahZ = 64
th:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ahZ != 0 {
		goto ti
	}
	a0u = 1
tj:
	if a0u != 0 {
		goto tk
	}
	P4 = d + fP&e
	if uint32(P1) < uint32(P3) {
		goto tl
	}
	P5 = P3
tm:
	ah0 = P5
	P6 = 0
tn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0w = P6 + (P4 + P5)
	if uint32(P4+124) < uint32(a0w) {
		goto eJ
	}
	ckC = *(*int32)(unsafe.Add(a, uint32(a0w)))
	ckD = *(*int32)(unsafe.Add(a, uint32(P6+(P5+PZ))))
	if ckC != ckD {
		goto eJ
	}
	a0x = 4
	ah0 = ah0 + a0x
	P6 = P6 + a0x
	goto tn
sd:
	rK = aZw
	goto se
sf:
	cj7 = *(*int32)(unsafe.Add(a, uint32(PM)+76))
	aZz = cj7
	goto sg
si:
	*(*int32)(unsafe.Add(a, uint32(PN+C2))) = 268435455
	PN = PN + 4
	goto sh
sk:
	ahH = *(*int32)(unsafe.Add(a, uint32(C3+C2)))
	if ahH != 268435455 {
		goto to
	}
tp:
	C3 = C3 + 4
	goto sj
to:
	aZA = ahF + C3
	aZB = *(*int32)(unsafe.Add(a, uint32(aZA)))
	cj9 = *(*int32)(unsafe.Add(a, uint32(CT)+4))
	cka = *(*int32)(unsafe.Add(a, uint32(CT)))
	ckb = int32(*(*uint8)(unsafe.Add(a, uint32(cka+ahH&31))))
	aZC = cj9*(int32(1)<<(uint(ckb)%32)&134217726)<<5 + ahH
	if uint32(aZB) < uint32(aZC) {
		goto tq
	}
	aZD = aZC
tr:
	*(*int32)(unsafe.Add(a, uint32(aZA))) = aZD
	goto tp
tq:
	aZD = aZB
	goto tr
sl:
	aZF = aZE
	goto sm
so:
	aZI = aZH
	goto sp
s5:
	ckd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cke = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aZL = 0
	ahO = 3
	PP = aZL
	C4 = aZL
ts:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if PP == aZK {
		ahV = C4
		goto eK
	}
	rL = 2
	aZM = PP << (uint(rL) % 32)
	kn = *(*int32)(unsafe.Add(a, uint32(l0+84+aZM)))
	aZN = kn + 24
	PQ = 1
	aZO = *(*int32)(unsafe.Add(a, uint32(kn)+20))
	aZP = aZN + PQ<<(uint(aZO)%32)<<(uint(rL)%32)
	c6z = *(*int64)(unsafe.Add(a, uint32(aM)))
	aZQ = 64
	ckf = *(*int32)(unsafe.Add(a, uint32(kn)+12))
	aZR = *(*int32)(unsafe.Add(a, uint32(kn)+16))
	aZS = base.I32_wrap_i64(int64(uint64(c6z&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(aZQ-ckf))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(aZQ-aZR)) % 64)))
	aZT = int32(*(*uint16)(unsafe.Add(a, uint32(aZP+aZS<<(uint(PQ)%32)))))
	aZU = aZP + PQ<<(uint(aZR)%32)<<(uint(PQ)%32)
	ckg = *(*int32)(unsafe.Add(a, uint32(aZN+int32(base.Ui32(int32(-1))>>(uint(32-aZO)%32))&aZS<<(uint(rL)%32))))
	ckh = *(*int32)(unsafe.Add(a, uint32(kn)+4))
	aZV = aZU + ckh<<(uint(rL)%32)
	cki = *(*int32)(unsafe.Add(a, uint32(kn)))
	if cki != -558043680 {
		goto tt
	}
	aZW = aZV
tu:
	aZX = 64 - C4
	ckk = *(*int32)(unsafe.Add(a, uint32(aZM+(l0+212))))
	ckl = *(*int32)(unsafe.Add(a, uint32(kn)+8))
	C5 = ahO
	ahP = 0
	PR = ahn + C4<<3
	aZY = base.B2i32(aZT == 65535)
	aZZ = aZU + ckg<<(uint(rL)%32) + aZT<<(uint(rL)%32)
tv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ0 = C5 + aYX
	C6 = aZY
	rM = aZZ
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C6 != 0 {
		aZ9 = ahP
		goto eL
	}
	aZ1 = *(*int32)(unsafe.Add(a, uint32(rM)))
	C7 = rM + 4
	C8 = aZ1 & -2147483648
	ahQ = aZ1 & 2147483647
	aZ2 = ckd + ahq - (ckk + ahQ)
	if base.B2i32(uint32(e) < uint32(aZ0))|base.B2i32(uint32(cke) < uint32(aZ2)) != 0 {
		C6 = C8
		rM = C7
		goto bN
	}
	aZ3 = ckl - ahQ
	if uint32(aZ3) < uint32(a5) {
		goto tw
	}
	ahR = a5
tx:
	if uint32(ahR) <= uint32(C5) {
		C6 = C8
		rM = C7
		goto bN
	}
	ckm = int32(*(*uint8)(unsafe.Add(a, uint32(d+aZ0))))
	ahS = ahQ + aZW
	ckn = int32(*(*uint8)(unsafe.Add(a, uint32(ahS+C5))))
	if ckm != ckn {
		C6 = C8
		rM = C7
		goto bN
	}
	aZ4 = ahR + aM
	aZ5 = 0
	C9 = aZ5
	ahT = aZ5
ty:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ6 = C9 + aM
	if uint32(aZ4-4) < uint32(aZ6) {
		goto eM
	}
	cko = *(*int32)(unsafe.Add(a, uint32(aZ6)))
	ckp = *(*int32)(unsafe.Add(a, uint32(C9+ahS)))
	if cko != ckp {
		goto eM
	}
	C9 = C9 + 4
	ahT = ahT + 128
	goto ty
tz:
	Db = ki
	ko = ahn
	Dc = ahV
	kp = PC
	Dd = ahN
tA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Dd != 0 {
		goto tB
	}
	a0b = 0
tC:
	if a0b != 0 {
		goto tD
	}
	ahW = Dc
	PS = 0
tE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0j = Db + PS
	if ahW != 0 {
		goto tF
	}
	PT = 0
	ahX = Dd
tG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ahX != 0 {
		goto tH
	}
	PU = ahN + ahV
	goto s6
eK:
	goto tz
tt:
	ckj = *(*int32)(unsafe.Add(a, uint32(aZV)))
	aZW = ckj
	goto tu
eL:
	Da = C4 + aZ9
	if Da != 0 {
		goto tI
	}
	a0a = ahO
tJ:
	ahO = a0a
	PP = PP + 1
	C4 = Da
	goto ts
tK:
	aZ9 = aZX
	goto eL
tL:
	*(*int32)(unsafe.Add(a, uint32(PR)+4)) = ahU
	*(*int32)(unsafe.Add(a, uint32(PR))) = aZ2
	aZ8 = ahP + 1
	if aZ8 != aZX {
		C5 = rN
		ahP = aZ8
		PR = PR + 8
		aZY = C8
		aZZ = C7
		goto tv
	}
	goto tK
tw:
	ahR = aZ3
	goto tx
tM:
	rN = C9
	ahU = ahT
tN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ7 = rN + aM
	if uint32(aZ4) <= uint32(aZ7) {
		goto eN
	}
	ckq = int32(*(*uint8)(unsafe.Add(a, uint32(rN+ahS))))
	ckr = int32(*(*uint8)(unsafe.Add(a, uint32(aZ7))))
	if ckq != ckr {
		goto eN
	}
	rN = rN + 1
	ahU = ahU + 32
	goto tN
eM:
	goto tM
tO:
	if uint32(rN) <= uint32(C5) {
		C6 = C8
		rM = C7
		goto bN
	}
	goto tL
eN:
	goto tO
tI:
	if Da == 64 {
		ahV = Da
		goto eK
	}
	cks = *(*int32)(unsafe.Add(a, uint32(ahn+Da<<3-4)))
	a0a = int32(uint32(cks) >> 5)
	goto tJ
tB:
	a0b = Dc
	goto tC
tD:
	ckt = *(*int32)(unsafe.Add(a, uint32(ko)+4))
	a0c = 5
	a0d = int32(uint32(ckt) >> (uint(a0c) % 32))
	cku = *(*int32)(unsafe.Add(a, uint32(kp)+4))
	a0e = int32(uint32(cku) >> (uint(a0c) % 32))
	if uint32(a0e) <= uint32(a0d) {
		goto tP
	}
tQ:
	c6A = *(*int64)(unsafe.Add(a, uint32(ko)))
	*(*int64)(unsafe.Add(a, uint32(Db))) = c6A
	a0f = ko + 8
	a0g = Dc - 1
	a0h = kp
	a0i = Dd
tR:
	Db = Db + 8
	ko = a0f
	Dc = a0g
	kp = a0h
	Dd = a0i
	goto tA
eO:
	c6B = *(*int64)(unsafe.Add(a, uint32(kp)))
	*(*int64)(unsafe.Add(a, uint32(Db))) = c6B
	a0f = ko
	a0g = Dc
	a0h = kp + 8
	a0i = Dd - 1
	goto tR
tP:
	if a0d != a0e {
		goto eO
	}
	ckv = *(*int32)(unsafe.Add(a, uint32(ko)))
	ckw = *(*int32)(unsafe.Add(a, uint32(kp)))
	if uint32(ckw) <= uint32(ckv) {
		goto eO
	}
	goto tQ
tF:
	c6C = *(*int64)(unsafe.Add(a, uint32(ko+PS)))
	*(*int64)(unsafe.Add(a, uint32(a0j))) = c6C
	ahW = ahW - 1
	PS = PS + 8
	goto tE
tH:
	c6D = *(*int64)(unsafe.Add(a, uint32(PT+kp)))
	*(*int64)(unsafe.Add(a, uint32(PT+a0j))) = c6D
	PT = PT + 8
	ahX = ahX - 1
	goto tG
s7:
	PV = 0
	goto eH
s8:
	De = a0l
	goto s9
ta:
	cky = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	ahY = int32(uint32(cky) >> 5)
	if uint32(De) < uint32(ahY) {
		goto tS
	}
	a0m = De
tT:
	if uint32(aho) < uint32(ahY) {
		goto tU
	}
	a0n = De
tV:
	PW = a0n
	goto tb
tS:
	a0m = ahY
	goto tT
tU:
	a0n = a0m
	goto tV
cL:
	kj = aij + 1
	goto r5
eI:
	fR = PY
tW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(PX) <= uint32(fR) {
		goto tX
	}
	ckV = *(*int32)(unsafe.Add(a, uint32(f)+52))
	Qc = d + fR&e
	ckW = *(*int32)(unsafe.Add(a, uint32(Qc)))
	a0U = ckV + int32(uint32(ckW*506832829)>>13)&524284
	ckX = *(*int32)(unsafe.Add(a, uint32(a0U)))
	*(*int32)(unsafe.Add(a, uint32(a0U))) = fR
	Qd = *(*int32)(unsafe.Add(a, uint32(f)+48))
	a0V = 1
	a0W = fR & Qd << (uint(a0V) % 32)
	ks = *(*int32)(unsafe.Add(a, uint32(f)+60))
	a0X = 0
	fT = ckX
	Qe = a0X
	Qf = a0X
	Dj = a0W
	Qg = a0W | a0V
	aif = 64
tY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aif != 0 {
		goto tZ
	}
	a0Y = 1
t0:
	if a0Y != 0 {
		goto t1
	}
	Qh = d + fT&e
	if uint32(Qe) < uint32(Qf) {
		goto t2
	}
	Qi = Qf
t3:
	aig = Qi
	Qj = 0
t4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a00 = Qj + (Qh + Qi)
	if uint32(Qh+124) < uint32(a00) {
		goto eP
	}
	ckY = *(*int32)(unsafe.Add(a, uint32(a00)))
	ckZ = *(*int32)(unsafe.Add(a, uint32(Qj+(Qi+Qc))))
	if ckY != ckZ {
		goto eP
	}
	a01 = 4
	aig = aig + a01
	Qj = Qj + a01
	goto t4
tc:
	PX = a0p
	goto td
te:
	PY = a0o
	goto tf
t5:
	ah2 = fP & P0 << 1
	ckI = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+PZ))))
	ckJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah1))))
	if uint32(ckJ) < uint32(ckI) {
		goto t6
	}
	*(*int32)(unsafe.Add(a, uint32(kq+P2<<2))) = fP
	a0B = P1
	a0C = ah2
	a0D = fQ
	a0E = ah2
	a0F = Df
t7:
	ckK = *(*int32)(unsafe.Add(a, uint32(kq+a0E<<2)))
	fP = ckK
	P1 = a0B
	P2 = a0C
	P3 = a0D
	Df = a0F
	ahZ = ahZ - 1
	goto th
eQ:
	*(*int32)(unsafe.Add(a, uint32(kq+P2<<2))) = a0z
	fO = fO + 8
	goto tg
ti:
	a0u = base.B2i32(fP == fO) | base.B2i32(uint32(P0-15) < uint32(fO-fP))
	goto tj
tk:
	a0v = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(kq+Df<<2))) = a0v
	a0z = a0v
	goto eQ
tl:
	P5 = P1
	goto tm
t8:
	fQ = ah0
t9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah1 = fQ + P4
	if uint32(P4+128) <= uint32(ah1) {
		goto eR
	}
	ckE = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+PZ))))
	ckF = int32(*(*uint8)(unsafe.Add(a, uint32(ah1))))
	if ckE != ckF {
		goto eR
	}
	fQ = fQ + 1
	goto t9
eJ:
	goto t8
ua:
	if uint32(fQ) < 128 {
		goto t5
	}
	a0y = kq + fP&P0<<3
	ckG = *(*int32)(unsafe.Add(a, uint32(a0y)))
	*(*int32)(unsafe.Add(a, uint32(kq+Df<<2))) = ckG
	ckH = *(*int32)(unsafe.Add(a, uint32(a0y)+4))
	a0z = ckH
	goto eQ
eR:
	goto ua
t6:
	*(*int32)(unsafe.Add(a, uint32(kq+Df<<2))) = fP
	a0A = ah2 | 1
	a0B = fQ
	a0C = P2
	a0D = P3
	a0E = a0A
	a0F = a0A
	goto t7
ub:
	aij = Dg + 1
	goto cL
tX:
	ah3 = PW - 1
	Dg = kj
uc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah3 == 0 {
		aij = Dg
		goto cL
	}
	if uint32(o) <= uint32(Dg+4) {
		goto ub
	}
	fS = Dg + 1
	Dh = kh + 12
	a0G = 0
	ah4 = m.G0
	kr = ah4 + -64
	Di = aL + fS<<4
	aS0 = *(*float32)(unsafe.Add(a, uint32(Di)+12))
	if fS == a0G {
		P7 = a0G
		goto eS
	}
	a0H = *(*int32)(unsafe.Add(a, uint32(Di)+8))
	ah5 = *(*int32)(unsafe.Add(a, uint32(Di)+4))
	ckL = *(*int32)(unsafe.Add(a, uint32(Di)))
	a0I = ckL & 33554431
	if base.B2i32(uint32(rF+ahm) < uint32(ah5))|base.B2i32(uint32(i+aYL+fS+ahm) < uint32(ah5+a0I)) == 0 {
		goto ud
	}
ue:
	ckM = *(*int32)(unsafe.Add(a, uint32(aL+(fS-(a0I+a0H&134217727))<<4)+12))
	P7 = ckM
eS:
	*(*int32)(unsafe.Add(a, uint32(Di)+12)) = P7
	a0L = *(*int32)(unsafe.Add(a, uint32(rE)+2824))
	dbk = *(*float32)(unsafe.Add(a, uint32(a0L+fS<<2)))
	dbl = *(*float32)(unsafe.Add(a, uint32(a0L)))
	ce5 = base.F32_sub(dbk, dbl)
	if base.F32_le(aS0, ce5) == 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(kr)+4)) = fS
	*(*float32)(unsafe.Add(a, uint32(kr)+28)) = aS0
	*(*float32)(unsafe.Add(a, uint32(kr)+24)) = base.F32_sub(aS0, ce5)
	P8 = 4
	ah6 = 0
	P9 = P7
uf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0M = 0
	if base.B2i32(P9 == a0M)|base.B2i32(3 < uint32(ah6)) == a0M {
		goto ug
	}
	Qa = P8
	ah9 = c
uh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Qa != 20 {
		goto ui
	}
	a0O = *(*int32)(unsafe.Add(a, uint32(Dh)+224))
	aia = 1
	aib = a0O + aia
	*(*int32)(unsafe.Add(a, uint32(Dh)+224)) = aib
	a0P = (a0O ^ -1) & 7
	Qb = Dh + a0P*28
	c6F = *(*int64)(unsafe.Add(a, uint32(kr)+4))
	*(*int64)(unsafe.Add(a, uint32(Qb))) = c6F
	c6G = *(*int64)(unsafe.Add(a, uint32(kr)+12))
	*(*int64)(unsafe.Add(a, uint32(Qb)+8)) = c6G
	c6H = *(*int64)(unsafe.Add(a, uint32(kr)+20))
	*(*int64)(unsafe.Add(a, uint32(Qb)+16)) = c6H
	ckS = *(*int32)(unsafe.Add(a, uint32(kr)+28))
	*(*int32)(unsafe.Add(a, uint32(Qb)+24)) = ckS
	if uint32(aib) <= uint32(aia) {
		goto uj
	}
	aic = aib
uk:
	if 8 <= uint32(aic) {
		goto ul
	}
	a0Q = aic
um:
	aid = a0P
	aie = a0Q - 1
un:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aie == 0 {
		goto eT
	}
	a0R = 7
	a0S = 28
	dM = Dh + aid&a0R*a0S
	dbm = *(*float32)(unsafe.Add(a, uint32(dM)+20))
	a0T = aid + 1
	dN = Dh + a0T&a0R*a0S
	dbn = *(*float32)(unsafe.Add(a, uint32(dN)+20))
	if base.F32_gt(dbm, dbn) != 0 {
		goto uo
	}
up:
	aid = a0T
	aie = aie - 1
	goto un
uq:
	ah3 = ah3 - 1
	Dg = fS
	goto uc
ud:
	a0J = int32(uint32(a0H) >> 27)
	if a0J != 0 {
		goto ur
	}
	a0K = ah5 + 15
us:
	if a0K != 0 {
		P7 = fS
		goto eS
	}
	goto ue
ur:
	a0K = a0J - 1
	goto us
eT:
	goto uq
ug:
	ah7 = 4
	ah8 = aL + P9<<(uint(ah7)%32)
	ckN = *(*int32)(unsafe.Add(a, uint32(ah8)+4))
	*(*int32)(unsafe.Add(a, uint32(ah4+-60+P8))) = ckN
	ckO = *(*int32)(unsafe.Add(a, uint32(ah8)+8))
	ckP = *(*int32)(unsafe.Add(a, uint32(ah8)))
	ckQ = *(*int32)(unsafe.Add(a, uint32(aL+(P9-(ckO&134217727+ckP&33554431))<<(uint(ah7)%32))+12))
	P8 = P8 + ah7
	ah6 = ah6 + 1
	P9 = ckQ
	goto uf
ui:
	a0N = 4
	ckR = *(*int32)(unsafe.Add(a, uint32(ah9)))
	*(*int32)(unsafe.Add(a, uint32(ah4+-60+Qa))) = ckR
	Qa = Qa + a0N
	ah9 = ah9 + a0N
	goto uh
uj:
	aic = aia
	goto uk
ul:
	a0Q = 8
	goto um
uo:
	ckT = *(*int32)(unsafe.Add(a, uint32(dM)+24))
	ckU = *(*int32)(unsafe.Add(a, uint32(dN)+24))
	*(*int32)(unsafe.Add(a, uint32(dM)+24)) = ckU
	c6I = *(*int64)(unsafe.Add(a, uint32(dM)+16))
	c6J = *(*int64)(unsafe.Add(a, uint32(dN)+16))
	*(*int64)(unsafe.Add(a, uint32(dM)+16)) = c6J
	c6K = *(*int64)(unsafe.Add(a, uint32(dM)+8))
	c6L = *(*int64)(unsafe.Add(a, uint32(dN)+8))
	*(*int64)(unsafe.Add(a, uint32(dM)+8)) = c6L
	c6M = *(*int64)(unsafe.Add(a, uint32(dM)))
	c6N = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = c6N
	*(*int64)(unsafe.Add(a, uint32(dN))) = c6M
	*(*int32)(unsafe.Add(a, uint32(dN)+24)) = ckT
	*(*int64)(unsafe.Add(a, uint32(dN)+16)) = c6I
	*(*int64)(unsafe.Add(a, uint32(dN)+8)) = c6K
	goto up
ut:
	aii = fT & Qd << 1
	ck4 = int32(*(*uint8)(unsafe.Add(a, uint32(fU+Qc))))
	ck5 = int32(*(*uint8)(unsafe.Add(a, uint32(aih))))
	if uint32(ck5) < uint32(ck4) {
		goto uu
	}
	*(*int32)(unsafe.Add(a, uint32(ks+Qg<<2))) = fT
	a05 = Qe
	a06 = fU
	a07 = Dj
	a08 = aii
	a09 = aii
uv:
	ck6 = *(*int32)(unsafe.Add(a, uint32(ks+a08<<2)))
	fT = ck6
	Qe = a05
	Qf = a06
	Dj = a07
	Qg = a09
	aif = aif - 1
	goto tY
eU:
	*(*int32)(unsafe.Add(a, uint32(ks+Qg<<2))) = a03
	fR = fR + 1
	goto tW
tZ:
	a0Y = base.B2i32(fT == fR) | base.B2i32(uint32(Qd-15) < uint32(fR-fT))
	goto t0
t1:
	a0Z = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(ks+Dj<<2))) = a0Z
	a03 = a0Z
	goto eU
t2:
	Qi = Qe
	goto t3
uw:
	fU = aig
ux:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aih = fU + Qh
	if uint32(Qh+128) <= uint32(aih) {
		goto eV
	}
	ck0 = int32(*(*uint8)(unsafe.Add(a, uint32(fU+Qc))))
	ck1 = int32(*(*uint8)(unsafe.Add(a, uint32(aih))))
	if ck0 != ck1 {
		goto eV
	}
	fU = fU + 1
	goto ux
eP:
	goto uw
uy:
	if uint32(fU) < 128 {
		goto ut
	}
	a02 = ks + fT&Qd<<3
	ck2 = *(*int32)(unsafe.Add(a, uint32(a02)))
	*(*int32)(unsafe.Add(a, uint32(ks+Dj<<2))) = ck2
	ck3 = *(*int32)(unsafe.Add(a, uint32(a02)+4))
	a03 = ck3
	goto eU
eV:
	goto uy
uu:
	*(*int32)(unsafe.Add(a, uint32(ks+Dj<<2))) = fT
	a04 = aii | 1
	a05 = fU
	a06 = Qf
	a07 = a04
	a08 = a04
	a09 = Qg
	goto uv
sa:
	a1c = 4
	Ql = aL + Qk<<(uint(a1c)%32) + aik<<(uint(a1c)%32)
	aim = *(*int32)(unsafe.Add(a, uint32(Ql)))
	ain = aim & 33554431
	a1d = *(*int32)(unsafe.Add(a, uint32(Ql)+8))
	aio = a1d & 134217727
	a1e = Qk + aio
	clc = *(*int32)(unsafe.Add(a, uint32(Ql)+12))
	if ail == 0 {
		goto uz
	}
	cy = aio
uA:
	*(*int32)(unsafe.Add(a, uint32(kt))) = cy
	a1f = 25
	ku = ain - int32(uint32(aim)>>(uint(a1f)%32)) + 9
	*(*int32)(unsafe.Add(a, uint32(kt+4))) = (ku-aim)<<(uint(a1f)%32) | ain
	a1g = int32(uint32(a1d) >> 27)
	aip = *(*int32)(unsafe.Add(a, uint32(Ql)+4))
	if a1g != 0 {
		goto uB
	}
	Dk = aip + 15
uC:
	a1h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a1i = a1h + 16
	if uint32(a1i) <= uint32(Dk) {
		goto uD
	}
	air = Dk
	a1n = 0
uE:
	a1o = a1e + (ck8 + i)
	*(*int32)(unsafe.Add(a, uint32(kt+8))) = a1n
	*(*uint16)(unsafe.Add(a, uint32(kt+14))) = uint16(air)
	if uint32(a1o) < uint32(a1b) {
		goto uF
	}
	a1p = a1b
uG:
	if uint32(cy) <= 5 {
		kv = cy
		goto bO
	}
	if uint32(cy) <= 129 {
		goto uH
	}
	if uint32(cy) <= 2113 {
		kv = base.I32_clz(cy-66) ^ 31 + 10
		goto bO
	}
	if uint32(cy) < 6210 {
		kv = 21
		goto bO
	}
	if uint32(cy) < 22594 {
		goto uI
	}
	a1u = 23
uJ:
	kv = a1u
bO:
	if uint32(ku) <= 9 {
		kw = ku - 2
		goto cM
	}
	if uint32(ku) <= 133 {
		goto uK
	}
	if 2117 < uint32(ku) {
		kw = 23
		goto cM
	}
	kw = base.I32_clz(ku-70) ^ 31 + 12
cM:
	if air&1023|base.B2i32(7 < uint32(kv&65535))|base.B2i32(15 < uint32(kw&65535)) == 0 {
		goto uL
	}
	a1y = 65528
	ais = 3
	a1z = int32(uint32(kv&a1y)>>(uint(ais)%32))*ais + int32(uint32(kw&a1y)>>(uint(ais)%32))
	a1A = a1z<<6 + int32(base.Ui32(int32(5377344))>>(uint(a1z<<1)%32))&192 - -64
uM:
	cle = a1A | (kw&7 | kv<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(kt+12))) = uint16(cle)
	a1B = 0
	if base.B2i32(Dk == a1B)|base.B2i32(uint32(a1p+cla) < uint32(aip)) == a1B {
		goto uN
	}
uO:
	clg = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = clg + cy
	Qk = ain + a1e
	kt = kt + 16
	aik = clc
	ail = ail - 1
	goto r9
uz:
	cld = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	cy = aio + cld
	goto uA
uB:
	Dk = a1g - 1
	goto uC
uD:
	Qm = 1
	Dl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a1j = 2
	Qn = int32(int64(Dk-a1h)+int64(Qm<<(uint(Dl+a1j)%32))) - 16
	aiq = base.I32_clz(Qn) ^ 31 - Qm
	a1k = int32(uint32(Qn)>>(uint(aiq)%32)) & Qm
	a1l = -1
	a1m = aiq - Dl
	air = int32(int64(Qn&int32(int64(a1l<<(uint(Dl)%32))^int64(a1l))+a1i)+int64((a1m<<(uint(Qm)%32)|a1k+65534)<<(uint(Dl)%32))) | a1m<<10
	a1n = int32(uint32(Qn-(a1k|a1j)<<(uint(aiq)%32)) >> (uint(Dl) % 32))
	goto uE
uF:
	a1p = a1o
	goto uG
uH:
	a1q = 2
	a1r = cy - a1q
	a1s = 1
	a1t = base.I32_clz(a1r) ^ 31 - a1s
	kv = a1t<<(uint(a1s)%32) + int32(uint32(a1r)>>(uint(a1t)%32)) + a1q
	goto bO
uI:
	a1u = 22
	goto uJ
uK:
	a1v = ku - 6
	a1w = 1
	a1x = base.I32_clz(a1v) ^ 31 - a1w
	kw = a1x<<(uint(a1w)%32) + int32(uint32(a1v)>>(uint(a1x)%32)) + 4
	goto cM
uL:
	a1A = kw << 3 & 64
	goto uM
uN:
	clf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = clf
	c6O = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c6O
	*(*int32)(unsafe.Add(a, uint32(c))) = aip
	goto uO
uP:
	aiv = aiu
	Dm = a1C
	aiw = i + o - 127
	goto rK
rI:
	aiu = o << 2
	m.StepsLeft = b - 1
	a1C = Fn1742(m, g, aiu)
	a = m.M
	b = m.StepsLeft
	clm = m.ExcPending
	if clm != 0 {
		goto a
	}
	if 128 <= uint32(o) {
		goto uP
	}
	a1D = aiu
	a1E = a1C
	goto rJ
rL:
	m.StepsLeft = b - 1
	clo = Fn1742(m, g, o<<5)
	a = m.M
	b = m.StepsLeft
	clp = m.ExcPending
	if clp != 0 {
		goto a
	}
	a1F = clo
	goto rM
rN:
	aix = 256
	goto rO
bP:
	QV = 0
uQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if QV != 152 {
		goto uR
	}
	a3s = 4
	a3t = QU + 1
	if uint32(a3t) <= uint32(a3s) {
		goto uS
	}
	rW = a3t
uT:
	ajN = cz + 16
	cmM = m.G0
	DI = cmM - 160
	m.G0 = DI
	m.StepsLeft = b - 1
	ajO = Fn1756(m, Do, aN, rW, a6, ajN)
	a = m.M
	b = m.StepsLeft
	QW = *(*int32)(unsafe.Add(a, uint32(Do)+68))
	if QW == 0 {
		ajQ = ajO
		goto eW
	}
	cmN = int32(*(*uint8)(unsafe.Add(a, uint32(QW)+4)))
	if uint32(cmN) < 2 {
		ajQ = ajO
		goto eW
	}
	a3u = *(*int32)(unsafe.Add(a, uint32(QW)+72))
	if Do == a3u {
		goto uU
	}
	a3v = a3u
uV:
	QX = 0
uW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if QX != 152 {
		goto uX
	}
	m.StepsLeft = b - 1
	cmP = Fn1756(m, a3v, aN, rW, a6, DI)
	a = m.M
	b = m.StepsLeft
	DJ = 0
uY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if DJ != 152 {
		goto uZ
	}
	ajQ = cmP | ajO
eW:
	m.G0 = DI + 160
	if ajQ == 0 {
		a3F = DH
		goto eX
	}
	a3A = 37
	if uint32(a3A) <= uint32(a6) {
		goto u0
	}
	a3B = a6
u1:
	QY = rW
	ajR = rW<<2 + ajN
	ajS = rW << 5
	kG = DH
u2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a3B) < uint32(QY) {
		a3F = kG
		goto eX
	}
	ajT = *(*int32)(unsafe.Add(a, uint32(ajR)))
	if 268435454 < uint32(ajT) {
		ajU = kG
		goto eY
	}
	a3C = aiE + (aiy + 1) + int32(uint32(ajT)>>5)
	cmT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(cmT) < uint32(a3C) {
		ajU = kG
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(kG))) = a3C
	a3D = ajT & 31
	if QY != a3D {
		goto u3
	}
	a3E = 0
u4:
	*(*int32)(unsafe.Add(a, uint32(kG)+4)) = a3E + ajS
	ajU = kG + 8
eY:
	QY = QY + 1
	ajR = ajR + 4
	ajS = ajS + 32
	kG = ajU
	goto u2
rQ:
	ah = i + fV
	a1G = ah + cll
	clr = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if clr != 0 {
		goto u5
	}
	a1J = 0
u6:
	aiC = rO + (aix | 128)
	if uint32(kx) < uint32(aiC) {
		goto u7
	}
	a1N = kx
	Qp = ky
u8:
	if uint32(ah) < uint32(Qo) {
		goto u9
	}
	aiD = Qo
va:
	if uint32(a1G) < uint32(Qo) {
		goto vb
	}
	aiE = Qo
vc:
	cly = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cly == 11 {
		goto vd
	}
	a1O = 16
ve:
	a1P = ah - a1O
	if uint32(a1P) <= uint32(ah) {
		goto vf
	}
	a1Q = 0
vg:
	a1R = ah & e
	aN = d + a1R
	a6 = o - fV
	a1S = aN + a6
	Do = *(*int32)(unsafe.Add(a, uint32(l0+416+a1J<<2)))
	a1T = 3
	aiF = Qp + rO<<(uint(a1T)%32)
	Qq = aiF + aix<<(uint(a1T)%32)
	rP = 1
	Dp = ah
	rQ = Qq
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = Dp - 1
	if base.B2i32(uint32(kz) <= uint32(a1Q))|base.B2i32(2 < uint32(rP)) != 0 {
		goto eZ
	}
	a1U = ah - kz
	if uint32(aiD) < uint32(a1U) {
		goto eZ
	}
	clz = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	Qr = d + kz&e
	clA = int32(*(*uint8)(unsafe.Add(a, uint32(Qr))))
	if clz != clA {
		Dp = kz
		goto bQ
	}
	a1V = 1
	clB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+a1V))))
	clC = int32(*(*uint8)(unsafe.Add(a, uint32(Qr+a1V))))
	if clB != clC {
		Dp = kz
		goto bQ
	}
	a1W = 0
	Dq = a1W
	aiG = a1W
vh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1X = Dq + aN
	if uint32(a1S-4) < uint32(a1X) {
		goto e0
	}
	clD = *(*int32)(unsafe.Add(a, uint32(a1X)))
	clE = *(*int32)(unsafe.Add(a, uint32(Dq+Qr)))
	if clD != clE {
		goto e0
	}
	Dq = Dq + 4
	aiG = aiG + 128
	goto vh
u5:
	aiz = 0
	if ah == aiz {
		goto vi
	}
	a1H = 1
	a1I = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ah-a1H)&e))))
	if ah == a1H {
		aiA = aiz
		aiB = a1I
		goto e1
	}
	cls = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ah-2)&e))))
	aiA = cls
	aiB = a1I
e1:
	clt = int32(*(*uint8)(unsafe.Add(a, uint32(aiA+(az+9163440)))))
	clu = int32(*(*uint8)(unsafe.Add(a, uint32(D+aiB&255))))
	clv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+349+(clt|clu)))))
	a1J = clv
	goto u6
vi:
	aiA = aiz
	aiB = 0
	goto e1
u7:
	if kx != 0 {
		goto vj
	}
	a1K = aiC
vk:
	Dn = a1K
vl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Dn) < uint32(aiC) {
		Dn = Dn << 1
		goto vl
	}
	m.StepsLeft = b - 1
	a1L = Fn1742(m, g, Dn<<3)
	a = m.M
	b = m.StepsLeft
	clw = m.ExcPending
	if clw != 0 {
		goto a
	}
	if kx == 0 {
		goto e2
	}
	a1M = kx << 3
	if a1M == 0 {
		goto e2
	}
	base.MemoryCopy(m, a1L, ky, a1M)
e2:
	m.StepsLeft = b - 1
	Fn1743(m, g, ky)
	a = m.M
	b = m.StepsLeft
	clx = m.ExcPending
	if clx != 0 {
		goto a
	}
	a1N = Dn
	Qp = a1L
	goto u8
vj:
	a1K = kx
	goto vk
u9:
	aiD = ah
	goto va
vb:
	aiE = a1G
	goto vc
vd:
	a1O = 64
	goto ve
vf:
	a1Q = a1P
	goto vg
vm:
	if uint32(a6) <= uint32(rP) {
		QU = rP
		DH = rQ
		goto bP
	}
	Qs = *(*int32)(unsafe.Add(a, uint32(f)+48))
	a1Z = Qs & ah << 1
	clH = *(*int32)(unsafe.Add(a, uint32(f)+52))
	clI = *(*int32)(unsafe.Add(a, uint32(aN)))
	a10 = clH + int32(uint32(clI*506832829)>>13)&524284
	clJ = *(*int32)(unsafe.Add(a, uint32(a10)))
	kA = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aiI = base.B2i32(uint32(a6) < 128)
	if aiI == 0 {
		goto vn
	}
vo:
	if uint32(a6) < 128 {
		goto vp
	}
	a11 = 128
vq:
	a12 = 0
	rS = rP
	Qt = a12
	fW = rQ
	Qu = a12
	Dr = a1Z
	dO = clJ
	Qv = a1Z | 1
	aiJ = 64
vr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == dO {
		goto e3
	}
	a13 = ah - dO
	if uint32(aiD) < uint32(a13) {
		goto e3
	}
	if aiJ != 0 {
		goto vs
	}
e3:
	if uint32(a6) < 128 {
		QU = rS
		DH = fW
		goto bP
	}
	a14 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(kA+Dr<<2))) = a14
	a19 = a14
	a2a = rS
	a2b = fW
vt:
	*(*int32)(unsafe.Add(a, uint32(kA+Qv<<2))) = a19
	QU = a2a
	DH = a2b
	goto bP
eZ:
	goto vm
vu:
	rR = Dq
	aiH = aiG
vv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1Y = rR + aN
	if uint32(a1S) <= uint32(a1Y) {
		goto e4
	}
	clF = int32(*(*uint8)(unsafe.Add(a, uint32(rR+Qr))))
	clG = int32(*(*uint8)(unsafe.Add(a, uint32(a1Y))))
	if clF != clG {
		goto e4
	}
	rR = rR + 1
	aiH = aiH + 32
	goto vv
e0:
	goto vu
vw:
	if uint32(rR) <= uint32(rP) {
		Dp = kz
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(rQ)+4)) = aiH
	*(*int32)(unsafe.Add(a, uint32(rQ))) = a1U
	rP = rR
	Dp = kz
	rQ = rQ + 8
	goto bQ
e4:
	goto vw
vn:
	*(*int32)(unsafe.Add(a, uint32(a10))) = ah
	goto vo
vp:
	a11 = a6
	goto vq
vx:
	clQ = int32(*(*uint8)(unsafe.Add(a, uint32(c3+aN))))
	clR = int32(*(*uint8)(unsafe.Add(a, uint32(aiO))))
	if uint32(clR) < uint32(clQ) {
		goto vy
	}
	if aiI == 0 {
		goto vz
	}
vA:
	a2e = dO & Qs << 1
	a2f = Qt
	a2g = c3
	a2h = Dr
	a2i = a2e
	a2j = a2e
vB:
	clS = *(*int32)(unsafe.Add(a, uint32(kA+a2j<<2)))
	rS = Dt
	Qt = a2f
	fW = Du
	Qu = a2g
	Dr = a2h
	dO = clS
	Qv = a2i
	aiJ = aiJ - 1
	goto vr
vs:
	aiK = d + dO&e
	if uint32(Qt) < uint32(Qu) {
		goto vC
	}
	Ds = Qu
vD:
	a15 = a6 + aiK
	aiL = Ds
	Qw = 0
	aiM = Ds << 5
vE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a16 = Qw + (aiK + Ds)
	if uint32(a15-4) < uint32(a16) {
		goto e5
	}
	clK = *(*int32)(unsafe.Add(a, uint32(a16)))
	clL = *(*int32)(unsafe.Add(a, uint32(Qw+(Ds+aN))))
	if clK != clL {
		goto e5
	}
	a17 = 4
	aiL = aiL + a17
	Qw = Qw + a17
	aiM = aiM + 128
	goto vE
vC:
	Ds = Qt
	goto vD
vF:
	c3 = aiL
	aiN = aiM
vG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aiO = c3 + aiK
	if uint32(a15) <= uint32(aiO) {
		goto e6
	}
	clM = int32(*(*uint8)(unsafe.Add(a, uint32(c3+aN))))
	clN = int32(*(*uint8)(unsafe.Add(a, uint32(aiO))))
	if clM != clN {
		goto e6
	}
	c3 = c3 + 1
	aiN = aiN + 32
	goto vG
e5:
	goto vF
vH:
	if fW == 0 {
		goto vI
	}
	if uint32(c3) <= uint32(rS) {
		Dt = rS
		Du = fW
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(fW)+4)) = aiN
	*(*int32)(unsafe.Add(a, uint32(fW))) = a13
	Dt = c3
	Du = fW + 8
e7:
	if uint32(c3) < uint32(a11) {
		goto vx
	}
	if uint32(a6) < 128 {
		QU = Dt
		DH = Du
		goto bP
	}
	a18 = kA + dO&Qs<<3
	clO = *(*int32)(unsafe.Add(a, uint32(a18)))
	*(*int32)(unsafe.Add(a, uint32(kA+Dr<<2))) = clO
	clP = *(*int32)(unsafe.Add(a, uint32(a18)+4))
	a19 = clP
	a2a = Dt
	a2b = Du
	goto vt
e6:
	goto vH
vI:
	Dt = rS
	Du = 0
	goto e7
vy:
	if aiI == 0 {
		goto vJ
	}
vK:
	a2c = 1
	a2d = dO&Qs<<(uint(a2c)%32) | a2c
	a2f = c3
	a2g = Qu
	a2h = a2d
	a2i = Qv
	a2j = a2d
	goto vB
vJ:
	*(*int32)(unsafe.Add(a, uint32(kA+Dr<<2))) = dO
	goto vK
vz:
	*(*int32)(unsafe.Add(a, uint32(kA+Qv<<2))) = dO
	goto vA
rR:
	m.StepsLeft = b - 1
	clU = Fn1742(m, g, aiP<<4)
	a = m.M
	b = m.StepsLeft
	clV = m.ExcPending
	if clV != 0 {
		goto a
	}
	aO = clU
	goto rS
e8:
	*(*int32)(unsafe.Add(a, uint32(v))) = a2k
	*(*int32)(unsafe.Add(a, uint32(w))) = clT
	*(*int32)(unsafe.Add(a, uint32(u))) = a2l
	c6R = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c6R
	c6S = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c6S
	cmh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cmi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cmj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	QI = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = QI
	*(*int32)(unsafe.Add(a, uint32(aO))) = QI
	*(*int32)(unsafe.Add(a, uint32(cz)+240)) = QI
	if cmj < 11 {
		goto vL
	}
	a2A = 325
vM:
	a2B = int32(1)<<(uint(cmh)%32) - 16
	rV = 0
	ajj = QI
vN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(rV+3) < uint32(o) {
		goto vO
	}
	ajC = o
	DE = aO + o<<4
vP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cmx = *(*int32)(unsafe.Add(a, uint32(DE+8)))
	if cmx&134217727 != 0 {
		goto e9
	}
	cmy = *(*int32)(unsafe.Add(a, uint32(DE)))
	if cmy != 1 {
		goto e9
	}
	ajC = ajC - 1
	DE = DE - 16
	goto vP
rU:
	QB = aO
	aiQ = aiP
vQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aiQ != 0 {
		goto vR
	}
	if QA == 0 {
		goto vS
	}
	clX = *(*int32)(unsafe.Add(a, uint32(v)))
	a2n = 0
	base.MemoryFill(m, Qz, a2n, int32(6016))
	aiR = i - a2l
	QC = a2n
vT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if QC != clX-a2k {
		goto vU
	}
	a2t = 256
	fX = 0
	aiV = a2t
	aiW = Qz
vV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aiV != 0 {
		goto vW
	}
	if uint32(fX) <= 255 {
		goto vX
	}
	m.StepsLeft = b - 1
	dbu = Fn26200(m, base.F64_convert_i32_u(fX))
	a = m.M
	b = m.StepsLeft
	cff = dbu
vY:
	if uint32(fX) <= 255 {
		goto vZ
	}
	m.StepsLeft = b - 1
	dbw = Fn26200(m, base.F64_convert_i32_u(fX))
	a = m.M
	b = m.StepsLeft
	cfg = dbw
v0:
	aiX = Qz
	aiY = a2t
	Dv = a2m
v1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aiY != 0 {
		goto v2
	}
	a2v = 0
	aiZ = 704
	rT = a2v
	ai0 = aiZ
	ai1 = Qy
v3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai0 != 0 {
		goto v4
	}
	if uint32(rT) <= 255 {
		goto v5
	}
	m.StepsLeft = b - 1
	dbA = Fn26200(m, base.F64_convert_i32_u(rT))
	a = m.M
	b = m.StepsLeft
	cfi = dbA
v6:
	Dw = rT
	ai2 = aiZ
	ai3 = Qy
v7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai2 == 0 {
		goto v8
	}
	cl6 = *(*int32)(unsafe.Add(a, uint32(ai3)))
	Dw = Dw + base.B2i32(cl6 == 0)
	ai2 = ai2 - 1
	ai3 = ai3 + 4
	goto v7
vR:
	*(*int64)(unsafe.Add(a, uint32(QB))) = 1
	*(*int64)(unsafe.Add(a, uint32(QB+8))) = 9151254648282152960
	QB = QB + 16
	aiQ = aiQ - 1
	goto vQ
vS:
	m.StepsLeft = b - 1
	Fn1661(m, aA, i, d, e)
	a = m.M
	b = m.StepsLeft
	goto e8
vU:
	QD = y + QC<<4
	a2o = *(*int32)(unsafe.Add(a, uint32(QD)))
	clY = *(*int32)(unsafe.Add(a, uint32(QD)+4))
	a2p = int32(*(*uint16)(unsafe.Add(a, uint32(QD)+12)))
	a2q = Qy + a2p<<2
	clZ = *(*int32)(unsafe.Add(a, uint32(a2q)))
	*(*int32)(unsafe.Add(a, uint32(a2q))) = clZ + 1
	if 128 <= uint32(a2p) {
		goto v9
	}
wa:
	aiS = a2o
	aiT = aiR
wb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aiS != 0 {
		goto wc
	}
	aiR = aiR + a2o + clY&33554431
	QC = QC + 1
	goto vT
v9:
	cl0 = int32(*(*uint16)(unsafe.Add(a, uint32(QD)+14)))
	a2r = Qx + cl0&1023<<2
	cl1 = *(*int32)(unsafe.Add(a, uint32(a2r)))
	*(*int32)(unsafe.Add(a, uint32(a2r))) = cl1 + 1
	goto wa
wc:
	cl2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aiT&e))))
	a2s = Qz + cl2<<2
	cl3 = *(*int32)(unsafe.Add(a, uint32(a2s)))
	aiU = 1
	*(*int32)(unsafe.Add(a, uint32(a2s))) = cl3 + aiU
	aiS = aiS - aiU
	aiT = aiT + aiU
	goto wb
vW:
	cl4 = *(*int32)(unsafe.Add(a, uint32(aiW)))
	fX = cl4 + fX
	aiV = aiV - 1
	aiW = aiW + 4
	goto vV
vX:
	dbt = *(*float64)(unsafe.Add(a, uint32(fX<<3)+uint32(_consts[9])))
	cff = dbt
	goto vY
vZ:
	dbv = *(*float64)(unsafe.Add(a, uint32(fX<<3)+uint32(_consts[9])))
	cfg = dbv
	goto v0
v2:
	QE = *(*int32)(unsafe.Add(a, uint32(aiX)))
	if QE == 0 {
		goto wd
	}
	if uint32(QE) <= 255 {
		goto we
	}
	m.StepsLeft = b - 1
	dby = Fn26200(m, base.F64_convert_i32_u(QE))
	a = m.M
	b = m.StepsLeft
	cfh = dby
wf:
	ce6 = base.F32_sub(base.F32_demote_f64(cff), base.F32_demote_f64(cfh))
	*(*float32)(unsafe.Add(a, uint32(Dv))) = ce6
	if base.F32_lt(ce6, float32(1)) == 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(Dv))) = 1065353216
fa:
	a2u = 4
	aiX = aiX + a2u
	aiY = aiY - 1
	Dv = Dv + a2u
	goto v1
wd:
	*(*float32)(unsafe.Add(a, uint32(Dv))) = base.F32_add(base.F32_demote_f64(cfg), float32(2))
	goto fa
we:
	dbx = *(*float64)(unsafe.Add(a, uint32(QE<<3)+uint32(_consts[9])))
	cfh = dbx
	goto wf
wg:
	ai6 = *(*int32)(unsafe.Add(a, uint32(aA)+2820))
	cl7 = *(*int32)(unsafe.Add(a, uint32(aA)+2816))
	rU = 0
	ai7 = ai6
	ai8 = Qx
wh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai7 != 0 {
		goto wi
	}
	if uint32(rU) <= 255 {
		goto wj
	}
	m.StepsLeft = b - 1
	dbG = Fn26200(m, base.F64_convert_i32_u(rU))
	a = m.M
	b = m.StepsLeft
	cfl = dbG
wk:
	Dy = rU
	ai9 = ai6
	aja = Qx
wl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai9 == 0 {
		goto wm
	}
	cl9 = *(*int32)(unsafe.Add(a, uint32(aja)))
	Dy = Dy + base.B2i32(cl9 == 0)
	ai9 = ai9 - 1
	aja = aja + 4
	goto wl
v4:
	cl5 = *(*int32)(unsafe.Add(a, uint32(ai1)))
	rT = cl5 + rT
	ai0 = ai0 - 1
	ai1 = ai1 + 4
	goto v3
v5:
	dbz = *(*float64)(unsafe.Add(a, uint32(rT<<3)+uint32(_consts[9])))
	cfi = dbz
	goto v6
v8:
	if uint32(Dw) <= 255 {
		goto wn
	}
	m.StepsLeft = b - 1
	dbC = Fn26200(m, base.F64_convert_i32_u(Dw))
	a = m.M
	b = m.StepsLeft
	cfj = dbC
wo:
	ai4 = Qy
	ai5 = aiZ
	Dx = aA
wp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai5 != 0 {
		goto wq
	}
	goto wg
wn:
	dbB = *(*float64)(unsafe.Add(a, uint32(Dw<<3)+uint32(_consts[9])))
	cfj = dbB
	goto wo
wq:
	QF = *(*int32)(unsafe.Add(a, uint32(ai4)))
	if QF == 0 {
		goto wr
	}
	if uint32(QF) <= 255 {
		goto ws
	}
	m.StepsLeft = b - 1
	dbE = Fn26200(m, base.F64_convert_i32_u(QF))
	a = m.M
	b = m.StepsLeft
	cfk = dbE
wt:
	ce7 = base.F32_sub(base.F32_demote_f64(cfi), base.F32_demote_f64(cfk))
	*(*float32)(unsafe.Add(a, uint32(Dx))) = ce7
	if base.F32_lt(ce7, float32(1)) == 0 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(Dx))) = 1065353216
fb:
	a2w = 4
	ai4 = ai4 + a2w
	ai5 = ai5 - 1
	Dx = Dx + a2w
	goto wp
wr:
	*(*float32)(unsafe.Add(a, uint32(Dx))) = base.F32_add(base.F32_demote_f64(cfj), float32(2))
	goto fb
ws:
	dbD = *(*float64)(unsafe.Add(a, uint32(QF<<3)+uint32(_consts[9])))
	cfk = dbD
	goto wt
wu:
	QH = a2v
	aeR = float32(1.7e+38)
wv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if QH != 2816 {
		goto ww
	}
	*(*float32)(unsafe.Add(a, uint32(aA)+2828)) = aeR
	a2y = *(*int32)(unsafe.Add(a, uint32(aA)+2824))
	*(*int32)(unsafe.Add(a, uint32(a2y))) = 0
	cma = *(*int32)(unsafe.Add(a, uint32(aA)+2832))
	cfb = float32(0)
	aje = cma
	ajg = a2y + 4
	aji = i
	aS2 = cfb
	aS3 = cfb
	ajd = aje
	ajf = ajg
	ajh = aji
	aS1 = aS2
	cfc = aS3
wx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ajd == 0 {
		goto e8
	}
	cmb = int32(*(*uint8)(unsafe.Add(a, uint32(d+ajh&e))))
	dbo = *(*float32)(unsafe.Add(a, uint32(a2m+cmb<<2)))
	cfd = base.F32_add(cfc, dbo)
	aS4 = base.F32_add(aS1, cfd)
	*(*float32)(unsafe.Add(a, uint32(ajf))) = aS4
	a2z = 1
	aje = ajd - a2z
	ajg = ajf + 4
	aji = ajh + a2z
	aS2 = aS4
	aS3 = base.F32_sub(cfd, base.F32_sub(aS4, aS1))
	ajd = aje
	ajf = ajg
	ajh = aji
	aS1 = aS2
	cfc = aS3
	goto wx
wi:
	cl8 = *(*int32)(unsafe.Add(a, uint32(ai8)))
	rU = cl8 + rU
	ai7 = ai7 - 1
	ai8 = ai8 + 4
	goto wh
wj:
	dbF = *(*float64)(unsafe.Add(a, uint32(rU<<3)+uint32(_consts[9])))
	cfl = dbF
	goto wk
wm:
	if uint32(Dy) <= 255 {
		goto wy
	}
	m.StepsLeft = b - 1
	dbI = Fn26200(m, base.F64_convert_i32_u(Dy))
	a = m.M
	b = m.StepsLeft
	cfm = dbI
wz:
	ajb = Qx
	ajc = ai6
	Dz = cl7
wA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ajc != 0 {
		goto wB
	}
	goto wu
wy:
	dbH = *(*float64)(unsafe.Add(a, uint32(Dy<<3)+uint32(_consts[9])))
	cfm = dbH
	goto wz
wB:
	QG = *(*int32)(unsafe.Add(a, uint32(ajb)))
	if QG == 0 {
		goto wC
	}
	if uint32(QG) <= 255 {
		goto wD
	}
	m.StepsLeft = b - 1
	dbK = Fn26200(m, base.F64_convert_i32_u(QG))
	a = m.M
	b = m.StepsLeft
	cfn = dbK
wE:
	ce8 = base.F32_sub(base.F32_demote_f64(cfl), base.F32_demote_f64(cfn))
	*(*float32)(unsafe.Add(a, uint32(Dz))) = ce8
	if base.F32_lt(ce8, float32(1)) == 0 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(Dz))) = 1065353216
fc:
	a2x = 4
	ajb = ajb + a2x
	ajc = ajc - 1
	Dz = Dz + a2x
	goto wA
wC:
	*(*float32)(unsafe.Add(a, uint32(Dz))) = base.F32_add(base.F32_demote_f64(cfm), float32(2))
	goto fc
wD:
	dbJ = *(*float64)(unsafe.Add(a, uint32(QG<<3)+uint32(_consts[9])))
	cfn = dbJ
	goto wE
ww:
	ce9 = *(*float32)(unsafe.Add(a, uint32(QH+aA)))
	if base.F32_lt(aeR, ce9) != 0 {
		goto wF
	}
	cfa = ce9
wG:
	QH = QH + 4
	aeR = cfa
	goto wv
wF:
	cfa = aeR
	goto wG
vL:
	a2A = 150
	goto vM
vO:
	a2C = rV << 2
	a2D = Dm + a2C
	cmk = *(*int32)(unsafe.Add(a, uint32(a2D)))
	m.StepsLeft = b - 1
	a2E = Fn1665(m, o, i, rV, d, e, l0, a2B, c, cmk, ky+ajj<<3, aA, cz+16, aO)
	a = m.M
	b = m.StepsLeft
	if 16384 <= uint32(a2E) {
		goto wH
	}
	DA = 0
wI:
	a2F = *(*int32)(unsafe.Add(a, uint32(a2D)))
	ajk = a2F + ajj
	if a2F == 1 {
		goto wJ
	}
	ajm = DA
wK:
	if uint32(ajm) < 2 {
		ajA = rV
		ajB = ajk
		goto fd
	}
	DB = rV
	ajn = ajm - 1
	ajo = Dm + 4 + a2C
	QJ = ajk
wL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ajn == 0 {
		ajA = DB
		ajB = QJ
		goto fd
	}
	if uint32(DB+4) < uint32(o) {
		goto wM
	}
	ajA = DB + 1
	ajB = QJ
fd:
	rV = ajA + 1
	ajj = ajB
	goto vN
wH:
	DA = a2E
	goto wI
wJ:
	cml = *(*int32)(unsafe.Add(a, uint32(ky+ajk<<3-4)))
	ajl = int32(uint32(cml) >> 5)
	if uint32(DA) < uint32(ajl) {
		goto wN
	}
	a2G = DA
wO:
	if uint32(a2A) < uint32(ajl) {
		goto wP
	}
	a2H = DA
wQ:
	ajm = a2H
	goto wK
wN:
	a2G = ajl
	goto wO
wP:
	a2H = a2G
	goto wQ
wM:
	fY = DB + 1
	DC = cz + 16
	a2I = 0
	ajp = m.G0
	kB = ajp + -64
	DD = aO + fY<<4
	aS5 = *(*float32)(unsafe.Add(a, uint32(DD)+12))
	if fY == a2I {
		QK = a2I
		goto fe
	}
	a2J = *(*int32)(unsafe.Add(a, uint32(DD)+8))
	ajq = *(*int32)(unsafe.Add(a, uint32(DD)+4))
	cmm = *(*int32)(unsafe.Add(a, uint32(DD)))
	a2K = cmm & 33554431
	if base.B2i32(uint32(a2B+aiy) < uint32(ajq))|base.B2i32(uint32(cmi+i+fY+aiy) < uint32(ajq+a2K)) == 0 {
		goto wR
	}
wS:
	cmn = *(*int32)(unsafe.Add(a, uint32(aO+(fY-(a2K+a2J&134217727))<<4)+12))
	QK = cmn
fe:
	*(*int32)(unsafe.Add(a, uint32(DD)+12)) = QK
	a2N = *(*int32)(unsafe.Add(a, uint32(aA)+2824))
	dbp = *(*float32)(unsafe.Add(a, uint32(a2N+fY<<2)))
	dbq = *(*float32)(unsafe.Add(a, uint32(a2N)))
	cfe = base.F32_sub(dbp, dbq)
	if base.F32_le(aS5, cfe) == 0 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(kB)+4)) = fY
	*(*float32)(unsafe.Add(a, uint32(kB)+28)) = aS5
	*(*float32)(unsafe.Add(a, uint32(kB)+24)) = base.F32_sub(aS5, cfe)
	QL = 4
	ajr = 0
	QM = QK
wT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2O = 0
	if base.B2i32(QM == a2O)|base.B2i32(3 < uint32(ajr)) == a2O {
		goto wU
	}
	QN = QL
	aju = c
wV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if QN != 20 {
		goto wW
	}
	a2Q = *(*int32)(unsafe.Add(a, uint32(DC)+224))
	ajv = 1
	ajw = a2Q + ajv
	*(*int32)(unsafe.Add(a, uint32(DC)+224)) = ajw
	a2R = (a2Q ^ -1) & 7
	QO = DC + a2R*28
	c6T = *(*int64)(unsafe.Add(a, uint32(kB)+4))
	*(*int64)(unsafe.Add(a, uint32(QO))) = c6T
	c6U = *(*int64)(unsafe.Add(a, uint32(kB)+12))
	*(*int64)(unsafe.Add(a, uint32(QO)+8)) = c6U
	c6V = *(*int64)(unsafe.Add(a, uint32(kB)+20))
	*(*int64)(unsafe.Add(a, uint32(QO)+16)) = c6V
	cmt = *(*int32)(unsafe.Add(a, uint32(kB)+28))
	*(*int32)(unsafe.Add(a, uint32(QO)+24)) = cmt
	if uint32(ajw) <= uint32(ajv) {
		goto wX
	}
	ajx = ajw
wY:
	if 8 <= uint32(ajx) {
		goto wZ
	}
	a2S = ajx
w0:
	ajy = a2R
	ajz = a2S - 1
w1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ajz == 0 {
		goto ff
	}
	a2T = 7
	a2U = 28
	dP = DC + ajy&a2T*a2U
	dbr = *(*float32)(unsafe.Add(a, uint32(dP)+20))
	a2V = ajy + 1
	dQ = DC + a2V&a2T*a2U
	dbs = *(*float32)(unsafe.Add(a, uint32(dQ)+20))
	if base.F32_gt(dbr, dbs) != 0 {
		goto w2
	}
w3:
	ajy = a2V
	ajz = ajz - 1
	goto w1
w4:
	cmw = *(*int32)(unsafe.Add(a, uint32(ajo)))
	DB = fY
	ajn = ajn - 1
	ajo = ajo + 4
	QJ = cmw + QJ
	goto wL
wR:
	a2L = int32(uint32(a2J) >> 27)
	if a2L != 0 {
		goto w5
	}
	a2M = ajq + 15
w6:
	if a2M != 0 {
		QK = fY
		goto fe
	}
	goto wS
w5:
	a2M = a2L - 1
	goto w6
ff:
	goto w4
wU:
	ajs = 4
	ajt = aO + QM<<(uint(ajs)%32)
	cmo = *(*int32)(unsafe.Add(a, uint32(ajt)+4))
	*(*int32)(unsafe.Add(a, uint32(ajp+-60+QL))) = cmo
	cmp = *(*int32)(unsafe.Add(a, uint32(ajt)+8))
	cmq = *(*int32)(unsafe.Add(a, uint32(ajt)))
	cmr = *(*int32)(unsafe.Add(a, uint32(aO+(QM-(cmp&134217727+cmq&33554431))<<(uint(ajs)%32))+12))
	QL = QL + ajs
	ajr = ajr + 1
	QM = cmr
	goto wT
wW:
	a2P = 4
	cms = *(*int32)(unsafe.Add(a, uint32(aju)))
	*(*int32)(unsafe.Add(a, uint32(ajp+-60+QN))) = cms
	QN = QN + a2P
	aju = aju + a2P
	goto wV
wX:
	ajx = ajv
	goto wY
wZ:
	a2S = 8
	goto w0
w2:
	cmu = *(*int32)(unsafe.Add(a, uint32(dP)+24))
	cmv = *(*int32)(unsafe.Add(a, uint32(dQ)+24))
	*(*int32)(unsafe.Add(a, uint32(dP)+24)) = cmv
	c6W = *(*int64)(unsafe.Add(a, uint32(dP)+16))
	c6X = *(*int64)(unsafe.Add(a, uint32(dQ)+16))
	*(*int64)(unsafe.Add(a, uint32(dP)+16)) = c6X
	c6Y = *(*int64)(unsafe.Add(a, uint32(dP)+8))
	c6Z = *(*int64)(unsafe.Add(a, uint32(dQ)+8))
	*(*int64)(unsafe.Add(a, uint32(dP)+8)) = c6Z
	c60 = *(*int64)(unsafe.Add(a, uint32(dP)))
	c61 = *(*int64)(unsafe.Add(a, uint32(dQ)))
	*(*int64)(unsafe.Add(a, uint32(dP))) = c61
	*(*int64)(unsafe.Add(a, uint32(dQ))) = c60
	*(*int32)(unsafe.Add(a, uint32(dQ)+24)) = cmu
	*(*int64)(unsafe.Add(a, uint32(dQ)+16)) = c6W
	*(*int64)(unsafe.Add(a, uint32(dQ)+8)) = c6Y
	goto w3
w7:
	cmB = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ajD + cmB
	a20 = 0
	cmC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cmD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a21 = int32(1)<<(uint(cmD)%32) - 16
	cmE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cmF = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	QQ = a20
	kC = y
	ajE = cmF
	ajF = a20
w8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ajE != -1 {
		goto w9
	}
	cmL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cmL + (o - QQ)
	QA = QA + 1
	goto rT
xa:
	*(*int32)(unsafe.Add(a, uint32(DE+12))) = -1
	QP = ajC
	ajD = 0
xb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if QP != 0 {
		goto xc
	}
	goto w7
e9:
	goto xa
xc:
	a2W = 4
	a2X = aO + QP<<(uint(a2W)%32)
	cmz = *(*int32)(unsafe.Add(a, uint32(a2X)+8))
	cmA = *(*int32)(unsafe.Add(a, uint32(a2X)))
	a2Y = cmz&134217727 + cmA&33554431
	a2Z = QP - a2Y
	*(*int32)(unsafe.Add(a, uint32(aO+a2Z<<(uint(a2W)%32))+12)) = a2Y
	QP = a2Z
	ajD = ajD + 1
	goto xb
w9:
	a22 = 4
	QR = aO + QQ<<(uint(a22)%32) + ajE<<(uint(a22)%32)
	ajG = *(*int32)(unsafe.Add(a, uint32(QR)))
	ajH = ajG & 33554431
	a23 = *(*int32)(unsafe.Add(a, uint32(QR)+8))
	ajI = a23 & 134217727
	a24 = QQ + ajI
	cmG = *(*int32)(unsafe.Add(a, uint32(QR)+12))
	if ajF == 0 {
		goto xd
	}
	cA = ajI
xe:
	*(*int32)(unsafe.Add(a, uint32(kC))) = cA
	a25 = 25
	kD = ajH - int32(uint32(ajG)>>(uint(a25)%32)) + 9
	*(*int32)(unsafe.Add(a, uint32(kC+4))) = (kD-ajG)<<(uint(a25)%32) | ajH
	a26 = int32(uint32(a23) >> 27)
	ajJ = *(*int32)(unsafe.Add(a, uint32(QR)+4))
	if a26 != 0 {
		goto xf
	}
	DF = ajJ + 15
xg:
	a27 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a28 = a27 + 16
	if uint32(a28) <= uint32(DF) {
		goto xh
	}
	ajL = DF
	a3d = 0
xi:
	a3e = a24 + (cmC + i)
	*(*int32)(unsafe.Add(a, uint32(kC+8))) = a3d
	*(*uint16)(unsafe.Add(a, uint32(kC+14))) = uint16(ajL)
	if uint32(a3e) < uint32(a21) {
		goto xj
	}
	a3f = a21
xk:
	if uint32(cA) <= 5 {
		kE = cA
		goto bR
	}
	if uint32(cA) <= 129 {
		goto xl
	}
	if uint32(cA) <= 2113 {
		kE = base.I32_clz(cA-66) ^ 31 + 10
		goto bR
	}
	if uint32(cA) < 6210 {
		kE = 21
		goto bR
	}
	if uint32(cA) < 22594 {
		goto xm
	}
	a3k = 23
xn:
	kE = a3k
bR:
	if uint32(kD) <= 9 {
		kF = kD - 2
		goto cN
	}
	if uint32(kD) <= 133 {
		goto xo
	}
	if 2117 < uint32(kD) {
		kF = 23
		goto cN
	}
	kF = base.I32_clz(kD-70) ^ 31 + 12
cN:
	if ajL&1023|base.B2i32(7 < uint32(kE&65535))|base.B2i32(15 < uint32(kF&65535)) == 0 {
		goto xp
	}
	a3o = 65528
	ajM = 3
	a3p = int32(uint32(kE&a3o)>>(uint(ajM)%32))*ajM + int32(uint32(kF&a3o)>>(uint(ajM)%32))
	a3q = a3p<<6 + int32(base.Ui32(int32(5377344))>>(uint(a3p<<1)%32))&192 - -64
xq:
	cmI = a3q | (kF&7 | kE<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(kC+12))) = uint16(cmI)
	a3r = 0
	if base.B2i32(DF == a3r)|base.B2i32(uint32(a3f+cmE) < uint32(ajJ)) == a3r {
		goto xr
	}
xs:
	cmK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cmK + cA
	QQ = ajH + a24
	kC = kC + 16
	ajE = cmG
	ajF = ajF - 1
	goto w8
xd:
	cmH = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	cA = ajI + cmH
	goto xe
xf:
	DF = a26 - 1
	goto xg
xh:
	QS = 1
	DG = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a29 = 2
	QT = int32(int64(DF-a27)+int64(QS<<(uint(DG+a29)%32))) - 16
	ajK = base.I32_clz(QT) ^ 31 - QS
	a3a = int32(uint32(QT)>>(uint(ajK)%32)) & QS
	a3b = -1
	a3c = ajK - DG
	ajL = int32(int64(QT&int32(int64(a3b<<(uint(DG)%32))^int64(a3b))+a28)+int64((a3c<<(uint(QS)%32)|a3a+65534)<<(uint(DG)%32))) | a3c<<10
	a3d = int32(uint32(QT-(a3a|a29)<<(uint(ajK)%32)) >> (uint(DG) % 32))
	goto xi
xj:
	a3f = a3e
	goto xk
xl:
	a3g = 2
	a3h = cA - a3g
	a3i = 1
	a3j = base.I32_clz(a3h) ^ 31 - a3i
	kE = a3j<<(uint(a3i)%32) + int32(uint32(a3h)>>(uint(a3j)%32)) + a3g
	goto bR
xm:
	a3k = 22
	goto xn
xo:
	a3l = kD - 6
	a3m = 1
	a3n = base.I32_clz(a3l) ^ 31 - a3m
	kF = a3n<<(uint(a3m)%32) + int32(uint32(a3l)>>(uint(a3n)%32)) + 4
	goto cN
xp:
	a3q = kF << 3 & 64
	goto xq
xr:
	cmJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cmJ
	c62 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c62
	*(*int32)(unsafe.Add(a, uint32(c))) = ajJ
	goto xs
uR:
	*(*int32)(unsafe.Add(a, uint32(cz+16+QV))) = 268435455
	QV = QV + 4
	goto uQ
eX:
	ajV = (a3F - Qq) >> 3
	a3G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a3G != 0 {
		goto xt
	}
	Q4 = ajV
xu:
	aj7 = Dm + fV<<2
	*(*int32)(unsafe.Add(a, uint32(aj7))) = Q4
	if Q4 == 0 {
		akg = fV
		akh = rO
		goto cO
	}
	a4g = Q4 + rO
	a4h = Qp + a4g<<3
	a4i = *(*int32)(unsafe.Add(a, uint32(a4h-4)))
	if uint32(a4i) < 10432 {
		goto xv
	}
	c68 = *(*int64)(unsafe.Add(a, uint32(a4h-8)))
	*(*int64)(unsafe.Add(a, uint32(aiF))) = c68
	Q5 = 1
	*(*int32)(unsafe.Add(a, uint32(aj7))) = Q5
	a4j = int32(uint32(a4i) >> 5)
	a4k = a4j - Q5
	a4l = ah + Q5
	a4m = a4j + ah
	if uint32(a4m) < uint32(aiw) {
		goto xw
	}
	Q6 = aiw
xx:
	if uint32(Q6) < uint32(ah - -64) {
		goto xy
	}
	Q7 = Q6 - 63
xz:
	if uint32(Q7) < uint32(ah+513) {
		goto fg
	}
	fZ = a4l
xA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q7) <= uint32(fZ) {
		goto fg
	}
	cne = *(*int32)(unsafe.Add(a, uint32(f)+52))
	Q8 = d + fZ&e
	cnf = *(*int32)(unsafe.Add(a, uint32(Q8)))
	a4n = cne + int32(uint32(cnf*506832829)>>13)&524284
	cng = *(*int32)(unsafe.Add(a, uint32(a4n)))
	*(*int32)(unsafe.Add(a, uint32(a4n))) = fZ
	Q9 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	a4o = 1
	a4p = fZ & Q9 << (uint(a4o) % 32)
	kK = *(*int32)(unsafe.Add(a, uint32(f)+60))
	a4q = 0
	f0 = cng
	Ra = a4p | a4o
	Rb = a4q
	DU = a4p
	aj8 = 64
	Rc = a4q
xB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj8 != 0 {
		goto xC
	}
	a4r = 1
xD:
	if a4r != 0 {
		goto xE
	}
	Rd = d + f0&e
	if uint32(Rb) < uint32(Rc) {
		goto xF
	}
	Re = Rc
xG:
	aj9 = Re
	Rf = 0
xH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4t = Rf + (Rd + Re)
	if uint32(Rd+124) < uint32(a4t) {
		goto fh
	}
	cnh = *(*int32)(unsafe.Add(a, uint32(a4t)))
	cni = *(*int32)(unsafe.Add(a, uint32(Rf+(Re+Q8))))
	if cnh != cni {
		goto fh
	}
	a4u = 4
	aj9 = aj9 + a4u
	Rf = Rf + a4u
	goto xH
uS:
	rW = a3s
	goto uT
uU:
	cmO = *(*int32)(unsafe.Add(a, uint32(QW)+76))
	a3v = cmO
	goto uV
uX:
	*(*int32)(unsafe.Add(a, uint32(QX+DI))) = 268435455
	QX = QX + 4
	goto uW
uZ:
	ajP = *(*int32)(unsafe.Add(a, uint32(DJ+DI)))
	if ajP != 268435455 {
		goto xI
	}
xJ:
	DJ = DJ + 4
	goto uY
xI:
	a3w = ajN + DJ
	a3x = *(*int32)(unsafe.Add(a, uint32(a3w)))
	cmQ = *(*int32)(unsafe.Add(a, uint32(Do)+4))
	cmR = *(*int32)(unsafe.Add(a, uint32(Do)))
	cmS = int32(*(*uint8)(unsafe.Add(a, uint32(cmR+ajP&31))))
	a3y = cmQ*(int32(1)<<(uint(cmS)%32)&134217726)<<5 + ajP
	if uint32(a3x) < uint32(a3y) {
		goto xK
	}
	a3z = a3y
xL:
	*(*int32)(unsafe.Add(a, uint32(a3w))) = a3z
	goto xJ
xK:
	a3z = a3x
	goto xL
u0:
	a3B = a3A
	goto u1
u3:
	a3E = a3D
	goto u4
xt:
	ajW = Qq - 512
	cmU = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cmV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a3H = 0
	DK = a3H
	ajX = 3
	QZ = a3H
xM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if QZ == a3G {
		aj4 = DK
		goto fi
	}
	rX = 2
	a3I = QZ << (uint(rX) % 32)
	kH = *(*int32)(unsafe.Add(a, uint32(l0+84+a3I)))
	a3J = kH + 24
	Q0 = 1
	a3K = *(*int32)(unsafe.Add(a, uint32(kH)+20))
	a3L = a3J + Q0<<(uint(a3K)%32)<<(uint(rX)%32)
	c63 = *(*int64)(unsafe.Add(a, uint32(aN)))
	a3M = 64
	cmW = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	a3N = *(*int32)(unsafe.Add(a, uint32(kH)+16))
	a3O = base.I32_wrap_i64(int64(uint64(c63&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(a3M-cmW))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(a3M-a3N)) % 64)))
	a3P = int32(*(*uint16)(unsafe.Add(a, uint32(a3L+a3O<<(uint(Q0)%32)))))
	a3Q = a3L + Q0<<(uint(a3N)%32)<<(uint(Q0)%32)
	cmX = *(*int32)(unsafe.Add(a, uint32(a3J+int32(base.Ui32(int32(-1))>>(uint(32-a3K)%32))&a3O<<(uint(rX)%32))))
	cmY = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	a3R = a3Q + cmY<<(uint(rX)%32)
	cmZ = *(*int32)(unsafe.Add(a, uint32(kH)))
	if cmZ != -558043680 {
		goto xN
	}
	a3S = a3R
xO:
	a3T = 64 - DK
	cm1 = *(*int32)(unsafe.Add(a, uint32(a3I+(l0+212))))
	cm2 = *(*int32)(unsafe.Add(a, uint32(kH)+8))
	ajY = 0
	DL = ajX
	Q1 = ajW + DK<<3
	a3U = a3Q + cmX<<(uint(rX)%32) + a3P<<(uint(rX)%32)
	a3V = base.B2i32(a3P == 65535)
xP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3W = DL + a1R
	rY = a3U
	DM = a3V
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if DM != 0 {
		a35 = ajY
		goto fj
	}
	a3X = *(*int32)(unsafe.Add(a, uint32(rY)))
	DN = rY + 4
	DO = a3X & -2147483648
	ajZ = a3X & 2147483647
	a3Y = cmU + aiE - (cm1 + ajZ)
	if base.B2i32(uint32(e) < uint32(a3W))|base.B2i32(uint32(cmV) < uint32(a3Y)) != 0 {
		rY = DN
		DM = DO
		goto bS
	}
	a3Z = cm2 - ajZ
	if uint32(a3Z) < uint32(a6) {
		goto xQ
	}
	aj0 = a6
xR:
	if uint32(aj0) <= uint32(DL) {
		rY = DN
		DM = DO
		goto bS
	}
	cm3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+a3W))))
	aj1 = ajZ + a3S
	cm4 = int32(*(*uint8)(unsafe.Add(a, uint32(aj1+DL))))
	if cm3 != cm4 {
		rY = DN
		DM = DO
		goto bS
	}
	a30 = aj0 + aN
	a31 = 0
	DP = a31
	aj2 = a31
xS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a32 = DP + aN
	if uint32(a30-4) < uint32(a32) {
		goto fk
	}
	cm5 = *(*int32)(unsafe.Add(a, uint32(a32)))
	cm6 = *(*int32)(unsafe.Add(a, uint32(DP+aj1)))
	if cm5 != cm6 {
		goto fk
	}
	DP = DP + 4
	aj2 = aj2 + 128
	goto xS
xT:
	DR = aiF
	kI = ajW
	DS = aj4
	kJ = Qq
	DT = ajV
xU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if DT != 0 {
		goto xV
	}
	a37 = 0
xW:
	if a37 != 0 {
		goto xX
	}
	aj5 = DS
	Q2 = 0
xY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4f = DR + Q2
	if aj5 != 0 {
		goto xZ
	}
	Q3 = 0
	aj6 = DT
x0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj6 != 0 {
		goto x1
	}
	Q4 = ajV + aj4
	goto xu
fi:
	goto xT
xN:
	cm0 = *(*int32)(unsafe.Add(a, uint32(a3R)))
	a3S = cm0
	goto xO
fj:
	DQ = a35 + DK
	if DQ != 0 {
		goto x2
	}
	a36 = ajX
x3:
	DK = DQ
	ajX = a36
	QZ = QZ + 1
	goto xM
x4:
	a35 = a3T
	goto fj
x5:
	*(*int32)(unsafe.Add(a, uint32(Q1)+4)) = aj3
	*(*int32)(unsafe.Add(a, uint32(Q1))) = a3Y
	a34 = ajY + 1
	if a34 != a3T {
		ajY = a34
		DL = rZ
		Q1 = Q1 + 8
		a3U = DN
		a3V = DO
		goto xP
	}
	goto x4
xQ:
	aj0 = a3Z
	goto xR
x6:
	rZ = DP
	aj3 = aj2
x7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a33 = rZ + aN
	if uint32(a30) <= uint32(a33) {
		goto fl
	}
	cm7 = int32(*(*uint8)(unsafe.Add(a, uint32(rZ+aj1))))
	cm8 = int32(*(*uint8)(unsafe.Add(a, uint32(a33))))
	if cm7 != cm8 {
		goto fl
	}
	rZ = rZ + 1
	aj3 = aj3 + 32
	goto x7
fk:
	goto x6
x8:
	if uint32(rZ) <= uint32(DL) {
		rY = DN
		DM = DO
		goto bS
	}
	goto x5
fl:
	goto x8
x2:
	if DQ == 64 {
		aj4 = DQ
		goto fi
	}
	cm9 = *(*int32)(unsafe.Add(a, uint32(ajW+DQ<<3-4)))
	a36 = int32(uint32(cm9) >> 5)
	goto x3
xV:
	a37 = DS
	goto xW
xX:
	cna = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	a38 = 5
	a39 = int32(uint32(cna) >> (uint(a38) % 32))
	cnb = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	a4a = int32(uint32(cnb) >> (uint(a38) % 32))
	if uint32(a4a) <= uint32(a39) {
		goto x9
	}
ya:
	c64 = *(*int64)(unsafe.Add(a, uint32(kI)))
	*(*int64)(unsafe.Add(a, uint32(DR))) = c64
	a4b = kI + 8
	a4c = DS - 1
	a4d = kJ
	a4e = DT
yb:
	DR = DR + 8
	kI = a4b
	DS = a4c
	kJ = a4d
	DT = a4e
	goto xU
fm:
	c65 = *(*int64)(unsafe.Add(a, uint32(kJ)))
	*(*int64)(unsafe.Add(a, uint32(DR))) = c65
	a4b = kI
	a4c = DS
	a4d = kJ + 8
	a4e = DT - 1
	goto yb
x9:
	if a39 != a4a {
		goto fm
	}
	cnc = *(*int32)(unsafe.Add(a, uint32(kI)))
	cnd = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if uint32(cnd) <= uint32(cnc) {
		goto fm
	}
	goto ya
xZ:
	c66 = *(*int64)(unsafe.Add(a, uint32(kI+Q2)))
	*(*int64)(unsafe.Add(a, uint32(a4f))) = c66
	aj5 = aj5 - 1
	Q2 = Q2 + 8
	goto xY
x1:
	c67 = *(*int64)(unsafe.Add(a, uint32(Q3+kJ)))
	*(*int64)(unsafe.Add(a, uint32(Q3+a4f))) = c67
	Q3 = Q3 + 8
	aj6 = aj6 - 1
	goto x0
cO:
	fV = akg + 1
	rO = akh
	kx = a1N
	ky = Qp
	goto rP
xv:
	akg = fV
	akh = a4g
	goto cO
fg:
	f2 = Q7
yc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f2) < uint32(Q6) {
		goto yd
	}
	a4T = a4k << 2
	if a4T != 0 {
		goto ye
	}
yf:
	akg = a4k + fV
	akh = rO + Q5
	goto cO
xw:
	Q6 = a4m
	goto xx
xy:
	Q7 = a4l
	goto xz
yg:
	akb = f0 & Q9 << 1
	cnn = int32(*(*uint8)(unsafe.Add(a, uint32(f1+Q8))))
	cno = int32(*(*uint8)(unsafe.Add(a, uint32(aka))))
	if uint32(cno) < uint32(cnn) {
		goto yh
	}
	*(*int32)(unsafe.Add(a, uint32(kK+Ra<<2))) = f0
	a4y = akb
	a4z = akb
	a4A = Rb
	a4B = DU
	a4C = f1
yi:
	cnp = *(*int32)(unsafe.Add(a, uint32(kK+a4y<<2)))
	f0 = cnp
	Ra = a4z
	Rb = a4A
	DU = a4B
	aj8 = aj8 - 1
	Rc = a4C
	goto xB
fn:
	*(*int32)(unsafe.Add(a, uint32(kK+Ra<<2))) = a4w
	fZ = fZ + 8
	goto xA
xC:
	a4r = base.B2i32(f0 == fZ) | base.B2i32(uint32(Q9-15) < uint32(fZ-f0))
	goto xD
xE:
	a4s = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(kK+DU<<2))) = a4s
	a4w = a4s
	goto fn
xF:
	Re = Rb
	goto xG
yj:
	f1 = aj9
yk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aka = f1 + Rd
	if uint32(Rd+128) <= uint32(aka) {
		goto fo
	}
	cnj = int32(*(*uint8)(unsafe.Add(a, uint32(f1+Q8))))
	cnk = int32(*(*uint8)(unsafe.Add(a, uint32(aka))))
	if cnj != cnk {
		goto fo
	}
	f1 = f1 + 1
	goto yk
fh:
	goto yj
yl:
	if uint32(f1) < 128 {
		goto yg
	}
	a4v = kK + f0&Q9<<3
	cnl = *(*int32)(unsafe.Add(a, uint32(a4v)))
	*(*int32)(unsafe.Add(a, uint32(kK+DU<<2))) = cnl
	cnm = *(*int32)(unsafe.Add(a, uint32(a4v)+4))
	a4w = cnm
	goto fn
fo:
	goto yl
yh:
	*(*int32)(unsafe.Add(a, uint32(kK+DU<<2))) = f0
	a4x = akb | 1
	a4y = a4x
	a4z = Ra
	a4A = f1
	a4B = a4x
	a4C = Rc
	goto yi
yd:
	cnq = *(*int32)(unsafe.Add(a, uint32(f)+52))
	Rg = d + f2&e
	cnr = *(*int32)(unsafe.Add(a, uint32(Rg)))
	a4D = cnq + int32(uint32(cnr*506832829)>>13)&524284
	cns = *(*int32)(unsafe.Add(a, uint32(a4D)))
	*(*int32)(unsafe.Add(a, uint32(a4D))) = f2
	Rh = *(*int32)(unsafe.Add(a, uint32(f)+48))
	a4E = 1
	a4F = f2 & Rh << (uint(a4E) % 32)
	kL = *(*int32)(unsafe.Add(a, uint32(f)+60))
	a4G = 0
	f3 = cns
	DV = a4F
	Ri = a4G
	Rj = a4F | a4E
	akc = 64
	Rk = a4G
ym:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if akc != 0 {
		goto yn
	}
	a4H = 1
yo:
	if a4H != 0 {
		goto yp
	}
	Rl = d + f3&e
	if uint32(Rk) < uint32(Ri) {
		goto yq
	}
	Rm = Ri
yr:
	akd = Rm
	Rn = 0
ys:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4J = Rn + (Rl + Rm)
	if uint32(Rl+124) < uint32(a4J) {
		goto fp
	}
	cnt = *(*int32)(unsafe.Add(a, uint32(a4J)))
	cnu = *(*int32)(unsafe.Add(a, uint32(Rn+(Rm+Rg))))
	if cnt != cnu {
		goto fp
	}
	a4K = 4
	akd = akd + a4K
	Rn = Rn + a4K
	goto ys
yt:
	akf = f3 & Rh << 1
	cnz = int32(*(*uint8)(unsafe.Add(a, uint32(f4+Rg))))
	cnA = int32(*(*uint8)(unsafe.Add(a, uint32(ake))))
	if uint32(cnA) < uint32(cnz) {
		goto yu
	}
	*(*int32)(unsafe.Add(a, uint32(kL+Rj<<2))) = f3
	a4O = akf
	a4P = DV
	a4Q = f4
	a4R = akf
	a4S = Rk
yv:
	cnB = *(*int32)(unsafe.Add(a, uint32(kL+a4O<<2)))
	f3 = cnB
	DV = a4P
	Ri = a4Q
	Rj = a4R
	akc = akc - 1
	Rk = a4S
	goto ym
fq:
	*(*int32)(unsafe.Add(a, uint32(kL+Rj<<2))) = a4M
	f2 = f2 + 1
	goto yc
yn:
	a4H = base.B2i32(f2 == f3) | base.B2i32(uint32(Rh-15) < uint32(f2-f3))
	goto yo
yp:
	a4I = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(kL+DV<<2))) = a4I
	a4M = a4I
	goto fq
yq:
	Rm = Rk
	goto yr
yw:
	f4 = akd
yx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ake = f4 + Rl
	if uint32(Rl+128) <= uint32(ake) {
		goto fr
	}
	cnv = int32(*(*uint8)(unsafe.Add(a, uint32(f4+Rg))))
	cnw = int32(*(*uint8)(unsafe.Add(a, uint32(ake))))
	if cnv != cnw {
		goto fr
	}
	f4 = f4 + 1
	goto yx
fp:
	goto yw
yy:
	if uint32(f4) < 128 {
		goto yt
	}
	a4L = kL + f3&Rh<<3
	cnx = *(*int32)(unsafe.Add(a, uint32(a4L)))
	*(*int32)(unsafe.Add(a, uint32(kL+DV<<2))) = cnx
	cny = *(*int32)(unsafe.Add(a, uint32(a4L)+4))
	a4M = cny
	goto fq
fr:
	goto yy
yu:
	*(*int32)(unsafe.Add(a, uint32(kL+DV<<2))) = f3
	a4N = akf | 1
	a4O = a4N
	a4P = a4N
	a4Q = Ri
	a4R = Rj
	a4S = f4
	goto yv
ye:
	base.MemoryFill(m, aj7+4, int32(0), a4T)
	goto yf
rl:
	cMR = m.G0
	A4 = cMR - 16
	K8 = i + o
	bRF = 7
	K9 = K8 - bRF
	if uint32(bRF) < uint32(o) {
		goto yz
	}
	aGY = i
yA:
	cMS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A5 = int32(1)<<(uint(cMS)%32) - 16
	cMT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cMT < 9 {
		goto yB
	}
	Y8 = 512
yC:
	bRG = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cMU = *(*int32)(unsafe.Add(a, uint32(u)))
	cMV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bRH = i
	aGZ = i + Y8
	ju = y
	bRI = cMU
yD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = bRH
	A6 = bRI
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(W+8) < uint32(K8) {
		goto yE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K8 + A6 - W
	cM2 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cM2 + (ju-y)>>4
	goto c
er:
	cLS = m.G0
	jj = cLS - 16
	KM = i + o
	bQi = 7
	KN = KM - bQi
	if uint32(bQi) < uint32(o) {
		goto yF
	}
	aF1 = i
yG:
	cLT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	AN = int32(1)<<(uint(cLT)%32) - 16
	cLU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cLU < 9 {
		goto yH
	}
	YW = 512
yI:
	bQj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cLV = *(*int32)(unsafe.Add(a, uint32(u)))
	cLW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bQk = i
	jk = y
	bQl = cLV
	aF2 = i + YW
yJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = bQk
	AO = bQl
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(V+8) < uint32(KM) {
		goto yK
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = KM + AO - V
	cL3 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cL3 + (jk-y)>>4
	goto c
es:
	cLd = m.G0
	AB = cLd - 16
	Ks = i + o
	bPf = 7
	Kt = Ks - bPf
	if uint32(bPf) < uint32(o) {
		goto yL
	}
	aFf = i
yM:
	cLe = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	AC = int32(1)<<(uint(cLe)%32) - 16
	cLf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cLf < 9 {
		goto yN
	}
	YK = 512
yO:
	bPg = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cLg = *(*int32)(unsafe.Add(a, uint32(u)))
	cLh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bPh = i
	bPi = cLg
	jc = y
	aFg = i + YK
yP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = bPh
	AD = bPi
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(au+8) < uint32(Ks) {
		goto yQ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Ks + AD - au
	cLo = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cLo + (jc-y)>>4
	goto c
rk:
	cJH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z0 = *(*int32)(unsafe.Add(a, uint32(c)))
	z1 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = z0 + z1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z0 - z1
	Yi = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z0 + Yi
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = z0 - Yi
	Yj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z0 + Yj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z0 - Yj
	z2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z2 + z1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z2 - z1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z2 + Yi
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z2 - Yi
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z2 + Yj
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z2 - Yj
	z3 = i + o
	aDV = z3 - z1
	if uint32(z1) < uint32(o) {
		goto yR
	}
	aDW = i
yS:
	bMd = l0 + 416
	bMe = az + 9163440
	bMf = l0 + 349
	J8 = l0 + 1040
	bMg = z3 - 4
	aDX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bMh = 1
	bMi = aDX + bMh
	dt = bMh<<(uint(cJI)%32) - 16
	if cJH < 9 {
		goto yT
	}
	Yk = 512
yU:
	cJJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aDY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bMj = i
	bMk = cJJ
	i2 = y
	aDZ = i + Yk
yV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = bMj
	z4 = bMk
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U+4) < uint32(z3) {
		goto yW
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z3 + z4 - U
	cLc = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cLc + (i2-y)>>4
	goto c
rj:
	cIc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cId = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	zr = *(*int32)(unsafe.Add(a, uint32(c)))
	XT = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = zr + XT
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = zr - XT
	bJs = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = zr + bJs
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = zr - bJs
	bJt = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = zr + bJt
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = zr - bJt
	zs = i + o
	aCv = zs - XT
	if uint32(XT) < uint32(o) {
		goto yX
	}
	aCw = i
yY:
	bJu = l0 + 416
	bJv = az + 9163440
	bJw = l0 + 349
	bJx = zs - 4
	aCx = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bJy = 1
	bJz = aCx + bJy
	dq = bJy<<(uint(cId)%32) - 16
	if cIc < 9 {
		goto yZ
	}
	XU = 512
y0:
	cIe = *(*int32)(unsafe.Add(a, uint32(u)))
	aCy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJA = i
	aCz = i + XU
	bJB = cIe
	iS = y
y1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = bJA
	zt = bJB
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T+4) < uint32(zs) {
		goto y2
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = zt + zs - T
	cJG = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cJG + (iS-y)>>4
	goto c
ri:
	yT = i + o
	bGN = 3
	aA5 = yT - bGN
	if uint32(bGN) < uint32(o) {
		goto y3
	}
	aA6 = i
y4:
	bGO = l0 + 416
	bGP = az + 9163440
	bGQ = l0 + 349
	bGR = yT - 4
	aA7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bGS = 1
	bGT = aA7 + bGS
	cGH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dn = bGS<<(uint(cGH)%32) - 16
	cGI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cGI < 9 {
		goto y5
	}
	Xv = 512
y6:
	cGJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aA8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bGU = i
	bGV = cGJ
	iI = y
	aA9 = i + Xv
y7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = bGU
	yU = bGV
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(S+4) < uint32(yT) {
		goto y8
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = yU + yT - S
	cIb = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cIb + (iI-y)>>4
	goto c
rh:
	bDV = 7
	Jf = i + o
	Jg = Jf - bDV
	cFn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cFo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cFo < 9 {
		goto y9
	}
	W6 = 512
za:
	azV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cFp = *(*int32)(unsafe.Add(a, uint32(u)))
	azW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bDW = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if bDW < 5 {
		goto fs
	}
	yw = *(*int32)(unsafe.Add(a, uint32(c)))
	bDX = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = yw + bDX
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = yw - bDX
	bDY = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = yw + bDY
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = yw - bDY
	bDZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = yw + bDZ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = yw - bDZ
	if uint32(bDW) < 11 {
		goto fs
	}
	yx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD0 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = yx + bD0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = yx - bD0
	bD1 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = yx + bD1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = yx - bD1
	bD2 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = yx + bD2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = yx - bD2
fs:
	if uint32(bDV) < uint32(o) {
		goto zb
	}
	azX = i
zc:
	dl = int32(1)<<(uint(cFn)%32) - 16
	bD3 = azV + 1
	bD4 = l0 + 416
	bD5 = az + 9163440
	bD6 = l0 + 349
	bD7 = i
	azY = i + W6
	is = y
	bD8 = cFp
zd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = bD7
	yy = bD8
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ab+8) < uint32(Jf) {
		goto ze
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = yy + Jf - ab
	cGG = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cGG + (is-y)>>4
	goto c
rg:
	bA5 = 3
	ya = i + o
	ayN = ya - bA5
	cDV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cDW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cDW < 9 {
		goto zf
	}
	WK = 512
zg:
	ayO = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cDX = *(*int32)(unsafe.Add(a, uint32(u)))
	ayP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bA6 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bA6 < 5 {
		goto ft
	}
	yb = *(*int32)(unsafe.Add(a, uint32(c)))
	bA7 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = yb + bA7
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = yb - bA7
	bA8 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = yb + bA8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = yb - bA8
	bA9 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = yb + bA9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = yb - bA9
	if uint32(bA6) < 11 {
		goto ft
	}
	yc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bBa = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = yc + bBa
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = yc - bBa
	bBb = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = yc + bBb
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = yc - bBb
	bBc = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = yc + bBc
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = yc - bBc
ft:
	if uint32(bA5) < uint32(o) {
		goto zh
	}
	ayQ = i
zi:
	dj = int32(1)<<(uint(cDV)%32) - 16
	bBd = ya - 4
	bBe = ayO + 1
	bBf = l0 + 416
	bBg = az + 9163440
	bBh = l0 + 349
	bBi = i
	bBj = cDX
	ic = y
	ayR = i + WK
zj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = bBi
	yd = bBj
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aa+4) < uint32(ya) {
		goto zk
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = yd + ya - aa
	cFm = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cFm + (ic-y)>>4
	goto c
eq:
	cCP = m.G0
	xO = cCP - 16
	It = i + o
	bzg = 7
	Iu = It - bzg
	if uint32(bzg) < uint32(o) {
		goto zl
	}
	axA = i
zm:
	bzh = l0 + 416
	bzi = az + 9163440
	bzj = l0 + 349
	axB = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bzk = 1
	bzl = axB + bzk
	cCQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dg = bzk<<(uint(cCQ)%32) - 16
	cCR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cCR < 9 {
		goto zn
	}
	Wp = 512
zo:
	cCS = *(*int32)(unsafe.Add(a, uint32(u)))
	axC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bzm = i
	bzn = cCS
	axD = i + Wp
	h1 = y
zp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = bzm
	xP = bzn
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Q+8) < uint32(It) {
		goto zq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = xP + It - Q
	cC4 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cC4 + (h1-y)>>4
	goto c
ep:
	cCa = m.G0
	hT = cCa - 16
	H9 = i + o
	bx7 = 7
	Ia = H9 - bx7
	if uint32(bx7) < uint32(o) {
		goto zr
	}
	awQ = i
zs:
	cCb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xD = int32(1)<<(uint(cCb)%32) - 16
	cCc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cCc < 9 {
		goto zt
	}
	Wf = 512
zu:
	bx8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cCd = *(*int32)(unsafe.Add(a, uint32(u)))
	cCe = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bx9 = i
	bya = cCd
	hU = y
	awR = i + Wf
zv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = bx9
	xE = bya
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ap+8) < uint32(H9) {
		goto zw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = xE + H9 - ap
	cCl = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cCl + (hU-y)>>4
	goto c
eo:
	HQ = i + o
	bv5 = 7
	HR = HQ - bv5
	if uint32(bv5) < uint32(o) {
		goto zx
	}
	avU = i
zy:
	bv6 = l0 + 416
	bv7 = az + 9163440
	bv8 = l0 + 349
	avV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bv9 = 1
	bwa = avV + bv9
	cBa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	df = bv9<<(uint(cBa)%32) - 16
	cBb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cBb < 9 {
		goto zz
	}
	VY = 512
zA:
	cBc = *(*int32)(unsafe.Add(a, uint32(u)))
	avW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bwb = i
	hO = y
	bwc = cBc
	avX = i + VY
zB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = bwb
	xi = bwc
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R+8) < uint32(HQ) {
		goto zC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = HQ + xi - R
	cB9 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cB9 + (hO-y)>>4
	goto c
rf:
	switch f5 - 2 {
	case 0:
		goto eo
	case 1:
		goto ep
	case 2:
		goto eq
	case 3:
		goto zD
	case 4:
		goto zE
	default:
	}
	switch f5 - 35 {
	case 0:
		goto er
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto zF
	case 6:
		goto zG
	case 7:
		goto zH
	default:
	}
	switch f5 - 54 {
	case 0:
		goto es
	case 1:
		goto zI
	default:
	}
	if f5 != 65 {
		goto c
	}
	brN = 7
	He = i + o
	Hf = He - brN
	cy3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cy4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cy4 < 9 {
		goto zJ
	}
	U5 = 512
zK:
	aug = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cy5 = *(*int32)(unsafe.Add(a, uint32(u)))
	U6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	brO = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if brO < 5 {
		goto fu
	}
	wv = *(*int32)(unsafe.Add(a, uint32(c)))
	brP = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = wv + brP
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = wv - brP
	brQ = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = wv + brQ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = wv - brQ
	brR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = wv + brR
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = wv - brR
	if uint32(brO) < 11 {
		goto fu
	}
	ww = *(*int32)(unsafe.Add(a, uint32(c)+4))
	brS = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ww + brS
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ww - brS
	brT = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ww + brT
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ww - brT
	brU = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ww + brU
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ww - brU
fu:
	if uint32(brN) < uint32(o) {
		goto zL
	}
	auh = i
zM:
	b2 = int32(1)<<(uint(cy3)%32) - 16
	brV = 1
	brW = l0 + 212
	brX = l0 + 84
	brY = aug + brV
	brZ = l0 + 416
	br0 = az + 9163440
	br1 = l0 + 349
	br2 = i
	hs = y
	br3 = cy5
	aui = i + U5
zN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = br2
	wx = br3
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(H+8) < uint32(He) {
		goto zO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = wx + He - H
	cA9 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cA9 + (hs-y)>>4
	goto c
zI:
	cxA = m.G0
	vY = cxA - 16
	GD = i + o
	bpf = 7
	GE = GD - bpf
	if uint32(bpf) < uint32(o) {
		goto zP
	}
	asU = i
zQ:
	bpg = l0 + 212
	bph = l0 + 84
	UA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bpi = 1
	cxB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bZ = bpi<<(uint(cxB)%32) - 16
	cxC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cxC < 9 {
		goto zR
	}
	UB = 512
zS:
	bpj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cxD = *(*int32)(unsafe.Add(a, uint32(u)))
	bpk = i
	hf = y
	bpl = cxD
	asV = i + UB
zT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = bpk
	vZ = bpl
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(J+8) < uint32(GD) {
		goto zU
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = GD + vZ - J
	cxK = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cxK + (hf-y)>>4
	goto c
zH:
	cvx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cvy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u4 = *(*int32)(unsafe.Add(a, uint32(c)))
	u5 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u4 + u5
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u4 - u5
	TU = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = u4 + TU
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u4 - TU
	TV = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u4 + TV
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u4 - TV
	u6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u6 + u5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u6 - u5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u6 + TU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u6 - TU
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u6 + TV
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u6 - TV
	u7 = i + o
	aq8 = u7 - u5
	if uint32(u5) < uint32(o) {
		goto zV
	}
	aq9 = i
zW:
	bkY = l0 + 212
	bkZ = l0 + 84
	bk0 = l0 + 416
	bk1 = az + 9163440
	bk2 = l0 + 349
	F5 = l0 + 1040
	TW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ara = 1
	bk3 = u7 - 4
	arb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bk4 = arb + ara
	bX = ara<<(uint(cvy)%32) - 16
	if cvx < 9 {
		goto zX
	}
	TX = 512
zY:
	cvz = *(*int32)(unsafe.Add(a, uint32(u)))
	bk5 = i
	bk6 = cvz
	arc = i + TX
	g3 = y
zZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = bk5
	u8 = bk6
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P+4) < uint32(u7) {
		goto z0
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = u8 + u7 - P
	cxz = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cxz + (g3-y)>>4
	goto c
zG:
	ctv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ctw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	uc = *(*int32)(unsafe.Add(a, uint32(c)))
	Th = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = uc + Th
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = uc - Th
	bgY = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = uc + bgY
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = uc - bgY
	bgZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uc + bgZ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = uc - bgZ
	ud = i + o
	apg = ud - Th
	if uint32(Th) < uint32(o) {
		goto z1
	}
	aph = i
z2:
	bg0 = l0 + 212
	bg1 = l0 + 84
	bg2 = l0 + 416
	bg3 = az + 9163440
	bg4 = l0 + 349
	Ti = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	api = 1
	bg5 = ud - 4
	apj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bg6 = apj + api
	bV = api<<(uint(ctw)%32) - 16
	if ctv < 9 {
		goto z3
	}
	Tj = 512
z4:
	ctx = *(*int32)(unsafe.Add(a, uint32(u)))
	bg7 = i
	apk = i + Tj
	bg8 = ctx
	gR = y
z5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = bg7
	ue = bg8
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(O+4) < uint32(ud) {
		goto z6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ue + ud - O
	cvw = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cvw + (gR-y)>>4
	goto c
zF:
	tl = i + o
	bc4 = 3
	ann = tl - bc4
	if uint32(bc4) < uint32(o) {
		goto z7
	}
	ano = i
z8:
	bc5 = l0 + 212
	bc6 = l0 + 84
	bc7 = l0 + 416
	bc8 = az + 9163440
	bc9 = l0 + 349
	SF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	anp = 1
	bda = tl - 4
	anq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bdb = anq + anp
	crt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bT = anp<<(uint(crt)%32) - 16
	cru = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cru < 9 {
		goto z9
	}
	SG = 512
Aa:
	crv = *(*int32)(unsafe.Add(a, uint32(u)))
	bdc = i
	anr = i + SG
	bdd = crv
	gF = y
Ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = bdc
	tm = bdd
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(N+4) < uint32(tl) {
		goto Ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = tm + tl - N
	ctu = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ctu + (gF-y)>>4
	goto c
zE:
	a8Y = 7
	Ev = i + o
	Ew = Ev - a8Y
	cpC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cpD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cpD < 9 {
		goto Ad
	}
	R1 = 512
Ae:
	alO = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cpE = *(*int32)(unsafe.Add(a, uint32(u)))
	R2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a8Z = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if a8Z < 5 {
		goto fv
	}
	sF = *(*int32)(unsafe.Add(a, uint32(c)))
	a80 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = sF + a80
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = sF - a80
	a81 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = sF + a81
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = sF - a81
	a82 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = sF + a82
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = sF - a82
	if uint32(a8Z) < 11 {
		goto fv
	}
	sG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a83 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = sG + a83
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = sG - a83
	a84 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sG + a84
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = sG - a84
	a85 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = sG + a85
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = sG - a85
fv:
	if uint32(a8Y) < uint32(o) {
		goto Af
	}
	alP = i
Ag:
	bP = int32(1)<<(uint(cpC)%32) - 16
	a86 = 1
	a87 = l0 + 212
	a88 = l0 + 84
	a89 = alO + a86
	a9a = l0 + 416
	a9b = az + 9163440
	a9c = l0 + 349
	a9d = i
	alQ = i + R1
	gn = y
	a9e = cpE
Ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = a9d
	sH = a9e
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Z+8) < uint32(Ev) {
		goto Ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = sH + Ev - Z
	crs = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = crs + (gn-y)>>4
	goto c
zD:
	a4U = 3
	r0 = i + o
	aki = r0 - a4U
	cnD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cnE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cnE < 9 {
		goto Aj
	}
	Ro = 512
Ak:
	akj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cnF = *(*int32)(unsafe.Add(a, uint32(u)))
	Rp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4V = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if a4V < 5 {
		goto fw
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4W = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r1 + a4W
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r1 - a4W
	a4X = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r1 + a4X
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r1 - a4X
	a4Y = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r1 + a4Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r1 - a4Y
	if uint32(a4V) < 11 {
		goto fw
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4Z = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = r2 + a4Z
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r2 - a4Z
	a40 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r2 + a40
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r2 - a40
	a41 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r2 + a41
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r2 - a41
fw:
	if uint32(a4U) < uint32(o) {
		goto Al
	}
	akk = i
Am:
	bL = int32(1)<<(uint(cnD)%32) - 16
	a42 = 1
	a43 = r0 - 4
	a44 = l0 + 212
	a45 = l0 + 84
	a46 = akj + a42
	a47 = l0 + 416
	a48 = az + 9163440
	a49 = l0 + 349
	a5a = i
	akl = i + Ro
	f6 = y
	a5b = cnF
An:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = a5a
	r3 = a5b
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Y+4) < uint32(r0) {
		goto Ao
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = r3 + r0 - Y
	cpB = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cpB + (f6-y)>>4
	goto c
Aj:
	Ro = 64
	goto Ak
Al:
	akk = aki
	goto Am
Ao:
	a5c = Y + Rp
	if uint32(a5c) < uint32(bL) {
		goto Ap
	}
	akm = bL
Aq:
	if uint32(Y) < uint32(bL) {
		goto Ar
	}
	akn = bL
As:
	DW = *(*int32)(unsafe.Add(a, uint32(f)+80))
	Rq = Y & e
	aP = d + Rq
	cnG = *(*int32)(unsafe.Add(a, uint32(aP)))
	cnH = *(*int32)(unsafe.Add(a, uint32(f)+56))
	a5d = int32(uint32(cnG*506832829) >> (uint(cnH) % 32))
	cnI = *(*int32)(unsafe.Add(a, uint32(f)+64))
	a5e = DW + a5d<<(uint(cnI)%32)<<2
	cnJ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cnJ == 0 {
		goto At
	}
	ako = 0
	if Y == ako {
		goto Au
	}
	a5g = 1
	a5h = int32(*(*uint8)(unsafe.Add(a, uint32(d+(Y-a5g)&e))))
	if Y == a5g {
		akp = ako
		Rr = a5h
		goto fx
	}
	cnK = int32(*(*uint8)(unsafe.Add(a, uint32(d+(Y-2)&e))))
	akp = cnK
	Rr = a5h
fx:
	cnL = int32(*(*uint8)(unsafe.Add(a, uint32(akp+a48))))
	cnM = int32(*(*uint8)(unsafe.Add(a, uint32(Rr+D))))
	cnN = int32(*(*uint8)(unsafe.Add(a, uint32(a49+(cnL|cnM)))))
	a5i = Rr
	akq = cnN
Av:
	DX = *(*int32)(unsafe.Add(a, uint32(a47+akq<<2)))
	DY = *(*int32)(unsafe.Add(a, uint32(f)+76))
	Rs = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	kM = r0 - Y
	akr = aP + kM
	a5j = akr - 4
	cnO = *(*int32)(unsafe.Add(a, uint32(f)+68))
	Rt = 0
	dR = Rt
	dS = Rt
	cB = 1060
	kN = Rt
	bM = Rt
Aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cnO == kN {
		goto fy
	}
	aks = *(*int32)(unsafe.Add(a, uint32(c+kN<<2)))
	if uint32(akn) < uint32(aks) {
		f8 = dR
		f9 = dS
		ga = cB
		gb = bM
		goto g
	}
	a5k = Y - aks
	if uint32(Y) <= uint32(a5k) {
		f8 = dR
		f9 = dS
		ga = cB
		gb = bM
		goto g
	}
	a5l = bM + Rq
	if uint32(e) < uint32(a5l) {
		goto fy
	}
	a5m = a5k & e
	a5n = a5m + bM
	if uint32(e) < uint32(a5n) {
		f8 = dR
		f9 = dS
		ga = cB
		gb = bM
		goto g
	}
	cnP = int32(*(*uint8)(unsafe.Add(a, uint32(a5l+d))))
	cnQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+a5n))))
	if cnP != cnQ {
		f8 = dR
		f9 = dS
		ga = cB
		gb = bM
		goto g
	}
	a5o = a5m + d
	DZ = 0
	akt = 936
Ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5p = DZ + aP
	if uint32(a5j) < uint32(a5p) {
		goto fz
	}
	cnR = *(*int32)(unsafe.Add(a, uint32(a5p)))
	cnS = *(*int32)(unsafe.Add(a, uint32(DZ+a5o)))
	if cnR != cnS {
		goto fz
	}
	DZ = DZ + 4
	akt = akt + 540
	goto Ax
Ap:
	akm = a5c
	goto Aq
Ar:
	akn = Y
	goto As
At:
	a5f = 0
	a5i = a5f
	akq = a5f
	goto Av
Au:
	akp = ako
	Rr = 0
	goto fx
Ay:
	a5u = DY + a5d<<1
	D0 = int32(*(*uint16)(unsafe.Add(a, uint32(a5u))))
	a5v = *(*int32)(unsafe.Add(a, uint32(f)+52))
	a5w = D0 - a5v
	if uint32(a5w) <= uint32(D0) {
		goto Az
	}
	a5x = 0
AA:
	a5y = 3
	if uint32(bM) <= uint32(a5y) {
		goto AB
	}
	a5z = bM
AC:
	a5A = *(*int32)(unsafe.Add(a, uint32(f)+60))
	akv = dR
	akw = dS
	a5B = D0
	Rv = cB
	akx = a5z
AD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5C = akx + Rq
	r4 = a5B
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(r4) <= uint32(a5x) {
		goto fA
	}
	r5 = r4 - 1
	a5D = *(*int32)(unsafe.Add(a, uint32(a5e+a5A&r5<<2)))
	aky = Y - a5D
	if base.B2i32(uint32(e) < uint32(a5C))|base.B2i32(uint32(akn) < uint32(aky)) != 0 {
		goto fA
	}
	a5E = a5D & e
	a5F = a5E + akx
	if uint32(e) < uint32(a5F) {
		r4 = r5
		goto bT
	}
	cnV = *(*int32)(unsafe.Add(a, uint32(d+a5C-3)))
	cnW = *(*int32)(unsafe.Add(a, uint32(a5F+d-3)))
	if cnV != cnW {
		r4 = r5
		goto bT
	}
	a5G = a5E + d
	D1 = 0
	akz = 960
AE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5H = D1 + aP
	if uint32(a5j) < uint32(a5H) {
		goto fB
	}
	cnX = *(*int32)(unsafe.Add(a, uint32(a5H)))
	cnY = *(*int32)(unsafe.Add(a, uint32(D1+a5G)))
	if cnX != cnY {
		goto fB
	}
	D1 = D1 + 4
	akz = akz + 540
	goto AE
fy:
	goto Ay
g:
	dR = f8
	dS = f9
	cB = ga
	kN = kN + 1
	bM = gb
	goto Aw
AF:
	f7 = DZ
	Ru = akt
AG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5q = f7 + aP
	if uint32(akr) <= uint32(a5q) {
		goto fC
	}
	cnT = int32(*(*uint8)(unsafe.Add(a, uint32(f7+a5o))))
	cnU = int32(*(*uint8)(unsafe.Add(a, uint32(a5q))))
	if cnT != cnU {
		goto fC
	}
	f7 = f7 + 1
	Ru = Ru + 135
	goto AG
fz:
	goto AF
AH:
	a5r = 2
	if (base.B2i32(f7 != a5r)|base.B2i32(1 < uint32(kN)))&base.B2i32(uint32(f7) <= uint32(a5r)) != 0 {
		f8 = dR
		f9 = dS
		ga = cB
		gb = bM
		goto g
	}
	a5s = Ru + 39
	if uint32(a5s) <= uint32(cB) {
		f8 = dR
		f9 = dS
		ga = cB
		gb = bM
		goto g
	}
	a5t = 14
	if kN != 0 {
		goto AI
	}
	aku = a5s
AJ:
	if uint32(aku) <= uint32(cB) {
		f8 = dR
		f9 = dS
		ga = cB
		gb = bM
		goto g
	}
	f8 = f7
	f9 = aks
	ga = aku
	gb = f7
	goto g
fC:
	goto AH
AI:
	aku = Ru - int32(base.Ui32(int32(117264))>>(uint(kN&a5t)%32))&a5t
	goto AJ
Az:
	a5x = a5w
	goto AA
AB:
	a5z = a5y
	goto AC
AK:
	akv = kO
	akw = aky
	a5B = r5
	Rv = a5J
	akx = kO
	goto AD
AL:
	cn1 = D0 + 1
	*(*uint16)(unsafe.Add(a, uint32(a5u))) = uint16(cn1)
	*(*int32)(unsafe.Add(a, uint32(a5e+D0&a5A<<2))) = Y
	if Rv != 1060 {
		a5Z = Rv
		goto fD
	}
	a5K = 1060
	Rw = *(*int32)(unsafe.Add(a, uint32(f)+72))
	a5L = *(*int32)(unsafe.Add(a, uint32(Rw)+24))
	a5M = *(*int32)(unsafe.Add(a, uint32(Rw)+20))
	if uint32(a5L) < uint32(int32(uint32(a5M)>>7)) {
		a5Z = a5K
		goto fD
	}
	cn2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	cn3 = *(*int32)(unsafe.Add(a, uint32(DX)+28))
	a5N = 0
	kP = akv
	kQ = akw
	kR = a5L
	gc = a5K
	kS = a5N
	Rx = int32(uint32(cn2*506832829)>>17) & 32766
	akB = a5N
	a5O = a5M
AM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if akB == 2 {
		a50 = kP
		a51 = kQ
		a52 = gc
		a53 = kS
		goto fE
	}
	a5P = a5O + 1
	*(*int32)(unsafe.Add(a, uint32(Rw)+20)) = a5P
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Rx+cn3))))
	if base.B2i32(dT == 0)|base.B2i32(uint32(kM) < uint32(dT)) != 0 {
		r6 = kP
		r7 = kQ
		r8 = kR
		r9 = gc
		sa = kS
		goto u
	}
	akC = *(*int32)(unsafe.Add(a, uint32(DX)))
	cn4 = *(*int32)(unsafe.Add(a, uint32(akC)+164))
	a5Q = dT << 2
	cn5 = *(*int32)(unsafe.Add(a, uint32(akC+a5Q)+32))
	cn6 = *(*int32)(unsafe.Add(a, uint32(DX)+24))
	a5R = int32(*(*uint16)(unsafe.Add(a, uint32(cn6+Rx<<1))))
	akD = cn4 + cn5 + a5R*dT
	a5S = akD + dT
	a5T = 0
	D2 = a5T
	akE = -960
	akF = a5T - a5Q
	akG = dT * 6
AN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5U = D2 + akD
	if uint32(a5S-4) < uint32(a5U) {
		goto fF
	}
	cn7 = *(*int32)(unsafe.Add(a, uint32(a5U)))
	cn8 = *(*int32)(unsafe.Add(a, uint32(D2+aP)))
	if cn7 != cn8 {
		goto fF
	}
	D2 = D2 + 4
	akE = akE - 540
	akF = akF + 16
	akG = akG - 24
	goto AN
fA:
	goto AL
AO:
	kO = D1
	akA = akz
AP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5I = kO + aP
	if uint32(akr) <= uint32(a5I) {
		goto fG
	}
	cnZ = int32(*(*uint8)(unsafe.Add(a, uint32(kO+a5G))))
	cn0 = int32(*(*uint8)(unsafe.Add(a, uint32(a5I))))
	if cnZ != cn0 {
		goto fG
	}
	kO = kO + 1
	akA = akA + 135
	goto AP
fB:
	goto AO
AQ:
	if uint32(kO) < 4 {
		r4 = r5
		goto bT
	}
	a5J = (base.I32_clz(aky)^31)*-30 + akA
	if uint32(a5J) <= uint32(Rv) {
		r4 = r5
		goto bT
	}
	goto AK
fG:
	goto AQ
fE:
	akL = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a54 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Ry = a50
	akM = a51
	Rz = a52
	akN = a53
	RA = 0
AR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if RA != a54 {
		goto AS
	}
	if 1061 <= uint32(Rz) {
		goto AT
	}
	a8J = 1
	alL = r3 + a8J
	Eu = Y + a8J
	if uint32(Eu) <= uint32(akl) {
		Y = Eu
		r3 = alL
		goto c6
	}
	if uint32(akl+Ro<<2) < uint32(Eu) {
		goto AU
	}
	a8S = Y + 9
	if uint32(a8S) < uint32(aki) {
		goto AV
	}
	a8T = aki
AW:
	sE = Eu
	alN = alL
AX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a8T) <= uint32(sE) {
		Y = sE
		r3 = alN
		goto c6
	}
	cpw = *(*int32)(unsafe.Add(a, uint32(d+sE&e)))
	cpx = *(*int32)(unsafe.Add(a, uint32(f)+56))
	a8U = int32(uint32(cpw*506832829) >> (uint(cpx) % 32))
	a8V = 1
	a8W = DY + a8U<<(uint(a8V)%32)
	a8X = int32(*(*uint16)(unsafe.Add(a, uint32(a8W))))
	cpy = a8X + a8V
	*(*uint16)(unsafe.Add(a, uint32(a8W))) = uint16(cpy)
	cpz = *(*int32)(unsafe.Add(a, uint32(f)+60))
	R0 = 2
	cpA = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(DW+a8X&cpz<<(uint(R0)%32)+a8U<<(uint(cpA)%32)<<(uint(R0)%32)))) = sE
	sE = sE + R0
	alN = alN + R0
	goto AX
fD:
	a50 = akv
	a51 = akw
	a52 = a5Z
	a53 = 0
	goto fE
u:
	a5Y = 1
	kP = r6
	kQ = r7
	kR = r8
	gc = r9
	kS = sa
	Rx = Rx + a5Y
	akB = akB + a5Y
	a5O = a5P
	goto AM
AY:
	gd = D2
	akH = akE
	akI = akF
	akJ = akG
AZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5V = gd + akD
	if uint32(a5S) <= uint32(a5V) {
		goto fH
	}
	cn9 = int32(*(*uint8)(unsafe.Add(a, uint32(gd+aP))))
	coa = int32(*(*uint8)(unsafe.Add(a, uint32(a5V))))
	if cn9 != coa {
		goto fH
	}
	gd = gd + 1
	akH = akH - 135
	akI = akI + 4
	akJ = akJ - 6
	goto AZ
fF:
	goto AY
A0:
	if gd == 0 {
		r6 = kP
		r7 = kQ
		r8 = kR
		r9 = gc
		sa = kS
		goto u
	}
	cob = *(*int32)(unsafe.Add(a, uint32(DX)+8))
	if uint32(cob+gd) <= uint32(dT) {
		r6 = kP
		r7 = kQ
		r8 = kR
		r9 = gc
		sa = kS
		goto u
	}
	c69 = *(*int64)(unsafe.Add(a, uint32(DX)+16))
	coc = int32(*(*uint8)(unsafe.Add(a, uint32(akC+dT))))
	akK = int32(int64(akm+a46+a5R) + int64((base.I32_wrap_i64(int64(uint64(c69)>>(uint(base.I64_extend_i32_u(akJ))%64)))&63-akI)<<(uint(coc)%32)))
	if uint32(Rs) < uint32(akK) {
		r6 = kP
		r7 = kQ
		r8 = kR
		r9 = gc
		sa = kS
		goto u
	}
	a5W = (base.I32_clz(akK)^31)*-30 - akH
	if uint32(a5W) < uint32(gc) {
		r6 = kP
		r7 = kQ
		r8 = kR
		r9 = gc
		sa = kS
		goto u
	}
	a5X = kR + 1
	*(*int32)(unsafe.Add(a, uint32(Rw)+24)) = a5X
	r6 = gd
	r7 = akK
	r8 = a5X
	r9 = a5W
	sa = dT - gd
	goto u
fH:
	goto A0
A1:
	Ry = a6m
	akM = a6n
	Rz = akS
	akN = a6o
	RA = RA + 1
	goto AR
AS:
	sb = 2
	a55 = RA << (uint(sb) % 32)
	kT = *(*int32)(unsafe.Add(a, uint32(a45+a55)))
	a56 = kT + 24
	RB = 1
	a57 = *(*int32)(unsafe.Add(a, uint32(kT)+20))
	a58 = a56 + RB<<(uint(a57)%32)<<(uint(sb)%32)
	c7a = *(*int64)(unsafe.Add(a, uint32(aP)))
	a59 = 64
	cod = *(*int32)(unsafe.Add(a, uint32(kT)+12))
	a6a = *(*int32)(unsafe.Add(a, uint32(kT)+16))
	a6b = base.I32_wrap_i64(int64(uint64(c7a&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(a59-cod))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(a59-a6a)) % 64)))
	a6c = int32(*(*uint16)(unsafe.Add(a, uint32(a58+a6b<<(uint(RB)%32)))))
	a6d = a58 + RB<<(uint(a6a)%32)<<(uint(RB)%32)
	coe = *(*int32)(unsafe.Add(a, uint32(a56+int32(base.Ui32(int32(-1))>>(uint(32-a57)%32))&a6b<<(uint(sb)%32))))
	cof = *(*int32)(unsafe.Add(a, uint32(a55+a44)))
	RC = akL + akm - cof
	akO = *(*int32)(unsafe.Add(a, uint32(kT)+8))
	cog = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	a6e = a6d + cog<<(uint(sb)%32)
	coh = *(*int32)(unsafe.Add(a, uint32(kT)))
	if coh != -558043680 {
		goto A2
	}
	akP = a6e
A3:
	sc = Ry
	dU = Ry
	sd = akM
	ge = Rz
	se = akN
	sf = 0
A4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sf != 4 {
		goto A5
	}
	a6k = 3
	if uint32(dU) <= uint32(a6k) {
		goto A6
	}
	a6l = dU
A7:
	a6m = sc
	a6n = sd
	RE = a6l
	akS = ge
	a6o = se
	a6p = a6d + coe<<(uint(sb)%32) + a6c<<(uint(sb)%32)
	a6q = base.B2i32(a6c == 65535)
A8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6r = RE + Rq
	kU = a6p
	sh = a6q
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sh != 0 {
		goto A1
	}
	a6s = *(*int32)(unsafe.Add(a, uint32(kU)))
	si = kU + 4
	sj = a6s & -2147483648
	akT = a6s & 2147483647
	akU = RC - akT
	if base.B2i32(uint32(e) < uint32(a6r))|base.B2i32(uint32(Rs) < uint32(akU)) != 0 {
		kU = si
		sh = sj
		goto at
	}
	a6t = akO - akT
	if uint32(a6t) < uint32(kM) {
		goto A9
	}
	akV = kM
Ba:
	if uint32(akV) <= uint32(RE) {
		kU = si
		sh = sj
		goto at
	}
	col = *(*int32)(unsafe.Add(a, uint32(d+a6r-3)))
	akW = akT + akP
	com = *(*int32)(unsafe.Add(a, uint32(akW+RE-3)))
	if col != com {
		kU = si
		sh = sj
		goto at
	}
	a6u = aP + akV
	D3 = 0
	akX = 960
Bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6v = D3 + aP
	if uint32(a6u-4) < uint32(a6v) {
		goto fI
	}
	con = *(*int32)(unsafe.Add(a, uint32(a6v)))
	coo = *(*int32)(unsafe.Add(a, uint32(D3+akW)))
	if con != coo {
		goto fI
	}
	D3 = D3 + 4
	akX = akX + 540
	goto Bb
A2:
	coi = *(*int32)(unsafe.Add(a, uint32(a6e)))
	akP = coi
	goto A3
au:
	sc = D5
	dU = D6
	sd = D7
	ge = D8
	se = D9
	sf = sf + 1
	goto A4
fJ:
	RF = akQ
	D4 = 0
Bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6y = akR + D4
	if uint32(a6i) <= uint32(a6y) {
		goto fK
	}
	cor = int32(*(*uint8)(unsafe.Add(a, uint32(sg+a6j+D4))))
	cos = int32(*(*uint8)(unsafe.Add(a, uint32(a6y))))
	if cor != cos {
		goto fK
	}
	RF = RF + 135
	D4 = D4 + 1
	goto Bc
A5:
	RD = *(*int32)(unsafe.Add(a, uint32(c+sf<<2)))
	if base.B2i32(uint32(RD) <= uint32(RC-akO))|base.B2i32(uint32(RC) < uint32(RD)) != 0 {
		D5 = sc
		D6 = dU
		D7 = sd
		D8 = ge
		D9 = se
		goto au
	}
	a6f = RC - RD
	a6g = akO - a6f
	if uint32(a6g) < uint32(kM) {
		goto Bd
	}
	a6h = kM
Be:
	a6i = aP + a6h
	a6j = a6f + akP
	sg = 0
	akQ = 936
Bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	akR = sg + aP
	if uint32(a6i-4) < uint32(akR) {
		goto fJ
	}
	coj = *(*int32)(unsafe.Add(a, uint32(akR)))
	cok = *(*int32)(unsafe.Add(a, uint32(sg+a6j)))
	if coj != cok {
		goto fJ
	}
	sg = sg + 4
	akQ = akQ + 540
	goto Bf
Bd:
	a6h = a6g
	goto Be
A6:
	a6l = a6k
	goto A7
Bg:
	a6m = kV
	a6n = akU
	RE = kV
	akS = a6x
	a6o = 0
	a6p = si
	a6q = sj
	goto A8
A9:
	akV = a6t
	goto Ba
Bh:
	kV = D3
	akY = akX
Bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6w = kV + aP
	if uint32(a6u) <= uint32(a6w) {
		goto fL
	}
	cop = int32(*(*uint8)(unsafe.Add(a, uint32(kV+akW))))
	coq = int32(*(*uint8)(unsafe.Add(a, uint32(a6w))))
	if cop != coq {
		goto fL
	}
	kV = kV + 1
	akY = akY + 135
	goto Bi
fI:
	goto Bh
Bj:
	if uint32(kV) < 4 {
		kU = si
		sh = sj
		goto at
	}
	a6x = (base.I32_clz(akU)^31)*-30 + akY
	if uint32(a6x) <= uint32(akS) {
		kU = si
		sh = sj
		goto at
	}
	goto Bg
fL:
	goto Bj
Bk:
	RG = sg + D4
	if uint32(RG) < 2 {
		D5 = sc
		D6 = dU
		D7 = sd
		D8 = ge
		D9 = se
		goto au
	}
	a6z = RF + 39
	if uint32(a6z) <= uint32(ge) {
		D5 = sc
		D6 = dU
		D7 = sd
		D8 = ge
		D9 = se
		goto au
	}
	if sf != 0 {
		goto Bl
	}
	akZ = a6z
Bm:
	if uint32(akZ) <= uint32(ge) {
		D5 = sc
		D6 = dU
		D7 = sd
		D8 = ge
		D9 = se
		goto au
	}
	if uint32(dU) < uint32(RG) {
		goto Bn
	}
	a6A = dU
Bo:
	D5 = RG
	D6 = a6A
	D7 = RD
	D8 = akZ
	D9 = 0
	goto au
fK:
	goto Bk
Bl:
	akZ = RF - int32(base.Ui32(int32(117264))>>(uint(sf&2)%32))&4
	goto Bm
Bn:
	a6A = RG
	goto Bo
AT:
	cot = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cou = *(*int32)(unsafe.Add(a, uint32(f)+68))
	cov = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cow = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ak0 = Ry
	a6B = akM
	sk = Y
	a6C = Rz
	a6D = akN
	a6E = akq
	a6F = kM
	RH = Y + (Rp + a42)
	ak1 = r3
	ak2 = a5i
	ak3 = 0
Bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak4 = 1
	a6G = ak0 - ak4
	dV = a6F - ak4
	cC = sk + ak4
	a6H = cC + Rp
	if uint32(a6H) < uint32(bL) {
		goto Bq
	}
	Ea = bL
Br:
	if uint32(a6G) < uint32(dV) {
		goto Bs
	}
	a6I = dV
Bt:
	cox = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cox < 5 {
		goto Bu
	}
	a6J = 0
Bv:
	RI = cC & e
	aQ = d + RI
	coy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	a6K = int32(uint32(coy*506832829) >> (uint(cow) % 32))
	a6L = DW + a6K<<(uint(cov)%32)<<2
	if uint32(cC) < uint32(bL) {
		goto Bw
	}
	ak5 = bL
Bx:
	if uint32(RH) < uint32(bL) {
		goto By
	}
	a6M = bL
Bz:
	coz = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if coz != 0 {
		goto BA
	}
	ak6 = a6E
	a6O = ak2
BB:
	Eb = *(*int32)(unsafe.Add(a, uint32(a47+ak6<<2)))
	ak7 = dV + aQ
	a6P = ak7 - 4
	ak8 = 0
	cD = 1060
	dW = ak8
	dX = ak8
	kW = ak8
	bN = a6J
BC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kW == cou {
		goto fM
	}
	ak9 = *(*int32)(unsafe.Add(a, uint32(c+kW<<2)))
	if uint32(ak5) < uint32(ak9) {
		gg = cD
		gh = dW
		gi = dX
		gj = bN
		goto h
	}
	a6Q = cC - ak9
	if uint32(cC) <= uint32(a6Q) {
		gg = cD
		gh = dW
		gi = dX
		gj = bN
		goto h
	}
	a6R = bN + RI
	if uint32(e) < uint32(a6R) {
		goto fM
	}
	a6S = a6Q & e
	a6T = a6S + bN
	if uint32(e) < uint32(a6T) {
		gg = cD
		gh = dW
		gi = dX
		gj = bN
		goto h
	}
	coD = int32(*(*uint8)(unsafe.Add(a, uint32(a6R+d))))
	coE = int32(*(*uint8)(unsafe.Add(a, uint32(d+a6T))))
	if coD != coE {
		gg = cD
		gh = dW
		gi = dX
		gj = bN
		goto h
	}
	a6U = a6S + d
	Ec = 0
	ala = 936
BD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6V = Ec + aQ
	if uint32(a6P) < uint32(a6V) {
		goto fN
	}
	coF = *(*int32)(unsafe.Add(a, uint32(a6V)))
	coG = *(*int32)(unsafe.Add(a, uint32(Ec+a6U)))
	if coF != coG {
		goto fN
	}
	Ec = Ec + 4
	ala = ala + 540
	goto BD
Bq:
	Ea = a6H
	goto Br
Bs:
	a6I = a6G
	goto Bt
Bu:
	a6J = a6I
	goto Bv
Bw:
	ak5 = cC
	goto Bx
By:
	a6M = RH
	goto Bz
BA:
	coA = int32(*(*uint8)(unsafe.Add(a, uint32(ak2+a48))))
	a6N = int32(*(*uint8)(unsafe.Add(a, uint32(d+sk&e))))
	coB = int32(*(*uint8)(unsafe.Add(a, uint32(D+a6N))))
	coC = int32(*(*uint8)(unsafe.Add(a, uint32(a49+(coA|coB)))))
	ak6 = coC
	a6O = a6N
	goto BB
BE:
	a60 = DY + a6K<<1
	Ed = int32(*(*uint16)(unsafe.Add(a, uint32(a60))))
	a61 = Ed - a5v
	if uint32(a61) <= uint32(Ed) {
		goto BF
	}
	a62 = 0
BG:
	a63 = 3
	if uint32(bN) <= uint32(a63) {
		goto BH
	}
	a64 = bN
BI:
	RK = cD
	alc = dW
	ald = dX
	a65 = Ed
	ale = a64
BJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a66 = ale + RI
	sl = a65
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(sl) <= uint32(a62) {
		goto fO
	}
	sm = sl - 1
	coJ = *(*int32)(unsafe.Add(a, uint32(f)+60))
	a67 = *(*int32)(unsafe.Add(a, uint32(a6L+sm&coJ<<2)))
	alf = cC - a67
	if base.B2i32(uint32(e) < uint32(a66))|base.B2i32(uint32(ak5) < uint32(alf)) != 0 {
		goto fO
	}
	a68 = a67 & e
	a69 = a68 + ale
	if uint32(e) < uint32(a69) {
		sl = sm
		goto bU
	}
	coK = *(*int32)(unsafe.Add(a, uint32(d+a66-3)))
	coL = *(*int32)(unsafe.Add(a, uint32(a69+d-3)))
	if coK != coL {
		sl = sm
		goto bU
	}
	a7a = a68 + d
	Ee = 0
	alg = 960
BK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7b = Ee + aQ
	if uint32(a6P) < uint32(a7b) {
		goto fP
	}
	coM = *(*int32)(unsafe.Add(a, uint32(a7b)))
	coN = *(*int32)(unsafe.Add(a, uint32(Ee+a7a)))
	if coM != coN {
		goto fP
	}
	Ee = Ee + 4
	alg = alg + 540
	goto BK
fM:
	goto BE
h:
	cD = gg
	dW = gh
	dX = gi
	kW = kW + 1
	bN = gj
	goto BC
BL:
	gf = Ec
	RJ = ala
BM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6W = gf + aQ
	if uint32(ak7) <= uint32(a6W) {
		goto fQ
	}
	coH = int32(*(*uint8)(unsafe.Add(a, uint32(gf+a6U))))
	coI = int32(*(*uint8)(unsafe.Add(a, uint32(a6W))))
	if coH != coI {
		goto fQ
	}
	gf = gf + 1
	RJ = RJ + 135
	goto BM
fN:
	goto BL
BN:
	a6X = 2
	if (base.B2i32(gf != a6X)|base.B2i32(1 < uint32(kW)))&base.B2i32(uint32(gf) <= uint32(a6X)) != 0 {
		gg = cD
		gh = dW
		gi = dX
		gj = bN
		goto h
	}
	a6Y = RJ + 39
	if uint32(a6Y) <= uint32(cD) {
		gg = cD
		gh = dW
		gi = dX
		gj = bN
		goto h
	}
	a6Z = 14
	if kW != 0 {
		goto BO
	}
	alb = a6Y
BP:
	if uint32(alb) <= uint32(cD) {
		gg = cD
		gh = dW
		gi = dX
		gj = bN
		goto h
	}
	gg = alb
	gh = gf
	gi = ak9
	gj = gf
	goto h
fQ:
	goto BN
BO:
	alb = RJ - int32(base.Ui32(int32(117264))>>(uint(kW&a6Z)%32))&a6Z
	goto BP
BF:
	a62 = a61
	goto BG
BH:
	a64 = a63
	goto BI
BQ:
	RK = a7d
	alc = kX
	ald = alf
	a65 = sm
	ale = kX
	goto BJ
BR:
	coQ = Ed + 1
	*(*uint16)(unsafe.Add(a, uint32(a60))) = uint16(coQ)
	*(*int32)(unsafe.Add(a, uint32(a6L+Ed&cot<<2))) = cC
	if RK != 1060 {
		a7t = RK
		goto fR
	}
	a7e = 1060
	RL = *(*int32)(unsafe.Add(a, uint32(f)+72))
	a7f = *(*int32)(unsafe.Add(a, uint32(RL)+24))
	a7g = *(*int32)(unsafe.Add(a, uint32(RL)+20))
	if uint32(a7f) < uint32(int32(uint32(a7g)>>7)) {
		a7t = a7e
		goto fR
	}
	coR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	coS = *(*int32)(unsafe.Add(a, uint32(Eb)+28))
	a7h = 0
	gk = a7e
	kY = alc
	kZ = ald
	k0 = a7h
	RM = int32(uint32(coR*506832829)>>17) & 32766
	ali = a7h
	a7i = a7g
	k1 = a7f
BS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ali == 2 {
		a7u = gk
		a7v = kY
		a7w = kZ
		a7x = k0
		goto fS
	}
	a7j = a7i + 1
	*(*int32)(unsafe.Add(a, uint32(RL)+20)) = a7j
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(RM+coS))))
	if base.B2i32(dY == 0)|base.B2i32(uint32(dV) < uint32(dY)) != 0 {
		sn = gk
		so = kY
		sp = kZ
		sq = k0
		sr = k1
		goto v
	}
	alj = *(*int32)(unsafe.Add(a, uint32(Eb)))
	coT = *(*int32)(unsafe.Add(a, uint32(alj)+164))
	a7k = dY << 2
	coU = *(*int32)(unsafe.Add(a, uint32(alj+a7k)+32))
	coV = *(*int32)(unsafe.Add(a, uint32(Eb)+24))
	a7l = int32(*(*uint16)(unsafe.Add(a, uint32(coV+RM<<1))))
	alk = coT + coU + a7l*dY
	a7m = alk + dY
	a7n = 0
	Ef = a7n
	all = -960
	alm = a7n - a7k
	aln = dY * 6
BT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7o = Ef + alk
	if uint32(a7m-4) < uint32(a7o) {
		goto fT
	}
	coW = *(*int32)(unsafe.Add(a, uint32(a7o)))
	coX = *(*int32)(unsafe.Add(a, uint32(Ef+aQ)))
	if coW != coX {
		goto fT
	}
	Ef = Ef + 4
	all = all - 540
	alm = alm + 16
	aln = aln - 24
	goto BT
fO:
	goto BR
BU:
	kX = Ee
	alh = alg
BV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7c = kX + aQ
	if uint32(ak7) <= uint32(a7c) {
		goto fU
	}
	coO = int32(*(*uint8)(unsafe.Add(a, uint32(kX+a7a))))
	coP = int32(*(*uint8)(unsafe.Add(a, uint32(a7c))))
	if coO != coP {
		goto fU
	}
	kX = kX + 1
	alh = alh + 135
	goto BV
fP:
	goto BU
BW:
	if uint32(kX) < 4 {
		sl = sm
		goto bU
	}
	a7d = (base.I32_clz(alf)^31)*-30 + alh
	if uint32(a7d) <= uint32(RK) {
		sl = sm
		goto bU
	}
	goto BQ
fU:
	goto BW
fS:
	RN = a7u
	ss = a7v
	Eg = a7w
	Eh = a7x
	RO = 0
BX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if RO != a54 {
		goto BY
	}
	if uint32(RN) < uint32(a6C+175) {
		goto BZ
	}
	alE = ak1 + 1
	if 2 < uint32(ak3) {
		k5 = ss
		ak = Eg
		Eq = cC
		RU = Eh
		bO = alE
		RV = Ea
		goto fV
	}
	a76 = 1
	if uint32(sk+5) < uint32(r0) {
		ak0 = ss
		a6B = Eg
		sk = cC
		a6C = RN
		a6D = Eh
		a6E = ak6
		a6F = dV
		RH = RH + a76
		ak1 = alE
		ak2 = a6O
		ak3 = ak3 + a76
		goto Bp
	}
	k5 = ss
	ak = Eg
	Eq = cC
	RU = Eh
	bO = alE
	RV = Ea
fV:
	cph = base.B2i32(uint32(RV+akj) < uint32(ak))
	if uint32(RV+akj) < uint32(ak) {
		goto fW
	}
	a77 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == a77 {
		k7 = 0
		goto bV
	}
	a78 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a78 == ak {
		c4 = 1
		goto av
	}
	a79 = ak + 3
	a8a = a79 - a77
	if uint32(a8a) <= 6 {
		goto B0
	}
	a8b = a79 - a78
	if uint32(a8b) <= 6 {
		goto B1
	}
	cpi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cpi == ak {
		c4 = 2
		goto av
	}
	cpj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ak != cpj {
		goto fW
	}
	c4 = 3
av:
	if base.B2i32(c4 == 0)|cph != 0 {
		k7 = c4
		goto bV
	}
	c7d = *(*int64)(unsafe.Add(a, uint32(c)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k6
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c7d
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	a8c = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if a8c < 5 {
		k7 = c4
		goto bV
	}
	a8d = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ak + a8d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ak - a8d
	a8e = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ak + a8e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak - a8e
	a8f = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak + a8f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak - a8f
	if uint32(a8c) < 11 {
		k7 = c4
		goto bV
	}
	a8g = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k6 + a8g
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k6 - a8g
	a8h = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k6 + a8h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k6 - a8h
	a8i = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k6 + a8i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k6 - a8i
	k7 = c4
bV:
	*(*int32)(unsafe.Add(a, uint32(f6))) = bO
	*(*int32)(unsafe.Add(a, uint32(f6)+4)) = k5 | RU<<25
	a8j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a8k = a8j + 16
	if uint32(a8k) <= uint32(k7) {
		goto B2
	}
	alG = k7
	a8p = 0
B3:
	*(*int32)(unsafe.Add(a, uint32(f6)+8)) = a8p
	*(*uint16)(unsafe.Add(a, uint32(f6)+14)) = uint16(alG)
	sC = k5 + RU
	cpk = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cpk + bO
	if uint32(bO) <= 5 {
		k8 = bO
		goto bW
	}
	if uint32(bO) <= 129 {
		goto B4
	}
	if uint32(bO) <= 2113 {
		k8 = base.I32_clz(bO-66) ^ 31 + 10
		goto bW
	}
	if uint32(bO) < 6210 {
		k8 = 21
		goto bW
	}
	if uint32(bO) < 22594 {
		goto B5
	}
	a8u = 23
B6:
	k8 = a8u
bW:
	if uint32(sC) <= 9 {
		k9 = sC - 2
		goto c7
	}
	if uint32(sC) <= 133 {
		goto B7
	}
	if 2117 < uint32(sC) {
		k9 = 23
		goto c7
	}
	k9 = base.I32_clz(sC-70) ^ 31 + 12
c7:
	if alG&1023|base.B2i32(7 < uint32(k8&65535))|base.B2i32(15 < uint32(k9&65535)) == 0 {
		goto B8
	}
	a8y = 65528
	alH = 3
	a8z = int32(uint32(k8&a8y)>>(uint(alH)%32))*alH + int32(uint32(k9&a8y)>>(uint(alH)%32))
	a8A = a8z<<6 + int32(base.Ui32(int32(5377344))>>(uint(a8z<<1)%32))&192 - -64
B9:
	cpl = a8A | (k9&7 | k8<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(f6)+12)) = uint16(cpl)
	RY = k5 + Eq
	if uint32(RY) < uint32(akk) {
		goto Ca
	}
	Es = akk
Cb:
	a8B = 2
	alI = Eq + a8B
	if uint32(ak) < uint32(int32(uint32(k5)>>(uint(a8B)%32))) {
		goto Cc
	}
	RZ = alI
Cd:
	if uint32(Es) < uint32(RZ) {
		goto Ce
	}
	a8E = Es
Cf:
	Et = RZ
Cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8E == Et {
		goto Ch
	}
	cpm = *(*int32)(unsafe.Add(a, uint32(d+Et&e)))
	cpn = *(*int32)(unsafe.Add(a, uint32(f)+56))
	a8F = int32(uint32(cpm*506832829) >> (uint(cpn) % 32))
	alK = 1
	a8G = DY + a8F<<(uint(alK)%32)
	a8H = int32(*(*uint16)(unsafe.Add(a, uint32(a8G))))
	cpo = a8H + alK
	*(*uint16)(unsafe.Add(a, uint32(a8G))) = uint16(cpo)
	cpp = *(*int32)(unsafe.Add(a, uint32(f)+60))
	a8I = 2
	cpq = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(DW+a8H&cpp<<(uint(a8I)%32)+a8F<<(uint(cpq)%32)<<(uint(a8I)%32)))) = Et
	Et = Et + alK
	goto Cg
fR:
	a7u = a7t
	a7v = alc
	a7w = ald
	a7x = 0
	goto fS
v:
	a7s = 1
	gk = sn
	kY = so
	kZ = sp
	k0 = sq
	RM = RM + a7s
	ali = ali + a7s
	a7i = a7j
	k1 = sr
	goto BS
Ci:
	gl = Ef
	alo = all
	alp = alm
	alq = aln
Cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7p = gl + alk
	if uint32(a7m) <= uint32(a7p) {
		goto fX
	}
	coY = int32(*(*uint8)(unsafe.Add(a, uint32(gl+aQ))))
	coZ = int32(*(*uint8)(unsafe.Add(a, uint32(a7p))))
	if coY != coZ {
		goto fX
	}
	gl = gl + 1
	alo = alo - 135
	alp = alp + 4
	alq = alq - 6
	goto Cj
fT:
	goto Ci
Ck:
	if gl == 0 {
		sn = gk
		so = kY
		sp = kZ
		sq = k0
		sr = k1
		goto v
	}
	co0 = *(*int32)(unsafe.Add(a, uint32(Eb)+8))
	if uint32(co0+gl) <= uint32(dY) {
		sn = gk
		so = kY
		sp = kZ
		sq = k0
		sr = k1
		goto v
	}
	c7b = *(*int64)(unsafe.Add(a, uint32(Eb)+16))
	co1 = int32(*(*uint8)(unsafe.Add(a, uint32(alj+dY))))
	alr = int32(int64(Ea+a46+a7l) + int64((base.I32_wrap_i64(int64(uint64(c7b)>>(uint(base.I64_extend_i32_u(alq))%64)))&63-alp)<<(uint(co1)%32)))
	if uint32(Rs) < uint32(alr) {
		sn = gk
		so = kY
		sp = kZ
		sq = k0
		sr = k1
		goto v
	}
	a7q = (base.I32_clz(alr)^31)*-30 - alo
	if uint32(a7q) < uint32(gk) {
		sn = gk
		so = kY
		sp = kZ
		sq = k0
		sr = k1
		goto v
	}
	a7r = k1 + 1
	*(*int32)(unsafe.Add(a, uint32(RL)+24)) = a7r
	sn = a7q
	so = gl
	sp = alr
	sq = dY - gl
	sr = a7r
	goto v
fX:
	goto Ck
Cl:
	RN = alw
	ss = a7P
	Eg = a7Q
	Eh = a7R
	RO = RO + 1
	goto BX
BY:
	st = 2
	a7y = RO << (uint(st) % 32)
	k2 = *(*int32)(unsafe.Add(a, uint32(a45+a7y)))
	a7z = k2 + 24
	RP = 1
	a7A = *(*int32)(unsafe.Add(a, uint32(k2)+20))
	a7B = a7z + RP<<(uint(a7A)%32)<<(uint(st)%32)
	c7c = *(*int64)(unsafe.Add(a, uint32(aQ)))
	a7C = 64
	co2 = *(*int32)(unsafe.Add(a, uint32(k2)+12))
	a7D = *(*int32)(unsafe.Add(a, uint32(k2)+16))
	a7E = base.I32_wrap_i64(int64(uint64(c7c&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(a7C-co2))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(a7C-a7D)) % 64)))
	a7F = int32(*(*uint16)(unsafe.Add(a, uint32(a7B+a7E<<(uint(RP)%32)))))
	a7G = a7B + RP<<(uint(a7D)%32)<<(uint(RP)%32)
	co3 = *(*int32)(unsafe.Add(a, uint32(a7z+int32(base.Ui32(int32(-1))>>(uint(32-a7A)%32))&a7E<<(uint(st)%32))))
	co4 = *(*int32)(unsafe.Add(a, uint32(k2)+4))
	a7H = a7G + co4<<(uint(st)%32)
	a7I = *(*int32)(unsafe.Add(a, uint32(a7y+a44)))
	RQ = Ea + akL - a7I
	als = *(*int32)(unsafe.Add(a, uint32(k2)+8))
	co5 = *(*int32)(unsafe.Add(a, uint32(k2)))
	if co5 != -558043680 {
		goto Cm
	}
	alt = a7H
Cn:
	gm = RN
	su = ss
	sv = Eg
	dZ = ss
	sw = Eh
	sx = 0
Co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sx != 4 {
		goto Cp
	}
	a7N = 3
	if uint32(dZ) <= uint32(a7N) {
		goto Cq
	}
	a7O = dZ
Cr:
	alw = gm
	a7P = su
	a7Q = sv
	RR = a7O
	a7R = sw
	a7S = a7G + co3<<(uint(st)%32) + a7F<<(uint(st)%32)
	a7T = base.B2i32(a7F == 65535)
Cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7U = RR + RI
	k3 = a7S
	sz = a7T
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sz != 0 {
		goto Cl
	}
	a7V = *(*int32)(unsafe.Add(a, uint32(k3)))
	sA = k3 + 4
	sB = a7V & -2147483648
	alx = a7V & 2147483647
	aly = RQ - alx
	if base.B2i32(uint32(e) < uint32(a7U))|base.B2i32(uint32(Rs) < uint32(aly)) != 0 {
		k3 = sA
		sz = sB
		goto aw
	}
	a7W = als - alx
	if uint32(a7W) < uint32(dV) {
		goto Ct
	}
	alz = dV
Cu:
	if uint32(alz) <= uint32(RR) {
		k3 = sA
		sz = sB
		goto aw
	}
	co9 = *(*int32)(unsafe.Add(a, uint32(d+a7U-3)))
	alA = alx + alt
	cpa = *(*int32)(unsafe.Add(a, uint32(alA+RR-3)))
	if co9 != cpa {
		k3 = sA
		sz = sB
		goto aw
	}
	a7X = alz + aQ
	Ej = 0
	alB = 960
Cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7Y = Ej + aQ
	if uint32(a7X-4) < uint32(a7Y) {
		goto fY
	}
	cpb = *(*int32)(unsafe.Add(a, uint32(a7Y)))
	cpc = *(*int32)(unsafe.Add(a, uint32(Ej+alA)))
	if cpb != cpc {
		goto fY
	}
	Ej = Ej + 4
	alB = alB + 540
	goto Cv
Cm:
	co6 = *(*int32)(unsafe.Add(a, uint32(a7H)))
	alt = co6
	goto Cn
ax:
	gm = El
	su = Em
	sv = En
	dZ = Eo
	sw = Ep
	sx = sx + 1
	goto Co
fZ:
	RS = alu
	Ek = 0
Cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a71 = Ek + alv
	if uint32(a7L) <= uint32(a71) {
		goto f0
	}
	cpf = int32(*(*uint8)(unsafe.Add(a, uint32(Ek+(sy+a7M)))))
	cpg = int32(*(*uint8)(unsafe.Add(a, uint32(a71))))
	if cpf != cpg {
		goto f0
	}
	RS = RS + 135
	Ek = Ek + 1
	goto Cw
Cp:
	Ei = *(*int32)(unsafe.Add(a, uint32(c+sx<<2)))
	if base.B2i32(uint32(Ei) <= uint32(RQ-als))|base.B2i32(uint32(RQ) < uint32(Ei)) != 0 {
		El = gm
		Em = su
		En = sv
		Eo = dZ
		Ep = sw
		goto ax
	}
	a7J = als + (Ei - RQ)
	if uint32(a7J) < uint32(dV) {
		goto Cx
	}
	a7K = dV
Cy:
	a7L = aQ + a7K
	a7M = alt + akL + a6M - a7I - Ei
	sy = 0
	alu = 936
Cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	alv = sy + aQ
	if uint32(a7L-4) < uint32(alv) {
		goto fZ
	}
	co7 = *(*int32)(unsafe.Add(a, uint32(alv)))
	co8 = *(*int32)(unsafe.Add(a, uint32(sy+a7M)))
	if co7 != co8 {
		goto fZ
	}
	sy = sy + 4
	alu = alu + 540
	goto Cz
Cx:
	a7K = a7J
	goto Cy
Cq:
	a7O = a7N
	goto Cr
CA:
	alw = a70
	a7P = k4
	a7Q = aly
	RR = k4
	a7R = 0
	a7S = sA
	a7T = sB
	goto Cs
Ct:
	alz = a7W
	goto Cu
CB:
	k4 = Ej
	alC = alB
CC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7Z = k4 + aQ
	if uint32(a7X) <= uint32(a7Z) {
		goto f1
	}
	cpd = int32(*(*uint8)(unsafe.Add(a, uint32(k4+alA))))
	cpe = int32(*(*uint8)(unsafe.Add(a, uint32(a7Z))))
	if cpd != cpe {
		goto f1
	}
	k4 = k4 + 1
	alC = alC + 135
	goto CC
fY:
	goto CB
CD:
	if uint32(k4) < 4 {
		k3 = sA
		sz = sB
		goto aw
	}
	a70 = (base.I32_clz(aly)^31)*-30 + alC
	if uint32(a70) <= uint32(alw) {
		k3 = sA
		sz = sB
		goto aw
	}
	goto CA
f1:
	goto CD
CE:
	RT = sy + Ek
	if uint32(RT) < 2 {
		El = gm
		Em = su
		En = sv
		Eo = dZ
		Ep = sw
		goto ax
	}
	a72 = RS + 39
	if uint32(a72) <= uint32(gm) {
		El = gm
		Em = su
		En = sv
		Eo = dZ
		Ep = sw
		goto ax
	}
	if sx != 0 {
		goto CF
	}
	alD = a72
CG:
	if uint32(alD) <= uint32(gm) {
		El = gm
		Em = su
		En = sv
		Eo = dZ
		Ep = sw
		goto ax
	}
	if uint32(dZ) < uint32(RT) {
		goto CH
	}
	a73 = dZ
CI:
	El = alD
	Em = RT
	En = Ei
	Eo = a73
	Ep = 0
	goto ax
f0:
	goto CE
CF:
	alD = RS - int32(base.Ui32(int32(117264))>>(uint(sx&2)%32))&4
	goto CG
CH:
	a73 = RT
	goto CI
BZ:
	a74 = sk + Rp
	if uint32(a74) < uint32(bL) {
		goto CJ
	}
	a75 = bL
CK:
	k5 = ak0
	ak = a6B
	Eq = sk
	RU = a6D
	bO = ak1
	RV = a75
	goto fV
CJ:
	a75 = a74
	goto CK
fW:
	c4 = ak + 15
	goto av
B0:
	c4 = int32(base.Ui32(int32(158663784))>>(uint(a8a<<2)%32)) & 15
	goto av
B1:
	c4 = int32(base.Ui32(int32(266017486))>>(uint(a8b<<2)%32)) & 15
	goto av
B2:
	RW = 1
	Er = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a8l = 2
	RX = int32(int64(k7-a8j)+int64(RW<<(uint(Er+a8l)%32))) - 16
	alF = base.I32_clz(RX) ^ 31 - RW
	a8m = int32(uint32(RX)>>(uint(alF)%32)) & RW
	a8n = -1
	a8o = alF - Er
	alG = int32(int64(RX&int32(int64(a8n<<(uint(Er)%32))^int64(a8n))+a8k)+int64((a8m|a8o<<(uint(RW)%32)+65534)<<(uint(Er)%32))) | a8o<<10
	a8p = int32(uint32(RX-(a8m|a8l)<<(uint(alF)%32)) >> (uint(Er) % 32))
	goto B3
B4:
	a8q = 2
	a8r = bO - a8q
	a8s = 1
	a8t = base.I32_clz(a8r) ^ 31 - a8s
	k8 = a8t<<(uint(a8s)%32) + int32(uint32(a8r)>>(uint(a8t)%32)) + a8q
	goto bW
B5:
	a8u = 22
	goto B6
B7:
	a8v = sC - 6
	a8w = 1
	a8x = base.I32_clz(a8v) ^ 31 - a8w
	k9 = a8x<<(uint(a8w)%32) + int32(uint32(a8v)>>(uint(a8x)%32)) + 4
	goto c7
B8:
	a8A = k9 << 3 & 64
	goto B9
Ca:
	Es = RY
	goto Cb
Cc:
	a8C = RY - ak<<2
	if uint32(a8C) < uint32(alI) {
		goto CL
	}
	alJ = a8C
CM:
	if uint32(Es) < uint32(alJ) {
		goto CN
	}
	a8D = alJ
CO:
	RZ = a8D
	goto Cd
CL:
	alJ = alI
	goto CM
CN:
	a8D = Es
	goto CO
Ce:
	a8E = RZ
	goto Cf
Ch:
	a5a = RY
	akl = k5<<1 + Ro + Eq
	f6 = f6 + 16
	a5b = 0
	goto An
AU:
	a8K = Y + 17
	if uint32(a8K) < uint32(a43) {
		goto CP
	}
	a8L = a43
CQ:
	sD = Eu
	alM = alL
CR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(a8L) <= uint32(sD) {
		Y = sD
		r3 = alM
		goto c6
	}
	cpr = *(*int32)(unsafe.Add(a, uint32(d+sD&e)))
	cps = *(*int32)(unsafe.Add(a, uint32(f)+56))
	a8M = int32(uint32(cpr*506832829) >> (uint(cps) % 32))
	a8N = 1
	a8O = DY + a8M<<(uint(a8N)%32)
	a8P = int32(*(*uint16)(unsafe.Add(a, uint32(a8O))))
	cpt = a8P + a8N
	*(*uint16)(unsafe.Add(a, uint32(a8O))) = uint16(cpt)
	cpu = *(*int32)(unsafe.Add(a, uint32(f)+60))
	a8Q = 2
	cpv = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(DW+a8P&cpu<<(uint(a8Q)%32)+a8M<<(uint(cpv)%32)<<(uint(a8Q)%32)))) = sD
	a8R = 4
	sD = sD + a8R
	alM = alM + a8R
	goto CR
CP:
	a8L = a8K
	goto CQ
AV:
	a8T = a8S
	goto AW
Ad:
	R1 = 64
	goto Ae
Af:
	alP = Ew
	goto Ag
Ai:
	a9f = Z + R2
	if uint32(a9f) < uint32(bP) {
		goto CS
	}
	alR = bP
CT:
	if uint32(Z) < uint32(bP) {
		goto CU
	}
	alS = bP
CV:
	Ex = *(*int32)(unsafe.Add(a, uint32(f)+84))
	Ey = Z & e
	a7 = d + Ey
	ceP = *(*int64)(unsafe.Add(a, uint32(a7)))
	Oo = *(*int64)(unsafe.Add(a, uint32(f)+56))
	a9g = base.I32_wrap_i64(int64(uint64(ceP*Oo) >> 49))
	cpF = *(*int32)(unsafe.Add(a, uint32(f)+68))
	a9h = Ex + a9g<<(uint(cpF)%32)<<2
	cpG = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cpG == 0 {
		goto CW
	}
	alT = 0
	if Z == alT {
		goto CX
	}
	a9j = 1
	a9k = int32(*(*uint8)(unsafe.Add(a, uint32(d+(Z-a9j)&e))))
	if Z == a9j {
		alU = alT
		R3 = a9k
		goto f2
	}
	cpH = int32(*(*uint8)(unsafe.Add(a, uint32(d+(Z-2)&e))))
	alU = cpH
	R3 = a9k
f2:
	cpI = int32(*(*uint8)(unsafe.Add(a, uint32(alU+a9b))))
	cpJ = int32(*(*uint8)(unsafe.Add(a, uint32(R3+D))))
	cpK = int32(*(*uint8)(unsafe.Add(a, uint32(a9c+(cpI|cpJ)))))
	a9l = R3
	alV = cpK
CY:
	Ez = *(*int32)(unsafe.Add(a, uint32(a9a+alV<<2)))
	EA = *(*int32)(unsafe.Add(a, uint32(f)+80))
	R4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	la = Ev - Z
	alW = a7 + la
	a9m = alW - 4
	cpL = *(*int32)(unsafe.Add(a, uint32(f)+72))
	R5 = 0
	d0 = R5
	d1 = R5
	cE = 1060
	bQ = R5
	lb = R5
CZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lb == cpL {
		goto f3
	}
	alX = *(*int32)(unsafe.Add(a, uint32(c+lb<<2)))
	if uint32(alS) < uint32(alX) {
		gq = d0
		gr = d1
		gs = cE
		gt = bQ
		goto i
	}
	a9n = Z - alX
	if uint32(Z) <= uint32(a9n) {
		gq = d0
		gr = d1
		gs = cE
		gt = bQ
		goto i
	}
	a9o = bQ + Ey
	if uint32(e) < uint32(a9o) {
		goto f3
	}
	a9p = a9n & e
	a9q = a9p + bQ
	if uint32(e) < uint32(a9q) {
		gq = d0
		gr = d1
		gs = cE
		gt = bQ
		goto i
	}
	cpM = int32(*(*uint8)(unsafe.Add(a, uint32(a9o+d))))
	cpN = int32(*(*uint8)(unsafe.Add(a, uint32(a9q+d))))
	if cpM != cpN {
		gq = d0
		gr = d1
		gs = cE
		gt = bQ
		goto i
	}
	a9r = a9p + d
	EB = 0
	alY = 936
C0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9s = EB + a7
	if uint32(a9m) < uint32(a9s) {
		goto f4
	}
	cpO = *(*int32)(unsafe.Add(a, uint32(a9s)))
	cpP = *(*int32)(unsafe.Add(a, uint32(EB+a9r)))
	if cpO != cpP {
		goto f4
	}
	EB = EB + 4
	alY = alY + 540
	goto C0
CS:
	alR = a9f
	goto CT
CU:
	alS = Z
	goto CV
CW:
	a9i = 0
	a9l = a9i
	alV = a9i
	goto CY
CX:
	alU = alT
	R3 = 0
	goto f2
C1:
	a9x = EA + a9g<<1
	EC = int32(*(*uint16)(unsafe.Add(a, uint32(a9x))))
	a9y = *(*int32)(unsafe.Add(a, uint32(f)+52))
	a9z = EC - a9y
	if uint32(a9z) <= uint32(EC) {
		goto C2
	}
	a9A = 0
C3:
	a9B = 3
	if uint32(bQ) <= uint32(a9B) {
		goto C4
	}
	a9C = bQ
C5:
	a9D = *(*int32)(unsafe.Add(a, uint32(f)+64))
	al0 = d0
	al1 = d1
	R7 = cE
	a9E = EC
	al2 = a9C
C6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9F = al2 + Ey
	sI = a9E
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(sI) <= uint32(a9A) {
		goto f5
	}
	sJ = sI - 1
	a9G = *(*int32)(unsafe.Add(a, uint32(a9h+a9D&sJ<<2)))
	al3 = Z - a9G
	if base.B2i32(uint32(e) < uint32(a9F))|base.B2i32(uint32(alS) < uint32(al3)) != 0 {
		goto f5
	}
	a9H = a9G & e
	a9I = a9H + al2
	if uint32(e) < uint32(a9I) {
		sI = sJ
		goto bX
	}
	cpS = *(*int32)(unsafe.Add(a, uint32(d+a9F-3)))
	cpT = *(*int32)(unsafe.Add(a, uint32(a9I+d-3)))
	if cpS != cpT {
		sI = sJ
		goto bX
	}
	al4 = a9H + d
	cpU = *(*int32)(unsafe.Add(a, uint32(al4)))
	if cpU != base.I32_wrap_i64(ceP) {
		sI = sJ
		goto bX
	}
	a9J = 4
	al5 = a9J
	R8 = 0
	al6 = 1500
C7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9K = R8 + (Ey + (d + 4))
	if uint32(a9m) < uint32(a9K) {
		goto f6
	}
	cpV = *(*int32)(unsafe.Add(a, uint32(a9K)))
	cpW = *(*int32)(unsafe.Add(a, uint32(R8+(al4+a9J))))
	if cpV != cpW {
		goto f6
	}
	a9L = 4
	al5 = al5 + a9L
	R8 = R8 + a9L
	al6 = al6 + 540
	goto C7
f3:
	goto C1
i:
	d0 = gq
	d1 = gr
	cE = gs
	bQ = gt
	lb = lb + 1
	goto CZ
C8:
	gp = EB
	R6 = alY
C9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9t = gp + a7
	if uint32(alW) <= uint32(a9t) {
		goto f7
	}
	cpQ = int32(*(*uint8)(unsafe.Add(a, uint32(gp+a9r))))
	cpR = int32(*(*uint8)(unsafe.Add(a, uint32(a9t))))
	if cpQ != cpR {
		goto f7
	}
	gp = gp + 1
	R6 = R6 + 135
	goto C9
f4:
	goto C8
Da:
	a9u = 2
	if (base.B2i32(gp != a9u)|base.B2i32(1 < uint32(lb)))&base.B2i32(uint32(gp) <= uint32(a9u)) != 0 {
		gq = d0
		gr = d1
		gs = cE
		gt = bQ
		goto i
	}
	a9v = R6 + 39
	if uint32(a9v) <= uint32(cE) {
		gq = d0
		gr = d1
		gs = cE
		gt = bQ
		goto i
	}
	a9w = 14
	if lb != 0 {
		goto Db
	}
	alZ = a9v
Dc:
	if uint32(alZ) <= uint32(cE) {
		gq = d0
		gr = d1
		gs = cE
		gt = bQ
		goto i
	}
	gq = gp
	gr = alX
	gs = alZ
	gt = gp
	goto i
f7:
	goto Da
Db:
	alZ = R6 - int32(base.Ui32(int32(117264))>>(uint(lb&a9w)%32))&a9w
	goto Dc
C2:
	a9A = a9z
	goto C3
C4:
	a9C = a9B
	goto C5
Dd:
	al0 = sK
	al1 = al3
	R7 = bc3
	a9E = sJ
	al2 = sK
	goto C6
f8:
	bc3 = (base.I32_clz(al3)^31)*-30 + al7
	if uint32(bc3) <= uint32(R7) {
		sI = sJ
		goto bX
	}
	goto Dd
f5:
	cpZ = EC + 1
	*(*uint16)(unsafe.Add(a, uint32(a9x))) = uint16(cpZ)
	*(*int32)(unsafe.Add(a, uint32(a9h+EC&a9D<<2))) = Z
	if R7 != 1060 {
		a92 = R7
		goto f9
	}
	a9N = 1060
	R9 = *(*int32)(unsafe.Add(a, uint32(f)+76))
	a9O = *(*int32)(unsafe.Add(a, uint32(R9)+24))
	a9P = *(*int32)(unsafe.Add(a, uint32(R9)+20))
	if uint32(a9O) < uint32(int32(uint32(a9P)>>7)) {
		a92 = a9N
		goto f9
	}
	cp0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	cp1 = *(*int32)(unsafe.Add(a, uint32(Ez)+28))
	a9Q = 0
	lc = al0
	ld = al1
	le = a9Q
	gu = a9N
	Sa = int32(uint32(cp0*506832829)>>17) & 32766
	al8 = a9Q
	a9R = a9P
	lf = a9O
De:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al8 == 2 {
		a93 = lc
		a94 = ld
		a95 = le
		a96 = gu
		goto ga
	}
	a9S = a9R + 1
	*(*int32)(unsafe.Add(a, uint32(R9)+20)) = a9S
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(Sa+cp1))))
	if base.B2i32(d2 == 0)|base.B2i32(uint32(la) < uint32(d2)) != 0 {
		sL = lc
		sM = ld
		sN = le
		sO = gu
		sP = lf
		goto w
	}
	al9 = *(*int32)(unsafe.Add(a, uint32(Ez)))
	cp2 = *(*int32)(unsafe.Add(a, uint32(al9)+164))
	a9T = d2 << 2
	cp3 = *(*int32)(unsafe.Add(a, uint32(al9+a9T)+32))
	cp4 = *(*int32)(unsafe.Add(a, uint32(Ez)+24))
	a9U = int32(*(*uint16)(unsafe.Add(a, uint32(cp4+Sa<<1))))
	ama = cp2 + cp3 + a9U*d2
	a9V = ama + d2
	a9W = 0
	ED = a9W
	amb = d2 * 6
	amc = a9W - a9T
	amd = -960
Df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9X = ED + ama
	if uint32(a9V-4) < uint32(a9X) {
		goto gb
	}
	cp5 = *(*int32)(unsafe.Add(a, uint32(a9X)))
	cp6 = *(*int32)(unsafe.Add(a, uint32(ED+a7)))
	if cp5 != cp6 {
		goto gb
	}
	ED = ED + 4
	amb = amb - 24
	amc = amc + 16
	amd = amd - 540
	goto Df
Dg:
	sK = al5
	al7 = al6
Dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9M = sK + a7
	if uint32(alW) <= uint32(a9M) {
		goto f8
	}
	cpX = int32(*(*uint8)(unsafe.Add(a, uint32(sK+al4))))
	cpY = int32(*(*uint8)(unsafe.Add(a, uint32(a9M))))
	if cpX != cpY {
		goto f8
	}
	sK = sK + 1
	al7 = al7 + 135
	goto Dh
f6:
	goto Dg
ga:
	ami = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a97 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Sb = a93
	amj = a94
	amk = a95
	Sc = a96
	Sd = 0
Di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Sd != a97 {
		goto Dj
	}
	if 1061 <= uint32(Sc) {
		goto Dk
	}
	bcO = 1
	ank = sH + bcO
	E4 = Z + bcO
	if uint32(E4) <= uint32(alQ) {
		Z = E4
		sH = ank
		goto c5
	}
	if uint32(alQ+R1<<2) < uint32(E4) {
		goto Dl
	}
	bcX = Z + 9
	if uint32(bcX) < uint32(Ew) {
		goto Dm
	}
	bcY = Ew
Dn:
	tk = E4
	anm = ank
Do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bcY) <= uint32(tk) {
		Z = tk
		sH = anm
		goto c5
	}
	c7l = *(*int64)(unsafe.Add(a, uint32(d+tk&e)))
	bcZ = base.I32_wrap_i64(int64(uint64(c7l*Oo) >> 49))
	bc0 = 1
	bc1 = EA + bcZ<<(uint(bc0)%32)
	bc2 = int32(*(*uint16)(unsafe.Add(a, uint32(bc1))))
	crp = bc2 + bc0
	*(*uint16)(unsafe.Add(a, uint32(bc1))) = uint16(crp)
	crq = *(*int32)(unsafe.Add(a, uint32(f)+64))
	SE = 2
	crr = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Ex+bc2&crq<<(uint(SE)%32)+bcZ<<(uint(crr)%32)<<(uint(SE)%32)))) = tk
	tk = tk + SE
	anm = anm + SE
	goto Do
f9:
	a93 = al0
	a94 = al1
	a95 = 0
	a96 = a92
	goto ga
w:
	a91 = 1
	lc = sL
	ld = sM
	le = sN
	gu = sO
	Sa = Sa + a91
	al8 = al8 + a91
	a9R = a9S
	lf = sP
	goto De
Dp:
	gv = ED
	ame = amb
	amf = amc
	amg = amd
Dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9Y = gv + ama
	if uint32(a9V) <= uint32(a9Y) {
		goto gc
	}
	cp7 = int32(*(*uint8)(unsafe.Add(a, uint32(gv+a7))))
	cp8 = int32(*(*uint8)(unsafe.Add(a, uint32(a9Y))))
	if cp7 != cp8 {
		goto gc
	}
	gv = gv + 1
	ame = ame - 6
	amf = amf + 4
	amg = amg - 135
	goto Dq
gb:
	goto Dp
Dr:
	if gv == 0 {
		sL = lc
		sM = ld
		sN = le
		sO = gu
		sP = lf
		goto w
	}
	cp9 = *(*int32)(unsafe.Add(a, uint32(Ez)+8))
	if uint32(cp9+gv) <= uint32(d2) {
		sL = lc
		sM = ld
		sN = le
		sO = gu
		sP = lf
		goto w
	}
	c7e = *(*int64)(unsafe.Add(a, uint32(Ez)+16))
	cqa = int32(*(*uint8)(unsafe.Add(a, uint32(al9+d2))))
	amh = int32(int64(alR+a89+a9U) + int64((base.I32_wrap_i64(int64(uint64(c7e)>>(uint(base.I64_extend_i32_u(ame))%64)))&63-amf)<<(uint(cqa)%32)))
	if uint32(R4) < uint32(amh) {
		sL = lc
		sM = ld
		sN = le
		sO = gu
		sP = lf
		goto w
	}
	a9Z = (base.I32_clz(amh)^31)*-30 - amg
	if uint32(a9Z) < uint32(gu) {
		sL = lc
		sM = ld
		sN = le
		sO = gu
		sP = lf
		goto w
	}
	a90 = lf + 1
	*(*int32)(unsafe.Add(a, uint32(R9)+24)) = a90
	sL = gv
	sM = amh
	sN = d2 - gv
	sO = a9Z
	sP = a90
	goto w
gc:
	goto Dr
Ds:
	Sb = bap
	amj = baq
	amk = bar
	Sc = amp
	Sd = Sd + 1
	goto Di
Dj:
	sQ = 2
	a98 = Sd << (uint(sQ) % 32)
	lg = *(*int32)(unsafe.Add(a, uint32(a88+a98)))
	a99 = lg + 24
	Se = 1
	baa = *(*int32)(unsafe.Add(a, uint32(lg)+20))
	bab = a99 + Se<<(uint(baa)%32)<<(uint(sQ)%32)
	c7f = *(*int64)(unsafe.Add(a, uint32(a7)))
	bac = 64
	cqb = *(*int32)(unsafe.Add(a, uint32(lg)+12))
	bad = *(*int32)(unsafe.Add(a, uint32(lg)+16))
	bae = base.I32_wrap_i64(int64(uint64(c7f&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bac-cqb))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bac-bad)) % 64)))
	baf = int32(*(*uint16)(unsafe.Add(a, uint32(bab+bae<<(uint(Se)%32)))))
	bag = bab + Se<<(uint(bad)%32)<<(uint(Se)%32)
	cqc = *(*int32)(unsafe.Add(a, uint32(a99+int32(base.Ui32(int32(-1))>>(uint(32-baa)%32))&bae<<(uint(sQ)%32))))
	cqd = *(*int32)(unsafe.Add(a, uint32(a98+a87)))
	Sf = ami + alR - cqd
	aml = *(*int32)(unsafe.Add(a, uint32(lg)+8))
	cqe = *(*int32)(unsafe.Add(a, uint32(lg)+4))
	bah = bag + cqe<<(uint(sQ)%32)
	cqf = *(*int32)(unsafe.Add(a, uint32(lg)))
	if cqf != -558043680 {
		goto Dt
	}
	amm = bah
Du:
	sR = Sb
	d3 = Sb
	sS = amj
	sT = amk
	gw = Sc
	sU = 0
Dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sU != 4 {
		goto Dw
	}
	ban = 3
	if uint32(d3) <= uint32(ban) {
		goto Dx
	}
	bao = d3
Dy:
	bap = sR
	baq = sS
	bar = sT
	amp = gw
	Sh = bao
	bas = bag + cqc<<(uint(sQ)%32) + baf<<(uint(sQ)%32)
	bat = base.B2i32(baf == 65535)
Dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bau = Sh + Ey
	lh = bas
	sW = bat
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if sW != 0 {
		goto Ds
	}
	bav = *(*int32)(unsafe.Add(a, uint32(lh)))
	sX = lh + 4
	sY = bav & -2147483648
	amq = bav & 2147483647
	amr = Sf - amq
	if base.B2i32(uint32(e) < uint32(bau))|base.B2i32(uint32(R4) < uint32(amr)) != 0 {
		lh = sX
		sW = sY
		goto ay
	}
	baw = aml - amq
	if uint32(baw) < uint32(la) {
		goto DA
	}
	ams = la
DB:
	if uint32(ams) <= uint32(Sh) {
		lh = sX
		sW = sY
		goto ay
	}
	cqj = *(*int32)(unsafe.Add(a, uint32(d+bau-3)))
	amt = amq + amm
	cqk = *(*int32)(unsafe.Add(a, uint32(amt+Sh-3)))
	if cqj != cqk {
		lh = sX
		sW = sY
		goto ay
	}
	bax = a7 + ams
	EE = 0
	amu = 960
DC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bay = EE + a7
	if uint32(bax-4) < uint32(bay) {
		goto gd
	}
	cql = *(*int32)(unsafe.Add(a, uint32(bay)))
	cqm = *(*int32)(unsafe.Add(a, uint32(EE+amt)))
	if cql != cqm {
		goto gd
	}
	EE = EE + 4
	amu = amu + 540
	goto DC
Dt:
	cqg = *(*int32)(unsafe.Add(a, uint32(bah)))
	amm = cqg
	goto Du
az:
	sR = EG
	d3 = EH
	sS = EI
	sT = EJ
	gw = EK
	sU = sU + 1
	goto Dv
ge:
	EF = 0
	Si = amn
DD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	baB = amo + EF
	if uint32(bal) <= uint32(baB) {
		goto gf
	}
	cqp = int32(*(*uint8)(unsafe.Add(a, uint32(sV+bam+EF))))
	cqq = int32(*(*uint8)(unsafe.Add(a, uint32(baB))))
	if cqp != cqq {
		goto gf
	}
	EF = EF + 1
	Si = Si + 135
	goto DD
Dw:
	Sg = *(*int32)(unsafe.Add(a, uint32(c+sU<<2)))
	if base.B2i32(uint32(Sg) <= uint32(Sf-aml))|base.B2i32(uint32(Sf) < uint32(Sg)) != 0 {
		EG = sR
		EH = d3
		EI = sS
		EJ = sT
		EK = gw
		goto az
	}
	bai = Sf - Sg
	baj = aml - bai
	if uint32(baj) < uint32(la) {
		goto DE
	}
	bak = la
DF:
	bal = a7 + bak
	bam = bai + amm
	sV = 0
	amn = 936
DG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	amo = sV + a7
	if uint32(bal-4) < uint32(amo) {
		goto ge
	}
	cqh = *(*int32)(unsafe.Add(a, uint32(amo)))
	cqi = *(*int32)(unsafe.Add(a, uint32(sV+bam)))
	if cqh != cqi {
		goto ge
	}
	sV = sV + 4
	amn = amn + 540
	goto DG
DE:
	bak = baj
	goto DF
Dx:
	bao = ban
	goto Dy
DH:
	bap = li
	baq = amr
	bar = 0
	amp = baA
	Sh = li
	bas = sX
	bat = sY
	goto Dz
DA:
	ams = baw
	goto DB
DI:
	li = EE
	amv = amu
DJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	baz = li + a7
	if uint32(bax) <= uint32(baz) {
		goto gg
	}
	cqn = int32(*(*uint8)(unsafe.Add(a, uint32(li+amt))))
	cqo = int32(*(*uint8)(unsafe.Add(a, uint32(baz))))
	if cqn != cqo {
		goto gg
	}
	li = li + 1
	amv = amv + 135
	goto DJ
gd:
	goto DI
DK:
	if uint32(li) < 4 {
		lh = sX
		sW = sY
		goto ay
	}
	baA = (base.I32_clz(amr)^31)*-30 + amv
	if uint32(baA) <= uint32(amp) {
		lh = sX
		sW = sY
		goto ay
	}
	goto DH
gg:
	goto DK
DL:
	Sj = sV + EF
	if uint32(Sj) < 2 {
		EG = sR
		EH = d3
		EI = sS
		EJ = sT
		EK = gw
		goto az
	}
	baC = Si + 39
	if uint32(baC) <= uint32(gw) {
		EG = sR
		EH = d3
		EI = sS
		EJ = sT
		EK = gw
		goto az
	}
	if sU != 0 {
		goto DM
	}
	amw = baC
DN:
	if uint32(amw) <= uint32(gw) {
		EG = sR
		EH = d3
		EI = sS
		EJ = sT
		EK = gw
		goto az
	}
	if uint32(d3) < uint32(Sj) {
		goto DO
	}
	baD = d3
DP:
	EG = Sj
	EH = baD
	EI = Sg
	EJ = 0
	EK = amw
	goto az
gf:
	goto DL
DM:
	amw = Si - int32(base.Ui32(int32(117264))>>(uint(sU&2)%32))&4
	goto DN
DO:
	baD = Sj
	goto DP
Dk:
	cqr = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cqs = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cqt = *(*int32)(unsafe.Add(a, uint32(f)+68))
	amx = Sb
	baE = amj
	baF = amk
	sZ = Z
	baG = Sc
	amy = la
	amz = a9l
	baH = alV
	amA = sH
	Sk = Z + (R2 + a86)
	amB = 0
DQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	amC = 1
	baI = amx - amC
	d4 = amy - amC
	cF = sZ + amC
	baJ = cF + R2
	if uint32(baJ) < uint32(bP) {
		goto DR
	}
	EL = bP
DS:
	if uint32(baI) < uint32(d4) {
		goto DT
	}
	baK = d4
DU:
	cqu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cqu < 5 {
		goto DV
	}
	baL = 0
DW:
	Sl = cF & e
	aR = d + Sl
	ceQ = *(*int64)(unsafe.Add(a, uint32(aR)))
	baM = base.I32_wrap_i64(int64(uint64(ceQ*Oo) >> 49))
	baN = Ex + baM<<(uint(cqt)%32)<<2
	if uint32(cF) < uint32(bP) {
		goto DX
	}
	amD = bP
DY:
	if uint32(Sk) < uint32(bP) {
		goto DZ
	}
	baO = bP
D0:
	cqv = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cqv != 0 {
		goto D1
	}
	baQ = amz
	amE = baH
D2:
	EM = *(*int32)(unsafe.Add(a, uint32(a9a+amE<<2)))
	baR = aR + d4
	amF = 0
	cG = 1060
	d5 = amF
	d6 = amF
	bR = baL
	lj = amF
D3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lj == cqs {
		goto gh
	}
	amG = *(*int32)(unsafe.Add(a, uint32(c+lj<<2)))
	if uint32(amD) < uint32(amG) {
		gy = cG
		gz = d5
		gA = d6
		gB = bR
		goto j
	}
	baS = cF - amG
	if uint32(cF) <= uint32(baS) {
		gy = cG
		gz = d5
		gA = d6
		gB = bR
		goto j
	}
	baT = bR + Sl
	if uint32(e) < uint32(baT) {
		goto gh
	}
	baU = baS & e
	baV = baU + bR
	if uint32(e) < uint32(baV) {
		gy = cG
		gz = d5
		gA = d6
		gB = bR
		goto j
	}
	cqz = int32(*(*uint8)(unsafe.Add(a, uint32(d+baT))))
	cqA = int32(*(*uint8)(unsafe.Add(a, uint32(baV+d))))
	if cqz != cqA {
		gy = cG
		gz = d5
		gA = d6
		gB = bR
		goto j
	}
	baW = baU + d
	EN = 0
	amH = 936
D4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	baX = EN + aR
	if uint32(baR-4) < uint32(baX) {
		goto gi
	}
	cqB = *(*int32)(unsafe.Add(a, uint32(baX)))
	cqC = *(*int32)(unsafe.Add(a, uint32(EN+baW)))
	if cqB != cqC {
		goto gi
	}
	EN = EN + 4
	amH = amH + 540
	goto D4
DR:
	EL = baJ
	goto DS
DT:
	baK = baI
	goto DU
DV:
	baL = baK
	goto DW
DX:
	amD = cF
	goto DY
DZ:
	baO = Sk
	goto D0
D1:
	cqw = int32(*(*uint8)(unsafe.Add(a, uint32(amz+a9b))))
	baP = int32(*(*uint8)(unsafe.Add(a, uint32(d+sZ&e))))
	cqx = int32(*(*uint8)(unsafe.Add(a, uint32(D+baP))))
	cqy = int32(*(*uint8)(unsafe.Add(a, uint32(a9c+(cqw|cqx)))))
	baQ = baP
	amE = cqy
	goto D2
D5:
	ba2 = EA + baM<<1
	EO = int32(*(*uint16)(unsafe.Add(a, uint32(ba2))))
	ba3 = EO - a9y
	if uint32(ba3) <= uint32(EO) {
		goto D6
	}
	ba4 = 0
D7:
	ba5 = 3
	if uint32(bR) <= uint32(ba5) {
		goto D8
	}
	ba6 = bR
D9:
	ba7 = aR + 4
	ba8 = ba7 + amy
	Sn = cG
	amJ = d5
	amK = d6
	ba9 = EO
	amL = ba6
Ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bba = amL + Sl
	s0 = ba9
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s0) <= uint32(ba4) {
		goto gj
	}
	s1 = s0 - 1
	cqF = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bbb = *(*int32)(unsafe.Add(a, uint32(baN+s1&cqF<<2)))
	amM = cF - bbb
	if base.B2i32(uint32(e) < uint32(bba))|base.B2i32(uint32(amD) < uint32(amM)) != 0 {
		goto gj
	}
	bbc = bbb & e
	bbd = bbc + amL
	if uint32(e) < uint32(bbd) {
		s0 = s1
		goto bY
	}
	cqG = *(*int32)(unsafe.Add(a, uint32(d+bba-3)))
	cqH = *(*int32)(unsafe.Add(a, uint32(bbd+d-3)))
	if cqG != cqH {
		s0 = s1
		goto bY
	}
	amN = bbc + d
	cqI = *(*int32)(unsafe.Add(a, uint32(amN)))
	if cqI != base.I32_wrap_i64(ceQ) {
		s0 = s1
		goto bY
	}
	bbe = 4
	amO = bbe
	So = 0
	amP = 1500
Eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bbf = So + ba7
	if uint32(ba8-9) < uint32(bbf) {
		goto gk
	}
	cqJ = *(*int32)(unsafe.Add(a, uint32(bbf)))
	cqK = *(*int32)(unsafe.Add(a, uint32(So+(amN+bbe))))
	if cqJ != cqK {
		goto gk
	}
	bbg = 4
	amO = amO + bbg
	So = So + bbg
	amP = amP + 540
	goto Eb
gh:
	goto D5
j:
	cG = gy
	d5 = gz
	d6 = gA
	bR = gB
	lj = lj + 1
	goto D3
Ec:
	gx = EN
	Sm = amH
Ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	baY = gx + aR
	if uint32(baR) <= uint32(baY) {
		goto gl
	}
	cqD = int32(*(*uint8)(unsafe.Add(a, uint32(gx+baW))))
	cqE = int32(*(*uint8)(unsafe.Add(a, uint32(baY))))
	if cqD != cqE {
		goto gl
	}
	gx = gx + 1
	Sm = Sm + 135
	goto Ed
gi:
	goto Ec
Ee:
	baZ = 2
	if (base.B2i32(gx != baZ)|base.B2i32(1 < uint32(lj)))&base.B2i32(uint32(gx) <= uint32(baZ)) != 0 {
		gy = cG
		gz = d5
		gA = d6
		gB = bR
		goto j
	}
	ba0 = Sm + 39
	if uint32(ba0) <= uint32(cG) {
		gy = cG
		gz = d5
		gA = d6
		gB = bR
		goto j
	}
	ba1 = 14
	if lj != 0 {
		goto Ef
	}
	amI = ba0
Eg:
	if uint32(amI) <= uint32(cG) {
		gy = cG
		gz = d5
		gA = d6
		gB = bR
		goto j
	}
	gy = amI
	gz = gx
	gA = amG
	gB = gx
	goto j
gl:
	goto Ee
Ef:
	amI = Sm - int32(base.Ui32(int32(117264))>>(uint(lj&ba1)%32))&ba1
	goto Eg
D6:
	ba4 = ba3
	goto D7
D8:
	ba6 = ba5
	goto D9
Eh:
	Sn = bcN
	amJ = s2
	amK = amM
	ba9 = s1
	amL = s2
	goto Ea
gm:
	bcN = (base.I32_clz(amM)^31)*-30 + amQ
	if uint32(bcN) <= uint32(Sn) {
		s0 = s1
		goto bY
	}
	goto Eh
gj:
	cqN = EO + 1
	*(*uint16)(unsafe.Add(a, uint32(ba2))) = uint16(cqN)
	*(*int32)(unsafe.Add(a, uint32(baN+EO&cqr<<2))) = cF
	if Sn != 1060 {
		bbx = Sn
		goto gn
	}
	bbi = 1060
	Sp = *(*int32)(unsafe.Add(a, uint32(f)+76))
	bbj = *(*int32)(unsafe.Add(a, uint32(Sp)+24))
	bbk = *(*int32)(unsafe.Add(a, uint32(Sp)+20))
	if uint32(bbj) < uint32(int32(uint32(bbk)>>7)) {
		bbx = bbi
		goto gn
	}
	cqO = *(*int32)(unsafe.Add(a, uint32(aR)))
	cqP = *(*int32)(unsafe.Add(a, uint32(EM)+28))
	bbl = 0
	gC = bbi
	lk = amJ
	ll = amK
	lm = bbl
	bbm = bbk
	Sq = int32(uint32(cqO*506832829)>>17) & 32766
	amR = bbl
	ln = bbj
Ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if amR == 2 {
		bby = gC
		bbz = lk
		bbA = ll
		bbB = lm
		goto gp
	}
	bbn = bbm + 1
	*(*int32)(unsafe.Add(a, uint32(Sp)+20)) = bbn
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(Sq+cqP))))
	if base.B2i32(d7 == 0)|base.B2i32(uint32(d4) < uint32(d7)) != 0 {
		s3 = gC
		s4 = lk
		s5 = ll
		s6 = lm
		s7 = ln
		goto x
	}
	amS = *(*int32)(unsafe.Add(a, uint32(EM)))
	cqQ = *(*int32)(unsafe.Add(a, uint32(amS)+164))
	bbo = d7 << 2
	cqR = *(*int32)(unsafe.Add(a, uint32(amS+bbo)+32))
	cqS = *(*int32)(unsafe.Add(a, uint32(EM)+24))
	bbp = int32(*(*uint16)(unsafe.Add(a, uint32(cqS+Sq<<1))))
	amT = cqQ + cqR + bbp*d7
	bbq = amT + d7
	bbr = 0
	EP = bbr
	amU = d7 * 6
	amV = bbr - bbo
	amW = -960
Ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bbs = EP + amT
	if uint32(bbq-4) < uint32(bbs) {
		goto gq
	}
	cqT = *(*int32)(unsafe.Add(a, uint32(bbs)))
	cqU = *(*int32)(unsafe.Add(a, uint32(EP+aR)))
	if cqT != cqU {
		goto gq
	}
	EP = EP + 4
	amU = amU - 24
	amV = amV + 16
	amW = amW - 540
	goto Ej
Ek:
	s2 = amO
	amQ = amP
El:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bbh = s2 + aR
	if uint32(ba8-5) <= uint32(bbh) {
		goto gm
	}
	cqL = int32(*(*uint8)(unsafe.Add(a, uint32(s2+amN))))
	cqM = int32(*(*uint8)(unsafe.Add(a, uint32(bbh))))
	if cqL != cqM {
		goto gm
	}
	s2 = s2 + 1
	amQ = amQ + 135
	goto El
gk:
	goto Ek
gp:
	Sr = bby
	s8 = bbz
	EQ = bbA
	ER = bbB
	Ss = 0
Em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Ss != a97 {
		goto En
	}
	if uint32(Sr) < uint32(baG+175) {
		goto Eo
	}
	and = amA + 1
	if 2 < uint32(amB) {
		lr = s8
		al = EQ
		E0 = cF
		Sy = ER
		bS = and
		Sz = EL
		goto gr
	}
	bca = 1
	if uint32(sZ+9) < uint32(Ev) {
		amx = s8
		baE = EQ
		baF = ER
		sZ = cF
		baG = Sr
		amy = d4
		amz = baQ
		baH = amE
		amA = and
		Sk = Sk + bca
		amB = amB + bca
		goto DQ
	}
	lr = s8
	al = EQ
	E0 = cF
	Sy = ER
	bS = and
	Sz = EL
gr:
	cre = base.B2i32(uint32(Sz+alO) < uint32(al))
	if uint32(Sz+alO) < uint32(al) {
		goto gs
	}
	bcb = *(*int32)(unsafe.Add(a, uint32(c)))
	if al == bcb {
		lt = 0
		goto bZ
	}
	bcc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bcc == al {
		c5 = 1
		goto aA
	}
	bcd = al + 3
	bce = bcd - bcb
	if uint32(bce) <= 6 {
		goto Ep
	}
	bcf = bcd - bcc
	if uint32(bcf) <= 6 {
		goto Eq
	}
	crf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if crf == al {
		c5 = 2
		goto aA
	}
	crg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al != crg {
		goto gs
	}
	c5 = 3
aA:
	if base.B2i32(c5 == 0)|cre != 0 {
		lt = c5
		goto bZ
	}
	c7i = *(*int64)(unsafe.Add(a, uint32(c)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ls
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c7i
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	bcg = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if bcg < 5 {
		lt = c5
		goto bZ
	}
	bch = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = al + bch
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = al - bch
	bci = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al + bci
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = al - bci
	bcj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = al + bcj
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = al - bcj
	if uint32(bcg) < 11 {
		lt = c5
		goto bZ
	}
	bck = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ls + bck
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ls - bck
	bcl = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ls + bcl
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ls - bcl
	bcm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ls + bcm
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ls - bcm
	lt = c5
bZ:
	*(*int32)(unsafe.Add(a, uint32(gn))) = bS
	*(*int32)(unsafe.Add(a, uint32(gn)+4)) = lr | Sy<<25
	bcn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bco = bcn + 16
	if uint32(bco) <= uint32(lt) {
		goto Er
	}
	anf = lt
	bct = 0
Es:
	*(*int32)(unsafe.Add(a, uint32(gn)+8)) = bct
	*(*uint16)(unsafe.Add(a, uint32(gn)+14)) = uint16(anf)
	ti = lr + Sy
	crh = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = crh + bS
	if uint32(bS) <= 5 {
		lu = bS
		goto b0
	}
	if uint32(bS) <= 129 {
		goto Et
	}
	if uint32(bS) <= 2113 {
		lu = base.I32_clz(bS-66) ^ 31 + 10
		goto b0
	}
	if uint32(bS) < 6210 {
		lu = 21
		goto b0
	}
	if uint32(bS) < 22594 {
		goto Eu
	}
	bcy = 23
Ev:
	lu = bcy
b0:
	if uint32(ti) <= 9 {
		lv = ti - 2
		goto c8
	}
	if uint32(ti) <= 133 {
		goto Ew
	}
	if 2117 < uint32(ti) {
		lv = 23
		goto c8
	}
	lv = base.I32_clz(ti-70) ^ 31 + 12
c8:
	if anf&1023|base.B2i32(7 < uint32(lu&65535))|base.B2i32(15 < uint32(lv&65535)) == 0 {
		goto Ex
	}
	bcC = 65528
	ang = 3
	bcD = int32(uint32(lu&bcC)>>(uint(ang)%32))*ang + int32(uint32(lv&bcC)>>(uint(ang)%32))
	bcE = bcD<<6 + int32(base.Ui32(int32(5377344))>>(uint(bcD<<1)%32))&192 - -64
Ey:
	cri = bcE | (lv&7 | lu<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(gn)+12)) = uint16(cri)
	SC = lr + E0
	if uint32(SC) < uint32(alP) {
		goto Ez
	}
	E2 = alP
EA:
	bcF = 2
	anh = E0 + bcF
	if uint32(al) < uint32(int32(uint32(lr)>>(uint(bcF)%32))) {
		goto EB
	}
	SD = anh
EC:
	if uint32(E2) < uint32(SD) {
		goto ED
	}
	bcI = E2
EE:
	E3 = SD
EF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bcI == E3 {
		goto EG
	}
	c7j = *(*int64)(unsafe.Add(a, uint32(d+E3&e)))
	bcJ = base.I32_wrap_i64(int64(uint64(c7j*Oo) >> 49))
	anj = 1
	bcK = EA + bcJ<<(uint(anj)%32)
	bcL = int32(*(*uint16)(unsafe.Add(a, uint32(bcK))))
	crj = bcL + anj
	*(*uint16)(unsafe.Add(a, uint32(bcK))) = uint16(crj)
	crk = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bcM = 2
	crl = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Ex+bcL&crk<<(uint(bcM)%32)+bcJ<<(uint(crl)%32)<<(uint(bcM)%32)))) = E3
	E3 = E3 + anj
	goto EF
gn:
	bby = bbx
	bbz = amJ
	bbA = amK
	bbB = 0
	goto gp
x:
	bbw = 1
	gC = s3
	lk = s4
	ll = s5
	lm = s6
	bbm = bbn
	Sq = Sq + bbw
	amR = amR + bbw
	ln = s7
	goto Ei
EH:
	gD = EP
	amX = amU
	amY = amV
	amZ = amW
EI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bbt = gD + amT
	if uint32(bbq) <= uint32(bbt) {
		goto gt
	}
	cqV = int32(*(*uint8)(unsafe.Add(a, uint32(gD+aR))))
	cqW = int32(*(*uint8)(unsafe.Add(a, uint32(bbt))))
	if cqV != cqW {
		goto gt
	}
	gD = gD + 1
	amX = amX - 6
	amY = amY + 4
	amZ = amZ - 135
	goto EI
gq:
	goto EH
EJ:
	if gD == 0 {
		s3 = gC
		s4 = lk
		s5 = ll
		s6 = lm
		s7 = ln
		goto x
	}
	cqX = *(*int32)(unsafe.Add(a, uint32(EM)+8))
	if uint32(cqX+gD) <= uint32(d7) {
		s3 = gC
		s4 = lk
		s5 = ll
		s6 = lm
		s7 = ln
		goto x
	}
	c7g = *(*int64)(unsafe.Add(a, uint32(EM)+16))
	cqY = int32(*(*uint8)(unsafe.Add(a, uint32(amS+d7))))
	am0 = int32(int64(bbp+(EL+a89)) + int64((base.I32_wrap_i64(int64(uint64(c7g)>>(uint(base.I64_extend_i32_u(amX))%64)))&63-amY)<<(uint(cqY)%32)))
	if uint32(R4) < uint32(am0) {
		s3 = gC
		s4 = lk
		s5 = ll
		s6 = lm
		s7 = ln
		goto x
	}
	bbu = (base.I32_clz(am0)^31)*-30 - amZ
	if uint32(bbu) < uint32(gC) {
		s3 = gC
		s4 = lk
		s5 = ll
		s6 = lm
		s7 = ln
		goto x
	}
	bbv = ln + 1
	*(*int32)(unsafe.Add(a, uint32(Sp)+24)) = bbv
	s3 = bbu
	s4 = gD
	s5 = am0
	s6 = d7 - gD
	s7 = bbv
	goto x
gt:
	goto EJ
EK:
	Sr = am5
	s8 = bbT
	EQ = bbU
	ER = bbV
	Ss = Ss + 1
	goto Em
En:
	s9 = 2
	bbC = Ss << (uint(s9) % 32)
	lo = *(*int32)(unsafe.Add(a, uint32(a88+bbC)))
	bbD = lo + 24
	St = 1
	bbE = *(*int32)(unsafe.Add(a, uint32(lo)+20))
	bbF = bbD + St<<(uint(bbE)%32)<<(uint(s9)%32)
	c7h = *(*int64)(unsafe.Add(a, uint32(aR)))
	bbG = 64
	cqZ = *(*int32)(unsafe.Add(a, uint32(lo)+12))
	bbH = *(*int32)(unsafe.Add(a, uint32(lo)+16))
	bbI = base.I32_wrap_i64(int64(uint64(c7h&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bbG-cqZ))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bbG-bbH)) % 64)))
	bbJ = int32(*(*uint16)(unsafe.Add(a, uint32(bbF+bbI<<(uint(St)%32)))))
	bbK = bbF + St<<(uint(bbH)%32)<<(uint(St)%32)
	cq0 = *(*int32)(unsafe.Add(a, uint32(bbD+int32(base.Ui32(int32(-1))>>(uint(32-bbE)%32))&bbI<<(uint(s9)%32))))
	cq1 = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	bbL = bbK + cq1<<(uint(s9)%32)
	bbM = *(*int32)(unsafe.Add(a, uint32(bbC+a87)))
	Su = EL + ami - bbM
	am1 = *(*int32)(unsafe.Add(a, uint32(lo)+8))
	cq2 = *(*int32)(unsafe.Add(a, uint32(lo)))
	if cq2 != -558043680 {
		goto EL
	}
	am2 = bbL
EM:
	gE = Sr
	ta = s8
	tb = EQ
	tc = ER
	d8 = s8
	td = 0
EN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if td != 4 {
		goto EO
	}
	bbR = 3
	if uint32(d8) <= uint32(bbR) {
		goto EP
	}
	bbS = d8
EQ:
	am5 = gE
	bbT = ta
	bbU = tb
	Sv = bbS
	bbV = tc
	bbW = base.B2i32(bbJ == 65535)
	bbX = bbK + cq0<<(uint(s9)%32) + bbJ<<(uint(s9)%32)
ER:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bbY = Sv + Sl
	tf = bbW
	lp = bbX
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tf != 0 {
		goto EK
	}
	bbZ = *(*int32)(unsafe.Add(a, uint32(lp)))
	tg = lp + 4
	th = bbZ & -2147483648
	am6 = bbZ & 2147483647
	am7 = Su - am6
	if base.B2i32(uint32(e) < uint32(bbY))|base.B2i32(uint32(R4) < uint32(am7)) != 0 {
		tf = th
		lp = tg
		goto aB
	}
	bb0 = am1 - am6
	if uint32(bb0) < uint32(d4) {
		goto ES
	}
	am8 = d4
ET:
	if uint32(am8) <= uint32(Sv) {
		tf = th
		lp = tg
		goto aB
	}
	cq6 = *(*int32)(unsafe.Add(a, uint32(d+bbY-3)))
	am9 = am6 + am2
	cq7 = *(*int32)(unsafe.Add(a, uint32(am9+Sv-3)))
	if cq6 != cq7 {
		tf = th
		lp = tg
		goto aB
	}
	bb1 = am8 + aR
	ET = 0
	ana = 960
EU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb2 = ET + aR
	if uint32(bb1-4) < uint32(bb2) {
		goto gu
	}
	cq8 = *(*int32)(unsafe.Add(a, uint32(bb2)))
	cq9 = *(*int32)(unsafe.Add(a, uint32(ET+am9)))
	if cq8 != cq9 {
		goto gu
	}
	ET = ET + 4
	ana = ana + 540
	goto EU
EL:
	cq3 = *(*int32)(unsafe.Add(a, uint32(bbL)))
	am2 = cq3
	goto EM
aC:
	gE = EV
	ta = EW
	tb = EX
	tc = EY
	d8 = EZ
	td = td + 1
	goto EN
gv:
	EU = 0
	Sw = am3
EV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb5 = EU + am4
	if uint32(bbP) <= uint32(bb5) {
		goto gw
	}
	crc = int32(*(*uint8)(unsafe.Add(a, uint32(EU+(te+bbQ)))))
	crd = int32(*(*uint8)(unsafe.Add(a, uint32(bb5))))
	if crc != crd {
		goto gw
	}
	EU = EU + 1
	Sw = Sw + 135
	goto EV
EO:
	ES = *(*int32)(unsafe.Add(a, uint32(c+td<<2)))
	if base.B2i32(uint32(ES) <= uint32(Su-am1))|base.B2i32(uint32(Su) < uint32(ES)) != 0 {
		EV = gE
		EW = ta
		EX = tb
		EY = tc
		EZ = d8
		goto aC
	}
	bbN = am1 + (ES - Su)
	if uint32(bbN) < uint32(d4) {
		goto EW
	}
	bbO = d4
EX:
	bbP = aR + bbO
	bbQ = am2 + ami + baO - bbM - ES
	te = 0
	am3 = 936
EY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am4 = te + aR
	if uint32(bbP-4) < uint32(am4) {
		goto gv
	}
	cq4 = *(*int32)(unsafe.Add(a, uint32(am4)))
	cq5 = *(*int32)(unsafe.Add(a, uint32(te+bbQ)))
	if cq4 != cq5 {
		goto gv
	}
	te = te + 4
	am3 = am3 + 540
	goto EY
EW:
	bbO = bbN
	goto EX
EP:
	bbS = bbR
	goto EQ
EZ:
	am5 = bb4
	bbT = lq
	bbU = am7
	Sv = lq
	bbV = 0
	bbW = th
	bbX = tg
	goto ER
ES:
	am8 = bb0
	goto ET
E0:
	lq = ET
	anb = ana
E1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb3 = lq + aR
	if uint32(bb1) <= uint32(bb3) {
		goto gx
	}
	cra = int32(*(*uint8)(unsafe.Add(a, uint32(lq+am9))))
	crb = int32(*(*uint8)(unsafe.Add(a, uint32(bb3))))
	if cra != crb {
		goto gx
	}
	lq = lq + 1
	anb = anb + 135
	goto E1
gu:
	goto E0
E2:
	if uint32(lq) < 4 {
		tf = th
		lp = tg
		goto aB
	}
	bb4 = (base.I32_clz(am7)^31)*-30 + anb
	if uint32(bb4) <= uint32(am5) {
		tf = th
		lp = tg
		goto aB
	}
	goto EZ
gx:
	goto E2
E3:
	Sx = te + EU
	if uint32(Sx) < 2 {
		EV = gE
		EW = ta
		EX = tb
		EY = tc
		EZ = d8
		goto aC
	}
	bb6 = Sw + 39
	if uint32(bb6) <= uint32(gE) {
		EV = gE
		EW = ta
		EX = tb
		EY = tc
		EZ = d8
		goto aC
	}
	if td != 0 {
		goto E4
	}
	anc = bb6
E5:
	if uint32(anc) <= uint32(gE) {
		EV = gE
		EW = ta
		EX = tb
		EY = tc
		EZ = d8
		goto aC
	}
	if uint32(d8) < uint32(Sx) {
		goto E6
	}
	bb7 = d8
E7:
	EV = anc
	EW = Sx
	EX = ES
	EY = 0
	EZ = bb7
	goto aC
gw:
	goto E3
E4:
	anc = Sw - int32(base.Ui32(int32(117264))>>(uint(td&2)%32))&4
	goto E5
E6:
	bb7 = Sx
	goto E7
Eo:
	bb8 = sZ + R2
	if uint32(bb8) < uint32(bP) {
		goto E8
	}
	bb9 = bP
E9:
	lr = amx
	al = baE
	E0 = sZ
	Sy = baF
	bS = amA
	Sz = bb9
	goto gr
E8:
	bb9 = bb8
	goto E9
gs:
	c5 = al + 15
	goto aA
Ep:
	c5 = int32(base.Ui32(int32(158663784))>>(uint(bce<<2)%32)) & 15
	goto aA
Eq:
	c5 = int32(base.Ui32(int32(266017486))>>(uint(bcf<<2)%32)) & 15
	goto aA
Er:
	SA = 1
	E1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bcp = 2
	SB = int32(int64(lt-bcn)+int64(SA<<(uint(E1+bcp)%32))) - 16
	ane = base.I32_clz(SB) ^ 31 - SA
	bcq = int32(uint32(SB)>>(uint(ane)%32)) & SA
	bcr = -1
	bcs = ane - E1
	anf = int32(int64(SB&int32(int64(bcr<<(uint(E1)%32))^int64(bcr))+bco)+int64((bcq|bcs<<(uint(SA)%32)+65534)<<(uint(E1)%32))) | bcs<<10
	bct = int32(uint32(SB-(bcq|bcp)<<(uint(ane)%32)) >> (uint(E1) % 32))
	goto Es
Et:
	bcu = 2
	bcv = bS - bcu
	bcw = 1
	bcx = base.I32_clz(bcv) ^ 31 - bcw
	lu = bcx<<(uint(bcw)%32) + int32(uint32(bcv)>>(uint(bcx)%32)) + bcu
	goto b0
Eu:
	bcy = 22
	goto Ev
Ew:
	bcz = ti - 6
	bcA = 1
	bcB = base.I32_clz(bcz) ^ 31 - bcA
	lv = bcB<<(uint(bcA)%32) + int32(uint32(bcz)>>(uint(bcB)%32)) + 4
	goto c8
Ex:
	bcE = lv << 3 & 64
	goto Ey
Ez:
	E2 = SC
	goto EA
EB:
	bcG = SC - al<<2
	if uint32(bcG) < uint32(anh) {
		goto Fa
	}
	ani = bcG
Fb:
	if uint32(E2) < uint32(ani) {
		goto Fc
	}
	bcH = ani
Fd:
	SD = bcH
	goto EC
Fa:
	ani = anh
	goto Fb
Fc:
	bcH = E2
	goto Fd
ED:
	bcI = SD
	goto EE
EG:
	a9d = SC
	alQ = lr<<1 + R1 + E0
	gn = gn + 16
	a9e = 0
	goto Ah
Dl:
	bcP = Z + 17
	if uint32(bcP) < uint32(Ew) {
		goto Fe
	}
	bcQ = Ew
Ff:
	tj = E4
	anl = ank
Fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bcQ) <= uint32(tj) {
		Z = tj
		sH = anl
		goto c5
	}
	c7k = *(*int64)(unsafe.Add(a, uint32(d+tj&e)))
	bcR = base.I32_wrap_i64(int64(uint64(c7k*Oo) >> 49))
	bcS = 1
	bcT = EA + bcR<<(uint(bcS)%32)
	bcU = int32(*(*uint16)(unsafe.Add(a, uint32(bcT))))
	crm = bcU + bcS
	*(*uint16)(unsafe.Add(a, uint32(bcT))) = uint16(crm)
	crn = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bcV = 2
	cro = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Ex+bcU&crn<<(uint(bcV)%32)+bcR<<(uint(cro)%32)<<(uint(bcV)%32)))) = tj
	bcW = 4
	tj = tj + bcW
	anl = anl + bcW
	goto Fg
Fe:
	bcQ = bcP
	goto Ff
Dm:
	bcY = bcX
	goto Dn
z7:
	ano = ann
	goto z8
z9:
	SG = 64
	goto Aa
Ac:
	bde = N + SF
	if uint32(bde) < uint32(bT) {
		goto Fh
	}
	ans = bT
Fi:
	if uint32(N) < uint32(bT) {
		goto Fj
	}
	ant = bT
Fk:
	anu = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bdf = anu + 196608
	anv = N & e
	aS = d + anv
	lw = tl - N
	anw = aS + lw
	bdg = anw - 4
	crw = *(*int32)(unsafe.Add(a, uint32(aS)))
	SH = int32(uint32(crw*506832829) >> 17)
	crx = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if crx == 0 {
		goto Fl
	}
	anx = 0
	if N == anx {
		goto Fm
	}
	bdi = 1
	bdj = int32(*(*uint8)(unsafe.Add(a, uint32(d+(N-bdi)&e))))
	if N == bdi {
		anz = anx
		SI = bdj
		goto gy
	}
	cry = int32(*(*uint8)(unsafe.Add(a, uint32(d+(N-2)&e))))
	anz = cry
	SI = bdj
gy:
	crz = int32(*(*uint8)(unsafe.Add(a, uint32(anz+bc8))))
	crA = int32(*(*uint8)(unsafe.Add(a, uint32(SI+D))))
	crB = int32(*(*uint8)(unsafe.Add(a, uint32(bc9+(crz|crA)))))
	bdk = SI
	anA = crB
Fn:
	E5 = *(*int32)(unsafe.Add(a, uint32(bc7+anA<<2)))
	bdl = *(*int32)(unsafe.Add(a, uint32(f)+60))
	crC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	anB = 0
	lx = anB
	ly = 0
	lz = anB
	d9 = 1060
	gG = anB
Fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lz != 4 {
		goto Fp
	}
	bdq = 3
	if uint32(gG) <= uint32(bdq) {
		goto Fq
	}
	bdr = gG
Fr:
	anG = anu + SH<<1
	crI = int32(*(*uint16)(unsafe.Add(a, uint32(anG)+uint32(_consts[8]))))
	crJ = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bds = anu + SH<<2
	crK = *(*int32)(unsafe.Add(a, uint32(bds)))
	anH = N - crK
	anI = lx
	anJ = ly
	bdt = 0
	SK = d9
	bdu = crJ
	anK = bdr
	bdv = crI
	bdw = anH
Fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bdx = anK + anv
	tr = bdt
	lB = bdu
	ts = bdv
	tt = bdw
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lB == 0 {
		goto gz
	}
	c6 = tr + tt
	if uint32(ant) < uint32(c6) {
		goto gz
	}
	tu = lB - 1
	bdy = bdl + ts&65535<<2
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(bdy))))
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(bdy)+2)))
	if uint32(e) < uint32(bdx) {
		tr = c6
		lB = tu
		ts = tw
		tt = tv
		goto aD
	}
	bdz = (N - c6) & e
	bdA = bdz + anK
	if uint32(e) < uint32(bdA) {
		tr = c6
		lB = tu
		ts = tw
		tt = tv
		goto aD
	}
	crL = *(*int32)(unsafe.Add(a, uint32(d+bdx-3)))
	crM = *(*int32)(unsafe.Add(a, uint32(bdA+d-3)))
	if crL != crM {
		tr = c6
		lB = tu
		ts = tw
		tt = tv
		goto aD
	}
	bdB = bdz + d
	E7 = 0
	anL = 960
Ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bdC = E7 + aS
	if uint32(bdg) < uint32(bdC) {
		goto gA
	}
	crN = *(*int32)(unsafe.Add(a, uint32(bdC)))
	crO = *(*int32)(unsafe.Add(a, uint32(E7+bdB)))
	if crN != crO {
		goto gA
	}
	E7 = E7 + 4
	anL = anL + 540
	goto Ft
Fh:
	ans = bde
	goto Fi
Fj:
	ant = N
	goto Fk
Fl:
	bdh = 0
	bdk = bdh
	anA = bdh
	goto Fn
Fm:
	anz = anx
	SI = 0
	goto gy
Fp:
	anC = *(*int32)(unsafe.Add(a, uint32(c+lz<<2)))
	anD = N - anC
	if lz != 0 {
		goto Fu
	}
Fv:
	if base.B2i32(uint32(ant) < uint32(anC))|base.B2i32(uint32(N) <= uint32(anD)) != 0 {
		tn = lx
		to = ly
		tp = d9
		tq = gG
		goto y
	}
	bdm = d + anD&e
	E6 = 0
	anE = 936
Fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bdn = E6 + aS
	if uint32(bdg) < uint32(bdn) {
		goto gB
	}
	crE = *(*int32)(unsafe.Add(a, uint32(bdn)))
	crF = *(*int32)(unsafe.Add(a, uint32(E6+bdm)))
	if crE != crF {
		goto gB
	}
	E6 = E6 + 4
	anE = anE + 540
	goto Fw
y:
	lx = tn
	ly = to
	lz = lz + 1
	d9 = tp
	gG = tq
	goto Fo
Fu:
	crD = int32(*(*uint8)(unsafe.Add(a, uint32(bdf+anD&65535))))
	if crD != SH&255 {
		tn = lx
		to = ly
		tp = d9
		tq = gG
		goto y
	}
	goto Fv
Fx:
	lA = E6
	SJ = anE
Fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bdo = lA + aS
	if uint32(anw) <= uint32(bdo) {
		goto gC
	}
	crG = int32(*(*uint8)(unsafe.Add(a, uint32(lA+bdm))))
	crH = int32(*(*uint8)(unsafe.Add(a, uint32(bdo))))
	if crG != crH {
		goto gC
	}
	lA = lA + 1
	SJ = SJ + 135
	goto Fy
gB:
	goto Fx
Fz:
	if uint32(lA) < 2 {
		tn = lx
		to = ly
		tp = d9
		tq = gG
		goto y
	}
	bdp = SJ + 39
	if uint32(bdp) <= uint32(d9) {
		tn = lx
		to = ly
		tp = d9
		tq = gG
		goto y
	}
	if lz != 0 {
		goto FA
	}
	anF = bdp
FB:
	if uint32(anF) <= uint32(d9) {
		tn = lx
		to = ly
		tp = d9
		tq = gG
		goto y
	}
	tn = lA
	to = anC
	tp = anF
	tq = lA
	goto y
gC:
	goto Fz
FA:
	anF = SJ - int32(base.Ui32(int32(117264))>>(uint(lz&2)%32))&4
	goto FB
Fq:
	bdr = bdq
	goto Fr
FC:
	anI = lC
	anJ = c6
	bdt = c6
	SK = bdE
	bdu = tu
	anK = lC
	bdv = tw
	bdw = tv
	goto Fs
FD:
	anN = 65535
	*(*uint8)(unsafe.Add(a, uint32(bdf+N&anN))) = uint8(SH)
	anO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bdF = bdl + anO<<2
	if uint32(anN) <= uint32(anH) {
		goto FE
	}
	bdG = anH
FF:
	*(*uint16)(unsafe.Add(a, uint32(bdF))) = uint16(bdG)
	crR = int32(*(*uint16)(unsafe.Add(a, uint32(anG)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bdF)+2)) = uint16(crR)
	*(*int32)(unsafe.Add(a, uint32(bds))) = N
	crS = anO + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(crS)
	*(*uint16)(unsafe.Add(a, uint32(anG)+uint32(_consts[8]))) = uint16(anO)
	if SK != 1060 {
		bdW = SK
		goto gD
	}
	bdH = 1060
	SL = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bdI = *(*int32)(unsafe.Add(a, uint32(SL)+24))
	bdJ = *(*int32)(unsafe.Add(a, uint32(SL)+20))
	if uint32(bdI) < uint32(int32(uint32(bdJ)>>7)) {
		bdW = bdH
		goto gD
	}
	crT = *(*int32)(unsafe.Add(a, uint32(aS)))
	crU = *(*int32)(unsafe.Add(a, uint32(E5)+28))
	bdK = 0
	lD = anI
	lE = bdI
	lF = anJ
	gH = bdH
	lG = bdK
	anP = bdK
	SM = int32(uint32(crT*506832829)>>17) & 32766
	bdL = bdJ
FG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if anP == 2 {
		bdX = lD
		bdY = lF
		bdZ = gH
		bd0 = lG
		goto gE
	}
	bdM = bdL + 1
	*(*int32)(unsafe.Add(a, uint32(SL)+20)) = bdM
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(crU+SM))))
	if base.B2i32(ea == 0)|base.B2i32(uint32(lw) < uint32(ea)) != 0 {
		tx = lD
		ty = lE
		tz = lF
		tA = gH
		tB = lG
		goto z
	}
	anQ = *(*int32)(unsafe.Add(a, uint32(E5)))
	crV = *(*int32)(unsafe.Add(a, uint32(anQ)+164))
	bdN = ea << 2
	crW = *(*int32)(unsafe.Add(a, uint32(anQ+bdN)+32))
	crX = *(*int32)(unsafe.Add(a, uint32(E5)+24))
	bdO = int32(*(*uint16)(unsafe.Add(a, uint32(crX+SM<<1))))
	anR = crV + crW + bdO*ea
	bdP = anR + ea
	bdQ = 0
	E8 = bdQ
	anS = -960
	anT = bdQ - bdN
	anU = ea * 6
FH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bdR = E8 + anR
	if uint32(bdP-4) < uint32(bdR) {
		goto gF
	}
	crY = *(*int32)(unsafe.Add(a, uint32(bdR)))
	crZ = *(*int32)(unsafe.Add(a, uint32(E8+aS)))
	if crY != crZ {
		goto gF
	}
	E8 = E8 + 4
	anS = anS - 540
	anT = anT + 16
	anU = anU - 24
	goto FH
gz:
	goto FD
FI:
	lC = E7
	anM = anL
FJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bdD = lC + aS
	if uint32(anw) <= uint32(bdD) {
		goto gG
	}
	crP = int32(*(*uint8)(unsafe.Add(a, uint32(lC+bdB))))
	crQ = int32(*(*uint8)(unsafe.Add(a, uint32(bdD))))
	if crP != crQ {
		goto gG
	}
	lC = lC + 1
	anM = anM + 135
	goto FJ
gA:
	goto FI
FK:
	if uint32(lC) < 4 {
		tr = c6
		lB = tu
		ts = tw
		tt = tv
		goto aD
	}
	bdE = (base.I32_clz(c6)^31)*-30 + anM
	if uint32(bdE) <= uint32(SK) {
		tr = c6
		lB = tu
		ts = tw
		tt = tv
		goto aD
	}
	goto FC
gG:
	goto FK
FE:
	bdG = anN
	goto FF
gE:
	cr4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cr5 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bd1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	SN = bdX
	anZ = bdY
	SO = bdZ
	an0 = bd0
	SP = 0
FL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if SP != cr5 {
		goto FM
	}
	if 1061 <= uint32(SO) {
		goto FN
	}
	bgD = 1
	ao5 = tm + bgD
	Fz = N + bgD
	if uint32(Fz) <= uint32(anr) {
		N = Fz
		tm = ao5
		goto c4
	}
	if uint32(anr+SG<<2) < uint32(Fz) {
		goto FO
	}
	bgO = N + 9
	if uint32(bgO) < uint32(ann) {
		goto FP
	}
	bgP = ann
FQ:
	gQ = Fz
	apb = ao5
FR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bgP) <= uint32(gQ) {
		N = gQ
		tm = apb
		goto c4
	}
	apc = *(*int32)(unsafe.Add(a, uint32(f)+56))
	apd = 65535
	ctp = *(*int32)(unsafe.Add(a, uint32(d+gQ&e)))
	ape = int32(uint32(ctp*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(apc+gQ&apd)+uint32(_consts[7]))) = uint8(ape)
	ctq = *(*int32)(unsafe.Add(a, uint32(f)+60))
	apf = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bgQ = 2
	bgR = ctq + apf<<(uint(bgQ)%32)
	bgS = apc + ape<<(uint(bgQ)%32)
	ctr = *(*int32)(unsafe.Add(a, uint32(bgS)))
	bgT = gQ - ctr
	if uint32(apd) <= uint32(bgT) {
		goto FS
	}
	bgU = bgT
FT:
	*(*uint16)(unsafe.Add(a, uint32(bgR))) = uint16(bgU)
	bgV = 1
	bgW = apc + ape<<(uint(bgV)%32)
	cts = int32(*(*uint16)(unsafe.Add(a, uint32(bgW)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bgR)+2)) = uint16(cts)
	ctt = apf + bgV
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(ctt)
	*(*int32)(unsafe.Add(a, uint32(bgS))) = gQ
	*(*uint16)(unsafe.Add(a, uint32(bgW)+uint32(_consts[8]))) = uint16(apf)
	bgX = 2
	gQ = gQ + bgX
	apb = apb + bgX
	goto FR
gD:
	bdX = anI
	bdY = anJ
	bdZ = bdW
	bd0 = 0
	goto gE
z:
	bdV = 1
	lD = tx
	lE = ty
	lF = tz
	gH = tA
	lG = tB
	anP = anP + bdV
	SM = SM + bdV
	bdL = bdM
	goto FG
FU:
	gI = E8
	anV = anS
	anW = anT
	anX = anU
FV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bdS = gI + anR
	if uint32(bdP) <= uint32(bdS) {
		goto gH
	}
	cr0 = int32(*(*uint8)(unsafe.Add(a, uint32(gI+aS))))
	cr1 = int32(*(*uint8)(unsafe.Add(a, uint32(bdS))))
	if cr0 != cr1 {
		goto gH
	}
	gI = gI + 1
	anV = anV - 135
	anW = anW + 4
	anX = anX - 6
	goto FV
gF:
	goto FU
FW:
	if gI == 0 {
		tx = lD
		ty = lE
		tz = lF
		tA = gH
		tB = lG
		goto z
	}
	cr2 = *(*int32)(unsafe.Add(a, uint32(E5)+8))
	if uint32(cr2+gI) <= uint32(ea) {
		tx = lD
		ty = lE
		tz = lF
		tA = gH
		tB = lG
		goto z
	}
	c7m = *(*int64)(unsafe.Add(a, uint32(E5)+16))
	cr3 = int32(*(*uint8)(unsafe.Add(a, uint32(anQ+ea))))
	anY = int32(int64(ans+bdb+bdO) + int64((base.I32_wrap_i64(int64(uint64(c7m)>>(uint(base.I64_extend_i32_u(anX))%64)))&63-anW)<<(uint(cr3)%32)))
	if uint32(crC) < uint32(anY) {
		tx = lD
		ty = lE
		tz = lF
		tA = gH
		tB = lG
		goto z
	}
	bdT = (base.I32_clz(anY)^31)*-30 - anV
	if uint32(bdT) < uint32(gH) {
		tx = lD
		ty = lE
		tz = lF
		tA = gH
		tB = lG
		goto z
	}
	bdU = lE + 1
	*(*int32)(unsafe.Add(a, uint32(SL)+24)) = bdU
	tx = gI
	ty = bdU
	tz = anY
	tA = bdT
	tB = ea - gI
	goto z
gH:
	goto FW
FX:
	SN = bej
	anZ = bek
	SO = an5
	an0 = bel
	SP = SP + 1
	goto FL
FM:
	tC = 2
	bd2 = SP << (uint(tC) % 32)
	lH = *(*int32)(unsafe.Add(a, uint32(bc6+bd2)))
	bd3 = lH + 24
	SQ = 1
	bd4 = *(*int32)(unsafe.Add(a, uint32(lH)+20))
	bd5 = bd3 + SQ<<(uint(bd4)%32)<<(uint(tC)%32)
	c7n = *(*int64)(unsafe.Add(a, uint32(aS)))
	bd6 = 64
	cr6 = *(*int32)(unsafe.Add(a, uint32(lH)+12))
	bd7 = *(*int32)(unsafe.Add(a, uint32(lH)+16))
	bd8 = base.I32_wrap_i64(int64(uint64(c7n&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bd6-cr6))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bd6-bd7)) % 64)))
	bd9 = int32(*(*uint16)(unsafe.Add(a, uint32(bd5+bd8<<(uint(SQ)%32)))))
	bea = bd5 + SQ<<(uint(bd7)%32)<<(uint(SQ)%32)
	cr7 = *(*int32)(unsafe.Add(a, uint32(bd3+int32(base.Ui32(int32(-1))>>(uint(32-bd4)%32))&bd8<<(uint(tC)%32))))
	cr8 = *(*int32)(unsafe.Add(a, uint32(bd2+bc5)))
	SR = cr4 + ans - cr8
	an1 = *(*int32)(unsafe.Add(a, uint32(lH)+8))
	cr9 = *(*int32)(unsafe.Add(a, uint32(lH)+4))
	beb = bea + cr9<<(uint(tC)%32)
	csa = *(*int32)(unsafe.Add(a, uint32(lH)))
	if csa != -558043680 {
		goto FY
	}
	an2 = beb
FZ:
	tD = SN
	tE = anZ
	eb = SN
	gJ = SO
	tF = 0
	tG = an0
F0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tF != 4 {
		goto F1
	}
	beh = 3
	if uint32(eb) <= uint32(beh) {
		goto F2
	}
	bei = eb
F3:
	bej = tD
	bek = tE
	ST = bei
	an5 = gJ
	bel = tG
	bem = bea + cr7<<(uint(tC)%32) + bd9<<(uint(tC)%32)
	ben = base.B2i32(bd9 == 65535)
F4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	beo = ST + anv
	lI = bem
	tI = ben
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if tI != 0 {
		goto FX
	}
	bep = *(*int32)(unsafe.Add(a, uint32(lI)))
	tJ = lI + 4
	tK = bep & -2147483648
	an6 = bep & 2147483647
	an7 = SR - an6
	if base.B2i32(uint32(e) < uint32(beo))|base.B2i32(uint32(bd1) < uint32(an7)) != 0 {
		lI = tJ
		tI = tK
		goto aE
	}
	beq = an1 - an6
	if uint32(beq) < uint32(lw) {
		goto F5
	}
	an8 = lw
F6:
	if uint32(an8) <= uint32(ST) {
		lI = tJ
		tI = tK
		goto aE
	}
	cse = *(*int32)(unsafe.Add(a, uint32(d+beo-3)))
	an9 = an6 + an2
	csf = *(*int32)(unsafe.Add(a, uint32(an9+ST-3)))
	if cse != csf {
		lI = tJ
		tI = tK
		goto aE
	}
	ber = aS + an8
	E9 = 0
	aoa = 960
F7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bes = E9 + aS
	if uint32(ber-4) < uint32(bes) {
		goto gI
	}
	csg = *(*int32)(unsafe.Add(a, uint32(bes)))
	csh = *(*int32)(unsafe.Add(a, uint32(E9+an9)))
	if csg != csh {
		goto gI
	}
	E9 = E9 + 4
	aoa = aoa + 540
	goto F7
FY:
	csb = *(*int32)(unsafe.Add(a, uint32(beb)))
	an2 = csb
	goto FZ
aF:
	tD = Fb
	tE = Fc
	eb = Fd
	gJ = Fe
	tF = tF + 1
	tG = Ff
	goto F0
gJ:
	SU = an3
	Fa = 0
F8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bev = an4 + Fa
	if uint32(bef) <= uint32(bev) {
		goto gK
	}
	csk = int32(*(*uint8)(unsafe.Add(a, uint32(tH+beg+Fa))))
	csl = int32(*(*uint8)(unsafe.Add(a, uint32(bev))))
	if csk != csl {
		goto gK
	}
	SU = SU + 135
	Fa = Fa + 1
	goto F8
F1:
	SS = *(*int32)(unsafe.Add(a, uint32(c+tF<<2)))
	if base.B2i32(uint32(SS) <= uint32(SR-an1))|base.B2i32(uint32(SR) < uint32(SS)) != 0 {
		Fb = tD
		Fc = tE
		Fd = eb
		Fe = gJ
		Ff = tG
		goto aF
	}
	bec = SR - SS
	bed = an1 - bec
	if uint32(bed) < uint32(lw) {
		goto F9
	}
	bee = lw
Ga:
	bef = aS + bee
	beg = bec + an2
	tH = 0
	an3 = 936
Gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an4 = tH + aS
	if uint32(bef-4) < uint32(an4) {
		goto gJ
	}
	csc = *(*int32)(unsafe.Add(a, uint32(an4)))
	csd = *(*int32)(unsafe.Add(a, uint32(tH+beg)))
	if csc != csd {
		goto gJ
	}
	tH = tH + 4
	an3 = an3 + 540
	goto Gb
F9:
	bee = bed
	goto Ga
F2:
	bei = beh
	goto F3
Gc:
	bej = lJ
	bek = an7
	ST = lJ
	an5 = beu
	bel = 0
	bem = tJ
	ben = tK
	goto F4
F5:
	an8 = beq
	goto F6
Gd:
	lJ = E9
	aob = aoa
Ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bet = lJ + aS
	if uint32(ber) <= uint32(bet) {
		goto gL
	}
	csi = int32(*(*uint8)(unsafe.Add(a, uint32(lJ+an9))))
	csj = int32(*(*uint8)(unsafe.Add(a, uint32(bet))))
	if csi != csj {
		goto gL
	}
	lJ = lJ + 1
	aob = aob + 135
	goto Ge
gI:
	goto Gd
Gf:
	if uint32(lJ) < 4 {
		lI = tJ
		tI = tK
		goto aE
	}
	beu = (base.I32_clz(an7)^31)*-30 + aob
	if uint32(beu) <= uint32(an5) {
		lI = tJ
		tI = tK
		goto aE
	}
	goto Gc
gL:
	goto Gf
Gg:
	SV = tH + Fa
	if uint32(SV) < 2 {
		Fb = tD
		Fc = tE
		Fd = eb
		Fe = gJ
		Ff = tG
		goto aF
	}
	bew = SU + 39
	if uint32(bew) <= uint32(gJ) {
		Fb = tD
		Fc = tE
		Fd = eb
		Fe = gJ
		Ff = tG
		goto aF
	}
	if tF != 0 {
		goto Gh
	}
	aoc = bew
Gi:
	if uint32(aoc) <= uint32(gJ) {
		Fb = tD
		Fc = tE
		Fd = eb
		Fe = gJ
		Ff = tG
		goto aF
	}
	if uint32(eb) < uint32(SV) {
		goto Gj
	}
	bex = eb
Gk:
	Fb = SV
	Fc = SS
	Fd = bex
	Fe = aoc
	Ff = 0
	goto aF
gK:
	goto Gg
Gh:
	aoc = SU - int32(base.Ui32(int32(117264))>>(uint(tF&2)%32))&4
	goto Gi
Gj:
	bex = SV
	goto Gk
FN:
	csm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	aod = SN
	bey = anZ
	tL = N
	bez = SO
	beA = an0
	aoe = 0
	SW = csm
	beB = lw
	aof = tm
	aog = bdk
	SX = N + (SF + anp)
	beC = anA
	beD = bd1
Gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = tL + 1
	beE = bk + SF
	if uint32(beE) < uint32(bT) {
		goto Gm
	}
	Fg = bT
Gn:
	beF = 1
	beG = aod - beF
	ec = beB - beF
	if uint32(beG) < uint32(ec) {
		goto Go
	}
	beH = ec
Gp:
	csn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if csn < 5 {
		goto Gq
	}
	beI = 0
Gr:
	aoh = *(*int32)(unsafe.Add(a, uint32(f)+56))
	beJ = aoh + 196608
	aoi = bk & e
	aT = d + aoi
	aoj = aT + ec
	beK = aoj - 4
	if uint32(bk) < uint32(bT) {
		goto Gs
	}
	aok = bT
Gt:
	if uint32(SX) < uint32(bT) {
		goto Gu
	}
	beL = bT
Gv:
	cso = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cso != 0 {
		goto Gw
	}
	beN = aog
	aol = beC
Gx:
	Fh = *(*int32)(unsafe.Add(a, uint32(bc7+aol<<2)))
	beO = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aom = 0
	css = *(*int32)(unsafe.Add(a, uint32(aT)))
	SY = int32(uint32(css*506832829) >> 17)
	lK = aom
	lL = aom
	ed = 1060
	lM = aom
	gK = beI
Gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lM != 4 {
		goto Gz
	}
	beT = 3
	if uint32(gK) <= uint32(beT) {
		goto GA
	}
	beU = gK
GB:
	aor = aoh + SY<<1
	csy = int32(*(*uint16)(unsafe.Add(a, uint32(aor)+uint32(_consts[8]))))
	csz = *(*int32)(unsafe.Add(a, uint32(f)+52))
	beV = aoh + SY<<2
	csA = *(*int32)(unsafe.Add(a, uint32(beV)))
	aos = bk - csA
	aot = lK
	aou = lL
	S0 = ed
	beW = 0
	beX = csz
	aov = beU
	beY = csy
	beZ = aos
GC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be0 = aov + aoi
	tQ = beW
	lO = beX
	tR = beY
	tS = beZ
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lO == 0 {
		goto gM
	}
	c7 = tQ + tS
	if uint32(aok) < uint32(c7) {
		goto gM
	}
	tT = lO - 1
	be1 = beO + tR&65535<<2
	tU = int32(*(*uint16)(unsafe.Add(a, uint32(be1))))
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(be1)+2)))
	if uint32(e) < uint32(be0) {
		tQ = c7
		lO = tT
		tR = tV
		tS = tU
		goto aG
	}
	be2 = (bk - c7) & e
	be3 = be2 + aov
	if uint32(e) < uint32(be3) {
		tQ = c7
		lO = tT
		tR = tV
		tS = tU
		goto aG
	}
	csB = *(*int32)(unsafe.Add(a, uint32(d+be0-3)))
	csC = *(*int32)(unsafe.Add(a, uint32(be3+d-3)))
	if csB != csC {
		tQ = c7
		lO = tT
		tR = tV
		tS = tU
		goto aG
	}
	be4 = be2 + d
	Fj = 0
	aow = 960
GD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be5 = Fj + aT
	if uint32(beK) < uint32(be5) {
		goto gN
	}
	csD = *(*int32)(unsafe.Add(a, uint32(be5)))
	csE = *(*int32)(unsafe.Add(a, uint32(Fj+be4)))
	if csD != csE {
		goto gN
	}
	Fj = Fj + 4
	aow = aow + 540
	goto GD
Gm:
	Fg = beE
	goto Gn
Go:
	beH = beG
	goto Gp
Gq:
	beI = beH
	goto Gr
Gs:
	aok = bk
	goto Gt
Gu:
	beL = SX
	goto Gv
Gw:
	csp = int32(*(*uint8)(unsafe.Add(a, uint32(aog+bc8))))
	beM = int32(*(*uint8)(unsafe.Add(a, uint32(d+tL&e))))
	csq = int32(*(*uint8)(unsafe.Add(a, uint32(D+beM))))
	csr = int32(*(*uint8)(unsafe.Add(a, uint32(bc9+(csp|csq)))))
	beN = beM
	aol = csr
	goto Gx
Gz:
	aon = *(*int32)(unsafe.Add(a, uint32(c+lM<<2)))
	aoo = bk - aon
	if lM != 0 {
		goto GE
	}
GF:
	if base.B2i32(uint32(aok) < uint32(aon))|base.B2i32(uint32(bk) <= uint32(aoo)) != 0 {
		tM = lK
		tN = lL
		tO = ed
		tP = gK
		goto A
	}
	beP = d + aoo&e
	Fi = 0
	aop = 936
GG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	beQ = Fi + aT
	if uint32(beK) < uint32(beQ) {
		goto gO
	}
	csu = *(*int32)(unsafe.Add(a, uint32(beQ)))
	csv = *(*int32)(unsafe.Add(a, uint32(Fi+beP)))
	if csu != csv {
		goto gO
	}
	Fi = Fi + 4
	aop = aop + 540
	goto GG
A:
	lK = tM
	lL = tN
	ed = tO
	lM = lM + 1
	gK = tP
	goto Gy
GE:
	cst = int32(*(*uint8)(unsafe.Add(a, uint32(beJ+aoo&65535))))
	if cst != SY&255 {
		tM = lK
		tN = lL
		tO = ed
		tP = gK
		goto A
	}
	goto GF
GH:
	lN = Fi
	SZ = aop
GI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	beR = lN + aT
	if uint32(aoj) <= uint32(beR) {
		goto gP
	}
	csw = int32(*(*uint8)(unsafe.Add(a, uint32(lN+beP))))
	csx = int32(*(*uint8)(unsafe.Add(a, uint32(beR))))
	if csw != csx {
		goto gP
	}
	lN = lN + 1
	SZ = SZ + 135
	goto GI
gO:
	goto GH
GJ:
	if uint32(lN) < 2 {
		tM = lK
		tN = lL
		tO = ed
		tP = gK
		goto A
	}
	beS = SZ + 39
	if uint32(beS) <= uint32(ed) {
		tM = lK
		tN = lL
		tO = ed
		tP = gK
		goto A
	}
	if lM != 0 {
		goto GK
	}
	aoq = beS
GL:
	if uint32(aoq) <= uint32(ed) {
		tM = lK
		tN = lL
		tO = ed
		tP = gK
		goto A
	}
	tM = aon
	tN = lN
	tO = aoq
	tP = lN
	goto A
gP:
	goto GJ
GK:
	aoq = SZ - int32(base.Ui32(int32(117264))>>(uint(lM&2)%32))&4
	goto GL
GA:
	beU = beT
	goto GB
GM:
	aot = c7
	aou = lP
	S0 = be7
	beW = c7
	beX = tT
	aov = lP
	beY = tV
	beZ = tU
	goto GC
GN:
	S1 = 65535
	*(*uint8)(unsafe.Add(a, uint32(beJ+bk&S1))) = uint8(SY)
	be8 = beO + SW&S1<<2
	if uint32(S1) <= uint32(aos) {
		goto GO
	}
	be9 = aos
GP:
	*(*uint16)(unsafe.Add(a, uint32(be8))) = uint16(be9)
	csH = int32(*(*uint16)(unsafe.Add(a, uint32(aor)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(be8)+2)) = uint16(csH)
	*(*int32)(unsafe.Add(a, uint32(beV))) = bk
	bfa = SW + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(bfa)
	*(*uint16)(unsafe.Add(a, uint32(aor)+uint32(_consts[8]))) = uint16(SW)
	if S0 != 1060 {
		bfq = S0
		goto gQ
	}
	bfb = 1060
	S2 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bfc = *(*int32)(unsafe.Add(a, uint32(S2)+24))
	bfd = *(*int32)(unsafe.Add(a, uint32(S2)+20))
	if uint32(bfc) < uint32(int32(uint32(bfd)>>7)) {
		bfq = bfb
		goto gQ
	}
	csI = *(*int32)(unsafe.Add(a, uint32(aT)))
	csJ = *(*int32)(unsafe.Add(a, uint32(Fh)+28))
	bfe = 0
	lQ = aot
	lR = aou
	gL = bfb
	lS = bfe
	aoy = bfe
	S3 = int32(uint32(csI*506832829)>>17) & 32766
	bff = bfd
	lT = bfc
GQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aoy == 2 {
		bfr = lQ
		bfs = lR
		bft = gL
		bfu = lS
		goto gR
	}
	bfg = bff + 1
	*(*int32)(unsafe.Add(a, uint32(S2)+20)) = bfg
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(S3+csJ))))
	if base.B2i32(ee == 0)|base.B2i32(uint32(ec) < uint32(ee)) != 0 {
		tW = lQ
		tX = lR
		tY = gL
		tZ = lS
		t0 = lT
		goto B
	}
	aoz = *(*int32)(unsafe.Add(a, uint32(Fh)))
	csK = *(*int32)(unsafe.Add(a, uint32(aoz)+164))
	bfh = ee << 2
	csL = *(*int32)(unsafe.Add(a, uint32(aoz+bfh)+32))
	csM = *(*int32)(unsafe.Add(a, uint32(Fh)+24))
	bfi = int32(*(*uint16)(unsafe.Add(a, uint32(csM+S3<<1))))
	aoA = csK + csL + bfi*ee
	bfj = aoA + ee
	bfk = 0
	Fk = bfk
	aoB = -960
	aoC = bfk - bfh
	aoD = ee * 6
GR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bfl = Fk + aoA
	if uint32(bfj-4) < uint32(bfl) {
		goto gS
	}
	csN = *(*int32)(unsafe.Add(a, uint32(bfl)))
	csO = *(*int32)(unsafe.Add(a, uint32(Fk+aT)))
	if csN != csO {
		goto gS
	}
	Fk = Fk + 4
	aoB = aoB - 540
	aoC = aoC + 16
	aoD = aoD - 24
	goto GR
gM:
	goto GN
GS:
	lP = Fj
	aox = aow
GT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be6 = lP + aT
	if uint32(aoj) <= uint32(be6) {
		goto gT
	}
	csF = int32(*(*uint8)(unsafe.Add(a, uint32(lP+be4))))
	csG = int32(*(*uint8)(unsafe.Add(a, uint32(be6))))
	if csF != csG {
		goto gT
	}
	lP = lP + 1
	aox = aox + 135
	goto GT
gN:
	goto GS
GU:
	if uint32(lP) < 4 {
		tQ = c7
		lO = tT
		tR = tV
		tS = tU
		goto aG
	}
	be7 = (base.I32_clz(c7)^31)*-30 + aox
	if uint32(be7) <= uint32(S0) {
		tQ = c7
		lO = tT
		tR = tV
		tS = tU
		goto aG
	}
	goto GM
gT:
	goto GU
GO:
	be9 = S1
	goto GP
gR:
	bfv = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	csT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bfw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fl = bfr
	t1 = bfs
	S4 = bft
	Fm = bfu
	S5 = 0
GV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S5 != csT {
		goto GW
	}
	if uint32(S4) < uint32(bez+175) {
		goto GX
	}
	aoU = aof + 1
	if 2 < uint32(aoe) {
		bl = Fl
		lX = t1
		Fv = bk
		Tb = Fm
		bU = aoU
		Tc = Fg
		goto gU
	}
	bf5 = 1
	if uint32(tL+5) < uint32(tl) {
		aod = t1
		bey = Fl
		tL = bk
		bez = S4
		beA = Fm
		aoe = aoe + bf5
		SW = bfa
		beB = ec
		aof = aoU
		aog = beN
		SX = SX + bf5
		beC = aol
		beD = bfw
		goto Gl
	}
	bl = Fl
	lX = t1
	Fv = bk
	Tb = Fm
	bU = aoU
	Tc = Fg
gU:
	cs9 = base.B2i32(uint32(Tc+anq) < uint32(bl))
	if uint32(Tc+anq) < uint32(bl) {
		goto gV
	}
	bf6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if bl == bf6 {
		Fw = 0
		goto gW
	}
	bf7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bf7 == bl {
		gO = 1
		goto aH
	}
	bf8 = bl + 3
	bf9 = bf8 - bf6
	if uint32(bf9) <= 6 {
		goto GY
	}
	bga = bf8 - bf7
	if uint32(bga) <= 6 {
		goto GZ
	}
	cta = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cta == bl {
		gO = 2
		goto aH
	}
	ctb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl != ctb {
		goto gV
	}
	gO = 3
aH:
	if base.B2i32(gO == 0)|cs9 != 0 {
		Fw = gO
		goto gW
	}
	ctc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ctc
	c7q = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c7q
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	Fw = gO
gW:
	*(*int32)(unsafe.Add(a, uint32(gF))) = bU
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = lX | Tb<<25
	bgb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bgc = bgb + 16
	if uint32(bgc) <= uint32(Fw) {
		goto G0
	}
	aoW = Fw
	bgh = 0
G1:
	*(*int32)(unsafe.Add(a, uint32(gF)+8)) = bgh
	*(*uint16)(unsafe.Add(a, uint32(gF)+14)) = uint16(aoW)
	ub = lX + Tb
	ctd = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ctd + bU
	if uint32(bU) <= 5 {
		lY = bU
		goto b1
	}
	if uint32(bU) <= 129 {
		goto G2
	}
	if uint32(bU) <= 2113 {
		lY = base.I32_clz(bU-66) ^ 31 + 10
		goto b1
	}
	if uint32(bU) < 6210 {
		lY = 21
		goto b1
	}
	if uint32(bU) < 22594 {
		goto G3
	}
	bgm = 23
G4:
	lY = bgm
b1:
	if uint32(ub) <= 9 {
		lZ = ub - 2
		goto c9
	}
	if uint32(ub) <= 133 {
		goto G5
	}
	if 2117 < uint32(ub) {
		lZ = 23
		goto c9
	}
	lZ = base.I32_clz(ub-70) ^ 31 + 12
c9:
	if aoW&1023|base.B2i32(7 < uint32(lY&65535))|base.B2i32(15 < uint32(lZ&65535)) == 0 {
		goto G6
	}
	bgq = 65528
	aoX = 3
	bgr = int32(uint32(lY&bgq)>>(uint(aoX)%32))*aoX + int32(uint32(lZ&bgq)>>(uint(aoX)%32))
	bgs = bgr<<6 + int32(base.Ui32(int32(5377344))>>(uint(bgr<<1)%32))&192 - -64
G7:
	cte = bgs | (lZ&7 | lY<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(gF)+12)) = uint16(cte)
	Tf = lX + Fv
	if uint32(Tf) < uint32(ano) {
		goto G8
	}
	Fy = ano
G9:
	bgt = 2
	aoY = Fv + bgt
	if uint32(bl) < uint32(int32(uint32(lX)>>(uint(bgt)%32))) {
		goto Ha
	}
	Tg = aoY
Hb:
	if uint32(Fy) < uint32(Tg) {
		goto Hc
	}
	bgw = Fy
Hd:
	l5 = Tg
He:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bgw == l5 {
		goto Hf
	}
	ao0 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ao1 = 65535
	ctf = *(*int32)(unsafe.Add(a, uint32(d+l5&e)))
	ao2 = int32(uint32(ctf*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(ao0+l5&ao1)+uint32(_consts[7]))) = uint8(ao2)
	ctg = *(*int32)(unsafe.Add(a, uint32(f)+60))
	ao3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bgx = 2
	bgy = ctg + ao3<<(uint(bgx)%32)
	bgz = ao0 + ao2<<(uint(bgx)%32)
	cth = *(*int32)(unsafe.Add(a, uint32(bgz)))
	bgA = l5 - cth
	if uint32(ao1) <= uint32(bgA) {
		goto Hg
	}
	bgB = bgA
Hh:
	*(*uint16)(unsafe.Add(a, uint32(bgy))) = uint16(bgB)
	ao4 = 1
	bgC = ao0 + ao2<<(uint(ao4)%32)
	cti = int32(*(*uint16)(unsafe.Add(a, uint32(bgC)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bgy)+2)) = uint16(cti)
	ctj = ao3 + ao4
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(ctj)
	*(*int32)(unsafe.Add(a, uint32(bgz))) = l5
	*(*uint16)(unsafe.Add(a, uint32(bgC)+uint32(_consts[8]))) = uint16(ao3)
	l5 = l5 + ao4
	goto He
gQ:
	bfr = aot
	bfs = aou
	bft = bfq
	bfu = 0
	goto gR
B:
	bfp = 1
	lQ = tW
	lR = tX
	gL = tY
	lS = tZ
	aoy = aoy + bfp
	S3 = S3 + bfp
	bff = bfg
	lT = t0
	goto GQ
Hi:
	gM = Fk
	aoE = aoB
	aoF = aoC
	aoG = aoD
Hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bfm = gM + aoA
	if uint32(bfj) <= uint32(bfm) {
		goto gX
	}
	csP = int32(*(*uint8)(unsafe.Add(a, uint32(gM+aT))))
	csQ = int32(*(*uint8)(unsafe.Add(a, uint32(bfm))))
	if csP != csQ {
		goto gX
	}
	gM = gM + 1
	aoE = aoE - 135
	aoF = aoF + 4
	aoG = aoG - 6
	goto Hj
gS:
	goto Hi
Hk:
	if gM == 0 {
		tW = lQ
		tX = lR
		tY = gL
		tZ = lS
		t0 = lT
		goto B
	}
	csR = *(*int32)(unsafe.Add(a, uint32(Fh)+8))
	if uint32(csR+gM) <= uint32(ee) {
		tW = lQ
		tX = lR
		tY = gL
		tZ = lS
		t0 = lT
		goto B
	}
	c7o = *(*int64)(unsafe.Add(a, uint32(Fh)+16))
	csS = int32(*(*uint8)(unsafe.Add(a, uint32(aoz+ee))))
	aoH = int32(int64(Fg+bdb+bfi) + int64((base.I32_wrap_i64(int64(uint64(c7o)>>(uint(base.I64_extend_i32_u(aoG))%64)))&63-aoF)<<(uint(csS)%32)))
	if uint32(beD) < uint32(aoH) {
		tW = lQ
		tX = lR
		tY = gL
		tZ = lS
		t0 = lT
		goto B
	}
	bfn = (base.I32_clz(aoH)^31)*-30 - aoE
	if uint32(bfn) < uint32(gL) {
		tW = lQ
		tX = lR
		tY = gL
		tZ = lS
		t0 = lT
		goto B
	}
	bfo = lT + 1
	*(*int32)(unsafe.Add(a, uint32(S2)+24)) = bfo
	tW = aoH
	tX = gM
	tY = bfn
	tZ = ee - gM
	t0 = bfo
	goto B
gX:
	goto Hk
Hl:
	Fl = bfO
	t1 = bfP
	S4 = aoM
	Fm = bfQ
	S5 = S5 + 1
	goto GV
GW:
	t2 = 2
	bfx = S5 << (uint(t2) % 32)
	lU = *(*int32)(unsafe.Add(a, uint32(bc6+bfx)))
	bfy = lU + 24
	S6 = 1
	bfz = *(*int32)(unsafe.Add(a, uint32(lU)+20))
	bfA = bfy + S6<<(uint(bfz)%32)<<(uint(t2)%32)
	c7p = *(*int64)(unsafe.Add(a, uint32(aT)))
	bfB = 64
	csU = *(*int32)(unsafe.Add(a, uint32(lU)+12))
	bfC = *(*int32)(unsafe.Add(a, uint32(lU)+16))
	bfD = base.I32_wrap_i64(int64(uint64(c7p&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bfB-csU))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bfB-bfC)) % 64)))
	bfE = int32(*(*uint16)(unsafe.Add(a, uint32(bfA+bfD<<(uint(S6)%32)))))
	bfF = bfA + S6<<(uint(bfC)%32)<<(uint(S6)%32)
	csV = *(*int32)(unsafe.Add(a, uint32(bfy+int32(base.Ui32(int32(-1))>>(uint(32-bfz)%32))&bfD<<(uint(t2)%32))))
	csW = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	bfG = bfF + csW<<(uint(t2)%32)
	bfH = *(*int32)(unsafe.Add(a, uint32(bfx+bc5)))
	S7 = bfv + Fg - bfH
	aoI = *(*int32)(unsafe.Add(a, uint32(lU)+8))
	csX = *(*int32)(unsafe.Add(a, uint32(lU)))
	if csX != -558043680 {
		goto Hm
	}
	aoJ = bfG
Hn:
	t3 = Fl
	t4 = t1
	gN = S4
	ef = t1
	t5 = Fm
	t6 = 0
Ho:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t6 != 4 {
		goto Hp
	}
	bfM = 3
	if uint32(ef) <= uint32(bfM) {
		goto Hq
	}
	bfN = ef
Hr:
	bfO = t3
	bfP = t4
	aoM = gN
	S8 = bfN
	bfQ = t5
	bfR = bfF + csV<<(uint(t2)%32) + bfE<<(uint(t2)%32)
	bfS = base.B2i32(bfE == 65535)
Hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bfT = S8 + aoi
	lV = bfR
	t8 = bfS
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t8 != 0 {
		goto Hl
	}
	bfU = *(*int32)(unsafe.Add(a, uint32(lV)))
	t9 = lV + 4
	ua = bfU & -2147483648
	aoN = bfU & 2147483647
	aoO = S7 - aoN
	if base.B2i32(uint32(e) < uint32(bfT))|base.B2i32(uint32(bfw) < uint32(aoO)) != 0 {
		lV = t9
		t8 = ua
		goto aI
	}
	bfV = aoI - aoN
	if uint32(bfV) < uint32(ec) {
		goto Ht
	}
	aoP = ec
Hu:
	if uint32(aoP) <= uint32(S8) {
		lV = t9
		t8 = ua
		goto aI
	}
	cs1 = *(*int32)(unsafe.Add(a, uint32(d+bfT-3)))
	aoQ = aoN + aoJ
	cs2 = *(*int32)(unsafe.Add(a, uint32(aoQ+S8-3)))
	if cs1 != cs2 {
		lV = t9
		t8 = ua
		goto aI
	}
	bfW = aoP + aT
	Fo = 0
	aoR = 960
Hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bfX = Fo + aT
	if uint32(bfW-4) < uint32(bfX) {
		goto gY
	}
	cs3 = *(*int32)(unsafe.Add(a, uint32(bfX)))
	cs4 = *(*int32)(unsafe.Add(a, uint32(Fo+aoQ)))
	if cs3 != cs4 {
		goto gY
	}
	Fo = Fo + 4
	aoR = aoR + 540
	goto Hv
Hm:
	csY = *(*int32)(unsafe.Add(a, uint32(bfG)))
	aoJ = csY
	goto Hn
aJ:
	t3 = Fq
	t4 = Fr
	gN = Fs
	ef = Ft
	t5 = Fu
	t6 = t6 + 1
	goto Ho
gZ:
	S9 = aoK
	Fp = 0
Hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf0 = Fp + aoL
	if uint32(bfK) <= uint32(bf0) {
		goto g0
	}
	cs7 = int32(*(*uint8)(unsafe.Add(a, uint32(t7+bfL+Fp))))
	cs8 = int32(*(*uint8)(unsafe.Add(a, uint32(bf0))))
	if cs7 != cs8 {
		goto g0
	}
	S9 = S9 + 135
	Fp = Fp + 1
	goto Hw
Hp:
	Fn = *(*int32)(unsafe.Add(a, uint32(c+t6<<2)))
	if base.B2i32(uint32(Fn) <= uint32(S7-aoI))|base.B2i32(uint32(S7) < uint32(Fn)) != 0 {
		Fq = t3
		Fr = t4
		Fs = gN
		Ft = ef
		Fu = t5
		goto aJ
	}
	bfI = aoI + (Fn - S7)
	if uint32(bfI) < uint32(ec) {
		goto Hx
	}
	bfJ = ec
Hy:
	bfK = aT + bfJ
	bfL = aoJ + (bfv + beL) - bfH - Fn
	t7 = 0
	aoK = 936
Hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aoL = t7 + aT
	if uint32(bfK-4) < uint32(aoL) {
		goto gZ
	}
	csZ = *(*int32)(unsafe.Add(a, uint32(aoL)))
	cs0 = *(*int32)(unsafe.Add(a, uint32(t7+bfL)))
	if csZ != cs0 {
		goto gZ
	}
	t7 = t7 + 4
	aoK = aoK + 540
	goto Hz
Hx:
	bfJ = bfI
	goto Hy
Hq:
	bfN = bfM
	goto Hr
HA:
	bfO = aoO
	bfP = lW
	aoM = bfZ
	S8 = lW
	bfQ = 0
	bfR = t9
	bfS = ua
	goto Hs
Ht:
	aoP = bfV
	goto Hu
HB:
	lW = Fo
	aoS = aoR
HC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bfY = lW + aT
	if uint32(bfW) <= uint32(bfY) {
		goto g1
	}
	cs5 = int32(*(*uint8)(unsafe.Add(a, uint32(lW+aoQ))))
	cs6 = int32(*(*uint8)(unsafe.Add(a, uint32(bfY))))
	if cs5 != cs6 {
		goto g1
	}
	lW = lW + 1
	aoS = aoS + 135
	goto HC
gY:
	goto HB
HD:
	if uint32(lW) < 4 {
		lV = t9
		t8 = ua
		goto aI
	}
	bfZ = (base.I32_clz(aoO)^31)*-30 + aoS
	if uint32(bfZ) <= uint32(aoM) {
		lV = t9
		t8 = ua
		goto aI
	}
	goto HA
g1:
	goto HD
HE:
	Ta = t7 + Fp
	if uint32(Ta) < 2 {
		Fq = t3
		Fr = t4
		Fs = gN
		Ft = ef
		Fu = t5
		goto aJ
	}
	bf1 = S9 + 39
	if uint32(bf1) <= uint32(gN) {
		Fq = t3
		Fr = t4
		Fs = gN
		Ft = ef
		Fu = t5
		goto aJ
	}
	if t6 != 0 {
		goto HF
	}
	aoT = bf1
HG:
	if uint32(aoT) <= uint32(gN) {
		Fq = t3
		Fr = t4
		Fs = gN
		Ft = ef
		Fu = t5
		goto aJ
	}
	if uint32(ef) < uint32(Ta) {
		goto HH
	}
	bf2 = ef
HI:
	Fq = Fn
	Fr = Ta
	Fs = aoT
	Ft = bf2
	Fu = 0
	goto aJ
g0:
	goto HE
HF:
	aoT = S9 - int32(base.Ui32(int32(117264))>>(uint(t6&2)%32))&4
	goto HG
HH:
	bf2 = Ta
	goto HI
GX:
	bf3 = tL + SF
	if uint32(bf3) < uint32(bT) {
		goto HJ
	}
	bf4 = bT
HK:
	bl = bey
	lX = aod
	Fv = tL
	Tb = beA
	bU = aof
	Tc = bf4
	goto gU
HJ:
	bf4 = bf3
	goto HK
gV:
	gO = bl + 15
	goto aH
GY:
	gO = int32(base.Ui32(int32(158663784))>>(uint(bf9<<2)%32)) & 15
	goto aH
GZ:
	gO = int32(base.Ui32(int32(266017486))>>(uint(bga<<2)%32)) & 15
	goto aH
G0:
	Td = 1
	Fx = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bgd = 2
	Te = int32(int64(Fw-bgb)+int64(Td<<(uint(Fx+bgd)%32))) - 16
	aoV = base.I32_clz(Te) ^ 31 - Td
	bge = int32(uint32(Te)>>(uint(aoV)%32)) & Td
	bgf = -1
	bgg = aoV - Fx
	aoW = int32(int64(Te&int32(int64(bgf<<(uint(Fx)%32))^int64(bgf))+bgc)+int64((bge|bgg<<(uint(Td)%32)+65534)<<(uint(Fx)%32))) | bgg<<10
	bgh = int32(uint32(Te-(bge|bgd)<<(uint(aoV)%32)) >> (uint(Fx) % 32))
	goto G1
G2:
	bgi = 2
	bgj = bU - bgi
	bgk = 1
	bgl = base.I32_clz(bgj) ^ 31 - bgk
	lY = bgl<<(uint(bgk)%32) + int32(uint32(bgj)>>(uint(bgl)%32)) + bgi
	goto b1
G3:
	bgm = 22
	goto G4
G5:
	bgn = ub - 6
	bgo = 1
	bgp = base.I32_clz(bgn) ^ 31 - bgo
	lZ = bgp<<(uint(bgo)%32) + int32(uint32(bgn)>>(uint(bgp)%32)) + 4
	goto c9
G6:
	bgs = lZ << 3 & 64
	goto G7
G8:
	Fy = Tf
	goto G9
Ha:
	bgu = Tf - bl<<2
	if uint32(bgu) < uint32(aoY) {
		goto HL
	}
	aoZ = bgu
HM:
	if uint32(Fy) < uint32(aoZ) {
		goto HN
	}
	bgv = aoZ
HO:
	Tg = bgv
	goto Hb
HL:
	aoZ = aoY
	goto HM
HN:
	bgv = Fy
	goto HO
Hc:
	bgw = Tg
	goto Hd
Hf:
	bdc = Tf
	anr = lX<<1 + SG + Fv
	bdd = 0
	gF = gF + 16
	goto Ab
Hg:
	bgB = ao1
	goto Hh
FO:
	bgE = N + 17
	if uint32(bgE) < uint32(bda) {
		goto HP
	}
	bgF = bda
HQ:
	gP = Fz
	ao6 = ao5
HR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bgF) <= uint32(gP) {
		N = gP
		tm = ao6
		goto c4
	}
	ao7 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ao8 = 65535
	ctk = *(*int32)(unsafe.Add(a, uint32(d+gP&e)))
	ao9 = int32(uint32(ctk*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(ao7+gP&ao8)+uint32(_consts[7]))) = uint8(ao9)
	ctl = *(*int32)(unsafe.Add(a, uint32(f)+60))
	apa = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bgG = 2
	bgH = ctl + apa<<(uint(bgG)%32)
	bgI = ao7 + ao9<<(uint(bgG)%32)
	ctm = *(*int32)(unsafe.Add(a, uint32(bgI)))
	bgJ = gP - ctm
	if uint32(ao8) <= uint32(bgJ) {
		goto HS
	}
	bgK = bgJ
HT:
	*(*uint16)(unsafe.Add(a, uint32(bgH))) = uint16(bgK)
	bgL = 1
	bgM = ao7 + ao9<<(uint(bgL)%32)
	ctn = int32(*(*uint16)(unsafe.Add(a, uint32(bgM)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bgH)+2)) = uint16(ctn)
	cto = apa + bgL
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cto)
	*(*int32)(unsafe.Add(a, uint32(bgI))) = gP
	*(*uint16)(unsafe.Add(a, uint32(bgM)+uint32(_consts[8]))) = uint16(apa)
	bgN = 4
	gP = gP + bgN
	ao6 = ao6 + bgN
	goto HR
HP:
	bgF = bgE
	goto HQ
HS:
	bgK = ao8
	goto HT
FP:
	bgP = bgO
	goto FQ
FS:
	bgU = apd
	goto FT
z1:
	aph = apg
	goto z2
z3:
	Tj = 64
	goto z4
z6:
	bg9 = O + Ti
	if uint32(bg9) < uint32(bV) {
		goto HU
	}
	apl = bV
HV:
	if uint32(O) < uint32(bV) {
		goto HW
	}
	apm = bV
HX:
	apn = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bha = apn + 196608
	apo = O & e
	aU = d + apo
	l6 = ud - O
	app = aU + l6
	bhb = app - 4
	cty = *(*int32)(unsafe.Add(a, uint32(aU)))
	Tk = int32(uint32(cty*506832829) >> 17)
	ctz = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if ctz == 0 {
		goto HY
	}
	apq = 0
	if O == apq {
		goto HZ
	}
	bhd = 1
	bhe = int32(*(*uint8)(unsafe.Add(a, uint32(d+(O-bhd)&e))))
	if O == bhd {
		apr = apq
		Tl = bhe
		goto g2
	}
	ctA = int32(*(*uint8)(unsafe.Add(a, uint32(d+(O-2)&e))))
	apr = ctA
	Tl = bhe
g2:
	ctB = int32(*(*uint8)(unsafe.Add(a, uint32(apr+bg3))))
	ctC = int32(*(*uint8)(unsafe.Add(a, uint32(Tl+D))))
	ctD = int32(*(*uint8)(unsafe.Add(a, uint32(bg4+(ctB|ctC)))))
	bhf = Tl
	aps = ctD
H0:
	FA = *(*int32)(unsafe.Add(a, uint32(bg2+aps<<2)))
	bhg = *(*int32)(unsafe.Add(a, uint32(f)+60))
	ctE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	apt = 0
	l7 = apt
	l8 = 0
	l9 = apt
	eg = 1060
	gS = apt
H1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l9 != 10 {
		goto H2
	}
	bhm = 3
	if uint32(gS) <= uint32(bhm) {
		goto H3
	}
	bhn = gS
H4:
	apy = apn + Tk<<1
	ctK = int32(*(*uint16)(unsafe.Add(a, uint32(apy)+uint32(_consts[8]))))
	ctL = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bho = apn + Tk<<2
	ctM = *(*int32)(unsafe.Add(a, uint32(bho)))
	apz = O - ctM
	apA = l7
	apB = l8
	bhp = 0
	Tn = eg
	bhq = apz
	bhr = ctL
	apC = bhn
	bhs = ctK
H5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bht = apC + apo
	uj = bhp
	uk = bhq
	mb = bhr
	ul = bhs
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mb == 0 {
		goto g3
	}
	c8 = uj + uk
	if uint32(apm) < uint32(c8) {
		goto g3
	}
	um = mb - 1
	bhu = bhg + ul&65535<<2
	un = int32(*(*uint16)(unsafe.Add(a, uint32(bhu))))
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(bhu)+2)))
	if uint32(e) < uint32(bht) {
		uj = c8
		uk = un
		mb = um
		ul = uo
		goto aK
	}
	bhv = (O - c8) & e
	bhw = bhv + apC
	if uint32(e) < uint32(bhw) {
		uj = c8
		uk = un
		mb = um
		ul = uo
		goto aK
	}
	ctN = *(*int32)(unsafe.Add(a, uint32(d+bht-3)))
	ctO = *(*int32)(unsafe.Add(a, uint32(bhw+d-3)))
	if ctN != ctO {
		uj = c8
		uk = un
		mb = um
		ul = uo
		goto aK
	}
	bhx = bhv + d
	FC = 0
	apD = 960
H6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bhy = FC + aU
	if uint32(bhb) < uint32(bhy) {
		goto g4
	}
	ctP = *(*int32)(unsafe.Add(a, uint32(bhy)))
	ctQ = *(*int32)(unsafe.Add(a, uint32(FC+bhx)))
	if ctP != ctQ {
		goto g4
	}
	FC = FC + 4
	apD = apD + 540
	goto H6
HU:
	apl = bg9
	goto HV
HW:
	apm = O
	goto HX
HY:
	bhc = 0
	bhf = bhc
	aps = bhc
	goto H0
HZ:
	apr = apq
	Tl = 0
	goto g2
H2:
	apu = *(*int32)(unsafe.Add(a, uint32(c+l9<<2)))
	apv = O - apu
	if l9 != 0 {
		goto H7
	}
H8:
	if base.B2i32(uint32(apm) < uint32(apu))|base.B2i32(uint32(O) <= uint32(apv)) != 0 {
		uf = l7
		ug = l8
		uh = eg
		ui = gS
		goto C
	}
	bhh = d + apv&e
	FB = 0
	apw = 936
H9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bhi = FB + aU
	if uint32(bhb) < uint32(bhi) {
		goto g5
	}
	ctG = *(*int32)(unsafe.Add(a, uint32(bhi)))
	ctH = *(*int32)(unsafe.Add(a, uint32(FB+bhh)))
	if ctG != ctH {
		goto g5
	}
	FB = FB + 4
	apw = apw + 540
	goto H9
C:
	l7 = uf
	l8 = ug
	l9 = l9 + 1
	eg = uh
	gS = ui
	goto H1
H7:
	ctF = int32(*(*uint8)(unsafe.Add(a, uint32(bha+apv&65535))))
	if ctF != Tk&255 {
		uf = l7
		ug = l8
		uh = eg
		ui = gS
		goto C
	}
	goto H8
Ia:
	ma = FB
	Tm = apw
Ib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bhj = ma + aU
	if uint32(app) <= uint32(bhj) {
		goto g6
	}
	ctI = int32(*(*uint8)(unsafe.Add(a, uint32(ma+bhh))))
	ctJ = int32(*(*uint8)(unsafe.Add(a, uint32(bhj))))
	if ctI != ctJ {
		goto g6
	}
	ma = ma + 1
	Tm = Tm + 135
	goto Ib
g5:
	goto Ia
Ic:
	if uint32(ma) < 2 {
		uf = l7
		ug = l8
		uh = eg
		ui = gS
		goto C
	}
	bhk = Tm + 39
	if uint32(bhk) <= uint32(eg) {
		uf = l7
		ug = l8
		uh = eg
		ui = gS
		goto C
	}
	bhl = 14
	if l9 != 0 {
		goto Id
	}
	apx = bhk
Ie:
	if uint32(apx) <= uint32(eg) {
		uf = l7
		ug = l8
		uh = eg
		ui = gS
		goto C
	}
	uf = ma
	ug = apu
	uh = apx
	ui = ma
	goto C
g6:
	goto Ic
Id:
	apx = Tm - int32(base.Ui32(int32(117264))>>(uint(l9&bhl)%32))&bhl
	goto Ie
H3:
	bhn = bhm
	goto H4
If:
	apA = mc
	apB = c8
	bhp = c8
	Tn = bhA
	bhq = un
	bhr = um
	apC = mc
	bhs = uo
	goto H5
Ig:
	apF = 65535
	*(*uint8)(unsafe.Add(a, uint32(bha+O&apF))) = uint8(Tk)
	apG = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bhB = bhg + apG<<2
	if uint32(apF) <= uint32(apz) {
		goto Ih
	}
	bhC = apz
Ii:
	*(*uint16)(unsafe.Add(a, uint32(bhB))) = uint16(bhC)
	ctT = int32(*(*uint16)(unsafe.Add(a, uint32(apy)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bhB)+2)) = uint16(ctT)
	*(*int32)(unsafe.Add(a, uint32(bho))) = O
	ctU = apG + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(ctU)
	*(*uint16)(unsafe.Add(a, uint32(apy)+uint32(_consts[8]))) = uint16(apG)
	if Tn != 1060 {
		bhS = Tn
		goto g7
	}
	bhD = 1060
	To = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bhE = *(*int32)(unsafe.Add(a, uint32(To)+24))
	bhF = *(*int32)(unsafe.Add(a, uint32(To)+20))
	if uint32(bhE) < uint32(int32(uint32(bhF)>>7)) {
		bhS = bhD
		goto g7
	}
	ctV = *(*int32)(unsafe.Add(a, uint32(aU)))
	ctW = *(*int32)(unsafe.Add(a, uint32(FA)+28))
	bhG = 0
	md = apA
	me = apB
	mf = bhE
	gT = bhD
	mg = bhG
	Tp = int32(uint32(ctV*506832829)>>17) & 32766
	bhH = bhF
	apH = bhG
Ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if apH == 2 {
		bhT = md
		bhU = me
		bhV = gT
		bhW = mg
		goto g8
	}
	bhI = bhH + 1
	*(*int32)(unsafe.Add(a, uint32(To)+20)) = bhI
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(Tp+ctW))))
	if base.B2i32(eh == 0)|base.B2i32(uint32(l6) < uint32(eh)) != 0 {
		up = md
		uq = me
		ur = mf
		us = gT
		ut = mg
		goto D
	}
	apI = *(*int32)(unsafe.Add(a, uint32(FA)))
	ctX = *(*int32)(unsafe.Add(a, uint32(apI)+164))
	bhJ = eh << 2
	ctY = *(*int32)(unsafe.Add(a, uint32(apI+bhJ)+32))
	ctZ = *(*int32)(unsafe.Add(a, uint32(FA)+24))
	bhK = int32(*(*uint16)(unsafe.Add(a, uint32(ctZ+Tp<<1))))
	apJ = ctX + ctY + bhK*eh
	bhL = apJ + eh
	bhM = 0
	FD = bhM
	apK = bhM - bhJ
	apL = eh * 6
	apM = -960
Ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bhN = FD + apJ
	if uint32(bhL-4) < uint32(bhN) {
		goto g9
	}
	ct0 = *(*int32)(unsafe.Add(a, uint32(bhN)))
	ct1 = *(*int32)(unsafe.Add(a, uint32(FD+aU)))
	if ct0 != ct1 {
		goto g9
	}
	FD = FD + 4
	apK = apK + 16
	apL = apL - 24
	apM = apM - 540
	goto Ik
g3:
	goto Ig
Il:
	mc = FC
	apE = apD
Im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bhz = mc + aU
	if uint32(app) <= uint32(bhz) {
		goto ha
	}
	ctR = int32(*(*uint8)(unsafe.Add(a, uint32(mc+bhx))))
	ctS = int32(*(*uint8)(unsafe.Add(a, uint32(bhz))))
	if ctR != ctS {
		goto ha
	}
	mc = mc + 1
	apE = apE + 135
	goto Im
g4:
	goto Il
In:
	if uint32(mc) < 4 {
		uj = c8
		uk = un
		mb = um
		ul = uo
		goto aK
	}
	bhA = (base.I32_clz(c8)^31)*-30 + apE
	if uint32(bhA) <= uint32(Tn) {
		uj = c8
		uk = un
		mb = um
		ul = uo
		goto aK
	}
	goto If
ha:
	goto In
Ih:
	bhC = apF
	goto Ii
g8:
	ct6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ct7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bhX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Tq = bhT
	apR = bhU
	Tr = bhV
	apS = bhW
	Ts = 0
Io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct7 != Ts {
		goto Ip
	}
	if 1061 <= uint32(Tr) {
		goto Iq
	}
	bkD = 1
	aqX = ue + bkD
	F4 = O + bkD
	if uint32(F4) <= uint32(apk) {
		O = F4
		ue = aqX
		goto c3
	}
	if uint32(apk+Tj<<2) < uint32(F4) {
		goto Ir
	}
	bkO = O + 9
	if uint32(bkO) < uint32(apg) {
		goto Is
	}
	bkP = apg
It:
	g2 = F4
	aq3 = aqX
Iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bkP) <= uint32(g2) {
		O = g2
		ue = aq3
		goto c3
	}
	aq4 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aq5 = 65535
	cvr = *(*int32)(unsafe.Add(a, uint32(d+g2&e)))
	aq6 = int32(uint32(cvr*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aq4+g2&aq5)+uint32(_consts[7]))) = uint8(aq6)
	cvs = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aq7 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bkQ = 2
	bkR = cvs + aq7<<(uint(bkQ)%32)
	bkS = aq4 + aq6<<(uint(bkQ)%32)
	cvt = *(*int32)(unsafe.Add(a, uint32(bkS)))
	bkT = g2 - cvt
	if uint32(aq5) <= uint32(bkT) {
		goto Iv
	}
	bkU = bkT
Iw:
	*(*uint16)(unsafe.Add(a, uint32(bkR))) = uint16(bkU)
	bkV = 1
	bkW = aq4 + aq6<<(uint(bkV)%32)
	cvu = int32(*(*uint16)(unsafe.Add(a, uint32(bkW)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bkR)+2)) = uint16(cvu)
	cvv = aq7 + bkV
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cvv)
	*(*int32)(unsafe.Add(a, uint32(bkS))) = g2
	*(*uint16)(unsafe.Add(a, uint32(bkW)+uint32(_consts[8]))) = uint16(aq7)
	bkX = 2
	g2 = g2 + bkX
	aq3 = aq3 + bkX
	goto Iu
g7:
	bhT = apA
	bhU = apB
	bhV = bhS
	bhW = 0
	goto g8
D:
	bhR = 1
	md = up
	me = uq
	mf = ur
	gT = us
	mg = ut
	Tp = Tp + bhR
	bhH = bhI
	apH = apH + bhR
	goto Ij
Ix:
	gU = FD
	apN = apK
	apO = apL
	apP = apM
Iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bhO = gU + apJ
	if uint32(bhL) <= uint32(bhO) {
		goto hb
	}
	ct2 = int32(*(*uint8)(unsafe.Add(a, uint32(gU+aU))))
	ct3 = int32(*(*uint8)(unsafe.Add(a, uint32(bhO))))
	if ct2 != ct3 {
		goto hb
	}
	gU = gU + 1
	apN = apN + 4
	apO = apO - 6
	apP = apP - 135
	goto Iy
g9:
	goto Ix
Iz:
	if gU == 0 {
		up = md
		uq = me
		ur = mf
		us = gT
		ut = mg
		goto D
	}
	ct4 = *(*int32)(unsafe.Add(a, uint32(FA)+8))
	if uint32(ct4+gU) <= uint32(eh) {
		up = md
		uq = me
		ur = mf
		us = gT
		ut = mg
		goto D
	}
	c7r = *(*int64)(unsafe.Add(a, uint32(FA)+16))
	ct5 = int32(*(*uint8)(unsafe.Add(a, uint32(apI+eh))))
	apQ = int32(int64(apl+bg6+bhK) + int64((base.I32_wrap_i64(int64(uint64(c7r)>>(uint(base.I64_extend_i32_u(apO))%64)))&63-apN)<<(uint(ct5)%32)))
	if uint32(ctE) < uint32(apQ) {
		up = md
		uq = me
		ur = mf
		us = gT
		ut = mg
		goto D
	}
	bhP = (base.I32_clz(apQ)^31)*-30 - apP
	if uint32(bhP) < uint32(gT) {
		up = md
		uq = me
		ur = mf
		us = gT
		ut = mg
		goto D
	}
	bhQ = mf + 1
	*(*int32)(unsafe.Add(a, uint32(To)+24)) = bhQ
	up = gU
	uq = apQ
	ur = bhQ
	us = bhP
	ut = eh - gU
	goto D
hb:
	goto Iz
IA:
	Tq = bif
	apR = big
	Tr = apX
	apS = bih
	Ts = Ts + 1
	goto Io
Ip:
	uu = 2
	bhY = Ts << (uint(uu) % 32)
	mh = *(*int32)(unsafe.Add(a, uint32(bg1+bhY)))
	bhZ = mh + 24
	Tt = 1
	bh0 = *(*int32)(unsafe.Add(a, uint32(mh)+20))
	bh1 = bhZ + Tt<<(uint(bh0)%32)<<(uint(uu)%32)
	c7s = *(*int64)(unsafe.Add(a, uint32(aU)))
	bh2 = 64
	ct8 = *(*int32)(unsafe.Add(a, uint32(mh)+12))
	bh3 = *(*int32)(unsafe.Add(a, uint32(mh)+16))
	bh4 = base.I32_wrap_i64(int64(uint64(c7s&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bh2-ct8))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bh2-bh3)) % 64)))
	bh5 = int32(*(*uint16)(unsafe.Add(a, uint32(bh1+bh4<<(uint(Tt)%32)))))
	bh6 = bh1 + Tt<<(uint(bh3)%32)<<(uint(Tt)%32)
	ct9 = *(*int32)(unsafe.Add(a, uint32(bhZ+int32(base.Ui32(int32(-1))>>(uint(32-bh0)%32))&bh4<<(uint(uu)%32))))
	cua = *(*int32)(unsafe.Add(a, uint32(bhY+bg0)))
	Tu = ct6 + apl - cua
	apT = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	cub = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	bh7 = bh6 + cub<<(uint(uu)%32)
	cuc = *(*int32)(unsafe.Add(a, uint32(mh)))
	if cuc != -558043680 {
		goto IB
	}
	apU = bh7
IC:
	uv = Tq
	ei = Tq
	uw = apR
	gV = Tr
	ux = apS
	uy = 0
ID:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uy != 4 {
		goto IE
	}
	bid = 3
	if uint32(ei) <= uint32(bid) {
		goto IF
	}
	bie = ei
IG:
	bif = uv
	big = uw
	Tw = bie
	apX = gV
	bih = ux
	bii = bh6 + ct9<<(uint(uu)%32) + bh5<<(uint(uu)%32)
	bij = base.B2i32(bh5 == 65535)
IH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bik = Tw + apo
	mi = bii
	uA = bij
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uA != 0 {
		goto IA
	}
	bil = *(*int32)(unsafe.Add(a, uint32(mi)))
	uB = mi + 4
	uC = bil & -2147483648
	apY = bil & 2147483647
	apZ = Tu - apY
	if base.B2i32(uint32(e) < uint32(bik))|base.B2i32(uint32(bhX) < uint32(apZ)) != 0 {
		mi = uB
		uA = uC
		goto aL
	}
	bim = apT - apY
	if uint32(bim) < uint32(l6) {
		goto II
	}
	ap0 = l6
IJ:
	if uint32(ap0) <= uint32(Tw) {
		mi = uB
		uA = uC
		goto aL
	}
	cug = *(*int32)(unsafe.Add(a, uint32(d+bik-3)))
	ap1 = apY + apU
	cuh = *(*int32)(unsafe.Add(a, uint32(ap1+Tw-3)))
	if cug != cuh {
		mi = uB
		uA = uC
		goto aL
	}
	bin = aU + ap0
	FE = 0
	ap2 = 960
IK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bio = FE + aU
	if uint32(bin-4) < uint32(bio) {
		goto hc
	}
	cui = *(*int32)(unsafe.Add(a, uint32(bio)))
	cuj = *(*int32)(unsafe.Add(a, uint32(FE+ap1)))
	if cui != cuj {
		goto hc
	}
	FE = FE + 4
	ap2 = ap2 + 540
	goto IK
IB:
	cud = *(*int32)(unsafe.Add(a, uint32(bh7)))
	apU = cud
	goto IC
aM:
	uv = FG
	ei = FH
	uw = FI
	gV = FJ
	ux = FK
	uy = uy + 1
	goto ID
hd:
	Tx = apV
	FF = 0
IL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bir = apW + FF
	if uint32(bib) <= uint32(bir) {
		goto he
	}
	cum = int32(*(*uint8)(unsafe.Add(a, uint32(uz+bic+FF))))
	cun = int32(*(*uint8)(unsafe.Add(a, uint32(bir))))
	if cum != cun {
		goto he
	}
	Tx = Tx + 135
	FF = FF + 1
	goto IL
IE:
	Tv = *(*int32)(unsafe.Add(a, uint32(c+uy<<2)))
	if base.B2i32(uint32(Tv) <= uint32(Tu-apT))|base.B2i32(uint32(Tu) < uint32(Tv)) != 0 {
		FG = uv
		FH = ei
		FI = uw
		FJ = gV
		FK = ux
		goto aM
	}
	bh8 = Tu - Tv
	bh9 = apT - bh8
	if uint32(bh9) < uint32(l6) {
		goto IM
	}
	bia = l6
IN:
	bib = aU + bia
	bic = bh8 + apU
	uz = 0
	apV = 936
IO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	apW = uz + aU
	if uint32(bib-4) < uint32(apW) {
		goto hd
	}
	cue = *(*int32)(unsafe.Add(a, uint32(apW)))
	cuf = *(*int32)(unsafe.Add(a, uint32(uz+bic)))
	if cue != cuf {
		goto hd
	}
	uz = uz + 4
	apV = apV + 540
	goto IO
IM:
	bia = bh9
	goto IN
IF:
	bie = bid
	goto IG
IP:
	bif = mj
	big = apZ
	Tw = mj
	apX = biq
	bih = 0
	bii = uB
	bij = uC
	goto IH
II:
	ap0 = bim
	goto IJ
IQ:
	mj = FE
	ap3 = ap2
IR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bip = mj + aU
	if uint32(bin) <= uint32(bip) {
		goto hf
	}
	cuk = int32(*(*uint8)(unsafe.Add(a, uint32(mj+ap1))))
	cul = int32(*(*uint8)(unsafe.Add(a, uint32(bip))))
	if cuk != cul {
		goto hf
	}
	mj = mj + 1
	ap3 = ap3 + 135
	goto IR
hc:
	goto IQ
IS:
	if uint32(mj) < 4 {
		mi = uB
		uA = uC
		goto aL
	}
	biq = (base.I32_clz(apZ)^31)*-30 + ap3
	if uint32(biq) <= uint32(apX) {
		mi = uB
		uA = uC
		goto aL
	}
	goto IP
hf:
	goto IS
IT:
	Ty = uz + FF
	if uint32(Ty) < 2 {
		FG = uv
		FH = ei
		FI = uw
		FJ = gV
		FK = ux
		goto aM
	}
	bis = Tx + 39
	if uint32(bis) <= uint32(gV) {
		FG = uv
		FH = ei
		FI = uw
		FJ = gV
		FK = ux
		goto aM
	}
	if uy != 0 {
		goto IU
	}
	ap4 = bis
IV:
	if uint32(ap4) <= uint32(gV) {
		FG = uv
		FH = ei
		FI = uw
		FJ = gV
		FK = ux
		goto aM
	}
	if uint32(ei) < uint32(Ty) {
		goto IW
	}
	bit = ei
IX:
	FG = Ty
	FH = bit
	FI = Tv
	FJ = ap4
	FK = 0
	goto aM
he:
	goto IT
IU:
	ap4 = Tx - int32(base.Ui32(int32(117264))>>(uint(uy&2)%32))&4
	goto IV
IW:
	bit = Ty
	goto IX
Iq:
	cuo = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	ap5 = Tq
	biu = apR
	uD = O
	biv = Tr
	ap6 = ue
	biw = apS
	bix = l6
	Tz = cuo
	biy = aps
	ap7 = bhf
	ap8 = 0
	TA = O + (Ti + api)
	biz = bhX
IY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = uD + 1
	biA = bm + Ti
	if uint32(biA) < uint32(bV) {
		goto IZ
	}
	FL = bV
I0:
	biB = 1
	biC = ap5 - biB
	ej = bix - biB
	if uint32(biC) < uint32(ej) {
		goto I1
	}
	biD = ej
I2:
	cup = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cup < 5 {
		goto I3
	}
	biE = 0
I4:
	ap9 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	biF = ap9 + 196608
	aqa = bm & e
	aV = d + aqa
	aqb = aV + ej
	biG = aqb - 4
	if uint32(bm) < uint32(bV) {
		goto I5
	}
	aqc = bV
I6:
	if uint32(TA) < uint32(bV) {
		goto I7
	}
	biH = bV
I8:
	cuq = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cuq != 0 {
		goto I9
	}
	aqd = biy
	biJ = ap7
Ja:
	FM = *(*int32)(unsafe.Add(a, uint32(bg2+aqd<<2)))
	biK = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aqe = 0
	cuu = *(*int32)(unsafe.Add(a, uint32(aV)))
	TB = int32(uint32(cuu*506832829) >> 17)
	ek = 1060
	mk = aqe
	ml = aqe
	mm = aqe
	gW = biE
Jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mm != 10 {
		goto Jc
	}
	biQ = 3
	if uint32(gW) <= uint32(biQ) {
		goto Jd
	}
	biR = gW
Je:
	aqj = ap9 + TB<<1
	cuA = int32(*(*uint16)(unsafe.Add(a, uint32(aqj)+uint32(_consts[8]))))
	cuB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	biS = ap9 + TB<<2
	cuC = *(*int32)(unsafe.Add(a, uint32(biS)))
	aqk = bm - cuC
	TD = ek
	aql = mk
	aqm = ml
	biT = 0
	biU = aqk
	biV = cuB
	aqn = biR
	biW = cuA
Jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	biX = aqn + aqa
	uI = biT
	uJ = biU
	mo = biV
	uK = biW
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mo == 0 {
		goto hg
	}
	c9 = uI + uJ
	if uint32(aqc) < uint32(c9) {
		goto hg
	}
	uL = mo - 1
	biY = biK + uK&65535<<2
	uM = int32(*(*uint16)(unsafe.Add(a, uint32(biY))))
	uN = int32(*(*uint16)(unsafe.Add(a, uint32(biY)+2)))
	if uint32(e) < uint32(biX) {
		uI = c9
		uJ = uM
		mo = uL
		uK = uN
		goto aN
	}
	biZ = (bm - c9) & e
	bi0 = biZ + aqn
	if uint32(e) < uint32(bi0) {
		uI = c9
		uJ = uM
		mo = uL
		uK = uN
		goto aN
	}
	cuD = *(*int32)(unsafe.Add(a, uint32(d+biX-3)))
	cuE = *(*int32)(unsafe.Add(a, uint32(bi0+d-3)))
	if cuD != cuE {
		uI = c9
		uJ = uM
		mo = uL
		uK = uN
		goto aN
	}
	bi1 = biZ + d
	FO = 0
	aqo = 960
Jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi2 = FO + aV
	if uint32(biG) < uint32(bi2) {
		goto hh
	}
	cuF = *(*int32)(unsafe.Add(a, uint32(bi2)))
	cuG = *(*int32)(unsafe.Add(a, uint32(FO+bi1)))
	if cuF != cuG {
		goto hh
	}
	FO = FO + 4
	aqo = aqo + 540
	goto Jg
IZ:
	FL = biA
	goto I0
I1:
	biD = biC
	goto I2
I3:
	biE = biD
	goto I4
I5:
	aqc = bm
	goto I6
I7:
	biH = TA
	goto I8
I9:
	cur = int32(*(*uint8)(unsafe.Add(a, uint32(ap7+bg3))))
	biI = int32(*(*uint8)(unsafe.Add(a, uint32(d+uD&e))))
	cus = int32(*(*uint8)(unsafe.Add(a, uint32(D+biI))))
	cut = int32(*(*uint8)(unsafe.Add(a, uint32(bg4+(cur|cus)))))
	aqd = cut
	biJ = biI
	goto Ja
Jc:
	aqf = *(*int32)(unsafe.Add(a, uint32(c+mm<<2)))
	aqg = bm - aqf
	if mm != 0 {
		goto Jh
	}
Ji:
	if base.B2i32(uint32(aqc) < uint32(aqf))|base.B2i32(uint32(bm) <= uint32(aqg)) != 0 {
		uE = ek
		uF = mk
		uG = ml
		uH = gW
		goto E
	}
	biL = d + aqg&e
	FN = 0
	aqh = 936
Jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	biM = FN + aV
	if uint32(biG) < uint32(biM) {
		goto hi
	}
	cuw = *(*int32)(unsafe.Add(a, uint32(biM)))
	cux = *(*int32)(unsafe.Add(a, uint32(FN+biL)))
	if cuw != cux {
		goto hi
	}
	FN = FN + 4
	aqh = aqh + 540
	goto Jj
E:
	ek = uE
	mk = uF
	ml = uG
	mm = mm + 1
	gW = uH
	goto Jb
Jh:
	cuv = int32(*(*uint8)(unsafe.Add(a, uint32(biF+aqg&65535))))
	if cuv != TB&255 {
		uE = ek
		uF = mk
		uG = ml
		uH = gW
		goto E
	}
	goto Ji
Jk:
	mn = FN
	TC = aqh
Jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	biN = mn + aV
	if uint32(aqb) <= uint32(biN) {
		goto hj
	}
	cuy = int32(*(*uint8)(unsafe.Add(a, uint32(mn+biL))))
	cuz = int32(*(*uint8)(unsafe.Add(a, uint32(biN))))
	if cuy != cuz {
		goto hj
	}
	mn = mn + 1
	TC = TC + 135
	goto Jl
hi:
	goto Jk
Jm:
	if uint32(mn) < 2 {
		uE = ek
		uF = mk
		uG = ml
		uH = gW
		goto E
	}
	biO = TC + 39
	if uint32(biO) <= uint32(ek) {
		uE = ek
		uF = mk
		uG = ml
		uH = gW
		goto E
	}
	biP = 14
	if mm != 0 {
		goto Jn
	}
	aqi = biO
Jo:
	if uint32(aqi) <= uint32(ek) {
		uE = ek
		uF = mk
		uG = ml
		uH = gW
		goto E
	}
	uE = aqi
	uF = mn
	uG = aqf
	uH = mn
	goto E
hj:
	goto Jm
Jn:
	aqi = TC - int32(base.Ui32(int32(117264))>>(uint(mm&biP)%32))&biP
	goto Jo
Jd:
	biR = biQ
	goto Je
Jp:
	TD = bi4
	aql = mp
	aqm = c9
	biT = c9
	biU = uM
	biV = uL
	aqn = mp
	biW = uN
	goto Jf
Jq:
	TE = 65535
	*(*uint8)(unsafe.Add(a, uint32(biF+bm&TE))) = uint8(TB)
	bi5 = biK + Tz&TE<<2
	if uint32(TE) <= uint32(aqk) {
		goto Jr
	}
	bi6 = aqk
Js:
	*(*uint16)(unsafe.Add(a, uint32(bi5))) = uint16(bi6)
	cuJ = int32(*(*uint16)(unsafe.Add(a, uint32(aqj)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bi5)+2)) = uint16(cuJ)
	*(*int32)(unsafe.Add(a, uint32(biS))) = bm
	bi7 = Tz + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(bi7)
	*(*uint16)(unsafe.Add(a, uint32(aqj)+uint32(_consts[8]))) = uint16(Tz)
	if TD != 1060 {
		bjn = TD
		goto hk
	}
	bi8 = 1060
	TF = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bi9 = *(*int32)(unsafe.Add(a, uint32(TF)+24))
	bja = *(*int32)(unsafe.Add(a, uint32(TF)+20))
	if uint32(bi9) < uint32(int32(uint32(bja)>>7)) {
		bjn = bi8
		goto hk
	}
	cuK = *(*int32)(unsafe.Add(a, uint32(aV)))
	cuL = *(*int32)(unsafe.Add(a, uint32(FM)+28))
	bjb = 0
	gX = bi8
	mq = aql
	mr = aqm
	ms = bjb
	TG = int32(uint32(cuK*506832829)>>17) & 32766
	bjc = bja
	aqq = bjb
	mt = bi9
Jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aqq == 2 {
		bjo = gX
		bjp = mq
		bjq = mr
		bjr = ms
		goto hl
	}
	bjd = bjc + 1
	*(*int32)(unsafe.Add(a, uint32(TF)+20)) = bjd
	el = int32(*(*uint8)(unsafe.Add(a, uint32(TG+cuL))))
	if base.B2i32(el == 0)|base.B2i32(uint32(ej) < uint32(el)) != 0 {
		uO = gX
		uP = mq
		uQ = mr
		uR = ms
		uS = mt
		goto F
	}
	aqr = *(*int32)(unsafe.Add(a, uint32(FM)))
	cuM = *(*int32)(unsafe.Add(a, uint32(aqr)+164))
	bje = el << 2
	cuN = *(*int32)(unsafe.Add(a, uint32(aqr+bje)+32))
	cuO = *(*int32)(unsafe.Add(a, uint32(FM)+24))
	bjf = int32(*(*uint16)(unsafe.Add(a, uint32(cuO+TG<<1))))
	aqs = cuM + cuN + bjf*el
	bjg = aqs + el
	bjh = 0
	FP = bjh
	aqt = bjh - bje
	aqu = el * 6
	aqv = -960
Ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bji = FP + aqs
	if uint32(bjg-4) < uint32(bji) {
		goto hm
	}
	cuP = *(*int32)(unsafe.Add(a, uint32(bji)))
	cuQ = *(*int32)(unsafe.Add(a, uint32(FP+aV)))
	if cuP != cuQ {
		goto hm
	}
	FP = FP + 4
	aqt = aqt + 16
	aqu = aqu - 24
	aqv = aqv - 540
	goto Ju
hg:
	goto Jq
Jv:
	mp = FO
	aqp = aqo
Jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi3 = mp + aV
	if uint32(aqb) <= uint32(bi3) {
		goto hn
	}
	cuH = int32(*(*uint8)(unsafe.Add(a, uint32(mp+bi1))))
	cuI = int32(*(*uint8)(unsafe.Add(a, uint32(bi3))))
	if cuH != cuI {
		goto hn
	}
	mp = mp + 1
	aqp = aqp + 135
	goto Jw
hh:
	goto Jv
Jx:
	if uint32(mp) < 4 {
		uI = c9
		uJ = uM
		mo = uL
		uK = uN
		goto aN
	}
	bi4 = (base.I32_clz(c9)^31)*-30 + aqp
	if uint32(bi4) <= uint32(TD) {
		uI = c9
		uJ = uM
		mo = uL
		uK = uN
		goto aN
	}
	goto Jp
hn:
	goto Jx
Jr:
	bi6 = TE
	goto Js
hl:
	bjs = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cuV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bjt = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	TH = bjo
	uT = bjp
	FQ = bjq
	FR = bjr
	TI = 0
Jy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if TI != cuV {
		goto Jz
	}
	if uint32(TH) < uint32(biv+175) {
		goto JA
	}
	aqM = ap6 + 1
	if 2 < uint32(ap8) {
		mx = uT
		am = FQ
		F0 = bm
		TO = FR
		bW = aqM
		TP = FL
		goto ho
	}
	bj2 = 1
	if uint32(uD+5) < uint32(ud) {
		ap5 = uT
		biu = FQ
		uD = bm
		biv = TH
		ap6 = aqM
		biw = FR
		bix = ej
		Tz = bi7
		biy = aqd
		ap7 = biJ
		ap8 = ap8 + bj2
		TA = TA + bj2
		biz = bjt
		goto IY
	}
	mx = uT
	am = FQ
	F0 = bm
	TO = FR
	bW = aqM
	TP = FL
ho:
	cvb = base.B2i32(uint32(TP+apj) < uint32(am))
	if uint32(TP+apj) < uint32(am) {
		goto hp
	}
	bj3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == bj3 {
		F1 = 0
		goto hq
	}
	bj4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bj4 == am {
		g0 = 1
		goto aO
	}
	bj5 = am + 3
	bj6 = bj5 - bj3
	if uint32(bj6) <= 6 {
		goto JB
	}
	bj7 = bj5 - bj4
	if uint32(bj7) <= 6 {
		goto JC
	}
	cvc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cvc == am {
		g0 = 2
		goto aO
	}
	cvd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != cvd {
		goto hp
	}
	g0 = 3
aO:
	if base.B2i32(g0 == 0)|cvb != 0 {
		F1 = g0
		goto hq
	}
	cve = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cve
	c7v = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c7v
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	bj8 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am + bj8
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am - bj8
	bj9 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am + bj9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = am - bj9
	bka = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am + bka
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = am - bka
	F1 = g0
hq:
	*(*int32)(unsafe.Add(a, uint32(gR))) = bW
	*(*int32)(unsafe.Add(a, uint32(gR)+4)) = mx | TO<<25
	bkb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bkc = bkb + 16
	if uint32(bkc) <= uint32(F1) {
		goto JD
	}
	aqO = F1
	bkh = 0
JE:
	*(*int32)(unsafe.Add(a, uint32(gR)+8)) = bkh
	*(*uint16)(unsafe.Add(a, uint32(gR)+14)) = uint16(aqO)
	u3 = mx + TO
	cvf = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cvf + bW
	if uint32(bW) <= 5 {
		my = bW
		goto b2
	}
	if uint32(bW) <= 129 {
		goto JF
	}
	if uint32(bW) <= 2113 {
		my = base.I32_clz(bW-66) ^ 31 + 10
		goto b2
	}
	if uint32(bW) < 6210 {
		my = 21
		goto b2
	}
	if uint32(bW) < 22594 {
		goto JG
	}
	bkm = 23
JH:
	my = bkm
b2:
	if uint32(u3) <= 9 {
		mz = u3 - 2
		goto da
	}
	if uint32(u3) <= 133 {
		goto JI
	}
	if 2117 < uint32(u3) {
		mz = 23
		goto da
	}
	mz = base.I32_clz(u3-70) ^ 31 + 12
da:
	if aqO&1023|base.B2i32(7 < uint32(my&65535))|base.B2i32(15 < uint32(mz&65535)) == 0 {
		goto JJ
	}
	bkq = 65528
	aqP = 3
	bkr = int32(uint32(my&bkq)>>(uint(aqP)%32))*aqP + int32(uint32(mz&bkq)>>(uint(aqP)%32))
	bks = bkr<<6 + int32(base.Ui32(int32(5377344))>>(uint(bkr<<1)%32))&192 - -64
JK:
	cvg = bks | (mz&7 | my<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(gR)+12)) = uint16(cvg)
	TS = mx + F0
	if uint32(TS) < uint32(aph) {
		goto JL
	}
	F3 = aph
JM:
	bkt = 2
	aqQ = F0 + bkt
	if uint32(am) < uint32(int32(uint32(mx)>>(uint(bkt)%32))) {
		goto JN
	}
	TT = aqQ
JO:
	if uint32(F3) < uint32(TT) {
		goto JP
	}
	bkw = F3
JQ:
	mA = TT
JR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bkw == mA {
		goto JS
	}
	aqS = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aqT = 65535
	cvh = *(*int32)(unsafe.Add(a, uint32(d+mA&e)))
	aqU = int32(uint32(cvh*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aqS+mA&aqT)+uint32(_consts[7]))) = uint8(aqU)
	cvi = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aqV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bkx = 2
	bky = cvi + aqV<<(uint(bkx)%32)
	bkz = aqS + aqU<<(uint(bkx)%32)
	cvj = *(*int32)(unsafe.Add(a, uint32(bkz)))
	bkA = mA - cvj
	if uint32(aqT) <= uint32(bkA) {
		goto JT
	}
	bkB = bkA
JU:
	*(*uint16)(unsafe.Add(a, uint32(bky))) = uint16(bkB)
	aqW = 1
	bkC = aqS + aqU<<(uint(aqW)%32)
	cvk = int32(*(*uint16)(unsafe.Add(a, uint32(bkC)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bky)+2)) = uint16(cvk)
	cvl = aqV + aqW
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cvl)
	*(*int32)(unsafe.Add(a, uint32(bkz))) = mA
	*(*uint16)(unsafe.Add(a, uint32(bkC)+uint32(_consts[8]))) = uint16(aqV)
	mA = mA + aqW
	goto JR
hk:
	bjo = bjn
	bjp = aql
	bjq = aqm
	bjr = 0
	goto hl
F:
	bjm = 1
	gX = uO
	mq = uP
	mr = uQ
	ms = uR
	TG = TG + bjm
	bjc = bjd
	aqq = aqq + bjm
	mt = uS
	goto Jt
JV:
	gY = FP
	aqw = aqt
	aqx = aqu
	aqy = aqv
JW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bjj = gY + aqs
	if uint32(bjg) <= uint32(bjj) {
		goto hr
	}
	cuR = int32(*(*uint8)(unsafe.Add(a, uint32(gY+aV))))
	cuS = int32(*(*uint8)(unsafe.Add(a, uint32(bjj))))
	if cuR != cuS {
		goto hr
	}
	gY = gY + 1
	aqw = aqw + 4
	aqx = aqx - 6
	aqy = aqy - 135
	goto JW
hm:
	goto JV
JX:
	if gY == 0 {
		uO = gX
		uP = mq
		uQ = mr
		uR = ms
		uS = mt
		goto F
	}
	cuT = *(*int32)(unsafe.Add(a, uint32(FM)+8))
	if uint32(cuT+gY) <= uint32(el) {
		uO = gX
		uP = mq
		uQ = mr
		uR = ms
		uS = mt
		goto F
	}
	c7t = *(*int64)(unsafe.Add(a, uint32(FM)+16))
	cuU = int32(*(*uint8)(unsafe.Add(a, uint32(aqr+el))))
	aqz = int32(int64(FL+bg6+bjf) + int64((base.I32_wrap_i64(int64(uint64(c7t)>>(uint(base.I64_extend_i32_u(aqx))%64)))&63-aqw)<<(uint(cuU)%32)))
	if uint32(biz) < uint32(aqz) {
		uO = gX
		uP = mq
		uQ = mr
		uR = ms
		uS = mt
		goto F
	}
	bjk = (base.I32_clz(aqz)^31)*-30 - aqy
	if uint32(bjk) < uint32(gX) {
		uO = gX
		uP = mq
		uQ = mr
		uR = ms
		uS = mt
		goto F
	}
	bjl = mt + 1
	*(*int32)(unsafe.Add(a, uint32(TF)+24)) = bjl
	uO = bjk
	uP = gY
	uQ = aqz
	uR = el - gY
	uS = bjl
	goto F
hr:
	goto JX
JY:
	TH = aqE
	uT = bjL
	FQ = bjM
	FR = bjN
	TI = TI + 1
	goto Jy
Jz:
	uU = 2
	bju = TI << (uint(uU) % 32)
	mu = *(*int32)(unsafe.Add(a, uint32(bg1+bju)))
	bjv = mu + 24
	TJ = 1
	bjw = *(*int32)(unsafe.Add(a, uint32(mu)+20))
	bjx = bjv + TJ<<(uint(bjw)%32)<<(uint(uU)%32)
	c7u = *(*int64)(unsafe.Add(a, uint32(aV)))
	bjy = 64
	cuW = *(*int32)(unsafe.Add(a, uint32(mu)+12))
	bjz = *(*int32)(unsafe.Add(a, uint32(mu)+16))
	bjA = base.I32_wrap_i64(int64(uint64(c7u&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bjy-cuW))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bjy-bjz)) % 64)))
	bjB = int32(*(*uint16)(unsafe.Add(a, uint32(bjx+bjA<<(uint(TJ)%32)))))
	bjC = bjx + TJ<<(uint(bjz)%32)<<(uint(TJ)%32)
	cuX = *(*int32)(unsafe.Add(a, uint32(bjv+int32(base.Ui32(int32(-1))>>(uint(32-bjw)%32))&bjA<<(uint(uU)%32))))
	cuY = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	bjD = bjC + cuY<<(uint(uU)%32)
	bjE = *(*int32)(unsafe.Add(a, uint32(bju+bg0)))
	TK = bjs + FL - bjE
	aqA = *(*int32)(unsafe.Add(a, uint32(mu)+8))
	cuZ = *(*int32)(unsafe.Add(a, uint32(mu)))
	if cuZ != -558043680 {
		goto JZ
	}
	aqB = bjD
J0:
	gZ = TH
	uV = uT
	uW = FQ
	em = uT
	uX = FR
	uY = 0
J1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uY != 4 {
		goto J2
	}
	bjJ = 3
	if uint32(em) <= uint32(bjJ) {
		goto J3
	}
	bjK = em
J4:
	aqE = gZ
	bjL = uV
	bjM = uW
	TL = bjK
	bjN = uX
	bjO = bjC + cuX<<(uint(uU)%32) + bjB<<(uint(uU)%32)
	bjP = base.B2i32(bjB == 65535)
J5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bjQ = TL + aqa
	mv = bjO
	u0 = bjP
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u0 != 0 {
		goto JY
	}
	bjR = *(*int32)(unsafe.Add(a, uint32(mv)))
	u1 = mv + 4
	u2 = bjR & -2147483648
	aqF = bjR & 2147483647
	aqG = TK - aqF
	if base.B2i32(uint32(e) < uint32(bjQ))|base.B2i32(uint32(bjt) < uint32(aqG)) != 0 {
		mv = u1
		u0 = u2
		goto aP
	}
	bjS = aqA - aqF
	if uint32(bjS) < uint32(ej) {
		goto J6
	}
	aqH = ej
J7:
	if uint32(aqH) <= uint32(TL) {
		mv = u1
		u0 = u2
		goto aP
	}
	cu3 = *(*int32)(unsafe.Add(a, uint32(d+bjQ-3)))
	aqI = aqF + aqB
	cu4 = *(*int32)(unsafe.Add(a, uint32(aqI+TL-3)))
	if cu3 != cu4 {
		mv = u1
		u0 = u2
		goto aP
	}
	bjT = aqH + aV
	FT = 0
	aqJ = 960
J8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bjU = FT + aV
	if uint32(bjT-4) < uint32(bjU) {
		goto hs
	}
	cu5 = *(*int32)(unsafe.Add(a, uint32(bjU)))
	cu6 = *(*int32)(unsafe.Add(a, uint32(FT+aqI)))
	if cu5 != cu6 {
		goto hs
	}
	FT = FT + 4
	aqJ = aqJ + 540
	goto J8
JZ:
	cu0 = *(*int32)(unsafe.Add(a, uint32(bjD)))
	aqB = cu0
	goto J0
aQ:
	gZ = FV
	uV = FW
	uW = FX
	em = FY
	uX = FZ
	uY = uY + 1
	goto J1
ht:
	TM = aqC
	FU = 0
J9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bjX = FU + aqD
	if uint32(bjH) <= uint32(bjX) {
		goto hu
	}
	cu9 = int32(*(*uint8)(unsafe.Add(a, uint32(uZ+bjI+FU))))
	cva = int32(*(*uint8)(unsafe.Add(a, uint32(bjX))))
	if cu9 != cva {
		goto hu
	}
	TM = TM + 135
	FU = FU + 1
	goto J9
J2:
	FS = *(*int32)(unsafe.Add(a, uint32(c+uY<<2)))
	if base.B2i32(uint32(FS) <= uint32(TK-aqA))|base.B2i32(uint32(TK) < uint32(FS)) != 0 {
		FV = gZ
		FW = uV
		FX = uW
		FY = em
		FZ = uX
		goto aQ
	}
	bjF = aqA + (FS - TK)
	if uint32(bjF) < uint32(ej) {
		goto Ka
	}
	bjG = ej
Kb:
	bjH = aV + bjG
	bjI = aqB + (bjs + biH) - bjE - FS
	uZ = 0
	aqC = 936
Kc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aqD = uZ + aV
	if uint32(bjH-4) < uint32(aqD) {
		goto ht
	}
	cu1 = *(*int32)(unsafe.Add(a, uint32(aqD)))
	cu2 = *(*int32)(unsafe.Add(a, uint32(uZ+bjI)))
	if cu1 != cu2 {
		goto ht
	}
	uZ = uZ + 4
	aqC = aqC + 540
	goto Kc
Ka:
	bjG = bjF
	goto Kb
J3:
	bjK = bjJ
	goto J4
Kd:
	aqE = bjW
	bjL = mw
	bjM = aqG
	TL = mw
	bjN = 0
	bjO = u1
	bjP = u2
	goto J5
J6:
	aqH = bjS
	goto J7
Ke:
	mw = FT
	aqK = aqJ
Kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bjV = mw + aV
	if uint32(bjT) <= uint32(bjV) {
		goto hv
	}
	cu7 = int32(*(*uint8)(unsafe.Add(a, uint32(mw+aqI))))
	cu8 = int32(*(*uint8)(unsafe.Add(a, uint32(bjV))))
	if cu7 != cu8 {
		goto hv
	}
	mw = mw + 1
	aqK = aqK + 135
	goto Kf
hs:
	goto Ke
Kg:
	if uint32(mw) < 4 {
		mv = u1
		u0 = u2
		goto aP
	}
	bjW = (base.I32_clz(aqG)^31)*-30 + aqK
	if uint32(bjW) <= uint32(aqE) {
		mv = u1
		u0 = u2
		goto aP
	}
	goto Kd
hv:
	goto Kg
Kh:
	TN = uZ + FU
	if uint32(TN) < 2 {
		FV = gZ
		FW = uV
		FX = uW
		FY = em
		FZ = uX
		goto aQ
	}
	bjY = TM + 39
	if uint32(bjY) <= uint32(gZ) {
		FV = gZ
		FW = uV
		FX = uW
		FY = em
		FZ = uX
		goto aQ
	}
	if uY != 0 {
		goto Ki
	}
	aqL = bjY
Kj:
	if uint32(aqL) <= uint32(gZ) {
		FV = gZ
		FW = uV
		FX = uW
		FY = em
		FZ = uX
		goto aQ
	}
	if uint32(em) < uint32(TN) {
		goto Kk
	}
	bjZ = em
Kl:
	FV = aqL
	FW = TN
	FX = FS
	FY = bjZ
	FZ = 0
	goto aQ
hu:
	goto Kh
Ki:
	aqL = TM - int32(base.Ui32(int32(117264))>>(uint(uY&2)%32))&4
	goto Kj
Kk:
	bjZ = TN
	goto Kl
JA:
	bj0 = uD + Ti
	if uint32(bj0) < uint32(bV) {
		goto Km
	}
	bj1 = bV
Kn:
	mx = ap5
	am = biu
	F0 = uD
	TO = biw
	bW = ap6
	TP = bj1
	goto ho
Km:
	bj1 = bj0
	goto Kn
hp:
	g0 = am + 15
	goto aO
JB:
	g0 = int32(base.Ui32(int32(158663784))>>(uint(bj6<<2)%32)) & 15
	goto aO
JC:
	g0 = int32(base.Ui32(int32(266017486))>>(uint(bj7<<2)%32)) & 15
	goto aO
JD:
	TQ = 1
	F2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bkd = 2
	TR = int32(int64(F1-bkb)+int64(TQ<<(uint(F2+bkd)%32))) - 16
	aqN = base.I32_clz(TR) ^ 31 - TQ
	bke = int32(uint32(TR)>>(uint(aqN)%32)) & TQ
	bkf = -1
	bkg = aqN - F2
	aqO = int32(int64(TR&int32(int64(bkf<<(uint(F2)%32))^int64(bkf))+bkc)+int64((bke|bkg<<(uint(TQ)%32)+65534)<<(uint(F2)%32))) | bkg<<10
	bkh = int32(uint32(TR-(bke|bkd)<<(uint(aqN)%32)) >> (uint(F2) % 32))
	goto JE
JF:
	bki = 2
	bkj = bW - bki
	bkk = 1
	bkl = base.I32_clz(bkj) ^ 31 - bkk
	my = bkl<<(uint(bkk)%32) + int32(uint32(bkj)>>(uint(bkl)%32)) + bki
	goto b2
JG:
	bkm = 22
	goto JH
JI:
	bkn = u3 - 6
	bko = 1
	bkp = base.I32_clz(bkn) ^ 31 - bko
	mz = bkp<<(uint(bko)%32) + int32(uint32(bkn)>>(uint(bkp)%32)) + 4
	goto da
JJ:
	bks = mz << 3 & 64
	goto JK
JL:
	F3 = TS
	goto JM
JN:
	bku = TS - am<<2
	if uint32(bku) < uint32(aqQ) {
		goto Ko
	}
	aqR = bku
Kp:
	if uint32(F3) < uint32(aqR) {
		goto Kq
	}
	bkv = aqR
Kr:
	TT = bkv
	goto JO
Ko:
	aqR = aqQ
	goto Kp
Kq:
	bkv = F3
	goto Kr
JP:
	bkw = TT
	goto JQ
JS:
	bg7 = TS
	apk = mx<<1 + Tj + F0
	bg8 = 0
	gR = gR + 16
	goto z5
JT:
	bkB = aqT
	goto JU
Ir:
	bkE = O + 17
	if uint32(bkE) < uint32(bg5) {
		goto Ks
	}
	bkF = bg5
Kt:
	g1 = F4
	aqY = aqX
Ku:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bkF) <= uint32(g1) {
		O = g1
		ue = aqY
		goto c3
	}
	aqZ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aq0 = 65535
	cvm = *(*int32)(unsafe.Add(a, uint32(d+g1&e)))
	aq1 = int32(uint32(cvm*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aqZ+g1&aq0)+uint32(_consts[7]))) = uint8(aq1)
	cvn = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aq2 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bkG = 2
	bkH = cvn + aq2<<(uint(bkG)%32)
	bkI = aqZ + aq1<<(uint(bkG)%32)
	cvo = *(*int32)(unsafe.Add(a, uint32(bkI)))
	bkJ = g1 - cvo
	if uint32(aq0) <= uint32(bkJ) {
		goto Kv
	}
	bkK = bkJ
Kw:
	*(*uint16)(unsafe.Add(a, uint32(bkH))) = uint16(bkK)
	bkL = 1
	bkM = aqZ + aq1<<(uint(bkL)%32)
	cvp = int32(*(*uint16)(unsafe.Add(a, uint32(bkM)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bkH)+2)) = uint16(cvp)
	cvq = aq2 + bkL
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cvq)
	*(*int32)(unsafe.Add(a, uint32(bkI))) = g1
	*(*uint16)(unsafe.Add(a, uint32(bkM)+uint32(_consts[8]))) = uint16(aq2)
	bkN = 4
	g1 = g1 + bkN
	aqY = aqY + bkN
	goto Ku
Ks:
	bkF = bkE
	goto Kt
Kv:
	bkK = aq0
	goto Kw
Is:
	bkP = bkO
	goto It
Iv:
	bkU = aq5
	goto Iw
zV:
	aq9 = aq8
	goto zW
zX:
	TX = 64
	goto zY
z0:
	bk7 = P + TW
	if uint32(bk7) < uint32(bX) {
		goto Kx
	}
	ard = bX
Ky:
	if uint32(P) < uint32(bX) {
		goto Kz
	}
	are = bX
KA:
	arf = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	bk8 = arf + 196608
	arg = P & e
	aW = d + arg
	mB = u7 - P
	arh = aW + mB
	bk9 = arh - 4
	cvA = *(*int32)(unsafe.Add(a, uint32(aW)))
	F6 = int32(uint32(cvA*506832829) >> 17)
	cvB = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cvB == 0 {
		goto KB
	}
	ari = 0
	if P == ari {
		goto KC
	}
	blb = 1
	blc = int32(*(*uint8)(unsafe.Add(a, uint32(d+(P-blb)&e))))
	if P == blb {
		arj = ari
		TY = blc
		goto hw
	}
	cvC = int32(*(*uint8)(unsafe.Add(a, uint32(d+(P-2)&e))))
	arj = cvC
	TY = blc
hw:
	cvD = int32(*(*uint8)(unsafe.Add(a, uint32(arj+bk1))))
	cvE = int32(*(*uint8)(unsafe.Add(a, uint32(TY+D))))
	cvF = int32(*(*uint8)(unsafe.Add(a, uint32(bk2+(cvD|cvE)))))
	bld = TY
	ark = cvF
KD:
	F7 = *(*int32)(unsafe.Add(a, uint32(bk0+ark<<2)))
	cvG = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	cvH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	arl = 0
	mC = arl
	mD = 0
	mE = arl
	en = 1060
	g4 = arl
KE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mE != 16 {
		goto KF
	}
	blj = 3
	if uint32(g4) <= uint32(blj) {
		goto KG
	}
	blk = g4
KH:
	bll = F6 & 511
	blm = cvG + bll<<11
	arq = arf + F6<<1
	cvN = int32(*(*uint16)(unsafe.Add(a, uint32(arq)+uint32(_consts[8]))))
	cvO = *(*int32)(unsafe.Add(a, uint32(f)+1072))
	bln = arf + F6<<2
	cvP = *(*int32)(unsafe.Add(a, uint32(bln)))
	arr = P - cvP
	ars = mC
	art = mD
	blo = 0
	T0 = en
	blp = arr
	blq = cvN
	blr = cvO
	aru = blk
KI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bls = aru + arg
	vd = blo
	ve = blp
	vf = blq
	mG = blr
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mG == 0 {
		goto hx
	}
	da = vd + ve
	if uint32(are) < uint32(da) {
		goto hx
	}
	vg = mG - 1
	blt = blm + vf&65535<<2
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(blt))))
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(blt)+2)))
	if uint32(e) < uint32(bls) {
		vd = da
		ve = vh
		vf = vi
		mG = vg
		goto aR
	}
	blu = (P - da) & e
	blv = blu + aru
	if uint32(e) < uint32(blv) {
		vd = da
		ve = vh
		vf = vi
		mG = vg
		goto aR
	}
	cvQ = *(*int32)(unsafe.Add(a, uint32(d+bls-3)))
	cvR = *(*int32)(unsafe.Add(a, uint32(blv+d-3)))
	if cvQ != cvR {
		vd = da
		ve = vh
		vf = vi
		mG = vg
		goto aR
	}
	blw = blu + d
	F9 = 0
	arv = 960
KJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	blx = F9 + aW
	if uint32(bk9) < uint32(blx) {
		goto hy
	}
	cvS = *(*int32)(unsafe.Add(a, uint32(blx)))
	cvT = *(*int32)(unsafe.Add(a, uint32(F9+blw)))
	if cvS != cvT {
		goto hy
	}
	F9 = F9 + 4
	arv = arv + 540
	goto KJ
Kx:
	ard = bk7
	goto Ky
Kz:
	are = P
	goto KA
KB:
	bla = 0
	bld = bla
	ark = bla
	goto KD
KC:
	arj = ari
	TY = 0
	goto hw
KF:
	arm = *(*int32)(unsafe.Add(a, uint32(c+mE<<2)))
	arn = P - arm
	if mE != 0 {
		goto KK
	}
KL:
	if base.B2i32(uint32(are) < uint32(arm))|base.B2i32(uint32(P) <= uint32(arn)) != 0 {
		u9 = mC
		va = mD
		vb = en
		vc = g4
		goto G
	}
	ble = d + arn&e
	F8 = 0
	aro = 936
KM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	blf = F8 + aW
	if uint32(bk9) < uint32(blf) {
		goto hz
	}
	cvJ = *(*int32)(unsafe.Add(a, uint32(blf)))
	cvK = *(*int32)(unsafe.Add(a, uint32(F8+ble)))
	if cvJ != cvK {
		goto hz
	}
	F8 = F8 + 4
	aro = aro + 540
	goto KM
G:
	mC = u9
	mD = va
	mE = mE + 1
	en = vb
	g4 = vc
	goto KE
KK:
	cvI = int32(*(*uint8)(unsafe.Add(a, uint32(bk8+arn&65535))))
	if cvI != F6&255 {
		u9 = mC
		va = mD
		vb = en
		vc = g4
		goto G
	}
	goto KL
KN:
	mF = F8
	TZ = aro
KO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	blg = mF + aW
	if uint32(arh) <= uint32(blg) {
		goto hA
	}
	cvL = int32(*(*uint8)(unsafe.Add(a, uint32(mF+ble))))
	cvM = int32(*(*uint8)(unsafe.Add(a, uint32(blg))))
	if cvL != cvM {
		goto hA
	}
	mF = mF + 1
	TZ = TZ + 135
	goto KO
hz:
	goto KN
KP:
	if uint32(mF) < 2 {
		u9 = mC
		va = mD
		vb = en
		vc = g4
		goto G
	}
	blh = TZ + 39
	if uint32(blh) <= uint32(en) {
		u9 = mC
		va = mD
		vb = en
		vc = g4
		goto G
	}
	bli = 14
	if mE != 0 {
		goto KQ
	}
	arp = blh
KR:
	if uint32(arp) <= uint32(en) {
		u9 = mC
		va = mD
		vb = en
		vc = g4
		goto G
	}
	u9 = mF
	va = arm
	vb = arp
	vc = mF
	goto G
hA:
	goto KP
KQ:
	arp = TZ - int32(base.Ui32(int32(117264))>>(uint(mE&bli)%32))&bli
	goto KR
KG:
	blk = blj
	goto KH
KS:
	ars = mH
	art = da
	blo = da
	T0 = blz
	blp = vh
	blq = vi
	blr = vg
	aru = mH
	goto KI
KT:
	arx = 65535
	*(*uint8)(unsafe.Add(a, uint32(bk8+P&arx))) = uint8(F6)
	blA = F5 + bll<<1
	blB = int32(*(*uint16)(unsafe.Add(a, uint32(blA))))
	blC = blB & 511
	blD = blm + blC<<2
	if uint32(arx) <= uint32(arr) {
		goto KU
	}
	blE = arr
KV:
	*(*uint16)(unsafe.Add(a, uint32(blD))) = uint16(blE)
	cvW = int32(*(*uint16)(unsafe.Add(a, uint32(arq)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(blD)+2)) = uint16(cvW)
	*(*int32)(unsafe.Add(a, uint32(bln))) = P
	cvX = blB + 1
	*(*uint16)(unsafe.Add(a, uint32(blA))) = uint16(cvX)
	*(*uint16)(unsafe.Add(a, uint32(arq)+uint32(_consts[8]))) = uint16(blC)
	if T0 != 1060 {
		blU = T0
		goto hB
	}
	blF = 1060
	T1 = *(*int32)(unsafe.Add(a, uint32(f)+1084))
	blG = *(*int32)(unsafe.Add(a, uint32(T1)+24))
	blH = *(*int32)(unsafe.Add(a, uint32(T1)+20))
	if uint32(blG) < uint32(int32(uint32(blH)>>7)) {
		blU = blF
		goto hB
	}
	cvY = *(*int32)(unsafe.Add(a, uint32(aW)))
	cvZ = *(*int32)(unsafe.Add(a, uint32(F7)+28))
	blI = 0
	mI = ars
	mJ = art
	mK = blG
	g5 = blF
	ary = blI
	T2 = int32(uint32(cvY*506832829)>>17) & 32766
	mL = blI
	blJ = blH
KW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ary == 2 {
		blV = mI
		blW = mJ
		blX = g5
		blY = mL
		goto hC
	}
	blK = blJ + 1
	*(*int32)(unsafe.Add(a, uint32(T1)+20)) = blK
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(T2+cvZ))))
	if base.B2i32(eo == 0)|base.B2i32(uint32(mB) < uint32(eo)) != 0 {
		vj = mI
		vk = mJ
		vl = mK
		vm = g5
		vn = mL
		goto H
	}
	arz = *(*int32)(unsafe.Add(a, uint32(F7)))
	cv0 = *(*int32)(unsafe.Add(a, uint32(arz)+164))
	blL = eo << 2
	cv1 = *(*int32)(unsafe.Add(a, uint32(arz+blL)+32))
	cv2 = *(*int32)(unsafe.Add(a, uint32(F7)+24))
	blM = int32(*(*uint16)(unsafe.Add(a, uint32(cv2+T2<<1))))
	arA = cv0 + cv1 + blM*eo
	blN = arA + eo
	blO = 0
	Ga = blO
	arB = blO - blL
	arC = eo * 6
	arD = -960
KX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	blP = Ga + arA
	if uint32(blN-4) < uint32(blP) {
		goto hD
	}
	cv3 = *(*int32)(unsafe.Add(a, uint32(blP)))
	cv4 = *(*int32)(unsafe.Add(a, uint32(Ga+aW)))
	if cv3 != cv4 {
		goto hD
	}
	Ga = Ga + 4
	arB = arB + 16
	arC = arC - 24
	arD = arD - 540
	goto KX
hx:
	goto KT
KY:
	mH = F9
	arw = arv
KZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bly = mH + aW
	if uint32(arh) <= uint32(bly) {
		goto hE
	}
	cvU = int32(*(*uint8)(unsafe.Add(a, uint32(mH+blw))))
	cvV = int32(*(*uint8)(unsafe.Add(a, uint32(bly))))
	if cvU != cvV {
		goto hE
	}
	mH = mH + 1
	arw = arw + 135
	goto KZ
hy:
	goto KY
K0:
	if uint32(mH) < 4 {
		vd = da
		ve = vh
		vf = vi
		mG = vg
		goto aR
	}
	blz = (base.I32_clz(da)^31)*-30 + arw
	if uint32(blz) <= uint32(T0) {
		vd = da
		ve = vh
		vf = vi
		mG = vg
		goto aR
	}
	goto KS
hE:
	goto K0
KU:
	blE = arx
	goto KV
hC:
	cv9 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cwa = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	blZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T3 = blV
	arI = blW
	T4 = blX
	arJ = blY
	T5 = 0
K1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T5 != cwa {
		goto K2
	}
	if 1061 <= uint32(T4) {
		goto K3
	}
	boK = 1
	asN = u8 + boK
	GC = P + boK
	if uint32(GC) <= uint32(arc) {
		P = GC
		u8 = asN
		goto c2
	}
	if uint32(arc+TX<<2) < uint32(GC) {
		goto K4
	}
	bo0 = P + 9
	if uint32(bo0) < uint32(aq8) {
		goto K5
	}
	bo1 = aq8
K6:
	he = GC
	asR = asN
K7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bo1) <= uint32(he) {
		P = he
		u8 = asR
		goto c2
	}
	asS = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	asT = 65535
	cxu = *(*int32)(unsafe.Add(a, uint32(d+he&e)))
	Uz = int32(uint32(cxu*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(asS+he&asT)+uint32(_consts[7]))) = uint8(Uz)
	cxv = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	bo2 = 511
	bo3 = Uz & bo2
	bo4 = F5 + bo3<<1
	bo5 = int32(*(*uint16)(unsafe.Add(a, uint32(bo4))))
	bo6 = bo5 & bo2
	bo7 = 2
	bo8 = cxv + bo3<<11 + bo6<<(uint(bo7)%32)
	bo9 = asS + Uz<<(uint(bo7)%32)
	cxw = *(*int32)(unsafe.Add(a, uint32(bo9)))
	bpa = he - cxw
	if uint32(asT) <= uint32(bpa) {
		goto K8
	}
	bpb = bpa
K9:
	*(*uint16)(unsafe.Add(a, uint32(bo8))) = uint16(bpb)
	bpc = 1
	bpd = asS + Uz<<(uint(bpc)%32)
	cxx = int32(*(*uint16)(unsafe.Add(a, uint32(bpd)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bo8)+2)) = uint16(cxx)
	*(*int32)(unsafe.Add(a, uint32(bo9))) = he
	cxy = bo5 + bpc
	*(*uint16)(unsafe.Add(a, uint32(bo4))) = uint16(cxy)
	*(*uint16)(unsafe.Add(a, uint32(bpd)+uint32(_consts[8]))) = uint16(bo6)
	bpe = 2
	he = he + bpe
	asR = asR + bpe
	goto K7
hB:
	blV = ars
	blW = art
	blX = blU
	blY = 0
	goto hC
H:
	blT = 1
	mI = vj
	mJ = vk
	mK = vl
	g5 = vm
	ary = ary + blT
	T2 = T2 + blT
	mL = vn
	blJ = blK
	goto KW
La:
	g6 = Ga
	arE = arB
	arF = arC
	arG = arD
Lb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	blQ = g6 + arA
	if uint32(blN) <= uint32(blQ) {
		goto hF
	}
	cv5 = int32(*(*uint8)(unsafe.Add(a, uint32(g6+aW))))
	cv6 = int32(*(*uint8)(unsafe.Add(a, uint32(blQ))))
	if cv5 != cv6 {
		goto hF
	}
	g6 = g6 + 1
	arE = arE + 4
	arF = arF - 6
	arG = arG - 135
	goto Lb
hD:
	goto La
Lc:
	if g6 == 0 {
		vj = mI
		vk = mJ
		vl = mK
		vm = g5
		vn = mL
		goto H
	}
	cv7 = *(*int32)(unsafe.Add(a, uint32(F7)+8))
	if uint32(cv7+g6) <= uint32(eo) {
		vj = mI
		vk = mJ
		vl = mK
		vm = g5
		vn = mL
		goto H
	}
	c7w = *(*int64)(unsafe.Add(a, uint32(F7)+16))
	cv8 = int32(*(*uint8)(unsafe.Add(a, uint32(arz+eo))))
	arH = int32(int64(ard+bk4+blM) + int64((base.I32_wrap_i64(int64(uint64(c7w)>>(uint(base.I64_extend_i32_u(arF))%64)))&63-arE)<<(uint(cv8)%32)))
	if uint32(cvH) < uint32(arH) {
		vj = mI
		vk = mJ
		vl = mK
		vm = g5
		vn = mL
		goto H
	}
	blR = (base.I32_clz(arH)^31)*-30 - arG
	if uint32(blR) < uint32(g5) {
		vj = mI
		vk = mJ
		vl = mK
		vm = g5
		vn = mL
		goto H
	}
	blS = mK + 1
	*(*int32)(unsafe.Add(a, uint32(T1)+24)) = blS
	vj = g6
	vk = arH
	vl = blS
	vm = blR
	vn = eo - g6
	goto H
hF:
	goto Lc
Ld:
	T3 = bmh
	arI = bmi
	T4 = arO
	arJ = bmk
	T5 = T5 + 1
	goto K1
K2:
	vo = 2
	bl0 = T5 << (uint(vo) % 32)
	mM = *(*int32)(unsafe.Add(a, uint32(bkZ+bl0)))
	bl1 = mM + 24
	T6 = 1
	bl2 = *(*int32)(unsafe.Add(a, uint32(mM)+20))
	bl3 = bl1 + T6<<(uint(bl2)%32)<<(uint(vo)%32)
	c7x = *(*int64)(unsafe.Add(a, uint32(aW)))
	bl4 = 64
	cwb = *(*int32)(unsafe.Add(a, uint32(mM)+12))
	bl5 = *(*int32)(unsafe.Add(a, uint32(mM)+16))
	bl6 = base.I32_wrap_i64(int64(uint64(c7x&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bl4-cwb))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bl4-bl5)) % 64)))
	bl7 = int32(*(*uint16)(unsafe.Add(a, uint32(bl3+bl6<<(uint(T6)%32)))))
	bl8 = bl3 + T6<<(uint(bl5)%32)<<(uint(T6)%32)
	cwc = *(*int32)(unsafe.Add(a, uint32(bl1+int32(base.Ui32(int32(-1))>>(uint(32-bl2)%32))&bl6<<(uint(vo)%32))))
	cwd = *(*int32)(unsafe.Add(a, uint32(bl0+bkY)))
	T7 = cv9 + ard - cwd
	arK = *(*int32)(unsafe.Add(a, uint32(mM)+8))
	cwe = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	bl9 = bl8 + cwe<<(uint(vo)%32)
	cwf = *(*int32)(unsafe.Add(a, uint32(mM)))
	if cwf != -558043680 {
		goto Le
	}
	arL = bl9
Lf:
	vp = T3
	ep = T3
	vq = arI
	g7 = T4
	vr = arJ
	vs = 0
Lg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if vs != 4 {
		goto Lh
	}
	bmf = 3
	if uint32(ep) <= uint32(bmf) {
		goto Li
	}
	bmg = ep
Lj:
	bmh = vp
	bmi = vq
	T9 = bmg
	arO = g7
	bmj = bl8 + cwc<<(uint(vo)%32) + bl7<<(uint(vo)%32)
	bmk = vr
	bml = base.B2i32(bl7 == 65535)
Lk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bmm = T9 + arg
	mN = bmj
	vu = bml
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if vu != 0 {
		goto Ld
	}
	bmn = *(*int32)(unsafe.Add(a, uint32(mN)))
	vv = mN + 4
	vw = bmn & -2147483648
	arP = bmn & 2147483647
	arQ = T7 - arP
	if base.B2i32(uint32(e) < uint32(bmm))|base.B2i32(uint32(blZ) < uint32(arQ)) != 0 {
		mN = vv
		vu = vw
		goto aS
	}
	bmo = arK - arP
	if uint32(bmo) < uint32(mB) {
		goto Ll
	}
	arR = mB
Lm:
	if uint32(arR) <= uint32(T9) {
		mN = vv
		vu = vw
		goto aS
	}
	cwj = *(*int32)(unsafe.Add(a, uint32(d+bmm-3)))
	arS = arP + arL
	cwk = *(*int32)(unsafe.Add(a, uint32(arS+T9-3)))
	if cwj != cwk {
		mN = vv
		vu = vw
		goto aS
	}
	bmp = aW + arR
	Gb = 0
	arT = 960
Ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bmq = Gb + aW
	if uint32(bmp-4) < uint32(bmq) {
		goto hG
	}
	cwl = *(*int32)(unsafe.Add(a, uint32(bmq)))
	cwm = *(*int32)(unsafe.Add(a, uint32(Gb+arS)))
	if cwl != cwm {
		goto hG
	}
	Gb = Gb + 4
	arT = arT + 540
	goto Ln
Le:
	cwg = *(*int32)(unsafe.Add(a, uint32(bl9)))
	arL = cwg
	goto Lf
aT:
	vp = Gd
	ep = Ge
	vq = Gf
	g7 = Gg
	vr = Gh
	vs = vs + 1
	goto Lg
hH:
	Ua = arM
	Gc = 0
Lo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bmt = arN + Gc
	if uint32(bmd) <= uint32(bmt) {
		goto hI
	}
	cwp = int32(*(*uint8)(unsafe.Add(a, uint32(vt+bme+Gc))))
	cwq = int32(*(*uint8)(unsafe.Add(a, uint32(bmt))))
	if cwp != cwq {
		goto hI
	}
	Ua = Ua + 135
	Gc = Gc + 1
	goto Lo
Lh:
	T8 = *(*int32)(unsafe.Add(a, uint32(c+vs<<2)))
	if base.B2i32(uint32(T8) <= uint32(T7-arK))|base.B2i32(uint32(T7) < uint32(T8)) != 0 {
		Gd = vp
		Ge = ep
		Gf = vq
		Gg = g7
		Gh = vr
		goto aT
	}
	bma = T7 - T8
	bmb = arK - bma
	if uint32(bmb) < uint32(mB) {
		goto Lp
	}
	bmc = mB
Lq:
	bmd = aW + bmc
	bme = bma + arL
	vt = 0
	arM = 936
Lr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	arN = vt + aW
	if uint32(bmd-4) < uint32(arN) {
		goto hH
	}
	cwh = *(*int32)(unsafe.Add(a, uint32(arN)))
	cwi = *(*int32)(unsafe.Add(a, uint32(vt+bme)))
	if cwh != cwi {
		goto hH
	}
	vt = vt + 4
	arM = arM + 540
	goto Lr
Lp:
	bmc = bmb
	goto Lq
Li:
	bmg = bmf
	goto Lj
Ls:
	bmh = mO
	bmi = arQ
	T9 = mO
	arO = bms
	bmj = vv
	bmk = 0
	bml = vw
	goto Lk
Ll:
	arR = bmo
	goto Lm
Lt:
	mO = Gb
	arU = arT
Lu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bmr = mO + aW
	if uint32(bmp) <= uint32(bmr) {
		goto hJ
	}
	cwn = int32(*(*uint8)(unsafe.Add(a, uint32(mO+arS))))
	cwo = int32(*(*uint8)(unsafe.Add(a, uint32(bmr))))
	if cwn != cwo {
		goto hJ
	}
	mO = mO + 1
	arU = arU + 135
	goto Lu
hG:
	goto Lt
Lv:
	if uint32(mO) < 4 {
		mN = vv
		vu = vw
		goto aS
	}
	bms = (base.I32_clz(arQ)^31)*-30 + arU
	if uint32(bms) <= uint32(arO) {
		mN = vv
		vu = vw
		goto aS
	}
	goto Ls
hJ:
	goto Lv
Lw:
	Ub = vt + Gc
	if uint32(Ub) < 2 {
		Gd = vp
		Ge = ep
		Gf = vq
		Gg = g7
		Gh = vr
		goto aT
	}
	bmu = Ua + 39
	if uint32(bmu) <= uint32(g7) {
		Gd = vp
		Ge = ep
		Gf = vq
		Gg = g7
		Gh = vr
		goto aT
	}
	if vs != 0 {
		goto Lx
	}
	arV = bmu
Ly:
	if uint32(arV) <= uint32(g7) {
		Gd = vp
		Ge = ep
		Gf = vq
		Gg = g7
		Gh = vr
		goto aT
	}
	if uint32(ep) < uint32(Ub) {
		goto Lz
	}
	bmv = ep
LA:
	Gd = Ub
	Ge = bmv
	Gf = T8
	Gg = arV
	Gh = 0
	goto aT
hI:
	goto Lw
Lx:
	arV = Ua - int32(base.Ui32(int32(117264))>>(uint(vs&2)%32))&4
	goto Ly
Lz:
	bmv = Ub
	goto LA
K3:
	arW = T3
	bmw = arI
	vx = P
	bmx = T4
	bmy = arJ
	arX = u8
	bmz = ark
	bmA = mB
	bmB = blZ
	arY = bld
	arZ = 0
	Uc = P + (TW + ara)
LB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = vx + 1
	bmC = bn + TW
	if uint32(bmC) < uint32(bX) {
		goto LC
	}
	Gi = bX
LD:
	bmD = 1
	bmE = arW - bmD
	eq = bmA - bmD
	if uint32(bmE) < uint32(eq) {
		goto LE
	}
	bmF = eq
LF:
	cwr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cwr < 5 {
		goto LG
	}
	bmG = 0
LH:
	ar0 = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	bmH = ar0 + 196608
	ar1 = bn & e
	aX = d + ar1
	ar2 = aX + eq
	bmI = ar2 - 4
	if uint32(bn) < uint32(bX) {
		goto LI
	}
	ar3 = bX
LJ:
	if uint32(Uc) < uint32(bX) {
		goto LK
	}
	bmJ = bX
LL:
	cws = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cws != 0 {
		goto LM
	}
	ar4 = bmz
	bmL = arY
LN:
	Gj = *(*int32)(unsafe.Add(a, uint32(bk0+ar4<<2)))
	cww = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	ar5 = 0
	cwx = *(*int32)(unsafe.Add(a, uint32(aX)))
	Gk = int32(uint32(cwx*506832829) >> 17)
	er = 1060
	mP = ar5
	mQ = ar5
	mR = ar5
	g8 = bmG
LO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mR != 16 {
		goto LP
	}
	bmR = 3
	if uint32(g8) <= uint32(bmR) {
		goto LQ
	}
	bmS = g8
LR:
	bmT = Gk & 511
	bmU = cww + bmT<<11
	asa = ar0 + Gk<<1
	cwD = int32(*(*uint16)(unsafe.Add(a, uint32(asa)+uint32(_consts[8]))))
	cwE = *(*int32)(unsafe.Add(a, uint32(f)+1072))
	bmV = ar0 + Gk<<2
	cwF = *(*int32)(unsafe.Add(a, uint32(bmV)))
	asb = bn - cwF
	Ue = er
	asc = mP
	asd = mQ
	bmW = 0
	bmX = asb
	bmY = cwD
	bmZ = cwE
	ase = bmS
LS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm0 = ase + ar1
	vC = bmW
	vD = bmX
	vE = bmY
	mT = bmZ
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mT == 0 {
		goto hK
	}
	db = vC + vD
	if uint32(ar3) < uint32(db) {
		goto hK
	}
	vF = mT - 1
	bm1 = bmU + vE&65535<<2
	vG = int32(*(*uint16)(unsafe.Add(a, uint32(bm1))))
	vH = int32(*(*uint16)(unsafe.Add(a, uint32(bm1)+2)))
	if uint32(e) < uint32(bm0) {
		vC = db
		vD = vG
		vE = vH
		mT = vF
		goto aU
	}
	bm2 = (bn - db) & e
	bm3 = bm2 + ase
	if uint32(e) < uint32(bm3) {
		vC = db
		vD = vG
		vE = vH
		mT = vF
		goto aU
	}
	cwG = *(*int32)(unsafe.Add(a, uint32(d+bm0-3)))
	cwH = *(*int32)(unsafe.Add(a, uint32(bm3+d-3)))
	if cwG != cwH {
		vC = db
		vD = vG
		vE = vH
		mT = vF
		goto aU
	}
	bm4 = bm2 + d
	Gm = 0
	asf = 960
LT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm5 = Gm + aX
	if uint32(bmI) < uint32(bm5) {
		goto hL
	}
	cwI = *(*int32)(unsafe.Add(a, uint32(bm5)))
	cwJ = *(*int32)(unsafe.Add(a, uint32(Gm+bm4)))
	if cwI != cwJ {
		goto hL
	}
	Gm = Gm + 4
	asf = asf + 540
	goto LT
LC:
	Gi = bmC
	goto LD
LE:
	bmF = bmE
	goto LF
LG:
	bmG = bmF
	goto LH
LI:
	ar3 = bn
	goto LJ
LK:
	bmJ = Uc
	goto LL
LM:
	cwt = int32(*(*uint8)(unsafe.Add(a, uint32(arY+bk1))))
	bmK = int32(*(*uint8)(unsafe.Add(a, uint32(d+vx&e))))
	cwu = int32(*(*uint8)(unsafe.Add(a, uint32(D+bmK))))
	cwv = int32(*(*uint8)(unsafe.Add(a, uint32(bk2+(cwt|cwu)))))
	ar4 = cwv
	bmL = bmK
	goto LN
LP:
	ar6 = *(*int32)(unsafe.Add(a, uint32(c+mR<<2)))
	ar7 = bn - ar6
	if mR != 0 {
		goto LU
	}
LV:
	if base.B2i32(uint32(ar3) < uint32(ar6))|base.B2i32(uint32(bn) <= uint32(ar7)) != 0 {
		vy = er
		vz = mP
		vA = mQ
		vB = g8
		goto I
	}
	bmM = d + ar7&e
	Gl = 0
	ar8 = 936
LW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bmN = Gl + aX
	if uint32(bmI) < uint32(bmN) {
		goto hM
	}
	cwz = *(*int32)(unsafe.Add(a, uint32(bmN)))
	cwA = *(*int32)(unsafe.Add(a, uint32(Gl+bmM)))
	if cwz != cwA {
		goto hM
	}
	Gl = Gl + 4
	ar8 = ar8 + 540
	goto LW
I:
	er = vy
	mP = vz
	mQ = vA
	mR = mR + 1
	g8 = vB
	goto LO
LU:
	cwy = int32(*(*uint8)(unsafe.Add(a, uint32(bmH+ar7&65535))))
	if cwy != Gk&255 {
		vy = er
		vz = mP
		vA = mQ
		vB = g8
		goto I
	}
	goto LV
LX:
	mS = Gl
	Ud = ar8
LY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bmO = mS + aX
	if uint32(ar2) <= uint32(bmO) {
		goto hN
	}
	cwB = int32(*(*uint8)(unsafe.Add(a, uint32(mS+bmM))))
	cwC = int32(*(*uint8)(unsafe.Add(a, uint32(bmO))))
	if cwB != cwC {
		goto hN
	}
	mS = mS + 1
	Ud = Ud + 135
	goto LY
hM:
	goto LX
LZ:
	if uint32(mS) < 2 {
		vy = er
		vz = mP
		vA = mQ
		vB = g8
		goto I
	}
	bmP = Ud + 39
	if uint32(bmP) <= uint32(er) {
		vy = er
		vz = mP
		vA = mQ
		vB = g8
		goto I
	}
	bmQ = 14
	if mR != 0 {
		goto L0
	}
	ar9 = bmP
L1:
	if uint32(ar9) <= uint32(er) {
		vy = er
		vz = mP
		vA = mQ
		vB = g8
		goto I
	}
	vy = ar9
	vz = mS
	vA = ar6
	vB = mS
	goto I
hN:
	goto LZ
L0:
	ar9 = Ud - int32(base.Ui32(int32(117264))>>(uint(mR&bmQ)%32))&bmQ
	goto L1
LQ:
	bmS = bmR
	goto LR
L2:
	Ue = bm7
	asc = mU
	asd = db
	bmW = db
	bmX = vG
	bmY = vH
	bmZ = vF
	ase = mU
	goto LS
L3:
	ash = 65535
	*(*uint8)(unsafe.Add(a, uint32(bmH+bn&ash))) = uint8(Gk)
	bm8 = F5 + bmT<<1
	bm9 = int32(*(*uint16)(unsafe.Add(a, uint32(bm8))))
	bna = bm9 & 511
	bnb = bmU + bna<<2
	if uint32(ash) <= uint32(asb) {
		goto L4
	}
	bnc = asb
L5:
	*(*uint16)(unsafe.Add(a, uint32(bnb))) = uint16(bnc)
	cwM = int32(*(*uint16)(unsafe.Add(a, uint32(asa)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bnb)+2)) = uint16(cwM)
	*(*int32)(unsafe.Add(a, uint32(bmV))) = bn
	cwN = bm9 + 1
	*(*uint16)(unsafe.Add(a, uint32(bm8))) = uint16(cwN)
	*(*uint16)(unsafe.Add(a, uint32(asa)+uint32(_consts[8]))) = uint16(bna)
	if Ue != 1060 {
		bns = Ue
		goto hO
	}
	bnd = 1060
	Uf = *(*int32)(unsafe.Add(a, uint32(f)+1084))
	bne = *(*int32)(unsafe.Add(a, uint32(Uf)+24))
	bnf = *(*int32)(unsafe.Add(a, uint32(Uf)+20))
	if uint32(bne) < uint32(int32(uint32(bnf)>>7)) {
		bns = bnd
		goto hO
	}
	cwO = *(*int32)(unsafe.Add(a, uint32(aX)))
	cwP = *(*int32)(unsafe.Add(a, uint32(Gj)+28))
	bng = 0
	g9 = bnd
	mV = asc
	mW = asd
	mX = bng
	asi = bng
	Ug = int32(uint32(cwO*506832829)>>17) & 32766
	bnh = bnf
	mY = bne
L6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if asi == 2 {
		bnt = g9
		bnu = mV
		bnv = mW
		bnw = mX
		goto hP
	}
	bni = bnh + 1
	*(*int32)(unsafe.Add(a, uint32(Uf)+20)) = bni
	es = int32(*(*uint8)(unsafe.Add(a, uint32(Ug+cwP))))
	if base.B2i32(es == 0)|base.B2i32(uint32(eq) < uint32(es)) != 0 {
		vI = g9
		vJ = mV
		vK = mW
		vL = mX
		vM = mY
		goto J
	}
	asj = *(*int32)(unsafe.Add(a, uint32(Gj)))
	cwQ = *(*int32)(unsafe.Add(a, uint32(asj)+164))
	bnj = es << 2
	cwR = *(*int32)(unsafe.Add(a, uint32(asj+bnj)+32))
	cwS = *(*int32)(unsafe.Add(a, uint32(Gj)+24))
	bnk = int32(*(*uint16)(unsafe.Add(a, uint32(cwS+Ug<<1))))
	ask = cwQ + cwR + bnk*es
	bnl = ask + es
	bnm = 0
	Gn = bnm
	asl = bnm - bnj
	asm = es * 6
	asn = -960
L7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bnn = Gn + ask
	if uint32(bnl-4) < uint32(bnn) {
		goto hQ
	}
	cwT = *(*int32)(unsafe.Add(a, uint32(bnn)))
	cwU = *(*int32)(unsafe.Add(a, uint32(Gn+aX)))
	if cwT != cwU {
		goto hQ
	}
	Gn = Gn + 4
	asl = asl + 16
	asm = asm - 24
	asn = asn - 540
	goto L7
hK:
	goto L3
L8:
	mU = Gm
	asg = asf
L9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm6 = mU + aX
	if uint32(ar2) <= uint32(bm6) {
		goto hR
	}
	cwK = int32(*(*uint8)(unsafe.Add(a, uint32(mU+bm4))))
	cwL = int32(*(*uint8)(unsafe.Add(a, uint32(bm6))))
	if cwK != cwL {
		goto hR
	}
	mU = mU + 1
	asg = asg + 135
	goto L9
hL:
	goto L8
Ma:
	if uint32(mU) < 4 {
		vC = db
		vD = vG
		vE = vH
		mT = vF
		goto aU
	}
	bm7 = (base.I32_clz(db)^31)*-30 + asg
	if uint32(bm7) <= uint32(Ue) {
		vC = db
		vD = vG
		vE = vH
		mT = vF
		goto aU
	}
	goto L2
hR:
	goto Ma
L4:
	bnc = ash
	goto L5
hP:
	bnx = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cwZ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bny = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Uh = bnt
	vN = bnu
	Go = bnv
	Gp = bnw
	Ui = 0
Mb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Ui != cwZ {
		goto Mc
	}
	if uint32(Uh) < uint32(bmx+175) {
		goto Md
	}
	asE = arX + 1
	if 2 < uint32(arZ) {
		m2 = vN
		an = Go
		Uo = Gp
		Gy = bn
		bY = asE
		Up = Gi
		goto hS
	}
	bn7 = 1
	if uint32(vx+5) < uint32(u7) {
		arW = vN
		bmw = Go
		vx = bn
		bmx = Uh
		bmy = Gp
		arX = asE
		bmz = ar4
		bmA = eq
		bmB = bny
		arY = bmL
		arZ = arZ + bn7
		Uc = Uc + bn7
		goto LB
	}
	m2 = vN
	an = Go
	Uo = Gp
	Gy = bn
	bY = asE
	Up = Gi
hS:
	cxf = base.B2i32(uint32(Up+arb) < uint32(an))
	if uint32(Up+arb) < uint32(an) {
		goto hT
	}
	bn8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if an == bn8 {
		Gz = 0
		goto hU
	}
	bn9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bn9 == an {
		hc = 1
		goto aV
	}
	boa = an + 3
	bob = boa - bn8
	if uint32(bob) <= 6 {
		goto Me
	}
	boc = boa - bn9
	if uint32(boc) <= 6 {
		goto Mf
	}
	cxg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cxg == an {
		hc = 2
		goto aV
	}
	cxh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an != cxh {
		goto hT
	}
	hc = 3
aV:
	if base.B2i32(hc == 0)|cxf != 0 {
		Gz = hc
		goto hU
	}
	c7A = *(*int64)(unsafe.Add(a, uint32(c)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = m3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c7A
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	Uq = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an + Uq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an - Uq
	Ur = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an + Ur
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an - Ur
	Us = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = an + Us
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an - Us
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = m3 + Uq
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = m3 - Uq
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = m3 + Ur
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = m3 - Ur
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = m3 + Us
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = m3 - Us
	Gz = hc
hU:
	*(*int32)(unsafe.Add(a, uint32(g3))) = bY
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = m2 | Uo<<25
	bod = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	boe = bod + 16
	if uint32(boe) <= uint32(Gz) {
		goto Mg
	}
	asG = Gz
	boj = 0
Mh:
	*(*int32)(unsafe.Add(a, uint32(g3)+8)) = boj
	*(*uint16)(unsafe.Add(a, uint32(g3)+14)) = uint16(asG)
	vX = m2 + Uo
	cxi = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cxi + bY
	if uint32(bY) <= 5 {
		m4 = bY
		goto b3
	}
	if uint32(bY) <= 129 {
		goto Mi
	}
	if uint32(bY) <= 2113 {
		m4 = base.I32_clz(bY-66) ^ 31 + 10
		goto b3
	}
	if uint32(bY) < 6210 {
		m4 = 21
		goto b3
	}
	if uint32(bY) < 22594 {
		goto Mj
	}
	boo = 23
Mk:
	m4 = boo
b3:
	if uint32(vX) <= 9 {
		m5 = vX - 2
		goto db
	}
	if uint32(vX) <= 133 {
		goto Ml
	}
	if 2117 < uint32(vX) {
		m5 = 23
		goto db
	}
	m5 = base.I32_clz(vX-70) ^ 31 + 12
db:
	if asG&1023|base.B2i32(7 < uint32(m4&65535))|base.B2i32(15 < uint32(m5&65535)) == 0 {
		goto Mm
	}
	bos = 65528
	asH = 3
	bot = int32(uint32(m4&bos)>>(uint(asH)%32))*asH + int32(uint32(m5&bos)>>(uint(asH)%32))
	bou = bot<<6 + int32(base.Ui32(int32(5377344))>>(uint(bot<<1)%32))&192 - -64
Mn:
	cxj = bou | (m5&7 | m4<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(g3)+12)) = uint16(cxj)
	Uv = m2 + Gy
	if uint32(Uv) < uint32(aq9) {
		goto Mo
	}
	GB = aq9
Mp:
	bov = 2
	asI = Gy + bov
	if uint32(an) < uint32(int32(uint32(m2)>>(uint(bov)%32))) {
		goto Mq
	}
	Uw = asI
Mr:
	if uint32(GB) < uint32(Uw) {
		goto Ms
	}
	boy = GB
Mt:
	m6 = Uw
Mu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if boy == m6 {
		goto Mv
	}
	asK = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	asL = 65535
	cxk = *(*int32)(unsafe.Add(a, uint32(d+e&m6)))
	Ux = int32(uint32(cxk*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(asK+m6&asL)+uint32(_consts[7]))) = uint8(Ux)
	cxl = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	boz = 511
	boA = Ux & boz
	boB = F5 + boA<<1
	boC = int32(*(*uint16)(unsafe.Add(a, uint32(boB))))
	boD = boC & boz
	boE = 2
	boF = cxl + boA<<11 + boD<<(uint(boE)%32)
	boG = asK + Ux<<(uint(boE)%32)
	cxm = *(*int32)(unsafe.Add(a, uint32(boG)))
	boH = m6 - cxm
	if uint32(asL) <= uint32(boH) {
		goto Mw
	}
	boI = boH
Mx:
	*(*uint16)(unsafe.Add(a, uint32(boF))) = uint16(boI)
	asM = 1
	boJ = asK + Ux<<(uint(asM)%32)
	cxn = int32(*(*uint16)(unsafe.Add(a, uint32(boJ)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(boF)+2)) = uint16(cxn)
	*(*int32)(unsafe.Add(a, uint32(boG))) = m6
	cxo = boC + asM
	*(*uint16)(unsafe.Add(a, uint32(boB))) = uint16(cxo)
	*(*uint16)(unsafe.Add(a, uint32(boJ)+uint32(_consts[8]))) = uint16(boD)
	m6 = m6 + asM
	goto Mu
hO:
	bnt = bns
	bnu = asc
	bnv = asd
	bnw = 0
	goto hP
J:
	bnr = 1
	g9 = vI
	mV = vJ
	mW = vK
	mX = vL
	asi = asi + bnr
	Ug = Ug + bnr
	bnh = bni
	mY = vM
	goto L6
My:
	ha = Gn
	aso = asl
	asp = asm
	asq = asn
Mz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bno = ha + ask
	if uint32(bnl) <= uint32(bno) {
		goto hV
	}
	cwV = int32(*(*uint8)(unsafe.Add(a, uint32(ha+aX))))
	cwW = int32(*(*uint8)(unsafe.Add(a, uint32(bno))))
	if cwV != cwW {
		goto hV
	}
	ha = ha + 1
	aso = aso + 4
	asp = asp - 6
	asq = asq - 135
	goto Mz
hQ:
	goto My
MA:
	if ha == 0 {
		vI = g9
		vJ = mV
		vK = mW
		vL = mX
		vM = mY
		goto J
	}
	cwX = *(*int32)(unsafe.Add(a, uint32(Gj)+8))
	if uint32(cwX+ha) <= uint32(es) {
		vI = g9
		vJ = mV
		vK = mW
		vL = mX
		vM = mY
		goto J
	}
	c7y = *(*int64)(unsafe.Add(a, uint32(Gj)+16))
	cwY = int32(*(*uint8)(unsafe.Add(a, uint32(asj+es))))
	asr = int32(int64(Gi+bk4+bnk) + int64((base.I32_wrap_i64(int64(uint64(c7y)>>(uint(base.I64_extend_i32_u(asp))%64)))&63-aso)<<(uint(cwY)%32)))
	if uint32(bmB) < uint32(asr) {
		vI = g9
		vJ = mV
		vK = mW
		vL = mX
		vM = mY
		goto J
	}
	bnp = (base.I32_clz(asr)^31)*-30 - asq
	if uint32(bnp) < uint32(g9) {
		vI = g9
		vJ = mV
		vK = mW
		vL = mX
		vM = mY
		goto J
	}
	bnq = mY + 1
	*(*int32)(unsafe.Add(a, uint32(Uf)+24)) = bnq
	vI = bnp
	vJ = ha
	vK = asr
	vL = es - ha
	vM = bnq
	goto J
hV:
	goto MA
MB:
	Uh = asw
	vN = bnQ
	Go = bnR
	Gp = bnS
	Ui = Ui + 1
	goto Mb
Mc:
	vO = 2
	bnz = Ui << (uint(vO) % 32)
	mZ = *(*int32)(unsafe.Add(a, uint32(bkZ+bnz)))
	bnA = mZ + 24
	Uj = 1
	bnB = *(*int32)(unsafe.Add(a, uint32(mZ)+20))
	bnC = bnA + Uj<<(uint(bnB)%32)<<(uint(vO)%32)
	c7z = *(*int64)(unsafe.Add(a, uint32(aX)))
	bnD = 64
	cw0 = *(*int32)(unsafe.Add(a, uint32(mZ)+12))
	bnE = *(*int32)(unsafe.Add(a, uint32(mZ)+16))
	bnF = base.I32_wrap_i64(int64(uint64(c7z&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bnD-cw0))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bnD-bnE)) % 64)))
	bnG = int32(*(*uint16)(unsafe.Add(a, uint32(bnC+bnF<<(uint(Uj)%32)))))
	bnH = bnC + Uj<<(uint(bnE)%32)<<(uint(Uj)%32)
	cw1 = *(*int32)(unsafe.Add(a, uint32(bnA+int32(base.Ui32(int32(-1))>>(uint(32-bnB)%32))&bnF<<(uint(vO)%32))))
	cw2 = *(*int32)(unsafe.Add(a, uint32(mZ)+4))
	bnI = bnH + cw2<<(uint(vO)%32)
	bnJ = *(*int32)(unsafe.Add(a, uint32(bnz+bkY)))
	Uk = bnx + Gi - bnJ
	ass = *(*int32)(unsafe.Add(a, uint32(mZ)+8))
	cw3 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	if cw3 != -558043680 {
		goto MC
	}
	ast = bnI
MD:
	hb = Uh
	vP = vN
	vQ = Go
	vR = Gp
	et = vN
	vS = 0
ME:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if vS != 4 {
		goto MF
	}
	bnO = 3
	if uint32(et) <= uint32(bnO) {
		goto MG
	}
	bnP = et
MH:
	asw = hb
	bnQ = vP
	bnR = vQ
	Ul = bnP
	bnS = vR
	bnT = bnH + cw1<<(uint(vO)%32) + bnG<<(uint(vO)%32)
	bnU = base.B2i32(bnG == 65535)
MI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bnV = Ul + ar1
	m0 = bnT
	vU = bnU
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if vU != 0 {
		goto MB
	}
	bnW = *(*int32)(unsafe.Add(a, uint32(m0)))
	vV = m0 + 4
	vW = bnW & -2147483648
	asx = bnW & 2147483647
	asy = Uk - asx
	if base.B2i32(uint32(e) < uint32(bnV))|base.B2i32(uint32(bny) < uint32(asy)) != 0 {
		m0 = vV
		vU = vW
		goto aW
	}
	bnX = ass - asx
	if uint32(bnX) < uint32(eq) {
		goto MJ
	}
	asz = eq
MK:
	if uint32(asz) <= uint32(Ul) {
		m0 = vV
		vU = vW
		goto aW
	}
	cw7 = *(*int32)(unsafe.Add(a, uint32(d+bnV-3)))
	asA = asx + ast
	cw8 = *(*int32)(unsafe.Add(a, uint32(asA+Ul-3)))
	if cw7 != cw8 {
		m0 = vV
		vU = vW
		goto aW
	}
	bnY = asz + aX
	Gr = 0
	asB = 960
ML:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bnZ = Gr + aX
	if uint32(bnY-4) < uint32(bnZ) {
		goto hW
	}
	cw9 = *(*int32)(unsafe.Add(a, uint32(bnZ)))
	cxa = *(*int32)(unsafe.Add(a, uint32(Gr+asA)))
	if cw9 != cxa {
		goto hW
	}
	Gr = Gr + 4
	asB = asB + 540
	goto ML
MC:
	cw4 = *(*int32)(unsafe.Add(a, uint32(bnI)))
	ast = cw4
	goto MD
aX:
	hb = Gt
	vP = Gu
	vQ = Gv
	vR = Gw
	et = Gx
	vS = vS + 1
	goto ME
hX:
	Um = asu
	Gs = 0
MM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn2 = Gs + asv
	if uint32(bnM) <= uint32(bn2) {
		goto hY
	}
	cxd = int32(*(*uint8)(unsafe.Add(a, uint32(vT+bnN+Gs))))
	cxe = int32(*(*uint8)(unsafe.Add(a, uint32(bn2))))
	if cxd != cxe {
		goto hY
	}
	Um = Um + 135
	Gs = Gs + 1
	goto MM
MF:
	Gq = *(*int32)(unsafe.Add(a, uint32(c+vS<<2)))
	if base.B2i32(uint32(Gq) <= uint32(Uk-ass))|base.B2i32(uint32(Uk) < uint32(Gq)) != 0 {
		Gt = hb
		Gu = vP
		Gv = vQ
		Gw = vR
		Gx = et
		goto aX
	}
	bnK = ass + (Gq - Uk)
	if uint32(bnK) < uint32(eq) {
		goto MN
	}
	bnL = eq
MO:
	bnM = aX + bnL
	bnN = ast + (bnx + bmJ) - bnJ - Gq
	vT = 0
	asu = 936
MP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	asv = vT + aX
	if uint32(bnM-4) < uint32(asv) {
		goto hX
	}
	cw5 = *(*int32)(unsafe.Add(a, uint32(asv)))
	cw6 = *(*int32)(unsafe.Add(a, uint32(vT+bnN)))
	if cw5 != cw6 {
		goto hX
	}
	vT = vT + 4
	asu = asu + 540
	goto MP
MN:
	bnL = bnK
	goto MO
MG:
	bnP = bnO
	goto MH
MQ:
	asw = bn1
	bnQ = m1
	bnR = asy
	Ul = m1
	bnS = 0
	bnT = vV
	bnU = vW
	goto MI
MJ:
	asz = bnX
	goto MK
MR:
	m1 = Gr
	asC = asB
MS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn0 = m1 + aX
	if uint32(bnY) <= uint32(bn0) {
		goto hZ
	}
	cxb = int32(*(*uint8)(unsafe.Add(a, uint32(m1+asA))))
	cxc = int32(*(*uint8)(unsafe.Add(a, uint32(bn0))))
	if cxb != cxc {
		goto hZ
	}
	m1 = m1 + 1
	asC = asC + 135
	goto MS
hW:
	goto MR
MT:
	if uint32(m1) < 4 {
		m0 = vV
		vU = vW
		goto aW
	}
	bn1 = (base.I32_clz(asy)^31)*-30 + asC
	if uint32(bn1) <= uint32(asw) {
		m0 = vV
		vU = vW
		goto aW
	}
	goto MQ
hZ:
	goto MT
MU:
	Un = vT + Gs
	if uint32(Un) < 2 {
		Gt = hb
		Gu = vP
		Gv = vQ
		Gw = vR
		Gx = et
		goto aX
	}
	bn3 = Um + 39
	if uint32(bn3) <= uint32(hb) {
		Gt = hb
		Gu = vP
		Gv = vQ
		Gw = vR
		Gx = et
		goto aX
	}
	if vS != 0 {
		goto MV
	}
	asD = bn3
MW:
	if uint32(asD) <= uint32(hb) {
		Gt = hb
		Gu = vP
		Gv = vQ
		Gw = vR
		Gx = et
		goto aX
	}
	if uint32(et) < uint32(Un) {
		goto MX
	}
	bn4 = et
MY:
	Gt = asD
	Gu = Un
	Gv = Gq
	Gw = 0
	Gx = bn4
	goto aX
hY:
	goto MU
MV:
	asD = Um - int32(base.Ui32(int32(117264))>>(uint(vS&2)%32))&4
	goto MW
MX:
	bn4 = Un
	goto MY
Md:
	bn5 = vx + TW
	if uint32(bn5) < uint32(bX) {
		goto MZ
	}
	bn6 = bX
M0:
	m2 = arW
	an = bmw
	Uo = bmy
	Gy = vx
	bY = arX
	Up = bn6
	goto hS
MZ:
	bn6 = bn5
	goto M0
hT:
	hc = an + 15
	goto aV
Me:
	hc = int32(base.Ui32(int32(158663784))>>(uint(bob<<2)%32)) & 15
	goto aV
Mf:
	hc = int32(base.Ui32(int32(266017486))>>(uint(boc<<2)%32)) & 15
	goto aV
Mg:
	Ut = 1
	GA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bof = 2
	Uu = int32(int64(Gz-bod)+int64(Ut<<(uint(GA+bof)%32))) - 16
	asF = base.I32_clz(Uu) ^ 31 - Ut
	bog = int32(uint32(Uu)>>(uint(asF)%32)) & Ut
	boh = -1
	boi = asF - GA
	asG = int32(int64(Uu&int32(int64(boh<<(uint(GA)%32))^int64(boh))+boe)+int64((bog|boi<<(uint(Ut)%32)+65534)<<(uint(GA)%32))) | boi<<10
	boj = int32(uint32(Uu-(bog|bof)<<(uint(asF)%32)) >> (uint(GA) % 32))
	goto Mh
Mi:
	bok = 2
	bol = bY - bok
	bom = 1
	bon = base.I32_clz(bol) ^ 31 - bom
	m4 = bon<<(uint(bom)%32) + int32(uint32(bol)>>(uint(bon)%32)) + bok
	goto b3
Mj:
	boo = 22
	goto Mk
Ml:
	bop = vX - 6
	boq = 1
	bor = base.I32_clz(bop) ^ 31 - boq
	m5 = bor<<(uint(boq)%32) + int32(uint32(bop)>>(uint(bor)%32)) + 4
	goto db
Mm:
	bou = m5 << 3 & 64
	goto Mn
Mo:
	GB = Uv
	goto Mp
Mq:
	bow = Uv - an<<2
	if uint32(bow) < uint32(asI) {
		goto M1
	}
	asJ = bow
M2:
	if uint32(GB) < uint32(asJ) {
		goto M3
	}
	box = asJ
M4:
	Uw = box
	goto Mr
M1:
	asJ = asI
	goto M2
M3:
	box = GB
	goto M4
Ms:
	boy = Uw
	goto Mt
Mv:
	bk5 = Uv
	bk6 = 0
	arc = m2<<1 + TX + Gy
	g3 = g3 + 16
	goto zZ
Mw:
	boI = asL
	goto Mx
K4:
	boL = P + 17
	if uint32(boL) < uint32(bk3) {
		goto M5
	}
	boM = bk3
M6:
	hd = GC
	asO = asN
M7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(boM) <= uint32(hd) {
		P = hd
		u8 = asO
		goto c2
	}
	asP = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	asQ = 65535
	cxp = *(*int32)(unsafe.Add(a, uint32(d+hd&e)))
	Uy = int32(uint32(cxp*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(asP+hd&asQ)+uint32(_consts[7]))) = uint8(Uy)
	cxq = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	boN = 511
	boO = Uy & boN
	boP = F5 + boO<<1
	boQ = int32(*(*uint16)(unsafe.Add(a, uint32(boP))))
	boR = boQ & boN
	boS = 2
	boT = cxq + boO<<11 + boR<<(uint(boS)%32)
	boU = asP + Uy<<(uint(boS)%32)
	cxr = *(*int32)(unsafe.Add(a, uint32(boU)))
	boV = hd - cxr
	if uint32(asQ) <= uint32(boV) {
		goto M8
	}
	boW = boV
M9:
	*(*uint16)(unsafe.Add(a, uint32(boT))) = uint16(boW)
	boX = 1
	boY = asP + Uy<<(uint(boX)%32)
	cxs = int32(*(*uint16)(unsafe.Add(a, uint32(boY)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(boT)+2)) = uint16(cxs)
	*(*int32)(unsafe.Add(a, uint32(boU))) = hd
	cxt = boQ + boX
	*(*uint16)(unsafe.Add(a, uint32(boP))) = uint16(cxt)
	*(*uint16)(unsafe.Add(a, uint32(boY)+uint32(_consts[8]))) = uint16(boR)
	boZ = 4
	hd = hd + boZ
	asO = asO + boZ
	goto M7
M5:
	boM = boL
	goto M6
M8:
	boW = asQ
	goto M9
K5:
	bo1 = bo0
	goto K6
K8:
	bpb = asT
	goto K9
zP:
	asU = GE
	goto zQ
zR:
	UB = 64
	goto zS
dc:
	if uint32(J) < uint32(bZ) {
		goto Na
	}
	as4 = bZ
Nb:
	m7 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	UD = 0
	as5 = base.I32_wrap_i64(int64(uint64(c7B*-2064201331557805312) >> 44))
Nc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if UD != 16 {
		goto Nd
	}
	as6 = aD + hg
	bpv = as6 - 4
	cxL = *(*int32)(unsafe.Add(a, uint32(vY|int32(uint32(J)>>1)&12)))
	m8 = as0
	hh = as3
	hi = as1
	UE = 0
	v1 = as2 & 255
Ne:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if UE != 4 {
		goto Nf
	}
	*(*int32)(unsafe.Add(a, uint32(m7+cxL<<2))) = J
	if J&3|base.B2i32(uint32(hg) < 32) == 0 {
		goto Ng
	}
	bpG = m8
	bpH = hh
	bpI = hi
Nh:
	ath = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(bpm) < uint32(bZ) {
		goto Ni
	}
	bpJ = bZ
Nj:
	bpK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bpL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ati = bpG
	UF = bpH
	UG = bpI
	UH = 0
Nk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if UH != bpK {
		goto Nl
	}
	if 1061 <= uint32(UG) {
		goto Nm
	}
	brH = 1
	auc = vZ + brH
	Hd = J + brH
	if uint32(Hd) <= uint32(asV) {
		J = Hd
		vZ = auc
		goto c1
	}
	if uint32(asV+UB<<2) < uint32(Hd) {
		goto Nn
	}
	brL = J + 9
	if uint32(brL) < uint32(GE) {
		goto No
	}
	brM = GE
Np:
	np = Hd
	aue = auc
Nq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(brM) <= uint32(np) {
		J = np
		vZ = aue
		goto c1
	}
	c7I = *(*int64)(unsafe.Add(a, uint32(d+np&e)))
	auf = 2
	*(*int32)(unsafe.Add(a, uint32(m7+(base.I32_wrap_i64(int64(uint64(c7I*-2064201331557805312)>>44))+np&24)&1048575<<(uint(auf)%32)))) = np
	np = np + auf
	aue = aue + auf
	goto Nq
h0:
	as0 = bpu
	as1 = bpo
	as2 = asW
	as3 = 0
	goto dc
h1:
	bpu = 0
	goto h0
zU:
	bpm = J + UA
	hg = GD - J
	bpn = J & e
	aD = d + bpn
	asW = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	c7B = *(*int64)(unsafe.Add(a, uint32(aD)))
	bpo = 1060
	bpp = *(*int32)(unsafe.Add(a, uint32(c)))
	bpq = J - bpp
	if uint32(J) <= uint32(bpq) {
		goto h1
	}
	asX = d + bpq&e
	cxE = int32(*(*uint8)(unsafe.Add(a, uint32(asX))))
	if cxE != asW&255 {
		goto h1
	}
	bpr = aD + hg
	asY = 975
	GF = 0
Nr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bps = aD + GF
	if uint32(bpr-4) < uint32(bps) {
		goto h2
	}
	cxF = *(*int32)(unsafe.Add(a, uint32(bps)))
	cxG = *(*int32)(unsafe.Add(a, uint32(asX+GF)))
	if cxF != cxG {
		goto h2
	}
	asY = asY + 540
	GF = GF + 4
	goto Nr
Ns:
	UC = asY
	v0 = GF
Nt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	asZ = aD + v0
	if uint32(bpr) <= uint32(asZ) {
		goto h3
	}
	cxH = int32(*(*uint8)(unsafe.Add(a, uint32(asX+v0))))
	cxI = int32(*(*uint8)(unsafe.Add(a, uint32(asZ))))
	if cxH != cxI {
		goto h3
	}
	UC = UC + 135
	v0 = v0 + 1
	goto Nt
h2:
	goto Ns
Nu:
	bpt = 0
	if uint32(v0) < 4 {
		bpu = bpt
		goto h0
	}
	if uint32(UC) < 1061 {
		as0 = bpt
		as1 = bpo
		as2 = asW
		as3 = 0
		goto dc
	}
	cxJ = int32(*(*uint8)(unsafe.Add(a, uint32(asZ))))
	as0 = bpp
	as1 = UC
	as2 = cxJ
	as3 = v0
	goto dc
h3:
	goto Nu
Na:
	as4 = J
	goto Nb
Nd:
	*(*int32)(unsafe.Add(a, uint32(UD+vY))) = as5 & 1048575
	UD = UD + 4
	as5 = as5 + 8
	goto Nc
Nf:
	bpw = 2
	cxM = *(*int32)(unsafe.Add(a, uint32(vY+UE<<(uint(bpw)%32))))
	as7 = *(*int32)(unsafe.Add(a, uint32(m7+cxM<<(uint(bpw)%32))))
	as8 = d + as7&e
	cxN = int32(*(*uint8)(unsafe.Add(a, uint32(as8+hh))))
	if base.B2i32(v1 != cxN)|base.B2i32(as7 == J) != 0 {
		GH = m8
		GI = hh
		GJ = hi
		GK = v1
		goto aY
	}
	as9 = J - as7
	if uint32(as4) < uint32(as9) {
		GH = m8
		GI = hh
		GJ = hi
		GK = v1
		goto aY
	}
	GG = 0
	ata = 960
Nv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bpx = GG + aD
	if uint32(bpv) < uint32(bpx) {
		goto h4
	}
	cxO = *(*int32)(unsafe.Add(a, uint32(bpx)))
	cxP = *(*int32)(unsafe.Add(a, uint32(GG+as8)))
	if cxO != cxP {
		goto h4
	}
	GG = GG + 4
	ata = ata + 540
	goto Nv
aY:
	m8 = GH
	hh = GI
	hi = GJ
	UE = UE + 1
	v1 = GK
	goto Ne
Nw:
	v2 = GG
	atb = ata
Nx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	atc = v2 + aD
	if uint32(as6) <= uint32(atc) {
		goto h5
	}
	cxQ = int32(*(*uint8)(unsafe.Add(a, uint32(v2+as8))))
	cxR = int32(*(*uint8)(unsafe.Add(a, uint32(atc))))
	if cxQ != cxR {
		goto h5
	}
	v2 = v2 + 1
	atb = atb + 135
	goto Nx
h4:
	goto Nw
Ny:
	if uint32(v2) < 4 {
		GH = m8
		GI = hh
		GJ = hi
		GK = v1
		goto aY
	}
	bpy = (base.I32_clz(as9)^31)*-30 + atb
	if uint32(bpy) <= uint32(hi) {
		GH = m8
		GI = hh
		GJ = hi
		GK = v1
		goto aY
	}
	cxS = int32(*(*uint8)(unsafe.Add(a, uint32(atc))))
	GH = as9
	GI = v2
	GJ = bpy
	GK = cxS
	goto aY
h5:
	goto Ny
Ng:
	cxT = *(*int32)(unsafe.Add(a, uint32(f)+64))
	m9 = m8
	hj = hh
	hk = hi
	na = cxT
Nz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(na) <= uint32(J)) {
		*(*int32)(unsafe.Add(a, uint32(f)+64)) = J + 4
		bpG = m9
		bpH = hj
		bpI = hk
		goto Nh
	}
	cxU = int32(*(*uint8)(unsafe.Add(a, uint32(d+(na+32)&e))))
	bpz = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cxV = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cxW = *(*int32)(unsafe.Add(a, uint32(f)+76))
	cxX = int32(*(*uint8)(unsafe.Add(a, uint32(d+na&e))))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cxU + bpz*cxV + cxW*(cxX^-1) + 1
	bpA = bpz & 1073741823
	if 16777215 < uint32(bpA) {
		v3 = m9
		v4 = hj
		v5 = hk
		goto K
	}
	cxY = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bpB = cxY + bpA<<2
	atd = *(*int32)(unsafe.Add(a, uint32(bpB)))
	*(*int32)(unsafe.Add(a, uint32(bpB))) = na
	if base.B2i32(atd == -1)|base.B2i32(J != na) != 0 {
		v3 = m9
		v4 = hj
		v5 = hk
		goto K
	}
	ate = J - atd
	if uint32(as4) < uint32(ate) {
		v3 = m9
		v4 = hj
		v5 = hk
		goto K
	}
	bpC = d + atd&e
	GL = 0
	atf = 960
NA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bpD = GL + aD
	if uint32(bpv) < uint32(bpD) {
		goto h6
	}
	cxZ = *(*int32)(unsafe.Add(a, uint32(bpD)))
	cx0 = *(*int32)(unsafe.Add(a, uint32(GL+bpC)))
	if cxZ != cx0 {
		goto h6
	}
	GL = GL + 4
	atf = atf + 540
	goto NA
K:
	m9 = v3
	hj = v4
	hk = v5
	na = na + 4
	goto Nz
NB:
	nb = GL
	atg = atf
NC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bpE = nb + aD
	if uint32(as6) <= uint32(bpE) {
		goto h7
	}
	cx1 = int32(*(*uint8)(unsafe.Add(a, uint32(nb+bpC))))
	cx2 = int32(*(*uint8)(unsafe.Add(a, uint32(bpE))))
	if cx1 != cx2 {
		goto h7
	}
	nb = nb + 1
	atg = atg + 135
	goto NC
h6:
	goto NB
ND:
	if base.B2i32(uint32(nb) < 4)|base.B2i32(uint32(nb) <= uint32(hj)) != 0 {
		v3 = m9
		v4 = hj
		v5 = hk
		goto K
	}
	bpF = (base.I32_clz(ate)^31)*-30 + atg
	if uint32(bpF) <= uint32(hk) {
		v3 = m9
		v4 = hj
		v5 = hk
		goto K
	}
	v3 = ate
	v4 = nb
	v5 = bpF
	goto K
h7:
	goto ND
Ni:
	bpJ = bpm
	goto Nj
Nl:
	v6 = 2
	bpM = UH << (uint(v6) % 32)
	nc = *(*int32)(unsafe.Add(a, uint32(bph+bpM)))
	bpN = nc + 24
	UI = 1
	bpO = *(*int32)(unsafe.Add(a, uint32(nc)+20))
	bpP = bpN + UI<<(uint(bpO)%32)<<(uint(v6)%32)
	c7C = *(*int64)(unsafe.Add(a, uint32(aD)))
	bpQ = 64
	cx3 = *(*int32)(unsafe.Add(a, uint32(nc)+12))
	bpR = *(*int32)(unsafe.Add(a, uint32(nc)+16))
	bpS = base.I32_wrap_i64(int64(uint64(c7C&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bpQ-cx3))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bpQ-bpR)) % 64)))
	bpT = int32(*(*uint16)(unsafe.Add(a, uint32(bpP+bpS<<(uint(UI)%32)))))
	bpU = bpP + UI<<(uint(bpR)%32)<<(uint(UI)%32)
	cx4 = *(*int32)(unsafe.Add(a, uint32(bpN+int32(base.Ui32(int32(-1))>>(uint(32-bpO)%32))&bpS<<(uint(v6)%32))))
	cx5 = *(*int32)(unsafe.Add(a, uint32(bpM+bpg)))
	UJ = ath + bpJ - cx5
	atj = *(*int32)(unsafe.Add(a, uint32(nc)+8))
	cx6 = *(*int32)(unsafe.Add(a, uint32(nc)+4))
	bpV = bpU + cx6<<(uint(v6)%32)
	cx7 = *(*int32)(unsafe.Add(a, uint32(nc)))
	if cx7 != -558043680 {
		goto NE
	}
	atk = bpV
NF:
	eu = UF
	v7 = ati
	v8 = UF
	hl = UG
	v9 = 0
NG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v9 != 4 {
		goto NH
	}
	bp1 = 3
	if uint32(eu) <= uint32(bp1) {
		goto NI
	}
	bp2 = eu
NJ:
	bp3 = v7
	bp4 = v8
	atn = hl
	bp5 = base.B2i32(bpT == 65535)
	UL = bp2
	bp6 = bpU + cx4<<(uint(v6)%32) + bpT<<(uint(v6)%32)
NK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp7 = bpn + UL
	wb = bp5
	nd = bp6
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wb == 0 {
		goto NL
	}
	ati = bp3
	UF = bp4
	UG = atn
	UH = UH + 1
	goto Nk
NE:
	cx8 = *(*int32)(unsafe.Add(a, uint32(bpV)))
	atk = cx8
	goto NF
a0:
	eu = GO
	v7 = GP
	v8 = GQ
	hl = GR
	v9 = v9 + 1
	goto NG
h8:
	UM = atl
	GN = 0
NM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bqe = GN + atm
	if uint32(bpZ) <= uint32(bqe) {
		goto h9
	}
	cyh = int32(*(*uint8)(unsafe.Add(a, uint32(wa+bp0+GN))))
	cyi = int32(*(*uint8)(unsafe.Add(a, uint32(bqe))))
	if cyh != cyi {
		goto h9
	}
	UM = UM + 135
	GN = GN + 1
	goto NM
NH:
	UK = *(*int32)(unsafe.Add(a, uint32(c+v9<<2)))
	if base.B2i32(uint32(UK) <= uint32(UJ-atj))|base.B2i32(uint32(UJ) < uint32(UK)) != 0 {
		GO = eu
		GP = v7
		GQ = v8
		GR = hl
		goto a0
	}
	bpW = UJ - UK
	bpX = atj - bpW
	if uint32(bpX) < uint32(hg) {
		goto NN
	}
	bpY = hg
NO:
	bpZ = aD + bpY
	bp0 = bpW + atk
	wa = 0
	atl = 936
NP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	atm = wa + aD
	if uint32(bpZ-4) < uint32(atm) {
		goto h8
	}
	cx9 = *(*int32)(unsafe.Add(a, uint32(atm)))
	cya = *(*int32)(unsafe.Add(a, uint32(wa+bp0)))
	if cx9 != cya {
		goto h8
	}
	wa = wa + 4
	atl = atl + 540
	goto NP
NN:
	bpY = bpX
	goto NO
NI:
	bp2 = bp1
	goto NJ
NQ:
	bp3 = atp
	bp4 = ne
	atn = bqd
	bp5 = wd
	UL = ne
	bp6 = wc
	goto NK
NL:
	bp8 = *(*int32)(unsafe.Add(a, uint32(nd)))
	wc = nd + 4
	wd = bp8 & -2147483648
	ato = bp8 & 2147483647
	atp = UJ - ato
	if base.B2i32(uint32(e) < uint32(bp7))|base.B2i32(uint32(bpL) < uint32(atp)) != 0 {
		wb = wd
		nd = wc
		goto aZ
	}
	bp9 = atj - ato
	if uint32(bp9) < uint32(hg) {
		goto NR
	}
	atq = hg
NS:
	if uint32(atq) <= uint32(UL) {
		wb = wd
		nd = wc
		goto aZ
	}
	cyb = *(*int32)(unsafe.Add(a, uint32(d+bp7-3)))
	atr = ato + atk
	cyc = *(*int32)(unsafe.Add(a, uint32(atr+UL-3)))
	if cyb != cyc {
		wb = wd
		nd = wc
		goto aZ
	}
	bqa = aD + atq
	GM = 0
	ats = 960
NT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bqb = GM + aD
	if uint32(bqa-4) < uint32(bqb) {
		goto ia
	}
	cyd = *(*int32)(unsafe.Add(a, uint32(bqb)))
	cye = *(*int32)(unsafe.Add(a, uint32(GM+atr)))
	if cyd != cye {
		goto ia
	}
	GM = GM + 4
	ats = ats + 540
	goto NT
NR:
	atq = bp9
	goto NS
NU:
	ne = GM
	att = ats
NV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bqc = ne + aD
	if uint32(bqa) <= uint32(bqc) {
		goto ib
	}
	cyf = int32(*(*uint8)(unsafe.Add(a, uint32(ne+atr))))
	cyg = int32(*(*uint8)(unsafe.Add(a, uint32(bqc))))
	if cyf != cyg {
		goto ib
	}
	ne = ne + 1
	att = att + 135
	goto NV
ia:
	goto NU
NW:
	if uint32(ne) < 4 {
		wb = wd
		nd = wc
		goto aZ
	}
	bqd = (base.I32_clz(atp)^31)*-30 + att
	if uint32(bqd) <= uint32(atn) {
		wb = wd
		nd = wc
		goto aZ
	}
	goto NQ
ib:
	goto NW
NX:
	UN = wa + GN
	if uint32(UN) < 2 {
		GO = eu
		GP = v7
		GQ = v8
		GR = hl
		goto a0
	}
	bqf = UM + 39
	if uint32(bqf) <= uint32(hl) {
		GO = eu
		GP = v7
		GQ = v8
		GR = hl
		goto a0
	}
	if v9 != 0 {
		goto NY
	}
	atu = bqf
NZ:
	if uint32(atu) <= uint32(hl) {
		GO = eu
		GP = v7
		GQ = v8
		GR = hl
		goto a0
	}
	if uint32(eu) < uint32(UN) {
		goto N0
	}
	bqg = eu
N1:
	GO = bqg
	GP = UK
	GQ = UN
	GR = atu
	goto a0
h9:
	goto NX
NY:
	atu = UM - int32(base.Ui32(int32(117264))>>(uint(v9&2)%32))&4
	goto NZ
N0:
	bqg = UN
	goto N1
Nm:
	bqh = ati
	atv = UF
	bqi = UG
	we = J
	UO = J + (UA + bpi)
	atw = 0
	bqj = hg
	atx = vZ
N2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aty = 1
	aB = we + aty
	bqk = aB + UA
	bql = aB & e
	aE = d + bql
	bqm = atv - aty
	dc = bqj - aty
	if uint32(bqm) < uint32(dc) {
		goto N3
	}
	bqn = dc
N4:
	cyj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cyj < 5 {
		goto N5
	}
	GS = 0
N6:
	atz = int32(*(*uint8)(unsafe.Add(a, uint32(aE+GS))))
	c7D = *(*int64)(unsafe.Add(a, uint32(aE)))
	bqo = 1060
	bqp = *(*int32)(unsafe.Add(a, uint32(c)))
	bqq = aB - bqp
	if uint32(aB) <= uint32(bqq) {
		goto ic
	}
	atA = d + bqq&e
	cyk = int32(*(*uint8)(unsafe.Add(a, uint32(atA+GS))))
	if cyk != atz&255 {
		goto ic
	}
	bqr = aE + dc
	GT = 0
	atB = 975
N7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bqs = GT + aE
	if uint32(bqr-4) < uint32(bqs) {
		goto id
	}
	cyl = *(*int32)(unsafe.Add(a, uint32(bqs)))
	cym = *(*int32)(unsafe.Add(a, uint32(GT+atA)))
	if cyl != cym {
		goto id
	}
	GT = GT + 4
	atB = atB + 540
	goto N7
N8:
	cyX = base.B2i32(uint32(U0+bpj) < uint32(bo))
	if uint32(U0+bpj) < uint32(bo) {
		goto ie
	}
	brg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo == brg {
		Ha = 0
		goto ig
	}
	brh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if brh == bo {
		hr = 1
		goto a1
	}
	bri = bo + 3
	brj = bri - brg
	if uint32(brj) <= 6 {
		goto N9
	}
	brk = bri - brh
	if uint32(brk) <= 6 {
		goto Oa
	}
	cyY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cyY == bo {
		hr = 2
		goto a1
	}
	cyZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bo != cyZ {
		goto ie
	}
	hr = 3
a1:
	if base.B2i32(hr == 0)|cyX != 0 {
		Ha = hr
		goto ig
	}
	cy0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cy0
	c7F = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c7F
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	Ha = hr
ig:
	*(*int32)(unsafe.Add(a, uint32(hf)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(hf))) = b1
	brl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	brm = brl + 16
	if uint32(brm) <= uint32(Ha) {
		goto Ob
	}
	at8 = Ha
	brr = 0
Oc:
	*(*int32)(unsafe.Add(a, uint32(hf)+8)) = brr
	*(*uint16)(unsafe.Add(a, uint32(hf)+14)) = uint16(at8)
	cy1 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cy1 + b1
	if uint32(b1) <= 5 {
		nm = b1
		goto b4
	}
	if uint32(b1) <= 129 {
		goto Od
	}
	if uint32(b1) <= 2113 {
		nm = base.I32_clz(b1-66) ^ 31 + 10
		goto b4
	}
	if uint32(b1) < 6210 {
		nm = 21
		goto b4
	}
	if uint32(b1) < 22594 {
		goto Oe
	}
	brw = 23
Of:
	nm = brw
b4:
	if uint32(b0) <= 9 {
		nn = b0 - 2
		goto dd
	}
	if uint32(b0) <= 133 {
		goto Og
	}
	if 2117 < uint32(b0) {
		nn = 23
		goto dd
	}
	nn = base.I32_clz(b0-70) ^ 31 + 12
dd:
	if at8&1023|base.B2i32(7 < uint32(nm&65535))|base.B2i32(15 < uint32(nn&65535)) == 0 {
		goto Oh
	}
	brA = 65528
	at9 = 3
	brB = int32(uint32(nm&brA)>>(uint(at9)%32))*at9 + int32(uint32(nn&brA)>>(uint(at9)%32))
	brC = brB<<6 + int32(base.Ui32(int32(5377344))>>(uint(brB<<1)%32))&192 - -64
Oi:
	cy2 = brC | (nn&7 | nm<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(hf)+12)) = uint16(cy2)
	U3 = b0 + G9
	if uint32(U3) < uint32(asU) {
		goto Oj
	}
	Hc = asU
Ok:
	brD = 2
	aua = G9 + brD
	if uint32(bo) < uint32(int32(uint32(b0)>>(uint(brD)%32))) {
		goto Ol
	}
	U4 = aua
Om:
	if uint32(Hc) < uint32(U4) {
		goto On
	}
	brG = Hc
Oo:
	wu = U4
Op:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if brG == wu {
		goto Oq
	}
	c7G = *(*int64)(unsafe.Add(a, uint32(d+wu&e)))
	*(*int32)(unsafe.Add(a, uint32(m7+(base.I32_wrap_i64(int64(uint64(c7G*-2064201331557805312)>>44))+wu&24)&1048575<<2))) = wu
	wu = wu + 1
	goto Op
N3:
	bqn = bqm
	goto N4
N5:
	GS = bqn
	goto N6
de:
	if uint32(aB) < uint32(bZ) {
		goto Or
	}
	atH = bZ
Os:
	if uint32(bqk) < uint32(bZ) {
		goto Ot
	}
	UQ = bZ
Ou:
	UR = 0
	atI = base.I32_wrap_i64(int64(uint64(c7D*-2064201331557805312) >> 44))
Ov:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if UR != 16 {
		goto Ow
	}
	atJ = aE + dc
	bqt = atJ - 4
	cyq = *(*int32)(unsafe.Add(a, uint32(vY|int32(uint32(aB)>>1)&12)))
	hm = atD
	hn = atE
	nf = atG
	US = 0
	wg = atF & 255
Ox:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if US != 4 {
		goto Oy
	}
	*(*int32)(unsafe.Add(a, uint32(m7+cyq<<2))) = aB
	if aB&3|base.B2i32(uint32(dc) < 32) == 0 {
		goto Oz
	}
	bqE = hm
	bqF = hn
	bqG = nf
OA:
	if uint32(UO) < uint32(bZ) {
		goto OB
	}
	bqH = bZ
OC:
	wl = bqE
	UT = bqF
	G1 = bqG
	UU = 0
OD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if UU != bpK {
		goto OE
	}
	if uint32(UT) < uint32(bqi+175) {
		goto OF
	}
	at6 = atx + 1
	if 2 < uint32(atw) {
		b0 = wl
		G9 = aB
		bo = G1
		U0 = UQ
		b1 = at6
		goto ih
	}
	brf = 1
	if uint32(we+9) < uint32(GD) {
		bqh = G1
		atv = wl
		bqi = UT
		we = aB
		UO = UO + brf
		atw = atw + brf
		bqj = dc
		atx = at6
		goto N2
	}
	b0 = wl
	G9 = aB
	bo = G1
	U0 = UQ
	b1 = at6
ih:
	goto N8
ic:
	atD = GS
	atE = bqo
	atF = atz
	atG = 0
	goto de
OG:
	wf = GT
	UP = atB
OH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	atC = wf + aE
	if uint32(bqr) <= uint32(atC) {
		goto ii
	}
	cyn = int32(*(*uint8)(unsafe.Add(a, uint32(wf+atA))))
	cyo = int32(*(*uint8)(unsafe.Add(a, uint32(atC))))
	if cyn != cyo {
		goto ii
	}
	wf = wf + 1
	UP = UP + 135
	goto OH
id:
	goto OG
OI:
	if base.B2i32(uint32(wf) < 4)|base.B2i32(uint32(UP) < 1061) != 0 {
		atD = GS
		atE = bqo
		atF = atz
		atG = 0
		goto de
	}
	cyp = int32(*(*uint8)(unsafe.Add(a, uint32(atC))))
	atD = wf
	atE = UP
	atF = cyp
	atG = bqp
	goto de
ii:
	goto OI
Or:
	atH = aB
	goto Os
Ot:
	UQ = bqk
	goto Ou
Ow:
	*(*int32)(unsafe.Add(a, uint32(UR+vY))) = atI & 1048575
	UR = UR + 4
	atI = atI + 8
	goto Ov
Oy:
	bqu = 2
	cyr = *(*int32)(unsafe.Add(a, uint32(vY+US<<(uint(bqu)%32))))
	atK = *(*int32)(unsafe.Add(a, uint32(m7+cyr<<(uint(bqu)%32))))
	atL = d + atK&e
	cys = int32(*(*uint8)(unsafe.Add(a, uint32(atL+hm))))
	if base.B2i32(wg != cys)|base.B2i32(atK == aB) != 0 {
		GV = hm
		GW = hn
		GX = nf
		GY = wg
		goto a2
	}
	atM = aB - atK
	if uint32(atH) < uint32(atM) {
		GV = hm
		GW = hn
		GX = nf
		GY = wg
		goto a2
	}
	GU = 0
	atN = 960
OJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bqv = GU + aE
	if uint32(bqt) < uint32(bqv) {
		goto ij
	}
	cyt = *(*int32)(unsafe.Add(a, uint32(bqv)))
	cyu = *(*int32)(unsafe.Add(a, uint32(GU+atL)))
	if cyt != cyu {
		goto ij
	}
	GU = GU + 4
	atN = atN + 540
	goto OJ
a2:
	hm = GV
	hn = GW
	nf = GX
	US = US + 1
	wg = GY
	goto Ox
OK:
	wh = GU
	atO = atN
OL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	atP = wh + aE
	if uint32(atJ) <= uint32(atP) {
		goto ik
	}
	cyv = int32(*(*uint8)(unsafe.Add(a, uint32(wh+atL))))
	cyw = int32(*(*uint8)(unsafe.Add(a, uint32(atP))))
	if cyv != cyw {
		goto ik
	}
	wh = wh + 1
	atO = atO + 135
	goto OL
ij:
	goto OK
OM:
	if uint32(wh) < 4 {
		GV = hm
		GW = hn
		GX = nf
		GY = wg
		goto a2
	}
	bqw = (base.I32_clz(atM)^31)*-30 + atO
	if uint32(bqw) <= uint32(hn) {
		GV = hm
		GW = hn
		GX = nf
		GY = wg
		goto a2
	}
	cyx = int32(*(*uint8)(unsafe.Add(a, uint32(atP))))
	GV = wh
	GW = bqw
	GX = atM
	GY = cyx
	goto a2
ik:
	goto OM
Oz:
	cyy = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ho = hm
	hp = hn
	ng = nf
	nh = cyy
ON:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(nh) <= uint32(aB)) {
		*(*int32)(unsafe.Add(a, uint32(f)+64)) = we + 5
		bqE = ho
		bqF = hp
		bqG = ng
		goto OA
	}
	cyz = int32(*(*uint8)(unsafe.Add(a, uint32(d+(nh+32)&e))))
	bqx = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cyA = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cyB = *(*int32)(unsafe.Add(a, uint32(f)+76))
	cyC = int32(*(*uint8)(unsafe.Add(a, uint32(d+nh&e))))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cyz + bqx*cyA + cyB*(cyC^-1) + 1
	bqy = bqx & 1073741823
	if 16777215 < uint32(bqy) {
		wi = ho
		wj = hp
		wk = ng
		goto L
	}
	cyD = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bqz = cyD + bqy<<2
	atQ = *(*int32)(unsafe.Add(a, uint32(bqz)))
	*(*int32)(unsafe.Add(a, uint32(bqz))) = nh
	if base.B2i32(atQ == -1)|base.B2i32(aB != nh) != 0 {
		wi = ho
		wj = hp
		wk = ng
		goto L
	}
	atR = aB - atQ
	if uint32(atH) < uint32(atR) {
		wi = ho
		wj = hp
		wk = ng
		goto L
	}
	bqA = d + atQ&e
	GZ = 0
	atS = 960
OO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bqB = GZ + aE
	if uint32(bqt) < uint32(bqB) {
		goto il
	}
	cyE = *(*int32)(unsafe.Add(a, uint32(bqB)))
	cyF = *(*int32)(unsafe.Add(a, uint32(GZ+bqA)))
	if cyE != cyF {
		goto il
	}
	GZ = GZ + 4
	atS = atS + 540
	goto OO
L:
	ho = wi
	hp = wj
	ng = wk
	nh = nh + 4
	goto ON
OP:
	ni = GZ
	atT = atS
OQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bqC = ni + aE
	if uint32(atJ) <= uint32(bqC) {
		goto im
	}
	cyG = int32(*(*uint8)(unsafe.Add(a, uint32(ni+bqA))))
	cyH = int32(*(*uint8)(unsafe.Add(a, uint32(bqC))))
	if cyG != cyH {
		goto im
	}
	ni = ni + 1
	atT = atT + 135
	goto OQ
il:
	goto OP
OR:
	if base.B2i32(uint32(ni) < 4)|base.B2i32(uint32(ni) <= uint32(ho)) != 0 {
		wi = ho
		wj = hp
		wk = ng
		goto L
	}
	bqD = (base.I32_clz(atR)^31)*-30 + atT
	if uint32(bqD) <= uint32(hp) {
		wi = ho
		wj = hp
		wk = ng
		goto L
	}
	wi = ni
	wj = bqD
	wk = atR
	goto L
im:
	goto OR
OB:
	bqH = UO
	goto OC
OE:
	wm = 2
	bqI = UU << (uint(wm) % 32)
	nj = *(*int32)(unsafe.Add(a, uint32(bph+bqI)))
	bqJ = nj + 24
	UV = 1
	bqK = *(*int32)(unsafe.Add(a, uint32(nj)+20))
	bqL = bqJ + UV<<(uint(bqK)%32)<<(uint(wm)%32)
	c7E = *(*int64)(unsafe.Add(a, uint32(aE)))
	bqM = 64
	cyI = *(*int32)(unsafe.Add(a, uint32(nj)+12))
	bqN = *(*int32)(unsafe.Add(a, uint32(nj)+16))
	bqO = base.I32_wrap_i64(int64(uint64(c7E&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bqM-cyI))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bqM-bqN)) % 64)))
	bqP = int32(*(*uint16)(unsafe.Add(a, uint32(bqL+bqO<<(uint(UV)%32)))))
	bqQ = bqL + UV<<(uint(bqN)%32)<<(uint(UV)%32)
	cyJ = *(*int32)(unsafe.Add(a, uint32(bqJ+int32(base.Ui32(int32(-1))>>(uint(32-bqK)%32))&bqO<<(uint(wm)%32))))
	cyK = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	bqR = bqQ + cyK<<(uint(wm)%32)
	bqS = *(*int32)(unsafe.Add(a, uint32(bqI+bpg)))
	UW = UQ + ath - bqS
	atU = *(*int32)(unsafe.Add(a, uint32(nj)+8))
	cyL = *(*int32)(unsafe.Add(a, uint32(nj)))
	if cyL != -558043680 {
		goto OS
	}
	atV = bqR
OT:
	wn = wl
	hq = UT
	wo = G1
	ev = wl
	wp = 0
OU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wp != 4 {
		goto OV
	}
	bqX = 3
	if uint32(ev) <= uint32(bqX) {
		goto OW
	}
	bqY = ev
OX:
	bqZ = wn
	atY = hq
	bq0 = wo
	bq1 = base.B2i32(bqP == 65535)
	UX = bqY
	bq2 = bqQ + cyJ<<(uint(wm)%32) + bqP<<(uint(wm)%32)
OY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq3 = UX + bql
	wr = bq1
	nk = bq2
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wr == 0 {
		goto OZ
	}
	wl = bqZ
	UT = atY
	G1 = bq0
	UU = UU + 1
	goto OD
OS:
	cyM = *(*int32)(unsafe.Add(a, uint32(bqR)))
	atV = cyM
	goto OT
a4:
	wn = G5
	hq = G6
	wo = G7
	ev = G8
	wp = wp + 1
	goto OU
in:
	UY = atW
	G4 = 0
O0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bra = G4 + atX
	if uint32(bqV) <= uint32(bra) {
		goto io
	}
	cyV = int32(*(*uint8)(unsafe.Add(a, uint32(G4+(wq+bqW)))))
	cyW = int32(*(*uint8)(unsafe.Add(a, uint32(bra))))
	if cyV != cyW {
		goto io
	}
	UY = UY + 135
	G4 = G4 + 1
	goto O0
OV:
	G2 = *(*int32)(unsafe.Add(a, uint32(c+wp<<2)))
	if base.B2i32(uint32(G2) <= uint32(UW-atU))|base.B2i32(uint32(UW) < uint32(G2)) != 0 {
		G5 = wn
		G6 = hq
		G7 = wo
		G8 = ev
		goto a4
	}
	bqT = atU + (G2 - UW)
	if uint32(bqT) < uint32(dc) {
		goto O1
	}
	bqU = dc
O2:
	bqV = aE + bqU
	bqW = atV + ath + bqH - bqS - G2
	wq = 0
	atW = 936
O3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	atX = wq + aE
	if uint32(bqV-4) < uint32(atX) {
		goto in
	}
	cyN = *(*int32)(unsafe.Add(a, uint32(atX)))
	cyO = *(*int32)(unsafe.Add(a, uint32(wq+bqW)))
	if cyN != cyO {
		goto in
	}
	wq = wq + 4
	atW = atW + 540
	goto O3
O1:
	bqU = bqT
	goto O2
OW:
	bqY = bqX
	goto OX
O4:
	bqZ = nl
	atY = bq9
	bq0 = at0
	bq1 = wt
	UX = nl
	bq2 = ws
	goto OY
OZ:
	bq4 = *(*int32)(unsafe.Add(a, uint32(nk)))
	ws = nk + 4
	wt = bq4 & -2147483648
	atZ = bq4 & 2147483647
	at0 = UW - atZ
	if base.B2i32(uint32(e) < uint32(bq3))|base.B2i32(uint32(bpL) < uint32(at0)) != 0 {
		wr = wt
		nk = ws
		goto a3
	}
	bq5 = atU - atZ
	if uint32(bq5) < uint32(dc) {
		goto O5
	}
	at1 = dc
O6:
	if uint32(at1) <= uint32(UX) {
		wr = wt
		nk = ws
		goto a3
	}
	cyP = *(*int32)(unsafe.Add(a, uint32(d+bq3-3)))
	at2 = atZ + atV
	cyQ = *(*int32)(unsafe.Add(a, uint32(at2+UX-3)))
	if cyP != cyQ {
		wr = wt
		nk = ws
		goto a3
	}
	bq6 = at1 + aE
	G3 = 0
	at3 = 960
O7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq7 = G3 + aE
	if uint32(bq6-4) < uint32(bq7) {
		goto ip
	}
	cyR = *(*int32)(unsafe.Add(a, uint32(bq7)))
	cyS = *(*int32)(unsafe.Add(a, uint32(G3+at2)))
	if cyR != cyS {
		goto ip
	}
	G3 = G3 + 4
	at3 = at3 + 540
	goto O7
O5:
	at1 = bq5
	goto O6
O8:
	nl = G3
	at4 = at3
O9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq8 = nl + aE
	if uint32(bq6) <= uint32(bq8) {
		goto iq
	}
	cyT = int32(*(*uint8)(unsafe.Add(a, uint32(nl+at2))))
	cyU = int32(*(*uint8)(unsafe.Add(a, uint32(bq8))))
	if cyT != cyU {
		goto iq
	}
	nl = nl + 1
	at4 = at4 + 135
	goto O9
ip:
	goto O8
Pa:
	if uint32(nl) < 4 {
		wr = wt
		nk = ws
		goto a3
	}
	bq9 = (base.I32_clz(at0)^31)*-30 + at4
	if uint32(bq9) <= uint32(atY) {
		wr = wt
		nk = ws
		goto a3
	}
	goto O4
iq:
	goto Pa
Pb:
	UZ = wq + G4
	if uint32(UZ) < 2 {
		G5 = wn
		G6 = hq
		G7 = wo
		G8 = ev
		goto a4
	}
	brb = UY + 39
	if uint32(brb) <= uint32(hq) {
		G5 = wn
		G6 = hq
		G7 = wo
		G8 = ev
		goto a4
	}
	if wp != 0 {
		goto Pc
	}
	at5 = brb
Pd:
	if uint32(at5) <= uint32(hq) {
		G5 = wn
		G6 = hq
		G7 = wo
		G8 = ev
		goto a4
	}
	if uint32(ev) < uint32(UZ) {
		goto Pe
	}
	brc = ev
Pf:
	G5 = UZ
	G6 = at5
	G7 = G2
	G8 = brc
	goto a4
io:
	goto Pb
Pc:
	at5 = UY - int32(base.Ui32(int32(117264))>>(uint(wp&2)%32))&4
	goto Pd
Pe:
	brc = UZ
	goto Pf
OF:
	brd = we + UA
	if uint32(brd) < uint32(bZ) {
		goto Pg
	}
	bre = bZ
Ph:
	b0 = atv
	G9 = we
	bo = bqh
	U0 = bre
	b1 = atx
	goto ih
Pg:
	bre = brd
	goto Ph
ie:
	hr = bo + 15
	goto a1
N9:
	hr = int32(base.Ui32(int32(158663784))>>(uint(brj<<2)%32)) & 15
	goto a1
Oa:
	hr = int32(base.Ui32(int32(266017486))>>(uint(brk<<2)%32)) & 15
	goto a1
Ob:
	U1 = 1
	Hb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	brn = 2
	U2 = int32(int64(Ha-brl)+int64(U1<<(uint(Hb+brn)%32))) - 16
	at7 = base.I32_clz(U2) ^ 31 - U1
	bro = int32(uint32(U2)>>(uint(at7)%32)) & U1
	brp = -1
	brq = at7 - Hb
	at8 = int32(int64(U2&int32(int64(brp<<(uint(Hb)%32))^int64(brp))+brm)+int64((bro|brq<<(uint(U1)%32)+65534)<<(uint(Hb)%32))) | brq<<10
	brr = int32(uint32(U2-(bro|brn)<<(uint(at7)%32)) >> (uint(Hb) % 32))
	goto Oc
Od:
	brs = 2
	brt = b1 - brs
	bru = 1
	brv = base.I32_clz(brt) ^ 31 - bru
	nm = brv<<(uint(bru)%32) + int32(uint32(brt)>>(uint(brv)%32)) + brs
	goto b4
Oe:
	brw = 22
	goto Of
Og:
	brx = b0 - 6
	bry = 1
	brz = base.I32_clz(brx) ^ 31 - bry
	nn = brz<<(uint(bry)%32) + int32(uint32(brx)>>(uint(brz)%32)) + 4
	goto dd
Oh:
	brC = nn << 3 & 64
	goto Oi
Oj:
	Hc = U3
	goto Ok
Ol:
	brE = U3 - bo<<2
	if uint32(brE) < uint32(aua) {
		goto Pi
	}
	aub = brE
Pj:
	if uint32(Hc) < uint32(aub) {
		goto Pk
	}
	brF = aub
Pl:
	U4 = brF
	goto Om
Pi:
	aub = aua
	goto Pj
Pk:
	brF = Hc
	goto Pl
On:
	brG = U4
	goto Oo
Oq:
	bpk = U3
	hf = hf + 16
	bpl = 0
	asV = b0<<1 + UB + G9
	goto zT
Nn:
	brI = J + 17
	if uint32(brI) < uint32(GE) {
		goto Pm
	}
	brJ = GE
Pn:
	no = Hd
	aud = auc
Po:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(brJ) <= uint32(no) {
		J = no
		vZ = aud
		goto c1
	}
	c7H = *(*int64)(unsafe.Add(a, uint32(d+no&e)))
	*(*int32)(unsafe.Add(a, uint32(m7+(base.I32_wrap_i64(int64(uint64(c7H*-2064201331557805312)>>44))+no&24)&1048575<<2))) = no
	brK = 4
	no = no + brK
	aud = aud + brK
	goto Po
Pm:
	brJ = brI
	goto Pn
No:
	brM = brL
	goto Np
zJ:
	U5 = 64
	goto zK
zL:
	auh = Hf
	goto zM
zO:
	br4 = H + U6
	if uint32(br4) < uint32(b2) {
		goto Pp
	}
	auj = b2
Pq:
	if uint32(H) < uint32(b2) {
		goto Pr
	}
	U7 = b2
Ps:
	Hg = *(*int32)(unsafe.Add(a, uint32(f)+84))
	Hh = H & e
	aY = d + Hh
	ceR = *(*int64)(unsafe.Add(a, uint32(aY)))
	Op = *(*int64)(unsafe.Add(a, uint32(f)+56))
	br5 = base.I32_wrap_i64(int64(uint64(ceR*Op) >> 49))
	cy6 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	br6 = Hg + br5<<(uint(cy6)%32)<<2
	cy7 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cy7 == 0 {
		goto Pt
	}
	auk = 0
	if H == auk {
		goto Pu
	}
	br8 = 1
	br9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(H-br8)&e))))
	if H == br8 {
		aul = auk
		U8 = br9
		goto ir
	}
	cy8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(H-2)&e))))
	aul = cy8
	U8 = br9
ir:
	cy9 = int32(*(*uint8)(unsafe.Add(a, uint32(aul+br0))))
	cza = int32(*(*uint8)(unsafe.Add(a, uint32(U8+D))))
	czb = int32(*(*uint8)(unsafe.Add(a, uint32(br1+(cy9|cza)))))
	bsa = U8
	aum = czb
Pv:
	Hi = *(*int32)(unsafe.Add(a, uint32(brZ+aum<<2)))
	bsb = base.I32_wrap_i64(ceR)
	Hj = *(*int32)(unsafe.Add(a, uint32(f)+80))
	U9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ht = He - H
	Va = aY + ht
	aun = Va - 4
	czc = *(*int32)(unsafe.Add(a, uint32(f)+72))
	Vb = 0
	ew = Vb
	ex = Vb
	cH = 1060
	nq = Vb
	b3 = Vb
Pw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if czc == nq {
		goto is
	}
	auo = *(*int32)(unsafe.Add(a, uint32(c+nq<<2)))
	if uint32(U7) < uint32(auo) {
		hv = ew
		hw = ex
		hx = cH
		hy = b3
		goto k
	}
	bsc = H - auo
	if uint32(H) <= uint32(bsc) {
		hv = ew
		hw = ex
		hx = cH
		hy = b3
		goto k
	}
	bsd = b3 + Hh
	if uint32(e) < uint32(bsd) {
		goto is
	}
	bse = bsc & e
	bsf = bse + b3
	if uint32(e) < uint32(bsf) {
		hv = ew
		hw = ex
		hx = cH
		hy = b3
		goto k
	}
	czd = int32(*(*uint8)(unsafe.Add(a, uint32(bsd+d))))
	cze = int32(*(*uint8)(unsafe.Add(a, uint32(bsf+d))))
	if czd != cze {
		hv = ew
		hw = ex
		hx = cH
		hy = b3
		goto k
	}
	bsg = bse + d
	Hk = 0
	aup = 936
Px:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bsh = Hk + aY
	if uint32(aun) < uint32(bsh) {
		goto it
	}
	czf = *(*int32)(unsafe.Add(a, uint32(bsh)))
	czg = *(*int32)(unsafe.Add(a, uint32(Hk+bsg)))
	if czf != czg {
		goto it
	}
	Hk = Hk + 4
	aup = aup + 540
	goto Px
Pp:
	auj = br4
	goto Pq
Pr:
	U7 = H
	goto Ps
Pt:
	br7 = 0
	bsa = br7
	aum = br7
	goto Pv
Pu:
	aul = auk
	U8 = 0
	goto ir
Py:
	bsm = Hj + br5<<1
	Hl = int32(*(*uint16)(unsafe.Add(a, uint32(bsm))))
	bsn = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bso = Hl - bsn
	if uint32(bso) <= uint32(Hl) {
		goto Pz
	}
	bsp = 0
PA:
	bsq = 3
	if uint32(b3) <= uint32(bsq) {
		goto PB
	}
	bsr = b3
PC:
	bss = *(*int32)(unsafe.Add(a, uint32(f)+64))
	Vd = ew
	Ve = ex
	Vf = cH
	bst = Hl
	aur = bsr
PD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bsu = Hh + aur
	wy = bst
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(wy) <= uint32(bsp) {
		goto iu
	}
	wz = wy - 1
	bsv = *(*int32)(unsafe.Add(a, uint32(br6+bss&wz<<2)))
	aus = H - bsv
	if base.B2i32(uint32(e) < uint32(bsu))|base.B2i32(uint32(U7) < uint32(aus)) != 0 {
		goto iu
	}
	bsw = bsv & e
	bsx = bsw + aur
	if uint32(e) < uint32(bsx) {
		wy = wz
		goto b5
	}
	czj = *(*int32)(unsafe.Add(a, uint32(d+bsu-3)))
	czk = *(*int32)(unsafe.Add(a, uint32(bsx+d-3)))
	if czj != czk {
		wy = wz
		goto b5
	}
	aut = bsw + d
	czl = *(*int32)(unsafe.Add(a, uint32(aut)))
	if czl != bsb {
		wy = wz
		goto b5
	}
	bsy = 4
	auu = bsy
	Vg = 0
	auv = 1500
PE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bsz = Vg + (Hh + (d + 4))
	if uint32(aun) < uint32(bsz) {
		goto iv
	}
	czm = *(*int32)(unsafe.Add(a, uint32(bsz)))
	czn = *(*int32)(unsafe.Add(a, uint32(Vg+(aut+bsy))))
	if czm != czn {
		goto iv
	}
	bsA = 4
	auu = auu + bsA
	Vg = Vg + bsA
	auv = auv + 540
	goto PE
is:
	goto Py
k:
	ew = hv
	ex = hw
	cH = hx
	nq = nq + 1
	b3 = hy
	goto Pw
PF:
	hu = Hk
	Vc = aup
PG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bsi = hu + aY
	if uint32(Va) <= uint32(bsi) {
		goto iw
	}
	czh = int32(*(*uint8)(unsafe.Add(a, uint32(hu+bsg))))
	czi = int32(*(*uint8)(unsafe.Add(a, uint32(bsi))))
	if czh != czi {
		goto iw
	}
	hu = hu + 1
	Vc = Vc + 135
	goto PG
it:
	goto PF
PH:
	bsj = 2
	if (base.B2i32(hu != bsj)|base.B2i32(1 < uint32(nq)))&base.B2i32(uint32(hu) <= uint32(bsj)) != 0 {
		hv = ew
		hw = ex
		hx = cH
		hy = b3
		goto k
	}
	bsk = Vc + 39
	if uint32(bsk) <= uint32(cH) {
		hv = ew
		hw = ex
		hx = cH
		hy = b3
		goto k
	}
	bsl = 14
	if nq != 0 {
		goto PI
	}
	auq = bsk
PJ:
	if uint32(auq) <= uint32(cH) {
		hv = ew
		hw = ex
		hx = cH
		hy = b3
		goto k
	}
	hv = hu
	hw = auo
	hx = auq
	hy = hu
	goto k
iw:
	goto PH
PI:
	auq = Vc - int32(base.Ui32(int32(117264))>>(uint(nq&bsl)%32))&bsl
	goto PJ
Pz:
	bsp = bso
	goto PA
PB:
	bsr = bsq
	goto PC
PK:
	Vd = wA
	Ve = aus
	Vf = bv4
	bst = wz
	aur = wA
	goto PD
ix:
	bv4 = (base.I32_clz(aus)^31)*-30 + auw
	if uint32(bv4) <= uint32(Vf) {
		wy = wz
		goto b5
	}
	goto PK
iu:
	czq = Hl + 1
	*(*uint16)(unsafe.Add(a, uint32(bsm))) = uint16(czq)
	*(*int32)(unsafe.Add(a, uint32(br6+Hl&bss<<2))) = H
	aux = 0
	if Vf != 1060 {
		Vj = Vd
		Vk = Ve
		Vl = aux
		Vm = Vf
		goto df
	}
	bsC = 1060
	Vh = *(*int32)(unsafe.Add(a, uint32(f)+76))
	bsD = *(*int32)(unsafe.Add(a, uint32(Vh)+24))
	bsE = *(*int32)(unsafe.Add(a, uint32(Vh)+20))
	if uint32(bsD) < uint32(int32(uint32(bsE)>>7)) {
		Vj = Vd
		Vk = Ve
		Vl = aux
		Vm = bsC
		goto df
	}
	czr = *(*int32)(unsafe.Add(a, uint32(Hi)+28))
	nr = Vd
	ns = Ve
	nt = aux
	hz = bsC
	nu = bsD
	Vi = int32(uint32(bsb*506832829)>>17) & 32766
	auy = 0
	bsF = bsE
PL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if auy == 2 {
		Vj = nr
		Vk = ns
		Vl = nt
		Vm = hz
		goto df
	}
	bsG = bsF + 1
	*(*int32)(unsafe.Add(a, uint32(Vh)+20)) = bsG
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(Vi+czr))))
	if base.B2i32(ey == 0)|base.B2i32(uint32(ht) < uint32(ey)) != 0 {
		wB = nr
		wC = ns
		wD = nt
		wE = hz
		wF = nu
		goto M
	}
	auz = *(*int32)(unsafe.Add(a, uint32(Hi)))
	czs = *(*int32)(unsafe.Add(a, uint32(auz)+164))
	bsH = ey << 2
	czt = *(*int32)(unsafe.Add(a, uint32(auz+bsH)+32))
	czu = *(*int32)(unsafe.Add(a, uint32(Hi)+24))
	bsI = int32(*(*uint16)(unsafe.Add(a, uint32(czu+Vi<<1))))
	auA = czs + czt + bsI*ey
	bsJ = auA + ey
	bsK = 0
	Hm = bsK
	auB = -960
	auC = ey * 6
	auD = bsK - bsH
PM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bsL = Hm + auA
	if uint32(bsJ-4) < uint32(bsL) {
		goto iy
	}
	czv = *(*int32)(unsafe.Add(a, uint32(bsL)))
	czw = *(*int32)(unsafe.Add(a, uint32(Hm+aY)))
	if czv != czw {
		goto iy
	}
	Hm = Hm + 4
	auB = auB - 540
	auC = auC - 24
	auD = auD + 16
	goto PM
PN:
	wA = auu
	auw = auv
PO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bsB = wA + aY
	if uint32(Va) <= uint32(bsB) {
		goto ix
	}
	czo = int32(*(*uint8)(unsafe.Add(a, uint32(wA+aut))))
	czp = int32(*(*uint8)(unsafe.Add(a, uint32(bsB))))
	if czo != czp {
		goto ix
	}
	wA = wA + 1
	auw = auw + 135
	goto PO
iv:
	goto PN
df:
	if 32 <= uint32(ht) {
		goto PP
	}
	bsX = Vj
	bsY = Vk
	bsZ = Vl
	bs0 = Vm
PQ:
	auM = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bs1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Vn = bsX
	auN = bsY
	auO = bsZ
	Vo = bs0
	Vp = 0
PR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Vp != bs1 {
		goto PS
	}
	if 1061 <= uint32(Vo) {
		goto PT
	}
	bvP = 1
	avR = wx + bvP
	HP = H + bvP
	if uint32(HP) <= uint32(aui) {
		H = HP
		wx = avR
		goto c0
	}
	if uint32(aui+U5<<2) < uint32(HP) {
		goto PU
	}
	bvY = H + 9
	if uint32(bvY) < uint32(Hf) {
		goto PV
	}
	bvZ = Hf
PW:
	xh = HP
	avT = avR
PX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bvZ) <= uint32(xh) {
		H = xh
		wx = avT
		goto c0
	}
	c7Q = *(*int64)(unsafe.Add(a, uint32(d+xh&e)))
	bv0 = base.I32_wrap_i64(int64(uint64(c7Q*Op) >> 49))
	bv1 = 1
	bv2 = Hj + bv0<<(uint(bv1)%32)
	bv3 = int32(*(*uint16)(unsafe.Add(a, uint32(bv2))))
	cA6 = bv3 + bv1
	*(*uint16)(unsafe.Add(a, uint32(bv2))) = uint16(cA6)
	cA7 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	VX = 2
	cA8 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Hg+bv3&cA7<<(uint(VX)%32)+bv0<<(uint(cA8)%32)<<(uint(VX)%32)))) = xh
	xh = xh + VX
	avT = avT + VX
	goto PX
M:
	bsP = 1
	nr = wB
	ns = wC
	nt = wD
	hz = wE
	nu = wF
	Vi = Vi + bsP
	auy = auy + bsP
	bsF = bsG
	goto PL
PY:
	hA = Hm
	auE = auB
	auF = auC
	auG = auD
PZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bsM = hA + auA
	if uint32(bsJ) <= uint32(bsM) {
		goto iz
	}
	czx = int32(*(*uint8)(unsafe.Add(a, uint32(hA+aY))))
	czy = int32(*(*uint8)(unsafe.Add(a, uint32(bsM))))
	if czx != czy {
		goto iz
	}
	hA = hA + 1
	auE = auE - 135
	auF = auF - 6
	auG = auG + 4
	goto PZ
iy:
	goto PY
P0:
	if hA == 0 {
		wB = nr
		wC = ns
		wD = nt
		wE = hz
		wF = nu
		goto M
	}
	czz = *(*int32)(unsafe.Add(a, uint32(Hi)+8))
	if uint32(czz+hA) <= uint32(ey) {
		wB = nr
		wC = ns
		wD = nt
		wE = hz
		wF = nu
		goto M
	}
	c7J = *(*int64)(unsafe.Add(a, uint32(Hi)+16))
	czA = int32(*(*uint8)(unsafe.Add(a, uint32(auz+ey))))
	auH = int32(int64(auj+brY+bsI) + int64((base.I32_wrap_i64(int64(uint64(c7J)>>(uint(base.I64_extend_i32_u(auF))%64)))&63-auG)<<(uint(czA)%32)))
	if uint32(U9) < uint32(auH) {
		wB = nr
		wC = ns
		wD = nt
		wE = hz
		wF = nu
		goto M
	}
	bsN = (base.I32_clz(auH)^31)*-30 - auE
	if uint32(bsN) < uint32(hz) {
		wB = nr
		wC = ns
		wD = nt
		wE = hz
		wF = nu
		goto M
	}
	bsO = nu + 1
	*(*int32)(unsafe.Add(a, uint32(Vh)+24)) = bsO
	wB = hA
	wC = auH
	wD = ey - hA
	wE = bsN
	wF = bsO
	goto M
iz:
	goto P0
PP:
	czB = *(*int32)(unsafe.Add(a, uint32(f)+96))
	hB = Vj
	nv = Vk
	nw = Vl
	hC = Vm
	nx = czB
P1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(nx) <= uint32(H)) {
		*(*int32)(unsafe.Add(a, uint32(f)+96)) = H + 1
		bsX = hB
		bsY = nv
		bsZ = nw
		bs0 = hC
		goto PQ
	}
	czC = int32(*(*uint8)(unsafe.Add(a, uint32(d+(nx+32)&e))))
	bsQ = *(*int32)(unsafe.Add(a, uint32(f)+88))
	czD = *(*int32)(unsafe.Add(a, uint32(f)+104))
	czE = *(*int32)(unsafe.Add(a, uint32(f)+108))
	czF = int32(*(*uint8)(unsafe.Add(a, uint32(d+nx&e))))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = czC + bsQ*czD + czE*(czF^-1) + 1
	bsR = bsQ & 1073741823
	if 16777215 < uint32(bsR) {
		wG = hB
		wH = nv
		wI = nw
		wJ = hC
		goto N
	}
	czG = *(*int32)(unsafe.Add(a, uint32(f)+92))
	bsS = czG + bsR<<2
	auI = *(*int32)(unsafe.Add(a, uint32(bsS)))
	*(*int32)(unsafe.Add(a, uint32(bsS))) = nx
	if base.B2i32(auI == -1)|base.B2i32(H != nx) != 0 {
		wG = hB
		wH = nv
		wI = nw
		wJ = hC
		goto N
	}
	auJ = H - auI
	if uint32(U7) < uint32(auJ) {
		wG = hB
		wH = nv
		wI = nw
		wJ = hC
		goto N
	}
	bsT = d + auI&e
	Hn = 0
	auK = 960
P2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bsU = Hn + aY
	if uint32(aun) < uint32(bsU) {
		goto iA
	}
	czH = *(*int32)(unsafe.Add(a, uint32(bsU)))
	czI = *(*int32)(unsafe.Add(a, uint32(Hn+bsT)))
	if czH != czI {
		goto iA
	}
	Hn = Hn + 4
	auK = auK + 540
	goto P2
N:
	hB = wG
	nv = wH
	nw = wI
	hC = wJ
	nx = nx + 1
	goto P1
P3:
	ny = Hn
	auL = auK
P4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bsV = ny + aY
	if uint32(Va) <= uint32(bsV) {
		goto iB
	}
	czJ = int32(*(*uint8)(unsafe.Add(a, uint32(ny+bsT))))
	czK = int32(*(*uint8)(unsafe.Add(a, uint32(bsV))))
	if czJ != czK {
		goto iB
	}
	ny = ny + 1
	auL = auL + 135
	goto P4
iA:
	goto P3
P5:
	if base.B2i32(uint32(ny) < 4)|base.B2i32(uint32(ny) <= uint32(hB)) != 0 {
		wG = hB
		wH = nv
		wI = nw
		wJ = hC
		goto N
	}
	bsW = (base.I32_clz(auJ)^31)*-30 + auL
	if uint32(bsW) <= uint32(hC) {
		wG = hB
		wH = nv
		wI = nw
		wJ = hC
		goto N
	}
	wG = ny
	wH = auJ
	wI = 0
	wJ = bsW
	goto N
iB:
	goto P5
PS:
	wK = 2
	bs2 = Vp << (uint(wK) % 32)
	nz = *(*int32)(unsafe.Add(a, uint32(brX+bs2)))
	bs3 = nz + 24
	Vq = 1
	bs4 = *(*int32)(unsafe.Add(a, uint32(nz)+20))
	bs5 = bs3 + Vq<<(uint(bs4)%32)<<(uint(wK)%32)
	c7K = *(*int64)(unsafe.Add(a, uint32(aY)))
	bs6 = 64
	czL = *(*int32)(unsafe.Add(a, uint32(nz)+12))
	bs7 = *(*int32)(unsafe.Add(a, uint32(nz)+16))
	bs8 = base.I32_wrap_i64(int64(uint64(c7K&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(bs6-czL))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(bs6-bs7)) % 64)))
	bs9 = int32(*(*uint16)(unsafe.Add(a, uint32(bs5+bs8<<(uint(Vq)%32)))))
	bta = bs5 + Vq<<(uint(bs7)%32)<<(uint(Vq)%32)
	czM = *(*int32)(unsafe.Add(a, uint32(bs3+int32(base.Ui32(int32(-1))>>(uint(32-bs4)%32))&bs8<<(uint(wK)%32))))
	czN = *(*int32)(unsafe.Add(a, uint32(bs2+brW)))
	Vr = auM + auj - czN
	auP = *(*int32)(unsafe.Add(a, uint32(nz)+8))
	czO = *(*int32)(unsafe.Add(a, uint32(nz)+4))
	btb = bta + czO<<(uint(wK)%32)
	czP = *(*int32)(unsafe.Add(a, uint32(nz)))
	if czP != -558043680 {
		goto P6
	}
	auQ = btb
P7:
	wL = Vn
	wM = auN
	ez = Vn
	wN = auO
	hD = Vo
	wO = 0
P8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wO != 4 {
		goto P9
	}
	bth = 3
	if uint32(ez) <= uint32(bth) {
		goto Qa
	}
	bti = ez
Qb:
	btj = wL
	btk = wM
	btl = wN
	auT = hD
	Vt = bti
	btm = base.B2i32(bs9 == 65535)
	btn = bta + czM<<(uint(wK)%32) + bs9<<(uint(wK)%32)
Qc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bto = Vt + Hh
	wQ = btm
	nA = btn
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if wQ == 0 {
		goto Qd
	}
	Vn = btj
	auN = btk
	auO = btl
	Vo = auT
	Vp = Vp + 1
	goto PR
P6:
	czQ = *(*int32)(unsafe.Add(a, uint32(btb)))
	auQ = czQ
	goto P7
a6:
	wL = Hq
	wM = Hr
	ez = Hs
	wN = Ht
	hD = Hu
	wO = wO + 1
	goto P8
iC:
	Hp = 0
	Vu = auR
Qe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	btv = auS + Hp
	if uint32(btf) <= uint32(btv) {
		goto iD
	}
	czZ = int32(*(*uint8)(unsafe.Add(a, uint32(wP+btg+Hp))))
	cz0 = int32(*(*uint8)(unsafe.Add(a, uint32(btv))))
	if czZ != cz0 {
		goto iD
	}
	Hp = Hp + 1
	Vu = Vu + 135
	goto Qe
P9:
	Vs = *(*int32)(unsafe.Add(a, uint32(c+wO<<2)))
	if base.B2i32(uint32(Vs) <= uint32(Vr-auP))|base.B2i32(uint32(Vr) < uint32(Vs)) != 0 {
		Hq = wL
		Hr = wM
		Hs = ez
		Ht = wN
		Hu = hD
		goto a6
	}
	btc = Vr - Vs
	btd = auP - btc
	if uint32(btd) < uint32(ht) {
		goto Qf
	}
	bte = ht
Qg:
	btf = aY + bte
	btg = btc + auQ
	wP = 0
	auR = 936
Qh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	auS = wP + aY
	if uint32(btf-4) < uint32(auS) {
		goto iC
	}
	czR = *(*int32)(unsafe.Add(a, uint32(auS)))
	czS = *(*int32)(unsafe.Add(a, uint32(wP+btg)))
	if czR != czS {
		goto iC
	}
	wP = wP + 4
	auR = auR + 540
	goto Qh
Qf:
	bte = btd
	goto Qg
Qa:
	bti = bth
	goto Qb
Qi:
	btj = nB
	btk = auV
	btl = 0
	auT = btu
	Vt = nB
	btm = wS
	btn = wR
	goto Qc
Qd:
	btp = *(*int32)(unsafe.Add(a, uint32(nA)))
	wR = nA + 4
	wS = btp & -2147483648
	auU = btp & 2147483647
	auV = Vr - auU
	if base.B2i32(uint32(e) < uint32(bto))|base.B2i32(uint32(U9) < uint32(auV)) != 0 {
		wQ = wS
		nA = wR
		goto a5
	}
	btq = auP - auU
	if uint32(btq) < uint32(ht) {
		goto Qj
	}
	auW = ht
Qk:
	if uint32(auW) <= uint32(Vt) {
		wQ = wS
		nA = wR
		goto a5
	}
	czT = *(*int32)(unsafe.Add(a, uint32(d+bto-3)))
	auX = auU + auQ
	czU = *(*int32)(unsafe.Add(a, uint32(auX+Vt-3)))
	if czT != czU {
		wQ = wS
		nA = wR
		goto a5
	}
	btr = aY + auW
	Ho = 0
	auY = 960
Ql:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bts = Ho + aY
	if uint32(btr-4) < uint32(bts) {
		goto iE
	}
	czV = *(*int32)(unsafe.Add(a, uint32(bts)))
	czW = *(*int32)(unsafe.Add(a, uint32(Ho+auX)))
	if czV != czW {
		goto iE
	}
	Ho = Ho + 4
	auY = auY + 540
	goto Ql
Qj:
	auW = btq
	goto Qk
Qm:
	nB = Ho
	auZ = auY
Qn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	btt = nB + aY
	if uint32(btr) <= uint32(btt) {
		goto iF
	}
	czX = int32(*(*uint8)(unsafe.Add(a, uint32(nB+auX))))
	czY = int32(*(*uint8)(unsafe.Add(a, uint32(btt))))
	if czX != czY {
		goto iF
	}
	nB = nB + 1
	auZ = auZ + 135
	goto Qn
iE:
	goto Qm
Qo:
	if uint32(nB) < 4 {
		wQ = wS
		nA = wR
		goto a5
	}
	btu = (base.I32_clz(auV)^31)*-30 + auZ
	if uint32(btu) <= uint32(auT) {
		wQ = wS
		nA = wR
		goto a5
	}
	goto Qi
iF:
	goto Qo
Qp:
	Vv = wP + Hp
	if uint32(Vv) < 2 {
		Hq = wL
		Hr = wM
		Hs = ez
		Ht = wN
		Hu = hD
		goto a6
	}
	btw = Vu + 39
	if uint32(btw) <= uint32(hD) {
		Hq = wL
		Hr = wM
		Hs = ez
		Ht = wN
		Hu = hD
		goto a6
	}
	if wO != 0 {
		goto Qq
	}
	au0 = btw
Qr:
	if uint32(au0) <= uint32(hD) {
		Hq = wL
		Hr = wM
		Hs = ez
		Ht = wN
		Hu = hD
		goto a6
	}
	if uint32(ez) < uint32(Vv) {
		goto Qs
	}
	btx = ez
Qt:
	Hq = Vv
	Hr = Vs
	Hs = btx
	Ht = 0
	Hu = au0
	goto a6
iD:
	goto Qp
Qq:
	au0 = Vu - int32(base.Ui32(int32(117264))>>(uint(wO&2)%32))&4
	goto Qr
Qs:
	btx = Vv
	goto Qt
PT:
	au1 = Vn
	bty = auN
	btz = auO
	nC = H
	btA = Vo
	au2 = ht
	au3 = bsa
	au4 = wx
	btB = aum
	Vw = H + (U6 + brV)
	au5 = 0
Qu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au6 = 1
	btC = au1 - au6
	dd = au2 - au6
	a8 = nC + au6
	btD = a8 + U6
	if uint32(btD) < uint32(b2) {
		goto Qv
	}
	Hv = b2
Qw:
	if uint32(btC) < uint32(dd) {
		goto Qx
	}
	btE = dd
Qy:
	cz1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cz1 < 5 {
		goto Qz
	}
	btF = 0
QA:
	Vx = a8 & e
	aF = d + Vx
	ceS = *(*int64)(unsafe.Add(a, uint32(aF)))
	btG = base.I32_wrap_i64(int64(uint64(ceS*Op) >> 49))
	cz2 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	btH = Hg + btG<<(uint(cz2)%32)<<2
	if uint32(a8) < uint32(b2) {
		goto QB
	}
	Vy = b2
QC:
	if uint32(Vw) < uint32(b2) {
		goto QD
	}
	btI = b2
QE:
	cz3 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cz3 != 0 {
		goto QF
	}
	btK = au3
	au7 = btB
QG:
	Hw = *(*int32)(unsafe.Add(a, uint32(brZ+au7<<2)))
	btL = base.I32_wrap_i64(ceS)
	au8 = aF + dd
	btM = au8 - 4
	cz7 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	au9 = 0
	eA = au9
	eB = au9
	cI = 1060
	nD = au9
	b4 = btF
QH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nD == cz7 {
		goto iG
	}
	ava = *(*int32)(unsafe.Add(a, uint32(c+nD<<2)))
	if uint32(Vy) < uint32(ava) {
		hF = eA
		hG = eB
		hH = cI
		hI = b4
		goto l
	}
	btN = a8 - ava
	if uint32(a8) <= uint32(btN) {
		hF = eA
		hG = eB
		hH = cI
		hI = b4
		goto l
	}
	btO = b4 + Vx
	if uint32(e) < uint32(btO) {
		goto iG
	}
	btP = btN & e
	btQ = btP + b4
	if uint32(e) < uint32(btQ) {
		hF = eA
		hG = eB
		hH = cI
		hI = b4
		goto l
	}
	cz8 = int32(*(*uint8)(unsafe.Add(a, uint32(btO+d))))
	cz9 = int32(*(*uint8)(unsafe.Add(a, uint32(btQ+d))))
	if cz8 != cz9 {
		hF = eA
		hG = eB
		hH = cI
		hI = b4
		goto l
	}
	btR = btP + d
	Hx = 0
	avb = 936
QI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	btS = Hx + aF
	if uint32(btM) < uint32(btS) {
		goto iH
	}
	cAa = *(*int32)(unsafe.Add(a, uint32(btS)))
	cAb = *(*int32)(unsafe.Add(a, uint32(Hx+btR)))
	if cAa != cAb {
		goto iH
	}
	Hx = Hx + 4
	avb = avb + 540
	goto QI
Qv:
	Hv = btD
	goto Qw
Qx:
	btE = btC
	goto Qy
Qz:
	btF = btE
	goto QA
QB:
	Vy = a8
	goto QC
QD:
	btI = Vw
	goto QE
QF:
	cz4 = int32(*(*uint8)(unsafe.Add(a, uint32(au3+br0))))
	btJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+nC&e))))
	cz5 = int32(*(*uint8)(unsafe.Add(a, uint32(D+btJ))))
	cz6 = int32(*(*uint8)(unsafe.Add(a, uint32(br1+(cz4|cz5)))))
	btK = btJ
	au7 = cz6
	goto QG
QJ:
	btX = Hj + btG<<1
	Hy = int32(*(*uint16)(unsafe.Add(a, uint32(btX))))
	btY = Hy - bsn
	if uint32(btY) <= uint32(Hy) {
		goto QK
	}
	btZ = 0
QL:
	bt0 = 3
	if uint32(b4) <= uint32(bt0) {
		goto QM
	}
	bt1 = b4
QN:
	bt2 = aF + 4
	bt3 = bt2 + au2
	bt4 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	VA = eA
	VB = eB
	VC = cI
	avd = bt1
	bt5 = Hy
QO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt6 = avd + Vx
	wT = bt5
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(wT) <= uint32(btZ) {
		goto iI
	}
	wU = wT - 1
	bt7 = *(*int32)(unsafe.Add(a, uint32(btH+bt4&wU<<2)))
	ave = a8 - bt7
	if base.B2i32(uint32(e) < uint32(bt6))|base.B2i32(uint32(Vy) < uint32(ave)) != 0 {
		goto iI
	}
	bt8 = bt7 & e
	bt9 = bt8 + avd
	if uint32(e) < uint32(bt9) {
		wT = wU
		goto b6
	}
	cAe = *(*int32)(unsafe.Add(a, uint32(d+bt6-3)))
	cAf = *(*int32)(unsafe.Add(a, uint32(bt9+d-3)))
	if cAe != cAf {
		wT = wU
		goto b6
	}
	avf = bt8 + d
	cAg = *(*int32)(unsafe.Add(a, uint32(avf)))
	if cAg != btL {
		wT = wU
		goto b6
	}
	bua = 4
	avg = bua
	VD = 0
	avh = 1500
QP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bub = VD + bt2
	if uint32(bt3-9) < uint32(bub) {
		goto iJ
	}
	cAh = *(*int32)(unsafe.Add(a, uint32(bub)))
	cAi = *(*int32)(unsafe.Add(a, uint32(VD+(avf+bua))))
	if cAh != cAi {
		goto iJ
	}
	buc = 4
	avg = avg + buc
	VD = VD + buc
	avh = avh + 540
	goto QP
iG:
	goto QJ
l:
	eA = hF
	eB = hG
	cI = hH
	nD = nD + 1
	b4 = hI
	goto QH
QQ:
	hE = Hx
	Vz = avb
QR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	btT = hE + aF
	if uint32(au8) <= uint32(btT) {
		goto iK
	}
	cAc = int32(*(*uint8)(unsafe.Add(a, uint32(hE+btR))))
	cAd = int32(*(*uint8)(unsafe.Add(a, uint32(btT))))
	if cAc != cAd {
		goto iK
	}
	hE = hE + 1
	Vz = Vz + 135
	goto QR
iH:
	goto QQ
QS:
	btU = 2
	if (base.B2i32(hE != btU)|base.B2i32(1 < uint32(nD)))&base.B2i32(uint32(hE) <= uint32(btU)) != 0 {
		hF = eA
		hG = eB
		hH = cI
		hI = b4
		goto l
	}
	btV = Vz + 39
	if uint32(btV) <= uint32(cI) {
		hF = eA
		hG = eB
		hH = cI
		hI = b4
		goto l
	}
	btW = 14
	if nD != 0 {
		goto QT
	}
	avc = btV
QU:
	if uint32(avc) <= uint32(cI) {
		hF = eA
		hG = eB
		hH = cI
		hI = b4
		goto l
	}
	hF = ava
	hG = hE
	hH = avc
	hI = hE
	goto l
iK:
	goto QS
QT:
	avc = Vz - int32(base.Ui32(int32(117264))>>(uint(nD&btW)%32))&btW
	goto QU
QK:
	btZ = btY
	goto QL
QM:
	bt1 = bt0
	goto QN
QV:
	VA = ave
	VB = wV
	VC = bvO
	avd = wV
	bt5 = wU
	goto QO
iL:
	bvO = (base.I32_clz(ave)^31)*-30 + avi
	if uint32(bvO) <= uint32(VC) {
		wT = wU
		goto b6
	}
	goto QV
iI:
	cAl = Hy + 1
	*(*uint16)(unsafe.Add(a, uint32(btX))) = uint16(cAl)
	*(*int32)(unsafe.Add(a, uint32(btH+Hy&bt4<<2))) = a8
	avj = 0
	if VC != 1060 {
		VG = VA
		VH = VB
		VI = VC
		VJ = avj
		goto dg
	}
	bue = 1060
	VE = *(*int32)(unsafe.Add(a, uint32(f)+76))
	buf = *(*int32)(unsafe.Add(a, uint32(VE)+24))
	bug = *(*int32)(unsafe.Add(a, uint32(VE)+20))
	if uint32(buf) < uint32(int32(uint32(bug)>>7)) {
		VG = VA
		VH = VB
		VI = bue
		VJ = avj
		goto dg
	}
	cAm = *(*int32)(unsafe.Add(a, uint32(Hw)+28))
	nE = VA
	nF = VB
	hJ = bue
	nG = avj
	VF = int32(uint32(btL*506832829)>>17) & 32766
	avk = 0
	buh = bug
	nH = buf
QW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if avk == 2 {
		VG = nE
		VH = nF
		VI = hJ
		VJ = nG
		goto dg
	}
	bui = buh + 1
	*(*int32)(unsafe.Add(a, uint32(VE)+20)) = bui
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(VF+cAm))))
	if base.B2i32(eC == 0)|base.B2i32(uint32(dd) < uint32(eC)) != 0 {
		wW = nE
		wX = nF
		wY = hJ
		wZ = nG
		w0 = nH
		goto O
	}
	avl = *(*int32)(unsafe.Add(a, uint32(Hw)))
	cAn = *(*int32)(unsafe.Add(a, uint32(avl)+164))
	buj = eC << 2
	cAo = *(*int32)(unsafe.Add(a, uint32(avl+buj)+32))
	cAp = *(*int32)(unsafe.Add(a, uint32(Hw)+24))
	buk = int32(*(*uint16)(unsafe.Add(a, uint32(cAp+VF<<1))))
	avm = cAn + cAo + buk*eC
	bul = avm + eC
	bum = 0
	Hz = bum
	avn = -960
	avo = eC * 6
	avp = bum - buj
QX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bun = Hz + avm
	if uint32(bul-4) < uint32(bun) {
		goto iM
	}
	cAq = *(*int32)(unsafe.Add(a, uint32(bun)))
	cAr = *(*int32)(unsafe.Add(a, uint32(Hz+aF)))
	if cAq != cAr {
		goto iM
	}
	Hz = Hz + 4
	avn = avn - 540
	avo = avo - 24
	avp = avp + 16
	goto QX
QY:
	wV = avg
	avi = avh
QZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bud = wV + aF
	if uint32(bt3-5) <= uint32(bud) {
		goto iL
	}
	cAj = int32(*(*uint8)(unsafe.Add(a, uint32(wV+avf))))
	cAk = int32(*(*uint8)(unsafe.Add(a, uint32(bud))))
	if cAj != cAk {
		goto iL
	}
	wV = wV + 1
	avi = avi + 135
	goto QZ
iJ:
	goto QY
dg:
	if 32 <= uint32(dd) {
		goto Q0
	}
	buz = VG
	buA = VH
	buB = VI
	buC = VJ
Q1:
	HB = buz
	w5 = buA
	VK = buB
	HC = buC
	VL = 0
Q2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if VL != bs1 {
		goto Q3
	}
	if uint32(VK) < uint32(btA+175) {
		goto Q4
	}
	avK = au4 + 1
	if 2 < uint32(au5) {
		ao = HB
		nP = w5
		HL = a8
		VR = HC
		b5 = avK
		VS = Hv
		goto iN
	}
	bvb = 1
	if uint32(nC+9) < uint32(He) {
		au1 = w5
		bty = HB
		btz = HC
		nC = a8
		btA = VK
		au2 = dd
		au3 = btK
		au4 = avK
		btB = au7
		Vw = Vw + bvb
		au5 = au5 + bvb
		goto Qu
	}
	ao = HB
	nP = w5
	HL = a8
	VR = HC
	b5 = avK
	VS = Hv
iN:
	cAV = base.B2i32(uint32(VS+aug) < uint32(ao))
	if uint32(VS+aug) < uint32(ao) {
		goto iO
	}
	bvc = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao == bvc {
		nR = 0
		goto b7
	}
	bvd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bvd == ao {
		de = 1
		goto a7
	}
	bve = ao + 3
	bvf = bve - bvc
	if uint32(bvf) <= 6 {
		goto Q5
	}
	bvg = bve - bvd
	if uint32(bvg) <= 6 {
		goto Q6
	}
	cAW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cAW == ao {
		de = 2
		goto a7
	}
	cAX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao != cAX {
		goto iO
	}
	de = 3
a7:
	if base.B2i32(de == 0)|cAV != 0 {
		nR = de
		goto b7
	}
	c7N = *(*int64)(unsafe.Add(a, uint32(c)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = nQ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c7N
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	bvh = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if bvh < 5 {
		nR = de
		goto b7
	}
	bvi = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ao + bvi
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao - bvi
	bvj = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ao + bvj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ao - bvj
	bvk = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao + bvk
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao - bvk
	if uint32(bvh) < 11 {
		nR = de
		goto b7
	}
	bvl = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = nQ + bvl
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = nQ - bvl
	bvm = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nQ + bvm
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = nQ - bvm
	bvn = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = nQ + bvn
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = nQ - bvn
	nR = de
b7:
	*(*int32)(unsafe.Add(a, uint32(hs))) = b5
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = nP | VR<<25
	bvo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bvp = bvo + 16
	if uint32(bvp) <= uint32(nR) {
		goto Q7
	}
	avM = nR
	bvu = 0
Q8:
	*(*int32)(unsafe.Add(a, uint32(hs)+8)) = bvu
	*(*uint16)(unsafe.Add(a, uint32(hs)+14)) = uint16(avM)
	xf = nP + VR
	cAY = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cAY + b5
	if uint32(b5) <= 5 {
		nS = b5
		goto b8
	}
	if uint32(b5) <= 129 {
		goto Q9
	}
	if uint32(b5) <= 2113 {
		nS = base.I32_clz(b5-66) ^ 31 + 10
		goto b8
	}
	if uint32(b5) < 6210 {
		nS = 21
		goto b8
	}
	if uint32(b5) < 22594 {
		goto Ra
	}
	bvz = 23
Rb:
	nS = bvz
b8:
	if uint32(xf) <= 9 {
		nT = xf - 2
		goto dh
	}
	if uint32(xf) <= 133 {
		goto Rc
	}
	if 2117 < uint32(xf) {
		nT = 23
		goto dh
	}
	nT = base.I32_clz(xf-70) ^ 31 + 12
dh:
	if avM&1023|base.B2i32(7 < uint32(nS&65535))|base.B2i32(15 < uint32(nT&65535)) == 0 {
		goto Rd
	}
	bvD = 65528
	avN = 3
	bvE = int32(uint32(nS&bvD)>>(uint(avN)%32))*avN + int32(uint32(nT&bvD)>>(uint(avN)%32))
	bvF = bvE<<6 + int32(base.Ui32(int32(5377344))>>(uint(bvE<<1)%32))&192 - -64
Re:
	cAZ = bvF | (nT&7 | nS<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(hs)+12)) = uint16(cAZ)
	VV = nP + HL
	if uint32(VV) < uint32(auh) {
		goto Rf
	}
	HN = auh
Rg:
	bvG = 2
	avO = HL + bvG
	if uint32(ao) < uint32(int32(uint32(nP)>>(uint(bvG)%32))) {
		goto Rh
	}
	VW = avO
Ri:
	if uint32(HN) < uint32(VW) {
		goto Rj
	}
	bvJ = HN
Rk:
	HO = VW
Rl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bvJ == HO {
		goto Rm
	}
	c7O = *(*int64)(unsafe.Add(a, uint32(d+HO&e)))
	bvK = base.I32_wrap_i64(int64(uint64(c7O*Op) >> 49))
	avQ = 1
	bvL = Hj + bvK<<(uint(avQ)%32)
	bvM = int32(*(*uint16)(unsafe.Add(a, uint32(bvL))))
	cA0 = bvM + avQ
	*(*uint16)(unsafe.Add(a, uint32(bvL))) = uint16(cA0)
	cA1 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bvN = 2
	cA2 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Hg+bvM&cA1<<(uint(bvN)%32)+bvK<<(uint(cA2)%32)<<(uint(bvN)%32)))) = HO
	HO = HO + avQ
	goto Rl
O:
	bur = 1
	nE = wW
	nF = wX
	hJ = wY
	nG = wZ
	VF = VF + bur
	avk = avk + bur
	buh = bui
	nH = w0
	goto QW
Rn:
	hK = Hz
	avq = avn
	avr = avo
	avs = avp
Ro:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	buo = hK + avm
	if uint32(bul) <= uint32(buo) {
		goto iP
	}
	cAs = int32(*(*uint8)(unsafe.Add(a, uint32(hK+aF))))
	cAt = int32(*(*uint8)(unsafe.Add(a, uint32(buo))))
	if cAs != cAt {
		goto iP
	}
	hK = hK + 1
	avq = avq - 135
	avr = avr - 6
	avs = avs + 4
	goto Ro
iM:
	goto Rn
Rp:
	if hK == 0 {
		wW = nE
		wX = nF
		wY = hJ
		wZ = nG
		w0 = nH
		goto O
	}
	cAu = *(*int32)(unsafe.Add(a, uint32(Hw)+8))
	if uint32(cAu+hK) <= uint32(eC) {
		wW = nE
		wX = nF
		wY = hJ
		wZ = nG
		w0 = nH
		goto O
	}
	c7L = *(*int64)(unsafe.Add(a, uint32(Hw)+16))
	cAv = int32(*(*uint8)(unsafe.Add(a, uint32(eC+avl))))
	avt = int32(int64(buk+(Hv+brY)) + int64((base.I32_wrap_i64(int64(uint64(c7L)>>(uint(base.I64_extend_i32_u(avr))%64)))&63-avs)<<(uint(cAv)%32)))
	if uint32(U9) < uint32(avt) {
		wW = nE
		wX = nF
		wY = hJ
		wZ = nG
		w0 = nH
		goto O
	}
	bup = (base.I32_clz(avt)^31)*-30 - avq
	if uint32(bup) < uint32(hJ) {
		wW = nE
		wX = nF
		wY = hJ
		wZ = nG
		w0 = nH
		goto O
	}
	buq = nH + 1
	*(*int32)(unsafe.Add(a, uint32(VE)+24)) = buq
	wW = avt
	wX = hK
	wY = bup
	wZ = eC - hK
	w0 = buq
	goto O
iP:
	goto Rp
Q0:
	cAw = *(*int32)(unsafe.Add(a, uint32(f)+96))
	nI = VG
	hL = VH
	hM = VI
	nJ = VJ
	nK = cAw
Rq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(nK) <= uint32(a8)) {
		*(*int32)(unsafe.Add(a, uint32(f)+96)) = nC + 2
		buz = nI
		buA = hL
		buB = hM
		buC = nJ
		goto Q1
	}
	cAx = int32(*(*uint8)(unsafe.Add(a, uint32(d+(nK+32)&e))))
	bus = *(*int32)(unsafe.Add(a, uint32(f)+88))
	cAy = *(*int32)(unsafe.Add(a, uint32(f)+104))
	cAz = *(*int32)(unsafe.Add(a, uint32(f)+108))
	cAA = int32(*(*uint8)(unsafe.Add(a, uint32(d+nK&e))))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = cAx + bus*cAy + cAz*(cAA^-1) + 1
	but = bus & 1073741823
	if 16777215 < uint32(but) {
		w1 = nI
		w2 = hL
		w3 = hM
		w4 = nJ
		goto P
	}
	cAB = *(*int32)(unsafe.Add(a, uint32(f)+92))
	buu = cAB + but<<2
	avu = *(*int32)(unsafe.Add(a, uint32(buu)))
	*(*int32)(unsafe.Add(a, uint32(buu))) = nK
	if base.B2i32(avu == -1)|base.B2i32(a8 != nK) != 0 {
		w1 = nI
		w2 = hL
		w3 = hM
		w4 = nJ
		goto P
	}
	avv = a8 - avu
	if uint32(Vy) < uint32(avv) {
		w1 = nI
		w2 = hL
		w3 = hM
		w4 = nJ
		goto P
	}
	buv = d + avu&e
	HA = 0
	avw = 960
Rr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	buw = HA + aF
	if uint32(btM) < uint32(buw) {
		goto iQ
	}
	cAC = *(*int32)(unsafe.Add(a, uint32(buw)))
	cAD = *(*int32)(unsafe.Add(a, uint32(HA+buv)))
	if cAC != cAD {
		goto iQ
	}
	HA = HA + 4
	avw = avw + 540
	goto Rr
P:
	nI = w1
	hL = w2
	hM = w3
	nJ = w4
	nK = nK + 1
	goto Rq
Rs:
	nL = HA
	avx = avw
Rt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bux = nL + aF
	if uint32(au8) <= uint32(bux) {
		goto iR
	}
	cAE = int32(*(*uint8)(unsafe.Add(a, uint32(nL+buv))))
	cAF = int32(*(*uint8)(unsafe.Add(a, uint32(bux))))
	if cAE != cAF {
		goto iR
	}
	nL = nL + 1
	avx = avx + 135
	goto Rt
iQ:
	goto Rs
Ru:
	if base.B2i32(uint32(nL) < 4)|base.B2i32(uint32(nL) <= uint32(hL)) != 0 {
		w1 = nI
		w2 = hL
		w3 = hM
		w4 = nJ
		goto P
	}
	buy = (base.I32_clz(avv)^31)*-30 + avx
	if uint32(buy) <= uint32(hM) {
		w1 = nI
		w2 = hL
		w3 = hM
		w4 = nJ
		goto P
	}
	w1 = avv
	w2 = nL
	w3 = buy
	w4 = 0
	goto P
iR:
	goto Ru
Q3:
	w6 = 2
	buD = VL << (uint(w6) % 32)
	nM = *(*int32)(unsafe.Add(a, uint32(brX+buD)))
	buE = nM + 24
	VM = 1
	buF = *(*int32)(unsafe.Add(a, uint32(nM)+20))
	buG = buE + VM<<(uint(buF)%32)<<(uint(w6)%32)
	c7M = *(*int64)(unsafe.Add(a, uint32(aF)))
	buH = 64
	cAG = *(*int32)(unsafe.Add(a, uint32(nM)+12))
	buI = *(*int32)(unsafe.Add(a, uint32(nM)+16))
	buJ = base.I32_wrap_i64(int64(uint64(c7M&int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(buH-cAG))%64))*2297779722762296275) >> (uint(base.I64_extend_i32_u(buH-buI)) % 64)))
	buK = int32(*(*uint16)(unsafe.Add(a, uint32(buG+buJ<<(uint(VM)%32)))))
	buL = buG + VM<<(uint(buI)%32)<<(uint(VM)%32)
	cAH = *(*int32)(unsafe.Add(a, uint32(buE+int32(base.Ui32(int32(-1))>>(uint(32-buF)%32))&buJ<<(uint(w6)%32))))
	cAI = *(*int32)(unsafe.Add(a, uint32(nM)+4))
	buM = buL + cAI<<(uint(w6)%32)
	buN = *(*int32)(unsafe.Add(a, uint32(buD+brW)))
	VN = Hv + auM - buN
	avy = *(*int32)(unsafe.Add(a, uint32(nM)+8))
	cAJ = *(*int32)(unsafe.Add(a, uint32(nM)))
	if cAJ != -558043680 {
		goto Rv
	}
	avz = buM
Rw:
	w7 = HB
	w8 = w5
	hN = VK
	eD = w5
	w9 = HC
	xa = 0
Rx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if xa != 4 {
		goto Ry
	}
	buS = 3
	if uint32(eD) <= uint32(buS) {
		goto Rz
	}
	buT = eD
RA:
	buU = w7
	buV = w8
	avC = hN
	VO = buT
	buW = w9
	buX = base.B2i32(buK == 65535)
	buY = buL + cAH<<(uint(w6)%32) + buK<<(uint(w6)%32)
RB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	buZ = VO + Vx
	xc = buX
	nN = buY
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if xc == 0 {
		goto RC
	}
	HB = buU
	w5 = buV
	VK = avC
	HC = buW
	VL = VL + 1
	goto Q2
Rv:
	cAK = *(*int32)(unsafe.Add(a, uint32(buM)))
	avz = cAK
	goto Rw
a9:
	w7 = HG
	w8 = HH
	hN = HI
	eD = HJ
	w9 = HK
	xa = xa + 1
	goto Rx
iS:
	HF = 0
	VP = avA
RD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu6 = HF + avB
	if uint32(buQ) <= uint32(bu6) {
		goto iT
	}
	cAT = int32(*(*uint8)(unsafe.Add(a, uint32(HF+(xb+buR)))))
	cAU = int32(*(*uint8)(unsafe.Add(a, uint32(bu6))))
	if cAT != cAU {
		goto iT
	}
	HF = HF + 1
	VP = VP + 135
	goto RD
Ry:
	HD = *(*int32)(unsafe.Add(a, uint32(c+xa<<2)))
	if base.B2i32(uint32(HD) <= uint32(VN-avy))|base.B2i32(uint32(VN) < uint32(HD)) != 0 {
		HG = w7
		HH = w8
		HI = hN
		HJ = eD
		HK = w9
		goto a9
	}
	buO = avy + (HD - VN)
	if uint32(buO) < uint32(dd) {
		goto RE
	}
	buP = dd
RF:
	buQ = aF + buP
	buR = avz + auM + btI - buN - HD
	xb = 0
	avA = 936
RG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	avB = xb + aF
	if uint32(buQ-4) < uint32(avB) {
		goto iS
	}
	cAL = *(*int32)(unsafe.Add(a, uint32(avB)))
	cAM = *(*int32)(unsafe.Add(a, uint32(xb+buR)))
	if cAL != cAM {
		goto iS
	}
	xb = xb + 4
	avA = avA + 540
	goto RG
RE:
	buP = buO
	goto RF
Rz:
	buT = buS
	goto RA
RH:
	buU = avE
	buV = nO
	avC = bu5
	VO = nO
	buW = 0
	buX = xe
	buY = xd
	goto RB
RC:
	bu0 = *(*int32)(unsafe.Add(a, uint32(nN)))
	xd = nN + 4
	xe = bu0 & -2147483648
	avD = bu0 & 2147483647
	avE = VN - avD
	if base.B2i32(uint32(e) < uint32(buZ))|base.B2i32(uint32(U9) < uint32(avE)) != 0 {
		xc = xe
		nN = xd
		goto a8
	}
	bu1 = avy - avD
	if uint32(bu1) < uint32(dd) {
		goto RI
	}
	avF = dd
RJ:
	if uint32(avF) <= uint32(VO) {
		xc = xe
		nN = xd
		goto a8
	}
	cAN = *(*int32)(unsafe.Add(a, uint32(d+buZ-3)))
	avG = avD + avz
	cAO = *(*int32)(unsafe.Add(a, uint32(avG+VO-3)))
	if cAN != cAO {
		xc = xe
		nN = xd
		goto a8
	}
	bu2 = avF + aF
	HE = 0
	avH = 960
RK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu3 = HE + aF
	if uint32(bu2-4) < uint32(bu3) {
		goto iU
	}
	cAP = *(*int32)(unsafe.Add(a, uint32(bu3)))
	cAQ = *(*int32)(unsafe.Add(a, uint32(HE+avG)))
	if cAP != cAQ {
		goto iU
	}
	HE = HE + 4
	avH = avH + 540
	goto RK
RI:
	avF = bu1
	goto RJ
RL:
	nO = HE
	avI = avH
RM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu4 = nO + aF
	if uint32(bu2) <= uint32(bu4) {
		goto iV
	}
	cAR = int32(*(*uint8)(unsafe.Add(a, uint32(nO+avG))))
	cAS = int32(*(*uint8)(unsafe.Add(a, uint32(bu4))))
	if cAR != cAS {
		goto iV
	}
	nO = nO + 1
	avI = avI + 135
	goto RM
iU:
	goto RL
RN:
	if uint32(nO) < 4 {
		xc = xe
		nN = xd
		goto a8
	}
	bu5 = (base.I32_clz(avE)^31)*-30 + avI
	if uint32(bu5) <= uint32(avC) {
		xc = xe
		nN = xd
		goto a8
	}
	goto RH
iV:
	goto RN
RO:
	VQ = xb + HF
	if uint32(VQ) < 2 {
		HG = w7
		HH = w8
		HI = hN
		HJ = eD
		HK = w9
		goto a9
	}
	bu7 = VP + 39
	if uint32(bu7) <= uint32(hN) {
		HG = w7
		HH = w8
		HI = hN
		HJ = eD
		HK = w9
		goto a9
	}
	if xa != 0 {
		goto RP
	}
	avJ = bu7
RQ:
	if uint32(avJ) <= uint32(hN) {
		HG = w7
		HH = w8
		HI = hN
		HJ = eD
		HK = w9
		goto a9
	}
	if uint32(eD) < uint32(VQ) {
		goto RR
	}
	bu8 = eD
RS:
	HG = HD
	HH = VQ
	HI = avJ
	HJ = bu8
	HK = 0
	goto a9
iT:
	goto RO
RP:
	avJ = VP - int32(base.Ui32(int32(117264))>>(uint(xa&2)%32))&4
	goto RQ
RR:
	bu8 = VQ
	goto RS
Q4:
	bu9 = nC + U6
	if uint32(bu9) < uint32(b2) {
		goto RT
	}
	bva = b2
RU:
	ao = bty
	nP = au1
	HL = nC
	VR = btz
	b5 = au4
	VS = bva
	goto iN
RT:
	bva = bu9
	goto RU
iO:
	de = ao + 15
	goto a7
Q5:
	de = int32(base.Ui32(int32(158663784))>>(uint(bvf<<2)%32)) & 15
	goto a7
Q6:
	de = int32(base.Ui32(int32(266017486))>>(uint(bvg<<2)%32)) & 15
	goto a7
Q7:
	VT = 1
	HM = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bvq = 2
	VU = int32(int64(nR-bvo)+int64(VT<<(uint(HM+bvq)%32))) - 16
	avL = base.I32_clz(VU) ^ 31 - VT
	bvr = int32(uint32(VU)>>(uint(avL)%32)) & VT
	bvs = -1
	bvt = avL - HM
	avM = int32(int64(VU&int32(int64(bvs<<(uint(HM)%32))^int64(bvs))+bvp)+int64((bvr|bvt<<(uint(VT)%32)+65534)<<(uint(HM)%32))) | bvt<<10
	bvu = int32(uint32(VU-(bvr|bvq)<<(uint(avL)%32)) >> (uint(HM) % 32))
	goto Q8
Q9:
	bvv = 2
	bvw = b5 - bvv
	bvx = 1
	bvy = base.I32_clz(bvw) ^ 31 - bvx
	nS = bvy<<(uint(bvx)%32) + int32(uint32(bvw)>>(uint(bvy)%32)) + bvv
	goto b8
Ra:
	bvz = 22
	goto Rb
Rc:
	bvA = xf - 6
	bvB = 1
	bvC = base.I32_clz(bvA) ^ 31 - bvB
	nT = bvC<<(uint(bvB)%32) + int32(uint32(bvA)>>(uint(bvC)%32)) + 4
	goto dh
Rd:
	bvF = nT << 3 & 64
	goto Re
Rf:
	HN = VV
	goto Rg
Rh:
	bvH = VV - ao<<2
	if uint32(bvH) < uint32(avO) {
		goto RV
	}
	avP = bvH
RW:
	if uint32(HN) < uint32(avP) {
		goto RX
	}
	bvI = avP
RY:
	VW = bvI
	goto Ri
RV:
	avP = avO
	goto RW
RX:
	bvI = HN
	goto RY
Rj:
	bvJ = VW
	goto Rk
Rm:
	br2 = VV
	hs = hs + 16
	br3 = 0
	aui = nP<<1 + U5 + HL
	goto zN
PU:
	bvQ = H + 17
	if uint32(bvQ) < uint32(Hf) {
		goto RZ
	}
	bvR = Hf
R0:
	xg = HP
	avS = avR
R1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bvR) <= uint32(xg) {
		H = xg
		wx = avS
		goto c0
	}
	c7P = *(*int64)(unsafe.Add(a, uint32(d+xg&e)))
	bvS = base.I32_wrap_i64(int64(uint64(c7P*Op) >> 49))
	bvT = 1
	bvU = Hj + bvS<<(uint(bvT)%32)
	bvV = int32(*(*uint16)(unsafe.Add(a, uint32(bvU))))
	cA3 = bvV + bvT
	*(*uint16)(unsafe.Add(a, uint32(bvU))) = uint16(cA3)
	cA4 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bvW = 2
	cA5 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Hg+bvV&cA4<<(uint(bvW)%32)+bvS<<(uint(cA5)%32)<<(uint(bvW)%32)))) = xg
	bvX = 4
	xg = xg + bvX
	avS = avS + bvX
	goto R1
RZ:
	bvR = bvQ
	goto R0
PV:
	bvZ = bvY
	goto PW
zx:
	avU = HR
	goto zy
zz:
	VY = 64
	goto zA
b9:
	bx1 = 1
	awM = xi + bx1
	H8 = R + bx1
	if uint32(H8) <= uint32(avX) {
		R = H8
		xi = awM
		goto cZ
	}
	if uint32(avX+VY<<2) < uint32(H8) {
		goto R2
	}
	bx5 = R + 9
	if uint32(bx5) < uint32(HR) {
		goto R3
	}
	bx6 = HR
R4:
	xC = H8
	awO = awM
R5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bx6) <= uint32(xC) {
		R = xC
		xi = awO
		goto cZ
	}
	c7Y = *(*int64)(unsafe.Add(a, uint32(d+xC&e)))
	awP = 2
	*(*int32)(unsafe.Add(a, uint32(nU+base.I32_wrap_i64(int64(uint64(c7Y*8922571613522624512)>>48))<<(uint(awP)%32)))) = xC
	xC = xC + awP
	awO = awO + awP
	goto R5
zC:
	VZ = HQ - R
	cJ = d + R&e
	bwd = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	cBd = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cBd == 0 {
		goto R6
	}
	avY = 0
	if R == avY {
		goto R7
	}
	bwf = 1
	bwg = int32(*(*uint8)(unsafe.Add(a, uint32(d+(R-bwf)&e))))
	if R == bwf {
		avZ = avY
		V0 = bwg
		goto iW
	}
	cBe = int32(*(*uint8)(unsafe.Add(a, uint32(d+(R-2)&e))))
	avZ = cBe
	V0 = bwg
iW:
	cBf = int32(*(*uint8)(unsafe.Add(a, uint32(avZ+bv7))))
	cBg = int32(*(*uint8)(unsafe.Add(a, uint32(V0+D))))
	cBh = int32(*(*uint8)(unsafe.Add(a, uint32(bv8+(cBf|cBg)))))
	bwh = V0
	av0 = cBh
R8:
	HS = *(*int32)(unsafe.Add(a, uint32(bv6+av0<<2)))
	c7R = *(*int64)(unsafe.Add(a, uint32(cJ)))
	bwi = base.I32_wrap_i64(int64(uint64(c7R*8922571613522624512) >> 48))
	nU = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bwj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bwk = *(*int32)(unsafe.Add(a, uint32(c)))
	bwl = R - bwk
	if uint32(R) <= uint32(bwl) {
		goto di
	}
	av1 = d + bwl&e
	cBi = int32(*(*uint8)(unsafe.Add(a, uint32(av1))))
	if bwd != cBi {
		goto di
	}
	bwm = cJ + VZ
	HT = 0
	av2 = 975
R9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bwn = HT + cJ
	if uint32(bwm-4) < uint32(bwn) {
		goto iX
	}
	cBj = *(*int32)(unsafe.Add(a, uint32(bwn)))
	cBk = *(*int32)(unsafe.Add(a, uint32(HT+av1)))
	if cBj != cBk {
		goto iX
	}
	HT = HT + 4
	av2 = av2 + 540
	goto R9
R6:
	bwe = 0
	bwh = bwe
	av0 = bwe
	goto R8
R7:
	avZ = avY
	V0 = 0
	goto iW
iY:
	bwR = *(*int32)(unsafe.Add(a, uint32(c)))
	awi = bwN
	bwS = bwO
	xq = R
	bwT = bwP
	awj = bwh
	bwU = bwQ
	awk = 0
	bwV = av0
	awl = xi
	bwW = VZ
Sa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	awm = 1
	bp = xq + awm
	bwX = bp + avW
	bwY = awi - awm
	xr = bwW - awm
	if uint32(bwY) < uint32(xr) {
		goto Sb
	}
	bwZ = xr
Sc:
	cBD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cBD < 5 {
		goto Sd
	}
	xs = 0
Se:
	if uint32(bwX) < uint32(df) {
		goto Sf
	}
	V4 = df
Sg:
	cBE = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cBE != 0 {
		goto Sh
	}
	bw1 = awj
	awn = bwV
Si:
	HW = *(*int32)(unsafe.Add(a, uint32(bv6+awn<<2)))
	cK = d + bp&e
	bw2 = int32(*(*uint8)(unsafe.Add(a, uint32(cK+xs))))
	c7T = *(*int64)(unsafe.Add(a, uint32(cK)))
	bw3 = base.I32_wrap_i64(int64(uint64(c7T*8922571613522624512) >> 48))
	bw4 = bp - bwR
	if uint32(bp) <= uint32(bw4) {
		goto dj
	}
	awo = d + bw4&e
	cBI = int32(*(*uint8)(unsafe.Add(a, uint32(awo+xs))))
	if bw2 != cBI {
		goto dj
	}
	bw5 = cK + xr
	HX = 0
	awp = 975
Sj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw6 = HX + cK
	if uint32(bw5-4) < uint32(bw6) {
		goto iZ
	}
	cBJ = *(*int32)(unsafe.Add(a, uint32(bw6)))
	cBK = *(*int32)(unsafe.Add(a, uint32(HX+awo)))
	if cBJ != cBK {
		goto iZ
	}
	HX = HX + 4
	awp = awp + 540
	goto Sj
i0:
	V2 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bwA = *(*int32)(unsafe.Add(a, uint32(V2)+24))
	bwB = *(*int32)(unsafe.Add(a, uint32(V2)+20))
	if uint32(bwA) < uint32(int32(uint32(bwB)>>7)) {
		goto b9
	}
	cBs = *(*int32)(unsafe.Add(a, uint32(cJ)))
	av8 = 0
	bwC = 1
	nV = bwA
	nW = av8
	nX = av8
	nY = av8
	V3 = int32(uint32(cBs*506832829)>>17) & 32766
	eE = 1060
	bwD = bwB
Sk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bwC&1 != 0 {
		goto Sl
	}
	if uint32(eE) < 1061 {
		goto b9
	}
	bwN = nW
	bwO = nX
	bwP = nY
	bwQ = eE
	goto iY
i1:
	bwN = bwx
	bwO = bwy
	bwP = 0
	bwQ = bwz
	goto iY
di:
	bwp = nU + bwi<<2
	av3 = *(*int32)(unsafe.Add(a, uint32(bwp)))
	*(*int32)(unsafe.Add(a, uint32(bwp))) = R
	av4 = d + av3&e
	cBn = int32(*(*uint8)(unsafe.Add(a, uint32(av4))))
	if base.B2i32(av3 == R)|base.B2i32(bwd != cBn) != 0 {
		goto b9
	}
	av5 = R - av3
	if uint32(R) < uint32(df) {
		goto Sm
	}
	bwq = df
Sn:
	if uint32(bwq) < uint32(av5) {
		goto b9
	}
	bwr = R + avW
	if uint32(bwr) < uint32(df) {
		goto So
	}
	bws = df
Sp:
	bwt = cJ + VZ
	av6 = 960
	HU = 0
Sq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bwu = HU + cJ
	if uint32(bwt-4) < uint32(bwu) {
		goto i2
	}
	cBo = *(*int32)(unsafe.Add(a, uint32(bwu)))
	cBp = *(*int32)(unsafe.Add(a, uint32(HU+av4)))
	if cBo != cBp {
		goto i2
	}
	av6 = av6 + 540
	HU = HU + 4
	goto Sq
Sr:
	xj = HT
	V1 = av2
Ss:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bwo = xj + cJ
	if uint32(bwm) <= uint32(bwo) {
		goto i3
	}
	cBl = int32(*(*uint8)(unsafe.Add(a, uint32(xj+av1))))
	cBm = int32(*(*uint8)(unsafe.Add(a, uint32(bwo))))
	if cBl != cBm {
		goto i3
	}
	xj = xj + 1
	V1 = V1 + 135
	goto Ss
iX:
	goto Sr
St:
	if base.B2i32(uint32(xj) < 4)|base.B2i32(uint32(V1) < 1061) != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(nU+bwi<<2))) = R
	bwx = xj
	bwy = bwk
	bwz = V1
	goto i1
i3:
	goto St
Sm:
	bwq = R
	goto Sn
So:
	bws = bwr
	goto Sp
Su:
	av7 = av6
	xk = HU
Sv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bwv = xk + cJ
	if uint32(bwt) <= uint32(bwv) {
		goto i4
	}
	cBq = int32(*(*uint8)(unsafe.Add(a, uint32(xk+av4))))
	cBr = int32(*(*uint8)(unsafe.Add(a, uint32(bwv))))
	if cBq != cBr {
		goto i4
	}
	av7 = av7 + 135
	xk = xk + 1
	goto Sv
i2:
	goto Su
Sw:
	if uint32(xk) < 4 {
		goto i0
	}
	bww = (base.I32_clz(av5)^31)*-30 + av7
	if uint32(bww) < 1061 {
		goto i0
	}
	bwx = xk
	bwy = av5
	bwz = bww
	goto i1
i4:
	goto Sw
Sl:
	bwE = bwD + 1
	*(*int32)(unsafe.Add(a, uint32(V2)+20)) = bwE
	cBt = *(*int32)(unsafe.Add(a, uint32(HS)+28))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(cBt+V3))))
	if base.B2i32(eF == 0)|base.B2i32(uint32(VZ) < uint32(eF)) != 0 {
		xl = nV
		xm = nW
		xn = nX
		xo = nY
		xp = eE
		goto Q
	}
	av9 = *(*int32)(unsafe.Add(a, uint32(HS)))
	cBu = *(*int32)(unsafe.Add(a, uint32(av9)+164))
	bwF = eF << 2
	cBv = *(*int32)(unsafe.Add(a, uint32(av9+bwF)+32))
	cBw = *(*int32)(unsafe.Add(a, uint32(HS)+24))
	bwG = int32(*(*uint16)(unsafe.Add(a, uint32(cBw+V3<<1))))
	awa = cBu + cBv + bwG*eF
	bwH = awa + eF
	bwI = 0
	HV = bwI
	awb = eF * 6
	awc = -960
	awd = bwI - bwF
Sx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bwJ = HV + awa
	if uint32(bwH-4) < uint32(bwJ) {
		goto i5
	}
	cBx = *(*int32)(unsafe.Add(a, uint32(bwJ)))
	cBy = *(*int32)(unsafe.Add(a, uint32(HV+cJ)))
	if cBx != cBy {
		goto i5
	}
	HV = HV + 4
	awb = awb - 24
	awc = awc - 540
	awd = awd + 16
	goto Sx
Q:
	bwC = 0
	nV = xl
	nW = xm
	nX = xn
	nY = xo
	V3 = V3 + 1
	eE = xp
	bwD = bwE
	goto Sk
Sy:
	hP = HV
	awe = awb
	awf = awc
	awg = awd
Sz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bwK = hP + awa
	if uint32(bwH) <= uint32(bwK) {
		goto i6
	}
	cBz = int32(*(*uint8)(unsafe.Add(a, uint32(hP+cJ))))
	cBA = int32(*(*uint8)(unsafe.Add(a, uint32(bwK))))
	if cBz != cBA {
		goto i6
	}
	hP = hP + 1
	awe = awe - 6
	awf = awf - 135
	awg = awg + 4
	goto Sz
i5:
	goto Sy
SA:
	if hP == 0 {
		xl = nV
		xm = nW
		xn = nX
		xo = nY
		xp = eE
		goto Q
	}
	cBB = *(*int32)(unsafe.Add(a, uint32(HS)+8))
	if uint32(cBB+hP) <= uint32(eF) {
		xl = nV
		xm = nW
		xn = nX
		xo = nY
		xp = eE
		goto Q
	}
	c7S = *(*int64)(unsafe.Add(a, uint32(HS)+16))
	cBC = int32(*(*uint8)(unsafe.Add(a, uint32(av9+eF))))
	awh = int32(int64(bwG+(bws+bwa)) + int64((base.I32_wrap_i64(int64(uint64(c7S)>>(uint(base.I64_extend_i32_u(awe))%64)))&63-awg)<<(uint(cBC)%32)))
	if uint32(bwj) < uint32(awh) {
		xl = nV
		xm = nW
		xn = nX
		xo = nY
		xp = eE
		goto Q
	}
	bwL = (base.I32_clz(awh)^31)*-30 - awf
	if uint32(bwL) < uint32(eE) {
		xl = nV
		xm = nW
		xn = nX
		xo = nY
		xp = eE
		goto Q
	}
	bwM = nV + 1
	*(*int32)(unsafe.Add(a, uint32(V2)+24)) = bwM
	xl = bwM
	xm = hP
	xn = awh
	xo = eF - hP
	xp = bwL
	goto Q
i6:
	goto SA
SB:
	cB3 = base.B2i32(uint32(Wa+avV) < uint32(bq))
	if uint32(Wa+avV) < uint32(bq) {
		goto i7
	}
	bxA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq == bxA {
		H4 = 0
		goto i8
	}
	bxB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bxB == bq {
		hS = 1
		goto ba
	}
	bxC = bq + 3
	bxD = bxC - bxA
	if uint32(bxD) <= 6 {
		goto SC
	}
	bxE = bxC - bxB
	if uint32(bxE) <= 6 {
		goto SD
	}
	cB4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cB4 == bq {
		hS = 2
		goto ba
	}
	cB5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bq != cB5 {
		goto i7
	}
	hS = 3
ba:
	if base.B2i32(hS == 0)|cB3 != 0 {
		H4 = hS
		goto i8
	}
	cB6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cB6
	c7V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c7V
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	H4 = hS
i8:
	*(*int32)(unsafe.Add(a, uint32(hO))) = b6
	*(*int32)(unsafe.Add(a, uint32(hO)+4)) = n3 | V9<<25
	bxF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bxG = bxF + 16
	if uint32(bxG) <= uint32(H4) {
		goto SE
	}
	awI = H4
	bxL = 0
SF:
	*(*int32)(unsafe.Add(a, uint32(hO)+8)) = bxL
	*(*uint16)(unsafe.Add(a, uint32(hO)+14)) = uint16(awI)
	xA = n3 + V9
	cB7 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cB7 + b6
	if uint32(b6) <= 5 {
		n4 = b6
		goto ca
	}
	if uint32(b6) <= 129 {
		goto SG
	}
	if uint32(b6) <= 2113 {
		n4 = base.I32_clz(b6-66) ^ 31 + 10
		goto ca
	}
	if uint32(b6) < 6210 {
		n4 = 21
		goto ca
	}
	if uint32(b6) < 22594 {
		goto SH
	}
	bxQ = 23
SI:
	n4 = bxQ
ca:
	if uint32(xA) <= 9 {
		n5 = xA - 2
		goto dk
	}
	if uint32(xA) <= 133 {
		goto SJ
	}
	if 2117 < uint32(xA) {
		n5 = 23
		goto dk
	}
	n5 = base.I32_clz(xA-70) ^ 31 + 12
dk:
	if awI&1023|base.B2i32(7 < uint32(n4&65535))|base.B2i32(15 < uint32(n5&65535)) == 0 {
		goto SK
	}
	bxU = 65528
	awJ = 3
	bxV = int32(uint32(n4&bxU)>>(uint(awJ)%32))*awJ + int32(uint32(n5&bxU)>>(uint(awJ)%32))
	bxW = bxV<<6 + int32(base.Ui32(int32(5377344))>>(uint(bxV<<1)%32))&192 - -64
SL:
	cB8 = bxW | (n5&7 | n4<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(hO)+12)) = uint16(cB8)
	Wd = n3 + H3
	if uint32(Wd) < uint32(avU) {
		goto SM
	}
	H6 = avU
SN:
	bxX = 2
	awK = H3 + bxX
	if uint32(bq) < uint32(int32(uint32(n3)>>(uint(bxX)%32))) {
		goto SO
	}
	We = awK
SP:
	if uint32(H6) < uint32(We) {
		goto SQ
	}
	bx0 = H6
SR:
	H7 = We
SS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx0 == H7 {
		goto ST
	}
	c7W = *(*int64)(unsafe.Add(a, uint32(d+e&H7)))
	*(*int32)(unsafe.Add(a, uint32(nU+base.I32_wrap_i64(int64(uint64(c7W*8922571613522624512)>>48))<<2))) = H7
	H7 = H7 + 1
	goto SS
Sb:
	bwZ = bwY
	goto Sc
Sd:
	xs = bwZ
	goto Se
Sf:
	V4 = bwX
	goto Sg
Sh:
	cBF = int32(*(*uint8)(unsafe.Add(a, uint32(awj+bv7))))
	bw0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+xq&e))))
	cBG = int32(*(*uint8)(unsafe.Add(a, uint32(D+bw0))))
	cBH = int32(*(*uint8)(unsafe.Add(a, uint32(bv8+(cBF|cBG)))))
	bw1 = bw0
	awn = cBH
	goto Si
dl:
	if uint32(V8) < uint32(bwU+175) {
		goto SU
	}
	awG = awl + 1
	if 2 < uint32(awk) {
		bq = H0
		n3 = H1
		V9 = H2
		H3 = bp
		Wa = V4
		b6 = awG
		goto i9
	}
	if uint32(xq+9) < uint32(HQ) {
		awi = H1
		bwS = H0
		xq = bp
		bwT = H2
		awj = bw1
		bwU = V8
		awk = awk + 1
		bwV = awn
		awl = awG
		bwW = xr
		goto Sa
	}
	bq = H0
	n3 = H1
	V9 = H2
	H3 = bp
	Wa = V4
	b6 = awG
i9:
	goto SB
dj:
	bw8 = nU + bw3<<2
	awq = *(*int32)(unsafe.Add(a, uint32(bw8)))
	*(*int32)(unsafe.Add(a, uint32(bw8))) = bp
	bw9 = 1060
	bxa = 0
	awr = d + awq&e
	cBN = int32(*(*uint8)(unsafe.Add(a, uint32(awr+xs))))
	if base.B2i32(awq == bp)|base.B2i32(bw2 != cBN) != 0 {
		awE = bxa
		awF = bw9
		goto dm
	}
	aws = bp - awq
	if uint32(bp) < uint32(df) {
		goto SV
	}
	bxb = df
SW:
	if uint32(bxb) < uint32(aws) {
		awE = bxa
		awF = bw9
		goto dm
	}
	bxc = cK + xr
	awt = 960
	HY = 0
SX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bxd = HY + cK
	if uint32(bxc-4) < uint32(bxd) {
		goto ja
	}
	cBO = *(*int32)(unsafe.Add(a, uint32(bxd)))
	cBP = *(*int32)(unsafe.Add(a, uint32(HY+awr)))
	if cBO != cBP {
		goto ja
	}
	awt = awt + 540
	HY = HY + 4
	goto SX
SY:
	xt = HX
	V5 = awp
SZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw7 = xt + cK
	if uint32(bw5) <= uint32(bw7) {
		goto jb
	}
	cBL = int32(*(*uint8)(unsafe.Add(a, uint32(xt+awo))))
	cBM = int32(*(*uint8)(unsafe.Add(a, uint32(bw7))))
	if cBL != cBM {
		goto jb
	}
	xt = xt + 1
	V5 = V5 + 135
	goto SZ
iZ:
	goto SY
S0:
	if base.B2i32(uint32(xt) < 4)|base.B2i32(uint32(V5) < 1061) != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(nU+bw3<<2))) = bp
	H0 = bwR
	H1 = xt
	H2 = 0
	V8 = V5
	goto dl
jb:
	goto S0
jc:
	H0 = bxu
	H1 = bxw
	H2 = bxv
	V8 = bxx
	goto dl
dm:
	bxu = 0
	bxv = awE
	bxw = xs
	bxx = awF
	goto jc
SV:
	bxb = bp
	goto SW
S1:
	awu = awt
	xu = HY
S2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bxe = xu + cK
	if uint32(bxc) <= uint32(bxe) {
		goto jd
	}
	cBQ = int32(*(*uint8)(unsafe.Add(a, uint32(xu+awr))))
	cBR = int32(*(*uint8)(unsafe.Add(a, uint32(bxe))))
	if cBQ != cBR {
		goto jd
	}
	awu = awu + 135
	xu = xu + 1
	goto S2
ja:
	goto S1
S3:
	if uint32(xu) < 4 {
		goto je
	}
	bxf = (base.I32_clz(aws)^31)*-30 + awu
	if uint32(bxf) <= 1060 {
		goto je
	}
	H0 = aws
	H1 = xu
	H2 = 0
	V8 = bxf
	goto dl
jd:
	goto S3
je:
	V6 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bxg = *(*int32)(unsafe.Add(a, uint32(V6)+24))
	bxh = *(*int32)(unsafe.Add(a, uint32(V6)+20))
	if uint32(bxg) < uint32(int32(uint32(bxh)>>7)) {
		goto S4
	}
	cBS = *(*int32)(unsafe.Add(a, uint32(cK)))
	bxi = 0
	bxj = 1
	nZ = bxi
	n0 = bxi
	n1 = xs
	hQ = 1060
	V7 = int32(uint32(cBS*506832829)>>17) & 32766
	n2 = bxg
	bxk = bxh
S5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bxj&1 == 0 {
		bxu = nZ
		bxv = n0
		bxw = n1
		bxx = hQ
		goto jc
	}
	bxl = bxk + 1
	*(*int32)(unsafe.Add(a, uint32(V6)+20)) = bxl
	cBT = *(*int32)(unsafe.Add(a, uint32(HW)+28))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(cBT+V7))))
	if base.B2i32(eG == 0)|base.B2i32(uint32(xr) < uint32(eG)) != 0 {
		xv = nZ
		xw = n0
		xx = n1
		xy = hQ
		xz = n2
		goto R
	}
	awv = *(*int32)(unsafe.Add(a, uint32(HW)))
	cBU = *(*int32)(unsafe.Add(a, uint32(awv)+164))
	bxm = eG << 2
	cBV = *(*int32)(unsafe.Add(a, uint32(awv+bxm)+32))
	cBW = *(*int32)(unsafe.Add(a, uint32(HW)+24))
	bxn = int32(*(*uint16)(unsafe.Add(a, uint32(cBW+V7<<1))))
	aww = cBU + cBV + bxn*eG
	bxo = aww + eG
	bxp = 0
	HZ = bxp
	awx = eG * 6
	awy = -960
	awz = bxp - bxm
S6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bxq = HZ + aww
	if uint32(bxo-4) < uint32(bxq) {
		goto jf
	}
	cBX = *(*int32)(unsafe.Add(a, uint32(bxq)))
	cBY = *(*int32)(unsafe.Add(a, uint32(HZ+cK)))
	if cBX != cBY {
		goto jf
	}
	HZ = HZ + 4
	awx = awx - 24
	awy = awy - 540
	awz = awz + 16
	goto S6
S4:
	awE = 0
	awF = 1060
	goto dm
R:
	bxj = 0
	nZ = xv
	n0 = xw
	n1 = xx
	hQ = xy
	V7 = V7 + 1
	n2 = xz
	bxk = bxl
	goto S5
S7:
	hR = HZ
	awA = awx
	awB = awy
	awC = awz
S8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bxr = hR + aww
	if uint32(bxo) <= uint32(bxr) {
		goto jg
	}
	cBZ = int32(*(*uint8)(unsafe.Add(a, uint32(hR+cK))))
	cB0 = int32(*(*uint8)(unsafe.Add(a, uint32(bxr))))
	if cBZ != cB0 {
		goto jg
	}
	hR = hR + 1
	awA = awA - 6
	awB = awB - 135
	awC = awC + 4
	goto S8
jf:
	goto S7
S9:
	if hR == 0 {
		xv = nZ
		xw = n0
		xx = n1
		xy = hQ
		xz = n2
		goto R
	}
	cB1 = *(*int32)(unsafe.Add(a, uint32(HW)+8))
	if uint32(cB1+hR) <= uint32(eG) {
		xv = nZ
		xw = n0
		xx = n1
		xy = hQ
		xz = n2
		goto R
	}
	c7U = *(*int64)(unsafe.Add(a, uint32(HW)+16))
	cB2 = int32(*(*uint8)(unsafe.Add(a, uint32(eG+awv))))
	awD = int32(int64(V4+bwa+bxn) + int64((base.I32_wrap_i64(int64(uint64(c7U)>>(uint(base.I64_extend_i32_u(awA))%64)))&63-awC)<<(uint(cB2)%32)))
	if uint32(bwj) < uint32(awD) {
		xv = nZ
		xw = n0
		xx = n1
		xy = hQ
		xz = n2
		goto R
	}
	bxs = (base.I32_clz(awD)^31)*-30 - awB
	if uint32(bxs) < uint32(hQ) {
		xv = nZ
		xw = n0
		xx = n1
		xy = hQ
		xz = n2
		goto R
	}
	bxt = n2 + 1
	*(*int32)(unsafe.Add(a, uint32(V6)+24)) = bxt
	xv = awD
	xw = eG - hR
	xx = hR
	xy = bxs
	xz = bxt
	goto R
jg:
	goto S9
SU:
	bxy = xq + avW
	if uint32(bxy) < uint32(df) {
		goto Ta
	}
	bxz = df
Tb:
	bq = bwS
	n3 = awi
	V9 = bwT
	H3 = xq
	Wa = bxz
	b6 = awl
	goto i9
Ta:
	bxz = bxy
	goto Tb
i7:
	hS = bq + 15
	goto ba
SC:
	hS = int32(base.Ui32(int32(158663784))>>(uint(bxD<<2)%32)) & 15
	goto ba
SD:
	hS = int32(base.Ui32(int32(266017486))>>(uint(bxE<<2)%32)) & 15
	goto ba
SE:
	Wb = 1
	H5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bxH = 2
	Wc = int32(int64(H4-bxF)+int64(Wb<<(uint(H5+bxH)%32))) - 16
	awH = base.I32_clz(Wc) ^ 31 - Wb
	bxI = int32(uint32(Wc)>>(uint(awH)%32)) & Wb
	bxJ = -1
	bxK = awH - H5
	awI = int32(int64(Wc&int32(int64(bxJ<<(uint(H5)%32))^int64(bxJ))+bxG)+int64((bxI|bxK<<(uint(Wb)%32)+65534)<<(uint(H5)%32))) | bxK<<10
	bxL = int32(uint32(Wc-(bxI|bxH)<<(uint(awH)%32)) >> (uint(H5) % 32))
	goto SF
SG:
	bxM = 2
	bxN = b6 - bxM
	bxO = 1
	bxP = base.I32_clz(bxN) ^ 31 - bxO
	n4 = bxP<<(uint(bxO)%32) + int32(uint32(bxN)>>(uint(bxP)%32)) + bxM
	goto ca
SH:
	bxQ = 22
	goto SI
SJ:
	bxR = xA - 6
	bxS = 1
	bxT = base.I32_clz(bxR) ^ 31 - bxS
	n5 = bxT<<(uint(bxS)%32) + int32(uint32(bxR)>>(uint(bxT)%32)) + 4
	goto dk
SK:
	bxW = n5 << 3 & 64
	goto SL
SM:
	H6 = Wd
	goto SN
SO:
	bxY = Wd - bq<<2
	if uint32(bxY) < uint32(awK) {
		goto Tc
	}
	awL = bxY
Td:
	if uint32(H6) < uint32(awL) {
		goto Te
	}
	bxZ = awL
Tf:
	We = bxZ
	goto SP
Tc:
	awL = awK
	goto Td
Te:
	bxZ = H6
	goto Tf
SQ:
	bx0 = We
	goto SR
ST:
	bwb = Wd
	hO = hO + 16
	bwc = 0
	avX = n3<<1 + VY + H3
	goto zB
R2:
	bx2 = R + 17
	if uint32(bx2) < uint32(HR) {
		goto Tg
	}
	bx3 = HR
Th:
	xB = H8
	awN = awM
Ti:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bx3) <= uint32(xB) {
		R = xB
		xi = awN
		goto cZ
	}
	c7X = *(*int64)(unsafe.Add(a, uint32(d+xB&e)))
	*(*int32)(unsafe.Add(a, uint32(nU+base.I32_wrap_i64(int64(uint64(c7X*8922571613522624512)>>48))<<2))) = xB
	bx4 = 4
	xB = xB + bx4
	awN = awN + bx4
	goto Ti
Tg:
	bx3 = bx2
	goto Th
R3:
	bx6 = bx5
	goto R4
zr:
	awQ = Ia
	goto zs
zt:
	Wf = 64
	goto zu
dn:
	if uint32(ap) < uint32(xD) {
		goto Tj
	}
	byj = xD
Tk:
	n6 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(hT)+8)) = byb
	byk = 8
	*(*int32)(unsafe.Add(a, uint32(hT)+12)) = (byb + byk) & 65535
	byl = hV + awS
	bym = 4
	cCm = *(*int32)(unsafe.Add(a, uint32(hT+byk+int32(uint32(ap)>>1)&bym)))
	xG = awX
	n7 = aw0
	hW = awZ
	xH = awY & 255
	Wh = 0
Tl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Wh != 2 {
		goto Tm
	}
	*(*int32)(unsafe.Add(a, uint32(n6+cCm<<2))) = ap
	if 1061 <= uint32(hW) {
		goto Tn
	}
	bza = 1
	axw = xE + bza
	Is = ap + bza
	if uint32(Is) <= uint32(awR) {
		ap = Is
		xE = axw
		goto cY
	}
	if uint32(Wf<<2+awR) < uint32(Is) {
		goto To
	}
	bze = ap + 9
	if uint32(bze) < uint32(Ia) {
		goto Tp
	}
	bzf = Ia
Tq:
	ob = Is
	axy = axw
Tr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bzf) <= uint32(ob) {
		ap = ob
		xE = axy
		goto cY
	}
	c74 = *(*int64)(unsafe.Add(a, uint32(d+ob&e)))
	axz = 2
	*(*int32)(unsafe.Add(a, uint32(n6+(base.I32_wrap_i64(int64(uint64(c74*8922571613522624512)>>48))+ob&8)&65535<<(uint(axz)%32)))) = ob
	ob = ob + axz
	axy = axy + axz
	goto Tr
jh:
	awX = byi
	awY = awT
	awZ = byc
	aw0 = 0
	goto dn
ji:
	byi = 0
	goto jh
zw:
	awS = H9 - ap
	hV = d + ap&e
	awT = int32(*(*uint8)(unsafe.Add(a, uint32(hV))))
	c7Z = *(*int64)(unsafe.Add(a, uint32(hV)))
	byb = base.I32_wrap_i64(int64(uint64(c7Z*8922571613522624512) >> 48))
	byc = 1060
	byd = *(*int32)(unsafe.Add(a, uint32(c)))
	bye = ap - byd
	if uint32(ap) <= uint32(bye) {
		goto ji
	}
	awU = d + bye&e
	cCf = int32(*(*uint8)(unsafe.Add(a, uint32(awU))))
	if cCf != awT&255 {
		goto ji
	}
	byf = hV + awS
	Ib = 0
	awV = 975
Ts:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	byg = Ib + hV
	if uint32(byf-4) < uint32(byg) {
		goto jj
	}
	cCg = *(*int32)(unsafe.Add(a, uint32(byg)))
	cCh = *(*int32)(unsafe.Add(a, uint32(Ib+awU)))
	if cCg != cCh {
		goto jj
	}
	Ib = Ib + 4
	awV = awV + 540
	goto Ts
Tt:
	xF = Ib
	Wg = awV
Tu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	awW = xF + hV
	if uint32(byf) <= uint32(awW) {
		goto jk
	}
	cCi = int32(*(*uint8)(unsafe.Add(a, uint32(xF+awU))))
	cCj = int32(*(*uint8)(unsafe.Add(a, uint32(awW))))
	if cCi != cCj {
		goto jk
	}
	xF = xF + 1
	Wg = Wg + 135
	goto Tu
jj:
	goto Tt
Tv:
	byh = 0
	if uint32(xF) < 4 {
		byi = byh
		goto jh
	}
	if uint32(Wg) < 1061 {
		awX = byh
		awY = awT
		awZ = byc
		aw0 = 0
		goto dn
	}
	cCk = int32(*(*uint8)(unsafe.Add(a, uint32(awW))))
	awX = byd
	awY = cCk
	awZ = Wg
	aw0 = xF
	goto dn
jk:
	goto Tv
Tj:
	byj = ap
	goto Tk
Tm:
	byn = 2
	cCn = *(*int32)(unsafe.Add(a, uint32(hT+8+Wh<<(uint(byn)%32))))
	aw1 = *(*int32)(unsafe.Add(a, uint32(n6+cCn<<(uint(byn)%32))))
	aw2 = d + aw1&e
	cCo = int32(*(*uint8)(unsafe.Add(a, uint32(aw2+n7))))
	if base.B2i32(xH != cCo)|base.B2i32(aw1 == ap) != 0 {
		Id = xG
		Ie = n7
		If = hW
		Ig = xH
		goto bb
	}
	aw3 = ap - aw1
	if uint32(byj) < uint32(aw3) {
		Id = xG
		Ie = n7
		If = hW
		Ig = xH
		goto bb
	}
	Ic = 0
	aw4 = 960
Tw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	byo = Ic + hV
	if uint32(byl-bym) < uint32(byo) {
		goto jl
	}
	cCp = *(*int32)(unsafe.Add(a, uint32(byo)))
	cCq = *(*int32)(unsafe.Add(a, uint32(Ic+aw2)))
	if cCp != cCq {
		goto jl
	}
	Ic = Ic + 4
	aw4 = aw4 + 540
	goto Tw
bb:
	xG = Id
	n7 = Ie
	hW = If
	xH = Ig
	Wh = Wh + 1
	goto Tl
Tx:
	xI = Ic
	aw5 = aw4
Ty:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw6 = xI + hV
	if uint32(byl) <= uint32(aw6) {
		goto jm
	}
	cCr = int32(*(*uint8)(unsafe.Add(a, uint32(xI+aw2))))
	cCs = int32(*(*uint8)(unsafe.Add(a, uint32(aw6))))
	if cCr != cCs {
		goto jm
	}
	xI = xI + 1
	aw5 = aw5 + 135
	goto Ty
jl:
	goto Tx
Tz:
	if uint32(xI) < 4 {
		Id = xG
		Ie = n7
		If = hW
		Ig = xH
		goto bb
	}
	byp = (base.I32_clz(aw3)^31)*-30 + aw5
	if uint32(byp) <= uint32(hW) {
		Id = xG
		Ie = n7
		If = hW
		Ig = xH
		goto bb
	}
	cCt = int32(*(*uint8)(unsafe.Add(a, uint32(aw6))))
	Id = aw3
	Ie = xI
	If = byp
	Ig = cCt
	goto bb
jm:
	goto Tz
Tn:
	byq = *(*int32)(unsafe.Add(a, uint32(c)))
	byr = xG
	aw7 = n7
	bys = hW
	Wi = ap
	aw8 = xE
	byt = awS
	aw9 = 0
TA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axa = 1
	b7 = Wi + axa
	hX = d + b7&e
	byu = aw7 - axa
	Ih = byt - axa
	if uint32(byu) < uint32(Ih) {
		goto TB
	}
	byv = Ih
TC:
	cCu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cCu < 5 {
		goto TD
	}
	Ii = 0
TE:
	axb = int32(*(*uint8)(unsafe.Add(a, uint32(hX+Ii))))
	c70 = *(*int64)(unsafe.Add(a, uint32(hX)))
	byw = base.I32_wrap_i64(int64(uint64(c70*8922571613522624512) >> 48))
	byx = 1060
	byy = b7 - byq
	if uint32(b7) <= uint32(byy) {
		goto jn
	}
	axc = d + byy&e
	cCv = int32(*(*uint8)(unsafe.Add(a, uint32(axc+Ii))))
	if axb != cCv {
		goto jn
	}
	byz = hX + Ih
	Ij = 0
	axd = 975
TF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	byA = Ij + hX
	if uint32(byz-4) < uint32(byA) {
		goto jo
	}
	cCw = *(*int32)(unsafe.Add(a, uint32(byA)))
	cCx = *(*int32)(unsafe.Add(a, uint32(Ij+axc)))
	if cCw != cCx {
		goto jo
	}
	Ij = Ij + 4
	axd = axd + 540
	goto TF
TG:
	byI = xM + cCe
	if uint32(byI) < uint32(xD) {
		goto TH
	}
	axq = xD
TI:
	cCJ = base.B2i32(uint32(axq+bx8) < uint32(br))
	if uint32(axq+bx8) < uint32(br) {
		goto jp
	}
	byJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if br == byJ {
		Ip = 0
		goto jq
	}
	byK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if byK == br {
		h0 = 1
		goto bc
	}
	byL = br + 3
	byM = byL - byJ
	if uint32(byM) <= 6 {
		goto TJ
	}
	byN = byL - byK
	if uint32(byN) <= 6 {
		goto TK
	}
	cCK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cCK == br {
		h0 = 2
		goto bc
	}
	cCL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br != cCL {
		goto jp
	}
	h0 = 3
bc:
	if base.B2i32(h0 == 0)|cCJ != 0 {
		Ip = h0
		goto jq
	}
	cCM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cCM
	c71 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c71
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	Ip = h0
jq:
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(hU))) = b9
	byO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	byP = byO + 16
	if uint32(byP) <= uint32(Ip) {
		goto TL
	}
	axs = Ip
	byU = 0
TM:
	*(*int32)(unsafe.Add(a, uint32(hU)+8)) = byU
	*(*uint16)(unsafe.Add(a, uint32(hU)+14)) = uint16(axs)
	cCN = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cCN + b9
	if uint32(b9) <= 5 {
		n8 = b9
		goto cb
	}
	if uint32(b9) <= 129 {
		goto TN
	}
	if uint32(b9) <= 2113 {
		n8 = base.I32_clz(b9-66) ^ 31 + 10
		goto cb
	}
	if uint32(b9) < 6210 {
		n8 = 21
		goto cb
	}
	if uint32(b9) < 22594 {
		goto TO
	}
	byZ = 23
TP:
	n8 = byZ
cb:
	if uint32(b8) <= 9 {
		n9 = b8 - 2
		goto do
	}
	if uint32(b8) <= 133 {
		goto TQ
	}
	if 2117 < uint32(b8) {
		n9 = 23
		goto do
	}
	n9 = base.I32_clz(b8-70) ^ 31 + 12
do:
	if axs&1023|base.B2i32(7 < uint32(n8&65535))|base.B2i32(15 < uint32(n9&65535)) == 0 {
		goto TR
	}
	by3 = 65528
	axt = 3
	by4 = int32(uint32(n8&by3)>>(uint(axt)%32))*axt + int32(uint32(n9&by3)>>(uint(axt)%32))
	by5 = by4<<6 + int32(base.Ui32(int32(5377344))>>(uint(by4<<1)%32))&192 - -64
TS:
	cCO = by5 | (n9&7 | n8<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(hU)+12)) = uint16(cCO)
	Wn = b8 + xM
	if uint32(Wn) < uint32(awQ) {
		goto TT
	}
	Ir = awQ
TU:
	by6 = 2
	axu = xM + by6
	if uint32(br) < uint32(int32(uint32(b8)>>(uint(by6)%32))) {
		goto TV
	}
	Wo = axu
TW:
	if uint32(Ir) < uint32(Wo) {
		goto TX
	}
	by9 = Ir
TY:
	xN = Wo
TZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if by9 == xN {
		goto T0
	}
	c72 = *(*int64)(unsafe.Add(a, uint32(d+xN&e)))
	*(*int32)(unsafe.Add(a, uint32(n6+(base.I32_wrap_i64(int64(uint64(c72*8922571613522624512)>>48))+xN&8)&65535<<2))) = xN
	xN = xN + 1
	goto TZ
TB:
	byv = byu
	goto TC
TD:
	Ii = byv
	goto TE
dp:
	if uint32(b7) < uint32(xD) {
		goto T1
	}
	byB = xD
T2:
	*(*int32)(unsafe.Add(a, uint32(hT)+8)) = byw
	byC = 8
	*(*int32)(unsafe.Add(a, uint32(hT)+12)) = (byw + byC) & 65535
	byD = hX + Ih
	byE = 4
	cCB = *(*int32)(unsafe.Add(a, uint32(hT+byC+int32(uint32(b7)>>1)&byE)))
	eH = axf
	hY = axg
	hZ = axi
	Wk = 0
	xK = axh
T3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Wk != 2 {
		goto T4
	}
	*(*int32)(unsafe.Add(a, uint32(n6+cCB<<2))) = b7
	if uint32(hY) < uint32(bys+175) {
		goto T5
	}
	axp = aw8 + 1
	if 2 < uint32(aw9) {
		b8 = eH
		xM = b7
		br = hZ
		b9 = axp
		goto jr
	}
	if uint32(Wi+9) < uint32(H9) {
		byr = hZ
		aw7 = eH
		bys = hY
		Wi = b7
		aw8 = axp
		byt = Ih
		aw9 = aw9 + 1
		goto TA
	}
	b8 = eH
	xM = b7
	br = hZ
	b9 = axp
jr:
	goto TG
jn:
	axf = Ii
	axg = byx
	axh = axb
	axi = 0
	goto dp
T6:
	xJ = Ij
	Wj = axd
T7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axe = xJ + hX
	if uint32(byz) <= uint32(axe) {
		goto js
	}
	cCy = int32(*(*uint8)(unsafe.Add(a, uint32(xJ+axc))))
	cCz = int32(*(*uint8)(unsafe.Add(a, uint32(axe))))
	if cCy != cCz {
		goto js
	}
	xJ = xJ + 1
	Wj = Wj + 135
	goto T7
jo:
	goto T6
T8:
	if base.B2i32(uint32(xJ) < 4)|base.B2i32(uint32(Wj) < 1061) != 0 {
		axf = Ii
		axg = byx
		axh = axb
		axi = 0
		goto dp
	}
	cCA = int32(*(*uint8)(unsafe.Add(a, uint32(axe))))
	axf = xJ
	axg = Wj
	axh = cCA
	axi = byq
	goto dp
js:
	goto T8
T1:
	byB = b7
	goto T2
T4:
	byF = 2
	cCC = *(*int32)(unsafe.Add(a, uint32(hT+8+Wk<<(uint(byF)%32))))
	axj = *(*int32)(unsafe.Add(a, uint32(n6+cCC<<(uint(byF)%32))))
	axk = d + axj&e
	cCD = int32(*(*uint8)(unsafe.Add(a, uint32(axk+eH))))
	if base.B2i32(xK != cCD)|base.B2i32(axj == b7) != 0 {
		Il = eH
		Im = hY
		In = hZ
		Io = xK
		goto bd
	}
	axl = b7 - axj
	if uint32(byB) < uint32(axl) {
		Il = eH
		Im = hY
		In = hZ
		Io = xK
		goto bd
	}
	Ik = 0
	axm = 960
T9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	byG = Ik + hX
	if uint32(byD-byE) < uint32(byG) {
		goto jt
	}
	cCE = *(*int32)(unsafe.Add(a, uint32(byG)))
	cCF = *(*int32)(unsafe.Add(a, uint32(Ik+axk)))
	if cCE != cCF {
		goto jt
	}
	Ik = Ik + 4
	axm = axm + 540
	goto T9
bd:
	eH = Il
	hY = Im
	hZ = In
	Wk = Wk + 1
	xK = Io
	goto T3
Ua:
	xL = Ik
	axn = axm
Ub:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axo = xL + hX
	if uint32(byD) <= uint32(axo) {
		goto ju
	}
	cCG = int32(*(*uint8)(unsafe.Add(a, uint32(xL+axk))))
	cCH = int32(*(*uint8)(unsafe.Add(a, uint32(axo))))
	if cCG != cCH {
		goto ju
	}
	xL = xL + 1
	axn = axn + 135
	goto Ub
jt:
	goto Ua
Uc:
	if uint32(xL) < 4 {
		Il = eH
		Im = hY
		In = hZ
		Io = xK
		goto bd
	}
	byH = (base.I32_clz(axl)^31)*-30 + axn
	if uint32(byH) <= uint32(hY) {
		Il = eH
		Im = hY
		In = hZ
		Io = xK
		goto bd
	}
	cCI = int32(*(*uint8)(unsafe.Add(a, uint32(axo))))
	Il = xL
	Im = byH
	In = axl
	Io = cCI
	goto bd
ju:
	goto Uc
T5:
	b8 = aw7
	xM = Wi
	br = byr
	b9 = aw8
	goto jr
jp:
	h0 = br + 15
	goto bc
TH:
	axq = byI
	goto TI
TJ:
	h0 = int32(base.Ui32(int32(158663784))>>(uint(byM<<2)%32)) & 15
	goto bc
TK:
	h0 = int32(base.Ui32(int32(266017486))>>(uint(byN<<2)%32)) & 15
	goto bc
TL:
	Wl = 1
	Iq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	byQ = 2
	Wm = int32(int64(Ip-byO)+int64(Wl<<(uint(Iq+byQ)%32))) - 16
	axr = base.I32_clz(Wm) ^ 31 - Wl
	byR = int32(uint32(Wm)>>(uint(axr)%32)) & Wl
	byS = -1
	byT = axr - Iq
	axs = int32(int64(Wm&int32(int64(byS<<(uint(Iq)%32))^int64(byS))+byP)+int64((byR|byT<<(uint(Wl)%32)+65534)<<(uint(Iq)%32))) | byT<<10
	byU = int32(uint32(Wm-(byR|byQ)<<(uint(axr)%32)) >> (uint(Iq) % 32))
	goto TM
TN:
	byV = 2
	byW = b9 - byV
	byX = 1
	byY = base.I32_clz(byW) ^ 31 - byX
	n8 = byY<<(uint(byX)%32) + int32(uint32(byW)>>(uint(byY)%32)) + byV
	goto cb
TO:
	byZ = 22
	goto TP
TQ:
	by0 = b8 - 6
	by1 = 1
	by2 = base.I32_clz(by0) ^ 31 - by1
	n9 = by2<<(uint(by1)%32) + int32(uint32(by0)>>(uint(by2)%32)) + 4
	goto do
TR:
	by5 = n9 << 3 & 64
	goto TS
TT:
	Ir = Wn
	goto TU
TV:
	by7 = Wn - br<<2
	if uint32(by7) < uint32(axu) {
		goto Ud
	}
	axv = by7
Ue:
	if uint32(Ir) < uint32(axv) {
		goto Uf
	}
	by8 = axv
Ug:
	Wo = by8
	goto TW
Ud:
	axv = axu
	goto Ue
Uf:
	by8 = Ir
	goto Ug
TX:
	by9 = Wo
	goto TY
T0:
	bx9 = Wn
	bya = 0
	hU = hU + 16
	awR = b8<<1 + Wf + xM
	goto zv
To:
	bzb = ap + 17
	if uint32(bzb) < uint32(Ia) {
		goto Uh
	}
	bzc = Ia
Ui:
	oa = Is
	axx = axw
Uj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bzc) <= uint32(oa) {
		ap = oa
		xE = axx
		goto cY
	}
	c73 = *(*int64)(unsafe.Add(a, uint32(d+oa&e)))
	*(*int32)(unsafe.Add(a, uint32(n6+(base.I32_wrap_i64(int64(uint64(c73*8922571613522624512)>>48))+oa&8)&65535<<2))) = oa
	bzd = 4
	oa = oa + bzd
	axx = axx + bzd
	goto Uj
Uh:
	bzc = bzb
	goto Ui
Tp:
	bzf = bze
	goto Tq
zl:
	axA = Iu
	goto zm
zn:
	Wp = 64
	goto zo
dq:
	if uint32(bzo) < uint32(dg) {
		goto Uk
	}
	bzz = dg
Ul:
	if uint32(Q) < uint32(dg) {
		goto Um
	}
	bzA = dg
Un:
	Iw = *(*int32)(unsafe.Add(a, uint32(bzh+axI<<2)))
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bzB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Wt = 0
	axR = base.I32_wrap_i64(int64(uint64(ceT*8922571613522624512) >> 47))
Uo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Wt != 16 {
		goto Up
	}
	bzC = dh + Wq
	bzD = *(*int32)(unsafe.Add(a, uint32(xO|int32(uint32(Q)>>1)&12)))
	oc = axN
	h3 = axQ
	h4 = axO
	xR = axP & 255
	Wu = 0
Uq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Wu != 4 {
		goto Ur
	}
	bzH = 0
	if h4 != 1060 {
		bzV = oc
		bzW = h3
		ax7 = h4
		bzX = bzH
		goto jv
	}
	Wv = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bzI = *(*int32)(unsafe.Add(a, uint32(Wv)+24))
	bzJ = *(*int32)(unsafe.Add(a, uint32(Wv)+20))
	if uint32(bzI) < uint32(int32(uint32(bzJ)>>7)) {
		goto Us
	}
	bzK = 1
	od = oc
	oe = h3
	h5 = 1060
	of = bzH
	Ww = int32(uint32(base.I32_wrap_i64(ceT)*506832829)>>17) & 32766
	bzL = bzJ
	og = bzI
Ut:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bzK&1 == 0 {
		bzV = od
		bzW = oe
		ax7 = h5
		bzX = of
		goto jv
	}
	bzM = bzL + 1
	*(*int32)(unsafe.Add(a, uint32(Wv)+20)) = bzM
	cDc = *(*int32)(unsafe.Add(a, uint32(Iw)+28))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cDc+Ww))))
	if base.B2i32(eI == 0)|base.B2i32(uint32(Wq) < uint32(eI)) != 0 {
		xT = od
		xU = oe
		xV = h5
		xW = of
		xX = og
		goto S
	}
	axY = *(*int32)(unsafe.Add(a, uint32(Iw)))
	cDd = *(*int32)(unsafe.Add(a, uint32(axY)+164))
	bzN = eI << 2
	cDe = *(*int32)(unsafe.Add(a, uint32(axY+bzN)+32))
	cDf = *(*int32)(unsafe.Add(a, uint32(Iw)+24))
	bzO = int32(*(*uint16)(unsafe.Add(a, uint32(cDf+Ww<<1))))
	axZ = cDd + cDe + bzO*eI
	bzP = axZ + eI
	bzQ = 0
	IC = bzQ
	ax0 = eI * 6
	ax1 = -960
	ax2 = bzQ - bzN
Uu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bzR = IC + axZ
	if uint32(bzP-4) < uint32(bzR) {
		goto jw
	}
	cDg = *(*int32)(unsafe.Add(a, uint32(bzR)))
	cDh = *(*int32)(unsafe.Add(a, uint32(IC+dh)))
	if cDg != cDh {
		goto jw
	}
	IC = IC + 4
	ax0 = ax0 - 24
	ax1 = ax1 - 540
	ax2 = ax2 + 16
	goto Uu
dr:
	axN = axM
	axO = bzt
	axP = axF
	axQ = 0
	goto dq
zq:
	axE = 0
	bzo = Q + axC
	Wq = It - Q
	dh = d + Q&e
	axF = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	cCT = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cCT == axE {
		goto Uv
	}
	axG = 0
	if Q == axG {
		goto Uw
	}
	bzq = 1
	bzr = int32(*(*uint8)(unsafe.Add(a, uint32(d+(Q-bzq)&e))))
	if Q == bzq {
		axH = axG
		Wr = bzr
		goto jx
	}
	cCU = int32(*(*uint8)(unsafe.Add(a, uint32(d+(Q-2)&e))))
	axH = cCU
	Wr = bzr
jx:
	cCV = int32(*(*uint8)(unsafe.Add(a, uint32(axH+bzi))))
	cCW = int32(*(*uint8)(unsafe.Add(a, uint32(Wr+D))))
	cCX = int32(*(*uint8)(unsafe.Add(a, uint32(bzj+(cCV|cCW)))))
	bzs = Wr
	axI = cCX
Ux:
	ceT = *(*int64)(unsafe.Add(a, uint32(dh)))
	bzt = 1060
	bzu = *(*int32)(unsafe.Add(a, uint32(c)))
	bzv = Q - bzu
	if uint32(Q) <= uint32(bzv) {
		axM = axE
		goto dr
	}
	axJ = d + bzv&e
	cCY = int32(*(*uint8)(unsafe.Add(a, uint32(axJ))))
	if cCY != axF&255 {
		axM = axE
		goto dr
	}
	bzw = dh + Wq
	Iv = 0
	axK = 975
Uy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bzx = Iv + dh
	if uint32(bzw-4) < uint32(bzx) {
		goto jy
	}
	cCZ = *(*int32)(unsafe.Add(a, uint32(bzx)))
	cC0 = *(*int32)(unsafe.Add(a, uint32(Iv+axJ)))
	if cCZ != cC0 {
		goto jy
	}
	Iv = Iv + 4
	axK = axK + 540
	goto Uy
Uv:
	bzp = 0
	bzs = bzp
	axI = bzp
	goto Ux
Uw:
	axH = axG
	Wr = 0
	goto jx
Uz:
	xQ = Iv
	Ws = axK
UA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axL = xQ + dh
	if uint32(bzw) <= uint32(axL) {
		goto jz
	}
	cC1 = int32(*(*uint8)(unsafe.Add(a, uint32(xQ+axJ))))
	cC2 = int32(*(*uint8)(unsafe.Add(a, uint32(axL))))
	if cC1 != cC2 {
		goto jz
	}
	xQ = xQ + 1
	Ws = Ws + 135
	goto UA
jy:
	goto Uz
UB:
	bzy = 0
	if uint32(xQ) < 4 {
		axM = bzy
		goto dr
	}
	if uint32(Ws) < 1061 {
		axN = bzy
		axO = bzt
		axP = axF
		axQ = 0
		goto dq
	}
	cC3 = int32(*(*uint8)(unsafe.Add(a, uint32(axL))))
	axN = bzu
	axO = Ws
	axP = cC3
	axQ = xQ
	goto dq
jz:
	goto UB
Uk:
	bzz = bzo
	goto Ul
Um:
	bzA = Q
	goto Un
Up:
	*(*int32)(unsafe.Add(a, uint32(Wt+xO))) = axR & 131071
	Wt = Wt + 4
	axR = axR + 8
	goto Uo
Ur:
	bzE = 2
	cC5 = *(*int32)(unsafe.Add(a, uint32(xO+Wu<<(uint(bzE)%32))))
	axS = *(*int32)(unsafe.Add(a, uint32(h2+cC5<<(uint(bzE)%32))))
	axT = d + axS&e
	cC6 = int32(*(*uint8)(unsafe.Add(a, uint32(axT+h3))))
	if base.B2i32(xR != cC6)|base.B2i32(axS == Q) != 0 {
		Iy = oc
		Iz = h3
		IA = h4
		IB = xR
		goto be
	}
	axU = Q - axS
	if uint32(bzA) < uint32(axU) {
		Iy = oc
		Iz = h3
		IA = h4
		IB = xR
		goto be
	}
	Ix = 0
	axV = 960
UC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bzF = Ix + dh
	if uint32(bzC-4) < uint32(bzF) {
		goto jA
	}
	cC7 = *(*int32)(unsafe.Add(a, uint32(bzF)))
	cC8 = *(*int32)(unsafe.Add(a, uint32(Ix+axT)))
	if cC7 != cC8 {
		goto jA
	}
	Ix = Ix + 4
	axV = axV + 540
	goto UC
be:
	oc = Iy
	h3 = Iz
	h4 = IA
	xR = IB
	Wu = Wu + 1
	goto Uq
UD:
	xS = Ix
	axW = axV
UE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	axX = xS + dh
	if uint32(bzC) <= uint32(axX) {
		goto jB
	}
	cC9 = int32(*(*uint8)(unsafe.Add(a, uint32(xS+axT))))
	cDa = int32(*(*uint8)(unsafe.Add(a, uint32(axX))))
	if cC9 != cDa {
		goto jB
	}
	xS = xS + 1
	axW = axW + 135
	goto UE
jA:
	goto UD
UF:
	if uint32(xS) < 4 {
		Iy = oc
		Iz = h3
		IA = h4
		IB = xR
		goto be
	}
	bzG = (base.I32_clz(axU)^31)*-30 + axW
	if uint32(bzG) <= uint32(h4) {
		Iy = oc
		Iz = h3
		IA = h4
		IB = xR
		goto be
	}
	cDb = int32(*(*uint8)(unsafe.Add(a, uint32(axX))))
	Iy = axU
	Iz = xS
	IA = bzG
	IB = cDb
	goto be
jB:
	goto UF
jC:
	bAZ = 1
	ayJ = xP + bAZ
	IT = Q + bAZ
	if uint32(IT) <= uint32(axD) {
		Q = IT
		xP = ayJ
		goto cX
	}
	if uint32(axD+Wp<<2) < uint32(IT) {
		goto UG
	}
	bA3 = Q + 9
	if uint32(bA3) < uint32(Iu) {
		goto UH
	}
	bA4 = Iu
UI:
	op = IT
	ayL = ayJ
UJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bA4) <= uint32(op) {
		Q = op
		xP = ayL
		goto cX
	}
	c8a = *(*int64)(unsafe.Add(a, uint32(d+op&e)))
	ayM = 2
	*(*int32)(unsafe.Add(a, uint32(h2+(base.I32_wrap_i64(int64(uint64(c8a*8922571613522624512)>>47))+op&24)&131071<<(uint(ayM)%32)))) = op
	op = op + ayM
	ayL = ayL + ayM
	goto UJ
jv:
	*(*int32)(unsafe.Add(a, uint32(h2+bzD<<2))) = Q
	if uint32(ax7) < 1061 {
		goto jC
	}
	bzY = *(*int32)(unsafe.Add(a, uint32(c)))
	bzZ = bzV
	ax8 = bzW
	bz0 = ax7
	bz1 = bzX
	xY = Q
	ax9 = 0
	aya = bzs
	ayb = xP
	bz2 = Wq
	bz3 = axI
UK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayc = 1
	bs = xY + ayc
	bz4 = bs + axC
	bz5 = ax8 - ayc
	xZ = bz2 - ayc
	if uint32(bz5) < uint32(xZ) {
		goto UL
	}
	bz6 = xZ
UM:
	cDm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cDm < 5 {
		goto UN
	}
	ID = 0
UO:
	cDn = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cDn != 0 {
		goto UP
	}
	bz8 = aya
	ayd = bz3
UQ:
	di = d + bs&e
	aye = int32(*(*uint8)(unsafe.Add(a, uint32(di+ID))))
	ceU = *(*int64)(unsafe.Add(a, uint32(di)))
	bz9 = 1060
	bAa = bs - bzY
	if uint32(bs) <= uint32(bAa) {
		goto jD
	}
	ayf = d + bAa&e
	cDr = int32(*(*uint8)(unsafe.Add(a, uint32(ayf+ID))))
	if cDr != aye&255 {
		goto jD
	}
	bAb = di + xZ
	IE = 0
	ayg = 975
UR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bAc = IE + di
	if uint32(bAb-4) < uint32(bAc) {
		goto jE
	}
	cDs = *(*int32)(unsafe.Add(a, uint32(bAc)))
	cDt = *(*int32)(unsafe.Add(a, uint32(ayf+IE)))
	if cDs != cDt {
		goto jE
	}
	IE = IE + 4
	ayg = ayg + 540
	goto UR
Us:
	*(*int32)(unsafe.Add(a, uint32(h2+bzD<<2))) = Q
	goto jC
S:
	bzK = 0
	od = xT
	oe = xU
	h5 = xV
	of = xW
	Ww = Ww + 1
	bzL = bzM
	og = xX
	goto Ut
US:
	h6 = IC
	ax3 = ax0
	ax4 = ax1
	ax5 = ax2
UT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bzS = h6 + axZ
	if uint32(bzP) <= uint32(bzS) {
		goto jF
	}
	cDi = int32(*(*uint8)(unsafe.Add(a, uint32(h6+dh))))
	cDj = int32(*(*uint8)(unsafe.Add(a, uint32(bzS))))
	if cDi != cDj {
		goto jF
	}
	h6 = h6 + 1
	ax3 = ax3 - 6
	ax4 = ax4 - 135
	ax5 = ax5 + 4
	goto UT
jw:
	goto US
UU:
	if h6 == 0 {
		xT = od
		xU = oe
		xV = h5
		xW = of
		xX = og
		goto S
	}
	cDk = *(*int32)(unsafe.Add(a, uint32(Iw)+8))
	if uint32(cDk+h6) <= uint32(eI) {
		xT = od
		xU = oe
		xV = h5
		xW = of
		xX = og
		goto S
	}
	c75 = *(*int64)(unsafe.Add(a, uint32(Iw)+16))
	cDl = int32(*(*uint8)(unsafe.Add(a, uint32(axY+eI))))
	ax6 = int32(int64(bzz+bzl+bzO) + int64((base.I32_wrap_i64(int64(uint64(c75)>>(uint(base.I64_extend_i32_u(ax3))%64)))&63-ax5)<<(uint(cDl)%32)))
	if uint32(bzB) < uint32(ax6) {
		xT = od
		xU = oe
		xV = h5
		xW = of
		xX = og
		goto S
	}
	bzT = (base.I32_clz(ax6)^31)*-30 - ax4
	if uint32(bzT) < uint32(h5) {
		xT = od
		xU = oe
		xV = h5
		xW = of
		xX = og
		goto S
	}
	bzU = og + 1
	*(*int32)(unsafe.Add(a, uint32(Wv)+24)) = bzU
	xT = ax6
	xU = h6
	xV = bzT
	xW = eI - h6
	xX = bzU
	goto S
jF:
	goto UU
UV:
	cDP = base.B2i32(uint32(WF+axB) < uint32(bt))
	if uint32(WF+axB) < uint32(bt) {
		goto jG
	}
	bAy = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt == bAy {
		IQ = 0
		goto jH
	}
	bAz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bAz == bt {
		ib = 1
		goto bf
	}
	bAA = bt + 3
	bAB = bAA - bAy
	if uint32(bAB) <= 6 {
		goto UW
	}
	bAC = bAA - bAz
	if uint32(bAC) <= 6 {
		goto UX
	}
	cDQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cDQ == bt {
		ib = 2
		goto bf
	}
	cDR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bt != cDR {
		goto jG
	}
	ib = 3
bf:
	if base.B2i32(ib == 0)|cDP != 0 {
		IQ = ib
		goto jH
	}
	cDS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cDS
	c77 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c77
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	IQ = ib
jH:
	*(*int32)(unsafe.Add(a, uint32(h1))) = ca
	*(*int32)(unsafe.Add(a, uint32(h1)+4)) = ol | WE<<25
	bAD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bAE = bAD + 16
	if uint32(bAE) <= uint32(IQ) {
		goto UY
	}
	ayF = IQ
	bAJ = 0
UZ:
	*(*int32)(unsafe.Add(a, uint32(h1)+8)) = bAJ
	*(*uint16)(unsafe.Add(a, uint32(h1)+14)) = uint16(ayF)
	x8 = ol + WE
	cDT = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cDT + ca
	if uint32(ca) <= 5 {
		om = ca
		goto cc
	}
	if uint32(ca) <= 129 {
		goto U0
	}
	if uint32(ca) <= 2113 {
		om = base.I32_clz(ca-66) ^ 31 + 10
		goto cc
	}
	if uint32(ca) < 6210 {
		om = 21
		goto cc
	}
	if uint32(ca) < 22594 {
		goto U1
	}
	bAO = 23
U2:
	om = bAO
cc:
	if uint32(x8) <= 9 {
		on = x8 - 2
		goto ds
	}
	if uint32(x8) <= 133 {
		goto U3
	}
	if 2117 < uint32(x8) {
		on = 23
		goto ds
	}
	on = base.I32_clz(x8-70) ^ 31 + 12
ds:
	if ayF&1023|base.B2i32(7 < uint32(om&65535))|base.B2i32(15 < uint32(on&65535)) == 0 {
		goto U4
	}
	bAS = 65528
	ayG = 3
	bAT = int32(uint32(om&bAS)>>(uint(ayG)%32))*ayG + int32(uint32(on&bAS)>>(uint(ayG)%32))
	bAU = bAT<<6 + int32(base.Ui32(int32(5377344))>>(uint(bAT<<1)%32))&192 - -64
U5:
	cDU = bAU | (on&7 | om<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(h1)+12)) = uint16(cDU)
	WI = ol + IP
	if uint32(WI) < uint32(axA) {
		goto U6
	}
	IS = axA
U7:
	bAV = 2
	ayH = IP + bAV
	if uint32(bt) < uint32(int32(uint32(ol)>>(uint(bAV)%32))) {
		goto U8
	}
	WJ = ayH
U9:
	if uint32(IS) < uint32(WJ) {
		goto Va
	}
	bAY = IS
Vb:
	x9 = WJ
Vc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bAY == x9 {
		goto Vd
	}
	c78 = *(*int64)(unsafe.Add(a, uint32(d+x9&e)))
	*(*int32)(unsafe.Add(a, uint32(h2+(base.I32_wrap_i64(int64(uint64(c78*8922571613522624512)>>47))+x9&24)&131071<<2))) = x9
	x9 = x9 + 1
	goto Vc
UL:
	bz6 = bz5
	goto UM
UN:
	ID = bz6
	goto UO
UP:
	cDo = int32(*(*uint8)(unsafe.Add(a, uint32(aya+bzi))))
	bz7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+xY&e))))
	cDp = int32(*(*uint8)(unsafe.Add(a, uint32(D+bz7))))
	cDq = int32(*(*uint8)(unsafe.Add(a, uint32(bzj+(cDo|cDp)))))
	bz8 = bz7
	ayd = cDq
	goto UQ
dt:
	if uint32(bs) < uint32(dg) {
		goto Ve
	}
	bAd = dg
Vf:
	if uint32(bz4) < uint32(dg) {
		goto Vg
	}
	Wy = dg
Vh:
	IF = *(*int32)(unsafe.Add(a, uint32(bzh+ayd<<2)))
	Wz = 0
	aym = base.I32_wrap_i64(int64(uint64(ceU*8922571613522624512) >> 47))
Vi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Wz != 16 {
		goto Vj
	}
	bAe = di + xZ
	cDx = *(*int32)(unsafe.Add(a, uint32(xO|int32(uint32(bs)>>1)&12)))
	h7 = ayi
	eJ = ayj
	h8 = ayl
	x1 = ayk & 255
	WA = 0
Vk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if WA != 4 {
		goto Vl
	}
	ayt = 0
	if h7 != 1060 {
		WD = h7
		IM = eJ
		IN = h8
		IO = ayt
		goto du
	}
	bAi = 1060
	WB = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bAj = *(*int32)(unsafe.Add(a, uint32(WB)+24))
	bAk = *(*int32)(unsafe.Add(a, uint32(WB)+20))
	if uint32(bAj) < uint32(int32(uint32(bAk)>>7)) {
		WD = bAi
		IM = eJ
		IN = h8
		IO = ayt
		goto du
	}
	bAl = 1
	h9 = bAi
	oh = eJ
	oi = h8
	oj = ayt
	WC = int32(uint32(base.I32_wrap_i64(ceU)*506832829)>>17) & 32766
	bAm = bAk
	ok = bAj
Vm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bAl&1 == 0 {
		WD = h9
		IM = oh
		IN = oi
		IO = oj
		goto du
	}
	bAn = bAm + 1
	*(*int32)(unsafe.Add(a, uint32(WB)+20)) = bAn
	cDF = *(*int32)(unsafe.Add(a, uint32(IF)+28))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cDF+WC))))
	if base.B2i32(eK == 0)|base.B2i32(uint32(xZ) < uint32(eK)) != 0 {
		x3 = h9
		x4 = oh
		x5 = oi
		x6 = oj
		x7 = ok
		goto T
	}
	ayu = *(*int32)(unsafe.Add(a, uint32(IF)))
	cDG = *(*int32)(unsafe.Add(a, uint32(ayu)+164))
	bAo = eK << 2
	cDH = *(*int32)(unsafe.Add(a, uint32(ayu+bAo)+32))
	cDI = *(*int32)(unsafe.Add(a, uint32(IF)+24))
	bAp = int32(*(*uint16)(unsafe.Add(a, uint32(cDI+WC<<1))))
	ayv = cDG + cDH + bAp*eK
	bAq = ayv + eK
	bAr = 0
	IL = bAr
	ayw = eK * 6
	ayx = -960
	ayy = bAr - bAo
Vn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bAs = IL + ayv
	if uint32(bAq-4) < uint32(bAs) {
		goto jI
	}
	cDJ = *(*int32)(unsafe.Add(a, uint32(bAs)))
	cDK = *(*int32)(unsafe.Add(a, uint32(IL+di)))
	if cDJ != cDK {
		goto jI
	}
	IL = IL + 4
	ayw = ayw - 24
	ayx = ayx - 540
	ayy = ayy + 16
	goto Vn
jD:
	ayi = bz9
	ayj = ID
	ayk = aye
	ayl = 0
	goto dt
Vo:
	x0 = IE
	Wx = ayg
Vp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ayh = x0 + di
	if uint32(bAb) <= uint32(ayh) {
		goto jJ
	}
	cDu = int32(*(*uint8)(unsafe.Add(a, uint32(ayf+x0))))
	cDv = int32(*(*uint8)(unsafe.Add(a, uint32(ayh))))
	if cDu != cDv {
		goto jJ
	}
	x0 = x0 + 1
	Wx = Wx + 135
	goto Vp
jE:
	goto Vo
Vq:
	if base.B2i32(uint32(x0) < 4)|base.B2i32(uint32(Wx) < 1061) != 0 {
		ayi = bz9
		ayj = ID
		ayk = aye
		ayl = 0
		goto dt
	}
	cDw = int32(*(*uint8)(unsafe.Add(a, uint32(ayh))))
	ayi = Wx
	ayj = x0
	ayk = cDw
	ayl = bzY
	goto dt
jJ:
	goto Vq
Ve:
	bAd = bs
	goto Vf
Vg:
	Wy = bz4
	goto Vh
Vj:
	*(*int32)(unsafe.Add(a, uint32(Wz+xO))) = aym & 131071
	Wz = Wz + 4
	aym = aym + 8
	goto Vi
Vl:
	bAf = 2
	cDy = *(*int32)(unsafe.Add(a, uint32(xO+WA<<(uint(bAf)%32))))
	ayn = *(*int32)(unsafe.Add(a, uint32(h2+cDy<<(uint(bAf)%32))))
	ayo = d + ayn&e
	cDz = int32(*(*uint8)(unsafe.Add(a, uint32(ayo+eJ))))
	if base.B2i32(x1 != cDz)|base.B2i32(ayn == bs) != 0 {
		IH = h7
		II = eJ
		IJ = h8
		IK = x1
		goto bg
	}
	ayp = bs - ayn
	if uint32(bAd) < uint32(ayp) {
		IH = h7
		II = eJ
		IJ = h8
		IK = x1
		goto bg
	}
	IG = 0
	ayq = 960
Vr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bAg = IG + di
	if uint32(bAe-4) < uint32(bAg) {
		goto jK
	}
	cDA = *(*int32)(unsafe.Add(a, uint32(bAg)))
	cDB = *(*int32)(unsafe.Add(a, uint32(IG+ayo)))
	if cDA != cDB {
		goto jK
	}
	IG = IG + 4
	ayq = ayq + 540
	goto Vr
bg:
	h7 = IH
	eJ = II
	h8 = IJ
	x1 = IK
	WA = WA + 1
	goto Vk
Vs:
	x2 = IG
	ayr = ayq
Vt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ays = x2 + di
	if uint32(bAe) <= uint32(ays) {
		goto jL
	}
	cDC = int32(*(*uint8)(unsafe.Add(a, uint32(x2+ayo))))
	cDD = int32(*(*uint8)(unsafe.Add(a, uint32(ays))))
	if cDC != cDD {
		goto jL
	}
	x2 = x2 + 1
	ayr = ayr + 135
	goto Vt
jK:
	goto Vs
Vu:
	if uint32(x2) < 4 {
		IH = h7
		II = eJ
		IJ = h8
		IK = x1
		goto bg
	}
	bAh = (base.I32_clz(ayp)^31)*-30 + ayr
	if uint32(bAh) <= uint32(h7) {
		IH = h7
		II = eJ
		IJ = h8
		IK = x1
		goto bg
	}
	cDE = int32(*(*uint8)(unsafe.Add(a, uint32(ays))))
	IH = bAh
	II = x2
	IJ = ayp
	IK = cDE
	goto bg
jL:
	goto Vu
du:
	*(*int32)(unsafe.Add(a, uint32(h2+cDx<<2))) = bs
	if uint32(WD) < uint32(bz0+175) {
		goto Vv
	}
	ayD = ayb + 1
	if 2 < uint32(ax9) {
		ol = IM
		bt = IN
		IP = bs
		WE = IO
		ca = ayD
		WF = Wy
		goto jM
	}
	if uint32(xY+9) < uint32(It) {
		bzZ = IN
		ax8 = IM
		bz0 = WD
		bz1 = IO
		xY = bs
		ax9 = ax9 + 1
		aya = bz8
		ayb = ayD
		bz2 = xZ
		bz3 = ayd
		goto UK
	}
	ol = IM
	bt = IN
	IP = bs
	WE = IO
	ca = ayD
	WF = Wy
jM:
	goto UV
T:
	bAl = 0
	h9 = x3
	oh = x4
	oi = x5
	oj = x6
	WC = WC + 1
	bAm = bAn
	ok = x7
	goto Vm
Vw:
	ia = IL
	ayz = ayw
	ayA = ayx
	ayB = ayy
Vx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bAt = ia + ayv
	if uint32(bAq) <= uint32(bAt) {
		goto jN
	}
	cDL = int32(*(*uint8)(unsafe.Add(a, uint32(ia+di))))
	cDM = int32(*(*uint8)(unsafe.Add(a, uint32(bAt))))
	if cDL != cDM {
		goto jN
	}
	ia = ia + 1
	ayz = ayz - 6
	ayA = ayA - 135
	ayB = ayB + 4
	goto Vx
jI:
	goto Vw
Vy:
	if ia == 0 {
		x3 = h9
		x4 = oh
		x5 = oi
		x6 = oj
		x7 = ok
		goto T
	}
	cDN = *(*int32)(unsafe.Add(a, uint32(IF)+8))
	if uint32(cDN+ia) <= uint32(eK) {
		x3 = h9
		x4 = oh
		x5 = oi
		x6 = oj
		x7 = ok
		goto T
	}
	c76 = *(*int64)(unsafe.Add(a, uint32(IF)+16))
	cDO = int32(*(*uint8)(unsafe.Add(a, uint32(ayu+eK))))
	ayC = int32(int64(bAp+(Wy+bzl)) + int64((base.I32_wrap_i64(int64(uint64(c76)>>(uint(base.I64_extend_i32_u(ayz))%64)))&63-ayB)<<(uint(cDO)%32)))
	if uint32(bzB) < uint32(ayC) {
		x3 = h9
		x4 = oh
		x5 = oi
		x6 = oj
		x7 = ok
		goto T
	}
	bAu = (base.I32_clz(ayC)^31)*-30 - ayA
	if uint32(bAu) < uint32(h9) {
		x3 = h9
		x4 = oh
		x5 = oi
		x6 = oj
		x7 = ok
		goto T
	}
	bAv = ok + 1
	*(*int32)(unsafe.Add(a, uint32(WB)+24)) = bAv
	x3 = bAu
	x4 = ia
	x5 = ayC
	x6 = eK - ia
	x7 = bAv
	goto T
jN:
	goto Vy
Vv:
	bAw = xY + axC
	if uint32(bAw) < uint32(dg) {
		goto Vz
	}
	bAx = dg
VA:
	ol = ax8
	bt = bzZ
	IP = xY
	WE = bz1
	ca = ayb
	WF = bAx
	goto jM
Vz:
	bAx = bAw
	goto VA
jG:
	ib = bt + 15
	goto bf
UW:
	ib = int32(base.Ui32(int32(158663784))>>(uint(bAB<<2)%32)) & 15
	goto bf
UX:
	ib = int32(base.Ui32(int32(266017486))>>(uint(bAC<<2)%32)) & 15
	goto bf
UY:
	WG = 1
	IR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bAF = 2
	WH = int32(int64(IQ-bAD)+int64(WG<<(uint(IR+bAF)%32))) - 16
	ayE = base.I32_clz(WH) ^ 31 - WG
	bAG = int32(uint32(WH)>>(uint(ayE)%32)) & WG
	bAH = -1
	bAI = ayE - IR
	ayF = int32(int64(WH&int32(int64(bAH<<(uint(IR)%32))^int64(bAH))+bAE)+int64((bAG|bAI<<(uint(WG)%32)+65534)<<(uint(IR)%32))) | bAI<<10
	bAJ = int32(uint32(WH-(bAG|bAF)<<(uint(ayE)%32)) >> (uint(IR) % 32))
	goto UZ
U0:
	bAK = 2
	bAL = ca - bAK
	bAM = 1
	bAN = base.I32_clz(bAL) ^ 31 - bAM
	om = bAN<<(uint(bAM)%32) + int32(uint32(bAL)>>(uint(bAN)%32)) + bAK
	goto cc
U1:
	bAO = 22
	goto U2
U3:
	bAP = x8 - 6
	bAQ = 1
	bAR = base.I32_clz(bAP) ^ 31 - bAQ
	on = bAR<<(uint(bAQ)%32) + int32(uint32(bAP)>>(uint(bAR)%32)) + 4
	goto ds
U4:
	bAU = on << 3 & 64
	goto U5
U6:
	IS = WI
	goto U7
U8:
	bAW = WI - bt<<2
	if uint32(bAW) < uint32(ayH) {
		goto VB
	}
	ayI = bAW
VC:
	if uint32(IS) < uint32(ayI) {
		goto VD
	}
	bAX = ayI
VE:
	WJ = bAX
	goto U9
VB:
	ayI = ayH
	goto VC
VD:
	bAX = IS
	goto VE
Va:
	bAY = WJ
	goto Vb
Vd:
	bzm = WI
	bzn = 0
	axD = ol<<1 + Wp + IP
	h1 = h1 + 16
	goto zp
UG:
	bA0 = Q + 17
	if uint32(bA0) < uint32(Iu) {
		goto VF
	}
	bA1 = Iu
VG:
	oo = IT
	ayK = ayJ
VH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bA1) <= uint32(oo) {
		Q = oo
		xP = ayK
		goto cX
	}
	c79 = *(*int64)(unsafe.Add(a, uint32(d+oo&e)))
	*(*int32)(unsafe.Add(a, uint32(h2+(base.I32_wrap_i64(int64(uint64(c79*8922571613522624512)>>47))+oo&24)&131071<<2))) = oo
	bA2 = 4
	oo = oo + bA2
	ayK = ayK + bA2
	goto VH
VF:
	bA1 = bA0
	goto VG
UH:
	bA4 = bA3
	goto UI
zf:
	WK = 64
	goto zg
zh:
	ayQ = ayN
	goto zi
zk:
	bBk = aa + ayP
	if uint32(bBk) < uint32(dj) {
		goto VI
	}
	bBl = dj
VJ:
	if uint32(aa) < uint32(dj) {
		goto VK
	}
	ayS = dj
VL:
	IU = *(*int32)(unsafe.Add(a, uint32(f)+80))
	ayT = aa & e
	eL = d + ayT
	cDY = *(*int32)(unsafe.Add(a, uint32(eL)))
	cDZ = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bBm = int32(uint32(cDY*506832829) >> (uint(cDZ) % 32))
	cD0 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bBn = IU + bBm<<(uint(cD0)%32)<<2
	cD1 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cD1 == 0 {
		goto VM
	}
	ayU = 0
	if aa == ayU {
		goto VN
	}
	bBp = 1
	bBq = int32(*(*uint8)(unsafe.Add(a, uint32(d+(aa-bBp)&e))))
	if aa == bBp {
		ayV = ayU
		WL = bBq
		goto jO
	}
	cD2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(aa-2)&e))))
	ayV = cD2
	WL = bBq
jO:
	cD3 = int32(*(*uint8)(unsafe.Add(a, uint32(ayV+bBg))))
	cD4 = int32(*(*uint8)(unsafe.Add(a, uint32(WL+D))))
	cD5 = int32(*(*uint8)(unsafe.Add(a, uint32(bBh+(cD3|cD4)))))
	bBr = WL
	ayW = cD5
VO:
	IV = *(*int32)(unsafe.Add(a, uint32(bBf+ayW<<2)))
	IW = *(*int32)(unsafe.Add(a, uint32(f)+76))
	bBs = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ayX = ya - aa
	ayY = eL + ayX
	bBt = ayY - 4
	cD6 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	WM = 0
	eM = WM
	eN = WM
	cL = 1060
	cb = WM
	oq = WM
VP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cD6 == oq {
		goto jP
	}
	ayZ = *(*int32)(unsafe.Add(a, uint32(c+oq<<2)))
	if uint32(ayS) < uint32(ayZ) {
		ie = eM
		ig = eN
		ih = cL
		ii = cb
		goto m
	}
	bBu = aa - ayZ
	if uint32(aa) <= uint32(bBu) {
		ie = eM
		ig = eN
		ih = cL
		ii = cb
		goto m
	}
	bBv = ayT + cb
	if uint32(e) < uint32(bBv) {
		goto jP
	}
	bBw = bBu & e
	bBx = bBw + cb
	if uint32(e) < uint32(bBx) {
		ie = eM
		ig = eN
		ih = cL
		ii = cb
		goto m
	}
	cD7 = int32(*(*uint8)(unsafe.Add(a, uint32(bBv+d))))
	cD8 = int32(*(*uint8)(unsafe.Add(a, uint32(bBx+d))))
	if cD7 != cD8 {
		ie = eM
		ig = eN
		ih = cL
		ii = cb
		goto m
	}
	bBy = bBw + d
	IX = 0
	ay0 = 936
VQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bBz = IX + eL
	if uint32(bBt) < uint32(bBz) {
		goto jQ
	}
	cD9 = *(*int32)(unsafe.Add(a, uint32(bBz)))
	cEa = *(*int32)(unsafe.Add(a, uint32(IX+bBy)))
	if cD9 != cEa {
		goto jQ
	}
	IX = IX + 4
	ay0 = ay0 + 540
	goto VQ
VI:
	bBl = bBk
	goto VJ
VK:
	ayS = aa
	goto VL
VM:
	bBo = 0
	bBr = bBo
	ayW = bBo
	goto VO
VN:
	ayV = ayU
	WL = 0
	goto jO
VR:
	bBE = IW + bBm<<1
	IY = int32(*(*uint16)(unsafe.Add(a, uint32(bBE))))
	bBF = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bBG = IY - bBF
	if uint32(bBG) <= uint32(IY) {
		goto VS
	}
	bBH = 0
VT:
	bBI = 3
	if uint32(cb) <= uint32(bBI) {
		goto VU
	}
	bBJ = cb
VV:
	bBK = *(*int32)(unsafe.Add(a, uint32(f)+60))
	ay2 = eM
	ay3 = eN
	WO = cL
	bBL = IY
	ay4 = bBJ
VW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bBM = ay4 + ayT
	ye = bBL
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ye) <= uint32(bBH) {
		goto jR
	}
	yf = ye - 1
	bBN = *(*int32)(unsafe.Add(a, uint32(bBn+bBK&yf<<2)))
	ay5 = aa - bBN
	if base.B2i32(uint32(e) < uint32(bBM))|base.B2i32(uint32(ayS) < uint32(ay5)) != 0 {
		goto jR
	}
	bBO = bBN & e
	bBP = bBO + ay4
	if uint32(e) < uint32(bBP) {
		ye = yf
		goto cd
	}
	cEd = *(*int32)(unsafe.Add(a, uint32(d+bBM-3)))
	cEe = *(*int32)(unsafe.Add(a, uint32(bBP+d-3)))
	if cEd != cEe {
		ye = yf
		goto cd
	}
	bBQ = bBO + d
	IZ = 0
	ay6 = 960
VX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bBR = IZ + eL
	if uint32(bBt) < uint32(bBR) {
		goto jS
	}
	cEf = *(*int32)(unsafe.Add(a, uint32(bBR)))
	cEg = *(*int32)(unsafe.Add(a, uint32(IZ+bBQ)))
	if cEf != cEg {
		goto jS
	}
	IZ = IZ + 4
	ay6 = ay6 + 540
	goto VX
jP:
	goto VR
m:
	eM = ie
	eN = ig
	cL = ih
	cb = ii
	oq = oq + 1
	goto VP
VY:
	id = IX
	WN = ay0
VZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bBA = id + eL
	if uint32(ayY) <= uint32(bBA) {
		goto jT
	}
	cEb = int32(*(*uint8)(unsafe.Add(a, uint32(id+bBy))))
	cEc = int32(*(*uint8)(unsafe.Add(a, uint32(bBA))))
	if cEb != cEc {
		goto jT
	}
	id = id + 1
	WN = WN + 135
	goto VZ
jQ:
	goto VY
V0:
	bBB = 2
	if (base.B2i32(id != bBB)|base.B2i32(1 < uint32(oq)))&base.B2i32(uint32(id) <= uint32(bBB)) != 0 {
		ie = eM
		ig = eN
		ih = cL
		ii = cb
		goto m
	}
	bBC = WN + 39
	if uint32(bBC) <= uint32(cL) {
		ie = eM
		ig = eN
		ih = cL
		ii = cb
		goto m
	}
	bBD = 14
	if oq != 0 {
		goto V1
	}
	ay1 = bBC
V2:
	if uint32(ay1) <= uint32(cL) {
		ie = eM
		ig = eN
		ih = cL
		ii = cb
		goto m
	}
	ie = ayZ
	ig = id
	ih = ay1
	ii = id
	goto m
jT:
	goto V0
V1:
	ay1 = WN - int32(base.Ui32(int32(117264))>>(uint(oq&bBD)%32))&bBD
	goto V2
VS:
	bBH = bBG
	goto VT
VU:
	bBJ = bBI
	goto VV
V3:
	ay2 = ay5
	ay3 = or
	WO = bBT
	bBL = yf
	ay4 = or
	goto VW
V4:
	cEj = IY + 1
	*(*uint16)(unsafe.Add(a, uint32(bBE))) = uint16(cEj)
	*(*int32)(unsafe.Add(a, uint32(bBn+IY&bBK<<2))) = aa
	bBU = 0
	if WO != 1060 {
		bB8 = ay2
		bB9 = ay3
		bCa = bBU
		azi = WO
		goto jU
	}
	WP = *(*int32)(unsafe.Add(a, uint32(f)+72))
	bBV = *(*int32)(unsafe.Add(a, uint32(WP)+24))
	bBW = *(*int32)(unsafe.Add(a, uint32(WP)+20))
	if uint32(bBV) < uint32(int32(uint32(bBW)>>7)) {
		goto jV
	}
	cEk = *(*int32)(unsafe.Add(a, uint32(eL)))
	cEl = *(*int32)(unsafe.Add(a, uint32(IV)+28))
	os = ay2
	ot = ay3
	ou = bBU
	ij = 1060
	ay8 = 0
	WQ = int32(uint32(cEk*506832829)>>17) & 32766
	ov = bBV
	bBX = bBW
V5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay8 == 2 {
		bB8 = os
		bB9 = ot
		bCa = ou
		azi = ij
		goto jU
	}
	bBY = bBX + 1
	*(*int32)(unsafe.Add(a, uint32(WP)+20)) = bBY
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(WQ+cEl))))
	if base.B2i32(eO == 0)|base.B2i32(uint32(ayX) < uint32(eO)) != 0 {
		yg = os
		yh = ot
		yi = ou
		yj = ij
		yk = ov
		goto U
	}
	ay9 = *(*int32)(unsafe.Add(a, uint32(IV)))
	cEm = *(*int32)(unsafe.Add(a, uint32(ay9)+164))
	bBZ = eO << 2
	cEn = *(*int32)(unsafe.Add(a, uint32(ay9+bBZ)+32))
	cEo = *(*int32)(unsafe.Add(a, uint32(IV)+24))
	bB0 = int32(*(*uint16)(unsafe.Add(a, uint32(cEo+WQ<<1))))
	aza = cEm + cEn + bB0*eO
	bB1 = aza + eO
	bB2 = 0
	I0 = bB2
	azb = -960
	azc = eO * 6
	azd = bB2 - bBZ
V6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB3 = I0 + aza
	if uint32(bB1-4) < uint32(bB3) {
		goto jW
	}
	cEp = *(*int32)(unsafe.Add(a, uint32(bB3)))
	cEq = *(*int32)(unsafe.Add(a, uint32(I0+eL)))
	if cEp != cEq {
		goto jW
	}
	I0 = I0 + 4
	azb = azb - 540
	azc = azc - 24
	azd = azd + 16
	goto V6
jR:
	goto V4
V7:
	or = IZ
	ay7 = ay6
V8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bBS = or + eL
	if uint32(ayY) <= uint32(bBS) {
		goto jX
	}
	cEh = int32(*(*uint8)(unsafe.Add(a, uint32(or+bBQ))))
	cEi = int32(*(*uint8)(unsafe.Add(a, uint32(bBS))))
	if cEh != cEi {
		goto jX
	}
	or = or + 1
	ay7 = ay7 + 135
	goto V8
jS:
	goto V7
V9:
	if uint32(or) < 4 {
		ye = yf
		goto cd
	}
	bBT = (base.I32_clz(ay5)^31)*-30 + ay7
	if uint32(bBT) <= uint32(WO) {
		ye = yf
		goto cd
	}
	goto V3
jX:
	goto V9
jV:
	bDG = 1
	azS = yd + bDG
	Je = aa + bDG
	if uint32(Je) <= uint32(ayR) {
		aa = Je
		yd = azS
		goto cW
	}
	if uint32(ayR+WK<<2) < uint32(Je) {
		goto Wa
	}
	bDP = aa + 9
	if uint32(bDP) < uint32(ayN) {
		goto Wb
	}
	bDQ = ayN
Wc:
	yv = Je
	azU = azS
Wd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bDQ) <= uint32(yv) {
		aa = yv
		yd = azU
		goto cW
	}
	cFh = *(*int32)(unsafe.Add(a, uint32(d+yv&e)))
	cFi = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bDR = int32(uint32(cFh*506832829) >> (uint(cFi) % 32))
	bDS = 1
	bDT = IW + bDR<<(uint(bDS)%32)
	bDU = int32(*(*uint16)(unsafe.Add(a, uint32(bDT))))
	cFj = bDU + bDS
	*(*uint16)(unsafe.Add(a, uint32(bDT))) = uint16(cFj)
	cFk = *(*int32)(unsafe.Add(a, uint32(f)+60))
	W5 = 2
	cFl = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(IU+bDU&cFk<<(uint(W5)%32)+bDR<<(uint(cFl)%32)<<(uint(W5)%32)))) = yv
	yv = yv + W5
	azU = azU + W5
	goto Wd
jU:
	if uint32(azi) < 1061 {
		goto jV
	}
	bCb = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cEv = *(*int32)(unsafe.Add(a, uint32(f)+68))
	cEw = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cEx = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bCc = bB8
	azj = bB9
	bCd = bCa
	yl = aa
	bCe = azi
	azk = yd
	bCf = ayW
	azl = 0
	bCg = ayX
	azm = bBr
We:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	azn = 1
	bCh = azj - azn
	I1 = bCg - azn
	cM = yl + azn
	bCi = cM + ayP
	if uint32(bCi) < uint32(dj) {
		goto Wf
	}
	WR = dj
Wg:
	if uint32(bCh) < uint32(I1) {
		goto Wh
	}
	bCj = I1
Wi:
	cEy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cEy < 5 {
		goto Wj
	}
	bCk = 0
Wk:
	azo = cM & e
	eP = d + azo
	cEz = *(*int32)(unsafe.Add(a, uint32(eP)))
	bCl = int32(uint32(cEz*506832829) >> (uint(cEx) % 32))
	bCm = IU + bCl<<(uint(cEw)%32)<<2
	if uint32(cM) < uint32(dj) {
		goto Wl
	}
	azp = dj
Wm:
	cEA = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cEA != 0 {
		goto Wn
	}
	azq = bCf
	bCo = azm
Wo:
	I2 = *(*int32)(unsafe.Add(a, uint32(bBf+azq<<2)))
	azr = I1 + eP
	bCp = azr - 4
	azs = 0
	eQ = azs
	eR = azs
	cN = 1060
	cc = bCk
	ow = azs
Wp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ow == cEv {
		goto jY
	}
	azt = *(*int32)(unsafe.Add(a, uint32(c+ow<<2)))
	if uint32(azp) < uint32(azt) {
		im = eQ
		in = eR
		io = cN
		ip = cc
		goto n
	}
	bCq = cM - azt
	if uint32(cM) <= uint32(bCq) {
		im = eQ
		in = eR
		io = cN
		ip = cc
		goto n
	}
	bCr = cc + azo
	if uint32(e) < uint32(bCr) {
		goto jY
	}
	bCs = bCq & e
	bCt = bCs + cc
	if uint32(e) < uint32(bCt) {
		im = eQ
		in = eR
		io = cN
		ip = cc
		goto n
	}
	cEE = int32(*(*uint8)(unsafe.Add(a, uint32(bCr+d))))
	cEF = int32(*(*uint8)(unsafe.Add(a, uint32(d+bCt))))
	if cEE != cEF {
		im = eQ
		in = eR
		io = cN
		ip = cc
		goto n
	}
	bCu = bCs + d
	I3 = 0
	azu = 936
Wq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bCv = I3 + eP
	if uint32(bCp) < uint32(bCv) {
		goto jZ
	}
	cEG = *(*int32)(unsafe.Add(a, uint32(bCv)))
	cEH = *(*int32)(unsafe.Add(a, uint32(I3+bCu)))
	if cEG != cEH {
		goto jZ
	}
	I3 = I3 + 4
	azu = azu + 540
	goto Wq
U:
	bB7 = 1
	os = yg
	ot = yh
	ou = yi
	ij = yj
	ay8 = ay8 + bB7
	WQ = WQ + bB7
	ov = yk
	bBX = bBY
	goto V5
Wr:
	ik = I0
	aze = azb
	azf = azc
	azg = azd
Ws:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB4 = ik + aza
	if uint32(bB1) <= uint32(bB4) {
		goto j0
	}
	cEr = int32(*(*uint8)(unsafe.Add(a, uint32(ik+eL))))
	cEs = int32(*(*uint8)(unsafe.Add(a, uint32(bB4))))
	if cEr != cEs {
		goto j0
	}
	ik = ik + 1
	aze = aze - 135
	azf = azf - 6
	azg = azg + 4
	goto Ws
jW:
	goto Wr
Wt:
	if ik == 0 {
		yg = os
		yh = ot
		yi = ou
		yj = ij
		yk = ov
		goto U
	}
	cEt = *(*int32)(unsafe.Add(a, uint32(IV)+8))
	if uint32(cEt+ik) <= uint32(eO) {
		yg = os
		yh = ot
		yi = ou
		yj = ij
		yk = ov
		goto U
	}
	c8b = *(*int64)(unsafe.Add(a, uint32(IV)+16))
	cEu = int32(*(*uint8)(unsafe.Add(a, uint32(ay9+eO))))
	azh = int32(int64(bBl+bBe+bB0) + int64((base.I32_wrap_i64(int64(uint64(c8b)>>(uint(base.I64_extend_i32_u(azf))%64)))&63-azg)<<(uint(cEu)%32)))
	if uint32(bBs) < uint32(azh) {
		yg = os
		yh = ot
		yi = ou
		yj = ij
		yk = ov
		goto U
	}
	bB5 = (base.I32_clz(azh)^31)*-30 - aze
	if uint32(bB5) < uint32(ij) {
		yg = os
		yh = ot
		yi = ou
		yj = ij
		yk = ov
		goto U
	}
	bB6 = ov + 1
	*(*int32)(unsafe.Add(a, uint32(WP)+24)) = bB6
	yg = azh
	yh = ik
	yi = eO - ik
	yj = bB5
	yk = bB6
	goto U
j0:
	goto Wt
Wf:
	WR = bCi
	goto Wg
Wh:
	bCj = bCh
	goto Wi
Wj:
	bCk = bCj
	goto Wk
Wl:
	azp = cM
	goto Wm
Wn:
	cEB = int32(*(*uint8)(unsafe.Add(a, uint32(azm+bBg))))
	bCn = int32(*(*uint8)(unsafe.Add(a, uint32(d+yl&e))))
	cEC = int32(*(*uint8)(unsafe.Add(a, uint32(D+bCn))))
	cED = int32(*(*uint8)(unsafe.Add(a, uint32(bBh+(cEB|cEC)))))
	azq = cED
	bCo = bCn
	goto Wo
Wu:
	bCA = IW + bCl<<1
	I4 = int32(*(*uint16)(unsafe.Add(a, uint32(bCA))))
	bCB = I4 - bBF
	if uint32(bCB) <= uint32(I4) {
		goto Wv
	}
	bCC = 0
Ww:
	bCD = 3
	if uint32(cc) <= uint32(bCD) {
		goto Wx
	}
	bCE = cc
Wy:
	WT = eQ
	WU = eR
	WV = cN
	bCF = I4
	azw = bCE
Wz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bCG = azw + azo
	ym = bCF
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ym) <= uint32(bCC) {
		goto j1
	}
	yn = ym - 1
	bCH = *(*int32)(unsafe.Add(a, uint32(bCm+bCb&yn<<2)))
	azx = cM - bCH
	if base.B2i32(uint32(e) < uint32(bCG))|base.B2i32(uint32(azp) < uint32(azx)) != 0 {
		goto j1
	}
	bCI = bCH & e
	bCJ = bCI + azw
	if uint32(e) < uint32(bCJ) {
		ym = yn
		goto ce
	}
	cEK = *(*int32)(unsafe.Add(a, uint32(d+bCG-3)))
	cEL = *(*int32)(unsafe.Add(a, uint32(d+bCJ-3)))
	if cEK != cEL {
		ym = yn
		goto ce
	}
	bCK = bCI + d
	I5 = 0
	azy = 960
WA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bCL = I5 + eP
	if uint32(bCp) < uint32(bCL) {
		goto j2
	}
	cEM = *(*int32)(unsafe.Add(a, uint32(bCL)))
	cEN = *(*int32)(unsafe.Add(a, uint32(I5+bCK)))
	if cEM != cEN {
		goto j2
	}
	I5 = I5 + 4
	azy = azy + 540
	goto WA
jY:
	goto Wu
n:
	eQ = im
	eR = in
	cN = io
	cc = ip
	ow = ow + 1
	goto Wp
WB:
	il = I3
	WS = azu
WC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bCw = il + eP
	if uint32(azr) <= uint32(bCw) {
		goto j3
	}
	cEI = int32(*(*uint8)(unsafe.Add(a, uint32(il+bCu))))
	cEJ = int32(*(*uint8)(unsafe.Add(a, uint32(bCw))))
	if cEI != cEJ {
		goto j3
	}
	il = il + 1
	WS = WS + 135
	goto WC
jZ:
	goto WB
WD:
	bCx = 2
	if (base.B2i32(il != bCx)|base.B2i32(1 < uint32(ow)))&base.B2i32(uint32(il) <= uint32(bCx)) != 0 {
		im = eQ
		in = eR
		io = cN
		ip = cc
		goto n
	}
	bCy = WS + 39
	if uint32(bCy) <= uint32(cN) {
		im = eQ
		in = eR
		io = cN
		ip = cc
		goto n
	}
	bCz = 14
	if ow != 0 {
		goto WE
	}
	azv = bCy
WF:
	if uint32(azv) <= uint32(cN) {
		im = eQ
		in = eR
		io = cN
		ip = cc
		goto n
	}
	im = azt
	in = il
	io = azv
	ip = il
	goto n
j3:
	goto WD
WE:
	azv = WS - int32(base.Ui32(int32(117264))>>(uint(ow&bCz)%32))&bCz
	goto WF
Wv:
	bCC = bCB
	goto Ww
Wx:
	bCE = bCD
	goto Wy
WG:
	WT = azx
	WU = ox
	WV = bCN
	bCF = yn
	azw = ox
	goto Wz
WH:
	cEQ = I4 + 1
	*(*uint16)(unsafe.Add(a, uint32(bCA))) = uint16(cEQ)
	*(*int32)(unsafe.Add(a, uint32(bCm+I4&bCb<<2))) = cM
	azA = 0
	if WV != 1060 {
		I7 = WT
		I8 = WU
		WY = WV
		I9 = azA
		goto dv
	}
	bCO = 1060
	WW = *(*int32)(unsafe.Add(a, uint32(f)+72))
	bCP = *(*int32)(unsafe.Add(a, uint32(WW)+24))
	bCQ = *(*int32)(unsafe.Add(a, uint32(WW)+20))
	if uint32(bCP) < uint32(int32(uint32(bCQ)>>7)) {
		I7 = WT
		I8 = WU
		WY = bCO
		I9 = azA
		goto dv
	}
	cER = *(*int32)(unsafe.Add(a, uint32(eP)))
	cES = *(*int32)(unsafe.Add(a, uint32(I2)+28))
	oy = WT
	oz = WU
	iq = bCO
	oA = azA
	WX = int32(uint32(cER*506832829)>>17) & 32766
	azB = 0
	oB = bCP
	bCR = bCQ
WI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if azB == 2 {
		I7 = oy
		I8 = oz
		WY = iq
		I9 = oA
		goto dv
	}
	bCS = bCR + 1
	*(*int32)(unsafe.Add(a, uint32(WW)+20)) = bCS
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(WX+cES))))
	if base.B2i32(eS == 0)|base.B2i32(uint32(I1) < uint32(eS)) != 0 {
		yo = oy
		yp = oz
		yq = iq
		yr = oA
		ys = oB
		goto V
	}
	azC = *(*int32)(unsafe.Add(a, uint32(I2)))
	cET = *(*int32)(unsafe.Add(a, uint32(azC)+164))
	bCT = eS << 2
	cEU = *(*int32)(unsafe.Add(a, uint32(azC+bCT)+32))
	cEV = *(*int32)(unsafe.Add(a, uint32(I2)+24))
	bCU = int32(*(*uint16)(unsafe.Add(a, uint32(cEV+WX<<1))))
	azD = cET + cEU + bCU*eS
	bCV = azD + eS
	bCW = 0
	I6 = bCW
	azE = -960
	azF = eS * 6
	azG = bCW - bCT
WJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bCX = I6 + azD
	if uint32(bCV-4) < uint32(bCX) {
		goto j4
	}
	cEW = *(*int32)(unsafe.Add(a, uint32(bCX)))
	cEX = *(*int32)(unsafe.Add(a, uint32(I6+eP)))
	if cEW != cEX {
		goto j4
	}
	I6 = I6 + 4
	azE = azE - 540
	azF = azF - 24
	azG = azG + 16
	goto WJ
j1:
	goto WH
WK:
	ox = I5
	azz = azy
WL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bCM = ox + eP
	if uint32(azr) <= uint32(bCM) {
		goto j5
	}
	cEO = int32(*(*uint8)(unsafe.Add(a, uint32(ox+bCK))))
	cEP = int32(*(*uint8)(unsafe.Add(a, uint32(bCM))))
	if cEO != cEP {
		goto j5
	}
	ox = ox + 1
	azz = azz + 135
	goto WL
j2:
	goto WK
WM:
	if uint32(ox) < 4 {
		ym = yn
		goto ce
	}
	bCN = (base.I32_clz(azx)^31)*-30 + azz
	if uint32(bCN) <= uint32(WV) {
		ym = yn
		goto ce
	}
	goto WG
j5:
	goto WM
dv:
	if uint32(WY) < uint32(bCe+175) {
		goto WN
	}
	azL = azk + 1
	if 2 < uint32(azl) {
		aq = I7
		oC = I8
		WZ = I9
		Ja = cM
		cd = azL
		W0 = WR
		goto j6
	}
	if uint32(yl+5) < uint32(ya) {
		bCc = I7
		azj = I8
		bCd = I9
		yl = cM
		bCe = WY
		azk = azL
		bCf = azq
		azl = azl + 1
		bCg = I1
		azm = bCo
		goto We
	}
	aq = I7
	oC = I8
	WZ = I9
	Ja = cM
	cd = azL
	W0 = WR
j6:
	cE2 = base.B2i32(uint32(W0+ayO) < uint32(aq))
	if uint32(W0+ayO) < uint32(aq) {
		goto j7
	}
	bC4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == bC4 {
		oE = 0
		goto cf
	}
	bC5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bC5 == aq {
		dk = 1
		goto bh
	}
	bC6 = aq + 3
	bC7 = bC6 - bC4
	if uint32(bC7) <= 6 {
		goto WO
	}
	bC8 = bC6 - bC5
	if uint32(bC8) <= 6 {
		goto WP
	}
	cE3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cE3 == aq {
		dk = 2
		goto bh
	}
	cE4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq != cE4 {
		goto j7
	}
	dk = 3
bh:
	if base.B2i32(dk == 0)|cE2 != 0 {
		oE = dk
		goto cf
	}
	c8d = *(*int64)(unsafe.Add(a, uint32(c)+4))
	oD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oD
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c8d
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	bC9 = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if bC9 < 5 {
		oE = dk
		goto cf
	}
	bDa = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq + bDa
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aq - bDa
	bDb = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aq + bDb
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq - bDb
	bDc = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq + bDc
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq - bDc
	if uint32(bC9) < 11 {
		oE = dk
		goto cf
	}
	bDd = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = oD + bDd
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = oD - bDd
	bDe = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = oD + bDe
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oD - bDe
	bDf = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = oD + bDf
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = oD - bDf
	oE = dk
cf:
	*(*int32)(unsafe.Add(a, uint32(ic))) = cd
	*(*int32)(unsafe.Add(a, uint32(ic)+4)) = oC | WZ<<25
	bDg = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bDh = bDg + 16
	if uint32(bDh) <= uint32(oE) {
		goto WQ
	}
	azN = oE
	bDm = 0
WR:
	*(*int32)(unsafe.Add(a, uint32(ic)+8)) = bDm
	*(*uint16)(unsafe.Add(a, uint32(ic)+14)) = uint16(azN)
	yt = oC + WZ
	cE5 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cE5 + cd
	if uint32(cd) <= 5 {
		oF = cd
		goto cg
	}
	if uint32(cd) <= 129 {
		goto WS
	}
	if uint32(cd) <= 2113 {
		oF = base.I32_clz(cd-66) ^ 31 + 10
		goto cg
	}
	if uint32(cd) < 6210 {
		oF = 21
		goto cg
	}
	if uint32(cd) < 22594 {
		goto WT
	}
	bDr = 23
WU:
	oF = bDr
cg:
	if uint32(yt) <= 9 {
		oG = yt - 2
		goto dw
	}
	if uint32(yt) <= 133 {
		goto WV
	}
	if 2117 < uint32(yt) {
		oG = 23
		goto dw
	}
	oG = base.I32_clz(yt-70) ^ 31 + 12
dw:
	if azN&1023|base.B2i32(7 < uint32(oF&65535))|base.B2i32(15 < uint32(oG&65535)) == 0 {
		goto WW
	}
	bDv = 65528
	azO = 3
	bDw = int32(uint32(oF&bDv)>>(uint(azO)%32))*azO + int32(uint32(oG&bDv)>>(uint(azO)%32))
	bDx = bDw<<6 + int32(base.Ui32(int32(5377344))>>(uint(bDw<<1)%32))&192 - -64
WX:
	cE6 = bDx | (oG&7 | oF<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(ic)+12)) = uint16(cE6)
	W3 = oC + Ja
	if uint32(W3) < uint32(ayQ) {
		goto WY
	}
	Jc = ayQ
WZ:
	bDy = 2
	azP = Ja + bDy
	if uint32(aq) < uint32(int32(uint32(oC)>>(uint(bDy)%32))) {
		goto W0
	}
	W4 = azP
W1:
	if uint32(Jc) < uint32(W4) {
		goto W2
	}
	bDB = Jc
W3:
	Jd = W4
W4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bDB == Jd {
		goto W5
	}
	cE7 = *(*int32)(unsafe.Add(a, uint32(d+Jd&e)))
	cE8 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bDC = int32(uint32(cE7*506832829) >> (uint(cE8) % 32))
	azR = 1
	bDD = IW + bDC<<(uint(azR)%32)
	bDE = int32(*(*uint16)(unsafe.Add(a, uint32(bDD))))
	cE9 = bDE + azR
	*(*uint16)(unsafe.Add(a, uint32(bDD))) = uint16(cE9)
	cFa = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bDF = 2
	cFb = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(IU+bDE&cFa<<(uint(bDF)%32)+bDC<<(uint(cFb)%32)<<(uint(bDF)%32)))) = Jd
	Jd = Jd + azR
	goto W4
V:
	bC1 = 1
	oy = yo
	oz = yp
	iq = yq
	oA = yr
	WX = WX + bC1
	azB = azB + bC1
	oB = ys
	bCR = bCS
	goto WI
W6:
	ir = I6
	azH = azE
	azI = azF
	azJ = azG
W7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bCY = ir + azD
	if uint32(bCV) <= uint32(bCY) {
		goto j8
	}
	cEY = int32(*(*uint8)(unsafe.Add(a, uint32(ir+eP))))
	cEZ = int32(*(*uint8)(unsafe.Add(a, uint32(bCY))))
	if cEY != cEZ {
		goto j8
	}
	ir = ir + 1
	azH = azH - 135
	azI = azI - 6
	azJ = azJ + 4
	goto W7
j4:
	goto W6
W8:
	if ir == 0 {
		yo = oy
		yp = oz
		yq = iq
		yr = oA
		ys = oB
		goto V
	}
	cE0 = *(*int32)(unsafe.Add(a, uint32(I2)+8))
	if uint32(cE0+ir) <= uint32(eS) {
		yo = oy
		yp = oz
		yq = iq
		yr = oA
		ys = oB
		goto V
	}
	c8c = *(*int64)(unsafe.Add(a, uint32(I2)+16))
	cE1 = int32(*(*uint8)(unsafe.Add(a, uint32(azC+eS))))
	azK = int32(int64(WR+bBe+bCU) + int64((base.I32_wrap_i64(int64(uint64(c8c)>>(uint(base.I64_extend_i32_u(azI))%64)))&63-azJ)<<(uint(cE1)%32)))
	if uint32(bBs) < uint32(azK) {
		yo = oy
		yp = oz
		yq = iq
		yr = oA
		ys = oB
		goto V
	}
	bCZ = (base.I32_clz(azK)^31)*-30 - azH
	if uint32(bCZ) < uint32(iq) {
		yo = oy
		yp = oz
		yq = iq
		yr = oA
		ys = oB
		goto V
	}
	bC0 = oB + 1
	*(*int32)(unsafe.Add(a, uint32(WW)+24)) = bC0
	yo = azK
	yp = ir
	yq = bCZ
	yr = eS - ir
	ys = bC0
	goto V
j8:
	goto W8
WN:
	bC2 = yl + ayP
	if uint32(bC2) < uint32(dj) {
		goto W9
	}
	bC3 = dj
Xa:
	aq = bCc
	oC = azj
	WZ = bCd
	Ja = yl
	cd = azk
	W0 = bC3
	goto j6
W9:
	bC3 = bC2
	goto Xa
j7:
	dk = aq + 15
	goto bh
WO:
	dk = int32(base.Ui32(int32(158663784))>>(uint(bC7<<2)%32)) & 15
	goto bh
WP:
	dk = int32(base.Ui32(int32(266017486))>>(uint(bC8<<2)%32)) & 15
	goto bh
WQ:
	W1 = 1
	Jb = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bDi = 2
	W2 = int32(int64(oE-bDg)+int64(W1<<(uint(Jb+bDi)%32))) - 16
	azM = base.I32_clz(W2) ^ 31 - W1
	bDj = int32(uint32(W2)>>(uint(azM)%32)) & W1
	bDk = -1
	bDl = azM - Jb
	azN = int32(int64(W2&int32(int64(bDk<<(uint(Jb)%32))^int64(bDk))+bDh)+int64((bDj|bDl<<(uint(W1)%32)+65534)<<(uint(Jb)%32))) | bDl<<10
	bDm = int32(uint32(W2-(bDj|bDi)<<(uint(azM)%32)) >> (uint(Jb) % 32))
	goto WR
WS:
	bDn = 2
	bDo = cd - bDn
	bDp = 1
	bDq = base.I32_clz(bDo) ^ 31 - bDp
	oF = bDq<<(uint(bDp)%32) + int32(uint32(bDo)>>(uint(bDq)%32)) + bDn
	goto cg
WT:
	bDr = 22
	goto WU
WV:
	bDs = yt - 6
	bDt = 1
	bDu = base.I32_clz(bDs) ^ 31 - bDt
	oG = bDu<<(uint(bDt)%32) + int32(uint32(bDs)>>(uint(bDu)%32)) + 4
	goto dw
WW:
	bDx = oG << 3 & 64
	goto WX
WY:
	Jc = W3
	goto WZ
W0:
	bDz = W3 - aq<<2
	if uint32(bDz) < uint32(azP) {
		goto Xb
	}
	azQ = bDz
Xc:
	if uint32(Jc) < uint32(azQ) {
		goto Xd
	}
	bDA = azQ
Xe:
	W4 = bDA
	goto W1
Xb:
	azQ = azP
	goto Xc
Xd:
	bDA = Jc
	goto Xe
W2:
	bDB = W4
	goto W3
W5:
	bBi = W3
	bBj = 0
	ic = ic + 16
	ayR = oC<<1 + WK + Ja
	goto zj
Wa:
	bDH = aa + 17
	if uint32(bDH) < uint32(bBd) {
		goto Xf
	}
	bDI = bBd
Xg:
	yu = Je
	azT = azS
Xh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bDI) <= uint32(yu) {
		aa = yu
		yd = azT
		goto cW
	}
	cFc = *(*int32)(unsafe.Add(a, uint32(d+yu&e)))
	cFd = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bDJ = int32(uint32(cFc*506832829) >> (uint(cFd) % 32))
	bDK = 1
	bDL = IW + bDJ<<(uint(bDK)%32)
	bDM = int32(*(*uint16)(unsafe.Add(a, uint32(bDL))))
	cFe = bDM + bDK
	*(*uint16)(unsafe.Add(a, uint32(bDL))) = uint16(cFe)
	cFf = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bDN = 2
	cFg = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(IU+bDM&cFf<<(uint(bDN)%32)+bDJ<<(uint(cFg)%32)<<(uint(bDN)%32)))) = yu
	bDO = 4
	yu = yu + bDO
	azT = azT + bDO
	goto Xh
Xf:
	bDI = bDH
	goto Xg
Wb:
	bDQ = bDP
	goto Wc
y9:
	W6 = 64
	goto za
zb:
	azX = Jg
	goto zc
ze:
	bD9 = ab + azW
	if uint32(bD9) < uint32(dl) {
		goto Xi
	}
	bEa = dl
Xj:
	if uint32(ab) < uint32(dl) {
		goto Xk
	}
	azZ = dl
Xl:
	Jh = *(*int32)(unsafe.Add(a, uint32(f)+84))
	W7 = ab & e
	it = d + W7
	ceV = *(*int64)(unsafe.Add(a, uint32(it)))
	Oq = *(*int64)(unsafe.Add(a, uint32(f)+56))
	bEb = base.I32_wrap_i64(int64(uint64(ceV*Oq) >> 49))
	cFq = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bEc = Jh + bEb<<(uint(cFq)%32)<<2
	cFr = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cFr == 0 {
		goto Xm
	}
	az0 = 0
	if ab == az0 {
		goto Xn
	}
	bEe = 1
	bEf = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ab-bEe)&e))))
	if ab == bEe {
		az1 = az0
		W8 = bEf
		goto j9
	}
	cFs = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ab-2)&e))))
	az1 = cFs
	W8 = bEf
j9:
	cFt = int32(*(*uint8)(unsafe.Add(a, uint32(az1+bD5))))
	cFu = int32(*(*uint8)(unsafe.Add(a, uint32(W8+D))))
	cFv = int32(*(*uint8)(unsafe.Add(a, uint32(bD6+(cFt|cFu)))))
	bEg = W8
	az2 = cFv
Xo:
	Ji = *(*int32)(unsafe.Add(a, uint32(bD4+az2<<2)))
	Jj = *(*int32)(unsafe.Add(a, uint32(f)+80))
	bEh = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az3 = Jf - ab
	az4 = it + az3
	bEi = az4 - 4
	cFw = *(*int32)(unsafe.Add(a, uint32(f)+72))
	W9 = 0
	eT = W9
	eU = W9
	cO = 1060
	ce = W9
	oH = W9
Xp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cFw == oH {
		goto ka
	}
	az5 = *(*int32)(unsafe.Add(a, uint32(c+oH<<2)))
	if uint32(azZ) < uint32(az5) {
		iv = eT
		iw = eU
		ix = cO
		iy = ce
		goto o
	}
	bEj = ab - az5
	if uint32(ab) <= uint32(bEj) {
		iv = eT
		iw = eU
		ix = cO
		iy = ce
		goto o
	}
	bEk = ce + W7
	if uint32(e) < uint32(bEk) {
		goto ka
	}
	bEl = bEj & e
	bEm = bEl + ce
	if uint32(e) < uint32(bEm) {
		iv = eT
		iw = eU
		ix = cO
		iy = ce
		goto o
	}
	cFx = int32(*(*uint8)(unsafe.Add(a, uint32(bEk+d))))
	cFy = int32(*(*uint8)(unsafe.Add(a, uint32(bEm+d))))
	if cFx != cFy {
		iv = eT
		iw = eU
		ix = cO
		iy = ce
		goto o
	}
	bEn = bEl + d
	Jk = 0
	az6 = 936
Xq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bEo = Jk + it
	if uint32(bEi) < uint32(bEo) {
		goto kb
	}
	cFz = *(*int32)(unsafe.Add(a, uint32(bEo)))
	cFA = *(*int32)(unsafe.Add(a, uint32(Jk+bEn)))
	if cFz != cFA {
		goto kb
	}
	Jk = Jk + 4
	az6 = az6 + 540
	goto Xq
Xi:
	bEa = bD9
	goto Xj
Xk:
	azZ = ab
	goto Xl
Xm:
	bEd = 0
	bEg = bEd
	az2 = bEd
	goto Xo
Xn:
	az1 = az0
	W8 = 0
	goto j9
Xr:
	bEt = Jj + bEb<<1
	Jl = int32(*(*uint16)(unsafe.Add(a, uint32(bEt))))
	bEu = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bEv = Jl - bEu
	if uint32(bEv) <= uint32(Jl) {
		goto Xs
	}
	bEw = 0
Xt:
	bEx = 3
	if uint32(ce) <= uint32(bEx) {
		goto Xu
	}
	bEy = ce
Xv:
	bEz = *(*int32)(unsafe.Add(a, uint32(f)+64))
	az8 = eT
	az9 = eU
	Xb = cO
	bEA = Jl
	aAa = bEy
Xw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bEB = aAa + W7
	yz = bEA
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(yz) <= uint32(bEw) {
		goto kc
	}
	yA = yz - 1
	bEC = *(*int32)(unsafe.Add(a, uint32(bEc+bEz&yA<<2)))
	aAb = ab - bEC
	if base.B2i32(uint32(e) < uint32(bEB))|base.B2i32(uint32(azZ) < uint32(aAb)) != 0 {
		goto kc
	}
	bED = bEC & e
	bEE = bED + aAa
	if uint32(e) < uint32(bEE) {
		yz = yA
		goto ch
	}
	cFD = *(*int32)(unsafe.Add(a, uint32(d+bEB-3)))
	cFE = *(*int32)(unsafe.Add(a, uint32(bEE+d-3)))
	if cFD != cFE {
		yz = yA
		goto ch
	}
	aAc = bED + d
	cFF = *(*int32)(unsafe.Add(a, uint32(aAc)))
	if cFF != base.I32_wrap_i64(ceV) {
		yz = yA
		goto ch
	}
	bEF = 4
	aAd = bEF
	aAe = 1500
	Xc = 0
Xx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bEG = Xc + (W7 + (d + 4))
	if uint32(bEi) < uint32(bEG) {
		goto kd
	}
	cFG = *(*int32)(unsafe.Add(a, uint32(bEG)))
	cFH = *(*int32)(unsafe.Add(a, uint32(Xc+(aAc+bEF))))
	if cFG != cFH {
		goto kd
	}
	bEH = 4
	aAd = aAd + bEH
	aAe = aAe + 540
	Xc = Xc + bEH
	goto Xx
ka:
	goto Xr
o:
	eT = iv
	eU = iw
	cO = ix
	ce = iy
	oH = oH + 1
	goto Xp
Xy:
	iu = Jk
	Xa = az6
Xz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bEp = iu + it
	if uint32(az4) <= uint32(bEp) {
		goto ke
	}
	cFB = int32(*(*uint8)(unsafe.Add(a, uint32(iu+bEn))))
	cFC = int32(*(*uint8)(unsafe.Add(a, uint32(bEp))))
	if cFB != cFC {
		goto ke
	}
	iu = iu + 1
	Xa = Xa + 135
	goto Xz
kb:
	goto Xy
XA:
	bEq = 2
	if (base.B2i32(iu != bEq)|base.B2i32(1 < uint32(oH)))&base.B2i32(uint32(iu) <= uint32(bEq)) != 0 {
		iv = eT
		iw = eU
		ix = cO
		iy = ce
		goto o
	}
	bEr = Xa + 39
	if uint32(bEr) <= uint32(cO) {
		iv = eT
		iw = eU
		ix = cO
		iy = ce
		goto o
	}
	bEs = 14
	if oH != 0 {
		goto XB
	}
	az7 = bEr
XC:
	if uint32(az7) <= uint32(cO) {
		iv = eT
		iw = eU
		ix = cO
		iy = ce
		goto o
	}
	iv = az5
	iw = iu
	ix = az7
	iy = iu
	goto o
ke:
	goto XA
XB:
	az7 = Xa - int32(base.Ui32(int32(117264))>>(uint(oH&bEs)%32))&bEs
	goto XC
Xs:
	bEw = bEv
	goto Xt
Xu:
	bEy = bEx
	goto Xv
XD:
	az8 = aAb
	az9 = yB
	Xb = bGM
	bEA = yA
	aAa = yB
	goto Xw
kf:
	bGM = (base.I32_clz(aAb)^31)*-30 + aAf
	if uint32(bGM) <= uint32(Xb) {
		yz = yA
		goto ch
	}
	goto XD
kc:
	cFK = Jl + 1
	*(*uint16)(unsafe.Add(a, uint32(bEt))) = uint16(cFK)
	*(*int32)(unsafe.Add(a, uint32(bEc+Jl&bEz<<2))) = ab
	bEJ = 0
	if Xb != 1060 {
		bEX = az8
		bEY = az9
		aAq = Xb
		bEZ = bEJ
		goto kg
	}
	Xd = *(*int32)(unsafe.Add(a, uint32(f)+76))
	bEK = *(*int32)(unsafe.Add(a, uint32(Xd)+24))
	bEL = *(*int32)(unsafe.Add(a, uint32(Xd)+20))
	if uint32(bEK) < uint32(int32(uint32(bEL)>>7)) {
		goto kh
	}
	cFL = *(*int32)(unsafe.Add(a, uint32(it)))
	cFM = *(*int32)(unsafe.Add(a, uint32(Ji)+28))
	oI = az8
	oJ = az9
	iz = 1060
	oK = bEJ
	aAg = 0
	oL = bEK
	Xe = int32(uint32(cFL*506832829)>>17) & 32766
	bEM = bEL
XE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aAg == 2 {
		bEX = oI
		bEY = oJ
		aAq = iz
		bEZ = oK
		goto kg
	}
	bEN = bEM + 1
	*(*int32)(unsafe.Add(a, uint32(Xd)+20)) = bEN
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(cFM+Xe))))
	if base.B2i32(eV == 0)|base.B2i32(uint32(az3) < uint32(eV)) != 0 {
		yC = oI
		yD = oJ
		yE = iz
		yF = oK
		yG = oL
		goto W
	}
	aAh = *(*int32)(unsafe.Add(a, uint32(Ji)))
	cFN = *(*int32)(unsafe.Add(a, uint32(aAh)+164))
	bEO = eV << 2
	cFO = *(*int32)(unsafe.Add(a, uint32(aAh+bEO)+32))
	cFP = *(*int32)(unsafe.Add(a, uint32(Ji)+24))
	bEP = int32(*(*uint16)(unsafe.Add(a, uint32(cFP+Xe<<1))))
	aAi = cFN + cFO + bEP*eV
	bEQ = aAi + eV
	bER = 0
	Jm = bER
	aAj = bER - bEO
	aAk = -960
	aAl = eV * 6
XF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bES = Jm + aAi
	if uint32(bEQ-4) < uint32(bES) {
		goto ki
	}
	cFQ = *(*int32)(unsafe.Add(a, uint32(bES)))
	cFR = *(*int32)(unsafe.Add(a, uint32(Jm+it)))
	if cFQ != cFR {
		goto ki
	}
	Jm = Jm + 4
	aAj = aAj + 16
	aAk = aAk - 540
	aAl = aAl - 24
	goto XF
XG:
	yB = aAd
	aAf = aAe
XH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bEI = yB + it
	if uint32(az4) <= uint32(bEI) {
		goto kf
	}
	cFI = int32(*(*uint8)(unsafe.Add(a, uint32(yB+aAc))))
	cFJ = int32(*(*uint8)(unsafe.Add(a, uint32(bEI))))
	if cFI != cFJ {
		goto kf
	}
	yB = yB + 1
	aAf = aAf + 135
	goto XH
kd:
	goto XG
kh:
	bGx = 1
	aA2 = yy + bGx
	Jz = ab + bGx
	if uint32(Jz) <= uint32(azY) {
		ab = Jz
		yy = aA2
		goto cV
	}
	if uint32(azY+W6<<2) < uint32(Jz) {
		goto XI
	}
	bGG = ab + 9
	if uint32(bGG) < uint32(Jg) {
		goto XJ
	}
	bGH = Jg
XK:
	yS = Jz
	aA4 = aA2
XL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bGH) <= uint32(yS) {
		ab = yS
		yy = aA4
		goto cV
	}
	c8j = *(*int64)(unsafe.Add(a, uint32(d+yS&e)))
	bGI = base.I32_wrap_i64(int64(uint64(c8j*Oq) >> 49))
	bGJ = 1
	bGK = Jj + bGI<<(uint(bGJ)%32)
	bGL = int32(*(*uint16)(unsafe.Add(a, uint32(bGK))))
	cGD = bGL + bGJ
	*(*uint16)(unsafe.Add(a, uint32(bGK))) = uint16(cGD)
	cGE = *(*int32)(unsafe.Add(a, uint32(f)+64))
	Xu = 2
	cGF = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Jh+bGL&cGE<<(uint(Xu)%32)+bGI<<(uint(cGF)%32)<<(uint(Xu)%32)))) = yS
	yS = yS + Xu
	aA4 = aA4 + Xu
	goto XL
kg:
	if uint32(aAq) < 1061 {
		goto kh
	}
	bE0 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	cFW = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cFX = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bE1 = bEX
	aAr = bEY
	bE2 = aAq
	yH = ab
	aAs = az3
	bE3 = bEZ
	bE4 = az2
	aAt = bEg
	aAu = yy
	aAv = 0
XM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aAw = 1
	bE5 = aAr - aAw
	Jn = aAs - aAw
	cP = yH + aAw
	bE6 = cP + azW
	if uint32(bE6) < uint32(dl) {
		goto XN
	}
	Xf = dl
XO:
	if uint32(bE5) < uint32(Jn) {
		goto XP
	}
	bE7 = Jn
XQ:
	cFY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cFY < 5 {
		goto XR
	}
	bE8 = 0
XS:
	aAx = cP & e
	eW = d + aAx
	ceW = *(*int64)(unsafe.Add(a, uint32(eW)))
	bE9 = base.I32_wrap_i64(int64(uint64(ceW*Oq) >> 49))
	bFa = Jh + bE9<<(uint(cFX)%32)<<2
	if uint32(cP) < uint32(dl) {
		goto XT
	}
	aAy = dl
XU:
	cFZ = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cFZ != 0 {
		goto XV
	}
	aAz = bE4
	bFc = aAt
XW:
	Jo = *(*int32)(unsafe.Add(a, uint32(bD4+aAz<<2)))
	bFd = Jn + eW
	aAA = 0
	eX = aAA
	eY = aAA
	cQ = 1060
	cf = bE8
	oM = aAA
XX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oM == cFW {
		goto kj
	}
	aAB = *(*int32)(unsafe.Add(a, uint32(c+oM<<2)))
	if uint32(aAy) < uint32(aAB) {
		iC = eX
		iD = eY
		iE = cQ
		iF = cf
		goto p
	}
	bFe = cP - aAB
	if uint32(cP) <= uint32(bFe) {
		iC = eX
		iD = eY
		iE = cQ
		iF = cf
		goto p
	}
	bFf = cf + aAx
	if uint32(e) < uint32(bFf) {
		goto kj
	}
	bFg = bFe & e
	bFh = bFg + cf
	if uint32(e) < uint32(bFh) {
		iC = eX
		iD = eY
		iE = cQ
		iF = cf
		goto p
	}
	cF3 = int32(*(*uint8)(unsafe.Add(a, uint32(bFf+d))))
	cF4 = int32(*(*uint8)(unsafe.Add(a, uint32(bFh+d))))
	if cF3 != cF4 {
		iC = eX
		iD = eY
		iE = cQ
		iF = cf
		goto p
	}
	bFi = bFg + d
	Jp = 0
	aAC = 936
XY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bFj = Jp + eW
	if uint32(bFd-4) < uint32(bFj) {
		goto kk
	}
	cF5 = *(*int32)(unsafe.Add(a, uint32(bFj)))
	cF6 = *(*int32)(unsafe.Add(a, uint32(Jp+bFi)))
	if cF5 != cF6 {
		goto kk
	}
	Jp = Jp + 4
	aAC = aAC + 540
	goto XY
W:
	bEW = 1
	oI = yC
	oJ = yD
	iz = yE
	oK = yF
	aAg = aAg + bEW
	oL = yG
	Xe = Xe + bEW
	bEM = bEN
	goto XE
XZ:
	iA = Jm
	aAm = aAj
	aAn = aAk
	aAo = aAl
X0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bET = iA + aAi
	if uint32(bEQ) <= uint32(bET) {
		goto kl
	}
	cFS = int32(*(*uint8)(unsafe.Add(a, uint32(iA+it))))
	cFT = int32(*(*uint8)(unsafe.Add(a, uint32(bET))))
	if cFS != cFT {
		goto kl
	}
	iA = iA + 1
	aAm = aAm + 4
	aAn = aAn - 135
	aAo = aAo - 6
	goto X0
ki:
	goto XZ
X1:
	if iA == 0 {
		yC = oI
		yD = oJ
		yE = iz
		yF = oK
		yG = oL
		goto W
	}
	cFU = *(*int32)(unsafe.Add(a, uint32(Ji)+8))
	if uint32(cFU+iA) <= uint32(eV) {
		yC = oI
		yD = oJ
		yE = iz
		yF = oK
		yG = oL
		goto W
	}
	c8e = *(*int64)(unsafe.Add(a, uint32(Ji)+16))
	cFV = int32(*(*uint8)(unsafe.Add(a, uint32(aAh+eV))))
	aAp = int32(int64(bEa+bD3+bEP) + int64((base.I32_wrap_i64(int64(uint64(c8e)>>(uint(base.I64_extend_i32_u(aAo))%64)))&63-aAm)<<(uint(cFV)%32)))
	if uint32(bEh) < uint32(aAp) {
		yC = oI
		yD = oJ
		yE = iz
		yF = oK
		yG = oL
		goto W
	}
	bEU = (base.I32_clz(aAp)^31)*-30 - aAn
	if uint32(bEU) < uint32(iz) {
		yC = oI
		yD = oJ
		yE = iz
		yF = oK
		yG = oL
		goto W
	}
	bEV = oL + 1
	*(*int32)(unsafe.Add(a, uint32(Xd)+24)) = bEV
	yC = aAp
	yD = iA
	yE = bEU
	yF = eV - iA
	yG = bEV
	goto W
kl:
	goto X1
XN:
	Xf = bE6
	goto XO
XP:
	bE7 = bE5
	goto XQ
XR:
	bE8 = bE7
	goto XS
XT:
	aAy = cP
	goto XU
XV:
	cF0 = int32(*(*uint8)(unsafe.Add(a, uint32(aAt+bD5))))
	bFb = int32(*(*uint8)(unsafe.Add(a, uint32(d+yH&e))))
	cF1 = int32(*(*uint8)(unsafe.Add(a, uint32(D+bFb))))
	cF2 = int32(*(*uint8)(unsafe.Add(a, uint32(bD6+(cF0|cF1)))))
	aAz = cF2
	bFc = bFb
	goto XW
X2:
	bFo = Jj + bE9<<1
	Jq = int32(*(*uint16)(unsafe.Add(a, uint32(bFo))))
	bFp = Jq - bEu
	if uint32(bFp) <= uint32(Jq) {
		goto X3
	}
	bFq = 0
X4:
	bFr = 3
	if uint32(cf) <= uint32(bFr) {
		goto X5
	}
	bFs = cf
X6:
	bFt = eW + 4
	bFu = bFt + aAs
	Xh = eX
	Xi = eY
	bFv = Jq
	Xj = cQ
	aAE = bFs
X7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bFw = aAE + aAx
	yI = bFv
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(yI) <= uint32(bFq) {
		goto km
	}
	yJ = yI - 1
	bFx = *(*int32)(unsafe.Add(a, uint32(bFa+bE0&yJ<<2)))
	aAF = cP - bFx
	if base.B2i32(uint32(e) < uint32(bFw))|base.B2i32(uint32(aAy) < uint32(aAF)) != 0 {
		goto km
	}
	bFy = bFx & e
	bFz = bFy + aAE
	if uint32(e) < uint32(bFz) {
		yI = yJ
		goto ci
	}
	cF9 = *(*int32)(unsafe.Add(a, uint32(d+bFw-3)))
	cGa = *(*int32)(unsafe.Add(a, uint32(bFz+d-3)))
	if cF9 != cGa {
		yI = yJ
		goto ci
	}
	aAG = bFy + d
	cGb = *(*int32)(unsafe.Add(a, uint32(aAG)))
	if cGb != base.I32_wrap_i64(ceW) {
		yI = yJ
		goto ci
	}
	bFA = 4
	aAH = bFA
	aAI = 1500
	Xk = 0
X8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bFB = Xk + bFt
	if uint32(bFu-9) < uint32(bFB) {
		goto kn
	}
	cGc = *(*int32)(unsafe.Add(a, uint32(bFB)))
	cGd = *(*int32)(unsafe.Add(a, uint32(Xk+(aAG+bFA))))
	if cGc != cGd {
		goto kn
	}
	bFC = 4
	aAH = aAH + bFC
	aAI = aAI + 540
	Xk = Xk + bFC
	goto X8
kj:
	goto X2
p:
	eX = iC
	eY = iD
	cQ = iE
	cf = iF
	oM = oM + 1
	goto XX
X9:
	iB = Jp
	Xg = aAC
Ya:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bFk = iB + eW
	if uint32(bFd) <= uint32(bFk) {
		goto ko
	}
	cF7 = int32(*(*uint8)(unsafe.Add(a, uint32(iB+bFi))))
	cF8 = int32(*(*uint8)(unsafe.Add(a, uint32(bFk))))
	if cF7 != cF8 {
		goto ko
	}
	iB = iB + 1
	Xg = Xg + 135
	goto Ya
kk:
	goto X9
Yb:
	bFl = 2
	if (base.B2i32(iB != bFl)|base.B2i32(1 < uint32(oM)))&base.B2i32(uint32(iB) <= uint32(bFl)) != 0 {
		iC = eX
		iD = eY
		iE = cQ
		iF = cf
		goto p
	}
	bFm = Xg + 39
	if uint32(bFm) <= uint32(cQ) {
		iC = eX
		iD = eY
		iE = cQ
		iF = cf
		goto p
	}
	bFn = 14
	if oM != 0 {
		goto Yc
	}
	aAD = bFm
Yd:
	if uint32(aAD) <= uint32(cQ) {
		iC = eX
		iD = eY
		iE = cQ
		iF = cf
		goto p
	}
	iC = aAB
	iD = iB
	iE = aAD
	iF = iB
	goto p
ko:
	goto Yb
Yc:
	aAD = Xg - int32(base.Ui32(int32(117264))>>(uint(oM&bFn)%32))&bFn
	goto Yd
X3:
	bFq = bFp
	goto X4
X5:
	bFs = bFr
	goto X6
Ye:
	Xh = aAF
	Xi = yK
	bFv = yJ
	Xj = bGw
	aAE = yK
	goto X7
kp:
	bGw = (base.I32_clz(aAF)^31)*-30 + aAJ
	if uint32(bGw) <= uint32(Xj) {
		yI = yJ
		goto ci
	}
	goto Ye
km:
	cGg = Jq + 1
	*(*uint16)(unsafe.Add(a, uint32(bFo))) = uint16(cGg)
	*(*int32)(unsafe.Add(a, uint32(bFa+Jq&bE0<<2))) = cP
	aAK = 0
	if Xj != 1060 {
		Js = Xh
		Jt = Xi
		Ju = aAK
		Xn = Xj
		goto dx
	}
	bFE = 1060
	Xl = *(*int32)(unsafe.Add(a, uint32(f)+76))
	bFF = *(*int32)(unsafe.Add(a, uint32(Xl)+24))
	bFG = *(*int32)(unsafe.Add(a, uint32(Xl)+20))
	if uint32(bFF) < uint32(int32(uint32(bFG)>>7)) {
		Js = Xh
		Jt = Xi
		Ju = aAK
		Xn = bFE
		goto dx
	}
	cGh = *(*int32)(unsafe.Add(a, uint32(eW)))
	cGi = *(*int32)(unsafe.Add(a, uint32(Jo)+28))
	oN = Xh
	oO = Xi
	oP = aAK
	iG = bFE
	Xm = int32(uint32(cGh*506832829)>>17) & 32766
	bFH = bFG
	oQ = bFF
	aAL = 0
Yf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aAL == 2 {
		Js = oN
		Jt = oO
		Ju = oP
		Xn = iG
		goto dx
	}
	bFI = bFH + 1
	*(*int32)(unsafe.Add(a, uint32(Xl)+20)) = bFI
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(Xm+cGi))))
	if base.B2i32(eZ == 0)|base.B2i32(uint32(Jn) < uint32(eZ)) != 0 {
		yL = oN
		yM = oO
		yN = oP
		yO = iG
		yP = oQ
		goto X
	}
	aAM = *(*int32)(unsafe.Add(a, uint32(Jo)))
	cGj = *(*int32)(unsafe.Add(a, uint32(aAM)+164))
	bFJ = eZ << 2
	cGk = *(*int32)(unsafe.Add(a, uint32(aAM+bFJ)+32))
	cGl = *(*int32)(unsafe.Add(a, uint32(Jo)+24))
	bFK = int32(*(*uint16)(unsafe.Add(a, uint32(cGl+Xm<<1))))
	aAN = cGj + cGk + bFK*eZ
	bFL = aAN + eZ
	bFM = 0
	Jr = bFM
	aAO = bFM - bFJ
	aAP = -960
	aAQ = eZ * 6
Yg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bFN = Jr + aAN
	if uint32(bFL-4) < uint32(bFN) {
		goto kq
	}
	cGm = *(*int32)(unsafe.Add(a, uint32(bFN)))
	cGn = *(*int32)(unsafe.Add(a, uint32(Jr+eW)))
	if cGm != cGn {
		goto kq
	}
	Jr = Jr + 4
	aAO = aAO + 16
	aAP = aAP - 540
	aAQ = aAQ - 24
	goto Yg
Yh:
	yK = aAH
	aAJ = aAI
Yi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bFD = yK + eW
	if uint32(bFu-5) <= uint32(bFD) {
		goto kp
	}
	cGe = int32(*(*uint8)(unsafe.Add(a, uint32(yK+aAG))))
	cGf = int32(*(*uint8)(unsafe.Add(a, uint32(bFD))))
	if cGe != cGf {
		goto kp
	}
	yK = yK + 1
	aAJ = aAJ + 135
	goto Yi
kn:
	goto Yh
dx:
	if uint32(Xn) < uint32(bE2+175) {
		goto Yj
	}
	aAV = aAu + 1
	if 2 < uint32(aAv) {
		ar = Js
		oR = Jt
		Xo = Ju
		Jv = cP
		cg = aAV
		Xp = Xf
		goto kr
	}
	if uint32(yH+9) < uint32(Jf) {
		bE1 = Js
		aAr = Jt
		bE2 = Xn
		yH = cP
		aAs = Jn
		bE3 = Ju
		bE4 = aAz
		aAt = bFc
		aAu = aAV
		aAv = aAv + 1
		goto XM
	}
	ar = Js
	oR = Jt
	Xo = Ju
	Jv = cP
	cg = aAV
	Xp = Xf
kr:
	cGs = base.B2i32(uint32(Xp+azV) < uint32(ar))
	if uint32(Xp+azV) < uint32(ar) {
		goto ks
	}
	bFU = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar == bFU {
		oT = 0
		goto cj
	}
	bFV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bFV == ar {
		dm = 1
		goto bi
	}
	bFW = ar + 3
	bFX = bFW - bFU
	if uint32(bFX) <= 6 {
		goto Yk
	}
	bFY = bFW - bFV
	if uint32(bFY) <= 6 {
		goto Yl
	}
	cGt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cGt == ar {
		dm = 2
		goto bi
	}
	cGu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar != cGu {
		goto ks
	}
	dm = 3
bi:
	if base.B2i32(dm == 0)|cGs != 0 {
		oT = dm
		goto cj
	}
	c8g = *(*int64)(unsafe.Add(a, uint32(c)+4))
	oS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = oS
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c8g
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	bFZ = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if bFZ < 5 {
		oT = dm
		goto cj
	}
	bF0 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ar + bF0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ar - bF0
	bF1 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ar + bF1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar - bF1
	bF2 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar + bF2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar - bF2
	if uint32(bFZ) < 11 {
		oT = dm
		goto cj
	}
	bF3 = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = oS + bF3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = oS - bF3
	bF4 = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = oS + bF4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oS - bF4
	bF5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = oS + bF5
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = oS - bF5
	oT = dm
cj:
	*(*int32)(unsafe.Add(a, uint32(is))) = cg
	*(*int32)(unsafe.Add(a, uint32(is)+4)) = oR | Xo<<25
	bF6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bF7 = bF6 + 16
	if uint32(bF7) <= uint32(oT) {
		goto Ym
	}
	aAX = oT
	bGc = 0
Yn:
	*(*int32)(unsafe.Add(a, uint32(is)+8)) = bGc
	*(*uint16)(unsafe.Add(a, uint32(is)+14)) = uint16(aAX)
	yQ = oR + Xo
	cGv = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cGv + cg
	if uint32(cg) <= 5 {
		oU = cg
		goto ck
	}
	if uint32(cg) <= 129 {
		goto Yo
	}
	if uint32(cg) <= 2113 {
		oU = base.I32_clz(cg-66) ^ 31 + 10
		goto ck
	}
	if uint32(cg) < 6210 {
		oU = 21
		goto ck
	}
	if uint32(cg) < 22594 {
		goto Yp
	}
	bGh = 23
Yq:
	oU = bGh
ck:
	if uint32(yQ) <= 9 {
		oV = yQ - 2
		goto dy
	}
	if uint32(yQ) <= 133 {
		goto Yr
	}
	if 2117 < uint32(yQ) {
		oV = 23
		goto dy
	}
	oV = base.I32_clz(yQ-70) ^ 31 + 12
dy:
	if aAX&1023|base.B2i32(7 < uint32(oU&65535))|base.B2i32(15 < uint32(oV&65535)) == 0 {
		goto Ys
	}
	bGl = 65528
	aAY = 3
	bGm = int32(uint32(oU&bGl)>>(uint(aAY)%32))*aAY + int32(uint32(oV&bGl)>>(uint(aAY)%32))
	bGn = bGm<<6 + int32(base.Ui32(int32(5377344))>>(uint(bGm<<1)%32))&192 - -64
Yt:
	cGw = bGn | (oV&7 | oU<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(is)+12)) = uint16(cGw)
	Xs = oR + Jv
	if uint32(Xs) < uint32(azX) {
		goto Yu
	}
	Jx = azX
Yv:
	bGo = 2
	aAZ = Jv + bGo
	if uint32(ar) < uint32(int32(uint32(oR)>>(uint(bGo)%32))) {
		goto Yw
	}
	Xt = aAZ
Yx:
	if uint32(Jx) < uint32(Xt) {
		goto Yy
	}
	bGr = Jx
Yz:
	Jy = Xt
YA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bGr == Jy {
		goto YB
	}
	c8h = *(*int64)(unsafe.Add(a, uint32(d+Jy&e)))
	bGs = base.I32_wrap_i64(int64(uint64(c8h*Oq) >> 49))
	aA1 = 1
	bGt = Jj + bGs<<(uint(aA1)%32)
	bGu = int32(*(*uint16)(unsafe.Add(a, uint32(bGt))))
	cGx = bGu + aA1
	*(*uint16)(unsafe.Add(a, uint32(bGt))) = uint16(cGx)
	cGy = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bGv = 2
	cGz = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Jh+bGu&cGy<<(uint(bGv)%32)+bGs<<(uint(cGz)%32)<<(uint(bGv)%32)))) = Jy
	Jy = Jy + aA1
	goto YA
X:
	bFR = 1
	oN = yL
	oO = yM
	oP = yN
	iG = yO
	Xm = Xm + bFR
	bFH = bFI
	oQ = yP
	aAL = aAL + bFR
	goto Yf
YC:
	iH = Jr
	aAR = aAO
	aAS = aAP
	aAT = aAQ
YD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bFO = iH + aAN
	if uint32(bFL) <= uint32(bFO) {
		goto kt
	}
	cGo = int32(*(*uint8)(unsafe.Add(a, uint32(iH+eW))))
	cGp = int32(*(*uint8)(unsafe.Add(a, uint32(bFO))))
	if cGo != cGp {
		goto kt
	}
	iH = iH + 1
	aAR = aAR + 4
	aAS = aAS - 135
	aAT = aAT - 6
	goto YD
kq:
	goto YC
YE:
	if iH == 0 {
		yL = oN
		yM = oO
		yN = oP
		yO = iG
		yP = oQ
		goto X
	}
	cGq = *(*int32)(unsafe.Add(a, uint32(Jo)+8))
	if uint32(cGq+iH) <= uint32(eZ) {
		yL = oN
		yM = oO
		yN = oP
		yO = iG
		yP = oQ
		goto X
	}
	c8f = *(*int64)(unsafe.Add(a, uint32(Jo)+16))
	cGr = int32(*(*uint8)(unsafe.Add(a, uint32(aAM+eZ))))
	aAU = int32(int64(Xf+bD3+bFK) + int64((base.I32_wrap_i64(int64(uint64(c8f)>>(uint(base.I64_extend_i32_u(aAT))%64)))&63-aAR)<<(uint(cGr)%32)))
	if uint32(bEh) < uint32(aAU) {
		yL = oN
		yM = oO
		yN = oP
		yO = iG
		yP = oQ
		goto X
	}
	bFP = (base.I32_clz(aAU)^31)*-30 - aAS
	if uint32(bFP) < uint32(iG) {
		yL = oN
		yM = oO
		yN = oP
		yO = iG
		yP = oQ
		goto X
	}
	bFQ = oQ + 1
	*(*int32)(unsafe.Add(a, uint32(Xl)+24)) = bFQ
	yL = aAU
	yM = iH
	yN = eZ - iH
	yO = bFP
	yP = bFQ
	goto X
kt:
	goto YE
Yj:
	bFS = yH + azW
	if uint32(bFS) < uint32(dl) {
		goto YF
	}
	bFT = dl
YG:
	ar = bE1
	oR = aAr
	Xo = bE3
	Jv = yH
	cg = aAu
	Xp = bFT
	goto kr
YF:
	bFT = bFS
	goto YG
ks:
	dm = ar + 15
	goto bi
Yk:
	dm = int32(base.Ui32(int32(158663784))>>(uint(bFX<<2)%32)) & 15
	goto bi
Yl:
	dm = int32(base.Ui32(int32(266017486))>>(uint(bFY<<2)%32)) & 15
	goto bi
Ym:
	Xq = 1
	Jw = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bF8 = 2
	Xr = int32(int64(oT-bF6)+int64(Xq<<(uint(Jw+bF8)%32))) - 16
	aAW = base.I32_clz(Xr) ^ 31 - Xq
	bF9 = int32(uint32(Xr)>>(uint(aAW)%32)) & Xq
	bGa = -1
	bGb = aAW - Jw
	aAX = int32(int64(Xr&int32(int64(bGa<<(uint(Jw)%32))^int64(bGa))+bF7)+int64((bF9|bGb<<(uint(Xq)%32)+65534)<<(uint(Jw)%32))) | bGb<<10
	bGc = int32(uint32(Xr-(bF9|bF8)<<(uint(aAW)%32)) >> (uint(Jw) % 32))
	goto Yn
Yo:
	bGd = 2
	bGe = cg - bGd
	bGf = 1
	bGg = base.I32_clz(bGe) ^ 31 - bGf
	oU = bGg<<(uint(bGf)%32) + int32(uint32(bGe)>>(uint(bGg)%32)) + bGd
	goto ck
Yp:
	bGh = 22
	goto Yq
Yr:
	bGi = yQ - 6
	bGj = 1
	bGk = base.I32_clz(bGi) ^ 31 - bGj
	oV = bGk<<(uint(bGj)%32) + int32(uint32(bGi)>>(uint(bGk)%32)) + 4
	goto dy
Ys:
	bGn = oV << 3 & 64
	goto Yt
Yu:
	Jx = Xs
	goto Yv
Yw:
	bGp = Xs - ar<<2
	if uint32(bGp) < uint32(aAZ) {
		goto YH
	}
	aA0 = bGp
YI:
	if uint32(Jx) < uint32(aA0) {
		goto YJ
	}
	bGq = aA0
YK:
	Xt = bGq
	goto Yx
YH:
	aA0 = aAZ
	goto YI
YJ:
	bGq = Jx
	goto YK
Yy:
	bGr = Xt
	goto Yz
YB:
	bD7 = Xs
	azY = oR<<1 + W6 + Jv
	is = is + 16
	bD8 = 0
	goto zd
XI:
	bGy = ab + 17
	if uint32(bGy) < uint32(Jg) {
		goto YL
	}
	bGz = Jg
YM:
	yR = Jz
	aA3 = aA2
YN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bGz) <= uint32(yR) {
		ab = yR
		yy = aA3
		goto cV
	}
	c8i = *(*int64)(unsafe.Add(a, uint32(d+yR&e)))
	bGA = base.I32_wrap_i64(int64(uint64(c8i*Oq) >> 49))
	bGB = 1
	bGC = Jj + bGA<<(uint(bGB)%32)
	bGD = int32(*(*uint16)(unsafe.Add(a, uint32(bGC))))
	cGA = bGD + bGB
	*(*uint16)(unsafe.Add(a, uint32(bGC))) = uint16(cGA)
	cGB = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bGE = 2
	cGC = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Jh+bGD&cGB<<(uint(bGE)%32)+bGA<<(uint(cGC)%32)<<(uint(bGE)%32)))) = yR
	bGF = 4
	yR = yR + bGF
	aA3 = aA3 + bGF
	goto YN
YL:
	bGz = bGy
	goto YM
XJ:
	bGH = bGG
	goto XK
y3:
	aA6 = aA5
	goto y4
y5:
	Xv = 64
	goto y6
y8:
	bGW = S + aA8
	if uint32(bGW) < uint32(dn) {
		goto YO
	}
	bGX = dn
YP:
	if uint32(S) < uint32(dn) {
		goto YQ
	}
	aBa = dn
YR:
	aBb = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bGY = aBb + 196608
	bGZ = S & e
	e0 = d + bGZ
	aBc = yT - S
	aBd = e0 + aBc
	bG0 = aBd - 4
	cGK = *(*int32)(unsafe.Add(a, uint32(e0)))
	Xw = int32(uint32(cGK*506832829) >> 17)
	cGL = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cGL == 0 {
		goto YS
	}
	aBe = 0
	if S == aBe {
		goto YT
	}
	bG2 = 1
	bG3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(S-bG2)&e))))
	if S == bG2 {
		aBf = aBe
		Xx = bG3
		goto ku
	}
	cGM = int32(*(*uint8)(unsafe.Add(a, uint32(d+(S-2)&e))))
	aBf = cGM
	Xx = bG3
ku:
	cGN = int32(*(*uint8)(unsafe.Add(a, uint32(aBf+bGP))))
	cGO = int32(*(*uint8)(unsafe.Add(a, uint32(Xx+D))))
	cGP = int32(*(*uint8)(unsafe.Add(a, uint32(bGQ+(cGN|cGO)))))
	bG4 = Xx
	aBg = cGP
YU:
	JA = *(*int32)(unsafe.Add(a, uint32(bGO+aBg<<2)))
	bG5 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cGQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aBh = 0
	oW = 0
	oX = aBh
	oY = aBh
	e1 = 1060
	iJ = aBh
YV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if oY != 4 {
		goto YW
	}
	bHa = 3
	if uint32(iJ) <= uint32(bHa) {
		goto YX
	}
	bHb = iJ
YY:
	aBm = aBb + Xw<<1
	cGW = int32(*(*uint16)(unsafe.Add(a, uint32(aBm)+uint32(_consts[8]))))
	cGX = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bHc = aBb + Xw<<2
	cGY = *(*int32)(unsafe.Add(a, uint32(bHc)))
	aBn = S - cGY
	aBo = oW
	aBp = oX
	bHd = 0
	aBq = bHb
	Xz = e1
	bHe = aBn
	bHf = cGX
	bHg = cGW
YZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bHh = aBq + bGZ
	yZ = bHd
	y0 = bHe
	o0 = bHf
	y1 = bHg
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o0 == 0 {
		goto kv
	}
	do = yZ + y0
	if uint32(aBa) < uint32(do) {
		goto kv
	}
	y2 = o0 - 1
	bHi = bG5 + y1&65535<<2
	y3 = int32(*(*uint16)(unsafe.Add(a, uint32(bHi))))
	y4 = int32(*(*uint16)(unsafe.Add(a, uint32(bHi)+2)))
	if uint32(e) < uint32(bHh) {
		yZ = do
		y0 = y3
		o0 = y2
		y1 = y4
		goto bj
	}
	bHj = (S - do) & e
	bHk = bHj + aBq
	if uint32(e) < uint32(bHk) {
		yZ = do
		y0 = y3
		o0 = y2
		y1 = y4
		goto bj
	}
	cGZ = *(*int32)(unsafe.Add(a, uint32(d+bHh-3)))
	cG0 = *(*int32)(unsafe.Add(a, uint32(bHk+d-3)))
	if cGZ != cG0 {
		yZ = do
		y0 = y3
		o0 = y2
		y1 = y4
		goto bj
	}
	bHl = bHj + d
	JC = 0
	aBr = 960
Y0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bHm = JC + e0
	if uint32(bG0) < uint32(bHm) {
		goto kw
	}
	cG1 = *(*int32)(unsafe.Add(a, uint32(bHm)))
	cG2 = *(*int32)(unsafe.Add(a, uint32(JC+bHl)))
	if cG1 != cG2 {
		goto kw
	}
	JC = JC + 4
	aBr = aBr + 540
	goto Y0
YO:
	bGX = bGW
	goto YP
YQ:
	aBa = S
	goto YR
YS:
	bG1 = 0
	bG4 = bG1
	aBg = bG1
	goto YU
YT:
	aBf = aBe
	Xx = 0
	goto ku
YW:
	aBi = *(*int32)(unsafe.Add(a, uint32(c+oY<<2)))
	aBj = S - aBi
	if oY != 0 {
		goto Y1
	}
Y2:
	if base.B2i32(uint32(aBa) < uint32(aBi))|base.B2i32(uint32(S) <= uint32(aBj)) != 0 {
		yV = oW
		yW = oX
		yX = e1
		yY = iJ
		goto Y
	}
	bG6 = d + aBj&e
	JB = 0
	aBk = 936
Y3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG7 = JB + e0
	if uint32(bG0) < uint32(bG7) {
		goto kx
	}
	cGS = *(*int32)(unsafe.Add(a, uint32(bG7)))
	cGT = *(*int32)(unsafe.Add(a, uint32(JB+bG6)))
	if cGS != cGT {
		goto kx
	}
	JB = JB + 4
	aBk = aBk + 540
	goto Y3
Y:
	oW = yV
	oX = yW
	oY = oY + 1
	e1 = yX
	iJ = yY
	goto YV
Y1:
	cGR = int32(*(*uint8)(unsafe.Add(a, uint32(bGY+aBj&65535))))
	if cGR != Xw&255 {
		yV = oW
		yW = oX
		yX = e1
		yY = iJ
		goto Y
	}
	goto Y2
Y4:
	oZ = JB
	Xy = aBk
Y5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG8 = oZ + e0
	if uint32(aBd) <= uint32(bG8) {
		goto ky
	}
	cGU = int32(*(*uint8)(unsafe.Add(a, uint32(oZ+bG6))))
	cGV = int32(*(*uint8)(unsafe.Add(a, uint32(bG8))))
	if cGU != cGV {
		goto ky
	}
	oZ = oZ + 1
	Xy = Xy + 135
	goto Y5
kx:
	goto Y4
Y6:
	if uint32(oZ) < 2 {
		yV = oW
		yW = oX
		yX = e1
		yY = iJ
		goto Y
	}
	bG9 = Xy + 39
	if uint32(bG9) <= uint32(e1) {
		yV = oW
		yW = oX
		yX = e1
		yY = iJ
		goto Y
	}
	if oY != 0 {
		goto Y7
	}
	aBl = bG9
Y8:
	if uint32(aBl) <= uint32(e1) {
		yV = oW
		yW = oX
		yX = e1
		yY = iJ
		goto Y
	}
	yV = aBi
	yW = oZ
	yX = aBl
	yY = oZ
	goto Y
ky:
	goto Y6
Y7:
	aBl = Xy - int32(base.Ui32(int32(117264))>>(uint(oY&2)%32))&4
	goto Y8
YX:
	bHb = bHa
	goto YY
Y9:
	aBo = do
	aBp = o1
	bHd = do
	aBq = o1
	Xz = bHo
	bHe = y3
	bHf = y2
	bHg = y4
	goto YZ
Za:
	aBt = 65535
	*(*uint8)(unsafe.Add(a, uint32(bGY+S&aBt))) = uint8(Xw)
	aBu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bHp = bG5 + aBu<<2
	if uint32(aBt) <= uint32(aBn) {
		goto Zb
	}
	bHq = aBn
Zc:
	*(*uint16)(unsafe.Add(a, uint32(bHp))) = uint16(bHq)
	cG5 = int32(*(*uint16)(unsafe.Add(a, uint32(aBm)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bHp)+2)) = uint16(cG5)
	*(*int32)(unsafe.Add(a, uint32(bHc))) = S
	cG6 = aBu + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cG6)
	*(*uint16)(unsafe.Add(a, uint32(aBm)+uint32(_consts[8]))) = uint16(aBu)
	bHr = 0
	if Xz != 1060 {
		bHF = aBo
		bHG = aBp
		aBF = Xz
		bHH = bHr
		goto kz
	}
	XA = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bHs = *(*int32)(unsafe.Add(a, uint32(XA)+24))
	bHt = *(*int32)(unsafe.Add(a, uint32(XA)+20))
	if uint32(bHs) < uint32(int32(uint32(bHt)>>7)) {
		goto kA
	}
	cG7 = *(*int32)(unsafe.Add(a, uint32(e0)))
	cG8 = *(*int32)(unsafe.Add(a, uint32(JA)+28))
	o2 = aBo
	o3 = aBp
	iK = 1060
	o4 = bHs
	o5 = bHr
	bHu = bHt
	XB = int32(uint32(cG7*506832829)>>17) & 32766
	aBv = 0
Zd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aBv == 2 {
		bHF = o2
		bHG = o3
		aBF = iK
		bHH = o5
		goto kz
	}
	bHv = bHu + 1
	*(*int32)(unsafe.Add(a, uint32(XA)+20)) = bHv
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cG8+XB))))
	if base.B2i32(e2 == 0)|base.B2i32(uint32(aBc) < uint32(e2)) != 0 {
		y5 = o2
		y6 = o3
		y7 = iK
		y8 = o4
		y9 = o5
		goto Z
	}
	aBw = *(*int32)(unsafe.Add(a, uint32(JA)))
	cG9 = *(*int32)(unsafe.Add(a, uint32(aBw)+164))
	bHw = e2 << 2
	cHa = *(*int32)(unsafe.Add(a, uint32(aBw+bHw)+32))
	cHb = *(*int32)(unsafe.Add(a, uint32(JA)+24))
	bHx = int32(*(*uint16)(unsafe.Add(a, uint32(cHb+XB<<1))))
	aBx = cG9 + cHa + bHx*e2
	bHy = aBx + e2
	bHz = 0
	JD = bHz
	aBy = e2 * 6
	aBz = bHz - bHw
	aBA = -960
Ze:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bHA = JD + aBx
	if uint32(bHy-4) < uint32(bHA) {
		goto kB
	}
	cHc = *(*int32)(unsafe.Add(a, uint32(bHA)))
	cHd = *(*int32)(unsafe.Add(a, uint32(JD+e0)))
	if cHc != cHd {
		goto kB
	}
	JD = JD + 4
	aBy = aBy - 24
	aBz = aBz + 16
	aBA = aBA - 540
	goto Ze
kv:
	goto Za
Zf:
	o1 = JC
	aBs = aBr
Zg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bHn = o1 + e0
	if uint32(aBd) <= uint32(bHn) {
		goto kC
	}
	cG3 = int32(*(*uint8)(unsafe.Add(a, uint32(o1+bHl))))
	cG4 = int32(*(*uint8)(unsafe.Add(a, uint32(bHn))))
	if cG3 != cG4 {
		goto kC
	}
	o1 = o1 + 1
	aBs = aBs + 135
	goto Zg
kw:
	goto Zf
Zh:
	if uint32(o1) < 4 {
		yZ = do
		y0 = y3
		o0 = y2
		y1 = y4
		goto bj
	}
	bHo = (base.I32_clz(do)^31)*-30 + aBs
	if uint32(bHo) <= uint32(Xz) {
		yZ = do
		y0 = y3
		o0 = y2
		y1 = y4
		goto bj
	}
	goto Y9
kC:
	goto Zh
Zb:
	bHq = aBt
	goto Zc
kA:
	bI7 = 1
	aCk = yU + bI7
	JQ = S + bI7
	if uint32(JQ) <= uint32(aA9) {
		S = JQ
		yU = aCk
		goto cU
	}
	if uint32(aA9+Xv<<2) < uint32(JQ) {
		goto Zi
	}
	bJi = S + 9
	if uint32(bJi) < uint32(aA5) {
		goto Zj
	}
	bJj = aA5
Zk:
	iR = JQ
	aCq = aCk
Zl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bJj) <= uint32(iR) {
		S = iR
		yU = aCq
		goto cU
	}
	aCr = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aCs = 65535
	cH6 = *(*int32)(unsafe.Add(a, uint32(d+iR&e)))
	aCt = int32(uint32(cH6*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aCr+iR&aCs)+uint32(_consts[7]))) = uint8(aCt)
	cH7 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aCu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bJk = 2
	bJl = cH7 + aCu<<(uint(bJk)%32)
	bJm = aCr + aCt<<(uint(bJk)%32)
	cH8 = *(*int32)(unsafe.Add(a, uint32(bJm)))
	bJn = iR - cH8
	if uint32(aCs) <= uint32(bJn) {
		goto Zm
	}
	bJo = bJn
Zn:
	*(*uint16)(unsafe.Add(a, uint32(bJl))) = uint16(bJo)
	bJp = 1
	bJq = aCr + aCt<<(uint(bJp)%32)
	cH9 = int32(*(*uint16)(unsafe.Add(a, uint32(bJq)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bJl)+2)) = uint16(cH9)
	cIa = aCu + bJp
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cIa)
	*(*int32)(unsafe.Add(a, uint32(bJm))) = iR
	*(*uint16)(unsafe.Add(a, uint32(bJq)+uint32(_consts[8]))) = uint16(aCu)
	bJr = 2
	iR = iR + bJr
	aCq = aCq + bJr
	goto Zl
kz:
	if uint32(aBF) < 1061 {
		goto kA
	}
	cHi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bHI = bHF
	aBG = bHG
	za = S
	bHJ = aBF
	XC = cHi
	bHK = bHH
	bHL = aBg
	aBH = 0
	aBI = yU
	bHM = aBc
	aBJ = bG4
Zo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = za + 1
	bHN = bu + aA8
	if uint32(bHN) < uint32(dn) {
		goto Zp
	}
	XD = dn
Zq:
	bHO = 1
	bHP = aBG - bHO
	JE = bHM - bHO
	if uint32(bHP) < uint32(JE) {
		goto Zr
	}
	bHQ = JE
Zs:
	cHj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cHj < 5 {
		goto Zt
	}
	bHR = 0
Zu:
	aBK = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bHS = aBK + 196608
	bHT = bu & e
	e3 = d + bHT
	aBL = e3 + JE
	bHU = aBL - 4
	if uint32(bu) < uint32(dn) {
		goto Zv
	}
	aBM = dn
Zw:
	cHk = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cHk != 0 {
		goto Zx
	}
	aBN = bHL
	bHW = aBJ
Zy:
	JF = *(*int32)(unsafe.Add(a, uint32(bGO+aBN<<2)))
	bHX = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cHo = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aBO = 0
	cHp = *(*int32)(unsafe.Add(a, uint32(e3)))
	XE = int32(uint32(cHp*506832829) >> 17)
	o6 = aBO
	o7 = aBO
	o8 = aBO
	e4 = 1060
	iM = bHR
Zz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o8 != 4 {
		goto ZA
	}
	bH2 = 3
	if uint32(iM) <= uint32(bH2) {
		goto ZB
	}
	bH3 = iM
ZC:
	aBT = aBK + XE<<1
	cHv = int32(*(*uint16)(unsafe.Add(a, uint32(aBT)+uint32(_consts[8]))))
	cHw = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bH4 = aBK + XE<<2
	cHx = *(*int32)(unsafe.Add(a, uint32(bH4)))
	aBU = bu - cHx
	XG = o6
	XH = o7
	bH5 = 0
	XI = e4
	bH6 = cHv
	bH7 = cHw
	aBV = bH3
	bH8 = aBU
ZD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH9 = aBV + bHT
	zf = bH5
	zg = bH6
	pa = bH7
	zh = bH8
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pa == 0 {
		goto kD
	}
	dp = zf + zh
	if uint32(aBM) < uint32(dp) {
		goto kD
	}
	zi = pa - 1
	bIa = bHX + zg&65535<<2
	zj = int32(*(*uint16)(unsafe.Add(a, uint32(bIa))))
	zk = int32(*(*uint16)(unsafe.Add(a, uint32(bIa)+2)))
	if uint32(e) < uint32(bH9) {
		zf = dp
		zg = zk
		pa = zi
		zh = zj
		goto bk
	}
	bIb = (bu - dp) & e
	bIc = bIb + aBV
	if uint32(e) < uint32(bIc) {
		zf = dp
		zg = zk
		pa = zi
		zh = zj
		goto bk
	}
	cHy = *(*int32)(unsafe.Add(a, uint32(d+bH9-3)))
	cHz = *(*int32)(unsafe.Add(a, uint32(bIc+d-3)))
	if cHy != cHz {
		zf = dp
		zg = zk
		pa = zi
		zh = zj
		goto bk
	}
	bId = bIb + d
	JH = 0
	aBW = 960
ZE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bIe = JH + e3
	if uint32(bHU) < uint32(bIe) {
		goto kE
	}
	cHA = *(*int32)(unsafe.Add(a, uint32(bIe)))
	cHB = *(*int32)(unsafe.Add(a, uint32(JH+bId)))
	if cHA != cHB {
		goto kE
	}
	JH = JH + 4
	aBW = aBW + 540
	goto ZE
Z:
	bHE = 1
	o2 = y5
	o3 = y6
	iK = y7
	o4 = y8
	o5 = y9
	bHu = bHv
	XB = XB + bHE
	aBv = aBv + bHE
	goto Zd
ZF:
	iL = JD
	aBB = aBy
	aBC = aBz
	aBD = aBA
ZG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bHB = iL + aBx
	if uint32(bHy) <= uint32(bHB) {
		goto kF
	}
	cHe = int32(*(*uint8)(unsafe.Add(a, uint32(iL+e0))))
	cHf = int32(*(*uint8)(unsafe.Add(a, uint32(bHB))))
	if cHe != cHf {
		goto kF
	}
	iL = iL + 1
	aBB = aBB - 6
	aBC = aBC + 4
	aBD = aBD - 135
	goto ZG
kB:
	goto ZF
ZH:
	if iL == 0 {
		y5 = o2
		y6 = o3
		y7 = iK
		y8 = o4
		y9 = o5
		goto Z
	}
	cHg = *(*int32)(unsafe.Add(a, uint32(JA)+8))
	if uint32(cHg+iL) <= uint32(e2) {
		y5 = o2
		y6 = o3
		y7 = iK
		y8 = o4
		y9 = o5
		goto Z
	}
	c8k = *(*int64)(unsafe.Add(a, uint32(JA)+16))
	cHh = int32(*(*uint8)(unsafe.Add(a, uint32(aBw+e2))))
	aBE = int32(int64(bGX+bGT+bHx) + int64((base.I32_wrap_i64(int64(uint64(c8k)>>(uint(base.I64_extend_i32_u(aBB))%64)))&63-aBC)<<(uint(cHh)%32)))
	if uint32(cGQ) < uint32(aBE) {
		y5 = o2
		y6 = o3
		y7 = iK
		y8 = o4
		y9 = o5
		goto Z
	}
	bHC = (base.I32_clz(aBE)^31)*-30 - aBD
	if uint32(bHC) < uint32(iK) {
		y5 = o2
		y6 = o3
		y7 = iK
		y8 = o4
		y9 = o5
		goto Z
	}
	bHD = o4 + 1
	*(*int32)(unsafe.Add(a, uint32(XA)+24)) = bHD
	y5 = aBE
	y6 = iL
	y7 = bHC
	y8 = bHD
	y9 = e2 - iL
	goto Z
kF:
	goto ZH
Zp:
	XD = bHN
	goto Zq
Zr:
	bHQ = bHP
	goto Zs
Zt:
	bHR = bHQ
	goto Zu
Zv:
	aBM = bu
	goto Zw
Zx:
	cHl = int32(*(*uint8)(unsafe.Add(a, uint32(aBJ+bGP))))
	bHV = int32(*(*uint8)(unsafe.Add(a, uint32(d+za&e))))
	cHm = int32(*(*uint8)(unsafe.Add(a, uint32(D+bHV))))
	cHn = int32(*(*uint8)(unsafe.Add(a, uint32(bGQ+(cHl|cHm)))))
	aBN = cHn
	bHW = bHV
	goto Zy
ZA:
	aBP = *(*int32)(unsafe.Add(a, uint32(c+o8<<2)))
	aBQ = bu - aBP
	if o8 != 0 {
		goto ZI
	}
ZJ:
	if base.B2i32(uint32(aBM) < uint32(aBP))|base.B2i32(uint32(bu) <= uint32(aBQ)) != 0 {
		zb = o6
		zc = o7
		zd = e4
		ze = iM
		goto aa
	}
	bHY = d + aBQ&e
	JG = 0
	aBR = 936
ZK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bHZ = JG + e3
	if uint32(bHU) < uint32(bHZ) {
		goto kG
	}
	cHr = *(*int32)(unsafe.Add(a, uint32(bHZ)))
	cHs = *(*int32)(unsafe.Add(a, uint32(JG+bHY)))
	if cHr != cHs {
		goto kG
	}
	JG = JG + 4
	aBR = aBR + 540
	goto ZK
aa:
	o6 = zb
	o7 = zc
	o8 = o8 + 1
	e4 = zd
	iM = ze
	goto Zz
ZI:
	cHq = int32(*(*uint8)(unsafe.Add(a, uint32(bHS+aBQ&65535))))
	if cHq != XE&255 {
		zb = o6
		zc = o7
		zd = e4
		ze = iM
		goto aa
	}
	goto ZJ
ZL:
	o9 = JG
	XF = aBR
ZM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH0 = o9 + e3
	if uint32(aBL) <= uint32(bH0) {
		goto kH
	}
	cHt = int32(*(*uint8)(unsafe.Add(a, uint32(o9+bHY))))
	cHu = int32(*(*uint8)(unsafe.Add(a, uint32(bH0))))
	if cHt != cHu {
		goto kH
	}
	o9 = o9 + 1
	XF = XF + 135
	goto ZM
kG:
	goto ZL
ZN:
	if uint32(o9) < 2 {
		zb = o6
		zc = o7
		zd = e4
		ze = iM
		goto aa
	}
	bH1 = XF + 39
	if uint32(bH1) <= uint32(e4) {
		zb = o6
		zc = o7
		zd = e4
		ze = iM
		goto aa
	}
	if o8 != 0 {
		goto ZO
	}
	aBS = bH1
ZP:
	if uint32(aBS) <= uint32(e4) {
		zb = o6
		zc = o7
		zd = e4
		ze = iM
		goto aa
	}
	zb = aBP
	zc = o9
	zd = aBS
	ze = o9
	goto aa
kH:
	goto ZN
ZO:
	aBS = XF - int32(base.Ui32(int32(117264))>>(uint(o8&2)%32))&4
	goto ZP
ZB:
	bH3 = bH2
	goto ZC
ZQ:
	XG = dp
	XH = pb
	bH5 = dp
	XI = bIg
	bH6 = zk
	bH7 = zi
	aBV = pb
	bH8 = zj
	goto ZD
ZR:
	XJ = 65535
	*(*uint8)(unsafe.Add(a, uint32(bHS+bu&XJ))) = uint8(XE)
	bIh = bHX + XC&XJ<<2
	if uint32(XJ) <= uint32(aBU) {
		goto ZS
	}
	bIi = aBU
ZT:
	*(*uint16)(unsafe.Add(a, uint32(bIh))) = uint16(bIi)
	cHE = int32(*(*uint16)(unsafe.Add(a, uint32(aBT)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bIh)+2)) = uint16(cHE)
	*(*int32)(unsafe.Add(a, uint32(bH4))) = bu
	bIj = XC + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(bIj)
	*(*uint16)(unsafe.Add(a, uint32(aBT)+uint32(_consts[8]))) = uint16(XC)
	aBY = 0
	if XI != 1060 {
		JJ = XG
		JK = XH
		JL = aBY
		XM = XI
		goto dz
	}
	bIk = 1060
	XK = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bIl = *(*int32)(unsafe.Add(a, uint32(XK)+24))
	bIm = *(*int32)(unsafe.Add(a, uint32(XK)+20))
	if uint32(bIl) < uint32(int32(uint32(bIm)>>7)) {
		JJ = XG
		JK = XH
		JL = aBY
		XM = bIk
		goto dz
	}
	cHF = *(*int32)(unsafe.Add(a, uint32(e3)))
	cHG = *(*int32)(unsafe.Add(a, uint32(JF)+28))
	pc = XG
	pd = XH
	pe = aBY
	iN = bIk
	XL = int32(uint32(cHF*506832829)>>17) & 32766
	aBZ = 0
	pf = bIl
	bIn = bIm
ZU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aBZ == 2 {
		JJ = pc
		JK = pd
		JL = pe
		XM = iN
		goto dz
	}
	bIo = bIn + 1
	*(*int32)(unsafe.Add(a, uint32(XK)+20)) = bIo
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(XL+cHG))))
	if base.B2i32(e5 == 0)|base.B2i32(uint32(JE) < uint32(e5)) != 0 {
		zl = pc
		zm = pd
		zn = pe
		zo = iN
		zp = pf
		goto ab
	}
	aB0 = *(*int32)(unsafe.Add(a, uint32(JF)))
	cHH = *(*int32)(unsafe.Add(a, uint32(aB0)+164))
	bIp = e5 << 2
	cHI = *(*int32)(unsafe.Add(a, uint32(aB0+bIp)+32))
	cHJ = *(*int32)(unsafe.Add(a, uint32(JF)+24))
	bIq = int32(*(*uint16)(unsafe.Add(a, uint32(cHJ+XL<<1))))
	aB1 = cHH + cHI + bIq*e5
	bIr = aB1 + e5
	bIs = 0
	JI = bIs
	aB2 = e5 * 6
	aB3 = bIs - bIp
	aB4 = -960
ZV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bIt = JI + aB1
	if uint32(bIr-4) < uint32(bIt) {
		goto kI
	}
	cHK = *(*int32)(unsafe.Add(a, uint32(bIt)))
	cHL = *(*int32)(unsafe.Add(a, uint32(JI+e3)))
	if cHK != cHL {
		goto kI
	}
	JI = JI + 4
	aB2 = aB2 - 24
	aB3 = aB3 + 16
	aB4 = aB4 - 540
	goto ZV
kD:
	goto ZR
ZW:
	pb = JH
	aBX = aBW
ZX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bIf = pb + e3
	if uint32(aBL) <= uint32(bIf) {
		goto kJ
	}
	cHC = int32(*(*uint8)(unsafe.Add(a, uint32(pb+bId))))
	cHD = int32(*(*uint8)(unsafe.Add(a, uint32(bIf))))
	if cHC != cHD {
		goto kJ
	}
	pb = pb + 1
	aBX = aBX + 135
	goto ZX
kE:
	goto ZW
ZY:
	if uint32(pb) < 4 {
		zf = dp
		zg = zk
		pa = zi
		zh = zj
		goto bk
	}
	bIg = (base.I32_clz(dp)^31)*-30 + aBX
	if uint32(bIg) <= uint32(XI) {
		zf = dp
		zg = zk
		pa = zi
		zh = zj
		goto bk
	}
	goto ZQ
kJ:
	goto ZY
ZS:
	bIi = XJ
	goto ZT
dz:
	if uint32(XM) < uint32(bHJ+175) {
		goto ZZ
	}
	aB9 = aBI + 1
	if 2 < uint32(aBH) {
		bv = JJ
		pg = JK
		XN = JL
		JM = bu
		ch = aB9
		XO = XD
		goto kK
	}
	if uint32(za+5) < uint32(yT) {
		bHI = JJ
		aBG = JK
		za = bu
		bHJ = XM
		XC = bIj
		bHK = JL
		bHL = aBN
		aBH = aBH + 1
		aBI = aB9
		bHM = JE
		aBJ = bHW
		goto Zo
	}
	bv = JJ
	pg = JK
	XN = JL
	JM = bu
	ch = aB9
	XO = XD
kK:
	cHQ = base.B2i32(uint32(XO+aA7) < uint32(bv))
	if uint32(XO+aA7) < uint32(bv) {
		goto kL
	}
	bIA = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv == bIA {
		JN = 0
		goto kM
	}
	bIB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bIB == bv {
		iP = 1
		goto bl
	}
	bIC = bv + 3
	bID = bIC - bIA
	if uint32(bID) <= 6 {
		goto Z0
	}
	bIE = bIC - bIB
	if uint32(bIE) <= 6 {
		goto Z1
	}
	cHR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cHR == bv {
		iP = 2
		goto bl
	}
	cHS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bv != cHS {
		goto kL
	}
	iP = 3
bl:
	if base.B2i32(iP == 0)|cHQ != 0 {
		JN = iP
		goto kM
	}
	cHT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cHT
	c8m = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c8m
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	JN = iP
kM:
	*(*int32)(unsafe.Add(a, uint32(iI))) = ch
	*(*int32)(unsafe.Add(a, uint32(iI)+4)) = pg | XN<<25
	bIF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bIG = bIF + 16
	if uint32(bIG) <= uint32(JN) {
		goto Z2
	}
	aCb = JN
	bIL = 0
Z3:
	*(*int32)(unsafe.Add(a, uint32(iI)+8)) = bIL
	*(*uint16)(unsafe.Add(a, uint32(iI)+14)) = uint16(aCb)
	zq = pg + XN
	cHU = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cHU + ch
	if uint32(ch) <= 5 {
		ph = ch
		goto cl
	}
	if uint32(ch) <= 129 {
		goto Z4
	}
	if uint32(ch) <= 2113 {
		ph = base.I32_clz(ch-66) ^ 31 + 10
		goto cl
	}
	if uint32(ch) < 6210 {
		ph = 21
		goto cl
	}
	if uint32(ch) < 22594 {
		goto Z5
	}
	bIQ = 23
Z6:
	ph = bIQ
cl:
	if uint32(zq) <= 9 {
		pi = zq - 2
		goto dA
	}
	if uint32(zq) <= 133 {
		goto Z7
	}
	if 2117 < uint32(zq) {
		pi = 23
		goto dA
	}
	pi = base.I32_clz(zq-70) ^ 31 + 12
dA:
	if aCb&1023|base.B2i32(7 < uint32(ph&65535))|base.B2i32(15 < uint32(pi&65535)) == 0 {
		goto Z8
	}
	bIU = 65528
	aCc = 3
	bIV = int32(uint32(ph&bIU)>>(uint(aCc)%32))*aCc + int32(uint32(pi&bIU)>>(uint(aCc)%32))
	bIW = bIV<<6 + int32(base.Ui32(int32(5377344))>>(uint(bIV<<1)%32))&192 - -64
Z9:
	cHV = bIW | (pi&7 | ph<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(iI)+12)) = uint16(cHV)
	XR = pg + JM
	if uint32(XR) < uint32(aA6) {
		goto aaa
	}
	JP = aA6
aab:
	bIX = 2
	aCd = JM + bIX
	if uint32(bv) < uint32(int32(uint32(pg)>>(uint(bIX)%32))) {
		goto aac
	}
	XS = aCd
aad:
	if uint32(JP) < uint32(XS) {
		goto aae
	}
	bI0 = JP
aaf:
	pj = XS
aag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI0 == pj {
		goto aah
	}
	aCf = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aCg = 65535
	cHW = *(*int32)(unsafe.Add(a, uint32(d+e&pj)))
	aCh = int32(uint32(cHW*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aCf+pj&aCg)+uint32(_consts[7]))) = uint8(aCh)
	cHX = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aCi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bI1 = 2
	bI2 = cHX + aCi<<(uint(bI1)%32)
	bI3 = aCf + aCh<<(uint(bI1)%32)
	cHY = *(*int32)(unsafe.Add(a, uint32(bI3)))
	bI4 = pj - cHY
	if uint32(aCg) <= uint32(bI4) {
		goto aai
	}
	bI5 = bI4
aaj:
	*(*uint16)(unsafe.Add(a, uint32(bI2))) = uint16(bI5)
	aCj = 1
	bI6 = aCf + aCh<<(uint(aCj)%32)
	cHZ = int32(*(*uint16)(unsafe.Add(a, uint32(bI6)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bI2)+2)) = uint16(cHZ)
	cH0 = aCi + aCj
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cH0)
	*(*int32)(unsafe.Add(a, uint32(bI3))) = pj
	*(*uint16)(unsafe.Add(a, uint32(bI6)+uint32(_consts[8]))) = uint16(aCi)
	pj = pj + aCj
	goto aag
ab:
	bIx = 1
	pc = zl
	pd = zm
	pe = zn
	iN = zo
	XL = XL + bIx
	aBZ = aBZ + bIx
	pf = zp
	bIn = bIo
	goto ZU
aak:
	iO = JI
	aB5 = aB2
	aB6 = aB3
	aB7 = aB4
aal:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bIu = iO + aB1
	if uint32(bIr) <= uint32(bIu) {
		goto kN
	}
	cHM = int32(*(*uint8)(unsafe.Add(a, uint32(iO+e3))))
	cHN = int32(*(*uint8)(unsafe.Add(a, uint32(bIu))))
	if cHM != cHN {
		goto kN
	}
	iO = iO + 1
	aB5 = aB5 - 6
	aB6 = aB6 + 4
	aB7 = aB7 - 135
	goto aal
kI:
	goto aak
aam:
	if iO == 0 {
		zl = pc
		zm = pd
		zn = pe
		zo = iN
		zp = pf
		goto ab
	}
	cHO = *(*int32)(unsafe.Add(a, uint32(JF)+8))
	if uint32(cHO+iO) <= uint32(e5) {
		zl = pc
		zm = pd
		zn = pe
		zo = iN
		zp = pf
		goto ab
	}
	c8l = *(*int64)(unsafe.Add(a, uint32(JF)+16))
	cHP = int32(*(*uint8)(unsafe.Add(a, uint32(aB0+e5))))
	aB8 = int32(int64(XD+bGT+bIq) + int64((base.I32_wrap_i64(int64(uint64(c8l)>>(uint(base.I64_extend_i32_u(aB5))%64)))&63-aB6)<<(uint(cHP)%32)))
	if uint32(cHo) < uint32(aB8) {
		zl = pc
		zm = pd
		zn = pe
		zo = iN
		zp = pf
		goto ab
	}
	bIv = (base.I32_clz(aB8)^31)*-30 - aB7
	if uint32(bIv) < uint32(iN) {
		zl = pc
		zm = pd
		zn = pe
		zo = iN
		zp = pf
		goto ab
	}
	bIw = pf + 1
	*(*int32)(unsafe.Add(a, uint32(XK)+24)) = bIw
	zl = aB8
	zm = iO
	zn = e5 - iO
	zo = bIv
	zp = bIw
	goto ab
kN:
	goto aam
ZZ:
	bIy = za + aA8
	if uint32(bIy) < uint32(dn) {
		goto aan
	}
	bIz = dn
aao:
	bv = bHI
	pg = aBG
	XN = bHK
	JM = za
	ch = aBI
	XO = bIz
	goto kK
aan:
	bIz = bIy
	goto aao
kL:
	iP = bv + 15
	goto bl
Z0:
	iP = int32(base.Ui32(int32(158663784))>>(uint(bID<<2)%32)) & 15
	goto bl
Z1:
	iP = int32(base.Ui32(int32(266017486))>>(uint(bIE<<2)%32)) & 15
	goto bl
Z2:
	XP = 1
	JO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bIH = 2
	XQ = int32(int64(JN-bIF)+int64(XP<<(uint(JO+bIH)%32))) - 16
	aCa = base.I32_clz(XQ) ^ 31 - XP
	bII = int32(uint32(XQ)>>(uint(aCa)%32)) & XP
	bIJ = -1
	bIK = aCa - JO
	aCb = int32(int64(XQ&int32(int64(bIJ<<(uint(JO)%32))^int64(bIJ))+bIG)+int64((bII|bIK<<(uint(XP)%32)+65534)<<(uint(JO)%32))) | bIK<<10
	bIL = int32(uint32(XQ-(bII|bIH)<<(uint(aCa)%32)) >> (uint(JO) % 32))
	goto Z3
Z4:
	bIM = 2
	bIN = ch - bIM
	bIO = 1
	bIP = base.I32_clz(bIN) ^ 31 - bIO
	ph = bIP<<(uint(bIO)%32) + int32(uint32(bIN)>>(uint(bIP)%32)) + bIM
	goto cl
Z5:
	bIQ = 22
	goto Z6
Z7:
	bIR = zq - 6
	bIS = 1
	bIT = base.I32_clz(bIR) ^ 31 - bIS
	pi = bIT<<(uint(bIS)%32) + int32(uint32(bIR)>>(uint(bIT)%32)) + 4
	goto dA
Z8:
	bIW = pi << 3 & 64
	goto Z9
aaa:
	JP = XR
	goto aab
aac:
	bIY = XR - bv<<2
	if uint32(bIY) < uint32(aCd) {
		goto aap
	}
	aCe = bIY
aaq:
	if uint32(JP) < uint32(aCe) {
		goto aar
	}
	bIZ = aCe
aas:
	XS = bIZ
	goto aad
aap:
	aCe = aCd
	goto aaq
aar:
	bIZ = JP
	goto aas
aae:
	bI0 = XS
	goto aaf
aah:
	bGU = XR
	bGV = 0
	iI = iI + 16
	aA9 = pg<<1 + Xv + JM
	goto y7
aai:
	bI5 = aCg
	goto aaj
Zi:
	bI8 = S + 17
	if uint32(bI8) < uint32(bGR) {
		goto aat
	}
	bI9 = bGR
aau:
	iQ = JQ
	aCl = aCk
aav:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bI9) <= uint32(iQ) {
		S = iQ
		yU = aCl
		goto cU
	}
	aCm = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aCn = 65535
	cH1 = *(*int32)(unsafe.Add(a, uint32(d+iQ&e)))
	aCo = int32(uint32(cH1*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aCm+iQ&aCn)+uint32(_consts[7]))) = uint8(aCo)
	cH2 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aCp = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bJa = 2
	bJb = cH2 + aCp<<(uint(bJa)%32)
	bJc = aCm + aCo<<(uint(bJa)%32)
	cH3 = *(*int32)(unsafe.Add(a, uint32(bJc)))
	bJd = iQ - cH3
	if uint32(aCn) <= uint32(bJd) {
		goto aaw
	}
	bJe = bJd
aax:
	*(*uint16)(unsafe.Add(a, uint32(bJb))) = uint16(bJe)
	bJf = 1
	bJg = aCm + aCo<<(uint(bJf)%32)
	cH4 = int32(*(*uint16)(unsafe.Add(a, uint32(bJg)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bJb)+2)) = uint16(cH4)
	cH5 = aCp + bJf
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cH5)
	*(*int32)(unsafe.Add(a, uint32(bJc))) = iQ
	*(*uint16)(unsafe.Add(a, uint32(bJg)+uint32(_consts[8]))) = uint16(aCp)
	bJh = 4
	iQ = iQ + bJh
	aCl = aCl + bJh
	goto aav
aat:
	bI9 = bI8
	goto aau
aaw:
	bJe = aCn
	goto aax
Zj:
	bJj = bJi
	goto Zk
Zm:
	bJo = aCs
	goto Zn
yX:
	aCw = aCv
	goto yY
yZ:
	XU = 64
	goto y0
y2:
	bJC = T + aCy
	if uint32(bJC) < uint32(dq) {
		goto aay
	}
	bJD = dq
aaz:
	if uint32(T) < uint32(dq) {
		goto aaA
	}
	aCA = dq
aaB:
	aCB = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bJE = aCB + 196608
	bJF = T & e
	e6 = d + bJF
	aCC = zs - T
	aCD = e6 + aCC
	bJG = aCD - 4
	cIf = *(*int32)(unsafe.Add(a, uint32(e6)))
	XV = int32(uint32(cIf*506832829) >> 17)
	cIg = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cIg == 0 {
		goto aaC
	}
	aCE = 0
	if T == aCE {
		goto aaD
	}
	bJI = 1
	bJJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+(T-bJI)&e))))
	if T == bJI {
		aCF = aCE
		XW = bJJ
		goto kO
	}
	cIh = int32(*(*uint8)(unsafe.Add(a, uint32(d+(T-2)&e))))
	aCF = cIh
	XW = bJJ
kO:
	cIi = int32(*(*uint8)(unsafe.Add(a, uint32(aCF+bJv))))
	cIj = int32(*(*uint8)(unsafe.Add(a, uint32(XW+D))))
	cIk = int32(*(*uint8)(unsafe.Add(a, uint32(bJw+(cIi|cIj)))))
	bJK = XW
	aCG = cIk
aaE:
	JR = *(*int32)(unsafe.Add(a, uint32(bJu+aCG<<2)))
	bJL = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cIl = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aCH = 0
	pk = 0
	pl = aCH
	pm = aCH
	e7 = 1060
	iT = aCH
aaF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pm != 10 {
		goto aaG
	}
	bJR = 3
	if uint32(iT) <= uint32(bJR) {
		goto aaH
	}
	bJS = iT
aaI:
	aCM = aCB + XV<<1
	cIr = int32(*(*uint16)(unsafe.Add(a, uint32(aCM)+uint32(_consts[8]))))
	cIs = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bJT = aCB + XV<<2
	cIt = *(*int32)(unsafe.Add(a, uint32(bJT)))
	aCN = T - cIt
	aCO = pk
	aCP = pl
	bJU = 0
	aCQ = bJS
	XY = e7
	bJV = cIs
	bJW = aCN
	bJX = cIr
aaJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJY = aCQ + bJF
	zy = bJU
	po = bJV
	zz = bJW
	zA = bJX
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if po == 0 {
		goto kP
	}
	dr = zy + zz
	if uint32(aCA) < uint32(dr) {
		goto kP
	}
	zB = po - 1
	bJZ = bJL + zA&65535<<2
	zC = int32(*(*uint16)(unsafe.Add(a, uint32(bJZ))))
	zD = int32(*(*uint16)(unsafe.Add(a, uint32(bJZ)+2)))
	if uint32(e) < uint32(bJY) {
		zy = dr
		po = zB
		zz = zC
		zA = zD
		goto bm
	}
	bJ0 = (T - dr) & e
	bJ1 = bJ0 + aCQ
	if uint32(e) < uint32(bJ1) {
		zy = dr
		po = zB
		zz = zC
		zA = zD
		goto bm
	}
	cIu = *(*int32)(unsafe.Add(a, uint32(d+bJY-3)))
	cIv = *(*int32)(unsafe.Add(a, uint32(bJ1+d-3)))
	if cIu != cIv {
		zy = dr
		po = zB
		zz = zC
		zA = zD
		goto bm
	}
	bJ2 = bJ0 + d
	JT = 0
	aCR = 960
aaK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ3 = JT + e6
	if uint32(bJG) < uint32(bJ3) {
		goto kQ
	}
	cIw = *(*int32)(unsafe.Add(a, uint32(bJ3)))
	cIx = *(*int32)(unsafe.Add(a, uint32(JT+bJ2)))
	if cIw != cIx {
		goto kQ
	}
	JT = JT + 4
	aCR = aCR + 540
	goto aaK
aay:
	bJD = bJC
	goto aaz
aaA:
	aCA = T
	goto aaB
aaC:
	bJH = 0
	bJK = bJH
	aCG = bJH
	goto aaE
aaD:
	aCF = aCE
	XW = 0
	goto kO
aaG:
	aCI = *(*int32)(unsafe.Add(a, uint32(c+pm<<2)))
	aCJ = T - aCI
	if pm != 0 {
		goto aaL
	}
aaM:
	if base.B2i32(uint32(aCA) < uint32(aCI))|base.B2i32(uint32(T) <= uint32(aCJ)) != 0 {
		zu = pk
		zv = pl
		zw = e7
		zx = iT
		goto ac
	}
	bJM = d + aCJ&e
	JS = 0
	aCK = 936
aaN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJN = JS + e6
	if uint32(bJG) < uint32(bJN) {
		goto kR
	}
	cIn = *(*int32)(unsafe.Add(a, uint32(bJN)))
	cIo = *(*int32)(unsafe.Add(a, uint32(JS+bJM)))
	if cIn != cIo {
		goto kR
	}
	JS = JS + 4
	aCK = aCK + 540
	goto aaN
ac:
	pk = zu
	pl = zv
	pm = pm + 1
	e7 = zw
	iT = zx
	goto aaF
aaL:
	cIm = int32(*(*uint8)(unsafe.Add(a, uint32(bJE+aCJ&65535))))
	if cIm != XV&255 {
		zu = pk
		zv = pl
		zw = e7
		zx = iT
		goto ac
	}
	goto aaM
aaO:
	pn = JS
	XX = aCK
aaP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJO = pn + e6
	if uint32(aCD) <= uint32(bJO) {
		goto kS
	}
	cIp = int32(*(*uint8)(unsafe.Add(a, uint32(pn+bJM))))
	cIq = int32(*(*uint8)(unsafe.Add(a, uint32(bJO))))
	if cIp != cIq {
		goto kS
	}
	pn = pn + 1
	XX = XX + 135
	goto aaP
kR:
	goto aaO
aaQ:
	if uint32(pn) < 2 {
		zu = pk
		zv = pl
		zw = e7
		zx = iT
		goto ac
	}
	bJP = XX + 39
	if uint32(bJP) <= uint32(e7) {
		zu = pk
		zv = pl
		zw = e7
		zx = iT
		goto ac
	}
	bJQ = 14
	if pm != 0 {
		goto aaR
	}
	aCL = bJP
aaS:
	if uint32(aCL) <= uint32(e7) {
		zu = pk
		zv = pl
		zw = e7
		zx = iT
		goto ac
	}
	zu = aCI
	zv = pn
	zw = aCL
	zx = pn
	goto ac
kS:
	goto aaQ
aaR:
	aCL = XX - int32(base.Ui32(int32(117264))>>(uint(pm&bJQ)%32))&bJQ
	goto aaS
aaH:
	bJS = bJR
	goto aaI
aaT:
	aCO = dr
	aCP = pp
	bJU = dr
	aCQ = pp
	XY = bJ5
	bJV = zB
	bJW = zC
	bJX = zD
	goto aaJ
aaU:
	aCT = 65535
	*(*uint8)(unsafe.Add(a, uint32(bJE+T&aCT))) = uint8(XV)
	aCU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bJ6 = bJL + aCU<<2
	if uint32(aCT) <= uint32(aCN) {
		goto aaV
	}
	bJ7 = aCN
aaW:
	*(*uint16)(unsafe.Add(a, uint32(bJ6))) = uint16(bJ7)
	cIA = int32(*(*uint16)(unsafe.Add(a, uint32(aCM)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bJ6)+2)) = uint16(cIA)
	*(*int32)(unsafe.Add(a, uint32(bJT))) = T
	cIB = aCU + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cIB)
	*(*uint16)(unsafe.Add(a, uint32(aCM)+uint32(_consts[8]))) = uint16(aCU)
	bJ8 = 0
	if XY != 1060 {
		bKm = aCO
		bKn = aCP
		aC5 = XY
		bKo = bJ8
		goto kT
	}
	XZ = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bJ9 = *(*int32)(unsafe.Add(a, uint32(XZ)+24))
	bKa = *(*int32)(unsafe.Add(a, uint32(XZ)+20))
	if uint32(bJ9) < uint32(int32(uint32(bKa)>>7)) {
		goto kU
	}
	cIC = *(*int32)(unsafe.Add(a, uint32(e6)))
	cID = *(*int32)(unsafe.Add(a, uint32(JR)+28))
	pq = aCO
	pr = aCP
	iU = 1060
	ps = bJ8
	bKb = bKa
	pt = bJ9
	aCV = 0
	X0 = int32(uint32(cIC*506832829)>>17) & 32766
aaX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aCV == 2 {
		bKm = pq
		bKn = pr
		aC5 = iU
		bKo = ps
		goto kT
	}
	bKc = bKb + 1
	*(*int32)(unsafe.Add(a, uint32(XZ)+20)) = bKc
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(cID+X0))))
	if base.B2i32(e8 == 0)|base.B2i32(uint32(aCC) < uint32(e8)) != 0 {
		zE = pq
		zF = pr
		zG = iU
		zH = ps
		zI = pt
		goto ad
	}
	aCW = *(*int32)(unsafe.Add(a, uint32(JR)))
	cIE = *(*int32)(unsafe.Add(a, uint32(aCW)+164))
	bKd = e8 << 2
	cIF = *(*int32)(unsafe.Add(a, uint32(aCW+bKd)+32))
	cIG = *(*int32)(unsafe.Add(a, uint32(JR)+24))
	bKe = int32(*(*uint16)(unsafe.Add(a, uint32(cIG+X0<<1))))
	aCX = cIE + cIF + bKe*e8
	bKf = aCX + e8
	bKg = 0
	JU = bKg
	aCY = e8 * 6
	aCZ = -960
	aC0 = bKg - bKd
aaY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bKh = JU + aCX
	if uint32(bKf-4) < uint32(bKh) {
		goto kV
	}
	cIH = *(*int32)(unsafe.Add(a, uint32(bKh)))
	cII = *(*int32)(unsafe.Add(a, uint32(JU+e6)))
	if cIH != cII {
		goto kV
	}
	JU = JU + 4
	aCY = aCY - 24
	aCZ = aCZ - 540
	aC0 = aC0 + 16
	goto aaY
kP:
	goto aaU
aaZ:
	pp = JT
	aCS = aCR
aa0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ4 = pp + e6
	if uint32(aCD) <= uint32(bJ4) {
		goto kW
	}
	cIy = int32(*(*uint8)(unsafe.Add(a, uint32(pp+bJ2))))
	cIz = int32(*(*uint8)(unsafe.Add(a, uint32(bJ4))))
	if cIy != cIz {
		goto kW
	}
	pp = pp + 1
	aCS = aCS + 135
	goto aa0
kQ:
	goto aaZ
aa1:
	if uint32(pp) < 4 {
		zy = dr
		po = zB
		zz = zC
		zA = zD
		goto bm
	}
	bJ5 = (base.I32_clz(dr)^31)*-30 + aCS
	if uint32(bJ5) <= uint32(XY) {
		zy = dr
		po = zB
		zz = zC
		zA = zD
		goto bm
	}
	goto aaT
kW:
	goto aa1
aaV:
	bJ7 = aCT
	goto aaW
kU:
	bLS = 1
	aDK = zt + bLS
	J7 = T + bLS
	if uint32(J7) <= uint32(aCz) {
		T = J7
		zt = aDK
		goto cT
	}
	if uint32(aCz+XU<<2) < uint32(J7) {
		goto aa2
	}
	bL3 = T + 9
	if uint32(bL3) < uint32(aCv) {
		goto aa3
	}
	bL4 = aCv
aa4:
	i1 = J7
	aDQ = aDK
aa5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bL4) <= uint32(i1) {
		T = i1
		zt = aDQ
		goto cT
	}
	aDR = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aDS = 65535
	cJB = *(*int32)(unsafe.Add(a, uint32(d+i1&e)))
	aDT = int32(uint32(cJB*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aDR+i1&aDS)+uint32(_consts[7]))) = uint8(aDT)
	cJC = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aDU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bL5 = 2
	bL6 = cJC + aDU<<(uint(bL5)%32)
	bL7 = aDR + aDT<<(uint(bL5)%32)
	cJD = *(*int32)(unsafe.Add(a, uint32(bL7)))
	bL8 = i1 - cJD
	if uint32(aDS) <= uint32(bL8) {
		goto aa6
	}
	bL9 = bL8
aa7:
	*(*uint16)(unsafe.Add(a, uint32(bL6))) = uint16(bL9)
	bMa = 1
	bMb = aDR + aDT<<(uint(bMa)%32)
	cJE = int32(*(*uint16)(unsafe.Add(a, uint32(bMb)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bL6)+2)) = uint16(cJE)
	cJF = aDU + bMa
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cJF)
	*(*int32)(unsafe.Add(a, uint32(bL7))) = i1
	*(*uint16)(unsafe.Add(a, uint32(bMb)+uint32(_consts[8]))) = uint16(aDU)
	bMc = 2
	i1 = i1 + bMc
	aDQ = aDQ + bMc
	goto aa5
kT:
	if uint32(aC5) < 1061 {
		goto kU
	}
	cIN = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bKp = bKm
	aC6 = bKn
	zJ = T
	bKq = aC5
	bKr = bKo
	bKs = aCG
	aC7 = 0
	X1 = cIN
	aC8 = zt
	bKt = aCC
	aC9 = bJK
aa8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = zJ + 1
	bKu = bw + aCy
	if uint32(bKu) < uint32(dq) {
		goto aa9
	}
	X2 = dq
aba:
	bKv = 1
	bKw = aC6 - bKv
	JV = bKt - bKv
	if uint32(bKw) < uint32(JV) {
		goto abb
	}
	bKx = JV
abc:
	cIO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cIO < 5 {
		goto abd
	}
	bKy = 0
abe:
	aDa = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bKz = aDa + 196608
	bKA = bw & e
	e9 = d + bKA
	aDb = e9 + JV
	bKB = aDb - 4
	if uint32(bw) < uint32(dq) {
		goto abf
	}
	aDc = dq
abg:
	cIP = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cIP != 0 {
		goto abh
	}
	aDd = bKs
	bKD = aC9
abi:
	JW = *(*int32)(unsafe.Add(a, uint32(bJu+aDd<<2)))
	bKE = *(*int32)(unsafe.Add(a, uint32(f)+60))
	cIT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aDe = 0
	cIU = *(*int32)(unsafe.Add(a, uint32(e9)))
	X3 = int32(uint32(cIU*506832829) >> 17)
	pu = aDe
	pv = aDe
	pw = aDe
	fa = 1060
	iW = bKy
abj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pw != 10 {
		goto abk
	}
	bKK = 3
	if uint32(iW) <= uint32(bKK) {
		goto abl
	}
	bKL = iW
abm:
	aDj = aDa + X3<<1
	cI0 = int32(*(*uint16)(unsafe.Add(a, uint32(aDj)+uint32(_consts[8]))))
	cI1 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bKM = aDa + X3<<2
	cI2 = *(*int32)(unsafe.Add(a, uint32(bKM)))
	aDk = bw - cI2
	X5 = pu
	X6 = pv
	bKN = 0
	X7 = fa
	bKO = cI0
	bKP = aDk
	aDl = bKL
	bKQ = cI1
abn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bKR = aDl + bKA
	zO = bKN
	zP = bKO
	zQ = bKP
	py = bKQ
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if py == 0 {
		goto kX
	}
	ds = zO + zQ
	if uint32(aDc) < uint32(ds) {
		goto kX
	}
	zR = py - 1
	bKS = bKE + zP&65535<<2
	zS = int32(*(*uint16)(unsafe.Add(a, uint32(bKS))))
	zT = int32(*(*uint16)(unsafe.Add(a, uint32(bKS)+2)))
	if uint32(e) < uint32(bKR) {
		zO = ds
		zP = zT
		zQ = zS
		py = zR
		goto bn
	}
	bKT = (bw - ds) & e
	bKU = bKT + aDl
	if uint32(e) < uint32(bKU) {
		zO = ds
		zP = zT
		zQ = zS
		py = zR
		goto bn
	}
	cI3 = *(*int32)(unsafe.Add(a, uint32(d+bKR-3)))
	cI4 = *(*int32)(unsafe.Add(a, uint32(bKU+d-3)))
	if cI3 != cI4 {
		zO = ds
		zP = zT
		zQ = zS
		py = zR
		goto bn
	}
	bKV = bKT + d
	JY = 0
	aDm = 960
abo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bKW = JY + e9
	if uint32(bKB) < uint32(bKW) {
		goto kY
	}
	cI5 = *(*int32)(unsafe.Add(a, uint32(bKW)))
	cI6 = *(*int32)(unsafe.Add(a, uint32(JY+bKV)))
	if cI5 != cI6 {
		goto kY
	}
	JY = JY + 4
	aDm = aDm + 540
	goto abo
ad:
	bKl = 1
	pq = zE
	pr = zF
	iU = zG
	ps = zH
	bKb = bKc
	pt = zI
	aCV = aCV + bKl
	X0 = X0 + bKl
	goto aaX
abp:
	iV = JU
	aC1 = aCY
	aC2 = aCZ
	aC3 = aC0
abq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bKi = iV + aCX
	if uint32(bKf) <= uint32(bKi) {
		goto kZ
	}
	cIJ = int32(*(*uint8)(unsafe.Add(a, uint32(iV+e6))))
	cIK = int32(*(*uint8)(unsafe.Add(a, uint32(bKi))))
	if cIJ != cIK {
		goto kZ
	}
	iV = iV + 1
	aC1 = aC1 - 6
	aC2 = aC2 - 135
	aC3 = aC3 + 4
	goto abq
kV:
	goto abp
abr:
	if iV == 0 {
		zE = pq
		zF = pr
		zG = iU
		zH = ps
		zI = pt
		goto ad
	}
	cIL = *(*int32)(unsafe.Add(a, uint32(JR)+8))
	if uint32(cIL+iV) <= uint32(e8) {
		zE = pq
		zF = pr
		zG = iU
		zH = ps
		zI = pt
		goto ad
	}
	c8n = *(*int64)(unsafe.Add(a, uint32(JR)+16))
	cIM = int32(*(*uint8)(unsafe.Add(a, uint32(aCW+e8))))
	aC4 = int32(int64(bJD+bJz+bKe) + int64((base.I32_wrap_i64(int64(uint64(c8n)>>(uint(base.I64_extend_i32_u(aC1))%64)))&63-aC3)<<(uint(cIM)%32)))
	if uint32(cIl) < uint32(aC4) {
		zE = pq
		zF = pr
		zG = iU
		zH = ps
		zI = pt
		goto ad
	}
	bKj = (base.I32_clz(aC4)^31)*-30 - aC2
	if uint32(bKj) < uint32(iU) {
		zE = pq
		zF = pr
		zG = iU
		zH = ps
		zI = pt
		goto ad
	}
	bKk = pt + 1
	*(*int32)(unsafe.Add(a, uint32(XZ)+24)) = bKk
	zE = aC4
	zF = iV
	zG = bKj
	zH = e8 - iV
	zI = bKk
	goto ad
kZ:
	goto abr
aa9:
	X2 = bKu
	goto aba
abb:
	bKx = bKw
	goto abc
abd:
	bKy = bKx
	goto abe
abf:
	aDc = bw
	goto abg
abh:
	cIQ = int32(*(*uint8)(unsafe.Add(a, uint32(aC9+bJv))))
	bKC = int32(*(*uint8)(unsafe.Add(a, uint32(d+zJ&e))))
	cIR = int32(*(*uint8)(unsafe.Add(a, uint32(D+bKC))))
	cIS = int32(*(*uint8)(unsafe.Add(a, uint32(bJw+(cIQ|cIR)))))
	aDd = cIS
	bKD = bKC
	goto abi
abk:
	aDf = *(*int32)(unsafe.Add(a, uint32(c+pw<<2)))
	aDg = bw - aDf
	if pw != 0 {
		goto abs
	}
abt:
	if base.B2i32(uint32(aDc) < uint32(aDf))|base.B2i32(uint32(bw) <= uint32(aDg)) != 0 {
		zK = pu
		zL = pv
		zM = fa
		zN = iW
		goto ae
	}
	bKF = d + aDg&e
	JX = 0
	aDh = 936
abu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bKG = JX + e9
	if uint32(bKB) < uint32(bKG) {
		goto k0
	}
	cIW = *(*int32)(unsafe.Add(a, uint32(bKG)))
	cIX = *(*int32)(unsafe.Add(a, uint32(JX+bKF)))
	if cIW != cIX {
		goto k0
	}
	JX = JX + 4
	aDh = aDh + 540
	goto abu
ae:
	pu = zK
	pv = zL
	pw = pw + 1
	fa = zM
	iW = zN
	goto abj
abs:
	cIV = int32(*(*uint8)(unsafe.Add(a, uint32(bKz+aDg&65535))))
	if cIV != X3&255 {
		zK = pu
		zL = pv
		zM = fa
		zN = iW
		goto ae
	}
	goto abt
abv:
	px = JX
	X4 = aDh
abw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bKH = px + e9
	if uint32(aDb) <= uint32(bKH) {
		goto k1
	}
	cIY = int32(*(*uint8)(unsafe.Add(a, uint32(px+bKF))))
	cIZ = int32(*(*uint8)(unsafe.Add(a, uint32(bKH))))
	if cIY != cIZ {
		goto k1
	}
	px = px + 1
	X4 = X4 + 135
	goto abw
k0:
	goto abv
abx:
	if uint32(px) < 2 {
		zK = pu
		zL = pv
		zM = fa
		zN = iW
		goto ae
	}
	bKI = X4 + 39
	if uint32(bKI) <= uint32(fa) {
		zK = pu
		zL = pv
		zM = fa
		zN = iW
		goto ae
	}
	bKJ = 14
	if pw != 0 {
		goto aby
	}
	aDi = bKI
abz:
	if uint32(aDi) <= uint32(fa) {
		zK = pu
		zL = pv
		zM = fa
		zN = iW
		goto ae
	}
	zK = aDf
	zL = px
	zM = aDi
	zN = px
	goto ae
k1:
	goto abx
aby:
	aDi = X4 - int32(base.Ui32(int32(117264))>>(uint(pw&bKJ)%32))&bKJ
	goto abz
abl:
	bKL = bKK
	goto abm
abA:
	X5 = ds
	X6 = pz
	bKN = ds
	X7 = bKY
	bKO = zT
	bKP = zS
	aDl = pz
	bKQ = zR
	goto abn
abB:
	X8 = 65535
	*(*uint8)(unsafe.Add(a, uint32(bKz+bw&X8))) = uint8(X3)
	bKZ = bKE + X1&X8<<2
	if uint32(X8) <= uint32(aDk) {
		goto abC
	}
	bK0 = aDk
abD:
	*(*uint16)(unsafe.Add(a, uint32(bKZ))) = uint16(bK0)
	cI9 = int32(*(*uint16)(unsafe.Add(a, uint32(aDj)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bKZ)+2)) = uint16(cI9)
	*(*int32)(unsafe.Add(a, uint32(bKM))) = bw
	bK1 = X1 + 1
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(bK1)
	*(*uint16)(unsafe.Add(a, uint32(aDj)+uint32(_consts[8]))) = uint16(X1)
	aDo = 0
	if X7 != 1060 {
		J0 = X5
		J1 = X6
		J2 = aDo
		Yb = X7
		goto dB
	}
	bK2 = 1060
	X9 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bK3 = *(*int32)(unsafe.Add(a, uint32(X9)+24))
	bK4 = *(*int32)(unsafe.Add(a, uint32(X9)+20))
	if uint32(bK3) < uint32(int32(uint32(bK4)>>7)) {
		J0 = X5
		J1 = X6
		J2 = aDo
		Yb = bK2
		goto dB
	}
	cJa = *(*int32)(unsafe.Add(a, uint32(e9)))
	cJb = *(*int32)(unsafe.Add(a, uint32(JW)+28))
	pA = X5
	pB = X6
	pC = aDo
	iX = bK2
	pD = bK3
	aDp = 0
	Ya = int32(uint32(cJa*506832829)>>17) & 32766
	bK5 = bK4
abE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aDp == 2 {
		J0 = pA
		J1 = pB
		J2 = pC
		Yb = iX
		goto dB
	}
	bK6 = bK5 + 1
	*(*int32)(unsafe.Add(a, uint32(X9)+20)) = bK6
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(Ya+cJb))))
	if base.B2i32(fb == 0)|base.B2i32(uint32(JV) < uint32(fb)) != 0 {
		zU = pA
		zV = pB
		zW = pC
		zX = iX
		zY = pD
		goto af
	}
	aDq = *(*int32)(unsafe.Add(a, uint32(JW)))
	cJc = *(*int32)(unsafe.Add(a, uint32(aDq)+164))
	bK7 = fb << 2
	cJd = *(*int32)(unsafe.Add(a, uint32(aDq+bK7)+32))
	cJe = *(*int32)(unsafe.Add(a, uint32(JW)+24))
	bK8 = int32(*(*uint16)(unsafe.Add(a, uint32(cJe+Ya<<1))))
	aDr = cJc + cJd + bK8*fb
	bK9 = aDr + fb
	bLa = 0
	JZ = bLa
	aDs = fb * 6
	aDt = -960
	aDu = bLa - bK7
abF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bLb = JZ + aDr
	if uint32(bK9-4) < uint32(bLb) {
		goto k2
	}
	cJf = *(*int32)(unsafe.Add(a, uint32(bLb)))
	cJg = *(*int32)(unsafe.Add(a, uint32(JZ+e9)))
	if cJf != cJg {
		goto k2
	}
	JZ = JZ + 4
	aDs = aDs - 24
	aDt = aDt - 540
	aDu = aDu + 16
	goto abF
kX:
	goto abB
abG:
	pz = JY
	aDn = aDm
abH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bKX = pz + e9
	if uint32(aDb) <= uint32(bKX) {
		goto k3
	}
	cI7 = int32(*(*uint8)(unsafe.Add(a, uint32(pz+bKV))))
	cI8 = int32(*(*uint8)(unsafe.Add(a, uint32(bKX))))
	if cI7 != cI8 {
		goto k3
	}
	pz = pz + 1
	aDn = aDn + 135
	goto abH
kY:
	goto abG
abI:
	if uint32(pz) < 4 {
		zO = ds
		zP = zT
		zQ = zS
		py = zR
		goto bn
	}
	bKY = (base.I32_clz(ds)^31)*-30 + aDn
	if uint32(bKY) <= uint32(X7) {
		zO = ds
		zP = zT
		zQ = zS
		py = zR
		goto bn
	}
	goto abA
k3:
	goto abI
abC:
	bK0 = X8
	goto abD
dB:
	if uint32(Yb) < uint32(bKq+175) {
		goto abJ
	}
	aDz = aC8 + 1
	if 2 < uint32(aC7) {
		as = J0
		pE = J1
		Yc = J2
		J3 = bw
		ci = aDz
		Yd = X2
		goto k4
	}
	if uint32(zJ+5) < uint32(zs) {
		bKp = J0
		aC6 = J1
		zJ = bw
		bKq = Yb
		bKr = J2
		bKs = aDd
		aC7 = aC7 + 1
		X1 = bK1
		aC8 = aDz
		bKt = JV
		aC9 = bKD
		goto aa8
	}
	as = J0
	pE = J1
	Yc = J2
	J3 = bw
	ci = aDz
	Yd = X2
k4:
	cJl = base.B2i32(uint32(Yd+aCx) < uint32(as))
	if uint32(Yd+aCx) < uint32(as) {
		goto k5
	}
	bLi = *(*int32)(unsafe.Add(a, uint32(c)))
	if as == bLi {
		J4 = 0
		goto k6
	}
	bLj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bLj == as {
		iZ = 1
		goto bo
	}
	bLk = as + 3
	bLl = bLk - bLi
	if uint32(bLl) <= 6 {
		goto abK
	}
	bLm = bLk - bLj
	if uint32(bLm) <= 6 {
		goto abL
	}
	cJm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cJm == as {
		iZ = 2
		goto bo
	}
	cJn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as != cJn {
		goto k5
	}
	iZ = 3
bo:
	if base.B2i32(iZ == 0)|cJl != 0 {
		J4 = iZ
		goto k6
	}
	cJo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cJo
	c8p = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c8p
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	bLn = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = as + bLn
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = as - bLn
	bLo = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as + bLo
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as - bLo
	bLp = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = as + bLp
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as - bLp
	J4 = iZ
k6:
	*(*int32)(unsafe.Add(a, uint32(iS))) = ci
	*(*int32)(unsafe.Add(a, uint32(iS)+4)) = pE | Yc<<25
	bLq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bLr = bLq + 16
	if uint32(bLr) <= uint32(J4) {
		goto abM
	}
	aDB = J4
	bLw = 0
abN:
	*(*int32)(unsafe.Add(a, uint32(iS)+8)) = bLw
	*(*uint16)(unsafe.Add(a, uint32(iS)+14)) = uint16(aDB)
	zZ = pE + Yc
	cJp = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cJp + ci
	if uint32(ci) <= 5 {
		pF = ci
		goto cm
	}
	if uint32(ci) <= 129 {
		goto abO
	}
	if uint32(ci) <= 2113 {
		pF = base.I32_clz(ci-66) ^ 31 + 10
		goto cm
	}
	if uint32(ci) < 6210 {
		pF = 21
		goto cm
	}
	if uint32(ci) < 22594 {
		goto abP
	}
	bLB = 23
abQ:
	pF = bLB
cm:
	if uint32(zZ) <= 9 {
		pG = zZ - 2
		goto dC
	}
	if uint32(zZ) <= 133 {
		goto abR
	}
	if 2117 < uint32(zZ) {
		pG = 23
		goto dC
	}
	pG = base.I32_clz(zZ-70) ^ 31 + 12
dC:
	if aDB&1023|base.B2i32(7 < uint32(pF&65535))|base.B2i32(15 < uint32(pG&65535)) == 0 {
		goto abS
	}
	bLF = 65528
	aDC = 3
	bLG = int32(uint32(pF&bLF)>>(uint(aDC)%32))*aDC + int32(uint32(pG&bLF)>>(uint(aDC)%32))
	bLH = bLG<<6 + int32(base.Ui32(int32(5377344))>>(uint(bLG<<1)%32))&192 - -64
abT:
	cJq = bLH | (pG&7 | pF<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(iS)+12)) = uint16(cJq)
	Yg = pE + J3
	if uint32(Yg) < uint32(aCw) {
		goto abU
	}
	J6 = aCw
abV:
	bLI = 2
	aDD = J3 + bLI
	if uint32(as) < uint32(int32(uint32(pE)>>(uint(bLI)%32))) {
		goto abW
	}
	Yh = aDD
abX:
	if uint32(J6) < uint32(Yh) {
		goto abY
	}
	bLL = J6
abZ:
	pH = Yh
ab0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bLL == pH {
		goto ab1
	}
	aDF = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aDG = 65535
	cJr = *(*int32)(unsafe.Add(a, uint32(d+e&pH)))
	aDH = int32(uint32(cJr*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aDF+pH&aDG)+uint32(_consts[7]))) = uint8(aDH)
	cJs = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aDI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bLM = 2
	bLN = cJs + aDI<<(uint(bLM)%32)
	bLO = aDF + aDH<<(uint(bLM)%32)
	cJt = *(*int32)(unsafe.Add(a, uint32(bLO)))
	bLP = pH - cJt
	if uint32(aDG) <= uint32(bLP) {
		goto ab2
	}
	bLQ = bLP
ab3:
	*(*uint16)(unsafe.Add(a, uint32(bLN))) = uint16(bLQ)
	aDJ = 1
	bLR = aDF + aDH<<(uint(aDJ)%32)
	cJu = int32(*(*uint16)(unsafe.Add(a, uint32(bLR)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bLN)+2)) = uint16(cJu)
	cJv = aDI + aDJ
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cJv)
	*(*int32)(unsafe.Add(a, uint32(bLO))) = pH
	*(*uint16)(unsafe.Add(a, uint32(bLR)+uint32(_consts[8]))) = uint16(aDI)
	pH = pH + aDJ
	goto ab0
af:
	bLf = 1
	pA = zU
	pB = zV
	pC = zW
	iX = zX
	pD = zY
	aDp = aDp + bLf
	Ya = Ya + bLf
	bK5 = bK6
	goto abE
ab4:
	iY = JZ
	aDv = aDs
	aDw = aDt
	aDx = aDu
ab5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bLc = iY + aDr
	if uint32(bK9) <= uint32(bLc) {
		goto k7
	}
	cJh = int32(*(*uint8)(unsafe.Add(a, uint32(iY+e9))))
	cJi = int32(*(*uint8)(unsafe.Add(a, uint32(bLc))))
	if cJh != cJi {
		goto k7
	}
	iY = iY + 1
	aDv = aDv - 6
	aDw = aDw - 135
	aDx = aDx + 4
	goto ab5
k2:
	goto ab4
ab6:
	if iY == 0 {
		zU = pA
		zV = pB
		zW = pC
		zX = iX
		zY = pD
		goto af
	}
	cJj = *(*int32)(unsafe.Add(a, uint32(JW)+8))
	if uint32(cJj+iY) <= uint32(fb) {
		zU = pA
		zV = pB
		zW = pC
		zX = iX
		zY = pD
		goto af
	}
	c8o = *(*int64)(unsafe.Add(a, uint32(JW)+16))
	cJk = int32(*(*uint8)(unsafe.Add(a, uint32(aDq+fb))))
	aDy = int32(int64(X2+bJz+bK8) + int64((base.I32_wrap_i64(int64(uint64(c8o)>>(uint(base.I64_extend_i32_u(aDv))%64)))&63-aDx)<<(uint(cJk)%32)))
	if uint32(cIT) < uint32(aDy) {
		zU = pA
		zV = pB
		zW = pC
		zX = iX
		zY = pD
		goto af
	}
	bLd = (base.I32_clz(aDy)^31)*-30 - aDw
	if uint32(bLd) < uint32(iX) {
		zU = pA
		zV = pB
		zW = pC
		zX = iX
		zY = pD
		goto af
	}
	bLe = pD + 1
	*(*int32)(unsafe.Add(a, uint32(X9)+24)) = bLe
	zU = aDy
	zV = iY
	zW = fb - iY
	zX = bLd
	zY = bLe
	goto af
k7:
	goto ab6
abJ:
	bLg = zJ + aCy
	if uint32(bLg) < uint32(dq) {
		goto ab7
	}
	bLh = dq
ab8:
	as = bKp
	pE = aC6
	Yc = bKr
	J3 = zJ
	ci = aC8
	Yd = bLh
	goto k4
ab7:
	bLh = bLg
	goto ab8
k5:
	iZ = as + 15
	goto bo
abK:
	iZ = int32(base.Ui32(int32(158663784))>>(uint(bLl<<2)%32)) & 15
	goto bo
abL:
	iZ = int32(base.Ui32(int32(266017486))>>(uint(bLm<<2)%32)) & 15
	goto bo
abM:
	Ye = 1
	J5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bLs = 2
	Yf = int32(int64(J4-bLq)+int64(Ye<<(uint(J5+bLs)%32))) - 16
	aDA = base.I32_clz(Yf) ^ 31 - Ye
	bLt = int32(uint32(Yf)>>(uint(aDA)%32)) & Ye
	bLu = -1
	bLv = aDA - J5
	aDB = int32(int64(Yf&int32(int64(bLu<<(uint(J5)%32))^int64(bLu))+bLr)+int64((bLt|bLv<<(uint(Ye)%32)+65534)<<(uint(J5)%32))) | bLv<<10
	bLw = int32(uint32(Yf-(bLt|bLs)<<(uint(aDA)%32)) >> (uint(J5) % 32))
	goto abN
abO:
	bLx = 2
	bLy = ci - bLx
	bLz = 1
	bLA = base.I32_clz(bLy) ^ 31 - bLz
	pF = bLA<<(uint(bLz)%32) + int32(uint32(bLy)>>(uint(bLA)%32)) + bLx
	goto cm
abP:
	bLB = 22
	goto abQ
abR:
	bLC = zZ - 6
	bLD = 1
	bLE = base.I32_clz(bLC) ^ 31 - bLD
	pG = bLE<<(uint(bLD)%32) + int32(uint32(bLC)>>(uint(bLE)%32)) + 4
	goto dC
abS:
	bLH = pG << 3 & 64
	goto abT
abU:
	J6 = Yg
	goto abV
abW:
	bLJ = Yg - as<<2
	if uint32(bLJ) < uint32(aDD) {
		goto ab9
	}
	aDE = bLJ
aca:
	if uint32(J6) < uint32(aDE) {
		goto acb
	}
	bLK = aDE
acc:
	Yh = bLK
	goto abX
ab9:
	aDE = aDD
	goto aca
acb:
	bLK = J6
	goto acc
abY:
	bLL = Yh
	goto abZ
ab1:
	bJA = Yg
	aCz = pE<<1 + XU + J3
	bJB = 0
	iS = iS + 16
	goto y1
ab2:
	bLQ = aDG
	goto ab3
aa2:
	bLT = T + 17
	if uint32(bLT) < uint32(bJx) {
		goto acd
	}
	bLU = bJx
ace:
	i0 = J7
	aDL = aDK
acf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bLU) <= uint32(i0) {
		T = i0
		zt = aDL
		goto cT
	}
	aDM = *(*int32)(unsafe.Add(a, uint32(f)+56))
	aDN = 65535
	cJw = *(*int32)(unsafe.Add(a, uint32(d+i0&e)))
	aDO = int32(uint32(cJw*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aDM+i0&aDN)+uint32(_consts[7]))) = uint8(aDO)
	cJx = *(*int32)(unsafe.Add(a, uint32(f)+60))
	aDP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+48)))
	bLV = 2
	bLW = cJx + aDP<<(uint(bLV)%32)
	bLX = aDM + aDO<<(uint(bLV)%32)
	cJy = *(*int32)(unsafe.Add(a, uint32(bLX)))
	bLY = i0 - cJy
	if uint32(aDN) <= uint32(bLY) {
		goto acg
	}
	bLZ = bLY
ach:
	*(*uint16)(unsafe.Add(a, uint32(bLW))) = uint16(bLZ)
	bL0 = 1
	bL1 = aDM + aDO<<(uint(bL0)%32)
	cJz = int32(*(*uint16)(unsafe.Add(a, uint32(bL1)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bLW)+2)) = uint16(cJz)
	cJA = aDP + bL0
	*(*uint16)(unsafe.Add(a, uint32(f)+48)) = uint16(cJA)
	*(*int32)(unsafe.Add(a, uint32(bLX))) = i0
	*(*uint16)(unsafe.Add(a, uint32(bL1)+uint32(_consts[8]))) = uint16(aDP)
	bL2 = 4
	i0 = i0 + bL2
	aDL = aDL + bL2
	goto acf
acd:
	bLU = bLT
	goto ace
acg:
	bLZ = aDN
	goto ach
aa3:
	bL4 = bL3
	goto aa4
aa6:
	bL9 = aDS
	goto aa7
yR:
	aDW = aDV
	goto yS
yT:
	Yk = 64
	goto yU
yW:
	bMl = U + aDY
	if uint32(bMl) < uint32(dt) {
		goto aci
	}
	bMm = dt
acj:
	if uint32(U) < uint32(dt) {
		goto ack
	}
	aD0 = dt
acl:
	aD1 = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	bMn = aD1 + 196608
	bMo = U & e
	fc = d + bMo
	aD2 = z3 - U
	aD3 = fc + aD2
	bMp = aD3 - 4
	cJK = *(*int32)(unsafe.Add(a, uint32(fc)))
	J9 = int32(uint32(cJK*506832829) >> 17)
	cJL = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cJL == 0 {
		goto acm
	}
	aD4 = 0
	if U == aD4 {
		goto acn
	}
	bMr = 1
	bMs = int32(*(*uint8)(unsafe.Add(a, uint32(d+(U-bMr)&e))))
	if U == bMr {
		aD5 = aD4
		Yl = bMs
		goto k8
	}
	cJM = int32(*(*uint8)(unsafe.Add(a, uint32(d+(U-2)&e))))
	aD5 = cJM
	Yl = bMs
k8:
	cJN = int32(*(*uint8)(unsafe.Add(a, uint32(aD5+bMe))))
	cJO = int32(*(*uint8)(unsafe.Add(a, uint32(Yl+D))))
	cJP = int32(*(*uint8)(unsafe.Add(a, uint32(bMf+(cJN|cJO)))))
	bMt = Yl
	aD6 = cJP
aco:
	Ka = *(*int32)(unsafe.Add(a, uint32(bMd+aD6<<2)))
	cJQ = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	cJR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aD7 = 0
	pI = 0
	pJ = aD7
	pK = aD7
	fd = 1060
	i3 = aD7
acp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pK != 16 {
		goto acq
	}
	bMz = 3
	if uint32(i3) <= uint32(bMz) {
		goto acr
	}
	bMA = i3
acs:
	bMB = J9 & 511
	bMC = cJQ + bMB<<11
	aEc = aD1 + J9<<1
	cJX = int32(*(*uint16)(unsafe.Add(a, uint32(aEc)+uint32(_consts[8]))))
	cJY = *(*int32)(unsafe.Add(a, uint32(f)+1072))
	bMD = aD1 + J9<<2
	cJZ = *(*int32)(unsafe.Add(a, uint32(bMD)))
	aEd = U - cJZ
	aEe = pI
	aEf = pJ
	bME = 0
	aEg = bMA
	Yn = fd
	bMF = cJY
	bMG = aEd
	bMH = cJX
act:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bMI = aEg + bMo
	z9 = bME
	pM = bMF
	Aa = bMG
	Ab = bMH
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pM == 0 {
		goto k9
	}
	du = z9 + Aa
	if uint32(aD0) < uint32(du) {
		goto k9
	}
	Ac = pM - 1
	bMJ = bMC + Ab&65535<<2
	Ad = int32(*(*uint16)(unsafe.Add(a, uint32(bMJ))))
	Ae = int32(*(*uint16)(unsafe.Add(a, uint32(bMJ)+2)))
	if uint32(e) < uint32(bMI) {
		z9 = du
		pM = Ac
		Aa = Ad
		Ab = Ae
		goto bp
	}
	bMK = (U - du) & e
	bML = bMK + aEg
	if uint32(e) < uint32(bML) {
		z9 = du
		pM = Ac
		Aa = Ad
		Ab = Ae
		goto bp
	}
	cJ0 = *(*int32)(unsafe.Add(a, uint32(d+bMI-3)))
	cJ1 = *(*int32)(unsafe.Add(a, uint32(bML+d-3)))
	if cJ0 != cJ1 {
		z9 = du
		pM = Ac
		Aa = Ad
		Ab = Ae
		goto bp
	}
	bMM = bMK + d
	Kc = 0
	aEh = 960
acu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bMN = Kc + fc
	if uint32(bMp) < uint32(bMN) {
		goto la
	}
	cJ2 = *(*int32)(unsafe.Add(a, uint32(bMN)))
	cJ3 = *(*int32)(unsafe.Add(a, uint32(Kc+bMM)))
	if cJ2 != cJ3 {
		goto la
	}
	Kc = Kc + 4
	aEh = aEh + 540
	goto acu
aci:
	bMm = bMl
	goto acj
ack:
	aD0 = U
	goto acl
acm:
	bMq = 0
	bMt = bMq
	aD6 = bMq
	goto aco
acn:
	aD5 = aD4
	Yl = 0
	goto k8
acq:
	aD8 = *(*int32)(unsafe.Add(a, uint32(c+pK<<2)))
	aD9 = U - aD8
	if pK != 0 {
		goto acv
	}
acw:
	if base.B2i32(uint32(aD0) < uint32(aD8))|base.B2i32(uint32(U) <= uint32(aD9)) != 0 {
		z5 = pI
		z6 = pJ
		z7 = fd
		z8 = i3
		goto ag
	}
	bMu = d + aD9&e
	Kb = 0
	aEa = 936
acx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bMv = Kb + fc
	if uint32(bMp) < uint32(bMv) {
		goto lb
	}
	cJT = *(*int32)(unsafe.Add(a, uint32(bMv)))
	cJU = *(*int32)(unsafe.Add(a, uint32(Kb+bMu)))
	if cJT != cJU {
		goto lb
	}
	Kb = Kb + 4
	aEa = aEa + 540
	goto acx
ag:
	pI = z5
	pJ = z6
	pK = pK + 1
	fd = z7
	i3 = z8
	goto acp
acv:
	cJS = int32(*(*uint8)(unsafe.Add(a, uint32(bMn+aD9&65535))))
	if cJS != J9&255 {
		z5 = pI
		z6 = pJ
		z7 = fd
		z8 = i3
		goto ag
	}
	goto acw
acy:
	pL = Kb
	Ym = aEa
acz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bMw = pL + fc
	if uint32(aD3) <= uint32(bMw) {
		goto lc
	}
	cJV = int32(*(*uint8)(unsafe.Add(a, uint32(pL+bMu))))
	cJW = int32(*(*uint8)(unsafe.Add(a, uint32(bMw))))
	if cJV != cJW {
		goto lc
	}
	pL = pL + 1
	Ym = Ym + 135
	goto acz
lb:
	goto acy
acA:
	if uint32(pL) < 2 {
		z5 = pI
		z6 = pJ
		z7 = fd
		z8 = i3
		goto ag
	}
	bMx = Ym + 39
	if uint32(bMx) <= uint32(fd) {
		z5 = pI
		z6 = pJ
		z7 = fd
		z8 = i3
		goto ag
	}
	bMy = 14
	if pK != 0 {
		goto acB
	}
	aEb = bMx
acC:
	if uint32(aEb) <= uint32(fd) {
		z5 = pI
		z6 = pJ
		z7 = fd
		z8 = i3
		goto ag
	}
	z5 = aD8
	z6 = pL
	z7 = aEb
	z8 = pL
	goto ag
lc:
	goto acA
acB:
	aEb = Ym - int32(base.Ui32(int32(117264))>>(uint(pK&bMy)%32))&bMy
	goto acC
acr:
	bMA = bMz
	goto acs
acD:
	aEe = du
	aEf = pN
	bME = du
	aEg = pN
	Yn = bMP
	bMF = Ac
	bMG = Ad
	bMH = Ae
	goto act
acE:
	aEj = 65535
	*(*uint8)(unsafe.Add(a, uint32(bMn+U&aEj))) = uint8(J9)
	bMQ = J8 + bMB<<1
	bMR = int32(*(*uint16)(unsafe.Add(a, uint32(bMQ))))
	bMS = bMR & 511
	bMT = bMC + bMS<<2
	if uint32(aEj) <= uint32(aEd) {
		goto acF
	}
	bMU = aEd
acG:
	*(*uint16)(unsafe.Add(a, uint32(bMT))) = uint16(bMU)
	cJ6 = int32(*(*uint16)(unsafe.Add(a, uint32(aEc)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bMT)+2)) = uint16(cJ6)
	*(*int32)(unsafe.Add(a, uint32(bMD))) = U
	cJ7 = bMR + 1
	*(*uint16)(unsafe.Add(a, uint32(bMQ))) = uint16(cJ7)
	*(*uint16)(unsafe.Add(a, uint32(aEc)+uint32(_consts[8]))) = uint16(bMS)
	bMV = 0
	if Yn != 1060 {
		bM9 = aEe
		bNa = aEf
		aEu = Yn
		bNb = bMV
		goto ld
	}
	Yo = *(*int32)(unsafe.Add(a, uint32(f)+1084))
	bMW = *(*int32)(unsafe.Add(a, uint32(Yo)+24))
	bMX = *(*int32)(unsafe.Add(a, uint32(Yo)+20))
	if uint32(bMW) < uint32(int32(uint32(bMX)>>7)) {
		goto le
	}
	cJ8 = *(*int32)(unsafe.Add(a, uint32(fc)))
	cJ9 = *(*int32)(unsafe.Add(a, uint32(Ka)+28))
	pO = aEe
	pP = aEf
	i4 = 1060
	pQ = bMV
	bMY = bMX
	Yp = int32(uint32(cJ8*506832829)>>17) & 32766
	pR = bMW
	aEk = 0
acH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aEk == 2 {
		bM9 = pO
		bNa = pP
		aEu = i4
		bNb = pQ
		goto ld
	}
	bMZ = bMY + 1
	*(*int32)(unsafe.Add(a, uint32(Yo)+20)) = bMZ
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cJ9+Yp))))
	if base.B2i32(fe == 0)|base.B2i32(uint32(aD2) < uint32(fe)) != 0 {
		Af = pO
		Ag = pP
		Ah = i4
		Ai = pQ
		Aj = pR
		goto ah
	}
	aEl = *(*int32)(unsafe.Add(a, uint32(Ka)))
	cKa = *(*int32)(unsafe.Add(a, uint32(aEl)+164))
	bM0 = fe << 2
	cKb = *(*int32)(unsafe.Add(a, uint32(aEl+bM0)+32))
	cKc = *(*int32)(unsafe.Add(a, uint32(Ka)+24))
	bM1 = int32(*(*uint16)(unsafe.Add(a, uint32(cKc+Yp<<1))))
	aEm = cKa + cKb + bM1*fe
	bM2 = aEm + fe
	bM3 = 0
	Kd = bM3
	aEn = fe * 6
	aEo = bM3 - bM0
	aEp = -960
acI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM4 = Kd + aEm
	if uint32(bM2-4) < uint32(bM4) {
		goto lf
	}
	cKd = *(*int32)(unsafe.Add(a, uint32(bM4)))
	cKe = *(*int32)(unsafe.Add(a, uint32(Kd+fc)))
	if cKd != cKe {
		goto lf
	}
	Kd = Kd + 4
	aEn = aEn - 24
	aEo = aEo + 16
	aEp = aEp - 540
	goto acI
k9:
	goto acE
acJ:
	pN = Kc
	aEi = aEh
acK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bMO = pN + fc
	if uint32(aD3) <= uint32(bMO) {
		goto lg
	}
	cJ4 = int32(*(*uint8)(unsafe.Add(a, uint32(pN+bMM))))
	cJ5 = int32(*(*uint8)(unsafe.Add(a, uint32(bMO))))
	if cJ4 != cJ5 {
		goto lg
	}
	pN = pN + 1
	aEi = aEi + 135
	goto acK
la:
	goto acJ
acL:
	if uint32(pN) < 4 {
		z9 = du
		pM = Ac
		Aa = Ad
		Ab = Ae
		goto bp
	}
	bMP = (base.I32_clz(du)^31)*-30 + aEi
	if uint32(bMP) <= uint32(Yn) {
		z9 = du
		pM = Ac
		Aa = Ad
		Ab = Ae
		goto bp
	}
	goto acD
lg:
	goto acL
acF:
	bMU = aEj
	goto acG
le:
	bOK = 1
	aE8 = z4 + bOK
	Kr = U + bOK
	if uint32(Kr) <= uint32(aDZ) {
		U = Kr
		z4 = aE8
		goto cS
	}
	if uint32(aDZ+Yk<<2) < uint32(Kr) {
		goto acM
	}
	bO0 = U + 9
	if uint32(bO0) < uint32(aDV) {
		goto acN
	}
	bO1 = aDV
acO:
	jb = Kr
	aFc = aE8
acP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bO1) <= uint32(jb) {
		U = jb
		z4 = aFc
		goto cS
	}
	aFd = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	aFe = 65535
	cK7 = *(*int32)(unsafe.Add(a, uint32(d+jb&e)))
	YJ = int32(uint32(cK7*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aFd+jb&aFe)+uint32(_consts[7]))) = uint8(YJ)
	cK8 = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	bO2 = 511
	bO3 = YJ & bO2
	bO4 = J8 + bO3<<1
	bO5 = int32(*(*uint16)(unsafe.Add(a, uint32(bO4))))
	bO6 = bO5 & bO2
	bO7 = 2
	bO8 = cK8 + bO3<<11 + bO6<<(uint(bO7)%32)
	bO9 = aFd + YJ<<(uint(bO7)%32)
	cK9 = *(*int32)(unsafe.Add(a, uint32(bO9)))
	bPa = jb - cK9
	if uint32(aFe) <= uint32(bPa) {
		goto acQ
	}
	bPb = bPa
acR:
	*(*uint16)(unsafe.Add(a, uint32(bO8))) = uint16(bPb)
	bPc = 1
	bPd = aFd + YJ<<(uint(bPc)%32)
	cLa = int32(*(*uint16)(unsafe.Add(a, uint32(bPd)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bO8)+2)) = uint16(cLa)
	*(*int32)(unsafe.Add(a, uint32(bO9))) = jb
	cLb = bO5 + bPc
	*(*uint16)(unsafe.Add(a, uint32(bO4))) = uint16(cLb)
	*(*uint16)(unsafe.Add(a, uint32(bPd)+uint32(_consts[8]))) = uint16(bO6)
	bPe = 2
	jb = jb + bPe
	aFc = aFc + bPe
	goto acP
ld:
	if uint32(aEu) < 1061 {
		goto le
	}
	bNc = bM9
	aEv = bNa
	Ak = U
	bNd = aEu
	bNe = bNb
	bNf = aD6
	aEw = z4
	aEx = bMt
	bNg = aD2
	aEy = 0
acS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = Ak + 1
	bNh = bx + aDY
	if uint32(bNh) < uint32(dt) {
		goto acT
	}
	Yq = dt
acU:
	bNi = 1
	bNj = aEv - bNi
	Ke = bNg - bNi
	if uint32(bNj) < uint32(Ke) {
		goto acV
	}
	bNk = Ke
acW:
	cKj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cKj < 5 {
		goto acX
	}
	bNl = 0
acY:
	aEz = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	bNm = aEz + 196608
	bNn = bx & e
	ff = d + bNn
	aEA = ff + Ke
	bNo = aEA - 4
	if uint32(bx) < uint32(dt) {
		goto acZ
	}
	aEB = dt
ac0:
	cKk = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cKk != 0 {
		goto ac1
	}
	aEC = bNf
	bNq = aEx
ac2:
	Kf = *(*int32)(unsafe.Add(a, uint32(bMd+aEC<<2)))
	cKo = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	cKp = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aED = 0
	cKq = *(*int32)(unsafe.Add(a, uint32(ff)))
	Kg = int32(uint32(cKq*506832829) >> 17)
	pS = aED
	pT = aED
	pU = aED
	fg = 1060
	i6 = bNl
ac3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pU != 16 {
		goto ac4
	}
	bNw = 3
	if uint32(i6) <= uint32(bNw) {
		goto ac5
	}
	bNx = i6
ac6:
	bNy = Kg & 511
	bNz = cKo + bNy<<11
	aEI = aEz + Kg<<1
	cKw = int32(*(*uint16)(unsafe.Add(a, uint32(aEI)+uint32(_consts[8]))))
	cKx = *(*int32)(unsafe.Add(a, uint32(f)+1072))
	bNA = aEz + Kg<<2
	cKy = *(*int32)(unsafe.Add(a, uint32(bNA)))
	aEJ = bx - cKy
	Ys = pS
	Yt = pT
	bNB = 0
	Yu = fg
	aEK = bNx
	bNC = cKw
	bND = cKx
	bNE = aEJ
ac7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bNF = aEK + bNn
	Ap = bNB
	Aq = bNC
	pW = bND
	Ar = bNE
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if pW == 0 {
		goto lh
	}
	dv = Ap + Ar
	if uint32(aEB) < uint32(dv) {
		goto lh
	}
	As = pW - 1
	bNG = bNz + Aq&65535<<2
	At = int32(*(*uint16)(unsafe.Add(a, uint32(bNG))))
	Au = int32(*(*uint16)(unsafe.Add(a, uint32(bNG)+2)))
	if uint32(e) < uint32(bNF) {
		Ap = dv
		Aq = Au
		pW = As
		Ar = At
		goto bq
	}
	bNH = (bx - dv) & e
	bNI = bNH + aEK
	if uint32(e) < uint32(bNI) {
		Ap = dv
		Aq = Au
		pW = As
		Ar = At
		goto bq
	}
	cKz = *(*int32)(unsafe.Add(a, uint32(d+bNF-3)))
	cKA = *(*int32)(unsafe.Add(a, uint32(bNI+d-3)))
	if cKz != cKA {
		Ap = dv
		Aq = Au
		pW = As
		Ar = At
		goto bq
	}
	bNJ = bNH + d
	Ki = 0
	aEL = 960
ac8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bNK = Ki + ff
	if uint32(bNo) < uint32(bNK) {
		goto li
	}
	cKB = *(*int32)(unsafe.Add(a, uint32(bNK)))
	cKC = *(*int32)(unsafe.Add(a, uint32(Ki+bNJ)))
	if cKB != cKC {
		goto li
	}
	Ki = Ki + 4
	aEL = aEL + 540
	goto ac8
ah:
	bM8 = 1
	pO = Af
	pP = Ag
	i4 = Ah
	pQ = Ai
	bMY = bMZ
	Yp = Yp + bM8
	pR = Aj
	aEk = aEk + bM8
	goto acH
ac9:
	i5 = Kd
	aEq = aEn
	aEr = aEo
	aEs = aEp
ada:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM5 = i5 + aEm
	if uint32(bM2) <= uint32(bM5) {
		goto lj
	}
	cKf = int32(*(*uint8)(unsafe.Add(a, uint32(i5+fc))))
	cKg = int32(*(*uint8)(unsafe.Add(a, uint32(bM5))))
	if cKf != cKg {
		goto lj
	}
	i5 = i5 + 1
	aEq = aEq - 6
	aEr = aEr + 4
	aEs = aEs - 135
	goto ada
lf:
	goto ac9
adb:
	if i5 == 0 {
		Af = pO
		Ag = pP
		Ah = i4
		Ai = pQ
		Aj = pR
		goto ah
	}
	cKh = *(*int32)(unsafe.Add(a, uint32(Ka)+8))
	if uint32(cKh+i5) <= uint32(fe) {
		Af = pO
		Ag = pP
		Ah = i4
		Ai = pQ
		Aj = pR
		goto ah
	}
	c8q = *(*int64)(unsafe.Add(a, uint32(Ka)+16))
	cKi = int32(*(*uint8)(unsafe.Add(a, uint32(aEl+fe))))
	aEt = int32(int64(bMm+bMi+bM1) + int64((base.I32_wrap_i64(int64(uint64(c8q)>>(uint(base.I64_extend_i32_u(aEq))%64)))&63-aEr)<<(uint(cKi)%32)))
	if uint32(cJR) < uint32(aEt) {
		Af = pO
		Ag = pP
		Ah = i4
		Ai = pQ
		Aj = pR
		goto ah
	}
	bM6 = (base.I32_clz(aEt)^31)*-30 - aEs
	if uint32(bM6) < uint32(i4) {
		Af = pO
		Ag = pP
		Ah = i4
		Ai = pQ
		Aj = pR
		goto ah
	}
	bM7 = pR + 1
	*(*int32)(unsafe.Add(a, uint32(Yo)+24)) = bM7
	Af = aEt
	Ag = i5
	Ah = bM6
	Ai = fe - i5
	Aj = bM7
	goto ah
lj:
	goto adb
acT:
	Yq = bNh
	goto acU
acV:
	bNk = bNj
	goto acW
acX:
	bNl = bNk
	goto acY
acZ:
	aEB = bx
	goto ac0
ac1:
	cKl = int32(*(*uint8)(unsafe.Add(a, uint32(aEx+bMe))))
	bNp = int32(*(*uint8)(unsafe.Add(a, uint32(d+Ak&e))))
	cKm = int32(*(*uint8)(unsafe.Add(a, uint32(D+bNp))))
	cKn = int32(*(*uint8)(unsafe.Add(a, uint32(bMf+(cKl|cKm)))))
	aEC = cKn
	bNq = bNp
	goto ac2
ac4:
	aEE = *(*int32)(unsafe.Add(a, uint32(c+pU<<2)))
	aEF = bx - aEE
	if pU != 0 {
		goto adc
	}
add:
	if base.B2i32(uint32(aEB) < uint32(aEE))|base.B2i32(uint32(bx) <= uint32(aEF)) != 0 {
		Al = pS
		Am = pT
		An = fg
		Ao = i6
		goto ai
	}
	bNr = d + aEF&e
	Kh = 0
	aEG = 936
ade:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bNs = Kh + ff
	if uint32(bNo) < uint32(bNs) {
		goto lk
	}
	cKs = *(*int32)(unsafe.Add(a, uint32(bNs)))
	cKt = *(*int32)(unsafe.Add(a, uint32(Kh+bNr)))
	if cKs != cKt {
		goto lk
	}
	Kh = Kh + 4
	aEG = aEG + 540
	goto ade
ai:
	pS = Al
	pT = Am
	pU = pU + 1
	fg = An
	i6 = Ao
	goto ac3
adc:
	cKr = int32(*(*uint8)(unsafe.Add(a, uint32(bNm+aEF&65535))))
	if cKr != Kg&255 {
		Al = pS
		Am = pT
		An = fg
		Ao = i6
		goto ai
	}
	goto add
adf:
	pV = Kh
	Yr = aEG
adg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bNt = pV + ff
	if uint32(aEA) <= uint32(bNt) {
		goto ll
	}
	cKu = int32(*(*uint8)(unsafe.Add(a, uint32(pV+bNr))))
	cKv = int32(*(*uint8)(unsafe.Add(a, uint32(bNt))))
	if cKu != cKv {
		goto ll
	}
	pV = pV + 1
	Yr = Yr + 135
	goto adg
lk:
	goto adf
adh:
	if uint32(pV) < 2 {
		Al = pS
		Am = pT
		An = fg
		Ao = i6
		goto ai
	}
	bNu = Yr + 39
	if uint32(bNu) <= uint32(fg) {
		Al = pS
		Am = pT
		An = fg
		Ao = i6
		goto ai
	}
	bNv = 14
	if pU != 0 {
		goto adi
	}
	aEH = bNu
adj:
	if uint32(aEH) <= uint32(fg) {
		Al = pS
		Am = pT
		An = fg
		Ao = i6
		goto ai
	}
	Al = aEE
	Am = pV
	An = aEH
	Ao = pV
	goto ai
ll:
	goto adh
adi:
	aEH = Yr - int32(base.Ui32(int32(117264))>>(uint(pU&bNv)%32))&bNv
	goto adj
ac5:
	bNx = bNw
	goto ac6
adk:
	Ys = dv
	Yt = pX
	bNB = dv
	Yu = bNM
	aEK = pX
	bNC = Au
	bND = As
	bNE = At
	goto ac7
adl:
	aEN = 65535
	*(*uint8)(unsafe.Add(a, uint32(bNm+bx&aEN))) = uint8(Kg)
	bNN = J8 + bNy<<1
	bNO = int32(*(*uint16)(unsafe.Add(a, uint32(bNN))))
	bNP = bNO & 511
	bNQ = bNz + bNP<<2
	if uint32(aEN) <= uint32(aEJ) {
		goto adm
	}
	bNR = aEJ
adn:
	*(*uint16)(unsafe.Add(a, uint32(bNQ))) = uint16(bNR)
	cKF = int32(*(*uint16)(unsafe.Add(a, uint32(aEI)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bNQ)+2)) = uint16(cKF)
	*(*int32)(unsafe.Add(a, uint32(bNA))) = bx
	cKG = bNO + 1
	*(*uint16)(unsafe.Add(a, uint32(bNN))) = uint16(cKG)
	*(*uint16)(unsafe.Add(a, uint32(aEI)+uint32(_consts[8]))) = uint16(bNP)
	aEO = 0
	if Yu != 1060 {
		Kk = Ys
		Kl = Yt
		Km = aEO
		Yx = Yu
		goto dD
	}
	bNS = 1060
	Yv = *(*int32)(unsafe.Add(a, uint32(f)+1084))
	bNT = *(*int32)(unsafe.Add(a, uint32(Yv)+24))
	bNU = *(*int32)(unsafe.Add(a, uint32(Yv)+20))
	if uint32(bNT) < uint32(int32(uint32(bNU)>>7)) {
		Kk = Ys
		Kl = Yt
		Km = aEO
		Yx = bNS
		goto dD
	}
	cKH = *(*int32)(unsafe.Add(a, uint32(ff)))
	cKI = *(*int32)(unsafe.Add(a, uint32(Kf)+28))
	pY = Ys
	pZ = Yt
	p0 = aEO
	i7 = bNS
	aEP = 0
	Yw = int32(uint32(cKH*506832829)>>17) & 32766
	p1 = bNT
	bNV = bNU
ado:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aEP == 2 {
		Kk = pY
		Kl = pZ
		Km = p0
		Yx = i7
		goto dD
	}
	bNW = bNV + 1
	*(*int32)(unsafe.Add(a, uint32(Yv)+20)) = bNW
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(Yw+cKI))))
	if base.B2i32(fh == 0)|base.B2i32(uint32(Ke) < uint32(fh)) != 0 {
		Av = pY
		Aw = pZ
		Ax = p0
		Ay = i7
		Az = p1
		goto aj
	}
	aEQ = *(*int32)(unsafe.Add(a, uint32(Kf)))
	cKJ = *(*int32)(unsafe.Add(a, uint32(aEQ)+164))
	bNX = fh << 2
	cKK = *(*int32)(unsafe.Add(a, uint32(aEQ+bNX)+32))
	cKL = *(*int32)(unsafe.Add(a, uint32(Kf)+24))
	bNY = int32(*(*uint16)(unsafe.Add(a, uint32(cKL+Yw<<1))))
	aER = cKJ + cKK + bNY*fh
	bNZ = aER + fh
	bN0 = 0
	Kj = bN0
	aES = fh * 6
	aET = bN0 - bNX
	aEU = -960
adp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN1 = Kj + aER
	if uint32(bNZ-4) < uint32(bN1) {
		goto lm
	}
	cKM = *(*int32)(unsafe.Add(a, uint32(bN1)))
	cKN = *(*int32)(unsafe.Add(a, uint32(Kj+ff)))
	if cKM != cKN {
		goto lm
	}
	Kj = Kj + 4
	aES = aES - 24
	aET = aET + 16
	aEU = aEU - 540
	goto adp
lh:
	goto adl
adq:
	pX = Ki
	aEM = aEL
adr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bNL = pX + ff
	if uint32(aEA) <= uint32(bNL) {
		goto ln
	}
	cKD = int32(*(*uint8)(unsafe.Add(a, uint32(pX+bNJ))))
	cKE = int32(*(*uint8)(unsafe.Add(a, uint32(bNL))))
	if cKD != cKE {
		goto ln
	}
	pX = pX + 1
	aEM = aEM + 135
	goto adr
li:
	goto adq
ads:
	if uint32(pX) < 4 {
		Ap = dv
		Aq = Au
		pW = As
		Ar = At
		goto bq
	}
	bNM = (base.I32_clz(dv)^31)*-30 + aEM
	if uint32(bNM) <= uint32(Yu) {
		Ap = dv
		Aq = Au
		pW = As
		Ar = At
		goto bq
	}
	goto adk
ln:
	goto ads
adm:
	bNR = aEN
	goto adn
dD:
	if uint32(Yx) < uint32(bNd+175) {
		goto adt
	}
	aEZ = aEw + 1
	if 2 < uint32(aEy) {
		at = Kk
		p2 = Kl
		Yy = Km
		Kn = bx
		Yz = Yq
		cj = aEZ
		goto lo
	}
	if uint32(Ak+5) < uint32(z3) {
		bNc = Kk
		aEv = Kl
		Ak = bx
		bNd = Yx
		bNe = Km
		bNf = aEC
		aEw = aEZ
		aEx = bNq
		bNg = Ke
		aEy = aEy + 1
		goto acS
	}
	at = Kk
	p2 = Kl
	Yy = Km
	Kn = bx
	Yz = Yq
	cj = aEZ
lo:
	cKS = base.B2i32(uint32(Yz+aDX) < uint32(at))
	if uint32(Yz+aDX) < uint32(at) {
		goto lp
	}
	bN8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == bN8 {
		Ko = 0
		goto lq
	}
	bN9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bN9 == at {
		i9 = 1
		goto br
	}
	bOa = at + 3
	bOb = bOa - bN8
	if uint32(bOb) <= 6 {
		goto adu
	}
	bOc = bOa - bN9
	if uint32(bOc) <= 6 {
		goto adv
	}
	cKT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cKT == at {
		i9 = 2
		goto br
	}
	cKU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if at != cKU {
		goto lp
	}
	i9 = 3
br:
	if base.B2i32(i9 == 0)|cKS != 0 {
		Ko = i9
		goto lq
	}
	c8s = *(*int64)(unsafe.Add(a, uint32(c)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p3
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c8s
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	YA = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at + YA
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at - YA
	YB = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at + YB
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at - YB
	YC = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = at + YC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at - YC
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p3 + YA
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p3 - YA
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p3 + YB
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p3 - YB
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p3 + YC
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p3 - YC
	Ko = i9
lq:
	*(*int32)(unsafe.Add(a, uint32(i2))) = cj
	*(*int32)(unsafe.Add(a, uint32(i2)+4)) = p2 | Yy<<25
	bOd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bOe = bOd + 16
	if uint32(bOe) <= uint32(Ko) {
		goto adw
	}
	aE1 = Ko
	bOj = 0
adx:
	*(*int32)(unsafe.Add(a, uint32(i2)+8)) = bOj
	*(*uint16)(unsafe.Add(a, uint32(i2)+14)) = uint16(aE1)
	AA = p2 + Yy
	cKV = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cKV + cj
	if uint32(cj) <= 5 {
		p4 = cj
		goto cn
	}
	if uint32(cj) <= 129 {
		goto ady
	}
	if uint32(cj) <= 2113 {
		p4 = base.I32_clz(cj-66) ^ 31 + 10
		goto cn
	}
	if uint32(cj) < 6210 {
		p4 = 21
		goto cn
	}
	if uint32(cj) < 22594 {
		goto adz
	}
	bOo = 23
adA:
	p4 = bOo
cn:
	if uint32(AA) <= 9 {
		p5 = AA - 2
		goto dE
	}
	if uint32(AA) <= 133 {
		goto adB
	}
	if 2117 < uint32(AA) {
		p5 = 23
		goto dE
	}
	p5 = base.I32_clz(AA-70) ^ 31 + 12
dE:
	if aE1&1023|base.B2i32(7 < uint32(p4&65535))|base.B2i32(15 < uint32(p5&65535)) == 0 {
		goto adC
	}
	bOs = 65528
	aE2 = 3
	bOt = int32(uint32(p4&bOs)>>(uint(aE2)%32))*aE2 + int32(uint32(p5&bOs)>>(uint(aE2)%32))
	bOu = bOt<<6 + int32(base.Ui32(int32(5377344))>>(uint(bOt<<1)%32))&192 - -64
adD:
	cKW = bOu | (p5&7 | p4<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(i2)+12)) = uint16(cKW)
	YF = p2 + Kn
	if uint32(YF) < uint32(aDW) {
		goto adE
	}
	Kq = aDW
adF:
	bOv = 2
	aE3 = Kn + bOv
	if uint32(at) < uint32(int32(uint32(p2)>>(uint(bOv)%32))) {
		goto adG
	}
	YG = aE3
adH:
	if uint32(Kq) < uint32(YG) {
		goto adI
	}
	bOy = Kq
adJ:
	p6 = YG
adK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bOy == p6 {
		goto adL
	}
	aE5 = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	aE6 = 65535
	cKX = *(*int32)(unsafe.Add(a, uint32(d+p6&e)))
	YH = int32(uint32(cKX*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aE5+p6&aE6)+uint32(_consts[7]))) = uint8(YH)
	cKY = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	bOz = 511
	bOA = YH & bOz
	bOB = J8 + bOA<<1
	bOC = int32(*(*uint16)(unsafe.Add(a, uint32(bOB))))
	bOD = bOC & bOz
	bOE = 2
	bOF = cKY + bOA<<11 + bOD<<(uint(bOE)%32)
	bOG = aE5 + YH<<(uint(bOE)%32)
	cKZ = *(*int32)(unsafe.Add(a, uint32(bOG)))
	bOH = p6 - cKZ
	if uint32(aE6) <= uint32(bOH) {
		goto adM
	}
	bOI = bOH
adN:
	*(*uint16)(unsafe.Add(a, uint32(bOF))) = uint16(bOI)
	aE7 = 1
	bOJ = aE5 + YH<<(uint(aE7)%32)
	cK0 = int32(*(*uint16)(unsafe.Add(a, uint32(bOJ)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bOF)+2)) = uint16(cK0)
	*(*int32)(unsafe.Add(a, uint32(bOG))) = p6
	cK1 = bOC + aE7
	*(*uint16)(unsafe.Add(a, uint32(bOB))) = uint16(cK1)
	*(*uint16)(unsafe.Add(a, uint32(bOJ)+uint32(_consts[8]))) = uint16(bOD)
	p6 = p6 + aE7
	goto adK
aj:
	bN5 = 1
	pY = Av
	pZ = Aw
	p0 = Ax
	i7 = Ay
	aEP = aEP + bN5
	Yw = Yw + bN5
	p1 = Az
	bNV = bNW
	goto ado
adO:
	i8 = Kj
	aEV = aES
	aEW = aET
	aEX = aEU
adP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN2 = i8 + aER
	if uint32(bNZ) <= uint32(bN2) {
		goto lr
	}
	cKO = int32(*(*uint8)(unsafe.Add(a, uint32(i8+ff))))
	cKP = int32(*(*uint8)(unsafe.Add(a, uint32(bN2))))
	if cKO != cKP {
		goto lr
	}
	i8 = i8 + 1
	aEV = aEV - 6
	aEW = aEW + 4
	aEX = aEX - 135
	goto adP
lm:
	goto adO
adQ:
	if i8 == 0 {
		Av = pY
		Aw = pZ
		Ax = p0
		Ay = i7
		Az = p1
		goto aj
	}
	cKQ = *(*int32)(unsafe.Add(a, uint32(Kf)+8))
	if uint32(cKQ+i8) <= uint32(fh) {
		Av = pY
		Aw = pZ
		Ax = p0
		Ay = i7
		Az = p1
		goto aj
	}
	c8r = *(*int64)(unsafe.Add(a, uint32(Kf)+16))
	cKR = int32(*(*uint8)(unsafe.Add(a, uint32(aEQ+fh))))
	aEY = int32(int64(Yq+bMi+bNY) + int64((base.I32_wrap_i64(int64(uint64(c8r)>>(uint(base.I64_extend_i32_u(aEV))%64)))&63-aEW)<<(uint(cKR)%32)))
	if uint32(cKp) < uint32(aEY) {
		Av = pY
		Aw = pZ
		Ax = p0
		Ay = i7
		Az = p1
		goto aj
	}
	bN3 = (base.I32_clz(aEY)^31)*-30 - aEX
	if uint32(bN3) < uint32(i7) {
		Av = pY
		Aw = pZ
		Ax = p0
		Ay = i7
		Az = p1
		goto aj
	}
	bN4 = p1 + 1
	*(*int32)(unsafe.Add(a, uint32(Yv)+24)) = bN4
	Av = aEY
	Aw = i8
	Ax = fh - i8
	Ay = bN3
	Az = bN4
	goto aj
lr:
	goto adQ
adt:
	bN6 = Ak + aDY
	if uint32(bN6) < uint32(dt) {
		goto adR
	}
	bN7 = dt
adS:
	at = bNc
	p2 = aEv
	Yy = bNe
	Kn = Ak
	Yz = bN7
	cj = aEw
	goto lo
adR:
	bN7 = bN6
	goto adS
lp:
	i9 = at + 15
	goto br
adu:
	i9 = int32(base.Ui32(int32(158663784))>>(uint(bOb<<2)%32)) & 15
	goto br
adv:
	i9 = int32(base.Ui32(int32(266017486))>>(uint(bOc<<2)%32)) & 15
	goto br
adw:
	YD = 1
	Kp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bOf = 2
	YE = int32(int64(Ko-bOd)+int64(YD<<(uint(Kp+bOf)%32))) - 16
	aE0 = base.I32_clz(YE) ^ 31 - YD
	bOg = int32(uint32(YE)>>(uint(aE0)%32)) & YD
	bOh = -1
	bOi = aE0 - Kp
	aE1 = int32(int64(YE&int32(int64(bOh<<(uint(Kp)%32))^int64(bOh))+bOe)+int64((bOg|bOi<<(uint(YD)%32)+65534)<<(uint(Kp)%32))) | bOi<<10
	bOj = int32(uint32(YE-(bOg|bOf)<<(uint(aE0)%32)) >> (uint(Kp) % 32))
	goto adx
ady:
	bOk = 2
	bOl = cj - bOk
	bOm = 1
	bOn = base.I32_clz(bOl) ^ 31 - bOm
	p4 = bOn<<(uint(bOm)%32) + int32(uint32(bOl)>>(uint(bOn)%32)) + bOk
	goto cn
adz:
	bOo = 22
	goto adA
adB:
	bOp = AA - 6
	bOq = 1
	bOr = base.I32_clz(bOp) ^ 31 - bOq
	p5 = bOr<<(uint(bOq)%32) + int32(uint32(bOp)>>(uint(bOr)%32)) + 4
	goto dE
adC:
	bOu = p5 << 3 & 64
	goto adD
adE:
	Kq = YF
	goto adF
adG:
	bOw = YF - at<<2
	if uint32(bOw) < uint32(aE3) {
		goto adT
	}
	aE4 = bOw
adU:
	if uint32(Kq) < uint32(aE4) {
		goto adV
	}
	bOx = aE4
adW:
	YG = bOx
	goto adH
adT:
	aE4 = aE3
	goto adU
adV:
	bOx = Kq
	goto adW
adI:
	bOy = YG
	goto adJ
adL:
	bMj = YF
	bMk = 0
	i2 = i2 + 16
	aDZ = p2<<1 + Yk + Kn
	goto yV
adM:
	bOI = aE6
	goto adN
acM:
	bOL = U + 17
	if uint32(bOL) < uint32(bMg) {
		goto adX
	}
	bOM = bMg
adY:
	ja = Kr
	aE9 = aE8
adZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bOM) <= uint32(ja) {
		U = ja
		z4 = aE9
		goto cS
	}
	aFa = *(*int32)(unsafe.Add(a, uint32(f)+1076))
	aFb = 65535
	cK2 = *(*int32)(unsafe.Add(a, uint32(d+ja&e)))
	YI = int32(uint32(cK2*506832829) >> 17)
	*(*uint8)(unsafe.Add(a, uint32(aFa+ja&aFb)+uint32(_consts[7]))) = uint8(YI)
	cK3 = *(*int32)(unsafe.Add(a, uint32(f)+1080))
	bON = 511
	bOO = YI & bON
	bOP = J8 + bOO<<1
	bOQ = int32(*(*uint16)(unsafe.Add(a, uint32(bOP))))
	bOR = bOQ & bON
	bOS = 2
	bOT = cK3 + bOO<<11 + bOR<<(uint(bOS)%32)
	bOU = aFa + YI<<(uint(bOS)%32)
	cK4 = *(*int32)(unsafe.Add(a, uint32(bOU)))
	bOV = ja - cK4
	if uint32(aFb) <= uint32(bOV) {
		goto ad0
	}
	bOW = bOV
ad1:
	*(*uint16)(unsafe.Add(a, uint32(bOT))) = uint16(bOW)
	bOX = 1
	bOY = aFa + YI<<(uint(bOX)%32)
	cK5 = int32(*(*uint16)(unsafe.Add(a, uint32(bOY)+uint32(_consts[8]))))
	*(*uint16)(unsafe.Add(a, uint32(bOT)+2)) = uint16(cK5)
	*(*int32)(unsafe.Add(a, uint32(bOU))) = ja
	cK6 = bOQ + bOX
	*(*uint16)(unsafe.Add(a, uint32(bOP))) = uint16(cK6)
	*(*uint16)(unsafe.Add(a, uint32(bOY)+uint32(_consts[8]))) = uint16(bOR)
	bOZ = 4
	ja = ja + bOZ
	aE9 = aE9 + bOZ
	goto adZ
adX:
	bOM = bOL
	goto adY
ad0:
	bOW = aFb
	goto ad1
acN:
	bO1 = bO0
	goto acO
acQ:
	bPb = aFe
	goto acR
yL:
	aFf = Kt
	goto yM
yN:
	YK = 64
	goto yO
dF:
	if uint32(au) < uint32(AC) {
		goto ad2
	}
	bPq = AC
ad3:
	p7 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	YM = 0
	aFq = base.I32_wrap_i64(int64(uint64(c8t*-2064201331557805312) >> 44))
ad4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if YM != 16 {
		goto ad5
	}
	bPr = jd + aFh
	cLp = *(*int32)(unsafe.Add(a, uint32(AB|int32(uint32(au)>>1)&12)))
	AF = aFm
	p8 = aFp
	je = aFn
	AG = aFo & 255
	YN = 0
ad6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if YN != 4 {
		goto ad7
	}
	*(*int32)(unsafe.Add(a, uint32(p7+cLp<<2))) = au
	if 1061 <= uint32(je) {
		goto ad8
	}
	bQc = 1
	aFX = AD + bQc
	KL = au + bQc
	if uint32(KL) <= uint32(aFg) {
		au = KL
		AD = aFX
		goto cR
	}
	if uint32(YK<<2+aFg) < uint32(KL) {
		goto ad9
	}
	bQg = au + 9
	if uint32(bQg) < uint32(Kt) {
		goto aea
	}
	bQh = Kt
aeb:
	qc = KL
	aFZ = aFX
aec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bQh) <= uint32(qc) {
		au = qc
		AD = aFZ
		goto cR
	}
	c8y = *(*int64)(unsafe.Add(a, uint32(d+qc&e)))
	aF0 = 2
	*(*int32)(unsafe.Add(a, uint32(p7+(base.I32_wrap_i64(int64(uint64(c8y*-2064201331557805312)>>44))+qc&24)&1048575<<(uint(aF0)%32)))) = qc
	qc = qc + aF0
	aFZ = aFZ + aF0
	goto aec
ls:
	aFm = bPp
	aFn = bPj
	aFo = aFi
	aFp = 0
	goto dF
lt:
	bPp = 0
	goto ls
yQ:
	aFh = Ks - au
	jd = d + au&e
	aFi = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	c8t = *(*int64)(unsafe.Add(a, uint32(jd)))
	bPj = 1060
	bPk = *(*int32)(unsafe.Add(a, uint32(c)))
	bPl = au - bPk
	if uint32(au) <= uint32(bPl) {
		goto lt
	}
	aFj = d + bPl&e
	cLi = int32(*(*uint8)(unsafe.Add(a, uint32(aFj))))
	if cLi != aFi&255 {
		goto lt
	}
	bPm = jd + aFh
	aFk = 975
	Ku = 0
aed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bPn = jd + Ku
	if uint32(bPm-4) < uint32(bPn) {
		goto lu
	}
	cLj = *(*int32)(unsafe.Add(a, uint32(bPn)))
	cLk = *(*int32)(unsafe.Add(a, uint32(aFj+Ku)))
	if cLj != cLk {
		goto lu
	}
	aFk = aFk + 540
	Ku = Ku + 4
	goto aed
aee:
	YL = aFk
	AE = Ku
aef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aFl = jd + AE
	if uint32(bPm) <= uint32(aFl) {
		goto lv
	}
	cLl = int32(*(*uint8)(unsafe.Add(a, uint32(aFj+AE))))
	cLm = int32(*(*uint8)(unsafe.Add(a, uint32(aFl))))
	if cLl != cLm {
		goto lv
	}
	YL = YL + 135
	AE = AE + 1
	goto aef
lu:
	goto aee
aeg:
	bPo = 0
	if uint32(AE) < 4 {
		bPp = bPo
		goto ls
	}
	if uint32(YL) < 1061 {
		aFm = bPo
		aFn = bPj
		aFo = aFi
		aFp = 0
		goto dF
	}
	cLn = int32(*(*uint8)(unsafe.Add(a, uint32(aFl))))
	aFm = bPk
	aFn = YL
	aFo = cLn
	aFp = AE
	goto dF
lv:
	goto aeg
ad2:
	bPq = au
	goto ad3
ad5:
	*(*int32)(unsafe.Add(a, uint32(YM+AB))) = aFq & 1048575
	YM = YM + 4
	aFq = aFq + 8
	goto ad4
ad7:
	bPs = 2
	cLq = *(*int32)(unsafe.Add(a, uint32(AB+YN<<(uint(bPs)%32))))
	aFr = *(*int32)(unsafe.Add(a, uint32(p7+cLq<<(uint(bPs)%32))))
	aFs = d + aFr&e
	cLr = int32(*(*uint8)(unsafe.Add(a, uint32(aFs+p8))))
	if base.B2i32(AG != cLr)|base.B2i32(aFr == au) != 0 {
		Kw = AF
		Kx = p8
		Ky = je
		Kz = AG
		goto bs
	}
	aFt = au - aFr
	if uint32(bPq) < uint32(aFt) {
		Kw = AF
		Kx = p8
		Ky = je
		Kz = AG
		goto bs
	}
	Kv = 0
	aFu = 960
aeh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bPt = Kv + jd
	if uint32(bPr-4) < uint32(bPt) {
		goto lw
	}
	cLs = *(*int32)(unsafe.Add(a, uint32(bPt)))
	cLt = *(*int32)(unsafe.Add(a, uint32(Kv+aFs)))
	if cLs != cLt {
		goto lw
	}
	Kv = Kv + 4
	aFu = aFu + 540
	goto aeh
bs:
	AF = Kw
	p8 = Kx
	je = Ky
	AG = Kz
	YN = YN + 1
	goto ad6
aei:
	AH = Kv
	aFv = aFu
aej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aFw = AH + jd
	if uint32(bPr) <= uint32(aFw) {
		goto lx
	}
	cLu = int32(*(*uint8)(unsafe.Add(a, uint32(AH+aFs))))
	cLv = int32(*(*uint8)(unsafe.Add(a, uint32(aFw))))
	if cLu != cLv {
		goto lx
	}
	AH = AH + 1
	aFv = aFv + 135
	goto aej
lw:
	goto aei
aek:
	if uint32(AH) < 4 {
		Kw = AF
		Kx = p8
		Ky = je
		Kz = AG
		goto bs
	}
	bPu = (base.I32_clz(aFt)^31)*-30 + aFv
	if uint32(bPu) <= uint32(je) {
		Kw = AF
		Kx = p8
		Ky = je
		Kz = AG
		goto bs
	}
	cLw = int32(*(*uint8)(unsafe.Add(a, uint32(aFw))))
	Kw = aFt
	Kx = AH
	Ky = bPu
	Kz = cLw
	goto bs
lx:
	goto aek
ad8:
	bPv = *(*int32)(unsafe.Add(a, uint32(c)))
	bPw = AF
	aFx = p8
	bPx = je
	YO = au
	aFy = AD
	bPy = aFh
	aFz = 0
ael:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aFA = 1
	ck = YO + aFA
	jf = d + ck&e
	bPz = aFx - aFA
	KA = bPy - aFA
	if uint32(bPz) < uint32(KA) {
		goto aem
	}
	bPA = KA
aen:
	cLx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cLx < 5 {
		goto aeo
	}
	KB = 0
aep:
	aFB = int32(*(*uint8)(unsafe.Add(a, uint32(jf+KB))))
	c8u = *(*int64)(unsafe.Add(a, uint32(jf)))
	bPB = 1060
	bPC = ck - bPv
	if uint32(ck) <= uint32(bPC) {
		goto ly
	}
	aFC = d + bPC&e
	cLy = int32(*(*uint8)(unsafe.Add(a, uint32(aFC+KB))))
	if cLy != aFB&255 {
		goto ly
	}
	bPD = jf + KA
	KC = 0
	aFD = 975
aeq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bPE = KC + jf
	if uint32(bPD-4) < uint32(bPE) {
		goto lz
	}
	cLz = *(*int32)(unsafe.Add(a, uint32(bPE)))
	cLA = *(*int32)(unsafe.Add(a, uint32(KC+aFC)))
	if cLz != cLA {
		goto lz
	}
	KC = KC + 4
	aFD = aFD + 540
	goto aeq
aer:
	bPK = AL + cLh
	if uint32(bPK) < uint32(AC) {
		goto aes
	}
	aFR = AC
aet:
	cLM = base.B2i32(uint32(aFR+bPg) < uint32(by))
	if uint32(aFR+bPg) < uint32(by) {
		goto lA
	}
	bPL = *(*int32)(unsafe.Add(a, uint32(c)))
	if by == bPL {
		KI = 0
		goto lB
	}
	bPM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bPM == by {
		ji = 1
		goto bt
	}
	bPN = by + 3
	bPO = bPN - bPL
	if uint32(bPO) <= 6 {
		goto aeu
	}
	bPP = bPN - bPM
	if uint32(bPP) <= 6 {
		goto aev
	}
	cLN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cLN == by {
		ji = 2
		goto bt
	}
	cLO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if by != cLO {
		goto lA
	}
	ji = 3
bt:
	if base.B2i32(ji == 0)|cLM != 0 {
		KI = ji
		goto lB
	}
	cLP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cLP
	c8v = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c8v
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	KI = ji
lB:
	*(*int32)(unsafe.Add(a, uint32(jc)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(jc))) = cm
	bPQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bPR = bPQ + 16
	if uint32(bPR) <= uint32(KI) {
		goto aew
	}
	aFT = KI
	bPW = 0
aex:
	*(*int32)(unsafe.Add(a, uint32(jc)+8)) = bPW
	*(*uint16)(unsafe.Add(a, uint32(jc)+14)) = uint16(aFT)
	cLQ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cLQ + cm
	if uint32(cm) <= 5 {
		p9 = cm
		goto co
	}
	if uint32(cm) <= 129 {
		goto aey
	}
	if uint32(cm) <= 2113 {
		p9 = base.I32_clz(cm-66) ^ 31 + 10
		goto co
	}
	if uint32(cm) < 6210 {
		p9 = 21
		goto co
	}
	if uint32(cm) < 22594 {
		goto aez
	}
	bP1 = 23
aeA:
	p9 = bP1
co:
	if uint32(cl) <= 9 {
		qa = cl - 2
		goto dG
	}
	if uint32(cl) <= 133 {
		goto aeB
	}
	if 2117 < uint32(cl) {
		qa = 23
		goto dG
	}
	qa = base.I32_clz(cl-70) ^ 31 + 12
dG:
	if aFT&1023|base.B2i32(7 < uint32(p9&65535))|base.B2i32(15 < uint32(qa&65535)) == 0 {
		goto aeC
	}
	bP5 = 65528
	aFU = 3
	bP6 = int32(uint32(p9&bP5)>>(uint(aFU)%32))*aFU + int32(uint32(qa&bP5)>>(uint(aFU)%32))
	bP7 = bP6<<6 + int32(base.Ui32(int32(5377344))>>(uint(bP6<<1)%32))&192 - -64
aeD:
	cLR = bP7 | (qa&7 | p9<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(jc)+12)) = uint16(cLR)
	YU = cl + AL
	if uint32(YU) < uint32(aFf) {
		goto aeE
	}
	KK = aFf
aeF:
	bP8 = 2
	aFV = AL + bP8
	if uint32(by) < uint32(int32(uint32(cl)>>(uint(bP8)%32))) {
		goto aeG
	}
	YV = aFV
aeH:
	if uint32(KK) < uint32(YV) {
		goto aeI
	}
	bQb = KK
aeJ:
	AM = YV
aeK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQb == AM {
		goto aeL
	}
	c8w = *(*int64)(unsafe.Add(a, uint32(d+AM&e)))
	*(*int32)(unsafe.Add(a, uint32(p7+(base.I32_wrap_i64(int64(uint64(c8w*-2064201331557805312)>>44))+AM&24)&1048575<<2))) = AM
	AM = AM + 1
	goto aeK
aem:
	bPA = bPz
	goto aen
aeo:
	KB = bPA
	goto aep
dH:
	if uint32(ck) < uint32(AC) {
		goto aeM
	}
	bPF = AC
aeN:
	YQ = 0
	aFJ = base.I32_wrap_i64(int64(uint64(c8u*-2064201331557805312) >> 44))
aeO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if YQ != 16 {
		goto aeP
	}
	bPG = jf + KA
	cLE = *(*int32)(unsafe.Add(a, uint32(AB|int32(uint32(ck)>>1)&12)))
	jg = aFF
	fi = aFG
	jh = aFI
	AJ = aFH & 255
	YR = 0
aeQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if YR != 4 {
		goto aeR
	}
	*(*int32)(unsafe.Add(a, uint32(p7+cLE<<2))) = ck
	if uint32(jg) < uint32(bPx+175) {
		goto aeS
	}
	aFQ = aFy + 1
	if 2 < uint32(aFz) {
		cl = fi
		AL = ck
		by = jh
		cm = aFQ
		goto lC
	}
	if uint32(YO+9) < uint32(Ks) {
		bPw = jh
		aFx = fi
		bPx = jg
		YO = ck
		aFy = aFQ
		bPy = KA
		aFz = aFz + 1
		goto ael
	}
	cl = fi
	AL = ck
	by = jh
	cm = aFQ
lC:
	goto aer
ly:
	aFF = bPB
	aFG = KB
	aFH = aFB
	aFI = 0
	goto dH
aeT:
	AI = KC
	YP = aFD
aeU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aFE = AI + jf
	if uint32(bPD) <= uint32(aFE) {
		goto lD
	}
	cLB = int32(*(*uint8)(unsafe.Add(a, uint32(AI+aFC))))
	cLC = int32(*(*uint8)(unsafe.Add(a, uint32(aFE))))
	if cLB != cLC {
		goto lD
	}
	AI = AI + 1
	YP = YP + 135
	goto aeU
lz:
	goto aeT
aeV:
	if base.B2i32(uint32(AI) < 4)|base.B2i32(uint32(YP) < 1061) != 0 {
		aFF = bPB
		aFG = KB
		aFH = aFB
		aFI = 0
		goto dH
	}
	cLD = int32(*(*uint8)(unsafe.Add(a, uint32(aFE))))
	aFF = YP
	aFG = AI
	aFH = cLD
	aFI = bPv
	goto dH
lD:
	goto aeV
aeM:
	bPF = ck
	goto aeN
aeP:
	*(*int32)(unsafe.Add(a, uint32(YQ+AB))) = aFJ & 1048575
	YQ = YQ + 4
	aFJ = aFJ + 8
	goto aeO
aeR:
	bPH = 2
	cLF = *(*int32)(unsafe.Add(a, uint32(AB+YR<<(uint(bPH)%32))))
	aFK = *(*int32)(unsafe.Add(a, uint32(p7+cLF<<(uint(bPH)%32))))
	aFL = d + aFK&e
	cLG = int32(*(*uint8)(unsafe.Add(a, uint32(aFL+fi))))
	if base.B2i32(AJ != cLG)|base.B2i32(aFK == ck) != 0 {
		KE = jg
		KF = fi
		KG = jh
		KH = AJ
		goto bu
	}
	aFM = ck - aFK
	if uint32(bPF) < uint32(aFM) {
		KE = jg
		KF = fi
		KG = jh
		KH = AJ
		goto bu
	}
	KD = 0
	aFN = 960
aeW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bPI = KD + jf
	if uint32(bPG-4) < uint32(bPI) {
		goto lE
	}
	cLH = *(*int32)(unsafe.Add(a, uint32(bPI)))
	cLI = *(*int32)(unsafe.Add(a, uint32(KD+aFL)))
	if cLH != cLI {
		goto lE
	}
	KD = KD + 4
	aFN = aFN + 540
	goto aeW
bu:
	jg = KE
	fi = KF
	jh = KG
	AJ = KH
	YR = YR + 1
	goto aeQ
aeX:
	AK = KD
	aFO = aFN
aeY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aFP = AK + jf
	if uint32(bPG) <= uint32(aFP) {
		goto lF
	}
	cLJ = int32(*(*uint8)(unsafe.Add(a, uint32(AK+aFL))))
	cLK = int32(*(*uint8)(unsafe.Add(a, uint32(aFP))))
	if cLJ != cLK {
		goto lF
	}
	AK = AK + 1
	aFO = aFO + 135
	goto aeY
lE:
	goto aeX
aeZ:
	if uint32(AK) < 4 {
		KE = jg
		KF = fi
		KG = jh
		KH = AJ
		goto bu
	}
	bPJ = (base.I32_clz(aFM)^31)*-30 + aFO
	if uint32(bPJ) <= uint32(jg) {
		KE = jg
		KF = fi
		KG = jh
		KH = AJ
		goto bu
	}
	cLL = int32(*(*uint8)(unsafe.Add(a, uint32(aFP))))
	KE = bPJ
	KF = AK
	KG = aFM
	KH = cLL
	goto bu
lF:
	goto aeZ
aeS:
	cl = aFx
	AL = YO
	by = bPw
	cm = aFy
	goto lC
lA:
	ji = by + 15
	goto bt
aes:
	aFR = bPK
	goto aet
aeu:
	ji = int32(base.Ui32(int32(158663784))>>(uint(bPO<<2)%32)) & 15
	goto bt
aev:
	ji = int32(base.Ui32(int32(266017486))>>(uint(bPP<<2)%32)) & 15
	goto bt
aew:
	YS = 1
	KJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bPS = 2
	YT = int32(int64(KI-bPQ)+int64(YS<<(uint(KJ+bPS)%32))) - 16
	aFS = base.I32_clz(YT) ^ 31 - YS
	bPT = int32(uint32(YT)>>(uint(aFS)%32)) & YS
	bPU = -1
	bPV = aFS - KJ
	aFT = int32(int64(YT&int32(int64(bPU<<(uint(KJ)%32))^int64(bPU))+bPR)+int64((bPT|bPV<<(uint(YS)%32)+65534)<<(uint(KJ)%32))) | bPV<<10
	bPW = int32(uint32(YT-(bPT|bPS)<<(uint(aFS)%32)) >> (uint(KJ) % 32))
	goto aex
aey:
	bPX = 2
	bPY = cm - bPX
	bPZ = 1
	bP0 = base.I32_clz(bPY) ^ 31 - bPZ
	p9 = bP0<<(uint(bPZ)%32) + int32(uint32(bPY)>>(uint(bP0)%32)) + bPX
	goto co
aez:
	bP1 = 22
	goto aeA
aeB:
	bP2 = cl - 6
	bP3 = 1
	bP4 = base.I32_clz(bP2) ^ 31 - bP3
	qa = bP4<<(uint(bP3)%32) + int32(uint32(bP2)>>(uint(bP4)%32)) + 4
	goto dG
aeC:
	bP7 = qa << 3 & 64
	goto aeD
aeE:
	KK = YU
	goto aeF
aeG:
	bP9 = YU - by<<2
	if uint32(bP9) < uint32(aFV) {
		goto ae0
	}
	aFW = bP9
ae1:
	if uint32(KK) < uint32(aFW) {
		goto ae2
	}
	bQa = aFW
ae3:
	YV = bQa
	goto aeH
ae0:
	aFW = aFV
	goto ae1
ae2:
	bQa = KK
	goto ae3
aeI:
	bQb = YV
	goto aeJ
aeL:
	bPh = YU
	bPi = 0
	jc = jc + 16
	aFg = cl<<1 + YK + AL
	goto yP
ad9:
	bQd = au + 17
	if uint32(bQd) < uint32(Kt) {
		goto ae4
	}
	bQe = Kt
ae5:
	qb = KL
	aFY = aFX
ae6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bQe) <= uint32(qb) {
		au = qb
		AD = aFY
		goto cR
	}
	c8x = *(*int64)(unsafe.Add(a, uint32(d+qb&e)))
	*(*int32)(unsafe.Add(a, uint32(p7+(base.I32_wrap_i64(int64(uint64(c8x*-2064201331557805312)>>44))+qb&24)&1048575<<2))) = qb
	bQf = 4
	qb = qb + bQf
	aFY = aFY + bQf
	goto ae6
ae4:
	bQe = bQd
	goto ae5
aea:
	bQh = bQg
	goto aeb
yF:
	aF1 = KN
	goto yG
yH:
	YW = 64
	goto yI
dI:
	if uint32(V) < uint32(AN) {
		goto ae7
	}
	aGb = AN
ae8:
	qd = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(jj)+8)) = bQm
	bQu = 8
	*(*int32)(unsafe.Add(a, uint32(jj)+12)) = (bQm + bQu) & 65535
	aGc = dw + YX
	bQv = 4
	bQw = aGc - bQv
	cL4 = *(*int32)(unsafe.Add(a, uint32(jj+bQu+int32(uint32(V)>>1)&bQv)))
	qe = aF7
	jl = aGa
	jm = aF9
	AQ = aF8 & 255
	YZ = 0
ae9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if YZ != 2 {
		goto afa
	}
	*(*int32)(unsafe.Add(a, uint32(qd+cL4<<2))) = V
	if V&3|base.B2i32(uint32(YX) < 32) == 0 {
		goto afb
	}
	bQH = qe
	bQI = jl
	aGn = jm
afc:
	if 1061 <= uint32(aGn) {
		goto afd
	}
	bRz = 1
	aGU = AO + bRz
	K7 = V + bRz
	if uint32(K7) <= uint32(aF2) {
		V = K7
		AO = aGU
		goto cQ
	}
	if uint32(YW<<2+aF2) < uint32(K7) {
		goto afe
	}
	bRD = V + 9
	if uint32(bRD) < uint32(KN) {
		goto aff
	}
	bRE = KN
afg:
	qp = K7
	aGW = aGU
afh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bRE) <= uint32(qp) {
		V = qp
		AO = aGW
		goto cQ
	}
	c8E = *(*int64)(unsafe.Add(a, uint32(d+qp&e)))
	aGX = 2
	*(*int32)(unsafe.Add(a, uint32(qd+(base.I32_wrap_i64(int64(uint64(c8E*8922571613522624512)>>48))+qp&8)&65535<<(uint(aGX)%32)))) = qp
	qp = qp + aGX
	aGW = aGW + aGX
	goto afh
lG:
	aF7 = bQt
	aF8 = aF3
	aF9 = bQn
	aGa = 0
	goto dI
lH:
	bQt = 0
	goto lG
yK:
	YX = KM - V
	dw = d + V&e
	aF3 = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	c8z = *(*int64)(unsafe.Add(a, uint32(dw)))
	bQm = base.I32_wrap_i64(int64(uint64(c8z*8922571613522624512) >> 48))
	bQn = 1060
	bQo = *(*int32)(unsafe.Add(a, uint32(c)))
	bQp = V - bQo
	if uint32(V) <= uint32(bQp) {
		goto lH
	}
	aF4 = d + bQp&e
	cLX = int32(*(*uint8)(unsafe.Add(a, uint32(aF4))))
	if cLX != aF3&255 {
		goto lH
	}
	bQq = dw + YX
	KO = 0
	aF5 = 975
afi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQr = KO + dw
	if uint32(bQq-4) < uint32(bQr) {
		goto lI
	}
	cLY = *(*int32)(unsafe.Add(a, uint32(bQr)))
	cLZ = *(*int32)(unsafe.Add(a, uint32(KO+aF4)))
	if cLY != cLZ {
		goto lI
	}
	KO = KO + 4
	aF5 = aF5 + 540
	goto afi
afj:
	AP = KO
	YY = aF5
afk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF6 = AP + dw
	if uint32(bQq) <= uint32(aF6) {
		goto lJ
	}
	cL0 = int32(*(*uint8)(unsafe.Add(a, uint32(AP+aF4))))
	cL1 = int32(*(*uint8)(unsafe.Add(a, uint32(aF6))))
	if cL0 != cL1 {
		goto lJ
	}
	AP = AP + 1
	YY = YY + 135
	goto afk
lI:
	goto afj
afl:
	bQs = 0
	if uint32(AP) < 4 {
		bQt = bQs
		goto lG
	}
	if uint32(YY) < 1061 {
		aF7 = bQs
		aF8 = aF3
		aF9 = bQn
		aGa = 0
		goto dI
	}
	cL2 = int32(*(*uint8)(unsafe.Add(a, uint32(aF6))))
	aF7 = bQo
	aF8 = cL2
	aF9 = YY
	aGa = AP
	goto dI
lJ:
	goto afl
ae7:
	aGb = V
	goto ae8
afa:
	bQx = 2
	cL5 = *(*int32)(unsafe.Add(a, uint32(jj+8+YZ<<(uint(bQx)%32))))
	aGd = *(*int32)(unsafe.Add(a, uint32(qd+cL5<<(uint(bQx)%32))))
	aGe = d + aGd&e
	cL6 = int32(*(*uint8)(unsafe.Add(a, uint32(aGe+jl))))
	if base.B2i32(AQ != cL6)|base.B2i32(aGd == V) != 0 {
		KQ = qe
		KR = jl
		KS = jm
		KT = AQ
		goto bv
	}
	aGf = V - aGd
	if uint32(aGb) < uint32(aGf) {
		KQ = qe
		KR = jl
		KS = jm
		KT = AQ
		goto bv
	}
	KP = 0
	aGg = 960
afm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQy = KP + dw
	if uint32(bQw) < uint32(bQy) {
		goto lK
	}
	cL7 = *(*int32)(unsafe.Add(a, uint32(bQy)))
	cL8 = *(*int32)(unsafe.Add(a, uint32(KP+aGe)))
	if cL7 != cL8 {
		goto lK
	}
	KP = KP + 4
	aGg = aGg + 540
	goto afm
bv:
	qe = KQ
	jl = KR
	jm = KS
	AQ = KT
	YZ = YZ + 1
	goto ae9
afn:
	AR = KP
	aGh = aGg
afo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGi = AR + dw
	if uint32(aGc) <= uint32(aGi) {
		goto lL
	}
	cL9 = int32(*(*uint8)(unsafe.Add(a, uint32(AR+aGe))))
	cMa = int32(*(*uint8)(unsafe.Add(a, uint32(aGi))))
	if cL9 != cMa {
		goto lL
	}
	AR = AR + 1
	aGh = aGh + 135
	goto afo
lK:
	goto afn
afp:
	if uint32(AR) < 4 {
		KQ = qe
		KR = jl
		KS = jm
		KT = AQ
		goto bv
	}
	bQz = (base.I32_clz(aGf)^31)*-30 + aGh
	if uint32(bQz) <= uint32(jm) {
		KQ = qe
		KR = jl
		KS = jm
		KT = AQ
		goto bv
	}
	cMb = int32(*(*uint8)(unsafe.Add(a, uint32(aGi))))
	KQ = aGf
	KR = AR
	KS = bQz
	KT = cMb
	goto bv
lL:
	goto afp
afb:
	cMc = *(*int32)(unsafe.Add(a, uint32(f)+64))
	qf = qe
	jn = jl
	jo = jm
	qg = cMc
afq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(qg) <= uint32(V)) {
		*(*int32)(unsafe.Add(a, uint32(f)+64)) = V + 4
		bQH = qf
		bQI = jn
		aGn = jo
		goto afc
	}
	cMd = int32(*(*uint8)(unsafe.Add(a, uint32(d+(qg+32)&e))))
	bQA = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cMe = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cMf = *(*int32)(unsafe.Add(a, uint32(f)+76))
	cMg = int32(*(*uint8)(unsafe.Add(a, uint32(d+qg&e))))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cMd + bQA*cMe + cMf*(cMg^-1) + 1
	bQB = bQA & 1073741823
	if 16777215 < uint32(bQB) {
		AS = qf
		AT = jn
		AU = jo
		goto ak
	}
	cMh = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bQC = cMh + bQB<<2
	aGj = *(*int32)(unsafe.Add(a, uint32(bQC)))
	*(*int32)(unsafe.Add(a, uint32(bQC))) = qg
	if base.B2i32(aGj == -1)|base.B2i32(V != qg) != 0 {
		AS = qf
		AT = jn
		AU = jo
		goto ak
	}
	aGk = V - aGj
	if uint32(aGb) < uint32(aGk) {
		AS = qf
		AT = jn
		AU = jo
		goto ak
	}
	bQD = d + aGj&e
	KU = 0
	aGl = 960
afr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQE = KU + dw
	if uint32(bQw) < uint32(bQE) {
		goto lM
	}
	cMi = *(*int32)(unsafe.Add(a, uint32(bQE)))
	cMj = *(*int32)(unsafe.Add(a, uint32(KU+bQD)))
	if cMi != cMj {
		goto lM
	}
	KU = KU + 4
	aGl = aGl + 540
	goto afr
ak:
	qf = AS
	jn = AT
	jo = AU
	qg = qg + 4
	goto afq
afs:
	qh = KU
	aGm = aGl
aft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQF = qh + dw
	if uint32(aGc) <= uint32(bQF) {
		goto lN
	}
	cMk = int32(*(*uint8)(unsafe.Add(a, uint32(qh+bQD))))
	cMl = int32(*(*uint8)(unsafe.Add(a, uint32(bQF))))
	if cMk != cMl {
		goto lN
	}
	qh = qh + 1
	aGm = aGm + 135
	goto aft
lM:
	goto afs
afu:
	if base.B2i32(uint32(qh) < 4)|base.B2i32(uint32(qh) <= uint32(jn)) != 0 {
		AS = qf
		AT = jn
		AU = jo
		goto ak
	}
	bQG = (base.I32_clz(aGk)^31)*-30 + aGm
	if uint32(bQG) <= uint32(jo) {
		AS = qf
		AT = jn
		AU = jo
		goto ak
	}
	AS = aGk
	AT = qh
	AU = bQG
	goto ak
lN:
	goto afu
afd:
	bQJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bQK = bQH
	aGo = bQI
	bQL = aGn
	KV = V
	aGp = AO
	bQM = YX
	aGq = 0
afv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGr = 1
	aG = KV + aGr
	dx = d + aG&e
	bQN = aGo - aGr
	AV = bQM - aGr
	if uint32(bQN) < uint32(AV) {
		goto afw
	}
	bQO = AV
afx:
	cMm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cMm < 5 {
		goto afy
	}
	KW = 0
afz:
	aGs = int32(*(*uint8)(unsafe.Add(a, uint32(dx+KW))))
	c8A = *(*int64)(unsafe.Add(a, uint32(dx)))
	bQP = base.I32_wrap_i64(int64(uint64(c8A*8922571613522624512) >> 48))
	bQQ = 1060
	bQR = aG - bQJ
	if uint32(aG) <= uint32(bQR) {
		goto lO
	}
	aGt = d + bQR&e
	cMn = int32(*(*uint8)(unsafe.Add(a, uint32(aGt+KW))))
	if aGs != cMn {
		goto lO
	}
	bQS = AV + dx
	KX = 0
	aGu = 975
afA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQT = KX + dx
	if uint32(bQS-4) < uint32(bQT) {
		goto lP
	}
	cMo = *(*int32)(unsafe.Add(a, uint32(bQT)))
	cMp = *(*int32)(unsafe.Add(a, uint32(KX+aGt)))
	if cMo != cMp {
		goto lP
	}
	KX = KX + 4
	aGu = aGu + 540
	goto afA
afB:
	bQ7 = A2 + cLW
	if uint32(bQ7) < uint32(AN) {
		goto afC
	}
	aGO = AN
afD:
	cML = base.B2i32(uint32(aGO+bQj) < uint32(bz))
	if uint32(aGO+bQj) < uint32(bz) {
		goto lQ
	}
	bQ8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz == bQ8 {
		K4 = 0
		goto lR
	}
	bQ9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bQ9 == bz {
		jt = 1
		goto bw
	}
	bRa = bz + 3
	bRb = bRa - bQ8
	if uint32(bRb) <= 6 {
		goto afE
	}
	bRc = bRa - bQ9
	if uint32(bRc) <= 6 {
		goto afF
	}
	cMM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cMM == bz {
		jt = 2
		goto bw
	}
	cMN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bz != cMN {
		goto lQ
	}
	jt = 3
bw:
	if base.B2i32(jt == 0)|cML != 0 {
		K4 = jt
		goto lR
	}
	cMO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cMO
	c8B = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c8B
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	K4 = jt
lR:
	*(*int32)(unsafe.Add(a, uint32(jk)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(jk))) = co
	bRd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bRe = bRd + 16
	if uint32(bRe) <= uint32(K4) {
		goto afG
	}
	aGQ = K4
	bRj = 0
afH:
	*(*int32)(unsafe.Add(a, uint32(jk)+8)) = bRj
	*(*uint16)(unsafe.Add(a, uint32(jk)+14)) = uint16(aGQ)
	cMP = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cMP + co
	if uint32(co) <= 5 {
		qm = co
		goto cp
	}
	if uint32(co) <= 129 {
		goto afI
	}
	if uint32(co) <= 2113 {
		qm = base.I32_clz(co-66) ^ 31 + 10
		goto cp
	}
	if uint32(co) < 6210 {
		qm = 21
		goto cp
	}
	if uint32(co) < 22594 {
		goto afJ
	}
	bRo = 23
afK:
	qm = bRo
cp:
	if uint32(cn) <= 9 {
		qn = cn - 2
		goto dJ
	}
	if uint32(cn) <= 133 {
		goto afL
	}
	if 2117 < uint32(cn) {
		qn = 23
		goto dJ
	}
	qn = base.I32_clz(cn-70) ^ 31 + 12
dJ:
	if aGQ&1023|base.B2i32(7 < uint32(qm&65535))|base.B2i32(15 < uint32(qn&65535)) == 0 {
		goto afM
	}
	bRs = 65528
	aGR = 3
	bRt = int32(uint32(qm&bRs)>>(uint(aGR)%32))*aGR + int32(uint32(qn&bRs)>>(uint(aGR)%32))
	bRu = bRt<<6 + int32(base.Ui32(int32(5377344))>>(uint(bRt<<1)%32))&192 - -64
afN:
	cMQ = bRu | (qn&7 | qm<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(jk)+12)) = uint16(cMQ)
	Y6 = cn + A2
	if uint32(Y6) < uint32(aF1) {
		goto afO
	}
	K6 = aF1
afP:
	bRv = 2
	aGS = A2 + bRv
	if uint32(bz) < uint32(int32(uint32(cn)>>(uint(bRv)%32))) {
		goto afQ
	}
	Y7 = aGS
afR:
	if uint32(K6) < uint32(Y7) {
		goto afS
	}
	bRy = K6
afT:
	A3 = Y7
afU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bRy == A3 {
		goto afV
	}
	c8C = *(*int64)(unsafe.Add(a, uint32(d+A3&e)))
	*(*int32)(unsafe.Add(a, uint32(qd+(base.I32_wrap_i64(int64(uint64(c8C*8922571613522624512)>>48))+A3&8)&65535<<2))) = A3
	A3 = A3 + 1
	goto afU
afw:
	bQO = bQN
	goto afx
afy:
	KW = bQO
	goto afz
dK:
	if uint32(aG) < uint32(AN) {
		goto afW
	}
	aGA = AN
afX:
	*(*int32)(unsafe.Add(a, uint32(jj)+8)) = bQP
	bQU = 8
	*(*int32)(unsafe.Add(a, uint32(jj)+12)) = (bQP + bQU) & 65535
	aGB = AV + dx
	bQV = 4
	bQW = aGB - bQV
	cMt = *(*int32)(unsafe.Add(a, uint32(jj+bQU+int32(uint32(aG)>>1)&bQV)))
	jp = aGw
	jq = aGx
	qi = aGz
	Y1 = 0
	AX = aGy
afY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y1 != 2 {
		goto afZ
	}
	*(*int32)(unsafe.Add(a, uint32(qd+cMt<<2))) = aG
	if aG&3|base.B2i32(uint32(AV) < 32) == 0 {
		goto af0
	}
	Y2 = jp
	aGM = jq
	Y3 = qi
af1:
	if uint32(aGM) < uint32(bQL+175) {
		goto af2
	}
	aGN = aGp + 1
	if 2 < uint32(aGq) {
		cn = Y2
		A2 = aG
		bz = Y3
		co = aGN
		goto lS
	}
	if uint32(KV+9) < uint32(KM) {
		bQK = Y3
		aGo = Y2
		bQL = aGM
		KV = aG
		aGp = aGN
		bQM = AV
		aGq = aGq + 1
		goto afv
	}
	cn = Y2
	A2 = aG
	bz = Y3
	co = aGN
lS:
	goto afB
lO:
	aGw = KW
	aGx = bQQ
	aGy = aGs
	aGz = 0
	goto dK
af3:
	AW = KX
	Y0 = aGu
af4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGv = AW + dx
	if uint32(bQS) <= uint32(aGv) {
		goto lT
	}
	cMq = int32(*(*uint8)(unsafe.Add(a, uint32(AW+aGt))))
	cMr = int32(*(*uint8)(unsafe.Add(a, uint32(aGv))))
	if cMq != cMr {
		goto lT
	}
	AW = AW + 1
	Y0 = Y0 + 135
	goto af4
lP:
	goto af3
af5:
	if base.B2i32(uint32(AW) < 4)|base.B2i32(uint32(Y0) < 1061) != 0 {
		aGw = KW
		aGx = bQQ
		aGy = aGs
		aGz = 0
		goto dK
	}
	cMs = int32(*(*uint8)(unsafe.Add(a, uint32(aGv))))
	aGw = AW
	aGx = Y0
	aGy = cMs
	aGz = bQJ
	goto dK
lT:
	goto af5
afW:
	aGA = aG
	goto afX
afZ:
	bQX = 2
	cMu = *(*int32)(unsafe.Add(a, uint32(jj+8+Y1<<(uint(bQX)%32))))
	aGC = *(*int32)(unsafe.Add(a, uint32(qd+cMu<<(uint(bQX)%32))))
	aGD = d + aGC&e
	cMv = int32(*(*uint8)(unsafe.Add(a, uint32(aGD+jp))))
	if base.B2i32(AX != cMv)|base.B2i32(aGC == aG) != 0 {
		KZ = jp
		K0 = jq
		K1 = qi
		K2 = AX
		goto bx
	}
	aGE = aG - aGC
	if uint32(aGA) < uint32(aGE) {
		KZ = jp
		K0 = jq
		K1 = qi
		K2 = AX
		goto bx
	}
	KY = 0
	aGF = 960
af6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQY = KY + dx
	if uint32(bQW) < uint32(bQY) {
		goto lU
	}
	cMw = *(*int32)(unsafe.Add(a, uint32(bQY)))
	cMx = *(*int32)(unsafe.Add(a, uint32(KY+aGD)))
	if cMw != cMx {
		goto lU
	}
	KY = KY + 4
	aGF = aGF + 540
	goto af6
bx:
	jp = KZ
	jq = K0
	qi = K1
	Y1 = Y1 + 1
	AX = K2
	goto afY
af7:
	AY = KY
	aGG = aGF
af8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aGH = AY + dx
	if uint32(aGB) <= uint32(aGH) {
		goto lV
	}
	cMy = int32(*(*uint8)(unsafe.Add(a, uint32(AY+aGD))))
	cMz = int32(*(*uint8)(unsafe.Add(a, uint32(aGH))))
	if cMy != cMz {
		goto lV
	}
	AY = AY + 1
	aGG = aGG + 135
	goto af8
lU:
	goto af7
af9:
	if uint32(AY) < 4 {
		KZ = jp
		K0 = jq
		K1 = qi
		K2 = AX
		goto bx
	}
	bQZ = (base.I32_clz(aGE)^31)*-30 + aGG
	if uint32(bQZ) <= uint32(jq) {
		KZ = jp
		K0 = jq
		K1 = qi
		K2 = AX
		goto bx
	}
	cMA = int32(*(*uint8)(unsafe.Add(a, uint32(aGH))))
	KZ = AY
	K0 = bQZ
	K1 = aGE
	K2 = cMA
	goto bx
lV:
	goto af9
af0:
	cMB = *(*int32)(unsafe.Add(a, uint32(f)+64))
	jr = jp
	js = jq
	qj = qi
	qk = cMB
aga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(qk) <= uint32(aG)) {
		*(*int32)(unsafe.Add(a, uint32(f)+64)) = KV + 5
		Y2 = jr
		aGM = js
		Y3 = qj
		goto af1
	}
	cMC = int32(*(*uint8)(unsafe.Add(a, uint32(d+(qk+32)&e))))
	bQ0 = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cMD = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cME = *(*int32)(unsafe.Add(a, uint32(f)+76))
	cMF = int32(*(*uint8)(unsafe.Add(a, uint32(d+qk&e))))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cMC + bQ0*cMD + cME*(cMF^-1) + 1
	bQ1 = bQ0 & 1073741823
	if 16777215 < uint32(bQ1) {
		AZ = jr
		A0 = js
		A1 = qj
		goto al
	}
	cMG = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bQ2 = cMG + bQ1<<2
	aGI = *(*int32)(unsafe.Add(a, uint32(bQ2)))
	*(*int32)(unsafe.Add(a, uint32(bQ2))) = qk
	if base.B2i32(aGI == -1)|base.B2i32(aG != qk) != 0 {
		AZ = jr
		A0 = js
		A1 = qj
		goto al
	}
	aGJ = aG - aGI
	if uint32(aGA) < uint32(aGJ) {
		AZ = jr
		A0 = js
		A1 = qj
		goto al
	}
	bQ3 = d + aGI&e
	K3 = 0
	aGK = 960
agb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ4 = K3 + dx
	if uint32(bQW) < uint32(bQ4) {
		goto lW
	}
	cMH = *(*int32)(unsafe.Add(a, uint32(bQ4)))
	cMI = *(*int32)(unsafe.Add(a, uint32(K3+bQ3)))
	if cMH != cMI {
		goto lW
	}
	K3 = K3 + 4
	aGK = aGK + 540
	goto agb
al:
	jr = AZ
	js = A0
	qj = A1
	qk = qk + 4
	goto aga
agc:
	ql = K3
	aGL = aGK
agd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ5 = ql + dx
	if uint32(aGB) <= uint32(bQ5) {
		goto lX
	}
	cMJ = int32(*(*uint8)(unsafe.Add(a, uint32(ql+bQ3))))
	cMK = int32(*(*uint8)(unsafe.Add(a, uint32(bQ5))))
	if cMJ != cMK {
		goto lX
	}
	ql = ql + 1
	aGL = aGL + 135
	goto agd
lW:
	goto agc
age:
	if base.B2i32(uint32(ql) < 4)|base.B2i32(uint32(ql) <= uint32(jr)) != 0 {
		AZ = jr
		A0 = js
		A1 = qj
		goto al
	}
	bQ6 = (base.I32_clz(aGJ)^31)*-30 + aGL
	if uint32(bQ6) <= uint32(js) {
		AZ = jr
		A0 = js
		A1 = qj
		goto al
	}
	AZ = ql
	A0 = bQ6
	A1 = aGJ
	goto al
lX:
	goto age
af2:
	cn = aGo
	A2 = KV
	bz = bQK
	co = aGp
	goto lS
lQ:
	jt = bz + 15
	goto bw
afC:
	aGO = bQ7
	goto afD
afE:
	jt = int32(base.Ui32(int32(158663784))>>(uint(bRb<<2)%32)) & 15
	goto bw
afF:
	jt = int32(base.Ui32(int32(266017486))>>(uint(bRc<<2)%32)) & 15
	goto bw
afG:
	Y4 = 1
	K5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bRf = 2
	Y5 = int32(int64(K4-bRd)+int64(Y4<<(uint(K5+bRf)%32))) - 16
	aGP = base.I32_clz(Y5) ^ 31 - Y4
	bRg = int32(uint32(Y5)>>(uint(aGP)%32)) & Y4
	bRh = -1
	bRi = aGP - K5
	aGQ = int32(int64(Y5&int32(int64(bRh<<(uint(K5)%32))^int64(bRh))+bRe)+int64((bRg|bRi<<(uint(Y4)%32)+65534)<<(uint(K5)%32))) | bRi<<10
	bRj = int32(uint32(Y5-(bRg|bRf)<<(uint(aGP)%32)) >> (uint(K5) % 32))
	goto afH
afI:
	bRk = 2
	bRl = co - bRk
	bRm = 1
	bRn = base.I32_clz(bRl) ^ 31 - bRm
	qm = bRn<<(uint(bRm)%32) + int32(uint32(bRl)>>(uint(bRn)%32)) + bRk
	goto cp
afJ:
	bRo = 22
	goto afK
afL:
	bRp = cn - 6
	bRq = 1
	bRr = base.I32_clz(bRp) ^ 31 - bRq
	qn = bRr<<(uint(bRq)%32) + int32(uint32(bRp)>>(uint(bRr)%32)) + 4
	goto dJ
afM:
	bRu = qn << 3 & 64
	goto afN
afO:
	K6 = Y6
	goto afP
afQ:
	bRw = Y6 - bz<<2
	if uint32(bRw) < uint32(aGS) {
		goto agf
	}
	aGT = bRw
agg:
	if uint32(K6) < uint32(aGT) {
		goto agh
	}
	bRx = aGT
agi:
	Y7 = bRx
	goto afR
agf:
	aGT = aGS
	goto agg
agh:
	bRx = K6
	goto agi
afS:
	bRy = Y7
	goto afT
afV:
	bQk = Y6
	jk = jk + 16
	bQl = 0
	aF2 = cn<<1 + YW + A2
	goto yJ
afe:
	bRA = V + 17
	if uint32(bRA) < uint32(KN) {
		goto agj
	}
	bRB = KN
agk:
	qo = K7
	aGV = aGU
agl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bRB) <= uint32(qo) {
		V = qo
		AO = aGV
		goto cQ
	}
	c8D = *(*int64)(unsafe.Add(a, uint32(d+qo&e)))
	*(*int32)(unsafe.Add(a, uint32(qd+(base.I32_wrap_i64(int64(uint64(c8D*8922571613522624512)>>48))+qo&8)&65535<<2))) = qo
	bRC = 4
	qo = qo + bRC
	aGV = aGV + bRC
	goto agl
agj:
	bRB = bRA
	goto agk
aff:
	bRE = bRD
	goto afg
yz:
	aGY = K9
	goto yA
yB:
	Y8 = 64
	goto yC
dL:
	if uint32(W) < uint32(A5) {
		goto agm
	}
	aG8 = A5
agn:
	qq = *(*int32)(unsafe.Add(a, uint32(f)+52))
	Zb = 0
	aG9 = base.I32_wrap_i64(int64(uint64(c8F*-2064201331557805312) >> 44))
ago:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Zb != 16 {
		goto agp
	}
	aHa = dy + Y9
	bRQ = aHa - 4
	cM3 = *(*int32)(unsafe.Add(a, uint32(A4|int32(uint32(W)>>1)&12)))
	qr = aG4
	jv = aG5
	jw = aG7
	A8 = aG6 & 255
	Zc = 0
agq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Zc != 4 {
		goto agr
	}
	*(*int32)(unsafe.Add(a, uint32(qq+cM3<<2))) = W
	if W&3|base.B2i32(uint32(Y9) < 32) == 0 {
		goto ags
	}
	bR1 = qr
	aHl = jv
	bR2 = jw
agt:
	if 1061 <= uint32(aHl) {
		goto agu
	}
	bSQ = 1
	aHT = A6 + bSQ
	Lt = W + bSQ
	if uint32(Lt) <= uint32(aGZ) {
		W = Lt
		A6 = aHT
		goto cP
	}
	if uint32(aGZ+Y8<<2) < uint32(Lt) {
		goto agv
	}
	bSU = W + 9
	if uint32(bSU) < uint32(K9) {
		goto agw
	}
	bSV = K9
agx:
	qC = Lt
	aHV = aHT
agy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bSV) <= uint32(qC) {
		W = qC
		A6 = aHV
		goto cP
	}
	c8K = *(*int64)(unsafe.Add(a, uint32(d+qC&e)))
	aHW = 2
	*(*int32)(unsafe.Add(a, uint32(qq+(base.I32_wrap_i64(int64(uint64(c8K*-2064201331557805312)>>44))+qC&24)&1048575<<(uint(aHW)%32)))) = qC
	qC = qC + aHW
	aHV = aHV + aHW
	goto agy
lY:
	aG4 = bRP
	aG5 = bRJ
	aG6 = aG0
	aG7 = 0
	goto dL
lZ:
	bRP = 0
	goto lY
yE:
	Y9 = K8 - W
	dy = d + W&e
	aG0 = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	c8F = *(*int64)(unsafe.Add(a, uint32(dy)))
	bRJ = 1060
	bRK = *(*int32)(unsafe.Add(a, uint32(c)))
	bRL = W - bRK
	if uint32(W) <= uint32(bRL) {
		goto lZ
	}
	aG1 = d + bRL&e
	cMW = int32(*(*uint8)(unsafe.Add(a, uint32(aG1))))
	if cMW != aG0&255 {
		goto lZ
	}
	bRM = dy + Y9
	La = 0
	aG2 = 975
agz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bRN = dy + La
	if uint32(bRM-4) < uint32(bRN) {
		goto l0
	}
	cMX = *(*int32)(unsafe.Add(a, uint32(bRN)))
	cMY = *(*int32)(unsafe.Add(a, uint32(aG1+La)))
	if cMX != cMY {
		goto l0
	}
	La = La + 4
	aG2 = aG2 + 540
	goto agz
agA:
	A7 = La
	Za = aG2
agB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG3 = dy + A7
	if uint32(bRM) <= uint32(aG3) {
		goto l1
	}
	cMZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG1+A7))))
	cM0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG3))))
	if cMZ != cM0 {
		goto l1
	}
	A7 = A7 + 1
	Za = Za + 135
	goto agB
l0:
	goto agA
agC:
	bRO = 0
	if uint32(A7) < 4 {
		bRP = bRO
		goto lY
	}
	if uint32(Za) < 1061 {
		aG4 = bRO
		aG5 = bRJ
		aG6 = aG0
		aG7 = 0
		goto dL
	}
	cM1 = int32(*(*uint8)(unsafe.Add(a, uint32(aG3))))
	aG4 = bRK
	aG5 = Za
	aG6 = cM1
	aG7 = A7
	goto dL
l1:
	goto agC
agm:
	aG8 = W
	goto agn
agp:
	*(*int32)(unsafe.Add(a, uint32(Zb+A4))) = aG9 & 1048575
	Zb = Zb + 4
	aG9 = aG9 + 8
	goto ago
agr:
	bRR = 2
	cM4 = *(*int32)(unsafe.Add(a, uint32(A4+Zc<<(uint(bRR)%32))))
	aHb = *(*int32)(unsafe.Add(a, uint32(qq+cM4<<(uint(bRR)%32))))
	aHc = d + aHb&e
	cM5 = int32(*(*uint8)(unsafe.Add(a, uint32(aHc+jw))))
	if base.B2i32(A8 != cM5)|base.B2i32(aHb == W) != 0 {
		Lc = qr
		Ld = jv
		Le = jw
		Lf = A8
		goto by
	}
	aHd = W - aHb
	if uint32(aG8) < uint32(aHd) {
		Lc = qr
		Ld = jv
		Le = jw
		Lf = A8
		goto by
	}
	Lb = 0
	aHe = 960
agD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bRS = Lb + dy
	if uint32(bRQ) < uint32(bRS) {
		goto l2
	}
	cM6 = *(*int32)(unsafe.Add(a, uint32(bRS)))
	cM7 = *(*int32)(unsafe.Add(a, uint32(Lb+aHc)))
	if cM6 != cM7 {
		goto l2
	}
	Lb = Lb + 4
	aHe = aHe + 540
	goto agD
by:
	qr = Lc
	jv = Ld
	jw = Le
	A8 = Lf
	Zc = Zc + 1
	goto agq
agE:
	A9 = Lb
	aHf = aHe
agF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHg = A9 + dy
	if uint32(aHa) <= uint32(aHg) {
		goto l3
	}
	cM8 = int32(*(*uint8)(unsafe.Add(a, uint32(A9+aHc))))
	cM9 = int32(*(*uint8)(unsafe.Add(a, uint32(aHg))))
	if cM8 != cM9 {
		goto l3
	}
	A9 = A9 + 1
	aHf = aHf + 135
	goto agF
l2:
	goto agE
agG:
	if uint32(A9) < 4 {
		Lc = qr
		Ld = jv
		Le = jw
		Lf = A8
		goto by
	}
	bRT = (base.I32_clz(aHd)^31)*-30 + aHf
	if uint32(bRT) <= uint32(jv) {
		Lc = qr
		Ld = jv
		Le = jw
		Lf = A8
		goto by
	}
	cNa = int32(*(*uint8)(unsafe.Add(a, uint32(aHg))))
	Lc = aHd
	Ld = bRT
	Le = A9
	Lf = cNa
	goto by
l3:
	goto agG
ags:
	cNb = *(*int32)(unsafe.Add(a, uint32(f)+64))
	qs = qr
	jx = jv
	jy = jw
	qt = cNb
agH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(qt) <= uint32(W)) {
		*(*int32)(unsafe.Add(a, uint32(f)+64)) = W + 4
		bR1 = qs
		aHl = jx
		bR2 = jy
		goto agt
	}
	cNc = int32(*(*uint8)(unsafe.Add(a, uint32(d+(qt+32)&e))))
	bRU = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cNd = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cNe = *(*int32)(unsafe.Add(a, uint32(f)+76))
	cNf = int32(*(*uint8)(unsafe.Add(a, uint32(d+e&qt))))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cNc + bRU*cNd + cNe*(cNf^-1) + 1
	bRV = bRU & 1073741823
	if 16777215 < uint32(bRV) {
		Ba = qs
		Bb = jx
		Bc = jy
		goto am
	}
	cNg = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bRW = cNg + bRV<<2
	aHh = *(*int32)(unsafe.Add(a, uint32(bRW)))
	*(*int32)(unsafe.Add(a, uint32(bRW))) = qt
	if base.B2i32(aHh == -1)|base.B2i32(W != qt) != 0 {
		Ba = qs
		Bb = jx
		Bc = jy
		goto am
	}
	aHi = W - aHh
	if uint32(aG8) < uint32(aHi) {
		Ba = qs
		Bb = jx
		Bc = jy
		goto am
	}
	bRX = d + aHh&e
	Lg = 0
	aHj = 960
agI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bRY = Lg + dy
	if uint32(bRQ) < uint32(bRY) {
		goto l4
	}
	cNh = *(*int32)(unsafe.Add(a, uint32(bRY)))
	cNi = *(*int32)(unsafe.Add(a, uint32(Lg+bRX)))
	if cNh != cNi {
		goto l4
	}
	Lg = Lg + 4
	aHj = aHj + 540
	goto agI
am:
	qs = Ba
	jx = Bb
	jy = Bc
	qt = qt + 4
	goto agH
agJ:
	qu = Lg
	aHk = aHj
agK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bRZ = qu + dy
	if uint32(aHa) <= uint32(bRZ) {
		goto l5
	}
	cNj = int32(*(*uint8)(unsafe.Add(a, uint32(qu+bRX))))
	cNk = int32(*(*uint8)(unsafe.Add(a, uint32(bRZ))))
	if cNj != cNk {
		goto l5
	}
	qu = qu + 1
	aHk = aHk + 135
	goto agK
l4:
	goto agJ
agL:
	if base.B2i32(uint32(qu) < 4)|base.B2i32(uint32(qu) <= uint32(jy)) != 0 {
		Ba = qs
		Bb = jx
		Bc = jy
		goto am
	}
	bR0 = (base.I32_clz(aHi)^31)*-30 + aHk
	if uint32(bR0) <= uint32(jx) {
		Ba = qs
		Bb = jx
		Bc = jy
		goto am
	}
	Ba = aHi
	Bb = bR0
	Bc = qu
	goto am
l5:
	goto agL
agu:
	bR3 = bR1
	bR4 = aHl
	aHm = bR2
	Lh = W
	aHn = A6
	bR5 = Y9
	aHo = 0
agM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHp = 1
	aH = Lh + aHp
	dz = d + aH&e
	bR6 = aHm - aHp
	Bd = bR5 - aHp
	if uint32(bR6) < uint32(Bd) {
		goto agN
	}
	bR7 = Bd
agO:
	cNl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cNl < 5 {
		goto agP
	}
	Li = 0
agQ:
	aHq = int32(*(*uint8)(unsafe.Add(a, uint32(dz+Li))))
	c8G = *(*int64)(unsafe.Add(a, uint32(dz)))
	bR8 = 1060
	bR9 = *(*int32)(unsafe.Add(a, uint32(c)))
	bSa = aH - bR9
	if uint32(aH) <= uint32(bSa) {
		goto l6
	}
	aHr = d + bSa&e
	cNm = int32(*(*uint8)(unsafe.Add(a, uint32(aHr+Li))))
	if cNm != aHq&255 {
		goto l6
	}
	bSb = dz + Bd
	Lj = 0
	aHs = 975
agR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bSc = Lj + dz
	if uint32(bSb-4) < uint32(bSc) {
		goto l7
	}
	cNn = *(*int32)(unsafe.Add(a, uint32(bSc)))
	cNo = *(*int32)(unsafe.Add(a, uint32(Lj+aHr)))
	if cNn != cNo {
		goto l7
	}
	Lj = Lj + 4
	aHs = aHs + 540
	goto agR
agS:
	bSo = Bk + cMV
	if uint32(bSo) < uint32(A5) {
		goto agT
	}
	aHN = A5
agU:
	cNK = base.B2i32(uint32(aHN+bRG) < uint32(bA))
	if uint32(aHN+bRG) < uint32(bA) {
		goto l8
	}
	bSp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bA == bSp {
		Lq = 0
		goto l9
	}
	bSq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bSq == bA {
		jD = 1
		goto bz
	}
	bSr = bA + 3
	bSs = bSr - bSp
	if uint32(bSs) <= 6 {
		goto agV
	}
	bSt = bSr - bSq
	if uint32(bSt) <= 6 {
		goto agW
	}
	cNL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cNL == bA {
		jD = 2
		goto bz
	}
	cNM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bA != cNM {
		goto l8
	}
	jD = 3
bz:
	if base.B2i32(jD == 0)|cNK != 0 {
		Lq = jD
		goto l9
	}
	cNN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cNN
	c8H = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = c8H
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	Lq = jD
l9:
	*(*int32)(unsafe.Add(a, uint32(ju)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(ju))) = cq
	bSu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bSv = bSu + 16
	if uint32(bSv) <= uint32(Lq) {
		goto agX
	}
	aHP = Lq
	bSA = 0
agY:
	*(*int32)(unsafe.Add(a, uint32(ju)+8)) = bSA
	*(*uint16)(unsafe.Add(a, uint32(ju)+14)) = uint16(aHP)
	cNO = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cNO + cq
	if uint32(cq) <= 5 {
		qz = cq
		goto cq
	}
	if uint32(cq) <= 129 {
		goto agZ
	}
	if uint32(cq) <= 2113 {
		qz = base.I32_clz(cq-66) ^ 31 + 10
		goto cq
	}
	if uint32(cq) < 6210 {
		qz = 21
		goto cq
	}
	if uint32(cq) < 22594 {
		goto ag0
	}
	bSF = 23
ag1:
	qz = bSF
cq:
	if uint32(cp) <= 9 {
		qA = cp - 2
		goto dM
	}
	if uint32(cp) <= 133 {
		goto ag2
	}
	if 2117 < uint32(cp) {
		qA = 23
		goto dM
	}
	qA = base.I32_clz(cp-70) ^ 31 + 12
dM:
	if aHP&1023|base.B2i32(7 < uint32(qz&65535))|base.B2i32(15 < uint32(qA&65535)) == 0 {
		goto ag3
	}
	bSJ = 65528
	aHQ = 3
	bSK = int32(uint32(qz&bSJ)>>(uint(aHQ)%32))*aHQ + int32(uint32(qA&bSJ)>>(uint(aHQ)%32))
	bSL = bSK<<6 + int32(base.Ui32(int32(5377344))>>(uint(bSK<<1)%32))&192 - -64
ag4:
	cNP = bSL | (qA&7 | qz<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(ju)+12)) = uint16(cNP)
	Zk = cp + Bk
	if uint32(Zk) < uint32(aGY) {
		goto ag5
	}
	Ls = aGY
ag6:
	bSM = 2
	aHR = Bk + bSM
	if uint32(bA) < uint32(int32(uint32(cp)>>(uint(bSM)%32))) {
		goto ag7
	}
	Zl = aHR
ag8:
	if uint32(Ls) < uint32(Zl) {
		goto ag9
	}
	bSP = Ls
aha:
	Bl = Zl
ahb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bSP == Bl {
		goto ahc
	}
	c8I = *(*int64)(unsafe.Add(a, uint32(d+Bl&e)))
	*(*int32)(unsafe.Add(a, uint32(qq+(base.I32_wrap_i64(int64(uint64(c8I*-2064201331557805312)>>44))+Bl&24)&1048575<<2))) = Bl
	Bl = Bl + 1
	goto ahb
agN:
	bR7 = bR6
	goto agO
agP:
	Li = bR7
	goto agQ
dN:
	if uint32(aH) < uint32(A5) {
		goto ahd
	}
	aHy = A5
ahe:
	Ze = 0
	aHz = base.I32_wrap_i64(int64(uint64(c8G*-2064201331557805312) >> 44))
ahf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Ze != 16 {
		goto ahg
	}
	aHA = dz + Bd
	bSd = aHA - 4
	cNs = *(*int32)(unsafe.Add(a, uint32(A4|int32(uint32(aH)>>1)&12)))
	jz = aHu
	jA = aHv
	qv = aHx
	Zf = 0
	Bf = aHw & 255
ahh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Zf != 4 {
		goto ahi
	}
	*(*int32)(unsafe.Add(a, uint32(qq+cNs<<2))) = aH
	if aH&3|base.B2i32(uint32(Bd) < 32) == 0 {
		goto ahj
	}
	Zg = jz
	aHL = jA
	Zh = qv
ahk:
	if uint32(aHL) < uint32(bR4+175) {
		goto ahl
	}
	aHM = aHn + 1
	if 2 < uint32(aHo) {
		cp = Zg
		Bk = aH
		bA = Zh
		cq = aHM
		goto ma
	}
	if uint32(Lh+9) < uint32(K8) {
		bR3 = Zh
		bR4 = aHL
		aHm = Zg
		Lh = aH
		aHn = aHM
		bR5 = Bd
		aHo = aHo + 1
		goto agM
	}
	cp = Zg
	Bk = aH
	bA = Zh
	cq = aHM
ma:
	goto agS
l6:
	aHu = Li
	aHv = bR8
	aHw = aHq
	aHx = 0
	goto dN
ahm:
	Be = Lj
	Zd = aHs
ahn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHt = Be + dz
	if uint32(bSb) <= uint32(aHt) {
		goto mb
	}
	cNp = int32(*(*uint8)(unsafe.Add(a, uint32(Be+aHr))))
	cNq = int32(*(*uint8)(unsafe.Add(a, uint32(aHt))))
	if cNp != cNq {
		goto mb
	}
	Be = Be + 1
	Zd = Zd + 135
	goto ahn
l7:
	goto ahm
aho:
	if base.B2i32(uint32(Be) < 4)|base.B2i32(uint32(Zd) < 1061) != 0 {
		aHu = Li
		aHv = bR8
		aHw = aHq
		aHx = 0
		goto dN
	}
	cNr = int32(*(*uint8)(unsafe.Add(a, uint32(aHt))))
	aHu = Be
	aHv = Zd
	aHw = cNr
	aHx = bR9
	goto dN
mb:
	goto aho
ahd:
	aHy = aH
	goto ahe
ahg:
	*(*int32)(unsafe.Add(a, uint32(Ze+A4))) = aHz & 1048575
	Ze = Ze + 4
	aHz = aHz + 8
	goto ahf
ahi:
	bSe = 2
	cNt = *(*int32)(unsafe.Add(a, uint32(A4+Zf<<(uint(bSe)%32))))
	aHB = *(*int32)(unsafe.Add(a, uint32(qq+cNt<<(uint(bSe)%32))))
	aHC = d + aHB&e
	cNu = int32(*(*uint8)(unsafe.Add(a, uint32(aHC+jz))))
	if base.B2i32(Bf != cNu)|base.B2i32(aHB == aH) != 0 {
		Ll = jz
		Lm = jA
		Ln = qv
		Lo = Bf
		goto bA
	}
	aHD = aH - aHB
	if uint32(aHy) < uint32(aHD) {
		Ll = jz
		Lm = jA
		Ln = qv
		Lo = Bf
		goto bA
	}
	Lk = 0
	aHE = 960
ahp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bSf = Lk + dz
	if uint32(bSd) < uint32(bSf) {
		goto mc
	}
	cNv = *(*int32)(unsafe.Add(a, uint32(bSf)))
	cNw = *(*int32)(unsafe.Add(a, uint32(Lk+aHC)))
	if cNv != cNw {
		goto mc
	}
	Lk = Lk + 4
	aHE = aHE + 540
	goto ahp
bA:
	jz = Ll
	jA = Lm
	qv = Ln
	Zf = Zf + 1
	Bf = Lo
	goto ahh
ahq:
	Bg = Lk
	aHF = aHE
ahr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aHG = Bg + dz
	if uint32(aHA) <= uint32(aHG) {
		goto md
	}
	cNx = int32(*(*uint8)(unsafe.Add(a, uint32(Bg+aHC))))
	cNy = int32(*(*uint8)(unsafe.Add(a, uint32(aHG))))
	if cNx != cNy {
		goto md
	}
	Bg = Bg + 1
	aHF = aHF + 135
	goto ahr
mc:
	goto ahq
ahs:
	if uint32(Bg) < 4 {
		Ll = jz
		Lm = jA
		Ln = qv
		Lo = Bf
		goto bA
	}
	bSg = (base.I32_clz(aHD)^31)*-30 + aHF
	if uint32(bSg) <= uint32(jA) {
		Ll = jz
		Lm = jA
		Ln = qv
		Lo = Bf
		goto bA
	}
	cNz = int32(*(*uint8)(unsafe.Add(a, uint32(aHG))))
	Ll = Bg
	Lm = bSg
	Ln = aHD
	Lo = cNz
	goto bA
md:
	goto ahs
ahj:
	cNA = *(*int32)(unsafe.Add(a, uint32(f)+64))
	jB = jz
	jC = jA
	qw = qv
	qx = cNA
aht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(qx) <= uint32(aH)) {
		*(*int32)(unsafe.Add(a, uint32(f)+64)) = Lh + 5
		Zg = jB
		aHL = jC
		Zh = qw
		goto ahk
	}
	cNB = int32(*(*uint8)(unsafe.Add(a, uint32(d+(qx+32)&e))))
	bSh = *(*int32)(unsafe.Add(a, uint32(f)+56))
	cNC = *(*int32)(unsafe.Add(a, uint32(f)+72))
	cND = *(*int32)(unsafe.Add(a, uint32(f)+76))
	cNE = int32(*(*uint8)(unsafe.Add(a, uint32(d+e&qx))))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = cNB + bSh*cNC + cND*(cNE^-1) + 1
	bSi = bSh & 1073741823
	if 16777215 < uint32(bSi) {
		Bh = jB
		Bi = jC
		Bj = qw
		goto an
	}
	cNF = *(*int32)(unsafe.Add(a, uint32(f)+60))
	bSj = cNF + bSi<<2
	aHH = *(*int32)(unsafe.Add(a, uint32(bSj)))
	*(*int32)(unsafe.Add(a, uint32(bSj))) = qx
	if base.B2i32(aHH == -1)|base.B2i32(aH != qx) != 0 {
		Bh = jB
		Bi = jC
		Bj = qw
		goto an
	}
	aHI = aH - aHH
	if uint32(aHy) < uint32(aHI) {
		Bh = jB
		Bi = jC
		Bj = qw
		goto an
	}
	bSk = d + aHH&e
	Lp = 0
	aHJ = 960
ahu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bSl = Lp + dz
	if uint32(bSd) < uint32(bSl) {
		goto me
	}
	cNG = *(*int32)(unsafe.Add(a, uint32(bSl)))
	cNH = *(*int32)(unsafe.Add(a, uint32(Lp+bSk)))
	if cNG != cNH {
		goto me
	}
	Lp = Lp + 4
	aHJ = aHJ + 540
	goto ahu
an:
	jB = Bh
	jC = Bi
	qw = Bj
	qx = qx + 4
	goto aht
ahv:
	qy = Lp
	aHK = aHJ
ahw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bSm = qy + dz
	if uint32(aHA) <= uint32(bSm) {
		goto mf
	}
	cNI = int32(*(*uint8)(unsafe.Add(a, uint32(qy+bSk))))
	cNJ = int32(*(*uint8)(unsafe.Add(a, uint32(bSm))))
	if cNI != cNJ {
		goto mf
	}
	qy = qy + 1
	aHK = aHK + 135
	goto ahw
me:
	goto ahv
ahx:
	if base.B2i32(uint32(qy) < 4)|base.B2i32(uint32(qy) <= uint32(jB)) != 0 {
		Bh = jB
		Bi = jC
		Bj = qw
		goto an
	}
	bSn = (base.I32_clz(aHI)^31)*-30 + aHK
	if uint32(bSn) <= uint32(jC) {
		Bh = jB
		Bi = jC
		Bj = qw
		goto an
	}
	Bh = qy
	Bi = bSn
	Bj = aHI
	goto an
mf:
	goto ahx
ahl:
	cp = aHm
	Bk = Lh
	bA = bR3
	cq = aHn
	goto ma
l8:
	jD = bA + 15
	goto bz
agT:
	aHN = bSo
	goto agU
agV:
	jD = int32(base.Ui32(int32(158663784))>>(uint(bSs<<2)%32)) & 15
	goto bz
agW:
	jD = int32(base.Ui32(int32(266017486))>>(uint(bSt<<2)%32)) & 15
	goto bz
agX:
	Zi = 1
	Lr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bSw = 2
	Zj = int32(int64(Lq-bSu)+int64(Zi<<(uint(Lr+bSw)%32))) - 16
	aHO = base.I32_clz(Zj) ^ 31 - Zi
	bSx = int32(uint32(Zj)>>(uint(aHO)%32)) & Zi
	bSy = -1
	bSz = aHO - Lr
	aHP = int32(int64(Zj&int32(int64(bSy<<(uint(Lr)%32))^int64(bSy))+bSv)+int64((bSx|bSz<<(uint(Zi)%32)+65534)<<(uint(Lr)%32))) | bSz<<10
	bSA = int32(uint32(Zj-(bSx|bSw)<<(uint(aHO)%32)) >> (uint(Lr) % 32))
	goto agY
agZ:
	bSB = 2
	bSC = cq - bSB
	bSD = 1
	bSE = base.I32_clz(bSC) ^ 31 - bSD
	qz = bSE<<(uint(bSD)%32) + int32(uint32(bSC)>>(uint(bSE)%32)) + bSB
	goto cq
ag0:
	bSF = 22
	goto ag1
ag2:
	bSG = cp - 6
	bSH = 1
	bSI = base.I32_clz(bSG) ^ 31 - bSH
	qA = bSI<<(uint(bSH)%32) + int32(uint32(bSG)>>(uint(bSI)%32)) + 4
	goto dM
ag3:
	bSL = qA << 3 & 64
	goto ag4
ag5:
	Ls = Zk
	goto ag6
ag7:
	bSN = Zk - bA<<2
	if uint32(bSN) < uint32(aHR) {
		goto ahy
	}
	aHS = bSN
ahz:
	if uint32(Ls) < uint32(aHS) {
		goto ahA
	}
	bSO = aHS
ahB:
	Zl = bSO
	goto ag8
ahy:
	aHS = aHR
	goto ahz
ahA:
	bSO = Ls
	goto ahB
ag9:
	bSP = Zl
	goto aha
ahc:
	bRH = Zk
	aGZ = cp<<1 + Y8 + Bk
	ju = ju + 16
	bRI = 0
	goto yD
agv:
	bSR = W + 17
	if uint32(bSR) < uint32(K9) {
		goto ahC
	}
	bSS = K9
ahD:
	qB = Lt
	aHU = aHT
ahE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bSS) <= uint32(qB) {
		W = qB
		A6 = aHU
		goto cP
	}
	c8J = *(*int64)(unsafe.Add(a, uint32(d+qB&e)))
	*(*int32)(unsafe.Add(a, uint32(qq+(base.I32_wrap_i64(int64(uint64(c8J*-2064201331557805312)>>44))+qB&24)&1048575<<2))) = qB
	bST = 4
	qB = qB + bST
	aHU = aHU + bST
	goto ahE
ahC:
	bSS = bSR
	goto ahD
agw:
	bSV = bSU
	goto agx
rm:
	Zm = 64
	goto rn
ro:
	aHZ = Lv
	goto rp
rr:
	bTa = K + aHY
	if uint32(bTa) < uint32(dA) {
		goto ahF
	}
	bTb = dA
ahG:
	if uint32(K) < uint32(dA) {
		goto ahH
	}
	Zn = dA
ahI:
	Lw = *(*int32)(unsafe.Add(a, uint32(f)+84))
	Zo = K & e
	fj = d + Zo
	ceX = *(*int64)(unsafe.Add(a, uint32(fj)))
	Or = *(*int64)(unsafe.Add(a, uint32(f)+56))
	bTc = base.I32_wrap_i64(int64(uint64(ceX*Or) >> 49))
	cNT = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bTd = Lw + bTc<<(uint(cNT)%32)<<2
	cNU = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cNU == 0 {
		goto ahJ
	}
	aH1 = 0
	if K == aH1 {
		goto ahK
	}
	bTf = 1
	bTg = int32(*(*uint8)(unsafe.Add(a, uint32(d+(K-bTf)&e))))
	if K == bTf {
		aH2 = aH1
		Zp = bTg
		goto mg
	}
	cNV = int32(*(*uint8)(unsafe.Add(a, uint32(d+(K-2)&e))))
	aH2 = cNV
	Zp = bTg
mg:
	cNW = int32(*(*uint8)(unsafe.Add(a, uint32(aH2+bS6))))
	cNX = int32(*(*uint8)(unsafe.Add(a, uint32(Zp+D))))
	cNY = int32(*(*uint8)(unsafe.Add(a, uint32(bS7+(cNW|cNX)))))
	bTh = Zp
	aH3 = cNY
ahL:
	Lx = *(*int32)(unsafe.Add(a, uint32(bS5+aH3<<2)))
	bTi = base.I32_wrap_i64(ceX)
	Ly = *(*int32)(unsafe.Add(a, uint32(f)+80))
	bTj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Zq = Lu - K
	Zr = fj + Zq
	aH4 = Zr - 4
	cNZ = *(*int32)(unsafe.Add(a, uint32(f)+72))
	aH5 = 0
	fk = aH5
	bB = aH5
	cR = 1060
	qD = aH5
ahM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cNZ == qD {
		goto mh
	}
	aH6 = *(*int32)(unsafe.Add(a, uint32(c+qD<<2)))
	if uint32(Zn) < uint32(aH6) {
		jF = fk
		jG = bB
		jH = cR
		goto q
	}
	bTk = K - aH6
	if uint32(K) <= uint32(bTk) {
		jF = fk
		jG = bB
		jH = cR
		goto q
	}
	bTl = bB + Zo
	if uint32(e) < uint32(bTl) {
		goto mh
	}
	bTm = bTk & e
	bTn = bTm + bB
	if uint32(e) < uint32(bTn) {
		jF = fk
		jG = bB
		jH = cR
		goto q
	}
	cN0 = int32(*(*uint8)(unsafe.Add(a, uint32(bTl+d))))
	cN1 = int32(*(*uint8)(unsafe.Add(a, uint32(bTn+d))))
	if cN0 != cN1 {
		jF = fk
		jG = bB
		jH = cR
		goto q
	}
	bTo = bTm + d
	Lz = 0
	aH7 = 936
ahN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bTp = Lz + fj
	if uint32(aH4) < uint32(bTp) {
		goto mi
	}
	cN2 = *(*int32)(unsafe.Add(a, uint32(bTp)))
	cN3 = *(*int32)(unsafe.Add(a, uint32(Lz+bTo)))
	if cN2 != cN3 {
		goto mi
	}
	Lz = Lz + 4
	aH7 = aH7 + 540
	goto ahN
ahF:
	bTb = bTa
	goto ahG
ahH:
	Zn = K
	goto ahI
ahJ:
	bTe = 0
	bTh = bTe
	aH3 = bTe
	goto ahL
ahK:
	aH2 = aH1
	Zp = 0
	goto mg
ahO:
	bTu = Ly + bTc<<1
	LA = int32(*(*uint16)(unsafe.Add(a, uint32(bTu))))
	bTv = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bTw = LA - bTv
	if uint32(bTw) <= uint32(LA) {
		goto ahP
	}
	bTx = 0
ahQ:
	bTy = 3
	if uint32(bB) <= uint32(bTy) {
		goto ahR
	}
	bTz = bB
ahS:
	bTA = *(*int32)(unsafe.Add(a, uint32(f)+64))
	Zt = fk
	Zu = bB
	bTB = LA
	Zv = cR
	aH9 = bTz
ahT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bTC = Zo + aH9
	Bp = bTB
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Bp) <= uint32(bTx) {
		goto mj
	}
	Bq = Bp - 1
	bTD = *(*int32)(unsafe.Add(a, uint32(bTd+bTA&Bq<<2)))
	aIa = K - bTD
	if base.B2i32(uint32(e) < uint32(bTC))|base.B2i32(uint32(Zn) < uint32(aIa)) != 0 {
		goto mj
	}
	bTE = bTD & e
	bTF = bTE + aH9
	if uint32(e) < uint32(bTF) {
		Bp = Bq
		goto cr
	}
	cN6 = *(*int32)(unsafe.Add(a, uint32(d+bTC-3)))
	cN7 = *(*int32)(unsafe.Add(a, uint32(bTF+d-3)))
	if cN6 != cN7 {
		Bp = Bq
		goto cr
	}
	aIb = bTE + d
	cN8 = *(*int32)(unsafe.Add(a, uint32(aIb)))
	if cN8 != bTi {
		Bp = Bq
		goto cr
	}
	bTG = 4
	aIc = bTG
	aId = 1500
	Zw = 0
ahU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bTH = Zw + (Zo + (d + 4))
	if uint32(aH4) < uint32(bTH) {
		goto mk
	}
	cN9 = *(*int32)(unsafe.Add(a, uint32(bTH)))
	cOa = *(*int32)(unsafe.Add(a, uint32(Zw+(aIb+bTG))))
	if cN9 != cOa {
		goto mk
	}
	bTI = 4
	aIc = aIc + bTI
	aId = aId + 540
	Zw = Zw + bTI
	goto ahU
mh:
	goto ahO
q:
	fk = jF
	bB = jG
	cR = jH
	qD = qD + 1
	goto ahM
ahV:
	qE = Lz
	Zs = aH7
ahW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bTq = qE + fj
	if uint32(Zr) <= uint32(bTq) {
		goto ml
	}
	cN4 = int32(*(*uint8)(unsafe.Add(a, uint32(qE+bTo))))
	cN5 = int32(*(*uint8)(unsafe.Add(a, uint32(bTq))))
	if cN4 != cN5 {
		goto ml
	}
	qE = qE + 1
	Zs = Zs + 135
	goto ahW
mi:
	goto ahV
ahX:
	bTr = 2
	if (base.B2i32(qE != bTr)|base.B2i32(1 < uint32(qD)))&base.B2i32(uint32(qE) <= uint32(bTr)) != 0 {
		jF = fk
		jG = bB
		jH = cR
		goto q
	}
	bTs = Zs + 39
	if uint32(bTs) <= uint32(cR) {
		jF = fk
		jG = bB
		jH = cR
		goto q
	}
	bTt = 14
	if qD != 0 {
		goto ahY
	}
	aH8 = bTs
ahZ:
	if uint32(aH8) <= uint32(cR) {
		jF = fk
		jG = bB
		jH = cR
		goto q
	}
	jF = aH6
	jG = qE
	jH = aH8
	goto q
ml:
	goto ahX
ahY:
	aH8 = Zs - int32(base.Ui32(int32(117264))>>(uint(qD&bTt)%32))&bTt
	goto ahZ
ahP:
	bTx = bTw
	goto ahQ
ahR:
	bTz = bTy
	goto ahS
ah0:
	Zt = aIa
	Zu = Br
	bTB = Bq
	Zv = bV2
	aH9 = Br
	goto ahT
mm:
	bV2 = (base.I32_clz(aIa)^31)*-30 + aIe
	if uint32(bV2) <= uint32(Zv) {
		Bp = Bq
		goto cr
	}
	goto ah0
mj:
	cOd = LA + 1
	*(*uint16)(unsafe.Add(a, uint32(bTu))) = uint16(cOd)
	*(*int32)(unsafe.Add(a, uint32(bTd+LA&bTA<<2))) = K
	aIf = 0
	if Zv != 1060 {
		Zz = Zt
		ZA = Zu
		ZB = aIf
		ZC = Zv
		goto dO
	}
	bTK = 1060
	Zx = *(*int32)(unsafe.Add(a, uint32(f)+76))
	bTL = *(*int32)(unsafe.Add(a, uint32(Zx)+24))
	bTM = *(*int32)(unsafe.Add(a, uint32(Zx)+20))
	if uint32(bTL) < uint32(int32(uint32(bTM)>>7)) {
		Zz = Zt
		ZA = Zu
		ZB = aIf
		ZC = bTK
		goto dO
	}
	cOe = *(*int32)(unsafe.Add(a, uint32(Lx)+28))
	qF = Zt
	qG = Zu
	qH = aIf
	jI = bTK
	qI = bTL
	Zy = int32(uint32(bTi*506832829)>>17) & 32766
	bTN = bTM
	aIg = 0
ah1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aIg == 2 {
		Zz = qF
		ZA = qG
		ZB = qH
		ZC = jI
		goto dO
	}
	bTO = bTN + 1
	*(*int32)(unsafe.Add(a, uint32(Zx)+20)) = bTO
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(Zy+cOe))))
	if base.B2i32(fl == 0)|base.B2i32(uint32(Zq) < uint32(fl)) != 0 {
		Bs = qF
		Bt = qG
		Bu = qH
		Bv = jI
		Bw = qI
		goto ao
	}
	aIh = *(*int32)(unsafe.Add(a, uint32(Lx)))
	cOf = *(*int32)(unsafe.Add(a, uint32(aIh)+164))
	bTP = fl << 2
	cOg = *(*int32)(unsafe.Add(a, uint32(aIh+bTP)+32))
	cOh = *(*int32)(unsafe.Add(a, uint32(Lx)+24))
	bTQ = int32(*(*uint16)(unsafe.Add(a, uint32(cOh+Zy<<1))))
	aIi = cOf + cOg + bTQ*fl
	bTR = aIi + fl
	bTS = 0
	LB = bTS
	aIj = bTS - bTP
	aIk = -960
	aIl = fl * 6
ah2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bTT = LB + aIi
	if uint32(bTR-4) < uint32(bTT) {
		goto mn
	}
	cOi = *(*int32)(unsafe.Add(a, uint32(bTT)))
	cOj = *(*int32)(unsafe.Add(a, uint32(LB+fj)))
	if cOi != cOj {
		goto mn
	}
	LB = LB + 4
	aIj = aIj + 16
	aIk = aIk - 540
	aIl = aIl - 24
	goto ah2
ah3:
	Br = aIc
	aIe = aId
ah4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bTJ = Br + fj
	if uint32(Zr) <= uint32(bTJ) {
		goto mm
	}
	cOb = int32(*(*uint8)(unsafe.Add(a, uint32(Br+aIb))))
	cOc = int32(*(*uint8)(unsafe.Add(a, uint32(bTJ))))
	if cOb != cOc {
		goto mm
	}
	Br = Br + 1
	aIe = aIe + 135
	goto ah4
mk:
	goto ah3
dO:
	if 32 <= uint32(Zq) {
		goto ah5
	}
	bT5 = Zz
	bT6 = ZA
	bT7 = ZB
	aIu = ZC
ah6:
	if 1061 <= uint32(aIu) {
		goto ah7
	}
	bVN = 1
	aJb = Bo + bVN
	LM = K + bVN
	if uint32(LM) <= uint32(aH0) {
		K = LM
		Bo = aJb
		goto cI
	}
	if uint32(aH0+Zm<<2) < uint32(LM) {
		goto ah8
	}
	bVW = K + 9
	if uint32(bVW) < uint32(Lv) {
		goto ah9
	}
	bVX = Lv
aia:
	BQ = LM
	aJd = aJb
aib:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bVX) <= uint32(BQ) {
		K = BQ
		Bo = aJd
		goto cI
	}
	c8Q = *(*int64)(unsafe.Add(a, uint32(d+BQ&e)))
	bVY = base.I32_wrap_i64(int64(uint64(c8Q*Or) >> 49))
	bVZ = 1
	bV0 = Ly + bVY<<(uint(bVZ)%32)
	bV1 = int32(*(*uint16)(unsafe.Add(a, uint32(bV0))))
	cPo = bV1 + bVZ
	*(*uint16)(unsafe.Add(a, uint32(bV0))) = uint16(cPo)
	cPp = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ZZ = 2
	cPq = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Lw+bV1&cPp<<(uint(ZZ)%32)+bVY<<(uint(cPq)%32)<<(uint(ZZ)%32)))) = BQ
	BQ = BQ + ZZ
	aJd = aJd + ZZ
	goto aib
ao:
	bTX = 1
	qF = Bs
	qG = Bt
	qH = Bu
	jI = Bv
	qI = Bw
	Zy = Zy + bTX
	bTN = bTO
	aIg = aIg + bTX
	goto ah1
aic:
	jJ = LB
	aIm = aIj
	aIn = aIk
	aIo = aIl
aid:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bTU = jJ + aIi
	if uint32(bTR) <= uint32(bTU) {
		goto mo
	}
	cOk = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+fj))))
	cOl = int32(*(*uint8)(unsafe.Add(a, uint32(bTU))))
	if cOk != cOl {
		goto mo
	}
	jJ = jJ + 1
	aIm = aIm + 4
	aIn = aIn - 135
	aIo = aIo - 6
	goto aid
mn:
	goto aic
aie:
	if jJ == 0 {
		Bs = qF
		Bt = qG
		Bu = qH
		Bv = jI
		Bw = qI
		goto ao
	}
	cOm = *(*int32)(unsafe.Add(a, uint32(Lx)+8))
	if uint32(cOm+jJ) <= uint32(fl) {
		Bs = qF
		Bt = qG
		Bu = qH
		Bv = jI
		Bw = qI
		goto ao
	}
	c8L = *(*int64)(unsafe.Add(a, uint32(Lx)+16))
	cOn = int32(*(*uint8)(unsafe.Add(a, uint32(aIh+fl))))
	aIp = int32(int64(bTb+bS4+bTQ) + int64((base.I32_wrap_i64(int64(uint64(c8L)>>(uint(base.I64_extend_i32_u(aIo))%64)))&63-aIm)<<(uint(cOn)%32)))
	if uint32(bTj) < uint32(aIp) {
		Bs = qF
		Bt = qG
		Bu = qH
		Bv = jI
		Bw = qI
		goto ao
	}
	bTV = (base.I32_clz(aIp)^31)*-30 - aIn
	if uint32(bTV) < uint32(jI) {
		Bs = qF
		Bt = qG
		Bu = qH
		Bv = jI
		Bw = qI
		goto ao
	}
	bTW = qI + 1
	*(*int32)(unsafe.Add(a, uint32(Zx)+24)) = bTW
	Bs = aIp
	Bt = jJ
	Bu = fl - jJ
	Bv = bTV
	Bw = bTW
	goto ao
mo:
	goto aie
ah5:
	cOo = *(*int32)(unsafe.Add(a, uint32(f)+96))
	qJ = Zz
	jK = ZA
	qK = ZB
	jL = ZC
	qL = cOo
aif:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(qL) <= uint32(K)) {
		*(*int32)(unsafe.Add(a, uint32(f)+96)) = K + 1
		bT5 = qJ
		bT6 = jK
		bT7 = qK
		aIu = jL
		goto ah6
	}
	cOp = int32(*(*uint8)(unsafe.Add(a, uint32(d+(qL+32)&e))))
	bTY = *(*int32)(unsafe.Add(a, uint32(f)+88))
	cOq = *(*int32)(unsafe.Add(a, uint32(f)+104))
	cOr = *(*int32)(unsafe.Add(a, uint32(f)+108))
	cOs = int32(*(*uint8)(unsafe.Add(a, uint32(d+qL&e))))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = cOp + bTY*cOq + cOr*(cOs^-1) + 1
	bTZ = bTY & 1073741823
	if 16777215 < uint32(bTZ) {
		Bx = qJ
		By = jK
		Bz = qK
		BA = jL
		goto ap
	}
	cOt = *(*int32)(unsafe.Add(a, uint32(f)+92))
	bT0 = cOt + bTZ<<2
	aIq = *(*int32)(unsafe.Add(a, uint32(bT0)))
	*(*int32)(unsafe.Add(a, uint32(bT0))) = qL
	if base.B2i32(aIq == -1)|base.B2i32(K != qL) != 0 {
		Bx = qJ
		By = jK
		Bz = qK
		BA = jL
		goto ap
	}
	aIr = K - aIq
	if uint32(Zn) < uint32(aIr) {
		Bx = qJ
		By = jK
		Bz = qK
		BA = jL
		goto ap
	}
	bT1 = d + aIq&e
	LC = 0
	aIs = 960
aig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT2 = LC + fj
	if uint32(aH4) < uint32(bT2) {
		goto mp
	}
	cOu = *(*int32)(unsafe.Add(a, uint32(bT2)))
	cOv = *(*int32)(unsafe.Add(a, uint32(LC+bT1)))
	if cOu != cOv {
		goto mp
	}
	LC = LC + 4
	aIs = aIs + 540
	goto aig
ap:
	qJ = Bx
	jK = By
	qK = Bz
	jL = BA
	qL = qL + 1
	goto aif
aih:
	qM = LC
	aIt = aIs
aii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT3 = qM + fj
	if uint32(Zr) <= uint32(bT3) {
		goto mq
	}
	cOw = int32(*(*uint8)(unsafe.Add(a, uint32(qM+bT1))))
	cOx = int32(*(*uint8)(unsafe.Add(a, uint32(bT3))))
	if cOw != cOx {
		goto mq
	}
	qM = qM + 1
	aIt = aIt + 135
	goto aii
mp:
	goto aih
aij:
	if base.B2i32(uint32(qM) < 4)|base.B2i32(uint32(qM) <= uint32(jK)) != 0 {
		Bx = qJ
		By = jK
		Bz = qK
		BA = jL
		goto ap
	}
	bT4 = (base.I32_clz(aIr)^31)*-30 + aIt
	if uint32(bT4) <= uint32(jL) {
		Bx = qJ
		By = jK
		Bz = qK
		BA = jL
		goto ap
	}
	Bx = aIr
	By = qM
	Bz = 0
	BA = bT4
	goto ap
mq:
	goto aij
ah7:
	bT8 = bT5
	aIv = bT6
	qN = K
	bT9 = bT7
	bUa = aIu
	aIw = Zq
	aIx = Bo
	aIy = bTh
	bUb = aH3
	aIz = 0
aik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aIA = 1
	bUc = aIv - aIA
	BB = aIw - aIA
	a9 = qN + aIA
	bUd = a9 + aHY
	if uint32(bUd) < uint32(dA) {
		goto ail
	}
	ZD = dA
aim:
	if uint32(bUc) < uint32(BB) {
		goto ain
	}
	bUe = BB
aio:
	cOy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cOy < 5 {
		goto aip
	}
	bUf = 0
aiq:
	aIB = a9 & e
	dB = d + aIB
	ceY = *(*int64)(unsafe.Add(a, uint32(dB)))
	bUg = base.I32_wrap_i64(int64(uint64(ceY*Or) >> 49))
	cOz = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bUh = Lw + bUg<<(uint(cOz)%32)<<2
	if uint32(a9) < uint32(dA) {
		goto air
	}
	ZE = dA
ais:
	cOA = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if cOA != 0 {
		goto ait
	}
	bUj = aIy
	aIC = bUb
aiu:
	LD = *(*int32)(unsafe.Add(a, uint32(bS5+aIC<<2)))
	bUk = base.I32_wrap_i64(ceY)
	aID = BB + dB
	bUl = aID - 4
	cOE = *(*int32)(unsafe.Add(a, uint32(f)+72))
	aIE = 0
	fm = aIE
	fn = aIE
	cS = 1060
	qO = aIE
	cr = bUf
aiv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if qO == cOE {
		goto mr
	}
	aIF = *(*int32)(unsafe.Add(a, uint32(c+qO<<2)))
	if uint32(ZE) < uint32(aIF) {
		jN = fm
		jO = fn
		jP = cS
		jQ = cr
		goto r
	}
	bUm = a9 - aIF
	if uint32(a9) <= uint32(bUm) {
		jN = fm
		jO = fn
		jP = cS
		jQ = cr
		goto r
	}
	bUn = aIB + cr
	if uint32(e) < uint32(bUn) {
		goto mr
	}
	bUo = bUm & e
	bUp = bUo + cr
	if uint32(e) < uint32(bUp) {
		jN = fm
		jO = fn
		jP = cS
		jQ = cr
		goto r
	}
	cOF = int32(*(*uint8)(unsafe.Add(a, uint32(bUn+d))))
	cOG = int32(*(*uint8)(unsafe.Add(a, uint32(bUp+d))))
	if cOF != cOG {
		jN = fm
		jO = fn
		jP = cS
		jQ = cr
		goto r
	}
	bUq = bUo + d
	LE = 0
	aIG = 936
aiw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUr = LE + dB
	if uint32(bUl) < uint32(bUr) {
		goto ms
	}
	cOH = *(*int32)(unsafe.Add(a, uint32(bUr)))
	cOI = *(*int32)(unsafe.Add(a, uint32(LE+bUq)))
	if cOH != cOI {
		goto ms
	}
	LE = LE + 4
	aIG = aIG + 540
	goto aiw
ail:
	ZD = bUd
	goto aim
ain:
	bUe = bUc
	goto aio
aip:
	bUf = bUe
	goto aiq
air:
	ZE = a9
	goto ais
ait:
	cOB = int32(*(*uint8)(unsafe.Add(a, uint32(aIy+bS6))))
	bUi = int32(*(*uint8)(unsafe.Add(a, uint32(d+qN&e))))
	cOC = int32(*(*uint8)(unsafe.Add(a, uint32(D+bUi))))
	cOD = int32(*(*uint8)(unsafe.Add(a, uint32(bS7+(cOB|cOC)))))
	bUj = bUi
	aIC = cOD
	goto aiu
aix:
	bUw = Ly + bUg<<1
	LF = int32(*(*uint16)(unsafe.Add(a, uint32(bUw))))
	bUx = LF - bTv
	if uint32(bUx) <= uint32(LF) {
		goto aiy
	}
	bUy = 0
aiz:
	bUz = 3
	if uint32(cr) <= uint32(bUz) {
		goto aiA
	}
	bUA = cr
aiB:
	bUB = dB + 4
	bUC = bUB + aIw
	bUD = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ZG = fm
	ZH = fn
	ZI = cS
	bUE = LF
	aII = bUA
aiC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUF = aIB + aII
	BC = bUE
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(BC) <= uint32(bUy) {
		goto mt
	}
	BD = BC - 1
	bUG = *(*int32)(unsafe.Add(a, uint32(bUh+bUD&BD<<2)))
	aIJ = a9 - bUG
	if base.B2i32(uint32(e) < uint32(bUF))|base.B2i32(uint32(ZE) < uint32(aIJ)) != 0 {
		goto mt
	}
	bUH = bUG & e
	bUI = bUH + aII
	if uint32(e) < uint32(bUI) {
		BC = BD
		goto cs
	}
	cOL = *(*int32)(unsafe.Add(a, uint32(d+bUF-3)))
	cOM = *(*int32)(unsafe.Add(a, uint32(bUI+d-3)))
	if cOL != cOM {
		BC = BD
		goto cs
	}
	aIK = bUH + d
	cON = *(*int32)(unsafe.Add(a, uint32(aIK)))
	if cON != bUk {
		BC = BD
		goto cs
	}
	bUJ = 4
	aIL = bUJ
	aIM = 1500
	ZJ = 0
aiD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUK = ZJ + bUB
	if uint32(bUC-9) < uint32(bUK) {
		goto mu
	}
	cOO = *(*int32)(unsafe.Add(a, uint32(bUK)))
	cOP = *(*int32)(unsafe.Add(a, uint32(ZJ+(aIK+bUJ))))
	if cOO != cOP {
		goto mu
	}
	bUL = 4
	aIL = aIL + bUL
	aIM = aIM + 540
	ZJ = ZJ + bUL
	goto aiD
mr:
	goto aix
r:
	fm = jN
	fn = jO
	cS = jP
	qO = qO + 1
	cr = jQ
	goto aiv
aiE:
	jM = LE
	ZF = aIG
aiF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUs = jM + dB
	if uint32(aID) <= uint32(bUs) {
		goto mv
	}
	cOJ = int32(*(*uint8)(unsafe.Add(a, uint32(jM+bUq))))
	cOK = int32(*(*uint8)(unsafe.Add(a, uint32(bUs))))
	if cOJ != cOK {
		goto mv
	}
	jM = jM + 1
	ZF = ZF + 135
	goto aiF
ms:
	goto aiE
aiG:
	bUt = 2
	if (base.B2i32(jM != bUt)|base.B2i32(1 < uint32(qO)))&base.B2i32(uint32(jM) <= uint32(bUt)) != 0 {
		jN = fm
		jO = fn
		jP = cS
		jQ = cr
		goto r
	}
	bUu = ZF + 39
	if uint32(bUu) <= uint32(cS) {
		jN = fm
		jO = fn
		jP = cS
		jQ = cr
		goto r
	}
	bUv = 14
	if qO != 0 {
		goto aiH
	}
	aIH = bUu
aiI:
	if uint32(aIH) <= uint32(cS) {
		jN = fm
		jO = fn
		jP = cS
		jQ = cr
		goto r
	}
	jN = jM
	jO = aIF
	jP = aIH
	jQ = jM
	goto r
mv:
	goto aiG
aiH:
	aIH = ZF - int32(base.Ui32(int32(117264))>>(uint(qO&bUv)%32))&bUv
	goto aiI
aiy:
	bUy = bUx
	goto aiz
aiA:
	bUA = bUz
	goto aiB
aiJ:
	ZG = BE
	ZH = aIJ
	ZI = bVM
	bUE = BD
	aII = BE
	goto aiC
mw:
	bVM = (base.I32_clz(aIJ)^31)*-30 + aIN
	if uint32(bVM) <= uint32(ZI) {
		BC = BD
		goto cs
	}
	goto aiJ
mt:
	cOS = LF + 1
	*(*uint16)(unsafe.Add(a, uint32(bUw))) = uint16(cOS)
	*(*int32)(unsafe.Add(a, uint32(bUh+LF&bUD<<2))) = a9
	aIO = 0
	if ZI != 1060 {
		ZM = ZG
		ZN = ZH
		ZO = ZI
		ZP = aIO
		goto dP
	}
	bUN = 1060
	ZK = *(*int32)(unsafe.Add(a, uint32(f)+76))
	bUO = *(*int32)(unsafe.Add(a, uint32(ZK)+24))
	bUP = *(*int32)(unsafe.Add(a, uint32(ZK)+20))
	if uint32(bUO) < uint32(int32(uint32(bUP)>>7)) {
		ZM = ZG
		ZN = ZH
		ZO = bUN
		ZP = aIO
		goto dP
	}
	cOT = *(*int32)(unsafe.Add(a, uint32(LD)+28))
	qP = ZG
	qQ = ZH
	jR = bUN
	qR = aIO
	bUQ = bUP
	aIP = 0
	qS = bUO
	ZL = int32(uint32(bUk*506832829)>>17) & 32766
aiK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aIP == 2 {
		ZM = qP
		ZN = qQ
		ZO = jR
		ZP = qR
		goto dP
	}
	bUR = bUQ + 1
	*(*int32)(unsafe.Add(a, uint32(ZK)+20)) = bUR
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ZL+cOT))))
	if base.B2i32(fo == 0)|base.B2i32(uint32(BB) < uint32(fo)) != 0 {
		BF = qP
		BG = qQ
		BH = jR
		BI = qR
		BJ = qS
		goto aq
	}
	aIQ = *(*int32)(unsafe.Add(a, uint32(LD)))
	cOU = *(*int32)(unsafe.Add(a, uint32(aIQ)+164))
	bUS = fo << 2
	cOV = *(*int32)(unsafe.Add(a, uint32(aIQ+bUS)+32))
	cOW = *(*int32)(unsafe.Add(a, uint32(LD)+24))
	bUT = int32(*(*uint16)(unsafe.Add(a, uint32(cOW+ZL<<1))))
	aIR = cOU + cOV + bUT*fo
	bUU = aIR + fo
	bUV = 0
	LG = bUV
	aIS = bUV - bUS
	aIT = -960
	aIU = fo * 6
aiL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUW = LG + aIR
	if uint32(bUU-4) < uint32(bUW) {
		goto mx
	}
	cOX = *(*int32)(unsafe.Add(a, uint32(bUW)))
	cOY = *(*int32)(unsafe.Add(a, uint32(LG+dB)))
	if cOX != cOY {
		goto mx
	}
	LG = LG + 4
	aIS = aIS + 16
	aIT = aIT - 540
	aIU = aIU - 24
	goto aiL
aiM:
	BE = aIL
	aIN = aIM
aiN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUM = BE + dB
	if uint32(bUC-5) <= uint32(bUM) {
		goto mw
	}
	cOQ = int32(*(*uint8)(unsafe.Add(a, uint32(BE+aIK))))
	cOR = int32(*(*uint8)(unsafe.Add(a, uint32(bUM))))
	if cOQ != cOR {
		goto mw
	}
	BE = BE + 1
	aIN = aIN + 135
	goto aiN
mu:
	goto aiM
dP:
	if 32 <= uint32(BB) {
		goto aiO
	}
	ZQ = ZM
	ZR = ZN
	aI3 = ZO
	ZS = ZP
aiP:
	if uint32(aI3) < uint32(bUa+175) {
		goto aiQ
	}
	aI4 = aIx + 1
	if 2 < uint32(aIz) {
		qX = ZQ
		av = ZR
		LI = a9
		ZT = ZS
		cs = aI4
		ZU = ZD
		goto my
	}
	if uint32(qN+9) < uint32(Lu) {
		bT8 = ZR
		aIv = ZQ
		qN = a9
		bT9 = ZS
		bUa = aI3
		aIw = BB
		aIx = aI4
		aIy = bUj
		bUb = aIC
		aIz = aIz + 1
		goto aik
	}
	qX = ZQ
	av = ZR
	LI = a9
	ZT = ZS
	cs = aI4
	ZU = ZD
my:
	cPd = base.B2i32(uint32(ZU+aHX) < uint32(av))
	if uint32(ZU+aHX) < uint32(av) {
		goto mz
	}
	bVa = *(*int32)(unsafe.Add(a, uint32(c)))
	if av == bVa {
		qZ = 0
		goto ct
	}
	bVb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bVb == av {
		dC = 1
		goto bB
	}
	bVc = av + 3
	bVd = bVc - bVa
	if uint32(bVd) <= 6 {
		goto aiR
	}
	bVe = bVc - bVb
	if uint32(bVe) <= 6 {
		goto aiS
	}
	cPe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cPe == av {
		dC = 2
		goto bB
	}
	cPf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if av != cPf {
		goto mz
	}
	dC = 3
bB:
	if base.B2i32(dC == 0)|cPd != 0 {
		qZ = dC
		goto ct
	}
	c8N = *(*int64)(unsafe.Add(a, uint32(c)+4))
	qY = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = qY
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c8N
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	bVf = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if bVf < 5 {
		qZ = dC
		goto ct
	}
	bVg = 3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = av + bVg
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av - bVg
	bVh = 2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av + bVh
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av - bVh
	bVi = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = av + bVi
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av - bVi
	if uint32(bVf) < 11 {
		qZ = dC
		goto ct
	}
	bVj = 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = qY + bVj
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = qY - bVj
	bVk = 2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = qY + bVk
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qY - bVk
	bVl = 1
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = qY + bVl
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = qY - bVl
	qZ = dC
ct:
	*(*int32)(unsafe.Add(a, uint32(jE))) = cs
	*(*int32)(unsafe.Add(a, uint32(jE)+4)) = qX | ZT<<25
	bVm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bVn = bVm + 16
	if uint32(bVn) <= uint32(qZ) {
		goto aiT
	}
	aI6 = qZ
	bVs = 0
aiU:
	*(*int32)(unsafe.Add(a, uint32(jE)+8)) = bVs
	*(*uint16)(unsafe.Add(a, uint32(jE)+14)) = uint16(aI6)
	BO = qX + ZT
	cPg = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cPg + cs
	if uint32(cs) <= 5 {
		q0 = cs
		goto cu
	}
	if uint32(cs) <= 129 {
		goto aiV
	}
	if uint32(cs) <= 2113 {
		q0 = base.I32_clz(cs-66) ^ 31 + 10
		goto cu
	}
	if uint32(cs) < 6210 {
		q0 = 21
		goto cu
	}
	if uint32(cs) < 22594 {
		goto aiW
	}
	bVx = 23
aiX:
	q0 = bVx
cu:
	if uint32(BO) <= 9 {
		q1 = BO - 2
		goto dQ
	}
	if uint32(BO) <= 133 {
		goto aiY
	}
	if 2117 < uint32(BO) {
		q1 = 23
		goto dQ
	}
	q1 = base.I32_clz(BO-70) ^ 31 + 12
dQ:
	if aI6&1023|base.B2i32(7 < uint32(q0&65535))|base.B2i32(15 < uint32(q1&65535)) == 0 {
		goto aiZ
	}
	bVB = 65528
	aI7 = 3
	bVC = int32(uint32(q0&bVB)>>(uint(aI7)%32))*aI7 + int32(uint32(q1&bVB)>>(uint(aI7)%32))
	bVD = bVC<<6 + int32(base.Ui32(int32(5377344))>>(uint(bVC<<1)%32))&192 - -64
ai0:
	cPh = bVD | (q1&7 | q0<<3&56)
	*(*uint16)(unsafe.Add(a, uint32(jE)+12)) = uint16(cPh)
	ZX = qX + LI
	if uint32(ZX) < uint32(aHZ) {
		goto ai1
	}
	LK = aHZ
ai2:
	bVE = 2
	aI8 = LI + bVE
	if uint32(av) < uint32(int32(uint32(qX)>>(uint(bVE)%32))) {
		goto ai3
	}
	ZY = aI8
ai4:
	if uint32(LK) < uint32(ZY) {
		goto ai5
	}
	bVH = LK
ai6:
	LL = ZY
ai7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bVH == LL {
		goto ai8
	}
	c8O = *(*int64)(unsafe.Add(a, uint32(d+LL&e)))
	bVI = base.I32_wrap_i64(int64(uint64(c8O*Or) >> 49))
	aJa = 1
	bVJ = Ly + bVI<<(uint(aJa)%32)
	bVK = int32(*(*uint16)(unsafe.Add(a, uint32(bVJ))))
	cPi = bVK + aJa
	*(*uint16)(unsafe.Add(a, uint32(bVJ))) = uint16(cPi)
	cPj = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bVL = 2
	cPk = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Lw+bVK&cPj<<(uint(bVL)%32)+bVI<<(uint(cPk)%32)<<(uint(bVL)%32)))) = LL
	LL = LL + aJa
	goto ai7
aq:
	bU0 = 1
	qP = BF
	qQ = BG
	jR = BH
	qR = BI
	bUQ = bUR
	aIP = aIP + bU0
	qS = BJ
	ZL = ZL + bU0
	goto aiK
ai9:
	jS = LG
	aIV = aIS
	aIW = aIT
	aIX = aIU
aja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bUX = jS + aIR
	if uint32(bUU) <= uint32(bUX) {
		goto mA
	}
	cOZ = int32(*(*uint8)(unsafe.Add(a, uint32(jS+dB))))
	cO0 = int32(*(*uint8)(unsafe.Add(a, uint32(bUX))))
	if cOZ != cO0 {
		goto mA
	}
	jS = jS + 1
	aIV = aIV + 4
	aIW = aIW - 135
	aIX = aIX - 6
	goto aja
mx:
	goto ai9
ajb:
	if jS == 0 {
		BF = qP
		BG = qQ
		BH = jR
		BI = qR
		BJ = qS
		goto aq
	}
	cO1 = *(*int32)(unsafe.Add(a, uint32(LD)+8))
	if uint32(cO1+jS) <= uint32(fo) {
		BF = qP
		BG = qQ
		BH = jR
		BI = qR
		BJ = qS
		goto aq
	}
	c8M = *(*int64)(unsafe.Add(a, uint32(LD)+16))
	cO2 = int32(*(*uint8)(unsafe.Add(a, uint32(aIQ+fo))))
	aIY = int32(int64(ZD+bS4+bUT) + int64((base.I32_wrap_i64(int64(uint64(c8M)>>(uint(base.I64_extend_i32_u(aIX))%64)))&63-aIV)<<(uint(cO2)%32)))
	if uint32(bTj) < uint32(aIY) {
		BF = qP
		BG = qQ
		BH = jR
		BI = qR
		BJ = qS
		goto aq
	}
	bUY = (base.I32_clz(aIY)^31)*-30 - aIW
	if uint32(bUY) < uint32(jR) {
		BF = qP
		BG = qQ
		BH = jR
		BI = qR
		BJ = qS
		goto aq
	}
	bUZ = qS + 1
	*(*int32)(unsafe.Add(a, uint32(ZK)+24)) = bUZ
	BF = jS
	BG = aIY
	BH = bUY
	BI = fo - jS
	BJ = bUZ
	goto aq
mA:
	goto ajb
aiO:
	cO3 = *(*int32)(unsafe.Add(a, uint32(f)+96))
	jT = ZM
	qT = ZN
	jU = ZO
	qU = ZP
	qV = cO3
ajc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(qV) <= uint32(a9)) {
		*(*int32)(unsafe.Add(a, uint32(f)+96)) = qN + 2
		ZQ = jT
		ZR = qT
		aI3 = jU
		ZS = qU
		goto aiP
	}
	cO4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(qV+32)&e))))
	bU1 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	cO5 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	cO6 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	cO7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+qV&e))))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = cO4 + bU1*cO5 + cO6*(cO7^-1) + 1
	bU2 = bU1 & 1073741823
	if 16777215 < uint32(bU2) {
		BK = jT
		BL = qT
		BM = jU
		BN = qU
		goto ar
	}
	cO8 = *(*int32)(unsafe.Add(a, uint32(f)+92))
	bU3 = cO8 + bU2<<2
	aIZ = *(*int32)(unsafe.Add(a, uint32(bU3)))
	*(*int32)(unsafe.Add(a, uint32(bU3))) = qV
	if base.B2i32(aIZ == -1)|base.B2i32(a9 != qV) != 0 {
		BK = jT
		BL = qT
		BM = jU
		BN = qU
		goto ar
	}
	aI0 = a9 - aIZ
	if uint32(ZE) < uint32(aI0) {
		BK = jT
		BL = qT
		BM = jU
		BN = qU
		goto ar
	}
	bU4 = d + aIZ&e
	LH = 0
	aI1 = 960
ajd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU5 = LH + dB
	if uint32(bUl) < uint32(bU5) {
		goto mB
	}
	cO9 = *(*int32)(unsafe.Add(a, uint32(bU5)))
	cPa = *(*int32)(unsafe.Add(a, uint32(LH+bU4)))
	if cO9 != cPa {
		goto mB
	}
	LH = LH + 4
	aI1 = aI1 + 540
	goto ajd
ar:
	jT = BK
	qT = BL
	jU = BM
	qU = BN
	qV = qV + 1
	goto ajc
aje:
	qW = LH
	aI2 = aI1
ajf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU6 = qW + dB
	if uint32(aID) <= uint32(bU6) {
		goto mC
	}
	cPb = int32(*(*uint8)(unsafe.Add(a, uint32(qW+bU4))))
	cPc = int32(*(*uint8)(unsafe.Add(a, uint32(bU6))))
	if cPb != cPc {
		goto mC
	}
	qW = qW + 1
	aI2 = aI2 + 135
	goto ajf
mB:
	goto aje
ajg:
	if base.B2i32(uint32(qW) < 4)|base.B2i32(uint32(qW) <= uint32(jT)) != 0 {
		BK = jT
		BL = qT
		BM = jU
		BN = qU
		goto ar
	}
	bU7 = (base.I32_clz(aI0)^31)*-30 + aI2
	if uint32(bU7) <= uint32(jU) {
		BK = jT
		BL = qT
		BM = jU
		BN = qU
		goto ar
	}
	BK = qW
	BL = aI0
	BM = bU7
	BN = 0
	goto ar
mC:
	goto ajg
aiQ:
	bU8 = qN + aHY
	if uint32(bU8) < uint32(dA) {
		goto ajh
	}
	bU9 = dA
aji:
	qX = aIv
	av = bT8
	LI = qN
	ZT = bT9
	cs = aIx
	ZU = bU9
	goto my
ajh:
	bU9 = bU8
	goto aji
mz:
	dC = av + 15
	goto bB
aiR:
	dC = int32(base.Ui32(int32(158663784))>>(uint(bVd<<2)%32)) & 15
	goto bB
aiS:
	dC = int32(base.Ui32(int32(266017486))>>(uint(bVe<<2)%32)) & 15
	goto bB
aiT:
	ZV = 1
	LJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bVo = 2
	ZW = int32(int64(qZ-bVm)+int64(ZV<<(uint(LJ+bVo)%32))) - 16
	aI5 = base.I32_clz(ZW) ^ 31 - ZV
	bVp = int32(uint32(ZW)>>(uint(aI5)%32)) & ZV
	bVq = -1
	bVr = aI5 - LJ
	aI6 = int32(int64(ZW&int32(int64(bVq<<(uint(LJ)%32))^int64(bVq))+bVn)+int64((bVp|bVr<<(uint(ZV)%32)+65534)<<(uint(LJ)%32))) | bVr<<10
	bVs = int32(uint32(ZW-(bVp|bVo)<<(uint(aI5)%32)) >> (uint(LJ) % 32))
	goto aiU
aiV:
	bVt = 2
	bVu = cs - bVt
	bVv = 1
	bVw = base.I32_clz(bVu) ^ 31 - bVv
	q0 = bVw<<(uint(bVv)%32) + int32(uint32(bVu)>>(uint(bVw)%32)) + bVt
	goto cu
aiW:
	bVx = 22
	goto aiX
aiY:
	bVy = BO - 6
	bVz = 1
	bVA = base.I32_clz(bVy) ^ 31 - bVz
	q1 = bVA<<(uint(bVz)%32) + int32(uint32(bVy)>>(uint(bVA)%32)) + 4
	goto dQ
aiZ:
	bVD = q1 << 3 & 64
	goto ai0
ai1:
	LK = ZX
	goto ai2
ai3:
	bVF = ZX - av<<2
	if uint32(bVF) < uint32(aI8) {
		goto ajj
	}
	aI9 = bVF
ajk:
	if uint32(LK) < uint32(aI9) {
		goto ajl
	}
	bVG = aI9
ajm:
	ZY = bVG
	goto ai4
ajj:
	aI9 = aI8
	goto ajk
ajl:
	bVG = LK
	goto ajm
ai5:
	bVH = ZY
	goto ai6
ai8:
	bS8 = ZX
	aH0 = qX<<1 + Zm + LI
	bS9 = 0
	jE = jE + 16
	goto rq
ah8:
	bVO = K + 17
	if uint32(bVO) < uint32(Lv) {
		goto ajn
	}
	bVP = Lv
ajo:
	BP = LM
	aJc = aJb
ajp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bVP) <= uint32(BP) {
		K = BP
		Bo = aJc
		goto cI
	}
	c8P = *(*int64)(unsafe.Add(a, uint32(d+BP&e)))
	bVQ = base.I32_wrap_i64(int64(uint64(c8P*Or) >> 49))
	bVR = 1
	bVS = Ly + bVQ<<(uint(bVR)%32)
	bVT = int32(*(*uint16)(unsafe.Add(a, uint32(bVS))))
	cPl = bVT + bVR
	*(*uint16)(unsafe.Add(a, uint32(bVS))) = uint16(cPl)
	cPm = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bVU = 2
	cPn = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(Lw+bVT&cPm<<(uint(bVU)%32)+bVQ<<(uint(cPn)%32)<<(uint(bVU)%32)))) = BP
	bVV = 4
	BP = BP + bVV
	aJc = aJc + bVV
	goto ajp
ajn:
	bVP = bVO
	goto ajo
ah9:
	bVX = bVW
	goto aia
bJ:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+872))
	if cT != 0 {
		goto ajq
	}
ajr:
	if l1|base.B2i32(ceZ != ce0) == 0 {
		goto ajs
	}
	m.StepsLeft = b - 1
	h = Fn1719(m, l0, X<<1+503)
	a = m.M
	b = m.StepsLeft
	cPD = m.ExcPending
	if cPD != 0 {
		goto a
	}
	cPE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+978)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cPE
	cPF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+976)))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cPF)
	cPG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+977)))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(cPG)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+860))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+864))
	cPH = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	aJh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+981)))
	aJi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+980)))
	aST = *(*int64)(unsafe.Add(a, uint32(l0)+880))
	aJj = base.I32_wrap_i64(aST)
	bWf = 1
	if 3221225472 <= uint64(aST) {
		goto ajt
	}
	ay = aJj
aju:
	base.MemoryCopy(m, k+16, l0, int32(800))
	BS = l0 + 896
	BT = l0 + 960
	if X == 0 {
		goto ajv
	}
	if 3 <= uint32(X) {
		goto ajw
	}
ajx:
	c8T = *(*int64)(unsafe.Add(a, uint32(BT)+8))
	*(*int64)(unsafe.Add(a, uint32(BS)+8)) = c8T
	c8U = *(*int64)(unsafe.Add(a, uint32(BT)))
	*(*int64)(unsafe.Add(a, uint32(BS))) = c8U
	Z4 = k + 12
	cPL = 0
	cPM = m.G0
	jW = cPM - 32
	m.G0 = jW
	aJr = *(*int32)(unsafe.Add(a, uint32(Z4)))
	bWl = 1
	aJs = aJr + bWl
	*(*int32)(unsafe.Add(a, uint32(Z4))) = aJs
	BU = 3
	bWm = h + int32(uint32(aJr)>>(uint(BU)%32))
	c8V = int64(*(*uint8)(unsafe.Add(a, uint32(bWm))))
	*(*int64)(unsafe.Add(a, uint32(bWm))) = c8V
	bWn = 8
	m.StepsLeft = b - 1
	Fn1685(m, X, jW+24, jW+20, jW+bWn)
	a = m.M
	b = m.StepsLeft
	bWo = h + int32(uint32(aJs)>>(uint(BU)%32))
	c8W = int64(*(*uint8)(unsafe.Add(a, uint32(bWo))))
	c8X = *(*int64)(unsafe.Add(a, uint32(jW)+8))
	aJt = 7
	*(*int64)(unsafe.Add(a, uint32(bWo))) = c8W | c8X<<(uint(base.I64_extend_i32_u(aJs&aJt))%64)
	aJu = aJr + BU
	bWp = h + int32(uint32(aJu)>>(uint(BU)%32))
	c8Y = int64(*(*uint8)(unsafe.Add(a, uint32(bWp))))
	c8Z = *(*int64)(unsafe.Add(a, uint32(jW)+24))
	*(*int64)(unsafe.Add(a, uint32(bWp))) = c8Y | c8Z<<(uint(base.I64_extend_i32_u(aJu&aJt))%64)
	cPN = *(*int32)(unsafe.Add(a, uint32(jW)+20))
	aJv = cPN + aJu
	bWq = h + int32(uint32(aJv)>>(uint(BU)%32))
	c80 = int64(*(*uint8)(unsafe.Add(a, uint32(bWq))))
	*(*int64)(unsafe.Add(a, uint32(bWq))) = c80 | int64(1)<<(uint(base.I64_extend_i32_u(aJv&aJt))%64)
	bWr = aJv + bWn
	bWs = h + int32(uint32(bWr)>>(uint(BU)%32))
	*(*uint8)(unsafe.Add(a, uint32(bWs))) = uint8(cPL)
	bWt = bWr & -8
	bWu = e + bWl
	Z5 = ay & e
	if uint32(bWu) < uint32(Z5+X) {
		goto ajy
	}
	bWv = Z5
	Z7 = X
	Z8 = bWt
ajz:
	if Z7 != 0 {
		goto ajA
	}
ajB:
	bWw = 3
	Z9 = Z8 + Z7<<(uint(bWw)%32)
	*(*int32)(unsafe.Add(a, uint32(Z4))) = Z9
	bWx = h + int32(uint32(Z9)>>(uint(bWw)%32))
	cPO = 0
	*(*uint8)(unsafe.Add(a, uint32(bWx))) = uint8(cPO)
	if l1 != 0 {
		goto ajC
	}
ajD:
	m.G0 = jW + 32
dR:
	ceD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ceE = int32(uint32(ceD) >> 3)
	c5z = int32(*(*uint8)(unsafe.Add(a, uint32(h+ceE))))
	c5A = ceD & 7
	*(*uint8)(unsafe.Add(a, uint32(l0)+978)) = uint8(c5A)
	*(*uint16)(unsafe.Add(a, uint32(l0)+976)) = uint16(c5z)
	dbg = *(*int64)(unsafe.Add(a, uint32(l0)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+880)) = dbg
	dbh = *(*int64)(unsafe.Add(a, uint32(l0)+888))
	m.StepsLeft = b - 1
	c5B = Fn1722(m, dbh)
	a = m.M
	b = m.StepsLeft
	ce4 = *(*int64)(unsafe.Add(a, uint32(l0)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+888)) = ce4
	m.StepsLeft = b - 1
	c5C = Fn1722(m, ce4)
	a = m.M
	b = m.StepsLeft
	if uint32(c5C) < uint32(c5B) {
		goto ajE
	}
ajF:
	aSZ = *(*int64)(unsafe.Add(a, uint32(l0)+880))
	if aSZ == 0 {
		goto mD
	}
	ceF = base.I32_wrap_i64(aSZ)
	c5D = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ceF-1)&e))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+980)) = uint8(c5D)
	if aSZ == 1 {
		goto mD
	}
	c5E = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ceF-2)&e))))
	*(*uint8)(unsafe.Add(a, uint32(l0)+981)) = uint8(c5E)
mD:
	dbi = *(*int64)(unsafe.Add(a, uint32(BS)))
	*(*int64)(unsafe.Add(a, uint32(BT))) = dbi
	dbj = *(*int64)(unsafe.Add(a, uint32(BS)+8))
	*(*int64)(unsafe.Add(a, uint32(BT)+8)) = dbj
	*(*int64)(unsafe.Add(a, uint32(l0)+864)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	*(*int32)(unsafe.Add(a, uint32(l3))) = ceE
	rA = k
	goto t
rs:
	cPt = *(*int32)(unsafe.Add(a, uint32(l0)+864))
	cPu = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	bV3 = base.B2i32(12286 < uint32(cPt+cPu))
	goto rt
ru:
	aJf = bV5
	goto rv
rw:
	bV6 = 23
	goto rx
ry:
	*(*int32)(unsafe.Add(a, uint32(afC))) = 0
	goto rz
ajq:
	bV9 = *(*int32)(unsafe.Add(a, uint32(l0)+864))
	*(*int32)(unsafe.Add(a, uint32(l0)+864)) = bV9 + 1
	cPz = *(*int32)(unsafe.Add(a, uint32(l0)+860))
	Z0 = cPz + bV9<<4
	cPA = 16
	*(*uint16)(unsafe.Add(a, uint32(Z0)+14)) = uint16(cPA)
	*(*int64)(unsafe.Add(a, uint32(Z0)+4)) = 134217728
	*(*int32)(unsafe.Add(a, uint32(Z0))) = cT
	*(*int32)(unsafe.Add(a, uint32(l0)+872)) = 0
	cPB = *(*int32)(unsafe.Add(a, uint32(l0)+868))
	*(*int32)(unsafe.Add(a, uint32(l0)+868)) = cPB + cT
	if uint32(cT) <= 5 {
		BR = cT
		goto cv
	}
	if uint32(cT) <= 129 {
		goto ajG
	}
	if uint32(cT) <= 2113 {
		BR = 41 - base.I32_clz(cT-66)
		goto cv
	}
	if uint32(cT) < 6210 {
		BR = 21
		goto cv
	}
	if uint32(cT) < 22594 {
		goto ajH
	}
	bWd = 23
ajI:
	BR = bWd
cv:
	aJg = 3
	bWe = int32(uint32(BR&65528)>>(uint(aJg)%32)) * aJg
	cPC = bWe<<6 + int32(base.Ui32(int32(5377344))>>(uint(bWe<<1)%32))&192 | BR<<(uint(aJg)%32)&56 + 66
	*(*uint16)(unsafe.Add(a, uint32(Z0)+12)) = uint16(cPC)
	goto ajr
ajG:
	bWa = 2
	bWb = cT - bWa
	bWc = 30 - base.I32_clz(bWb)
	BR = bWc<<1 + int32(uint32(bWb)>>(uint(bWc)%32)) + bWa
	goto cv
ajH:
	bWd = 22
	goto ajI
ajs:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	rA = k
	goto t
ajt:
	ay = aJj<<(uint(bWf)%32)>>(uint(bWf)%32)&-1073741824 | aJj&1073741823 ^ -2147483648
	goto aju
ajv:
	aJk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bWg = h + int32(uint32(aJk)>>3)
	c8S = int64(*(*uint8)(unsafe.Add(a, uint32(bWg))))
	*(*int64)(unsafe.Add(a, uint32(bWg))) = c8S | int64(3)<<(uint(base.I64_extend_i32_u(aJk&7))%64)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = (aJk + 9) & -8
	goto dR
dS:
	cPQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cPR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cPS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+12)))
	bWD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bWD <= 2 {
		goto ajJ
	}
	if bWD == 3 {
		goto ajK
	}
	aJ5 = k + 816
	aSW = 0
	*(*int64)(unsafe.Add(a, uint32(aJ5)+16)) = aSW
	*(*int64)(unsafe.Add(a, uint32(aJ5)+8)) = aSW
	*(*int64)(unsafe.Add(a, uint32(aJ5))) = aSW
	aaJ = k + 840
	aSX = 0
	*(*int64)(unsafe.Add(a, uint32(aaJ)+16)) = aSX
	*(*int64)(unsafe.Add(a, uint32(aaJ)+8)) = aSX
	*(*int64)(unsafe.Add(a, uint32(aaJ))) = aSX
	aaK = k + 864
	aSY = 0
	*(*int64)(unsafe.Add(a, uint32(aaK)+16)) = aSY
	*(*int64)(unsafe.Add(a, uint32(aaK)+8)) = aSY
	*(*int64)(unsafe.Add(a, uint32(aaK))) = aSY
	LZ = 0
	base.MemoryFill(m, k+888, LZ, int32(40))
	cQS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cQS <= 9 {
		goto ajL
	}
	p = k + 816
	B1 = m.G0
	aZ = B1 + -64
	m.G0 = aZ
	cU = k + 16
	cSx = *(*int32)(unsafe.Add(a, uint32(cU)+64))
	*(*int32)(unsafe.Add(a, uint32(aZ)+56)) = cSx
	c9U = *(*int64)(unsafe.Add(a, uint32(cU)+56))
	*(*int64)(unsafe.Add(a, uint32(aZ)+48)) = c9U
	c9V = *(*int64)(unsafe.Add(a, uint32(cU)+48))
	*(*int64)(unsafe.Add(a, uint32(aZ)+40)) = c9V
	jX = k + 64
	m.StepsLeft = b - 1
	cV = Fn1742(m, g, 2192)
	a = m.M
	b = m.StepsLeft
	cSy = m.ExcPending
	if cSy != 0 {
		goto a
	}
	aa9 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	Ml = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	bC = 0
	aba = LZ
	aK7 = 1
	aTk = float64(1e+99)
ajM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bC != 4 {
		goto ajN
	}
	if aK7 == 0 {
		goto mE
	}
	ra = B1 + -24
	b0S = 0
	base.MemoryFill(m, cV, b0S, int32(2180))
	*(*int64)(unsafe.Add(a, uint32(cV)+2184)) = 9218868437227405312
	b0T = *(*int32)(unsafe.Add(a, uint32(ra)))
	if b0T == b0T {
		goto ajO
	}
	b0V = 1
ajP:
	B4 = aw + 8
	aLk = t
	abj = b0S
	Ou = float64(0)
ajQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLk != 0 {
		goto ajR
	}
	m.StepsLeft = b - 1
	dcg = Fn1671(m, cV)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(B1+-56))) = base.F64_add(Ou, dcg)
ajS:
	dch = *(*float64)(unsafe.Add(a, uint32(aZ)+8))
	if base.F64_lt(dch, aTk) == 0 {
		goto mE
	}
	cSP = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	*(*int32)(unsafe.Add(a, uint32(jX)+16)) = cSP
	c9Y = *(*int64)(unsafe.Add(a, uint32(aZ)+48))
	*(*int64)(unsafe.Add(a, uint32(jX)+8)) = c9Y
	c9Z = *(*int64)(unsafe.Add(a, uint32(aZ)+40))
	*(*int64)(unsafe.Add(a, uint32(jX))) = c9Z
mE:
	m.StepsLeft = b - 1
	Fn1743(m, g, cV)
	a = m.M
	b = m.StepsLeft
	cSQ = m.ExcPending
	if cSQ != 0 {
		goto a
	}
	cSR = *(*int32)(unsafe.Add(a, uint32(jX)))
	if cSR == Ml {
		goto ajT
	}
ajU:
	b08 = aa9 + 16
	b09 = -1
	aLq = t
	rb = aw + 8
ajV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLq == 0 {
		goto mF
	}
	cST = *(*int32)(unsafe.Add(a, uint32(rb-4)))
	if cST&33554431 == 0 {
		goto mG
	}
	cSU = int32(*(*uint16)(unsafe.Add(a, uint32(rb+4))))
	if uint32(cSU) < 128 {
		goto mG
	}
	b1a = rb + 6
	b1b = int32(*(*uint16)(unsafe.Add(a, uint32(b1a))))
	aLr = b1b & 1023
	if uint32(b08) <= uint32(aLr) {
		goto ajW
	}
	abn = aLr
ajX:
	b1d = *(*int32)(unsafe.Add(a, uint32(cU)+52))
	b1e = b1d + 16
	if uint32(b1e) <= uint32(abn) {
		goto ajY
	}
	b1j = 0
	b1k = abn
ajZ:
	*(*int32)(unsafe.Add(a, uint32(rb))) = b1j
	*(*uint16)(unsafe.Add(a, uint32(b1a))) = uint16(b1k)
mG:
	aLq = aLq - 1
	rb = rb + 16
	goto ajV
ajw:
	if uint32(int32(uint32(X)>>8)+2) <= uint32(t) {
		goto dS
	}
	cfo = base.F64_convert_i32_u(X)
	if base.F64_gt(base.F64_convert_i32_u(cPH), base.F64_mul(cfo, float64(0.99))) == 0 {
		goto dS
	}
	base.MemoryFill(m, k+816, int32(0), int32(1024))
	cPI = base.I32_div_u_s(X+12, int32(13))
	aJl = base.I32_wrap_i64(aST)
	aJm = cPI
aj0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJm != 0 {
		goto aj1
	}
	bWj = k + 816
	bWk = 0
	aJn = bWj
	LN = bWk
	Os = float64(0)
	LO = bWk
	aJq = bWj
	Z1 = aJn
	aJo = LN
	CI = Os
	jV = LO
	aJp = aJq
mH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJo == 0 {
		goto aj2
	}
	Z3 = *(*int32)(unsafe.Add(a, uint32(aJp)))
	cfr = base.F64_convert_i32_u(Z3)
	if uint32(Z3) <= 255 {
		goto aj3
	}
	m.StepsLeft = b - 1
	dbO = Fn26200(m, cfr)
	a = m.M
	b = m.StepsLeft
	cfs = dbO
aj4:
	aJn = aJp + 4
	LN = 0
	Os = base.F64_sub(CI, base.F64_mul(cfs, cfr))
	LO = Z3 + jV
	Z1 = aJn
	aJo = LN
	CI = Os
	jV = LO
	goto mH
aj1:
	cPJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+aJl&e))))
	bWh = k + 816 + cPJ<<2
	cPK = *(*int32)(unsafe.Add(a, uint32(bWh)))
	bWi = 1
	*(*int32)(unsafe.Add(a, uint32(bWh))) = cPK + bWi
	aJl = aJl + 13
	aJm = aJm - bWi
	goto aj0
aj5:
	if base.F64_gt(cfu, base.F64_mul(base.F64_mul(cfo, float64(7.92)), float64(0.07692307692307693))) == 0 {
		goto dS
	}
	goto ajx
aj6:
	if jV == 0 {
		goto aj7
	}
	aS6 = base.F64_convert_i32_u(jV)
	if uint32(jV) <= 255 {
		goto aj8
	}
	m.StepsLeft = b - 1
	dbQ = Fn26200(m, aS6)
	a = m.M
	b = m.StepsLeft
	cft = dbQ
aj9:
	aS7 = aS6
	aS8 = base.F64_add(CI, base.F64_mul(cft, aS6))
aka:
	if base.F64_gt(aS7, aS8) != 0 {
		goto akb
	}
	cfu = aS8
akc:
	goto aj5
aj2:
	if uint32(k+1840) <= uint32(Z1) {
		goto aj6
	}
	Z2 = *(*int32)(unsafe.Add(a, uint32(Z1)))
	cfp = base.F64_convert_i32_u(Z2)
	if uint32(Z2) <= 255 {
		goto akd
	}
	m.StepsLeft = b - 1
	dbM = Fn26200(m, cfp)
	a = m.M
	b = m.StepsLeft
	cfq = dbM
ake:
	LN = 1
	Os = base.F64_sub(CI, base.F64_mul(cfq, cfp))
	LO = Z2 + jV
	aJq = Z1 + 4
	aJo = LN
	CI = Os
	jV = LO
	aJp = aJq
	goto mH
akd:
	dbL = *(*float64)(unsafe.Add(a, uint32(Z2<<3)+uint32(_consts[9])))
	cfq = dbL
	goto ake
aj3:
	dbN = *(*float64)(unsafe.Add(a, uint32(Z3<<3)+uint32(_consts[9])))
	cfs = dbN
	goto aj4
aj7:
	aS7 = float64(0)
	aS8 = CI
	goto aka
aj8:
	dbP = *(*float64)(unsafe.Add(a, uint32(jV<<3)+uint32(_consts[9])))
	cft = dbP
	goto aj9
akb:
	cfu = aS7
	goto akc
ajy:
	Z6 = bWu - Z5
	if Z6 != 0 {
		goto akf
	}
akg:
	bWv = 0
	Z7 = X - Z6
	Z8 = bWt + Z6<<3
	goto ajz
akf:
	base.MemoryCopy(m, bWs, d+Z5, Z6)
	goto akg
ajA:
	base.MemoryCopy(m, h+int32(uint32(Z8)>>3), d+bWv, Z7)
	goto ajB
ajC:
	ce2 = 1
	bWy = 7
	*(*int64)(unsafe.Add(a, uint32(bWx))) = ce2 << (uint(base.I64_extend_i32_u(Z8&bWy)) % 64)
	bWz = Z9 + 1
	bWA = 3
	bWB = h + int32(uint32(bWz)>>(uint(bWA)%32))
	c81 = int64(*(*uint8)(unsafe.Add(a, uint32(bWB))))
	*(*int64)(unsafe.Add(a, uint32(bWB))) = c81 | ce2<<(uint(base.I64_extend_i32_u(bWz&bWy))%64)
	bWC = Z9 + 9
	*(*int32)(unsafe.Add(a, uint32(Z4))) = bWC & -8
	cPP = 0
	*(*uint8)(unsafe.Add(a, uint32(h+int32(uint32(bWC)>>(uint(bWA)%32))))) = uint8(cPP)
	goto ajD
dT:
	c5t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(int32(uint32(c5t)>>3)) <= uint32(X+4) {
		goto dR
	}
	da7 = *(*int64)(unsafe.Add(a, uint32(BT)+8))
	*(*int64)(unsafe.Add(a, uint32(BS)+8)) = da7
	da8 = *(*int64)(unsafe.Add(a, uint32(BT)))
	*(*int64)(unsafe.Add(a, uint32(BS))) = da8
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(cPR)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cPQ)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cPS
	aeH = k + 12
	c5u = 0
	c5v = m.G0
	j6 = c5v - 32
	m.G0 = j6
	aSu = *(*int32)(unsafe.Add(a, uint32(aeH)))
	cel = 1
	aSv = aSu + cel
	*(*int32)(unsafe.Add(a, uint32(aeH))) = aSv
	CG = 3
	cem = h + int32(uint32(aSu)>>(uint(CG)%32))
	da9 = int64(*(*uint8)(unsafe.Add(a, uint32(cem))))
	*(*int64)(unsafe.Add(a, uint32(cem))) = da9
	cen = 8
	m.StepsLeft = b - 1
	Fn1685(m, X, j6+24, j6+20, j6+cen)
	a = m.M
	b = m.StepsLeft
	ceo = h + int32(uint32(aSv)>>(uint(CG)%32))
	dba = int64(*(*uint8)(unsafe.Add(a, uint32(ceo))))
	dbb = *(*int64)(unsafe.Add(a, uint32(j6)+8))
	aSw = 7
	*(*int64)(unsafe.Add(a, uint32(ceo))) = dba | dbb<<(uint(base.I64_extend_i32_u(aSv&aSw))%64)
	aSx = aSu + CG
	cep = h + int32(uint32(aSx)>>(uint(CG)%32))
	dbc = int64(*(*uint8)(unsafe.Add(a, uint32(cep))))
	dbd = *(*int64)(unsafe.Add(a, uint32(j6)+24))
	*(*int64)(unsafe.Add(a, uint32(cep))) = dbc | dbd<<(uint(base.I64_extend_i32_u(aSx&aSw))%64)
	c5w = *(*int32)(unsafe.Add(a, uint32(j6)+20))
	aSy = c5w + aSx
	ceq = h + int32(uint32(aSy)>>(uint(CG)%32))
	dbe = int64(*(*uint8)(unsafe.Add(a, uint32(ceq))))
	*(*int64)(unsafe.Add(a, uint32(ceq))) = dbe | int64(1)<<(uint(base.I64_extend_i32_u(aSy&aSw))%64)
	cer = aSy + cen
	ces = h + int32(uint32(cer)>>(uint(CG)%32))
	*(*uint8)(unsafe.Add(a, uint32(ces))) = uint8(c5u)
	cet = cer & -8
	ceu = e + cel
	aeI = ay & e
	if uint32(ceu) < uint32(aeI+X) {
		goto akh
	}
	cev = aeI
	aeK = X
	aeL = cet
aki:
	if aeK != 0 {
		goto akj
	}
akk:
	cew = 3
	aeM = aeL + aeK<<(uint(cew)%32)
	*(*int32)(unsafe.Add(a, uint32(aeH))) = aeM
	cex = h + int32(uint32(aeM)>>(uint(cew)%32))
	c5x = 0
	*(*uint8)(unsafe.Add(a, uint32(cex))) = uint8(c5x)
	if l1 != 0 {
		goto akl
	}
akm:
	m.G0 = j6 + 32
	goto dR
ajJ:
	F = k + 12
	cPT = m.G0
	LP = cPT - 1024
	m.G0 = LP
	m.StepsLeft = b - 1
	L = Fn1742(m, g, 20640)
	a = m.M
	b = m.StepsLeft
	cPU = m.ExcPending
	if cPU != 0 {
		goto a
	}
	cPV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cPW = m.G0
	ba = cPW - 32
	m.G0 = ba
	BV = *(*int32)(unsafe.Add(a, uint32(F)))
	aaa = BV + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aaa
	bWE = h + int32(uint32(BV)>>3)
	c82 = int64(*(*uint8)(unsafe.Add(a, uint32(bWE))))
	*(*int64)(unsafe.Add(a, uint32(bWE))) = c82 | base.I64_extend_i32_s(l1)<<(uint(base.I64_extend_i32_u(BV&7))%64)
	if l1 != 0 {
		goto akn
	}
	m.StepsLeft = b - 1
	Fn1685(m, X, ba+24, ba+20, ba+8)
	a = m.M
	b = m.StepsLeft
	aac = 3
	aad = BV + aac
	*(*int32)(unsafe.Add(a, uint32(F))) = aad
	bWJ = h + int32(uint32(aaa)>>(uint(aac)%32))
	c88 = int64(*(*uint8)(unsafe.Add(a, uint32(bWJ))))
	c89 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	bWK = 7
	*(*int64)(unsafe.Add(a, uint32(bWJ))) = c88 | c89<<(uint(base.I64_extend_i32_u(aaa&bWK))%64)
	cPY = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	aJy = cPY + aad
	*(*int32)(unsafe.Add(a, uint32(F))) = aJy
	bWL = h + int32(uint32(aad)>>(uint(aac)%32))
	c9a = int64(*(*uint8)(unsafe.Add(a, uint32(bWL))))
	c9b = *(*int64)(unsafe.Add(a, uint32(ba)+24))
	*(*int64)(unsafe.Add(a, uint32(bWL))) = c9a | c9b<<(uint(base.I64_extend_i32_u(aad&bWK))%64)
	bWM = h + int32(uint32(aJy)>>(uint(aac)%32))
	c9c = int64(*(*uint8)(unsafe.Add(a, uint32(bWM))))
	*(*int64)(unsafe.Add(a, uint32(bWM))) = c9c
	bWN = aJy + 1
ako:
	*(*int32)(unsafe.Add(a, uint32(F))) = bWN
	m.G0 = ba + 32
	bWO = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bWO + 13
	bWP = h + int32(uint32(bWO)>>3)
	c9d = int64(*(*uint8)(unsafe.Add(a, uint32(bWP))))
	*(*int64)(unsafe.Add(a, uint32(bWP))) = c9d
	if uint32(t) <= 128 {
		goto akp
	}
	aal = 0
	base.MemoryFill(m, L, aal, int32(1028))
	aSU = 9218868437227405312
	*(*int64)(unsafe.Add(a, uint32(L)+1032)) = aSU
	LT = L + 1040
	base.MemoryFill(m, LT, aal, int32(2820))
	*(*int64)(unsafe.Add(a, uint32(L)+3864)) = aSU
	aJK = L + 3872
	base.MemoryFill(m, aJK, aal, int32(2180))
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[10]))) = aSU
	bXs = ay
	aam = aal
akq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != aam {
		goto akr
	}
	aJM = L + 9364
	cQi = *(*int32)(unsafe.Add(a, uint32(L)+1024))
	bXB = L + 6064
	bXC = L + 6320
	m.StepsLeft = b - 1
	Fn1675(m, aJM, L, cQi, 8, bXB, bXC, F, h)
	a = m.M
	b = m.StepsLeft
	cQj = *(*int32)(unsafe.Add(a, uint32(L)+3856))
	bXD = L + 6832
	bXE = L + 7536
	m.StepsLeft = b - 1
	Fn1675(m, aJM, LT, cQj, 10, bXD, bXE, F, h)
	a = m.M
	b = m.StepsLeft
	cQk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[11])))
	bXF = 1
	bXG = L + 8944
	bXH = L + 9084
	m.StepsLeft = b - 1
	Fn1675(m, aJM, aJK, cQk, base.I32_clz(cPV-bXF)^31+bXF, bXG, bXH, F, h)
	a = m.M
	b = m.StepsLeft
	bXI = ay
	aaq = 0
aks:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != aaq {
		goto akt
	}
aku:
	m.StepsLeft = b - 1
	Fn1743(m, g, L)
	a = m.M
	b = m.StepsLeft
	cQr = m.ExcPending
	if cQr != 0 {
		goto a
	}
	if l1 != 0 {
		goto akv
	}
akw:
	m.G0 = LP + 1024
	goto dT
akn:
	aJw = BV + 2
	*(*int32)(unsafe.Add(a, uint32(F))) = aJw
	aJx = 3
	bWF = h + int32(uint32(aaa)>>(uint(aJx)%32))
	c83 = int64(*(*uint8)(unsafe.Add(a, uint32(bWF))))
	*(*int64)(unsafe.Add(a, uint32(bWF))) = c83
	m.StepsLeft = b - 1
	Fn1685(m, X, ba+24, ba+20, ba+8)
	a = m.M
	b = m.StepsLeft
	aab = BV + 4
	*(*int32)(unsafe.Add(a, uint32(F))) = aab
	bWG = h + int32(uint32(aJw)>>(uint(aJx)%32))
	c84 = int64(*(*uint8)(unsafe.Add(a, uint32(bWG))))
	c85 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	bWH = 7
	*(*int64)(unsafe.Add(a, uint32(bWG))) = c84 | c85<<(uint(base.I64_extend_i32_u(aJw&bWH))%64)
	bWI = h + int32(uint32(aab)>>(uint(aJx)%32))
	c86 = int64(*(*uint8)(unsafe.Add(a, uint32(bWI))))
	c87 = *(*int64)(unsafe.Add(a, uint32(ba)+24))
	*(*int64)(unsafe.Add(a, uint32(bWI))) = c86 | c87<<(uint(base.I64_extend_i32_u(aab&bWH))%64)
	cPX = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	bWN = cPX + aab
	goto ako
akp:
	bWQ = 0
	base.MemoryFill(m, LP, bWQ, int32(1024))
	bWR = ay
	aae = 0
	aJz = bWQ
akx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aae != t {
		goto aky
	}
	bWV = L + 6064
	bWW = L + 6320
	m.StepsLeft = b - 1
	Fn1675(m, L+9364, LP, aJz, 8, bWV, bWW, F, h)
	a = m.M
	b = m.StepsLeft
	LQ = *(*int32)(unsafe.Add(a, uint32(F)))
	bWX = LQ + 56
	*(*int32)(unsafe.Add(a, uint32(F))) = bWX
	aJC = 3
	bWY = h + int32(uint32(LQ)>>(uint(aJC)%32))
	c9e = int64(*(*uint8)(unsafe.Add(a, uint32(bWY))))
	bWZ = 7
	*(*int64)(unsafe.Add(a, uint32(bWY))) = c9e | int64(41203391169327107)<<(uint(base.I64_extend_i32_u(LQ&bWZ))%64)
	aJD = LQ + 59
	*(*int32)(unsafe.Add(a, uint32(F))) = aJD
	bW0 = h + int32(uint32(bWX)>>(uint(aJC)%32))
	c9f = int64(*(*uint8)(unsafe.Add(a, uint32(bW0))))
	*(*int64)(unsafe.Add(a, uint32(bW0))) = c9f
	*(*int32)(unsafe.Add(a, uint32(F))) = LQ + 87
	bW1 = h + int32(uint32(aJD)>>(uint(aJC)%32))
	c9g = int64(*(*uint8)(unsafe.Add(a, uint32(bW1))))
	*(*int64)(unsafe.Add(a, uint32(bW1))) = c9g | int64(57269251)<<(uint(base.I64_extend_i32_u(aJD&bWZ))%64)
	bW2 = ay
	aag = 0
akz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != aag {
		goto akA
	}
	goto aku
aky:
	bWS = aw + aae<<4
	cPZ = *(*int32)(unsafe.Add(a, uint32(bWS)+4))
	bWT = *(*int32)(unsafe.Add(a, uint32(bWS)))
	aaf = bWR
	aJA = bWT
akB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJA == 0 {
		bWR = cPZ&33554431 + aaf
		aae = aae + 1
		aJz = bWT + aJz
		goto akx
	}
	cP0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aaf&e))))
	bWU = LP + cP0<<2
	cP1 = *(*int32)(unsafe.Add(a, uint32(bWU)))
	aJB = 1
	*(*int32)(unsafe.Add(a, uint32(bWU))) = cP1 + aJB
	aaf = aaf + aJB
	aJA = aJA - aJB
	goto akB
akA:
	aJE = *(*int32)(unsafe.Add(a, uint32(F)))
	LR = aw + aag<<4
	aJF = int32(*(*uint16)(unsafe.Add(a, uint32(LR)+12)))
	cP2 = int32(*(*uint8)(unsafe.Add(a, uint32(aJF)+uint32(_consts[12]))))
	aah = aJE + cP2
	*(*int32)(unsafe.Add(a, uint32(F))) = aah
	bW3 = int32(*(*uint16)(unsafe.Add(a, uint32(LR)+14)))
	c9h = int64(*(*uint32)(unsafe.Add(a, uint32(LR)+8)))
	dD = *(*int32)(unsafe.Add(a, uint32(LR)))
	aJG = *(*int32)(unsafe.Add(a, uint32(LR)+4))
	bW4 = h + int32(uint32(aJE)>>3)
	c9i = int64(*(*uint8)(unsafe.Add(a, uint32(bW4))))
	c9j = int64(*(*uint16)(unsafe.Add(a, uint32(aJF<<1)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(bW4))) = c9i | c9j<<(uint(base.I64_extend_i32_u(aJE&7))%64)
	aJH = aJG & 33554431
	q2 = aJH + base.I32_extend8_s(int32(uint32(aJG)>>24)&128|int32(uint32(aJG)>>25))
	if uint32(dD) < 6 {
		LS = dD
		goto cw
	}
	if uint32(dD) <= 129 {
		goto akC
	}
	if uint32(dD) <= 2113 {
		LS = base.I32_clz(dD-66) ^ 31 + 10
		goto cw
	}
	if uint32(dD) < 6210 {
		LS = 21
		goto cw
	}
	if uint32(dD) < 22594 {
		goto akD
	}
	bW9 = 23
akE:
	LS = bW9
cw:
	if uint32(q2) <= 9 {
		aai = q2 + 65534
		goto dU
	}
	if uint32(q2) <= 133 {
		goto akF
	}
	if 2117 < uint32(q2) {
		aai = 23
		goto dU
	}
	aai = base.I32_clz(q2-70) ^ 31 + 12
dU:
	bXd = 2
	bXe = aai << (uint(bXd) % 32) & 262140
	cP3 = *(*int32)(unsafe.Add(a, uint32(bXe)+uint32(_consts[14])))
	bXf = LS << (uint(bXd) % 32)
	bXg = *(*int32)(unsafe.Add(a, uint32(bXf)+uint32(_consts[15])))
	bXh = cP3 + (bXg + aah)
	*(*int32)(unsafe.Add(a, uint32(F))) = bXh
	bXi = h + int32(uint32(aah)>>3)
	c9k = int64(*(*uint8)(unsafe.Add(a, uint32(bXi))))
	cP4 = *(*int32)(unsafe.Add(a, uint32(bXf)+uint32(_consts[16])))
	cP5 = *(*int32)(unsafe.Add(a, uint32(bXe)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(bXi))) = c9k | (base.I64_extend_i32_u(dD-cP4)|base.I64_extend_i32_u(q2-cP5)<<(uint(base.I64_extend_i32_u(bXg))%64))<<(uint(base.I64_extend_i32_u(aah&7))%64)
	aaj = bW2
	q3 = bXh
	aJI = dD
akG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJI != 0 {
		goto akH
	}
	bXm = 0
	if base.B2i32(aJH == bXm)|base.B2i32(uint32(aJF) < 128) == bXm {
		goto akI
	}
akJ:
	bW2 = aaj + aJH
	aag = aag + 1
	goto akz
akC:
	bW5 = 2
	bW6 = dD - bW5
	bW7 = 1
	bW8 = base.I32_clz(bW6) ^ 31 - bW7
	LS = int32(uint32(bW6)>>(uint(bW8)%32)) + bW8<<(uint(bW7)%32) + bW5
	goto cw
akD:
	bW9 = 22
	goto akE
akF:
	bXa = q2 - 6
	bXb = 1
	bXc = base.I32_clz(bXa) ^ 31 - bXb
	aai = int32(uint32(bXa)>>(uint(bXc)%32)) + bXc<<(uint(bXb)%32) + 4
	goto dU
akH:
	bXj = int32(*(*uint8)(unsafe.Add(a, uint32(d+aaj&e))))
	cP6 = int32(*(*uint8)(unsafe.Add(a, uint32(bWV+bXj))))
	bXk = q3 + cP6
	*(*int32)(unsafe.Add(a, uint32(F))) = bXk
	bXl = h + int32(uint32(q3)>>3)
	c9l = int64(*(*uint8)(unsafe.Add(a, uint32(bXl))))
	aJJ = 1
	c9m = int64(*(*uint16)(unsafe.Add(a, uint32(bWW+bXj<<(uint(aJJ)%32)))))
	*(*int64)(unsafe.Add(a, uint32(bXl))) = c9l | c9m<<(uint(base.I64_extend_i32_u(q3&7))%64)
	aaj = aaj + aJJ
	q3 = bXk
	aJI = aJI - aJJ
	goto akG
akI:
	bXn = bW3 & 1023
	cP7 = int32(*(*uint8)(unsafe.Add(a, uint32(bXn)+uint32(_consts[18]))))
	aak = q3 + cP7
	*(*int32)(unsafe.Add(a, uint32(F))) = aak
	bXo = 3
	bXp = h + int32(uint32(q3)>>(uint(bXo)%32))
	c9n = int64(*(*uint8)(unsafe.Add(a, uint32(bXp))))
	c9o = int64(*(*uint16)(unsafe.Add(a, uint32(bXn<<1)+uint32(_consts[19]))))
	bXq = 7
	*(*int64)(unsafe.Add(a, uint32(bXp))) = c9n | c9o<<(uint(base.I64_extend_i32_u(q3&bXq))%64)
	*(*int32)(unsafe.Add(a, uint32(F))) = aak + int32(uint32(bW3)>>10)
	bXr = h + int32(uint32(aak)>>(uint(bXo)%32))
	c9p = int64(*(*uint8)(unsafe.Add(a, uint32(bXr))))
	*(*int64)(unsafe.Add(a, uint32(bXr))) = c9p | c9h<<(uint(base.I64_extend_i32_u(aak&bXq))%64)
	goto akJ
akr:
	cP8 = *(*int32)(unsafe.Add(a, uint32(LT)+2816))
	bXt = 1
	*(*int32)(unsafe.Add(a, uint32(LT)+2816)) = cP8 + bXt
	aan = aw + aam<<4
	cP9 = *(*int32)(unsafe.Add(a, uint32(aan)+4))
	cQa = *(*int32)(unsafe.Add(a, uint32(aan)))
	bXu = int32(*(*uint16)(unsafe.Add(a, uint32(aan)+12)))
	bXv = LT + bXu<<2
	cQb = *(*int32)(unsafe.Add(a, uint32(bXv)))
	*(*int32)(unsafe.Add(a, uint32(bXv))) = cQb + bXt
	cQc = int32(*(*uint16)(unsafe.Add(a, uint32(aan)+14)))
	aao = bXs
	aJL = cQa
akK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJL != 0 {
		goto akL
	}
	bXx = cP9 & 33554431
	bXy = 0
	if base.B2i32(bXx == bXy)|base.B2i32(uint32(bXu) < 128) == bXy {
		goto akM
	}
akN:
	bXs = aao + bXx
	aam = aam + 1
	goto akq
akL:
	cQd = int32(*(*uint8)(unsafe.Add(a, uint32(d+aao&e))))
	cQe = *(*int32)(unsafe.Add(a, uint32(L)+1024))
	aap = 1
	*(*int32)(unsafe.Add(a, uint32(L)+1024)) = cQe + aap
	bXw = L + cQd<<2
	cQf = *(*int32)(unsafe.Add(a, uint32(bXw)))
	*(*int32)(unsafe.Add(a, uint32(bXw))) = cQf + aap
	aao = aao + aap
	aJL = aJL - aap
	goto akK
akM:
	cQg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[11])))
	bXz = 1
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[11]))) = cQg + bXz
	bXA = aJK + cQc&1023<<2
	cQh = *(*int32)(unsafe.Add(a, uint32(bXA)))
	*(*int32)(unsafe.Add(a, uint32(bXA))) = cQh + bXz
	goto akN
akt:
	aJN = *(*int32)(unsafe.Add(a, uint32(F)))
	LU = aw + aaq<<4
	aJO = int32(*(*uint16)(unsafe.Add(a, uint32(LU)+12)))
	cQl = int32(*(*uint8)(unsafe.Add(a, uint32(bXD+aJO))))
	aar = aJN + cQl
	*(*int32)(unsafe.Add(a, uint32(F))) = aar
	bXJ = int32(*(*uint16)(unsafe.Add(a, uint32(LU)+14)))
	c9q = int64(*(*uint32)(unsafe.Add(a, uint32(LU)+8)))
	dE = *(*int32)(unsafe.Add(a, uint32(LU)))
	aJP = *(*int32)(unsafe.Add(a, uint32(LU)+4))
	bXK = h + int32(uint32(aJN)>>3)
	c9r = int64(*(*uint8)(unsafe.Add(a, uint32(bXK))))
	c9s = int64(*(*uint16)(unsafe.Add(a, uint32(bXE+aJO<<1))))
	*(*int64)(unsafe.Add(a, uint32(bXK))) = c9r | c9s<<(uint(base.I64_extend_i32_u(aJN&7))%64)
	aJQ = aJP & 33554431
	q4 = aJQ + base.I32_extend8_s(int32(uint32(aJP)>>24)&128|int32(uint32(aJP)>>25))
	if uint32(dE) < 6 {
		LV = dE
		goto cx
	}
	if uint32(dE) <= 129 {
		goto akO
	}
	if uint32(dE) <= 2113 {
		LV = base.I32_clz(dE-66) ^ 31 + 10
		goto cx
	}
	if uint32(dE) < 6210 {
		LV = 21
		goto cx
	}
	if uint32(dE) < 22594 {
		goto akP
	}
	bXP = 23
akQ:
	LV = bXP
cx:
	if uint32(q4) <= 9 {
		aas = q4 + 65534
		goto dV
	}
	if uint32(q4) <= 133 {
		goto akR
	}
	if 2117 < uint32(q4) {
		aas = 23
		goto dV
	}
	aas = base.I32_clz(q4-70) ^ 31 + 12
dV:
	bXT = 2
	bXU = aas << (uint(bXT) % 32) & 262140
	cQm = *(*int32)(unsafe.Add(a, uint32(bXU)+uint32(_consts[14])))
	bXV = LV << (uint(bXT) % 32)
	bXW = *(*int32)(unsafe.Add(a, uint32(bXV)+uint32(_consts[15])))
	bXX = cQm + (bXW + aar)
	*(*int32)(unsafe.Add(a, uint32(F))) = bXX
	bXY = h + int32(uint32(aar)>>3)
	c9t = int64(*(*uint8)(unsafe.Add(a, uint32(bXY))))
	cQn = *(*int32)(unsafe.Add(a, uint32(bXV)+uint32(_consts[16])))
	cQo = *(*int32)(unsafe.Add(a, uint32(bXU)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(bXY))) = c9t | (base.I64_extend_i32_u(dE-cQn)|base.I64_extend_i32_u(q4-cQo)<<(uint(base.I64_extend_i32_u(bXW))%64))<<(uint(base.I64_extend_i32_u(aar&7))%64)
	aat = bXI
	q5 = bXX
	aJR = dE
akS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJR != 0 {
		goto akT
	}
	bX2 = 0
	if base.B2i32(aJQ == bX2)|base.B2i32(uint32(aJO) < 128) == bX2 {
		goto akU
	}
akV:
	bXI = aat + aJQ
	aaq = aaq + 1
	goto aks
akO:
	bXL = 2
	bXM = dE - bXL
	bXN = 1
	bXO = base.I32_clz(bXM) ^ 31 - bXN
	LV = int32(uint32(bXM)>>(uint(bXO)%32)) + bXO<<(uint(bXN)%32) + bXL
	goto cx
akP:
	bXP = 22
	goto akQ
akR:
	bXQ = q4 - 6
	bXR = 1
	bXS = base.I32_clz(bXQ) ^ 31 - bXR
	aas = int32(uint32(bXQ)>>(uint(bXS)%32)) + bXS<<(uint(bXR)%32) + 4
	goto dV
akT:
	bXZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+aat&e))))
	cQp = int32(*(*uint8)(unsafe.Add(a, uint32(bXB+bXZ))))
	bX0 = q5 + cQp
	*(*int32)(unsafe.Add(a, uint32(F))) = bX0
	bX1 = h + int32(uint32(q5)>>3)
	c9u = int64(*(*uint8)(unsafe.Add(a, uint32(bX1))))
	aJS = 1
	c9v = int64(*(*uint16)(unsafe.Add(a, uint32(bXC+bXZ<<(uint(aJS)%32)))))
	*(*int64)(unsafe.Add(a, uint32(bX1))) = c9u | c9v<<(uint(base.I64_extend_i32_u(q5&7))%64)
	aat = aat + aJS
	q5 = bX0
	aJR = aJR - aJS
	goto akS
akU:
	bX3 = bXJ & 1023
	cQq = int32(*(*uint8)(unsafe.Add(a, uint32(bXG+bX3))))
	aau = q5 + cQq
	*(*int32)(unsafe.Add(a, uint32(F))) = aau
	bX4 = 3
	bX5 = h + int32(uint32(q5)>>(uint(bX4)%32))
	c9w = int64(*(*uint8)(unsafe.Add(a, uint32(bX5))))
	c9x = int64(*(*uint16)(unsafe.Add(a, uint32(bXH+bX3<<1))))
	bX6 = 7
	*(*int64)(unsafe.Add(a, uint32(bX5))) = c9w | c9x<<(uint(base.I64_extend_i32_u(q5&bX6))%64)
	*(*int32)(unsafe.Add(a, uint32(F))) = aau + int32(uint32(bXJ)>>10)
	bX7 = h + int32(uint32(aau)>>(uint(bX4)%32))
	c9y = int64(*(*uint8)(unsafe.Add(a, uint32(bX7))))
	*(*int64)(unsafe.Add(a, uint32(bX7))) = c9y | c9q<<(uint(base.I64_extend_i32_u(aau&bX6))%64)
	goto akV
akv:
	cQs = *(*int32)(unsafe.Add(a, uint32(F)))
	bX8 = cQs + 7
	*(*int32)(unsafe.Add(a, uint32(F))) = bX8 & -8
	cQt = 0
	*(*uint8)(unsafe.Add(a, uint32(h+int32(uint32(bX8)>>3)))) = uint8(cQt)
	goto akw
ajK:
	ai = k + 12
	m.StepsLeft = b - 1
	aj = Fn1742(m, g, 20640)
	a = m.M
	b = m.StepsLeft
	cQu = m.ExcPending
	if cQu != 0 {
		goto a
	}
	cQv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cQw = m.G0
	bb = cQw - 32
	m.G0 = bb
	BW = *(*int32)(unsafe.Add(a, uint32(ai)))
	aav = BW + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aav
	bX9 = h + int32(uint32(BW)>>3)
	c9z = int64(*(*uint8)(unsafe.Add(a, uint32(bX9))))
	*(*int64)(unsafe.Add(a, uint32(bX9))) = c9z | base.I64_extend_i32_s(l1)<<(uint(base.I64_extend_i32_u(BW&7))%64)
	if l1 != 0 {
		goto akW
	}
	m.StepsLeft = b - 1
	Fn1685(m, X, bb+24, bb+20, bb+8)
	a = m.M
	b = m.StepsLeft
	aax = 3
	aay = BW + aax
	*(*int32)(unsafe.Add(a, uint32(ai))) = aay
	bYe = h + int32(uint32(aav)>>(uint(aax)%32))
	c9F = int64(*(*uint8)(unsafe.Add(a, uint32(bYe))))
	c9G = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	bYf = 7
	*(*int64)(unsafe.Add(a, uint32(bYe))) = c9F | c9G<<(uint(base.I64_extend_i32_u(aav&bYf))%64)
	cQy = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	aJV = cQy + aay
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJV
	bYg = h + int32(uint32(aay)>>(uint(aax)%32))
	c9H = int64(*(*uint8)(unsafe.Add(a, uint32(bYg))))
	c9I = *(*int64)(unsafe.Add(a, uint32(bb)+24))
	*(*int64)(unsafe.Add(a, uint32(bYg))) = c9H | c9I<<(uint(base.I64_extend_i32_u(aay&bYf))%64)
	bYh = h + int32(uint32(aJV)>>(uint(aax)%32))
	c9J = int64(*(*uint8)(unsafe.Add(a, uint32(bYh))))
	*(*int64)(unsafe.Add(a, uint32(bYh))) = c9J
	bYi = aJV + 1
akX:
	*(*int32)(unsafe.Add(a, uint32(ai))) = bYi
	m.G0 = bb + 32
	aaz = 0
	base.MemoryFill(m, aj, aaz, int32(1028))
	aSV = 9218868437227405312
	*(*int64)(unsafe.Add(a, uint32(aj)+1032)) = aSV
	LW = aj + 1040
	base.MemoryFill(m, LW, aaz, int32(2820))
	*(*int64)(unsafe.Add(a, uint32(aj)+3864)) = aSV
	aJW = aj + 3872
	base.MemoryFill(m, aJW, aaz, int32(2180))
	*(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[10]))) = aSV
	bYj = ay
	aaA = aaz
akY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != aaA {
		goto akZ
	}
	bYs = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bYs + 13
	bYt = h + int32(uint32(bYs)>>3)
	c9K = int64(*(*uint8)(unsafe.Add(a, uint32(bYt))))
	*(*int64)(unsafe.Add(a, uint32(bYt))) = c9K
	bYu = 256
	aJY = aj + 9364
	bYv = aj + 6064
	bYw = aj + 6320
	m.StepsLeft = b - 1
	Fn1681(m, aj, bYu, bYu, aJY, bYv, bYw, ai, h)
	a = m.M
	b = m.StepsLeft
	bYx = 704
	bYy = aj + 6832
	bYz = aj + 7536
	m.StepsLeft = b - 1
	Fn1681(m, LW, bYx, bYx, aJY, bYy, bYz, ai, h)
	a = m.M
	b = m.StepsLeft
	bYA = aj + 8944
	bYB = aj + 9084
	m.StepsLeft = b - 1
	Fn1681(m, aJW, 140, cQv, aJY, bYA, bYB, ai, h)
	a = m.M
	b = m.StepsLeft
	bYC = ay
	aaE = 0
ak0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t != aaE {
		goto ak1
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, aj)
	a = m.M
	b = m.StepsLeft
	cQP = m.ExcPending
	if cQP != 0 {
		goto a
	}
	if l1 != 0 {
		goto ak2
	}
ak3:
	goto dT
akW:
	aJT = BW + 2
	*(*int32)(unsafe.Add(a, uint32(ai))) = aJT
	aJU = 3
	bYa = h + int32(uint32(aav)>>(uint(aJU)%32))
	c9A = int64(*(*uint8)(unsafe.Add(a, uint32(bYa))))
	*(*int64)(unsafe.Add(a, uint32(bYa))) = c9A
	m.StepsLeft = b - 1
	Fn1685(m, X, bb+24, bb+20, bb+8)
	a = m.M
	b = m.StepsLeft
	aaw = BW + 4
	*(*int32)(unsafe.Add(a, uint32(ai))) = aaw
	bYb = h + int32(uint32(aJT)>>(uint(aJU)%32))
	c9B = int64(*(*uint8)(unsafe.Add(a, uint32(bYb))))
	c9C = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	bYc = 7
	*(*int64)(unsafe.Add(a, uint32(bYb))) = c9B | c9C<<(uint(base.I64_extend_i32_u(aJT&bYc))%64)
	bYd = h + int32(uint32(aaw)>>(uint(aJU)%32))
	c9D = int64(*(*uint8)(unsafe.Add(a, uint32(bYd))))
	c9E = *(*int64)(unsafe.Add(a, uint32(bb)+24))
	*(*int64)(unsafe.Add(a, uint32(bYd))) = c9D | c9E<<(uint(base.I64_extend_i32_u(aaw&bYc))%64)
	cQx = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	bYi = cQx + aaw
	goto akX
akZ:
	cQz = *(*int32)(unsafe.Add(a, uint32(LW)+2816))
	bYk = 1
	*(*int32)(unsafe.Add(a, uint32(LW)+2816)) = cQz + bYk
	aaB = aw + aaA<<4
	cQA = *(*int32)(unsafe.Add(a, uint32(aaB)+4))
	cQB = *(*int32)(unsafe.Add(a, uint32(aaB)))
	bYl = int32(*(*uint16)(unsafe.Add(a, uint32(aaB)+12)))
	bYm = LW + bYl<<2
	cQC = *(*int32)(unsafe.Add(a, uint32(bYm)))
	*(*int32)(unsafe.Add(a, uint32(bYm))) = cQC + bYk
	cQD = int32(*(*uint16)(unsafe.Add(a, uint32(aaB)+14)))
	aaC = bYj
	aJX = cQB
ak4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJX != 0 {
		goto ak5
	}
	bYo = cQA & 33554431
	bYp = 0
	if base.B2i32(bYo == bYp)|base.B2i32(uint32(bYl) < 128) == bYp {
		goto ak6
	}
ak7:
	bYj = aaC + bYo
	aaA = aaA + 1
	goto akY
ak5:
	cQE = int32(*(*uint8)(unsafe.Add(a, uint32(d+aaC&e))))
	cQF = *(*int32)(unsafe.Add(a, uint32(aj)+1024))
	aaD = 1
	*(*int32)(unsafe.Add(a, uint32(aj)+1024)) = cQF + aaD
	bYn = aj + cQE<<2
	cQG = *(*int32)(unsafe.Add(a, uint32(bYn)))
	*(*int32)(unsafe.Add(a, uint32(bYn))) = cQG + aaD
	aaC = aaC + aaD
	aJX = aJX - aaD
	goto ak4
ak6:
	cQH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[11])))
	bYq = 1
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[11]))) = cQH + bYq
	bYr = aJW + cQD&1023<<2
	cQI = *(*int32)(unsafe.Add(a, uint32(bYr)))
	*(*int32)(unsafe.Add(a, uint32(bYr))) = cQI + bYq
	goto ak7
ak1:
	aJZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	LX = aw + aaE<<4
	aJ0 = int32(*(*uint16)(unsafe.Add(a, uint32(LX)+12)))
	cQJ = int32(*(*uint8)(unsafe.Add(a, uint32(bYy+aJ0))))
	aaF = aJZ + cQJ
	*(*int32)(unsafe.Add(a, uint32(ai))) = aaF
	bYD = int32(*(*uint16)(unsafe.Add(a, uint32(LX)+14)))
	c9L = int64(*(*uint32)(unsafe.Add(a, uint32(LX)+8)))
	dF = *(*int32)(unsafe.Add(a, uint32(LX)))
	aJ1 = *(*int32)(unsafe.Add(a, uint32(LX)+4))
	bYE = h + int32(uint32(aJZ)>>3)
	c9M = int64(*(*uint8)(unsafe.Add(a, uint32(bYE))))
	c9N = int64(*(*uint16)(unsafe.Add(a, uint32(bYz+aJ0<<1))))
	*(*int64)(unsafe.Add(a, uint32(bYE))) = c9M | c9N<<(uint(base.I64_extend_i32_u(aJZ&7))%64)
	aJ2 = aJ1 & 33554431
	q6 = aJ2 + base.I32_extend8_s(int32(uint32(aJ1)>>24)&128|int32(uint32(aJ1)>>25))
	if uint32(dF) < 6 {
		LY = dF
		goto cy
	}
	if uint32(dF) <= 129 {
		goto ak8
	}
	if uint32(dF) <= 2113 {
		LY = base.I32_clz(dF-66) ^ 31 + 10
		goto cy
	}
	if uint32(dF) < 6210 {
		LY = 21
		goto cy
	}
	if uint32(dF) < 22594 {
		goto ak9
	}
	bYJ = 23
ala:
	LY = bYJ
cy:
	if uint32(q6) <= 9 {
		aaG = q6 + 65534
		goto dW
	}
	if uint32(q6) <= 133 {
		goto alb
	}
	if 2117 < uint32(q6) {
		aaG = 23
		goto dW
	}
	aaG = base.I32_clz(q6-70) ^ 31 + 12
dW:
	bYN = 2
	bYO = aaG << (uint(bYN) % 32) & 262140
	cQK = *(*int32)(unsafe.Add(a, uint32(bYO)+uint32(_consts[14])))
	bYP = LY << (uint(bYN) % 32)
	bYQ = *(*int32)(unsafe.Add(a, uint32(bYP)+uint32(_consts[15])))
	bYR = cQK + (bYQ + aaF)
	*(*int32)(unsafe.Add(a, uint32(ai))) = bYR
	bYS = h + int32(uint32(aaF)>>3)
	c9O = int64(*(*uint8)(unsafe.Add(a, uint32(bYS))))
	cQL = *(*int32)(unsafe.Add(a, uint32(bYP)+uint32(_consts[16])))
	cQM = *(*int32)(unsafe.Add(a, uint32(bYO)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(bYS))) = c9O | (base.I64_extend_i32_u(dF-cQL)|base.I64_extend_i32_u(q6-cQM)<<(uint(base.I64_extend_i32_u(bYQ))%64))<<(uint(base.I64_extend_i32_u(aaF&7))%64)
	aaH = bYC
	q7 = bYR
	aJ3 = dF
alc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ3 != 0 {
		goto ald
	}
	bYW = 0
	if base.B2i32(aJ2 == bYW)|base.B2i32(uint32(aJ0) < 128) == bYW {
		goto ale
	}
alf:
	bYC = aaH + aJ2
	aaE = aaE + 1
	goto ak0
ak8:
	bYF = 2
	bYG = dF - bYF
	bYH = 1
	bYI = base.I32_clz(bYG) ^ 31 - bYH
	LY = int32(uint32(bYG)>>(uint(bYI)%32)) + bYI<<(uint(bYH)%32) + bYF
	goto cy
ak9:
	bYJ = 22
	goto ala
alb:
	bYK = q6 - 6
	bYL = 1
	bYM = base.I32_clz(bYK) ^ 31 - bYL
	aaG = int32(uint32(bYK)>>(uint(bYM)%32)) + bYM<<(uint(bYL)%32) + 4
	goto dW
ald:
	bYT = int32(*(*uint8)(unsafe.Add(a, uint32(d+aaH&e))))
	cQN = int32(*(*uint8)(unsafe.Add(a, uint32(bYv+bYT))))
	bYU = q7 + cQN
	*(*int32)(unsafe.Add(a, uint32(ai))) = bYU
	bYV = h + int32(uint32(q7)>>3)
	c9P = int64(*(*uint8)(unsafe.Add(a, uint32(bYV))))
	aJ4 = 1
	c9Q = int64(*(*uint16)(unsafe.Add(a, uint32(bYw+bYT<<(uint(aJ4)%32)))))
	*(*int64)(unsafe.Add(a, uint32(bYV))) = c9P | c9Q<<(uint(base.I64_extend_i32_u(q7&7))%64)
	aaH = aaH + aJ4
	q7 = bYU
	aJ3 = aJ3 - aJ4
	goto alc
ale:
	bYX = bYD & 1023
	cQO = int32(*(*uint8)(unsafe.Add(a, uint32(bYA+bYX))))
	aaI = q7 + cQO
	*(*int32)(unsafe.Add(a, uint32(ai))) = aaI
	bYY = 3
	bYZ = h + int32(uint32(q7)>>(uint(bYY)%32))
	c9R = int64(*(*uint8)(unsafe.Add(a, uint32(bYZ))))
	c9S = int64(*(*uint16)(unsafe.Add(a, uint32(bYB+bYX<<1))))
	bY0 = 7
	*(*int64)(unsafe.Add(a, uint32(bYZ))) = c9R | c9S<<(uint(base.I64_extend_i32_u(q7&bY0))%64)
	*(*int32)(unsafe.Add(a, uint32(ai))) = aaI + int32(uint32(bYD)>>10)
	bY1 = h + int32(uint32(aaI)>>(uint(bYY)%32))
	c9T = int64(*(*uint8)(unsafe.Add(a, uint32(bY1))))
	*(*int64)(unsafe.Add(a, uint32(bY1))) = c9T | c9L<<(uint(base.I64_extend_i32_u(aaI&bY0))%64)
	goto alf
ak2:
	cQQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	bY2 = cQQ + 7
	*(*int32)(unsafe.Add(a, uint32(ai))) = bY2 & -8
	cQR = 0
	*(*uint8)(unsafe.Add(a, uint32(h+int32(uint32(bY2)>>3)))) = uint8(cQR)
	goto ak3
mI:
	c1E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 4 <= c1E {
		goto alg
	}
alh:
	E = k + 816
	Ob = k + 16
	c2T = *(*int32)(unsafe.Add(a, uint32(Ob)+56))
	c2U = *(*int32)(unsafe.Add(a, uint32(Ob)+60))
	l = k + 12
	c2V = m.G0
	bi = c2V - 32
	m.G0 = bi
	CA = *(*int32)(unsafe.Add(a, uint32(l)))
	adT = CA + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = adT
	cbf = h + int32(uint32(CA)>>3)
	c90 = int64(*(*uint8)(unsafe.Add(a, uint32(cbf))))
	*(*int64)(unsafe.Add(a, uint32(cbf))) = c90 | base.I64_extend_i32_s(l1)<<(uint(base.I64_extend_i32_u(CA&7))%64)
	if l1 != 0 {
		goto ali
	}
	m.StepsLeft = b - 1
	Fn1685(m, X, bi+24, bi+20, bi+8)
	a = m.M
	b = m.StepsLeft
	adV = 3
	adW = CA + adV
	*(*int32)(unsafe.Add(a, uint32(l))) = adW
	cbk = h + int32(uint32(adT)>>(uint(adV)%32))
	c96 = int64(*(*uint8)(unsafe.Add(a, uint32(cbk))))
	c97 = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	cbl = 7
	*(*int64)(unsafe.Add(a, uint32(cbk))) = c96 | c97<<(uint(base.I64_extend_i32_u(adT&cbl))%64)
	c2X = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	aRi = c2X + adW
	*(*int32)(unsafe.Add(a, uint32(l))) = aRi
	cbm = h + int32(uint32(adW)>>(uint(adV)%32))
	c98 = int64(*(*uint8)(unsafe.Add(a, uint32(cbm))))
	c99 = *(*int64)(unsafe.Add(a, uint32(bi)+24))
	*(*int64)(unsafe.Add(a, uint32(cbm))) = c98 | c99<<(uint(base.I64_extend_i32_u(adW&cbl))%64)
	cbn = h + int32(uint32(aRi)>>(uint(adV)%32))
	daa = int64(*(*uint8)(unsafe.Add(a, uint32(cbn))))
	*(*int64)(unsafe.Add(a, uint32(cbn))) = daa
	cbo = aRi + 1
alj:
	*(*int32)(unsafe.Add(a, uint32(l))) = cbo
	m.G0 = bi + 32
	m.StepsLeft = b - 1
	cZ = Fn1742(m, g, 11272)
	a = m.M
	b = m.StepsLeft
	c2Y = m.ExcPending
	if c2Y != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j = Fn1742(m, g, 4604)
	a = m.M
	b = m.StepsLeft
	c2Z = m.ExcPending
	if c2Z != 0 {
		goto a
	}
	c20 = *(*int32)(unsafe.Add(a, uint32(E)))
	c21 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cbp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cbq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cbr = 0
	*(*int32)(unsafe.Add(a, uint32(j)+880)) = cbr
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cbq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cbp
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c21
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c20
	*(*int32)(unsafe.Add(a, uint32(j))) = 256
	if cbq != 0 {
		goto alk
	}
	cbs = cbr
all:
	*(*int32)(unsafe.Add(a, uint32(j)+896)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+888)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+884)) = cbs
	B = j + 900
	c23 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	c24 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cbt = *(*int32)(unsafe.Add(a, uint32(E)+36))
	cbu = *(*int32)(unsafe.Add(a, uint32(E)+28))
	cbv = 0
	*(*int32)(unsafe.Add(a, uint32(B)+880)) = cbv
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cbu
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cbt
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c24
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c23
	*(*int32)(unsafe.Add(a, uint32(B))) = 704
	if cbu != 0 {
		goto alm
	}
	cbw = cbv
aln:
	*(*int32)(unsafe.Add(a, uint32(B)+896)) = 0
	*(*int64)(unsafe.Add(a, uint32(B)+888)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+884)) = cbw
	s = j + 1800
	c26 = *(*int32)(unsafe.Add(a, uint32(E)+48))
	c27 = *(*int32)(unsafe.Add(a, uint32(E)+56))
	cbx = *(*int32)(unsafe.Add(a, uint32(E)+60))
	cby = *(*int32)(unsafe.Add(a, uint32(E)+52))
	cbz = 0
	*(*int32)(unsafe.Add(a, uint32(s)+880)) = cbz
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = cby
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cbx
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c27
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c26
	*(*int32)(unsafe.Add(a, uint32(s))) = c2U
	if cby != 0 {
		goto alo
	}
	cbA = cbz
alp:
	*(*int32)(unsafe.Add(a, uint32(s)+896)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+888)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+884)) = cbA
	m.StepsLeft = b - 1
	Fn1678(m, j, cZ, l, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1678(m, B, cZ, l, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1678(m, s, cZ, l, h)
	a = m.M
	b = m.StepsLeft
	adX = *(*int32)(unsafe.Add(a, uint32(l)))
	aRj = adX + 2
	*(*int32)(unsafe.Add(a, uint32(l))) = aRj
	cbB = 3
	cbC = h + int32(uint32(adX)>>(uint(cbB)%32))
	dab = int64(*(*uint8)(unsafe.Add(a, uint32(cbC))))
	dac = int64(*(*uint32)(unsafe.Add(a, uint32(Ob)+48)))
	cbD = 7
	*(*int64)(unsafe.Add(a, uint32(cbC))) = dab | dac<<(uint(base.I64_extend_i32_u(adX&cbD))%64)
	cbE = adX + 6
	*(*int32)(unsafe.Add(a, uint32(l))) = cbE
	cbF = h + int32(uint32(aRj)>>(uint(cbB)%32))
	dad = int64(*(*uint8)(unsafe.Add(a, uint32(cbF))))
	c29 = *(*int32)(unsafe.Add(a, uint32(Ob)+52))
	c3a = *(*int32)(unsafe.Add(a, uint32(Ob)+48))
	*(*int64)(unsafe.Add(a, uint32(cbF))) = dad | base.I64_extend_i32_u(int32(uint32(c29)>>(uint(c3a)%32)))<<(uint(base.I64_extend_i32_u(aRj&cbD))%64)
	aRk = 0
	adY = cbE
alq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3b = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(aRk) < uint32(c3b) {
		goto alr
	}
	adZ = j + 2700
	cbI = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if cbI == 0 {
		goto als
	}
	c3e = *(*int32)(unsafe.Add(a, uint32(E)+72))
	c3f = *(*int32)(unsafe.Add(a, uint32(E)+92))
	m.StepsLeft = b - 1
	Fn1680(m, g, adZ, c3e, cbI, c3f, cZ, l, h)
	a = m.M
	b = m.StepsLeft
	c3g = m.ExcPending
	if c3g != 0 {
		goto a
	}
alt:
	ad4 = j + 2700
	cbZ = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if cbZ == 0 {
		goto alu
	}
	c3j = *(*int32)(unsafe.Add(a, uint32(E)+80))
	c3k = *(*int32)(unsafe.Add(a, uint32(E)+108))
	m.StepsLeft = b - 1
	Fn1680(m, g, ad4, c3j, cbZ, c3k, cZ, l, h)
	a = m.M
	b = m.StepsLeft
	c3l = m.ExcPending
	if c3l != 0 {
		goto a
	}
alv:
	cci = CP << 9
	c3m = *(*int32)(unsafe.Add(a, uint32(E)+88))
	ccj = *(*int32)(unsafe.Add(a, uint32(E)+92))
	c3n = *(*int32)(unsafe.Add(a, uint32(j)))
	aRD = ccj * c3n
	if aRD == 0 {
		goto alw
	}
	m.StepsLeft = b - 1
	c3o = Fn1742(m, g, aRD)
	a = m.M
	b = m.StepsLeft
	c3p = m.ExcPending
	if c3p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+892)) = c3o
	m.StepsLeft = b - 1
	c3q = Fn1742(m, g, aRD<<1)
	a = m.M
	b = m.StepsLeft
	c3r = m.ExcPending
	if c3r != 0 {
		goto a
	}
	ccl = c3q
alx:
	*(*int32)(unsafe.Add(a, uint32(j)+896)) = ccl
	aRE = c3m
	ad9 = 0
aly:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad9 != ccj {
		goto alz
	}
	c3u = *(*int32)(unsafe.Add(a, uint32(E)+96))
	ccp = *(*int32)(unsafe.Add(a, uint32(E)+100))
	c3v = *(*int32)(unsafe.Add(a, uint32(B)))
	aRF = ccp * c3v
	if aRF == 0 {
		goto alA
	}
	m.StepsLeft = b - 1
	c3w = Fn1742(m, g, aRF)
	a = m.M
	b = m.StepsLeft
	c3x = m.ExcPending
	if c3x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+1792)) = c3w
	m.StepsLeft = b - 1
	c3y = Fn1742(m, g, aRF<<1)
	a = m.M
	b = m.StepsLeft
	c3z = m.ExcPending
	if c3z != 0 {
		goto a
	}
	ccr = c3y
alB:
	*(*int32)(unsafe.Add(a, uint32(j)+1796)) = ccr
	aRG = c3u
	aea = 0
alC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aea != ccp {
		goto alD
	}
	c3C = *(*int32)(unsafe.Add(a, uint32(E)+104))
	ccv = *(*int32)(unsafe.Add(a, uint32(E)+108))
	c3D = *(*int32)(unsafe.Add(a, uint32(s)))
	aRH = ccv * c3D
	if aRH == 0 {
		goto alE
	}
	m.StepsLeft = b - 1
	c3E = Fn1742(m, g, aRH)
	a = m.M
	b = m.StepsLeft
	c3F = m.ExcPending
	if c3F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+2692)) = c3E
	m.StepsLeft = b - 1
	c3G = Fn1742(m, g, aRH<<1)
	a = m.M
	b = m.StepsLeft
	c3H = m.ExcPending
	if c3H != 0 {
		goto a
	}
	ccx = c3G
alF:
	*(*int32)(unsafe.Add(a, uint32(j)+2696)) = ccx
	aRI = c3C
	aeb = 0
alG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aeb != ccv {
		goto alH
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, cZ)
	a = m.M
	b = m.StepsLeft
	c3K = m.ExcPending
	if c3K != 0 {
		goto a
	}
	aRJ = aJi
	aRK = ay
	aRL = aJh
	aec = 0
alI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aec != t {
		goto alJ
	}
	m.StepsLeft = b - 1
	Fn1684(m, g, s)
	a = m.M
	b = m.StepsLeft
	c5a = m.ExcPending
	if c5a != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1684(m, g, B)
	a = m.M
	b = m.StepsLeft
	c5b = m.ExcPending
	if c5b != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1684(m, g, j)
	a = m.M
	b = m.StepsLeft
	c5c = m.ExcPending
	if c5c != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, j)
	a = m.M
	b = m.StepsLeft
	c5d = m.ExcPending
	if c5d != 0 {
		goto a
	}
	if l1 != 0 {
		goto alK
	}
alL:
	m.StepsLeft = b - 1
	Fn1673(m, g, E)
	a = m.M
	b = m.StepsLeft
	c5g = m.ExcPending
	if c5g != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1673(m, g, aaJ)
	a = m.M
	b = m.StepsLeft
	c5h = m.ExcPending
	if c5h != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1673(m, g, aaK)
	a = m.M
	b = m.StepsLeft
	c5i = m.ExcPending
	if c5i != 0 {
		goto a
	}
	c5j = *(*int32)(unsafe.Add(a, uint32(k)+888))
	m.StepsLeft = b - 1
	Fn1743(m, g, c5j)
	a = m.M
	b = m.StepsLeft
	c5k = m.ExcPending
	if c5k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+888)) = 0
	c5l = *(*int32)(unsafe.Add(a, uint32(k)+896))
	m.StepsLeft = b - 1
	Fn1743(m, g, c5l)
	a = m.M
	b = m.StepsLeft
	c5m = m.ExcPending
	if c5m != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+896)) = 0
	c5n = *(*int32)(unsafe.Add(a, uint32(k)+904))
	m.StepsLeft = b - 1
	Fn1743(m, g, c5n)
	a = m.M
	b = m.StepsLeft
	c5o = m.ExcPending
	if c5o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+904)) = 0
	c5p = *(*int32)(unsafe.Add(a, uint32(k)+912))
	m.StepsLeft = b - 1
	Fn1743(m, g, c5p)
	a = m.M
	b = m.StepsLeft
	c5q = m.ExcPending
	if c5q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+912)) = 0
	c5r = *(*int32)(unsafe.Add(a, uint32(k)+920))
	m.StepsLeft = b - 1
	Fn1743(m, g, c5r)
	a = m.M
	b = m.StepsLeft
	c5s = m.ExcPending
	if c5s != 0 {
		goto a
	}
	goto dT
ajL:
	aJ6 = 1
	cQT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cQT == 0 {
		goto alM
	}
	q9 = aJ6
	aKr = LZ
alN:
	C = k + 816
	bZt = 0
	m.StepsLeft = b - 1
	r = Fn1742(m, g, 12368)
	a = m.M
	b = m.StepsLeft
	cRf = m.ExcPending
	if cRf != 0 {
		goto a
	}
	if q9 != 1 {
		goto alO
	}
	aKv = bZt
	aKw = t
	aKx = aw
alP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aKw != 0 {
		goto alQ
	}
	aKy = 0
	*(*int32)(unsafe.Add(a, uint32(r)+2152)) = aKy
	*(*int32)(unsafe.Add(a, uint32(r)+2120)) = aKy
	*(*int64)(unsafe.Add(a, uint32(r)+2112)) = 512
	bZu = k + 908
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bZu
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aKy
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4645744490609377280
	*(*int64)(unsafe.Add(a, uint32(r))) = 2199023255808
	Mc = int32(uint32(aKv) >> 9)
	Md = Mc + 1
	aKz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if uint32(aKz) <= uint32(Mc) {
		goto alR
	}
alS:
	aKA = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if uint32(aKA) <= uint32(Mc) {
		goto alT
	}
alU:
	cRq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(cRq)+4)) = Md
	bZE = 257
	if uint32(bZE) <= uint32(Md) {
		goto alV
	}
	aKB = Md
alW:
	*(*int32)(unsafe.Add(a, uint32(bZu))) = aKB
	m.StepsLeft = b - 1
	aaX = Fn1742(m, g, aKB*1040)
	a = m.M
	b = m.StepsLeft
	cRr = m.ExcPending
	if cRr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+904))) = aaX
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aaX
	base.MemoryFill(m, aaX, int32(0), int32(1028))
	*(*int64)(unsafe.Add(a, uint32(aaX)+1032)) = 9218868437227405312
	*(*int64)(unsafe.Add(a, uint32(r)+2124)) = 0
	aaY = r + 2160
	m.StepsLeft = b - 1
	Fn1747(m, g, aaY, t, k+840, k+912, k+916)
	a = m.M
	b = m.StepsLeft
	cRs = m.ExcPending
	if cRs != 0 {
		goto a
	}
	aKC = r + 7904
	m.StepsLeft = b - 1
	Fn1748(m, g, aKC, t, k+864, k+920, k+924)
	a = m.M
	b = m.StepsLeft
	cRt = m.ExcPending
	if cRt != 0 {
		goto a
	}
	aaZ = 0
	bZF = ay
alX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aaZ == t {
		goto alY
	}
	aa0 = aw + aaZ<<4
	cRu = int32(*(*uint16)(unsafe.Add(a, uint32(aa0)+14)))
	cRv = *(*int32)(unsafe.Add(a, uint32(aa0)+4))
	cRw = *(*int32)(unsafe.Add(a, uint32(aa0)))
	bZG = int32(*(*uint16)(unsafe.Add(a, uint32(aa0)+12)))
	cRx = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	aKD = 1
	bZH = cRx + aKD
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20]))) = bZH
	cRy = *(*int32)(unsafe.Add(a, uint32(aaY)+24))
	cRz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	aKE = cRy + cRz*2832
	cRA = *(*int32)(unsafe.Add(a, uint32(aKE)+2816))
	*(*int32)(unsafe.Add(a, uint32(aKE)+2816)) = cRA + aKD
	bZI = aKE + bZG<<2
	cRB = *(*int32)(unsafe.Add(a, uint32(bZI)))
	*(*int32)(unsafe.Add(a, uint32(bZI))) = cRB + aKD
	cRC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	if cRC == bZH {
		goto alZ
	}
al0:
	aKF = cRw
	aa1 = bZF
al1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aKF != 0 {
		goto al2
	}
	bZM = cRv & 33554431
	bZN = 0
	if base.B2i32(bZM == bZN)|base.B2i32(uint32(bZG) < 128) == bZN {
		goto al3
	}
al4:
	aaZ = aaZ + 1
	bZF = bZM + aa1
	goto alX
alM:
	m.StepsLeft = b - 1
	dG = Fn1742(m, g, 1792)
	a = m.M
	b = m.StepsLeft
	cQU = m.ExcPending
	if cQU != 0 {
		goto a
	}
	if uint32(X) < 64 {
		BY = aJ6
		BZ = LZ
		goto as
	}
	bY3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bY3 < 5 {
		BY = aJ6
		BZ = LZ
		goto as
	}
	bY4 = ay + X
	cQV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(cQV) < 1048576 {
		goto mJ
	}
	bY5 = 0
	base.MemoryFill(m, dG, bY5, int32(1792))
	BX = ay
	aJ7 = bY5
al5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY6 = BX - -64
	if uint32(bY6) <= uint32(bY4) {
		goto al6
	}
	aKc = dG
	aKd = 32
	aS9 = float64(0)
	L0 = 0
al7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aKd == 0 {
		goto al8
	}
	aaN = *(*int32)(unsafe.Add(a, uint32(aKc)))
	cfx = base.F64_convert_i32_u(aaN)
	if uint32(aaN) <= 255 {
		goto al9
	}
	m.StepsLeft = b - 1
	dbU = Fn26200(m, cfx)
	a = m.M
	b = m.StepsLeft
	cfy = dbU
ama:
	aKc = aKc + 4
	aKd = aKd - 1
	aS9 = base.F64_add(aS9, base.F64_mul(cfy, cfx))
	L0 = L0 + aaN
	goto al7
as:
	m.StepsLeft = b - 1
	Fn1743(m, g, dG)
	a = m.M
	b = m.StepsLeft
	cRe = m.ExcPending
	if cRe != 0 {
		goto a
	}
	q9 = BY
	aKr = BZ
	goto alN
mJ:
	base.MemoryFill(m, dG, int32(0), int32(36))
	aaQ = ay
	aKg = ay + 1
amb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZe = aaQ - -64
	if uint32(bZe) <= uint32(bY4) {
		goto amc
	}
	bZl = 0
	*(*int32)(unsafe.Add(a, uint32(k)+1880)) = bZl
	aeQ = 0
	*(*int64)(unsafe.Add(a, uint32(k)+1872)) = aeQ
	*(*int64)(unsafe.Add(a, uint32(k)+1856)) = aeQ
	*(*int64)(unsafe.Add(a, uint32(k)+1848)) = aeQ
	*(*int64)(unsafe.Add(a, uint32(k)+1840)) = aeQ
	aKh = dG
	q8 = bZl
amd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q8 != 9 {
		goto ame
	}
	cfF = float64(0)
	bZr = 0
	aKi = k + 1872
	aKj = 3
	aTc = cfF
	L3 = bZr
amf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aKj == 0 {
		goto amg
	}
	aaS = *(*int32)(unsafe.Add(a, uint32(aKi)))
	cfI = base.F64_convert_i32_u(aaS)
	if uint32(aaS) <= 255 {
		goto amh
	}
	m.StepsLeft = b - 1
	db2 = Fn26200(m, cfI)
	a = m.M
	b = m.StepsLeft
	cfJ = db2
ami:
	aKi = aKi + 4
	aKj = aKj - 1
	aTc = base.F64_add(aTc, base.F64_mul(cfJ, cfI))
	L3 = L3 + aaS
	goto amf
al6:
	cQW = int32(*(*uint8)(unsafe.Add(a, uint32(d+BX&e))))
	cQX = int32(*(*uint8)(unsafe.Add(a, uint32(d+(BX+1)&e))))
	aJ9 = cQX
	aKa = 0
	aKb = cQW
	aJ8 = aJ9
	aaL = aKa
	bY7 = aKb
amj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY8 = aaL + BX + 2
	if !(uint32(bY8) < uint32(bY6)) {
		BX = BX + 4096
		aJ7 = aaL + aJ7
		goto al5
	}
	bY9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bY8&e))))
	aaM = 1
	bZa = int32(uint32(bY9)>>(uint(aaM)%32)) & 124
	bZb = dG + bZa
	cQY = *(*int32)(unsafe.Add(a, uint32(bZb)))
	*(*int32)(unsafe.Add(a, uint32(bZb))) = cQY + aaM
	bZc = 255
	cQZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY7&bZc)+uint32(_consts[23]))))
	cQ0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ8&bZc)+uint32(_consts[24]))))
	cQ1 = *(*int32)(unsafe.Add(a, uint32((cQZ|cQ0)<<2)+uint32(_consts[25])))
	bZd = dG + 128 + cQ1<<7&32640 + bZa
	cQ2 = *(*int32)(unsafe.Add(a, uint32(bZd)))
	*(*int32)(unsafe.Add(a, uint32(bZd))) = cQ2 + aaM
	aJ9 = bY9
	aKa = aaL + aaM
	aKb = aJ8
	aJ8 = aJ9
	aaL = aKa
	bY7 = aKb
	goto amj
amk:
	aaO = 128
	aTa = float64(0)
aml:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aaO != 1792 {
		goto amm
	}
	cfD = base.F64_div(float64(1), base.F64_convert_i32_u(aJ7))
	cfE = base.F64_mul(cfD, aTa)
	if base.F64_gt(cfE, float64(3))|base.F64_lt(base.F64_sub(base.F64_mul(cfD, base.F64_sub(base.F64_mul(cfw, cfv), aS9)), cfE), float64(0.2)) != 0 {
		goto mJ
	}
	BY = 13
	BZ = 9414784
	goto as
al8:
	cfv = base.F64_convert_i32_u(L0)
	if uint32(L0) <= 255 {
		goto amn
	}
	m.StepsLeft = b - 1
	dbS = Fn26200(m, cfv)
	a = m.M
	b = m.StepsLeft
	cfw = dbS
amo:
	goto amk
amn:
	dbR = *(*float64)(unsafe.Add(a, uint32(L0<<3)+uint32(_consts[9])))
	cfw = dbR
	goto amo
al9:
	dbT = *(*float64)(unsafe.Add(a, uint32(aaN<<3)+uint32(_consts[9])))
	cfy = dbT
	goto ama
amm:
	aKe = aaO + dG
	aKf = 32
	aTb = float64(0)
	L1 = 0
amp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aKf == 0 {
		goto amq
	}
	aaP = *(*int32)(unsafe.Add(a, uint32(aKe)))
	cfB = base.F64_convert_i32_u(aaP)
	if uint32(aaP) <= 255 {
		goto amr
	}
	m.StepsLeft = b - 1
	dbY = Fn26200(m, cfB)
	a = m.M
	b = m.StepsLeft
	cfC = dbY
ams:
	aKe = aKe + 4
	aKf = aKf - 1
	aTb = base.F64_add(aTb, base.F64_mul(cfC, cfB))
	L1 = L1 + aaP
	goto amp
amt:
	aaO = aaO + 128
	aTa = base.F64_add(aTa, base.F64_sub(base.F64_mul(cfA, cfz), aTb))
	goto aml
amq:
	cfz = base.F64_convert_i32_u(L1)
	if uint32(L1) <= 255 {
		goto amu
	}
	m.StepsLeft = b - 1
	dbW = Fn26200(m, cfz)
	a = m.M
	b = m.StepsLeft
	cfA = dbW
amv:
	goto amt
amu:
	dbV = *(*float64)(unsafe.Add(a, uint32(L1<<3)+uint32(_consts[9])))
	cfA = dbV
	goto amv
amr:
	dbX = *(*float64)(unsafe.Add(a, uint32(aaP<<3)+uint32(_consts[9])))
	cfC = dbX
	goto ams
amc:
	cQ3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aaQ&e))))
	bZf = int32(uint32(cQ3)>>4)&12 + 9414768
	aaR = aKg
amw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !(uint32(aaR) < uint32(bZe)) {
		bZk = 4096
		aaQ = aaQ + bZk
		aKg = aKg + bZk
		goto amb
	}
	cQ4 = *(*int32)(unsafe.Add(a, uint32(bZf)))
	bZg = 12
	cQ5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aaR&e))))
	bZh = int32(uint32(cQ5)>>4) & bZg
	cQ6 = *(*int32)(unsafe.Add(a, uint32(bZh)+uint32(_consts[26])))
	bZi = dG + cQ4*bZg + cQ6<<2
	cQ7 = *(*int32)(unsafe.Add(a, uint32(bZi)))
	bZj = 1
	*(*int32)(unsafe.Add(a, uint32(bZi))) = cQ7 + bZj
	bZf = bZh + 9414768
	aaR = aaR + bZj
	goto amw
ame:
	cQ8 = base.I32_rem_u_s(q8&255, int32(3))
	bZm = k + 1872 + cQ8<<2
	bZn = *(*int32)(unsafe.Add(a, uint32(aKh)))
	cQ9 = *(*int32)(unsafe.Add(a, uint32(bZm)))
	*(*int32)(unsafe.Add(a, uint32(bZm))) = bZn + cQ9
	bZo = 6
	if uint32(q8) < uint32(bZo) {
		goto amx
	}
	bZp = q8 - bZo
amy:
	bZq = k + 1840 + bZp<<2
	cRa = *(*int32)(unsafe.Add(a, uint32(bZq)))
	*(*int32)(unsafe.Add(a, uint32(bZq))) = bZn + cRa
	aKh = aKh + 4
	q8 = q8 + 1
	goto amd
amx:
	bZp = q8
	goto amy
amz:
	bZs = k + 1840
	aKk = bZs
	aKl = 3
	aTd = float64(0)
	L8 = 0
amA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aKl == 0 {
		goto amB
	}
	aaT = *(*int32)(unsafe.Add(a, uint32(aKk)))
	cfM = base.F64_convert_i32_u(aaT)
	if uint32(aaT) <= 255 {
		goto amC
	}
	m.StepsLeft = b - 1
	db6 = Fn26200(m, cfM)
	a = m.M
	b = m.StepsLeft
	cfN = db6
amD:
	aKk = aKk + 4
	aKl = aKl - 1
	aTd = base.F64_add(aTd, base.F64_mul(cfN, cfM))
	L8 = L8 + aaT
	goto amA
amg:
	cfG = base.F64_convert_i32_u(L3)
	if uint32(L3) <= 255 {
		goto amE
	}
	m.StepsLeft = b - 1
	db0 = Fn26200(m, cfG)
	a = m.M
	b = m.StepsLeft
	cfH = db0
amF:
	goto amz
amE:
	dbZ = *(*float64)(unsafe.Add(a, uint32(L3<<3)+uint32(_consts[9])))
	cfH = dbZ
	goto amF
amh:
	db1 = *(*float64)(unsafe.Add(a, uint32(aaS<<3)+uint32(_consts[9])))
	cfJ = db1
	goto ami
amG:
	aKm = bZs | 12
	aKn = 3
	aTe = float64(0)
	Ma = 0
amH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aKn == 0 {
		goto amI
	}
	aaU = *(*int32)(unsafe.Add(a, uint32(aKm)))
	cfQ = base.F64_convert_i32_u(aaU)
	if uint32(aaU) <= 255 {
		goto amJ
	}
	m.StepsLeft = b - 1
	dca = Fn26200(m, cfQ)
	a = m.M
	b = m.StepsLeft
	cfR = dca
amK:
	aKm = aKm + 4
	aKn = aKn - 1
	aTe = base.F64_add(aTe, base.F64_mul(cfR, cfQ))
	Ma = Ma + aaU
	goto amH
amB:
	cfK = base.F64_convert_i32_u(L8)
	if uint32(L8) <= 255 {
		goto amL
	}
	m.StepsLeft = b - 1
	db4 = Fn26200(m, cfK)
	a = m.M
	b = m.StepsLeft
	cfL = db4
amM:
	goto amG
amL:
	db3 = *(*float64)(unsafe.Add(a, uint32(L8<<3)+uint32(_consts[9])))
	cfL = db3
	goto amM
amC:
	db5 = *(*float64)(unsafe.Add(a, uint32(aaT<<3)+uint32(_consts[9])))
	cfN = db5
	goto amD
amN:
	aaV = bZr
	aTf = cfF
amO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aaV != 36 {
		goto amP
	}
	cRb = *(*int32)(unsafe.Add(a, uint32(k)+1880))
	cRc = *(*int32)(unsafe.Add(a, uint32(k)+1876))
	cRd = *(*int32)(unsafe.Add(a, uint32(k)+1872))
	aTh = base.F64_div(float64(1), base.F64_convert_i32_u(cRb+(cRc+cRd)))
	aTi = base.F64_mul(base.F64_sub(base.F64_mul(cfH, cfG), aTc), aTh)
	if uint32(bY3) < 7 {
		goto amQ
	}
	aTj = base.F64_mul(aTf, aTh)
amR:
	cfW = base.F64_mul(base.F64_add(base.F64_sub(base.F64_mul(cfL, cfK), aTd), base.F64_sub(base.F64_mul(cfP, cfO), aTe)), aTh)
	cfX = float64(0.2)
	aKq = 0
	if base.B2i32(base.F64_lt(base.F64_sub(aTi, cfW), cfX) == aKq)|base.B2i32(base.F64_lt(base.F64_sub(aTi, aTj), cfX) == aKq) == aKq {
		goto amS
	}
	if base.F64_lt(base.F64_sub(cfW, aTj), float64(0.02)) != 0 {
		goto amT
	}
	BY = 3
	BZ = 9415040
	goto as
amI:
	cfO = base.F64_convert_i32_u(Ma)
	if uint32(Ma) <= 255 {
		goto amU
	}
	m.StepsLeft = b - 1
	db8 = Fn26200(m, cfO)
	a = m.M
	b = m.StepsLeft
	cfP = db8
amV:
	goto amN
amU:
	db7 = *(*float64)(unsafe.Add(a, uint32(Ma<<3)+uint32(_consts[9])))
	cfP = db7
	goto amV
amJ:
	db9 = *(*float64)(unsafe.Add(a, uint32(aaU<<3)+uint32(_consts[9])))
	cfR = db9
	goto amK
amP:
	aKo = aaV + dG
	aKp = 3
	aTg = float64(0)
	Mb = 0
amW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aKp == 0 {
		goto amX
	}
	aaW = *(*int32)(unsafe.Add(a, uint32(aKo)))
	cfU = base.F64_convert_i32_u(aaW)
	if uint32(aaW) <= 255 {
		goto amY
	}
	m.StepsLeft = b - 1
	dce = Fn26200(m, cfU)
	a = m.M
	b = m.StepsLeft
	cfV = dce
amZ:
	aKo = aKo + 4
	aKp = aKp - 1
	aTg = base.F64_add(aTg, base.F64_mul(cfV, cfU))
	Mb = Mb + aaW
	goto amW
am0:
	aaV = aaV + 12
	aTf = base.F64_add(aTf, base.F64_sub(base.F64_mul(cfT, cfS), aTg))
	goto amO
amX:
	cfS = base.F64_convert_i32_u(Mb)
	if uint32(Mb) <= 255 {
		goto am1
	}
	m.StepsLeft = b - 1
	dcc = Fn26200(m, cfS)
	a = m.M
	b = m.StepsLeft
	cfT = dcc
am2:
	goto am0
am1:
	dcb = *(*float64)(unsafe.Add(a, uint32(Mb<<3)+uint32(_consts[9])))
	cfT = dcb
	goto am2
amY:
	dcd = *(*float64)(unsafe.Add(a, uint32(aaW<<3)+uint32(_consts[9])))
	cfV = dcd
	goto amZ
amQ:
	aTj = base.F64_mul(aTi, float64(10))
	goto amR
amS:
	BY = 1
	BZ = 0
	goto as
amT:
	BY = 2
	BZ = 9415296
	goto as
mK:
	m.StepsLeft = b - 1
	Fn1743(m, g, r)
	a = m.M
	b = m.StepsLeft
	cSw = m.ExcPending
	if cSw != 0 {
		goto a
	}
	goto mI
alY:
	aK6 = 1
	m.StepsLeft = b - 1
	Fn1754(m, r, aK6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1752(m, aaY, aK6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1753(m, aKC, aK6)
	a = m.M
	b = m.StepsLeft
	goto mK
am3:
	aKK = 0
	*(*int32)(unsafe.Add(a, uint32(r)+272)) = aKK
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aKK
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 512
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aKK
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 4645744490609377280
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 512
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q9
	bZQ = 256
	*(*int32)(unsafe.Add(a, uint32(r))) = bZQ
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = k + 908
	bZR = base.I32_div_u_s(bZQ, q9)
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bZR
	Mg = int32(uint32(aKt) >> 9)
	bZS = 1
	Mh = Mg + bZS
	bZT = bZR + bZS
	aKL = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if uint32(aKL) <= uint32(Mg) {
		goto am4
	}
am5:
	aKM = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if uint32(aKM) <= uint32(Mg) {
		goto am6
	}
am7:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Mh
	if uint32(Mh) < uint32(bZT) {
		goto am8
	}
	bZ3 = bZT
am9:
	aKN = bZ3 * q9
	*(*int32)(unsafe.Add(a, uint32(C)+92)) = aKN
	if aKN != 0 {
		goto ana
	}
	aa2 = 0
anb:
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = aa2
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = aa2
	aKO = q9
	aa3 = aa2
anc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aKO != 0 {
		goto and
	}
	*(*int64)(unsafe.Add(a, uint32(r)+52)) = 0
	aa4 = r + 2160
	m.StepsLeft = b - 1
	Fn1747(m, g, aa4, t, k+840, k+912, k+916)
	a = m.M
	b = m.StepsLeft
	cR0 = m.ExcPending
	if cR0 != 0 {
		goto a
	}
	aKP = r + 7904
	m.StepsLeft = b - 1
	Fn1748(m, g, aKP, t, k+864, k+920, k+924)
	a = m.M
	b = m.StepsLeft
	cR1 = m.ExcPending
	if cR1 != 0 {
		goto a
	}
	aa5 = 0
	bZ4 = aJi
	bZ5 = aJh
	aKQ = ay
ane:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa5 != t {
		goto anf
	}
	m.StepsLeft = b - 1
	Fn1751(m, r, g, 1)
	a = m.M
	b = m.StepsLeft
	cSr = m.ExcPending
	if cSr != 0 {
		goto a
	}
	b0m = 1
	m.StepsLeft = b - 1
	Fn1752(m, aa4, b0m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1753(m, aKP, b0m)
	a = m.M
	b = m.StepsLeft
	aK3 = *(*int32)(unsafe.Add(a, uint32(C)))
	b0n = aK3 << 6
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = b0n
	b0o = 0
	if b0n == b0o {
		goto ang
	}
	m.StepsLeft = b - 1
	cSs = Fn1742(m, g, aK3<<8)
	a = m.M
	b = m.StepsLeft
	cSt = m.ExcPending
	if cSt != 0 {
		goto a
	}
	cSu = *(*int32)(unsafe.Add(a, uint32(C)))
	aK4 = cSs
	b0p = cSu
anh:
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = aK4
	aa8 = b0o
	aK5 = aK4
ani:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa8 == b0p {
		goto mK
	}
	Mk = 0
anj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Mk != 256 {
		goto ank
	}
	aa8 = aa8 + 1
	aK5 = aK5 + 256
	goto ani
alO:
	aKs = aw
	aKt = bZt
	aKu = t
anl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aKu == 0 {
		goto am3
	}
	cRg = *(*int32)(unsafe.Add(a, uint32(aKs)))
	aKs = aKs + 16
	aKt = cRg + aKt
	aKu = aKu - 1
	goto anl
alQ:
	cRh = *(*int32)(unsafe.Add(a, uint32(aKx)))
	aKv = cRh + aKv
	aKw = aKw - 1
	aKx = aKx + 16
	goto alP
alR:
	if aKz != 0 {
		goto anm
	}
	bZv = Md
ann:
	Me = bZv
ano:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Me) <= uint32(Mc) {
		Me = Me << 1
		goto ano
	}
	m.StepsLeft = b - 1
	bZw = Fn1742(m, g, Me)
	a = m.M
	b = m.StepsLeft
	cRi = m.ExcPending
	if cRi != 0 {
		goto a
	}
	bZx = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bZy = 0
	bZz = base.B2i32(bZx == bZy)
	if bZz|bZz == bZy {
		goto anp
	}
anq:
	cRk = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	Fn1743(m, g, cRk)
	a = m.M
	b = m.StepsLeft
	cRl = m.ExcPending
	if cRl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = Me
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bZw
	goto alS
anm:
	bZv = aKz
	goto ann
anp:
	cRj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	base.MemoryCopy(m, bZw, cRj, bZx)
	goto anq
alT:
	if aKA != 0 {
		goto anr
	}
	bZA = Md
ans:
	Mf = bZA
ant:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Mf) <= uint32(Mc) {
		Mf = Mf << 1
		goto ant
	}
	m.StepsLeft = b - 1
	bZB = Fn1742(m, g, Mf<<2)
	a = m.M
	b = m.StepsLeft
	cRm = m.ExcPending
	if cRm != 0 {
		goto a
	}
	bZC = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bZC == 0 {
		goto mL
	}
	bZD = bZC << 2
	if bZD == 0 {
		goto mL
	}
	cRn = *(*int32)(unsafe.Add(a, uint32(C)+12))
	base.MemoryCopy(m, bZB, cRn, bZD)
mL:
	cRo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	Fn1743(m, g, cRo)
	a = m.M
	b = m.StepsLeft
	cRp = m.ExcPending
	if cRp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = Mf
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bZB
	goto alU
anr:
	bZA = aKA
	goto ans
alV:
	aKB = bZE
	goto alW
alZ:
	m.StepsLeft = b - 1
	Fn1752(m, aaY, 0)
	a = m.M
	b = m.StepsLeft
	goto al0
al2:
	cRD = int32(*(*uint8)(unsafe.Add(a, uint32(d+aa1&e))))
	cRE = *(*int32)(unsafe.Add(a, uint32(r)+2116))
	aKG = 1
	bZJ = cRE + aKG
	*(*int32)(unsafe.Add(a, uint32(r)+2116)) = bZJ
	cRF = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cRG = *(*int32)(unsafe.Add(a, uint32(r)+2120))
	aKH = cRF + cRG*1040
	cRH = *(*int32)(unsafe.Add(a, uint32(aKH)+1024))
	*(*int32)(unsafe.Add(a, uint32(aKH)+1024)) = cRH + aKG
	bZK = aKH + cRD<<2
	cRI = *(*int32)(unsafe.Add(a, uint32(bZK)))
	*(*int32)(unsafe.Add(a, uint32(bZK))) = cRI + aKG
	cRJ = *(*int32)(unsafe.Add(a, uint32(r)+2112))
	if cRJ == bZJ {
		goto anu
	}
anv:
	bZL = 1
	aKF = aKF - bZL
	aa1 = aa1 + bZL
	goto al1
anu:
	m.StepsLeft = b - 1
	Fn1754(m, r, 0)
	a = m.M
	b = m.StepsLeft
	goto anv
al3:
	cRK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	aKI = 1
	bZO = cRK + aKI
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = bZO
	cRL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	cRM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	aKJ = cRL + cRM*2192
	cRN = *(*int32)(unsafe.Add(a, uint32(aKJ)+2176))
	*(*int32)(unsafe.Add(a, uint32(aKJ)+2176)) = cRN + aKI
	bZP = aKJ + cRu&1023<<2
	cRO = *(*int32)(unsafe.Add(a, uint32(bZP)))
	*(*int32)(unsafe.Add(a, uint32(bZP))) = cRO + aKI
	cRP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	if cRP == bZO {
		goto anw
	}
anx:
	goto al4
anw:
	m.StepsLeft = b - 1
	Fn1753(m, aKC, 0)
	a = m.M
	b = m.StepsLeft
	goto anx
am4:
	if aKL != 0 {
		goto anz
	}
	bZU = Mh
anA:
	Mi = bZU
anB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Mi) <= uint32(Mg) {
		Mi = Mi << 1
		goto anB
	}
	m.StepsLeft = b - 1
	bZV = Fn1742(m, g, Mi)
	a = m.M
	b = m.StepsLeft
	cRQ = m.ExcPending
	if cRQ != 0 {
		goto a
	}
	bZW = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bZX = 0
	bZY = base.B2i32(bZW == bZX)
	if bZY|bZY == bZX {
		goto anC
	}
anD:
	cRS = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.StepsLeft = b - 1
	Fn1743(m, g, cRS)
	a = m.M
	b = m.StepsLeft
	cRT = m.ExcPending
	if cRT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = Mi
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bZV
	goto am5
anz:
	bZU = aKL
	goto anA
anC:
	cRR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	base.MemoryCopy(m, bZV, cRR, bZW)
	goto anD
am6:
	if aKM != 0 {
		goto anE
	}
	bZZ = Mh
anF:
	Mj = bZZ
anG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Mj) <= uint32(Mg) {
		Mj = Mj << 1
		goto anG
	}
	m.StepsLeft = b - 1
	bZ0 = Fn1742(m, g, Mj<<2)
	a = m.M
	b = m.StepsLeft
	cRU = m.ExcPending
	if cRU != 0 {
		goto a
	}
	bZ1 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bZ1 == 0 {
		goto mM
	}
	bZ2 = bZ1 << 2
	if bZ2 == 0 {
		goto mM
	}
	cRV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	base.MemoryCopy(m, bZ0, cRV, bZ2)
mM:
	cRW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.StepsLeft = b - 1
	Fn1743(m, g, cRW)
	a = m.M
	b = m.StepsLeft
	cRX = m.ExcPending
	if cRX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = Mj
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bZ0
	goto am7
anE:
	bZZ = aKM
	goto anF
am8:
	bZ3 = Mh
	goto am9
ana:
	m.StepsLeft = b - 1
	cRY = Fn1742(m, g, aKN*1040)
	a = m.M
	b = m.StepsLeft
	cRZ = m.ExcPending
	if cRZ != 0 {
		goto a
	}
	aa2 = cRY
	goto anb
and:
	base.MemoryFill(m, aa3, int32(0), int32(1028))
	*(*int64)(unsafe.Add(a, uint32(aa3+1032))) = 9218868437227405312
	aKO = aKO - 1
	aa3 = aa3 + 1040
	goto anc
anf:
	aa6 = aw + aa5<<4
	cR2 = int32(*(*uint16)(unsafe.Add(a, uint32(aa6)+14)))
	cR3 = *(*int32)(unsafe.Add(a, uint32(aa6)+4))
	cR4 = *(*int32)(unsafe.Add(a, uint32(aa6)))
	bZ6 = int32(*(*uint16)(unsafe.Add(a, uint32(aa6)+12)))
	cR5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	aKR = 1
	bZ7 = cR5 + aKR
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20]))) = bZ7
	cR6 = *(*int32)(unsafe.Add(a, uint32(aa4)+24))
	cR7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	aKS = cR6 + cR7*2832
	cR8 = *(*int32)(unsafe.Add(a, uint32(aKS)+2816))
	*(*int32)(unsafe.Add(a, uint32(aKS)+2816)) = cR8 + aKR
	bZ8 = aKS + bZ6<<2
	cR9 = *(*int32)(unsafe.Add(a, uint32(bZ8)))
	*(*int32)(unsafe.Add(a, uint32(bZ8))) = cR9 + aKR
	cSa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	if cSa == bZ7 {
		goto anH
	}
anI:
	aKT = 0
	aKU = bZ4
	aKW = bZ5
	B0 = aKT
	aa7 = aKU
	aKV = aKW
anJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B0 != cR4 {
		goto anK
	}
	b0f = cR3 & 33554431
	b0g = aKQ + b0f
	if b0f == 0 {
		aK1 = aa7
		aK2 = aKV
		goto mN
	}
	b0h = b0g + B0
	b0i = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b0h-1)&e))))
	b0j = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b0h-2)&e))))
	if uint32(bZ6) < 128 {
		aK1 = b0i
		aK2 = b0j
		goto mN
	}
	cSl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	aKZ = 1
	b0k = cSl + aKZ
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27]))) = b0k
	cSm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	cSn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	aK0 = cSm + cSn*2192
	cSo = *(*int32)(unsafe.Add(a, uint32(aK0)+2176))
	*(*int32)(unsafe.Add(a, uint32(aK0)+2176)) = cSo + aKZ
	b0l = aK0 + cR2&1023<<2
	cSp = *(*int32)(unsafe.Add(a, uint32(b0l)))
	*(*int32)(unsafe.Add(a, uint32(b0l))) = cSp + aKZ
	cSq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	if cSq == b0k {
		goto anL
	}
anM:
	aK1 = b0i
	aK2 = b0j
mN:
	aa5 = aa5 + 1
	bZ4 = aK1
	bZ5 = aK2
	aKQ = b0g + B0
	goto ane
anH:
	m.StepsLeft = b - 1
	Fn1752(m, aa4, 0)
	a = m.M
	b = m.StepsLeft
	goto anI
anK:
	bZ9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(B0+aKQ)&e))))
	b0a = 255
	cSb = int32(*(*uint8)(unsafe.Add(a, uint32(D+256+aKV&b0a))))
	cSc = int32(*(*uint8)(unsafe.Add(a, uint32(D+aa7&b0a))))
	cSd = *(*int32)(unsafe.Add(a, uint32(r)+44))
	aKX = 1
	b0b = cSd + aKX
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = b0b
	cSe = *(*int32)(unsafe.Add(a, uint32(r)+32))
	cSf = *(*int32)(unsafe.Add(a, uint32(r)+48))
	b0c = 1040
	b0d = 2
	cSg = *(*int32)(unsafe.Add(a, uint32(aKr+(cSb|cSc)<<(uint(b0d)%32))))
	aKY = cSe + cSf*b0c + cSg*b0c
	cSh = *(*int32)(unsafe.Add(a, uint32(aKY)+1024))
	*(*int32)(unsafe.Add(a, uint32(aKY)+1024)) = cSh + aKX
	b0e = aKY + bZ9<<(uint(b0d)%32)
	cSi = *(*int32)(unsafe.Add(a, uint32(b0e)))
	*(*int32)(unsafe.Add(a, uint32(b0e))) = cSi + aKX
	cSj = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if cSj == b0b {
		goto anN
	}
anO:
	aKT = B0 + 1
	aKU = bZ9
	aKW = aa7
	B0 = aKT
	aa7 = aKU
	aKV = aKW
	goto anJ
anN:
	m.StepsLeft = b - 1
	Fn1751(m, r, g, 0)
	a = m.M
	b = m.StepsLeft
	cSk = m.ExcPending
	if cSk != 0 {
		goto a
	}
	goto anO
anL:
	m.StepsLeft = b - 1
	Fn1753(m, aKP, 0)
	a = m.M
	b = m.StepsLeft
	goto anM
ang:
	aK4 = 0
	b0p = aK3
	goto anh
ank:
	cSv = *(*int32)(unsafe.Add(a, uint32(aKr+Mk)))
	*(*int32)(unsafe.Add(a, uint32(aK5+Mk))) = cSv + aa8*q9
	Mk = Mk + 4
	goto anj
dX:
	b9Z = 1
	if adD != 0 {
		goto anP
	}
	b90 = 0
anQ:
	bC = bC + 1
	aba = b90
	aK7 = aQa
	aTk = aTl
	goto ajM
ajN:
	b0q = 16
	if uint32(aba) <= uint32(b0q) {
		goto anR
	}
	aK8 = aba
anS:
	B2 = aba
	abb = aK7
	aTl = aTk
anT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK8 == B2 {
		goto anU
	}
	dH = B1 + -44
	fp = B2 << (uint(bC) % 32)
	cSz = *(*int32)(unsafe.Add(a, uint32(cU)+28))
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(dH))) = bC
	aK9 = int32(int64(fp) + int64(int32(16)))
	b0r = bC + 1
	if cSz == 0 {
		goto anV
	}
	if 2147483643 < uint32(fp) {
		goto anW
	}
	b0t = int32(uint32(2147483644-fp)>>(uint(bC)%32)) + 4
	aLa = 1
	b0u = base.I32_clz(int32(uint32(b0t) >> (uint(aLa) % 32)))
	b0v = int32(uint32(b0t)>>(uint(31-b0u)%32))&aLa - b0u<<(uint(aLa)%32) + 60
	if b0v == 0 {
		goto anX
	}
	b0w = -1
	b0x = b0w << (uint(bC) % 32)
	abc = 1
	aLb = b0v - abc
	b0y = int32(uint32(aLb) >> (uint(abc) % 32))
	aLc = int32(int64(fp-b0x) + int64((int32(int64(int32(6)<<(uint(b0y)%32))+int64(aLb&abc<<(uint(b0y+abc)%32)))-5)<<(uint(bC)%32)))
	aLd = int32(int64(fp)+int64(int32(int64(int32(int64(b0x)^int64(b0w)))|int64(aLb<<(uint(bC)%32))))) + 17
mO:
	b0z = int32(int64(aK9) + int64(int32(62)<<(uint(b0r)%32)))
	b0A = aLc
	b0B = aLd
anY:
	*(*int32)(unsafe.Add(a, uint32(dH)+16)) = b0A
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = b0B
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = b0z
	if aa9 != fp {
		goto anZ
	}
	b0C = 0
an0:
	if bC == Ml {
		goto an1
	}
	abd = abb
an2:
	abe = B1 + -24
	b0D = 0
	base.MemoryFill(m, cV, b0D, int32(2180))
	*(*int64)(unsafe.Add(a, uint32(cV)+2184)) = 9218868437227405312
	cSA = *(*int32)(unsafe.Add(a, uint32(abe)))
	cSB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if cSA == cSB {
		goto an3
	}
	b0E = 1
an4:
	B3 = aw + 8
	aLe = t
	abf = b0D
	Ot = float64(0)
an5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLe != 0 {
		goto an6
	}
	m.StepsLeft = b - 1
	dcf = Fn1671(m, cV)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(B1+-56))) = base.F64_add(Ot, dcf)
	b0R = 1
an7:
	if b0R == 0 {
		adD = B2
		aQa = abd
		goto dX
	}
	cfY = *(*float64)(unsafe.Add(a, uint32(aZ)+8))
	if base.F64_gt(cfY, aTl) != 0 {
		adD = B2
		aQa = abd
		goto dX
	}
	cSJ = *(*int32)(unsafe.Add(a, uint32(aZ)+36))
	*(*int32)(unsafe.Add(a, uint32(jX)+16)) = cSJ
	c9W = *(*int64)(unsafe.Add(a, uint32(aZ)+28))
	*(*int64)(unsafe.Add(a, uint32(jX)+8)) = c9W
	c9X = *(*int64)(unsafe.Add(a, uint32(aZ)+20))
	*(*int64)(unsafe.Add(a, uint32(jX))) = c9X
	B2 = B2 + 1
	abb = abd
	aTl = cfY
	goto anT
anR:
	aK8 = b0q
	goto anS
anU:
	adD = aK8
	aQa = abb
	goto dX
anV:
	b0s = int32(int64(aK9) + int64(int32(24)<<(uint(b0r)%32)))
	b0z = b0s
	b0A = int32(int64(int32(int64(int32(1)<<(uint(bC+26)%32))+int64(fp))) + int64(int32(-1)<<(uint(bC+2)%32)))
	b0B = b0s
	goto anY
anW:
	aLc = 2147483644
	aLd = -2147483636
	goto mO
anX:
	aLc = fp
	aLd = aK9
	goto mO
anZ:
	b0C = abb
	goto an0
an1:
	abd = b0C
	goto an2
an3:
	cSC = *(*int32)(unsafe.Add(a, uint32(abe)+4))
	cSD = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	b0E = base.B2i32(cSC != cSD)
	goto an4
an6:
	cSE = *(*int32)(unsafe.Add(a, uint32(B3-4)))
	if cSE&33554431 == 0 {
		aLj = abf
		aTm = Ot
		goto mP
	}
	cSF = int32(*(*uint16)(unsafe.Add(a, uint32(B3+4))))
	if uint32(cSF) < 128 {
		aLj = abf
		aTm = Ot
		goto mP
	}
	aLf = int32(*(*uint16)(unsafe.Add(a, uint32(B3+6))))
	if b0E == 0 {
		goto an8
	}
	aLg = aLf & 1023
	b0F = *(*int32)(unsafe.Add(a, uint32(abe)+4))
	b0G = b0F + 16
	if uint32(b0G) <= uint32(aLg) {
		goto an9
	}
	Mm = aLg
aoa:
	cSH = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	if uint32(cSH) < uint32(Mm) {
		goto aob
	}
	b0J = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	b0K = b0J + 16
	if uint32(Mm) < uint32(b0K) {
		abi = Mm
		goto mQ
	}
	abg = 1
	abh = *(*int32)(unsafe.Add(a, uint32(dH)))
	aLi = int32(int64(Mm-b0J)+int64(abg<<(uint(abh+2)%32))) - 16
	b0L = -1
	b0M = base.I32_clz(aLi) ^ 31 - abg
	b0N = b0M - abh
	abi = int32(int64(aLi&int32(int64(b0L<<(uint(abh)%32))^int64(b0L))+b0K)+int64((b0N<<(uint(abg)%32)|int32(uint32(aLi)>>(uint(b0M)%32))&abg+65534)<<(uint(abh)%32))) | b0N<<10
mQ:
	b0O = 1
	b0P = abf + b0O
	*(*int32)(unsafe.Add(a, uint32(cV)+2176)) = b0P
	b0Q = cV + abi&1023<<2
	cSI = *(*int32)(unsafe.Add(a, uint32(b0Q)))
	*(*int32)(unsafe.Add(a, uint32(b0Q))) = cSI + b0O
	aLj = b0P
	aTm = base.F64_add(Ot, base.F64_convert_i32_u(int32(uint32(abi&64512)>>10)))
mP:
	B3 = B3 + 16
	aLe = aLe - 1
	abf = aLj
	Ot = aTm
	goto an5
an8:
	abi = aLf
	goto mQ
an9:
	b0H = aLg - b0F - 16
	b0I = -1
	aLh = *(*int32)(unsafe.Add(a, uint32(abe)))
	cSG = *(*int32)(unsafe.Add(a, uint32(B3)))
	Mm = int32(int64(b0G+b0H&int32(int64(b0I<<(uint(aLh)%32))^int64(b0I))) + int64((int32(int64(cSG)+int64((int32(uint32(b0H)>>(uint(aLh)%32))&1|2)<<(uint(int32(uint32(aLf)>>10))%32)))-4)<<(uint(aLh)%32)))
	goto aoa
aob:
	b0R = 0
	goto an7
ajO:
	b0U = *(*int32)(unsafe.Add(a, uint32(ra)+4))
	b0V = base.B2i32(b0U != b0U)
	goto ajP
ajR:
	cSK = *(*int32)(unsafe.Add(a, uint32(B4-4)))
	if cSK&33554431 == 0 {
		aLp = abj
		aTn = Ou
		goto mR
	}
	cSL = int32(*(*uint16)(unsafe.Add(a, uint32(B4+4))))
	if uint32(cSL) < 128 {
		aLp = abj
		aTn = Ou
		goto mR
	}
	aLl = int32(*(*uint16)(unsafe.Add(a, uint32(B4+6))))
	if b0V == 0 {
		goto aoc
	}
	aLm = aLl & 1023
	b0W = *(*int32)(unsafe.Add(a, uint32(ra)+4))
	b0X = b0W + 16
	if uint32(b0X) <= uint32(aLm) {
		goto aod
	}
	Mn = aLm
aoe:
	cSN = *(*int32)(unsafe.Add(a, uint32(ra)+16))
	if uint32(cSN) < uint32(Mn) {
		goto ajS
	}
	b00 = *(*int32)(unsafe.Add(a, uint32(ra)+4))
	b01 = b00 + 16
	if uint32(Mn) < uint32(b01) {
		abm = Mn
		goto mS
	}
	abk = 1
	abl = *(*int32)(unsafe.Add(a, uint32(ra)))
	aLo = int32(int64(Mn-b00)+int64(abk<<(uint(abl+2)%32))) - 16
	b02 = -1
	b03 = base.I32_clz(aLo) ^ 31 - abk
	b04 = b03 - abl
	abm = int32(int64(aLo&int32(int64(b02<<(uint(abl)%32))^int64(b02))+b01)+int64((b04<<(uint(abk)%32)|int32(uint32(aLo)>>(uint(b03)%32))&abk+65534)<<(uint(abl)%32))) | b04<<10
mS:
	b05 = 1
	b06 = abj + b05
	*(*int32)(unsafe.Add(a, uint32(cV)+2176)) = b06
	b07 = cV + abm&1023<<2
	cSO = *(*int32)(unsafe.Add(a, uint32(b07)))
	*(*int32)(unsafe.Add(a, uint32(b07))) = cSO + b05
	aLp = b06
	aTn = base.F64_add(Ou, base.F64_convert_i32_u(int32(uint32(abm&64512)>>10)))
mR:
	B4 = B4 + 16
	aLk = aLk - 1
	abj = aLp
	Ou = aTn
	goto ajQ
aoc:
	abm = aLl
	goto mS
aod:
	b0Y = aLm - b0W - 16
	b0Z = -1
	aLn = *(*int32)(unsafe.Add(a, uint32(ra)))
	cSM = *(*int32)(unsafe.Add(a, uint32(B4)))
	Mn = int32(int64(b0X+b0Y&int32(int64(b0Z<<(uint(aLn)%32))^int64(b0Z))) + int64((int32(int64(cSM)+int64((int32(uint32(b0Y)>>(uint(aLn)%32))&1|2)<<(uint(int32(uint32(aLl)>>10))%32)))-4)<<(uint(aLn)%32)))
	goto aoe
mF:
	rc = 0
	aLt = t
	aLu = aw
	I = rc
aof:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLt != 0 {
		goto aog
	}
	if I != 0 {
		goto aoh
	}
	dI = rc
aoi:
	A = k + 840
	z = k + 864
	abq = aw
	b1l = ay
	abr = rc
	aLv = t
aoj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLv != 0 {
		goto aok
	}
	cS0 = base.I32_div_u_s(I&65535, int32(544))
	if I == 0 {
		goto aol
	}
	if uint32(I) <= 127 {
		goto aom
	}
	if 54399 < uint32(I) {
		goto aon
	}
	bc = cS0 + 1
aoo:
	b1C = 1040
	b1D = bc * b1C
	m.StepsLeft = b - 1
	fq = Fn1742(m, g, b1D+b1C)
	a = m.M
	b = m.StepsLeft
	cTd = m.ExcPending
	if cTd != 0 {
		goto a
	}
	abx = 0
aop:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if abx == b1D {
		goto aoq
	}
	b3s = abx + fq
	base.MemoryFill(m, b3s, int32(0), int32(1028))
	*(*int64)(unsafe.Add(a, uint32(b3s+1032))) = 9218868437227405312
	abx = abx + 1040
	goto aop
ajT:
	cSS = *(*int32)(unsafe.Add(a, uint32(cU)+52))
	if aa9 == cSS {
		goto mF
	}
	goto ajU
ajW:
	b1c = aLr - aa9 - 16
	cSV = *(*int32)(unsafe.Add(a, uint32(rb)))
	abn = int32(int64(b1c&int32(int64(b09<<(uint(Ml)%32))^int64(b09))+b08) + int64((int32(int64(cSV)+int64((int32(uint32(b1c)>>(uint(Ml)%32))&1|2)<<(uint(int32(uint32(b1b)>>10))%32)))-4)<<(uint(Ml)%32)))
	goto ajX
ajY:
	abo = 1
	Mo = *(*int32)(unsafe.Add(a, uint32(jX)))
	b1f = 2
	abp = int32(int64(abn-b1d)+int64(abo<<(uint(Mo+b1f)%32))) - 16
	aLs = base.I32_clz(abp) ^ 31 - abo
	b1g = int32(uint32(abp)>>(uint(aLs)%32)) & abo
	b1h = -1
	b1i = aLs - Mo
	b1j = int32(uint32(abp-(b1g|b1f)<<(uint(aLs)%32)) >> (uint(Mo) % 32))
	b1k = int32(int64(abp&int32(int64(b1h<<(uint(Mo)%32))^int64(b1h))+b1e)+int64((b1g|b1i<<(uint(abo)%32)+65534)<<(uint(Mo)%32))) | b1i<<10
	goto ajZ
aog:
	cSW = *(*int32)(unsafe.Add(a, uint32(aLu)))
	aLt = aLt - 1
	aLu = aLu + 16
	I = cSW + I
	goto aof
aoh:
	m.StepsLeft = b - 1
	cSX = Fn1742(m, g, I)
	a = m.M
	b = m.StepsLeft
	cSY = m.ExcPending
	if cSY != 0 {
		goto a
	}
	dI = cSX
	goto aoi
aok:
	aLw = *(*int32)(unsafe.Add(a, uint32(abq)))
	abs = b1l & e
	if uint32(e) < uint32(aLw+abs) {
		goto aor
	}
	B5 = aLw
	aLx = abs
	abu = abr
aos:
	if B5 != 0 {
		goto aot
	}
	b1m = abu
aou:
	cSZ = *(*int32)(unsafe.Add(a, uint32(abq+4)))
	abq = abq + 16
	b1l = B5 + aLx + cSZ&33554431
	abr = b1m
	aLv = aLv - 1
	goto aoj
aor:
	abt = e + 1 - abs
	if abt != 0 {
		goto aov
	}
aow:
	B5 = aLw - abt
	aLx = 0
	abu = abr + abt
	goto aos
aov:
	base.MemoryCopy(m, abr+dI, abs+d, abt)
	goto aow
aot:
	if B5 != 0 {
		goto aox
	}
aoy:
	b1m = B5 + abu
	goto aou
aox:
	base.MemoryCopy(m, abu+dI, aLx+d, B5)
	goto aoy
dY:
	m.StepsLeft = b - 1
	Fn1743(m, g, dI)
	a = m.M
	b = m.StepsLeft
	cU3 = m.ExcPending
	if cU3 != 0 {
		goto a
	}
	if t != 0 {
		goto aoz
	}
	fs = 0
aoA:
	aME = t
	aMF = aw + 12
	aMG = fs
aoB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aME != 0 {
		goto aoC
	}
	cU7 = base.I32_div_u_s(t&65535, int32(530))
	if t == 0 {
		goto aoD
	}
	if uint32(t) <= 127 {
		goto aoE
	}
	if 26499 < uint32(t) {
		goto aoF
	}
	bd = cU7 + 1
aoG:
	b3I = 2832
	b3J = bd * b3I
	m.StepsLeft = b - 1
	ft = Fn1742(m, g, b3J+b3I)
	a = m.M
	b = m.StepsLeft
	cVk = m.ExcPending
	if cVk != 0 {
		goto a
	}
	ab3 = 0
aoH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab3 == b3J {
		goto aoI
	}
	b5E = ab3 + ft
	base.MemoryFill(m, b5E, int32(0), int32(2820))
	*(*int64)(unsafe.Add(a, uint32(b5E+2824))) = 9218868437227405312
	ab3 = ab3 + 2832
	goto aoH
aol:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto dY
aom:
	aLy = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b1n = *(*int32)(unsafe.Add(a, uint32(p)+4))
	abv = b1n + 1
	if uint32(aLy) < uint32(abv) {
		goto aoJ
	}
	abw = abv
	b1u = b1n
aoK:
	aLz = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(aLz) < uint32(abw) {
		goto aoL
	}
	b1z = b1u
aoM:
	b1A = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = b1A
	cTa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cTb = 0
	*(*uint8)(unsafe.Add(a, uint32(cTa+b1z))) = uint8(cTb)
	b1B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b1B + b1A
	cTc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(cTc+b1B<<2))) = I
	goto dY
aoJ:
	if aLy != 0 {
		goto aoN
	}
	b1o = abv
aoO:
	Mp = b1o
aoP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Mp) < uint32(abv) {
		Mp = Mp << 1
		goto aoP
	}
	m.StepsLeft = b - 1
	b1p = Fn1742(m, g, Mp)
	a = m.M
	b = m.StepsLeft
	cS1 = m.ExcPending
	if cS1 != 0 {
		goto a
	}
	b1q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b1r = 0
	b1s = base.B2i32(b1q == b1r)
	if b1s|b1s == b1r {
		goto aoQ
	}
aoR:
	cS3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn1743(m, g, cS3)
	a = m.M
	b = m.StepsLeft
	cS4 = m.ExcPending
	if cS4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Mp
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b1p
	b1t = *(*int32)(unsafe.Add(a, uint32(p)+4))
	abw = b1t + 1
	b1u = b1t
	goto aoK
aoN:
	b1o = aLy
	goto aoO
aoQ:
	cS2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	base.MemoryCopy(m, b1p, cS2, b1q)
	goto aoR
aoL:
	if aLz != 0 {
		goto aoS
	}
	b1v = abw
aoT:
	Mq = b1v
aoU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Mq) < uint32(abw) {
		Mq = Mq << 1
		goto aoU
	}
	m.StepsLeft = b - 1
	b1w = Fn1742(m, g, Mq<<2)
	a = m.M
	b = m.StepsLeft
	cS5 = m.ExcPending
	if cS5 != 0 {
		goto a
	}
	b1x = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if b1x == 0 {
		goto mT
	}
	b1y = b1x << 2
	if b1y == 0 {
		goto mT
	}
	cS6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, b1w, cS6, b1y)
mT:
	cS7 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn1743(m, g, cS7)
	a = m.M
	b = m.StepsLeft
	cS8 = m.ExcPending
	if cS8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = Mq
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b1w
	cS9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b1z = cS9
	goto aoM
aoS:
	b1v = aLz
	goto aoT
aon:
	bc = 100
	goto aoo
aoq:
	cTe = base.I32_div_u_s(I, bc)
	aLA = 7
	B6 = 0
aoV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B6 != bc {
		goto aoW
	}
	cTj = base.I32_div_u_s(I<<1, int32(70))
	b1L = cTj + bc + 99
	cTk = base.I32_rem_u_s(b1L, bc)
	Mr = fq + bc*1040
	abz = 0
	b1M = 7
aoX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if abz != b1L-cTk {
		goto aoY
	}
	m.StepsLeft = b - 1
	fr = Fn1742(m, g, I)
	a = m.M
	b = m.StepsLeft
	cTs = m.ExcPending
	if cTs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Ms = Fn1742(m, g, bc<<11)
	a = m.M
	b = m.StepsLeft
	cTt = m.ExcPending
	if cTt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	abB = Fn1742(m, g, bc<<3)
	a = m.M
	b = m.StepsLeft
	cTu = m.ExcPending
	if cTu != 0 {
		goto a
	}
	b1R = int32(uint32(bc+7)>>3) * I
	if b1R != 0 {
		goto aoZ
	}
	Mt = rc
ao0:
	m.StepsLeft = b - 1
	abC = Fn1742(m, g, bc<<1)
	a = m.M
	b = m.StepsLeft
	cTx = m.ExcPending
	if cTx != 0 {
		goto a
	}
	b1S = 10
	cTy = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if b1S < cTy {
		goto ao1
	}
	b1T = 3
ao2:
	b1U = 2
	b1V = fr - b1U
	ct = bc
	ad = rc
	aLI = rc
ao3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLI != b1T {
		goto ao4
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Ms)
	a = m.M
	b = m.StepsLeft
	cTF = m.ExcPending
	if cTF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, abB)
	a = m.M
	b = m.StepsLeft
	cTG = m.ExcPending
	if cTG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Mt)
	a = m.M
	b = m.StepsLeft
	cTH = m.ExcPending
	if cTH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, abC)
	a = m.M
	b = m.StepsLeft
	cTI = m.ExcPending
	if cTI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, fq)
	a = m.M
	b = m.StepsLeft
	cTJ = m.ExcPending
	if cTJ != 0 {
		goto a
	}
	if ad == 0 {
		goto ao5
	}
	m.StepsLeft = b - 1
	b13 = Fn1742(m, g, ad<<2)
	a = m.M
	b = m.StepsLeft
	cTK = m.ExcPending
	if cTK != 0 {
		goto a
	}
	b14 = ad + 256
	if b14 != 0 {
		b16 = b14
		b17 = b13
		goto mU
	}
	b15 = 0
	aLY = b15
	re = b13
	bD = b15
ao6:
	aLZ = 0
	My = int32(uint32(ad<<4+1008) >> 6)
	if My != 0 {
		goto ao7
	}
	b19 = aLZ
	b2a = aLZ
ao8:
	if ad != 0 {
		goto ao9
	}
	Mz = aLZ
apa:
	m.StepsLeft = b - 1
	aL0 = Fn1742(m, g, 49176)
	a = m.M
	b = m.StepsLeft
	cTT = m.ExcPending
	if cTT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cu = Fn1742(m, g, 2080)
	a = m.M
	b = m.StepsLeft
	cTU = m.ExcPending
	if cTU != 0 {
		goto a
	}
	if aLY != 0 {
		goto apb
	}
apc:
	abJ = bD + 1024
	if bD != 0 {
		goto apd
	}
	b2d = 0
ape:
	b2e = 0
	b2f = 0
	aL1 = b2e
apf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2g = b2d + aL1<<2
	MA = b2f + 1
apg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2h = b2e - I + MA
	if b2h == 1 {
		goto aph
	}
	cTV = *(*int32)(unsafe.Add(a, uint32(b2g)))
	*(*int32)(unsafe.Add(a, uint32(b2g))) = cTV + 1
	if b2h != 0 {
		goto api
	}
apj:
	b2f = MA
	aL1 = aL1 + 1
	goto apf
aoW:
	b1E = base.I32_div_u_s(B6*I, bc)
	if B6 != 0 {
		goto apk
	}
	aLB = b1E
	b1G = aLA
apl:
	aLC = fq + B6*1040
	cTg = *(*int32)(unsafe.Add(a, uint32(aLC)+1024))
	b1H = 70
	*(*int32)(unsafe.Add(a, uint32(aLC)+1024)) = cTg + b1H
	if uint32(aLB+b1H) < uint32(I) {
		goto apm
	}
	b1I = I - 71
apn:
	aby = 0
apo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aby != 70 {
		goto app
	}
	aLA = b1G
	B6 = B6 + 1
	goto aoV
apk:
	b1F = aLA * 16807
	cTf = base.I32_rem_u_s(b1F, cTe)
	aLB = cTf + b1E
	b1G = b1F
	goto apl
apm:
	b1I = aLB
	goto apn
app:
	cTh = int32(*(*uint8)(unsafe.Add(a, uint32(aby+(dI+b1I)))))
	b1J = aLC + cTh<<2
	cTi = *(*int32)(unsafe.Add(a, uint32(b1J)))
	b1K = 1
	*(*int32)(unsafe.Add(a, uint32(b1J))) = cTi + b1K
	aby = aby + b1K
	goto apo
aoY:
	base.MemoryFill(m, Mr, int32(0), int32(1024))
	*(*int32)(unsafe.Add(a, uint32(Mr)+1024)) = 70
	*(*int64)(unsafe.Add(a, uint32(Mr)+1032)) = 9218868437227405312
	b1N = b1M * 16807
	cTl = base.I32_rem_u_s(b1N, I-69)
	aLD = -70
	aLE = dI + cTl
apq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLD != 0 {
		goto apr
	}
	cTo = base.I32_rem_u_s(abz, bc)
	aLG = fq + cTo*1040
	cTp = *(*int32)(unsafe.Add(a, uint32(aLG)+1024))
	*(*int32)(unsafe.Add(a, uint32(aLG)+1024)) = cTp + 70
	b1P = 0
	abA = b1P
	aLH = b1P
aps:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if abA != 1024 {
		goto apt
	}
	abz = abz + 1
	b1M = b1N
	goto aoX
apr:
	cTm = int32(*(*uint8)(unsafe.Add(a, uint32(aLE))))
	b1O = Mr + cTm<<2
	cTn = *(*int32)(unsafe.Add(a, uint32(b1O)))
	aLF = 1
	*(*int32)(unsafe.Add(a, uint32(b1O))) = cTn + aLF
	aLD = aLD + aLF
	aLE = aLE + aLF
	goto apq
apt:
	b1Q = aLG + aLH<<2
	cTq = *(*int32)(unsafe.Add(a, uint32(b1Q)))
	cTr = *(*int32)(unsafe.Add(a, uint32(abA+Mr)))
	*(*int32)(unsafe.Add(a, uint32(b1Q))) = cTq + cTr
	abA = abA + 4
	aLH = aLH + 1
	goto aps
aoZ:
	m.StepsLeft = b - 1
	cTv = Fn1742(m, g, b1R)
	a = m.M
	b = m.StepsLeft
	cTw = m.ExcPending
	if cTw != 0 {
		goto a
	}
	Mt = cTv
	goto ao0
ao1:
	b1T = b1S
	goto ao2
mV:
	aMx = abC
	aMy = ct
apu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMy != 0 {
		goto apv
	}
	b3l = 0
	abY = b3l
	MO = b3l
apw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if abY == I {
		goto apx
	}
	cUX = int32(*(*uint8)(unsafe.Add(a, uint32(abY+fr))))
	b3o = abC + cUX<<1
	cUY = int32(*(*uint16)(unsafe.Add(a, uint32(b3o))))
	if cUY == 256 {
		goto apy
	}
	b3p = MO
apz:
	abY = abY + 1
	MO = b3p
	goto apw
ao4:
	if uint32(ct) <= 1 {
		goto apA
	}
	b1X = ct << 11
	if b1X != 0 {
		goto apB
	}
apC:
	abD = int32(uint32(ct+7) >> 3)
	aLL = ct
	aLM = Ms
	aLN = fq + 1024
apD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLL == 0 {
		goto apE
	}
	aLP = *(*int32)(unsafe.Add(a, uint32(aLN)))
	if uint32(aLP) <= 255 {
		goto apF
	}
	m.StepsLeft = b - 1
	dcj = Fn26200(m, base.F64_convert_i32_u(aLP))
	a = m.M
	b = m.StepsLeft
	cfZ = dcj
apG:
	*(*float64)(unsafe.Add(a, uint32(aLM))) = cfZ
	aLL = aLL - 1
	aLM = aLM + 8
	aLN = aLN + 1040
	goto apD
apA:
	aLJ = I
	aLK = fr
apH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLJ == 0 {
		b3k = 1
		goto mV
	}
	cTz = 0
	*(*uint8)(unsafe.Add(a, uint32(aLK))) = uint8(cTz)
	b1W = 1
	aLJ = aLJ - b1W
	aLK = aLK + b1W
	goto apH
apB:
	base.MemoryFill(m, Ms, int32(0), b1X)
	goto apC
apI:
	aLQ = 256
	aLR = ct * 2040
	aLS = fq + 1020
apJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLQ != 0 {
		goto apK
	}
	if aLO != 0 {
		goto apL
	}
apM:
	b1Y = I * abD
	if b1Y != 0 {
		goto apN
	}
apO:
	rd = 0
	aTp = float64(0)
apP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rd != I {
		goto apQ
	}
	cTD = int32(*(*uint8)(unsafe.Add(a, uint32(I+fr-1))))
	Mw = I
	Mx = cTD
	aLW = Mt + abD*(I-b1U)
	abI = 1
apR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Mw == 1 {
		b3k = abI
		goto mV
	}
	cTE = int32(*(*uint8)(unsafe.Add(a, uint32(aLW+int32(uint32(Mx&248)>>3)))))
	if int32(uint32(cTE)>>(uint(Mx&7)%32))&1 != 0 {
		goto apS
	}
	aLX = Mx
	b12 = abI
apT:
	*(*uint8)(unsafe.Add(a, uint32(Mw+b1V))) = uint8(aLX)
	Mw = Mw - 1
	Mx = aLX
	aLW = aLW + (0 - abD)
	abI = b12
	goto apR
apE:
	aLO = ct << 3
	goto apI
apF:
	dci = *(*float64)(unsafe.Add(a, uint32(aLP<<3)+uint32(_consts[9])))
	cfZ = dci
	goto apG
apU:
	aLQ = aLQ - 1
	aLR = aLR - aLO
	aLS = aLS - 4
	goto apJ
apK:
	abE = Ms
	aLT = ct
	aLU = aLS
apV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aLT == 0 {
		goto apU
	}
	dck = *(*float64)(unsafe.Add(a, uint32(abE)))
	abF = *(*int32)(unsafe.Add(a, uint32(aLU)))
	if abF == 0 {
		aTo = float64(-2)
		goto mW
	}
	if uint32(abF) <= 255 {
		goto apW
	}
	m.StepsLeft = b - 1
	dcm = Fn26200(m, base.F64_convert_i32_u(abF))
	a = m.M
	b = m.StepsLeft
	aTo = dcm
mW:
	*(*float64)(unsafe.Add(a, uint32(abE+aLR))) = base.F64_sub(dck, aTo)
	abE = abE + 8
	aLT = aLT - 1
	aLU = aLU + 1040
	goto apV
apW:
	dcl = *(*float64)(unsafe.Add(a, uint32(abF<<3)+uint32(_consts[9])))
	aTo = dcl
	goto mW
apL:
	base.MemoryFill(m, abB, int32(0), aLO)
	goto apM
apN:
	base.MemoryFill(m, Mt, int32(0), b1Y)
	goto apO
apQ:
	cTA = int32(*(*uint8)(unsafe.Add(a, uint32(rd+dI))))
	abG = abB
	abH = 0
	aLV = Ms + ct*cTA<<3
	aeS = float64(1e+99)
apX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if abH != ct {
		goto apY
	}
	cf1 = float64(28.1)
	if uint32(rd) < 2000 {
		goto apZ
	}
	aTr = cf1
ap0:
	Mu = abB
	Mv = 0
ap1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Mv != ct {
		goto ap2
	}
	rd = rd + 1
	aTp = base.F64_add(aTp, float64(1))
	goto apP
apY:
	dcn = *(*float64)(unsafe.Add(a, uint32(aLV)))
	dco = *(*float64)(unsafe.Add(a, uint32(abG)))
	aTq = base.F64_add(dcn, dco)
	*(*float64)(unsafe.Add(a, uint32(abG))) = aTq
	if base.F64_gt(aeS, aTq) != 0 {
		goto ap3
	}
	cf0 = aeS
ap4:
	b1Z = 8
	abG = abG + b1Z
	abH = abH + 1
	aLV = aLV + b1Z
	aeS = cf0
	goto apX
ap3:
	*(*uint8)(unsafe.Add(a, uint32(rd+fr))) = uint8(abH)
	cf0 = aTq
	goto ap4
apZ:
	aTr = base.F64_mul(base.F64_add(base.F64_mul(aTp, float64(3.5000000000000004e-05)), float64(0.77)), cf1)
	goto ap0
ap2:
	dcp = *(*float64)(unsafe.Add(a, uint32(Mu)))
	cf2 = base.F64_sub(dcp, aeS)
	*(*float64)(unsafe.Add(a, uint32(Mu))) = cf2
	if base.F64_le(aTr, cf2) != 0 {
		goto ap5
	}
ap6:
	Mu = Mu + 8
	Mv = Mv + 1
	goto ap1
ap5:
	*(*float64)(unsafe.Add(a, uint32(Mu))) = aTr
	b10 = Mt + rd*abD + int32(uint32(Mv)>>3)
	cTB = int32(*(*uint8)(unsafe.Add(a, uint32(b10))))
	cTC = int32(int64(cTB) | int64(int32(1)<<(uint(Mv&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b10))) = uint8(cTC)
	goto ap6
apS:
	b11 = int32(*(*uint8)(unsafe.Add(a, uint32(Mw+b1V))))
	aLX = b11
	b12 = abI + base.B2i32(Mx&255 != b11)
	goto apT
mU:
	b18 = b16 << 2
	m.StepsLeft = b - 1
	cTL = Fn1742(m, g, b18)
	a = m.M
	b = m.StepsLeft
	cTM = m.ExcPending
	if cTM != 0 {
		goto a
	}
	aLY = b18
	re = b17
	bD = cTL
	goto ao6
ao5:
	b16 = 256
	b17 = 0
	goto mU
ao7:
	m.StepsLeft = b - 1
	cTN = Fn1742(m, g, My*1040)
	a = m.M
	b = m.StepsLeft
	cTO = m.ExcPending
	if cTO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cTP = Fn1742(m, g, My<<2)
	a = m.M
	b = m.StepsLeft
	cTQ = m.ExcPending
	if cTQ != 0 {
		goto a
	}
	b19 = cTP
	b2a = cTN
	goto ao8
ao9:
	b2b = 64
	if uint32(b2b) <= uint32(ad) {
		goto ap7
	}
	b2c = ad
ap8:
	m.StepsLeft = b - 1
	cTR = Fn1742(m, g, b2c*1040)
	a = m.M
	b = m.StepsLeft
	cTS = m.ExcPending
	if cTS != 0 {
		goto a
	}
	Mz = cTR
	goto apa
ap7:
	b2c = b2b
	goto ap8
apb:
	base.MemoryFill(m, bD, int32(0), aLY)
	goto apc
apd:
	b2d = abJ
	goto ape
ap9:
	B7 = b19
	rf = My
	jY = b2a
	rg = My
	aL5 = re
	b2o = aL4
	abK = aL4
	bE = aL4
	abL = ad
	MB = b2i
	abM = rc
aqa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(MB) < uint32(ad) {
		goto aqb
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Mz)
	a = m.M
	b = m.StepsLeft
	cUa = m.ExcPending
	if cUa != 0 {
		goto a
	}
	b2J = bE << 6
	b2K = int32(uint32(bE)>>1) * bE
	if uint32(b2J) < uint32(b2K) {
		goto aqc
	}
	abR = b2K
aqd:
	if 2049 <= uint32(abR) {
		goto aqe
	}
	aMi = aL0
aqf:
	b2M = 0
	if bE != 0 {
		goto aqg
	}
	MF = b2M
aqh:
	abS = b2M
	aMj = MF
aqi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if abS != bE {
		goto aqj
	}
	m.StepsLeft = b - 1
	cUg = Fn1691(m, jY, cu, B7, re, MF, aMi, bE, ad, 256, abR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1743(m, g, aMi)
	a = m.M
	b = m.StepsLeft
	cUh = m.ExcPending
	if cUh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, B7)
	a = m.M
	b = m.StepsLeft
	cUi = m.ExcPending
	if cUi != 0 {
		goto a
	}
	if bE != 0 {
		goto aqk
	}
	MG = 0
aql:
	aMk = MG
	aMl = bE
aqm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMl != 0 {
		goto aqn
	}
	dJ = cu + 1040
	aMm = 0
	MH = aMm
	aMn = aMm
	abT = aMm
aqo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if MH != ad {
		goto aqp
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, cu)
	a = m.M
	b = m.StepsLeft
	cUB = m.ExcPending
	if cUB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, MF)
	a = m.M
	b = m.StepsLeft
	cUC = m.ExcPending
	if cUC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, jY)
	a = m.M
	b = m.StepsLeft
	cUD = m.ExcPending
	if cUD != 0 {
		goto a
	}
	aMr = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if uint32(aMr) < uint32(ad) {
		goto aqq
	}
aqr:
	aMs = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(aMs) < uint32(ad) {
		goto aqs
	}
aqt:
	aMt = 0
	aMu = aMt
	aMv = aMt
	MN = aMt
aqu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	abW = aMu << 2
	abX = aMu
	b29 = 0
aqv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == abX {
		goto aqw
	}
	cUM = *(*int32)(unsafe.Add(a, uint32(abW+abJ)))
	b3a = cUM + b29
	b3b = abW + re
	b3c = *(*int32)(unsafe.Add(a, uint32(b3b)))
	b3d = abX + 1
	if b3d != ad {
		goto aqx
	}
aqy:
	cUO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b3f = 2
	aMw = int32(*(*uint8)(unsafe.Add(a, uint32(MG+b3c<<(uint(b3f)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(cUO+MN))) = uint8(aMw)
	cUP = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(cUP+MN<<(uint(b3f)%32)))) = b3a
	b3g = aMv & 255
	if uint32(aMw) < uint32(b3g) {
		goto aqz
	}
	b3h = aMw
aqA:
	b3i = 1
	aMu = abX + b3i
	aMv = b3h
	MN = MN + b3i
	goto aqu
aph:
	b2i = 0
	aL2 = bD + 512
	if bD != 0 {
		goto aqB
	}
	b2j = b2i
aqC:
	b2k = bD + 256
	if bD != 0 {
		goto aqD
	}
	aL3 = 0
aqE:
	b2l = bD + 768
	aL4 = 0
	goto ap9
aqB:
	b2j = aL2
	goto aqC
aqD:
	aL3 = b2k
	goto aqE
api:
	b2m = 1
	b2n = MA + fr
	cTW = int32(*(*uint8)(unsafe.Add(a, uint32(b2n-b2m))))
	cTX = int32(*(*uint8)(unsafe.Add(a, uint32(b2n))))
	if cTW == cTX {
		MA = MA + b2m
		goto apg
	}
	goto apj
aqF:
	b3j = -64
	B7 = aMb
	rf = b2F
	jY = aL9
	rg = b2B
	aL5 = aL5 + 256
	b2o = abN
	abK = B9 + abK
	bE = bE + abQ
	abL = abL + b3j
	MB = MB - b3j
	abM = B9 + abM
	goto aqa
aqb:
	b2p = 64
	if uint32(b2p) <= uint32(abL) {
		goto aqG
	}
	aL6 = abL
aqH:
	rh = 0
	abN = b2o
aqI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rh != aL6 {
		goto aqJ
	}
	b2w = 64
	b2x = ad - MB
	if uint32(b2w) <= uint32(b2x) {
		goto aqK
	}
	aL7 = b2x
aqL:
	m.StepsLeft = b - 1
	abQ = Fn1691(m, Mz, cu, bD, b2j, aL3, aL0, aL7, aL7, 64, 2048)
	a = m.M
	b = m.StepsLeft
	aL8 = abQ + abK
	if uint32(aL8) <= uint32(rg) {
		goto aqM
	}
	if rg != 0 {
		goto aqN
	}
	b2y = aL8
aqO:
	MC = b2y
aqP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(MC) < uint32(aL8) {
		MC = MC << 1
		goto aqP
	}
	m.StepsLeft = b - 1
	b2z = Fn1742(m, g, MC*1040)
	a = m.M
	b = m.StepsLeft
	cT0 = m.ExcPending
	if cT0 != 0 {
		goto a
	}
	if rg == 0 {
		goto mX
	}
	b2A = rg * 1040
	if b2A == 0 {
		goto mX
	}
	base.MemoryCopy(m, b2z, jY, b2A)
mX:
	m.StepsLeft = b - 1
	Fn1743(m, g, jY)
	a = m.M
	b = m.StepsLeft
	cT1 = m.ExcPending
	if cT1 != 0 {
		goto a
	}
	b2B = MC
	aL9 = b2z
aqQ:
	aMa = abM + abQ
	if uint32(aMa) <= uint32(rf) {
		goto aqR
	}
	if rf != 0 {
		goto aqS
	}
	b2C = aMa
aqT:
	MD = b2C
aqU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(MD) < uint32(aMa) {
		MD = MD << 1
		goto aqU
	}
	m.StepsLeft = b - 1
	b2D = Fn1742(m, g, MD<<2)
	a = m.M
	b = m.StepsLeft
	cT2 = m.ExcPending
	if cT2 != 0 {
		goto a
	}
	if rf == 0 {
		goto mY
	}
	b2E = rf << 2
	if b2E == 0 {
		goto mY
	}
	base.MemoryCopy(m, b2D, B7, b2E)
mY:
	m.StepsLeft = b - 1
	Fn1743(m, g, B7)
	a = m.M
	b = m.StepsLeft
	cT3 = m.ExcPending
	if cT3 != 0 {
		goto a
	}
	b2F = MD
	aMb = b2D
aqV:
	ME = aL3
	B9 = 0
	aMc = aL9 + abK*1040
	aMd = aMb + abM<<2
aqW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B9 == abQ {
		goto aqX
	}
	cT6 = *(*int32)(unsafe.Add(a, uint32(ME)))
	aMh = 1040
	base.MemoryCopy(m, aMc, Mz+cT6*aMh, aMh)
	cT7 = *(*int32)(unsafe.Add(a, uint32(ME)))
	b2H = 2
	cT8 = *(*int32)(unsafe.Add(a, uint32(bD+cT7<<(uint(b2H)%32))))
	*(*int32)(unsafe.Add(a, uint32(aMd))) = cT8
	cT9 = *(*int32)(unsafe.Add(a, uint32(ME)))
	*(*int32)(unsafe.Add(a, uint32(b2l+cT9<<(uint(b2H)%32)))) = B9
	b2I = 4
	ME = ME + b2I
	B9 = B9 + 1
	aMc = aMc + aMh
	aMd = aMd + b2I
	goto aqW
aqG:
	aL6 = b2p
	goto aqH
aqJ:
	abO = rh << 2
	b2q = *(*int32)(unsafe.Add(a, uint32(abJ+MB<<2+abO)))
	b2r = 0
	B8 = Mz + rh*1040
	base.MemoryFill(m, B8, b2r, int32(1028))
	*(*int64)(unsafe.Add(a, uint32(B8)+1032)) = 9218868437227405312
	abP = b2r
aqY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if abP == b2q {
		m.StepsLeft = b - 1
		dcq = Fn1669(m, B8)
		a = m.M
		b = m.StepsLeft
		*(*float64)(unsafe.Add(a, uint32(B8)+1032)) = dcq
		*(*int32)(unsafe.Add(a, uint32(abO+b2k))) = rh
		*(*int32)(unsafe.Add(a, uint32(abO+aL2))) = rh
		b2v = 1
		*(*int32)(unsafe.Add(a, uint32(abO+bD))) = b2v
		rh = rh + b2v
		abN = b2q + abN
		goto aqI
	}
	cTY = int32(*(*uint8)(unsafe.Add(a, uint32(abP+(dI+abN)))))
	b2s = 1
	b2t = abP + b2s
	*(*int32)(unsafe.Add(a, uint32(B8)+1024)) = b2t
	b2u = B8 + cTY<<2
	cTZ = *(*int32)(unsafe.Add(a, uint32(b2u)))
	*(*int32)(unsafe.Add(a, uint32(b2u))) = cTZ + b2s
	abP = b2t
	goto aqY
aqK:
	aL7 = b2w
	goto aqL
aqM:
	b2B = rg
	aL9 = jY
	goto aqQ
aqN:
	b2y = rg
	goto aqO
aqR:
	b2F = rf
	aMb = B7
	goto aqV
aqS:
	b2C = rf
	goto aqT
aqX:
	aMe = aL5
	aMf = aL2
	aMg = aL6
aqZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMg == 0 {
		goto aqF
	}
	cT4 = *(*int32)(unsafe.Add(a, uint32(aMf)))
	cT5 = *(*int32)(unsafe.Add(a, uint32(b2l+cT4<<2)))
	*(*int32)(unsafe.Add(a, uint32(aMe))) = cT5 + bE
	b2G = 4
	aMe = aMe + b2G
	aMf = aMf + b2G
	aMg = aMg - 1
	goto aqZ
aqc:
	abR = b2J
	goto aqd
aqe:
	m.StepsLeft = b - 1
	Fn1743(m, g, aL0)
	a = m.M
	b = m.StepsLeft
	cUb = m.ExcPending
	if cUb != 0 {
		goto a
	}
	b2L = 24
	m.StepsLeft = b - 1
	cUc = Fn1742(m, g, abR*b2L+b2L)
	a = m.M
	b = m.StepsLeft
	cUd = m.ExcPending
	if cUd != 0 {
		goto a
	}
	aMi = cUc
	goto aqf
aqg:
	m.StepsLeft = b - 1
	cUe = Fn1742(m, g, bE<<2)
	a = m.M
	b = m.StepsLeft
	cUf = m.ExcPending
	if cUf != 0 {
		goto a
	}
	MF = cUe
	goto aqh
aqj:
	*(*int32)(unsafe.Add(a, uint32(aMj))) = abS
	abS = abS + 1
	aMj = aMj + 4
	goto aqi
aqk:
	m.StepsLeft = b - 1
	cUj = Fn1742(m, g, bE<<2)
	a = m.M
	b = m.StepsLeft
	cUk = m.ExcPending
	if cUk != 0 {
		goto a
	}
	MG = cUj
	goto aql
aqn:
	*(*int32)(unsafe.Add(a, uint32(aMk))) = -1
	aMk = aMk + 4
	aMl = aMl - 1
	goto aqm
aqp:
	b2N = 0
	base.MemoryFill(m, cu, b2N, int32(1028))
	*(*int64)(unsafe.Add(a, uint32(cu)+1032)) = 9218868437227405312
	b2O = MH << 2
	MI = b2N
aq0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cUl = *(*int32)(unsafe.Add(a, uint32(abJ+b2O)))
	if uint32(MI) < uint32(cUl) {
		goto aq1
	}
	b2S = b2O + re
	if MH != 0 {
		goto aq2
	}
	b2T = re
aq3:
	b2U = *(*int32)(unsafe.Add(a, uint32(b2T)))
	aMo = jY + b2U*1040
	cUo = *(*int32)(unsafe.Add(a, uint32(cu)+1024))
	if cUo == 0 {
		goto aq4
	}
	base.MemoryCopy(m, dJ, cu, int32(1040))
	cUp = *(*int32)(unsafe.Add(a, uint32(dJ)+1024))
	cUq = *(*int32)(unsafe.Add(a, uint32(aMo)+1024))
	*(*int32)(unsafe.Add(a, uint32(dJ)+1024)) = cUp + cUq
	MJ = 0
aq5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if MJ != 1024 {
		goto aq6
	}
	m.StepsLeft = b - 1
	dcr = Fn1669(m, dJ)
	a = m.M
	b = m.StepsLeft
	dcs = *(*float64)(unsafe.Add(a, uint32(aMo)+1032))
	cf3 = base.F64_sub(dcr, dcs)
aq7:
	abU = MF
	aMp = cUg
	abV = b2U
	aTs = cf3
aq8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMp != 0 {
		goto aq9
	}
	*(*int32)(unsafe.Add(a, uint32(b2S))) = abV
	b2Y = MG + abV<<2
	cUA = *(*int32)(unsafe.Add(a, uint32(b2Y)))
	if cUA == -1 {
		goto ara
	}
	b2Z = abT
arb:
	MH = MH + 1
	aMn = MI + aMn
	abT = b2Z
	goto aqo
aq1:
	cUm = int32(*(*uint8)(unsafe.Add(a, uint32(MI+(aMn+dI)))))
	b2P = 1
	b2Q = MI + b2P
	*(*int32)(unsafe.Add(a, uint32(cu)+1024)) = b2Q
	b2R = cu + cUm<<2
	cUn = *(*int32)(unsafe.Add(a, uint32(b2R)))
	*(*int32)(unsafe.Add(a, uint32(b2R))) = cUn + b2P
	MI = b2Q
	goto aq0
aq2:
	b2T = b2S - 4
	goto aq3
aq4:
	cf3 = float64(0)
	goto aq7
aq6:
	b2V = MJ + dJ
	cUr = *(*int32)(unsafe.Add(a, uint32(b2V)))
	cUs = *(*int32)(unsafe.Add(a, uint32(MJ+aMo)))
	*(*int32)(unsafe.Add(a, uint32(b2V))) = cUr + cUs
	MJ = MJ + 4
	goto aq5
aq9:
	cUt = *(*int32)(unsafe.Add(a, uint32(abU)))
	aMq = jY + cUt*1040
	cUu = *(*int32)(unsafe.Add(a, uint32(cu)+1024))
	if cUu == 0 {
		goto arc
	}
	base.MemoryCopy(m, dJ, cu, int32(1040))
	cUv = *(*int32)(unsafe.Add(a, uint32(dJ)+1024))
	cUw = *(*int32)(unsafe.Add(a, uint32(aMq)+1024))
	*(*int32)(unsafe.Add(a, uint32(dJ)+1024)) = cUv + cUw
	MK = 0
ard:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if MK != 1024 {
		goto are
	}
	m.StepsLeft = b - 1
	dct = Fn1669(m, dJ)
	a = m.M
	b = m.StepsLeft
	dcu = *(*float64)(unsafe.Add(a, uint32(aMq)+1032))
	aTt = base.F64_sub(dct, dcu)
arf:
	if base.F64_gt(aTs, aTt) != 0 {
		goto arg
	}
	b2X = abV
	cf4 = aTs
arh:
	abU = abU + 4
	aMp = aMp - 1
	abV = b2X
	aTs = cf4
	goto aq8
arc:
	aTt = float64(0)
	goto arf
are:
	b2W = MK + dJ
	cUx = *(*int32)(unsafe.Add(a, uint32(b2W)))
	cUy = *(*int32)(unsafe.Add(a, uint32(MK+aMq)))
	*(*int32)(unsafe.Add(a, uint32(b2W))) = cUx + cUy
	MK = MK + 4
	goto ard
arg:
	cUz = *(*int32)(unsafe.Add(a, uint32(abU)))
	b2X = cUz
	cf4 = aTt
	goto arh
ara:
	*(*int32)(unsafe.Add(a, uint32(b2Y))) = abT
	b2Z = abT + 1
	goto arb
aqq:
	if aMr != 0 {
		goto ari
	}
	b20 = ad
arj:
	ML = b20
ark:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ML) < uint32(ad) {
		ML = ML << 1
		goto ark
	}
	m.StepsLeft = b - 1
	b21 = Fn1742(m, g, ML)
	a = m.M
	b = m.StepsLeft
	cUE = m.ExcPending
	if cUE != 0 {
		goto a
	}
	b22 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b23 = 0
	b24 = base.B2i32(b22 == b23)
	if b24|b24 == b23 {
		goto arl
	}
arm:
	cUG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.StepsLeft = b - 1
	Fn1743(m, g, cUG)
	a = m.M
	b = m.StepsLeft
	cUH = m.ExcPending
	if cUH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ML
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b21
	goto aqr
ari:
	b20 = aMr
	goto arj
arl:
	cUF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	base.MemoryCopy(m, b21, cUF, b22)
	goto arm
aqs:
	if aMs != 0 {
		goto arn
	}
	b25 = ad
aro:
	MM = b25
arp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(MM) < uint32(ad) {
		MM = MM << 1
		goto arp
	}
	m.StepsLeft = b - 1
	b26 = Fn1742(m, g, MM<<2)
	a = m.M
	b = m.StepsLeft
	cUI = m.ExcPending
	if cUI != 0 {
		goto a
	}
	b27 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if b27 == 0 {
		goto mZ
	}
	b28 = b27 << 2
	if b28 == 0 {
		goto mZ
	}
	cUJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, b26, cUJ, b28)
mZ:
	cUK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	Fn1743(m, g, cUK)
	a = m.M
	b = m.StepsLeft
	cUL = m.ExcPending
	if cUL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = MM
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b26
	goto aqt
arn:
	b25 = aMs
	goto aro
aqw:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = MN
	*(*int32)(unsafe.Add(a, uint32(p))) = aMv&255 + 1
	m.StepsLeft = b - 1
	Fn1743(m, g, MG)
	a = m.M
	b = m.StepsLeft
	cUQ = m.ExcPending
	if cUQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, bD)
	a = m.M
	b = m.StepsLeft
	cUR = m.ExcPending
	if cUR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, re)
	a = m.M
	b = m.StepsLeft
	cUS = m.ExcPending
	if cUS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, fr)
	a = m.M
	b = m.StepsLeft
	cUT = m.ExcPending
	if cUT != 0 {
		goto a
	}
	goto dY
aqx:
	b3e = 4
	cUN = *(*int32)(unsafe.Add(a, uint32(b3b+b3e)))
	if b3c == cUN {
		abW = abW + b3e
		abX = b3d
		b29 = b3a
		goto aqv
	}
	goto aqy
aqz:
	b3h = b3g
	goto aqA
apv:
	cUU = 256
	*(*uint16)(unsafe.Add(a, uint32(aMx))) = uint16(cUU)
	aMx = aMx + 2
	aMy = aMy - 1
	goto apu
arq:
	b3q = MO & 65535
	ab0 = fq
	aMz = b3q
arr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMz != 0 {
		goto ars
	}
	aMA = I
	aMB = dI
	aMC = fr
art:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMA != 0 {
		goto aru
	}
	ct = b3q
	ad = b3k
	aLI = aLI + 1
	goto ao3
apx:
	abZ = 0
arv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if abZ == I {
		goto arq
	}
	b3m = abZ + fr
	cUV = int32(*(*uint8)(unsafe.Add(a, uint32(b3m))))
	b3n = 1
	cUW = int32(*(*uint8)(unsafe.Add(a, uint32(abC+cUV<<(uint(b3n)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(b3m))) = uint8(cUW)
	abZ = abZ + b3n
	goto arv
apy:
	*(*uint16)(unsafe.Add(a, uint32(b3o))) = uint16(MO)
	b3p = MO + 1
	goto apz
ars:
	base.MemoryFill(m, ab0, int32(0), int32(1028))
	*(*int64)(unsafe.Add(a, uint32(ab0+1032))) = 9218868437227405312
	ab0 = ab0 + 1040
	aMz = aMz - 1
	goto arr
aru:
	cUZ = int32(*(*uint8)(unsafe.Add(a, uint32(aMB))))
	cU0 = int32(*(*uint8)(unsafe.Add(a, uint32(aMC))))
	aMD = fq + cU0*1040
	cU1 = *(*int32)(unsafe.Add(a, uint32(aMD)+1024))
	MP = 1
	*(*int32)(unsafe.Add(a, uint32(aMD)+1024)) = cU1 + MP
	b3r = aMD + cUZ<<2
	cU2 = *(*int32)(unsafe.Add(a, uint32(b3r)))
	*(*int32)(unsafe.Add(a, uint32(b3r))) = cU2 + MP
	aMA = aMA - MP
	aMB = aMB + MP
	aMC = aMC + MP
	goto art
aoz:
	m.StepsLeft = b - 1
	cU4 = Fn1742(m, g, t<<1)
	a = m.M
	b = m.StepsLeft
	cU5 = m.ExcPending
	if cU5 != 0 {
		goto a
	}
	fs = cU4
	goto aoA
aoC:
	cU6 = int32(*(*uint16)(unsafe.Add(a, uint32(aMF))))
	*(*uint16)(unsafe.Add(a, uint32(aMG))) = uint16(cU6)
	aME = aME - 1
	aMF = aMF + 16
	aMG = aMG + 2
	goto aoB
dZ:
	m.StepsLeft = b - 1
	Fn1743(m, g, fs)
	a = m.M
	b = m.StepsLeft
	cXa = m.ExcPending
	if cXa != 0 {
		goto a
	}
	b5F = 0
	if t != 0 {
		goto arw
	}
	fv = b5F
arx:
	Nf = aw + 14
	aNO = t
	G = b5F
ary:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aNO != 0 {
		goto arz
	}
	cXh = base.I32_div_u_s(G&65535, int32(544))
	if G == 0 {
		goto arA
	}
	if uint32(G) <= 127 {
		goto arB
	}
	if 27199 < uint32(G) {
		goto arC
	}
	be = cXh + 1
arD:
	b5W = 2192
	b5X = be * b5W
	m.StepsLeft = b - 1
	fw = Fn1742(m, g, b5X+b5W)
	a = m.M
	b = m.StepsLeft
	cXu = m.ExcPending
	if cXu != 0 {
		goto a
	}
	acB = 0
arE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if acB == b5X {
		goto arF
	}
	b7S = acB + fw
	base.MemoryFill(m, b7S, int32(0), int32(2180))
	*(*int64)(unsafe.Add(a, uint32(b7S+2184))) = 9218868437227405312
	acB = acB + 2192
	goto arE
aoD:
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	goto dZ
aoE:
	aMH = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b3t = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ab1 = b3t + 1
	if uint32(aMH) < uint32(ab1) {
		goto arG
	}
	ab2 = ab1
	b3A = b3t
arH:
	aMI = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if uint32(aMI) < uint32(ab2) {
		goto arI
	}
	b3F = b3A
arJ:
	b3G = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3G
	cVh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cVi = 0
	*(*uint8)(unsafe.Add(a, uint32(cVh+b3F))) = uint8(cVi)
	b3H = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b3H + b3G
	cVj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(cVj+b3H<<2))) = t
	goto dZ
arG:
	if aMH != 0 {
		goto arK
	}
	b3u = ab1
arL:
	MQ = b3u
arM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(MQ) < uint32(ab1) {
		MQ = MQ << 1
		goto arM
	}
	m.StepsLeft = b - 1
	b3v = Fn1742(m, g, MQ)
	a = m.M
	b = m.StepsLeft
	cU8 = m.ExcPending
	if cU8 != 0 {
		goto a
	}
	b3w = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b3x = 0
	b3y = base.B2i32(b3w == b3x)
	if b3y|b3y == b3x {
		goto arN
	}
arO:
	cVa = *(*int32)(unsafe.Add(a, uint32(A)+8))
	m.StepsLeft = b - 1
	Fn1743(m, g, cVa)
	a = m.M
	b = m.StepsLeft
	cVb = m.ExcPending
	if cVb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = MQ
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b3v
	b3z = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ab2 = b3z + 1
	b3A = b3z
	goto arH
arK:
	b3u = aMH
	goto arL
arN:
	cU9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	base.MemoryCopy(m, b3v, cU9, b3w)
	goto arO
arI:
	if aMI != 0 {
		goto arP
	}
	b3B = ab2
arQ:
	MR = b3B
arR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(MR) < uint32(ab2) {
		MR = MR << 1
		goto arR
	}
	m.StepsLeft = b - 1
	b3C = Fn1742(m, g, MR<<2)
	a = m.M
	b = m.StepsLeft
	cVc = m.ExcPending
	if cVc != 0 {
		goto a
	}
	b3D = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if b3D == 0 {
		goto m0
	}
	b3E = b3D << 2
	if b3E == 0 {
		goto m0
	}
	cVd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	base.MemoryCopy(m, b3C, cVd, b3E)
m0:
	cVe = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	Fn1743(m, g, cVe)
	a = m.M
	b = m.StepsLeft
	cVf = m.ExcPending
	if cVf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = MR
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b3C
	cVg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3F = cVg
	goto arJ
arP:
	b3B = aMI
	goto arQ
aoF:
	bd = 50
	goto aoG
aoI:
	cVl = base.I32_div_u_s(t, bd)
	Ca = 0
	aMJ = 7
arS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Ca != bd {
		goto arT
	}
	cVq = base.I32_div_u_s(t<<1, int32(40))
	b3R = cVq + bd + 99
	cVr = base.I32_rem_u_s(b3R, bd)
	MS = ft + bd*2832
	b3S = 7
	ab5 = 0
arU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3R-cVr != ab5 {
		goto arV
	}
	m.StepsLeft = b - 1
	fu = Fn1742(m, g, t)
	a = m.M
	b = m.StepsLeft
	cVz = m.ExcPending
	if cVz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	MT = Fn1742(m, g, bd*5632)
	a = m.M
	b = m.StepsLeft
	cVA = m.ExcPending
	if cVA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ab7 = Fn1742(m, g, bd<<3)
	a = m.M
	b = m.StepsLeft
	cVB = m.ExcPending
	if cVB != 0 {
		goto a
	}
	b3Z = int32(uint32(bd+7)>>3) * t
	if b3Z != 0 {
		goto arW
	}
	MU = 0
arX:
	m.StepsLeft = b - 1
	ab8 = Fn1742(m, g, bd<<1)
	a = m.M
	b = m.StepsLeft
	cVE = m.ExcPending
	if cVE != 0 {
		goto a
	}
	b30 = 10
	cVF = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if b30 < cVF {
		goto arY
	}
	b31 = 3
arZ:
	b32 = 2
	b33 = fu - b32
	b34 = 0
	cv = bd
	aMQ = b34
	ae = b34
ar0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMQ != b31 {
		goto ar1
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, MT)
	a = m.M
	b = m.StepsLeft
	cVM = m.ExcPending
	if cVM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, ab7)
	a = m.M
	b = m.StepsLeft
	cVN = m.ExcPending
	if cVN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, MU)
	a = m.M
	b = m.StepsLeft
	cVO = m.ExcPending
	if cVO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, ab8)
	a = m.M
	b = m.StepsLeft
	cVP = m.ExcPending
	if cVP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, ft)
	a = m.M
	b = m.StepsLeft
	cVQ = m.ExcPending
	if cVQ != 0 {
		goto a
	}
	if ae == 0 {
		goto ar2
	}
	m.StepsLeft = b - 1
	b4c = Fn1742(m, g, ae<<2)
	a = m.M
	b = m.StepsLeft
	cVR = m.ExcPending
	if cVR != 0 {
		goto a
	}
	b4d = ae + 256
	if b4d != 0 {
		b4f = b4d
		b4g = b4c
		goto m1
	}
	b4e = 0
	aM6 = b4e
	rj = b4c
	bF = b4e
ar3:
	aM7 = 0
	MZ = int32(uint32(ae<<4+1008) >> 6)
	if MZ != 0 {
		goto ar4
	}
	b4i = aM7
	b4j = aM7
ar5:
	if ae != 0 {
		goto ar6
	}
	M0 = aM7
ar7:
	m.StepsLeft = b - 1
	aM8 = Fn1742(m, g, 49176)
	a = m.M
	b = m.StepsLeft
	cV0 = m.ExcPending
	if cV0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aI = Fn1742(m, g, 5664)
	a = m.M
	b = m.StepsLeft
	cV1 = m.ExcPending
	if cV1 != 0 {
		goto a
	}
	if aM6 != 0 {
		goto ar8
	}
ar9:
	acf = bF + 1024
	if bF != 0 {
		goto asa
	}
	b4m = 0
asb:
	b4n = 0
	b4o = 0
	aM9 = b4n
asc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4p = b4m + aM9<<2
	M1 = b4o + 1
asd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4q = b4n - t + M1
	if b4q == 1 {
		goto ase
	}
	cV2 = *(*int32)(unsafe.Add(a, uint32(b4p)))
	*(*int32)(unsafe.Add(a, uint32(b4p))) = cV2 + 1
	if b4q != 0 {
		goto asf
	}
asg:
	b4o = M1
	aM9 = aM9 + 1
	goto asc
arT:
	b3K = base.I32_div_u_s(Ca*t, bd)
	if Ca != 0 {
		goto ash
	}
	aMK = b3K
	b3M = aMJ
asi:
	aML = ft + Ca*2832
	cVn = *(*int32)(unsafe.Add(a, uint32(aML)+2816))
	b3N = 40
	*(*int32)(unsafe.Add(a, uint32(aML)+2816)) = cVn + b3N
	if uint32(aMK+b3N) < uint32(t) {
		goto asj
	}
	b3O = t - 41
ask:
	ab4 = 0
asl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab4 != 80 {
		goto asm
	}
	Ca = Ca + 1
	aMJ = b3M
	goto arS
ash:
	b3L = aMJ * 16807
	cVm = base.I32_rem_u_s(b3L, cVl)
	aMK = cVm + b3K
	b3M = b3L
	goto asi
asj:
	b3O = aMK
	goto ask
asm:
	cVo = int32(*(*uint16)(unsafe.Add(a, uint32(ab4+(fs+b3O<<1)))))
	b3P = 2
	b3Q = aML + cVo<<(uint(b3P)%32)
	cVp = *(*int32)(unsafe.Add(a, uint32(b3Q)))
	*(*int32)(unsafe.Add(a, uint32(b3Q))) = cVp + 1
	ab4 = ab4 + b3P
	goto asl
arV:
	base.MemoryFill(m, MS, int32(0), int32(2816))
	*(*int32)(unsafe.Add(a, uint32(MS)+2816)) = 40
	*(*int64)(unsafe.Add(a, uint32(MS)+2824)) = 9218868437227405312
	b3T = b3S * 16807
	cVs = base.I32_rem_u_s(b3T, t-39)
	aMM = -40
	aMN = fs + cVs<<1
asn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMM != 0 {
		goto aso
	}
	cVv = base.I32_rem_u_s(ab5, bd)
	aMO = ft + cVv*2832
	cVw = *(*int32)(unsafe.Add(a, uint32(aMO)+2816))
	*(*int32)(unsafe.Add(a, uint32(aMO)+2816)) = cVw + 40
	b3X = 0
	ab6 = b3X
	aMP = b3X
asp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab6 != 2816 {
		goto asq
	}
	b3S = b3T
	ab5 = ab5 + 1
	goto arU
aso:
	cVt = int32(*(*uint16)(unsafe.Add(a, uint32(aMN))))
	b3U = 2
	b3V = MS + cVt<<(uint(b3U)%32)
	cVu = *(*int32)(unsafe.Add(a, uint32(b3V)))
	b3W = 1
	*(*int32)(unsafe.Add(a, uint32(b3V))) = cVu + b3W
	aMM = aMM + b3W
	aMN = aMN + b3U
	goto asn
asq:
	b3Y = aMO + aMP<<2
	cVx = *(*int32)(unsafe.Add(a, uint32(b3Y)))
	cVy = *(*int32)(unsafe.Add(a, uint32(ab6+MS)))
	*(*int32)(unsafe.Add(a, uint32(b3Y))) = cVx + cVy
	ab6 = ab6 + 4
	aMP = aMP + 1
	goto asp
arW:
	m.StepsLeft = b - 1
	cVC = Fn1742(m, g, b3Z)
	a = m.M
	b = m.StepsLeft
	cVD = m.ExcPending
	if cVD != 0 {
		goto a
	}
	MU = cVC
	goto arX
arY:
	b31 = b30
	goto arZ
m2:
	aNH = ab8
	aNI = cv
asr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aNI != 0 {
		goto ass
	}
	b5w = 0
	acv = b5w
	Ne = b5w
ast:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if acv == t {
		goto asu
	}
	cW4 = int32(*(*uint8)(unsafe.Add(a, uint32(acv+fu))))
	b5z = ab8 + cW4<<1
	cW5 = int32(*(*uint16)(unsafe.Add(a, uint32(b5z))))
	if cW5 == 256 {
		goto asv
	}
	b5A = Ne
asw:
	acv = acv + 1
	Ne = b5A
	goto ast
ar1:
	if uint32(cv) <= 1 {
		goto asx
	}
	b36 = cv * 5632
	if b36 != 0 {
		goto asy
	}
asz:
	ab9 = int32(uint32(cv+7) >> 3)
	aMT = cv
	aMU = MT
	aMV = ft + 2816
asA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMT == 0 {
		goto asB
	}
	aMX = *(*int32)(unsafe.Add(a, uint32(aMV)))
	if uint32(aMX) <= 255 {
		goto asC
	}
	m.StepsLeft = b - 1
	dcw = Fn26200(m, base.F64_convert_i32_u(aMX))
	a = m.M
	b = m.StepsLeft
	cf5 = dcw
asD:
	*(*float64)(unsafe.Add(a, uint32(aMU))) = cf5
	aMT = aMT - 1
	aMU = aMU + 8
	aMV = aMV + 2832
	goto asA
asx:
	aMR = t
	aMS = fu
asE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMR == 0 {
		b5v = 1
		goto m2
	}
	cVG = 0
	*(*uint8)(unsafe.Add(a, uint32(aMS))) = uint8(cVG)
	b35 = 1
	aMR = aMR - b35
	aMS = aMS + b35
	goto asE
asy:
	base.MemoryFill(m, MT, int32(0), b36)
	goto asz
asF:
	aMY = 704
	aMZ = ft + 2812
	aM0 = cv * 5624
asG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aMY != 0 {
		goto asH
	}
	if aMW != 0 {
		goto asI
	}
asJ:
	b37 = t * ab9
	if b37 != 0 {
		goto asK
	}
asL:
	ri = 0
	aTv = float64(0)
asM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ri != t {
		goto asN
	}
	cVK = int32(*(*uint8)(unsafe.Add(a, uint32(t+fu-1))))
	MX = t
	MY = cVK
	aM4 = MU + ab9*(t-b32)
	ace = 1
asO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if MX == 1 {
		b5v = ace
		goto m2
	}
	cVL = int32(*(*uint8)(unsafe.Add(a, uint32(aM4+int32(uint32(MY&248)>>3)))))
	if int32(uint32(cVL)>>(uint(MY&7)%32))&1 != 0 {
		goto asP
	}
	aM5 = MY
	b4b = ace
asQ:
	*(*uint8)(unsafe.Add(a, uint32(MX+b33))) = uint8(aM5)
	MX = MX - 1
	MY = aM5
	aM4 = aM4 + (0 - ab9)
	ace = b4b
	goto asO
asB:
	aMW = cv << 3
	goto asF
asC:
	dcv = *(*float64)(unsafe.Add(a, uint32(aMX<<3)+uint32(_consts[9])))
	cf5 = dcv
	goto asD
asR:
	aMY = aMY - 1
	aMZ = aMZ - 4
	aM0 = aM0 - aMW
	goto asG
asH:
	aca = MT
	aM1 = cv
	aM2 = aMZ
asS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM1 == 0 {
		goto asR
	}
	dcx = *(*float64)(unsafe.Add(a, uint32(aca)))
	acb = *(*int32)(unsafe.Add(a, uint32(aM2)))
	if acb == 0 {
		aTu = float64(-2)
		goto m3
	}
	if uint32(acb) <= 255 {
		goto asT
	}
	m.StepsLeft = b - 1
	dcz = Fn26200(m, base.F64_convert_i32_u(acb))
	a = m.M
	b = m.StepsLeft
	aTu = dcz
m3:
	*(*float64)(unsafe.Add(a, uint32(aca+aM0))) = base.F64_sub(dcx, aTu)
	aca = aca + 8
	aM1 = aM1 - 1
	aM2 = aM2 + 2832
	goto asS
asT:
	dcy = *(*float64)(unsafe.Add(a, uint32(acb<<3)+uint32(_consts[9])))
	aTu = dcy
	goto m3
asI:
	base.MemoryFill(m, ab7, int32(0), aMW)
	goto asJ
asK:
	base.MemoryFill(m, MU, int32(0), b37)
	goto asL
asN:
	cVH = int32(*(*uint16)(unsafe.Add(a, uint32(fs+ri<<1))))
	acc = ab7
	acd = 0
	aM3 = MT + cv*cVH<<3
	aeT = float64(1e+99)
asU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if acd != cv {
		goto asV
	}
	cf7 = float64(13.5)
	if uint32(ri) < 2000 {
		goto asW
	}
	aTx = cf7
asX:
	MV = ab7
	MW = 0
asY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if MW != cv {
		goto asZ
	}
	ri = ri + 1
	aTv = base.F64_add(aTv, float64(1))
	goto asM
asV:
	dcA = *(*float64)(unsafe.Add(a, uint32(aM3)))
	dcB = *(*float64)(unsafe.Add(a, uint32(acc)))
	aTw = base.F64_add(dcA, dcB)
	*(*float64)(unsafe.Add(a, uint32(acc))) = aTw
	if base.F64_gt(aeT, aTw) != 0 {
		goto as0
	}
	cf6 = aeT
as1:
	b38 = 8
	acc = acc + b38
	acd = acd + 1
	aM3 = aM3 + b38
	aeT = cf6
	goto asU
as0:
	*(*uint8)(unsafe.Add(a, uint32(ri+fu))) = uint8(acd)
	cf6 = aTw
	goto as1
asW:
	aTx = base.F64_mul(base.F64_add(base.F64_mul(aTv, float64(3.5000000000000004e-05)), float64(0.77)), cf7)
	goto asX
asZ:
	dcC = *(*float64)(unsafe.Add(a, uint32(MV)))
	cf8 = base.F64_sub(dcC, aeT)
	*(*float64)(unsafe.Add(a, uint32(MV))) = cf8
	if base.F64_le(aTx, cf8) != 0 {
		goto as2
	}
as3:
	MV = MV + 8
	MW = MW + 1
	goto asY
as2:
	*(*float64)(unsafe.Add(a, uint32(MV))) = aTx
	b39 = MU + ri*ab9 + int32(uint32(MW)>>3)
	cVI = int32(*(*uint8)(unsafe.Add(a, uint32(b39))))
	cVJ = int32(int64(cVI) | int64(int32(1)<<(uint(MW&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b39))) = uint8(cVJ)
	goto as3
asP:
	b4a = int32(*(*uint8)(unsafe.Add(a, uint32(MX+b33))))
	aM5 = b4a
	b4b = ace + base.B2i32(MY&255 != b4a)
	goto asQ
m1:
	b4h = b4f << 2
	m.StepsLeft = b - 1
	cVS = Fn1742(m, g, b4h)
	a = m.M
	b = m.StepsLeft
	cVT = m.ExcPending
	if cVT != 0 {
		goto a
	}
	aM6 = b4h
	rj = b4g
	bF = cVS
	goto ar3
ar2:
	b4f = 256
	b4g = 0
	goto m1
ar4:
	m.StepsLeft = b - 1
	cVU = Fn1742(m, g, MZ*2832)
	a = m.M
	b = m.StepsLeft
	cVV = m.ExcPending
	if cVV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cVW = Fn1742(m, g, MZ<<2)
	a = m.M
	b = m.StepsLeft
	cVX = m.ExcPending
	if cVX != 0 {
		goto a
	}
	b4i = cVW
	b4j = cVU
	goto ar5
ar6:
	b4k = 64
	if uint32(b4k) <= uint32(ae) {
		goto as4
	}
	b4l = ae
as5:
	m.StepsLeft = b - 1
	cVY = Fn1742(m, g, b4l*2832)
	a = m.M
	b = m.StepsLeft
	cVZ = m.ExcPending
	if cVZ != 0 {
		goto a
	}
	M0 = cVY
	goto ar7
as4:
	b4l = b4k
	goto as5
ar8:
	base.MemoryFill(m, bF, int32(0), aM6)
	goto ar9
asa:
	b4m = acf
	goto asb
as6:
	Cb = b4i
	rk = MZ
	jZ = b4j
	rl = MZ
	aNc = rj
	b4x = acg
	ach = acg
	bG = acg
	aci = ae
	M2 = b4r
	acj = acg
as7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(M2) < uint32(ae) {
		goto as8
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, M0)
	a = m.M
	b = m.StepsLeft
	cWh = m.ExcPending
	if cWh != 0 {
		goto a
	}
	b4T = bG << 6
	b4U = int32(uint32(bG)>>1) * bG
	if uint32(b4T) < uint32(b4U) {
		goto as9
	}
	acn = b4U
ata:
	if 2049 <= uint32(acn) {
		goto atb
	}
	aNr = aM8
atc:
	b4W = 0
	if bG != 0 {
		goto atd
	}
	M6 = b4W
ate:
	aco = b4W
	aNs = M6
atf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aco != bG {
		goto atg
	}
	m.StepsLeft = b - 1
	cWn = Fn1694(m, jZ, aI, Cb, rj, M6, aNr, bG, ae, 256, acn)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1743(m, g, aNr)
	a = m.M
	b = m.StepsLeft
	cWo = m.ExcPending
	if cWo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Cb)
	a = m.M
	b = m.StepsLeft
	cWp = m.ExcPending
	if cWp != 0 {
		goto a
	}
	if bG != 0 {
		goto ath
	}
	M7 = 0
ati:
	aNt = M7
	aNu = bG
atj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aNu != 0 {
		goto atk
	}
	Ce = aI + 2832
	aNv = 0
	M8 = aNv
	aNw = aNv
	acp = aNv
atl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if M8 != ae {
		goto atm
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, aI)
	a = m.M
	b = m.StepsLeft
	cWI = m.ExcPending
	if cWI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, M6)
	a = m.M
	b = m.StepsLeft
	cWJ = m.ExcPending
	if cWJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, jZ)
	a = m.M
	b = m.StepsLeft
	cWK = m.ExcPending
	if cWK != 0 {
		goto a
	}
	aNB = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if uint32(aNB) < uint32(ae) {
		goto atn
	}
ato:
	aNC = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if uint32(aNC) < uint32(ae) {
		goto atp
	}
atq:
	aND = 0
	aNE = aND
	aNF = aND
	Nd = aND
atr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	act = aNE << 2
	acu = aNE
	b5k = 0
ats:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == acu {
		goto att
	}
	cWT = *(*int32)(unsafe.Add(a, uint32(act+acf)))
	b5l = cWT + b5k
	b5m = act + rj
	b5n = *(*int32)(unsafe.Add(a, uint32(b5m)))
	b5o = acu + 1
	if b5o != ae {
		goto atu
	}
atv:
	cWV = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b5q = 2
	aNG = int32(*(*uint8)(unsafe.Add(a, uint32(M7+b5n<<(uint(b5q)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(cWV+Nd))) = uint8(aNG)
	cWW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(cWW+Nd<<(uint(b5q)%32)))) = b5l
	b5r = aNF & 255
	if uint32(aNG) < uint32(b5r) {
		goto atw
	}
	b5s = aNG
atx:
	b5t = 1
	aNE = acu + b5t
	aNF = b5s
	Nd = Nd + b5t
	goto atr
ase:
	b4r = 0
	aNa = bF + 512
	if bF != 0 {
		goto aty
	}
	b4s = b4r
atz:
	b4t = bF + 256
	if bF != 0 {
		goto atA
	}
	aNb = 0
atB:
	b4u = bF + 768
	acg = 0
	goto as6
aty:
	b4s = aNa
	goto atz
atA:
	aNb = b4t
	goto atB
asf:
	b4v = 1
	b4w = M1 + fu
	cV3 = int32(*(*uint8)(unsafe.Add(a, uint32(b4w-b4v))))
	cV4 = int32(*(*uint8)(unsafe.Add(a, uint32(b4w))))
	if cV3 == cV4 {
		M1 = M1 + b4v
		goto asd
	}
	goto asg
atC:
	b5u = -64
	Cb = aNk
	rk = b4P
	jZ = aNi
	rl = b4L
	aNc = aNc + 256
	b4x = ack
	ach = Cd + ach
	bG = bG + acm
	aci = aci + b5u
	M2 = M2 - b5u
	acj = Cd + acj
	goto as7
as8:
	b4y = 64
	if uint32(b4y) <= uint32(aci) {
		goto atD
	}
	aNd = aci
atE:
	rm = 0
	ack = b4x
atF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rm != aNd {
		goto atG
	}
	b4G = 64
	b4H = ae - M2
	if uint32(b4G) <= uint32(b4H) {
		goto atH
	}
	aNg = b4H
atI:
	m.StepsLeft = b - 1
	acm = Fn1694(m, M0, aI, bF, b4s, aNb, aM8, aNg, aNg, 64, 2048)
	a = m.M
	b = m.StepsLeft
	aNh = acm + ach
	if uint32(aNh) <= uint32(rl) {
		goto atJ
	}
	if rl != 0 {
		goto atK
	}
	b4I = aNh
atL:
	M3 = b4I
atM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(M3) < uint32(aNh) {
		M3 = M3 << 1
		goto atM
	}
	m.StepsLeft = b - 1
	b4J = Fn1742(m, g, M3*2832)
	a = m.M
	b = m.StepsLeft
	cV7 = m.ExcPending
	if cV7 != 0 {
		goto a
	}
	if rl == 0 {
		goto m4
	}
	b4K = rl * 2832
	if b4K == 0 {
		goto m4
	}
	base.MemoryCopy(m, b4J, jZ, b4K)
m4:
	m.StepsLeft = b - 1
	Fn1743(m, g, jZ)
	a = m.M
	b = m.StepsLeft
	cV8 = m.ExcPending
	if cV8 != 0 {
		goto a
	}
	b4L = M3
	aNi = b4J
atN:
	aNj = acj + acm
	if uint32(aNj) <= uint32(rk) {
		goto atO
	}
	if rk != 0 {
		goto atP
	}
	b4M = aNj
atQ:
	M4 = b4M
atR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(M4) < uint32(aNj) {
		M4 = M4 << 1
		goto atR
	}
	m.StepsLeft = b - 1
	b4N = Fn1742(m, g, M4<<2)
	a = m.M
	b = m.StepsLeft
	cV9 = m.ExcPending
	if cV9 != 0 {
		goto a
	}
	if rk == 0 {
		goto m5
	}
	b4O = rk << 2
	if b4O == 0 {
		goto m5
	}
	base.MemoryCopy(m, b4N, Cb, b4O)
m5:
	m.StepsLeft = b - 1
	Fn1743(m, g, Cb)
	a = m.M
	b = m.StepsLeft
	cWa = m.ExcPending
	if cWa != 0 {
		goto a
	}
	b4P = M4
	aNk = b4N
atS:
	M5 = aNb
	Cd = 0
	aNl = aNi + ach*2832
	aNm = aNk + acj<<2
atT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Cd == acm {
		goto atU
	}
	cWd = *(*int32)(unsafe.Add(a, uint32(M5)))
	aNq = 2832
	base.MemoryCopy(m, aNl, M0+cWd*aNq, aNq)
	cWe = *(*int32)(unsafe.Add(a, uint32(M5)))
	b4R = 2
	cWf = *(*int32)(unsafe.Add(a, uint32(bF+cWe<<(uint(b4R)%32))))
	*(*int32)(unsafe.Add(a, uint32(aNm))) = cWf
	cWg = *(*int32)(unsafe.Add(a, uint32(M5)))
	*(*int32)(unsafe.Add(a, uint32(b4u+cWg<<(uint(b4R)%32)))) = Cd
	b4S = 4
	M5 = M5 + b4S
	Cd = Cd + 1
	aNl = aNl + aNq
	aNm = aNm + b4S
	goto atT
atD:
	aNd = b4y
	goto atE
atG:
	acl = rm << 2
	b4z = *(*int32)(unsafe.Add(a, uint32(acf+M2<<2+acl)))
	b4A = 0
	Cc = M0 + rm*2832
	base.MemoryFill(m, Cc, b4A, int32(2820))
	*(*int64)(unsafe.Add(a, uint32(Cc)+2824)) = 9218868437227405312
	aNe = b4A
	aNf = fs + ack<<1
atV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aNe == b4z {
		m.StepsLeft = b - 1
		dcD = Fn1670(m, Cc)
		a = m.M
		b = m.StepsLeft
		*(*float64)(unsafe.Add(a, uint32(Cc)+2824)) = dcD
		*(*int32)(unsafe.Add(a, uint32(acl+b4t))) = rm
		*(*int32)(unsafe.Add(a, uint32(acl+aNa))) = rm
		b4F = 1
		*(*int32)(unsafe.Add(a, uint32(acl+bF))) = b4F
		rm = rm + b4F
		ack = b4z + ack
		goto atF
	}
	b4B = 1
	b4C = aNe + b4B
	*(*int32)(unsafe.Add(a, uint32(Cc)+2816)) = b4C
	cV5 = int32(*(*uint16)(unsafe.Add(a, uint32(aNf))))
	b4D = 2
	b4E = Cc + cV5<<(uint(b4D)%32)
	cV6 = *(*int32)(unsafe.Add(a, uint32(b4E)))
	*(*int32)(unsafe.Add(a, uint32(b4E))) = cV6 + b4B
	aNe = b4C
	aNf = aNf + b4D
	goto atV
atH:
	aNg = b4G
	goto atI
atJ:
	b4L = rl
	aNi = jZ
	goto atN
atK:
	b4I = rl
	goto atL
atO:
	b4P = rk
	aNk = Cb
	goto atS
atP:
	b4M = rk
	goto atQ
atU:
	aNn = aNc
	aNo = aNa
	aNp = aNd
atW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aNp == 0 {
		goto atC
	}
	cWb = *(*int32)(unsafe.Add(a, uint32(aNo)))
	cWc = *(*int32)(unsafe.Add(a, uint32(b4u+cWb<<2)))
	*(*int32)(unsafe.Add(a, uint32(aNn))) = cWc + bG
	b4Q = 4
	aNn = aNn + b4Q
	aNo = aNo + b4Q
	aNp = aNp - 1
	goto atW
as9:
	acn = b4T
	goto ata
atb:
	m.StepsLeft = b - 1
	Fn1743(m, g, aM8)
	a = m.M
	b = m.StepsLeft
	cWi = m.ExcPending
	if cWi != 0 {
		goto a
	}
	b4V = 24
	m.StepsLeft = b - 1
	cWj = Fn1742(m, g, acn*b4V+b4V)
	a = m.M
	b = m.StepsLeft
	cWk = m.ExcPending
	if cWk != 0 {
		goto a
	}
	aNr = cWj
	goto atc
atd:
	m.StepsLeft = b - 1
	cWl = Fn1742(m, g, bG<<2)
	a = m.M
	b = m.StepsLeft
	cWm = m.ExcPending
	if cWm != 0 {
		goto a
	}
	M6 = cWl
	goto ate
atg:
	*(*int32)(unsafe.Add(a, uint32(aNs))) = aco
	aco = aco + 1
	aNs = aNs + 4
	goto atf
ath:
	m.StepsLeft = b - 1
	cWq = Fn1742(m, g, bG<<2)
	a = m.M
	b = m.StepsLeft
	cWr = m.ExcPending
	if cWr != 0 {
		goto a
	}
	M7 = cWq
	goto ati
atk:
	*(*int32)(unsafe.Add(a, uint32(aNt))) = -1
	aNt = aNt + 4
	aNu = aNu - 1
	goto atj
atm:
	b4X = 0
	base.MemoryFill(m, aI, b4X, int32(2820))
	*(*int64)(unsafe.Add(a, uint32(aI)+2824)) = 9218868437227405312
	b4Y = M8 << 2
	acq = b4X
	aNx = fs + aNw<<1
atX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cWs = *(*int32)(unsafe.Add(a, uint32(acf+b4Y)))
	if uint32(acq) < uint32(cWs) {
		goto atY
	}
	b43 = b4Y + rj
	if M8 != 0 {
		goto atZ
	}
	b44 = rj
at0:
	b45 = *(*int32)(unsafe.Add(a, uint32(b44)))
	aNy = jZ + b45*2832
	cWv = *(*int32)(unsafe.Add(a, uint32(aI)+2816))
	if cWv == 0 {
		goto at1
	}
	base.MemoryCopy(m, Ce, aI, int32(2832))
	cWw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	cWx = *(*int32)(unsafe.Add(a, uint32(aNy)+2816))
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31]))) = cWw + cWx
	M9 = 0
at2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if M9 != 2816 {
		goto at3
	}
	m.StepsLeft = b - 1
	dcE = Fn1670(m, Ce)
	a = m.M
	b = m.StepsLeft
	dcF = *(*float64)(unsafe.Add(a, uint32(aNy)+2824))
	cf9 = base.F64_sub(dcE, dcF)
at4:
	acr = M6
	aNz = cWn
	acs = b45
	aTy = cf9
at5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aNz != 0 {
		goto at6
	}
	*(*int32)(unsafe.Add(a, uint32(b43))) = acs
	b49 = M7 + acs<<2
	cWH = *(*int32)(unsafe.Add(a, uint32(b49)))
	if cWH == -1 {
		goto at7
	}
	b5a = acp
at8:
	M8 = M8 + 1
	aNw = acq + aNw
	acp = b5a
	goto atl
atY:
	b4Z = 1
	b40 = acq + b4Z
	*(*int32)(unsafe.Add(a, uint32(aI)+2816)) = b40
	cWt = int32(*(*uint16)(unsafe.Add(a, uint32(aNx))))
	b41 = 2
	b42 = aI + cWt<<(uint(b41)%32)
	cWu = *(*int32)(unsafe.Add(a, uint32(b42)))
	*(*int32)(unsafe.Add(a, uint32(b42))) = cWu + b4Z
	acq = b40
	aNx = aNx + b41
	goto atX
atZ:
	b44 = b43 - 4
	goto at0
at1:
	cf9 = float64(0)
	goto at4
at3:
	b46 = M9 + Ce
	cWy = *(*int32)(unsafe.Add(a, uint32(b46)))
	cWz = *(*int32)(unsafe.Add(a, uint32(M9+aNy)))
	*(*int32)(unsafe.Add(a, uint32(b46))) = cWy + cWz
	M9 = M9 + 4
	goto at2
at6:
	cWA = *(*int32)(unsafe.Add(a, uint32(acr)))
	aNA = jZ + cWA*2832
	cWB = *(*int32)(unsafe.Add(a, uint32(aI)+2816))
	if cWB == 0 {
		goto at9
	}
	base.MemoryCopy(m, Ce, aI, int32(2832))
	cWC = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	cWD = *(*int32)(unsafe.Add(a, uint32(aNA)+2816))
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31]))) = cWC + cWD
	Na = 0
aua:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Na != 2816 {
		goto aub
	}
	m.StepsLeft = b - 1
	dcG = Fn1670(m, Ce)
	a = m.M
	b = m.StepsLeft
	dcH = *(*float64)(unsafe.Add(a, uint32(aNA)+2824))
	aTz = base.F64_sub(dcG, dcH)
auc:
	if base.F64_gt(aTy, aTz) != 0 {
		goto aud
	}
	b48 = acs
	cga = aTy
aue:
	acr = acr + 4
	aNz = aNz - 1
	acs = b48
	aTy = cga
	goto at5
at9:
	aTz = float64(0)
	goto auc
aub:
	b47 = Na + Ce
	cWE = *(*int32)(unsafe.Add(a, uint32(b47)))
	cWF = *(*int32)(unsafe.Add(a, uint32(Na+aNA)))
	*(*int32)(unsafe.Add(a, uint32(b47))) = cWE + cWF
	Na = Na + 4
	goto aua
aud:
	cWG = *(*int32)(unsafe.Add(a, uint32(acr)))
	b48 = cWG
	cga = aTz
	goto aue
at7:
	*(*int32)(unsafe.Add(a, uint32(b49))) = acp
	b5a = acp + 1
	goto at8
atn:
	if aNB != 0 {
		goto auf
	}
	b5b = ae
aug:
	Nb = b5b
auh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Nb) < uint32(ae) {
		Nb = Nb << 1
		goto auh
	}
	m.StepsLeft = b - 1
	b5c = Fn1742(m, g, Nb)
	a = m.M
	b = m.StepsLeft
	cWL = m.ExcPending
	if cWL != 0 {
		goto a
	}
	b5d = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b5e = 0
	b5f = base.B2i32(b5d == b5e)
	if b5f|b5f == b5e {
		goto aui
	}
auj:
	cWN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	m.StepsLeft = b - 1
	Fn1743(m, g, cWN)
	a = m.M
	b = m.StepsLeft
	cWO = m.ExcPending
	if cWO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = Nb
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b5c
	goto ato
auf:
	b5b = aNB
	goto aug
aui:
	cWM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	base.MemoryCopy(m, b5c, cWM, b5d)
	goto auj
atp:
	if aNC != 0 {
		goto auk
	}
	b5g = ae
aul:
	Nc = b5g
aum:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Nc) < uint32(ae) {
		Nc = Nc << 1
		goto aum
	}
	m.StepsLeft = b - 1
	b5h = Fn1742(m, g, Nc<<2)
	a = m.M
	b = m.StepsLeft
	cWP = m.ExcPending
	if cWP != 0 {
		goto a
	}
	b5i = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if b5i == 0 {
		goto m6
	}
	b5j = b5i << 2
	if b5j == 0 {
		goto m6
	}
	cWQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	base.MemoryCopy(m, b5h, cWQ, b5j)
m6:
	cWR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	Fn1743(m, g, cWR)
	a = m.M
	b = m.StepsLeft
	cWS = m.ExcPending
	if cWS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = Nc
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b5h
	goto atq
auk:
	b5g = aNC
	goto aul
att:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Nd
	*(*int32)(unsafe.Add(a, uint32(A))) = aNF&255 + 1
	m.StepsLeft = b - 1
	Fn1743(m, g, M7)
	a = m.M
	b = m.StepsLeft
	cWX = m.ExcPending
	if cWX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, bF)
	a = m.M
	b = m.StepsLeft
	cWY = m.ExcPending
	if cWY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, rj)
	a = m.M
	b = m.StepsLeft
	cWZ = m.ExcPending
	if cWZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, fu)
	a = m.M
	b = m.StepsLeft
	cW0 = m.ExcPending
	if cW0 != 0 {
		goto a
	}
	goto dZ
atu:
	b5p = 4
	cWU = *(*int32)(unsafe.Add(a, uint32(b5m+b5p)))
	if b5n == cWU {
		act = act + b5p
		acu = b5o
		b5k = b5l
		goto ats
	}
	goto atv
atw:
	b5s = b5r
	goto atx
ass:
	cW1 = 256
	*(*uint16)(unsafe.Add(a, uint32(aNH))) = uint16(cW1)
	aNH = aNH + 2
	aNI = aNI - 1
	goto asr
aun:
	b5B = Ne & 65535
	acx = ft
	aNJ = b5B
auo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aNJ != 0 {
		goto aup
	}
	aNK = t
	aNL = fs
	aNM = fu
auq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aNK != 0 {
		goto aur
	}
	cv = b5B
	aMQ = aMQ + 1
	ae = b5v
	goto ar0
asu:
	acw = 0
aus:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if acw == t {
		goto aun
	}
	b5x = acw + fu
	cW2 = int32(*(*uint8)(unsafe.Add(a, uint32(b5x))))
	b5y = 1
	cW3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab8+cW2<<(uint(b5y)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(b5x))) = uint8(cW3)
	acw = acw + b5y
	goto aus
asv:
	*(*uint16)(unsafe.Add(a, uint32(b5z))) = uint16(Ne)
	b5A = Ne + 1
	goto asw
aup:
	base.MemoryFill(m, acx, int32(0), int32(2820))
	*(*int64)(unsafe.Add(a, uint32(acx+2824))) = 9218868437227405312
	acx = acx + 2832
	aNJ = aNJ - 1
	goto auo
aur:
	cW6 = int32(*(*uint8)(unsafe.Add(a, uint32(aNM))))
	aNN = ft + cW6*2832
	cW7 = *(*int32)(unsafe.Add(a, uint32(aNN)+2816))
	acy = 1
	*(*int32)(unsafe.Add(a, uint32(aNN)+2816)) = cW7 + acy
	cW8 = int32(*(*uint16)(unsafe.Add(a, uint32(aNL))))
	b5C = 2
	b5D = aNN + cW8<<(uint(b5C)%32)
	cW9 = *(*int32)(unsafe.Add(a, uint32(b5D)))
	*(*int32)(unsafe.Add(a, uint32(b5D))) = cW9 + acy
	aNK = aNK - acy
	aNL = aNL + b5C
	aNM = aNM + acy
	goto auq
arw:
	m.StepsLeft = b - 1
	cXb = Fn1742(m, g, t<<1)
	a = m.M
	b = m.StepsLeft
	cXc = m.ExcPending
	if cXc != 0 {
		goto a
	}
	fv = cXb
	goto arx
arz:
	cXd = *(*int32)(unsafe.Add(a, uint32(Nf-10)))
	if cXd&33554431 == 0 {
		aNP = G
		goto m7
	}
	cXe = int32(*(*uint16)(unsafe.Add(a, uint32(Nf-2))))
	if uint32(cXe) < 128 {
		aNP = G
		goto m7
	}
	b5G = 1
	cXf = int32(*(*uint16)(unsafe.Add(a, uint32(Nf))))
	cXg = cXf & 1023
	*(*uint16)(unsafe.Add(a, uint32(fv+G<<(uint(b5G)%32)))) = uint16(cXg)
	aNP = G + b5G
m7:
	Nf = Nf + 16
	aNO = aNO - 1
	G = aNP
	goto ary
d0:
	m.StepsLeft = b - 1
	Fn1743(m, g, fv)
	a = m.M
	b = m.StepsLeft
	cZk = m.ExcPending
	if cZk != 0 {
		goto a
	}
	aOX = *(*int32)(unsafe.Add(a, uint32(p)))
	cZl = *(*int32)(unsafe.Add(a, uint32(cU)+24))
	if cZl != 0 {
		goto aut
	}
	if aOX == 0 {
		goto auu
	}
	m.StepsLeft = b - 1
	cZm = Fn1742(m, g, aOX<<2)
	a = m.M
	b = m.StepsLeft
	cZn = m.ExcPending
	if cZn != 0 {
		goto a
	}
	cZo = *(*int32)(unsafe.Add(a, uint32(p)))
	aOY = cZm
	aOZ = cZo
auv:
	aO0 = aOY
	aO1 = aOZ
auw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO1 != 0 {
		goto aux
	}
	ac7 = aOY
	ax = aOZ << 6
auy:
	if ax != 0 {
		goto auz
	}
	j1 = 0
auA:
	aO2 = ax
	ac8 = j1
auB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO2 != 0 {
		goto auC
	}
	b7U = *(*int32)(unsafe.Add(a, uint32(z)))
	b7V = b7U << 2
	if b7V != 0 {
		goto auD
	}
	j2 = 0
auE:
	aO3 = b7V
	ac9 = j2
auF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO3 != 0 {
		goto auG
	}
	aO4 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+100)) = aO4
	if aO4 == 0 {
		goto auH
	}
	m.StepsLeft = b - 1
	cZt = Fn1742(m, g, aO4*2832)
	a = m.M
	b = m.StepsLeft
	cZu = m.ExcPending
	if cZu != 0 {
		goto a
	}
	cZv = *(*int32)(unsafe.Add(a, uint32(p)+100))
	aO5 = cZt
	b7X = cZv
auI:
	*(*int32)(unsafe.Add(a, uint32(p)+96)) = aO5
	aO6 = b7X
	ada = aO5
auJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO6 != 0 {
		goto auK
	}
	cZw = *(*int32)(unsafe.Add(a, uint32(p)+96))
	b7Y = 0
	cZx = m.G0
	ac = cZx - 48
	m.G0 = ac
	*(*int64)(unsafe.Add(a, uint32(ac)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = p
	b7Z = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if b7Z != 0 {
		goto auL
	}
	b70 = b7Y
auM:
	*(*int64)(unsafe.Add(a, uint32(ac)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = b70
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = A
	b71 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if b71 != 0 {
		goto auN
	}
	b72 = b7Y
auO:
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = b72
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	b73 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if b73 != 0 {
		goto auP
	}
	b74 = 0
auQ:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b74
	b75 = aJi
	b76 = aJh
	b77 = ay
	adb = 0
auR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if adb != t {
		goto auS
	}
	m.G0 = ac + 48
	m.StepsLeft = b - 1
	Fn1743(m, g, ac7)
	a = m.M
	b = m.StepsLeft
	cZ6 = m.ExcPending
	if cZ6 != 0 {
		goto a
	}
	b8z = *(*int32)(unsafe.Add(a, uint32(p)))
	b8A = b8z << 6
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = b8A
	if b8A == 0 {
		goto auT
	}
	m.StepsLeft = b - 1
	b8B = Fn1742(m, g, b8z<<8)
	a = m.M
	b = m.StepsLeft
	cZ7 = m.ExcPending
	if cZ7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = b8B
	aPo = *(*int32)(unsafe.Add(a, uint32(p)+76))
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = aPo
	b8C = k + 908
	aPp = k + 888
	if aPo != 0 {
		goto auU
	}
	b8D = b8C
	b8E = b8B
	b8F = aPp
auV:
	b8G = b8D
	fy = b8E
	cW = 0
	b8H = b8F
auW:
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = cW
	b8I = 0
	if ax != 0 {
		goto auX
	}
	NH = b8I
	Cm = 0
auY:
	m.StepsLeft = b - 1
	adg = Fn1742(m, g, 49176)
	a = m.M
	b = m.StepsLeft
	c0f = m.ExcPending
	if c0f != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bJ = Fn1742(m, g, 1040)
	a = m.M
	b = m.StepsLeft
	c0g = m.ExcPending
	if c0g != 0 {
		goto a
	}
	aPq = ax
	aPr = NH
auZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPq != 0 {
		goto au0
	}
	b8L = 0
	adh = b8L
	adi = b8L
	aPs = fy
au1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if adh == ax {
		goto au2
	}
	b9d = adi + cW
	b9e = j1 + adi
	b9f = 1040
	base.MemoryCopy(m, b9d, b9e, b9f)
	m.StepsLeft = b - 1
	dcZ = Fn1669(m, b9e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aPs))) = adh
	*(*float64)(unsafe.Add(a, uint32(b9d+1032))) = dcZ
	adh = adh + 1
	adi = adi + b9f
	aPs = aPs + 4
	goto au1
arA:
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	goto d0
arB:
	aNQ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b5H = *(*int32)(unsafe.Add(a, uint32(z)+4))
	acz = b5H + 1
	if uint32(aNQ) < uint32(acz) {
		goto au3
	}
	acA = acz
	b5O = b5H
au4:
	aNR = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(aNR) < uint32(acA) {
		goto au5
	}
	b5T = b5O
au6:
	b5U = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = b5U
	cXr = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cXs = 0
	*(*uint8)(unsafe.Add(a, uint32(cXr+b5T))) = uint8(cXs)
	b5V = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b5V + b5U
	cXt = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(cXt+b5V<<2))) = G
	goto d0
au3:
	if aNQ != 0 {
		goto au7
	}
	b5I = acz
au8:
	Ng = b5I
au9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Ng) < uint32(acz) {
		Ng = Ng << 1
		goto au9
	}
	m.StepsLeft = b - 1
	b5J = Fn1742(m, g, Ng)
	a = m.M
	b = m.StepsLeft
	cXi = m.ExcPending
	if cXi != 0 {
		goto a
	}
	b5K = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b5L = 0
	b5M = base.B2i32(b5K == b5L)
	if b5M|b5M == b5L {
		goto ava
	}
avb:
	cXk = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.StepsLeft = b - 1
	Fn1743(m, g, cXk)
	a = m.M
	b = m.StepsLeft
	cXl = m.ExcPending
	if cXl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = Ng
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b5J
	b5N = *(*int32)(unsafe.Add(a, uint32(z)+4))
	acA = b5N + 1
	b5O = b5N
	goto au4
au7:
	b5I = aNQ
	goto au8
ava:
	cXj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	base.MemoryCopy(m, b5J, cXj, b5K)
	goto avb
au5:
	if aNR != 0 {
		goto avc
	}
	b5P = acA
avd:
	Nh = b5P
ave:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Nh) < uint32(acA) {
		Nh = Nh << 1
		goto ave
	}
	m.StepsLeft = b - 1
	b5Q = Fn1742(m, g, Nh<<2)
	a = m.M
	b = m.StepsLeft
	cXm = m.ExcPending
	if cXm != 0 {
		goto a
	}
	b5R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if b5R == 0 {
		goto m8
	}
	b5S = b5R << 2
	if b5S == 0 {
		goto m8
	}
	cXn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	base.MemoryCopy(m, b5Q, cXn, b5S)
m8:
	cXo = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	Fn1743(m, g, cXo)
	a = m.M
	b = m.StepsLeft
	cXp = m.ExcPending
	if cXp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = Nh
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b5Q
	cXq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b5T = cXq
	goto au6
avc:
	b5P = aNR
	goto avd
arC:
	be = 50
	goto arD
arF:
	cXv = base.I32_div_u_s(G, be)
	aNS = 7
	Cf = 0
avf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Cf != be {
		goto avg
	}
	cXA = base.I32_div_u_s(G<<1, int32(40))
	b55 = cXA + be + 99
	cXB = base.I32_rem_u_s(b55, be)
	Ni = fw + be*2192
	acD = 0
	b56 = 7
avh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if acD != b55-cXB {
		goto avi
	}
	m.StepsLeft = b - 1
	fx = Fn1742(m, g, G)
	a = m.M
	b = m.StepsLeft
	cXJ = m.ExcPending
	if cXJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Nj = Fn1742(m, g, be*4352)
	a = m.M
	b = m.StepsLeft
	cXK = m.ExcPending
	if cXK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	acF = Fn1742(m, g, be<<3)
	a = m.M
	b = m.StepsLeft
	cXL = m.ExcPending
	if cXL != 0 {
		goto a
	}
	b6d = int32(uint32(be+7)>>3) * G
	if b6d != 0 {
		goto avj
	}
	Nk = 0
avk:
	m.StepsLeft = b - 1
	acG = Fn1742(m, g, be<<1)
	a = m.M
	b = m.StepsLeft
	cXO = m.ExcPending
	if cXO != 0 {
		goto a
	}
	b6e = 10
	cXP = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if b6e < cXP {
		goto avl
	}
	b6f = 3
avm:
	b6g = 2
	b6h = fx - b6g
	b6i = 0
	cw = be
	aNZ = b6i
	af = b6i
avn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aNZ != b6f {
		goto avo
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Nj)
	a = m.M
	b = m.StepsLeft
	cXW = m.ExcPending
	if cXW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, acF)
	a = m.M
	b = m.StepsLeft
	cXX = m.ExcPending
	if cXX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Nk)
	a = m.M
	b = m.StepsLeft
	cXY = m.ExcPending
	if cXY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, acG)
	a = m.M
	b = m.StepsLeft
	cXZ = m.ExcPending
	if cXZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, fw)
	a = m.M
	b = m.StepsLeft
	cX0 = m.ExcPending
	if cX0 != 0 {
		goto a
	}
	if af == 0 {
		goto avp
	}
	m.StepsLeft = b - 1
	b6q = Fn1742(m, g, af<<2)
	a = m.M
	b = m.StepsLeft
	cX1 = m.ExcPending
	if cX1 != 0 {
		goto a
	}
	b6r = af + 256
	if b6r != 0 {
		b6t = b6r
		b6u = b6q
		goto m9
	}
	b6s = 0
	aOf = b6s
	ro = b6q
	bH = b6s
avq:
	aOg = 0
	Np = int32(uint32(af<<4+1008) >> 6)
	if Np != 0 {
		goto avr
	}
	b6w = aOg
	b6x = aOg
avs:
	if af != 0 {
		goto avt
	}
	Nq = aOg
avu:
	m.StepsLeft = b - 1
	aOh = Fn1742(m, g, 49176)
	a = m.M
	b = m.StepsLeft
	cYa = m.ExcPending
	if cYa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aJ = Fn1742(m, g, 4384)
	a = m.M
	b = m.StepsLeft
	cYb = m.ExcPending
	if cYb != 0 {
		goto a
	}
	if aOf != 0 {
		goto avv
	}
avw:
	acN = bH + 1024
	if bH != 0 {
		goto avx
	}
	b6A = 0
avy:
	b6B = 0
	b6C = 0
	aOi = b6B
avz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6D = b6A + aOi<<2
	Nr = b6C + 1
avA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6E = b6B - G + Nr
	if b6E == 1 {
		goto avB
	}
	cYc = *(*int32)(unsafe.Add(a, uint32(b6D)))
	*(*int32)(unsafe.Add(a, uint32(b6D))) = cYc + 1
	if b6E != 0 {
		goto avC
	}
avD:
	b6C = Nr
	aOi = aOi + 1
	goto avz
avg:
	b5Y = base.I32_div_u_s(Cf*G, be)
	if Cf != 0 {
		goto avE
	}
	aNT = b5Y
	b50 = aNS
avF:
	aNU = fw + Cf*2192
	cXx = *(*int32)(unsafe.Add(a, uint32(aNU)+2176))
	b51 = 40
	*(*int32)(unsafe.Add(a, uint32(aNU)+2176)) = cXx + b51
	if uint32(aNT+b51) < uint32(G) {
		goto avG
	}
	b52 = G - 41
avH:
	acC = 0
avI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if acC != 80 {
		goto avJ
	}
	aNS = b50
	Cf = Cf + 1
	goto avf
avE:
	b5Z = aNS * 16807
	cXw = base.I32_rem_u_s(b5Z, cXv)
	aNT = cXw + b5Y
	b50 = b5Z
	goto avF
avG:
	b52 = aNT
	goto avH
avJ:
	cXy = int32(*(*uint16)(unsafe.Add(a, uint32(acC+(fv+b52<<1)))))
	b53 = 2
	b54 = aNU + cXy<<(uint(b53)%32)
	cXz = *(*int32)(unsafe.Add(a, uint32(b54)))
	*(*int32)(unsafe.Add(a, uint32(b54))) = cXz + 1
	acC = acC + b53
	goto avI
avi:
	base.MemoryFill(m, Ni, int32(0), int32(2176))
	*(*int32)(unsafe.Add(a, uint32(Ni)+2176)) = 40
	*(*int64)(unsafe.Add(a, uint32(Ni)+2184)) = 9218868437227405312
	b57 = b56 * 16807
	cXC = base.I32_rem_u_s(b57, G-39)
	aNV = -40
	aNW = fv + cXC<<1
avK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aNV != 0 {
		goto avL
	}
	cXF = base.I32_rem_u_s(acD, be)
	aNX = fw + cXF*2192
	cXG = *(*int32)(unsafe.Add(a, uint32(aNX)+2176))
	*(*int32)(unsafe.Add(a, uint32(aNX)+2176)) = cXG + 40
	b6b = 0
	acE = b6b
	aNY = b6b
avM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if acE != 2176 {
		goto avN
	}
	acD = acD + 1
	b56 = b57
	goto avh
avL:
	cXD = int32(*(*uint16)(unsafe.Add(a, uint32(aNW))))
	b58 = 2
	b59 = Ni + cXD<<(uint(b58)%32)
	cXE = *(*int32)(unsafe.Add(a, uint32(b59)))
	b6a = 1
	*(*int32)(unsafe.Add(a, uint32(b59))) = cXE + b6a
	aNV = aNV + b6a
	aNW = aNW + b58
	goto avK
avN:
	b6c = aNX + aNY<<2
	cXH = *(*int32)(unsafe.Add(a, uint32(b6c)))
	cXI = *(*int32)(unsafe.Add(a, uint32(acE+Ni)))
	*(*int32)(unsafe.Add(a, uint32(b6c))) = cXH + cXI
	acE = acE + 4
	aNY = aNY + 1
	goto avM
avj:
	m.StepsLeft = b - 1
	cXM = Fn1742(m, g, b6d)
	a = m.M
	b = m.StepsLeft
	cXN = m.ExcPending
	if cXN != 0 {
		goto a
	}
	Nk = cXM
	goto avk
avl:
	b6f = b6e
	goto avm
na:
	aOQ = acG
	aOR = cw
avO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aOR != 0 {
		goto avP
	}
	b7K = 0
	ac3 = b7K
	NE = b7K
avQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac3 == G {
		goto avR
	}
	cZe = int32(*(*uint8)(unsafe.Add(a, uint32(ac3+fx))))
	b7N = acG + cZe<<1
	cZf = int32(*(*uint16)(unsafe.Add(a, uint32(b7N))))
	if cZf == 256 {
		goto avS
	}
	b7O = NE
avT:
	ac3 = ac3 + 1
	NE = b7O
	goto avQ
avo:
	if uint32(cw) <= 1 {
		goto avU
	}
	b6k = cw * 4352
	if b6k != 0 {
		goto avV
	}
avW:
	acH = int32(uint32(cw+7) >> 3)
	aN2 = cw
	aN3 = Nj
	aN4 = fw + 2176
avX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN2 == 0 {
		goto avY
	}
	aN6 = *(*int32)(unsafe.Add(a, uint32(aN4)))
	if uint32(aN6) <= 255 {
		goto avZ
	}
	m.StepsLeft = b - 1
	dcJ = Fn26200(m, base.F64_convert_i32_u(aN6))
	a = m.M
	b = m.StepsLeft
	cgb = dcJ
av0:
	*(*float64)(unsafe.Add(a, uint32(aN3))) = cgb
	aN2 = aN2 - 1
	aN3 = aN3 + 8
	aN4 = aN4 + 2192
	goto avX
avU:
	aN0 = G
	aN1 = fx
av1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN0 == 0 {
		b7J = 1
		goto na
	}
	cXQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aN1))) = uint8(cXQ)
	b6j = 1
	aN0 = aN0 - b6j
	aN1 = aN1 + b6j
	goto av1
avV:
	base.MemoryFill(m, Nj, int32(0), b6k)
	goto avW
av2:
	aN7 = 544
	aN8 = cw * 4344
	aN9 = fw + 2172
av3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN7 != 0 {
		goto av4
	}
	if aN5 != 0 {
		goto av5
	}
av6:
	b6l = G * acH
	if b6l != 0 {
		goto av7
	}
av8:
	rn = 0
	aTB = float64(0)
av9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rn != G {
		goto awa
	}
	cXU = int32(*(*uint8)(unsafe.Add(a, uint32(G+fx-1))))
	Nn = G
	No = cXU
	aOd = Nk + acH*(G-b6g)
	acM = 1
awb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Nn == 1 {
		b7J = acM
		goto na
	}
	cXV = int32(*(*uint8)(unsafe.Add(a, uint32(aOd+int32(uint32(No&248)>>3)))))
	if int32(uint32(cXV)>>(uint(No&7)%32))&1 != 0 {
		goto awc
	}
	aOe = No
	b6p = acM
awd:
	*(*uint8)(unsafe.Add(a, uint32(Nn+b6h))) = uint8(aOe)
	Nn = Nn - 1
	No = aOe
	aOd = aOd + (0 - acH)
	acM = b6p
	goto awb
avY:
	aN5 = cw << 3
	goto av2
avZ:
	dcI = *(*float64)(unsafe.Add(a, uint32(aN6<<3)+uint32(_consts[9])))
	cgb = dcI
	goto av0
awe:
	aN7 = aN7 - 1
	aN8 = aN8 - aN5
	aN9 = aN9 - 4
	goto av3
av4:
	acI = Nj
	aOa = cw
	aOb = aN9
awf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aOa == 0 {
		goto awe
	}
	dcK = *(*float64)(unsafe.Add(a, uint32(acI)))
	acJ = *(*int32)(unsafe.Add(a, uint32(aOb)))
	if acJ == 0 {
		aTA = float64(-2)
		goto nb
	}
	if uint32(acJ) <= 255 {
		goto awg
	}
	m.StepsLeft = b - 1
	dcM = Fn26200(m, base.F64_convert_i32_u(acJ))
	a = m.M
	b = m.StepsLeft
	aTA = dcM
nb:
	*(*float64)(unsafe.Add(a, uint32(acI+aN8))) = base.F64_sub(dcK, aTA)
	acI = acI + 8
	aOa = aOa - 1
	aOb = aOb + 2192
	goto awf
awg:
	dcL = *(*float64)(unsafe.Add(a, uint32(acJ<<3)+uint32(_consts[9])))
	aTA = dcL
	goto nb
av5:
	base.MemoryFill(m, acF, int32(0), aN5)
	goto av6
av7:
	base.MemoryFill(m, Nk, int32(0), b6l)
	goto av8
awa:
	cXR = int32(*(*uint16)(unsafe.Add(a, uint32(fv+rn<<1))))
	acK = acF
	acL = 0
	aOc = Nj + cw*cXR<<3
	aeU = float64(1e+99)
awh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if acL != cw {
		goto awi
	}
	cgd = float64(14.6)
	if uint32(rn) < 2000 {
		goto awj
	}
	aTD = cgd
awk:
	Nl = acF
	Nm = 0
awl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Nm != cw {
		goto awm
	}
	rn = rn + 1
	aTB = base.F64_add(aTB, float64(1))
	goto av9
awi:
	dcN = *(*float64)(unsafe.Add(a, uint32(aOc)))
	dcO = *(*float64)(unsafe.Add(a, uint32(acK)))
	aTC = base.F64_add(dcN, dcO)
	*(*float64)(unsafe.Add(a, uint32(acK))) = aTC
	if base.F64_gt(aeU, aTC) != 0 {
		goto awn
	}
	cgc = aeU
awo:
	b6m = 8
	acK = acK + b6m
	acL = acL + 1
	aOc = aOc + b6m
	aeU = cgc
	goto awh
awn:
	*(*uint8)(unsafe.Add(a, uint32(rn+fx))) = uint8(acL)
	cgc = aTC
	goto awo
awj:
	aTD = base.F64_mul(base.F64_add(base.F64_mul(aTB, float64(3.5000000000000004e-05)), float64(0.77)), cgd)
	goto awk
awm:
	dcP = *(*float64)(unsafe.Add(a, uint32(Nl)))
	cge = base.F64_sub(dcP, aeU)
	*(*float64)(unsafe.Add(a, uint32(Nl))) = cge
	if base.F64_le(aTD, cge) != 0 {
		goto awp
	}
awq:
	Nl = Nl + 8
	Nm = Nm + 1
	goto awl
awp:
	*(*float64)(unsafe.Add(a, uint32(Nl))) = aTD
	b6n = Nk + rn*acH + int32(uint32(Nm)>>3)
	cXS = int32(*(*uint8)(unsafe.Add(a, uint32(b6n))))
	cXT = int32(int64(cXS) | int64(int32(1)<<(uint(Nm&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b6n))) = uint8(cXT)
	goto awq
awc:
	b6o = int32(*(*uint8)(unsafe.Add(a, uint32(Nn+b6h))))
	aOe = b6o
	b6p = acM + base.B2i32(No&255 != b6o)
	goto awd
m9:
	b6v = b6t << 2
	m.StepsLeft = b - 1
	cX2 = Fn1742(m, g, b6v)
	a = m.M
	b = m.StepsLeft
	cX3 = m.ExcPending
	if cX3 != 0 {
		goto a
	}
	aOf = b6v
	ro = b6u
	bH = cX2
	goto avq
avp:
	b6t = 256
	b6u = 0
	goto m9
avr:
	m.StepsLeft = b - 1
	cX4 = Fn1742(m, g, Np*2192)
	a = m.M
	b = m.StepsLeft
	cX5 = m.ExcPending
	if cX5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cX6 = Fn1742(m, g, Np<<2)
	a = m.M
	b = m.StepsLeft
	cX7 = m.ExcPending
	if cX7 != 0 {
		goto a
	}
	b6w = cX6
	b6x = cX4
	goto avs
avt:
	b6y = 64
	if uint32(b6y) <= uint32(af) {
		goto awr
	}
	b6z = af
aws:
	m.StepsLeft = b - 1
	cX8 = Fn1742(m, g, b6z*2192)
	a = m.M
	b = m.StepsLeft
	cX9 = m.ExcPending
	if cX9 != 0 {
		goto a
	}
	Nq = cX8
	goto avu
awr:
	b6z = b6y
	goto aws
avv:
	base.MemoryFill(m, bH, int32(0), aOf)
	goto avw
avx:
	b6A = acN
	goto avy
awt:
	rp = Np
	acP = af
	b6L = acO
	Cg = b6w
	aOl = ro
	bI = acO
	Ns = b6F
	j0 = b6x
	acQ = acO
	rq = Np
	acR = acO
awu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Ns) < uint32(af) {
		goto awv
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Nq)
	a = m.M
	b = m.StepsLeft
	cYr = m.ExcPending
	if cYr != 0 {
		goto a
	}
	b67 = bI << 6
	b68 = int32(uint32(bI)>>1) * bI
	if uint32(b67) < uint32(b68) {
		goto aww
	}
	acV = b68
awx:
	if 2049 <= uint32(acV) {
		goto awy
	}
	aOA = aOh
awz:
	b7a = 0
	if bI != 0 {
		goto awA
	}
	Nw = b7a
awB:
	acW = b7a
	aOB = Nw
awC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if acW != bI {
		goto awD
	}
	m.StepsLeft = b - 1
	cYx = Fn1697(m, j0, aJ, Cg, ro, Nw, aOA, bI, af, 256, acV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1743(m, g, aOA)
	a = m.M
	b = m.StepsLeft
	cYy = m.ExcPending
	if cYy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Cg)
	a = m.M
	b = m.StepsLeft
	cYz = m.ExcPending
	if cYz != 0 {
		goto a
	}
	if bI != 0 {
		goto awE
	}
	Nx = 0
awF:
	aOC = Nx
	aOD = bI
awG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aOD != 0 {
		goto awH
	}
	Cj = aJ + 2192
	aOE = 0
	Ny = aOE
	aOF = aOE
	acX = aOE
awI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Ny != af {
		goto awJ
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, aJ)
	a = m.M
	b = m.StepsLeft
	cYS = m.ExcPending
	if cYS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Nw)
	a = m.M
	b = m.StepsLeft
	cYT = m.ExcPending
	if cYT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, j0)
	a = m.M
	b = m.StepsLeft
	cYU = m.ExcPending
	if cYU != 0 {
		goto a
	}
	aOK = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if uint32(aOK) < uint32(af) {
		goto awK
	}
awL:
	aOL = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(aOL) < uint32(af) {
		goto awM
	}
awN:
	aOM = 0
	aON = aOM
	aOO = aOM
	ND = aOM
awO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac1 = aON << 2
	ac2 = aON
	b7y = 0
awP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == ac2 {
		goto awQ
	}
	cY3 = *(*int32)(unsafe.Add(a, uint32(ac1+acN)))
	b7z = cY3 + b7y
	b7A = ac1 + ro
	b7B = *(*int32)(unsafe.Add(a, uint32(b7A)))
	b7C = ac2 + 1
	if b7C != af {
		goto awR
	}
awS:
	cY5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b7E = 2
	aOP = int32(*(*uint8)(unsafe.Add(a, uint32(Nx+b7B<<(uint(b7E)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(cY5+ND))) = uint8(aOP)
	cY6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(cY6+ND<<(uint(b7E)%32)))) = b7z
	b7F = aOO & 255
	if uint32(aOP) < uint32(b7F) {
		goto awT
	}
	b7G = aOP
awU:
	b7H = 1
	aON = ac2 + b7H
	aOO = b7G
	ND = ND + b7H
	goto awO
avB:
	b6F = 0
	aOj = bH + 512
	if bH != 0 {
		goto awV
	}
	b6G = b6F
awW:
	b6H = bH + 256
	if bH != 0 {
		goto awX
	}
	aOk = 0
awY:
	b6I = bH + 768
	acO = 0
	goto awt
awV:
	b6G = aOj
	goto awW
awX:
	aOk = b6H
	goto awY
avC:
	b6J = 1
	b6K = Nr + fx
	cYd = int32(*(*uint8)(unsafe.Add(a, uint32(b6K-b6J))))
	cYe = int32(*(*uint8)(unsafe.Add(a, uint32(b6K))))
	if cYd == cYe {
		Nr = Nr + b6J
		goto avA
	}
	goto avD
awZ:
	b7I = -64
	rp = b6Z
	acP = acP + b7I
	b6L = acS
	Cg = aOt
	aOl = aOl + 256
	bI = bI + acU
	Ns = Ns - b7I
	j0 = aOr
	acQ = Ci + acQ
	rq = b63
	acR = Ci + acR
	goto awu
awv:
	b6M = 64
	if uint32(b6M) <= uint32(acP) {
		goto aw0
	}
	aOm = acP
aw1:
	rr = 0
	acS = b6L
aw2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rr != aOm {
		goto aw3
	}
	b6U = 64
	b6V = af - Ns
	if uint32(b6U) <= uint32(b6V) {
		goto aw4
	}
	aOp = b6V
aw5:
	m.StepsLeft = b - 1
	acU = Fn1697(m, Nq, aJ, bH, b6G, aOk, aOh, aOp, aOp, 64, 2048)
	a = m.M
	b = m.StepsLeft
	aOq = acU + acR
	if uint32(aOq) <= uint32(rp) {
		goto aw6
	}
	if rp != 0 {
		goto aw7
	}
	b6W = aOq
aw8:
	Nt = b6W
aw9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Nt) < uint32(aOq) {
		Nt = Nt << 1
		goto aw9
	}
	m.StepsLeft = b - 1
	b6X = Fn1742(m, g, Nt*2192)
	a = m.M
	b = m.StepsLeft
	cYh = m.ExcPending
	if cYh != 0 {
		goto a
	}
	if rp == 0 {
		goto nc
	}
	b6Y = rp * 2192
	if b6Y == 0 {
		goto nc
	}
	base.MemoryCopy(m, b6X, j0, b6Y)
nc:
	m.StepsLeft = b - 1
	Fn1743(m, g, j0)
	a = m.M
	b = m.StepsLeft
	cYi = m.ExcPending
	if cYi != 0 {
		goto a
	}
	b6Z = Nt
	aOr = b6X
axa:
	aOs = acQ + acU
	if uint32(aOs) <= uint32(rq) {
		goto axb
	}
	if rq != 0 {
		goto axc
	}
	b60 = aOs
axd:
	Nu = b60
axe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Nu) < uint32(aOs) {
		Nu = Nu << 1
		goto axe
	}
	m.StepsLeft = b - 1
	b61 = Fn1742(m, g, Nu<<2)
	a = m.M
	b = m.StepsLeft
	cYj = m.ExcPending
	if cYj != 0 {
		goto a
	}
	if rq == 0 {
		goto nd
	}
	b62 = rq << 2
	if b62 == 0 {
		goto nd
	}
	base.MemoryCopy(m, b61, Cg, b62)
nd:
	m.StepsLeft = b - 1
	Fn1743(m, g, Cg)
	a = m.M
	b = m.StepsLeft
	cYk = m.ExcPending
	if cYk != 0 {
		goto a
	}
	b63 = Nu
	aOt = b61
axf:
	Nv = aOk
	Ci = 0
	aOu = aOr + acR*2192
	aOv = aOt + acQ<<2
axg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Ci == acU {
		goto axh
	}
	cYn = *(*int32)(unsafe.Add(a, uint32(Nv)))
	aOz = 2192
	base.MemoryCopy(m, aOu, Nq+cYn*aOz, aOz)
	cYo = *(*int32)(unsafe.Add(a, uint32(Nv)))
	b65 = 2
	cYp = *(*int32)(unsafe.Add(a, uint32(bH+cYo<<(uint(b65)%32))))
	*(*int32)(unsafe.Add(a, uint32(aOv))) = cYp
	cYq = *(*int32)(unsafe.Add(a, uint32(Nv)))
	*(*int32)(unsafe.Add(a, uint32(b6I+cYq<<(uint(b65)%32)))) = Ci
	b66 = 4
	Nv = Nv + b66
	Ci = Ci + 1
	aOu = aOu + aOz
	aOv = aOv + b66
	goto axg
aw0:
	aOm = b6M
	goto aw1
aw3:
	acT = rr << 2
	b6N = *(*int32)(unsafe.Add(a, uint32(acN+Ns<<2+acT)))
	b6O = 0
	Ch = Nq + rr*2192
	base.MemoryFill(m, Ch, b6O, int32(2180))
	*(*int64)(unsafe.Add(a, uint32(Ch)+2184)) = 9218868437227405312
	aOn = b6O
	aOo = fv + acS<<1
axi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aOn == b6N {
		m.StepsLeft = b - 1
		dcQ = Fn1671(m, Ch)
		a = m.M
		b = m.StepsLeft
		*(*float64)(unsafe.Add(a, uint32(Ch)+2184)) = dcQ
		*(*int32)(unsafe.Add(a, uint32(acT+b6H))) = rr
		*(*int32)(unsafe.Add(a, uint32(acT+aOj))) = rr
		b6T = 1
		*(*int32)(unsafe.Add(a, uint32(acT+bH))) = b6T
		rr = rr + b6T
		acS = b6N + acS
		goto aw2
	}
	b6P = 1
	b6Q = aOn + b6P
	*(*int32)(unsafe.Add(a, uint32(Ch)+2176)) = b6Q
	cYf = int32(*(*uint16)(unsafe.Add(a, uint32(aOo))))
	b6R = 2
	b6S = Ch + cYf<<(uint(b6R)%32)
	cYg = *(*int32)(unsafe.Add(a, uint32(b6S)))
	*(*int32)(unsafe.Add(a, uint32(b6S))) = cYg + b6P
	aOn = b6Q
	aOo = aOo + b6R
	goto axi
aw4:
	aOp = b6U
	goto aw5
aw6:
	b6Z = rp
	aOr = j0
	goto axa
aw7:
	b6W = rp
	goto aw8
axb:
	b63 = rq
	aOt = Cg
	goto axf
axc:
	b60 = rq
	goto axd
axh:
	aOw = aOl
	aOx = aOj
	aOy = aOm
axj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aOy == 0 {
		goto awZ
	}
	cYl = *(*int32)(unsafe.Add(a, uint32(aOx)))
	cYm = *(*int32)(unsafe.Add(a, uint32(b6I+cYl<<2)))
	*(*int32)(unsafe.Add(a, uint32(aOw))) = cYm + bI
	b64 = 4
	aOw = aOw + b64
	aOx = aOx + b64
	aOy = aOy - 1
	goto axj
aww:
	acV = b67
	goto awx
awy:
	m.StepsLeft = b - 1
	Fn1743(m, g, aOh)
	a = m.M
	b = m.StepsLeft
	cYs = m.ExcPending
	if cYs != 0 {
		goto a
	}
	b69 = 24
	m.StepsLeft = b - 1
	cYt = Fn1742(m, g, acV*b69+b69)
	a = m.M
	b = m.StepsLeft
	cYu = m.ExcPending
	if cYu != 0 {
		goto a
	}
	aOA = cYt
	goto awz
awA:
	m.StepsLeft = b - 1
	cYv = Fn1742(m, g, bI<<2)
	a = m.M
	b = m.StepsLeft
	cYw = m.ExcPending
	if cYw != 0 {
		goto a
	}
	Nw = cYv
	goto awB
awD:
	*(*int32)(unsafe.Add(a, uint32(aOB))) = acW
	acW = acW + 1
	aOB = aOB + 4
	goto awC
awE:
	m.StepsLeft = b - 1
	cYA = Fn1742(m, g, bI<<2)
	a = m.M
	b = m.StepsLeft
	cYB = m.ExcPending
	if cYB != 0 {
		goto a
	}
	Nx = cYA
	goto awF
awH:
	*(*int32)(unsafe.Add(a, uint32(aOC))) = -1
	aOC = aOC + 4
	aOD = aOD - 1
	goto awG
awJ:
	b7b = 0
	base.MemoryFill(m, aJ, b7b, int32(2180))
	*(*int64)(unsafe.Add(a, uint32(aJ)+2184)) = 9218868437227405312
	b7c = Ny << 2
	acY = b7b
	aOG = fv + aOF<<1
axk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cYC = *(*int32)(unsafe.Add(a, uint32(acN+b7c)))
	if uint32(acY) < uint32(cYC) {
		goto axl
	}
	b7h = b7c + ro
	if Ny != 0 {
		goto axm
	}
	b7i = ro
axn:
	b7j = *(*int32)(unsafe.Add(a, uint32(b7i)))
	aOH = j0 + b7j*2192
	cYF = *(*int32)(unsafe.Add(a, uint32(aJ)+2176))
	if cYF == 0 {
		goto axo
	}
	base.MemoryCopy(m, Cj, aJ, int32(2192))
	cYG = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32])))
	cYH = *(*int32)(unsafe.Add(a, uint32(aOH)+2176))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32]))) = cYG + cYH
	Nz = 0
axp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Nz != 2176 {
		goto axq
	}
	m.StepsLeft = b - 1
	dcR = Fn1671(m, Cj)
	a = m.M
	b = m.StepsLeft
	dcS = *(*float64)(unsafe.Add(a, uint32(aOH)+2184))
	cgf = base.F64_sub(dcR, dcS)
axr:
	acZ = Nw
	aOI = cYx
	ac0 = b7j
	aTE = cgf
axs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aOI != 0 {
		goto axt
	}
	*(*int32)(unsafe.Add(a, uint32(b7h))) = ac0
	b7n = Nx + ac0<<2
	cYR = *(*int32)(unsafe.Add(a, uint32(b7n)))
	if cYR == -1 {
		goto axu
	}
	b7o = acX
axv:
	Ny = Ny + 1
	aOF = acY + aOF
	acX = b7o
	goto awI
axl:
	b7d = 1
	b7e = acY + b7d
	*(*int32)(unsafe.Add(a, uint32(aJ)+2176)) = b7e
	cYD = int32(*(*uint16)(unsafe.Add(a, uint32(aOG))))
	b7f = 2
	b7g = aJ + cYD<<(uint(b7f)%32)
	cYE = *(*int32)(unsafe.Add(a, uint32(b7g)))
	*(*int32)(unsafe.Add(a, uint32(b7g))) = cYE + b7d
	acY = b7e
	aOG = aOG + b7f
	goto axk
axm:
	b7i = b7h - 4
	goto axn
axo:
	cgf = float64(0)
	goto axr
axq:
	b7k = Nz + Cj
	cYI = *(*int32)(unsafe.Add(a, uint32(b7k)))
	cYJ = *(*int32)(unsafe.Add(a, uint32(Nz+aOH)))
	*(*int32)(unsafe.Add(a, uint32(b7k))) = cYI + cYJ
	Nz = Nz + 4
	goto axp
axt:
	cYK = *(*int32)(unsafe.Add(a, uint32(acZ)))
	aOJ = j0 + cYK*2192
	cYL = *(*int32)(unsafe.Add(a, uint32(aJ)+2176))
	if cYL == 0 {
		goto axw
	}
	base.MemoryCopy(m, Cj, aJ, int32(2192))
	cYM = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32])))
	cYN = *(*int32)(unsafe.Add(a, uint32(aOJ)+2176))
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[32]))) = cYM + cYN
	NA = 0
axx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if NA != 2176 {
		goto axy
	}
	m.StepsLeft = b - 1
	dcT = Fn1671(m, Cj)
	a = m.M
	b = m.StepsLeft
	dcU = *(*float64)(unsafe.Add(a, uint32(aOJ)+2184))
	aTF = base.F64_sub(dcT, dcU)
axz:
	if base.F64_gt(aTE, aTF) != 0 {
		goto axA
	}
	b7m = ac0
	cgg = aTE
axB:
	acZ = acZ + 4
	aOI = aOI - 1
	ac0 = b7m
	aTE = cgg
	goto axs
axw:
	aTF = float64(0)
	goto axz
axy:
	b7l = NA + Cj
	cYO = *(*int32)(unsafe.Add(a, uint32(b7l)))
	cYP = *(*int32)(unsafe.Add(a, uint32(NA+aOJ)))
	*(*int32)(unsafe.Add(a, uint32(b7l))) = cYO + cYP
	NA = NA + 4
	goto axx
axA:
	cYQ = *(*int32)(unsafe.Add(a, uint32(acZ)))
	b7m = cYQ
	cgg = aTF
	goto axB
axu:
	*(*int32)(unsafe.Add(a, uint32(b7n))) = acX
	b7o = acX + 1
	goto axv
awK:
	if aOK != 0 {
		goto axC
	}
	b7p = af
axD:
	NB = b7p
axE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(NB) < uint32(af) {
		NB = NB << 1
		goto axE
	}
	m.StepsLeft = b - 1
	b7q = Fn1742(m, g, NB)
	a = m.M
	b = m.StepsLeft
	cYV = m.ExcPending
	if cYV != 0 {
		goto a
	}
	b7r = *(*int32)(unsafe.Add(a, uint32(z)+16))
	b7s = 0
	b7t = base.B2i32(b7r == b7s)
	if b7t|b7t == b7s {
		goto axF
	}
axG:
	cYX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.StepsLeft = b - 1
	Fn1743(m, g, cYX)
	a = m.M
	b = m.StepsLeft
	cYY = m.ExcPending
	if cYY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = NB
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b7q
	goto awL
axC:
	b7p = aOK
	goto axD
axF:
	cYW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	base.MemoryCopy(m, b7q, cYW, b7r)
	goto axG
awM:
	if aOL != 0 {
		goto axH
	}
	b7u = af
axI:
	NC = b7u
axJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(NC) < uint32(af) {
		NC = NC << 1
		goto axJ
	}
	m.StepsLeft = b - 1
	b7v = Fn1742(m, g, NC<<2)
	a = m.M
	b = m.StepsLeft
	cYZ = m.ExcPending
	if cYZ != 0 {
		goto a
	}
	b7w = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if b7w == 0 {
		goto ne
	}
	b7x = b7w << 2
	if b7x == 0 {
		goto ne
	}
	cY0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	base.MemoryCopy(m, b7v, cY0, b7x)
ne:
	cY1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	m.StepsLeft = b - 1
	Fn1743(m, g, cY1)
	a = m.M
	b = m.StepsLeft
	cY2 = m.ExcPending
	if cY2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = NC
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b7v
	goto awN
axH:
	b7u = aOL
	goto axI
awQ:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ND
	*(*int32)(unsafe.Add(a, uint32(z))) = aOO&255 + 1
	m.StepsLeft = b - 1
	Fn1743(m, g, Nx)
	a = m.M
	b = m.StepsLeft
	cY7 = m.ExcPending
	if cY7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, bH)
	a = m.M
	b = m.StepsLeft
	cY8 = m.ExcPending
	if cY8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, ro)
	a = m.M
	b = m.StepsLeft
	cY9 = m.ExcPending
	if cY9 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, fx)
	a = m.M
	b = m.StepsLeft
	cZa = m.ExcPending
	if cZa != 0 {
		goto a
	}
	goto d0
awR:
	b7D = 4
	cY4 = *(*int32)(unsafe.Add(a, uint32(b7A+b7D)))
	if b7B == cY4 {
		ac1 = ac1 + b7D
		ac2 = b7C
		b7y = b7z
		goto awP
	}
	goto awS
awT:
	b7G = b7F
	goto awU
avP:
	cZb = 256
	*(*uint16)(unsafe.Add(a, uint32(aOQ))) = uint16(cZb)
	aOQ = aOQ + 2
	aOR = aOR - 1
	goto avO
axK:
	b7P = NE & 65535
	ac5 = fw
	aOS = b7P
axL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aOS != 0 {
		goto axM
	}
	aOT = G
	aOU = fv
	aOV = fx
axN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aOT != 0 {
		goto axO
	}
	cw = b7P
	aNZ = aNZ + 1
	af = b7J
	goto avn
avR:
	ac4 = 0
axP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac4 == G {
		goto axK
	}
	b7L = ac4 + fx
	cZc = int32(*(*uint8)(unsafe.Add(a, uint32(b7L))))
	b7M = 1
	cZd = int32(*(*uint8)(unsafe.Add(a, uint32(acG+cZc<<(uint(b7M)%32)))))
	*(*uint8)(unsafe.Add(a, uint32(b7L))) = uint8(cZd)
	ac4 = ac4 + b7M
	goto axP
avS:
	*(*uint16)(unsafe.Add(a, uint32(b7N))) = uint16(NE)
	b7O = NE + 1
	goto avT
axM:
	base.MemoryFill(m, ac5, int32(0), int32(2180))
	*(*int64)(unsafe.Add(a, uint32(ac5+2184))) = 9218868437227405312
	ac5 = ac5 + 2192
	aOS = aOS - 1
	goto axL
axO:
	cZg = int32(*(*uint8)(unsafe.Add(a, uint32(aOV))))
	aOW = fw + cZg*2192
	cZh = *(*int32)(unsafe.Add(a, uint32(aOW)+2176))
	ac6 = 1
	*(*int32)(unsafe.Add(a, uint32(aOW)+2176)) = cZh + ac6
	cZi = int32(*(*uint16)(unsafe.Add(a, uint32(aOU))))
	b7Q = 2
	b7R = aOW + cZi<<(uint(b7Q)%32)
	cZj = *(*int32)(unsafe.Add(a, uint32(b7R)))
	*(*int32)(unsafe.Add(a, uint32(b7R))) = cZj + ac6
	aOT = aOT - ac6
	aOU = aOU + b7Q
	aOV = aOV + ac6
	goto axN
aut:
	ac7 = 0
	ax = aOX
	goto auy
auu:
	b7T = 0
	aOY = b7T
	aOZ = b7T
	goto auv
aux:
	*(*int32)(unsafe.Add(a, uint32(aO0))) = CP
	aO0 = aO0 + 4
	aO1 = aO1 - 1
	goto auw
auz:
	m.StepsLeft = b - 1
	cZp = Fn1742(m, g, ax*1040)
	a = m.M
	b = m.StepsLeft
	cZq = m.ExcPending
	if cZq != 0 {
		goto a
	}
	j1 = cZp
	goto auA
auC:
	base.MemoryFill(m, ac8, int32(0), int32(1028))
	*(*int64)(unsafe.Add(a, uint32(ac8+1032))) = 9218868437227405312
	aO2 = aO2 - 1
	ac8 = ac8 + 1040
	goto auB
auD:
	m.StepsLeft = b - 1
	cZr = Fn1742(m, g, b7U*8768)
	a = m.M
	b = m.StepsLeft
	cZs = m.ExcPending
	if cZs != 0 {
		goto a
	}
	j2 = cZr
	goto auE
auG:
	base.MemoryFill(m, ac9, int32(0), int32(2180))
	*(*int64)(unsafe.Add(a, uint32(ac9+2184))) = 9218868437227405312
	aO3 = aO3 - 1
	ac9 = ac9 + 2192
	goto auF
auH:
	b7W = 0
	aO5 = b7W
	b7X = b7W
	goto auI
auK:
	base.MemoryFill(m, ada, int32(0), int32(2820))
	*(*int64)(unsafe.Add(a, uint32(ada+2824))) = 9218868437227405312
	aO6 = aO6 - 1
	ada = ada + 2832
	goto auJ
auL:
	cZy = *(*int32)(unsafe.Add(a, uint32(b7Z)))
	b70 = cZy
	goto auM
auN:
	cZz = *(*int32)(unsafe.Add(a, uint32(b71)))
	b72 = cZz
	goto auO
auP:
	cZA = *(*int32)(unsafe.Add(a, uint32(b73)))
	b74 = cZA
	goto auQ
auS:
	Ck = ac + 16
	b78 = *(*int32)(unsafe.Add(a, uint32(Ck)+12))
	if b78 != 0 {
		goto axQ
	}
	cZB = *(*int32)(unsafe.Add(a, uint32(Ck)+4))
	aO7 = cZB + 1
	*(*int32)(unsafe.Add(a, uint32(Ck)+4)) = aO7
	b79 = *(*int32)(unsafe.Add(a, uint32(Ck)))
	cZC = *(*int32)(unsafe.Add(a, uint32(b79)+8))
	cZD = int32(*(*uint8)(unsafe.Add(a, uint32(cZC+aO7))))
	*(*int32)(unsafe.Add(a, uint32(Ck)+8)) = cZD
	cZE = *(*int32)(unsafe.Add(a, uint32(b79)+12))
	cZF = *(*int32)(unsafe.Add(a, uint32(cZE+aO7<<2)))
	b8a = cZF
axR:
	*(*int32)(unsafe.Add(a, uint32(Ck)+12)) = b8a - 1
	cZG = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	aO8 = cZw + cZG*2832
	adc = aw + adb<<4
	NF = int32(*(*uint16)(unsafe.Add(a, uint32(adc)+12)))
	b8b = aO8 + NF<<2
	cZH = *(*int32)(unsafe.Add(a, uint32(b8b)))
	b8c = 1
	*(*int32)(unsafe.Add(a, uint32(b8b))) = cZH + b8c
	cZI = *(*int32)(unsafe.Add(a, uint32(aO8)+2816))
	*(*int32)(unsafe.Add(a, uint32(aO8)+2816)) = cZI + b8c
	cZJ = *(*int32)(unsafe.Add(a, uint32(adc)))
	aO9 = b75
	aPb = b76
	aPc = b77
	aPe = cZJ
	add = aO9
	aPa = aPb
	NG = aPc
	aPd = aPe
axS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPd != 0 {
		goto axT
	}
	cZW = *(*int32)(unsafe.Add(a, uint32(adc)+4))
	aPi = cZW & 33554431
	if aPi == 0 {
		aPl = add
		aPm = aPa
		goto nf
	}
	b8l = NG + aPi
	b8m = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b8l-1)&e))))
	b8n = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b8l-2)&e))))
	if uint32(NF) < 128 {
		aPl = b8m
		aPm = b8n
		goto nf
	}
	b8o = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if b8o != 0 {
		goto axU
	}
	cZX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aPj = cZX + 1
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aPj
	b8p = *(*int32)(unsafe.Add(a, uint32(ac)))
	cZY = *(*int32)(unsafe.Add(a, uint32(b8p)+8))
	cZZ = int32(*(*uint8)(unsafe.Add(a, uint32(cZY+aPj))))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = cZZ
	cZ0 = *(*int32)(unsafe.Add(a, uint32(b8p)+12))
	cZ1 = *(*int32)(unsafe.Add(a, uint32(cZ0+aPj<<2)))
	b8q = cZ1
axV:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = b8q - 1
	cZ2 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	b8r = 3
	b8s = NF & 7
	if uint32(b8r) <= uint32(b8s) {
		goto axW
	}
	adf = b8s
axX:
	b8t = int32(uint32(NF) >> 6)
	if b8t != 4 {
		goto axY
	}
	b8u = adf
axZ:
	if NF&65344 != 0 {
		goto ax0
	}
	b8v = adf
ax1:
	if b8t == 7 {
		goto ax2
	}
	b8w = b8v
ax3:
	aPk = j2 + cZ2*8768 + b8w*2192
	cZ3 = *(*int32)(unsafe.Add(a, uint32(aPk)+2176))
	b8x = 1
	*(*int32)(unsafe.Add(a, uint32(aPk)+2176)) = cZ3 + b8x
	cZ4 = int32(*(*uint16)(unsafe.Add(a, uint32(adc)+14)))
	b8y = aPk + cZ4&1023<<2
	cZ5 = *(*int32)(unsafe.Add(a, uint32(b8y)))
	*(*int32)(unsafe.Add(a, uint32(b8y))) = cZ5 + b8x
	aPl = b8m
	aPm = b8n
nf:
	b75 = aPl
	b76 = aPm
	b77 = NG + aPi
	adb = adb + 1
	goto auR
axQ:
	b8a = b78
	goto axR
axT:
	Cl = ac + 32
	b8d = *(*int32)(unsafe.Add(a, uint32(Cl)+12))
	if b8d != 0 {
		goto ax4
	}
	cZK = *(*int32)(unsafe.Add(a, uint32(Cl)+4))
	aPf = cZK + 1
	*(*int32)(unsafe.Add(a, uint32(Cl)+4)) = aPf
	b8e = *(*int32)(unsafe.Add(a, uint32(Cl)))
	cZL = *(*int32)(unsafe.Add(a, uint32(b8e)+8))
	cZM = int32(*(*uint8)(unsafe.Add(a, uint32(cZL+aPf))))
	*(*int32)(unsafe.Add(a, uint32(Cl)+8)) = cZM
	cZN = *(*int32)(unsafe.Add(a, uint32(b8e)+12))
	cZO = *(*int32)(unsafe.Add(a, uint32(cZN+aPf<<2)))
	b8f = cZO
ax5:
	*(*int32)(unsafe.Add(a, uint32(Cl)+12)) = b8f - 1
	aPg = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if ac7 != 0 {
		goto ax6
	}
	b8i = aPg
ax7:
	b8j = d + NG&e
	cZS = int32(*(*uint8)(unsafe.Add(a, uint32(b8j))))
	aPh = j1 + b8i*1040
	cZT = *(*int32)(unsafe.Add(a, uint32(aPh)+1024))
	ade = 1
	*(*int32)(unsafe.Add(a, uint32(aPh)+1024)) = cZT + ade
	b8k = aPh + cZS<<2
	cZU = *(*int32)(unsafe.Add(a, uint32(b8k)))
	*(*int32)(unsafe.Add(a, uint32(b8k))) = cZU + ade
	cZV = int32(*(*uint8)(unsafe.Add(a, uint32(b8j))))
	aO9 = cZV
	aPb = add
	aPc = NG + ade
	aPe = aPd - ade
	add = aO9
	aPa = aPb
	NG = aPc
	aPd = aPe
	goto axS
ax4:
	b8f = b8d
	goto ax5
ax6:
	cZP = *(*int32)(unsafe.Add(a, uint32(ac7+aPg<<2)))
	b8g = cZP<<9 + 9163184
	b8h = 255
	cZQ = int32(*(*uint8)(unsafe.Add(a, uint32(b8g+aPa&b8h)+256)))
	cZR = int32(*(*uint8)(unsafe.Add(a, uint32(b8g+add&b8h))))
	b8i = cZQ | cZR + aPg<<6
	goto ax7
axU:
	b8q = b8o
	goto axV
axW:
	adf = b8r
	goto axX
axY:
	b8u = 3
	goto axZ
ax0:
	b8v = b8u
	goto ax1
ax2:
	b8w = adf
	goto ax3
auU:
	m.StepsLeft = b - 1
	cZ8 = Fn1742(m, g, aPo*1040)
	a = m.M
	b = m.StepsLeft
	cZ9 = m.ExcPending
	if cZ9 != 0 {
		goto a
	}
	c0a = *(*int32)(unsafe.Add(a, uint32(aPp)))
	b8G = b8C
	fy = c0a
	cW = cZ8
	b8H = aPp
	goto auW
auT:
	aPn = 0
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = aPn
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = aPn
	b8D = k + 908
	b8E = aPn
	b8F = k + 888
	goto auV
auX:
	b8J = ax << 2
	m.StepsLeft = b - 1
	c0b = Fn1742(m, g, b8J)
	a = m.M
	b = m.StepsLeft
	c0c = m.ExcPending
	if c0c != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c0d = Fn1742(m, g, b8J)
	a = m.M
	b = m.StepsLeft
	c0e = m.ExcPending
	if c0e != 0 {
		goto a
	}
	NH = c0b
	Cm = c0d
	goto auY
ax8:
	m.StepsLeft = b - 1
	Fn1743(m, g, j1)
	a = m.M
	b = m.StepsLeft
	c0Q = m.ExcPending
	if c0Q != 0 {
		goto a
	}
	c0R = *(*int32)(unsafe.Add(a, uint32(cU)+24))
	if c0R == 0 {
		goto ng
	}
	b9g = *(*int32)(unsafe.Add(a, uint32(p)))
	aPL = b9g << 8
	aPM = b9g
ax9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPM == 0 {
		goto ng
	}
	b9h = *(*int32)(unsafe.Add(a, uint32(b8H)))
	b9i = aPM - 1
	adr = -256
aya:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if adr != 0 {
		goto ayb
	}
	aPL = aPL - 256
	aPM = b9i
	goto ax9
au0:
	b8K = 1
	*(*int32)(unsafe.Add(a, uint32(aPr))) = b8K
	aPq = aPq - b8K
	aPr = aPr + 4
	goto auZ
au2:
	adj = ax
	Cn = 0
	rs = b8I
ayc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Cn) < uint32(ax) {
		goto ayd
	}
	b8S = rs << 6
	b8T = int32(uint32(rs)>>1) * rs
	if uint32(b8S) < uint32(b8T) {
		goto aye
	}
	adl = b8T
ayf:
	if uint32(adl) < 2048 {
		goto ayg
	}
	adm = 2048
ayh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(adm) <= uint32(adl) {
		adm = adm << 1
		goto ayh
	}
	m.StepsLeft = b - 1
	b8U = Fn1742(m, g, adm*24)
	a = m.M
	b = m.StepsLeft
	c0i = m.ExcPending
	if c0i != 0 {
		goto a
	}
	base.MemoryCopy(m, b8U, adg, int32(49152))
	m.StepsLeft = b - 1
	Fn1743(m, g, adg)
	a = m.M
	b = m.StepsLeft
	c0j = m.ExcPending
	if c0j != 0 {
		goto a
	}
	aPv = b8U
ayi:
	m.StepsLeft = b - 1
	b8V = Fn1691(m, cW, bJ, NH, fy, Cm, aPv, rs, ax, 256, adl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1743(m, g, aPv)
	a = m.M
	b = m.StepsLeft
	c0k = m.ExcPending
	if c0k != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, NH)
	a = m.M
	b = m.StepsLeft
	c0l = m.ExcPending
	if c0l != 0 {
		goto a
	}
	Co = 0
ayj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != Co {
		goto ayk
	}
	aPA = b8V
	aPB = Cm
ayl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPA != 0 {
		goto aym
	}
	aPC = j1
	NK = 0
ayn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != NK {
		goto ayo
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, bJ)
	a = m.M
	b = m.StepsLeft
	c0E = m.ExcPending
	if c0E != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Cm)
	a = m.M
	b = m.StepsLeft
	c0F = m.ExcPending
	if c0F != 0 {
		goto a
	}
	if ax != 0 {
		goto ayp
	}
	Cp = 0
ayq:
	aPE = ax
	aPF = Cp
ayr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPE != 0 {
		goto ays
	}
	aPG = ax
	aPH = fy
	Cq = 0
ayt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPG != 0 {
		goto ayu
	}
	b87 = 0
	if Cq != 0 {
		goto ayv
	}
	adp = b87
ayw:
	rt = b87
	NM = fy
	aPI = ax
ayx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPI != 0 {
		goto ayy
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Cp)
	a = m.M
	b = m.StepsLeft
	c0O = m.ExcPending
	if c0O != 0 {
		goto a
	}
	adq = 0
	aPK = rt
ayz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPK != 0 {
		goto ayA
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, adp)
	a = m.M
	b = m.StepsLeft
	c0P = m.ExcPending
	if c0P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b8G))) = rt
	goto ax8
ayd:
	b8M = 64
	if uint32(b8M) <= uint32(adj) {
		goto ayB
	}
	b8N = adj
ayC:
	b8O = Cm + rs<<2
	adk = 0
	aPt = b8O
ayD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if adk != b8N {
		goto ayE
	}
	b8P = 64
	b8Q = ax - Cn
	if uint32(b8P) <= uint32(b8Q) {
		goto ayF
	}
	aPu = b8Q
ayG:
	m.StepsLeft = b - 1
	c0h = Fn1691(m, cW, bJ, NH, fy+Cn<<2, b8O, adg, aPu, aPu, 256, 2048)
	a = m.M
	b = m.StepsLeft
	b8R = -64
	adj = adj + b8R
	Cn = Cn - b8R
	rs = c0h + rs
	goto ayc
ayB:
	b8N = b8M
	goto ayC
ayE:
	*(*int32)(unsafe.Add(a, uint32(aPt))) = adk + Cn
	adk = adk + 1
	aPt = aPt + 4
	goto ayD
ayF:
	aPu = b8P
	goto ayG
aye:
	adl = b8S
	goto ayf
ayg:
	aPv = adg
	goto ayi
ayk:
	adn = j1 + Co*1040
	b8W = fy + Co<<2
	if Co != 0 {
		goto ayH
	}
	b8X = fy
ayI:
	b8Y = *(*int32)(unsafe.Add(a, uint32(b8X)))
	aPw = cW + b8Y*1040
	c0m = *(*int32)(unsafe.Add(a, uint32(adn)+1024))
	if c0m == 0 {
		goto ayJ
	}
	base.MemoryCopy(m, bJ, adn, int32(1040))
	c0n = *(*int32)(unsafe.Add(a, uint32(bJ)+1024))
	c0o = *(*int32)(unsafe.Add(a, uint32(aPw)+1024))
	*(*int32)(unsafe.Add(a, uint32(bJ)+1024)) = c0n + c0o
	NI = 0
ayK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if NI != 1024 {
		goto ayL
	}
	m.StepsLeft = b - 1
	dcV = Fn1669(m, bJ)
	a = m.M
	b = m.StepsLeft
	dcW = *(*float64)(unsafe.Add(a, uint32(aPw)+1032))
	cgh = base.F64_sub(dcV, dcW)
ayM:
	ado = Cm
	aPx = b8V
	aPy = b8Y
	aTG = cgh
ayN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPx != 0 {
		goto ayO
	}
	*(*int32)(unsafe.Add(a, uint32(b8W))) = aPy
	Co = Co + 1
	goto ayj
ayH:
	b8X = b8W - 4
	goto ayI
ayJ:
	cgh = float64(0)
	goto ayM
ayL:
	b8Z = NI + bJ
	c0p = *(*int32)(unsafe.Add(a, uint32(b8Z)))
	c0q = *(*int32)(unsafe.Add(a, uint32(NI+aPw)))
	*(*int32)(unsafe.Add(a, uint32(b8Z))) = c0p + c0q
	NI = NI + 4
	goto ayK
ayO:
	c0r = *(*int32)(unsafe.Add(a, uint32(ado)))
	aPz = cW + c0r*1040
	c0s = *(*int32)(unsafe.Add(a, uint32(adn)+1024))
	if c0s == 0 {
		goto ayP
	}
	base.MemoryCopy(m, bJ, adn, int32(1040))
	c0t = *(*int32)(unsafe.Add(a, uint32(bJ)+1024))
	c0u = *(*int32)(unsafe.Add(a, uint32(aPz)+1024))
	*(*int32)(unsafe.Add(a, uint32(bJ)+1024)) = c0t + c0u
	NJ = 0
ayQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if NJ != 1024 {
		goto ayR
	}
	m.StepsLeft = b - 1
	dcX = Fn1669(m, bJ)
	a = m.M
	b = m.StepsLeft
	dcY = *(*float64)(unsafe.Add(a, uint32(aPz)+1032))
	aTH = base.F64_sub(dcX, dcY)
ayS:
	if base.F64_gt(aTG, aTH) != 0 {
		goto ayT
	}
	b81 = aPy
	cgi = aTG
ayU:
	ado = ado + 4
	aPx = aPx - 1
	aPy = b81
	aTG = cgi
	goto ayN
ayP:
	aTH = float64(0)
	goto ayS
ayR:
	b80 = NJ + bJ
	c0v = *(*int32)(unsafe.Add(a, uint32(b80)))
	c0w = *(*int32)(unsafe.Add(a, uint32(NJ+aPz)))
	*(*int32)(unsafe.Add(a, uint32(b80))) = c0v + c0w
	NJ = NJ + 4
	goto ayQ
ayT:
	c0x = *(*int32)(unsafe.Add(a, uint32(ado)))
	b81 = c0x
	cgi = aTH
	goto ayU
aym:
	c0y = *(*int32)(unsafe.Add(a, uint32(aPB)))
	b82 = cW + c0y*1040
	base.MemoryFill(m, b82, int32(0), int32(1028))
	*(*int64)(unsafe.Add(a, uint32(b82)+1032)) = 9218868437227405312
	aPA = aPA - 1
	aPB = aPB + 4
	goto ayl
ayo:
	c0z = *(*int32)(unsafe.Add(a, uint32(fy+NK<<2)))
	b83 = 1040
	aPD = cW + c0z*b83
	c0A = *(*int32)(unsafe.Add(a, uint32(aPD)+1024))
	c0B = *(*int32)(unsafe.Add(a, uint32(j1+NK*b83)+1024))
	*(*int32)(unsafe.Add(a, uint32(aPD)+1024)) = c0A + c0B
	NL = 0
ayV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if NL == 1024 {
		aPC = aPC + 1040
		NK = NK + 1
		goto ayn
	}
	b84 = aPD + NL
	c0C = *(*int32)(unsafe.Add(a, uint32(b84)))
	c0D = *(*int32)(unsafe.Add(a, uint32(aPC+NL)))
	*(*int32)(unsafe.Add(a, uint32(b84))) = c0C + c0D
	NL = NL + 4
	goto ayV
ayp:
	m.StepsLeft = b - 1
	c0G = Fn1742(m, g, ax<<2)
	a = m.M
	b = m.StepsLeft
	c0H = m.ExcPending
	if c0H != 0 {
		goto a
	}
	Cp = c0G
	goto ayq
ays:
	*(*int32)(unsafe.Add(a, uint32(aPF))) = -1
	aPE = aPE - 1
	aPF = aPF + 4
	goto ayr
ayu:
	c0I = *(*int32)(unsafe.Add(a, uint32(aPH)))
	b85 = Cp + c0I<<2
	c0J = *(*int32)(unsafe.Add(a, uint32(b85)))
	if c0J == -1 {
		goto ayW
	}
	b86 = Cq
ayX:
	aPG = aPG - 1
	aPH = aPH + 4
	Cq = b86
	goto ayt
ayW:
	*(*int32)(unsafe.Add(a, uint32(b85))) = Cq
	b86 = Cq + 1
	goto ayX
ayv:
	m.StepsLeft = b - 1
	c0K = Fn1742(m, g, Cq*1040)
	a = m.M
	b = m.StepsLeft
	c0L = m.ExcPending
	if c0L != 0 {
		goto a
	}
	adp = c0K
	goto ayw
ayy:
	b88 = *(*int32)(unsafe.Add(a, uint32(NM)))
	b89 = *(*int32)(unsafe.Add(a, uint32(Cp+b88<<2)))
	if rt == b89 {
		goto ayY
	}
	b9a = rt
	b9b = b89
ayZ:
	*(*int32)(unsafe.Add(a, uint32(NM))) = b9b
	rt = b9a
	NM = NM + 4
	aPI = aPI - 1
	goto ayx
ayY:
	aPJ = 1040
	base.MemoryCopy(m, adp+rt*aPJ, cW+b88*aPJ, aPJ)
	c0M = *(*int32)(unsafe.Add(a, uint32(NM)))
	c0N = *(*int32)(unsafe.Add(a, uint32(Cp+c0M<<2)))
	b9a = rt + 1
	b9b = c0N
	goto ayZ
ayA:
	b9c = 1040
	base.MemoryCopy(m, adq+cW, adq+adp, b9c)
	adq = adq + b9c
	aPK = aPK - 1
	goto ayz
ng:
	b9j = *(*int32)(unsafe.Add(a, uint32(p)+48))
	b9k = b9j << 2
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = b9k
	if b9k == 0 {
		goto ay0
	}
	m.StepsLeft = b - 1
	b9l = Fn1742(m, g, b9j<<4)
	a = m.M
	b = m.StepsLeft
	c0T = m.ExcPending
	if c0T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = b9l
	aPO = *(*int32)(unsafe.Add(a, uint32(p)+84))
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = aPO
	b9m = k + 924
	if aPO != 0 {
		goto ay1
	}
	b9n = b9l
	b9o = b9m
ay2:
	b9p = 0
	fz = b9n
	cX = b9p
	b9q = b9o
	aK = b9p
ay3:
	*(*int32)(unsafe.Add(a, uint32(p)+104)) = cX
	b9r = 0
	if aK != 0 {
		goto ay4
	}
	NN = b9r
	Cr = 0
ay5:
	m.StepsLeft = b - 1
	ads = Fn1742(m, g, 49176)
	a = m.M
	b = m.StepsLeft
	c02 = m.ExcPending
	if c02 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bK = Fn1742(m, g, 2192)
	a = m.M
	b = m.StepsLeft
	c03 = m.ExcPending
	if c03 != 0 {
		goto a
	}
	aPP = aK
	aPQ = NN
ay6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPP != 0 {
		goto ay7
	}
	b9u = 0
	adt = b9u
	aPR = fz
	adu = b9u
ay8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if adt == aK {
		goto ay9
	}
	b9W = cX + adu
	b9X = j2 + adu
	b9Y = 2192
	base.MemoryCopy(m, b9W, b9X, b9Y)
	m.StepsLeft = b - 1
	dc4 = Fn1671(m, b9X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aPR))) = adt
	*(*float64)(unsafe.Add(a, uint32(b9W+2184))) = dc4
	adt = adt + 1
	aPR = aPR + 4
	adu = adu + b9Y
	goto ay8
ayb:
	c0S = *(*int32)(unsafe.Add(a, uint32(b9h+b9i<<2)))
	*(*int32)(unsafe.Add(a, uint32(adr+(b9h+aPL)))) = c0S
	adr = adr + 4
	goto aya
ay1:
	m.StepsLeft = b - 1
	c0U = Fn1742(m, g, aPO*2192)
	a = m.M
	b = m.StepsLeft
	c0V = m.ExcPending
	if c0V != 0 {
		goto a
	}
	c0W = *(*int32)(unsafe.Add(a, uint32(p)+80))
	c0X = *(*int32)(unsafe.Add(a, uint32(p)+84))
	fz = c0W
	cX = c0U
	b9q = b9m
	aK = c0X
	goto ay3
ay0:
	aPN = 0
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = aPN
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = aPN
	b9n = aPN
	b9o = k + 924
	goto ay2
ay4:
	b9s = aK << 2
	m.StepsLeft = b - 1
	c0Y = Fn1742(m, g, b9s)
	a = m.M
	b = m.StepsLeft
	c0Z = m.ExcPending
	if c0Z != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	c00 = Fn1742(m, g, b9s)
	a = m.M
	b = m.StepsLeft
	c01 = m.ExcPending
	if c01 != 0 {
		goto a
	}
	NN = c0Y
	Cr = c00
	goto ay5
aza:
	m.StepsLeft = b - 1
	Fn1743(m, g, j2)
	a = m.M
	b = m.StepsLeft
	c1D = m.ExcPending
	if c1D != 0 {
		goto a
	}
	m.G0 = aZ - -64
	goto mI
ay7:
	b9t = 1
	*(*int32)(unsafe.Add(a, uint32(aPQ))) = b9t
	aPP = aPP - b9t
	aPQ = aPQ + 4
	goto ay6
ay9:
	adv = aK
	Cs = 0
	ru = b9r
azb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Cs) < uint32(aK) {
		goto azc
	}
	b9B = ru << 6
	b9C = int32(uint32(ru)>>1) * ru
	if uint32(b9B) < uint32(b9C) {
		goto azd
	}
	adx = b9C
aze:
	if uint32(adx) < 2048 {
		goto azf
	}
	ady = 2048
azg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ady) <= uint32(adx) {
		ady = ady << 1
		goto azg
	}
	m.StepsLeft = b - 1
	b9D = Fn1742(m, g, ady*24)
	a = m.M
	b = m.StepsLeft
	c05 = m.ExcPending
	if c05 != 0 {
		goto a
	}
	base.MemoryCopy(m, b9D, ads, int32(49152))
	m.StepsLeft = b - 1
	Fn1743(m, g, ads)
	a = m.M
	b = m.StepsLeft
	c06 = m.ExcPending
	if c06 != 0 {
		goto a
	}
	aPU = b9D
azh:
	m.StepsLeft = b - 1
	b9E = Fn1697(m, cX, bK, NN, fz, Cr, aPU, ru, aK, 256, adx)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1743(m, g, aPU)
	a = m.M
	b = m.StepsLeft
	c07 = m.ExcPending
	if c07 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, NN)
	a = m.M
	b = m.StepsLeft
	c08 = m.ExcPending
	if c08 != 0 {
		goto a
	}
	Ct = 0
azi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK != Ct {
		goto azj
	}
	aPZ = b9E
	aP0 = Cr
azk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPZ != 0 {
		goto azl
	}
	aP1 = j2
	NQ = 0
azm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK != NQ {
		goto azn
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, bK)
	a = m.M
	b = m.StepsLeft
	c1r = m.ExcPending
	if c1r != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Cr)
	a = m.M
	b = m.StepsLeft
	c1s = m.ExcPending
	if c1s != 0 {
		goto a
	}
	if aK != 0 {
		goto azo
	}
	Cu = 0
azp:
	aP3 = aK
	aP4 = Cu
azq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP3 != 0 {
		goto azr
	}
	aP5 = aK
	aP6 = fz
	Cv = 0
azs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP5 != 0 {
		goto azt
	}
	b9Q = 0
	if Cv != 0 {
		goto azu
	}
	adB = b9Q
azv:
	rv = b9Q
	aP7 = aK
	NS = fz
azw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP7 != 0 {
		goto azx
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, Cu)
	a = m.M
	b = m.StepsLeft
	c1B = m.ExcPending
	if c1B != 0 {
		goto a
	}
	aP9 = rv
	adC = 0
azy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP9 != 0 {
		goto azz
	}
	m.StepsLeft = b - 1
	Fn1743(m, g, adB)
	a = m.M
	b = m.StepsLeft
	c1C = m.ExcPending
	if c1C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b9q))) = rv
	goto aza
azc:
	b9v = 64
	if uint32(b9v) <= uint32(adv) {
		goto azA
	}
	b9w = adv
azB:
	b9x = Cr + ru<<2
	adw = 0
	aPS = b9x
azC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if adw != b9w {
		goto azD
	}
	b9y = 64
	b9z = aK - Cs
	if uint32(b9y) <= uint32(b9z) {
		goto azE
	}
	aPT = b9z
azF:
	m.StepsLeft = b - 1
	c04 = Fn1697(m, cX, bK, NN, fz+Cs<<2, b9x, ads, aPT, aPT, 256, 2048)
	a = m.M
	b = m.StepsLeft
	b9A = -64
	adv = adv + b9A
	Cs = Cs - b9A
	ru = c04 + ru
	goto azb
azA:
	b9w = b9v
	goto azB
azD:
	*(*int32)(unsafe.Add(a, uint32(aPS))) = adw + Cs
	adw = adw + 1
	aPS = aPS + 4
	goto azC
azE:
	aPT = b9y
	goto azF
azd:
	adx = b9B
	goto aze
azf:
	aPU = ads
	goto azh
azj:
	adz = j2 + Ct*2192
	b9F = fz + Ct<<2
	if Ct != 0 {
		goto azG
	}
	b9G = fz
azH:
	b9H = *(*int32)(unsafe.Add(a, uint32(b9G)))
	aPV = cX + b9H*2192
	c09 = *(*int32)(unsafe.Add(a, uint32(adz)+2176))
	if c09 == 0 {
		goto azI
	}
	base.MemoryCopy(m, bK, adz, int32(2192))
	c1a = *(*int32)(unsafe.Add(a, uint32(bK)+2176))
	c1b = *(*int32)(unsafe.Add(a, uint32(aPV)+2176))
	*(*int32)(unsafe.Add(a, uint32(bK)+2176)) = c1a + c1b
	NO = 0
azJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if NO != 2176 {
		goto azK
	}
	m.StepsLeft = b - 1
	dc0 = Fn1671(m, bK)
	a = m.M
	b = m.StepsLeft
	dc1 = *(*float64)(unsafe.Add(a, uint32(aPV)+2184))
	cgj = base.F64_sub(dc0, dc1)
azL:
	adA = Cr
	aPW = b9H
	aPX = b9E
	aTI = cgj
azM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aPX != 0 {
		goto azN
	}
	*(*int32)(unsafe.Add(a, uint32(b9F))) = aPW
	Ct = Ct + 1
	goto azi
azG:
	b9G = b9F - 4
	goto azH
azI:
	cgj = float64(0)
	goto azL
azK:
	b9I = NO + bK
	c1c = *(*int32)(unsafe.Add(a, uint32(b9I)))
	c1d = *(*int32)(unsafe.Add(a, uint32(NO+aPV)))
	*(*int32)(unsafe.Add(a, uint32(b9I))) = c1c + c1d
	NO = NO + 4
	goto azJ
azN:
	c1e = *(*int32)(unsafe.Add(a, uint32(adA)))
	aPY = cX + c1e*2192
	c1f = *(*int32)(unsafe.Add(a, uint32(adz)+2176))
	if c1f == 0 {
		goto azO
	}
	base.MemoryCopy(m, bK, adz, int32(2192))
	c1g = *(*int32)(unsafe.Add(a, uint32(bK)+2176))
	c1h = *(*int32)(unsafe.Add(a, uint32(aPY)+2176))
	*(*int32)(unsafe.Add(a, uint32(bK)+2176)) = c1g + c1h
	NP = 0
azP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if NP != 2176 {
		goto azQ
	}
	m.StepsLeft = b - 1
	dc2 = Fn1671(m, bK)
	a = m.M
	b = m.StepsLeft
	dc3 = *(*float64)(unsafe.Add(a, uint32(aPY)+2184))
	aTJ = base.F64_sub(dc2, dc3)
azR:
	if base.F64_gt(aTI, aTJ) != 0 {
		goto azS
	}
	b9K = aPW
	cgk = aTI
azT:
	adA = adA + 4
	aPW = b9K
	aPX = aPX - 1
	aTI = cgk
	goto azM
azO:
	aTJ = float64(0)
	goto azR
azQ:
	b9J = NP + bK
	c1i = *(*int32)(unsafe.Add(a, uint32(b9J)))
	c1j = *(*int32)(unsafe.Add(a, uint32(NP+aPY)))
	*(*int32)(unsafe.Add(a, uint32(b9J))) = c1i + c1j
	NP = NP + 4
	goto azP
azS:
	c1k = *(*int32)(unsafe.Add(a, uint32(adA)))
	b9K = c1k
	cgk = aTJ
	goto azT
azl:
	c1l = *(*int32)(unsafe.Add(a, uint32(aP0)))
	b9L = cX + c1l*2192
	base.MemoryFill(m, b9L, int32(0), int32(2180))
	*(*int64)(unsafe.Add(a, uint32(b9L)+2184)) = 9218868437227405312
	aPZ = aPZ - 1
	aP0 = aP0 + 4
	goto azk
azn:
	c1m = *(*int32)(unsafe.Add(a, uint32(fz+NQ<<2)))
	b9M = 2192
	aP2 = cX + c1m*b9M
	c1n = *(*int32)(unsafe.Add(a, uint32(aP2)+2176))
	c1o = *(*int32)(unsafe.Add(a, uint32(j2+NQ*b9M)+2176))
	*(*int32)(unsafe.Add(a, uint32(aP2)+2176)) = c1n + c1o
	NR = 0
azU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if NR == 2176 {
		aP1 = aP1 + 2192
		NQ = NQ + 1
		goto azm
	}
	b9N = NR + aP2
	c1p = *(*int32)(unsafe.Add(a, uint32(b9N)))
	c1q = *(*int32)(unsafe.Add(a, uint32(aP1+NR)))
	*(*int32)(unsafe.Add(a, uint32(b9N))) = c1p + c1q
	NR = NR + 4
	goto azU
azo:
	m.StepsLeft = b - 1
	c1t = Fn1742(m, g, aK<<2)
	a = m.M
	b = m.StepsLeft
	c1u = m.ExcPending
	if c1u != 0 {
		goto a
	}
	Cu = c1t
	goto azp
azr:
	*(*int32)(unsafe.Add(a, uint32(aP4))) = -1
	aP3 = aP3 - 1
	aP4 = aP4 + 4
	goto azq
azt:
	c1v = *(*int32)(unsafe.Add(a, uint32(aP6)))
	b9O = Cu + c1v<<2
	c1w = *(*int32)(unsafe.Add(a, uint32(b9O)))
	if c1w == -1 {
		goto azV
	}
	b9P = Cv
azW:
	aP5 = aP5 - 1
	aP6 = aP6 + 4
	Cv = b9P
	goto azs
azV:
	*(*int32)(unsafe.Add(a, uint32(b9O))) = Cv
	b9P = Cv + 1
	goto azW
azu:
	m.StepsLeft = b - 1
	c1x = Fn1742(m, g, Cv*2192)
	a = m.M
	b = m.StepsLeft
	c1y = m.ExcPending
	if c1y != 0 {
		goto a
	}
	adB = c1x
	goto azv
azx:
	b9R = *(*int32)(unsafe.Add(a, uint32(NS)))
	b9S = *(*int32)(unsafe.Add(a, uint32(Cu+b9R<<2)))
	if rv == b9S {
		goto azX
	}
	b9T = rv
	b9U = b9S
azY:
	*(*int32)(unsafe.Add(a, uint32(NS))) = b9U
	rv = b9T
	aP7 = aP7 - 1
	NS = NS + 4
	goto azw
azX:
	aP8 = 2192
	base.MemoryCopy(m, adB+rv*aP8, cX+b9R*aP8, aP8)
	c1z = *(*int32)(unsafe.Add(a, uint32(NS)))
	c1A = *(*int32)(unsafe.Add(a, uint32(Cu+c1z<<2)))
	b9T = rv + 1
	b9U = c1A
	goto azY
azz:
	b9V = 2192
	base.MemoryCopy(m, adC+cX, adC+adB, b9V)
	aP9 = aP9 - 1
	adC = adC + b9V
	goto azy
anP:
	b90 = int32(uint32(adD-b9Z) >> (uint(b9Z) % 32))
	goto anQ
alg:
	aQb = *(*int32)(unsafe.Add(a, uint32(k)+76))
	Cw = k + 816
	b91 = 0
	c1F = m.G0
	cY = c1F - 704
	m.G0 = cY
	aQc = b91
	aQd = b91
azZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1G = *(*int32)(unsafe.Add(a, uint32(Cw)+92))
	if uint32(c1G) <= uint32(aQd) {
		goto az0
	}
	c2v = *(*int32)(unsafe.Add(a, uint32(Cw)+88))
	a2 = c2v + aQc
	caR = 0
	aQW = 256
	aQX = a2
	aQY = caR
az1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQW != 0 {
		goto az2
	}
	if uint32(aQY) < 16 {
		goto bC
	}
	aQZ = 1024 + a2 - 4
	fE = 257
az3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fE == 1 {
		goto bC
	}
	c2x = *(*int32)(unsafe.Add(a, uint32(aQZ)))
	if c2x != 0 {
		goto az4
	}
	aQZ = aQZ - 4
	fE = fE - 1
	goto az3
az0:
	b92 = 0
	aQe = b92
	aQf = b92
az5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1H = *(*int32)(unsafe.Add(a, uint32(Cw)+100))
	if uint32(c1H) <= uint32(aQf) {
		goto az6
	}
	c17 = *(*int32)(unsafe.Add(a, uint32(Cw)+96))
	a1 = c17 + aQe
	cat = 0
	aQC = 704
	aQD = a1
	aQE = cat
az7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQC != 0 {
		goto az8
	}
	if uint32(aQE) < 16 {
		goto bD
	}
	aQF = 2816 + a1 - 4
	fC = 705
az9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fC == 1 {
		goto bD
	}
	c19 = *(*int32)(unsafe.Add(a, uint32(aQF)))
	if c19 != 0 {
		goto aAa
	}
	aQF = aQF - 4
	fC = fC - 1
	goto az9
az6:
	b93 = 0
	aQg = b93
	aQh = b93
aAb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1I = *(*int32)(unsafe.Add(a, uint32(Cw)+108))
	if !(uint32(aQh) < uint32(c1I)) {
		m.G0 = cY + 704
		goto alh
	}
	c1J = *(*int32)(unsafe.Add(a, uint32(Cw)+104))
	a0 = c1J + aQg
	b94 = 0
	aQi = aQb
	aQj = a0
	aQk = b94
aAc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQi != 0 {
		goto aAd
	}
	if uint32(aQk) < 16 {
		goto bE
	}
	aQl = aQb<<2 + a0 - 4
	fA = aQb + 1
aAe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fA == 1 {
		goto bE
	}
	c1L = *(*int32)(unsafe.Add(a, uint32(aQl)))
	if c1L != 0 {
		goto aAf
	}
	aQl = aQl - 4
	fA = fA - 1
	goto aAe
aAg:
	aQg = aQg + 2192
	aQh = aQh + 1
	goto aAb
aAd:
	c1K = *(*int32)(unsafe.Add(a, uint32(aQj)))
	aQi = aQi - 1
	aQj = aQj + 4
	aQk = aQk + base.B2i32(c1K != 0)
	goto aAc
bE:
	goto aAg
aAf:
	fB = fA - 1
	aQm = a0
	NT = 1073741824
	aQn = fB
	NU = b94
aAh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQn != 0 {
		goto aAi
	}
	if uint32(NU) < 5 {
		goto bE
	}
	b97 = fA - 2
	if base.B2i32(3 < uint32(NT))|base.B2i32(5 < uint32(NU^-1+fA)) != 0 {
		goto nh
	}
	b98 = 1
	if uint32(b97) <= uint32(b98) {
		goto aAj
	}
	b99 = b97
aAk:
	NV = a0
	aQo = b99 - 1
aAl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQo == 0 {
		goto nh
	}
	c1M = *(*int32)(unsafe.Add(a, uint32(NV)))
	if c1M == 0 {
		goto d1
	}
	caa = NV + 4
	c1N = *(*int32)(unsafe.Add(a, uint32(caa)))
	if c1N != 0 {
		goto d1
	}
	c1O = *(*int32)(unsafe.Add(a, uint32(NV+8)))
	if c1O == 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(caa))) = 1
d1:
	NV = NV + 4
	aQo = aQo - 1
	goto aAl
aAi:
	adE = *(*int32)(unsafe.Add(a, uint32(aQm)))
	if uint32(NT) < uint32(adE) {
		goto aAm
	}
	b95 = adE
aAn:
	if adE != 0 {
		goto aAo
	}
	b96 = NT
aAp:
	aQm = aQm + 4
	NT = b96
	aQn = aQn - 1
	NU = NU + base.B2i32(adE != 0)
	goto aAh
aAm:
	b95 = NT
	goto aAn
aAo:
	b96 = b95
	goto aAp
nh:
	if uint32(NU) < 28 {
		goto bE
	}
	if fB != 0 {
		goto aAq
	}
aAr:
	c1P = *(*int32)(unsafe.Add(a, uint32(a0)))
	aQp = cY - 1
	NW = 0
	rw = 0
	NX = c1P
aAs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rw != fA {
		goto aAt
	}
	caf = 3
	c1T = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	c1U = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	c1V = *(*int32)(unsafe.Add(a, uint32(a0)))
	c1W = base.I32_div_u_s((c1T+(c1U+c1V))<<8, caf)
	aQv = 0
	bf = aQv
	j3 = aQv
	NY = aQv
	aQw = c1W + 420
	aQx = a0 - 4
aAu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bf == fA {
		goto bE
	}
	c1X = base.B2i32(bf == fB)
	if bf == fB {
		goto d2
	}
	cag = bf + cY
	c1Y = int32(*(*uint8)(unsafe.Add(a, uint32(cag))))
	if c1Y != 0 {
		goto d2
	}
	if bf != 0 {
		goto aAv
	}
aAw:
	cah = *(*int32)(unsafe.Add(a, uint32(a0+bf<<2)))
	if 4294964815 < uint32(cah<<8-aQw-1240) {
		goto aAx
	}
d2:
	cai = 3
	if base.B2i32(j3 != cai)|NY != 0 {
		goto aAy
	}
	caj = 0
aAz:
	if caj != 0 {
		goto ni
	}
	cak = 1
	cal = NY + int32(uint32(j3)>>(uint(cak)%32))
	c10 = base.I32_div_u_s(cal, j3)
	if uint32(cal) < uint32(j3) {
		goto aAA
	}
	cam = c10
aAB:
	if NY != 0 {
		goto aAC
	}
	can = 0
aAD:
	aQy = j3
	aQz = aQx
aAE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQy == 0 {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(aQz))) = can
	aQy = aQy - 1
	aQz = aQz - 4
	goto aAE
aAj:
	b99 = b98
	goto aAk
aAq:
	base.MemoryFill(m, cY, int32(0), fB)
	goto aAr
aAt:
	c1Q = base.B2i32(rw == fB)
	if c1Q == 0 {
		goto aAF
	}
aAG:
	cab = 0
	cac = base.B2i32(NX == cab)
	if base.B2i32(cac&base.B2i32(4 < uint32(NW)) == cab)&(cac|base.B2i32(uint32(NW) < 7)) != 0 {
		goto nj
	}
	aQq = NW
	aQr = aQp
aAH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQq == 0 {
		goto nj
	}
	aQs = 1
	*(*uint8)(unsafe.Add(a, uint32(aQr))) = uint8(aQs)
	aQq = aQq - aQs
	aQr = aQr - aQs
	goto aAH
d3:
	cae = 1
	aQp = aQp + cae
	NW = aQt
	rw = rw + cae
	NX = aQu
	goto aAs
aAI:
	aQt = NW + 1
	aQu = NX
	goto d3
aAF:
	c1R = *(*int32)(unsafe.Add(a, uint32(a0+rw<<2)))
	if c1R == NX {
		goto aAI
	}
	goto aAG
nj:
	cad = 1
	if rw == fB {
		aQt = cad
		aQu = NX
		goto d3
	}
	c1S = *(*int32)(unsafe.Add(a, uint32(a0+rw<<2)))
	aQt = cad
	aQu = c1S
	goto d3
cz:
	bf = bf + 1
	j3 = adG
	NY = adH
	aQw = adI
	aQx = aQx + 4
	goto aAu
aAx:
	aQB = NY + cah
	Cx = j3 + 1
	if uint32(Cx) < 4 {
		adG = Cx
		adH = aQB
		adI = aQw
		goto cz
	}
	car = base.I32_div_u_s(aQB<<8+int32(uint32(Cx)>>1), Cx)
	if Cx == 4 {
		goto aAJ
	}
	cas = car
aAK:
	adG = Cx
	adH = aQB
	adI = cas
	goto cz
aAv:
	c1Z = int32(*(*uint8)(unsafe.Add(a, uint32(cag-1))))
	if c1Z != 0 {
		goto d2
	}
	goto aAw
ni:
	if uint32(bf) < uint32(fA-caf) {
		goto aAL
	}
	if uint32(fB) <= uint32(bf) {
		adF = 0
		goto nk
	}
	c15 = *(*int32)(unsafe.Add(a, uint32(a0+bf<<2)))
	adF = c15 << 8
nk:
	caq = 1
	if bf == fB {
		adG = caq
		adH = 0
		adI = adF
		goto cz
	}
	c16 = *(*int32)(unsafe.Add(a, uint32(a0+bf<<2)))
	adG = caq
	adH = c16
	adI = adF
	goto cz
aAy:
	caj = base.B2i32(uint32(j3) <= uint32(cai))
	goto aAz
aAA:
	cam = cak
	goto aAB
aAC:
	can = cam
	goto aAD
aAL:
	aQA = a0 + bf<<2
	c11 = *(*int32)(unsafe.Add(a, uint32(aQA)+4))
	c12 = *(*int32)(unsafe.Add(a, uint32(aQA)))
	cao = 8
	c13 = *(*int32)(unsafe.Add(a, uint32(aQA+cao)))
	c14 = base.I32_div_u_s((c11+c12+c13)<<(uint(cao)%32), int32(3))
	adF = c14 + 420
	goto nk
aAJ:
	cas = car + 120
	goto aAK
aAM:
	aQe = aQe + 2832
	aQf = aQf + 1
	goto az5
az8:
	c18 = *(*int32)(unsafe.Add(a, uint32(aQD)))
	aQC = aQC - 1
	aQD = aQD + 4
	aQE = aQE + base.B2i32(c18 != 0)
	goto az7
bD:
	goto aAM
aAa:
	fD = fC - 1
	aQG = a1
	NZ = 1073741824
	aQH = fD
	N0 = cat
aAN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQH != 0 {
		goto aAO
	}
	if uint32(N0) < 5 {
		goto bD
	}
	caw = fC - 2
	if base.B2i32(3 < uint32(NZ))|base.B2i32(5 < uint32(N0^-1+fC)) != 0 {
		goto nl
	}
	cax = 1
	if uint32(caw) <= uint32(cax) {
		goto aAP
	}
	cay = caw
aAQ:
	N1 = a1
	aQI = cay - 1
aAR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQI == 0 {
		goto nl
	}
	c2a = *(*int32)(unsafe.Add(a, uint32(N1)))
	if c2a == 0 {
		goto d4
	}
	caz = N1 + 4
	c2b = *(*int32)(unsafe.Add(a, uint32(caz)))
	if c2b != 0 {
		goto d4
	}
	c2c = *(*int32)(unsafe.Add(a, uint32(N1+8)))
	if c2c == 0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(caz))) = 1
d4:
	N1 = N1 + 4
	aQI = aQI - 1
	goto aAR
aAO:
	adJ = *(*int32)(unsafe.Add(a, uint32(aQG)))
	if uint32(NZ) < uint32(adJ) {
		goto aAS
	}
	cau = adJ
aAT:
	if adJ != 0 {
		goto aAU
	}
	cav = NZ
aAV:
	aQG = aQG + 4
	NZ = cav
	aQH = aQH - 1
	N0 = N0 + base.B2i32(adJ != 0)
	goto aAN
aAS:
	cau = NZ
	goto aAT
aAU:
	cav = cau
	goto aAV
nl:
	if uint32(N0) < 28 {
		goto bD
	}
	if fD != 0 {
		goto aAW
	}
aAX:
	c2d = *(*int32)(unsafe.Add(a, uint32(a1)))
	aQJ = cY - 1
	N2 = 0
	rx = 0
	N3 = c2d
aAY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if rx != fC {
		goto aAZ
	}
	caE = 3
	c2h = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	c2i = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	c2j = *(*int32)(unsafe.Add(a, uint32(a1)))
	c2k = base.I32_div_u_s((c2h+(c2i+c2j))<<8, caE)
	aQP = 0
	bg = aQP
	j4 = aQP
	N4 = aQP
	aQQ = c2k + 420
	aQR = a1 - 4
aA0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bg == fC {
		goto bD
	}
	c2l = base.B2i32(bg == fD)
	if bg == fD {
		goto d5
	}
	caF = bg + cY
	c2m = int32(*(*uint8)(unsafe.Add(a, uint32(caF))))
	if c2m != 0 {
		goto d5
	}
	if bg != 0 {
		goto aA1
	}
aA2:
	caG = *(*int32)(unsafe.Add(a, uint32(a1+bg<<2)))
	if 4294964815 < uint32(caG<<8-aQQ-1240) {
		goto aA3
	}
d5:
	caH = 3
	if base.B2i32(j4 != caH)|N4 != 0 {
		goto aA4
	}
	caI = 0
aA5:
	if caI != 0 {
		goto nm
	}
	caJ = 1
	caK = N4 + int32(uint32(j4)>>(uint(caJ)%32))
	c2o = base.I32_div_u_s(caK, j4)
	if uint32(caK) < uint32(j4) {
		goto aA6
	}
	caL = c2o
aA7:
	if N4 != 0 {
		goto aA8
	}
	caM = 0
aA9:
	aQS = j4
	aQT = aQR
aBa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQS == 0 {
		goto nm
	}
	*(*int32)(unsafe.Add(a, uint32(aQT))) = caM
	aQS = aQS - 1
	aQT = aQT - 4
	goto aBa
aAP:
	cay = cax
	goto aAQ
aAW:
	base.MemoryFill(m, cY, int32(0), fD)
	goto aAX
aAZ:
	c2e = base.B2i32(rx == fD)
	if c2e == 0 {
		goto aBb
	}
aBc:
	caA = 0
	caB = base.B2i32(N3 == caA)
	if base.B2i32(caB&base.B2i32(4 < uint32(N2)) == caA)&(caB|base.B2i32(uint32(N2) < 7)) != 0 {
		goto nn
	}
	aQK = N2
	aQL = aQJ
aBd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQK == 0 {
		goto nn
	}
	aQM = 1
	*(*uint8)(unsafe.Add(a, uint32(aQL))) = uint8(aQM)
	aQK = aQK - aQM
	aQL = aQL - aQM
	goto aBd
d6:
	caD = 1
	aQJ = aQJ + caD
	N2 = aQN
	rx = rx + caD
	N3 = aQO
	goto aAY
aBe:
	aQN = N2 + 1
	aQO = N3
	goto d6
aBb:
	c2f = *(*int32)(unsafe.Add(a, uint32(a1+rx<<2)))
	if c2f == N3 {
		goto aBe
	}
	goto aBc
nn:
	caC = 1
	if rx == fD {
		aQN = caC
		aQO = N3
		goto d6
	}
	c2g = *(*int32)(unsafe.Add(a, uint32(a1+rx<<2)))
	aQN = caC
	aQO = c2g
	goto d6
cA:
	bg = bg + 1
	j4 = adL
	N4 = adM
	aQQ = adN
	aQR = aQR + 4
	goto aA0
aA3:
	aQV = N4 + caG
	Cy = j4 + 1
	if uint32(Cy) < 4 {
		adL = Cy
		adM = aQV
		adN = aQQ
		goto cA
	}
	caP = base.I32_div_u_s(aQV<<8+int32(uint32(Cy)>>1), Cy)
	if Cy == 4 {
		goto aBf
	}
	caQ = caP
aBg:
	adL = Cy
	adM = aQV
	adN = caQ
	goto cA
aA1:
	c2n = int32(*(*uint8)(unsafe.Add(a, uint32(caF-1))))
	if c2n != 0 {
		goto d5
	}
	goto aA2
nm:
	if uint32(bg) < uint32(fC-caE) {
		goto aBh
	}
	if uint32(fD) <= uint32(bg) {
		adK = 0
		goto no
	}
	c2t = *(*int32)(unsafe.Add(a, uint32(a1+bg<<2)))
	adK = c2t << 8
no:
	caO = 1
	if bg == fD {
		adL = caO
		adM = 0
		adN = adK
		goto cA
	}
	c2u = *(*int32)(unsafe.Add(a, uint32(a1+bg<<2)))
	adL = caO
	adM = c2u
	adN = adK
	goto cA
aA4:
	caI = base.B2i32(uint32(j4) <= uint32(caH))
	goto aA5
aA6:
	caL = caJ
	goto aA7
aA8:
	caM = caL
	goto aA9
aBh:
	aQU = a1 + bg<<2
	c2p = *(*int32)(unsafe.Add(a, uint32(aQU)+4))
	c2q = *(*int32)(unsafe.Add(a, uint32(aQU)))
	caN = 8
	c2r = *(*int32)(unsafe.Add(a, uint32(aQU+caN)))
	c2s = base.I32_div_u_s((c2p+c2q+c2r)<<(uint(caN)%32), int32(3))
	adK = c2s + 420
	goto no
aBf:
	caQ = caP + 120
	goto aBg
aBi:
	aQc = aQc + 1040
	aQd = aQd + 1
	goto azZ
az2:
	c2w = *(*int32)(unsafe.Add(a, uint32(aQX)))
	aQW = aQW - 1
	aQX = aQX + 4
	aQY = aQY + base.B2i32(c2w != 0)
	goto az1
bC:
	goto aBi
az4:
	fF = fE - 1
	aQ0 = a2
	N5 = 1073741824
	aQ1 = fF
	N6 = caR
aBj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ1 != 0 {
		goto aBk
	}
	if uint32(N6) < 5 {
		goto bC
	}
	caU = fE - 2
	if base.B2i32(3 < uint32(N5))|base.B2i32(5 < uint32(N6^-1+fE)) != 0 {
		goto np
	}
	caV = 1
	if uint32(caU) <= uint32(caV) {
		goto aBl
	}
	caW = caU
aBm:
	N7 = a2
	aQ2 = caW - 1
aBn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ2 == 0 {
		goto np
	}
	c2y = *(*int32)(unsafe.Add(a, uint32(N7)))
	if c2y == 0 {
		goto d7
	}
	caX = N7 + 4
	c2z = *(*int32)(unsafe.Add(a, uint32(caX)))
	if c2z != 0 {
		goto d7
	}
	c2A = *(*int32)(unsafe.Add(a, uint32(N7+8)))
	if c2A == 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(caX))) = 1
d7:
	N7 = N7 + 4
	aQ2 = aQ2 - 1
	goto aBn
aBk:
	adO = *(*int32)(unsafe.Add(a, uint32(aQ0)))
	if uint32(N5) < uint32(adO) {
		goto aBo
	}
	caS = adO
aBp:
	if adO != 0 {
		goto aBq
	}
	caT = N5
aBr:
	aQ0 = aQ0 + 4
	N5 = caT
	aQ1 = aQ1 - 1
	N6 = N6 + base.B2i32(adO != 0)
	goto aBj
aBo:
	caS = N5
	goto aBp
aBq:
	caT = caS
	goto aBr
np:
	if uint32(N6) < 28 {
		goto bC
	}
	if fF != 0 {
		goto aBs
	}
aBt:
	c2B = *(*int32)(unsafe.Add(a, uint32(a2)))
	aQ3 = cY - 1
	N8 = 0
	ry = 0
	N9 = c2B
aBu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ry != fE {
		goto aBv
	}
	ca2 = 3
	c2F = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	c2G = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	c2H = *(*int32)(unsafe.Add(a, uint32(a2)))
	c2I = base.I32_div_u_s((c2F+(c2G+c2H))<<8, ca2)
	aQ9 = 0
	bh = aQ9
	j5 = aQ9
	Oa = aQ9
	aRa = c2I + 420
	aRb = a2 - 4
aBw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == fE {
		goto bC
	}
	c2J = base.B2i32(bh == fF)
	if bh == fF {
		goto d8
	}
	ca3 = bh + cY
	c2K = int32(*(*uint8)(unsafe.Add(a, uint32(ca3))))
	if c2K != 0 {
		goto d8
	}
	if bh != 0 {
		goto aBx
	}
aBy:
	ca4 = *(*int32)(unsafe.Add(a, uint32(a2+bh<<2)))
	if 4294964815 < uint32(ca4<<8-aRa-1240) {
		goto aBz
	}
d8:
	ca5 = 3
	if base.B2i32(j5 != ca5)|Oa != 0 {
		goto aBA
	}
	ca6 = 0
aBB:
	if ca6 != 0 {
		goto nq
	}
	ca7 = 1
	ca8 = Oa + int32(uint32(j5)>>(uint(ca7)%32))
	c2M = base.I32_div_u_s(ca8, j5)
	if uint32(ca8) < uint32(j5) {
		goto aBC
	}
	ca9 = c2M
aBD:
	if Oa != 0 {
		goto aBE
	}
	cba = 0
aBF:
	aRc = j5
	aRd = aRb
aBG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aRc == 0 {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(aRd))) = cba
	aRc = aRc - 1
	aRd = aRd - 4
	goto aBG
aBl:
	caW = caV
	goto aBm
aBs:
	base.MemoryFill(m, cY, int32(0), fF)
	goto aBt
aBv:
	c2C = base.B2i32(ry == fF)
	if c2C == 0 {
		goto aBH
	}
aBI:
	caY = 0
	caZ = base.B2i32(N9 == caY)
	if base.B2i32(caZ&base.B2i32(4 < uint32(N8)) == caY)&(caZ|base.B2i32(uint32(N8) < 7)) != 0 {
		goto nr
	}
	aQ4 = N8
	aQ5 = aQ3
aBJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ4 == 0 {
		goto nr
	}
	aQ6 = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ5))) = uint8(aQ6)
	aQ4 = aQ4 - aQ6
	aQ5 = aQ5 - aQ6
	goto aBJ
d9:
	ca1 = 1
	aQ3 = aQ3 + ca1
	N8 = aQ7
	ry = ry + ca1
	N9 = aQ8
	goto aBu
aBK:
	aQ7 = N8 + 1
	aQ8 = N9
	goto d9
aBH:
	c2D = *(*int32)(unsafe.Add(a, uint32(a2+ry<<2)))
	if c2D == N9 {
		goto aBK
	}
	goto aBI
nr:
	ca0 = 1
	if ry == fF {
		aQ7 = ca0
		aQ8 = N9
		goto d9
	}
	c2E = *(*int32)(unsafe.Add(a, uint32(a2+ry<<2)))
	aQ7 = ca0
	aQ8 = c2E
	goto d9
cB:
	bh = bh + 1
	j5 = adQ
	Oa = adR
	aRa = adS
	aRb = aRb + 4
	goto aBw
aBz:
	aRf = Oa + ca4
	Cz = j5 + 1
	if uint32(Cz) < 4 {
		adQ = Cz
		adR = aRf
		adS = aRa
		goto cB
	}
	cbd = base.I32_div_u_s(aRf<<8+int32(uint32(Cz)>>1), Cz)
	if Cz == 4 {
		goto aBL
	}
	cbe = cbd
aBM:
	adQ = Cz
	adR = aRf
	adS = cbe
	goto cB
aBx:
	c2L = int32(*(*uint8)(unsafe.Add(a, uint32(ca3-1))))
	if c2L != 0 {
		goto d8
	}
	goto aBy
nq:
	if uint32(bh) < uint32(fE-ca2) {
		goto aBN
	}
	if uint32(fF) <= uint32(bh) {
		adP = 0
		goto ns
	}
	c2R = *(*int32)(unsafe.Add(a, uint32(a2+bh<<2)))
	adP = c2R << 8
ns:
	cbc = 1
	if bh == fF {
		adQ = cbc
		adR = 0
		adS = adP
		goto cB
	}
	c2S = *(*int32)(unsafe.Add(a, uint32(a2+bh<<2)))
	adQ = cbc
	adR = c2S
	adS = adP
	goto cB
aBA:
	ca6 = base.B2i32(uint32(j5) <= uint32(ca5))
	goto aBB
aBC:
	ca9 = ca7
	goto aBD
aBE:
	cba = ca9
	goto aBF
aBN:
	aRe = a2 + bh<<2
	c2N = *(*int32)(unsafe.Add(a, uint32(aRe)+4))
	c2O = *(*int32)(unsafe.Add(a, uint32(aRe)))
	cbb = 8
	c2P = *(*int32)(unsafe.Add(a, uint32(aRe+cbb)))
	c2Q = base.I32_div_u_s((c2N+c2O+c2P)<<(uint(cbb)%32), int32(3))
	adP = c2Q + 420
	goto ns
aBL:
	cbe = cbd + 120
	goto aBM
ali:
	aRg = CA + 2
	*(*int32)(unsafe.Add(a, uint32(l))) = aRg
	aRh = 3
	cbg = h + int32(uint32(adT)>>(uint(aRh)%32))
	c91 = int64(*(*uint8)(unsafe.Add(a, uint32(cbg))))
	*(*int64)(unsafe.Add(a, uint32(cbg))) = c91
	m.StepsLeft = b - 1
	Fn1685(m, X, bi+24, bi+20, bi+8)
	a = m.M
	b = m.StepsLeft
	adU = CA + 4
	*(*int32)(unsafe.Add(a, uint32(l))) = adU
	cbh = h + int32(uint32(aRg)>>(uint(aRh)%32))
	c92 = int64(*(*uint8)(unsafe.Add(a, uint32(cbh))))
	c93 = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	cbi = 7
	*(*int64)(unsafe.Add(a, uint32(cbh))) = c92 | c93<<(uint(base.I64_extend_i32_u(aRg&cbi))%64)
	cbj = h + int32(uint32(adU)>>(uint(aRh)%32))
	c94 = int64(*(*uint8)(unsafe.Add(a, uint32(cbj))))
	c95 = *(*int64)(unsafe.Add(a, uint32(bi)+24))
	*(*int64)(unsafe.Add(a, uint32(cbj))) = c94 | c95<<(uint(base.I64_extend_i32_u(adU&cbi))%64)
	c2W = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	cbo = c2W + adU
	goto alj
alk:
	c22 = *(*int32)(unsafe.Add(a, uint32(cbp)))
	cbs = c22
	goto all
alm:
	c25 = *(*int32)(unsafe.Add(a, uint32(cbt)))
	cbw = c25
	goto aln
alo:
	c28 = *(*int32)(unsafe.Add(a, uint32(cbx)))
	cbA = c28
	goto alp
alr:
	cbG = adY + 2
	*(*int32)(unsafe.Add(a, uint32(l))) = cbG
	cbH = h + int32(uint32(adY)>>3)
	dae = int64(*(*uint8)(unsafe.Add(a, uint32(cbH))))
	*(*int64)(unsafe.Add(a, uint32(cbH))) = dae | base.I64_extend_i32_u(CP)<<(uint(base.I64_extend_i32_u(adY&7))%64)
	aRk = aRk + 1
	adY = cbG
	goto alq
als:
	Oc = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aRl = Oc - 1
	m.StepsLeft = b - 1
	Fn1686(m, aRl, l, h)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(Oc) {
		goto aBO
	}
aBP:
	goto alt
aBO:
	cbJ = 5
	ad0 = cbJ + Oc
	cbK = ad0 << 2
	if cbK != 0 {
		goto aBQ
	}
aBR:
	ad1 = *(*int32)(unsafe.Add(a, uint32(l)))
	cbL = 1
	aRm = ad1 + cbL
	*(*int32)(unsafe.Add(a, uint32(l))) = aRm
	cbM = 3
	cbN = h + int32(uint32(ad1)>>(uint(cbM)%32))
	daf = int64(*(*uint8)(unsafe.Add(a, uint32(cbN))))
	cbO = 7
	*(*int64)(unsafe.Add(a, uint32(cbN))) = daf | int64(1)<<(uint(base.I64_extend_i32_u(ad1&cbO))%64)
	cbP = h + int32(uint32(aRm)>>(uint(cbM)%32))
	dag = int64(*(*uint8)(unsafe.Add(a, uint32(cbP))))
	*(*int64)(unsafe.Add(a, uint32(cbP))) = dag | base.I64_extend_i32_u(int32(4))<<(uint(base.I64_extend_i32_u(aRm&cbO))%64)
	*(*int32)(unsafe.Add(a, uint32(l))) = ad1 + 5
	*(*int32)(unsafe.Add(a, uint32(j+2720))) = Oc
	*(*int32)(unsafe.Add(a, uint32(adZ))) = cbL
	if uint32(aRl) <= uint32(ad0) {
		goto aBS
	}
	cbQ = 0
aBT:
	aRn = cbQ
	aRo = j + 2724
aBU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aRn != 0 {
		goto aBV
	}
	cbS = j + 3788
	cbT = j + 4060
	m.StepsLeft = b - 1
	Fn1681(m, adZ, ad0, ad0, cZ, cbS, cbT, l, h)
	a = m.M
	b = m.StepsLeft
	Od = 0
aBW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Oc != Od {
		goto aBX
	}
	aRt = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aRt + 1
	cbY = h + int32(uint32(aRt)>>3)
	dam = int64(*(*uint8)(unsafe.Add(a, uint32(cbY))))
	*(*int64)(unsafe.Add(a, uint32(cbY))) = dam | int64(1)<<(uint(base.I64_extend_i32_u(aRt&7))%64)
	goto aBP
aBQ:
	base.MemoryFill(m, adZ, int32(0), cbK)
	goto aBR
aBS:
	cbQ = aRl
	goto aBT
aBV:
	cbR = 1
	*(*int32)(unsafe.Add(a, uint32(aRo))) = cbR
	aRn = aRn - cbR
	aRo = aRo + 4
	goto aBU
aBX:
	aRp = *(*int32)(unsafe.Add(a, uint32(l)))
	if Od != 0 {
		goto aBY
	}
	aRq = 0
aBZ:
	c3c = int32(*(*uint8)(unsafe.Add(a, uint32(cbS+aRq))))
	ad2 = aRp + c3c
	*(*int32)(unsafe.Add(a, uint32(l))) = ad2
	aRr = 3
	cbU = h + int32(uint32(aRp)>>(uint(aRr)%32))
	dah = int64(*(*uint8)(unsafe.Add(a, uint32(cbU))))
	cbV = 1
	dai = int64(*(*uint16)(unsafe.Add(a, uint32(cbT+aRq<<(uint(cbV)%32)))))
	aRs = 7
	*(*int64)(unsafe.Add(a, uint32(cbU))) = dah | dai<<(uint(base.I64_extend_i32_u(aRp&aRs))%64)
	c3d = int32(*(*uint8)(unsafe.Add(a, uint32(j+3793))))
	ad3 = ad2 + c3d
	*(*int32)(unsafe.Add(a, uint32(l))) = ad3
	cbW = h + int32(uint32(ad2)>>(uint(aRr)%32))
	daj = int64(*(*uint8)(unsafe.Add(a, uint32(cbW))))
	dak = int64(*(*uint16)(unsafe.Add(a, uint32(j+4070))))
	*(*int64)(unsafe.Add(a, uint32(cbW))) = daj | dak<<(uint(base.I64_extend_i32_u(ad2&aRs))%64)
	*(*int32)(unsafe.Add(a, uint32(l))) = ad3 + cbJ
	cbX = h + int32(uint32(ad3)>>(uint(aRr)%32))
	dal = int64(*(*uint8)(unsafe.Add(a, uint32(cbX))))
	*(*int64)(unsafe.Add(a, uint32(cbX))) = dal | base.I64_extend_i32_u(int32(31))<<(uint(base.I64_extend_i32_u(ad3&aRs))%64)
	Od = Od + cbV
	goto aBW
aBY:
	aRq = Od + 5
	goto aBZ
alu:
	Oe = *(*int32)(unsafe.Add(a, uint32(E)+108))
	aRu = Oe - 1
	m.StepsLeft = b - 1
	Fn1686(m, aRu, l, h)
	a = m.M
	b = m.StepsLeft
	if 2 <= uint32(Oe) {
		goto aB0
	}
aB1:
	goto alv
aB0:
	cb0 = 1
	ad5 = cb0 + Oe
	cb1 = ad5 << 2
	if cb1 != 0 {
		goto aB2
	}
aB3:
	ad6 = *(*int32)(unsafe.Add(a, uint32(l)))
	cb2 = 1
	aRv = ad6 + cb2
	*(*int32)(unsafe.Add(a, uint32(l))) = aRv
	cb3 = 3
	cb4 = h + int32(uint32(ad6)>>(uint(cb3)%32))
	dan = int64(*(*uint8)(unsafe.Add(a, uint32(cb4))))
	cb5 = 7
	*(*int64)(unsafe.Add(a, uint32(cb4))) = dan | int64(1)<<(uint(base.I64_extend_i32_u(ad6&cb5))%64)
	cb6 = h + int32(uint32(aRv)>>(uint(cb3)%32))
	dao = int64(*(*uint8)(unsafe.Add(a, uint32(cb6))))
	cb7 = 0
	*(*int64)(unsafe.Add(a, uint32(cb6))) = dao | base.I64_extend_i32_u(cb7)<<(uint(base.I64_extend_i32_u(aRv&cb5))%64)
	*(*int32)(unsafe.Add(a, uint32(l))) = ad6 + 5
	*(*int32)(unsafe.Add(a, uint32(j+2704))) = Oe
	*(*int32)(unsafe.Add(a, uint32(ad4))) = cb2
	if uint32(aRu) <= uint32(ad5) {
		goto aB4
	}
	cb8 = cb7
aB5:
	aRw = cb8
	aRx = j + 2708
aB6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aRw != 0 {
		goto aB7
	}
	cca = j + 3788
	ccb = j + 4060
	m.StepsLeft = b - 1
	Fn1681(m, ad4, ad5, ad5, cZ, cca, ccb, l, h)
	a = m.M
	b = m.StepsLeft
	ccc = 1
	Of = 0
aB8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Oe != Of {
		goto aB9
	}
	aRC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aRC + 1
	cch = h + int32(uint32(aRC)>>3)
	dau = int64(*(*uint8)(unsafe.Add(a, uint32(cch))))
	*(*int64)(unsafe.Add(a, uint32(cch))) = dau | int64(1)<<(uint(base.I64_extend_i32_u(aRC&7))%64)
	goto aB1
aB2:
	base.MemoryFill(m, ad4, int32(0), cb1)
	goto aB3
aB4:
	cb8 = aRu
	goto aB5
aB7:
	cb9 = 1
	*(*int32)(unsafe.Add(a, uint32(aRx))) = cb9
	aRw = aRw - cb9
	aRx = aRx + 4
	goto aB6
aB9:
	aRy = *(*int32)(unsafe.Add(a, uint32(l)))
	if Of != 0 {
		goto aCa
	}
	aRz = 0
aCb:
	c3h = int32(*(*uint8)(unsafe.Add(a, uint32(cca+aRz))))
	ad7 = aRy + c3h
	*(*int32)(unsafe.Add(a, uint32(l))) = ad7
	aRA = 3
	ccd = h + int32(uint32(aRy)>>(uint(aRA)%32))
	dap = int64(*(*uint8)(unsafe.Add(a, uint32(ccd))))
	cce = 1
	daq = int64(*(*uint16)(unsafe.Add(a, uint32(ccb+aRz<<(uint(cce)%32)))))
	aRB = 7
	*(*int64)(unsafe.Add(a, uint32(ccd))) = dap | daq<<(uint(base.I64_extend_i32_u(aRy&aRB))%64)
	c3i = int32(*(*uint8)(unsafe.Add(a, uint32(j+3789))))
	ad8 = ad7 + c3i
	*(*int32)(unsafe.Add(a, uint32(l))) = ad8
	ccf = h + int32(uint32(ad7)>>(uint(aRA)%32))
	dar = int64(*(*uint8)(unsafe.Add(a, uint32(ccf))))
	das = int64(*(*uint16)(unsafe.Add(a, uint32(j+4062))))
	*(*int64)(unsafe.Add(a, uint32(ccf))) = dar | das<<(uint(base.I64_extend_i32_u(ad7&aRB))%64)
	*(*int32)(unsafe.Add(a, uint32(l))) = ad8 + cb0
	ccg = h + int32(uint32(ad8)>>(uint(aRA)%32))
	dat = int64(*(*uint8)(unsafe.Add(a, uint32(ccg))))
	*(*int64)(unsafe.Add(a, uint32(ccg))) = dat | base.I64_extend_i32_u(ccc)<<(uint(base.I64_extend_i32_u(ad8&aRB))%64)
	Of = Of + cce
	goto aB8
aCa:
	aRz = Of + ccc
	goto aCb
alw:
	cck = 0
	*(*int32)(unsafe.Add(a, uint32(j)+892)) = cck
	ccl = cck
	goto alx
alz:
	ccm = *(*int32)(unsafe.Add(a, uint32(j)))
	ccn = ccm * ad9
	c3s = *(*int32)(unsafe.Add(a, uint32(j)+892))
	c3t = *(*int32)(unsafe.Add(a, uint32(j)+896))
	cco = 1
	m.StepsLeft = b - 1
	Fn1681(m, aRE, ccm, 256, cZ, ccn+c3s, c3t+ccn<<(uint(cco)%32), l, h)
	a = m.M
	b = m.StepsLeft
	aRE = aRE + 1040
	ad9 = ad9 + cco
	goto aly
alA:
	ccq = 0
	*(*int32)(unsafe.Add(a, uint32(j)+1792)) = ccq
	ccr = ccq
	goto alB
alD:
	ccs = *(*int32)(unsafe.Add(a, uint32(j)+900))
	cct = ccs * aea
	c3A = *(*int32)(unsafe.Add(a, uint32(j)+1792))
	c3B = *(*int32)(unsafe.Add(a, uint32(j)+1796))
	ccu = 1
	m.StepsLeft = b - 1
	Fn1681(m, aRG, ccs, 704, cZ, cct+c3A, c3B+cct<<(uint(ccu)%32), l, h)
	a = m.M
	b = m.StepsLeft
	aRG = aRG + 2832
	aea = aea + ccu
	goto alC
alE:
	ccw = 0
	*(*int32)(unsafe.Add(a, uint32(j)+2692)) = ccw
	ccx = ccw
	goto alF
alH:
	ccy = *(*int32)(unsafe.Add(a, uint32(j)+1800))
	ccz = ccy * aeb
	c3I = *(*int32)(unsafe.Add(a, uint32(j)+2692))
	c3J = *(*int32)(unsafe.Add(a, uint32(j)+2696))
	ccA = 1
	m.StepsLeft = b - 1
	Fn1681(m, aRI, ccy, c2T, cZ, ccz+c3I, c3J+ccz<<(uint(ccA)%32), l, h)
	a = m.M
	b = m.StepsLeft
	aRI = aRI + 2192
	aeb = aeb + ccA
	goto alG
alJ:
	Og = aw + aec<<4
	ccB = int32(*(*uint16)(unsafe.Add(a, uint32(Og)+14)))
	dav = int64(*(*uint32)(unsafe.Add(a, uint32(Og)+8)))
	c0 = *(*int32)(unsafe.Add(a, uint32(Og)))
	aRM = *(*int32)(unsafe.Add(a, uint32(Og)+4))
	Oh = int32(*(*uint16)(unsafe.Add(a, uint32(Og)+12)))
	ccC = *(*int32)(unsafe.Add(a, uint32(B)+884))
	if ccC != 0 {
		goto aCc
	}
	c3L = *(*int32)(unsafe.Add(a, uint32(B)+880))
	aRN = 1
	aRO = c3L + aRN
	*(*int32)(unsafe.Add(a, uint32(B)+880)) = aRO
	c3M = *(*int32)(unsafe.Add(a, uint32(B)+8))
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(c3M+aRO))))
	c3N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	CB = *(*int32)(unsafe.Add(a, uint32(c3N+aRO<<2)))
	*(*int32)(unsafe.Add(a, uint32(B)+884)) = CB
	c3O = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B)+888)) = Oi * c3O
	ccD = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ccD+aRN != Oi {
		goto aCd
	}
	aRP = aRN
aCe:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = Oi
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = ccD
	aRQ = *(*int32)(unsafe.Add(a, uint32(l)))
	c3Q = int32(*(*uint8)(unsafe.Add(a, uint32(B+aRP)+28)))
	aed = aRQ + c3Q
	*(*int32)(unsafe.Add(a, uint32(l))) = aed
	ccF = h + int32(uint32(aRQ)>>3)
	daw = int64(*(*uint8)(unsafe.Add(a, uint32(ccF))))
	dax = int64(*(*uint16)(unsafe.Add(a, uint32(B+aRP<<1)+286)))
	*(*int64)(unsafe.Add(a, uint32(ccF))) = daw | dax<<(uint(base.I64_extend_i32_u(aRQ&7))%64)
	if 752 < uint32(CB) {
		goto aCf
	}
	ccG = 14
aCg:
	if 40 < uint32(CB) {
		goto aCh
	}
	ccH = 0
aCi:
	if 176 < uint32(CB) {
		goto aCj
	}
	aee = ccH
aCk:
	aRR = aee<<1 + B + 828
	aef = aee
	aeg = aee<<2 + 9163072
aCl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aef == 25 {
		goto aCm
	}
	ccI = aeg + 4
	c3R = int32(*(*uint16)(unsafe.Add(a, uint32(ccI))))
	if uint32(c3R) <= uint32(CB) {
		aRR = aRR + 2
		aef = aef + 1
		aeg = ccI
		goto aCl
	}
aCm:
	c3S = int32(*(*uint8)(unsafe.Add(a, uint32(B+aef+802))))
	aeh = aed + c3S
	*(*int32)(unsafe.Add(a, uint32(l))) = aeh
	ccJ = 3
	ccK = h + int32(uint32(aed)>>(uint(ccJ)%32))
	day = int64(*(*uint8)(unsafe.Add(a, uint32(ccK))))
	daz = int64(*(*uint16)(unsafe.Add(a, uint32(aRR))))
	ccL = 7
	*(*int64)(unsafe.Add(a, uint32(ccK))) = day | daz<<(uint(base.I64_extend_i32_u(aed&ccL))%64)
	c3T = int32(*(*uint8)(unsafe.Add(a, uint32(aeg+2))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aeh + c3T
	ccM = h + int32(uint32(aeh)>>(uint(ccJ)%32))
	daA = int64(*(*uint8)(unsafe.Add(a, uint32(ccM))))
	c3U = int32(*(*uint16)(unsafe.Add(a, uint32(aeg))))
	*(*int64)(unsafe.Add(a, uint32(ccM))) = daA | base.I64_extend_i32_u(CB-c3U)<<(uint(base.I64_extend_i32_u(aeh&ccL))%64)
	c3V = *(*int32)(unsafe.Add(a, uint32(B)+884))
	ccN = c3V
aCn:
	ccO = 1
	*(*int32)(unsafe.Add(a, uint32(B)+884)) = ccN - ccO
	aRS = *(*int32)(unsafe.Add(a, uint32(l)))
	c3W = *(*int32)(unsafe.Add(a, uint32(B)+888))
	ccP = c3W + Oh
	c3X = *(*int32)(unsafe.Add(a, uint32(B)+892))
	c3Y = int32(*(*uint8)(unsafe.Add(a, uint32(ccP+c3X))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aRS + c3Y
	ccQ = h + int32(uint32(aRS)>>3)
	daB = int64(*(*uint8)(unsafe.Add(a, uint32(ccQ))))
	c3Z = *(*int32)(unsafe.Add(a, uint32(B)+896))
	daC = int64(*(*uint16)(unsafe.Add(a, uint32(c3Z+ccP<<(uint(ccO)%32)))))
	*(*int64)(unsafe.Add(a, uint32(ccQ))) = daB | daC<<(uint(base.I64_extend_i32_u(aRS&7))%64)
	aRT = aRM & 33554431
	rz = aRT + base.I32_extend8_s(int32(uint32(aRM)>>24)&128|int32(uint32(aRM)>>25))
	aRU = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(c0) < 6 {
		Oj = c0
		goto cC
	}
	if uint32(c0) <= 129 {
		goto aCo
	}
	if uint32(c0) <= 2113 {
		Oj = base.I32_clz(c0-66) ^ 31 + 10
		goto cC
	}
	if uint32(c0) < 6210 {
		Oj = 21
		goto cC
	}
	if uint32(c0) < 22594 {
		goto aCp
	}
	ccV = 23
aCq:
	Oj = ccV
cC:
	ccW = Oj << 2
	ccX = *(*int32)(unsafe.Add(a, uint32(ccW)+uint32(_consts[15])))
	if uint32(rz) <= 9 {
		aei = rz + 65534
		goto ea
	}
	if uint32(rz) <= 133 {
		goto aCr
	}
	if 2117 < uint32(rz) {
		aei = 23
		goto ea
	}
	aei = base.I32_clz(rz-70) ^ 31 + 12
ea:
	cc1 = aei << 2 & 262140
	c30 = *(*int32)(unsafe.Add(a, uint32(cc1)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(l))) = aRU + (ccX + c30)
	cc2 = h + int32(uint32(aRU)>>3)
	daD = int64(*(*uint8)(unsafe.Add(a, uint32(cc2))))
	c31 = *(*int32)(unsafe.Add(a, uint32(ccW)+uint32(_consts[16])))
	c32 = *(*int32)(unsafe.Add(a, uint32(cc1)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(cc2))) = daD | (base.I64_extend_i32_u(c0-c31)|base.I64_extend_i32_u(rz-c32)<<(uint(base.I64_extend_i32_u(ccX))%64))<<(uint(base.I64_extend_i32_u(aRU&7))%64)
	c33 = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if c33 == 0 {
		goto aCs
	}
	aR2 = aRJ
	aR4 = c0
	aR5 = aRK
	aR7 = aRL
	aep = aR2
	aR3 = aR4
	aeq = aR5
	aR6 = aR7
aCt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aR3 == 0 {
		cdC = aep
		cdD = aeq
		cdE = aR6
		goto nt
	}
	cdj = int32(*(*uint8)(unsafe.Add(a, uint32(d+aeq&e))))
	cdk = 255
	c4k = int32(*(*uint8)(unsafe.Add(a, uint32(cci+9163440+aR6&cdk))))
	c4l = int32(*(*uint8)(unsafe.Add(a, uint32(cci+9163184+aep&cdk))))
	c4m = *(*int32)(unsafe.Add(a, uint32(E)+72))
	cdl = *(*int32)(unsafe.Add(a, uint32(j)+884))
	if cdl != 0 {
		goto aCu
	}
	c4n = *(*int32)(unsafe.Add(a, uint32(j)+880))
	aR8 = 1
	aR9 = c4n + aR8
	*(*int32)(unsafe.Add(a, uint32(j)+880)) = aR9
	c4o = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(c4o+aR9))))
	*(*int32)(unsafe.Add(a, uint32(j)+888)) = Ol << 6
	c4p = *(*int32)(unsafe.Add(a, uint32(j)+12))
	CD = *(*int32)(unsafe.Add(a, uint32(c4p+aR9<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+884)) = CD
	cdm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cdm+aR8 != Ol {
		goto aCv
	}
	aSa = aR8
aCw:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Ol
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cdm
	aSb = *(*int32)(unsafe.Add(a, uint32(l)))
	c4r = int32(*(*uint8)(unsafe.Add(a, uint32(j+aSa)+28)))
	aer = aSb + c4r
	*(*int32)(unsafe.Add(a, uint32(l))) = aer
	cdo = h + int32(uint32(aSb)>>3)
	daL = int64(*(*uint8)(unsafe.Add(a, uint32(cdo))))
	daM = int64(*(*uint16)(unsafe.Add(a, uint32(j+aSa<<1)+286)))
	*(*int64)(unsafe.Add(a, uint32(cdo))) = daL | daM<<(uint(base.I64_extend_i32_u(aSb&7))%64)
	if 752 < uint32(CD) {
		goto aCx
	}
	cdp = 14
aCy:
	if 40 < uint32(CD) {
		goto aCz
	}
	cdq = 0
aCA:
	if 176 < uint32(CD) {
		goto aCB
	}
	aes = cdq
aCC:
	aet = aes
	aeu = aes<<2 + 9163072
	aSc = aes<<1 + j + 828
aCD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aet == 25 {
		goto aCE
	}
	cdr = aeu + 4
	c4s = int32(*(*uint16)(unsafe.Add(a, uint32(cdr))))
	if uint32(c4s) <= uint32(CD) {
		aet = aet + 1
		aeu = cdr
		aSc = aSc + 2
		goto aCD
	}
aCE:
	c4t = int32(*(*uint8)(unsafe.Add(a, uint32(j+aet+802))))
	aev = aer + c4t
	*(*int32)(unsafe.Add(a, uint32(l))) = aev
	cds = 3
	cdt = h + int32(uint32(aer)>>(uint(cds)%32))
	daN = int64(*(*uint8)(unsafe.Add(a, uint32(cdt))))
	daO = int64(*(*uint16)(unsafe.Add(a, uint32(aSc))))
	cdu = 7
	*(*int64)(unsafe.Add(a, uint32(cdt))) = daN | daO<<(uint(base.I64_extend_i32_u(aer&cdu))%64)
	c4u = int32(*(*uint8)(unsafe.Add(a, uint32(aeu+2))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aev + c4u
	cdv = h + int32(uint32(aev)>>(uint(cds)%32))
	daP = int64(*(*uint8)(unsafe.Add(a, uint32(cdv))))
	c4v = int32(*(*uint16)(unsafe.Add(a, uint32(aeu))))
	*(*int64)(unsafe.Add(a, uint32(cdv))) = daP | base.I64_extend_i32_u(CD-c4v)<<(uint(base.I64_extend_i32_u(aev&cdu))%64)
	c4w = *(*int32)(unsafe.Add(a, uint32(j)+884))
	cdw = c4w
aCF:
	cdx = 1
	*(*int32)(unsafe.Add(a, uint32(j)+884)) = cdw - cdx
	aSd = *(*int32)(unsafe.Add(a, uint32(l)))
	c4x = *(*int32)(unsafe.Add(a, uint32(j)))
	c4y = *(*int32)(unsafe.Add(a, uint32(j)+888))
	cdy = 2
	c4z = *(*int32)(unsafe.Add(a, uint32(c4m+c4y<<(uint(cdy)%32)+(c4k|c4l)<<(uint(cdy)%32))))
	cdz = c4x*c4z + cdj
	c4A = *(*int32)(unsafe.Add(a, uint32(j)+892))
	c4B = int32(*(*uint8)(unsafe.Add(a, uint32(cdz+c4A))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aSd + c4B
	cdA = h + int32(uint32(aSd)>>3)
	daQ = int64(*(*uint8)(unsafe.Add(a, uint32(cdA))))
	c4C = *(*int32)(unsafe.Add(a, uint32(j)+896))
	daR = int64(*(*uint16)(unsafe.Add(a, uint32(c4C+cdz<<(uint(cdx)%32)))))
	*(*int64)(unsafe.Add(a, uint32(cdA))) = daQ | daR<<(uint(base.I64_extend_i32_u(aSd&7))%64)
	cdB = 1
	aR2 = cdj
	aR4 = aR3 - cdB
	aR5 = aeq + cdB
	aR7 = aep
	aep = aR2
	aR3 = aR4
	aeq = aR5
	aR6 = aR7
	goto aCt
aCc:
	ccN = ccC
	goto aCn
aCd:
	c3P = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if c3P != Oi {
		goto aCG
	}
	ccE = 0
aCH:
	aRP = ccE
	goto aCe
aCG:
	ccE = Oi + 2
	goto aCH
aCf:
	ccG = 20
	goto aCg
aCh:
	ccH = 7
	goto aCi
aCj:
	aee = ccG
	goto aCk
aCo:
	ccR = 2
	ccS = c0 - ccR
	ccT = 1
	ccU = base.I32_clz(ccS) ^ 31 - ccT
	Oj = int32(uint32(ccS)>>(uint(ccU)%32)) + ccU<<(uint(ccT)%32) + ccR
	goto cC
aCp:
	ccV = 22
	goto aCq
aCr:
	ccY = rz - 6
	ccZ = 1
	cc0 = base.I32_clz(ccY) ^ 31 - ccZ
	aei = int32(uint32(ccY)>>(uint(cc0)%32)) + cc0<<(uint(ccZ)%32) + 4
	goto ea
nt:
	aSe = cdD + aRT
	if aRT == 0 {
		aSs = cdC
		aSt = cdE
		goto nu
	}
	cdF = int32(*(*uint8)(unsafe.Add(a, uint32(d+(aSe-1)&e))))
	cdG = int32(*(*uint8)(unsafe.Add(a, uint32(d+(aSe-2)&e))))
	if uint32(Oh) < 128 {
		aSs = cdF
		aSt = cdG
		goto nu
	}
	cdH = ccB & 1023
	c4D = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if c4D == 0 {
		goto aCI
	}
	cdX = 3
	cdY = Oh & 7
	if uint32(cdX) <= uint32(cdY) {
		goto aCJ
	}
	aeB = cdY
aCK:
	cdZ = int32(uint32(Oh) >> 6)
	if cdZ != 4 {
		goto aCL
	}
	cd0 = aeB
aCM:
	if Oh&65344 != 0 {
		goto aCN
	}
	cd1 = aeB
aCO:
	if cdZ == 7 {
		goto aCP
	}
	cd2 = cd1
aCQ:
	c4T = *(*int32)(unsafe.Add(a, uint32(E)+80))
	cd3 = *(*int32)(unsafe.Add(a, uint32(s)+884))
	if cd3 != 0 {
		goto aCR
	}
	c4U = *(*int32)(unsafe.Add(a, uint32(s)+880))
	aSl = 1
	aSm = c4U + aSl
	*(*int32)(unsafe.Add(a, uint32(s)+880)) = aSm
	c4V = *(*int32)(unsafe.Add(a, uint32(s)+8))
	On = int32(*(*uint8)(unsafe.Add(a, uint32(c4V+aSm))))
	*(*int32)(unsafe.Add(a, uint32(s)+888)) = On << 2
	c4W = *(*int32)(unsafe.Add(a, uint32(s)+12))
	CF = *(*int32)(unsafe.Add(a, uint32(c4W+aSm<<2)))
	*(*int32)(unsafe.Add(a, uint32(s)+884)) = CF
	cd4 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if cd4+aSl != On {
		goto aCS
	}
	aSn = aSl
aCT:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = On
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = cd4
	aSo = *(*int32)(unsafe.Add(a, uint32(l)))
	c4Y = int32(*(*uint8)(unsafe.Add(a, uint32(s+aSn)+28)))
	aeC = aSo + c4Y
	*(*int32)(unsafe.Add(a, uint32(l))) = aeC
	cd6 = h + int32(uint32(aSo)>>3)
	daZ = int64(*(*uint8)(unsafe.Add(a, uint32(cd6))))
	da0 = int64(*(*uint16)(unsafe.Add(a, uint32(s+aSn<<1)+286)))
	*(*int64)(unsafe.Add(a, uint32(cd6))) = daZ | da0<<(uint(base.I64_extend_i32_u(aSo&7))%64)
	if 752 < uint32(CF) {
		goto aCU
	}
	cd7 = 14
aCV:
	if 40 < uint32(CF) {
		goto aCW
	}
	cd8 = 0
aCX:
	if 176 < uint32(CF) {
		goto aCY
	}
	aeD = cd8
aCZ:
	aeE = aeD
	aeF = aeD<<2 + 9163072
	aSp = aeD<<1 + s + 828
aC0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aeE == 25 {
		goto aC1
	}
	cd9 = aeF + 4
	c4Z = int32(*(*uint16)(unsafe.Add(a, uint32(cd9))))
	if uint32(c4Z) <= uint32(CF) {
		aeE = aeE + 1
		aeF = cd9
		aSp = aSp + 2
		goto aC0
	}
aC1:
	c40 = int32(*(*uint8)(unsafe.Add(a, uint32(s+aeE+802))))
	aeG = aeC + c40
	*(*int32)(unsafe.Add(a, uint32(l))) = aeG
	cea = 3
	ceb = h + int32(uint32(aeC)>>(uint(cea)%32))
	da1 = int64(*(*uint8)(unsafe.Add(a, uint32(ceb))))
	da2 = int64(*(*uint16)(unsafe.Add(a, uint32(aSp))))
	cec = 7
	*(*int64)(unsafe.Add(a, uint32(ceb))) = da1 | da2<<(uint(base.I64_extend_i32_u(aeC&cec))%64)
	c41 = int32(*(*uint8)(unsafe.Add(a, uint32(aeF+2))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aeG + c41
	ced = h + int32(uint32(aeG)>>(uint(cea)%32))
	da3 = int64(*(*uint8)(unsafe.Add(a, uint32(ced))))
	c42 = int32(*(*uint16)(unsafe.Add(a, uint32(aeF))))
	*(*int64)(unsafe.Add(a, uint32(ced))) = da3 | base.I64_extend_i32_u(CF-c42)<<(uint(base.I64_extend_i32_u(aeG&cec))%64)
	c43 = *(*int32)(unsafe.Add(a, uint32(s)+884))
	cee = c43
aC2:
	cef = 1
	*(*int32)(unsafe.Add(a, uint32(s)+884)) = cee - cef
	aSq = *(*int32)(unsafe.Add(a, uint32(l)))
	c44 = *(*int32)(unsafe.Add(a, uint32(s)))
	c45 = *(*int32)(unsafe.Add(a, uint32(s)+888))
	ceg = 2
	c46 = *(*int32)(unsafe.Add(a, uint32(c4T+c45<<(uint(ceg)%32)+cd2<<(uint(ceg)%32))))
	ceh = c44*c46 + cdH
	c47 = *(*int32)(unsafe.Add(a, uint32(s)+892))
	c48 = int32(*(*uint8)(unsafe.Add(a, uint32(ceh+c47))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aSq + c48
	cei = h + int32(uint32(aSq)>>3)
	da4 = int64(*(*uint8)(unsafe.Add(a, uint32(cei))))
	c49 = *(*int32)(unsafe.Add(a, uint32(s)+896))
	da5 = int64(*(*uint16)(unsafe.Add(a, uint32(c49+ceh<<(uint(cef)%32)))))
	*(*int64)(unsafe.Add(a, uint32(cei))) = da4 | da5<<(uint(base.I64_extend_i32_u(aSq&7))%64)
aC3:
	aSr = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(uint32(ccB)>>10) + aSr
	cej = h + int32(uint32(aSr)>>3)
	da6 = int64(*(*uint8)(unsafe.Add(a, uint32(cej))))
	*(*int64)(unsafe.Add(a, uint32(cej))) = da6 | dav<<(uint(base.I64_extend_i32_u(aSr&7))%64)
	aSs = cdF
	aSt = cdG
nu:
	aRJ = aSs
	aRK = aSe
	aRL = aSt
	aec = aec + 1
	goto alI
aCs:
	aRV = c0
	aej = aRK
aC4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aRV == 0 {
		cdC = aRJ
		cdD = aej
		cdE = aRL
		goto nt
	}
	c34 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aej&e))))
	cc3 = *(*int32)(unsafe.Add(a, uint32(j)+884))
	if cc3 != 0 {
		goto aC5
	}
	c35 = *(*int32)(unsafe.Add(a, uint32(j)+880))
	aRW = 1
	aRX = c35 + aRW
	*(*int32)(unsafe.Add(a, uint32(j)+880)) = aRX
	c36 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(c36+aRX))))
	c37 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	CC = *(*int32)(unsafe.Add(a, uint32(c37+aRX<<2)))
	*(*int32)(unsafe.Add(a, uint32(j)+884)) = CC
	c38 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j)+888)) = Ok * c38
	cc4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cc4+aRW != Ok {
		goto aC6
	}
	aRY = aRW
aC7:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Ok
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = cc4
	aRZ = *(*int32)(unsafe.Add(a, uint32(l)))
	c4a = int32(*(*uint8)(unsafe.Add(a, uint32(j+aRY)+28)))
	aek = aRZ + c4a
	*(*int32)(unsafe.Add(a, uint32(l))) = aek
	cc6 = h + int32(uint32(aRZ)>>3)
	daE = int64(*(*uint8)(unsafe.Add(a, uint32(cc6))))
	daF = int64(*(*uint16)(unsafe.Add(a, uint32(j+aRY<<1)+286)))
	*(*int64)(unsafe.Add(a, uint32(cc6))) = daE | daF<<(uint(base.I64_extend_i32_u(aRZ&7))%64)
	if 752 < uint32(CC) {
		goto aC8
	}
	cc7 = 14
aC9:
	if 40 < uint32(CC) {
		goto aDa
	}
	cc8 = 0
aDb:
	if 176 < uint32(CC) {
		goto aDc
	}
	ael = cc8
aDd:
	aR0 = ael<<1 + j + 828
	aem = ael
	aen = ael<<2 + 9163072
aDe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aem == 25 {
		goto aDf
	}
	cc9 = aen + 4
	c4b = int32(*(*uint16)(unsafe.Add(a, uint32(cc9))))
	if uint32(c4b) <= uint32(CC) {
		aR0 = aR0 + 2
		aem = aem + 1
		aen = cc9
		goto aDe
	}
aDf:
	c4c = int32(*(*uint8)(unsafe.Add(a, uint32(j+aem+802))))
	aeo = aek + c4c
	*(*int32)(unsafe.Add(a, uint32(l))) = aeo
	cda = 3
	cdb = h + int32(uint32(aek)>>(uint(cda)%32))
	daG = int64(*(*uint8)(unsafe.Add(a, uint32(cdb))))
	daH = int64(*(*uint16)(unsafe.Add(a, uint32(aR0))))
	cdc = 7
	*(*int64)(unsafe.Add(a, uint32(cdb))) = daG | daH<<(uint(base.I64_extend_i32_u(aek&cdc))%64)
	c4d = int32(*(*uint8)(unsafe.Add(a, uint32(aen+2))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aeo + c4d
	cdd = h + int32(uint32(aeo)>>(uint(cda)%32))
	daI = int64(*(*uint8)(unsafe.Add(a, uint32(cdd))))
	c4e = int32(*(*uint16)(unsafe.Add(a, uint32(aen))))
	*(*int64)(unsafe.Add(a, uint32(cdd))) = daI | base.I64_extend_i32_u(CC-c4e)<<(uint(base.I64_extend_i32_u(aeo&cdc))%64)
	c4f = *(*int32)(unsafe.Add(a, uint32(j)+884))
	cde = c4f
aDg:
	cdf = 1
	*(*int32)(unsafe.Add(a, uint32(j)+884)) = cde - cdf
	aR1 = *(*int32)(unsafe.Add(a, uint32(l)))
	c4g = *(*int32)(unsafe.Add(a, uint32(j)+888))
	cdg = c4g + c34
	c4h = *(*int32)(unsafe.Add(a, uint32(j)+892))
	c4i = int32(*(*uint8)(unsafe.Add(a, uint32(cdg+c4h))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aR1 + c4i
	cdh = h + int32(uint32(aR1)>>3)
	daJ = int64(*(*uint8)(unsafe.Add(a, uint32(cdh))))
	c4j = *(*int32)(unsafe.Add(a, uint32(j)+896))
	daK = int64(*(*uint16)(unsafe.Add(a, uint32(c4j+cdg<<(uint(cdf)%32)))))
	*(*int64)(unsafe.Add(a, uint32(cdh))) = daJ | daK<<(uint(base.I64_extend_i32_u(aR1&7))%64)
	cdi = 1
	aRV = aRV - cdi
	aej = aej + cdi
	goto aC4
aC5:
	cde = cc3
	goto aDg
aC6:
	c39 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if c39 != Ok {
		goto aDh
	}
	cc5 = 0
aDi:
	aRY = cc5
	goto aC7
aDh:
	cc5 = Ok + 2
	goto aDi
aC8:
	cc7 = 20
	goto aC9
aDa:
	cc8 = 7
	goto aDb
aDc:
	ael = cc7
	goto aDd
aCu:
	cdw = cdl
	goto aCF
aCv:
	c4q = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if c4q != Ol {
		goto aDj
	}
	cdn = 0
aDk:
	aSa = cdn
	goto aCw
aDj:
	cdn = Ol + 2
	goto aDk
aCx:
	cdp = 20
	goto aCy
aCz:
	cdq = 7
	goto aCA
aCB:
	aes = cdp
	goto aCC
aCI:
	cdI = *(*int32)(unsafe.Add(a, uint32(s)+884))
	if cdI != 0 {
		goto aDl
	}
	c4E = *(*int32)(unsafe.Add(a, uint32(s)+880))
	aSf = 1
	aSg = c4E + aSf
	*(*int32)(unsafe.Add(a, uint32(s)+880)) = aSg
	c4F = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Om = int32(*(*uint8)(unsafe.Add(a, uint32(c4F+aSg))))
	c4G = *(*int32)(unsafe.Add(a, uint32(s)+12))
	CE = *(*int32)(unsafe.Add(a, uint32(c4G+aSg<<2)))
	*(*int32)(unsafe.Add(a, uint32(s)+884)) = CE
	c4H = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s)+888)) = Om * c4H
	cdJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if cdJ+aSf != Om {
		goto aDm
	}
	aSh = aSf
aDn:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = Om
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = cdJ
	aSi = *(*int32)(unsafe.Add(a, uint32(l)))
	c4J = int32(*(*uint8)(unsafe.Add(a, uint32(s+aSh)+28)))
	aew = aSi + c4J
	*(*int32)(unsafe.Add(a, uint32(l))) = aew
	cdL = h + int32(uint32(aSi)>>3)
	daS = int64(*(*uint8)(unsafe.Add(a, uint32(cdL))))
	daT = int64(*(*uint16)(unsafe.Add(a, uint32(s+aSh<<1)+286)))
	*(*int64)(unsafe.Add(a, uint32(cdL))) = daS | daT<<(uint(base.I64_extend_i32_u(aSi&7))%64)
	if 752 < uint32(CE) {
		goto aDo
	}
	cdM = 14
aDp:
	if 40 < uint32(CE) {
		goto aDq
	}
	cdN = 0
aDr:
	if 176 < uint32(CE) {
		goto aDs
	}
	aex = cdN
aDt:
	aSj = aex<<1 + s + 828
	aey = aex
	aez = aex<<2 + 9163072
aDu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aey == 25 {
		goto aDv
	}
	cdO = aez + 4
	c4K = int32(*(*uint16)(unsafe.Add(a, uint32(cdO))))
	if uint32(c4K) <= uint32(CE) {
		aSj = aSj + 2
		aey = aey + 1
		aez = cdO
		goto aDu
	}
aDv:
	c4L = int32(*(*uint8)(unsafe.Add(a, uint32(s+aey+802))))
	aeA = aew + c4L
	*(*int32)(unsafe.Add(a, uint32(l))) = aeA
	cdP = 3
	cdQ = h + int32(uint32(aew)>>(uint(cdP)%32))
	daU = int64(*(*uint8)(unsafe.Add(a, uint32(cdQ))))
	daV = int64(*(*uint16)(unsafe.Add(a, uint32(aSj))))
	cdR = 7
	*(*int64)(unsafe.Add(a, uint32(cdQ))) = daU | daV<<(uint(base.I64_extend_i32_u(aew&cdR))%64)
	c4M = int32(*(*uint8)(unsafe.Add(a, uint32(aez+2))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aeA + c4M
	cdS = h + int32(uint32(aeA)>>(uint(cdP)%32))
	daW = int64(*(*uint8)(unsafe.Add(a, uint32(cdS))))
	c4N = int32(*(*uint16)(unsafe.Add(a, uint32(aez))))
	*(*int64)(unsafe.Add(a, uint32(cdS))) = daW | base.I64_extend_i32_u(CE-c4N)<<(uint(base.I64_extend_i32_u(aeA&cdR))%64)
	c4O = *(*int32)(unsafe.Add(a, uint32(s)+884))
	cdT = c4O
aDw:
	cdU = 1
	*(*int32)(unsafe.Add(a, uint32(s)+884)) = cdT - cdU
	aSk = *(*int32)(unsafe.Add(a, uint32(l)))
	c4P = *(*int32)(unsafe.Add(a, uint32(s)+888))
	cdV = c4P + cdH
	c4Q = *(*int32)(unsafe.Add(a, uint32(s)+892))
	c4R = int32(*(*uint8)(unsafe.Add(a, uint32(cdV+c4Q))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aSk + c4R
	cdW = h + int32(uint32(aSk)>>3)
	daX = int64(*(*uint8)(unsafe.Add(a, uint32(cdW))))
	c4S = *(*int32)(unsafe.Add(a, uint32(s)+896))
	daY = int64(*(*uint16)(unsafe.Add(a, uint32(c4S+cdV<<(uint(cdU)%32)))))
	*(*int64)(unsafe.Add(a, uint32(cdW))) = daX | daY<<(uint(base.I64_extend_i32_u(aSk&7))%64)
	goto aC3
aDl:
	cdT = cdI
	goto aDw
aDm:
	c4I = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if c4I != Om {
		goto aDx
	}
	cdK = 0
aDy:
	aSh = cdK
	goto aDn
aDx:
	cdK = Om + 2
	goto aDy
aDo:
	cdM = 20
	goto aDp
aDq:
	cdN = 7
	goto aDr
aDs:
	aex = cdM
	goto aDt
aCJ:
	aeB = cdX
	goto aCK
aCL:
	cd0 = 3
	goto aCM
aCN:
	cd1 = cd0
	goto aCO
aCP:
	cd2 = aeB
	goto aCQ
aCR:
	cee = cd3
	goto aC2
aCS:
	c4X = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if c4X != On {
		goto aDz
	}
	cd5 = 0
aDA:
	aSn = cd5
	goto aCT
aDz:
	cd5 = On + 2
	goto aDA
aCU:
	cd7 = 20
	goto aCV
aCW:
	cd8 = 7
	goto aCX
aCY:
	aeD = cd7
	goto aCZ
alK:
	c5e = *(*int32)(unsafe.Add(a, uint32(l)))
	cek = c5e + 7
	*(*int32)(unsafe.Add(a, uint32(l))) = cek & -8
	c5f = 0
	*(*uint8)(unsafe.Add(a, uint32(h+int32(uint32(cek)>>3)))) = uint8(c5f)
	goto alL
akh:
	aeJ = ceu - aeI
	if aeJ != 0 {
		goto aDB
	}
aDC:
	cev = 0
	aeK = X - aeJ
	aeL = cet + aeJ<<3
	goto aki
aDB:
	base.MemoryCopy(m, ces, d+aeI, aeJ)
	goto aDC
akj:
	base.MemoryCopy(m, h+int32(uint32(aeL)>>3), d+cev, aeK)
	goto akk
akl:
	ce3 = 1
	cey = 7
	*(*int64)(unsafe.Add(a, uint32(cex))) = ce3 << (uint(base.I64_extend_i32_u(aeL&cey)) % 64)
	cez = aeM + 1
	ceA = 3
	ceB = h + int32(uint32(cez)>>(uint(ceA)%32))
	dbf = int64(*(*uint8)(unsafe.Add(a, uint32(ceB))))
	*(*int64)(unsafe.Add(a, uint32(ceB))) = dbf | ce3<<(uint(base.I64_extend_i32_u(cez&cey))%64)
	ceC = aeM + 9
	*(*int32)(unsafe.Add(a, uint32(aeH))) = ceC & -8
	c5y = 0
	*(*uint8)(unsafe.Add(a, uint32(h+int32(uint32(ceC)>>(uint(ceA)%32))))) = uint8(c5y)
	goto akm
ajE:
	*(*int32)(unsafe.Add(a, uint32(afC))) = 0
	goto ajF
}
