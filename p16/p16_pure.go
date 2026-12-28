package p16

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p10"
	"unsafe"
)

func Fn5656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f7, d, f8, B, a4, cK, f9, cL, ga, f, cM, gb, gc, a5, gd, ge int32
	var gf, cN, gg, an, cO, cP, cQ, gh, cR, cS, gi, ao, gj, gk, gl, gm int32
	var cT, gn, gp, gq, a6, gr, gs, gt, gu, gv, gw, a7, gx, gy, gz, cU int32
	var gA, ap, cV, cW, cX, gB, cY, cZ, gC, aq, gD, gE, gF, gG, c0, gH int32
	var gI, gJ, a8, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var gX, gY, U, gZ, ar, c1, V, c2, as, a9, c3, c4, g0, ba, g1, c5 int32
	var c6, c7, q, c8, g2, c9, da, j, db, dc, dd, bb, g3, g4, g5, bc int32
	var bd, t, u, be, g6, g7, de, g8, df, g9, ha, hb, hc, hd, he, W int32
	var hf, hg, hh, hi, hj, hk, C, D, hl, at, bf, X, dg, au, bg, dh int32
	var di, hm, bh, hn, dj, dk, dl, r, dm, ho, dn, do, k, dp, dq, dr int32
	var bi, hp, hq, hr, bj, bk, v, w, bl, hs, ht, ds, hu, dt, hv, hw int32
	var hx, hy, hz, hA, Y, hB, hC, hD, hE, hF, hG, E, du, hH, hI, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var h0, h1, h2, dv, h3, h4, dw, h5, h6, h7, h8, x, h9, ia, F, av int32
	var dx, dy, dz, ib, dA, dB, bm, ic, id, ie, ig, bn, ih, ii, bo, ij int32
	var ik, bp, il, aw, im, bq, in, io, br, ip, iq, bs, dC, ir, is, dD int32
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, ax, iF, iG, G int32
	var ay, dE, dF, dG, iH, dH, dI, bt, iI, iJ, iK, iL, bu, iM, iN, bv int32
	var iO, iP, bw, iQ, H, az, dJ, dK, dL, iR, dM, dN, bx, iS, iT, iU int32
	var iV, by, iW, iX, bz, iY, iZ, bA, i0, I, aA, dO, dP, dQ, i1, dR int32
	var dS, bB, i2, i3, i4, i5, bC, i6, i7, bD, i8, i9, bE, dT, bF, dU int32
	var dV, dW, dX, bG, aB, dY, dZ, d0, bH, aC, d1, d2, bI, d3, d4, aD int32
	var ja, jb, jc, jd, je, jf, jg, jh, ji, d5, jj, aE, Z, d6, aF, aG int32
	var d7, d8, jk, bJ, jl, d9, bK, n, jm, ea, eb, o, ec, jn, jo, aa int32
	var ab, jp, jq, jr, js, jt, ed, ju, jv, ee, jw, jx, jy, ef, jz, jA int32
	var jB, jC, jD, jE, jF, bL, jG, jH, eg, jI, jJ, jK, jL, jM, jN, eh int32
	var jO, jP, jQ, jR, ei, jS, jT, jU, jV, bM, jW, jX, jY, jZ, j0, j1 int32
	var ej, j2, j3, j4, bN, i, ac, J, aH, ek, j5, j6, j7, ad, ae, j8 int32
	var aI, j9, el, em, en, eo, ep, eq, er, bO, bP, es, et, eu, ev, ew int32
	var bQ, ex, ey, bR, bS, bT, ez, ka, kb, kc, aJ, kd, ke, aK, bU, kf int32
	var kg, kh, aL, ki, kj, eA, aM, eB, eC, kk, eD, kl, km, kn, bV, eE int32
	var ko, kp, bW, kq, kr, ks, y, kt, ku, K, eF, aN, eG, kv, eH, kw int32
	var eI, eJ, af, aO, kx, aP, ky, eK, eL, eM, eN, eO, eP, eQ, bX, bY int32
	var eR, eS, eT, eU, aQ, bZ, eV, eW, eX, eY, b0, b1, eZ, e0, b2, b3 int32
	var b4, e1, e2, b5, b6, b7, e3, kz, kA, kB, aR, kC, kD, b8, aS, kE int32
	var kF, b9, e4, kG, e5, kH, kI, kJ, ca, cb, aT, kK, kL, e6, cc, kM int32
	var e7, kN, e8, kO, s, ag, e9, kP, fa, kQ, kR, kS, aU, kT, kU, fb int32
	var aV, fc, fd, kV, fe, kW, kX, kY, cd, ff, kZ, k0, ce, k1, k2, k3 int32
	var aW, k4, k5, k6, k7, fg, k8, k9, cf, cg, la, fh, fi, fj, ch, lb int32
	var lc, ld, le, lf, lg, fk, lh, li, lj, lk, l, ci, fl, fm, fn, ll int32
	var fo, lm, cj, ln, L, lo, lp, ah, ck, lq, z, lr, fp, ai, cl, fq int32
	var ls, N, lt, fr, lu, fs, lv, lw, ft, lx, ly, lz, lA, lB, O, fu int32
	var cm, lC, fv, lD, fw, aX, lE, lF, lG, aY, fx, cn, co, fy, lH, fz int32
	var aZ, cp, lI, A, lJ, lK, P, cq, lL, a0, lM, lN, lO, p, lP, lQ int32
	var lR, aj, lS, fA, fB, lT, lU, a1, fC, fD, fE, lV, fF, fG, lW, cr int32
	var cs, fH, lX, lY, lZ, fI, l2, l3, l4, l5, l6, l7, Q, a2, fJ, fK int32
	var fL, l8, fM, fN, ct, l9, ma, mb, mc, cu, md, me, cv, mf, mg, cw int32
	var R, cx, mh, cy, fO, mi, mj, g, h, cz, fP, mk, ml, mm, mn, cA int32
	var fQ, mo, mp, mq, mr, fR, ms, mt, mu, mv, mw, c, fS, mx, e int32
	var my, mz, mA, mB, mC, mD, mE, mF, mG, ak, mH, S, fT, fU, al, fV float64
	var mI, mJ, mK float64
	var am, cB, T, fW, fX, fY, fZ, cC, f0, f1, f2, cD, cE, cF, f3, f4 int64
	var cG, cH, a3, cI, f5, cJ, f6, mL, mM, mN int64
	f7 = m.G0
	d = f7 - 240
	m.G0 = d
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f8 != 0 {
		e = 0
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+204))
	if a4 != 0 {
		goto ao
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(B)+212))
	if 5000 <= cL {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B)+212)) = cL + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cM {
	case 0:
		c = cM
		goto b
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	case 6:
		goto aw
	case 7:
		goto ax
	case 8:
		goto ay
	case 9:
		goto az
	case 10:
		goto aA
	case 11:
		goto aB
	case 12:
		goto aC
	case 13:
		goto aD
	case 14:
		goto aE
	case 15, 16:
		goto aF
	case 17:
		goto aG
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, d+16)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = d + 240
	m.StepsLeft = b
	return e
ao:
	cK = *(*int32)(unsafe.Add(a, uint32(B)+208))
	if !(uint32(a4-1) < uint32(cK)) {
		*(*int32)(unsafe.Add(a, uint32(B)+208)) = cK + 1
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(B)+208)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = 8777014
	m.StepsLeft = b - 1
	Fn5569(m, l0, 25, 9031526, d+224)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 == 0 {
		e = 0
		goto c
	}
a:
	m.StepsLeft = b
	return 0
aq:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8777039
	m.StepsLeft = b - 1
	Fn5569(m, l0, 26, 9031526, d)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	e = 0
	goto c
b:
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mx = *(*int32)(unsafe.Add(a, uint32(fS)+212))
	*(*int32)(unsafe.Add(a, uint32(fS)+212)) = mx - 1
	e = c
	goto c
x:
	e = 0
	goto c
y:
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fQ != -1 {
		goto aH
	}
	fR = cA
aI:
	ms = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+4))
	m.StepsLeft = b - 1
	mu = Fn5620(m, l0, mt)
	a = m.M
	b = m.StepsLeft
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, l0, mu)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	c = fR
	goto b
z:
	e = 0
	goto c
A:
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fP == -1 {
		c = cz
		goto b
	}
	mk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	ml = Fn5656(m, l0, mk+fP*40)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if mn != 0 {
		goto z
	}
	c = ml + cz
	goto b
d:
	if g == 2 {
		c = h
		goto b
	}
	e = 0
	goto c
B:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cx == 0 {
		c = R
		goto b
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cx)))
	if mh != 1 {
		c = R
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	if cy == 0 {
		c = R
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(cy)))
	if fO < 2 {
		c = R
		goto b
	}
	mi = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	m.StepsLeft = b - 1
	Fn5564(m, mi, fO)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	c = R
	goto b
aJ:
	l7 = m.G0
	Q = l7 - 32
	m.G0 = Q
	if l0 == 0 {
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a2 <= 0 {
		goto C
	}
	fJ = 1
	fK = a2 - fJ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a2 != fJ {
		goto aK
	}
	fM = 0
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fM
	fN = fL + fK<<2
	ct = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	if ct != 0 {
		goto aM
	}
C:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, Q)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
D:
	m.G0 = Q + 32
	c = x
	goto b
aG:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fI == -1 {
		goto aN
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	l3 = Fn5656(m, l0, l2+fI*40)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l5 == 0 {
		R = l3
		goto B
	}
	e = 0
	goto c
aF:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == -1 {
		aj = 0
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ci == -1 {
		p = l
		goto e
	}
	fl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fm = l * 40
	fn = fl + fm
	ll = *(*int32)(unsafe.Add(a, uint32(fn)))
	if ll&-2 != 16 {
		goto f
	}
	fo = fl + ci*40
	lm = *(*int32)(unsafe.Add(a, uint32(fo)))
	if lm != 11 {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(fo)+24))
	if cj == 0 {
		goto f
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cj)))
	if ln != 3 {
		goto f
	}
	mI = *(*float64)(unsafe.Add(a, uint32(cj)+16))
	if base.F64_ne(mI, float64(1)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 0
	m.StepsLeft = b - 1
	L = Fn5671(m, l0, fn, d+236)
	a = m.M
	b = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lp != 0 {
		g = 1
		h = L
		goto d
	}
	ah = 2
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ck == 0 {
		g = ah
		h = L
		goto d
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if lq != 1 {
		g = ah
		h = L
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if z == 0 {
		g = ah
		h = L
		goto d
	}
	lr = *(*int32)(unsafe.Add(a, uint32(z)))
	if lr < 2 {
		g = ah
		h = L
		goto d
	}
	if z == 0 {
		goto E
	}
	fp = *(*int32)(unsafe.Add(a, uint32(z)))
	if fp <= 1 {
		goto E
	}
	ai = fp
	cl = 4
	fq = 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ls = *(*int32)(unsafe.Add(a, uint32(z)+8))
	N = *(*int32)(unsafe.Add(a, uint32(ls+cl)))
	if N == 0 {
		O = ai
		goto i
	}
	lt = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if lt != 18 {
		O = ai
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(N)))
	if fr == 0 {
		O = ai
		goto i
	}
	lu = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	if lu == 18 {
		O = ai
		goto i
	}
	fs = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if fs != 0 {
		goto aP
	}
aQ:
	ft = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ft != 0 {
		goto aR
	}
aS:
	lz = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[lz].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(z)))
	O = lB
i:
	fu = fq + 1
	if fu < O {
		ai = O
		cl = cl + 4
		fq = fu
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
E:
	g = ah
	h = L
	goto d
aE:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if fk == -1 {
		goto aT
	}
	lh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	li = Fn5656(m, l0, lh+fk*40)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lk == 0 {
		cz = li
		goto A
	}
	goto z
aD:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e4 == -1 {
		goto aU
	}
	kG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	e5 = Fn5656(m, l0, kG+e4*40)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kI != 0 {
		c = e5
		goto b
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ca = e5
	cb = kJ
aV:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aT+b9 <= cb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, d+112)
	a = m.M
	b = m.StepsLeft
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	e = 0
	goto c
aC:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ej == -1 {
		goto aX
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	j3 = Fn5656(m, l0, j2+ej*40)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	bN = j3
aY:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ac == 0 {
		goto aZ
	}
	aL = 0
	if base.B2i32(i == aL)|base.B2i32(ac == aL) != 0 {
		bW = aL
		goto F
	}
	m.StepsLeft = b - 1
	ki = Fn5077(m, ac, 8614254)
	a = m.M
	b = m.StepsLeft
	if ki != 0 {
		bW = 8730950
		goto F
	}
	kj = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if kj == 0 {
		goto G
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if eA <= 0 {
		goto G
	}
	aM = 0
	eB = eA
	eC = aL
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = *(*int32)(unsafe.Add(a, uint32(i)+56))
	eD = *(*int32)(unsafe.Add(a, uint32(kk+aM)))
	if eD != 0 {
		goto a1
	}
	bV = eB
a2:
	eE = eC + 1
	if eE < bV {
		aM = aM + 4
		eB = bV
		eC = eE
		goto a0
	}
G:
	ko = *(*int32)(unsafe.Add(a, uint32(i)+88))
	m.StepsLeft = b - 1
	kp = Fn5160(m, ko, ac)
	a = m.M
	b = m.StepsLeft
	bW = kp
F:
	y = bW
a3:
	if y == 0 {
		goto a4
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eF = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aN == eF {
		aS = eF
		goto H
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	if eG != 0 {
		goto a5
	}
a6:
	eI = 0
	if K == eI {
		aS = eI
		goto H
	}
	eJ = 0
	af = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if af == eJ {
		b8 = eJ
		goto I
	}
	aO = 0
	kx = m.G0
	aP = kx - 16
	m.G0 = aP
	if base.B2i32(af == aO)|base.B2i32(K == aO) != 0 {
		aR = aO
		goto o
	}
	ky = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ky == 0 {
		aR = aO
		goto o
	}
	eK = *(*int32)(unsafe.Add(a, uint32(af)+16))
	eL = base.I32_rotl(eK, int32(15))
	eM = eK ^ 15104
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if eN != 0 {
		goto a7
	}
	eT = eL
	eU = eM
a8:
	aQ = eU * 9
	bZ = base.I32_rotl(eT+aQ, int32(7)) * 5
	if y == 0 {
		b2 = bZ
		b3 = aQ
		goto J
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if eV == 0 {
		b2 = bZ
		b3 = aQ
		goto J
	}
	eW = eV
	eX = bZ
	eY = aQ
	b0 = y + 1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = (eY + eW&255) * 9
	eZ = base.I32_rotl(b1+eX, int32(7)) * 5
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if e0 != 0 {
		eW = e0
		eX = eZ
		eY = b1
		b0 = b0 + 1
		goto a9
	}
	b2 = eZ
	b3 = b1
J:
	b4 = 0
	e1 = b3 * 9
	e2 = 5
	b5 = base.I32_rotl(b2+e1, int32(7)) * e2
	b6 = b5 ^ e1 + base.I32_rotl(b5, int32(14))
	b7 = b6 ^ b5 + base.I32_rotl(b6, int32(26))
	e3 = b7 ^ b6 + base.I32_rotl(b7, e2)
	m.StepsLeft = b - 1
	kz = Fn5155(m, af, K, y, b4, e3^b7+base.I32_rotl(e3, int32(24)), aP+12)
	a = m.M
	b = m.StepsLeft
	kA = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if kA == b4 {
		aR = b4
		goto o
	}
	kB = *(*int32)(unsafe.Add(a, uint32(kz)+16))
	aR = kB
o:
	m.G0 = aP + 16
	m.StepsLeft = b - 1
	kC = Fn5588(m, aR)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	b8 = kC
I:
	aS = b8
H:
	if aS == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn5573(m, l0, aS)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	c = bN
	goto b
aB:
	jY = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	jZ = Fn5605(m, l0, jY)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, l0, jZ)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	c = 0
	goto b
aA:
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ei == -1 {
		goto bb
	}
	jS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	jT = Fn5656(m, l0, jS+ei*40)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jV != 0 {
		goto bc
	}
	bM = 0
	m.StepsLeft = b - 1
	jW = Fn5670(m, l0, l1, bM, bM, bM)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	c = jW + jT
	goto b
az:
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eh == -1 {
		goto bd
	}
	jO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	jP = Fn5656(m, l0, jO+eh*40)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jR == 0 {
		cA = jP
		goto y
	}
	goto x
ay:
	m.StepsLeft = b - 1
	Fn5619(m, l0)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	c = 0
	goto b
ax:
	ja = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	jc = Fn5656(m, l0, ja+jb*40)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if je != 0 {
		goto be
	}
	jf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	jh = Fn5656(m, l0, jf+jg*40)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	d5 = 0
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if jj != 0 {
		e = d5
		goto c
	}
	aE = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Z <= aE {
		aa = aE
		ab = aE
		goto j
	}
	d6 = 1
	aF = Z - d6
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z == d6 {
		goto bf
	}
	bJ = 2
	jl = *(*int32)(unsafe.Add(a, uint32(aG+Z<<(uint(bJ)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = jl
	d9 = Z - bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d9
	bK = aG + aF<<(uint(bJ)%32)
	n = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	if aF != 1 {
		goto bg
	}
	ea = 0
bh:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ea
	eb = aG + d9<<2
	o = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec
	if o == ec {
		goto bi
	}
	jn = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(n == 0)|base.B2i32(jn != 1) != 0 {
		aa = o
		ab = n
		goto j
	}
	jo = *(*int32)(unsafe.Add(a, uint32(n)))
	if jo == 1 {
		goto bj
	}
	aa = o
	ab = n
j:
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, jp, aa)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, jr, ab)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, d+48)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	e = d5
	goto c
aw:
	iv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	ix = Fn5656(m, l0, iv+iw*40)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if iz != 0 {
		goto bk
	}
	iA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	iC = Fn5656(m, l0, iA+iB*40)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if iE != 0 {
		e = 0
		goto c
	}
	ax = ix + iC
	iF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch iF {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto bn
	default:
		c = ax
		goto b
	}
av:
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	dv = Fn5656(m, l0, h1+h2*40)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h4 != 0 {
		goto bo
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dw != -1 {
		goto bp
	}
	x = dv
bq:
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch h9 {
	case 0:
		goto aJ
	case 1:
		goto br
	case 2:
		goto bs
	case 3:
		goto bt
	default:
		c = x
		goto b
	}
au:
	hK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	hM = Fn5656(m, l0, hK+hL*40)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hO != 0 {
		goto bu
	}
	hP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	hR = Fn5656(m, l0, hP+hQ*40)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if hT != 0 {
		e = 0
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	hW = Fn5602(m, l0, hU, hV)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hY = Fn5633(m, l0, hW)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, l0, hY)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	c = hM + hR
	goto b
at:
	gO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	gQ = Fn5656(m, l0, gO+gP*40)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gS != 0 {
		goto bv
	}
	gT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	gV = Fn5656(m, l0, gT+gU*40)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gX != 0 {
		e = 0
		goto c
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if gY != 0 {
		goto bw
	}
	D = 0
	hl = m.G0
	at = hl - 16
	m.G0 = at
	if l0 == D {
		E = D
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bf == 0 {
		E = D
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if X <= 0 {
		bi = D
		goto K
	}
	dg = 1
	au = X - dg
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X == dg {
		goto bx
	}
	bh = 2
	hn = *(*int32)(unsafe.Add(a, uint32(bg+X<<(uint(bh)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = hn
	dj = X - bh
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dj
	dk = au << (uint(bh) % 32)
	dl = bg + dk
	r = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if au != 1 {
		goto by
	}
	dn = 0
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dn
	do = dm + dj<<2
	k = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	if r != 0 {
		goto bA
	}
	dq = dp
bB:
	if dq != 0 {
		goto bC
	}
	if k != 0 {
		goto bD
	}
	dr = r
bE:
	bi = dr
K:
	m.StepsLeft = b - 1
	Fn5574(m, bf, bi)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, at)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	E = D
g:
	m.G0 = at + 16
	du = E
bF:
	m.StepsLeft = b - 1
	hH = Fn5633(m, l0, du)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, l0, hH)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	c = gQ + gV
	goto b
as:
	gv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	a7 = Fn5656(m, l0, gv+gw*40)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gy != 0 {
		e = 0
		goto c
	}
	m.StepsLeft = b - 1
	Fn5606(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cU == 0 {
		goto bG
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if gA == 1 {
		goto bH
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ap <= 0 {
		goto bI
	}
	cV = 1
	cW = ap - cV
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap != cV {
		goto bJ
	}
	cY = 0
bK:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cY
	cZ = cX + cW<<2
	gC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	aq = gC
bL:
	gD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	gF = Fn5656(m, l0, gD+gE*40)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	c0 = gF + a7
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gH != 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	Fn5606(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a8 != 0 {
		goto bN
	}
bO:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, gM, aq)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	c = c0
	goto b
ar:
	gb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	a5 = Fn5656(m, l0, gb+gc*40)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ge != 0 {
		e = 0
		goto c
	}
	m.StepsLeft = b - 1
	Fn5606(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cN == 0 {
		goto bP
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if gg == 0 {
		goto bQ
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if an <= 0 {
		goto bR
	}
	cO = 1
	cP = an - cO
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != cO {
		goto bS
	}
	cR = 0
bT:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cR
	cS = cQ + cP<<2
	gi = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	ao = gi
bU:
	gj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	gl = Fn5656(m, l0, gj+gk*40)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	cT = gl + a5
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if gn != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	Fn5606(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a6 != 0 {
		goto bW
	}
bX:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, gt, ao)
	a = m.M
	b = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	c = cT
	goto b
bP:
	c = a5
	goto b
bQ:
	c = a5
	goto b
bR:
	ao = 0
	goto bU
bS:
	gh = *(*int32)(unsafe.Add(a, uint32(cQ+an<<2-8)))
	cR = gh
	goto bT
bV:
	m.StepsLeft = b - 1
	Fn5571(m, ao)
	a = m.M
	b = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	c = cT
	goto b
bW:
	gr = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = gr & gs
	goto bX
bG:
	c = a7
	goto b
bH:
	c = a7
	goto b
bI:
	aq = 0
	goto bL
bJ:
	gB = *(*int32)(unsafe.Add(a, uint32(cX+ap<<2-8)))
	cY = gB
	goto bK
bM:
	m.StepsLeft = b - 1
	Fn5571(m, aq)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	c = c0
	goto b
bN:
	gK = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = gK | gL
	goto bO
bv:
	e = 0
	goto c
bw:
	U = 0
	gZ = m.G0
	ar = gZ - 16
	m.G0 = ar
	if l0 == U {
		C = U
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c1 == 0 {
		C = U
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if V <= 0 {
		bb = U
		goto L
	}
	c2 = 1
	as = V - c2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V == c2 {
		goto bY
	}
	ba = 2
	g1 = *(*int32)(unsafe.Add(a, uint32(a9+V<<(uint(ba)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g1
	c5 = V - ba
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c5
	c6 = as << (uint(ba) % 32)
	c7 = a9 + c6
	q = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as != 1 {
		goto bZ
	}
	c9 = 0
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = c8 + c5<<2
	j = *(*int32)(unsafe.Add(a, uint32(da)))
	db = 0
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	if q != 0 {
		goto b1
	}
	dc = db
b2:
	if dc != 0 {
		goto b3
	}
	if j != 0 {
		goto b4
	}
	dd = q
b5:
	bb = dd
L:
	m.StepsLeft = b - 1
	Fn5574(m, c1, bb)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, ar)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	C = U
h:
	m.G0 = ar + 16
	du = C
	goto bF
b3:
	if j == q {
		goto b6
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	switch bd - 1 {
	case 0, 8:
		goto b7
	default:
	}
	switch bc - 1 {
	case 0, 8:
		t = q
		u = j
		be = bd
		goto p
	default:
	}
	m.StepsLeft = b - 1
	hj = Fn5598(m, l0, j, q)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	C = hj
	goto h
bY:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c3
	c4 = a9 + as<<2
	g0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c3
	bb = g0
	goto L
bZ:
	g2 = *(*int32)(unsafe.Add(a, uint32(c8+c6-8)))
	c9 = g2
	goto b0
b1:
	dc = j
	goto b2
b4:
	dd = j
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5571(m, j)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	C = 1
	goto h
p:
	switch be - 1 {
	case 0, 8:
		goto b8
	case 1:
		goto b9
	case 2:
		goto ca
	case 3:
		goto cb
	default:
		W = 0
	}
k:
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, hf, u)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, hh, t)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	C = W
	goto h
b7:
	switch bc - 1 {
	case 0, 8:
		t = q
		u = j
		be = bd
		goto p
	default:
	}
	t = j
	u = q
	be = bc
	goto p
cb:
	hc = *(*int32)(unsafe.Add(a, uint32(t)+24))
	m.StepsLeft = b - 1
	hd = Fn5597(m, l0, u, hc, 0)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	W = hd
	goto k
ca:
	my = *(*float64)(unsafe.Add(a, uint32(t)+16))
	m.StepsLeft = b - 1
	ha = Fn5596(m, l0, u, my, 0)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	W = ha
	goto k
b9:
	de = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if de != 0 {
		goto cc
	}
	df = 0
cd:
	g9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = base.B2i32(df == g9)
	goto k
b8:
	m.StepsLeft = b - 1
	g6 = Fn5595(m, l0, u, t, 0)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	W = g6
	goto k
cc:
	g8 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = base.B2i32(g8 != 0)
	goto cd
bC:
	if k == r {
		goto ce
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	switch bk - 1 {
	case 0, 8:
		goto cf
	default:
	}
	switch bj - 1 {
	case 0, 8:
		v = r
		w = k
		bl = bk
		goto q
	default:
	}
	m.StepsLeft = b - 1
	hF = Fn5598(m, l0, k, r)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	E = base.B2i32(hF == 0)
	goto g
bx:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dh
	di = bg + au<<2
	hm = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dh
	bi = hm
	goto K
by:
	ho = *(*int32)(unsafe.Add(a, uint32(dm+dk-8)))
	dn = ho
	goto bz
bA:
	dq = k
	goto bB
bD:
	dr = k
	goto bE
ce:
	m.StepsLeft = b - 1
	Fn5574(m, bf, k)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	E = D
	goto g
q:
	switch bl - 1 {
	case 0, 8:
		goto cg
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
		goto cj
	default:
		Y = 0
	}
l:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, hB, w)
	a = m.M
	b = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, hD, v)
	a = m.M
	b = m.StepsLeft
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	E = Y
	goto g
cf:
	switch bj - 1 {
	case 0, 8:
		v = r
		w = k
		bl = bk
		goto q
	default:
	}
	v = k
	w = r
	bl = bj
	goto q
cj:
	hy = *(*int32)(unsafe.Add(a, uint32(v)+24))
	m.StepsLeft = b - 1
	hz = Fn5597(m, l0, w, hy, 1)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	Y = hz
	goto l
ci:
	mz = *(*float64)(unsafe.Add(a, uint32(v)+16))
	m.StepsLeft = b - 1
	hw = Fn5596(m, l0, w, mz, 1)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	Y = hw
	goto l
ch:
	ds = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ds != 0 {
		goto ck
	}
	dt = 0
cl:
	hv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	Y = base.B2i32(dt != hv)
	goto l
cg:
	m.StepsLeft = b - 1
	hs = Fn5595(m, l0, w, v, 1)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	Y = hs
	goto l
ck:
	hu = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = base.B2i32(hu != 0)
	goto cl
bu:
	e = 0
	goto c
bo:
	e = 0
	goto c
bp:
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	h6 = Fn5656(m, l0, h5+dw*40)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h8 == 0 {
		x = h6 + dv
		goto bq
	}
	e = 0
	goto c
bt:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dC == 0 {
		goto M
	}
	ir = *(*int32)(unsafe.Add(a, uint32(dC)))
	if ir == 3 {
		c = x
		goto b
	}
	m.StepsLeft = b - 1
	Fn5601(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dD == 0 {
		goto M
	}
	it = *(*int32)(unsafe.Add(a, uint32(dD)))
	if it == 3 {
		c = x
		goto b
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, d+32)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	e = 0
	goto c
bs:
	il = m.G0
	aw = il - 16
	m.G0 = aw
	if l0 == 0 {
		goto r
	}
	im = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if im == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bq == 0 {
		goto N
	}
	in = *(*int32)(unsafe.Add(a, uint32(bq)))
	if in == 3 {
		bs = bq
		goto O
	}
	m.StepsLeft = b - 1
	Fn5601(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if br == 0 {
		goto N
	}
	ip = *(*int32)(unsafe.Add(a, uint32(br)))
	if ip == 3 {
		bs = br
		goto O
	}
N:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, aw)
	a = m.M
	b = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
r:
	m.G0 = aw + 16
	c = x
	goto b
br:
	ia = m.G0
	F = ia - 32
	m.G0 = F
	if l0 == 0 {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if av <= 0 {
		goto P
	}
	dx = 1
	dy = av - dx
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != dx {
		goto cm
	}
	dA = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dA
	dB = dz + dy<<2
	bm = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	if bm != 0 {
		goto co
	}
P:
	*(*int32)(unsafe.Add(a, uint32(F))) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, F)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
Q:
	m.G0 = F + 32
	c = x
	goto b
co:
	m.StepsLeft = b - 1
	mA = Fn5575(m, l0, bm)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, ie, bm)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bn == 0 {
		goto R
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bn)))
	if ih == 3 {
		bp = bn
		goto S
	}
	m.StepsLeft = b - 1
	Fn5601(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bo == 0 {
		goto R
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bo)))
	if ij == 3 {
		bp = bo
		goto S
	}
R:
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, F+16)
	a = m.M
	b = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto Q
cm:
	ib = *(*int32)(unsafe.Add(a, uint32(dz+av<<2-8)))
	dA = ib
	goto cn
S:
	mB = *(*float64)(unsafe.Add(a, uint32(bp)+16))
	*(*float64)(unsafe.Add(a, uint32(bp)+16)) = base.F64_add(mA, mB)
	goto Q
O:
	mC = *(*float64)(unsafe.Add(a, uint32(bs)+16))
	*(*float64)(unsafe.Add(a, uint32(bs)+16)) = base.F64_neg(mC)
	goto r
bk:
	e = 0
	goto c
bn:
	i0 = m.G0
	I = i0 - 32
	m.G0 = I
	if l0 == 0 {
		goto T
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aA <= 0 {
		goto T
	}
	dO = 1
	dP = aA - dO
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aA != dO {
		goto cp
	}
	dR = 0
cq:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dR
	dS = dQ + dP<<2
	bB = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	if bB != 0 {
		goto cr
	}
T:
	*(*int32)(unsafe.Add(a, uint32(I))) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, I)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
U:
	m.G0 = I + 32
	c = ax
	goto b
bm:
	iQ = m.G0
	H = iQ - 32
	m.G0 = H
	if l0 == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if az <= 0 {
		goto V
	}
	dJ = 1
	dK = az - dJ
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if az != dJ {
		goto cs
	}
	dM = 0
ct:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dM
	dN = dL + dK<<2
	bx = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	if bx != 0 {
		goto cu
	}
V:
	*(*int32)(unsafe.Add(a, uint32(H))) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, H)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
W:
	m.G0 = H + 32
	c = ax
	goto b
bl:
	iG = m.G0
	G = iG - 32
	m.G0 = G
	if l0 == 0 {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ay <= 0 {
		goto X
	}
	dE = 1
	dF = ay - dE
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ay != dE {
		goto cv
	}
	dH = 0
cw:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dH
	dI = dG + dF<<2
	bt = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	if bt != 0 {
		goto cx
	}
X:
	*(*int32)(unsafe.Add(a, uint32(G))) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, G)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
Y:
	m.G0 = G + 32
	c = ax
	goto b
cx:
	m.StepsLeft = b - 1
	mD = Fn5575(m, l0, bt)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, iK, bt)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bu == 0 {
		goto Z
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if iM == 3 {
		bw = bu
		goto aa
	}
	m.StepsLeft = b - 1
	Fn5601(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bv == 0 {
		goto Z
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if iO == 3 {
		bw = bv
		goto aa
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, G+16)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	goto Y
cv:
	iH = *(*int32)(unsafe.Add(a, uint32(dG+ay<<2-8)))
	dH = iH
	goto cw
aa:
	mE = *(*float64)(unsafe.Add(a, uint32(bw)+16))
	*(*float64)(unsafe.Add(a, uint32(bw)+16)) = base.F64_mul(mD, mE)
	goto Y
cu:
	m.StepsLeft = b - 1
	mF = Fn5575(m, l0, bx)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, iU, bx)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if by == 0 {
		goto ab
	}
	iW = *(*int32)(unsafe.Add(a, uint32(by)))
	if iW == 3 {
		bA = by
		goto ac
	}
	m.StepsLeft = b - 1
	Fn5601(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bz == 0 {
		goto ab
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bz)))
	if iY == 3 {
		bA = bz
		goto ac
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, H+16)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto W
cs:
	iR = *(*int32)(unsafe.Add(a, uint32(dL+az<<2-8)))
	dM = iR
	goto ct
ac:
	mG = *(*float64)(unsafe.Add(a, uint32(bA)+16))
	*(*float64)(unsafe.Add(a, uint32(bA)+16)) = base.F64_div(mG, mF)
	goto W
cr:
	m.StepsLeft = b - 1
	ak = Fn5575(m, l0, bB)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, i4, bB)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bC == 0 {
		goto ad
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if i6 == 3 {
		bE = bC
		goto ae
	}
	m.StepsLeft = b - 1
	Fn5601(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bD == 0 {
		goto ad
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if i8 == 3 {
		bE = bD
		goto ae
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, I+16)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto U
cp:
	i1 = *(*int32)(unsafe.Add(a, uint32(dQ+aA<<2-8)))
	dR = i1
	goto cq
ae:
	if base.F64_eq(ak, float64(0)) != 0 {
		goto cy
	}
	S = *(*float64)(unsafe.Add(a, uint32(bE)+16))
	am = base.I64_reinterpret_f64(ak)
	cB = am << 1
	if base.B2i32(cB == 0)|base.F64_ne(ak, ak) == 0 {
		goto cz
	}
cA:
	fT = base.F64_mul(S, ak)
	al = base.F64_div(fT, fT)
m:
	fV = al
cB:
	*(*float64)(unsafe.Add(a, uint32(bE)+16)) = fV
	goto U
cy:
	mH = *(*float64)(unsafe.Add(a, _consts[1]))
	fV = mH
	goto cB
cC:
	fW = T << 1
	if uint64(fW) <= uint64(cB) {
		goto cD
	}
	dU = base.I32_wrap_i64(int64(uint64(am)>>52)) & 2047
	if bF == 0 {
		goto cE
	}
	aB = bF
	cC = T&4503599627370495 | 4503599627370496
cF:
	if dU == 0 {
		goto cG
	}
	aC = dU
	cD = am&4503599627370495 | 4503599627370496
cH:
	if aC < aB {
		goto cI
	}
	cG = cC
	bI = aB
cJ:
	cH = cG - cD
	if cH < 0 {
		a3 = cG
		goto af
	}
	if cH != 0 {
		a3 = cH
		goto af
	}
	al = base.F64_mul(S, float64(0))
	goto m
cz:
	T = base.I64_reinterpret_f64(S)
	dT = 2047
	bF = base.I32_wrap_i64(int64(uint64(T)>>52)) & dT
	if bF != dT {
		goto cC
	}
	goto cA
cD:
	if fW == cB {
		goto cK
	}
	fU = S
cL:
	al = fU
	goto m
cK:
	fU = base.F64_mul(S, float64(0))
	goto cL
cE:
	dV = 0
	fX = T << 12
	if 0 <= fX {
		goto cM
	}
	bG = dV
cN:
	aB = bG
	cC = T << (uint(base.I64_extend_i32_u(1-bG)) % 64)
	goto cF
cM:
	fY = fX
	dW = dV
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = dW - 1
	fZ = fY << 1
	if 0 <= fZ {
		fY = fZ
		dW = dX
		goto cO
	}
	bG = dX
	goto cN
cG:
	dY = 0
	f0 = am << 12
	if 0 <= f0 {
		goto cP
	}
	bH = dY
cQ:
	aC = bH
	cD = am << (uint(base.I64_extend_i32_u(1-bH)) % 64)
	goto cH
cP:
	f1 = f0
	dZ = dY
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = dZ - 1
	f2 = f1 << 1
	if 0 <= f2 {
		f1 = f2
		dZ = d0
		goto cR
	}
	bH = d0
	goto cQ
cI:
	cE = cC
	d1 = aB
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = cE - cD
	if cF < 0 {
		f3 = cE
		goto ag
	}
	if cF != 0 {
		f3 = cF
		goto ag
	}
	al = base.F64_mul(S, float64(0))
	goto m
cT:
	cG = f4
	bI = aC
	goto cJ
ag:
	f4 = f3 << 1
	d2 = d1 - 1
	if aC < d2 {
		cE = f4
		d1 = d2
		goto cS
	}
	goto cT
af:
	if uint64(a3) <= 4503599627370495 {
		goto cU
	}
	cJ = a3
	aD = bI
cV:
	if 0 < aD {
		goto cW
	}
	f6 = int64(uint64(cJ) >> (uint(base.I64_extend_i32_u(1-aD)) % 64))
cX:
	al = base.F64_reinterpret_i64(T&int64(-9223372036854775807-1) | f6)
	goto m
cU:
	cI = a3
	d3 = bI
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = d3 - 1
	f5 = cI << 1
	if uint64(cI) < 2251799813685248 {
		cI = f5
		d3 = d4
		goto cY
	}
	cJ = f5
	aD = d4
	goto cV
cW:
	f6 = cJ - 4503599627370496 | base.I64_extend_i32_u(aD)<<52
	goto cX
be:
	e = 0
	goto c
bj:
	ed = jc + jh
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+204))
	if jv == 0 {
		goto s
	}
	ee = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ee != 0 {
		goto cZ
	}
c0:
	ef = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ef == 0 {
		goto s
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ef)))
	m.StepsLeft = b - 1
	jA = Fn5640(m, l0, jz)
	a = m.M
	b = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if 0 <= jA {
		goto s
	}
c1:
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, jC, o)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, jE, n)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	c = ed
	goto b
bf:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d7
	d8 = aG + aF<<2
	jk = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d7
	aa = aE
	ab = jk
	goto j
bg:
	jm = *(*int32)(unsafe.Add(a, uint32(bK-8)))
	ea = jm
	goto bh
bi:
	aa = 0
	ab = n
	goto j
s:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bL == 0 {
		goto t
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bL)))
	if jG == 0 {
		goto t
	}
	jH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	m.StepsLeft = b - 1
	eg = Fn5582(m, jH, bL)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = eg
	if eg != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
t:
	m.StepsLeft = b - 1
	Fn5573(m, l0, o)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, jL, n)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	c = ed
	goto b
cZ:
	jw = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.StepsLeft = b - 1
	jx = Fn5640(m, l0, jw)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if jx < 0 {
		goto c1
	}
	goto c0
bd:
	cA = 0
	goto y
bb:
	c = 0
	goto b
bc:
	e = 0
	goto c
aX:
	bN = 0
	goto aY
aZ:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aH = 0
	if i == aH {
		aK = aH
		goto u
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if ek != 0 {
		goto c2
	}
	if J == 0 {
		aK = aH
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ad == 0 {
		aK = aH
		goto u
	}
	ae = 0
	j8 = m.G0
	aI = j8 - 16
	m.G0 = aI
	if base.B2i32(ad == ae)|base.B2i32(J == ae) != 0 {
		aJ = ae
		goto v
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if j9 == 0 {
		aJ = ae
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	em = base.I32_rotl(el, int32(15))
	en = el ^ 15104
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if eo != 0 {
		goto c3
	}
	eu = em
	ev = en
c4:
	ew = ev * 9
	bQ = 0
	ex = ew * 9
	ey = 5
	bR = base.I32_rotl(base.I32_rotl(eu+ew, int32(7))*5+ex, int32(7)) * ey
	bS = bR ^ ex + base.I32_rotl(bR, int32(14))
	bT = bS ^ bR + base.I32_rotl(bS, int32(26))
	ez = bT ^ bS + base.I32_rotl(bT, ey)
	m.StepsLeft = b - 1
	ka = Fn5155(m, ad, J, ae, bQ, ez^bT+base.I32_rotl(ez, int32(24)), aI+12)
	a = m.M
	b = m.StepsLeft
	kb = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if kb == bQ {
		aJ = bQ
		goto v
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ka)+16))
	aJ = kc
v:
	m.G0 = aI + 16
	m.StepsLeft = b - 1
	kd = Fn5588(m, aJ)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	aK = kd
u:
	bU = aK
c5:
	if bU == 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	Fn5573(m, l0, bU)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	c = bN
	goto b
c2:
	j5 = *(*int32)(unsafe.Add(a, uint32(i)+96))
	m.StepsLeft = b - 1
	j6 = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, j5, J, 0)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	bU = j6
	goto c5
c3:
	ep = eo
	eq = em
	er = en
	bO = J + 1
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = (er + ep&255) * 9
	es = base.I32_rotl(bP+eq, int32(7)) * 5
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if et != 0 {
		ep = et
		eq = es
		er = bP
		bO = bO + 1
		goto c7
	}
	eu = es
	ev = bP
	goto c4
c6:
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = kf
	m.StepsLeft = b - 1
	Fn5569(m, l0, 5, 9030838, d - -64)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	e = 0
	goto c
c8:
	kq = *(*int32)(unsafe.Add(a, uint32(i)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(kq+aM)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+8))
	y = ks
	goto a3
a1:
	kl = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	m.StepsLeft = b - 1
	km = Fn5077(m, kl, ac)
	a = m.M
	b = m.StepsLeft
	if km != 0 {
		goto c8
	}
	kn = *(*int32)(unsafe.Add(a, uint32(i)+60))
	bV = kn
	goto a2
a4:
	kt = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = kt
	m.StepsLeft = b - 1
	Fn5569(m, l0, 19, 9030351, d+80)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	e = 0
	goto c
a5:
	kv = *(*int32)(unsafe.Add(a, uint32(aN)+96))
	m.StepsLeft = b - 1
	eH = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, kv, K, y)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if eH != 0 {
		b8 = eH
		goto I
	}
	goto a6
a7:
	eO = eN
	eP = eL
	eQ = eM
	bX = K + 1
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = (eQ + eO&255) * 9
	eR = base.I32_rotl(bY+eP, int32(7)) * 5
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if eS != 0 {
		eO = eS
		eP = eR
		eQ = bY
		bX = bX + 1
		goto c9
	}
	eT = eR
	eU = bY
	goto a8
ba:
	mL = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = base.I64_rotl(mL, int64(32))
	m.StepsLeft = b - 1
	Fn5569(m, l0, 5, 9027000, d+96)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	e = 0
	goto c
ah:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if e8 != 0 {
		goto da
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag == 0 {
		goto db
	}
	aU = 0
	if base.B2i32(s == aU)|base.B2i32(ag == aU) != 0 {
		ce = aU
		goto ai
	}
	m.StepsLeft = b - 1
	kT = Fn5077(m, ag, 8614254)
	a = m.M
	b = m.StepsLeft
	if kT != 0 {
		ce = 8730950
		goto ai
	}
	kU = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if kU == 0 {
		goto aj
	}
	fb = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if fb <= 0 {
		goto aj
	}
	aV = 0
	fc = fb
	fd = aU
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = *(*int32)(unsafe.Add(a, uint32(s)+56))
	fe = *(*int32)(unsafe.Add(a, uint32(kV+aV)))
	if fe != 0 {
		goto dd
	}
	cd = fc
de:
	ff = fd + 1
	if ff < cd {
		aV = aV + 4
		fc = cd
		fd = ff
		goto dc
	}
aj:
	kZ = *(*int32)(unsafe.Add(a, uint32(s)+88))
	m.StepsLeft = b - 1
	k0 = Fn5160(m, kZ, ag)
	a = m.M
	b = m.StepsLeft
	ce = k0
ai:
	aW = ce
df:
	if aW == 0 {
		goto dg
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	fg = Fn5586(m, k6, k7, aW)
	a = m.M
	b = m.StepsLeft
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	if fg != 0 {
		cf = fg
		cg = aW
		goto ak
	}
	mM = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+192)) = base.I64_rotl(mM, int64(32))
	m.StepsLeft = b - 1
	Fn5569(m, l0, 9, 9026970, d+192)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	e = 0
	goto c
dh:
	e6 = aT
	cc = kK + cb<<2 - 4
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cc)))
	if kM != 0 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, d+128)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	e = 0
	goto c
aU:
	ca = 0
	cb = b9
	goto aV
aW:
	if aT <= 0 {
		goto ah
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	goto dh
dj:
	e7 = e6 - 1
	if e7 != 0 {
		e6 = e7
		cc = cc - 4
		goto di
	}
	goto ah
al:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	mN = *(*int64)(unsafe.Add(a, uint32(ch)+104))
	*(*int32)(unsafe.Add(a, uint32(ch)+108)) = fj
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(ch)+104)) = lb
	m.StepsLeft = b - 1
	m.T0[fi].(func(*base.Module, int32, int32))(m, l0, fh)
	a = m.M
	b = m.StepsLeft
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(ld)+104)) = mN
	le = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if le != 0 {
		c = ca
		goto b
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if lf == b9+1 {
		c = ca
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = 8534099
	m.StepsLeft = b - 1
	Fn5569(m, l0, 23, 9031526, d+160)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	e = 0
	goto c
da:
	kO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fh = aT
	fi = e8
	fj = kO
	goto al
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cg
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = cf
	la = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fh = la
	fi = cf
	fj = cg
	goto al
db:
	e9 = 0
	kP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	fa = Fn5586(m, s, kP, e9)
	a = m.M
	b = m.StepsLeft
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if fa != 0 {
		cf = fa
		cg = e9
		goto ak
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = kR
	m.StepsLeft = b - 1
	Fn5569(m, l0, 9, 9030620, d+144)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	e = 0
	goto c
dk:
	k1 = *(*int32)(unsafe.Add(a, uint32(s)+56))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1+aV)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+8))
	aW = k3
	goto df
dd:
	kW = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	m.StepsLeft = b - 1
	kX = Fn5077(m, kW, ag)
	a = m.M
	b = m.StepsLeft
	if kX != 0 {
		goto dk
	}
	kY = *(*int32)(unsafe.Add(a, uint32(s)+60))
	cd = kY
	goto de
dg:
	k4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = k4
	m.StepsLeft = b - 1
	Fn5569(m, l0, 19, 9030351, d+176)
	a = m.M
	b = m.StepsLeft
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	e = 0
	goto c
aT:
	cz = 0
	goto A
n:
	lS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lS != 0 {
		goto dl
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fA == -1 {
		c = aj
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fB == 0 {
		c = aj
		goto b
	}
	lT = *(*int32)(unsafe.Add(a, uint32(fB)))
	if lT != 1 {
		goto dm
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a1 <= 0 {
		goto dn
	}
	fC = 1
	fD = a1 - fC
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a1 != fC {
		goto do
	}
	fF = 0
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = fF
	fG = fE + fD<<2
	lW = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
	cr = lW
dq:
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cs != 0 {
		goto dr
	}
ds:
	m.StepsLeft = b - 1
	Fn5573(m, l0, cr)
	a = m.M
	b = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	c = aj
	goto b
e:
	lP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	lQ = Fn5656(m, l0, lP+p*40)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	aj = lQ
	goto n
f:
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(cm+fm)))
	if lC != 17 {
		p = l
		goto e
	}
	fv = cm + ci*40
	lD = *(*int32)(unsafe.Add(a, uint32(fv)))
	if lD != 17 {
		p = l
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	if fw == -1 {
		p = l
		goto e
	}
	aX = cm + fw*40
	lE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if lE != 13 {
		p = l
		goto e
	}
	lF = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	if lF != 0 {
		p = l
		goto e
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if lG != 0 {
		p = l
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	if aY == 0 {
		p = l
		goto e
	}
	fx = 8429110
	if aY == fx {
		goto dt
	}
	if aY == 0 {
		goto du
	}
	cn = aY
	co = fx
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if fy != lH {
		goto dw
	}
	fz = 1
	if fy != 0 {
		cn = cn + fz
		co = co + fz
		goto dv
	}
	aZ = 1
w:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aZ != 0 {
		goto dx
	}
	if cp == -1 {
		aj = 0
		goto n
	}
	p = cp
	goto e
aP:
	lv = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[lv].(func(*base.Module, int32))(m, fs)
	a = m.M
	b = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto aQ
aR:
	lx = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[lx].(func(*base.Module, int32))(m, ft)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto aS
dt:
	aZ = 1
	goto w
du:
	aZ = 0
	goto w
dw:
	aZ = 0
	goto w
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	A = Fn5672(m, l0, lI+cp*40, d+236)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lK != 0 {
		g = 1
		h = A
		goto d
	}
	P = 2
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cq == 0 {
		g = P
		h = A
		goto d
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if lL != 1 {
		g = P
		h = A
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if a0 == 0 {
		g = P
		h = A
		goto d
	}
	lM = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if lM == 0 {
		g = P
		h = A
		goto d
	}
	lN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if lN < 2 {
		g = P
		h = A
		goto d
	}
	m.StepsLeft = b - 1
	Fn5673(m, a0)
	a = m.M
	b = m.StepsLeft
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	g = P
	h = A
	goto d
dl:
	e = 0
	goto c
dm:
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, d+208)
	a = m.M
	b = m.StepsLeft
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	e = 0
	goto c
dn:
	cr = 0
	goto dq
do:
	lV = *(*int32)(unsafe.Add(a, uint32(fE+a1<<2-8)))
	fF = lV
	goto dp
dr:
	fH = 1
	lX = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.StepsLeft = b - 1
	Fn5674(m, l0, cs, fA, fH, lX, fH)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	goto ds
aN:
	R = 0
	goto B
aM:
	m.StepsLeft = b - 1
	mJ = Fn5575(m, l0, ct)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, mb, ct)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cu == 0 {
		goto am
	}
	md = *(*int32)(unsafe.Add(a, uint32(cu)))
	if md == 3 {
		cw = cu
		goto an
	}
	m.StepsLeft = b - 1
	Fn5601(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cv == 0 {
		goto am
	}
	mf = *(*int32)(unsafe.Add(a, uint32(cv)))
	if mf == 3 {
		cw = cv
		goto an
	}
am:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, Q+16)
	a = m.M
	b = m.StepsLeft
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	goto D
aK:
	l8 = *(*int32)(unsafe.Add(a, uint32(fL+a2<<2-8)))
	fM = l8
	goto aL
an:
	mK = *(*float64)(unsafe.Add(a, uint32(cw)+16))
	*(*float64)(unsafe.Add(a, uint32(cw)+16)) = base.F64_sub(mK, mJ)
	goto D
aH:
	mo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.StepsLeft = b - 1
	mp = Fn5656(m, l0, mo+fQ*40)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if mr != 0 {
		goto x
	}
	fR = mp + cA
	goto aI
}
func Fn5670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, gG, X, c6, gH, gI, k, u, p, az, aY, bx, aZ, c7, c8, c9 int32
	var gJ, da, db, gK, R, dc, by, bz, dd, gL, de, a0, gM, df, dg, dh int32
	var a1, di, gN, dj, bA, bB, bC, dk, gO, dl, aA, gP, bD, dm, aB, ag int32
	var dn, do, dp, dq, dr, ds, dt, bE, du, bF, dv, dw, bG, dx, dy, dz int32
	var dA, bH, bI, bJ, bK, dB, dC, bL, dD, dE, dF, Y, bM, dG, gQ, dH int32
	var gR, gS, gT, gU, gV, dI, bN, bO, dJ, gW, ap, gX, gY, gZ, bP, g0 int32
	var g1, v, Z, W, bQ, dK, dL, g2, w, x, G, r, a2, g3, g4, dM int32
	var dN, L, g5, bR, N, g6, dO, dP, g7, bS, g8, bT, dQ, dR, j, i int32
	var y, O, aC, H, g9, dS, dT, a3, q, bU, bV, ha, hb, hc, hd, a4 int32
	var he, d, dU, bW, dV, e, I, f, a5, bX, dW, hf, c, hg, o, S int32
	var aa, hh, hi, bY, bZ, hj, hk, dX, aD, hl, dY, dZ, b0, hm, b1, d0 int32
	var hn, ho, d1, d2, a6, a7, a8, s, a9, ah, ba, bb, hp, d3, aE, hq int32
	var d4, d5, b2, hr, b3, d6, hs, aF, ai, aq, b4, d7, d8, bc, ht, d9 int32
	var ea, b5, eb, b6, P, hu, hv, b7, b8, hw, hx, z, A, hy, hz, bd int32
	var ec, be, ed, ee, ef, J, eg, eh, bf, ei, ej, ek, el, aj, em, en int32
	var eo, ep, eq, er, es, et, eu, b9, ev, ew, hA, hB, hC, hD, hE, hF int32
	var hG, ex, ey, ca, ar, ez, eA, eB, eC, eD, eE, eF, eG, eH, cb, eI int32
	var eJ, hH, hI, hJ, hK, hL, hM, hN, eK, eL, cc, ab, ac, cd, ce, eM int32
	var hO, hP, hQ, hR, cf, cg, hS, hT, eN, ch, ak, T, n, U, ad, hU int32
	var hV, ci, cj, hW, hX, eO, aG, hY, eP, eQ, ck, hZ, cl, eR, h0, h1 int32
	var eS, eT, bg, bh, bi, t, bj, al, bk, bl, h2, eU, aH, h3, eV, eW int32
	var cm, h4, cn, eX, h5, aI, am, as, co, eY, eZ, bm, h6, e0, e1, cp int32
	var e2, cq, Q, h7, h8, cr, cs, h9, ia, B, C, ib, ic, bn, e3, bo int32
	var e4, e5, e6, K, e7, e8, bp, e9, fa, fb, fc, an, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, ct, fm, fn, id, ie, ig, ih, ii, ij, ik, fo int32
	var fp, cu, at, fq, fr, fs, ft, fu, fv, fw, fx, fy, cv, fz, fA, il int32
	var im, in, io, ip, iq, ir, fB, fC, cw, ae, af, cx, cy, fD, is, it int32
	var iu, iv, cz, cA, iw, ix, fE, cB, ao, V, aJ, fF, iy, iz, iA, fG int32
	var iB, iC, iD, iE, iF, iG, iH, iI, iJ, fH, fI, iK, iL, iM, iN, iO int32
	var fJ, iP, iQ, iR, iS, iT, iU, iV, fK, iW, iX, iY, iZ, i0, fL, i1 int32
	var i2, i3, i4, i5, i6, cC, cD, cE, fM, i7, fN, aK, fO, i8, i9, ja int32
	var jb, jc, cF, fP, jd, je, jf, jg, jh, fQ, cG, cH, cI, fR, ji, fS int32
	var aL, fT, jj, jk, jl, jm, jn, fU, jo, jp, jq, jr, js, jt, ju, fV int32
	var jv, jw, jx, jy, jz, fW, cJ, cK, cL, fX, jA, fY, aM, fZ, jB, jC int32
	var jD, jE, jF, cM, cN, cO, cP, f0, jG, f1, aN, bq, jH, f2, jI, jJ int32
	var br, f3, cQ, cR, f4, jK, f5, aO, f6, jL, jM, jN, cS, cT, cU, f7 int32
	var jO, f8, aP, cV, f9, jP, jQ, jR, jS, jT, cW, cX, cY, ga, jU, gb int32
	var aQ, gc, jV, jW, jX, jY, jZ, j0, j1, j2, cZ, c0, c1, gd, j3, ge int32
	var aR, gf, j4, j5, j6, j7, j8, j9, ka, kb, kc, g, h, gg, kd, ke int32
	var gh, kf, kg, kh, ki, gi, kj, kk, bs, bt, kl, gj, c2, gk, km, kn int32
	var ko, gl, kp, kq, gm, c3, c4, aS, aT, aU, kr, l, D, E, ks, gn int32
	var gp, gq, kt, ku, kv, bu, kw, kx, au, gr, gs, gt, gu, c5, gv, aV int32
	var ky, av, kz, gw, kA, gx, kB, kC, gy, kD, kE, kF, kG, kH, aw, gz int32
	var kI, gA, kJ, kK, kL, kM, gB, aW, ax, gC, kN, kO, gD, kP, bv, gE int32
	var kQ, kR, kS, bw, kT, gF, kU, kV, ay int32
	var aX float64
	F = 0
	gG = m.G0
	X = gG - 48
	m.G0 = X
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c6 != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(X))) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, X)
	a = m.M
	b = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	ay = F
u:
	m.G0 = X + 48
	m.StepsLeft = b
	return ay
at:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < aZ {
		goto au
	}
	R = F
av:
	if p == 0 {
		v = F
		goto N
	}
	if k != 0 {
		goto aw
	}
ax:
	m.StepsLeft = b - 1
	Fn5574(m, k, R)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+32)) = p
	m.StepsLeft = b - 1
	Fn5569(m, l0, 19, 9030351, X+32)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	ay = 0
	goto u
ar:
	gH = *(*int32)(unsafe.Add(a, uint32(c6)))
	if gH == 1 {
		goto at
	}
	goto as
a:
	m.StepsLeft = b
	return 0
au:
	c7 = 1
	c8 = aZ - c7
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != c7 {
		goto ay
	}
	da = 0
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = da
	db = c9 + c8<<2
	gK = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	R = gK
	goto av
ay:
	gJ = *(*int32)(unsafe.Add(a, uint32(c9+aZ<<2-8)))
	da = gJ
	goto az
N:
	Z = 0
	W = 2917
	switch bx - 1 {
	case 0:
		w = l3
		x = Z
		G = 2918
		r = W
		goto e
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8:
		goto aH
	case 9:
		goto aI
	case 10:
		goto aJ
	case 11:
		goto aK
	case 12:
		goto aL
	default:
	}
	m.StepsLeft = b - 1
	Fn5574(m, k, R)
	a = m.M
	b = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	ay = 0
	goto u
aw:
	dc = 8614254
	if p == dc {
		goto aM
	}
	if p == 0 {
		goto aN
	}
	by = p
	bz = dc
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if dd != gL {
		goto aP
	}
	de = 1
	if dd != 0 {
		by = by + de
		bz = bz + de
		goto aO
	}
	a0 = 1
O:
	if a0 != 0 {
		v = 8730950
		goto N
	}
	gM = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if gM == 0 {
		goto ab
	}
	df = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if df <= 0 {
		goto ab
	}
	dg = 0
	dh = df
	a1 = dg
	di = dg
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dj = *(*int32)(unsafe.Add(a, uint32(gN+a1)))
	if dj != 0 {
		goto aR
	}
	bD = dh
aS:
	dm = di + 1
	if dm < bD {
		dh = bD
		a1 = a1 + 4
		di = dm
		goto aQ
	}
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+88))
	ag = 0
	if base.B2i32(aB == ag)|base.B2i32(p == ag) != 0 {
		ap = ag
		goto v
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if dn == 0 {
		ap = ag
		goto v
	}
	do = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	dp = base.I32_rotl(do, int32(15))
	dq = do ^ 15104
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dr != 0 {
		goto aT
	}
	bG = dq
	dx = dp
aU:
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	dz = bG * 81
	dA = 7
	bH = 5
	bI = base.I32_rotl(dz+base.I32_rotl(dx+bG*9, dA)*bH, dA) * bH
	bJ = bI ^ dz + base.I32_rotl(bI, int32(14))
	bK = bJ ^ bI + base.I32_rotl(bJ, int32(26))
	dB = bK ^ bJ + base.I32_rotl(bK, bH)
	dC = dB ^ bK + base.I32_rotl(dB, int32(24))
	bL = dn - 1
	dD = dC & bL
	dE = dy + dD*20
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF == 0 {
		ap = ag
		goto v
	}
	Y = dE
	bM = 0
	dG = dF
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dG != dC|-2147483648 {
		goto P
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if base.B2i32(gQ == 0)|base.B2i32(dH != p) != 0 {
		goto ac
	}
	gR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if gR != 0 {
		goto ac
	}
	gS = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if gS == 0 {
		goto ad
	}
ac:
	m.StepsLeft = b - 1
	gT = Fn23706(m, dH, p)
	a = m.M
	b = m.StepsLeft
	if gT != 0 {
		goto P
	}
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if gU != 0 {
		goto P
	}
	gV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if gV == 0 {
		goto ad
	}
P:
	dI = bM + (dD + 1)
	if dI&bL != 0 {
		goto aW
	}
	bN = dy
aX:
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO == 0 {
		ap = ag
		goto v
	}
	dJ = bM + 1
	if uint32(dJ) <= uint32((dI-bO)&bL) {
		Y = bN
		bM = dJ
		dG = bO
		goto aV
	}
	ap = ag
v:
	bP = ap
aY:
	if bP != 0 {
		v = bP
		goto N
	}
	goto ax
aM:
	a0 = 1
	goto O
aN:
	a0 = 0
	goto O
aP:
	a0 = 0
	goto O
aZ:
	gX = *(*int32)(unsafe.Add(a, uint32(k)+56))
	gY = *(*int32)(unsafe.Add(a, uint32(gX+a1)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	bP = gZ
	goto aY
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if bA == p {
		goto a0
	}
	if bA == 0 {
		goto a1
	}
	if p == 0 {
		goto a2
	}
	bB = bA
	bC = p
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dk != gO {
		goto a4
	}
	dl = 1
	if dk != 0 {
		bB = bB + dl
		bC = bC + dl
		goto a3
	}
	aA = 1
A:
	if aA != 0 {
		goto aZ
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)+60))
	bD = gP
	goto aS
a0:
	aA = 1
	goto A
a1:
	aA = 0
	goto A
a2:
	aA = 0
	goto A
a4:
	aA = 0
	goto A
aT:
	ds = dr
	dt = dq
	bE = p + 1
	du = dp
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = (dt + ds&255) * 9
	dv = base.I32_rotl(bF+du, int32(7)) * 5
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if dw != 0 {
		ds = dw
		dt = bF
		bE = bE + 1
		du = dv
		goto a5
	}
	bG = bF
	dx = dv
	goto aU
a6:
	gW = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	ap = gW
	goto v
ad:
	goto a6
aW:
	bN = Y + 20
	goto aX
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if a2 != 0 {
		goto a7
	}
a8:
	m.StepsLeft = b - 1
	Fn5573(m, l0, R)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	ay = 0
	goto u
aA:
	w = l3
	x = Z
	G = 2932
	r = W
	goto e
aL:
	w = 0
	x = Z
	G = 2931
	r = 2919
	goto e
aK:
	w = l3
	x = Z
	G = 2930
	r = W
	goto e
aJ:
	w = l3
	x = Z
	G = 2929
	r = W
	goto e
aI:
	w = l3
	x = Z
	G = 2928
	r = W
	goto e
aH:
	w = 0
	x = Z
	G = 2927
	r = 2919
	goto e
aG:
	w = 0
	x = l2
	G = 2926
	r = W
	goto e
aF:
	w = 0
	x = l2
	G = 2925
	r = W
	goto e
aE:
	w = 0
	x = l2
	G = 2924
	r = W
	goto e
aD:
	w = 0
	x = l2
	G = 2923
	r = W
	goto e
aC:
	if az != 0 {
		goto a9
	}
	bQ = 2922
ba:
	if aY != 3 {
		goto bb
	}
	dK = bQ
bc:
	if aY == 5 {
		goto bd
	}
	dL = dK
be:
	w = 0
	x = l2
	G = dL
	r = 2919
	goto e
aB:
	w = 0
	x = Z
	G = 2920
	r = 2919
	goto e
a9:
	bQ = 2921
	goto ba
bb:
	dK = 2921
	goto bc
bd:
	dL = bQ
	goto be
bf:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dM == -1 {
		goto bg
	}
	L = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g5)+8))
	N = bR + dM*40
	g6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(L) < uint32(g6-15) {
		j = L
		i = F
		y = N
		O = L
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if dO == -1 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	dP = bR + dO*40
	g7 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if g7 != 11 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(dP)+24))
	if bS == 0 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if g8 != 3 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	aX = *(*float64)(unsafe.Add(a, uint32(bS)+16))
	if base.F64_gt(aX, float64(-2.147483648e+09)) == 0 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	if base.F64_lt(aX, float64(2.147483647e+09)) == 0 {
		j = L
		i = F
		y = N
		O = 1
		goto h
	}
	bT = base.I32_trunc_sat_f64_s(aX)
	if base.F64_ne(base.F64_trunc(aX), aX) != 0 {
		j = L
		i = bT
		y = N
		O = 1
		goto h
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if dQ == -1 {
		goto bh
	}
	j = L
	i = bT
	y = bR + dQ*40
	O = 0
h:
	aC = 0
	H = base.B2i32(y == aC) & base.B2i32(l4 != aC)
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dS = 3
	dT = bx - dS
	a3 = aC
	q = aC
	bU = aC
	bV = F
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ha != 0 {
		l = a3
		D = q
		E = bU
		goto g
	}
	hb = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(hb+bV<<2)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = hc
	if a3 == 0 {
		goto bj
	}
	d = a3
bk:
	dU = bV + 1
	bW = 0
	dV = bW
	e = bW
	I = bU
	f = bW
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(a5)+204))
	if bX != 0 {
		goto bm
	}
bn:
	m.StepsLeft = b - 1
	c = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, dV)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if c == 0 {
		goto w
	}
	if x == 0 {
		goto Q
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if o == 0 {
		goto Q
	}
	if c == o {
		goto w
	}
	if I&255 != 0 {
		goto Q
	}
	S = 0
	if o == S {
		goto bo
	}
	if c == 0 {
		goto bp
	}
	if o == c {
		goto bq
	}
	aa = 1
	hh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	switch hh - aa {
	case 0:
		goto br
	case 1:
		goto bs
	case 2, 3, 6, 7:
		goto bt
	default:
		s = o
		a9 = S
		ah = S
		ba = aa
	case 17:
		ak = aa
		goto k
	}
R:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 18 < uint32(bb) {
		aF = S
		goto x
	}
	if int32(1)<<(uint(bb)%32)&408 == 0 {
		goto bu
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d3 != 0 {
		goto bv
	}
	d5 = c
bw:
	b2 = *(*int32)(unsafe.Add(a, uint32(d5)+20))
	if b2 == 0 {
		aF = c
		goto x
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if hr != 1 {
		aF = c
		goto x
	}
	b3 = b2
	d6 = 2
bx:
	hs = *(*int32)(unsafe.Add(a, uint32(b3)+40))
	if 0 <= hs {
		aF = c
		goto x
	}
	ai = b3
	aq = d6
	b4 = c
ae:
	if ai == s {
		goto by
	}
	if base.B2i32(aq != 3)|base.B2i32(uint32(ah) < 2) != 0 {
		goto af
	}
	ea = s
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ea)+20))
	if b5 == 0 {
		goto af
	}
	if b5 != ai {
		ea = b5
		goto bz
	}
q:
	T = 1
i:
	if 0 <= T {
		goto w
	}
Q:
	if w == 0 {
		goto S
	}
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	if n == 0 {
		goto S
	}
	if c == n {
		goto w
	}
	if I&255 != 0 {
		goto S
	}
	U = 0
	if c == U {
		goto bA
	}
	if n == 0 {
		goto bB
	}
	if c == n {
		goto bC
	}
	ad = 1
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch hU - ad {
	case 0:
		goto bD
	case 1:
		goto bE
	case 2, 3, 6, 7:
		goto bF
	default:
		t = c
		bj = U
		al = U
		bk = ad
	case 17:
		ao = ad
		goto l
	}
T:
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 18 < uint32(bl) {
		aI = U
		goto y
	}
	if int32(1)<<(uint(bl)%32)&408 == 0 {
		goto bG
	}
	eU = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if eU != 0 {
		goto bH
	}
	eW = n
bI:
	cm = *(*int32)(unsafe.Add(a, uint32(eW)+20))
	if cm == 0 {
		aI = n
		goto y
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if h4 != 1 {
		aI = n
		goto y
	}
	cn = cm
	eX = 2
bJ:
	h5 = *(*int32)(unsafe.Add(a, uint32(cn)+40))
	if 0 <= h5 {
		aI = n
		goto y
	}
	am = cn
	as = eX
	co = n
ag:
	if am == t {
		goto bK
	}
	if base.B2i32(as != 3)|base.B2i32(uint32(al) < 2) != 0 {
		goto ah
	}
	e1 = t
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	if cp == 0 {
		goto ah
	}
	if cp != am {
		e1 = cp
		goto bL
	}
r:
	V = 1
j:
	if 0 <= V {
		goto w
	}
S:
	switch aY {
	case 0:
		goto bM
	case 1:
		goto bN
	case 2:
		goto bO
	case 3:
		goto bP
	default:
		g = e
		h = f
	case 5:
		goto bQ
	}
b:
	gg = I + 1
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kd == 0 {
		dV = c
		e = g
		I = gg
		f = h
		goto bl
	}
	l = d
	D = q
	E = gg
g:
	ks = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if ks == 0 {
		goto ai
	}
	gn = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if gn == 0 {
		goto ai
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(gp)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(gp)+28)) = gn
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = gq
ai:
	m.StepsLeft = b - 1
	Fn5574(m, k, R)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if D != 0 {
		au = D
		goto U
	}
	if l != 0 {
		goto bR
	}
bS:
	kv = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bu = m.T0[kv].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if bu != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	au = 0
U:
	gr = 0
	if base.B2i32(l == gr)|base.B2i32(l == au) == gr {
		goto bU
	}
bV:
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if gB == 0 {
		goto V
	}
	aW = *(*int32)(unsafe.Add(a, uint32(gB)+200))
	if aW == 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if ax == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = au
	gC = 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gC
	kN = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = kN
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = 0
	kO = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	*(*int32)(unsafe.Add(a, uint32(aW)+16)) = kO - gC
	bw = ax
W:
	m.StepsLeft = b - 1
	Fn5573(m, l0, bw)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g9
	gF = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if gF == 0 {
		ay = E
		goto u
	}
	kU = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kU].(func(*base.Module, int32))(m, gF)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
	ay = E
	goto u
a7:
	g3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 0 < g3 {
		goto bf
	}
	goto a8
bg:
	dN = 1
	j = dN
	i = F
	y = F
	O = dN
	goto h
bh:
	dR = 0
	j = dR
	i = bT
	y = dR
	O = 1
	goto h
B:
	kr = *(*int32)(unsafe.Add(a, uint32(a2)))
	if dU < kr {
		a3 = aS
		q = aT
		bU = aU
		bV = dU
		goto bi
	}
	l = aS
	D = aT
	E = aU
	goto g
c:
	if q == 0 {
		goto bW
	}
	m.StepsLeft = b - 1
	gl = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, d)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	if gl == 0 {
		goto bX
	}
	gm = gl
bY:
	c3 = gm
	c4 = d
bZ:
	if l4 == 0 {
		goto b0
	}
	l = c4
	D = c3
	E = I + 1
	goto g
d:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto c
f:
	c2 = I + 1
	if q == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	gk = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, d)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	if gk != 0 {
		l = d
		D = gk
		E = c2
		goto g
	}
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	l = d
	D = 0
	E = c2
	goto g
b2:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	gj = 0
	l = gj
	D = q
	E = gj
	goto g
bj:
	hd = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	a4 = m.T0[hd].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if a4 == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(a4))) = 0
	d = a4
	goto bk
bM:
	l = d
	D = q
	E = aY
	goto g
b3:
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ke != 0 {
		l = d
		D = q
		E = I
		goto g
	}
	if y == 0 {
		goto aj
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)))
	if gh <= 0 {
		aS = d
		aT = q
		aU = I
		goto B
	}
	if O == 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn5679(m, l0, y, d, 1, gh, f)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
b5:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if kh == 0 {
		goto aj
	}
	l = d
	D = q
	E = 0
	goto g
bm:
	dW = *(*int32)(unsafe.Add(a, uint32(a5)+208))
	if !(uint32(bX-1) < uint32(dW)) {
		*(*int32)(unsafe.Add(a, uint32(a5)+208)) = dW + 1
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+208)) = bX
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 8777014
	m.StepsLeft = b - 1
	Fn5569(m, l0, 25, 9031526, X+16)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	l = d
	D = q
	E = I
	goto g
w:
	goto b3
bo:
	T = -2
	goto i
bp:
	T = -2
	goto i
bq:
	T = 0
	goto i
m:
	T = -1
	goto i
k:
	T = ak
	goto i
n:
	hy = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if hy == A {
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if hz == A {
		goto m
	}
	bd = 0
	ec = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ec != 0 {
		goto b6
	}
	J = bd
	eg = z
b7:
	eh = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if eh != 0 {
		goto b8
	}
	el = A
	aj = bd
b9:
	if el != eg {
		goto ca
	}
	if aj <= J {
		ca = A
		ar = aj
		goto ak
	}
	em = (aj - J) & 7
	if em == 0 {
		goto cb
	}
	en = aj
	eo = A
	ep = em
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = 1
	er = en - eq
	es = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	et = ep - eq
	if et != 0 {
		en = er
		eo = es
		ep = et
		goto cc
	}
	eu = er
	b9 = es
cd:
	if 4294967288 < uint32(J-aj) {
		ca = b9
		ar = J
		goto ak
	}
	ev = eu
	ew = b9
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ew)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+20))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(hG)+20))
	ey = ev - 8
	if J < ey {
		ev = ey
		ew = ex
		goto ce
	}
	ca = ex
	ar = J
ak:
	if J <= ar {
		cc = z
		goto al
	}
	ez = (J - ar) & 7
	if ez == 0 {
		goto cf
	}
	eA = J
	eB = z
	eC = ez
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 1
	eE = eA - eD
	eF = *(*int32)(unsafe.Add(a, uint32(eB)+20))
	eG = eC - eD
	if eG != 0 {
		eA = eE
		eB = eF
		eC = eG
		goto cg
	}
	eH = eE
	cb = eF
ch:
	if 4294967288 < uint32(ar-J) {
		cc = cb
		goto al
	}
	eI = eH
	eJ = cb
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hH = *(*int32)(unsafe.Add(a, uint32(eJ)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+20))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+20))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+20))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+20))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+20))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+20))
	eK = *(*int32)(unsafe.Add(a, uint32(hN)+20))
	eL = eI - 8
	if ar < eL {
		eI = eL
		eJ = eK
		goto ci
	}
	cc = eK
al:
	ab = cc
	ac = ca
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if cd == ce {
		goto ck
	}
	if cd == 0 {
		goto cl
	}
	if ce != 0 {
		ab = ce
		ac = cd
		goto cj
	}
	T = -2
	goto i
X:
	z = c
	A = o
	goto n
C:
	s = a6
	a9 = o
	ah = a7
	ba = a8
	goto R
am:
	a6 = d1
	a7 = d2
	a8 = 0
	goto C
bs:
	ho = *(*int32)(unsafe.Add(a, uint32(o)+20))
	d1 = ho
	d2 = 1
	goto am
bt:
	dX = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if dX != 0 {
		goto cm
	}
	dZ = o
cn:
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+20))
	if b0 == 0 {
		goto co
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if hm != 1 {
		goto cp
	}
	b1 = b0
	d0 = 2
cq:
	hn = *(*int32)(unsafe.Add(a, uint32(b1)+40))
	if hn < 0 {
		d1 = b1
		d2 = d0
		goto am
	}
	a6 = o
	a7 = 0
	a8 = aa
	goto C
br:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if hi != 1 {
		s = o
		a9 = S
		ah = S
		ba = aa
		goto R
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if 0 <= bY {
		goto X
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= bZ {
		goto X
	}
	hj = *(*int32)(unsafe.Add(a, uint32(o)+32))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hj != hk {
		goto X
	}
	if bZ < bY {
		goto q
	}
	if !(bZ <= bY) {
		goto m
	}
	s = o
	a9 = 0
	ah = S
	ba = aa
	goto R
cm:
	aD = dX
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if hl == 1 {
		b1 = aD
		d0 = 3
		goto cq
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	if dY != 0 {
		aD = dY
		goto cr
	}
	dZ = aD
	goto cn
co:
	a6 = o
	a7 = S
	a8 = aa
	goto C
cp:
	a6 = o
	a7 = S
	a8 = aa
	goto C
Y:
	hu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if hu != 1 {
		z = P
		A = s
		goto n
	}
	hv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if hv != 1 {
		z = P
		A = s
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if 0 <= b7 {
		z = P
		A = s
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+40))
	if 0 <= b8 {
		z = P
		A = s
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(s)+32))
	hx = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if hw != hx {
		z = P
		A = s
		goto n
	}
	if b8 < b7 {
		goto q
	}
	if b8 <= b7 {
		z = P
		A = s
		goto n
	}
	goto m
x:
	if ba != 0 {
		P = c
		goto Y
	}
	ai = c
	aq = 0
	b4 = aF
	goto ae
bu:
	if bb == 2 {
		hp = *(*int32)(unsafe.Add(a, uint32(c)+20))
		ai = hp
		aq = 1
		b4 = c
		goto ae
	}
	if bb != 18 {
		aF = S
		goto x
	}
	goto q
bv:
	aE = d3
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if hq == 1 {
		b3 = aE
		d6 = 3
		goto bx
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if d4 != 0 {
		aE = d4
		goto cs
	}
	d5 = aE
	goto bw
by:
	if aq == ah {
		goto ct
	}
	if ah < aq {
		goto cu
	}
	d9 = -1
cv:
	T = d9
	goto i
ct:
	d7 = b4
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = -1
	bc = *(*int32)(unsafe.Add(a, uint32(d7)+28))
	if bc == 0 {
		ak = d8
		goto k
	}
	if bc == a9 {
		goto q
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if ht != 1 {
		d7 = bc
		goto cw
	}
	ak = d8
	goto k
cu:
	d9 = 1
	goto cv
af:
	if base.B2i32(ah != 3)|base.B2i32(aq < 2) != 0 {
		P = ai
		goto Y
	}
	eb = ai
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	if b6 == 0 {
		P = ai
		goto Y
	}
	if b6 != s {
		eb = b6
		goto cx
	}
	ak = -1
	goto k
b6:
	be = ec
	ed = bd
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == A {
		ak = 1
		goto k
	}
	ee = ed + 1
	ef = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if ef != 0 {
		be = ef
		ed = ee
		goto cy
	}
	J = ee
	eg = be
	goto b7
b8:
	bf = eh
	ei = bd
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == bf {
		goto m
	}
	ej = ei + 1
	ek = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if ek != 0 {
		bf = ek
		ei = ej
		goto cz
	}
	el = bf
	aj = ej
	goto b9
ca:
	T = -2
	goto i
cb:
	eu = aj
	b9 = A
	goto cd
cf:
	eH = J
	cb = z
	goto ch
ck:
	eM = 1
	hO = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if ac == hO {
		ak = eM
		goto k
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if hP == ac {
		goto m
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if hQ != 1 {
		goto s
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if hR != 1 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if 0 <= cf {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+40))
	if 0 <= cg {
		goto s
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if hS != hT {
		goto s
	}
	if cg < cf {
		goto q
	}
	if cg <= cf {
		goto s
	}
	goto m
cl:
	T = -2
	goto i
s:
	eN = ac
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(eN)+24))
	if ch == 0 {
		goto m
	}
	if ab != ch {
		eN = ch
		goto cA
	}
	ak = eM
	goto k
bA:
	V = -2
	goto j
bB:
	V = -2
	goto j
bC:
	V = 0
	goto j
o:
	V = -1
	goto j
l:
	V = ao
	goto j
p:
	ib = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if ib == C {
		goto r
	}
	ic = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if ic == C {
		goto o
	}
	bn = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if e3 != 0 {
		goto cB
	}
	K = bn
	e7 = B
cC:
	e8 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if e8 != 0 {
		goto cD
	}
	fc = C
	an = bn
cE:
	if fc != e7 {
		goto cF
	}
	if an <= K {
		cu = C
		at = an
		goto an
	}
	fd = (an - K) & 7
	if fd == 0 {
		goto cG
	}
	fe = an
	ff = C
	fg = fd
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = 1
	fi = fe - fh
	fj = *(*int32)(unsafe.Add(a, uint32(ff)+20))
	fk = fg - fh
	if fk != 0 {
		fe = fi
		ff = fj
		fg = fk
		goto cH
	}
	fl = fi
	ct = fj
cI:
	if 4294967288 < uint32(K-an) {
		cu = ct
		at = K
		goto an
	}
	fm = fl
	fn = ct
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = *(*int32)(unsafe.Add(a, uint32(fn)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+20))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+20))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+20))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	fo = *(*int32)(unsafe.Add(a, uint32(ik)+20))
	fp = fm - 8
	if K < fp {
		fm = fp
		fn = fo
		goto cJ
	}
	cu = fo
	at = K
an:
	if K <= at {
		cw = B
		goto ao
	}
	fq = (K - at) & 7
	if fq == 0 {
		goto cK
	}
	fr = K
	fs = B
	ft = fq
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = 1
	fv = fr - fu
	fw = *(*int32)(unsafe.Add(a, uint32(fs)+20))
	fx = ft - fu
	if fx != 0 {
		fr = fv
		fs = fw
		ft = fx
		goto cL
	}
	fy = fv
	cv = fw
cM:
	if 4294967288 < uint32(at-K) {
		cw = cv
		goto ao
	}
	fz = fy
	fA = cv
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = *(*int32)(unsafe.Add(a, uint32(fA)+20))
	im = *(*int32)(unsafe.Add(a, uint32(il)+20))
	in = *(*int32)(unsafe.Add(a, uint32(im)+20))
	io = *(*int32)(unsafe.Add(a, uint32(in)+20))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+20))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+20))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(ir)+20))
	fC = fz - 8
	if at < fC {
		fz = fC
		fA = fB
		goto cN
	}
	cw = fB
ao:
	ae = cw
	af = cu
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(af)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if cx == cy {
		goto cP
	}
	if cx == 0 {
		goto cQ
	}
	if cy != 0 {
		ae = cy
		af = cx
		goto cO
	}
	V = -2
	goto j
Z:
	B = n
	C = c
	goto p
D:
	t = bg
	bj = c
	al = bh
	bk = bi
	goto T
ap:
	bg = eS
	bh = eT
	bi = 0
	goto D
bE:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eS = h1
	eT = 1
	goto ap
bF:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if eO != 0 {
		goto cR
	}
	eQ = c
cS:
	ck = *(*int32)(unsafe.Add(a, uint32(eQ)+20))
	if ck == 0 {
		goto cT
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if hZ != 1 {
		goto cU
	}
	cl = ck
	eR = 2
cV:
	h0 = *(*int32)(unsafe.Add(a, uint32(cl)+40))
	if h0 < 0 {
		eS = cl
		eT = eR
		goto ap
	}
	bg = c
	bh = 0
	bi = ad
	goto D
bD:
	hV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if hV != 1 {
		t = c
		bj = U
		al = U
		bk = ad
		goto T
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= ci {
		goto Z
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 0 <= cj {
		goto Z
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if hW != hX {
		goto Z
	}
	if cj < ci {
		goto r
	}
	if !(cj <= ci) {
		goto o
	}
	t = c
	bj = 0
	al = U
	bk = ad
	goto T
cR:
	aG = eO
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if hY == 1 {
		cl = aG
		eR = 3
		goto cV
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	if eP != 0 {
		aG = eP
		goto cW
	}
	eQ = aG
	goto cS
cT:
	bg = c
	bh = U
	bi = ad
	goto D
cU:
	bg = c
	bh = U
	bi = ad
	goto D
aa:
	h7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if h7 != 1 {
		B = Q
		C = t
		goto p
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if h8 != 1 {
		B = Q
		C = t
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if 0 <= cr {
		B = Q
		C = t
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	if 0 <= cs {
		B = Q
		C = t
		goto p
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	ia = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if h9 != ia {
		B = Q
		C = t
		goto p
	}
	if cs < cr {
		goto r
	}
	if cs <= cr {
		B = Q
		C = t
		goto p
	}
	goto o
y:
	if bk != 0 {
		Q = n
		goto aa
	}
	am = n
	as = 0
	co = aI
	goto ag
bG:
	if bl == 2 {
		h2 = *(*int32)(unsafe.Add(a, uint32(n)+20))
		am = h2
		as = 1
		co = n
		goto ag
	}
	if bl != 18 {
		aI = U
		goto y
	}
	goto r
bH:
	aH = eU
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if h3 == 1 {
		cn = aH
		eX = 3
		goto bJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	if eV != 0 {
		aH = eV
		goto cX
	}
	eW = aH
	goto bI
bK:
	if as == al {
		goto cY
	}
	if al < as {
		goto cZ
	}
	e0 = -1
c0:
	V = e0
	goto j
cY:
	eY = co
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = -1
	bm = *(*int32)(unsafe.Add(a, uint32(eY)+28))
	if bm == 0 {
		ao = eZ
		goto l
	}
	if bm == bj {
		goto r
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if h6 != 1 {
		eY = bm
		goto c1
	}
	ao = eZ
	goto l
cZ:
	e0 = 1
	goto c0
ah:
	if base.B2i32(al != 3)|base.B2i32(as < 2) != 0 {
		Q = am
		goto aa
	}
	e2 = am
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	if cq == 0 {
		Q = am
		goto aa
	}
	if cq != t {
		e2 = cq
		goto c2
	}
	ao = -1
	goto l
cB:
	bo = e3
	e4 = bn
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bo == C {
		ao = 1
		goto l
	}
	e5 = e4 + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if e6 != 0 {
		bo = e6
		e4 = e5
		goto c3
	}
	K = e5
	e7 = bo
	goto cC
cD:
	bp = e8
	e9 = bn
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == bp {
		goto o
	}
	fa = e9 + 1
	fb = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if fb != 0 {
		bp = fb
		e9 = fa
		goto c4
	}
	fc = bp
	an = fa
	goto cE
cF:
	V = -2
	goto j
cG:
	fl = an
	ct = C
	goto cI
cK:
	fy = K
	cv = B
	goto cM
cP:
	fD = 1
	is = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	if af == is {
		ao = fD
		goto l
	}
	it = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if it == af {
		goto o
	}
	iu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if iu != 1 {
		goto t
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if iv != 1 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)+40))
	if 0 <= cz {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if 0 <= cA {
		goto t
	}
	iw = *(*int32)(unsafe.Add(a, uint32(af)+32))
	ix = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	if iw != ix {
		goto t
	}
	if cA < cz {
		goto r
	}
	if cA <= cz {
		goto t
	}
	goto o
cQ:
	V = -2
	goto j
t:
	fE = af
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(fE)+24))
	if cB == 0 {
		goto o
	}
	if ae != cB {
		fE = cB
		goto c5
	}
	ao = fD
	goto l
z:
	if H != 0 {
		goto f
	}
	g = e
	h = 1
	goto b
bQ:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch dT {
	case 0:
		goto c6
	default:
	case 6:
		goto c7
	}
	if cM != 1 {
		g = e
		h = f
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == cS {
		goto c8
	}
	if u == 0 {
		goto c9
	}
	if cS == 0 {
		goto da
	}
	cT = u
	cU = cS
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if f7 != jO {
		goto dc
	}
	f8 = 1
	if f7 != 0 {
		cT = cT + f8
		cU = cU + f8
		goto db
	}
	aP = 1
E:
	if aP == 0 {
		g = e
		h = f
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p == 0 {
		goto dd
	}
	if cV == 0 {
		g = e
		h = f
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if v == cW {
		goto de
	}
	if v == 0 {
		goto df
	}
	if cW == 0 {
		goto dg
	}
	cX = v
	cY = cW
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if ga != jU {
		goto di
	}
	gb = 1
	if ga != 0 {
		cX = cX + gb
		cY = cY + gb
		goto dh
	}
	aQ = 1
F:
	if aQ == 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto dj
	}
	m.StepsLeft = b - 1
	jX = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	if jX < 0 {
		goto dk
	}
dl:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
bP:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch dT {
	case 0:
		goto dm
	default:
	case 6:
		goto dn
	}
	if cF != 1 {
		g = e
		h = f
		goto b
	}
	if p == 0 {
		goto do
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fW == 0 {
		g = e
		h = f
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	if v == cJ {
		goto dp
	}
	if v == 0 {
		goto dq
	}
	if cJ == 0 {
		goto dr
	}
	cK = v
	cL = cJ
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if fX != jA {
		goto dt
	}
	fY = 1
	if fX != 0 {
		cK = cK + fY
		cL = cL + fY
		goto ds
	}
	aM = 1
G:
	if aM == 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto du
	}
	m.StepsLeft = b - 1
	jD = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if jD < 0 {
		goto dv
	}
dw:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
bO:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i6 != 7 {
		g = e
		h = f
		goto b
	}
	if u != 0 {
		goto dx
	}
dy:
	if j == 0 {
		goto dz
	}
	m.StepsLeft = b - 1
	ja = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	if ja < 0 {
		goto dA
	}
dB:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
bN:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az == 0 {
		goto dC
	}
	if aJ == az {
		goto dD
	}
	if base.B2i32(az != dS)|base.B2i32(aJ != 4) != 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto dE
	}
	m.StepsLeft = b - 1
	i3 = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 < 0 {
		goto dF
	}
dG:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
dC:
	if 18 < uint32(aJ) {
		g = e
		h = f
		goto b
	}
	if int32(1)<<(uint(aJ)%32)&9118 == 0 {
		goto dH
	}
	if j == 0 {
		goto dI
	}
	m.StepsLeft = b - 1
	iD = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if iD < 0 {
		goto dJ
	}
dK:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
dL:
	if j == 0 {
		goto dM
	}
	m.StepsLeft = b - 1
	iM = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	if iM < 0 {
		goto dN
	}
dO:
	goto z
dP:
	iG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	iH = Fn5580(m, d, iG, c)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	if iH < 0 {
		goto dQ
	}
dR:
	goto z
dH:
	if aJ != 18 {
		g = e
		h = f
		goto b
	}
	if bx != 9 {
		goto dL
	}
	if j != 0 {
		goto dP
	}
	fF = e + 1
	if fF != i {
		g = fF
		h = f
		goto b
	}
	iy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	iz = Fn5580(m, d, iy, c)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz < 0 {
		goto d
	}
	goto c
dI:
	fG = e + 1
	if fG != i {
		g = fG
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	iB = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	if iB < 0 {
		goto d
	}
	goto c
dJ:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto dK
dQ:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto dR
dM:
	fH = 1
	fI = e + fH
	if fI != i {
		g = fI
		h = fH
		goto b
	}
	m.StepsLeft = b - 1
	iK = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if iK < 0 {
		goto d
	}
	goto c
dN:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	goto dO
dD:
	if az == 18 {
		goto dS
	}
	if j == 0 {
		goto dT
	}
	m.StepsLeft = b - 1
	iY = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if iY < 0 {
		goto dU
	}
dV:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
dS:
	if j == 0 {
		goto dW
	}
	iS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	iT = Fn5580(m, d, iS, c)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if iT < 0 {
		goto dX
	}
dY:
	goto z
dW:
	fJ = e + 1
	if fJ != i {
		g = fJ
		h = f
		goto b
	}
	iP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	iQ = Fn5580(m, d, iP, c)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if iQ < 0 {
		goto d
	}
	goto c
dX:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto dY
dT:
	fK = e + 1
	if fK != i {
		g = fK
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	iW = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if iW < 0 {
		goto d
	}
	goto c
dU:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto dV
dE:
	fL = e + 1
	if fL != i {
		g = fL
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	i1 = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 < 0 {
		goto d
	}
	goto c
dF:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto dG
dx:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == cC {
		goto dZ
	}
	if u == 0 {
		goto d0
	}
	if cC == 0 {
		goto d1
	}
	cD = u
	cE = cC
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if fM != i7 {
		goto d3
	}
	fN = 1
	if fM != 0 {
		cD = cD + fN
		cE = cE + fN
		goto d2
	}
	aK = 1
H:
	if aK == 0 {
		g = e
		h = f
		goto b
	}
	goto dy
dZ:
	aK = 1
	goto H
d0:
	aK = 0
	goto H
d1:
	aK = 0
	goto H
d3:
	aK = 0
	goto H
dz:
	fO = e + 1
	if fO != i {
		g = fO
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	i8 = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if i8 < 0 {
		goto d
	}
	goto c
dA:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto dB
dn:
	if cF != 18 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto d4
	}
	jr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	js = Fn5580(m, d, jr, c)
	a = m.M
	b = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	if js < 0 {
		goto d5
	}
d6:
	goto z
dm:
	if cF != 2 {
		g = e
		h = f
		goto b
	}
	if p == 0 {
		goto d7
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if fQ == 0 {
		g = e
		h = f
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if v == cG {
		goto d8
	}
	if v == 0 {
		goto d9
	}
	if cG == 0 {
		goto ea
	}
	cH = v
	cI = cG
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if fR != ji {
		goto ec
	}
	fS = 1
	if fR != 0 {
		cH = cH + fS
		cI = cI + fS
		goto eb
	}
	aL = 1
I:
	if aL == 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto ed
	}
	m.StepsLeft = b - 1
	jl = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if jl < 0 {
		goto ee
	}
ef:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
d7:
	if j == 0 {
		goto eg
	}
	m.StepsLeft = b - 1
	jf = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if jf < 0 {
		goto eh
	}
ei:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
eg:
	fP = e + 1
	if fP != i {
		g = fP
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jd = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if jd < 0 {
		goto d
	}
	goto c
eh:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto ei
d8:
	aL = 1
	goto I
d9:
	aL = 0
	goto I
ea:
	aL = 0
	goto I
ec:
	aL = 0
	goto I
ed:
	fT = e + 1
	if fT != i {
		g = fT
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jj = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if jj < 0 {
		goto d
	}
	goto c
ee:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto ef
d4:
	fU = e + 1
	if fU != i {
		g = fU
		h = f
		goto b
	}
	jo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	jp = Fn5580(m, d, jo, c)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	if jp < 0 {
		goto d
	}
	goto c
d5:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	goto d6
do:
	if j == 0 {
		goto ej
	}
	m.StepsLeft = b - 1
	jx = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if jx < 0 {
		goto ek
	}
el:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
ej:
	fV = e + 1
	if fV != i {
		g = fV
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jv = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	if jv < 0 {
		goto d
	}
	goto c
ek:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto el
dp:
	aM = 1
	goto G
dq:
	aM = 0
	goto G
dr:
	aM = 0
	goto G
dt:
	aM = 0
	goto G
du:
	fZ = e + 1
	if fZ != i {
		g = fZ
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jB = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if jB < 0 {
		goto d
	}
	goto c
dv:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto dw
em:
	j9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	ka = Fn5580(m, d, j9, c)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if ka < 0 {
		goto en
	}
eo:
	goto z
ep:
	if bq == 0 {
		g = e
		h = f
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if v == cZ {
		goto eq
	}
	if v == 0 {
		goto er
	}
	if cZ == 0 {
		goto es
	}
	c0 = v
	c1 = cZ
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if gd != j3 {
		goto eu
	}
	ge = 1
	if gd != 0 {
		c0 = c0 + ge
		c1 = c1 + ge
		goto et
	}
	aR = 1
J:
	if aR == 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto ev
	}
	m.StepsLeft = b - 1
	j6 = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if j6 < 0 {
		goto ew
	}
ex:
	if H == 0 {
		g = e
		h = f
		goto b
	}
	goto f
ey:
	m.StepsLeft = b - 1
	j0 = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if j0 < 0 {
		goto ez
	}
eA:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
c7:
	if cM != 18 {
		g = e
		h = f
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f3 = 0
	if base.B2i32(br == f3)|base.B2i32(u == f3) != 0 {
		g = e
		h = f
		goto b
	}
	if br == u {
		goto eB
	}
	if br == 0 {
		goto eC
	}
	if u == 0 {
		goto eD
	}
	cQ = br
	cR = u
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if f4 != jK {
		goto eF
	}
	f5 = 1
	if f4 != 0 {
		cQ = cQ + f5
		cR = cR + f5
		goto eE
	}
	aO = 1
K:
	if aO == 0 {
		g = e
		h = f
		goto b
	}
	if j != 0 {
		goto em
	}
	f6 = e + 1
	if f6 != i {
		g = f6
		h = f
		goto b
	}
	jL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m.StepsLeft = b - 1
	jM = Fn5580(m, d, jL, c)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if 0 <= jM {
		goto c
	}
	goto d
c6:
	if cM != 2 {
		g = e
		h = f
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == cN {
		goto eG
	}
	if u == 0 {
		goto eH
	}
	if cN == 0 {
		goto eI
	}
	cO = u
	cP = cN
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if f0 != jG {
		goto eK
	}
	f1 = 1
	if f0 != 0 {
		cO = cO + f1
		cP = cP + f1
		goto eJ
	}
	aN = 1
L:
	if aN == 0 {
		g = e
		h = f
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p != 0 {
		goto ep
	}
	if bq != 0 {
		goto eL
	}
eM:
	if j != 0 {
		goto ey
	}
	f2 = e + 1
	if f2 != i {
		g = f2
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jI = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI < 0 {
		goto d
	}
	goto c
eG:
	aN = 1
	goto L
eH:
	aN = 0
	goto L
eI:
	aN = 0
	goto L
eK:
	aN = 0
	goto L
eL:
	jH = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if jH != 0 {
		g = e
		h = f
		goto b
	}
	goto eM
eB:
	aO = 1
	goto K
eC:
	aO = 0
	goto K
eD:
	aO = 0
	goto K
eF:
	aO = 0
	goto K
c8:
	aP = 1
	goto E
c9:
	aP = 0
	goto E
da:
	aP = 0
	goto E
dc:
	aP = 0
	goto E
dd:
	if cV != 0 {
		g = e
		h = f
		goto b
	}
	if j == 0 {
		goto eN
	}
	m.StepsLeft = b - 1
	jR = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if jR < 0 {
		goto eO
	}
eP:
	if H != 0 {
		goto f
	}
	g = e
	h = f
	goto b
eN:
	f9 = e + 1
	if f9 != i {
		g = f9
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jP = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if jP < 0 {
		goto d
	}
	goto c
eO:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto eP
de:
	aQ = 1
	goto F
df:
	aQ = 0
	goto F
dg:
	aQ = 0
	goto F
di:
	aQ = 0
	goto F
dj:
	gc = e + 1
	if gc != i {
		g = gc
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	jV = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if jV < 0 {
		goto d
	}
	goto c
dk:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto dl
ez:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto eA
eq:
	aR = 1
	goto J
er:
	aR = 0
	goto J
es:
	aR = 0
	goto J
eu:
	aR = 0
	goto J
ev:
	gf = e + 1
	if gf != i {
		g = gf
		h = f
		goto b
	}
	m.StepsLeft = b - 1
	j4 = Fn5581(m, d, c)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	if j4 < 0 {
		goto d
	}
	goto c
ew:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto ex
en:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto eo
aj:
	ki = *(*int32)(unsafe.Add(a, uint32(d)))
	if ki <= 0 {
		aS = d
		aT = q
		aU = I
		goto B
	}
	if q == 0 {
		goto eQ
	}
	m.StepsLeft = b - 1
	gi = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, d)
	a = m.M
	b = m.StepsLeft
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	if gi != 0 {
		bs = d
		bt = gi
		goto aq
	}
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	bs = d
	bt = 0
aq:
	if l4 != 0 {
		l = bs
		D = bt
		E = I
		goto g
	}
	aS = bs
	aT = bt
	aU = I
	goto B
b4:
	m.StepsLeft = b - 1
	Fn5679(m, l0, y, d, i, i, f)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	goto b5
eQ:
	bs = 0
	bt = d
	goto aq
b1:
	l = 0
	D = d
	E = c2
	goto g
bW:
	c3 = d
	c4 = 0
	goto bZ
bX:
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	gm = 0
	goto bY
b0:
	aS = c4
	aT = c3
	aU = I + 1
	goto B
bR:
	ku = *(*int32)(unsafe.Add(a, uint32(l)))
	if ku == 0 {
		au = l
		goto U
	}
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bu))) = 0
	au = bu
	goto U
bU:
	gs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gs != 0 {
		goto eR
	}
eS:
	kL = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kL].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto bV
eR:
	gt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < gt {
		goto eT
	}
	gA = gs
eU:
	kJ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kJ].(func(*base.Module, int32))(m, gA)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	goto eS
eT:
	gu = 0
	c5 = gu
	gv = gu
	aV = gt
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = *(*int32)(unsafe.Add(a, uint32(l)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ky+c5)))
	if av == 0 {
		aw = aV
		goto M
	}
	kz = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if kz != 18 {
		aw = aV
		goto M
	}
	gw = *(*int32)(unsafe.Add(a, uint32(av)))
	if gw == 0 {
		aw = aV
		goto M
	}
	kA = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	if kA == 18 {
		aw = aV
		goto M
	}
	gx = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if gx != 0 {
		goto eW
	}
eX:
	gy = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if gy != 0 {
		goto eY
	}
eZ:
	kF = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kF].(func(*base.Module, int32))(m, av)
	a = m.M
	b = m.StepsLeft
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l)))
	aw = kH
M:
	gz = gv + 1
	if gz < aw {
		c5 = c5 + 4
		gv = gz
		aV = aw
		goto eV
	}
	kI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gA = kI
	goto eU
eW:
	kB = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kB].(func(*base.Module, int32))(m, gx)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	goto eX
eY:
	kD = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kD].(func(*base.Module, int32))(m, gy)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	goto eZ
V:
	m.StepsLeft = b - 1
	gD = Fn5584(m, au)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	if gD != 0 {
		bw = gD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bv == 0 {
		goto e0
	}
	gE = 0
	kQ = *(*int32)(unsafe.Add(a, uint32(bv)+132))
	kR = *(*int32)(unsafe.Add(a, uint32(bv)+128))
	m.StepsLeft = b - 1
	Fn5532(m, kQ, gE, kR, 12, bv+136)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	bw = gE
	goto W
e0:
	bw = 0
	goto W
}
func Fn5671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aH, i, aI, k, D, V, aJ, W, aK, l, X, aL, aM, Y, aN, aO int32
	var E, aP, t, F, aQ, aR, aS, aT, Z, aU, aV, aW, aX, aY, aZ, aa int32
	var a0, u, p, ab, v, w, ac, ad, a1, G, a2, ae, H, f, a3, af int32
	var ag, g, ah, a4, a5, q, r, a6, a7, a8, a9, ba, bb, bc, ai, bd int32
	var be, bf, aj, bg, bh, bi, bj, bk, bl, bm, I, bn, bo, ak, bp, bq int32
	var br, bs, bt, bu, al, bv, bw, bx, by, am, bz, bA, bB, bC, an, bD int32
	var bE, bF, bG, bH, bI, ao, bJ, bK, bL, bM, bN, n, bO, d, J, ap int32
	var K, bP, aq, bQ, ar, x, bR, bS, bT, y, as, L, N, at, bU, au int32
	var z, O, av, bV, bW, bX, bY, P, bZ, A, b0, b1, b2, b3, b4, b5 int32
	var b6, h, b7, b8, b9, s, ca, aw, ax, cb, cc, B, ay, az, aA, cd int32
	var aB, aC, ce, Q, C, R, cf, cg, ch, ci, cj, j, ck, cl, o, S int32
	var cm, T, aD, cn, co, U, aE, cp, cq, cr, cs, aF, ct, cu, cv, cw int32
	var cx, c, aG, cy, e int32
	aH = m.G0
	i = aH - 48
	m.G0 = i
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aI != 0 {
		e = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(k)+204))
	if D != 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(k)+212))
	if 5000 <= W {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+212)) = W + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch X {
	case 0:
		c = X
		goto b
	default:
	case 7:
		goto t
	case 8:
		goto u
	case 9:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	}
	m.StepsLeft = b - 1
	ck = Fn5656(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	c = ck
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aG)+212))
	*(*int32)(unsafe.Add(a, uint32(aG)+212)) = cy - 1
	e = c
c:
	m.G0 = i + 48
	m.StepsLeft = b
	return e
q:
	V = *(*int32)(unsafe.Add(a, uint32(k)+208))
	if !(uint32(D-1) < uint32(V)) {
		*(*int32)(unsafe.Add(a, uint32(k)+208)) = V + 1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = 8777014
	m.StepsLeft = b - 1
	Fn5569(m, l0, 25, 9031526, i+32)
	a = m.M
	b = m.StepsLeft
	aJ = m.ExcPending
	if aJ == 0 {
		e = 0
		goto c
	}
a:
	m.StepsLeft = b
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8777039
	m.StepsLeft = b - 1
	Fn5569(m, l0, 26, 9031526, i)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = 0
	goto c
l:
	e = 0
	goto c
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aE != -1 {
		goto A
	}
	aF = U
B:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	m.StepsLeft = b - 1
	cv = Fn5620(m, l0, cu)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, l0, cv)
	a = m.M
	b = m.StepsLeft
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	c = aF
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		c = o
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(S)))
	if cm != 1 {
		c = o
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T == 0 {
		c = o
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if aD < 2 {
		c = o
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)+8))
	m.StepsLeft = b - 1
	Fn5564(m, cn, aD)
	a = m.M
	b = m.StepsLeft
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	c = o
	goto b
y:
	bN = m.G0
	n = bN - 16
	m.G0 = n
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bO != 0 {
		j = 0
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == -1 {
		s = 0
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == -1 {
		h = d
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(K+d*40)))
	if bP != 17 {
		h = d
		goto d
	}
	aq = K + ap*40
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bQ != 17 {
		h = d
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == -1 {
		h = d
		goto d
	}
	x = K + ar*40
	bR = *(*int32)(unsafe.Add(a, uint32(x)))
	if bR != 13 {
		h = d
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if bS != 0 {
		h = d
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bT != 0 {
		h = d
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if y == 0 {
		h = d
		goto d
	}
	as = 8429110
	if y == as {
		goto C
	}
	if y == 0 {
		goto D
	}
	L = y
	N = as
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if at != bU {
		goto F
	}
	au = 1
	if at != 0 {
		L = L + au
		N = N + au
		goto E
	}
	z = 1
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z != 0 {
		goto G
	}
	if O == -1 {
		s = 0
		goto o
	}
	h = O
d:
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	b8 = Fn5656(m, l0, b7+h*40)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	s = b8
o:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ca != 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aw == -1 {
		j = s
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == 0 {
		j = s
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cb != 1 {
		goto I
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B <= 0 {
		goto J
	}
	ay = 1
	az = B - ay
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != ay {
		goto K
	}
	aB = 0
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aB
	aC = aA + az<<2
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	Q = ce
M:
	C = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if C == 0 {
		goto p
	}
	R = 1
	m.StepsLeft = b - 1
	Fn5674(m, l0, C, aw, R, R, R)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(C)))
	if cg <= 0 {
		goto p
	}
	ch = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ci
p:
	m.StepsLeft = b - 1
	Fn5573(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	j = s
e:
	m.G0 = n + 16
	c = j
	goto b
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ao == -1 {
		goto N
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	bK = Fn5671(m, l0, bJ+ao*40, l2)
	a = m.M
	b = m.StepsLeft
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bM == 0 {
		o = bK
		goto n
	}
	e = 0
	goto c
x:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	bG = Fn5605(m, l0, bF)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, l0, bG)
	a = m.M
	b = m.StepsLeft
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	c = 0
	goto b
w:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if am == -1 {
		goto O
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	bA = Fn5656(m, l0, bz+am*40)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bC != 0 {
		goto P
	}
	an = 0
	m.StepsLeft = b - 1
	bD = Fn5670(m, l0, l1, l2, an, an)
	a = m.M
	b = m.StepsLeft
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = bD + bA
	goto b
v:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al == -1 {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	bw = Fn5656(m, l0, bv+al*40)
	a = m.M
	b = m.StepsLeft
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if by == 0 {
		U = bw
		goto m
	}
	goto l
u:
	m.StepsLeft = b - 1
	Fn5619(m, l0)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	c = 0
	goto b
t:
	aL = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Y = Fn5671(m, l0, aL+aM*40, l2)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aO != 0 {
		goto R
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP != 1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if t == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F <= 0 {
		goto g
	}
	if F != 1 {
		goto S
	}
	Z = t
T:
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aV
g:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	aY = Fn5671(m, l0, aW+aX*40, l2)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	aa = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a0 != 0 {
		e = aa
		goto c
	}
	u = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p <= u {
		q = u
		r = u
		goto h
	}
	ab = 1
	v = p - ab
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == ab {
		goto U
	}
	G = 2
	a2 = *(*int32)(unsafe.Add(a, uint32(w+p<<(uint(G)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a2
	ae = p - G
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ae
	H = w + v<<(uint(G)%32)
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	if v != 1 {
		goto V
	}
	af = 0
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = af
	ag = w + ae<<2
	g = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if g == ah {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if base.B2i32(f == 0)|base.B2i32(a4 != 1) != 0 {
		q = g
		r = f
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a5 == 1 {
		goto Y
	}
	q = g
	r = f
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, a6, q)
	a = m.M
	b = m.StepsLeft
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, a8, r)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, i+16)
	a = m.M
	b = m.StepsLeft
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = aa
	goto c
R:
	e = 0
	goto c
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	m.StepsLeft = b - 1
	Fn5564(m, aQ, F)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	Z = aT
	goto T
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+204))
	if bc == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai != 0 {
		goto Z
	}
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aj == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	bh = Fn5640(m, l0, bg)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if 0 <= bh {
		goto j
	}
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, bj, g)
	a = m.M
	b = m.StepsLeft
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, bl, f)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = Y
	goto b
U:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	ad = w + v<<2
	a1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	q = u
	r = a1
	goto h
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(H-8)))
	af = a3
	goto W
X:
	q = 0
	r = f
	goto h
j:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if I == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if bn == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.StepsLeft = b - 1
	ak = Fn5582(m, bo, I)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ak
	if ak != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
k:
	m.StepsLeft = b - 1
	Fn5573(m, l0, g)
	a = m.M
	b = m.StepsLeft
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, bs, f)
	a = m.M
	b = m.StepsLeft
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c = Y + aY
	goto b
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	be = Fn5640(m, l0, bd)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be < 0 {
		goto ab
	}
	goto aa
Q:
	U = 0
	goto m
O:
	c = 0
	goto b
P:
	e = 0
	goto c
N:
	o = 0
	goto n
C:
	z = 1
	goto i
D:
	z = 0
	goto i
F:
	z = 0
	goto i
G:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = av
	bV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.StepsLeft = b - 1
	bW = Fn5672(m, l0, bV+O*40, n+12)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bY != 0 {
		j = av
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if P == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if bZ != 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if A == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if b0 == 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b1 < 2 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5673(m, A)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = b6
f:
	j = bW
	goto e
H:
	j = 0
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(n))) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, n)
	a = m.M
	b = m.StepsLeft
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	j = 0
	goto e
J:
	Q = 0
	goto M
K:
	cd = *(*int32)(unsafe.Add(a, uint32(aA+B<<2-8)))
	aB = cd
	goto L
A:
	cp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.StepsLeft = b - 1
	cq = Fn5656(m, l0, cp+aE*40)
	a = m.M
	b = m.StepsLeft
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cs != 0 {
		goto l
	}
	aF = cq + U
	goto B
}
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, g, ad, h, s, B, ae, C, af, i, D, ag, ah, E, ai, aj int32
	var t, ak, o, u, al, am, an, F, ao, G, H, ap, aq, ar, as, at int32
	var au, I, av, p, k, J, q, r, K, L, aw, v, ax, N, w, e int32
	var ay, O, P, f, Q, az, aA, l, n, aB, aC, aD, aE, aF, aG, aH int32
	var R, aI, aJ, aK, S, aL, aM, aN, aO, aP, aQ, aR, x, aS, aT, T int32
	var aU, aV, aW, aX, aY, aZ, U, a0, a1, a2, a3, V, a4, a5, a6, a7 int32
	var W, a8, a9, ba, bb, bc, bd, X, be, bf, bg, bh, bi, bj, j, y int32
	var bk, z, Y, bl, bm, A, Z, bn, bo, bp, bq, aa, br, bs, bt, bu int32
	var bv, c, ab, bw, d int32
	ac = m.G0
	g = ac - 48
	m.G0 = g
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ad != 0 {
		d = 0
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h)+204))
	if s != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(h)+212))
	if 5000 <= C {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+212)) = C + 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch D {
	case 0:
		c = D
		goto b
	default:
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	case 17:
		goto s
	}
	m.StepsLeft = b - 1
	bi = Fn5656(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = bi
b:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(ab)+212))
	*(*int32)(unsafe.Add(a, uint32(ab)+212)) = bw - 1
	d = c
c:
	m.G0 = g + 48
	m.StepsLeft = b
	return d
k:
	B = *(*int32)(unsafe.Add(a, uint32(h)+208))
	if !(uint32(s-1) < uint32(B)) {
		*(*int32)(unsafe.Add(a, uint32(h)+208)) = B + 1
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 8777014
	m.StepsLeft = b - 1
	Fn5569(m, l0, 25, 9031526, g+32)
	a = m.M
	b = m.StepsLeft
	ae = m.ExcPending
	if ae == 0 {
		d = 0
		goto c
	}
a:
	m.StepsLeft = b
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = 8777039
	m.StepsLeft = b - 1
	Fn5569(m, l0, 26, 9031526, g)
	a = m.M
	b = m.StepsLeft
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = 0
	goto c
h:
	d = 0
	goto c
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z != -1 {
		goto t
	}
	aa = A
u:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	m.StepsLeft = b - 1
	bt = Fn5620(m, l0, bs)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, l0, bt)
	a = m.M
	b = m.StepsLeft
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = aa
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		c = j
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if bk != 1 {
		c = j
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		c = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y < 2 {
		c = j
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)+8))
	m.StepsLeft = b - 1
	Fn5564(m, bl, Y)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = j
	goto b
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if X == -1 {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	bf = Fn5672(m, l0, be+X*40, l2)
	a = m.M
	b = m.StepsLeft
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bh == 0 {
		j = bf
		goto j
	}
	d = 0
	goto c
r:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.StepsLeft = b - 1
	bb = Fn5605(m, l0, ba)
	a = m.M
	b = m.StepsLeft
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5573(m, l0, bb)
	a = m.M
	b = m.StepsLeft
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	c = 0
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V == -1 {
		goto w
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	a5 = Fn5656(m, l0, a4+V*40)
	a = m.M
	b = m.StepsLeft
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a7 != 0 {
		goto x
	}
	W = 0
	m.StepsLeft = b - 1
	a8 = Fn5670(m, l0, l1, W, l2, W)
	a = m.M
	b = m.StepsLeft
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = a8 + a5
	goto b
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U == -1 {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	a1 = Fn5656(m, l0, a0+U*40)
	a = m.M
	b = m.StepsLeft
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 == 0 {
		A = a1
		goto i
	}
	goto h
o:
	m.StepsLeft = b - 1
	Fn5619(m, l0)
	a = m.M
	b = m.StepsLeft
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = 0
	goto b
n:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	E = Fn5672(m, l0, ag+ah*40, l2)
	a = m.M
	b = m.StepsLeft
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aj != 0 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if ak != 1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if o == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if u <= 0 {
		goto d
	}
	if u != 1 {
		goto A
	}
	G = o
	H = 1
B:
	ap = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+H<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
d:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	at = Fn5672(m, l0, ar+as*40, l2)
	a = m.M
	b = m.StepsLeft
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	I = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av != 0 {
		d = I
		goto c
	}
	p = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= p {
		l = p
		n = p
		goto e
	}
	J = 1
	q = k - J
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == J {
		goto C
	}
	v = 2
	ax = *(*int32)(unsafe.Add(a, uint32(r+k<<(uint(v)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	N = k - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	w = r + q<<(uint(v)%32)
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if q != 1 {
		goto D
	}
	O = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = O
	P = r + N<<2
	f = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if f == Q {
		goto F
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(e == 0)|base.B2i32(az != 1) != 0 {
		l = f
		n = e
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if aA == 1 {
		goto G
	}
	l = f
	n = e
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, aB, l)
	a = m.M
	b = m.StepsLeft
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, aD, n)
	a = m.M
	b = m.StepsLeft
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8686282
	m.StepsLeft = b - 1
	Fn5569(m, l0, 11, 9031526, g+16)
	a = m.M
	b = m.StepsLeft
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = I
	goto c
z:
	d = 0
	goto c
A:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	Fn5564(m, al, u)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	G = F
	H = ao
	goto B
G:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+204))
	if aH == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R != 0 {
		goto H
	}
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	aM = Fn5640(m, l0, aL)
	a = m.M
	b = m.StepsLeft
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if 0 <= aM {
		goto f
	}
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, aO, f)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, aQ, e)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = E
	goto b
C:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	L = r + q<<2
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	l = p
	n = aw
	goto e
D:
	ay = *(*int32)(unsafe.Add(a, uint32(w-8)))
	O = ay
	goto E
F:
	l = 0
	n = e
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if aS == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	T = Fn5582(m, aT, x)
	a = m.M
	b = m.StepsLeft
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	if T != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn5567(m, l0)
	a = m.M
	b = m.StepsLeft
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
g:
	m.StepsLeft = b - 1
	Fn5573(m, l0, f)
	a = m.M
	b = m.StepsLeft
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, aX, e)
	a = m.M
	b = m.StepsLeft
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = E + at
	goto b
H:
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	m.StepsLeft = b - 1
	aJ = Fn5640(m, l0, aI)
	a = m.M
	b = m.StepsLeft
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		goto J
	}
	goto I
y:
	A = 0
	goto i
w:
	c = 0
	goto b
x:
	d = 0
	goto c
v:
	j = 0
	goto j
t:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	bo = Fn5656(m, l0, bn+Z*40)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bq != 0 {
		goto h
	}
	aa = bo + A
	goto u
}
func Fn5674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aK, C, k, I, v, S, aL, l, aM, T, aN, U, aO, aP, V int32
	var aQ, aR, aS, aT, aU, n, W, d, aV, aW, aX, aY, aZ, a0, o, p int32
	var g, w, J, a1, f, a2, X, a3, D, x, K, h, Y, a4, L, y int32
	var q, a5, a6, a7, Z, a8, aa, a9, ab, ba, bb, z, ac, bc, bd, be int32
	var bf, bg, ad, bh, bi, bj, E, ae, af, ag, bk, ah, ai, aj, bl, bm int32
	var N, bn, F, ak, al, am, bo, an, ao, ap, aq, e, bp, bq, r, br int32
	var bs, bt, bu, ar, bv, as, bw, A, G, at, bx, by, c, bz, bA, au int32
	var av, bB, bC, aw, bD, ax, bE, bF, ay, bG, bH, bI, bJ, O, az, P int32
	var bK, aA, s, i, aB, Q, B, aC, bL, t, bM, aD, bN, aE, bO, bP int32
	var aF, bQ, bR, bS, bT, bU, u, aG, aH, bV, aI, R, bW, aJ, bX, H int32
	var bY, bZ, b0 int32
	var b1, b2 float64
	_, _, _ = be, bh, bl
	j = 0
	aK = m.G0
	C = aK - 16
	m.G0 = C
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == j {
		goto c
	}
	if k < l3 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = k
	aW = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k <= 0 {
		s = j
		i = j
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	o = 0
	p = 1
	g = j
	w = j
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = o + 1
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = J
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(a1+w)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a2 == 18 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if X == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
k:
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)+204))
	h = a0 + l2*40
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K != 0 {
		goto q
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L != 17 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ab == -1 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	h = bb + ab*40
	goto p
c:
	m.G0 = C + 16
	m.StepsLeft = b
	return
n:
	if k <= 0 {
		goto c
	}
	if l5 != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto c
u:
	I = 0
	v = k
	S = j
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(aL+I)))
	if l == 0 {
		n = v
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aM != 18 {
		n = v
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T == 0 {
		n = v
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aN == 18 {
		n = v
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if U != 0 {
		goto x
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if V != 0 {
		goto z
	}
A:
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module, int32))(m, l)
	a = m.M
	b = m.StepsLeft
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = aU
e:
	W = S + 1
	if W < n {
		I = I + 4
		v = n
		S = W
		goto w
	}
	goto v
x:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[aO].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	aP = m.ExcPending
	if aP == 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[aQ].(func(*base.Module, int32))(m, V)
	a = m.M
	b = m.StepsLeft
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	goto A
d:
	if l5 == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB <= s {
		goto l
	}
	Q = s << 2
	B = aB
	aC = s
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(bL+Q)))
	if t == 0 {
		u = B
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bM != 18 {
		u = B
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if aD == 0 {
		u = B
		goto f
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bN == 18 {
		u = B
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aE != 0 {
		goto C
	}
D:
	aF = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aF != 0 {
		goto E
	}
F:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bS].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = bU
f:
	aG = aC + 1
	if aG < u {
		Q = Q + 4
		B = u
		aC = aG
		goto B
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(aH < 11)|base.B2i32(int32(uint32(aH)>>1) <= i) != 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = 10
	if i <= aI {
		goto G
	}
	R = i
H:
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	aJ = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, bV, R<<2)
	a = m.M
	b = m.StepsLeft
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if aJ == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aJ
g:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aY
	goto c
J:
	s = o + 1
	i = aA
	goto d
a:
	m.G0 = D + 16
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bz != 0 {
		s = o
		i = g
		goto d
	}
	if c < 0 {
		goto K
	}
	au = 0
	if base.B2i32(c == au)|base.B2i32(p < l3)|base.B2i32(l4 < p) == au {
		goto L
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(bB+w))) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bC != 18 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bD == 18 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ax != 0 {
		goto M
	}
N:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ay != 0 {
		goto O
	}
P:
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bI].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
i:
	if c == 0 {
		az = p
		P = g
		goto Q
	}
	O = g
R:
	if l4 == p {
		aA = O
		goto S
	}
	az = p + 1
	P = O
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J < bK {
		o = J
		p = az
		g = P
		w = w + 4
		goto o
	}
	aA = P
S:
	goto J
m:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp == 2 {
		goto T
	}
	r = 0
	if base.B2i32(l0 == r)|base.B2i32(e == r) != 0 {
		A = r
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	switch br - 1 {
	case 0, 8:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	default:
		A = r
	}
h:
	G = A
j:
	at = G
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	Fn5574(m, bx, e)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	c = at
	goto a
Z:
	m.StepsLeft = b - 1
	bl = Fn5656(m, l0, h)
	a = m.M
	b = m.StepsLeft
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	N = -1
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bn != 0 {
		c = N
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F <= 0 {
		c = N
		goto a
	}
	ak = 1
	al = F - ak
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != ak {
		goto aa
	}
	an = 0
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = an
	ao = am + al<<2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq
	if ap == aq {
		c = N
		goto a
	}
	e = ap
	goto m
ac:
	z = -1
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ac == z {
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	m.StepsLeft = b - 1
	be = Fn5656(m, l0, bd+ac*40)
	a = m.M
	b = m.StepsLeft
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bg != 0 {
		c = z
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	bh = Fn5670(m, l0, h, ad, ad, 1)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bj != 0 {
		c = z
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E <= 0 {
		c = z
		goto a
	}
	ae = 1
	af = E - ae
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != ae {
		goto ae
	}
	ah = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = ag + af<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	if aj != 0 {
		e = aj
		goto m
	}
	c = z
	goto a
q:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+208))
	if !(uint32(K-1) < uint32(Y)) {
		*(*int32)(unsafe.Add(a, uint32(x)+208)) = Y + 1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x)+208)) = K
	*(*int32)(unsafe.Add(a, uint32(D))) = 8777014
	m.StepsLeft = b - 1
	Fn5569(m, l0, 25, 9031526, D)
	a = m.M
	b = m.StepsLeft
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	c = 0
	goto a
s:
	switch L {
	case 0:
		c = L
		goto a
	default:
		goto Z
	case 10:
		goto ac
	case 11:
	}
	y = 0
	q = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if q == y {
		c = y
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	switch a5 - 1 {
	case 0, 8:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
	default:
		c = y
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if aa == 0 {
		c = y
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	c = base.B2i32(a9 != 0)
	goto a
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if Z == 0 {
		c = y
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	c = base.B2i32(a8 != 0)
	goto a
ai:
	b1 = *(*float64)(unsafe.Add(a, uint32(q)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+72))
	c = base.F64_eq(b1, base.F64_convert_i32_s(a7))
	goto a
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = a6
	goto a
t:
	c = 0
	goto a
ad:
	c = 0
	goto a
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(ag+E<<2-8)))
	ah = bk
	goto af
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(am+F<<2-8)))
	an = bo
	goto ab
T:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = bq
	goto Y
X:
	as = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if as == 0 {
		A = r
		goto h
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	A = base.B2i32(bw != 0)
	goto h
U:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar == 0 {
		A = r
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	G = base.B2i32(bv != 0)
	goto j
W:
	b2 = *(*float64)(unsafe.Add(a, uint32(e)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	G = base.F64_eq(b2, base.F64_convert_i32_s(bu))
	goto j
V:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = bs
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(C))) = 8587427
	m.StepsLeft = b - 1
	Fn5569(m, l0, 7, 9031526, C)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	s = o
	i = g
	goto d
L:
	if o != g {
		goto aj
	}
ak:
	O = g + 1
	goto R
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(av+g<<2))) = f
	*(*int32)(unsafe.Add(a, uint32(av+w))) = 0
	goto ak
M:
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32))(m, ax)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	goto N
O:
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, ay)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	goto P
C:
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto D
E:
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32))(m, aF)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	goto F
G:
	R = aI
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 0 {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)+132))
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+128))
	m.StepsLeft = b - 1
	Fn5532(m, bY, 0, bZ, 12, H+136)
	a = m.M
	b = m.StepsLeft
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn5679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, c, d, l, n, e, o, p, f, g, q, h, r, s, i, t int32
	var u, j, v int32
	k = m.G0
	c = k - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != -1 {
		goto c
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == -1 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5674(m, l0, l2, j, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e = n + d*40
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 15 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(f)+212))
	if 5000 <= g {
		goto f
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = g + h
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn5679(m, l0, e, l2, h, r, l5)
	a = m.M
	b = m.StepsLeft
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(i)+212))
	*(*int32)(unsafe.Add(a, uint32(i)+212)) = t - 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8739071
	m.StepsLeft = b - 1
	Fn5569(m, l0, 10, 9031526, c+16)
	a = m.M
	b = m.StepsLeft
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8777039
	m.StepsLeft = b - 1
	Fn5569(m, l0, 26, 9031526, c)
	a = m.M
	b = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn5926(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, eN, c, aq, eO, cf, eP, aG, eQ, eR, eS, eT, bi, eU, eV, cg int32
	var aH, eW, eX, eY, ch, eZ, e0, e1, e2, e3, e4, e5, ci, an, aI, e6 int32
	var e7, e8, e9, fa, aT, fb, aU, fc, bj, cj, fd, ck, fe, cl, bk, ff int32
	var aJ, fg, bl, fh, fi, fj, fk, cm, cn, co, fl, fm, cp, cq, ag, cr int32
	var aV, fn, cs, fo, fp, fq, ct, fr, cu, fs, ft, ar, fu, fv, fw, cv int32
	var fx, cw, fy, fz, aW, fA, cx, fB, fC, cy, fD, cz, fE, fF, fG, fH int32
	var fI, fJ, cA, fK, cB, fL, fM, cC, aj, fN, fO, cD, bm, p, fP, fQ int32
	var fR, fS, bn, cE, aX, aK, fT, fU, fV, fW, fX, aY, fY, fZ, f0, cF int32
	var f1, cG, f2, f3, aL, f4, cH, bo, bp, f5, cI, f6, aZ, f7, f8, f9 int32
	var cJ, ga, cK, gb, gc, cL, gd, ge, cM, gf, cN, gg, gh, gi, gj, cO int32
	var gk, cP, gl, gm, cQ, a0, gn, cR, cS, cT, aM, a1, cU, cV, gp, gq int32
	var bq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, cW, gB, gC, cX, gD int32
	var gE, cY, gF, gG, gH, gI, cZ, c0, c1, as, c2, gJ, c3, gK, c4, gL int32
	var br, gM, gN, c5, gO, c6, gP, gQ, c7, bs, c8, gR, gS, gT, c9, gU int32
	var da, gV, gW, at, gX, gY, gZ, g0, db, g1, dc, g2, g3, dd, a2, g4 int32
	var g5, de, df, g6, g7, dg, g8, dh, g9, ha, hb, hc, di, hd, dj, he int32
	var hf, bt, au, hg, hh, hi, hj, bu, hk, hl, hm, hn, ho, hp, hq, hr int32
	var dk, hs, ht, dl, hu, hv, dm, hw, hx, dn, av, do, hy, dp, hz, dq int32
	var ao, hA, aw, dr, aN, ds, hB, hC, a3, a4, hD, i, dt, hE, hF, hG int32
	var hH, hI, hJ, du, hK, dv, hL, hM, bv, hN, dw, hO, hP, dx, hQ, hR int32
	var dy, dz, dA, hS, a5, dB, hT, dC, q, hU, bw, bx, dD, dE, aO, aP int32
	var dF, by, bz, a6, aQ, dG, a7, hV, hW, a8, hX, bA, hY, hZ, dH, dI int32
	var h0, h1, h2, ax, h3, h4, h5, j, bB, bC, bD, dJ, bE, L, N, O int32
	var P, Q, R, S, T, U, V, h6, s, t, u, v, w, x, y, z int32
	var A, dK, h7, dL, e, f, g, h, B, ah, ai, ak, al, dM, bF, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, h8, C, D, E, F, G, H int32
	var I, J, K, dN, k, l, n, o, ay, az, aA, aB, aC, bG, h9, bH int32
	var ia, bI, ib, ic, dO, id, dP, ie, dQ, ig, dR, ih, bJ, ii, ij, dS int32
	var ik, dT, il, dU, im, dV, in, dW, io, ip, iq, ir, dX, is, it, iu int32
	var bK, iv, dY, iw, ix, iy, iz, bL, iA, iB, iC, bM, iD, dZ, iE, iF int32
	var iG, iH, d0, iI, iJ, iK, bN, iL, aD, a9, iM, iN, iO, iP, d1, iQ int32
	var ba, iR, iS, iT, iU, iV, iW, iX, iY, iZ, d2, i0, i1, i2, i3, i4 int32
	var d3, i5, i6, i7, bO, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, bP int32
	var ji, jj, jk, jl, jm, d4, jn, jo, jp, jq, jr, d5, js, jt, ju, jv int32
	var jw, d6, jx, jy, jz, bQ, jA, jB, jC, jD, jE, d7, jF, jG, jH, jI int32
	var jJ, d8, jK, jL, jM, jN, jO, d9, jP, jQ, jR, jS, jT, ea, jU, jV int32
	var jW, jX, jY, bR, jZ, j0, j1, bS, j2, j3, j4, j5, j6, eb, j7, j8 int32
	var j9, ka, kb, bT, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, ec, km int32
	var kn, ko, kp, kq, bU, kr, ks, kt, bV, ku, kv, kw, kx, ky, ed, kz int32
	var kA, kB, kC, kD, ee, kE, kF, kG, kH, kI, kJ, ef, kK, kL, kM, kN int32
	var eg, kO, kP, kQ, bW, kR, eh, kS, kT, kU, kV, ei, kW, kX, kY, bX int32
	var kZ, bb, bc, k0, k1, k2, k3, k4, ej, ek, el, am, bd, be, bY, em int32
	var bZ, ap, k5, k6, k7, k8, b0, k9, la, lb, lc, ld, b1, le, lf, aE int32
	var lg, lh, en, li, aF, eo, lj, b2, ep, b3, b4, eq, b5, er, lk, ll int32
	var es, lm, et, eu, bf, b6, ln, aR, aS, lo, bg, ev, ew, ex, ey, ez int32
	var eA, eB, b7, eC, b8, bh, lp, eD, eE, eF, b9, ca, cb, eG, cc, eH int32
	var eI, lq, cd, eJ, lr, ls, lt, eK, ce, eL, lu, eM, lv, lw, r int32
	_, _, _, _, _, _ = e2, e4, e8, fR, fV, hF
	d = 0
	eN = m.G0
	c = eN - 16
	m.G0 = c
	aq = -1
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eO != 4 {
		r = aq
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cf&4194304 != 0 {
		goto an
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = cf | 4194304
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aG == 0 {
		goto ao
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aG)))
	if ch == 1 {
		goto j
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+50)))
	if eZ&64 != 0 {
		goto j
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e0 != 1 {
		goto ap
	}
	switch ch - 4 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
j:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if ci != 0 {
		goto as
	}
at:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cr
	if ag == cr {
		goto au
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	switch cs - 1 {
	case 0:
		goto av
	default:
	case 3:
		goto J
	}
aw:
	m.StepsLeft = b - 1
	fp = Fn5922(m, c+12, ag)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ct = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3008, l1, 0, 8685791, fp, ct, ct)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cu == 0 {
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[fs].(func(*base.Module, int32))(m, cu)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
b:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if lv == eP {
		goto ax
	}
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = lw
d:
	m.G0 = c + 16
	m.StepsLeft = b
	return r
an:
	r = 0
	goto d
ao:
	m.StepsLeft = b - 1
	eQ = Fn5074(m, 9017682)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eS = Fn5088(m, eQ, 8687460)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bi = Fn5088(m, eS, 9053335)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch eV - 1 {
	case 0:
		goto ay
	case 1:
		cg = 1818
		goto K
	default:
	}
az:
	if bi == 0 {
		r = aq
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32))(m, bi)
	a = m.M
	b = m.StepsLeft
	eY = m.ExcPending
	if eY == 0 {
		r = aq
		goto d
	}
a:
	m.StepsLeft = b
	return 0
K:
	aH = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, cg, aH, aH, bi, 8560578, aH, aH, aH)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto az
ay:
	cg = 3069
	goto K
ap:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8555432, 8420020)
	a = m.M
	b = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto j
aq:
	m.StepsLeft = b - 1
	e4 = Fn5926(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto j
ar:
	m.StepsLeft = b - 1
	e2 = Fn5927(m, l0, aG)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto j
as:
	an = ci
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if e6 == 1 {
		aT = aI
		goto L
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+50)))
	if e7&64 != 0 {
		aT = aI
		goto L
	}
	m.StepsLeft = b - 1
	e8 = Fn5997(m, aI, l0)
	a = m.M
	b = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(an)+4))
	aT = fa
L:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+48)))
	if fb&128 == 0 {
		goto l
	}
	aU = aT
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if fc != 4 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	if bj == 0 {
		goto aC
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fd
	ck = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ck == 0 {
		goto l
	}
	fe = *(*int32)(unsafe.Add(a, uint32(an)))
	cl = an
	bk = ck
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aJ = m.T0[ff].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if aJ == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	fm = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = fm
	cp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if cp != 0 {
		cl = aJ
		bk = cp
		goto aD
	}
l:
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	if cq != 0 {
		an = cq
		goto aA
	}
	goto at
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(aU)+64))
	if cj != 0 {
		aU = cj
		goto aB
	}
	goto l
aE:
	bl = 0
	if l0 != 0 {
		goto aF
	}
	cm = bl
	cn = bl
	co = bl
aG:
	m.StepsLeft = b - 1
	Fn5532(m, cn, cm, co, 16, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	r = aq
	goto d
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fh + 1
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cm = fk
	cn = fj
	co = fi
	goto aG
au:
	aV = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3008, l1, aV, 8438372, aV, aV, aV)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto b
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if base.B2i32(ar&192 == 0)|ar&4 != 0 {
		goto q
	}
	switch cs - 1 {
	case 0:
		goto aH
	default:
	case 3:
		goto q
	}
aI:
	m.StepsLeft = b - 1
	fv = Fn5922(m, c+12, ag)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	cv = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3008, l1, 0, 8990344, fv, cv, cv)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cw == 0 {
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[fy].(func(*base.Module, int32))(m, cw)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto b
av:
	fo = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if fo != 45 {
		goto J
	}
	goto aw
q:
	if ar&448 == 0 {
		goto aJ
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if cx&1024 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fG != 4 {
		goto aL
	}
	if ar&256 != 0 {
		goto aM
	}
	if ar&64 != 0 {
		goto aN
	}
	if ar&128 == 0 {
		goto e
	}
	bn = l1 + 92
	cE = bn
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if aX == 0 {
		goto aP
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if fT == 1 {
		aY = aK
		goto M
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+50)))
	if fU&64 != 0 {
		aY = aK
		goto M
	}
	m.StepsLeft = b - 1
	fV = Fn5997(m, aK, l0)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = fX
M:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+48)))
	if fY&320 != 0 {
		cE = aX
		goto aO
	}
	m.StepsLeft = b - 1
	fZ = Fn5922(m, c+12, aY)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	cF = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3023, l1, 0, 8682363, fZ, cF, cF)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cG == 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[f2].(func(*base.Module, int32))(m, cG)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	goto b
aH:
	fu = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if fu == 46 {
		goto q
	}
	goto aI
aJ:
	aW = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3008, l1, aW, 8439332, aW, aW, aW)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto b
aK:
	m.StepsLeft = b - 1
	fB = Fn5922(m, c+12, ag)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3010, l1, 0, 8992646, fB, cy, cy)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cz == 0 {
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[fE].(func(*base.Module, int32))(m, cz)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto b
aL:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8474070, 8687543)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	r = aq
	goto d
e:
	dA = 0
	hS = m.G0
	a5 = hS - 16
	m.G0 = a5
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if dB == dA {
		ax = dA
		goto m
	}
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dC != 0 {
		a8 = dC
		goto n
	}
	m.StepsLeft = b - 1
	q = Fn5929(m, 0)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = q
	if q != 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(a5))) = 0
	a7 = 0
	m.StepsLeft = b - 1
	Fn5887(m, l0, a7, 3069, 2, a7, a7, a7, 9051093, a5)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	ax = -1
m:
	m.G0 = a5 + 16
	switch ax + 1 {
	case 0:
		r = ax
		goto d
	case 1:
		goto aR
	default:
		goto b
	}
N:
	aw = cC
	dr = 0
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aw)))
	ds = -1
	if aj == 0 {
		a3 = ds
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if hB != 1 {
		a3 = ds
		goto r
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	switch hC - 1 {
	case 0, 20, 27, 28, 42, 43:
		goto aS
	default:
		a3 = 0
	case 2:
		goto aT
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto aU
	case 14:
		goto aV
	}
r:
	a4 = a3
s:
	if a4 == 0 {
		goto aW
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if dz != 0 {
		aw = dz
		goto O
	}
	if dr&1 != 0 {
		goto b
	}
	goto e
h:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8474070, ao)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	r = aq
	goto d
aM:
	if cx&256 == 0 {
		goto aX
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if cC == 0 {
		goto e
	}
	aj = l1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if fN == 46 {
		goto N
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+49)))
	if fO&64 != 0 {
		goto N
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	if cD != 0 {
		aj = cD
		goto aY
	}
	ao = 8684535
	goto h
aX:
	m.StepsLeft = b - 1
	fI = Fn5922(m, c+12, ag)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	cA = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3011, l1, 0, 8685703, fI, cA, cA)
	a = m.M
	b = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cB == 0 {
		goto b
	}
	fL = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[fL].(func(*base.Module, int32))(m, cB)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto b
t:
	br = *(*int32)(unsafe.Add(a, uint32(p)+48))
	if br&384 == 0 {
		goto aZ
	}
	if br&128 == 0 {
		goto P
	}
	c7 = p + 92
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c7)))
	if bs == 0 {
		goto P
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+49)))
	if gR&1 != 0 {
		c7 = bs
		goto a0
	}
	m.StepsLeft = b - 1
	gS = Fn5922(m, c+12, c8)
	a = m.M
	b = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	c9 = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3015, l1, 0, 8792452, gS, c9, c9)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if da == 0 {
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[gV].(func(*base.Module, int32))(m, da)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto b
a1:
	gL = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if gL == 45 {
		ao = bm
		goto h
	}
	goto t
aN:
	bm = 8684304
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if p == 0 {
		ao = bm
		goto h
	}
	fP = *(*int32)(unsafe.Add(a, uint32(p)))
	switch fP - 1 {
	case 0:
		goto a1
	default:
		ao = bm
		goto h
	case 3:
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+50)))
	if fQ&64 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	fR = Fn5997(m, p, l0)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto t
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	f4 = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if f4 == 46 {
		goto a2
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aL)+48))
	if cL&128 == 0 {
		goto a3
	}
	if cL&1024 != 0 {
		goto a4
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cQ != 0 {
		goto a5
	}
a6:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if c1 == 0 {
		goto e
	}
	as = c1
	c2 = 0
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if gJ&-2 == 1006 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn5999(m, l0, 3029, l1, as)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if c4 != 0 {
		as = c4
		c2 = 1
		goto Q
	}
	goto b
a2:
	cH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cH != 0 {
		goto a8
	}
a9:
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if f6 == 0 {
		goto e
	}
	aZ = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3025, l1, aZ, 8747713, aZ, aZ, aZ)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto b
ba:
	m.StepsLeft = b - 1
	f8 = Fn5922(m, c+12, bp)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	cJ = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3024, l1, 0, 8992914, f8, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cK == 0 {
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[gb].(func(*base.Module, int32))(m, cK)
	a = m.M
	b = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto b
a8:
	bo = cH
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp != 0 {
		goto bc
	}
bd:
	cI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if cI != 0 {
		bo = cI
		goto bb
	}
	goto a9
bc:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+49)))
	if f5&16 != 0 {
		goto ba
	}
	goto bd
a3:
	m.StepsLeft = b - 1
	gd = Fn5922(m, c+12, aL)
	a = m.M
	b = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	cM = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3027, l1, 0, 8684137, gd, cM, cM)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cN == 0 {
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[gg].(func(*base.Module, int32))(m, cN)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto b
a4:
	m.StepsLeft = b - 1
	gi = Fn5922(m, c+12, aL)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	cO = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3026, l1, 0, 8992646, gi, cO, cO)
	a = m.M
	b = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cP == 0 {
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[gl].(func(*base.Module, int32))(m, cP)
	a = m.M
	b = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	goto b
a5:
	a0 = aL
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if gn == 4 {
		goto bf
	}
bg:
	cT = 0
bh:
	aM = cT
	a1 = cQ
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8474070, 8676048)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	cZ = 0
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if c0 != 0 {
		aM = cZ
		a1 = c0
		goto bi
	}
	goto a6
bf:
	cR = *(*int32)(unsafe.Add(a, uint32(a0)+92))
	if cR != 0 {
		cT = cR
		goto bh
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a0)+64))
	if cS != 0 {
		a0 = cS
		goto be
	}
	goto bg
R:
	gI = *(*int32)(unsafe.Add(a, uint32(aM)))
	cZ = gI
	goto bk
bj:
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if cU == cV {
		goto R
	}
	m.StepsLeft = b - 1
	gp = Fn5998(m, l0, cU, cV, 0)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp == 0 {
		goto R
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bq
	gr = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	gs = Fn5922(m, c+12, gr)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.StepsLeft = b - 1
	gv = Fn5922(m, c+8, gu)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	gy = Fn5922(m, c+4, gx)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3028, l1, bq, 8517995, gs, gv, gy)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cW != 0 {
		goto bl
	}
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cX != 0 {
		goto bn
	}
bo:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cY == 0 {
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[gF].(func(*base.Module, int32))(m, cY)
	a = m.M
	b = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	goto b
bl:
	gB = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[gB].(func(*base.Module, int32))(m, cW)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto bm
bn:
	gD = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[gD].(func(*base.Module, int32))(m, cX)
	a = m.M
	b = m.StepsLeft
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	goto bo
a7:
	c3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if c3 != 0 {
		as = c3
		goto Q
	}
	if c2&1 != 0 {
		goto b
	}
	goto e
aZ:
	m.StepsLeft = b - 1
	gM = Fn5922(m, c+12, p)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	c5 = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3015, l1, 0, 8591224, gM, c5, c5)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c6 == 0 {
		goto b
	}
	gP = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[gP].(func(*base.Module, int32))(m, c6)
	a = m.M
	b = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto b
P:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if gX != 1 {
		goto S
	}
	gY = *(*int32)(unsafe.Add(a, uint32(at)+88))
	if gY != 46 {
		goto S
	}
	if br&2048 != 0 {
		goto bp
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if dd == 0 {
		goto e
	}
	a2 = dd
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if g4 != 1008 {
		goto br
	}
	de = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if de != 0 {
		a2 = de
		goto bq
	}
	goto e
S:
	df = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if df&64 == 0 {
		goto bs
	}
	if df&1024 != 0 {
		goto bt
	}
	bt = 8685110
	au = *(*int32)(unsafe.Add(a, uint32(at)+28))
	if au == 0 {
		ao = bt
		goto h
	}
	hg = *(*int32)(unsafe.Add(a, uint32(au)))
	switch hg - 1 {
	case 0:
		goto bu
	default:
		ao = bt
		goto h
	case 3:
		goto T
	}
bp:
	m.StepsLeft = b - 1
	gZ = Fn5922(m, c+12, p)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	db = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3016, l1, 0, 8989973, gZ, db, db)
	a = m.M
	b = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dc == 0 {
		goto b
	}
	g2 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[g2].(func(*base.Module, int32))(m, dc)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	goto b
br:
	m.StepsLeft = b - 1
	Fn5999(m, l0, 3017, l1, a2)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	goto b
bs:
	m.StepsLeft = b - 1
	g6 = Fn5922(m, c+12, at)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dg = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3018, l1, 0, 8682422, g6, dg, dg)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dh == 0 {
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[g9].(func(*base.Module, int32))(m, dh)
	a = m.M
	b = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	goto b
bt:
	m.StepsLeft = b - 1
	hb = Fn5922(m, c+12, at)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	di = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3019, l1, 0, 8992711, hb, di, di)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dj == 0 {
		goto b
	}
	he = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[he].(func(*base.Module, int32))(m, dj)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto b
T:
	if p == au {
		goto U
	}
	m.StepsLeft = b - 1
	hi = Fn5998(m, l0, p, au, 0)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi == 0 {
		goto U
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu
	m.StepsLeft = b - 1
	hk = Fn5922(m, c+12, p)
	a = m.M
	b = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hm = Fn5922(m, c+8, au)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = b - 1
	hp = Fn5922(m, c+4, ho)
	a = m.M
	b = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3020, l1, bu, 8991975, hk, hm, hp)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dk != 0 {
		goto bv
	}
bw:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dl != 0 {
		goto bx
	}
by:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dm == 0 {
		goto b
	}
	hw = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[hw].(func(*base.Module, int32))(m, dm)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	goto b
bu:
	hh = *(*int32)(unsafe.Add(a, uint32(au)+88))
	if hh == 45 {
		ao = bt
		goto h
	}
	goto T
U:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if dn == 0 {
		goto e
	}
	av = dn
	do = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(hy-1006) <= 5 {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn5999(m, l0, 3021, l1, av)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dq != 0 {
		av = dq
		do = 1
		goto V
	}
	goto b
bv:
	hs = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[hs].(func(*base.Module, int32))(m, dk)
	a = m.M
	b = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto bw
bx:
	hu = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[hu].(func(*base.Module, int32))(m, dl)
	a = m.M
	b = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	goto by
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if dp != 0 {
		av = dp
		goto V
	}
	if do&1 == 0 {
		goto e
	}
	goto b
aU:
	a3 = base.B2i32(aN&-4 == 1000) | base.B2i32(uint32(aN-1006) < 3)
	goto r
aT:
	a4 = base.B2i32(uint32(aN-1000) < 9)
	goto s
aS:
	a4 = base.B2i32(uint32(aN-1006) < 6)
	goto s
aV:
	a4 = base.B2i32((aN-1006)&-3 == 0)
	goto s
aW:
	hD = m.G0
	i = hD - 32
	m.G0 = i
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dt
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dt
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	hF = Fn5879(m, i+28, l1, hE)
	a = m.M
	b = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	hI = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	du = hJ - 1000
	if uint32(du) <= 11 {
		goto bA
	}
	dv = 8535328
bB:
	m.StepsLeft = b - 1
	hL = Fn5879(m, i+24, aj, 0)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = hL
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dv
	*(*int32)(unsafe.Add(a, uint32(i))) = hI
	bv = 0
	m.StepsLeft = b - 1
	Fn5887(m, l0, hH, 3013, 2, bv, bv, bv, 9051320, i)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if dw != 0 {
		goto bC
	}
bD:
	dx = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if dx != 0 {
		goto bE
	}
bF:
	m.G0 = i + 32
	dy = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if dy == 0 {
		goto b
	}
	aw = dy
	dr = 1
	goto O
bA:
	hK = *(*int32)(unsafe.Add(a, uint32(du<<2)+uint32(_consts[4])))
	dv = hK
	goto bB
bC:
	hO = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[hO].(func(*base.Module, int32))(m, dw)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	goto bD
bE:
	hQ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[hQ].(func(*base.Module, int32))(m, dx)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto bF
n:
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = hX
	bA = dB
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	hY = Fn5867(m, bA, l1, l0)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if hY == -1 {
		ax = -1
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if dH != 0 {
		bA = dH
		goto bG
	}
	dI = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(h0)+20)) = dI
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if hT == h1 {
		ax = dI
		goto m
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = h2
	goto m
bH:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bw
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = hW
	a8 = q
	goto n
aQ:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(q)+88))
	if bx == 0 {
		goto bH
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = bx
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bw
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	if aP == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bw
	dF = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	if dF != 0 {
		aO = dF
		goto bI
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bz
	a6 = bx
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = by
	aQ = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	if aQ == 0 {
		a8 = q
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bz
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)+88))
	if dG != 0 {
		a6 = dG
		goto bK
	}
	a8 = q
	goto n
aR:
	h3 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if h3 == 0 {
		goto bL
	}
bM:
	j = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if bC != 0 {
		goto bN
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bB)+96))
	if h7 == 0 {
		b2 = j
		goto W
	}
	dL = j
	e = j
	f = j
	g = j
	h = j
	B = j
	ah = d
	ai = d
	ak = d
	al = d
bO:
	dM = *(*int32)(unsafe.Add(a, uint32(bB)+96))
	if dM != 0 {
		goto bP
	}
	k = j
	l = d
	n = d
	o = d
	ay = d
	az = d
	aA = d
	aB = d
	aC = d
bQ:
	bG = 0
	if base.B2i32(B == bG)|base.B2i32(ah|ai == bG) == bG {
		goto bR
	}
bS:
	bI = 0
	if base.B2i32(e == bI)|base.B2i32(g == bI) == bI {
		goto bT
	}
bU:
	bJ = 0
	if base.B2i32(f == bJ)|base.B2i32(h == bJ) == bJ {
		goto bV
	}
bW:
	dW = 0
	if base.B2i32(B == dW)|base.B2i32(ay == dW) != 0 {
		goto u
	}
	io = *(*int32)(unsafe.Add(a, uint32(B)+32))
	ip = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	m.StepsLeft = b - 1
	iq = Fn6049(m, io, ip)
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	switch iq + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto u
	}
	dX = 0
	m.StepsLeft = b - 1
	Fn6007(m, l0, B, ay, dX, dX, 1)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if it == 0 {
		goto u
	}
	iu = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bK = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, B, iu, 8547675, bK, bK, bK)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
u:
	dY = 0
	if base.B2i32(ah == dY)|base.B2i32(az == dY) != 0 {
		goto v
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	ix = *(*int32)(unsafe.Add(a, uint32(az)+32))
	m.StepsLeft = b - 1
	iy = Fn6049(m, iw, ix)
	a = m.M
	b = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	switch iy + 2 {
	case 0:
		goto c
	case 1:
		goto bX
	case 2:
		goto v
	default:
	}
bY:
	iB = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if iB == 0 {
		goto v
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	bM = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, ah, iC, 8547675, bM, bM, bM)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
v:
	dZ = 0
	if base.B2i32(ai == dZ)|base.B2i32(aA == dZ) != 0 {
		goto w
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	iF = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	m.StepsLeft = b - 1
	iG = Fn6049(m, iE, iF)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	switch iG + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto w
	case 3:
		goto bZ
	}
b0:
	iJ = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if iJ == 0 {
		goto w
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	bN = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, ai, iK, 8547675, bN, bN, bN)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
w:
	if B != 0 {
		goto b1
	}
	aD = ay
b2:
	if aD == 0 {
		goto x
	}
	if ah != 0 {
		goto b3
	}
	a9 = az
b4:
	if a9 == 0 {
		goto X
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	iN = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	m.StepsLeft = b - 1
	iO = Fn6049(m, iM, iN)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	switch iO + 2 {
	case 0:
		goto c
	case 1:
		goto b5
	default:
	}
X:
	if ai != 0 {
		goto b6
	}
	ba = aA
b7:
	if ba == 0 {
		goto x
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	iS = *(*int32)(unsafe.Add(a, uint32(ba)+32))
	m.StepsLeft = b - 1
	iT = Fn6049(m, iR, iS)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	switch iT + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto b8
	}
x:
	if e == 0 {
		goto y
	}
	if f == 0 {
		goto Y
	}
	iW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	iX = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	iY = Fn6049(m, iW, iX)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	switch iY + 2 {
	case 0:
		goto c
	case 1:
		goto b9
	default:
	}
Y:
	if n == 0 {
		goto z
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	i2 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	i3 = Fn6049(m, i1, i2)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	switch i3 + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto z
	case 3:
		goto ca
	}
cb:
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if i6 == 0 {
		goto z
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bO = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, e, i7, 8547675, bO, bO, bO)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
z:
	if o == 0 {
		goto Z
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ja = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	jb = Fn6049(m, i9, ja)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	switch jb + 2 {
	case 0:
		goto c
	case 1:
		goto Z
	default:
	}
	m.StepsLeft = b - 1
	Fn6007(m, l0, e, o, -1, 0, 1)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
Z:
	if k == 0 {
		goto aa
	}
	je = *(*int32)(unsafe.Add(a, uint32(e)+32))
	jf = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	jg = Fn6049(m, je, jf)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	switch jg + 2 {
	case 0:
		goto c
	case 1:
		goto cc
	default:
	}
aa:
	if l == 0 {
		goto y
	}
	jj = *(*int32)(unsafe.Add(a, uint32(e)+32))
	jk = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	jl = Fn6049(m, jj, jk)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	switch jl + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto y
	}
	d4 = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, e, l, d4, 0, d4)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
y:
	if g == 0 {
		goto A
	}
	if h == 0 {
		goto ab
	}
	jo = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jp = *(*int32)(unsafe.Add(a, uint32(h)+32))
	m.StepsLeft = b - 1
	jq = Fn6049(m, jo, jp)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	switch jq + 2 {
	case 0:
		goto c
	case 1:
		goto cd
	default:
	}
ab:
	if o == 0 {
		goto B
	}
	jt = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ju = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	jv = Fn6049(m, jt, ju)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	switch jv + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto B
	case 3:
		goto ce
	}
cf:
	jy = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if jy == 0 {
		goto B
	}
	jz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bQ = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, g, jz, 8547675, bQ, bQ, bQ)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
B:
	if n == 0 {
		goto ac
	}
	jB = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jC = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	jD = Fn6049(m, jB, jC)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	switch jD + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cg
	}
ac:
	if k == 0 {
		goto ad
	}
	jG = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jH = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	jI = Fn6049(m, jG, jH)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	switch jI + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto ad
	}
	d8 = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, g, k, d8, 0, d8)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
ad:
	if l == 0 {
		goto A
	}
	jL = *(*int32)(unsafe.Add(a, uint32(g)+32))
	jM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	jN = Fn6049(m, jL, jM)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	switch jN + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto A
	}
	d9 = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, g, l, d9, 0, d9)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
A:
	if h == 0 {
		goto C
	}
	if e == 0 {
		goto ae
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	jR = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	jS = Fn6049(m, jQ, jR)
	a = m.M
	b = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	switch jS + 2 {
	case 0:
		goto c
	case 1:
		goto ae
	default:
	}
	ea = 0
	m.StepsLeft = b - 1
	Fn6007(m, l0, h, e, -1, ea, ea)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
ae:
	if l == 0 {
		goto D
	}
	jV = *(*int32)(unsafe.Add(a, uint32(h)+32))
	jW = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	jX = Fn6049(m, jV, jW)
	a = m.M
	b = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	switch jX + 2 {
	case 0:
		goto c
	case 1:
		goto ch
	case 2:
		goto D
	default:
	}
ci:
	j0 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if j0 == 0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bS = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, h, j1, 8547675, bS, bS, bS)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
D:
	if n == 0 {
		goto af
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	j4 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	j5 = Fn6049(m, j3, j4)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	switch j5 + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cj
	}
af:
	if k == 0 {
		goto ag
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	j9 = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	ka = Fn6049(m, j8, j9)
	a = m.M
	b = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	switch ka + 2 {
	case 0:
		goto c
	case 1:
		goto ck
	default:
	}
ag:
	if o == 0 {
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(h)+32))
	ke = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	kf = Fn6049(m, kd, ke)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	switch kf + 2 {
	case 0:
		goto c
	case 1:
		goto C
	default:
	}
	m.StepsLeft = b - 1
	Fn6007(m, l0, h, o, -1, 0, 1)
	a = m.M
	b = m.StepsLeft
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
C:
	if f == 0 {
		goto E
	}
	if g == 0 {
		goto ah
	}
	ki = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kj = *(*int32)(unsafe.Add(a, uint32(g)+32))
	m.StepsLeft = b - 1
	kk = Fn6049(m, ki, kj)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	switch kk + 2 {
	case 0:
		goto c
	case 1:
		goto ah
	default:
	}
	ec = 0
	m.StepsLeft = b - 1
	Fn6007(m, l0, f, g, -1, ec, ec)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
ah:
	if k == 0 {
		goto F
	}
	kn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ko = *(*int32)(unsafe.Add(a, uint32(k)+32))
	m.StepsLeft = b - 1
	kp = Fn6049(m, kn, ko)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	switch kp + 2 {
	case 0:
		goto c
	case 1:
		goto cl
	case 2:
		goto F
	default:
	}
cm:
	ks = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ks == 0 {
		goto F
	}
	kt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, f, kt, 8547675, bV, bV, bV)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
F:
	if n == 0 {
		goto ai
	}
	kv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kw = *(*int32)(unsafe.Add(a, uint32(n)+32))
	m.StepsLeft = b - 1
	kx = Fn6049(m, kv, kw)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	switch kx + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cn
	}
ai:
	if l == 0 {
		goto aj
	}
	kA = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kB = *(*int32)(unsafe.Add(a, uint32(l)+32))
	m.StepsLeft = b - 1
	kC = Fn6049(m, kA, kB)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	switch kC + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto aj
	}
	ee = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, f, l, ee, 0, ee)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
aj:
	if o == 0 {
		goto E
	}
	kF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	kG = *(*int32)(unsafe.Add(a, uint32(o)+32))
	m.StepsLeft = b - 1
	kH = Fn6049(m, kF, kG)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	switch kH + 2 {
	case 0:
		goto c
	case 1:
		goto E
	default:
	}
	m.StepsLeft = b - 1
	Fn6007(m, l0, f, o, -1, 0, 1)
	a = m.M
	b = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
E:
	ef = 0
	if base.B2i32(ak == ef)|base.B2i32(aB == ef) != 0 {
		goto G
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	kL = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	m.StepsLeft = b - 1
	kM = Fn6049(m, kK, kL)
	a = m.M
	b = m.StepsLeft
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	switch kM + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto G
	case 3:
		goto co
	}
cp:
	kP = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if kP == 0 {
		goto G
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	bW = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, ak, kQ, 8547675, bW, bW, bW)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
G:
	eh = 0
	if base.B2i32(al == eh)|base.B2i32(aC == eh) != 0 {
		goto H
	}
	kS = *(*int32)(unsafe.Add(a, uint32(al)+32))
	kT = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	m.StepsLeft = b - 1
	kU = Fn6049(m, kS, kT)
	a = m.M
	b = m.StepsLeft
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	switch kU + 2 {
	case 0:
		goto c
	default:
	case 2:
		goto H
	case 3:
		goto cq
	}
cr:
	kX = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if kX == 0 {
		goto H
	}
	kY = *(*int32)(unsafe.Add(a, uint32(al)+20))
	bX = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, al, kY, 8547675, bX, bX, bX)
	a = m.M
	b = m.StepsLeft
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
H:
	if ak != 0 {
		goto cs
	}
	bb = aB
ct:
	if bb == 0 {
		goto I
	}
	if al != 0 {
		goto cu
	}
	bc = aC
cv:
	if bc == 0 {
		goto I
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bc)+32))
	k1 = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	m.StepsLeft = b - 1
	k2 = Fn6049(m, k0, k1)
	a = m.M
	b = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	switch k2 + 2 {
	case 0:
		goto c
	default:
	case 3:
		goto cw
	}
I:
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(bB)+96))
	if ek == ej {
		ep = ej
		goto cx
	}
	el = l1 + 96
	am = dL
	bd = ek
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(be)))
	if bY&-2 == 1006 {
		aF = am
		goto k
	}
	em = el
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(em)))
	if bZ == 0 {
		goto cA
	}
	ap = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	k5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if k5 != bY {
		em = bZ
		goto cz
	}
	if bY != 1008 {
		aF = am
		goto k
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	k7 = *(*int32)(unsafe.Add(a, uint32(be)+28))
	if k6 < k7 {
		goto cB
	}
cC:
	la = *(*int32)(unsafe.Add(a, uint32(be)+24))
	if la == 0 {
		aF = am
		goto k
	}
	lb = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	lc = *(*int32)(unsafe.Add(a, uint32(be)+28))
	if lb == lc {
		aF = am
		goto k
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	b1 = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, ap, ld, 8547675, b1, b1, b1)
	a = m.M
	b = m.StepsLeft
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	aF = am
k:
	eo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if eo != 0 {
		am = aF
		bd = eo
		goto cy
	}
	b2 = 0
W:
	ep = b2
cx:
	if ep == -1 {
		r = -1
		goto d
	}
cD:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b4&64 != 0 {
		aR = 67108864
		goto o
	}
	if b4&128 != 0 {
		aS = b3
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if eq != 0 {
		goto cE
	}
cF:
	eu = l1
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(eu)+64))
	if bf == 0 {
		aS = b3
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	if b6 == 45 {
		aS = b3
		goto p
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bf)))
	if ln != 1 {
		eu = bf
		goto cG
	}
	switch b6 - 1 {
	case 0:
		goto cH
	case 1:
		aR = 33554432
		goto o
	default:
	}
	if b6 != 46 {
		goto cI
	}
cH:
	aR = 16777216
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = aR | b4
	aS = 0
p:
	if aS == -1 {
		r = -1
		goto d
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	bg = *(*int32)(unsafe.Add(a, uint32(lo)+48))
	ev = 27
	ew = int32(uint32(bg) >> (uint(ev) % 32))
	ex = 1
	ey = ew & int32(uint32(bg)>>28) & ex
	ez = ew & int32(uint32(bg)>>21) & ex
	eA = int32(uint32(bg&134217728) >> (uint(ev) % 32))
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if eB != 0 {
		goto cJ
	}
	cc = eA
	eH = ey
	eI = ez
cK:
	if eH != 0 {
		goto cL
	}
cM:
	if eI == 0 {
		goto cN
	}
	ls = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = ls | 2097152
	if cc == 0 {
		goto i
	}
	lt = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = lt | 134217728
i:
	goto b
bL:
	h4 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+96))
	if h5 == 0 {
		goto cD
	}
	goto bM
bN:
	bD = bC
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dJ != 0 {
		bD = dJ
		goto cO
	}
	bE = bC
	L = j
	N = j
	O = j
	P = j
	Q = j
	R = d
	S = d
	T = d
	U = d
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(V)))
	switch h6 - 1000 {
	case 0:
		goto cQ
	case 1:
		goto cR
	case 2:
		goto cS
	case 3:
		goto cT
	case 4:
		goto cU
	case 5:
		goto cV
	default:
		s = L
		t = N
		u = O
		v = P
		w = Q
		x = R
		y = S
		z = T
		A = U
	case 9:
		goto cW
	case 10:
		goto cX
	case 11:
		goto cY
	}
f:
	dK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dK != 0 {
		bE = dK
		L = s
		N = t
		O = u
		P = v
		Q = w
		R = x
		S = y
		T = z
		U = A
		goto cP
	}
	dL = bD
	e = s
	f = t
	g = u
	h = v
	B = w
	ah = x
	ai = y
	ak = z
	al = A
	goto bO
cV:
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = V
	goto f
cU:
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = V
	A = U
	goto f
cT:
	s = L
	t = N
	u = V
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	goto f
cS:
	s = V
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	goto f
cX:
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = R
	y = V
	z = T
	A = U
	goto f
cR:
	s = L
	t = N
	u = O
	v = V
	w = Q
	x = R
	y = S
	z = T
	A = U
	goto f
cQ:
	s = L
	t = V
	u = O
	v = P
	w = Q
	x = R
	y = S
	z = T
	A = U
	goto f
cY:
	s = L
	t = N
	u = O
	v = P
	w = Q
	x = V
	y = S
	z = T
	A = U
	goto f
cW:
	s = L
	t = N
	u = O
	v = P
	w = V
	x = R
	y = S
	z = T
	A = U
	goto f
bP:
	bF = dM
	W = j
	X = d
	Y = d
	Z = d
	aa = d
	ab = d
	ac = d
	ad = d
	ae = d
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(af)))
	switch h8 - 1000 {
	case 0:
		goto c0
	case 1:
		goto c1
	case 2:
		goto c2
	case 3:
		goto c3
	case 4:
		goto c4
	case 5:
		goto c5
	default:
		C = W
		D = X
		E = Y
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = ae
	case 9:
		goto c6
	case 10:
		goto c7
	case 11:
		goto c8
	}
g:
	dN = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dN != 0 {
		bF = dN
		W = C
		X = D
		Y = E
		Z = F
		aa = G
		ab = H
		ac = I
		ad = J
		ae = K
		goto cZ
	}
	k = C
	l = D
	n = E
	o = F
	ay = G
	az = H
	aA = I
	aB = J
	aC = K
	goto bQ
c5:
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	K = af
	goto g
c4:
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = af
	K = ae
	goto g
c3:
	C = W
	D = X
	E = Y
	F = af
	G = aa
	H = ab
	I = ac
	J = ad
	K = ae
	goto g
c2:
	C = W
	D = X
	E = af
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	K = ae
	goto g
c7:
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = af
	J = ad
	K = ae
	goto g
c1:
	C = W
	D = af
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	K = ae
	goto g
c0:
	C = af
	D = X
	E = Y
	F = Z
	G = aa
	H = ab
	I = ac
	J = ad
	K = ae
	goto g
c8:
	C = W
	D = X
	E = Y
	F = Z
	G = aa
	H = af
	I = ac
	J = ad
	K = ae
	goto g
c6:
	C = W
	D = X
	E = Y
	F = Z
	G = af
	H = ab
	I = ac
	J = ad
	K = ae
	goto g
bR:
	h9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bH = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, B, h9, 8574519, bH, bH, bH)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	goto bS
bT:
	ib = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(e)))
	dO = ic - 1000
	if uint32(dO) <= 11 {
		goto c9
	}
	dP = 8535328
da:
	ie = *(*int32)(unsafe.Add(a, uint32(g)))
	dQ = ie - 1000
	if uint32(dQ) <= 11 {
		goto db
	}
	dR = 8535328
dc:
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, e, ib, 8574437, dP, dR, 0)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto bU
c9:
	id = *(*int32)(unsafe.Add(a, uint32(dO<<2)+uint32(_consts[4])))
	dP = id
	goto da
db:
	ig = *(*int32)(unsafe.Add(a, uint32(dQ<<2)+uint32(_consts[4])))
	dR = ig
	goto dc
bV:
	ii = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(f)))
	dS = ij - 1000
	if uint32(dS) <= 11 {
		goto dd
	}
	dT = 8535328
de:
	il = *(*int32)(unsafe.Add(a, uint32(h)))
	dU = il - 1000
	if uint32(dU) <= 11 {
		goto df
	}
	dV = 8535328
dg:
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, f, ii, 8574437, dT, dV, 0)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	goto bW
dd:
	ik = *(*int32)(unsafe.Add(a, uint32(dS<<2)+uint32(_consts[4])))
	dT = ik
	goto de
df:
	im = *(*int32)(unsafe.Add(a, uint32(dU<<2)+uint32(_consts[4])))
	dV = im
	goto dg
ak:
	b2 = -1
	goto W
c:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8473958, 8762835)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto ak
bX:
	bL = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, ah, az, bL, bL, bL)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto bY
bZ:
	d0 = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, ai, aA, -1, d0, d0)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto b0
b1:
	aD = B
	goto b2
b3:
	a9 = ah
	goto b4
b5:
	d1 = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, aD, a9, d1, d1, 0)
	a = m.M
	b = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto X
b6:
	ba = ai
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn6007(m, l0, aD, ba, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto x
b9:
	d2 = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, e, f, d2, d2, 0)
	a = m.M
	b = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto Y
ca:
	d3 = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, e, n, -1, d3, d3)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto cb
cc:
	bP = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, e, k, bP, bP, bP)
	a = m.M
	b = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto aa
cd:
	d5 = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, g, h, d5, d5, 0)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	goto ab
ce:
	d6 = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, g, o, -1, d6, d6)
	a = m.M
	b = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	goto cf
cg:
	d7 = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, g, n, -1, d7, d7)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	goto ac
ch:
	bR = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, h, l, bR, bR, bR)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	goto ci
cj:
	eb = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, h, n, -1, eb, eb)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	goto af
ck:
	bT = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, h, k, bT, bT, bT)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto ag
cl:
	bU = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, f, k, bU, bU, bU)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto cm
cn:
	ed = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, f, n, -1, ed, ed)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	goto ai
co:
	eg = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, ak, aB, -1, eg, eg)
	a = m.M
	b = m.StepsLeft
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto cp
cq:
	ei = 1
	m.StepsLeft = b - 1
	Fn6007(m, l0, al, aC, -1, ei, ei)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	goto cr
cs:
	bb = ak
	goto ct
cu:
	bc = al
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn6007(m, l0, bc, bb, -1, 1, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	goto I
cA:
	lf = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aE = m.T0[lf].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	if aE == 0 {
		goto dh
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	li = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = li
	if am == en {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE
dj:
	aF = aE
	goto k
cB:
	k8 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	b0 = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1717, ap, k8, 8684992, b0, b0, b0)
	a = m.M
	b = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto cC
dh:
	m.StepsLeft = b - 1
	Fn5970(m, l0)
	a = m.M
	b = m.StepsLeft
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	goto ak
di:
	*(*int32)(unsafe.Add(a, uint32(el))) = aE
	goto dj
cE:
	b5 = eq
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(er)))
	if lk == 1008 {
		goto dl
	}
	et = *(*int32)(unsafe.Add(a, uint32(b5)))
	if et != 0 {
		b5 = et
		goto dk
	}
	goto cF
dl:
	ll = *(*int32)(unsafe.Add(a, uint32(er)+28))
	es = ll - 1
	if 3 <= uint32(es) {
		aS = -1
		goto p
	}
	lm = *(*int32)(unsafe.Add(a, uint32(es<<2)+uint32(_consts[5])))
	aR = lm
	goto o
cI:
	aR = 67108864
	goto o
cJ:
	b7 = eB
	eC = eA
	b8 = ey
	bh = ez
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b7)))
	switch lp - 1006 {
	case 0:
		eD = bh
		goto al
	case 1:
		goto dn
	case 2:
		b9 = eC
		ca = b8
		cb = bh
		goto do
	default:
		eE = b8
		eF = bh
	}
dp:
	b9 = 1
	ca = eE
	cb = eF
do:
	eG = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if eG != 0 {
		b7 = eG
		eC = b9
		b8 = ca
		bh = cb
		goto dm
	}
	cc = b9
	eH = ca
	eI = cb
	goto cK
al:
	eE = 1
	eF = eD
	goto dp
dn:
	eD = 1
	goto al
cL:
	lq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = lq | 268435456
	goto cM
am:
	if eM == 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = cd | 136314880
	goto i
dq:
	eK = l1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = *(*int32)(unsafe.Add(a, uint32(eK)+64))
	eL = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	if eL == 46 {
		goto i
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+49)))
	if lu&64 == 0 {
		eK = ce
		goto dr
	}
	eM = eL
	goto am
cN:
	if cc == 0 {
		goto i
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = cd | 134217728
	if cd&256 == 0 {
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eJ == 46 {
		goto i
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	if lr&64 != 0 {
		eM = eJ
		goto am
	}
	goto dq
ax:
	r = 0
	goto d
}
func Fn5927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, e1, y, e2, cb, g, e3, cc, e4, e5, e6, e7, aX, e8, e9, cd int32
	var Q, fa, fb, fc, fd, fe, ff, fg, fh, i, ce, cf, fi, am, cg, ch int32
	var fj, fk, fl, fm, ci, fn, fo, fp, fq, fr, an, cj, aY, fs, ft, fu int32
	var fv, fw, ck, fx, fy, fz, fA, ao, R, fB, cl, fC, ap, aZ, fD, cm int32
	var S, fE, fF, cn, fG, fH, a0, co, cp, T, cq, fI, cr, fJ, fK, fL int32
	var fM, cs, fN, ct, fO, fP, fQ, aq, q, ar, cu, fR, fS, fT, fU, cv int32
	var fV, fW, fX, cw, fY, fZ, f0, f1, cx, f2, f3, f4, f5, as, f6, at int32
	var f7, cy, U, f8, cz, f9, ga, r, gb, gc, gd, cA, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, cB, gq, a1, gr, gs, gt, gu, a2, gv int32
	var gw, gx, gy, a3, gz, gA, p, au, gB, cC, cD, gC, gD, cE, cF, cG int32
	var cH, gE, gF, gG, cI, gH, a4, gI, gJ, gK, cJ, av, gL, gM, gN, cK int32
	var gO, z, I, a5, cL, cM, gP, a6, gQ, cN, cO, A, gR, a7, V, gS int32
	var a8, cP, gT, cQ, cR, B, gU, a9, W, gV, gW, cS, aw, gX, gY, gZ int32
	var cT, g0, g1, cU, g2, g3, ax, g4, g5, g6, g7, J, g8, g9, ha, hb int32
	var hc, s, o, cV, hd, he, hf, hg, hh, cW, hi, hj, hk, cX, hl, cY int32
	var X, hm, hn, cZ, ba, c0, bb, ho, hp, hq, Y, hr, ay, hs, k, Z int32
	var c1, ht, c2, c3, c4, c5, bc, hu, hv, bd, hw, hx, be, c6, az, hy int32
	var c7, hz, hA, bf, hB, K, bg, hC, bh, c8, hD, c9, hE, bi, da, db int32
	var hF, hG, hH, dc, hI, dd, hJ, bj, de, hK, df, hL, hM, hN, dg, hO int32
	var aa, hP, l, ab, dh, hQ, di, bk, hR, hS, bl, hT, hU, bm, dj, aA int32
	var hV, aB, hW, ac, dk, hX, ad, aC, hY, dl, hZ, h0, h1, h2, h3, t int32
	var c, dm, h4, d, dn, C, bn, do, dp, h5, h6, bo, dq, bp, h7, h8 int32
	var dr, ds, bq, dt, h9, ia, du, ib, ic, br, aD, id, bs, ie, dv, ig int32
	var ae, ih, bt, ii, ij, ik, il, dw, dx, dy, im, in, io, dz, D, n int32
	var dA, ip, bu, iq, bv, ir, dB, is, dC, dD, dE, dF, bw, bx, dG, it int32
	var dH, aE, aF, by, dI, dJ, af, ag, bz, bA, dK, iu, iv, iw, bB, ix int32
	var iy, dL, bC, dM, iz, iA, iB, bD, bE, iC, dN, dO, iD, bF, iE, bG int32
	var dP, iF, iG, bH, iH, iI, iJ, dQ, dR, bI, iK, bJ, dS, iL, iM, iN int32
	var bK, iO, iP, dT, bL, dU, iQ, iR, bM, iS, iT, j, bN, iU, iV, iW int32
	var dV, ah, iX, e, u, dW, v, aG, bO, ai, aH, aj, w, dX, dY, dZ int32
	var L, aI, iY, bP, iZ, d0, bQ, i0, d1, i1, i2, i3, d2, i4, i5, bR int32
	var i6, d3, i7, i8, i9, E, d4, d5, bS, ja, d6, d7, jb, bT, bU, d8 int32
	var d9, N, jc, ea, bV, jd, je, eb, ec, jf, jg, ed, ee, jh, ji, ef int32
	var eg, jj, eh, bW, ei, ej, ek, aJ, el, bX, em, en, jk, jl, bY, jm int32
	var eo, jn, jo, ep, x, jp, jq, eq, er, bZ, jr, es, et, js, b0, b1 int32
	var eu, O, jt, ev, b2, ju, jv, ew, ex, jw, jx, ey, ez, jy, jz, eA int32
	var eB, jA, eC, F, aK, eD, f, eE, jB, jC, jD, eF, jE, b3, jF, jG int32
	var eG, eH, jH, jI, aL, eI, aM, jJ, jK, jL, aN, jM, jN, jO, aO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, P, jX, jY, jZ, j0, eJ, j1, eK, eL int32
	var j2, j3, j4, j5, j6, j7, eM, j8, eN, j9, ka, eO, kb, kc, aP, b4 int32
	var kd, eP, ke, kf, ak, aQ, kg, kh, aR, b5, ki, eQ, kj, kk, al, aS int32
	var kl, km, aT, kn, aU, ko, kp, h, kq, kr, ks, eR, kt, ku, b6, eS int32
	var eT, b7, kv, eU, kw, kx, b8, eV, eW, b9, ky, ca, kz, kA, eX, kB int32
	var kC, aV, eY, kD, kE, kF, eZ, kG, kH, aW, e0, kI, kJ, kK, kL, kM int32
	var G int32
	_, _ = ff, gg
	H = 0
	e1 = m.G0
	y = e1 - 16
	m.G0 = y
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e2 == 1 {
		G = H
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cb&4194304 != 0 {
		G = H
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = cb | 4194304
	cc = 0
	if g == cc {
		goto at
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	if fd == 1 {
		goto B
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(g)+50)))
	if fe&64 != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	ff = Fn5997(m, g, l0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
B:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+50)))
	if fh&128 != 0 {
		G = H
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	switch cf - 4 {
	case 0, 2:
		goto au
	default:
	}
	if ce == 5 {
		goto m
	}
	fi = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if fi == 45 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if ch == 0 {
		goto av
	}
	m.StepsLeft = b - 1
	fj = Fn5074(m, 8389517)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fl = Fn5088(m, fj, ch)
	a = m.M
	b = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ci = Fn5088(m, fl, 8389348)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if am == 0 {
		eZ = ci
		goto C
	}
	m.StepsLeft = b - 1
	fo = Fn5088(m, ci, am)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	aW = fo
aw:
	e0 = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3076, l1, cg, 8685949, aW, e0, e0)
	a = m.M
	b = m.StepsLeft
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	if aW == 0 {
		goto f
	}
	kJ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kJ].(func(*base.Module, int32))(m, aW)
	a = m.M
	b = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
f:
	kL = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = kL | 8388608
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = kM
h:
	m.G0 = y + 16
	m.StepsLeft = b
	return G
C:
	m.StepsLeft = b - 1
	kG = Fn5088(m, eZ, 8979373)
	a = m.M
	b = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	aW = kG
	goto aw
D:
	eY = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3076, l1, cc, 8685831, aV, eY, eY)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if aV == 0 {
		goto f
	}
	kE = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kE].(func(*base.Module, int32))(m, aV)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	goto f
E:
	m.StepsLeft = b - 1
	kB = Fn5088(m, eX, 8979373)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	aV = kB
	goto D
F:
	if ca == 0 {
		goto f
	}
	kz = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kz].(func(*base.Module, int32))(m, ca)
	a = m.M
	b = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	goto f
G:
	b9 = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3076, l1, b9, 8674027, eW, b9, b9)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	ca = eV
	goto F
H:
	eV = b8
	eW = b8
	goto G
I:
	m.StepsLeft = b - 1
	kw = Fn5088(m, eU, 8979373)
	a = m.M
	b = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	b8 = kw
	goto H
J:
	b7 = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3076, l1, b7, 8682208, eT, b7, b7)
	a = m.M
	b = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	ca = eS
	goto F
K:
	eS = b6
	eT = b6
	goto J
L:
	m.StepsLeft = b - 1
	kt = Fn5088(m, eR, 8979373)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	b6 = kt
	goto K
b:
	ks = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = ks | 8388608
	G = -1
	goto h
at:
	m.StepsLeft = b - 1
	e4 = Fn5074(m, 9017682)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	e6 = Fn5088(m, e4, 8687460)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	aX = Fn5088(m, e6, 9053335)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch e9 - 1 {
	case 0:
		goto ax
	case 1:
		cd = 1818
		goto M
	default:
	}
ay:
	if aX == 0 {
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[fb].(func(*base.Module, int32))(m, aX)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc == 0 {
		goto b
	}
a:
	m.StepsLeft = b
	return 0
M:
	Q = 0
	m.StepsLeft = b - 1
	Fn5871(m, l0, 2, cd, Q, Q, aX, 8686700, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto ay
ax:
	cd = 3069
	goto M
e:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if J == 0 {
		goto az
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if g9 == 1 {
		goto N
	}
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(J)+50)))
	if ha&64 != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	hb = Fn5997(m, J, l0)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if hb == -1 {
		goto b
	}
N:
	s = *(*int32)(unsafe.Add(a, uint32(J)+116))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if o == 0 {
		goto aA
	}
	cV = l1 + 84
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if hd&4 != 0 {
		goto aB
	}
	cW = 0
	m.StepsLeft = b - 1
	hi = Fn5923(m, l0, l1, cV, o, cW)
	a = m.M
	b = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi != -1 {
		X = cW
		goto t
	}
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8501074, 8499588)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if a5&4 != 0 {
		goto aC
	}
	cL = 1
	cM = a5 & cL
	gP = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if gP == cL {
		goto aD
	}
	if cM != 0 {
		goto aE
	}
aF:
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a6 == 0 {
		goto O
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if gQ != 8 {
		goto O
	}
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cO - 2 {
	case 0, 19, 20, 21, 22:
		goto aG
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		a7 = cN
		goto P
	case 2, 3, 12:
		A = 36
		goto j
	case 4, 5, 6:
		goto aH
	case 13:
		goto aI
	case 14:
		goto aJ
	case 15, 23:
		goto aK
	case 24:
		goto aL
	default:
	}
	if cO != 2000 {
		a7 = cN
		goto P
	}
aL:
	A = 20
j:
	gR = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	a7 = gR
P:
	V = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, 3091, a7, V, 8484904, V, V, V, V)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto e
Q:
	gK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cJ = 1
	m.StepsLeft = b - 1
	av = Fn5986(m, l0, gK, cJ, cJ)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	cK = Fn5990(m, l0, gM, 6, gN)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cK
	if cK == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = av
	z = av
	I = 1
	goto i
aM:
	a4 = 0
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3069, l1, a4, 8682594, gI, a4, a4)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto b
aN:
	cI = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3076, l1, cg, 8685949, am, cI, cI)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	goto f
m:
	if cf == 4 {
		goto aO
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if p != 0 {
		goto aP
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cG&1 != 0 {
		goto Q
	}
	cH = cG
aQ:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 1
	if cH&4 != 0 {
		goto e
	}
	gE = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = gG
	goto e
au:
	switch ce - 1 {
	case 0:
		goto aR
	default:
	case 3:
		goto R
	}
aS:
	fA = *(*int32)(unsafe.Add(a, uint32(i)+52))
	switch fA - 3 {
	case 0:
		goto aT
	case 1, 3:
		goto aU
	default:
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aq = fQ
u:
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if aq&4 != 0 {
		goto aV
	}
	if ar == 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	fY = Fn5074(m, 8389517)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f0 = Fn5088(m, fY, ar)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cx = Fn5088(m, f0, 8389348)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	if q == 0 {
		eR = cx
		goto L
	}
	m.StepsLeft = b - 1
	f3 = Fn5088(m, cx, q)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	b6 = f3
	goto K
av:
	if am != 0 {
		goto aN
	}
	eZ = 0
	goto C
R:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if fr&2 != 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if cj == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	ft = Fn5074(m, 8389517)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fv = Fn5088(m, ft, cj)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ck = Fn5088(m, fv, 8389348)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if an == 0 {
		eX = ck
		goto E
	}
	m.StepsLeft = b - 1
	fy = Fn5088(m, ck, an)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	aV = fy
	goto D
aR:
	fq = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if fq == 45 {
		goto aS
	}
	goto R
aX:
	if an == 0 {
		goto aY
	}
	aY = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3076, l1, aY, 8685831, an, aY, aY)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto f
aY:
	eX = 0
	goto E
aU:
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if f5 == 0 {
		goto aM
	}
	goto m
aT:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ao&4 == 0 {
		aq = ao
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if R == 0 {
		goto v
	}
	fB = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if fB == 0 {
		goto v
	}
	cl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if cl == 0 {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 2 < uint32(fC-6) {
		aq = ao
		goto u
	}
	ap = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aZ == 0 {
		T = ap
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if fD == 0 {
		T = ap
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if cm == 0 {
		T = ap
		goto n
	}
	S = cm
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cn = fF - 2
	if base.B2i32(cn == 0)|base.B2i32(cn == 12) != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	fH = Fn6002(m, S)
	a = m.M
	b = m.StepsLeft
	a0 = base.B2i32(fH == 0)
a1:
	co = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if co == 7 {
		goto a2
	}
	if a0 == 0 {
		goto S
	}
	T = 0
n:
	cq = T
a3:
	if cq == 0 {
		aq = ao
		goto u
	}
v:
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if fI != 0 {
		goto m
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = cr
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+112))
	fK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	fL = Fn5877(m, y+12, fJ, fK)
	a = m.M
	b = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cs = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3076, l1, cr, 8682076, fL, cs, cs)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ct == 0 {
		goto f
	}
	fO = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[fO].(func(*base.Module, int32))(m, ct)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	goto f
a4:
	cq = base.B2i32(co != 7)
	goto a3
a0:
	fG = *(*int32)(unsafe.Add(a, uint32(S)+16))
	a0 = base.B2i32(fG != 0)
	goto a1
S:
	cp = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if cp != 0 {
		S = cp
		goto aZ
	}
	goto a4
a2:
	if a0 == 0 {
		T = ap
		goto n
	}
	goto S
aV:
	if ar == 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	fR = Fn5074(m, 8389517)
	a = m.M
	b = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fT = Fn5088(m, fR, ar)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	cv = Fn5088(m, fT, 8389348)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if q == 0 {
		eU = cv
		goto I
	}
	m.StepsLeft = b - 1
	fW = Fn5088(m, cv, q)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	b8 = fW
	goto H
a5:
	cu = 0
	if q != 0 {
		eV = cu
		eW = q
		goto G
	}
	eU = cu
	goto I
aW:
	cw = 0
	if q != 0 {
		eS = cw
		eT = q
		goto J
	}
	eR = cw
	goto L
aO:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if as != 5 {
		goto a6
	}
a7:
	at = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if at == 0 {
		goto T
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if f7&4 == 0 {
		goto T
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if cy != 0 {
		goto a8
	}
	U = at
a9:
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cz = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	r = Fn5973(m, l0, f8, 4, cz, f9, ga, cz)
	a = m.M
	b = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(r)+96)) = gd
	*(*int32)(unsafe.Add(a, uint32(r))) = 4
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = r
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = cA
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = cA
	ge = *(*int32)(unsafe.Add(a, uint32(U)))
	if ge == 1 {
		goto U
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(U)+50)))
	if gf&64 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	gg = Fn5997(m, U, l0)
	a = m.M
	b = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
U:
	m.StepsLeft = b - 1
	gi = Fn5924(m, l0, r)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	if gi == -1 {
		goto b
	}
	m.StepsLeft = b - 1
	gk = Fn5926(m, l0, r)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	switch gk + 1 {
	case 0:
		goto b
	case 1:
		goto e
	default:
		goto f
	}
o:
	switch as - 1 {
	case 0:
		goto ba
	default:
	case 3:
		goto V
	}
W:
	a3 = 0
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3069, l1, a3, 8675503, gz, a3, a3)
	a = m.M
	b = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto b
a6:
	f6 = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if f6 != 45 {
		goto o
	}
	goto a7
T:
	if as != 5 {
		goto bb
	}
bc:
	gn = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if gn != 3 {
		goto X
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if gp&4 == 0 {
		goto X
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if cB != 0 {
		goto bd
	}
be:
	a1 = 0
	gr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3069, l1, a1, 8987365, gr, a1, a1)
	a = m.M
	b = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = 0
	U = cy
	goto a9
bb:
	gm = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if gm != 45 {
		goto o
	}
	goto bc
X:
	if as != 5 {
		goto bf
	}
bg:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if gu&2 == 0 {
		goto o
	}
	if at == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = at
	goto e
bd:
	gq = *(*int32)(unsafe.Add(a, uint32(cB)+64))
	if gq != 0 {
		goto e
	}
	goto be
bf:
	gt = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if gt != 45 {
		goto o
	}
	goto bg
bh:
	a2 = 0
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.StepsLeft = b - 1
	Fn5896(m, l0, 3069, l1, a2, 8682748, gv, a2, a2)
	a = m.M
	b = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	goto b
V:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if gy&2 == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = g
	goto e
ba:
	gx = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if gx == 45 {
		goto W
	}
	goto V
aP:
	au = 0
	gB = *(*int32)(unsafe.Add(a, uint32(p)))
	if gB != 25 {
		z = p
		I = au
		goto i
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	switch cD - 6 {
	case 0, 2:
	case 1:
		goto bi
	default:
		z = p
		I = au
		goto i
	}
bj:
	gD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	if gD != 0 {
		z = p
		I = au
		goto i
	}
	cE = 1
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cF&cE == 0 {
		cH = cF
		goto aQ
	}
	if cD == 6 {
		z = p
		I = cE
		goto i
	}
	goto Q
bi:
	gC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if gC != 0 {
		z = p
		I = au
		goto i
	}
	goto bj
aC:
	if a5&1 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 3
	goto e
aD:
	if cM == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 3
	goto e
aE:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 3
	goto aF
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if a8 == 0 {
		goto Y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if cP == 0 {
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if gT != 8 {
		goto Z
	}
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cR - 2 {
	case 0, 19, 20, 21, 22:
		goto bk
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		a9 = cQ
		goto aa
	case 2, 3, 12:
		B = 36
		goto k
	case 4, 5, 6:
		goto bl
	case 13:
		goto bm
	case 14:
		goto bn
	case 15, 23:
		goto bo
	case 24:
		goto bp
	default:
	}
	if cR != 2000 {
		a9 = cQ
		goto aa
	}
bp:
	B = 20
k:
	gU = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	a9 = gU
aa:
	W = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, 3091, a9, W, 8484645, W, W, W, W)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto e
aJ:
	A = 32
	goto j
aH:
	A = 16
	goto j
aK:
	A = 24
	goto j
aG:
	A = 12
	goto j
aI:
	A = 52
	goto j
Y:
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a8
	goto e
Z:
	if I != 0 {
		goto Y
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cS = 1
	m.StepsLeft = b - 1
	aw = Fn5986(m, l0, gW, cS, cS)
	a = m.M
	b = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b - 1
	cT = Fn5990(m, l0, gY, 6, gZ)
	a = m.M
	b = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = cT
	if cT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aw
	g1 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+28))
	g2 = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(cU)+20))
	m.StepsLeft = b - 1
	ax = Fn5986(m, l0, g1, g2, g3)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(g5)+12)) = ax
	if ax == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = z
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+12))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = g7
	goto e
bn:
	B = 32
	goto k
bl:
	B = 16
	goto k
bo:
	B = 24
	goto k
bk:
	B = 12
	goto k
bm:
	B = 52
	goto k
az:
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8501074, 8684822)
	a = m.M
	b = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	goto b
t:
	if s == 0 {
		ad = o
		goto w
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if hm&4 == 0 {
		goto bq
	}
	if o != 0 {
		goto br
	}
	bf = 0
bs:
	hB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if hB <= 0 {
		ad = o
		goto w
	}
	K = o
	bg = H
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = *(*int32)(unsafe.Add(a, uint32(s)))
	bh = *(*int32)(unsafe.Add(a, uint32(hC+bg<<2)))
	if X == 0 {
		goto ab
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if c8 <= 0 {
		goto ab
	}
	hD = *(*int32)(unsafe.Add(a, uint32(X)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	bi = hD
	da = c8
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(bi)))
	hF = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if hF == hE {
		goto bv
	}
bw:
	dc = da - 1
	if dc != 0 {
		bi = bi + 4
		da = dc
		goto bu
	}
ab:
	if base.B2i32(bf <= 0) == 0 {
		goto bx
	}
by:
	if K == 0 {
		goto bz
	}
	l = K
bA:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dh < ab {
		goto bB
	}
	if ab <= 0 {
		goto bC
	}
	if 536870911 < uint32(ab) {
		goto ac
	}
	di = 1
	bk = int32(uint32(ab+di)>>(uint(di)%32)) + ab
bD:
	hR = *(*int32)(unsafe.Add(a, uint32(l)))
	hS = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	bl = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, hR, bk<<2)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if bl == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	hU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = hU
	dj = bl
bE:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bm + 1
	*(*int32)(unsafe.Add(a, uint32(dj+bm<<2))) = bh
	ac = l
x:
	dk = bg + 1
	hX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dk < hX {
		K = ac
		bg = dk
		goto bt
	}
	ad = ac
w:
	if ad == 0 {
		goto ad
	}
	aC = ad
bF:
	hY = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if hY != 0 {
		goto ad
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dl != 0 {
		goto bG
	}
bH:
	h1 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[h1].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
ad:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if h3&2 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if t == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = t
c:
	iT = m.G0
	j = iT - 16
	m.G0 = j
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bN == 0 {
		goto y
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bN)))
	switch iU - 1 {
	case 0:
		goto bJ
	default:
	case 3:
		goto ae
	}
y:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if e == 0 {
		goto af
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if u < 2 {
		goto af
	}
	dW = u << 2
	v = u
	aG = dW
	bO = dW - 8
	ai = u - 1
	aH = 0 - u
	aj = H
	w = H
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = aj - u
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	dZ = 1
	L = v - dZ
	aI = *(*int32)(unsafe.Add(a, uint32(dY+L<<2)))
	if v == dZ {
		goto bL
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	d0 = ai
	bQ = dY + bO
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(i0)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if iZ != i1 {
		goto ag
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bP)+56))
	i3 = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if i2 != i3 {
		goto ag
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d2
	m.StepsLeft = b - 1
	i4 = Fn5912(m, j+12, aI)
	a = m.M
	b = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	bR = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, 3087, d2, l1, 8517704, i4, bR, bR, bR)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if d3 != 0 {
		goto bN
	}
bO:
	i9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if i9 == 0 {
		goto ah
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E < v {
		goto ah
	}
	if v == E {
		bW = L
		goto ai
	}
	if (E+dX)&3 != 0 {
		goto bP
	}
	bU = L
bQ:
	d8 = E - 1
	if 4294967292 < uint32(u-(E+aj)) {
		bW = d8
		goto ai
	}
	d9 = bU ^ -1 + E
	N = bU << 2
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = *(*int32)(unsafe.Add(a, uint32(e)))
	ea = jc + N
	bV = 4
	jd = *(*int32)(unsafe.Add(a, uint32(ea+bV)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = jd
	je = *(*int32)(unsafe.Add(a, uint32(e)))
	eb = je + N
	ec = 8
	jf = *(*int32)(unsafe.Add(a, uint32(eb+ec)))
	*(*int32)(unsafe.Add(a, uint32(eb+bV))) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(e)))
	ed = jg + N
	ee = 12
	jh = *(*int32)(unsafe.Add(a, uint32(ed+ee)))
	*(*int32)(unsafe.Add(a, uint32(ed+ec))) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(e)))
	ef = ji + N
	eg = 16
	jj = *(*int32)(unsafe.Add(a, uint32(ef+eg)))
	*(*int32)(unsafe.Add(a, uint32(ef+ee))) = jj
	eh = d9 - bV
	if eh != 0 {
		d9 = eh
		N = N + eg
		goto bR
	}
	bW = d8
ai:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bW
	F = w
l:
	aK = 1
	eD = 4
	if aK < v {
		v = L
		aG = aG - eD
		bO = bO - eD
		ai = ai - aK
		aH = aH + aK
		aj = aj + aK
		w = F
		goto bK
	}
af:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if jB&2 != 0 {
		goto bS
	}
	if eE == 5 {
		goto aj
	}
	jK = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if jK == 45 {
		goto aj
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aN = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, 1787, jL, l1, 8682326, aN, aN, aN, aN)
	a = m.M
	b = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
g:
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = kp
d:
	m.G0 = j + 16
	switch h + 1 {
	case 0:
		goto b
	case 1:
		goto bT
	default:
		goto f
	}
aA:
	X = 0
	goto t
bU:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	hl = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	if hl != 0 {
		goto bV
	}
	cY = 0
bW:
	X = cY
	goto t
aB:
	he = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	m.StepsLeft = b - 1
	hf = Fn5923(m, l0, l1, cV, o, he)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	if hf != -1 {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn5868(m, l0, 8501074, 8499588)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto b
bV:
	cY = cX
	goto bW
bq:
	hn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if hn <= 0 {
		ad = o
		goto w
	}
	cZ = 0
	ba = cZ
	c0 = cZ
	bb = o
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = *(*int32)(unsafe.Add(a, uint32(s)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho+ba)))
	if bb == 0 {
		goto bY
	}
	k = bb
bZ:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if c1 < Z {
		goto b0
	}
	if Z <= 0 {
		goto b1
	}
	if 536870911 < uint32(Z) {
		goto ak
	}
	c5 = 1
	bc = int32(uint32(Z+c5)>>(uint(c5)%32)) + Z
b2:
	hu = *(*int32)(unsafe.Add(a, uint32(k)))
	hv = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	bd = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, hu, bc<<2)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if bd == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	hx = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = hx
	c6 = bd
b3:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = be + 1
	*(*int32)(unsafe.Add(a, uint32(c6+be<<2))) = hp
b4:
	c7 = c0 + 1
	hz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c7 < hz {
		ba = ba + 4
		c0 = c7
		bb = k
		goto bX
	}
	aC = k
	goto bF
bY:
	hq = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	Y = m.T0[hq].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if Y != 0 {
		*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(Y))) = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+116)) = Y
		k = Y
		goto bZ
	}
	ay = 0
	m.StepsLeft = b - 1
	Fn5532(m, ay, ay, ay, 16, ay)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
	goto b
ak:
	az = 0
	m.StepsLeft = b - 1
	Fn5532(m, az, az, az, 16, az)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	goto b4
b0:
	ht = *(*int32)(unsafe.Add(a, uint32(k)))
	be = c1
	c6 = ht
	goto b3
b1:
	c2 = 1
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c3 <= c2 {
		goto b5
	}
	c4 = c3
b6:
	bc = c4
	goto b2
b5:
	c4 = c2
	goto b6
br:
	hA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = hA
	goto bs
bv:
	hG = *(*int32)(unsafe.Add(a, uint32(c9)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(db)+12))
	if hG == hH {
		ac = K
		goto x
	}
	goto bw
bx:
	hI = *(*int32)(unsafe.Add(a, uint32(K)))
	dd = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	bj = hI
	de = bf
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bj)))
	df = *(*int32)(unsafe.Add(a, uint32(hK)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(df)+8))
	if hL == hJ {
		goto b8
	}
b9:
	dg = de - 1
	if dg != 0 {
		bj = bj + 4
		de = dg
		goto b7
	}
	goto by
b8:
	hM = *(*int32)(unsafe.Add(a, uint32(dd)+56))
	hN = *(*int32)(unsafe.Add(a, uint32(df)+56))
	if hM == hN {
		ac = K
		goto x
	}
	goto b9
ac:
	aB = 0
	m.StepsLeft = b - 1
	Fn5532(m, aB, aB, aB, 16, aB)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	ac = l
	goto x
ca:
	aA = 0
	m.StepsLeft = b - 1
	Fn5532(m, aA, aA, aA, 16, aA)
	a = m.M
	b = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = 0
	goto b
bz:
	hO = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	aa = m.T0[hO].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if aa == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = aa
	l = aa
	goto bA
bB:
	hQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = dh
	dj = hQ
	goto bE
bC:
	bk = 2
	goto bD
bG:
	hZ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[hZ].(func(*base.Module, int32))(m, dl)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	goto bH
bI:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if dm == h4 {
		goto cb
	}
	if dm != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	ds = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ds != 0 {
		goto cc
	}
cd:
	du = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if du == 0 {
		goto c
	}
	ib = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[ib].(func(*base.Module, int32))(m, du)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto c
p:
	br = 0
	if base.B2i32(d == br)|base.B2i32(C == br) == br {
		goto ce
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)+36))
	n = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if n == 0 {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if D == 0 {
		goto al
	}
	ip = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dA == ip {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto c
cb:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dn = 0
	C = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if base.B2i32(d == dn) == base.B2i32(C != dn) {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	do = 0
	dp = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if base.B2i32(bn == do) == base.B2i32(dp != do) {
		goto p
	}
	if bn != 0 {
		goto cf
	}
cg:
	if d == 0 {
		goto c
	}
	bo = d
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = t + 32
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(dq)))
	if bp == 0 {
		goto p
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if h7 != h8 {
		dq = bp
		goto ci
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dr != 0 {
		bo = dr
		goto ch
	}
	goto c
cf:
	h5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if h5 != h6 {
		goto p
	}
	goto cg
cc:
	bq = ds
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bq)))
	h9 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[h9].(func(*base.Module, int32))(m, bq)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if dt != 0 {
		bq = dt
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto cd
ce:
	aD = C
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	id = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bs = d
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if id == ie {
		goto cm
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dv != 0 {
		bs = dv
		goto cl
	}
	ig = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ae = m.T0[ig].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if ae == 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae))) = in
	io = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = io
cm:
	dz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dz != 0 {
		aD = dz
		goto ck
	}
	goto c
cn:
	bt = 0
	if l0 != 0 {
		goto co
	}
	dw = bt
	dx = bt
	dy = bt
cp:
	m.StepsLeft = b - 1
	Fn5532(m, dx, dw, dy, 16, 0)
	a = m.M
	b = m.StepsLeft
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto b
co:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ii + 1
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	il = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dw = il
	dx = ik
	dy = ij
	goto cp
am:
	bI = dR
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if iK == 0 {
		goto cr
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dT != 0 {
		bI = dT
		goto cq
	}
	if n != 0 {
		goto c
	}
	if d != 0 {
		goto cs
	}
ct:
	m.StepsLeft = b - 1
	bM = Fn5995(m, l0)
	a = m.M
	b = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bM
	if bM == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 0
	goto c
cu:
	if d != 0 {
		goto cv
	}
	dQ = C
cw:
	dR = dQ
	goto am
an:
	dE = 0
	dF = dE
	bw = dE
	bx = dC
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if dG == 0 {
		goto cy
	}
	it = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	if dG == it {
		goto cz
	}
	dH = bw
cA:
	aE = dF
	aF = dH
cB:
	by = 0
	if base.B2i32(aF == by)|base.B2i32(aE == by) == by {
		goto cC
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dJ != 0 {
		dF = aE
		bw = aF
		bx = dJ
		goto cx
	}
	af = aE
	ag = aF
cD:
	bz = 0
	if base.B2i32(ag == bz)|base.B2i32(af == bz) == bz {
		goto cE
	}
	dL = 0
	if base.B2i32(ag == dL)|af == dL {
		goto cF
	}
	dO = 0
	if ag|base.B2i32(af == dO) == dO {
		goto cG
	}
	if af|(ag|n) != 0 {
		goto c
	}
	if d != 0 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	bH = Fn5995(m, l0)
	a = m.M
	b = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bH
	if bH == 0 {
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(t)+36))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+4))
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = iJ
	goto c
ao:
	dC = d
	dD = D
	goto an
cJ:
	if d == 0 {
		dC = C
		dD = n
		goto an
	}
	goto ao
z:
	bu = 0
	if base.B2i32(D == bu)|base.B2i32(d == bu) == bu {
		goto cK
	}
cL:
	bv = 0
	if base.B2i32(n == bv)|base.B2i32(C == bv) == bv {
		goto cM
	}
cN:
	dB = 0
	if base.B2i32(D == dB)|base.B2i32(d == dB) != 0 {
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if is == 0 {
		dR = d
		goto am
	}
	goto c
al:
	if C == 0 {
		goto z
	}
	if dA != 0 {
		goto cJ
	}
	goto z
cK:
	iq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if iq != 0 {
		goto ao
	}
	goto cL
cM:
	ir = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ir == 0 {
		goto cu
	}
	goto cN
cy:
	aE = 1
	aF = bw
	goto cB
cz:
	dH = 1
	goto cA
cC:
	dI = 1
	af = dI
	ag = dI
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	if d != 0 {
		goto cO
	}
	bB = n
cP:
	if bB == 0 {
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[ix].(func(*base.Module, int32))(m, bB)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto c
cO:
	bA = d
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	iu = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[iu].(func(*base.Module, int32))(m, bA)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	if dK != 0 {
		bA = dK
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	iw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bB = iw
	goto cP
cF:
	if d != 0 {
		goto cR
	}
	bD = n
cS:
	if bD == 0 {
		goto cT
	}
	dN = bD
cU:
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = 0
	goto c
cR:
	bC = d
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bC)))
	iz = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[iz].(func(*base.Module, int32))(m, bC)
	a = m.M
	b = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if dM != 0 {
		bC = dM
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = iB
	goto cS
cT:
	m.StepsLeft = b - 1
	bE = Fn5995(m, l0)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bE
	if bE == 0 {
		goto b
	}
	dN = bE
	goto cU
cG:
	iD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	bF = 0
	m.StepsLeft = b - 1
	Fn5887(m, l0, iD, 1794, 2, bF, bF, bF, 9052158, y)
	a = m.M
	b = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto c
cH:
	bG = d
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = *(*int32)(unsafe.Add(a, uint32(bG)))
	iF = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[iF].(func(*base.Module, int32))(m, bG)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if dP != 0 {
		bG = dP
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto cI
cv:
	dQ = d
	goto cw
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	if d != 0 {
		goto cX
	}
	bK = n
cY:
	if bK == 0 {
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[iO].(func(*base.Module, int32))(m, bK)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	goto c
cX:
	bJ = d
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	iL = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[iL].(func(*base.Module, int32))(m, bJ)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if dS != 0 {
		bJ = dS
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	iN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bK = iN
	goto cY
cs:
	bL = d
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bL)))
	iQ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[iQ].(func(*base.Module, int32))(m, bL)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	if dU != 0 {
		bL = dU
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto ct
ae:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if iW&2 != 0 {
		goto y
	}
	dV = 3076
	ah = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, dV, ah, l1, 8992837, ah, ah, ah, ah)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	h = dV
	goto d
bJ:
	iV = *(*int32)(unsafe.Add(a, uint32(bN)+88))
	if iV == 45 {
		goto y
	}
	goto ae
ap:
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+48))
	if ek == 0 {
		F = w
		goto l
	}
	aJ = ek
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if el == 5 {
		F = w
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aJ)+88))
	if bX == 45 {
		F = w
		goto l
	}
	if el == 1 {
		goto c2
	}
c3:
	em = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if em != 0 {
		aJ = em
		goto c1
	}
	F = w
	goto l
bL:
	iY = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	ej = iY
	goto ap
c4:
	ej = bP
	goto ap
ag:
	ei = d0 - 1
	if 0 < ei {
		d0 = ei
		bQ = bQ - 4
		goto bM
	}
	goto c4
bN:
	i7 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[i7].(func(*base.Module, int32))(m, d3)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	goto bO
ah:
	h = -1
	goto d
bP:
	d4 = 0
	d5 = d4
	bS = aG
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(e)))
	d6 = ja + bS
	d7 = 4
	jb = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6-d7))) = jb
	bT = d5 - 1
	if d4-(E+aH)&3 != bT {
		d5 = bT
		bS = bS + d7
		goto c5
	}
	bU = ai - bT
	goto bQ
c6:
	if w == 0 {
		goto A
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = en
	m.StepsLeft = b - 1
	jk = Fn5912(m, j+12, aI)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	bY = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, 3087, en, l1, 8437115, jk, bY, bY, bY)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eo != 0 {
		goto c7
	}
c8:
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if ep == 0 {
		goto aq
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x < v {
		goto aq
	}
	if x == 1 {
		goto c9
	}
	if v != x {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
A:
	F = 1
	goto l
c2:
	if bX == 23 {
		goto c6
	}
	if bX == 46 {
		F = w
		goto l
	}
	goto c3
c7:
	jn = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[jn].(func(*base.Module, int32))(m, eo)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto c8
aq:
	h = -1
	goto d
c9:
	jp = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[jp].(func(*base.Module, int32))(m, ep)
	a = m.M
	b = m.StepsLeft
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto A
da:
	if (x+dX)&3 != 0 {
		goto db
	}
	b1 = L
dc:
	if uint32(u-(x+aj)) <= 4294967292 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x - 1
	goto A
db:
	eq = 0
	er = eq
	bZ = aG
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = *(*int32)(unsafe.Add(a, uint32(e)))
	es = jr + bZ
	et = 4
	js = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es-et))) = js
	b0 = er - 1
	if eq-(x+aH)&3 != b0 {
		er = b0
		bZ = bZ + et
		goto df
	}
	b1 = ai - b0
	goto dc
dd:
	eu = b1 ^ -1 + x
	O = b1 << 2
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = *(*int32)(unsafe.Add(a, uint32(e)))
	ev = jt + O
	b2 = 4
	ju = *(*int32)(unsafe.Add(a, uint32(ev+b2)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(e)))
	ew = jv + O
	ex = 8
	jw = *(*int32)(unsafe.Add(a, uint32(ew+ex)))
	*(*int32)(unsafe.Add(a, uint32(ew+b2))) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(e)))
	ey = jx + O
	ez = 12
	jy = *(*int32)(unsafe.Add(a, uint32(ey+ez)))
	*(*int32)(unsafe.Add(a, uint32(ey+ex))) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(e)))
	eA = jz + O
	eB = 16
	jA = *(*int32)(unsafe.Add(a, uint32(eA+eB)))
	*(*int32)(unsafe.Add(a, uint32(eA+ez))) = jA
	eC = eu - b2
	if eC != 0 {
		eu = eC
		O = O + eB
		goto dg
	}
	goto de
dh:
	h = 0
	goto d
bS:
	if eE != 5 {
		goto di
	}
dj:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	if jD&2 != 0 {
		goto ar
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if eF == 0 {
		goto as
	}
	jE = *(*int32)(unsafe.Add(a, uint32(f)+104))
	if eF != jE {
		goto as
	}
	h = 0
	goto d
q:
	eI = 3063
	aM = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, eI, l1, aM, aL, aM, aM, aM)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	h = eI
	goto d
ar:
	aL = 8992776
	goto q
dk:
	jH = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	if f != jH {
		aL = 8684835
		goto q
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	if jI&2 == 0 {
		goto dh
	}
	goto ar
di:
	jC = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if jC != 45 {
		goto dk
	}
	goto dj
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if b3 != 1 {
		goto dl
	}
	jF = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if jF == 1 {
		h = 0
		goto d
	}
dl:
	jG = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if jG == 0 {
		aL = 8701434
		goto q
	}
	eG = 0
	eH = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if eH == 1 {
		h = eG
		goto d
	}
	if base.B2i32(b3&-2 != 2)|base.B2i32(eH != b3) != 0 {
		aL = 8989740
		goto q
	}
	h = eG
	goto d
aj:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	if jN&4 != 0 {
		goto dm
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	jR = *(*int32)(unsafe.Add(a, uint32(f)+116))
	jS = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	jT = *(*int32)(unsafe.Add(a, uint32(f)+84))
	m.StepsLeft = b - 1
	jU = Fn6001(m, l0, 0, l1, f, jQ, jR, jS, jT)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU == -1 {
		h = -1
		goto d
	}
	jW = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if jW == 45 {
		goto dn
	}
	P = 0
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	switch jX - 1 {
	case 0:
		goto do
	case 1:
		h = P
		goto d
	case 2:
		goto dp
	case 3, 5:
		goto dq
	default:
	}
	aU = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1787, l1, aU, 8684740, aU, aU, aU)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto g
dm:
	jO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aO = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, 1787, jO, l1, 8992583, aO, aO, aO, aO)
	a = m.M
	b = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	goto g
dn:
	h = 0
	goto d
dp:
	km = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if km == 3 {
		h = P
		goto d
	}
	aT = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1787, l1, aT, 8993427, aT, aT, aT)
	a = m.M
	b = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	goto g
do:
	kh = *(*int32)(unsafe.Add(a, uint32(f)+52))
	switch kh - 1 {
	case 0:
		h = P
		goto d
	case 1, 2:
		goto dr
	default:
	}
ds:
	aS = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1787, l1, aS, 8701221, aS, aS, aS)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto g
dq:
	jY = *(*int32)(unsafe.Add(a, uint32(f)+52))
	switch jY - 3 {
	case 0:
		goto dt
	case 1, 3:
		goto du
	default:
	}
dv:
	aQ = 0
	m.StepsLeft = b - 1
	Fn5896(m, l0, 1787, l1, aQ, 8701334, aQ, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto g
dt:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b4 = 1
	if aP == 0 {
		ak = b4
		goto r
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if kd == 0 {
		ak = b4
		goto r
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if eP == 0 {
		ak = b4
		goto r
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 2 < uint32(ke-6) {
		ak = 0
		goto r
	}
	m.StepsLeft = b - 1
	kf = Fn6002(m, aP)
	a = m.M
	b = m.StepsLeft
	ak = kf
r:
	if ak != 0 {
		h = P
		goto d
	}
	goto dv
du:
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	j0 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	m.StepsLeft = b - 1
	eJ = Fn5998(m, l0, jZ, j0, 0)
	a = m.M
	b = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	if eJ == 0 {
		h = P
		goto d
	}
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eK
	eL = -1
	if eJ == eL {
		h = eL
		goto d
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	m.StepsLeft = b - 1
	j3 = Fn5912(m, j+12, j2)
	a = m.M
	b = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	m.StepsLeft = b - 1
	j6 = Fn5912(m, j+8, j5)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	eM = 0
	m.StepsLeft = b - 1
	Fn5870(m, l0, 1787, 0, l1, 8514975, j3, j6, eM, eM)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eN != 0 {
		goto dw
	}
dx:
	eO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eO == 0 {
		goto g
	}
	kb = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[kb].(func(*base.Module, int32))(m, eO)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto g
dw:
	j9 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[j9].(func(*base.Module, int32))(m, eN)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto dx
dr:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	b5 = 1
	if aR == 0 {
		al = b5
		goto s
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if ki == 0 {
		al = b5
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if eQ == 0 {
		al = b5
		goto s
	}
	kj = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 2 < uint32(kj-6) {
		al = 0
		goto s
	}
	m.StepsLeft = b - 1
	kk = Fn6002(m, aR)
	a = m.M
	b = m.StepsLeft
	al = kk
s:
	if al != 0 {
		h = P
		goto d
	}
	goto ds
bT:
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e3 == kq {
		G = 0
		goto h
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = kr
	goto h
}
func Fn5997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, k, l, n, f, o, p, g, e, q, r, s, h, t int32
	var u, v, w, x, c int32
	d = 0
	if l0 == d {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(l1)))
	if i != 1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h == 1 {
		c = d
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+50)))
	if t&64 != 0 {
		c = d
		goto b
	}
	switch h - 4 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = d
	}
b:
	m.StepsLeft = a
	return c
d:
	m.StepsLeft = a - 1
	j = Fn5074(m, 9017682)
	b = m.M
	a = m.StepsLeft
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	l = Fn5088(m, j, 8420020)
	b = m.M
	a = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	f = Fn5088(m, l, 9053335)
	b = m.M
	a = m.StepsLeft
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(l1)))
	switch p - 1 {
	case 0:
		goto g
	case 1:
		g = 1818
		goto c
	default:
	}
h:
	if f == 0 {
		c = -1
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[0]))
	m.StepsLeft = a - 1
	m.T0[r].(func(*base.Module, int32))(m, f)
	b = m.M
	a = m.StepsLeft
	s = m.ExcPending
	if s == 0 {
		m.StepsLeft = a
		return -1
	}
a:
	m.StepsLeft = a
	return 0
c:
	e = 0
	m.StepsLeft = a - 1
	Fn5871(m, l1, 2, g, e, e, f, 8555432, e, e, e)
	b = m.M
	a = m.StepsLeft
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto h
g:
	g = 3069
	goto c
e:
	m.StepsLeft = a - 1
	w = Fn5926(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto b
f:
	m.StepsLeft = a - 1
	u = Fn5927(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	m.StepsLeft = a
	return u
}
func Fn5998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, l, n, o, p, q, r, h, c, s, t, u, v, w, x int32
	var y, z, A, i, f, e, B, C, D, E, F, g, G, H, d int32
	if l1 == l2 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 1 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if k&64 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn5997(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		d = -1
		goto b
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 1 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+50)))
	if p&64 != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	q = Fn5997(m, l2, l0)
	a = m.M
	b = m.StepsLeft
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		d = -1
		goto b
	}
e:
	h = 3031
	if l3&1 != 0 {
		d = h
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if c != 0 {
		goto h
	}
i:
	if l2 == c {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == 1 {
		goto j
	}
k:
	m.StepsLeft = b - 1
	v = Fn5998(m, l0, c, l2, l3)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto c
	}
l:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if x != 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if y != 46 {
		goto f
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	if z&192 != 0 {
		goto c
	}
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if A&128 == 0 {
		goto m
	}
	i = l2 + 92
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	if f == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == 1 {
		g = e
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+50)))
	if C&64 != 0 {
		g = e
		goto g
	}
	m.StepsLeft = b - 1
	D = Fn5997(m, e, l0)
	a = m.M
	b = m.StepsLeft
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == -1 {
		d = -1
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = F
g:
	m.StepsLeft = b - 1
	G = Fn5998(m, l0, l1, g, l3)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		i = f
		goto n
	}
c:
	d = 0
b:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b
	return 0
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if s&4 != 0 {
		d = h
		goto b
	}
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if u == 45 {
		goto l
	}
	goto k
m:
	m.StepsLeft = b
	return 3032
o:
	m.StepsLeft = b
	return 3032
}
func Fn6001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, a6, c, a7, s, u, a8, h, aa, a9, v, ba, w, ab, x, y int32
	var bb, bc, bd, be, bf, z, ac, i, bg, A, bh, bi, ad, bj, ae, bk int32
	var bl, bm, bn, bo, bp, n, af, j, bq, B, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, ag, bC, bD, ah, bE, bF, ai, bG, bH, aj, bI int32
	var bJ, k, ak, C, D, E, F, al, bK, am, o, an, ao, G, H, I int32
	var ap, bL, aq, p, J, ar, l, bM, K, bN, bO, as, bP, at, bQ, bR int32
	var au, bS, av, aw, L, N, bT, O, bU, ax, bV, ay, bW, P, az, bX int32
	var aA, bY, bZ, b0, aB, Q, b1, b2, b3, b4, b5, aC, b6, b7, aD, b8 int32
	var b9, ca, t, aE, q, aF, R, cb, aG, aH, d, aI, aJ, S, cc, aK int32
	var aL, e, aM, cd, ce, cf, aN, cg, ch, ci, aO, aP, cj, ck, T, cl int32
	var U, aQ, V, cm, cn, aR, aS, co, W, cp, aT, aU, aV, X, cq, aW int32
	var aX, f, aY, cr, cs, ct, aZ, cu, cv, Y, cw, cx, cy, a0, cz, cA int32
	var a1, a2, g, a3, a4, cB, cC, cD, a5, cE, cF, cG, r int32
	Z = 0
	a6 = m.G0
	c = a6 - 16
	m.G0 = c
	if l4 == Z {
		goto r
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if a7 <= 0 {
		goto r
	}
	if l1 != 0 {
		goto B
	}
	s = 8676084
C:
	u = Z
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = *(*int32)(unsafe.Add(a, uint32(a8+u<<2)))
	if l5 == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if aa <= 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = a9
	ab = aa
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ba != bb {
		goto s
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)+56))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if bc != bd {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if be != 2 {
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bf != 1 {
		goto t
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ac - 2 {
	case 0, 19, 20, 21, 22:
		goto F
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		A = z
		goto u
	case 2, 3, 12:
		i = 36
		goto g
	case 4, 5, 6:
		goto G
	case 13:
		goto H
	case 14:
		goto I
	case 15, 23:
		goto J
	case 24:
		goto K
	default:
	}
	if ac != 2000 {
		A = z
		goto u
	}
K:
	i = 20
g:
	bg = *(*int32)(unsafe.Add(a, uint32(l2+i)))
	A = bg
u:
	m.StepsLeft = b - 1
	bh = Fn5912(m, c+12, l3)
	a = m.M
	b = m.StepsLeft
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ad = 0
	m.StepsLeft = b - 1
	Fn6008(m, l0, 1788, A, l2, h, 8515659, s, bh, ad, ad)
	a = m.M
	b = m.StepsLeft
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32))(m, ae)
	a = m.M
	b = m.StepsLeft
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
f:
	au = u + 1
	bS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if au < bS {
		u = au
		goto D
	}
r:
	if l5 == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if av <= 0 {
		goto v
	}
	if l1 != 0 {
		goto L
	}
	aw = 8676084
M:
	L = 0
	N = av
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l5)))
	O = *(*int32)(unsafe.Add(a, uint32(bT+L<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if bU != 1 {
		t = N
		goto w
	}
	if l4 == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if ax <= 0 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l4)))
	ay = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	P = bV
	az = ax
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	aA = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if bW == bY {
		goto P
	}
Q:
	aB = az - 1
	if aB != 0 {
		P = P + 4
		az = aB
		goto O
	}
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	m.StepsLeft = b - 1
	b1 = Fn5912(m, c+12, O)
	a = m.M
	b = m.StepsLeft
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	b3 = Fn5912(m, c+8, l3)
	a = m.M
	b = m.StepsLeft
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5870(m, l0, 1791, Q, l2, 8641698, b1, aw, b3, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aC != 0 {
		goto R
	}
S:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD != 0 {
		goto T
	}
U:
	ca = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	t = ca
w:
	aE = L + 1
	if aE < t {
		L = aE
		N = t
		goto N
	}
v:
	q = 0
	if l6 == q {
		r = q
		goto k
	}
	if l7 == 0 {
		goto V
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if ci != 0 {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	if aO == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l7)+36))
	if aP == 0 {
		goto y
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if cj == ck {
		goto q
	}
y:
	T = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	if T == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l7)+32))
	if cl != 0 {
		goto W
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l7)+36))
	if aS == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	W = T
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if cp == co {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	if aT != 0 {
		W = aT
		goto X
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Y == 1 {
		goto Y
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	if cA <= cz {
		r = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if l1 != 0 {
		goto Z
	}
	a1 = 8676084
aa:
	switch Y - 1 {
	case 0, 3:
		a2 = 8574699
		goto ab
	case 1:
		goto ac
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 6:
		goto ag
	case 7:
		goto ah
	case 13:
		goto ai
	case 14:
		goto aj
	case 15:
		goto ak
	case 16:
		goto al
	case 17:
		goto am
	case 21:
		goto an
	case 22:
		goto ao
	case 23:
		goto ap
	case 24:
		goto aq
	case 25:
		goto ar
	default:
	}
	switch Y - 2000 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
ad:
	a2 = 8440963
ab:
	g = a2
b:
	a3 = a1
	a4 = g
au:
	m.StepsLeft = b - 1
	cB = Fn5922(m, c+12, l3)
	a = m.M
	b = m.StepsLeft
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5870(m, l0, 1799, 0, l3, 8990977, a3, a4, cB, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 == 0 {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[cE].(func(*base.Module, int32))(m, a5)
	a = m.M
	b = m.StepsLeft
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
j:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = cG
k:
	m.G0 = c + 16
	m.StepsLeft = b
	return r
B:
	s = 8766135
	goto C
p:
	if l7 == 0 {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if bI != 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(bJ)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(l7)+32))
	if ak != 0 {
		goto av
	}
	if k == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l7)+36))
	if ao == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if G == k {
		goto aw
	}
	if G == 0 {
		goto ax
	}
	if k == 0 {
		goto ay
	}
	H = G
	I = k
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ap != bL {
		goto aA
	}
	aq = 1
	if ap != 0 {
		H = H + aq
		I = I + aq
		goto az
	}
	p = 1
n:
	if p == 0 {
		goto f
	}
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch ar - 2 {
	case 0, 19, 20, 21, 22:
		goto aB
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		K = J
		goto z
	case 2, 3, 12:
		l = 36
		goto h
	case 4, 5, 6:
		goto aC
	case 13:
		goto aD
	case 14:
		goto aE
	case 15, 23:
		goto aF
	case 24:
		goto aG
	default:
	}
	if ar != 2000 {
		K = J
		goto z
	}
aG:
	l = 20
h:
	bM = *(*int32)(unsafe.Add(a, uint32(l2+l)))
	K = bM
z:
	m.StepsLeft = b - 1
	bN = Fn5912(m, c+12, l3)
	a = m.M
	b = m.StepsLeft
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	as = 0
	m.StepsLeft = b - 1
	Fn6008(m, l0, 1790, K, l2, h, 8515459, s, bN, as, as)
	a = m.M
	b = m.StepsLeft
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if at == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bQ].(func(*base.Module, int32))(m, at)
	a = m.M
	b = m.StepsLeft
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto f
s:
	aj = ab - 1
	if aj != 0 {
		w = w + 4
		ab = aj
		goto E
	}
	goto p
t:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+48))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+48))
	m.StepsLeft = b - 1
	bo = Fn5998(m, l0, bm, bn, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto f
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch af - 2 {
	case 0, 19, 20, 21, 22:
		goto aH
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		B = n
		goto A
	case 2, 3, 12:
		j = 36
		goto i
	case 4, 5, 6:
		goto aI
	case 13:
		goto aJ
	case 14:
		goto aK
	case 15, 23:
		goto aL
	case 24:
		goto aM
	default:
	}
	if af != 2000 {
		B = n
		goto A
	}
aM:
	j = 20
i:
	bq = *(*int32)(unsafe.Add(a, uint32(l2+j)))
	B = bq
A:
	br = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+48))
	m.StepsLeft = b - 1
	bt = Fn5912(m, c+12, bs)
	a = m.M
	b = m.StepsLeft
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+48))
	m.StepsLeft = b - 1
	bx = Fn5912(m, c+8, bw)
	a = m.M
	b = m.StepsLeft
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bz = Fn5912(m, c+4, l3)
	a = m.M
	b = m.StepsLeft
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6008(m, l0, 1789, B, l2, h, 8515537, bt, bx, s, bz)
	a = m.M
	b = m.StepsLeft
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag != 0 {
		goto aN
	}
aO:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != 0 {
		goto aP
	}
aQ:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bG].(func(*base.Module, int32))(m, ai)
	a = m.M
	b = m.StepsLeft
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto f
I:
	i = 32
	goto g
G:
	i = 16
	goto g
J:
	i = 24
	goto g
F:
	i = 12
	goto g
H:
	i = 52
	goto g
a:
	m.StepsLeft = b
	return 0
aK:
	j = 32
	goto i
aI:
	j = 16
	goto i
aL:
	j = 24
	goto i
aH:
	j = 12
	goto i
aJ:
	j = 52
	goto i
aN:
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bC].(func(*base.Module, int32))(m, ag)
	a = m.M
	b = m.StepsLeft
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto aO
aP:
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[bE].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto aQ
av:
	C = ak
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == k {
		goto aS
	}
	if D == 0 {
		goto aT
	}
	if k == 0 {
		goto aU
	}
	E = D
	F = k
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if al != bK {
		goto aW
	}
	am = 1
	if al != 0 {
		E = E + am
		F = F + am
		goto aV
	}
	o = 1
o:
	if o != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if an != 0 {
		C = an
		goto aR
	}
	goto m
aS:
	o = 1
	goto o
aT:
	o = 0
	goto o
aU:
	o = 0
	goto o
aW:
	o = 0
	goto o
aw:
	p = 1
	goto n
ax:
	p = 0
	goto n
ay:
	p = 0
	goto n
aA:
	p = 0
	goto n
aE:
	l = 32
	goto h
aC:
	l = 16
	goto h
aF:
	l = 24
	goto h
aB:
	l = 12
	goto h
aD:
	l = 52
	goto h
L:
	aw = 8766135
	goto M
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if bZ == b0 {
		t = N
		goto w
	}
	goto Q
R:
	b6 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[b6].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto S
T:
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[b8].(func(*base.Module, int32))(m, aD)
	a = m.M
	b = m.StepsLeft
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto U
V:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if R == 1 {
		goto aX
	}
	switch R - 1 {
	case 0, 3:
		aH = 8574699
		goto aY
	case 1:
		goto aZ
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto a0
	case 4:
		goto a1
	case 5:
		goto a2
	case 6:
		goto a3
	case 7:
		goto a4
	case 13:
		goto a5
	case 14:
		goto a6
	case 15:
		goto a7
	case 16:
		goto a8
	case 17:
		goto a9
	case 21:
		goto ba
	case 22:
		goto bb
	case 23:
		goto bc
	case 24:
		goto bd
	case 25:
		goto be
	default:
	}
	switch R - 2000 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
a0:
	aH = 8440963
aY:
	d = aH
c:
	aI = d
bh:
	if l1 != 0 {
		goto bi
	}
	aJ = 8676084
bj:
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if S == 1 {
		goto bk
	}
	switch S - 1 {
	case 0, 3:
		aL = 8574699
		goto bl
	case 1:
		goto bm
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto bn
	case 4:
		goto bo
	case 5:
		goto bp
	case 6:
		goto bq
	case 7:
		goto br
	case 13:
		goto bs
	case 14:
		goto bt
	case 15:
		goto bu
	case 16:
		goto bv
	case 17:
		goto bw
	case 21:
		goto bx
	case 22:
		goto by
	case 23:
		goto bz
	case 24:
		goto bA
	case 25:
		goto bB
	default:
	}
	switch S - 2000 {
	case 0:
		goto bC
	case 1:
		goto bD
	default:
	}
bn:
	aL = 8440963
bl:
	e = aL
d:
	aM = e
bE:
	m.StepsLeft = b - 1
	cd = Fn5922(m, c+12, l3)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5870(m, l0, 1797, aF, l2, 8689738, aI, aJ, aM, cd)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[cg].(func(*base.Module, int32))(m, aN)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto j
aX:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if cb == 45 {
		goto bF
	}
	aG = 8574699
bG:
	aI = aG
	goto bh
bF:
	aG = 8574413
	goto bG
bg:
	d = 8575685
	goto c
bf:
	d = 8728689
	goto c
aZ:
	d = 8967627
	goto c
bc:
	d = 8437061
	goto c
bb:
	d = 8437037
	goto c
ba:
	d = 8437088
	goto c
bd:
	d = 8701466
	goto c
a4:
	d = 8973037
	goto c
a3:
	d = 8974571
	goto c
a2:
	d = 8974548
	goto c
a9:
	d = 8583027
	goto c
a7:
	d = 8574304
	goto c
a8:
	d = 8574281
	goto c
a6:
	d = 8583048
	goto c
be:
	d = 8673425
	goto c
a5:
	d = 8583007
	goto c
a1:
	d = 8574413
	goto c
bi:
	aJ = 8766135
	goto bj
bk:
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cc == 45 {
		goto bH
	}
	aK = 8574699
bI:
	aM = aK
	goto bE
bH:
	aK = 8574413
	goto bI
bD:
	e = 8575685
	goto d
bC:
	e = 8728689
	goto d
bm:
	e = 8967627
	goto d
bz:
	e = 8437061
	goto d
by:
	e = 8437037
	goto d
bx:
	e = 8437088
	goto d
bA:
	e = 8701466
	goto d
br:
	e = 8973037
	goto d
bq:
	e = 8974571
	goto d
bp:
	e = 8974548
	goto d
bw:
	e = 8583027
	goto d
bu:
	e = 8574304
	goto d
bv:
	e = 8574281
	goto d
bt:
	e = 8583048
	goto d
bB:
	e = 8673425
	goto d
bs:
	e = 8583007
	goto d
bo:
	e = 8574413
	goto d
l:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aU
	if l1 != 0 {
		goto bJ
	}
	aV = 8676084
bK:
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X == 1 {
		goto bL
	}
	switch X - 1 {
	case 0, 3:
		aX = 8574699
		goto bM
	case 1:
		goto bN
	case 2, 8, 9, 10, 11, 12, 18, 19, 20:
		goto bO
	case 4:
		goto bP
	case 5:
		goto bQ
	case 6:
		goto bR
	case 7:
		goto bS
	case 13:
		goto bT
	case 14:
		goto bU
	case 15:
		goto bV
	case 16:
		goto bW
	case 17:
		goto bX
	case 21:
		goto bY
	case 22:
		goto bZ
	case 23:
		goto b0
	case 24:
		goto b1
	case 25:
		goto b2
	default:
	}
	switch X - 2000 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
	}
bO:
	aX = 8440963
bM:
	f = aX
e:
	aY = f
b5:
	m.StepsLeft = b - 1
	cr = Fn5922(m, c+12, l3)
	a = m.M
	b = m.StepsLeft
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn5870(m, l0, 1798, aU, l2, 8991067, aV, aY, cr, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aZ == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	m.T0[cu].(func(*base.Module, int32))(m, aZ)
	a = m.M
	b = m.StepsLeft
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto j
W:
	U = T
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = l7 + 32
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if V == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if cm != cn {
		aQ = V
		goto b7
	}
	aR = *(*int32)(unsafe.Add(a, uint32(U)))
	if aR != 0 {
		U = aR
		goto b6
	}
	goto q
bJ:
	aV = 8766135
	goto bK
bL:
	cq = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cq == 45 {
		goto b8
	}
	aW = 8574699
b9:
	aY = aW
	goto b5
b8:
	aW = 8574413
	goto b9
b4:
	f = 8575685
	goto e
b3:
	f = 8728689
	goto e
bN:
	f = 8967627
	goto e
b0:
	f = 8437061
	goto e
bZ:
	f = 8437037
	goto e
bY:
	f = 8437088
	goto e
b1:
	f = 8701466
	goto e
bS:
	f = 8973037
	goto e
bR:
	f = 8974571
	goto e
bQ:
	f = 8974548
	goto e
bX:
	f = 8583027
	goto e
bV:
	f = 8574304
	goto e
bW:
	f = 8574281
	goto e
bU:
	f = 8583048
	goto e
b2:
	f = 8673425
	goto e
bT:
	f = 8583007
	goto e
bP:
	f = 8574413
	goto e
Y:
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	if cw == 45 {
		r = q
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	if cy <= cx {
		r = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if l1 != 0 {
		goto ca
	}
	a0 = 8676084
cb:
	a3 = a0
	a4 = 8574699
	goto au
ca:
	a0 = 8766135
	goto cb
Z:
	a1 = 8766135
	goto aa
at:
	g = 8575685
	goto b
as:
	g = 8728689
	goto b
ac:
	g = 8967627
	goto b
ap:
	g = 8437061
	goto b
ao:
	g = 8437037
	goto b
an:
	g = 8437088
	goto b
aq:
	g = 8701466
	goto b
ah:
	g = 8973037
	goto b
ag:
	g = 8974571
	goto b
af:
	g = 8974548
	goto b
am:
	g = 8583027
	goto b
ak:
	g = 8574304
	goto b
al:
	g = 8574281
	goto b
aj:
	g = 8583048
	goto b
ar:
	g = 8673425
	goto b
ai:
	g = 8583007
	goto b
ae:
	g = 8574413
	goto b
}
func Fn8686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var v, eF, o, eG, i, eH, e, eI, eJ, r, eK, C, eL, eM, eN, bN int32
	var eO, L, aG, aH, aI, eP, bO, eQ, aJ, V, bP, bQ, bR, aK, bS, bT int32
	var aL, aM, bU, bV, aN, aO, bW, aP, aQ, bX, aR, aS, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, eR, aT, b6, b7, aU, b8, aV, aW, b9, aX, aY, ca int32
	var aZ, a0, cb, cc, a1, c, d, eS, eT, eU, cd, eV, eW, eX, ce, eY int32
	var eZ, e0, E, a2, cf, cg, e1, j, W, X, e2, e3, F, G, p, a3 int32
	var a4, ch, ci, N, O, cj, ck, a5, cl, cm, a6, cn, co, cp, cq, cr int32
	var a7, e4, cs, ct, a8, cu, a9, cv, cw, cx, cy, cz, Y, cA, e5, Z int32
	var cB, cC, ba, bb, aa, cD, cE, e6, ab, cF, cG, e7, ac, cH, cI, cJ int32
	var cK, P, cL, e8, ad, cM, bc, bd, ae, cN, cO, e9, af, cP, cQ, fa int32
	var ag, cR, cS, cT, Q, be, fb, fc, cU, fd, cV, fe, ff, fg, fh, fi int32
	var bf, cW, bg, fj, fk, fl, cX, fm, fn, cY, fo, fp, fq, cZ, fr, bh int32
	var fs, ft, fu, c0, c1, c2, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var w, fF, fG, fH, c3, fI, ah, fJ, fK, c4, fL, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, c5, bi, fZ, q, x, f0, f1, f2 int32
	var c6, f3, ai, f4, c7, f5, c8, f6, f7, f8, f9, c9, ga, da, gb, db int32
	var gc, dc, gd, ge, bj, gf, s, gg, gh, gi, dd, gj, gk, gl, gm, gn int32
	var de, gp, t, gq, gr, df, gs, dg, gt, dh, gu, gv, gw, gx, di, gy int32
	var bk, gz, gA, gB, dj, gC, dk, gD, gE, gF, gG, gH, dl, gI, gJ, gK int32
	var gL, dm, gM, dn, gN, bl, do, y, z, A, gO, gP, gQ, l, dp, dq int32
	var gR, n, aj, gS, gT, dr, gU, ak, gV, gW, gX, ds, gY, gZ, g0, g1 int32
	var g2, bm, dt, du, dv, dw, al, dx, dy, g3, g4, dz, am, dA, dB, dC int32
	var g5, an, g6, ao, dD, bn, dE, ap, dF, dG, dH, dI, dJ, aq, dK, dL int32
	var dM, bo, R, dN, ar, bp, dO, H, g7, g8, g9, as, ha, hb, dP, hc int32
	var at, hd, bq, au, he, hf, hg, hh, dQ, hi, hj, k, br, dR, hk, hl int32
	var dS, hm, u, hn, dT, dU, av, bs, dV, dW, dX, dY, ho, dZ, bt, d0 int32
	var bu, d1, d2, bv, hp, d3, bw, d4, hq, d5, d6, hr, bx, hs, aw, by int32
	var d7, d8, ax, d9, ea, eb, S, ec, ed, ay, bz, ee, ef, T, eg, D int32
	var B, I, bA, U, eh, ei, ej, ht, ek, hu, hv, el, em, hw, hx, hy int32
	var en, eo, bB, hz, hA, hB, ep, eq, er, J, bC, az, bD, es, hC, hD int32
	var bE, et, hE, aA, eu, hF, hG, hH, ev, hI, hJ, ew, aB, K, hK, hL int32
	var ex, hM, hN, f, g, h, ey, hO, ez, bF, hP, aC, bG, aD, bH, eA int32
	var bI, eB, hQ, hR, bJ, bK, eC, bL, hS, hT, bM, hU, hV, eD, eE, hW int32
	var hX int32
	var aE, hY, hZ, aF, h0, h1 int64
	v = 0
	eF = m.G0
	o = eF - 48
	m.G0 = o
	aE = 0
	*(*int64)(unsafe.Add(b, uint32(o)+40)) = aE
	*(*int64)(unsafe.Add(b, uint32(o)+32)) = aE
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = aE
	*(*int64)(unsafe.Add(b, uint32(o)+16)) = aE
	*(*int32)(unsafe.Add(b, uint32(o)+12)) = v
	eG = *(*int32)(unsafe.Add(b, uint32(l3)+92))
	i = -1
	eH = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	m.StepsLeft = a - 1
	e = Fn6440(m, eH)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if e == 0 {
		f = v
		g = i
		h = v
		goto b
	}
	m.StepsLeft = a - 1
	Fn6445(m, e)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	r = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	C = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if C == 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	aG = 0
	aH = *(*int32)(unsafe.Add(b, uint32(L)+4))
	aI = aH - 1
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(L)+16)))
	if eP&4 != 0 {
		goto x
	}
	if aH == 0 {
		goto y
	}
	eR = *(*int32)(unsafe.Add(b, uint32(L)))
	aT = *(*int32)(unsafe.Add(b, uint32(eR+aI<<2)))
	b6 = 0
	b7 = 16
	aU = int32(uint32(aT) >> (uint(b7) % 32))
	if aU != 0 {
		goto z
	}
	b8 = b6
A:
	if aU != 0 {
		goto B
	}
	aV = aT
C:
	aW = int32(uint32(aV) >> 8)
	if aW != 0 {
		goto D
	}
	b9 = 0
E:
	if aW != 0 {
		goto F
	}
	aX = aV
G:
	aY = int32(uint32(aX) >> 4)
	if aY != 0 {
		goto H
	}
	ca = 0
I:
	if aY != 0 {
		goto J
	}
	aZ = aX
K:
	a0 = int32(uint32(aZ) >> 2)
	if a0 != 0 {
		goto L
	}
	cb = 0
M:
	if a0 != 0 {
		goto N
	}
	cc = aZ
O:
	a1 = aI<<5 | base.B2i32(aT != b6) | b8 | b9 | ca | cb + base.B2i32(1 < uint32(cc))
j:
	c = base.I32_div_s(a1+7, int32(8))
	m.StepsLeft = a - 1
	d = Fn11754(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if d == 0 {
		goto P
	}
	if c < l0 {
		goto Q
	}
	if l0 <= 0 {
		goto R
	}
	m.StepsLeft = a - 1
	eZ = Fn6519(m, l1, l0, r)
	b = m.M
	a = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		f = c
		g = i
		h = d
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	a2 = 0
	if E != 0 {
		goto S
	}
	cf = a2
T:
	if cf == 0 {
		goto U
	}
	e1 = m.G0
	j = e1 - 16
	W = *(*int32)(unsafe.Add(b, uint32(E)))
	X = *(*int32)(unsafe.Add(b, uint32(r)))
	e2 = int32(*(*uint8)(unsafe.Add(b, uint32(r)+16)))
	if e2&4 == 0 {
		goto V
	}
W:
	F = *(*int32)(unsafe.Add(b, uint32(r)+4))
	G = *(*int32)(unsafe.Add(b, uint32(E)+4))
	if F < G {
		goto X
	}
	p = G
Y:
	if p <= 0 {
		Y = a2
		goto Z
	}
	a3 = X
	a4 = W
	ch = p
	ci = a2
aa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	N = *(*int32)(unsafe.Add(b, uint32(a3)))
	O = *(*int32)(unsafe.Add(b, uint32(a4)))
	cj = N ^ O
	ck = 31
	a5 = (N - O ^ O | cj ^ N) >> (uint(ck) % 32)
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = a5
	cl = -1
	cm = a5 ^ cl
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = cm
	a6 = (O ^ (N ^ (O - N) | cj)) >> (uint(ck) % 32)
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = a6
	cn = a6 ^ cl
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = cn
	co = 1
	cp = cn&(a5|ci&cm) | a6&co
	cq = 4
	cr = ch - co
	if cr != 0 {
		a3 = a3 + cq
		a4 = a4 + cq
		ch = cr
		ci = cp
		goto aa
	}
	Y = cp
Z:
	if F <= G {
		P = Y
		goto k
	}
	cA = F - p
	if cA&1 != 0 {
		goto ab
	}
	ba = Y
	bb = p
ac:
	if cA == 1 {
		P = ba
		goto k
	}
	aa = X + bb<<2
	cD = F - bb
	cE = ba
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e6 = *(*int32)(unsafe.Add(b, uint32(aa)))
	if e6 != 0 {
		goto ae
	}
	ab = -1
af:
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = ab
	cF = -1
	cG = ab ^ cF
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = cG
	e7 = *(*int32)(unsafe.Add(b, uint32(aa+4)))
	if e7 != 0 {
		goto ag
	}
	ac = cF
ah:
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = ac
	cH = ac ^ -1
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = cH
	cI = 1
	cJ = cH&cI | ac&(cG&cI|cE&ab)
	cK = cD - 2
	if cK != 0 {
		aa = aa + 8
		cD = cK
		cE = cJ
		goto ad
	}
	P = cJ
k:
	if G <= F {
		Q = P
		goto f
	}
	cL = G - p
	if cL&1 != 0 {
		goto ai
	}
	bc = p
	bd = P
aj:
	if cL == 1 {
		Q = bd
		goto f
	}
	ae = W + bc<<2
	cN = G - bc
	cO = bd
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e9 = *(*int32)(unsafe.Add(b, uint32(ae)))
	if e9 != 0 {
		goto al
	}
	af = -1
am:
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = af
	cP = -1
	cQ = af ^ cP
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = cQ
	fa = *(*int32)(unsafe.Add(b, uint32(ae+4)))
	if fa != 0 {
		goto an
	}
	ag = cP
ao:
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = ag
	cR = ag ^ -1
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = cR
	cS = cR | ag&(cQ|cO&af)
	cT = cN - 2
	if cT != 0 {
		ae = ae + 8
		cN = cT
		cO = cS
		goto ak
	}
	Q = cS
f:
	be = Q
l:
	if 0 <= be {
		goto ap
	}
	cV = *(*int32)(unsafe.Add(b, uint32(l3)+92))
	if cV&2 != 0 {
		goto aq
	}
	bf = cV
ar:
	cW = bf & 128
	if cW != 0 {
		goto as
	}
	m.StepsLeft = a - 1
	bg = Fn8684(m, l3, o+12, e)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if bg == 0 {
		goto at
	}
	fn = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if fn != 0 {
		bh = v
		goto m
	}
	m.StepsLeft = a - 1
	cY = Fn6447(m, e)
	b = m.M
	a = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	if cY != 0 {
		bh = cY
		goto m
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433442)
	b = m.M
	a = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cZ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 524291, cZ, cZ)
	b = m.M
	a = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	f = c
	g = i
	h = d
b:
	if e != 0 {
		goto au
	}
n:
	m.StepsLeft = a - 1
	Fn6444(m, e)
	b = m.M
	a = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11760(m, h, f, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	hX = m.ExcPending
	if hX == 0 {
		m.G0 = o + 48
		m.StepsLeft = a
		return g
	}
a:
	m.StepsLeft = a
	return 0
w:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433442)
	b = m.M
	a = m.StepsLeft
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bN = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 524291, bN, bN)
	b = m.M
	a = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	f = v
	g = i
	h = v
	goto b
x:
	bO = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if 0 < bO {
		goto av
	}
	b4 = aG
aw:
	if aH != 0 {
		goto ax
	}
	b5 = 0
ay:
	a1 = b5
	goto j
av:
	eQ = *(*int32)(unsafe.Add(b, uint32(L)))
	aJ = eQ
	V = aI
	bP = aG
	bQ = bO
	bR = aG
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if V != 0 {
		goto aA
	}
	aK = -1
aB:
	bS = 0
	bT = 16
	aL = *(*int32)(unsafe.Add(b, uint32(aJ)))
	aM = int32(uint32(aL) >> (uint(bT) % 32))
	if aM != 0 {
		goto aC
	}
	bU = bS
aD:
	bV = 0
	if aM != 0 {
		goto aE
	}
	aN = aL
aF:
	aO = int32(uint32(aN) >> 8)
	if aO != 0 {
		goto aG
	}
	bW = bV
aH:
	if aO != 0 {
		goto aI
	}
	aP = aN
aJ:
	aQ = int32(uint32(aP) >> 4)
	if aQ != 0 {
		goto aK
	}
	bX = 0
aL:
	if aQ != 0 {
		goto aM
	}
	aR = aP
aN:
	aS = int32(uint32(aR) >> 2)
	if aS != 0 {
		goto aO
	}
	bY = 0
aP:
	if aS != 0 {
		goto aQ
	}
	bZ = aR
aR:
	if V != 0 {
		goto aS
	}
	b0 = bU | base.B2i32(aL != bV) | bW | bX | bY + base.B2i32(1 < uint32(bZ))
aT:
	b1 = (aK^-1)&32 + bP + b0
	b2 = 1
	b3 = bQ - b2
	if b3 != 0 {
		aJ = aJ + 4
		V = V - b2
		bP = b1
		bQ = b3
		bR = aK
		goto az
	}
	b4 = b1
	goto aw
aA:
	aK = bR
	goto aB
aC:
	bU = bT
	goto aD
aE:
	aN = aM
	goto aF
aG:
	bW = 8
	goto aH
aI:
	aP = aO
	goto aJ
aK:
	bX = 4
	goto aL
aM:
	aR = aQ
	goto aN
aO:
	bY = 2
	goto aP
aQ:
	bZ = aS
	goto aR
aS:
	b0 = bS
	goto aT
ax:
	b5 = b4
	goto ay
y:
	a1 = 0
	goto j
z:
	b8 = b7
	goto A
B:
	aV = aU
	goto C
D:
	b9 = 8
	goto E
F:
	aX = aW
	goto G
H:
	ca = 4
	goto I
J:
	aZ = aY
	goto K
L:
	cb = 2
	goto M
N:
	cc = a0
	goto O
P:
	f = c
	g = i
	h = 0
	goto b
Q:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433442)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cd = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 108, cd, cd)
	b = m.M
	a = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	f = c
	g = i
	h = d
	goto b
R:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433442)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ce = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 111, ce, ce)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	f = c
	g = i
	h = d
	goto b
S:
	cf = r
	goto T
U:
	cg = 0
	be = base.B2i32(E == cg) - base.B2i32(r == cg)
	goto l
aU:
	a7 = *(*int32)(unsafe.Add(b, uint32(r)+4))
	e4 = *(*int32)(unsafe.Add(b, uint32(E)+4))
	cs = a7 - e4
	if cs != 0 {
		Q = cs
		goto f
	}
	ct = a7<<2 - 4
	a8 = ct + W
	cu = a7 + 1
	a9 = X + ct
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cv = cu - 1
	if cv <= 0 {
		goto aW
	}
	cw = *(*int32)(unsafe.Add(b, uint32(a8)))
	cx = *(*int32)(unsafe.Add(b, uint32(a9)))
	cy = 4
	if cx == cw {
		a8 = a8 - cy
		cu = cv
		a9 = a9 - cy
		goto aV
	}
	if uint32(cw) < uint32(cx) {
		goto aX
	}
	cz = -1
aY:
	Q = cz
	goto f
V:
	e3 = int32(*(*uint8)(unsafe.Add(b, uint32(E)+16)))
	if e3&4 == 0 {
		goto aU
	}
	goto W
X:
	p = F
	goto Y
aW:
	be = 0
	goto l
aX:
	cz = 1
	goto aY
ab:
	e5 = *(*int32)(unsafe.Add(b, uint32(X+p<<2)))
	if e5 != 0 {
		goto aZ
	}
	Z = -1
a0:
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = Z
	cB = Z ^ -1
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = cB
	cC = 1
	ba = cB&cC | Z&Y
	bb = p + cC
	goto ac
aZ:
	Z = 0
	goto a0
ae:
	ab = 0
	goto af
ag:
	ac = 0
	goto ah
ai:
	e8 = *(*int32)(unsafe.Add(b, uint32(W+p<<2)))
	if e8 != 0 {
		goto a1
	}
	ad = -1
a2:
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = ad
	cM = ad ^ -1
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = cM
	bc = p + 1
	bd = cM | ad&P
	goto aj
a1:
	ad = 0
	goto a2
al:
	af = 0
	goto am
an:
	ag = 0
	goto ao
ap:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433442)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cU = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 132, cU, cU)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	f = c
	g = i
	h = d
	goto b
aq:
	fe = *(*int32)(unsafe.Add(b, uint32(l3)+116))
	ff = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	m.StepsLeft = a - 1
	fg = Fn6506(m, l3+96, fe, ff, e)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg == 0 {
		f = c
		g = i
		h = d
		goto b
	}
	fi = *(*int32)(unsafe.Add(b, uint32(l3)+92))
	bf = fi
	goto ar
o:
	if cW == 0 {
		goto a3
	}
a4:
	if int32(uint32(eG&32)>>5) != 0 {
		goto a5
	}
	c5 = l4
a6:
	if l4 == 1 {
		goto a7
	}
	bi = l4
a8:
	if bi == 1 {
		goto a9
	}
ba:
	if c < 0 {
		goto bb
	}
	m.StepsLeft = a - 1
	gQ = Fn6522(m, C, d, c, 0, 1)
	b = m.M
	a = m.StepsLeft
	l = gQ
bc:
	if l < 0 {
		f = c
		g = i
		h = d
		goto b
	}
	switch bi - 1 {
	case 0:
		goto bd
	default:
	case 2:
		goto be
	case 3:
		goto bf
	case 7:
		goto bg
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433442)
	b = m.M
	a = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	dQ = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 118, dQ, dQ)
	b = m.M
	a = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	f = c
	g = i
	h = d
	goto b
d:
	m.StepsLeft = a - 1
	w = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	if w == 0 {
		goto bh
	}
	ah = *(*int32)(unsafe.Add(b, uint32(l3)+28))
	if ah == 0 {
		goto bi
	}
	hY = *(*int64)(unsafe.Add(b, uint32(ah)))
	*(*int64)(unsafe.Add(b, uint32(w))) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(ah)+8))
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = hZ
	fN = *(*int32)(unsafe.Add(b, uint32(ah)+16))
	fO = *(*int32)(unsafe.Add(b, uint32(w)+16))
	*(*int32)(unsafe.Add(b, uint32(w)+16)) = fN&-4 | (fO&1 | 4) | 2
	fP = *(*int32)(unsafe.Add(b, uint32(l3)+20))
	fQ = *(*int32)(unsafe.Add(b, uint32(l3)+96))
	fR = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	fS = *(*int32)(unsafe.Add(b, uint32(fR)+24))
	m.StepsLeft = a - 1
	fT = m.T0[fS].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, C, r, w, fP, e, fQ)
	b = m.M
	a = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, w)
	b = m.M
	a = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fT == 0 {
		f = c
		g = i
		h = d
		goto b
	}
	goto o
g:
	fB = *(*int32)(unsafe.Add(b, uint32(l3)+12))
	fC = *(*int32)(unsafe.Add(b, uint32(fB)+20))
	m.StepsLeft = a - 1
	fD = m.T0[fC].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, r, l3, e)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD != 0 {
		goto o
	}
	f = c
	g = i
	h = d
	goto b
as:
	c0 = v
	c1 = v
	c2 = bf
bj:
	if c2&32 != 0 {
		goto g
	}
	fv = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if fv == 1 {
		goto g
	}
	fw = *(*int32)(unsafe.Add(b, uint32(l3)+32))
	if fw == 0 {
		goto d
	}
	fx = *(*int32)(unsafe.Add(b, uint32(l3)+36))
	if fx == 0 {
		goto d
	}
	fy = *(*int32)(unsafe.Add(b, uint32(l3)+40))
	if fy == 0 {
		goto d
	}
	fz = *(*int32)(unsafe.Add(b, uint32(l3)+44))
	if fz == 0 {
		goto d
	}
	fA = *(*int32)(unsafe.Add(b, uint32(l3)+48))
	if fA == 0 {
		goto d
	}
	goto g
at:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433442)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cX = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, cX, cX)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	f = c
	g = i
	h = d
	goto b
m:
	m.StepsLeft = a - 1
	fs = Fn8685(m, bg, r, bh, e)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	if fs == 0 {
		f = c
		g = i
		h = d
		goto b
	}
	fu = *(*int32)(unsafe.Add(b, uint32(l3)+92))
	c0 = bg
	c1 = bh
	c2 = fu
	goto bj
bh:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433442)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	c3 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 524291, c3, c3)
	b = m.M
	a = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	f = c
	g = i
	h = d
	goto b
bi:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433442)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	c4 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 179, c4, c4)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6511(m, w)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	f = c
	g = i
	h = d
	goto b
a3:
	fW = *(*int32)(unsafe.Add(b, uint32(C)+16))
	*(*int32)(unsafe.Add(b, uint32(C)+16)) = fW | 4
	m.StepsLeft = a - 1
	fX = Fn7862(m, C, c1, c0, e)
	b = m.M
	a = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	if fX == 0 {
		f = c
		g = i
		h = d
		goto b
	}
	goto a4
a5:
	c5 = 8
	goto a6
a7:
	bi = c5
	goto a8
a9:
	fZ = m.G0
	q = fZ - 48
	m.G0 = q
	*(*int32)(unsafe.Add(b, uint32(q)+44)) = 32
	aF = 0
	*(*int64)(unsafe.Add(b, uint32(q)+24)) = aF
	*(*int64)(unsafe.Add(b, uint32(q)+16)) = aF
	*(*int64)(unsafe.Add(b, uint32(q)+8)) = aF
	*(*int64)(unsafe.Add(b, uint32(q))) = aF
	m.StepsLeft = a - 1
	x = Fn6265(m, 1)
	b = m.M
	a = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if x == 0 {
		goto bk
	}
	ai = *(*int32)(unsafe.Add(b, uint32(l3)+28))
	if ai == 0 {
		goto bl
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(ai)))
	*(*int64)(unsafe.Add(b, uint32(x))) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(ai)+8))
	*(*int64)(unsafe.Add(b, uint32(x)+8)) = h1
	f7 = *(*int32)(unsafe.Add(b, uint32(ai)+16))
	f8 = *(*int32)(unsafe.Add(b, uint32(x)+16))
	*(*int32)(unsafe.Add(b, uint32(x)+16)) = f7&-4 | (f8&1 | 4) | 2
	if c < 0 {
		goto bm
	}
	m.StepsLeft = a - 1
	f9 = Fn6522(m, x, d, c, 0, 1)
	b = m.M
	a = m.StepsLeft
	c9 = f9
bn:
	if 0 <= c9 {
		goto bo
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	da = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, da, 8624191)
	b = m.M
	a = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	db = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, db, db)
	b = m.M
	a = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	dc = da
bp:
	m.StepsLeft = a - 1
	Fn6511(m, x)
	b = m.M
	a = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	bl = dc
p:
	do = 0
	y = bl
	z = do
	A = do
c:
	m.StepsLeft = a - 1
	Fn8678(m, y)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8442(m, A)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	m.G0 = q + 48
	if z == 0 {
		f = c
		g = i
		h = d
		goto b
	}
	goto ba
bk:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8624191)
	b = m.M
	a = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	c6 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 524303, c6, c6)
	b = m.M
	a = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	bl = 0
	goto p
bo:
	m.StepsLeft = a - 1
	Fn6511(m, x)
	b = m.M
	a = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	bj = 0
	gf = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	m.StepsLeft = a - 1
	s = Fn8464(m, gf, 8921381, bj)
	b = m.M
	a = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if s == 0 {
		goto bq
	}
	m.StepsLeft = a - 1
	gk = Fn8462(m, d, c, q, 0, s)
	b = m.M
	a = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if gk <= 0 {
		goto br
	}
	m.StepsLeft = a - 1
	t = Fn8677(m)
	b = m.M
	a = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if t == 0 {
		goto bs
	}
	dh = 0
	m.StepsLeft = a - 1
	gu = Fn8674(m, t, q, 32, s, dh)
	b = m.M
	a = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu <= 0 {
		goto bt
	}
	if c <= l0 {
		goto q
	}
	bk = c - l0
	if bk != 0 {
		goto bu
	}
bv:
	m.StepsLeft = a - 1
	gz = Fn8675(m, t, d, bk)
	b = m.M
	a = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if 0 < gz {
		goto q
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dj = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, dj, 8624191)
	b = m.M
	a = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	dk = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, dk, dk)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	y = t
	z = dj
	A = s
	goto c
bl:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	c7 = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, c7, 8624191)
	b = m.M
	a = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	c8 = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 179, c8, c8)
	b = m.M
	a = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	dc = c7
	goto bp
bm:
	c9 = -1
	goto bn
bq:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8624191)
	b = m.M
	a = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	dd = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 524557, dd, dd)
	b = m.M
	a = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	bl = bj
	goto p
br:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8624191)
	b = m.M
	a = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	de = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, de, de)
	b = m.M
	a = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	y = bj
	z = 0
	A = s
	goto c
bs:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	df = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, df, 8624191)
	b = m.M
	a = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	dg = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 524303, dg, dg)
	b = m.M
	a = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	y = df
	z = 0
	A = s
	goto c
bt:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8624191)
	b = m.M
	a = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	di = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, di, di)
	b = m.M
	a = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	y = t
	z = dh
	A = s
	goto c
q:
	m.StepsLeft = a - 1
	gE = Fn8675(m, t, l1, l0)
	b = m.M
	a = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE <= 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(b, uint32(q)+44)) = 32
	m.StepsLeft = a - 1
	gJ = Fn8676(m, t, o+16, q+44)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if 0 < gJ {
		y = t
		z = 1
		A = s
		goto c
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	dm = 0
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, dm, 8624191)
	b = m.M
	a = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	dn = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, dn, dn)
	b = m.M
	a = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	y = t
	z = dm
	A = s
	goto c
bu:
	base.MemoryFill(m, d, int32(0), bk)
	goto bv
bw:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8624191)
	b = m.M
	a = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	dl = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, dl, dl)
	b = m.M
	a = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	y = t
	z = 0
	A = s
	goto c
bb:
	l = -1
	goto bc
e:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8433442)
	b = m.M
	a = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	ex = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 114, ex, ex)
	b = m.M
	a = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11749(m, int32(uint32(K^-1)>>31))
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	f = c
	g = K
	h = d
	goto b
bg:
	hj = m.G0
	k = hj - 16
	m.G0 = k
	br = -1
	dR = 0
	if base.B2i32(c <= dR)|base.B2i32(l <= dR) != 0 {
		aB = br
		goto h
	}
	if base.B2i32(l <= c)&base.B2i32(10 < c) == 0 {
		goto bx
	}
	m.StepsLeft = a - 1
	u = Fn11754(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	if u == 0 {
		aB = br
		goto h
	}
	dT = c + u
	dU = 0
	av = l
	bs = dU
	dV = l + d
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dW = 0
	dX = base.B2i32(av != dW)
	dY = dV - dX
	ho = int32(*(*uint8)(unsafe.Add(b, uint32(dY))))
	if av != 0 {
		goto bz
	}
	dZ = dW
bA:
	*(*uint8)(unsafe.Add(b, uint32(bs+dT-1))) = uint8(dZ)
	bt = bs - 2
	d0 = bt + dT
	bu = av - dX
	d1 = 0
	d2 = base.B2i32(bu != d1)
	bv = dY - d2
	hp = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	if bu != 0 {
		goto bB
	}
	d3 = d1
bC:
	*(*uint8)(unsafe.Add(b, uint32(d0))) = uint8(d3)
	bw = bu - d2
	if bt != dU-c&2147483646 {
		av = bw
		bs = bt
		dV = bv
		goto by
	}
	if c&1 != 0 {
		goto bD
	}
bE:
	d6 = 2
	hr = int32(*(*uint8)(unsafe.Add(b, uint32(u))))
	bx = 0
	hs = int32(*(*uint8)(unsafe.Add(b, uint32(u)+1)))
	aw = d6
	by = bx
	d7 = bx
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d8 = int32(*(*uint8)(unsafe.Add(b, uint32(aw+u))))
	if d8 != 0 {
		goto bG
	}
	ax = by ^ -1
bH:
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = ax
	d9 = -1
	ea = ax ^ d9
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = ea
	eb = ea & d7
	S = eb | aw&ax
	if d8 != 0 {
		goto bI
	}
	ec = d9
bJ:
	ed = aw + 1
	if c != ed {
		aw = ed
		by = ec
		d7 = S
		goto bF
	}
	ay = c - 11
	bz = (ay - c) & (10 - c) >> 31
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = bz
	ee = -1
	ef = bz ^ ee
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = ef
	T = c + (S ^ ee)
	eg = ef&c | bz&ay
	if 13 <= uint32(c) {
		goto bK
	}
bL:
	eq = 0
	if base.B2i32(hr == bx)&base.B2i32(hs == d6) != 0 {
		goto bM
	}
	er = eq
bN:
	if c-T^T|(c^T)^c < 0 {
		goto bO
	}
	J = er
bP:
	if 0 < eg {
		goto bQ
	}
bR:
	m.StepsLeft = a - 1
	Fn11760(m, u, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8941068)
	b = m.M
	a = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	ev = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 159, ev, ev)
	b = m.M
	a = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11749(m, J&1)
	b = m.M
	a = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = J
	ew = J ^ -1
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = ew
	aB = ew | J&T
h:
	m.G0 = k + 16
	K = aB
	goto e
be:
	if l == 0 {
		K = l
		goto e
	}
	base.MemoryCopy(m, l2, d, l)
	K = l
	goto e
bf:
	au = 0
	m.StepsLeft = a - 1
	he = Fn8660(m, l2, c, d, l, c, au, au, au, au)
	b = m.M
	a = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	K = he
	goto e
bd:
	dp = *(*int32)(unsafe.Add(b, uint32(l3)+4))
	dq = o + 16
	gR = m.G0
	n = gR - 272
	m.G0 = n
	aj = 0
	if base.B2i32(base.B2i32(l <= aj)|base.B2i32(c <= aj) == aj)&base.B2i32(l == c) == aj {
		goto bS
	}
	m.StepsLeft = a - 1
	ak = Fn11754(m, c, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if ak == 0 {
		goto bT
	}
	m.StepsLeft = a - 1
	gZ = Fn8680(m, dp, ak, c, 8710211, 7, dq, c<<3&65528)
	b = m.M
	a = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if gZ < 0 {
		goto r
	}
	m.StepsLeft = a - 1
	g1 = Fn8680(m, dp, n, 256, 8632111, 6, dq, 2048)
	b = m.M
	a = m.StepsLeft
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if g1 < 0 {
		goto r
	}
	bm = (c + 65526) & 65535
	dt = int32(uint32(bm)>>1) | bm
	du = int32(uint32(dt)>>2) | dt
	dv = int32(uint32(du)>>4) | du
	dw = 0
	al = dw
	dx = dw
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dy = al + n
	g3 = int32(*(*uint8)(unsafe.Add(b, uint32(dy))))
	g4 = int32(*(*uint8)(unsafe.Add(b, uint32(dy+1))))
	dz = (g3<<8 | g4) & (int32(uint32(dv)>>8) | dv)
	if uint32(dz) < uint32(bm) {
		goto bV
	}
	am = 0
bW:
	*(*int32)(unsafe.Add(b, uint32(n)+268)) = am
	dA = am ^ -1
	*(*int32)(unsafe.Add(b, uint32(n)+268)) = dA
	dB = dA&dx | dz&am
	if uint32(al) < 254 {
		al = al + 2
		dx = dB
		goto bU
	}
	dC = 2
	g5 = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	an = 0
	g6 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if 3 <= c {
		goto bX
	}
	aq = an
bY:
	if base.B2i32(g5 == an)&base.B2i32(g6 == dC) != 0 {
		goto bZ
	}
	dK = 0
b0:
	dL = 0
	dM = aq + 1
	bo = c - dM
	if dL <= c-bo^bo|(bo^c)^c {
		goto b1
	}
	R = dL
b2:
	*(*int32)(unsafe.Add(b, uint32(n)+268)) = R
	dN = R ^ -1
	*(*int32)(unsafe.Add(b, uint32(n)+268)) = dN
	ar = dN&(c-dB) | R&dM
	if c <= ar {
		at = an
		goto i
	}
	bp = R & 255
	dO = bp ^ -1
	H = 0
b3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g7 = int32(*(*uint8)(unsafe.Add(b, uint32(H+(ar+ak)))))
	g8 = int32(*(*uint8)(unsafe.Add(b, uint32(H+(ar+d)))))
	*(*int32)(unsafe.Add(b, uint32(n)+268)) = bp
	*(*int32)(unsafe.Add(b, uint32(n)+268)) = dO
	g9 = g7&dO | g8&bp
	*(*uint8)(unsafe.Add(b, uint32(H+l2))) = uint8(g9)
	as = H + 1
	if c <= H+(ar+1) {
		at = as
		goto i
	}
	if as < c {
		H = as
		goto b3
	}
	at = as
i:
	m.StepsLeft = a - 1
	Fn11758(m, ak, 9059171, 0)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	bq = at
s:
	m.G0 = n + 272
	K = bq
	goto e
bS:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8941032)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dr = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, dr, dr)
	b = m.M
	a = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	bq = -1
	goto s
bT:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8941032)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	ds = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786688, ds, ds)
	b = m.M
	a = m.StepsLeft
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	bq = -1
	goto s
r:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8941032)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	dP = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 786691, dP, dP)
	b = m.M
	a = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	at = -1
	goto i
bV:
	am = -1
	goto bW
bX:
	ao = dC
	dD = an
	bn = 0
b4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dE = int32(*(*uint8)(unsafe.Add(b, uint32(ao+d))))
	if dE != 0 {
		goto b5
	}
	ap = bn ^ -1
b6:
	*(*int32)(unsafe.Add(b, uint32(n)+268)) = ap
	dF = -1
	dG = ap ^ dF
	*(*int32)(unsafe.Add(b, uint32(n)+268)) = dG
	dH = dG&dD | ao&ap
	if dE != 0 {
		goto b7
	}
	dI = dF
b8:
	dJ = ao + 1
	if c != dJ {
		ao = dJ
		dD = dH
		bn = dI
		goto b4
	}
	aq = dH
	goto bY
b5:
	ap = 0
	goto b6
b7:
	dI = bn
	goto b8
bZ:
	dK = (9 - aq | aq) >> 31
	goto b0
b1:
	R = dK
	goto b2
bx:
	m.StepsLeft = a - 1
	Fn11750(m)
	b = m.M
	a = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11751(m, 9059171, 0, 8941068)
	b = m.M
	a = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dS = 0
	m.StepsLeft = a - 1
	Fn11752(m, 4, 159, dS, dS)
	b = m.M
	a = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	aB = br
	goto h
bz:
	dZ = ho
	goto bA
bB:
	d3 = hp
	goto bC
bD:
	d4 = 0
	hq = int32(*(*uint8)(unsafe.Add(b, uint32(bv-base.B2i32(bw != d4)))))
	if bw != 0 {
		goto b9
	}
	d5 = d4
ca:
	*(*uint8)(unsafe.Add(b, uint32(d0-1))) = uint8(d5)
	goto bE
b9:
	d5 = hq
	goto ca
bG:
	ax = 0
	goto bH
bI:
	ec = by
	goto bJ
bK:
	D = 1
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c-D < 12 {
		goto t
	}
	if D&(S-10) != 0 {
		goto cc
	}
	B = 0
cd:
	I = B ^ -1
	bA = ay - D
	if bA != 1 {
		goto ce
	}
	eo = 11
cf:
	bB = eo + u
	hz = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	hA = int32(*(*uint8)(unsafe.Add(b, uint32(bB+D))))
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = I
	hB = hz&I | B&hA
	*(*uint8)(unsafe.Add(b, uint32(bB))) = uint8(hB)
t:
	ep = D << 1
	if ep < ay {
		D = ep
		goto cb
	}
	goto bL
cc:
	B = 255
	goto cd
ce:
	U = 0
cg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eh = U + u
	ei = 11
	ej = eh + ei
	ht = int32(*(*uint8)(unsafe.Add(b, uint32(ej))))
	ek = U + (D + u)
	hu = int32(*(*uint8)(unsafe.Add(b, uint32(ek+ei))))
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = I
	hv = ht&I | hu&B
	*(*uint8)(unsafe.Add(b, uint32(ej))) = uint8(hv)
	el = 12
	em = eh + el
	hw = int32(*(*uint8)(unsafe.Add(b, uint32(em))))
	hx = int32(*(*uint8)(unsafe.Add(b, uint32(ek+el))))
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = I
	hy = hw&I | hx&B
	*(*uint8)(unsafe.Add(b, uint32(em))) = uint8(hy)
	en = U + 2
	if bA&-2 != en {
		U = en
		goto cg
	}
	if bA&1 == 0 {
		goto t
	}
	eo = U + 13
	goto cf
bM:
	er = (9 - S | eb) >> 31
	goto bN
bO:
	J = eq
	goto bP
bQ:
	bC = u + 11
	az = l2
	bD = S - c + 1
	es = eg
ch:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hC = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	hD = int32(*(*uint8)(unsafe.Add(b, uint32(bC))))
	bE = (bD | T) >> 31 & (J & 255)
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = bE
	et = bE ^ -1
	*(*int32)(unsafe.Add(b, uint32(k)+12)) = et
	hE = hC&et | hD&bE
	*(*uint8)(unsafe.Add(b, uint32(az))) = uint8(hE)
	aA = 1
	eu = es - aA
	if eu != 0 {
		bC = bC + aA
		az = az + aA
		bD = bD + aA
		es = eu
		goto ch
	}
	goto bR
au:
	ey = *(*int32)(unsafe.Add(b, uint32(e)+36))
	if ey != 0 {
		goto ci
	}
	hO = *(*int32)(unsafe.Add(b, uint32(e)+24))
	ez = hO - 1
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = ez
	bF = *(*int32)(unsafe.Add(b, uint32(e)+32))
	hP = *(*int32)(unsafe.Add(b, uint32(e)+20))
	aC = *(*int32)(unsafe.Add(b, uint32(hP+ez<<2)))
	if uint32(bF) <= uint32(aC) {
		goto u
	}
	bG = *(*int32)(unsafe.Add(b, uint32(e)+12))
	aD = bF - aC
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = bG - aD
	bH = 1
	eA = (bG - bH) & 15
	if aD&bH == 0 {
		bJ = aD
		bK = eA
		goto v
	}
	bI = 1
	eB = aD - bI
	if bG&15 != bI {
		bJ = eB
		bK = eA - bI
		goto v
	}
	hQ = *(*int32)(unsafe.Add(b, uint32(e)+4))
	hR = *(*int32)(unsafe.Add(b, uint32(hQ)+320))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = hR
	bJ = eB
	bK = 15
v:
	if bF == aC+bH {
		goto u
	}
	eC = bJ
	bL = bK
cj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bL == 0 {
		goto ck
	}
	bM = bL - 1
cl:
	if bM != 0 {
		goto cm
	}
	hU = *(*int32)(unsafe.Add(b, uint32(e)+4))
	hV = *(*int32)(unsafe.Add(b, uint32(hU)+320))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = hV
	eD = 15
cn:
	eE = eC - 2
	if eE != 0 {
		eC = eE
		bL = eD
		goto cj
	}
u:
	*(*int32)(unsafe.Add(b, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(b, uint32(e)+32)) = aC
	goto n
ci:
	*(*int32)(unsafe.Add(b, uint32(e)+36)) = ey - 1
	goto n
ck:
	hS = *(*int32)(unsafe.Add(b, uint32(e)+4))
	hT = *(*int32)(unsafe.Add(b, uint32(hS)+320))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = hT
	bM = 15
	goto cl
cm:
	eD = bM - 1
	goto cn
}
func Fn19291(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var lG, N, eB, eC, eD, eE, dZ, ce, eF, lH, lI, eG, lJ, lK, lL, lM int32
	var lN, lO, lP, lQ, lR, lS, eH, a6, eI, bE, eJ, eK, d0, lT, cf, eL int32
	var cg, eM, lU, eN, eO, eP, c, O, P, eQ, ch, eR, lV, lW, lX, eS int32
	var eT, a7, eU, bF, eV, eW, d1, lY, ci, eX, cj, eY, lZ, eZ, e0, e1 int32
	var d, Q, R, e2, ck, e3, l2, l3, l4, e4, e5, a8, e6, bG, e7, e8 int32
	var d2, l5, cl, e9, cm, fa, l6, fb, fc, fd, e, S, T, fe, cn, ff int32
	var l7, l8, l9, fg, fh, a9, fi, bH, fj, fk, d3, ma, co, fl, cp, fm int32
	var mb, fn, fo, fp, f, U, V, fq, cq, fr, mc, md, me, fs, ft, ba int32
	var fu, bI, fv, fw, d4, mf, cr, fx, cs, fy, mg, fz, fA, fB, g, W int32
	var X, fC, ct, fD, mh, mi, mj, fE, fF, bb, fG, bJ, fH, fI, d5, mk int32
	var cu, fJ, cv, fK, ml, fL, fM, fN, h, Y, Z, fO, cw, fP, mm, mn int32
	var mo, fQ, fR, bc, fS, bK, fT, fU, d6, mp, cx, fV, cy, fW, mq, fX int32
	var fY, fZ, i, aa, ab, f0, cz, f1, mr, ms, mt, f2, f3, bd, f4, bL int32
	var f5, f6, d7, mu, cA, f7, cB, f8, mv, f9, ga, gb, j, ac, ad, gc int32
	var cC, gd, mw, mx, my, ge, gf, be, gg, bM, gh, gi, d8, mz, cD, gj int32
	var cE, gk, mA, gl, gm, gn, k, ae, af, gp, cF, gq, mB, mC, mD, gr int32
	var gs, bf, gt, bN, gu, gv, d9, mE, cG, gw, cH, gx, mF, gy, gz, gA int32
	var l, ag, ah, gB, cI, gC, mG, mH, mI, gD, gE, bg, gF, bO, gG, gH int32
	var ea, mJ, cJ, gI, cK, gJ, mK, gK, gL, gM, n, ai, aj, gN, cL, gO int32
	var mL, mM, mN, gP, gQ, bh, gR, bP, gS, gT, eb, mO, cM, gU, cN, gV int32
	var mP, gW, gX, gY, o, ak, al, gZ, cO, g0, mQ, mR, mS, g1, g2, bi int32
	var g3, bQ, g4, g5, ec, mT, cP, g6, cQ, g7, mU, g8, g9, ha, p, am int32
	var an, hb, cR, hc, mV, mW, mX, hd, he, bj, hf, bR, hg, hh, ed, mY int32
	var cS, hi, cT, hj, mZ, hk, hl, hm, q, ao, ap, hn, cU, ho, m0, m1 int32
	var m2, hp, hq, bk, hr, bS, hs, ht, ee, m3, cV, hu, cW, hv, m4, hw int32
	var hx, hy, r, aq, ar, hz, cX, hA, m5, m6, m7, hB, hC, bl, hD, bT int32
	var hE, hF, ef, m8, cY, hG, cZ, hH, m9, hI, hJ, hK, s, as, at, hL int32
	var c0, hM, na, nb, nc, hN, hO, bm, hP, bU, hQ, hR, eg, nd, c1, hS int32
	var c2, hT, ne, hU, hV, hW, t, au, av, hX, c3, hY, nf, ng, nh, hZ int32
	var h0, bn, h1, bV, h2, h3, eh, ni, c4, h4, c5, h5, nj, h6, h7, h8 int32
	var u, aw, ax, h9, c6, ia, nk, nl, nm, ib, ic, bo, id, bW, ie, ig int32
	var ei, nn, c7, ih, c8, ii, no, ij, ik, il, v, ay, az, im, c9, in int32
	var np, nq, nr, io, ip, ns, nt, iq, bp, ir, bX, is, it, ej, nu, da int32
	var iu, db, iv, nv, iw, ix, iy, w, aA, aB, iz, dc, iA, nw, nx, ny int32
	var iB, iC, bq, iD, bY, iE, iF, ek, nz, dd, iG, de, iH, nA, iI, iJ int32
	var iK, x, aC, aD, iL, df, iM, nB, nC, nD, iN, iO, br, iP, bZ, iQ int32
	var iR, el, nE, dg, iS, dh, iT, nF, iU, iV, iW, y, aE, aF, iX, di int32
	var iY, nG, nH, nI, iZ, i0, bs, i1, b0, i2, i3, em, nJ, dj, i4, dk int32
	var i5, nK, i6, i7, i8, z, aG, aH, i9, dl, ja, nL, nM, nN, jb, jc int32
	var bt, jd, b1, je, jf, en, nO, dm, jg, dn, jh, nP, ji, jj, jk, A int32
	var aI, aJ, jl, do, jm, nQ, nR, nS, jn, jo, bu, jp, b2, jq, jr, eo int32
	var nT, dp, js, dq, jt, nU, ju, jv, jw, B, aK, aL, jx, dr, jy, nV int32
	var nW, nX, jz, jA, bv, jB, b3, jC, jD, ep, nY, ds, jE, dt, jF, nZ int32
	var jG, jH, jI, C, aM, aN, jJ, du, jK, n0, n1, n2, jL, jM, bw, jN int32
	var b4, jO, jP, eq, n3, dv, jQ, dw, jR, n4, jS, jT, jU, D, aO, aP int32
	var jV, dx, jW, n5, n6, n7, jX, jY, bx, jZ, b5, j0, j1, er, n8, dy int32
	var j2, dz, j3, n9, j4, j5, j6, E, aQ, aR, j7, dA, j8, oa, ob, oc int32
	var j9, ka, by, kb, b6, kc, kd, es, od, dB, ke, dC, kf, oe, kg, kh int32
	var ki, F, aS, aT, kj, dD, kk, of, og, oh, kl, km, bz, kn, b7, ko int32
	var kp, et, oi, dE, kq, dF, kr, oj, ks, kt, ku, G, aU, aV, kv, dG int32
	var kw, ok, ol, om, kx, ky, bA, kz, b8, kA, kB, eu, on, dH, kC, dI int32
	var kD, oo, kE, kF, kG, H, aW, aX, kH, dJ, kI, op, oq, or, kJ, kK int32
	var bB, kL, b9, kM, kN, ev, os, dK, kO, dL, kP, ot, kQ, kR, kS, I int32
	var aY, aZ, kT, dM, kU, ou, ov, ow, kV, kW, bC, kX, ca, kY, kZ, ew int32
	var ox, dN, k0, dO, k1, oy, k2, k3, k4, J, a0, a1, k5, dP, k6, oz int32
	var oA, oB, k7, k8, bD, k9, cb, la, lb, ex, oC, dQ, lc, dR, ld, oD int32
	var le, lf, lg, K, a2, a3, lh, dS, li, oE, oF, oG, lj, lk, oH, ll int32
	var oI, oJ, oK, dT, cc, lm, cd, ln, lo, ey, oL, dU, lp, dV, lq, oM int32
	var lr, ls, lt, L, a4, a5, lu, ez, oN, lv, lw, dW, lx, oO, oP, oQ int32
	var oR, oS, ly, lz, lA, lB, oT, oU, dX, oV, dY, lC, lD, eA, oW, oX int32
	var oY, oZ, o0, lE, o1, o2, lF, o3, o4, o5 int32
	var o6, o7, o8, o9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lL, lO, lP, lR, lW, l3, l8, md, mi, mn, ms, mx, mC, mH, mM, mR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mW, m1, m6, nb, ng, nl, nq, ns, nx, nC, nH, nM, nR, nW, n1, n6
	_, _, _, _, _, _, _, _, _, _ = ob, og, ol, oq, ov, oA, oF, oR, o1, o3
	lG = m.G0
	N = lG - 432
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+420)) = 0
	eB = 809
	*(*int32)(unsafe.Add(a, uint32(N)+416)) = l0 + eB
	eC = 652
	*(*int32)(unsafe.Add(a, uint32(N)+412)) = l0 + eC
	eD = l1 + eB
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = eD
	eE = l1 + eC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = eE
	dZ = N + 208
	ce = N + 4
	eF = N + 420
	m.StepsLeft = b - 1
	Fn16687(m, dZ, ce, 1, eF)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+428)) = eD
	*(*int32)(unsafe.Add(a, uint32(N)+424)) = eE
	m.StepsLeft = b - 1
	Fn16687(m, ce, N+424, 0, eF)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	eG = N + 412
	lJ = *(*int32)(unsafe.Add(a, uint32(eG)))
	lK = *(*int32)(unsafe.Add(a, uint32(dZ)+32))
	m.StepsLeft = b - 1
	lL = Fn23707(m, lJ, lK)
	a = m.M
	b = m.StepsLeft
	lM = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(ce)+32))
	m.StepsLeft = b - 1
	lO = Fn23707(m, lM, lN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lP = Fn15938(m, ce)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lR = Fn15938(m, dZ)
	a = m.M
	b = m.StepsLeft
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if eH == 0 {
		goto aq
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	eI = 1
	if uint32(a6) <= uint32(eI) {
		goto ar
	}
	bE = a6
as:
	eJ = bE << 6
	if 67108863 < uint32(a6) {
		goto at
	}
	eK = eJ | 4
au:
	m.StepsLeft = b - 1
	d0 = Fn15493(m, eK)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if d0 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = bE
	cf = d0 + 4
	eL = bE & 7
	if eL != 0 {
		goto av
	}
	eP = cf
aw:
	if 7 <= uint32((bE-1)&67108863) {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cf
	if a6 <= 0 {
		goto g
	}
	ch = 0
	eR = a6
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	lW = Fn15614(m, lV+ch, ch+eH)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	eS = eR - 1
	if eS != 0 {
		ch = ch - -64
		eR = eS
		goto az
	}
g:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if eT == 0 {
		goto aA
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a7
	eU = 1
	if uint32(a7) <= uint32(eU) {
		goto aB
	}
	bF = a7
aC:
	eV = bF << 6
	if 67108863 < uint32(a7) {
		goto aD
	}
	eW = eV | 4
aE:
	m.StepsLeft = b - 1
	d1 = Fn15493(m, eW)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if d1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = bF
	ci = d1 + 4
	eX = bF & 7
	if eX != 0 {
		goto aF
	}
	e1 = ci
aG:
	if 7 <= uint32((bF-1)&67108863) {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ci
	if a7 <= 0 {
		goto i
	}
	ck = 0
	e3 = a7
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	l3 = Fn15614(m, l2+ck, ck+eT)
	a = m.M
	b = m.StepsLeft
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	e4 = e3 - 1
	if e4 != 0 {
		ck = ck - -64
		e3 = e4
		goto aJ
	}
i:
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e5 == 0 {
		goto aK
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a8
	e6 = 1
	if uint32(a8) <= uint32(e6) {
		goto aL
	}
	bG = a8
aM:
	e7 = bG << 6
	if 67108863 < uint32(a8) {
		goto aN
	}
	e8 = e7 | 4
aO:
	m.StepsLeft = b - 1
	d2 = Fn15493(m, e8)
	a = m.M
	b = m.StepsLeft
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	if d2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = bG
	cl = d2 + 4
	e9 = bG & 7
	if e9 != 0 {
		goto aP
	}
	fd = cl
aQ:
	if 7 <= uint32((bG-1)&67108863) {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cl
	if a8 <= 0 {
		goto k
	}
	cn = 0
	ff = a8
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	l8 = Fn15614(m, l7+cn, cn+e5)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	fg = ff - 1
	if fg != 0 {
		cn = cn - -64
		ff = fg
		goto aT
	}
k:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if fh == 0 {
		goto aU
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a9
	fi = 1
	if uint32(a9) <= uint32(fi) {
		goto aV
	}
	bH = a9
aW:
	fj = bH << 6
	if 67108863 < uint32(a9) {
		goto aX
	}
	fk = fj | 4
aY:
	m.StepsLeft = b - 1
	d3 = Fn15493(m, fk)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	if d3 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = bH
	co = d3 + 4
	fl = bH & 7
	if fl != 0 {
		goto aZ
	}
	fp = co
a0:
	if 7 <= uint32((bH-1)&67108863) {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = co
	if a9 <= 0 {
		goto m
	}
	cq = 0
	fr = a9
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	md = Fn15614(m, mc+cq, cq+fh)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	fs = fr - 1
	if fs != 0 {
		cq = cq - -64
		fr = fs
		goto a3
	}
m:
	ft = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ft == 0 {
		goto a4
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ba
	fu = 1
	if uint32(ba) <= uint32(fu) {
		goto a5
	}
	bI = ba
a6:
	fv = bI << 6
	if 67108863 < uint32(ba) {
		goto a7
	}
	fw = fv | 4
a8:
	m.StepsLeft = b - 1
	d4 = Fn15493(m, fw)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if d4 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = bI
	cr = d4 + 4
	fx = bI & 7
	if fx != 0 {
		goto a9
	}
	fB = cr
ba:
	if 7 <= uint32((bI-1)&67108863) {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cr
	if ba <= 0 {
		goto o
	}
	ct = 0
	fD = ba
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.StepsLeft = b - 1
	mi = Fn15614(m, mh+ct, ct+ft)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	fE = fD - 1
	if fE != 0 {
		ct = ct - -64
		fD = fE
		goto bd
	}
o:
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if fF == 0 {
		goto be
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bb
	fG = 1
	if uint32(bb) <= uint32(fG) {
		goto bf
	}
	bJ = bb
bg:
	fH = bJ << 6
	if 67108863 < uint32(bb) {
		goto bh
	}
	fI = fH | 4
bi:
	m.StepsLeft = b - 1
	d5 = Fn15493(m, fI)
	a = m.M
	b = m.StepsLeft
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if d5 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = bJ
	cu = d5 + 4
	fJ = bJ & 7
	if fJ != 0 {
		goto bj
	}
	fN = cu
bk:
	if 7 <= uint32((bJ-1)&67108863) {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cu
	if bb <= 0 {
		goto q
	}
	cw = 0
	fP = bb
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	m.StepsLeft = b - 1
	mn = Fn15614(m, mm+cw, cw+fF)
	a = m.M
	b = m.StepsLeft
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	fQ = fP - 1
	if fQ != 0 {
		cw = cw - -64
		fP = fQ
		goto bn
	}
q:
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if fR == 0 {
		goto bo
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = bc
	fS = 1
	if uint32(bc) <= uint32(fS) {
		goto bp
	}
	bK = bc
bq:
	fT = bK << 6
	if 67108863 < uint32(bc) {
		goto br
	}
	fU = fT | 4
bs:
	m.StepsLeft = b - 1
	d6 = Fn15493(m, fU)
	a = m.M
	b = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if d6 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = bK
	cx = d6 + 4
	fV = bK & 7
	if fV != 0 {
		goto bt
	}
	fZ = cx
bu:
	if 7 <= uint32((bK-1)&67108863) {
		goto bv
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cx
	if bc <= 0 {
		goto s
	}
	cz = 0
	f1 = bc
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	m.StepsLeft = b - 1
	ms = Fn15614(m, mr+cz, cz+fR)
	a = m.M
	b = m.StepsLeft
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	f2 = f1 - 1
	if f2 != 0 {
		cz = cz - -64
		f1 = f2
		goto bx
	}
s:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if f3 == 0 {
		goto by
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bd
	f4 = 1
	if uint32(bd) <= uint32(f4) {
		goto bz
	}
	bL = bd
bA:
	f5 = bL << 6
	if 67108863 < uint32(bd) {
		goto bB
	}
	f6 = f5 | 4
bC:
	m.StepsLeft = b - 1
	d7 = Fn15493(m, f6)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	if d7 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = bL
	cA = d7 + 4
	f7 = bL & 7
	if f7 != 0 {
		goto bD
	}
	gb = cA
bE:
	if 7 <= uint32((bL-1)&67108863) {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cA
	if bd <= 0 {
		goto u
	}
	cC = 0
	gd = bd
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	mx = Fn15614(m, mw+cC, cC+f3)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	ge = gd - 1
	if ge != 0 {
		cC = cC - -64
		gd = ge
		goto bH
	}
u:
	gf = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if gf == 0 {
		goto bI
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = be
	gg = 1
	if uint32(be) <= uint32(gg) {
		goto bJ
	}
	bM = be
bK:
	gh = bM << 6
	if 67108863 < uint32(be) {
		goto bL
	}
	gi = gh | 4
bM:
	m.StepsLeft = b - 1
	d8 = Fn15493(m, gi)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if d8 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = bM
	cD = d8 + 4
	gj = bM & 7
	if gj != 0 {
		goto bN
	}
	gn = cD
bO:
	if 7 <= uint32((bM-1)&67108863) {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cD
	if be <= 0 {
		goto w
	}
	cF = 0
	gq = be
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	m.StepsLeft = b - 1
	mC = Fn15614(m, mB+cF, cF+gf)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	gr = gq - 1
	if gr != 0 {
		cF = cF - -64
		gq = gr
		goto bR
	}
w:
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if gs == 0 {
		goto bS
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bf
	gt = 1
	if uint32(bf) <= uint32(gt) {
		goto bT
	}
	bN = bf
bU:
	gu = bN << 6
	if 67108863 < uint32(bf) {
		goto bV
	}
	gv = gu | 4
bW:
	m.StepsLeft = b - 1
	d9 = Fn15493(m, gv)
	a = m.M
	b = m.StepsLeft
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	if d9 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = bN
	cG = d9 + 4
	gw = bN & 7
	if gw != 0 {
		goto bX
	}
	gA = cG
bY:
	if 7 <= uint32((bN-1)&67108863) {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = cG
	if bf <= 0 {
		goto y
	}
	cI = 0
	gC = bf
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.StepsLeft = b - 1
	mH = Fn15614(m, mG+cI, cI+gs)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	gD = gC - 1
	if gD != 0 {
		cI = cI - -64
		gC = gD
		goto b1
	}
y:
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if gE == 0 {
		goto b2
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bg
	gF = 1
	if uint32(bg) <= uint32(gF) {
		goto b3
	}
	bO = bg
b4:
	gG = bO << 6
	if 67108863 < uint32(bg) {
		goto b5
	}
	gH = gG | 4
b6:
	m.StepsLeft = b - 1
	ea = Fn15493(m, gH)
	a = m.M
	b = m.StepsLeft
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	if ea == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = bO
	cJ = ea + 4
	gI = bO & 7
	if gI != 0 {
		goto b7
	}
	gM = cJ
b8:
	if 7 <= uint32((bO-1)&67108863) {
		goto b9
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cJ
	if bg <= 0 {
		goto A
	}
	cL = 0
	gO = bg
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m.StepsLeft = b - 1
	mM = Fn15614(m, mL+cL, cL+gE)
	a = m.M
	b = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	gP = gO - 1
	if gP != 0 {
		cL = cL - -64
		gO = gP
		goto cb
	}
A:
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if gQ == 0 {
		goto cc
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bh
	gR = 1
	if uint32(bh) <= uint32(gR) {
		goto cd
	}
	bP = bh
ce:
	gS = bP << 6
	if 67108863 < uint32(bh) {
		goto cf
	}
	gT = gS | 4
cg:
	m.StepsLeft = b - 1
	eb = Fn15493(m, gT)
	a = m.M
	b = m.StepsLeft
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	if eb == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = bP
	cM = eb + 4
	gU = bP & 7
	if gU != 0 {
		goto ch
	}
	gY = cM
ci:
	if 7 <= uint32((bP-1)&67108863) {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cM
	if bh <= 0 {
		goto C
	}
	cO = 0
	g0 = bh
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	m.StepsLeft = b - 1
	mR = Fn15614(m, mQ+cO, cO+gQ)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	g1 = g0 - 1
	if g1 != 0 {
		cO = cO - -64
		g0 = g1
		goto cl
	}
C:
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if g2 == 0 {
		goto cm
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bi
	g3 = 1
	if uint32(bi) <= uint32(g3) {
		goto cn
	}
	bQ = bi
co:
	g4 = bQ << 6
	if 67108863 < uint32(bi) {
		goto cp
	}
	g5 = g4 | 4
cq:
	m.StepsLeft = b - 1
	ec = Fn15493(m, g5)
	a = m.M
	b = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	if ec == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = bQ
	cP = ec + 4
	g6 = bQ & 7
	if g6 != 0 {
		goto cr
	}
	ha = cP
cs:
	if 7 <= uint32((bQ-1)&67108863) {
		goto ct
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cP
	if bi <= 0 {
		goto E
	}
	cR = 0
	hc = bi
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	m.StepsLeft = b - 1
	mW = Fn15614(m, mV+cR, cR+g2)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	hd = hc - 1
	if hd != 0 {
		cR = cR - -64
		hc = hd
		goto cv
	}
E:
	he = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if he == 0 {
		goto cw
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bj
	hf = 1
	if uint32(bj) <= uint32(hf) {
		goto cx
	}
	bR = bj
cy:
	hg = bR << 6
	if 67108863 < uint32(bj) {
		goto cz
	}
	hh = hg | 4
cA:
	m.StepsLeft = b - 1
	ed = Fn15493(m, hh)
	a = m.M
	b = m.StepsLeft
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	if ed == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = bR
	cS = ed + 4
	hi = bR & 7
	if hi != 0 {
		goto cB
	}
	hm = cS
cC:
	if 7 <= uint32((bR-1)&67108863) {
		goto cD
	}
cE:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cS
	if bj <= 0 {
		goto G
	}
	cU = 0
	ho = bj
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = b - 1
	m1 = Fn15614(m, m0+cU, cU+he)
	a = m.M
	b = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	hp = ho - 1
	if hp != 0 {
		cU = cU - -64
		ho = hp
		goto cF
	}
G:
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if hq == 0 {
		goto cG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bk
	hr = 1
	if uint32(bk) <= uint32(hr) {
		goto cH
	}
	bS = bk
cI:
	hs = bS << 6
	if 67108863 < uint32(bk) {
		goto cJ
	}
	ht = hs | 4
cK:
	m.StepsLeft = b - 1
	ee = Fn15493(m, ht)
	a = m.M
	b = m.StepsLeft
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	if ee == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = bS
	cV = ee + 4
	hu = bS & 7
	if hu != 0 {
		goto cL
	}
	hy = cV
cM:
	if 7 <= uint32((bS-1)&67108863) {
		goto cN
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cV
	if bk <= 0 {
		goto I
	}
	cX = 0
	hA = bk
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	m6 = Fn15614(m, m5+cX, cX+hq)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	hB = hA - 1
	if hB != 0 {
		cX = cX - -64
		hA = hB
		goto cP
	}
I:
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if hC == 0 {
		goto cQ
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bl
	hD = 1
	if uint32(bl) <= uint32(hD) {
		goto cR
	}
	bT = bl
cS:
	hE = bT << 6
	if 67108863 < uint32(bl) {
		goto cT
	}
	hF = hE | 4
cU:
	m.StepsLeft = b - 1
	ef = Fn15493(m, hF)
	a = m.M
	b = m.StepsLeft
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if ef == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = bT
	cY = ef + 4
	hG = bT & 7
	if hG != 0 {
		goto cV
	}
	hK = cY
cW:
	if 7 <= uint32((bT-1)&67108863) {
		goto cX
	}
cY:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = cY
	if bl <= 0 {
		goto K
	}
	c0 = 0
	hM = bl
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	na = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m.StepsLeft = b - 1
	nb = Fn15614(m, na+c0, c0+hC)
	a = m.M
	b = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	hN = hM - 1
	if hN != 0 {
		c0 = c0 - -64
		hM = hN
		goto cZ
	}
K:
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if hO == 0 {
		goto c0
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bm
	hP = 1
	if uint32(bm) <= uint32(hP) {
		goto c1
	}
	bU = bm
c2:
	hQ = bU << 6
	if 67108863 < uint32(bm) {
		goto c3
	}
	hR = hQ | 4
c4:
	m.StepsLeft = b - 1
	eg = Fn15493(m, hR)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if eg == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = bU
	c1 = eg + 4
	hS = bU & 7
	if hS != 0 {
		goto c5
	}
	hW = c1
c6:
	if 7 <= uint32((bU-1)&67108863) {
		goto c7
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = c1
	if bm <= 0 {
		goto M
	}
	c3 = 0
	hY = bm
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	m.StepsLeft = b - 1
	ng = Fn15614(m, nf+c3, c3+hO)
	a = m.M
	b = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	hZ = hY - 1
	if hZ != 0 {
		c3 = c3 - -64
		hY = hZ
		goto c9
	}
M:
	h0 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if h0 == 0 {
		goto da
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bn
	h1 = 1
	if uint32(bn) <= uint32(h1) {
		goto db
	}
	bV = bn
dc:
	h2 = bV << 6
	if 67108863 < uint32(bn) {
		goto dd
	}
	h3 = h2 | 4
de:
	m.StepsLeft = b - 1
	eh = Fn15493(m, h3)
	a = m.M
	b = m.StepsLeft
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	if eh == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = bV
	c4 = eh + 4
	h4 = bV & 7
	if h4 != 0 {
		goto df
	}
	h8 = c4
dg:
	if 7 <= uint32((bV-1)&67108863) {
		goto dh
	}
di:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c4
	if bn <= 0 {
		goto O
	}
	c6 = 0
	ia = bn
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nk = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	m.StepsLeft = b - 1
	nl = Fn15614(m, nk+c6, c6+h0)
	a = m.M
	b = m.StepsLeft
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	ib = ia - 1
	if ib != 0 {
		c6 = c6 - -64
		ia = ib
		goto dj
	}
O:
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if ic == 0 {
		goto dk
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bo
	id = 1
	if uint32(bo) <= uint32(id) {
		goto dl
	}
	bW = bo
dm:
	ie = bW << 6
	if 67108863 < uint32(bo) {
		goto dn
	}
	ig = ie | 4
do:
	m.StepsLeft = b - 1
	ei = Fn15493(m, ig)
	a = m.M
	b = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	if ei == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = bW
	c7 = ei + 4
	ih = bW & 7
	if ih != 0 {
		goto dp
	}
	il = c7
dq:
	if 7 <= uint32((bW-1)&67108863) {
		goto dr
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = c7
	if bo <= 0 {
		goto Q
	}
	c9 = 0
	in = bo
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	np = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	m.StepsLeft = b - 1
	nq = Fn15614(m, np+c9, c9+ic)
	a = m.M
	b = m.StepsLeft
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	io = in - 1
	if io != 0 {
		c9 = c9 - -64
		in = io
		goto dt
	}
Q:
	ip = 156
	m.StepsLeft = b - 1
	ns = Fn15614(m, l0+ip, l1+ip)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	if iq == 0 {
		goto du
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = bp
	ir = 1
	if uint32(bp) <= uint32(ir) {
		goto dv
	}
	bX = bp
dw:
	is = bX << 6
	if 67108863 < uint32(bp) {
		goto dx
	}
	it = is | 4
dy:
	m.StepsLeft = b - 1
	ej = Fn15493(m, it)
	a = m.M
	b = m.StepsLeft
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	if ej == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = bX
	da = ej + 4
	iu = bX & 7
	if iu != 0 {
		goto dz
	}
	iy = da
dA:
	if 7 <= uint32((bX-1)&67108863) {
		goto dB
	}
dC:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = da
	if bp <= 0 {
		goto S
	}
	dc = 0
	iA = bp
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	m.StepsLeft = b - 1
	nx = Fn15614(m, nw+dc, dc+iq)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	iB = iA - 1
	if iB != 0 {
		dc = dc - -64
		iA = iB
		goto dD
	}
S:
	iC = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	if iC == 0 {
		goto dE
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = bq
	iD = 1
	if uint32(bq) <= uint32(iD) {
		goto dF
	}
	bY = bq
dG:
	iE = bY << 6
	if 67108863 < uint32(bq) {
		goto dH
	}
	iF = iE | 4
dI:
	m.StepsLeft = b - 1
	ek = Fn15493(m, iF)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	if ek == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = bY
	dd = ek + 4
	iG = bY & 7
	if iG != 0 {
		goto dJ
	}
	iK = dd
dK:
	if 7 <= uint32((bY-1)&67108863) {
		goto dL
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = dd
	if bq <= 0 {
		goto U
	}
	df = 0
	iM = bq
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	m.StepsLeft = b - 1
	nC = Fn15614(m, nB+df, df+iC)
	a = m.M
	b = m.StepsLeft
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	iN = iM - 1
	if iN != 0 {
		df = df - -64
		iM = iN
		goto dN
	}
U:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	if iO == 0 {
		goto dO
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = br
	iP = 1
	if uint32(br) <= uint32(iP) {
		goto dP
	}
	bZ = br
dQ:
	iQ = bZ << 6
	if 67108863 < uint32(br) {
		goto dR
	}
	iR = iQ | 4
dS:
	m.StepsLeft = b - 1
	el = Fn15493(m, iR)
	a = m.M
	b = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if el == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = bZ
	dg = el + 4
	iS = bZ & 7
	if iS != 0 {
		goto dT
	}
	iW = dg
dU:
	if 7 <= uint32((bZ-1)&67108863) {
		goto dV
	}
dW:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = dg
	if br <= 0 {
		goto W
	}
	di = 0
	iY = br
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	m.StepsLeft = b - 1
	nH = Fn15614(m, nG+di, di+iO)
	a = m.M
	b = m.StepsLeft
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	iZ = iY - 1
	if iZ != 0 {
		di = di - -64
		iY = iZ
		goto dX
	}
W:
	i0 = *(*int32)(unsafe.Add(a, uint32(l1)+244))
	if i0 == 0 {
		goto dY
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = bs
	i1 = 1
	if uint32(bs) <= uint32(i1) {
		goto dZ
	}
	b0 = bs
d0:
	i2 = b0 << 6
	if 67108863 < uint32(bs) {
		goto d1
	}
	i3 = i2 | 4
d2:
	m.StepsLeft = b - 1
	em = Fn15493(m, i3)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if em == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = b0
	dj = em + 4
	i4 = b0 & 7
	if i4 != 0 {
		goto d3
	}
	i8 = dj
d4:
	if 7 <= uint32((b0-1)&67108863) {
		goto d5
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = dj
	if bs <= 0 {
		goto Y
	}
	dl = 0
	ja = bs
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	m.StepsLeft = b - 1
	nM = Fn15614(m, nL+dl, dl+i0)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	jb = ja - 1
	if jb != 0 {
		dl = dl - -64
		ja = jb
		goto d7
	}
Y:
	jc = *(*int32)(unsafe.Add(a, uint32(l1)+252))
	if jc == 0 {
		goto d8
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = bt
	jd = 1
	if uint32(bt) <= uint32(jd) {
		goto d9
	}
	b1 = bt
ea:
	je = b1 << 6
	if 67108863 < uint32(bt) {
		goto eb
	}
	jf = je | 4
ec:
	m.StepsLeft = b - 1
	en = Fn15493(m, jf)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	if en == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = b1
	dm = en + 4
	jg = b1 & 7
	if jg != 0 {
		goto ed
	}
	jk = dm
ee:
	if 7 <= uint32((b1-1)&67108863) {
		goto ef
	}
eg:
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = dm
	if bt <= 0 {
		goto aa
	}
	do = 0
	jm = bt
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	m.StepsLeft = b - 1
	nR = Fn15614(m, nQ+do, do+jc)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	jn = jm - 1
	if jn != 0 {
		do = do - -64
		jm = jn
		goto eh
	}
aa:
	jo = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	if jo == 0 {
		goto ei
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = bu
	jp = 1
	if uint32(bu) <= uint32(jp) {
		goto ej
	}
	b2 = bu
ek:
	jq = b2 << 6
	if 67108863 < uint32(bu) {
		goto el
	}
	jr = jq | 4
em:
	m.StepsLeft = b - 1
	eo = Fn15493(m, jr)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if eo == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = b2
	dp = eo + 4
	js = b2 & 7
	if js != 0 {
		goto en
	}
	jw = dp
eo:
	if 7 <= uint32((b2-1)&67108863) {
		goto ep
	}
eq:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = dp
	if bu <= 0 {
		goto ac
	}
	dr = 0
	jy = bu
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	m.StepsLeft = b - 1
	nW = Fn15614(m, nV+dr, dr+jo)
	a = m.M
	b = m.StepsLeft
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	jz = jy - 1
	if jz != 0 {
		dr = dr - -64
		jy = jz
		goto er
	}
ac:
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+612))
	if jA == 0 {
		goto es
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+616))
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = bv
	jB = 1
	if uint32(bv) <= uint32(jB) {
		goto et
	}
	b3 = bv
eu:
	jC = b3 << 6
	if 67108863 < uint32(bv) {
		goto ev
	}
	jD = jC | 4
ew:
	m.StepsLeft = b - 1
	ep = Fn15493(m, jD)
	a = m.M
	b = m.StepsLeft
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if ep == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = b3
	ds = ep + 4
	jE = b3 & 7
	if jE != 0 {
		goto ex
	}
	jI = ds
ey:
	if 7 <= uint32((b3-1)&67108863) {
		goto ez
	}
eA:
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = ds
	if bv <= 0 {
		goto ae
	}
	du = 0
	jK = bv
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	m.StepsLeft = b - 1
	n1 = Fn15614(m, n0+du, du+jA)
	a = m.M
	b = m.StepsLeft
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	jL = jK - 1
	if jL != 0 {
		du = du - -64
		jK = jL
		goto eB
	}
ae:
	jM = *(*int32)(unsafe.Add(a, uint32(l1)+620))
	if jM == 0 {
		goto eC
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+624))
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = bw
	jN = 1
	if uint32(bw) <= uint32(jN) {
		goto eD
	}
	b4 = bw
eE:
	jO = b4 << 6
	if 67108863 < uint32(bw) {
		goto eF
	}
	jP = jO | 4
eG:
	m.StepsLeft = b - 1
	eq = Fn15493(m, jP)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	if eq == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = b4
	dv = eq + 4
	jQ = b4 & 7
	if jQ != 0 {
		goto eH
	}
	jU = dv
eI:
	if 7 <= uint32((b4-1)&67108863) {
		goto eJ
	}
eK:
	*(*int32)(unsafe.Add(a, uint32(l0)+620)) = dv
	if bw <= 0 {
		goto ag
	}
	dx = 0
	jW = bw
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	m.StepsLeft = b - 1
	n6 = Fn15614(m, n5+dx, dx+jM)
	a = m.M
	b = m.StepsLeft
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	jX = jW - 1
	if jX != 0 {
		dx = dx - -64
		jW = jX
		goto eL
	}
ag:
	jY = *(*int32)(unsafe.Add(a, uint32(l1)+604))
	if jY == 0 {
		goto eM
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+608))
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = bx
	jZ = 1
	if uint32(bx) <= uint32(jZ) {
		goto eN
	}
	b5 = bx
eO:
	j0 = b5 << 6
	if 67108863 < uint32(bx) {
		goto eP
	}
	j1 = j0 | 4
eQ:
	m.StepsLeft = b - 1
	er = Fn15493(m, j1)
	a = m.M
	b = m.StepsLeft
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	if er == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = b5
	dy = er + 4
	j2 = b5 & 7
	if j2 != 0 {
		goto eR
	}
	j6 = dy
eS:
	if 7 <= uint32((b5-1)&67108863) {
		goto eT
	}
eU:
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = dy
	if bx <= 0 {
		goto ai
	}
	dA = 0
	j8 = bx
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	m.StepsLeft = b - 1
	ob = Fn15614(m, oa+dA, dA+jY)
	a = m.M
	b = m.StepsLeft
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	j9 = j8 - 1
	if j9 != 0 {
		dA = dA - -64
		j8 = j9
		goto eV
	}
ai:
	ka = *(*int32)(unsafe.Add(a, uint32(l1)+636))
	if ka == 0 {
		goto eW
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = by
	kb = 1
	if uint32(by) <= uint32(kb) {
		goto eX
	}
	b6 = by
eY:
	kc = b6 << 6
	if 67108863 < uint32(by) {
		goto eZ
	}
	kd = kc | 4
e0:
	m.StepsLeft = b - 1
	es = Fn15493(m, kd)
	a = m.M
	b = m.StepsLeft
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if es == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = b6
	dB = es + 4
	ke = b6 & 7
	if ke != 0 {
		goto e1
	}
	ki = dB
e2:
	if 7 <= uint32((b6-1)&67108863) {
		goto e3
	}
e4:
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = dB
	if by <= 0 {
		goto ak
	}
	dD = 0
	kk = by
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	of = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	m.StepsLeft = b - 1
	og = Fn15614(m, of+dD, dD+ka)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	kl = kk - 1
	if kl != 0 {
		dD = dD - -64
		kk = kl
		goto e5
	}
ak:
	km = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	if km == 0 {
		goto e6
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+648))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = bz
	kn = 1
	if uint32(bz) <= uint32(kn) {
		goto e7
	}
	b7 = bz
e8:
	ko = b7 << 6
	if 67108863 < uint32(bz) {
		goto e9
	}
	kp = ko | 4
fa:
	m.StepsLeft = b - 1
	et = Fn15493(m, kp)
	a = m.M
	b = m.StepsLeft
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	if et == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = b7
	dE = et + 4
	kq = b7 & 7
	if kq != 0 {
		goto fb
	}
	ku = dE
fc:
	if 7 <= uint32((b7-1)&67108863) {
		goto fd
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = dE
	if bz <= 0 {
		goto am
	}
	dG = 0
	kw = bz
ff:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	m.StepsLeft = b - 1
	ol = Fn15614(m, ok+dG, dG+km)
	a = m.M
	b = m.StepsLeft
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	kx = kw - 1
	if kx != 0 {
		dG = dG - -64
		kw = kx
		goto ff
	}
am:
	ky = *(*int32)(unsafe.Add(a, uint32(l1)+628))
	if ky == 0 {
		goto fg
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = bA
	kz = 1
	if uint32(bA) <= uint32(kz) {
		goto fh
	}
	b8 = bA
fi:
	kA = b8 << 6
	if 67108863 < uint32(bA) {
		goto fj
	}
	kB = kA | 4
fk:
	m.StepsLeft = b - 1
	eu = Fn15493(m, kB)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if eu == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = b8
	dH = eu + 4
	kC = b8 & 7
	if kC != 0 {
		goto fl
	}
	kG = dH
fm:
	if 7 <= uint32((b8-1)&67108863) {
		goto fn
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = dH
	if bA <= 0 {
		goto ao
	}
	dJ = 0
	kI = bA
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	op = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	m.StepsLeft = b - 1
	oq = Fn15614(m, op+dJ, dJ+ky)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	kJ = kI - 1
	if kJ != 0 {
		dJ = dJ - -64
		kI = kJ
		goto fp
	}
ao:
	kK = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if kK != 0 {
		goto fq
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+268)) = 0
b:
	kW = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	if kW != 0 {
		goto fr
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+276)) = 0
c:
	k8 = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if k8 != 0 {
		goto fs
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+284)) = 0
d:
	lk = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	if lk != 0 {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+300)) = 0
fu:
	lE = 308
	m.StepsLeft = b - 1
	o1 = Fn15934(m, l0+lE, l1+lE)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 0
	lF = 512
	m.StepsLeft = b - 1
	o3 = Fn15614(m, l0+lF, l1+lF)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 == 0 {
		o5 = *(*int32)(unsafe.Add(a, uint32(l1)+600))
		*(*int32)(unsafe.Add(a, uint32(l0)+600)) = o5
		o7 = *(*int64)(unsafe.Add(a, uint32(l1)+592))
		*(*int64)(unsafe.Add(a, uint32(l0)+592)) = o7
		o8 = *(*int64)(unsafe.Add(a, uint32(l1)+584))
		*(*int64)(unsafe.Add(a, uint32(l0)+584)) = o8
		o9 = *(*int64)(unsafe.Add(a, uint32(l1)+576))
		*(*int64)(unsafe.Add(a, uint32(l0)+576)) = o9
		m.G0 = N + 432
		m.StepsLeft = b
		return
	}
a:
	m.StepsLeft = b
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto g
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto f
ar:
	bE = eI
	goto as
at:
	eK = -1
	goto au
av:
	cg = cf
	eM = eL
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lU = 2
	*(*uint16)(unsafe.Add(a, uint32(cg+4))) = uint16(lU)
	*(*int32)(unsafe.Add(a, uint32(cg))) = 11519572
	eN = cg - -64
	eO = eM - 1
	if eO != 0 {
		cg = eN
		eM = eO
		goto fv
	}
	eP = eN
	goto aw
ax:
	c = eP
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(O)
	P = 11519572
	*(*int32)(unsafe.Add(a, uint32(c+448))) = P
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = P
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = P
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = P
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = P
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = P
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = P
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	eQ = c + 512
	if eQ != cf+eJ {
		c = eQ
		goto fw
	}
	goto ay
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto i
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto h
aB:
	bF = eU
	goto aC
aD:
	eW = -1
	goto aE
aF:
	cj = ci
	eY = eX
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = 2
	*(*uint16)(unsafe.Add(a, uint32(cj+4))) = uint16(lZ)
	*(*int32)(unsafe.Add(a, uint32(cj))) = 11519572
	eZ = cj - -64
	e0 = eY - 1
	if e0 != 0 {
		cj = eZ
		eY = e0
		goto fx
	}
	e1 = eZ
	goto aG
aH:
	d = e1
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(d+452))) = uint16(Q)
	R = 11519572
	*(*int32)(unsafe.Add(a, uint32(d+448))) = R
	*(*uint16)(unsafe.Add(a, uint32(d+388))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d+384))) = R
	*(*uint16)(unsafe.Add(a, uint32(d+324))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d+320))) = R
	*(*uint16)(unsafe.Add(a, uint32(d+260))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d+256))) = R
	*(*uint16)(unsafe.Add(a, uint32(d+196))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d+192))) = R
	*(*uint16)(unsafe.Add(a, uint32(d+132))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d+128))) = R
	*(*uint16)(unsafe.Add(a, uint32(d+68))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = R
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	e2 = d + 512
	if e2 != ci+eV {
		d = e2
		goto fy
	}
	goto aI
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto k
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto j
aL:
	bG = e6
	goto aM
aN:
	e8 = -1
	goto aO
aP:
	cm = cl
	fa = e9
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l6 = 2
	*(*uint16)(unsafe.Add(a, uint32(cm+4))) = uint16(l6)
	*(*int32)(unsafe.Add(a, uint32(cm))) = 11519572
	fb = cm - -64
	fc = fa - 1
	if fc != 0 {
		cm = fb
		fa = fc
		goto fz
	}
	fd = fb
	goto aQ
aR:
	e = fd
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(e+452))) = uint16(S)
	T = 11519572
	*(*int32)(unsafe.Add(a, uint32(e+448))) = T
	*(*uint16)(unsafe.Add(a, uint32(e+388))) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(e+384))) = T
	*(*uint16)(unsafe.Add(a, uint32(e+324))) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(e+320))) = T
	*(*uint16)(unsafe.Add(a, uint32(e+260))) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(e+256))) = T
	*(*uint16)(unsafe.Add(a, uint32(e+196))) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(e+192))) = T
	*(*uint16)(unsafe.Add(a, uint32(e+132))) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(e+128))) = T
	*(*uint16)(unsafe.Add(a, uint32(e+68))) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(e - -64))) = T
	*(*uint16)(unsafe.Add(a, uint32(e+4))) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	fe = e + 512
	if fe != cl+e7 {
		e = fe
		goto fA
	}
	goto aS
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto m
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto l
aV:
	bH = fi
	goto aW
aX:
	fk = -1
	goto aY
aZ:
	cp = co
	fm = fl
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mb = 2
	*(*uint16)(unsafe.Add(a, uint32(cp+4))) = uint16(mb)
	*(*int32)(unsafe.Add(a, uint32(cp))) = 11519572
	fn = cp - -64
	fo = fm - 1
	if fo != 0 {
		cp = fn
		fm = fo
		goto fB
	}
	fp = fn
	goto a0
a1:
	f = fp
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(f+452))) = uint16(U)
	V = 11519572
	*(*int32)(unsafe.Add(a, uint32(f+448))) = V
	*(*uint16)(unsafe.Add(a, uint32(f+388))) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(f+384))) = V
	*(*uint16)(unsafe.Add(a, uint32(f+324))) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(f+320))) = V
	*(*uint16)(unsafe.Add(a, uint32(f+260))) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(f+256))) = V
	*(*uint16)(unsafe.Add(a, uint32(f+196))) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(f+192))) = V
	*(*uint16)(unsafe.Add(a, uint32(f+132))) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(f+128))) = V
	*(*uint16)(unsafe.Add(a, uint32(f+68))) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(f - -64))) = V
	*(*uint16)(unsafe.Add(a, uint32(f+4))) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	fq = f + 512
	if fq != co+fj {
		f = fq
		goto fC
	}
	goto a2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto o
a4:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto n
a5:
	bI = fu
	goto a6
a7:
	fw = -1
	goto a8
a9:
	cs = cr
	fy = fx
fD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mg = 2
	*(*uint16)(unsafe.Add(a, uint32(cs+4))) = uint16(mg)
	*(*int32)(unsafe.Add(a, uint32(cs))) = 11519572
	fz = cs - -64
	fA = fy - 1
	if fA != 0 {
		cs = fz
		fy = fA
		goto fD
	}
	fB = fz
	goto ba
bb:
	g = fB
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 2
	*(*uint16)(unsafe.Add(a, uint32(g+452))) = uint16(W)
	X = 11519572
	*(*int32)(unsafe.Add(a, uint32(g+448))) = X
	*(*uint16)(unsafe.Add(a, uint32(g+388))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(g+384))) = X
	*(*uint16)(unsafe.Add(a, uint32(g+324))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(g+320))) = X
	*(*uint16)(unsafe.Add(a, uint32(g+260))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(g+256))) = X
	*(*uint16)(unsafe.Add(a, uint32(g+196))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(g+192))) = X
	*(*uint16)(unsafe.Add(a, uint32(g+132))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(g+128))) = X
	*(*uint16)(unsafe.Add(a, uint32(g+68))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(g - -64))) = X
	*(*uint16)(unsafe.Add(a, uint32(g+4))) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	fC = g + 512
	if fC != cr+fv {
		g = fC
		goto fE
	}
	goto bc
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto q
be:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto p
bf:
	bJ = fG
	goto bg
bh:
	fI = -1
	goto bi
bj:
	cv = cu
	fK = fJ
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ml = 2
	*(*uint16)(unsafe.Add(a, uint32(cv+4))) = uint16(ml)
	*(*int32)(unsafe.Add(a, uint32(cv))) = 11519572
	fL = cv - -64
	fM = fK - 1
	if fM != 0 {
		cv = fL
		fK = fM
		goto fF
	}
	fN = fL
	goto bk
bl:
	h = fN
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(h+452))) = uint16(Y)
	Z = 11519572
	*(*int32)(unsafe.Add(a, uint32(h+448))) = Z
	*(*uint16)(unsafe.Add(a, uint32(h+388))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(h+384))) = Z
	*(*uint16)(unsafe.Add(a, uint32(h+324))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(h+320))) = Z
	*(*uint16)(unsafe.Add(a, uint32(h+260))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(h+256))) = Z
	*(*uint16)(unsafe.Add(a, uint32(h+196))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(h+192))) = Z
	*(*uint16)(unsafe.Add(a, uint32(h+132))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(h+128))) = Z
	*(*uint16)(unsafe.Add(a, uint32(h+68))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = Z
	*(*uint16)(unsafe.Add(a, uint32(h+4))) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	fO = h + 512
	if fO != cu+fH {
		h = fO
		goto fG
	}
	goto bm
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto s
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto r
bp:
	bK = fS
	goto bq
br:
	fU = -1
	goto bs
bt:
	cy = cx
	fW = fV
fH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = 2
	*(*uint16)(unsafe.Add(a, uint32(cy+4))) = uint16(mq)
	*(*int32)(unsafe.Add(a, uint32(cy))) = 11519572
	fX = cy - -64
	fY = fW - 1
	if fY != 0 {
		cy = fX
		fW = fY
		goto fH
	}
	fZ = fX
	goto bu
bv:
	i = fZ
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(i+452))) = uint16(aa)
	ab = 11519572
	*(*int32)(unsafe.Add(a, uint32(i+448))) = ab
	*(*uint16)(unsafe.Add(a, uint32(i+388))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(i+384))) = ab
	*(*uint16)(unsafe.Add(a, uint32(i+324))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(i+320))) = ab
	*(*uint16)(unsafe.Add(a, uint32(i+260))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(i+256))) = ab
	*(*uint16)(unsafe.Add(a, uint32(i+196))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(i+192))) = ab
	*(*uint16)(unsafe.Add(a, uint32(i+132))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(i+128))) = ab
	*(*uint16)(unsafe.Add(a, uint32(i+68))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(i - -64))) = ab
	*(*uint16)(unsafe.Add(a, uint32(i+4))) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	f0 = i + 512
	if f0 != cx+fT {
		i = f0
		goto fI
	}
	goto bw
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto u
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto t
bz:
	bL = f4
	goto bA
bB:
	f6 = -1
	goto bC
bD:
	cB = cA
	f8 = f7
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = 2
	*(*uint16)(unsafe.Add(a, uint32(cB+4))) = uint16(mv)
	*(*int32)(unsafe.Add(a, uint32(cB))) = 11519572
	f9 = cB - -64
	ga = f8 - 1
	if ga != 0 {
		cB = f9
		f8 = ga
		goto fJ
	}
	gb = f9
	goto bE
bF:
	j = gb
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(j+452))) = uint16(ac)
	ad = 11519572
	*(*int32)(unsafe.Add(a, uint32(j+448))) = ad
	*(*uint16)(unsafe.Add(a, uint32(j+388))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(j+384))) = ad
	*(*uint16)(unsafe.Add(a, uint32(j+324))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(j+320))) = ad
	*(*uint16)(unsafe.Add(a, uint32(j+260))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(j+256))) = ad
	*(*uint16)(unsafe.Add(a, uint32(j+196))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(j+192))) = ad
	*(*uint16)(unsafe.Add(a, uint32(j+132))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(j+128))) = ad
	*(*uint16)(unsafe.Add(a, uint32(j+68))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(j - -64))) = ad
	*(*uint16)(unsafe.Add(a, uint32(j+4))) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	gc = j + 512
	if gc != cA+f5 {
		j = gc
		goto fK
	}
	goto bG
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	goto w
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto v
bJ:
	bM = gg
	goto bK
bL:
	gi = -1
	goto bM
bN:
	cE = cD
	gk = gj
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mA = 2
	*(*uint16)(unsafe.Add(a, uint32(cE+4))) = uint16(mA)
	*(*int32)(unsafe.Add(a, uint32(cE))) = 11519572
	gl = cE - -64
	gm = gk - 1
	if gm != 0 {
		cE = gl
		gk = gm
		goto fL
	}
	gn = gl
	goto bO
bP:
	k = gn
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(k+452))) = uint16(ae)
	af = 11519572
	*(*int32)(unsafe.Add(a, uint32(k+448))) = af
	*(*uint16)(unsafe.Add(a, uint32(k+388))) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(k+384))) = af
	*(*uint16)(unsafe.Add(a, uint32(k+324))) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(k+320))) = af
	*(*uint16)(unsafe.Add(a, uint32(k+260))) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(k+256))) = af
	*(*uint16)(unsafe.Add(a, uint32(k+196))) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(k+192))) = af
	*(*uint16)(unsafe.Add(a, uint32(k+132))) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(k+128))) = af
	*(*uint16)(unsafe.Add(a, uint32(k+68))) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(k - -64))) = af
	*(*uint16)(unsafe.Add(a, uint32(k+4))) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	gp = k + 512
	if gp != cD+gh {
		k = gp
		goto fM
	}
	goto bQ
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto y
bS:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto x
bT:
	bN = gt
	goto bU
bV:
	gv = -1
	goto bW
bX:
	cH = cG
	gx = gw
fN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mF = 2
	*(*uint16)(unsafe.Add(a, uint32(cH+4))) = uint16(mF)
	*(*int32)(unsafe.Add(a, uint32(cH))) = 11519572
	gy = cH - -64
	gz = gx - 1
	if gz != 0 {
		cH = gy
		gx = gz
		goto fN
	}
	gA = gy
	goto bY
bZ:
	l = gA
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(l+452))) = uint16(ag)
	ah = 11519572
	*(*int32)(unsafe.Add(a, uint32(l+448))) = ah
	*(*uint16)(unsafe.Add(a, uint32(l+388))) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(l+384))) = ah
	*(*uint16)(unsafe.Add(a, uint32(l+324))) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(l+320))) = ah
	*(*uint16)(unsafe.Add(a, uint32(l+260))) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(l+256))) = ah
	*(*uint16)(unsafe.Add(a, uint32(l+196))) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(l+192))) = ah
	*(*uint16)(unsafe.Add(a, uint32(l+132))) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(l+128))) = ah
	*(*uint16)(unsafe.Add(a, uint32(l+68))) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(l - -64))) = ah
	*(*uint16)(unsafe.Add(a, uint32(l+4))) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	gB = l + 512
	if gB != cG+gu {
		l = gB
		goto fO
	}
	goto b0
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto A
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	goto z
b3:
	bO = gF
	goto b4
b5:
	gH = -1
	goto b6
b7:
	cK = cJ
	gJ = gI
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mK = 2
	*(*uint16)(unsafe.Add(a, uint32(cK+4))) = uint16(mK)
	*(*int32)(unsafe.Add(a, uint32(cK))) = 11519572
	gK = cK - -64
	gL = gJ - 1
	if gL != 0 {
		cK = gK
		gJ = gL
		goto fP
	}
	gM = gK
	goto b8
b9:
	n = gM
fQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = 2
	*(*uint16)(unsafe.Add(a, uint32(n+452))) = uint16(ai)
	aj = 11519572
	*(*int32)(unsafe.Add(a, uint32(n+448))) = aj
	*(*uint16)(unsafe.Add(a, uint32(n+388))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(n+384))) = aj
	*(*uint16)(unsafe.Add(a, uint32(n+324))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(n+320))) = aj
	*(*uint16)(unsafe.Add(a, uint32(n+260))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(n+256))) = aj
	*(*uint16)(unsafe.Add(a, uint32(n+196))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(n+192))) = aj
	*(*uint16)(unsafe.Add(a, uint32(n+132))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(n+128))) = aj
	*(*uint16)(unsafe.Add(a, uint32(n+68))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(n - -64))) = aj
	*(*uint16)(unsafe.Add(a, uint32(n+4))) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	gN = n + 512
	if gN != cJ+gG {
		n = gN
		goto fQ
	}
	goto ca
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	goto C
cc:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	goto B
cd:
	bP = gR
	goto ce
cf:
	gT = -1
	goto cg
ch:
	cN = cM
	gV = gU
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mP = 2
	*(*uint16)(unsafe.Add(a, uint32(cN+4))) = uint16(mP)
	*(*int32)(unsafe.Add(a, uint32(cN))) = 11519572
	gW = cN - -64
	gX = gV - 1
	if gX != 0 {
		cN = gW
		gV = gX
		goto fR
	}
	gY = gW
	goto ci
cj:
	o = gY
fS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 2
	*(*uint16)(unsafe.Add(a, uint32(o+452))) = uint16(ak)
	al = 11519572
	*(*int32)(unsafe.Add(a, uint32(o+448))) = al
	*(*uint16)(unsafe.Add(a, uint32(o+388))) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(o+384))) = al
	*(*uint16)(unsafe.Add(a, uint32(o+324))) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(o+320))) = al
	*(*uint16)(unsafe.Add(a, uint32(o+260))) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(o+256))) = al
	*(*uint16)(unsafe.Add(a, uint32(o+196))) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(o+192))) = al
	*(*uint16)(unsafe.Add(a, uint32(o+132))) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(o+128))) = al
	*(*uint16)(unsafe.Add(a, uint32(o+68))) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(o - -64))) = al
	*(*uint16)(unsafe.Add(a, uint32(o+4))) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	gZ = o + 512
	if gZ != cM+gS {
		o = gZ
		goto fS
	}
	goto ck
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto E
cm:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto D
cn:
	bQ = g3
	goto co
cp:
	g5 = -1
	goto cq
cr:
	cQ = cP
	g7 = g6
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = 2
	*(*uint16)(unsafe.Add(a, uint32(cQ+4))) = uint16(mU)
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 11519572
	g8 = cQ - -64
	g9 = g7 - 1
	if g9 != 0 {
		cQ = g8
		g7 = g9
		goto fT
	}
	ha = g8
	goto cs
ct:
	p = ha
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(p+452))) = uint16(am)
	an = 11519572
	*(*int32)(unsafe.Add(a, uint32(p+448))) = an
	*(*uint16)(unsafe.Add(a, uint32(p+388))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(p+384))) = an
	*(*uint16)(unsafe.Add(a, uint32(p+324))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(p+320))) = an
	*(*uint16)(unsafe.Add(a, uint32(p+260))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(p+256))) = an
	*(*uint16)(unsafe.Add(a, uint32(p+196))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(p+192))) = an
	*(*uint16)(unsafe.Add(a, uint32(p+132))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(p+128))) = an
	*(*uint16)(unsafe.Add(a, uint32(p+68))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(p - -64))) = an
	*(*uint16)(unsafe.Add(a, uint32(p+4))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	hb = p + 512
	if hb != cP+g4 {
		p = hb
		goto fU
	}
	goto cu
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	goto G
cw:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto F
cx:
	bR = hf
	goto cy
cz:
	hh = -1
	goto cA
cB:
	cT = cS
	hj = hi
fV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = 2
	*(*uint16)(unsafe.Add(a, uint32(cT+4))) = uint16(mZ)
	*(*int32)(unsafe.Add(a, uint32(cT))) = 11519572
	hk = cT - -64
	hl = hj - 1
	if hl != 0 {
		cT = hk
		hj = hl
		goto fV
	}
	hm = hk
	goto cC
cD:
	q = hm
fW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 2
	*(*uint16)(unsafe.Add(a, uint32(q+452))) = uint16(ao)
	ap = 11519572
	*(*int32)(unsafe.Add(a, uint32(q+448))) = ap
	*(*uint16)(unsafe.Add(a, uint32(q+388))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(q+384))) = ap
	*(*uint16)(unsafe.Add(a, uint32(q+324))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(q+320))) = ap
	*(*uint16)(unsafe.Add(a, uint32(q+260))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(q+256))) = ap
	*(*uint16)(unsafe.Add(a, uint32(q+196))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(q+192))) = ap
	*(*uint16)(unsafe.Add(a, uint32(q+132))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(q+128))) = ap
	*(*uint16)(unsafe.Add(a, uint32(q+68))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(q - -64))) = ap
	*(*uint16)(unsafe.Add(a, uint32(q+4))) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	hn = q + 512
	if hn != cS+hg {
		q = hn
		goto fW
	}
	goto cE
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto I
cG:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto H
cH:
	bS = hr
	goto cI
cJ:
	ht = -1
	goto cK
cL:
	cW = cV
	hv = hu
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m4 = 2
	*(*uint16)(unsafe.Add(a, uint32(cW+4))) = uint16(m4)
	*(*int32)(unsafe.Add(a, uint32(cW))) = 11519572
	hw = cW - -64
	hx = hv - 1
	if hx != 0 {
		cW = hw
		hv = hx
		goto fX
	}
	hy = hw
	goto cM
cN:
	r = hy
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 2
	*(*uint16)(unsafe.Add(a, uint32(r+452))) = uint16(aq)
	ar = 11519572
	*(*int32)(unsafe.Add(a, uint32(r+448))) = ar
	*(*uint16)(unsafe.Add(a, uint32(r+388))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(r+384))) = ar
	*(*uint16)(unsafe.Add(a, uint32(r+324))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(r+320))) = ar
	*(*uint16)(unsafe.Add(a, uint32(r+260))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(r+256))) = ar
	*(*uint16)(unsafe.Add(a, uint32(r+196))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(r+192))) = ar
	*(*uint16)(unsafe.Add(a, uint32(r+132))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(r+128))) = ar
	*(*uint16)(unsafe.Add(a, uint32(r+68))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(r - -64))) = ar
	*(*uint16)(unsafe.Add(a, uint32(r+4))) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	hz = r + 512
	if hz != cV+hs {
		r = hz
		goto fY
	}
	goto cO
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto K
cQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto J
cR:
	bT = hD
	goto cS
cT:
	hF = -1
	goto cU
cV:
	cZ = cY
	hH = hG
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = 2
	*(*uint16)(unsafe.Add(a, uint32(cZ+4))) = uint16(m9)
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 11519572
	hI = cZ - -64
	hJ = hH - 1
	if hJ != 0 {
		cZ = hI
		hH = hJ
		goto fZ
	}
	hK = hI
	goto cW
cX:
	s = hK
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(s+452))) = uint16(as)
	at = 11519572
	*(*int32)(unsafe.Add(a, uint32(s+448))) = at
	*(*uint16)(unsafe.Add(a, uint32(s+388))) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(s+384))) = at
	*(*uint16)(unsafe.Add(a, uint32(s+324))) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(s+320))) = at
	*(*uint16)(unsafe.Add(a, uint32(s+260))) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(s+256))) = at
	*(*uint16)(unsafe.Add(a, uint32(s+196))) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(s+192))) = at
	*(*uint16)(unsafe.Add(a, uint32(s+132))) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(s+128))) = at
	*(*uint16)(unsafe.Add(a, uint32(s+68))) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(s - -64))) = at
	*(*uint16)(unsafe.Add(a, uint32(s+4))) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	hL = s + 512
	if hL != cY+hE {
		s = hL
		goto f0
	}
	goto cY
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	goto M
c0:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	goto L
c1:
	bU = hP
	goto c2
c3:
	hR = -1
	goto c4
c5:
	c2 = c1
	hT = hS
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ne = 2
	*(*uint16)(unsafe.Add(a, uint32(c2+4))) = uint16(ne)
	*(*int32)(unsafe.Add(a, uint32(c2))) = 11519572
	hU = c2 - -64
	hV = hT - 1
	if hV != 0 {
		c2 = hU
		hT = hV
		goto f1
	}
	hW = hU
	goto c6
c7:
	t = hW
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(t+452))) = uint16(au)
	av = 11519572
	*(*int32)(unsafe.Add(a, uint32(t+448))) = av
	*(*uint16)(unsafe.Add(a, uint32(t+388))) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(t+384))) = av
	*(*uint16)(unsafe.Add(a, uint32(t+324))) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(t+320))) = av
	*(*uint16)(unsafe.Add(a, uint32(t+260))) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(t+256))) = av
	*(*uint16)(unsafe.Add(a, uint32(t+196))) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(t+192))) = av
	*(*uint16)(unsafe.Add(a, uint32(t+132))) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(t+128))) = av
	*(*uint16)(unsafe.Add(a, uint32(t+68))) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(t - -64))) = av
	*(*uint16)(unsafe.Add(a, uint32(t+4))) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	hX = t + 512
	if hX != c1+hQ {
		t = hX
		goto f2
	}
	goto c8
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	goto O
da:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	goto N
db:
	bV = h1
	goto dc
dd:
	h3 = -1
	goto de
df:
	c5 = c4
	h5 = h4
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nj = 2
	*(*uint16)(unsafe.Add(a, uint32(c5+4))) = uint16(nj)
	*(*int32)(unsafe.Add(a, uint32(c5))) = 11519572
	h6 = c5 - -64
	h7 = h5 - 1
	if h7 != 0 {
		c5 = h6
		h5 = h7
		goto f3
	}
	h8 = h6
	goto dg
dh:
	u = h8
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(u+452))) = uint16(aw)
	ax = 11519572
	*(*int32)(unsafe.Add(a, uint32(u+448))) = ax
	*(*uint16)(unsafe.Add(a, uint32(u+388))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(u+384))) = ax
	*(*uint16)(unsafe.Add(a, uint32(u+324))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(u+320))) = ax
	*(*uint16)(unsafe.Add(a, uint32(u+260))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(u+256))) = ax
	*(*uint16)(unsafe.Add(a, uint32(u+196))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(u+192))) = ax
	*(*uint16)(unsafe.Add(a, uint32(u+132))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(u+128))) = ax
	*(*uint16)(unsafe.Add(a, uint32(u+68))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(u - -64))) = ax
	*(*uint16)(unsafe.Add(a, uint32(u+4))) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	h9 = u + 512
	if h9 != c4+h2 {
		u = h9
		goto f4
	}
	goto di
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto Q
dk:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	goto P
dl:
	bW = id
	goto dm
dn:
	ig = -1
	goto do
dp:
	c8 = c7
	ii = ih
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = 2
	*(*uint16)(unsafe.Add(a, uint32(c8+4))) = uint16(no)
	*(*int32)(unsafe.Add(a, uint32(c8))) = 11519572
	ij = c8 - -64
	ik = ii - 1
	if ik != 0 {
		c8 = ij
		ii = ik
		goto f5
	}
	il = ij
	goto dq
dr:
	v = il
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(v+452))) = uint16(ay)
	az = 11519572
	*(*int32)(unsafe.Add(a, uint32(v+448))) = az
	*(*uint16)(unsafe.Add(a, uint32(v+388))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(v+384))) = az
	*(*uint16)(unsafe.Add(a, uint32(v+324))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(v+320))) = az
	*(*uint16)(unsafe.Add(a, uint32(v+260))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(v+256))) = az
	*(*uint16)(unsafe.Add(a, uint32(v+196))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(v+192))) = az
	*(*uint16)(unsafe.Add(a, uint32(v+132))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(v+128))) = az
	*(*uint16)(unsafe.Add(a, uint32(v+68))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(v - -64))) = az
	*(*uint16)(unsafe.Add(a, uint32(v+4))) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	im = v + 512
	if im != c7+ie {
		v = im
		goto f6
	}
	goto ds
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 0
	goto S
du:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	goto R
dv:
	bX = ir
	goto dw
dx:
	it = -1
	goto dy
dz:
	db = da
	iv = iu
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nv = 2
	*(*uint16)(unsafe.Add(a, uint32(db+4))) = uint16(nv)
	*(*int32)(unsafe.Add(a, uint32(db))) = 11519572
	iw = db - -64
	ix = iv - 1
	if ix != 0 {
		db = iw
		iv = ix
		goto f7
	}
	iy = iw
	goto dA
dB:
	w = iy
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(w+452))) = uint16(aA)
	aB = 11519572
	*(*int32)(unsafe.Add(a, uint32(w+448))) = aB
	*(*uint16)(unsafe.Add(a, uint32(w+388))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(w+384))) = aB
	*(*uint16)(unsafe.Add(a, uint32(w+324))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(w+320))) = aB
	*(*uint16)(unsafe.Add(a, uint32(w+260))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(w+256))) = aB
	*(*uint16)(unsafe.Add(a, uint32(w+196))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(w+192))) = aB
	*(*uint16)(unsafe.Add(a, uint32(w+132))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(w+128))) = aB
	*(*uint16)(unsafe.Add(a, uint32(w+68))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(w - -64))) = aB
	*(*uint16)(unsafe.Add(a, uint32(w+4))) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	iz = w + 512
	if iz != da+is {
		w = iz
		goto f8
	}
	goto dC
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	goto U
dE:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = 0
	goto T
dF:
	bY = iD
	goto dG
dH:
	iF = -1
	goto dI
dJ:
	de = dd
	iH = iG
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nA = 2
	*(*uint16)(unsafe.Add(a, uint32(de+4))) = uint16(nA)
	*(*int32)(unsafe.Add(a, uint32(de))) = 11519572
	iI = de - -64
	iJ = iH - 1
	if iJ != 0 {
		de = iI
		iH = iJ
		goto f9
	}
	iK = iI
	goto dK
dL:
	x = iK
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(x+452))) = uint16(aC)
	aD = 11519572
	*(*int32)(unsafe.Add(a, uint32(x+448))) = aD
	*(*uint16)(unsafe.Add(a, uint32(x+388))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(x+384))) = aD
	*(*uint16)(unsafe.Add(a, uint32(x+324))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(x+320))) = aD
	*(*uint16)(unsafe.Add(a, uint32(x+260))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(x+256))) = aD
	*(*uint16)(unsafe.Add(a, uint32(x+196))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(x+192))) = aD
	*(*uint16)(unsafe.Add(a, uint32(x+132))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(x+128))) = aD
	*(*uint16)(unsafe.Add(a, uint32(x+68))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(x - -64))) = aD
	*(*uint16)(unsafe.Add(a, uint32(x+4))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	iL = x + 512
	if iL != dd+iE {
		x = iL
		goto ga
	}
	goto dM
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	goto W
dO:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	goto V
dP:
	bZ = iP
	goto dQ
dR:
	iR = -1
	goto dS
dT:
	dh = dg
	iT = iS
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nF = 2
	*(*uint16)(unsafe.Add(a, uint32(dh+4))) = uint16(nF)
	*(*int32)(unsafe.Add(a, uint32(dh))) = 11519572
	iU = dh - -64
	iV = iT - 1
	if iV != 0 {
		dh = iU
		iT = iV
		goto gb
	}
	iW = iU
	goto dU
dV:
	y = iW
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(y+452))) = uint16(aE)
	aF = 11519572
	*(*int32)(unsafe.Add(a, uint32(y+448))) = aF
	*(*uint16)(unsafe.Add(a, uint32(y+388))) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(y+384))) = aF
	*(*uint16)(unsafe.Add(a, uint32(y+324))) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(y+320))) = aF
	*(*uint16)(unsafe.Add(a, uint32(y+260))) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(y+256))) = aF
	*(*uint16)(unsafe.Add(a, uint32(y+196))) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(y+192))) = aF
	*(*uint16)(unsafe.Add(a, uint32(y+132))) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(y+128))) = aF
	*(*uint16)(unsafe.Add(a, uint32(y+68))) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(y - -64))) = aF
	*(*uint16)(unsafe.Add(a, uint32(y+4))) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	iX = y + 512
	if iX != dg+iQ {
		y = iX
		goto gc
	}
	goto dW
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 0
	goto Y
dY:
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	goto X
dZ:
	b0 = i1
	goto d0
d1:
	i3 = -1
	goto d2
d3:
	dk = dj
	i5 = i4
gd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nK = 2
	*(*uint16)(unsafe.Add(a, uint32(dk+4))) = uint16(nK)
	*(*int32)(unsafe.Add(a, uint32(dk))) = 11519572
	i6 = dk - -64
	i7 = i5 - 1
	if i7 != 0 {
		dk = i6
		i5 = i7
		goto gd
	}
	i8 = i6
	goto d4
d5:
	z = i8
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 2
	*(*uint16)(unsafe.Add(a, uint32(z+452))) = uint16(aG)
	aH = 11519572
	*(*int32)(unsafe.Add(a, uint32(z+448))) = aH
	*(*uint16)(unsafe.Add(a, uint32(z+388))) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(z+384))) = aH
	*(*uint16)(unsafe.Add(a, uint32(z+324))) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(z+320))) = aH
	*(*uint16)(unsafe.Add(a, uint32(z+260))) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(z+256))) = aH
	*(*uint16)(unsafe.Add(a, uint32(z+196))) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(z+192))) = aH
	*(*uint16)(unsafe.Add(a, uint32(z+132))) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(z+128))) = aH
	*(*uint16)(unsafe.Add(a, uint32(z+68))) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(z - -64))) = aH
	*(*uint16)(unsafe.Add(a, uint32(z+4))) = uint16(aG)
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	i9 = z + 512
	if i9 != dj+i2 {
		z = i9
		goto ge
	}
	goto d6
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 0
	goto aa
d8:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 0
	goto Z
d9:
	b1 = jd
	goto ea
eb:
	jf = -1
	goto ec
ed:
	dn = dm
	jh = jg
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nP = 2
	*(*uint16)(unsafe.Add(a, uint32(dn+4))) = uint16(nP)
	*(*int32)(unsafe.Add(a, uint32(dn))) = 11519572
	ji = dn - -64
	jj = jh - 1
	if jj != 0 {
		dn = ji
		jh = jj
		goto gf
	}
	jk = ji
	goto ee
ef:
	A = jk
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 2
	*(*uint16)(unsafe.Add(a, uint32(A+452))) = uint16(aI)
	aJ = 11519572
	*(*int32)(unsafe.Add(a, uint32(A+448))) = aJ
	*(*uint16)(unsafe.Add(a, uint32(A+388))) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(A+384))) = aJ
	*(*uint16)(unsafe.Add(a, uint32(A+324))) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(A+320))) = aJ
	*(*uint16)(unsafe.Add(a, uint32(A+260))) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(A+256))) = aJ
	*(*uint16)(unsafe.Add(a, uint32(A+196))) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(A+192))) = aJ
	*(*uint16)(unsafe.Add(a, uint32(A+132))) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(A+128))) = aJ
	*(*uint16)(unsafe.Add(a, uint32(A+68))) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(A - -64))) = aJ
	*(*uint16)(unsafe.Add(a, uint32(A+4))) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	jl = A + 512
	if jl != dm+je {
		A = jl
		goto gg
	}
	goto eg
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 0
	goto ac
ei:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = 0
	goto ab
ej:
	b2 = jp
	goto ek
el:
	jr = -1
	goto em
en:
	dq = dp
	jt = js
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nU = 2
	*(*uint16)(unsafe.Add(a, uint32(dq+4))) = uint16(nU)
	*(*int32)(unsafe.Add(a, uint32(dq))) = 11519572
	ju = dq - -64
	jv = jt - 1
	if jv != 0 {
		dq = ju
		jt = jv
		goto gh
	}
	jw = ju
	goto eo
ep:
	B = jw
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = 2
	*(*uint16)(unsafe.Add(a, uint32(B+452))) = uint16(aK)
	aL = 11519572
	*(*int32)(unsafe.Add(a, uint32(B+448))) = aL
	*(*uint16)(unsafe.Add(a, uint32(B+388))) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(B+384))) = aL
	*(*uint16)(unsafe.Add(a, uint32(B+324))) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(B+320))) = aL
	*(*uint16)(unsafe.Add(a, uint32(B+260))) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(B+256))) = aL
	*(*uint16)(unsafe.Add(a, uint32(B+196))) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(B+192))) = aL
	*(*uint16)(unsafe.Add(a, uint32(B+132))) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(B+128))) = aL
	*(*uint16)(unsafe.Add(a, uint32(B+68))) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(B - -64))) = aL
	*(*uint16)(unsafe.Add(a, uint32(B+4))) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	jx = B + 512
	if jx != dp+jq {
		B = jx
		goto gi
	}
	goto eq
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	goto ae
es:
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = 0
	goto ad
et:
	b3 = jB
	goto eu
ev:
	jD = -1
	goto ew
ex:
	dt = ds
	jF = jE
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = 2
	*(*uint16)(unsafe.Add(a, uint32(dt+4))) = uint16(nZ)
	*(*int32)(unsafe.Add(a, uint32(dt))) = 11519572
	jG = dt - -64
	jH = jF - 1
	if jH != 0 {
		dt = jG
		jF = jH
		goto gj
	}
	jI = jG
	goto ey
ez:
	C = jI
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(C+452))) = uint16(aM)
	aN = 11519572
	*(*int32)(unsafe.Add(a, uint32(C+448))) = aN
	*(*uint16)(unsafe.Add(a, uint32(C+388))) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(C+384))) = aN
	*(*uint16)(unsafe.Add(a, uint32(C+324))) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(C+320))) = aN
	*(*uint16)(unsafe.Add(a, uint32(C+260))) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(C+256))) = aN
	*(*uint16)(unsafe.Add(a, uint32(C+196))) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(C+192))) = aN
	*(*uint16)(unsafe.Add(a, uint32(C+132))) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(C+128))) = aN
	*(*uint16)(unsafe.Add(a, uint32(C+68))) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(C - -64))) = aN
	*(*uint16)(unsafe.Add(a, uint32(C+4))) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	jJ = C + 512
	if jJ != ds+jC {
		C = jJ
		goto gk
	}
	goto eA
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+620)) = 0
	goto ag
eC:
	*(*int32)(unsafe.Add(a, uint32(l0)+624)) = 0
	goto af
eD:
	b4 = jN
	goto eE
eF:
	jP = -1
	goto eG
eH:
	dw = dv
	jR = jQ
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n4 = 2
	*(*uint16)(unsafe.Add(a, uint32(dw+4))) = uint16(n4)
	*(*int32)(unsafe.Add(a, uint32(dw))) = 11519572
	jS = dw - -64
	jT = jR - 1
	if jT != 0 {
		dw = jS
		jR = jT
		goto gl
	}
	jU = jS
	goto eI
eJ:
	D = jU
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(D+452))) = uint16(aO)
	aP = 11519572
	*(*int32)(unsafe.Add(a, uint32(D+448))) = aP
	*(*uint16)(unsafe.Add(a, uint32(D+388))) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(D+384))) = aP
	*(*uint16)(unsafe.Add(a, uint32(D+324))) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(D+320))) = aP
	*(*uint16)(unsafe.Add(a, uint32(D+260))) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(D+256))) = aP
	*(*uint16)(unsafe.Add(a, uint32(D+196))) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(D+192))) = aP
	*(*uint16)(unsafe.Add(a, uint32(D+132))) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(D+128))) = aP
	*(*uint16)(unsafe.Add(a, uint32(D+68))) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(D - -64))) = aP
	*(*uint16)(unsafe.Add(a, uint32(D+4))) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	jV = D + 512
	if jV != dv+jO {
		D = jV
		goto gm
	}
	goto eK
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = 0
	goto ai
eM:
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = 0
	goto ah
eN:
	b5 = jZ
	goto eO
eP:
	j1 = -1
	goto eQ
eR:
	dz = dy
	j3 = j2
gn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = 2
	*(*uint16)(unsafe.Add(a, uint32(dz+4))) = uint16(n9)
	*(*int32)(unsafe.Add(a, uint32(dz))) = 11519572
	j4 = dz - -64
	j5 = j3 - 1
	if j5 != 0 {
		dz = j4
		j3 = j5
		goto gn
	}
	j6 = j4
	goto eS
eT:
	E = j6
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(E+452))) = uint16(aQ)
	aR = 11519572
	*(*int32)(unsafe.Add(a, uint32(E+448))) = aR
	*(*uint16)(unsafe.Add(a, uint32(E+388))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(E+384))) = aR
	*(*uint16)(unsafe.Add(a, uint32(E+324))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(E+320))) = aR
	*(*uint16)(unsafe.Add(a, uint32(E+260))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(E+256))) = aR
	*(*uint16)(unsafe.Add(a, uint32(E+196))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(E+192))) = aR
	*(*uint16)(unsafe.Add(a, uint32(E+132))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(E+128))) = aR
	*(*uint16)(unsafe.Add(a, uint32(E+68))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(E - -64))) = aR
	*(*uint16)(unsafe.Add(a, uint32(E+4))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	j7 = E + 512
	if j7 != dy+j0 {
		E = j7
		goto gp
	}
	goto eU
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = 0
	goto ak
eW:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
	goto aj
eX:
	b6 = kb
	goto eY
eZ:
	kd = -1
	goto e0
e1:
	dC = dB
	kf = ke
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oe = 2
	*(*uint16)(unsafe.Add(a, uint32(dC+4))) = uint16(oe)
	*(*int32)(unsafe.Add(a, uint32(dC))) = 11519572
	kg = dC - -64
	kh = kf - 1
	if kh != 0 {
		dC = kg
		kf = kh
		goto gq
	}
	ki = kg
	goto e2
e3:
	F = ki
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(F+452))) = uint16(aS)
	aT = 11519572
	*(*int32)(unsafe.Add(a, uint32(F+448))) = aT
	*(*uint16)(unsafe.Add(a, uint32(F+388))) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(F+384))) = aT
	*(*uint16)(unsafe.Add(a, uint32(F+324))) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(F+320))) = aT
	*(*uint16)(unsafe.Add(a, uint32(F+260))) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(F+256))) = aT
	*(*uint16)(unsafe.Add(a, uint32(F+196))) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(F+192))) = aT
	*(*uint16)(unsafe.Add(a, uint32(F+132))) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(F+128))) = aT
	*(*uint16)(unsafe.Add(a, uint32(F+68))) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(F - -64))) = aT
	*(*uint16)(unsafe.Add(a, uint32(F+4))) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	kj = F + 512
	if kj != dB+kc {
		F = kj
		goto gr
	}
	goto e4
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = 0
	goto am
e6:
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = 0
	goto al
e7:
	b7 = kn
	goto e8
e9:
	kp = -1
	goto fa
fb:
	dF = dE
	kr = kq
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oj = 2
	*(*uint16)(unsafe.Add(a, uint32(dF+4))) = uint16(oj)
	*(*int32)(unsafe.Add(a, uint32(dF))) = 11519572
	ks = dF - -64
	kt = kr - 1
	if kt != 0 {
		dF = ks
		kr = kt
		goto gs
	}
	ku = ks
	goto fc
fd:
	G = ku
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(G+452))) = uint16(aU)
	aV = 11519572
	*(*int32)(unsafe.Add(a, uint32(G+448))) = aV
	*(*uint16)(unsafe.Add(a, uint32(G+388))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(G+384))) = aV
	*(*uint16)(unsafe.Add(a, uint32(G+324))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(G+320))) = aV
	*(*uint16)(unsafe.Add(a, uint32(G+260))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(G+256))) = aV
	*(*uint16)(unsafe.Add(a, uint32(G+196))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(G+192))) = aV
	*(*uint16)(unsafe.Add(a, uint32(G+132))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(G+128))) = aV
	*(*uint16)(unsafe.Add(a, uint32(G+68))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(G - -64))) = aV
	*(*uint16)(unsafe.Add(a, uint32(G+4))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	kv = G + 512
	if kv != dE+ko {
		G = kv
		goto gt
	}
	goto fe
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+628)) = 0
	goto ao
fg:
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = 0
	goto an
fh:
	b8 = kz
	goto fi
fj:
	kB = -1
	goto fk
fl:
	dI = dH
	kD = kC
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = 2
	*(*uint16)(unsafe.Add(a, uint32(dI+4))) = uint16(oo)
	*(*int32)(unsafe.Add(a, uint32(dI))) = 11519572
	kE = dI - -64
	kF = kD - 1
	if kF != 0 {
		dI = kE
		kD = kF
		goto gu
	}
	kG = kE
	goto fm
fn:
	H = kG
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = 2
	*(*uint16)(unsafe.Add(a, uint32(H+452))) = uint16(aW)
	aX = 11519572
	*(*int32)(unsafe.Add(a, uint32(H+448))) = aX
	*(*uint16)(unsafe.Add(a, uint32(H+388))) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(H+384))) = aX
	*(*uint16)(unsafe.Add(a, uint32(H+324))) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(H+320))) = aX
	*(*uint16)(unsafe.Add(a, uint32(H+260))) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(H+256))) = aX
	*(*uint16)(unsafe.Add(a, uint32(H+196))) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(H+192))) = aX
	*(*uint16)(unsafe.Add(a, uint32(H+132))) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(H+128))) = aX
	*(*uint16)(unsafe.Add(a, uint32(H+68))) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(H - -64))) = aX
	*(*uint16)(unsafe.Add(a, uint32(H+4))) = uint16(aW)
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	kH = H + 512
	if kH != dH+kA {
		H = kH
		goto gv
	}
	goto fo
fq:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = bB
	kL = 1
	if uint32(bB) <= uint32(kL) {
		goto gw
	}
	b9 = bB
gx:
	kM = b9 << 6
	if 67108863 < uint32(bB) {
		goto gy
	}
	kN = kM | 4
gz:
	m.StepsLeft = b - 1
	ev = Fn15493(m, kN)
	a = m.M
	b = m.StepsLeft
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	if ev != 0 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = 0
	goto b
gw:
	b9 = kL
	goto gx
gy:
	kN = -1
	goto gz
gA:
	*(*int32)(unsafe.Add(a, uint32(ev))) = b9
	dK = ev + 4
	kO = b9 & 7
	if kO != 0 {
		goto gB
	}
	kS = dK
gC:
	if 7 <= uint32((b9-1)&67108863) {
		goto gD
	}
gE:
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = dK
	if bB <= 0 {
		goto b
	}
	dM = 0
	kU = bB
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	m.StepsLeft = b - 1
	ov = Fn15614(m, ou+dM, dM+kK)
	a = m.M
	b = m.StepsLeft
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
	kV = kU - 1
	if kV != 0 {
		dM = dM - -64
		kU = kV
		goto gF
	}
	goto b
gB:
	dL = dK
	kP = kO
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ot = 2
	*(*uint16)(unsafe.Add(a, uint32(dL+4))) = uint16(ot)
	*(*int32)(unsafe.Add(a, uint32(dL))) = 11519572
	kQ = dL - -64
	kR = kP - 1
	if kR != 0 {
		dL = kQ
		kP = kR
		goto gG
	}
	kS = kQ
	goto gC
gD:
	I = kS
gH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = 2
	*(*uint16)(unsafe.Add(a, uint32(I+452))) = uint16(aY)
	aZ = 11519572
	*(*int32)(unsafe.Add(a, uint32(I+448))) = aZ
	*(*uint16)(unsafe.Add(a, uint32(I+388))) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(I+384))) = aZ
	*(*uint16)(unsafe.Add(a, uint32(I+324))) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(I+320))) = aZ
	*(*uint16)(unsafe.Add(a, uint32(I+260))) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(I+256))) = aZ
	*(*uint16)(unsafe.Add(a, uint32(I+196))) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(I+192))) = aZ
	*(*uint16)(unsafe.Add(a, uint32(I+132))) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(I+128))) = aZ
	*(*uint16)(unsafe.Add(a, uint32(I+68))) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(I - -64))) = aZ
	*(*uint16)(unsafe.Add(a, uint32(I+4))) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(I))) = aZ
	kT = I + 512
	if kT != dK+kM {
		I = kT
		goto gH
	}
	goto gE
fr:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = bC
	kX = 1
	if uint32(bC) <= uint32(kX) {
		goto gI
	}
	ca = bC
gJ:
	kY = ca << 6
	if 67108863 < uint32(bC) {
		goto gK
	}
	kZ = kY | 4
gL:
	m.StepsLeft = b - 1
	ew = Fn15493(m, kZ)
	a = m.M
	b = m.StepsLeft
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ew != 0 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 0
	goto c
gI:
	ca = kX
	goto gJ
gK:
	kZ = -1
	goto gL
gM:
	*(*int32)(unsafe.Add(a, uint32(ew))) = ca
	dN = ew + 4
	k0 = ca & 7
	if k0 != 0 {
		goto gN
	}
	k4 = dN
gO:
	if 7 <= uint32((ca-1)&67108863) {
		goto gP
	}
gQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = dN
	if bC <= 0 {
		goto c
	}
	dP = 0
	k6 = bC
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	m.StepsLeft = b - 1
	oA = Fn15614(m, oz+dP, dP+kW)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	k7 = k6 - 1
	if k7 != 0 {
		dP = dP - -64
		k6 = k7
		goto gR
	}
	goto c
gN:
	dO = dN
	k1 = k0
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = 2
	*(*uint16)(unsafe.Add(a, uint32(dO+4))) = uint16(oy)
	*(*int32)(unsafe.Add(a, uint32(dO))) = 11519572
	k2 = dO - -64
	k3 = k1 - 1
	if k3 != 0 {
		dO = k2
		k1 = k3
		goto gS
	}
	k4 = k2
	goto gO
gP:
	J = k4
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 2
	*(*uint16)(unsafe.Add(a, uint32(J+452))) = uint16(a0)
	a1 = 11519572
	*(*int32)(unsafe.Add(a, uint32(J+448))) = a1
	*(*uint16)(unsafe.Add(a, uint32(J+388))) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(J+384))) = a1
	*(*uint16)(unsafe.Add(a, uint32(J+324))) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(J+320))) = a1
	*(*uint16)(unsafe.Add(a, uint32(J+260))) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(J+256))) = a1
	*(*uint16)(unsafe.Add(a, uint32(J+196))) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(J+192))) = a1
	*(*uint16)(unsafe.Add(a, uint32(J+132))) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(J+128))) = a1
	*(*uint16)(unsafe.Add(a, uint32(J+68))) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(J - -64))) = a1
	*(*uint16)(unsafe.Add(a, uint32(J+4))) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	k5 = J + 512
	if k5 != dN+kY {
		J = k5
		goto gT
	}
	goto gQ
fs:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = bD
	k9 = 1
	if uint32(bD) <= uint32(k9) {
		goto gU
	}
	cb = bD
gV:
	la = cb << 6
	if 67108863 < uint32(bD) {
		goto gW
	}
	lb = la | 4
gX:
	m.StepsLeft = b - 1
	ex = Fn15493(m, lb)
	a = m.M
	b = m.StepsLeft
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if ex != 0 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = 0
	goto d
gU:
	cb = k9
	goto gV
gW:
	lb = -1
	goto gX
gY:
	*(*int32)(unsafe.Add(a, uint32(ex))) = cb
	dQ = ex + 4
	lc = cb & 7
	if lc != 0 {
		goto gZ
	}
	lg = dQ
g0:
	if 7 <= uint32((cb-1)&67108863) {
		goto g1
	}
g2:
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = dQ
	if bD <= 0 {
		goto d
	}
	dS = 0
	li = bD
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	m.StepsLeft = b - 1
	oF = Fn15614(m, oE+dS, dS+k8)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	lj = li - 1
	if lj != 0 {
		dS = dS - -64
		li = lj
		goto g3
	}
	goto d
gZ:
	dR = dQ
	ld = lc
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = 2
	*(*uint16)(unsafe.Add(a, uint32(dR+4))) = uint16(oD)
	*(*int32)(unsafe.Add(a, uint32(dR))) = 11519572
	le = dR - -64
	lf = ld - 1
	if lf != 0 {
		dR = le
		ld = lf
		goto g4
	}
	lg = le
	goto g0
g1:
	K = lg
g5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(K+452))) = uint16(a2)
	a3 = 11519572
	*(*int32)(unsafe.Add(a, uint32(K+448))) = a3
	*(*uint16)(unsafe.Add(a, uint32(K+388))) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(K+384))) = a3
	*(*uint16)(unsafe.Add(a, uint32(K+324))) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(K+320))) = a3
	*(*uint16)(unsafe.Add(a, uint32(K+260))) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(K+256))) = a3
	*(*uint16)(unsafe.Add(a, uint32(K+196))) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(K+192))) = a3
	*(*uint16)(unsafe.Add(a, uint32(K+132))) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(K+128))) = a3
	*(*uint16)(unsafe.Add(a, uint32(K+68))) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(K - -64))) = a3
	*(*uint16)(unsafe.Add(a, uint32(K+4))) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(K))) = a3
	lh = K + 512
	if lh != dQ+la {
		K = lh
		goto g5
	}
	goto g2
ft:
	o6 = *(*int64)(unsafe.Add(a, uint32(l1)+300))
	*(*int64)(unsafe.Add(a, uint32(l0)+300)) = o6
	oH = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	m.StepsLeft = b - 1
	ll = Fn15493(m, oH<<2)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = ll
	if ll == 0 {
		goto e
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if oJ <= 0 {
		goto e
	}
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	dT = oK
	cc = 0
g6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = 1
	if uint32(dT) <= uint32(lm) {
		goto g7
	}
	cd = dT
g8:
	ln = cd << 6
	if 67108863 < uint32(dT) {
		goto g9
	}
	lo = ln | 4
ha:
	m.StepsLeft = b - 1
	ey = Fn15493(m, lo)
	a = m.M
	b = m.StepsLeft
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	if ey != 0 {
		goto hb
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(oU+cc<<2))) = 0
	dX = cc
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	dY = *(*int32)(unsafe.Add(a, uint32(oV+dX<<2)))
	if dY != 0 {
		goto hd
	}
he:
	if 0 < dX {
		dX = dX - 1
		goto hc
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	m.StepsLeft = b - 1
	Fn15495(m, oZ)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
e:
	goto fu
g7:
	cd = lm
	goto g8
g9:
	lo = -1
	goto ha
hb:
	*(*int32)(unsafe.Add(a, uint32(ey))) = cd
	dU = ey + 4
	lp = cd & 7
	if lp != 0 {
		goto hf
	}
	lt = dU
hg:
	if 7 <= uint32((cd-1)&67108863) {
		goto hh
	}
hi:
	ez = cc << 2
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(ez+oN))) = dU
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if 0 < lv {
		goto hj
	}
	lA = lv
hk:
	lB = cc + 1
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if lB < oT {
		dT = lA
		cc = lB
		goto g6
	}
	goto e
hf:
	dV = dU
	lq = lp
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = 2
	*(*uint16)(unsafe.Add(a, uint32(dV+4))) = uint16(oM)
	*(*int32)(unsafe.Add(a, uint32(dV))) = 11519572
	lr = dV - -64
	ls = lq - 1
	if ls != 0 {
		dV = lr
		lq = ls
		goto hl
	}
	lt = lr
	goto hg
hh:
	L = lt
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 2
	*(*uint16)(unsafe.Add(a, uint32(L+452))) = uint16(a4)
	a5 = 11519572
	*(*int32)(unsafe.Add(a, uint32(L+448))) = a5
	*(*uint16)(unsafe.Add(a, uint32(L+388))) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(L+384))) = a5
	*(*uint16)(unsafe.Add(a, uint32(L+324))) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(L+320))) = a5
	*(*uint16)(unsafe.Add(a, uint32(L+260))) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(L+256))) = a5
	*(*uint16)(unsafe.Add(a, uint32(L+196))) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(L+192))) = a5
	*(*uint16)(unsafe.Add(a, uint32(L+132))) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(L+128))) = a5
	*(*uint16)(unsafe.Add(a, uint32(L+68))) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(L - -64))) = a5
	*(*uint16)(unsafe.Add(a, uint32(L+4))) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	lu = L + 512
	if lu != dU+ln {
		L = lu
		goto hm
	}
	goto hi
hj:
	lw = 0
	dW = lw
	lx = lw
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	oP = *(*int32)(unsafe.Add(a, uint32(oO+ez)))
	oQ = *(*int32)(unsafe.Add(a, uint32(ez+lk)))
	m.StepsLeft = b - 1
	oR = Fn15614(m, oP+dW, oQ+dW)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	ly = lx + 1
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if ly < lz {
		dW = dW - -64
		lx = ly
		goto hn
	}
	lA = lz
	goto hk
hd:
	lC = dY - 4
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	if lD != 0 {
		goto ho
	}
ap:
	m.StepsLeft = b - 1
	Fn15508(m, lC)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	goto he
ho:
	eA = dY + lD<<6 + -64
hp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oW = Fn15607(m, eA)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	if dY != oW {
		eA = eA + -64
		goto hp
	}
	goto ap
	goto ap
}
func Fn19729(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, c, n, h, i, d, o, f, p, q, r, s, t, u, v, w int32
	var x, y, z, e, A, j, k, g, B, C, D, E, F, G, H, I int32
	_ = v
	l = m.G0
	c = l - 80
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+72)))
	if h < 0 {
		goto e
	}
	i = h >> 5
f:
	if i == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	y = Fn19950(m, l0+68, l0+4)
	a = m.M
	b = m.StepsLeft
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = y
h:
	if e == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if j < 0 {
		goto i
	}
	k = j >> 5
j:
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.StepsLeft = b - 1
	g = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	C = Fn16825(m, g, l0+132, c+16)
	a = m.M
	b = m.StepsLeft
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E <= 0 {
		goto c
	}
	m.StepsLeft = b - 1
	F = Fn16079(m, C)
	a = m.M
	b = m.StepsLeft
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, F)
	a = m.M
	b = m.StepsLeft
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
e:
	i = n
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43798144
	d = c + 16
	o = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d))) = 11519572
	f = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if f == 0 {
		goto k
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(f+16))))
	if q != 0 {
		goto l
	}
	s = 264
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 9
d:
	m.StepsLeft = b - 1
	t = Fn19950(m, d, l0+4)
	a = m.M
	b = m.StepsLeft
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	v = Fn15607(m, d)
	a = m.M
	b = m.StepsLeft
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	e = t
	goto h
k:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(p)
	goto d
l:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(r)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto d
a:
	m.StepsLeft = b
	return 0
i:
	k = A
	goto j
c:
	m.StepsLeft = b - 1
	Fn19937(m, e, g)
	a = m.M
	b = m.StepsLeft
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, d, o, y, ae, af, ag, p, z, ah, c, ai, q, aj, f, A int32
	var B, C, ak, al, am, an, ao, ap, aq, g, r, D, e, h, i, ar int32
	var E, F, as, G, j, H, I, s, J, K, L, N, t, O, P, Q int32
	var at, R, u, S, k, l, au, T, U, av, V, n, W, X, v, Y int32
	var Z, aa, ab, w, ac, aw, x int32
	_ = al
	ad = m.G0
	d = ad - 80
	m.G0 = d
	o = l0 + 4
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if y&1 != 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = base.I32_extend16_s(y)
	if p < 0 {
		goto g
	}
	z = p >> 5
h:
	if z == 0 {
		goto c
	}
	ah = p & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(ah)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 43799180
	c = d + 16
	ai = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(c))) = 11519572
	q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if q == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	f = Fn15534(m, q)
	a = m.M
	b = m.StepsLeft
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if f <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	B = A | -32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 1
l:
	m.StepsLeft = b - 1
	C = Fn19831(m, l0, l1, l2, l3, o, c, 0, l4)
	a = m.M
	b = m.StepsLeft
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	al = Fn15607(m, c)
	a = m.M
	b = m.StepsLeft
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ao <= 0 {
		x = C
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ap == aq {
		x = C
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = l2
	r = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = r
	D = l2 - 15
	if r < D {
		goto m
	}
	e = r
n:
	h = l2 - e
	i = g + 72
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if E&2 != 0 {
		goto o
	}
	F = ar
p:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = base.I32_extend16_s(E)
	if G < 0 {
		goto q
	}
	j = G >> 5
r:
	if e < j {
		goto s
	}
	H = j
t:
	I = 0
	if I <= e {
		goto u
	}
	s = I
v:
	J = F + s<<1
	if i == J {
		goto a
	}
	K = j - s
	if h < K {
		goto w
	}
	L = K
x:
	N = 0
	if N <= h {
		goto y
	}
	t = N
z:
	if t <= 0 {
		goto a
	}
	O = t << 1
	if O == 0 {
		goto a
	}
	base.MemoryCopy(m, i, J, O)
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(i+h<<1))) = uint16(P)
	Q = l2 + 15
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if R < P {
		goto A
	}
	u = R >> 5
B:
	if Q < u {
		goto C
	}
	S = u
D:
	k = S - l2
	l = g + 104
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if T&2 != 0 {
		goto E
	}
	U = au
F:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = base.I32_extend16_s(T)
	if V < 0 {
		goto G
	}
	n = V >> 5
H:
	if l2 < n {
		goto I
	}
	W = n
J:
	X = 0
	if X <= l2 {
		goto K
	}
	v = X
L:
	Y = U + v<<1
	if l == Y {
		goto b
	}
	Z = n - v
	if k < Z {
		goto M
	}
	aa = Z
N:
	ab = 0
	if ab <= k {
		goto O
	}
	w = ab
P:
	if w <= 0 {
		goto b
	}
	ac = w << 1
	if ac == 0 {
		goto b
	}
	base.MemoryCopy(m, l, Y, ac)
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65545
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(l+k<<1))) = uint16(aw)
	x = l2
e:
	m.G0 = d + 80
	m.StepsLeft = b
	return x
f:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ae&1 != 0 {
		goto Q
	}
R:
	goto c
Q:
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(af)
	goto R
g:
	z = ag
	goto h
i:
	aj = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aj)
	goto l
j:
	B = A&31 | f<<5
	goto k
d:
	m.StepsLeft = b
	return 0
m:
	e = D
	goto n
o:
	F = l1 + 6
	goto p
q:
	j = as
	goto r
s:
	H = e
	goto t
u:
	s = H
	goto v
w:
	L = h
	goto x
y:
	t = L
	goto z
A:
	u = at
	goto B
C:
	S = Q
	goto D
E:
	U = l1 + 6
	goto F
G:
	n = av
	goto H
I:
	W = l2
	goto J
K:
	v = W
	goto L
M:
	aa = k
	goto N
O:
	w = aa
	goto P
}
func Fn19831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var lF, c, lG, lH, eK, eL, eM, p, q, eN, cD, ap, aq, g, e, h int32
	var f, lI, cE, eO, lJ, eP, lK, y, i, cF, lL, cG, eQ, W, eR, eS int32
	var eT, cH, eU, eV, lM, eW, eX, eY, eZ, K, e0, ar, lN, e1, lO, cI int32
	var e2, X, z, lP, as, cJ, Y, at, au, lQ, e3, e4, lR, e5, av, e6 int32
	var e7, cK, e8, e9, fa, fb, cL, fc, fd, lS, fe, cM, ff, aw, ax, lT int32
	var fg, fh, lU, fi, ay, fj, fk, cN, fl, fm, fn, fo, cO, fp, lV, lW int32
	var az, cP, Z, aA, aB, lX, fq, fr, lY, fs, aC, ft, fu, cQ, fv, fw int32
	var fx, fy, cR, fz, fA, lZ, fB, cS, fC, aD, aE, l8, fD, fE, l9, fF int32
	var aF, fG, fH, cT, fI, fJ, fK, fL, cU, fM, ma, mb, fN, L, aa, mc int32
	var aG, A, fO, md, fP, me, fQ, mf, aH, mg, fR, mh, fS, ab, fT, mi int32
	var w, fU, mj, mk, B, ml, mm, mn, cV, mo, N, cW, mp, mq, mr, cX int32
	var fV, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, fW, mD, mE, mF int32
	var ac, mG, mH, mI, aI, cY, ad, aJ, aK, mJ, fX, fY, mK, fZ, aL, f0 int32
	var f1, cZ, f2, f3, f4, f5, c0, f6, f7, mL, f8, c1, f9, aM, aN, mM int32
	var ga, gb, mN, gc, aO, gd, ge, c2, gf, gg, gh, gi, c3, gj, mO, mP int32
	var mQ, aP, c4, ae, aQ, aR, mR, gk, gl, mS, gm, aS, gn, gp, c5, gq int32
	var gr, gs, gt, c6, gu, gv, mT, gw, c7, gx, aT, aU, mU, gy, gz, mV int32
	var gA, aV, gB, gC, c8, gD, gE, gF, gG, c9, gH, mW, aW, mX, aX, mY int32
	var aY, aZ, gI, gJ, gK, da, mZ, gL, gM, m0, gN, db, m1, gO, m2, m3 int32
	var m4, a0, m5, a1, a2, gP, gQ, gR, dc, m6, gS, gT, m7, gU, dd, m8 int32
	var m9, na, de, gV, gW, df, nb, gX, dg, gY, gZ, af, g0, dh, nc, g1 int32
	var di, nd, g2, a3, g3, g4, dj, g5, ne, dk, g6, g7, g8, dl, a4, g9 int32
	var nf, ha, hb, a5, a6, ng, nh, ni, nj, nk, nl, hc, O, a7, hd, he int32
	var nm, nn, no, dm, hf, np, nq, hg, nr, ns, nt, hh, nu, hi, hj, nv int32
	var nw, a8, nx, dn, ag, ny, hk, nz, hl, hm, ah, do, nA, hn, dp, nB int32
	var ho, a9, hp, hq, dq, hr, nC, dr, hs, ht, hu, ds, ba, hv, nD, hw int32
	var hx, bb, dt, bc, nE, bd, be, hy, hz, hA, du, nF, hB, hC, nG, hD int32
	var dv, nH, nI, dw, P, nJ, hE, hF, nK, nL, nM, dx, dy, hG, hH, bf int32
	var nN, bg, bh, hI, hJ, hK, dz, nO, hL, hM, nP, hN, dA, nQ, Q, nR int32
	var nS, nT, dB, ai, bi, bj, nU, hO, hP, nV, hQ, bk, hR, hS, dC, hT int32
	var hU, hV, hW, dD, hX, hY, nW, hZ, dE, h0, bl, bm, nX, h1, h2, nY int32
	var h3, bn, h4, h5, dF, h6, h7, h8, h9, dG, ia, nZ, dH, n0, ib, bo int32
	var n1, ic, dI, n2, id, bp, dJ, ie, ig, n3, bq, ih, ii, ij, br, n4 int32
	var bs, ik, n5, il, im, aj, in, bt, dK, ak, bu, bv, n6, io, ip, n7 int32
	var iq, bw, ir, is, dL, it, iu, iv, iw, dM, ix, iy, n8, iz, dN, iA int32
	var bx, by, n9, iB, iC, oa, iD, bz, iE, iF, dO, iG, iH, iI, iJ, dP int32
	var iK, ob, oc, od, iL, iM, oe, of, bA, og, bB, bC, iN, iO, iP, dQ int32
	var oh, iQ, iR, oi, iS, dR, oj, ok, iT, C, ol, t, om, dS, on, bD int32
	var iU, iV, oo, op, oq, or, os, iW, ot, bE, ou, bF, bG, iX, iY, iZ int32
	var dT, ov, i0, i1, ow, i2, dU, ox, D, oy, i3, i4, oz, oA, i5, oB int32
	var al, bH, oC, oD, oE, oF, oG, oH, oI, bI, dV, oJ, oK, oL, dW, dX int32
	var bJ, dY, oM, oN, oO, dZ, oP, oQ, oR, i6, i7, oS, bK, i8, oT, oU int32
	var oV, oW, oX, oY, oZ, d0, o0, o1, d1, i9, o2, ja, o3, o, o4, jb int32
	var o5, o6, o7, bL, jc, jd, je, d2, jf, am, jg, jh, d3, o8, R, d4 int32
	var o9, ji, jj, pa, jk, pb, bM, bN, pc, bO, bP, jl, jm, jn, d5, pd int32
	var jo, jp, pe, jq, d6, pf, pg, ph, pi, pj, pk, pl, bQ, pm, jr, pn int32
	var po, pp, pq, js, jt, pr, ps, ju, E, pt, bR, pu, bS, pv, pw, jv int32
	var jw, px, py, jx, pz, jy, jz, pA, pB, jA, pC, jB, jC, pD, pE, jD int32
	var pF, jE, jF, pG, pH, r, pI, F, jG, jH, pJ, u, pK, d7, pL, bT int32
	var jI, jJ, S, pM, pN, pO, pP, d8, pQ, T, d9, pR, pS, pT, ea, jK int32
	var pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, jL, eb, p5, p6, p7 int32
	var jM, an, p8, p9, jN, bU, jO, jP, bV, qa, bW, bX, jQ, jR, jS, ec int32
	var qb, jT, jU, qc, jV, ed, qd, qe, bY, qf, bZ, b0, jW, jX, jY, ee int32
	var qg, jZ, j0, qh, j1, ef, qi, qj, j2, j3, qk, b1, ql, b2, b3, j4 int32
	var j5, j6, eg, qm, j7, j8, qn, j9, eh, qo, qp, ka, kb, qq, b4, qr int32
	var b5, b6, kc, kd, ke, ei, qs, kf, kg, qt, kh, ej, qu, qv, ki, kj int32
	var b7, qw, kk, kl, b8, qx, b9, ca, km, kn, ko, ek, qy, kp, kq, qz int32
	var kr, el, qA, qB, qC, ks, kt, qD, cb, qE, cc, cd, ku, kv, kw, em int32
	var qF, kx, ky, qG, kz, en, qH, kA, qI, kB, kC, qJ, kD, kE, ce, qK int32
	var cf, cg, kF, kG, kH, eo, qL, kI, kJ, qM, kK, ep, qN, ch, kL, ci int32
	var qO, cj, ck, kM, kN, kO, eq, qP, kP, kQ, qQ, kR, er, qR, qS, qT int32
	var qU, qV, qW, kS, kT, qX, cl, qY, cm, cn, kU, kV, kW, es, qZ, kX int32
	var kY, q0, kZ, et, q1, eu, ao, k0, G, q2, q3, q4, q5, k1, ev, ew int32
	var H, q6, co, q7, cp, cq, k2, k3, k4, ex, q8, k5, k6, q9, k7, ey int32
	var ra, k8, k9, rb, cr, la, rc, rd, re, rf, rg, rh, ri, rj, U, rk int32
	var x, rl, ez, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, I int32
	var lb, lc, eA, ry, cs, ct, rz, ld, rA, le, cu, rB, eB, eC, rC, lf int32
	var rD, eD, rE, lg, lh, li, lj, rF, rG, rH, rI, rJ, rK, rL, rM, rN int32
	var lk, rO, s, rP, eE, rQ, cv, ll, lm, rR, rS, rT, rU, rV, rW, J int32
	var rX, ln, lo, rY, rZ, r0, V, r1, v, r2, r3, r4, r5, r6, r7, r8 int32
	var lp, lq, r9, cw, lr, sa, sb, sc, sd, se, sf, sg, sh, si, cx, sj int32
	var cy, cz, ls, lt, lu, eF, sk, lv, lw, sl, lx, eG, sm, sn, so, cA int32
	var sp, cB, cC, ly, lz, lA, eH, sq, lB, lC, sr, lD, eI, ss, j, k int32
	var l, n, eJ, d, st, su int32
	var lE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mm, mG, m9, ni, nv, oq, oY, pj, px, pA, pD, pG, pN, p8, qS, qV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rh, rn, rp, rr, rt, rv, rG, rI, rK, rT, r6, sf, sh, sn, st
	lF = m.G0
	c = lF - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 43677768
	lG = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(lG)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 11519572
	if l3 <= l2 {
		goto ab
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	eK = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if eK < 0 {
		goto ac
	}
	eL = eK >> 5
ad:
	eM = 15
	p = l2 + eM
	q = l2 - eM
	eN = 6
	cD = l1 + eN
	ap = -1
	aq = l2
	g = ap
	e = ap
	h = ap
	f = ap
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = aq + 1
	lI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cE < 0 {
		goto af
	}
	eO = cE >> 5
ag:
	if uint32(aq) < uint32(eO) {
		goto ah
	}
	y = 65535
ai:
	i = y & 65535
	cF = 0
	if i < cF {
		cG = cF
		goto C
	}
	if uint32(i) <= 255 {
		goto aj
	}
	if 27 < uint32(i-8206) {
		cG = cF
		goto C
	}
	cG = base.B2i32(uint32(i-8232) < 4294967272)
C:
	eQ = cG
ak:
	if eQ != 0 {
		j = g
		k = e
		l = h
		n = f
		goto c
	}
	W = 43799184
	if i&63488 != 55296 {
		goto al
	}
	eV = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	if eV == 0 {
		goto am
	}
	lM = 43799186
	if i == eV {
		goto an
	}
	eX = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	if eX != 0 {
		eY = eX
		goto D
	}
	z = 0
d:
	if z != 0 {
		goto ao
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if lW != 0 {
		goto ap
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c)+216))
	fN = 1
	L = mb - fN
	aa = L + fN
	mc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aG < 0 {
		goto aq
	}
	A = aG >> 5
ar:
	if base.B2i32(A <= aa)|base.B2i32(uint32(A) <= uint32(L)) == 0 {
		goto as
	}
at:
	if base.B2i32(A < L+5)|base.B2i32(uint32(A) <= uint32(L)) != 0 {
		goto j
	}
	fQ = 0
	mf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aG&2 != 0 {
		goto au
	}
	aH = mf
av:
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(aH+L<<1))))
	switch mg - 91 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
		ab = fQ
	}
f:
	fT = ab
ay:
	if fT != 0 {
		goto az
	}
	if i != 39 {
		goto aA
	}
	de = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	gV = de >> 5
	gW = 39
	df = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if df < 0 {
		goto aB
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if de < 0 {
		goto aC
	}
	dg = gV
aD:
	if df < dg {
		goto aE
	}
	gY = dg
aF:
	gZ = gX
	af = gY
aG:
	if de < 0 {
		goto aH
	}
	g0 = gV
aI:
	dh = g0 - af
	nc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g1&2 != 0 {
		goto aJ
	}
	di = nc
aK:
	nd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g2 = base.I32_extend16_s(g1)
	if g2 < 0 {
		goto aL
	}
	a3 = g2 >> 5
aM:
	if af < a3 {
		goto aN
	}
	g3 = a3
aO:
	g4 = 0
	if g4 <= af {
		goto aP
	}
	dj = g4
aQ:
	g5 = 0
	ne = m.G0
	dk = ne - 16
	m.G0 = dk
	*(*uint16)(unsafe.Add(a, uint32(dk)+14)) = uint16(gW)
	g6 = a3 - dj
	if dh < g6 {
		goto aR
	}
	g7 = g6
aS:
	g8 = 0
	if g8 <= dh {
		goto aT
	}
	dl = g8
aU:
	if dl <= 0 {
		a5 = g5
		goto E
	}
	a4 = di + dj<<1
	g9 = dl << 1
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if gW == nf {
		goto aW
	}
	ha = 2
	hb = g9 - ha
	if hb != 0 {
		a4 = a4 + ha
		g9 = hb
		goto aV
	}
	a5 = g5
E:
	m.G0 = dk + 16
	if a5 != 0 {
		goto aX
	}
	a6 = -1
aY:
	ng = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if a6 == ng {
		goto aZ
	}
	if 0 <= a6 {
		goto a0
	}
a1:
	bc = 0
	nE = m.G0
	bd = nE - 16
	m.G0 = bd
	be = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(be)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = bc
	hy = 15
	m.StepsLeft = b - 1
	hz = Fn15566(m, l2-hy, bc)
	a = m.M
	b = m.StepsLeft
	hA = l2 - hz
	du = be + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, hz, hA, du)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = du
	*(*uint16)(unsafe.Add(a, uint32(du+hA<<1))) = uint16(bc)
	nF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hB = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if hB < bc {
		goto a2
	}
	hC = hB >> 5
a3:
	m.StepsLeft = b - 1
	nG = Fn15567(m, l2+hy, hC)
	a = m.M
	b = m.StepsLeft
	hD = nG - l2
	dv = be + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, hD, dv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65556
	nH = 0
	*(*uint16)(unsafe.Add(a, uint32(dv+hD<<1))) = uint16(nH)
	m.G0 = bd + 16
	d = l2
b:
	m.StepsLeft = b - 1
	st = Fn15607(m, c+140)
	a = m.M
	b = m.StepsLeft
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	m.G0 = c + 224
	m.StepsLeft = b
	return d
ab:
	d = l2
	goto b
ac:
	eL = lH
	goto ad
a4:
	d = eJ
	goto b
af:
	eO = lI
	goto ag
ah:
	lJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cE&2 != 0 {
		goto a5
	}
	eP = lJ
a6:
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(aq<<1+eP))))
	y = lK
	goto ai
a5:
	eP = cD
	goto a6
c:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if eJ < l3 {
		aq = eJ
		g = j
		e = k
		h = l
		f = n
		goto ae
	}
	goto a4
aj:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))))
	eQ = int32(uint32(lL)>>2) & 1
	goto ak
e:
	z = X
	goto d
al:
	eR = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	if eR == i {
		X = W
		goto e
	}
	eS = W
	eT = eR
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eT == 0 {
		goto a8
	}
	cH = eS + 2
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(cH))))
	if eU != i {
		eS = cH
		eT = eU
		goto a7
	}
	X = cH
	goto e
a8:
	z = 0
	goto d
am:
	z = 0
	goto d
D:
	eZ = i & 56320
	K = W
	e0 = eY
	ar = lM
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != e0 {
		goto F
	}
	if base.B2i32(eZ == 55296) == 0 {
		goto ba
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(K+4))))
	if e1&64512 == 56320 {
		cI = e1
		goto G
	}
	X = K + 2
	goto e
an:
	if i&56320 != 55296 {
		X = W
		goto e
	}
	eW = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	if eW&64512 != 56320 {
		X = W
		goto e
	}
	eY = eW
	goto D
bb:
	z = 0
	goto d
G:
	e2 = 2
	if cI != 0 {
		K = K + e2
		e0 = cI
		ar = ar + e2
		goto a9
	}
	goto bb
F:
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(K+4))))
	cI = lO
	goto G
ba:
	if eZ != 56320 {
		goto bc
	}
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if lN&64512 == 55296 {
		goto F
	}
	z = ar
	goto d
bc:
	z = ar
	goto d
ao:
	if l6 == 0 {
		goto bd
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = l2
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(as)+64)) = cJ
	if cJ < q {
		goto be
	}
	Y = cJ
bf:
	at = l2 - Y
	au = as + 72
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if e3&2 != 0 {
		goto bg
	}
	e4 = lQ
bh:
	lR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e5 = base.I32_extend16_s(e3)
	if e5 < 0 {
		goto bi
	}
	av = e5 >> 5
bj:
	if Y < av {
		goto bk
	}
	e6 = av
bl:
	e7 = 0
	if e7 <= Y {
		goto bm
	}
	cK = e7
bn:
	e8 = e4 + cK<<1
	if au == e8 {
		goto k
	}
	e9 = av - cK
	if at < e9 {
		goto bo
	}
	fa = e9
bp:
	fb = 0
	if fb <= at {
		goto bq
	}
	cL = fb
br:
	if cL <= 0 {
		goto k
	}
	fc = cL << 1
	if fc == 0 {
		goto k
	}
	base.MemoryCopy(m, au, e8, fc)
k:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	fd = 0
	*(*uint16)(unsafe.Add(a, uint32(au+at<<1))) = uint16(fd)
	lS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fe = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if fe < fd {
		goto bs
	}
	cM = fe >> 5
bt:
	if p < cM {
		goto bu
	}
	ff = cM
bv:
	aw = ff - l2
	ax = as + 104
	lT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fg&2 != 0 {
		goto bw
	}
	fh = lT
bx:
	lU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fi = base.I32_extend16_s(fg)
	if fi < 0 {
		goto by
	}
	ay = fi >> 5
bz:
	if l2 < ay {
		goto bA
	}
	fj = ay
bB:
	fk = 0
	if fk <= l2 {
		goto bC
	}
	cN = fk
bD:
	fl = fh + cN<<1
	if ax == fl {
		goto l
	}
	fm = ay - cN
	if aw < fm {
		goto bE
	}
	fn = fm
bF:
	fo = 0
	if fo <= aw {
		goto bG
	}
	cO = fo
bH:
	if cO <= 0 {
		goto l
	}
	fp = cO << 1
	if fp == 0 {
		goto l
	}
	base.MemoryCopy(m, ax, fl, fp)
l:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ax
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65563
	lV = 0
	*(*uint16)(unsafe.Add(a, uint32(ax+aw<<1))) = uint16(lV)
	d = l2
	goto b
bd:
	lP = *(*int32)(unsafe.Add(a, uint32(c)+216))
	d = lP
	goto b
be:
	Y = q
	goto bf
bg:
	e4 = l1 + 6
	goto bh
bi:
	av = lR
	goto bj
bk:
	e6 = Y
	goto bl
bm:
	cK = e6
	goto bn
bo:
	fa = at
	goto bp
bq:
	cL = fa
	goto br
bs:
	cM = lS
	goto bt
bu:
	ff = p
	goto bv
bw:
	fh = l1 + 6
	goto bx
by:
	ay = lU
	goto bz
bA:
	fj = l2
	goto bB
bC:
	cN = fj
	goto bD
bE:
	fn = aw
	goto bF
bG:
	cO = fn
	goto bH
ap:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(az)+68)) = l2
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = cP
	if cP < q {
		goto bI
	}
	Z = cP
bJ:
	aA = l2 - Z
	aB = az + 72
	lX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fq&2 != 0 {
		goto bK
	}
	fr = lX
bL:
	lY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fs = base.I32_extend16_s(fq)
	if fs < 0 {
		goto bM
	}
	aC = fs >> 5
bN:
	if Z < aC {
		goto bO
	}
	ft = aC
bP:
	fu = 0
	if fu <= Z {
		goto bQ
	}
	cQ = fu
bR:
	fv = fr + cQ<<1
	if aB == fv {
		goto m
	}
	fw = aC - cQ
	if aA < fw {
		goto bS
	}
	fx = fw
bT:
	fy = 0
	if fy <= aA {
		goto bU
	}
	cR = fy
bV:
	if cR <= 0 {
		goto m
	}
	fz = cR << 1
	if fz == 0 {
		goto m
	}
	base.MemoryCopy(m, aB, fv, fz)
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aB
	fA = 0
	*(*uint16)(unsafe.Add(a, uint32(aB+aA<<1))) = uint16(fA)
	lZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fB = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if fB < fA {
		goto bW
	}
	cS = fB >> 5
bX:
	if p < cS {
		goto bY
	}
	fC = cS
bZ:
	aD = fC - l2
	aE = az + 104
	l8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fD&2 != 0 {
		goto b0
	}
	fE = l8
b1:
	l9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fF = base.I32_extend16_s(fD)
	if fF < 0 {
		goto b2
	}
	aF = fF >> 5
b3:
	if l2 < aF {
		goto b4
	}
	fG = aF
b5:
	fH = 0
	if fH <= l2 {
		goto b6
	}
	cT = fH
b7:
	fI = fE + cT<<1
	if aE == fI {
		goto n
	}
	fJ = aF - cT
	if aD < fJ {
		goto b8
	}
	fK = fJ
b9:
	fL = 0
	if fL <= aD {
		goto ca
	}
	cU = fL
cb:
	if cU <= 0 {
		goto n
	}
	fM = cU << 1
	if fM == 0 {
		goto n
	}
	base.MemoryCopy(m, aE, fI, fM)
n:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aE
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65542
	ma = 0
	*(*uint16)(unsafe.Add(a, uint32(aE+aD<<1))) = uint16(ma)
	d = l2
	goto b
bI:
	Z = q
	goto bJ
bK:
	fr = l1 + 6
	goto bL
bM:
	aC = lY
	goto bN
bO:
	ft = Z
	goto bP
bQ:
	cQ = ft
	goto bR
bS:
	fx = aA
	goto bT
bU:
	cR = fx
	goto bV
bW:
	cS = lZ
	goto bX
bY:
	fC = p
	goto bZ
b0:
	fE = l1 + 6
	goto b1
b2:
	aF = l9
	goto b3
b4:
	fG = l2
	goto b5
b6:
	cT = fG
	goto b7
b8:
	fK = aD
	goto b9
ca:
	cU = fK
	goto cb
aq:
	A = mc
	goto ar
as:
	fO = 1
	md = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aG&2 != 0 {
		goto cc
	}
	fP = md
cd:
	me = int32(*(*uint16)(unsafe.Add(a, uint32(L<<(uint(fO)%32)+fP))))
	if me == 91 {
		ab = fO
		goto f
	}
	goto at
cc:
	fP = l1 + 6
	goto cd
ax:
	if uint32(A) <= uint32(aa) {
		ab = fQ
		goto f
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(aH+aa<<1))))
	ab = base.B2i32(fS&65503 == 80) | base.B2i32(fS == 78)
	goto f
j:
	fT = 0
	goto ay
aw:
	if uint32(A) <= uint32(aa) {
		goto j
	}
	fR = 1
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(aH+aa<<(uint(fR)%32)))))
	if mh == 58 {
		ab = fR
		goto f
	}
	goto j
au:
	aH = l1 + 6
	goto av
az:
	mi = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = mi - 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	fU = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	if fU == 0 {
		goto ce
	}
	mk = *(*int32)(unsafe.Add(a, uint32(w)+136))
	m.StepsLeft = b - 1
	B = Fn18431(m, fU, l1, c+204, mk, l7)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mm = Fn16123(m, B)
	a = m.M
	b = m.StepsLeft
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	cV = w + 140
	mo = *(*int32)(unsafe.Add(a, uint32(w)+144))
	if 0 < mo {
		goto cf
	}
cg:
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(w)+308)))
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(w)+310)))
	if uint32(mu) <= uint32(mt) {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn15752(m, cV, B, l7)
	a = m.M
	b = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < mz {
		goto ci
	}
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(w)+308)))
	mD = fW + 1
	*(*uint16)(unsafe.Add(a, uint32(w)+308)) = uint16(mD)
	ac = fW
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(ac)
	m.StepsLeft = b - 1
	mG = Fn15588(m, l4, c+76, 0, 1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	mI = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < mI {
		goto cj
	}
	mP = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = mP
	j = g
	k = e
	l = h
	n = f
	goto c
a:
	m.StepsLeft = b
	return 0
ce:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	ac = 0
	goto g
ck:
	mE = *(*int32)(unsafe.Add(a, uint32(w)+56))
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(mE)+1110)))
	ac = mF + N
	goto g
cf:
	N = 0
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = 0
	if N < cW {
		cX = cW
		goto H
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if mp <= N {
		cX = cW
		goto H
	}
	mq = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(mq+N<<2)))
	cX = mr
H:
	if cX == B {
		goto ck
	}
	fV = N + 1
	ms = *(*int32)(unsafe.Add(a, uint32(w)+144))
	if fV < ms {
		N = fV
		goto cl
	}
	goto cg
ch:
	mv = *(*int32)(unsafe.Add(a, uint32(B)))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	m.StepsLeft = b - 1
	m.T0[mw].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65565
	ac = 0
	goto g
ci:
	mA = *(*int32)(unsafe.Add(a, uint32(B)))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+4))
	m.StepsLeft = b - 1
	m.T0[mB].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	ac = 0
	goto g
cj:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(aI)+68)) = l2
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+64)) = cY
	if cY < q {
		goto cm
	}
	ad = cY
cn:
	aJ = l2 - ad
	aK = aI + 72
	mJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fX&2 != 0 {
		goto co
	}
	fY = mJ
cp:
	mK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fZ = base.I32_extend16_s(fX)
	if fZ < 0 {
		goto cq
	}
	aL = fZ >> 5
cr:
	if ad < aL {
		goto cs
	}
	f0 = aL
ct:
	f1 = 0
	if f1 <= ad {
		goto cu
	}
	cZ = f1
cv:
	f2 = fY + cZ<<1
	if aK == f2 {
		goto o
	}
	f3 = aL - cZ
	if aJ < f3 {
		goto cw
	}
	f4 = f3
cx:
	f5 = 0
	if f5 <= aJ {
		goto cy
	}
	c0 = f5
cz:
	if c0 <= 0 {
		goto o
	}
	f6 = c0 << 1
	if f6 == 0 {
		goto o
	}
	base.MemoryCopy(m, aK, f2, f6)
o:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aK
	f7 = 0
	*(*uint16)(unsafe.Add(a, uint32(aK+aJ<<1))) = uint16(f7)
	mL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f8 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if f8 < f7 {
		goto cA
	}
	c1 = f8 >> 5
cB:
	if p < c1 {
		goto cC
	}
	f9 = c1
cD:
	aM = f9 - l2
	aN = aI + 104
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ga&2 != 0 {
		goto cE
	}
	gb = mM
cF:
	mN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gc = base.I32_extend16_s(ga)
	if gc < 0 {
		goto cG
	}
	aO = gc >> 5
cH:
	if l2 < aO {
		goto cI
	}
	gd = aO
cJ:
	ge = 0
	if ge <= l2 {
		goto cK
	}
	c2 = ge
cL:
	gf = gb + c2<<1
	if aN == gf {
		goto p
	}
	gg = aO - c2
	if aM < gg {
		goto cM
	}
	gh = gg
cN:
	gi = 0
	if gi <= aM {
		goto cO
	}
	c3 = gi
cP:
	if c3 <= 0 {
		goto p
	}
	gj = c3 << 1
	if gj == 0 {
		goto p
	}
	base.MemoryCopy(m, aN, gf, gj)
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65538
	mO = 0
	*(*uint16)(unsafe.Add(a, uint32(aN+aM<<1))) = uint16(mO)
	d = l2
	goto b
cm:
	ad = q
	goto cn
co:
	fY = l1 + 6
	goto cp
cq:
	aL = mK
	goto cr
cs:
	f0 = ad
	goto ct
cu:
	cZ = f0
	goto cv
cw:
	f4 = aJ
	goto cx
cy:
	c0 = f4
	goto cz
cA:
	c1 = mL
	goto cB
cC:
	f9 = p
	goto cD
cE:
	gb = l1 + 6
	goto cF
cG:
	aO = mN
	goto cH
cI:
	gd = l2
	goto cJ
cK:
	c2 = gd
	goto cL
cM:
	gh = aM
	goto cN
cO:
	c3 = gh
	goto cP
cQ:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	nR = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(nR)+1110)))
	if uint32(i) < uint32(nS) {
		goto I
	}
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+310)))
	if uint32(nT) <= uint32(i) {
		goto I
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = dB
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = l2
	if dB < q {
		goto cR
	}
	ai = dB
cS:
	bi = l2 - ai
	bj = Q + 72
	nU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if hO&2 != 0 {
		goto cT
	}
	hP = nU
cU:
	nV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hQ = base.I32_extend16_s(hO)
	if hQ < 0 {
		goto cV
	}
	bk = hQ >> 5
cW:
	if ai < bk {
		goto cX
	}
	hR = bk
cY:
	hS = 0
	if hS <= ai {
		goto cZ
	}
	dC = hS
c0:
	hT = hP + dC<<1
	if bj == hT {
		goto q
	}
	hU = bk - dC
	if bi < hU {
		goto c1
	}
	hV = hU
c2:
	hW = 0
	if hW <= bi {
		goto c3
	}
	dD = hW
c4:
	if dD <= 0 {
		goto q
	}
	hX = dD << 1
	if hX == 0 {
		goto q
	}
	base.MemoryCopy(m, bj, hT, hX)
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bj
	hY = 0
	*(*uint16)(unsafe.Add(a, uint32(bj+bi<<1))) = uint16(hY)
	nW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hZ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if hZ < hY {
		goto c5
	}
	dE = hZ >> 5
c6:
	if p < dE {
		goto c7
	}
	h0 = dE
c8:
	bl = h0 - l2
	bm = Q + 104
	nX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h1&2 != 0 {
		goto c9
	}
	h2 = nX
da:
	nY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h3 = base.I32_extend16_s(h1)
	if h3 < 0 {
		goto db
	}
	bn = h3 >> 5
dc:
	if l2 < bn {
		goto dd
	}
	h4 = bn
de:
	h5 = 0
	if h5 <= l2 {
		goto df
	}
	dF = h5
dg:
	h6 = h2 + dF<<1
	if bm == h6 {
		goto r
	}
	h7 = bn - dF
	if bl < h7 {
		goto dh
	}
	h8 = h7
di:
	h9 = 0
	if h9 <= bl {
		goto dj
	}
	dG = h9
dk:
	if dG <= 0 {
		goto r
	}
	ia = dG << 1
	if ia == 0 {
		goto r
	}
	base.MemoryCopy(m, bm, h6, ia)
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65566
	nZ = 0
	*(*uint16)(unsafe.Add(a, uint32(bm+bl<<1))) = uint16(nZ)
	d = l2
	goto b
aA:
	if i != 92 {
		goto cQ
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if l3 == mQ {
		goto dl
	}
	m.StepsLeft = b - 1
	aW = Fn15617(m, l1, c+216)
	a = m.M
	b = m.StepsLeft
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if aW == -1 {
		goto dm
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m2 = *(*int32)(unsafe.Add(a, uint32(gO)+56))
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(m2)+1110)))
	if aW < m3 {
		goto J
	}
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(gO)+310)))
	if m4 <= aW {
		goto J
	}
	a0 = 0
	m5 = m.G0
	a1 = m5 - 16
	m.G0 = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(a2)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(a2)+64)) = a0
	gP = 15
	m.StepsLeft = b - 1
	gQ = Fn15566(m, l2-gP, a0)
	a = m.M
	b = m.StepsLeft
	gR = l2 - gQ
	dc = a2 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, gQ, gR, dc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = dc
	*(*uint16)(unsafe.Add(a, uint32(dc+gR<<1))) = uint16(a0)
	m6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gS < a0 {
		goto dn
	}
	gT = gS >> 5
do:
	m.StepsLeft = b - 1
	m7 = Fn15567(m, l2+gP, gT)
	a = m.M
	b = m.StepsLeft
	gU = m7 - l2
	dd = a2 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, gU, dd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65566
	m8 = 0
	*(*uint16)(unsafe.Add(a, uint32(dd+gU<<1))) = uint16(m8)
	m.G0 = a1 + 16
	d = l2
	goto b
dl:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(aP)+68)) = l2
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = c4
	if c4 < q {
		goto dp
	}
	ae = c4
dq:
	aQ = l2 - ae
	aR = aP + 72
	mR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if gk&2 != 0 {
		goto dr
	}
	gl = mR
ds:
	mS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gm = base.I32_extend16_s(gk)
	if gm < 0 {
		goto dt
	}
	aS = gm >> 5
du:
	if ae < aS {
		goto dv
	}
	gn = aS
dw:
	gp = 0
	if gp <= ae {
		goto dx
	}
	c5 = gp
dy:
	gq = gl + c5<<1
	if aR == gq {
		goto s
	}
	gr = aS - c5
	if aQ < gr {
		goto dz
	}
	gs = gr
dA:
	gt = 0
	if gt <= aQ {
		goto dB
	}
	c6 = gt
dC:
	if c6 <= 0 {
		goto s
	}
	gu = c6 << 1
	if gu == 0 {
		goto s
	}
	base.MemoryCopy(m, aR, gq, gu)
s:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aR
	gv = 0
	*(*uint16)(unsafe.Add(a, uint32(aR+aQ<<1))) = uint16(gv)
	mT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gw = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gw < gv {
		goto dD
	}
	c7 = gw >> 5
dE:
	if p < c7 {
		goto dF
	}
	gx = c7
dG:
	aT = gx - l2
	aU = aP + 104
	mU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if gy&2 != 0 {
		goto dH
	}
	gz = mU
dI:
	mV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gA = base.I32_extend16_s(gy)
	if gA < 0 {
		goto dJ
	}
	aV = gA >> 5
dK:
	if l2 < aV {
		goto dL
	}
	gB = aV
dM:
	gC = 0
	if gC <= l2 {
		goto dN
	}
	c8 = gC
dO:
	gD = gz + c8<<1
	if aU == gD {
		goto t
	}
	gE = aV - c8
	if aT < gE {
		goto dP
	}
	gF = gE
dQ:
	gG = 0
	if gG <= aT {
		goto dR
	}
	c9 = gG
dS:
	if c9 <= 0 {
		goto t
	}
	gH = c9 << 1
	if gH == 0 {
		goto t
	}
	base.MemoryCopy(m, aU, gD, gH)
t:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65552
	mW = 0
	*(*uint16)(unsafe.Add(a, uint32(aU+aT<<1))) = uint16(mW)
	d = l2
	goto b
dp:
	ae = q
	goto dq
dr:
	gl = l1 + 6
	goto ds
dt:
	aS = mS
	goto du
dv:
	gn = ae
	goto dw
dx:
	c5 = gn
	goto dy
dz:
	gs = aQ
	goto dA
dB:
	c6 = gs
	goto dC
dD:
	c7 = mT
	goto dE
dF:
	gx = p
	goto dG
dH:
	gz = l1 + 6
	goto dI
dJ:
	aV = mV
	goto dK
dL:
	gB = l2
	goto dM
dN:
	c8 = gB
	goto dO
dP:
	gF = aT
	goto dQ
dR:
	c9 = gF
	goto dS
dm:
	aX = 0
	mY = m.G0
	aY = mY - 16
	m.G0 = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(aZ)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(aZ)+64)) = aX
	gI = 15
	m.StepsLeft = b - 1
	gJ = Fn15566(m, l2-gI, aX)
	a = m.M
	b = m.StepsLeft
	gK = l2 - gJ
	da = aZ + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, gJ, gK, da)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = da
	*(*uint16)(unsafe.Add(a, uint32(da+gK<<1))) = uint16(aX)
	mZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gL = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gL < aX {
		goto dT
	}
	gM = gL >> 5
dU:
	m.StepsLeft = b - 1
	m0 = Fn15567(m, l2+gI, gM)
	a = m.M
	b = m.StepsLeft
	gN = m0 - l2
	db = aZ + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, gN, db)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65540
	m1 = 0
	*(*uint16)(unsafe.Add(a, uint32(db+gN<<1))) = uint16(m1)
	m.G0 = aY + 16
	d = l2
	goto b
dT:
	gM = mZ
	goto dU
J:
	m.StepsLeft = b - 1
	m9 = Fn15618(m, l4, aW)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	j = g
	k = e
	l = h
	n = f
	goto c
dn:
	gT = m6
	goto do
aB:
	nb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gZ = nb
	af = 0
	goto aG
aC:
	dg = gX
	goto aD
aE:
	gY = df
	goto aF
aH:
	g0 = gZ
	goto aI
aJ:
	di = l1 + 6
	goto aK
aL:
	a3 = nd
	goto aM
aN:
	g3 = af
	goto aO
aP:
	dj = g3
	goto aQ
aR:
	g7 = dh
	goto aS
aT:
	dl = g7
	goto aU
aW:
	a5 = a4
	goto E
aX:
	a6 = (a5 - di) >> 1
	goto aY
aZ:
	nh = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(nh)
	m.StepsLeft = b - 1
	ni = Fn15588(m, l4, c+76, 0, 1)
	a = m.M
	b = m.StepsLeft
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = nk + 1
	j = g
	k = e
	l = h
	n = f
	goto c
u:
	nI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	dw = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if dw < 0 {
		goto dV
	}
	P = dw >> 5
dW:
	if P <= O {
		j = O
		k = e
		l = P
		n = f
		goto c
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if dw&2 != 0 {
		goto dX
	}
	hE = nJ
dY:
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	nK = *(*int32)(unsafe.Add(a, uint32(hF)+56))
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(nK)+1110)))
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(hF)+310)))
	dx = O
	dy = O<<1 + hE
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) <= uint32(dx) {
		goto K
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(dy))))
	if uint32(hG) < uint32(nL) {
		goto K
	}
	if uint32(hG) < uint32(nM) {
		goto d0
	}
K:
	hH = dx + 1
	if hH != P {
		dx = hH
		dy = dy + 2
		goto dZ
	}
	j = O
	k = e
	l = P
	n = f
	goto c
a0:
	nl = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	hc = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if hc < 0 {
		goto d1
	}
	O = hc >> 5
d2:
	a7 = a6
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	if hd&1 != 0 {
		goto d4
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dm = base.I32_extend16_s(hd)
	if dm < 0 {
		goto d5
	}
	hf = dm >> 5
d6:
	if hf == 0 {
		goto L
	}
	np = dm & 30
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(np)
L:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+216))
	hg = c + 140
	nr = *(*int32)(unsafe.Add(a, uint32(l1)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+12))
	m.StepsLeft = b - 1
	m.T0[ns].(func(*base.Module, int32, int32, int32, int32))(m, l1, nq, a7, hg)
	a = m.M
	b = m.StepsLeft
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	hh = 0
	nu = *(*int32)(unsafe.Add(a, uint32(c)+148))
	hi = int32(*(*int16)(unsafe.Add(a, uint32(c)+144)))
	if hi < hh {
		goto d7
	}
	hj = hi >> 5
d8:
	m.StepsLeft = b - 1
	nv = Fn15645(m, l4, hg, hh, hj)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	a8 = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = a8
	if l3 <= a8 {
		goto u
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dn = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dn < 0 {
		goto d9
	}
	ag = dn >> 5
ea:
	if uint32(ag) <= uint32(a8) {
		goto u
	}
	ny = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dn&2 != 0 {
		goto eb
	}
	hk = ny
ec:
	nz = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1+hk))))
	if nz != 39 {
		goto u
	}
	hl = 39
	hm = a7 + 2
	if hm < ag {
		goto ed
	}
	ah = ag
ee:
	do = ag - ah
	nA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if hn&2 != 0 {
		goto ef
	}
	dp = nA
eg:
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ho = base.I32_extend16_s(hn)
	if ho < 0 {
		goto eh
	}
	a9 = ho >> 5
ei:
	if ah < a9 {
		goto ej
	}
	hp = a9
ek:
	hq = 0
	if hq <= ah {
		goto el
	}
	dq = hq
em:
	hr = 0
	nC = m.G0
	dr = nC - 16
	m.G0 = dr
	*(*uint16)(unsafe.Add(a, uint32(dr)+14)) = uint16(hl)
	hs = a9 - dq
	if do < hs {
		goto en
	}
	ht = hs
eo:
	hu = 0
	if hu <= do {
		goto ep
	}
	ds = hu
eq:
	if ds <= 0 {
		bb = hr
		goto M
	}
	ba = dp + dq<<1
	hv = ds << 1
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if hl == nD {
		goto es
	}
	hw = 2
	hx = hv - hw
	if hx != 0 {
		ba = ba + hw
		hv = hx
		goto er
	}
	bb = hr
M:
	m.G0 = dr + 16
	if bb != 0 {
		goto et
	}
	dt = -1
eu:
	if 0 <= dt {
		a7 = dt
		goto d3
	}
	goto a1
d1:
	O = nl
	goto d2
d4:
	he = c + 140
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(he)+4)))
	if nm&1 != 0 {
		goto ev
	}
ew:
	goto L
ev:
	nn = 2
	*(*uint16)(unsafe.Add(a, uint32(he)+4)) = uint16(nn)
	goto ew
d5:
	hf = no
	goto d6
d7:
	hj = nu
	goto d8
d9:
	ag = nx
	goto ea
eb:
	hk = cD
	goto ec
ed:
	ah = hm
	goto ee
ef:
	dp = l1 + 6
	goto eg
eh:
	a9 = nB
	goto ei
ej:
	hp = ah
	goto ek
el:
	dq = hp
	goto em
en:
	ht = do
	goto eo
ep:
	ds = ht
	goto eq
es:
	bb = ba
	goto M
et:
	dt = (bb - dp) >> 1
	goto eu
a2:
	hC = nF
	goto a3
dV:
	P = nI
	goto dW
dX:
	hE = l4 + eN
	goto dY
d0:
	bf = 0
	nN = m.G0
	bg = nN - 16
	m.G0 = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bh)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bh)+64)) = bf
	hI = 15
	m.StepsLeft = b - 1
	hJ = Fn15566(m, l2-hI, bf)
	a = m.M
	b = m.StepsLeft
	hK = l2 - hJ
	dz = bh + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, hJ, hK, dz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = dz
	*(*uint16)(unsafe.Add(a, uint32(dz+hK<<1))) = uint16(bf)
	nO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hL = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if hL < bf {
		goto ex
	}
	hM = hL >> 5
ey:
	m.StepsLeft = b - 1
	nP = Fn15567(m, l2+hI, hM)
	a = m.M
	b = m.StepsLeft
	hN = nP - l2
	dA = bh + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, hN, dA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65566
	nQ = 0
	*(*uint16)(unsafe.Add(a, uint32(dA+hN<<1))) = uint16(nQ)
	m.G0 = bg + 16
	d = l2
	goto b
ex:
	hM = nO
	goto ey
I:
	dH = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ib = int32(*(*int16)(unsafe.Add(a, uint32(l5)+4)))
	if ib < dH {
		goto ez
	}
	bo = ib >> 5
eA:
	n1 = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+4)))
	if ic&2 != 0 {
		goto eB
	}
	dI = n1
eC:
	n2 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	id = base.I32_extend16_s(ic)
	if id < 0 {
		goto eD
	}
	bp = id >> 5
eE:
	if dH < bp {
		goto eF
	}
	dJ = bp
eG:
	ie = dI + dJ<<1
	ig = 0
	n3 = m.G0
	bq = n3 - 16
	m.G0 = bq
	*(*uint16)(unsafe.Add(a, uint32(bq)+14)) = uint16(i)
	ih = bp - dJ
	if bo < ih {
		goto eH
	}
	ii = ih
eI:
	ij = 0
	if ij <= bo {
		goto eJ
	}
	br = ij
eK:
	if br <= 0 {
		aj = ig
		goto v
	}
	if i&63488 == 55296 {
		goto eL
	}
	bs = ie
	ik = br << 1
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n5 = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if i == n5 {
		goto eN
	}
	il = 2
	im = ik - il
	if im != 0 {
		bs = bs + il
		ik = im
		goto eM
	}
	aj = ig
v:
	m.G0 = bq + 16
	if aj != 0 {
		goto eO
	}
	in = -1
eP:
	if 0 <= in {
		goto eQ
	}
eR:
	switch i - 36 {
	case 0:
		goto eS
	case 1, 3, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto eT
	case 2:
		goto N
	case 4:
		goto eU
	case 5:
		goto eV
	case 6, 7, 27:
		goto eW
	case 10:
		goto eX
	case 28:
		goto eY
	case 58:
		goto eZ
	case 87:
		goto e0
	case 88:
		goto e1
	case 89:
		goto e2
	default:
	}
	if i == 8710 {
		goto N
	}
eT:
	ch = 65535
	kL = 26
	if base.B2i32(uint32((y-127)&ch) < 65442)|base.B2i32(uint32((y-48)&ch) < 10)|(base.B2i32(uint32((y-65)&ch) < uint32(kL))|base.B2i32(uint32((y-97)&ch) < uint32(kL))) == 0 {
		goto e3
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(y)
	m.StepsLeft = b - 1
	qS = Fn15588(m, l4, c+76, 0, 1)
	a = m.M
	b = m.StepsLeft
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	j = g
	k = e
	l = h
	n = f
	goto c
cR:
	ai = q
	goto cS
cT:
	hP = l1 + 6
	goto cU
cV:
	bk = nV
	goto cW
cX:
	hR = ai
	goto cY
cZ:
	dC = hR
	goto c0
c1:
	hV = bi
	goto c2
c3:
	dD = hV
	goto c4
c5:
	dE = nW
	goto c6
c7:
	h0 = p
	goto c8
c9:
	h2 = l1 + 6
	goto da
db:
	bn = nY
	goto dc
dd:
	h4 = l2
	goto de
df:
	dF = h4
	goto dg
dh:
	h8 = bl
	goto di
dj:
	dG = h8
	goto dk
ez:
	bo = n0
	goto eA
eB:
	dI = l5 + 6
	goto eC
eD:
	bp = n2
	goto eE
eF:
	dJ = dH
	goto eG
eH:
	ii = bo
	goto eI
eJ:
	br = ii
	goto eK
eL:
	m.StepsLeft = b - 1
	n4 = Fn15532(m, ie, br, bq+14, 1)
	a = m.M
	b = m.StepsLeft
	aj = n4
	goto v
eN:
	aj = bs
	goto v
eO:
	in = (aj - dI) >> 1
	goto eP
eQ:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bt)+68)) = l2
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+64)) = dK
	if dK < q {
		goto e4
	}
	ak = dK
e5:
	bu = l2 - ak
	bv = bt + 72
	n6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	io = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if io&2 != 0 {
		goto e6
	}
	ip = n6
e7:
	n7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iq = base.I32_extend16_s(io)
	if iq < 0 {
		goto e8
	}
	bw = iq >> 5
e9:
	if ak < bw {
		goto fa
	}
	ir = bw
fb:
	is = 0
	if is <= ak {
		goto fc
	}
	dL = is
fd:
	it = ip + dL<<1
	if bv == it {
		goto w
	}
	iu = bw - dL
	if bu < iu {
		goto fe
	}
	iv = iu
ff:
	iw = 0
	if iw <= bu {
		goto fg
	}
	dM = iw
fh:
	if dM <= 0 {
		goto w
	}
	ix = dM << 1
	if ix == 0 {
		goto w
	}
	base.MemoryCopy(m, bv, it, ix)
w:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bv
	iy = 0
	*(*uint16)(unsafe.Add(a, uint32(bv+bu<<1))) = uint16(iy)
	n8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iz = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iz < iy {
		goto fi
	}
	dN = iz >> 5
fj:
	if p < dN {
		goto fk
	}
	iA = dN
fl:
	bx = iA - l2
	by = bt + 104
	n9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if iB&2 != 0 {
		goto fm
	}
	iC = n9
fn:
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iD = base.I32_extend16_s(iB)
	if iD < 0 {
		goto fo
	}
	bz = iD >> 5
fp:
	if l2 < bz {
		goto fq
	}
	iE = bz
fr:
	iF = 0
	if iF <= l2 {
		goto fs
	}
	dO = iF
ft:
	iG = iC + dO<<1
	if by == iG {
		goto x
	}
	iH = bz - dO
	if bx < iH {
		goto fu
	}
	iI = iH
fv:
	iJ = 0
	if iJ <= bx {
		goto fw
	}
	dP = iJ
fx:
	if dP <= 0 {
		goto x
	}
	iK = dP << 1
	if iK == 0 {
		goto x
	}
	base.MemoryCopy(m, by, iG, iK)
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65567
	ob = 0
	*(*uint16)(unsafe.Add(a, uint32(by+bx<<1))) = uint16(ob)
	goto eR
e4:
	ak = q
	goto e5
e6:
	ip = l1 + 6
	goto e7
e8:
	bw = n7
	goto e9
fa:
	ir = ak
	goto fb
fc:
	dL = ir
	goto fd
fe:
	iv = bu
	goto ff
fg:
	dM = iv
	goto fh
fi:
	dN = n8
	goto fj
fk:
	iA = p
	goto fl
fm:
	iC = l1 + 6
	goto fn
fo:
	bz = oa
	goto fp
fq:
	iE = l2
	goto fr
fs:
	dO = iE
	goto ft
fu:
	iI = bx
	goto fv
fw:
	dP = iI
	goto fx
N:
	rj = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = rj
	U = c + 68
	rk = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	x = Fn19731(m, l1, U)
	a = m.M
	b = m.StepsLeft
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	if x == 0 {
		goto fy
	}
	m.StepsLeft = b - 1
	ez = Fn19732(m, x, 0)
	a = m.M
	b = m.StepsLeft
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	if ez != 0 {
		goto fz
	}
fA:
	m.StepsLeft = b - 1
	rp = Fn15607(m, x+196)
	a = m.M
	b = m.StepsLeft
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rr = Fn15607(m, x+132)
	a = m.M
	b = m.StepsLeft
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rt = Fn15607(m, x+68)
	a = m.M
	b = m.StepsLeft
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rv = Fn15607(m, x+4)
	a = m.M
	b = m.StepsLeft
	rw = m.ExcPending
	if rw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, x)
	a = m.M
	b = m.StepsLeft
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	I = ez
fB:
	if I == 0 {
		goto y
	}
	lb = 0
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	eA = base.I32_extend16_s(lc)
	if lc&17 != 0 {
		cs = lb
		goto O
	}
	if eA&2 != 0 {
		cs = l1 + 6
		goto O
	}
	ry = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cs = ry
O:
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	rz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eA < 0 {
		goto fC
	}
	ld = eA >> 5
fD:
	m.StepsLeft = b - 1
	rA = Fn15660(m, cs+ct<<1, ld-ct)
	a = m.M
	b = m.StepsLeft
	le = rA - cs
	cu = le >> 1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	rB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eB = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if eB < 0 {
		goto fE
	}
	eC = eB >> 5
fF:
	if eC != cu {
		goto fG
	}
	lh = lb
	li = ct
fH:
	*(*int32)(unsafe.Add(a, uint32(U))) = li
	if lh == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	lj = Fn19729(m, I)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rG = Fn15607(m, I+132)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rI = Fn15607(m, I+68)
	a = m.M
	b = m.StepsLeft
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	rK = Fn15607(m, I+4)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, I)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	if lj == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 43799216
	rN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	lk = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	rO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	s = c + 76
	rP = 8
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(rP)
	*(*int32)(unsafe.Add(a, uint32(s))) = 11519572
	eE = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if eE == 0 {
		goto fI
	}
	m.StepsLeft = b - 1
	cv = Fn15534(m, eE)
	a = m.M
	b = m.StepsLeft
	ll = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if cv <= 1023 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cv
	lm = ll | -32
fK:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = eE
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(lm)
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cv + 1
fL:
	m.StepsLeft = b - 1
	rR = Fn19831(m, l0, l1, rO, l3, l4, s, 1, l7)
	a = m.M
	b = m.StepsLeft
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = rR
	m.StepsLeft = b - 1
	rT = Fn15607(m, s)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	rV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = rV
	rW = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(rW)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 11519572
	if lk < 0 {
		goto fM
	}
	J = lk >> 5
fN:
	rX = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ln = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if ln < 0 {
		goto fO
	}
	lo = ln >> 5
fP:
	rY = *(*int32)(unsafe.Add(a, uint32(l4)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+12))
	m.StepsLeft = b - 1
	m.T0[rZ].(func(*base.Module, int32, int32, int32, int32))(m, l4, J, lo, s)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	V = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	if V != 0 {
		goto fQ
	}
	cx = 0
	sj = m.G0
	cy = sj - 16
	m.G0 = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cz)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cz)+64)) = cx
	ls = 15
	m.StepsLeft = b - 1
	lt = Fn15566(m, l2-ls, cx)
	a = m.M
	b = m.StepsLeft
	lu = l2 - lt
	eF = cz + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, lt, lu, eF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = eF
	*(*uint16)(unsafe.Add(a, uint32(eF+lu<<1))) = uint16(cx)
	sk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lv = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if lv < cx {
		goto fR
	}
	lw = lv >> 5
fS:
	m.StepsLeft = b - 1
	sl = Fn15567(m, l2+ls, lw)
	a = m.M
	b = m.StepsLeft
	lx = sl - l2
	eG = cz + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, lx, eG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	sm = 0
	*(*uint16)(unsafe.Add(a, uint32(eG+lx<<1))) = uint16(sm)
	m.G0 = cy + 16
	m.StepsLeft = b - 1
	sn = Fn15607(m, c+76)
	a = m.M
	b = m.StepsLeft
	so = m.ExcPending
	if so != 0 {
		goto a
	}
	d = l2
	goto b
P:
	m.StepsLeft = b - 1
	kT = Fn15493(m, 92)
	a = m.M
	b = m.StepsLeft
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	if kT == 0 {
		goto fT
	}
	eu = 0
	if bU < eu {
		goto fU
	}
	ao = kS
fV:
	if ao == f {
		goto fW
	}
	k0 = ao - 1
fX:
	if ao == h {
		goto fY
	}
	G = k0
fZ:
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+56))
	m.StepsLeft = b - 1
	q4 = Fn19779(m, kT, l4, G, ao, 0, q3)
	a = m.M
	b = m.StepsLeft
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	if i != 63 {
		goto f0
	}
	ev = eu
	ew = 1
Q:
	m.StepsLeft = b - 1
	H = Fn15493(m, 20)
	a = m.M
	b = m.StepsLeft
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	if H == 0 {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ew
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ev
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = q4
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 43798924
	*(*int32)(unsafe.Add(a, uint32(H))) = 43798872
	k8 = 0
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if G|base.B2i32(k9&1 == k8) == k8 {
		goto f2
	}
	rb = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cr = base.I32_extend16_s(k9)
	if cr < 0 {
		goto f3
	}
	la = cr >> 5
f4:
	if uint32(G) < uint32(la) {
		goto f5
	}
R:
	re = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	rf = Fn19834(m, re, H, l7)
	a = m.M
	b = m.StepsLeft
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(rf)
	m.StepsLeft = b - 1
	rh = Fn15588(m, l4, c+76, 0, 1)
	a = m.M
	b = m.StepsLeft
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	j = g
	k = e
	l = h
	n = f
	goto c
f6:
	qU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+89)) = uint8(qU)
	m.StepsLeft = b - 1
	qV = Fn15607(m, c+76)
	a = m.M
	b = m.StepsLeft
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	j = g
	k = e
	l = h
	n = f
	goto c
eY:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if b7 < 0 {
		goto f7
	}
	if b7 != 0 {
		goto f8
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if kA == 0 {
		goto f9
	}
	if 0 <= kA {
		goto S
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kD = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 1
	if kD < 0 {
		goto ga
	}
	kE = kD >> 5
gb:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = kE
	j = g
	k = e
	l = h
	n = f
	goto c
e1:
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if 0 <= qq {
		goto gc
	}
	qv = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ki = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if ki < 0 {
		goto gd
	}
	kj = ki >> 5
ge:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = kj
	j = g
	k = e
	l = h
	n = f
	goto c
e2:
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 0 <= qk {
		goto gf
	}
	qp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ka = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if ka < 0 {
		goto gg
	}
	kb = ka >> 5
gh:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = kb
	j = g
	k = e
	l = h
	n = f
	goto c
e0:
	qe = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 <= qe {
		goto gi
	}
	qj = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	j2 = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if j2 < 0 {
		goto gj
	}
	j3 = j2 >> 5
gk:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = j3
	j = g
	k = e
	l = h
	n = f
	goto c
eW:
	jN = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if l6 == 0 {
		goto gl
	}
	jO = bU >> 5
	if bU < 0 {
		goto gm
	}
	jP = jO
gn:
	if jP != eL {
		kS = jO
		goto P
	}
	bV = 0
	qa = m.G0
	bW = qa - 16
	m.G0 = bW
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bX)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bX)+64)) = bV
	jQ = 15
	m.StepsLeft = b - 1
	jR = Fn15566(m, l2-jQ, bV)
	a = m.M
	b = m.StepsLeft
	jS = l2 - jR
	ec = bX + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, jR, jS, ec)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = ec
	*(*uint16)(unsafe.Add(a, uint32(ec+jS<<1))) = uint16(bV)
	qb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jT = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jT < bV {
		goto gp
	}
	jU = jT >> 5
gq:
	m.StepsLeft = b - 1
	qc = Fn15567(m, l2+jQ, jU)
	a = m.M
	b = m.StepsLeft
	jV = qc - l2
	ed = bX + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, jV, ed)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65546
	qd = 0
	*(*uint16)(unsafe.Add(a, uint32(ed+jV<<1))) = uint16(qd)
	m.G0 = bW + 16
	d = l2
	goto b
eX:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	pI = m.G0
	F = pI - 80
	m.G0 = F
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(r)+376)))
	if jG != 65535 {
		an = jG
		goto h
	}
	m.StepsLeft = b - 1
	jH = Fn15493(m, 152)
	a = m.M
	b = m.StepsLeft
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	if jH != 0 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	an = 0
h:
	m.G0 = F + 80
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(an)
	m.StepsLeft = b - 1
	p8 = Fn15588(m, l4, c+76, 0, 1)
	a = m.M
	b = m.StepsLeft
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	j = g
	k = e
	l = h
	n = f
	goto c
eS:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+216))
	if l3 == d0 {
		goto gs
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if d1 < 0 {
		goto gt
	}
	i9 = d1 >> 5
gu:
	if uint32(d0) < uint32(i9) {
		goto gv
	}
	o = 65535
gw:
	if uint32(o) <= 55295 {
		goto gx
	}
	if uint32(o) <= 65535 {
		goto gy
	}
	if 1114111 < uint32(o) {
		bL = 4876
		goto z
	}
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>10)&4194302)+uint32(_consts[9]))))
	o7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&126+o6<<1)+uint32(_consts[10]))))
	bL = o&31 + o7<<2
z:
	jc = 1
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(bL<<(uint(jc)%32))+uint32(_consts[10]))))
	je = int32(uint32(jd)>>6) - jc
	if 704 <= uint32(jd) {
		goto gz
	}
	d2 = je
gA:
	if d2&128 == 0 {
		am = je
		goto i
	}
	if uint32(o-97) <= 25 {
		goto gB
	}
	if uint32(o-65) <= 25 {
		goto gC
	}
	if uint32(o-65345) <= 25 {
		goto gD
	}
	if uint32(o-65313) < 26 {
		goto gE
	}
	jf = d2
gF:
	am = jf
i:
	jg = base.I32_extend8_s(am)
	if 10 <= jg {
		goto gG
	}
	jh = jg
gH:
	if uint32(jh-1) <= 8 {
		goto gI
	}
	pl = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = pl
	bQ = c + 76
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	jr = *(*int32)(unsafe.Add(a, uint32(pm)+136))
	pn = *(*int32)(unsafe.Add(a, uint32(jr)))
	po = *(*int32)(unsafe.Add(a, uint32(pn)+16))
	m.StepsLeft = b - 1
	m.T0[po].(func(*base.Module, int32, int32, int32, int32, int32))(m, bQ, jr, l1, c+204, l3)
	a = m.M
	b = m.StepsLeft
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	pq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	js = int32(*(*int16)(unsafe.Add(a, uint32(c)+80)))
	if js < 0 {
		goto gJ
	}
	jt = js >> 5
gK:
	if jt == 0 {
		goto f6
	}
	pr = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ju = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	pt = m.G0
	bR = pt - 16
	m.G0 = bR
	pu = *(*int32)(unsafe.Add(a, uint32(E)+164))
	m.StepsLeft = b - 1
	bS = Fn15723(m, pu, bQ)
	a = m.M
	b = m.StepsLeft
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	if bS == 0 {
		goto gL
	}
	jA = 0
	pC = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	jB = int32(*(*int16)(unsafe.Add(a, uint32(bS)+4)))
	if jB < jA {
		goto gM
	}
	jC = jB >> 5
gN:
	m.StepsLeft = b - 1
	pD = Fn15645(m, l4, bS, jA, jC)
	a = m.M
	b = m.StepsLeft
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
A:
	m.G0 = bR + 16
	if ju < 0 {
		goto gO
	}
	jD = ju >> 5
gP:
	pF = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	jE = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if jE < 0 {
		goto gQ
	}
	jF = jE >> 5
gR:
	m.StepsLeft = b - 1
	pG = Fn15607(m, bQ)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	j = g
	k = jD
	l = h
	n = jF
	goto c
eU:
	ok = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	iT = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = C + 1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 43799200
	ol = *(*int32)(unsafe.Add(a, uint32(c)+216))
	t = c + 76
	om = 8
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(om)
	*(*int32)(unsafe.Add(a, uint32(t))) = 11519572
	dS = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if dS == 0 {
		goto gS
	}
	m.StepsLeft = b - 1
	bD = Fn15534(m, dS)
	a = m.M
	b = m.StepsLeft
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if bD <= 1023 {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bD
	iV = iU | -32
gU:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = dS
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(iV)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bD + 1
gV:
	m.StepsLeft = b - 1
	oo = Fn19831(m, l0, l1, ol, l3, l4, t, 1, l7)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = oo
	m.StepsLeft = b - 1
	oq = Fn15607(m, t)
	a = m.M
	b = m.StepsLeft
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	os = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = os
	m.StepsLeft = b - 1
	iW = Fn15493(m, 92)
	a = m.M
	b = m.StepsLeft
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if iW == 0 {
		goto gW
	}
	if iT < 0 {
		goto gX
	}
	D = iT >> 5
gY:
	oy = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	i3 = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if i3 < 0 {
		goto gZ
	}
	i4 = i3 >> 5
g0:
	oz = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+56))
	m.StepsLeft = b - 1
	i5 = Fn19779(m, iW, l4, D, i4, C, oA)
	a = m.M
	b = m.StepsLeft
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bH = al + 284
	oC = *(*int32)(unsafe.Add(a, uint32(al)+288))
	if oC < C {
		goto g1
	}
g2:
	oE = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < oE {
		goto B
	}
	m.StepsLeft = b - 1
	oF = Fn19833(m, al, C, l7)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	oH = *(*int32)(unsafe.Add(a, uint32(al)+56))
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(oH)+1110)))
	bI = C - 1
	dV = 0
	if bI < dV {
		dW = dV
		goto T
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if oJ <= bI {
		dW = dV
		goto T
	}
	oK = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	oL = *(*int32)(unsafe.Add(a, uint32(oK+bI<<2)))
	dW = oL
T:
	if dW == 0 {
		goto g3
	}
g4:
	oP = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < oP {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65568
B:
	i6 = 0
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if D|base.B2i32(i7&1 == i6) == i6 {
		goto g5
	}
	oS = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	bK = base.I32_extend16_s(i7)
	if bK < 0 {
		goto g6
	}
	i8 = bK >> 5
g7:
	if uint32(D) < uint32(i8) {
		goto g8
	}
U:
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	oW = Fn19833(m, oV, C, l7)
	a = m.M
	b = m.StepsLeft
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(oW)
	m.StepsLeft = b - 1
	oY = Fn15588(m, l4, c+76, 0, 1)
	a = m.M
	b = m.StepsLeft
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	j = g
	k = e
	l = h
	n = f
	goto c
eZ:
	od = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	iL = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if iL < 0 {
		goto g9
	}
	iM = iL >> 5
ha:
	if iM != 0 {
		goto V
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if oe != 0 {
		goto V
	}
	of = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+88)) = uint8(of)
	j = g
	k = e
	l = h
	n = f
	goto c
eV:
	oc = *(*int32)(unsafe.Add(a, uint32(c)+216))
	d = oc
	goto b
V:
	bA = 0
	og = m.G0
	bB = og - 16
	m.G0 = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bC)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bC)+64)) = bA
	iN = 15
	m.StepsLeft = b - 1
	iO = Fn15566(m, l2-iN, bA)
	a = m.M
	b = m.StepsLeft
	iP = l2 - iO
	dQ = bC + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, iO, iP, dQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = dQ
	*(*uint16)(unsafe.Add(a, uint32(dQ+iP<<1))) = uint16(bA)
	oh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iQ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iQ < bA {
		goto hb
	}
	iR = iQ >> 5
hc:
	m.StepsLeft = b - 1
	oi = Fn15567(m, l2+iN, iR)
	a = m.M
	b = m.StepsLeft
	iS = oi - l2
	dR = bC + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, iS, dR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = dR
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65544
	oj = 0
	*(*uint16)(unsafe.Add(a, uint32(dR+iS<<1))) = uint16(oj)
	m.G0 = bB + 16
	d = l2
	goto b
g9:
	iM = od
	goto ha
hb:
	iR = oh
	goto hc
gS:
	on = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(on)
	goto gV
gT:
	iV = iU&31 | bD<<5
	goto gU
gW:
	bE = 0
	ou = m.G0
	bF = ou - 16
	m.G0 = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bG)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bG)+64)) = bE
	iX = 15
	m.StepsLeft = b - 1
	iY = Fn15566(m, l2-iX, bE)
	a = m.M
	b = m.StepsLeft
	iZ = l2 - iY
	dT = bG + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, iY, iZ, dT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = dT
	*(*uint16)(unsafe.Add(a, uint32(dT+iZ<<1))) = uint16(bE)
	ov = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i0 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if i0 < bE {
		goto hd
	}
	i1 = i0 >> 5
he:
	m.StepsLeft = b - 1
	ow = Fn15567(m, l2+iX, i1)
	a = m.M
	b = m.StepsLeft
	i2 = ow - l2
	dU = bG + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, i2, dU)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	ox = 0
	*(*uint16)(unsafe.Add(a, uint32(dU+i2<<1))) = uint16(ox)
	m.G0 = bF + 16
	d = l2
	goto b
hd:
	i1 = ov
	goto he
gX:
	D = ok
	goto gY
gZ:
	i4 = oy
	goto g0
g1:
	m.StepsLeft = b - 1
	Fn15751(m, bH, C, l7)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	goto g2
hf:
	m.StepsLeft = b - 1
	Fn15755(m, bH, i5, bI)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15755(m, dX, i5, bJ)
	a = m.M
	b = m.StepsLeft
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	goto B
g3:
	dX = al + 140
	bJ = oF - oI
	dY = 0
	if bJ < dY {
		dZ = dY
		goto W
	}
	oM = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	if oM <= bJ {
		dZ = dY
		goto W
	}
	oN = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	oO = *(*int32)(unsafe.Add(a, uint32(oN+bJ<<2)))
	dZ = oO
W:
	if dZ == 0 {
		goto hf
	}
	goto g4
g5:
	m.StepsLeft = b - 1
	Fn15638(m, l4)
	a = m.M
	b = m.StepsLeft
	goto U
g6:
	i8 = oS
	goto g7
g8:
	if D <= 1023 {
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = D
	oU = bK | 65504
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(oU)
hh:
	goto U
hg:
	oT = bK&31 | D<<5
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(oT)
	goto hh
gs:
	o0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+89)) = uint8(o0)
	j = g
	k = e
	l = h
	n = f
	goto c
gt:
	i9 = o1
	goto gu
gv:
	o2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d1&2 != 0 {
		goto hi
	}
	ja = o2
hj:
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<1+ja))))
	o = o3
	goto gw
hi:
	ja = cD
	goto hj
gx:
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454)+uint32(_consts[10]))))
	bL = o&31 + o4<<2
	goto z
gy:
	if uint32(o) < 56320 {
		goto hk
	}
	jb = 0
hl:
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(o)>>4)&268435454+jb)+uint32(_consts[10]))))
	bL = o&31 + o5<<2
	goto z
hk:
	jb = 640
	goto hl
gz:
	d2 = -1
	goto gA
gB:
	am = o - 87
	goto i
gC:
	am = o - 55
	goto i
gD:
	am = o - 55
	goto i
gE:
	jf = o - 23
	goto gF
gG:
	jh = -1
	goto gH
gI:
	d3 = c + 216
	o8 = *(*int32)(unsafe.Add(a, uint32(d3)))
	R = o8
	d4 = 0
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ji = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ji < 0 {
		goto hn
	}
	jj = ji >> 5
ho:
	if jj <= R {
		goto X
	}
	m.StepsLeft = b - 1
	pa = Fn15624(m, l1, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jk = Fn16640(m, pa, 10)
	a = m.M
	b = m.StepsLeft
	if jk < 0 {
		goto X
	}
	lE = base.I64_extend_i32_u(jk) + base.I64_extend_i32_s(d4)*10
	if lE <= 2147483647 {
		R = R + 1
		d4 = base.I32_wrap_i64(lE)
		goto hm
	}
	bM = -1
Y:
	if bM < 0 {
		goto hp
	}
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	ph = Fn19833(m, pg, bM, l7)
	a = m.M
	b = m.StepsLeft
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+76)) = uint16(ph)
	m.StepsLeft = b - 1
	pj = Fn15588(m, l4, c+76, 0, 1)
	a = m.M
	b = m.StepsLeft
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	j = g
	k = e
	l = h
	n = f
	goto c
X:
	pb = *(*int32)(unsafe.Add(a, uint32(d3)))
	if R == pb {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = R
	bM = d4
	goto Y
hn:
	jj = o9
	goto ho
hq:
	bM = -1
	goto Y
hp:
	bN = 0
	pc = m.G0
	bO = pc - 16
	m.G0 = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(bP)+64)) = bN
	jl = 15
	m.StepsLeft = b - 1
	jm = Fn15566(m, l2-jl, bN)
	a = m.M
	b = m.StepsLeft
	jn = l2 - jm
	d5 = bP + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, jm, jn, d5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = d5
	*(*uint16)(unsafe.Add(a, uint32(d5+jn<<1))) = uint16(bN)
	pd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jo = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jo < bN {
		goto hr
	}
	jp = jo >> 5
hs:
	m.StepsLeft = b - 1
	pe = Fn15567(m, l2+jl, jp)
	a = m.M
	b = m.StepsLeft
	jq = pe - l2
	d6 = bP + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, jq, d6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65553
	pf = 0
	*(*uint16)(unsafe.Add(a, uint32(d6+jq<<1))) = uint16(pf)
	m.G0 = bO + 16
	d = l2
	goto b
hr:
	jp = pd
	goto hs
gJ:
	jt = pq
	goto gK
gL:
	pw = *(*int32)(unsafe.Add(a, uint32(E)+320))
	jv = int32(*(*int16)(unsafe.Add(a, uint32(E)+316)))
	if jv < 0 {
		goto ht
	}
	jw = jv >> 5
hu:
	if jw == 0 {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto A
ht:
	jw = pw
	goto hu
hv:
	m.StepsLeft = b - 1
	px = Fn15613(m, E+312, bQ)
	a = m.M
	b = m.StepsLeft
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(E)+310)))
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(E)+308)))
	if uint32(jx) <= uint32(pz) {
		goto hw
	}
	jy = 1
	jz = jx - jy
	*(*uint16)(unsafe.Add(a, uint32(E)+310)) = uint16(jz)
	*(*uint16)(unsafe.Add(a, uint32(bR)+14)) = uint16(jz)
	m.StepsLeft = b - 1
	pA = Fn15588(m, l4, bR+14, 0, jy)
	a = m.M
	b = m.StepsLeft
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	goto A
hw:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto A
gM:
	jC = pC
	goto gN
gO:
	jD = ps
	goto gP
gQ:
	jF = pF
	goto gR
hx:
	p6 = *(*int32)(unsafe.Add(a, uint32(r)+56))
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(p6)+1110)))
	jM = p7 + T
	*(*uint16)(unsafe.Add(a, uint32(r)+376)) = uint16(jM)
	an = jM
	goto h
gr:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 43799440
	u = F + 16
	pK = 8
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(pK)
	*(*int32)(unsafe.Add(a, uint32(u))) = 11519572
	d7 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if d7 == 0 {
		goto hy
	}
	m.StepsLeft = b - 1
	bT = Fn15534(m, d7)
	a = m.M
	b = m.StepsLeft
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if bT <= 1023 {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bT
	jJ = jI | -32
hA:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d7
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(jJ)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bT + 1
hB:
	m.StepsLeft = b - 1
	S = Fn16825(m, jH, u, l7)
	a = m.M
	b = m.StepsLeft
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pN = Fn15607(m, u)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	pP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = pP
	d8 = r + 140
	pQ = *(*int32)(unsafe.Add(a, uint32(r)+144))
	if 0 < pQ {
		goto hC
	}
hD:
	pV = int32(*(*uint16)(unsafe.Add(a, uint32(r)+308)))
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(r)+310)))
	if uint32(pW) <= uint32(pV) {
		goto hE
	}
	m.StepsLeft = b - 1
	Fn15752(m, d8, S, l7)
	a = m.M
	b = m.StepsLeft
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if p1 <= 0 {
		goto hF
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(S)))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+4))
	m.StepsLeft = b - 1
	m.T0[p3].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
hG:
	jL = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+376)) = uint16(jL)
	an = jL
	goto h
hy:
	pL = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(pL)
	goto hB
hz:
	jJ = jI&31 | bT<<5
	goto hA
hC:
	T = 0
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = 0
	if T < d9 {
		ea = d9
		goto Z
	}
	pR = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if pR <= T {
		ea = d9
		goto Z
	}
	pS = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	pT = *(*int32)(unsafe.Add(a, uint32(pS+T<<2)))
	ea = pT
Z:
	if ea == S {
		goto hx
	}
	jK = T + 1
	pU = *(*int32)(unsafe.Add(a, uint32(r)+144))
	if jK < pU {
		T = jK
		goto hH
	}
	goto hD
hF:
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(r)+308)))
	p5 = eb + 1
	*(*uint16)(unsafe.Add(a, uint32(r)+308)) = uint16(p5)
	*(*uint16)(unsafe.Add(a, uint32(r)+376)) = uint16(eb)
	an = eb
	goto h
hE:
	pX = *(*int32)(unsafe.Add(a, uint32(S)))
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+4))
	m.StepsLeft = b - 1
	m.T0[pY].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	pZ = m.ExcPending
	if pZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65565
	goto hG
gl:
	kS = bU >> 5
	goto P
gm:
	jP = jN
	goto gn
gp:
	jU = qb
	goto gq
gi:
	bY = 0
	qf = m.G0
	bZ = qf - 16
	m.G0 = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b0)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b0)+64)) = bY
	jW = 15
	m.StepsLeft = b - 1
	jX = Fn15566(m, l2-jW, bY)
	a = m.M
	b = m.StepsLeft
	jY = l2 - jX
	ee = b0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, jX, jY, ee)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = ee
	*(*uint16)(unsafe.Add(a, uint32(ee+jY<<1))) = uint16(bY)
	qg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jZ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jZ < bY {
		goto hI
	}
	j0 = jZ >> 5
hJ:
	m.StepsLeft = b - 1
	qh = Fn15567(m, l2+jW, j0)
	a = m.M
	b = m.StepsLeft
	j1 = qh - l2
	ef = b0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, j1, ef)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = ef
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65549
	qi = 0
	*(*uint16)(unsafe.Add(a, uint32(ef+j1<<1))) = uint16(qi)
	m.G0 = bZ + 16
	d = l2
	goto b
hI:
	j0 = qg
	goto hJ
gj:
	j3 = qj
	goto gk
gf:
	b1 = 0
	ql = m.G0
	b2 = ql - 16
	m.G0 = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b3)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b3)+64)) = b1
	j4 = 15
	m.StepsLeft = b - 1
	j5 = Fn15566(m, l2-j4, b1)
	a = m.M
	b = m.StepsLeft
	j6 = l2 - j5
	eg = b3 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, j5, j6, eg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = eg
	*(*uint16)(unsafe.Add(a, uint32(eg+j6<<1))) = uint16(b1)
	qm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j7 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j7 < b1 {
		goto hK
	}
	j8 = j7 >> 5
hL:
	m.StepsLeft = b - 1
	qn = Fn15567(m, l2+j4, j8)
	a = m.M
	b = m.StepsLeft
	j9 = qn - l2
	eh = b3 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, j9, eh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65551
	qo = 0
	*(*uint16)(unsafe.Add(a, uint32(eh+j9<<1))) = uint16(qo)
	m.G0 = b2 + 16
	d = l2
	goto b
hK:
	j8 = qm
	goto hL
gg:
	kb = qp
	goto gh
gc:
	b4 = 0
	qr = m.G0
	b5 = qr - 16
	m.G0 = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b6)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b6)+64)) = b4
	kc = 15
	m.StepsLeft = b - 1
	kd = Fn15566(m, l2-kc, b4)
	a = m.M
	b = m.StepsLeft
	ke = l2 - kd
	ei = b6 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, kd, ke, ei)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = ei
	*(*uint16)(unsafe.Add(a, uint32(ei+ke<<1))) = uint16(b4)
	qs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kf = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kf < b4 {
		goto hM
	}
	kg = kf >> 5
hN:
	m.StepsLeft = b - 1
	qt = Fn15567(m, l2+kc, kg)
	a = m.M
	b = m.StepsLeft
	kh = qt - l2
	ej = b6 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, kh, ej)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = ej
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65550
	qu = 0
	*(*uint16)(unsafe.Add(a, uint32(ej+kh<<1))) = uint16(qu)
	m.G0 = b5 + 16
	d = l2
	goto b
hM:
	kg = qs
	goto hN
gd:
	kj = qv
	goto ge
f7:
	qw = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kk = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if kk < 0 {
		goto hO
	}
	kl = kk >> 5
hP:
	if 0 < kl {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b7 - 1
	j = g
	k = e
	l = h
	n = f
	goto c
hO:
	kl = qw
	goto hP
hQ:
	b8 = 0
	qx = m.G0
	b9 = qx - 16
	m.G0 = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(ca)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(ca)+64)) = b8
	km = 15
	m.StepsLeft = b - 1
	kn = Fn15566(m, l2-km, b8)
	a = m.M
	b = m.StepsLeft
	ko = l2 - kn
	ek = ca + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, kn, ko, ek)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = ek
	*(*uint16)(unsafe.Add(a, uint32(ek+ko<<1))) = uint16(b8)
	qy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kp = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kp < b8 {
		goto hR
	}
	kq = kp >> 5
hS:
	m.StepsLeft = b - 1
	qz = Fn15567(m, l2+km, kq)
	a = m.M
	b = m.StepsLeft
	kr = qz - l2
	el = ca + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, kr, el)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65545
	qA = 0
	*(*uint16)(unsafe.Add(a, uint32(el+kr<<1))) = uint16(qA)
	m.G0 = b9 + 16
	d = l2
	goto b
hR:
	kq = qy
	goto hS
f8:
	qB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	qC = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ks = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if ks < 0 {
		goto hT
	}
	kt = ks >> 5
hU:
	if qB == kt {
		goto hV
	}
hW:
	cb = 0
	qE = m.G0
	cc = qE - 16
	m.G0 = cc
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cd)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cd)+64)) = cb
	ku = 15
	m.StepsLeft = b - 1
	kv = Fn15566(m, l2-ku, cb)
	a = m.M
	b = m.StepsLeft
	kw = l2 - kv
	em = cd + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, kv, kw, em)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = em
	*(*uint16)(unsafe.Add(a, uint32(em+kw<<1))) = uint16(cb)
	qF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kx = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kx < cb {
		goto hX
	}
	ky = kx >> 5
hY:
	m.StepsLeft = b - 1
	qG = Fn15567(m, l2+ku, ky)
	a = m.M
	b = m.StepsLeft
	kz = qG - l2
	en = cd + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, kz, en)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = en
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65545
	qH = 0
	*(*uint16)(unsafe.Add(a, uint32(en+kz<<1))) = uint16(qH)
	m.G0 = cc + 16
	d = l2
	goto b
hZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = b7 + 1
	j = g
	k = e
	l = h
	n = f
	goto c
hT:
	kt = qC
	goto hU
hV:
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if qD < 0 {
		goto hZ
	}
	goto hW
hX:
	ky = qF
	goto hY
S:
	ce = 0
	qK = m.G0
	cf = qK - 16
	m.G0 = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cg)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cg)+64)) = ce
	kF = 15
	m.StepsLeft = b - 1
	kG = Fn15566(m, l2-kF, ce)
	a = m.M
	b = m.StepsLeft
	kH = l2 - kG
	eo = cg + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, kG, kH, eo)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = eo
	*(*uint16)(unsafe.Add(a, uint32(eo+kH<<1))) = uint16(ce)
	qL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kI = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kI < ce {
		goto h0
	}
	kJ = kI >> 5
h1:
	m.StepsLeft = b - 1
	qM = Fn15567(m, l2+kF, kJ)
	a = m.M
	b = m.StepsLeft
	kK = qM - l2
	ep = cg + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, kK, ep)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = ep
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65545
	qN = 0
	*(*uint16)(unsafe.Add(a, uint32(ep+kK<<1))) = uint16(qN)
	m.G0 = cf + 16
	d = l2
	goto b
f9:
	qI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	kB = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if kB < 0 {
		goto h2
	}
	kC = kB >> 5
h3:
	if kC != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = -1
	j = g
	k = e
	l = h
	n = f
	goto c
h2:
	kC = qI
	goto h3
ga:
	kE = qJ
	goto gb
h0:
	kJ = qL
	goto h1
e3:
	ci = 0
	qO = m.G0
	cj = qO - 16
	m.G0 = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(ck)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(ck)+64)) = ci
	kM = 15
	m.StepsLeft = b - 1
	kN = Fn15566(m, l2-kM, ci)
	a = m.M
	b = m.StepsLeft
	kO = l2 - kN
	eq = ck + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, kN, kO, eq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = eq
	*(*uint16)(unsafe.Add(a, uint32(eq+kO<<1))) = uint16(ci)
	qP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kP = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kP < ci {
		goto h4
	}
	kQ = kP >> 5
h5:
	m.StepsLeft = b - 1
	qQ = Fn15567(m, l2+kM, kQ)
	a = m.M
	b = m.StepsLeft
	kR = qQ - l2
	er = ck + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, kR, er)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = er
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65555
	qR = 0
	*(*uint16)(unsafe.Add(a, uint32(er+kR<<1))) = uint16(qR)
	m.G0 = cj + 16
	d = l2
	goto b
h4:
	kQ = qP
	goto h5
fT:
	cl = 0
	qY = m.G0
	cm = qY - 16
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cn)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cn)+64)) = cl
	kU = 15
	m.StepsLeft = b - 1
	kV = Fn15566(m, l2-kU, cl)
	a = m.M
	b = m.StepsLeft
	kW = l2 - kV
	es = cn + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, kV, kW, es)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = es
	*(*uint16)(unsafe.Add(a, uint32(es+kW<<1))) = uint16(cl)
	qZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kX = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kX < cl {
		goto h6
	}
	kY = kX >> 5
h7:
	m.StepsLeft = b - 1
	q0 = Fn15567(m, l2+kU, kY)
	a = m.M
	b = m.StepsLeft
	kZ = q0 - l2
	et = cn + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, kZ, et)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cm)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	q1 = 0
	*(*uint16)(unsafe.Add(a, uint32(et+kZ<<1))) = uint16(q1)
	m.G0 = cm + 16
	d = l2
	goto b
h6:
	kY = qZ
	goto h7
fU:
	ao = jN
	goto fV
fW:
	k0 = e
	goto fX
fY:
	G = g
	goto fZ
f0:
	k1 = 2147483647
	if i != 43 {
		ev = eu
		ew = k1
		goto Q
	}
	ev = 1
	ew = k1
	goto Q
f1:
	co = 0
	q7 = m.G0
	cp = q7 - 16
	m.G0 = cp
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cq)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cq)+64)) = co
	k2 = 15
	m.StepsLeft = b - 1
	k3 = Fn15566(m, l2-k2, co)
	a = m.M
	b = m.StepsLeft
	k4 = l2 - k3
	ex = cq + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, k3, k4, ex)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = ex
	*(*uint16)(unsafe.Add(a, uint32(ex+k4<<1))) = uint16(co)
	q8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k5 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if k5 < co {
		goto h8
	}
	k6 = k5 >> 5
h9:
	m.StepsLeft = b - 1
	q9 = Fn15567(m, l2+k2, k6)
	a = m.M
	b = m.StepsLeft
	k7 = q9 - l2
	ey = cq + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, k7, ey)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cp)+8)) = ey
	*(*int32)(unsafe.Add(a, uint32(l7))) = 7
	ra = 0
	*(*uint16)(unsafe.Add(a, uint32(ey+k7<<1))) = uint16(ra)
	m.G0 = cp + 16
	d = l2
	goto b
h8:
	k6 = q8
	goto h9
f2:
	m.StepsLeft = b - 1
	Fn15638(m, l4)
	a = m.M
	b = m.StepsLeft
	goto R
f3:
	la = rb
	goto f4
f5:
	if G <= 1023 {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = G
	rd = cr | 65504
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(rd)
ib:
	goto R
ia:
	rc = cr&31 | G<<5
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(rc)
	goto ib
y:
	cA = 0
	sp = m.G0
	cB = sp - 16
	m.G0 = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(cC)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(cC)+64)) = cA
	ly = 15
	m.StepsLeft = b - 1
	lz = Fn15566(m, l2-ly, cA)
	a = m.M
	b = m.StepsLeft
	lA = l2 - lz
	eH = cC + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, lz, lA, eH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = eH
	*(*uint16)(unsafe.Add(a, uint32(eH+lA<<1))) = uint16(cA)
	sq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lB = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if lB < cA {
		goto ic
	}
	lC = lB >> 5
id:
	m.StepsLeft = b - 1
	sr = Fn15567(m, l2+ly, lC)
	a = m.M
	b = m.StepsLeft
	lD = sr - l2
	eI = cC + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l2, lD, eI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cB)+8)) = eI
	*(*int32)(unsafe.Add(a, uint32(l7))) = 65570
	ss = 0
	*(*uint16)(unsafe.Add(a, uint32(eI+lD<<1))) = uint16(ss)
	m.G0 = cB + 16
	d = l2
	goto b
fy:
	*(*int32)(unsafe.Add(a, uint32(U))) = rk
	I = 0
	goto fB
fz:
	m.StepsLeft = b - 1
	rn = Fn15613(m, ez+132, x+196)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	goto fA
fC:
	ld = rz
	goto fD
fE:
	eC = rB
	goto fF
fG:
	if uint32(cu) < uint32(eC) {
		goto ie
	}
	eD = 65535
ig:
	rE = base.B2i32(eD == 40)
	if eD == 40 {
		goto ih
	}
	lg = ct
ii:
	lh = rE
	li = lg
	goto fH
ie:
	rC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if eB&2 != 0 {
		goto ij
	}
	lf = rC
ik:
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(lf+le))))
	eD = rD
	goto ig
ij:
	lf = l1 + 6
	goto ik
ih:
	lg = cu + 1
	goto ii
fI:
	rQ = 2
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(rQ)
	goto fL
fJ:
	lm = ll&31 | cv<<5
	goto fK
fM:
	J = rN
	goto fN
fO:
	lo = rX
	goto fP
fQ:
	m.StepsLeft = b - 1
	v = Fn15493(m, 84)
	a = m.M
	b = m.StepsLeft
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	if v != 0 {
		goto il
	}
im:
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = lj
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 43799060
	*(*int32)(unsafe.Add(a, uint32(V))) = 43799012
	lp = 0
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if J|base.B2i32(lq&1 == lp) == lp {
		goto in
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	cw = base.I32_extend16_s(lq)
	if cw < 0 {
		goto io
	}
	lr = cw >> 5
ip:
	if uint32(J) < uint32(lr) {
		goto iq
	}
aa:
	sc = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.StepsLeft = b - 1
	sd = Fn19834(m, sc, V, l7)
	a = m.M
	b = m.StepsLeft
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+222)) = uint16(sd)
	m.StepsLeft = b - 1
	sf = Fn15588(m, l4, c+222, 0, 1)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sh = Fn15607(m, c+76)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	j = g
	k = e
	l = h
	n = f
	goto c
il:
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+56))
	r5 = 2
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(r5)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 43798556
	*(*int32)(unsafe.Add(a, uint32(v))) = 43798508
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 11519572
	m.StepsLeft = b - 1
	r6 = Fn15613(m, v+8, s)
	a = m.M
	b = m.StepsLeft
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = r4
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = 0
	r8 = 256
	*(*uint16)(unsafe.Add(a, uint32(v)+76)) = uint16(r8)
	goto im
in:
	m.StepsLeft = b - 1
	Fn15638(m, l4)
	a = m.M
	b = m.StepsLeft
	goto aa
io:
	lr = r9
	goto ip
iq:
	if J <= 1023 {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = J
	sb = cw | 65504
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(sb)
is:
	goto aa
ir:
	sa = cw&31 | J<<5
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(sa)
	goto is
fR:
	lw = sk
	goto fS
ic:
	lC = sq
	goto id
}
func Fn19837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, lO, lP, d, o, lQ, aH, eP, lR, lS, eQ, b9, eR, lT, eS, eT int32
	var lU, eU, eV, lV, eW, eX, ca, lW, lX, lY, lZ, l5, K, l6, eY, l7 int32
	var l8, l9, C, ma, aI, eZ, mb, mc, e0, cb, e1, md, e2, e3, me, e4 int32
	var e5, mf, e6, e7, aJ, mg, mh, mi, mj, mk, ml, Y, mm, cc, cd, mn int32
	var e8, e9, mo, fa, fb, k, mp, aK, aL, ce, c, P, Z, p, mq, cf int32
	var fc, mr, fd, ms, fe, aM, Q, cg, mt, ch, ff, ci, fg, fh, mu, fi int32
	var cj, fj, fk, ai, fl, ck, mv, fm, cl, mw, fn, aN, fo, fp, cm, fq int32
	var mx, cn, fr, fs, ft, co, aO, fu, my, fv, fw, aP, fx, fy, aj, aa int32
	var fz, mz, cp, aQ, fA, fB, cq, fC, ak, mA, fD, mB, cr, cs, fE, fF int32
	var ct, fG, cu, fH, fI, fJ, fK, fL, al, am, mC, cv, fM, mD, fN, mE int32
	var ab, cw, mF, cx, fO, cy, fP, an, mG, cz, fQ, mH, fR, mI, ac, cA int32
	var mJ, cB, fS, l, cC, mK, mL, mM, mN, fT, mO, mP, mQ, aR, mR, D int32
	var mS, mT, fU, fV, cD, mU, aS, aT, mV, fW, mW, fX, aU, mX, cE, cF int32
	var mY, fY, mZ, cG, m0, fZ, f0, f1, m1, f2, m2, f3, f4, m3, m4, m5 int32
	var m6, m7, m8, f5, cH, m9, na, aV, cI, nb, f6, f7, nc, nd, aW, ne int32
	var aX, nf, f8, f9, cJ, ng, aY, aZ, nh, ga, ni, gb, a0, nj, cK, cL int32
	var nk, gc, nl, cM, nm, gd, ge, gf, nn, gg, no, np, a1, nq, a2, gh int32
	var gi, gj, cN, nr, gk, gl, ns, gm, cO, nt, nu, nv, nw, nx, ny, nz int32
	var a3, nA, a4, gn, gp, gq, cP, nB, gr, gs, nC, gt, cQ, nD, ao, cR int32
	var nE, nF, nG, nH, nI, nJ, nK, gu, nL, gv, nM, gw, nN, nO, nP, nQ int32
	var nR, gx, gy, n, nS, gz, gA, nT, nU, cS, nV, nW, nX, nY, nZ, gB int32
	var n0, cT, n1, n2, n3, n4, gC, n5, n6, gD, n7, n8, n9, x, oa, cU int32
	var ob, oc, od, oe, of, og, oh, oi, cV, oj, h, a5, y, ok, cW, ol int32
	var a6, gE, gF, a7, om, on, oo, cX, a8, op, oq, or, g, os, cY, ot int32
	var a9, gG, gH, gI, ou, ov, ow, ox, cZ, oy, ba, gJ, gK, gL, oz, oA int32
	var oB, oC, c0, oD, bb, gM, gN, gO, oE, oF, oG, gP, R, c1, gQ, ap int32
	var bc, oH, gR, gS, oI, gT, bd, gU, gV, c2, gW, gX, gY, gZ, c3, g0 int32
	var g1, g2, oJ, g3, c4, g4, be, oK, g5, g6, oL, g7, bf, g8, g9, c5 int32
	var ha, hb, hc, hd, c6, he, oM, oN, f, hf, hg, oO, oP, oQ, c7, hh int32
	var oR, E, oS, hi, oT, hj, hk, hl, oU, oV, t, oW, bg, c8, oX, hm int32
	var oY, c9, hn, oZ, ho, o0, aq, ar, S, hp, hq, hr, da, hs, ht, o1 int32
	var hu, hv, hw, hx, ad, hy, bh, o2, hz, o3, db, hA, as, T, dc, hB int32
	var at, bi, bj, o4, hC, hD, o5, hE, bk, hF, hG, dd, hH, hI, hJ, hK int32
	var de, hL, hM, hN, o6, hO, df, hP, bl, bm, o7, hQ, hR, o8, hS, bn int32
	var hT, hU, dg, hV, hW, hX, hY, dh, hZ, o9, pa, di, h0, pb, h1, h2 int32
	var pc, h3, ae, L, dj, pd, pe, h4, pf, dk, h5, pg, h6, ph, bo, pi int32
	var bp, h7, h8, h9, dl, pj, ia, ib, pk, ic, dm, pl, pm, id, dn, bq int32
	var pn, br, ie, ig, ih, do, po, ii, ij, pp, ik, dp, pq, pr, dq, il int32
	var ps, im, pt, pu, bs, pv, bt, in, io, ip, dr, pw, iq, ir, px, is int32
	var ds, py, pz, pA, pB, pC, bu, pD, bv, it, iu, iv, dt, pE, iw, ix int32
	var pF, iy, du, pG, iz, pH, bw, pI, bx, iA, iB, iC, dv, pJ, iD, iE int32
	var pK, iF, dw, pL, pM, pN, pO, pP, pQ, by, pR, bz, iG, iH, iI, dx int32
	var pS, iJ, iK, pT, iL, dy, pU, pV, iM, dz, iN, iO, bA, pW, bB, iP int32
	var iQ, iR, dA, pX, iS, iT, pY, iU, dB, pZ, iV, p0, dC, dD, iW, iX int32
	var bC, iY, iZ, bD, i0, i1, i2, i3, dE, dF, p1, i4, p2, dG, au, bE int32
	var p3, i5, i6, p4, i7, bF, i8, i9, dH, ja, jb, jc, jd, dI, je, jf int32
	var p5, jg, dJ, jh, bG, p6, ji, jj, p7, jk, bH, jl, jm, dK, jn, jo int32
	var jp, jq, dL, jr, p8, p9, qa, dM, dN, js, jt, ju, qb, bI, jv, jw int32
	var bJ, jx, av, dO, qc, qd, qe, dP, dQ, aw, bK, qf, jy, jz, qg, jA int32
	var bL, jB, jC, dR, jD, jE, jF, jG, dS, jH, jI, qh, jJ, dT, jK, bM int32
	var qi, jL, jM, qj, jN, bN, jO, jP, dU, jQ, jR, jS, jT, dV, jU, qk int32
	var jV, ql, jW, jX, bO, z, i, j, dW, jY, jZ, dX, qm, qn, j0, bP int32
	var qo, qp, j1, qq, qr, qs, j2, j3, qt, qu, qv, qw, qx, qy, qz, qA int32
	var j4, j5, dY, af, qB, dZ, d0, qC, d1, j6, F, j7, j8, j9, U, d2 int32
	var ka, qD, qE, ax, d3, qF, ay, qG, qH, qI, az, qJ, qK, qL, qM, kb int32
	var kc, qN, kd, ke, bQ, qO, kf, kg, d4, ag, qP, d5, d6, qQ, d7, kh int32
	var G, ki, kj, kk, V, d8, kl, qR, qS, aA, d9, qT, aB, qU, qV, qW int32
	var aC, qX, qY, qZ, q0, km, kn, q1, ko, kp, bR, q2, q3, bS, q4, bT int32
	var kq, kr, ks, ea, q5, kt, ku, q6, kv, eb, q7, kw, aD, q8, bU, q9 int32
	var bV, kx, ky, kz, ec, ra, kA, kB, rb, kC, ed, rc, ee, bW, kD, W int32
	var kE, bX, rd, re, ef, rf, rg, kF, rh, ri, kG, rj, rk, kH, eg, kI int32
	var kJ, eh, ei, kK, rl, rm, kL, kM, ej, e, rn, ro, bY, rp, bZ, kN int32
	var kO, kP, ek, rq, kQ, kR, rr, kS, el, rs, em, b0, en, rt, ru, rv int32
	var rw, rx, ry, eo, rz, rA, kT, kU, b1, rB, kV, kW, rC, kX, kY, kZ int32
	var rD, k0, ep, k1, b2, rE, rF, k2, k3, k4, rG, k5, rH, k6, rI, rJ int32
	var rK, rL, k7, k8, k9, rM, la, rN, rO, rP, rQ, rR, lb, lc, rS, ld int32
	var le, rT, lf, rU, rV, rW, rX, lg, lh, rY, rZ, r0, A, r1, r2, r3 int32
	var r4, r5, r6, r7, r8, q, r9, sa, sb, sc, N, H, I, J, sd, eq int32
	var er, b3, b4, b5, b6, b7, se, li, lj, lk, sf, ll, sg, sh, si, sj int32
	var sk, es, sl, sm, sn, so, lm, sp, sq, sr, et, eu, ss, ev, X, r int32
	var B, ew, b8, ah, ex, st, su, sv, u, ey, ln, sw, lo, sx, lp, ez int32
	var aE, eA, sy, sz, sA, eB, sB, lq, sC, sD, sE, lr, ls, lt, sF, eC int32
	var lu, eD, lv, lw, lx, sG, eE, eF, ly, sH, sI, lz, sJ, sK, sL, eG int32
	var sM, sN, sO, sP, lA, lB, lC, sQ, eH, lD, eI, lE, lF, lG, sR, eJ int32
	var lH, sS, sT, lI, lJ, lK, aF, eK, sU, sV, sW, eL, sX, lL, sY, lM int32
	var sZ, s0, s1, lN, s2, s3, v, w, s, s4, s5, s6, s7, eM, eN, eO int32
	var O int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = m6, m9, nc, nE, nG, nI, og, om, ou, oz, oE, qm, qo, rE, r4, r9
	_, _, _, _ = sb, sN, s4, s6
	aG = 0
	lO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if lO <= aG {
		goto au
	}
av:
	m.StepsLeft = b
	return
au:
	lP = m.G0
	d = lP - 208
	m.G0 = d
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = -1
	o = l0 + 4
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lQ != 0 {
		goto E
	}
aw:
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < l5 {
		eM = l3
		eN = l0
		eO = d
		goto F
	}
	K = l0 + 28
	m.StepsLeft = b - 1
	Fn15748(m, K)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if eY != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	C = l0 + 140
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if ma != 0 {
		goto G
	}
az:
	mk = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	m.StepsLeft = b - 1
	Fn15732(m, mk)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Y = Fn15493(m, 16)
	a = m.M
	b = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if Y == 0 {
		goto aA
	}
	cc = l0 + 164
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = C
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(Y))) = 43799160
	mn = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+376)) = uint16(mn)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = Y
	e8 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(e8)
	e9 = 11519572
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = e9
	mo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fa = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = cd
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(e8)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e9
	fb = 1
	if fa < cd {
		goto aB
	}
	k = fa >> 5
aC:
	if k <= 0 {
		b6 = fb
		b7 = aG
		goto H
	}
	mp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < mp {
		b6 = fb
		b7 = aG
		goto H
	}
	aK = l0 + 104
	aL = l0 + 72
	ce = l1 + 6
	c = 0
	P = 1
	Z = aG
	p = -1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cf < 0 {
		goto aE
	}
	fc = cf >> 5
aF:
	if uint32(c) < uint32(fc) {
		goto aG
	}
	fe = 65535
aH:
	aM = c + 1
	Q = fe & 65535
	cg = 0
	if Q < cg {
		ch = cg
		goto I
	}
	if uint32(Q) <= 255 {
		goto aI
	}
	if 27 < uint32(Q-8206) {
		ch = cg
		goto I
	}
	ch = base.B2i32(uint32(Q-8232) < 4294967272)
I:
	ff = ch
aJ:
	if ff != 0 {
		goto aK
	}
	if Q == 59 {
		goto aL
	}
	if Q == 35 {
		goto aM
	}
	aj = Z + 1
	if k < c+3 {
		goto J
	}
	aa = 2
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fz&1 != 0 {
		al = 255
		goto m
	}
	mz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cp = base.I32_extend16_s(fz)
	if cp < 0 {
		goto aN
	}
	aQ = cp >> 5
aO:
	if c < aQ {
		goto aP
	}
	fA = aQ
aQ:
	fB = 0
	if fB <= c {
		goto aR
	}
	cq = fB
aS:
	fC = aQ - cq
	if aa < fC {
		goto aT
	}
	ak = fC
aU:
	mA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fD = 43799238
	mB = base.B2i32(ak < aa)
	cr = base.B2i32(aa < ak) - mB
	if ak < aa {
		goto aV
	}
	cs = aa
aW:
	if cs <= 0 {
		al = cr
		goto m
	}
	if cp&2 != 0 {
		goto aX
	}
	fE = mA
aY:
	fF = cq<<1 + fE
	if fF == fD {
		al = cr
		goto m
	}
	ct = fF
	fG = cs + 1
	cu = fD
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if fH == fI {
		goto a0
	}
	al = int32(uint32(fH-fI)>>15) | 1
m:
	if base.I32_extend8_s(al) != 0 {
		goto J
	}
	am = c + 2
	mC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cv < 0 {
		goto a1
	}
	fM = cv >> 5
a2:
	if uint32(am) < uint32(fM) {
		goto a3
	}
	ab = 65535
a4:
	cw = 0
	if ab < cw {
		cx = cw
		goto K
	}
	if uint32(ab) <= 255 {
		goto a5
	}
	if 27 < uint32(ab-8206) {
		cx = cw
		goto K
	}
	cx = base.B2i32(uint32(ab-8232) < 4294967272)
K:
	fO = cx
a6:
	if base.B2i32(fO == 0)|base.B2i32(k <= am) != 0 {
		l = am
		goto L
	}
	cy = c<<1 + 6
	fP = am
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = fP + 1
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cz < 0 {
		goto a8
	}
	fQ = cz >> 5
a9:
	if uint32(an) < uint32(fQ) {
		goto ba
	}
	ac = 65535
bb:
	cA = 0
	if ac < cA {
		cB = cA
		goto M
	}
	if uint32(ac) <= 255 {
		goto bc
	}
	if 27 < uint32(ac-8206) {
		cB = cA
		goto M
	}
	cB = base.B2i32(uint32(ac-8232) < 4294967272)
M:
	fS = cB
bd:
	if fS == 0 {
		l = an
		goto L
	}
	if an < k {
		cy = cy + 2
		fP = an
		goto a7
	}
	l = an
L:
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = l
	if P&255 != 0 {
		goto N
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if cC == 0 {
		goto N
	}
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if mK == 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn15756(m, o, cC, 0, l4)
	a = m.M
	b = m.StepsLeft
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
bf:
	mN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if mN <= 0 {
		goto O
	}
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if fT == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	mO = Fn19761(m, fT)
	a = m.M
	b = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, mO)
	a = m.M
	b = m.StepsLeft
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
N:
	aR = d + 144
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	D = Fn19730(m, l1, aR, mR, l4)
	a = m.M
	b = m.StepsLeft
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	mT = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if mT == l {
		goto P
	}
	fU = 0
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	cD = base.I32_extend16_s(fV)
	if fV&17 != 0 {
		aS = fU
		goto Q
	}
	if cD&2 != 0 {
		aS = l1 + 6
		goto Q
	}
	mU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = mU
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(aR)))
	mV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cD < 0 {
		goto bg
	}
	fW = cD >> 5
bh:
	m.StepsLeft = b - 1
	mW = Fn15660(m, aS+aT<<1, fW-aT)
	a = m.M
	b = m.StepsLeft
	fX = mW - aS
	aU = fX >> 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aU
	mX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cE < 0 {
		goto bi
	}
	cF = cE >> 5
bj:
	if cF != aU {
		goto bk
	}
	f0 = fU
	f1 = aT
bl:
	*(*int32)(unsafe.Add(a, uint32(aR))) = f1
	if f0 == 0 {
		goto P
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if m1 == 0 {
		goto bm
	}
	m8 = 59
	*(*uint16)(unsafe.Add(a, uint32(d)+140)) = uint16(m8)
	f5 = d + 12
	cH = 0
	m.StepsLeft = b - 1
	m9 = Fn15604(m, f5, cH, cH, d+140, cH, 1)
	a = m.M
	b = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	aV = 0
	cI = D + 4
	nb = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	f6 = int32(*(*int16)(unsafe.Add(a, uint32(cI)+4)))
	if f6 < aV {
		goto bn
	}
	f7 = f6 >> 5
bo:
	m.StepsLeft = b - 1
	nc = Fn15643(m, f5, aV, aV, cI, aV, f7)
	a = m.M
	b = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	cR = p
R:
	m.StepsLeft = b - 1
	nE = Fn15607(m, D+132)
	a = m.M
	b = m.StepsLeft
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nG = Fn15607(m, D+68)
	a = m.M
	b = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	nI = Fn15607(m, D+4)
	a = m.M
	b = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, D)
	a = m.M
	b = m.StepsLeft
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	gu = cR
bp:
	nL = *(*int32)(unsafe.Add(a, uint32(d)+144))
	N = nL
	H = 1
	I = aj
	J = gu
e:
	if k <= N {
		eq = H
		er = I
		b3 = J
		goto S
	}
	sd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if sd <= 0 {
		c = N
		P = H
		Z = I
		p = J
		goto aD
	}
	eq = H
	er = I
	b3 = J
S:
	b4 = base.B2i32(b3 != 1)
	b5 = base.B2i32(er == b3)
	if eq&255 == 0 {
		goto bq
	}
	b6 = b4
	b7 = b5
H:
	se = *(*int32)(unsafe.Add(a, uint32(d)+20))
	li = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if li < 0 {
		goto br
	}
	lj = li >> 5
bs:
	if lj <= 0 {
		et = b6
		eu = b7
		goto n
	}
	m.StepsLeft = b - 1
	lk = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	if lk == 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	ll = Fn15601(m, lk, d+12)
	a = m.M
	b = m.StepsLeft
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if sh == 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn15756(m, K, ll, 0, l4)
	a = m.M
	b = m.StepsLeft
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
bv:
	sk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if sk <= 0 {
		ev = b6
		X = l3
		r = l0
		B = d
		ew = b7
		goto o
	}
	v = l3
	w = l0
	s = d
c:
	m.StepsLeft = b - 1
	s4 = Fn15607(m, s+12)
	a = m.M
	b = m.StepsLeft
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	s6 = Fn15607(m, s+76)
	a = m.M
	b = m.StepsLeft
	s7 = m.ExcPending
	if s7 != 0 {
		goto a
	}
	eM = v
	eN = w
	eO = s
F:
	m.G0 = eO + 208
	base.MemoryCopy(m, eM, eN - -64, int32(72))
	goto av
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 0
	eP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aH < eP {
		goto bw
	}
	ca = aH
bx:
	if ca != 0 {
		goto by
	}
bz:
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if lZ != 0 {
		goto E
	}
	goto aw
bw:
	lR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	eQ = eP - 1
	if eQ != 0 {
		goto bA
	}
	eX = eQ
bB:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = eX
	ca = lS
	goto bx
bA:
	b9 = aH
	eR = aH
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eS = lT + b9
	eT = 4
	lU = *(*int32)(unsafe.Add(a, uint32(eS+eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = lU
	eU = 1
	eV = eR + eU
	lV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eW = lV - eU
	if eV < eW {
		b9 = b9 + eT
		eR = eV
		goto bC
	}
	eX = eW
	goto bB
by:
	m.StepsLeft = b - 1
	lW = Fn19761(m, ca)
	a = m.M
	b = m.StepsLeft
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, lW)
	a = m.M
	b = m.StepsLeft
	lY = m.ExcPending
	if lY == 0 {
		goto bz
	}
a:
	m.StepsLeft = b
	return
ax:
	m.StepsLeft = b - 1
	l7 = Fn16079(m, eY)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, l7)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto ay
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if aI < eZ {
		goto bD
	}
	aJ = aI
bE:
	if aJ != 0 {
		goto bF
	}
bG:
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if mj != 0 {
		goto G
	}
	goto az
bD:
	mb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	e0 = eZ - 1
	if e0 != 0 {
		goto bH
	}
	e7 = e0
bI:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = e7
	aJ = mc
	goto bE
bH:
	cb = aI
	e1 = aI
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	md = *(*int32)(unsafe.Add(a, uint32(C)+12))
	e2 = md + cb
	e3 = 4
	me = *(*int32)(unsafe.Add(a, uint32(e2+e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = me
	e4 = 1
	e5 = e1 + e4
	mf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e6 = mf - e4
	if e5 < e6 {
		cb = cb + e3
		e1 = e5
		goto bJ
	}
	e7 = e6
	goto bI
bF:
	mg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+4))
	m.StepsLeft = b - 1
	m.T0[mh].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	goto bG
aA:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	eM = l3
	eN = l0
	eO = d
	goto F
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < b8 {
		goto bK
	}
bL:
	m.StepsLeft = b - 1
	Fn15748(m, C)
	a = m.M
	b = m.StepsLeft
	sS = m.ExcPending
	if sS != 0 {
		goto a
	}
	sT = *(*int32)(unsafe.Add(a, uint32(r)+52))
	if sT == 0 {
		goto T
	}
	lI = *(*int32)(unsafe.Add(a, uint32(r)+60))
	lJ = 0
	lK = 1
	if base.B2i32(base.B2i32(lI == lJ)&ev == lJ)&((base.B2i32(lI != lK)|ew)&lK) != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65558
T:
	if 0 < b8 {
		goto bM
	}
U:
	sY = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if sY != 1 {
		v = X
		w = r
		s = B
		goto c
	}
	lM = 0
	sZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if sZ <= lM {
		lN = lM
		goto bN
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s1 = *(*int32)(unsafe.Add(a, uint32(s0+0)))
	lN = s1
bN:
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(lN)+4)))
	if 31 < uint32(s2) {
		v = X
		w = r
		s = B
		goto c
	}
	m.StepsLeft = b - 1
	Fn15758(m, K, 0)
	a = m.M
	b = m.StepsLeft
	s3 = m.ExcPending
	if s3 != 0 {
		goto a
	}
	v = X
	w = r
	s = B
	goto c
n:
	ss = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ss {
		v = l3
		w = l0
		s = d
		goto c
	}
	ev = et
	X = l3
	r = l0
	B = d
	ew = eu
	goto o
bq:
	es = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if es == 0 {
		et = b4
		eu = b5
		goto n
	}
	sl = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if sl == 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn15756(m, o, es, 0, l4)
	a = m.M
	b = m.StepsLeft
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
bP:
	so = *(*int32)(unsafe.Add(a, uint32(l4)))
	if so <= 0 {
		ev = b4
		X = l3
		r = l0
		B = d
		ew = b5
		goto o
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if lm != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	et = b4
	eu = b5
	goto n
aB:
	k = mo
	goto aC
aE:
	fc = mq
	goto aF
aG:
	mr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cf&2 != 0 {
		goto bS
	}
	fd = mr
bT:
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+fd))))
	fe = ms
	goto aH
bS:
	fd = ce
	goto bT
aI:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[8]))))
	ff = int32(uint32(mt)>>2) & 1
	goto aJ
aK:
	N = aM
	H = P
	I = Z
	J = p
	goto e
aL:
	N = aM
	H = P
	I = Z
	J = p
	goto e
aM:
	ci = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	fg = ci >> 5
	fh = 10
	if c <= -2 {
		goto bU
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ci < 0 {
		goto bV
	}
	cj = fg
bW:
	if aM < cj {
		goto bX
	}
	fj = cj
bY:
	fk = fi
	ai = fj
bZ:
	if ci < 0 {
		goto b0
	}
	fl = fg
b1:
	ck = fl - ai
	mv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if fm&2 != 0 {
		goto b2
	}
	cl = mv
b3:
	mw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fn = base.I32_extend16_s(fm)
	if fn < 0 {
		goto b4
	}
	aN = fn >> 5
b5:
	if ai < aN {
		goto b6
	}
	fo = aN
b7:
	fp = 0
	if fp <= ai {
		goto b8
	}
	cm = fp
b9:
	fq = 0
	mx = m.G0
	cn = mx - 16
	m.G0 = cn
	*(*uint16)(unsafe.Add(a, uint32(cn)+14)) = uint16(fh)
	fr = aN - cm
	if ck < fr {
		goto ca
	}
	fs = fr
cb:
	ft = 0
	if ft <= ck {
		goto cc
	}
	co = ft
cd:
	if co <= 0 {
		aP = fq
		goto V
	}
	aO = cl + cm<<1
	fu = co << 1
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	my = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if fh == my {
		goto cf
	}
	fv = 2
	fw = fu - fv
	if fw != 0 {
		aO = aO + fv
		fu = fw
		goto ce
	}
	aP = fq
V:
	m.G0 = cn + 16
	if aP != 0 {
		goto cg
	}
	fx = -1
ch:
	fy = fx + 1
	if fy != 0 {
		N = fy
		H = P
		I = Z
		J = p
		goto e
	}
	eq = P
	er = Z
	b3 = p
	goto S
bU:
	mu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fk = mu
	ai = 0
	goto bZ
bV:
	cj = fi
	goto bW
bX:
	fj = aM
	goto bY
b0:
	fl = fk
	goto b1
b2:
	cl = l1 + 6
	goto b3
b4:
	aN = mw
	goto b5
b6:
	fo = ai
	goto b7
b8:
	cm = fo
	goto b9
ca:
	fs = ck
	goto cb
cc:
	co = fs
	goto cd
cf:
	aP = aO
	goto V
cg:
	fx = (aP - cl) >> 1
	goto ch
J:
	if P&255 == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	gv = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if gv == 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	gw = Fn15601(m, gv, d+12)
	a = m.M
	b = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if nO == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn15756(m, K, gw, 0, l4)
	a = m.M
	b = m.StepsLeft
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
ck:
	nR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < nR {
		v = l3
		w = l0
		s = d
		goto c
	}
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if gx&1 != 0 {
		goto cl
	}
	gy = gx & 30
cm:
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(gy)
	m.StepsLeft = b - 1
	n = Fn15493(m, 1116)
	a = m.M
	b = m.StepsLeft
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	if n == 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 43798428
	gz = n + 8
	base.MemoryFill(m, gz, int32(0), int32(1040))
	m.StepsLeft = b - 1
	gA = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if gA == 0 {
		goto co
	}
	m.StepsLeft = b - 1
	cS = Fn15746(m, gA, 12828, 0, l4)
	a = m.M
	b = m.StepsLeft
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	nW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if nW <= 0 {
		goto cp
	}
	nX = *(*int32)(unsafe.Add(a, uint32(cS)))
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+4))
	m.StepsLeft = b - 1
	m.T0[nY].(func(*base.Module, int32))(m, cS)
	a = m.M
	b = m.StepsLeft
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
p:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(n)+1048)) = gB
	n0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n0 <= gB {
		goto cq
	}
cr:
	n3 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+1108)) = uint8(n3)
	*(*int32)(unsafe.Add(a, uint32(n)+1104)) = 0
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = n
	n7 = 61440
	*(*uint16)(unsafe.Add(a, uint32(n)+1110)) = uint16(n7)
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(n8)+4)) = n
	n9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n9 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = -117379072
W:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 43799242
	x = d + 144
	oa = 8
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(oa)
	*(*int32)(unsafe.Add(a, uint32(x))) = 11519572
	cU = *(*int32)(unsafe.Add(a, uint32(d+140)))
	if cU == 0 {
		goto ct
	}
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(cU+8))))
	if oc != 0 {
		goto cu
	}
	oe = 136
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cU
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(oe)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 5
X:
	m.StepsLeft = b - 1
	of = Fn17128(m, l1, c, k, x, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	og = Fn15607(m, x)
	a = m.M
	b = m.StepsLeft
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = oi
	if 0 <= of {
		goto cv
	}
	oN = m.G0
	f = oN - 224
	m.G0 = f
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+224)))
	if hf&1 != 0 {
		goto cw
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	c7 = base.I32_extend16_s(hf)
	if c7 < 0 {
		goto cx
	}
	hh = c7 >> 5
cy:
	if hh == 0 {
		goto Y
	}
	oR = c7 & 30
	*(*uint16)(unsafe.Add(a, uint32(l0)+224)) = uint16(oR)
Y:
	E = l0 + 284
	m.StepsLeft = b - 1
	Fn15748(m, E)
	a = m.M
	b = m.StepsLeft
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+220)) = l0
	hi = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+132)) = uint16(hi)
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = 11519572
	*(*int64)(unsafe.Add(a, uint32(f)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = -1
	oT = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+212)) = uint16(oT)
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = hj
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+316)))
	if hk&hj != 0 {
		goto cz
	}
	hl = hk & 30
cA:
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(hl)
	*(*int32)(unsafe.Add(a, uint32(f)+120)) = l0
	oU = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(oU)
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 11519572
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+100)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+92)) = -1
	oV = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+112)) = uint16(oV)
	*(*int32)(unsafe.Add(a, uint32(f)+116)) = 1
	m.StepsLeft = b - 1
	t = Fn19830(m, f+124, l1, c, k, l4)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	bg = f + 28
	c8 = f + 128
	oX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < oX {
		q = c
		goto b
	}
	if t != k {
		goto cB
	}
cC:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dc
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	hB = c - 15
	if dc < hB {
		goto cD
	}
	at = dc
cE:
	bi = c - at
	bj = l0 + 72
	o4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if hC&2 != 0 {
		goto cF
	}
	hD = o4
cG:
	o5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hE = base.I32_extend16_s(hC)
	if hE < 0 {
		goto cH
	}
	bk = hE >> 5
cI:
	if at < bk {
		goto cJ
	}
	hF = bk
cK:
	hG = 0
	if hG <= at {
		goto cL
	}
	dd = hG
cM:
	hH = hD + dd<<1
	if bj == hH {
		goto q
	}
	hI = bk - dd
	if bi < hI {
		goto cN
	}
	hJ = hI
cO:
	hK = 0
	if hK <= bi {
		goto cP
	}
	de = hK
cQ:
	if de <= 0 {
		goto q
	}
	hL = de << 1
	if hL == 0 {
		goto q
	}
	base.MemoryCopy(m, bj, hH, hL)
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bj
	hM = 0
	*(*uint16)(unsafe.Add(a, uint32(bj+bi<<1))) = uint16(hM)
	hN = c + 15
	o6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hO = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if hO < hM {
		goto cR
	}
	df = hO >> 5
cS:
	if hN < df {
		goto cT
	}
	hP = df
cU:
	bl = hP - c
	bm = l0 + 104
	o7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if hQ&2 != 0 {
		goto cV
	}
	hR = o7
cW:
	o8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hS = base.I32_extend16_s(hQ)
	if hS < 0 {
		goto cX
	}
	bn = hS >> 5
cY:
	if c < bn {
		goto cZ
	}
	hT = bn
c0:
	hU = 0
	if hU <= c {
		goto c1
	}
	dg = hU
c2:
	hV = hR + dg<<1
	if bm == hV {
		goto r
	}
	hW = bn - dg
	if bl < hW {
		goto c3
	}
	hX = hW
c4:
	hY = 0
	if hY <= bl {
		goto c5
	}
	dh = hY
c6:
	if dh <= 0 {
		goto r
	}
	hZ = dh << 1
	if hZ == 0 {
		goto r
	}
	base.MemoryCopy(m, bm, hV, hZ)
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65547
	o9 = 0
	*(*uint16)(unsafe.Add(a, uint32(bm+bl<<1))) = uint16(o9)
	q = c
b:
	m.StepsLeft = b - 1
	r9 = Fn15607(m, bg)
	a = m.M
	b = m.StepsLeft
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	sb = Fn15607(m, c8)
	a = m.M
	b = m.StepsLeft
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	m.G0 = f + 224
	N = q
	H = 0
	I = aj
	J = p
	goto e
aN:
	aQ = mz
	goto aO
aP:
	fA = c
	goto aQ
aR:
	cq = fA
	goto aS
aT:
	ak = aa
	goto aU
aV:
	cs = ak
	goto aW
aX:
	fE = l1 + 6
	goto aY
a0:
	fJ = 2
	fK = 1
	fL = fG - fK
	if fK < fL {
		ct = ct + fJ
		fG = fL
		cu = cu + fJ
		goto aZ
	}
	al = cr
	goto m
a1:
	fM = mC
	goto a2
a3:
	mD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cv&2 != 0 {
		goto c7
	}
	fN = mD
c8:
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1+fN))))
	ab = mE
	goto a4
c7:
	fN = ce
	goto c8
a5:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[8]))))
	fO = int32(uint32(mF)>>2) & 1
	goto a6
a8:
	fQ = mG
	goto a9
ba:
	mH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cz&2 != 0 {
		goto c9
	}
	fR = mH
da:
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(fR+cy))))
	ac = mI
	goto bb
c9:
	fR = ce
	goto da
bc:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[8]))))
	fS = int32(uint32(mJ)>>2) & 1
	goto bd
be:
	m.StepsLeft = b - 1
	Fn15752(m, o, cC, l4)
	a = m.M
	b = m.StepsLeft
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	goto bf
P:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = -1
	aW = d + 144
	ne = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	m.StepsLeft = b - 1
	aX = Fn19734(m, l1, aW, ne, d+140, 0)
	a = m.M
	b = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if aX != 0 {
		goto db
	}
	a3 = 0
	nA = m.G0
	a4 = nA - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l
	gn = 15
	m.StepsLeft = b - 1
	gp = Fn15566(m, l-gn, a3)
	a = m.M
	b = m.StepsLeft
	gq = l - gp
	cP = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, gp, gq, cP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cP
	*(*uint16)(unsafe.Add(a, uint32(cP+gq<<1))) = uint16(a3)
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gr = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gr < a3 {
		goto dc
	}
	gs = gr >> 5
dd:
	m.StepsLeft = b - 1
	nC = Fn15567(m, l+gn, gs)
	a = m.M
	b = m.StepsLeft
	gt = nC - l
	cQ = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l, gt, cQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65569
	nD = 0
	*(*uint16)(unsafe.Add(a, uint32(cQ+gt<<1))) = uint16(nD)
	m.G0 = a4 + 16
	ao = p
s:
	if D == 0 {
		gu = ao
		goto bp
	}
	cR = ao
	goto R
bg:
	fW = mV
	goto bh
bi:
	cF = mX
	goto bj
bk:
	if uint32(aU) < uint32(cF) {
		goto de
	}
	cG = 65535
df:
	m0 = base.B2i32(cG == 59)
	if cG == 59 {
		goto dg
	}
	fZ = aT
dh:
	f0 = m0
	f1 = fZ
	goto bl
de:
	mY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cE&2 != 0 {
		goto di
	}
	fY = mY
dj:
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(fY+fX))))
	cG = mZ
	goto df
di:
	fY = l1 + 6
	goto dj
dg:
	fZ = aU + 1
	goto dh
bm:
	f2 = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	f3 = int32(*(*int16)(unsafe.Add(a, uint32(D)+8)))
	if f3 < f2 {
		goto dk
	}
	f4 = f3 >> 5
dl:
	m.StepsLeft = b - 1
	m3 = Fn15645(m, d+12, D+4, f2, f4)
	a = m.M
	b = m.StepsLeft
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	m5 = 59
	*(*uint16)(unsafe.Add(a, uint32(d)+140)) = uint16(m5)
	m.StepsLeft = b - 1
	m6 = Fn15588(m, m3, d+140, 0, 1)
	a = m.M
	b = m.StepsLeft
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	cR = p
	goto R
dk:
	f4 = m2
	goto dl
bn:
	f7 = nb
	goto bo
db:
	f8 = 0
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	cJ = base.I32_extend16_s(f9)
	if f9&17 != 0 {
		aY = f8
		goto Z
	}
	if cJ&2 != 0 {
		aY = l1 + 6
		goto Z
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = ng
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	nh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cJ < 0 {
		goto dm
	}
	ga = cJ >> 5
dn:
	m.StepsLeft = b - 1
	ni = Fn15660(m, aY+aZ<<1, ga-aZ)
	a = m.M
	b = m.StepsLeft
	gb = ni - aY
	a0 = gb >> 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = a0
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cK < 0 {
		goto do
	}
	cL = cK >> 5
dp:
	if cL != a0 {
		goto dq
	}
	ge = f8
	gf = aZ
dr:
	*(*int32)(unsafe.Add(a, uint32(aW))) = gf
	if ge == 0 {
		goto aa
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	gg = 0
	no = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if base.B2i32(nn == gg) == base.B2i32(no != gg) {
		goto aa
	}
	np = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if np != 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aX
	ao = aj
	goto s
aa:
	m.StepsLeft = b - 1
	nx = Fn16079(m, aX)
	a = m.M
	b = m.StepsLeft
	ny = m.ExcPending
	if ny != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, nx)
	a = m.M
	b = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	ao = p
	goto s
dm:
	ga = nh
	goto dn
do:
	cL = nj
	goto dp
dq:
	if uint32(a0) < uint32(cL) {
		goto dt
	}
	cM = 65535
du:
	nm = base.B2i32(cM == 59)
	if cM == 59 {
		goto dv
	}
	gd = aZ
dw:
	ge = nm
	gf = gd
	goto dr
dt:
	nk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cK&2 != 0 {
		goto dx
	}
	gc = nk
dy:
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(gc+gb))))
	cM = nl
	goto du
dx:
	gc = l1 + 6
	goto dy
dv:
	gd = a0 + 1
	goto dw
ds:
	a1 = 0
	nq = m.G0
	a2 = nq - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l
	gh = 15
	m.StepsLeft = b - 1
	gi = Fn15566(m, l-gh, a1)
	a = m.M
	b = m.StepsLeft
	gj = l - gi
	cN = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, gi, gj, cN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = cN
	*(*uint16)(unsafe.Add(a, uint32(cN+gj<<1))) = uint16(a1)
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gk = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if gk < a1 {
		goto dz
	}
	gl = gk >> 5
dA:
	m.StepsLeft = b - 1
	ns = Fn15567(m, l+gh, gl)
	a = m.M
	b = m.StepsLeft
	gm = ns - l
	cO = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, l, gm, cO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = cO
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65559
	nt = 0
	*(*uint16)(unsafe.Add(a, uint32(cO+gm<<1))) = uint16(nt)
	m.G0 = a2 + 16
	m.StepsLeft = b - 1
	nu = Fn16079(m, aX)
	a = m.M
	b = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, nu)
	a = m.M
	b = m.StepsLeft
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	ao = p
	goto s
dz:
	gl = nr
	goto dA
dc:
	gs = nB
	goto dd
ci:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	v = l3
	w = l0
	s = d
	goto c
cj:
	m.StepsLeft = b - 1
	Fn15753(m, K, gw, l4)
	a = m.M
	b = m.StepsLeft
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	goto ck
cl:
	gy = 2
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	v = l3
	w = l0
	s = d
	goto c
co:
	nU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < nU {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto p
cp:
	*(*int32)(unsafe.Add(a, uint32(gz))) = cS
	goto p
dB:
	*(*int32)(unsafe.Add(a, uint32(n)+1048)) = cT
	*(*int32)(unsafe.Add(a, uint32(cT)+16)) = 10034
	n4 = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+1108)) = uint8(n4)
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(n)+1104)) = gC
	n5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n5 <= gC {
		goto dC
	}
dD:
	goto cs
cq:
	cT = n + 1052
	m.StepsLeft = b - 1
	Fn15716(m, cT, 10156, 10035, 0, l4)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if n2 <= 0 {
		goto dB
	}
	goto cr
dC:
	n6 = *(*int32)(unsafe.Add(a, uint32(n)+1048))
	*(*int32)(unsafe.Add(a, uint32(n6)+20)) = 10034
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(n)+1112)) = gD
	*(*int32)(unsafe.Add(a, uint32(n)+1104)) = gD
	goto dD
ct:
	ob = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(ob)
	goto X
cu:
	od = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(od)
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
	goto X
cv:
	cV = 0
	oj = m.G0
	h = oj - 112
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 43799264
	a5 = c + 4
	y = h + 40
	ok = 8
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(ok)
	*(*int32)(unsafe.Add(a, uint32(y))) = 11519572
	cW = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if cW == cV {
		goto dE
	}
	m.StepsLeft = b - 1
	a6 = Fn15534(m, cW)
	a = m.M
	b = m.StepsLeft
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if a6 <= 1023 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a6
	gF = gE | -32
dG:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = cW
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(gF)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a6 + 1
dH:
	m.StepsLeft = b - 1
	a7 = Fn17128(m, l1, a5, k, y, h+104)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	om = Fn15607(m, y)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = oo
	if 0 <= a7 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 43799312
	g = h + 40
	os = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(os)
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	cY = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if cY == 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	a9 = Fn15534(m, cY)
	a = m.M
	b = m.StepsLeft
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if a9 <= 1023 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a9
	gH = gG | -32
dL:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cY
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(gH)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a9 + 1
dM:
	m.StepsLeft = b - 1
	gI = Fn17128(m, l1, a5, k, g, h+104)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ou = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ow
	if 0 <= gI {
		R = gI
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 43799360
	ox = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ox)
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	cZ = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if cZ == 0 {
		goto dN
	}
	m.StepsLeft = b - 1
	ba = Fn15534(m, cZ)
	a = m.M
	b = m.StepsLeft
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ba <= 1023 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ba
	gK = gJ | -32
dP:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cZ
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(gK)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ba + 1
dQ:
	m.StepsLeft = b - 1
	gL = Fn17128(m, l1, a5, k, g, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oz = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	oB = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = oB
	if 0 <= gL {
		R = gL
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 43799392
	oC = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(oC)
	*(*int32)(unsafe.Add(a, uint32(g))) = 11519572
	c0 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if c0 == 0 {
		goto dR
	}
	m.StepsLeft = b - 1
	bb = Fn15534(m, c0)
	a = m.M
	b = m.StepsLeft
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if bb <= 1023 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bb
	gN = gM | -32
dT:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c0
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(gN)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bb + 1
dU:
	m.StepsLeft = b - 1
	gO = Fn17128(m, l1, a5, k, g, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oE = Fn15607(m, g)
	a = m.M
	b = m.StepsLeft
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	oG = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = oG
	if gO < 0 {
		goto dV
	}
	gP = gO
dW:
	R = gP
j:
	m.G0 = h + 112
	if 0 <= R {
		goto dX
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	gQ = c - 15
	if c1 < gQ {
		goto dY
	}
	ap = c1
dZ:
	bc = c - ap
	oH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if gR&2 != 0 {
		goto d0
	}
	gS = oH
d1:
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gT = base.I32_extend16_s(gR)
	if gT < 0 {
		goto d2
	}
	bd = gT >> 5
d3:
	if ap < bd {
		goto d4
	}
	gU = bd
d5:
	gV = 0
	if gV <= ap {
		goto d6
	}
	c2 = gV
d7:
	gW = gS + c2<<1
	if aL == gW {
		goto t
	}
	gX = bd - c2
	if bc < gX {
		goto d8
	}
	gY = gX
d9:
	gZ = 0
	if gZ <= bc {
		goto ea
	}
	c3 = gZ
eb:
	if c3 <= 0 {
		goto t
	}
	g0 = c3 << 1
	if g0 == 0 {
		goto t
	}
	base.MemoryCopy(m, aL, gW, g0)
t:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aL
	g1 = 0
	*(*uint16)(unsafe.Add(a, uint32(aL+bc<<1))) = uint16(g1)
	g2 = c + 15
	oJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g3 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if g3 < g1 {
		goto ec
	}
	c4 = g3 >> 5
ed:
	if g2 < c4 {
		goto ee
	}
	g4 = c4
ef:
	be = g4 - c
	oK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g5&2 != 0 {
		goto eg
	}
	g6 = oK
eh:
	oL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g7 = base.I32_extend16_s(g5)
	if g7 < 0 {
		goto ei
	}
	bf = g7 >> 5
ej:
	if c < bf {
		goto ek
	}
	g8 = bf
el:
	g9 = 0
	if g9 <= c {
		goto em
	}
	c5 = g9
en:
	ha = g6 + c5<<1
	if aK == ha {
		goto u
	}
	hb = bf - c5
	if be < hb {
		goto eo
	}
	hc = hb
ep:
	hd = 0
	if hd <= be {
		goto eq
	}
	c6 = hd
er:
	if c6 <= 0 {
		goto u
	}
	he = c6 << 1
	if he == 0 {
		goto u
	}
	base.MemoryCopy(m, aK, ha, he)
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65562
	oM = 0
	*(*uint16)(unsafe.Add(a, uint32(aK+be<<1))) = uint16(oM)
	N = -1
	H = cV
	I = aj
	J = p
	goto e
dE:
	ol = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(ol)
	goto dH
dF:
	gF = gE&31 | a6<<5
	goto dG
dI:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if 65535 < cX {
		goto ab
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if a8 < 0 {
		goto ab
	}
	if a8 <= cX {
		goto es
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65562
	R = a7
	goto j
es:
	op = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*uint16)(unsafe.Add(a, uint32(op)+1110)) = uint16(a8)
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if oq != 0 {
		R = a7
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(a8)
	or = cX + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+310)) = uint16(or)
	R = a7
	goto j
dJ:
	ot = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(ot)
	goto dM
dK:
	gH = gG&31 | a9<<5
	goto dL
dN:
	oy = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(oy)
	goto dQ
dO:
	gK = gJ&31 | ba<<5
	goto dP
dR:
	oD = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(oD)
	goto dU
dS:
	gN = gM&31 | bb<<5
	goto dT
dV:
	gP = -1
	goto dW
dX:
	N = R
	H = cV
	I = aj
	J = p
	goto e
dY:
	ap = gQ
	goto dZ
d0:
	gS = l1 + 6
	goto d1
d2:
	bd = oI
	goto d3
d4:
	gU = ap
	goto d5
d6:
	c2 = gU
	goto d7
d8:
	gY = bc
	goto d9
ea:
	c3 = gY
	goto eb
ec:
	c4 = oJ
	goto ed
ee:
	g4 = g2
	goto ef
eg:
	g6 = l1 + 6
	goto eh
ei:
	bf = oL
	goto ej
ek:
	g8 = c
	goto el
em:
	c5 = g8
	goto en
eo:
	hc = be
	goto ep
eq:
	c6 = hc
	goto er
cw:
	hg = l0 + 220
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+4)))
	if oO&1 != 0 {
		goto et
	}
eu:
	goto Y
et:
	oP = 2
	*(*uint16)(unsafe.Add(a, uint32(hg)+4)) = uint16(oP)
	goto eu
cx:
	hh = oQ
	goto cy
cz:
	hl = hi
	goto cA
ev:
	if base.B2i32(aq&65535 != 60)|base.B2i32(k <= t) == 0 {
		goto ew
	}
	switch aq&65535 - 8592 {
	case 0:
		goto ex
	default:
		ae = t
		L = aq
	case 2:
		goto ey
	case 4:
		goto ez
	}
k:
	m.StepsLeft = b - 1
	dj = Fn19830(m, f+24, l1, ae, k, l4)
	a = m.M
	b = m.StepsLeft
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	pe = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < pe {
		q = c
		goto b
	}
	if k <= dj {
		goto ac
	}
	h4 = dj - 1
	pf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dk = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if dk < 0 {
		goto eA
	}
	h5 = dk >> 5
eB:
	if uint32(h4) < uint32(h5) {
		goto eC
	}
eD:
	bo = 0
	pi = m.G0
	bp = pi - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	h7 = 15
	m.StepsLeft = b - 1
	h8 = Fn15566(m, c-h7, bo)
	a = m.M
	b = m.StepsLeft
	h9 = c - h8
	dl = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, h8, h9, dl)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = dl
	*(*uint16)(unsafe.Add(a, uint32(dl+h9<<1))) = uint16(bo)
	pj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ia = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ia < bo {
		goto eE
	}
	ib = ia >> 5
eF:
	m.StepsLeft = b - 1
	pk = Fn15567(m, c+h7, ib)
	a = m.M
	b = m.StepsLeft
	ic = pk - c
	dm = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, c, ic, dm)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65555
	pl = 0
	*(*uint16)(unsafe.Add(a, uint32(dm+ic<<1))) = uint16(pl)
	m.G0 = bp + 16
	q = c
	goto b
cB:
	hm = t - 1
	oY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c9 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if c9 < 0 {
		goto eG
	}
	hn = c9 >> 5
eH:
	if uint32(hm) < uint32(hn) {
		goto eI
	}
	aq = 65535
eJ:
	ar = 43799418
	S = aq & 65535
	if S&63488 != 55296 {
		goto eK
	}
	ht = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	if ht == 0 {
		goto eL
	}
	o1 = 43799420
	if S == ht {
		goto eM
	}
	hv = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	if hv != 0 {
		hw = hv
		goto ad
	}
	T = 0
f:
	if T != 0 {
		goto ev
	}
	goto cC
eG:
	hn = oY
	goto eH
eI:
	oZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c9&2 != 0 {
		goto eN
	}
	ho = oZ
eO:
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(hm<<1+ho))))
	aq = o0
	goto eJ
eN:
	ho = l1 + 6
	goto eO
l:
	T = as
	goto f
eK:
	hp = int32(*(*uint16)(unsafe.Add(a, _consts[11])))
	if hp == S {
		as = ar
		goto l
	}
	hq = ar
	hr = hp
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hr == 0 {
		goto eQ
	}
	da = hq + 2
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	if hs != S {
		hq = da
		hr = hs
		goto eP
	}
	as = da
	goto l
eQ:
	T = 0
	goto f
eL:
	T = 0
	goto f
ad:
	hx = S & 56320
	ad = ar
	hy = hw
	bh = o1
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S != hy {
		goto ae
	}
	if base.B2i32(hx == 55296) == 0 {
		goto eS
	}
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(ad+4))))
	if hz&64512 == 56320 {
		db = hz
		goto af
	}
	as = ad + 2
	goto l
eM:
	if S&56320 != 55296 {
		as = ar
		goto l
	}
	hu = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	if hu&64512 != 56320 {
		as = ar
		goto l
	}
	hw = hu
	goto ad
eT:
	T = 0
	goto f
af:
	hA = 2
	if db != 0 {
		ad = ad + hA
		hy = db
		bh = bh + hA
		goto eR
	}
	goto eT
ae:
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(ad+4))))
	db = o3
	goto af
eS:
	if hx != 56320 {
		goto eU
	}
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if o2&64512 == 55296 {
		goto ae
	}
	T = bh
	goto f
eU:
	T = bh
	goto f
cD:
	at = hB
	goto cE
cF:
	hD = l1 + 6
	goto cG
cH:
	bk = o5
	goto cI
cJ:
	hF = at
	goto cK
cL:
	dd = hF
	goto cM
cN:
	hJ = bi
	goto cO
cP:
	de = hJ
	goto cQ
cR:
	df = o6
	goto cS
cT:
	hP = hN
	goto cU
cV:
	hR = l1 + 6
	goto cW
cX:
	bn = o8
	goto cY
cZ:
	hT = c
	goto c0
c1:
	dg = hT
	goto c2
c3:
	hX = bl
	goto c4
c5:
	dh = hX
	goto c6
ew:
	pa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	di = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if di < 0 {
		goto eV
	}
	h0 = di >> 5
eW:
	if uint32(h0) <= uint32(t) {
		goto eX
	}
	pb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if di&2 != 0 {
		goto eY
	}
	h1 = pb
eZ:
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1+h1))))
	pc = base.B2i32(h2 == 62)
	if h2 == 62 {
		goto e0
	}
	h3 = 60
e1:
	ae = pc + t
	L = h3
	goto k
eV:
	h0 = pa
	goto eW
eX:
	ae = t
	L = 60
	goto k
eY:
	h1 = l1 + 6
	goto eZ
e0:
	h3 = 126
	goto e1
ez:
	ae = t
	L = 126
	goto k
ex:
	ae = t
	L = 60
	goto k
ey:
	ae = t
	L = 62
	goto k
ac:
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	id = int32(*(*int16)(unsafe.Add(a, uint32(l0)+316)))
	if id < 0 {
		goto e2
	}
	dn = id >> 5
e3:
	if L&65535 == 61 {
		goto e4
	}
	if dn != 0 {
		goto e5
	}
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	dz = int32(*(*int16)(unsafe.Add(a, uint32(l0)+224)))
	iN = dz >> 5
	if dz < 0 {
		goto e6
	}
	iO = iN
e7:
	if pV < iO {
		goto e8
	}
	dC = iM
	dD = dz
	iW = iN
e9:
	if dD < 0 {
		goto fa
	}
	iX = iW
fb:
	if 0 < iX {
		goto fc
	}
fd:
	qb = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if 0 < qb {
		goto fe
	}
ff:
	jW = L & 65535
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if base.B2i32(jW != 126)&base.B2i32(base.B2i32(jX == 0) == base.B2i32(jW != 62)) != 0 {
		goto v
	}
	if jX != 1 {
		goto fg
	}
	bO = c8
	z = bg
	i = f + 124
	j = f + 24
fh:
	if L&65535 == 126 {
		goto fi
	}
fj:
	qq = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if qq < 0 {
		goto fk
	}
fl:
	qr = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if qr < 0 {
		goto fm
	}
fn:
	qt = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if 0 <= qt {
		goto d
	}
	qu = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if 0 <= qu {
		goto d
	}
	qv = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if 0 <= qv {
		goto d
	}
	qw = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if qw != 0 {
		goto fo
	}
fp:
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(i)+88)))
	if qy != 0 {
		goto d
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+89)))
	if qz != 0 {
		goto d
	}
	qA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	j4 = int32(*(*int16)(unsafe.Add(a, uint32(j)+8)))
	if j4 < 0 {
		goto fq
	}
	j5 = j4 >> 5
fr:
	if j5 <= 0 {
		bQ = 1
		goto w
	}
	dY = j + 4
	af = 0
fs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qB = *(*int32)(unsafe.Add(a, uint32(dY)+8))
	dZ = int32(*(*int16)(unsafe.Add(a, uint32(dY)+4)))
	if dZ < 0 {
		goto ft
	}
	d0 = dZ >> 5
fu:
	if uint32(d0) <= uint32(af) {
		U = 65535
		goto g
	}
	qC = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if dZ&2 != 0 {
		goto fv
	}
	d1 = qC
fw:
	j6 = d1 + af<<1
	F = int32(*(*uint16)(unsafe.Add(a, uint32(j6))))
	if F&63488 != 55296 {
		U = F
		goto g
	}
	if F&1024 == 0 {
		goto fx
	}
	if af <= 0 {
		U = F
		goto g
	}
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(j6-2))))
	if j9&64512 != 55296 {
		U = F
		goto g
	}
	U = F + j9<<10 - 56613888
g:
	d2 = U
fy:
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	qD = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	qE = int32(*(*uint16)(unsafe.Add(a, uint32(qD)+1110)))
	ax = d2 - qE
	if ax < 0 {
		goto ag
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ka)+8))
	qF = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if qF <= ax {
		goto ag
	}
	ay = 0
	if ax < ay {
		az = ay
		goto ah
	}
	qG = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	if qG <= ax {
		az = ay
		goto ah
	}
	qH = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	qI = *(*int32)(unsafe.Add(a, uint32(qH+ax<<2)))
	az = qI
ah:
	if az == 0 {
		bQ = ay
		goto w
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(az)))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+16))
	m.StepsLeft = b - 1
	qL = m.T0[qK].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	b = m.StepsLeft
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	if qL == 0 {
		bQ = ay
		goto w
	}
ag:
	if uint32(d2) < 65536 {
		goto fz
	}
	kb = 2
fA:
	kc = kb + af
	qN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kd = int32(*(*int16)(unsafe.Add(a, uint32(j)+8)))
	if kd < 0 {
		goto fB
	}
	ke = kd >> 5
fC:
	if kc < ke {
		af = kc
		goto fs
	}
	bQ = 1
w:
	if bQ == 0 {
		goto d
	}
	qO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	kf = int32(*(*int16)(unsafe.Add(a, uint32(i)+8)))
	if kf < 0 {
		goto fD
	}
	kg = kf >> 5
fE:
	if kg <= 0 {
		bR = 1
		goto x
	}
	d4 = i + 4
	ag = 0
fF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qP = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(d4)+4)))
	if d5 < 0 {
		goto fG
	}
	d6 = d5 >> 5
fH:
	if uint32(d6) <= uint32(ag) {
		V = 65535
		goto h
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(d4)+16))
	if d5&2 != 0 {
		goto fI
	}
	d7 = qQ
fJ:
	kh = d7 + ag<<1
	G = int32(*(*uint16)(unsafe.Add(a, uint32(kh))))
	if G&63488 != 55296 {
		V = G
		goto h
	}
	if G&1024 == 0 {
		goto fK
	}
	if ag <= 0 {
		V = G
		goto h
	}
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(kh-2))))
	if kk&64512 != 55296 {
		V = G
		goto h
	}
	V = G + kk<<10 - 56613888
h:
	d8 = V
fL:
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	qR = *(*int32)(unsafe.Add(a, uint32(kl)+4))
	qS = int32(*(*uint16)(unsafe.Add(a, uint32(qR)+1110)))
	aA = d8 - qS
	if aA < 0 {
		goto ai
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(kl)+8))
	qT = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if qT <= aA {
		goto ai
	}
	aB = 0
	if aA < aB {
		aC = aB
		goto aj
	}
	qU = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if qU <= aA {
		aC = aB
		goto aj
	}
	qV = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	qW = *(*int32)(unsafe.Add(a, uint32(qV+aA<<2)))
	aC = qW
aj:
	if aC == 0 {
		bR = aB
		goto x
	}
	qX = *(*int32)(unsafe.Add(a, uint32(aC)))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+20))
	m.StepsLeft = b - 1
	qZ = m.T0[qY].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b = m.StepsLeft
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	if qZ == 0 {
		bR = aB
		goto x
	}
ai:
	if uint32(d8) < 65536 {
		goto fM
	}
	km = 2
fN:
	kn = km + ag
	q1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ko = int32(*(*int16)(unsafe.Add(a, uint32(i)+8)))
	if ko < 0 {
		goto fO
	}
	kp = ko >> 5
fP:
	if kn < kp {
		ag = kn
		goto fF
	}
	bR = 1
x:
	if bR == 0 {
		goto d
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(j)+72))
	q3 = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if q2 <= q3 {
		goto fQ
	}
d:
	bS = 0
	q4 = m.G0
	bT = q4 - 16
	m.G0 = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bS
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	kq = 15
	m.StepsLeft = b - 1
	kr = Fn15566(m, c-kq, bS)
	a = m.M
	b = m.StepsLeft
	ks = c - kr
	ea = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, kr, ks, ea)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = ea
	*(*uint16)(unsafe.Add(a, uint32(ea+ks<<1))) = uint16(bS)
	q5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kt = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kt < bS {
		goto fR
	}
	ku = kt >> 5
fS:
	m.StepsLeft = b - 1
	q6 = Fn15567(m, c+kq, ku)
	a = m.M
	b = m.StepsLeft
	kv = q6 - c
	eb = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, c, kv, eb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65537
	q7 = 0
	*(*uint16)(unsafe.Add(a, uint32(eb+kv<<1))) = uint16(q7)
	m.G0 = bT + 16
	q = c
	goto b
eA:
	h5 = pf
	goto eB
eC:
	pg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dk&2 != 0 {
		goto fT
	}
	h6 = pg
fU:
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(h4<<1+h6))))
	if ph == 59 {
		goto ac
	}
	goto eD
fT:
	h6 = l1 + 6
	goto fU
eE:
	ib = pj
	goto eF
e2:
	dn = pm
	goto e3
v:
	q = dj
	goto b
e4:
	if dn == 0 {
		goto fV
	}
	pr = *(*int32)(unsafe.Add(a, uint32(f)+136))
	dq = int32(*(*int16)(unsafe.Add(a, uint32(f)+132)))
	if dq < 0 {
		goto fW
	}
	il = dq >> 5
fX:
	if il == 1 {
		goto fY
	}
fZ:
	bs = 0
	pv = m.G0
	bt = pv - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	in = 15
	m.StepsLeft = b - 1
	io = Fn15566(m, c-in, bs)
	a = m.M
	b = m.StepsLeft
	ip = c - io
	dr = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, io, ip, dr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = dr
	*(*uint16)(unsafe.Add(a, uint32(dr+ip<<1))) = uint16(bs)
	pw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iq < bs {
		goto f0
	}
	ir = iq >> 5
f1:
	m.StepsLeft = b - 1
	px = Fn15567(m, c+in, ir)
	a = m.M
	b = m.StepsLeft
	is = px - c
	ds = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, c, is, ds)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65541
	py = 0
	*(*uint16)(unsafe.Add(a, uint32(ds+is<<1))) = uint16(py)
	m.G0 = bt + 16
	q = c
	goto b
fV:
	bq = 0
	pn = m.G0
	br = pn - 16
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	ie = 15
	m.StepsLeft = b - 1
	ig = Fn15566(m, c-ie, bq)
	a = m.M
	b = m.StepsLeft
	ih = c - ig
	do = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, ig, ih, do)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = do
	*(*uint16)(unsafe.Add(a, uint32(do+ih<<1))) = uint16(bq)
	po = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ii = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ii < bq {
		goto f2
	}
	ij = ii >> 5
f3:
	m.StepsLeft = b - 1
	pp = Fn15567(m, c+ie, ij)
	a = m.M
	b = m.StepsLeft
	ik = pp - c
	dp = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, c, ik, dp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65536
	pq = 0
	*(*uint16)(unsafe.Add(a, uint32(dp+ik<<1))) = uint16(pq)
	m.G0 = br + 16
	q = c
	goto b
f2:
	ij = po
	goto f3
f4:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+212)))
	if pz != 0 {
		goto y
	}
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+213)))
	if pA != 0 {
		goto y
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	if pB != 0 {
		goto y
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+113)))
	if pC == 0 {
		goto f5
	}
y:
	bu = 0
	pD = m.G0
	bv = pD - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bu
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	it = 15
	m.StepsLeft = b - 1
	iu = Fn15566(m, c-it, bu)
	a = m.M
	b = m.StepsLeft
	iv = c - iu
	dt = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, iu, iv, dt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = dt
	*(*uint16)(unsafe.Add(a, uint32(dt+iv<<1))) = uint16(bu)
	pE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iw = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iw < bu {
		goto f6
	}
	ix = iw >> 5
f7:
	m.StepsLeft = b - 1
	pF = Fn15567(m, c+it, ix)
	a = m.M
	b = m.StepsLeft
	iy = pF - c
	du = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, c, iy, du)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65541
	pG = 0
	*(*uint16)(unsafe.Add(a, uint32(du+iy<<1))) = uint16(pG)
	m.G0 = bv + 16
	q = c
	goto b
fW:
	il = pr
	goto fX
fY:
	ps = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if dq&2 != 0 {
		goto f8
	}
	im = ps
f9:
	pt = int32(*(*uint16)(unsafe.Add(a, uint32(im))))
	pu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if pt == pu {
		goto f4
	}
	goto fZ
f8:
	im = f + 134
	goto f9
f0:
	ir = pw
	goto f1
f5:
	m.StepsLeft = b - 1
	iz = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	if iz == 0 {
		goto ga
	}
	m.StepsLeft = b - 1
	pM = Fn15601(m, iz, bg)
	a = m.M
	b = m.StepsLeft
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn16208(m, l0+164, l0+312, pM, l4)
	a = m.M
	b = m.StepsLeft
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	pQ = pP + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+310)) = uint16(pQ)
	goto v
f6:
	ix = pE
	goto f7
ga:
	bw = 0
	pI = m.G0
	bx = pI - 16
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bw
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	iA = 15
	m.StepsLeft = b - 1
	iB = Fn15566(m, c-iA, bw)
	a = m.M
	b = m.StepsLeft
	iC = c - iB
	dv = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, iB, iC, dv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = dv
	*(*uint16)(unsafe.Add(a, uint32(dv+iC<<1))) = uint16(bw)
	pJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iD = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iD < bw {
		goto gb
	}
	iE = iD >> 5
gc:
	m.StepsLeft = b - 1
	pK = Fn15567(m, c+iA, iE)
	a = m.M
	b = m.StepsLeft
	iF = pK - c
	dw = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, c, iF, dw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	pL = 0
	*(*uint16)(unsafe.Add(a, uint32(dw+iF<<1))) = uint16(pL)
	m.G0 = bx + 16
	q = c
	goto b
gb:
	iE = pJ
	goto gc
e5:
	by = 0
	pR = m.G0
	bz = pR - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	iG = 15
	m.StepsLeft = b - 1
	iH = Fn15566(m, c-iG, by)
	a = m.M
	b = m.StepsLeft
	iI = c - iH
	dx = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, iH, iI, dx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = dx
	*(*uint16)(unsafe.Add(a, uint32(dx+iI<<1))) = uint16(by)
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iJ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iJ < by {
		goto gd
	}
	iK = iJ >> 5
ge:
	m.StepsLeft = b - 1
	pT = Fn15567(m, c+iG, iK)
	a = m.M
	b = m.StepsLeft
	iL = pT - c
	dy = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, c, iL, dy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65554
	pU = 0
	*(*uint16)(unsafe.Add(a, uint32(dy+iL<<1))) = uint16(pU)
	m.G0 = bz + 16
	q = c
	goto b
gd:
	iK = pS
	goto ge
e6:
	iO = iM
	goto e7
e8:
	bA = 0
	pW = m.G0
	bB = pW - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	iP = 15
	m.StepsLeft = b - 1
	iQ = Fn15566(m, c-iP, bA)
	a = m.M
	b = m.StepsLeft
	iR = c - iQ
	dA = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, iQ, iR, dA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = dA
	*(*uint16)(unsafe.Add(a, uint32(dA+iR<<1))) = uint16(bA)
	pX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if iS < bA {
		goto gf
	}
	iT = iS >> 5
gg:
	m.StepsLeft = b - 1
	pY = Fn15567(m, c+iP, iT)
	a = m.M
	b = m.StepsLeft
	iU = pY - c
	dB = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, c, iU, dB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65553
	pZ = 0
	*(*uint16)(unsafe.Add(a, uint32(dB+iU<<1))) = uint16(pZ)
	m.G0 = bB + 16
	iV = int32(*(*int16)(unsafe.Add(a, uint32(l0)+224)))
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	dC = p0
	dD = iV
	iW = iV >> 5
	goto e9
gf:
	iT = pX
	goto gg
fa:
	iX = dC
	goto fb
fc:
	bC = l0 + 104
	iY = 15
	iZ = c + iY
	bD = l0 + 72
	i0 = c - iY
	i1 = 0
	i2 = dC
	i3 = i1
	dE = dD
	dF = i1
gh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if dE&2 != 0 {
		goto gi
	}
	i4 = p1
gj:
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(i4+dF))))
	if p2 == 0 {
		goto gk
	}
	dM = i2
	dN = dE
gl:
	js = i3 + 1
	jt = base.I32_extend16_s(dN)
	if jt < 0 {
		goto gm
	}
	ju = jt >> 5
gn:
	if js < ju {
		i2 = dM
		i3 = js
		dE = dN
		dF = dF + 2
		goto gh
	}
	goto fd
gi:
	i4 = l0 + 226
	goto gj
gk:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	if dG < i0 {
		goto gp
	}
	au = dG
gq:
	bE = c - au
	p3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if i5&2 != 0 {
		goto gr
	}
	i6 = p3
gs:
	p4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i7 = base.I32_extend16_s(i5)
	if i7 < 0 {
		goto gt
	}
	bF = i7 >> 5
gu:
	if au < bF {
		goto gv
	}
	i8 = bF
gw:
	i9 = 0
	if i9 <= au {
		goto gx
	}
	dH = i9
gy:
	ja = i6 + dH<<1
	if bD == ja {
		goto z
	}
	jb = bF - dH
	if bE < jb {
		goto gz
	}
	jc = jb
gA:
	jd = 0
	if jd <= bE {
		goto gB
	}
	dI = jd
gC:
	if dI <= 0 {
		goto z
	}
	je = dI << 1
	if je == 0 {
		goto z
	}
	base.MemoryCopy(m, bD, ja, je)
z:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bD
	jf = 0
	*(*uint16)(unsafe.Add(a, uint32(bD+bE<<1))) = uint16(jf)
	p5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jg = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jg < jf {
		goto gD
	}
	dJ = jg >> 5
gE:
	if iZ < dJ {
		goto gF
	}
	jh = dJ
gG:
	bG = jh - c
	p6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ji&2 != 0 {
		goto gH
	}
	jj = p6
gI:
	p7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jk = base.I32_extend16_s(ji)
	if jk < 0 {
		goto gJ
	}
	bH = jk >> 5
gK:
	if c < bH {
		goto gL
	}
	jl = bH
gM:
	jm = 0
	if jm <= c {
		goto gN
	}
	dK = jm
gO:
	jn = jj + dK<<1
	if bC == jn {
		goto A
	}
	jo = bH - dK
	if bG < jo {
		goto gP
	}
	jp = jo
gQ:
	jq = 0
	if jq <= bG {
		goto gR
	}
	dL = jq
gS:
	if dL <= 0 {
		goto A
	}
	jr = dL << 1
	if jr == 0 {
		goto A
	}
	base.MemoryCopy(m, bC, jn, jr)
A:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65568
	p8 = 0
	*(*uint16)(unsafe.Add(a, uint32(bC+bG<<1))) = uint16(p8)
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+224)))
	qa = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	dM = qa
	dN = p9
	goto gl
gp:
	au = i0
	goto gq
gr:
	i6 = l1 + 6
	goto gs
gt:
	bF = p4
	goto gu
gv:
	i8 = au
	goto gw
gx:
	dH = i8
	goto gy
gz:
	jc = bE
	goto gA
gB:
	dI = jc
	goto gC
gD:
	dJ = p5
	goto gE
gF:
	jh = iZ
	goto gG
gH:
	jj = l1 + 6
	goto gI
gJ:
	bH = p7
	goto gK
gL:
	jl = c
	goto gM
gN:
	dK = jl
	goto gO
gP:
	jp = bG
	goto gQ
gR:
	dL = jp
	goto gS
gm:
	ju = dM
	goto gn
fe:
	bI = l0 + 104
	jv = 15
	jw = c + jv
	bJ = l0 + 72
	jx = c - jv
	av = 0
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = 0
	if av < dO {
		dP = dO
		goto ak
	}
	qc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if qc <= av {
		dP = dO
		goto ak
	}
	qd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(qd+av<<2)))
	dP = qe
ak:
	if dP == 0 {
		goto gU
	}
gV:
	jV = av + 1
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if jV < ql {
		av = jV
		goto gT
	}
	goto ff
gU:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dQ
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	if dQ < jx {
		goto gW
	}
	aw = dQ
gX:
	bK = c - aw
	qf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if jy&2 != 0 {
		goto gY
	}
	jz = qf
gZ:
	qg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jA = base.I32_extend16_s(jy)
	if jA < 0 {
		goto g0
	}
	bL = jA >> 5
g1:
	if aw < bL {
		goto g2
	}
	jB = bL
g3:
	jC = 0
	if jC <= aw {
		goto g4
	}
	dR = jC
g5:
	jD = jz + dR<<1
	if bJ == jD {
		goto B
	}
	jE = bL - dR
	if bK < jE {
		goto g6
	}
	jF = jE
g7:
	jG = 0
	if jG <= bK {
		goto g8
	}
	dS = jG
g9:
	if dS <= 0 {
		goto B
	}
	jH = dS << 1
	if jH == 0 {
		goto B
	}
	base.MemoryCopy(m, bJ, jD, jH)
B:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bJ
	jI = 0
	*(*uint16)(unsafe.Add(a, uint32(bJ+bK<<1))) = uint16(jI)
	qh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jJ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if jJ < jI {
		goto ha
	}
	dT = jJ >> 5
hb:
	if jw < dT {
		goto hc
	}
	jK = dT
hd:
	bM = jK - c
	qi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if jL&2 != 0 {
		goto he
	}
	jM = qi
hf:
	qj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jN = base.I32_extend16_s(jL)
	if jN < 0 {
		goto hg
	}
	bN = jN >> 5
hh:
	if c < bN {
		goto hi
	}
	jO = bN
hj:
	jP = 0
	if jP <= c {
		goto hk
	}
	dU = jP
hl:
	jQ = jM + dU<<1
	if bI == jQ {
		goto C
	}
	jR = bN - dU
	if bM < jR {
		goto hm
	}
	jS = jR
hn:
	jT = 0
	if jT <= bM {
		goto ho
	}
	dV = jT
hp:
	if dV <= 0 {
		goto C
	}
	jU = dV << 1
	if jU == 0 {
		goto C
	}
	base.MemoryCopy(m, bI, jQ, jU)
C:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l4))) = 65568
	qk = 0
	*(*uint16)(unsafe.Add(a, uint32(bI+bM<<1))) = uint16(qk)
	goto gV
gW:
	aw = jx
	goto gX
gY:
	jz = l1 + 6
	goto gZ
g0:
	bL = qg
	goto g1
g2:
	jB = aw
	goto g3
g4:
	dR = jB
	goto g5
g6:
	jF = bK
	goto g7
g8:
	dS = jF
	goto g9
ha:
	dT = qh
	goto hb
hc:
	jK = jw
	goto hd
he:
	jM = l1 + 6
	goto hf
hg:
	bN = qj
	goto hh
hi:
	jO = c
	goto hj
hk:
	dU = jO
	goto hl
hm:
	jS = bM
	goto hn
ho:
	dV = jS
	goto hp
fg:
	bO = bg
	z = c8
	i = f + 24
	j = f + 124
	goto fh
fi:
	dW = *(*int32)(unsafe.Add(a, uint32(i)+76))
	if dW < 0 {
		goto al
	}
	if dW == 0 {
		goto hq
	}
	dX = 0
	m.StepsLeft = b - 1
	qm = Fn15604(m, i+4, dW, 2147483647, dX, dX, dX)
	a = m.M
	b = m.StepsLeft
	qn = m.ExcPending
	if qn != 0 {
		goto a
	}
al:
	j0 = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if 0 <= j0 {
		goto hr
	}
hs:
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = -1
	j1 = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+88)) = uint16(j1)
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = j1
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = -1
	goto fj
hq:
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	if jY&1 != 0 {
		goto ht
	}
	jZ = jY & 30
hu:
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(jZ)
	goto al
ht:
	jZ = 2
	goto hu
hr:
	bP = 0
	m.StepsLeft = b - 1
	qo = Fn15604(m, i+4, bP, j0, bP, bP, bP)
	a = m.M
	b = m.StepsLeft
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	goto hs
fk:
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = 0
	goto fl
fm:
	qs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	j2 = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if j2 < 0 {
		goto hv
	}
	j3 = j2 >> 5
hw:
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = j3
	goto fn
hv:
	j3 = qs
	goto hw
fQ:
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if kw <= 0 {
		goto hx
	}
	m.StepsLeft = b - 1
	aD = Fn15493(m, kw<<2)
	a = m.M
	b = m.StepsLeft
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	if aD == 0 {
		goto hy
	}
	ee = 0
	bW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bW <= ee {
		goto am
	}
	kD = bW & 3
	if 4 <= uint32(bW) {
		goto hz
	}
	kI = aD
	kJ = ee
hA:
	eh = kI
	ei = kJ << 2
	kK = kD
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	rm = *(*int32)(unsafe.Add(a, uint32(rl+ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = rm
	kL = 4
	kM = kK - 1
	if kM != 0 {
		eh = eh + kL
		ei = ei + kL
		kK = kM
		goto hB
	}
am:
	ej = aD
hC:
	m.StepsLeft = b - 1
	e = Fn15493(m, 108)
	a = m.M
	b = m.StepsLeft
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	if e == 0 {
		goto hD
	}
	em = *(*int32)(unsafe.Add(a, uint32(j)+72))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+76))
	en = *(*int32)(unsafe.Add(a, uint32(i)+68))
	rt = *(*int32)(unsafe.Add(a, uint32(i)+80))
	ru = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	rv = int32(*(*int8)(unsafe.Add(a, uint32(j)+88)))
	rw = int32(*(*int8)(unsafe.Add(a, uint32(j)+89)))
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ry = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(ry)
	*(*int32)(unsafe.Add(a, uint32(e))) = 43798348
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = rx
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = eo
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 11519572
	rz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if rz <= eo {
		goto hE
	}
i:
	r7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn19757(m, r7+4, e, l4)
	a = m.M
	b = m.StepsLeft
	r8 = m.ExcPending
	if r8 != 0 {
		goto a
	}
	goto v
fo:
	qx = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if qx < 0 {
		goto d
	}
	goto fp
fq:
	j5 = qA
	goto fr
ft:
	d0 = qB
	goto fu
fv:
	d1 = j + 10
	goto fw
fx:
	j7 = af + 1
	if j7 == d0 {
		U = F
		goto g
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(d1+j7<<1))))
	if j8&64512 != 56320 {
		U = F
		goto g
	}
	d2 = F<<10 + j8 - 56613888
	goto fy
fz:
	kb = 1
	goto fA
fB:
	ke = qN
	goto fC
fD:
	kg = qO
	goto fE
fG:
	d6 = qP
	goto fH
fI:
	d7 = i + 10
	goto fJ
fK:
	ki = ag + 1
	if ki == d6 {
		V = G
		goto h
	}
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(d7+ki<<1))))
	if kj&64512 != 56320 {
		V = G
		goto h
	}
	d8 = G<<10 + kj - 56613888
	goto fL
fM:
	km = 1
	goto fN
fO:
	kp = q1
	goto fP
fR:
	ku = q5
	goto fS
hx:
	ej = 0
	goto hC
hy:
	bU = 0
	q9 = m.G0
	bV = q9 - 16
	m.G0 = bV
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	kx = 15
	m.StepsLeft = b - 1
	ky = Fn15566(m, c-kx, bU)
	a = m.M
	b = m.StepsLeft
	kz = c - ky
	ec = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, ky, kz, ec)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = ec
	*(*uint16)(unsafe.Add(a, uint32(ec+kz<<1))) = uint16(bU)
	ra = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kA = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kA < bU {
		goto hF
	}
	kB = kA >> 5
hG:
	m.StepsLeft = b - 1
	rb = Fn15567(m, c+kx, kB)
	a = m.M
	b = m.StepsLeft
	kC = rb - c
	ed = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, c, kC, ed)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = ed
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	rc = 0
	*(*uint16)(unsafe.Add(a, uint32(ed+kC<<1))) = uint16(rc)
	m.G0 = bV + 16
	q = c
	goto b
hF:
	kB = ra
	goto hG
hz:
	W = 0
	kE = ee
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = aD + W
	rd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	re = *(*int32)(unsafe.Add(a, uint32(rd+W)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = re
	ef = 4
	rf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	rg = *(*int32)(unsafe.Add(a, uint32(rf+W+ef)))
	*(*int32)(unsafe.Add(a, uint32(bX+ef))) = rg
	kF = 8
	rh = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ri = *(*int32)(unsafe.Add(a, uint32(rh+W+kF)))
	*(*int32)(unsafe.Add(a, uint32(bX+kF))) = ri
	kG = 12
	rj = *(*int32)(unsafe.Add(a, uint32(E)+12))
	rk = *(*int32)(unsafe.Add(a, uint32(rj+W+kG)))
	*(*int32)(unsafe.Add(a, uint32(bX+kG))) = rk
	kH = W + 16
	eg = kE + ef
	if bW&2147483644 != eg {
		W = kH
		kE = eg
		goto hH
	}
	if kD == 0 {
		goto am
	}
	kI = aD + kH
	kJ = eg
	goto hA
hD:
	m.StepsLeft = b - 1
	Fn15495(m, ej)
	a = m.M
	b = m.StepsLeft
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	bY = 0
	rp = m.G0
	bZ = rp - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bY
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	kN = 15
	m.StepsLeft = b - 1
	kO = Fn15566(m, c-kN, bY)
	a = m.M
	b = m.StepsLeft
	kP = c - kO
	ek = l0 + 72
	m.StepsLeft = b - 1
	Fn15628(m, l1, kO, kP, ek)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = ek
	*(*uint16)(unsafe.Add(a, uint32(ek+kP<<1))) = uint16(bY)
	rq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kQ = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if kQ < bY {
		goto hI
	}
	kR = kQ >> 5
hJ:
	m.StepsLeft = b - 1
	rr = Fn15567(m, c+kN, kR)
	a = m.M
	b = m.StepsLeft
	kS = rr - c
	el = l0 + 104
	m.StepsLeft = b - 1
	Fn15628(m, l1, c, kS, el)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = el
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	rs = 0
	*(*uint16)(unsafe.Add(a, uint32(el+kS<<1))) = uint16(rs)
	m.G0 = bZ + 16
	q = c
	goto b
hI:
	kR = rq
	goto hJ
D:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto i
hK:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto i
hL:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	goto i
hM:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto i
hE:
	if em < 0 {
		b1 = eo
		goto an
	}
	rA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	kT = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if kT < 0 {
		goto hN
	}
	kU = kT >> 5
hO:
	if em <= kU {
		b1 = em
		goto an
	}
	goto D
an:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = b1
	if b0 < 0 {
		goto hP
	}
	if uint32(b1) <= uint32(b0) {
		goto hQ
	}
hR:
	goto D
hN:
	kU = rA
	goto hO
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = kZ - b1
	rD = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	k0 = int32(*(*int16)(unsafe.Add(a, uint32(bO)+4)))
	if k0 < 0 {
		goto hS
	}
	ep = k0 >> 5
hT:
	if en < 0 {
		goto hU
	}
	if en <= ep {
		k1 = en
		goto ap
	}
	goto D
hP:
	rB = *(*int32)(unsafe.Add(a, uint32(z)+8))
	kV = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if kV < 0 {
		goto hV
	}
	kW = kV >> 5
hW:
	kZ = kW
	goto ao
hV:
	kW = rB
	goto hW
hQ:
	rC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	kX = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	if kX < 0 {
		goto hX
	}
	kY = kX >> 5
hY:
	if b0 <= kY {
		kZ = b0
		goto ao
	}
	goto hR
hX:
	kY = rC
	goto hY
hS:
	ep = rD
	goto hT
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = ru
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = ej
	b2 = e + 20
	m.StepsLeft = b - 1
	rE = Fn15613(m, b2, z)
	a = m.M
	b = m.StepsLeft
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k2
	k3 = base.B2i32(rv != k2)
	if rw != 0 {
		goto hZ
	}
	k4 = k3
h0:
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(k4)
	rG = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if 0 < rG {
		goto h1
	}
h2:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if k7 < k8 {
		goto h3
	}
	lb = k8
h4:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = lc
	rS = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ld = int32(*(*int16)(unsafe.Add(a, uint32(e)+24)))
	if ld < lc {
		goto h5
	}
	le = ld >> 5
h6:
	rT = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if 0 < le-(rT+lb) {
		goto h7
	}
h8:
	m.StepsLeft = b - 1
	A = Fn15493(m, 84)
	a = m.M
	b = m.StepsLeft
	r1 = m.ExcPending
	if r1 != 0 {
		goto a
	}
	if A != 0 {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	goto i
hU:
	k1 = ep
	goto ap
hZ:
	k4 = k3 | 2
	goto h0
h1:
	m.StepsLeft = b - 1
	k5 = Fn15493(m, 92)
	a = m.M
	b = m.StepsLeft
	rH = m.ExcPending
	if rH != 0 {
		goto a
	}
	if k5 == 0 {
		goto hM
	}
	k6 = 0
	rI = *(*int32)(unsafe.Add(a, uint32(e)+92))
	rJ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	rK = Fn19779(m, k5, b2, k6, rI, k6, rJ)
	a = m.M
	b = m.StepsLeft
	rL = m.ExcPending
	if rL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = rK
	goto h2
h3:
	m.StepsLeft = b - 1
	k9 = Fn15493(m, 92)
	a = m.M
	b = m.StepsLeft
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	if k9 == 0 {
		goto hL
	}
	la = *(*int32)(unsafe.Add(a, uint32(e)+92))
	rN = *(*int32)(unsafe.Add(a, uint32(e)+96))
	rO = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	rP = Fn19779(m, k9, b2, la, la+rN, 0, rO)
	a = m.M
	b = m.StepsLeft
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = rP
	rR = *(*int32)(unsafe.Add(a, uint32(e)+96))
	lb = rR
	goto h4
h5:
	le = rS
	goto h6
h7:
	m.StepsLeft = b - 1
	lf = Fn15493(m, 92)
	a = m.M
	b = m.StepsLeft
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	if lf == 0 {
		goto hK
	}
	rV = *(*int32)(unsafe.Add(a, uint32(e)+96))
	rW = *(*int32)(unsafe.Add(a, uint32(e)+92))
	rX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	lg = int32(*(*int16)(unsafe.Add(a, uint32(e)+24)))
	if lg < 0 {
		goto ia
	}
	lh = lg >> 5
ib:
	rY = *(*int32)(unsafe.Add(a, uint32(e)+104))
	m.StepsLeft = b - 1
	rZ = Fn19779(m, lf, b2, rV+rW, lh, 0, rY)
	a = m.M
	b = m.StepsLeft
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = rZ
	goto h8
ia:
	lh = rX
	goto ib
h9:
	r2 = *(*int32)(unsafe.Add(a, uint32(e)+104))
	r3 = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+12)) = uint16(r3)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 43798556
	*(*int32)(unsafe.Add(a, uint32(A))) = 43798508
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 11519572
	m.StepsLeft = b - 1
	r4 = Fn15613(m, A+8, bO)
	a = m.M
	b = m.StepsLeft
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = r2
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = rt + k1
	r6 = 257
	*(*uint16)(unsafe.Add(a, uint32(A)+76)) = uint16(r6)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	goto i
br:
	lj = se
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	v = l3
	w = l0
	s = d
	goto c
bu:
	m.StepsLeft = b - 1
	Fn15753(m, K, ll, l4)
	a = m.M
	b = m.StepsLeft
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	goto bv
bO:
	m.StepsLeft = b - 1
	Fn15752(m, o, es, l4)
	a = m.M
	b = m.StepsLeft
	sm = m.ExcPending
	if sm != 0 {
		goto a
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	sp = Fn19761(m, lm)
	a = m.M
	b = m.StepsLeft
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, sp)
	a = m.M
	b = m.StepsLeft
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	goto bR
ic:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	v = X
	w = r
	s = B
	goto c
bK:
	ah = 0
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = 0
	if ah < ex {
		u = ex
		goto aq
	}
	st = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if st <= ah {
		u = ex
		goto aq
	}
	su = *(*int32)(unsafe.Add(a, uint32(o)+12))
	sv = *(*int32)(unsafe.Add(a, uint32(su+ah<<2)))
	u = sv
aq:
	ey = *(*int32)(unsafe.Add(a, uint32(r)+144))
	*(*int32)(unsafe.Add(a, uint32(u)+1112)) = ey
	if ey == 0 {
		goto ie
	}
	m.StepsLeft = b - 1
	ln = Fn15493(m, ey<<2)
	a = m.M
	b = m.StepsLeft
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+1104)) = ln
	if ln == 0 {
		goto ig
	}
	lo = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+1108)) = uint8(base.B2i32(ah == lo))
	sx = *(*int32)(unsafe.Add(a, uint32(u)+1112))
	if sx <= lo {
		goto ar
	}
	lp = 0
	ez = lp
	aE = lp
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = 0
	if aE < eA {
		eB = eA
		goto as
	}
	sy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if sy <= aE {
		eB = eA
		goto as
	}
	sz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	sA = *(*int32)(unsafe.Add(a, uint32(sz+aE<<2)))
	eB = sA
as:
	sB = *(*int32)(unsafe.Add(a, uint32(u)+1104))
	*(*int32)(unsafe.Add(a, uint32(sB+ez))) = eB
	lq = aE + 1
	sC = *(*int32)(unsafe.Add(a, uint32(u)+1112))
	if lq < sC {
		ez = ez + 4
		aE = lq
		goto ih
	}
ar:
	sD = *(*int32)(unsafe.Add(a, uint32(u)+1048))
	m.StepsLeft = b - 1
	Fn15732(m, sD)
	a = m.M
	b = m.StepsLeft
	sE = m.ExcPending
	if sE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = -1
	lr = *(*int32)(unsafe.Add(a, uint32(cc)))
	ls = B + 144
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	sF = *(*int32)(unsafe.Add(a, uint32(lr)+28))
	eC = lt * 12
	lu = lt
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = lu + 1
	if sF <= eD {
		eE = 0
		goto ij
	}
	lv = *(*int32)(unsafe.Add(a, uint32(lr)))
	lw = 12
	lx = eC + lw
	sG = *(*int32)(unsafe.Add(a, uint32(lv+eC+lw)))
	if sG < 0 {
		eC = lx
		lu = eD
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = eD
	eE = lx + lv
ij:
	if eE != 0 {
		goto ik
	}
il:
	lH = ah + 1
	if lH != b8 {
		ah = lH
		goto id
	}
	goto bL
ie:
	*(*int32)(unsafe.Add(a, uint32(u)+1104)) = 0
	goto ar
ig:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	v = X
	w = r
	s = B
	goto c
ik:
	eF = eE
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ly = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	sH = *(*int32)(unsafe.Add(a, uint32(ly)))
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+28))
	m.StepsLeft = b - 1
	lz = m.T0[sI].(func(*base.Module, int32) int32)(m, ly)
	a = m.M
	b = m.StepsLeft
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	if lz == 0 {
		goto ic
	}
	sK = *(*int32)(unsafe.Add(a, uint32(u)+1048))
	sL = *(*int32)(unsafe.Add(a, uint32(eF)+8))
	m.StepsLeft = b - 1
	eG = Fn15493(m, 64)
	a = m.M
	b = m.StepsLeft
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	if eG != 0 {
		goto in
	}
io:
	m.StepsLeft = b - 1
	Fn15725(m, sK, eG, lz, l4)
	a = m.M
	b = m.StepsLeft
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(cc)))
	lB = B + 144
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	sQ = *(*int32)(unsafe.Add(a, uint32(lA)+28))
	eH = lC * 12
	lD = lC
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = lD + 1
	if sQ <= eI {
		eJ = 0
		goto iq
	}
	lE = *(*int32)(unsafe.Add(a, uint32(lA)))
	lF = 12
	lG = eH + lF
	sR = *(*int32)(unsafe.Add(a, uint32(lE+eH+lF)))
	if sR < 0 {
		eH = lG
		lD = eI
		goto ip
	}
	*(*int32)(unsafe.Add(a, uint32(lB))) = eI
	eJ = lG + lE
iq:
	if eJ != 0 {
		eF = eJ
		goto im
	}
	goto il
in:
	m.StepsLeft = b - 1
	sN = Fn15601(m, eG, sL)
	a = m.M
	b = m.StepsLeft
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	goto io
bM:
	aF = 0
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = 0
	if aF < eK {
		eL = eK
		goto at
	}
	sU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if sU <= aF {
		eL = eK
		goto at
	}
	sV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	sW = *(*int32)(unsafe.Add(a, uint32(sV+aF<<2)))
	eL = sW
at:
	m.StepsLeft = b - 1
	Fn19758(m, eL+4, r - -64, l4)
	a = m.M
	b = m.StepsLeft
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	lL = aF + 1
	if b8 != lL {
		aF = lL
		goto ir
	}
	goto U
	goto U
}
func Fn19948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bQ, d, bR, bS, c, bT, bU, Q, f, bV, e, bW, aw, ax, bX int32
	var bY, bZ, R, ay, b0, t, S, b1, az, aA, T, b2, u, v, b3, aB int32
	var b4, aC, w, b5, U, V, b6, aD, b7, W, b8, aE, aF, aG, aH, b9 int32
	var ca, cb, X, aI, cc, cd, ce, cf, aJ, x, cg, ch, ci, cj, Y, aK int32
	var aL, Z, ck, y, z, cl, aM, cm, aN, A, cn, aa, ab, co, aO, cp int32
	var ac, cq, aP, aQ, aR, aS, n, ad, cr, cs, ct, p, aT, cu, aU, aV int32
	var cv, cw, aW, cx, cy, cz, cA, aX, aY, B, ae, cB, aZ, af, cC, C int32
	var D, cD, a0, cE, a1, E, cF, ag, ah, cG, a2, cH, a3, a4, a5, cI int32
	var cJ, cK, a6, a7, ai, cL, F, a8, cM, a9, cN, cO, cP, ba, bb, cQ int32
	var bc, cR, cS, cT, bd, be, bf, cU, cV, cW, G, cX, j, g, cY, cZ int32
	var c0, q, aj, c1, c2, c3, r, c4, bg, bh, bi, c5, c6, c7, bj, c8 int32
	var c9, bk, i, ak, da, db, dc, dd, bl, de, df, dg, dh, di, dj, dk int32
	var dl, dm, H, bm, dn, do, bn, al, bo, dp, bp, bq, dq, br, bs, dr int32
	var bt, bu, bv, ds, dt, du, dv, dw, dx, dy, am, bw, an, dz, bx, I int32
	var dA, by, ao, dB, bz, J, ap, bA, dC, aq, bB, bC, bD, ar, K, bE int32
	var dD, bF, bG, L, bH, bI, dE, dF, o, dG, s, dH, dI, dJ, bJ, dK int32
	var bK, dL, dM, dN, as, h, N, dO, dP, bL, dQ, dR, dS, bM, O, P int32
	var bN, at, bO, dT, dU, dV, dW, au, dX, dY, dZ, d0, av, d1, d2, d3 int32
	var k, d4, d5, d6, d7, bP int32
	_, _, _, _, _, _, _, _, _ = cv, cy, df, dv, dI, dO, dQ, d4, d6
	l = 0
	bQ = m.G0
	d = bQ - 96
	m.G0 = d
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bR <= l {
		goto v
	}
	bP = l
w:
	m.G0 = d + 96
	m.StepsLeft = b
	return bP
v:
	bS = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 11519572
	m.StepsLeft = b - 1
	c = Fn15743(m, d+4, l2)
	a = m.M
	b = m.StepsLeft
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bU {
		k = l
		goto b
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	f = d + 28
	bV = m.G0
	e = bV - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	m.StepsLeft = b - 1
	Fn15748(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 12802
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ax&1 != 0 {
		goto x
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = base.I32_extend16_s(ax)
	if R < 0 {
		goto y
	}
	ay = R >> 5
z:
	if ay == 0 {
		goto i
	}
	b0 = R & 30
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(b0)
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	t = e + 4
	m.StepsLeft = b - 1
	S = Fn19734(m, l0, t, l1, e, f)
	a = m.M
	b = m.StepsLeft
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	az = 0
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	T = base.I32_extend16_s(aA)
	if aA&17 != 0 {
		u = az
		goto j
	}
	if T&2 != 0 {
		u = l0 + 6
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = b2
j:
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T < 0 {
		goto A
	}
	aB = T >> 5
B:
	m.StepsLeft = b - 1
	b4 = Fn15660(m, u+v<<1, aB-v)
	a = m.M
	b = m.StepsLeft
	aC = b4 - u
	w = aC >> 1
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if U < 0 {
		goto C
	}
	V = U >> 5
D:
	if V != w {
		goto E
	}
	aF = az
	aG = v
F:
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aF == 0 {
		goto G
	}
H:
	if l1 == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	cd = Fn16079(m, S)
	a = m.M
	b = m.StepsLeft
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, cd)
	a = m.M
	b = m.StepsLeft
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = e + 8
	m.StepsLeft = b - 1
	x = Fn19730(m, l0, e+4, l1, aJ)
	a = m.M
	b = m.StepsLeft
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if x != 0 {
		goto J
	}
K:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aS == 0 {
		goto e
	}
	if 0 < aS {
		goto L
	}
M:
	if x != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	B = e + 4
	m.StepsLeft = b - 1
	ae = Fn19734(m, l0, B, l1, e, f)
	a = m.M
	b = m.StepsLeft
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if ae == 0 {
		goto f
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	af = base.I32_extend16_s(aZ)
	if aZ&17 != 0 {
		C = 0
		goto k
	}
	if af&2 != 0 {
		C = l0 + 6
		goto k
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = cC
k:
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if af < 0 {
		goto N
	}
	a0 = af >> 5
O:
	m.StepsLeft = b - 1
	cE = Fn15660(m, C+D<<1, a0-D)
	a = m.M
	b = m.StepsLeft
	a1 = cE - C
	E = a1 >> 1
	*(*int32)(unsafe.Add(a, uint32(B))) = E
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ag < 0 {
		goto P
	}
	ah = ag >> 5
Q:
	if ah != E {
		goto R
	}
	a5 = D
S:
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if l1 == 1 {
		goto T
	}
	m.StepsLeft = b - 1
	cI = Fn16079(m, ae)
	a = m.M
	b = m.StepsLeft
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, cI)
	a = m.M
	b = m.StepsLeft
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
f:
	a6 = e + 4
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	ai = base.I32_extend16_s(a7)
	if a7&17 != 0 {
		F = 0
		goto l
	}
	if ai&2 != 0 {
		F = l0 + 6
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = cL
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai < 0 {
		goto U
	}
	a9 = ai >> 5
V:
	m.StepsLeft = b - 1
	cN = Fn15660(m, F+a8<<1, a9-a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6))) = (cN - F) >> 1
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if ba < 0 {
		goto W
	}
	bb = ba >> 5
X:
	if cO != bb {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	be = 1
Y:
	m.G0 = e + 16
	if be == 0 {
		goto Z
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	cX = m.G0
	j = cX - 96
	m.G0 = j
	m.StepsLeft = b - 1
	g = Fn15743(m, j+72, l2)
	a = m.M
	b = m.StepsLeft
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cZ {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 12803
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < c0 {
		goto aa
	}
ab:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 43798144
	bk = 8
	i = j + bk
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(i))) = 11519572
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ak == 0 {
		goto ac
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(ak+16))))
	if db != 0 {
		goto ad
	}
	dd = 264
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ak
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(dd)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 9
m:
	m.StepsLeft = b - 1
	bl = Fn19950(m, i, 0)
	a = m.M
	b = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	df = Fn15607(m, i)
	a = m.M
	b = m.StepsLeft
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if bl == 0 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	Fn15753(m, g, bl, l2)
	a = m.M
	b = m.StepsLeft
	di = m.ExcPending
	if di != 0 {
		goto a
	}
c:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 12802
	m.StepsLeft = b - 1
	Fn15748(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dl {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 12803
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dm <= 0 {
		goto n
	}
	H = 0
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if H < bm {
		goto ah
	}
	bv = H
ai:
	m.StepsLeft = b - 1
	Fn15753(m, c, bv, l2)
	a = m.M
	b = m.StepsLeft
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dt <= 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn15748(m, c)
	a = m.M
	b = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dj
	m.StepsLeft = b - 1
	dv = Fn15747(m, g)
	a = m.M
	b = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	m.G0 = j + 96
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dx {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dy <= 1 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	bI = Fn15493(m, 88)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if bI == 0 {
		goto o
	}
	dF = m.G0
	o = dF + -64
	m.G0 = o
	dG = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(o))) = 11519572
	m.StepsLeft = b - 1
	s = Fn19934(m, bI, o, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dI = Fn15607(m, o)
	a = m.M
	b = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = bJ
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = bJ
	*(*int32)(unsafe.Add(a, uint32(s))) = 43798192
	m.StepsLeft = b - 1
	Fn19740(m, s, c, l2)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.G0 = o - -64
	h = s
al:
	N = h + 4
	m.StepsLeft = b - 1
	dO = Fn15613(m, N, d+28)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bL = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+94)) = uint16(bL)
	m.StepsLeft = b - 1
	dQ = Fn15588(m, N, d+94, bL, 1)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	O = base.I32_extend16_s(bM)
	if O < 0 {
		goto am
	}
	P = O >> 5
an:
	bN = 1
	at = P - bN
	bO = 0
	if at|base.B2i32(bM&bN == bO) == bO {
		goto ao
	}
	if P == 0 {
		goto h
	}
	if P <= 1024 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = at
	dW = O | 65504
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(dW)
h:
	if G == 0 {
		k = h
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if au != 0 {
		goto aq
	}
p:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = G
	k = h
b:
	m.StepsLeft = b - 1
	d4 = Fn15747(m, c)
	a = m.M
	b = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d6 = Fn15607(m, d+28)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 == 0 {
		bP = k
		goto w
	}
a:
	m.StepsLeft = b
	return 0
x:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bX&1 != 0 {
		goto ar
	}
as:
	goto i
ar:
	bY = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bY)
	goto as
y:
	ay = bZ
	goto z
A:
	aB = b3
	goto B
C:
	V = b5
	goto D
E:
	if uint32(w) < uint32(V) {
		goto at
	}
	W = 65535
au:
	b8 = base.B2i32(W == 59)
	if W == 59 {
		goto av
	}
	aE = v
aw:
	aF = b8
	aG = aE
	goto F
at:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U&2 != 0 {
		goto ax
	}
	aD = b6
ay:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aD+aC))))
	W = b7
	goto au
ax:
	aD = l0 + 6
	goto ay
av:
	aE = w + 1
	goto aw
G:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aH&1 != 0 {
		goto az
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = base.I32_extend16_s(aH)
	if X < 0 {
		goto aA
	}
	aI = X >> 5
aB:
	if aI == 0 {
		goto q
	}
	cc = X & 30
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cc)
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto H
az:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b9&1 != 0 {
		goto aC
	}
aD:
	goto q
aC:
	ca = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ca)
	goto aD
aA:
	aI = cb
	goto aB
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	goto d
e:
	m.StepsLeft = b - 1
	Fn15748(m, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc != 0 {
		goto aE
	}
aF:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	be = bd
	goto Y
J:
	if l1 == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn15756(m, c, x, 0, e+8)
	a = m.M
	b = m.StepsLeft
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
aH:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < cj {
		goto e
	}
	Y = e + 4
	aK = 0
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	Z = base.I32_extend16_s(aL)
	if aL&17 != 0 {
		y = aK
		goto r
	}
	if Z&2 != 0 {
		y = l0 + 6
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = ck
r:
	z = *(*int32)(unsafe.Add(a, uint32(Y)))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z < 0 {
		goto aI
	}
	aM = Z >> 5
aJ:
	m.StepsLeft = b - 1
	cm = Fn15660(m, y+z<<1, aM-z)
	a = m.M
	b = m.StepsLeft
	aN = cm - y
	A = aN >> 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = A
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if aa < 0 {
		goto aK
	}
	ab = aa >> 5
aL:
	if ab != A {
		goto aM
	}
	aQ = aK
	aR = z
aN:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR
	if aQ != 0 {
		goto d
	}
	goto K
aG:
	m.StepsLeft = b - 1
	Fn15753(m, c, x, aJ)
	a = m.M
	b = m.StepsLeft
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto aH
aI:
	aM = cl
	goto aJ
aK:
	ab = cn
	goto aL
aM:
	if uint32(A) < uint32(ab) {
		goto aO
	}
	ac = 65535
aP:
	cq = base.B2i32(ac == 59)
	if ac == 59 {
		goto aQ
	}
	aP = z
aR:
	aQ = cq
	aR = aP
	goto aN
aO:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa&2 != 0 {
		goto aS
	}
	aO = co
aT:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aO+aN))))
	ac = cp
	goto aP
aS:
	aO = l0 + 6
	goto aT
aQ:
	aP = A + 1
	goto aR
L:
	n = 0
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = 0
	if n < ad {
		p = ad
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cr <= n {
		p = ad
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+n<<2)))
	p = ct
s:
	aT = 0
	cu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(p)+8)))
	if aU < aT {
		goto aV
	}
	aV = aU >> 5
aW:
	m.StepsLeft = b - 1
	cv = Fn15645(m, f, p+4, aT, aV)
	a = m.M
	b = m.StepsLeft
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW-1 != n {
		goto aX
	}
	aX = aW
aY:
	aY = n + 1
	if aY < aX {
		n = aY
		goto aU
	}
	goto M
aV:
	aV = cu
	goto aW
aX:
	cx = 59
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(cx)
	m.StepsLeft = b - 1
	cy = Fn15588(m, f, e+14, 0, 1)
	a = m.M
	b = m.StepsLeft
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = cA
	goto aY
N:
	a0 = cD
	goto O
P:
	ah = cF
	goto Q
R:
	if uint32(E) < uint32(ah) {
		goto aZ
	}
	a3 = 65535
a0:
	if a3 == 59 {
		goto a1
	}
	a4 = D
a2:
	a5 = a4
	goto S
aZ:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag&2 != 0 {
		goto a3
	}
	a2 = cG
a4:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(a2+a1))))
	a3 = cH
	goto a0
a3:
	a2 = l0 + 6
	goto a4
a1:
	a4 = E + 1
	goto a2
T:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	goto f
U:
	a9 = cM
	goto V
W:
	bb = cP
	goto X
aE:
	m.StepsLeft = b - 1
	cR = Fn16079(m, bc)
	a = m.M
	b = m.StepsLeft
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, cR)
	a = m.M
	b = m.StepsLeft
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto aF
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65569
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if bf == 0 {
		k = l
		goto b
	}
	m.StepsLeft = b - 1
	cU = Fn16079(m, bf)
	a = m.M
	b = m.StepsLeft
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, cU)
	a = m.M
	b = m.StepsLeft
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	k = l
	goto b
aa:
	q = l
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 0
	if q < aj {
		r = aj
		goto t
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c1 <= q {
		r = aj
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+q<<2)))
	r = c3
t:
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+76))
	bg = int32(*(*int16)(unsafe.Add(a, uint32(r)+72)))
	if bg < 0 {
		goto a6
	}
	bh = bg >> 5
a7:
	if bh != 0 {
		goto a8
	}
a9:
	bj = q + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bj < c8 {
		q = bj
		goto a5
	}
	goto ab
a6:
	bh = c4
	goto a7
a8:
	m.StepsLeft = b - 1
	bi = Fn19729(m, r)
	a = m.M
	b = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if bi == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	Fn15753(m, g, bi, l2)
	a = m.M
	b = m.StepsLeft
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < c7 {
		goto c
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65569
	goto c
ac:
	da = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(da)
	goto m
ad:
	dc = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(dc)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto m
ae:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65568
	goto af
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bn = bm - 1
	if bn != 0 {
		goto bb
	}
	bu = bn
bc:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bu
	bv = do
	goto ai
bb:
	al = H
	bo = H
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bp = dp + al
	bq = 4
	dq = *(*int32)(unsafe.Add(a, uint32(bp+bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = dq
	br = 1
	bs = bo + br
	dr = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = dr - br
	if bs < bt {
		al = al + bq
		bo = bs
		goto bd
	}
	bu = bt
	goto bc
g:
	av = 0
	if G == av {
		k = av
		goto b
	}
	m.StepsLeft = b - 1
	d1 = Fn16079(m, G)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, d1)
	a = m.M
	b = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	k = av
	goto b
o:
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < d0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto g
be:
	bK = 0
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dL <= bK {
		as = bK
		goto bf
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(dM+0)))
	as = dN
bf:
	if as == 0 {
		goto o
	}
	h = as
	goto al
aj:
	am = d + 28
	bw = 59
	an = 0
	dz = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(d)+32)))
	if bx < an {
		goto bg
	}
	I = bx >> 5
bh:
	dA = *(*int32)(unsafe.Add(a, uint32(am)+16))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(am)+4)))
	if by&2 != 0 {
		goto bi
	}
	ao = dA
bj:
	dB = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bz = base.I32_extend16_s(by)
	if bz < 0 {
		goto bk
	}
	J = bz >> 5
bl:
	if an < J {
		goto bm
	}
	ap = J
bn:
	bA = 0
	dC = m.G0
	aq = dC - 16
	m.G0 = aq
	*(*uint16)(unsafe.Add(a, uint32(aq)+14)) = uint16(bw)
	bB = J - ap
	if I < bB {
		goto bo
	}
	bC = bB
bp:
	bD = 0
	if bD <= I {
		goto bq
	}
	ar = bD
br:
	if ar <= 0 {
		L = bA
		goto u
	}
	K = ao + ap<<1
	bE = ar << 1
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if bw == dD {
		goto bt
	}
	bF = 2
	bG = bE - bF
	if bG != 0 {
		K = K + bF
		bE = bG
		goto bs
	}
	L = bA
u:
	m.G0 = aq + 16
	if L != 0 {
		goto bu
	}
	bH = -1
bv:
	if bH < 0 {
		goto be
	}
	goto ak
bg:
	I = dz
	goto bh
bi:
	ao = d + 34
	goto bj
bk:
	J = dB
	goto bl
bm:
	ap = an
	goto bn
bo:
	bC = I
	goto bp
bq:
	ar = bC
	goto br
bt:
	L = K
	goto u
bu:
	bH = (L - ao) >> 1
	goto bv
am:
	P = dS
	goto an
ao:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if dT&1 != 0 {
		goto bw
	}
bx:
	goto h
bw:
	dU = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(dU)
	goto bx
ap:
	dV = O&31 | at<<5
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(dV)
	goto h
aq:
	dX = *(*int32)(unsafe.Add(a, uint32(au)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	m.StepsLeft = b - 1
	m.T0[dY].(func(*base.Module, int32))(m, au)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn19950(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, dv, c, bg, dw, dx, dy, dz, dA, dB, dC, bh, dD, dE, dF, bi int32
	var dG, l, ap, aq, ar, as, at, dH, bj, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, bk, x, dR, au, bl, dS, av, g, dT, bm, dU, dV, dW, bn int32
	var dX, dY, dZ, bo, d0, d1, d2, d3, d4, d5, d6, bp, d7, d8, d9, bq int32
	var K, ea, e, aw, ax, ay, az, aA, eb, f, ec, ed, ee, ef, eg, eh int32
	var ei, ej, L, ek, el, br, p, bs, aB, em, N, bt, bu, en, eo, ep int32
	var eq, er, y, O, bv, es, et, bw, aC, bx, eu, by, bz, ev, bA, bB int32
	var ew, bC, bD, bE, ex, bF, ey, ez, eA, bG, eB, eC, eD, eE, aD, eF int32
	var eG, eH, bH, bI, bJ, bK, aE, bL, z, bM, t, eI, aF, eJ, eK, eL int32
	var A, bN, bO, eM, bP, bQ, eN, eO, eP, P, bR, eQ, eR, bS, aG, bT int32
	var eS, bU, bV, eT, bW, bX, eU, bY, bZ, Q, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, b0, e4, e5, b1, B, e6, e7, e8, e9, fa, aH, b2, fb int32
	var fc, fd, fe, ff, fg, aI, b3, fh, fi, fj, d, R, fk, h, j, fl int32
	var fm, b4, fn, fo, b5, fp, fq, fr, fs, ft, n, fu, fv, fw, fx, fy int32
	var i, b6, fz, aJ, r, S, b7, C, b8, fA, T, aK, fB, b9, U, aL int32
	var aM, ca, fC, fD, aN, aO, fE, V, aP, cb, cc, cd, ce, cf, cg, ch int32
	var D, ci, cj, fF, aQ, s, W, ck, E, fG, X, cl, fH, cm, Y, F int32
	var aR, aS, aT, cn, fI, fJ, aU, aV, fK, Z, co, cp, aW, cq, cr, cs int32
	var ct, cu, cv, cw, G, o, fL, fM, cx, aX, fN, cy, aa, fO, cz, aY int32
	var fP, cA, ab, aZ, cB, fQ, a0, cC, cD, cE, a1, ac, cF, fR, cG, cH int32
	var ad, a2, a3, cI, fS, cJ, cK, fT, fU, cL, cM, cN, ae, fV, fW, fX int32
	var fY, fZ, f0, u, f1, af, cO, f2, f3, cP, a4, cQ, f4, cR, cS, f5 int32
	var cT, cU, f6, cV, cW, cX, f7, cY, a5, f8, cZ, ag, f9, c0, a6, ga int32
	var c1, ah, a7, c2, gb, a8, c3, c4, c5, a9, ai, c6, gc, c7, c8, aj int32
	var ba, gd, ge, gf, gg, c9, gh, v, ak, da, gi, gj, db, bb, dc, gk int32
	var dd, de, gl, df, dg, gm, dh, di, dj, gn, dk, gp, bc, gq, gr, H int32
	var bd, gs, gt, gu, I, gv, gw, gx, dl, gy, dm, gz, dn, gA, gB, do int32
	var J, gC, gD, be, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP int32
	var w, dp, gQ, gR, gS, k, dq, al, gT, gU, dr, gV, gW, gX, ds, am int32
	var an, dt, bf, du, gY, gZ, g0, g1, q int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dB, dJ, dL, dN, d5, ed, ef, eh, en, ep, eB, eG, eN, e2, fx, fT
	_, _, _, _, _, _, _, _, _ = fV, gE, gG, gI, gK, gM, gO, gT, gV
	ao = 0
	dv = m.G0
	c = dv - 464
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = ao
	bg = 46126820
	dw = *(*int32)(unsafe.Add(a, _consts[13]))
	if dw != 0 {
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, _consts[13]))
	if dx != 0 {
		goto f
	}
	dy = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if dy == 0 {
		goto s
	}
t:
	dA = *(*int32)(unsafe.Add(a, _consts[13]))
	if dA != 0 {
		goto f
	}
	dB = 46120644
	dC = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = bg
	*(*int32)(unsafe.Add(a, _consts[16])) = dC
	*(*int32)(unsafe.Add(a, _consts[13])) = bg
f:
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	if bh == 0 {
		goto u
	}
	bi = bh
v:
	dG = m.G0
	l = dG - 208
	m.G0 = l
	ap = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+148)) = uint16(ap)
	aq = 11519572
	*(*int32)(unsafe.Add(a, uint32(l)+144)) = aq
	*(*uint16)(unsafe.Add(a, uint32(l)+84)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = aq
	*(*uint16)(unsafe.Add(a, uint32(l)+20)) = uint16(ap)
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aq
	ar = l + 144
	as = l + 80
	at = l + 16
	m.StepsLeft = b - 1
	Fn19736(m, l0, ar, as, at, l+15)
	a = m.M
	b = m.StepsLeft
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bj = Fn19857(m, bi, ar, as, at)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dJ = Fn15607(m, at)
	a = m.M
	b = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dL = Fn15607(m, as)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dN = Fn15607(m, ar)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if bj != 0 {
		goto w
	}
	bk = 0
x:
	m.G0 = l + 208
	x = bk
y:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+388))
	if dR <= 0 {
		goto z
	}
	if x != 0 {
		goto A
	}
B:
	aI = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if b3 == aI {
		q = aI
		goto b
	}
	m.StepsLeft = b - 1
	fh = Fn19851(m, b3)
	a = m.M
	b = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, fh)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	q = aI
b:
	m.G0 = c + 464
	m.StepsLeft = b
	return q
s:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	dz = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(dz)
	goto t
u:
	m.StepsLeft = b - 1
	dD = Fn19951(m, c+388)
	a = m.M
	b = m.StepsLeft
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if dD == 0 {
		x = ao
		goto y
	}
	dF = *(*int32)(unsafe.Add(a, _consts[17]))
	bi = dF
	goto v
a:
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	dP = Fn19858(m, l0, bj, c+384, c+388)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bk = dP
	goto x
j:
	dq = 0
	if base.B2i32(l1 == dq)|base.B2i32(k == dq) != 0 {
		q = k
		goto b
	}
	al = k + 4
	m.StepsLeft = b - 1
	gT = Fn15613(m, al, l1)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	dr = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(dr)
	m.StepsLeft = b - 1
	gV = Fn15588(m, al, c+4, dr, 1)
	a = m.M
	b = m.StepsLeft
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	am = base.I32_extend16_s(ds)
	if am < 0 {
		goto C
	}
	an = am >> 5
D:
	dt = 1
	bf = an - dt
	du = 0
	if bf|base.B2i32(ds&dt == du) == du {
		goto E
	}
	if an == 0 {
		q = k
		goto b
	}
	if an <= 1024 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bf
	g1 = am | 65504
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(g1)
	q = k
	goto b
G:
	d = *(*int32)(unsafe.Add(a, uint32(c)+384))
	R = 0
	fk = m.G0
	h = fk - 160
	m.G0 = h
	j = c + 388
	fl = *(*int32)(unsafe.Add(a, uint32(j)))
	if R < fl {
		w = R
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)+144))
	switch fm {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
		w = R
	}
d:
	m.G0 = h + 160
	dp = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if dp != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	k = w
	goto j
z:
	au = x
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if bl == 0 {
		k = au
		goto j
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bl)+144))
	if dS != 2 {
		goto G
	}
	av = c + 388
	m.StepsLeft = b - 1
	g = Fn19835(m, c+4, av)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+384))
	dU = *(*int32)(unsafe.Add(a, uint32(av)))
	if dU <= 0 {
		goto N
	}
O:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if bn != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = 0
	bo = 46126820
	d0 = *(*int32)(unsafe.Add(a, _consts[13]))
	if d0 != 0 {
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[13]))
	if d1 != 0 {
		goto g
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if d2 == 0 {
		goto R
	}
S:
	d4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if d4 != 0 {
		goto g
	}
	d5 = 46120644
	d6 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = bo
	*(*int32)(unsafe.Add(a, _consts[16])) = d6
	*(*int32)(unsafe.Add(a, _consts[13])) = bo
g:
	bp = *(*int32)(unsafe.Add(a, _consts[17]))
	if bp == 0 {
		goto T
	}
	bq = bp
U:
	K = c + 388
	ea = m.G0
	e = ea - 208
	m.G0 = e
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+148)) = uint16(aw)
	ax = 11519572
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = ax
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = ax
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax
	ay = e + 144
	az = e + 80
	aA = e + 16
	m.StepsLeft = b - 1
	Fn19736(m, l0, ay, az, aA, e+15)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn19857(m, bq, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ed = Fn15607(m, aA)
	a = m.M
	b = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ef = Fn15607(m, az)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eh = Fn15607(m, ay)
	a = m.M
	b = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if f != 0 {
		goto V
	}
	b1 = 0
W:
	m.G0 = e + 208
	B = b1
X:
	m.StepsLeft = b - 1
	Fn19836(m, g)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+388))
	if e7 <= 0 {
		au = B
		goto M
	}
	if B != 0 {
		goto Y
	}
Z:
	aH = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+384))
	if b2 == aH {
		q = aH
		goto b
	}
	m.StepsLeft = b - 1
	fb = Fn19851(m, b2)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, fb)
	a = m.M
	b = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	q = aH
	goto b
N:
	dV = *(*int32)(unsafe.Add(a, uint32(bm)+140))
	m.StepsLeft = b - 1
	Fn19837(m, g, bm+68, dV, c+392, av)
	a = m.M
	b = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto O
P:
	m.StepsLeft = b - 1
	dX = Fn19851(m, bn)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, dX)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn15514(m, 28, 9958)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(d3)
	goto S
T:
	m.StepsLeft = b - 1
	d7 = Fn19951(m, c+388)
	a = m.M
	b = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		B = au
		goto X
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[17]))
	bq = d9
	goto U
V:
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 < uint32(ej) {
		goto e
	}
	L = g + 28
	ek = *(*int32)(unsafe.Add(a, uint32(g)+32))
	switch ek {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = 5
	eE = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = eE
	m.StepsLeft = b - 1
	aD = Fn15493(m, 24)
	a = m.M
	b = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if aD != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = aD
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(f)+8)))
	if bH&1 != 0 {
		goto ae
	}
	bI = bH & 30
af:
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bI)
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bK < bJ {
		goto ag
	}
	aE = bK
ah:
	if aE <= 0 {
		goto e
	}
	bL = 4
	z = g + bL
	bM = f + bL
	t = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if eI <= t {
		goto l
	}
	aF = 0
	if t < aF {
		A = aF
		goto m
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if eJ <= t {
		A = aF
		goto m
	}
	eK = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(eK+t<<2)))
	A = eL
m:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(A)+4)))
	if uint32(bN) < 32 {
		goto l
	}
	bO = 0
	eM = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bP = base.I32_extend16_s(bN)
	if bP < bO {
		goto aj
	}
	bQ = bP >> 5
ak:
	m.StepsLeft = b - 1
	eN = Fn15645(m, bM, A, bO, bQ)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
l:
	eP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eP != 0 {
		goto al
	}
am:
	b0 = t + 1
	if aE != b0 {
		t = b0
		goto ai
	}
e:
	m.StepsLeft = b - 1
	e4 = Fn19858(m, l0, f, c+384, K)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	b1 = e4
	goto W
ab:
	ex = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ex != 0 {
		goto k
	}
	bF = 0
	ey = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ey <= bF {
		bG = bF
		goto an
	}
	ez = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(ez+0)))
	bG = eA
an:
	m.StepsLeft = b - 1
	eB = Fn15613(m, f+4, bG)
	a = m.M
	b = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 6
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = eD
	goto e
aa:
	el = *(*int32)(unsafe.Add(a, uint32(g)+8))
	switch el {
	case 0:
		goto ao
	case 1:
	default:
		goto k
	}
	y = g + 4
	O = 0
	bv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if O < bv {
		goto ap
	}
	bE = O
aq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bE
	goto e
ao:
	*(*int32)(unsafe.Add(a, uint32(f))) = 6
	br = 0
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = br
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 43799660
	p = e + 144
	bs = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(bs)
	*(*int32)(unsafe.Add(a, uint32(p))) = 11519572
	aB = *(*int32)(unsafe.Add(a, uint32(e+bs)))
	if aB == br {
		goto ar
	}
	m.StepsLeft = b - 1
	N = Fn15534(m, aB)
	a = m.M
	b = m.StepsLeft
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if N <= 1023 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = N
	bu = bt | -32
at:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aB
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(bu)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = N + 1
au:
	m.StepsLeft = b - 1
	en = Fn15615(m, f+4, p)
	a = m.M
	b = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ep = Fn15607(m, p)
	a = m.M
	b = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = er
	goto e
ar:
	em = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(em)
	goto au
as:
	bu = bt&31 | N<<5
	goto at
ap:
	es = *(*int32)(unsafe.Add(a, uint32(y)+12))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bw = bv - 1
	if bw != 0 {
		goto av
	}
	bD = bw
aw:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bD
	bE = et
	goto aq
av:
	aC = O
	bx = O
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = *(*int32)(unsafe.Add(a, uint32(y)+12))
	by = eu + aC
	bz = 4
	ev = *(*int32)(unsafe.Add(a, uint32(by+bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ev
	bA = 1
	bB = bx + bA
	ew = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bC = ew - bA
	if bB < bC {
		aC = aC + bz
		bx = bB
		goto ax
	}
	bD = bC
	goto aw
ac:
	m.StepsLeft = b - 1
	eG = Fn15743(m, aD, K)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto ad
ae:
	bI = 2
	goto af
ag:
	aE = bJ
	goto ah
aj:
	bQ = eM
	goto ak
al:
	P = 0
	bR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if P < bR {
		goto ay
	}
	Q = P
az:
	eV = *(*int32)(unsafe.Add(a, uint32(f)+76))
	m.StepsLeft = b - 1
	Fn15752(m, eV, Q, K)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if Q == 0 {
		goto n
	}
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	if eX <= 0 {
		goto n
	}
	m.StepsLeft = b - 1
	eY = Fn19761(m, Q)
	a = m.M
	b = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, eY)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
n:
	e1 = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+144)) = uint16(e1)
	m.StepsLeft = b - 1
	e2 = Fn15588(m, bM, e+144, 0, 1)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto am
ay:
	eQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bS = bR - 1
	if bS != 0 {
		goto aA
	}
	bZ = bS
aB:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bZ
	Q = eR
	goto az
aA:
	aG = P
	bT = P
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bU = eS + aG
	bV = 4
	eT = *(*int32)(unsafe.Add(a, uint32(bU+bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = eT
	bW = 1
	bX = bT + bW
	eU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bY = eU - bW
	if bX < bY {
		aG = aG + bV
		bT = bX
		goto aC
	}
	bZ = bY
	goto aB
Y:
	e8 = *(*int32)(unsafe.Add(a, uint32(B)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	m.StepsLeft = b - 1
	m.T0[e9].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto Z
A:
	fe = *(*int32)(unsafe.Add(a, uint32(x)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	m.StepsLeft = b - 1
	m.T0[ff].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	goto B
J:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	fs = *(*int32)(unsafe.Add(a, uint32(d)+132))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	n = h + 96
	fu = 65535
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(fu)
	fv = 34
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(fv)
	*(*int32)(unsafe.Add(a, uint32(n))) = 11519572
	fw = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(fw)
	m.StepsLeft = b - 1
	fx = Fn15588(m, n, h+8, 0, 1)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	i = d + 68
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if b6&1 != 0 {
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aJ = base.I32_extend16_s(b6)
	if aJ < 0 {
		goto aD
	}
	r = aJ >> 5
aE:
	if r < 0 {
		goto c
	}
	S = r >> 31 & r
	b7 = r - S
	if uint32(r) < uint32(b7) {
		goto aF
	}
	C = b7
aG:
	if C == 0 {
		goto c
	}
	b8 = h + 102
	fA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aJ&2 != 0 {
		goto aH
	}
	T = fA
aI:
	aK = 0
	fB = *(*int32)(unsafe.Add(a, uint32(d)+76))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	if b9 < aK {
		goto aJ
	}
	U = b9 >> 5
aK:
	aL = 0
	aM = -1
	if base.B2i32(T == aL)|(base.B2i32(C == aL)|base.B2i32(S < aL)) != 0 {
		D = aM
		goto h
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if ca&1 != 0 {
		D = aM
		goto h
	}
	if C < 0 {
		goto aL
	}
aM:
	fD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aN = base.I32_extend16_s(ca)
	if aN&2 != 0 {
		goto aN
	}
	aO = fD
aO:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aN < 0 {
		goto aP
	}
	V = aN >> 5
aQ:
	if aK < V {
		goto aR
	}
	aP = V
aS:
	cb = V - aP
	if U < cb {
		goto aT
	}
	cc = cb
aU:
	cd = 0
	if cd <= U {
		goto aV
	}
	ce = cd
aW:
	cf = 1
	m.StepsLeft = b - 1
	cg = Fn15532(m, aO+aP<<1, ce, T+S<<(uint(cf)%32), C)
	a = m.M
	b = m.StepsLeft
	if cg != 0 {
		goto aX
	}
	ch = -1
aY:
	D = ch
h:
	if D < 0 {
		goto c
	}
	ci = D
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if cj&1 != 0 {
		goto c
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = base.I32_extend16_s(cj)
	if aQ < 0 {
		goto a0
	}
	s = aQ >> 5
a1:
	if s < 0 {
		goto c
	}
	W = s >> 31 & s
	ck = s - W
	if uint32(s) < uint32(ck) {
		goto a2
	}
	E = ck
a3:
	if E == 0 {
		goto c
	}
	fG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aQ&2 != 0 {
		goto a4
	}
	X = fG
a5:
	cl = ci + 1
	fH = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	if cm < 0 {
		goto a6
	}
	Y = cm >> 5
a7:
	if cl < Y {
		goto a8
	}
	F = Y
a9:
	aR = Y - F
	aS = 0
	aT = -1
	if base.B2i32(X == aS)|(base.B2i32(E == aS)|base.B2i32(W < aS)) != 0 {
		G = aT
		goto i
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cn&1 != 0 {
		G = aT
		goto i
	}
	if E < 0 {
		goto ba
	}
bb:
	fJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aU = base.I32_extend16_s(cn)
	if aU&2 != 0 {
		goto bc
	}
	aV = fJ
bd:
	fK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aU < 0 {
		goto be
	}
	Z = aU >> 5
bf:
	if F < Z {
		goto bg
	}
	co = Z
bh:
	cp = 0
	if cp <= F {
		goto bi
	}
	aW = cp
bj:
	cq = Z - aW
	if aR < cq {
		goto bk
	}
	cr = cq
bl:
	cs = 0
	if cs <= aR {
		goto bm
	}
	ct = cs
bn:
	cu = 1
	m.StepsLeft = b - 1
	cv = Fn15532(m, aV+aW<<1, ct, X+W<<(uint(cu)%32), E)
	a = m.M
	b = m.StepsLeft
	if cv != 0 {
		goto bo
	}
	cw = -1
bp:
	G = cw
i:
	if 0 <= G {
		ci = G
		goto aZ
	}
c:
	m.StepsLeft = b - 1
	o = Fn15746(m, h+72, 10034, 0, j)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(fM)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 11519572
	cx = 65535
	aX = 0
	fN = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cy = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	if cy < aX {
		goto bq
	}
	aa = cy >> 5
br:
	fO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cz&2 != 0 {
		goto bs
	}
	aY = fO
bt:
	fP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cA = base.I32_extend16_s(cz)
	if cA < 0 {
		goto bu
	}
	ab = cA >> 5
bv:
	if aX < ab {
		goto bw
	}
	aZ = ab
bx:
	cB = 0
	fQ = m.G0
	a0 = fQ - 16
	m.G0 = a0
	*(*uint16)(unsafe.Add(a, uint32(a0)+14)) = uint16(cx)
	cC = ab - aZ
	if aa < cC {
		goto by
	}
	cD = cC
bz:
	cE = 0
	if cE <= aa {
		goto bA
	}
	a1 = cE
bB:
	if a1 <= 0 {
		ad = cB
		goto o
	}
	ac = aY + aZ<<1
	cF = a1 << 1
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if cx == fR {
		goto bD
	}
	cG = 2
	cH = cF - cG
	if cH != 0 {
		ac = ac + cG
		cF = cH
		goto bC
	}
	ad = cB
o:
	m.G0 = a0 + 16
	if ad != 0 {
		goto bE
	}
	a2 = -1
bF:
	if 0 <= a2 {
		goto bG
	}
bH:
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+72)))
	if 32 <= uint32(gd) {
		goto bI
	}
bJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+132))
	gh = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if gh != 0 {
		goto bK
	}
bL:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bc
	gq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < gq {
		goto bM
	}
	m.StepsLeft = b - 1
	dm = Fn15493(m, 88)
	a = m.M
	b = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if dm == 0 {
		goto bN
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if dn != 0 {
		goto bO
	}
	do = 0
bP:
	m.StepsLeft = b - 1
	J = Fn19934(m, dm, d+4, do)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+84)) = ft
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = 43798192
	m.StepsLeft = b - 1
	Fn19740(m, J, o, j)
	a = m.M
	b = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	be = J
p:
	m.StepsLeft = b - 1
	gE = Fn15607(m, h+8)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gG = Fn15747(m, o)
	a = m.M
	b = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gI = Fn15607(m, n)
	a = m.M
	b = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	w = be
	goto d
H:
	m.StepsLeft = b - 1
	b4 = Fn19948(m, d+68, 0, j)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < fo {
		w = R
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if b5 != 0 {
		goto bQ
	}
bR:
	w = b4
	goto d
bQ:
	m.StepsLeft = b - 1
	fp = Fn16083(m, b5)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn19937(m, b4, fp)
	a = m.M
	b = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto bR
aD:
	r = fz
	goto aE
aF:
	C = r
	goto aG
aH:
	T = b8
	goto aI
aJ:
	U = fB
	goto aK
aL:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(T+S<<1))))
	if fC == 0 {
		D = aM
		goto h
	}
	goto aM
aN:
	aO = d + 74
	goto aO
aP:
	V = fE
	goto aQ
aR:
	aP = aK
	goto aS
aT:
	cc = U
	goto aU
aV:
	ce = cc
	goto aW
aX:
	ch = (cg - aO) >> (uint(cf) % 32)
	goto aY
a0:
	s = fF
	goto a1
a2:
	E = s
	goto a3
a4:
	X = b8
	goto a5
a6:
	Y = fH
	goto a7
a8:
	F = cl
	goto a9
ba:
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(X+W<<1))))
	if fI == 0 {
		G = aT
		goto i
	}
	goto bb
bc:
	aV = d + 74
	goto bd
be:
	Z = fK
	goto bf
bg:
	co = F
	goto bh
bi:
	aW = co
	goto bj
bk:
	cr = aR
	goto bl
bm:
	ct = cr
	goto bn
bo:
	cw = (cv - aV) >> (uint(cu) % 32)
	goto bp
bq:
	aa = fN
	goto br
bs:
	aY = d + 74
	goto bt
bu:
	ab = fP
	goto bv
bw:
	aZ = aX
	goto bx
by:
	cD = aa
	goto bz
bA:
	a1 = cD
	goto bB
bD:
	ad = ac
	goto o
bE:
	a2 = (ad - aY) >> 1
	goto bF
bG:
	a3 = a2
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 0
	fS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(h)+12)))
	if cJ < cI {
		goto bT
	}
	cK = cJ >> 5
bU:
	m.StepsLeft = b - 1
	fT = Fn15643(m, h+8, cI, cK, i, 0, a3)
	a = m.M
	b = m.StepsLeft
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cL = a3 + 1
	if cL == 2147483647 {
		goto bV
	}
	ae = 0
	m.StepsLeft = b - 1
	fV = Fn15604(m, i, ae, cL, ae, ae, ae)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
bW:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	if 32 <= uint32(fX) {
		goto bX
	}
bY:
	u = *(*int32)(unsafe.Add(a, uint32(d)+132))
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if f1 != 0 {
		goto bZ
	}
b0:
	cY = 65535
	a5 = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cZ = int32(*(*int16)(unsafe.Add(a, uint32(d)+72)))
	if cZ < a5 {
		goto b1
	}
	ag = cZ >> 5
b2:
	f9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if c0&2 != 0 {
		goto b3
	}
	a6 = f9
b4:
	ga = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c1 = base.I32_extend16_s(c0)
	if c1 < 0 {
		goto b5
	}
	ah = c1 >> 5
b6:
	if a5 < ah {
		goto b7
	}
	a7 = ah
b8:
	c2 = 0
	gb = m.G0
	a8 = gb - 16
	m.G0 = a8
	*(*uint16)(unsafe.Add(a, uint32(a8)+14)) = uint16(cY)
	c3 = ah - a7
	if ag < c3 {
		goto b9
	}
	c4 = c3
ca:
	c5 = 0
	if c5 <= ag {
		goto cb
	}
	a9 = c5
cc:
	if a9 <= 0 {
		aj = c2
		goto q
	}
	ai = a6 + a7<<1
	c6 = a9 << 1
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if cY == gc {
		goto ce
	}
	c7 = 2
	c8 = c6 - c7
	if c8 != 0 {
		ai = ai + c7
		c6 = c8
		goto cd
	}
	aj = c2
q:
	m.G0 = a8 + 16
	if aj != 0 {
		goto cf
	}
	ba = -1
cg:
	if 0 <= ba {
		a3 = ba
		goto bS
	}
	goto bH
bT:
	cK = fS
	goto bU
bV:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+72)))
	if cM&1 != 0 {
		goto ch
	}
	cN = cM & 30
ci:
	*(*uint16)(unsafe.Add(a, uint32(d)+72)) = uint16(cN)
	goto bW
ch:
	cN = 2
	goto ci
bX:
	m.StepsLeft = b - 1
	fY = Fn19948(m, h+8, 0, j)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15753(m, o, fY, j)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto bY
bZ:
	af = 0
	cO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if af < cO {
		goto cj
	}
	cX = af
ck:
	m.StepsLeft = b - 1
	Fn15753(m, o, cX, j)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto b0
cj:
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	cP = cO - 1
	if cP != 0 {
		goto cl
	}
	cW = cP
cm:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = cW
	cX = f3
	goto ck
cl:
	a4 = af
	cQ = af
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cR = f4 + a4
	cS = 4
	f5 = *(*int32)(unsafe.Add(a, uint32(cR+cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = f5
	cT = 1
	cU = cQ + cT
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cV = f6 - cT
	if cU < cV {
		a4 = a4 + cS
		cQ = cU
		goto cn
	}
	cW = cV
	goto cm
b1:
	ag = f8
	goto b2
b3:
	a6 = d + 74
	goto b4
b5:
	ah = ga
	goto b6
b7:
	a7 = a5
	goto b8
b9:
	c4 = ag
	goto ca
cb:
	a9 = c4
	goto cc
ce:
	aj = ai
	goto q
cf:
	ba = (aj - a6) >> 1
	goto cg
bI:
	m.StepsLeft = b - 1
	ge = Fn19948(m, i, 0, j)
	a = m.M
	b = m.StepsLeft
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15753(m, o, ge, j)
	a = m.M
	b = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	goto bJ
bK:
	v = c9
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = 0
	da = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ak < da {
		goto cp
	}
	dj = ak
cq:
	m.StepsLeft = b - 1
	Fn15753(m, o, dj, j)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+132))
	gp = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if gp != 0 {
		v = dk
		goto co
	}
	goto bL
cp:
	gi = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	db = da - 1
	if db != 0 {
		goto cr
	}
	di = db
cs:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = di
	dj = gj
	goto cq
cr:
	bb = ak
	dc = ak
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dd = gk + bb
	de = 4
	gl = *(*int32)(unsafe.Add(a, uint32(dd+de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = gl
	df = 1
	dg = dc + df
	gm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dh = gm - df
	if dg < dh {
		bb = bb + de
		dc = dg
		goto ct
	}
	di = dh
	goto cs
bN:
	*(*int32)(unsafe.Add(a, uint32(j))) = 7
	m.StepsLeft = b - 1
	gK = Fn15607(m, h+8)
	a = m.M
	b = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gM = Fn15747(m, o)
	a = m.M
	b = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gO = Fn15607(m, n)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	w = 0
	goto d
bM:
	gr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if gr <= 0 {
		be = bc
		goto p
	}
	H = 0
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 0
	if H < bd {
		I = bd
		goto r
	}
	gs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if gs <= H {
		I = bd
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+H<<2)))
	I = gu
r:
	if I != 0 {
		goto cv
	}
cw:
	dl = H + 1
	gy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dl < gy {
		H = dl
		goto cu
	}
	be = bc
	goto p
cv:
	gv = *(*int32)(unsafe.Add(a, uint32(I)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+4))
	m.StepsLeft = b - 1
	m.T0[gw].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto cw
bO:
	m.StepsLeft = b - 1
	gA = Fn16083(m, dn)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	do = gA
	goto bP
K:
	m.StepsLeft = b - 1
	gQ = Fn19851(m, dp)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn15508(m, gQ)
	a = m.M
	b = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto L
C:
	an = gX
	goto D
E:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if gY&1 != 0 {
		goto cx
	}
cy:
	q = k
	goto b
cx:
	gZ = 2
	*(*uint16)(unsafe.Add(a, uint32(al)+4)) = uint16(gZ)
	goto cy
F:
	g0 = am&31 | bf<<5
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(g0)
	q = k
	goto b
}
