package p27

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p21"
	"math"
	"unsafe"
)

func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j2, c, w, e7, j3, bs, j4, j5, I, e8, bt, bu, e9, j6, fa, T int32
	var j7, fb, fc, U, j8, fd, n, j9, bv, fe, J, ka, bw, ff, bx, by int32
	var fg, kb, fh, V, fi, fj, kc, bz, fk, K, kd, bA, fl, bB, bC, fm int32
	var ke, fn, W, fo, kf, kg, X, kh, bD, fp, A, ki, bE, fq, bF, bG int32
	var fr, kj, fs, Y, ft, fu, kk, kl, km, bH, kn, r, ko, kp, kq, kr int32
	var ks, kt, ku, kv, fv, bI, bJ, fw, kw, fx, Z, fy, fz, fA, bK, bL int32
	var fB, kx, fC, aa, fD, ky, B, fE, C, kz, bM, fF, bN, bO, fG, kA int32
	var fH, ab, fI, fJ, kB, kC, kD, bP, kE, s, kF, kG, kH, kI, kJ, kK int32
	var kL, kM, fK, bQ, bR, fL, kN, fM, ac, fN, fO, fP, bS, bT, fQ, kO int32
	var fR, ad, fS, kP, D, fT, E, kQ, bU, fU, bV, bW, fV, kR, fW, ae int32
	var fX, fY, kS, kT, kU, bX, kV, bY, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var bZ, k4, fZ, k5, af, f0, F, k6, b0, f1, b1, b2, f2, k7, f3, ag int32
	var f4, f5, k8, k9, la, b3, lb, b4, lc, ld, le, lf, lg, lh, li, lj int32
	var f6, b5, lk, f7, ll, l, f8, lm, b6, f9, e, h, ln, b7, ga, b8 int32
	var b9, gb, lo, gc, ah, lp, ca, gd, cb, cc, ge, lq, gf, ai, lr, cd int32
	var gg, ce, cf, gh, ls, gi, aj, lt, cg, gj, ch, ci, gk, lu, gl, ak int32
	var lv, cj, gm, ck, cl, gn, lw, gp, al, lx, cm, gq, cn, co, gr, ly int32
	var gs, am, lz, cp, gt, cq, cr, gu, lA, gv, an, lB, cs, gw, ct, cu int32
	var gx, lC, gy, ao, lD, cv, gz, cw, cx, gA, lE, gB, ap, lF, cy, gC int32
	var cz, cA, gD, lG, gE, aq, ar, lH, lI, gF, lJ, lK, cB, gG, lL, lM int32
	var lN, cC, gH, cD, cE, gI, lO, gJ, as, lP, cF, gK, cG, cH, gL, lQ int32
	var gM, at, lR, cI, gN, x, gO, cJ, gP, cK, cL, gQ, lS, gR, au, cM int32
	var gS, cN, cO, gT, lT, gU, av, cP, gV, cQ, cR, gW, lU, gX, aw, cS int32
	var gY, cT, cU, gZ, lV, g0, ax, lW, g1, lX, lY, lZ, l3, g2, l4, g3 int32
	var l5, l6, l7, l8, l9, ma, mb, g4, mc, md, me, t, mf, cV, g5, cW int32
	var cX, g6, mg, g7, ay, mh, cY, g8, cZ, c0, g9, mi, ha, az, hb, aA int32
	var hc, mj, mk, hd, he, ml, hf, mm, mn, mo, mp, G, L, c1, c2, hg int32
	var mq, hh, N, c3, mr, ms, aB, mt, mu, c4, mv, mw, c5, mx, my, mz int32
	var mA, mB, mC, mD, mE, mF, aC, mG, mH, mI, mJ, c6, aD, c7, hi, mK int32
	var O, hj, hk, mL, mM, mN, mO, mP, y, hl, mQ, c8, hm, c9, da, hn int32
	var mR, ho, aE, mS, db, hp, dc, dd, hq, mT, hr, aF, mU, aG, mV, mW int32
	var mX, mY, de, hs, df, dg, ht, mZ, hu, aH, m0, dh, hv, di, dj, hw int32
	var m1, hx, aI, m2, aJ, m3, m4, m5, d, m6, dk, hy, dl, dm, hz, m7 int32
	var hA, aK, m8, dn, hB, do, dp, hC, m9, hD, aL, na, nb, nc, dq, hE int32
	var dr, ds, hF, nd, hG, aM, ne, dt, hH, du, dv, hI, nf, hJ, aN, ng int32
	var nh, ni, dw, hK, dx, dy, hL, nj, hM, aO, nk, dz, hN, dA, dB, hO int32
	var nl, hP, aP, nm, nn, no, dC, hQ, dD, dE, hR, np, hS, aQ, nq, dF int32
	var hT, dG, dH, hU, nr, hV, aR, hW, z, ns, dI, hX, dJ, dK, hY, nt int32
	var hZ, aS, h0, h1, nu, nv, h2, h3, nw, h4, nx, ny, nz, nA, nB, nC int32
	var aT, h5, dL, dM, h6, nD, h7, aU, nE, nF, nG, nH, h8, nI, h9, nJ int32
	var aV, nK, ia, nL, nM, dN, ib, dO, dP, ic, nN, id, aW, nO, nP, ie int32
	var nQ, ig, nR, aX, nS, ih, nT, nU, nV, f, nW, nX, ii, o, ij, dQ int32
	var ik, dR, dS, il, nY, im, aY, dT, in, dU, dV, io, nZ, ip, aZ, dW int32
	var iq, dX, dY, ir, n0, is, a0, dZ, it, d0, d1, iu, n1, iv, a1, d2 int32
	var iw, d3, d4, ix, n2, iy, a2, d5, iz, d6, d7, iA, n3, iB, a3, n4 int32
	var iC, a4, d8, iD, P, n5, d9, iE, ea, eb, iF, n6, iG, a5, iH, a6 int32
	var ec, iI, n7, n8, iJ, iK, Q, n9, ed, iL, ee, ef, iM, oa, iN, a7 int32
	var iO, ob, oc, eg, od, oe, iP, of, og, oh, iQ, oi, eh, iR, H, oj int32
	var ei, iS, ej, ek, iT, ok, iU, a8, iV, ol, om, on, oo, p, op, el int32
	var iW, em, en, iX, oq, iY, a9, or, eo, iZ, ep, eq, i0, os, i1, ba int32
	var ot, ou, i2, i, ov, er, i3, es, et, i4, ow, i5, bb, ox, eu, i6 int32
	var ev, ew, i7, oy, i8, bc, oz, oA, oB, oC, i9, bd, ja, oD, oE, jb int32
	var jc, oF, jd, oG, oH, oI, ex, je, ey, ez, jf, oJ, jg, be, oK, eA int32
	var jh, eB, eC, ji, oL, jj, bf, oM, oN, eD, jk, eE, eF, jl, oO, jm int32
	var bg, oP, eG, jn, eH, eI, jo, oQ, jp, bh, oR, oS, eJ, jq, eK, eL int32
	var jr, oT, js, bi, oU, eM, jt, eN, eO, ju, oV, jv, bj, eP, oW, oX int32
	var jw, oY, oZ, o0, eQ, o1, o2, o3, u, o4, o5, o6, o7, o8, o9, pa int32
	var pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, jx, R, pl, eR, jy, eS int32
	var eT, jz, pm, jA, bk, jB, pn, po, q, pp, eU, jC, eV, eW, jD, pq int32
	var jE, bl, pr, eX, jF, eY, eZ, jG, ps, jH, bm, pt, pu, jI, bn, jJ int32
	var pv, pw, jK, jL, px, jM, py, pz, pA, jN, pB, pC, jO, jP, pD, jQ int32
	var pE, pF, S, j, pG, e0, jR, e1, e2, jS, pH, jT, bo, pI, e3, jU int32
	var e4, e5, jV, pJ, jW, bp, bq, pK, pL, jX, pM, pN, e6, jY, pO, pP int32
	var br, pQ, pR, g, jZ, v, pS, j0, pT, k, pU int32
	var j1 int64
	_, _, _, _, _, _, _, _, _, _, _, _ = mj, na, ng, nm, nu, nE, n7, ob, oD, pn, pv, pB
	j2 = m.G0
	c = j2 - 144
	m.G0 = c
	w = l1 + 24
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j3 = *(*int32)(unsafe.Add(a, uint32(e7)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bs&511 != 0 {
		goto a7
	}
a8:
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(e7)+16)) = l2
	j5 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j5
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = I
	if I == 0 {
		goto aO
	}
	e8 = 8817704
	if I == e8 {
		goto a9
	}
	if I == 0 {
		goto ba
	}
	bt = I
	bu = e8
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if e9 != j6 {
		goto bc
	}
	fa = 1
	if e9 != 0 {
		bt = bt + fa
		bu = bu + fa
		goto bb
	}
	T = 1
q:
	if T == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 1
aO:
	j7 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = j7 + 1
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if fb == 0 {
		goto aP
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	if fc == 0 {
		goto aP
	}
	U = fc
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if j8 == 1 {
		goto be
	}
	fd = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if fd != 0 {
		U = fd
		goto bd
	}
aP:
	n = 0
bf:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bv = 0
	if n == bv {
		l = bv
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fe == 0 {
		l = bv
		goto e
	}
	J = fe
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if ka == 0 {
		goto bh
	}
bi:
	fi = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if fi != 0 {
		J = fi
		goto bg
	}
	bz = 0
bj:
	fk = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fk == 0 {
		goto bk
	}
	K = fk
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if kd == 0 {
		goto bm
	}
bn:
	fo = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if fo != 0 {
		K = fo
		goto bl
	}
	bD = bz
bo:
	fp = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fp == 0 {
		l = bD
		goto e
	}
	A = fp
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if ki == 0 {
		goto bq
	}
br:
	ft = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if ft != 0 {
		A = ft
		goto bp
	}
	B = bD
k:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fE == 0 {
		l = B
		goto e
	}
	C = fE
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if kz == 0 {
		goto bt
	}
bu:
	fI = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if fI != 0 {
		C = fI
		goto bs
	}
	D = B
l:
	fT = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if fT == 0 {
		l = D
		goto e
	}
	E = fT
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if kQ == 0 {
		goto bw
	}
bx:
	fX = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if fX != 0 {
		E = fX
		goto bv
	}
	af = D
aQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if f0 == 0 {
		l = af
		goto e
	}
	F = f0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if k6 == 0 {
		goto bz
	}
bA:
	f4 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if f4 != 0 {
		F = f4
		goto by
	}
	l = af
e:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f8 != j9 {
		goto bB
	}
	b6 = l
bC:
	if b6 != 0 {
		k = b6
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if f9 == 0 {
		goto bD
	}
	e = f9
	h = 0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ln = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ln == 0 {
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ga = 8719601
	if b7 == ga {
		goto bF
	}
	if b7 == 0 {
		goto bG
	}
	b8 = b7
	b9 = ga
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if gb != lo {
		goto bI
	}
	gc = 1
	if gb != 0 {
		b8 = b8 + gc
		b9 = b9 + gc
		goto bH
	}
	ah = 1
r:
	if ah != 0 {
		goto bJ
	}
bK:
	lr = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lr == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gg = 8431783
	if cd == gg {
		goto bL
	}
	if cd == 0 {
		goto bM
	}
	ce = cd
	cf = gg
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if gh != ls {
		goto bO
	}
	gi = 1
	if gh != 0 {
		ce = ce + gi
		cf = cf + gi
		goto bN
	}
	aj = 1
s:
	if aj != 0 {
		goto bP
	}
bQ:
	lv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lv == 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gm = 8697798
	if cj == gm {
		goto bR
	}
	if cj == 0 {
		goto bS
	}
	ck = cj
	cl = gm
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if gn != lw {
		goto bU
	}
	gp = 1
	if gn != 0 {
		ck = ck + gp
		cl = cl + gp
		goto bT
	}
	al = 1
t:
	if al != 0 {
		goto bV
	}
bW:
	lz = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lz == 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gt = 8584435
	if cp == gt {
		goto bX
	}
	if cp == 0 {
		goto bY
	}
	cq = cp
	cr = gt
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if gu != lA {
		goto b0
	}
	gv = 1
	if gu != 0 {
		cq = cq + gv
		cr = cr + gv
		goto bZ
	}
	an = 1
u:
	if an == 0 {
		goto h
	}
	lB = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	gw = 8817704
	if cs == gw {
		goto b1
	}
	if cs == 0 {
		goto b2
	}
	ct = cs
	cu = gw
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if gx != lC {
		goto b4
	}
	gy = 1
	if gx != 0 {
		ct = ct + gy
		cu = cu + gy
		goto b3
	}
	ao = 1
v:
	if ao == 0 {
		goto h
	}
w:
	lD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lD == 0 {
		g = h
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gz = 8584435
	if cv == gz {
		goto b5
	}
	if cv == 0 {
		goto b6
	}
	cw = cv
	cx = gz
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if gA != lE {
		goto b8
	}
	gB = 1
	if gA != 0 {
		cw = cw + gB
		cx = cx + gB
		goto b7
	}
	ap = 1
x:
	if ap == 0 {
		goto aR
	}
	lF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(lF)+8))
	gC = 8817704
	if cy == gC {
		goto b9
	}
	if cy == 0 {
		goto ca
	}
	cz = cy
	cA = gC
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if gD != lG {
		goto cc
	}
	gE = 1
	if gD != 0 {
		cz = cz + gE
		cA = cA + gE
		goto cb
	}
	aq = 1
y:
	if aq == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	ar = Fn5897(m, l0, e, 1)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if lI == 0 {
		goto cd
	}
	if ar == 0 {
		g = h
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(ar)))
	lJ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[lJ].(func(*base.Module, int32))(m, ar)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if gF == 0 {
		g = h
		goto c
	}
	cB = gF
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = *(*int32)(unsafe.Add(a, uint32(cB)))
	lL = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[lL].(func(*base.Module, int32))(m, cB)
	a = m.M
	b = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	if gG != 0 {
		cB = gG
		goto ce
	}
	g = h
c:
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if jZ != 0 {
		e = jZ
		h = g
		goto bE
	}
	v = g
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f8 == pS {
		k = v
		goto d
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j0 != 0 {
		k = j0
		goto d
	}
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = pT
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bs
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = j4
	pU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(pU)+16)) = j3
	m.G0 = c + 144
	m.StepsLeft = b
	return k
a7:
	*(*int32)(unsafe.Add(a, uint32(w))) = bs & -512
	goto a8
a9:
	T = 1
	goto q
ba:
	T = 0
	goto q
bc:
	T = 0
	goto q
be:
	n = U
	goto bf
cf:
	m.StepsLeft = b - 1
	fj = Fn5893(m, l0, J)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if fj == -1 {
		k = -1
		goto d
	}
	bz = fj
	goto bj
bh:
	bw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ff = 8754368
	if bw == ff {
		goto cg
	}
	if bw == 0 {
		goto ch
	}
	bx = bw
	by = ff
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if fg != kb {
		goto cj
	}
	fh = 1
	if fg != 0 {
		bx = bx + fh
		by = by + fh
		goto ci
	}
	V = 1
z:
	if V != 0 {
		goto cf
	}
	goto bi
cg:
	V = 1
	goto z
ch:
	V = 0
	goto z
cj:
	V = 0
	goto z
a:
	m.StepsLeft = b
	return 0
bk:
	l = bz
	goto e
ck:
	m.StepsLeft = b - 1
	kf = Fn6035(m, 29)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	X = Fn5894(m, l0, K, kf, 0)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	switch X + 1 {
	case 0:
		k = X
		goto d
	case 1:
		bD = X
		goto bo
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 3037
	l = X
	goto e
bm:
	bA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fl = 8739549
	if bA == fl {
		goto cl
	}
	if bA == 0 {
		goto cm
	}
	bB = bA
	bC = fl
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if fm != ke {
		goto co
	}
	fn = 1
	if fm != 0 {
		bB = bB + fn
		bC = bC + fn
		goto cn
	}
	W = 1
A:
	if W != 0 {
		goto ck
	}
	goto bn
cl:
	W = 1
	goto A
cm:
	W = 0
	goto A
co:
	W = 0
	goto A
cp:
	m.StepsLeft = b - 1
	fu = Fn5493(m, A)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if fu == 0 {
		goto cq
	}
	bH = fu
cr:
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	r = Fn5558(m, kn, bH, -1)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kp].(func(*base.Module, int32))(m, bH)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if r == 0 {
		goto cs
	}
ct:
	fv = 8783729
	if r == fv {
		goto cu
	}
	if r == 0 {
		goto cv
	}
	bI = r
	bJ = fv
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if fw != kw {
		goto cx
	}
	fx = 1
	if fw != 0 {
		bI = bI + fx
		bJ = bJ + fx
		goto cw
	}
	Z = 1
B:
	if Z != 0 {
		goto cy
	}
	fA = 8783727
	if r == fA {
		goto cz
	}
	if r == 0 {
		goto cA
	}
	bK = r
	bL = fA
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if fB != kx {
		goto cC
	}
	fC = 1
	if fB != 0 {
		bK = bK + fC
		bL = bL + fC
		goto cB
	}
	aa = 1
C:
	if aa != 0 {
		B = 0
		goto k
	}
	fD = 0
	m.StepsLeft = b - 1
	Fn5895(m, l0, 1705, A, fD, 8990329, r, fD)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	B = 1
	goto k
bq:
	bE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fq = 8449473
	if bE == fq {
		goto cD
	}
	if bE == 0 {
		goto cE
	}
	bF = bE
	bG = fq
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if fr != kj {
		goto cG
	}
	fs = 1
	if fr != 0 {
		bF = bF + fs
		bG = bG + fs
		goto cF
	}
	Y = 1
D:
	if Y != 0 {
		goto cp
	}
	goto br
cD:
	Y = 1
	goto D
cE:
	Y = 0
	goto D
cG:
	Y = 0
	goto D
cq:
	m.StepsLeft = b - 1
	kl = Fn5078(m, 9076941)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	bH = kl
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kr + 1
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	kt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5536(m, ks, kt, ku, 16, 0)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto ct
cu:
	Z = 1
	goto B
cv:
	Z = 0
	goto B
cx:
	Z = 0
	goto B
cy:
	fy = 0
	fz = *(*int32)(unsafe.Add(a, uint32(w)))
	if fz&1 != 0 {
		B = fy
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fz | 1
	B = fy
	goto k
cz:
	aa = 1
	goto C
cA:
	aa = 0
	goto C
cC:
	aa = 0
	goto C
cH:
	m.StepsLeft = b - 1
	fJ = Fn5493(m, C)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	if fJ == 0 {
		goto cI
	}
	bP = fJ
cJ:
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	s = Fn5558(m, kE, bP, -1)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kG].(func(*base.Module, int32))(m, bP)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if s == 0 {
		goto cK
	}
cL:
	fK = 8783729
	if s == fK {
		goto cM
	}
	if s == 0 {
		goto cN
	}
	bQ = s
	bR = fK
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if fL != kN {
		goto cP
	}
	fM = 1
	if fL != 0 {
		bQ = bQ + fM
		bR = bR + fM
		goto cO
	}
	ac = 1
E:
	if ac != 0 {
		goto cQ
	}
	fP = 8783727
	if s == fP {
		goto cR
	}
	if s == 0 {
		goto cS
	}
	bS = s
	bT = fP
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if fQ != kO {
		goto cU
	}
	fR = 1
	if fQ != 0 {
		bS = bS + fR
		bT = bT + fR
		goto cT
	}
	ad = 1
F:
	if ad != 0 {
		D = 0
		goto l
	}
	fS = 0
	m.StepsLeft = b - 1
	Fn5895(m, l0, 1701, C, fS, 8990329, s, fS)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	D = 1
	goto l
bt:
	bM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fF = 8449492
	if bM == fF {
		goto cV
	}
	if bM == 0 {
		goto cW
	}
	bN = bM
	bO = fF
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if fG != kA {
		goto cY
	}
	fH = 1
	if fG != 0 {
		bN = bN + fH
		bO = bO + fH
		goto cX
	}
	ab = 1
G:
	if ab != 0 {
		goto cH
	}
	goto bu
cV:
	ab = 1
	goto G
cW:
	ab = 0
	goto G
cY:
	ab = 0
	goto G
cI:
	m.StepsLeft = b - 1
	kC = Fn5078(m, 9076941)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	bP = kC
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kI + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5536(m, kJ, kK, kL, 16, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto cL
cM:
	ac = 1
	goto E
cN:
	ac = 0
	goto E
cP:
	ac = 0
	goto E
cQ:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(w)))
	if fO&2 != 0 {
		D = fN
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fO | 2
	D = fN
	goto l
cR:
	ad = 1
	goto F
cS:
	ad = 0
	goto F
cU:
	ad = 0
	goto F
cZ:
	m.StepsLeft = b - 1
	fY = Fn5493(m, E)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if fY == 0 {
		goto c0
	}
	bX = fY
c1:
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	bY = Fn5558(m, kV, bX, -1)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	kX = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kX].(func(*base.Module, int32))(m, bX)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if bY == 0 {
		goto c2
	}
c3:
	m.StepsLeft = b - 1
	bZ = Fn5896(m, bY, w, 4, 8, -1, 16, 32)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	switch bZ + 1 {
	case 0:
		k = bZ
		goto d
	case 1:
		af = bZ
		goto aQ
	default:
	}
	fZ = 0
	m.StepsLeft = b - 1
	Fn5895(m, l0, 3037, E, fZ, 8996200, bY, fZ)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	af = 1
	goto aQ
bw:
	bU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fU = 8449513
	if bU == fU {
		goto c4
	}
	if bU == 0 {
		goto c5
	}
	bV = bU
	bW = fU
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	if fV != kR {
		goto c7
	}
	fW = 1
	if fV != 0 {
		bV = bV + fW
		bW = bW + fW
		goto c6
	}
	ae = 1
H:
	if ae != 0 {
		goto cZ
	}
	goto bx
c4:
	ae = 1
	goto H
c5:
	ae = 0
	goto H
c7:
	ae = 0
	goto H
c0:
	m.StepsLeft = b - 1
	kT = Fn5078(m, 9076941)
	a = m.M
	b = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	bX = kT
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	kZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kZ + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5536(m, k0, k1, k2, 16, 0)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto c3
c8:
	m.StepsLeft = b - 1
	f5 = Fn5493(m, F)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if f5 == 0 {
		goto c9
	}
	b3 = f5
da:
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	b4 = Fn5558(m, lb, b3, -1)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[ld].(func(*base.Module, int32))(m, b3)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if b4 == 0 {
		goto db
	}
dc:
	f6 = -1
	m.StepsLeft = b - 1
	b5 = Fn5896(m, b4, w, 64, 128, 256, f6, f6)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	switch b5 + 1 {
	case 0:
		k = b5
		goto d
	case 1:
		l = b5
		goto e
	default:
	}
	f7 = 0
	m.StepsLeft = b - 1
	Fn5895(m, l0, 3037, F, f7, 8996014, b4, f7)
	a = m.M
	b = m.StepsLeft
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	l = 1
	goto e
bz:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	f1 = 8449526
	if b0 == f1 {
		goto dd
	}
	if b0 == 0 {
		goto de
	}
	b1 = b0
	b2 = f1
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if f2 != k7 {
		goto dg
	}
	f3 = 1
	if f2 != 0 {
		b1 = b1 + f3
		b2 = b2 + f3
		goto df
	}
	ag = 1
I:
	if ag != 0 {
		goto c8
	}
	goto bA
dd:
	ag = 1
	goto I
de:
	ag = 0
	goto I
dg:
	ag = 0
	goto I
c9:
	m.StepsLeft = b - 1
	k9 = Fn5078(m, 9076941)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	b3 = k9
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lf + 1
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	li = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5536(m, lg, lh, li, 16, 0)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto dc
bB:
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b6 = lm
	goto bC
bD:
	k = 0
	goto d
aS:
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if pQ != 0 {
		v = br
		goto g
	}
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if lR != pR {
		v = br
		goto g
	}
	g = br
	goto c
m:
	br = 0
	goto aS
h:
	d = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if m6 == 0 {
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hy = 8694045
	if dk == hy {
		goto dh
	}
	if dk == 0 {
		goto di
	}
	dl = dk
	dm = hy
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if hz != m7 {
		goto dk
	}
	hA = 1
	if hz != 0 {
		dl = dl + hA
		dm = dm + hA
		goto dj
	}
	aK = 1
K:
	if aK == 0 {
		goto aT
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dn = *(*int32)(unsafe.Add(a, uint32(m8)+8))
	hB = 8817704
	if dn == hB {
		goto dl
	}
	if dn == 0 {
		goto dm
	}
	do = dn
	dp = hB
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if hC != m9 {
		goto do
	}
	hD = 1
	if hC != 0 {
		do = do + hD
		dp = dp + hD
		goto dn
	}
	aL = 1
L:
	if aL == 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	na = Fn5903(m, l0, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
b:
	S = d
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if j == 0 {
		v = h
		goto g
	}
	pG = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if pG == 0 {
		d = j
		goto J
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	jR = 8584435
	if e0 == jR {
		goto dp
	}
	if e0 == 0 {
		goto dq
	}
	e1 = e0
	e2 = jR
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if jS != pH {
		goto ds
	}
	jT = 1
	if jS != 0 {
		e1 = e1 + jT
		e2 = e2 + jT
		goto dr
	}
	bo = 1
M:
	if bo == 0 {
		d = j
		goto J
	}
	pI = *(*int32)(unsafe.Add(a, uint32(j)+36))
	e3 = *(*int32)(unsafe.Add(a, uint32(pI)+8))
	jU = 8817704
	if e3 == jU {
		goto dt
	}
	if e3 == 0 {
		goto du
	}
	e4 = e3
	e5 = jU
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(e5))))
	if jV != pJ {
		goto dw
	}
	jW = 1
	if jV != 0 {
		e4 = e4 + jW
		e5 = e5 + jW
		goto dv
	}
	bp = 1
N:
	if bp == 0 {
		d = j
		goto J
	}
	m.StepsLeft = b - 1
	bq = Fn5897(m, l0, j, 1)
	a = m.M
	b = m.StepsLeft
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	pL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if pL == 0 {
		goto dx
	}
	if bq == 0 {
		S = j
		goto n
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bq)))
	pM = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[pM].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	if jX == 0 {
		S = j
		goto n
	}
	e6 = jX
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e6)))
	pO = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[pO].(func(*base.Module, int32))(m, e6)
	a = m.M
	b = m.StepsLeft
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	if jY != 0 {
		e6 = jY
		goto dy
	}
	S = j
	goto n
bF:
	ah = 1
	goto r
bG:
	ah = 0
	goto r
bI:
	ah = 0
	goto r
bJ:
	lp = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(lp)+8))
	gd = 8817704
	if ca == gd {
		goto dz
	}
	if ca == 0 {
		goto dA
	}
	cb = ca
	cc = gd
dB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if ge != lq {
		goto dC
	}
	gf = 1
	if ge != 0 {
		cb = cb + gf
		cc = cc + gf
		goto dB
	}
	ai = 1
O:
	if ai != 0 {
		goto w
	}
	goto bK
dz:
	ai = 1
	goto O
dA:
	ai = 0
	goto O
dC:
	ai = 0
	goto O
bL:
	aj = 1
	goto s
bM:
	aj = 0
	goto s
bO:
	aj = 0
	goto s
bP:
	lt = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	gj = 8817704
	if cg == gj {
		goto dD
	}
	if cg == 0 {
		goto dE
	}
	ch = cg
	ci = gj
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if gk != lu {
		goto dG
	}
	gl = 1
	if gk != 0 {
		ch = ch + gl
		ci = ci + gl
		goto dF
	}
	ak = 1
P:
	if ak != 0 {
		goto w
	}
	goto bQ
dD:
	ak = 1
	goto P
dE:
	ak = 0
	goto P
dG:
	ak = 0
	goto P
bR:
	al = 1
	goto t
bS:
	al = 0
	goto t
bU:
	al = 0
	goto t
bV:
	lx = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(lx)+8))
	gq = 8817704
	if cm == gq {
		goto dH
	}
	if cm == 0 {
		goto dI
	}
	cn = cm
	co = gq
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if gr != ly {
		goto dK
	}
	gs = 1
	if gr != 0 {
		cn = cn + gs
		co = co + gs
		goto dJ
	}
	am = 1
Q:
	if am != 0 {
		goto w
	}
	goto bW
dH:
	am = 1
	goto Q
dI:
	am = 0
	goto Q
dK:
	am = 0
	goto Q
bX:
	an = 1
	goto u
bY:
	an = 0
	goto u
b0:
	an = 0
	goto u
b1:
	ao = 1
	goto v
b2:
	ao = 0
	goto v
b4:
	ao = 0
	goto v
aR:
	lN = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if lN == 0 {
		g = h
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gH = 8431783
	if cC == gH {
		goto dL
	}
	if cC == 0 {
		goto dM
	}
	cD = cC
	cE = gH
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if gI != lO {
		goto dO
	}
	gJ = 1
	if gI != 0 {
		cD = cD + gJ
		cE = cE + gJ
		goto dN
	}
	as = 1
R:
	if as == 0 {
		goto aU
	}
	lP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(lP)+8))
	gK = 8817704
	if cF == gK {
		goto dP
	}
	if cF == 0 {
		goto dQ
	}
	cG = cF
	cH = gK
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if gL != lQ {
		goto dS
	}
	gM = 1
	if gL != 0 {
		cG = cG + gM
		cH = cH + gM
		goto dR
	}
	at = 1
S:
	if at == 0 {
		goto aU
	}
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cI
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cI
	gN = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if gN != 0 {
		goto dT
	}
dU:
	m.StepsLeft = b - 1
	lX = Fn6035(m, 29)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lZ = Fn5899(m, l0, e, 8739518, lX, c+136)
	a = m.M
	b = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g2 = Fn6035(m, 29)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if lZ != 0 {
		goto dV
	}
	m.StepsLeft = b - 1
	l8 = Fn5899(m, l0, e, 8589557, g2, c+132)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if l8 != 0 {
		goto dW
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == 0 {
		goto T
	}
	mf = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if mf == 0 {
		aA = t
		goto U
	}
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	g5 = 8584435
	if cV == g5 {
		goto dX
	}
	if cV == 0 {
		goto dY
	}
	cW = cV
	cX = g5
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if g6 != mg {
		goto d0
	}
	g7 = 1
	if g6 != 0 {
		cW = cW + g7
		cX = cX + g7
		goto dZ
	}
	ay = 1
V:
	if ay == 0 {
		aA = t
		goto U
	}
	mh = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cY = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	g8 = 8817704
	if cY == g8 {
		goto d1
	}
	if cY == 0 {
		goto d2
	}
	cZ = cY
	c0 = g8
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if g9 != mi {
		goto d4
	}
	ha = 1
	if g9 != 0 {
		cZ = cZ + ha
		c0 = c0 + ha
		goto d3
	}
	az = 1
W:
	if az == 0 {
		aA = t
		goto U
	}
	hb = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if hb == 0 {
		goto T
	}
	aA = hb
U:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = hc
	m.StepsLeft = b - 1
	mj = Fn5883(m, c+140, hc, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	hd = 8994394
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = he
	m.StepsLeft = b - 1
	Fn5891(m, l0, aA, 3033, 2, he, hd, 0, 9068947, c+112)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if hf == 0 {
		goto T
	}
	mm = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[mm].(func(*base.Module, int32))(m, hf)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
T:
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+16))
	G = *(*int32)(unsafe.Add(a, uint32(mp)+12))
	L = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if L != 0 {
		goto d5
	}
	if G != 0 {
		goto aV
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn5900(m, l0, 3065, aB, e, 8739258, aB, aB, aB)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = mu
j:
	hl = -1
	if y == hl {
		k = hl
		goto d
	}
	br = y
	goto aS
b5:
	ap = 1
	goto x
b6:
	ap = 0
	goto x
b8:
	ap = 0
	goto x
b9:
	aq = 1
	goto y
ca:
	aq = 0
	goto y
cc:
	aq = 0
	goto y
cd:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ar
	g = h
	goto c
aU:
	mQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if mQ == 0 {
		g = h
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hm = 8719601
	if c8 == hm {
		goto d6
	}
	if c8 == 0 {
		goto d7
	}
	c9 = c8
	da = hm
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if hn != mR {
		goto d9
	}
	ho = 1
	if hn != 0 {
		c9 = c9 + ho
		da = da + ho
		goto d8
	}
	aE = 1
X:
	if aE == 0 {
		goto aW
	}
	mS = *(*int32)(unsafe.Add(a, uint32(e)+36))
	db = *(*int32)(unsafe.Add(a, uint32(mS)+8))
	hp = 8817704
	if db == hp {
		goto ea
	}
	if db == 0 {
		goto eb
	}
	dc = db
	dd = hp
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if hq != mT {
		goto ed
	}
	hr = 1
	if hq != 0 {
		dc = dc + hr
		dd = dd + hr
		goto ec
	}
	aF = 1
Y:
	if aF == 0 {
		goto aW
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	aG = Fn5902(m, l0, l1, e, 2)
	a = m.M
	b = m.StepsLeft
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if aG == -1 {
		k = -1
		goto d
	}
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if mW != 0 {
		v = aG
		goto g
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if mU != mX {
		v = aG
		goto g
	}
	g = aG
	goto c
dL:
	as = 1
	goto R
dM:
	as = 0
	goto R
dO:
	as = 0
	goto R
dP:
	at = 1
	goto S
dQ:
	at = 0
	goto S
dS:
	at = 0
	goto S
dT:
	x = gN
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gO = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if gO == 0 {
		goto ef
	}
	cS = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	gY = 8817704
	if cS == gY {
		goto eg
	}
	if cS == 0 {
		goto eh
	}
	cT = cS
	cU = gY
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if gZ != lV {
		goto ej
	}
	g0 = 1
	if gZ != 0 {
		cT = cT + g0
		cU = cU + g0
		goto ei
	}
	ax = 1
Z:
	if ax == 0 {
		goto o
	}
ek:
	m.StepsLeft = b - 1
	Fn5898(m, l0, x)
	a = m.M
	b = m.StepsLeft
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
o:
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if g1 != 0 {
		x = g1
		goto ee
	}
	goto dU
ef:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gP = 8754368
	if cJ == gP {
		goto el
	}
	if cJ == 0 {
		goto em
	}
	cK = cJ
	cL = gP
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if gQ != lS {
		goto eo
	}
	gR = 1
	if gQ != 0 {
		cK = cK + gR
		cL = cL + gR
		goto en
	}
	au = 1
aa:
	if au != 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gS = 8739518
	if cM == gS {
		goto ep
	}
	if cM == 0 {
		goto eq
	}
	cN = cM
	cO = gS
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if gT != lT {
		goto es
	}
	gU = 1
	if gT != 0 {
		cN = cN + gU
		cO = cO + gU
		goto er
	}
	av = 1
ab:
	if av != 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gV = 8589557
	if cP == gV {
		goto et
	}
	if cP == 0 {
		goto eu
	}
	cQ = cP
	cR = gV
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if gW != lU {
		goto ew
	}
	gX = 1
	if gW != 0 {
		cQ = cQ + gX
		cR = cR + gX
		goto ev
	}
	aw = 1
ac:
	if aw == 0 {
		goto ek
	}
	goto o
el:
	au = 1
	goto aa
em:
	au = 0
	goto aa
eo:
	au = 0
	goto aa
ep:
	av = 1
	goto ab
eq:
	av = 0
	goto ab
es:
	av = 0
	goto ab
et:
	aw = 1
	goto ac
eu:
	aw = 0
	goto ac
ew:
	aw = 0
	goto ac
eg:
	ax = 1
	goto Z
eh:
	ax = 0
	goto Z
ej:
	ax = 0
	goto Z
dV:
	g3 = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	Fn5895(m, l0, 3037, e, g2, g3, l5, g3)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = l7
	goto j
dW:
	m.StepsLeft = b - 1
	ma = Fn6035(m, 29)
	a = m.M
	b = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	g4 = 0
	mc = *(*int32)(unsafe.Add(a, uint32(c)+132))
	m.StepsLeft = b - 1
	Fn5895(m, l0, 3037, e, ma, g4, mc, g4)
	a = m.M
	b = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = me
	goto j
dX:
	ay = 1
	goto V
dY:
	ay = 0
	goto V
d0:
	ay = 0
	goto V
d1:
	az = 1
	goto W
d2:
	az = 0
	goto W
d4:
	az = 0
	goto W
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if c4 == 0 {
		goto ex
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	mw = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	c5 = Fn5509(m, mw, e)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if c5 == 0 {
		goto ey
	}
	m.StepsLeft = b - 1
	mC = Fn5222(m, c4, c5)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[mE].(func(*base.Module, int32))(m, c5)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	aC = mC
ez:
	if aC == 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	mG = Fn5558(m, mv, aC, -1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[mI].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	c6 = mG
eB:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c6
	aD = c6
eC:
	c7 = 0
	m.StepsLeft = b - 1
	hi = Fn5887(m, l0, 1, aD, c7, c7, c7, e, G, L, c+128)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if hi != 0 {
		y = hi
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hj = 0
	if O|base.B2i32(aD == hj) == hj {
		goto eD
	}
	if O == 0 {
		goto m
	}
	mM = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if mM == 0 {
		goto m
	}
	mN = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if mN != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	mO = Fn5901(m, l0, l1, O)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	y = mO
	goto j
d5:
	if G == L {
		goto eE
	}
	if G == 0 {
		goto eF
	}
	if L == 0 {
		goto eG
	}
	c1 = G
	c2 = L
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if hg != mq {
		goto eI
	}
	hh = 1
	if hg != 0 {
		c1 = c1 + hh
		c2 = c2 + hh
		goto eH
	}
	N = 1
p:
	if N == 0 {
		goto aV
	}
	c3 = 0
	m.StepsLeft = b - 1
	Fn5900(m, l0, 3064, c3, e, 8817301, G, c3, c3)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = ms
	goto j
eE:
	N = 1
	goto p
eF:
	N = 0
	goto p
eG:
	N = 0
	goto p
eI:
	N = 0
	goto p
ex:
	aD = 0
	goto eC
ey:
	my = *(*int32)(unsafe.Add(a, uint32(e)+32))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+72))
	m.StepsLeft = b - 1
	mA = Fn5222(m, c4, mz)
	a = m.M
	b = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	aC = mA
	goto ez
eA:
	c6 = 0
	goto eB
eD:
	hk = 0
	m.StepsLeft = b - 1
	Fn5890(m, l0, 3084, e, 8431726, aD, hk, hk)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto m
aW:
	mY = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if mY == 0 {
		g = h
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+8))
	hs = 8697798
	if de == hs {
		goto eJ
	}
	if de == 0 {
		goto eK
	}
	df = de
	dg = hs
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if ht != mZ {
		goto eM
	}
	hu = 1
	if ht != 0 {
		df = df + hu
		dg = dg + hu
		goto eL
	}
	aH = 1
ad:
	if aH == 0 {
		g = h
		goto c
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dh = *(*int32)(unsafe.Add(a, uint32(m0)+8))
	hv = 8817704
	if dh == hv {
		goto eN
	}
	if dh == 0 {
		goto eO
	}
	di = dh
	dj = hv
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if hw != m1 {
		goto eQ
	}
	hx = 1
	if hw != 0 {
		di = di + hx
		dj = dj + hx
		goto eP
	}
	aI = 1
ae:
	if aI == 0 {
		g = h
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	aJ = Fn5902(m, l0, l1, e, 3)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if aJ == -1 {
		k = -1
		goto d
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if m4 != 0 {
		v = aJ
		goto g
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if m2 != m5 {
		v = aJ
		goto g
	}
	g = aJ
	goto c
d6:
	aE = 1
	goto X
d7:
	aE = 0
	goto X
d9:
	aE = 0
	goto X
ea:
	aF = 1
	goto Y
eb:
	aF = 0
	goto Y
ed:
	aF = 0
	goto Y
eJ:
	aH = 1
	goto ad
eK:
	aH = 0
	goto ad
eM:
	aH = 0
	goto ad
eN:
	aI = 1
	goto ae
eO:
	aI = 0
	goto ae
eQ:
	aI = 0
	goto ae
f:
	pA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = jN
	m.StepsLeft = b - 1
	pB = Fn5883(m, c+140, jN, pA)
	a = m.M
	b = m.StepsLeft
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	jO = 8995864
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c))) = jP
	m.StepsLeft = b - 1
	Fn5891(m, l0, d, 3033, 2, jP, jO, 0, 9068947, c)
	a = m.M
	b = m.StepsLeft
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if jQ == 0 {
		goto b
	}
	pE = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[pE].(func(*base.Module, int32))(m, jQ)
	a = m.M
	b = m.StepsLeft
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	goto b
aT:
	nc = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if nc == 0 {
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hE = 8694944
	if dq == hE {
		goto eR
	}
	if dq == 0 {
		goto eS
	}
	dr = dq
	ds = hE
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if hF != nd {
		goto eU
	}
	hG = 1
	if hF != 0 {
		dr = dr + hG
		ds = ds + hG
		goto eT
	}
	aM = 1
af:
	if aM == 0 {
		goto aX
	}
	ne = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(ne)+8))
	hH = 8817704
	if dt == hH {
		goto eV
	}
	if dt == 0 {
		goto eW
	}
	du = dt
	dv = hH
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	if hI != nf {
		goto eY
	}
	hJ = 1
	if hI != 0 {
		du = du + hJ
		dv = dv + hJ
		goto eX
	}
	aN = 1
ag:
	if aN == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	ng = Fn5904(m, l0, l1, d, 1)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto b
dh:
	aK = 1
	goto K
di:
	aK = 0
	goto K
dk:
	aK = 0
	goto K
dl:
	aL = 1
	goto L
dm:
	aL = 0
	goto L
do:
	aL = 0
	goto L
aX:
	ni = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ni == 0 {
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hK = 8446657
	if dw == hK {
		goto eZ
	}
	if dw == 0 {
		goto e0
	}
	dx = dw
	dy = hK
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if hL != nj {
		goto e2
	}
	hM = 1
	if hL != 0 {
		dx = dx + hM
		dy = dy + hM
		goto e1
	}
	aO = 1
ah:
	if aO == 0 {
		goto aY
	}
	nk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dz = *(*int32)(unsafe.Add(a, uint32(nk)+8))
	hN = 8817704
	if dz == hN {
		goto e3
	}
	if dz == 0 {
		goto e4
	}
	dA = dz
	dB = hN
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if hO != nl {
		goto e6
	}
	hP = 1
	if hO != 0 {
		dA = dA + hP
		dB = dB + hP
		goto e5
	}
	aP = 1
ai:
	if aP == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	nm = Fn5905(m, l0, l1, d, 0, 1)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	goto b
eR:
	aM = 1
	goto af
eS:
	aM = 0
	goto af
eU:
	aM = 0
	goto af
eV:
	aN = 1
	goto ag
eW:
	aN = 0
	goto ag
eY:
	aN = 0
	goto ag
aY:
	no = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if no == 0 {
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hQ = 8672804
	if dC == hQ {
		goto e7
	}
	if dC == 0 {
		goto e8
	}
	dD = dC
	dE = hQ
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	np = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if hR != np {
		goto fa
	}
	hS = 1
	if hR != 0 {
		dD = dD + hS
		dE = dE + hS
		goto e9
	}
	aQ = 1
aj:
	if aQ == 0 {
		goto aZ
	}
	nq = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(nq)+8))
	hT = 8817704
	if dF == hT {
		goto fb
	}
	if dF == 0 {
		goto fc
	}
	dG = dF
	dH = hT
fd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if hU != nr {
		goto fe
	}
	hV = 1
	if hU != 0 {
		dG = dG + hV
		dH = dH + hV
		goto fd
	}
	aR = 1
ak:
	if aR == 0 {
		goto aZ
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if hW != 0 {
		goto ff
	}
fg:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h1
	m.StepsLeft = b - 1
	nu = Fn5883(m, c+140, h1, d)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	h2 = 8704121
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h3
	m.StepsLeft = b - 1
	Fn5891(m, l0, d, 3036, 2, h3, h2, 0, 9069591, c+48)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if h4 == 0 {
		goto b
	}
	nx = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[nx].(func(*base.Module, int32))(m, h4)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto b
eZ:
	aO = 1
	goto ah
e0:
	aO = 0
	goto ah
e2:
	aO = 0
	goto ah
e3:
	aP = 1
	goto ai
e4:
	aP = 0
	goto ai
e6:
	aP = 0
	goto ai
aZ:
	oI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if oI == 0 {
		goto f
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+8))
	je = 8559945
	if ex == je {
		goto fh
	}
	if ex == 0 {
		goto fi
	}
	ey = ex
	ez = je
fj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if jf != oJ {
		goto fk
	}
	jg = 1
	if jf != 0 {
		ey = ey + jg
		ez = ez + jg
		goto fj
	}
	be = 1
al:
	if be == 0 {
		goto a0
	}
	oK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eA = *(*int32)(unsafe.Add(a, uint32(oK)+8))
	jh = 8817704
	if eA == jh {
		goto fl
	}
	if eA == 0 {
		goto fm
	}
	eB = eA
	eC = jh
fn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if ji != oL {
		goto fo
	}
	jj = 1
	if ji != 0 {
		eB = eB + jj
		eC = eC + jj
		goto fn
	}
	bf = 1
am:
	if bf == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn5911(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto b
e7:
	aQ = 1
	goto aj
e8:
	aQ = 0
	goto aj
fa:
	aQ = 0
	goto aj
fb:
	aR = 1
	goto ak
fc:
	aR = 0
	goto ak
fe:
	aR = 0
	goto ak
fp:
	m.StepsLeft = b - 1
	nz = Fn6035(m, 22)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nB = Fn5894(m, l0, z, nz, c+136)
	a = m.M
	b = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	if nB != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	h5 = 8491487
	if aT == h5 {
		goto fq
	}
	if aT == 0 {
		goto fr
	}
	dL = aT
	dM = h5
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if h6 != nD {
		goto ft
	}
	h7 = 1
	if h6 != 0 {
		dL = dL + h7
		dM = dM + h7
		goto fs
	}
	aU = 1
an:
	if aU != 0 {
		goto fu
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ib = 8737400
	if dN == ib {
		goto fv
	}
	if dN == 0 {
		goto fw
	}
	dO = dN
	dP = ib
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if ic != nN {
		goto fy
	}
	id = 1
	if ic != 0 {
		dO = dO + id
		dP = dP + id
		goto fx
	}
	aW = 1
ao:
	if aW == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	m.StepsLeft = b - 1
	Fn5884(m, c+140, l0, d)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	ie = Fn5092(m, nP, 9007359)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ie
	m.StepsLeft = b - 1
	ig = Fn5092(m, ie, 9071009)
	a = m.M
	b = m.StepsLeft
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ig
	aX = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, 3057, d, aX, ig, 8737400, aX, aX, aX)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if ih == 0 {
		goto a1
	}
	nT = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[nT].(func(*base.Module, int32))(m, ih)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
a1:
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	f = Fn5906(m, l0, aT, nV, d, 1)
	a = m.M
	b = m.StepsLeft
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	nX = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = nX | 1
	ii = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ii == 0 {
		goto fz
	}
	o = ii
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ij = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if ij == 0 {
		goto fB
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	iz = 8817704
	if d5 == iz {
		goto fC
	}
	if d5 == 0 {
		goto fD
	}
	d6 = d5
	d7 = iz
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	if iA != n3 {
		goto fF
	}
	iB = 1
	if iA != 0 {
		d6 = d6 + iB
		d7 = d7 + iB
		goto fE
	}
	a3 = 1
ap:
	if a3 == 0 {
		goto i
	}
fG:
	m.StepsLeft = b - 1
	Fn5898(m, l0, o)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
i:
	iC = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if iC != 0 {
		o = iC
		goto fA
	}
	a4 = f + 24
	d8 = f + 28
	iD = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iD == 0 {
		a6 = a4
		ec = d8
		goto a2
	}
	P = iD
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(P)+36))
	if n5 == 0 {
		goto fI
	}
fJ:
	iH = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if iH != 0 {
		P = iH
		goto fH
	}
	a6 = a4
	ec = d8
a2:
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = iI
	*(*int32)(unsafe.Add(a, uint32(a6))) = iI
	iJ = a6
fK:
	iK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iK == 0 {
		goto a3
	}
	Q = iK
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	if n9 == 0 {
		goto fM
	}
fN:
	iO = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if iO != 0 {
		Q = iO
		goto fL
	}
a3:
	m.StepsLeft = b - 1
	eg = Fn5523(m, d, 8755643)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if eg == 0 {
		goto fO
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	iP = Fn5558(m, oe, eg, -1)
	a = m.M
	b = m.StepsLeft
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[og].(func(*base.Module, int32))(m, eg)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = iP
	iQ = f + 44
	if iP == 0 {
		eh = iQ
		goto a4
	}
	oi = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = oi | 512
	eh = iQ
a4:
	iR = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if iR == 0 {
		goto aq
	}
	H = iR
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if oj == 0 {
		goto fQ
	}
fR:
	iV = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if iV != 0 {
		H = iV
		goto fP
	}
aq:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		goto b
	}
	op = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if op == 0 {
		i = p
		goto ar
	}
	el = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iW = 8584435
	if el == iW {
		goto fS
	}
	if el == 0 {
		goto fT
	}
	em = el
	en = iW
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if iX != oq {
		goto fV
	}
	iY = 1
	if iX != 0 {
		em = em + iY
		en = en + iY
		goto fU
	}
	a9 = 1
as:
	if a9 == 0 {
		i = p
		goto ar
	}
	or = *(*int32)(unsafe.Add(a, uint32(p)+36))
	eo = *(*int32)(unsafe.Add(a, uint32(or)+8))
	iZ = 8817704
	if eo == iZ {
		goto fW
	}
	if eo == 0 {
		goto fX
	}
	ep = eo
	eq = iZ
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	os = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if i0 != os {
		goto fZ
	}
	i1 = 1
	if i0 != 0 {
		ep = ep + i1
		eq = eq + i1
		goto fY
	}
	ba = 1
at:
	if ba == 0 {
		i = p
		goto ar
	}
	m.StepsLeft = b - 1
	ot = Fn5897(m, l0, p, 1)
	a = m.M
	b = m.StepsLeft
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ot
	i2 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if i2 == 0 {
		goto b
	}
	i = i2
ar:
	ov = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ov == 0 {
		bd = i
		goto au
	}
	er = *(*int32)(unsafe.Add(a, uint32(i)+8))
	i3 = 8694944
	if er == i3 {
		goto f0
	}
	if er == 0 {
		goto f1
	}
	es = er
	et = i3
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if i4 != ow {
		goto f3
	}
	i5 = 1
	if i4 != 0 {
		es = es + i5
		et = et + i5
		goto f2
	}
	bb = 1
av:
	if bb == 0 {
		bd = i
		goto au
	}
	ox = *(*int32)(unsafe.Add(a, uint32(i)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(ox)+8))
	i6 = 8817704
	if eu == i6 {
		goto f4
	}
	if eu == 0 {
		goto f5
	}
	ev = eu
	ew = i6
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if i7 != oy {
		goto f7
	}
	i8 = 1
	if i7 != 0 {
		ev = ev + i8
		ew = ew + i8
		goto f6
	}
	bc = 1
aw:
	if bc == 0 {
		bd = i
		goto au
	}
	oz = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if oz != 0 {
		goto f8
	}
	m.StepsLeft = b - 1
	oB = Fn5904(m, l0, l1, i, 0)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = oB
f9:
	i9 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if i9 == 0 {
		goto b
	}
	bd = i9
au:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ja
	m.StepsLeft = b - 1
	oD = Fn5883(m, c+140, ja, d)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	jb = 8994408
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jc
	m.StepsLeft = b - 1
	Fn5891(m, l0, bd, 3033, 2, jc, jb, 0, 9068947, c - -64)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if jd == 0 {
		goto b
	}
	oG = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[oG].(func(*base.Module, int32))(m, jd)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto b
ff:
	z = hW
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ns = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if ns == 0 {
		goto gb
	}
gc:
	h0 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if h0 != 0 {
		z = h0
		goto ga
	}
	goto fg
gb:
	dI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hX = 8704121
	if dI == hX {
		goto gd
	}
	if dI == 0 {
		goto ge
	}
	dJ = dI
	dK = hX
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if hY != nt {
		goto gg
	}
	hZ = 1
	if hY != 0 {
		dJ = dJ + hZ
		dK = dK + hZ
		goto gf
	}
	aS = 1
ax:
	if aS != 0 {
		goto fp
	}
	goto gc
gd:
	aS = 1
	goto ax
ge:
	aS = 0
	goto ax
gg:
	aS = 0
	goto ax
fq:
	aU = 1
	goto an
fr:
	aU = 0
	goto an
ft:
	aU = 0
	goto an
fu:
	m.StepsLeft = b - 1
	nE = Fn6035(m, 22)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	m.StepsLeft = b - 1
	Fn5884(m, c+140, l0, z)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	h8 = Fn5092(m, nH, 9005108)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h8
	m.StepsLeft = b - 1
	h9 = Fn5092(m, h8, 9071009)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = h9
	j1 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = j1
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = j1
	m.StepsLeft = b - 1
	Fn5891(m, l0, z, 3056, 2, aV, aV, aV, h9, c+80)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if ia == 0 {
		goto b
	}
	nL = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[nL].(func(*base.Module, int32))(m, ia)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	goto b
fv:
	aW = 1
	goto ao
fw:
	aW = 0
	goto ao
fy:
	aW = 0
	goto ao
gh:
	m.StepsLeft = b - 1
	n7 = Fn5907(m, l0, l1, P, d8, a4)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	iJ = a4
	goto fK
fz:
	a6 = f + 24
	ec = f + 28
	goto a2
fB:
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ik = 8754368
	if dQ == ik {
		goto gi
	}
	if dQ == 0 {
		goto gj
	}
	dR = dQ
	dS = ik
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if il != nY {
		goto gl
	}
	im = 1
	if il != 0 {
		dR = dR + im
		dS = dS + im
		goto gk
	}
	aY = 1
ay:
	if aY != 0 {
		goto i
	}
	dT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	in = 8449433
	if dT == in {
		goto gm
	}
	if dT == 0 {
		goto gn
	}
	dU = dT
	dV = in
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if io != nZ {
		goto gq
	}
	ip = 1
	if io != 0 {
		dU = dU + ip
		dV = dV + ip
		goto gp
	}
	aZ = 1
az:
	if aZ != 0 {
		goto i
	}
	dW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iq = 8755643
	if dW == iq {
		goto gr
	}
	if dW == 0 {
		goto gs
	}
	dX = dW
	dY = iq
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if ir != n0 {
		goto gu
	}
	is = 1
	if ir != 0 {
		dX = dX + is
		dY = dY + is
		goto gt
	}
	a0 = 1
aA:
	if a0 != 0 {
		goto i
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	it = 8704121
	if dZ == it {
		goto gv
	}
	if dZ == 0 {
		goto gw
	}
	d0 = dZ
	d1 = it
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if iu != n1 {
		goto gy
	}
	iv = 1
	if iu != 0 {
		d0 = d0 + iv
		d1 = d1 + iv
		goto gx
	}
	a1 = 1
aB:
	if a1 != 0 {
		goto i
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	iw = 8694032
	if d2 == iw {
		goto gz
	}
	if d2 == 0 {
		goto gA
	}
	d3 = d2
	d4 = iw
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if ix != n2 {
		goto gC
	}
	iy = 1
	if ix != 0 {
		d3 = d3 + iy
		d4 = d4 + iy
		goto gB
	}
	a2 = 1
aC:
	if a2 == 0 {
		goto fG
	}
	goto i
gi:
	aY = 1
	goto ay
gj:
	aY = 0
	goto ay
gl:
	aY = 0
	goto ay
gm:
	aZ = 1
	goto az
gn:
	aZ = 0
	goto az
gq:
	aZ = 0
	goto az
gr:
	a0 = 1
	goto aA
gs:
	a0 = 0
	goto aA
gu:
	a0 = 0
	goto aA
gv:
	a1 = 1
	goto aB
gw:
	a1 = 0
	goto aB
gy:
	a1 = 0
	goto aB
gz:
	a2 = 1
	goto aC
gA:
	a2 = 0
	goto aC
gC:
	a2 = 0
	goto aC
fC:
	a3 = 1
	goto ap
fD:
	a3 = 0
	goto ap
fF:
	a3 = 0
	goto ap
fI:
	d9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	iE = 8694032
	if d9 == iE {
		goto gD
	}
	if d9 == 0 {
		goto gE
	}
	ea = d9
	eb = iE
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if iF != n6 {
		goto gG
	}
	iG = 1
	if iF != 0 {
		ea = ea + iG
		eb = eb + iG
		goto gF
	}
	a5 = 1
aD:
	if a5 != 0 {
		goto gh
	}
	goto fJ
gD:
	a5 = 1
	goto aD
gE:
	a5 = 0
	goto aD
gG:
	a5 = 0
	goto aD
gH:
	m.StepsLeft = b - 1
	ob = Fn5893(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	goto a3
fM:
	ed = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	iL = 8754368
	if ed == iL {
		goto gI
	}
	if ed == 0 {
		goto gJ
	}
	ee = ed
	ef = iL
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if iM != oa {
		goto gL
	}
	iN = 1
	if iM != 0 {
		ee = ee + iN
		ef = ef + iN
		goto gK
	}
	a7 = 1
aE:
	if a7 != 0 {
		goto gH
	}
	goto fN
gI:
	a7 = 1
	goto aE
gJ:
	a7 = 0
	goto aE
gL:
	a7 = 0
	goto aE
fO:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	eh = f + 44
	goto a4
gM:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(f)+61)))
	if ol&2 != 0 {
		goto gN
	}
	m.StepsLeft = b - 1
	on = Fn5909(m, l0, H)
	a = m.M
	b = m.StepsLeft
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = on
	goto aq
fQ:
	ei = *(*int32)(unsafe.Add(a, uint32(H)+8))
	iS = 8449433
	if ei == iS {
		goto gO
	}
	if ei == 0 {
		goto gP
	}
	ej = ei
	ek = iS
gQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if iT != ok {
		goto gR
	}
	iU = 1
	if iT != 0 {
		ej = ej + iU
		ek = ek + iU
		goto gQ
	}
	a8 = 1
aF:
	if a8 != 0 {
		goto gM
	}
	goto fR
gO:
	a8 = 1
	goto aF
gP:
	a8 = 0
	goto aF
gR:
	a8 = 0
	goto aF
gN:
	m.StepsLeft = b - 1
	Fn5908(m, l0, f, H)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	goto aq
fS:
	a9 = 1
	goto as
fT:
	a9 = 0
	goto as
fV:
	a9 = 0
	goto as
fW:
	ba = 1
	goto at
fX:
	ba = 0
	goto at
fZ:
	ba = 0
	goto at
f0:
	bb = 1
	goto av
f1:
	bb = 0
	goto av
f3:
	bb = 0
	goto av
f4:
	bc = 1
	goto aw
f5:
	bc = 0
	goto aw
f7:
	bc = 0
	goto aw
f8:
	m.StepsLeft = b - 1
	Fn5910(m, l0, 3055, d, i, 8665794, 0)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto f9
a0:
	oN = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if oN == 0 {
		goto f
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jk = 8559888
	if eD == jk {
		goto gS
	}
	if eD == 0 {
		goto gT
	}
	eE = eD
	eF = jk
gU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if jl != oO {
		goto gV
	}
	jm = 1
	if jl != 0 {
		eE = eE + jm
		eF = eF + jm
		goto gU
	}
	bg = 1
aG:
	if bg == 0 {
		goto a5
	}
	oP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eG = *(*int32)(unsafe.Add(a, uint32(oP)+8))
	jn = 8817704
	if eG == jn {
		goto gW
	}
	if eG == 0 {
		goto gX
	}
	eH = eG
	eI = jn
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if jo != oQ {
		goto gZ
	}
	jp = 1
	if jo != 0 {
		eH = eH + jp
		eI = eI + jp
		goto gY
	}
	bh = 1
aH:
	if bh == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	Fn5912(m, l0, l1, d)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	goto b
fh:
	be = 1
	goto al
fi:
	be = 0
	goto al
fk:
	be = 0
	goto al
fl:
	bf = 1
	goto am
fm:
	bf = 0
	goto am
fo:
	bf = 0
	goto am
a5:
	oS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if oS == 0 {
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jq = 8584437
	if eJ == jq {
		goto g0
	}
	if eJ == 0 {
		goto g1
	}
	eK = eJ
	eL = jq
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if jr != oT {
		goto g3
	}
	js = 1
	if jr != 0 {
		eK = eK + js
		eL = eL + js
		goto g2
	}
	bi = 1
aI:
	if bi == 0 {
		goto f
	}
	oU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eM = *(*int32)(unsafe.Add(a, uint32(oU)+8))
	jt = 8817704
	if eM == jt {
		goto g4
	}
	if eM == 0 {
		goto g5
	}
	eN = eM
	eO = jt
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if ju != oV {
		goto g7
	}
	jv = 1
	if ju != 0 {
		eN = eN + jv
		eO = eO + jv
		goto g6
	}
	bj = 1
aJ:
	if bj == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	eP = Fn5523(m, d, 8704121)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if eP != 0 {
		goto g8
	}
g9:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	eQ = 0
	m.StepsLeft = b - 1
	Fn5891(m, l0, d, 1723, 2, eQ, eQ, eQ, 9054078, c+16)
	a = m.M
	b = m.StepsLeft
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	goto b
gS:
	bg = 1
	goto aG
gT:
	bg = 0
	goto aG
gV:
	bg = 0
	goto aG
gW:
	bh = 1
	goto aH
gX:
	bh = 0
	goto aH
gZ:
	bh = 0
	goto aH
g0:
	bi = 1
	goto aI
g1:
	bi = 0
	goto aI
g3:
	bi = 0
	goto aI
g4:
	bj = 1
	goto aJ
g5:
	bj = 0
	goto aJ
g7:
	bj = 0
	goto aJ
ha:
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o3 = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	u = m.T0[o3].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	if u == 0 {
		goto hb
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = jw
	*(*int32)(unsafe.Add(a, uint32(u))) = 18
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+16))
	m.StepsLeft = b - 1
	pc = Fn5913(m, pb+44, 5, u)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	if pc < 0 {
		goto hc
	}
	jx = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if jx == 0 {
		goto a6
	}
	R = jx
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if pl == 0 {
		goto he
	}
hf:
	jB = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if jB != 0 {
		R = jB
		goto hd
	}
a6:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == 0 {
		goto b
	}
	pp = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if pp == 0 {
		bn = q
		goto aK
	}
	eU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jC = 8584435
	if eU == jC {
		goto hg
	}
	if eU == 0 {
		goto hh
	}
	eV = eU
	eW = jC
hi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if jD != pq {
		goto hj
	}
	jE = 1
	if jD != 0 {
		eV = eV + jE
		eW = eW + jE
		goto hi
	}
	bl = 1
aL:
	if bl == 0 {
		bn = q
		goto aK
	}
	pr = *(*int32)(unsafe.Add(a, uint32(q)+36))
	eX = *(*int32)(unsafe.Add(a, uint32(pr)+8))
	jF = 8817704
	if eX == jF {
		goto hk
	}
	if eX == 0 {
		goto hl
	}
	eY = eX
	eZ = jF
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if jG != ps {
		goto hn
	}
	jH = 1
	if jG != 0 {
		eY = eY + jH
		eZ = eZ + jH
		goto hm
	}
	bm = 1
aM:
	if bm == 0 {
		bn = q
		goto aK
	}
	m.StepsLeft = b - 1
	pt = Fn5897(m, l0, q, 1)
	a = m.M
	b = m.StepsLeft
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = pt
	jI = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if jI == 0 {
		goto b
	}
	bn = jI
aK:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = jJ
	m.StepsLeft = b - 1
	pv = Fn5883(m, c+140, jJ, d)
	a = m.M
	b = m.StepsLeft
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	jK = 8994394
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jL
	m.StepsLeft = b - 1
	Fn5891(m, l0, bn, 3033, 2, jL, jK, 0, 9068947, c+32)
	a = m.M
	b = m.StepsLeft
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if jM == 0 {
		goto b
	}
	py = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[py].(func(*base.Module, int32))(m, jM)
	a = m.M
	b = m.StepsLeft
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	goto b
g8:
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	jw = Fn5558(m, oX, eP, -1)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	oZ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[oZ].(func(*base.Module, int32))(m, eP)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	if jw != 0 {
		goto ha
	}
	goto g9
hb:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o5 + 1
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5536(m, o6, o7, o8, 16, 0)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	goto b
hc:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	pe = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pe + 1
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn5536(m, pf, pg, ph, 16, 0)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[pj].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	goto b
ho:
	m.StepsLeft = b - 1
	pn = Fn5893(m, l0, R)
	a = m.M
	b = m.StepsLeft
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	goto a6
he:
	eR = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jy = 8754368
	if eR == jy {
		goto hp
	}
	if eR == 0 {
		goto hq
	}
	eS = eR
	eT = jy
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if jz != pm {
		goto hs
	}
	jA = 1
	if jz != 0 {
		eS = eS + jA
		eT = eT + jA
		goto hr
	}
	bk = 1
aN:
	if bk != 0 {
		goto ho
	}
	goto hf
hp:
	bk = 1
	goto aN
hq:
	bk = 0
	goto aN
hs:
	bk = 0
	goto aN
hg:
	bl = 1
	goto aL
hh:
	bl = 0
	goto aL
hj:
	bl = 0
	goto aL
hk:
	bm = 1
	goto aM
hl:
	bm = 0
	goto aM
hn:
	bm = 0
	goto aM
dp:
	bo = 1
	goto M
dq:
	bo = 0
	goto M
ds:
	bo = 0
	goto M
dt:
	bp = 1
	goto N
du:
	bp = 0
	goto N
dw:
	bp = 0
	goto N
dx:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bq
	S = j
	goto n
}
func Fn5901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, J, K, L, N, r, O, P, w, e, Q, R, S, T, U, V int32
	var s, W, X, x, f, Y, Z, aa, ab, ac, ad, t, ae, af, y, g int32
	var ag, z, h, ah, d, ai, l, aj, ak, n, al, o, am, an, ao, A int32
	var ap, aq, ar, c, as, B, C, D, i, j, E, F, G, p, k, H int32
	var at, u, au, av, aw, ax, ay, q, v, az, aA int32
	if l2 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if I != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if R == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	d = m.T0[ah].(func(*base.Module, int32) int32)(m, 140)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	base.MemoryFill(m, d+4, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	m.StepsLeft = b - 1
	n = m.T0[ak].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if n == 0 {
		goto m
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = n
	if h == A {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ap + 1
n:
	if z != 0 {
		goto o
	}
p:
	c = d
d:
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = c
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	j = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if j == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	E = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if E != 0 {
		i = E
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = c
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = G
	k = *(*int32)(unsafe.Add(a, uint32(p)+92))
	if k == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	H = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if H != 0 {
		p = H
		goto t
	}
u:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = at
	m.StepsLeft = b - 1
	u = Fn5888(m, c, l1, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if u != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
	m.StepsLeft = b - 1
	Fn5866(m, c)
	a = m.M
	b = m.StepsLeft
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = u
b:
	m.StepsLeft = b
	return q
h:
	m.StepsLeft = b
	return 0
c:
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[az].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.StepsLeft = b
	return -1
i:
	m.StepsLeft = b - 1
	J = Fn5078(m, 9034405)
	a = m.M
	b = m.StepsLeft
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	L = Fn5092(m, J, 8802566)
	a = m.M
	b = m.StepsLeft
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	r = Fn5092(m, L, 9071009)
	a = m.M
	b = m.StepsLeft
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch P - 1 {
	case 0:
		goto x
	case 1:
		w = 1818
		goto e
	default:
	}
y:
	if r == 0 {
		q = -1
		goto b
	}
	v = r
	goto c
a:
	m.StepsLeft = b
	return 0
e:
	e = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, w, e, e, r, 8802589, e, e, e)
	a = m.M
	b = m.StepsLeft
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto y
x:
	w = 3069
	goto e
j:
	m.StepsLeft = b - 1
	S = Fn5078(m, 9034405)
	a = m.M
	b = m.StepsLeft
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	U = Fn5092(m, S, 8802525)
	a = m.M
	b = m.StepsLeft
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s = Fn5092(m, U, 9071009)
	a = m.M
	b = m.StepsLeft
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch X - 1 {
	case 0:
		goto z
	case 1:
		x = 1818
		goto f
	default:
	}
A:
	if s == 0 {
		q = -1
		goto b
	}
	v = s
	goto c
f:
	f = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, x, f, f, s, 8802589, f, f, f)
	a = m.M
	b = m.StepsLeft
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto A
z:
	x = 3069
	goto f
k:
	m.StepsLeft = b - 1
	aa = Fn5078(m, 9034405)
	a = m.M
	b = m.StepsLeft
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ac = Fn5092(m, aa, 8530619)
	a = m.M
	b = m.StepsLeft
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	t = Fn5092(m, ac, 9071009)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch af - 1 {
	case 0:
		goto B
	case 1:
		y = 1818
		goto g
	default:
	}
C:
	if t == 0 {
		q = -1
		goto b
	}
	v = t
	goto c
g:
	g = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, y, g, g, t, 8802589, g, g, g)
	a = m.M
	b = m.StepsLeft
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto C
B:
	y = 3069
	goto g
l:
	l = 0
	m.StepsLeft = b - 1
	Fn5536(m, l, l, l, 16, l)
	a = m.M
	b = m.StepsLeft
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = 0
	goto d
m:
	o = 0
	m.StepsLeft = b - 1
	Fn5536(m, o, o, o, 16, o)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = 0
	goto d
o:
	m.StepsLeft = b - 1
	aq = Fn5558(m, h, z, -1)
	a = m.M
	b = m.StepsLeft
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aq
	goto p
q:
	m.StepsLeft = b
	return -1
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	goto w
}
func Fn5902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, g, d, bN, k, bO, ag, bP, ah, ai, bQ, dI, bR, v, aj, bS int32
	var ak, al, bT, dJ, bU, w, am, bV, an, ao, bW, dK, bX, x, dL, bY int32
	var bZ, p, dM, ap, b0, aq, ar, b1, dN, b2, y, b3, dO, dP, b4, q int32
	var dQ, as, b5, at, au, b6, dR, b7, z, b8, b9, dS, dT, ca, cb, dU int32
	var cc, dV, dW, dX, dY, dZ, d0, d1, av, d2, cd, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, A, eb, ec, ed, ee, aw, ef, ce, eg, cf, r, eh, ei int32
	var ej, ek, i, el, em, en, ax, ay, az, cg, eo, ch, s, aA, ep, aB int32
	var eq, ci, er, l, B, es, cj, et, f, eu, ev, ew, ck, ex, cl, ey int32
	var aC, C, ez, cm, eA, eB, eC, eD, cn, eE, co, eF, aD, D, eG, cp int32
	var eH, eI, n, E, F, eJ, aE, aF, cq, eK, cr, t, cs, eL, eM, eN int32
	var eO, u, o, aG, eP, eQ, ct, eR, eS, eT, eU, eV, j, h, c, eW int32
	var aH, cu, aI, aJ, cv, eX, cw, G, eY, aK, cx, aL, aM, cy, eZ, cz int32
	var H, e0, aN, cA, aO, aP, cB, e1, cC, I, e2, aQ, cD, aR, aS, cE int32
	var e3, cF, J, e4, aT, cG, aU, aV, cH, e5, cI, K, e6, aW, cJ, aX int32
	var aY, cK, e7, cL, L, e8, aZ, cM, a0, a1, cN, e9, cO, N, fa, a2 int32
	var cP, a3, a4, cQ, fb, cR, O, fc, a5, cS, a6, a7, cT, fd, cU, P int32
	var fe, a8, cV, a9, ba, cW, ff, cX, Q, fg, bb, cY, bc, bd, cZ, fh int32
	var c0, R, fi, be, c1, bf, bg, c2, fj, c3, S, fk, bh, c4, bi, bj int32
	var c5, fl, c6, T, fm, bk, c7, bl, bm, c8, fn, c9, U, fo, fp, fq int32
	var bn, da, bo, bp, db, fr, dc, V, fs, bq, dd, br, bs, de, ft, df int32
	var W, fu, fv, fw, bt, dg, bu, bv, dh, fx, di, X, fy, bw, dj, bx int32
	var by, dk, fz, dl, Y, fA, fB, bz, dm, bA, bB, dn, fC, do, Z, fD int32
	var bC, dp, bD, bE, dq, fE, dr, aa, fF, ds, dt, fG, bF, du, bG, bH int32
	var dv, fH, dw, ab, fI, bI, dx, bJ, bK, dy, fJ, dz, ac, dA, ad, dB int32
	var fK, fL, dC, dD, bL, fM, dE, fN, fO, ae, fP, fQ, dF, dG, bM, fR int32
	var dH, fS, fT, e int32
	_, _, _, _, _, _, _, _ = dO, dS, eR, eT, fo, fu, fK, fP
	af = 0
	g = m.G0
	d = g + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = af
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if bN == af {
		goto j
	}
	k = bN
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if bO == 0 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	bV = 8817704
	if am == bV {
		goto X
	}
	if am == 0 {
		goto Y
	}
	an = am
	ao = bV
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bW != dK {
		goto aa
	}
	bX = 1
	if bW != 0 {
		an = an + bX
		ao = ao + bX
		goto Z
	}
	x = 1
k:
	if x == 0 {
		goto l
	}
ab:
	m.StepsLeft = b - 1
	Fn5898(m, l0, k)
	a = m.M
	b = m.StepsLeft
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
l:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bY != 0 {
		k = bY
		goto V
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if bZ == 0 {
		goto j
	}
	p = bZ
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if dM == 0 {
		goto ad
	}
ae:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if b3 != 0 {
		p = b3
		goto ac
	}
af:
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if b4 == 0 {
		goto j
	}
	q = b4
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if dQ == 0 {
		goto ah
	}
ai:
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if b8 != 0 {
		q = b8
		goto ag
	}
j:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = b9
	m.StepsLeft = b - 1
	dS = Fn5883(m, g+-4, b9, l2)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ca = 8589557
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cb
	m.StepsLeft = b - 1
	Fn5891(m, l0, l2, 3036, 2, cb, ca, 0, 9069591, g+-32)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cc == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[dV].(func(*base.Module, int32))(m, cc)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
e:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ci != 0 {
		e = ci
		goto b
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)+56))
	l = er
aj:
	B = 0
	es = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	cj = Fn5887(m, l0, l3, l, B, B, B, l2, es, B, g+-12)
	a = m.M
	b = m.StepsLeft
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if cj != 0 {
		e = cj
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if f != 0 {
		goto ak
	}
al:
	if l3 == 2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	m.StepsLeft = b - 1
	Fn5884(m, g+-4, l0, l2)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	cn = Fn5092(m, eD, 8578233)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cn
	m.StepsLeft = b - 1
	co = Fn5092(m, cn, 9071009)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = co
	aD = 3081
	D = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, aD, l2, D, co, l, D, D, D)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cp == 0 {
		u = aD
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[eH].(func(*base.Module, int32))(m, cp)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	u = aD
m:
	if f == 0 {
		j = u
		goto f
	}
	o = u
	aG = 1
O:
	eP = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if eP != 0 {
		j = o
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eQ == 0 {
		j = o
		goto f
	}
	if aG == 0 {
		goto an
	}
ao:
	m.StepsLeft = b - 1
	eR = Fn5901(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	j = o
f:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l3 == 3 {
		goto ap
	}
	if h == 0 {
		e = j
		goto b
	}
	fG = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if fG == 0 {
		ad = h
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	du = 8584435
	if bF == du {
		goto aq
	}
	if bF == 0 {
		goto ar
	}
	bG = bF
	bH = du
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dv != fH {
		goto at
	}
	dw = 1
	if dv != 0 {
		bG = bG + dw
		bH = bH + dw
		goto as
	}
	ab = 1
o:
	if ab == 0 {
		ad = h
		goto n
	}
	fI = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	dx = 8817704
	if bI == dx {
		goto au
	}
	if bI == 0 {
		goto av
	}
	bJ = bI
	bK = dx
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if dy != fJ {
		goto ax
	}
	dz = 1
	if dy != 0 {
		bJ = bJ + dz
		bK = bK + dz
		goto aw
	}
	ac = 1
p:
	if ac == 0 {
		ad = h
		goto n
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if dA == 0 {
		e = j
		goto b
	}
	ad = dA
n:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = dB
	m.StepsLeft = b - 1
	fK = Fn5883(m, g+-4, dB, l2)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dC = 8994394
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dD
	bL = 3033
	m.StepsLeft = b - 1
	Fn5891(m, l0, ad, bL, 2, dD, dC, 0, 9068947, g+-48)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if dE == 0 {
		e = bL
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[fN].(func(*base.Module, int32))(m, dE)
	a = m.M
	b = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	e = bL
b:
	m.G0 = d - -64
	m.StepsLeft = b
	return e
ay:
	m.StepsLeft = b - 1
	dX = Fn6035(m, 29)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dZ = Fn5894(m, l0, q, dX, g+-8)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	m.StepsLeft = b - 1
	av = Fn5509(m, d1, l2)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if av == 0 {
		goto az
	}
	m.StepsLeft = b - 1
	d7 = Fn5222(m, cd, av)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[d9].(func(*base.Module, int32))(m, av)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	A = d7
aA:
	if A == 0 {
		goto aB
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	i = Fn5558(m, ek, A, -1)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = i
	em = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[em].(func(*base.Module, int32))(m, A)
	a = m.M
	b = m.StepsLeft
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if i == ax {
		goto aC
	}
	if i == 0 {
		goto aD
	}
	if ax == 0 {
		goto aE
	}
	ay = i
	az = ax
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if cg != eo {
		goto aG
	}
	ch = 1
	if cg != 0 {
		ay = ay + ch
		az = az + ch
		goto aF
	}
	s = 1
g:
	if s == 0 {
		l = i
		goto aj
	}
	if l3 == 3 {
		goto aH
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn5900(m, l0, 3050, aB, l2, 8978559, i, aB, aB)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto e
W:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bP = 8754368
	if ag == bP {
		goto aI
	}
	if ag == 0 {
		goto aJ
	}
	ah = ag
	ai = bP
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bQ != dI {
		goto aL
	}
	bR = 1
	if bQ != 0 {
		ah = ah + bR
		ai = ai + bR
		goto aK
	}
	v = 1
q:
	if v != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bS = 8589557
	if aj == bS {
		goto aM
	}
	if aj == 0 {
		goto aN
	}
	ak = aj
	al = bS
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bT != dJ {
		goto aP
	}
	bU = 1
	if bT != 0 {
		ak = ak + bU
		al = al + bU
		goto aO
	}
	w = 1
r:
	if w == 0 {
		goto ab
	}
	goto l
aI:
	v = 1
	goto q
aJ:
	v = 0
	goto q
aL:
	v = 0
	goto q
aM:
	w = 1
	goto r
aN:
	w = 0
	goto r
aP:
	w = 0
	goto r
X:
	x = 1
	goto k
Y:
	x = 0
	goto k
aa:
	x = 0
	goto k
a:
	m.StepsLeft = b
	return 0
aQ:
	m.StepsLeft = b - 1
	dO = Fn5893(m, l0, p)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto af
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b0 = 8754368
	if ap == b0 {
		goto aR
	}
	if ap == 0 {
		goto aS
	}
	aq = ap
	ar = b0
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if b1 != dN {
		goto aU
	}
	b2 = 1
	if b1 != 0 {
		aq = aq + b2
		ar = ar + b2
		goto aT
	}
	y = 1
s:
	if y != 0 {
		goto aQ
	}
	goto ae
aR:
	y = 1
	goto s
aS:
	y = 0
	goto s
aU:
	y = 0
	goto s
ah:
	as = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b5 = 8589557
	if as == b5 {
		goto aV
	}
	if as == 0 {
		goto aW
	}
	at = as
	au = b5
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if b6 != dR {
		goto aY
	}
	b7 = 1
	if b6 != 0 {
		at = at + b7
		au = au + b7
		goto aX
	}
	z = 1
t:
	if z != 0 {
		goto ay
	}
	goto ai
aV:
	z = 1
	goto t
aW:
	z = 0
	goto t
aY:
	z = 0
	goto t
az:
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	m.StepsLeft = b - 1
	d5 = Fn5222(m, cd, d4)
	a = m.M
	b = m.StepsLeft
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	A = d5
	goto aA
aB:
	m.StepsLeft = b - 1
	eb = Fn5078(m, 9034405)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ed = Fn5092(m, eb, 8589525)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aw = Fn5092(m, ed, 9071009)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ce = -1
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch eg - 1 {
	case 0:
		goto aZ
	case 1:
		cf = 1818
		goto P
	default:
	}
a0:
	if aw == 0 {
		e = ce
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	e = ce
	goto b
P:
	r = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, cf, r, r, aw, 8697807, r, r, r)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto a0
aZ:
	cf = 3069
	goto P
aC:
	s = 1
	goto g
aD:
	s = 0
	goto g
aE:
	s = 0
	goto g
aG:
	s = 0
	goto g
aH:
	aA = 0
	m.StepsLeft = b - 1
	Fn5900(m, l0, 3081, aA, l2, 8978510, i, aA, aA)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto e
a1:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E != 0 {
		goto a2
	}
	if n == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	cs = 0
	o = cs
	aG = cs
	goto O
ak:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eu != 0 {
		goto a1
	}
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	m.StepsLeft = b - 1
	Fn5884(m, g+-4, l0, l2)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	ck = Fn5092(m, ew, 8590538)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ck
	m.StepsLeft = b - 1
	cl = Fn5092(m, ck, 9071009)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = cl
	aC = 3050
	C = 0
	m.StepsLeft = b - 1
	Fn5875(m, l0, 2, aC, l2, C, cl, l, C, C, C)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cm == 0 {
		u = aC
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[eA].(func(*base.Module, int32))(m, cm)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	u = aC
	goto m
Q:
	o = 0
	aG = 1
	goto O
R:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = eO
	goto b
a3:
	eL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn5900(m, l0, 3050, 0, l2, 8817405, eL, l, eM)
	a = m.M
	b = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto R
a2:
	if n == 0 {
		goto a4
	}
	if E == n {
		goto a5
	}
	if E == 0 {
		goto a6
	}
	if n == 0 {
		goto a7
	}
	aE = E
	aF = n
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cq != eK {
		goto a9
	}
	cr = 1
	if cq != 0 {
		aE = aE + cr
		aF = aF + cr
		goto a8
	}
	t = 1
h:
	if t == 0 {
		goto a3
	}
	goto Q
a4:
	F = 0
	m.StepsLeft = b - 1
	Fn5874(m, l0, 3050, l2, F, 8739349, l, F, F, F)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto R
a5:
	t = 1
	goto h
a6:
	t = 0
	goto h
a7:
	t = 0
	goto h
a9:
	t = 0
	goto h
ba:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = ct | 512
	m.StepsLeft = b - 1
	eT = Fn5901(m, l0, l1, f)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = eV ^ 512
	j = o
	goto f
an:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ct&512 == 0 {
		goto ba
	}
	goto ao
d:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ae
	m.StepsLeft = b - 1
	fP = Fn5883(m, g+-4, ae, l2)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	dF = 8981217
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	bM = 3033
	m.StepsLeft = b - 1
	Fn5891(m, l0, c, bM, 2, dG, dF, 0, 9068947, d)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if dH == 0 {
		e = bM
		goto b
	}
	fS = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[fS].(func(*base.Module, int32))(m, dH)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	e = bM
	goto b
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	if h != 0 {
		goto bb
	}
bc:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dt
	e = j
	goto b
bb:
	c = h
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eW == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = 8584435
	if aH == cu {
		goto be
	}
	if aH == 0 {
		goto bf
	}
	aI = aH
	aJ = cu
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cv != eX {
		goto bh
	}
	cw = 1
	if cv != 0 {
		aI = aI + cw
		aJ = aJ + cw
		goto bg
	}
	G = 1
u:
	if G != 0 {
		goto bi
	}
bj:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e0 == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = 8694944
	if aN == cA {
		goto bk
	}
	if aN == 0 {
		goto bl
	}
	aO = aN
	aP = cA
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if cB != e1 {
		goto bn
	}
	cC = 1
	if cB != 0 {
		aO = aO + cC
		aP = aP + cC
		goto bm
	}
	I = 1
v:
	if I != 0 {
		goto bo
	}
bp:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e4 == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cG = 8694045
	if aT == cG {
		goto bq
	}
	if aT == 0 {
		goto br
	}
	aU = aT
	aV = cG
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if cH != e5 {
		goto bt
	}
	cI = 1
	if cH != 0 {
		aU = aU + cI
		aV = aV + cI
		goto bs
	}
	K = 1
w:
	if K != 0 {
		goto bu
	}
bv:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if e8 == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cM = 8559888
	if aZ == cM {
		goto bw
	}
	if aZ == 0 {
		goto bx
	}
	a0 = aZ
	a1 = cM
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cN != e9 {
		goto bz
	}
	cO = 1
	if cN != 0 {
		a0 = a0 + cO
		a1 = a1 + cO
		goto by
	}
	N = 1
x:
	if N != 0 {
		goto bA
	}
bB:
	fc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fc == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cS = 8559945
	if a5 == cS {
		goto bC
	}
	if a5 == 0 {
		goto bD
	}
	a6 = a5
	a7 = cS
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cT != fd {
		goto bF
	}
	cU = 1
	if cT != 0 {
		a6 = a6 + cU
		a7 = a7 + cU
		goto bE
	}
	P = 1
y:
	if P == 0 {
		goto d
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	cV = 8817704
	if a8 == cV {
		goto bG
	}
	if a8 == 0 {
		goto bH
	}
	a9 = a8
	ba = cV
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cW != ff {
		goto bJ
	}
	cX = 1
	if cW != 0 {
		a9 = a9 + cX
		ba = ba + cX
		goto bI
	}
	Q = 1
z:
	if Q == 0 {
		goto d
	}
i:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fg == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = 8584435
	if bb == cY {
		goto bK
	}
	if bb == 0 {
		goto bL
	}
	bc = bb
	bd = cY
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cZ != fh {
		goto bN
	}
	c0 = 1
	if cZ != 0 {
		bc = bc + c0
		bd = bd + c0
		goto bM
	}
	R = 1
A:
	if R != 0 {
		goto bO
	}
bP:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fk == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = 8694944
	if bh == c4 {
		goto bQ
	}
	if bh == 0 {
		goto bR
	}
	bi = bh
	bj = c4
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if c5 != fl {
		goto bT
	}
	c6 = 1
	if c5 != 0 {
		bi = bi + c6
		bj = bj + c6
		goto bS
	}
	T = 1
B:
	if T == 0 {
		goto S
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	c7 = 8817704
	if bk == c7 {
		goto bU
	}
	if bk == 0 {
		goto bV
	}
	bl = bk
	bm = c7
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if c8 != fn {
		goto bX
	}
	c9 = 1
	if c8 != 0 {
		bl = bl + c9
		bm = bm + c9
		goto bW
	}
	U = 1
C:
	if U == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	fo = Fn5904(m, l0, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
c:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ds != 0 {
		c = ds
		goto bd
	}
	goto bc
be:
	G = 1
	goto u
bf:
	G = 0
	goto u
bh:
	G = 0
	goto u
bi:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(eY)+8))
	cx = 8817704
	if aK == cx {
		goto bY
	}
	if aK == 0 {
		goto bZ
	}
	aL = aK
	aM = cx
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cy != eZ {
		goto b1
	}
	cz = 1
	if cy != 0 {
		aL = aL + cz
		aM = aM + cz
		goto b0
	}
	H = 1
D:
	if H != 0 {
		goto i
	}
	goto bj
bY:
	H = 1
	goto D
bZ:
	H = 0
	goto D
b1:
	H = 0
	goto D
bk:
	I = 1
	goto v
bl:
	I = 0
	goto v
bn:
	I = 0
	goto v
bo:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(e2)+8))
	cD = 8817704
	if aQ == cD {
		goto b2
	}
	if aQ == 0 {
		goto b3
	}
	aR = aQ
	aS = cD
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cE != e3 {
		goto b5
	}
	cF = 1
	if cE != 0 {
		aR = aR + cF
		aS = aS + cF
		goto b4
	}
	J = 1
E:
	if J != 0 {
		goto i
	}
	goto bp
b2:
	J = 1
	goto E
b3:
	J = 0
	goto E
b5:
	J = 0
	goto E
bq:
	K = 1
	goto w
br:
	K = 0
	goto w
bt:
	K = 0
	goto w
bu:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	cJ = 8817704
	if aW == cJ {
		goto b6
	}
	if aW == 0 {
		goto b7
	}
	aX = aW
	aY = cJ
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cK != e7 {
		goto b9
	}
	cL = 1
	if cK != 0 {
		aX = aX + cL
		aY = aY + cL
		goto b8
	}
	L = 1
F:
	if L != 0 {
		goto i
	}
	goto bv
b6:
	L = 1
	goto F
b7:
	L = 0
	goto F
b9:
	L = 0
	goto F
bw:
	N = 1
	goto x
bx:
	N = 0
	goto x
bz:
	N = 0
	goto x
bA:
	fa = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(fa)+8))
	cP = 8817704
	if a2 == cP {
		goto ca
	}
	if a2 == 0 {
		goto cb
	}
	a3 = a2
	a4 = cP
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cQ != fb {
		goto cd
	}
	cR = 1
	if cQ != 0 {
		a3 = a3 + cR
		a4 = a4 + cR
		goto cc
	}
	O = 1
G:
	if O != 0 {
		goto i
	}
	goto bB
ca:
	O = 1
	goto G
cb:
	O = 0
	goto G
cd:
	O = 0
	goto G
bC:
	P = 1
	goto y
bD:
	P = 0
	goto y
bF:
	P = 0
	goto y
bG:
	Q = 1
	goto z
bH:
	Q = 0
	goto z
bJ:
	Q = 0
	goto z
bK:
	R = 1
	goto A
bL:
	R = 0
	goto A
bN:
	R = 0
	goto A
bO:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	be = *(*int32)(unsafe.Add(a, uint32(fi)+8))
	c1 = 8817704
	if be == c1 {
		goto ce
	}
	if be == 0 {
		goto cf
	}
	bf = be
	bg = c1
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if c2 != fj {
		goto ch
	}
	c3 = 1
	if c2 != 0 {
		bf = bf + c3
		bg = bg + c3
		goto cg
	}
	S = 1
H:
	if S != 0 {
		goto c
	}
	goto bP
ce:
	S = 1
	goto H
cf:
	S = 0
	goto H
ch:
	S = 0
	goto H
S:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fq == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	da = 8694045
	if bn == da {
		goto ci
	}
	if bn == 0 {
		goto cj
	}
	bo = bn
	bp = da
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if db != fr {
		goto cl
	}
	dc = 1
	if db != 0 {
		bo = bo + dc
		bp = bp + dc
		goto ck
	}
	V = 1
I:
	if V == 0 {
		goto T
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(fs)+8))
	dd = 8817704
	if bq == dd {
		goto cm
	}
	if bq == 0 {
		goto cn
	}
	br = bq
	bs = dd
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if de != ft {
		goto cp
	}
	df = 1
	if de != 0 {
		br = br + df
		bs = bs + df
		goto co
	}
	W = 1
J:
	if W == 0 {
		goto T
	}
	m.StepsLeft = b - 1
	fu = Fn5903(m, l0, l1, c, 1)
	a = m.M
	b = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto c
bQ:
	T = 1
	goto B
bR:
	T = 0
	goto B
bT:
	T = 0
	goto B
bU:
	U = 1
	goto C
bV:
	U = 0
	goto C
bX:
	U = 0
	goto C
T:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fw == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dg = 8559888
	if bt == dg {
		goto cq
	}
	if bt == 0 {
		goto cr
	}
	bu = bt
	bv = dg
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dh != fx {
		goto ct
	}
	di = 1
	if dh != 0 {
		bu = bu + di
		bv = bv + di
		goto cs
	}
	X = 1
K:
	if X == 0 {
		goto U
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(fy)+8))
	dj = 8817704
	if bw == dj {
		goto cu
	}
	if bw == 0 {
		goto cv
	}
	bx = bw
	by = dj
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dk != fz {
		goto cx
	}
	dl = 1
	if dk != 0 {
		bx = bx + dl
		by = by + dl
		goto cw
	}
	Y = 1
L:
	if Y == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn5912(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto c
ci:
	V = 1
	goto I
cj:
	V = 0
	goto I
cl:
	V = 0
	goto I
cm:
	W = 1
	goto J
cn:
	W = 0
	goto J
cp:
	W = 0
	goto J
U:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fB == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = 8559945
	if bz == dm {
		goto cy
	}
	if bz == 0 {
		goto cz
	}
	bA = bz
	bB = dm
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if dn != fC {
		goto cB
	}
	do = 1
	if dn != 0 {
		bA = bA + do
		bB = bB + do
		goto cA
	}
	Z = 1
M:
	if Z == 0 {
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	dp = 8817704
	if bC == dp {
		goto cC
	}
	if bC == 0 {
		goto cD
	}
	bD = bC
	bE = dp
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if dq != fE {
		goto cF
	}
	dr = 1
	if dq != 0 {
		bD = bD + dr
		bE = bE + dr
		goto cE
	}
	aa = 1
N:
	if aa == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn5911(m, l0, l1, c)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto c
cq:
	X = 1
	goto K
cr:
	X = 0
	goto K
ct:
	X = 0
	goto K
cu:
	Y = 1
	goto L
cv:
	Y = 0
	goto L
cx:
	Y = 0
	goto L
cy:
	Z = 1
	goto M
cz:
	Z = 0
	goto M
cB:
	Z = 0
	goto M
cC:
	aa = 1
	goto N
cD:
	aa = 0
	goto N
cF:
	aa = 0
	goto N
aq:
	ab = 1
	goto o
ar:
	ab = 0
	goto o
at:
	ab = 0
	goto o
au:
	ac = 1
	goto p
av:
	ac = 0
	goto p
ax:
	ac = 0
	goto p
}
func Fn12784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c6, h, e, c7, c8, c9, bo, da, bp, db, dc, bq, br, dd, ah int32
	var bs, ai, aj, de, df, dg, bt, dh, bu, di, dj, dk, dl, dm, dn, do int32
	var dp, bv, bw, ak, bx, by, dq, bz, bA, dr, c, ds, dt, du, al, bB int32
	var bC, C, D, dv, bD, dw, dx, am, an, ao, bE, dy, dz, bF, bG, L int32
	var bH, bI, dA, dB, dC, z, bJ, dD, bK, dE, bL, dF, ap, bM, bN, dG int32
	var g, dH, dI, dJ, dK, aq, bO, dL, dM, bP, dN, dO, bQ, dP, bR, ar int32
	var dQ, dR, dS, bS, bT, bU, bV, bW, as, bX, dT, dU, dV, dW, at, bY int32
	var dX, dY, dZ, d0, d1, d, q, au, av, aw, ax, ay, az, aA, x, y int32
	var d2, r, s, d3, d4, j, aB, bZ, b0, N, aC, aD, aE, O, P, d5 int32
	var Q, R, d6, d7, aF, aG, aH, aI, aJ, aK, aL, aM, aN, n, o, d8 int32
	var k, l, d9, ea, aO, eb, ec, ed, ee, ef, eg, b1, eh, ei, ej, ek int32
	var el, em, en, eo, b2, t, b3, A, ep, eq, er, es, et, eu, ev, S int32
	var ew, ex, b4, ey, ez, eA, eB, eC, i, T, aP, b5, aQ, b6, b7, b8 int32
	var b9, aR, ca, eD, eE, cb, cc, cd, ce, cf, cg, ch, U, eF, eG, aS int32
	var aT, aU, ci, eH, eI, cj, ck, aV, eJ, cl, aW, eK, eL, cm, eM, E int32
	var aX, eN, eO, eP, eQ, V, cn, W, eR, eS, eT, eU, eV, eW, eX, eY int32
	var X, co, eZ, cp, e0, e1, e2, Y, cq, cr, e3, e4, e5, e6, e7, Z int32
	var cs, aY, e8, ct, e9, cu, fa, fb, cv, fc, fd, cw, aa, fe, ff, fg int32
	var fh, fi, fj, fk, cx, cy, fl, fm, fn, fo, fp, f, aZ, u, cz, fq int32
	var fr, fs, ft, cA, fu, fv, a0, fw, a1, fx, fy, fz, ab, fA, cB, a2 int32
	var fB, cC, cD, p, cE, fC, fD, a3, cF, v, a4, F, fE, a5, fF, a6 int32
	var cG, a7, a8, a9, cH, fG, fH, cI, w, cJ, G, fI, fJ, fK, fL, fM int32
	var fN, fO, ba, bb, bc, cK, fP, fQ, cL, H, bd, fR, cM, cN, fS, fT int32
	var fU, fV, fW, fX, fY, cO, cP, be, cQ, bf, cR, bg, ac, bh, cS, bi int32
	var cT, B, cU, fZ, f0, f1, bj, cV, cW, f2, f3, f4, cX, f5, ad, f6 int32
	var cY, f7, f8, f9, ae, bk, ga, gb, gc, gd, cZ, ge, c0, bl, gf, gg int32
	var gh, af, gi, c1, gj, gk, gl, ag, bm, gm, gn, gp, gq, c2, gr, gs int32
	var gt, gu, gv, c3, I, gw, bn, gx, gy, c4, gz, J, gA int32
	var c5 int64
	_, _, _, _, _, _, _, _ = dA, ep, eO, e0, fa, fq, fx, gx
	K = 0
	c6 = m.G0
	h = c6 - 80
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if c7 != 0 {
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+201)))
	if c8 != 0 {
		goto s
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+77)))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(da)
	bp = l0 + 4
	db = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+78)))
	if dc&1 == 0 {
		goto I
	}
J:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 2 <= ah {
		goto K
	}
L:
	if db&1 == 0 {
		goto M
	}
N:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+91)))
	if dj == 0 {
		goto s
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = dk | 16
s:
	if l3 != 0 {
		goto O
	}
P:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if do&1 != 0 {
		goto Q
	}
	bA = l1 + 52
R:
	dr = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.StepsLeft = b - 1
	c = Fn12412(m, l0, l2, dn, dr)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if l3 == 0 {
		goto S
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	du = dt - 1
	*(*uint8)(unsafe.Add(a, uint32(e)+87)) = uint8(du)
	if c != 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if 0 < bB {
		goto T
	}
U:
	m.StepsLeft = b - 1
	Fn12844(m, l0)
	a = m.M
	b = m.StepsLeft
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
b:
	m.StepsLeft = b - 1
	Fn12667(m, e, l1)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	m.G0 = h + 80
	m.StepsLeft = b
	return
t:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bL == 0 {
		goto V
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = dF + 12
	bM = -1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = bM + 1
	dG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bL != dG {
		ap = ap + 16
		bM = bN
		goto W
	}
	g = bN
X:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if dH == 1 {
		goto Y
	}
Z:
	dK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(dK+g<<4)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	dL = *(*int32)(unsafe.Add(a, uint32(bO)+372))
	if dL == 0 {
		goto u
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+201)))
	if dM != 0 {
		goto u
	}
	if g == 1 {
		goto aa
	}
	bP = 8542602
ab:
	m.StepsLeft = b - 1
	dN = Fn12837(m, l0, 9, bP, 0, aq)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto b
	}
u:
	if l2 != 0 {
		goto ac
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if dP == 1 {
		goto ad
	}
	if g == 1 {
		goto ae
	}
	bS = 11
af:
	bT = K
	bU = bS
ag:
	bV = bT
	bW = bU
ah:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	dT = *(*int32)(unsafe.Add(a, uint32(bX)+372))
	if dT == 0 {
		d = as
		goto k
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+201)))
	if dU != 0 {
		d = as
		goto k
	}
	m.StepsLeft = b - 1
	dV = Fn12837(m, l0, bW, as, bV, aq)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	dX = *(*int32)(unsafe.Add(a, uint32(bY)+372))
	if dX == 0 {
		d = at
		goto k
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+201)))
	if dY != 0 {
		d = at
		goto k
	}
	m.StepsLeft = b - 1
	dZ = Fn12837(m, l0, 9, at, 0, aq)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	d = d1
k:
	if d == 0 {
		goto v
	}
	q = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au == q {
		goto ai
	}
	if au&223 != 83 {
		goto aj
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if av == 0 {
		goto ak
	}
	if av&223 != 81 {
		goto al
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aw == 0 {
		goto am
	}
	if aw&223 != 76 {
		goto an
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ax == 0 {
		goto ao
	}
	if ax&223 != 73 {
		goto ap
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ay == 0 {
		goto aq
	}
	if ay&223 != 84 {
		goto ar
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if az == 0 {
		goto as
	}
	if az&223 != 69 {
		goto at
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if aA == 0 {
		goto au
	}
	if aA == 95 {
		goto av
	}
	x = 8820023
	y = aA + 11112448
g:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	r = d2
	s = x
e:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[2]))))
	if r != d4 {
		goto v
	}
av:
	j = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if aB == j {
		goto aw
	}
	bZ = aB + 11112448
	b0 = aB & 223
	if b0 != 83 {
		goto ax
	}
	N = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aC == N {
		goto ay
	}
	if aC&223 != 84 {
		goto az
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aD == 0 {
		goto aA
	}
	if aD&223 != 65 {
		goto aB
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aE == 0 {
		goto aC
	}
	if aE&223 == 84 {
		goto i
	}
	O = aE + 11112448
	P = 8464508
n:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	Q = d5
	R = P
o:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[2]))))
	if Q == d7 {
		goto i
	}
	if b0 != 80 {
		n = bZ
		o = 8483663
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aF == 0 {
		goto aD
	}
	if aF&223 != 65 {
		goto aE
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aG == 0 {
		goto aF
	}
	if aG&223 != 82 {
		goto aG
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if aH == 0 {
		goto aH
	}
	if aH&223 != 65 {
		goto aI
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if aI == 0 {
		goto aJ
	}
	if aI&223 != 77 {
		goto aK
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aJ == 0 {
		goto aL
	}
	if aJ&223 != 69 {
		goto aM
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if aK == 0 {
		goto aN
	}
	if aK&223 != 84 {
		goto aO
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if aL == 0 {
		goto aP
	}
	if aL&223 != 69 {
		goto aQ
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if aM == 0 {
		goto aR
	}
	if aM&223 != 82 {
		goto aS
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aN == 0 {
		goto aT
	}
	if aN&223 == 83 {
		goto i
	}
	n = aN + 11112448
	o = 8483672
d:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	k = o
	l = d8
c:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+uint32(_consts[2]))))
	if l != ea {
		goto l
	}
i:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if l2 != 0 {
		goto aU
	}
	if b1 != 2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8518309, h)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bK
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dE + 1
	goto b
I:
	bq = 0
	m.StepsLeft = b - 1
	br = Fn12423(m, e, bq, bp, bq)
	a = m.M
	b = m.StepsLeft
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if br != 0 {
		bK = br
		goto x
	}
	goto J
a:
	m.StepsLeft = b
	return
K:
	bs = 4
	ai = ah<<(uint(bs)%32) - bs
	aj = ah + 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(e)+16))
	df = *(*int32)(unsafe.Add(a, uint32(de+ai)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df)+78)))
	if dg&1 == 0 {
		goto aW
	}
aX:
	bu = aj - 1
	if 2 < uint32(bu) {
		ai = ai - 16
		aj = bu
		goto aV
	}
	goto L
aW:
	m.StepsLeft = b - 1
	bt = Fn12423(m, e, aj-2, bp, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if bt != 0 {
		bK = bt
		goto x
	}
	goto aX
M:
	di = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = di & -2
	goto N
O:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	dm = dl + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+87)) = uint8(dm)
	goto P
Q:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(dp)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if bw == 0 {
		goto aY
	}
	ak = bv + 12
	bx = -1
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = bx + 1
	dq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bw != dq {
		ak = ak + 16
		bx = by
		goto aZ
	}
	bz = by
a0:
	bA = bv + bz<<4
	goto R
aY:
	bz = -32768
	goto a0
S:
	if c == 0 {
		goto b
	}
	goto t
T:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	C = 0
	D = bB
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)+16))
	bD = dv + C<<4
	dw = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if dw == 0 {
		z = D
		goto j
	}
	if bC == 0 {
		goto y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bD)))
	am = dx
	an = bC
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ao == bE {
		goto a3
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[2]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[2]))))
	if dy != dz {
		z = D
		goto j
	}
a4:
	bF = 1
	am = am + bF
	an = an + bF
	goto a2
j:
	bJ = C + 1
	if bJ < z {
		C = bJ
		D = z
		goto a1
	}
	goto U
y:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if bG != 0 {
		goto a5
	}
	L = l0
a6:
	bH = *(*int32)(unsafe.Add(a, uint32(L)+92))
	bI = int32(1) << (uint(C) % 32)
	if bH&bI != 0 {
		z = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(L)+92)) = int32(int64(bH) | int64(bI))
	if C != 1 {
		z = D
		goto j
	}
	m.StepsLeft = b - 1
	dA = Fn12308(m, L)
	a = m.M
	b = m.StepsLeft
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(al)+20))
	z = dC
	goto j
a3:
	if ao != 0 {
		goto a4
	}
	goto y
a5:
	L = bG
	goto a6
V:
	g = -32768
	goto X
Y:
	m.StepsLeft = b - 1
	dI = Fn12869(m, l0, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 0 {
		goto b
	}
	goto Z
aa:
	bP = 8542583
	goto ab
ac:
	if g == 1 {
		goto a7
	}
	bQ = 17
a8:
	bV = K
	bW = bQ
	goto ah
a7:
	bQ = 15
	goto a8
ad:
	bR = c + 52
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bR)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dQ != e {
		bR = ar + 24
		goto a9
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	bT = dS
	bU = 30
	goto ag
ae:
	bS = 13
	goto af
l:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = d
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8774305, h - -64)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto b
v:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aO&4096 == 0 {
		goto m
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if eb&16 == 0 {
		goto m
	}
	ec = *(*int32)(unsafe.Add(a, uint32(e)+412))
	if ec != 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if ed != 0 {
		goto m
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+392))
	if aO&32768|base.B2i32(ee <= 0) != 0 {
		goto l
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)+416))
	if ef == 0 {
		goto i
	}
	goto l
ai:
	r = q
	s = 8820017
	goto e
aj:
	x = 8820017
	y = au + 11112448
	goto g
ak:
	r = q
	s = 8820018
	goto e
al:
	x = 8820018
	y = av + 11112448
	goto g
am:
	r = q
	s = 8820019
	goto e
an:
	x = 8820019
	y = aw + 11112448
	goto g
ao:
	r = q
	s = 8820020
	goto e
ap:
	x = 8820020
	y = ax + 11112448
	goto g
aq:
	r = q
	s = 8820021
	goto e
ar:
	x = 8820021
	y = ay + 11112448
	goto g
as:
	r = q
	s = 8820022
	goto e
at:
	x = 8820022
	y = az + 11112448
	goto g
au:
	r = q
	s = 8820023
	goto e
aw:
	k = 8483663
	l = j
	goto c
ax:
	O = bZ
	P = 8464505
	goto n
ay:
	Q = N
	R = 8464506
	goto o
az:
	O = aC + 11112448
	P = 8464506
	goto n
aA:
	Q = N
	R = 8464507
	goto o
aB:
	O = aD + 11112448
	P = 8464507
	goto n
aC:
	Q = N
	R = 8464508
	goto o
aD:
	k = 8483664
	l = j
	goto c
aE:
	n = aF + 11112448
	o = 8483664
	goto d
aF:
	k = 8483665
	l = j
	goto c
aG:
	n = aG + 11112448
	o = 8483665
	goto d
aH:
	k = 8483666
	l = j
	goto c
aI:
	n = aH + 11112448
	o = 8483666
	goto d
aJ:
	k = 8483667
	l = j
	goto c
aK:
	n = aI + 11112448
	o = 8483667
	goto d
aL:
	k = 8483668
	l = j
	goto c
aM:
	n = aJ + 11112448
	o = 8483668
	goto d
aN:
	k = 8483669
	l = j
	goto c
aO:
	n = aK + 11112448
	o = 8483669
	goto d
aP:
	k = 8483670
	l = j
	goto c
aQ:
	n = aL + 11112448
	o = 8483670
	goto d
aR:
	k = 8483671
	l = j
	goto c
aS:
	n = aM + 11112448
	o = 8483671
	goto d
aT:
	k = 8483672
	l = j
	goto c
m:
	if aO&32768 == 0 {
		goto i
	}
	goto l
w:
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ej == 0 {
		goto ba
	}
bb:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b2 != 0 {
		goto bc
	}
	t = l0
bd:
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	A = int32(1) << (uint(g) % 32)
	if b3&A != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t)+92)) = int32(int64(b3) | int64(A))
	if g != 1 {
		goto z
	}
	m.StepsLeft = b - 1
	ep = Fn12308(m, t)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
z:
	er = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = int32(int64(er) | int64(A))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(t)+20)))
	et = es | 1
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(et)
	if l2 == 0 {
		goto be
	}
bf:
	fj = *(*int32)(unsafe.Add(a, uint32(l0)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cy == 0 {
		goto bg
	}
	f = cy
	aZ = cx
bh:
	if aZ != 0 {
		goto bi
	}
	u = l0
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(u)+92))
	if cz&A != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u)+92)) = int32(int64(cz) | int64(A))
	if g != 1 {
		goto A
	}
	m.StepsLeft = b - 1
	fq = Fn12308(m, u)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
A:
	fs = *(*int32)(unsafe.Add(a, uint32(u)+88))
	*(*int32)(unsafe.Add(a, uint32(u)+88)) = int32(int64(fs) | int64(A))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	cA = 1
	fu = ft | cA
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(fu)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if fv != cA {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	fw = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if fw <= a0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = a0 + 1
	fz = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ab = fz + a0*20
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+1)) = c5
	fA = 174
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(fA)
	*(*int64)(unsafe.Add(a, uint32(ab)+9)) = c5
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 0
B:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cB != 0 {
		goto bl
	}
	a2 = l0
bm:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+27)))
	if fB&8 != 0 {
		goto bn
	}
	p = 0
bo:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fC = *(*int32)(unsafe.Add(a, uint32(l0)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(fD)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+48))
	if cF != 0 {
		goto bp
	}
	G = cE
bq:
	if p == 0 {
		goto br
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if fI == 151 {
		goto bs
	}
	fL = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fL == fM {
		goto C
	}
	H = G
p:
	if H != 0 {
		goto bt
	}
bu:
	cN = g<<4 + fk
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if fS&8 != 0 {
		goto bv
	}
bw:
	fW = *(*int32)(unsafe.Add(a, uint32(cN)))
	fX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = fX
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fW
	m.StepsLeft = b - 1
	Fn12853(m, l0, 9008129, h+16)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if l2 != 0 {
		goto bx
	}
	if cO == 1 {
		goto by
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = be - 1
	if uint32(cP) <= uint32(cQ) {
		goto bz
	}
	bf = 0
bA:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cR != 0 {
		goto bB
	}
	B = bf
bC:
	if B != 0 {
		goto bD
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	cX = f4
bE:
	if cX&255 != 1 {
		goto bF
	}
by:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+108))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if f6 <= ad {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = ad + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ae = f9 + ad*20
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ae))) = 176
	bk = ad
bH:
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga)+83)))
	if gb == 0 {
		goto bI
	}
bJ:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if c0 != 0 {
		goto bK
	}
	bl = l0
bL:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(bl)+27)))
	gg = gf | 2
	*(*uint16)(unsafe.Add(a, uint32(bl)+27)) = uint16(gg)
bF:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+108))
	gi = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if gi <= af {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = af + 1
	gl = *(*int32)(unsafe.Add(a, uint32(f)+104))
	ag = gl + af*20
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ag))) = 156
	bm = af
bN:
	gm = *(*int32)(unsafe.Add(a, uint32(f)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+83)))
	if gn == 0 {
		goto bO
	}
bP:
	gs = *(*int32)(unsafe.Add(a, uint32(l0)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+16))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+g<<4)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	c3 = gv + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(I)+112))
	bn = *(*int32)(unsafe.Add(a, uint32(I)+108))
	if gw <= bn {
		goto bQ
	}
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = bn + c4
	gz = *(*int32)(unsafe.Add(a, uint32(I)+104))
	J = gz + bn*20
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J))) = 101
	goto b
aU:
	if b1 == 2 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = d
	m.StepsLeft = b - 1
	Fn12290(m, l0, 8521524, h+48)
	a = m.M
	b = m.StepsLeft
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
ba:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ek == 0 {
		goto bR
	}
bS:
	m.StepsLeft = b - 1
	en = Fn12417(m, l0)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto b
	}
	goto bb
bR:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	em = el | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(em)
	goto bS
bc:
	t = b2
	goto bd
be:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	Fn12870(m, l0, g, 8624437, eu)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(S)+33)))
	if ew&64 == 0 {
		goto f
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if ex != 0 {
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b4 == 0 {
		goto bT
	}
	i = b4
bU:
	T = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if b5 != 0 {
		goto bV
	}
	aR = K
bW:
	ca = *(*int32)(unsafe.Add(a, uint32(T)+68))
	if ca != 0 {
		goto bX
	}
	cc = T + 60
	cd = T - -64
bY:
	ce = 57637052
	cf = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cf == 0 {
		aV = ce
		goto q
	}
	cg = cd
	ch = cf
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(cg)))
	eF = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if aR != eF {
		goto E
	}
	eG = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aS = aP
	aT = eG
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if aU == ci {
		goto b1
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[2]))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[2]))))
	if eH != eI {
		goto E
	}
b2:
	cj = 1
	aS = aS + cj
	aT = aT + cj
	goto b0
f:
	goto bf
bT:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ey == 0 {
		goto b3
	}
b4:
	m.StepsLeft = b - 1
	eB = Fn12417(m, l0)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	i = eB
	goto bU
b3:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	eA = ez | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(eA)
	goto b4
bV:
	aQ = aP + 1
	b6 = b5
	b7 = K
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = (b7 + b6&223) * -1640531535
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if b9 != 0 {
		aQ = aQ + 1
		b6 = b9
		b7 = b8
		goto b5
	}
	aR = b8
	goto bW
bX:
	eD = *(*int32)(unsafe.Add(a, uint32(T)+56))
	eE = base.I32_rem_u_s(aR, eD)
	cb = ca + eE<<3
	cc = cb
	cd = cb + 4
	goto bY
q:
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if eJ != 0 {
		W = 0
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cl == 0 {
		goto f
	}
	aW = cl
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+24)))
	if eK != 0 {
		goto F
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(S)+34)))
	if eL&8 != 0 {
		goto F
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cm != 0 {
		aW = cm
		goto b6
	}
	goto f
b7:
	aV = ce
	goto q
E:
	ck = ch - 1
	if ck != 0 {
		cg = U
		ch = ck
		goto bZ
	}
	goto b7
b1:
	if aU != 0 {
		goto b2
	}
	aV = U
	goto q
r:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	eS = eR | 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(eS)
	m.StepsLeft = b - 1
	eT = Fn12987(m, S, l1, 0)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12799(m, l0, eT, 0)
	a = m.M
	b = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	eX = eW & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(eX)
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+34)))
	if eY&8 != 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+108))
	co = X + 2
	eZ = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if eZ <= X {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = X + 1
	e2 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	Y = e2 + X*20
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(Y))) = 50
b9:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cr == 0 {
		goto ca
	}
	Z = cr
cb:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cs != 0 {
		goto cc
	}
	aY = l0
cd:
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+27)))
	ct = 2
	e9 = e8 | ct
	*(*uint16)(unsafe.Add(a, uint32(aY)+27)) = uint16(e9)
	cu = 0
	m.StepsLeft = b - 1
	fa = Fn12834(m, Z, 71, 787, ct, cu, cu, -1)
	a = m.M
	b = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+108))
	if cv <= 0 {
		goto G
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Z)+104))
	fd = 4
	*(*uint16)(unsafe.Add(a, uint32(fc+cv*20-18))) = uint16(fd)
G:
	if W == 0 {
		goto f
	}
	cw = W ^ -1
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	ff = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	if fe+ff < 0 {
		goto ce
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	fi = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(fh+cw<<2))) = fi
	goto f
cf:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	E = eM - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = E
	aX = *(*int32)(unsafe.Add(a, uint32(i)+108))
	eN = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if eN <= aX {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = aX + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+104))
	V = eQ + aX*20
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(V))) = 4294967346
	W = E
	goto r
F:
	goto cf
cg:
	m.StepsLeft = b - 1
	eO = Fn12430(m, i, 50, 1, E, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	W = E
	goto r
b8:
	cp = 0
	m.StepsLeft = b - 1
	e0 = Fn12430(m, i, 50, cp, co, cp)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto b9
ca:
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if e3 == 0 {
		goto ch
	}
ci:
	m.StepsLeft = b - 1
	e6 = Fn12417(m, l0)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	Z = e6
	goto cb
ch:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	e5 = e4 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(e5)
	goto ci
cc:
	aY = cs
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn12982(m, aa, i, cw)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto f
bg:
	if cx == 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	fn = Fn12417(m, l0)
	a = m.M
	b = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f = fn
	aZ = fp
	goto bh
cj:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	fm = fl | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(fm)
	goto ck
bi:
	u = aZ
	goto bj
bk:
	a1 = 0
	m.StepsLeft = b - 1
	fx = Fn12430(m, f, 174, a1, a1, a1)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto B
bl:
	a2 = cB
	goto bm
bn:
	cC = *(*int32)(unsafe.Add(a, uint32(a2)+176))
	if cC != 0 {
		goto cl
	}
	cD = 0
cm:
	p = cD
	goto bo
cl:
	cD = cC + 8
	goto cm
bp:
	v = cE
	a4 = cF
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+10)))
	if fE != 0 {
		w = v
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if a5 != fF {
		w = v
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cG != 0 {
		goto co
	}
	if a6|base.B2i32(a3 == a5) != 0 {
		w = v
		goto h
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = v
	w = F
h:
	cJ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cJ != 0 {
		v = w
		a4 = cJ
		goto cn
	}
	G = w
	goto bq
co:
	if a6 == 0 {
		w = v
		goto h
	}
	a7 = a6
	a8 = cG
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if a9 == cH {
		goto cr
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[2]))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[2]))))
	if fG != fH {
		w = v
		goto h
	}
cs:
	cI = 1
	a7 = a7 + cI
	a8 = a8 + cI
	goto cq
cr:
	if a9 != 0 {
		goto cs
	}
	if a3 != a5 {
		goto cp
	}
	w = v
	goto h
br:
	H = G
	goto p
C:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	fO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ba = fN
	bb = fO
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if bc == cK {
		goto cu
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[2]))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[2]))))
	if fP == fQ {
		goto H
	}
	H = G
	goto p
bs:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = fK
	goto C
H:
	cL = 1
	ba = ba + cL
	bb = bb + cL
	goto ct
cv:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = G
	H = p
	goto p
cu:
	if bc == 0 {
		goto cv
	}
	goto H
bt:
	bd = H
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn12872(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bd)+36))
	if cM != 0 {
		bd = cM
		goto cw
	}
	goto bu
bv:
	fT = *(*int32)(unsafe.Add(a, uint32(cN)))
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = fU
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = fT
	m.StepsLeft = b - 1
	Fn12853(m, l0, 8858870, h+32)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto bw
bx:
	cX = cO
	goto bE
bz:
	bf = cP
	goto bA
bB:
	bg = cR
	ac = bf
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+44))
	if uint32(ac) < uint32(bh) {
		goto cy
	}
	cS = ac
cz:
	if uint32(cQ) < uint32(bh) {
		goto cA
	}
	bi = cS
cB:
	cT = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if cT != 0 {
		bg = cT
		ac = bi
		goto cx
	}
	B = bi
	goto bC
cy:
	cS = bh
	goto cz
cA:
	bi = ac
	goto cB
bD:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if cU == 0 {
		goto cC
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+16))
	bj = f1 + 12
	cV = -1
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = cV + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cU != f2 {
		bj = bj + 16
		cV = cW
		goto cD
	}
	m.StepsLeft = b - 1
	Fn12873(m, l0, B, cW)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	be = B
	goto D
cC:
	m.StepsLeft = b - 1
	Fn12873(m, l0, B, -32768)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	be = B
	goto D
bG:
	cY = 0
	m.StepsLeft = b - 1
	f7 = Fn12430(m, f, 176, g, cY, cY)
	a = m.M
	b = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	bk = f7
	goto bH
bI:
	gc = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if bk < 0 {
		goto cE
	}
	cZ = bk
cF:
	m.StepsLeft = b - 1
	Fn12420(m, f, gc+cZ*20, f5, 0)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	goto bJ
cE:
	gd = *(*int32)(unsafe.Add(a, uint32(f)+108))
	cZ = gd - 1
	goto cF
bK:
	bl = c0
	goto bL
bM:
	c1 = 0
	m.StepsLeft = b - 1
	gj = Fn12430(m, f, 156, g, c1, c1)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	bm = gj
	goto bN
bO:
	gp = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if bm < 0 {
		goto cG
	}
	c2 = bm
cH:
	m.StepsLeft = b - 1
	Fn12420(m, f, gp+c2*20, gh, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto bP
cG:
	gq = *(*int32)(unsafe.Add(a, uint32(f)+108))
	c2 = gq - 1
	goto cH
bQ:
	m.StepsLeft = b - 1
	gx = Fn12430(m, I, 101, g, 1, c3)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cL, jt, c, cM, ju, eT, jv, jw, eU, a4, q, jx, jy, jz, eV, eW int32
	var jA, jB, v, eX, jC, eY, eZ, V, am, e0, cN, cO, cP, e1, e2, e3 int32
	var cQ, e4, cR, jD, jE, jF, jG, jH, e5, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, p, an, jS, jT, jU, jV, cS, jW, cT, jX, e6, jY, jZ int32
	var j0, cU, a5, j1, e7, e8, cV, j2, j3, j4, e9, cW, fa, fb, cX, j5 int32
	var a6, j6, j7, cY, d, fc, fd, cZ, c0, fe, j8, ao, c1, ff, fg, fh int32
	var a7, j9, fi, fj, fk, ap, a8, ka, fl, kb, kc, fm, fn, fo, kd, a9 int32
	var ke, kf, G, kg, kh, ki, c2, kj, fp, fq, fr, fs, ft, fu, kk, fv int32
	var kl, ba, c3, c4, fw, fx, km, c5, c6, bb, c7, fy, A, fz, fA, kn int32
	var c8, fB, bc, ko, fC, kp, aq, c9, fD, kq, kr, fE, ks, kt, ku, ar int32
	var fF, kv, kw, fG, kx, ky, kz, da, H, fH, fI, W, bd, fJ, fK, db int32
	var be, dc, dd, fL, fM, de, fN, fO, fP, fQ, fR, fS, kA, fT, df, kB int32
	var fU, fV, fW, fX, kC, fY, bf, kD, kE, kF, kG, kH, kI, bg, I, fZ int32
	var f0, f1, f2, f3, as, dg, kJ, dh, f4, X, J, kK, O, bh, kL, bi int32
	var f5, at, au, B, di, kM, kN, f6, av, dj, kO, aw, bj, C, f7, K int32
	var kP, P, bk, kQ, bl, f8, ax, ay, D, kR, f9, ga, az, dk, gb, aA int32
	var dl, kS, dm, kT, kU, kV, Y, l, bm, kW, kX, kY, kZ, dn, k0, gc int32
	var gd, ge, k1, k2, k3, k4, do, gf, Z, gg, gh, aB, gi, dp, gj, w int32
	var gk, gl, k5, k6, k7, k8, aa, dq, gm, gn, gp, k9, la, gq, lb, lc int32
	var gr, dr, ld, le, gs, ds, lf, gt, bn, dt, lg, bo, du, gu, bp, bq int32
	var x, aC, gv, lh, li, gw, lj, lk, gx, ll, lm, ln, lo, lp, lq, lr int32
	var ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, dv int32
	var Q, lH, gy, gz, gA, ab, lI, ac, br, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, gB, lR, lS, r, u, dw, s, ad, dx, dy, gC, lT, lU, gD, dz int32
	var dA, lV, lW, lX, dB, gE, gF, dC, lY, bs, bt, lZ, e, dD, gG, dE int32
	var i, R, gH, gI, gJ, L, aD, gK, aE, gL, gM, l4, gN, dF, ae, j int32
	var gO, n, bu, gP, gQ, l5, gR, l6, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var l7, g0, g1, l8, y, dG, l9, ma, g2, g3, g4, mb, bv, dH, mc, g5 int32
	var g6, g7, g8, dI, g9, dJ, dK, dL, bw, ha, md, hb, hc, hd, me, mf int32
	var mg, mh, mi, mj, mk, he, hf, hg, ml, bx, dM, mm, hh, hi, hj, hk int32
	var dN, hl, dO, aF, aG, by, hm, mn, hn, ho, hp, mo, mp, af, hq, hr int32
	var hs, aH, ht, ag, hu, hv, hw, bz, hx, dP, f, g, h, hy, mq, mr int32
	var hz, ms, dQ, hA, mt, aI, mu, dR, hB, hC, hD, mv, mw, mx, my, hE int32
	var hF, dS, mz, hG, bA, dT, mA, bB, dU, mB, o, dV, bC, bD, bE, hH int32
	var hI, mC, dW, hJ, bF, mD, dX, bG, bH, bI, hK, hL, mE, dY, hM, bJ int32
	var mF, dZ, bK, bL, bM, hN, hO, mG, d0, hP, bN, mH, d1, bO, bP, bQ int32
	var hQ, hR, mI, d2, hS, bR, d3, bS, bT, bU, hT, hU, mJ, d4, hV, bV int32
	var mK, d5, bW, bX, bY, hW, hX, mL, d6, hY, bZ, d7, b0, b1, b2, hZ int32
	var h0, mM, d8, h1, b3, d9, b4, b5, b6, h2, h3, mN, ea, h4, b7, eb int32
	var b8, b9, ca, h5, h6, mO, ec, h7, cb, ed, cc, cd, ce, h8, h9, mP int32
	var ee, ia, cf, ef, cg, ch, ci, ib, ic, mQ, eg, id, cj, k, mR, ie int32
	var mS, mT, mU, mV, ig, ck, ih, mW, ii, ij, ik, mX, mY, il, mZ, im int32
	var in, m0, m1, io, ah, m2, m3, m4, ip, m5, iq, m6, E, z, ir, eh int32
	var m7, is, m8, m9, it, na, nb, aJ, ai, aK, iu, ei, nc, aL, ej, iv int32
	var iw, ix, ek, cl, iy, iz, el, cm, iA, iB, iC, em, cn, iD, N, S int32
	var aM, T, nd, co, cp, en, eo, iE, ep, iF, iG, eq, cq, cr, cs, aj int32
	var ak, al, ct, cu, iH, iI, er, iJ, iK, iL, cv, cw, ne, nf, iM, ng int32
	var nh, ni, U, es, cx, iN, et, aN, nj, cy, iO, nk, nl, aO, iP, iQ int32
	var iR, iS, iT, iU, eu, cz, nm, aP, nn, no, np, nq, nr, iV, iW, iX int32
	var ns, cA, ev, nt, iY, iZ, i0, i1, ew, i2, ex, aQ, aR, cB, i3, nu int32
	var i4, i5, i6, i7, nv, i8, i9, nw, ja, cC, ey, ez, eA, jb, jc, jd int32
	var cD, eB, cE, je, jf, eC, eD, eE, eF, eG, jg, jh, nx, ny, nz, nA int32
	var ji, eH, eI, cF, eJ, eK, eL, eM, eN, jj, jk, nB, jl, jm, eO, eP int32
	var eQ, eR, cG, jn, jo, nC, nD, jp, cH, cI, jq, eS, jr, nE, nF, nG int32
	var nH, t, nI, nJ, nK, nL, nM, nN, nO, F, nP, nQ int32
	var nR, nS, aS, nT, cJ, js, cK, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int64
	var a2, a3 int64
	var nU, nV float64
	_, _ = jP, nf
	cL = 0
	jt = m.G0
	c = jt - 1600
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	m.StepsLeft = b - 1
	cM = Fn3214(m, l1, 8808683, 8, cL, cL)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if cM == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = 0
	eU = 1
	a4 = cL
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = eU
	m.StepsLeft = b - 1
	q = Fn3189(m, cM, c+560, 1024, c+556)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	if q == 0 {
		goto am
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(jz) <= uint32(jy) {
		goto am
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+556))
	if eV == 0 {
		F = a4
		goto i
	}
	eW = eV + q - 1
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if jA == 10 {
		goto bx
	}
	v = a4
by:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch eX - 33 {
	case 0:
		goto bz
	case 1:
		goto B
	case 2:
		F = v
		goto i
	default:
	}
	if eX == 0 {
		F = v
		goto i
	}
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+556))
	p = 0
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = p + q
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if jS == 62 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = an
	jT = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(p-1) < uint32(jT) {
		goto bC
	}
	m.StepsLeft = b - 1
	jU = Fn14804(m, l0, p)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	if p == 0 {
		goto bD
	}
bE:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+544))
	if cS == 0 {
		goto bF
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+548))
	if cT == 0 {
		goto bG
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cS+cT*432-430))))
	if 2 <= p-e6 {
		goto bH
	}
	cU = cS
	a5 = cT
bI:
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if j1 == a5 {
		goto bJ
	}
	e9 = cU
	cW = a5
bK:
	fa = 1
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = cW + fa
	fb = 432
	cX = e9 + cW*fb
	base.MemoryFill(m, cX, int32(0), fb)
	*(*uint8)(unsafe.Add(a, uint32(cX)+2)) = uint8(p)
	d = cX
	fc = p
	fd = fa
bL:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if cZ == 38 {
		goto bM
	}
	ao = an
	c1 = 0
	ff = cZ
bN:
	if ff&255 != 40 {
		ap = ao
		a8 = c1
		goto an
	}
	fg = 1
	fh = ao + fg
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = fh
	if cZ == 38 {
		goto bO
	}
	a7 = c1 | fg
bP:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(a7)
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1)))
	if j9 != 38 {
		goto bQ
	}
	fi = 2
	fj = ao + fi
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = fj
	fk = a7 | fi
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(fk)
	ap = fj
	a8 = fk
an:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	fl = 0
	if ka|base.B2i32(a8&6 == fl) == fl {
		goto bR
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	switch fm - 43 {
	case 0, 2:
		goto bS
	default:
		a9 = ap
	}
bT:
	m.StepsLeft = b - 1
	ke = Fn24540(m, a9, c+1588, 0)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ke
	G = *(*int32)(unsafe.Add(a, uint32(c)+1588))
	if G == a9 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = G
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ki&1 == 0 {
		da = G
		goto C
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c2
	kj = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+7)) = uint16(kj)
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch fp - 44 {
	case 0:
		goto bV
	default:
		ba = G
		c3 = fp
		c4 = c2
	case 2:
		fr = c2
		goto ao
	}
bW:
	if c3&255 != 126 {
		goto bX
	}
	fw = c4 | 64
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(fw)
	fx = ba + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = fx
	km = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+1)))
	c5 = km
	c6 = fw
	bb = fx
bY:
	c7 = base.I32_extend8_s(c5)
	switch c7 - 37 {
	case 0:
		goto bZ
	case 1:
		fy = 0
		goto ap
	case 2, 3, 4, 7, 9:
		goto aq
	case 5:
		goto b0
	case 6:
		goto b1
	case 8:
		goto b2
	case 10:
		goto b3
	default:
	}
	if c7 != 94 {
		goto b4
	}
	A = 2
k:
	if A == -1 {
		goto b5
	}
	fz = A | c6
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(fz)
	fA = bb + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = fA
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1)))
	c8 = kn
	fB = fz
	bc = fA
b6:
	if c8&255 != 40 {
		goto b7
	}
	ko = fB | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ko)
	fC = bc + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = fC
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+1)))
	aq = fC
	c9 = kp
b8:
	fD = 255
	if base.B2i32(c9&fD == 45)|base.B2i32(uint32((c9-48)&fD) <= 9) == 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	kq = Fn24540(m, aq, c+1588, 0)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = kq
	fE = *(*int32)(unsafe.Add(a, uint32(c)+1588))
	if aq != fE {
		ar = fE
		goto ar
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ks&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = aq
	m.StepsLeft = b - 1
	Fn14761(m, 8752881, c+464)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
b:
	nO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = nO + 1
	F = v
i:
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	eU = nP + 1
	a4 = F
	goto bw
D:
	m.StepsLeft = b - 1
	Fn4521(m, 1, 8538381, 0)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.G0 = c + 1600
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b
	return
bv:
	eT = *(*int32)(unsafe.Add(a, _consts[4]))
	if eT != 44 {
		goto ca
	}
cb:
	jw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = jw + 1
	goto as
ca:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	m.StepsLeft = b - 1
	Fn14794(m, l0, eT, 9005751, c)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto cb
am:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+544))
	if jM != 0 {
		goto cc
	}
cd:
	m.StepsLeft = b - 1
	Fn4986(m, q)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jP = Fn3174(m, cM, 3)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto as
bx:
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(jB)
	v = a4 + 1
	goto by
bz:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if jC != 58 {
		goto B
	}
	eY = 2
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+556))
	V = -48
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = q
	m.StepsLeft = b - 1
	Fn14794(m, l0, 0, 9005181, c+512)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = jE + 1
	F = v
	goto i
cg:
	jF = *(*int32)(unsafe.Add(a, uint32(c)+544))
	if jF == 0 {
		goto ch
	}
	e5 = 2
	jI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	m.StepsLeft = b - 1
	jJ = m.T0[jI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c+544, am+q+e5, eZ-am-e5)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if jJ == 0 {
		F = v
		goto i
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = jL + 1
	F = v
	goto i
cf:
	am = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	if uint32(am) < uint32(eZ-eY) {
		goto ci
	}
cj:
	V = V + 12
	goto ce
ci:
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	cN = 0
	if am == cN {
		cR = cN
		goto at
	}
	cO = e0
	cP = q + eY
	e1 = am
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if e2 == e3 {
		goto cl
	}
	cR = e2 - e3
at:
	if cR == 0 {
		goto cg
	}
	goto cj
cl:
	cQ = 1
	e4 = e1 - cQ
	if e4 != 0 {
		cO = cO + cQ
		cP = cP + cQ
		e1 = e4
		goto ck
	}
	cR = cN
	goto at
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = e0
	m.StepsLeft = b - 1
	Fn14794(m, l0, 0, 8690712, c+528)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = jH + 1
	F = v
	goto i
cc:
	m.StepsLeft = b - 1
	Fn14823(m, l0, c+544, l3)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto cd
cm:
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nM&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = fs
	m.StepsLeft = b - 1
	Fn14761(m, 8752982, c+480)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	goto b
C:
	H = da
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if fH <= 0 {
		goto au
	}
	fI = fH&255 - 9
	if base.B2i32(23 < uint32(fI))|base.B2i32(int32(1)<<(uint(fI)%32)&8388639 == 0) != 0 {
		goto au
	}
	H = H + 1
	goto cn
co:
	fF = ar + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = fF
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if kv == 41 {
		goto cp
	}
cq:
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ky&64 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14761(m, 8455328, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto b
bB:
	if uint32(q+jR) <= uint32(an) {
		goto b
	}
	p = p + 1
	goto bA
ar:
	goto co
cr:
	m.StepsLeft = b - 1
	Fn14823(m, l0, c+544, l3)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	goto B
bD:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+544))
	if j5 != 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	a6 = Fn5026(m, 4320)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if a6 == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c)+552)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = a6
	cY = 0
	base.MemoryFill(m, a6, cY, int32(432))
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = 1
	d = a6
	fc = cY
	fd = cY
	goto bL
bC:
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn14797(m, l0, 8584344, 0)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto b
bG:
	m.StepsLeft = b - 1
	Fn14797(m, l0, 8436998, 0)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto b
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = e6
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = p
	m.StepsLeft = b - 1
	Fn14761(m, 8419886, c+496)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+548))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+544))
	cU = j0
	a5 = jZ
	goto bI
bJ:
	e7 = a5 + 10
	e8 = e7 * 432
	m.StepsLeft = b - 1
	cV = Fn5035(m, cU, e8)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if cV != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+552)) = e7
		*(*int32)(unsafe.Add(a, uint32(c)+544)) = cV
		j4 = *(*int32)(unsafe.Add(a, uint32(c)+548))
		e9 = cV
		cW = j4
		goto bK
	}
	m.StepsLeft = b - 1
	Fn14798(m, l0, e8)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto b
cs:
	m.StepsLeft = b - 1
	Fn14798(m, l0, 4320)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	goto b
bM:
	c0 = p + q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = c0
	fe = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(fe)
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	ao = c0
	c1 = fe
	ff = j8
	goto bN
bO:
	a7 = 5
	goto bP
bQ:
	ap = fh
	a8 = a7
	goto an
bR:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if kb&64 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14761(m, 8973396, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto b
bS:
	fn = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = fn
	if fm == 45 {
		goto ct
	}
	fo = 256
cu:
	kd = fo | a8
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(kd)
	a9 = fn
	goto bT
ct:
	fo = 128
	goto cu
bU:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if kg&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a9
	m.StepsLeft = b - 1
	Fn14761(m, 8752884, c+16)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	goto b
ao:
	fs = int32(*(*int8)(unsafe.Add(a, uint32(G)+1)))
	ft = fs - 66
	fu = ft & 255
	if base.B2i32(50 <= uint32(fu))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(753143990355195))>>(uint(base.I64_extend_i32_u(ft))%64)))&1 == 0) != 0 {
		goto cm
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(kk)
	fv = G + 2
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = fv
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	ba = fv
	c3 = kl
	c4 = fr
	goto bW
bV:
	fq = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(fq)
	fr = fq
	goto ao
bX:
	c5 = c3
	c6 = c4
	bb = ba
	goto bY
ap:
	A = fy
	goto k
aq:
	fy = -1
	goto ap
bZ:
	A = 7
	goto k
b3:
	A = 6
	goto k
b0:
	A = 5
	goto k
b2:
	A = 4
	goto k
b1:
	A = 3
	goto k
b4:
	if c7 != 124 {
		goto aq
	}
	A = 1
	goto k
b5:
	c8 = c5
	fB = c6
	bc = bb
	goto b6
b7:
	aq = bc
	c9 = c8
	goto b8
b9:
	ar = aq
	goto ar
cp:
	kw = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	if 0 <= kw {
		da = fF
		goto C
	}
	fG = ar + 2
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = fG
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if kx == 41 {
		da = fG
		goto C
	}
	goto cq
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = H
	W = 22141840
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if bd == 0 {
		goto cx
	}
	if bd == 0 {
		goto cy
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if fJ == 0 {
		goto cz
	}
	fK = 1
	db = H + fK
	be = W
	dc = bd - fK
	dd = fJ
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = 0
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if base.B2i32(dc == fL)|(base.B2i32(dd != fM)|base.B2i32(fM == fL)) != 0 {
		fP = be
		fQ = dd
		goto cB
	}
	de = 1
	fN = be + de
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if fO != 0 {
		db = db + de
		be = fN
		dc = dc - de
		dd = fO
		goto cA
	}
	fP = fN
	fQ = 0
cB:
	fR = fP
	fS = fQ
cC:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	fT = fS - kA
cD:
	if fT != 0 {
		goto av
	}
	df = H + bd
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	fU = kB - 9
	if base.B2i32(23 < uint32(fU))|base.B2i32(int32(1)<<(uint(fU)%32)&8388639 == 0) != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = df
	fV = df
	fW = W
cE:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+12)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(fX)
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fY = kC + fc<<4
	bf = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	switch fX {
	case 0:
		goto aw
	case 1:
		goto cF
	case 2:
		goto cG
	case 3:
		goto cH
	default:
		bg = bf
	}
E:
	*(*int32)(unsafe.Add(a, uint32(fY)+12)) = bg
	I = fV
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if fZ <= 0 {
		goto ax
	}
	f0 = fZ & 255
	f1 = f0 - 9
	if base.B2i32(23 < uint32(f1))|base.B2i32(int32(1)<<(uint(f1)%32)&8388639 == 0) != 0 {
		goto cJ
	}
	I = I + 1
	goto cI
au:
	goto cv
F:
	bm = Y & 255
	if fd^1|base.B2i32(bm != 45) == 0 {
		goto cK
	}
	kZ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(kZ)
	dn = *(*int32)(unsafe.Add(a, uint32(c)+1592))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if k0 == 126 {
		goto cL
	}
	Z = dn
	gg = Y
cM:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gh
	aB = gg & 255
	if aB == 13 {
		goto cN
	}
	gi = gh
cO:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = gi
	dp = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	switch dp - 37 {
	case 0:
		goto cP
	case 1:
		gj = 0
		goto ay
	case 2, 3, 4, 7, 9:
		goto az
	case 5:
		goto cQ
	case 6:
		goto cR
	case 8:
		goto cS
	case 10:
		goto cT
	default:
	}
	if dp != 94 {
		goto cU
	}
	w = 2
l:
	if w == -1 {
		goto cV
	}
	if int32(1)<<(uint(aB)%32)&1974304 != 0 {
		goto cW
	}
	gk = 0
cX:
	if gk == 0 {
		goto cY
	}
cZ:
	if w != 6 {
		goto c0
	}
	if aB != 41 {
		goto c1
	}
	aa = Z + 1
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dq != 114 {
		goto c3
	}
	gq = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = gq
	aa = aa + gq
	goto c2
aA:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+1592))
	aA = 22141696
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	if dl != 0 {
		goto c5
	}
c6:
	dm = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(dm)
	if dm&255 != 0 {
		Y = dm
		l = dk
		goto F
	}
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if kT&64 == 0 {
		goto b
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+1592))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kU
	m.StepsLeft = b - 1
	Fn14761(m, 8752904, c+32)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	goto b
t:
	if az&255 != 0 {
		Y = az
		l = bj
		goto F
	}
	dk = bj
	goto aA
aB:
	Y = ga
	l = d + 6
	goto F
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = I
	f6 = c + 1592
	av = 22139808
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(av+16)))
	if dj != 0 {
		goto c8
	}
c9:
	aw = *(*int32)(unsafe.Add(a, uint32(av+20)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(aw)
	bj = d + 6
	if aw&255 != 0 {
		az = aw
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+1592))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if f7 != 115 {
		goto da
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if uint32((kR|32-97)&255) < 26 {
		az = aw
		goto t
	}
	f9 = 5
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(f9)
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = C + 1
	ga = f9
	goto aB
cJ:
	if f0 != 117 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = I
	f2 = I + 1
	f3 = c + 1592
	as = 22139808
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as+16)))
	if dg != 0 {
		goto dc
	}
dd:
	dh = *(*int32)(unsafe.Add(a, uint32(as+20)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(dh)
	f4 = d + 6
	if dh&255 == 0 {
		goto de
	}
	di = dh
df:
	if di&255 == 0 {
		dk = f4
		goto aA
	}
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	kN = kM | 8
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(kN)
	ga = di
	goto aB
av:
	W = W + 16
	goto cw
cx:
	fV = H
	fW = 22141888
	goto cE
cy:
	fT = 0
	goto cD
cz:
	fR = W
	fS = 0
	goto cC
aw:
	bg = 0
	goto E
cH:
	if 4294967293 < uint32(bf-3) {
		goto aw
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if kH&64 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14761(m, 9011770, 0)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	goto b
cG:
	if 4294967293 < uint32(bf-3) {
		goto dg
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if kF&64 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14761(m, 9011643, 0)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	goto b
cF:
	if bf&-3 == 0 {
		goto dh
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if kD&64 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn14761(m, 9011664, 0)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto b
dh:
	bg = 1
	goto E
dg:
	bg = 2
	goto E
di:
	as = as + 28
	goto db
dc:
	m.StepsLeft = b - 1
	kJ = Fn24558(m, f2, as, dg)
	a = m.M
	b = m.StepsLeft
	if kJ != 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = f2 + dg
	goto dd
de:
	X = *(*int32)(unsafe.Add(a, uint32(c)+1592))
	J = 0
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if kK == J {
		B = J
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if O == 0 {
		B = J
		goto m
	}
	if uint32((O|32-97)&255) <= 25 {
		goto dj
	}
	if 9 < uint32((O-48)&255) {
		goto dk
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if uint32((kL-48)&255) < 10 {
		B = J
		goto m
	}
	bi = X + 2
	switch O - 49 {
	case 0:
		at = bi
		au = 1
		goto q
	case 1:
		goto dl
	default:
		B = J
	case 3:
		f5 = bi
		goto aC
	case 7:
		goto dm
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(f4))) = uint8(B)
	di = B
	goto df
q:
	*(*int32)(unsafe.Add(a, uint32(f3))) = at
	B = au
	goto m
dj:
	switch O - 73 {
	case 0, 3:
		goto dn
	case 1, 2:
		B = J
		goto m
	default:
	}
	switch O - 81 {
	case 0:
		goto do
	case 1:
		B = J
		goto m
	case 2:
		goto dp
	default:
	}
	if O == 67 {
		bh = 1
		goto u
	}
	B = J
	goto m
u:
	at = X + 2
	au = bh
	goto q
do:
	bh = 24
	goto u
dn:
	bh = 4
	goto u
dp:
	bh = 2
	goto u
aC:
	at = f5
	au = 4
	goto q
dk:
	f5 = X + 1
	goto aC
dm:
	at = bi
	au = 24
	goto q
dl:
	at = bi
	au = 2
	goto q
dq:
	av = av + 28
	goto c7
c8:
	m.StepsLeft = b - 1
	kO = Fn24558(m, I, av, dj)
	a = m.M
	b = m.StepsLeft
	if kO != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = I + dj
	goto c9
da:
	if f7 != 100 {
		az = aw
		goto t
	}
	K = 0
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if kP == K {
		D = K
		goto n
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if P == 0 {
		D = K
		goto n
	}
	if uint32((P|32-97)&255) <= 25 {
		goto dr
	}
	if 9 < uint32((P-48)&255) {
		goto ds
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if uint32((kQ-48)&255) < 10 {
		D = K
		goto n
	}
	bl = C + 2
	switch P - 49 {
	case 0:
		ax = bl
		ay = 1
		goto r
	case 1:
		goto dt
	default:
		D = K
	case 3:
		f8 = bl
		goto aD
	case 7:
		goto du
	}
n:
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(D)
	az = D
	goto t
r:
	*(*int32)(unsafe.Add(a, uint32(f6))) = ax
	D = ay
	goto n
dr:
	switch P - 73 {
	case 0, 3:
		goto dv
	case 1, 2:
		D = K
		goto n
	default:
	}
	switch P - 81 {
	case 0:
		goto dw
	case 1:
		D = K
		goto n
	case 2:
		goto dx
	default:
	}
	if P == 67 {
		bk = 1
		goto v
	}
	D = K
	goto n
v:
	ax = C + 2
	ay = bk
	goto r
dw:
	bk = 24
	goto v
dv:
	bk = 4
	goto v
dx:
	bk = 2
	goto v
aD:
	ax = f8
	ay = 4
	goto r
ds:
	f8 = C + 1
	goto aD
du:
	ax = bl
	ay = 24
	goto r
dt:
	ax = bl
	ay = 2
	goto r
dy:
	aA = aA + 28
	goto c4
c5:
	m.StepsLeft = b - 1
	kS = Fn24558(m, gb, aA, dl)
	a = m.M
	b = m.StepsLeft
	if kS != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c+1592))) = gb + dl
	goto c6
cK:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if kW&64 == 0 {
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c)+1592))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kX
	m.StepsLeft = b - 1
	Fn14761(m, 8623356, c+48)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto b
cL:
	if int32(1)<<(uint(bm)%32)&1974304 != 0 {
		goto dz
	}
	gc = 0
dA:
	if gc != 0 {
		goto aE
	}
	gd = bm - 41
	if int32(1)<<(uint(gd)%32)&1048625 != 0 {
		goto dB
	}
	ge = 0
dC:
	if ge != 0 {
		goto aE
	}
	k1 = 64
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(k1)
	do = Y
aF:
	gf = dn + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = gf
	Z = gf
	gg = do
	goto cM
aE:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k2&64 == 0 {
		do = Y
		goto aF
	}
	m.StepsLeft = b - 1
	Fn14761(m, 8504416, 0)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	do = k4
	goto aF
dz:
	gc = base.B2i32(uint32(bm) <= 20)
	goto dA
dB:
	ge = base.B2i32(uint32(gd) <= 20)
	goto dC
cN:
	gi = 128
	goto cO
G:
	s = dw
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dx = base.I32_extend8_s(ad)
	if dx <= 0 {
		goto aG
	}
	if uint32(ad-9) < 5 {
		goto aH
	}
	switch ad - 32 {
	case 0:
		goto aH
	case 1:
		goto dE
	case 2, 3, 4, 5:
		goto aG
	case 6:
		goto H
	default:
	}
	switch ad - 60 {
	case 0, 2:
		goto dF
	case 1:
		goto H
	default:
	}
	if ad == 94 {
		goto H
	}
aG:
	lU = 61
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(lU)
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = s
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if gD != 120 {
		goto dG
	}
	dz = s + 1
	dA = int32(*(*int8)(unsafe.Add(a, uint32(dz))))
	if dA < 0 {
		goto dH
	}
	if dA&95 != 0 {
		goto dI
	}
dJ:
	lV = 120
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(lV)
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = dz
	E = dz
j:
	z = E
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if ir <= 0 {
		goto aI
	}
	eh = ir & 255
	switch eh - 8 {
	case 0:
		goto dL
	case 1, 2, 3, 4, 5:
		goto aJ
	default:
	}
	if eh == 32 {
		goto aJ
	}
	if eh != 92 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = z
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	if m7 != 98 {
		aJ = z
		goto I
	}
	is = z + 2
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = is
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	m9 = m8 | 16
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(m9)
	aJ = is
I:
	ai = d + 160
	aK = 0
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(aK+d+160))) = uint8(iu)
	ei = aK + 1
	if 62 < uint32(aK) {
		goto dN
	}
	if iu != 0 {
		aK = ei
		goto dM
	}
dN:
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = ei + aJ
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if nc == 0 {
		goto dO
	}
dP:
	if ei != 64 {
		goto aK
	}
	iM = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+223)) = uint8(iM)
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ng&64 == iM {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = ai
	m.StepsLeft = b - 1
	Fn14761(m, 8766527, c+144)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
aK:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ni&64 == 0 {
		goto J
	}
	U = d + 161
	es = ai
	cx = d + 162
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(U-1))))
	if iN == 0 {
		goto J
	}
	if iN != 37 {
		goto dR
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 62 <= uint32(aN) {
		goto dS
	}
	cy = aN << 2
	iO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[9])))
	if iO == 0 {
		goto dT
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aO == 0 {
		goto dU
	}
	iP = 0
	switch iO - 1 {
	case 0:
		goto dV
	case 1:
		goto dW
	case 2:
		iT = iP
		iU = iP
		goto aL
	case 3, 4:
		goto dX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aN
	nx = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn24512(m, nx, 8798580, c+96)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	goto D
ay:
	w = gj
	goto l
az:
	gj = -1
	goto ay
cP:
	w = 7
	goto l
cT:
	w = 6
	goto l
cQ:
	w = 5
	goto l
cS:
	w = 4
	goto l
cR:
	w = 3
	goto l
cU:
	if dp != 124 {
		goto az
	}
	w = 1
	goto l
cV:
	dw = Z
	goto G
g:
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = r
	if u == -1 {
		goto b
	}
	dw = r
	goto G
c1:
	bp = Z
	bq = 0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = bp + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	switch aC - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto dY
	case 10, 11, 12, 13, 14, 15, 16, 17, 20, 21, 22, 23, 25, 27, 29, 30, 31, 32, 33, 34, 35, 37, 38:
		goto h
	case 18:
		goto dZ
	case 19:
		goto d0
	case 24:
		goto d1
	case 26:
		goto d2
	case 28:
		goto d3
	case 36:
		goto d4
	case 39:
		goto d5
	default:
	}
	switch aC - 98 {
	case 0:
		goto d6
	case 1:
		goto d7
	case 2, 3, 5, 7, 8, 9:
		goto h
	case 4:
		goto d8
	case 6:
		goto d9
	case 10:
		goto ea
	default:
	}
	switch aC - 115 {
	case 0:
		goto eb
	case 1:
		goto ec
	case 2, 3:
		goto h
	case 4:
		goto ed
	default:
	}
	gv = aC - 9
	if 23 < uint32(gv) {
		goto h
	}
	if int32(1)<<(uint(gv)%32)&8388639 != 0 {
		goto ee
	}
h:
	gB = -1
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if lR&64 == 0 {
		r = x
		u = gB
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = base.I32_extend8_s(aC)
	m.StepsLeft = b - 1
	Fn14761(m, 8752953, c+352)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	r = x
	u = gB
	goto g
ef:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	lc = lb | w
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(lc)
	gr = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1596)) = gr
	dr = c + 1596
	m.StepsLeft = b - 1
	nR = Fn24537(m, gr, dr, 0)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nS = Fn14818(m, l0, d, nR)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = nS
	gs = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = int32(*(*int8)(unsafe.Add(a, uint32(gs))))
	if uint32((ds-65)&255) <= 25 {
		goto eg
	}
	gt = ds
eh:
	bn = base.B2i32(gt == 117) + gs
	dt = int32(*(*int8)(unsafe.Add(a, uint32(bn))))
	if uint32((dt-65)&255) <= 25 {
		goto ei
	}
	bo = dt
ej:
	if uint32(bo-98) < 2 {
		goto aN
	}
	switch bo - 104 {
	case 0, 4:
		goto aN
	case 1, 2, 3:
		du = bn
		goto aO
	default:
	}
	if bo != 115 {
		du = bn
		goto aO
	}
aN:
	du = bn + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(dr))) = du
	gu = *(*int32)(unsafe.Add(a, uint32(c)+1596))
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = gu
	dw = gu
	goto G
cW:
	gk = base.B2i32(uint32(aB) <= 20)
	goto cX
cY:
	gl = aB - 41
	if base.B2i32(20 < uint32(gl))|base.B2i32(int32(1)<<(uint(gl)%32)&1048625 == 0) != 0 {
		goto ef
	}
	goto cZ
c0:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k5&64 == 0 {
		goto b
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+1588))
	k7 = int32(*(*int8)(unsafe.Add(a, uint32(k6))))
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = k7
	m.StepsLeft = b - 1
	Fn14761(m, 9012460, c+448)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto b
c3:
	gm = dq - 9
	if int32(1)<<(uint(gm)%32)&8388639 != 0 {
		goto ek
	}
	gn = 0
el:
	if gn == 0 {
		goto em
	}
	r = aa
	u = 0
	goto g
ek:
	gn = base.B2i32(uint32(gm) <= 23)
	goto el
em:
	gp = -1
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if k9&64 == 0 {
		r = aa
		u = gp
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = base.I32_extend8_s(dq)
	m.StepsLeft = b - 1
	Fn14761(m, 8752922, c+336)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	r = aa
	u = gp
	goto g
eg:
	m.StepsLeft = b - 1
	lf = Fn24442(m, ds)
	a = m.M
	b = m.StepsLeft
	gt = lf
	goto eh
ei:
	m.StepsLeft = b - 1
	lg = Fn24442(m, dt)
	a = m.M
	b = m.StepsLeft
	bo = lg
	goto ej
ee:
	ab = 0
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if lI&64 == ab {
		r = x
		u = ab
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+28))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	switch br - 13 {
	case 0:
		goto en
	default:
	case 4:
		goto eo
	}
ep:
	if ac&3968 != 0 {
		goto eq
	}
	switch br - 17 {
	case 0:
		goto aP
	case 1, 2:
		goto er
	case 3:
		goto es
	default:
	}
	if br != 5 {
		goto et
	}
en:
	if ac&16 == 0 {
		r = x
		u = ab
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 115
	m.StepsLeft = b - 1
	Fn14761(m, 9051313, c+384)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
o:
	r = x
	u = -1
	goto g
aQ:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if lH != 47 {
		bp = Q
		bq = dv
		goto aM
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if uint32((gy-14)&255) < 251 {
		goto eu
	}
	gz = Q
ev:
	if gy != 32 {
		goto ew
	}
	gA = Q
ex:
	bp = gA
	bq = dv
	goto aM
d:
	dv = bq
	Q = x
	goto aQ
d5:
	lG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lG | 1
	goto d
d2:
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if lE != 13 {
		goto h
	}
	lF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lF | 4096
	goto d
ea:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch lC - 13 {
	case 0, 4:
		goto ey
	default:
		goto h
	}
d3:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if lA != 13 {
		goto h
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lB&-3969 | 1024
	goto d
d9:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ly != 13 {
		goto h
	}
	lz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lz&-3969 | 512
	goto d
d1:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if lw != 13 {
		goto h
	}
	lx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lx&-3969 | 256
	goto d
dZ:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if lu != 13 {
		goto h
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lv&-3969 | 128
	goto d
d8:
	lt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lt | 16384
	goto d
d4:
	ls = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ls | 8192
	goto d
ec:
	lr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lr | 32
	goto d
d6:
	lq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lq | 64
	goto d
eb:
	lp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lp | 16
	goto d
d0:
	lo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lo | 8
	goto d
d7:
	ln = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ln | 4
	goto d
ed:
	lm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lm | 2
	goto d
dY:
	if bq == 0 {
		goto aR
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if lh&64 == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	Fn14761(m, 8509960, 0)
	a = m.M
	b = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
aR:
	m.StepsLeft = b - 1
	gw = Fn24539(m, x, c+1596, 0)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gw
	if gw == 0 {
		goto ez
	}
eA:
	gx = 1
	ll = *(*int32)(unsafe.Add(a, uint32(c)+1596))
	dv = gx
	Q = ll - gx
	goto aQ
ez:
	m.StepsLeft = b - 1
	Fn14761(m, 8715893, 0)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	goto eA
ey:
	lD = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lD&-3969 | 2048
	goto d
eu:
	gz = Q + 1
	goto ev
ew:
	gA = gz
	goto ex
et:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = br
	m.StepsLeft = b - 1
	Fn14761(m, 9057433, c+368)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	goto o
aP:
	if ac&1 != 0 {
		goto eB
	}
	if ac&2 == 0 {
		r = x
		u = ab
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = 119
	m.StepsLeft = b - 1
	Fn14761(m, 9038544, c+400)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	goto o
es:
	lM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if lM != 0 {
		r = x
		u = ab
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 100
	m.StepsLeft = b - 1
	Fn14761(m, 9057491, c+432)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 100
	goto o
eo:
	if ac&2048 != 0 {
		goto aP
	}
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn14761(m, 9042690, 0)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	goto o
er:
	if ac == 0 {
		r = x
		u = ab
		goto g
	}
	m.StepsLeft = b - 1
	Fn14761(m, 9042649, 0)
	a = m.M
	b = m.StepsLeft
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	goto o
eB:
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = 87
	m.StepsLeft = b - 1
	Fn14761(m, 9038544, c+416)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	goto o
w:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nK&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = d + 32
	m.StepsLeft = b - 1
	Fn14761(m, 9005571, c+224)
	a = m.M
	b = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	goto b
K:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	switch dD - 13 {
	case 0, 4, 5, 6, 7, 32, 33, 35:
		goto aS
	case 1, 2, 3, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 26, 27, 28, 29, 30, 31, 34:
		goto aT
	case 20, 21, 22:
		goto eC
	case 23, 24, 25:
		goto eD
	case 36, 37, 38:
		goto eE
	default:
	}
	if dD == 61 {
		goto aS
	}
	if dD != 5 {
		goto aT
	}
aS:
	gG = 0
	dE = e
	i = gG
	R = 32
	gH = gG
eF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = 159
	if R <= gI {
		goto eG
	}
	gJ = R
eH:
	L = 0
	aD = gH
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = L + dE
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(gK))))
	gL = aE - 9
	if int32(1)<<(uint(gL)%32)&8388639 != 0 {
		goto eJ
	}
	gM = 0
eK:
	if gM|base.B2i32(aE == 0) != 0 {
		goto eL
	}
	if L+(R-gJ) == 0 {
		goto eM
	}
	gN = L + (d + R)
	switch aE - 91 {
	case 0:
		goto eN
	case 1:
		goto eO
	default:
		dF = aD
	}
eP:
	*(*uint8)(unsafe.Add(a, uint32(gN))) = uint8(aE)
	L = L + 1
	aD = dF - base.B2i32(aE == 93)&base.B2i32(dF != 0)
	goto eI
x:
	if bt&255 != 0 {
		e = bs
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = q
	m.StepsLeft = b - 1
	Fn14761(m, 9005820, c+304)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto b
aU:
	dC = gF + s
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = dC
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	bs = dC
	bt = lY
	goto x
aV:
	gF = 2
	goto aU
H:
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(dx)
	dB = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = dB
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if gE != 61 {
		bs = dB
		bt = gE
		goto x
	}
	goto aV
eQ:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = ad
	m.StepsLeft = b - 1
	Fn14761(m, 8761194, c+320)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto b
dE:
	lW = 33
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(lW)
	gF = 1
	goto aU
dF:
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(dx)
	dy = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = dy
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if gC != 61 {
		bs = dy
		bt = gC
		goto x
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if lT&64 != 0 {
		goto eQ
	}
	goto aV
aH:
	s = s + 1
	goto dD
dG:
	bs = s
	bt = gD
	goto x
dH:
	e = s
	goto K
dI:
	if 4 < uint32((dA-9)&255) {
		e = s
		goto K
	}
	goto dJ
aW:
	ih = L + R
	mW = 0
	*(*uint8)(unsafe.Add(a, uint32(ih+d))) = uint8(mW)
	ii = ih - 32
	if 128 < uint32(ii) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(ii)
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if ij == 13 {
		goto eR
	}
	im = ij
eS:
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = ck
	if im&255 != 17 {
		E = ck
		goto j
	}
	in = d + 32
	m.StepsLeft = b - 1
	m0 = Fn24556(m, in)
	a = m.M
	b = m.StepsLeft
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if m1&12 != 0 {
		goto eT
	}
	io = 0
eU:
	m.StepsLeft = b - 1
	ah = Fn14762(m, in, m0, io)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m3 = Fn12176(m, ah)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if ip&64 != 0 {
		goto L
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	iq = m5 - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iq
	if iq != 0 {
		goto L
	}
	if ip&128 != 0 {
		goto eV
	}
	m.StepsLeft = b - 1
	Fn4986(m, ah)
	a = m.M
	b = m.StepsLeft
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
L:
	if m3 == 0 {
		goto b
	}
	E = ck
	goto j
aX:
	ck = gO
	goto aW
aY:
	ig = *(*int32)(unsafe.Add(a, uint32(c)+1596))
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = ig
	E = ig
	goto j
eC:
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	m.StepsLeft = b - 1
	nV = Fn46(m, e, c+1596)
	a = m.M
	b = m.StepsLeft
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	*(*float32)(unsafe.Add(a, uint32(d)+32)) = base.F32_demote_f64(nV)
	mV = *(*int32)(unsafe.Add(a, _consts[4]))
	if mV != 0 {
		E = e
		goto j
	}
	goto aY
eD:
	*(*int32)(unsafe.Add(a, _consts[4])) = 0
	m.StepsLeft = b - 1
	nU = Fn46(m, e, c+1596)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = nU
	mT = *(*int32)(unsafe.Add(a, _consts[4]))
	if mT == 0 {
		goto aY
	}
	E = e
	goto j
eE:
	o = -1
	dV = d + 32
	bC = 0
	bD = bC
	aT = 0
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 8 != bD {
		goto eX
	}
	switch int32(6) {
	case 0:
		goto eY
	default:
		bF = bC
	case 2:
		goto eZ
	case 6:
		goto e0
	}
M:
	if bF == 0 {
		k = o
		goto e
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if mD != 45 {
		k = o
		goto e
	}
	dX = d + 36
	bG = 0
	bH = bG
	aU = 0
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4 != bH {
		goto e2
	}
	switch int32(2) {
	case 0:
		goto e3
	default:
		bJ = bG
	case 2:
		goto e4
	case 6:
		goto e5
	}
N:
	if bJ == 0 {
		k = o
		goto e
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if mF != 45 {
		k = o
		goto e
	}
	dZ = d + 38
	bK = 0
	bL = bK
	aV = 0
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4 != bL {
		goto e7
	}
	switch int32(2) {
	case 0:
		goto e8
	default:
		bN = bK
	case 2:
		goto e9
	case 6:
		goto fa
	}
O:
	if bN == 0 {
		k = o
		goto e
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if mH != 45 {
		k = o
		goto e
	}
	d1 = d + 40
	bO = 0
	bP = bO
	aW = 0
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 != bP {
		goto fc
	}
	switch int32(0) {
	case 0:
		goto fd
	default:
		bR = bO
	case 2:
		goto fe
	case 6:
		goto ff
	}
P:
	if bR == 0 {
		k = o
		goto e
	}
	d3 = d + 41
	bS = 0
	bT = bS
	aX = 0
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 != bT {
		goto fh
	}
	switch int32(0) {
	case 0:
		goto fi
	default:
		bV = bS
	case 2:
		goto fj
	case 6:
		goto fk
	}
Q:
	if bV == 0 {
		k = o
		goto e
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+23)))
	if mK != 45 {
		k = o
		goto e
	}
	d5 = d + 42
	bW = 0
	bX = bW
	aY = 0
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 != bX {
		goto fm
	}
	switch int32(0) {
	case 0:
		goto fn
	default:
		bZ = bW
	case 2:
		goto fo
	case 6:
		goto fp
	}
R:
	if bZ == 0 {
		k = o
		goto e
	}
	d7 = d + 43
	b0 = 0
	b1 = b0
	aZ = 0
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 != b1 {
		goto fr
	}
	switch int32(0) {
	case 0:
		goto fs
	default:
		b3 = b0
	case 2:
		goto ft
	case 6:
		goto fu
	}
S:
	if b3 == 0 {
		k = o
		goto e
	}
	d9 = d + 44
	b4 = 0
	b5 = b4
	a0 = 0
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 != b5 {
		goto fw
	}
	switch int32(0) {
	case 0:
		goto fx
	default:
		b7 = b4
	case 2:
		goto fy
	case 6:
		goto fz
	}
T:
	if b7 == 0 {
		k = o
		goto e
	}
	eb = d + 45
	b8 = 0
	b9 = b8
	a1 = 0
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 != b9 {
		goto fB
	}
	switch int32(0) {
	case 0:
		goto fC
	default:
		cb = b8
	case 2:
		goto fD
	case 6:
		goto fE
	}
U:
	if cb == 0 {
		k = o
		goto e
	}
	ed = d + 46
	cc = 0
	cd = cc
	a2 = 0
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 != cd {
		goto fG
	}
	switch int32(0) {
	case 0:
		goto fH
	default:
		cf = cc
	case 2:
		goto fI
	case 6:
		goto fJ
	}
V:
	if cf == 0 {
		k = o
		goto e
	}
	ef = d + 47
	cg = 0
	ch = cg
	a3 = 0
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 != ch {
		goto fL
	}
	switch int32(0) {
	case 0:
		goto fM
	default:
		cj = cg
	case 2:
		goto fN
	case 6:
		goto fO
	}
W:
	k = cj - 1
e:
	if k == -1 {
		goto fP
	}
	ie = e + 36
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = ie
	E = ie
	goto j
aT:
	hy = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = hy
	m.StepsLeft = b - 1
	aS = Fn24537(m, e, c+1596, hy)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nT = Fn14818(m, l0, d, aS)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = nT
	hz = *(*int32)(unsafe.Add(a, uint32(c)+1596))
	if hz == e {
		goto fQ
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	hA = (dQ - 1) & 255
	if uint32(hA) <= 59 {
		goto fR
	}
	aI = -1
fS:
	if aI == -1 {
		goto fT
	}
	dR = e
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	hC = hB - 9
	hD = 0
	if base.B2i32(23 < uint32(hC))|base.B2i32(int32(1)<<(uint(hC)%32)&8388639 == hD) == hD {
		goto fV
	}
	if base.I32_popcnt(aI) != 1 {
		goto fW
	}
	switch base.I32_ctz(aI) {
	case 0:
		cJ = -256
		goto X
	case 1:
		goto fX
	case 2:
		goto fY
	case 3:
		goto aZ
	default:
	}
fW:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = aI
	mv = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn24512(m, mv, 8418348, c+192)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	goto D
eG:
	gJ = gI
	goto eH
c:
	*(*uint8)(unsafe.Add(a, uint32(gN))) = uint8(f)
	dE = g
	i = h
	R = L + R + 1
	gH = aD
	goto eF
Y:
	f = dP
	g = j
	h = 0
	goto c
a0:
	switch n - 92 {
	case 0, 2:
		f = n
		g = j
		h = i
		goto c
	case 1, 3, 4, 7, 8, 9:
		goto Z
	case 5:
		goto fZ
	case 6:
		goto f0
	case 10:
		goto f1
	default:
	}
	switch n - 110 {
	case 0:
		goto f2
	case 1, 2, 3, 5, 7, 9:
		goto Z
	case 4:
		goto f3
	case 6:
		goto f4
	case 8:
		goto f5
	case 10:
		goto f6
	default:
	}
	if n != 9 {
		goto f7
	}
	g0 = 9
	if i == 0 {
		dP = g0
		goto Y
	}
	g1 = 0
	m.StepsLeft = b - 1
	Fn14761(m, 8790321, g1)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	f = g0
	g = j
	h = g1
	goto c
eL:
	ck = gK
	goto aW
eO:
	ae = L + dE
	j = ae + 2
	gO = ae + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(gO))))
	bu = n - 32
	if 30 < uint32(bu) {
		goto a0
	}
	gP = int32(1) << (uint(bu) % 32)
	if gP&16711680 == 0 {
		goto f8
	}
	gS = 48
	gT = n - gS
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if gU&248 != gS {
		f = gT
		g = j
		h = i
		goto c
	}
	gV = 3
	gW = 48
	gX = gU + gT<<(uint(gV)%32) - gW
	gY = ae + gV
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	if gZ&248 != gW {
		f = gX
		g = gY
		h = i
		goto c
	}
	f = gZ + gX<<3 - 48
	g = ae + 4
	h = i
	goto c
eJ:
	gM = base.B2i32(uint32(gL) <= 23)
	goto eK
eM:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = e
	m.StepsLeft = b - 1
	Fn14794(m, l0, 0, 9005842, c+240)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	goto w
eN:
	dF = aD + 1
	goto eP
f8:
	if gP&1879048259 != 0 {
		f = n
		g = j
		h = i
		goto c
	}
	if bu != 14 {
		goto a0
	}
	gQ = 46
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.B2i32(i == 0)|(base.B2i32(l5 != 17)|aD) != 0 {
		dP = gQ
		goto Y
	}
	gR = 0
	m.StepsLeft = b - 1
	Fn14761(m, 8792623, gR)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	f = gQ
	g = j
	h = gR
	goto c
f6:
	af = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	hq = af & 255
	if uint32(hq) <= 127 {
		goto f9
	}
	hs = -1
ga:
	aH = hs
a1:
	if aH < 0 {
		goto gb
	}
	ht = ae + 3
	ag = int32(*(*int8)(unsafe.Add(a, uint32(ht))))
	hu = ag & 255
	if uint32(hu) <= 127 {
		goto gc
	}
	hw = -1
gd:
	bz = hw
a2:
	if bz < 0 {
		f = aH
		g = ht
		h = i
		goto c
	}
	hx = 4
	f = bz + aH<<(uint(hx)%32)
	g = ae + hx
	h = i
	goto c
f5:
	f = 11
	g = j
	h = i
	goto c
f4:
	f = 9
	g = j
	h = i
	goto c
f3:
	f = 13
	g = j
	h = i
	goto c
f2:
	f = 10
	g = j
	h = i
	goto c
f1:
	f = 12
	g = j
	h = i
	goto c
f0:
	f = 8
	g = j
	h = i
	goto c
fZ:
	f = 7
	g = j
	h = i
	goto c
Z:
	if i == 0 {
		dP = n
		goto Y
	}
	y = base.I32_extend8_s(n)
	if uint32(bu&255) <= 94 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = y
	m.StepsLeft = b - 1
	Fn14761(m, 8571530, c+272)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	f = n
	g = j
	h = 1
	goto c
f7:
	if n != 0 {
		goto Z
	}
	if i == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn14761(m, 8695986, 0)
	a = m.M
	b = m.StepsLeft
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	goto aX
ge:
	dG = 1
	l9 = 9027499
	ma = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if ma == y&255 {
		goto gf
	}
	g2 = 6
	g3 = 9027500
	g4 = y & 255
	mb = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if base.B2i32(g4 == mb)|0 == 0 {
		goto gg
	}
	g9 = g3
	dJ = g2
gh:
	if dJ == 0 {
		goto gi
	}
	dK = g9
	dL = dJ
a3:
	bw = dK
	ha = dL
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if y&255 == md {
		goto gk
	}
	hb = 1
	hc = ha - hb
	if hc != 0 {
		bw = bw + hb
		ha = hc
		goto gj
	}
gi:
	hd = 0
gl:
	if hd != 0 {
		f = n
		g = j
		h = dG
		goto c
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if me == 17 {
		goto gm
	}
gn:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = y
	m.StepsLeft = b - 1
	Fn14761(m, 9012437, c+256)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	f = n
	g = j
	h = dG
	goto c
gf:
	dK = l9
	dL = 7
	goto a3
gg:
	bv = g3
	dH = g2
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bv)))
	g5 = mc ^ g4*16843009
	g6 = -2139062144
	if (16843008-g5|g5)&g6 != g6 {
		dK = bv
		dL = dH
		goto a3
	}
	g7 = 4
	g8 = bv + g7
	dI = dH - g7
	if 3 < uint32(dI) {
		bv = g8
		dH = dI
		goto gp
	}
	g9 = g8
	dJ = dI
	goto gh
gk:
	hd = bw
	goto gl
gm:
	mf = 8389085
	mg = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if mg == y&255 {
		goto gq
	}
	mh = 8389086
	mi = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if mi == y&255 {
		aF = mh
		aG = 12
		goto y
	}
	mj = 8389087
	mk = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mk == y&255 {
		aF = mj
		aG = 11
		goto y
	}
	he = 10
	hf = 8389088
	hg = y & 255
	ml = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if base.B2i32(hg == ml)|0 == 0 {
		goto gr
	}
	hl = hf
	dO = he
gs:
	if dO == 0 {
		goto gt
	}
	aF = hl
	aG = dO
y:
	by = aF
	hm = aG
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if y&255 == mn {
		goto gv
	}
	hn = 1
	ho = hm - hn
	if ho != 0 {
		by = by + hn
		hm = ho
		goto gu
	}
gt:
	hp = 0
gw:
	if hp != 0 {
		f = n
		g = j
		h = dG
		goto c
	}
	goto gn
gq:
	aF = mf
	aG = 13
	goto y
gr:
	bx = hf
	dM = he
gx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = *(*int32)(unsafe.Add(a, uint32(bx)))
	hh = mm ^ hg*16843009
	hi = -2139062144
	if (16843008-hh|hh)&hi != hi {
		aF = bx
		aG = dM
		goto y
	}
	hj = 4
	hk = bx + hj
	dN = dM - hj
	if 3 < uint32(dN) {
		bx = hk
		dM = dN
		goto gx
	}
	hl = hk
	dO = dN
	goto gs
gv:
	hp = by
	goto gw
f9:
	if uint32(hq-48) <= 9 {
		goto gy
	}
	if uint32(af-97) <= 5 {
		goto gz
	}
	if 6 <= uint32(af-65) {
		goto gA
	}
	hr = af - 55
gB:
	hs = hr
	goto ga
gy:
	aH = af - 48
	goto a1
gz:
	aH = af - 87
	goto a1
gA:
	hr = -1
	goto gB
gb:
	f = 120
	g = j
	h = i
	goto c
gc:
	if uint32(hu-48) <= 9 {
		goto gC
	}
	if uint32(ag-97) <= 5 {
		goto gD
	}
	if 6 <= uint32(ag-65) {
		goto gE
	}
	hv = ag - 55
gF:
	hw = hv
	goto gd
gC:
	bz = ag - 48
	goto a2
gD:
	bz = ag - 87
	goto a2
gE:
	hv = -1
	goto gF
fQ:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = e
	m.StepsLeft = b - 1
	Fn14761(m, 9005267, c+160)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	goto b
fR:
	mt = *(*int32)(unsafe.Add(a, uint32(hA<<2)+uint32(_consts[17])))
	aI = mt
	goto fS
fT:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = dQ*28 + 22139808
	m.StepsLeft = b - 1
	Fn14761(m, 9005203, c+176)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto b
fV:
	dR = dR + 1
	goto fU
aZ:
	my = *(*int32)(unsafe.Add(a, _consts[4]))
	if my != 0 {
		E = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = hz
	hE = c + 1592
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	dS = int32(*(*int8)(unsafe.Add(a, uint32(hF))))
	if uint32((dS-65)&255) <= 25 {
		goto gG
	}
	hG = dS
gH:
	bA = base.B2i32(hG == 117) + hF
	dT = int32(*(*int8)(unsafe.Add(a, uint32(bA))))
	if uint32((dT-65)&255) <= 25 {
		goto gI
	}
	bB = dT
gJ:
	if uint32(bB-98) < 2 {
		goto a4
	}
	switch bB - 104 {
	case 0, 4:
		goto a4
	case 1, 2, 3:
		dU = bA
		goto a5
	default:
	}
	if bB != 115 {
		dU = bA
		goto a5
	}
a4:
	dU = bA + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(hE))) = dU
	mB = *(*int32)(unsafe.Add(a, uint32(c)+1592))
	E = mB
	goto j
X:
	if hB == 45 {
		goto gK
	}
	js = aS
gL:
	if aS != -1 {
		goto gM
	}
	cK = aS
gN:
	if base.B2i32(uint64(cJ) <= uint64(cK))|base.B2i32(cK&cJ == 0) != 0 {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dQ*28 + 22139808
	m.StepsLeft = b - 1
	Fn14761(m, 8410571, c+208)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto b
fX:
	cJ = -65536
	goto X
fY:
	cJ = -4294967296
	goto X
gK:
	js = 0 - aS
	goto gL
gM:
	cK = js
	goto gN
gG:
	m.StepsLeft = b - 1
	mz = Fn24442(m, dS)
	a = m.M
	b = m.StepsLeft
	hG = mz
	goto gH
gI:
	m.StepsLeft = b - 1
	mA = Fn24442(m, dT)
	a = m.M
	b = m.StepsLeft
	bB = mA
	goto gJ
a6:
	if dW == 0 {
		bF = bC
		goto M
	}
	hJ = dW - 57399920
	if hJ == -1 {
		bF = bC
		goto M
	}
	bD = bD + 1
	aT = base.I64_extend_i32_u(hJ) | aT<<4
	goto eW
a7:
	dW = 0
	goto a6
eX:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e+bD))))
	if uint32((bE-65)&255) <= 25 {
		goto gO
	}
	if bE == 0 {
		goto a7
	}
	hI = bE
gP:
	m.StepsLeft = b - 1
	mC = Fn24547(m, 57399920, hI)
	a = m.M
	b = m.StepsLeft
	dW = mC
	goto a6
gO:
	m.StepsLeft = b - 1
	hH = Fn24442(m, bE)
	a = m.M
	b = m.StepsLeft
	if hH&255 != 0 {
		hI = hH
		goto gP
	}
	goto a7
aa:
	bF = 1
	goto M
eY:
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(aT)
	goto aa
eZ:
	*(*uint16)(unsafe.Add(a, uint32(dV))) = uint16(aT)
	goto aa
e0:
	*(*uint32)(unsafe.Add(a, uint32(dV))) = uint32(aT)
	goto aa
a8:
	if dY == 0 {
		bJ = bG
		goto N
	}
	hM = dY - 57399920
	if hM == -1 {
		bJ = bG
		goto N
	}
	bH = bH + 1
	aU = base.I64_extend_i32_u(hM) | aU<<4
	goto e1
a9:
	dY = 0
	goto a8
e2:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e+9+bH))))
	if uint32((bI-65)&255) <= 25 {
		goto gQ
	}
	if bI == 0 {
		goto a9
	}
	hL = bI
gR:
	m.StepsLeft = b - 1
	mE = Fn24547(m, 57399920, hL)
	a = m.M
	b = m.StepsLeft
	dY = mE
	goto a8
gQ:
	m.StepsLeft = b - 1
	hK = Fn24442(m, bI)
	a = m.M
	b = m.StepsLeft
	if hK&255 != 0 {
		hL = hK
		goto gR
	}
	goto a9
ab:
	bJ = 1
	goto N
e3:
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(aU)
	goto ab
e4:
	*(*uint16)(unsafe.Add(a, uint32(dX))) = uint16(aU)
	goto ab
e5:
	*(*uint32)(unsafe.Add(a, uint32(dX))) = uint32(aU)
	goto ab
ba:
	if d0 == 0 {
		bN = bK
		goto O
	}
	hP = d0 - 57399920
	if hP == -1 {
		bN = bK
		goto O
	}
	bL = bL + 1
	aV = base.I64_extend_i32_u(hP) | aV<<4
	goto e6
bb:
	d0 = 0
	goto ba
e7:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e+14+bL))))
	if uint32((bM-65)&255) <= 25 {
		goto gS
	}
	if bM == 0 {
		goto bb
	}
	hO = bM
gT:
	m.StepsLeft = b - 1
	mG = Fn24547(m, 57399920, hO)
	a = m.M
	b = m.StepsLeft
	d0 = mG
	goto ba
gS:
	m.StepsLeft = b - 1
	hN = Fn24442(m, bM)
	a = m.M
	b = m.StepsLeft
	if hN&255 != 0 {
		hO = hN
		goto gT
	}
	goto bb
ac:
	bN = 1
	goto O
e8:
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(aV)
	goto ac
e9:
	*(*uint16)(unsafe.Add(a, uint32(dZ))) = uint16(aV)
	goto ac
fa:
	*(*uint32)(unsafe.Add(a, uint32(dZ))) = uint32(aV)
	goto ac
bc:
	if d2 == 0 {
		bR = bO
		goto P
	}
	hS = d2 - 57399920
	if hS == -1 {
		bR = bO
		goto P
	}
	bP = bP + 1
	aW = base.I64_extend_i32_u(hS) | aW<<4
	goto fb
bd:
	d2 = 0
	goto bc
fc:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+19+bP))))
	if uint32((bQ-65)&255) <= 25 {
		goto gU
	}
	if bQ == 0 {
		goto bd
	}
	hR = bQ
gV:
	m.StepsLeft = b - 1
	mI = Fn24547(m, 57399920, hR)
	a = m.M
	b = m.StepsLeft
	d2 = mI
	goto bc
gU:
	m.StepsLeft = b - 1
	hQ = Fn24442(m, bQ)
	a = m.M
	b = m.StepsLeft
	if hQ&255 != 0 {
		hR = hQ
		goto gV
	}
	goto bd
ad:
	bR = 1
	goto P
fd:
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(aW)
	goto ad
fe:
	*(*uint16)(unsafe.Add(a, uint32(d1))) = uint16(aW)
	goto ad
ff:
	*(*uint32)(unsafe.Add(a, uint32(d1))) = uint32(aW)
	goto ad
be:
	if d4 == 0 {
		bV = bS
		goto Q
	}
	hV = d4 - 57399920
	if hV == -1 {
		bV = bS
		goto Q
	}
	bT = bT + 1
	aX = base.I64_extend_i32_u(hV) | aX<<4
	goto fg
bf:
	d4 = 0
	goto be
fh:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e+21+bT))))
	if uint32((bU-65)&255) <= 25 {
		goto gW
	}
	if bU == 0 {
		goto bf
	}
	hU = bU
gX:
	m.StepsLeft = b - 1
	mJ = Fn24547(m, 57399920, hU)
	a = m.M
	b = m.StepsLeft
	d4 = mJ
	goto be
gW:
	m.StepsLeft = b - 1
	hT = Fn24442(m, bU)
	a = m.M
	b = m.StepsLeft
	if hT&255 != 0 {
		hU = hT
		goto gX
	}
	goto bf
ae:
	bV = 1
	goto Q
fi:
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(aX)
	goto ae
fj:
	*(*uint16)(unsafe.Add(a, uint32(d3))) = uint16(aX)
	goto ae
fk:
	*(*uint32)(unsafe.Add(a, uint32(d3))) = uint32(aX)
	goto ae
bg:
	if d6 == 0 {
		bZ = bW
		goto R
	}
	hY = d6 - 57399920
	if hY == -1 {
		bZ = bW
		goto R
	}
	bX = bX + 1
	aY = base.I64_extend_i32_u(hY) | aY<<4
	goto fl
bh:
	d6 = 0
	goto bg
fm:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e+24+bX))))
	if uint32((bY-65)&255) <= 25 {
		goto gY
	}
	if bY == 0 {
		goto bh
	}
	hX = bY
gZ:
	m.StepsLeft = b - 1
	mL = Fn24547(m, 57399920, hX)
	a = m.M
	b = m.StepsLeft
	d6 = mL
	goto bg
gY:
	m.StepsLeft = b - 1
	hW = Fn24442(m, bY)
	a = m.M
	b = m.StepsLeft
	if hW&255 != 0 {
		hX = hW
		goto gZ
	}
	goto bh
af:
	bZ = 1
	goto R
fn:
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(aY)
	goto af
fo:
	*(*uint16)(unsafe.Add(a, uint32(d5))) = uint16(aY)
	goto af
fp:
	*(*uint32)(unsafe.Add(a, uint32(d5))) = uint32(aY)
	goto af
bi:
	if d8 == 0 {
		b3 = b0
		goto S
	}
	h1 = d8 - 57399920
	if h1 == -1 {
		b3 = b0
		goto S
	}
	b1 = b1 + 1
	aZ = base.I64_extend_i32_u(h1) | aZ<<4
	goto fq
bj:
	d8 = 0
	goto bi
fr:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+26+b1))))
	if uint32((b2-65)&255) <= 25 {
		goto g0
	}
	if b2 == 0 {
		goto bj
	}
	h0 = b2
g1:
	m.StepsLeft = b - 1
	mM = Fn24547(m, 57399920, h0)
	a = m.M
	b = m.StepsLeft
	d8 = mM
	goto bi
g0:
	m.StepsLeft = b - 1
	hZ = Fn24442(m, b2)
	a = m.M
	b = m.StepsLeft
	if hZ&255 != 0 {
		h0 = hZ
		goto g1
	}
	goto bj
ag:
	b3 = 1
	goto S
fs:
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(aZ)
	goto ag
ft:
	*(*uint16)(unsafe.Add(a, uint32(d7))) = uint16(aZ)
	goto ag
fu:
	*(*uint32)(unsafe.Add(a, uint32(d7))) = uint32(aZ)
	goto ag
bk:
	if ea == 0 {
		b7 = b4
		goto T
	}
	h4 = ea - 57399920
	if h4 == -1 {
		b7 = b4
		goto T
	}
	b5 = b5 + 1
	a0 = base.I64_extend_i32_u(h4) | a0<<4
	goto fv
bl:
	ea = 0
	goto bk
fw:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e+28+b5))))
	if uint32((b6-65)&255) <= 25 {
		goto g2
	}
	if b6 == 0 {
		goto bl
	}
	h3 = b6
g3:
	m.StepsLeft = b - 1
	mN = Fn24547(m, 57399920, h3)
	a = m.M
	b = m.StepsLeft
	ea = mN
	goto bk
g2:
	m.StepsLeft = b - 1
	h2 = Fn24442(m, b6)
	a = m.M
	b = m.StepsLeft
	if h2&255 != 0 {
		h3 = h2
		goto g3
	}
	goto bl
ah:
	b7 = 1
	goto T
fx:
	*(*uint8)(unsafe.Add(a, uint32(d9))) = uint8(a0)
	goto ah
fy:
	*(*uint16)(unsafe.Add(a, uint32(d9))) = uint16(a0)
	goto ah
fz:
	*(*uint32)(unsafe.Add(a, uint32(d9))) = uint32(a0)
	goto ah
bm:
	if ec == 0 {
		cb = b8
		goto U
	}
	h7 = ec - 57399920
	if h7 == -1 {
		cb = b8
		goto U
	}
	b9 = b9 + 1
	a1 = base.I64_extend_i32_u(h7) | a1<<4
	goto fA
bn:
	ec = 0
	goto bm
fB:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e+30+b9))))
	if uint32((ca-65)&255) <= 25 {
		goto g4
	}
	if ca == 0 {
		goto bn
	}
	h6 = ca
g5:
	m.StepsLeft = b - 1
	mO = Fn24547(m, 57399920, h6)
	a = m.M
	b = m.StepsLeft
	ec = mO
	goto bm
g4:
	m.StepsLeft = b - 1
	h5 = Fn24442(m, ca)
	a = m.M
	b = m.StepsLeft
	if h5&255 != 0 {
		h6 = h5
		goto g5
	}
	goto bn
ai:
	cb = 1
	goto U
fC:
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(a1)
	goto ai
fD:
	*(*uint16)(unsafe.Add(a, uint32(eb))) = uint16(a1)
	goto ai
fE:
	*(*uint32)(unsafe.Add(a, uint32(eb))) = uint32(a1)
	goto ai
bo:
	if ee == 0 {
		cf = cc
		goto V
	}
	ia = ee - 57399920
	if ia == -1 {
		cf = cc
		goto V
	}
	cd = cd + 1
	a2 = base.I64_extend_i32_u(ia) | a2<<4
	goto fF
bp:
	ee = 0
	goto bo
fG:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e+32+cd))))
	if uint32((ce-65)&255) <= 25 {
		goto g6
	}
	if ce == 0 {
		goto bp
	}
	h9 = ce
g7:
	m.StepsLeft = b - 1
	mP = Fn24547(m, 57399920, h9)
	a = m.M
	b = m.StepsLeft
	ee = mP
	goto bo
g6:
	m.StepsLeft = b - 1
	h8 = Fn24442(m, ce)
	a = m.M
	b = m.StepsLeft
	if h8&255 != 0 {
		h9 = h8
		goto g7
	}
	goto bp
aj:
	cf = 1
	goto V
fH:
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(a2)
	goto aj
fI:
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(a2)
	goto aj
fJ:
	*(*uint32)(unsafe.Add(a, uint32(ed))) = uint32(a2)
	goto aj
bq:
	if eg == 0 {
		cj = cg
		goto W
	}
	id = eg - 57399920
	if id == -1 {
		cj = cg
		goto W
	}
	ch = ch + 1
	a3 = base.I64_extend_i32_u(id) | a3<<4
	goto fK
br:
	eg = 0
	goto bq
fL:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(e+34+ch))))
	if uint32((ci-65)&255) <= 25 {
		goto g8
	}
	if ci == 0 {
		goto br
	}
	ic = ci
g9:
	m.StepsLeft = b - 1
	mQ = Fn24547(m, 57399920, ic)
	a = m.M
	b = m.StepsLeft
	eg = mQ
	goto bq
g8:
	m.StepsLeft = b - 1
	ib = Fn24442(m, ci)
	a = m.M
	b = m.StepsLeft
	if ib&255 != 0 {
		ic = ib
		goto g9
	}
	goto br
ak:
	cj = 1
	goto W
fM:
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(a3)
	goto ak
fN:
	*(*uint16)(unsafe.Add(a, uint32(ef))) = uint16(a3)
	goto ak
fO:
	*(*uint32)(unsafe.Add(a, uint32(ef))) = uint32(a3)
	goto ak
fP:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = e
	m.StepsLeft = b - 1
	Fn14761(m, 9005779, c+288)
	a = m.M
	b = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto b
eR:
	m.StepsLeft = b - 1
	ik = Fn14820(m, l0, d)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if ik == -1 {
		goto w
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	il = ik + mY
	if 128 < uint32(il) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(il)
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	im = mZ
	goto eS
eT:
	io = 8
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn24569(m, ah)
	a = m.M
	b = m.StepsLeft
	goto L
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = z
	aJ = z
	goto I
dL:
	it = z + 1
	*(*int32)(unsafe.Add(a, uint32(c)+1592)) = it
	na = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	nb = na | 16
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(nb)
	aJ = it
	goto I
aJ:
	z = z + 1
	goto dK
dO:
	aL = d + 161
	ej = 62
	if (aL^l1)&3 != 0 {
		goto ha
	}
	iv = 0
	if base.B2i32(l1&3 == iv)|0 == iv {
		goto hb
	}
	N = l1
	S = ej
	aM = 1
	T = aL
z:
	if aM == 0 {
		cv = N
		cw = T
		goto al
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if base.B2i32(nd == 0)|base.B2i32(uint32(S) < 4) != 0 {
		cq = N
		cr = T
		cs = S
		goto bs
	}
	co = N
	cp = T
	en = S
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = *(*int32)(unsafe.Add(a, uint32(co)))
	iE = -2139062144
	if (16843008-eo|eo)&iE != iE {
		aj = co
		ak = cp
		al = en
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eo
	ep = 4
	iF = cp + ep
	iG = co + ep
	eq = en - ep
	if 3 < uint32(eq) {
		co = iG
		cp = iF
		en = eq
		goto hc
	}
	cq = iG
	cr = iF
	cs = eq
bs:
	if cs == 0 {
		cv = cq
		cw = cr
		goto al
	}
	aj = cq
	ak = cr
	al = cs
s:
	ct = aj
	cu = ak
	iH = al
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(iI)
	if iI == 0 {
		cv = ct
		cw = cu
		goto al
	}
	er = 1
	iJ = cu + er
	iK = ct + er
	iL = iH - er
	if iL != 0 {
		ct = iK
		cu = iJ
		iH = iL
		goto hd
	}
	cv = iK
	cw = iJ
al:
	ne = 0
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(ne)
	m.StepsLeft = b - 1
	nf = Fn24556(m, cv)
	a = m.M
	b = m.StepsLeft
	goto dP
ha:
	cq = l1
	cr = aL
	cs = ej
	goto bs
hb:
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(iw)
	if iw == 0 {
		goto he
	}
	ix = 61
	ek = d + 162
	cl = l1 + 1
	if base.B2i32(cl&3 == 0)|0 != 0 {
		N = cl
		S = ix
		aM = 1
		T = ek
		goto z
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	*(*uint8)(unsafe.Add(a, uint32(ek))) = uint8(iy)
	if iy == 0 {
		aj = cl
		ak = ek
		al = ix
		goto s
	}
	iz = 60
	el = d + 163
	cm = l1 + 2
	if base.B2i32(cm&3 == 0)|0 != 0 {
		N = cm
		S = iz
		aM = 1
		T = el
		goto z
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(iA)
	if iA == 0 {
		aj = cm
		ak = el
		al = iz
		goto s
	}
	iB = 59
	iC = 3
	em = d + 164
	cn = l1 + iC
	if base.B2i32(cn&iC == 0)|0 != 0 {
		N = cn
		S = iB
		aM = 1
		T = em
		goto z
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(iD)
	if iD == 0 {
		aj = cn
		ak = em
		al = iB
		goto s
	}
	N = l1 + 4
	S = 58
	aM = 1
	T = d + 165
	goto z
he:
	aj = l1
	ak = aL
	al = ej
	goto s
f:
	nI = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = nI
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = t
	m.StepsLeft = b - 1
	Fn14761(m, 9005290, c+80)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	goto b
J:
	nH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(nH)
	F = v
	goto i
dR:
	et = 1
	U = U + et
	es = es + et
	cx = cx + et
	goto dQ
dS:
	m.StepsLeft = b - 1
	Fn14761(m, 8498008, 0)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	goto b
dT:
	nk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = nk
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	m.StepsLeft = b - 1
	Fn14761(m, 9005344, c - -64)
	a = m.M
	b = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto b
dU:
	t = 8805058
	goto f
p:
	jq = aO
	eS = cx
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = jq & 255
	if jr == 0 {
		goto J
	}
	if jr == 37 {
		goto hg
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(eS))))
	jq = nG
	eS = eS + 1
	goto hf
bt:
	ji = 0
	eI = eu
	eJ = cz
	eL = ji
	eN = ji
	eH = eI
	cF = eJ
	eK = eL
	eM = eN
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((cF-48)&255) <= 9 {
		goto hi
	}
	jl = 8646461
	if base.B2i32(5 < uint32(eK))|base.B2i32(1024 < uint32(eM)) != 0 {
		t = jl
		goto f
	}
	jm = 0
	eO = eH
	eP = jm
	eQ = jm
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = eO + base.B2i32(cF&255 == 46)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if uint32((cG-48)&255) <= 9 {
		goto hk
	}
	if base.B2i32(5 < uint32(eP))|base.B2i32(1024 < uint32(eQ)) != 0 {
		t = jl
		goto f
	}
	if iT == 0 {
		goto hl
	}
	jp = cG
hm:
	cH = 8753404
	cI = jp & 255
	switch cI - 99 {
	case 0:
		goto hn
	case 1, 6:
		goto p
	case 2, 3, 4, 5:
		t = cH
		goto f
	default:
	}
	switch cI - 117 {
	case 0, 3:
		goto p
	case 1, 2:
		t = cH
		goto f
	default:
	}
	if base.B2i32(cI == 111)|base.B2i32(cI == 88) != 0 {
		goto p
	}
	t = cH
	goto f
bu:
	t = 8753404
	goto f
ho:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aN
	nz = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	Fn24512(m, nz, 8798559, c+128)
	a = m.M
	b = m.StepsLeft
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	goto D
dW:
	jf = base.B2i32(aO == 45)
	eC = es
	eD = cx + jf
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = 1
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(eC+jf+eE))))
	if uint32((eF-48)&255) < 10 {
		eC = eC + eE
		eD = eD + eE
		goto hp
	}
	if eF&255 == 46 {
		goto hq
	}
	jh = eF
hr:
	if jh&255 != 115 {
		goto bu
	}
	goto p
dX:
	i8 = 0
	i9 = base.B2i32(aO == 45)
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(U+i9))))
	ja = U + (i9 + base.B2i32(nw == 46))
	cC = i8
	ey = i8
	ez = ja
hs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(cC+ja))))
	if uint32((eA-48)&255) <= 9 {
		goto ht
	}
	jc = 8646461
	if base.B2i32(5 < uint32(cC))|base.B2i32(1024 < uint32(ey)) != 0 {
		t = jc
		goto f
	}
	jd = 0
	cD = jd
	eB = jd
hu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+(ez+base.B2i32(eA == 46))))))
	if uint32((cE-48)&255) <= 9 {
		goto hv
	}
	if base.B2i32(5 < uint32(cD))|base.B2i32(1024 < uint32(eB)) != 0 {
		t = jc
		goto f
	}
	je = 3
	if base.B2i32(uint32(cE-69) < uint32(je))|base.B2i32(uint32(cE-101) < uint32(je)) != 0 {
		goto p
	}
	goto bu
aL:
	eu = U
	cz = aO
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cz&255 == 0 {
		goto bt
	}
	nm = 9014445
	aP = base.I32_extend8_s(cz)
	nn = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if nn == aP&255 {
		goto hx
	}
	no = 9014446
	np = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	if np == aP&255 {
		aQ = no
		aR = 4
		goto A
	}
	nq = 9014447
	nr = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if nr == aP&255 {
		aQ = nq
		aR = 3
		goto A
	}
	iV = 2
	iW = 9014448
	iX = aP & 255
	ns = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if base.B2i32(iX == ns)|1 == 0 {
		goto hy
	}
	i2 = iW
	ex = iV
hz:
	if ex == 0 {
		goto hA
	}
	aQ = i2
	aR = ex
A:
	cB = aQ
	i3 = aR
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if aP&255 == nu {
		goto hC
	}
	i4 = 1
	i5 = i3 - i4
	if i5 != 0 {
		cB = cB + i4
		i3 = i5
		goto hB
	}
hA:
	i6 = 0
hD:
	if i6 == 0 {
		goto bt
	}
	i7 = eu + 1
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(i7))))
	eu = i7
	cz = nv
	goto hw
dV:
	iQ = 1
	iR = aN - iQ
	iS = iR & 255
	if base.B2i32(41 <= uint32(iS))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(1924149544651))>>(uint(base.I64_extend_i32_u(iR))%64)))&iQ == 0) != 0 {
		goto ho
	}
	iT = 1
	iU = base.B2i32(iS == 0)
	goto aL
hx:
	aQ = nm
	aR = 5
	goto A
hy:
	cA = iW
	ev = iV
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = *(*int32)(unsafe.Add(a, uint32(cA)))
	iY = nt ^ iX*16843009
	iZ = -2139062144
	if (16843008-iY|iY)&iZ != iZ {
		aQ = cA
		aR = ev
		goto A
	}
	i0 = 4
	i1 = cA + i0
	ew = ev - i0
	if 3 < uint32(ew) {
		cA = i1
		ev = ew
		goto hE
	}
	i2 = i1
	ex = ew
	goto hz
hC:
	i6 = cB
	goto hD
ht:
	jb = 1
	cC = cC + jb
	ey = ey*10 + eA - 48
	ez = ez + jb
	goto hs
hv:
	cD = cD + 1
	eB = eB*10 + cE - 48
	goto hu
hq:
	eG = eD
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if uint32((jg-48)&255) < 10 {
		eG = eG + 1
		goto hF
	}
	jh = jg
	goto hr
hi:
	jj = 1
	jk = eH + jj
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	eI = jk
	eJ = nB
	eL = eK + jj
	eN = eM*10 + cF&255 - 48
	eH = eI
	cF = eJ
	eK = eL
	eM = eN
	goto hh
hk:
	jn = 1
	eO = eO + jn
	eP = eP + jn
	eQ = eQ*10 + cG - 48
	goto hj
hl:
	jo = 8753404
	if cG != 108 {
		t = jo
		goto f
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(eR+1))))
	if nC != 108 {
		t = jo
		goto f
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(eR+2))))
	jp = nD
	goto hm
hn:
	if iU == 0 {
		t = cH
		goto f
	}
	goto p
hg:
	nE = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = nE
	m.StepsLeft = b - 1
	Fn14761(m, 9005392, c+112)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	oS = Fn16532(m, o+40, fK)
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
	pb = Fn16532(m, ah+-36, cG)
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
	Fn16620(m, d, i, i, t, j, f)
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
	Fn16533(m, hi)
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
	Fn16533(m, oA)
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
	oE = Fn16525(m, l0, t)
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
	oP = Fn16525(m, y, 1)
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
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o8)>>(uint(cD)%32)))+uint32(_consts[23]))))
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
	hv = Fn16699(m, i+hu, hu+j, hm, I, v)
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
	ip = Fn16692(m, i, j, f, 0, 10354, ah+-32, k)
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
	jC = Fn16701(m, l, e, ag, i, j, h, k)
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
	Fn16533(m, jD)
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
	hj = Fn16701(m, l, e, ag, i, j, f, d)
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
	Fn16533(m, hk)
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
	pq = Fn16690(m, I, aY+hv, i, j, aY, v)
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
	Fn16533(m, iq)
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
	ix = Fn16699(m, i+iw, iw+j, ir, O, v)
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
	jx = Fn16692(m, i, j, au, 0, 10354, ah+-32, k)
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
	iy = Fn16690(m, O, a7+ix, i, j, a7, v)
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
	p2 = Fn16566(m, R, v, p, iT, df)
	a = m.M
	b = m.StepsLeft
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	p6 = Fn16566(m, d, g, p, p4, p5)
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
	qi = Fn16566(m, R, g, p, jb, do)
	a = m.M
	b = m.StepsLeft
	qj = m.ExcPending
	if qj != 0 {
		goto a
	}
	qk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ql = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	qm = Fn16566(m, g, v, p, qk, ql)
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
	pW = Fn16566(m, R, iT, df, v, p)
	a = m.M
	b = m.StepsLeft
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	pY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	p0 = Fn16566(m, d, pY, pZ, g, p)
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
	qc = Fn16566(m, R, jb, do, g, p)
	a = m.M
	b = m.StepsLeft
	qd = m.ExcPending
	if qd != 0 {
		goto a
	}
	qe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	qg = Fn16566(m, g, qe, qf, v, p)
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
	Fn16533(m, jy)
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
	q = Fn16701(m, l, k, ah+-60, w, lC, h, w+h<<3)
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
	rh = Fn16566(m, x, k, bH, i, ek)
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
	Fn16651(m, w, x, bS, j, bU)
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
	rv = Fn16566(m, e, k, bW, g, ar)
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
	Fn16533(m, nI)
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
	Fn16533(m, kS)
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
	rf = Fn16566(m, x, i, aD, k, bH)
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
	rt = Fn16566(m, e, g, ar, k, bW)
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
	rB = Fn16566(m, g, w, am, d, aC)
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
	rL = Fn16528(m, e, g, e, s)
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
	rz = Fn16566(m, g, d, aC, w, am)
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
	rE = Fn16528(m, e, e, g, u)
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
	Fn16594(m, b2, o+4, ao)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16530(m, b2, o+16, b2)
	a = m.M
	b = m.StepsLeft
	rV = m.ExcPending
	if rV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16652(m, as, b2, cc)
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
	rY = Fn16525(m, y, aE)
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
	sa = Fn16525(m, l0, r)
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
func Fn17064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ax, ev, cV, v, H, I, E, C, J, b, cn, bw, cW, bx, by, bz int32
	var bA, bB, bC, bD, bE, co, bF, bG, bH, bI, bJ, bK, cX, z, cY, cZ int32
	var c0, ew, c1, ex, ey, cp, c2, c3, u, B, av, cq, aS, bL, cr, bl int32
	var k, t, s, d, e, f, g, l, h, i, n, q, r, j, o, p int32
	var L, w, F, y, D, A, G, K, U, aw, aT, ez, bM, eA, c4, bN int32
	var c5, eB, bO, eC, c6, c7, c8, c9, bP, da, eD, bQ, eE, db, cs, eF int32
	var eG, eH, eI, bR, eJ, eK, eL, dc, aZ, ct, bm, bd, bS, dd, de, eM int32
	var cu, bT, eN, df, eO, dg, dh, di, eP, bU, eQ, dj, dk, eR, bV, eS int32
	var dl, dm, dn, eT, eU, eV, eW, eX, do, dp, eY, eZ, e0, dq, e1, bW int32
	var e2, dr, ds, dt, du, dv, dw, bX, e3, dx, e4, e5, bY, bZ, bn, dy int32
	var a0, e6, aR, aU, bo, cv, b0, dz, dA, cw, b1, e7, dB, e8, dC, dD int32
	var dE, dF, dG, be, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, e9, dR int32
	var dS, dT, dU, fa, dV, dW, dX, dY, dZ, fb, cx, ay, az, aW, d0, fc int32
	var b2, fd, d1, bp, fe, d2, ff, d3, d4, fg, cy, aQ, fh, fi, d5, fj int32
	var b3, fk, cz, aV, aX, aY, b4, fl, fm, d6, d7, cA, fn, fo, fp, fq int32
	var fr, fs, ft, d8, fu, fv, fw, fx, fy, fz, bq, br, bs, bt, bu, bv int32
	var bf, bg, bh, bi, bj, bk, d9, ea, fA, fB, fC, cB, cC, fD, fE, eb int32
	var fF, b5, fG, ec, ed, ee, ef, eg, eh, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, cP, cQ, ei, ej, ek, el, em, en, aO, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aP, fH, b6, b7, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, eo, cR, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, ep, fI, N, O, P, Q, R, S, x int32
	var T, fJ, eq, er, cS, es, cT, et, fK, cU, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, eu int32
	var f4 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ex, eF, eH, eM, eT, eW, eZ, fl, fo, fr, fv, fy, fB
	ax = 0
	ev = m.G0
	cV = ev - 336
	m.G0 = cV
	v = l0
	H = l1
	I = l2
	E = l3
	C = l4
	J = l5
	b = cV
	cn = ax
	bw = ax
	cW = -1
	bx = ax
	by = ax
	bz = ax
	bA = ax
	bB = ax
	bC = ax
	bD = ax
	bE = ax
	co = ax
	bF = ax
	bG = ax
	bH = ax
	bI = ax
	bJ = ax
	bK = ax
	cX = ax
	z = l5 & 2
	cY = ax
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cW != 1 {
		goto G
	}
	u = cn
	B = co
	av = cX
	cq = cY
H:
	if cq == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = B
	cR = 0
	b8 = bw
	b9 = bx
	ca = by
	cb = bz
	cc = bA
	cd = bB
	ce = bC
	cf = bD
	cg = bE
	ch = bF
	ci = bG
	cj = bH
	ck = bI
	cl = bJ
	cm = bK
o:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	ep = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(ep)
	m.StepsLeft = c - 1
	Fn24569(m, u)
	a = m.M
	c = m.StepsLeft
	if cq == 0 {
		eu = cR
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(ep)
	m.StepsLeft = c - 1
	Fn4510(m)
	a = m.M
	c = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 336
	m.StepsLeft = c
	return eu
a:
	fJ = int32(m.ExcTag)
	f4 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fJ == 0 {
		goto J
	}
	m.ExcPending = 1
K:
	m.StepsLeft = c
	return 0
G:
	if C != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cn
	cZ = base.B2i32(C == 0)
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(cZ)
	m.StepsLeft = c - 1
	c0 = Fn15811(m, E, 8876156)
	a = m.M
	c = m.StepsLeft
	if c0 == -1 {
		goto N
	}
	ex = 57623760
	ey = *(*int32)(unsafe.Add(a, _consts[24]))
	cp = b + 96
	*(*int32)(unsafe.Add(a, _consts[24])) = cp
	c2 = b + 12
	c3 = 0
	if 0|base.B2i32(c2 == c3) == c3 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	goto M
N:
	ew = *(*int32)(unsafe.Add(a, _consts[4]))
	if ew == 28 {
		goto P
	}
	c1 = 1
Q:
	eu = c1
	goto p
P:
	c1 = 2
	goto Q
R:
	u = c0
	B = ey
	av = cZ
	cq = 0
	goto H
O:
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cp))) = c2
	goto R
I:
	aS = 0
	bL = J & 1
	cr = (aS - bL) & 12
	bl = aS
	k = bw
	t = H
	s = bx
	d = by
	e = bz
	f = bA
	g = bB
	l = bC
	h = bD
	i = bE
	n = bF
	q = bG
	r = bH
	j = bI
	o = bJ
	p = bK
	L = aS
	w = aS
	F = I
	y = -1
	D = aS
	A = aS
	G = aS
	K = aS
	U = aS
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F != 0 {
		goto T
	}
	if int32(1)<<(uint(bl)%32)&6401 != 0 {
		goto U
	}
	d9 = 0
V:
	if d9 != 0 {
		cB = L
		goto q
	}
	if z == 0 {
		goto h
	}
	ea = 0
	if bl != 1 {
		cB = ea
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fA = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fA)
	m.StepsLeft = c - 1
	fB = Fn17065(m, v, 61, u)
	a = m.M
	c = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cB = ea
q:
	if av&1 == 0 {
		goto W
	}
X:
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if cC != 0 {
		goto Y
	}
Z:
	aO = cB
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
c:
	*(*int32)(unsafe.Add(a, _consts[24])) = B
	if aP == -1 {
		cR = aO
		b8 = aA
		b9 = s
		ca = aB
		cb = aC
		cc = aD
		cd = aE
		ce = aF
		cf = aG
		cg = aH
		ch = aI
		ci = aJ
		cj = aK
		ck = aL
		cl = aM
		cm = aN
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fH = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fH)
	m.StepsLeft = c - 1
	Fn24569(m, aP)
	a = m.M
	c = m.StepsLeft
	cR = aO
	b8 = aA
	b9 = s
	ca = aB
	cb = aC
	cc = aD
	cd = aE
	ce = aF
	cf = aG
	cg = aH
	ch = aI
	ci = aJ
	cj = aK
	ck = aL
	cl = aM
	cm = aN
	goto o
b:
	eo = 1
	bl = V
	k = W
	t = X + eo
	s = Y
	d = Z
	e = aa
	f = ab
	g = ac
	l = ad
	h = ae
	i = af
	n = ag
	q = ah
	r = ai
	j = aj
	o = ak
	p = al
	L = am
	w = an
	F = ao - eo
	y = ap
	D = aq
	A = ar
	G = as
	K = at
	U = au
	goto S
i:
	V = b6
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = t
	ao = F
	ap = y
	aq = b7
	ar = A
	as = G
	at = K
	au = U
	goto b
r:
	b6 = 1
	b7 = D
	goto i
s:
	V = dh
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = 0
	goto b
h:
	aO = 7
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
t:
	V = 0
	W = ei
	X = t
	Y = ej
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = ek
	al = el
	am = em
	an = en
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
l:
	V = cP
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = cQ
	ao = F
	ap = y
	aq = 0
	ar = A
	as = G
	at = K
	au = U
	goto b
d:
	V = cr
	W = a1
	X = a2
	Y = s
	Z = a3
	aa = a4
	ab = a5
	ac = a6
	ad = l
	ae = a7
	af = a8
	ag = n
	ah = q
	ai = r
	aj = a9
	ak = o
	al = ba
	am = 0
	an = bb
	ao = F
	ap = y
	aq = D
	ar = bc
	as = G
	at = K
	au = U
	goto b
m:
	V = 12
	W = cD
	X = cE
	Y = cF
	Z = d
	aa = e
	ab = f
	ac = g
	ad = cG
	ae = h
	af = i
	ag = cH
	ah = cI
	ai = r
	aj = j
	ak = cJ
	al = cK
	am = cL
	an = cM
	ao = cN
	ap = cO
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
u:
	cD = k
	cE = ec
	cF = s
	cG = ed
	cH = ee
	cI = ef
	cJ = o
	cK = p
	cL = 0
	cM = w
	cN = eg
	cO = eh
	goto m
v:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	eb = 1
	fF = av & eb
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fF)
	m.StepsLeft = c - 1
	b5 = Fn17057(m, v, w, t-w+eb, u)
	a = m.M
	c = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	if b5 == 0 {
		ec = t
		ed = l
		ee = b5
		ef = q
		eg = F
		eh = y
		goto u
	}
	aO = b5
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = b5
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
T:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aT = base.I32_extend8_s(aw)
	switch bl - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 8:
		goto ai
	case 9:
		goto aj
	case 10:
		goto ak
	case 11:
		goto al
	default:
	}
	switch aw - 9 {
	case 0:
		bf = k
		bg = s
		bh = o
		bi = p
		bj = L
		bk = w
		goto e
	case 1:
		bq = k
		br = s
		bs = o
		bt = p
		bu = L
		bv = w
		goto f
	case 2, 3:
		goto am
	case 4:
		V = 7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	default:
	}
	if aw == 32 {
		bf = k
		bg = s
		bh = o
		bi = p
		bj = L
		bk = w
		goto e
	}
	if aw == 61 {
		goto r
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	ez = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(ez)
	m.StepsLeft = c - 1
	bM = Fn17065(m, v, aT, u)
	a = m.M
	c = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	c4 = 0
	if z|base.B2i32(bM == c4) != 0 {
		a1 = k
		a2 = t
		a3 = d
		a4 = e
		a5 = f
		a6 = g
		a7 = h
		a8 = bM
		a9 = j
		ba = p
		bb = c4
		bc = A
		goto d
	}
	aO = bM
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = bM
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
e:
	V = 11
	W = bf
	X = t
	Y = bg
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = bh
	al = bi
	am = bj
	an = bk
	ao = F
	ap = y
	aq = t
	ar = A
	as = G
	at = K
	au = U
	goto b
f:
	V = 8
	W = bq
	X = t
	Y = br
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = bs
	al = bt
	am = bu
	an = bv
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
al:
	switch aw - 9 {
	case 0:
		bf = k
		bg = s
		bh = o
		bi = p
		bj = L
		bk = w
		goto e
	case 1:
		bq = k
		br = s
		bs = o
		bt = p
		bu = L
		bv = w
		goto f
	case 2, 3:
		goto w
	case 4:
		V = 7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	default:
	}
	if aw == 32 {
		bf = k
		bg = s
		bh = o
		bi = p
		bj = L
		bk = w
		goto e
	}
	if aw != 61 {
		goto w
	}
	if bL == 0 {
		goto r
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fx = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fx)
	m.StepsLeft = c - 1
	fy = Fn17065(m, v, aT, u)
	a = m.M
	c = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cD = k
	cE = t
	cF = s
	cG = l
	cH = n
	cI = q
	cJ = o
	cK = p
	cL = L
	cM = w
	cN = F
	cO = y
	goto m
ak:
	d7 = 11
	switch aw - 9 {
	case 0:
		V = d7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	case 1:
		bq = k
		br = s
		bs = o
		bt = p
		bu = L
		bv = w
		goto f
	case 2, 3:
		goto x
	case 4:
		goto an
	default:
	}
	if aw == 32 {
		V = d7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	}
	if aw != 61 {
		goto x
	}
	cA = 1
	if D != 0 {
		goto ao
	}
	b6 = cA
	b7 = D
	goto i
aj:
	if aT == 63 {
		goto ap
	}
	d6 = 10
aq:
	V = d6
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
j:
	if U == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	e5 = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(e5)
	bY = G
	bZ = K
	bn = K
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 2 <= uint32(bZ) {
		goto at
	}
au:
	m.StepsLeft = c - 1
	a0 = Fn5034(m, bn&-8+24)
	a = m.M
	c = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a0))) = 94489280513
	aR = K
	aU = G
	bo = a0 + 16
	cv = 0
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aR == 0 {
		goto k
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if b0 != 61 {
		goto av
	}
	if aR == 1 {
		goto k
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	if cw == 0 {
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(cw<<2)+uint32(_consts[25])))
	if 15 < uint32(b1) {
		goto aw
	}
	if aR == 2 {
		goto g
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+2)))
	dB = *(*int32)(unsafe.Add(a, uint32(e7<<2)+uint32(_consts[25])))
	if 16 <= uint32(dB) {
		goto g
	}
	e8 = dB | b1<<4
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(e8)
	dC = 3
	dD = aR - dC
	dE = aU + dC
ax:
	dF = 1
	aR = dD
	aU = dE
	bo = bo + dF
	cv = cv + dF
	goto y
ay:
	dw = 1
	if bL == 0 {
		bX = dw
		goto j
	}
	if int32(base.Ui32(int32(8388627))>>(uint(ds)%32))&1 == 0 {
		goto v
	}
	bX = dw
	goto j
az:
	dt = 2
	if uint32(bd) <= uint32(dt) {
		goto aA
	}
	du = bd
aB:
	if bS == 61 {
		goto aC
	}
	dv = bd
aD:
	ec = cu
	ed = bT
	ee = n
	ef = aZ
	eg = dv
	eh = df
	goto u
ai:
	ds = (aT - 9) & 255
	if uint32(ds) < 24 {
		goto ay
	}
	if bL != 0 {
		goto v
	}
	bX = 1
	goto j
aE:
	if F == 1 {
		goto aF
	}
	V = 9
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
aG:
	a1 = k
	a2 = t - 1
	a3 = d
	a4 = e
	a5 = f
	a6 = g
	a7 = h
	a8 = i
	a9 = bR
	ba = p
	bb = w
	bc = 0
	goto d
af:
	if aT == 61 {
		goto aE
	}
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	dq = 1
	e1 = av & dq
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(e1)
	m.StepsLeft = c - 1
	bW = Fn17057(m, v, w, t-w+dq, u)
	a = m.M
	c = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	dr = 0
	if bW == dr {
		a1 = k
		a2 = t
		a3 = d
		a4 = bW
		a5 = f
		a6 = g
		a7 = h
		a8 = i
		a9 = j
		ba = p
		bb = dr
		bc = A
		goto d
	}
	aO = bW
	aA = k
	aB = d
	aC = bW
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
ah:
	if base.B2i32(aw == 9)|base.B2i32(aw == 32) == 0 {
		goto aH
	}
	dp = 11
	if w != 0 {
		cP = dp
		cQ = w
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	eY = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eY)
	m.StepsLeft = c - 1
	eZ = Fn17065(m, v, 32, u)
	a = m.M
	c = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cP = dp
	cQ = 0
	goto l
ag:
	if aT == 10 {
		bq = k
		br = s
		bs = o
		bt = p
		bu = L
		bv = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	dn = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dn)
	m.StepsLeft = c - 1
	eT = Fn17065(m, v, 13, u)
	a = m.M
	c = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	eV = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dn)
	m.StepsLeft = c - 1
	eW = Fn17065(m, v, eV, u)
	a = m.M
	c = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	ei = k
	ej = s
	ek = o
	el = p
	em = L
	en = w
	goto t
aI:
	V = 6
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = t - G
	au = U
	goto b
z:
	V = 5
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = dm
	at = K
	au = U
	goto b
ae:
	if aT == 63 {
		goto aI
	}
	dm = G
	goto z
ad:
	if aT != 63 {
		goto aJ
	}
	dm = t + 1
	goto z
ac:
	dh = 4
	if aw == 66 {
		goto s
	}
	if aw != 113 {
		goto aK
	}
aL:
	V = dh
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = 1
	goto b
ab:
	c7 = 2
	switch aw - 10 {
	case 0, 3:
		goto aM
	case 1, 2:
		V = c7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	default:
	}
	if aw == 63 {
		goto aN
	}
	if aw != 42 {
		V = c7
		W = k
		X = t
		Y = s
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = o
		al = p
		am = L
		an = w
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	}
	c8 = 10
aO:
	c9 = 7
	if A == 0 {
		aO = c9
		aA = k
		aB = d
		aC = e
		aD = f
		aE = g
		aF = l
		aG = h
		aH = i
		aI = n
		aJ = q
		aK = r
		aL = j
		aM = o
		aN = p
		aP = y
		goto c
	}
	bP = t - A
	if uint32(bP) < 80 {
		goto aP
	}
	if z == 0 {
		aO = c9
		aA = k
		aB = d
		aC = e
		aD = f
		aE = g
		aF = l
		aG = h
		aH = i
		aI = n
		aJ = q
		aK = r
		aL = j
		aM = o
		aN = p
		aP = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	da = 1
	eD = av & da
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eD)
	m.StepsLeft = c - 1
	bQ = Fn17057(m, v, w, t-w+da, u)
	a = m.M
	c = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	db = 0
	if bQ != 0 {
		aO = bQ
		aA = k
		aB = d
		aC = e
		aD = f
		aE = g
		aF = l
		aG = h
		aH = i
		aI = n
		aJ = q
		aK = bQ
		aL = j
		aM = o
		aN = p
		aP = y
		goto c
	}
	V = cr
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = bQ
	aj = j
	ak = o
	al = p
	am = db
	an = db
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
aa:
	switch aw - 10 {
	case 0, 3:
		goto aQ
	case 1, 2:
		bN = t
		goto n
	default:
	}
	if aw != 63 {
		bN = t
		goto n
	}
	V = 2
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = t + 1
	as = G
	at = K
	au = U
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	c5 = 1
	eB = av & c5
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eB)
	m.StepsLeft = c - 1
	bO = Fn17057(m, v, w, bN-w+c5, u)
	a = m.M
	c = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	c6 = 0
	if bO == c6 {
		a1 = k
		a2 = bN
		a3 = d
		a4 = e
		a5 = f
		a6 = g
		a7 = bO
		a8 = i
		a9 = j
		ba = p
		bb = c6
		bc = A
		goto d
	}
	aO = bO
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = bO
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
aQ:
	bN = t - 1
	goto n
aP:
	if bP != 0 {
		goto aR
	}
aS:
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+bP))) = uint8(eK)
	if y != -1 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	dc = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dc)
	m.StepsLeft = c - 1
	aZ = Fn15811(m, E, b+16)
	a = m.M
	c = m.StepsLeft
	if aZ != -1 {
		goto aV
	}
	if z != 0 {
		goto aW
	}
	eO = *(*int32)(unsafe.Add(a, _consts[4]))
	if eO == 28 {
		goto aX
	}
	dg = 1
aY:
	aO = dg
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = aZ
	aK = r
	aL = j
	aM = o
	aN = p
	aP = -1
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	cs = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(cs)
	m.StepsLeft = c - 1
	eF = Fn17065(m, v, 61, u)
	a = m.M
	c = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(cs)
	m.StepsLeft = c - 1
	eH = Fn17065(m, v, 63, u)
	a = m.M
	c = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(cs)
	m.StepsLeft = c - 1
	bR = Fn17057(m, v, A, t-A, u)
	a = m.M
	c = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	if bR == 0 {
		goto aG
	}
	aO = bR
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = bR
	aM = o
	aN = p
	aP = y
	goto c
aN:
	c8 = 3
	goto aO
aR:
	base.MemoryCopy(m, b+16, A, bP)
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	eL = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eL)
	m.StepsLeft = c - 1
	Fn24569(m, y)
	a = m.M
	c = m.StepsLeft
	goto aU
aV:
	V = c8
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = aZ
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = aZ
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
aW:
	ct = 2
	bm = t + 1
	bd = F
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	dd = 0
	if base.B2i32(uint32(bd) < 2)|base.B2i32(ct <= dd) == dd {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(dc)
	eM = base.B2i32(bS == 61)
	if bS == 61 {
		goto a1
	}
	cu = bm - 1
a2:
	m.StepsLeft = c - 1
	bT = Fn17057(m, v, w, cu-w+1, u)
	a = m.M
	c = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	df = -1
	if bT == 0 {
		goto az
	}
	aO = bT
	aA = k
	aB = d
	aC = e
	aD = f
	aE = g
	aF = bT
	aG = h
	aH = i
	aI = n
	aJ = aZ
	aK = r
	aL = j
	aM = o
	aN = p
	aP = df
	goto c
a0:
	de = 1
	ct = ct - base.B2i32(bS == 63)
	bm = bm + de
	bd = bd - de
	goto aZ
a1:
	cu = bm
	goto a2
aX:
	dg = 2
	goto aY
a3:
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	di = 1
	eP = av & di
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eP)
	m.StepsLeft = c - 1
	bU = Fn17057(m, v, w, t-w+di, u)
	a = m.M
	c = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	dj = 0
	if bU == dj {
		a1 = k
		a2 = t
		a3 = d
		a4 = e
		a5 = f
		a6 = bU
		a7 = h
		a8 = i
		a9 = j
		ba = p
		bb = dj
		bc = A
		goto d
	}
	aO = bU
	aA = k
	aB = d
	aC = e
	aD = f
	aE = bU
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
aK:
	if aw == 98 {
		goto s
	}
	if aw != 81 {
		goto a3
	}
	goto aL
aJ:
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	dk = 1
	eR = av & dk
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(eR)
	m.StepsLeft = c - 1
	bV = Fn17057(m, v, w, t-w+dk, u)
	a = m.M
	c = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	dl = 0
	if bV == dl {
		a1 = k
		a2 = t
		a3 = d
		a4 = e
		a5 = bV
		a6 = g
		a7 = h
		a8 = i
		a9 = j
		ba = p
		bb = dl
		bc = A
		goto d
	}
	aO = bV
	aA = k
	aB = d
	aC = e
	aD = bV
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = p
	aP = y
	goto c
aH:
	do = 1
	V = 8
	W = k
	X = t - do
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = do
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
aF:
	bX = 0
	goto j
aA:
	du = dt
	goto aB
aC:
	dv = du - 1
	goto aD
A:
	if aW == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	bp = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bp)
	fe = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	m.StepsLeft = c - 1
	d2 = Fn17057(m, v, aW+16, fe, y)
	a = m.M
	c = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	if d2 == 0 {
		goto a5
	}
	cy = d2
	aQ = o
a6:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+4)))
	if fh&64 != 0 {
		goto B
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aW)))
	d5 = fi - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d5
	if d5 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bp)
	m.StepsLeft = c - 1
	Fn4986(m, aW)
	a = m.M
	c = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
B:
	if cy == 0 {
		aV = s
		aX = w
		goto C
	}
	if z == 0 {
		aO = cy
		aA = ay
		aB = d
		aC = e
		aD = f
		aE = g
		aF = l
		aG = h
		aH = i
		aI = n
		aJ = q
		aK = r
		aL = j
		aM = aQ
		aN = az
		aP = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bp)
	m.StepsLeft = c - 1
	b3 = Fn17057(m, v, w, t-w, u)
	a = m.M
	c = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cz = 0
	if b3 == cz {
		aV = b3
		aX = cz
		goto C
	}
	V = 9
	W = ay
	X = t
	Y = b3
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = aQ
	al = az
	am = b3
	an = cz
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	e3 = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(e3)
	m.StepsLeft = c - 1
	dx = Fn934(m, G, K, 0)
	a = m.M
	c = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	ay = k
	az = dx
	aW = dx
	goto A
D:
	ay = cx
	az = p
	aW = cx
	goto A
a7:
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = cv
	cx = a0
	goto D
k:
	goto a7
E:
	dZ = 1
	bY = dW + dZ
	bZ = dX - dZ
	bn = dY
	goto as
a8:
	dV = 1
	dW = bY + dV
	dX = bZ - dV
	dY = bn - 2
	goto E
at:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if dy == 61 {
		goto a8
	}
	if dy != 0 {
		dW = bY
		dX = bZ
		dY = bn
		goto E
	}
	goto au
a9:
	m.StepsLeft = c - 1
	Fn4986(m, a0)
	a = m.M
	c = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cx = 0
	goto D
g:
	goto a9
aw:
	if 63 < uint32(b1) {
		goto g
	}
	dG = b1
	be = 0
	dH = cw
ba:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if dG == 32 {
		goto bb
	}
	dL = aU + be
	dM = dL + 1
	dN = be ^ -1
	dO = dN + aR
	if base.B2i32(dH != 13)|base.B2i32(uint32(dO) < 2) == 0 {
		goto bc
	}
	dS = dM
	dT = dO
bd:
	dU = 1
	aR = dT - dU
	aU = dS + dU
	goto y
av:
	if b0 == 0 {
		goto k
	}
	if b0 == 95 {
		goto be
	}
	dz = b0
bf:
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(dz)
	dA = 1
	dD = aR - dA
	dE = aU + dA
	goto ax
be:
	dz = 32
	goto bf
bb:
	if be == aR-2 {
		goto g
	}
	dI = 2
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aU+be+dI))))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ<<(uint(dI)%32))+uint32(_consts[25])))
	if dK != 64 {
		dG = dK
		be = be + 1
		dH = dJ
		goto ba
	}
	goto g
bc:
	dP = dL + 2
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	e9 = base.B2i32(dQ == 10)
	if dQ == 10 {
		goto bg
	}
	dR = dM
bh:
	dS = dR
	dT = dN + (aR - e9)
	goto bd
bg:
	dR = dP
	goto bh
a4:
	if z == 0 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	d0 = 1
	fc = av & d0
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fc)
	m.StepsLeft = c - 1
	b2 = Fn17057(m, v, w, t-w+d0, u)
	a = m.M
	c = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	d1 = 0
	if b2 == d1 {
		a1 = ay
		a2 = t
		a3 = b2
		a4 = e
		a5 = f
		a6 = g
		a7 = h
		a8 = i
		a9 = j
		ba = az
		bb = d1
		bc = A
		goto d
	}
	aO = b2
	aA = ay
	aB = b2
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = az
	aP = y
	goto c
bi:
	aO = 6
	aA = ay
	aB = d
	aC = e
	aD = f
	aE = g
	aF = l
	aG = h
	aH = i
	aI = n
	aJ = q
	aK = r
	aL = j
	aM = o
	aN = az
	aP = y
	goto c
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bp)
	d3 = 0
	m.StepsLeft = c - 1
	d4 = Fn17057(m, v, d3, d3, y)
	a = m.M
	c = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cy = d4
	aQ = d4
	goto a6
C:
	aY = 0
	if bX == aY {
		ei = ay
		ej = aV
		ek = aQ
		el = az
		em = aY
		en = aX
		goto t
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch b4 - 9 {
	case 0:
		bf = ay
		bg = aV
		bh = aQ
		bi = az
		bj = aY
		bk = aX
		goto e
	case 1:
		bq = ay
		br = aV
		bs = aQ
		bt = az
		bu = aY
		bv = aX
		goto f
	case 2, 3:
		goto bj
	case 4:
		V = 7
		W = ay
		X = t
		Y = aV
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = aQ
		al = az
		am = aY
		an = aX
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	default:
	}
	if b4 == 32 {
		bf = ay
		bg = aV
		bh = aQ
		bi = az
		bj = aY
		bk = aX
		goto e
	}
	if b4 == 61 {
		V = 1
		W = ay
		X = t
		Y = aV
		Z = d
		aa = e
		ab = f
		ac = g
		ad = l
		ae = h
		af = i
		ag = n
		ah = q
		ai = r
		aj = j
		ak = aQ
		al = az
		am = aY
		an = aX
		ao = F
		ap = y
		aq = D
		ar = A
		as = G
		at = K
		au = U
		goto b
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(bp)
	m.StepsLeft = c - 1
	fl = Fn17065(m, v, base.I32_extend8_s(b4), u)
	a = m.M
	c = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cD = ay
	cE = t
	cF = aV
	cG = l
	cH = n
	cI = q
	cJ = aQ
	cK = az
	cL = aY
	cM = aX
	cN = F
	cO = y
	goto m
ap:
	d6 = 3
	goto aq
x:
	if D != 0 {
		goto bk
	}
	d8 = aT
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fu = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fu)
	m.StepsLeft = c - 1
	fv = Fn17065(m, v, base.I32_extend8_s(d8), u)
	a = m.M
	c = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	cP = cr
	cQ = 0
	goto l
ao:
	if w != 0 {
		b6 = cA
		b7 = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fn = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fn)
	m.StepsLeft = c - 1
	fo = Fn17057(m, v, D, t-D, u)
	a = m.M
	c = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	b6 = cA
	b7 = 0
	goto i
an:
	V = 7
	W = k
	X = t
	Y = s
	Z = d
	aa = e
	ab = f
	ac = g
	ad = l
	ae = h
	af = i
	ag = n
	ah = q
	ai = r
	aj = j
	ak = o
	al = p
	am = L
	an = w
	ao = F
	ap = y
	aq = D
	ar = A
	as = G
	at = K
	au = U
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = u
	fq = av & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(fq)
	m.StepsLeft = c - 1
	fr = Fn17057(m, v, D, t-D, u)
	a = m.M
	c = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		N = v
		O = H
		P = I
		Q = E
		R = C
		S = J
		x = b
		T = z
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	d8 = ft
	goto bl
U:
	d9 = base.B2i32(uint32(bl) <= 12)
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	goto X
Y:
	fD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(cC+fD)+16)) = uint8(fE)
	goto Z
J:
	eq = int32(f4)
	m.G0 = x
	er = *(*int32)(unsafe.Add(a, uint32(eq+4)))
	cS = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = x + 12
	cT = 0
	et = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if base.B2i32(et == cT)|base.B2i32(es == cT) == cT {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	if cU != 0 {
		goto bo
	}
	m.StepsLeft = c - 1
	Fn24344(m, cS, er)
	a = m.M
	c = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	fK = *(*int32)(unsafe.Add(a, uint32(cS)))
	if fK == es {
		goto bp
	}
	cU = 0
bq:
	goto bn
bp:
	cU = et
	goto bq
bo:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+335)))
	fM = *(*int32)(unsafe.Add(a, uint32(x)+328))
	fN = *(*int32)(unsafe.Add(a, uint32(x)+324))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+320))
	fP = *(*int32)(unsafe.Add(a, uint32(x)+316))
	fQ = *(*int32)(unsafe.Add(a, uint32(x)+312))
	fR = *(*int32)(unsafe.Add(a, uint32(x)+308))
	fS = *(*int32)(unsafe.Add(a, uint32(x)+304))
	fT = *(*int32)(unsafe.Add(a, uint32(x)+300))
	fU = *(*int32)(unsafe.Add(a, uint32(x)+296))
	fV = *(*int32)(unsafe.Add(a, uint32(x)+292))
	fW = *(*int32)(unsafe.Add(a, uint32(x)+288))
	fX = *(*int32)(unsafe.Add(a, uint32(x)+284))
	fY = *(*int32)(unsafe.Add(a, uint32(x)+280))
	fZ = *(*int32)(unsafe.Add(a, uint32(x)+276))
	f0 = *(*int32)(unsafe.Add(a, uint32(x)+272))
	f1 = *(*int32)(unsafe.Add(a, uint32(x)+268))
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+264))
	v = N
	H = O
	I = P
	E = Q
	C = R
	J = S
	b = x
	cn = fM
	bw = fZ
	cW = cU
	bx = f2
	by = f0
	bz = fW
	bA = fV
	bB = fU
	bC = fT
	bD = fP
	bE = fO
	co = fN
	bF = fX
	bG = fS
	bH = fR
	bI = fQ
	bJ = f1
	bK = fY
	cX = fL
	z = T
	cY = er
	goto F
}
func Fn18498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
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
	hJ = Fn18497(m, d+8, U-eI+aM)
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
	i5 = Fn18501(m, d+40, hv+bg, r, iI, base.B2i32(n != 0), i4, d+47)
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
func Fn18528(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, hM, j, hN, hO, hP, hQ, hR, hS, hT, hU, hV, eR, eS, hW, h int32
	var l, hX, hY, hZ, h0, h1, bo, h2, h3, eT, b7, h4, eU, h5, h6, b8 int32
	var h7, h8, h9, ia, ib, eV, dw, ic, id, ie, b9, ig, ih, ii, ij, ik int32
	var il, im, bp, in, io, ip, iq, ir, eW, is, it, iu, iv, iw, ca, ix int32
	var eX, eY, dx, eZ, e0, e1, iy, iz, e2, e, cb, iA, n, iB, dy, iC int32
	var d, z, e3, cc, c, t, q, cd, ad, dz, e4, e5, ce, u, cf, ae int32
	var dA, cg, dB, ch, e6, v, ci, af, e7, aP, ag, w, e8, o, dC, iD int32
	var S, dD, e9, iE, A, cj, ah, ck, B, cl, ai, fa, fb, fc, dE, iF int32
	var T, dF, fd, iG, C, cm, aj, cn, D, co, ak, fe, ff, aQ, g, dG int32
	var fg, iH, dH, cp, iI, Z, dI, dJ, bq, iJ, r, cq, fh, aR, fi, cr int32
	var iK, fj, br, cs, E, bs, iL, aS, ct, iM, fk, bt, bu, fl, aT, cu int32
	var aU, fm, fn, aV, fo, cv, iN, fp, bv, cw, U, bw, iO, aW, cx, iP int32
	var fq, bx, dK, by, al, fr, am, cy, fs, ft, aX, cz, iQ, fu, dL, dM int32
	var iR, fv, dN, fw, bz, aY, fx, fy, fz, dO, fA, dP, bA, iS, aZ, fB int32
	var a0, iT, cA, fC, dQ, iU, dR, a1, cB, iV, fD, cC, a2, iW, bB, F int32
	var cD, an, cE, G, cF, ao, i, fE, fF, fG, a3, cG, iX, fH, cH, iY int32
	var k, dS, fI, dT, ap, cI, fJ, fK, bC, cJ, iZ, dU, dV, fL, fM, p int32
	var x, H, bD, i0, bE, dW, I, cK, aq, cL, i1, fN, aa, dX, fO, dY int32
	var fP, fQ, fR, bF, fS, fT, cM, dZ, cN, d0, d1, ar, cO, i2, fU, a4 int32
	var as, fV, fW, d2, fX, i3, d3, bG, d4, fY, J, fZ, cP, i4, i5, i6 int32
	var f0, at, cQ, d5, d6, i7, au, d7, K, cR, av, cS, cT, f1, f2, a5 int32
	var aw, f3, a6, f4, f5, ax, cU, f6, f7, bH, bI, i8, d8, f8, cV, f9 int32
	var ga, d9, gb, gc, bJ, gd, ea, ge, bK, ay, cW, i9, gf, bL, bM, gg int32
	var bN, gh, cX, gi, gj, gk, a7, eb, ec, gl, cY, ed, ja, jb, bO, L int32
	var cZ, az, a8, N, c0, aA, c1, ee, aB, ef, gm, jc, c2, c3, jd, eg int32
	var gn, bP, je, eh, ei, c4, gp, a9, ej, gq, c5, c6, ek, el, gr, aC int32
	var em, bQ, bR, jf, bS, aD, jg, en, jh, ji, bT, ba, eo, c7, gs, gt int32
	var aE, aF, ab, bU, c8, bb, gu, ep, bc, gv, bV, c9, gw, gx, gy, gz int32
	var gA, eq, gB, er, bW, jj, bX, gC, gD, gE, bd, jk, da, gF, gG, gH int32
	var gI, es, gJ, bY, db, gK, gL, gM, gN, gO, et, gP, eu, bZ, jl, b0 int32
	var gQ, gR, gS, be, jm, dc, gT, jn, gU, gV, gW, ev, ew, ex, b1, ey int32
	var dd, ez, de, eA, eB, b2, df, eC, dg, aG, jo, eD, jp, jq, b3, bf int32
	var gX, eE, gY, gZ, g0, g1, V, y, aH, g2, b4, jr, g3, eF, g4, g5 int32
	var g6, g7, g8, g9, dh, ha, bg, di, hb, hc, dj, hd, he, bh, hf, hg int32
	var O, dk, aI, bi, P, dl, aJ, bj, hh, Q, dm, aK, bk, R, dn, aL int32
	var do, bl, bm, hi, js, dp, dq, eG, hj, hk, aM, bn, jt, hl, W, aN int32
	var hm, dr, hn, ju, eH, jv, ho, jw, jx int32
	var hp, jy, jz, jA, jB, jC, jD, jE, hq, jF, jG, hr, hs, jH, ht, ds float64
	var hu, eI, hv, b5, jI, jJ, hw, jK, jL, jM, jN, jO, jP, jQ, jR, jS float64
	var hx, hy, hz, jT, f, eJ float64
	var hA, jU, hB, b6, eK, jV, jW, jX, X, eL, Y, dt, eM, du, hC, aO int64
	var hD, ac, hE, eN, hF, dv, hG, hH, eO, eP, hI, eQ, hJ, hK, hL, jY int64
	_, _, _, _, _, _, _, _, _, _, _ = h0, h2, h7, ia, ig, ij, ip, is, iv, iX, jw
	s = 0
	hM = m.G0
	j = hM - 112
	m.G0 = j
	hN = *(*int32)(unsafe.Add(a, uint32(l0)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	m.StepsLeft = b - 1
	hP = m.T0[hO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto c
	}
	if hP != 0 {
		eJ = math.Float64frombits(uint64(0x7ff8000000000000))
		goto an
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l0)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+16))
	m.StepsLeft = b - 1
	hT = m.T0[hS].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto c
	}
	if hT != 0 {
		goto bk
	}
	hA = 0
	*(*int64)(unsafe.Add(a, uint32(j)+80)) = hA
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = eR
	*(*int64)(unsafe.Add(a, uint32(j)+88)) = hA
	*(*uint16)(unsafe.Add(a, uint32(j)+104)) = uint16(eR)
	eS = 9076941
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = eS
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = eS
	hW = m.G0
	h = hW - 32
	m.G0 = h
	l = j + 8
	hX = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(hX)
	*(*int32)(unsafe.Add(a, uint32(l))) = 23198628
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if hY&1 != 0 {
		goto bl
	}
bm:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bo == 0 {
		goto bn
	}
	eT = 1
	b7 = bo - eT
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if h4 == eT {
		goto bo
	}
	if 15 < uint32(b7) {
		b8 = 0
		goto K
	}
	jU = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	b8 = base.I32_wrap_i64(int64(uint64(jU)>>(uint(base.I64_extend_i32_u(b7<<2))%64))) & 15
K:
	m.StepsLeft = b - 1
	h7 = Fn17205(m, l, base.I32_extend8_s(b8)+48)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto c
	}
	if 2 <= bo {
		goto bp
	}
bq:
	ii = 69
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(ii)
	m.StepsLeft = b - 1
	ij = Fn17175(m, l, h+24, 0, 1)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	im = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = il + (im + b7)
	if bp == -2147483648 {
		goto br
	}
	if bp < 0 {
		goto bs
	}
	ir = 43
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(ir)
	eW = h + 24
	m.StepsLeft = b - 1
	is = Fn17175(m, l, eW, 0, 1)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto c
	}
	if bp != 0 {
		ca = bp
		goto ao
	}
	iu = 48
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(iu)
	m.StepsLeft = b - 1
	iv = Fn17175(m, l, eW, 0, 1)
	a = m.M
	b = m.StepsLeft
	iw = m.ExcPending
	if iw != 0 {
		goto c
	}
	ca = 0
ao:
	if ca == 0 {
		goto L
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if eX < 0 {
		goto bt
	}
	eY = eX >> 5
bu:
	dx = ca
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = h + 24
	e0 = 10
	e1 = base.I32_div_s(dx, e0)
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1
	*(*int32)(unsafe.Add(a, uint32(eZ)+4)) = dx - e1*e0
	iy = *(*int32)(unsafe.Add(a, uint32(h)+28))
	m.StepsLeft = b - 1
	Fn17229(m, l, eY, 0, iy+48)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if 0 < e2 {
		dx = e2
		goto bv
	}
L:
	m.G0 = h + 32
	e = j + 72
	cb = int32(*(*int16)(unsafe.Add(a, uint32(j)+12)))
	if cb&17 != 0 {
		n = 0
		goto ap
	}
	if cb&2 != 0 {
		n = j + 14
		goto ap
	}
	iA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	n = iA
ap:
	iB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cb < 0 {
		goto bw
	}
	dy = cb >> 5
bx:
	iC = m.G0
	d = iC - 848
	m.G0 = d
	z = j + 4
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = e3
	cc = dy << 1
	c = n + cc
	*(*int32)(unsafe.Add(a, uint32(d)+840)) = c
	if dy == e3 {
		goto by
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q&24 != 0 {
		goto bz
	}
bA:
	dA = n
	cg = t
bB:
	switch cg - 43 {
	case 0, 2:
		goto bC
	default:
		aP = dA
		ag = cg
		w = s
	}
bD:
	e8 = q & 64
	o = q & 4
	dC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dC != 0 {
		goto bE
	}
	fc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if fc == 0 {
		goto M
	}
	if e8 != 0 {
		goto aq
	}
	dE = fc
bF:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if iF != ag&255 {
		goto M
	}
	T = aP + 2
	dF = dE + 1
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	if fd == 0 {
		goto bH
	}
	if T != c {
		goto bI
	}
bJ:
	jF = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jF
a:
	m.G0 = d + 848
	m.StepsLeft = b - 1
	jw = Fn17194(m, j+8)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto c
	}
	eJ = f
an:
	m.G0 = j + 112
	m.StepsLeft = b
	return eJ
c:
	m.StepsLeft = b
	return float64(0)
bk:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if hV&1 != 0 {
		goto bK
	}
	hp = math.Float64frombits(uint64(0x7ff0000000000000))
bL:
	eJ = hp
	goto an
bK:
	hp = math.Float64frombits(uint64(0xfff0000000000000))
	goto bL
bl:
	hZ = 45
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(hZ)
	m.StepsLeft = b - 1
	h0 = Fn17175(m, l, h+24, 0, 1)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto c
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	h2 = Fn17175(m, l, 55390772, 0, -1)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 55390772
	goto L
bo:
	eU = 0
	if bo <= eU {
		b8 = eU
		goto K
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5+b7))))
	b8 = h6
	goto K
bp:
	h9 = 46
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(h9)
	m.StepsLeft = b - 1
	ia = Fn17175(m, l, h+24, 0, 1)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto c
	}
	eV = bo - 2
	hB = base.I64_extend_i32_u(eV)
	dw = eV
	b6 = hB
	eK = hB << 2
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ic == 1 {
		goto bN
	}
	if 15 < uint64(b6) {
		b9 = 0
		goto N
	}
	jW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	b9 = base.I32_wrap_i64(int64(uint64(jW)>>(uint(eK)%64))) & 15
N:
	m.StepsLeft = b - 1
	ig = Fn17205(m, l, base.I32_extend8_s(b9)+48)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto c
	}
	if 0 < b6 {
		dw = dw - 1
		b6 = b6 - 1
		eK = eK - 4
		goto bM
	}
	goto bq
bN:
	jV = int64(*(*int32)(unsafe.Add(a, uint32(l0)+12)))
	if jV <= b6 {
		b9 = 0
		goto N
	}
	id = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(id+dw))))
	b9 = ie
	goto N
br:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 11
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 55390782
	jX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = jX
	m.StepsLeft = b - 1
	Fn17233(m, l, h+16)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto c
	}
	goto L
bs:
	io = 45
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(io)
	m.StepsLeft = b - 1
	ip = Fn17175(m, l, h+24, 0, 1)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto c
	}
	ca = 0 - bp
	goto ao
bt:
	eY = ix
	goto bu
bw:
	dy = iB
	goto bx
by:
	jy = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f = jy
	goto a
bz:
	if 128 <= t {
		goto bO
	}
	if 33 <= uint32(t) {
		ad = 0
		goto e
	}
	ad = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(t)) % 64)))
e:
	if ad&1 != 0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = n
	goto bA
bO:
	cd = 1
	if t <= 8191 {
		goto bQ
	}
	switch t + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ad = cd
		goto e
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ar
	default:
	}
	if base.B2i32(t == 12288)|base.B2i32(t == 65279) != 0 {
		ad = cd
		goto e
	}
ar:
	ad = 0
	goto e
bQ:
	if base.B2i32(t == 160)|base.B2i32(t == 5760) != 0 {
		ad = cd
		goto e
	}
	if t != 6158 {
		goto ar
	}
	ad = cd
	goto e
bP:
	dz = cc - 2
	e4 = n
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dz != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cc >> 1
	jz = *(*float64)(unsafe.Add(a, uint32(e)+8))
	f = jz
	goto a
bT:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = ce
	if q&8 != 0 {
		dA = ce
		cg = u
		goto bB
	}
	jA = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jA
	goto a
bS:
	e5 = 2
	ce = e4 + e5
	u = int32(*(*uint16)(unsafe.Add(a, uint32(ce))))
	if 128 <= u {
		goto bU
	}
	if 33 <= uint32(u) {
		ae = 0
		goto f
	}
	ae = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(u)) % 64)))
f:
	if ae&1 != 0 {
		dz = dz - e5
		e4 = ce
		goto bR
	}
	goto bT
bU:
	cf = 1
	if u <= 8191 {
		goto bV
	}
	switch u + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ae = cf
		goto f
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto as
	default:
	}
	if base.B2i32(u == 12288)|base.B2i32(u == 65279) != 0 {
		ae = cf
		goto f
	}
as:
	ae = 0
	goto f
bV:
	if base.B2i32(u == 160)|base.B2i32(u == 5760) != 0 {
		ae = cf
		goto f
	}
	if u != 6158 {
		goto as
	}
	ae = cf
	goto f
bC:
	dB = dA + 2
	if c != dB {
		goto bW
	}
bX:
	jB = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jB
	goto a
bY:
	if q&32|base.B2i32(ch == 0) != 0 {
		aP = e6
		ag = v
		w = base.B2i32(cg == 45)
		goto bD
	}
	jC = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jC
	goto a
bW:
	ch = 0
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = ch + dB
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e6))))
	if 128 <= v {
		goto b0
	}
	if 33 <= uint32(v) {
		af = 0
		goto g
	}
	af = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(v)) % 64)))
g:
	if af&1 == 0 {
		goto bY
	}
	e7 = ch + 2
	if dB+e7 != c {
		ch = e7
		goto bZ
	}
	goto bX
b0:
	ci = 1
	if v <= 8191 {
		goto b1
	}
	switch v + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		af = ci
		goto g
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto at
	default:
	}
	if base.B2i32(v == 12288)|base.B2i32(v == 65279) != 0 {
		af = ci
		goto g
	}
at:
	af = 0
	goto g
b1:
	if base.B2i32(v == 160)|base.B2i32(v == 5760) != 0 {
		af = ci
		goto g
	}
	if v != 6158 {
		goto at
	}
	af = ci
	goto g
b2:
	jT = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jT
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(z))) = (ho - n) >> 1
	if w != 0 {
		goto b3
	}
	hz = float64(0)
b4:
	f = hz
	goto a
d:
	hm = 0
	*(*uint8)(unsafe.Add(a, uint32(d+48+W))) = uint8(hm)
	dr = W
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dr <= 0 {
		eH = hm
		goto b6
	}
	hn = dr - 1
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(dr+(d+47)))))
	if ju == 48 {
		dr = hn
		goto b5
	}
	eH = hn + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = eH
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 48
	jY = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = jY
	m.StepsLeft = b - 1
	hx = Fn18497(m, d+8, W-eH+aN)
	a = m.M
	b = m.StepsLeft
	jv = *(*int32)(unsafe.Add(a, uint32(d)+844))
	*(*int32)(unsafe.Add(a, uint32(z))) = (jv - n) >> 1
	if w != 0 {
		goto b7
	}
	hy = hx
b8:
	f = hy
	goto a
h:
	jt = 49
	*(*uint8)(unsafe.Add(a, uint32(d+48+aM))) = uint8(jt)
	hl = 1
	W = aM + hl
	aN = bn - hl
	goto d
av:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = hj
	hk = df + ab
	if dg&1 == 0 {
		W = b2
		aN = hk
		goto d
	}
	aM = b2
	bn = hk
	goto h
b9:
	if bU&1 != 0 {
		aM = aE
		bn = ab
		goto h
	}
	W = aE
	aN = ab
	goto d
i:
	jS = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jS
	goto a
aq:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ff = q & 16
	if ag != 48 {
		goto ca
	}
	aQ = aP + 2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	if g == 0 {
		goto cb
	}
	if aQ == c {
		goto cc
	}
	dG = aP + 4
	if dG == c {
		cp = aQ
		goto O
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if fg != g {
		Z = aQ
		dI = fg
		goto aw
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(dG))))
	if 9 < uint32((iH-48)&65535) {
		cp = aQ
		goto O
	}
	dH = dG
cd:
	if dH != c {
		cp = dH
		goto O
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(z))) = cc >> 1
	if w != 0 {
		goto ce
	}
	hs = float64(0)
cf:
	f = hs
	goto a
bE:
	if e8 != 0 {
		goto aq
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if iD == ag&255 {
		goto cg
	}
	fb = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if fb != 0 {
		dE = fb
		goto bF
	}
	goto M
cg:
	S = aP + 2
	dD = dC + 1
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if e9 == 0 {
		goto ci
	}
	if S != c {
		goto cj
	}
ck:
	jD = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jD
	goto a
ci:
	if q&20|base.B2i32(S == c) == 0 {
		goto cl
	}
	if o|base.B2i32(S == c) != 0 {
		goto cm
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if 128 <= A {
		goto cn
	}
	if 33 <= uint32(A) {
		ah = 0
		goto j
	}
	ah = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(A)) % 64)))
j:
	if ah&1 == 0 {
		goto i
	}
	ck = S + 2
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ck != c {
		goto cp
	}
	fa = c
cq:
	*(*int32)(unsafe.Add(a, uint32(z))) = (fa - n) >> 1
	if w != 0 {
		goto cr
	}
	hq = math.Float64frombits(uint64(0x7ff0000000000000))
cs:
	f = hq
	goto a
cj:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if e9 == iE {
		S = S + 2
		dD = dD + 1
		goto ch
	}
	goto ck
cl:
	jE = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jE
	goto a
cm:
	fa = S
	goto cq
cn:
	cj = 1
	if A <= 8191 {
		goto ct
	}
	switch A + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ah = cj
		goto j
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ax
	default:
	}
	if base.B2i32(A == 12288)|base.B2i32(A == 65279) != 0 {
		ah = cj
		goto j
	}
ax:
	ah = 0
	goto j
ct:
	if base.B2i32(A == 160)|base.B2i32(A == 5760) != 0 {
		ah = cj
		goto j
	}
	if A != 6158 {
		goto ax
	}
	ah = cj
	goto j
cp:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if 128 <= B {
		goto cu
	}
	if 33 <= uint32(B) {
		ai = 0
		goto k
	}
	ai = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(B)) % 64)))
k:
	if ai&1 != 0 {
		ck = ck + 2
		goto co
	}
	goto i
cu:
	cl = 1
	if B <= 8191 {
		goto cv
	}
	switch B + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ai = cl
		goto k
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ay
	default:
	}
	if base.B2i32(B == 12288)|base.B2i32(B == 65279) != 0 {
		ai = cl
		goto k
	}
ay:
	ai = 0
	goto k
cv:
	if base.B2i32(B == 160)|base.B2i32(B == 5760) != 0 {
		ai = cl
		goto k
	}
	if B != 6158 {
		goto ay
	}
	ai = cl
	goto k
cr:
	hq = math.Float64frombits(uint64(0xfff0000000000000))
	goto cs
bH:
	if q&20|base.B2i32(T == c) == 0 {
		goto cw
	}
	if o|base.B2i32(T == c) != 0 {
		goto cx
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if 128 <= C {
		goto cy
	}
	if 33 <= uint32(C) {
		aj = 0
		goto l
	}
	aj = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(C)) % 64)))
l:
	if aj&1 == 0 {
		goto i
	}
	cn = T + 2
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn != c {
		goto cA
	}
	fe = c
cB:
	*(*int32)(unsafe.Add(a, uint32(z))) = (fe - n) >> 1
	if w != 0 {
		goto cC
	}
	hr = math.Float64frombits(uint64(0x7ff8000000000000))
cD:
	f = hr
	goto a
bI:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if fd == iG {
		T = T + 2
		dF = dF + 1
		goto bG
	}
	goto bJ
cw:
	jG = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jG
	goto a
cx:
	fe = T
	goto cB
cy:
	cm = 1
	if C <= 8191 {
		goto cE
	}
	switch C + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aj = cm
		goto l
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto az
	default:
	}
	if base.B2i32(C == 12288)|base.B2i32(C == 65279) != 0 {
		aj = cm
		goto l
	}
az:
	aj = 0
	goto l
cE:
	if base.B2i32(C == 160)|base.B2i32(C == 5760) != 0 {
		aj = cm
		goto l
	}
	if C != 6158 {
		goto az
	}
	aj = cm
	goto l
cA:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	if 128 <= D {
		goto cF
	}
	if 33 <= uint32(D) {
		ak = 0
		goto m
	}
	ak = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(D)) % 64)))
m:
	if ak&1 != 0 {
		cn = cn + 2
		goto cz
	}
	goto i
cF:
	co = 1
	if D <= 8191 {
		goto cG
	}
	switch D + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ak = co
		goto m
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aA
	default:
	}
	if base.B2i32(D == 12288)|base.B2i32(D == 65279) != 0 {
		ak = co
		goto m
	}
aA:
	ak = 0
	goto m
cG:
	if base.B2i32(D == 160)|base.B2i32(D == 5760) != 0 {
		ak = co
		goto m
	}
	if D != 6158 {
		goto aA
	}
	ak = co
	goto m
cC:
	hr = math.Float64frombits(uint64(0xfff8000000000000))
	goto cD
P:
	if eG&1 == 0 {
		W = dp
		aN = dq
		goto d
	}
	aM = dp
	bn = dq
	goto h
aB:
	dp = y
	dq = hf + ab
	eG = b4
	goto P
n:
	hi = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hi
	js = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	jQ = *(*float64)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	jR = Fn18501(m, d+40, hi+bm, w, js, base.B2i32(o != 0), jQ, d+47)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z))) = (bl - n) >> 1
	f = jR
	goto a
cH:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bT
	if bS == 0 {
		dp = aC
		dq = bQ
		eG = bR
		goto P
	}
	bl = c
	bm = aC
	goto n
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = c7
	c8 = 0
	bb = base.B2i32(aF != c8) & gt
	if gs&65535 == 46 {
		goto cI
	}
	V = c7
	y = aE
	aH = c8
	g2 = aF
	b4 = bU
cJ:
	if g2|(base.B2i32(ag == 48)|aH) == 0 {
		goto cK
	}
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if jr|32 == 101 {
		goto cL
	}
	bh = V
	hf = aH
cM:
	if q&20|base.B2i32(bh == c) != 0 {
		goto cN
	}
	jO = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jO
	goto a
aD:
	if 9 < uint32((c4-48)&65535) {
		goto cO
	}
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	a9 = eh
	ej = c4
	gq = ei
	c5 = s
	c6 = 0
	ek = s
	el = s
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c6 <= 771 {
		goto cQ
	}
	aC = c5
	em = c6
	bQ = ek + 1
	bR = el | base.B2i32(ej&65535 != 48)
cR:
	if gq&1 != 0 {
		goto cS
	}
	bS = 0
cT:
	if gp == 0 {
		goto cU
	}
	aD = a9 + 2
	jg = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if 9 < uint32((jg-48)&65535) {
		goto cV
	}
	if c == aD {
		goto cW
	}
	en = a9 + 4
	if c == en {
		ba = aD
		goto Q
	}
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if gp != jh {
		ba = aD
		goto Q
	}
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	if 9 < uint32((ji-48)&65535) {
		ba = aD
		goto Q
	}
	bT = en
aE:
	if bT == c {
		goto cH
	}
	ba = bT
Q:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if uint32((eo-48)&65535) < 10 {
		a9 = ba
		ej = eo
		gq = bS
		c5 = aC
		c6 = em
		ek = bQ
		el = bR
		goto cP
	}
	c7 = ba
	gs = eo
	gt = bS
	aE = aC
	aF = em
	ab = bQ
	bU = bR
	goto aC
ca:
	eh = aP
	ei = 0
	c4 = ag
	goto aD
aw:
	if q&129 != 0 {
		goto cX
	}
	if dI&65535 != 48 {
		bP = Z
		goto aF
	}
cY:
	ee = Z
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = ee + 2
	if g == 0 {
		goto c0
	}
	if c == aB {
		goto c1
	}
	ef = ee + 4
	if c == ef {
		goto c2
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if g != gm {
		goto c3
	}
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(ef))))
	if 9 < uint32((jc-48)&65535) {
		c3 = aB
		goto aG
	}
	c2 = ef
c4:
	if c2 == c {
		ho = c2
		goto au
	}
	c3 = c2
aG:
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	eg = c3
	gn = jd
c5:
	if gn&65535 == 48 {
		ee = eg
		goto cZ
	}
	bP = eg
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bP
	je = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	eh = bP
	ei = int32(uint32(q&2) >> 1)
	c4 = je
	goto aD
O:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	Z = cp
	dI = iI
	goto aw
cb:
	dH = aQ
	goto cd
ce:
	hs = math.Float64frombits(uint64(0x8000000000000000))
	goto cf
cX:
	dJ = dI & 65535
	if dJ == 48 {
		goto cY
	}
	if base.B2i32(dJ != 120)&base.B2i32(dJ != 88) != 0 {
		bP = Z
		goto aF
	}
	bq = Z + 2
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bq
	if c == bq {
		goto c6
	}
	if q&128 != 0 {
		goto c7
	}
c8:
	fE = 0
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if uint32((fF-48)&65535) < 10 {
		a3 = fE
		goto aH
	}
	fG = fF - 65
	if base.B2i32(38 <= uint32(fG&65535))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(270582939711))>>(uint(base.I64_extend_i32_u(fG))%64)))&1 == 0) != 0 {
		goto b2
	}
	a3 = fE
aH:
	cG = 0
	iX = base.B2i32(o != cG)
	ht = *(*float64)(unsafe.Add(a, uint32(e)+16))
	fH = 48
	cH = d + fH
	iY = 1
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(iY)
	k = d + 844
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if fI == fH {
		goto c9
	}
	fL = dS
	fM = fI
da:
	p = fL
	x = fM
	H = 0
	bD = cG
	X = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = base.B2i32(uint32((x-48)&65535) < 10)
	if uint32((x-48)&65535) < 10 {
		goto db
	}
	bE = x & 65535
	if 97 <= uint32(bE) {
		goto dc
	}
	if 6 <= uint32((x-65)&65535) {
		goto aI
	}
	eL = 4294967241
aJ:
	if bD&1 != 0 {
		goto dd
	}
	aa = H
de:
	Y = (eL+base.I64_extend_i32_u(x)&65535)&4294967295 + X<<4
	dX = base.I32_wrap_i64(Y >> 53)
	if dX != 0 {
		goto df
	}
	if g == 0 {
		goto dg
	}
	J = p + 2
	fZ = 65535
	if base.B2i32(96 < uint32(x&fZ))|i0|base.B2i32(uint32((x-65)&fZ) <= 5) == 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J == c {
		goto di
	}
	cP = p + 4
	if c == cP {
		goto dj
	}
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if g != i5 {
		goto dk
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(cP))))
	if uint32((f0-48)&65535) < 10 {
		at = cP
		goto A
	}
	switch f0 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		at = cP
		goto A
	default:
		cQ = J
		d5 = aa
		d6 = bD
		eM = Y
	}
aK:
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	p = cQ
	x = i7
	H = d5
	bD = d6
	X = eM
	goto R
c6:
	jH = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jH
	goto a
c7:
	iJ = m.G0
	r = iJ - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	fh = cq - 48
	if uint32(fh&65535) < 10 {
		goto aL
	}
	switch cq - 46 {
	case 0:
		bu = bq
		fl = s
		goto aM
	default:
		i = s
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto aL
	}
b:
	m.G0 = r + 16
	if i != 0 {
		a3 = 1
		goto aH
	}
	goto c8
aN:
	al = 0
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if fr|32 != 112 {
		i = al
		goto b
	}
	if g == 0 {
		goto dl
	}
	am = by + 2
	if 5 < uint32((fr-97)&65535) {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	if am == c {
		i = al
		goto b
	}
	cy = by + 4
	if cy == c {
		cz = am
		goto aO
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if fs != g {
		fu = am
		dL = fs
		goto dn
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if uint32((ft-48)&65535) < 10 {
		aX = cy
		goto B
	}
	switch ft - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		aX = cy
		goto B
	default:
		cz = am
	}
aO:
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	fu = cz
	dL = iQ
dn:
	switch dL&65535 - 43 {
	case 0, 2:
		goto do
	default:
		fv = dL
	}
dp:
	if 9 < uint32((fv-48)&65535) {
		i = al
		goto b
	}
	dN = r + 8
	fw = r + 12
	bz = *(*int32)(unsafe.Add(a, uint32(dN)))
	if g == 0 {
		goto dq
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	fx = 64
	if base.B2i32(uint32((aY-48)&65535) <= 9)&base.B2i32(uint32(aY) < uint32(fx)) != 0 {
		goto aP
	}
	fy = 0
	fz = 0
	if base.B2i32(fy|base.B2i32(uint32(aY) < 97) == fz)&base.B2i32(uint32(aY) < 103)|base.B2i32(fy|base.B2i32(uint32(aY) < 65) == fz)&base.B2i32(uint32(aY) < 71) != 0 {
		goto aP
	}
	a0 = bz + 2
C:
	*(*int32)(unsafe.Add(a, uint32(dN))) = a0
	iT = *(*int32)(unsafe.Add(a, uint32(fw)))
	cA = base.B2i32(a0 == iT)
S:
	fC = cA
dr:
	if fC != 0 {
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(dQ))))
	if uint32((iU-48)&65535) <= 9 {
		goto ds
	}
	bB = dQ
dt:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bB
	if base.B2i32(o != 0)|base.B2i32(bB == c) != 0 {
		goto z
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if 128 <= F {
		goto du
	}
	if 33 <= uint32(F) {
		an = 0
		goto o
	}
	an = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(F)) % 64)))
o:
	if an&1 == 0 {
		i = al
		goto b
	}
	cE = bB + 2
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cE == c {
		goto z
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if 128 <= G {
		goto dw
	}
	if 33 <= uint32(G) {
		ao = 0
		goto p
	}
	ao = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(G)) % 64)))
p:
	if ao&1 != 0 {
		cE = cE + 2
		goto dv
	}
	i = al
	goto b
dx:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cu
	if fl == 0 {
		i = aT
		goto b
	}
	by = cu
	goto aN
aQ:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dK
	by = dK
	goto aN
aM:
	aT = 0
	cu = bu + 2
	if cu == c {
		i = aT
		goto b
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	fm = aU - 48
	fn = 65535
	if base.B2i32(base.B2i32(uint32(fm&fn) < 10)|base.B2i32(uint32((aU-97)&fn) < 6) == 0)&(base.B2i32(uint32(aU) < 65)|base.B2i32(70 < uint32(aU))) != 0 {
		goto dx
	}
	if g != 0 {
		goto dy
	}
	bv = bu + 4
T:
	if c == bv {
		i = aT
		goto b
	}
	cw = bv
U:
	U = cw
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	iO = base.B2i32(uint32((bw-48)&65535) < 10)
	if uint32((bw-48)&65535) < 10 {
		goto aR
	}
	switch bw - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aR
	default:
		dK = U
		goto aQ
	}
aL:
	if g != 0 {
		goto dz
	}
	br = Z + 4
V:
	if c != br {
		cs = br
		goto E
	}
	i = s
	goto b
E:
	E = cs
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	iL = base.B2i32(uint32((bs-48)&65535) < 10)
	if uint32((bs-48)&65535) < 10 {
		goto aS
	}
	switch bs - 46 {
	case 0:
		goto dA
	default:
		dK = E
		goto aQ
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto aS
	}
dz:
	aR = Z + 4
	fi = 65535
	if base.B2i32(uint32(fh&fi) < 10)|base.B2i32(96 < uint32(cq))|base.B2i32(uint32((cq-65)&fi) <= 5) == 0 {
		goto dB
	}
	if aR == c {
		i = s
		goto b
	}
	cr = Z + 6
	if cr == c {
		cs = aR
		goto E
	}
	iK = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if iK != g {
		cs = aR
		goto E
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if uint32((fj-48)&65535) < 10 {
		br = cr
		goto V
	}
	switch fj - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		br = cr
		goto V
	default:
		cs = aR
		goto E
	}
dB:
	br = aR
	goto V
dC:
	i = 0
	goto b
G:
	if c != bt {
		E = bt
		goto F
	}
	goto dC
dA:
	bu = E
	fl = 1
	goto aM
aS:
	if g == 0 {
		goto dD
	}
	aS = E + 2
	if base.B2i32(96 < uint32(bs))|iL|base.B2i32(uint32((bs-65)&65535) <= 5) == 0 {
		goto dE
	}
	if c == aS {
		goto dF
	}
	ct = E + 4
	if ct == c {
		E = aS
		goto F
	}
	iM = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if iM != g {
		E = aS
		goto F
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if uint32((fk-48)&65535) < 10 {
		bt = ct
		goto G
	}
	switch fk - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bt = ct
		goto G
	default:
		E = aS
		goto F
	}
dD:
	bt = E + 2
	goto G
dE:
	bt = aS
	goto G
dF:
	i = 0
	goto b
dy:
	aV = bu + 4
	fo = 65535
	if base.B2i32(uint32(fm&fo) < 10)|base.B2i32(96 < uint32(aU))|base.B2i32(uint32((aU-65)&fo) <= 5) == 0 {
		goto dG
	}
	if aV == c {
		i = aT
		goto b
	}
	cv = bu + 6
	if cv == c {
		cw = aV
		goto U
	}
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if iN != g {
		cw = aV
		goto U
	}
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	if uint32((fp-48)&65535) < 10 {
		bv = cv
		goto T
	}
	switch fp - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bv = cv
		goto T
	default:
		cw = aV
		goto U
	}
dG:
	bv = aV
	goto T
dH:
	i = aT
	goto b
aR:
	if g == 0 {
		goto dI
	}
	aW = U + 2
	if base.B2i32(96 < uint32(bw))|iO|base.B2i32(uint32((bw-65)&65535) <= 5) == 0 {
		goto dJ
	}
	if c == aW {
		i = aT
		goto b
	}
	cx = U + 4
	if cx == c {
		U = aW
		goto D
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if iP != g {
		U = aW
		goto D
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	if uint32((fq-48)&65535) < 10 {
		bx = cx
		goto W
	}
	switch fq - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bx = cx
	default:
		U = aW
		goto D
	}
W:
	if c != bx {
		U = bx
		goto D
	}
	goto dH
dI:
	bx = U + 2
	goto W
dJ:
	bx = aW
	goto W
B:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aX
	if aX == c {
		i = al
		goto b
	}
	cz = aX
	goto aO
dl:
	aX = by + 2
	goto B
dm:
	aX = am
	goto B
do:
	dM = fu + 2
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dM
	if dM == c {
		i = al
		goto b
	}
	iR = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	fv = iR
	goto dp
z:
	i = 1
	goto b
dq:
	a0 = bz + 2
	goto C
aP:
	dO = bz + 2
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	fA = *(*int32)(unsafe.Add(a, uint32(fw)))
	if fA == dO {
		goto dK
	}
	dP = 0
	bA = bz + 4
	if bA == fA {
		cA = dP
		goto S
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	if iS != g {
		cA = dP
		goto S
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if base.B2i32(uint32((aZ-48)&65535) <= 9)&base.B2i32(uint32(aZ) < uint32(fx)) != 0 {
		a0 = bA
		goto C
	}
	fB = 0
	if base.B2i32(fB|base.B2i32(uint32(aZ) < 97) == 0)&base.B2i32(uint32(aZ) < 103) != 0 {
		a0 = bA
		goto C
	}
	if fB|base.B2i32(uint32(aZ) < 65)|base.B2i32(71 <= uint32(aZ)) != 0 {
		cA = dP
		goto S
	}
	a0 = bA
	goto C
dK:
	fC = 1
	goto dr
ds:
	dR = dQ
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = dR + 2
	if g == 0 {
		goto dM
	}
	if a1 == c {
		goto z
	}
	cB = dR + 4
	if c == cB {
		goto dN
	}
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if g != iV {
		goto dO
	}
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	if uint32((fD-48)&65535) < 10 {
		cC = cB
		goto X
	}
	switch fD - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		cC = cB
		goto X
	default:
		a2 = a1
	}
Y:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if uint32((iW-48)&65535) < 10 {
		dR = a2
		goto dL
	}
	bB = a2
	goto dt
X:
	if cC == c {
		goto z
	}
	a2 = cC
	goto Y
dM:
	cC = a1
	goto X
dN:
	a2 = a1
	goto Y
dO:
	a2 = a1
	goto Y
du:
	cD = 1
	if F <= 8191 {
		goto dP
	}
	switch F + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		an = cD
		goto o
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aT
	default:
	}
	if base.B2i32(F == 12288)|base.B2i32(F == 65279) != 0 {
		an = cD
		goto o
	}
aT:
	an = 0
	goto o
dP:
	if base.B2i32(F == 160)|base.B2i32(F == 5760) != 0 {
		an = cD
		goto o
	}
	if F != 6158 {
		goto aT
	}
	an = cD
	goto o
dw:
	cF = 1
	if G <= 8191 {
		goto dQ
	}
	switch G + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ao = cF
		goto p
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aU
	default:
	}
	if base.B2i32(G == 12288)|base.B2i32(G == 65279) != 0 {
		ao = cF
		goto p
	}
aU:
	ao = 0
	goto p
dQ:
	if base.B2i32(G == 160)|base.B2i32(G == 5760) != 0 {
		ao = cF
		goto p
	}
	if G != 6158 {
		goto aU
	}
	ao = cF
	goto p
H:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if jb != 0 {
		f = b5
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+844))
	if base.B2i32(ff == 0)|base.B2i32(c == bO) != 0 {
		c1 = bO
		goto Z
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	if 128 <= L {
		goto dR
	}
	if 33 <= uint32(L) {
		az = 0
		goto q
	}
	az = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(L)) % 64)))
q:
	if az&1 == 0 {
		c1 = bO
		goto Z
	}
	a8 = bO + 2
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == c {
		c1 = a8
		goto Z
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if 128 <= N {
		goto dT
	}
	if 33 <= uint32(N) {
		aA = 0
		goto r
	}
	aA = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(N)) % 64)))
r:
	if aA&1 != 0 {
		a8 = a8 + 2
		goto dS
	}
	c1 = a8
Z:
	*(*int32)(unsafe.Add(a, uint32(z))) = (c1 - n) >> 1
	f = b5
	goto a
aV:
	ja = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(ja)
	if w != 0 {
		goto dU
	}
	hv = float64(0)
dV:
	b5 = hv
	goto H
c9:
	dT = dS
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = dT + 2
	if g == 0 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap == c {
		goto aV
	}
	cI = dT + 4
	if c == cI {
		goto dY
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if g != fJ {
		goto dZ
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if uint32((fK-48)&65535) < 10 {
		bC = cI
		goto aa
	}
	switch fK - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bC = cI
		goto aa
	default:
		cJ = ap
	}
aW:
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	dU = cJ
	dV = iZ
d0:
	if dV&65535 == 48 {
		dT = dU
		goto dW
	}
	fL = dU
	fM = dV
	goto da
aa:
	*(*int32)(unsafe.Add(a, uint32(k))) = bC
	if bC == c {
		goto aV
	}
	cJ = bC
	goto aW
dX:
	bC = ap
	goto aa
dY:
	cJ = ap
	goto aW
dZ:
	dU = ap
	dV = fJ
	goto d0
ab:
	b5 = eI
	goto H
aX:
	if ac != 0 {
		goto d1
	}
	gi = 0
d2:
	if gi == 0 {
		goto d3
	}
	if 9007199254740992 <= uint64(ac) {
		goto d4
	}
	a7 = cX
	dv = ac
d5:
	if 971 < a7 {
		ds = math.Float64frombits(uint64(0x7ff0000000000000))
		goto aY
	}
	if a7 < -1074 {
		ds = float64(0)
		goto aY
	}
	hG = dv & 4503599627370496
	hH = 0
	if base.B2i32(a7 == -1074)|base.B2i32(hG != hH) == 0 {
		goto d6
	}
	cY = a7
	ed = base.B2i32(hG == hH)
	eQ = dv
aZ:
	hJ = base.I64_extend_i32_u(cY+1075) << 52
	if ed&1 != 0 {
		goto d7
	}
	hK = hJ
d8:
	if cY == -1074 {
		goto d9
	}
	hL = hJ
ea:
	ds = base.F64_reinterpret_i64(eQ&4503599627370495 | hL)
aY:
	if w != 0 {
		goto eb
	}
	hu = ds
ec:
	eI = hu
	goto ab
a0:
	if g == 0 {
		goto ed
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if uint32((f5-48)&65535) < 10 {
		goto a1
	}
	switch f5 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a1
	default:
	}
	bH = a6 + 2
ac:
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	bI = bH
ad:
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	d8 = bI
	f8 = i8
ee:
	cV = 0
	switch f8&65535 - 43 {
	case 0:
		f9 = cV
		goto a2
	default:
		d9 = d8
		gb = cV
	case 2:
		goto ef
	}
eg:
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	if 9 < uint32((gc-48)&65535) {
		bN = cV
		goto ae
	}
	bJ = cV
	gd = gc
	ea = d9
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = bJ >> 31
	if uint32(bJ^ge-ge) < 97201 {
		goto ei
	}
	bK = bJ
ej:
	ay = ea + 2
	if g == 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay == c {
		bN = bK
		goto ae
	}
	cW = ea + 4
	if c == cW {
		goto el
	}
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if g != i9 {
		goto em
	}
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(cW))))
	if uint32((gf-48)&65535) < 10 {
		bL = cW
		goto af
	}
	switch gf - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bL = cW
		goto af
	default:
		bM = ay
	}
ag:
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if uint32((gg-48)&65535) < 10 {
		bJ = bK
		gd = gg
		ea = bM
		goto eh
	}
	bN = bK
ae:
	if gb != 0 {
		goto en
	}
	gh = bN
eo:
	cX = gh + f4
	ac = hD
	goto aX
s:
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(f3)
	if a3 == f3 {
		cX = aw
		ac = aO
		goto aX
	}
	a6 = a5
	f4 = aw
	hD = aO
	goto a0
ep:
	if o != cG {
		goto eq
	}
	if au == c {
		goto er
	}
	if a3 != 0 {
		goto es
	}
	d7 = au
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	if 128 <= K {
		goto eu
	}
	if 33 <= uint32(K) {
		av = 0
		goto t
	}
	av = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(K)) % 64)))
t:
	if av&1 == 0 {
		eI = ht
		goto ab
	}
	cS = d7 + 2
	*(*int32)(unsafe.Add(a, uint32(k))) = cS
	if cS != c {
		d7 = cS
		goto et
	}
	cT = cS
ah:
	f1 = 1
	f2 = f1 << (uint(bF-f1) % 32)
	if f2 < fT {
		goto ev
	}
	if f2 != fT {
		du = dt
		goto a3
	}
	du = dt + base.I64_extend_i32_u(base.I32_wrap_i64(dt)|(d1^-1))&1
a3:
	hC = int64(uint64(du) >> 53)
	a5 = cT
	aw = cN + base.I32_wrap_i64(hC)&1
	aO = du >> (uint(hC&1) % 64)
	goto s
ai:
	goto ep
db:
	eL = 4294967248
	goto aJ
aI:
	if a3 != 0 {
		goto ew
	}
ex:
	if o != cG {
		goto ey
	}
	if p == c {
		goto ez
	}
	dW = p
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(dW))))
	if 128 <= I {
		goto eB
	}
	if 33 <= uint32(I) {
		aq = 0
		goto u
	}
	aq = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(I)) % 64)))
u:
	if aq&1 == 0 {
		eI = ht
		goto ab
	}
	cL = dW + 2
	*(*int32)(unsafe.Add(a, uint32(k))) = cL
	if cL != c {
		dW = cL
		goto eA
	}
	a5 = cL
	aw = H
	aO = X
	goto s
dc:
	if 103 <= uint32(bE) {
		goto aI
	}
	eL = 4294967209
	goto aJ
eC:
	fN = p + 2
	*(*int32)(unsafe.Add(a, uint32(k))) = fN
	cQ = fN
	d5 = H
	d6 = 1
	eM = X
	goto aK
eD:
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(i1)
	a6 = p
	f4 = H
	hD = X
	goto a0
ew:
	if bE == 46 {
		goto eC
	}
	if base.B2i32(bE == 80)|base.B2i32(bE == 112) != 0 {
		goto eD
	}
	goto ex
ey:
	a5 = p
	aw = H
	aO = X
	goto s
ez:
	a5 = p
	aw = H
	aO = X
	goto s
eB:
	cK = 1
	if I <= 8191 {
		goto eE
	}
	switch I + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aq = cK
		goto u
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto a4
	default:
	}
	if base.B2i32(I == 12288)|base.B2i32(I == 65279) != 0 {
		aq = cK
		goto u
	}
a4:
	aq = 0
	goto u
eE:
	if base.B2i32(I == 160)|base.B2i32(I == 5760) != 0 {
		aq = cK
		goto u
	}
	if I != 6158 {
		goto a4
	}
	aq = cK
	goto u
dd:
	aa = H - 4
	goto de
df:
	fO = 1
	if 2 <= dX {
		goto eF
	}
	bF = fO
eG:
	dt = Y >> (uint(base.I64_extend_i32_u(bF)) % 64)
	fS = -1
	fT = base.I32_wrap_i64(Y) & int32(int64(fS<<(uint(bF)%32))^int64(fS))
	cM = p
	dZ = x
	cN = aa + bF
	d0 = bD
	d1 = 1
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto eI
	}
	if uint32((dZ-48)&65535) < 10 {
		goto a5
	}
	switch dZ&65535 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a5
	default:
	}
eI:
	a4 = cM + 2
a6:
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 == c {
		au = a4
		goto ai
	}
	as = a4
aj:
	if a3 == 0 {
		goto eJ
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if fV != 46 {
		goto eK
	}
	fW = as + 2
	*(*int32)(unsafe.Add(a, uint32(k))) = fW
	d2 = fW
	fX = 1
eL:
	i3 = int32(*(*uint16)(unsafe.Add(a, uint32(d2))))
	d3 = d2
	bG = i3
	d4 = fX
eM:
	if uint32((bG-48)&65535) < 10 {
		goto a7
	}
	switch bG&65535 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a7
	default:
		au = d3
		goto ai
	}
eF:
	dY = dX
	fP = fO
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = 1
	fR = fP + fQ
	if 3 < uint32(dY) {
		dY = int32(uint32(dY) >> (uint(fQ) % 32))
		fP = fR
		goto eN
	}
	bF = fR
	goto eG
a5:
	ar = cM + 2
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar == c {
		goto eO
	}
	cO = cM + 4
	if cO == c {
		as = ar
		goto aj
	}
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if i2 != g {
		as = ar
		goto aj
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	if uint32((fU-48)&65535) < 10 {
		a4 = cO
		goto a6
	}
	switch fU - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		a4 = cO
		goto a6
	default:
		as = ar
		goto aj
	}
eO:
	au = ar
	goto ai
eJ:
	d2 = as
	fX = d0
	goto eL
eK:
	d3 = as
	bG = fV
	d4 = d0
	goto eM
a7:
	if d4&1 != 0 {
		goto eP
	}
	fY = cN + 4
eQ:
	cM = d3
	dZ = bG
	cN = fY
	d0 = d4
	d1 = d1 & base.B2i32(bG&65535 == 48)
	goto eH
eP:
	fY = cN
	goto eQ
A:
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at == c {
		a5 = at
		aw = aa
		aO = Y
		goto s
	}
	cQ = at
	d5 = aa
	d6 = bD
	eM = Y
	goto aK
dg:
	at = p + 2
	goto A
dh:
	at = J
	goto A
di:
	a5 = J
	aw = aa
	aO = Y
	goto s
dj:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	p = J
	x = i4
	H = aa
	X = Y
	goto R
dk:
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	p = J
	x = i6
	H = aa
	X = Y
	goto R
eq:
	cT = au
	goto ah
er:
	cT = au
	goto ah
es:
	cT = au
	goto ah
eu:
	cR = 1
	if K <= 8191 {
		goto eR
	}
	switch K + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		av = cR
		goto t
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto a8
	default:
	}
	if base.B2i32(K == 12288)|base.B2i32(K == 65279) != 0 {
		av = cR
		goto t
	}
a8:
	av = 0
	goto t
eR:
	if base.B2i32(K == 160)|base.B2i32(K == 5760) != 0 {
		av = cR
		goto t
	}
	if K != 6158 {
		goto a8
	}
	av = cR
	goto t
ev:
	du = dt + 1
	goto a3
ed:
	bH = a6 + 2
	goto ac
a1:
	ax = a6 + 2
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax == c {
		bI = ax
		goto ad
	}
	cU = a6 + 4
	if cU == c {
		bI = ax
		goto ad
	}
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if f6 != g {
		d8 = ax
		f8 = f6
		goto ee
	}
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(cU))))
	if uint32((f7-48)&65535) < 10 {
		bH = cU
		goto ac
	}
	switch f7 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bH = cU
		goto ac
	default:
		bI = ax
		goto ad
	}
a2:
	ga = d8 + 2
	*(*int32)(unsafe.Add(a, uint32(k))) = ga
	d9 = ga
	gb = f9
	goto eg
ef:
	f9 = 1
	goto a2
ei:
	bK = bJ*10 + gd&65535 - 48
	goto ej
af:
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL == c {
		bN = bK
		goto ae
	}
	bM = bL
	goto ag
ek:
	bL = ay
	goto af
el:
	bM = ay
	goto ag
em:
	bM = ay
	goto ag
en:
	gh = 0 - bN
	goto eo
d1:
	gi = cX
	goto d2
d3:
	if w != 0 {
		goto eS
	}
	hE = ac
eT:
	b5 = base.F64_convert_i64_s(hE)
	goto H
eS:
	if ac == 0 {
		b5 = math.Float64frombits(uint64(0x8000000000000000))
		goto H
	}
	hE = 0 - ac
	goto eT
d4:
	gj = cX
	eN = ac
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = gj + 1
	hF = int64(uint64(eN) >> 1)
	if 18014398509481983 < uint64(eN) {
		gj = gk
		eN = hF
		goto eU
	}
	a7 = gk
	dv = hF
	goto d5
d6:
	eb = a7
	eO = dv
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = eb - 1
	eP = eO << 1
	hI = eO & 2251799813685248
	gl = base.B2i32(hI == 0)
	if eb < -1072 {
		cY = ec
		ed = gl
		eQ = eP
		goto aZ
	}
	if hI == 0 {
		eb = ec
		eO = eP
		goto eV
	}
	cY = ec
	ed = gl
	eQ = eP
	goto aZ
d7:
	hK = 0
	goto d8
d9:
	hL = hK
	goto ea
eb:
	hu = base.F64_neg(ds)
	goto ec
dU:
	hv = math.Float64frombits(uint64(0x8000000000000000))
	goto dV
dR:
	cZ = 1
	if L <= 8191 {
		goto eW
	}
	switch L + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		az = cZ
		goto q
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto a9
	default:
	}
	if base.B2i32(L == 12288)|base.B2i32(L == 65279) != 0 {
		az = cZ
		goto q
	}
a9:
	az = 0
	goto q
eW:
	if base.B2i32(L == 160)|base.B2i32(L == 5760) != 0 {
		az = cZ
		goto q
	}
	if L != 6158 {
		goto a9
	}
	az = cZ
	goto q
dT:
	c0 = 1
	if N <= 8191 {
		goto eX
	}
	switch N + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aA = c0
		goto r
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ba
	default:
	}
	if base.B2i32(N == 12288)|base.B2i32(N == 65279) != 0 {
		aA = c0
		goto r
	}
ba:
	aA = 0
	goto r
eX:
	if base.B2i32(N == 160)|base.B2i32(N == 5760) != 0 {
		aA = c0
		goto r
	}
	if N != 6158 {
		goto ba
	}
	aA = c0
	goto r
c0:
	c2 = aB
	goto c4
c1:
	ho = aB
	goto au
c2:
	c3 = aB
	goto aG
c3:
	eg = aB
	gn = gm
	goto c5
cO:
	c7 = eh
	gs = c4
	gt = ei
	aE = s
	aF = 0
	ab = s
	bU = s
	goto aC
cQ:
	*(*uint8)(unsafe.Add(a, uint32(d+48+c5))) = uint8(ej)
	gr = 1
	aC = c5 + gr
	em = c6 + gr
	bQ = ek
	bR = el
	goto cR
cS:
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	bS = base.B2i32(uint32(jf) < 56)
	goto cT
cU:
	bT = a9 + 2
	goto aE
cV:
	bT = aD
	goto aE
cW:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = aD
	if bS != 0 {
		bl = c
		bm = aC
		goto n
	}
	dp = aC
	dq = bQ
	eG = bR
	goto P
cI:
	gu = 0
	if base.B2i32(bb == gu)|o == gu {
		goto eY
	}
	if bb != 0 {
		goto eZ
	}
	ep = d + 844
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	gv = d + 840
	bV = *(*int32)(unsafe.Add(a, uint32(ep)))
	if bc == 0 {
		goto e0
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	gw = 58
	if base.B2i32(uint32((c9-48)&65535) <= 9)&base.B2i32(uint32(c9) < uint32(gw)) != 0 {
		goto bb
	}
	gx = 1
	gy = base.B2i32(uint32(c9) < 97)
	gz = 0
	gA = base.B2i32(uint32(c9) < 65)
	if base.B2i32(gx|gy == gz)&gy|base.B2i32(gx|gA == gz)&gA != 0 {
		goto bb
	}
	bd = bV + 2
I:
	*(*int32)(unsafe.Add(a, uint32(ep))) = bd
	jk = *(*int32)(unsafe.Add(a, uint32(gv)))
	da = base.B2i32(bd == jk)
ak:
	gF = da
e1:
	if gF != 0 {
		goto e2
	}
	gG = *(*int32)(unsafe.Add(a, uint32(d)+844))
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gG))))
	if aF|base.B2i32(gH != 48) == 0 {
		goto e3
	}
	ev = gG
	ew = gH
	ex = c8
e4:
	if uint32((ew-48)&65535) <= 9 {
		goto e5
	}
	eE = ev
	gY = aE
	gZ = ex
	g0 = aF
	g1 = bU
e6:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = eE
	V = eE
	y = gY
	aH = gZ
	g2 = g0
	b4 = g1
	goto cJ
eY:
	jI = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jI
	goto a
eZ:
	bl = c7
	bm = aE
	goto n
e0:
	bd = bV + 2
	goto I
bb:
	eq = bV + 2
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq
	gB = *(*int32)(unsafe.Add(a, uint32(gv)))
	if gB == eq {
		goto e7
	}
	er = 0
	bW = bV + 4
	if bW == gB {
		da = er
		goto ak
	}
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(eq))))
	if jj != bc {
		da = er
		goto ak
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if base.B2i32(uint32((bX-48)&65535) <= 9)&base.B2i32(uint32(bX) < uint32(gw)) != 0 {
		bd = bW
		goto I
	}
	gC = 1
	gD = base.B2i32(uint32(bX) < 97)
	if base.B2i32(gC|gD == 0)&gD != 0 {
		bd = bW
		goto I
	}
	gE = 65
	if gC|base.B2i32(uint32(bX) < uint32(gE))|base.B2i32(uint32(gE) <= uint32(bX)) != 0 {
		da = er
		goto ak
	}
	bd = bW
	goto I
e7:
	gF = 1
	goto e1
e2:
	if base.B2i32(ag == 48)|aF != 0 {
		goto b9
	}
	jJ = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jJ
	goto a
e3:
	gI = c8
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = d + 844
	gJ = d + 840
	bY = *(*int32)(unsafe.Add(a, uint32(es)))
	if bc == 0 {
		goto e9
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	gK = 58
	if base.B2i32(uint32((db-48)&65535) <= 9)&base.B2i32(uint32(db) < uint32(gK)) != 0 {
		goto bc
	}
	gL = 1
	gM = base.B2i32(uint32(db) < 97)
	gN = 0
	gO = base.B2i32(uint32(db) < 65)
	if base.B2i32(gL|gM == gN)&gM|base.B2i32(gL|gO == gN)&gO != 0 {
		goto bc
	}
	be = bY + 2
J:
	*(*int32)(unsafe.Add(a, uint32(es))) = be
	jm = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dc = base.B2i32(be == jm)
al:
	gT = dc
fa:
	if gT != 0 {
		goto fb
	}
	gU = gI - 1
	gV = *(*int32)(unsafe.Add(a, uint32(d)+844))
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(gV))))
	if gW == 48 {
		gI = gU
		goto e8
	}
	ev = gV
	ew = gW
	ex = gU
	goto e4
e9:
	be = bY + 2
	goto J
bc:
	et = bY + 2
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	gP = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if gP == et {
		goto fc
	}
	eu = 0
	bZ = bY + 4
	if bZ == gP {
		dc = eu
		goto al
	}
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	if jl != bc {
		dc = eu
		goto al
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	if base.B2i32(uint32((b0-48)&65535) <= 9)&base.B2i32(uint32(b0) < uint32(gK)) != 0 {
		be = bZ
		goto J
	}
	gQ = 1
	gR = base.B2i32(uint32(b0) < 97)
	if base.B2i32(gQ|gR == 0)&gR != 0 {
		be = bZ
		goto J
	}
	gS = 65
	if gQ|base.B2i32(uint32(b0) < uint32(gS))|base.B2i32(uint32(gS) <= uint32(b0)) != 0 {
		dc = eu
		goto al
	}
	be = bZ
	goto J
fc:
	gT = 1
	goto fa
fb:
	jn = *(*int32)(unsafe.Add(a, uint32(d)+844))
	*(*int32)(unsafe.Add(a, uint32(z))) = (jn - n) >> 1
	if w != 0 {
		goto fd
	}
	hw = float64(0)
fe:
	f = hw
	goto a
fd:
	hw = math.Float64frombits(uint64(0x8000000000000000))
	goto fe
e5:
	b1 = ev
	ey = ew
	dd = aE
	ez = ex
	de = aF
	eA = bU
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if de <= 771 {
		goto fg
	}
	b2 = dd
	df = ez
	eC = de
	dg = eA | base.B2i32(ey&65535 != 48)
fh:
	if bc == 0 {
		goto fi
	}
	aG = b1 + 2
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	if 9 < uint32((jo-48)&65535) {
		goto fj
	}
	if c == aG {
		goto fk
	}
	eD = b1 + 4
	if c == eD {
		goto fl
	}
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if bc != jp {
		goto fm
	}
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(eD))))
	if 9 < uint32((jq-48)&65535) {
		bf = aG
		goto am
	}
	b3 = eD
bd:
	if b3 == c {
		hj = b3
		goto av
	}
	bf = b3
am:
	gX = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if uint32((gX-48)&65535) < 10 {
		b1 = bf
		ey = gX
		dd = b2
		ez = df
		de = eC
		eA = dg
		goto ff
	}
	eE = bf
	gY = b2
	gZ = df
	g0 = eC
	g1 = dg
	goto e6
fg:
	*(*uint8)(unsafe.Add(a, uint32(d+48+dd))) = uint8(ey)
	eB = 1
	b2 = dd + eB
	df = ez - eB
	eC = de + eB
	dg = eA
	goto fh
fi:
	b3 = b1 + 2
	goto bd
fj:
	b3 = aG
	goto bd
fk:
	hj = aG
	goto av
fl:
	bf = aG
	goto am
fm:
	bf = aG
	goto am
cK:
	jK = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jK
	goto a
cN:
	if o|base.B2i32(bh == c) == 0 {
		goto fn
	}
	bj = bh
fo:
	hh = 0
	if base.B2i32(ff == hh)|base.B2i32(bj == c) == hh {
		goto fp
	}
	if bb == 0 {
		goto aB
	}
	bl = bj
	bm = y
	goto n
be:
	if o != 0 {
		goto fq
	}
	jP = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jP
	goto a
cL:
	g3 = 0
	if base.B2i32(bb == g3)|o == g3 {
		goto fr
	}
	if bb != 0 {
		goto fs
	}
	eF = V + 2
	if c == eF {
		goto ft
	}
	g5 = 43
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	switch g6 - g5 {
	case 0, 2:
		goto fu
	default:
		g9 = g5
		dh = eF
	}
fv:
	if c == dh {
		goto be
	}
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(dh))))
	if uint32((ha-58)&65535) < 65526 {
		goto be
	}
	bg = dh + 2
	di = 0
	hb = ha
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = hb & 65535
	if 107374182 <= di {
		goto fx
	}
fy:
	dj = di*10 + hc - 48
fz:
	if bg != c {
		goto fA
	}
fB:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bg
	if g9&255 == 45 {
		goto fC
	}
	he = dj
fD:
	bh = bg
	hf = he + aH
	goto cM
fr:
	jL = *(*float64)(unsafe.Add(a, uint32(e)+16))
	f = jL
	goto a
fs:
	bl = V
	bm = y
	goto n
ft:
	if o == 0 {
		jM = *(*float64)(unsafe.Add(a, uint32(e)+16))
		f = jM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = V
	g4 = aH + ab
	if b4&1 != 0 {
		aM = y
		bn = g4
		goto h
	}
	W = y
	aN = g4
	goto d
fu:
	g7 = V + 4
	if g7 != c {
		g9 = g6
		dh = g7
		goto fv
	}
	if o == 0 {
		jN = *(*float64)(unsafe.Add(a, uint32(e)+16))
		f = jN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = V
	g8 = aH + ab
	if b4&1 != 0 {
		aM = y
		bn = g8
		goto h
	}
	W = y
	aN = g8
	goto d
fx:
	if base.B2i32(di != 107374182)|base.B2i32(51 < uint32(hc)) != 0 {
		dj = 1073741823
		goto fz
	}
	goto fy
fA:
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if uint32((hd-48)&65535) < 10 {
		bg = bg + 2
		di = dj
		hb = hd
		goto fw
	}
	goto fB
fC:
	he = 0 - dj
	goto fD
fq:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = V
	hg = aH + ab
	if b4&1 != 0 {
		aM = y
		bn = hg
		goto h
	}
	W = y
	aN = hg
	goto d
fn:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if 128 <= O {
		goto fE
	}
	if 33 <= uint32(O) {
		aI = 0
		goto v
	}
	aI = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(O)) % 64)))
v:
	if aI&1 == 0 {
		goto i
	}
	bi = bh + 2
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bi != c {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bi
	bj = bi
	goto fo
fE:
	dk = 1
	if O <= 8191 {
		goto fH
	}
	switch O + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aI = dk
		goto v
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto bf
	default:
	}
	if base.B2i32(O == 12288)|base.B2i32(O == 65279) != 0 {
		aI = dk
		goto v
	}
bf:
	aI = 0
	goto v
fH:
	if base.B2i32(O == 160)|base.B2i32(O == 5760) != 0 {
		aI = dk
		goto v
	}
	if O != 6158 {
		goto bf
	}
	aI = dk
	goto v
fG:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if 128 <= P {
		goto fI
	}
	if 33 <= uint32(P) {
		aJ = 0
		goto w
	}
	aJ = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(P)) % 64)))
w:
	if aJ&1 != 0 {
		bi = bi + 2
		goto fF
	}
	goto i
fI:
	dl = 1
	if P <= 8191 {
		goto fJ
	}
	switch P + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aJ = dl
		goto w
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto bg
	default:
	}
	if base.B2i32(P == 12288)|base.B2i32(P == 65279) != 0 {
		aJ = dl
		goto w
	}
bg:
	aJ = 0
	goto w
fJ:
	if base.B2i32(P == 160)|base.B2i32(P == 5760) != 0 {
		aJ = dl
		goto w
	}
	if P != 6158 {
		goto bg
	}
	aJ = dl
	goto w
fp:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if 128 <= Q {
		goto fK
	}
	if 33 <= uint32(Q) {
		aK = 0
		goto x
	}
	aK = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(Q)) % 64)))
x:
	if aK&1 == 0 {
		do = bj
		goto bh
	}
	bk = bj + 2
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk == c {
		do = bk
		goto bh
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if 128 <= R {
		goto fM
	}
	if 33 <= uint32(R) {
		aL = 0
		goto y
	}
	aL = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(R)) % 64)))
y:
	if aL&1 != 0 {
		bk = bk + 2
		goto fL
	}
	do = bk
bh:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = do
	if bb == 0 {
		goto aB
	}
	bl = do
	bm = y
	goto n
fK:
	dm = 1
	if Q <= 8191 {
		goto fN
	}
	switch Q + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aK = dm
		goto x
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto bi
	default:
	}
	if base.B2i32(Q == 12288)|base.B2i32(Q == 65279) != 0 {
		aK = dm
		goto x
	}
bi:
	aK = 0
	goto x
fN:
	if base.B2i32(Q == 160)|base.B2i32(Q == 5760) != 0 {
		aK = dm
		goto x
	}
	if Q != 6158 {
		goto bi
	}
	aK = dm
	goto x
fM:
	dn = 1
	if R <= 8191 {
		goto fO
	}
	switch R + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aL = dn
		goto y
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto bj
	default:
	}
	if base.B2i32(R == 12288)|base.B2i32(R == 65279) != 0 {
		aL = dn
		goto y
	}
bj:
	aL = 0
	goto y
fO:
	if base.B2i32(R == 160)|base.B2i32(R == 5760) != 0 {
		aL = dn
		goto y
	}
	if R != 6158 {
		goto bj
	}
	aL = dn
	goto y
b7:
	hy = base.F64_neg(hx)
	goto b8
b3:
	hz = math.Float64frombits(uint64(0x8000000000000000))
	goto b4
}
func Fn18659(m *base.Module, l0 int32, l1 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn19109(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a5, j6, b, e, j7, j8, G, J, j9, C, aj, cY, K, a6, ka, cZ int32
	var kb, eX, kc, kd, ke, kf, eY, eZ, c0, kg, kh, ki, a7, kj, kk, e0 int32
	var e1, c1, e2, aH, aI, e3, e4, bY, bZ, aJ, aK, e5, b0, e6, e7, e8 int32
	var c2, c3, e9, bn, aL, fa, ak, fb, al, kl, fc, fd, km, c4, kn, c5 int32
	var c6, ko, b1, b2, fe, Y, a8, kp, bo, ff, fg, fh, a9, aM, c7, fi int32
	var ba, L, b3, c8, fj, kq, kr, c9, fk, bp, Z, fl, b4, fm, ks, da int32
	var kt, fn, ku, bb, db, fo, b5, dc, dd, fp, fq, fr, fs, am, N, an int32
	var b6, de, df, dg, kv, dh, di, b7, dj, dk, dl, dm, dn, kw, do, dp int32
	var dq, b8, dr, b9, ca, cb, cc, bc, bq, O, ft, fu, ds, fv, dt, kx int32
	var du, fw, fx, fy, fz, fA, fB, P, fC, Q, ky, fD, kz, fE, kA, fF int32
	var kB, fG, kC, fH, kD, fI, kE, fJ, kF, cd, fK, fL, fM, dv, dw, dx int32
	var fN, kG, fO, fP, fQ, dy, ce, cf, fR, cg, ch, kH, kI, fS, kJ, kK int32
	var fT, fU, dz, kL, kM, kN, kO, ao, ci, aN, fV, br, kP, aO, dA, fW int32
	var bs, fX, kQ, fY, dB, dC, kR, fZ, kS, kT, kU, f0, f1, f2, kV, f3 int32
	var aP, dD, f4, kW, f5, dE, kX, kY, f6, kZ, dF, k0, f7, f8, k1, f9 int32
	var ga, k2, gb, k3, gc, aa, dG, gd, bt, k4, ge, gf, bu, k5, gg, k6 int32
	var gh, gi, gj, k7, gk, gl, gm, gn, gp, k8, k9, dH, bv, gq, gr, gs int32
	var gt, gu, la, dI, gv, gw, gx, dJ, dK, gy, dL, gz, ab, ap, aQ, aq int32
	var bd, bw, gA, be, B, gB, gC, gD, gE, gF, gG, ar, D, as, aR, cj int32
	var dM, bx, d, R, gH, gI, gJ, gK, gL, gM, ck, gN, dN, dO, gO, gP int32
	var gQ, dP, gR, gS, cl, cm, gT, gU, by, cn, co, gV, cp, gW, dQ, dR int32
	var gX, gY, gZ, dS, g0, g1, g2, h, z, s, k, l, i, at, g3, aS int32
	var cq, dT, cr, g4, bf, g5, g6, g7, g8, g9, ha, hb, dU, lb, hc, hd int32
	var lc, he, hf, dV, bg, hg, dW, au, hh, hi, hj, dX, cs, hk, hl, ld int32
	var bz, ct, hm, le, hn, ho, hp, hq, hr, hs, dY, ht, hu, hv, bA, A int32
	var dZ, bB, bC, bD, d0, bh, hw, lf, j, d1, hx, hy, hz, hA, av, aT int32
	var hB, hC, hD, d2, hE, hF, d3, d4, lg, hG, hH, lh, hI, hJ, cu, bi int32
	var hK, cv, aU, hL, hM, hN, bE, d5, cw, hO, hP, li, bF, hQ, lj, hR int32
	var hS, o, q, t, r, u, lk, f, p, n, v, g, w, x, y, hT int32
	var ll, hU, lm, hV, ln, hW, lo, hX, lp, hY, hZ, lq, h0, h1, lr, h2 int32
	var h3, h4, h5, bj, h6, h7, ls, h8, d6, lt, d7, lu, h9, d8, ia, lv int32
	var d9, ib, lw, ea, ic, eb, cx, cy, cz, cA, cB, ac, aw, S, ax, ad int32
	var ay, lx, ly, lz, id, ie, lA, ec, ig, ih, lB, ii, ij, lC, lD, aV int32
	var aW, az, bk, lE, lF, lG, ik, lH, il, im, ed, aA, lI, lJ, lK, in int32
	var io, ip, iq, ir, is, it, iu, iv, aB, aX, E, ee, bG, aC, ef, eg int32
	var bH, iw, eh, ix, ei, bl, bI, bJ, bK, bL, iy, ej, iz, iA, ek, ae int32
	var bM, bN, bO, bm, iB, iC, iD, iE, iF, el, cC, iG, em, en, iH, lL int32
	var iI, iJ, eo, iK, iL, iM, aY, af, cD, aZ, a0, iN, iO, lM, iP, iQ int32
	var bP, lN, a1, aD, bQ, bR, iR, iS, ep, cE, cF, cG, cH, cI, lO, lP int32
	var lQ, iT, eq, lR, lS, lT, lU, iU, iV, lV, iW, iX, cJ, cK, lW, er int32
	var lX, lY, iY, iZ, i0, i1, i2, i3, es, F, et, a2, cL, cM, cN, i4 int32
	var bS, lZ, i5, eu, i6, i7, i8, cO, i9, bT, cP, cQ, l2, l3, ja, ev int32
	var l4, jb, jc, jd, je, l5, l6, jf, ew, l7, l8, l9, ma, jg, ex, ey int32
	var ez, cR, cS, mb, mc, jh, ji, jj, jk, jl, jm, jn, ag, eA, H, a3 int32
	var aE, eB, jo, jp, eC, I, eD, jq, md, me, jr, eE, js, jt, eF, ju int32
	var mf, jv, mg, jw, eG, cT, bU, cU, eH, eI, eJ, eK, jx, eL, jy, jz int32
	var jA, jB, jC, eM, eN, T, jD, U, jE, cV, jF, jG, jH, eO, eP, eQ int32
	var mh, mi, mj, jI, bV, jJ, mk, jK, ml, mm, jL, jM, jN, jO, ah, ai int32
	var mn, mo, aF, aG, a4, V, jP, eR, mp, mq, jQ, cW, bW, jR, mr, eS int32
	var jS, jT, cX, jU, eT, eU, eV, jV, jW, jX, jY, jZ, j0, j1, W, X int32
	var j2, j3, eW, j4, j5, bX, ms int32
	_, _, _ = ko, le, lj
	a5 = 0
	j6 = m.G0
	b = j6 - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if a5 <= j7 {
		goto am
	}
an:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+201)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+200)))
	switch aN {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
	}
z:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gp
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+202)))
	if k8 != 0 {
		goto aq
	}
	dH = a5
ar:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bv&16 != 0 {
		goto as
	}
	gq = 188
at:
	if aN == 12 {
		goto au
	}
	gu = a5
av:
	la = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bv&4096 != 0 {
		goto aw
	}
	if bv&8192 != 0 {
		goto ax
	}
	gx = 1
	dJ = bv & 16384
	if dJ != 0 {
		goto ay
	}
	dK = gx
az:
	gy = 26
	if dJ != 0 {
		goto aA
	}
	dL = 15
aB:
	gz = bv << 17 >> 31 & 113
	if dJ != 0 {
		goto aC
	}
	ab = dL
	ap = dK
	aQ = 14
	aq = gz
	bd = gx
	bw = 0
p:
	gA = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ao+gq)))
	gB = *(*int32)(unsafe.Add(a, uint32(ao)+208))
	if dI != 0 {
		goto aD
	}
	gC = 0
aE:
	gD = 0
	gE = la - gn
	if gD < gE {
		goto aF
	}
	gF = gD
aG:
	if gF != 0 {
		goto aH
	}
	gG = 0
aI:
	ar = gC
	D = gE
	as = gm
	aR = dI
	cj = gp
	dM = gG
	bx = 0
	d = gu
	R = -1
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if dM == 0 {
		goto aJ
	}
	if uint32(be) <= uint32(as) {
		goto aK
	}
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if hp&64512 == 56320 {
		goto aL
	}
	hq = D
	hr = aR
	hs = R
aM:
	cx = hr
	cy = hq
	cz = d
	cA = hs
	cB = 12
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = cB
	aV = cx
	aW = cy
	az = cz
	bk = cA
h:
	if aN != 12 {
		aA = az
		goto e
	}
	lE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(az != 2)|base.B2i32(0 < lE) != 0 {
		aA = az
		goto e
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if lF == 0 {
		goto aN
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(lG) < uint32(be) {
		goto aO
	}
	if aV != 0 {
		aA = 2
		goto e
	}
	if 0 < aW {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(ab)
	if ap == 2 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(ap)
	aA = 1
e:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aV
	lI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = lK
i:
	m.G0 = b + 16
	m.StepsLeft = c
	return
am:
	j8 = m.G0
	G = j8 - 48
	m.G0 = G
	J = 0
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = J
	j9 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	C = *(*int32)(unsafe.Add(a, uint32(j9)+224))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+180))
	cY = e + 184
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+253)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(e)+35)))
	kb = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if C == J {
		ba = J
		goto j
	}
	eX = aj >> 10
	kc = *(*int32)(unsafe.Add(a, uint32(C)+44))
	if kc <= eX {
		ba = J
		goto j
	}
	kd = *(*int32)(unsafe.Add(a, uint32(C)+60))
	ke = *(*int32)(unsafe.Add(a, uint32(C)+52))
	kf = *(*int32)(unsafe.Add(a, uint32(C)+40))
	eY = C + kf
	eZ = 3
	c0 = 1
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(eY+eX<<(uint(c0)%32)))))
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(eY+int32(uint32(aj)>>(uint(eZ)%32))&126+kg<<(uint(c0)%32)))))
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(C+ke+kh<<(uint(eZ)%32)+aj&15<<(uint(c0)%32)))))
	a7 = *(*int32)(unsafe.Add(a, uint32(C+kd+ki<<2)))
	if a7 == 0 {
		ba = J
		goto j
	}
	if uint32(a7) <= 2031615 {
		goto aS
	}
	if a7&536870912 != 0 {
		ba = J
		goto j
	}
	fg = 0
	if base.B2i32(cZ != fg)|base.B2i32(1073741823 < uint32(a7))|base.B2i32(uint32(aj-57344) < 6400)|base.B2i32(uint32(aj-983040) < 131072) == fg {
		ba = J
		goto j
	}
	c7 = a7
	fi = 2
aT:
	if c7 == -2147483647 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(G+12))) = c7
	ba = fi
j:
	L = ba
r:
	if 2 <= L {
		goto aV
	}
	if L < 0 {
		goto aW
	}
	if L == 1 {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	kM = 0 - K
	*(*uint8)(unsafe.Add(a, uint32(e)+253)) = uint8(kM)
B:
	m.G0 = G + 48
	kN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < kN {
		goto i
	}
	kO = int32(*(*int8)(unsafe.Add(a, uint32(e)+253)))
	if kO < 0 {
		goto i
	}
	goto an
g:
	if aM != 0 {
		c7 = a9
		fi = aM
		goto aT
	}
	L = 0
	goto r
aZ:
	if kb != 0 {
		a9 = aJ
		aM = aK
		goto g
	}
	fh = aH + aI
	if 19 < fh {
		a9 = aJ
		aM = aK
		goto g
	}
	L = -2 - fh
	goto r
aS:
	kj = *(*int32)(unsafe.Add(a, uint32(C)+24))
	kk = *(*int32)(unsafe.Add(a, uint32(C)+20))
	e0 = aj - 57344
	e1 = aj - 983040
	c1 = a7
	e2 = 0
	aH = J
	aI = J
	e3 = J
a0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e4 = C + kj + c1<<2
	bY = *(*int32)(unsafe.Add(a, uint32(e4)))
	bZ = 0
	if base.B2i32(bY == bZ)|bY&536870912|base.B2i32(base.B2i32(cZ != bZ)|base.B2i32(1073741823 < uint32(bY))|base.B2i32(uint32(e0) < 6400)|base.B2i32(uint32(e1) < 131072) == bZ) == bZ {
		goto a1
	}
	aJ = e2
	aK = e3
a2:
	e5 = C + kk + c1<<1
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(e5))))
	if aH < K {
		goto a3
	}
	if (ka-a6)>>1 <= aI {
		goto aZ
	}
	e7 = 1
	e8 = a6 + aI<<(uint(e7)%32)
	c2 = aH
	c3 = aI + e7
a4:
	e9 = 2
	bn = e5 + e9
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	fa = 0
	if uint32(b0) < uint32(e9) {
		Y = fa
		a8 = b0
		goto k
	}
	ak = fa
	fb = b0
	al = b0
a5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(fb) <= 4 {
		goto a6
	}
	c5 = base.I32_div_s(ak+al, int32(2))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bn+c5<<1))))
	ko = base.B2i32(uint32(aL) < uint32(c6))
	if uint32(aL) < uint32(c6) {
		goto a7
	}
	b1 = al
a8:
	if uint32(aL) < uint32(c6) {
		goto a9
	}
	b2 = c5
ba:
	fe = b1 - b2
	if 1 < fe {
		ak = b2
		fb = fe
		al = b1
		goto a5
	}
	Y = b2
	a8 = b1
k:
	if base.B2i32(Y < 0)|base.B2i32(a8 <= Y) != 0 {
		a9 = aJ
		aM = aK
		goto g
	}
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(bn+Y<<1))))
	if aL != kp {
		a9 = aJ
		aM = aK
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e4+4+Y<<2)))
	if uint32(bo) < 16777216 {
		c1 = bo
		e2 = aJ
		aH = c2
		aI = c3
		e3 = aK
		goto a0
	}
	ff = 0
	if base.B2i32(base.B2i32(cZ != ff)|base.B2i32(1073741823 < uint32(bo))|base.B2i32(uint32(e0) < 6400)|base.B2i32(uint32(e1) < 131072) == ff)|bo&536870912 != 0 {
		a9 = aJ
		aM = aK
		goto g
	}
	a9 = bo
	aM = c2 + c3 + 2
	goto g
a1:
	aJ = bY
	aK = aH + aI + 2
	goto a2
a3:
	e6 = 1
	e8 = cY + aH<<(uint(e6)%32)
	c2 = aH + e6
	c3 = aI
	goto a4
a6:
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(bn+ak<<1))))
	if uint32(aL) <= uint32(kl) {
		Y = ak
		a8 = al
		goto k
	}
	fc = 1
	fd = ak + fc
	km = int32(*(*uint16)(unsafe.Add(a, uint32(bn+fd<<(uint(fc)%32)))))
	if uint32(aL) <= uint32(km) {
		goto bb
	}
	c4 = ak + 2
	if al <= c4 {
		goto C
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(bn+c4<<1))))
	if uint32(kn) < uint32(aL) {
		goto C
	}
	Y = c4
	a8 = al
	goto k
bb:
	Y = fd
	a8 = al
	goto k
C:
	Y = ak + 3
	a8 = al
	goto k
a7:
	b1 = c5
	goto a8
a9:
	b2 = ak
	goto ba
aU:
	L = 1
	goto r
aV:
	b3 = L - 2
	if K <= b3 {
		goto bc
	}
	c8 = K - b3
	if c8 <= 0 {
		goto D
	}
	fj = c8 << 1
	if fj == 0 {
		goto D
	}
	base.MemoryCopy(m, cY, cY+b3<<1, fj)
D:
	kq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+224))
	c9 = kr
	fk = 0 - c8
bd:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = -1
	*(*uint8)(unsafe.Add(a, uint32(e)+253)) = uint8(fk)
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Z = int32(uint32(bp)>>24) & 31
	if uint32(Z) <= 3 {
		goto be
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c9)+32))
	bb = c9 + ku + bp&16777215
E:
	db = l0 + 24
	fo = l0 + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if dc == 0 {
		am = bb
		N = Z
		goto F
	}
	dd = 1
	if base.B2i32(Z != dd)|base.B2i32(dc <= dd) != 0 {
		goto bf
	}
	fp = dd
	fq = 15
bg:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = fp
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(fq)
	fr = 0
	fs = G + 16 | 1
	if base.B2i32(Z == fr)|base.B2i32(bb == fs) == fr {
		goto bh
	}
bi:
	am = G + 16
	N = Z + 1
F:
	an = *(*int32)(unsafe.Add(a, uint32(fo)))
	if db == 0 {
		goto G
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(db)))
	if b6 == 0 {
		goto G
	}
	if N <= 0 {
		goto bj
	}
	if uint32(an) < uint32(b5) {
		goto bk
	}
	b9 = am
	ca = an
	cb = N
	cc = b6
s:
	*(*int32)(unsafe.Add(a, uint32(db))) = cc
	bc = b9
	bq = ca
	O = cb
l:
	*(*int32)(unsafe.Add(a, uint32(fo))) = bq
	if 0 < O {
		goto bl
	}
bm:
	goto B
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6 + (b3-K)<<1
	c9 = C
	fk = 0
	goto bd
be:
	fl = 1
	b4 = G + 16 | fl
	switch Z - fl {
	case 0:
		fn = b4
	case 1:
		da = b4
		goto H
	case 2:
		goto bn
	default:
		bb = b4
		goto E
	}
bo:
	*(*uint8)(unsafe.Add(a, uint32(fn))) = uint8(bp)
	bb = b4
	goto E
H:
	kt = int32(uint32(bp) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(kt)
	fn = da + 1
	goto bo
bn:
	fm = 16
	ks = int32(uint32(bp) >> (uint(fm) % 32))
	*(*uint8)(unsafe.Add(a, uint32(G)+17)) = uint8(ks)
	da = G + fm | 2
	goto H
bf:
	if base.B2i32(dc != 1)|base.B2i32(uint32(Z) < 2) != 0 {
		am = bb
		N = Z
		goto F
	}
	fp = 2
	fq = 14
	goto bg
bh:
	base.MemoryCopy(m, fs, bb, Z)
	goto bi
bk:
	dk = am
	dl = N
	dm = an
	dn = b6
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(kw)
	*(*int32)(unsafe.Add(a, uint32(dn))) = -1
	do = 1
	dp = dl - do
	dq = dn + 4
	b8 = dm + do
	dr = dk + do
	if uint32(dl) < 2 {
		b9 = dr
		ca = b8
		cb = dp
		cc = dq
		goto s
	}
	if uint32(b8) < uint32(b5) {
		dk = dr
		dl = dp
		dm = b8
		dn = dq
		goto bp
	}
	b9 = dr
	ca = b8
	cb = dp
	cc = dq
	goto s
G:
	if N <= 0 {
		goto bq
	}
	if uint32(b5) <= uint32(an) {
		goto br
	}
	de = am
	df = N
	dg = an
bs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(kv)
	dh = 1
	di = df - dh
	b7 = dg + dh
	dj = de + dh
	if uint32(df) < 2 {
		bc = dj
		bq = b7
		O = di
		goto l
	}
	if uint32(b7) < uint32(b5) {
		de = dj
		df = di
		dg = b7
		goto bs
	}
	bc = dj
	bq = b7
	O = di
	goto l
bj:
	b9 = am
	ca = an
	cb = N
	cc = b6
	goto s
bq:
	bc = am
	bq = an
	O = N
	goto l
br:
	bc = am
	bq = an
	O = N
	goto l
bl:
	if e == 0 {
		goto I
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(O)
	ft = e + 76
	fu = O & 7
	if fu == 0 {
		goto bt
	}
	ds = bc
	fv = fu
	dt = ft
bu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(kx)
	du = 1
	fw = dt + du
	fx = ds + du
	fy = fv - du
	if fy != 0 {
		ds = fx
		fv = fy
		dt = fw
		goto bu
	}
	fz = fx
	fA = fw
	fB = O & -8
bv:
	if uint32(O) < 8 {
		goto I
	}
	P = fz
	fC = fB + 8
	Q = fA
bw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ky)
	fD = 1
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(P+fD))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fD))) = uint8(kz)
	fE = 2
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(P+fE))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fE))) = uint8(kA)
	fF = 3
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(P+fF))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fF))) = uint8(kB)
	fG = 4
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(P+fG))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fG))) = uint8(kC)
	fH = 5
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(P+fH))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fH))) = uint8(kD)
	fI = 6
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(P+fI))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fI))) = uint8(kE)
	fJ = 7
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(P+fJ))))
	*(*uint8)(unsafe.Add(a, uint32(Q+fJ))) = uint8(kF)
	cd = 8
	fK = fC - cd
	if cd < fK {
		P = P + cd
		fC = fK
		Q = Q + cd
		goto bw
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto bm
bt:
	fz = bc
	fA = ft
	fB = O
	goto bv
aW:
	fL = -2 - L
	if fL <= K {
		dz = a6
		goto J
	}
	fM = K + L
	dv = (2 - fM) & 3
	if dv != 0 {
		goto bx
	}
	dy = K
	ce = a6
by:
	if uint32(fM+5) < 3 {
		dz = ce
		goto J
	}
	cf = 0
	fR = dy + L + 2
bz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cg = cf + (e + dy<<1)
	ch = cf + ce
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	*(*uint16)(unsafe.Add(a, uint32(cg+184))) = uint16(kH)
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(ch+2))))
	*(*uint16)(unsafe.Add(a, uint32(cg+186))) = uint16(kI)
	fS = 4
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(ch+fS))))
	*(*uint16)(unsafe.Add(a, uint32(cg+188))) = uint16(kJ)
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(ch+6))))
	*(*uint16)(unsafe.Add(a, uint32(cg+190))) = uint16(kK)
	fT = cf + 8
	fU = fR + fS
	if fU != 0 {
		cf = fT
		fR = fU
		goto bz
	}
	dz = fT + ce
J:
	*(*uint8)(unsafe.Add(a, uint32(e)+253)) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dz
	goto B
bx:
	dw = K<<1 + e + 184
	dx = a6
	fN = dv
bA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	*(*uint16)(unsafe.Add(a, uint32(dw))) = uint16(kG)
	fO = 2
	fP = dx + fO
	fQ = fN - 1
	if fQ != 0 {
		dw = dw + fO
		dx = fP
		fN = fQ
		goto bA
	}
	dy = K + dv
	ce = fP
	goto by
aX:
	kL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+67)) = uint8(kL)
	goto aY
f:
	jP = 0
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(jP < eR)|base.B2i32(uint32(bs) <= uint32(V)) != 0 {
		cW = eR
		goto K
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(mp) < uint32(mq) {
		cW = eR
		goto K
	}
	jQ = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = jQ
	cW = jQ
K:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bW == 0 {
		bX = jP
		goto m
	}
	if aF == V {
		goto bB
	}
	jR = (V - aF) >> 1
	mr = base.B2i32(cW == 11)
	eS = jR - mr
	if eS == 0 {
		goto bC
	}
	if cW == 11 {
		goto bD
	}
	jS = 0
bE:
	jT = jR + jS
	cX = eS & 7
	if cX != 0 {
		goto bF
	}
	jY = cX
	jZ = bW
	j0 = aG
	j1 = eS
bG:
	if uint32(jT-1) < 7 {
		bX = jY
		goto m
	}
	W = jZ
	X = j0
	j2 = j1
bH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	*(*int32)(unsafe.Add(a, uint32(W+28))) = X + 7
	*(*int32)(unsafe.Add(a, uint32(W+24))) = X + 6
	*(*int32)(unsafe.Add(a, uint32(W+20))) = X + 5
	j3 = 4
	*(*int32)(unsafe.Add(a, uint32(W+16))) = X + j3
	*(*int32)(unsafe.Add(a, uint32(W+12))) = X + 3
	eW = 8
	*(*int32)(unsafe.Add(a, uint32(W+eW))) = X + 2
	*(*int32)(unsafe.Add(a, uint32(W+j3))) = X + 1
	j4 = W + 32
	j5 = j2 - eW
	if j5 != 0 {
		W = j4
		X = X + eW
		j2 = j5
		goto bH
	}
	bX = j4
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aO)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bX
	ms = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ms
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = ah
	mn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = mo
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ah = jN
	ai = jO
	goto c
M:
	ag = br
	eA = jm
	H = fW
	a3 = dA
	aE = jn
	eB = dB
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if eA == 0 {
		goto bI
	}
	if uint32(aE) < uint32(bs) {
		goto bJ
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if mg == 0 {
		aF = ag
		aG = H
		a4 = a3
		V = aE
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 11
	aF = ag
	aG = H
	a4 = a3
	V = aE
	goto f
O:
	es = f4
	F = k0
	et = i3
	a2 = dD
	cL = f3
	cM = f9
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if et == 0 {
		goto bK
	}
	if uint32(dF) <= uint32(F) {
		cR = F
		cS = a2
		goto n
	}
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if i5&64512 != 56320 {
		ex = F
		ey = a2
		ez = 12
		goto t
	}
	eu = F + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eu
	i6 = cL + 1
	i7 = a2<<10 + i5 - 56613888
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if kX&1 == 0 {
		jb = i8
		jc = eu
		jd = i7
		je = i6
		goto Q
	}
	cO = i8
	i9 = eu
	bT = i7
	cP = i6
bL:
	cQ = 1
	l2 = int32(*(*uint16)(unsafe.Add(a, uint32(f7+bT>>10<<(uint(cQ)%32)))))
	l3 = int32(*(*uint16)(unsafe.Add(a, uint32(f7+int32(uint32(bT)>>3)&126+l2<<(uint(cQ)%32)))))
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(kZ+bT&15<<(uint(cQ)%32)+l3<<(uint(cQ)%32)))))
	if uint32(ja) < uint32(f5) {
		jb = cO
		jc = i9
		jd = bT
		je = cP
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO + 1
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(ja)
	ev = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ev != 0 {
		goto bM
	}
bN:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jh = cP
	ji = l4
	jj = 0
	jk = cP
	jl = cM - 1
bO:
	es = jh
	F = ji
	et = 0
	a2 = jj
	cL = jk
	cM = jl
	goto P
R:
	aB = gd
	aX = dG
	E = k5
	ee = iv
	bG = gc
	aC = gk
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ee == 0 {
		goto bP
	}
	if uint32(bu) <= uint32(E) {
		ah = aX
		ai = E
		goto c
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if iJ&64512 != 56320 {
		goto bQ
	}
	eo = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	iK = 1
	iL = bG + iK
	iM = aX<<10 + iJ - 56613888
	if gi&iK == 0 {
		cE = aB
		cF = iM
		cG = eo
		cH = iL
		cI = aC
		goto o
	}
	aY = aB
	af = iM
	cD = eo
	aZ = iL
	a0 = aC
T:
	iN = 2
	iO = 1
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(gh+af>>10<<(uint(iO)%32)))))
	iP = *(*int32)(unsafe.Add(a, uint32(gh+int32(uint32(af)>>(uint(iN)%32))&252+lM<<(uint(iN)%32))))
	iQ = af & 15
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(gf+iP<<5&2097120+iQ<<(uint(iO)%32)))))
	if int32(uint32(iP)>>(uint(iQ)%32))&65536 != 0 {
		a1 = aY
		aD = bP
		bQ = aZ
		bR = a0
		goto u
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+35)))
	if lN|base.B2i32(uint32(af-57344) < 6400) != 0 {
		goto bR
	}
	if base.B2i32(bP&65535 == 0)|base.B2i32(131071 < uint32(af-983040)) != 0 {
		cE = aY
		cF = af
		cG = cD
		cH = aZ
		cI = a0
		goto o
	}
	a1 = aY
	aD = bP
	bQ = aZ
	bR = a0
u:
	if 255 < uint32(aD&65535) {
		goto bS
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iR + 1
	*(*uint8)(unsafe.Add(a, uint32(iR))) = uint8(aD)
	iS = -1
	ep = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ep == 0 {
		cK = iS
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ep + 4
	cK = iS
v:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iY = bQ
	iZ = 0
	i0 = lW
	i1 = bQ
	i2 = cK + bR
bT:
	aB = iY
	aX = iZ
	E = i0
	ee = 0
	bG = i1
	aC = i2
	goto S
aH:
	gG = 1
	goto aI
bU:
	iv = 1
	goto R
bV:
	i3 = 1
	goto O
bW:
	jm = 1
	jn = br
	goto M
ap:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+202)))
	if k2 == 0 {
		goto z
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gb
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k3
	gc = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if dG != 0 {
		goto bX
	}
	gd = gc
bY:
	bt = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+28)))
	if k4&16 != 0 {
		goto bZ
	}
	ge = 188
b0:
	gf = *(*int32)(unsafe.Add(a, uint32(bt+ge)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(bt)+208))
	k6 = *(*int32)(unsafe.Add(a, uint32(bt)+56))
	gh = *(*int32)(unsafe.Add(a, uint32(bt)+52))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+201)))
	gj = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gk = k7 - gb
	if gj < gk {
		goto b1
	}
	gl = gj
b2:
	if gl != 0 {
		goto bU
	}
	iv = 0
	goto R
ao:
	if ci&2 != 0 {
		goto z
	}
	if ci&1 == 0 {
		goto b3
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2
	kV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kV
	f3 = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(aP)+56))
	if dD != 0 {
		goto b4
	}
	f4 = f3
b5:
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+35)))
	if kW != 0 {
		goto b6
	}
	f5 = 3072
b7:
	dE = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+201)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+28)))
	if kY&16 != 0 {
		goto b8
	}
	f6 = 188
b9:
	kZ = *(*int32)(unsafe.Add(a, uint32(dE+f6)))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(dE)+52))
	f8 = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f9 = k1 - f2
	if f8 < f9 {
		goto ca
	}
	ga = f8
cb:
	if ga != 0 {
		goto bV
	}
	i3 = 0
	goto O
b3:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fV
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kP
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(aO)+56))
	if dA != 0 {
		goto cc
	}
	fW = 0
cd:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fX = (bs - br) >> 1
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fY = kQ - fV
	if fX < fY {
		goto ce
	}
	dB = fY
cf:
	dC = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+28)))
	if kR&16 != 0 {
		goto cg
	}
	fZ = 188
ch:
	kS = *(*int32)(unsafe.Add(a, uint32(dC+fZ)))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+35)))
	kU = *(*int32)(unsafe.Add(a, uint32(dC)+208))
	f0 = *(*int32)(unsafe.Add(a, uint32(dC)+52))
	if dA != 0 {
		goto ci
	}
	f1 = a5
cj:
	jm = 0
	jn = f1
	goto M
cc:
	fW = -1
	goto cd
ce:
	dB = fX
	goto cf
cg:
	fZ = 192
	goto ch
ci:
	if 0 < dB {
		goto bW
	}
	f1 = br
	goto cj
b4:
	f4 = -1
	goto b5
b6:
	f5 = 2048
	goto b7
b8:
	f6 = 192
	goto b9
ca:
	ga = dD
	goto cb
bX:
	gd = -1
	goto bY
bZ:
	ge = 192
	goto b0
b1:
	gl = dG
	goto b2
aq:
	k9 = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	dH = k9
	goto ar
as:
	gq = 192
	goto at
au:
	gr = 1
	gs = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if uint32(gs) <= uint32(gr) {
		goto ck
	}
	gt = gs
cl:
	gu = gt
	goto av
ck:
	gt = gr
	goto cl
aw:
	gv = 10
	ab = gv
	ap = 2
	aQ = gv
	aq = 65
	bd = a5
	bw = 4325376
	goto p
ax:
	gw = 1
	ab = 41
	ap = gw
	aQ = 40
	aq = a5
	bd = gw
	bw = 0
	goto p
ay:
	dK = 2
	goto az
aA:
	dL = gy
	goto aB
aC:
	ab = dL
	ap = dK
	aQ = gy
	aq = gz
	bd = 0
	bw = 7340032
	goto p
aD:
	gC = -1
	goto aE
aF:
	gF = dI
	goto aG
U:
	ar = in
	D = io
	as = ip
	aR = iq
	cj = ir
	dM = 0
	bx = is
	d = it
	R = iu
	goto A
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ay
	lx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lz = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = c - 1
	id = Fn19110(m, e, lx, aw, b+12, be, b+8, ly+ac, b+4, S, lz, l1)
	a = m.M
	c = m.StepsLeft
	ie = *(*int32)(unsafe.Add(a, uint32(e)+52))
	lA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < lA {
		goto cm
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ec != 0 {
		goto cn
	}
	ig = ad
co:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ii = (ih-lB)>>1 + ax
	if ec != 0 {
		goto cp
	}
	ij = S
cq:
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	in = ij
	io = lC - lD
	ip = ih
	iq = id
	ir = ec
	is = ii
	it = ie
	iu = ig
	goto U
cr:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d
	ac = D
	aw = hv
	S = ar
	ax = hu
	ad = R
	ay = dY
	goto d
a:
	if uint32(n) <= uint32(p) {
		goto cs
	}
	h8 = e + 76
	d6 = n - p
	switch d6 - 1 {
	case 0:
		h9 = h8
		goto V
	case 1:
		d7 = h8
		goto W
	case 2:
		goto ct
	default:
	}
cu:
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(d6)
	d8 = int32(uint32(f) >> (uint(d6<<3) % 32))
	switch p - 2 {
	case 0:
		goto w
	case 1:
		goto cv
	default:
	}
X:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ic + 1
	*(*uint8)(unsafe.Add(a, uint32(ic))) = uint8(d8)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eb != 0 {
		goto cw
	}
cx:
	cx = 0
	cy = 0
	cz = x
	cA = y
	cB = 15
	goto q
cy:
	if cr == 0 {
		ac = h
		aw = z
		S = k
		ax = l
		ad = i
		ay = at
		goto d
	}
	f = cr
	p = h
	n = dT
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
Y:
	bh = 1
	hw = 2
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(gA+A>>10<<(uint(bh)%32)))))
	j = *(*int32)(unsafe.Add(a, uint32(gA+int32(uint32(A)>>(uint(hw)%32))&252+lf<<(uint(hw)%32))))
	switch aN - bh {
	case 0:
		goto cz
	case 1:
		goto cA
	case 2:
		goto cB
	case 3, 4, 5, 6, 9, 10:
		goto cC
	case 7:
		goto cD
	case 8:
		goto cE
	case 11:
		goto cF
	default:
	}
	if aN == 219 {
		goto cG
	}
cC:
	d1 = 0
	o = d1
	q = d1
	t = d1
	r = d
	u = A & 15
b:
	if int32(uint32(t)>>(uint(u)%32))&65536 != 0 {
		f = o
		p = bA
		n = q
		v = dZ
		g = bB
		w = bC
		x = r
		y = bD
		goto a
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+35)))
	if base.B2i32(lk|base.B2i32(uint32(A-57344) < 6400) == 0)&base.B2i32(131071 < uint32(A-983040)) != 0 {
		ac = bA
		aw = A
		S = bB
		ax = bC
		ad = bD
		ay = d0
		goto d
	}
	if o != 0 {
		f = o
		p = bA
		n = q
		v = dZ
		g = bB
		w = bC
		x = r
		y = bD
		goto a
	}
	ac = bA
	aw = A
	S = bB
	ax = bC
	ad = bD
	ay = d0
	goto d
aL:
	dY = as + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dY
	ht = 1
	hu = bx + ht
	hv = aR<<10 + hp - 56613888
	if ci&ht == 0 {
		goto cr
	}
	bA = D
	A = hv
	dZ = cj
	bB = ar
	bC = hu
	bD = R
	d0 = dY
	goto Y
aJ:
	if uint32(be) <= uint32(as) {
		goto cH
	}
	gH = D >> 31 & D
	gI = 15
	if D <= 0 {
		cx = aR
		cy = gH
		cz = d
		cA = R
		cB = gI
		goto q
	}
	gJ = 2
	gK = as + gJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gK
	gL = 1
	gM = bx + gL
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if base.B2i32(uint32(ck) <= 127)&(int32(uint32(gB)>>(uint(int32(uint32(ck)>>(uint(gJ)%32)))%32))&gL) == 0 {
		goto cI
	}
	gN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gN + 1
	*(*uint8)(unsafe.Add(a, uint32(gN))) = uint8(ck)
	dN = 0
	dO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dO == dN {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = ar
	gO = dO + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gO
	gP = gO
	gQ = gM
	dP = ar
cK:
	gR = D - 1
	gS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(be) <= uint32(gS) {
		goto cL
	}
	cl = gR
	cm = gS
	gT = dN
	gU = gP
	by = gQ
	cn = bx + 2
	co = dP
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cl <= 0 {
		cx = gT
		cy = gH
		cz = d
		cA = co
		cB = gI
		goto q
	}
	gV = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm + gV
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	if base.B2i32(127 < uint32(cp))|base.B2i32(int32(uint32(gB)>>(uint(int32(uint32(cp)>>(uint(gV)%32)))%32))&1 == 0) != 0 {
		goto cN
	}
	gW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gW + 1
	*(*uint8)(unsafe.Add(a, uint32(gW))) = uint8(cp)
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dR == dQ {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = by
	gX = dR + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gX
	gY = gX
	gZ = cn
	dS = by
cP:
	g0 = 1
	g1 = cl - g0
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(g2) < uint32(be) {
		cl = g1
		cm = g2
		gT = dQ
		gU = gY
		by = gZ
		cn = cn + g0
		co = dS
		goto cM
	}
	aV = dQ
	aW = g1
	az = d
	bk = dS
	goto h
cH:
	aV = aR
	aW = D
	az = d
	bk = R
	goto h
Z:
	g3 = 0
	if base.B2i32(dH == g3)|base.B2i32(55295 < uint32(z)) == g3 {
		goto cQ
	}
	if ci&2|base.B2i32(z&63488 != 55296) != 0 {
		bA = h
		A = z
		dZ = s
		bB = k
		bC = l
		bD = i
		d0 = at
		goto Y
	}
	if z&1024 != 0 {
		hq = h
		hr = z
		hs = i
		goto aM
	}
	ar = k
	D = h
	as = at
	aR = z
	cj = s
	dM = 1
	bx = l
	R = i
	goto A
cI:
	h = D
	z = ck
	s = cj
	k = ar
	l = gM
	i = R
	at = gK
	goto Z
cJ:
	gP = 0
	gQ = ar
	dP = R
	goto cK
cL:
	aV = dN
	aW = gR
	az = d
	bk = dP
	goto h
cN:
	h = cl
	z = cp
	s = gU
	k = by
	l = cn
	i = co
	at = cm + 2
	goto Z
cO:
	gY = 0
	gZ = by
	dS = co
	goto cP
cQ:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(dH+int32(uint32(z)>>5)&2046))))
	cq = 0
	switch aN - 1 {
	case 0:
		goto cR
	case 1:
		goto cS
	case 2:
		goto cT
	case 3, 4, 5, 6, 9, 10:
		f = cq
		p = h
		n = cq
		v = s
		g = k
		w = l
		x = d
		y = i
		goto a
	case 7:
		goto cU
	case 8:
		goto cV
	case 11:
		goto cW
	default:
	}
	if aN == 219 {
		goto cX
	}
	f = cq
	p = h
	n = cq
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cY:
	hm = base.I32_extend8_s(hk)
	if hm == 0 {
		f = bz
		p = h
		n = 2
		v = s
		g = k
		w = l
		x = d
		y = i
		goto a
	}
	if 0 <= hm {
		goto cZ
	}
	le = base.B2i32(0 <= base.I32_extend8_s(cs))
	if 0 <= base.I32_extend8_s(cs) {
		goto c0
	}
	hn = bz
c1:
	if 0 <= base.I32_extend8_s(cs) {
		goto c2
	}
	ho = 3
c3:
	f = hn
	p = h
	n = ho
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
x:
	if ct == 0 {
		ac = h
		aw = z
		S = k
		ax = l
		ad = i
		ay = at
		goto d
	}
	f = ct
	p = h
	n = 1
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cV:
	dX = B + (z&63+aS)*3
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+1)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	hl = cs<<8 | hk<<16
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+2)))
	bz = hl | ld
	if hl != 0 {
		goto cY
	}
	ct = bz
	goto x
cU:
	dW = 1
	au = int32(*(*uint16)(unsafe.Add(a, uint32(B+z&63<<(uint(dW)%32)+aS<<(uint(dW)%32)))))
	if uint32(au) <= 255 {
		goto c4
	}
	if 0 <= base.I32_extend16_s(au) {
		goto c5
	}
	hh = au & 128
	if hh != 0 {
		goto c6
	}
	hi = au | 9371776
c7:
	if hh != 0 {
		goto c8
	}
	hj = 3
c9:
	f = hi
	p = h
	n = hj
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cT:
	dV = 2
	bg = *(*int32)(unsafe.Add(a, uint32(B+z&63<<(uint(dV)%32)+aS<<(uint(dV)%32))))
	if uint32(bg) <= 255 {
		ct = bg
		goto x
	}
	if uint32(bg) < 65536 {
		f = bg
		p = h
		n = dV
		v = s
		g = k
		w = l
		x = d
		y = i
		goto a
	}
	if uint32(bg) < 16777216 {
		goto da
	}
	hg = 4
db:
	f = bg
	p = h
	n = hg
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cS:
	dU = B + (z&63+aS)*3
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+1)))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	hd = lb<<8 | hc<<16
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+2)))
	he = hd | lc
	if hd == 0 {
		ct = he
		goto x
	}
	if hc != 0 {
		goto dc
	}
	hf = 2
dd:
	f = he
	p = h
	n = hf
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cX:
	ha = 1
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(B+z&63<<(uint(ha)%32)+aS<<(uint(ha)%32)))))
	if uint32(hb) < 256 {
		ac = h
		aw = z
		S = k
		ax = l
		ad = i
		ay = at
		goto d
	}
	f = hb
	p = h
	n = 2
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
cW:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d
	g4 = 1
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(B+z&63<<(uint(g4)%32)+aS<<(uint(g4)%32)))))
	if uint32(bf) <= 255 {
		goto de
	}
	g7 = 2
	if d == g7 {
		goto df
	}
	if bd != 0 {
		goto dg
	}
	g8 = 4
dh:
	if bd != 0 {
		goto di
	}
	g9 = aQ<<24 | bw
dj:
	f = g9 | bf
	p = h
	n = g8
	v = s
	g = k
	w = l
	x = 2
	y = i
	goto a
cR:
	dT = 1
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(B+z&63<<(uint(dT)%32)+aS<<(uint(dT)%32)))))
	if uint32(cr) <= 255 {
		goto cy
	}
	f = cr
	p = h
	n = 2
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
de:
	if bf == 0 {
		ac = h
		aw = z
		S = k
		ax = l
		ad = i
		ay = at
		goto d
	}
	if d < 2 {
		f = bf
		p = h
		n = 1
		v = s
		g = k
		w = l
		x = d
		y = i
		goto a
	}
	if ap == 1 {
		goto dk
	}
	g5 = aq<<8 | ab<<16
	g6 = 3
dl:
	f = bf | g5
	p = h
	n = g6
	v = s
	g = k
	w = l
	x = 1
	y = i
	goto a
dk:
	g5 = ab << 8
	g6 = 2
	goto dl
df:
	f = bf
	p = h
	n = g7
	v = s
	g = k
	w = l
	x = 2
	y = i
	goto a
dg:
	g8 = 3
	goto dh
di:
	g9 = aQ << 16
	goto dj
dc:
	hf = 3
	goto dd
da:
	hg = 3
	goto db
c4:
	if au == 0 {
		ac = h
		aw = z
		S = k
		ax = l
		ad = i
		ay = at
		goto d
	}
	f = au
	p = h
	n = dW
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
c5:
	f = au | 9338880
	p = h
	n = 3
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
c6:
	hi = au
	goto c7
c8:
	hj = 2
	goto c9
cZ:
	f = bz | -1904214016
	p = h
	n = 4
	v = s
	g = k
	w = l
	x = d
	y = i
	goto a
c0:
	hn = bz | -1895792640
	goto c1
c2:
	ho = 4
	goto c3
aK:
	aV = aR
	aW = D
	az = d
	bk = R
	goto h
cE:
	bE = A & 15
	d5 = B + (bE|j<<4&1048560)*3
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+1)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	hP = cw<<8 | hO<<16
	li = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+2)))
	bF = hP | li
	if hP == 0 {
		o = bF
		q = bh
		t = j
		r = d
		u = bE
		goto b
	}
	hQ = base.I32_extend8_s(hO)
	if hQ == 0 {
		o = bF
		q = 2
		t = j
		r = d
		u = bE
		goto b
	}
	if 0 <= hQ {
		goto dm
	}
	lj = base.B2i32(0 <= base.I32_extend8_s(cw))
	if 0 <= base.I32_extend8_s(cw) {
		goto dn
	}
	hR = bF
do:
	if 0 <= base.I32_extend8_s(cw) {
		goto dp
	}
	hS = 3
dq:
	o = hR
	q = hS
	t = j
	r = d
	u = bE
	goto b
cD:
	cv = A & 15
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(B+j<<5&2097120+cv<<1))))
	if uint32(aU) < 256 {
		o = aU
		q = bh
		t = j
		r = d
		u = cv
		goto b
	}
	if 0 <= base.I32_extend16_s(aU) {
		goto dr
	}
	hL = aU & 128
	if hL != 0 {
		goto ds
	}
	hM = aU | 9371776
dt:
	if hL != 0 {
		goto du
	}
	hN = 3
dv:
	o = hM
	q = hN
	t = j
	r = d
	u = cv
	goto b
cB:
	cu = A & 15
	bi = *(*int32)(unsafe.Add(a, uint32(B+j<<6&4194240+cu<<2)))
	if uint32(bi) < 256 {
		o = bi
		q = bh
		t = j
		r = d
		u = cu
		goto b
	}
	if uint32(bi) < 65536 {
		o = bi
		q = 2
		t = j
		r = d
		u = cu
		goto b
	}
	if uint32(bi) < 16777216 {
		goto dw
	}
	hK = 4
dx:
	o = bi
	q = hK
	t = j
	r = d
	u = cu
	goto b
cA:
	d3 = A & 15
	d4 = B + (d3|j<<4&1048560)*3
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+1)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	hH = lg<<8 | hG<<16
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+2)))
	hI = hH | lh
	if hH == 0 {
		o = hI
		q = bh
		t = j
		r = d
		u = d3
		goto b
	}
	if hG != 0 {
		goto dy
	}
	hJ = 2
dz:
	o = hI
	q = hJ
	t = j
	r = d
	u = d3
	goto b
cG:
	d2 = A & 15
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(B+j<<5&2097120+d2<<1))))
	if uint32(hE) < 256 {
		goto dA
	}
	o = hE
	q = 2
	t = j
	r = d
	u = d2
	goto b
cF:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d
	av = A & 15
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(B+j<<5&2097120+av<<1))))
	if uint32(aT) <= 255 {
		goto dB
	}
	hD = 2
	if d == hD {
		goto dC
	}
	if bd != 0 {
		goto dD
	}
	o = aQ<<24 | bw | aT
	q = 4
	t = j
	r = 2
	u = av
	goto b
cz:
	hx = 1
	hy = A & 15
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(B+j<<5&2097120+hy<<(uint(hx)%32)))))
	if uint32(hz) < 256 {
		goto dE
	}
	hA = 2
dF:
	o = hz
	q = hA
	t = j
	r = d
	u = hy
	goto b
dE:
	hA = hx
	goto dF
dB:
	if aT != 0 {
		goto dG
	}
	if int32(uint32(j)>>(uint(av)%32))&65536 == 0 {
		o = 0
		q = 0
		t = j
		r = d
		u = av
		goto b
	}
dG:
	if d < 2 {
		o = aT
		q = 1
		t = j
		r = d
		u = av
		goto b
	}
	if ap == 1 {
		goto dH
	}
	hB = aq<<8 | ab<<16
	hC = 3
dI:
	o = aT | hB
	q = hC
	t = j
	r = 1
	u = av
	goto b
dH:
	hB = ab << 8
	hC = 2
	goto dI
dC:
	o = aT
	q = hD
	t = j
	r = 2
	u = av
	goto b
dD:
	o = aQ<<16 | aT
	q = 3
	t = j
	r = 2
	u = av
	goto b
dA:
	hF = 0
	o = hF
	q = 0
	t = hF
	r = d
	u = d2
	goto b
dy:
	hJ = 3
	goto dz
dw:
	hK = 3
	goto dx
dr:
	o = aU | 9338880
	q = 3
	t = j
	r = d
	u = cv
	goto b
ds:
	hM = aU
	goto dt
du:
	hN = 2
	goto dv
dm:
	o = bF | -1904214016
	q = 4
	t = j
	r = d
	u = bE
	goto b
dn:
	hR = bF | -1895792640
	goto do
dp:
	hS = 4
	goto dq
cs:
	if v == 0 {
		goto dJ
	}
	switch n - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto dK
	default:
		bj = v
	}
y:
	if bj != 0 {
		goto dL
	}
	h6 = g
dM:
	if bj != 0 {
		goto dN
	}
	h7 = y
dO:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+12))
	in = h6
	io = p - n
	ip = ls
	iq = 0
	ir = bj
	is = w
	it = x
	iu = h7
	goto U
dJ:
	switch n - 1 {
	case 0:
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto dP
	default:
		bj = 0
		goto y
	}
dQ:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hW + 1
	*(*uint8)(unsafe.Add(a, uint32(hW))) = uint8(f)
	lo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = lo
	goto y
ad:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hV + 1
	ln = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(hV))) = uint8(ln)
	goto dQ
ae:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hU + 1
	lm = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(hU))) = uint8(lm)
	goto ad
dP:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hT + 1
	ll = int32(uint32(f) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(hT))) = uint8(ll)
	goto ae
aa:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h3 + 1
	*(*uint8)(unsafe.Add(a, uint32(h3))) = uint8(f)
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h4))) = g
	h5 = h4 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h5
	bj = h5
	goto y
ab:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h1 + 1
	lr = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h1))) = uint8(lr)
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h2))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h2 + 4
	goto aa
ac:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hZ + 1
	lq = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(hZ))) = uint8(lq)
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h0))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h0 + 4
	goto ab
dK:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hX + 1
	lp = int32(uint32(f) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(hX))) = uint8(lp)
	hY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(hY))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hY + 4
	goto ac
dL:
	h6 = w
	goto dM
dN:
	h7 = g
	goto dO
V:
	*(*uint8)(unsafe.Add(a, uint32(h9))) = uint8(f)
	goto cu
W:
	lu = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(lu)
	h9 = d7 + 1
	goto V
ct:
	lt = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(lt)
	d7 = e + 77
	goto W
w:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ib + 1
	lw = int32(uint32(d8) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ib))) = uint8(lw)
	ea = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ea == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ea + 4
	goto X
cv:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ia + 1
	lv = int32(uint32(d8) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ia))) = uint8(lv)
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d9 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d9 + 4
	goto w
cw:
	*(*int32)(unsafe.Add(a, uint32(eb))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb + 4
	goto cx
cm:
	aV = id
	aW = ac
	az = ie
	bk = ad
	goto h
cn:
	ig = S
	goto co
cp:
	ij = ii
	goto cq
aN:
	aA = 2
	goto e
aO:
	aA = 2
	goto e
aP:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ik + 1
	*(*uint8)(unsafe.Add(a, uint32(ik))) = uint8(ab)
	if ap != 2 {
		goto af
	}
	if aW == 1 {
		goto dR
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = il + 1
	*(*uint8)(unsafe.Add(a, uint32(il))) = uint8(aq)
af:
	im = 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ed == 0 {
		aA = im
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ed + 4
	aA = im
	goto e
dR:
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(aq)
	lH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(lH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto af
aQ:
	*(*uint8)(unsafe.Add(a, uint32(e)+77)) = uint8(aq)
	goto aR
dS:
	er = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if er != 0 {
		goto dT
	}
dU:
	*(*uint8)(unsafe.Add(a, uint32(aa)+76)) = uint8(aD)
	lX = 1
	*(*uint8)(unsafe.Add(a, uint32(aa)+63)) = uint8(lX)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	lY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = 0
	ai = lY
	goto c
bS:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iV + 1
	lV = int32(uint32(aD) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(iV))) = uint8(lV)
	if uint32(bR) < 2 {
		goto dS
	}
	iW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iW + 1
	*(*uint8)(unsafe.Add(a, uint32(iW))) = uint8(aD)
	iX = -2
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cJ == 0 {
		cK = iX
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a1
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cJ + 8
	cK = iX
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cG
	lO = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lQ = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = c - 1
	iT = Fn19110(m, aa, lO, cF, b+12, bu, b+8, lP+cI, b+4, cE, lQ, l1)
	a = m.M
	c = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < lR {
		ah = iT
		ai = eq
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iU = (eq-lU)>>1 + cH
	iY = iU
	iZ = iT
	i0 = eq
	i1 = iU
	i2 = lS - lT
	goto bT
bR:
	if bP&65535 == 0 {
		cE = aY
		cF = af
		cG = cD
		cH = aZ
		cI = a0
		goto o
	}
	a1 = aY
	aD = bP
	bQ = aZ
	bR = a0
	goto u
dV:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ah = ae
	ai = bm
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ah = aX
	ai = E
	goto c
bP:
	if uint32(bu) <= uint32(E) {
		ah = aX
		ai = E
		goto c
	}
	if aC <= 0 {
		jN = aX
		jO = E
		goto L
	}
	ef = E + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ef
	eg = bG + 1
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if 127 < uint32(bH) {
		goto dW
	}
	if int32(uint32(gg)>>(uint(int32(uint32(bH)>>2))%32))&1 == 0 {
		goto dX
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iw + 1
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(bH)
	eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eh == 0 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh + 4
	ix = eg
dZ:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bu) <= uint32(ei) {
		goto d0
	}
	bl = ei
	bI = ix
	bJ = bG + 2
	bK = aC
d1:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bK < 2 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl + 2
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if 127 < uint32(bL) {
		goto d3
	}
	if int32(uint32(gg)>>(uint(int32(uint32(bL)>>2))%32))&1 == 0 {
		goto d4
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iy + 1
	*(*uint8)(unsafe.Add(a, uint32(iy))) = uint8(bL)
	ej = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ej != 0 {
		goto d5
	}
	iz = bI
d6:
	iA = 1
	ek = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ek) < uint32(bu) {
		bl = ek
		bI = iz
		bJ = bJ + iA
		bK = bK - iA
		goto d1
	}
	ah = 0
	ai = ek
	goto c
d7:
	if gi&2 != 0 {
		goto d8
	}
	if ae&1024 != 0 {
		goto dV
	}
	aB = bM
	aX = ae
	E = bm
	ee = 1
	bG = bN
	aC = bO
	goto S
ag:
	iH = 1
	lL = int32(*(*uint16)(unsafe.Add(a, uint32(k6+int32(uint32(cC)>>5)&2046))))
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(gf+cC&63<<(uint(iH)%32)+lL<<(uint(iH)%32)))))
	if iI != 0 {
		a1 = el
		aD = iI
		bQ = em
		bR = en
		goto u
	}
	cE = el
	cF = cC
	cG = iG
	cH = em
	cI = en
	goto o
ah:
	el = iD
	cC = iB
	iG = iC
	em = iE
	en = iF
	goto ag
d4:
	iB = bL
	iC = bl + 2
	iD = bI
	iE = bJ
	iF = bK - 1
	goto ah
ai:
	if uint32(ae) < 55296 {
		iB = ae
		iC = bm
		iD = bM
		iE = bN
		iF = bO
		goto ah
	}
	if ae&63488 == 55296 {
		goto d7
	}
	aY = bM
	af = ae
	cD = bm
	aZ = bN
	a0 = bO
	goto T
dW:
	ae = bH
	bM = aB
	bN = eg
	bO = aC
	bm = ef
	goto ai
dX:
	el = aB
	cC = bH
	iG = ef
	em = eg
	en = aC
	goto ag
dY:
	ix = aB
	goto dZ
d0:
	ah = 0
	ai = ei
	goto c
d3:
	ae = bL
	bM = bI
	bN = bJ
	bO = bK - 1
	bm = bl + 2
	goto ai
d2:
	jN = 0
	jO = bl
	goto L
d5:
	*(*int32)(unsafe.Add(a, uint32(ej))) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ej + 4
	iz = bJ
	goto d6
d8:
	aY = bM
	af = ae
	cD = bm
	aZ = bN
	a0 = bO
	goto T
dT:
	*(*int32)(unsafe.Add(a, uint32(er))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = er + 4
	goto dU
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(aP)+56)) = cS
	mb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = mc
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ez
	cR = ex
	cS = ey
	goto n
d9:
	ex = cN
	ey = bS
	ez = 12
	goto t
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jc
	l5 = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	l6 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = c - 1
	jf = Fn19110(m, aP, l5, jd, b+12, dF, b+8, jb+cM, b+4, es, l6, l1)
	a = m.M
	c = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < l7 {
		cR = ew
		cS = jf
		goto n
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jg = (ew-ma)>>1 + je
	jh = jg
	ji = ew
	jj = jf
	jk = jg
	jl = l8 - l9
	goto bO
bK:
	if uint32(dF) <= uint32(F) {
		cR = F
		cS = a2
		goto n
	}
	if cM <= 0 {
		ex = F
		ey = a2
		ez = 15
		goto t
	}
	cN = F + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN
	i4 = cL + 1
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if bS&63488 != 55296 {
		goto ea
	}
	if bS&1024 != 0 {
		goto d9
	}
	F = cN
	et = 1
	a2 = bS
	cL = i4
	goto P
ea:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = lZ
	i9 = cN
	bT = bS
	cP = i4
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(ev))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ev + 4
	goto bN
aj:
	if uint32(eG) < 65536 {
		goto eb
	}
	bU = 2
ec:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cU != 0 {
		goto ed
	}
	eQ = H
ee:
	mh = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mj = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	m.StepsLeft = c - 1
	jI = Fn19110(m, aO, mh, eG, b+12, bs, b+8, mi, b+4, eQ, mj, l1)
	a = m.M
	c = m.StepsLeft
	bV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jJ = eQ + bU + (bV-cT)>>1
	mk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < mk {
		goto ef
	}
	jK = (bs - bV) >> 1
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jL = ml - mm
	if jK < jL {
		goto eg
	}
	jM = jL
eh:
	ag = bV
	eA = 0
	H = jJ
	a3 = jI
	aE = cT
	eB = jM
	goto N
bI:
	if eB <= 0 {
		goto ei
	}
	if kT != 0 {
		goto ej
	}
	jo = 3072
ek:
	jp = eB + 1
el:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eC + 2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	if uint32(I) <= 127 {
		goto em
	}
en:
	eD = 1
	jq = 126
	md = int32(*(*uint16)(unsafe.Add(a, uint32(f0+int32(uint32(I)>>9)&jq))))
	me = int32(*(*uint16)(unsafe.Add(a, uint32(f0+int32(uint32(I)>>3)&jq+md<<(uint(eD)%32)))))
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(kS+I&15<<(uint(eD)%32)+me<<(uint(eD)%32)))))
	if uint32(jo) <= uint32(jr) {
		js = jr
		goto ak
	}
	eE = eC + 2
	if I&63488 != 55296 {
		eG = I
		cT = eE
		goto aj
	}
	if I&1024 == 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	aF = ag
	aG = H
	a4 = I
	V = eE
	goto f
ei:
	aF = ag
	aG = H
	a4 = a3
	V = ag
	goto f
ej:
	jo = 2048
	goto ek
ep:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = ag
	aG = H
	a4 = 0
	V = mf
	goto f
ak:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jt + eF
	*(*uint8)(unsafe.Add(a, uint32(jt))) = uint8(js)
	ju = jp - eF
	if eF < ju {
		jp = ju
		goto el
	}
	goto ep
em:
	if int32(uint32(kU)>>(uint(int32(uint32(I)>>2))%32))&1 != 0 {
		js = I
		goto ak
	}
	goto en
eo:
	eA = 1
	a3 = I
	aE = eE
	goto N
eq:
	jw = aE + 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jw
	eG = a3<<10 + jv - 56613888
	cT = jw
	goto aj
bJ:
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if jv&64512 == 56320 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	aF = ag
	aG = H
	a4 = a3
	V = aE
	goto f
eb:
	bU = 1
	goto ec
ed:
	eH = (cT - ag) >> 1
	eI = eH - bU
	if eI <= 0 {
		eO = cU
		eP = H
		goto al
	}
	eJ = eI & 7
	if eJ != 0 {
		goto er
	}
	jC = eI
	eM = cU
	eN = H
es:
	if 4294967288 < uint32(bU-eH) {
		eO = eM
		eP = eN
		goto al
	}
	T = eM
	jD = jC + 8
	U = eN
et:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	*(*int32)(unsafe.Add(a, uint32(T+28))) = U + 7
	*(*int32)(unsafe.Add(a, uint32(T+24))) = U + 6
	*(*int32)(unsafe.Add(a, uint32(T+20))) = U + 5
	jE = 4
	*(*int32)(unsafe.Add(a, uint32(T+16))) = U + jE
	*(*int32)(unsafe.Add(a, uint32(T+12))) = U + 3
	cV = 8
	*(*int32)(unsafe.Add(a, uint32(T+cV))) = U + 2
	*(*int32)(unsafe.Add(a, uint32(T+jE))) = U + 1
	jF = T + 32
	jG = U + cV
	jH = jD - cV
	if cV < jH {
		T = jF
		jD = jH
		U = jG
		goto et
	}
	eO = jF
	eP = jG
al:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	eQ = eP
	goto ee
er:
	eK = cU
	jx = eJ
	eL = H
eu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = eL
	jy = eK + 4
	jz = 1
	jA = eL + jz
	jB = jx - jz
	if jB != 0 {
		eK = jy
		jx = jB
		eL = jA
		goto eu
	}
	jC = eH - bU - eJ
	eM = jy
	eN = jA
	goto es
ef:
	aF = bV
	aG = jJ
	a4 = jI
	V = bV
	goto f
eg:
	jM = jK
	goto eh
bB:
	bX = bW
	goto m
bC:
	bX = bW
	goto m
bD:
	jS = -1
	goto bE
bF:
	jU = cX
	eT = bW
	eU = aG
ev:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	eV = eT + 4
	jV = 1
	jW = eU + jV
	jX = jU - jV
	if jX != 0 {
		jU = jX
		eT = eV
		eU = jW
		goto ev
	}
	jY = eV
	jZ = eV
	j0 = jW
	j1 = jT - cX
	goto bG
}
func Fn21537(m *base.Module, l0 int32) int32 {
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
	hM = *(*int32)(unsafe.Add(a, _consts[26]))
	if hM != 0 {
		dE = h
		dF = 1
		goto k
	}
	m.StepsLeft = b - 1
	u = Fn17080(m, 196)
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
	*(*int32)(unsafe.Add(a, _consts[26])) = dK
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
	dN = Fn17422(m, 8451795, dL, dM)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	au = Fn17430(m, dN, 55481728, 0, dM)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = 55481756
	v = h + 228
	h9 = 8
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(h9)
	*(*int32)(unsafe.Add(a, uint32(v))) = 23198628
	bS = *(*int32)(unsafe.Add(a, uint32(h+224)))
	if bS == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	av = Fn17121(m, bS)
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
	am = Fn17417(m, au, bU, 0, h+292)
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
	Fn17405(m, am)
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
	Fn17405(m, au)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17405(m, dN)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	W = Fn17080(m, 76)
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
	X = Fn17080(m, 80)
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
	Z = Fn17080(m, 80)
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
	ab = Fn17080(m, 80)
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
	ad = Fn17080(m, 76)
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
	af = Fn17080(m, 228)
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
	ao = Fn17080(m, 148)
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
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = 55479882
	I = ag + 16
	k9 = 8
	*(*uint16)(unsafe.Add(a, uint32(I)+4)) = uint16(k9)
	*(*int32)(unsafe.Add(a, uint32(I))) = 23198628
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
	aO = Fn21520(m, ao, I, 0)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lf = Fn17194(m, I)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = lh
	*(*int64)(unsafe.Add(a, uint32(aO)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = 55479928
	ct = aO + 84
	li = 32
	*(*uint16)(unsafe.Add(a, uint32(ct)+6)) = uint16(li)
	lj = 34
	*(*uint16)(unsafe.Add(a, uint32(ct)+4)) = uint16(lj)
	*(*int32)(unsafe.Add(a, uint32(ct))) = 23198628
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
	eM = *(*int32)(unsafe.Add(a, _consts[26]))
	if eM != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	dB = h
	dC = 0
	dD = v
o:
	m.StepsLeft = b - 1
	rH = Fn17194(m, dD)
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
	bQ = Fn17332(m, u+116, 11, l0)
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
	Fn17304(m, bR, 641, l0)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(0 < hX) {
		*(*int32)(unsafe.Add(a, uint32(u)+140)) = bR
		*(*int32)(unsafe.Add(a, uint32(bR)+16)) = 10741
	}
aM:
	hY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(hY)+20)) = 13625
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = 10741
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = 11637
	m.StepsLeft = b - 1
	at = Fn17080(m, 64)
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
	*(*int32)(unsafe.Add(a, uint32(h2)+20)) = 10897
	*(*int32)(unsafe.Add(a, _consts[26])) = u
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h3 <= 0 {
		goto T
	}
	m.StepsLeft = b - 1
	h4 = Fn21442(m, u)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, h4)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto S
aP:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = 10741
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = dI
	hR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dI < hR {
		goto e
	}
	bP = u - -64
	m.StepsLeft = b - 1
	Fn17304(m, bP, 149, l0)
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
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = 10741
	goto e
aK:
	bO = u + 8
	m.StepsLeft = b - 1
	Fn17303(m, bO, 11636, 11637, 0, l0)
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
	*(*int32)(unsafe.Add(a, uint32(at))) = 23198628
	m.StepsLeft = b - 1
	Fn17340(m, bQ, at, l0)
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
	dR = *(*int32)(unsafe.Add(a, _consts[26]))
	if dR != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	dB = h
	dC = 0
	dD = v
	goto o
aQ:
	m.StepsLeft = b - 1
	ic = Fn21442(m, dR)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, ic)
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
	Fn17405(m, am)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jN = Fn17194(m, P)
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
	P = Fn17186(m, h+160, dS, -1)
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
	d2 = Fn17119(m, b0+b1<<1, d0, ax+aw<<(uint(d1)%32), an)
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
	Q = Fn17418(m, am, 0, h+292)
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
	Fn17405(m, Q)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jJ = Fn17194(m, P)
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
	jg = *(*int32)(unsafe.Add(a, _consts[26]))
	x = h + 88
	aj = *(*int32)(unsafe.Add(a, uint32(h)+152))
	jh = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(jh)
	*(*int32)(unsafe.Add(a, uint32(x))) = 23198628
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
	V = Fn17080(m, 84)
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
	jF = Fn17194(m, x)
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
	iw = Fn17432(m, Q, 8734844, h+152, d8)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(h)+158)))
	iz = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+92)) = uint16(iz)
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(h)+300)) = 0
	m.StepsLeft = b - 1
	d9 = Fn17432(m, Q, 8582069, h+300, d8)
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
	Fn17177(m, h+88)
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
	iJ = Fn17194(m, w)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = iw
	iL = *(*int32)(unsafe.Add(a, _consts[26]))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+152))
	iM = 8
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(iM)
	*(*int32)(unsafe.Add(a, uint32(w))) = 23198628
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
	U = Fn17080(m, 84)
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
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 23198628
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
	Fn17187(m, U+4, 1, q+8, -1)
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
	b7 = 23198628
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = b7
	*(*uint16)(unsafe.Add(a, uint32(q)+148)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(q)+144)) = b7
	*(*uint16)(unsafe.Add(a, uint32(q)+84)) = uint16(b6)
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = b7
	aD = q + 208
	aE = q + 144
	aF = q + 80
	m.StepsLeft = b - 1
	Fn21322(m, P, aD, aE, aF, q+79)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(iZ)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 23198628
	b8 = q + 12
	m.StepsLeft = b - 1
	Fn21323(m, aD, aE, aF, b8)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21446(m, iL, b8, aD, aE, aF, U, base.B2i32(iy == 102))
	a = m.M
	b = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i2 = Fn17194(m, b8)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i4 = Fn17194(m, aF)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i6 = Fn17194(m, aE)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	i8 = Fn17194(m, aD)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
bF:
	m.G0 = q + 272
	m.StepsLeft = b - 1
	ja = Fn17194(m, w)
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
	Fn17187(m, h+88, 1, h+296, iC)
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
	iQ = Fn17121(m, aB)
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
	ei = Fn17379(m, je+20, jf, h+152)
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
	jl = Fn17121(m, aG)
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
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 23198628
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
	Fn17187(m, V+4, 1, r+8, -1)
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
	cd = 23198628
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = cd
	*(*uint16)(unsafe.Add(a, uint32(r)+148)) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(r)+144)) = cd
	*(*uint16)(unsafe.Add(a, uint32(r)+84)) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(r)+80)) = cd
	aI = r + 208
	aJ = r + 144
	aK = r + 80
	m.StepsLeft = b - 1
	Fn21322(m, P, aI, aJ, aK, r+79)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	ju = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(ju)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 23198628
	ce = r + 12
	m.StepsLeft = b - 1
	Fn21323(m, aI, aJ, aK, ce)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn21446(m, jg, ce, aI, aJ, aK, V, 1)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jx = Fn17194(m, ce)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jz = Fn17194(m, aK)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jB = Fn17194(m, aJ)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jD = Fn17194(m, aI)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto bt
af:
	m.StepsLeft = b - 1
	jS = Fn21451(m, W)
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
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 55479138
	B = Y + 16
	jW = 8
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(jW)
	*(*int32)(unsafe.Add(a, uint32(B))) = 23198628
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
	j1 = Fn21457(m, X, B, 13639)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	j3 = Fn17194(m, B)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = j5
	*(*int32)(unsafe.Add(a, uint32(j1))) = 55479168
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
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 55479284
	C = aa + 16
	j8 = 8
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(j8)
	*(*int32)(unsafe.Add(a, uint32(C))) = 23198628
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
	kd = Fn21457(m, Z, C, 13644)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kf = Fn17194(m, C)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = kh
	*(*int32)(unsafe.Add(a, uint32(kd))) = 55479312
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
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 55479428
	D = ac + 16
	kk = 8
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(kk)
	*(*int32)(unsafe.Add(a, uint32(D))) = 23198628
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
	ep = Fn21457(m, ab, D, 0)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kq = Fn17194(m, D)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ks
	*(*int32)(unsafe.Add(a, uint32(ep))) = 55479456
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
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 55479572
	E = ae + 16
	kv = 8
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(kv)
	*(*int32)(unsafe.Add(a, uint32(E))) = 23198628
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
	kA = Fn21520(m, ad, E, 0)
	a = m.M
	b = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kC = Fn17194(m, E)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = kE
	*(*int32)(unsafe.Add(a, uint32(kA))) = 55479600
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
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 55479726
	z = A + 16
	kH = 8
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(kH)
	*(*int32)(unsafe.Add(a, uint32(z))) = 23198628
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
	ck = Fn21520(m, af, z, 0)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	kN = Fn17194(m, z)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	kP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kP
	*(*int32)(unsafe.Add(a, uint32(ck))) = 55479752
	F = ck + 76
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = dG
	kQ = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+20)) = uint8(kQ)
	*(*int64)(unsafe.Add(a, uint32(F)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(F))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = dG
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = dG
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ck + 128
	hK = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = hK
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = 13659
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = hK
	cl = 0
	kR = m.G0
	R = kR - 784
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = cl
	m.StepsLeft = b - 1
	kS = Fn18410(m, R+12)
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
	eq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>3)&536870908)+uint32(_consts[27])))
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
	lI = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn21445(m, lI, W, cu, l0)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn21445(m, lK, X, 1, l0)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn21445(m, lM, Z, 1, l0)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn21445(m, lO, ab, 1, l0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn21445(m, lQ, ad, 1, l0)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn21445(m, lS, af, 1, l0)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn21445(m, lU, aO, 0, l0)
	a = m.M
	b = m.StepsLeft
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	lW = m.G0
	s = lW - 160
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+92)) = 55480048
	p = s + 96
	lX = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(lX)
	*(*int32)(unsafe.Add(a, uint32(p))) = 23198628
	cv = *(*int32)(unsafe.Add(a, uint32(s+92)))
	if cv == 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	aP = Fn17121(m, cv)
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
	Fn21542(m, p, 13672, s+12)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l1 = Fn17194(m, p)
	a = m.M
	b = m.StepsLeft
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = 55480070
	l4 = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(l4)
	*(*int32)(unsafe.Add(a, uint32(p))) = 23198628
	cw = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if cw == 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	aQ = Fn17121(m, cw)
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
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 55480084
	J = s + 20
	l6 = 8
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(l6)
	*(*int32)(unsafe.Add(a, uint32(J))) = 23198628
	cx = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if cx == 0 {
		goto cf
	}
	m.StepsLeft = b - 1
	aR = Fn17121(m, cx)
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
	Fn21543(m, p, J, 0)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l9 = Fn17194(m, J)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = mb
	m.StepsLeft = b - 1
	mc = Fn17194(m, p)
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
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = 55480216
	e = i + 112
	mg = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mg)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	cy = *(*int32)(unsafe.Add(a, uint32(i+108)))
	if cy == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	aS = Fn17121(m, cy)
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
	Fn21542(m, e, 13678, i+52)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mj = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(i)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = ml
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = 55480248
	mm = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mm)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	cz = *(*int32)(unsafe.Add(a, uint32(i+100)))
	if cz == 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	aT = Fn17121(m, cz)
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
	Fn21542(m, e, 13679, i+44)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mp = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(i)+100))
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = mr
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = 55480274
	ms = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ms)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	cA = *(*int32)(unsafe.Add(a, uint32(i+92)))
	if cA == 0 {
		goto cr
	}
	m.StepsLeft = b - 1
	aU = Fn17121(m, cA)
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
	Fn21542(m, e, 13680, i+36)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mv = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	mx = *(*int32)(unsafe.Add(a, uint32(i)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = mx
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = 55480294
	my = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(my)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	cB = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if cB == 0 {
		goto cv
	}
	m.StepsLeft = b - 1
	aV = Fn17121(m, cB)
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
	Fn21542(m, e, 13681, i+28)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mB = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(i)+84))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = mD
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = 55480318
	mE = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mE)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	cC = *(*int32)(unsafe.Add(a, uint32(i+76)))
	if cC == 0 {
		goto cz
	}
	m.StepsLeft = b - 1
	aW = Fn17121(m, cC)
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
	Fn21542(m, e, 13682, i+20)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mH = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(i)+76))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = mJ
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = 55480346
	mK = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mK)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	cD = *(*int32)(unsafe.Add(a, uint32(i+68)))
	if cD == 0 {
		goto cD
	}
	m.StepsLeft = b - 1
	aX = Fn17121(m, cD)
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
	Fn21542(m, e, 13683, i+12)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mN = Fn17194(m, e)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = mP
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = 55480372
	mQ = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(mQ)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23198628
	cE = *(*int32)(unsafe.Add(a, uint32(i+60)))
	if cE == 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	aY = Fn17121(m, cE)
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
	Fn21542(m, e, 13679, i+4)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mT = Fn17194(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = 55480548
	f = j + 112
	mX = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(mX)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	cF = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cF == 0 {
		goto cL
	}
	m.StepsLeft = b - 1
	aZ = Fn17121(m, cF)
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
	Fn21542(m, f, 13689, j+52)
	a = m.M
	b = m.StepsLeft
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m0 = Fn17194(m, f)
	a = m.M
	b = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = m2
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = 55480580
	m3 = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(m3)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	cG = *(*int32)(unsafe.Add(a, uint32(j+100)))
	if cG == 0 {
		goto cP
	}
	m.StepsLeft = b - 1
	a0 = Fn17121(m, cG)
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
	Fn21542(m, f, 13690, j+44)
	a = m.M
	b = m.StepsLeft
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m6 = Fn17194(m, f)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(j)+100))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = m8
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = 55480606
	m9 = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(m9)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	cH = *(*int32)(unsafe.Add(a, uint32(j+92)))
	if cH == 0 {
		goto cT
	}
	m.StepsLeft = b - 1
	a1 = Fn17121(m, cH)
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
	Fn21542(m, f, 13691, j+36)
	a = m.M
	b = m.StepsLeft
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nc = Fn17194(m, f)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(j)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ne
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = 55480626
	nf = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nf)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	cI = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if cI == 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	a2 = Fn17121(m, cI)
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
	Fn21542(m, f, 13692, j+28)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ni = Fn17194(m, f)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(j)+84))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = nk
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 55480650
	nl = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nl)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	cJ = *(*int32)(unsafe.Add(a, uint32(j+76)))
	if cJ == 0 {
		goto c1
	}
	m.StepsLeft = b - 1
	a3 = Fn17121(m, cJ)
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
	Fn21542(m, f, 13693, j+20)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	no = Fn17194(m, f)
	a = m.M
	b = m.StepsLeft
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	nq = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = nq
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = 55480678
	nr = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nr)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	cK = *(*int32)(unsafe.Add(a, uint32(j+68)))
	if cK == 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	a4 = Fn17121(m, cK)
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
	Fn21542(m, f, 13694, j+12)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nu = Fn17194(m, f)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(j)+68))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = nw
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = 55480704
	nx = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nx)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	cL = *(*int32)(unsafe.Add(a, uint32(j+60)))
	if cL == 0 {
		goto c9
	}
	m.StepsLeft = b - 1
	a5 = Fn17121(m, cL)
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
	Fn21542(m, f, 13695, j+4)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nA = Fn17194(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 55481104
	c = d + 224
	nE = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nE)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	cM = *(*int32)(unsafe.Add(a, uint32(d+220)))
	if cM == 0 {
		goto dd
	}
	m.StepsLeft = b - 1
	a6 = Fn17121(m, cM)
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
	fD = 55481120
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = fD
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = fD
	m.StepsLeft = b - 1
	Fn21542(m, c, 13701, d+76)
	a = m.M
	b = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nH = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = nJ
	*(*int32)(unsafe.Add(a, uint32(d)+212)) = 55481126
	nK = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nK)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	cN = *(*int32)(unsafe.Add(a, uint32(d+212)))
	if cN == 0 {
		goto dh
	}
	m.StepsLeft = b - 1
	a7 = Fn17121(m, cN)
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
	fG = 55481144
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = fG
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = fG
	m.StepsLeft = b - 1
	Fn21542(m, c, 13701, d+68)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nN = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(d)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = nP
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = 55481152
	nQ = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nQ)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	cO = *(*int32)(unsafe.Add(a, uint32(d+204)))
	if cO == 0 {
		goto dl
	}
	m.StepsLeft = b - 1
	a8 = Fn17121(m, cO)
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
	fJ = 55481168
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = fJ
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = fJ
	m.StepsLeft = b - 1
	Fn21542(m, c, 13701, d+60)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nT = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = nV
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 55481174
	nW = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(nW)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	cP = *(*int32)(unsafe.Add(a, uint32(d+196)))
	if cP == 0 {
		goto dp
	}
	m.StepsLeft = b - 1
	a9 = Fn17121(m, cP)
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
	fM = 55481192
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fM
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = fM
	m.StepsLeft = b - 1
	Fn21542(m, c, 13701, d+52)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nZ = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = n1
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 55481200
	n2 = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n2)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	cQ = *(*int32)(unsafe.Add(a, uint32(d+188)))
	if cQ == 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	ba = Fn17121(m, cQ)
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
	fP = 55481216
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fP
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = fP
	m.StepsLeft = b - 1
	Fn21542(m, c, 13701, d+44)
	a = m.M
	b = m.StepsLeft
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n5 = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+188))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = n7
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = 55481222
	n8 = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n8)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	cR = *(*int32)(unsafe.Add(a, uint32(d+180)))
	if cR == 0 {
		goto dx
	}
	m.StepsLeft = b - 1
	bb = Fn17121(m, cR)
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
	fS = 55481238
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = fS
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = fS
	m.StepsLeft = b - 1
	Fn21542(m, c, 13701, d+36)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ob = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = od
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 55481244
	oe = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oe)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	cS = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if cS == 0 {
		goto dB
	}
	m.StepsLeft = b - 1
	bc = Fn17121(m, cS)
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
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 55481252
	k = d + 108
	og = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(og)
	*(*int32)(unsafe.Add(a, uint32(k))) = 23198628
	cT = *(*int32)(unsafe.Add(a, uint32(d+104)))
	if cT == 0 {
		goto dF
	}
	m.StepsLeft = b - 1
	bd = Fn17121(m, cT)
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
	Fn21543(m, c, k, 1)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oj = Fn17194(m, k)
	a = m.M
	b = m.StepsLeft
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	ol = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ol
	m.StepsLeft = b - 1
	om = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = oo
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 55481260
	op = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(op)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	cU = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if cU == 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	be = Fn17121(m, cU)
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
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = 55481270
	or = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(or)
	*(*int32)(unsafe.Add(a, uint32(k))) = 23198628
	cV = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if cV == 0 {
		goto dN
	}
	m.StepsLeft = b - 1
	bf = Fn17121(m, cV)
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
	Fn21543(m, c, k, 1)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ou = Fn17194(m, k)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ow
	m.StepsLeft = b - 1
	ox = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	oz = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = oz
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = 55481280
	oA = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oA)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	cW = *(*int32)(unsafe.Add(a, uint32(d+92)))
	if cW == 0 {
		goto dR
	}
	m.StepsLeft = b - 1
	bg = Fn17121(m, cW)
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
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 55481252
	oC = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oC)
	*(*int32)(unsafe.Add(a, uint32(k))) = 23198628
	cX = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if cX == 0 {
		goto dV
	}
	m.StepsLeft = b - 1
	bh = Fn17121(m, cX)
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
	Fn21543(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oF = Fn17194(m, k)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	oH = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = oH
	m.StepsLeft = b - 1
	oI = Fn17194(m, c)
	a = m.M
	b = m.StepsLeft
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = oK
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 55481288
	oL = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(oL)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23198628
	cY = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if cY == 0 {
		goto dZ
	}
	m.StepsLeft = b - 1
	bi = Fn17121(m, cY)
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
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 55481288
	oN = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(oN)
	*(*int32)(unsafe.Add(a, uint32(k))) = 23198628
	cZ = *(*int32)(unsafe.Add(a, uint32(d+80)))
	if cZ == 0 {
		goto d3
	}
	m.StepsLeft = b - 1
	bj = Fn17121(m, cZ)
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
	Fn21543(m, c, k, 0)
	a = m.M
	b = m.StepsLeft
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oQ = Fn17194(m, k)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = oS
	m.StepsLeft = b - 1
	oT = Fn17194(m, c)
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
	Fn17303(m, c0, 11636, 11637, bk, g+332)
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
	oZ = *(*int32)(unsafe.Add(a, _consts[26]))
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
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = 55481764
	n = l + 160
	ra = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(ra)
	*(*int32)(unsafe.Add(a, uint32(n))) = 23198628
	du = *(*int32)(unsafe.Add(a, uint32(l+76)))
	if du == 0 {
		goto ed
	}
	m.StepsLeft = b - 1
	bI = Fn17121(m, du)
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
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = 55481764
	o = l + 88
	rc = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(rc)
	*(*int32)(unsafe.Add(a, uint32(o))) = 23198628
	dv = *(*int32)(unsafe.Add(a, uint32(l+72)))
	if dv == 0 {
		goto eh
	}
	m.StepsLeft = b - 1
	bJ = Fn17121(m, dv)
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
	Fn21324(m, n, o, hA, dw)
	a = m.M
	b = m.StepsLeft
	re = m.ExcPending
	if re != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rf = Fn17194(m, o)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(l)+72))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = rh
	m.StepsLeft = b - 1
	ri = Fn17194(m, n)
	a = m.M
	b = m.StepsLeft
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, uint32(l)+76))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = rk
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = 55481774
	rl = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rl)
	*(*int32)(unsafe.Add(a, uint32(n))) = 23198628
	dx = *(*int32)(unsafe.Add(a, uint32(l+68)))
	if dx == 0 {
		goto el
	}
	m.StepsLeft = b - 1
	bK = Fn17121(m, dx)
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
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = 55481786
	rn = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(rn)
	*(*int32)(unsafe.Add(a, uint32(o))) = 23198628
	dy = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	if dy == 0 {
		goto ep
	}
	m.StepsLeft = b - 1
	bL = Fn17121(m, dy)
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
	Fn21324(m, n, o, 1, dw)
	a = m.M
	b = m.StepsLeft
	rp = m.ExcPending
	if rp != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rq = Fn17194(m, o)
	a = m.M
	b = m.StepsLeft
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = rs
	m.StepsLeft = b - 1
	rt = Fn17194(m, n)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	rv = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = rv
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = 55481798
	rw = 8
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(rw)
	*(*int32)(unsafe.Add(a, uint32(n))) = 23198628
	dz = *(*int32)(unsafe.Add(a, uint32(l+60)))
	if dz == 0 {
		goto et
	}
	m.StepsLeft = b - 1
	bM = Fn17121(m, dz)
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
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = 55481786
	ry = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(ry)
	*(*int32)(unsafe.Add(a, uint32(o))) = 23198628
	dA = *(*int32)(unsafe.Add(a, uint32(l+56)))
	if dA == 0 {
		goto ex
	}
	m.StepsLeft = b - 1
	bN = Fn17121(m, dA)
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
	Fn21324(m, n, o, hJ, dw)
	a = m.M
	b = m.StepsLeft
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rB = Fn17194(m, o)
	a = m.M
	b = m.StepsLeft
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	rD = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = rD
	m.StepsLeft = b - 1
	rE = Fn17194(m, n)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	rG = *(*int32)(unsafe.Add(a, uint32(l)+60))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = rG
	m.StepsLeft = b - 1
	Fn17098(m, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = 10915
	*(*int32)(unsafe.Add(a, _consts[29])) = 13508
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
	lF = Fn21442(m, eM)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, lF)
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
	*(*int32)(unsafe.Add(a, uint32(c0)+16)) = 10741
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
	*(*int32)(unsafe.Add(a, uint32(g)+212)) = 23198628
	o2 = *(*int32)(unsafe.Add(a, _consts[26]))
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
	pb = Fn17200(m, K, pa)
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
	gu = 55481528
	if gt != gu {
		goto eR
	}
	if bq == c6 {
		goto G
	}
	bs = int32(uint32(bq-c6)>>24) | 1
j:
	m.G0 = bo + 16
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 55481528
	if base.I32_extend8_s(bs) == 0 {
		goto H
	}
	ph = *(*int32)(unsafe.Add(a, _consts[26]))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+60))
	m.StepsLeft = b - 1
	gw = Fn17310(m, pi, K)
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
	*(*int32)(unsafe.Add(a, uint32(g)+148)) = 23198628
	pn = *(*int32)(unsafe.Add(a, _consts[26]))
	y = g + 148
	po = m.G0
	bu = po - 16
	m.G0 = bu
	pp = *(*int32)(unsafe.Add(a, uint32(pn)+60))
	m.StepsLeft = b - 1
	gx = Fn17310(m, pp, g+212)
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
	pC = Fn17200(m, y, pB)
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
	pF = Fn17310(m, pE, y)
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
	df = Fn17080(m, 64)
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
	Fn17315(m, pH, df, 1, g+332)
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
	pV = Fn21426(m, bz, g+84, 1, g+20)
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
	pY = *(*int32)(unsafe.Add(a, _consts[26]))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+60))
	m.StepsLeft = b - 1
	gZ = Fn17310(m, pZ, g+212)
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
	g0 = Fn17310(m, p1, by)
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
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = 23198628
	dm = g + 148
	t = g + 336
	g5 = *(*int32)(unsafe.Add(a, _consts[26]))
	p4 = *(*int32)(unsafe.Add(a, uint32(g5)+60))
	m.StepsLeft = b - 1
	g6 = Fn17310(m, p4, g+212)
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
	g9 = Fn17310(m, qa, dm)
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
	hg = 23198628
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = hg
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 55481528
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
	Fn21323(m, L, dm, t, hh)
	a = m.M
	b = m.StepsLeft
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qs = Fn17194(m, L)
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
	ds = Fn17080(m, 148)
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
	qQ = *(*int32)(unsafe.Add(a, _consts[26]))
	m.StepsLeft = b - 1
	Fn21445(m, qQ, ds, 1, bH+12)
	a = m.M
	b = m.StepsLeft
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	m.G0 = bH + 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 55481536
	N = g + 20
	qS = 8
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(qS)
	*(*int32)(unsafe.Add(a, uint32(N))) = 23198628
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
	Fn21543(m, g+148, N, 0)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	qY = Fn17194(m, N)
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
	q1 = Fn17194(m, g+84)
	a = m.M
	b = m.StepsLeft
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	q3 = Fn17194(m, g+336)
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
	q5 = Fn17194(m, g+148)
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
	q7 = Fn17194(m, g+212)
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
	gv = Fn18298(m, gt, bq, gu, c6, 65536, br, br, bo+12)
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
	pJ = Fn17188(m, df, y)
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
	pP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>3)&8188)+uint32(_consts[30])))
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
	pT = Fn17136(m, bz, gS, bC, bA+12)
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
	Fn17108(m, di<<1+gX, bz, bC)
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
	qf = Fn17200(m, t, bF)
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
	S = Fn21520(m, ds, hh, 0)
	a = m.M
	b = m.StepsLeft
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = gY
	qy = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+84)) = uint16(qy)
	*(*int32)(unsafe.Add(a, uint32(S)+80)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(S))) = 55481432
	m.StepsLeft = b - 1
	hj = Fn17302(m, 11149, 10740, 0, 7, hi)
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
	*(*int32)(unsafe.Add(a, uint32(hj)+20)) = 13707
	hk = S + 80
	m.StepsLeft = b - 1
	qB = Fn17200(m, hk, dm)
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
	qF = Fn17175(m, hk, bG+14, 0, 1)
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
	qI = Fn17232(m, qF, t, hn, hp)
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
	Fn17305(m, hv)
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
