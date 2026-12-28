//go:build !arm64 && !amd64

package p27

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p21"
	"math"
	"unsafe"
)

func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fg, jZ, d, bK, fh, j0, bL, j1, j2, fi, fj, j3, fk, fl, fm, fn int32
	var j4, R, j5, j6, j7, fo, bM, fp, j8, j9, aR, ka, al, kb, kc, kd int32
	var aS, fq, ke, kf, kg, kh, e, i, am, ki, s, q, kj, kk, kl, bN int32
	var bO, fr, fs, ft, bP, fu, fv, bQ, bR, fw, fx, fy, bS, fz, fA, bT int32
	var bU, fB, fC, fD, bV, fE, fF, km, kn, fG, ko, bW, kp, bX, bY, fH int32
	var fI, fJ, bZ, fK, fL, b0, b1, fM, fN, fO, b2, fP, fQ, b3, b4, fR int32
	var fS, fT, b5, fU, fV, kq, b6, b7, fW, fX, fY, b8, fZ, f0, f1, b9 int32
	var ca, f2, f3, f4, cb, f5, f6, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, f7, cc, kB, cd, ce, f8, f9, ga, cf, gb, gc, gd, kC, kD, kE int32
	var kF, kG, cg, kH, ge, kI, kJ, kK, kL, gf, kM, kN, kO, kP, kQ, aT int32
	var S, ch, kR, kS, gg, gh, gi, kT, kU, kV, kW, kX, kY, gj, f, gk int32
	var kZ, k0, k1, k2, an, k3, k4, k5, gl, gm, k6, k7, k8, k9, gn, la int32
	var lb, lc, ld, aU, le, lf, gp, aV, gq, gr, gs, gt, lg, lh, T, li int32
	var lj, aW, lk, ao, ci, cj, ck, v, cl, ll, cm, aX, gu, gv, ap, cn int32
	var co, cp, cq, cr, lm, cs, aY, gw, gx, aq, ct, cu, cv, cw, cx, ln int32
	var cy, lo, aZ, gy, gz, ar, cz, cA, cB, cC, cD, lp, cE, a0, gA, gB int32
	var as, cF, cG, cH, cI, cJ, lq, cK, lr, a1, ls, lt, gC, lu, lv, z int32
	var lw, lx, ly, lz, lA, A, lB, a2, gD, gE, a3, gF, at, lC, lD, lE int32
	var lF, gG, lG, lH, cL, lI, au, a4, lJ, lK, gH, lL, gI, lM, cM, lN int32
	var av, cN, cO, cP, w, cQ, lO, cR, a5, gJ, gK, aw, cS, cT, cU, cV int32
	var cW, lP, cX, a6, gL, gM, ax, cY, cZ, c0, c1, c2, lQ, c3, lR, a7 int32
	var gN, gO, ay, c4, c5, c6, c7, c8, lS, c9, a8, gP, gQ, az, da, db int32
	var dc, dd, de, lT, df, lU, gR, lV, lW, lX, lY, dg, lZ, gS, a9, gT int32
	var gU, gV, dh, l3, l4, gW, l5, l6, ba, di, l7, l8, l9, ma, dj, mb int32
	var mc, gX, gY, md, dk, gZ, me, mf, mg, mh, mi, mj, dl, mk, ml, mm int32
	var mn, mo, mp, mq, mr, g0, ms, dm, mt, K, mu, mv, mw, mx, my, mz int32
	var mA, g1, g2, g3, mB, mC, dn, do, g4, mD, mE, g5, g6, g7, g8, g9 int32
	var ha, hb, aA, mF, mG, mH, dp, mI, mJ, mK, mL, mM, mN, mO, dq, mP int32
	var mQ, hc, mR, hd, F, mS, dr, he, mT, mU, hf, mV, mW, mX, hg, hh int32
	var hi, hj, ds, hk, mY, mZ, dt, du, hl, hm, hn, dv, ho, hp, U, m0 int32
	var V, m1, m2, m3, hq, hr, m4, m5, m6, hs, ht, m7, m8, m9, na, hu int32
	var hv, nb, nc, dw, hw, nd, ne, nf, L, ng, c, bb, hx, hy, nh, hz int32
	var ni, hA, bc, hB, nj, bd, hC, nk, N, nl, nm, hD, nn, dx, dy, be int32
	var hE, no, np, dz, hF, nq, W, hG, nr, ns, nt, nu, E, u, B, t int32
	var dA, x, hH, nv, C, bf, nw, nx, dB, ny, hI, dC, dD, bg, hJ, nz int32
	var hK, hL, dE, dF, bh, hM, nA, hN, hO, dG, dH, dI, hP, nB, aB, dJ int32
	var dK, hQ, nC, dL, dM, H, hR, nD, hS, hT, nE, dN, dO, X, hU, nF int32
	var hV, dP, hW, nG, dQ, dR, dS, hX, nH, hY, dT, dU, nI, dV, hZ, nJ int32
	var h0, nK, nL, h1, nM, bi, dW, h2, dX, h3, h4, h5, nN, dY, h6, nO int32
	var h7, h8, h9, bj, nP, dZ, ia, d0, d1, d2, bk, ib, d3, d4, nQ, ic int32
	var id, ie, d5, d6, ig, ih, ii, d7, ij, ik, d8, nR, d9, il, ea, eb int32
	var ec, bl, im, ed, ee, in, bm, bn, ef, io, eg, eh, ip, nS, iq, nT int32
	var Y, Z, aa, ab, nU, ir, is, ei, ej, ek, it, nV, iu, el, em, en int32
	var iv, nW, nX, aC, nY, iw, bo, eo, ix, aD, nZ, n0, aE, ep, aF, bp int32
	var eq, er, n1, es, et, bq, iy, n2, eu, ev, br, iz, n3, bs, ew, bt int32
	var ac, iA, iB, n4, ex, ey, ez, iC, n5, iD, iE, iF, iG, n6, iH, iI int32
	var iJ, n7, bu, bv, o, ad, n8, n9, oa, eA, ob, aG, eB, oc, od, oe int32
	var of, og, iK, oh, eC, iL, iM, iN, oi, oj, ok, ol, om, on, oo, op int32
	var oq, O, iO, or, bw, ae, P, af, ag, ah, os, iP, ot, ou, iQ, ov int32
	var ow, iR, ox, oy, iS, iT, oz, ai, oA, oB, iU, oC, eD, eE, eF, iV int32
	var oD, oE, oF, eG, I, J, iW, iX, eH, iY, oG, oH, iZ, i0, i1, oI int32
	var aH, i2, i3, oJ, oK, i4, oL, eI, eJ, aj, i5, oM, i6, oN, oO, oP int32
	var i7, oQ, oR, i8, eK, oS, eL, i9, eM, ja, oT, oU, jb, oV, eN, eO int32
	var oW, jc, jd, je, eP, aI, bx, by, oX, oY, bz, jf, oZ, o0, eQ, eR int32
	var bA, G, eS, jg, jh, eT, o1, ji, eU, eV, bB, jj, o2, eW, eX, aJ int32
	var jk, o3, jl, jm, o4, o5, aK, eY, aL, eZ, jn, jo, p, ak, o6, o7 int32
	var o8, e0, o9, aM, e1, pa, pb, pc, pd, pe, jp, pf, e2, jq, jr, js int32
	var pg, ph, pi, pj, pk, pl, pm, pn, po, Q, jt, pp, ju, pq, e3, e4 int32
	var bC, jv, pr, jw, e5, jx, jy, ps, jz, pt, pu, bD, pv, jA, pw, jB int32
	var jC, px, D, jD, y, r, jE, jF, e6, e7, e8, e9, fa, fb, fc, py int32
	var jG, pz, pA, pB, pC, jH, pD, jI, pE, jJ, jK, bE, pF, pG, bF, jL int32
	var pH, pI, pJ, pK, aN, aO, pL, g, l, h, j, n, k, pM, pN, pO int32
	var pP, pQ, pR, pS, fd, pT, pU, fe, pV, pW, jM, pX, pY, pZ, jN, p0 int32
	var jO, p1, jP, p2, p3, p4, ff, jQ, p5, jR, p6, p7, jS, p8, p9, qa int32
	var bG, bH, bI, jT, jU, qb, qc, aP int32
	var qd, jV, qe, qf, qg, jW, qh, bJ, aQ, qi, qj, qk, jX, ql, jY, qm int64
	var qn, qo int64
	_, _, _, _, _, _, _, _ = mq, mM, nQ, oR, oS, pz, pX, qb
	fg = 0
	jZ = m.G0
	d = jZ - 80
	m.G0 = d
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(bK-3) <= 4294967293 {
		goto ak
	}
	bL = l0 + 48
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if j1 == 6 {
		goto al
	}
	fi = 1
	m.StepsLeft = b - 1
	fj = Fn708(m, bL, fi)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	if fj != 0 {
		R = fj
		goto F
	}
	fk = 9
	fl = fi
	fm = bL
	fn = 4
am:
	m.StepsLeft = b - 1
	Fn691(m, fk, fl, 0, fn, fm)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	aP = d
n:
	m.G0 = aP + 80
	m.StepsLeft = b
	return
F:
	if l2 == 0 {
		goto G
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	m.StepsLeft = b - 1
	j6 = Fn23713(m, R+16)
	a = m.M
	b = m.StepsLeft
	if j5 == j6 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn698(m, 1, 8498287, 0)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	aP = d
	goto n
ak:
	fh = 1
	m.StepsLeft = b - 1
	Fn690(m, fh, 2)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 == 0 {
		fk = fh
		fl = fg
		fm = fg
		fn = 0
		goto am
	}
a:
	m.StepsLeft = b
	return
al:
	j2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	R = j2
	goto F
G:
	fo = l0 - -64
	if bK != 1 {
		goto an
	}
	bM = 0
ao:
	if bK != 2 {
		aS = bM
		goto H
	}
	m.StepsLeft = b - 1
	fp = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if j9 == 10 {
		goto ap
	}
	al = bM
aq:
	m.StepsLeft = b - 1
	Fn4699(m, al)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(al))) = fp
	aS = al
H:
	if l2 != 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	kg = Fn944(m, R)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	e = kg
as:
	if e == 0 {
		goto at
	}
	i = 0
	am = R + 16
	ki = m.G0
	s = ki - 80
	m.G0 = s
	q = s + 68
	m.StepsLeft = b - 1
	kj = Fn3177(m, e, q, 3)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj != 3 {
		goto au
	}
	bN = q
	bO = 9704198
	fr = 3
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if fs == ft {
		goto aw
	}
	fv = fs - ft
ax:
	if fv == 0 {
		goto ay
	}
	bQ = q
	bR = 9704213
	fw = 3
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if fx == fy {
		goto aA
	}
	fA = fx - fy
aB:
	if fA == 0 {
		goto aC
	}
	bT = q
	bU = 9704216
	fB = 3
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if fC == fD {
		goto aE
	}
	fF = fC - fD
aF:
	if fF == 0 {
		goto aG
	}
	bX = q
	bY = 9704207
	fH = 3
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if fI == fJ {
		goto aI
	}
	fL = fI - fJ
aJ:
	if fL == 0 {
		goto aK
	}
	b0 = q
	b1 = 9704210
	fM = 3
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if fN == fO {
		goto aM
	}
	fQ = fN - fO
aN:
	if fQ == 0 {
		goto aO
	}
	b3 = q
	b4 = 9704201
	fR = 3
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fS == fT {
		goto aQ
	}
	fV = fS - fT
aR:
	if fV == 0 {
		goto aS
	}
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if kq == 19778 {
		goto aT
	}
	b6 = q
	b7 = 9704224
	fW = 3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if fX == fY {
		goto aV
	}
	f0 = fX - fY
aW:
	if f0 == 0 {
		goto aX
	}
	f1 = s + 71
	b9 = q
	ca = 9704239
	f2 = 3
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if f3 == f4 {
		goto aZ
	}
	f6 = f3 - f4
a0:
	if f6 == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	ku = Fn3177(m, e, f1, 1)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	if ku != 1 {
		goto a2
	}
	kx = *(*int32)(unsafe.Add(a, uint32(q)))
	if kx == 2771273 {
		goto a3
	}
	ky = *(*int32)(unsafe.Add(a, uint32(q)))
	if ky == 704662861 {
		goto a4
	}
	kz = *(*int32)(unsafe.Add(a, uint32(q)))
	if kz == 1297239878 {
		goto a5
	}
	kA = *(*int32)(unsafe.Add(a, uint32(q)))
	if kA == 65536 {
		goto a6
	}
	f7 = s + 72
	m.StepsLeft = b - 1
	cc = Fn3177(m, e, f7, 8)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if cc != 8 {
		goto I
	}
	cd = q
	ce = 9704227
	f8 = 12
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if f9 == ga {
		goto a8
	}
	gc = f9 - ga
a9:
	if gc != 0 {
		goto I
	}
	f = 10
c:
	m.G0 = s + 80
	switch f {
	case 0:
		bG = l1
		bH = d
		bI = e
		goto o
	case 1:
		goto ba
	case 2:
		goto bb
	case 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto bf
	case 7:
		goto bg
	case 8:
		goto bh
	case 9:
		goto bi
	case 10:
		goto J
	default:
	case 13:
		goto bj
	case 14:
		goto bk
	case 15:
		goto bl
	case 16:
		goto bm
	case 17:
		goto bn
	case 18:
		goto bo
	case 19:
		goto K
	case 20:
		goto bp
	}
	pz = 46095960
	pA = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if pA&4 != 0 {
		goto bq
	}
	jI = *(*int32)(unsafe.Add(a, _consts[1]))
	pE = *(*int32)(unsafe.Add(a, _consts[2]))
	jJ = jI + (pE|f)<<2
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if jK == -1 {
		goto u
	}
	bE = jK + jI
	pF = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if f == pF {
		goto bs
	}
bt:
	jJ = bE + 12
	goto br
an:
	bM = fo
	goto ao
bu:
	m.StepsLeft = b - 1
	kc = Fn803(m, aR, fp)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc == -1 {
		aP = d
		goto n
	}
	aS = aR + 8
	goto H
ap:
	aR = *(*int32)(unsafe.Add(a, uint32(fo)))
	ka = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	if ka != 0 {
		goto bu
	}
	al = aR + 8
	goto aq
ar:
	fq = 0
	m.StepsLeft = b - 1
	ke = Fn3211(m, R+16, 8797458, 24, fq, fq)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	e = ke
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aP = d
	goto n
au:
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = am
	m.StepsLeft = b - 1
	Fn23443(m, 0, 8, 9009321, s - -64)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	f = i
	goto c
aw:
	bP = 1
	fu = fr - bP
	if fu != 0 {
		bN = bN + bP
		bO = bO + bP
		fr = fu
		goto av
	}
	fv = 0
	goto ax
ay:
	f = 1
	goto c
aA:
	bS = 1
	fz = fw - bS
	if fz != 0 {
		bQ = bQ + bS
		bR = bR + bS
		fw = fz
		goto az
	}
	fA = 0
	goto aB
aC:
	f = 2
	goto c
aE:
	bV = 1
	fE = fB - bV
	if fE != 0 {
		bT = bT + bV
		bU = bU + bV
		fB = fE
		goto aD
	}
	fF = 0
	goto aF
aG:
	m.StepsLeft = b - 1
	km = Fn3177(m, e, s+71, 5)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if km != 5 {
		goto bv
	}
	qd = *(*int64)(unsafe.Add(a, uint32(q)))
	if qd == 727905341920923785 {
		f = 3
		goto c
	}
	bW = 0
	m.StepsLeft = b - 1
	Fn23443(m, bW, 2, 8588717, bW)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	f = bW
	goto c
bv:
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	fG = 0
	m.StepsLeft = b - 1
	Fn23443(m, fG, 8, 9009321, s)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	f = fG
	goto c
aI:
	bZ = 1
	fK = fH - bZ
	if fK != 0 {
		bX = bX + bZ
		bY = bY + bZ
		fH = fK
		goto aH
	}
	fL = 0
	goto aJ
aK:
	f = 4
	goto c
aM:
	b2 = 1
	fP = fM - b2
	if fP != 0 {
		b0 = b0 + b2
		b1 = b1 + b2
		fM = fP
		goto aL
	}
	fQ = 0
	goto aN
aO:
	f = 13
	goto c
aQ:
	b5 = 1
	fU = fR - b5
	if fU != 0 {
		b3 = b3 + b5
		b4 = b4 + b5
		fR = fU
		goto aP
	}
	fV = 0
	goto aR
aS:
	f = 5
	goto c
aT:
	f = 6
	goto c
aV:
	b8 = 1
	fZ = fW - b8
	if fZ != 0 {
		b6 = b6 + b8
		b7 = b7 + b8
		fW = fZ
		goto aU
	}
	f0 = 0
	goto aW
aX:
	f = 9
	goto c
bw:
	kY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kY == 1346520407 {
		goto bx
	}
	gj = 0
by:
	f = gj
	goto c
aZ:
	cb = 1
	f5 = f2 - cb
	if f5 != 0 {
		b9 = b9 + cb
		ca = ca + cb
		f2 = f5
		goto aY
	}
	f6 = 0
	goto a0
a1:
	m.StepsLeft = b - 1
	kr = Fn3177(m, e, f1, 9)
	a = m.M
	b = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if kr == 9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = am
	m.StepsLeft = b - 1
	Fn23443(m, 0, 8, 9009321, s+16)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	f = i
	goto c
a2:
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = am
	m.StepsLeft = b - 1
	Fn23443(m, 0, 8, 9009321, s+48)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	f = i
	goto c
a3:
	f = 7
	goto c
a4:
	f = 8
	goto c
a5:
	f = 14
	goto c
a6:
	f = 17
	goto c
I:
	gd = 0
	m.StepsLeft = b - 1
	kC = Fn3190(m, e, gd, gd)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if kC != 0 {
		goto L
	}
	m.StepsLeft = b - 1
	kE = Fn2149(m, e)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if kE == 0 {
		goto L
	}
	f = 19
	goto c
a8:
	cf = 1
	gb = f8 - cf
	if gb != 0 {
		cd = cd + cf
		ce = ce + cf
		f8 = gb
		goto a7
	}
	gc = 0
	goto a9
L:
	if cc != 8 {
		goto M
	}
	kG = *(*int32)(unsafe.Add(a, uint32(f7)))
	if kG != 1887007846 {
		goto M
	}
	cg = 20
	kH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kH == 828795245 {
		f = cg
		goto c
	}
	ge = s + 76
	kI = *(*int32)(unsafe.Add(a, uint32(ge)))
	if kI == 1667851624 {
		f = cg
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ge)))
	if kJ == 2020173160 {
		f = cg
		goto c
	}
M:
	m.StepsLeft = b - 1
	kK = Fn2155(m, e, 0, 1)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if kK != 0 {
		goto bz
	}
	if cc != 8 {
		goto bA
	}
	m.StepsLeft = b - 1
	kN = Fn2156(m, e, 0)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	if kN != 0 {
		goto bB
	}
	kP = *(*int32)(unsafe.Add(a, _consts[3]))
	kQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = 0
	S = kQ
	ch = kP
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ch == 0 {
		goto bD
	}
	kR = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if kR&4 != 0 {
		goto bE
	}
	kS = *(*int32)(unsafe.Add(a, uint32(S)+16))
	gg = aT
	gh = kS
	gi = S + 24
bF:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(S)+8)))
	if kT != 0 {
		goto bG
	}
bH:
	aT = gg
	S = gi
	ch = ch - 1
	goto bC
bz:
	f = 15
	goto c
bA:
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = am
	gf = 0
	m.StepsLeft = b - 1
	Fn23443(m, gf, 8, 9009321, s+32)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	f = gf
	goto c
bB:
	f = 16
	goto c
bD:
	f = 0
	goto c
bE:
	gg = aT + 1
	gh = aT
	gi = S + 16
	goto bF
bG:
	kU = *(*int32)(unsafe.Add(a, uint32(S)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	m.StepsLeft = b - 1
	kW = m.T0[kV].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if kW == 0 {
		f = gh
		goto c
	}
	goto bH
bx:
	gj = 18
	goto by
N:
	m.StepsLeft = b - 1
	qb = Fn3171(m, jU, 3)
	a = m.M
	b = m.StepsLeft
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	aP = jT
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = 2
	jT = bH
	jU = bI
	goto N
b:
	if h == 0 {
		bG = g
		bH = j
		bI = n
		goto o
	}
	m.StepsLeft = b - 1
	pM = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = pM
	pO = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	Fn748(m, g, 0, pO)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn748(m, g, 1, pQ)
	a = m.M
	b = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn748(m, g, 2, k)
	a = m.M
	b = m.StepsLeft
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fd != 0 {
		goto bI
	}
bJ:
	fe = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fe != 0 {
		goto bK
	}
bL:
	qo = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(j))) = qo
	jM = j + 16
	m.StepsLeft = b - 1
	pX = Fn903(m, jM, 41, 9005729, j)
	a = m.M
	b = m.StepsLeft
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn751(m, g, 3, jM)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
p:
	jN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if jN != 0 {
		goto bM
	}
bN:
	jO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if jO != 0 {
		goto bO
	}
bP:
	if l != 0 {
		goto bQ
	}
	if int32(base.Ui32(int32(2091007))>>(uint(k)%32))&1&base.B2i32(uint32(k) <= 20) == 0 {
		goto bR
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[4])))
	ff = p4
O:
	jQ = ff
bS:
	m.StepsLeft = b - 1
	Fn745(m, g, 8692057, 4, jQ)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jR != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn745(m, g, 8448319, 10, 8409837)
	a = m.M
	b = m.StepsLeft
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
bU:
	jS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if jS != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn745(m, g, 8448307, 11, 8409837)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
P:
	m.StepsLeft = b - 1
	Fn4982(m, h)
	a = m.M
	b = m.StepsLeft
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	jT = j
	jU = n
	goto N
k:
	m.StepsLeft = b - 1
	Fn4982(m, aN)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	g = l1
	l = i
	h = aO
	j = d
	n = e
	k = f
	goto b
v:
	aN = a2
	aO = 0
	goto k
w:
	g = l1
	l = i
	h = 0
	j = d
	n = e
	k = f
	goto b
K:
	nf = m.G0
	L = nf - 112
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	ng = m.G0
	c = ng - 416
	m.G0 = c
	bb = L + 72
	if bb != 0 {
		goto bW
	}
bX:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 738
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = 737
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = L + 4
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = hx
	base.MemoryFill(m, c+8, hx, int32(296))
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hy = Fn2129(m, 0, c+312, -1, c+308, c+336)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if hy != 0 {
		r = hy
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+352))
	ni = *(*int32)(unsafe.Add(a, uint32(c)+340))
	if ni == 1635018093 {
		goto bZ
	}
	m.StepsLeft = b - 1
	jC = Fn2130(m, c+312, hz)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	if jC == 0 {
		goto bY
	}
	r = jC
d:
	jE = 3
	if r == jE {
		goto b0
	}
	jF = jE
b1:
	if 3 <= uint32(r) {
		e6 = l1
		e7 = i
		e8 = d
		e9 = e
		fa = f
		fb = jF
		goto Q
	}
	e6 = l1
	e7 = i
	e8 = d
	e9 = e
	fa = f
	fb = 1
Q:
	m.G0 = c + 416
	if fb == 0 {
		goto b2
	}
	jG = 0
b3:
	m.G0 = L + 112
	g = e6
	l = e7
	h = jG
	j = e8
	n = e9
	k = fa
	goto b
bp:
	hw = 0
	m.StepsLeft = b - 1
	nd = Fn3190(m, e, hw, hw)
	a = m.M
	b = m.StepsLeft
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	if nd != 0 {
		bG = l1
		bH = d
		bI = e
		goto o
	}
	goto K
bo:
	ds = 0
	hk = d + 16
	m.StepsLeft = b - 1
	mY = Fn3177(m, e, hk, 18)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	if mY != 18 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	dt = hk
	du = 9704247
	hl = 3
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if hm == hn {
		goto b5
	}
	hp = hm - hn
b6:
	if hp != 0 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	m0 = base.B2i32(U != 76)
	if base.B2i32(base.B2i32(U == 32)|base.B2i32(U == 88) == 0)&m0 != 0 {
		g = l1
		l = i
		h = ds
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	V = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	if U != 88 {
		goto b7
	}
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	na = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	hu = 16
	hv = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = m9 | na<<(uint(hu)%32) + hv
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+31)))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	dw = nb | nc<<(uint(hu)%32) + hv
R:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = dw
b8:
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = 8
	g = l1
	l = i
	h = V
	j = d
	n = e
	k = f
	goto b
bn:
	dq = 0
	m.StepsLeft = b - 1
	mP = Fn3177(m, e, d+16, 2)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if mP != 2 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if hc != 0 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	hd = mR | hc<<8
	if hd == 0 {
		g = l1
		l = i
		h = dq
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	F = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	dr = hd
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr <= 0 {
		goto S
	}
	he = 16
	m.StepsLeft = b - 1
	mT = Fn3177(m, e, d+he, he)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	if mT != 16 {
		goto S
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	mV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if uint32(mV) <= uint32(hf) {
		goto ca
	}
cb:
	dr = dr - 1
	goto b9
bm:
	m.StepsLeft = b - 1
	mM = Fn2156(m, e, d+16)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	mO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = l1
	l = i
	h = mO
	j = d
	n = e
	k = f
	goto b
bl:
	m.StepsLeft = b - 1
	dp = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dp
	m.StepsLeft = b - 1
	mJ = Fn2155(m, e, d+16, 0)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if mJ != 0 {
		g = l1
		l = i
		h = dp
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	Fn4982(m, dp)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto w
bk:
	K = 0
	m.StepsLeft = b - 1
	mu = Fn3177(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	if mu != 8 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	mw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if mw != 1296190537 {
		goto cc
	}
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	my = Fn3177(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my != 8 {
		goto w
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	g1 = mA << 24
	if g1 < 0 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+22)))
	dn = g3 | (mB<<16 | mC<<8 | g1)
	if g3&1 != 0 {
		goto cd
	}
	do = dn
ce:
	g4 = 16711935
	if base.I32_rotr(g2, int32(24))&g4|base.I32_rotr(g2&g4, int32(8)) == 1112361028 {
		goto cf
	}
	m.StepsLeft = b - 1
	mG = Fn3190(m, e, do, 1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	if mG == 0 {
		goto l
	}
	g = l1
	l = i
	h = K
	j = d
	n = e
	k = f
	goto b
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dl = Fn2163(m, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ml = Fn3177(m, e, d+16, 4)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if ml != 4 {
		goto x
	}
	if dl == 1 {
		goto w
	}
	mn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if mn != 1664249962 {
		goto cg
	}
	m.StepsLeft = b - 1
	mq = Fn3190(m, e, 3, 1)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g0 = Fn2162(m, e)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	if g0 != 0 {
		g = l1
		l = i
		h = g0
		j = d
		n = e
		k = f
		goto b
	}
x:
	dm = 0
	m.StepsLeft = b - 1
	Fn23443(m, dm, 2, 8617660, dm)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	g = l1
	l = i
	h = dm
	j = d
	n = e
	k = f
	goto b
bi:
	m.StepsLeft = b - 1
	mi = Fn2162(m, e)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	g = l1
	l = i
	h = mi
	j = d
	n = e
	k = f
	goto b
bh:
	m.StepsLeft = b - 1
	mg = Fn2161(m, e, 1)
	a = m.M
	b = m.StepsLeft
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	g = l1
	l = i
	h = mg
	j = d
	n = e
	k = f
	goto b
bg:
	m.StepsLeft = b - 1
	me = Fn2161(m, e, 0)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	g = l1
	l = i
	h = me
	j = d
	n = e
	k = f
	goto b
bf:
	dh = 0
	m.StepsLeft = b - 1
	l3 = Fn3190(m, e, 11, 1)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if l3 != 0 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	gW = 16
	m.StepsLeft = b - 1
	l5 = Fn3177(m, e, d+gW, gW)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	if l5 != 16 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ba == 12 {
		goto ch
	}
	if base.B2i32(ba&2147483631 != 108)&base.B2i32(65 <= uint32(ba))|base.B2i32(ba < 13) != 0 {
		g = l1
		l = i
		h = dh
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	dj = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dj))) = mc
	gX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	gY = gX >> 31
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = gX ^ gY - gY
	md = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	dk = dj
	gZ = md
ci:
	*(*int32)(unsafe.Add(a, uint32(dk)+16)) = gZ
	g = l1
	l = i
	h = dk
	j = d
	n = e
	k = f
	goto b
be:
	gR = 0
	m.StepsLeft = b - 1
	lV = Fn3190(m, e, 11, 1)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV != 0 {
		g = l1
		l = i
		h = gR
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	lX = Fn3177(m, e, d+16, 8)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX != 8 {
		g = l1
		l = i
		h = gR
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	dg = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = 16711935
	gT = 8
	gU = 24
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = base.I32_rotr(gS&a9, gT) | base.I32_rotr(gS, gU)&a9
	gV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(dg))) = base.I32_rotr(gV&a9, gT) | base.I32_rotr(gV, gU)&a9
	g = l1
	l = i
	h = dg
	j = d
	n = e
	k = f
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 64
	a1 = 0
	m.StepsLeft = b - 1
	ls = Fn3190(m, e, 5, 1)
	a = m.M
	b = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if ls != 0 {
		g = l1
		l = i
		h = a1
		j = d
		n = e
		k = f
		goto b
	}
	gC = d + 16
	m.StepsLeft = b - 1
	lu = Fn3177(m, e, gC, 64)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	if lu != 64 {
		g = l1
		l = i
		h = a1
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	z = Fn5038(m, 1, 65)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lx = Fn2148(m, z, d+12, gC, 64)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if lx != 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	cM = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	cN = 0
	cP = 4
	cQ = 0
	av = cN
	cO = cP
	w = cQ
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if av != 5 {
		goto cm
	}
	a5 = w + 5
	gJ = a5 + w
	if uint32(gJ) < uint32(a5) {
		goto cn
	}
	gK = gJ
co:
	cS = a5
	cU = w - 1
	cW = 0
	aw = cS
	cT = cU
	cV = cW
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw != gK {
		goto cq
	}
	a6 = 5
	gL = a6 + w
	if uint32(gL) < uint32(a6) {
		goto cr
	}
	gM = gL
cs:
	cY = a6
	c0 = w - 1
	c2 = 0
	ax = cY
	cZ = c0
	c1 = c2
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != gM {
		goto cu
	}
	lR = base.I32_div_u_s(cV-c1, int32(20))
	*(*int32)(unsafe.Add(a, uint32(cM))) = lR
	a7 = w*3 + 5
	gN = a7 + w
	if uint32(gN) < uint32(a7) {
		goto cv
	}
	gO = gN
cw:
	c4 = a7
	c6 = w - 1
	c8 = 0
	ay = c4
	c5 = c6
	c7 = c8
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay != gO {
		goto cy
	}
	a8 = w<<1 + 5
	gP = a8 + w
	if uint32(gP) < uint32(a8) {
		goto cz
	}
	gQ = gP
cA:
	da = a8
	dc = w - 1
	de = 0
	az = da
	db = dc
	dd = de
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az != gQ {
		goto cC
	}
	lU = base.I32_div_u_s(c7-dd, int32(20))
	*(*int32)(unsafe.Add(a, uint32(cM)+4)) = lU
	aN = z
	aO = cM
	goto k
bd:
	gt = 0
	m.StepsLeft = b - 1
	lg = Fn3190(m, e, 5, 1)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	if lg != 0 {
		g = l1
		l = i
		h = gt
		j = d
		n = e
		k = f
		goto b
	}
	T = d + 16
	m.StepsLeft = b - 1
	li = Fn3177(m, e, T, 32)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if li != 32 {
		g = l1
		l = i
		h = gt
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	aW = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ci = 0
	ck = 4
	cl = 0
	ao = ci
	cj = ck
	v = cl
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != 5 {
		goto cE
	}
	aX = v + 5
	gu = aX + v
	if uint32(gu) < uint32(aX) {
		goto cF
	}
	gv = gu
cG:
	cn = aX
	cp = v - 1
	cr = 0
	ap = cn
	co = cp
	cq = cr
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != gv {
		goto cI
	}
	aY = 5
	gw = aY + v
	if uint32(gw) < uint32(aY) {
		goto cJ
	}
	gx = gw
cK:
	ct = aY
	cv = v - 1
	cx = 0
	aq = ct
	cu = cv
	cw = cx
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq != gx {
		goto cM
	}
	lo = base.I32_div_u_s(cq-cw, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aW))) = lo
	aZ = v*3 + 5
	gy = aZ + v
	if uint32(gy) < uint32(aZ) {
		goto cN
	}
	gz = gy
cO:
	cz = aZ
	cB = v - 1
	cD = 0
	ar = cz
	cA = cB
	cC = cD
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar != gz {
		goto cQ
	}
	a0 = v<<1 + 5
	gA = a0 + v
	if uint32(gA) < uint32(a0) {
		goto cR
	}
	gB = gA
cS:
	cF = a0
	cH = v - 1
	cJ = 0
	as = cF
	cG = cH
	cI = cJ
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as != gB {
		goto cU
	}
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = 0
	lr = base.I32_div_u_s(cC-cI, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = lr
	g = l1
	l = i
	h = aW
	j = d
	n = e
	k = f
	goto b
bc:
	gn = 0
	m.StepsLeft = b - 1
	la = Fn3190(m, e, 8, 1)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	if la != 0 {
		g = l1
		l = i
		h = gn
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	lc = Fn3177(m, e, d+16, 9)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if uint32(lc) < 9 {
		g = l1
		l = i
		h = gn
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	aU = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = lf
	gp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = 16711935
	gq = 8
	gr = 24
	*(*int32)(unsafe.Add(a, uint32(aU))) = base.I32_rotr(gp&aV, gq) | base.I32_rotr(gp, gr)&aV
	gs = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = base.I32_rotr(gs&aV, gq) | base.I32_rotr(gs, gr)&aV
	g = l1
	l = i
	h = aU
	j = d
	n = e
	k = f
	goto b
bb:
	if aS != 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	k8 = Fn2159(m, e, 0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	g = l1
	l = i
	h = k8
	j = d
	n = e
	k = f
	goto b
ba:
	gk = 0
	m.StepsLeft = b - 1
	kZ = Fn3190(m, e, 3, 1)
	a = m.M
	b = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	if kZ != 0 {
		g = l1
		l = i
		h = gk
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	k1 = Fn3177(m, e, d+16, 5)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if k1 != 5 {
		g = l1
		l = i
		h = gk
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	an = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = 3
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(an))) = k4
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = k5
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	gm = 7
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = int32(uint32(base.I32_extend8_s(gl))>>(uint(gm)%32)) & (gl&gm + 1)
	g = l1
	l = i
	h = an
	j = d
	n = e
	k = f
	goto b
cV:
	m.StepsLeft = b - 1
	k6 = Fn2159(m, e, aS)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	g = l1
	l = i
	h = k6
	j = d
	n = e
	k = f
	goto b
cE:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ao)>>3)))))
	cm = 1
	ci = ao + cm
	ck = cj - cm
	cl = int32(int64(int32(uint32(ll)>>(uint((ao^-1)&7)%32))&cm<<(uint(cj)%32)) + int64(v))
	ao = ci
	cj = ck
	v = cl
	goto cD
cF:
	gv = aX
	goto cG
cI:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ap)>>3)))))
	cs = 1
	cn = ap + cs
	cp = co - cs
	cr = int32(int64(int32(uint32(lm)>>(uint((ap^-1)&7)%32))&cs<<(uint(co)%32)) + int64(cq))
	ap = cn
	co = cp
	cq = cr
	goto cH
cJ:
	gx = aY
	goto cK
cM:
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(aq)>>3)))))
	cy = 1
	ct = aq + cy
	cv = cu - cy
	cx = int32(int64(int32(uint32(ln)>>(uint((aq^-1)&7)%32))&cy<<(uint(cu)%32)) + int64(cw))
	aq = ct
	cu = cv
	cw = cx
	goto cL
cN:
	gz = aZ
	goto cO
cQ:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(ar)>>3)))))
	cE = 1
	cz = ar + cE
	cB = cA - cE
	cD = int32(int64(int32(uint32(lp)>>(uint((ar^-1)&7)%32))&cE<<(uint(cA)%32)) + int64(cC))
	ar = cz
	cA = cB
	cC = cD
	goto cP
cR:
	gB = a0
	goto cS
cU:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(as)>>3)))))
	cK = 1
	cF = as + cK
	cH = cG - cK
	cJ = int32(int64(int32(uint32(lq)>>(uint((as^-1)&7)%32))&cK<<(uint(cG)%32)) + int64(cI))
	as = cF
	cG = cH
	cI = cJ
	goto cT
cj:
	m.StepsLeft = b - 1
	lz = Fn3190(m, e, 8, 0)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	if lz != 0 {
		aN = z
		aO = a1
		goto k
	}
	m.StepsLeft = b - 1
	A = Fn3196(m, e, -1)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	if A == 0 {
		aN = z
		aO = a1
		goto k
	}
	a2 = 0
	gD = 1
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a3 = gD << 1
	if uint32(int32(base.Ui32(int32(-1))>>(uint(base.I32_ctz(a3))%32))) < uint32(gE) {
		goto cX
	}
	gF = a3 * gE
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = gF
	m.StepsLeft = b - 1
	at = Fn5047(m, a2, 1, gF, 0)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	if at == 0 {
		goto cY
	}
	lH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	m.StepsLeft = b - 1
	cL = Fn2148(m, at, d+8, A+16, lH)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if 32767 < a3 {
		au = at
		a4 = cL
		goto T
	}
	if cL == -5 {
		a2 = at
		gD = a3
		goto cW
	}
	au = at
	a4 = cL
T:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if lJ&64 != 0 {
		goto U
	}
	lK = *(*int32)(unsafe.Add(a, uint32(A)))
	gH = lK - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gH
	if gH != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn4982(m, A)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
U:
	if a4 != 0 {
		goto V
	}
	gI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if gI == 0 {
		goto V
	}
	base.MemoryCopy(m, z, au, gI)
V:
	if au != 0 {
		goto cZ
	}
c0:
	if a4 != 0 {
		aN = z
		aO = 0
		goto k
	}
	goto ck
cX:
	au = a2
	a4 = -4
	goto T
cY:
	m.StepsLeft = b - 1
	Fn4982(m, z)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if lE&64 != 0 {
		goto v
	}
	lF = *(*int32)(unsafe.Add(a, uint32(A)))
	gG = lF - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gG
	if gG != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn4982(m, A)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto v
cZ:
	m.StepsLeft = b - 1
	Fn4982(m, au)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto c0
cm:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(av)>>3)))))
	cR = 1
	cN = av + cR
	cP = cO - cR
	cQ = int32(int64(int32(uint32(lO)>>(uint((av^-1)&7)%32))&cR<<(uint(cO)%32)) + int64(w))
	av = cN
	cO = cP
	w = cQ
	goto cl
cn:
	gK = a5
	goto co
cq:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(aw)>>3)))))
	cX = 1
	cS = aw + cX
	cU = cT - cX
	cW = int32(int64(int32(uint32(lP)>>(uint((aw^-1)&7)%32))&cX<<(uint(cT)%32)) + int64(cV))
	aw = cS
	cT = cU
	cV = cW
	goto cp
cr:
	gM = a6
	goto cs
cu:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(ax)>>3)))))
	c3 = 1
	cY = ax + c3
	c0 = cZ - c3
	c2 = int32(int64(int32(uint32(lQ)>>(uint((ax^-1)&7)%32))&c3<<(uint(cZ)%32)) + int64(c1))
	ax = cY
	cZ = c0
	c1 = c2
	goto ct
cv:
	gO = a7
	goto cw
cy:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(ay)>>3)))))
	c9 = 1
	c4 = ay + c9
	c6 = c5 - c9
	c8 = int32(int64(int32(uint32(lS)>>(uint((ay^-1)&7)%32))&c9<<(uint(c5)%32)) + int64(c7))
	ay = c4
	c5 = c6
	c7 = c8
	goto cx
cz:
	gQ = a8
	goto cA
cC:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(az)>>3)))))
	df = 1
	da = az + df
	dc = db - df
	de = int32(int64(int32(uint32(lT)>>(uint((az^-1)&7)%32))&df<<(uint(db)%32)) + int64(dd))
	az = da
	db = dc
	dd = de
	goto cB
ch:
	m.StepsLeft = b - 1
	di = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	*(*int32)(unsafe.Add(a, uint32(di))) = l8
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = l9
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	dk = di
	gZ = ma
	goto ci
cg:
	if dl <= 0 {
		goto x
	}
	m.StepsLeft = b - 1
	mo = Fn3190(m, e, dl-8, 1)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if mo == 0 {
		goto J
	}
	goto x
cc:
	mx = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if mx != 541934160 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	goto l
cd:
	if dn == 2147483647 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	do = dn + 1
	goto ce
cf:
	if uint32(do) < 9 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	m.StepsLeft = b - 1
	mD = Fn3177(m, e, d+16, 9)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	if mD != 9 {
		g = l1
		l = i
		h = K
		j = d
		n = e
		k = f
		goto b
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	g6 = 8
	g7 = base.I32_extend16_s(g5<<(uint(g6)%32) | int32(uint32(g5)>>(uint(g6)%32)))
	if g7 <= 0 {
		goto l
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	g9 = 8
	ha = base.I32_extend16_s(g8<<(uint(g9)%32) | int32(uint32(g8)>>(uint(g9)%32)))
	if ha <= 0 {
		goto l
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if 31 < uint32((hb-1)&255) {
		goto l
	}
	m.StepsLeft = b - 1
	aA = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = hb
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ha
	*(*int32)(unsafe.Add(a, uint32(aA))) = g7
	g = l1
	l = i
	h = aA
	j = d
	n = e
	k = f
	goto b
c1:
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if hg != 0 {
		goto c2
	}
	hh = 256
c3:
	*(*int32)(unsafe.Add(a, uint32(F))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if hi != 0 {
		goto c4
	}
	hj = 256
c5:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = hj
	g = l1
	l = i
	h = F
	j = d
	n = e
	k = f
	goto b
S:
	goto c1
ca:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int32)(unsafe.Add(a, uint32(F))) = mW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = hf
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = mX
	goto cb
c2:
	hh = hg
	goto c3
c4:
	hj = hi
	goto c5
b5:
	dv = 1
	ho = hl - dv
	if ho != 0 {
		dt = dt + dv
		du = du + dv
		hl = ho
		goto b4
	}
	hp = 0
	goto b6
b7:
	if U == 76 {
		m6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
		hs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
		ht = 1
		*(*int32)(unsafe.Add(a, uint32(V))) = m6 | hs&63<<8 + ht
		m7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
		m8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
		dw = m7<<2 | int32(uint32(hs)>>6) | m8&15<<10 + ht
		goto R
	}
	if U != 32 {
		goto b8
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+30)))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+31)))
	hq = 63
	hr = 8
	*(*int32)(unsafe.Add(a, uint32(V))) = m2 | m3&hq<<(uint(hr)%32)
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+33)))
	dw = m4 | m5&hq<<(uint(hr)%32)
	goto R
bW:
	base.MemoryFill(m, bb, int32(0), int32(40))
	goto bX
W:
	r = 2
	goto d
e:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(x)
	r = y
	goto d
m:
	y = 2
	goto e
f:
	jD = 0
	if base.B2i32(bb == jD)|D == jD {
		goto c6
	}
	if D != 0 {
		r = D
		goto d
	}
c7:
	e6 = l1
	e7 = i
	e8 = d
	e9 = e
	fa = f
	fb = 0
	goto Q
X:
	D = 0
	goto f
c8:
	D = 2
	goto f
Y:
	goto c8
bZ:
	hA = c + 273
	bc = hz
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hB = Fn2129(m, 1, c+312, bc, c+308, c+356)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if hB != 0 {
		r = hB
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if bd != 1717924457 {
		goto da
	}
	oX = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+59)) = uint8(oX)
	oY = *(*int32)(unsafe.Add(a, uint32(c)+372))
	bz = oY
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bz == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	jf = Fn2129(m, 2, c+312, bz, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	if jf != 0 {
		bD = jf
		goto y
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if o0 == 1735223652 {
		goto dc
	}
	ps = *(*int32)(unsafe.Add(a, uint32(c)+412))
	m.StepsLeft = b - 1
	jz = Fn2130(m, c+312, ps)
	a = m.M
	b = m.StepsLeft
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	if jz != 0 {
		bD = jz
		goto y
	}
dd:
	pu = *(*int32)(unsafe.Add(a, uint32(c)+396))
	bz = bz - pu
	goto db
de:
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if pw != 0 {
		goto df
	}
	jB = 4
dg:
	r = jB
	goto d
g:
	pv = *(*int32)(unsafe.Add(a, uint32(c)+356))
	jA = bc - pv
	if jA != 0 {
		bc = jA
		goto c9
	}
	goto de
da:
	if bd != 1718511977 {
		goto dh
	}
	oy = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+58)) = uint8(oy)
	iS = 4
	iT = *(*int32)(unsafe.Add(a, uint32(c)+372))
	oz = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if oz != 0 {
		goto di
	}
	ai = 2
dj:
	if uint32(iT) < uint32(ai) {
		r = iS
		goto d
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	iU = m.T0[oB].(func(*base.Module, int32, int32) int32)(m, oA, ai)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if iU == 0 {
		goto W
	}
	qi = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qi + base.I64_extend_i32_u(ai)
	eD = iU
	eE = ai
	eF = 0
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eE != 0 {
		goto dl
	}
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	eG = iT - ai
	I = oF
	J = oE
	iW = eF + 1
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = iW - 1
	if iX != 0 {
		goto dn
	}
	jd = I
	je = J
do:
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(je)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(jd)
	goto g
dh:
	if bd != 1886548073 {
		goto dp
	}
	np = *(*int32)(unsafe.Add(a, uint32(c)+372))
	dz = np
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hF = Fn2129(m, 2, c+312, dz, c+308, c+376)
	a = m.M
	b = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if hF != 0 {
		bw = hF
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+392))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if hG != 1634562153 {
		goto dr
	}
	is = 4
	if uint32(W) < uint32(is) {
		D = is
		goto f
	}
	ei = 2
	ej = *(*int32)(unsafe.Add(a, uint32(c)+312))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	it = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, 4)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	if it == 0 {
		D = ei
		goto f
	}
	iu = 4
	el = it
	em = iu
	en = 0
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if em != 0 {
		goto dt
	}
	nX = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if nX != 0 {
		goto du
	}
	aC = 2
dv:
	nY = *(*int32)(unsafe.Add(a, uint32(c)+388))
	iw = 1
	bo = nY & iw
	eo = aC | iw
	if bo != 0 {
		goto dw
	}
	ix = -129
dx:
	qh = *(*int64)(unsafe.Add(a, uint32(c)+328))
	aD = bo + 1
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+109)))
	aE = iu
	ep = nZ
	aF = n0
	bp = 0
	bJ = qh + 4
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == en {
		goto dz
	}
	if base.B2i32(bp == 32)|base.B2i32(31 < uint32(aF&255)) != 0 {
		goto dA
	}
	eq = aE + eo
	if uint32(W) < uint32(eq) {
		goto Z
	}
	m.StepsLeft = b - 1
	er = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, eo)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	if er == 0 {
		D = ei
		goto f
	}
	es = er
	et = aC
	bq = 0
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if et != 0 {
		goto dC
	}
	eu = er + aC
	ev = 1
	br = 0
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ev != 0 {
		goto dE
	}
	bs = 0
	ew = ep
	bt = eq
	ac = aF
	aQ = bJ + base.I64_extend_i32_u(eo)
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs != br {
		goto dG
	}
	aE = br*aD + eq
	ep = ew
	aF = ac
	bp = bp + 1
	bJ = aQ
	goto dy
dH:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+372))
	m.StepsLeft = b - 1
	iR = Fn2130(m, c+312, ow)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if iR != 0 {
		r = iR
		goto d
	}
	goto g
dI:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = jV
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(be)
	ot = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ot)
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(N)
	ou = *(*int32)(unsafe.Add(a, uint32(c)+372))
	m.StepsLeft = b - 1
	iQ = Fn2130(m, c+312, ou-N)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	if iQ != 0 {
		r = iQ
		goto d
	}
	goto g
dp:
	if bd != 1836345712 {
		goto dH
	}
	hC = 4
	nk = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if nk != 0 {
		goto dJ
	}
	N = 2
dK:
	if uint32(bc) < uint32(N) {
		r = hC
		goto d
	}
	jV = *(*int64)(unsafe.Add(a, uint32(c)+328))
	nl = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nm = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	hD = m.T0[nm].(func(*base.Module, int32, int32) int32)(m, nl, N)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	if hD == 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jV + base.I64_extend_i32_u(N)
	dx = hD
	dy = N
	be = 0
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dy != 0 {
		goto dM
	}
	if uint32(be) <= 255 {
		goto dI
	}
	r = 3
	goto d
dJ:
	N = hC
	goto dK
dM:
	hE = 1
	no = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	dx = dx + hE
	dy = dy - hE
	be = no | be<<8
	goto dL
q:
	os = *(*int32)(unsafe.Add(a, uint32(c)+376))
	iP = dz - os
	if iP != 0 {
		dz = iP
		goto dq
	}
	goto g
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ah)
	if P != 1 {
		r = P
		goto d
	}
	goto q
Z:
	D = 4
	goto f
z:
	if bw != 1 {
		r = bw
		goto d
	}
	goto g
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bv)
	o = c + 8
	ad = 1
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if n8 == 0 {
		O = ad
		goto i
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+166)))
	if n9 == 0 {
		O = ad
		goto i
	}
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+264)))
	if oa == 0 {
		O = ad
		goto i
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+49)))
	if eA == 0 {
		goto aa
	}
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(o)+52)))
	aG = c + 61
	eB = ob
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eB == 0 {
		goto aa
	}
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	if oc != eA {
		goto ab
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(aG+2))))
	if od != 1 {
		goto ab
	}
	oe = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(oe)
	of = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(o)+25)) = uint8(of)
aa:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if og != 0 {
		goto A
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if iK == 0 {
		goto ac
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+101)))
	eC = c + 109
	iL = oh + 1
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = iL - 1
	if iM == 0 {
		goto ac
	}
	iN = eC + 2
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(eC+1))))
	if oi != iK {
		eC = iN
		iL = iM
		goto dO
	}
	oj = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(oj)
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	*(*uint8)(unsafe.Add(a, uint32(o)+25)) = uint8(ok)
A:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	m.StepsLeft = b - 1
	oo = Fn2134(m, o, on, 0)
	a = m.M
	b = m.StepsLeft
	if oo != 0 {
		O = ad
		goto i
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if op != 0 {
		goto dP
	}
dQ:
	O = 0
i:
	if O == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	iO = Fn2130(m, c+312, W-bu)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	if iO == 0 {
		goto q
	}
	bw = iO
	goto z
dA:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(aF)
	bu = aE
	bv = 1
	goto r
dz:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = bJ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(aF)
	bu = aE
	bv = ep
	goto r
dR:
	m.StepsLeft = b - 1
	iJ = Fn2130(m, c+312, W)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	if iJ != 0 {
		bw = iJ
		goto z
	}
	goto q
dr:
	if hG != 1868787817 {
		goto dR
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+174)))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	E = nt
	u = nr
	B = 1
	t = nu
	dA = W
	x = ns
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hH = Fn2129(m, 3, c+312, dA, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	if hH != 0 {
		ae = E
		P = hH
		af = u
		ag = t
		ah = x
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+412))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if bf != 1127315041 {
		goto dT
	}
	h0 = 4
	if uint32(C) < 3 {
		y = h0
		goto e
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	h1 = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, nK, 3)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if h1 == 0 {
		goto m
	}
	qg = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qg + 3
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+2)))
	if bi&96 == 32 {
		y = h0
		goto e
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if base.B2i32(7 < uint32(dW))|base.B2i32(255 < uint32(B)) == 0 {
		goto dU
	}
	dY = 1
dV:
	m.StepsLeft = b - 1
	h6 = Fn2130(m, c+312, C-3)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if h6 != 0 {
		ae = dY
		P = h6
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = dY
	Z = u
	aa = t
	ab = x
s:
	nU = *(*int32)(unsafe.Add(a, uint32(c)+396))
	ir = dA - nU
	if ir != 0 {
		E = Y
		u = Z
		B = B + 1
		t = aa
		dA = ir
		x = ab
		goto dS
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(c)+174)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(ab)
	goto q
dW:
	m.StepsLeft = b - 1
	iq = Fn2130(m, c+312, C)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if iq != 0 {
		ae = E
		P = iq
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = E
	Z = u
	aa = t
	ab = x
	goto s
dX:
	if uint32(C) < 29 {
		bm = 0
		bn = t
		goto B
	}
	h7 = 2
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+312))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	bj = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, h8, 29)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if bj == 0 {
		y = h7
		goto e
	}
	jW = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jW + 29
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if base.B2i32(dZ == 0)|base.B2i32(dZ != ia) != 0 {
		d3 = dZ
		d4 = ia
		goto ad
	}
	d0 = bj + 1
	d1 = 8559852
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if bk == 0 {
		d3 = bk
		d4 = d2
		goto ad
	}
	ib = 1
	if bk == d2 {
		d0 = d0 + ib
		d1 = d1 + ib
		goto dY
	}
	d3 = bk
	d4 = d2
ad:
	if d3-d4 == 0 {
		goto dZ
	}
	ie = -29
	if uint32(C) < 44 {
		bm = ie
		bn = t
		goto B
	}
	d5 = bj
	d6 = 8807385
	ig = 29
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	if ih == ii {
		goto d1
	}
	ik = ih - ii
d2:
	if ik != 0 {
		bm = ie
		bn = t
		goto B
	}
	m.StepsLeft = b - 1
	d8 = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, h8, 15)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if d8 == 0 {
		y = h7
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jW + 44
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	il = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if base.B2i32(d9 == 0)|base.B2i32(d9 != il) != 0 {
		ed = d9
		ee = il
		goto ae
	}
	ea = d8 + 1
	eb = 8807415
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if bl == 0 {
		ed = bl
		ee = ec
		goto ae
	}
	im = 1
	if bl == ec {
		ea = ea + im
		eb = eb + im
		goto d3
	}
	ed = bl
	ee = ec
ae:
	if ed-ee != 0 {
		goto d4
	}
	in = 1
d5:
	bm = -44
	bn = in
B:
	ef = E
	io = bm
	eg = bn
	eh = x
d6:
	m.StepsLeft = b - 1
	ip = Fn2130(m, c+312, io+C)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	if ip == 0 {
		Y = ef
		Z = u
		aa = eg
		ab = eh
		goto s
	}
	ae = ef
	P = ip
	af = u
	ag = eg
	ah = eh
	goto h
dT:
	if bf == 1131967841 {
		goto dX
	}
	if bf != 1769498992 {
		goto d7
	}
	aB = 4
	if C == 0 {
		y = aB
		goto e
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	hQ = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if hQ == 0 {
		goto m
	}
	qf = *(*int64)(unsafe.Add(a, uint32(c)+328))
	dL = hQ
	dM = 1
	H = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dM != 0 {
		goto d9
	}
	if H == 0 {
		y = aB
		goto e
	}
	hS = H + 1
	if uint32(C) < uint32(hS) {
		y = aB
		goto e
	}
	m.StepsLeft = b - 1
	hT = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if hT == 0 {
		goto m
	}
	dN = hT
	dO = 1
	X = 0
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO != 0 {
		goto eb
	}
	if X == 0 {
		y = aB
		goto e
	}
	hV = 1
	dP = hV
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dP == H {
		goto ed
	}
	m.StepsLeft = b - 1
	hW = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, dJ, 1)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if hW == 0 {
		goto m
	}
	dQ = hW
	dR = 1
	dS = 0
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dR != 0 {
		goto ef
	}
	if dS != X {
		y = aB
		goto e
	}
	hY = dP + 1
	if hY != 34 {
		dP = hY
		goto ec
	}
	y = 3
	goto e
d7:
	if bf != 1701868393 {
		goto dW
	}
	if uint32(C) < 8 {
		goto eg
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c)+312))
	nx = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	dB = m.T0[nx].(func(*base.Module, int32, int32) int32)(m, nw, 8)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	if dB == 0 {
		goto m
	}
	qe = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qe + 8
	hI = 4
	dC = dB
	dD = hI
	bg = 0
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dD != 0 {
		goto ei
	}
	hK = 0
	hL = 4
	dE = dB + hL
	dF = hL
	bh = hK
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dF != 0 {
		goto ek
	}
	if base.B2i32(bg == hK)|base.B2i32(bh == 0) != 0 {
		y = hI
		goto e
	}
	hN = 255
	hO = u & hN
	if base.B2i32(7 < uint32(hO))|base.B2i32(uint32(hN) < uint32(B)) == 0 {
		goto el
	}
	dH = 1
	dI = u
em:
	m.StepsLeft = b - 1
	hP = Fn2130(m, c+312, C-8)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	if hP != 0 {
		ae = dH
		P = hP
		af = dI
		ag = t
		ah = x
		goto h
	}
	Y = dH
	Z = dI
	aa = t
	ab = x
	goto s
eg:
	y = 4
	goto e
ei:
	hJ = 1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	dC = dC + hJ
	dD = dD - hJ
	bg = nz | bg<<8
	goto eh
ek:
	hM = 1
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dE = dE + hM
	dF = dF - hM
	bh = nA | bh<<8
	goto ej
el:
	dG = c + 176 + hO*12
	*(*int32)(unsafe.Add(a, uint32(dG)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = bg
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(B)
	dH = E
	dI = u + 1
	goto em
d9:
	hR = 1
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	dL = dL + hR
	dM = dM - hR
	H = nD | H<<8
	goto d8
eb:
	hU = 1
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dN = dN + hU
	dO = dO - hU
	X = nF | X<<8
	goto ea
ed:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qf + base.I64_extend_i32_u(H-hV) + 2
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	if base.B2i32(7 < uint32(dT))|base.B2i32(255 < uint32(B|H|X)) == 0 {
		goto en
	}
	dV = 1
eo:
	m.StepsLeft = b - 1
	hZ = Fn2130(m, c+312, C-hS)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if hZ != 0 {
		ae = dV
		P = hZ
		af = u
		ag = t
		ah = x
		goto h
	}
	Y = dV
	Z = u
	aa = t
	ab = x
	goto s
ef:
	hX = 1
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	dQ = dQ + hX
	dR = dR - hX
	dS = nH | dS<<8
	goto ee
en:
	dU = hA + dT*3
	*(*uint8)(unsafe.Add(a, uint32(dU)+2)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(dU)+1)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(B)
	nI = dT + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(nI)
	dV = E
	goto eo
dU:
	h2 = 3
	dX = hA + dW*h2
	if bi&16 != 0 {
		goto ep
	}
	h3 = h2
eq:
	*(*uint8)(unsafe.Add(a, uint32(dX)+2)) = uint8(h3)
	if bi&32 != 0 {
		goto er
	}
	h4 = 10
es:
	if bi&64 != 0 {
		goto et
	}
	h5 = 8
eu:
	*(*uint8)(unsafe.Add(a, uint32(dX)+1)) = uint8(h5)
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(B)
	nN = dW + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+272)) = uint8(nN)
	dY = E
	goto dV
ep:
	h3 = 1
	goto eq
er:
	h4 = 12
	goto es
et:
	h5 = h4
	goto eu
dZ:
	nQ = base.B2i32(uint32(B) < 256)
	if uint32(B) < 256 {
		goto ev
	}
	ic = 1
ew:
	if uint32(B) < 256 {
		goto ex
	}
	id = x
ey:
	ef = ic
	io = -29
	eg = t
	eh = id
	goto d6
ev:
	ic = E
	goto ew
ex:
	id = B
	goto ey
d1:
	d7 = 1
	ij = ig - d7
	if ij != 0 {
		d5 = d5 + d7
		d6 = d6 + d7
		ig = ij
		goto d0
	}
	ik = 0
	goto d2
d4:
	in = t
	goto d5
dt:
	iv = 1
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	el = el + iv
	em = em - iv
	en = nW | en<<8
	goto ds
du:
	aC = 4
	goto dv
dw:
	ix = -32769
	goto dx
dC:
	iy = 1
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	es = es + iy
	et = et - iy
	bq = n2 | bq<<8
	goto dB
dE:
	iz = 1
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	eu = eu + iz
	ev = ev - iz
	br = n3 | br<<8
	goto dD
af:
	bs = bs + 1
	ew = iH
	bt = bt + aD
	ac = iI
	aQ = base.I64_extend_i32_u(aD) + aQ
	goto dF
ez:
	iH = 1
	iI = ac
	goto af
eA:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = aQ
	n6 = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(n6)
	bu = bt
	bv = 1
	goto r
eB:
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(c)+109)) = uint8(ac)
	bu = aE + (aC | bo<<5 + 33)
	bv = 1
	goto r
dG:
	if bs == 32 {
		goto eB
	}
	iA = ac & 255
	if 31 < uint32(iA) {
		goto eA
	}
	if uint32(W) < uint32(bt+bo+1) {
		goto Z
	}
	m.StepsLeft = b - 1
	iB = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, ej, aD)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	if iB == 0 {
		D = ei
		goto f
	}
	ex = iB
	ey = aD
	ez = 0
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ey != 0 {
		goto eD
	}
	iD = ez & ix
	iE = 255
	if base.B2i32(uint32(iE) < uint32(iD))|base.B2i32(uint32(iE) < uint32(bq)) != 0 {
		goto ez
	}
	iF = 1
	iG = c + 110 + iA<<(uint(iF)%32)
	*(*uint8)(unsafe.Add(a, uint32(iG)+1)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(iG))) = uint8(iD)
	iH = ew
	iI = ac + iF
	goto af
eD:
	iC = 1
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	ex = ex + iC
	ey = ey - iC
	ez = n5 | ez<<8
	goto eC
ab:
	aG = aG + 3
	eB = eB - 1
	goto dN
ac:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(o)+50)))
	if ol == 0 {
		O = ad
		goto i
	}
	if eA == 0 {
		goto A
	}
	om = int32(*(*uint8)(unsafe.Add(a, uint32(o)+51)))
	if om == 0 {
		O = ad
		goto i
	}
	goto A
dP:
	oq = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = oq + 1
	goto dQ
di:
	ai = iS
	goto dj
dl:
	iV = 1
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	eD = eD + iV
	eE = eE - iV
	eF = oD | eF<<8
	goto dk
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+57)) = uint8(by)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bx)
	if aI != 1 {
		r = aI
		goto d
	}
	goto g
C:
	r = eP
	goto d
dn:
	eH = c + 312
	m.StepsLeft = b - 1
	iY = Fn2129(m, 2, eH, eG, c+308, c+396)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	if iY != 0 {
		aI = iY
		bx = I
		by = J
		goto t
	}
	oH = *(*int32)(unsafe.Add(a, uint32(c)+400))
	if oH == 1701211753 {
		goto eE
	}
	oU = *(*int32)(unsafe.Add(a, uint32(c)+412))
	m.StepsLeft = b - 1
	jb = Fn2130(m, c+312, oU)
	a = m.M
	b = m.StepsLeft
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	if jb != 0 {
		aI = jb
		bx = I
		by = J
		goto t
	}
	eN = I
	eO = J
eF:
	oW = *(*int32)(unsafe.Add(a, uint32(c)+396))
	jc = eG - oW
	if jc != 0 {
		eG = jc
		I = eN
		J = eO
		iW = iX
		goto dm
	}
	jd = eN
	je = eO
	goto do
eE:
	iZ = 4
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+412))
	i1 = 2
	oI = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if oI == i1 {
		goto eG
	}
	aH = iZ
eH:
	i2 = aH + 6
	if uint32(i0) < uint32(i2) {
		eP = iZ
		goto C
	}
	i3 = 2
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oK = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	i4 = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, oJ, aH)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	if i4 == 0 {
		eP = i3
		goto C
	}
	qj = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qj + base.I64_extend_i32_u(aH)
	eI = i4
	eJ = aH
	aj = 0
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eJ != 0 {
		goto eJ
	}
	m.StepsLeft = b - 1
	i6 = Fn2130(m, eH, 2)
	a = m.M
	b = m.StepsLeft
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if i6 != 0 {
		aI = i6
		bx = I
		by = J
		goto t
	}
	oO = *(*int32)(unsafe.Add(a, uint32(c)+312))
	oP = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	i7 = m.T0[oP].(func(*base.Module, int32, int32) int32)(m, oO, 4)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	if i7 == 0 {
		eP = i3
		goto C
	}
	qk = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = qk + 4
	oR = base.B2i32(uint32(aj) < 256)
	if uint32(aj) < 256 {
		goto eK
	}
	i8 = 1
eL:
	eK = *(*int32)(unsafe.Add(a, uint32(i7)))
	oS = base.B2i32(eK == 1885433204)
	if eK == 1885433204 {
		goto eM
	}
	eL = I
eN:
	if uint32(aj) < 256 {
		goto eO
	}
	i9 = J
eP:
	if eK == 1885433204 {
		goto eQ
	}
	eM = J
eR:
	m.StepsLeft = b - 1
	ja = Fn2130(m, eH, i0-i2)
	a = m.M
	b = m.StepsLeft
	oT = m.ExcPending
	if oT != 0 {
		goto a
	}
	if ja == 0 {
		eN = eL
		eO = eM
		goto eF
	}
	aI = ja
	bx = eL
	by = eM
	goto t
eG:
	aH = i1
	goto eH
eJ:
	i5 = 1
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	eI = eI + i5
	eJ = eJ - i5
	aj = oM | aj<<8
	goto eI
eK:
	i8 = I
	goto eL
eM:
	eL = i8
	goto eN
eO:
	i9 = aj
	goto eP
eQ:
	eM = i9
	goto eR
eS:
	if bD != 1 {
		r = bD
		goto d
	}
	goto g
y:
	goto eS
dc:
	eQ = 4
	eR = *(*int32)(unsafe.Add(a, uint32(c)+412))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if bA != 0 {
		goto eT
	}
	G = 2
eU:
	eS = G + 2
	if uint32(eR) < uint32(eS) {
		D = eQ
		goto f
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+312))
	jh = *(*int32)(unsafe.Add(a, uint32(c)+316))
	m.StepsLeft = b - 1
	eT = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, jg, eS)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if eT == 0 {
		goto Y
	}
	if bA != 0 {
		goto eV
	}
	ji = -36
eW:
	eU = eT
	eV = G
	bB = 0
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eV != 0 {
		goto eY
	}
	eW = eT + G
	eX = 2
	aJ = 0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eX != 0 {
		goto e0
	}
	if bA != 0 {
		goto e1
	}
	jX = 1
e2:
	if bA != 0 {
		goto e3
	}
	jl = 1
e4:
	jm = 2
	ql = *(*int64)(unsafe.Add(a, uint32(c)+328))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aK = 0
	eY = G<<1 + jm
	aL = o5
	eZ = o4
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == aJ {
		goto e6
	}
	if aK != 16 {
		goto e7
	}
	jn = ji
	jo = 1
	jY = base.I64_extend_i32_u(G << 4)
e8:
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(jo)
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = jY + (ql + base.I64_extend_i32_u(eS))
	p = c + 8
	ak = 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if o6 == 0 {
		Q = ak
		goto j
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+166)))
	if o7 == 0 {
		Q = ak
		goto j
	}
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+264)))
	if o8 == 0 {
		Q = ak
		goto j
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+49)))
	if e0 == 0 {
		goto ag
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+52)))
	aM = c + 61
	e1 = o9
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e1 == 0 {
		goto ag
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(aM+1))))
	if pa != e0 {
		goto ah
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(aM+2))))
	if pb != 1 {
		goto ah
	}
	pc = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(pc)
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(p)+25)) = uint8(pd)
ag:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if pe != 0 {
		goto D
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if jp == 0 {
		goto ai
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+101)))
	e2 = c + 109
	jq = pf + 1
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = jq - 1
	if jr == 0 {
		goto ai
	}
	js = e2 + 2
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(e2+1))))
	if pg != jp {
		e2 = js
		jq = jr
		goto fa
	}
	ph = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+24)) = uint8(ph)
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	*(*uint8)(unsafe.Add(a, uint32(p)+25)) = uint8(pi)
D:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	m.StepsLeft = b - 1
	pm = Fn2134(m, p, pl, 0)
	a = m.M
	b = m.StepsLeft
	if pm != 0 {
		Q = ak
		goto j
	}
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if pn != 0 {
		goto fb
	}
fc:
	Q = 0
j:
	if Q == 0 {
		goto X
	}
	m.StepsLeft = b - 1
	jt = Fn2130(m, c+312, jn+eR)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	if jt == 0 {
		goto dd
	}
	bD = jt
	goto y
eT:
	G = eQ
	goto eU
eV:
	ji = -70
	goto eW
eY:
	jj = 1
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	eU = eU + jj
	eV = eV - jj
	bB = o2 | bB<<8
	goto eX
e0:
	jk = 1
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	eW = eW + jk
	eX = eX - jk
	aJ = o3 | aJ<<8
	goto eZ
e1:
	jX = 2
	goto e2
e3:
	jl = 2
	goto e4
e7:
	if uint32(eR) < uint32(eY) {
		D = eQ
		goto f
	}
	m.StepsLeft = b - 1
	ju = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, jg, G)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	if ju == 0 {
		goto Y
	}
	e3 = ju
	e4 = G
	bC = 0
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e4 != 0 {
		goto fe
	}
	if base.B2i32(255 < uint32(bB))|base.B2i32(255 < uint32(bC)) != 0 {
		goto aj
	}
	jw = aL & 255
	if 15 < uint32(jw) {
		goto aj
	}
	e5 = c + 61 + jw*3
	*(*uint8)(unsafe.Add(a, uint32(e5)+2)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(e5)+1)) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(bC)
	jx = aL + 1
	jy = eZ
ff:
	aK = aK + 1
	eY = eY + G
	aL = jx
	eZ = jy
	goto e5
e6:
	jn = (aJ^-1)<<(uint(jl)%32) - jm
	jo = eZ
	jY = base.I64_extend_i32_u(aJ) << (uint(jX) % 64)
	goto e8
ah:
	aM = aM + 3
	e1 = e1 - 1
	goto e9
ai:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+50)))
	if pj == 0 {
		Q = ak
		goto j
	}
	if e0 == 0 {
		goto D
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+51)))
	if pk == 0 {
		Q = ak
		goto j
	}
	goto D
fb:
	po = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = po + 1
	goto fc
aj:
	jx = aL
	jy = 1
	goto ff
fe:
	jv = 1
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	e3 = e3 + jv
	e4 = e4 - jv
	bC = pr | bC<<8
	goto fd
df:
	jB = 3
	goto dg
c6:
	base.MemoryCopy(m, bb, c+16, int32(40))
	goto c7
b0:
	jF = 2
	goto b1
b2:
	m.StepsLeft = b - 1
	fc = Fn5038(m, 1, 24)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	qm = *(*int64)(unsafe.Add(a, uint32(L)+72))
	*(*int64)(unsafe.Add(a, uint32(fc))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(L)+80))
	*(*int64)(unsafe.Add(a, uint32(fc)+16)) = qn
	jG = fc
	goto b3
fg:
	if bF == 0 {
		bG = l1
		bH = d
		bI = e
		goto o
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bF)))
	pH = *(*int32)(unsafe.Add(a, uint32(jL)+16))
	m.StepsLeft = b - 1
	pI = m.T0[pH].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	pK = *(*int32)(unsafe.Add(a, uint32(jL)))
	g = l1
	l = pK
	h = pI
	j = d
	n = e
	k = f
	goto b
E:
	goto fg
u:
	bF = 0
	goto E
bq:
	pB = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(pB) <= uint32(f) {
		goto u
	}
	pC = *(*int32)(unsafe.Add(a, _consts[1]))
	jH = pC + f<<4
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+8)))
	if pD != 0 {
		bF = jH
		goto E
	}
	goto u
bs:
	pG = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	if pG == 0 {
		bF = bE
		goto E
	}
	goto bt
bI:
	pT = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	if pT != 2 {
		goto p
	}
	pU = int32(*(*uint16)(unsafe.Add(a, uint32(fd)+16)))
	if pU != 30832 {
		goto p
	}
	goto bJ
bK:
	pV = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	if pV != 2 {
		goto p
	}
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(fe)+16)))
	if pW != 30832 {
		goto p
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn740(m, g, 8473559, 4, jN)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn740(m, g, 8493035, 8, jO)
	a = m.M
	b = m.StepsLeft
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	goto bP
bQ:
	jQ = l
	goto bS
bR:
	m.StepsLeft = b - 1
	jP = Fn4626(m, 46095960, k)
	a = m.M
	b = m.StepsLeft
	if jP != 0 {
		p2 = *(*int32)(unsafe.Add(a, uint32(jP)))
		p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
		ff = p3
		goto O
	}
	ff = 8610988
	goto O
bT:
	m.StepsLeft = b - 1
	Fn744(m, g, 8448319, 10, jR)
	a = m.M
	b = m.StepsLeft
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn744(m, g, 8448307, 11, jS)
	a = m.M
	b = m.StepsLeft
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto P
	goto P
}
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ba, hJ, f, d1, am, d2, bM, d3, bN, bO, d4, hK, d5, bb, bP, d6 int32
	var bQ, bR, d7, hL, d8, bc, bS, d9, bT, bU, ea, hM, eb, bd, hN, ec int32
	var hO, g, hP, hQ, hR, hS, hT, hU, ed, h, hV, bV, ee, bW, bX, ef int32
	var hW, eg, be, eh, ei, hX, hY, ej, ek, hZ, el, h0, h1, em, h2, h3 int32
	var h4, bY, h5, en, h6, h7, h8, h9, ia, ib, ic, id, aL, ie, ig, ab int32
	var ih, eo, ii, ep, bZ, eq, ij, an, er, ik, aM, il, bf, es, ao, et int32
	var im, eu, in, ev, ew, io, ip, b0, b1, ex, ey, iq, ir, is, it, i int32
	var b2, iu, k, ap, ez, n, eA, eB, b3, eC, Q, ac, eD, aq, ar, eE int32
	var eF, eG, iv, eH, iw, z, ix, b4, eI, eJ, iy, aN, iz, iA, A, iB int32
	var b5, eK, eL, iC, e, s, b6, iD, d, iE, iF, l, b7, bg, b8, iG int32
	var eM, eN, iH, aO, iI, eO, aP, iJ, eP, b9, iK, iL, ca, iM, iN, cb int32
	var eQ, eR, iO, cc, cd, eS, iP, eT, eU, eV, iQ, iR, eW, iS, t, eX int32
	var eY, ce, iT, cf, iU, eZ, aQ, iV, e0, cg, iW, iX, ch, iY, iZ, i0 int32
	var as, ci, e1, e2, e3, i1, i2, e4, i3, i4, i5, e5, aR, i6, e6, cj int32
	var i7, i8, ck, i9, ja, jb, cl, e7, V, e8, e9, jc, fa, jd, fb, je int32
	var cm, fc, fd, aS, cn, fe, ff, co, cp, fg, fh, fi, fj, bh, cq, fk int32
	var jf, jg, jh, cr, ji, fl, jj, jk, jl, jm, jn, fm, R, fn, aT, jo int32
	var fo, cs, jp, jq, ct, jr, js, jt, cu, cv, fp, fq, fr, ju, cw, cx int32
	var fs, ft, jv, jw, jx, jy, bi, fu, fv, bj, p, B, bk, jz, jA, fw int32
	var cy, jB, jC, cz, jD, jE, jF, at, cA, fx, fy, fz, jG, fA, jH, jI int32
	var fB, cB, jJ, jK, cC, jL, jM, jN, cD, cE, fC, fD, fE, jO, fF, fG int32
	var cF, cG, fH, fI, jP, fJ, fK, cH, bl, jQ, fL, jR, jS, fM, fN, cI int32
	var fO, jT, jU, jV, bm, jW, fP, W, fQ, aU, jX, fR, cJ, jY, jZ, cK int32
	var j0, j1, j2, cL, cM, fS, fT, fU, j3, cN, cO, fV, fW, j4, j5, j6 int32
	var fX, ad, j7, j8, fY, j9, ka, fZ, f0, f1, f2, kb, f3, f4, f5, au int32
	var av, bn, f6, kc, kd, ke, kf, C, kg, kh, f7, ki, kj, kk, c, kl int32
	var f8, f9, ga, gb, km, gc, kn, aV, ko, gd, kp, ge, bo, ae, af, D int32
	var u, bp, X, v, aW, kq, gf, j, kr, gg, ag, ks, cP, cQ, cR, kt int32
	var gh, aX, ku, gi, cS, kv, kw, cT, kx, ky, aw, gj, gk, bq, cU, cV int32
	var br, cW, kz, kA, gl, aY, kB, gm, cX, kC, kD, cY, kE, kF, aZ, gn int32
	var bs, gp, ah, bt, cZ, ax, gq, gr, kG, gs, a0, kH, gt, c0, kI, kJ int32
	var c1, kK, kL, ay, c2, gu, gv, gw, kM, gx, a1, kN, gy, c3, kO, kP int32
	var c4, kQ, kR, az, gz, gA, bu, gB, c5, bv, c6, kS, kT, gC, a2, kU int32
	var gD, c7, kV, kW, c8, kX, kY, aA, gE, gF, bw, gG, c9, da, gH, a3 int32
	var kZ, gI, db, k0, k1, dc, k2, k3, aB, gJ, gK, dd, gL, k4, de, df int32
	var gM, q, w, x, y, r, gN, gO, k5, a4, gP, gQ, dg, k6, gR, gS int32
	var Y, ai, bx, k7, gT, k8, k9, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, la, lb, dt, lc, ld, gU, le, lf, lg, aj, aC, aD, by int32
	var lh, gV, bz, gW, ak, du, gX, gY, li, lj, gZ, dv, g0, g1, g2, g3 int32
	var g4, lk, bA, bB, a5, g5, dw, ll, lm, g6, ln, lo, aE, lp, g7, dx int32
	var dy, dz, dA, g8, bC, g9, ha, lq, dB, hb, hc, lr, hd, ls, he, lt int32
	var lu, dC, hf, lv, hg, hh, hi, hj, lw, lx, hk, bD, bE, hl, ly, lz int32
	var hm, lA, lB, lC, hn, E, F, G, H, I, J, K, L, N, O, P int32
	var lD, dD, lE, lF, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, al, aF int32
	var aG, a6, aH, aI, S, aJ, ho, lG, lH, lI, hp, dO, lJ, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, dP, lS, Z, aK, aa, o, T, hq, a7, lT, dQ int32
	var hr, dR, dS, hs, lU, ht, bF, hu, lV, lW, U, lX, dT, hv, dU, dV int32
	var hw, lY, hx, bG, lZ, dW, hy, dX, dY, hz, l4, hA, bH, l5, l6, l7 int32
	var hB, bI, hC, l8, l9, hD, hE, ma, hF, mb, mc, a8, a9 int32
	var hG, dZ, d0, bJ, bK, bL, hH, hI, md, me, mf int64
	_, _, _ = hX, lV, l8
	ba = 0
	hJ = m.G0
	f = hJ - 48
	m.G0 = f
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if d1 != 0 {
		goto ad
	}
ae:
	hO = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	g = m.T0[hO].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if g == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	hG = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hG
	*(*int64)(unsafe.Add(a, uint32(g))) = hG
	ed = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ed != 0 {
		goto ag
	}
ah:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ei
	m.StepsLeft = b - 1
	hX = Fn5879(m, f+44, ei, l2)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ej = 8696541
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ek
	m.StepsLeft = b - 1
	Fn5887(m, l0, l2, 3036, 2, ek, ej, 0, 9051917, f+16)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if el == 0 {
		Z = l0
		aK = l1
		aa = l2
		o = f
		T = g
		goto j
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[h0].(func(*base.Module, int32))(m, el)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	Z = l0
	aK = l1
	aa = l2
	o = f
	T = g
j:
	hq = *(*int32)(unsafe.Add(a, uint32(aa)+44))
	if hq == 0 {
		goto H
	}
	a7 = hq
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a7)+36))
	if lT == 0 {
		goto aj
	}
ak:
	hu = *(*int32)(unsafe.Add(a, uint32(a7)+24))
	if hu != 0 {
		a7 = hu
		goto ai
	}
H:
	U = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if U == 0 {
		a8 = o
		a9 = T
		goto l
	}
	lX = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if lX == 0 {
		bI = U
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hv = 8579971
	if dT == hv {
		goto al
	}
	if dT == 0 {
		goto am
	}
	dU = dT
	dV = hv
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if hw != lY {
		goto ao
	}
	hx = 1
	if hw != 0 {
		dU = dU + hx
		dV = dV + hx
		goto an
	}
	bG = 1
q:
	if bG == 0 {
		bI = U
		goto p
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(U)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(lZ)+8))
	hy = 8806347
	if dW == hy {
		goto ap
	}
	if dW == 0 {
		goto aq
	}
	dX = dW
	dY = hy
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if hz != l4 {
		goto as
	}
	hA = 1
	if hz != 0 {
		dX = dX + hA
		dY = dY + hA
		goto ar
	}
	bH = 1
r:
	if bH == 0 {
		bI = U
		goto p
	}
	m.StepsLeft = b - 1
	l5 = Fn5893(m, Z, U, 1)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5976(m, aK, l5)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if hB == 0 {
		a8 = o
		a9 = T
		goto l
	}
	bI = hB
p:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = hC
	m.StepsLeft = b - 1
	l8 = Fn5879(m, o+44, hC, aa)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	hD = 8979593
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o))) = hE
	m.StepsLeft = b - 1
	Fn5887(m, Z, bI, 3033, 2, hE, hD, 0, 9051273, o)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if hF == 0 {
		a8 = o
		a9 = T
		goto l
	}
	mb = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[mb].(func(*base.Module, int32))(m, hF)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	a8 = o
	a9 = T
l:
	m.G0 = a8 + 48
	m.StepsLeft = b
	return a9
ad:
	am = d1
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if d2 == 0 {
		goto au
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	d9 = 8806347
	if bS == d9 {
		goto av
	}
	if bS == 0 {
		goto aw
	}
	bT = bS
	bU = d9
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if ea != hM {
		goto ay
	}
	eb = 1
	if ea != 0 {
		bT = bT + eb
		bU = bU + eb
		goto ax
	}
	bd = 1
s:
	if bd == 0 {
		goto t
	}
az:
	m.StepsLeft = b - 1
	Fn5894(m, l0, am)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
t:
	ec = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if ec != 0 {
		am = ec
		goto at
	}
	goto ae
au:
	bM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d3 = 8745538
	if bM == d3 {
		goto aA
	}
	if bM == 0 {
		goto aB
	}
	bN = bM
	bO = d3
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if d4 != hK {
		goto aD
	}
	d5 = 1
	if d4 != 0 {
		bN = bN + d5
		bO = bO + d5
		goto aC
	}
	bb = 1
u:
	if bb != 0 {
		goto t
	}
	bP = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d6 = 8632440
	if bP == d6 {
		goto aE
	}
	if bP == 0 {
		goto aF
	}
	bQ = bP
	bR = d6
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if d7 != hL {
		goto aH
	}
	d8 = 1
	if d7 != 0 {
		bQ = bQ + d8
		bR = bR + d8
		goto aG
	}
	bc = 1
v:
	if bc == 0 {
		goto az
	}
	goto t
aA:
	bb = 1
	goto u
aB:
	bb = 0
	goto u
aD:
	bb = 0
	goto u
aE:
	bc = 1
	goto v
aF:
	bc = 0
	goto v
aH:
	bc = 0
	goto v
av:
	bd = 1
	goto s
aw:
	bd = 0
	goto s
ay:
	bd = 0
	goto s
a:
	m.StepsLeft = b
	return 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hQ + 1
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, hR, hS, hT, 16, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	a8 = f
	a9 = g
	goto l
aI:
	m.StepsLeft = b - 1
	em = Fn5489(m, h)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if em == 0 {
		goto aJ
	}
	bY = em
aK:
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	en = Fn5554(m, h5, bY, -1)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[h7].(func(*base.Module, int32))(m, bY)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	if en == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = en
	ig = *(*int32)(unsafe.Add(a, uint32(h)+20))
	m.StepsLeft = b - 1
	ab = Fn5512(m, ig)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ab != 0 {
		goto aM
	}
	i = ba
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iu = m.G0
	k = iu - 16
	m.G0 = k
	if l3 != 0 {
		goto aO
	}
	ap = 2
aP:
	ez = 0
	n = k + 12
	if n == ez {
		al = l0
		aF = l1
		aG = l2
		a6 = h
		aH = f
		aI = i
		S = g
		aJ = k
		goto m
	}
	if b2 == 0 {
		goto aQ
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if eA == 0 {
		goto aR
	}
	eB = 1
	b3 = ap | 512
	eC = eA
	Q = ez
	ac = b2
	eD = eB
	aq = ba
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = 0
	eE = eC
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = eE & 255
	if eF != 0 {
		goto aU
	}
	eH = 0
	iw = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	z = m.T0[iw].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if z == 0 {
		goto aV
	}
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = dZ
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	if i != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = i
	e = z
	s = eH
	b6 = ar + ac
aY:
	iD = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	d = m.T0[iD].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if d == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d))) = bJ
	if Q != 0 {
		goto a0
	}
	l = d
a1:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap&6 != 0 {
		goto a2
	}
	t = b7
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch eX - 9 {
	case 0, 1, 4, 23:
		goto a4
	default:
	case 37:
		goto a5
	case 38:
		goto a6
	}
	if ap&eB != 0 {
		ce = b3
		goto w
	}
	cf = eX
a7:
	switch cf&255 - 46 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
		bh = t
		cq = cf
	}
I:
	fk = cq&255 - 47
	if fk != 0 {
		goto ba
	}
	jn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fm = bh
	R = jn
bb:
	fn = *(*int32)(unsafe.Add(a, uint32(R)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if fn < aT {
		goto bc
	}
	if aT <= 0 {
		goto bd
	}
	if 178956970 < uint32(aT) {
		goto d
	}
	fo = 1
	cs = int32(uint32(aT+fo)>>(uint(fo)%32)) + aT
be:
	jp = *(*int32)(unsafe.Add(a, uint32(R)+28))
	jq = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ct = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, jp, cs*12)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if ct == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = cs
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = ct
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	jt = *(*int32)(unsafe.Add(a, uint32(R)+20))
	cu = js
	cv = jt
	fp = ct
bf:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = cv + 1
	fq = fp + cv*12
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = fr
	*(*int64)(unsafe.Add(a, uint32(fq))) = 1
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	cw = cu
	cx = base.B2i32(ju == fr)
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cx == 0 {
		goto bg
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	switch jv {
	case 0:
		goto c
	default:
	case 9, 10, 13, 32:
		goto bh
	}
k:
	m.StepsLeft = b - 1
	Fn5703(m, e)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jx != 0 {
		ad = l
		goto g
	}
	jy = *(*int32)(unsafe.Add(a, uint32(e)))
	bi = jy
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	switch fu - 9 {
	case 0, 1, 4, 23:
		goto bj
	default:
		cI = fu
	case 38:
		goto bk
	}
K:
	if cI&255 == 0 {
		goto n
	}
c:
	fX = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fX
	ad = l
g:
	bK = -1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bK
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(e))) = bK
	dh = l0
	di = l1
	dj = l2
	dk = e
	dl = ad
	dm = h
	dn = f
	do = i
	dp = g
	dq = s
	dr = n
	ds = k
L:
	la = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[la].(func(*base.Module, int32))(m, dk)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	E = dh
	F = di
	G = dj
	H = dl
	I = dm
	J = dn
	K = do
	L = dp
	N = dq
	O = dr
	P = ds
f:
	if H != 0 {
		goto bm
	}
bn:
	dD = 0
	if N == dD {
		dE = E
		dF = F
		dG = G
		dH = dD
		dI = I
		dJ = J
		dK = K
		dL = L
		dM = O
		dN = P
		goto M
	}
	lE = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[lE].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	dE = E
	dF = F
	dG = G
	dH = dD
	dI = I
	dJ = J
	dK = K
	dL = L
	dM = O
	dN = P
M:
	*(*int32)(unsafe.Add(a, uint32(dM))) = dH
	al = dE
	aF = dF
	aG = dG
	a6 = dI
	aH = dJ
	aI = dK
	S = dL
	aJ = dN
m:
	ho = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	m.G0 = aJ + 16
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = ho
	if aI != 0 {
		goto bo
	}
	hp = ho
bp:
	if hp != 0 {
		Z = al
		aK = aF
		aa = aG
		o = aH
		T = S
		goto j
	}
	dO = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	m.StepsLeft = b - 1
	Fn5896(m, al, 3037, dO, a6, 8767626, lJ, dO, dO)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	Z = al
	aK = aF
	aa = aG
	o = aH
	T = S
	goto j
ag:
	h = ed
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if hV == 0 {
		goto br
	}
bs:
	eh = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if eh != 0 {
		h = eh
		goto bq
	}
	goto ah
br:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ee = 8632440
	if bV == ee {
		goto bt
	}
	if bV == 0 {
		goto bu
	}
	bW = bV
	bX = ee
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if ef != hW {
		goto bw
	}
	eg = 1
	if ef != 0 {
		bW = bW + eg
		bX = bX + eg
		goto bv
	}
	be = 1
x:
	if be != 0 {
		goto aI
	}
	goto bs
bt:
	be = 1
	goto x
bu:
	be = 0
	goto x
bw:
	be = 0
	goto x
aJ:
	m.StepsLeft = b - 1
	h3 = Fn5074(m, 9059171)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	bY = h3
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h9 + 1
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, ia, ib, ic, 16, 0)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3037, aL, h, 8744272, aL, aL, aL)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	Z = l0
	aK = l1
	aa = l2
	o = f
	T = g
	goto j
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lL + 1
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5532(m, lM, lN, lO, 16, 0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[lQ].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	dP = 0
	m.StepsLeft = b - 1
	Fn5887(m, l0, h, 3069, 2, dP, dP, dP, 9051495, f+32)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	Z = l0
	aK = l1
	aa = l2
	o = f
	T = g
	goto j
aM:
	eo = 0
	ii = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ii != 0 {
		goto by
	}
	an = eo
bz:
	er = an << 3
	ik = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	aM = m.T0[ik].(func(*base.Module, int32) int32)(m, er|4)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	if aM == 0 {
		goto bx
	}
	if an == 0 {
		goto N
	}
	if an != 1 {
		goto bA
	}
	b1 = ba
bB:
	ex = aM + b1<<3
	ey = *(*int32)(unsafe.Add(a, uint32(ab+b1<<2)))
	iq = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	*(*int32)(unsafe.Add(a, uint32(ex))) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	*(*int32)(unsafe.Add(a, uint32(ex)+4)) = ir
N:
	*(*int32)(unsafe.Add(a, uint32(er+aM))) = 0
	is = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[is].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	i = aM
	goto aN
by:
	ep = eo
	bZ = ab + 4
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = ep + 1
	ij = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if ij != 0 {
		ep = eq
		bZ = bZ + 4
		goto bC
	}
	an = eq
	goto bz
bA:
	bf = ab
	es = ba
	ao = aM
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int32)(unsafe.Add(a, uint32(bf)))
	im = *(*int32)(unsafe.Add(a, uint32(et)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = im
	eu = 4
	in = *(*int32)(unsafe.Add(a, uint32(et)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+eu))) = in
	ev = 8
	ew = *(*int32)(unsafe.Add(a, uint32(bf+eu)))
	io = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+ev))) = io
	ip = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = ip
	b0 = es + 2
	if an&-2 != b0 {
		bf = bf + ev
		es = b0
		ao = ao + 16
		goto bD
	}
	if an&1 == 0 {
		goto N
	}
	b1 = b0
	goto bB
aO:
	ap = 4
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	al = l0
	aF = l1
	aG = l2
	a6 = h
	aH = f
	aI = i
	S = g
	aJ = k
	goto m
aR:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	al = l0
	aF = l1
	aG = l2
	a6 = h
	aH = f
	aI = i
	S = g
	aJ = k
	goto m
bE:
	if aj != 0 {
		goto bF
	}
	bD = l
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+32))
	if bE != 0 {
		goto bH
	}
bI:
	hn = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if hn != 0 {
		bD = hn
		goto bG
	}
	dE = l0
	dF = l1
	dG = l2
	dH = l
	dI = h
	dJ = f
	dK = i
	dL = g
	dM = n
	dN = k
	goto M
bJ:
	m.StepsLeft = b - 1
	aN = Fn5073(m, ac, ar)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	if aN == 0 {
		goto bK
	}
	iA = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	A = m.T0[iA].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if A == 0 {
		goto bL
	}
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = d0
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	if i != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = i
	e = A
	s = aN
	b6 = ar + ac + 1
	goto aY
aU:
	if eF == 124 {
		goto bJ
	}
	eG = 1
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(ar+ac+eG))))
	ar = ar + eG
	eE = iv
	goto aT
aV:
	E = l0
	F = l1
	G = l2
	H = Q
	I = h
	J = f
	K = i
	L = g
	N = eH
	O = n
	P = k
	goto f
aW:
	b4 = i
	eI = -1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = eI + 1
	iy = *(*int32)(unsafe.Add(a, uint32(b4)))
	if iy != 0 {
		b4 = b4 + 8
		eI = eJ
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = eJ
	goto aX
bK:
	E = l0
	F = l1
	G = l2
	H = Q
	I = h
	J = f
	K = i
	L = g
	N = 0
	O = n
	P = k
	goto f
bL:
	E = l0
	F = l1
	G = l2
	H = Q
	I = h
	J = f
	K = i
	L = g
	N = aN
	O = n
	P = k
	goto f
bM:
	b5 = i
	eK = -1
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = eK + 1
	iC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if iC != 0 {
		b5 = b5 + 8
		eK = eL
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = eL
	goto bN
h:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aD <= 0 {
		goto bQ
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lh = *(*int32)(unsafe.Add(a, uint32(by)))
	if lh != 6 {
		goto bR
	}
	if aD == 1 {
		bA = 0
		goto O
	}
	gV = 1
	bz = aD - gV
	gW = 0
	if aD != 2 {
		goto bS
	}
	g0 = gW
	g1 = gV
bT:
	g2 = 12
	g3 = by + g0*g2
	g4 = by + g1*g2
	lk = *(*int32)(unsafe.Add(a, uint32(g4)+8))
	*(*int32)(unsafe.Add(a, uint32(g3)+8)) = lk
	mf = *(*int64)(unsafe.Add(a, uint32(g4)))
	*(*int64)(unsafe.Add(a, uint32(g3))) = mf
	bA = bz
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA
	bB = bA
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if a5 <= bB {
		goto bU
	}
	aE = bB
bV:
	if aE <= 1 {
		goto bW
	}
	g7 = 1
	dx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dy = aE * 12
	dz = g7
	dA = 0
	g8 = aE - g7
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = dA + dx
	g9 = 4
	ha = bC + g9
	lq = *(*int32)(unsafe.Add(a, uint32(ha)))
	dB = dy + dx
	hb = 8
	hc = dB - hb
	lr = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = lr
	hd = bC + hb
	ls = *(*int32)(unsafe.Add(a, uint32(hd)))
	he = dB - g9
	lt = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(bC)))
	dC = 12
	hf = dB - dC
	lv = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = lv
	*(*int32)(unsafe.Add(a, uint32(hc))) = lq
	*(*int32)(unsafe.Add(a, uint32(he))) = ls
	*(*int32)(unsafe.Add(a, uint32(hf))) = lu
	hg = 1
	hh = g8 - hg
	if dz < hh {
		dy = dy - dC
		dz = dz + hg
		dA = dA + dC
		g8 = hh
		goto bX
	}
	hi = dx
bY:
	hj = hi + aE*12
	*(*int64)(unsafe.Add(a, uint32(hj))) = 0
	*(*int32)(unsafe.Add(a, uint32(hj)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aE + 1
	if s != 0 {
		goto bZ
	}
b0:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if hk != 0 {
		eC = hk
		Q = l
		ac = b6
		eD = aj
		aq = aC
		goto aS
	}
	goto bE
Q:
	if dt != 0 {
		goto b1
	}
b2:
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if gU != 0 {
		goto b3
	}
b4:
	lf = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[lf].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	aj = au
	aC = av
	goto h
n:
	bL = -1
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bL
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bL
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(e))) = bL
	j7 = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[j7].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	if eD == 0 {
		goto b5
	}
	if aq != 512 {
		goto b6
	}
	kb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f3 = kb & 256
	f4 = base.B2i32(int32(uint32(f3)>>8) == 0)
	f5 = 512
	if f3 != 0 {
		aj = f4
		aC = f5
		goto h
	}
	au = f4
	av = f5
y:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bn == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f6 != 1 {
		goto o
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if kc != 2 {
		goto o
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if kd != 0 {
		goto o
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if ke != 0 {
		goto o
	}
	kf = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	C = m.T0[kf].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if C == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	hH = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = hH
	*(*int64)(unsafe.Add(a, uint32(C))) = hH
	kh = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	f7 = m.T0[kh].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f7
	if f7 == 0 {
		dh = l0
		di = l1
		dj = l2
		dk = C
		dl = l
		dm = h
		dn = f
		do = i
		dp = g
		dq = s
		dr = n
		ds = k
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	kj = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = kj | 16384
	aj = au
	aC = av
	goto h
aZ:
	ad = Q
	goto g
a0:
	iF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = d
	l = Q
	goto a1
R:
	m.StepsLeft = b - 1
	Fn5703(m, e)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jU != 0 {
		goto c
	}
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = jV
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	switch jW {
	case 0:
		goto n
	default:
		goto c
	case 9, 10, 13, 32:
		goto b9
	case 47:
		goto ca
	}
S:
	if fO == 0 {
		goto c
	}
	goto R
d:
	fX = -1
	goto bl
T:
	co = ff
	cp = eW
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if co == 0 {
		goto cb
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	fj = fi - 9
	if base.B2i32(23 < uint32(fj))|base.B2i32(int32(1)<<(uint(fj)%32)&8388627 == 0) != 0 {
		fO = fi
		goto S
	}
	co = 0
	goto U
V:
	aS = fc
	cn = fd
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == 0 {
		goto cc
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	switch fe {
	case 0:
		goto c
	default:
		bh = aS
		cq = fe
		goto I
	case 9, 10, 13, 32:
		goto cd
	}
z:
	fc = cm
	fd = 1
	goto V
ce:
	ff = 1
	goto T
a2:
	bg = b7
	b8 = b7 + 1
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	switch iG - 9 {
	case 0, 1, 4, 23:
		goto cg
	default:
	case 38:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b3
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if iH != 46 {
		goto R
	}
	aO = b8
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	switch iI {
	case 0:
		goto ci
	default:
		goto c
	case 9, 10, 13, 32:
		goto cj
	case 47:
		goto ck
	}
cg:
	eM = 1
	eN = bg + eM
	*(*int32)(unsafe.Add(a, uint32(e))) = eN
	bg = eN
	b8 = b8 + eM
	goto cf
ck:
	cc = aO
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = cc + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cd
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	switch eS - 9 {
	case 0, 1, 4, 23:
		goto cm
	default:
		fO = eS
		goto S
	case 38:
		goto cn
	}
ci:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eO < aP {
		goto co
	}
	if aP <= 0 {
		goto cp
	}
	if 178956970 < uint32(aP) {
		goto c
	}
	eP = 1
	b9 = int32(uint32(aP+eP)>>(uint(eP)%32)) + aP
cq:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iL = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ca = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, iK, b9*12)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if ca == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b9
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ca
	iN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cb = iN
	eQ = ca
cr:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cb + 1
	eR = eQ + cb*12
	*(*int32)(unsafe.Add(a, uint32(eR)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eR))) = 2
	iO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if iO != 0 {
		ad = l
		goto g
	}
	goto n
cj:
	aO = aO + 1
	goto ch
co:
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cb = eO
	eQ = iJ
	goto cr
cp:
	b9 = 10
	goto cq
cn:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	eT = iP - 9
	if int32(1)<<(uint(eT)%32)&8388627 != 0 {
		goto cs
	}
	eU = 0
ct:
	if eU != 0 {
		goto c
	}
	eV = 0
	m.StepsLeft = b - 1
	iQ = Fn5701(m, e, d, 6, eV, eV)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if iQ != 0 {
		goto c
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if iS == 0 {
		goto ce
	}
	ff = 0
	goto T
cm:
	cc = cd
	goto cl
cs:
	eU = base.B2i32(uint32(eT) <= 23)
	goto ct
w:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ce
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cf = iT
	goto a7
a5:
	ce = b3
	goto w
a6:
	ce = ap | 256
	goto w
a4:
	eY = t + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = eY
	t = eY
	goto a3
a8:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if i4 != 47 {
		goto k
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(t+2))))
	if i5 != 47 {
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if e5 < aR {
		goto cu
	}
	if aR <= 0 {
		goto cv
	}
	if 178956970 < uint32(aR) {
		goto d
	}
	e6 = 1
	cj = int32(uint32(aR+e6)>>(uint(e6)%32)) + aR
cw:
	i7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i8 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ck = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, i7, cj*12)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if ck == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ck
	ja = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jb = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = ja
	e7 = ck
	V = jb
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cl + 1
	e8 = e7 + cl*12
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(e8)+8)) = e9
	*(*int64)(unsafe.Add(a, uint32(e8))) = 6
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if jc == e9 {
		goto cy
	}
	fa = V + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fa
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if jd == 0 {
		cm = fa
		goto z
	}
	fb = V + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	je = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if je == 0 {
		cm = fb
		goto z
	}
	fc = V + 3
	fd = 0
	goto V
a9:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(t+1))))
	if iU != 47 {
		fm = t
		R = d
		goto bb
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if eZ < aQ {
		goto cz
	}
	if aQ <= 0 {
		goto cA
	}
	if 178956970 < uint32(aQ) {
		goto d
	}
	e0 = 1
	cg = int32(uint32(aQ+e0)>>(uint(e0)%32)) + aQ
cB:
	iW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iX = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	ch = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, iW, cg*12)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if ch == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cg
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ch
	iZ = *(*int32)(unsafe.Add(a, uint32(e)))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	as = iZ
	ci = i0
	e1 = ch
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ci + 1
	e2 = e1 + ci*12
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = e3
	*(*int64)(unsafe.Add(a, uint32(e2))) = 6
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if i1 == e3 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if i2 == 0 {
		goto k
	}
	e4 = as + 2
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	bh = e4
	cq = i3
	goto I
cz:
	iV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	as = t
	ci = eZ
	e1 = iV
	goto cC
cA:
	cg = 10
	goto cB
cu:
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cl = e5
	e7 = i6
	V = t
	goto cx
cv:
	cj = 10
	goto cw
cy:
	cm = V
	goto z
cc:
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	cn = 1
	goto W
cd:
	aS = aS + 1
	cn = 0
	goto W
cb:
	fg = 1
	fh = cp + fg
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	co = fg
	cp = fh
	goto U
ba:
	if fk != 17 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bh + 1
	m.StepsLeft = b - 1
	Fn5702(m, e)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jg != 0 {
		ad = l
		goto g
	}
	jh = *(*int32)(unsafe.Add(a, uint32(e)))
	cr = jh
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	switch ji {
	case 0:
		goto n
	default:
	case 9, 10, 13, 32:
		goto cE
	}
	m.StepsLeft = b - 1
	Fn5703(m, e)
	a = m.M
	b = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jk != 0 {
		ad = l
		goto g
	}
	jl = *(*int32)(unsafe.Add(a, uint32(e)))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(jl))))
	cI = jm
	goto K
cE:
	fl = cr + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fl
	cr = fl
	goto cD
bc:
	jo = *(*int32)(unsafe.Add(a, uint32(R)+28))
	cu = fm
	cv = fn
	fp = jo
	goto bf
bd:
	cs = 10
	goto be
bg:
	fs = 1
	ft = cw + fs
	*(*int32)(unsafe.Add(a, uint32(e))) = ft
	cw = ft
	cx = fs
	goto J
bh:
	cx = 0
	goto J
bk:
	bj = bi
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	B = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+20))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if jz == 47 {
		goto cG
	}
	if bk < B {
		goto cH
	}
	if B <= 0 {
		goto cI
	}
	if 178956970 < uint32(B) {
		goto d
	}
	fB = 1
	cB = int32(uint32(B+fB)>>(uint(fB)%32)) + B
cJ:
	jJ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jK = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	cC = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, jJ, cB*12)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if cC == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cB
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cC
	jM = *(*int32)(unsafe.Add(a, uint32(e)))
	jN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cD = jM
	cE = jN
	fC = cC
cK:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cE + 1
	fD = fC + cE*12
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = fE
	*(*int64)(unsafe.Add(a, uint32(fD))) = 5
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if jO == fE {
		goto cL
	}
	fG = 0
cM:
	cF = cD
	cG = fG
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG == 0 {
		goto cN
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	switch jP {
	case 0:
		goto c
	default:
	case 9, 10, 13, 32:
		goto cO
	}
cP:
	m.StepsLeft = b - 1
	Fn5703(m, e)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jS != 0 {
		ad = l
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if fN == 47 {
		bj = fM
		goto cF
	}
	cI = fN
	goto K
bj:
	fv = bi + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fv
	bi = fv
	goto bi
Y:
	cH = fJ
	bl = fK
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH == 0 {
		goto cQ
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	fL = jQ - 9
	if base.B2i32(23 < uint32(fL))|base.B2i32(int32(1)<<(uint(fL)%32)&8388627 == 0) != 0 {
		goto cP
	}
	cH = 0
	bl = bl + 1
	goto Z
cL:
	fG = 1
	goto cM
aa:
	fJ = 1
	fK = fF
	goto Y
cG:
	if bk < B {
		goto cR
	}
	if B <= 0 {
		goto cS
	}
	if 178956970 < uint32(B) {
		goto d
	}
	fw = 1
	cy = int32(uint32(B+fw)>>(uint(fw)%32)) + B
cT:
	jB = *(*int32)(unsafe.Add(a, uint32(p)+28))
	jC = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	cz = m.T0[jC].(func(*base.Module, int32, int32) int32)(m, jB, cy*12)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	if cz == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cy
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cz
	jE = *(*int32)(unsafe.Add(a, uint32(e)))
	jF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	at = jE
	cA = jF
	fx = cz
cU:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cA + 1
	fy = fx + cA*12
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(fy)+8)) = fz
	*(*int64)(unsafe.Add(a, uint32(fy))) = 6
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if jG == fz {
		goto cV
	}
	fA = at + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fA
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if jH == 0 {
		fF = fA
		goto aa
	}
	fJ = 0
	fK = at + 2
	goto Y
cR:
	jA = *(*int32)(unsafe.Add(a, uint32(p)+28))
	at = bj
	cA = bk
	fx = jA
	goto cU
cS:
	cy = 10
	goto cT
cV:
	fF = at
	goto aa
cH:
	jI = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cD = bj
	cE = bk
	fC = jI
	goto cK
cI:
	cB = 10
	goto cJ
cN:
	fH = 1
	fI = cF + fH
	*(*int32)(unsafe.Add(a, uint32(e))) = fI
	cF = fI
	cG = fH
	goto X
cO:
	cG = 0
	goto X
cQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	cH = 1
	goto Z
ca:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if fQ < aU {
		goto cW
	}
	if aU <= 0 {
		goto cX
	}
	if 178956970 < uint32(aU) {
		goto c
	}
	fR = 1
	cJ = int32(uint32(aU+fR)>>(uint(fR)%32)) + aU
cY:
	jY = *(*int32)(unsafe.Add(a, uint32(W)+28))
	jZ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	cK = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, jY, cJ*12)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if cK == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = cJ
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = cK
	j1 = *(*int32)(unsafe.Add(a, uint32(e)))
	j2 = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cL = j1
	cM = j2
	fS = cK
cZ:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = cM + 1
	fT = fS + cM*12
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(fT)+8)) = fU
	*(*int64)(unsafe.Add(a, uint32(fT))) = 5
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	cN = cL
	cO = base.B2i32(j3 == fU)
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO == 0 {
		goto c0
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	switch j4 {
	case 0, 47:
		goto c
	default:
	case 9, 10, 13, 32:
		goto c1
	}
	m.StepsLeft = b - 1
	Fn5703(m, e)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if j6 == 0 {
		goto b7
	}
	goto c
b9:
	fP = bm + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fP
	bm = fP
	goto b8
cW:
	jX = *(*int32)(unsafe.Add(a, uint32(W)+28))
	cL = bm
	cM = fQ
	fS = jX
	goto cZ
cX:
	cJ = 10
	goto cY
c0:
	fV = 1
	fW = cN + fV
	*(*int32)(unsafe.Add(a, uint32(e))) = fW
	cN = fW
	cO = fV
	goto ab
c1:
	cO = 0
	goto ab
b5:
	aj = 0
	aC = aq
	goto h
b6:
	if aq != 256 {
		goto c2
	}
	ka = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fZ = ka & 512
	f0 = 0
	f1 = base.B2i32(int32(uint32(fZ)>>9) == f0)
	f2 = 256
	if fZ == f0 {
		au = f1
		av = f2
		goto y
	}
	aj = f1
	aC = f2
	goto h
c2:
	fY = 1
	if aq != 0 {
		au = fY
		av = aq
		goto y
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = fY
	av = j9 & 768
	goto y
o:
	kk = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	c = m.T0[kk].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if c == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	hI = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hI
	*(*int64)(unsafe.Add(a, uint32(c))) = hI
	f8 = 3
	f9 = base.I32_div_s(f6, int32(2))
	if f9 <= f8 {
		goto c3
	}
	ga = f9
c4:
	gb = ga + 1
	km = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	gc = m.T0[km].(func(*base.Module, int32) int32)(m, gb<<4)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gc
	if gc == 0 {
		dh = l0
		di = l1
		dj = l2
		dk = c
		dl = l
		dm = h
		dn = f
		do = i
		dp = g
		dq = s
		dr = n
		ds = k
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV != 0 {
		goto c5
	}
c6:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if gd&256 != 0 {
		goto c7
	}
c8:
	ge = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ge <= 0 {
		goto c9
	}
	bo = 0
	ae = bo
	af = -1
	D = bo
	u = bo
	bp = ge
	X = bo
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aW = v + D*12
	kq = *(*int32)(unsafe.Add(a, uint32(aW)))
	switch kq - 1 {
	case 0:
		goto db
	case 1:
		ah = D
		bt = aW
		cZ = bp
		ax = X
		goto A
	case 2:
		c5 = D
		bv = aW
		c6 = X
		goto B
	case 3:
		cV = D
		br = aW
		cW = X
		goto C
	default:
		q = ae
		w = af
		x = D
		y = u
		r = X
	case 5:
		de = D
		df = X
		goto D
	case 6:
		cP = D
		cQ = aW
		cR = X
		goto E
	case 7:
		c9 = D
		da = X
		goto F
	}
e:
	gN = x + 1
	gO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if gN < gO {
		ae = q
		af = w
		D = gN
		u = y
		bp = gO
		X = r
		goto da
	}
	if r != 0 {
		goto dc
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a4 = q
	gP = k5
dd:
	if gP&7 != 0 {
		goto de
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gQ&65536 == 0 {
		goto df
	}
dg:
	dg = 1
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k6 <= 0 {
		Y = a4
		ai = dg
		goto i
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if gS&1 != 0 {
		Y = a4
		ai = dg
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS | 1
	Y = a4
	ai = dg
i:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k7 <= Y {
		dt = bx
		goto Q
	}
	gT = bx + Y<<4
	k8 = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = k8 | 2
	if ai == 0 {
		goto dh
	}
di:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	aj = au
	aC = av
	goto h
c3:
	ga = f8
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV == 0 {
		goto dj
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ko + 1
dj:
	goto c6
c7:
	kp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kp | 32768
	goto c8
c9:
	a4 = 0
	gP = gd
	goto dd
D:
	if u != 0 {
		goto ac
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gM&65536 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gM | 65536
ac:
	q = ae
	w = af
	x = de
	y = 1
	r = df
	goto e
b:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dt = k4
	goto Q
F:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gH < a3 {
		goto dk
	}
	if a3 <= 0 {
		goto dl
	}
	if 134217727 < uint32(a3) {
		goto b
	}
	gI = 1
	db = int32(uint32(a3+gI)>>(uint(gI)%32)) + a3
dm:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k1 = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	dc = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, k0, db<<4)
	a = m.M
	b = m.StepsLeft
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	if dc == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dc
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = k3
	gJ = dc
dn:
	gK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB + gK
	dd = gJ + aB<<4
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = gK
	*(*int64)(unsafe.Add(a, uint32(dd)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dd))) = u
	gL = 0
	if gL <= aB {
		q = aB
		w = aB
		x = c9
		y = gL
		r = da
		goto e
	}
	goto b
B:
	kS = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gC < a2 {
		goto do
	}
	if a2 <= 0 {
		goto dp
	}
	if 134217727 < uint32(a2) {
		goto b
	}
	gD = 1
	c7 = int32(uint32(a2+gD)>>(uint(gD)%32)) + a2
dq:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kW = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	c8 = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, kV, c7<<4)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if c8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c8
	kY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = kY
	gE = c8
dr:
	gF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA + gF
	bw = gE + aA<<4
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = gF
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = kS
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = kT
	*(*int32)(unsafe.Add(a, uint32(bw))) = u
	gG = 0
	if aA < gG {
		goto b
	}
	q = aA
	w = aA
	x = c5
	y = gG
	r = c6
	goto e
ds:
	c5 = ag
	bv = v + 24
	c6 = j
	goto B
dt:
	c5 = j
	bv = v + 12
	c6 = j
	goto B
A:
	gq = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if gq|gr == 0 {
		goto du
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gx < a1 {
		goto dv
	}
	if a1 <= 0 {
		goto dw
	}
	if 134217727 < uint32(a1) {
		goto b
	}
	gy = 1
	c3 = int32(uint32(a1+gy)>>(uint(gy)%32)) + a1
dx:
	kO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kP = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	c4 = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, kO, c3<<4)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if c4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c4
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = kR
	gz = c4
dy:
	gA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az + gA
	bu = gz + az<<4
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = gA
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = gr
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(bu))) = u
	gB = 0
	if az < gB {
		goto b
	}
	q = az
	w = az
	x = ah
	y = gB
	r = ax
	goto e
dz:
	ah = ag
	bt = v + 24
	cZ = gg
	ax = j
	goto A
dA:
	ah = j
	bt = v + 12
	cZ = bp
	ax = j
	goto A
C:
	kz = *(*int32)(unsafe.Add(a, uint32(br)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gl < aY {
		goto dB
	}
	if aY <= 0 {
		goto dC
	}
	if 134217727 < uint32(aY) {
		goto b
	}
	gm = 1
	cX = int32(uint32(aY+gm)>>(uint(gm)%32)) + aY
dD:
	kC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kD = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	cY = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, kC, cX<<4)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if cY == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cY
	kF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = kF
	gn = cY
dE:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ + 1
	bs = gn + aZ<<4
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = kz
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = kA
	*(*int32)(unsafe.Add(a, uint32(bs))) = u | 8
	gp = 0
	if aZ < gp {
		goto b
	}
	q = aZ
	w = -1
	x = cV
	y = gp
	r = cW
	goto e
dF:
	cV = ag
	br = v + 24
	cW = j
	goto C
dG:
	cV = j
	br = v + 12
	cW = j
	goto C
E:
	kt = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gh < aX {
		goto dH
	}
	if aX <= 0 {
		goto dI
	}
	if 134217727 < uint32(aX) {
		goto b
	}
	gi = 1
	cS = int32(uint32(aX+gi)>>(uint(gi)%32)) + aX
dJ:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kw = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	cT = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, kv, cS<<4)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cT
	ky = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = ky
	gj = cT
dK:
	gk = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw + gk
	bq = gj + aw<<4
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = gk
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = kt
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bq))) = u
	if aw < cU {
		goto b
	}
	q = aw
	w = aw
	x = cP
	y = cU
	r = cR
	goto e
db:
	if D != 0 {
		goto b
	}
	gf = 0
	if bp < 2 {
		Y = ae
		ai = gf
		goto i
	}
	j = 1
	kr = *(*int32)(unsafe.Add(a, uint32(v)+12))
	switch kr - j {
	case 0:
		goto b
	case 1:
		goto dA
	case 2:
		goto dt
	case 3:
		goto dG
	default:
	case 5:
		de = j
		df = j
		goto D
	case 6:
		goto dL
	case 7:
		c9 = j
		da = j
		goto F
	}
	gg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if gg < 3 {
		Y = ae
		ai = gf
		goto i
	}
	ag = 2
	ks = *(*int32)(unsafe.Add(a, uint32(v)+24))
	switch ks - 1 {
	case 0:
		goto b
	case 1:
		goto dz
	case 2:
		goto ds
	case 3:
		goto dF
	default:
		q = ae
		w = af
		x = ag
		y = u
		r = j
		goto e
	case 5:
		de = ag
		df = j
		goto D
	case 6:
	case 7:
		c9 = ag
		da = j
		goto F
	}
	cP = ag
	cQ = v + 24
	cR = j
	goto E
dL:
	cP = j
	cQ = v + 12
	cR = j
	goto E
dH:
	ku = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = gh
	gj = ku
	goto dK
dI:
	cS = 4
	goto dJ
dB:
	kB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = gl
	gn = kB
	goto dE
dC:
	cX = 4
	goto dD
du:
	if base.B2i32(u == 0)|base.B2i32(cZ != ah+1) != 0 {
		q = ae
		w = af
		x = ah
		y = u
		r = ax
		goto e
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kG | 16384
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gs < a0 {
		goto dM
	}
	if a0 <= 0 {
		goto dN
	}
	if 134217727 < uint32(a0) {
		goto b
	}
	gt = 1
	c0 = int32(uint32(a0+gt)>>(uint(gt)%32)) + a0
dO:
	kI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kJ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	c1 = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, kI, c0<<4)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c1
	kL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = kL
	c2 = c1
dP:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ay + 1
	gu = c2 + ay<<4
	*(*int64)(unsafe.Add(a, uint32(gu)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(gu))) = 17
	if ay < 0 {
		goto b
	}
	gv = 0
	if af == -1 {
		goto dQ
	}
	gw = c2 + af<<4
	kM = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = kM | 32
	q = ay
	w = -1
	x = ah
	y = gv
	r = ax
	goto e
dM:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = gs
	c2 = kH
	goto dP
dN:
	c0 = 4
	goto dO
dQ:
	q = ay
	w = -1
	x = ah
	y = gv
	r = ax
	goto e
dv:
	kN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = gx
	gz = kN
	goto dy
dw:
	c3 = 4
	goto dx
do:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = gC
	gE = kU
	goto dr
dp:
	c7 = 4
	goto dq
dk:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = gH
	gJ = kZ
	goto dn
dl:
	db = 4
	goto dm
dc:
	Y = q
	ai = 0
	goto i
de:
	Y = a4
	ai = 1
	goto i
df:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gQ | 65536
	goto dg
dh:
	k9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = k9 | 4
	goto di
b1:
	lc = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[lc].(func(*base.Module, int32))(m, dt)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn5549(m, gU)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	goto b4
bQ:
	bB = aD
	goto P
bR:
	bB = aD
	goto P
bS:
	ak = by
	du = gW
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gX = ak + 12
	md = *(*int64)(unsafe.Add(a, uint32(gX)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = md
	gY = ak + 20
	li = *(*int32)(unsafe.Add(a, uint32(gY)))
	lj = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = lj
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = li
	gZ = ak + 24
	me = *(*int64)(unsafe.Add(a, uint32(gZ)))
	*(*int64)(unsafe.Add(a, uint32(gX))) = me
	dv = du + 2
	if bz&-2 != dv {
		ak = gZ
		du = dv
		goto dR
	}
	if bz&1 == 0 {
		bA = bz
		goto O
	}
	g0 = dv
	g1 = du + 3
	goto bT
bU:
	if a5 <= 0 {
		goto dS
	}
	if 178956970 < uint32(a5) {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	g5 = 1
	dw = int32(uint32(a5+g5)>>(uint(g5)%32)) + a5
dT:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+28))
	lm = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	g6 = m.T0[lm].(func(*base.Module, int32, int32) int32)(m, ll, dw*12)
	a = m.M
	b = m.StepsLeft
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	if g6 == 0 {
		E = l0
		F = l1
		G = l2
		H = l
		I = h
		J = f
		K = i
		L = g
		N = s
		O = n
		P = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g6
	lo = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = lo
	goto bV
dS:
	dw = 10
	goto dT
bW:
	lp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	hi = lp
	goto bY
bZ:
	lw = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[lw].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	goto b0
bF:
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	al = l0
	aF = l1
	aG = l2
	a6 = h
	aH = f
	aI = i
	S = g
	aJ = k
	goto m
bH:
	hl = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if hl != 0 {
		goto dU
	}
dV:
	hm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if hm != 0 {
		goto dW
	}
dX:
	lB = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[lB].(func(*base.Module, int32))(m, bE)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+32)) = 0
	goto bI
dU:
	ly = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[ly].(func(*base.Module, int32))(m, hl)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn5549(m, hm)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	goto dX
bm:
	m.StepsLeft = b - 1
	Fn5697(m, H)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto bn
bo:
	lG = *(*int32)(unsafe.Add(a, _consts[8]))
	m.StepsLeft = b - 1
	m.T0[lG].(func(*base.Module, int32))(m, aI)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(S)+16))
	hp = lI
	goto bp
dY:
	m.StepsLeft = b - 1
	lV = Fn5889(m, Z, a7)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto H
aj:
	dQ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	hr = 8745538
	if dQ == hr {
		goto dZ
	}
	if dQ == 0 {
		goto d0
	}
	dR = dQ
	dS = hr
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if hs != lU {
		goto d2
	}
	ht = 1
	if hs != 0 {
		dR = dR + ht
		dS = dS + ht
		goto d1
	}
	bF = 1
G:
	if bF != 0 {
		goto dY
	}
	goto ak
dZ:
	bF = 1
	goto G
d0:
	bF = 0
	goto G
d2:
	bF = 0
	goto G
al:
	bG = 1
	goto q
am:
	bG = 0
	goto q
ao:
	bG = 0
	goto q
ap:
	bH = 1
	goto r
aq:
	bH = 0
	goto r
as:
	bH = 0
	goto r
}
func Fn12231(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var id, be, uW, uX, b, uY, cP, uZ, ie, u0, u1, u2, ig, u3, ih, ii int32
	var ij, u4, u5, ik, u6, u7, il, im, u8, u9, va, vb, in, e0, e1, al int32
	var vc, vd, ve, vf, vg, vh, e2, io, ip, vi, e3, e4, vj, iq, ir, dH int32
	var e5, vk, vl, vm, is, vn, e6, it, dI, vo, iu, vp, dJ, vq, iv, vr int32
	var iw, vs, vt, vu, ix, dK, vv, iy, vw, iz, vx, vy, iA, vz, iB, vA int32
	var iC, vB, aT, iD, iE, am, vC, vD, vE, vF, vG, vH, iF, vI, vJ, vK int32
	var e7, e8, vL, iG, e9, vM, vN, iH, vO, vP, iI, vQ, vR, cs, iJ, cQ int32
	var vS, cR, iK, vT, iL, vU, iM, vV, iN, vW, iO, iP, vX, iQ, iR, iS int32
	var iT, iU, vY, iV, vZ, v0, aU, iW, iX, an, v1, v2, v3, v4, v5, v6 int32
	var iY, v7, v8, iZ, i0, v9, wa, i1, wb, i2, wc, i3, wd, i4, we, i5 int32
	var wf, i6, dL, wg, wh, wi, i7, wj, wk, wl, wm, i8, wn, wo, wp, i9 int32
	var wq, wr, ws, ja, jb, wt, jc, jd, je, jf, jg, wu, jh, wv, ww, wx int32
	var fa, wy, ji, jj, wz, wA, jk, wB, wC, wD, wE, wF, jl, wG, wH, Z int32
	var bN, bO, dM, wI, wJ, fb, jm, jn, fc, jo, wK, fd, wL, fe, jp, ff int32
	var jq, wM, wN, fg, fh, jr, fi, js, wO, wP, jt, bP, ct, cu, fj, ju int32
	var bQ, jv, jw, jx, jy, jz, jA, wQ, dN, cS, Q, wR, cT, wS, cU, wT int32
	var cV, cW, wU, jB, wV, dO, wW, wX, wY, wZ, jC, w0, dP, w1, w2, w3 int32
	var w4, jD, w5, dQ, w6, w7, w8, w9, jE, xa, dR, xb, xc, xd, xe, jF int32
	var jG, jH, bR, jI, jJ, jK, jL, jM, xf, xg, xh, xi, xj, jN, q, r int32
	var s, xk, jO, xl, jP, xm, jQ, xn, jR, xo, jS, xp, jT, xq, jU, xr int32
	var jV, xs, jW, xt, jX, xu, jY, xv, jZ, xw, j0, xx, j1, xy, j2, xz int32
	var j3, xA, j4, xB, j5, xC, j6, xD, fk, dS, fl, ao, j7, fm, xE, bf int32
	var aV, xF, ap, j8, xG, xH, j9, xI, xJ, ka, xK, xL, kb, xM, xN, kc int32
	var xO, xP, kd, xQ, xR, ke, kf, xS, xT, kg, kh, fn, bg, bh, dT, xU int32
	var xV, fo, xW, ki, xX, fp, xY, xZ, fq, x0, x1, fr, x2, x3, fs, x4 int32
	var x5, ft, x6, x7, bi, kj, x8, kk, kl, km, kn, bS, x9, ko, fu, dU int32
	var ya, yb, yc, yd, fv, ye, yf, kp, yg, yh, aa, bT, bU, dV, yi, yj int32
	var fw, kq, kr, fx, ks, yk, fy, yl, fz, kt, fA, ku, ym, yn, fB, fC int32
	var kv, fD, kw, yo, yp, kx, bV, cv, cw, fE, ky, bW, kz, kA, kB, kC int32
	var kD, kE, yq, dW, cX, R, yr, cY, ys, cZ, yt, c0, c1, yu, kF, yv int32
	var dX, yw, yx, yy, yz, kG, yA, dY, yB, yC, yD, yE, kH, yF, dZ, yG int32
	var yH, yI, yJ, kI, yK, d0, yL, yM, yN, yO, kJ, kK, kL, bX, kM, kN int32
	var kO, kP, kQ, yP, yQ, yR, yS, yT, kR, t, u, v, yU, kS, yV, kT int32
	var yW, kU, yX, kV, yY, kW, yZ, kX, y0, kY, y1, kZ, y2, k0, y3, k1 int32
	var y4, k2, y5, k3, y6, k4, y7, k5, y8, k6, y9, k7, za, k8, zb, k9 int32
	var zc, la, zd, fF, d1, fG, aq, lb, fH, ze, bj, aW, zf, ar, lc, zg int32
	var zh, ld, zi, zj, le, zk, zl, lf, zm, zn, lg, zo, zp, lh, zq, zr int32
	var li, lj, zs, zt, lk, ll, fI, bk, bl, d2, zu, zv, fJ, zw, lm, zx int32
	var fK, zy, zz, fL, zA, zB, fM, zC, zD, fN, zE, zF, fO, zG, zH, bm int32
	var ln, zI, f, lo, lp, lq, zJ, zK, lr, zL, zM, ls, lt, zN, zO, zP int32
	var zQ, lu, lv, lw, as, zR, zS, zT, zU, zV, zW, lx, zX, zY, fP, ly int32
	var lz, c2, zZ, z0, z1, z2, aX, z3, z4, fQ, z5, ab, bY, d3, z6, z7 int32
	var fR, lA, lB, fS, lC, z8, fT, z9, fU, lD, fV, lE, Aa, Ab, fW, fX int32
	var lF, fY, lG, Ac, Ad, lH, bZ, cx, cy, fZ, lI, b0, lJ, lK, lL, lM int32
	var lN, lO, Ae, d4, c3, S, Af, c4, Ag, c5, Ah, c6, c7, Ai, lP, Aj int32
	var d5, Ak, Al, Am, An, lQ, Ao, d6, Ap, Aq, Ar, As, lR, At, d7, Au int32
	var Av, Aw, Ax, lS, Ay, d8, Az, AA, AB, AC, lT, lU, lV, b1, lW, lX int32
	var lY, lZ, l2, AD, AE, AF, AG, AH, l3, w, x, y, AI, l4, AJ, l5 int32
	var AK, l6, AL, l7, AM, l8, AN, l9, AO, ma, AP, mb, AQ, mc, AR, md int32
	var AS, me, AT, mf, AU, mg, AV, mh, AW, mi, AX, mj, AY, mk, AZ, ml int32
	var A0, mm, A1, f0, d9, f1, at, mn, f2, A2, bn, aY, A3, au, mo, A4 int32
	var A5, mp, A6, A7, mq, A8, A9, mr, Ba, Bb, ms, Bc, Bd, mt, Be, Bf int32
	var mu, mv, Bg, Bh, mw, mx, f3, bo, bp, ea, Bi, Bj, f4, Bk, my, Bl int32
	var f5, Bm, Bn, f6, Bo, Bp, f7, Bq, Br, f8, Bs, Bt, f9, Bu, Bv, bq int32
	var mz, Bw, g, mA, mB, mC, Bx, By, mD, Bz, BA, mE, mF, BB, BC, BD int32
	var BE, mG, mH, mI, av, BF, BG, BH, BI, BJ, BK, mJ, BL, BM, ga, mK int32
	var mL, BN, BO, BP, c8, eb, mM, mN, BQ, BR, gb, BS, BT, mO, BU, BV int32
	var ac, b2, b3, ec, BW, BX, gc, mP, mQ, gd, mR, BY, ge, BZ, gf, mS int32
	var gg, mT, B0, B1, gh, gi, mU, gj, mV, B2, B3, mW, b4, cz, cA, gk int32
	var mX, b5, mY, mZ, m0, m1, m2, m3, B4, ed, c9, T, B5, da, B6, db int32
	var B7, dc, dd, B8, m4, B9, ee, Ca, Cb, Cc, Cd, m5, Ce, ef, Cf, Cg int32
	var Ch, Ci, m6, Cj, eg, Ck, Cl, Cm, Cn, m7, Co, eh, Cp, Cq, Cr, Cs int32
	var m8, m9, na, b6, nb, nc, nd, ne, nf, Ct, Cu, Cv, Cw, Cx, ng, z int32
	var A, B, Cy, nh, Cz, ni, CA, nj, CB, nk, CC, nl, CD, nm, CE, nn int32
	var CF, no, CG, np, CH, nq, CI, nr, CJ, ns, CK, nt, CL, nu, CM, nv int32
	var CN, nw, CO, nx, CP, ny, CQ, nz, CR, gl, ei, gm, aw, nA, gn, CS int32
	var br, aZ, CT, ax, nB, CU, CV, nC, CW, CX, nD, CY, CZ, nE, C0, C1 int32
	var nF, C2, C3, nG, C4, C5, nH, nI, C6, C7, nJ, nK, gp, bs, bt, ej int32
	var C8, C9, gq, Da, nL, Db, gr, Dc, Dd, gs, De, Df, gt, Dg, Dh, gu int32
	var Di, Dj, gv, Dk, Dl, bu, nM, Dm, Dn, Do, de, nN, ek, Dp, Dq, nO int32
	var Dr, Ds, ad, b7, b8, el, Dt, Du, gw, nP, nQ, gx, nR, Dv, gy, Dw int32
	var gz, nS, gA, nT, Dx, Dy, gB, gC, nU, gD, nV, Dz, DA, nW, b9, cB int32
	var cC, gE, nX, ca, nY, nZ, n0, n1, n2, n3, DB, em, df, U, DC, dg int32
	var DD, dh, DE, di, dj, DF, n4, DG, en, DH, DI, DJ, DK, n5, DL, eo int32
	var DM, DN, DO, DP, n6, DQ, ep, DR, DS, DT, DU, n7, DV, eq, DW, DX int32
	var DY, DZ, n8, n9, oa, cb, ob, oc, od, oe, of, D0, D1, D2, D3, D4 int32
	var og, C, D, E, D5, oh, D6, oi, D7, oj, D8, ok, D9, ol, Ea, om int32
	var Eb, on, Ec, oo, Ed, op, Ee, oq, Ef, or, Eg, os, Eh, ot, Ei, ou int32
	var Ej, ov, Ek, ow, El, ox, Em, oy, En, oz, Eo, gF, er, gG, ay, oA int32
	var gH, Ep, bv, a0, Eq, az, oB, Er, Es, oC, Et, Eu, oD, Ev, Ew, oE int32
	var Ex, Ey, oF, Ez, EA, oG, EB, EC, oH, oI, ED, EE, oJ, oK, gI, bw int32
	var bx, es, EF, EG, gJ, EH, oL, EI, gK, EJ, EK, gL, EL, EM, gM, EN int32
	var EO, gN, EP, EQ, gO, ER, ES, by, oM, h, oN, oO, oP, ET, EU, oQ int32
	var EV, EW, oR, oS, EX, EY, EZ, E0, oT, oU, oV, aA, E1, E2, E3, E4 int32
	var E5, E6, oW, E7, E8, E9, oX, gP, dk, oY, oZ, o0, Fa, o1, Fb, Fc int32
	var Fd, o2, Fe, Ff, ae, cc, cd, et, Fg, Fh, gQ, o3, o4, gR, o5, Fi int32
	var gS, Fj, gT, o6, gU, o7, Fk, Fl, gV, gW, o8, gX, o9, Fm, Fn, pa int32
	var ce, cD, cE, gY, pb, cf, pc, pd, pe, pf, pg, ph, Fo, eu, dl, V int32
	var Fp, dm, Fq, dn, Fr, do, dp, Fs, pi, Ft, ev, Fu, Fv, Fw, Fx, pj int32
	var Fy, ew, Fz, FA, FB, FC, pk, FD, ex, FE, FF, FG, FH, pl, FI, ey int32
	var FJ, FK, FL, FM, pm, pn, po, cg, pp, pq, pr, ps, pt, FN, FO, FP int32
	var FQ, FR, pu, F, G, H, FS, pv, FT, pw, FU, px, FV, py, FW, pz int32
	var FX, pA, FY, pB, FZ, pC, F0, pD, F1, pE, F2, pF, F3, pG, F4, pH int32
	var F5, pI, F6, pJ, F7, pK, F8, pL, F9, pM, Ga, pN, Gb, gZ, ez, g0 int32
	var aB, pO, g1, Gc, bz, a1, Gd, aC, pP, Ge, Gf, pQ, Gg, Gh, pR, Gi int32
	var Gj, pS, Gk, Gl, pT, Gm, Gn, pU, Go, Gp, pV, pW, Gq, Gr, pX, pY int32
	var g2, bA, bB, eA, Gs, Gt, g3, Gu, pZ, Gv, g4, Gw, Gx, g5, Gy, Gz int32
	var g6, GA, GB, g7, GC, GD, g8, GE, GF, bC, p0, GG, GH, GI, dq, p1 int32
	var eB, GJ, GK, p2, GL, GM, af, ch, ci, eC, GN, GO, g9, p3, p4, ha int32
	var p5, GP, hb, GQ, hc, p6, hd, p7, GR, GS, he, hf, p8, hg, p9, GT int32
	var GU, qa, cj, cF, cG, hh, qb, ck, qc, qd, qe, qf, qg, qh, GV, eD int32
	var dr, W, GW, ds, GX, dt, GY, du, dv, GZ, qi, G0, eE, G1, G2, G3 int32
	var G4, qj, G5, eF, G6, G7, G8, G9, qk, Ha, eG, Hb, Hc, Hd, He, ql int32
	var Hf, eH, Hg, Hh, Hi, Hj, qm, qn, qo, cl, qp, qq, qr, qs, qt, Hk int32
	var Hl, Hm, Hn, Ho, qu, I, J, K, Hp, qv, Hq, qw, Hr, qx, Hs, qy int32
	var Ht, qz, Hu, qA, Hv, qB, Hw, qC, Hx, qD, Hy, qE, Hz, qF, HA, qG int32
	var HB, qH, HC, qI, HD, qJ, HE, qK, HF, qL, HG, qM, HH, qN, HI, hi int32
	var eI, hj, aD, qO, hk, HJ, bD, a2, HK, aE, qP, HL, HM, qQ, HN, HO int32
	var qR, HP, HQ, qS, HR, HS, qT, HT, HU, qU, HV, HW, qV, qW, HX, HY int32
	var qX, qY, hl, bE, bF, eJ, HZ, H0, hm, H1, qZ, H2, hn, H3, H4, ho int32
	var H5, H6, hp, H7, H8, hq, H9, Ia, hr, Ib, Ic, bG, q0, i, q1, q2 int32
	var q3, Id, Ie, q4, If, Ig, q5, q6, Ih, Ii, Ij, Ik, q7, q8, q9, aF int32
	var Il, Im, In, Io, Ip, Iq, ra, Ir, Is, It, rb, hs, dw, rc, rd, re int32
	var Iu, rf, Iv, Iw, Ix, rg, Iy, Iz, ag, cm, cn, eK, IA, IB, ht, rh int32
	var ri, hu, rj, IC, hv, ID, hw, rk, hx, rl, IE, IF, hy, hz, rm, hA int32
	var rn, IG, IH, ro, co, cH, cI, hB, rp, cp, rq, rr, rs, rt, ru, rv int32
	var II, eL, dx, X, IJ, dy, IK, dz, IL, dA, dB, IM, rw, IN, eM, IO int32
	var IP, IQ, IR, rx, IS, eN, IT, IU, IV, IW, ry, IX, eO, IY, IZ, I0 int32
	var I1, rz, I2, eP, I3, I4, I5, I6, rA, rB, rC, cq, rD, rE, rF, rG int32
	var rH, I7, I8, I9, Ja, Jb, rI, L, N, O, Jc, rJ, Jd, rK, Je, rL int32
	var Jf, rM, Jg, rN, Jh, rO, Ji, rP, Jj, rQ, Jk, rR, Jl, rS, Jm, rT int32
	var Jn, rU, Jo, rV, Jp, rW, Jq, rX, Jr, rY, Js, rZ, Jt, r0, Ju, r1 int32
	var Jv, hC, eQ, hD, aG, r2, hE, Jw, bH, a3, Jx, aH, r3, Jy, Jz, r4 int32
	var JA, JB, r5, JC, JD, r6, JE, JF, r7, JG, JH, r8, JI, JJ, r9, sa int32
	var JK, JL, sb, sc, hF, bI, bJ, eR, JM, JN, hG, JO, sd, JP, hH, JQ int32
	var JR, hI, JS, JT, hJ, JU, JV, hK, JW, JX, hL, JY, JZ, bK, se, J0 int32
	var J1, J2, sf, a4, sg, sh, aI, J3, J4, J5, J6, J7, J8, si, J9, Ka int32
	var hM, sj, Kb, Kc, sk, Kd, Ke, Kf, hN, Kg, a5, sl, sm, aJ, Kh, Ki int32
	var Kj, Kk, Kl, Km, sn, Kn, Ko, Kp, eS, dC, cJ, Kq, Kr, Y, ah, c int32
	var so, Ks, Kt, Ku, Kv, hO, Kw, Kx, sp, sq, cK, Ky, sr, Kz, ss, KA int32
	var st, KB, KC, KD, KE, su, KF, KG, hP, KH, sv, KI, a6, j, sw, sx int32
	var sy, KJ, KK, sz, KL, KM, sA, sB, KN, KO, KP, KQ, sC, sD, sE, aK int32
	var KR, KS, KT, KU, KV, KW, sF, KX, KY, KZ, hQ, K0, sG, K1, K2, a7 int32
	var k, sH, sI, sJ, K3, K4, sK, K5, K6, sL, sM, K7, K8, K9, La, sN int32
	var sO, sP, aL, Lb, Lc, Ld, Le, Lf, Lg, sQ, Lh, Li, Lj, sR, Lk, Ll int32
	var Lm, hR, Ln, sS, Lo, Lp, a8, l, sT, sU, sV, Lq, Lr, sW, Ls, Lt int32
	var sX, sY, Lu, Lv, Lw, Lx, sZ, s0, s1, aM, Ly, Lz, LA, LB, LC, LD int32
	var s2, LE, LF, LG, hS, dD, s3, LH, s4, eT, s5, aN, hT, s6, dE, ai int32
	var LI, LJ, LK, hU, hV, bL, s7, LL, s8, LM, s9, LN, ta, LO, tb, LP int32
	var tc, LQ, td, LR, te, LS, bM, tf, eU, hW, cL, LT, tg, LU, th, ti int32
	var LV, tj, tk, LW, tl, tm, LX, LY, LZ, tn, L0, L4, L5, L6, to, dF int32
	var L7, tp, hX, L8, tq, cM, Ma, tr, ts, Mb, tt, Mc, tu, Md, Me, Mf int32
	var Mg, tv, tw, Mh, Mi, hY, Mj, tx, Mk, a9, n, ty, tz, tA, Ml, Mm int32
	var tB, Mn, Mo, tC, tD, Mp, Mq, Mr, Ms, tE, tF, tG, aO, Mt, Mu, Mv int32
	var Mw, Mx, My, tH, Mz, MA, MB, hZ, MC, tI, MD, ME, ba, o, tJ, tK int32
	var tL, MF, MG, tM, MH, MI, tN, tO, MJ, MK, ML, MM, tP, tQ, tR, aP int32
	var MN, MO, MP, MQ, MR, MS, tS, MT, MU, MV, tT, MW, MX, MY, h0, MZ int32
	var tU, M0, M1, bb, p, tV, tW, tX, M2, M3, tY, M4, M5, tZ, t0, M6 int32
	var M7, M8, M9, t1, t2, t3, aQ, Na, Nb, Nc, Nd, Ne, Nf, t4, Ng, Nh int32
	var Ni, h1, dG, Nj, Nk, Nl, cN, Nm, Nn, h2, h3, t5, t6, No, t7, Np int32
	var Nq, t8, t9, h4, eV, ua, ub, Nr, uc, Ns, Nt, ud, Nu, h5, eW, ue int32
	var uf, Nv, ug, Nw, Nx, uh, ui, Ny, Nz, NA, uj, eX, eY, NB, uk, ul int32
	var um, NC, un, ND, NE, uo, up, NF, uq, h6, eZ, ur, us, NG, ut, NH int32
	var NI, uu, NJ, h7, NK, uv, cO, NL, uw, NM, ux, NN, NO, uy, NP, NQ int32
	var NR, NS, h8, uz, NT, NU, h9, bc, uA, uB, aR, NV, NW, NX, NY, NZ int32
	var N0, uC, N1, N2, P, ia, e, uD, ib, uE, cr, N3, uF, N4, N5, uG int32
	var N6, uH, N7, N8, uI, N9, Oa, uJ, Ob, Oc, uK, Od, Oe, Of, uL, Og int32
	var Oh, Oi, uM, ic, Oj, Ok, uN, Ol, Om, uO, On, uP, Oo, uQ, uR, Op int32
	var bd, uS, uT, aS, Oq, Or, Os, Ot, Ou, Ov, uU, Ow, uV, Ox, aj, Oy int32
	var ak int32
	id = 0
	be = -2
	if l0 == id {
		aj = be
		goto a
	}
	uW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uW == 0 {
		aj = be
		goto a
	}
	uX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uX == 0 {
		aj = be
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		aj = be
		goto a
	}
	uY = *(*int32)(unsafe.Add(a, uint32(b)))
	if uY != l0 {
		aj = be
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch cP - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		aj = be
		goto a
	default:
	}
	if cP == 666 {
		goto G
	}
	if cP != 42 {
		aj = be
		goto a
	}
G:
	if 5 < uint32(l1) {
		aj = be
		goto a
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uZ == 0 {
		goto H
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ie != 0 {
		goto am
	}
an:
	if base.B2i32(l1 == 4)|base.B2i32(cP != 666) != 0 {
		goto ao
	}
H:
	u1 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u1
	m.StepsLeft = d
	return -2
b:
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = -1
	m.StepsLeft = d
	return 0
x:
	Oy = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Oy
	m.StepsLeft = d
	return -5
a:
	m.StepsLeft = d
	return aj
ao:
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u2 == 0 {
		goto x
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u3 != 0 {
		goto ap
	}
	if l1 == 5 {
		goto aq
	}
	iq = 0
ar:
	if 4 < ig {
		goto as
	}
	ir = 0
at:
	if ie|(base.B2i32(l1 == 4)|base.B2i32(ig<<1+ir < l1<<1+iq)) != 0 {
		dH = cP
		e5 = id
		goto I
	}
	goto x
am:
	u0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u0 == 0 {
		goto H
	}
	goto an
I:
	if dH != 42 {
		goto au
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if vl == 0 {
		goto av
	}
	vm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	is = 0
	vn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < vn {
		dI = is
		goto y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e6 < 2 {
		dI = is
		goto y
	}
	if uint32(e6) < 6 {
		dI = 64
		goto y
	}
	if e6 == 6 {
		goto aw
	}
	it = 192
ax:
	dI = it
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e5 + 1
	vo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iu = dI | (vm<<12 - 30720)
	vp = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if vp != 0 {
		goto ay
	}
	dJ = iu
az:
	vq = int32(uint32(dJ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(vo+e5))) = uint8(vq)
	iv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iv + 1
	vr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iw = 31
	vs = base.I32_rem_u_s(dJ, iw)
	vt = vs | dJ ^ iw
	*(*uint8)(unsafe.Add(a, uint32(iv+vr))) = uint8(vt)
	vu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if vu != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn12222(m, aT)
	a = m.M
	d = m.StepsLeft
	iD = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(iD) < uint32(iE) {
		goto aC
	}
	am = iE
aD:
	if am == 0 {
		goto J
	}
	if am != 0 {
		goto aE
	}
aF:
	vE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = vE + am
	vF = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = vF + am
	vG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = vG + am
	vH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = vH - am
	iF = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = iF - am
	if iF != am {
		goto J
	}
	vI = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = vI
J:
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if vJ != 0 {
		ak = b
		goto b
	}
	vK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = vK
aG:
	if e7 == 57 {
		goto aH
	}
	kk = e7
aI:
	switch kk - 69 {
	case 0:
		goto K
	default:
	case 4:
		goto L
	case 22:
		goto M
	case 34:
		goto N
	}
O:
	Kp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Kp != 0 {
		Y = l0
		ah = l1
		c = b
		goto P
	}
	eS = l0
	dC = l1
	cJ = b
aJ:
	Kq = *(*int32)(unsafe.Add(a, uint32(cJ)+116))
	if Kq != 0 {
		Y = eS
		ah = dC
		c = cJ
		goto P
	}
	if dC == 0 {
		goto aK
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if Kr == 666 {
		P = eS
		ia = dC
		e = cJ
		goto z
	}
	Y = eS
	ah = dC
	c = cJ
P:
	so = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if so == 0 {
		goto aL
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(c)+136))
	switch Kt - 2 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(so*12)+uint32(_consts[12])))
	m.StepsLeft = d - 1
	Nk = m.T0[Nj].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	d = m.StepsLeft
	Nl = m.ExcPending
	if Nl != 0 {
		goto aM
	}
	cN = Nk
C:
	if cN&-2 == 2 {
		goto aN
	}
aO:
	if cN&-3 == 0 {
		goto aP
	}
	if cN != 1 {
		P = Y
		ia = ah
		e = c
		goto z
	}
	switch ah - 1 {
	case 0:
		goto aQ
	default:
	case 4:
		goto m
	}
	eX = 0
	eY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if 14 <= eY {
		goto aR
	}
	NF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	uq = int32(int64(NF) | int64(eX<<(uint(eY)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint16(uq)
	h6 = uq
	eZ = eY + 3
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = eZ
	if 9 <= eZ {
		goto aT
	}
	if eZ <= 0 {
		goto Q
	}
	uu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uu + 1
	NJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(uu+NJ))) = uint8(h6)
Q:
	h7 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint16(h7)
	NK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = h7
	uv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uv + cO
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = (NK-cO)&7 + cO
	NL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(uv+NL))) = uint8(eX)
	uw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uw + cO
	NM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(uw+NM))) = uint8(h7)
	ux = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ux + cO
	NN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NO = 65535
	*(*uint8)(unsafe.Add(a, uint32(ux+NN))) = uint8(NO)
	uy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uy + cO
	NP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NQ = 255
	*(*uint8)(unsafe.Add(a, uint32(uy+NP))) = uint8(NQ)
	NR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = NR + eX
	if ah != 3 {
		goto m
	}
	NS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	h8 = NS<<1 - 2
	uz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	NT = 0
	*(*uint16)(unsafe.Add(a, uint32(h8+uz))) = uint16(NT)
	if h8 != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = 0
	NU = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if NU != 0 {
		goto m
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = h9
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = h9
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h9
m:
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	m.StepsLeft = d - 1
	Fn12222(m, bc)
	a = m.M
	d = m.StepsLeft
	uA = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	uB = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if uint32(uA) < uint32(uB) {
		goto aW
	}
	aR = uB
aX:
	if aR == 0 {
		goto R
	}
	if aR != 0 {
		goto aY
	}
aZ:
	NX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = NX + aR
	NY = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = NY + aR
	NZ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = NZ + aR
	N0 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = N0 - aR
	uC = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = uC - aR
	if uC != aR {
		goto R
	}
	N1 = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = N1
R:
	N2 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if N2 != 0 {
		P = Y
		ia = ah
		e = c
		goto z
	}
	ak = c
	goto b
ap:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if ih == 16 {
		goto a0
	}
	if ih < 8 {
		goto a1
	}
	im = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = im + 1
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(im+u8))) = uint8(u9)
	va = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uint16(va)
	vb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	in = vb - 8
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = in
a1:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e0) < uint32(e1) {
		goto a3
	}
	al = e1
a4:
	if al == 0 {
		e3 = e1
		e4 = e0
		goto S
	}
	if al != 0 {
		goto a5
	}
a6:
	ve = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ve + al
	vf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = vf + al
	vg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = vg + al
	vh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e2 = vh - al
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e2
	io = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ip = io - al
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ip
	if al != io {
		e3 = e2
		e4 = ip
		goto S
	}
	vi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = vi
	e3 = e2
	e4 = 0
S:
	if e3 != 0 {
		goto a7
	}
	ak = b
	goto b
a0:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ij = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii + ij
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(ii+u4))) = uint8(u5)
	ik = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ik + ij
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(ik+u6))) = uint8(u7)
	il = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = uint16(il)
	in = il
	goto a2
a3:
	al = e0
	goto a4
a5:
	vc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, vc, vd, al)
	goto a6
a7:
	vj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dH = vj
	e5 = e4
	goto I
aq:
	iq = -9
	goto ar
as:
	ir = -9
	goto at
z:
	if ia != 4 {
		goto a8
	}
	uD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uD <= 0 {
		aj = 1
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(P)+48))
	if uD == 2 {
		goto a9
	}
	uM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ic = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uM + ic
	Oj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Ok = int32(uint32(ib) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(uM+Oj))) = uint8(Ok)
	uN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uN + ic
	Ol = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Om = int32(uint32(ib) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(uN+Ol))) = uint8(Om)
	uO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uO + ic
	On = *(*int32)(unsafe.Add(a, uint32(e)+8))
	uP = *(*int32)(unsafe.Add(a, uint32(P)+48))
	Oo = int32(uint32(uP) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(uO+On))) = uint8(Oo)
	uQ = uP
ba:
	uR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uR + 1
	Op = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(uR+Op))) = uint8(uQ)
	bd = *(*int32)(unsafe.Add(a, uint32(P)+28))
	m.StepsLeft = d - 1
	Fn12222(m, bd)
	a = m.M
	d = m.StepsLeft
	uS = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	uT = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if uint32(uS) < uint32(uT) {
		goto bb
	}
	aS = uT
bc:
	if aS == 0 {
		goto T
	}
	if aS != 0 {
		goto bd
	}
be:
	Os = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Os + aS
	Ot = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = Ot + aS
	Ou = *(*int32)(unsafe.Add(a, uint32(P)+20))
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = Ou + aS
	Ov = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = Ov - aS
	uU = *(*int32)(unsafe.Add(a, uint32(bd)+20))
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = uU - aS
	if uU != aS {
		goto T
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = Ow
T:
	uV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if 0 < uV {
		goto bf
	}
bg:
	Ox = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = base.B2i32(Ox == 0)
	goto a
au:
	if dH != 666 {
		e7 = dH
		goto aG
	}
	vk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if vk == 0 {
		eS = l0
		dC = l1
		cJ = b
		goto aJ
	}
	goto x
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	goto O
aw:
	it = 128
	goto ax
ay:
	dJ = iu | 32
	goto az
aA:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ix + dK
	vv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	vw = int32(uint32(iy) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ix+vv))) = uint8(vw)
	iz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iz + dK
	vx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vy = int32(uint32(iy) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(iz+vx))) = uint8(vy)
	iA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iA + dK
	vz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	vA = int32(uint32(iB) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(iA+vz))) = uint8(vA)
	iC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iC + dK
	vB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iC+vB))) = uint8(iB)
	goto aB
aC:
	am = iD
	goto aD
aE:
	vC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	vD = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	base.MemoryCopy(m, vC, vD, am)
	goto aF
N:
	J0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J1 = *(*int32)(unsafe.Add(a, uint32(J0)+44))
	if J1 != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn12222(m, a5)
	a = m.M
	d = m.StepsLeft
	sl = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(sl) < uint32(sm) {
		goto bj
	}
	aJ = sm
bk:
	if aJ == 0 {
		goto U
	}
	if aJ != 0 {
		goto bl
	}
bm:
	Kj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Kj + aJ
	Kk = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = Kk + aJ
	Kl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Kl + aJ
	Km = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Km - aJ
	sn = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	*(*int32)(unsafe.Add(a, uint32(a5)+20)) = sn - aJ
	if sn != aJ {
		goto U
	}
	Kn = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = Kn
U:
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Ko == 0 {
		goto O
	}
	ak = b
	goto b
M:
	GG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+36))
	if GH == 0 {
		goto D
	}
	GI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dq = GI
bn:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eB == GJ {
		goto bo
	}
	hs = eB
	dw = dq
	rc = p1
bp:
	rd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	re = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rd + re
	Iu = *(*int32)(unsafe.Add(a, uint32(rc)+36))
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(rd+Iu))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hs + re
	Iv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(Iv+hs))) = uint8(rf)
	if rf != 0 {
		dq = dw
		goto bn
	}
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+44))
	if Ix == 0 {
		goto D
	}
	rg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(rg) <= uint32(dw) {
		goto D
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = Iz + dw
	cm = rg - dw
	cn = 0
	if ag == cn {
		goto bq
	}
	eK = Iy ^ -1
	if 23 <= uint32(cm) {
		goto br
	}
	hC = ag
	eQ = cm
	hD = eK
bs:
	if 8 <= uint32(eQ) {
		goto bt
	}
	bI = hC
	bJ = eQ
	eR = hD
bu:
	if bJ == 0 {
		bK = eR
		goto c
	}
	JM = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	JN = *(*int32)(unsafe.Add(a, uint32((JM^eR)&255<<2)+uint32(_consts[19])))
	hG = JN ^ int32(uint32(eR)>>8)
	if bJ == 1 {
		bK = hG
		goto c
	}
	JO = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+1)))
	sd = 2
	JP = *(*int32)(unsafe.Add(a, uint32((JO^hG)&255<<(uint(sd)%32))+uint32(_consts[19])))
	hH = JP ^ int32(uint32(hG)>>8)
	if bJ == sd {
		bK = hH
		goto c
	}
	JQ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+2)))
	JR = *(*int32)(unsafe.Add(a, uint32((JQ^hH)&255<<2)+uint32(_consts[19])))
	hI = JR ^ int32(uint32(hH)>>8)
	if bJ == 3 {
		bK = hI
		goto c
	}
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+3)))
	JT = *(*int32)(unsafe.Add(a, uint32((JS^hI)&255<<2)+uint32(_consts[19])))
	hJ = JT ^ int32(uint32(hI)>>8)
	if bJ == 4 {
		bK = hJ
		goto c
	}
	JU = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+4)))
	JV = *(*int32)(unsafe.Add(a, uint32((JU^hJ)&255<<2)+uint32(_consts[19])))
	hK = JV ^ int32(uint32(hJ)>>8)
	if bJ == 5 {
		bK = hK
		goto c
	}
	JW = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+5)))
	JX = *(*int32)(unsafe.Add(a, uint32((JW^hK)&255<<2)+uint32(_consts[19])))
	hL = JX ^ int32(uint32(hK)>>8)
	if bJ == 6 {
		bK = hL
		goto c
	}
	JY = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+6)))
	JZ = *(*int32)(unsafe.Add(a, uint32((JY^hL)&255<<2)+uint32(_consts[19])))
	bK = JZ ^ int32(uint32(hL)>>8)
c:
	se = bK ^ -1
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = se
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 103
	goto N
L:
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Dn = *(*int32)(unsafe.Add(a, uint32(Dm)+28))
	if Dn != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 91
	goto M
K:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+16))
	if km != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 73
	goto L
aH:
	e8 = 0
	m.StepsLeft = d - 1
	vL = Fn2138(m, e8, e8, e8)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = vL
	iG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iG + e9
	vM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vN = 31
	*(*uint8)(unsafe.Add(a, uint32(iG+vM))) = uint8(vN)
	iH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iH + e9
	vO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vP = 139
	*(*uint8)(unsafe.Add(a, uint32(iH+vO))) = uint8(vP)
	iI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iI + e9
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vR = 8
	*(*uint8)(unsafe.Add(a, uint32(iI+vQ))) = uint8(vR)
	cs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cs == 0 {
		goto bA
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iZ + 1
	i0 = 2
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wa = *(*int32)(unsafe.Add(a, uint32(cs)))
	i1 = 0
	wb = *(*int32)(unsafe.Add(a, uint32(cs)+44))
	if wb != 0 {
		goto bB
	}
	i2 = i1
bC:
	wc = *(*int32)(unsafe.Add(a, uint32(cs)+16))
	if wc != 0 {
		goto bD
	}
	i3 = 0
bE:
	wd = *(*int32)(unsafe.Add(a, uint32(cs)+28))
	if wd != 0 {
		goto bF
	}
	i4 = 0
bG:
	we = *(*int32)(unsafe.Add(a, uint32(cs)+36))
	if we != 0 {
		goto bH
	}
	i5 = 0
bI:
	wf = base.B2i32(wa != i1) | i2 | i3 | i4 | i5
	*(*uint8)(unsafe.Add(a, uint32(iZ+v9))) = uint8(wf)
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i6 + dL
	wg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+4))
	*(*uint8)(unsafe.Add(a, uint32(i6+wg))) = uint8(wi)
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i7 + dL
	wj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+4))
	wm = int32(uint32(wl) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(i7+wj))) = uint8(wm)
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i8 + dL
	wn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(wo)+6)))
	*(*uint8)(unsafe.Add(a, uint32(i8+wn))) = uint8(wp)
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i9 + dL
	wq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ws = int32(*(*uint8)(unsafe.Add(a, uint32(wr)+7)))
	*(*uint8)(unsafe.Add(a, uint32(i9+wq))) = uint8(ws)
	ja = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ja != 9 {
		goto bJ
	}
	je = i0
bK:
	jf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jg = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jf + jg
	wu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(jf+wu))) = uint8(je)
	jh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jh + jg
	wv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ww = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+12))
	*(*uint8)(unsafe.Add(a, uint32(jh+wv))) = uint8(wx)
	fa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wy = *(*int32)(unsafe.Add(a, uint32(fa)+16))
	if wy != 0 {
		goto bL
	}
	jl = fa
bM:
	wG = *(*int32)(unsafe.Add(a, uint32(jl)+44))
	if wG != 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 69
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto K
bP:
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kk = x8
	goto aI
bA:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iJ + cQ
	vS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(iJ+vS))) = uint8(cR)
	iK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iK + cQ
	vT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iK+vT))) = uint8(cR)
	iL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iL + cQ
	vU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iL+vU))) = uint8(cR)
	iM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iM + cQ
	vV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iM+vV))) = uint8(cR)
	iN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iN + cQ
	vW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iN+vW))) = uint8(cR)
	iO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if iO != 9 {
		goto bQ
	}
	iS = 2
bR:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iT + iU
	vY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(iT+vY))) = uint8(iS)
	iV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iV + iU
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v0 = 3
	*(*uint8)(unsafe.Add(a, uint32(iV+vZ))) = uint8(v0)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 113
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn12222(m, aU)
	a = m.M
	d = m.StepsLeft
	iW = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(iW) < uint32(iX) {
		goto bS
	}
	an = iX
bT:
	if an == 0 {
		goto V
	}
	if an != 0 {
		goto bU
	}
bV:
	v3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v3 + an
	v4 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = v4 + an
	v5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v5 + an
	v6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v6 - an
	iY = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = iY - an
	if iY != an {
		goto V
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = v7
V:
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v8 == 0 {
		goto bP
	}
	ak = b
	goto b
bQ:
	iP = 4
	vX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < vX {
		goto bW
	}
	iQ = 0
bX:
	if iO < 2 {
		goto bY
	}
	iR = iQ
bZ:
	iS = iR
	goto bR
bW:
	iQ = iP
	goto bX
bY:
	iR = iP
	goto bZ
bS:
	an = iW
	goto bT
bU:
	v1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v2 = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	base.MemoryCopy(m, v1, v2, an)
	goto bV
bB:
	i2 = i0
	goto bC
bD:
	i3 = 4
	goto bE
bF:
	i4 = 8
	goto bG
bH:
	i5 = 16
	goto bI
bJ:
	jb = 4
	wt = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 1 < wt {
		goto b0
	}
	jc = 0
b1:
	if ja < 2 {
		goto b2
	}
	jd = jc
b3:
	je = jd
	goto bK
b0:
	jc = jb
	goto b1
b2:
	jd = jb
	goto b3
bL:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ji + jj
	wz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wA = *(*int32)(unsafe.Add(a, uint32(fa)+20))
	*(*uint8)(unsafe.Add(a, uint32(ji+wz))) = uint8(wA)
	jk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jk + jj
	wB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+20))
	wE = int32(uint32(wD) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(jk+wB))) = uint8(wE)
	wF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jl = wF
	goto bM
bN:
	wH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bO = 0
	if Z == bO {
		goto b4
	}
	dM = wH ^ -1
	if 23 <= uint32(bN) {
		goto b5
	}
	fk = Z
	dS = bN
	fl = dM
b6:
	if 8 <= uint32(dS) {
		goto b7
	}
	bg = fk
	bh = dS
	dT = fl
b8:
	if bh == 0 {
		bi = dT
		goto d
	}
	xU = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	xV = *(*int32)(unsafe.Add(a, uint32((xU^dT)&255<<2)+uint32(_consts[19])))
	fo = xV ^ int32(uint32(dT)>>8)
	if bh == 1 {
		bi = fo
		goto d
	}
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+1)))
	ki = 2
	xX = *(*int32)(unsafe.Add(a, uint32((xW^fo)&255<<(uint(ki)%32))+uint32(_consts[19])))
	fp = xX ^ int32(uint32(fo)>>8)
	if bh == ki {
		bi = fp
		goto d
	}
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+2)))
	xZ = *(*int32)(unsafe.Add(a, uint32((xY^fp)&255<<2)+uint32(_consts[19])))
	fq = xZ ^ int32(uint32(fp)>>8)
	if bh == 3 {
		bi = fq
		goto d
	}
	x0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+3)))
	x1 = *(*int32)(unsafe.Add(a, uint32((x0^fq)&255<<2)+uint32(_consts[19])))
	fr = x1 ^ int32(uint32(fq)>>8)
	if bh == 4 {
		bi = fr
		goto d
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	x3 = *(*int32)(unsafe.Add(a, uint32((x2^fr)&255<<2)+uint32(_consts[19])))
	fs = x3 ^ int32(uint32(fr)>>8)
	if bh == 5 {
		bi = fs
		goto d
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+5)))
	x5 = *(*int32)(unsafe.Add(a, uint32((x4^fs)&255<<2)+uint32(_consts[19])))
	ft = x5 ^ int32(uint32(fs)>>8)
	if bh == 6 {
		bi = ft
		goto d
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+6)))
	x7 = *(*int32)(unsafe.Add(a, uint32((x6^ft)&255<<2)+uint32(_consts[19])))
	bi = x7 ^ int32(uint32(ft)>>8)
d:
	kj = bi ^ -1
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = kj
	goto bO
b4:
	kj = 0
	goto b9
b5:
	if Z&3 == 0 {
		bP = Z
		ct = bN
		cu = dM
		goto n
	}
	wI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	wJ = *(*int32)(unsafe.Add(a, uint32((wI^dM)&255<<2)+uint32(_consts[19])))
	fb = wJ ^ int32(uint32(dM)>>8)
	jm = 1
	jn = bN - jm
	fc = 0
	jo = Z + jm
	if base.B2i32(jn == fc)|base.B2i32(jo&3 == fc) == fc {
		goto ca
	}
	bP = jo
	ct = jn
	cu = fb
n:
	fj = base.I32_div_u_s(ct, int32(20))
	ju = fj - 1
	if ju == 0 {
		goto cb
	}
	bQ = bP
	jv = cu
	jw = 0
	jx = ju
	jy = bO
	jz = bO
	jA = bO
cc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	dN = wQ ^ jv
	cS = 22
	Q = 1020
	wR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cS)%32))&Q)+uint32(_consts[20])))
	cT = 14
	wS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cT)%32))&Q)+uint32(_consts[21])))
	cU = 6
	wT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dN)>>(uint(cU)%32))&Q)+uint32(_consts[22])))
	cV = 255
	cW = 2
	wU = *(*int32)(unsafe.Add(a, uint32(dN&cV<<(uint(cW)%32))+uint32(_consts[23])))
	jB = wR ^ (wS ^ (wT ^ wU))
	wV = *(*int32)(unsafe.Add(a, uint32(bQ+16)))
	dO = wV ^ jy
	wW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cS)%32))&Q)+uint32(_consts[20])))
	wX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cT)%32))&Q)+uint32(_consts[21])))
	wY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dO)>>(uint(cU)%32))&Q)+uint32(_consts[22])))
	wZ = *(*int32)(unsafe.Add(a, uint32(dO&cV<<(uint(cW)%32))+uint32(_consts[23])))
	jC = wW ^ (wX ^ (wY ^ wZ))
	w0 = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	dP = w0 ^ jz
	w1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cS)%32))&Q)+uint32(_consts[20])))
	w2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cT)%32))&Q)+uint32(_consts[21])))
	w3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dP)>>(uint(cU)%32))&Q)+uint32(_consts[22])))
	w4 = *(*int32)(unsafe.Add(a, uint32(dP&cV<<(uint(cW)%32))+uint32(_consts[23])))
	jD = w1 ^ (w2 ^ (w3 ^ w4))
	w5 = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	dQ = w5 ^ jw
	w6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cS)%32))&Q)+uint32(_consts[20])))
	w7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cT)%32))&Q)+uint32(_consts[21])))
	w8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dQ)>>(uint(cU)%32))&Q)+uint32(_consts[22])))
	w9 = *(*int32)(unsafe.Add(a, uint32(dQ&cV<<(uint(cW)%32))+uint32(_consts[23])))
	jE = w6 ^ (w7 ^ (w8 ^ w9))
	xa = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	dR = xa ^ jA
	xb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cS)%32))&Q)+uint32(_consts[20])))
	xc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cT)%32))&Q)+uint32(_consts[21])))
	xd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dR)>>(uint(cU)%32))&Q)+uint32(_consts[22])))
	xe = *(*int32)(unsafe.Add(a, uint32(dR&cV<<(uint(cW)%32))+uint32(_consts[23])))
	jF = xb ^ (xc ^ (xd ^ xe))
	jG = jx - 1
	if jG != 0 {
		bQ = bQ + 20
		jv = jB
		jw = jE
		jx = jG
		jy = jC
		jz = jD
		jA = jF
		goto cc
	}
	jH = 20
	bR = bP + fj*jH - jH
	jI = jB
	jJ = jE
	jK = jC
	jL = jD
	jM = jF
cd:
	xf = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	xg = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	xh = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	xi = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	xj = *(*int32)(unsafe.Add(a, uint32(bR)))
	jN = xj ^ jI
	q = 8
	r = 255
	s = 2
	xk = *(*int32)(unsafe.Add(a, uint32(jN&r<<(uint(s)%32))+uint32(_consts[19])))
	jO = int32(uint32(jN)>>(uint(q)%32)) ^ xk
	xl = *(*int32)(unsafe.Add(a, uint32(jO&r<<(uint(s)%32))+uint32(_consts[19])))
	jP = int32(uint32(jO)>>(uint(q)%32)) ^ xl
	xm = *(*int32)(unsafe.Add(a, uint32(jP&r<<(uint(s)%32))+uint32(_consts[19])))
	jQ = int32(uint32(jP)>>(uint(q)%32)) ^ xm
	xn = *(*int32)(unsafe.Add(a, uint32(jQ&r<<(uint(s)%32))+uint32(_consts[19])))
	jR = xi ^ (xn ^ jM) ^ int32(uint32(jQ)>>(uint(q)%32))
	xo = *(*int32)(unsafe.Add(a, uint32(jR&r<<(uint(s)%32))+uint32(_consts[19])))
	jS = int32(uint32(jR)>>(uint(q)%32)) ^ xo
	xp = *(*int32)(unsafe.Add(a, uint32(jS&r<<(uint(s)%32))+uint32(_consts[19])))
	jT = int32(uint32(jS)>>(uint(q)%32)) ^ xp
	xq = *(*int32)(unsafe.Add(a, uint32(jT&r<<(uint(s)%32))+uint32(_consts[19])))
	jU = int32(uint32(jT)>>(uint(q)%32)) ^ xq
	xr = *(*int32)(unsafe.Add(a, uint32(jU&r<<(uint(s)%32))+uint32(_consts[19])))
	jV = xh ^ (xr ^ jJ) ^ int32(uint32(jU)>>(uint(q)%32))
	xs = *(*int32)(unsafe.Add(a, uint32(jV&r<<(uint(s)%32))+uint32(_consts[19])))
	jW = int32(uint32(jV)>>(uint(q)%32)) ^ xs
	xt = *(*int32)(unsafe.Add(a, uint32(jW&r<<(uint(s)%32))+uint32(_consts[19])))
	jX = int32(uint32(jW)>>(uint(q)%32)) ^ xt
	xu = *(*int32)(unsafe.Add(a, uint32(jX&r<<(uint(s)%32))+uint32(_consts[19])))
	jY = int32(uint32(jX)>>(uint(q)%32)) ^ xu
	xv = *(*int32)(unsafe.Add(a, uint32(jY&r<<(uint(s)%32))+uint32(_consts[19])))
	jZ = xg ^ (xv ^ jL) ^ int32(uint32(jY)>>(uint(q)%32))
	xw = *(*int32)(unsafe.Add(a, uint32(jZ&r<<(uint(s)%32))+uint32(_consts[19])))
	j0 = int32(uint32(jZ)>>(uint(q)%32)) ^ xw
	xx = *(*int32)(unsafe.Add(a, uint32(j0&r<<(uint(s)%32))+uint32(_consts[19])))
	j1 = int32(uint32(j0)>>(uint(q)%32)) ^ xx
	xy = *(*int32)(unsafe.Add(a, uint32(j1&r<<(uint(s)%32))+uint32(_consts[19])))
	j2 = int32(uint32(j1)>>(uint(q)%32)) ^ xy
	xz = *(*int32)(unsafe.Add(a, uint32(j2&r<<(uint(s)%32))+uint32(_consts[19])))
	j3 = xf ^ (xz ^ jK) ^ int32(uint32(j2)>>(uint(q)%32))
	xA = *(*int32)(unsafe.Add(a, uint32(j3&r<<(uint(s)%32))+uint32(_consts[19])))
	j4 = int32(uint32(j3)>>(uint(q)%32)) ^ xA
	xB = *(*int32)(unsafe.Add(a, uint32(j4&r<<(uint(s)%32))+uint32(_consts[19])))
	j5 = int32(uint32(j4)>>(uint(q)%32)) ^ xB
	xC = *(*int32)(unsafe.Add(a, uint32(j5&r<<(uint(s)%32))+uint32(_consts[19])))
	j6 = int32(uint32(j5)>>(uint(q)%32)) ^ xC
	xD = *(*int32)(unsafe.Add(a, uint32(j6&r<<(uint(s)%32))+uint32(_consts[19])))
	fk = bR + 20
	dS = ct + fj*-20
	fl = int32(uint32(j6)>>(uint(q)%32)) ^ xD
	goto b6
ca:
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	fd = 2
	wL = *(*int32)(unsafe.Add(a, uint32((wK^fb)&255<<(uint(fd)%32))+uint32(_consts[19])))
	fe = wL ^ int32(uint32(fb)>>8)
	jp = bN - fd
	ff = 0
	jq = Z + fd
	if base.B2i32(jp == ff)|base.B2i32(jq&3 == ff) != ff {
		bP = jq
		ct = jp
		cu = fe
		goto n
	}
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	wN = *(*int32)(unsafe.Add(a, uint32((wM^fe)&255<<2)+uint32(_consts[19])))
	fg = wN ^ int32(uint32(fe)>>8)
	fh = 3
	jr = bN - fh
	fi = 0
	js = Z + fh
	if base.B2i32(jr == fi)|base.B2i32(js&fh == fi) != fi {
		bP = js
		ct = jr
		cu = fg
		goto n
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	wP = *(*int32)(unsafe.Add(a, uint32((wO^fg)&255<<2)+uint32(_consts[19])))
	jt = 4
	bP = Z + jt
	ct = bN - jt
	cu = wP ^ int32(uint32(fg)>>8)
	goto n
cb:
	bR = bP
	jI = cu
	jJ = 0
	jK = bO
	jL = bO
	jM = bO
	goto cd
b7:
	ao = fk
	j7 = dS
	fm = fl
ce:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bf = 255
	aV = 2
	xF = *(*int32)(unsafe.Add(a, uint32((xE^fm)&bf<<(uint(aV)%32))+uint32(_consts[19])))
	ap = 8
	j8 = xF ^ int32(uint32(fm)>>(uint(ap)%32))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(ao+1))))
	xH = *(*int32)(unsafe.Add(a, uint32((xG^j8)&bf<<(uint(aV)%32))+uint32(_consts[19])))
	j9 = int32(uint32(j8)>>(uint(ap)%32)) ^ xH
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(ao+aV))))
	xJ = *(*int32)(unsafe.Add(a, uint32((xI^j9)&bf<<(uint(aV)%32))+uint32(_consts[19])))
	ka = int32(uint32(j9)>>(uint(ap)%32)) ^ xJ
	xK = int32(*(*uint8)(unsafe.Add(a, uint32(ao+3))))
	xL = *(*int32)(unsafe.Add(a, uint32((xK^ka)&bf<<(uint(aV)%32))+uint32(_consts[19])))
	kb = int32(uint32(ka)>>(uint(ap)%32)) ^ xL
	xM = int32(*(*uint8)(unsafe.Add(a, uint32(ao+4))))
	xN = *(*int32)(unsafe.Add(a, uint32((xM^kb)&bf<<(uint(aV)%32))+uint32(_consts[19])))
	kc = int32(uint32(kb)>>(uint(ap)%32)) ^ xN
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(ao+5))))
	xP = *(*int32)(unsafe.Add(a, uint32((xO^kc)&bf<<(uint(aV)%32))+uint32(_consts[19])))
	kd = int32(uint32(kc)>>(uint(ap)%32)) ^ xP
	xQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao+6))))
	xR = *(*int32)(unsafe.Add(a, uint32((xQ^kd)&bf<<(uint(aV)%32))+uint32(_consts[19])))
	ke = int32(uint32(kd)>>(uint(ap)%32)) ^ xR
	kf = 7
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(ao+kf))))
	xT = *(*int32)(unsafe.Add(a, uint32((xS^ke)&bf<<(uint(aV)%32))+uint32(_consts[19])))
	kg = int32(uint32(ke)>>(uint(ap)%32)) ^ xT
	kh = ao + ap
	fn = j7 - ap
	if uint32(kf) < uint32(fn) {
		ao = kh
		j7 = fn
		fm = kg
		goto ce
	}
	bg = kh
	bh = fn
	dT = kg
	goto b8
by:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(kl)+20)))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fu = x9 - ko
	if uint32(kn) < uint32(bS+fu) {
		goto cf
	}
	c8 = bS
	eb = fu
	mM = ko
	mN = km
cg:
	if eb != 0 {
		goto ch
	}
ci:
	BR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gb = BR + eb
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gb
	BS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+44))
	mO = 0
	if base.B2i32(BT == mO)|base.B2i32(uint32(gb) <= uint32(c8)) == mO {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto bz
cf:
	dU = kn - bS
	if dU != 0 {
		goto cl
	}
cm:
	fv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fv
	ye = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+44))
	kp = 0
	if base.B2i32(yf == kp)|base.B2i32(uint32(fv) <= uint32(bS)) == kp {
		goto cn
	}
co:
	zI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = zI + dU
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	lo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	if lo == 16 {
		goto cp
	}
	if lo < 8 {
		goto cq
	}
	lt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lt + 1
	zN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(lt+zN))) = uint8(zO)
	zP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = uint16(zP)
	zQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	lu = zQ - 8
cr:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = lu
cq:
	lv = *(*int32)(unsafe.Add(a, uint32(f)+20))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(lv) < uint32(lw) {
		goto cs
	}
	as = lw
ct:
	if as == 0 {
		goto W
	}
	if as != 0 {
		goto cu
	}
cv:
	zT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = zT + as
	zU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = zU + as
	zV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = zV + as
	zW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = zW - as
	lx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lx - as
	if as != lx {
		goto W
	}
	zX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = zX
W:
	zY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if zY != 0 {
		ak = b
		goto b
	}
	fP = fu - dU
	ly = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ly) < uint32(fP) {
		goto cw
	}
	mL = fP
cx:
	BN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	BO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+16))
	c8 = 0
	eb = mL
	mM = BN
	mN = BP
	goto cg
cl:
	ya = *(*int32)(unsafe.Add(a, uint32(b)+8))
	yb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yc = *(*int32)(unsafe.Add(a, uint32(yb)+16))
	yd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, ya+bS, yc+yd, dU)
	goto cm
cn:
	yg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	yh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = yh + bS
	bT = fv - bS
	bU = 0
	if aa == bU {
		goto cy
	}
	dV = yg ^ -1
	if 23 <= uint32(bT) {
		goto cz
	}
	fF = aa
	d1 = bT
	fG = dV
cA:
	if 8 <= uint32(d1) {
		goto cB
	}
	bk = fF
	bl = d1
	d2 = fG
cC:
	if bl == 0 {
		bm = d2
		goto e
	}
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	zv = *(*int32)(unsafe.Add(a, uint32((zu^d2)&255<<2)+uint32(_consts[19])))
	fJ = zv ^ int32(uint32(d2)>>8)
	if bl == 1 {
		bm = fJ
		goto e
	}
	zw = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	lm = 2
	zx = *(*int32)(unsafe.Add(a, uint32((zw^fJ)&255<<(uint(lm)%32))+uint32(_consts[19])))
	fK = zx ^ int32(uint32(fJ)>>8)
	if bl == lm {
		bm = fK
		goto e
	}
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+2)))
	zz = *(*int32)(unsafe.Add(a, uint32((zy^fK)&255<<2)+uint32(_consts[19])))
	fL = zz ^ int32(uint32(fK)>>8)
	if bl == 3 {
		bm = fL
		goto e
	}
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+3)))
	zB = *(*int32)(unsafe.Add(a, uint32((zA^fL)&255<<2)+uint32(_consts[19])))
	fM = zB ^ int32(uint32(fL)>>8)
	if bl == 4 {
		bm = fM
		goto e
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	zD = *(*int32)(unsafe.Add(a, uint32((zC^fM)&255<<2)+uint32(_consts[19])))
	fN = zD ^ int32(uint32(fM)>>8)
	if bl == 5 {
		bm = fN
		goto e
	}
	zE = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+5)))
	zF = *(*int32)(unsafe.Add(a, uint32((zE^fN)&255<<2)+uint32(_consts[19])))
	fO = zF ^ int32(uint32(fN)>>8)
	if bl == 6 {
		bm = fO
		goto e
	}
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+6)))
	zH = *(*int32)(unsafe.Add(a, uint32((zG^fO)&255<<2)+uint32(_consts[19])))
	bm = zH ^ int32(uint32(fO)>>8)
e:
	ln = bm ^ -1
cD:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ln
	goto co
cy:
	ln = 0
	goto cD
cz:
	if aa&3 == 0 {
		bV = aa
		cv = bT
		cw = dV
		goto o
	}
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	yj = *(*int32)(unsafe.Add(a, uint32((yi^dV)&255<<2)+uint32(_consts[19])))
	fw = yj ^ int32(uint32(dV)>>8)
	kq = 1
	kr = bT - kq
	fx = 0
	ks = aa + kq
	if base.B2i32(kr == fx)|base.B2i32(ks&3 == fx) == fx {
		goto cE
	}
	bV = ks
	cv = kr
	cw = fw
o:
	fE = base.I32_div_u_s(cv, int32(20))
	ky = fE - 1
	if ky == 0 {
		goto cF
	}
	bW = bV
	kz = cw
	kA = 0
	kB = ky
	kC = bU
	kD = bU
	kE = bU
cG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	yq = *(*int32)(unsafe.Add(a, uint32(bW)))
	dW = yq ^ kz
	cX = 22
	R = 1020
	yr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cX)%32))&R)+uint32(_consts[20])))
	cY = 14
	ys = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cY)%32))&R)+uint32(_consts[21])))
	cZ = 6
	yt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dW)>>(uint(cZ)%32))&R)+uint32(_consts[22])))
	c0 = 255
	c1 = 2
	yu = *(*int32)(unsafe.Add(a, uint32(dW&c0<<(uint(c1)%32))+uint32(_consts[23])))
	kF = yr ^ (ys ^ (yt ^ yu))
	yv = *(*int32)(unsafe.Add(a, uint32(bW+16)))
	dX = yv ^ kC
	yw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cX)%32))&R)+uint32(_consts[20])))
	yx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cY)%32))&R)+uint32(_consts[21])))
	yy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dX)>>(uint(cZ)%32))&R)+uint32(_consts[22])))
	yz = *(*int32)(unsafe.Add(a, uint32(dX&c0<<(uint(c1)%32))+uint32(_consts[23])))
	kG = yw ^ (yx ^ (yy ^ yz))
	yA = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	dY = yA ^ kD
	yB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cX)%32))&R)+uint32(_consts[20])))
	yC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cY)%32))&R)+uint32(_consts[21])))
	yD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dY)>>(uint(cZ)%32))&R)+uint32(_consts[22])))
	yE = *(*int32)(unsafe.Add(a, uint32(dY&c0<<(uint(c1)%32))+uint32(_consts[23])))
	kH = yB ^ (yC ^ (yD ^ yE))
	yF = *(*int32)(unsafe.Add(a, uint32(bW+8)))
	dZ = yF ^ kA
	yG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cX)%32))&R)+uint32(_consts[20])))
	yH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cY)%32))&R)+uint32(_consts[21])))
	yI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dZ)>>(uint(cZ)%32))&R)+uint32(_consts[22])))
	yJ = *(*int32)(unsafe.Add(a, uint32(dZ&c0<<(uint(c1)%32))+uint32(_consts[23])))
	kI = yG ^ (yH ^ (yI ^ yJ))
	yK = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	d0 = yK ^ kE
	yL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cX)%32))&R)+uint32(_consts[20])))
	yM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cY)%32))&R)+uint32(_consts[21])))
	yN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d0)>>(uint(cZ)%32))&R)+uint32(_consts[22])))
	yO = *(*int32)(unsafe.Add(a, uint32(d0&c0<<(uint(c1)%32))+uint32(_consts[23])))
	kJ = yL ^ (yM ^ (yN ^ yO))
	kK = kB - 1
	if kK != 0 {
		bW = bW + 20
		kz = kF
		kA = kI
		kB = kK
		kC = kG
		kD = kH
		kE = kJ
		goto cG
	}
	kL = 20
	bX = bV + fE*kL - kL
	kM = kF
	kN = kI
	kO = kG
	kP = kH
	kQ = kJ
cH:
	yP = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	yQ = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	yR = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	yS = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	yT = *(*int32)(unsafe.Add(a, uint32(bX)))
	kR = yT ^ kM
	t = 8
	u = 255
	v = 2
	yU = *(*int32)(unsafe.Add(a, uint32(kR&u<<(uint(v)%32))+uint32(_consts[19])))
	kS = int32(uint32(kR)>>(uint(t)%32)) ^ yU
	yV = *(*int32)(unsafe.Add(a, uint32(kS&u<<(uint(v)%32))+uint32(_consts[19])))
	kT = int32(uint32(kS)>>(uint(t)%32)) ^ yV
	yW = *(*int32)(unsafe.Add(a, uint32(kT&u<<(uint(v)%32))+uint32(_consts[19])))
	kU = int32(uint32(kT)>>(uint(t)%32)) ^ yW
	yX = *(*int32)(unsafe.Add(a, uint32(kU&u<<(uint(v)%32))+uint32(_consts[19])))
	kV = yS ^ (yX ^ kQ) ^ int32(uint32(kU)>>(uint(t)%32))
	yY = *(*int32)(unsafe.Add(a, uint32(kV&u<<(uint(v)%32))+uint32(_consts[19])))
	kW = int32(uint32(kV)>>(uint(t)%32)) ^ yY
	yZ = *(*int32)(unsafe.Add(a, uint32(kW&u<<(uint(v)%32))+uint32(_consts[19])))
	kX = int32(uint32(kW)>>(uint(t)%32)) ^ yZ
	y0 = *(*int32)(unsafe.Add(a, uint32(kX&u<<(uint(v)%32))+uint32(_consts[19])))
	kY = int32(uint32(kX)>>(uint(t)%32)) ^ y0
	y1 = *(*int32)(unsafe.Add(a, uint32(kY&u<<(uint(v)%32))+uint32(_consts[19])))
	kZ = yR ^ (y1 ^ kN) ^ int32(uint32(kY)>>(uint(t)%32))
	y2 = *(*int32)(unsafe.Add(a, uint32(kZ&u<<(uint(v)%32))+uint32(_consts[19])))
	k0 = int32(uint32(kZ)>>(uint(t)%32)) ^ y2
	y3 = *(*int32)(unsafe.Add(a, uint32(k0&u<<(uint(v)%32))+uint32(_consts[19])))
	k1 = int32(uint32(k0)>>(uint(t)%32)) ^ y3
	y4 = *(*int32)(unsafe.Add(a, uint32(k1&u<<(uint(v)%32))+uint32(_consts[19])))
	k2 = int32(uint32(k1)>>(uint(t)%32)) ^ y4
	y5 = *(*int32)(unsafe.Add(a, uint32(k2&u<<(uint(v)%32))+uint32(_consts[19])))
	k3 = yQ ^ (y5 ^ kP) ^ int32(uint32(k2)>>(uint(t)%32))
	y6 = *(*int32)(unsafe.Add(a, uint32(k3&u<<(uint(v)%32))+uint32(_consts[19])))
	k4 = int32(uint32(k3)>>(uint(t)%32)) ^ y6
	y7 = *(*int32)(unsafe.Add(a, uint32(k4&u<<(uint(v)%32))+uint32(_consts[19])))
	k5 = int32(uint32(k4)>>(uint(t)%32)) ^ y7
	y8 = *(*int32)(unsafe.Add(a, uint32(k5&u<<(uint(v)%32))+uint32(_consts[19])))
	k6 = int32(uint32(k5)>>(uint(t)%32)) ^ y8
	y9 = *(*int32)(unsafe.Add(a, uint32(k6&u<<(uint(v)%32))+uint32(_consts[19])))
	k7 = yP ^ (y9 ^ kO) ^ int32(uint32(k6)>>(uint(t)%32))
	za = *(*int32)(unsafe.Add(a, uint32(k7&u<<(uint(v)%32))+uint32(_consts[19])))
	k8 = int32(uint32(k7)>>(uint(t)%32)) ^ za
	zb = *(*int32)(unsafe.Add(a, uint32(k8&u<<(uint(v)%32))+uint32(_consts[19])))
	k9 = int32(uint32(k8)>>(uint(t)%32)) ^ zb
	zc = *(*int32)(unsafe.Add(a, uint32(k9&u<<(uint(v)%32))+uint32(_consts[19])))
	la = int32(uint32(k9)>>(uint(t)%32)) ^ zc
	zd = *(*int32)(unsafe.Add(a, uint32(la&u<<(uint(v)%32))+uint32(_consts[19])))
	fF = bX + 20
	d1 = cv + fE*-20
	fG = int32(uint32(la)>>(uint(t)%32)) ^ zd
	goto cA
cE:
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	fy = 2
	yl = *(*int32)(unsafe.Add(a, uint32((yk^fw)&255<<(uint(fy)%32))+uint32(_consts[19])))
	fz = yl ^ int32(uint32(fw)>>8)
	kt = bT - fy
	fA = 0
	ku = aa + fy
	if base.B2i32(kt == fA)|base.B2i32(ku&3 == fA) != fA {
		bV = ku
		cv = kt
		cw = fz
		goto o
	}
	ym = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+2)))
	yn = *(*int32)(unsafe.Add(a, uint32((ym^fz)&255<<2)+uint32(_consts[19])))
	fB = yn ^ int32(uint32(fz)>>8)
	fC = 3
	kv = bT - fC
	fD = 0
	kw = aa + fC
	if base.B2i32(kv == fD)|base.B2i32(kw&fC == fD) != fD {
		bV = kw
		cv = kv
		cw = fB
		goto o
	}
	yo = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+3)))
	yp = *(*int32)(unsafe.Add(a, uint32((yo^fB)&255<<2)+uint32(_consts[19])))
	kx = 4
	bV = aa + kx
	cv = bT - kx
	cw = yp ^ int32(uint32(fB)>>8)
	goto o
cF:
	bX = bV
	kM = cw
	kN = 0
	kO = bU
	kP = bU
	kQ = bU
	goto cH
cB:
	aq = fF
	lb = d1
	fH = fG
cI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ze = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bj = 255
	aW = 2
	zf = *(*int32)(unsafe.Add(a, uint32((ze^fH)&bj<<(uint(aW)%32))+uint32(_consts[19])))
	ar = 8
	lc = zf ^ int32(uint32(fH)>>(uint(ar)%32))
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(aq+1))))
	zh = *(*int32)(unsafe.Add(a, uint32((zg^lc)&bj<<(uint(aW)%32))+uint32(_consts[19])))
	ld = int32(uint32(lc)>>(uint(ar)%32)) ^ zh
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(aq+aW))))
	zj = *(*int32)(unsafe.Add(a, uint32((zi^ld)&bj<<(uint(aW)%32))+uint32(_consts[19])))
	le = int32(uint32(ld)>>(uint(ar)%32)) ^ zj
	zk = int32(*(*uint8)(unsafe.Add(a, uint32(aq+3))))
	zl = *(*int32)(unsafe.Add(a, uint32((zk^le)&bj<<(uint(aW)%32))+uint32(_consts[19])))
	lf = int32(uint32(le)>>(uint(ar)%32)) ^ zl
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(aq+4))))
	zn = *(*int32)(unsafe.Add(a, uint32((zm^lf)&bj<<(uint(aW)%32))+uint32(_consts[19])))
	lg = int32(uint32(lf)>>(uint(ar)%32)) ^ zn
	zo = int32(*(*uint8)(unsafe.Add(a, uint32(aq+5))))
	zp = *(*int32)(unsafe.Add(a, uint32((zo^lg)&bj<<(uint(aW)%32))+uint32(_consts[19])))
	lh = int32(uint32(lg)>>(uint(ar)%32)) ^ zp
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(aq+6))))
	zr = *(*int32)(unsafe.Add(a, uint32((zq^lh)&bj<<(uint(aW)%32))+uint32(_consts[19])))
	li = int32(uint32(lh)>>(uint(ar)%32)) ^ zr
	lj = 7
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(aq+lj))))
	zt = *(*int32)(unsafe.Add(a, uint32((zs^li)&bj<<(uint(aW)%32))+uint32(_consts[19])))
	lk = int32(uint32(li)>>(uint(ar)%32)) ^ zt
	ll = aq + ar
	fI = lb - ar
	if uint32(lj) < uint32(fI) {
		aq = ll
		lb = fI
		fH = lk
		goto cI
	}
	bk = ll
	bl = fI
	d2 = lk
	goto cC
cp:
	lp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	lq = 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lp + lq
	zJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(lp+zJ))) = uint8(zK)
	lr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = lr + lq
	zL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(lr+zL))) = uint8(zM)
	ls = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = uint16(ls)
	lu = ls
	goto cr
cs:
	as = lv
	goto ct
cu:
	zR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	zS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	base.MemoryCopy(m, zR, zS, as)
	goto cv
cw:
	lz = fP
	c2 = ly
cJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if c2 != 0 {
		goto cK
	}
cL:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	z3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+44))
	fQ = 0
	if base.B2i32(z4 == fQ)|base.B2i32(aX == fQ) == fQ {
		goto cM
	}
cN:
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Bw + c2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	mA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if mA == 16 {
		goto cO
	}
	if mA < 8 {
		goto cP
	}
	mF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mF + 1
	BB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	BC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(mF+BB))) = uint8(BC)
	BD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = uint16(BD)
	BE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	mG = BE - 8
cQ:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = mG
cP:
	mH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(mH) < uint32(mI) {
		goto cR
	}
	av = mI
cS:
	if av == 0 {
		goto X
	}
	if av != 0 {
		goto cT
	}
cU:
	BH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = BH + av
	BI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = BI + av
	BJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = BJ + av
	BK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = BK - av
	mJ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mJ - av
	if av != mJ {
		goto X
	}
	BL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = BL
X:
	BM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if BM != 0 {
		ak = b
		goto b
	}
	ga = lz - c2
	mK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(mK) < uint32(ga) {
		lz = ga
		c2 = mK
		goto cJ
	}
	mL = ga
	goto cx
cK:
	zZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+16))
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryCopy(m, zZ, z1+z2, c2)
	goto cL
cM:
	z5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bY = 0
	if ab == bY {
		goto cV
	}
	d3 = z5 ^ -1
	if 23 <= uint32(aX) {
		goto cW
	}
	f0 = ab
	d9 = aX
	f1 = d3
cX:
	if 8 <= uint32(d9) {
		goto cY
	}
	bo = f0
	bp = d9
	ea = f1
cZ:
	if bp == 0 {
		bq = ea
		goto f
	}
	Bi = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	Bj = *(*int32)(unsafe.Add(a, uint32((Bi^ea)&255<<2)+uint32(_consts[19])))
	f4 = Bj ^ int32(uint32(ea)>>8)
	if bp == 1 {
		bq = f4
		goto f
	}
	Bk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	my = 2
	Bl = *(*int32)(unsafe.Add(a, uint32((Bk^f4)&255<<(uint(my)%32))+uint32(_consts[19])))
	f5 = Bl ^ int32(uint32(f4)>>8)
	if bp == my {
		bq = f5
		goto f
	}
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+2)))
	Bn = *(*int32)(unsafe.Add(a, uint32((Bm^f5)&255<<2)+uint32(_consts[19])))
	f6 = Bn ^ int32(uint32(f5)>>8)
	if bp == 3 {
		bq = f6
		goto f
	}
	Bo = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+3)))
	Bp = *(*int32)(unsafe.Add(a, uint32((Bo^f6)&255<<2)+uint32(_consts[19])))
	f7 = Bp ^ int32(uint32(f6)>>8)
	if bp == 4 {
		bq = f7
		goto f
	}
	Bq = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	Br = *(*int32)(unsafe.Add(a, uint32((Bq^f7)&255<<2)+uint32(_consts[19])))
	f8 = Br ^ int32(uint32(f7)>>8)
	if bp == 5 {
		bq = f8
		goto f
	}
	Bs = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+5)))
	Bt = *(*int32)(unsafe.Add(a, uint32((Bs^f8)&255<<2)+uint32(_consts[19])))
	f9 = Bt ^ int32(uint32(f8)>>8)
	if bp == 6 {
		bq = f9
		goto f
	}
	Bu = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+6)))
	Bv = *(*int32)(unsafe.Add(a, uint32((Bu^f9)&255<<2)+uint32(_consts[19])))
	bq = Bv ^ int32(uint32(f9)>>8)
f:
	mz = bq ^ -1
c0:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = mz
	goto cN
cV:
	mz = 0
	goto c0
cW:
	if ab&3 == 0 {
		bZ = ab
		cx = aX
		cy = d3
		goto p
	}
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	z7 = *(*int32)(unsafe.Add(a, uint32((z6^d3)&255<<2)+uint32(_consts[19])))
	fR = z7 ^ int32(uint32(d3)>>8)
	lA = 1
	lB = aX - lA
	fS = 0
	lC = ab + lA
	if base.B2i32(lB == fS)|base.B2i32(lC&3 == fS) == fS {
		goto c1
	}
	bZ = lC
	cx = lB
	cy = fR
p:
	fZ = base.I32_div_u_s(cx, int32(20))
	lI = fZ - 1
	if lI == 0 {
		goto c2
	}
	b0 = bZ
	lJ = cy
	lK = 0
	lL = lI
	lM = bY
	lN = bY
	lO = bY
c3:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(b0)))
	d4 = Ae ^ lJ
	c3 = 22
	S = 1020
	Af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c3)%32))&S)+uint32(_consts[20])))
	c4 = 14
	Ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c4)%32))&S)+uint32(_consts[21])))
	c5 = 6
	Ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d4)>>(uint(c5)%32))&S)+uint32(_consts[22])))
	c6 = 255
	c7 = 2
	Ai = *(*int32)(unsafe.Add(a, uint32(d4&c6<<(uint(c7)%32))+uint32(_consts[23])))
	lP = Af ^ (Ag ^ (Ah ^ Ai))
	Aj = *(*int32)(unsafe.Add(a, uint32(b0+16)))
	d5 = Aj ^ lM
	Ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c3)%32))&S)+uint32(_consts[20])))
	Al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c4)%32))&S)+uint32(_consts[21])))
	Am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d5)>>(uint(c5)%32))&S)+uint32(_consts[22])))
	An = *(*int32)(unsafe.Add(a, uint32(d5&c6<<(uint(c7)%32))+uint32(_consts[23])))
	lQ = Ak ^ (Al ^ (Am ^ An))
	Ao = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	d6 = Ao ^ lN
	Ap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c3)%32))&S)+uint32(_consts[20])))
	Aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c4)%32))&S)+uint32(_consts[21])))
	Ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d6)>>(uint(c5)%32))&S)+uint32(_consts[22])))
	As = *(*int32)(unsafe.Add(a, uint32(d6&c6<<(uint(c7)%32))+uint32(_consts[23])))
	lR = Ap ^ (Aq ^ (Ar ^ As))
	At = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	d7 = At ^ lK
	Au = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c3)%32))&S)+uint32(_consts[20])))
	Av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c4)%32))&S)+uint32(_consts[21])))
	Aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d7)>>(uint(c5)%32))&S)+uint32(_consts[22])))
	Ax = *(*int32)(unsafe.Add(a, uint32(d7&c6<<(uint(c7)%32))+uint32(_consts[23])))
	lS = Au ^ (Av ^ (Aw ^ Ax))
	Ay = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	d8 = Ay ^ lO
	Az = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c3)%32))&S)+uint32(_consts[20])))
	AA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c4)%32))&S)+uint32(_consts[21])))
	AB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d8)>>(uint(c5)%32))&S)+uint32(_consts[22])))
	AC = *(*int32)(unsafe.Add(a, uint32(d8&c6<<(uint(c7)%32))+uint32(_consts[23])))
	lT = Az ^ (AA ^ (AB ^ AC))
	lU = lL - 1
	if lU != 0 {
		b0 = b0 + 20
		lJ = lP
		lK = lS
		lL = lU
		lM = lQ
		lN = lR
		lO = lT
		goto c3
	}
	lV = 20
	b1 = bZ + fZ*lV - lV
	lW = lP
	lX = lS
	lY = lQ
	lZ = lR
	l2 = lT
c4:
	AD = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	AE = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	AF = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	AG = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	AH = *(*int32)(unsafe.Add(a, uint32(b1)))
	l3 = AH ^ lW
	w = 8
	x = 255
	y = 2
	AI = *(*int32)(unsafe.Add(a, uint32(l3&x<<(uint(y)%32))+uint32(_consts[19])))
	l4 = int32(uint32(l3)>>(uint(w)%32)) ^ AI
	AJ = *(*int32)(unsafe.Add(a, uint32(l4&x<<(uint(y)%32))+uint32(_consts[19])))
	l5 = int32(uint32(l4)>>(uint(w)%32)) ^ AJ
	AK = *(*int32)(unsafe.Add(a, uint32(l5&x<<(uint(y)%32))+uint32(_consts[19])))
	l6 = int32(uint32(l5)>>(uint(w)%32)) ^ AK
	AL = *(*int32)(unsafe.Add(a, uint32(l6&x<<(uint(y)%32))+uint32(_consts[19])))
	l7 = AG ^ (AL ^ l2) ^ int32(uint32(l6)>>(uint(w)%32))
	AM = *(*int32)(unsafe.Add(a, uint32(l7&x<<(uint(y)%32))+uint32(_consts[19])))
	l8 = int32(uint32(l7)>>(uint(w)%32)) ^ AM
	AN = *(*int32)(unsafe.Add(a, uint32(l8&x<<(uint(y)%32))+uint32(_consts[19])))
	l9 = int32(uint32(l8)>>(uint(w)%32)) ^ AN
	AO = *(*int32)(unsafe.Add(a, uint32(l9&x<<(uint(y)%32))+uint32(_consts[19])))
	ma = int32(uint32(l9)>>(uint(w)%32)) ^ AO
	AP = *(*int32)(unsafe.Add(a, uint32(ma&x<<(uint(y)%32))+uint32(_consts[19])))
	mb = AF ^ (AP ^ lX) ^ int32(uint32(ma)>>(uint(w)%32))
	AQ = *(*int32)(unsafe.Add(a, uint32(mb&x<<(uint(y)%32))+uint32(_consts[19])))
	mc = int32(uint32(mb)>>(uint(w)%32)) ^ AQ
	AR = *(*int32)(unsafe.Add(a, uint32(mc&x<<(uint(y)%32))+uint32(_consts[19])))
	md = int32(uint32(mc)>>(uint(w)%32)) ^ AR
	AS = *(*int32)(unsafe.Add(a, uint32(md&x<<(uint(y)%32))+uint32(_consts[19])))
	me = int32(uint32(md)>>(uint(w)%32)) ^ AS
	AT = *(*int32)(unsafe.Add(a, uint32(me&x<<(uint(y)%32))+uint32(_consts[19])))
	mf = AE ^ (AT ^ lZ) ^ int32(uint32(me)>>(uint(w)%32))
	AU = *(*int32)(unsafe.Add(a, uint32(mf&x<<(uint(y)%32))+uint32(_consts[19])))
	mg = int32(uint32(mf)>>(uint(w)%32)) ^ AU
	AV = *(*int32)(unsafe.Add(a, uint32(mg&x<<(uint(y)%32))+uint32(_consts[19])))
	mh = int32(uint32(mg)>>(uint(w)%32)) ^ AV
	AW = *(*int32)(unsafe.Add(a, uint32(mh&x<<(uint(y)%32))+uint32(_consts[19])))
	mi = int32(uint32(mh)>>(uint(w)%32)) ^ AW
	AX = *(*int32)(unsafe.Add(a, uint32(mi&x<<(uint(y)%32))+uint32(_consts[19])))
	mj = AD ^ (AX ^ lY) ^ int32(uint32(mi)>>(uint(w)%32))
	AY = *(*int32)(unsafe.Add(a, uint32(mj&x<<(uint(y)%32))+uint32(_consts[19])))
	mk = int32(uint32(mj)>>(uint(w)%32)) ^ AY
	AZ = *(*int32)(unsafe.Add(a, uint32(mk&x<<(uint(y)%32))+uint32(_consts[19])))
	ml = int32(uint32(mk)>>(uint(w)%32)) ^ AZ
	A0 = *(*int32)(unsafe.Add(a, uint32(ml&x<<(uint(y)%32))+uint32(_consts[19])))
	mm = int32(uint32(ml)>>(uint(w)%32)) ^ A0
	A1 = *(*int32)(unsafe.Add(a, uint32(mm&x<<(uint(y)%32))+uint32(_consts[19])))
	f0 = b1 + 20
	d9 = cx + fZ*-20
	f1 = int32(uint32(mm)>>(uint(w)%32)) ^ A1
	goto cX
c1:
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	fT = 2
	z9 = *(*int32)(unsafe.Add(a, uint32((z8^fR)&255<<(uint(fT)%32))+uint32(_consts[19])))
	fU = z9 ^ int32(uint32(fR)>>8)
	lD = aX - fT
	fV = 0
	lE = ab + fT
	if base.B2i32(lD == fV)|base.B2i32(lE&3 == fV) != fV {
		bZ = lE
		cx = lD
		cy = fU
		goto p
	}
	Aa = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	Ab = *(*int32)(unsafe.Add(a, uint32((Aa^fU)&255<<2)+uint32(_consts[19])))
	fW = Ab ^ int32(uint32(fU)>>8)
	fX = 3
	lF = aX - fX
	fY = 0
	lG = ab + fX
	if base.B2i32(lF == fY)|base.B2i32(lG&fX == fY) != fY {
		bZ = lG
		cx = lF
		cy = fW
		goto p
	}
	Ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	Ad = *(*int32)(unsafe.Add(a, uint32((Ac^fW)&255<<2)+uint32(_consts[19])))
	lH = 4
	bZ = ab + lH
	cx = aX - lH
	cy = Ad ^ int32(uint32(fW)>>8)
	goto p
c2:
	b1 = bZ
	lW = cy
	lX = 0
	lY = bY
	lZ = bY
	l2 = bY
	goto c4
cY:
	at = f0
	mn = d9
	f2 = f1
c5:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	A2 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bn = 255
	aY = 2
	A3 = *(*int32)(unsafe.Add(a, uint32((A2^f2)&bn<<(uint(aY)%32))+uint32(_consts[19])))
	au = 8
	mo = A3 ^ int32(uint32(f2)>>(uint(au)%32))
	A4 = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	A5 = *(*int32)(unsafe.Add(a, uint32((A4^mo)&bn<<(uint(aY)%32))+uint32(_consts[19])))
	mp = int32(uint32(mo)>>(uint(au)%32)) ^ A5
	A6 = int32(*(*uint8)(unsafe.Add(a, uint32(at+aY))))
	A7 = *(*int32)(unsafe.Add(a, uint32((A6^mp)&bn<<(uint(aY)%32))+uint32(_consts[19])))
	mq = int32(uint32(mp)>>(uint(au)%32)) ^ A7
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	A9 = *(*int32)(unsafe.Add(a, uint32((A8^mq)&bn<<(uint(aY)%32))+uint32(_consts[19])))
	mr = int32(uint32(mq)>>(uint(au)%32)) ^ A9
	Ba = int32(*(*uint8)(unsafe.Add(a, uint32(at+4))))
	Bb = *(*int32)(unsafe.Add(a, uint32((Ba^mr)&bn<<(uint(aY)%32))+uint32(_consts[19])))
	ms = int32(uint32(mr)>>(uint(au)%32)) ^ Bb
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(at+5))))
	Bd = *(*int32)(unsafe.Add(a, uint32((Bc^ms)&bn<<(uint(aY)%32))+uint32(_consts[19])))
	mt = int32(uint32(ms)>>(uint(au)%32)) ^ Bd
	Be = int32(*(*uint8)(unsafe.Add(a, uint32(at+6))))
	Bf = *(*int32)(unsafe.Add(a, uint32((Be^mt)&bn<<(uint(aY)%32))+uint32(_consts[19])))
	mu = int32(uint32(mt)>>(uint(au)%32)) ^ Bf
	mv = 7
	Bg = int32(*(*uint8)(unsafe.Add(a, uint32(at+mv))))
	Bh = *(*int32)(unsafe.Add(a, uint32((Bg^mu)&bn<<(uint(aY)%32))+uint32(_consts[19])))
	mw = int32(uint32(mu)>>(uint(au)%32)) ^ Bh
	mx = at + au
	f3 = mn - au
	if uint32(mv) < uint32(f3) {
		at = mx
		mn = f3
		f2 = mw
		goto c5
	}
	bo = mx
	bp = f3
	ea = mw
	goto cZ
cO:
	mB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mC = 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mB + mC
	Bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	By = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(mB+Bx))) = uint8(By)
	mD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = mD + mC
	Bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	BA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(mD+Bz))) = uint8(BA)
	mE = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = uint16(mE)
	mG = mE
	goto cQ
cR:
	av = mH
	goto cS
cT:
	BF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	BG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	base.MemoryCopy(m, BF, BG, av)
	goto cU
ch:
	BQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, BQ+c8, mM+mN, eb)
	goto ci
cj:
	BU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	BV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = BV + c8
	b2 = gb - c8
	b3 = 0
	if ac == b3 {
		goto c6
	}
	ec = BU ^ -1
	if 23 <= uint32(b2) {
		goto c7
	}
	gl = ac
	ei = b2
	gm = ec
c8:
	if 8 <= uint32(ei) {
		goto c9
	}
	bs = gl
	bt = ei
	ej = gm
da:
	if bt == 0 {
		bu = ej
		goto g
	}
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	C9 = *(*int32)(unsafe.Add(a, uint32((C8^ej)&255<<2)+uint32(_consts[19])))
	gq = C9 ^ int32(uint32(ej)>>8)
	if bt == 1 {
		bu = gq
		goto g
	}
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+1)))
	nL = 2
	Db = *(*int32)(unsafe.Add(a, uint32((Da^gq)&255<<(uint(nL)%32))+uint32(_consts[19])))
	gr = Db ^ int32(uint32(gq)>>8)
	if bt == nL {
		bu = gr
		goto g
	}
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+2)))
	Dd = *(*int32)(unsafe.Add(a, uint32((Dc^gr)&255<<2)+uint32(_consts[19])))
	gs = Dd ^ int32(uint32(gr)>>8)
	if bt == 3 {
		bu = gs
		goto g
	}
	De = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+3)))
	Df = *(*int32)(unsafe.Add(a, uint32((De^gs)&255<<2)+uint32(_consts[19])))
	gt = Df ^ int32(uint32(gs)>>8)
	if bt == 4 {
		bu = gt
		goto g
	}
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	Dh = *(*int32)(unsafe.Add(a, uint32((Dg^gt)&255<<2)+uint32(_consts[19])))
	gu = Dh ^ int32(uint32(gt)>>8)
	if bt == 5 {
		bu = gu
		goto g
	}
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+5)))
	Dj = *(*int32)(unsafe.Add(a, uint32((Di^gu)&255<<2)+uint32(_consts[19])))
	gv = Dj ^ int32(uint32(gu)>>8)
	if bt == 6 {
		bu = gv
		goto g
	}
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+6)))
	Dl = *(*int32)(unsafe.Add(a, uint32((Dk^gv)&255<<2)+uint32(_consts[19])))
	bu = Dl ^ int32(uint32(gv)>>8)
g:
	nM = bu ^ -1
db:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = nM
	goto ck
c6:
	nM = 0
	goto db
c7:
	if ac&3 == 0 {
		b4 = ac
		cz = b2
		cA = ec
		goto q
	}
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	BX = *(*int32)(unsafe.Add(a, uint32((BW^ec)&255<<2)+uint32(_consts[19])))
	gc = BX ^ int32(uint32(ec)>>8)
	mP = 1
	mQ = b2 - mP
	gd = 0
	mR = ac + mP
	if base.B2i32(mQ == gd)|base.B2i32(mR&3 == gd) == gd {
		goto dc
	}
	b4 = mR
	cz = mQ
	cA = gc
q:
	gk = base.I32_div_u_s(cz, int32(20))
	mX = gk - 1
	if mX == 0 {
		goto dd
	}
	b5 = b4
	mY = cA
	mZ = 0
	m0 = mX
	m1 = b3
	m2 = b3
	m3 = b3
de:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ed = B4 ^ mY
	c9 = 22
	T = 1020
	B5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(c9)%32))&T)+uint32(_consts[20])))
	da = 14
	B6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(da)%32))&T)+uint32(_consts[21])))
	db = 6
	B7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ed)>>(uint(db)%32))&T)+uint32(_consts[22])))
	dc = 255
	dd = 2
	B8 = *(*int32)(unsafe.Add(a, uint32(ed&dc<<(uint(dd)%32))+uint32(_consts[23])))
	m4 = B5 ^ (B6 ^ (B7 ^ B8))
	B9 = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	ee = B9 ^ m1
	Ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(c9)%32))&T)+uint32(_consts[20])))
	Cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(da)%32))&T)+uint32(_consts[21])))
	Cc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ee)>>(uint(db)%32))&T)+uint32(_consts[22])))
	Cd = *(*int32)(unsafe.Add(a, uint32(ee&dc<<(uint(dd)%32))+uint32(_consts[23])))
	m5 = Ca ^ (Cb ^ (Cc ^ Cd))
	Ce = *(*int32)(unsafe.Add(a, uint32(b5+12)))
	ef = Ce ^ m2
	Cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(c9)%32))&T)+uint32(_consts[20])))
	Cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(da)%32))&T)+uint32(_consts[21])))
	Ch = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ef)>>(uint(db)%32))&T)+uint32(_consts[22])))
	Ci = *(*int32)(unsafe.Add(a, uint32(ef&dc<<(uint(dd)%32))+uint32(_consts[23])))
	m6 = Cf ^ (Cg ^ (Ch ^ Ci))
	Cj = *(*int32)(unsafe.Add(a, uint32(b5+8)))
	eg = Cj ^ mZ
	Ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(c9)%32))&T)+uint32(_consts[20])))
	Cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(da)%32))&T)+uint32(_consts[21])))
	Cm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eg)>>(uint(db)%32))&T)+uint32(_consts[22])))
	Cn = *(*int32)(unsafe.Add(a, uint32(eg&dc<<(uint(dd)%32))+uint32(_consts[23])))
	m7 = Ck ^ (Cl ^ (Cm ^ Cn))
	Co = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	eh = Co ^ m3
	Cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(c9)%32))&T)+uint32(_consts[20])))
	Cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(da)%32))&T)+uint32(_consts[21])))
	Cr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eh)>>(uint(db)%32))&T)+uint32(_consts[22])))
	Cs = *(*int32)(unsafe.Add(a, uint32(eh&dc<<(uint(dd)%32))+uint32(_consts[23])))
	m8 = Cp ^ (Cq ^ (Cr ^ Cs))
	m9 = m0 - 1
	if m9 != 0 {
		b5 = b5 + 20
		mY = m4
		mZ = m7
		m0 = m9
		m1 = m5
		m2 = m6
		m3 = m8
		goto de
	}
	na = 20
	b6 = b4 + gk*na - na
	nb = m4
	nc = m7
	nd = m5
	ne = m6
	nf = m8
df:
	Ct = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	Cu = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	Cv = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	Cw = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	Cx = *(*int32)(unsafe.Add(a, uint32(b6)))
	ng = Cx ^ nb
	z = 8
	A = 255
	B = 2
	Cy = *(*int32)(unsafe.Add(a, uint32(ng&A<<(uint(B)%32))+uint32(_consts[19])))
	nh = int32(uint32(ng)>>(uint(z)%32)) ^ Cy
	Cz = *(*int32)(unsafe.Add(a, uint32(nh&A<<(uint(B)%32))+uint32(_consts[19])))
	ni = int32(uint32(nh)>>(uint(z)%32)) ^ Cz
	CA = *(*int32)(unsafe.Add(a, uint32(ni&A<<(uint(B)%32))+uint32(_consts[19])))
	nj = int32(uint32(ni)>>(uint(z)%32)) ^ CA
	CB = *(*int32)(unsafe.Add(a, uint32(nj&A<<(uint(B)%32))+uint32(_consts[19])))
	nk = Cw ^ (CB ^ nf) ^ int32(uint32(nj)>>(uint(z)%32))
	CC = *(*int32)(unsafe.Add(a, uint32(nk&A<<(uint(B)%32))+uint32(_consts[19])))
	nl = int32(uint32(nk)>>(uint(z)%32)) ^ CC
	CD = *(*int32)(unsafe.Add(a, uint32(nl&A<<(uint(B)%32))+uint32(_consts[19])))
	nm = int32(uint32(nl)>>(uint(z)%32)) ^ CD
	CE = *(*int32)(unsafe.Add(a, uint32(nm&A<<(uint(B)%32))+uint32(_consts[19])))
	nn = int32(uint32(nm)>>(uint(z)%32)) ^ CE
	CF = *(*int32)(unsafe.Add(a, uint32(nn&A<<(uint(B)%32))+uint32(_consts[19])))
	no = Cv ^ (CF ^ nc) ^ int32(uint32(nn)>>(uint(z)%32))
	CG = *(*int32)(unsafe.Add(a, uint32(no&A<<(uint(B)%32))+uint32(_consts[19])))
	np = int32(uint32(no)>>(uint(z)%32)) ^ CG
	CH = *(*int32)(unsafe.Add(a, uint32(np&A<<(uint(B)%32))+uint32(_consts[19])))
	nq = int32(uint32(np)>>(uint(z)%32)) ^ CH
	CI = *(*int32)(unsafe.Add(a, uint32(nq&A<<(uint(B)%32))+uint32(_consts[19])))
	nr = int32(uint32(nq)>>(uint(z)%32)) ^ CI
	CJ = *(*int32)(unsafe.Add(a, uint32(nr&A<<(uint(B)%32))+uint32(_consts[19])))
	ns = Cu ^ (CJ ^ ne) ^ int32(uint32(nr)>>(uint(z)%32))
	CK = *(*int32)(unsafe.Add(a, uint32(ns&A<<(uint(B)%32))+uint32(_consts[19])))
	nt = int32(uint32(ns)>>(uint(z)%32)) ^ CK
	CL = *(*int32)(unsafe.Add(a, uint32(nt&A<<(uint(B)%32))+uint32(_consts[19])))
	nu = int32(uint32(nt)>>(uint(z)%32)) ^ CL
	CM = *(*int32)(unsafe.Add(a, uint32(nu&A<<(uint(B)%32))+uint32(_consts[19])))
	nv = int32(uint32(nu)>>(uint(z)%32)) ^ CM
	CN = *(*int32)(unsafe.Add(a, uint32(nv&A<<(uint(B)%32))+uint32(_consts[19])))
	nw = Ct ^ (CN ^ nd) ^ int32(uint32(nv)>>(uint(z)%32))
	CO = *(*int32)(unsafe.Add(a, uint32(nw&A<<(uint(B)%32))+uint32(_consts[19])))
	nx = int32(uint32(nw)>>(uint(z)%32)) ^ CO
	CP = *(*int32)(unsafe.Add(a, uint32(nx&A<<(uint(B)%32))+uint32(_consts[19])))
	ny = int32(uint32(nx)>>(uint(z)%32)) ^ CP
	CQ = *(*int32)(unsafe.Add(a, uint32(ny&A<<(uint(B)%32))+uint32(_consts[19])))
	nz = int32(uint32(ny)>>(uint(z)%32)) ^ CQ
	CR = *(*int32)(unsafe.Add(a, uint32(nz&A<<(uint(B)%32))+uint32(_consts[19])))
	gl = b6 + 20
	ei = cz + gk*-20
	gm = int32(uint32(nz)>>(uint(z)%32)) ^ CR
	goto c8
dc:
	BY = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	ge = 2
	BZ = *(*int32)(unsafe.Add(a, uint32((BY^gc)&255<<(uint(ge)%32))+uint32(_consts[19])))
	gf = BZ ^ int32(uint32(gc)>>8)
	mS = b2 - ge
	gg = 0
	mT = ac + ge
	if base.B2i32(mS == gg)|base.B2i32(mT&3 == gg) != gg {
		b4 = mT
		cz = mS
		cA = gf
		goto q
	}
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	B1 = *(*int32)(unsafe.Add(a, uint32((B0^gf)&255<<2)+uint32(_consts[19])))
	gh = B1 ^ int32(uint32(gf)>>8)
	gi = 3
	mU = b2 - gi
	gj = 0
	mV = ac + gi
	if base.B2i32(mU == gj)|base.B2i32(mV&gi == gj) != gj {
		b4 = mV
		cz = mU
		cA = gh
		goto q
	}
	B2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	B3 = *(*int32)(unsafe.Add(a, uint32((B2^gh)&255<<2)+uint32(_consts[19])))
	mW = 4
	b4 = ac + mW
	cz = b2 - mW
	cA = B3 ^ int32(uint32(gh)>>8)
	goto q
dd:
	b6 = b4
	nb = cA
	nc = 0
	nd = b3
	ne = b3
	nf = b3
	goto df
c9:
	aw = gl
	nA = ei
	gn = gm
dg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	br = 255
	aZ = 2
	CT = *(*int32)(unsafe.Add(a, uint32((CS^gn)&br<<(uint(aZ)%32))+uint32(_consts[19])))
	ax = 8
	nB = CT ^ int32(uint32(gn)>>(uint(ax)%32))
	CU = int32(*(*uint8)(unsafe.Add(a, uint32(aw+1))))
	CV = *(*int32)(unsafe.Add(a, uint32((CU^nB)&br<<(uint(aZ)%32))+uint32(_consts[19])))
	nC = int32(uint32(nB)>>(uint(ax)%32)) ^ CV
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(aw+aZ))))
	CX = *(*int32)(unsafe.Add(a, uint32((CW^nC)&br<<(uint(aZ)%32))+uint32(_consts[19])))
	nD = int32(uint32(nC)>>(uint(ax)%32)) ^ CX
	CY = int32(*(*uint8)(unsafe.Add(a, uint32(aw+3))))
	CZ = *(*int32)(unsafe.Add(a, uint32((CY^nD)&br<<(uint(aZ)%32))+uint32(_consts[19])))
	nE = int32(uint32(nD)>>(uint(ax)%32)) ^ CZ
	C0 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+4))))
	C1 = *(*int32)(unsafe.Add(a, uint32((C0^nE)&br<<(uint(aZ)%32))+uint32(_consts[19])))
	nF = int32(uint32(nE)>>(uint(ax)%32)) ^ C1
	C2 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+5))))
	C3 = *(*int32)(unsafe.Add(a, uint32((C2^nF)&br<<(uint(aZ)%32))+uint32(_consts[19])))
	nG = int32(uint32(nF)>>(uint(ax)%32)) ^ C3
	C4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+6))))
	C5 = *(*int32)(unsafe.Add(a, uint32((C4^nG)&br<<(uint(aZ)%32))+uint32(_consts[19])))
	nH = int32(uint32(nG)>>(uint(ax)%32)) ^ C5
	nI = 7
	C6 = int32(*(*uint8)(unsafe.Add(a, uint32(aw+nI))))
	C7 = *(*int32)(unsafe.Add(a, uint32((C6^nH)&br<<(uint(aZ)%32))+uint32(_consts[19])))
	nJ = int32(uint32(nH)>>(uint(ax)%32)) ^ C7
	nK = aw + ax
	gp = nA - ax
	if uint32(nI) < uint32(gp) {
		aw = nK
		nA = gp
		gn = nJ
		goto dg
	}
	bs = nK
	bt = gp
	ej = nJ
	goto da
bw:
	Do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	de = Do
dh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ek == Dp {
		goto di
	}
	gP = ek
	dk = de
	oY = nN
dj:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oZ + o0
	Fa = *(*int32)(unsafe.Add(a, uint32(oY)+28))
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(oZ+Fa))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gP + o0
	Fb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(Fb+gP))) = uint8(o1)
	if o1 != 0 {
		de = dk
		goto dh
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+44))
	if Fd == 0 {
		goto Y
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(o2) <= uint32(dk) {
		goto Y
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Ff = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = Ff + dk
	cc = o2 - dk
	cd = 0
	if ae == cd {
		goto dk
	}
	et = Fe ^ -1
	if 23 <= uint32(cc) {
		goto dl
	}
	gZ = ae
	ez = cc
	g0 = et
dm:
	if 8 <= uint32(ez) {
		goto dn
	}
	bA = gZ
	bB = ez
	eA = g0
do:
	if bB == 0 {
		bC = eA
		goto h
	}
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	Gt = *(*int32)(unsafe.Add(a, uint32((Gs^eA)&255<<2)+uint32(_consts[19])))
	g3 = Gt ^ int32(uint32(eA)>>8)
	if bB == 1 {
		bC = g3
		goto h
	}
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	pZ = 2
	Gv = *(*int32)(unsafe.Add(a, uint32((Gu^g3)&255<<(uint(pZ)%32))+uint32(_consts[19])))
	g4 = Gv ^ int32(uint32(g3)>>8)
	if bB == pZ {
		bC = g4
		goto h
	}
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+2)))
	Gx = *(*int32)(unsafe.Add(a, uint32((Gw^g4)&255<<2)+uint32(_consts[19])))
	g5 = Gx ^ int32(uint32(g4)>>8)
	if bB == 3 {
		bC = g5
		goto h
	}
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+3)))
	Gz = *(*int32)(unsafe.Add(a, uint32((Gy^g5)&255<<2)+uint32(_consts[19])))
	g6 = Gz ^ int32(uint32(g5)>>8)
	if bB == 4 {
		bC = g6
		goto h
	}
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+4)))
	GB = *(*int32)(unsafe.Add(a, uint32((GA^g6)&255<<2)+uint32(_consts[19])))
	g7 = GB ^ int32(uint32(g6)>>8)
	if bB == 5 {
		bC = g7
		goto h
	}
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+5)))
	GD = *(*int32)(unsafe.Add(a, uint32((GC^g7)&255<<2)+uint32(_consts[19])))
	g8 = GD ^ int32(uint32(g7)>>8)
	if bB == 6 {
		bC = g8
		goto h
	}
	GE = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+6)))
	GF = *(*int32)(unsafe.Add(a, uint32((GE^g8)&255<<2)+uint32(_consts[19])))
	bC = GF ^ int32(uint32(g8)>>8)
h:
	p0 = bC ^ -1
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p0
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto bx
di:
	Dq = *(*int32)(unsafe.Add(a, uint32(nN)+44))
	nO = 0
	if base.B2i32(Dq == nO)|base.B2i32(uint32(ek) <= uint32(de)) == nO {
		goto dq
	}
dr:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	oN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	if oN == 16 {
		goto ds
	}
	if oN < 8 {
		goto dt
	}
	oS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oS + 1
	EX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(oS+EX))) = uint8(EY)
	EZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))) = uint16(EZ)
	E0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	oT = E0 - 8
du:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13]))) = oT
dt:
	oU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(oU) < uint32(oV) {
		goto dv
	}
	aA = oV
dw:
	if aA == 0 {
		goto Z
	}
	if aA != 0 {
		goto dx
	}
dy:
	E3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E3 + aA
	E4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E4 + aA
	E5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E5 + aA
	E6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E6 - aA
	oW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oW - aA
	if aA != oW {
		goto Z
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E7
Z:
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E8 != 0 {
		ak = b
		goto b
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	oX = 0
	gP = oX
	dk = oX
	oY = E9
	goto dj
dq:
	Dr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = Ds + de
	b7 = ek - de
	b8 = 0
	if ad == b8 {
		goto dz
	}
	el = Dr ^ -1
	if 23 <= uint32(b7) {
		goto dA
	}
	gF = ad
	er = b7
	gG = el
dB:
	if 8 <= uint32(er) {
		goto dC
	}
	bw = gF
	bx = er
	es = gG
dD:
	if bx == 0 {
		by = es
		goto i
	}
	EF = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	EG = *(*int32)(unsafe.Add(a, uint32((EF^es)&255<<2)+uint32(_consts[19])))
	gJ = EG ^ int32(uint32(es)>>8)
	if bx == 1 {
		by = gJ
		goto i
	}
	EH = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+1)))
	oL = 2
	EI = *(*int32)(unsafe.Add(a, uint32((EH^gJ)&255<<(uint(oL)%32))+uint32(_consts[19])))
	gK = EI ^ int32(uint32(gJ)>>8)
	if bx == oL {
		by = gK
		goto i
	}
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+2)))
	EK = *(*int32)(unsafe.Add(a, uint32((EJ^gK)&255<<2)+uint32(_consts[19])))
	gL = EK ^ int32(uint32(gK)>>8)
	if bx == 3 {
		by = gL
		goto i
	}
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+3)))
	EM = *(*int32)(unsafe.Add(a, uint32((EL^gL)&255<<2)+uint32(_consts[19])))
	gM = EM ^ int32(uint32(gL)>>8)
	if bx == 4 {
		by = gM
		goto i
	}
	EN = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+4)))
	EO = *(*int32)(unsafe.Add(a, uint32((EN^gM)&255<<2)+uint32(_consts[19])))
	gN = EO ^ int32(uint32(gM)>>8)
	if bx == 5 {
		by = gN
		goto i
	}
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+5)))
	EQ = *(*int32)(unsafe.Add(a, uint32((EP^gN)&255<<2)+uint32(_consts[19])))
	gO = EQ ^ int32(uint32(gN)>>8)
	if bx == 6 {
		by = gO
		goto i
	}
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+6)))
	ES = *(*int32)(unsafe.Add(a, uint32((ER^gO)&255<<2)+uint32(_consts[19])))
	by = ES ^ int32(uint32(gO)>>8)
i:
	oM = by ^ -1
dE:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = oM
	goto dr
dz:
	oM = 0
	goto dE
dA:
	if ad&3 == 0 {
		b9 = ad
		cB = b7
		cC = el
		goto r
	}
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	Du = *(*int32)(unsafe.Add(a, uint32((Dt^el)&255<<2)+uint32(_consts[19])))
	gw = Du ^ int32(uint32(el)>>8)
	nP = 1
	nQ = b7 - nP
	gx = 0
	nR = ad + nP
	if base.B2i32(nQ == gx)|base.B2i32(nR&3 == gx) == gx {
		goto dF
	}
	b9 = nR
	cB = nQ
	cC = gw
r:
	gE = base.I32_div_u_s(cB, int32(20))
	nX = gE - 1
	if nX == 0 {
		goto dG
	}
	ca = b9
	nY = cC
	nZ = 0
	n0 = nX
	n1 = b8
	n2 = b8
	n3 = b8
dH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	DB = *(*int32)(unsafe.Add(a, uint32(ca)))
	em = DB ^ nY
	df = 22
	U = 1020
	DC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(df)%32))&U)+uint32(_consts[20])))
	dg = 14
	DD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(dg)%32))&U)+uint32(_consts[21])))
	dh = 6
	DE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(em)>>(uint(dh)%32))&U)+uint32(_consts[22])))
	di = 255
	dj = 2
	DF = *(*int32)(unsafe.Add(a, uint32(em&di<<(uint(dj)%32))+uint32(_consts[23])))
	n4 = DC ^ (DD ^ (DE ^ DF))
	DG = *(*int32)(unsafe.Add(a, uint32(ca+16)))
	en = DG ^ n1
	DH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(df)%32))&U)+uint32(_consts[20])))
	DI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(dg)%32))&U)+uint32(_consts[21])))
	DJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(en)>>(uint(dh)%32))&U)+uint32(_consts[22])))
	DK = *(*int32)(unsafe.Add(a, uint32(en&di<<(uint(dj)%32))+uint32(_consts[23])))
	n5 = DH ^ (DI ^ (DJ ^ DK))
	DL = *(*int32)(unsafe.Add(a, uint32(ca+12)))
	eo = DL ^ n2
	DM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(df)%32))&U)+uint32(_consts[20])))
	DN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(dg)%32))&U)+uint32(_consts[21])))
	DO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eo)>>(uint(dh)%32))&U)+uint32(_consts[22])))
	DP = *(*int32)(unsafe.Add(a, uint32(eo&di<<(uint(dj)%32))+uint32(_consts[23])))
	n6 = DM ^ (DN ^ (DO ^ DP))
	DQ = *(*int32)(unsafe.Add(a, uint32(ca+8)))
	ep = DQ ^ nZ
	DR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(df)%32))&U)+uint32(_consts[20])))
	DS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dg)%32))&U)+uint32(_consts[21])))
	DT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ep)>>(uint(dh)%32))&U)+uint32(_consts[22])))
	DU = *(*int32)(unsafe.Add(a, uint32(ep&di<<(uint(dj)%32))+uint32(_consts[23])))
	n7 = DR ^ (DS ^ (DT ^ DU))
	DV = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	eq = DV ^ n3
	DW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(df)%32))&U)+uint32(_consts[20])))
	DX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dg)%32))&U)+uint32(_consts[21])))
	DY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eq)>>(uint(dh)%32))&U)+uint32(_consts[22])))
	DZ = *(*int32)(unsafe.Add(a, uint32(eq&di<<(uint(dj)%32))+uint32(_consts[23])))
	n8 = DW ^ (DX ^ (DY ^ DZ))
	n9 = n0 - 1
	if n9 != 0 {
		ca = ca + 20
		nY = n4
		nZ = n7
		n0 = n9
		n1 = n5
		n2 = n6
		n3 = n8
		goto dH
	}
	oa = 20
	cb = b9 + gE*oa - oa
	ob = n4
	oc = n7
	od = n5
	oe = n6
	of = n8
dI:
	D0 = *(*int32)(unsafe.Add(a, uint32(cb)+16))
	D1 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	D2 = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	D3 = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	D4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	og = D4 ^ ob
	C = 8
	D = 255
	E = 2
	D5 = *(*int32)(unsafe.Add(a, uint32(og&D<<(uint(E)%32))+uint32(_consts[19])))
	oh = int32(uint32(og)>>(uint(C)%32)) ^ D5
	D6 = *(*int32)(unsafe.Add(a, uint32(oh&D<<(uint(E)%32))+uint32(_consts[19])))
	oi = int32(uint32(oh)>>(uint(C)%32)) ^ D6
	D7 = *(*int32)(unsafe.Add(a, uint32(oi&D<<(uint(E)%32))+uint32(_consts[19])))
	oj = int32(uint32(oi)>>(uint(C)%32)) ^ D7
	D8 = *(*int32)(unsafe.Add(a, uint32(oj&D<<(uint(E)%32))+uint32(_consts[19])))
	ok = D3 ^ (D8 ^ of) ^ int32(uint32(oj)>>(uint(C)%32))
	D9 = *(*int32)(unsafe.Add(a, uint32(ok&D<<(uint(E)%32))+uint32(_consts[19])))
	ol = int32(uint32(ok)>>(uint(C)%32)) ^ D9
	Ea = *(*int32)(unsafe.Add(a, uint32(ol&D<<(uint(E)%32))+uint32(_consts[19])))
	om = int32(uint32(ol)>>(uint(C)%32)) ^ Ea
	Eb = *(*int32)(unsafe.Add(a, uint32(om&D<<(uint(E)%32))+uint32(_consts[19])))
	on = int32(uint32(om)>>(uint(C)%32)) ^ Eb
	Ec = *(*int32)(unsafe.Add(a, uint32(on&D<<(uint(E)%32))+uint32(_consts[19])))
	oo = D2 ^ (Ec ^ oc) ^ int32(uint32(on)>>(uint(C)%32))
	Ed = *(*int32)(unsafe.Add(a, uint32(oo&D<<(uint(E)%32))+uint32(_consts[19])))
	op = int32(uint32(oo)>>(uint(C)%32)) ^ Ed
	Ee = *(*int32)(unsafe.Add(a, uint32(op&D<<(uint(E)%32))+uint32(_consts[19])))
	oq = int32(uint32(op)>>(uint(C)%32)) ^ Ee
	Ef = *(*int32)(unsafe.Add(a, uint32(oq&D<<(uint(E)%32))+uint32(_consts[19])))
	or = int32(uint32(oq)>>(uint(C)%32)) ^ Ef
	Eg = *(*int32)(unsafe.Add(a, uint32(or&D<<(uint(E)%32))+uint32(_consts[19])))
	os = D1 ^ (Eg ^ oe) ^ int32(uint32(or)>>(uint(C)%32))
	Eh = *(*int32)(unsafe.Add(a, uint32(os&D<<(uint(E)%32))+uint32(_consts[19])))
	ot = int32(uint32(os)>>(uint(C)%32)) ^ Eh
	Ei = *(*int32)(unsafe.Add(a, uint32(ot&D<<(uint(E)%32))+uint32(_consts[19])))
	ou = int32(uint32(ot)>>(uint(C)%32)) ^ Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(ou&D<<(uint(E)%32))+uint32(_consts[19])))
	ov = int32(uint32(ou)>>(uint(C)%32)) ^ Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(ov&D<<(uint(E)%32))+uint32(_consts[19])))
	ow = D0 ^ (Ek ^ od) ^ int32(uint32(ov)>>(uint(C)%32))
	El = *(*int32)(unsafe.Add(a, uint32(ow&D<<(uint(E)%32))+uint32(_consts[19])))
	ox = int32(uint32(ow)>>(uint(C)%32)) ^ El
	Em = *(*int32)(unsafe.Add(a, uint32(ox&D<<(uint(E)%32))+uint32(_consts[19])))
	oy = int32(uint32(ox)>>(uint(C)%32)) ^ Em
	En = *(*int32)(unsafe.Add(a, uint32(oy&D<<(uint(E)%32))+uint32(_consts[19])))
	oz = int32(uint32(oy)>>(uint(C)%32)) ^ En
	Eo = *(*int32)(unsafe.Add(a, uint32(oz&D<<(uint(E)%32))+uint32(_consts[19])))
	gF = cb + 20
	er = cB + gE*-20
	gG = int32(uint32(oz)>>(uint(C)%32)) ^ Eo
	goto dB
dF:
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	gy = 2
	Dw = *(*int32)(unsafe.Add(a, uint32((Dv^gw)&255<<(uint(gy)%32))+uint32(_consts[19])))
	gz = Dw ^ int32(uint32(gw)>>8)
	nS = b7 - gy
	gA = 0
	nT = ad + gy
	if base.B2i32(nS == gA)|base.B2i32(nT&3 == gA) != gA {
		b9 = nT
		cB = nS
		cC = gz
		goto r
	}
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	Dy = *(*int32)(unsafe.Add(a, uint32((Dx^gz)&255<<2)+uint32(_consts[19])))
	gB = Dy ^ int32(uint32(gz)>>8)
	gC = 3
	nU = b7 - gC
	gD = 0
	nV = ad + gC
	if base.B2i32(nU == gD)|base.B2i32(nV&gC == gD) != gD {
		b9 = nV
		cB = nU
		cC = gB
		goto r
	}
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	DA = *(*int32)(unsafe.Add(a, uint32((Dz^gB)&255<<2)+uint32(_consts[19])))
	nW = 4
	b9 = ad + nW
	cB = b7 - nW
	cC = DA ^ int32(uint32(gB)>>8)
	goto r
dG:
	cb = b9
	ob = cC
	oc = 0
	od = b8
	oe = b8
	of = b8
	goto dI
dC:
	ay = gF
	oA = er
	gH = gG
dJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bv = 255
	a0 = 2
	Eq = *(*int32)(unsafe.Add(a, uint32((Ep^gH)&bv<<(uint(a0)%32))+uint32(_consts[19])))
	az = 8
	oB = Eq ^ int32(uint32(gH)>>(uint(az)%32))
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(ay+1))))
	Es = *(*int32)(unsafe.Add(a, uint32((Er^oB)&bv<<(uint(a0)%32))+uint32(_consts[19])))
	oC = int32(uint32(oB)>>(uint(az)%32)) ^ Es
	Et = int32(*(*uint8)(unsafe.Add(a, uint32(ay+a0))))
	Eu = *(*int32)(unsafe.Add(a, uint32((Et^oC)&bv<<(uint(a0)%32))+uint32(_consts[19])))
	oD = int32(uint32(oC)>>(uint(az)%32)) ^ Eu
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(ay+3))))
	Ew = *(*int32)(unsafe.Add(a, uint32((Ev^oD)&bv<<(uint(a0)%32))+uint32(_consts[19])))
	oE = int32(uint32(oD)>>(uint(az)%32)) ^ Ew
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(ay+4))))
	Ey = *(*int32)(unsafe.Add(a, uint32((Ex^oE)&bv<<(uint(a0)%32))+uint32(_consts[19])))
	oF = int32(uint32(oE)>>(uint(az)%32)) ^ Ey
	Ez = int32(*(*uint8)(unsafe.Add(a, uint32(ay+5))))
	EA = *(*int32)(unsafe.Add(a, uint32((Ez^oF)&bv<<(uint(a0)%32))+uint32(_consts[19])))
	oG = int32(uint32(oF)>>(uint(az)%32)) ^ EA
	EB = int32(*(*uint8)(unsafe.Add(a, uint32(ay+6))))
	EC = *(*int32)(unsafe.Add(a, uint32((EB^oG)&bv<<(uint(a0)%32))+uint32(_consts[19])))
	oH = int32(uint32(oG)>>(uint(az)%32)) ^ EC
	oI = 7
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(ay+oI))))
	EE = *(*int32)(unsafe.Add(a, uint32((ED^oH)&bv<<(uint(a0)%32))+uint32(_consts[19])))
	oJ = int32(uint32(oH)>>(uint(az)%32)) ^ EE
	oK = ay + az
	gI = oA - az
	if uint32(oI) < uint32(gI) {
		ay = oK
		oA = gI
		gH = oJ
		goto dJ
	}
	bw = oK
	bx = gI
	es = oJ
	goto dD
ds:
	oO = *(*int32)(unsafe.Add(a, uint32(h)+20))
	oP = 1
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oO + oP
	ET = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(oO+ET))) = uint8(EU)
	oQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oQ + oP
	EV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(oQ+EV))) = uint8(EW)
	oR = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))) = uint16(oR)
	oT = oR
	goto du
dv:
	aA = oU
	goto dw
dx:
	E1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, E1, E2, aA)
	goto dy
dk:
	p0 = 0
	goto dp
dl:
	if ae&3 == 0 {
		ce = ae
		cD = cc
		cE = et
		goto s
	}
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	Fh = *(*int32)(unsafe.Add(a, uint32((Fg^et)&255<<2)+uint32(_consts[19])))
	gQ = Fh ^ int32(uint32(et)>>8)
	o3 = 1
	o4 = cc - o3
	gR = 0
	o5 = ae + o3
	if base.B2i32(o4 == gR)|base.B2i32(o5&3 == gR) == gR {
		goto dK
	}
	ce = o5
	cD = o4
	cE = gQ
s:
	gY = base.I32_div_u_s(cD, int32(20))
	pb = gY - 1
	if pb == 0 {
		goto dL
	}
	cf = ce
	pc = cE
	pd = 0
	pe = pb
	pf = cd
	pg = cd
	ph = cd
dM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Fo = *(*int32)(unsafe.Add(a, uint32(cf)))
	eu = Fo ^ pc
	dl = 22
	V = 1020
	Fp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dl)%32))&V)+uint32(_consts[20])))
	dm = 14
	Fq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dm)%32))&V)+uint32(_consts[21])))
	dn = 6
	Fr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eu)>>(uint(dn)%32))&V)+uint32(_consts[22])))
	do = 255
	dp = 2
	Fs = *(*int32)(unsafe.Add(a, uint32(eu&do<<(uint(dp)%32))+uint32(_consts[23])))
	pi = Fp ^ (Fq ^ (Fr ^ Fs))
	Ft = *(*int32)(unsafe.Add(a, uint32(cf+16)))
	ev = Ft ^ pf
	Fu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dl)%32))&V)+uint32(_consts[20])))
	Fv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dm)%32))&V)+uint32(_consts[21])))
	Fw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ev)>>(uint(dn)%32))&V)+uint32(_consts[22])))
	Fx = *(*int32)(unsafe.Add(a, uint32(ev&do<<(uint(dp)%32))+uint32(_consts[23])))
	pj = Fu ^ (Fv ^ (Fw ^ Fx))
	Fy = *(*int32)(unsafe.Add(a, uint32(cf+12)))
	ew = Fy ^ pg
	Fz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dl)%32))&V)+uint32(_consts[20])))
	FA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dm)%32))&V)+uint32(_consts[21])))
	FB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ew)>>(uint(dn)%32))&V)+uint32(_consts[22])))
	FC = *(*int32)(unsafe.Add(a, uint32(ew&do<<(uint(dp)%32))+uint32(_consts[23])))
	pk = Fz ^ (FA ^ (FB ^ FC))
	FD = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	ex = FD ^ pd
	FE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dl)%32))&V)+uint32(_consts[20])))
	FF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dm)%32))&V)+uint32(_consts[21])))
	FG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ex)>>(uint(dn)%32))&V)+uint32(_consts[22])))
	FH = *(*int32)(unsafe.Add(a, uint32(ex&do<<(uint(dp)%32))+uint32(_consts[23])))
	pl = FE ^ (FF ^ (FG ^ FH))
	FI = *(*int32)(unsafe.Add(a, uint32(cf+4)))
	ey = FI ^ ph
	FJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dl)%32))&V)+uint32(_consts[20])))
	FK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dm)%32))&V)+uint32(_consts[21])))
	FL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ey)>>(uint(dn)%32))&V)+uint32(_consts[22])))
	FM = *(*int32)(unsafe.Add(a, uint32(ey&do<<(uint(dp)%32))+uint32(_consts[23])))
	pm = FJ ^ (FK ^ (FL ^ FM))
	pn = pe - 1
	if pn != 0 {
		cf = cf + 20
		pc = pi
		pd = pl
		pe = pn
		pf = pj
		pg = pk
		ph = pm
		goto dM
	}
	po = 20
	cg = ce + gY*po - po
	pp = pi
	pq = pl
	pr = pj
	ps = pk
	pt = pm
dN:
	FN = *(*int32)(unsafe.Add(a, uint32(cg)+16))
	FO = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	FP = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	FQ = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	FR = *(*int32)(unsafe.Add(a, uint32(cg)))
	pu = FR ^ pp
	F = 8
	G = 255
	H = 2
	FS = *(*int32)(unsafe.Add(a, uint32(pu&G<<(uint(H)%32))+uint32(_consts[19])))
	pv = int32(uint32(pu)>>(uint(F)%32)) ^ FS
	FT = *(*int32)(unsafe.Add(a, uint32(pv&G<<(uint(H)%32))+uint32(_consts[19])))
	pw = int32(uint32(pv)>>(uint(F)%32)) ^ FT
	FU = *(*int32)(unsafe.Add(a, uint32(pw&G<<(uint(H)%32))+uint32(_consts[19])))
	px = int32(uint32(pw)>>(uint(F)%32)) ^ FU
	FV = *(*int32)(unsafe.Add(a, uint32(px&G<<(uint(H)%32))+uint32(_consts[19])))
	py = FQ ^ (FV ^ pt) ^ int32(uint32(px)>>(uint(F)%32))
	FW = *(*int32)(unsafe.Add(a, uint32(py&G<<(uint(H)%32))+uint32(_consts[19])))
	pz = int32(uint32(py)>>(uint(F)%32)) ^ FW
	FX = *(*int32)(unsafe.Add(a, uint32(pz&G<<(uint(H)%32))+uint32(_consts[19])))
	pA = int32(uint32(pz)>>(uint(F)%32)) ^ FX
	FY = *(*int32)(unsafe.Add(a, uint32(pA&G<<(uint(H)%32))+uint32(_consts[19])))
	pB = int32(uint32(pA)>>(uint(F)%32)) ^ FY
	FZ = *(*int32)(unsafe.Add(a, uint32(pB&G<<(uint(H)%32))+uint32(_consts[19])))
	pC = FP ^ (FZ ^ pq) ^ int32(uint32(pB)>>(uint(F)%32))
	F0 = *(*int32)(unsafe.Add(a, uint32(pC&G<<(uint(H)%32))+uint32(_consts[19])))
	pD = int32(uint32(pC)>>(uint(F)%32)) ^ F0
	F1 = *(*int32)(unsafe.Add(a, uint32(pD&G<<(uint(H)%32))+uint32(_consts[19])))
	pE = int32(uint32(pD)>>(uint(F)%32)) ^ F1
	F2 = *(*int32)(unsafe.Add(a, uint32(pE&G<<(uint(H)%32))+uint32(_consts[19])))
	pF = int32(uint32(pE)>>(uint(F)%32)) ^ F2
	F3 = *(*int32)(unsafe.Add(a, uint32(pF&G<<(uint(H)%32))+uint32(_consts[19])))
	pG = FO ^ (F3 ^ ps) ^ int32(uint32(pF)>>(uint(F)%32))
	F4 = *(*int32)(unsafe.Add(a, uint32(pG&G<<(uint(H)%32))+uint32(_consts[19])))
	pH = int32(uint32(pG)>>(uint(F)%32)) ^ F4
	F5 = *(*int32)(unsafe.Add(a, uint32(pH&G<<(uint(H)%32))+uint32(_consts[19])))
	pI = int32(uint32(pH)>>(uint(F)%32)) ^ F5
	F6 = *(*int32)(unsafe.Add(a, uint32(pI&G<<(uint(H)%32))+uint32(_consts[19])))
	pJ = int32(uint32(pI)>>(uint(F)%32)) ^ F6
	F7 = *(*int32)(unsafe.Add(a, uint32(pJ&G<<(uint(H)%32))+uint32(_consts[19])))
	pK = FN ^ (F7 ^ pr) ^ int32(uint32(pJ)>>(uint(F)%32))
	F8 = *(*int32)(unsafe.Add(a, uint32(pK&G<<(uint(H)%32))+uint32(_consts[19])))
	pL = int32(uint32(pK)>>(uint(F)%32)) ^ F8
	F9 = *(*int32)(unsafe.Add(a, uint32(pL&G<<(uint(H)%32))+uint32(_consts[19])))
	pM = int32(uint32(pL)>>(uint(F)%32)) ^ F9
	Ga = *(*int32)(unsafe.Add(a, uint32(pM&G<<(uint(H)%32))+uint32(_consts[19])))
	pN = int32(uint32(pM)>>(uint(F)%32)) ^ Ga
	Gb = *(*int32)(unsafe.Add(a, uint32(pN&G<<(uint(H)%32))+uint32(_consts[19])))
	gZ = cg + 20
	ez = cD + gY*-20
	g0 = int32(uint32(pN)>>(uint(F)%32)) ^ Gb
	goto dm
dK:
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	gS = 2
	Fj = *(*int32)(unsafe.Add(a, uint32((Fi^gQ)&255<<(uint(gS)%32))+uint32(_consts[19])))
	gT = Fj ^ int32(uint32(gQ)>>8)
	o6 = cc - gS
	gU = 0
	o7 = ae + gS
	if base.B2i32(o6 == gU)|base.B2i32(o7&3 == gU) != gU {
		ce = o7
		cD = o6
		cE = gT
		goto s
	}
	Fk = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	Fl = *(*int32)(unsafe.Add(a, uint32((Fk^gT)&255<<2)+uint32(_consts[19])))
	gV = Fl ^ int32(uint32(gT)>>8)
	gW = 3
	o8 = cc - gW
	gX = 0
	o9 = ae + gW
	if base.B2i32(o8 == gX)|base.B2i32(o9&gW == gX) != gX {
		ce = o9
		cD = o8
		cE = gV
		goto s
	}
	Fm = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	Fn = *(*int32)(unsafe.Add(a, uint32((Fm^gV)&255<<2)+uint32(_consts[19])))
	pa = 4
	ce = ae + pa
	cD = cc - pa
	cE = Fn ^ int32(uint32(gV)>>8)
	goto s
dL:
	cg = ce
	pp = cE
	pq = 0
	pr = cd
	ps = cd
	pt = cd
	goto dN
dn:
	aB = gZ
	pO = ez
	g1 = g0
dO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Gc = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bz = 255
	a1 = 2
	Gd = *(*int32)(unsafe.Add(a, uint32((Gc^g1)&bz<<(uint(a1)%32))+uint32(_consts[19])))
	aC = 8
	pP = Gd ^ int32(uint32(g1)>>(uint(aC)%32))
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(aB+1))))
	Gf = *(*int32)(unsafe.Add(a, uint32((Ge^pP)&bz<<(uint(a1)%32))+uint32(_consts[19])))
	pQ = int32(uint32(pP)>>(uint(aC)%32)) ^ Gf
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(aB+a1))))
	Gh = *(*int32)(unsafe.Add(a, uint32((Gg^pQ)&bz<<(uint(a1)%32))+uint32(_consts[19])))
	pR = int32(uint32(pQ)>>(uint(aC)%32)) ^ Gh
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(aB+3))))
	Gj = *(*int32)(unsafe.Add(a, uint32((Gi^pR)&bz<<(uint(a1)%32))+uint32(_consts[19])))
	pS = int32(uint32(pR)>>(uint(aC)%32)) ^ Gj
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(aB+4))))
	Gl = *(*int32)(unsafe.Add(a, uint32((Gk^pS)&bz<<(uint(a1)%32))+uint32(_consts[19])))
	pT = int32(uint32(pS)>>(uint(aC)%32)) ^ Gl
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(aB+5))))
	Gn = *(*int32)(unsafe.Add(a, uint32((Gm^pT)&bz<<(uint(a1)%32))+uint32(_consts[19])))
	pU = int32(uint32(pT)>>(uint(aC)%32)) ^ Gn
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(aB+6))))
	Gp = *(*int32)(unsafe.Add(a, uint32((Go^pU)&bz<<(uint(a1)%32))+uint32(_consts[19])))
	pV = int32(uint32(pU)>>(uint(aC)%32)) ^ Gp
	pW = 7
	Gq = int32(*(*uint8)(unsafe.Add(a, uint32(aB+pW))))
	Gr = *(*int32)(unsafe.Add(a, uint32((Gq^pV)&bz<<(uint(a1)%32))+uint32(_consts[19])))
	pX = int32(uint32(pV)>>(uint(aC)%32)) ^ Gr
	pY = aB + aC
	g2 = pO - aC
	if uint32(pW) < uint32(g2) {
		aB = pY
		pO = g2
		g1 = pX
		goto dO
	}
	bA = pY
	bB = g2
	eA = pX
	goto do
bo:
	GK = *(*int32)(unsafe.Add(a, uint32(p1)+44))
	p2 = 0
	if base.B2i32(GK == p2)|base.B2i32(uint32(eB) <= uint32(dq)) == p2 {
		goto dP
	}
dQ:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	if q1 == 16 {
		goto dR
	}
	if q1 < 8 {
		goto dS
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q6 + 1
	Ih = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ii = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(q6+Ih))) = uint8(Ii)
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))) = uint16(Ij)
	Ik = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	q7 = Ik - 8
dT:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = q7
dS:
	q8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	q9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(q8) < uint32(q9) {
		goto dU
	}
	aF = q9
dV:
	if aF == 0 {
		goto aa
	}
	if aF != 0 {
		goto dW
	}
dX:
	In = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = In + aF
	Io = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Io + aF
	Ip = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Ip + aF
	Iq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Iq - aF
	ra = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ra - aF
	if aF != ra {
		goto aa
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Ir
aa:
	Is = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Is != 0 {
		ak = b
		goto b
	}
	It = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rb = 0
	hs = rb
	dw = rb
	rc = It
	goto bp
dP:
	GL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	GM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = GM + dq
	ch = eB - dq
	ci = 0
	if af == ci {
		goto dY
	}
	eC = GL ^ -1
	if 23 <= uint32(ch) {
		goto dZ
	}
	hi = af
	eI = ch
	hj = eC
d0:
	if 8 <= uint32(eI) {
		goto d1
	}
	bE = hi
	bF = eI
	eJ = hj
d2:
	if bF == 0 {
		bG = eJ
		goto j
	}
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	H0 = *(*int32)(unsafe.Add(a, uint32((HZ^eJ)&255<<2)+uint32(_consts[19])))
	hm = H0 ^ int32(uint32(eJ)>>8)
	if bF == 1 {
		bG = hm
		goto j
	}
	H1 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	qZ = 2
	H2 = *(*int32)(unsafe.Add(a, uint32((H1^hm)&255<<(uint(qZ)%32))+uint32(_consts[19])))
	hn = H2 ^ int32(uint32(hm)>>8)
	if bF == qZ {
		bG = hn
		goto j
	}
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+2)))
	H4 = *(*int32)(unsafe.Add(a, uint32((H3^hn)&255<<2)+uint32(_consts[19])))
	ho = H4 ^ int32(uint32(hn)>>8)
	if bF == 3 {
		bG = ho
		goto j
	}
	H5 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+3)))
	H6 = *(*int32)(unsafe.Add(a, uint32((H5^ho)&255<<2)+uint32(_consts[19])))
	hp = H6 ^ int32(uint32(ho)>>8)
	if bF == 4 {
		bG = hp
		goto j
	}
	H7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+4)))
	H8 = *(*int32)(unsafe.Add(a, uint32((H7^hp)&255<<2)+uint32(_consts[19])))
	hq = H8 ^ int32(uint32(hp)>>8)
	if bF == 5 {
		bG = hq
		goto j
	}
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+5)))
	Ia = *(*int32)(unsafe.Add(a, uint32((H9^hq)&255<<2)+uint32(_consts[19])))
	hr = Ia ^ int32(uint32(hq)>>8)
	if bF == 6 {
		bG = hr
		goto j
	}
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+6)))
	Ic = *(*int32)(unsafe.Add(a, uint32((Ib^hr)&255<<2)+uint32(_consts[19])))
	bG = Ic ^ int32(uint32(hr)>>8)
j:
	q0 = bG ^ -1
d3:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q0
	goto dQ
dY:
	q0 = 0
	goto d3
dZ:
	if af&3 == 0 {
		cj = af
		cF = ch
		cG = eC
		goto t
	}
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	GO = *(*int32)(unsafe.Add(a, uint32((GN^eC)&255<<2)+uint32(_consts[19])))
	g9 = GO ^ int32(uint32(eC)>>8)
	p3 = 1
	p4 = ch - p3
	ha = 0
	p5 = af + p3
	if base.B2i32(p4 == ha)|base.B2i32(p5&3 == ha) == ha {
		goto d4
	}
	cj = p5
	cF = p4
	cG = g9
t:
	hh = base.I32_div_u_s(cF, int32(20))
	qb = hh - 1
	if qb == 0 {
		goto d5
	}
	ck = cj
	qc = cG
	qd = 0
	qe = qb
	qf = ci
	qg = ci
	qh = ci
d6:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	GV = *(*int32)(unsafe.Add(a, uint32(ck)))
	eD = GV ^ qc
	dr = 22
	W = 1020
	GW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dr)%32))&W)+uint32(_consts[20])))
	ds = 14
	GX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(ds)%32))&W)+uint32(_consts[21])))
	dt = 6
	GY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eD)>>(uint(dt)%32))&W)+uint32(_consts[22])))
	du = 255
	dv = 2
	GZ = *(*int32)(unsafe.Add(a, uint32(eD&du<<(uint(dv)%32))+uint32(_consts[23])))
	qi = GW ^ (GX ^ (GY ^ GZ))
	G0 = *(*int32)(unsafe.Add(a, uint32(ck+16)))
	eE = G0 ^ qf
	G1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(dr)%32))&W)+uint32(_consts[20])))
	G2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(ds)%32))&W)+uint32(_consts[21])))
	G3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eE)>>(uint(dt)%32))&W)+uint32(_consts[22])))
	G4 = *(*int32)(unsafe.Add(a, uint32(eE&du<<(uint(dv)%32))+uint32(_consts[23])))
	qj = G1 ^ (G2 ^ (G3 ^ G4))
	G5 = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	eF = G5 ^ qg
	G6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(dr)%32))&W)+uint32(_consts[20])))
	G7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(ds)%32))&W)+uint32(_consts[21])))
	G8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eF)>>(uint(dt)%32))&W)+uint32(_consts[22])))
	G9 = *(*int32)(unsafe.Add(a, uint32(eF&du<<(uint(dv)%32))+uint32(_consts[23])))
	qk = G6 ^ (G7 ^ (G8 ^ G9))
	Ha = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	eG = Ha ^ qd
	Hb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dr)%32))&W)+uint32(_consts[20])))
	Hc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(ds)%32))&W)+uint32(_consts[21])))
	Hd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eG)>>(uint(dt)%32))&W)+uint32(_consts[22])))
	He = *(*int32)(unsafe.Add(a, uint32(eG&du<<(uint(dv)%32))+uint32(_consts[23])))
	ql = Hb ^ (Hc ^ (Hd ^ He))
	Hf = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	eH = Hf ^ qh
	Hg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dr)%32))&W)+uint32(_consts[20])))
	Hh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(ds)%32))&W)+uint32(_consts[21])))
	Hi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eH)>>(uint(dt)%32))&W)+uint32(_consts[22])))
	Hj = *(*int32)(unsafe.Add(a, uint32(eH&du<<(uint(dv)%32))+uint32(_consts[23])))
	qm = Hg ^ (Hh ^ (Hi ^ Hj))
	qn = qe - 1
	if qn != 0 {
		ck = ck + 20
		qc = qi
		qd = ql
		qe = qn
		qf = qj
		qg = qk
		qh = qm
		goto d6
	}
	qo = 20
	cl = cj + hh*qo - qo
	qp = qi
	qq = ql
	qr = qj
	qs = qk
	qt = qm
d7:
	Hk = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	Hl = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	Hm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	Hn = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	Ho = *(*int32)(unsafe.Add(a, uint32(cl)))
	qu = Ho ^ qp
	I = 8
	J = 255
	K = 2
	Hp = *(*int32)(unsafe.Add(a, uint32(qu&J<<(uint(K)%32))+uint32(_consts[19])))
	qv = int32(uint32(qu)>>(uint(I)%32)) ^ Hp
	Hq = *(*int32)(unsafe.Add(a, uint32(qv&J<<(uint(K)%32))+uint32(_consts[19])))
	qw = int32(uint32(qv)>>(uint(I)%32)) ^ Hq
	Hr = *(*int32)(unsafe.Add(a, uint32(qw&J<<(uint(K)%32))+uint32(_consts[19])))
	qx = int32(uint32(qw)>>(uint(I)%32)) ^ Hr
	Hs = *(*int32)(unsafe.Add(a, uint32(qx&J<<(uint(K)%32))+uint32(_consts[19])))
	qy = Hn ^ (Hs ^ qt) ^ int32(uint32(qx)>>(uint(I)%32))
	Ht = *(*int32)(unsafe.Add(a, uint32(qy&J<<(uint(K)%32))+uint32(_consts[19])))
	qz = int32(uint32(qy)>>(uint(I)%32)) ^ Ht
	Hu = *(*int32)(unsafe.Add(a, uint32(qz&J<<(uint(K)%32))+uint32(_consts[19])))
	qA = int32(uint32(qz)>>(uint(I)%32)) ^ Hu
	Hv = *(*int32)(unsafe.Add(a, uint32(qA&J<<(uint(K)%32))+uint32(_consts[19])))
	qB = int32(uint32(qA)>>(uint(I)%32)) ^ Hv
	Hw = *(*int32)(unsafe.Add(a, uint32(qB&J<<(uint(K)%32))+uint32(_consts[19])))
	qC = Hm ^ (Hw ^ qq) ^ int32(uint32(qB)>>(uint(I)%32))
	Hx = *(*int32)(unsafe.Add(a, uint32(qC&J<<(uint(K)%32))+uint32(_consts[19])))
	qD = int32(uint32(qC)>>(uint(I)%32)) ^ Hx
	Hy = *(*int32)(unsafe.Add(a, uint32(qD&J<<(uint(K)%32))+uint32(_consts[19])))
	qE = int32(uint32(qD)>>(uint(I)%32)) ^ Hy
	Hz = *(*int32)(unsafe.Add(a, uint32(qE&J<<(uint(K)%32))+uint32(_consts[19])))
	qF = int32(uint32(qE)>>(uint(I)%32)) ^ Hz
	HA = *(*int32)(unsafe.Add(a, uint32(qF&J<<(uint(K)%32))+uint32(_consts[19])))
	qG = Hl ^ (HA ^ qs) ^ int32(uint32(qF)>>(uint(I)%32))
	HB = *(*int32)(unsafe.Add(a, uint32(qG&J<<(uint(K)%32))+uint32(_consts[19])))
	qH = int32(uint32(qG)>>(uint(I)%32)) ^ HB
	HC = *(*int32)(unsafe.Add(a, uint32(qH&J<<(uint(K)%32))+uint32(_consts[19])))
	qI = int32(uint32(qH)>>(uint(I)%32)) ^ HC
	HD = *(*int32)(unsafe.Add(a, uint32(qI&J<<(uint(K)%32))+uint32(_consts[19])))
	qJ = int32(uint32(qI)>>(uint(I)%32)) ^ HD
	HE = *(*int32)(unsafe.Add(a, uint32(qJ&J<<(uint(K)%32))+uint32(_consts[19])))
	qK = Hk ^ (HE ^ qr) ^ int32(uint32(qJ)>>(uint(I)%32))
	HF = *(*int32)(unsafe.Add(a, uint32(qK&J<<(uint(K)%32))+uint32(_consts[19])))
	qL = int32(uint32(qK)>>(uint(I)%32)) ^ HF
	HG = *(*int32)(unsafe.Add(a, uint32(qL&J<<(uint(K)%32))+uint32(_consts[19])))
	qM = int32(uint32(qL)>>(uint(I)%32)) ^ HG
	HH = *(*int32)(unsafe.Add(a, uint32(qM&J<<(uint(K)%32))+uint32(_consts[19])))
	qN = int32(uint32(qM)>>(uint(I)%32)) ^ HH
	HI = *(*int32)(unsafe.Add(a, uint32(qN&J<<(uint(K)%32))+uint32(_consts[19])))
	hi = cl + 20
	eI = cF + hh*-20
	hj = int32(uint32(qN)>>(uint(I)%32)) ^ HI
	goto d0
d4:
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	hb = 2
	GQ = *(*int32)(unsafe.Add(a, uint32((GP^g9)&255<<(uint(hb)%32))+uint32(_consts[19])))
	hc = GQ ^ int32(uint32(g9)>>8)
	p6 = ch - hb
	hd = 0
	p7 = af + hb
	if base.B2i32(p6 == hd)|base.B2i32(p7&3 == hd) != hd {
		cj = p7
		cF = p6
		cG = hc
		goto t
	}
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	GS = *(*int32)(unsafe.Add(a, uint32((GR^hc)&255<<2)+uint32(_consts[19])))
	he = GS ^ int32(uint32(hc)>>8)
	hf = 3
	p8 = ch - hf
	hg = 0
	p9 = af + hf
	if base.B2i32(p8 == hg)|base.B2i32(p9&hf == hg) != hg {
		cj = p9
		cF = p8
		cG = he
		goto t
	}
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	GU = *(*int32)(unsafe.Add(a, uint32((GT^he)&255<<2)+uint32(_consts[19])))
	qa = 4
	cj = af + qa
	cF = ch - qa
	cG = GU ^ int32(uint32(he)>>8)
	goto t
d5:
	cl = cj
	qp = cG
	qq = 0
	qr = ci
	qs = ci
	qt = ci
	goto d7
d1:
	aD = hi
	qO = eI
	hk = hj
d8:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	HJ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bD = 255
	a2 = 2
	HK = *(*int32)(unsafe.Add(a, uint32((HJ^hk)&bD<<(uint(a2)%32))+uint32(_consts[19])))
	aE = 8
	qP = HK ^ int32(uint32(hk)>>(uint(aE)%32))
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(aD+1))))
	HM = *(*int32)(unsafe.Add(a, uint32((HL^qP)&bD<<(uint(a2)%32))+uint32(_consts[19])))
	qQ = int32(uint32(qP)>>(uint(aE)%32)) ^ HM
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(aD+a2))))
	HO = *(*int32)(unsafe.Add(a, uint32((HN^qQ)&bD<<(uint(a2)%32))+uint32(_consts[19])))
	qR = int32(uint32(qQ)>>(uint(aE)%32)) ^ HO
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(aD+3))))
	HQ = *(*int32)(unsafe.Add(a, uint32((HP^qR)&bD<<(uint(a2)%32))+uint32(_consts[19])))
	qS = int32(uint32(qR)>>(uint(aE)%32)) ^ HQ
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(aD+4))))
	HS = *(*int32)(unsafe.Add(a, uint32((HR^qS)&bD<<(uint(a2)%32))+uint32(_consts[19])))
	qT = int32(uint32(qS)>>(uint(aE)%32)) ^ HS
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(aD+5))))
	HU = *(*int32)(unsafe.Add(a, uint32((HT^qT)&bD<<(uint(a2)%32))+uint32(_consts[19])))
	qU = int32(uint32(qT)>>(uint(aE)%32)) ^ HU
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(aD+6))))
	HW = *(*int32)(unsafe.Add(a, uint32((HV^qU)&bD<<(uint(a2)%32))+uint32(_consts[19])))
	qV = int32(uint32(qU)>>(uint(aE)%32)) ^ HW
	qW = 7
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(aD+qW))))
	HY = *(*int32)(unsafe.Add(a, uint32((HX^qV)&bD<<(uint(a2)%32))+uint32(_consts[19])))
	qX = int32(uint32(qV)>>(uint(aE)%32)) ^ HY
	qY = aD + aE
	hl = qO - aE
	if uint32(qW) < uint32(hl) {
		aD = qY
		qO = hl
		hk = qX
		goto d8
	}
	bE = qY
	bF = hl
	eJ = qX
	goto d2
dR:
	q2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	q3 = 1
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q2 + q3
	Id = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(q2+Id))) = uint8(Ie)
	q4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q4 + q3
	If = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(q4+If))) = uint8(Ig)
	q5 = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))) = uint16(q5)
	q7 = q5
	goto dT
dU:
	aF = q8
	goto dV
dW:
	Il = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Im = *(*int32)(unsafe.Add(a, uint32(i)+16))
	base.MemoryCopy(m, Il, Im, aF)
	goto dX
bq:
	se = 0
	goto bv
br:
	if ag&3 == 0 {
		co = ag
		cH = cm
		cI = eK
		goto u
	}
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	IB = *(*int32)(unsafe.Add(a, uint32((IA^eK)&255<<2)+uint32(_consts[19])))
	ht = IB ^ int32(uint32(eK)>>8)
	rh = 1
	ri = cm - rh
	hu = 0
	rj = ag + rh
	if base.B2i32(ri == hu)|base.B2i32(rj&3 == hu) == hu {
		goto d9
	}
	co = rj
	cH = ri
	cI = ht
u:
	hB = base.I32_div_u_s(cH, int32(20))
	rp = hB - 1
	if rp == 0 {
		goto ea
	}
	cp = co
	rq = cI
	rr = 0
	rs = rp
	rt = cn
	ru = cn
	rv = cn
eb:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	II = *(*int32)(unsafe.Add(a, uint32(cp)))
	eL = II ^ rq
	dx = 22
	X = 1020
	IJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dx)%32))&X)+uint32(_consts[20])))
	dy = 14
	IK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dy)%32))&X)+uint32(_consts[21])))
	dz = 6
	IL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eL)>>(uint(dz)%32))&X)+uint32(_consts[22])))
	dA = 255
	dB = 2
	IM = *(*int32)(unsafe.Add(a, uint32(eL&dA<<(uint(dB)%32))+uint32(_consts[23])))
	rw = IJ ^ (IK ^ (IL ^ IM))
	IN = *(*int32)(unsafe.Add(a, uint32(cp+16)))
	eM = IN ^ rt
	IO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dx)%32))&X)+uint32(_consts[20])))
	IP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dy)%32))&X)+uint32(_consts[21])))
	IQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eM)>>(uint(dz)%32))&X)+uint32(_consts[22])))
	IR = *(*int32)(unsafe.Add(a, uint32(eM&dA<<(uint(dB)%32))+uint32(_consts[23])))
	rx = IO ^ (IP ^ (IQ ^ IR))
	IS = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	eN = IS ^ ru
	IT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dx)%32))&X)+uint32(_consts[20])))
	IU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dy)%32))&X)+uint32(_consts[21])))
	IV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eN)>>(uint(dz)%32))&X)+uint32(_consts[22])))
	IW = *(*int32)(unsafe.Add(a, uint32(eN&dA<<(uint(dB)%32))+uint32(_consts[23])))
	ry = IT ^ (IU ^ (IV ^ IW))
	IX = *(*int32)(unsafe.Add(a, uint32(cp+8)))
	eO = IX ^ rr
	IY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dx)%32))&X)+uint32(_consts[20])))
	IZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dy)%32))&X)+uint32(_consts[21])))
	I0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eO)>>(uint(dz)%32))&X)+uint32(_consts[22])))
	I1 = *(*int32)(unsafe.Add(a, uint32(eO&dA<<(uint(dB)%32))+uint32(_consts[23])))
	rz = IY ^ (IZ ^ (I0 ^ I1))
	I2 = *(*int32)(unsafe.Add(a, uint32(cp+4)))
	eP = I2 ^ rv
	I3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dx)%32))&X)+uint32(_consts[20])))
	I4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dy)%32))&X)+uint32(_consts[21])))
	I5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(eP)>>(uint(dz)%32))&X)+uint32(_consts[22])))
	I6 = *(*int32)(unsafe.Add(a, uint32(eP&dA<<(uint(dB)%32))+uint32(_consts[23])))
	rA = I3 ^ (I4 ^ (I5 ^ I6))
	rB = rs - 1
	if rB != 0 {
		cp = cp + 20
		rq = rw
		rr = rz
		rs = rB
		rt = rx
		ru = ry
		rv = rA
		goto eb
	}
	rC = 20
	cq = co + hB*rC - rC
	rD = rw
	rE = rz
	rF = rx
	rG = ry
	rH = rA
ec:
	I7 = *(*int32)(unsafe.Add(a, uint32(cq)+16))
	I8 = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	I9 = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	Ja = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	Jb = *(*int32)(unsafe.Add(a, uint32(cq)))
	rI = Jb ^ rD
	L = 8
	N = 255
	O = 2
	Jc = *(*int32)(unsafe.Add(a, uint32(rI&N<<(uint(O)%32))+uint32(_consts[19])))
	rJ = int32(uint32(rI)>>(uint(L)%32)) ^ Jc
	Jd = *(*int32)(unsafe.Add(a, uint32(rJ&N<<(uint(O)%32))+uint32(_consts[19])))
	rK = int32(uint32(rJ)>>(uint(L)%32)) ^ Jd
	Je = *(*int32)(unsafe.Add(a, uint32(rK&N<<(uint(O)%32))+uint32(_consts[19])))
	rL = int32(uint32(rK)>>(uint(L)%32)) ^ Je
	Jf = *(*int32)(unsafe.Add(a, uint32(rL&N<<(uint(O)%32))+uint32(_consts[19])))
	rM = Ja ^ (Jf ^ rH) ^ int32(uint32(rL)>>(uint(L)%32))
	Jg = *(*int32)(unsafe.Add(a, uint32(rM&N<<(uint(O)%32))+uint32(_consts[19])))
	rN = int32(uint32(rM)>>(uint(L)%32)) ^ Jg
	Jh = *(*int32)(unsafe.Add(a, uint32(rN&N<<(uint(O)%32))+uint32(_consts[19])))
	rO = int32(uint32(rN)>>(uint(L)%32)) ^ Jh
	Ji = *(*int32)(unsafe.Add(a, uint32(rO&N<<(uint(O)%32))+uint32(_consts[19])))
	rP = int32(uint32(rO)>>(uint(L)%32)) ^ Ji
	Jj = *(*int32)(unsafe.Add(a, uint32(rP&N<<(uint(O)%32))+uint32(_consts[19])))
	rQ = I9 ^ (Jj ^ rE) ^ int32(uint32(rP)>>(uint(L)%32))
	Jk = *(*int32)(unsafe.Add(a, uint32(rQ&N<<(uint(O)%32))+uint32(_consts[19])))
	rR = int32(uint32(rQ)>>(uint(L)%32)) ^ Jk
	Jl = *(*int32)(unsafe.Add(a, uint32(rR&N<<(uint(O)%32))+uint32(_consts[19])))
	rS = int32(uint32(rR)>>(uint(L)%32)) ^ Jl
	Jm = *(*int32)(unsafe.Add(a, uint32(rS&N<<(uint(O)%32))+uint32(_consts[19])))
	rT = int32(uint32(rS)>>(uint(L)%32)) ^ Jm
	Jn = *(*int32)(unsafe.Add(a, uint32(rT&N<<(uint(O)%32))+uint32(_consts[19])))
	rU = I8 ^ (Jn ^ rG) ^ int32(uint32(rT)>>(uint(L)%32))
	Jo = *(*int32)(unsafe.Add(a, uint32(rU&N<<(uint(O)%32))+uint32(_consts[19])))
	rV = int32(uint32(rU)>>(uint(L)%32)) ^ Jo
	Jp = *(*int32)(unsafe.Add(a, uint32(rV&N<<(uint(O)%32))+uint32(_consts[19])))
	rW = int32(uint32(rV)>>(uint(L)%32)) ^ Jp
	Jq = *(*int32)(unsafe.Add(a, uint32(rW&N<<(uint(O)%32))+uint32(_consts[19])))
	rX = int32(uint32(rW)>>(uint(L)%32)) ^ Jq
	Jr = *(*int32)(unsafe.Add(a, uint32(rX&N<<(uint(O)%32))+uint32(_consts[19])))
	rY = I7 ^ (Jr ^ rF) ^ int32(uint32(rX)>>(uint(L)%32))
	Js = *(*int32)(unsafe.Add(a, uint32(rY&N<<(uint(O)%32))+uint32(_consts[19])))
	rZ = int32(uint32(rY)>>(uint(L)%32)) ^ Js
	Jt = *(*int32)(unsafe.Add(a, uint32(rZ&N<<(uint(O)%32))+uint32(_consts[19])))
	r0 = int32(uint32(rZ)>>(uint(L)%32)) ^ Jt
	Ju = *(*int32)(unsafe.Add(a, uint32(r0&N<<(uint(O)%32))+uint32(_consts[19])))
	r1 = int32(uint32(r0)>>(uint(L)%32)) ^ Ju
	Jv = *(*int32)(unsafe.Add(a, uint32(r1&N<<(uint(O)%32))+uint32(_consts[19])))
	hC = cq + 20
	eQ = cH + hB*-20
	hD = int32(uint32(r1)>>(uint(L)%32)) ^ Jv
	goto bs
d9:
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	hv = 2
	ID = *(*int32)(unsafe.Add(a, uint32((IC^ht)&255<<(uint(hv)%32))+uint32(_consts[19])))
	hw = ID ^ int32(uint32(ht)>>8)
	rk = cm - hv
	hx = 0
	rl = ag + hv
	if base.B2i32(rk == hx)|base.B2i32(rl&3 == hx) != hx {
		co = rl
		cH = rk
		cI = hw
		goto u
	}
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	IF = *(*int32)(unsafe.Add(a, uint32((IE^hw)&255<<2)+uint32(_consts[19])))
	hy = IF ^ int32(uint32(hw)>>8)
	hz = 3
	rm = cm - hz
	hA = 0
	rn = ag + hz
	if base.B2i32(rm == hA)|base.B2i32(rn&hz == hA) != hA {
		co = rn
		cH = rm
		cI = hy
		goto u
	}
	IG = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	IH = *(*int32)(unsafe.Add(a, uint32((IG^hy)&255<<2)+uint32(_consts[19])))
	ro = 4
	co = ag + ro
	cH = cm - ro
	cI = IH ^ int32(uint32(hy)>>8)
	goto u
ea:
	cq = co
	rD = cI
	rE = 0
	rF = cn
	rG = cn
	rH = cn
	goto ec
bt:
	aG = hC
	r2 = eQ
	hE = hD
ed:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bH = 255
	a3 = 2
	Jx = *(*int32)(unsafe.Add(a, uint32((Jw^hE)&bH<<(uint(a3)%32))+uint32(_consts[19])))
	aH = 8
	r3 = Jx ^ int32(uint32(hE)>>(uint(aH)%32))
	Jy = int32(*(*uint8)(unsafe.Add(a, uint32(aG+1))))
	Jz = *(*int32)(unsafe.Add(a, uint32((Jy^r3)&bH<<(uint(a3)%32))+uint32(_consts[19])))
	r4 = int32(uint32(r3)>>(uint(aH)%32)) ^ Jz
	JA = int32(*(*uint8)(unsafe.Add(a, uint32(aG+a3))))
	JB = *(*int32)(unsafe.Add(a, uint32((JA^r4)&bH<<(uint(a3)%32))+uint32(_consts[19])))
	r5 = int32(uint32(r4)>>(uint(aH)%32)) ^ JB
	JC = int32(*(*uint8)(unsafe.Add(a, uint32(aG+3))))
	JD = *(*int32)(unsafe.Add(a, uint32((JC^r5)&bH<<(uint(a3)%32))+uint32(_consts[19])))
	r6 = int32(uint32(r5)>>(uint(aH)%32)) ^ JD
	JE = int32(*(*uint8)(unsafe.Add(a, uint32(aG+4))))
	JF = *(*int32)(unsafe.Add(a, uint32((JE^r6)&bH<<(uint(a3)%32))+uint32(_consts[19])))
	r7 = int32(uint32(r6)>>(uint(aH)%32)) ^ JF
	JG = int32(*(*uint8)(unsafe.Add(a, uint32(aG+5))))
	JH = *(*int32)(unsafe.Add(a, uint32((JG^r7)&bH<<(uint(a3)%32))+uint32(_consts[19])))
	r8 = int32(uint32(r7)>>(uint(aH)%32)) ^ JH
	JI = int32(*(*uint8)(unsafe.Add(a, uint32(aG+6))))
	JJ = *(*int32)(unsafe.Add(a, uint32((JI^r8)&bH<<(uint(a3)%32))+uint32(_consts[19])))
	r9 = int32(uint32(r8)>>(uint(aH)%32)) ^ JJ
	sa = 7
	JK = int32(*(*uint8)(unsafe.Add(a, uint32(aG+sa))))
	JL = *(*int32)(unsafe.Add(a, uint32((JK^r9)&bH<<(uint(a3)%32))+uint32(_consts[19])))
	sb = int32(uint32(r9)>>(uint(aH)%32)) ^ JL
	sc = aG + aH
	hF = r2 - aH
	if uint32(sa) < uint32(hF) {
		aG = sc
		r2 = hF
		hE = sb
		goto ed
	}
	bI = sc
	bJ = hF
	eR = sb
	goto bu
bh:
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(J2) < uint32(sf+2) {
		goto ee
	}
	hM = sf
ef:
	sj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hM + sj
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Kc = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*uint8)(unsafe.Add(a, uint32(Kb+hM))) = uint8(Kc)
	sk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sk + sj
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Ke = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Kf = int32(uint32(Ke) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(sk+Kd))) = uint8(Kf)
	hN = 0
	m.StepsLeft = d - 1
	Kg = Fn2138(m, hN, hN, hN)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Kg
	goto bi
ee:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = d - 1
	Fn12222(m, a4)
	a = m.M
	d = m.StepsLeft
	sg = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(sg) < uint32(sh) {
		goto eg
	}
	aI = sh
eh:
	if aI == 0 {
		goto ab
	}
	if aI != 0 {
		goto ei
	}
ej:
	J5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J5 + aI
	J6 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = J6 + aI
	J7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J7 + aI
	J8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J8 - aI
	si = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = si - aI
	if si != aI {
		goto ab
	}
	J9 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = J9
ab:
	Ka = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Ka != 0 {
		ak = b
		goto b
	}
	hM = 0
	goto ef
eg:
	aI = sg
	goto eh
ei:
	J3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J4 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	base.MemoryCopy(m, J3, J4, aI)
	goto ej
bj:
	aJ = sl
	goto bk
bl:
	Kh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Ki = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	base.MemoryCopy(m, Kh, Ki, aJ)
	goto bm
aK:
	m.StepsLeft = d
	return 0
aL:
	m.StepsLeft = d - 1
	Ks = Fn12233(m, c, ah)
	a = m.M
	d = m.StepsLeft
	cN = Ks
	goto C
B:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 259 <= uint32(s3) {
		goto ek
	}
	m.StepsLeft = d - 1
	Fn12230(m, c)
	a = m.M
	d = m.StepsLeft
	s4 = 0
	eT = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ah|base.B2i32(259 <= uint32(eT)) == s4 {
		dG = s4
		goto v
	}
	if eT == 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(eT) < 3 {
		dF = s5
		goto l
	}
	aN = s5
	hT = eT
em:
	if aN == 0 {
		dF = aN
		goto l
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dE = s6 + aN
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(dE-1))))
	LI = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if ai != LI {
		dF = aN
		goto l
	}
	LJ = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+1)))
	if ai != LJ {
		dF = aN
		goto l
	}
	LK = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+2)))
	if ai != LK {
		dF = aN
		goto l
	}
	hU = s6
	hV = 2
en:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bL = aN + hU
	s7 = bL + 3
	LL = int32(*(*uint8)(unsafe.Add(a, uint32(s7))))
	if ai != LL {
		bM = s7
		goto k
	}
	s8 = bL + 4
	LM = int32(*(*uint8)(unsafe.Add(a, uint32(s8))))
	if ai != LM {
		bM = s8
		goto k
	}
	s9 = bL + 5
	LN = int32(*(*uint8)(unsafe.Add(a, uint32(s9))))
	if ai != LN {
		bM = s9
		goto k
	}
	ta = bL + 6
	LO = int32(*(*uint8)(unsafe.Add(a, uint32(ta))))
	if ai != LO {
		bM = ta
		goto k
	}
	tb = bL + 7
	LP = int32(*(*uint8)(unsafe.Add(a, uint32(tb))))
	if ai != LP {
		bM = tb
		goto k
	}
	tc = bL + 8
	LQ = int32(*(*uint8)(unsafe.Add(a, uint32(tc))))
	if ai != LQ {
		bM = tc
		goto k
	}
	td = bL + 9
	LR = int32(*(*uint8)(unsafe.Add(a, uint32(td))))
	if ai != LR {
		bM = td
		goto k
	}
	te = hU + 8
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(bL+10))))
	if LS == ai {
		goto eo
	}
ep:
	bM = aN + te + 2
k:
	tf = bM - (dE + 258) + 258
	if uint32(tf) < uint32(hT) {
		goto eq
	}
	eU = hT
er:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = eU
	hW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if uint32(eU) < 3 {
		tp = aN
		hX = hW
		goto ac
	}
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = hW + cL
	LT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(LT+hW))) = uint8(cL)
	tg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = tg + cL
	LU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	th = 0
	*(*uint8)(unsafe.Add(a, uint32(tg+LU))) = uint8(th)
	ti = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = ti + cL
	LV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	tj = eU - 3
	*(*uint8)(unsafe.Add(a, uint32(ti+LV))) = uint8(tj)
	tk = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = th
	LW = int32(*(*uint8)(unsafe.Add(a, uint32(tj&255)+uint32(_consts[26]))))
	tl = 2
	tm = c + 1176 + LW<<(uint(tl)%32)
	LX = int32(*(*uint16)(unsafe.Add(a, uint32(tm))))
	LY = LX + cL
	*(*uint16)(unsafe.Add(a, uint32(tm))) = uint16(LY)
	LZ = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	tn = c + 2440 + LZ<<(uint(tl)%32)
	L0 = int32(*(*uint16)(unsafe.Add(a, uint32(tn))))
	L4 = L0 + cL
	*(*uint16)(unsafe.Add(a, uint32(tn))) = uint16(L4)
	L5 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = L5 - tk
	L6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	to = tk + L6
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = to
	tw = to
es:
	Mh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	Mi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if Mh != Mi {
		goto B
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hY {
		goto et
	}
	tx = 0
eu:
	m.StepsLeft = d - 1
	Fn12223(m, c, tx, tw-hY, 0)
	a = m.M
	d = m.StepsLeft
	Mk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Mk
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(a9)+28))
	ty = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	if ty == 16 {
		goto ev
	}
	if ty < 8 {
		goto ew
	}
	tD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tD + 1
	Mp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(tD+Mp))) = uint8(Mq)
	Mr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))) = uint16(Mr)
	Ms = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	tE = Ms - 8
ex:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = tE
ew:
	tF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	tG = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if uint32(tF) < uint32(tG) {
		goto ey
	}
	aO = tG
ez:
	if aO == 0 {
		goto ad
	}
	if aO != 0 {
		goto eA
	}
eB:
	Mv = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = Mv + aO
	Mw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Mw + aO
	Mx = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = Mx + aO
	My = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = My - aO
	tH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tH - aO
	if tH != aO {
		goto ad
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Mz
ad:
	MA = *(*int32)(unsafe.Add(a, uint32(c)))
	MB = *(*int32)(unsafe.Add(a, uint32(MA)+16))
	if MB != 0 {
		goto B
	}
	dG = 0
v:
	cN = dG
	goto C
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if Ku != 0 {
		goto ae
	}
	m.StepsLeft = d - 1
	Fn12230(m, c)
	a = m.M
	d = m.StepsLeft
	Kv = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if Kv != 0 {
		goto ae
	}
	if ah != 0 {
		goto eC
	}
	dD = 0
w:
	cN = dD
	goto C
eC:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = 0
	if ah == 4 {
		goto eD
	}
	Lm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if Lm == 0 {
		goto af
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hR {
		goto eE
	}
	sS = 0
eF:
	Lo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn12223(m, c, sS, Lo-hR, 0)
	a = m.M
	d = m.StepsLeft
	Lp = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Lp
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	sT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	if sT == 16 {
		goto eG
	}
	if sT < 8 {
		goto eH
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sY + 1
	Lu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(sY+Lu))) = uint8(Lv)
	Lw = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = uint16(Lw)
	Lx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
	sZ = Lx - 8
eI:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[13]))) = sZ
eH:
	s0 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	s1 = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	if uint32(s0) < uint32(s1) {
		goto eJ
	}
	aM = s1
eK:
	if aM == 0 {
		goto ag
	}
	if aM != 0 {
		goto eL
	}
eM:
	LA = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = LA + aM
	LB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = LB + aM
	LC = *(*int32)(unsafe.Add(a, uint32(a8)+20))
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = LC + aM
	LD = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = LD - aM
	s2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s2 - aM
	if s2 != aM {
		goto ag
	}
	LE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = LE
ag:
	LF = *(*int32)(unsafe.Add(a, uint32(c)))
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+16))
	if LG != 0 {
		goto af
	}
	dD = 0
	goto w
eN:
	dD = 0
	goto w
ae:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hO
	Kw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Kx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(Kw+Kx))))
	sq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = sq + cK
	Ky = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(sq+Ky))) = uint8(hO)
	sr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = sr + cK
	Kz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(sr+Kz))) = uint8(hO)
	ss = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = ss + cK
	KA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(ss+KA))) = uint8(sp)
	st = c + 148 + sp<<2
	KB = int32(*(*uint16)(unsafe.Add(a, uint32(st))))
	KC = KB + cK
	*(*uint16)(unsafe.Add(a, uint32(st))) = uint16(KC)
	KD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = KD - cK
	KE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	su = KE + cK
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = su
	KF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	KG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	if KF != KG {
		goto A
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hP {
		goto eO
	}
	sv = 0
eP:
	m.StepsLeft = d - 1
	Fn12223(m, c, sv, su-hP, 0)
	a = m.M
	d = m.StepsLeft
	KI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = KI
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	sw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if sw == 16 {
		goto eQ
	}
	if sw < 8 {
		goto eR
	}
	sB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sB + 1
	KN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(sB+KN))) = uint8(KO)
	KP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = uint16(KP)
	KQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	sC = KQ - 8
eS:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = sC
eR:
	sD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	sE = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if uint32(sD) < uint32(sE) {
		goto eT
	}
	aK = sE
eU:
	if aK == 0 {
		goto ah
	}
	if aK != 0 {
		goto eV
	}
eW:
	KT = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = KT + aK
	KU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = KU + aK
	KV = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = KV + aK
	KW = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = KW - aK
	sF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sF - aK
	if sF != aK {
		goto ah
	}
	KX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = KX
ah:
	KY = *(*int32)(unsafe.Add(a, uint32(c)))
	KZ = *(*int32)(unsafe.Add(a, uint32(KY)+16))
	if KZ != 0 {
		goto A
	}
	goto eN
eO:
	KH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sv = KH + hP
	goto eP
eQ:
	sx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	sy = 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sx + sy
	KJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(sx+KJ))) = uint8(KK)
	sz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = sz + sy
	KL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	KM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(sz+KL))) = uint8(KM)
	sA = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))) = uint16(sA)
	sC = sA
	goto eS
eT:
	aK = sD
	goto eU
eV:
	KR = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	KS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	base.MemoryCopy(m, KR, KS, aK)
	goto eW
E:
	dD = hS
	goto w
eD:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hQ {
		goto eX
	}
	sG = 0
eY:
	K1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn12223(m, c, sG, K1-hQ, 1)
	a = m.M
	d = m.StepsLeft
	K2 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = K2
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(a7)+28))
	sH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	if sH == 16 {
		goto eZ
	}
	if sH < 8 {
		goto e0
	}
	sM = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sM + 1
	K7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(sM+K7))) = uint8(K8)
	K9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))) = uint16(K9)
	La = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	sN = La - 8
e1:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13]))) = sN
e0:
	sO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	sP = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if uint32(sO) < uint32(sP) {
		goto e2
	}
	aL = sP
e3:
	if aL == 0 {
		goto ai
	}
	if aL != 0 {
		goto e4
	}
e5:
	Ld = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = Ld + aL
	Le = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Le + aL
	Lf = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = Lf + aL
	Lg = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = Lg - aL
	sQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sQ - aL
	if sQ != aL {
		goto ai
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Lh
ai:
	Li = *(*int32)(unsafe.Add(a, uint32(c)))
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)+16))
	if Lj == 0 {
		goto e6
	}
e7:
	dD = 3
	goto w
eX:
	K0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sG = K0 + hQ
	goto eY
eZ:
	sI = *(*int32)(unsafe.Add(a, uint32(k)+20))
	sJ = 1
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sI + sJ
	K3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(sI+K3))) = uint8(K4)
	sK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = sK + sJ
	K5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	K6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(sK+K5))) = uint8(K6)
	sL = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))) = uint16(sL)
	sN = sL
	goto e1
e2:
	aL = sO
	goto e3
e4:
	Lb = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Lc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	base.MemoryCopy(m, Lb, Lc, aL)
	goto e5
e6:
	sR = 2
	Lk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Lk != 0 {
		hS = sR
		goto E
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Ll != 0 {
		hS = sR
		goto E
	}
	goto e7
af:
	hS = 1
	goto E
eE:
	Ln = *(*int32)(unsafe.Add(a, uint32(c)+56))
	sS = Ln + hR
	goto eF
eG:
	sU = *(*int32)(unsafe.Add(a, uint32(l)+20))
	sV = 1
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sU + sV
	Lq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(sU+Lq))) = uint8(Lr)
	sW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = sW + sV
	Ls = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Lt = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(sW+Ls))) = uint8(Lt)
	sX = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = uint16(sX)
	sZ = sX
	goto eI
eJ:
	aM = s0
	goto eK
eL:
	Ly = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Lz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	base.MemoryCopy(m, Ly, Lz, aM)
	goto eM
el:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = 0
	if ah == 4 {
		goto e8
	}
	MY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if MY == 0 {
		goto aj
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= h0 {
		goto e9
	}
	tU = 0
fa:
	M0 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn12223(m, c, tU, M0-h0, 0)
	a = m.M
	d = m.StepsLeft
	M1 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = M1
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	tV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	if tV == 16 {
		goto fb
	}
	if tV < 8 {
		goto fc
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t0 + 1
	M6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M7 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(t0+M6))) = uint8(M7)
	M8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = uint16(M8)
	M9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	t1 = M9 - 8
fd:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13]))) = t1
fc:
	t2 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	t3 = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if uint32(t2) < uint32(t3) {
		goto fe
	}
	aQ = t3
ff:
	if aQ == 0 {
		goto ak
	}
	if aQ != 0 {
		goto fg
	}
fh:
	Nc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = Nc + aQ
	Nd = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Nd + aQ
	Ne = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	*(*int32)(unsafe.Add(a, uint32(bb)+20)) = Ne + aQ
	Nf = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = Nf - aQ
	t4 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t4 - aQ
	if t4 != aQ {
		goto ak
	}
	Ng = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Ng
ak:
	Nh = *(*int32)(unsafe.Add(a, uint32(c)))
	Ni = *(*int32)(unsafe.Add(a, uint32(Nh)+16))
	if Ni != 0 {
		goto aj
	}
	dG = 0
	goto v
ac:
	L8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(L8+tp))))
	cM = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = hX + cM
	Ma = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	tr = 0
	*(*uint8)(unsafe.Add(a, uint32(Ma+hX))) = uint8(tr)
	ts = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = ts + cM
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(ts+Mb))) = uint8(tr)
	tt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = tt + cM
	Mc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(tt+Mc))) = uint8(tq)
	tu = c + 148 + tq<<2
	Md = int32(*(*uint16)(unsafe.Add(a, uint32(tu))))
	Me = Md + cM
	*(*uint16)(unsafe.Add(a, uint32(tu))) = uint16(Me)
	Mf = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Mf - cM
	Mg = *(*int32)(unsafe.Add(a, uint32(c)+108))
	tv = Mg + cM
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = tv
	tw = tv
	goto es
l:
	L7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	tp = dF
	hX = L7
	goto ac
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	LH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aN = LH
	hT = s3
	goto em
eo:
	if uint32(hV) < 250 {
		hU = te
		hV = hV + 8
		goto en
	}
	goto ep
eq:
	eU = tf
	goto er
et:
	Mj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tx = Mj + hY
	goto eu
ev:
	tz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	tA = 1
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tz + tA
	Ml = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(tz+Ml))) = uint8(Mm)
	tB = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tB + tA
	Mn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Mo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(tB+Mn))) = uint8(Mo)
	tC = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+uint32(_consts[14]))) = uint16(tC)
	tE = tC
	goto ex
ey:
	aO = tF
	goto ez
eA:
	Mt = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Mu = *(*int32)(unsafe.Add(a, uint32(n)+16))
	base.MemoryCopy(m, Mt, Mu, aO)
	goto eB
F:
	dG = h1
	goto v
e8:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 <= hZ {
		goto fi
	}
	tI = 0
fj:
	MD = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.StepsLeft = d - 1
	Fn12223(m, c, tI, MD-hZ, 1)
	a = m.M
	d = m.StepsLeft
	ME = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ME
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	tJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	if tJ == 16 {
		goto fk
	}
	if tJ < 8 {
		goto fl
	}
	tO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tO + 1
	MJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(tO+MJ))) = uint8(MK)
	ML = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))) = uint16(ML)
	MM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13])))
	tP = MM - 8
fm:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[13]))) = tP
fl:
	tQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	tR = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if uint32(tQ) < uint32(tR) {
		goto fn
	}
	aP = tR
fo:
	if aP == 0 {
		goto al
	}
	if aP != 0 {
		goto fp
	}
fq:
	MP = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = MP + aP
	MQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = MQ + aP
	MR = *(*int32)(unsafe.Add(a, uint32(ba)+20))
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = MR + aP
	MS = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = MS - aP
	tS = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tS - aP
	if tS != aP {
		goto al
	}
	MT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = MT
al:
	MU = *(*int32)(unsafe.Add(a, uint32(c)))
	MV = *(*int32)(unsafe.Add(a, uint32(MU)+16))
	if MV == 0 {
		goto fr
	}
fs:
	dG = 3
	goto v
fi:
	MC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tI = MC + hZ
	goto fj
fk:
	tK = *(*int32)(unsafe.Add(a, uint32(o)+20))
	tL = 1
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tK + tL
	MF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(tK+MF))) = uint8(MG)
	tM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = tM + tL
	MH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	MI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(tM+MH))) = uint8(MI)
	tN = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))) = uint16(tN)
	tP = tN
	goto fm
fn:
	aP = tQ
	goto fo
fp:
	MN = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	MO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	base.MemoryCopy(m, MN, MO, aP)
	goto fq
fr:
	tT = 2
	MW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if MW != 0 {
		h1 = tT
		goto F
	}
	MX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if MX != 0 {
		h1 = tT
		goto F
	}
	goto fs
aj:
	h1 = 1
	goto F
e9:
	MZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	tU = MZ + h0
	goto fa
fb:
	tW = *(*int32)(unsafe.Add(a, uint32(p)+20))
	tX = 1
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tW + tX
	M2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(tW+M2))) = uint8(M3)
	tY = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = tY + tX
	M4 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	M5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(tY+M4))) = uint8(M5)
	tZ = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+uint32(_consts[14]))) = uint16(tZ)
	t1 = tZ
	goto fd
fe:
	aQ = t2
	goto ff
fg:
	Na = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Nb = *(*int32)(unsafe.Add(a, uint32(p)+16))
	base.MemoryCopy(m, Na, Nb, aQ)
	goto fh
aM:
	m.StepsLeft = d
	return 0
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 666
	goto aO
aP:
	Nm = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if Nm != 0 {
		aj = 0
		goto a
	}
	ak = c
	goto b
aQ:
	Nn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	h3 = int32(int64(Nn) | int64(int32(2)<<(uint(h2)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint16(h3)
	if 14 <= h2 {
		goto ft
	}
	h4 = h3
	eV = h2 + 3
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = eV
	if 10 <= eV {
		goto fv
	}
	h5 = h4
	eW = eV + 7
fw:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = eW
	if eW == 16 {
		goto fx
	}
	if eW < 8 {
		goto fy
	}
	ui = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ui + 1
	Ny = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ui+Ny))) = uint8(h5)
	Nz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint16(Nz)
	NA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	uj = NA - 8
fz:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = uj
fy:
	goto m
ft:
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t6 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t5 + t6
	No = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(t5+No))) = uint8(h3)
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t7 + t6
	Np = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Nq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(t7+Np))) = uint8(Nq)
	t8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	t9 = int32(base.Ui32(int32(2)) >> (uint(16-t8) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint16(t9)
	h4 = t9
	eV = t8 - 13
	goto fu
fv:
	ua = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ub = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ua + ub
	Nr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ua+Nr))) = uint8(h4)
	uc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uc + ub
	Ns = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(uc+Ns))) = uint8(Nt)
	ud = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint16(ud)
	Nu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	h5 = ud
	eW = Nu - 9
	goto fw
fx:
	ue = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uf = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ue + uf
	Nv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ue+Nv))) = uint8(h5)
	ug = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ug + uf
	Nw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Nx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(ug+Nw))) = uint8(Nx)
	uh = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint16(uh)
	uj = uh
	goto fz
aR:
	NB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	uk = int32(int64(NB) | int64(eX<<(uint(eY)%32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint16(uk)
	ul = *(*int32)(unsafe.Add(a, uint32(c)+20))
	um = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ul + um
	NC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ul+NC))) = uint8(uk)
	un = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = un + um
	ND = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(un+ND))) = uint8(NE)
	uo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	up = int32(base.Ui32(int32(0)) >> (uint(16-uo) % 32))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = uint16(up)
	h6 = up
	eZ = uo - 13
	goto aS
aT:
	ur = *(*int32)(unsafe.Add(a, uint32(c)+20))
	us = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ur + us
	NG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(ur+NG))) = uint8(h6)
	ut = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ut + us
	NH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	NI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*uint8)(unsafe.Add(a, uint32(ut+NH))) = uint8(NI)
	goto Q
aU:
	base.MemoryFill(m, uz, int32(0), h8)
	goto aV
aW:
	aR = uA
	goto aX
aY:
	NV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	NW = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	base.MemoryCopy(m, NV, NW, aR)
	goto aZ
a8:
	m.StepsLeft = d
	return 0
a9:
	uE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cr = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uE + cr
	N3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*uint8)(unsafe.Add(a, uint32(uE+N3))) = uint8(ib)
	uF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uF + cr
	N4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N5 = *(*int32)(unsafe.Add(a, uint32(P)+48))
	uG = 8
	N6 = int32(uint32(N5) >> (uint(uG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(uF+N4))) = uint8(N6)
	uH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uH + cr
	N7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N8 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+50)))
	*(*uint8)(unsafe.Add(a, uint32(uH+N7))) = uint8(N8)
	uI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uI + cr
	N9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oa = int32(*(*uint8)(unsafe.Add(a, uint32(P)+51)))
	*(*uint8)(unsafe.Add(a, uint32(uI+N9))) = uint8(Oa)
	uJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uJ + cr
	Ob = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*uint8)(unsafe.Add(a, uint32(uJ+Ob))) = uint8(Oc)
	uK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uK + cr
	Od = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oe = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Of = int32(uint32(Oe) >> (uint(uG) % 32))
	*(*uint8)(unsafe.Add(a, uint32(uK+Od))) = uint8(Of)
	uL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = uL + cr
	Og = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Oh = int32(*(*uint16)(unsafe.Add(a, uint32(P)+10)))
	*(*uint8)(unsafe.Add(a, uint32(uL+Og))) = uint8(Oh)
	Oi = int32(*(*uint8)(unsafe.Add(a, uint32(P)+11)))
	uQ = Oi
	goto ba
bb:
	aS = uS
	goto bc
bd:
	Oq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Or = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	base.MemoryCopy(m, Oq, Or, aS)
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0 - uV
	goto bg
}
func Fn14717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var J, nr, ns, a5, nt, nu, nv, c, dF, U, dG, j, nw, ia, nx, bR int32
	var ib, ic, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, f, nI, dH, am int32
	var nJ, dI, id, ie, nK, nL, nM, V, nN, dJ, ig, bS, dK, dL, dM, ih int32
	var bT, dN, bU, dO, dP, dQ, dR, dS, bV, dT, ii, ij, ik, il, im, bW int32
	var nO, nP, nQ, nR, dU, dV, nS, in, bX, nT, io, ip, iq, nU, bY, nV int32
	var nW, dW, dX, ir, is, bZ, nX, it, iu, dY, iv, nY, nZ, g, n0, w int32
	var k, W, a6, X, a7, dZ, an, b0, n1, d0, d1, n2, x, ao, b1, n3 int32
	var d2, d3, n4, Y, ap, b2, n5, d4, d5, n6, y, aq, b3, n7, d6, d7 int32
	var n8, a8, ar, b4, n9, d8, d9, oa, as, at, b5, ob, ea, eb, oc, ec int32
	var iw, ix, iy, ed, b6, ee, b7, od, ef, eg, eh, oe, iz, ei, K, iA int32
	var a9, b8, ej, b9, iB, ek, of, iC, iD, iE, iF, iG, ca, el, em, ba int32
	var cb, og, iH, iI, d, cc, iJ, iK, iL, iM, bb, au, en, oh, oi, oj int32
	var ok, ol, om, cd, Z, eo, ep, eq, bc, er, es, et, bd, eu, on, iN int32
	var ev, ew, ce, cf, ex, cg, ch, be, iO, iP, iQ, iR, ey, ez, oo, op int32
	var oq, iS, iT, iU, ci, iV, bf, or, os, ot, ou, h, ov, ow, ox, oy int32
	var oz, eA, iW, iX, eB, iY, iZ, eC, i0, i1, i2, i3, i4, i5, z, l int32
	var aa, bg, ab, bh, eD, av, cj, oA, eE, eF, oB, A, aw, ck, oC, eG int32
	var eH, oD, ac, ax, cl, oE, eI, eJ, oF, B, ay, cm, oG, eK, eL, oH int32
	var bi, az, cn, oI, eM, eN, oJ, aA, aB, co, oK, eO, eP, oL, eQ, i6 int32
	var i7, i8, eR, cp, eS, cq, oM, eT, eU, eV, oN, C, n, ad, bj, ae int32
	var bk, eW, aC, cr, oO, eX, eY, oP, D, aD, cs, oQ, eZ, e0, oR, af int32
	var aE, ct, oS, e1, e2, oT, E, aF, cu, oU, e3, e4, oV, bl, aG, cv int32
	var oW, e5, e6, oX, aH, aI, cw, oY, e7, e8, oZ, e9, i9, ja, jb, fa int32
	var cx, fb, cy, o0, fc, fd, fe, o1, bm, cz, o2, cA, jc, jd, je, ff int32
	var jf, cB, jg, o3, jh, o4, ji, o5, o6, o7, jj, jk, fg, fh, jl, F int32
	var p, cC, fi, fj, fk, fl, fm, cD, fn, cE, fo, fp, cF, jm, jn, cG int32
	var o8, jo, cH, o9, pa, jp, jq, fq, fr, fs, ft, pb, jr, pc, js, pd int32
	var jt, ju, fu, fv, jv, fw, jw, jx, pe, pf, jy, jz, fx, fy, fz, jA int32
	var jB, jC, pg, q, jD, jE, fA, jF, aJ, jG, bn, fB, jH, jI, aK, bo int32
	var jJ, aL, bp, ph, jK, fC, jL, bq, fD, cI, fE, aM, jM, jN, jO, fF int32
	var br, jP, aN, jQ, jR, jS, bs, fG, jT, aO, jU, jV, jW, fH, fI, jX int32
	var jY, jZ, j0, j1, cJ, fJ, aP, pi, j2, fK, fL, j3, j4, cK, j5, j6 int32
	var fM, pj, j7, j8, pk, j9, ka, pl, fN, kb, fO, kc, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, cL, f6, bt int32
	var f7, f8, f9, cM, ga, gb, gc, pm, kd, ke, cN, gd, ge, gf, pn, cO int32
	var cP, po, kf, pp, pq, kg, kh, gg, pr, ps, pt, cQ, gh, pu, cR, pv int32
	var cS, pw, gi, gj, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt int32
	var ku, px, cT, kv, py, pz, pA, pB, gk, gl, gm, kw, kx, cU, pC, ky int32
	var gn, pD, gp, gq, kz, kA, kB, pE, r, kC, kD, gr, kE, aQ, kF, bu int32
	var gs, kG, kH, aR, bv, kI, aS, bw, pF, kJ, gt, kK, bx, gu, cV, gv int32
	var aT, kL, kM, kN, gw, by, kO, aU, kP, kQ, kR, bz, gx, kS, aV, kT int32
	var kU, kV, gy, gz, kW, kX, kY, kZ, k0, cW, gA, aW, pG, k1, gB, gC int32
	var k2, k3, cX, k4, k5, gD, pH, k6, k7, pI, k8, k9, pJ, gE, la, gF int32
	var lb, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var gV, gW, cY, gX, bA, gY, gZ, g0, cZ, g1, g2, g3, pK, lc, ld, c0 int32
	var g4, g5, g6, pL, c1, c2, pM, le, pN, pO, lf, lg, lh, li, lj, pP int32
	var lk, g7, pQ, o, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, bB int32
	var p2, c3, ll, c4, p3, p4, p5, g8, g9, ag, p6, L, p7, p8, lm, p9 int32
	var qa, ln, qb, qc, lo, qd, qe, lp, lq, e, qf, qg, qh, G, c5, ha int32
	var lr, qi, hb, hc, hd, he, c6, c7, ls, qj, lt, lu, hf, hg, c8, hh int32
	var hi, qk, c9, ql, hj, qm, qn, qo, lv, hk, lw, lx, ly, ah, N, da int32
	var hl, db, qp, dc, dd, qq, de, qr, df, qs, dg, hm, ai, bC, aX, hn int32
	var bD, ho, qt, qu, qv, qw, lz, hp, lA, lB, dh, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, qx, lQ, qy, O, lR, di, qz int32
	var lS, qA, lT, qB, lU, qC, lV, hq, lW, hr, lX, lY, lZ, dj, l4, aY int32
	var hs, P, Q, l5, dk, qD, l6, qE, l7, qF, l8, qG, ht, R, l9, dl int32
	var qH, ma, qI, mb, qJ, mc, qK, bE, qL, hu, qM, md, qN, me, mf, aZ int32
	var mg, mh, mi, qO, qP, mj, bF, hv, qQ, qR, hw, hx, mk, hy, bG, dm int32
	var ml, mm, qS, mn, mo, mp, hz, mq, hA, hB, dn, hC, hD, qT, mr, hE int32
	var hF, H, I, hG, do, hH, ms, s, mt, hI, dp, dq, S, dr, qU, mu int32
	var mv, t, qV, qW, qX, qY, qZ, q0, q1, q2, q3, mw, hJ, mx, my, mz int32
	var mA, q4, mB, hK, mC, hL, hM, q5, q6, a0, q7, q8, hN, ds, hO, bH int32
	var dt, q9, hP, ra, rb, rc, bI, rd, mD, re, rf, mE, bJ, hQ, du, hR int32
	var mF, mG, mH, mI, mJ, hS, aj, dv, dw, dx, T, a1, bK, rg, bL, rh int32
	var hT, mK, ri, mL, mM, mN, mO, hU, rj, mP, mQ, dy, rk, mR, mS, hV int32
	var rl, u, ak, a2, bM, rm, hW, rn, mT, mU, mV, mW, hX, ro, mX, mY int32
	var dz, rp, mZ, m0, hY, m1, rq, rr, rs, hZ, rt, ru, i, dA, m2, a3 int32
	var bN, h0, m3, m4, rv, rw, m5, dB, rx, m6, m7, dC, h1, ry, rz, rA int32
	var rB, rC, rD, rE, m8, h2, dD, rF, m9, rG, rH, rI, rJ, rK, rL, bO int32
	var bP, na, bQ, rM, nb, rN, nc, rO, rP, rQ, rR, al, rS, rT, nd, h3 int32
	var h4, ne, rU, nf, rV, rW, h5, ng, rX, nh, a4, v, rY, dE, h6, ni int32
	var rZ, r0, nj, r1, nk, r2, r3, h7 int32
	var nl int64
	var nm, h8, h9, nn, no, np, nq float64
	_, _, _ = of, og, qU
	J = 0
	if l3 != 0 {
		goto as
	}
	nu = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[29])))
	if nu == 0 {
		goto d
	}
	c = l0
	dF = l0 + 7224
at:
	U = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	if 0 <= U {
		goto au
	}
	dG = 256
av:
	if l2 < dG {
		goto aw
	}
	j = dG
ax:
	if l3 == 0 {
		goto ay
	}
	nF = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[31])))
	if nF != 2 {
		goto m
	}
	m.StepsLeft = a - 1
	Fn14477(m, c)
	b = m.M
	a = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
az:
	lk = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[32])))
	if lk != 0 {
		goto aA
	}
	g7 = 2
aB:
	pQ = m.G0
	o = pQ - 1072
	m.G0 = o
	base.MemoryFill(m, o+48, int32(0), int32(1024))
	if uint32(j-257) <= 4294967039 {
		goto aC
	}
	pS = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	pT = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	pU = Fn14467(m, pS, pT)
	b = m.M
	a = m.StepsLeft
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	if pU != 0 {
		i = J
		goto b
	}
	pW = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	pX = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	pY = Fn14467(m, pW*pX, 4)
	b = m.M
	a = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	if pY != 0 {
		i = J
		goto b
	}
	p0 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	p1 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	bB = Fn5042(m, p0*p1<<2)
	b = m.M
	a = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	if bB == 0 {
		i = J
		goto b
	}
	if g7 <= 0 {
		goto aD
	}
	c3 = g7
aE:
	ll = bB
	c4 = J
aF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p3 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c4 < p3 {
		goto aG
	}
	m.StepsLeft = a - 1
	e = Fn5042(m, 8340)
	b = m.M
	a = m.StepsLeft
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	qg = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	qh = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	G = e + 1040
	c5 = 0
	base.MemoryFill(m, G, c5, int32(5120))
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = c3
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[33]))) = bB
	ha = qg * qh << 2
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = ha
	lr = e + 6160
	qi = base.I32_div_u_s(int32(65536), j)
	hb = c5
	hc = j
	hd = c5
	he = c5
aH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hc != 0 {
		goto aI
	}
	qj = base.I32_div_s(c3-1, int32(3))
	*(*int32)(unsafe.Add(b, uint32(e))) = qj + 30
	lt = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[33])))
	lu = 0
	hf = e + 8208
	hg = hf
	c8 = lu
	hh = lu
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c8 != 32 {
		goto aK
	}
	hi = 32
	*(*int32)(unsafe.Add(b, uint32(o)+32)) = hi
	m.StepsLeft = a - 1
	Fn14473(m, 5, 9040048, o+hi)
	b = m.M
	a = m.StepsLeft
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	c9 = base.I32_div_s(ha, c3<<2)
	ql = base.I32_div_s(c9, int32(100))
	hj = *(*int32)(unsafe.Add(b, uint32(e)+4))
	qm = base.I32_rem_s(hj, int32(499))
	if qm != 0 {
		hk = 1996
		goto o
	}
	qn = base.I32_rem_s(hj, int32(491))
	if qn != 0 {
		hk = 1964
		goto o
	}
	qo = base.I32_rem_s(hj, int32(487))
	if qo != 0 {
		goto aL
	}
	lv = 2012
aM:
	hk = lv
o:
	if uint32(c9+99) < 199 {
		goto aN
	}
	lw = ql
aO:
	lx = 0
	if lx < c9 {
		goto aP
	}
	ly = lx
aQ:
	ah = lt
	N = 1024
	da = hi
	hl = 2048
	db = J
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if db != ly {
		goto aR
	}
	*(*float64)(unsafe.Add(b, uint32(o)+16)) = base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(N), float32(0.0009765625)))
	m.StepsLeft = a - 1
	Fn14473(m, 5, 9058562, o+16)
	b = m.M
	a = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	hw = 0
	hx = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if hw < hx {
		goto aS
	}
	mk = hw
aT:
	hy = G
	bG = hw
aU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if mk == bG {
		goto aV
	}
	dm = 0
aW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dm != 16 {
		goto aX
	}
	mp = 20
	*(*int32)(unsafe.Add(b, uint32(e+bG*mp)+1056)) = bG
	hy = hy + mp
	bG = bG + 1
	goto aU
f:
	m.StepsLeft = a
	return 0
g:
	m.StepsLeft = a
	return h7
c:
	if v == 0 {
		h7 = a4
		goto g
	}
	rY = *(*int32)(unsafe.Add(b, uint32(v)))
	if rY == 0 {
		goto h
	}
	dE = 0
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h6 = *(*int32)(unsafe.Add(b, uint32(v)))
	if dE == 128 {
		goto aZ
	}
	ni = *(*int32)(unsafe.Add(b, uint32(h6+dE)))
	if ni != 0 {
		goto a0
	}
a1:
	dE = dE + 4
	goto aY
a2:
	m.StepsLeft = a - 1
	Fn14477(m, c)
	b = m.M
	a = m.StepsLeft
	rX = m.ExcPending
	if rX != 0 {
		goto a
	}
	nh = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = nh
	a4 = nh
	v = al
	goto c
i:
	ng = 0
	*(*int32)(unsafe.Add(b, uint32(c))) = ng
	a4 = ng
	v = h5
	goto c
e:
	rS = *(*int32)(unsafe.Add(b, uint32(dF)))
	if rS == 0 {
		goto a3
	}
	if l3 != 0 {
		goto a2
	}
	rT = *(*int32)(unsafe.Add(b, uint32(c)))
	if rT == 0 {
		h5 = al
		goto i
	}
	nd = 0
	h3 = nd
	h4 = nd
a4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ne = *(*int32)(unsafe.Add(b, uint32(c)))
	rU = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if rU <= h3 {
		goto a5
	}
	nf = *(*int32)(unsafe.Add(b, uint32(ne+h4)))
	if nf != 0 {
		goto a6
	}
a7:
	h3 = h3 + 1
	h4 = h4 + 4
	goto a4
q:
	al = 0
	goto e
d:
	m.StepsLeft = a
	return 1
r:
	nR = *(*int32)(unsafe.Add(b, uint32(c)+4))
	dU = nR*6 + 12
	m.StepsLeft = a - 1
	dV = Fn14471(m, nL, dU)
	b = m.M
	a = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = dV
	if dV == 0 {
		al = f
		goto e
	}
	if dU != 0 {
		goto a8
	}
a9:
	in = 0
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = in
	bX = in
ba:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bX != 128 {
		goto bb
	}
	io = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	ip = 0
	if ip < io {
		goto bc
	}
	iq = ip
bd:
	nU = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	bY = 0
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bY != iq {
		goto bf
	}
	m.StepsLeft = a - 1
	nY = Fn14467(m, j, 32)
	b = m.M
	a = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	if nY != 0 {
		bm = am
		goto j
	}
	m.StepsLeft = a - 1
	g = Fn5042(m, j<<5)
	b = m.M
	a = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	if g == 0 {
		bm = am
		goto j
	}
	nl = 133143986176
	*(*int64)(unsafe.Add(b, uint32(g)+16)) = nl
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 270582939648
	*(*int64)(unsafe.Add(b, uint32(g))) = nl
	w = *(*int32)(unsafe.Add(b, uint32(g)+20))
	k = *(*int32)(unsafe.Add(b, uint32(g)+16))
	W = *(*int32)(unsafe.Add(b, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(b, uint32(g)+8))
	X = *(*int32)(unsafe.Add(b, uint32(f)))
	a7 = *(*int32)(unsafe.Add(b, uint32(g)+4))
	dZ = *(*int32)(unsafe.Add(b, uint32(g)))
	if a7 <= dZ {
		goto s
	}
	an = dZ
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a7 < an {
		goto s
	}
	b0 = a6
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b0 <= W {
		goto bi
	}
	an = an + 1
	goto bg
bj:
	nQ = *(*int32)(unsafe.Add(b, uint32(dF)))
	if nQ == 0 {
		h7 = J
		goto g
	}
	h5 = J
	goto i
bk:
	bW = 0
	nO = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	nP = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	Fn14511(m, a5, l0, bW, bW, bW, bW, nO, nP)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l3))) = a5
	goto d
bl:
	nv = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[29])))
	if nv == 0 {
		goto bk
	}
	c = a5
	dF = l0 + 7224
	goto at
as:
	nr = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	ns = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	a5 = Fn14475(m, nr, ns)
	b = m.M
	a = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = a5
	if a5 != 0 {
		goto bl
	}
	goto f
a:
	m.StepsLeft = a
	return 0
au:
	dG = 255
	goto av
aw:
	j = l2
	goto ax
m:
	m.StepsLeft = a - 1
	f = Fn5043(m, 20, 1)
	b = m.M
	a = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	if f == 0 {
		goto q
	}
	dH = 0
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = dH
	*(*int32)(unsafe.Add(b, uint32(f)+4)) = dH
	m.StepsLeft = a - 1
	am = Fn5042(m, 128)
	b = m.M
	a = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = am
	dI = dH
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	id = dI + 4
	if id != 132 {
		goto bn
	}
	m.StepsLeft = a - 1
	nL = Fn5042(m, 6)
	b = m.M
	a = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	V = Fn5042(m, 2044)
	b = m.M
	a = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = V
	if V == 0 {
		goto r
	}
	dJ = V + 1020
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = dJ
	ig = 0
	bS = ig
	dK = dJ
	dL = ig
	dM = dJ
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bS == 16 {
		goto bp
	}
	*(*int32)(unsafe.Add(b, uint32(dM))) = bS
	*(*int32)(unsafe.Add(b, uint32(dK))) = dL
	il = 4
	im = 1
	bS = bS + im
	dK = dK - il
	dL = dL - im
	dM = dM + il
	goto bo
bq:
	nH = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[31])))
	if nH == 2 {
		goto az
	}
	goto m
ay:
	nw = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	ia = Fn5043(m, 4, nw)
	b = m.M
	a = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = ia
	if ia == 0 {
		goto bj
	}
	bR = 0
	ib = -1
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ic = ib + 1
	ny = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if ny <= ic {
		goto bq
	}
	nz = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	m.StepsLeft = a - 1
	nA = Fn5043(m, 1, nz)
	b = m.M
	a = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(nC+bR))) = nA
	nD = *(*int32)(unsafe.Add(b, uint32(c)))
	nE = *(*int32)(unsafe.Add(b, uint32(nD+bR)))
	if nE != 0 {
		bR = bR + 4
		ib = ic
		goto br
	}
	goto q
bn:
	m.StepsLeft = a - 1
	ie = Fn5042(m, 4096)
	b = m.M
	a = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(dI+am))) = ie
	if ie != 0 {
		dI = id
		goto bm
	}
	al = f
	goto e
bp:
	ih = 16
	dN = ih
	dO = ih
	dQ = V + 956
	dS = V + 1084
	bT = dN
	bU = dO
	dP = dQ
	dR = dS
bs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bT != 48 {
		*(*int32)(unsafe.Add(b, uint32(dR))) = bU
		*(*int32)(unsafe.Add(b, uint32(dP))) = 0 - bU
		ij = 4
		ik = 1
		dN = bT + ik
		dO = bU + bT&ik
		dQ = dP - ij
		dS = dR + ij
		bT = dN
		bU = dO
		dP = dQ
		dR = dS
		goto bs
	}
	bV = 828
	dT = V + 1212
bt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bV == -4 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(dT))) = 32
	*(*int32)(unsafe.Add(b, uint32(bV+V))) = -32
	ii = 4
	bV = bV - ii
	dT = dT + ii
	goto bt
a8:
	base.MemoryFill(m, dV, int32(0), dU)
	goto a9
bb:
	nT = *(*int32)(unsafe.Add(b, uint32(am+bX)))
	base.MemoryFill(m, nT, int32(0), int32(4096))
	bX = bX + 4
	goto ba
bc:
	iq = io
	goto bd
bf:
	nV = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[34])))
	nW = *(*int32)(unsafe.Add(b, uint32(nV+bY<<2)))
	dW = nU
	dX = nW
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 < dW) {
		bY = bY + 1
		goto be
	}
	ir = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	is = 0
	bZ = *(*int32)(unsafe.Add(b, uint32(dX)))
	if base.B2i32(is <= ir)&base.B2i32(ir == bZ) == is {
		goto bv
	}
bw:
	dW = dW - 1
	dX = dX + 4
	goto bu
bv:
	nX = *(*int32)(unsafe.Add(b, uint32(am+int32(uint32(bZ)>>17)&124)))
	it = nX + int32(uint32(bZ)>>4)&4032 + int32(uint32(bZ)>>2)&62
	iu = int32(*(*uint16)(unsafe.Add(b, uint32(it))))
	dY = iu + 1
	if dY != dY&65535 {
		goto bx
	}
	iv = dY
by:
	*(*uint16)(unsafe.Add(b, uint32(it))) = uint16(iv)
	goto bw
bx:
	iv = iu
	goto by
j:
	cz = 0
bz:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cz != 128 {
		goto bA
	}
	if l1 != 0 {
		goto bB
	}
	ks = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	kt = 0
	if kt < ks {
		goto bC
	}
	ku = kt
bD:
	px = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	cT = 0
bE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cT == ku {
		goto t
	}
	kv = cT << 2
	py = *(*int32)(unsafe.Add(b, uint32(c)))
	pz = *(*int32)(unsafe.Add(b, uint32(kv+py)))
	pA = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[34])))
	pB = *(*int32)(unsafe.Add(b, uint32(pA+kv)))
	gk = px
	gl = pz
	gm = pB
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < gk {
		goto bG
	}
	cT = cT + 1
	goto bE
bH:
	iz = 1
	if j <= iz {
		goto bI
	}
	ei = j
bJ:
	K = 1
bK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if K != ei {
		goto bL
	}
	cc = ei
bM:
	iJ = c + 1040
	iK = c + 16
	iL = c + 3088
	iM = c + 2064
	bb = 0
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cc != bb {
		goto bO
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = cc
	iV = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	if 0 <= iV {
		goto bP
	}
bQ:
	m.StepsLeft = a - 1
	Fn4982(m, g)
	b = m.M
	a = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	ou = *(*int32)(unsafe.Add(b, uint32(f)))
	bm = ou
	goto j
u:
	if a7 <= x {
		goto v
	}
	ao = a7
bR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ao < x {
		goto v
	}
	b1 = a6
bS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b1 <= W {
		goto bT
	}
	ao = ao - 1
	goto bR
s:
	x = dZ
	goto u
bi:
	n1 = *(*int32)(unsafe.Add(b, uint32(X+an<<2)))
	d0 = k
	d1 = n1 + b0<<6 + k<<1
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d0 <= w) {
		b0 = b0 + 1
		goto bh
	}
	n2 = int32(*(*uint16)(unsafe.Add(b, uint32(d1))))
	if n2 == 0 {
		d0 = d0 + 1
		d1 = d1 + 2
		goto bU
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = an
	x = an
	goto u
w:
	if W <= a6 {
		goto x
	}
	ap = a6
bV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if W < ap {
		goto x
	}
	b2 = x
bW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b2 <= Y {
		goto bX
	}
	ap = ap + 1
	goto bV
v:
	Y = a7
	goto w
bT:
	n3 = *(*int32)(unsafe.Add(b, uint32(X+ao<<2)))
	d2 = k
	d3 = n3 + b1<<6 + k<<1
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d2 <= w) {
		b1 = b1 + 1
		goto bS
	}
	n4 = int32(*(*uint16)(unsafe.Add(b, uint32(d3))))
	if n4 == 0 {
		d2 = d2 + 1
		d3 = d3 + 2
		goto bY
	}
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = ao
	Y = ao
	goto w
y:
	if W <= y {
		goto z
	}
	aq = W
bZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aq < y {
		goto z
	}
	b3 = x
b0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b3 <= Y {
		goto b1
	}
	aq = aq - 1
	goto bZ
x:
	y = a6
	goto y
bX:
	n5 = *(*int32)(unsafe.Add(b, uint32(X+b2<<2)))
	d4 = k
	d5 = n5 + ap<<6 + k<<1
b2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d4 <= w) {
		b2 = b2 + 1
		goto bW
	}
	n6 = int32(*(*uint16)(unsafe.Add(b, uint32(d5))))
	if n6 == 0 {
		d4 = d4 + 1
		d5 = d5 + 2
		goto b2
	}
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = ap
	y = ap
	goto y
A:
	if w <= k {
		goto B
	}
	ar = k
b3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if w < ar {
		goto B
	}
	b4 = x
b4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b4 <= Y {
		goto b5
	}
	ar = ar + 1
	goto b3
z:
	a8 = W
	goto A
b1:
	n7 = *(*int32)(unsafe.Add(b, uint32(X+b3<<2)))
	d6 = k
	d7 = n7 + aq<<6 + k<<1
b6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d6 <= w) {
		b3 = b3 + 1
		goto b0
	}
	n8 = int32(*(*uint16)(unsafe.Add(b, uint32(d7))))
	if n8 == 0 {
		d6 = d6 + 1
		d7 = d7 + 2
		goto b6
	}
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = aq
	a8 = aq
	goto A
C:
	if w <= as {
		goto D
	}
	at = w
b7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if at < as {
		goto D
	}
	b5 = x
b8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b5 <= Y {
		goto b9
	}
	at = at - 1
	goto b7
B:
	as = k
	goto C
b5:
	n9 = *(*int32)(unsafe.Add(b, uint32(X+b4<<2)))
	d8 = y
	d9 = n9 + y<<6 + ar<<1
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(d8 <= a8) {
		b4 = b4 + 1
		goto b4
	}
	oa = int32(*(*uint16)(unsafe.Add(b, uint32(d9))))
	if oa == 0 {
		d8 = d8 + 1
		d9 = d9 - -64
		goto ca
	}
	*(*int32)(unsafe.Add(b, uint32(g)+16)) = ar
	as = ar
	goto C
E:
	iw = (a8 - y) * 12
	ix = (Y - x) << 4
	iy = (ec - as) << 3
	*(*int32)(unsafe.Add(b, uint32(g)+24)) = iw*iw + ix*ix + iy*iy
	ed = 0
	b6 = x
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b6 <= Y {
		goto cc
	}
	*(*int32)(unsafe.Add(b, uint32(g)+28)) = ed
	goto bH
D:
	ec = w
	goto E
b9:
	ob = *(*int32)(unsafe.Add(b, uint32(X+b5<<2)))
	ea = y
	eb = ob + y<<6 + at<<1
cd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(ea <= a8) {
		b5 = b5 + 1
		goto b8
	}
	oc = int32(*(*uint16)(unsafe.Add(b, uint32(eb))))
	if oc == 0 {
		ea = ea + 1
		eb = eb - -64
		goto cd
	}
	*(*int32)(unsafe.Add(b, uint32(g)+20)) = at
	ec = at
	goto E
ce:
	ed = ee
	b6 = b6 + 1
	goto cb
cc:
	ee = ed
	b7 = y
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a8 < b7 {
		goto ce
	}
	od = *(*int32)(unsafe.Add(b, uint32(X+b6<<2)))
	ef = od + b7<<6 + as<<1
	eg = ee
	eh = as
cg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eh <= ec) {
		ee = eg
		b7 = b7 + 1
		goto cf
	}
	oe = int32(*(*uint16)(unsafe.Add(b, uint32(ef))))
	ef = ef + 2
	eg = eg + base.B2i32(oe != 0)
	eh = eh + 1
	goto cg
bI:
	ei = iz
	goto bJ
ch:
	h = g + K<<5
	ov = *(*int32)(unsafe.Add(b, uint32(d)+4))
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = ov
	ow = *(*int32)(unsafe.Add(b, uint32(d)+12))
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = ow
	ox = *(*int32)(unsafe.Add(b, uint32(d)+20))
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = ox
	oy = *(*int32)(unsafe.Add(b, uint32(d)))
	*(*int32)(unsafe.Add(b, uint32(h))) = oy
	oz = *(*int32)(unsafe.Add(b, uint32(d)+8))
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = oz
	eA = *(*int32)(unsafe.Add(b, uint32(d)+16))
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = eA
	iW = *(*int32)(unsafe.Add(b, uint32(d)+4))
	iX = *(*int32)(unsafe.Add(b, uint32(d)))
	eB = (iW - iX) << 4
	iY = *(*int32)(unsafe.Add(b, uint32(d)+12))
	iZ = *(*int32)(unsafe.Add(b, uint32(d)+8))
	eC = (iY - iZ) * 12
	i0 = *(*int32)(unsafe.Add(b, uint32(d)+20))
	if eC < eB {
		goto ci
	}
	i1 = eC
cj:
	if i1 < (i0-eA)<<3 {
		goto ck
	}
	i2 = base.B2i32(eB <= eC)
cl:
	switch i2 - 1 {
	case 0:
		goto cm
	case 1:
		goto cn
	default:
	}
	i3 = base.I32_div_s(iW+iX, int32(2))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = i3
	*(*int32)(unsafe.Add(b, uint32(h))) = i3 + 1
F:
	z = *(*int32)(unsafe.Add(b, uint32(d)+20))
	l = *(*int32)(unsafe.Add(b, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(b, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(b, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(b, uint32(f)))
	bh = *(*int32)(unsafe.Add(b, uint32(d)+4))
	eD = *(*int32)(unsafe.Add(b, uint32(d)))
	if bh <= eD {
		goto G
	}
	av = eD
co:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bh < av {
		goto G
	}
	cj = bg
cp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cj <= aa {
		goto cq
	}
	av = av + 1
	goto co
bL:
	if K<<1 <= j {
		goto cr
	}
	iG = 0
	ca = g
	el = iG
	em = K
	ba = iG
cs:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if em == 0 {
		d = el
		goto H
	}
	cb = *(*int32)(unsafe.Add(b, uint32(ca+24)))
	og = base.B2i32(ba < cb)
	if ba < cb {
		goto ct
	}
	iH = ba
cu:
	if ba < cb {
		goto cv
	}
	iI = el
cw:
	ca = ca + 32
	el = iI
	em = em - 1
	ba = iH
	goto cs
H:
	if d != 0 {
		goto ch
	}
	cc = K
	goto bM
cr:
	iA = 0
	a9 = g
	b8 = iA
	ej = K
	b9 = iA
cx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ej == 0 {
		d = b8
		goto H
	}
	iB = *(*int32)(unsafe.Add(b, uint32(a9+28)))
	if b9 < iB {
		goto cy
	}
	iE = b8
	iF = b9
cz:
	a9 = a9 + 32
	b8 = iE
	ej = ej - 1
	b9 = iF
	goto cx
cy:
	ek = *(*int32)(unsafe.Add(b, uint32(a9+24)))
	of = base.B2i32(0 < ek)
	if 0 < ek {
		goto cA
	}
	iC = b8
cB:
	if 0 < ek {
		goto cC
	}
	iD = b9
cD:
	iE = iC
	iF = iD
	goto cz
cA:
	iC = a9
	goto cB
cC:
	iD = iB
	goto cD
ct:
	iH = cb
	goto cu
cv:
	iI = ca
	goto cw
bO:
	au = g + bb<<5
	en = *(*int32)(unsafe.Add(b, uint32(au)+16))
	oh = *(*int32)(unsafe.Add(b, uint32(au)+20))
	oi = *(*int32)(unsafe.Add(b, uint32(au)+12))
	oj = *(*int32)(unsafe.Add(b, uint32(au)+8))
	ok = *(*int32)(unsafe.Add(b, uint32(au)+4))
	ol = *(*int32)(unsafe.Add(b, uint32(au)))
	om = *(*int32)(unsafe.Add(b, uint32(f)))
	cd = 0
	Z = cd
	eo = cd
	ep = cd
	eq = cd
	bc = ol
cE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bc <= ok {
		goto cF
	}
	if Z == 0 {
		goto cG
	}
	ez = Z >> 1
	oo = base.I32_div_s(eq+ez, Z)
	op = base.I32_div_s(ez+eo, Z)
	oq = base.I32_div_s(ez+ep, Z)
	iS = op
	iT = oo
	iU = oq
cH:
	ci = bb << 2
	*(*int32)(unsafe.Add(b, uint32(iJ+ci))) = iS
	*(*int32)(unsafe.Add(b, uint32(ci+iK))) = iU
	*(*int32)(unsafe.Add(b, uint32(ci+iM))) = iT
	*(*int32)(unsafe.Add(b, uint32(ci+iL))) = 0
	bb = bb + 1
	goto bN
cF:
	er = Z
	es = eo
	et = ep
	bd = oj
	eu = eq
cI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(bd <= oi) {
		Z = er
		eo = es
		ep = et
		eq = eu
		bc = bc + 1
		goto cE
	}
	on = *(*int32)(unsafe.Add(b, uint32(om+bc<<2)))
	iN = 2
	ev = en
	ew = on + bd<<6 + en<<1
	ce = er
	cf = es
	ex = en<<3 | 4
	cg = et
	ch = eu
cJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(ev <= oh) {
		er = ce
		es = cf
		et = cg
		bd = bd + 1
		eu = ch
		goto cI
	}
	be = int32(*(*uint16)(unsafe.Add(b, uint32(ew))))
	if be != 0 {
		goto cK
	}
	iO = ce
	iP = cf
	iQ = cg
	iR = ch
cL:
	ev = ev + 1
	ew = ew + 2
	ce = iO
	cf = iP
	ex = ex + 8
	cg = iQ
	ch = iR
	goto cJ
cK:
	iO = ce + be
	iP = be*(bd<<(uint(iN)%32)|iN) + cf
	iQ = be*(bc<<3|4) + cg
	iR = ex*be + ch
	goto cL
cG:
	ey = 255
	iS = ey
	iT = ey
	iU = ey
	goto cH
bP:
	bf = cc << 2
	*(*int32)(unsafe.Add(b, uint32(iK+bf))) = int32(uint32(iV)>>16) & 255
	or = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[35]))))
	*(*int32)(unsafe.Add(b, uint32(bf+iJ))) = or
	os = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[30]))))
	*(*int32)(unsafe.Add(b, uint32(bf+c)+uint32(_consts[36]))) = 127
	*(*int32)(unsafe.Add(b, uint32(bf+iM))) = os
	*(*int32)(unsafe.Add(b, uint32(bf+iL))) = 0
	goto bQ
cn:
	i5 = base.I32_div_s(eA+i0, int32(2))
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = i5
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = i5 + 1
	goto F
cm:
	i4 = base.I32_div_s(iZ+iY, int32(2))
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = i4
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = i4 + 1
	goto F
ci:
	i1 = eB
	goto cj
ck:
	i2 = 2
	goto cl
cM:
	C = *(*int32)(unsafe.Add(b, uint32(h)+20))
	n = *(*int32)(unsafe.Add(b, uint32(h)+16))
	ad = *(*int32)(unsafe.Add(b, uint32(h)+12))
	bj = *(*int32)(unsafe.Add(b, uint32(h)+8))
	ae = *(*int32)(unsafe.Add(b, uint32(f)))
	bk = *(*int32)(unsafe.Add(b, uint32(h)+4))
	eW = *(*int32)(unsafe.Add(b, uint32(h)))
	if bk <= eW {
		goto I
	}
	aC = eW
cN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bk < aC {
		goto I
	}
	cr = bj
cO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cr <= ad {
		goto cP
	}
	aC = aC + 1
	goto cN
J:
	if bh <= A {
		goto K
	}
	aw = bh
cQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aw < A {
		goto K
	}
	ck = bg
cR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ck <= aa {
		goto cS
	}
	aw = aw - 1
	goto cQ
G:
	A = eD
	goto J
cq:
	oA = *(*int32)(unsafe.Add(b, uint32(ab+av<<2)))
	eE = l
	eF = oA + cj<<6 + l<<1
cT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eE <= z) {
		cj = cj + 1
		goto cp
	}
	oB = int32(*(*uint16)(unsafe.Add(b, uint32(eF))))
	if oB == 0 {
		eE = eE + 1
		eF = eF + 2
		goto cT
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = av
	A = av
	goto J
L:
	if aa <= bg {
		goto M
	}
	ax = bg
cU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aa < ax {
		goto M
	}
	cl = A
cV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cl <= ac {
		goto cW
	}
	ax = ax + 1
	goto cU
K:
	ac = bh
	goto L
cS:
	oC = *(*int32)(unsafe.Add(b, uint32(ab+aw<<2)))
	eG = l
	eH = oC + ck<<6 + l<<1
cX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eG <= z) {
		ck = ck + 1
		goto cR
	}
	oD = int32(*(*uint16)(unsafe.Add(b, uint32(eH))))
	if oD == 0 {
		eG = eG + 1
		eH = eH + 2
		goto cX
	}
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = aw
	ac = aw
	goto L
N:
	if aa <= B {
		goto O
	}
	ay = aa
cY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ay < B {
		goto O
	}
	cm = A
cZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cm <= ac {
		goto c0
	}
	ay = ay - 1
	goto cY
M:
	B = bg
	goto N
cW:
	oE = *(*int32)(unsafe.Add(b, uint32(ab+cl<<2)))
	eI = l
	eJ = oE + ax<<6 + l<<1
c1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eI <= z) {
		cl = cl + 1
		goto cV
	}
	oF = int32(*(*uint16)(unsafe.Add(b, uint32(eJ))))
	if oF == 0 {
		eI = eI + 1
		eJ = eJ + 2
		goto c1
	}
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = ax
	B = ax
	goto N
P:
	if z <= l {
		goto Q
	}
	az = l
c2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if z < az {
		goto Q
	}
	cn = A
c3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cn <= ac {
		goto c4
	}
	az = az + 1
	goto c2
O:
	bi = aa
	goto P
c0:
	oG = *(*int32)(unsafe.Add(b, uint32(ab+cm<<2)))
	eK = l
	eL = oG + ay<<6 + l<<1
c5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eK <= z) {
		cm = cm + 1
		goto cZ
	}
	oH = int32(*(*uint16)(unsafe.Add(b, uint32(eL))))
	if oH == 0 {
		eK = eK + 1
		eL = eL + 2
		goto c5
	}
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = ay
	bi = ay
	goto P
R:
	if z <= aA {
		goto S
	}
	aB = z
c6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aB < aA {
		goto S
	}
	co = A
c7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if co <= ac {
		goto c8
	}
	aB = aB - 1
	goto c6
Q:
	aA = l
	goto R
c4:
	oI = *(*int32)(unsafe.Add(b, uint32(ab+cn<<2)))
	eM = B
	eN = oI + B<<6 + az<<1
c9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eM <= bi) {
		cn = cn + 1
		goto c3
	}
	oJ = int32(*(*uint16)(unsafe.Add(b, uint32(eN))))
	if oJ == 0 {
		eM = eM + 1
		eN = eN - -64
		goto c9
	}
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = az
	aA = az
	goto R
T:
	i6 = (bi - B) * 12
	i7 = (ac - A) << 4
	i8 = (eQ - aA) << 3
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = i6*i6 + i7*i7 + i8*i8
	eR = 0
	cp = A
da:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cp <= ac {
		goto db
	}
	*(*int32)(unsafe.Add(b, uint32(d)+28)) = eR
	goto cM
S:
	eQ = z
	goto T
c8:
	oK = *(*int32)(unsafe.Add(b, uint32(ab+co<<2)))
	eO = B
	eP = oK + B<<6 + aB<<1
dc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eO <= bi) {
		co = co + 1
		goto c7
	}
	oL = int32(*(*uint16)(unsafe.Add(b, uint32(eP))))
	if oL == 0 {
		eO = eO + 1
		eP = eP - -64
		goto dc
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = aB
	eQ = aB
	goto T
dd:
	eR = eS
	cp = cp + 1
	goto da
db:
	eS = eR
	cq = B
de:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bi < cq {
		goto dd
	}
	oM = *(*int32)(unsafe.Add(b, uint32(ab+cp<<2)))
	eT = oM + cq<<6 + aA<<1
	eU = eS
	eV = aA
df:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eV <= eQ) {
		eS = eU
		cq = cq + 1
		goto de
	}
	oN = int32(*(*uint16)(unsafe.Add(b, uint32(eT))))
	eT = eT + 2
	eU = eU + base.B2i32(oN != 0)
	eV = eV + 1
	goto df
dg:
	K = K + 1
	goto bK
U:
	if bk <= D {
		goto V
	}
	aD = bk
dh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aD < D {
		goto V
	}
	cs = bj
di:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cs <= ad {
		goto dj
	}
	aD = aD - 1
	goto dh
I:
	D = eW
	goto U
cP:
	oO = *(*int32)(unsafe.Add(b, uint32(ae+aC<<2)))
	eX = n
	eY = oO + cr<<6 + n<<1
dk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eX <= C) {
		cr = cr + 1
		goto cO
	}
	oP = int32(*(*uint16)(unsafe.Add(b, uint32(eY))))
	if oP == 0 {
		eX = eX + 1
		eY = eY + 2
		goto dk
	}
	*(*int32)(unsafe.Add(b, uint32(h))) = aC
	D = aC
	goto U
W:
	if ad <= bj {
		goto X
	}
	aE = bj
dl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ad < aE {
		goto X
	}
	ct = D
dm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ct <= af {
		goto dn
	}
	aE = aE + 1
	goto dl
V:
	af = bk
	goto W
dj:
	oQ = *(*int32)(unsafe.Add(b, uint32(ae+aD<<2)))
	eZ = n
	e0 = oQ + cs<<6 + n<<1
do:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(eZ <= C) {
		cs = cs + 1
		goto di
	}
	oR = int32(*(*uint16)(unsafe.Add(b, uint32(e0))))
	if oR == 0 {
		eZ = eZ + 1
		e0 = e0 + 2
		goto do
	}
	*(*int32)(unsafe.Add(b, uint32(h)+4)) = aD
	af = aD
	goto W
Y:
	if ad <= E {
		goto Z
	}
	aF = ad
dp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aF < E {
		goto Z
	}
	cu = D
dq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cu <= af {
		goto dr
	}
	aF = aF - 1
	goto dp
X:
	E = bj
	goto Y
dn:
	oS = *(*int32)(unsafe.Add(b, uint32(ae+ct<<2)))
	e1 = n
	e2 = oS + aE<<6 + n<<1
ds:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e1 <= C) {
		ct = ct + 1
		goto dm
	}
	oT = int32(*(*uint16)(unsafe.Add(b, uint32(e2))))
	if oT == 0 {
		e1 = e1 + 1
		e2 = e2 + 2
		goto ds
	}
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = aE
	E = aE
	goto Y
aa:
	if C <= n {
		goto ab
	}
	aG = n
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if C < aG {
		goto ab
	}
	cv = D
du:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cv <= af {
		goto dv
	}
	aG = aG + 1
	goto dt
Z:
	bl = ad
	goto aa
dr:
	oU = *(*int32)(unsafe.Add(b, uint32(ae+cu<<2)))
	e3 = n
	e4 = oU + aF<<6 + n<<1
dw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e3 <= C) {
		cu = cu + 1
		goto dq
	}
	oV = int32(*(*uint16)(unsafe.Add(b, uint32(e4))))
	if oV == 0 {
		e3 = e3 + 1
		e4 = e4 + 2
		goto dw
	}
	*(*int32)(unsafe.Add(b, uint32(h)+12)) = aF
	bl = aF
	goto aa
ac:
	if C <= aH {
		goto ad
	}
	aI = C
dx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aI < aH {
		goto ad
	}
	cw = D
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cw <= af {
		goto dz
	}
	aI = aI - 1
	goto dx
ab:
	aH = n
	goto ac
dv:
	oW = *(*int32)(unsafe.Add(b, uint32(ae+cv<<2)))
	e5 = E
	e6 = oW + E<<6 + aG<<1
dA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e5 <= bl) {
		cv = cv + 1
		goto du
	}
	oX = int32(*(*uint16)(unsafe.Add(b, uint32(e6))))
	if oX == 0 {
		e5 = e5 + 1
		e6 = e6 - -64
		goto dA
	}
	*(*int32)(unsafe.Add(b, uint32(h)+16)) = aG
	aH = aG
	goto ac
ae:
	i9 = (bl - E) * 12
	ja = (af - D) << 4
	jb = (e9 - aH) << 3
	*(*int32)(unsafe.Add(b, uint32(h)+24)) = i9*i9 + ja*ja + jb*jb
	fa = 0
	cx = D
dB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cx <= af {
		goto dC
	}
	*(*int32)(unsafe.Add(b, uint32(h)+28)) = fa
	goto dg
ad:
	e9 = C
	goto ae
dz:
	oY = *(*int32)(unsafe.Add(b, uint32(ae+cw<<2)))
	e7 = E
	e8 = oY + E<<6 + aI<<1
dD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(e7 <= bl) {
		cw = cw + 1
		goto dy
	}
	oZ = int32(*(*uint16)(unsafe.Add(b, uint32(e8))))
	if oZ == 0 {
		e7 = e7 + 1
		e8 = e8 - -64
		goto dD
	}
	*(*int32)(unsafe.Add(b, uint32(h)+20)) = aI
	e9 = aI
	goto ae
dE:
	fa = fb
	cx = cx + 1
	goto dB
dC:
	fb = fa
	cy = E
dF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bl < cy {
		goto dE
	}
	o0 = *(*int32)(unsafe.Add(b, uint32(ae+cx<<2)))
	fc = o0 + cy<<6 + aH<<1
	fd = fb
	fe = aH
dG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(fe <= e9) {
		fb = fd
		cy = cy + 1
		goto dF
	}
	o1 = int32(*(*uint16)(unsafe.Add(b, uint32(fc))))
	fc = fc + 2
	fd = fd + base.B2i32(o1 != 0)
	fe = fe + 1
	goto dG
bA:
	o2 = *(*int32)(unsafe.Add(b, uint32(bm+cz)))
	base.MemoryFill(m, o2, int32(0), int32(4096))
	cz = cz + 4
	goto bz
t:
	if 0 <= U {
		goto dH
	}
dI:
	lj = 1
	if l3 != 0 {
		a4 = lj
		v = f
		goto c
	}
	m.StepsLeft = a - 1
	Fn14721(m, l0)
	b = m.M
	a = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	a4 = lj
	v = f
	goto c
bB:
	cA = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if cA == 0 {
		al = f
		goto e
	}
	jc = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	jd = 0
	if jd < jc {
		goto dJ
	}
	je = jd
dK:
	ff = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	jf = ff - 1
	cB = 0
dL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cB == je {
		goto t
	}
	jg = cB << 2
	o3 = *(*int32)(unsafe.Add(b, uint32(c)))
	jh = *(*int32)(unsafe.Add(b, uint32(jg+o3)))
	o4 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[34])))
	ji = *(*int32)(unsafe.Add(b, uint32(o4+jg)))
	o5 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	if o5 != 0 {
		goto dM
	}
	o7 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	jj = jh
	jk = ji
	fg = 1
	fh = 3
	jl = o7
dN:
	F = 0
	p = jl
	cC = jj
	fi = ff
	fj = jk
	fk = F
	fl = F
	fm = F
	cD = F
	fn = F
	cE = F
	fo = F
	fp = F
	cF = F
dO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if 0 < fi {
		goto dP
	}
	*(*uint16)(unsafe.Add(b, uint32(p)+4)) = uint16(cD)
	*(*uint16)(unsafe.Add(b, uint32(p)+2)) = uint16(cF)
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(cE)
	cB = cB + 1
	goto dL
dJ:
	je = jc
	goto dK
dM:
	o6 = *(*int32)(unsafe.Add(b, uint32(f)+4))
	jj = jh + jf
	jk = ji + jf*12
	fg = -1
	fh = -3
	jl = o6 + ff*6 + 6
	goto dN
dP:
	jm = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	jn = 0
	cG = *(*int32)(unsafe.Add(b, uint32(fj)))
	if base.B2i32(jm < jn)|base.B2i32(jm != cG) == jn {
		goto dQ
	}
	jo = 255
	cH = p + fh<<1
	o9 = int32(*(*int16)(unsafe.Add(b, uint32(cH))))
	pa = *(*int32)(unsafe.Add(b, uint32(cA+(fn+o9+8)>>4<<2)))
	jp = pa + int32(uint32(cG)>>16)&jo
	jq = 0
	if jq < jp {
		goto dR
	}
	fq = jq
dS:
	if 255 <= fq {
		goto dT
	}
	fr = fq
dU:
	fs = int32(uint32(fr) >> 3)
	ft = 2
	pb = *(*int32)(unsafe.Add(b, uint32(bm+fs<<(uint(ft)%32))))
	jr = 255
	pc = int32(*(*int16)(unsafe.Add(b, uint32(cH+ft))))
	js = 8
	pd = *(*int32)(unsafe.Add(b, uint32(cA+(fo+pc+js)>>4<<(uint(ft)%32))))
	jt = pd + int32(uint32(cG)>>(uint(js)%32))&jr
	ju = 0
	if ju < jt {
		goto dV
	}
	fu = ju
dW:
	if 255 <= fu {
		goto dX
	}
	fv = fu
dY:
	jv = 2
	fw = int32(uint32(fv) >> (uint(jv) % 32))
	jw = 255
	jx = 4
	pe = int32(*(*int16)(unsafe.Add(b, uint32(cH+jx))))
	pf = *(*int32)(unsafe.Add(b, uint32(cA+(fl+pe+8)>>(uint(jx)%32)<<(uint(jv)%32))))
	jy = pf + cG&jw
	jz = 0
	if jz < jy {
		goto dZ
	}
	fx = jz
d0:
	if 255 <= fx {
		goto d1
	}
	fy = fx
d2:
	fz = int32(uint32(fy) >> 3)
	jA = pb + fw<<6 + fz<<1
	jB = int32(*(*uint16)(unsafe.Add(b, uint32(jA))))
	if jB != 0 {
		goto d3
	}
	jC = 0
	pg = m.G0
	q = pg - 1408
	m.G0 = q
	jD = 3
	jE = fz << (uint(jD) % 32)
	fA = -32
	jF = 4
	aJ = jE&fA | jF
	jG = 28
	bn = jE | jG
	fB = 1
	jH = 2
	jI = fw << (uint(jH) % 32)
	aK = jI&fA | jH
	bo = jI | 30
	jJ = fs << (uint(jD) % 32)
	aL = jJ&fA | jF
	bp = jJ | jG
	ph = *(*int32)(unsafe.Add(b, uint32(f)))
	jK = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if jC < jK {
		goto d4
	}
	fC = jC
d5:
	jL = c + 2064
	bq = jL
	fD = fC
	cI = 2147483647
	fE = q + 384
d6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if fD != 0 {
		goto d7
	}
	j1 = 0
	cJ = j1
	fJ = q + 384
	aP = j1
d8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cJ == fC {
		goto d9
	}
	pi = *(*int32)(unsafe.Add(b, uint32(fJ)))
	if pi <= cI {
		goto ea
	}
	j2 = aP
eb:
	cJ = cJ + 1
	fJ = fJ + 4
	aP = j2
	goto d8
af:
	p = kj
	cC = cC + fg
	fi = fi - 1
	fj = fj + fg<<2
	fk = ki
	fl = kk
	fm = kl
	cD = km
	fn = kn
	cE = ko
	fo = kp
	fp = kq
	cF = kr
	goto dO
dQ:
	o8 = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*uint8)(unsafe.Add(b, uint32(cC))) = uint8(o8)
	*(*int64)(unsafe.Add(b, uint32(p))) = 0
	ki = fk
	kj = p + fh<<1
	kk = fl
	kl = fm
	km = cD
	kn = fn
	ko = cE
	kp = fo
	kq = fp
	kr = cF
	goto af
dR:
	fq = jp
	goto dS
dT:
	fr = jo
	goto dU
dV:
	fu = jt
	goto dW
dX:
	fv = jr
	goto dY
dZ:
	fx = jy
	goto d0
d1:
	fy = jw
	goto d2
d3:
	kg = jB
ec:
	kh = kg&65535 - 1
	*(*uint8)(unsafe.Add(b, uint32(cC))) = uint8(kh)
	gg = kh << 2
	pr = *(*int32)(unsafe.Add(b, uint32(c+16+gg)))
	ps = *(*int32)(unsafe.Add(b, uint32(gg+(c+1040))))
	pt = *(*int32)(unsafe.Add(b, uint32(gg+(c+2064))))
	cQ = fy - pt
	gh = 3
	pu = cQ*gh + cD
	*(*uint16)(unsafe.Add(b, uint32(p)+4)) = uint16(pu)
	cR = fv - ps
	pv = cR*gh + cF
	*(*uint16)(unsafe.Add(b, uint32(p)+2)) = uint16(pv)
	cS = fr - pr
	pw = cS*gh + cE
	*(*uint16)(unsafe.Add(b, uint32(p))) = uint16(pw)
	gi = 7
	gj = 5
	ki = cQ
	kj = cH
	kk = cQ * gi
	kl = cS
	km = cQ*gj + fk
	kn = cS * gi
	ko = cS*gj + fm
	kp = cR * gi
	kq = cR
	kr = cR*gj + fp
	goto af
ed:
	pq = int32(*(*uint16)(unsafe.Add(b, uint32(jA))))
	kg = pq
	goto ec
d4:
	fC = jK
	goto d5
d9:
	fK = 127
	fL = q + 384
ee:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if fK < 0 {
		goto ef
	}
	*(*int32)(unsafe.Add(b, uint32(fL))) = 2147483647
	fK = fK - 1
	fL = fL + 4
	goto ee
d7:
	aM = *(*int32)(unsafe.Add(b, uint32(bq-2048)))
	if aM < aL {
		goto eg
	}
	if bp < aM {
		goto eh
	}
	if (aL+bp)>>(uint(fB)%32) < aM {
		goto ei
	}
	jO = bp
ej:
	fF = jO
	br = 0
ag:
	jP = (aM - fF) << 1
	aN = *(*int32)(unsafe.Add(b, uint32(bq-1024)))
	if aN < aK {
		goto ek
	}
	if bo < aN {
		goto el
	}
	if (aK+bo)>>(uint(fB)%32) < aN {
		goto em
	}
	jS = bo
en:
	bs = br
	fG = jS
ah:
	jT = (aN - fG) * 3
	aO = *(*int32)(unsafe.Add(b, uint32(bq)))
	if aO < aJ {
		goto eo
	}
	if bn < aO {
		goto ep
	}
	if (aJ+bn)>>(uint(fB)%32) < aO {
		goto eq
	}
	jW = bn
er:
	fH = bs
	fI = jW
ai:
	*(*int32)(unsafe.Add(b, uint32(fE))) = fH
	jX = aO - fI
	jY = jT*jT + jP*jP + jX*jX
	if jY < cI {
		goto es
	}
	jZ = cI
et:
	j0 = 4
	bq = bq + j0
	fD = fD - 1
	cI = jZ
	fE = fE + j0
	goto d6
eg:
	jM = (aM - aL) << 1
	fF = bp
	br = jM * jM
	goto ag
eh:
	jN = (aM - bp) << 1
	fF = aL
	br = jN * jN
	goto ag
ei:
	jO = aL
	goto ej
ek:
	jQ = (aN - aK) * 3
	bs = br + jQ*jQ
	fG = bo
	goto ah
el:
	jR = (aN - bo) * 3
	bs = br + jR*jR
	fG = aK
	goto ah
em:
	jS = aK
	goto en
eo:
	jU = aO - aJ
	fH = bs + jU*jU
	fI = bn
	goto ai
ep:
	jV = aO - bn
	fH = bs + jV*jV
	fI = aJ
	goto ai
eq:
	jW = aJ
	goto er
es:
	jZ = jY
	goto et
ea:
	*(*uint8)(unsafe.Add(b, uint32(q+128+aP))) = uint8(cJ)
	j2 = aP + 1
	goto eb
ef:
	j3 = 0
	if j3 < aP {
		goto eu
	}
	j4 = j3
ev:
	cK = 0
ew:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if j4 != cK {
		goto ex
	}
	ke = q
	cN = 0
ey:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cN != 4 {
		goto ez
	}
	m.G0 = q + 1408
	goto ed
eu:
	j4 = aP
	goto ev
ex:
	j5 = 3
	j6 = int32(*(*uint8)(unsafe.Add(b, uint32(q+128+cK))))
	fM = j6 << 2
	pj = *(*int32)(unsafe.Add(b, uint32(c+1040+fM)))
	j7 = aK - pj
	j8 = j7 * j5
	pk = *(*int32)(unsafe.Add(b, uint32(fM+(c+16))))
	j9 = aL - pk
	ka = j9 << 1
	pl = *(*int32)(unsafe.Add(b, uint32(fM+jL)))
	fN = aJ - pl
	fO = q + 384
	fP = q
	fR = j8*j8 + ka*ka + fN*fN
	fT = j5
	fV = j9<<6 + 256
	kb = fO
	kc = fP
	fQ = fR
	fS = fT
	fU = fV
eA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= fS) {
		cK = cK + 1
		goto ew
	}
	fX = kb
	fZ = 7
	f1 = kc
	f3 = fQ
	f5 = j7*72 + 144
	fW = fX
	fY = fZ
	f0 = f1
	f2 = f3
	f4 = f5
eB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= fY) {
		fO = fW
		fP = f0
		fR = fQ + fU
		fT = fS - 1
		fV = fU + 512
		kb = fO
		kc = fP
		fQ = fR
		fS = fT
		fU = fV
		goto eA
	}
	f6 = f2
	f7 = fW
	f9 = fN<<4 - -64
	ga = f0
	gc = 3
	cL = f6
	bt = f7
	f8 = f9
	cM = ga
	gb = gc
eC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= gb) {
		fX = bt
		fZ = fY - 1
		f1 = cM
		f3 = f2 + f4
		f5 = f4 + 288
		fW = fX
		fY = fZ
		f0 = f1
		f2 = f3
		f4 = f5
		goto eB
	}
	pm = *(*int32)(unsafe.Add(b, uint32(bt)))
	if cL < pm {
		goto eD
	}
eE:
	kd = 1
	f6 = cL + f8
	f7 = bt + 4
	f9 = f8 + 128
	ga = cM + kd
	gc = gb - kd
	cL = f6
	bt = f7
	f8 = f9
	cM = ga
	gb = gc
	goto eC
eD:
	*(*uint8)(unsafe.Add(b, uint32(cM))) = uint8(j6)
	*(*int32)(unsafe.Add(b, uint32(bt))) = cL
	goto eE
ez:
	gd = ke
	ge = 0
	gf = fw<<6&-512 + fz<<1&-8
eF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if ge == 8 {
		ke = gd
		cN = cN + 1
		goto ey
	}
	pn = *(*int32)(unsafe.Add(b, uint32(ph+fs&1073741820<<2+cN<<2)))
	cO = 0
	cP = gd
eG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cO == 8 {
		gd = cP
		ge = ge + 1
		gf = gf - -64
		goto eF
	}
	po = int32(*(*uint8)(unsafe.Add(b, uint32(cP))))
	kf = 1
	pp = po + kf
	*(*uint16)(unsafe.Add(b, uint32(cO+(pn+gf)))) = uint16(pp)
	cO = cO + 2
	cP = cP + kf
	goto eG
bC:
	ku = ks
	goto bD
bG:
	kw = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30])))
	kx = 0
	cU = *(*int32)(unsafe.Add(b, uint32(gm)))
	if base.B2i32(kw < kx)|base.B2i32(kw != cU) == kx {
		goto eH
	}
	ky = 31
	gn = int32(uint32(cU)>>19) & ky
	pD = *(*int32)(unsafe.Add(b, uint32(bm+gn<<2)))
	gp = int32(uint32(cU)>>10) & 63
	gq = int32(uint32(cU)>>3) & ky
	kz = pD + gp<<6 + gq<<1
	kA = int32(*(*uint16)(unsafe.Add(b, uint32(kz))))
	if kA != 0 {
		goto eI
	}
	kB = 0
	pE = m.G0
	r = pE - 1408
	m.G0 = r
	kC = 3
	kD = gq << (uint(kC) % 32)
	gr = -32
	kE = 4
	aQ = kD&gr | kE
	kF = 28
	bu = kD | kF
	gs = 1
	kG = 2
	kH = gp << (uint(kG) % 32)
	aR = kH&gr | kG
	bv = kH | 30
	kI = gn << (uint(kC) % 32)
	aS = kI&gr | kE
	bw = kI | kF
	pF = *(*int32)(unsafe.Add(b, uint32(f)))
	kJ = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if kB < kJ {
		goto eJ
	}
	gt = kB
eK:
	kK = c + 2064
	bx = kK
	gu = gt
	cV = 2147483647
	gv = r + 384
eL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if gu != 0 {
		goto eM
	}
	k0 = 0
	cW = k0
	gA = r + 384
	aW = k0
eN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cW == gt {
		goto eO
	}
	pG = *(*int32)(unsafe.Add(b, uint32(gA)))
	if pG <= cV {
		goto eP
	}
	k1 = aW
eQ:
	cW = cW + 1
	gA = gA + 4
	aW = k1
	goto eN
aj:
	*(*uint8)(unsafe.Add(b, uint32(gl))) = uint8(lg)
	lh = 1
	gk = gk - lh
	gl = gl + lh
	gm = gm + 4
	goto bF
eH:
	pC = *(*int32)(unsafe.Add(b, uint32(c)+12))
	lg = pC
	goto aj
eI:
	lf = kA
eR:
	lg = lf - 1
	goto aj
eS:
	pO = int32(*(*uint8)(unsafe.Add(b, uint32(kz))))
	lf = pO
	goto eR
eJ:
	gt = kJ
	goto eK
eO:
	gB = 127
	gC = r + 384
eT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if gB < 0 {
		goto eU
	}
	*(*int32)(unsafe.Add(b, uint32(gC))) = 2147483647
	gB = gB - 1
	gC = gC + 4
	goto eT
eM:
	aT = *(*int32)(unsafe.Add(b, uint32(bx-2048)))
	if aT < aS {
		goto eV
	}
	if bw < aT {
		goto eW
	}
	if (aS+bw)>>(uint(gs)%32) < aT {
		goto eX
	}
	kN = bw
eY:
	gw = kN
	by = 0
ak:
	kO = (aT - gw) << 1
	aU = *(*int32)(unsafe.Add(b, uint32(bx-1024)))
	if aU < aR {
		goto eZ
	}
	if bv < aU {
		goto e0
	}
	if (aR+bv)>>(uint(gs)%32) < aU {
		goto e1
	}
	kR = bv
e2:
	bz = by
	gx = kR
al:
	kS = (aU - gx) * 3
	aV = *(*int32)(unsafe.Add(b, uint32(bx)))
	if aV < aQ {
		goto e3
	}
	if bu < aV {
		goto e4
	}
	if (aQ+bu)>>(uint(gs)%32) < aV {
		goto e5
	}
	kV = bu
e6:
	gy = bz
	gz = kV
am:
	*(*int32)(unsafe.Add(b, uint32(gv))) = gy
	kW = aV - gz
	kX = kS*kS + kO*kO + kW*kW
	if kX < cV {
		goto e7
	}
	kY = cV
e8:
	kZ = 4
	bx = bx + kZ
	gu = gu - 1
	cV = kY
	gv = gv + kZ
	goto eL
eV:
	kL = (aT - aS) << 1
	gw = bw
	by = kL * kL
	goto ak
eW:
	kM = (aT - bw) << 1
	gw = aS
	by = kM * kM
	goto ak
eX:
	kN = aS
	goto eY
eZ:
	kP = (aU - aR) * 3
	bz = by + kP*kP
	gx = bv
	goto al
e0:
	kQ = (aU - bv) * 3
	bz = by + kQ*kQ
	gx = aR
	goto al
e1:
	kR = aR
	goto e2
e3:
	kT = aV - aQ
	gy = bz + kT*kT
	gz = bu
	goto am
e4:
	kU = aV - bu
	gy = bz + kU*kU
	gz = aQ
	goto am
e5:
	kV = aQ
	goto e6
e7:
	kY = kX
	goto e8
eP:
	*(*uint8)(unsafe.Add(b, uint32(r+128+aW))) = uint8(cW)
	k1 = aW + 1
	goto eQ
eU:
	k2 = 0
	if k2 < aW {
		goto e9
	}
	k3 = k2
fa:
	cX = 0
fb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k3 != cX {
		goto fc
	}
	ld = r
	c0 = 0
fd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c0 != 4 {
		goto fe
	}
	m.G0 = r + 1408
	goto eS
e9:
	k3 = aW
	goto fa
fc:
	k4 = 3
	k5 = int32(*(*uint8)(unsafe.Add(b, uint32(r+128+cX))))
	gD = k5 << 2
	pH = *(*int32)(unsafe.Add(b, uint32(c+1040+gD)))
	k6 = aR - pH
	k7 = k6 * k4
	pI = *(*int32)(unsafe.Add(b, uint32(gD+(c+16))))
	k8 = aS - pI
	k9 = k8 << 1
	pJ = *(*int32)(unsafe.Add(b, uint32(gD+kK)))
	gE = aQ - pJ
	gF = r + 384
	gG = r
	gI = k7*k7 + k9*k9 + gE*gE
	gK = k4
	gM = k8<<6 + 256
	la = gF
	lb = gG
	gH = gI
	gJ = gK
	gL = gM
ff:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= gJ) {
		cX = cX + 1
		goto fb
	}
	gO = la
	gQ = 7
	gS = lb
	gU = gH
	gW = k6*72 + 144
	gN = gO
	gP = gQ
	gR = gS
	gT = gU
	gV = gW
fg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= gP) {
		gF = gN
		gG = gR
		gI = gH + gL
		gK = gJ - 1
		gM = gL + 512
		la = gF
		lb = gG
		gH = gI
		gJ = gK
		gL = gM
		goto ff
	}
	gX = gT
	gY = gN
	g0 = gE<<4 - -64
	g1 = gR
	g3 = 3
	cY = gX
	bA = gY
	gZ = g0
	cZ = g1
	g2 = g3
fh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !(0 <= g2) {
		gO = bA
		gQ = gP - 1
		gS = cZ
		gU = gT + gV
		gW = gV + 288
		gN = gO
		gP = gQ
		gR = gS
		gT = gU
		gV = gW
		goto fg
	}
	pK = *(*int32)(unsafe.Add(b, uint32(bA)))
	if cY < pK {
		goto fi
	}
fj:
	lc = 1
	gX = cY + gZ
	gY = bA + 4
	g0 = gZ + 128
	g1 = cZ + lc
	g3 = g2 - lc
	cY = gX
	bA = gY
	gZ = g0
	cZ = g1
	g2 = g3
	goto fh
fi:
	*(*uint8)(unsafe.Add(b, uint32(cZ))) = uint8(k5)
	*(*int32)(unsafe.Add(b, uint32(bA))) = cY
	goto fj
fe:
	g4 = ld
	g5 = 0
	g6 = gp<<6&-512 + gq<<1&-8
fk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if g5 == 8 {
		ld = g4
		c0 = c0 + 1
		goto fd
	}
	pL = *(*int32)(unsafe.Add(b, uint32(pF+gn&1073741820<<2+c0<<2)))
	c1 = 0
	c2 = g4
fl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c1 == 8 {
		g4 = c2
		g5 = g5 + 1
		g6 = g6 - -64
		goto fk
	}
	pM = int32(*(*uint8)(unsafe.Add(b, uint32(c2))))
	le = 1
	pN = pM + le
	*(*uint16)(unsafe.Add(b, uint32(c1+(pL+g6)))) = uint16(pN)
	c1 = c1 + 2
	c2 = c2 + le
	goto fl
dH:
	li = *(*int32)(unsafe.Add(b, uint32(c)+12))
	*(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[30]))) = li
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = li + 1
	goto dI
aA:
	g7 = lk
	goto aB
b:
	m.G0 = o + 1072
	if i == 0 {
		goto f
	}
	if U < 0 {
		goto an
	}
	dA = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[30])))
	m2 = 0
	a3 = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if base.B2i32(dA < m2)|base.B2i32(a3 <= dA) == m2 {
		goto fm
	}
	if a3 <= 255 {
		goto fn
	}
fo:
	m.StepsLeft = a - 1
	Fn14477(m, i)
	b = m.M
	a = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	goto f
aC:
	*(*int32)(unsafe.Add(b, uint32(o))) = 256
	m.StepsLeft = a - 1
	Fn14472(m, 9040625, o)
	b = m.M
	a = m.StepsLeft
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	i = J
	goto b
aD:
	c3 = 3
	goto aE
aG:
	p4 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[34])))
	p5 = *(*int32)(unsafe.Add(b, uint32(p4+c4<<2)))
	g8 = 0
	g9 = p5
	ag = ll
fp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p6 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if !(g8 < p6) {
		ll = ag
		c4 = c4 + 1
		goto aF
	}
	L = *(*int32)(unsafe.Add(b, uint32(g9)))
	p7 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[29])))
	if p7 != 0 {
		goto fq
	}
	p8 = *(*int32)(unsafe.Add(b, uint32(l0+6200+L<<2)))
	lm = p8
fr:
	*(*uint8)(unsafe.Add(b, uint32(ag))) = uint8(lm)
	p9 = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[29])))
	if p9 != 0 {
		goto fs
	}
	qa = *(*int32)(unsafe.Add(b, uint32(l0+16+L<<2)))
	ln = qa
ft:
	*(*uint8)(unsafe.Add(b, uint32(ag+1))) = uint8(ln)
	qb = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[29])))
	if qb != 0 {
		goto fu
	}
	qc = *(*int32)(unsafe.Add(b, uint32(l0+2064+L<<2)))
	lo = qc
fv:
	*(*uint8)(unsafe.Add(b, uint32(ag+2))) = uint8(lo)
	qd = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[29])))
	if qd != 0 {
		goto fw
	}
	qe = *(*int32)(unsafe.Add(b, uint32(l0+1040+L<<2)))
	lp = qe
fx:
	*(*uint8)(unsafe.Add(b, uint32(ag+3))) = uint8(lp)
	lq = 4
	g8 = g8 + 1
	g9 = g9 + lq
	ag = ag + lq
	goto fp
fq:
	lm = int32(uint32(L)>>24) & 127
	goto fr
fs:
	ln = int32(uint32(L) >> 16)
	goto ft
fu:
	lo = L
	goto fv
fw:
	lp = int32(uint32(L) >> 8)
	goto fx
ao:
	m.StepsLeft = a - 1
	Fn4982(m, bB)
	b = m.M
	a = m.StepsLeft
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	if e == 0 {
		i = hZ
		goto b
	}
	m.StepsLeft = a - 1
	Fn4982(m, e)
	b = m.M
	a = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	i = hZ
	goto b
n:
	hZ = 0
	goto ao
aI:
	c6 = he + e
	c7 = base.I32_div_u_s(hb, j)
	*(*int32)(unsafe.Add(b, uint32(c6+1048))) = c7
	*(*int32)(unsafe.Add(b, uint32(c6+1052))) = c7
	*(*int32)(unsafe.Add(b, uint32(c6+1044))) = c7
	*(*int32)(unsafe.Add(b, uint32(c6+1040))) = c7
	ls = hd + e
	*(*int32)(unsafe.Add(b, uint32(ls)+uint32(_consts[37]))) = 0
	*(*int32)(unsafe.Add(b, uint32(ls)+uint32(_consts[38]))) = qi
	hb = hb + 4096
	hc = hc - 1
	hd = hd + 4
	he = he + 20
	goto aH
aK:
	*(*int32)(unsafe.Add(b, uint32(hg))) = (262144 - c8*hh) & 523264
	hg = hg + 4
	c8 = c8 + 1
	hh = hh + 256
	goto aJ
aL:
	lv = 1948
	goto aM
aN:
	lw = 1
	goto aO
aP:
	ly = c9
	goto aQ
aR:
	qp = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+1)))
	dc = 4
	dd = qp << (uint(dc) % 32)
	qq = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+3)))
	de = qq << (uint(dc) % 32)
	qr = int32(*(*uint8)(unsafe.Add(b, uint32(ah)+2)))
	df = qr << (uint(dc) % 32)
	qs = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	dg = qs << (uint(dc) % 32)
	nm = float64(2.147483647e+09)
	hm = 0
	ai = hm
	bC = lr
	aX = e + 1052
	hn = hm
	bD = hm
	h8 = nm
	h9 = nm
fy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ho = *(*int32)(unsafe.Add(b, uint32(e)+12))
	if bD < ho {
		goto fz
	}
	lO = hn << 2
	lP = e + 7184 + lO
	qx = *(*int32)(unsafe.Add(b, uint32(lP)))
	*(*int32)(unsafe.Add(b, uint32(lP))) = qx - -64
	lQ = lO + lr
	qy = *(*int32)(unsafe.Add(b, uint32(lQ)))
	*(*int32)(unsafe.Add(b, uint32(lQ))) = qy - 65536
	O = G + ai*20
	lR = *(*int32)(unsafe.Add(b, uint32(O)))
	di = -1024
	qz = base.I32_div_s((lR-dg)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O))) = qz + lR
	lS = *(*int32)(unsafe.Add(b, uint32(O)+4))
	qA = base.I32_div_s((lS-df)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O)+4)) = qA + lS
	lT = *(*int32)(unsafe.Add(b, uint32(O)+8))
	qB = base.I32_div_s((lT-de)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O)+8)) = qB + lT
	lU = *(*int32)(unsafe.Add(b, uint32(O)+12))
	qC = base.I32_div_s((lU-dd)*N, di)
	*(*int32)(unsafe.Add(b, uint32(O)+12)) = qC + lU
	if da == 0 {
		goto ap
	}
	lV = ai + da
	if lV < ho {
		goto fA
	}
	hq = ho
fB:
	lW = ai - da
	if lW < 0 {
		goto fC
	}
	hr = lW
fD:
	lX = ai
	lY = hf
	lZ = ai + 1
fE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dj = lX - 1
	l4 = lY
	aY = lZ
fF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if base.B2i32(dj <= hr)&base.B2i32(hq <= aY) != 0 {
		goto ap
	}
	hs = l4 + 4
	P = *(*int32)(unsafe.Add(b, uint32(hs)))
	if aY < hq {
		goto fG
	}
	ht = aY
fH:
	if dj <= hr {
		l4 = hs
		aY = ht
		goto fF
	}
	R = G + dj*20
	l9 = *(*int32)(unsafe.Add(b, uint32(R)))
	dl = -262144
	qH = base.I32_div_s((l9-dg)*P, dl)
	*(*int32)(unsafe.Add(b, uint32(R))) = qH + l9
	ma = *(*int32)(unsafe.Add(b, uint32(R)+4))
	qI = base.I32_div_s((ma-df)*P, dl)
	*(*int32)(unsafe.Add(b, uint32(R)+4)) = qI + ma
	mb = *(*int32)(unsafe.Add(b, uint32(R)+8))
	qJ = base.I32_div_s((mb-de)*P, dl)
	*(*int32)(unsafe.Add(b, uint32(R)+8)) = qJ + mb
	mc = *(*int32)(unsafe.Add(b, uint32(R)+12))
	qK = base.I32_div_s(P*(mc-dd), dl)
	*(*int32)(unsafe.Add(b, uint32(R)+12)) = qK + mc
	lX = dj
	lY = hs
	lZ = ht
	goto fE
fz:
	qt = *(*int32)(unsafe.Add(b, uint32(aX-4)))
	qu = *(*int32)(unsafe.Add(b, uint32(aX-8)))
	qv = *(*int32)(unsafe.Add(b, uint32(aX-12)))
	qw = *(*int32)(unsafe.Add(b, uint32(aX)))
	lz = bC + 1024
	hp = *(*int32)(unsafe.Add(b, uint32(lz)))
	*(*int32)(unsafe.Add(b, uint32(lz))) = hp - hp>>10
	lA = *(*int32)(unsafe.Add(b, uint32(bC)))
	*(*int32)(unsafe.Add(b, uint32(bC))) = lA + hp&-1024
	lB = qu - df
	dh = 31
	lC = lB >> (uint(dh) % 32)
	lD = qv - dg
	lE = lD >> (uint(dh) % 32)
	lF = qt - de
	lG = lF >> (uint(dh) % 32)
	lH = qw - dd
	lI = lH >> (uint(dh) % 32)
	lJ = lB ^ lC - lC + (lD ^ lE - lE) + (lF ^ lG - lG) + (lH ^ lI - lI)
	nn = base.F64_convert_i32_u(lJ)
	lK = base.F64_gt(h8, nn)
	if lK != 0 {
		goto fI
	}
	no = h8
fJ:
	np = base.F64_convert_i32_s(lJ - lA>>12)
	lL = base.F64_gt(h9, np)
	if lL != 0 {
		goto fK
	}
	nq = h9
fL:
	if lK != 0 {
		goto fM
	}
	lM = hn
fN:
	if lL != 0 {
		goto fO
	}
	lN = ai
fP:
	ai = lN
	bC = bC + 4
	aX = aX + 20
	hn = lM
	bD = bD + 1
	h8 = no
	h9 = nq
	goto fy
fI:
	no = nn
	goto fJ
fK:
	nq = np
	goto fL
fM:
	lM = bD
	goto fN
fO:
	lN = bD
	goto fP
ap:
	bE = ah + hk
fQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(lt+ha) <= uint32(bE) {
		goto fR
	}
	hu = db + 1
	qM = base.I32_rem_s(hu, lw)
	if qM != 0 {
		ah = bE
		db = hu
		goto p
	}
	md = 0
	qN = base.I32_div_s(hl, int32(-30))
	me = qN + hl
	mf = me >> 6
	if 2 <= mf {
		goto fS
	}
	aZ = md
fT:
	mg = 0
	if mg < aZ {
		goto fU
	}
	mh = mg
fV:
	mi = aZ * aZ
	qO = *(*int32)(unsafe.Add(b, uint32(e)))
	qP = base.I32_div_s(N, qO)
	mj = N - qP
	bF = md
	hv = hf
fW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if mh == bF {
		ah = bE
		N = mj
		da = aZ
		hl = me
		db = hu
		goto p
	}
	qQ = base.I32_div_s((mi-bF*bF)<<8, mi)
	*(*int32)(unsafe.Add(b, uint32(hv))) = qQ * mj
	bF = bF + 1
	hv = hv + 4
	goto fW
fA:
	hq = lV
	goto fB
fC:
	hr = -1
	goto fD
fG:
	Q = G + aY*20
	l5 = *(*int32)(unsafe.Add(b, uint32(Q)))
	dk = -262144
	qD = base.I32_div_s((l5-dg)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q))) = qD + l5
	l6 = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	qE = base.I32_div_s((l6-df)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q)+4)) = qE + l6
	l7 = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	qF = base.I32_div_s((l7-de)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q)+8)) = qF + l7
	l8 = *(*int32)(unsafe.Add(b, uint32(Q)+12))
	qG = base.I32_div_s((l8-dd)*P, dk)
	*(*int32)(unsafe.Add(b, uint32(Q)+12)) = qG + l8
	ht = aY + 1
	goto fH
fR:
	qL = *(*int32)(unsafe.Add(b, uint32(e)+4))
	bE = bE - qL
	goto fQ
fS:
	aZ = mf
	goto fT
fU:
	mh = aZ
	goto fV
aS:
	mk = hx
	goto aT
aV:
	hz = e + 1052
	mq = o + 48
	hA = 0
	hB = hx
fX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hA < hB {
		goto fY
	}
	hE = e + 16
	hF = 0
	H = hF
	I = hF
	hG = hB
	do = hF
	hH = e + 1068
fZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if H < hG {
		goto f0
	}
	mB = I << 2
	hK = 255
	*(*int32)(unsafe.Add(b, uint32(hE+mB))) = int32(uint32(do+hK) >> 1)
	if I <= hK {
		goto f1
	}
	mC = I
f2:
	hL = mC - I
	hM = mB + e + 20
f3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hL != 0 {
		goto f4
	}
	q5 = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	q6 = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	m.StepsLeft = a - 1
	a0 = Fn14475(m, q5, q6)
	b = m.M
	a = m.StepsLeft
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	if a0 == 0 {
		goto n
	}
	q8 = *(*int32)(unsafe.Add(b, uint32(a0)+12))
	hN = q8
	ds = 0
	hO = j
f5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hO != 0 {
		goto f6
	}
	*(*int32)(unsafe.Add(b, uint32(a0)+12)) = hN
	bI = 0
f7:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rd = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if rd <= bI {
		hZ = a0
		goto ao
	}
	mD = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	re = *(*int32)(unsafe.Add(b, uint32(a0)))
	rf = *(*int32)(unsafe.Add(b, uint32(re+bI<<2)))
	mE = mD
	bJ = 0
f8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bJ < mE {
		goto f9
	}
	bI = bI + 1
	goto f7
aX:
	ml = hy + dm
	mm = 255
	qS = *(*int32)(unsafe.Add(b, uint32(ml)))
	mn = (qS + 8) >> 4
	if mm <= mn {
		goto ga
	}
	mo = mn
gb:
	*(*int32)(unsafe.Add(b, uint32(ml))) = mo
	dm = dm + 4
	goto aW
ga:
	mo = mm
	goto gb
gc:
	rs = *(*int32)(unsafe.Add(b, uint32(e)+12))
	hz = hz + 20
	mq = dn
	hA = hA + 1
	hB = rs
	goto fX
fY:
	dn = mq
	hC = 3
	hD = hz
gd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if hC < 0 {
		goto gc
	}
	qT = *(*int32)(unsafe.Add(b, uint32(hD)))
	*(*uint8)(unsafe.Add(b, uint32(dn))) = uint8(qT)
	mr = 1
	dn = dn + mr
	hC = hC - mr
	hD = hD - 4
	goto gd
f0:
	ms = H + 1
	s = G + H*20
	mt = *(*int32)(unsafe.Add(b, uint32(s)+8))
	hI = hH
	dp = H
	dq = ms
	S = mt
ge:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dq != hG {
		goto gf
	}
	if H != dp {
		goto gg
	}
gh:
	if I != S {
		goto gi
	}
	mz = I
	mA = do
gj:
	q4 = *(*int32)(unsafe.Add(b, uint32(e)+12))
	H = ms
	I = mz
	hG = q4
	do = mA
	hH = hH + 20
	goto fZ
gf:
	dr = *(*int32)(unsafe.Add(b, uint32(hI)))
	qU = base.B2i32(dr < S)
	if dr < S {
		goto gk
	}
	mu = S
gl:
	if dr < S {
		goto gm
	}
	mv = dp
gn:
	hI = hI + 20
	dp = mv
	dq = dq + 1
	S = mu
	goto ge
gk:
	mu = dr
	goto gl
gm:
	mv = dq
	goto gn
gg:
	t = G + dp*20
	qV = *(*int32)(unsafe.Add(b, uint32(t)))
	qW = *(*int32)(unsafe.Add(b, uint32(s)))
	*(*int32)(unsafe.Add(b, uint32(t))) = qW
	qX = *(*int32)(unsafe.Add(b, uint32(t)+4))
	qY = *(*int32)(unsafe.Add(b, uint32(s)+4))
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = qY
	qZ = *(*int32)(unsafe.Add(b, uint32(t)+8))
	*(*int32)(unsafe.Add(b, uint32(t)+8)) = mt
	q0 = *(*int32)(unsafe.Add(b, uint32(t)+12))
	q1 = *(*int32)(unsafe.Add(b, uint32(s)+12))
	*(*int32)(unsafe.Add(b, uint32(t)+12)) = q1
	*(*int32)(unsafe.Add(b, uint32(s))) = qV
	*(*int32)(unsafe.Add(b, uint32(s)+4)) = qX
	*(*int32)(unsafe.Add(b, uint32(s)+8)) = qZ
	*(*int32)(unsafe.Add(b, uint32(s)+12)) = q0
	q2 = *(*int32)(unsafe.Add(b, uint32(t)+16))
	q3 = *(*int32)(unsafe.Add(b, uint32(s)+16))
	*(*int32)(unsafe.Add(b, uint32(t)+16)) = q3
	*(*int32)(unsafe.Add(b, uint32(s)+16)) = q2
	goto gh
gi:
	mw = int32(uint32(H+do) >> 1)
	hJ = hE + I<<2
	mx = I
gp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(b, uint32(hJ))) = mw
	my = mx + 1
	if my < S {
		mw = H
		hJ = hJ + 4
		mx = my
		goto gp
	}
	mz = S
	mA = H
	goto gj
f1:
	mC = hK
	goto f2
f4:
	*(*int32)(unsafe.Add(b, uint32(hM))) = 255
	hL = hL - 1
	hM = hM + 4
	goto f3
f6:
	bH = ds + a0
	dt = o + 48 + ds
	q9 = int32(*(*uint8)(unsafe.Add(b, uint32(dt))))
	*(*int32)(unsafe.Add(b, uint32(bH+16))) = q9
	*(*int32)(unsafe.Add(b, uint32(bH+3088))) = 0
	hP = 1
	ra = int32(*(*uint8)(unsafe.Add(b, uint32(dt+hP))))
	*(*int32)(unsafe.Add(b, uint32(bH+1040))) = ra
	rb = int32(*(*uint8)(unsafe.Add(b, uint32(dt+2))))
	*(*int32)(unsafe.Add(b, uint32(bH+2064))) = rb
	rc = int32(*(*uint8)(unsafe.Add(b, uint32(dt+3))))
	*(*int32)(unsafe.Add(b, uint32(bH)+uint32(_consts[36]))) = rc
	hN = hN + hP
	ds = ds + 4
	hO = hO - hP
	goto f5
f9:
	hQ = 2
	du = bB + (bJ+mD*bI)<<(uint(hQ)%32)
	hR = int32(*(*uint8)(unsafe.Add(b, uint32(du+3))))
	mF = *(*int32)(unsafe.Add(b, uint32(hE+hR<<(uint(hQ)%32))))
	mG = 1
	mH = int32(*(*uint8)(unsafe.Add(b, uint32(du))))
	mI = int32(*(*uint8)(unsafe.Add(b, uint32(du+mG))))
	mJ = int32(*(*uint8)(unsafe.Add(b, uint32(du+hQ))))
	hS = *(*int32)(unsafe.Add(b, uint32(e)+12))
	aj = mF - mG
	dv = 1000
	dw = mF
	dx = 0
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	T = dv
	a1 = dw
	bK = dx
gq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rg = base.B2i32(hS <= a1)
	if rg&base.B2i32(aj < 0) != 0 {
		goto gr
	}
	if hS <= a1 {
		u = T
		ak = a1
		a2 = bK
		goto l
	}
	bL = G + a1*20
	rh = *(*int32)(unsafe.Add(b, uint32(bL)+8))
	hT = rh - hR
	if T <= hT {
		goto gs
	}
	mK = a1 + 1
	ri = *(*int32)(unsafe.Add(b, uint32(bL)+4))
	mL = ri - mJ
	mM = 31
	mN = mL >> (uint(mM) % 32)
	mO = hT >> (uint(mM) % 32)
	hU = mL ^ mN - mN + (hT ^ mO - mO)
	if hU < T {
		goto gt
	}
	dy = hU
gu:
	if dy < T {
		goto gv
	}
	hV = dy
gw:
	if T <= hV {
		u = T
		ak = mK
		a2 = bK
		goto l
	}
	rl = *(*int32)(unsafe.Add(b, uint32(bL)+16))
	u = hV
	ak = mK
	a2 = rl
l:
	if aj < 0 {
		T = u
		a1 = ak
		bK = a2
		goto gq
	}
	bM = G + aj*20
	rm = *(*int32)(unsafe.Add(b, uint32(bM)+8))
	hW = hR - rm
	if u <= hW {
		aj = -1
		dv = u
		dw = ak
		dx = a2
		goto k
	}
	rn = *(*int32)(unsafe.Add(b, uint32(bM)+4))
	mT = rn - mJ
	mU = 31
	mV = mT >> (uint(mU) % 32)
	mW = hW >> (uint(mU) % 32)
	hX = mT ^ mV - mV + (hW ^ mW - mW)
	if hX < u {
		goto gx
	}
	dz = hX
gy:
	if dz < u {
		goto gz
	}
	hY = dz
gA:
	m1 = aj - 1
	if u <= hY {
		aj = m1
		dv = u
		dw = ak
		dx = a2
		goto k
	}
	rq = *(*int32)(unsafe.Add(b, uint32(bM)+16))
	aj = m1
	dv = hY
	dw = ak
	dx = rq
	goto k
gr:
	*(*uint8)(unsafe.Add(b, uint32(bJ+rf))) = uint8(bK)
	rr = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	mE = rr
	bJ = bJ + 1
	goto f8
gs:
	u = T
	ak = hS
	a2 = bK
	goto l
gt:
	rj = *(*int32)(unsafe.Add(b, uint32(bL)+12))
	mP = rj - mI
	mQ = mP >> 31
	dy = hU + (mP ^ mQ - mQ)
	goto gu
gv:
	rk = *(*int32)(unsafe.Add(b, uint32(bL)))
	mR = rk - mH
	mS = mR >> 31
	hV = dy + (mR ^ mS - mS)
	goto gw
gx:
	ro = *(*int32)(unsafe.Add(b, uint32(bM)+12))
	mX = ro - mI
	mY = mX >> 31
	dz = mX ^ mY - mY + hX
	goto gy
gz:
	rp = *(*int32)(unsafe.Add(b, uint32(bM)))
	mZ = rp - mH
	m0 = mZ >> 31
	hY = mZ ^ m0 - m0 + dz
	goto gA
an:
	if l3 != 0 {
		goto gB
	}
	m.StepsLeft = a - 1
	Fn14721(m, l0)
	b = m.M
	a = m.StepsLeft
	rE = m.ExcPending
	if rE != 0 {
		goto a
	}
	m8 = 0
	h2 = m8
	dD = m8
gC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rF = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if h2 < rF {
		goto gD
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[29]))) = 0
	rK = *(*int32)(unsafe.Add(b, uint32(i)+12))
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = rK
	rL = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[30]))) = rL
	bO = -1024
gE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bO != 0 {
		goto gF
	}
	m.StepsLeft = a - 1
	Fn14477(m, i)
	b = m.M
	a = m.StepsLeft
	rR = m.ExcPending
	if rR != 0 {
		goto a
	}
	goto d
aq:
	dB = 0
gG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	rx = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if rx <= dB {
		goto an
	}
	m6 = 0
	m7 = dB << 2
	dC = m6
	h1 = m6
gH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ry = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if dC < ry {
		goto gI
	}
	dB = dB + 1
	goto gG
fm:
	*(*int32)(unsafe.Add(b, uint32(i+dA<<2)+uint32(_consts[36]))) = 127
	m5 = dA
	goto aq
fn:
	bN = i + a3<<2
	h0 = 255
	*(*int32)(unsafe.Add(b, uint32(bN+1040))) = int32(uint32(U)>>8) & h0
	m3 = 16
	*(*int32)(unsafe.Add(b, uint32(bN+m3))) = int32(uint32(U)>>(uint(m3)%32)) & h0
	*(*int32)(unsafe.Add(b, uint32(bN+2064))) = U & h0
	*(*int32)(unsafe.Add(b, uint32(bN)+uint32(_consts[36]))) = 127
	m4 = 0
	*(*int32)(unsafe.Add(b, uint32(bN+3088))) = m4
	*(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[30]))) = a3
	rv = *(*int32)(unsafe.Add(b, uint32(i)+12))
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = rv + 1
	if m4 <= a3 {
		m5 = a3
		goto aq
	}
	goto fo
gI:
	rz = *(*int32)(unsafe.Add(b, uint32(l0)+uint32(_consts[34])))
	rA = *(*int32)(unsafe.Add(b, uint32(rz+m7)))
	rB = *(*int32)(unsafe.Add(b, uint32(rA+h1)))
	if U == rB {
		goto gJ
	}
gK:
	dC = dC + 1
	h1 = h1 + 4
	goto gH
gJ:
	rC = *(*int32)(unsafe.Add(b, uint32(i)))
	rD = *(*int32)(unsafe.Add(b, uint32(rC+m7)))
	*(*uint8)(unsafe.Add(b, uint32(rD+dC))) = uint8(m5)
	goto gK
gB:
	*(*int32)(unsafe.Add(b, uint32(l3))) = i
	goto d
gD:
	m9 = *(*int32)(unsafe.Add(b, uint32(i)+4))
	if m9 != 0 {
		goto gL
	}
gM:
	h2 = h2 + 1
	dD = dD + 4
	goto gC
gL:
	rG = *(*int32)(unsafe.Add(b, uint32(l0)))
	rH = *(*int32)(unsafe.Add(b, uint32(rG+dD)))
	rI = *(*int32)(unsafe.Add(b, uint32(i)))
	rJ = *(*int32)(unsafe.Add(b, uint32(rI+dD)))
	base.MemoryCopy(m, rH, rJ, m9)
	goto gM
gF:
	bP = bO + l0
	na = 1040
	bQ = bO + i
	rM = *(*int32)(unsafe.Add(b, uint32(bQ+na)))
	*(*int32)(unsafe.Add(b, uint32(bP+na))) = rM
	nb = 2064
	rN = *(*int32)(unsafe.Add(b, uint32(bQ+nb)))
	*(*int32)(unsafe.Add(b, uint32(bP+nb))) = rN
	nc = 3088
	rO = *(*int32)(unsafe.Add(b, uint32(bQ+nc)))
	*(*int32)(unsafe.Add(b, uint32(bP+nc))) = rO
	rP = *(*int32)(unsafe.Add(b, uint32(bQ)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(b, uint32(bP)+uint32(_consts[29]))) = rP
	rQ = *(*int32)(unsafe.Add(b, uint32(bQ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(b, uint32(bP)+uint32(_consts[30]))) = rQ
	bO = bO + 4
	goto gE
a3:
	a4 = 0
	v = al
	goto c
a5:
	m.StepsLeft = a - 1
	Fn4982(m, ne)
	b = m.M
	a = m.StepsLeft
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	h5 = al
	goto i
a6:
	m.StepsLeft = a - 1
	Fn4982(m, nf)
	b = m.M
	a = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	goto a7
h:
	nj = *(*int32)(unsafe.Add(b, uint32(v)+4))
	if nj != 0 {
		goto gN
	}
gO:
	nk = *(*int32)(unsafe.Add(b, uint32(v)+16))
	if nk != 0 {
		goto gP
	}
ar:
	m.StepsLeft = a - 1
	Fn4982(m, v)
	b = m.M
	a = m.StepsLeft
	r3 = m.ExcPending
	if r3 != 0 {
		goto a
	}
	h7 = a4
	goto g
aZ:
	if h6 == 0 {
		goto h
	}
	m.StepsLeft = a - 1
	Fn4982(m, h6)
	b = m.M
	a = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	goto h
a0:
	m.StepsLeft = a - 1
	Fn4982(m, ni)
	b = m.M
	a = m.StepsLeft
	rZ = m.ExcPending
	if rZ != 0 {
		goto a
	}
	goto a1
gN:
	m.StepsLeft = a - 1
	Fn4982(m, nj)
	b = m.M
	a = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	goto gO
gP:
	m.StepsLeft = a - 1
	Fn4982(m, nk)
	b = m.M
	a = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	goto ar
	goto ar
}
func Fn15307(m *base.Module, l0 int32) {
	aj := m.StepsLeft
	a := m.M
	var s, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, gF, gG, t, gH, d, ar, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, gR, gS, c, u, gT, as, b, gU, gV, gW, gX, gY, gZ, v int32
	var at, g0, hJ, g1, w, e, au, av, x, ak, aw, ax, ay, az, g2, g3 int32
	var y, j, aA, g4, z, aB, g5, A, aC, g6, aD, hK, B, aE, aF, C int32
	var f, aG, aH, aI, aJ, al, aK, g, aL, am, aM, aN, aO, aP, h, aQ int32
	var aR, aS, an, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, k, a3, l int32
	var a4, a5, a6, a7, a8, ao, a9, ba, bb, n, bc, bd, o, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, p, bq, q, br, bs, D, bt int32
	var bu, i, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, r, bK, bL, bM, bN, bO, ap, bP, bQ, aq, bR, bS, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, g7, g8, E, b3, g9, ha, F, b4, hb int32
	var G, b5, hc, hd, hL, H, b6, b7, he, I, b8, b9, ca, cb, hf, hg int32
	var J, cc, hh, K, cd, hi, L, ce, hj, cf, hM, N, cg, ch, O, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, hk, hl, P, dF, hm, hn, Q, dG, ho, R, dH, hp int32
	var hq, hN, hr, S, dI, T, dJ, dK, dL, dM, dN, hs, ht, U, dO, hu int32
	var V, dP, hv, W, dQ, hw, dR, hO, X, dS, Y, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, hx, hy, Z, fh, hz, hA, aa, fi, hB, ab, fj, hC, fk, hP, hD int32
	var ac, fl, ad, fm, hE, hF, ae, fn, hG, af, fo, hH, ag, fp, hI, hQ int32
	var fq, fr, ah, fs, ft, fu, ai, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, hR int32
	s = 11460256
	for {
		aj--
		if aj < 0 {
			aj = base.StepsOut(m, aj)
		}
		f6 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
		f7 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
		f8 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		f9 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		ga = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		gb = *(*int32)(unsafe.Add(a, uint32(l0)+188))
		gc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		gd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
		ge = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		gf = *(*int32)(unsafe.Add(a, uint32(l0)+168))
		gg = *(*int32)(unsafe.Add(a, uint32(l0)+128))
		gh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		gi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		gj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		gk = *(*int32)(unsafe.Add(a, uint32(l0)+136))
		gl = *(*int32)(unsafe.Add(a, uint32(l0)+96))
		gm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		gn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		gp = *(*int32)(unsafe.Add(a, uint32(l0)+148))
		gq = *(*int32)(unsafe.Add(a, uint32(l0)+164))
		gr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
		gs = *(*int32)(unsafe.Add(a, uint32(l0)+84))
		gt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		gv = *(*int32)(unsafe.Add(a, uint32(l0)+184))
		gw = *(*int32)(unsafe.Add(a, uint32(l0)+144))
		gx = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		gy = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		gz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		gA = gv ^ (gw ^ (gx ^ (gy ^ gz)))
		gB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
		gC = *(*int32)(unsafe.Add(a, uint32(l0)+132))
		gD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		gE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		gF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		gG = gB ^ (gC ^ (gD ^ (gE ^ gF)))
		t = gA ^ gG
		gH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		d = 22
		ar = base.I32_rotl(t^gH, d)
		gI = *(*int32)(unsafe.Add(a, uint32(l0)+160))
		gJ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
		gK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		gL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		gM = *(*int32)(unsafe.Add(a, uint32(l0)))
		gN = gI ^ (gJ ^ (gK ^ (gL ^ gM)))
		gO = *(*int32)(unsafe.Add(a, uint32(l0)+180))
		gP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		gQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		gR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		gS = gO ^ (gP ^ (gQ ^ gR ^ gH))
		c = 1
		u = gN ^ base.I32_rotl(gS, c)
		gT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		as = base.I32_rotl(u^gT, d)
		b = -1
		gU = *(*int32)(unsafe.Add(a, uint32(l0)+192))
		gV = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		gW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		gX = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		gY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		gZ = gU ^ (gV ^ (gW ^ (gX ^ gY)))
		v = gZ ^ base.I32_rotl(gG, c)
		at = gM ^ v
		g0 = ar&(as^b) ^ at
		*(*int32)(unsafe.Add(a, uint32(l0))) = g0
		hJ = *(*int32)(unsafe.Add(a, uint32(s)))
		g1 = gq ^ (gr ^ (gs ^ (gu ^ gt)))
		w = gA ^ base.I32_rotl(g1, c)
		e = 7
		au = base.I32_rotl(gU^w, e)
		av = au ^ as&(at^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = av
		x = gS ^ gZ
		ak = 11
		aw = base.I32_rotl(gp^x, ak)
		ax = aw ^ at&(au^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ax
		ay = au&(aw^b) ^ ar
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ay
		az = aw&(ar^b) ^ as
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = az
		g2 = gf ^ (gg ^ (gh ^ (gi ^ gT)))
		g3 = gb ^ (gp ^ (gc ^ (ge ^ gd)))
		y = g2 ^ base.I32_rotl(g3, c)
		j = 21
		aA = base.I32_rotl(gl^y, j)
		g4 = gj ^ (gk ^ (gl ^ (gm ^ gn)))
		z = g1 ^ g4
		aB = base.I32_rotl(gE^z, d)
		g5 = f6 ^ (f7 ^ (f8 ^ (f9 ^ ga)))
		A = g2 ^ g5
		aC = gu ^ A
		g6 = aA&(aB^b) ^ aC
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g6
		aD = g0 ^ hJ
		*(*int32)(unsafe.Add(a, uint32(l0))) = aD
		hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
		B = g3 ^ gN
		aE = base.I32_rotl(f6^B, e)
		aF = aE ^ aB&(aC^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = aF
		C = g4 ^ base.I32_rotl(g5, c)
		f = 10
		aG = base.I32_rotl(gw^C, f)
		aH = aG ^ aC&(aE^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aH
		aI = aE&(aG^b) ^ aA
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aI
		aJ = aG&(aA^b) ^ aB
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aJ
		al = 2
		aK = base.I32_rotl(A^gs, al)
		g = 31
		aL = base.I32_rotl(t^gO, g)
		am = 23
		aM = base.I32_rotl(z^gC, am)
		aN = aK ^ aL&(aM^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aN
		aO = base.I32_rotl(w^gX, f)
		aP = aO ^ aM&(aK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aP
		h = 14
		aQ = base.I32_rotl(C^gz, h)
		aR = aQ ^ aK&(aO^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = aR
		aS = base.I32_rotl(v^gK, c)
		an = 30
		aT = base.I32_rotl(y^gj, an)
		aU = base.I32_rotl(u^gg, d)
		aV = aS ^ aT&(aU^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = aV
		aW = base.I32_rotl(f9^B, f)
		aX = aW ^ aU&(aS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = aX
		aY = base.I32_rotl(x^ge, h)
		aZ = aY ^ aS&(aW^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aZ
		a0 = aO&(aQ^b) ^ aL
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = a0
		a1 = aQ&(aL^b) ^ aM
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a1
		a2 = base.I32_rotl(z^gF, c)
		k = 13
		a3 = base.I32_rotl(x^gc, k)
		l = 3
		a4 = base.I32_rotl(y^gm, l)
		a5 = a2 ^ a3&(a4^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = a5
		a6 = aT ^ aW&(aY^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = a6
		a7 = aY&(aT^b) ^ aU
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a7
		a8 = u ^ gi
		ao = 12
		a9 = base.I32_rotl(C^gx, ao)
		ba = base.I32_rotl(t^gQ, l)
		bb = a8 ^ a9&(ba^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bb
		n = 9
		bc = base.I32_rotl(v^gI, n)
		bd = bc ^ a4&(a2^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bd
		o = 4
		be = base.I32_rotl(w^gV, o)
		bf = be ^ a2&(bc^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = bf
		bg = bc&(be^b) ^ a3
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bg
		bh = be&(a3^b) ^ a4
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bh
		bi = g6 ^ hK
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi
		bj = base.I32_rotl(A^gq, n)
		bk = bj ^ ba&(a8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bk
		bl = base.I32_rotl(f7^B, o)
		bm = bl ^ a8&(bj^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bm
		bn = bj&(bl^b) ^ a9
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bn
		bo = ba ^ bl&(a9^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bo
		bp = base.I32_rotl(ga^B, h)
		p = 5
		bq = base.I32_rotl(u^gh, p)
		q = 18
		br = base.I32_rotl(v^gL, q)
		bs = bp ^ bq&(br^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bs
		D = 8
		bt = base.I32_rotl(t^gP, D)
		bu = bt&(bq^b) ^ br
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bu
		i = 28
		bv = base.I32_rotl(C^gv, i)
		bw = bq ^ bv&(bt^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bw
		bx = bt ^ bp&(bv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = bx
		by = bv ^ br&(bp^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
		bz = base.I32_rotl(w^gY, k)
		bA = base.I32_rotl(z^gD, p)
		bB = base.I32_rotl(A^gt, q)
		bC = bz ^ bA&(bB^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bC
		bD = base.I32_rotl(y^gk, e)
		bE = bD&(bA^b) ^ bB
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bE
		bF = base.I32_rotl(x^gb, i)
		bG = bF&(bD^b) ^ bA
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bG
		bH = bz&(bF^b) ^ bD
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bH
		bI = bB&(bz^b) ^ bF
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bI
		bJ = base.I32_rotl(y^gn, g)
		r = 20
		bK = base.I32_rotl(f8^B, r)
		bL = base.I32_rotl(x^gd, i)
		bM = bJ ^ bK&(bL^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bM
		bN = base.I32_rotl(A^gr, j)
		bO = bN&(bK^b) ^ bL
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = bO
		ap = 27
		bP = base.I32_rotl(C^gy, ap)
		bQ = base.I32_rotl(v^gJ, r)
		aq = 19
		bR = base.I32_rotl(w^gW, aq)
		bS = bP ^ bQ&(bR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bS
		bT = base.I32_rotl(t^gR, g)
		bU = bT ^ bR&(bP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bU
		bV = base.I32_rotl(u^gf, c)
		bW = bV ^ bL&(bJ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bW
		bX = bJ&(bV^b) ^ bN
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bX
		bY = bK ^ bV&(bN^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bY
		bZ = base.I32_rotl(z^gB, c)
		b0 = bZ ^ bP&(bT^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = b0
		b1 = bT&(bZ^b) ^ bQ
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b1
		b2 = bR ^ bZ&(bQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b2
		g7 = bX ^ (bf ^ (a1 ^ ax) ^ bx)
		g8 = bo ^ (aX ^ aJ) ^ bE ^ bS
		E = g7 ^ g8
		b3 = base.I32_rotl(E^bn, d)
		g9 = bs ^ (a5 ^ (aR ^ aD)) ^ bM
		ha = aV ^ aI ^ bn ^ bG ^ b2
		F = g9 ^ base.I32_rotl(ha, c)
		b4 = base.I32_rotl(F^aP, d)
		hb = bd ^ (a0 ^ av) ^ by ^ bW
		G = hb ^ base.I32_rotl(g8, c)
		b5 = aD ^ G
		hc = b3&(b4^b) ^ b5
		*(*int32)(unsafe.Add(a, uint32(l0))) = hc
		hd = s + D
		hL = *(*int32)(unsafe.Add(a, uint32(hd)))
		H = ha ^ hb
		b6 = base.I32_rotl(bH^H, ak)
		b7 = b6&(b3^b) ^ b4
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = b7
		he = bb ^ (bi ^ aZ) ^ bC ^ bU
		I = g7 ^ base.I32_rotl(he, c)
		b8 = base.I32_rotl(bW^I, e)
		b9 = b5&(b8^b) ^ b6
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = b9
		ca = b8&(b6^b) ^ b3
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ca
		cb = b8 ^ b4&(b5^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cb
		hf = bu ^ (bh ^ (az ^ aP)) ^ bO
		hg = bm ^ (a7 ^ aH) ^ bH ^ b1
		J = hf ^ base.I32_rotl(hg, c)
		cc = base.I32_rotl(bg^J, j)
		hh = bw ^ (bg ^ (aN ^ ay)) ^ bY
		K = he ^ hh
		cd = base.I32_rotl(aX^K, d)
		hi = bk ^ (a6 ^ aF) ^ bI ^ b0
		L = hf ^ hi
		ce = bi ^ L
		hj = cc&(cd^b) ^ ce
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hj
		cf = hc ^ hL
		*(*int32)(unsafe.Add(a, uint32(l0))) = cf
		hM = *(*int32)(unsafe.Add(a, uint32(hd)+4))
		N = hh ^ base.I32_rotl(hi, c)
		cg = base.I32_rotl(bx^N, f)
		ch = cg&(cc^b) ^ cd
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = ch
		O = hg ^ g9
		ci = base.I32_rotl(b0^O, e)
		cj = cg ^ ce&(ci^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cj
		ck = ci&(cg^b) ^ cc
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ck
		cl = base.I32_rotl(N^ax, h)
		cm = base.I32_rotl(L^bb, al)
		cn = base.I32_rotl(I^a0, f)
		co = cl ^ cm&(cn^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = co
		cp = ci ^ cd&(ce^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = cp
		cq = base.I32_rotl(K^bE, am)
		cr = cn ^ cq&(cm^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cr
		cs = base.I32_rotl(E^b2, g)
		ct = cl&(cs^b) ^ cq
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ct
		cu = cs&(cq^b) ^ cm
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cu
		cv = base.I32_rotl(H^aH, h)
		cw = base.I32_rotl(G^a5, c)
		cx = base.I32_rotl(O^a6, f)
		cy = cv ^ cw&(cx^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = cy
		cz = cn&(cl^b) ^ cs
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cz
		cA = base.I32_rotl(F^bu, d)
		cB = cx ^ cA&(cw^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = cB
		cC = base.I32_rotl(J^bY, an)
		cD = cv&(cC^b) ^ cA
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cD
		cE = cC&(cA^b) ^ cw
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cE
		cF = base.I32_rotl(K^aJ, c)
		cG = base.I32_rotl(H^bm, k)
		cH = base.I32_rotl(J^aN, l)
		cI = cF ^ cG&(cH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = cI
		cJ = cC ^ cx&(cv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cJ
		cK = base.I32_rotl(bM^G, n)
		cL = base.I32_rotl(by^I, o)
		cM = cK&(cL^b) ^ cG
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = cM
		cN = cL&(cG^b) ^ cH
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cN
		cO = cL ^ cF&(cK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = cO
		cP = hj ^ hM
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cP
		cQ = F ^ az
		cR = base.I32_rotl(N^bf, ao)
		cS = base.I32_rotl(E^aV, l)
		cT = cQ ^ cR&(cS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cT
		cU = cH&(cF^b) ^ cK
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cU
		cV = base.I32_rotl(bI^O, o)
		cW = cS ^ cV&(cR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cW
		cX = base.I32_rotl(L^bU, n)
		cY = cR ^ cX&(cV^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = cY
		cZ = cV ^ cQ&(cX^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cZ
		c0 = base.I32_rotl(O^aF, h)
		c1 = base.I32_rotl(F^bh, p)
		c2 = base.I32_rotl(G^aR, q)
		c3 = c0 ^ c1&(c2^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c3
		c4 = cS&(cQ^b) ^ cX
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c4
		c5 = base.I32_rotl(bG^E, D)
		c6 = c5&(c1^b) ^ c2
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c6
		c7 = base.I32_rotl(N^bX, i)
		c8 = c1 ^ c7&(c5^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c8
		c9 = c5 ^ c0&(c7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c9
		da = c7 ^ c2&(c0^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = da
		db = base.I32_rotl(K^bo, p)
		dc = base.I32_rotl(H^b1, i)
		dd = base.I32_rotl(J^bw, e)
		de = db ^ dc&(dd^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = de
		df = base.I32_rotl(I^av, k)
		dg = base.I32_rotl(L^aZ, q)
		dh = df ^ db&(dg^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = dh
		di = dd&(db^b) ^ dg
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = di
		dj = df&(dc^b) ^ dd
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dj
		dk = dg&(df^b) ^ dc
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = dk
		dl = base.I32_rotl(J^ay, g)
		dm = base.I32_rotl(O^bk, r)
		dn = base.I32_rotl(H^a7, i)
		do = dl ^ dm&(dn^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = do
		dp = base.I32_rotl(L^bC, j)
		dq = dp&(dm^b) ^ dn
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = dq
		dr = base.I32_rotl(F^bO, c)
		ds = dm ^ dr&(dp^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ds
		dt = dn&(dl^b) ^ dr
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dt
		du = dl&(dr^b) ^ dp
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = du
		dv = base.I32_rotl(N^a1, ap)
		dw = base.I32_rotl(G^bs, r)
		dx = base.I32_rotl(I^bd, aq)
		dy = dv ^ dw&(dx^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = dy
		dz = base.I32_rotl(E^aI, g)
		dA = dz ^ dx&(dv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dA
		dB = base.I32_rotl(K^bS, c)
		dC = dx ^ dB&(dw^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = dC
		dD = dv&(dz^b) ^ dB
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = dD
		dE = dz&(dB^b) ^ dw
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dE
		hk = du ^ (cO ^ (ct ^ b9) ^ c9)
		hl = cW ^ (cB ^ ch) ^ di ^ dy
		P = hk ^ hl
		dF = base.I32_rotl(P^cY, d)
		hm = c3 ^ (cI ^ (co ^ cf)) ^ do
		hn = cE ^ ck ^ cY ^ de ^ dC
		Q = hm ^ base.I32_rotl(hn, c)
		dG = base.I32_rotl(Q^cr, d)
		ho = cU ^ (cz ^ cb) ^ da ^ dt
		R = ho ^ base.I32_rotl(hl, c)
		dH = cf ^ R
		hp = dF&(dG^b) ^ dH
		*(*int32)(unsafe.Add(a, uint32(l0))) = hp
		hq = s + 16
		hN = *(*int32)(unsafe.Add(a, uint32(hq)))
		hr = cT ^ (cP ^ cy) ^ dh ^ dA
		S = hk ^ base.I32_rotl(hr, c)
		dI = base.I32_rotl(dt^S, e)
		T = hn ^ ho
		dJ = base.I32_rotl(dj^T, ak)
		dK = dI&(dJ^b) ^ dF
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = dK
		dL = dJ&(dF^b) ^ dG
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dL
		dM = dI ^ dG&(dH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dM
		dN = dH&(dI^b) ^ dJ
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dN
		hs = c6 ^ (cN ^ (b7 ^ cr)) ^ dq
		ht = cZ ^ (cD ^ cj) ^ dj ^ dE
		U = hs ^ base.I32_rotl(ht, c)
		dO = base.I32_rotl(cM^U, j)
		hu = c8 ^ (cM ^ (cu ^ ca)) ^ ds
		V = hr ^ hu
		dP = base.I32_rotl(cB^V, d)
		hv = c4 ^ (cJ ^ cp) ^ dk ^ dD
		W = hs ^ hv
		dQ = cP ^ W
		hw = dO&(dP^b) ^ dQ
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hw
		dR = hp ^ hN
		*(*int32)(unsafe.Add(a, uint32(l0))) = dR
		hO = *(*int32)(unsafe.Add(a, uint32(hq)+4))
		X = ht ^ hm
		dS = base.I32_rotl(dD^X, e)
		Y = hu ^ base.I32_rotl(hv, c)
		dT = base.I32_rotl(c9^Y, f)
		dU = dS&(dT^b) ^ dO
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = dU
		dV = dT&(dO^b) ^ dP
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = dV
		dW = dS ^ dP&(dQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = dW
		dX = dT ^ dQ&(dS^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = dX
		dY = base.I32_rotl(Y^b9, h)
		dZ = base.I32_rotl(W^cT, al)
		d0 = base.I32_rotl(S^cz, f)
		d1 = dY ^ dZ&(d0^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = d1
		d2 = base.I32_rotl(di^V, am)
		d3 = base.I32_rotl(P^dC, g)
		d4 = d2 ^ dY&(d3^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = d4
		d5 = d3&(d2^b) ^ dZ
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = d5
		d6 = d0 ^ d2&(dZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d6
		d7 = base.I32_rotl(T^cj, h)
		d8 = base.I32_rotl(R^cI, c)
		d9 = base.I32_rotl(X^cJ, f)
		ea = d7 ^ d8&(d9^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ea
		eb = d0&(dY^b) ^ d3
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = eb
		ec = base.I32_rotl(Q^c6, d)
		ed = base.I32_rotl(U^ds, an)
		ee = ec ^ d7&(ed^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ee
		ef = ed&(ec^b) ^ d8
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ef
		eg = d9 ^ ec&(d8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eg
		eh = ed ^ d9&(d7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = eh
		ei = base.I32_rotl(U^cu, l)
		ej = base.I32_rotl(da^S, o)
		ek = base.I32_rotl(T^cZ, k)
		el = ei ^ ej&(ek^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = el
		em = base.I32_rotl(V^ch, c)
		en = em ^ ek&(ei^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = en
		eo = base.I32_rotl(R^do, n)
		ep = eo ^ ei&(em^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = ep
		eq = ej ^ em&(eo^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eq
		er = eo&(ej^b) ^ ek
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = er
		es = hw ^ hO
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = es
		et = base.I32_rotl(P^cE, l)
		eu = base.I32_rotl(dk^X, o)
		ev = base.I32_rotl(Y^cO, ao)
		ew = et ^ eu&(ev^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = ew
		ex = Q ^ b7
		ey = ex ^ ev&(et^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ey
		ez = base.I32_rotl(W^dA, n)
		eA = ev ^ ez&(eu^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eA
		eB = eu ^ ex&(ez^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = eB
		eC = et&(ex^b) ^ ez
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = eC
		eD = base.I32_rotl(X^cp, h)
		eE = base.I32_rotl(Q^cN, p)
		eF = base.I32_rotl(R^co, q)
		eG = eD ^ eE&(eF^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = eG
		eH = base.I32_rotl(Y^du, i)
		eI = base.I32_rotl(de^P, D)
		eJ = eH&(eI^b) ^ eE
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = eJ
		eK = eI&(eE^b) ^ eF
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eK
		eL = eI ^ eD&(eH^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = eL
		eM = eH ^ eF&(eD^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = eM
		eN = base.I32_rotl(S^cb, k)
		eO = base.I32_rotl(V^cW, p)
		eP = base.I32_rotl(W^cy, q)
		eQ = eN ^ eO&(eP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = eQ
		eR = base.I32_rotl(U^c8, e)
		eS = eR&(eO^b) ^ eP
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = eS
		eT = base.I32_rotl(T^dE, i)
		eU = eO ^ eT&(eR^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = eU
		eV = eN&(eT^b) ^ eR
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = eV
		eW = eP&(eN^b) ^ eT
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eW
		eX = base.I32_rotl(U^ca, g)
		eY = base.I32_rotl(X^c4, r)
		eZ = base.I32_rotl(T^cD, i)
		e0 = eX ^ eY&(eZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = e0
		e1 = base.I32_rotl(W^dh, j)
		e2 = e1&(eY^b) ^ eZ
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = e2
		e3 = base.I32_rotl(Q^dq, c)
		e4 = eY ^ e3&(e1^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = e4
		e5 = eX&(e3^b) ^ e1
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e5
		e6 = base.I32_rotl(Y^ct, ap)
		e7 = base.I32_rotl(R^c3, r)
		e8 = base.I32_rotl(S^cU, aq)
		e9 = e6 ^ e7&(e8^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = e9
		fa = base.I32_rotl(P^ck, g)
		fb = fa ^ e8&(e6^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fb
		fc = eZ&(eX^b) ^ e3
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fc
		fd = base.I32_rotl(V^dy, c)
		fe = fa&(fd^b) ^ e7
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fe
		ff = e8 ^ fd&(e7^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ff
		fg = e6&(fa^b) ^ fd
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fg
		hx = e5 ^ (eq ^ (d4 ^ dN) ^ eL)
		hy = ew ^ (eg ^ dV) ^ eS ^ e9
		Z = hx ^ hy
		fh = base.I32_rotl(Z^eA, d)
		hz = eG ^ (en ^ (d1 ^ dR)) ^ e0
		hA = ef ^ dU ^ eA ^ eU ^ ff
		aa = hz ^ base.I32_rotl(hA, c)
		fi = base.I32_rotl(aa^d6, d)
		hB = ep ^ (eb ^ dM) ^ eM ^ fc
		ab = hB ^ base.I32_rotl(hy, c)
		fj = dR ^ ab
		hC = fh&(fi^b) ^ fj
		*(*int32)(unsafe.Add(a, uint32(l0))) = hC
		fk = s + 24
		hP = *(*int32)(unsafe.Add(a, uint32(fk)))
		hD = ey ^ (ea ^ es) ^ eQ ^ fb
		ac = hx ^ base.I32_rotl(hD, c)
		fl = base.I32_rotl(fc^ac, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = fl ^ fi&(fj^b)
		ad = hA ^ hB
		fm = base.I32_rotl(eV^ad, ak)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fm ^ fj&(fl^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fl&(fm^b) ^ fh
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fm&(fh^b) ^ fi
		hE = eK ^ (el ^ (dL ^ d6)) ^ e2
		hF = eB ^ (ee ^ dX) ^ eV ^ fe
		ae = hE ^ base.I32_rotl(hF, c)
		fn = base.I32_rotl(er^ae, j)
		hG = eJ ^ (er ^ (d5 ^ dK)) ^ e4
		af = hD ^ hG
		fo = base.I32_rotl(eg^af, d)
		hH = eC ^ (eh ^ dW) ^ eW ^ fg
		ag = hE ^ hH
		fp = es ^ ag
		hI = fn&(fo^b) ^ fp
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hI
		*(*int32)(unsafe.Add(a, uint32(l0))) = hC ^ hP
		hQ = *(*int32)(unsafe.Add(a, uint32(fk)+4))
		fq = base.I32_rotl(ff^Z, g)
		fr = base.I32_rotl(ac^eb, f)
		ah = hG ^ base.I32_rotl(hH, c)
		fs = base.I32_rotl(dN^ah, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = fq ^ fr&(fs^b)
		ft = base.I32_rotl(af^eS, am)
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ft ^ fs&(fq^b)
		fu = base.I32_rotl(ey^ag, al)
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = fu ^ fq&(ft^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = fr ^ ft&(fu^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = fu&(fr^b) ^ fs
		ai = hF ^ hz
		fv = base.I32_rotl(fg^ai, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fv ^ fo&(fp^b)
		fw = base.I32_rotl(eL^ah, f)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fw ^ fp&(fv^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fv&(fw^b) ^ fn
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fw&(fn^b) ^ fo
		fx = base.I32_rotl(ab^e0, n)
		fy = base.I32_rotl(ae^d5, l)
		fz = base.I32_rotl(af^dV, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = fx ^ fy&(fz^b)
		fA = base.I32_rotl(eM^ac, o)
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = fA ^ fz&(fx^b)
		fB = base.I32_rotl(ad^eB, k)
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = fB ^ fx&(fA^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = fA&(fB^b) ^ fy
		*(*int32)(unsafe.Add(a, uint32(l0)+80)) = fB&(fy^b) ^ fz
		fC = base.I32_rotl(ae^e4, an)
		fD = base.I32_rotl(ai^eh, f)
		fE = base.I32_rotl(ad^dX, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = fC ^ fD&(fE^b)
		fF = base.I32_rotl(aa^eK, d)
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = fF ^ fE&(fC^b)
		fG = base.I32_rotl(ab^en, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = fG ^ fC&(fF^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = fD ^ fF&(fG^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fG&(fD^b) ^ fE
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hQ ^ hI
		fH = base.I32_rotl(ah^e5, i)
		fI = base.I32_rotl(ab^d1, q)
		fJ = base.I32_rotl(ai^dW, h)
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = fH ^ fI&(fJ^b)
		fK = base.I32_rotl(eU^Z, D)
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = fK ^ fJ&(fH^b)
		fL = base.I32_rotl(aa^el, p)
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fL ^ fH&(fK^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = fK&(fL^b) ^ fI
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = fJ ^ fL&(fI^b)
		fM = base.I32_rotl(ag^fb, n)
		fN = base.I32_rotl(Z^ef, l)
		fO = aa ^ dL
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = fM ^ fN&(fO^b)
		fP = base.I32_rotl(eW^ai, o)
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = fP ^ fO&(fM^b)
		fQ = base.I32_rotl(ah^eq, ao)
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = fQ ^ fM&(fP^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = fN ^ fP&(fQ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fQ&(fN^b) ^ fO
		fR = base.I32_rotl(ac^dM, k)
		fS = base.I32_rotl(af^ew, p)
		fT = base.I32_rotl(ag^ea, q)
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = fR ^ fS&(fT^b)
		fU = base.I32_rotl(ae^eJ, e)
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = fU&(fS^b) ^ fT
		fV = base.I32_rotl(ad^fe, i)
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = fS ^ fV&(fU^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = fR&(fV^b) ^ fU
		*(*int32)(unsafe.Add(a, uint32(l0)+156)) = fT&(fR^b) ^ fV
		fW = base.I32_rotl(ae^dK, g)
		fX = base.I32_rotl(ai^eC, r)
		fY = base.I32_rotl(ad^ee, i)
		*(*int32)(unsafe.Add(a, uint32(l0)+160)) = fW ^ fX&(fY^b)
		fZ = base.I32_rotl(ag^eQ, j)
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = fZ&(fX^b) ^ fY
		f0 = base.I32_rotl(aa^e2, c)
		*(*int32)(unsafe.Add(a, uint32(l0)+176)) = fX ^ f0&(fZ^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+184)) = fW&(f0^b) ^ fZ
		*(*int32)(unsafe.Add(a, uint32(l0)+192)) = fY&(fW^b) ^ f0
		f1 = base.I32_rotl(af^e9, c)
		f2 = base.I32_rotl(ah^d4, ap)
		f3 = base.I32_rotl(Z^dU, g)
		*(*int32)(unsafe.Add(a, uint32(l0)+196)) = f1 ^ f2&(f3^b)
		f4 = base.I32_rotl(ab^eG, r)
		*(*int32)(unsafe.Add(a, uint32(l0)+188)) = f4 ^ f3&(f1^b)
		f5 = base.I32_rotl(ac^ep, aq)
		*(*int32)(unsafe.Add(a, uint32(l0)+180)) = f5 ^ f1&(f4^b)
		*(*int32)(unsafe.Add(a, uint32(l0)+172)) = f4&(f5^b) ^ f2
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f5&(f2^b) ^ f3
		hR = *(*int32)(unsafe.Add(a, uint32(fk)+8))
		if hR != 255 {
			s = s + 32
			continue
		}
		break
		break
	}
	m.StepsLeft = aj
	return
}
func Fn16911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, hW, d, c, p, l, bT, ad, bU, eP, eQ, q, bV, ae, eR, dn int32
	var bW, do, bX, dp, v, bY, af, eS, eT, N, r, eU, n, dq, dr, hX int32
	var eV, eW, O, ds, dt, eX, du, hY, w, bZ, ag, b0, x, b1, ah, eY int32
	var eZ, hZ, h0, e0, dv, dw, h1, e1, e2, P, dx, dy, e3, dz, h2, y int32
	var b2, ai, b3, z, b4, aj, e4, aO, e5, ak, e, dA, e6, e7, b5, b6 int32
	var h3, W, dB, dC, aP, e8, h4, k, bi, e9, bj, b7, h5, fa, fb, b8 int32
	var b9, Q, bk, fc, fd, bl, ca, h6, fe, ff, cb, al, fg, dD, cc, aQ int32
	var cd, fh, bm, ce, h7, fi, fj, cf, cg, A, ch, fk, fl, bn, ci, h8 int32
	var fm, fn, cj, aR, bo, fo, am, ck, fp, fq, fr, aS, cl, h9, fs, dE int32
	var dF, ia, dG, cm, dH, ft, bp, aT, fu, fv, fw, fx, dI, fy, dJ, bq int32
	var ib, aU, fz, aV, ic, br, cn, fA, dK, aW, co, id, fB, fC, cp, an int32
	var fD, aX, dL, B, cq, ao, dM, dN, g, fE, dO, fF, aY, dP, ie, fG int32
	var cr, ig, h, dQ, fH, dR, ap, cs, fI, fJ, fK, bs, ct, ih, dS, dT int32
	var fL, fM, i, j, s, X, cu, dU, dV, t, cv, ii, cw, ij, ik, il int32
	var fN, fO, dW, C, cx, aq, cy, im, cz, Y, dX, fP, dY, fQ, fR, fS int32
	var bt, fT, fU, cA, dZ, cB, d0, d1, fV, ar, cC, in, fW, fX, aZ, as int32
	var fY, fZ, f0, d2, f1, io, d3, cD, d4, d5, f2, D, f3, cE, ip, iq int32
	var ir, f4, f5, at, au, d6, E, cF, av, cG, cH, f6, f7, a0, aw, f8 int32
	var a1, f9, ga, gb, ax, cI, gc, gd, ge, bu, bv, is, d7, gf, cJ, gg int32
	var gh, d8, gi, gj, bw, gk, d9, gl, bx, ay, cK, it, gm, gn, by, bz int32
	var gp, bA, gq, cL, gr, gs, gt, a2, ea, eb, gu, cM, ec, bB, cN, cO int32
	var iu, iv, iw, bC, F, cP, az, cQ, G, gv, cR, aA, cS, ed, Z, ee int32
	var gw, gx, cT, bD, ix, ef, gy, bE, iy, eg, eh, cU, gz, a3, ei, gA int32
	var cV, ej, cW, ek, gB, el, bF, aB, bG, iz, bH, R, gC, em, iA, gD int32
	var a4, aC, en, cX, gE, gF, aD, aa, aE, bI, cY, a5, gG, eo, a6, gH int32
	var bJ, a7, gI, gJ, gK, gL, gM, gN, ep, gO, eq, bK, iB, a8, gP, gQ int32
	var gR, a9, iC, bL, gS, gT, gU, er, gV, bM, ba, gW, gX, gY, gZ, g0 int32
	var g1, es, g2, et, bN, iD, bb, g3, g4, g5, bc, iE, bO, iF, g6, g7 int32
	var g8, eu, ev, ew, bP, ex, cZ, ey, c0, ez, eA, eB, c1, bQ, c2, S int32
	var g9, eC, iG, ha, bd, aF, hb, eD, hc, hd, he, hf, T, hg, aG, u int32
	var bR, iH, hh, c3, hi, hj, hk, eE, hl, c4, hm, hn, c5, eF, c6, c7 int32
	var ho, hp, eG, hq, be, hr, hs, H, c8, aH, ht, c9, I, da, aI, ab int32
	var J, db, aJ, dc, K, hu, dd, aK, de, bf, bg, hv, iI, df, dg, eH int32
	var hw, hx, bh, aL, iJ, hy, aM, U, hz, dh, hA, iK, eI, iL, hB int32
	var iM, iN, iO, iP, iQ, iR, iS, hC, iT, iU, hD, hE, iV, hF, di, hG float64
	var eJ, hH, bS, iW, iX, hI, iY, iZ, i0, i1, i2, i3, i4, i5, i6, hJ float64
	var hK, hL, i7, f float64
	var L, eK, V, dj, dk, hM, aN, hN, ac, hO, eL, hP, dl, hQ, hR, eM int64
	var eN, hS, eO, hT, hU, hV, dm, i8 int64
	o = 0
	hW = m.G0
	d = hW - 848
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = l1
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	c = l2 + l1
	*(*int32)(unsafe.Add(a, uint32(d)+840)) = c
	if l2 == o {
		goto bc
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&24 == 0 {
		goto bd
	}
	if 128 <= p {
		goto be
	}
	if 33 <= uint32(p) {
		ad = 0
		goto d
	}
	ad = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(p)) % 64)))
d:
	if ad&1 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = l1
bd:
	dn = p
	bW = l1
bg:
	switch dn&255 - 43 {
	case 0, 2:
		goto bh
	default:
		N = bW
		r = o
	}
bi:
	eU = l & 64
	n = l & 4
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dq != 0 {
		goto bj
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if eZ == 0 {
		goto bk
	}
	if eU != 0 {
		goto ao
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	dv = eZ
	dw = h0
bl:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if h1 != dw {
		aO = dw
		goto M
	}
	e1 = 1
	e2 = N + e1
	P = e2
	dx = dv + e1
	dy = e2
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if e3 == 0 {
		goto bn
	}
	if P != c {
		goto bo
	}
bp:
	iT = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iT
a:
	m.G0 = d + 848
	m.StepsLeft = b
	return f
bc:
	iM = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	f = iM
	goto a
bf:
	bU = o
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU != l2-1 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	iN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	f = iN
	goto a
be:
	bT = 1
	if p <= 8191 {
		goto bs
	}
	switch p + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ad = bT
		goto d
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ap
	default:
	}
	if base.B2i32(p == 12288)|base.B2i32(p == 65279) != 0 {
		ad = bT
		goto d
	}
ap:
	ad = 0
	goto d
bs:
	if base.B2i32(p == 160)|base.B2i32(p == 5760) != 0 {
		ad = bT
		goto d
	}
	if p != 6158 {
		goto ap
	}
	ad = bT
	goto d
bt:
	eR = eQ + l1
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = eR
	if l&8 != 0 {
		dn = q
		bW = eR
		goto bg
	}
	iO = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iO
	goto a
br:
	eP = 1
	eQ = bU + eP
	q = int32(*(*int8)(unsafe.Add(a, uint32(bU+l1+eP))))
	if 128 <= q {
		goto bu
	}
	if 33 <= uint32(q) {
		ae = 0
		goto e
	}
	ae = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(q)) % 64)))
e:
	if ae&1 != 0 {
		bU = eQ
		goto bq
	}
	goto bt
bu:
	bV = 1
	if q <= 8191 {
		goto bv
	}
	switch q + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ae = bV
		goto e
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aq
	default:
	}
	if base.B2i32(q == 12288)|base.B2i32(q == 65279) != 0 {
		ae = bV
		goto e
	}
aq:
	ae = 0
	goto e
bv:
	if base.B2i32(q == 160)|base.B2i32(q == 5760) != 0 {
		ae = bV
		goto e
	}
	if q != 6158 {
		goto aq
	}
	ae = bV
	goto e
bh:
	do = bW + 1
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = do
	if c != do {
		goto bw
	}
bx:
	iP = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iP
	goto a
by:
	eT = 0
	if l&32|base.B2i32(bX == eT) == eT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dp
	N = dp
	r = base.B2i32(dn == 45)
	goto bi
bw:
	bX = 0
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = bX + do
	v = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	if 128 <= v {
		goto bB
	}
	if 33 <= uint32(v) {
		af = 0
		goto f
	}
	af = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(v)) % 64)))
f:
	if af&1 == 0 {
		goto by
	}
	eS = bX + 1
	if l1+l2+(bW^-1) != eS {
		bX = eS
		goto bA
	}
	goto bx
bB:
	bY = 1
	if v <= 8191 {
		goto bC
	}
	switch v + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		af = bY
		goto f
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ar
	default:
	}
	if base.B2i32(v == 12288)|base.B2i32(v == 65279) != 0 {
		af = bY
		goto f
	}
ar:
	af = 0
	goto f
bC:
	if base.B2i32(v == 160)|base.B2i32(v == 5760) != 0 {
		af = bY
		goto f
	}
	if v != 6158 {
		goto ar
	}
	af = bY
	goto f
bz:
	iQ = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iQ
	goto a
bD:
	i7 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = i7
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(l3))) = hB - l1
	if r != 0 {
		goto bE
	}
	hL = float64(0)
bF:
	f = hL
	goto a
c:
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(d+48+U))) = uint8(hz)
	dh = U
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dh <= 0 {
		eI = hz
		goto bH
	}
	hA = dh - 1
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(dh+(d+47)))))
	if iK == 48 {
		dh = hA
		goto bG
	}
	eI = hA + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eI
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 48
	i8 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i8
	m.StepsLeft = b - 1
	hJ = Fn16910(m, d+8, U-eI+aM)
	a = m.M
	b = m.StepsLeft
	iL = *(*int32)(unsafe.Add(a, uint32(d)+844))
	*(*int32)(unsafe.Add(a, uint32(l3))) = iL - l1
	if r != 0 {
		goto bI
	}
	hK = hJ
bJ:
	f = hK
	goto a
g:
	iJ = 49
	*(*uint8)(unsafe.Add(a, uint32(d+48+aL))) = uint8(iJ)
	hy = 1
	aM = bh - hy
	U = aL + hy
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = hw
	hx = c1 + aa
	if c2&1 == 0 {
		aM = hx
		U = bQ
		goto c
	}
	bh = hx
	aL = bQ
	goto g
h:
	i6 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = i6
	goto a
M:
	e5 = l & 16
	if aO != 48 {
		goto bK
	}
	ak = N + 1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	if e == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = ak
	if ak == c {
		goto bM
	}
	dA = N + 2
	if dA == c {
		b6 = ak
		goto N
	}
	e6 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if e6 != e {
		W = ak
		dB = e6
		goto au
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(dA))))
	if base.B2i32(57 < uint32(e7))|base.B2i32(9 < uint32(e7-48)) != 0 {
		b6 = ak
		goto N
	}
	b5 = dA
bN:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = b5
	if b5 != c {
		b6 = b5
		goto N
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	if r != 0 {
		goto bO
	}
	hE = float64(0)
bP:
	f = hE
	goto a
ao:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e0 != 0 {
		dv = e0
		dw = dr
		goto bl
	}
	aO = dr
	goto M
bj:
	if eU != 0 {
		goto ao
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	if dr != hX {
		goto bQ
	}
	eV = 1
	eW = N + eV
	O = eW
	ds = dq + eV
	dt = eW
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if eX == 0 {
		goto bS
	}
	if O != c {
		goto bT
	}
bU:
	iR = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iR
	goto a
bS:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = O
	if l&20|base.B2i32(O == c) == 0 {
		goto bV
	}
	if n|base.B2i32(O == c) != 0 {
		goto bW
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if 128 <= w {
		goto bX
	}
	if 33 <= uint32(w) {
		ag = 0
		goto i
	}
	ag = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(w)) % 64)))
i:
	if ag&1 == 0 {
		goto h
	}
	b0 = O + 1
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 != c {
		goto bZ
	}
	eY = l1 + l2
b0:
	*(*int32)(unsafe.Add(a, uint32(l3))) = eY - l1
	if r != 0 {
		goto b1
	}
	hC = math.Float64frombits(uint64(0x7ff0000000000000))
b2:
	f = hC
	goto a
bT:
	du = 1
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if eX == hY {
		O = O + du
		ds = ds + du
		dt = dt + du
		goto bR
	}
	goto bU
bV:
	iS = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iS
	goto a
bW:
	eY = dt
	goto b0
bX:
	bZ = 1
	if w <= 8191 {
		goto b3
	}
	switch w + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ag = bZ
		goto i
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto av
	default:
	}
	if base.B2i32(w == 12288)|base.B2i32(w == 65279) != 0 {
		ag = bZ
		goto i
	}
av:
	ag = 0
	goto i
b3:
	if base.B2i32(w == 160)|base.B2i32(w == 5760) != 0 {
		ag = bZ
		goto i
	}
	if w != 6158 {
		goto av
	}
	ag = bZ
	goto i
bZ:
	x = int32(*(*int8)(unsafe.Add(a, uint32(b0))))
	if 128 <= x {
		goto b4
	}
	if 33 <= uint32(x) {
		ah = 0
		goto j
	}
	ah = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(x)) % 64)))
j:
	if ah&1 != 0 {
		b0 = b0 + 1
		goto bY
	}
	goto h
b4:
	b1 = 1
	if x <= 8191 {
		goto b5
	}
	switch x + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ah = b1
		goto j
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aw
	default:
	}
	if base.B2i32(x == 12288)|base.B2i32(x == 65279) != 0 {
		ah = b1
		goto j
	}
aw:
	ah = 0
	goto j
b5:
	if base.B2i32(x == 160)|base.B2i32(x == 5760) != 0 {
		ah = b1
		goto j
	}
	if x != 6158 {
		goto aw
	}
	ah = b1
	goto j
b1:
	hC = math.Float64frombits(uint64(0xfff0000000000000))
	goto b2
bk:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aO = hZ
	goto M
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = P
	if l&20|base.B2i32(P == c) == 0 {
		goto b6
	}
	if n|base.B2i32(P == c) != 0 {
		goto b7
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if 128 <= y {
		goto b8
	}
	if 33 <= uint32(y) {
		ai = 0
		goto k
	}
	ai = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(y)) % 64)))
k:
	if ai&1 == 0 {
		goto h
	}
	b3 = P + 1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b3 != c {
		goto ca
	}
	e4 = l1 + l2
cb:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e4 - l1
	if r != 0 {
		goto cc
	}
	hD = math.Float64frombits(uint64(0x7ff8000000000000))
cd:
	f = hD
	goto a
bo:
	dz = 1
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if e3 == h2 {
		P = P + dz
		dx = dx + dz
		dy = dy + dz
		goto bm
	}
	goto bp
b6:
	iU = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iU
	goto a
b7:
	e4 = dy
	goto cb
b8:
	b2 = 1
	if y <= 8191 {
		goto ce
	}
	switch y + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ai = b2
		goto k
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ax
	default:
	}
	if base.B2i32(y == 12288)|base.B2i32(y == 65279) != 0 {
		ai = b2
		goto k
	}
ax:
	ai = 0
	goto k
ce:
	if base.B2i32(y == 160)|base.B2i32(y == 5760) != 0 {
		ai = b2
		goto k
	}
	if y != 6158 {
		goto ax
	}
	ai = b2
	goto k
ca:
	z = int32(*(*int8)(unsafe.Add(a, uint32(b3))))
	if 128 <= z {
		goto cf
	}
	if 33 <= uint32(z) {
		aj = 0
		goto l
	}
	aj = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(z)) % 64)))
l:
	if aj&1 != 0 {
		b3 = b3 + 1
		goto b9
	}
	goto h
cf:
	b4 = 1
	if z <= 8191 {
		goto cg
	}
	switch z + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aj = b4
		goto l
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ay
	default:
	}
	if base.B2i32(z == 12288)|base.B2i32(z == 65279) != 0 {
		aj = b4
		goto l
	}
ay:
	aj = 0
	goto l
cg:
	if base.B2i32(z == 160)|base.B2i32(z == 5760) != 0 {
		aj = b4
		goto l
	}
	if z != 6158 {
		goto ay
	}
	aj = b4
	goto l
cc:
	hD = math.Float64frombits(uint64(0xfff8000000000000))
	goto cd
O:
	if eH&1 == 0 {
		aM = df
		U = dg
		goto c
	}
	bh = df
	aL = dg
	goto g
az:
	df = hr + aa
	dg = u
	eH = bR
	goto O
m:
	hv = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hv
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	i4 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	i5 = Fn16914(m, d+40, hv+bg, r, iI, base.B2i32(n != 0), i4, d+47)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = bf - l1
	f = i5
	goto a
ch:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = a4
	if bH == 0 {
		df = bF
		dg = aB
		eH = bG
		goto O
	}
	bf = c
	bg = aB
	goto m
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = cX
	cY = 0
	a5 = base.B2i32(aD != cY) & gF
	if gE&255 == 46 {
		goto ci
	}
	T = cX
	hg = aD
	aG = cY
	u = aE
	bR = bI
cj:
	if hg|(base.B2i32(aO == 48)|aG) == 0 {
		goto ck
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if iH|32 == 101 {
		goto cl
	}
	be = T
	hr = aG
cm:
	if l&20|base.B2i32(be == c) != 0 {
		goto cn
	}
	i2 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = i2
	goto a
aB:
	if 9 < uint32((cU-48)&255) {
		goto co
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	a3 = eg
	ei = cU
	gA = eh
	cV = 0
	ej = o
	cW = o
	ek = o
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV <= 771 {
		goto cq
	}
	el = cV
	bF = ej + 1
	aB = cW
	bG = ek | base.B2i32(ei&255 != 48)
cr:
	if gA&1 != 0 {
		goto cs
	}
	bH = 0
ct:
	if gz == 0 {
		goto cu
	}
	R = a3 + 1
	gC = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	if 57 < uint32(gC) {
		goto cv
	}
	if 9 < uint32(gC-48) {
		goto cw
	}
	if c == R {
		goto cx
	}
	em = a3 + 2
	if c == em {
		aC = R
		goto y
	}
	iA = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if gz != iA {
		aC = R
		goto y
	}
	gD = int32(*(*int8)(unsafe.Add(a, uint32(em))))
	if 57 < uint32(gD) {
		aC = R
		goto y
	}
	if 9 < uint32(gD-48) {
		aC = R
		goto y
	}
	a4 = em
P:
	if a4 == c {
		goto ch
	}
	aC = a4
y:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if uint32((en-48)&255) < 10 {
		a3 = aC
		ei = en
		gA = bH
		cV = el
		ej = bF
		cW = aB
		ek = bG
		goto cp
	}
	cX = aC
	gE = en
	gF = bH
	aD = el
	aa = bF
	aE = aB
	bI = bG
	goto aA
bK:
	eg = N
	eh = 0
	cU = aO
	goto aB
au:
	if l&129 != 0 {
		goto cy
	}
	if dB&255 != 48 {
		bE = W
		goto aC
	}
cz:
	ed = W
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = ed + 1
	if e == 0 {
		goto cB
	}
	if Z == c {
		goto cC
	}
	ee = ed + 2
	if c == ee {
		goto cD
	}
	gw = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if e != gw {
		goto cE
	}
	gx = int32(*(*int8)(unsafe.Add(a, uint32(ee))))
	if 57 < uint32(gx) {
		goto cF
	}
	if 9 < uint32(gx-48) {
		bD = Z
		goto Q
	}
	cT = ee
cG:
	if cT == c {
		hB = cT
		goto as
	}
	bD = cT
Q:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	ef = bD
	gy = ix
cH:
	if gy&255 == 48 {
		ed = ef
		goto cA
	}
	bE = ef
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bE
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	eg = bE
	eh = int32(uint32(l&2) >> 1)
	cU = iy
	goto aB
N:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	W = b6
	dB = h3
	goto au
bL:
	b5 = ak
	goto bN
bO:
	hE = math.Float64frombits(uint64(0x8000000000000000))
	goto bP
cy:
	dC = dB & 255
	if dC == 48 {
		goto cz
	}
	if base.B2i32(dC != 120)&base.B2i32(dC != 88) != 0 {
		bE = W
		goto aC
	}
	aP = W + 1
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = aP
	if c == aP {
		goto cI
	}
	if l&128 != 0 {
		goto cJ
	}
cK:
	fE = 0
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if base.B2i32(uint32(dO) < 64)&base.B2i32(uint32(base.I32_extend8_s(dO)-48) < 10) != 0 {
		aY = fE
		goto aD
	}
	fF = dO - 65
	if base.B2i32(38 <= uint32(fF&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(270582939711))>>(uint(base.I64_extend_i32_u(fF))%64)))&1 == 0) != 0 {
		goto bD
	}
	aY = fE
aD:
	dP = 0
	ie = base.B2i32(n != dP)
	hF = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	fG = 48
	cr = d + fG
	ig = 1
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(ig)
	h = d + 844
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if fH == fG {
		goto cL
	}
	fL = dQ
	fM = fH
cM:
	i = fL
	j = fM
	s = 0
	X = dP
	L = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = base.I32_extend8_s(j)
	dU = cu - 48
	if base.B2i32(63 < cu)|base.B2i32(9 < uint32(dU)) == 0 {
		goto cN
	}
	if 97 <= cu {
		goto cO
	}
	if 5 < uint32((j-65)&255) {
		goto aE
	}
	eK = base.I64_extend_i32_u(j)&255 - 55
aF:
	if X != 0 {
		goto cP
	}
	Y = s
cQ:
	V = eK + L<<4
	dX = base.I32_wrap_i64(V >> 53)
	if dX != 0 {
		goto cR
	}
	if e == 0 {
		goto cS
	}
	D = i + 1
	f3 = 255
	if base.B2i32(uint32(j&f3) < 64)&base.B2i32(uint32(dU) < 10)|(base.B2i32(uint32((j-65)&f3) < 6)|base.B2i32(96 < cu)) == 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D == c {
		goto cU
	}
	cE = i + 2
	if c == cE {
		goto cV
	}
	iq = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if iq != e {
		goto cW
	}
	f4 = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	f5 = f4 & 255
	if base.B2i32(uint32(f5) < 64)&base.B2i32(uint32(f4-48) < 10) != 0 {
		at = cE
		goto z
	}
	switch f5 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		at = cE
		goto z
	default:
		bB = D
		cN = Y
		cO = X
		dm = V
	}
R:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	i = bB
	j = iu
	s = cN
	X = cO
	L = dm
	goto n
cI:
	iV = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iV
	goto a
cJ:
	e8 = 0
	h4 = m.G0
	k = h4 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aP
	bi = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	e9 = 255
	if base.B2i32(uint32(bi&e9) <= 63)&base.B2i32(uint32(bi-48) < 10)|base.B2i32(uint32((bi-97)&e9) < 6) == e8 {
		goto cX
	}
	if e == 0 {
		goto aG
	}
cY:
	bj = W + 2
	if c == bj {
		goto cZ
	}
	b7 = W + 3
	if b7 == c {
		b9 = bj
		goto S
	}
	h5 = int32(*(*int8)(unsafe.Add(a, uint32(bj))))
	if h5 != e {
		b9 = bj
		goto S
	}
	fa = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	fb = fa & 255
	if base.B2i32(uint32(fb) < 64)&base.B2i32(uint32(fa-48) < 10) != 0 {
		b8 = b7
		goto T
	}
	switch fb - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		b8 = b7
		goto T
	default:
		b9 = bj
	}
S:
	Q = b9
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if base.B2i32(uint32(bk) <= 63)&base.B2i32(uint32(base.I32_extend8_s(bk)-48) < 10) == 0 {
		goto c0
	}
	if e == 0 {
		goto aH
	}
c1:
	bl = Q + 1
	if c == bl {
		goto c2
	}
	ca = Q + 2
	if c == ca {
		Q = bl
		goto A
	}
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	if h6 != e {
		Q = bl
		goto A
	}
	fe = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	ff = fe & 255
	if base.B2i32(uint32(ff) < 64)&base.B2i32(uint32(fe-48) < 10) != 0 {
		cb = ca
		goto U
	}
	switch ff - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cb = ca
		goto U
	default:
		Q = bl
		goto A
	}
b:
	m.G0 = k + 16
	if g != 0 {
		aY = 1
		goto aD
	}
	goto cK
aI:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = al
	if fg&255 == 46 {
		goto c3
	}
	if dD != 0 {
		aR = al
		goto V
	}
	g = 0
	goto b
T:
	if b8 != c {
		b9 = b8
		goto S
	}
	g = 0
	goto b
aG:
	b8 = W + 2
	goto T
c4:
	if e != 0 {
		goto cY
	}
	goto aG
cX:
	if uint32((bi-65)&255) <= 5 {
		goto c4
	}
	al = aP
	fg = bi
	dD = o
	goto aI
cZ:
	g = 0
	goto b
c5:
	g = 0
	goto b
U:
	if cb != c {
		Q = cb
		goto A
	}
	goto c5
aH:
	cb = Q + 1
	goto U
c0:
	fc = 255
	fd = 6
	if base.B2i32(uint32((bk-97)&fc) < uint32(fd))|base.B2i32(uint32((bk-65)&fc) < uint32(fd)) == 0 {
		goto c6
	}
	if e != 0 {
		goto c1
	}
	goto aH
c6:
	al = Q
	fg = bk
	dD = 1
	goto aI
c2:
	g = 0
	goto b
V:
	bo = 0
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if fo|32 != 112 {
		g = bo
		goto b
	}
	if e == 0 {
		goto c7
	}
	am = aR + 1
	if 5 < uint32((fo-97)&255) {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	if am == c {
		g = bo
		goto b
	}
	ck = aR + 2
	if ck == c {
		cl = am
		goto aJ
	}
	fp = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if fp != e {
		fs = am
		dE = fp
		goto c9
	}
	fq = int32(*(*int8)(unsafe.Add(a, uint32(ck))))
	fr = fq & 255
	if base.B2i32(uint32(fr) < 64)&base.B2i32(uint32(fq-48) < 10) != 0 {
		aS = ck
		goto B
	}
	switch fr - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		aS = ck
		goto B
	default:
		cl = am
	}
aJ:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	fs = cl
	dE = h9
c9:
	switch dE&255 - 43 {
	case 0, 2:
		goto da
	default:
		dG = dE
	}
db:
	if base.B2i32(57 < uint32(dG&255))|base.B2i32(9 < uint32(base.I32_extend8_s(dG)-48)) != 0 {
		g = bo
		goto b
	}
	cm = 1
	dH = k + 8
	ft = k + 12
	bp = *(*int32)(unsafe.Add(a, uint32(dH)))
	if e == 0 {
		goto dc
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	fu = 64
	if base.B2i32(uint32(aT-48) <= 9)&base.B2i32(uint32(aT) < uint32(fu)) != 0 {
		goto aK
	}
	fv = 0
	fw = 0
	if base.B2i32(fv|base.B2i32(aT < 97) == fw)&base.B2i32(uint32(aT) < 103)|base.B2i32(fv|base.B2i32(aT < 65) == fw)&base.B2i32(uint32(aT) < 71) != 0 {
		goto aK
	}
	aV = bp + 1
C:
	*(*int32)(unsafe.Add(a, uint32(dH))) = aV
	ic = *(*int32)(unsafe.Add(a, uint32(ft)))
	br = base.B2i32(aV == ic)
D:
	if br != 0 {
		g = cm
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fA = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	if 57 < uint32(fA) {
		goto dd
	}
	if 9 < uint32(fA-48) {
		goto de
	}
	dK = cn
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = dK + 1
	if e == 0 {
		goto dg
	}
	if aW == c {
		g = cm
		goto b
	}
	co = dK + 2
	if co == c {
		an = aW
		goto W
	}
	id = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	if id != e {
		an = aW
		goto W
	}
	fB = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	fC = fB & 255
	if base.B2i32(uint32(fC) < 64)&base.B2i32(uint32(fB-48) < 10) != 0 {
		cp = co
		goto X
	}
	switch fC - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cp = co
		goto X
	default:
		an = aW
	}
W:
	fD = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	if 57 < uint32(fD) {
		aX = an
		goto Y
	}
	if uint32(fD-48) < 10 {
		dK = an
		goto df
	}
	aX = an
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aX
	if base.B2i32(n != e8)|base.B2i32(aX == c) != 0 {
		g = cm
		goto b
	}
	dL = aX
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(dL))))
	if 128 <= B {
		goto di
	}
	if 33 <= uint32(B) {
		ao = 0
		goto o
	}
	ao = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(B)) % 64)))
o:
	dM = ao & 1
	if dM == 0 {
		g = dM
		goto b
	}
	dN = dL + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dN
	if dN != c {
		dL = dN
		goto dh
	}
	g = dM
	goto b
E:
	A = cg
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(63 < uint32(ch))|base.B2i32(10 <= uint32(base.I32_extend8_s(ch)-48)) == 0 {
		goto dj
	}
	fk = 255
	fl = 6
	if base.B2i32(uint32(fl) <= uint32((ch-97)&fk))&base.B2i32(uint32(fl) <= uint32((ch-65)&fk)) != 0 {
		goto dk
	}
	if e != 0 {
		goto aL
	}
dl:
	cj = A + 1
aM:
	if c != cj {
		A = cj
		goto F
	}
	g = aQ
	goto b
Z:
	if c == cf {
		g = aQ
		goto b
	}
	cg = cf
	goto E
aN:
	cf = al + 2
	goto Z
c3:
	cc = al + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cc
	aQ = 0
	if cc == c {
		g = aQ
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	fh = base.I32_extend8_s(cd)
	if base.B2i32(uint32(fh-48) < 10)&base.B2i32(uint32(cd) <= 63)|base.B2i32(uint32((cd-97)&255) < 6) == 0 {
		goto dm
	}
	if e == 0 {
		goto aN
	}
dn:
	bm = al + 2
	if bm == c {
		g = aQ
		goto b
	}
	ce = al + 3
	if ce == c {
		cg = bm
		goto E
	}
	h7 = int32(*(*int8)(unsafe.Add(a, uint32(bm))))
	if h7 != e {
		cg = bm
		goto E
	}
	fi = int32(*(*int8)(unsafe.Add(a, uint32(ce))))
	fj = fi & 255
	if base.B2i32(uint32(fj) < 64)&base.B2i32(uint32(fi-48) < 10) != 0 {
		cf = ce
		goto Z
	}
	switch fj - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cf = ce
		goto Z
	default:
		cg = bm
		goto E
	}
do:
	if dD != 0 {
		aR = cc
		goto V
	}
	g = aQ
	goto b
dm:
	if base.B2i32(fh < 65)|base.B2i32(70 < uint32(cd)) != 0 {
		goto do
	}
	if e != 0 {
		goto dn
	}
	goto aN
aL:
	bn = A + 1
	if bn == c {
		g = aQ
		goto b
	}
	ci = A + 2
	if ci == c {
		A = bn
		goto F
	}
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	if h8 != e {
		A = bn
		goto F
	}
	fm = int32(*(*int8)(unsafe.Add(a, uint32(ci))))
	fn = fm & 255
	if base.B2i32(uint32(fn) < 64)&base.B2i32(uint32(fm-48) < 10) != 0 {
		cj = ci
		goto aM
	}
	switch fn - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cj = ci
		goto aM
	default:
		A = bn
		goto F
	}
dk:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	aR = A
	goto V
dj:
	if e == 0 {
		goto dl
	}
	goto aL
B:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aS
	if aS == c {
		g = bo
		goto b
	}
	cl = aS
	goto aJ
c7:
	aS = aR + 1
	goto B
c8:
	aS = am
	goto B
da:
	dF = fs + 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dF
	if dF == c {
		g = bo
		goto b
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	dG = ia
	goto db
dc:
	aV = bp + 1
	goto C
aK:
	fx = 1
	dI = bp + fx
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	fy = *(*int32)(unsafe.Add(a, uint32(ft)))
	if dI == fy {
		br = fx
		goto D
	}
	dJ = 0
	bq = bp + 2
	if bq == fy {
		br = dJ
		goto D
	}
	ib = int32(*(*int8)(unsafe.Add(a, uint32(dI))))
	if ib != e {
		br = dJ
		goto D
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	if base.B2i32(uint32(aU-48) <= 9)&base.B2i32(uint32(aU) < uint32(fu)) != 0 {
		aV = bq
		goto C
	}
	fz = 0
	if base.B2i32(fz|base.B2i32(aU < 97) == 0)&base.B2i32(uint32(aU) < 103) != 0 {
		aV = bq
		goto C
	}
	if fz|base.B2i32(aU < 65)|base.B2i32(71 <= uint32(aU)) != 0 {
		br = dJ
		goto D
	}
	aV = bq
	goto C
dd:
	aX = cn
	goto Y
de:
	aX = cn
	goto Y
X:
	if c != cp {
		an = cp
		goto W
	}
	g = cm
	goto b
dg:
	cp = aW
	goto X
di:
	cq = 1
	if B <= 8191 {
		goto dp
	}
	switch B + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ao = cq
		goto o
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aO
	default:
	}
	if base.B2i32(B == 12288)|base.B2i32(B == 65279) != 0 {
		ao = cq
		goto o
	}
aO:
	ao = 0
	goto o
dp:
	if base.B2i32(B == 160)|base.B2i32(B == 5760) != 0 {
		ao = cq
		goto o
	}
	if B != 6158 {
		goto aO
	}
	ao = cq
	goto o
G:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if iw != 0 {
		f = bS
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+844))
	if base.B2i32(e5 == 0)|base.B2i32(bC == c) != 0 {
		cS = bC
		goto aa
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(bC))))
	if 128 <= F {
		goto dq
	}
	if 33 <= uint32(F) {
		az = 0
		goto p
	}
	az = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(F)) % 64)))
p:
	if az&1 == 0 {
		cS = bC
		goto aa
	}
	cQ = bC + 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cQ == c {
		cS = l1 + l2
		goto aa
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(cQ))))
	gv = cQ + 1
	if 128 <= G {
		goto ds
	}
	if 33 <= uint32(G) {
		aA = 0
		goto q
	}
	aA = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(G)) % 64)))
q:
	if aA&1 != 0 {
		cQ = gv
		goto dr
	}
	cS = gv - 1
aa:
	*(*int32)(unsafe.Add(a, uint32(l3))) = cS - l1
	f = bS
	goto a
aP:
	iv = 0
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(iv)
	if r != 0 {
		goto dt
	}
	hH = float64(0)
du:
	bS = hH
	goto G
cL:
	dR = dQ
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = dR + 1
	if e == 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap == c {
		goto aP
	}
	cs = dR + 2
	if c == cs {
		goto dx
	}
	fI = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if e != fI {
		goto dy
	}
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(cs))))
	fK = fJ & 255
	if base.B2i32(uint32(fK) < 64)&base.B2i32(uint32(fJ-48) < 10) != 0 {
		bs = cs
		goto ab
	}
	switch fK - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bs = cs
		goto ab
	default:
		ct = ap
	}
aQ:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	dS = ct
	dT = ih
dz:
	if dT&255 == 48 {
		dR = dS
		goto dv
	}
	fL = dS
	fM = dT
	goto cM
ab:
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs == c {
		goto aP
	}
	ct = bs
	goto aQ
dw:
	bs = ap
	goto ab
dx:
	ct = ap
	goto aQ
dy:
	dS = ap
	dT = fI
	goto dz
ac:
	bS = eJ
	goto G
aR:
	if ac != 0 {
		goto dA
	}
	gr = 0
dB:
	if gr == 0 {
		goto dC
	}
	if 9007199254740992 <= uint64(ac) {
		goto dD
	}
	a2 = cL
	dl = ac
dE:
	if 971 < a2 {
		di = math.Float64frombits(uint64(0x7ff0000000000000))
		goto aS
	}
	if a2 < -1074 {
		di = float64(0)
		goto aS
	}
	hQ = dl & 4503599627370496
	hR = 0
	if base.B2i32(a2 == -1074)|base.B2i32(hQ != hR) == 0 {
		goto dF
	}
	cM = a2
	ec = base.B2i32(hQ == hR)
	eO = dl
aT:
	hT = base.I64_extend_i32_u(cM+1075) << 52
	if ec&1 != 0 {
		goto dG
	}
	hU = hT
dH:
	if cM == -1074 {
		goto dI
	}
	hV = hT
dJ:
	di = base.F64_reinterpret_i64(eO&4503599627370495 | hV)
aS:
	if r != 0 {
		goto dK
	}
	hG = di
dL:
	eJ = hG
	goto ac
aU:
	if e == 0 {
		goto dM
	}
	ga = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	gb = ga & 255
	if base.B2i32(uint32(gb) < 64)&base.B2i32(uint32(ga-48) < 10) != 0 {
		goto aV
	}
	switch gb - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aV
	default:
	}
	bu = a1 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	bv = bu
ae:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	d7 = bv
	gf = is
dN:
	cJ = 0
	switch gf&255 - 43 {
	case 0:
		gg = cJ
		goto aW
	default:
		d8 = d7
		gi = cJ
	case 2:
		goto dO
	}
dP:
	gj = int32(*(*int8)(unsafe.Add(a, uint32(d8))))
	if 9 < uint32(gj-48) {
		bA = cJ
		goto af
	}
	bw = cJ
	gk = gj
	d9 = d8
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = bw >> 31
	if uint32(bw^gl-gl) < 97201 {
		goto dR
	}
	bx = bw
dS:
	ay = d9 + 1
	if e == 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay == c {
		bA = bx
		goto af
	}
	cK = d9 + 2
	if c == cK {
		goto dU
	}
	it = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	if it != e {
		goto dV
	}
	gm = int32(*(*int8)(unsafe.Add(a, uint32(cK))))
	gn = gm & 255
	if base.B2i32(uint32(gn) < 64)&base.B2i32(uint32(gm-48) < 10) != 0 {
		by = cK
		goto ag
	}
	switch gn - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		by = cK
		goto ag
	default:
		bz = ay
	}
ah:
	gp = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	if uint32(gp-48) < 10 {
		bw = bx
		gk = gp
		d9 = bz
		goto dQ
	}
	bA = bx
af:
	if gi != 0 {
		goto dW
	}
	gq = bA
dX:
	cL = gq + f9
	ac = hN
	goto aR
r:
	f8 = 0
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(f8)
	if aY == f8 {
		cL = aw
		ac = aN
		goto aR
	}
	a1 = a0
	f9 = aw
	hN = aN
	goto aU
cN:
	eK = base.I64_extend8_s(base.I64_extend_i32_u(j)) - 48
	goto aF
aE:
	if aY != 0 {
		goto dY
	}
dZ:
	if ie == 0 {
		goto d0
	}
	a0 = i
	aw = s
	aN = L
	goto r
cO:
	if 102 < uint32(j&255) {
		goto aE
	}
	eK = base.I64_extend_i32_u(j)&255 - 87
	goto aF
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = cz
	bB = cz
	cN = s
	cO = 1
	dm = L
	goto R
d1:
	cz = t
	goto ai
d2:
	im = 0
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(im)
	a1 = i
	f9 = s
	hN = L
	goto aU
d0:
	if i == c {
		goto d3
	}
	dW = i
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(dW))))
	if 128 <= C {
		goto d5
	}
	if 33 <= uint32(C) {
		aq = 0
		goto s
	}
	aq = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(C)) % 64)))
s:
	if aq&1 == 0 {
		eJ = hF
		goto ac
	}
	cy = dW + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != c {
		dW = cy
		goto d4
	}
	a0 = cy
	aw = s
	aN = L
	goto r
d6:
	t = i + 1
	if base.B2i32(e == 0)|base.B2i32(9 < uint32(dU)) != 0 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	cv = 1
	if t == c {
		goto d7
	}
	cw = i + 2
	if c == cw {
		goto d8
	}
	ik = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if ik != e {
		goto d9
	}
	fN = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	fO = fN & 255
	if base.B2i32(uint32(fO) < 64)&base.B2i32(uint32(fN-48) < 10) != 0 {
		cz = cw
		goto ai
	}
	switch fO - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cz = cw
		goto ai
	default:
		bB = t
		cN = s
		cO = cv
		dm = L
		goto R
	}
dY:
	dV = j & 255
	if dV == 46 {
		goto d6
	}
	if base.B2i32(dV == 80)|base.B2i32(dV == 112) != 0 {
		goto d2
	}
	goto dZ
d7:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	i = t
	j = ii
	X = cv
	goto n
d8:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	i = t
	j = ij
	X = cv
	goto n
d9:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	i = t
	j = il
	X = cv
	goto n
d3:
	a0 = i
	aw = s
	aN = L
	goto r
d5:
	cx = 1
	if C <= 8191 {
		goto ea
	}
	switch C + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aq = cx
		goto s
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aX
	default:
	}
	if base.B2i32(C == 12288)|base.B2i32(C == 65279) != 0 {
		aq = cx
		goto s
	}
aX:
	aq = 0
	goto s
ea:
	if base.B2i32(C == 160)|base.B2i32(C == 5760) != 0 {
		aq = cx
		goto s
	}
	if C != 6158 {
		goto aX
	}
	aq = cx
	goto s
cP:
	Y = s - 4
	goto cQ
aj:
	if n != dP {
		goto eb
	}
	if au == c {
		goto ec
	}
	if aY != 0 {
		goto ed
	}
	d6 = au
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(d6))))
	if 128 <= E {
		goto ef
	}
	if 33 <= uint32(E) {
		av = 0
		goto t
	}
	av = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(E)) % 64)))
t:
	if av&1 == 0 {
		eJ = hF
		goto ac
	}
	cG = d6 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cG
	if cG != c {
		d6 = cG
		goto ee
	}
	cH = cG
ak:
	f6 = 1
	f7 = f6 << (uint(bt-f6) % 32)
	if f7 < fU {
		goto eg
	}
	if f7 != fU {
		dk = dj
		goto aY
	}
	dk = dj + base.I64_extend_i32_u(base.I32_wrap_i64(dj)|(d0^-1))&1
aY:
	hM = int64(uint64(dk) >> 53)
	a0 = cH
	aw = cB + base.I32_wrap_i64(hM)&1
	aN = dk >> (uint(hM&1) % 64)
	goto r
cR:
	fP = 1
	if 2 <= dX {
		goto eh
	}
	bt = fP
ei:
	dj = V >> (uint(base.I64_extend_i32_u(bt)) % 64)
	fT = -1
	fU = base.I32_wrap_i64(V) & int32(int64(fT<<(uint(bt)%32))^int64(fT))
	cA = i
	dZ = j
	cB = Y + bt
	d0 = 1
	d1 = X
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == 0 {
		goto ek
	}
	fV = dZ & 255
	if base.B2i32(uint32(fV) < 64)&base.B2i32(uint32(base.I32_extend8_s(dZ)-48) < 10) != 0 {
		goto aZ
	}
	switch fV - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aZ
	default:
	}
ek:
	aZ = cA + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ == c {
		au = aZ
		goto aj
	}
	as = aZ
al:
	if aY == 0 {
		goto el
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fY != 46 {
		goto em
	}
	fZ = 1
	f0 = as + fZ
	*(*int32)(unsafe.Add(a, uint32(h))) = f0
	d2 = f0
	f1 = fZ
en:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	d3 = d2
	cD = io
	d4 = f1
eo:
	d5 = cD & 255
	if base.B2i32(uint32(d5) < 64)&base.B2i32(uint32(base.I32_extend8_s(cD)-48) < 10) != 0 {
		goto a1
	}
	switch d5 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a1
	default:
		au = d3
		goto aj
	}
eh:
	dY = dX
	fQ = fP
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = 1
	fS = fQ + fR
	if 3 < uint32(dY) {
		dY = int32(uint32(dY) >> (uint(fR) % 32))
		fQ = fS
		goto ep
	}
	bt = fS
	goto ei
aZ:
	ar = cA + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar == c {
		goto eq
	}
	cC = cA + 2
	if cC == c {
		as = ar
		goto al
	}
	in = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if e != in {
		as = ar
		goto al
	}
	fW = int32(*(*int8)(unsafe.Add(a, uint32(cC))))
	fX = fW & 255
	if base.B2i32(uint32(fX) < 64)&base.B2i32(uint32(fW-48) < 10) != 0 {
		aZ = cC
		goto a0
	}
	switch fX - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		aZ = cC
		goto a0
	default:
		as = ar
		goto al
	}
eq:
	au = ar
	goto aj
el:
	d2 = as
	f1 = d1
	goto en
em:
	d3 = as
	cD = fY
	d4 = d1
	goto eo
a1:
	if d4 != 0 {
		goto er
	}
	f2 = cB + 4
es:
	cA = d3
	dZ = cD
	cB = f2
	d0 = d0 & base.B2i32(d5 == 48)
	d1 = d4
	goto ej
er:
	f2 = cB
	goto es
z:
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != c {
		bB = at
		cN = Y
		cO = X
		dm = V
		goto R
	}
	a0 = at
	aw = Y
	aN = V
	goto r
cS:
	at = i + 1
	goto z
cT:
	at = D
	goto z
cU:
	a0 = D
	aw = Y
	aN = V
	goto r
cV:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	i = D
	j = ip
	s = Y
	L = V
	goto n
cW:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	i = D
	j = ir
	s = Y
	L = V
	goto n
eb:
	cH = au
	goto ak
ec:
	cH = au
	goto ak
ed:
	cH = au
	goto ak
ef:
	cF = 1
	if E <= 8191 {
		goto et
	}
	switch E + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		av = cF
		goto t
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto a2
	default:
	}
	if base.B2i32(E == 12288)|base.B2i32(E == 65279) != 0 {
		av = cF
		goto t
	}
a2:
	av = 0
	goto t
et:
	if base.B2i32(E == 160)|base.B2i32(E == 5760) != 0 {
		av = cF
		goto t
	}
	if E != 6158 {
		goto a2
	}
	av = cF
	goto t
eg:
	dk = dj + 1
	goto aY
dM:
	bu = a1 + 1
	goto ad
aV:
	ax = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax == c {
		bv = ax
		goto ae
	}
	cI = a1 + 2
	if cI == c {
		bv = ax
		goto ae
	}
	gc = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if e != gc {
		d7 = ax
		gf = gc
		goto dN
	}
	gd = int32(*(*int8)(unsafe.Add(a, uint32(cI))))
	ge = gd & 255
	if base.B2i32(uint32(ge) < 64)&base.B2i32(uint32(gd-48) < 10) != 0 {
		bu = cI
		goto ad
	}
	switch ge - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bu = cI
		goto ad
	default:
		bv = ax
		goto ae
	}
aW:
	gh = d7 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = gh
	d8 = gh
	gi = gg
	goto dP
dO:
	gg = 1
	goto aW
dR:
	bx = bw*10 + gk - 48
	goto dS
ag:
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by == c {
		bA = bx
		goto af
	}
	bz = by
	goto ah
dT:
	by = ay
	goto ag
dU:
	bz = ay
	goto ah
dV:
	bz = ay
	goto ah
dW:
	gq = 0 - bA
	goto dX
dA:
	gr = cL
	goto dB
dC:
	if r != 0 {
		goto eu
	}
	hO = ac
ev:
	bS = base.F64_convert_i64_s(hO)
	goto G
eu:
	if ac == 0 {
		bS = math.Float64frombits(uint64(0x8000000000000000))
		goto G
	}
	hO = 0 - ac
	goto ev
dD:
	gs = cL
	eL = ac
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = gs + 1
	hP = int64(uint64(eL) >> 1)
	if 18014398509481983 < uint64(eL) {
		gs = gt
		eL = hP
		goto ew
	}
	a2 = gt
	dl = hP
	goto dE
dF:
	ea = a2
	eM = dl
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = ea - 1
	eN = eM << 1
	hS = eM & 2251799813685248
	gu = base.B2i32(hS == 0)
	if ea < -1072 {
		cM = eb
		ec = gu
		eO = eN
		goto aT
	}
	if hS == 0 {
		ea = eb
		eM = eN
		goto ex
	}
	cM = eb
	ec = gu
	eO = eN
	goto aT
dG:
	hU = 0
	goto dH
dI:
	hV = hU
	goto dJ
dK:
	hG = base.F64_neg(di)
	goto dL
dt:
	hH = math.Float64frombits(uint64(0x8000000000000000))
	goto du
dq:
	cP = 1
	if F <= 8191 {
		goto ey
	}
	switch F + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		az = cP
		goto p
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto a3
	default:
	}
	if base.B2i32(F == 12288)|base.B2i32(F == 65279) != 0 {
		az = cP
		goto p
	}
a3:
	az = 0
	goto p
ey:
	if base.B2i32(F == 160)|base.B2i32(F == 5760) != 0 {
		az = cP
		goto p
	}
	if F != 6158 {
		goto a3
	}
	az = cP
	goto p
ds:
	cR = 1
	if G <= 8191 {
		goto ez
	}
	switch G + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aA = cR
		goto q
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto a4
	default:
	}
	if base.B2i32(G == 12288)|base.B2i32(G == 65279) != 0 {
		aA = cR
		goto q
	}
a4:
	aA = 0
	goto q
ez:
	if base.B2i32(G == 160)|base.B2i32(G == 5760) != 0 {
		aA = cR
		goto q
	}
	if G != 6158 {
		goto a4
	}
	aA = cR
	goto q
cB:
	cT = Z
	goto cG
cC:
	hB = Z
	goto as
cD:
	bD = Z
	goto Q
cE:
	ef = Z
	gy = gw
	goto cH
cF:
	bD = Z
	goto Q
co:
	cX = eg
	gE = cU
	gF = eh
	aD = 0
	aa = o
	aE = o
	bI = o
	goto aA
cq:
	*(*uint8)(unsafe.Add(a, uint32(d+48+cW))) = uint8(ei)
	gB = 1
	el = cV + gB
	bF = ej
	aB = cW + gB
	bG = ek
	goto cr
cs:
	iz = int32(*(*int8)(unsafe.Add(a, uint32(a3))))
	bH = base.B2i32(iz < 56)
	goto ct
cu:
	a4 = a3 + 1
	goto P
cv:
	a4 = R
	goto P
cw:
	a4 = R
	goto P
cx:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = R
	if bH != 0 {
		bf = c
		bg = aB
		goto m
	}
	df = bF
	dg = aB
	eH = bG
	goto O
eA:
	if a5 == 0 {
		goto az
	}
	bf = ab
	bg = u
	goto m
am:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = de
	if a5 == 0 {
		goto az
	}
	bf = de
	bg = u
	goto m
eB:
	de = hu - 1
	goto am
eC:
	if bI&1 != 0 {
		bh = aa
		aL = aE
		goto g
	}
	aM = aa
	U = aE
	goto c
ci:
	gG = 0
	if base.B2i32(a5 == gG)|n == gG {
		goto eD
	}
	if a5 != 0 {
		goto eE
	}
	eo = d + 844
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	gH = d + 840
	bJ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if a6 == 0 {
		goto eF
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	gI = 58
	if base.B2i32(uint32(a7-48) <= 9)&base.B2i32(uint32(a7) < uint32(gI)) != 0 {
		goto a5
	}
	gJ = 1
	gK = 97
	gL = 0
	gM = 65
	if base.B2i32(gJ|base.B2i32(a7 < gK) == gL)&base.B2i32(uint32(a7) < uint32(gK))|base.B2i32(gJ|base.B2i32(a7 < gM) == gL)&base.B2i32(uint32(a7) < uint32(gM)) != 0 {
		goto a5
	}
	a9 = bJ + 1
H:
	*(*int32)(unsafe.Add(a, uint32(eo))) = a9
	iC = *(*int32)(unsafe.Add(a, uint32(gH)))
	bL = base.B2i32(a9 == iC)
I:
	if bL != 0 {
		goto eG
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)+844))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	if aD|base.B2i32(gT != 48) == 0 {
		goto eH
	}
	eu = gS
	ev = gT
	ew = cY
eI:
	if uint32((ev-48)&255) <= 9 {
		goto eJ
	}
	eD = eu
	hc = aD
	hd = ew
	he = aE
	hf = bI
eK:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = eD
	T = eD
	hg = hc
	aG = hd
	u = he
	bR = hf
	goto cj
eD:
	iW = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iW
	goto a
eE:
	bf = cX
	bg = aE
	goto m
eF:
	a9 = bJ + 1
	goto H
a5:
	gN = 1
	ep = bJ + gN
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	gO = *(*int32)(unsafe.Add(a, uint32(gH)))
	if ep == gO {
		bL = gN
		goto I
	}
	eq = 0
	bK = bJ + 2
	if bK == gO {
		bL = eq
		goto I
	}
	iB = int32(*(*int8)(unsafe.Add(a, uint32(ep))))
	if iB != a6 {
		bL = eq
		goto I
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	if base.B2i32(uint32(a8-48) <= 9)&base.B2i32(uint32(a8) < uint32(gI)) != 0 {
		a9 = bK
		goto H
	}
	gP = 1
	gQ = 97
	if base.B2i32(gP|base.B2i32(a8 < gQ) == 0)&base.B2i32(uint32(a8) < uint32(gQ)) != 0 {
		a9 = bK
		goto H
	}
	gR = 65
	if gP|base.B2i32(a8 < gR)|base.B2i32(uint32(gR) <= uint32(a8)) != 0 {
		bL = eq
		goto I
	}
	a9 = bK
	goto H
eG:
	if base.B2i32(aO == 48)|aD != 0 {
		goto eC
	}
	iX = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iX
	goto a
eH:
	gU = cY
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = d + 844
	gV = d + 840
	bM = *(*int32)(unsafe.Add(a, uint32(er)))
	if a6 == 0 {
		goto eM
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	gW = 58
	if base.B2i32(uint32(ba-48) <= 9)&base.B2i32(uint32(ba) < uint32(gW)) != 0 {
		goto a6
	}
	gX = 1
	gY = 97
	gZ = 0
	g0 = 65
	if base.B2i32(gX|base.B2i32(ba < gY) == gZ)&base.B2i32(uint32(ba) < uint32(gY))|base.B2i32(gX|base.B2i32(ba < g0) == gZ)&base.B2i32(uint32(ba) < uint32(g0)) != 0 {
		goto a6
	}
	bc = bM + 1
J:
	*(*int32)(unsafe.Add(a, uint32(er))) = bc
	iE = *(*int32)(unsafe.Add(a, uint32(gV)))
	bO = base.B2i32(bc == iE)
K:
	if bO != 0 {
		goto eN
	}
	g6 = gU - 1
	g7 = *(*int32)(unsafe.Add(a, uint32(d)+844))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if g8 == 48 {
		gU = g6
		goto eL
	}
	eu = g7
	ev = g8
	ew = g6
	goto eI
eM:
	bc = bM + 1
	goto J
a6:
	g1 = 1
	es = bM + g1
	*(*int32)(unsafe.Add(a, uint32(er))) = es
	g2 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if es == g2 {
		bO = g1
		goto K
	}
	et = 0
	bN = bM + 2
	if bN == g2 {
		bO = et
		goto K
	}
	iD = int32(*(*int8)(unsafe.Add(a, uint32(es))))
	if iD != a6 {
		bO = et
		goto K
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(bN))))
	if base.B2i32(uint32(bb-48) <= 9)&base.B2i32(uint32(bb) < uint32(gW)) != 0 {
		bc = bN
		goto J
	}
	g3 = 1
	g4 = 97
	if base.B2i32(g3|base.B2i32(bb < g4) == 0)&base.B2i32(uint32(bb) < uint32(g4)) != 0 {
		bc = bN
		goto J
	}
	g5 = 65
	if g3|base.B2i32(bb < g5)|base.B2i32(uint32(g5) <= uint32(bb)) != 0 {
		bO = et
		goto K
	}
	bc = bN
	goto J
eN:
	iF = *(*int32)(unsafe.Add(a, uint32(d)+844))
	*(*int32)(unsafe.Add(a, uint32(l3))) = iF - l1
	if r != 0 {
		goto eO
	}
	hI = float64(0)
eP:
	f = hI
	goto a
eO:
	hI = math.Float64frombits(uint64(0x8000000000000000))
	goto eP
eJ:
	bP = eu
	ex = ev
	cZ = aD
	ey = ew
	c0 = aE
	ez = bI
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cZ <= 771 {
		goto eR
	}
	eB = cZ
	c1 = ey
	bQ = c0
	c2 = ez | base.B2i32(ex&255 != 48)
eS:
	if a6 == 0 {
		goto eT
	}
	S = bP + 1
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	if 57 < uint32(g9) {
		goto eU
	}
	if 9 < uint32(g9-48) {
		goto eV
	}
	if S == c {
		goto eW
	}
	eC = bP + 2
	if c == eC {
		goto eX
	}
	iG = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if a6 != iG {
		goto eY
	}
	ha = int32(*(*int8)(unsafe.Add(a, uint32(eC))))
	if 57 < uint32(ha) {
		goto eZ
	}
	if 9 < uint32(ha-48) {
		aF = S
		goto L
	}
	bd = eC
an:
	if bd == c {
		hw = bd
		goto at
	}
	aF = bd
L:
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if uint32((hb-48)&255) < 10 {
		bP = aF
		ex = hb
		cZ = eB
		ey = c1
		c0 = bQ
		ez = c2
		goto eQ
	}
	eD = aF
	hc = eB
	hd = c1
	he = bQ
	hf = c2
	goto eK
eR:
	*(*uint8)(unsafe.Add(a, uint32(d+48+c0))) = uint8(ex)
	eA = 1
	eB = cZ + eA
	c1 = ey - eA
	bQ = c0 + eA
	c2 = ez
	goto eS
eT:
	bd = bP + 1
	goto an
eU:
	bd = S
	goto an
eV:
	bd = S
	goto an
eW:
	hw = S
	goto at
eX:
	aF = S
	goto L
eY:
	aF = S
	goto L
eZ:
	aF = S
	goto L
ck:
	iY = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iY
	goto a
cn:
	if n|base.B2i32(be == c) == 0 {
		goto e0
	}
	ab = be
e1:
	if base.B2i32(e5 == 0)|base.B2i32(ab == c) != 0 {
		goto eA
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if 128 <= J {
		goto e2
	}
	if 33 <= uint32(J) {
		aJ = 0
		goto u
	}
	aJ = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(J)) % 64)))
u:
	if aJ&1 == 0 {
		de = ab
		goto am
	}
	dc = ab + 1
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dc == c {
		de = ab + (l1 + l2 - ab)
		goto am
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	hu = dc + 1
	if 128 <= K {
		goto e4
	}
	if 33 <= uint32(K) {
		aK = 0
		goto v
	}
	aK = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(K)) % 64)))
v:
	if aK&1 != 0 {
		dc = hu
		goto e3
	}
	goto eB
a7:
	if n != 0 {
		goto e5
	}
	i3 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = i3
	goto a
cl:
	hh = 0
	if base.B2i32(a5 == hh)|n == hh {
		goto e6
	}
	if a5 != 0 {
		goto e7
	}
	c3 = T + 1
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = c3
	if c3 == c {
		goto e8
	}
	hj = 43
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	switch hk - hj {
	case 0, 2:
		goto e9
	default:
		c4 = c3
		hm = hj
	}
fa:
	if c4 == c {
		goto a7
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if uint32((hn-58)&255) < 246 {
		goto a7
	}
	c5 = c4 + 1
	eF = hn
	c6 = 0
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 107374182 <= c6 {
		goto fc
	}
fd:
	c7 = c6*10 + eF - 48
fe:
	if c5 == c {
		eG = l1 + l2
		goto ff
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	hp = c5 + 1
	if uint32((ho-48)&255) < 10 {
		c5 = hp
		eF = ho
		c6 = c7
		goto fb
	}
	eG = hp - 1
ff:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = eG
	if hm == 45 {
		goto fg
	}
	hq = c7
fh:
	be = eG
	hr = hq + aG
	goto cm
e6:
	iZ = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	f = iZ
	goto a
e7:
	bf = T
	bg = u
	goto m
e8:
	if n == 0 {
		i0 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		f = i0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = T
	hi = aG + aa
	if bR&1 != 0 {
		bh = hi
		aL = u
		goto g
	}
	aM = hi
	U = u
	goto c
e9:
	eE = T + 2
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = eE
	if eE != c {
		c4 = eE
		hm = hk
		goto fa
	}
	if n == 0 {
		i1 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		f = i1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = T
	hl = aG + aa
	if bR&1 != 0 {
		bh = hl
		aL = u
		goto g
	}
	aM = hl
	U = u
	goto c
fc:
	if base.B2i32(c6 != 107374182)|base.B2i32(51 < uint32(eF)) != 0 {
		c7 = 1073741823
		goto fe
	}
	goto fd
fg:
	hq = 0 - c7
	goto fh
e5:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = T
	hs = aG + aa
	if bR&1 != 0 {
		bh = hs
		aL = u
		goto g
	}
	aM = hs
	U = u
	goto c
e0:
	H = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	if 128 <= H {
		goto fi
	}
	if 33 <= uint32(H) {
		aH = 0
		goto w
	}
	aH = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(H)) % 64)))
w:
	if aH&1 == 0 {
		goto h
	}
	ht = l1 + l2
	c9 = be + 1
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c9 != c {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = ht
	ab = ht
	goto e1
fi:
	c8 = 1
	if H <= 8191 {
		goto fl
	}
	switch H + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aH = c8
		goto w
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto a8
	default:
	}
	if base.B2i32(H == 12288)|base.B2i32(H == 65279) != 0 {
		aH = c8
		goto w
	}
a8:
	aH = 0
	goto w
fl:
	if base.B2i32(H == 160)|base.B2i32(H == 5760) != 0 {
		aH = c8
		goto w
	}
	if H != 6158 {
		goto a8
	}
	aH = c8
	goto w
fk:
	I = int32(*(*int8)(unsafe.Add(a, uint32(c9))))
	if 128 <= I {
		goto fm
	}
	if 33 <= uint32(I) {
		aI = 0
		goto x
	}
	aI = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(I)) % 64)))
x:
	if aI&1 != 0 {
		c9 = c9 + 1
		goto fj
	}
	goto h
fm:
	da = 1
	if I <= 8191 {
		goto fn
	}
	switch I + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aI = da
		goto x
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto a9
	default:
	}
	if base.B2i32(I == 12288)|base.B2i32(I == 65279) != 0 {
		aI = da
		goto x
	}
a9:
	aI = 0
	goto x
fn:
	if base.B2i32(I == 160)|base.B2i32(I == 5760) != 0 {
		aI = da
		goto x
	}
	if I != 6158 {
		goto a9
	}
	aI = da
	goto x
e2:
	db = 1
	if J <= 8191 {
		goto fo
	}
	switch J + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aJ = db
		goto u
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ba
	default:
	}
	if base.B2i32(J == 12288)|base.B2i32(J == 65279) != 0 {
		aJ = db
		goto u
	}
ba:
	aJ = 0
	goto u
fo:
	if base.B2i32(J == 160)|base.B2i32(J == 5760) != 0 {
		aJ = db
		goto u
	}
	if J != 6158 {
		goto ba
	}
	aJ = db
	goto u
e4:
	dd = 1
	if K <= 8191 {
		goto fp
	}
	switch K + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aK = dd
		goto v
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto bb
	default:
	}
	if base.B2i32(K == 12288)|base.B2i32(K == 65279) != 0 {
		aK = dd
		goto v
	}
bb:
	aK = 0
	goto v
fp:
	if base.B2i32(K == 160)|base.B2i32(K == 5760) != 0 {
		aK = dd
		goto v
	}
	if K != 6158 {
		goto bb
	}
	aK = dd
	goto v
bI:
	hK = base.F64_neg(hJ)
	goto bJ
bE:
	hL = math.Float64frombits(uint64(0x8000000000000000))
	goto bF
}
func Fn18594(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, f3, p, cQ, f4, cR, f5, bn, f6, f7, cS, cT, f8, cU, cV, cW int32
	var cX, f9, bo, ai, cY, bp, cZ, c0, ga, aw, c1, O, gb, gc, gd, ge int32
	var bq, aQ, br, ax, u, d, gf, c2, c3, aR, gg, c4, gh, h, n, c5 int32
	var gi, aj, gj, bs, gk, f, ay, aS, gl, c6, v, gm, c7, aT, gn, c8 int32
	var c9, da, bt, az, gp, db, gq, dc, gr, gs, gt, gu, gv, bu, aA, gw int32
	var gx, gy, bv, aU, gz, dd, E, de, gA, bw, aV, gB, df, ak, gC, bx int32
	var aW, gD, dg, al, gE, aB, by, aX, gF, dh, P, di, dj, bz, aY, gG int32
	var bA, bB, am, aC, gH, bC, gI, bD, aZ, bE, a0, dk, an, bF, a1, gJ int32
	var dl, a2, aD, a3, gK, gL, gM, gN, gO, dm, gP, gQ, gR, gS, dn, gT int32
	var gU, gV, gW, gX, gY, do, gZ, g0, g1, dp, g2, g3, aE, bG, g4, g int32
	var g5, g6, dq, g7, bH, bI, g8, g9, ha, hb, w, hc, hd, dr, he, hf int32
	var bJ, hg, hh, ds, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, dt, B int32
	var y, hs, e, c, ht, hu, hv, hw, hx, du, hy, hz, hA, dv, hB, dw int32
	var ao, hC, hD, hE, hF, hG, hH, r, hI, aF, o, a4, a5, hJ, hK, hL int32
	var F, dx, hM, hN, bK, dy, dz, hO, dA, dB, hP, dC, hQ, Q, dD, R int32
	var hR, bL, dE, dF, hS, dG, dH, hT, dI, hU, S, dJ, dK, dL, hV, hW int32
	var hX, hY, hZ, h0, h1, dM, h2, dN, h3, bM, h4, dO, dP, ap, h5, h6 int32
	var h7, h8, h9, T, dQ, bN, dR, dS, ia, dT, dU, ib, dV, ic, U, dW int32
	var id, ie, dX, ig, ih, ii, ij, ik, dY, aG, dZ, bO, il, im, d0, a6 int32
	var d1, d2, d3, d4, bP, in, a7, bQ, d5, d6, d7, d8, V, d9, ea, eb int32
	var ec, ed, i, a8, G, ee, ef, io, eg, eh, aH, bR, bS, ei, bT, ip int32
	var iq, ir, bU, aI, is, it, iu, iv, iw, ix, W, ej, bV, ek, el, iy int32
	var em, en, iz, eo, iA, X, ep, iB, iC, iD, eq, aq, iE, iF, iG, iH int32
	var er, iI, iJ, es, iK, iL, bW, iM, iN, iO, et, eu, ev, iP, iQ, iR int32
	var iS, iT, iU, iV, ew, iW, iX, ex, bX, iY, l, ey, ez, iZ, i0, i1 int32
	var i2, i3, bY, i4, i5, eA, z, Y, x, bZ, a9, ar, b0, i6, q, i7 int32
	var i8, eB, i9, ja, jb, jc, jd, je, jf, jg, jh, eC, ji, jj, b1, jk int32
	var jl, jm, jn, jo, jp, eD, jq, jr, js, jt, aJ, ju, jv, jw, jx, jy int32
	var jz, jA, jB, jC, eE, jD, jE, ba, bb, b2, jF, b3, eF, jG, bc, b4 int32
	var jH, jI, jJ, jK, jL, jM, eG, jN, jO, jP, jQ, as, eH, jR, eI, jS int32
	var eJ, jT, jU, aK, H, Z, aa, jV, eK, b5, jW, jX, jY, eL, eM, b6 int32
	var aL, ab, jZ, j0, j1, j2, j3, b7, j4, j5, j6, j7, j8, eN, j9, ka int32
	var I, eO, b8, kb, kc, kd, bd, b9, eP, ca, aM, ac, ke, kf, kg, kh int32
	var ki, cb, kj, kk, kl, km, kn, eQ, ko, kp, at, eR, kq, cc, be, kr int32
	var ks, kt, bf, ku, kv, kw, kx, ky, eS, kz, kA, kB, kC, cd, kD, kE int32
	var kF, kG, kH, kI, kJ, kK, kL, eT, kM, eU, kN, kO, kP, kQ, kR, kS int32
	var aN, k, kT, kU, kV, kW, kX, eV, kY, eW, kZ, k0, bg, k1, k2, k3 int32
	var k4, k5, ad, eX, ce, eY, eZ, k6, e0, e1, k7, e2, k8, ae, e3, k9 int32
	var t, A, j, la, s, lb, e4, lc, e5, cf, bh, ld, le, e6, lf, lg int32
	var e7, lh, li, cg, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, ch, lt int32
	var lu, lv, e8, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, ci, lG, lH int32
	var lI, lJ, cj, lK, lL, lM, e9, lN, lO, lP, lQ, fa, lR, bi, fb, lS int32
	var fc, fd, lT, lU, lV, lW, fe, lX, lY, bj, lZ, l2, l3, l4, l5, af int32
	var ff, ck, fg, fh, l6, fi, fj, l7, fk, l8, ag, fl, l9, ma, fm, mb int32
	var mc, md, me, mf, fn, fo, mg, mh, mi, fp, mj, mk, fq, ml, fr, mm int32
	var fs, mn, mo, mp, ft, fu, fv, fw, fx, fy, mq, mr, cl, ms, mt, mu int32
	var bk, mv, mw, mx, my, fz, mz, mA, mB, fA, fB, fC, aO, J, fD, fE int32
	var mC, fF, mD, fG, fH, fI, mE, cm, mF, mG, mH, cn, fJ, fK, fL, co int32
	var mI, cp, mJ, mK, mL, mM, cq, fM, mN, mO, cr, fN, fO, cs, fP, mP int32
	var mQ, fQ, mR, mS, mT, mU, mV, mW, mX, ct, mY, mZ, m0, cu, cv, ah int32
	var cw, cx, cy, cz, cA, m1, m2, m3, cB, m4, m5, m6, cC, m7, m8, m9 int32
	var cD, na, nb, nc, cE, cF, cG, K, cH, cI, cJ, fR, fS, fT, cK, fU int32
	var fV, nd, ne, cL, nf, ng, nh, ni, cM, fW, fX, bl, nj, nk, nl, nm int32
	var nn, no, au, L, C, cN, cO, np, nq, nr, ns, nt, aP, nu, fY, nv int32
	var nw, av int32
	var nx, fZ, cP, ny, nz, nA, bm, f0, f1, f2, N int64
	_, _, _, _, _, _, _, _, _ = gr, gL, gV, gZ, ha, hp, hx, ig, mb
	D = 0
	f3 = m.G0
	p = f3 - 192
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = D
	cQ = 1
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f4 != cQ {
		goto al
	}
	bn = l0 + 48
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f6 == 6 {
		goto am
	}
	cS = 1
	m.StepsLeft = b - 1
	cT = Fn708(m, bn, cS)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if cT != 0 {
		bo = cT
		goto G
	}
	cU = bn
	cV = 9
	cW = cS
	cX = 4
an:
	m.StepsLeft = b - 1
	Fn691(m, cV, cW, 0, cX, cU)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	av = p
k:
	m.G0 = av + 192
	m.StepsLeft = b
	return
G:
	ai = bo + 16
	cY = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if 158 <= uint32(cY) {
		goto ao
	}
ap:
	m.StepsLeft = b - 1
	O = Fn15858(m, 0, p+188)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	gc = *(*int32)(unsafe.Add(a, uint32(p)+188))
	*(*int32)(unsafe.Add(a, _consts[39])) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if 0 < gd {
		goto aq
	}
	bq = p + 16
	aQ = p + 12
	br = 0
	ax = m.G0
	u = ax + -64
	m.G0 = u
	d = p + 188
	gf = *(*int32)(unsafe.Add(a, uint32(d)))
	if br < gf {
		au = l1
		L = br
		C = p
		cN = u
		cO = O
		goto H
	}
	c2 = 0
	if O != 0 {
		goto ar
	}
	c3 = 1
as:
	if c3 != 0 {
		goto at
	}
	aR = ax + -28
	*(*int32)(unsafe.Add(a, uint32(aR))) = ai
	if ai == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	gg = Fn23713(m, ai)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = gg
av:
	nx = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = nx
	c4 = ax + -56
	gh = m.G0
	h = gh - 272
	m.G0 = h
	n = ax + -20
	fZ = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = fZ
	*(*int64)(unsafe.Add(a, uint32(n)+5)) = fZ
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c5
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	if c5 < gi {
		goto c
	}
	m.StepsLeft = b - 1
	aj = Fn15493(m, 252)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if aj == 0 {
		goto aw
	}
	base.MemoryFill(m, aj+8, int32(0), int32(244))
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(aj))) = aj + 12
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	bs = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = bs
	gk = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	f = bs + gk
	ay = bs
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(ay) {
		v = ay
		goto J
	}
	aS = ay
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if gl != 32 {
		v = aS
		goto J
	}
	c6 = aS + 1
	if c6 != f {
		aS = c6
		goto ax
	}
	v = f
J:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = v
	if v != f {
		goto ay
	}
az:
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gO {
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dm-gP < 2 {
		goto c
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if gQ&1 == 0 {
		goto c
	}
	gR = *(*int32)(unsafe.Add(a, uint32(n)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	dn = 0
	m.StepsLeft = b - 1
	Fn15689(m, gS, dm, 12, 11808, dn, dn, d)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
c:
	dp = 272
	m.G0 = h + dp
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 43760872
	g2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = g2 - g3
	aE = ax + -48
	bG = 0
	g4 = m.G0
	g = g4 - dp
	m.G0 = g
	g5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if bG < g5 {
		cE = bG
		cF = l1
		cG = g
		K = n
		cH = p
		cI = u
		cJ = O
		goto K
	}
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = cP
	g6 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+252)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(g)+248)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+240)) = 8589934591
	*(*int64)(unsafe.Add(a, uint32(g)+232)) = cP
	*(*int64)(unsafe.Add(a, uint32(g)+264)) = cP
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dq = Fn15697(m, O, 0, d)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if dq != 0 {
		goto aB
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < hr {
		goto L
	}
	dt = *(*int32)(unsafe.Add(a, uint32(g)+232))
	if dt <= 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
L:
	B = g + 8
	y = g + 232
	hs = m.G0
	e = hs - 176
	m.G0 = e
	c = g + 28
	m.StepsLeft = b - 1
	ht = Fn15897(m, d)
	a = m.M
	b = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ht
	hv = *(*int32)(unsafe.Add(a, uint32(d)))
	if hv <= 0 {
		goto aC
	}
	dN = 0
aD:
	h3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	nA = *(*int64)(unsafe.Add(a, uint32(y)+24))
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bm
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = nA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if bM < h4 {
		goto M
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	f0 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+160)) = f0
	dP = 9059171
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = dP
	*(*int32)(unsafe.Add(a, uint32(e)+148)) = 8738240
	*(*int64)(unsafe.Add(a, uint32(e)+168)) = f0
	if dO != 0 {
		goto aE
	}
	dY = 0
	aG = D
aF:
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dZ == 0 {
		goto aG
	}
	bO = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	if bO <= 0 {
		bf = aG
		goto m
	}
	m.StepsLeft = b - 1
	il = Fn15493(m, bO<<2)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = il
	d0 = -1
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f1 = base.I64_extend_i32_u(a6) * 28
	d1 = base.I32_wrap_i64(f1)
	d2 = d1 + 4
	if uint32(d2) < uint32(d1) {
		goto aH
	}
	d3 = d2
aI:
	if base.I32_wrap_i64(int64(uint64(f1)>>32)) != 0 {
		goto aJ
	}
	d4 = d3
aK:
	m.StepsLeft = b - 1
	bP = Fn15493(m, d4)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if bP == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = a6
	a7 = bP + 4
	if a6 == 0 {
		goto N
	}
	bQ = 28
	d5 = a6 * bQ
	d6 = d5 - bQ
	d7 = base.I32_div_u_s(d6, bQ)
	d8 = 3
	if d7&d8 != d8 {
		goto aM
	}
	ed = a7
aN:
	if uint32(d6) < 84 {
		goto N
	}
	i = ed
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 8738240
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	N = 0
	*(*int64)(unsafe.Add(a, uint32(i+12))) = N
	G = 9059171
	*(*int32)(unsafe.Add(a, uint32(i+8))) = G
	*(*int32)(unsafe.Add(a, uint32(i+4))) = G
	*(*int64)(unsafe.Add(a, uint32(i+20))) = N
	*(*int64)(unsafe.Add(a, uint32(i+40))) = N
	*(*int32)(unsafe.Add(a, uint32(i+36))) = G
	*(*int32)(unsafe.Add(a, uint32(i+32))) = G
	*(*int32)(unsafe.Add(a, uint32(i+28))) = a8
	*(*int64)(unsafe.Add(a, uint32(i+48))) = N
	*(*int64)(unsafe.Add(a, uint32(i+68))) = N
	*(*int32)(unsafe.Add(a, uint32(i - -64))) = G
	*(*int32)(unsafe.Add(a, uint32(i+60))) = G
	*(*int32)(unsafe.Add(a, uint32(i+56))) = a8
	*(*int64)(unsafe.Add(a, uint32(i+76))) = N
	*(*int32)(unsafe.Add(a, uint32(i+92))) = G
	*(*int32)(unsafe.Add(a, uint32(i+88))) = G
	*(*int32)(unsafe.Add(a, uint32(i+84))) = a8
	*(*int64)(unsafe.Add(a, uint32(i+104))) = N
	*(*int64)(unsafe.Add(a, uint32(i+96))) = N
	ee = i + 112
	if ee != a7+d5 {
		i = ee
		goto aO
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7
	ef = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ef != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
b:
	kR = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if kR == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn15876(m, e+148)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
M:
	m.G0 = e + 176
	aN = m.G0
	k = aN + -64
	m.G0 = k
	kT = *(*int32)(unsafe.Add(a, uint32(d)))
	if kT <= 0 {
		goto aR
	}
aS:
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(eV)
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eV
	kY = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = kY
v:
	m.G0 = k - -64
	bk = 0
	mv = *(*int32)(unsafe.Add(a, uint32(d)))
	if mv <= bk {
		goto aT
	}
	fI = bk
aU:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if mE == 0 {
		goto O
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cm == 0 {
		goto O
	}
	mF = *(*int32)(unsafe.Add(a, uint32(cm)))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	m.StepsLeft = b - 1
	m.T0[mG].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
O:
	cn = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cn < fJ {
		goto aV
	}
aW:
	mN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn15495(m, mN)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cr != 0 {
		goto aX
	}
aY:
	mS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn15718(m, mS)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn15495(m, mU)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	m.StepsLeft = b - 1
	Fn15495(m, mW)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ct != 0 {
		goto aZ
	}
a0:
	cu = fI
	cv = l1
	ah = g
	cw = n
	cx = p
	cy = u
	cz = O
a1:
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+236))
	if cA != 0 {
		goto a2
	}
a3:
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+248))
	if cB != 0 {
		goto a4
	}
a5:
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+264))
	if cC != 0 {
		goto a6
	}
a7:
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+268))
	if cD == 0 {
		cE = cu
		cF = cv
		cG = ah
		K = cw
		cH = cx
		cI = cy
		cJ = cz
		goto K
	}
	na = *(*int32)(unsafe.Add(a, uint32(cD)))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+4))
	m.StepsLeft = b - 1
	m.T0[nb].(func(*base.Module, int32))(m, cD)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	cE = cu
	cF = cv
	cG = ah
	K = cw
	cH = cx
	cI = cy
	cJ = cz
K:
	m.G0 = cG + 272
	fR = 0
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if fS == fR {
		goto P
	}
	fT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if 0 < fT {
		goto a8
	}
	bl = fS
a9:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+8)))
	if nj != 0 {
		goto ba
	}
bb:
	m.StepsLeft = b - 1
	Fn15508(m, bl)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
P:
	nn = *(*int32)(unsafe.Add(a, uint32(K)+16))
	m.StepsLeft = b - 1
	Fn15718(m, nn)
	a = m.M
	b = m.StepsLeft
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	au = cF
	L = cE
	C = cH
	cN = cI
	cO = cJ
H:
	m.G0 = cN - -64
	m.StepsLeft = b - 1
	Fn15692(m, cO)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	nq = *(*int32)(unsafe.Add(a, uint32(C)+188))
	*(*int32)(unsafe.Add(a, _consts[39])) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(C)+188))
	if 0 < nr {
		goto bc
	}
	if 0 <= L {
		goto bd
	}
be:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 2
	av = C
	goto k
al:
	cR = 1
	m.StepsLeft = b - 1
	Fn690(m, cR, cR)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 == 0 {
		cU = D
		cV = cQ
		cW = D
		cX = 0
		goto an
	}
a:
	m.StepsLeft = b
	return
am:
	f7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = f7
	goto G
bf:
	m.StepsLeft = b - 1
	Fn16616(m, 1, 8639893)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	av = p
	goto k
ao:
	bp = ai
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 44
	m.StepsLeft = b - 1
	c0 = Fn23705(m, bp, cZ)
	a = m.M
	b = m.StepsLeft
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if ga == cZ {
		goto bh
	}
	aw = 0
bi:
	if aw != 0 {
		goto bj
	}
	c1 = cY + ai
bk:
	if 157 < uint32(c1-bp) {
		goto bf
	}
	if aw != 0 {
		bp = aw + 1
		goto bg
	}
	goto ap
bh:
	aw = c0
	goto bi
bj:
	c1 = aw
	goto bk
aq:
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8426940)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	av = p
	goto k
ar:
	c3 = base.B2i32(bq == c2) | base.B2i32(ai == c2)
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	au = l1
	L = br
	C = p
	cN = u
	cO = O
	goto H
au:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 0
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto c
bl:
	m.StepsLeft = b - 1
	Fn18552(m, n, aA, a3, d)
	a = m.M
	b = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	do = aD + 1
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = do
	m.StepsLeft = b - 1
	gZ = Fn15938(m, aA)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, h+212)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	ay = do
	goto I
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	m.StepsLeft = b - 1
	gV = Fn15938(m, aA)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, h+212)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto c
bm:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if gU == 44 {
		goto bl
	}
	goto d
ay:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if gm == 44 {
		goto bn
	}
	if uint32(v) < uint32(f) {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto c
bn:
	c7 = v + 1
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = c7
	ay = c7
	goto I
bq:
	az = h + 212
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(az)+8)) = uint8(gp)
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(az))) = h + 221
	db = 0
	*(*int32)(unsafe.Add(a, uint32(h)+264)) = db
	gq = *(*int32)(unsafe.Add(a, uint32(h)+212))
	*(*uint8)(unsafe.Add(a, uint32(gq))) = uint8(db)
	dc = bt - v
	m.StepsLeft = b - 1
	gr = Fn15562(m, az, v, dc, d)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gt {
		goto br
	}
	gv = *(*int32)(unsafe.Add(a, uint32(h)+212))
	bu = 0
	m.StepsLeft = b - 1
	aA = Fn15942(m, h+8, gv, bu, bu, bu)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(h)+208)))
	if gx != 0 {
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(h)+268))
	bv = gy + dc
	if uint32(f) <= uint32(bv) {
		E = bv
		goto Q
	}
	aU = bv
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if gz != 32 {
		E = aU
		goto Q
	}
	dd = aU + 1
	if dd != f {
		aU = dd
		goto bs
	}
	E = f
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = E
	de = 1000
	if E == f {
		aD = E
		a3 = de
		goto R
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if gA != 59 {
		aD = E
		a3 = de
		goto R
	}
	bw = E + 1
	if uint32(f) <= uint32(bw) {
		ak = bw
		goto S
	}
	aV = bw
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if gB != 32 {
		ak = aV
		goto S
	}
	df = aV + 1
	if df != f {
		aV = df
		goto bt
	}
	ak = f
S:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = ak
	if ak == f {
		goto d
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if gC != 113 {
		goto d
	}
	bx = ak + 1
	if uint32(f) <= uint32(bx) {
		al = bx
		goto T
	}
	aW = bx
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if gD != 32 {
		al = aW
		goto T
	}
	dg = aW + 1
	if dg != f {
		aW = dg
		goto bu
	}
	al = f
T:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = al
	if al == f {
		goto d
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if gE != 61 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = al + 1
	aB = h + 268
	by = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(f) <= uint32(by) {
		P = by
		goto U
	}
	aX = by
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if gF != 32 {
		P = aX
		goto U
	}
	dh = aX + 1
	if dh != f {
		aX = dh
		goto bv
	}
	P = f
U:
	*(*int32)(unsafe.Add(a, uint32(aB))) = P
	di = -1
	if P == f {
		an = di
		goto n
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if uint32((dj-50)&255) < 254 {
		an = di
		goto n
	}
	bz = P + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz
	aY = dj*1000 - 48000
	if f == bz {
		an = aY
		goto n
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if gG != 46 {
		an = aY
		goto n
	}
	bA = P + 2
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA
	if bA == f {
		a0 = aY
		goto V
	}
	bB = bA
	am = 100
	aC = aY
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	bC = (gH - 48) & 255
	if 9 < uint32(bC) {
		a0 = aC
		goto V
	}
	if 0 < am {
		goto bx
	}
	if am != 0 {
		bD = am
		aZ = aC
		goto W
	}
	bD = -1
	aZ = aC + base.B2i32(4 < uint32(bC))
W:
	bE = bB + 1
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE
	if bE != f {
		bB = bE
		am = bD
		aC = aZ
		goto bw
	}
	a0 = aZ
V:
	if 1001 <= a0 {
		goto by
	}
	dk = a0
bz:
	an = dk
n:
	if an < 0 {
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+268))
	if uint32(f) <= uint32(bF) {
		a2 = bF
		goto X
	}
	a1 = bF
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if gJ != 32 {
		a2 = a1
		goto X
	}
	dl = a1 + 1
	if dl != f {
		a1 = dl
		goto bA
	}
	a2 = f
X:
	*(*int32)(unsafe.Add(a, uint32(h)+268)) = a2
	aD = a2
	a3 = an
R:
	if aD != f {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn18552(m, n, aA, a3, d)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gL = Fn15938(m, aA)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15975(m, h+212)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	goto az
bo:
	aT = v
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	c8 = gn - 32
	if int32(1)<<(uint(c8)%32)&134221825 != 0 {
		goto bC
	}
	c9 = 0
bD:
	if c9 != 0 {
		bt = aT
		goto bE
	}
	da = aT + 1
	if da != f {
		aT = da
		goto bB
	}
	bt = f
bE:
	if v != bt {
		goto bq
	}
	goto bp
bC:
	c9 = base.B2i32(uint32(c8) <= 27)
	goto bD
br:
	m.StepsLeft = b - 1
	Fn15975(m, az)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	goto c
bx:
	gI = base.I32_div_u_s(am, int32(10))
	bD = gI
	aZ = am*bC + aC
	goto W
by:
	dk = -1
	goto bz
aB:
	bH = 0
	m.StepsLeft = b - 1
	bI = Fn15942(m, g+28, dq, bH, bH, bH)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+228)))
	if g9 != 0 {
		goto bF
	}
	w = g + 232
	hc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hc {
		goto o
	}
	hd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if hd == 0 {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	ds = Fn15946(m, bI)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if ds != 0 {
		goto Y
	}
	hj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7
Y:
	hk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.StepsLeft = b - 1
	Fn15753(m, hk, ds, w)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
o:
	m.StepsLeft = b - 1
	hp = Fn15938(m, bI)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto aA
bF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	m.StepsLeft = b - 1
	ha = Fn15938(m, bI)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	cu = 0
	cv = l1
	ah = g
	cw = n
	cx = p
	cy = u
	cz = O
	goto a1
bI:
	hm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+4))
	m.StepsLeft = b - 1
	m.T0[hn].(func(*base.Module, int32))(m, bJ)
	a = m.M
	b = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	goto o
bG:
	m.StepsLeft = b - 1
	dr = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if dr == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	bJ = Fn15746(m, dr, 10034, 0, w)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hh {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bJ
	goto bH
bJ:
	hf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hf {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7
	goto o
aC:
	hw = *(*int32)(unsafe.Add(a, _consts[40]))
	if hw == 2 {
		goto Z
	}
	hx = 46124752
	du = 0
	hy = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if hy == du {
		goto bK
	}
bL:
	hA = *(*int32)(unsafe.Add(a, _consts[40]))
	if hA == 0 {
		goto bM
	}
	hB = *(*int32)(unsafe.Add(a, _consts[40]))
	if hB != 1 {
		dw = du
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h2 = *(*int32)(unsafe.Add(a, _consts[42]))
	dN = h2
	goto aD
Z:
	dM = *(*int32)(unsafe.Add(a, _consts[43]))
	if dM <= 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dM
	goto w
bN:
	if dw == 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	ao = Fn15897(m, d)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)))
	if hD <= 0 {
		goto bO
	}
bP:
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[43])) = h1
	*(*int32)(unsafe.Add(a, _consts[40])) = 2
	goto w
bK:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	hz = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(hz)
	goto bL
aa:
	goto bN
bM:
	dv = 1
	*(*int32)(unsafe.Add(a, _consts[40])) = dv
	dw = dv
	goto aa
bO:
	hE = *(*int32)(unsafe.Add(a, uint32(ao)+268))
	if hE == 0 {
		goto x
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ao)+272))
	if hF == 0 {
		goto x
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ao)+276))
	if hG == 0 {
		goto x
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ao)+288))
	if hH != 0 {
		goto bQ
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
ab:
	goto bP
bQ:
	m.StepsLeft = b - 1
	r = Fn15493(m, 56)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if r == 0 {
		goto bR
	}
	aF = m.G0
	o = aF + -64
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = -1
	a4 = ao + 268
	ny = *(*int64)(unsafe.Add(a, uint32(a4)+12))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = ny
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	hJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = hL
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	F = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	dx = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dx
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dx
	nz = *(*int64)(unsafe.Add(a, uint32(a4)+4))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = nz
	hM = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = hM
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = F
	hN = 8831255
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = hN
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 8568158
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 8601755
	bK = int32(*(*int8)(unsafe.Add(a, _consts[44])))
	if uint32((bK-48)&255) <= 9 {
		goto bS
	}
	dB = bK - 65
	if 25 < uint32(dB) {
		Q = F
		goto e
	}
	hP = int32(*(*int8)(unsafe.Add(a, _consts[45])))
	dC = hP - 65
	if 25 < uint32(dC) {
		Q = F
		goto e
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if hQ != 0 {
		Q = F
		goto e
	}
	Q = dB*26 + dC + 1001
e:
	dD = Q
bT:
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = dD
	R = 0
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = R
	hR = 8889501
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = hR
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 8568158
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 8601755
	bL = int32(*(*int8)(unsafe.Add(a, _consts[47])))
	if uint32((bL-48)&255) <= 9 {
		goto bU
	}
	dH = bL - 65
	if 25 < uint32(dH) {
		S = R
		goto f
	}
	hT = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	dI = hT - 65
	if 25 < uint32(dI) {
		S = R
		goto f
	}
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if hU != 0 {
		S = R
		goto f
	}
	S = dH*26 + dI + 1001
f:
	dJ = S
bV:
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = dJ
	dK = aF + -56
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dK
	dL = 0
	m.StepsLeft = b - 1
	hV = Fn18557(m, r, aF+-28, aF+-60, 1, 400, dL, dL)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = int32(uint32(hV)>>3) & 127
	hX = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if hX != 0 {
		goto bW
	}
bX:
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if hZ != 0 {
		goto bY
	}
bZ:
	m.G0 = o - -64
	*(*int32)(unsafe.Add(a, _consts[42])) = r
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[50])) = 11811
	goto ab
bR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	goto ab
bS:
	dy = int32(*(*int8)(unsafe.Add(a, _consts[45])))
	if uint32((dy-58)&255) < 246 {
		Q = F
		goto e
	}
	dz = int32(*(*int8)(unsafe.Add(a, _consts[46])))
	if uint32((dz-58)&255) < 246 {
		Q = F
		goto e
	}
	hO = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if hO != 0 {
		Q = F
		goto e
	}
	dA = 10
	dD = (bK*dA+dy)*dA + dz - 5327
	goto bT
bU:
	dE = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	if uint32((dE-58)&255) < 246 {
		S = R
		goto f
	}
	dF = int32(*(*int8)(unsafe.Add(a, _consts[49])))
	if uint32((dF-58)&255) < 246 {
		S = R
		goto f
	}
	hS = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if hS != 0 {
		S = R
		goto f
	}
	dG = 10
	dJ = (bL*dG+dE)*dG + dF - 5327
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn15876(m, dK)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn15876(m, aF+-28)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto bZ
aE:
	m.StepsLeft = b - 1
	ap = Fn15946(m, dO)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
	if ap == 0 {
		goto b0
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < h6 {
		goto ac
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+200)))
	if h7 != 0 {
		goto ac
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if h9 != 0 {
		goto b1
	}
ac:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = T
	dQ = 9059171
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = dQ
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = dQ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 8738240
	bN = int32(*(*int8)(unsafe.Add(a, _consts[53])))
	if uint32((bN-48)&255) <= 9 {
		goto b2
	}
	dU = bN - 65
	if 25 < uint32(dU) {
		U = T
		goto g
	}
	ib = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	dV = ib - 65
	if 25 < uint32(dV) {
		U = T
		goto g
	}
	ic = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if ic != 0 {
		U = T
		goto g
	}
	U = dU*26 + dV + 1001
g:
	dW = U
b3:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = dW
b4:
	dX = e + 36
	m.StepsLeft = b - 1
	ig = Fn15877(m, e+148, dX)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if ii != 0 {
		goto b5
	}
b6:
	ik = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ik {
		goto b
	}
	dY = e + 148
	aG = ap
	goto aF
b0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto b
b1:
	id = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn15898(m, e+36, id, ap, 0, d)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto b4
b2:
	dR = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	if uint32((dR-58)&255) < 246 {
		U = T
		goto g
	}
	dS = int32(*(*int8)(unsafe.Add(a, _consts[55])))
	if uint32((dS-58)&255) < 246 {
		U = T
		goto g
	}
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if ia != 0 {
		U = T
		goto g
	}
	dT = 10
	dW = (bN*dT+dR)*dT + dS - 5327
	goto b3
b5:
	m.StepsLeft = b - 1
	Fn15876(m, dX)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	goto b6
m:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bf
	ku = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ku == 1 {
		goto b7
	}
b8:
	kx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= kx {
		goto b
	}
	ky = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if ky != 0 {
		goto b9
	}
	kP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = kQ
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bf = aG
	goto m
aP:
	io = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eg = io << 2
	if eg != 0 {
		goto ca
	}
cb:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < eh {
		goto cc
	}
	ev = eh
cd:
	m.StepsLeft = b - 1
	iP = Fn15715(m, 11812, 11813, 10033, ev, d)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iP
	iR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iR {
		goto b
	}
	iS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	iT = Fn15493(m, iS<<2)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = iT
	iV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	ew = Fn15493(m, iV<<2)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ew
	iX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ew != 0 {
		goto ce
	}
	ex = 0
cf:
	if ex == 0 {
		goto cg
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	l = e + 36
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 100
	*(*int32)(unsafe.Add(a, uint32(l))) = e + 45
	if base.B2i32(bX < 101)|base.B2i32(ey < iY) != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	ez = Fn15493(m, bX)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if ez == 0 {
		goto ad
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if i0 != 0 {
		goto ch
	}
ci:
	i3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(i3)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
ad:
	bY = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if i4 <= bY {
		goto cj
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if kb == 0 {
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn15495(m, kc)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto b
aH:
	d3 = d0
	goto aI
aJ:
	d4 = d0
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto aQ
aM:
	V = a7
	d9 = 0 - (d7+1)&3
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 8738240
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(V+12))) = f2
	ea = 9059171
	*(*int32)(unsafe.Add(a, uint32(V+8))) = ea
	*(*int32)(unsafe.Add(a, uint32(V+4))) = ea
	*(*int64)(unsafe.Add(a, uint32(V+20))) = f2
	eb = V + 28
	ec = d9 + 1
	if ec != 0 {
		V = eb
		d9 = ec
		goto ck
	}
	ed = eb
	goto aN
ca:
	base.MemoryFill(m, ef, int32(0), eg)
	goto cb
cc:
	aH = bG
	bR = 0
	bS = D
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bT = 0
	if aH < bT {
		bU = bT
		goto ae
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if ip <= aH {
		bU = bT
		goto ae
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(iq+aH<<2)))
	bU = ir
ae:
	m.StepsLeft = b - 1
	aI = Fn15946(m, bU)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(g+52)))
	*(*int32)(unsafe.Add(a, uint32(it+bR))) = aI
	if aI == 0 {
		goto cm
	}
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iu {
		goto af
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+200)))
	if iv != 0 {
		goto af
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw))))
	if ix != 0 {
		goto cn
	}
af:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = W
	ej = 9059171
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ej
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ej
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 8738240
	bV = int32(*(*int8)(unsafe.Add(a, _consts[53])))
	if uint32((bV-48)&255) <= 9 {
		goto co
	}
	en = bV - 65
	if 25 < uint32(en) {
		X = W
		goto h
	}
	iz = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	eo = iz - 65
	if 25 < uint32(eo) {
		X = W
		goto h
	}
	iA = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if iA != 0 {
		X = W
		goto h
	}
	X = en*26 + eo + 1001
h:
	ep = X
cp:
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ep
cq:
	iD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eq = e + 36
	m.StepsLeft = b - 1
	aq = Fn15877(m, iD+bS, eq)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if iF != 0 {
		goto cr
	}
cs:
	iH = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if iH == 0 {
		goto ct
	}
cu:
	iO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iO {
		goto b
	}
	et = aH + 1
	eu = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if et < eu {
		aH = et
		bR = bR + 4
		bS = bS + 28
		goto cl
	}
	ev = eu
	goto cd
cm:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto b
cn:
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn15898(m, e+36, iB, aI, 0, d)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto cq
co:
	ek = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	if uint32((ek-58)&255) < 246 {
		X = W
		goto h
	}
	el = int32(*(*int8)(unsafe.Add(a, _consts[55])))
	if uint32((el-58)&255) < 246 {
		X = W
		goto h
	}
	iy = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if iy != 0 {
		X = W
		goto h
	}
	em = 10
	ep = (bV*em+ek)*em + el - 5327
	goto cp
cr:
	m.StepsLeft = b - 1
	Fn15876(m, eq)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	goto cs
ct:
	er = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	iI = Fn23713(m, er)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iJ = Fn15551(m, er, iI)
	a = m.M
	b = m.StepsLeft
	es = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	iK = Fn23713(m, es)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iL = Fn15551(m, es, iK)
	a = m.M
	b = m.StepsLeft
	bW = 37
	iM = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	iN = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	*(*int32)(unsafe.Add(a, uint32(aq)+24)) = ((iL+iJ*bW)*bW+iM)*bW + iN
	goto cu
ce:
	ex = iX
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto b
ch:
	i1 = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn15495(m, i1)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto ci
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cc
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if kr == 0 {
		bf = be
		goto m
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn15495(m, ks)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	bf = be
	goto m
z:
	if b9 <= 0 {
		cc = bd
		be = Z
		goto y
	}
	eP = 0
	ca = eP
	aM = eP
	ac = bd
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = *(*int32)(unsafe.Add(a, uint32(l)))
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke+aM))))
	if kf != 3 {
		at = ac
		goto p
	}
	kg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < kg {
		at = ac
		goto p
	}
	kh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cb = ki + ca
	m.StepsLeft = b - 1
	kj = Fn15734(m, kh, cb)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj != 0 {
		at = ac
		goto p
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn15730(m, kl, cb, aM, d)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < kn {
		at = ac
		goto p
	}
	eQ = ac << 2
	ko = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eQ+ko))) = cb
	kp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(kp+eQ))) = aM
	at = ac + 1
p:
	eR = aM + 1
	kq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eR < kq {
		ca = ca + 28
		aM = eR
		ac = at
		goto cv
	}
	cc = at
	be = Z
	goto y
cj:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if i5 <= 0 {
		cc = bY
		be = aG
		goto y
	}
	eA = 0
	z = dY
	Y = eA
	x = bY
	bZ = eA
	a9 = aG
	ar = D
	b0 = D
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = i6 + bZ
	if z != 0 {
		goto ag
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if i7&1 == 0 {
		goto ag
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(i8+b0)))
	i9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ja = 1
	*(*uint8)(unsafe.Add(a, uint32(i9+Y))) = uint8(ja)
	jb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jb {
		goto A
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	jd = Fn15734(m, jc, q)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if jd != 0 {
		goto cx
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn15730(m, jf, q, 0, d)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jh {
		goto A
	}
	eC = x << 2
	ji = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eC+ji))) = q
	jj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(jj+eC))) = 0
	aK = q
	H = x + 1
	Z = eB
	aa = ar
q:
	jV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jV {
		goto A
	}
	eK = Y + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eK < b5 {
		z = aK
		Y = eK
		x = H
		bZ = bZ + 28
		a9 = Z
		ar = aa
		b0 = b0 + 4
		goto cw
	}
	eL = 0
	if base.B2i32(b5 <= eL)|base.B2i32(aa <= eL) != 0 {
		bd = H
		b9 = b5
		goto z
	}
	eM = 0
	b6 = eM
	aL = eM
	ab = H
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l)))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(jZ+aL))))
	if j0 != 2 {
		I = ab
		goto r
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < j1 {
		I = ab
		goto r
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b7 = j3 + b6
	m.StepsLeft = b - 1
	j4 = Fn15734(m, j2, b7)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	if j4 != 0 {
		I = ab
		goto r
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn15730(m, j6, b7, aL, d)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < j8 {
		I = ab
		goto r
	}
	eN = ab << 2
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eN+j9))) = b7
	ka = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ka+eN))) = aL
	I = ab + 1
r:
	eO = aL + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b8 <= eO {
		bd = I
		b9 = b8
		goto z
	}
	if I < H+aa {
		b6 = b6 + 28
		aL = eO
		ab = I
		goto cy
	}
	bd = I
	b9 = b8
	goto z
cz:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if jW == 0 {
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn15495(m, jX)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto b
A:
	goto cz
ag:
	if z == 0 {
		goto ah
	}
	b1 = 0
	jk = *(*int32)(unsafe.Add(a, uint32(q)))
	jl = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	jm = Fn23706(m, jk, jl)
	a = m.M
	b = m.StepsLeft
	if jm != 0 {
		aJ = b1
		goto s
	}
	jn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	jp = Fn23706(m, jn, jo)
	a = m.M
	b = m.StepsLeft
	if jp != 0 {
		aJ = b1
		goto s
	}
	eD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if eD != jq {
		aJ = b1
		goto s
	}
	if 0 < eD {
		aJ = 1
		goto s
	}
	jr = *(*int32)(unsafe.Add(a, uint32(q)+8))
	js = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.StepsLeft = b - 1
	jt = Fn23706(m, jr, js)
	a = m.M
	b = m.StepsLeft
	aJ = base.B2i32(jt == 0)
s:
	if aJ == 0 {
		goto ah
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l)))
	jv = 1
	*(*uint8)(unsafe.Add(a, uint32(ju+Y))) = uint8(jv)
	jw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jw {
		ba = x
		goto B
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	jy = Fn15734(m, jx, q)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy != 0 {
		ba = x
		goto B
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn15730(m, jA, q, Y, d)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < jC {
		ba = x
		goto B
	}
	eE = x << 2
	jD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eE+jD))) = q
	jE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(jE+eE))) = Y
	ba = x + 1
B:
	aK = z
	H = ba
	Z = a9
	aa = ar
	goto q
cx:
	aK = q
	H = x
	Z = eB
	aa = ar
	goto q
ah:
	bb = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if jF <= bb {
		eI = bb
		goto cA
	}
	b3 = bb
	eF = bb
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b2)+28))
	bc = jG + b3
	b4 = 0
	jH = *(*int32)(unsafe.Add(a, uint32(q)))
	jI = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	jJ = Fn23706(m, jH, jI)
	a = m.M
	b = m.StepsLeft
	if jJ != 0 {
		as = b4
		goto t
	}
	jK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.StepsLeft = b - 1
	jM = Fn23706(m, jK, jL)
	a = m.M
	b = m.StepsLeft
	if jM != 0 {
		as = b4
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jN = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if eG != jN {
		as = b4
		goto t
	}
	if 0 < eG {
		as = 1
		goto t
	}
	jO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jP = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	m.StepsLeft = b - 1
	jQ = Fn23706(m, jO, jP)
	a = m.M
	b = m.StepsLeft
	as = base.B2i32(jQ == 0)
t:
	if as != 0 {
		goto cC
	}
	eH = eF + 1
	jR = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if eH < jR {
		b3 = b3 + 28
		eF = eH
		goto cB
	}
cC:
	eI = base.B2i32(as != 0)
cA:
	jS = *(*int32)(unsafe.Add(a, uint32(l)))
	eJ = jS + Y
	if eI == 0 {
		jU = 3
		*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(jU)
		aK = z
		H = x
		Z = a9
		aa = ar
		goto q
	}
	jT = 2
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(jT)
	aK = z
	H = x
	Z = a9
	aa = ar + 1
	goto q
b7:
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kw
	goto b8
b9:
	eS = e + 36
	kz = *(*int32)(unsafe.Add(a, uint32(c)))
	kA = *(*int32)(unsafe.Add(a, uint32(y)+36))
	m.StepsLeft = b - 1
	Fn18560(m, eS, kz, kA, d)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = eS
	kC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = e + 4
	kD = *(*int32)(unsafe.Add(a, uint32(c)))
	kE = *(*int32)(unsafe.Add(a, uint32(y)+32))
	m.StepsLeft = b - 1
	Fn18560(m, cd, kD, kE, d)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	kI = Fn18557(m, kC, cd, e+32, 1, 800, kG, kH)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	kK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if kK != 0 {
		goto cD
	}
cE:
	eT = 0
	kM = *(*int32)(unsafe.Add(a, uint32(d)))
	if kM <= eT {
		goto cF
	}
	eU = eT
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eU
	kN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if kN == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn15876(m, e+36)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto b
cD:
	m.StepsLeft = b - 1
	Fn15876(m, cd)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto cE
cF:
	eU = int32(uint32(kI)>>3)&127 + 1
	goto cG
cH:
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = aE
	eW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = eW
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+12))
	m.StepsLeft = b - 1
	bg = m.T0[k0].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = bg
	k2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < k2 {
		goto ai
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+200)))
	if k3 != 0 {
		goto ai
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bg)+32))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(k4))))
	if k5 != 0 {
		goto cI
	}
ai:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ad
	eX = 9059171
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = eX
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eX
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8738240
	ce = int32(*(*int8)(unsafe.Add(a, _consts[53])))
	if uint32((ce-48)&255) <= 9 {
		goto cJ
	}
	e1 = ce - 65
	if 25 < uint32(e1) {
		ae = ad
		goto i
	}
	k7 = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	e2 = k7 - 65
	if 25 < uint32(e2) {
		ae = ad
		goto i
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if k8 != 0 {
		ae = ad
		goto i
	}
	ae = e1*26 + e2 + 1001
i:
	e3 = ae
cK:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = e3
cL:
	t = aN + -32
	A = aN + -60
	j = aN + -24
	la = m.G0
	s = la - 32
	m.G0 = s
	lb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lb {
		goto cM
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e5 = -1
	cf = lc << 3
	bh = D
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ld == 0 {
		goto aj
	}
	le = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if le == 0 {
		goto cO
	}
cP:
	ll = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(ll)
	lm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	ln = Fn15724(m, lm, A, s+4)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if lp == 0 {
		goto aj
	}
	if j == 0 {
		goto u
	}
	lq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lq {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bh
	lr = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lr == 1 {
		goto cQ
	}
	ch = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if ch != 0 {
		goto cR
	}
cS:
	m.StepsLeft = b - 1
	e8 = Fn15493(m, 204)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	if e8 != 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
u:
	lA = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(lA)
	*(*int32)(unsafe.Add(a, uint32(t))) = ln
l:
	m.G0 = s + 32
	mj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if mj != 0 {
		goto cU
	}
cV:
	fq = 0
	ml = *(*int32)(unsafe.Add(a, uint32(d)))
	if ml <= fq {
		goto cW
	}
cX:
	fs = -1
	fu = fs
	fv = fs
	fw = fq
	fx = 0
	fy = g + 84
cY:
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fu
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(B))) = fw
	mq = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if mr != 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if cl == 0 {
		goto v
	}
	ms = *(*int32)(unsafe.Add(a, uint32(cl)))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+4))
	m.StepsLeft = b - 1
	m.T0[mt].(func(*base.Module, int32))(m, cl)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto v
aR:
	kU = *(*int32)(unsafe.Add(a, uint32(aE)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+8))
	m.StepsLeft = b - 1
	kW = m.T0[kV].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if kW != 0 {
		goto cH
	}
	goto aS
cI:
	m.StepsLeft = b - 1
	Fn15898(m, aN+-60, eW, bg, 0, d)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto cL
cJ:
	eY = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	if uint32((eY-58)&255) < 246 {
		ae = ad
		goto i
	}
	eZ = int32(*(*int8)(unsafe.Add(a, _consts[55])))
	if uint32((eZ-58)&255) < 246 {
		ae = ad
		goto i
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if k6 != 0 {
		ae = ad
		goto i
	}
	e0 = 10
	e3 = (ce*e0+eY)*e0 + eZ - 5327
	goto cK
cM:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(e4)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(e4)
	goto l
C:
	fp = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fp)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fp)
	goto l
cZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	goto C
c0:
	if bi < 0 {
		goto c1
	}
	mg = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(mg)
	mh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	mi = *(*int32)(unsafe.Add(a, uint32(mh+bi<<2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = mi
	goto l
aj:
	lB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	lD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	ci = Fn18557(m, lB, A, lC, lD, cf, lE, lF)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	if 0 <= ci {
		goto c2
	}
	bi = e5
	fb = cf
c3:
	if j == 0 {
		goto D
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fc = fb - lS<<3
	if fc <= 0 {
		goto D
	}
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(fd)))
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	m.StepsLeft = b - 1
	lV = m.T0[lU].(func(*base.Module, int32) int32)(m, fd)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	if lV == 0 {
		goto D
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(fe)))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+12))
	m.StepsLeft = b - 1
	bj = m.T0[lY].(func(*base.Module, int32) int32)(m, fe)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bj
	l2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < l2 {
		goto ak
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+200)))
	if l3 != 0 {
		goto ak
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if l5 != 0 {
		goto c4
	}
ak:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = af
	ff = 9059171
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8738240
	ck = int32(*(*int8)(unsafe.Add(a, _consts[53])))
	if uint32((ck-48)&255) <= 9 {
		goto c5
	}
	fj = ck - 65
	if 25 < uint32(fj) {
		ag = af
		goto j
	}
	l7 = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	fk = l7 - 65
	if 25 < uint32(fk) {
		ag = af
		goto j
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if l8 != 0 {
		ag = af
		goto j
	}
	ag = fj*26 + fk + 1001
j:
	fl = ag
c6:
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = fl
c7:
	fm = s + 4
	m.StepsLeft = b - 1
	mb = Fn15877(m, A, fm)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	md = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if md != 0 {
		goto c8
	}
c9:
	mf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < mf {
		goto da
	}
	e5 = bi
	cf = fc
	bh = bh + 1
	goto cN
cO:
	e6 = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	lf = Fn23713(m, e6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lg = Fn15551(m, e6, lf)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	lh = Fn23713(m, e7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	li = Fn15551(m, e7, lh)
	a = m.M
	b = m.StepsLeft
	cg = 37
	lj = *(*int32)(unsafe.Add(a, uint32(A)+16))
	lk = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ((li+lg*cg)*cg+lj)*cg + lk
	goto cP
cQ:
	ls = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ls
	goto u
cR:
	lt = *(*int32)(unsafe.Add(a, uint32(ch)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	m.StepsLeft = b - 1
	m.T0[lu].(func(*base.Module, int32))(m, ch)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto cS
cT:
	lx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	ly = Fn15943(m, e8, lx)
	a = m.M
	b = m.StepsLeft
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ly
	goto u
c2:
	if j != 0 {
		goto db
	}
dc:
	bi = int32(uint32(ci) >> 10)
	fb = ci & 1023
	goto c3
db:
	lH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lH {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bh
	lI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lI == 1 {
		goto dd
	}
	cj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cj != 0 {
		goto de
	}
df:
	m.StepsLeft = b - 1
	e9 = Fn15493(m, 204)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	if e9 == 0 {
		goto cZ
	}
	lO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	m.StepsLeft = b - 1
	lP = Fn15943(m, e9, lO)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	fa = lP
dg:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = fa
	lR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < lR {
		goto C
	}
	goto dc
dd:
	lJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fa = lJ
	goto dg
de:
	lK = *(*int32)(unsafe.Add(a, uint32(cj)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	m.StepsLeft = b - 1
	m.T0[lL].(func(*base.Module, int32))(m, cj)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto df
D:
	goto c0
c4:
	l9 = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn15898(m, s+4, l9, bj, 0, d)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto c7
c5:
	fg = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	if uint32((fg-58)&255) < 246 {
		ag = af
		goto j
	}
	fh = int32(*(*int8)(unsafe.Add(a, _consts[55])))
	if uint32((fh-58)&255) < 246 {
		ag = af
		goto j
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if l6 != 0 {
		ag = af
		goto j
	}
	fi = 10
	fl = (ck*fi+fg)*fi + fh - 5327
	goto c6
c8:
	m.StepsLeft = b - 1
	Fn15876(m, fm)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto c9
da:
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fn)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fn)
	goto l
c1:
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fo)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fo)
	goto l
cU:
	m.StepsLeft = b - 1
	Fn15876(m, A)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	goto cV
dh:
	mn = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 0
	mo = *(*int32)(unsafe.Add(a, uint32(k)+60))
	mp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(k)+32))
	fu = ft
	fv = mo
	fw = mn
	fx = fr
	fy = mp + ft<<2
	goto cY
cW:
	fr = 1
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+36)))
	if mm&fr != 0 {
		goto dh
	}
	goto cX
aT:
	mw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 0 <= mw {
		goto di
	}
	if aQ == 0 {
		J = bk
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	J = bk
E:
	fD = 156
	fE = 0
	if base.B2i32(d == fE)|base.B2i32(J < fE) != 0 {
		goto F
	}
	mC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < mC {
		goto F
	}
	if J < fD {
		goto dj
	}
	if fD == J {
		goto dk
	}
	fG = 15
dl:
	fH = fG
dm:
	*(*int32)(unsafe.Add(a, uint32(d))) = fH
F:
	fI = J
	goto aU
di:
	if aQ == 0 {
		goto dn
	}
	my = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mz = *(*int32)(unsafe.Add(a, uint32(fz)+32))
	mA = *(*int32)(unsafe.Add(a, uint32(my)+32))
	m.StepsLeft = b - 1
	mB = Fn23706(m, mz, mA)
	a = m.M
	b = m.StepsLeft
	if mB == 0 {
		goto do
	}
	fA = 2
dp:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fA
	fB = fz
dq:
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+32))
	m.StepsLeft = b - 1
	aO = Fn23713(m, fC)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(156 < aO)|base.B2i32(aO == 0) != 0 {
		J = aO
		goto E
	}
	base.MemoryCopy(m, bq, fC, aO)
	J = aO
	goto E
dn:
	mx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fB = mx
	goto dq
do:
	fA = 1
	goto dp
dj:
	fF = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+J))) = uint8(fF)
	mD = *(*int32)(unsafe.Add(a, uint32(d)))
	if mD == -124 {
		fH = fF
		goto dm
	}
	goto F
dk:
	fG = -124
	goto dl
aV:
	fK = cn
	fL = fJ
	co = cn
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(mI+co)))
	if cp != 0 {
		goto ds
	}
	cq = fL
dt:
	fM = fK + 1
	if fM < cq {
		fK = fM
		fL = cq
		co = co + 4
		goto dr
	}
	goto aW
ds:
	mJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	m.StepsLeft = b - 1
	m.T0[mK].(func(*base.Module, int32))(m, cp)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cq = mM
	goto dt
aX:
	fN = cr - 4
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO != 0 {
		goto du
	}
dv:
	m.StepsLeft = b - 1
	Fn15508(m, fN)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto aY
du:
	cs = fO * 28
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = cr + cs
	mP = *(*int32)(unsafe.Add(a, uint32(fP-16)))
	if mP != 0 {
		goto dx
	}
dy:
	fQ = cs - 28
	if fQ != 0 {
		cs = fQ
		goto dw
	}
	goto dv
dx:
	m.StepsLeft = b - 1
	Fn15876(m, fP-28)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto dy
aZ:
	mY = *(*int32)(unsafe.Add(a, uint32(ct)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+4))
	m.StepsLeft = b - 1
	m.T0[mZ].(func(*base.Module, int32))(m, ct)
	a = m.M
	b = m.StepsLeft
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	goto a0
a2:
	m1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+4))
	m.StepsLeft = b - 1
	m.T0[m2].(func(*base.Module, int32))(m, cA)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	goto a3
a4:
	m4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	m.StepsLeft = b - 1
	m.T0[m5].(func(*base.Module, int32))(m, cB)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	goto a5
a6:
	m7 = *(*int32)(unsafe.Add(a, uint32(cC)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+4))
	m.StepsLeft = b - 1
	m.T0[m8].(func(*base.Module, int32))(m, cC)
	a = m.M
	b = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto a7
a8:
	cK = 0
	fU = fR
	fV = fT
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = *(*int32)(unsafe.Add(a, uint32(K)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	cL = *(*int32)(unsafe.Add(a, uint32(ne+cK)))
	if cL != 0 {
		goto dA
	}
	cM = fV
dB:
	fW = fU + 1
	if fW < cM {
		cK = cK + 12
		fU = fW
		fV = cM
		goto dz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(K)))
	if fX == 0 {
		goto P
	}
	bl = fX
	goto a9
dA:
	nf = *(*int32)(unsafe.Add(a, uint32(cL)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+4))
	m.StepsLeft = b - 1
	m.T0[ng].(func(*base.Module, int32))(m, cL)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cM = ni
	goto dB
ba:
	nk = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.StepsLeft = b - 1
	Fn15495(m, nk)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn16612(m, 0, 8705732)
	a = m.M
	b = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 2
	av = C
	goto k
dC:
	m.StepsLeft = b - 1
	aP = Fn5030(m, L&2147483640+24)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aP))) = 94489280513
	fY = aP + 16
	if L != 0 {
		goto dD
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(au))) = aP
	nv = 0
	*(*uint8)(unsafe.Add(a, uint32(fY+L))) = uint8(nv)
	av = C
	goto k
bd:
	nt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if nt != 0 {
		goto dC
	}
	goto be
dD:
	base.MemoryCopy(m, fY, C+16, L)
	goto dE
}
func Fn19951(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var hL, h, hM, u, hN, dH, hO, bO, hP, hQ, dI, hR, bP, hS, hT, bQ int32
	var hU, dJ, hV, bR, hW, hX, hY, at, hZ, h0, h1, h2, h3, h4, h5, h6 int32
	var dK, dL, dM, dN, h7, au, h8, v, h9, bS, ia, av, dO, dP, ib, dQ int32
	var dR, ic, id, ie, ig, bT, bU, am, ih, ii, ij, dS, P, ik, dT, il int32
	var bV, T, aw, dU, an, im, ax, bW, in, dV, ay, bX, bY, dW, io, ip int32
	var bZ, b0, iq, az, b1, dX, dY, dZ, d0, d1, d2, d3, aA, Q, ir, is int32
	var d4, b2, b3, d5, it, d6, d7, iu, iv, d8, iw, ix, iy, iz, d9, iA int32
	var iB, iC, iD, iE, iF, iG, b4, ea, iH, eb, iI, ec, w, iJ, iK, iL int32
	var ah, iM, aB, iN, ed, ee, iO, iP, iQ, iR, ai, aC, ef, iS, q, U int32
	var iT, iU, eg, eh, iV, b5, iW, iX, b6, b7, aD, aE, aF, iY, iZ, b8 int32
	var i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, b9, jd, je int32
	var jf, ei, ej, ca, jg, x, aj, jh, aG, ji, ek, el, jj, jk, jl, jm int32
	var ak, aH, em, jn, r, V, jo, jp, en, jq, cb, jr, js, cc, cd, aI int32
	var aJ, aK, jt, ju, ce, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, jM, jN, jO, eo, jP, jQ, W, jR, jS, jT int32
	var X, jU, jV, Y, B, jW, cf, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var Z, j6, j7, aa, C, j8, cg, j9, ka, kb, kc, kd, ke, kf, kg, kh int32
	var ab, ki, kj, ac, D, kk, ch, kl, km, kn, ko, ep, kp, kq, kr, ks int32
	var ad, kt, ku, ae, E, kv, ci, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var af, kF, kG, A, z, kH, cj, kI, kJ, kK, kL, ck, kM, kN, kO, kP int32
	var F, kQ, cl, kR, R, kS, kT, al, aL, eq, aM, er, es, O, et, cm int32
	var cn, eu, co, cp, ev, kU, ew, ex, ey, ez, eA, eB, eC, G, H, eD int32
	var kV, eE, kW, eF, kX, eG, kY, aN, kZ, k0, k1, k2, eH, cq, eI, cr int32
	var eJ, k3, k4, k5, k6, eK, eL, ao, k7, k8, ag, I, k9, cs, la, lb int32
	var lc, ld, aO, le, lf, lg, lh, ct, li, lj, ap, lk, ll, lm, ln, lo int32
	var lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE int32
	var eM, lF, lG, lH, cu, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, lV, lW, s, p, lX, cv, lY, aP, eN, eO, eP, lZ, l1, l2 int32
	var l3, l4, cw, l5, aQ, eQ, eR, J, l6, cx, l7, aR, eS, eT, l8, l9 int32
	var ma, mb, mc, md, me, mf, i, e, mg, cy, mh, aS, eU, eV, eW, mi int32
	var mj, mk, ml, mm, cz, mn, aT, eX, eY, eZ, mo, mp, mq, mr, ms, cA int32
	var mt, aU, e0, e1, e2, mu, mv, mw, mx, my, cB, mz, aV, e3, e4, e5 int32
	var mA, mB, mC, mD, mE, cC, mF, aW, e6, e7, e8, mG, mH, mI, mJ, mK int32
	var cD, mL, aX, e9, fa, fb, mM, mN, mO, mP, mQ, cE, mR, aY, fc, fd int32
	var fe, mS, mT, mU, mV, ff, mW, j, f, mX, cF, mY, aZ, fg, fh, fi int32
	var mZ, m0, m1, m2, m3, cG, m4, a0, fj, fk, fl, m5, m6, m7, m8, m9 int32
	var cH, na, a1, fm, fn, fo, nb, nc, nd, ne, nf, cI, ng, a2, fp, fq int32
	var fr, nh, ni, nj, nk, nl, cJ, nm, a3, fs, ft, fu, nn, no, np, nq int32
	var nr, cK, ns, a4, fv, fw, fx, nt, nu, nv, nw, nx, cL, ny, a5, fy int32
	var fz, fA, nz, nA, nB, nC, nD, d, c, nE, cM, nF, a6, fB, fC, fD int32
	var nG, nH, nI, nJ, nK, cN, nL, a7, fE, fF, fG, nM, nN, nO, nP, nQ int32
	var cO, nR, a8, fH, fI, fJ, nS, nT, nU, nV, nW, cP, nX, a9, fK, fL int32
	var fM, nY, nZ, n0, n1, n2, cQ, n3, ba, fN, fO, fP, n4, n5, n6, n7 int32
	var n8, cR, n9, bb, fQ, fR, fS, oa, ob, oc, od, oe, cS, of, bc, fT int32
	var fU, k, og, cT, oh, bd, fV, fW, oi, oj, ok, ol, om, on, oo, op int32
	var cU, oq, be, fX, fY, or, cV, os, bf, fZ, f0, ot, ou, ov, ow, ox int32
	var oy, oz, oA, cW, oB, bg, f1, f2, oC, cX, oD, bh, f3, f4, oE, oF int32
	var oG, oH, oI, oJ, oK, oL, cY, oM, bi, f5, f6, oN, cZ, oO, bj, f7 int32
	var f8, oP, oQ, oR, oS, oT, oU, oV, bk, oW, g, c0, oX, oY, oZ, o0 int32
	var f9, bl, o1, o2, K, o3, bm, ga, gb, gc, gd, ge, o4, c1, gf, c2 int32
	var gg, gh, gi, o5, c3, gj, gk, o6, o7, o8, c4, gl, o9, pa, pb, pc int32
	var c5, pd, gm, bn, c6, pe, bo, gn, pf, c7, bp, c8, gp, gq, gr, bq int32
	var pg, gs, gt, gu, br, gv, bs, ph, pi, gw, pj, pk, pl, c9, bt, pm int32
	var pn, y, po, bu, pp, gx, pq, gy, pr, ps, pt, da, gz, pu, gA, gB int32
	var gC, gD, gE, pv, db, gF, dc, gG, gH, gI, pw, dd, gJ, gK, px, py int32
	var pz, de, gL, pA, pB, pC, pD, pE, pF, pG, pH, df, pI, pJ, pK, pL int32
	var bv, gM, pM, gN, gO, pN, aq, bw, ar, gP, pO, gQ, bx, pP, dg, by int32
	var gR, bz, gS, pQ, bA, gT, pR, dh, bB, di, gU, gV, gW, bC, pS, gX int32
	var pT, pU, pV, pW, pX, gY, dj, pY, pZ, gZ, p0, p1, g0, p2, g1, dk int32
	var g2, g3, g4, bD, dl, p3, dm, t, g5, p4, g6, p5, g7, p6, p7, p8 int32
	var dn, g8, p9, qa, g9, qb, as, bE, do, ha, dp, qc, qd, qe, bF, qf int32
	var qg, hb, hc, hd, he, qh, qi, qj, dq, hf, qk, ql, hg, L, qm, dr int32
	var qn, qo, qp, qq, hh, qr, qs, qt, qu, ds, qv, hi, qw, bG, S, qx int32
	var qy, hj, qz, qA, hk, qB, qC, qD, hl, hm, qE, qF, qG, hn, qH, ho int32
	var hp, qI, qJ, qK, qL, qM, qN, qO, qP, bH, qQ, qR, N, qS, dt, qT int32
	var qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, hq, q5, q6, hr, q7 int32
	var q8, hs, l, ht, hu, hv, q9, n, ra, du, rb, bI, hw, hx, o, rc int32
	var dv, rd, bJ, hy, hz, hA, dw, re, rf, rg, rh, ri, rj, rk, rl, dx int32
	var rm, bK, hB, hC, rn, dy, ro, bL, hD, hE, rp, rq, rr, rs, rt, ru int32
	var rv, rw, dz, rx, bM, hF, hG, ry, dA, rz, bN, hH, hI, hJ, rA, rB int32
	var rC, rD, rE, rF, rG, dB, dC, dD, rH, rI, dE, dF int32
	var dG, hK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iJ, i2, i4, i6, i8, ja, jx, jz, jB, jD, jF, jJ, jN, jS, j3, kf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kq, kC, kN, lf, l1, l9, mc, mj, mp, mv, mB, mH, mN, mT, m0, m6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nc, ni, no, nu, nA, nH, nN, nT, nZ, n5, ob, oj, om, ou, ox, oF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oI, oQ, oT, pb, pC, pJ, pT, qf, qs, qB, qI, qY, q1, q3, q5, q7
	_, _, _, _, _, _, _ = rf, ri, rq, rt, rB, rE, rH
	hL = m.G0
	h = hL - 304
	m.G0 = h
	hM = *(*int32)(unsafe.Add(a, _consts[57]))
	if hM != 0 {
		dE = h
		dF = 1
		goto k
	}
	m.StepsLeft = b - 1
	u = Fn15493(m, 196)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if u != 0 {
		goto R
	}
S:
	dK = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = dK
	dE = h
	dF = dK
k:
	m.G0 = dE + 304
	m.StepsLeft = b
	return dF
T:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(h)+292)) = dL
	dM = h + 292
	m.StepsLeft = b - 1
	dN = Fn15835(m, 8450106, dL, dM)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn15843(m, dN, 43802672, 0, dM)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = 43802700
	v = h + 228
	h9 = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(h9)
	*(*int32)(unsafe.Add(a, uint32(v))) = 11519572
	bS = *(*int32)(unsafe.Add(a, uint32(h+224)))
	if bS == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	av = Fn15534(m, bS)
	a = m.M
	b = m.StepsLeft
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if av <= 1023 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = av
	dP = dO | -32
W:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bS
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(dP)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = av + 1
X:
	ib = *(*int32)(unsafe.Add(a, uint32(h)+224))
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ib
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+292))
	if dQ == 7 {
		goto Y
	}
	if 0 < dQ {
		goto l
	}
	if au == 0 {
		goto Z
	}
	ig = *(*int32)(unsafe.Add(a, uint32(au)+108))
	bT = ig
aa:
	if bT <= 0 {
		goto l
	}
	bU = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	am = Fn15830(m, au, bU, 0, h+292)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(h)+292))
	if ii <= 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	Fn15818(m, am)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
ae:
	eo = bU + 1
	if bT != eo {
		bU = eo
		goto ab
	}
l:
	m.StepsLeft = b - 1
	Fn15818(m, au)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15818(m, dN)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn15493(m, 76)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if W != 0 {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	X = Fn15493(m, 80)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if X != 0 {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Z = Fn15493(m, 80)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if Z != 0 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	ab = Fn15493(m, 80)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if ab != 0 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	ad = Fn15493(m, 76)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ad != 0 {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	af = Fn15493(m, 228)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if af != 0 {
		goto ap
	}
aq:
	m.StepsLeft = b - 1
	ao = Fn15493(m, 148)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if ao == 0 {
		goto m
	}
	k8 = m.G0
	ag = k8 - 80
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 43800826
	I = ag + 16
	k9 = 8
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(k9)
	*(*int32)(unsafe.Add(a, uint32(I))) = 11519572
	cs = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if cs == 0 {
		goto ar
	}
	lb = int32(*(*uint16)(unsafe.Add(a, uint32(cs+34))))
	if lb != 0 {
		goto as
	}
	ld = 552
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cs
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(ld)
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 18
n:
	m.StepsLeft = b - 1
	aO = Fn19934(m, ao, I, 0)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lf = Fn15607(m, I)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = lh
	*(*int64)(unsafe.Add(a, uint32(aO)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = 43800872
	ct = aO + 84
	li = 32
	*(*uint16)(unsafe.Add(a, uint32(ct)+6)) = uint16(li)
	lj = 34
	*(*uint16)(unsafe.Add(a, uint32(ct)+4)) = uint16(lj)
	*(*int32)(unsafe.Add(a, uint32(ct))) = 11519572
	m.G0 = ag + 80
	ap = 0
	if base.B2i32(ab == ap)|(base.B2i32(af == ap)|base.B2i32(W == ap)|(base.B2i32(X == ap)|base.B2i32(Z == ap))) != 0 {
		goto m
	}
	if ad != 0 {
		goto at
	}
m:
	if W != 0 {
		goto au
	}
av:
	if X != 0 {
		goto aw
	}
ax:
	if Z != 0 {
		goto ay
	}
az:
	if ab != 0 {
		goto aA
	}
aB:
	if ad != 0 {
		goto aC
	}
aD:
	if af != 0 {
		goto aE
	}
aF:
	if ao != 0 {
		goto aG
	}
aH:
	eM = *(*int32)(unsafe.Add(a, _consts[57]))
	if eM != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	dB = h
	dC = 0
	dD = v
o:
	m.StepsLeft = b - 1
	rH = Fn15607(m, dD)
	a = m.M
	b = m.StepsLeft
	rI = m.ExcPending
	if rI == 0 {
		dE = dB
		dF = dC
		goto k
	}
a:
	m.StepsLeft = b
	return 0
R:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = dH
	hO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hO <= dH {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = 0
e:
	m.StepsLeft = b - 1
	bQ = Fn15745(m, u+116, 11, l0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(u)+140)) = dJ
	hV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dJ < hV {
		goto aM
	}
	bR = u + 144
	m.StepsLeft = b - 1
	Fn15717(m, bR, 641, l0)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < hX) {
		*(*int32)(unsafe.Add(a, uint32(u)+140)) = bR
		*(*int32)(unsafe.Add(a, uint32(bR)+16)) = 10034
	}
aM:
	hY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(hY)+20)) = 12918
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = 10034
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = 10930
	m.StepsLeft = b - 1
	at = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if at != 0 {
		goto aN
	}
aO:
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+60))
	*(*int32)(unsafe.Add(a, uint32(h2)+20)) = 10190
	*(*int32)(unsafe.Add(a, _consts[57])) = u
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h3 <= 0 {
		goto T
	}
	m.StepsLeft = b - 1
	h4 = Fn19856(m, u)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, h4)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto S
aP:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = 10034
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = dI
	hR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dI < hR {
		goto e
	}
	bP = u - -64
	m.StepsLeft = b - 1
	Fn15717(m, bP, 149, l0)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < hT {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = 10034
	goto e
aK:
	bO = u + 8
	m.StepsLeft = b - 1
	Fn15716(m, bO, 10929, 10930, 0, l0)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if hQ <= 0 {
		goto aP
	}
	goto aL
aN:
	h0 = 2
	*(*uint16)(unsafe.Add(a, uint32(at)+4)) = uint16(h0)
	*(*int32)(unsafe.Add(a, uint32(at))) = 11519572
	m.StepsLeft = b - 1
	Fn15753(m, bQ, at, l0)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto aO
U:
	ia = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(ia)
	goto X
V:
	dP = dO&31 | av<<5
	goto W
Y:
	dR = *(*int32)(unsafe.Add(a, _consts[57]))
	if dR != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, _consts[57])) = 0
	dB = h
	dC = 0
	dD = v
	goto o
aQ:
	m.StepsLeft = b - 1
	ic = Fn19856(m, dR)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, ic)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto aR
Z:
	bT = 0
	goto aa
aS:
	m.StepsLeft = b - 1
	Fn15818(m, am)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jN = Fn15607(m, P)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto ae
ac:
	if am == 0 {
		goto aT
	}
	ij = *(*int32)(unsafe.Add(a, uint32(am)))
	dS = ij
aU:
	m.StepsLeft = b - 1
	P = Fn15599(m, h+160, dS, -1)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if dT&1 != 0 {
		goto f
	}
	il = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = base.I32_extend16_s(dT)
	if bV < 0 {
		goto aV
	}
	T = bV >> 5
aW:
	if T < 0 {
		goto f
	}
	aw = T >> 31 & T
	dU = T - aw
	if uint32(T) < uint32(dU) {
		goto aX
	}
	an = dU
aY:
	if an == 0 {
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bV&2 != 0 {
		goto aZ
	}
	ax = im
a0:
	bW = 0
	in = *(*int32)(unsafe.Add(a, uint32(h)+168))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(h)+164)))
	if dV < bW {
		goto a1
	}
	ay = dV >> 5
a2:
	bX = 0
	bY = -1
	if base.B2i32(ax == bX)|(base.B2i32(an == bX)|base.B2i32(aw < bX)) != 0 {
		aA = bY
		goto g
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if dW&1 != 0 {
		aA = bY
		goto g
	}
	if an < 0 {
		goto a3
	}
a4:
	ip = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bZ = base.I32_extend16_s(dW)
	if bZ&2 != 0 {
		goto a5
	}
	b0 = ip
a6:
	iq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if bZ < 0 {
		goto a7
	}
	az = bZ >> 5
a8:
	if bW < az {
		goto a9
	}
	b1 = az
ba:
	dX = az - b1
	if ay < dX {
		goto bb
	}
	dY = dX
bc:
	dZ = 0
	if dZ <= ay {
		goto bd
	}
	d0 = dZ
be:
	d1 = 1
	m.StepsLeft = b - 1
	d2 = Fn15532(m, b0+b1<<1, d0, ax+aw<<(uint(d1)%32), an)
	a = m.M
	b = m.StepsLeft
	if d2 != 0 {
		goto bf
	}
	d3 = -1
bg:
	aA = d3
g:
	if aA != -1 {
		goto aS
	}
f:
	m.StepsLeft = b - 1
	Q = Fn15831(m, am, 0, h+292)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if Q == 0 {
		goto bh
	}
	is = *(*int32)(unsafe.Add(a, uint32(Q)))
	d4 = is
bi:
	b2 = d4
	b3 = h + 158
	d5 = 1
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint16)(unsafe.Add(a, uint32(b3))) = uint16(it)
	d6 = 1
	d7 = d5 - d6
	if d7 != 0 {
		b2 = b2 + d6
		b3 = b3 + 2
		d5 = d7
		goto bj
	}
	iu = *(*int32)(unsafe.Add(a, uint32(h)+292))
	if 0 < iu {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+152)) = 0
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(h)+158)))
	switch iv - 97 {
	case 0:
		goto bk
	default:
	case 5, 8:
		goto bl
	}
h:
	m.StepsLeft = b - 1
	Fn15818(m, Q)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jJ = Fn15607(m, P)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	goto ad
aT:
	dS = 0
	goto aU
aV:
	T = il
	goto aW
aX:
	an = T
	goto aY
aZ:
	ax = h + 234
	goto a0
a1:
	ay = in
	goto a2
a3:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(ax+aw<<1))))
	if io == 0 {
		aA = bY
		goto g
	}
	goto a4
a5:
	b0 = P + 6
	goto a6
a7:
	az = iq
	goto a8
a9:
	b1 = bW
	goto ba
bb:
	dY = ay
	goto bc
bd:
	d0 = dY
	goto be
bf:
	d3 = (d2 - b0) >> (uint(d1) % 32)
	goto bg
bh:
	d4 = 0
	goto bi
bk:
	b9 = h + 292
	if b9 != 0 {
		goto bm
	}
bn:
	ca = 0
p:
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = ca
	jg = *(*int32)(unsafe.Add(a, _consts[57]))
	x = h + 88
	aj = *(*int32)(unsafe.Add(a, uint32(h)+152))
	jh = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(jh)
	*(*int32)(unsafe.Add(a, uint32(x))) = 11519572
	aG = *(*int32)(unsafe.Add(a, uint32(h+80)))
	if aG == 0 {
		goto bo
	}
	ek = -1
	el = base.B2i32(aj == ek)
	if el&0|base.B2i32(aj < ek) != 0 {
		goto q
	}
	if el|0 != 0 {
		goto bp
	}
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(aG+aj<<1))))
	if jj != 0 {
		goto q
	}
	ak = aj
	aH = 8
r:
	if ak <= 1023 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ak
	em = aH | -32
br:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aG
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(em)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak + 1
s:
	jn = m.G0
	r = jn - 272
	m.G0 = r
	m.StepsLeft = b - 1
	V = Fn15493(m, 84)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if V != 0 {
		goto bs
	}
bt:
	m.G0 = r + 272
	m.StepsLeft = b - 1
	jF = Fn15607(m, x)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(h)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = jH
	goto h
bl:
	d8 = h + 292
	m.StepsLeft = b - 1
	iw = Fn15845(m, Q, 8726659, h+152, d8)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(h)+158)))
	iz = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+92)) = uint16(iz)
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = 0
	m.StepsLeft = b - 1
	d9 = Fn15845(m, Q, 8577667, h+300, d8)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = d9
	iB = *(*int32)(unsafe.Add(a, uint32(h)+292))
	if iB <= 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn15590(m, h+88)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
bv:
	iG = *(*int32)(unsafe.Add(a, uint32(h)+96))
	b4 = int32(*(*int16)(unsafe.Add(a, uint32(h)+92)))
	if b4 < 0 {
		goto bw
	}
	ea = b4 >> 5
bx:
	if ea != 0 {
		goto by
	}
	ec = 1
bz:
	w = h + 88
	m.StepsLeft = b - 1
	iJ = Fn15607(m, w)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = iw
	iL = *(*int32)(unsafe.Add(a, _consts[57]))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+152))
	iM = 8
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(iM)
	*(*int32)(unsafe.Add(a, uint32(w))) = 11519572
	aB = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if aB == 0 {
		goto bA
	}
	ed = -1
	ee = base.B2i32(ah == ed)
	if ee&0|base.B2i32(ah < ed) != 0 {
		goto t
	}
	if ee|0 != 0 {
		goto bB
	}
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(aB+ah<<1))))
	if iO != 0 {
		goto t
	}
	ai = ah
	aC = 8
u:
	if ai <= 1023 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ai
	ef = aC | -32
bD:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aB
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai + 1
v:
	iS = m.G0
	q = iS - 272
	m.G0 = q
	m.StepsLeft = b - 1
	U = Fn15493(m, 84)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	if U == 0 {
		goto bE
	}
	iU = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+8)) = uint16(iU)
	*(*int64)(unsafe.Add(a, uint32(U)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 11519572
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = base.B2i32(ec != eg)
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if eh&17 != 0 {
		b5 = eg
		goto w
	}
	if eh&2 != 0 {
		b5 = h + 94
		goto w
	}
	iV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b5 = iV
w:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b5
	m.StepsLeft = b - 1
	Fn15600(m, U+4, 1, q+8, -1)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = iX
	b6 = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+212)) = uint16(b6)
	b7 = 11519572
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = b7
	*(*uint16)(unsafe.Add(a, uint32(q)+148)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(q)+144)) = b7
	*(*uint16)(unsafe.Add(a, uint32(q)+84)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = b7
	aD = q + 208
	aE = q + 144
	aF = q + 80
	m.StepsLeft = b - 1
	Fn19736(m, P, aD, aE, aF, q+79)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(iZ)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 11519572
	b8 = q + 12
	m.StepsLeft = b - 1
	Fn19737(m, aD, aE, aF, b8)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19860(m, iL, b8, aD, aE, aF, U, base.B2i32(iy == 102))
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i2 = Fn15607(m, b8)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i4 = Fn15607(m, aF)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i6 = Fn15607(m, aE)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i8 = Fn15607(m, aD)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
bF:
	m.G0 = q + 272
	m.StepsLeft = b - 1
	ja = Fn15607(m, w)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = jc
	goto h
bu:
	*(*int32)(unsafe.Add(a, uint32(h)+296)) = d9
	iC = *(*int32)(unsafe.Add(a, uint32(h)+300))
	m.StepsLeft = b - 1
	Fn15600(m, h+88, 1, h+296, iC)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(h)+296))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = iE
	goto bv
bw:
	ea = iG
	goto bx
by:
	iH = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if b4&2 != 0 {
		goto bG
	}
	eb = iH
bH:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	ec = base.B2i32(iI != 70)
	goto bz
bG:
	eb = h + 94
	goto bH
bA:
	iN = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(iN)
	goto v
bB:
	if ah != -1 {
		ai = ah
		aC = 8
		goto u
	}
	m.StepsLeft = b - 1
	iQ = Fn15534(m, aB)
	a = m.M
	b = m.StepsLeft
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	ai = iQ
	aC = iR
	goto u
t:
	iP = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(iP)
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
	goto v
bC:
	ef = aC&31 | ai<<5
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(h+292))) = 7
	goto bF
bm:
	jd = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 0 < jd {
		ca = 0
		goto p
	}
	if Q != 0 {
		goto bI
	}
	ej = 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b9))) = ej
	goto bn
bI:
	je = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	m.StepsLeft = b - 1
	ei = Fn15792(m, je+20, jf, h+152)
	a = m.M
	b = m.StepsLeft
	if ei != 0 {
		ca = ei
		goto p
	}
	ej = 17
	goto bJ
bo:
	ji = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(ji)
	goto s
bp:
	if aj != -1 {
		ak = aj
		aH = 8
		goto r
	}
	m.StepsLeft = b - 1
	jl = Fn15534(m, aG)
	a = m.M
	b = m.StepsLeft
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	ak = jl
	aH = jm
	goto r
q:
	jk = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(jk)
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	goto s
bq:
	em = aH&31 | ak<<5
	goto br
bs:
	jp = 2
	*(*uint16)(unsafe.Add(a, uint32(V)+8)) = uint16(jp)
	*(*int64)(unsafe.Add(a, uint32(V)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = 6
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 11519572
	en = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if en&17 != 0 {
		cb = 0
		goto x
	}
	if en&2 != 0 {
		cb = h + 94
		goto x
	}
	jq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cb = jq
x:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cb
	m.StepsLeft = b - 1
	Fn15600(m, V+4, 1, r+8, -1)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	js = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = js
	cc = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+212)) = uint16(cc)
	cd = 11519572
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = cd
	*(*uint16)(unsafe.Add(a, uint32(r)+148)) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = cd
	*(*uint16)(unsafe.Add(a, uint32(r)+84)) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = cd
	aI = r + 208
	aJ = r + 144
	aK = r + 80
	m.StepsLeft = b - 1
	Fn19736(m, P, aI, aJ, aK, r+79)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	ju = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(ju)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 11519572
	ce = r + 12
	m.StepsLeft = b - 1
	Fn19737(m, aI, aJ, aK, ce)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19860(m, jg, ce, aI, aJ, aK, V, 1)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jx = Fn15607(m, ce)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jz = Fn15607(m, aK)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jB = Fn15607(m, aJ)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jD = Fn15607(m, aI)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto bt
af:
	m.StepsLeft = b - 1
	jS = Fn19865(m, W)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto ag
ah:
	jV = m.G0
	Y = jV - 80
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 43800082
	B = Y + 16
	jW = 8
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(jW)
	*(*int32)(unsafe.Add(a, uint32(B))) = 11519572
	cf = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	if cf == 0 {
		goto bK
	}
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(cf+18))))
	if jY != 0 {
		goto bL
	}
	j0 = 296
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cf
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(j0)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 10
y:
	m.StepsLeft = b - 1
	j1 = Fn19871(m, X, B, 12932)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j3 = Fn15607(m, B)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = j5
	*(*int32)(unsafe.Add(a, uint32(j1))) = 43800112
	m.G0 = Y + 80
	goto ai
bK:
	jX = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(jX)
	goto y
bL:
	jZ = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(jZ)
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	goto y
aj:
	j7 = m.G0
	aa = j7 - 80
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 43800228
	C = aa + 16
	j8 = 8
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(j8)
	*(*int32)(unsafe.Add(a, uint32(C))) = 11519572
	cg = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if cg == 0 {
		goto bM
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(cg+18))))
	if ka != 0 {
		goto bN
	}
	kc = 296
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = cg
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(kc)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 10
z:
	m.StepsLeft = b - 1
	kd = Fn19871(m, Z, C, 12937)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kf = Fn15607(m, C)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = kh
	*(*int32)(unsafe.Add(a, uint32(kd))) = 43800256
	m.G0 = aa + 80
	goto ak
bM:
	j9 = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(j9)
	goto z
bN:
	kb = 1
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(kb)
	*(*int64)(unsafe.Add(a, uint32(C)+12)) = 0
	goto z
al:
	kj = m.G0
	ac = kj - 80
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 43800372
	D = ac + 16
	kk = 8
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kk)
	*(*int32)(unsafe.Add(a, uint32(D))) = 11519572
	ch = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if ch == 0 {
		goto bO
	}
	km = int32(*(*uint16)(unsafe.Add(a, uint32(ch+18))))
	if km != 0 {
		goto bP
	}
	ko = 296
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ch
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(ko)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 10
A:
	m.StepsLeft = b - 1
	ep = Fn19871(m, ab, D, 0)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kq = Fn15607(m, D)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ks
	*(*int32)(unsafe.Add(a, uint32(ep))) = 43800400
	*(*int32)(unsafe.Add(a, uint32(ep)+72)) = 2
	m.G0 = ac + 80
	goto am
bO:
	kl = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kl)
	goto A
bP:
	kn = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kn)
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	goto A
an:
	ku = m.G0
	ae = ku - 80
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 43800516
	E = ae + 16
	kv = 8
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(kv)
	*(*int32)(unsafe.Add(a, uint32(E))) = 11519572
	ci = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if ci == 0 {
		goto bQ
	}
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(ci+16))))
	if kx != 0 {
		goto bR
	}
	kz = 264
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ci
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(kz)
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 9
B:
	m.StepsLeft = b - 1
	kA = Fn19934(m, ad, E, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kC = Fn15607(m, E)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = kE
	*(*int32)(unsafe.Add(a, uint32(kA))) = 43800544
	m.G0 = ae + 80
	goto ao
bQ:
	kw = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(kw)
	goto B
bR:
	ky = 1
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(ky)
	*(*int64)(unsafe.Add(a, uint32(E)+12)) = 0
	goto B
ap:
	kG = m.G0
	A = kG - 80
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 43800670
	z = A + 16
	kH = 8
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(kH)
	*(*int32)(unsafe.Add(a, uint32(z))) = 11519572
	cj = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cj == 0 {
		goto bS
	}
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(cj+16))))
	if kJ != 0 {
		goto bT
	}
	kL = 264
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cj
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(kL)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 9
C:
	m.StepsLeft = b - 1
	ck = Fn19934(m, af, z, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kN = Fn15607(m, z)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kP
	*(*int32)(unsafe.Add(a, uint32(ck))) = 43800696
	F = ck + 76
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dG
	kQ = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+20)) = uint8(kQ)
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(F))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = dG
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = dG
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ck + 128
	hK = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = hK
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 12952
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = hK
	cl = 0
	kR = m.G0
	R = kR - 784
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cl
	m.StepsLeft = b - 1
	kS = Fn16823(m, R+12)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if kS == 0 {
		goto D
	}
	al = cl
	aL = cl
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>3)&536870908)+uint32(_consts[58])))
	if int32(uint32(eq)>>(uint(al&30)%32))&1 != 0 {
		goto bV
	}
	aM = aL
bW:
	er = 1
	es = al + er
	if int32(uint32(eq)>>(uint(es)%32))&er != 0 {
		goto bX
	}
	O = aM
bY:
	et = al + 2
	if et != 256 {
		al = et
		aL = O
		goto bU
	}
	cm = R + 16
	cn = R + 272
	if O <= 0 {
		goto E
	}
	eu = O & 7
	if eu == 0 {
		goto bZ
	}
	co = cm
	cp = cn
	ev = eu
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	*(*uint16)(unsafe.Add(a, uint32(cp))) = uint16(kU)
	ew = cp + 2
	ex = 1
	ey = co + ex
	ez = ev - ex
	if ez != 0 {
		co = ey
		cp = ew
		ev = ez
		goto b0
	}
	eA = ey
	eB = ew
	eC = O & -8
b1:
	if uint32(O) < 8 {
		goto E
	}
	G = eA
	H = eB
	eD = eC + 8
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(kV)
	eE = 2
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	*(*uint16)(unsafe.Add(a, uint32(H+eE))) = uint16(kW)
	eF = 4
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(G+eE))))
	*(*uint16)(unsafe.Add(a, uint32(H+eF))) = uint16(kX)
	eG = 6
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	*(*uint16)(unsafe.Add(a, uint32(H+eG))) = uint16(kY)
	aN = 8
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+eF))))
	*(*uint16)(unsafe.Add(a, uint32(H+aN))) = uint16(kZ)
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(G+5))))
	*(*uint16)(unsafe.Add(a, uint32(H+10))) = uint16(k0)
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(G+eG))))
	*(*uint16)(unsafe.Add(a, uint32(H+12))) = uint16(k1)
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(G+7))))
	*(*uint16)(unsafe.Add(a, uint32(H+14))) = uint16(k2)
	eH = eD - aN
	if aN < eH {
		G = G + aN
		H = H + 16
		eD = eH
		goto b2
	}
E:
	if O <= 0 {
		goto D
	}
	cq = cn
	eI = O
	cr = cm
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(cq))))
	if eJ == 0 {
		goto b4
	}
b5:
	k4 = *(*int32)(unsafe.Add(a, uint32(z)))
	k5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.StepsLeft = b - 1
	m.T0[k5].(func(*base.Module, int32, int32))(m, k4, eJ)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
b6:
	eK = 1
	eL = eI - eK
	if eL != 0 {
		cq = cq + 2
		eI = eL
		cr = cr + eK
		goto b3
	}
D:
	m.G0 = R + 784
	m.G0 = A + 80
	goto aq
bS:
	kI = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(kI)
	goto C
bT:
	kK = 1
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(kK)
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
	goto C
bV:
	*(*uint8)(unsafe.Add(a, uint32(R+16+aL))) = uint8(al)
	aM = aL + 1
	goto bW
bX:
	*(*uint8)(unsafe.Add(a, uint32(R+16+aM))) = uint8(es)
	O = aM + 1
	goto bY
bZ:
	eA = cm
	eB = cn
	eC = O
	goto b1
b4:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if k3 != 0 {
		goto b6
	}
	goto b5
at:
	cu = 1
	lI = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn19859(m, lI, W, cu, l0)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn19859(m, lK, X, 1, l0)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn19859(m, lM, Z, 1, l0)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn19859(m, lO, ab, 1, l0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn19859(m, lQ, ad, 1, l0)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn19859(m, lS, af, 1, l0)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn19859(m, lU, aO, 0, l0)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	lW = m.G0
	s = lW - 160
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+92)) = 43800992
	p = s + 96
	lX = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(lX)
	*(*int32)(unsafe.Add(a, uint32(p))) = 11519572
	cv = *(*int32)(unsafe.Add(a, uint32(s+92)))
	if cv == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	aP = Fn15534(m, cv)
	a = m.M
	b = m.StepsLeft
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if aP <= 1023 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aP
	eO = eN | -32
b9:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cv
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aP + 1
ca:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = eP
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = eP
	m.StepsLeft = b - 1
	Fn19956(m, p, 12965, s+12)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l1 = Fn15607(m, p)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = 43801014
	l4 = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(l4)
	*(*int32)(unsafe.Add(a, uint32(p))) = 11519572
	cw = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if cw == 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	aQ = Fn15534(m, cw)
	a = m.M
	b = m.StepsLeft
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if aQ <= 1023 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aQ
	eR = eQ | -32
cd:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cw
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(eR)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aQ + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 43801028
	J = s + 20
	l6 = 8
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(l6)
	*(*int32)(unsafe.Add(a, uint32(J))) = 11519572
	cx = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if cx == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	aR = Fn15534(m, cx)
	a = m.M
	b = m.StepsLeft
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if aR <= 1023 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aR
	eT = eS | -32
ch:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cx
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(eT)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aR + 1
ci:
	m.StepsLeft = b - 1
	Fn19957(m, p, J, 0)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l9 = Fn15607(m, J)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = mb
	m.StepsLeft = b - 1
	mc = Fn15607(m, p)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(s)+84))
	*(*int32)(unsafe.Add(a, uint32(s))) = me
	m.G0 = s + 160
	mf = m.G0
	i = mf - 176
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 43801160
	e = i + 112
	mg = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mg)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	cy = *(*int32)(unsafe.Add(a, uint32(i+108)))
	if cy == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	aS = Fn15534(m, cy)
	a = m.M
	b = m.StepsLeft
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aS <= 1023 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	eV = eU | -32
cl:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cy
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eV)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aS + 1
cm:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = eW
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = eW
	m.StepsLeft = b - 1
	Fn19956(m, e, 12971, i+52)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mj = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ml
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = 43801192
	mm = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mm)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	cz = *(*int32)(unsafe.Add(a, uint32(i+100)))
	if cz == 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	aT = Fn15534(m, cz)
	a = m.M
	b = m.StepsLeft
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aT <= 1023 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aT
	eY = eX | -32
cp:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cz
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eY)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT + 1
cq:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = eZ
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = eZ
	m.StepsLeft = b - 1
	Fn19956(m, e, 12972, i+44)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mp = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(i)+100))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = mr
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = 43801218
	ms = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ms)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	cA = *(*int32)(unsafe.Add(a, uint32(i+92)))
	if cA == 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	aU = Fn15534(m, cA)
	a = m.M
	b = m.StepsLeft
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aU <= 1023 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
	e1 = e0 | -32
ct:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cA
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(e1)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU + 1
cu:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = e2
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = e2
	m.StepsLeft = b - 1
	Fn19956(m, e, 12973, i+36)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mv = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	mx = *(*int32)(unsafe.Add(a, uint32(i)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = mx
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = 43801238
	my = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(my)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	cB = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if cB == 0 {
		goto cv
	}
	m.StepsLeft = b - 1
	aV = Fn15534(m, cB)
	a = m.M
	b = m.StepsLeft
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aV <= 1023 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	e4 = e3 | -32
cx:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cB
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(e4)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aV + 1
cy:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e5
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = e5
	m.StepsLeft = b - 1
	Fn19956(m, e, 12974, i+28)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mB = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(i)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = mD
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 43801262
	mE = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mE)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	cC = *(*int32)(unsafe.Add(a, uint32(i+76)))
	if cC == 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	aW = Fn15534(m, cC)
	a = m.M
	b = m.StepsLeft
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aW <= 1023 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW
	e7 = e6 | -32
cB:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cC
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(e7)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW + 1
cC:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = e8
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = e8
	m.StepsLeft = b - 1
	Fn19956(m, e, 12975, i+20)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mH = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(i)+76))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = mJ
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = 43801290
	mK = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mK)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	cD = *(*int32)(unsafe.Add(a, uint32(i+68)))
	if cD == 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	aX = Fn15534(m, cD)
	a = m.M
	b = m.StepsLeft
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aX <= 1023 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aX
	fa = e9 | -32
cF:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cD
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(fa)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aX + 1
cG:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = fb
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = fb
	m.StepsLeft = b - 1
	Fn19956(m, e, 12976, i+12)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mN = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = mP
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 43801316
	mQ = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mQ)
	*(*int32)(unsafe.Add(a, uint32(e))) = 11519572
	cE = *(*int32)(unsafe.Add(a, uint32(i+60)))
	if cE == 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	aY = Fn15534(m, cE)
	a = m.M
	b = m.StepsLeft
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aY <= 1023 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aY
	fd = fc | -32
cJ:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cE
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(fd)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY + 1
cK:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fe
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = fe
	m.StepsLeft = b - 1
	Fn19956(m, e, 12972, i+4)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mT = Fn15607(m, e)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	mV = *(*int32)(unsafe.Add(a, uint32(i)+60))
	*(*int32)(unsafe.Add(a, uint32(i))) = mV
	ff = 176
	m.G0 = i + ff
	mW = m.G0
	j = mW - ff
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = 43801492
	f = j + 112
	mX = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(mX)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	cF = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cF == 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	aZ = Fn15534(m, cF)
	a = m.M
	b = m.StepsLeft
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aZ <= 1023 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aZ
	fh = fg | -32
cN:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cF
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fh)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aZ + 1
cO:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = fi
	*(*int32)(unsafe.Add(a, uint32(j)+104)) = fi
	m.StepsLeft = b - 1
	Fn19956(m, f, 12982, j+52)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m0 = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = m2
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = 43801524
	m3 = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(m3)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	cG = *(*int32)(unsafe.Add(a, uint32(j+100)))
	if cG == 0 {
		goto cP
	}
	m.StepsLeft = b - 1
	a0 = Fn15534(m, cG)
	a = m.M
	b = m.StepsLeft
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a0 <= 1023 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a0
	fk = fj | -32
cR:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cG
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fk)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a0 + 1
cS:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = fl
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = fl
	m.StepsLeft = b - 1
	Fn19956(m, f, 12983, j+44)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m6 = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(j)+100))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = m8
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = 43801550
	m9 = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(m9)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	cH = *(*int32)(unsafe.Add(a, uint32(j+92)))
	if cH == 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	a1 = Fn15534(m, cH)
	a = m.M
	b = m.StepsLeft
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a1 <= 1023 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a1
	fn = fm | -32
cV:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cH
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fn)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a1 + 1
cW:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = fo
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = fo
	m.StepsLeft = b - 1
	Fn19956(m, f, 12984, j+36)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nc = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(j)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ne
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = 43801570
	nf = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nf)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	cI = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if cI == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	a2 = Fn15534(m, cI)
	a = m.M
	b = m.StepsLeft
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a2 <= 1023 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a2
	fq = fp | -32
cZ:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cI
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fq)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a2 + 1
c0:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = fr
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = fr
	m.StepsLeft = b - 1
	Fn19956(m, f, 12985, j+28)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ni = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(j)+84))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = nk
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 43801594
	nl = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nl)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	cJ = *(*int32)(unsafe.Add(a, uint32(j+76)))
	if cJ == 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	a3 = Fn15534(m, cJ)
	a = m.M
	b = m.StepsLeft
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a3 <= 1023 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a3
	ft = fs | -32
c3:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ft)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a3 + 1
c4:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = fu
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = fu
	m.StepsLeft = b - 1
	Fn19956(m, f, 12986, j+20)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	no = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	nq = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = nq
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = 43801622
	nr = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nr)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	cK = *(*int32)(unsafe.Add(a, uint32(j+68)))
	if cK == 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	a4 = Fn15534(m, cK)
	a = m.M
	b = m.StepsLeft
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a4 <= 1023 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4
	fw = fv | -32
c7:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cK
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fw)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4 + 1
c8:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = fx
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = fx
	m.StepsLeft = b - 1
	Fn19956(m, f, 12987, j+12)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nu = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = nw
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = 43801648
	nx = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nx)
	*(*int32)(unsafe.Add(a, uint32(f))) = 11519572
	cL = *(*int32)(unsafe.Add(a, uint32(j+60)))
	if cL == 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	a5 = Fn15534(m, cL)
	a = m.M
	b = m.StepsLeft
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a5 <= 1023 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a5
	fz = fy | -32
db:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cL
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(fz)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5 + 1
dc:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = fA
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = fA
	m.StepsLeft = b - 1
	Fn19956(m, f, 12988, j+4)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nA = Fn15607(m, f)
	a = m.M
	b = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	nC = *(*int32)(unsafe.Add(a, uint32(j)+60))
	*(*int32)(unsafe.Add(a, uint32(j))) = nC
	m.G0 = j + 176
	nD = m.G0
	d = nD - 288
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 43802048
	c = d + 224
	nE = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nE)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	cM = *(*int32)(unsafe.Add(a, uint32(d+220)))
	if cM == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	a6 = Fn15534(m, cM)
	a = m.M
	b = m.StepsLeft
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if a6 <= 1023 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a6
	fC = fB | -32
df:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cM
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fC)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6 + 1
dg:
	fD = 43802064
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = fD
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = fD
	m.StepsLeft = b - 1
	Fn19956(m, c, 12994, d+76)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nH = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = nJ
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 43802070
	nK = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nK)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	cN = *(*int32)(unsafe.Add(a, uint32(d+212)))
	if cN == 0 {
		goto dh
	}
	m.StepsLeft = b - 1
	a7 = Fn15534(m, cN)
	a = m.M
	b = m.StepsLeft
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if a7 <= 1023 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	fF = fE | -32
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cN
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fF)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7 + 1
dk:
	fG = 43802088
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = fG
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = fG
	m.StepsLeft = b - 1
	Fn19956(m, c, 12994, d+68)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nN = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = nP
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 43802096
	nQ = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nQ)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	cO = *(*int32)(unsafe.Add(a, uint32(d+204)))
	if cO == 0 {
		goto dl
	}
	m.StepsLeft = b - 1
	a8 = Fn15534(m, cO)
	a = m.M
	b = m.StepsLeft
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if a8 <= 1023 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a8
	fI = fH | -32
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cO
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fI)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a8 + 1
do:
	fJ = 43802112
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = fJ
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = fJ
	m.StepsLeft = b - 1
	Fn19956(m, c, 12994, d+60)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nT = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = nV
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 43802118
	nW = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nW)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	cP = *(*int32)(unsafe.Add(a, uint32(d+196)))
	if cP == 0 {
		goto dp
	}
	m.StepsLeft = b - 1
	a9 = Fn15534(m, cP)
	a = m.M
	b = m.StepsLeft
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if a9 <= 1023 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a9
	fL = fK | -32
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fL)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9 + 1
ds:
	fM = 43802136
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fM
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = fM
	m.StepsLeft = b - 1
	Fn19956(m, c, 12994, d+52)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nZ = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n1
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 43802144
	n2 = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n2)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	cQ = *(*int32)(unsafe.Add(a, uint32(d+188)))
	if cQ == 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	ba = Fn15534(m, cQ)
	a = m.M
	b = m.StepsLeft
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ba <= 1023 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ba
	fO = fN | -32
dv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cQ
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fO)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba + 1
dw:
	fP = 43802160
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fP
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = fP
	m.StepsLeft = b - 1
	Fn19956(m, c, 12994, d+44)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n5 = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+188))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = n7
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = 43802166
	n8 = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n8)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	cR = *(*int32)(unsafe.Add(a, uint32(d+180)))
	if cR == 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	bb = Fn15534(m, cR)
	a = m.M
	b = m.StepsLeft
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bb <= 1023 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bb
	fR = fQ | -32
dz:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cR
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fR)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb + 1
dA:
	fS = 43802182
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fS
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = fS
	m.StepsLeft = b - 1
	Fn19956(m, c, 12994, d+36)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ob = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = od
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 43802188
	oe = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oe)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	cS = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if cS == 0 {
		goto dB
	}
	m.StepsLeft = b - 1
	bc = Fn15534(m, cS)
	a = m.M
	b = m.StepsLeft
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bc <= 1023 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
	fU = fT | -32
dD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cS
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fU)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 43802196
	k = d + 108
	og = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(og)
	*(*int32)(unsafe.Add(a, uint32(k))) = 11519572
	cT = *(*int32)(unsafe.Add(a, uint32(d+104)))
	if cT == 0 {
		goto dF
	}
	m.StepsLeft = b - 1
	bd = Fn15534(m, cT)
	a = m.M
	b = m.StepsLeft
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bd <= 1023 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bd
	fW = fV | -32
dH:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cT
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bd + 1
dI:
	m.StepsLeft = b - 1
	Fn19957(m, c, k, 1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oj = Fn15607(m, k)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ol
	m.StepsLeft = b - 1
	om = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = oo
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 43802204
	op = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(op)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	cU = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if cU == 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	be = Fn15534(m, cU)
	a = m.M
	b = m.StepsLeft
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if be <= 1023 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = be
	fY = fX | -32
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cU
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(fY)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 43802214
	or = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(or)
	*(*int32)(unsafe.Add(a, uint32(k))) = 11519572
	cV = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if cV == 0 {
		goto dN
	}
	m.StepsLeft = b - 1
	bf = Fn15534(m, cV)
	a = m.M
	b = m.StepsLeft
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bf <= 1023 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bf
	f0 = fZ | -32
dP:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cV
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(f0)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bf + 1
dQ:
	m.StepsLeft = b - 1
	Fn19957(m, c, k, 1)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ou = Fn15607(m, k)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ow
	m.StepsLeft = b - 1
	ox = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	oz = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = oz
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 43802224
	oA = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oA)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	cW = *(*int32)(unsafe.Add(a, uint32(d+92)))
	if cW == 0 {
		goto dR
	}
	m.StepsLeft = b - 1
	bg = Fn15534(m, cW)
	a = m.M
	b = m.StepsLeft
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bg <= 1023 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bg
	f2 = f1 | -32
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cW
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bg + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 43802196
	oC = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oC)
	*(*int32)(unsafe.Add(a, uint32(k))) = 11519572
	cX = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if cX == 0 {
		goto dV
	}
	m.StepsLeft = b - 1
	bh = Fn15534(m, cX)
	a = m.M
	b = m.StepsLeft
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bh <= 1023 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bh
	f4 = f3 | -32
dX:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cX
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(f4)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh + 1
dY:
	m.StepsLeft = b - 1
	Fn19957(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oF = Fn15607(m, k)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	oH = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = oH
	m.StepsLeft = b - 1
	oI = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = oK
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 43802232
	oL = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oL)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	cY = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if cY == 0 {
		goto dZ
	}
	m.StepsLeft = b - 1
	bi = Fn15534(m, cY)
	a = m.M
	b = m.StepsLeft
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bi <= 1023 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	f6 = f5 | -32
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cY
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(f6)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 43802232
	oN = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oN)
	*(*int32)(unsafe.Add(a, uint32(k))) = 11519572
	cZ = *(*int32)(unsafe.Add(a, uint32(d+80)))
	if cZ == 0 {
		goto d3
	}
	m.StepsLeft = b - 1
	bj = Fn15534(m, cZ)
	a = m.M
	b = m.StepsLeft
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bj <= 1023 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bj
	f8 = f7 | -32
d5:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cZ
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(f8)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bj + 1
d6:
	m.StepsLeft = b - 1
	Fn19957(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oQ = Fn15607(m, k)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oS
	m.StepsLeft = b - 1
	oT = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	oV = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d))) = oV
	m.G0 = d + 288
	bk = 0
	oW = m.G0
	g = oW - 464
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+332)) = bk
	*(*int32)(unsafe.Add(a, uint32(g)+276)) = bk
	c0 = g + 280
	m.StepsLeft = b - 1
	Fn15716(m, c0, 10929, 10930, bk, g+332)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(g)+332))
	if oY <= 0 {
		goto d7
	}
d8:
	oZ = *(*int32)(unsafe.Add(a, _consts[57]))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+60))
	f9 = *(*int32)(unsafe.Add(a, uint32(o0)+24))
	if 0 < f9 {
		goto d9
	}
	l = h
	ht = cu
	hu = v
ea:
	hv = *(*int32)(unsafe.Add(a, uint32(g)+276))
	if hv != 0 {
		goto eb
	}
ec:
	m.G0 = g + 464
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = 43802708
	n = l + 160
	ra = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(ra)
	*(*int32)(unsafe.Add(a, uint32(n))) = 11519572
	du = *(*int32)(unsafe.Add(a, uint32(l+76)))
	if du == 0 {
		goto ed
	}
	m.StepsLeft = b - 1
	bI = Fn15534(m, du)
	a = m.M
	b = m.StepsLeft
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bI <= 1023 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bI
	hx = hw | -32
ef:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = du
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hx)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bI + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = 43802708
	o = l + 88
	rc = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(rc)
	*(*int32)(unsafe.Add(a, uint32(o))) = 11519572
	dv = *(*int32)(unsafe.Add(a, uint32(l+72)))
	if dv == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	bJ = Fn15534(m, dv)
	a = m.M
	b = m.StepsLeft
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bJ <= 1023 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bJ
	hz = hy | -32
ej:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dv
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hz)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bJ + 1
ek:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(l)+300)) = hA
	dw = l + 300
	m.StepsLeft = b - 1
	Fn19738(m, n, o, hA, dw)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rf = Fn15607(m, o)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(l)+72))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = rh
	m.StepsLeft = b - 1
	ri = Fn15607(m, n)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l)+76))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = rk
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = 43802718
	rl = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rl)
	*(*int32)(unsafe.Add(a, uint32(n))) = 11519572
	dx = *(*int32)(unsafe.Add(a, uint32(l+68)))
	if dx == 0 {
		goto el
	}
	m.StepsLeft = b - 1
	bK = Fn15534(m, dx)
	a = m.M
	b = m.StepsLeft
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bK <= 1023 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bK
	hC = hB | -32
en:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dx
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hC)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bK + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = 43802730
	rn = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(rn)
	*(*int32)(unsafe.Add(a, uint32(o))) = 11519572
	dy = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	if dy == 0 {
		goto ep
	}
	m.StepsLeft = b - 1
	bL = Fn15534(m, dy)
	a = m.M
	b = m.StepsLeft
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bL <= 1023 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bL
	hE = hD | -32
er:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dy
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hE)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bL + 1
es:
	*(*int32)(unsafe.Add(a, uint32(l)+300)) = 0
	m.StepsLeft = b - 1
	Fn19738(m, n, o, 1, dw)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rq = Fn15607(m, o)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = rs
	m.StepsLeft = b - 1
	rt = Fn15607(m, n)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = rv
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = 43802742
	rw = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rw)
	*(*int32)(unsafe.Add(a, uint32(n))) = 11519572
	dz = *(*int32)(unsafe.Add(a, uint32(l+60)))
	if dz == 0 {
		goto et
	}
	m.StepsLeft = b - 1
	bM = Fn15534(m, dz)
	a = m.M
	b = m.StepsLeft
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if bM <= 1023 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bM
	hG = hF | -32
ev:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dz
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(hG)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bM + 1
ew:
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 43802730
	ry = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(ry)
	*(*int32)(unsafe.Add(a, uint32(o))) = 11519572
	dA = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if dA == 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	bN = Fn15534(m, dA)
	a = m.M
	b = m.StepsLeft
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bN <= 1023 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bN
	hI = hH | -32
ez:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dA
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hI)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bN + 1
eA:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+300)) = hJ
	m.StepsLeft = b - 1
	Fn19738(m, n, o, hJ, dw)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rB = Fn15607(m, o)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	rD = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = rD
	m.StepsLeft = b - 1
	rE = Fn15607(m, n)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	rG = *(*int32)(unsafe.Add(a, uint32(l)+60))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = rG
	m.StepsLeft = b - 1
	Fn15511(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[59])) = 10208
	*(*int32)(unsafe.Add(a, _consts[60])) = 12801
	dB = l
	dC = ht
	dD = hu
	goto o
ar:
	la = 2
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(la)
	goto n
as:
	lc = 1
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(lc)
	*(*int64)(unsafe.Add(a, uint32(I)+12)) = 0
	goto n
au:
	lk = *(*int32)(unsafe.Add(a, uint32(W)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	m.StepsLeft = b - 1
	m.T0[ll].(func(*base.Module, int32))(m, W)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	goto av
aw:
	ln = *(*int32)(unsafe.Add(a, uint32(X)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	m.StepsLeft = b - 1
	m.T0[lo].(func(*base.Module, int32))(m, X)
	a = m.M
	b = m.StepsLeft
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	goto ax
ay:
	lq = *(*int32)(unsafe.Add(a, uint32(Z)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	m.StepsLeft = b - 1
	m.T0[lr].(func(*base.Module, int32))(m, Z)
	a = m.M
	b = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto az
aA:
	lt = *(*int32)(unsafe.Add(a, uint32(ab)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+4))
	m.StepsLeft = b - 1
	m.T0[lu].(func(*base.Module, int32))(m, ab)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto aB
aC:
	lw = *(*int32)(unsafe.Add(a, uint32(ad)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+4))
	m.StepsLeft = b - 1
	m.T0[lx].(func(*base.Module, int32))(m, ad)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto aD
aE:
	lz = *(*int32)(unsafe.Add(a, uint32(af)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	m.StepsLeft = b - 1
	m.T0[lA].(func(*base.Module, int32))(m, af)
	a = m.M
	b = m.StepsLeft
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	goto aF
aG:
	lC = *(*int32)(unsafe.Add(a, uint32(ao)))
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+4))
	m.StepsLeft = b - 1
	m.T0[lD].(func(*base.Module, int32))(m, ao)
	a = m.M
	b = m.StepsLeft
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	lF = Fn19856(m, eM)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, lF)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	goto aJ
b7:
	lY = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(lY)
	goto ca
b8:
	eO = eN&31 | aP<<5
	goto b9
cb:
	l5 = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(l5)
	goto ce
cc:
	eR = eQ&31 | aQ<<5
	goto cd
cf:
	l7 = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(l7)
	goto ci
cg:
	eT = eS&31 | aR<<5
	goto ch
cj:
	mh = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mh)
	goto cm
ck:
	eV = eU&31 | aS<<5
	goto cl
cn:
	mn = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mn)
	goto cq
co:
	eY = eX&31 | aT<<5
	goto cp
cr:
	mt = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mt)
	goto cu
cs:
	e1 = e0&31 | aU<<5
	goto ct
cv:
	mz = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mz)
	goto cy
cw:
	e4 = e3&31 | aV<<5
	goto cx
cz:
	mF = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mF)
	goto cC
cA:
	e7 = e6&31 | aW<<5
	goto cB
cD:
	mL = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mL)
	goto cG
cE:
	fa = e9&31 | aX<<5
	goto cF
cH:
	mR = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mR)
	goto cK
cI:
	fd = fc&31 | aY<<5
	goto cJ
cL:
	mY = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(mY)
	goto cO
cM:
	fh = fg&31 | aZ<<5
	goto cN
cP:
	m4 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(m4)
	goto cS
cQ:
	fk = fj&31 | a0<<5
	goto cR
cT:
	na = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(na)
	goto cW
cU:
	fn = fm&31 | a1<<5
	goto cV
cX:
	ng = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ng)
	goto c0
cY:
	fq = fp&31 | a2<<5
	goto cZ
c1:
	nm = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nm)
	goto c4
c2:
	ft = fs&31 | a3<<5
	goto c3
c5:
	ns = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ns)
	goto c8
c6:
	fw = fv&31 | a4<<5
	goto c7
c9:
	ny = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ny)
	goto dc
da:
	fz = fy&31 | a5<<5
	goto db
dd:
	nF = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nF)
	goto dg
de:
	fC = fB&31 | a6<<5
	goto df
dh:
	nL = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nL)
	goto dk
di:
	fF = fE&31 | a7<<5
	goto dj
dl:
	nR = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nR)
	goto do
dm:
	fI = fH&31 | a8<<5
	goto dn
dp:
	nX = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nX)
	goto ds
dq:
	fL = fK&31 | a9<<5
	goto dr
dt:
	n3 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n3)
	goto dw
du:
	fO = fN&31 | ba<<5
	goto dv
dx:
	n9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n9)
	goto dA
dy:
	fR = fQ&31 | bb<<5
	goto dz
dB:
	of = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(of)
	goto dE
dC:
	fU = fT&31 | bc<<5
	goto dD
dF:
	oh = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oh)
	goto dI
dG:
	fW = fV&31 | bd<<5
	goto dH
dJ:
	oq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oq)
	goto dM
dK:
	fY = fX&31 | be<<5
	goto dL
dN:
	os = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(os)
	goto dQ
dO:
	f0 = fZ&31 | bf<<5
	goto dP
dR:
	oB = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oB)
	goto dU
dS:
	f2 = f1&31 | bg<<5
	goto dT
dV:
	oD = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oD)
	goto dY
dW:
	f4 = f3&31 | bh<<5
	goto dX
dZ:
	oM = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oM)
	goto d2
d0:
	f6 = f5&31 | bi<<5
	goto d1
d3:
	oO = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oO)
	goto d6
d4:
	f8 = f7&31 | bj<<5
	goto d5
d7:
	*(*int32)(unsafe.Add(a, uint32(g)+276)) = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = 10034
	goto d8
d9:
	bl = bk
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+216)) = uint16(o1)
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = 11519572
	o2 = *(*int32)(unsafe.Add(a, _consts[57]))
	K = g + 212
	o3 = m.G0
	bm = o3 - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = -1
	if bl < 0 {
		goto F
	}
	ga = bl + 1
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = *(*int32)(unsafe.Add(a, uint32(o2)+60))
	gc = 12
	gd = bm + gc
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	o4 = *(*int32)(unsafe.Add(a, uint32(gb)+28))
	c1 = ge * gc
	gf = ge
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = gf + 1
	if o4 <= c2 {
		c3 = 0
		goto eE
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gb)))
	gh = 12
	gi = c1 + gh
	o5 = *(*int32)(unsafe.Add(a, uint32(gg+c1+gh)))
	if o5 < 0 {
		c1 = gi
		gf = c2
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = c2
	c3 = gi + gg
eE:
	if c3 == 0 {
		goto F
	}
	gj = ga - 1
	if 0 < gj {
		ga = gj
		goto eC
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	m.StepsLeft = b - 1
	pb = Fn15613(m, K, pa)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
i:
	m.G0 = bm + 16
	c5 = 0
	pd = *(*int32)(unsafe.Add(a, uint32(g)+220))
	gm = int32(*(*int16)(unsafe.Add(a, uint32(g)+216)))
	if gm < c5 {
		goto eF
	}
	bn = gm >> 5
eG:
	c6 = 3
	pe = m.G0
	bo = pe - 16
	m.G0 = bo
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if gn&1 != 0 {
		bs = 255
		goto j
	}
	pf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c7 = base.I32_extend16_s(gn)
	if c7 < 0 {
		goto eH
	}
	bp = c7 >> 5
eI:
	if c5 < bp {
		goto eJ
	}
	c8 = bp
eK:
	gp = bp - c8
	if bn < gp {
		goto eL
	}
	gq = gp
eM:
	gr = 0
	if gr <= bn {
		goto eN
	}
	bq = gr
eO:
	pg = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if c7&2 != 0 {
		goto eP
	}
	gs = pg
eQ:
	gt = c8<<1 + gs
	gu = 43802472
	if gt != gu {
		goto eR
	}
	if bq == c6 {
		goto G
	}
	bs = int32(uint32(bq-c6)>>24) | 1
j:
	m.G0 = bo + 16
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 43802472
	if base.I32_extend8_s(bs) == 0 {
		goto H
	}
	ph = *(*int32)(unsafe.Add(a, _consts[57]))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+60))
	m.StepsLeft = b - 1
	gw = Fn15723(m, pi, K)
	a = m.M
	b = m.StepsLeft
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	if gw != 0 {
		goto eS
	}
	c9 = 0
eT:
	if c9 <= 0 {
		goto H
	}
	bt = 0
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+152)) = uint16(pm)
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = 11519572
	pn = *(*int32)(unsafe.Add(a, _consts[57]))
	y = g + 148
	po = m.G0
	bu = po - 16
	m.G0 = bu
	pp = *(*int32)(unsafe.Add(a, uint32(pn)+60))
	m.StepsLeft = b - 1
	gx = Fn15723(m, pp, g+212)
	a = m.M
	b = m.StepsLeft
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	if gx == 0 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = -1
	if bt < 0 {
		goto I
	}
	gA = bt + 1
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(gx)))
	gC = 12
	gD = bu + gC
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	pv = *(*int32)(unsafe.Add(a, uint32(gB)+28))
	db = gE * gC
	gF = gE
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = gF + 1
	if pv <= dc {
		dd = 0
		goto eY
	}
	gG = *(*int32)(unsafe.Add(a, uint32(gB)))
	gH = 12
	gI = db + gH
	pw = *(*int32)(unsafe.Add(a, uint32(gG+db+gH)))
	if pw < 0 {
		db = gI
		gF = dc
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = dc
	dd = gI + gG
eY:
	if dd == 0 {
		goto I
	}
	gJ = gA - 1
	if 0 < gJ {
		gA = gJ
		goto eW
	}
	pB = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	m.StepsLeft = b - 1
	pC = Fn15613(m, y, pB)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
b:
	m.G0 = bu + 16
	pE = *(*int32)(unsafe.Add(a, uint32(g)+276))
	m.StepsLeft = b - 1
	pF = Fn15723(m, pE, y)
	a = m.M
	b = m.StepsLeft
	pG = m.ExcPending
	if pG != 0 {
		goto a
	}
	if pF != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+332)) = 0
	pH = *(*int32)(unsafe.Add(a, uint32(g)+276))
	m.StepsLeft = b - 1
	df = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	if df != 0 {
		goto eZ
	}
e0:
	m.StepsLeft = b - 1
	Fn15728(m, pH, df, 1, g+332)
	a = m.M
	b = m.StepsLeft
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	bv = int32(*(*int16)(unsafe.Add(a, uint32(g)+152)))
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = gM
	pM = *(*int32)(unsafe.Add(a, uint32(g)+164))
	if bv&2 != 0 {
		goto e1
	}
	gN = pM
e2:
	if bv&17 != 0 {
		goto e3
	}
	gO = gN
e4:
	pN = *(*int32)(unsafe.Add(a, uint32(g)+156))
	if bv < 0 {
		goto e5
	}
	aq = bv >> 5
e6:
	bw = gO
	ar = aq
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar < 0 {
		goto e8
	}
	if ar == 0 {
		goto e9
	}
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	gQ = ar - 1
	bx = pO
fa:
	if uint32(bx) <= 127 {
		goto fb
	}
fc:
	dg = 0
J:
	if dg == 0 {
		goto c
	}
	by = g + 148
	gR = 0
	bz = g + 336
	gS = 128
	pQ = m.G0
	bA = pQ - 16
	m.G0 = bA
	gT = 0
	if base.B2i32(bz == gT)|0 == gT {
		goto fd
	}
fe:
	m.G0 = bA + 16
	pU = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+463)) = uint8(pU)
	m.StepsLeft = b - 1
	pV = Fn19840(m, bz, g+84, 1, g+20)
	a = m.M
	b = m.StepsLeft
	pW = m.ExcPending
	if pW != 0 {
		goto a
	}
	if pV != 1 {
		goto c
	}
	pX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if 0 < pX {
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if gY == -1 {
		goto c
	}
	dj = 0
	pY = *(*int32)(unsafe.Add(a, _consts[57]))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+60))
	m.StepsLeft = b - 1
	gZ = Fn15723(m, pZ, g+212)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	if gZ == 0 {
		bD = dj
		goto K
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.StepsLeft = b - 1
	g0 = Fn15723(m, p1, by)
	a = m.M
	b = m.StepsLeft
	p2 = m.ExcPending
	if p2 != 0 {
		goto a
	}
	if g0 == 0 {
		bD = dj
		goto K
	}
	g1 = dj
	dk = g0
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = 1
	g3 = g1 + dk&g2
	g4 = int32(uint32(dk) >> (uint(g2) % 32))
	if g4 != 0 {
		g1 = g3
		dk = g4
		goto ff
	}
	bD = g3
K:
	if bD <= 0 {
		goto c
	}
	dl = 0
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p3 = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+340)) = uint16(p3)
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = 11519572
	dm = g + 148
	t = g + 336
	g5 = *(*int32)(unsafe.Add(a, _consts[57]))
	p4 = *(*int32)(unsafe.Add(a, uint32(g5)+60))
	m.StepsLeft = b - 1
	g6 = Fn15723(m, p4, g+212)
	a = m.M
	b = m.StepsLeft
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	if g6 == 0 {
		goto fh
	}
	qa = *(*int32)(unsafe.Add(a, uint32(g6)))
	m.StepsLeft = b - 1
	g9 = Fn15723(m, qa, dm)
	a = m.M
	b = m.StepsLeft
	qb = m.ExcPending
	if qb != 0 {
		goto a
	}
	if g9 == 0 {
		goto L
	}
	as = 0
	bE = 0
	do = g9
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if do&1 != 0 {
		goto fj
	}
	hb = bE
fk:
	hc = 1
	hd = int32(uint32(do) >> (uint(hc) % 32))
	if hd != 0 {
		as = as + hc
		bE = hb
		do = hd
		goto fi
	}
L:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if he&1 != 0 {
		goto fl
	}
	qj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dq = base.I32_extend16_s(he)
	if dq < 0 {
		goto fm
	}
	hf = dq >> 5
fn:
	if hf == 0 {
		goto d
	}
	qk = dq & 30
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(qk)
d:
	ql = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+88)) = uint16(ql)
	hg = 11519572
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = hg
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 43802472
	L = g + 20
	qm = 8
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(qm)
	*(*int32)(unsafe.Add(a, uint32(L))) = hg
	dr = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if dr == 0 {
		goto fo
	}
	qo = int32(*(*uint16)(unsafe.Add(a, uint32(dr+6))))
	if qo != 0 {
		goto fp
	}
	qq = 104
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = dr
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(qq)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 4
M:
	hh = g + 84
	m.StepsLeft = b - 1
	Fn19737(m, L, dm, t, hh)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qs = Fn15607(m, L)
	a = m.M
	b = m.StepsLeft
	qt = m.ExcPending
	if qt != 0 {
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = qu
	*(*int32)(unsafe.Add(a, uint32(g)+332)) = 0
	m.StepsLeft = b - 1
	ds = Fn15493(m, 148)
	a = m.M
	b = m.StepsLeft
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	if ds != 0 {
		goto fq
	}
	qO = *(*int32)(unsafe.Add(a, uint32(g)+332))
	if 0 < qO {
		goto N
	}
fr:
	qP = m.G0
	bH = qP - 16
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = 0
	qQ = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	Fn19859(m, qQ, ds, 1, bH+12)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	m.G0 = bH + 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 43802480
	N = g + 20
	qS = 8
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qS)
	*(*int32)(unsafe.Add(a, uint32(N))) = 11519572
	dt = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if dt == 0 {
		goto fs
	}
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(dt+8))))
	if qU != 0 {
		goto ft
	}
	qW = 136
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = dt
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qW)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 5
O:
	m.StepsLeft = b - 1
	Fn19957(m, g+148, N, 0)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qY = Fn15607(m, N)
	a = m.M
	b = m.StepsLeft
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = q0
N:
	m.StepsLeft = b - 1
	q1 = Fn15607(m, g+84)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q3 = Fn15607(m, g+336)
	a = m.M
	b = m.StepsLeft
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	hq = dl + 1
	if bD != hq {
		dl = hq
		goto fg
	}
c:
	m.StepsLeft = b - 1
	q5 = Fn15607(m, g+148)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	hr = bt + 1
	if hr != c9 {
		bt = hr
		goto eU
	}
H:
	m.StepsLeft = b - 1
	q7 = Fn15607(m, g+212)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	hs = bl + 1
	if hs != f9 {
		bl = hs
		goto eB
	}
	l = h
	ht = cu
	hu = v
	goto ea
F:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if gk&1 != 0 {
		goto fu
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c4 = base.I32_extend16_s(gk)
	if c4 < 0 {
		goto fv
	}
	gl = c4 >> 5
fw:
	if gl == 0 {
		goto i
	}
	o9 = c4 & 30
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(o9)
	goto i
fu:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if o6&1 != 0 {
		goto fx
	}
fy:
	goto i
fx:
	o7 = 2
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(o7)
	goto fy
fv:
	gl = o8
	goto fw
eF:
	bn = pd
	goto eG
eH:
	bp = pf
	goto eI
eJ:
	c8 = c5
	goto eK
eL:
	gq = bn
	goto eM
eN:
	bq = gq
	goto eO
G:
	bs = 0
	goto j
eP:
	gs = g + 218
	goto eQ
eR:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = br
	m.StepsLeft = b - 1
	gv = Fn16711(m, gt, bq, gu, c6, 65536, br, br, bo+12)
	a = m.M
	b = m.StepsLeft
	if gv == br {
		goto G
	}
	bs = int32(uint32(gv)>>24) | 1
	goto j
eS:
	pk = *(*int32)(unsafe.Add(a, uint32(gw)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+24))
	c9 = pl
	goto eT
eV:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if gy&1 != 0 {
		goto fz
	}
	pt = *(*int32)(unsafe.Add(a, uint32(y)+8))
	da = base.I32_extend16_s(gy)
	if da < 0 {
		goto fA
	}
	gz = da >> 5
fB:
	if gz == 0 {
		goto b
	}
	pu = da & 30
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(pu)
	goto b
fz:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if pr&1 != 0 {
		goto fC
	}
fD:
	goto b
fC:
	ps = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(ps)
	goto fD
fA:
	gz = pt
	goto fB
I:
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if gK&1 != 0 {
		goto fE
	}
	pz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	de = base.I32_extend16_s(gK)
	if de < 0 {
		goto fF
	}
	gL = de >> 5
fG:
	if gL == 0 {
		goto b
	}
	pA = de & 30
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(pA)
	goto b
fE:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if px&1 != 0 {
		goto fH
	}
fI:
	goto b
fH:
	py = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(py)
	goto fI
fF:
	gL = pz
	goto fG
eZ:
	m.StepsLeft = b - 1
	pJ = Fn15601(m, df, y)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	goto e0
e1:
	gN = g + 154
	goto e2
e3:
	gO = gM
	goto e4
e5:
	aq = pN
	goto e6
e8:
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	if gP != 0 {
		gQ = ar
		bx = gP
		goto fa
	}
	dg = 1
	goto J
e9:
	dg = 1
	goto J
fb:
	pP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>3)&8188)+uint32(_consts[61])))
	if int32(uint32(pP)>>(uint(bx)%32))&1 != 0 {
		bw = bw + 2
		ar = gQ
		goto e7
	}
	goto fc
fd:
	pR = *(*int32)(unsafe.Add(a, uint32(by)+8))
	dh = int32(*(*int16)(unsafe.Add(a, uint32(by)+4)))
	if dh < 0 {
		goto fJ
	}
	bB = dh >> 5
fK:
	if gR < bB {
		goto fL
	}
	di = bB
fM:
	gU = bB - di
	if aq < gU {
		goto fN
	}
	gV = gU
fO:
	gW = 0
	if gW <= aq {
		goto fP
	}
	bC = gW
fQ:
	if bC <= gS {
		goto fR
	}
fS:
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = 0
	m.StepsLeft = b - 1
	pT = Fn15549(m, bz, gS, bC, bA+12)
	a = m.M
	b = m.StepsLeft
	goto fe
fJ:
	bB = pR
	goto fK
fL:
	di = gR
	goto fM
fN:
	gV = aq
	goto fO
fP:
	bC = gV
	goto fQ
fR:
	pS = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if dh&2 != 0 {
		goto fT
	}
	gX = pS
fU:
	m.StepsLeft = b - 1
	Fn15521(m, di<<1+gX, bz, bC)
	a = m.M
	b = m.StepsLeft
	goto fS
fT:
	gX = g + 154
	goto fU
fh:
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if g7&1 != 0 {
		goto fV
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dn = base.I32_extend16_s(g7)
	if dn < 0 {
		goto fW
	}
	g8 = dn >> 5
fX:
	if g8 == 0 {
		goto d
	}
	p9 = dn & 30
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(p9)
	goto d
fV:
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if p6&1 != 0 {
		goto fY
	}
fZ:
	goto d
fY:
	p7 = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(p7)
	goto fZ
fW:
	g8 = p8
	goto fX
fj:
	if dl != bE {
		hb = bE + 1
		goto fk
	}
	ha = g5 + 116
	dp = 0
	if as < dp {
		bF = dp
		goto P
	}
	qc = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	if qc <= as {
		bF = dp
		goto P
	}
	qd = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(qd+as<<2)))
	bF = qe
P:
	if bF == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	qf = Fn15613(m, t, bF)
	a = m.M
	b = m.StepsLeft
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	goto d
fl:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if qh&1 != 0 {
		goto f0
	}
f1:
	goto d
f0:
	qi = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(qi)
	goto f1
fm:
	hf = qj
	goto fn
fo:
	qn = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(qn)
	goto M
fp:
	qp = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(qp)
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 0
	goto M
fq:
	hi = g + 332
	qw = m.G0
	bG = qw - 16
	m.G0 = bG
	m.StepsLeft = b - 1
	S = Fn19934(m, ds, hh, 0)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = gY
	qy = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+84)) = uint16(qy)
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = 11519572
	*(*int32)(unsafe.Add(a, uint32(S))) = 43802376
	m.StepsLeft = b - 1
	hj = Fn15715(m, 10442, 10033, 0, 7, hi)
	a = m.M
	b = m.StepsLeft
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = hj
	qA = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 0 < qA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(hj)+20)) = 13000
	hk = S + 80
	m.StepsLeft = b - 1
	qB = Fn15613(m, hk, dm)
	a = m.M
	b = m.StepsLeft
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hl = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if hl < 0 {
		goto f2
	}
	hm = hl >> 5
f3:
	if hm <= 0 {
		goto Q
	}
	qE = 47
	*(*uint16)(unsafe.Add(a, uint32(bG)+14)) = uint16(qE)
	m.StepsLeft = b - 1
	qF = Fn15588(m, hk, bG+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	qG = m.ExcPending
	if qG != 0 {
		goto a
	}
	hn = 0
	qH = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ho = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	if ho < hn {
		goto f4
	}
	hp = ho >> 5
f5:
	m.StepsLeft = b - 1
	qI = Fn15645(m, qF, t, hn, hp)
	a = m.M
	b = m.StepsLeft
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
Q:
	m.G0 = bG + 16
	qK = *(*int32)(unsafe.Add(a, uint32(g)+332))
	if qK <= 0 {
		goto fr
	}
	qL = *(*int32)(unsafe.Add(a, uint32(S)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL)+4))
	m.StepsLeft = b - 1
	m.T0[qM].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	qN = m.ExcPending
	if qN != 0 {
		goto a
	}
	goto N
f2:
	hm = qD
	goto f3
f4:
	hp = qH
	goto f5
fs:
	qT = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qT)
	goto O
ft:
	qV = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qV)
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = 0
	goto O
eb:
	m.StepsLeft = b - 1
	Fn15718(m, hv)
	a = m.M
	b = m.StepsLeft
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	goto ec
ed:
	rb = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rb)
	goto eg
ee:
	hx = hw&31 | bI<<5
	goto ef
eh:
	rd = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(rd)
	goto ek
ei:
	hz = hy&31 | bJ<<5
	goto ej
el:
	rm = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rm)
	goto eo
em:
	hC = hB&31 | bK<<5
	goto en
ep:
	ro = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(ro)
	goto es
eq:
	hE = hD&31 | bL<<5
	goto er
et:
	rx = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rx)
	goto ew
eu:
	hG = hF&31 | bM<<5
	goto ev
ex:
	rz = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(rz)
	goto eA
ey:
	hI = hH&31 | bN<<5
	goto ez
}
func Fn20027(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, at, r, au, N, av, O, aw, A, ax, ay, P, Q, az, R, S int32
	var T, U, aA, V, B, aB, n, W, aC, f, aD, l, aE, X, o, aF int32
	var aG, aH, aI, aJ, i, e, u, aK, c, g, aL, aM, Y, v, C, Z int32
	var aa, aN, D, j, E, ab, aO, w, x, ac, ad, p, aP, aQ, F, y int32
	var aR, z, aS, aT, ae, s, aU, q, af, aV, ag, h, aW, G, ah, aX int32
	var aY, aZ, a0, a1, ai, a2, a3, a4, aj, ak, H, a5, a6, a7, a8, al int32
	var a9, am, ba, bb, bc, an, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, I, br, ao, bs, ap, bt, bu, bv, aq, bw, bx, by int32
	var bz, bA, bB, bC, bD, ar, d, bE, bF, bG, bH, bI, bJ, bK, bL, as int32
	var k, bM int32
	var J, K, L int64
	_, _, _, _, _, _, _, _, _ = aY, a0, a2, bi, bk, bm, bo, bA, bC
	t = 0
	at = m.G0
	r = at - 16
	m.G0 = r
	m.StepsLeft = b - 1
	Fn16610(m, t)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	N = 1
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != N {
		goto l
	}
	A = l0 + 48
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ax == 6 {
		goto m
	}
	P = 1
	m.StepsLeft = b - 1
	Q = Fn708(m, A, P)
	a = m.M
	b = m.StepsLeft
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if Q != 0 {
		V = Q
		goto f
	}
	R = 9
	S = A
	T = P
	U = 4
n:
	m.StepsLeft = b - 1
	Fn691(m, R, T, 0, U, S)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	m.G0 = r + 16
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	Fn16610(m, B-16)
	a = m.M
	b = m.StepsLeft
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if n == 0 {
		goto o
	}
	f = B - 12
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD <= 0 {
		goto p
	}
q:
	e = 0
g:
	if e != 0 {
		goto r
	}
s:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if ar <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = ar
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(d) <= 31 {
		goto t
	}
	if uint32(d+128) <= 8 {
		goto u
	}
	if uint32(d-65536) <= 34 {
		goto v
	}
	if d&-32 == 65792 {
		goto w
	}
	if uint32(d-66048) <= 13 {
		goto x
	}
	if uint32(d-66304) <= 21 {
		goto y
	}
	if uint32(d-66560) <= 8 {
		goto z
	}
	if d&-2 == 66816 {
		goto A
	}
	as = 8809306
B:
	k = as
b:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	m.StepsLeft = b - 1
	Fn23443(m, 0, 2, 8523915, r)
	a = m.M
	b = m.StepsLeft
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto d
l:
	O = 1
	m.StepsLeft = b - 1
	Fn690(m, O, O)
	a = m.M
	b = m.StepsLeft
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	R = N
	S = t
	T = t
	U = 0
	goto n
m:
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	V = ay
	goto f
o:
	W = 0
	m.StepsLeft = b - 1
	Fn4521(m, W, 8543685, W)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto d
p:
	if n == 0 {
		goto C
	}
	l = 3
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aE != 944111087 {
		i = l
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X == 0 {
		e = n
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	if o == 0 {
		i = l
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if aF != 944111087 {
		i = l
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aG != 2 {
		i = l
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if aH != 0 {
		i = l
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if aI != 0 {
		i = l
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+7)))
	if aJ == 0 {
		e = n
		goto g
	}
	i = l
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	goto q
C:
	i = 1
	goto c
r:
	u = V + 16
	aK = m.G0
	c = aK - 304
	m.G0 = c
	g = c + 152
	J = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = J
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(g))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c + 204
	m.StepsLeft = b - 1
	aM = Fn23713(m, u)
	a = m.M
	b = m.StepsLeft
	Y = aM + u
	v = u
	C = t
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 44
	m.StepsLeft = b - 1
	aa = Fn23705(m, v, Z)
	a = m.M
	b = m.StepsLeft
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aN == Z {
		goto E
	}
	D = 0
F:
	j = v
	E = 1 - v
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aO == 32 {
		j = j + ab
		E = E - ab
		goto G
	}
	if D != 0 {
		goto H
	}
	w = Y
I:
	x = w - 1
	ac = E + w
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) <= uint32(j) {
		goto K
	}
	ad = 1
	p = ac - ad
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aP == 32 {
		x = x - ad
		ac = p
		goto J
	}
	if p < 0 {
		goto L
	}
	m.StepsLeft = b - 1
	z = Fn15493(m, p+1)
	a = m.M
	b = m.StepsLeft
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if z == 0 {
		s = 0
		goto e
	}
	if p != 0 {
		goto M
	}
N:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(z+p))) = uint8(aT)
	ae = z
O:
	s = ae
e:
	aU = m.G0
	q = aU - 288
	m.G0 = q
	m.StepsLeft = b - 1
	af = Fn19840(m, s, q+160, 30, f)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ag {
		goto h
	}
	if ag == -127 {
		goto P
	}
	h = q + 8
	K = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = K
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(aW)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(h))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q + 60
	if 0 < af {
		goto Q
	}
R:
	m.StepsLeft = b - 1
	a2 = Fn16079(m, h)
	a = m.M
	b = m.StepsLeft
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
h:
	m.G0 = q + 288
	m.StepsLeft = b - 1
	Fn15495(m, s)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < aj {
		goto i
	}
	ak = 1
	if aj <= 0 {
		goto S
	}
	H = j
T:
	if uint32(H) < uint32(Y) {
		v = H
		C = C + ak
		goto D
	}
i:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(bh)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43451760
	*(*int32)(unsafe.Add(a, uint32(c))) = 43451620
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	m.StepsLeft = b - 1
	bi = Fn16833(m, c, 4106, 0, f)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bk = Fn16103(m, g, c)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bm = Fn16833(m, c, 4106, 1, f)
	a = m.M
	b = m.StepsLeft
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bo = Fn16103(m, g, c)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < bq {
		goto j
	}
	m.StepsLeft = b - 1
	I = Fn16083(m, g)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ao = Fn15531(m, u)
	a = m.M
	b = m.StepsLeft
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if ao != 0 {
		goto U
	}
	ap = 0
V:
	if ap == 0 {
		goto W
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Fn15495(m, bt)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ao
	m.StepsLeft = b - 1
	Fn16129(m, I)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aq != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bz | 64
j:
	m.StepsLeft = b - 1
	bA = Fn16079(m, c)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	bC = Fn16079(m, g)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	m.G0 = c + 304
	goto s
K:
	if C != 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	m.StepsLeft = b - 1
	Fn15495(m, a5)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a7 = Fn15531(m, 9059171)
	a = m.M
	b = m.StepsLeft
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a7
	m.StepsLeft = b - 1
	al = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if al != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto k
E:
	D = aa
	goto F
H:
	w = D
	goto I
L:
	m.StepsLeft = b - 1
	aQ = Fn23713(m, j)
	a = m.M
	b = m.StepsLeft
	F = aQ + 1
	m.StepsLeft = b - 1
	y = Fn15493(m, F)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if y == 0 {
		s = 0
		goto e
	}
	if F == 0 {
		ae = y
		goto O
	}
	base.MemoryCopy(m, y, j, F)
	s = y
	goto e
M:
	base.MemoryCopy(m, z, j, p)
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto h
Q:
	G = q + 160
	ah = af
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	aY = Fn16833(m, h, 4106, aX, f)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	a0 = Fn16103(m, g, h)
	a = m.M
	b = m.StepsLeft
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ai = ah - 1
	if ai != 0 {
		G = G + 4
		ah = ai
		goto ab
	}
	goto R
S:
	H = w + ak
	goto T
ac:
	m.StepsLeft = b - 1
	Fn16129(m, am)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if an != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = am
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bg & -65
	goto k
Z:
	m.StepsLeft = b - 1
	am = Fn16068(m, al, 0, 1114111)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bb != 0 {
		goto ac
	}
	goto aa
ad:
	m.StepsLeft = b - 1
	bd = Fn16079(m, an)
	a = m.M
	b = m.StepsLeft
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, bd)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto ae
U:
	ap = I
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto j
X:
	m.StepsLeft = b - 1
	bw = Fn16079(m, aq)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, bw)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto Y
t:
	bE = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[62])))
	k = bE
	goto b
u:
	bF = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[63])))
	k = bF
	goto b
v:
	bG = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[64])))
	k = bG
	goto b
w:
	bH = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[65])))
	k = bH
	goto b
x:
	bI = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[66])))
	k = bI
	goto b
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[67])))
	k = bJ
	goto b
z:
	bK = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[68])))
	k = bK
	goto b
A:
	bL = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[69])))
	as = bL
	goto B
}
func Fn22005(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, h, a0, c, cg, ch, a1, ci, r, ab, a2, cj, e, ac, e0, ck int32
	var ad, e1, e2, e3, e4, e5, cl, C, e6, cm, cn, co, e7, e8, e9, cp int32
	var fa, D, ae, w, fb, fc, fd, fe, cq, ff, x, fg, fh, fi, E, a3 int32
	var fj, cr, af, fk, fl, fm, fn, cs, F, ct, a4, G, cu, cv, a5, fo int32
	var fp, fq, fr, H, cw, fs, ft, a6, cx, ag, fu, fv, fw, fx, s, cy int32
	var fy, a7, cz, a8, fz, fA, fB, fC, ah, cA, fD, fE, fF, fG, cB, fH int32
	var l, fI, fJ, cC, a9, fK, cD, fL, fM, fN, ai, cE, fO, aj, fP, ba int32
	var fQ, fR, fS, ak, fT, cF, fU, cG, al, fV, fW, fX, fY, fZ, cH, am int32
	var cI, f0, cJ, f1, f2, f3, an, bb, f4, f5, f6, f7, f8, cK, f9, cL int32
	var ao, ga, gb, gc, gd, ge, bc, cM, cN, cO, bd, gf, gg, gh, gi, t int32
	var be, ap, gj, gk, gl, gm, gn, cP, gp, gq, cQ, aq, gr, gs, gt, gu int32
	var gv, cR, cS, bf, gw, cT, gx, gy, bg, gz, I, ar, cU, gA, cV, as int32
	var gB, gC, gD, gE, gF, bh, gG, cW, bi, gH, gI, gJ, gK, J, cX, gL int32
	var bj, gM, cY, cZ, n, c0, gN, c1, gO, gP, c2, gQ, at, c3, c4, c5 int32
	var c6, gR, gS, gT, gU, c7, K, au, c8, c9, da, db, gV, gW, gX, gY int32
	var L, gZ, dc, av, g0, g1, g2, g3, g4, dd, aw, de, df, dg, dh, g5 int32
	var g6, g7, g8, u, ax, g9, ha, hb, hc, hd, di, dj, dk, dl, he, dm int32
	var ay, hf, hg, hh, hi, hj, dn, do, bk, hk, hl, hm, hn, az, bl, bm int32
	var ho, dp, hp, hq, hr, aA, dq, bn, hs, ht, hu, hv, dr, ds, bo, aB int32
	var aC, hw, dt, hx, hy, hz, aD, du, hA, bp, hB, hC, bq, hD, hE, dv int32
	var br, hF, hG, hH, hI, aE, dw, bs, hJ, dx, hK, hL, hM, aF, dy, hN int32
	var bt, dz, hO, dA, bu, dB, hP, bv, dC, dD, bw, hQ, hR, hS, hT, N int32
	var hU, dE, bx, hV, dF, hW, hX, hY, aG, hZ, dG, by, h0, dH, h1, dI int32
	var bz, h2, dJ, h3, h4, h5, aH, dK, h6, h7, h8, dL, bA, h9, dM, ia int32
	var ib, ic, aI, dN, id, dO, dP, bB, ie, ig, ih, ii, O, dQ, dR, bC int32
	var ij, dS, ik, il, im, aJ, dT, in, io, ip, iq, dU, ir, aK, g, y int32
	var is, dV, k, f, it, iu, iv, z, d, iw, ix, p, iy, iz, iA, dW int32
	var A, iB, iC, iD, dX, iE, dY, bD, iF, iG, iH, dZ, bE, iI, iJ, iK int32
	var iL, aL, d0, bF, iM, d1, iN, iO, iP, aM, bG, bH, iQ, d2, iR, iS int32
	var iT, aN, d3, bI, iU, d4, bJ, d5, bK, P, iV, aO, iW, iX, d6, iY int32
	var iZ, d7, i0, i1, i2, i3, i4, aP, aQ, d8, B, bL, bM, i5, d9, i6 int32
	var i7, i8, aR, i9, ja, Q, bN, jb, ea, i, bO, eb, bP, jc, bQ, jd int32
	var je, jf, ec, jg, R, ed, ee, aS, jh, aT, bR, bS, ji, jj, jk, ef int32
	var j, bT, aU, eg, jl, jm, jn, jo, S, eh, bU, jp, jq, jr, js, T int32
	var ei, jt, ej, ek, ju, v, bV, jv, jw, jx, jy, U, el, bW, jz, jA int32
	var jB, jC, V, bX, jD, aV, bY, jE, jF, jG, jH, W, aW, jI, jJ, X int32
	var em, en, jK, jL, jM, jN, Y, eo, jO, jP, jQ, ep, eq, jR, jS, jT int32
	var er, jU, es, jV, jW, jX, jY, jZ, et, j0, aX, j1, eu, j2, bZ, j3 int32
	var b0, b1, j4, j5, j6, ev, j7, j8, ew, j9, ka, kb, ex, q, b2, kc int32
	var ey, kd, ez, eA, ke, eB, kf, kg, eC, b3, eD, eE, Z, kh, ki, kj int32
	var kk, kl, b4, km, eF, kn, aY, ko, eG, kp, eH, kq, kr, ks, b5, o int32
	var kt, ku, b6, b7, eI, eJ, b8, kv, kw, kx, eK, eL, ky, eM, b9, eN int32
	var kz, eO, eP, ca, cb, eQ, kA, cc, cd, kB, eR, ce, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, eS, eT, kK, cf, kL, eU, aZ, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, kU int32
	var eV, eW, eX, kV, eY, eZ, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fp, fA, fL, f1, gg, gx, gI, gS, gW, g6, hl, hp, hG, hK, hR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hW, h3, ia, ig, ik, iJ, iN, iR, i6, je, jm, jq, jw, jA, jF, jL
	aa = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if cg == aa {
		cf = aa
		goto l
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+108))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = a1 + 8
	r = aa
	ab = cg
	a2 = aa
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = ab - 1
	e = l0 + 760 + cj*104
	ac = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if ac != 0 {
		goto K
	}
	ae = a2
L:
	w = *(*int32)(unsafe.Add(a, uint32(e)+88))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if fb == 191 {
		l = r
		goto c
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+47)))
	if fc != 2 {
		l = r
		goto c
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ab != fd {
		l = r
		goto c
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(w)+41)))
	if fe&2 == 0 {
		l = r
		goto c
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)+32))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+55)))
	if ff&128 == 0 {
		l = r
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+30)))
	if x == 0 {
		l = r
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	fh = int32(*(*int16)(unsafe.Add(a, uint32(fg+x<<1))))
	if fh < 36 {
		l = r
		goto c
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+48))
	E = fi + 1
	a3 = 0
	fj = *(*int32)(unsafe.Add(a, uint32(e)))
	if fj == a3 {
		a4 = a3
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fk <= af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = af + 1
	fn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cs = 20
	F = fn + af*cs
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	a4 = af
m:
	G = a3
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = G + E
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fo <= a5 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a5 + 1
	fr = *(*int32)(unsafe.Add(a, uint32(c)+104))
	H = fr + a5*20
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(H))) = 95
P:
	cw = G + 1
	if x != cw {
		G = cw
		goto N
	}
	fs = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = x + fs + 1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if ft == 38 {
		goto Q
	}
	a6 = 24
R:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fu <= ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ag + 1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+104))
	s = fx + ag*20
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = E
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cx
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(cy)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(a6)
	fy = 253
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(fy)
	a7 = ag
T:
	cz = *(*int32)(unsafe.Add(a, uint32(e)+76))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fz <= a8 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a8 + 1
	fC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ah = fC + a8*20
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = cA
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cz
	*(*int64)(unsafe.Add(a, uint32(ah))) = 4294967305
V:
	fD = *(*int32)(unsafe.Add(a, uint32(e)))
	if fD == 0 {
		l = a7
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+83)))
	if fF != 0 {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cB = fG + a4*20
X:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = fH
	l = a7
c:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ci+fI*48)+15)))
	if fJ&4 == 0 {
		goto n
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fK <= a9 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a9 + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ai = fN + a9*20
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cC
	*(*int64)(unsafe.Add(a, uint32(ai))) = 9
n:
	fO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if fO != 0 {
		goto Z
	}
aa:
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cL = f9 ^ -1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	gb = *(*int32)(unsafe.Add(a, uint32(ao)+68))
	if ga+gb < 0 {
		goto ab
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(gd+cL<<2))) = ge
ac:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if bc == 191 {
		ar = l
		goto e
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+70)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+76))
	cO = *(*int32)(unsafe.Add(a, uint32(e)+72))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gf <= bd {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bd + 1
	gi = *(*int32)(unsafe.Add(a, uint32(c)+104))
	t = gi + bd*20
	be = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cN
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cO
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(be)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(be)
ae:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < ap {
		goto af
	}
ag:
	if l != 0 {
		goto ah
	}
ai:
	gp = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if gp == 0 {
		goto aj
	}
	gq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cQ = gq ^ -1
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(aq)+64))
	gs = *(*int32)(unsafe.Add(a, uint32(aq)+68))
	if gr+gs < 0 {
		goto ak
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	*(*int32)(unsafe.Add(a, uint32(gu+cQ<<2))) = ap
al:
	gv = *(*int32)(unsafe.Add(a, uint32(e)+76))
	cR = gv - 1
	cS = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gw <= bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bf + 1
	bg = 0
	gz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	I = gz + bf*20
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bg
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(I))) = 62
	ar = bg
e:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cU == gA {
		goto o
	}
	cV = cU ^ -1
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(as)+64))
	gC = *(*int32)(unsafe.Add(a, uint32(as)+68))
	if gB+gC < 0 {
		goto an
	}
	gE = *(*int32)(unsafe.Add(a, uint32(as)+72))
	gF = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(gE+cV<<2))) = gF
o:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bh == 0 {
		goto p
	}
	gG = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cW = int32(uint32(gG) >> 1)
	bi = *(*int32)(unsafe.Add(a, uint32(c)+108))
	gH = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gH <= bi {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bi + 1
	gK = *(*int32)(unsafe.Add(a, uint32(c)+104))
	J = gK + bi*20
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = cX
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(J))) = 62
p:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(w)+41)))
	if gL&8 == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if bj <= 0 {
		goto q
	}
	gM = *(*int32)(unsafe.Add(a, uint32(e)+84))
	cY = 24
	cZ = bj + 1
	n = gM + bj*cY - cY
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = n + 20
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if gN != 191 {
		goto aq
	}
ar:
	dk = 1
	dl = cZ - dk
	if dk < dl {
		cZ = dl
		n = n - 24
		goto ap
	}
q:
	he = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dm = he ^ -1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(ay)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	if hf+hg < 0 {
		goto as
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(hi+dm<<2))) = hj
at:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if dn == 0 {
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hk <= bk {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bk + 1
	hn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	az = hn + bk*20
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(az))) = 68
r:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bl != 0 {
		goto av
	}
aw:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo != 0 {
		goto ax
	}
ay:
	if 1 < ab {
		r = ar
		ab = cj
		a2 = ae
		goto J
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ir == 0 {
		cf = ae
		goto l
	}
	aK = 0
	g = l0 + 760
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+88))
	is = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if is != 0 {
		goto aA
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	bZ = a1 + 8 + j2*48
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+13)))
	if j3&64 != 0 {
		goto aB
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if eD&576 != 0 {
		goto aC
	}
	if eD&8192 == 0 {
		goto b
	}
	eE = g + 80
aD:
	Z = *(*int32)(unsafe.Add(a, uint32(eE)))
	if Z == 0 {
		goto b
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+83)))
	if kh != 0 {
		goto b
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+46)))
	if ki == 0 {
		b4 = ch
		goto s
	}
	kj = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj)+28)))
	if kk&128 != 0 {
		b4 = ch
		goto s
	}
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b4 = kl
s:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+56)))
	if km&8 == 0 {
		goto t
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if eF == 0 {
		goto t
	}
	kn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = eF
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if kn == ko {
		goto aF
	}
aG:
	eG = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if eG != 0 {
		aY = eG
		goto aE
	}
t:
	kp = *(*int32)(unsafe.Add(a, uint32(g)+40))
	eH = kp + 1
	kq = *(*int32)(unsafe.Add(a, uint32(c)))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+83)))
	if kr == 0 {
		goto aH
	}
	b5 = 46129776
aI:
	o = b5
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if kt != ku {
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b6 != 20 {
		goto aK
	}
	kI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = kI
d:
	eS = o + 20
	if uint32(eS) < uint32((b4-eH)*20+b5) {
		o = eS
		goto aJ
	}
b:
	eT = aK + 1
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if uint32(eT) < uint32(kK) {
		aK = eT
		g = g + 104
		goto az
	}
	cf = ae
l:
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eU = kL ^ -1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(aZ)+64))
	kN = *(*int32)(unsafe.Add(a, uint32(aZ)+68))
	if kM+kN < 0 {
		goto aL
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(kP+eU<<2))) = kQ
u:
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(kR)
	m.StepsLeft = b - 1
	Fn22170(m, a0, l0)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+23)))
	kU = kT - cf
	*(*uint8)(unsafe.Add(a, uint32(h)+23)) = uint8(kU)
	m.StepsLeft = b
	return
K:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ck = e0 ^ -1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	if e1+e2 < 0 {
		goto aM
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(e5+ck<<2))) = cl
	C = cl
aN:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = C
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	cm = e6 - 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cm
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	co = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if e7 <= C {
		goto aO
	}
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = C + cp
	fa = *(*int32)(unsafe.Add(a, uint32(c)+104))
	D = fa + C*20
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(D))) = 68
aP:
	ae = a2 + 1
	goto L
aM:
	m.StepsLeft = b - 1
	Fn22073(m, ad, c, ck)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 == 0 {
		e4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
		C = e4
		goto aN
	}
a:
	m.StepsLeft = b
	return
aO:
	m.StepsLeft = b - 1
	e8 = Fn21529(m, c, 68, co, cn, 1)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto aP
M:
	m.StepsLeft = b - 1
	fl = Fn21529(m, c, 20, cr, E, 0)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	a4 = fl
	goto m
O:
	m.StepsLeft = b - 1
	fp = Fn21529(m, c, 95, cv, G, cu)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto P
Q:
	a6 = 21
	goto R
S:
	m.StepsLeft = b - 1
	fv = Fn21517(m, c, a6, cx, 0, E, x)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	a7 = fv
	goto T
U:
	m.StepsLeft = b - 1
	fA = Fn21529(m, c, 9, 1, cz, 0)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto V
W:
	cB = 46129776
	goto X
Y:
	cD = 0
	m.StepsLeft = b - 1
	fL = Fn21529(m, c, 9, cD, cC, cD)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto n
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if fP <= aj {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aj + 1
	fS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ak = fS + aj*20
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+1)) = eV
	fT = 9
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(fT)
	*(*int64)(unsafe.Add(a, uint32(ak)+9)) = eV
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 0
	cF = aj
aR:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cG = fU ^ -1
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(al)+64))
	fW = *(*int32)(unsafe.Add(a, uint32(al)+68))
	if fV+fW < 0 {
		goto aS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(al)+72))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(fZ+cG<<2))) = cH
	am = cH
aT:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if f0 <= am {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = am + 1
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	an = f3 + am*20
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(an))) = 131
aV:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < bb {
		goto aW
	}
aX:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+83)))
	if f7 != 0 {
		goto aY
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cK = f8 + cF*20
aZ:
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = bb
	goto aa
aQ:
	ba = 0
	m.StepsLeft = b - 1
	fQ = Fn21529(m, c, 9, ba, ba, ba)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cF = fQ
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn22073(m, al, c, cG)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	am = fY
	goto aT
aU:
	cJ = 0
	m.StepsLeft = b - 1
	f1 = Fn21529(m, c, 131, cI, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto aV
aW:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	f5 = 2
	*(*uint16)(unsafe.Add(a, uint32(f4+bb*20-18))) = uint16(f5)
	goto aX
aY:
	cK = 46129776
	goto aZ
ab:
	m.StepsLeft = b - 1
	Fn22073(m, ao, c, cL)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	gg = Fn21529(m, c, bc, cO, cN, cM)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto ae
af:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+104))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+71)))
	*(*uint16)(unsafe.Add(a, uint32(gj+ap*20-18))) = uint16(gk)
	goto ag
ah:
	gl = *(*int32)(unsafe.Add(a, uint32(c)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+83)))
	if gm != 0 {
		goto a0
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+104))
	cP = gn + l*20
a1:
	*(*int32)(unsafe.Add(a, uint32(cP)+8)) = ap
	goto ai
a0:
	cP = 46129776
	goto a1
aj:
	ar = 0
	goto e
ak:
	m.StepsLeft = b - 1
	Fn22073(m, aq, c, cQ)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto al
am:
	cT = 0
	m.StepsLeft = b - 1
	gx = Fn21529(m, c, 62, cS, cR, cT)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	ar = cT
	goto e
an:
	m.StepsLeft = b - 1
	Fn22073(m, as, c, cV)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto o
ao:
	m.StepsLeft = b - 1
	gI = Fn21529(m, c, 62, cW, bh, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto p
aq:
	c1 = n + 12
	gO = *(*int32)(unsafe.Add(a, uint32(c1)))
	if gO == 0 {
		goto f
	}
	gP = *(*int32)(unsafe.Add(a, uint32(w)+40))
	c2 = gP & 263168
	gQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if gQ == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if c2 == 262144 {
		goto a2
	}
	c3 = 2
a3:
	c4 = at + c3
	c5 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gR <= at {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = at + 1
	gU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c7 = 20
	K = gU + at*c7
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c5
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(K))) = c7
v:
	if c2 != 262144 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	c8 = au + 2
	c9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	da = *(*int32)(unsafe.Add(a, uint32(n+8)))
	db = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if gV <= au {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = au + 1
	gY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	L = gY + au*20
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(L))) = 64793
f:
	gZ = *(*int32)(unsafe.Add(a, uint32(n+16)))
	dc = gZ ^ -1
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(av)+64))
	g1 = *(*int32)(unsafe.Add(a, uint32(av)+68))
	if g0+g1 < 0 {
		goto a6
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(av)+72))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(g4+dc<<2))) = dd
	aw = dd
a7:
	de = n + 4
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if g5 <= aw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aw + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	u = g8 + aw*20
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = dh
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(ax)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(dg)
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(ax)
a9:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+83)))
	if hb != 0 {
		goto ba
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hd = *(*int32)(unsafe.Add(a, uint32(de)))
	di = 20
	dj = hc + hd*di - di
bb:
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = g9
	goto ar
a2:
	c3 = 3
	goto a3
a4:
	m.StepsLeft = b - 1
	gS = Fn21529(m, c, 20, c6, c4, c5)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto v
a5:
	m.StepsLeft = b - 1
	gW = Fn21517(m, c, 25, db, c8, da, c9)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	goto f
a6:
	m.StepsLeft = b - 1
	Fn22073(m, av, c, dc)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aw = g3
	goto a7
a8:
	m.StepsLeft = b - 1
	g6 = Fn21529(m, c, dg, dh, df, 0)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto a9
ba:
	dj = 46129776
	goto bb
as:
	m.StepsLeft = b - 1
	Fn22073(m, ay, c, dm)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	hl = Fn21529(m, c, 68, do, 0, 1)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto r
av:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ho = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ho <= bm {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bm + 1
	hr = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aA = hr + bm*20
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = dq
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(aA))) = 9
bd:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hs = *(*int32)(unsafe.Add(a, uint32(c)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+83)))
	if ht != 0 {
		goto be
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hv = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dr = hu + hv*20
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = bn
	ds = dr - 40
bf:
	*(*int32)(unsafe.Add(a, uint32(ds)+8)) = bn
	goto aw
bc:
	dp = 0
	m.StepsLeft = b - 1
	hp = Fn21529(m, c, 9, dp, bl, dp)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	goto bd
be:
	*(*int32)(unsafe.Add(a, _consts[70])) = bn
	ds = 46129776
	goto bf
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hw <= aC {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aC + 1
	hz = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aD = hz + aC*20
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(aD))) = 60
	du = aC
bh:
	if aB&64 != 0 {
		goto w
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	bp = ci + hA*48
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+13)))
	if hB&64 == 0 {
		goto x
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bp)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	hE = int32(*(*int16)(unsafe.Add(a, uint32(hD)+34)))
	dv = bq + hE - 1
	br = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hF <= br {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = br + 1
	hI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aE = hI + br*20
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(aE))) = 76
x:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hJ <= bs {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bs + 1
	hM = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aF = hM + bs*20
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(aF))) = 138
w:
	dy = aB & 8192
	if aB&512 == 0 {
		goto bk
	}
	if dy == 0 {
		goto bl
	}
bm:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+80))
	dz = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	if dz == 0 {
		goto bn
	}
	hO = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	dA = -1
	bu = hO + 12
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = dA + 1
	hP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dz != hP {
		dA = dB
		bu = bu + 16
		goto bo
	}
	bv = dB
bp:
	dC = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	dD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hQ <= bw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bw + 1
	hT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	N = hT + bw*20
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(N))) = 102
br:
	m.StepsLeft = b - 1
	Fn22034(m, h, bt)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
bl:
	dE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+108))
	hV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if hV <= bx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bx + 1
	hY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aG = hY + bx*20
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(aG))) = 138
g:
	if aB&2048 == 0 {
		goto y
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if hZ <= 0 {
		goto y
	}
	dG = 0
	by = 20
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	dH = h0 + by
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if h1 == 191 {
		goto z
	}
	dI = *(*int32)(unsafe.Add(a, uint32(dH-20)))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if h2 <= bz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bz + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aH = h5 + bz*20
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(aH))) = 138
z:
	dK = dG + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if dK < h6 {
		dG = dK
		by = by + 24
		goto bt
	}
y:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if h7 == 0 {
		goto A
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dL = int32(uint32(h8) >> 1)
	bA = *(*int32)(unsafe.Add(a, uint32(c)+108))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if h9 <= bA {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bA + 1
	ic = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aI = ic + bA*20
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = dN
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(aI))) = 72
A:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(e)+69)))
	if id == 68 {
		goto bw
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if ij <= bC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bC + 1
	im = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aJ = im + bC*20
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = dT
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = dT
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 9
h:
	in = *(*int32)(unsafe.Add(a, uint32(c)+108))
	io = *(*int32)(unsafe.Add(a, uint32(c)))
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(io)+83)))
	if ip != 0 {
		goto by
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dU = iq + du*20
bz:
	*(*int32)(unsafe.Add(a, uint32(dU)+8)) = in
	goto ay
bg:
	dt = 0
	m.StepsLeft = b - 1
	hx = Fn21529(m, c, 60, bo, dt, dt)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	du = hx
	goto bh
bi:
	m.StepsLeft = b - 1
	hG = Fn21529(m, c, 76, 0, bq, dv)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto x
bj:
	dx = 0
	m.StepsLeft = b - 1
	hK = Fn21529(m, c, 138, dw, dx, dx)
	a = m.M
	b = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	goto w
bk:
	if dy == 0 {
		goto g
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if hN != 0 {
		goto bm
	}
	goto g
bn:
	bv = -32768
	goto bp
bq:
	m.StepsLeft = b - 1
	hR = Fn21529(m, c, 102, dD, dC, bv)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	goto br
bs:
	dF = 0
	m.StepsLeft = b - 1
	hW = Fn21529(m, c, 138, dE, dF, dF)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto g
bu:
	dJ = 0
	m.StepsLeft = b - 1
	h3 = Fn21529(m, c, 138, dI, dJ, dJ)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto z
bv:
	dM = 0
	m.StepsLeft = b - 1
	ia = Fn21529(m, c, 72, dM, dL, dM)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto A
bw:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+72))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	ie = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if !(ie <= bB) {
		*(*int32)(unsafe.Add(a, uint32(c)+108)) = bB + 1
		ii = *(*int32)(unsafe.Add(a, uint32(c)+104))
		O = ii + bB*20
		dQ = 0
		*(*int32)(unsafe.Add(a, uint32(O)+16)) = dQ
		*(*int32)(unsafe.Add(a, uint32(O)+12)) = dQ
		*(*int32)(unsafe.Add(a, uint32(O)+8)) = dO
		*(*int32)(unsafe.Add(a, uint32(O)+4)) = dP
		*(*int32)(unsafe.Add(a, uint32(O))) = 10
		goto h
	}
	m.StepsLeft = b - 1
	ig = Fn21529(m, c, 10, dP, dO, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto h
bx:
	dS = 0
	m.StepsLeft = b - 1
	ik = Fn21529(m, c, 9, dS, dR, dS)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	goto h
by:
	dU = 46129776
	goto bz
aA:
	eW = 0
	dV = m.G0
	k = dV + -64
	m.G0 = k
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	if 100 <= uint32(it) {
		goto bA
	}
	iv = *(*int32)(unsafe.Add(a, uint32(g)+88))
	z = *(*int32)(unsafe.Add(a, uint32(g)+64))
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(g)+68)))
	p = iw + ix*48 + 8
	iy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(k))) = iz
	m.StepsLeft = b - 1
	Fn21991(m, f, 1, 8519003, k)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if 0 < aK {
		goto bB
	}
	eZ = eW
bC:
	bI = 0
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if iU&64 != 0 {
		B = bI
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d4 <= 0 {
		B = bI
		goto i
	}
	kW = *(*int64)(unsafe.Add(a, uint32(iv)+8))
	bJ = d4
	d5 = 0
	bK = 40
	P = bI
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aO = iV + bK
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(aO-30))))
	if iW&32770 != 0 {
		goto bE
	}
bF:
	kX = *(*int64)(unsafe.Add(a, uint32(aO)))
	if kX&(kW|eZ^-1) != 0 {
		aP = bJ
		aQ = P
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aO-40)))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+4)))
	if iY&3 != 0 {
		aP = bJ
		aQ = P
		goto B
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(f)))
	d7 = 0
	m.StepsLeft = b - 1
	i0 = Fn21947(m, iZ, d6, d7, d7)
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i2 = Fn21904(m, f, P, i0)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aP = i4
	aQ = i2
B:
	d8 = d5 + 1
	if d8 < aP {
		bJ = aP
		d5 = d8
		bK = bK + 48
		P = aQ
		goto bD
	}
	B = aQ
i:
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bL == 0 {
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+108))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if i5 <= bM {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bM + 1
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aR = i8 + bM*20
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aR))) = 138
C:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4294967297
	kY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(p)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	ja = i9 + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(ja)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = k3
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(Q)
	m.StepsLeft = b - 1
	bN = Fn21994(m, f, dV+-56, B, Q, Q, Q, 4096, Q)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if bN != 0 {
		goto bH
	}
bI:
	if B != 0 {
		goto bJ
	}
bK:
	ep = *(*int32)(unsafe.Add(a, uint32(f)+252))
	if ep != 0 {
		goto bL
	}
	es = 0
bM:
	*(*int32)(unsafe.Add(a, uint32(f)+252)) = es
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	jW = jV - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+23)) = uint8(jW)
bN:
	m.G0 = k - -64
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+41)))
	if jX&2 == 0 {
		goto b
	}
	jY = *(*int32)(unsafe.Add(a, uint32(y)+32))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+56)))
	if jZ&8 == 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if et == 0 {
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = et
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if j0 == j1 {
		goto bP
	}
bQ:
	eu = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if eu != 0 {
		aX = eu
		goto bO
	}
	goto b
bA:
	m.StepsLeft = b - 1
	Fn21414(m, f, 8510618, 0)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto bN
bB:
	dW = aK
	A = l0 + 848
	eX = eW
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = *(*int32)(unsafe.Add(a, uint32(A)))
	kV = *(*int64)(unsafe.Add(a, uint32(iB)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(A-20))))
	dX = iC + iD*48
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+21)))
	if iE&64 == 0 {
		goto D
	}
	dY = *(*int32)(unsafe.Add(a, uint32(dX+8)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(dY)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	dZ = bD + iH - 1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+108))
	iI = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iI <= bE {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bE + 1
	iL = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aL = iL + bE*20
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = dZ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(aL))) = 76
D:
	d0 = *(*int32)(unsafe.Add(a, uint32(A-84)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+108))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iM <= bF {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bF + 1
	iP = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aM = iP + bF*20
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = d0
	*(*int32)(unsafe.Add(a, uint32(aM))) = 138
bU:
	bG = *(*int32)(unsafe.Add(a, uint32(A-80)))
	if bG == 0 {
		goto E
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+108))
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if iQ <= bH {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bH + 1
	iT = *(*int32)(unsafe.Add(a, uint32(d)+104))
	aN = iT + bH*20
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aN))) = 138
E:
	eY = eX | kV
	d3 = dW - 1
	if d3 != 0 {
		dW = d3
		A = A + 104
		eX = eY
		goto bR
	}
	eZ = eY
	goto bC
bS:
	m.StepsLeft = b - 1
	iJ = Fn21529(m, d, 76, 0, bD, dZ)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto D
bT:
	d1 = 0
	m.StepsLeft = b - 1
	iN = Fn21529(m, d, 138, d0, d1, d1)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto bU
bV:
	d2 = 0
	m.StepsLeft = b - 1
	iR = Fn21529(m, d, 138, bG, d2, d2)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	goto E
bE:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(aO-28))))
	if iX != 8192 {
		B = P
		goto i
	}
	goto bF
bG:
	d9 = 0
	m.StepsLeft = b - 1
	i6 = Fn21529(m, d, 138, bL, d9, d9)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto C
bH:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+48))
	i = ea + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = i
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(bN)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+28)))
	if jc&128 == 0 {
		goto bW
	}
	ee = bP + 8
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ee)))
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+55)))
	if jh&3 != 2 {
		ee = aS + 20
		goto bX
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+50)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ea + aT
	if aT == 0 {
		goto bY
	}
	bR = 0
	bS = i
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	jj = int32(*(*int16)(unsafe.Add(a, uint32(ji+bR))))
	m.StepsLeft = b - 1
	Fn22035(m, d, bP, bO, jj, bS)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	ef = bR + 2
	if aT<<1 != ef {
		bR = ef
		bS = bS + 1
		goto bZ
	}
	j = aT
j:
	bT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bT == 0 {
		goto F
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	eg = aU + 2
	jl = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jl <= aU {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aU + 1
	jo = *(*int32)(unsafe.Add(a, uint32(d)+104))
	S = jo + aU*20
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(S))) = 64833
F:
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jp = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jp <= bU {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bU + 1
	js = *(*int32)(unsafe.Add(a, uint32(d)+104))
	T = js + bU*20
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(T))) = 64796
b2:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if ei == 0 {
		goto b3
	}
	ek = ei - 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(ek)
	ju = *(*int32)(unsafe.Add(a, uint32(f+ek&255<<2)+132))
	v = ju
b4:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jv <= bV {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bV + 1
	jy = *(*int32)(unsafe.Add(a, uint32(d)+104))
	U = jy + bV*20
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(U))) = 98
b6:
	el = *(*int32)(unsafe.Add(a, uint32(z)))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jz = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jz <= bW {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bW + 1
	jC = *(*int32)(unsafe.Add(a, uint32(d)+104))
	V = jC + bW*20
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(V))) = 64908
b8:
	if v == 0 {
		goto G
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if 7 < uint32(bX) {
		goto G
	}
	jD = bX + 1
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(jD)
	*(*int32)(unsafe.Add(a, uint32(f+bX<<2)+132)) = v
G:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+108))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bY == 0 {
		X = aV
		goto H
	}
	jE = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jE <= aV {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aV + 1
	jH = *(*int32)(unsafe.Add(a, uint32(d)+104))
	W = jH + aV*20
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(W))) = 64955
ca:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if aW <= 0 {
		X = aW
		goto H
	}
	jI = *(*int32)(unsafe.Add(a, uint32(d)+104))
	jJ = 16
	*(*uint16)(unsafe.Add(a, uint32(jI+aW*20-18))) = uint16(jJ)
	X = aW
H:
	em = *(*int32)(unsafe.Add(a, uint32(z)+12))
	en = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if jK <= X {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = X + 1
	jN = *(*int32)(unsafe.Add(a, uint32(d)+104))
	Y = jN + X*20
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = eo
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = eo
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = en
	*(*int32)(unsafe.Add(a, uint32(Y))) = 10
cc:
	m.StepsLeft = b - 1
	Fn22005(m, bN)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto bI
bW:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+108))
	jd = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if !(jd <= bQ) {
		ec = 1
		*(*int32)(unsafe.Add(a, uint32(d)+108)) = bQ + ec
		jg = *(*int32)(unsafe.Add(a, uint32(d)+104))
		R = jg + bQ*20
		ed = 0
		*(*int32)(unsafe.Add(a, uint32(R)+16)) = ed
		*(*int32)(unsafe.Add(a, uint32(R)+12)) = ed
		*(*int32)(unsafe.Add(a, uint32(R)+8)) = i
		*(*int32)(unsafe.Add(a, uint32(R)+4)) = bO
		*(*int32)(unsafe.Add(a, uint32(R))) = 136
		j = ec
		goto j
	}
	m.StepsLeft = b - 1
	je = Fn21529(m, d, 136, bO, i, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	j = 1
	goto j
bY:
	j = 0
	goto j
b0:
	m.StepsLeft = b - 1
	jm = Fn21517(m, d, 65, bT, eg, i, j)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto F
b1:
	m.StepsLeft = b - 1
	jq = Fn21517(m, d, 28, eh, eb, i, j)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto b2
b3:
	jt = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ej = jt + 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ej
	v = ej
	goto b4
b5:
	m.StepsLeft = b - 1
	jw = Fn21529(m, d, 98, i, j, v)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	goto b6
b7:
	m.StepsLeft = b - 1
	jA = Fn21517(m, d, 140, el, v, i, j)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	jF = Fn21517(m, d, 187, bY, 0, i, j)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	goto ca
cb:
	m.StepsLeft = b - 1
	jL = Fn21529(m, d, 10, en, em, 0)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto cc
bJ:
	jP = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn21358(m, jP, B)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto bK
bL:
	eq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(eq)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(jR)+83)))
	if jS != 0 {
		goto cd
	}
	jT = *(*int32)(unsafe.Add(a, uint32(eq)+104))
	er = jT + ep*20
ce:
	jU = *(*int32)(unsafe.Add(a, uint32(er)+8))
	es = jU
	goto bM
cd:
	er = 46129776
	goto ce
bP:
	*(*int64)(unsafe.Add(a, uint32(aX)+4)) = -1
	goto bQ
aB:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(j4)+83)))
	if j5 == 0 {
		goto cf
	}
	ev = 46129776
cg:
	j7 = *(*int32)(unsafe.Add(a, uint32(h)))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+83)))
	if j8 != 0 {
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b1)+108))
	if ew <= b0 {
		goto b
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	ex = ew - b0
	q = ev
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = q + 4
	kc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if kc != j9 {
		goto k
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ey != 136 {
		goto ci
	}
	kg = 127
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(kg)
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
k:
	eC = ex - 1
	if eC != 0 {
		ex = eC
		q = q + 20
		goto ch
	}
	goto b
cf:
	j6 = *(*int32)(unsafe.Add(a, uint32(b1)+104))
	ev = j6 + b0*20
	goto cg
ci:
	if ey != 95 {
		goto k
	}
	kd = 81
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(kd)
	ez = 2
	*(*uint16)(unsafe.Add(a, uint32(q+ez))) = uint16(ez)
	eA = q + 8
	ke = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = q + 12
	kf = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = kf
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	*(*int32)(unsafe.Add(a, uint32(b2))) = kb + ke
	goto k
aC:
	eE = y + 32
	goto aD
aF:
	*(*int64)(unsafe.Add(a, uint32(aY)+4)) = -1
	goto aG
aH:
	ks = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b5 = ks + eH*20
	goto aI
cj:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cd
	kJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = kJ
	goto d
aK:
	if b6 == 136 {
		kG = 144
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(kG)
		kH = *(*int32)(unsafe.Add(a, uint32(g)+8))
		*(*int32)(unsafe.Add(a, uint32(o)+4)) = kH
		goto d
	}
	if b6 != 95 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(b3)+28))
	if eI&128 != 0 {
		goto ck
	}
	eK = 0
	eL = base.I32_extend16_s(b7)
	if base.B2i32(eI&32 == eK)|base.B2i32(eL < eK) != 0 {
		cb = eL
		goto I
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	eM = b7
	b9 = ky + 10
	eN = -1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	eO = 1
	eP = eN + eO
	ca = int32(uint32(kz)>>5)&eO + eM
	if eP < base.I32_extend16_s(ca) {
		eM = ca
		b9 = b9 + 12
		eN = eP
		goto cl
	}
	cb = ca
I:
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+52)))
	if eQ != 0 {
		goto cm
	}
cn:
	ce = *(*int32)(unsafe.Add(a, uint32(y)+40))
	if ce&67108928 == 0 {
		goto d
	}
	if ce&64 != 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = ce & -67108929
	kD = *(*int32)(unsafe.Add(a, uint32(g)+40))
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+40)))
	m.StepsLeft = b - 1
	Fn22180(m, h, kD-1, a1, g, kE)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto d
ck:
	eJ = b3 + 8
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+55)))
	if kv&3 != 2 {
		eJ = b8 + 20
		goto cp
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(kw+b7<<1))))
	cb = kx
	goto I
cm:
	kA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cc = kA
	cd = 0
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if cb&65535 == kB {
		goto cj
	}
	eR = cd + 1
	if eQ != eR {
		cc = cc + 2
		cd = eR
		goto cq
	}
	goto cn
co:
	m.StepsLeft = b - 1
	Fn21414(m, h, 8532135, 0)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	goto d
aL:
	m.StepsLeft = b - 1
	Fn22073(m, aZ, c, eU)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto u
	goto u
}
