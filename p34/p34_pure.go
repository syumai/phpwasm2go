package p34

import (
	base "github.com/syumai/phpwasm2go/base"
	_ "github.com/syumai/phpwasm2go/p28"
	"unsafe"
)

func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c8, f, c9, hn, ho, c, hp, d, h, e, w, hq, bs, hr, da, hs int32
	var ht, db, dc, hu, I, hv, bt, hw, hx, x, hy, hz, hA, dd, hB, de int32
	var hC, df, dg, ax, hD, hE, J, aa, bu, hF, hG, hH, dh, hI, di, hJ int32
	var dj, dk, ay, hK, hL, K, dl, hM, hN, dm, dn, hO, bv, az, hP, hQ int32
	var do, dp, hR, dq, dr, hS, hT, ds, bw, hU, dt, du, hV, bx, dv, hW int32
	var hX, hY, hZ, h0, by, h1, dw, i, bz, bA, C, D, dx, bB, dy, dz int32
	var h2, bC, bD, h3, bE, h4, h5, bF, bG, dA, h6, q, h7, u, h8, h9 int32
	var ia, dB, ib, dC, bH, dD, bI, L, ic, id, bJ, ie, ig, ih, E, aA int32
	var ii, dE, dF, bK, bL, dG, dH, ij, ik, dI, aB, dJ, aC, dK, ab, il int32
	var dL, dM, bM, bN, dN, dO, im, in, dP, aD, dQ, aE, dR, dS, ac, io int32
	var ip, iq, ir, bO, is, it, dT, iu, iv, iw, dU, ix, iy, dV, iz, dW int32
	var dX, iA, iB, bP, iC, iD, iE, bQ, iF, iG, iH, iI, iJ, iK, dY, iL int32
	var N, iM, dZ, d0, bR, bS, d1, d2, iN, iO, d3, aF, d4, aG, d5, iP int32
	var iQ, iR, d6, d7, iS, iT, iU, iV, ad, ae, iW, d8, iX, iY, d9, aH int32
	var s, j, iZ, ea, i0, bT, bU, eb, ec, ed, bV, ee, ef, eg, eh, i1 int32
	var i2, bW, bX, i3, ei, bY, ej, aI, aJ, i4, ek, i5, i6, el, bZ, em int32
	var b0, b1, b2, en, i7, eo, y, aK, i8, ep, eq, b3, b4, er, es, i9 int32
	var ja, et, aL, eu, aM, ev, ew, ex, jb, jc, b5, b6, jd, ey, b7, ez int32
	var aN, aO, je, eA, jf, jg, eB, b8, eC, b9, ca, cb, jh, ji, O, aP int32
	var eD, cc, jj, jk, jl, eE, eF, eG, jm, af, jn, eH, eI, eJ, aQ, ag int32
	var eK, jo, eL, jp, cd, eM, ah, eN, jq, jr, js, jt, ai, ju, jv, P int32
	var jw, eO, eP, ce, cf, eQ, eR, jx, jy, eS, aR, eT, aS, eU, jz, cg int32
	var jA, eV, jB, jC, jD, jE, aT, jF, aU, jG, ch, Q, jH, jI, ci, jJ int32
	var jK, jL, R, aV, aj, jM, eW, eX, cj, ck, eY, eZ, jN, jO, e0, aW int32
	var e1, aX, e2, e3, z, aY, cl, S, aZ, jP, jQ, e4, e5, jR, jS, jT int32
	var jU, jV, e6, e7, jW, jX, cm, e8, jY, ak, jZ, e9, fa, fb, a0, al int32
	var fc, j0, fd, j1, fe, j2, j3, ff, fg, fh, j4, j5, j6, j7, fi, fj int32
	var j8, j9, ka, fk, kb, fl, fm, kc, kd, fn, ke, kf, o, kg, kh, fo int32
	var ki, kj, kk, fp, kl, fq, km, fr, kn, k, F, fs, G, ft, cn, fu int32
	var fv, ko, co, cp, kp, cq, kq, kr, cr, cs, fw, ks, r, fx, kt, v int32
	var ku, kv, kw, fy, kx, fz, ct, fA, cu, T, ky, kz, cv, kA, kB, kC int32
	var H, a1, kD, fB, fC, cw, cx, fD, fE, kE, kF, fF, a2, fG, a3, fH int32
	var am, kG, fI, fJ, cy, cz, fK, fL, kH, kI, fM, a4, fN, a5, fO, fP int32
	var an, kJ, kK, kL, kM, cA, kN, kO, fQ, kP, kQ, kR, fR, kS, kT, kU int32
	var kV, fS, kW, U, kX, fT, fU, cB, cC, fV, fW, kY, kZ, fX, a6, fY int32
	var a7, fZ, k0, k1, k2, f0, f1, k3, k4, k5, k6, ao, ap, k7, f2, k8 int32
	var k9, f3, t, a8, l, la, f4, lb, cD, cE, f5, f6, f7, cF, f8, f9 int32
	var ga, gb, lc, ld, cG, cH, le, gc, cI, gd, a9, ba, lf, ge, lg, lh int32
	var gf, cJ, gg, cK, cL, cM, gh, li, gi, A, bb, lj, gj, gk, cN, cO int32
	var gl, gm, lk, ll, gn, bc, gp, bd, gq, gr, gs, lm, ln, cP, cQ, lo int32
	var gt, cR, gu, be, bf, lp, gv, lq, lr, gw, cS, gx, cT, cU, cV, ls int32
	var lt, V, bg, gy, cW, lu, lv, lw, gz, gA, gB, lx, aq, ly, gC, gD int32
	var gE, bh, ar, gF, lz, gG, lA, cX, gH, as, gI, lB, lC, lD, lE, at int32
	var lF, lG, W, lH, gJ, gK, cY, cZ, gL, gM, lI, lJ, gN, bi, gO, bj int32
	var gP, lK, c0, lL, gQ, lM, lN, lO, lP, bk, lQ, bl, lR, c1, X, lS int32
	var lT, c2, lU, lV, lW, Y, bm, au, lX, gR, gS, c3, c4, gT, gU, lY int32
	var lZ, gV, bn, gW, bo, gX, gY, B, bp, c5, Z, bq, l6, l7, gZ, g0 int32
	var l8, l9, ma, mb, mc, g1, g2, md, me, c6, g3, mf, av, mg, g4, g5 int32
	var g6, br, aw, g7, mh, g8, mi, g9, mj, mk, ha, hb, hc, ml, mm, mn int32
	var mo, hd, he, mp, mq, mr, hf, ms, c7, hg, mt, mu, hh, mv, mw, p int32
	var mx, my, hi, mz, mA, mB, hj, mC, hk, mD, hl, mE, g, mF, n, mG int32
	var mH int32
	var hm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ix, iS, i1, jb, jR, jW, j8, kc, ke, kS, k3, lc, lm, l8, md, mp
	_, _ = mt, mv
	c8 = 57623824
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(c8)))
	if f == 0 {
		goto S
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c9 != 0 {
		goto aL
	}
aM:
	c8 = f + 32
	goto aK
aN:
	ho = m.G0
	c = ho - 272
	m.G0 = c
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+247)) = uint8(hp)
	if l5 != 0 {
		goto aO
	}
aP:
	if l4 != 0 {
		goto aQ
	}
	d = c + 248
aR:
	hm = 0
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = hm
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = hm
	h = d + 12
	e = d + 4
	w = l0
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	switch hq - 6 {
	case 0:
		goto aT
	case 1:
		goto aU
	case 2:
		goto aV
	default:
	case 4:
		goto aW
	}
	bQ = 0
	if l5 == bQ {
		n = bQ
		goto c
	}
	m.StepsLeft = b - 1
	iF = Fn5043(m, 8602648)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = iF
	n = bQ
c:
	m.G0 = c + 272
	if l3 != 0 {
		goto aX
	}
aY:
	m.StepsLeft = b
	return n
S:
	goto aN
aL:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	if hn != 1 {
		goto S
	}
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto aP
aQ:
	d = l4
	goto aR
b:
	if d != c+248 {
		n = g
		goto c
	}
	m.StepsLeft = b - 1
	Fn729(m, d)
	a = m.M
	b = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	n = g
	goto c
T:
	m.StepsLeft = b - 1
	l = Fn4785(m, t, 0)
	a = m.M
	b = m.StepsLeft
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if a8&1 == 0 {
		goto u
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if f4 == 0 {
		goto u
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if lb != 11 {
		goto u
	}
	cD = l + 16
	cE = 8459691
	f5 = 11
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if f6 == f7 {
		goto a0
	}
	f9 = f6 - f7
a1:
	if f9 == 0 {
		goto a2
	}
u:
	ga = f3 + 44
	gb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gb == 0 {
		goto a3
	}
	cG = gb
a4:
	cH = *(*int32)(unsafe.Add(a, uint32(ga)+16))
	le = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(cH+(le|cG)<<2)))
	if gc == -1 {
		goto U
	}
	cI = gc + cH
	gd = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	if gd == l {
		cK = cI
		goto V
	}
	a9 = cI
	ba = gd
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lf = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if base.B2i32(ba == 0)|base.B2i32(lf != cG) != 0 {
		goto W
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	lg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ge != lg {
		goto W
	}
	m.StepsLeft = b - 1
	lh = Fn24543(m, ba+16, l+16, ge)
	a = m.M
	b = m.StepsLeft
	if lh == 0 {
		cK = a9
		goto V
	}
W:
	gf = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	if gf == -1 {
		goto U
	}
	cJ = gf + cH
	gg = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if gg != l {
		a9 = cJ
		ba = gg
		goto a5
	}
	cK = cJ
V:
	cL = cK
a6:
	if cL == 0 {
		goto X
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cM
	gh = 0
	li = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+4)))
	if (base.B2i32(f == gh)|base.B2i32(li&8 == gh)|a8)&1 != 0 {
		goto h
	}
	gi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gi == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	if A == 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	if A != bb {
		goto a7
	}
a8:
	gr = A + 44
	gs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gs == 0 {
		goto a9
	}
	cP = gs
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(gr)+16))
	lo = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(cQ+(lo|cP)<<2)))
	if gt == -1 {
		goto Y
	}
	cR = gt + cQ
	gu = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	if gu == l {
		cT = cR
		goto Z
	}
	be = cR
	bf = gu
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lp = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if base.B2i32(bf == 0)|base.B2i32(lp != cP) != 0 {
		goto aa
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if gv != lq {
		goto aa
	}
	m.StepsLeft = b - 1
	lr = Fn24543(m, bf+16, l+16, gv)
	a = m.M
	b = m.StepsLeft
	if lr == 0 {
		cT = be
		goto Z
	}
aa:
	gw = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if gw == -1 {
		goto Y
	}
	cS = gw + cQ
	gx = *(*int32)(unsafe.Add(a, uint32(cS)+20))
	if gx != l {
		be = cS
		bf = gx
		goto bb
	}
	cT = cS
Z:
	cU = cT
bc:
	if cU == 0 {
		goto h
	}
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+4)))
	if ls&4 == 0 {
		goto h
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if lt != A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cV
h:
	V = 0
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	gy = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if gy&1 != 0 {
		B = V
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if cW == 0 {
		B = V
		goto f
	}
	lu = *(*int32)(unsafe.Add(a, uint32(h)))
	if lu != 0 {
		goto bd
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cW)+220))
	if lw == 0 {
		B = V
		goto f
	}
be:
	gz = 0
	if f == gz {
		aq = gz
		goto ab
	}
	gA = 0
	gB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if gB == gA {
		aq = gA
		goto ab
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	aq = lx
ab:
	ly = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	if aq == ly {
		B = V
		goto f
	}
	if gy&4 != 0 {
		goto X
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	if gC != 0 {
		goto bf
	}
	gD = bg
bg:
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	bh = gE
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bh == 0 {
		goto bi
	}
	if aq != bh {
		goto bj
	}
	gG = 1
bk:
	if gG != 0 {
		B = V
		goto f
	}
X:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cX
	gH = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(gH == cX)|base.B2i32(as != k) == cX {
		goto bl
	}
	if as == 0 {
		goto j
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(as)+260))
	if gQ != 0 {
		goto bm
	}
	m.StepsLeft = b - 1
	lO = Fn4484(m, as, t, 0)
	a = m.M
	b = m.StepsLeft
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	bk = lO
bn:
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk == 0 {
		goto j
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+6)))
	if lQ&4 == 0 {
		goto ac
	}
	bl = 1
	lR = *(*int32)(unsafe.Add(a, uint32(h)))
	if lR != 0 {
		p = bl
		goto d
	}
	c1 = 0
	X = f
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 0 {
		Y = c1
		goto l
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(X)+24)))
	if lS == 8 {
		goto bp
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if c2 != 0 {
		goto bq
	}
br:
	lW = *(*int32)(unsafe.Add(a, uint32(X)+32))
	X = lW
	goto bo
v:
	ao = ft - cr - 2
	m.StepsLeft = b - 1
	ap = Fn5034(m, ao&-8+24)
	a = m.M
	b = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ap))) = 94489280513
	f2 = ap + 16
	if ao != 0 {
		goto bs
	}
bt:
	k8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+f2))) = uint8(k8)
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	f3 = U
	t = ap
	a8 = k9
	goto T
ad:
	if fx != 0 {
		goto v
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k5
	m.StepsLeft = b - 1
	Fn4519(m, 8192, 8770293, c+80)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	goto v
bu:
	k0 = *(*int32)(unsafe.Add(a, uint32(e)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f0 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = k2 + f0
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = k1 + f0
	f1 = 0
	m.StepsLeft = b - 1
	k3 = Fn4500(m, l5, f1, 8520834, c+96)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	g = f1
	goto b
m:
	g = 0
	goto b
ae:
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = fs
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(fs)
	G = F + 16
	ft = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cn = ft
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cn == 0 {
		goto bw
	}
	fu = cn - 1
	fv = fu + G
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	if ko != 58 {
		cn = fu
		goto bv
	}
	co = fv
bx:
	if uint32(co) <= uint32(G) {
		goto af
	}
	cp = co - 1
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if kp != 58 {
		goto af
	}
	if cp == G {
		goto by
	}
	cr = cp - G
	if k != 0 {
		r = k
		goto w
	}
	cs = 0
	if f == cs {
		r = cs
		goto w
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fw == 0 {
		r = cs
		goto w
	}
	ks = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	r = ks
w:
	fx = l2 & 2
	kt = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	v = m.T0[kt].(func(*base.Module, int32, int32, int32) int32)(m, G, cr, 0)
	a = m.M
	b = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if kv&32 == 0 {
		goto x
	}
	kw = *(*int32)(unsafe.Add(a, _consts[1]))
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(kw) <= uint32(int32(uint32(fy-1)>>2)) {
		goto x
	}
	kx = *(*int32)(unsafe.Add(a, _consts[2]))
	fz = *(*int32)(unsafe.Add(a, uint32(kx+fy)))
	if fz == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fz
	ct = *(*int32)(unsafe.Add(a, uint32(h)))
	fA = 0
	if ct|base.B2i32(r == fA) == fA {
		goto bz
	}
	if ct != 0 {
		goto bA
	}
	fP = e
bB:
	an = fP
n:
	kJ = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kJ
	kK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(kK)
bC:
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if kU&64 != 0 {
		goto ag
	}
	kV = *(*int32)(unsafe.Add(a, uint32(v)))
	fS = kV - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fS
	if fS != 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn4986(m, v)
	a = m.M
	b = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
ag:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		goto v
	}
	if U == k {
		goto ad
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if kX&1 != 0 {
		goto bD
	}
	fX = k
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(fX)+8))
	fY = base.B2i32(a6 == U)
	if a6 == U {
		a7 = fY
		goto y
	}
	if a6 != 0 {
		fX = a6
		goto bE
	}
	a7 = fY
y:
	fZ = a7
bF:
	if fZ != 0 {
		goto ad
	}
	if l5 != 0 {
		goto bu
	}
	goto m
ah:
	m.StepsLeft = b - 1
	j = Fn4785(m, s, 0)
	a = m.M
	b = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	if aH&1 == 0 {
		goto z
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if ea == 0 {
		goto z
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if i0 != 11 {
		goto z
	}
	bT = j + 16
	bU = 8459691
	eb = 11
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if ec == ed {
		goto bH
	}
	ef = ec - ed
bI:
	if ef == 0 {
		goto bJ
	}
z:
	eg = d9 + 44
	eh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eh == 0 {
		goto bK
	}
	bW = eh
bL:
	bX = *(*int32)(unsafe.Add(a, uint32(eg)+16))
	i3 = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bX+(i3|bW)<<2)))
	if ei == -1 {
		goto ai
	}
	bY = ei + bX
	ej = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if ej == j {
		b0 = bY
		goto aj
	}
	aI = bY
	aJ = ej
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if base.B2i32(aJ == 0)|base.B2i32(i4 != bW) != 0 {
		goto ak
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ek != i5 {
		goto ak
	}
	m.StepsLeft = b - 1
	i6 = Fn24543(m, aJ+16, j+16, ek)
	a = m.M
	b = m.StepsLeft
	if i6 == 0 {
		b0 = aI
		goto aj
	}
ak:
	el = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if el == -1 {
		goto ai
	}
	bZ = el + bX
	em = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if em != j {
		aI = bZ
		aJ = em
		goto bM
	}
	b0 = bZ
aj:
	b1 = b0
bN:
	if b1 == 0 {
		goto al
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	en = 0
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+4)))
	if (base.B2i32(f == en)|base.B2i32(i7&8 == en)|aH)&1 != 0 {
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eo == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	if y == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if y != aK {
		goto bO
	}
bP:
	ew = y + 44
	ex = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ex == 0 {
		goto bQ
	}
	b5 = ex
bR:
	b6 = *(*int32)(unsafe.Add(a, uint32(ew)+16))
	jd = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(b6+(jd|b5)<<2)))
	if ey == -1 {
		goto am
	}
	b7 = ey + b6
	ez = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if ez == j {
		b9 = b7
		goto an
	}
	aN = b7
	aO = ez
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if base.B2i32(aO == 0)|base.B2i32(je != b5) != 0 {
		goto ao
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eA != jf {
		goto ao
	}
	m.StepsLeft = b - 1
	jg = Fn24543(m, aO+16, j+16, eA)
	a = m.M
	b = m.StepsLeft
	if jg == 0 {
		b9 = aN
		goto an
	}
ao:
	eB = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if eB == -1 {
		goto am
	}
	b8 = eB + b6
	eC = *(*int32)(unsafe.Add(a, uint32(b8)+20))
	if eC != j {
		aN = b8
		aO = eC
		goto bS
	}
	b9 = b8
an:
	ca = b9
bT:
	if ca == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+4)))
	if jh&4 == 0 {
		goto i
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	if ji != y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
i:
	O = 0
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	eD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if eD&1 != 0 {
		z = O
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if cc == 0 {
		z = O
		goto g
	}
	jj = *(*int32)(unsafe.Add(a, uint32(h)))
	if jj != 0 {
		goto bU
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cc)+220))
	if jl == 0 {
		z = O
		goto g
	}
bV:
	eE = 0
	if f == eE {
		af = eE
		goto ap
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if eG == eF {
		af = eF
		goto ap
	}
	jm = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	af = jm
ap:
	jn = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if af == jn {
		z = O
		goto g
	}
	if eD&4 != 0 {
		goto al
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if eH != 0 {
		goto bW
	}
	eI = aP
bX:
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	aQ = eJ
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 0 {
		goto bZ
	}
	if af != aQ {
		goto b0
	}
	eL = 1
b1:
	if eL != 0 {
		z = O
		goto g
	}
al:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	eM = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(eM == cd)|base.B2i32(ah != i) == cd {
		goto b2
	}
	if ah == 0 {
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ah)+260))
	if eV != 0 {
		goto b3
	}
	m.StepsLeft = b - 1
	jD = Fn4484(m, ah, s, 0)
	a = m.M
	b = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	aT = jD
b4:
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT == 0 {
		goto k
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+6)))
	if jF&4 == 0 {
		goto aq
	}
	aU = 1
	jG = *(*int32)(unsafe.Add(a, uint32(h)))
	if jG != 0 {
		o = aU
		goto e
	}
	ch = 0
	Q = f
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 0 {
		R = ch
		goto o
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	if jH == 8 {
		goto b6
	}
	ci = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if ci != 0 {
		goto b7
	}
b8:
	jL = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	Q = jL
	goto b5
ar:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if iJ&64 != 0 {
		goto as
	}
	iK = *(*int32)(unsafe.Add(a, uint32(u)))
	dY = iK - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = dY
	if dY != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn4986(m, u)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
as:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto A
	}
	if i == N {
		goto at
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if iM&1 != 0 {
		goto b9
	}
	d3 = i
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	d4 = base.B2i32(aF == N)
	if aF == N {
		aG = d4
		goto B
	}
	if aF != 0 {
		d3 = aF
		goto ca
	}
	aG = d4
B:
	d5 = aG
cb:
	if d5 != 0 {
		goto at
	}
	if l5 == 0 {
		goto m
	}
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = iR + d6
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = iQ + d6
	d7 = 0
	m.StepsLeft = b - 1
	iS = Fn4500(m, l5, d7, 8520834, c+224)
	a = m.M
	b = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	g = d7
	goto b
cc:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = by
	n = dw
	goto c
cd:
	iH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iI
	g = dX
	goto b
aW:
	iE = *(*int32)(unsafe.Add(a, uint32(w)))
	w = iE + 8
	goto aS
aV:
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	iz = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(iz)+84))
	if dW != 0 {
		goto ce
	}
cf:
	bP = 0
	if l5 == bP {
		n = bP
		goto c
	}
	m.StepsLeft = b - 1
	iC = Fn5043(m, 8602648)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = iC
	n = bP
	goto c
aU:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	hv = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if hv != 2 {
		goto cg
	}
	x = 0
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if hy&4 != 0 {
		goto ch
	}
	de = *(*int32)(unsafe.Add(a, uint32(I)+16))
	hC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	df = de + (hC|x)<<2
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	if dg == -1 {
		goto C
	}
	ax = dg + de
	hD = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if x == hD {
		goto cj
	}
ck:
	df = ax + 12
	goto ci
aT:
	if l1 == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	db = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = db
	dc = 1
	if l2&dc == 0 {
		k = db
		goto ae
	}
	hu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = hu
	n = dc
	goto c
cl:
	bs = 1
	if l2&bs != 0 {
		n = bs
		goto c
	}
	hr = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	da = Fn3335(m, hr)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	if da == 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = da
	n = bs
	goto c
a:
	m.StepsLeft = b
	return 0
cm:
	ht = *(*int32)(unsafe.Add(a, uint32(e)))
	k = ht
	goto ae
cg:
	bt = 0
	if l5 == bt {
		n = bt
		goto c
	}
	m.StepsLeft = b - 1
	hw = Fn5043(m, 8486444)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hw
	n = bt
	goto c
cn:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	bu = 1
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+8)))
	if hF&4 != 0 {
		goto co
	}
	di = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	hJ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dj = di + (hJ|bu)<<2
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk == -1 {
		goto D
	}
	ay = dk + di
	hK = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if bu == hK {
		goto cq
	}
cr:
	dj = ay + 12
	goto cp
E:
	goto cn
C:
	J = 0
	goto E
ch:
	hz = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if uint32(hz) <= uint32(x) {
		goto C
	}
	hA = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dd = hA + 0
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+8)))
	if hB != 0 {
		J = dd
		goto E
	}
	goto C
cj:
	hE = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if hE == 0 {
		J = ax
		goto E
	}
	goto ck
cs:
	if K != 0 {
		goto ct
	}
	dl = 0
cu:
	if dl == 0 {
		goto cv
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if dm == 10 {
		goto cw
	}
	bv = dm
	az = J
cx:
	switch bv&255 - 6 {
	case 0, 2:
		goto cy
	default:
	}
	if l5 == 0 {
		n = x
		goto c
	}
	m.StepsLeft = b - 1
	hP = Fn5043(m, 8461332)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hP
	n = x
	goto c
F:
	goto cs
D:
	K = 0
	goto F
co:
	hG = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if uint32(hG) <= uint32(bu) {
		goto D
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	dh = hH + 16
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+8)))
	if hI != 0 {
		K = dh
		goto F
	}
	goto D
cq:
	hL = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if hL == 0 {
		K = ay
		goto F
	}
	goto cr
ct:
	dl = J
	goto cu
cv:
	if l5 == 0 {
		n = x
		goto c
	}
	m.StepsLeft = b - 1
	hM = Fn5043(m, 8968557)
	a = m.M
	b = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hM
	n = x
	goto c
cw:
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+16)))
	bv = hO
	az = dn + 8
	goto cx
cy:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if do == 10 {
		goto cz
	}
	dq = K
	dr = do
cA:
	if dr != 6 {
		goto cB
	}
	if bv&255 == 6 {
		goto cC
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(az)))
	by = *(*int32)(unsafe.Add(a, uint32(h0)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	h1 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(h))) = h1
	dw = 1
	if l2&dw != 0 {
		goto cc
	}
	i = by
	bz = l2 & 2
	bA = 0
cD:
	C = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(bA)
	D = C + 16
	dx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bB = dx
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB == 0 {
		goto cF
	}
	dy = bB - 1
	dz = dy + D
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if h2 != 58 {
		bB = dy
		goto cE
	}
	bC = dz
cG:
	if uint32(bC) <= uint32(D) {
		goto au
	}
	bD = bC - 1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if h3 != 58 {
		goto au
	}
	if bD == D {
		goto cH
	}
	bF = bD - D
	if i != 0 {
		q = i
		goto G
	}
	bG = 0
	if f == bG {
		q = bG
		goto G
	}
	dA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dA == 0 {
		q = bG
		goto G
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	q = h6
G:
	h7 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	u = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, D, bF, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if h9&32 == 0 {
		goto H
	}
	ia = *(*int32)(unsafe.Add(a, _consts[1]))
	dB = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ia) <= uint32(int32(uint32(dB-1)>>2)) {
		goto H
	}
	ib = *(*int32)(unsafe.Add(a, _consts[2]))
	dC = *(*int32)(unsafe.Add(a, uint32(ib+dB)))
	if dC == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	dD = 0
	if bH|base.B2i32(q == dD) == dD {
		goto cI
	}
	if bH != 0 {
		goto cJ
	}
	dS = e
cK:
	ac = dS
p:
	io = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = io
	ip = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+271)) = uint8(ip)
	goto ar
cz:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+16)))
	dq = dp + 8
	dr = hR
	goto cA
cB:
	if l5 == 0 {
		n = x
		goto c
	}
	m.StepsLeft = b - 1
	hS = Fn5043(m, 8743505)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hS
	n = x
	goto c
cC:
	ds = 1
	if l2&ds != 0 {
		n = ds
		goto c
	}
	bw = 0
	hU = *(*int32)(unsafe.Add(a, uint32(az)))
	if f == bw {
		bx = bw
		goto av
	}
	dt = 0
	du = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if du == dt {
		bx = dt
		goto av
	}
	hV = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bx = hV
av:
	dv = l2 & 2
	m.StepsLeft = b - 1
	hW = Fn791(m, hU, bx, f, d, c+247, l5, int32(uint32(dv)>>1))
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if hW == 0 {
		n = bw
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(e)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+247)))
	i = hY
	bz = dv
	bA = hZ
	goto cD
au:
	if i != 0 {
		goto cL
	}
	if l5 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = D
	dU = 0
	m.StepsLeft = b - 1
	ix = Fn4500(m, l5, dU, 8703256, c+240)
	a = m.M
	b = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	g = dU
	goto b
cF:
	bC = 0
	goto cG
cH:
	bE = 0
	if l5 == bE {
		g = bE
		goto b
	}
	m.StepsLeft = b - 1
	h4 = Fn5043(m, 8703283)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h4
	g = bE
	goto b
H:
	m.StepsLeft = b - 1
	iq = Fn791(m, u, q, f, d, c+271, l5, base.B2i32(i|bz != 0))
	a = m.M
	b = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if iq != 0 {
		goto ar
	}
	bO = 0
	is = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if is&64 != 0 {
		g = bO
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(u)))
	dT = it - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		g = bO
		goto b
	}
	m.StepsLeft = b - 1
	Fn4986(m, u)
	a = m.M
	b = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	g = bO
	goto b
cI:
	bI = 0
	L = f
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 0 {
		E = bI
		goto q
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(L)+24)))
	if ic == 8 {
		goto cN
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bJ != 0 {
		goto cO
	}
cP:
	ih = *(*int32)(unsafe.Add(a, uint32(L)+32))
	L = ih
	goto cM
cQ:
	if E == 0 {
		ac = e
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if q != aA {
		goto cR
	}
cS:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab != q {
		goto cT
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	ac = E + 16
	goto p
q:
	goto cQ
cN:
	id = *(*int32)(unsafe.Add(a, uint32(L)+16))
	E = id
	goto q
cO:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if ie != 1 {
		E = bI
		goto q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if ig != 0 {
		E = bI
		goto q
	}
	goto cP
cR:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if ii&1 != 0 {
		goto cV
	}
	dI = aA
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	dJ = base.B2i32(aB == q)
	if aB == q {
		aC = dJ
		goto I
	}
	if aB != 0 {
		dI = aB
		goto cW
	}
	aC = dJ
I:
	dK = aC
cX:
	if dK == 0 {
		ac = e
		goto p
	}
	goto cS
cV:
	dE = *(*int32)(unsafe.Add(a, uint32(aA)+272))
	if dE == 0 {
		goto cY
	}
	dF = dE + 1
	bK = 0
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = dF - 1
	dG = 0
	dH = base.B2i32(bL != dG)
	if bL == dG {
		aC = dH
		goto I
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aA)+288))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+bK)))
	if ik != q {
		dF = bL
		bK = bK + 4
		goto cZ
	}
	aC = dH
	goto I
cY:
	dK = 0
	goto cX
cT:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if il&1 != 0 {
		goto c0
	}
	dP = q
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	dQ = base.B2i32(aD == ab)
	if aD == ab {
		aE = dQ
		goto J
	}
	if aD != 0 {
		dP = aD
		goto c1
	}
	aE = dQ
J:
	dR = aE
c2:
	if dR == 0 {
		ac = e
		goto p
	}
	goto cU
c0:
	dL = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if dL == 0 {
		goto c3
	}
	dM = dL + 1
	bM = 0
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = dM - 1
	dN = 0
	dO = base.B2i32(bN != dN)
	if bN == dN {
		aE = dO
		goto J
	}
	im = *(*int32)(unsafe.Add(a, uint32(q)+288))
	in = *(*int32)(unsafe.Add(a, uint32(im+bM)))
	if in != ab {
		dM = bN
		bM = bM + 4
		goto c4
	}
	aE = dO
	goto J
c3:
	dR = 0
	goto c2
cJ:
	dS = bH + 16
	goto cK
cL:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if iv&64 == 0 {
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	d9 = i
	aH = bA
	s = C
	goto ah
c5:
	iw = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = iw + 1
	goto c6
ce:
	dX = 1
	m.StepsLeft = b - 1
	iA = m.T0[dW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, dV, e, d, h, dX)
	a = m.M
	b = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if iA != -1 {
		goto cd
	}
	goto cf
A:
	ad = dx - bF - 2
	m.StepsLeft = b - 1
	ae = Fn5034(m, ad&-8+24)
	a = m.M
	b = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 94489280513
	d8 = ae + 16
	if ad != 0 {
		goto c7
	}
c8:
	iX = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+d8))) = uint8(iX)
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	d9 = N
	aH = iY
	s = ae
	goto ah
at:
	if bz != 0 {
		goto A
	}
	iU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = iU
	m.StepsLeft = b - 1
	Fn4519(m, 8192, 8770293, c+208)
	a = m.M
	b = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto A
b9:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if dZ == 0 {
		goto c9
	}
	d0 = dZ + 1
	bR = 0
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = d0 - 1
	d1 = 0
	d2 = base.B2i32(bS != d1)
	if bS == d1 {
		aG = d2
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(i)+288))
	iO = *(*int32)(unsafe.Add(a, uint32(iN+bR)))
	if iO != N {
		d0 = bS
		bR = bR + 4
		goto da
	}
	aG = d2
	goto B
c9:
	d5 = 0
	goto cb
c7:
	base.MemoryCopy(m, d8, D+bF+2, ad)
	goto c8
e:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if kg&64 != 0 {
		goto aw
	}
	kh = *(*int32)(unsafe.Add(a, uint32(j)))
	fo = kh - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn4986(m, j)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
aw:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if kj&64 != 0 {
		goto ax
	}
	kk = *(*int32)(unsafe.Add(a, uint32(s)))
	fp = kk - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fp
	if fp != 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn4986(m, s)
	a = m.M
	b = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
ax:
	fq = *(*int32)(unsafe.Add(a, uint32(h)))
	if fq == 0 {
		g = o
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(fq)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = km
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	if fr == 0 {
		g = o
		goto b
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+4)))
	if kn&16 == 0 {
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	g = o
	goto b
r:
	o = 0
	goto e
k:
	if l5 == 0 {
		goto r
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if fk != 0 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = s + 16
	fn = 0
	m.StepsLeft = b - 1
	ke = Fn4500(m, l5, fn, 8425864, c+128)
	a = m.M
	b = m.StepsLeft
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	o = fn
	goto e
ay:
	m.StepsLeft = b - 1
	Fn729(m, d)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto k
g:
	aY = 1
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(cl == 0)|z != 0 {
		o = aY
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aZ&64 != 0 {
		goto dc
	}
	if aZ&16 != 0 {
		goto az
	}
	jT = *(*int32)(unsafe.Add(a, uint32(h)))
	if jT != 0 {
		goto az
	}
	if l5 == 0 {
		goto r
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e6 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = jV + e6
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = jU + e6
	e7 = 0
	m.StepsLeft = b - 1
	jW = Fn4500(m, l5, e7, 8400429, c+160)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	o = e7
	goto e
aq:
	z = 0
	goto g
bJ:
	e3 = *(*int32)(unsafe.Add(a, uint32(ea)+188))
	*(*int32)(unsafe.Add(a, uint32(d))) = e3
	if e3 == 0 {
		goto k
	}
	goto aq
bH:
	bV = 1
	ee = eb - bV
	if ee != 0 {
		bT = bT + bV
		bU = bU + bV
		eb = ee
		goto bG
	}
	ef = 0
	goto bI
bK:
	m.StepsLeft = b - 1
	i1 = Fn4540(m, j)
	a = m.M
	b = m.StepsLeft
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bW = i2
	goto bL
ai:
	b1 = 0
	goto bN
bO:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if i8&1 != 0 {
		goto dd
	}
	et = aK
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(et)+8))
	eu = base.B2i32(aL == y)
	if aL == y {
		aM = eu
		goto K
	}
	if aL != 0 {
		et = aL
		goto de
	}
	aM = eu
K:
	ev = aM
df:
	if ev == 0 {
		goto i
	}
	goto bP
dd:
	ep = *(*int32)(unsafe.Add(a, uint32(aK)+272))
	if ep == 0 {
		goto dg
	}
	eq = ep + 1
	b3 = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = eq - 1
	er = 0
	es = base.B2i32(b4 != er)
	if b4 == er {
		aM = es
		goto K
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(aK)+288))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+b3)))
	if ja != y {
		eq = b4
		b3 = b3 + 4
		goto dh
	}
	aM = es
	goto K
dg:
	ev = 0
	goto df
bQ:
	m.StepsLeft = b - 1
	jb = Fn4540(m, j)
	a = m.M
	b = m.StepsLeft
	jc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b5 = jc
	goto bR
am:
	ca = 0
	goto bT
bU:
	jk = *(*int32)(unsafe.Add(a, uint32(cc)+216))
	if jk != 0 {
		goto bV
	}
	z = O
	goto g
bW:
	eI = eH
	goto bX
b0:
	jp = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aQ = jp
	goto bY
bZ:
	ag = af
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eK = 0
	if base.B2i32(ag == eK)|base.B2i32(eJ == ag) != 0 {
		eL = base.B2i32(ag != eK)
		goto b1
	}
	jo = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ag = jo
	goto di
b2:
	if aH&1 == 0 {
		goto aA
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)+216))
	if eN == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	jq = Fn4476(m, eN, s)
	a = m.M
	b = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jq
	o = 1
	goto e
aA:
	js = *(*int32)(unsafe.Add(a, uint32(eM)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+60))
	m.StepsLeft = b - 1
	ai = m.T0[jt].(func(*base.Module, int32, int32, int32) int32)(m, h, s, 0)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai == 0 {
		goto k
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	if jv != 1 {
		cg = ai
		goto aB
	}
	P = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if P == 0 {
		goto ay
	}
	if i == P {
		cg = ai
		goto aB
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if jw&1 != 0 {
		goto dj
	}
	eS = i
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	eT = base.B2i32(aR == P)
	if aR == P {
		aS = eT
		goto L
	}
	if aR != 0 {
		eS = aR
		goto dk
	}
	aS = eT
L:
	eU = aS
dl:
	if eU == 0 {
		goto ay
	}
	jz = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = jz
aB:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+6)))
	z = int32(uint32(jA&4) >> 2)
	goto g
dj:
	eO = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if eO == 0 {
		goto dm
	}
	eP = eO + 1
	ce = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = eP - 1
	eQ = 0
	eR = base.B2i32(cf != eQ)
	if cf == eQ {
		aS = eR
		goto L
	}
	jx = *(*int32)(unsafe.Add(a, uint32(i)+288))
	jy = *(*int32)(unsafe.Add(a, uint32(jx+ce)))
	if jy != P {
		eP = cf
		ce = ce + 4
		goto dn
	}
	aS = eR
	goto L
dm:
	eU = 0
	goto dl
b3:
	m.StepsLeft = b - 1
	jB = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, ah, s)
	a = m.M
	b = m.StepsLeft
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	aT = jB
	goto b4
do:
	if R == 0 {
		o = aU
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV != aj {
		goto dp
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	o = aU
	goto e
o:
	goto do
b6:
	jI = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	R = jI
	goto o
b7:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if jJ != 1 {
		R = ch
		goto o
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if jK != 0 {
		R = ch
		goto o
	}
	goto b8
dp:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if jM&1 != 0 {
		goto dr
	}
	e0 = aV
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e0)+8))
	e1 = base.B2i32(aW == aj)
	if aW == aj {
		aX = e1
		goto M
	}
	if aW != 0 {
		e0 = aW
		goto ds
	}
	aX = e1
M:
	e2 = aX
dt:
	if e2 == 0 {
		o = aU
		goto e
	}
	goto dq
dr:
	eW = *(*int32)(unsafe.Add(a, uint32(aV)+272))
	if eW == 0 {
		goto du
	}
	eX = eW + 1
	cj = 0
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = eX - 1
	eY = 0
	eZ = base.B2i32(ck != eY)
	if ck == eY {
		aX = eZ
		goto M
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aV)+288))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+cj)))
	if jO != aj {
		eX = ck
		cj = cj + 4
		goto dv
	}
	aX = eZ
	goto M
du:
	e2 = 0
	goto dt
dc:
	if l5 == 0 {
		goto r
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e4 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = jQ + e4
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = jP + e4
	e5 = 0
	m.StepsLeft = b - 1
	jR = Fn4500(m, l5, e5, 8999377, c+192)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	o = e5
	goto e
az:
	if aZ&1 != 0 {
		o = aY
		goto e
	}
	cm = 0
	if f == cm {
		ak = cm
		goto aC
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if e8 == 0 {
		ak = cm
		goto aC
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	ak = jY
aC:
	jZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if jZ == ak {
		o = aY
		goto e
	}
	if aZ&4 == 0 {
		goto dw
	}
dx:
	if l5 == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l5)))
	if fe != 0 {
		goto dy
	}
dz:
	j3 = *(*int32)(unsafe.Add(a, uint32(d)))
	ff = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	if ff&4 != 0 {
		goto dA
	}
	fg = 8764289
dB:
	if ff&1 != 0 {
		goto dC
	}
	fh = fg
dD:
	j4 = *(*int32)(unsafe.Add(a, uint32(e)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(d)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fh
	fi = 16
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = j7 + fi
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = j5 + fi
	fj = 0
	m.StepsLeft = b - 1
	j8 = Fn4500(m, l5, fj, 8999414, c+176)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	o = fj
	goto e
dw:
	e9 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if e9 != 0 {
		goto dE
	}
	fa = S
dF:
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	a0 = fb
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a0 == 0 {
		goto dH
	}
	if ak != a0 {
		goto dI
	}
	fd = 1
dJ:
	if fd != 0 {
		o = aY
		goto e
	}
	goto dx
dE:
	fa = e9
	goto dF
dI:
	j1 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a0 = j1
	goto dG
dH:
	al = ak
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = 0
	if base.B2i32(al == fc)|base.B2i32(fb == al) != 0 {
		fd = base.B2i32(al != fc)
		goto dJ
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	al = j0
	goto dK
dy:
	m.StepsLeft = b - 1
	Fn4986(m, fe)
	a = m.M
	b = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto dz
dA:
	fg = 8674750
	goto dB
dC:
	fh = 8803844
	goto dD
db:
	kb = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	fl = 16
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = s + fl
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = kb + fl
	fm = 0
	m.StepsLeft = b - 1
	kc = Fn4500(m, l5, fm, 9021542, c+144)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	o = fm
	goto e
af:
	if k != 0 {
		goto dL
	}
	if l5 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = G
	fR = 0
	m.StepsLeft = b - 1
	kS = Fn4500(m, l5, fR, 8703256, c+112)
	a = m.M
	b = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	g = fR
	goto b
bw:
	co = 0
	goto bx
by:
	cq = 0
	if l5 == cq {
		g = cq
		goto b
	}
	m.StepsLeft = b - 1
	kq = Fn5043(m, 8703283)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = kq
	g = cq
	goto b
x:
	m.StepsLeft = b - 1
	kL = Fn791(m, v, r, f, d, c+271, l5, base.B2i32(k|fx != 0))
	a = m.M
	b = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if kL != 0 {
		goto bC
	}
	cA = 0
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if kN&64 != 0 {
		g = cA
		goto b
	}
	kO = *(*int32)(unsafe.Add(a, uint32(v)))
	fQ = kO - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fQ
	if fQ != 0 {
		g = cA
		goto b
	}
	m.StepsLeft = b - 1
	Fn4986(m, v)
	a = m.M
	b = m.StepsLeft
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	g = cA
	goto b
bz:
	cu = 0
	T = f
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 0 {
		H = cu
		goto s
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	if ky == 8 {
		goto dN
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cv != 0 {
		goto dO
	}
dP:
	kC = *(*int32)(unsafe.Add(a, uint32(T)+32))
	T = kC
	goto dM
dQ:
	if H == 0 {
		an = e
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if r != a1 {
		goto dR
	}
dS:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am != r {
		goto dT
	}
dU:
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	an = H + 16
	goto n
s:
	goto dQ
dN:
	kz = *(*int32)(unsafe.Add(a, uint32(T)+16))
	H = kz
	goto s
dO:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if kA != 1 {
		H = cu
		goto s
	}
	kB = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if kB != 0 {
		H = cu
		goto s
	}
	goto dP
dR:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if kD&1 != 0 {
		goto dV
	}
	fF = a1
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(fF)+8))
	fG = base.B2i32(a2 == r)
	if a2 == r {
		a3 = fG
		goto N
	}
	if a2 != 0 {
		fF = a2
		goto dW
	}
	a3 = fG
N:
	fH = a3
dX:
	if fH == 0 {
		an = e
		goto n
	}
	goto dS
dV:
	fB = *(*int32)(unsafe.Add(a, uint32(a1)+272))
	if fB == 0 {
		goto dY
	}
	fC = fB + 1
	cw = 0
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = fC - 1
	fD = 0
	fE = base.B2i32(cx != fD)
	if cx == fD {
		a3 = fE
		goto N
	}
	kE = *(*int32)(unsafe.Add(a, uint32(a1)+288))
	kF = *(*int32)(unsafe.Add(a, uint32(kE+cw)))
	if kF != r {
		fC = cx
		cw = cw + 4
		goto dZ
	}
	a3 = fE
	goto N
dY:
	fH = 0
	goto dX
dT:
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if kG&1 != 0 {
		goto d0
	}
	fM = r
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(fM)+8))
	fN = base.B2i32(a4 == am)
	if a4 == am {
		a5 = fN
		goto O
	}
	if a4 != 0 {
		fM = a4
		goto d1
	}
	a5 = fN
O:
	fO = a5
d2:
	if fO == 0 {
		an = e
		goto n
	}
	goto dU
d0:
	fI = *(*int32)(unsafe.Add(a, uint32(r)+272))
	if fI == 0 {
		goto d3
	}
	fJ = fI + 1
	cy = 0
d4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = fJ - 1
	fK = 0
	fL = base.B2i32(cz != fK)
	if cz == fK {
		a5 = fL
		goto O
	}
	kH = *(*int32)(unsafe.Add(a, uint32(r)+288))
	kI = *(*int32)(unsafe.Add(a, uint32(kH+cy)))
	if kI != am {
		fJ = cz
		cy = cy + 4
		goto d4
	}
	a5 = fL
	goto O
d3:
	fO = 0
	goto d2
bA:
	fP = ct + 16
	goto bB
dL:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if kQ&64 == 0 {
		goto d5
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	f3 = k
	t = F
	a8 = 0
	goto T
d5:
	kR = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = kR + 1
	goto d6
bD:
	fT = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if fT == 0 {
		goto d7
	}
	fU = fT + 1
	cB = 0
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = fU - 1
	fV = 0
	fW = base.B2i32(cC != fV)
	if cC == fV {
		a7 = fW
		goto y
	}
	kY = *(*int32)(unsafe.Add(a, uint32(k)+288))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY+cB)))
	if kZ != U {
		fU = cC
		cB = cB + 4
		goto d8
	}
	a7 = fW
	goto y
d7:
	fZ = 0
	goto bF
bs:
	base.MemoryCopy(m, f2, G+cr+2, ao)
	goto bt
d:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if mx&64 != 0 {
		goto aD
	}
	my = *(*int32)(unsafe.Add(a, uint32(l)))
	hi = my - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = hi
	if hi != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn4986(m, l)
	a = m.M
	b = m.StepsLeft
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
aD:
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if mA&64 != 0 {
		goto aE
	}
	mB = *(*int32)(unsafe.Add(a, uint32(t)))
	hj = mB - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = hj
	if hj != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn4986(m, t)
	a = m.M
	b = m.StepsLeft
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
aE:
	hk = *(*int32)(unsafe.Add(a, uint32(h)))
	if hk == 0 {
		g = p
		goto b
	}
	mD = *(*int32)(unsafe.Add(a, uint32(hk)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = mD
	hl = *(*int32)(unsafe.Add(a, uint32(d)))
	if hl == 0 {
		g = p
		goto b
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+4)))
	if mE&16 == 0 {
		g = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	g = p
	goto b
t:
	p = 0
	goto d
j:
	if l5 == 0 {
		goto t
	}
	hf = *(*int32)(unsafe.Add(a, uint32(e)))
	if hf != 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 16
	hh = 0
	m.StepsLeft = b - 1
	mv = Fn4500(m, l5, hh, 8425864, c)
	a = m.M
	b = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	p = hh
	goto d
aF:
	m.StepsLeft = b - 1
	Fn729(m, d)
	a = m.M
	b = m.StepsLeft
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	goto j
f:
	bp = 1
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(c5 == 0)|B != 0 {
		p = bp
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if bq&64 != 0 {
		goto ea
	}
	if bq&16 != 0 {
		goto aG
	}
	ma = *(*int32)(unsafe.Add(a, uint32(h)))
	if ma != 0 {
		goto aG
	}
	if l5 == 0 {
		goto t
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	g1 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mc + g1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = mb + g1
	g2 = 0
	m.StepsLeft = b - 1
	md = Fn4500(m, l5, g2, 8400429, c+32)
	a = m.M
	b = m.StepsLeft
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	p = g2
	goto d
ac:
	B = 0
	goto f
a2:
	gY = *(*int32)(unsafe.Add(a, uint32(f4)+188))
	*(*int32)(unsafe.Add(a, uint32(d))) = gY
	if gY == 0 {
		goto j
	}
	goto ac
a0:
	cF = 1
	f8 = f5 - cF
	if f8 != 0 {
		cD = cD + cF
		cE = cE + cF
		f5 = f8
		goto aZ
	}
	f9 = 0
	goto a1
a3:
	m.StepsLeft = b - 1
	lc = Fn4540(m, l)
	a = m.M
	b = m.StepsLeft
	ld = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cG = ld
	goto a4
U:
	cL = 0
	goto a6
a7:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if lj&1 != 0 {
		goto eb
	}
	gn = bb
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	gp = base.B2i32(bc == A)
	if bc == A {
		bd = gp
		goto P
	}
	if bc != 0 {
		gn = bc
		goto ec
	}
	bd = gp
P:
	gq = bd
ed:
	if gq == 0 {
		goto h
	}
	goto a8
eb:
	gj = *(*int32)(unsafe.Add(a, uint32(bb)+272))
	if gj == 0 {
		goto ee
	}
	gk = gj + 1
	cN = 0
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = gk - 1
	gl = 0
	gm = base.B2i32(cO != gl)
	if cO == gl {
		bd = gm
		goto P
	}
	lk = *(*int32)(unsafe.Add(a, uint32(bb)+288))
	ll = *(*int32)(unsafe.Add(a, uint32(lk+cN)))
	if ll != A {
		gk = cO
		cN = cN + 4
		goto ef
	}
	bd = gm
	goto P
ee:
	gq = 0
	goto ed
a9:
	m.StepsLeft = b - 1
	lm = Fn4540(m, l)
	a = m.M
	b = m.StepsLeft
	ln = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = ln
	goto ba
Y:
	cU = 0
	goto bc
bd:
	lv = *(*int32)(unsafe.Add(a, uint32(cW)+216))
	if lv != 0 {
		goto be
	}
	B = V
	goto f
bf:
	gD = gC
	goto bg
bj:
	lA = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bh = lA
	goto bh
bi:
	ar = aq
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = 0
	if base.B2i32(ar == gF)|base.B2i32(gE == ar) != 0 {
		gG = base.B2i32(ar != gF)
		goto bk
	}
	lz = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ar = lz
	goto eg
bl:
	if a8&1 == 0 {
		goto aH
	}
	gI = *(*int32)(unsafe.Add(a, uint32(k)+216))
	if gI == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	lB = Fn4476(m, gI, t)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lB
	p = 1
	goto d
aH:
	lD = *(*int32)(unsafe.Add(a, uint32(gH)+20))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+60))
	m.StepsLeft = b - 1
	at = m.T0[lE].(func(*base.Module, int32, int32, int32) int32)(m, h, t, 0)
	a = m.M
	b = m.StepsLeft
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		goto j
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+271)))
	if lG != 1 {
		c0 = at
		goto aI
	}
	W = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if W == 0 {
		goto aF
	}
	if W == k {
		c0 = at
		goto aI
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if lH&1 != 0 {
		goto eh
	}
	gN = k
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = *(*int32)(unsafe.Add(a, uint32(gN)+8))
	gO = base.B2i32(bi == W)
	if bi == W {
		bj = gO
		goto Q
	}
	if bi != 0 {
		gN = bi
		goto ei
	}
	bj = gO
Q:
	gP = bj
ej:
	if gP == 0 {
		goto aF
	}
	lK = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = lK
aI:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+6)))
	B = int32(uint32(lL&4) >> 2)
	goto f
eh:
	gJ = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if gJ == 0 {
		goto ek
	}
	gK = gJ + 1
	cY = 0
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = gK - 1
	gL = 0
	gM = base.B2i32(cZ != gL)
	if cZ == gL {
		bj = gM
		goto Q
	}
	lI = *(*int32)(unsafe.Add(a, uint32(k)+288))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI+cY)))
	if lJ != W {
		gK = cZ
		cY = cY + 4
		goto el
	}
	bj = gM
	goto Q
ek:
	gP = 0
	goto ej
bm:
	m.StepsLeft = b - 1
	lM = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, as, t)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	bk = lM
	goto bn
em:
	if Y == 0 {
		p = bl
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if bm != au {
		goto en
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	p = bl
	goto d
l:
	goto em
bp:
	lT = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = lT
	goto l
bq:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if lU != 1 {
		Y = c1
		goto l
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if lV != 0 {
		Y = c1
		goto l
	}
	goto br
en:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	if lX&1 != 0 {
		goto ep
	}
	gV = bm
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(gV)+8))
	gW = base.B2i32(bn == au)
	if bn == au {
		bo = gW
		goto R
	}
	if bn != 0 {
		gV = bn
		goto eq
	}
	bo = gW
R:
	gX = bo
er:
	if gX == 0 {
		p = bl
		goto d
	}
	goto eo
ep:
	gR = *(*int32)(unsafe.Add(a, uint32(bm)+272))
	if gR == 0 {
		goto es
	}
	gS = gR + 1
	c3 = 0
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = gS - 1
	gT = 0
	gU = base.B2i32(c4 != gT)
	if c4 == gT {
		bo = gU
		goto R
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bm)+288))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY+c3)))
	if lZ != au {
		gS = c4
		c3 = c3 + 4
		goto et
	}
	bo = gU
	goto R
es:
	gX = 0
	goto er
ea:
	if l5 == 0 {
		goto t
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gZ = 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l7 + gZ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l6 + gZ
	g0 = 0
	m.StepsLeft = b - 1
	l8 = Fn4500(m, l5, g0, 8999377, c - -64)
	a = m.M
	b = m.StepsLeft
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	p = g0
	goto d
aG:
	if bq&1 != 0 {
		p = bp
		goto d
	}
	c6 = 0
	if f == c6 {
		av = c6
		goto aJ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g3 == 0 {
		av = c6
		goto aJ
	}
	mf = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	av = mf
aJ:
	mg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if mg == av {
		p = bp
		goto d
	}
	if bq&4 == 0 {
		goto eu
	}
ev:
	if l5 == 0 {
		goto t
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if g9 != 0 {
		goto ew
	}
ex:
	mk = *(*int32)(unsafe.Add(a, uint32(d)))
	ha = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	if ha&4 != 0 {
		goto ey
	}
	hb = 8764289
ez:
	if ha&1 != 0 {
		goto eA
	}
	hc = hb
eB:
	ml = *(*int32)(unsafe.Add(a, uint32(e)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(d)))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hc
	hd = 16
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mo + hd
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mm + hd
	he = 0
	m.StepsLeft = b - 1
	mp = Fn4500(m, l5, he, 8999414, c+48)
	a = m.M
	b = m.StepsLeft
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	p = he
	goto d
eu:
	g4 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if g4 != 0 {
		goto eC
	}
	g5 = Z
eD:
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+12))
	br = g6
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if br == 0 {
		goto eF
	}
	if av != br {
		goto eG
	}
	g8 = 1
eH:
	if g8 != 0 {
		p = bp
		goto d
	}
	goto ev
eC:
	g5 = g4
	goto eD
eG:
	mi = *(*int32)(unsafe.Add(a, uint32(br)+8))
	br = mi
	goto eE
eF:
	aw = av
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = 0
	if base.B2i32(aw == g7)|base.B2i32(g6 == aw) != 0 {
		g8 = base.B2i32(aw != g7)
		goto eH
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	aw = mh
	goto eI
ew:
	m.StepsLeft = b - 1
	Fn4986(m, g9)
	a = m.M
	b = m.StepsLeft
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto ex
ey:
	hb = 8674750
	goto ez
eA:
	hc = 8803844
	goto eB
d9:
	ms = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	c7 = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t + c7
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ms + c7
	hg = 0
	m.StepsLeft = b - 1
	mt = Fn4500(m, l5, hg, 9021542, c+c7)
	a = m.M
	b = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	p = hg
	goto d
aX:
	m.StepsLeft = b - 1
	mG = Fn789(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mG
	goto aY
}
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cE, d, c, aV, V, aW, g4, cF, g5, g6, g7, g8, g9, ha, E, W int32
	var aX, aY, aZ, e, f, g, y, q, a0, a1, o, v, a2, hb, hc, cG int32
	var n, h, F, cH, cI, hd, a3, cJ, he, hf, X, a4, hg, hh, hi, cK int32
	var cL, cM, hj, Y, a5, hk, cN, cO, cP, cQ, a6, cR, a7, a8, a9, Z int32
	var cS, hl, cT, cU, cV, hm, hn, ho, hp, hq, z, cW, hr, cX, cY, hs int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, cZ, c0, c1, hC, aa, ba, hD int32
	var c2, c3, c4, c5, bb, c6, bc, bd, be, ab, c7, hE, c8, c9, da, hF int32
	var hG, hH, hI, hJ, bf, hK, hL, hM, hN, db, dc, dd, hO, ac, bg, hP int32
	var de, df, dg, dh, bh, di, bi, bj, bk, ad, dj, hQ, dk, dl, dm, hR int32
	var hS, hT, hU, hV, dn, hW, hX, do, hY, hZ, dp, dq, dr, h0, ae, bl int32
	var h1, ds, dt, du, dv, bm, dw, bn, bo, bp, af, dx, h2, dy, dz, dA int32
	var h3, h4, h5, h6, ag, h7, h8, h9, dB, dC, dD, ia, ah, bq, ib, dE int32
	var dF, dG, dH, br, dI, bs, bt, bu, ai, dJ, ic, dK, dL, dM, id, ie int32
	var ig, ih, ii, ij, ik, il, im, in, io, dN, dO, dP, ip, aj, bv, iq int32
	var dQ, dR, dS, dT, bw, dU, bx, G, H, ak, dV, ir, dW, dX, dY, is int32
	var dZ, it, iu, iv, iw, ix, iy, d0, d1, d2, iz, al, by, iA, d3, d4 int32
	var d5, d6, bz, d7, bA, bB, bC, am, d8, iB, d9, ea, eb, iC, iD, iE int32
	var iF, ec, iG, iH, iI, ed, ee, ef, iJ, an, bD, iK, eg, eh, ei, ej int32
	var bE, ek, bF, bG, bH, ao, el, iL, em, en, eo, iM, iN, iO, iP, iQ int32
	var ep, iR, eq, bI, bJ, I, bK, er, es, et, eu, iS, ap, bL, iT, ev int32
	var ew, ex, ey, bM, ez, bN, eA, eB, aq, eC, iU, eD, eE, eF, eG, ar int32
	var bO, eH, iV, bP, iW, iX, iY, iZ, eI, eJ, eK, i0, as, bQ, i1, eL int32
	var eM, eN, eO, bR, eP, bS, bT, bU, at, eQ, i2, eR, eS, eT, i3, i4 int32
	var i5, i6, eU, i7, i8, eV, eW, eX, i9, au, bV, ja, eY, eZ, e0, e1 int32
	var bW, e2, bX, bY, bZ, av, e3, jb, e4, e5, e6, jc, jd, je, jf, e7 int32
	var jg, jh, e8, e9, fa, ji, aw, b0, jj, fb, fc, fd, fe, b1, ff, b2 int32
	var b3, b4, ax, fg, jk, fh, fi, fj, jl, jm, jn, fk, jo, jp, jq, jr int32
	var fl, fm, fn, js, ay, b5, jt, fo, fp, fq, fr, b6, fs, b7, b8, b9 int32
	var az, ft, ju, fu, fv, fw, jv, jw, jx, fx, jy, jz, fy, jA, A, aA int32
	var jB, jC, jD, ca, fz, jE, jF, jG, jH, jI, jJ, fA, fB, fC, jK, aB int32
	var cb, jL, fD, fE, fF, fG, cc, fH, cd, J, K, aC, fI, jM, fJ, fK int32
	var fL, jN, jO, p, fM, L, jP, N, jQ, ce, jR, jS, fN, O, fO, fP int32
	var jT, cf, jU, jV, t, r, fQ, jW, fR, jX, aD, aE, jY, jZ, j0, j1 int32
	var fS, fT, fU, j2, aF, cg, j3, fV, fW, fX, fY, ch, fZ, ci, aG, aH int32
	var aI, f0, j4, f1, f2, f3, j5, f4, j6, j7, j8, cj, j9, ka, kb, kc int32
	var ck, kd, ke, kf, f5, kg, kh, ki, f6, kj, kk, cl, aJ, kl, km, f7 int32
	var f8, kn, ko, f9, kp, kq, kr, ga, gb, gc, cm, cn, P, gd, ge, ks int32
	var Q, gf, u, s, kt, aK, ku, w, kv, aL, kw, aM, kx, R, co, cp int32
	var ky, aN, kz, kA, B, gg, gh, gi, cq, gj, cr, gk, cs, ct, kB, cu int32
	var gl, kC, cv, kD, cw, gm, kE, gn, kF, kG, cx, gp, i, j, k, l int32
	var gq, gr, gs, gt, gu, kH, gv, gw int32
	var gx, x, gy, kI, gz, kJ, gA, gB, gC, S, gD, gE, gF, kK, gG, gH int64
	var kL, T, gI, gJ, gK, gL, gM, gN, gO, gP, U, kM, kN, gQ, aO, kO int64
	var kP, kQ, kR, kS, kT, kU, kV, kW, kX, gR, aP, kY, kZ, k0, k1, k2 int64
	var k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, C, gS, gT int64
	var cy, gU, lg, lh, gV, aQ, aR, D, aS, cz, li, lj, cA, aT, gW, aU int64
	var lk, gX, gY, cB, gZ, g0, g1, g2, g3, cC, cD, ll int64
	var lm, ln float64
	_ = jS
	cE = 0
	d = m.G0
	c = d + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	aV = *(*int32)(unsafe.Add(a, _consts[3]))
	V = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	base.MemoryFill(m, d+-52, cE, int32(48))
	m.StepsLeft = b - 1
	aW = Fn5008(m)
	a = m.M
	b = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(aW))) = gx
	*(*int64)(unsafe.Add(a, uint32(aW)+8)) = gx
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aW
	m.StepsLeft = b - 1
	cF = Fn997(m)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cF
	x = -9999999
	*(*int64)(unsafe.Add(a, uint32(cF))) = x
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g6)+16)) = x
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g7)+8)) = x
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g8)+24)) = x
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(g9)+32)) = x
	ha = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(ha)+40)) = x
	E = -9999999
	W = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(W)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = E
	*(*int64)(unsafe.Add(a, uint32(W)+48)) = x
	*(*int64)(unsafe.Add(a, uint32(W)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	aX = cE
	aY = l1
	aZ = l0
	e = E
	f = E
	g = E
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = aZ
	q = aY
	a0 = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	o = base.I32_extend8_s(a1)
	v = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if v != 0 {
		goto S
	}
	if o == 0 {
		goto h
	}
	if aX&1 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 538, 8813289, l1, q)
	a = m.M
	b = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
U:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ga == 0 {
		goto h
	}
	gb = ga
V:
	gc = 0
	cm = gb
	cn = y + 1
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gc|base.B2i32(cm&255 == 0) != 0 {
		goto h
	}
	P = aV
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gd = 15
	if P == 0 {
		Q = gd
		goto p
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ge == 0 {
		Q = gd
		goto p
	}
	if base.I32_extend8_s(cm)&255 != ge {
		goto Y
	}
	ks = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ks
p:
	switch Q - 23 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	if Q == 0 {
		aK = Q
		goto i
	}
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 539, 8464901, l1, q)
	a = m.M
	b = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	aK = 1
i:
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	gc = aK
	cm = ku
	cn = cn + 1
	goto W
ab:
	m.StepsLeft = b
	return kG
a:
	m.StepsLeft = b
	return 0
q:
	y = y + 1
	q = gv
	a0 = gw
	goto R
r:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aX = gq
	aY = kH
	aZ = gr + 1
	e = gs
	f = gt
	g = gu
	goto Q
b:
	gq = aX
	gr = i
	gs = j
	gt = k
	gu = l
	goto r
j:
	gp = 1
	*(*int32)(unsafe.Add(a, uint32(bI)+184)) = gp
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cx + gp
	if T == -9999999 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(bI)+24)) = T + gL
	i = h
	j = e
	k = f
	l = g
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	k5 = *(*int64)(unsafe.Add(a, uint32(w)+24))
	if k5 == -9999999 {
		goto ac
	}
	aL = w
ad:
	k9 = *(*int64)(unsafe.Add(a, uint32(aL)+32))
	if k9 == -9999999 {
		goto ae
	}
	aM = aL
af:
	la = *(*int64)(unsafe.Add(a, uint32(aM)+40))
	if la == -9999999 {
		goto ag
	}
	R = aM
ah:
	lb = *(*int64)(unsafe.Add(a, uint32(R)+48))
	if lb != -9999999 {
		co = R
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(R)+48)) = 0
	co = R
s:
	lc = *(*int64)(unsafe.Add(a, uint32(co)))
	if lc != -9999999 {
		goto ai
	}
aj:
	if g == -9999999 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ld = *(*int64)(unsafe.Add(a, uint32(aN)))
	if ld != -9999999 {
		goto u
	}
	le = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if le != -9999999 {
		goto u
	}
	lf = *(*int64)(unsafe.Add(a, uint32(aN)+16))
	if lf == -9999999 {
		B = aN
		goto ak
	}
u:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 549, 8756076, l1, q)
	a = m.M
	b = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	B = kA
ak:
	C = base.I64_extend_i32_s(g)
	if f == -9999999 {
		goto al
	}
	gg = f
am:
	if e == -9999999 {
		goto an
	}
	gh = e
ao:
	gS = 7
	gT = 1
	m.StepsLeft = b - 1
	cy = Fn982(m, C, gT, gT)
	a = m.M
	b = m.StepsLeft
	if 4 < cy {
		goto ap
	}
	gU = cy
aq:
	*(*int64)(unsafe.Add(a, uint32(B))) = C
	gi = 0
	if base.B2i32(C&3 == 0) == gi {
		cq = gi
		goto v
	}
	lg = base.I64_rem_s(C, int64(100))
	if base.B2i32(lg == 0) == 0 {
		cq = 1
		goto v
	}
	lh = base.I64_rem_s(C, int64(400))
	cq = base.B2i32(lh == 0)
v:
	gV = 1
	gj = cq
	aQ = C + gV
	aR = base.I64_extend_i32_s(gg)*gS + base.I64_extend_i32_s(gh) - gU - 7 + gV
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 < aR {
		goto as
	}
	aU = aQ - 2
	*(*int64)(unsafe.Add(a, uint32(B))) = aU
	if base.B2i32(aU&3 == 0) == 0 {
		goto at
	}
	lk = base.I64_rem_s(aU, int64(100))
	if base.B2i32(lk == 0) == 0 {
		goto au
	}
	gX = base.I64_rem_s(aU, int64(400))
	kB = base.B2i32(gX == 0)
	if gX == 0 {
		goto av
	}
	gY = 365
aw:
	cu = kB
	cB = gY
w:
	gj = cu
	aQ = aQ - 1
	aR = cB + aR
	goto ar
S:
	if o == 0 {
		gb = v
		goto V
	}
	if V != 0 {
		goto ax
	}
	n = aY
	h = aZ
ay:
	F = aV
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = 15
	if F == 0 {
		a3 = cH
		goto x
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cI == 0 {
		a3 = cH
		goto x
	}
	if v&255 != cI {
		goto aA
	}
	hd = *(*int32)(unsafe.Add(a, uint32(F+4)))
	a3 = hd
x:
	switch a3 {
	case 0:
		gq = 1
		gr = h
		gs = e
		gt = f
		gu = g
		goto r
	case 1:
		goto aB
	case 2, 3:
		goto aC
	case 4:
		goto aD
	default:
	case 6:
		goto aE
	case 7:
		goto aF
	case 9:
		goto aG
	case 10:
		goto aH
	case 11, 12:
		goto aI
	case 13, 14:
		goto aJ
	case 16:
		goto aK
	case 17:
		goto aL
	case 18:
		goto aM
	case 19:
		goto aN
	case 20, 21:
		goto aO
	case 22:
		goto aP
	case 23:
		goto aQ
	case 24:
		goto aR
	case 25:
		goto aS
	case 26:
		goto aT
	case 27:
		goto aU
	case 28, 29:
		goto aV
	case 30, 31:
		goto aW
	case 32:
		goto aX
	case 33:
		goto aY
	case 34:
		goto aZ
	case 36:
		goto a0
	case 37:
		goto a1
	case 38:
		goto a2
	case 39:
		goto a3
	case 40:
		goto a4
	}
	if v != o {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
ax:
	a2 = v & 255
	hb = base.B2i32(a2 == V)
	if (a0|hb)&1 != 0 {
		goto a7
	}
a8:
	if v != o {
		goto a9
	}
ba:
	cG = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cG
	gv = cG
	gw = 0
	goto q
y:
	n = q
	h = y
	goto ay
bb:
	if a2 == V {
		gv = q
		gw = 1
		goto q
	}
	goto y
a7:
	if a0&1 == 0 {
		goto bb
	}
	if V != a2 {
		goto y
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 548, 8744294, l1, q)
	a = m.M
	b = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto ba
aY:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	switch a1 - 43 {
	case 0, 2:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(cl)+56)) = -9999999
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 547, 8502001, l1, n)
	a = m.M
	b = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aX:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	kh = Fn1053(m, d+-4, f5+68, f5, d+-56, kg)
	a = m.M
	b = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f6)+56)) = kh
	kj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kj != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(f6)+192)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aD:
	m.StepsLeft = b - 1
	kX = Fn1060(m, d+-4, 1)
	a = m.M
	b = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	ck = base.I32_wrap_i64(kX)
	if ck == -9999999 {
		goto bf
	}
	if uint32(ck-8) <= 4294967288 {
		goto bg
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kf)+188)) = 1
bh:
	i = h
	j = ck
	k = f
	l = g
	goto b
aZ:
	m.StepsLeft = b - 1
	kW = Fn1060(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	cj = base.I32_wrap_i64(kW)
	if cj == -9999999 {
		goto bi
	}
	if uint32(cj-54) <= 4294967242 {
		goto bj
	}
	kb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(kb)+188)) = 1
bk:
	i = h
	j = e
	k = cj
	l = g
	goto b
a4:
	m.StepsLeft = b - 1
	kV = Fn1060(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	f4 = base.I32_wrap_i64(kV)
	if f4 == -9999999 {
		goto bl
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(j7)+188)) = 1
	i = h
	j = e
	k = f
	l = f4
	goto b
aU:
	aD = n + 1
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aD
	aE = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	jY = 8927286
	jZ = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if jZ == aE&255 {
		goto bn
	}
	j0 = 8927287
	j1 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if j1 == aE&255 {
		aG = j0
		aH = 18
		goto k
	}
	fS = 17
	fT = 8927288
	fU = aE & 255
	j2 = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if base.B2i32(fU == j2)|0 == 0 {
		goto bo
	}
	fZ = fT
	ci = fS
bp:
	if ci == 0 {
		goto bq
	}
	aG = fZ
	aH = ci
k:
	aI = aG
	f0 = aH
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if aE&255 == j4 {
		goto bs
	}
	f1 = 1
	f2 = f0 - f1
	if f2 != 0 {
		aI = aI + f1
		f0 = f2
		goto br
	}
bq:
	f3 = 0
bt:
	if f3 == 0 {
		aD = aD + 1
		goto bm
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aH:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if fQ == 0 {
		goto bu
	}
	fR = h + 1
	if fQ != o&255 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = fR
	j = e
	k = f
	l = g
	goto b
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aR:
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kO = *(*int64)(unsafe.Add(a, uint32(r)))
	if kO == -9999999 {
		goto bw
	}
bx:
	kP = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if kP == -9999999 {
		goto by
	}
bz:
	kQ = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if kQ == -9999999 {
		goto bA
	}
bB:
	kR = *(*int64)(unsafe.Add(a, uint32(r)+24))
	if kR == -9999999 {
		goto bC
	}
bD:
	kS = *(*int64)(unsafe.Add(a, uint32(r)+32))
	if kS == -9999999 {
		goto bE
	}
bF:
	kT = *(*int64)(unsafe.Add(a, uint32(r)+40))
	if kT == -9999999 {
		goto bG
	}
bH:
	kU = *(*int64)(unsafe.Add(a, uint32(r)+48))
	if kU == -9999999 {
		goto bI
	}
bJ:
	i = h
	j = e
	k = f
	l = g
	goto b
aQ:
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = 0
	gQ = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gQ
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = gQ
	*(*int64)(unsafe.Add(a, uint32(t))) = 1970
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = aO
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = aO
	i = h
	j = e
	k = f
	l = g
	goto b
aT:
	if v != o {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aB:
	O = aV
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = 15
	if O == 0 {
		cf = fO
		goto z
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if fP == 0 {
		cf = fO
		goto z
	}
	if o&255 != fP {
		goto bM
	}
	jT = *(*int32)(unsafe.Add(a, uint32(O+4)))
	cf = jT
z:
	if cf != 26 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = n + 1
	i = h
	j = e
	k = f
	l = g
	goto b
aG:
	jE = 8927305
	jF = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if jF == o&255 {
		goto bO
	}
	jG = 8927306
	jH = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if jH == o&255 {
		J = jG
		K = 12
		goto c
	}
	jI = 8927307
	jJ = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jJ == o&255 {
		J = jI
		K = 11
		goto c
	}
	fA = 10
	fB = 8927308
	fC = o & 255
	jK = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if base.B2i32(fC == jK)|0 == 0 {
		goto bP
	}
	fH = fB
	cd = fA
bQ:
	if cd == 0 {
		goto bR
	}
	J = fH
	K = cd
c:
	aC = J
	fI = K
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if o&255 == jM {
		goto bT
	}
	fJ = 1
	fK = fI - fJ
	if fK != 0 {
		aC = aC + fJ
		fI = fK
		goto bS
	}
bR:
	fL = 0
bU:
	if fL == 0 {
		goto bV
	}
bW:
	m.StepsLeft = b - 1
	U = Fn1062(m, d+-52, d+-4, 24)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fM = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fM
	*(*int64)(unsafe.Add(a, uint32(p)+212)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = U
	L = 0
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = L
	jP = m.G0
	N = jP - 16
	m.G0 = N
	jQ = *(*int32)(unsafe.Add(a, uint32(p)+216))
	switch jQ - fM {
	case 0, 1:
		goto bX
	case 2:
		goto bY
	default:
	}
	m.StepsLeft = b - 1
	Fn977(m, p, U)
	a = m.M
	b = m.StepsLeft
A:
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(p)+212)) = fN
	*(*int64)(unsafe.Add(a, uint32(p)+176)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = fN
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = L
	m.G0 = N + 16
	i = h
	j = e
	k = f
	l = g
	goto b
a0:
	fy = d + -4
	jA = *(*int32)(unsafe.Add(a, uint32(fy)))
	A = jA
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(aA == 9)|base.B2i32(aA == 32) != 0 {
		ca = 1
		goto B
	}
	if aA != 194 {
		goto b0
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if jD != 160 {
		goto d
	}
	ca = 2
B:
	fz = ca + A
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	A = fz
	goto bZ
aM:
	jq = 8927323
	jr = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if jr == o&255 {
		goto b1
	}
	fl = 10
	fm = 8927324
	fn = o & 255
	js = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(fn == js)|0 == 0 {
		goto b2
	}
	fs = fm
	b7 = fl
b3:
	if b7 == 0 {
		goto b4
	}
	b8 = fs
	b9 = b7
C:
	az = b8
	ft = b9
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if o&255 == ju {
		goto b6
	}
	fu = 1
	fv = ft - fu
	if fv != 0 {
		az = az + fu
		ft = fv
		goto b5
	}
b4:
	fw = 0
b7:
	if fw == 0 {
		goto b8
	}
b9:
	m.StepsLeft = b - 1
	gP = Fn1060(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	if gP != -9999999 {
		goto ca
	}
cb:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 540, 8746162, l1, n)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aL:
	jg = 8927323
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if jh == o&255 {
		goto cc
	}
	e8 = 10
	e9 = 8927324
	fa = o & 255
	ji = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(fa == ji)|0 == 0 {
		goto cd
	}
	ff = e9
	b2 = e8
ce:
	if b2 == 0 {
		goto cf
	}
	b3 = ff
	b4 = b2
D:
	ax = b3
	fg = b4
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if o&255 == jk {
		goto ch
	}
	fh = 1
	fi = fg - fh
	if fi != 0 {
		ax = ax + fh
		fg = fi
		goto cg
	}
cf:
	fj = 0
ci:
	if fj == 0 {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	gO = Fn1060(m, d+-4, 6)
	a = m.M
	b = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if gO != -9999999 {
		goto cl
	}
cm:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 533, 8746119, l1, n)
	a = m.M
	b = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aS:
	i7 = 8927323
	i8 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if i8 == o&255 {
		goto cn
	}
	eV = 10
	eW = 8927324
	eX = o & 255
	i9 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(eX == i9)|0 == 0 {
		goto co
	}
	e2 = eW
	bX = eV
cp:
	if bX == 0 {
		goto cq
	}
	bY = e2
	bZ = bX
E:
	av = bY
	e3 = bZ
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if o&255 == jb {
		goto cs
	}
	e4 = 1
	e5 = e3 - e4
	if e5 != 0 {
		av = av + e4
		e3 = e5
		goto cr
	}
cq:
	e6 = 0
ct:
	if e6 == 0 {
		goto cu
	}
cv:
	m.StepsLeft = b - 1
	gN = Fn1061(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if gN != -9999999 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 532, 8746207, l1, n)
	a = m.M
	b = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aN:
	iY = 8927323
	iZ = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if iZ == o&255 {
		goto cy
	}
	eI = 10
	eJ = 8927324
	eK = o & 255
	i0 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(eK == i0)|0 == 0 {
		goto cz
	}
	eP = eJ
	bS = eI
cA:
	if bS == 0 {
		goto cB
	}
	bT = eP
	bU = bS
F:
	at = bT
	eQ = bU
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if o&255 == i2 {
		goto cD
	}
	eR = 1
	eS = eQ - eR
	if eS != 0 {
		at = at + eR
		eQ = eS
		goto cC
	}
cB:
	eT = 0
cE:
	if eT == 0 {
		goto cF
	}
cG:
	m.StepsLeft = b - 1
	gM = Fn1061(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if gM != -9999999 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 531, 8746026, l1, n)
	a = m.M
	b = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aK:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gH = *(*int64)(unsafe.Add(a, uint32(ep)+24))
	if gH == -9999999 {
		goto cJ
	}
	bI = ep
	T = gH
cK:
	bJ = 0
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = n + bJ
	bK = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	er = bK & 255
	if er == 0 {
		goto l
	}
	es = 8564592
	et = 5
	eu = bK & 255
	iS = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if base.B2i32(eu == iS)|0 == 0 {
		goto cM
	}
	ez = es
	bN = et
cN:
	if bN == 0 {
		goto cO
	}
	eA = ez
	eB = bN
cP:
	aq = eA
	eC = eB
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bK&255 == iU {
		goto cR
	}
	eD = 1
	eE = eC - eD
	if eE != 0 {
		aq = aq + eD
		eC = eE
		goto cQ
	}
cO:
	eF = 0
cS:
	if eF == 0 {
		goto cT
	}
	if T == 12 {
		goto cU
	}
	gI = 0
cV:
	gJ = 12
	if T != gJ {
		goto cW
	}
	gK = 0
cX:
	if er|32 == 97 {
		goto cY
	}
	gL = gK
cZ:
	ar = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ar
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bO != 46 {
		goto c0
	}
	eH = I + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eH
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	if iV|32 != 109 {
		goto l
	}
	bP = I + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bP
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if iW == 46 {
		cx = bP
		goto j
	}
l:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 530, 8745797, l1, n)
	a = m.M
	b = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
aJ:
	iH = 8927323
	iI = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if iI == o&255 {
		goto c1
	}
	ed = 10
	ee = 8927324
	ef = o & 255
	iJ = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(ef == iJ)|0 == 0 {
		goto c2
	}
	ek = ee
	bF = ed
c3:
	if bF == 0 {
		goto c4
	}
	bG = ek
	bH = bF
G:
	ao = bG
	el = bH
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if o&255 == iL {
		goto c6
	}
	em = 1
	en = el - em
	if en != 0 {
		ao = ao + em
		el = en
		goto c5
	}
c4:
	eo = 0
c7:
	if eo == 0 {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	gG = Fn1060(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iO)+24)) = gG
	if gG == -9999999 {
		goto da
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iQ)+184)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aI:
	ix = 8927323
	iy = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if iy == o&255 {
		goto db
	}
	d0 = 10
	d1 = 8927324
	d2 = o & 255
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(d2 == iz)|0 == 0 {
		goto dc
	}
	d7 = d1
	bA = d0
dd:
	if bA == 0 {
		goto de
	}
	bB = d7
	bC = bA
H:
	am = bB
	d8 = bC
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if o&255 == iB {
		goto dg
	}
	d9 = 1
	ea = d8 - d9
	if ea != 0 {
		am = am + d9
		d8 = ea
		goto df
	}
de:
	eb = 0
dh:
	if eb == 0 {
		goto di
	}
dj:
	m.StepsLeft = b - 1
	gF = Fn1060(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iE)+24)) = gF
	if gF == -9999999 {
		goto dk
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kK = *(*int64)(unsafe.Add(a, uint32(ec)+24))
	if 13 <= kK {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ec)+184)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
a3:
	ij = 8927305
	ik = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if ik == o&255 {
		goto dm
	}
	il = 8927306
	im = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if im == o&255 {
		G = il
		H = 12
		goto e
	}
	in = 8927307
	io = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if io == o&255 {
		G = in
		H = 11
		goto e
	}
	dN = 10
	dO = 8927308
	dP = o & 255
	ip = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if base.B2i32(dP == ip)|0 == 0 {
		goto dn
	}
	dU = dO
	bx = dN
do:
	if bx == 0 {
		goto dp
	}
	G = dU
	H = bx
e:
	ak = G
	dV = H
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if o&255 == ir {
		goto dr
	}
	dW = 1
	dX = dV - dW
	if dX != 0 {
		ak = ak + dW
		dV = dX
		goto dq
	}
dp:
	dY = 0
ds:
	if dY == 0 {
		goto dt
	}
du:
	dZ = d + -52
	m.StepsLeft = b - 1
	gE = Fn1062(m, dZ, d+-4, 19)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(iu))) = gE
	if gE == -9999999 {
		goto dv
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(iw)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
a2:
	h8 = 8927323
	h9 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if h9 == o&255 {
		goto dw
	}
	dB = 10
	dC = 8927324
	dD = o & 255
	ia = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(dD == ia)|0 == 0 {
		goto dx
	}
	dI = dC
	bs = dB
dy:
	if bs == 0 {
		goto dz
	}
	bt = dI
	bu = bs
I:
	ai = bt
	dJ = bu
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if o&255 == ic {
		goto dB
	}
	dK = 1
	dL = dJ - dK
	if dL != 0 {
		ai = ai + dK
		dJ = dL
		goto dA
	}
dz:
	dM = 0
dC:
	if dM == 0 {
		goto dD
	}
dE:
	m.StepsLeft = b - 1
	gD = Fn1060(m, d+-4, 4)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(ig))) = gD
	if gD == -9999999 {
		goto dF
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ii)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	hY = 8927323
	hZ = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if hZ == o&255 {
		goto dG
	}
	dp = 10
	dq = 8927324
	dr = o & 255
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(dr == h0)|0 == 0 {
		goto dH
	}
	dw = dq
	bn = dp
dI:
	if bn == 0 {
		goto dJ
	}
	bo = dw
	bp = bn
J:
	af = bo
	dx = bp
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if o&255 == h2 {
		goto dL
	}
	dy = 1
	dz = dx - dy
	if dz != 0 {
		af = af + dy
		dx = dz
		goto dK
	}
dJ:
	dA = 0
dM:
	if dA == 0 {
		goto dN
	}
dO:
	m.StepsLeft = b - 1
	gC = Fn1061(m, d+-4, 2, d+-56)
	a = m.M
	b = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(h5))) = gC
	if gC == -9999999 {
		goto dP
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(ag)+188)) = 1
	S = *(*int64)(unsafe.Add(a, uint32(ag)))
	if base.B2i32(99 < S)|base.B2i32(S == -9999999) != 0 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 3 < h7 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	if S <= 69 {
		goto dQ
	}
	*(*int64)(unsafe.Add(a, uint32(ag))) = S + 1900
	i = h
	j = e
	k = f
	l = g
	goto b
aW:
	m.StepsLeft = b - 1
	dn = Fn1069(m, d+-4)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if dn == 0 {
		goto dR
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(do)+188)) = 1
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = base.I64_extend_i32_s(dn)
	i = h
	j = e
	k = f
	l = g
	goto b
aO:
	hM = 8927323
	hN = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if hN == o&255 {
		goto dS
	}
	db = 10
	dc = 8927324
	dd = o & 255
	hO = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(dd == hO)|0 == 0 {
		goto dT
	}
	di = dc
	bi = db
dU:
	if bi == 0 {
		goto dV
	}
	bj = di
	bk = bi
K:
	ad = bj
	dj = bk
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if o&255 == hQ {
		goto dX
	}
	dk = 1
	dl = dj - dk
	if dl != 0 {
		ad = ad + dk
		dj = dl
		goto dW
	}
dV:
	dm = 0
dY:
	if dm == 0 {
		goto dZ
	}
d0:
	m.StepsLeft = b - 1
	gB = Fn1060(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hT)+8)) = gB
	if gB == -9999999 {
		goto d1
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hV)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aE:
	hA = 8927323
	hB = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if hB == o&255 {
		goto d2
	}
	cZ = 10
	c0 = 8927324
	c1 = o & 255
	hC = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(c1 == hC)|0 == 0 {
		goto d3
	}
	c6 = c0
	bc = cZ
d4:
	if bc == 0 {
		goto d5
	}
	bd = c6
	be = bc
L:
	ab = bd
	c7 = be
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if o&255 == hE {
		goto d7
	}
	c8 = 1
	c9 = c7 - c8
	if c9 != 0 {
		ab = ab + c8
		c7 = c9
		goto d6
	}
d5:
	da = 0
d8:
	if da == 0 {
		goto d9
	}
ea:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kI = *(*int64)(unsafe.Add(a, uint32(hG)))
	if kI == -9999999 {
		goto eb
	}
ec:
	m.StepsLeft = b - 1
	gz = Fn1060(m, d+-4, 3)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if gz == -9999999 {
		goto ed
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kJ = *(*int64)(unsafe.Add(a, uint32(bf)))
	if kJ == -9999999 {
		i = h
		j = e
		k = f
		l = g
		goto b
	}
	gA = 1
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = gA
	*(*int32)(unsafe.Add(a, uint32(bf)+188)) = 1
	hK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(hK)+16)) = gz + gA
	hL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn993(m, hL)
	a = m.M
	b = m.StepsLeft
	i = h
	j = e
	k = f
	l = g
	goto b
aF:
	z = d + -4
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	cX = hr - 9
	if int32(1)<<(uint(cX)%32)&8388639 != 0 {
		goto ee
	}
	cY = 0
ef:
	if cY != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	hs = Fn1012(m, cW, 8747865)
	a = m.M
	b = m.StepsLeft
	if hs == 0 {
		goto m
	}
	ht = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hu = Fn1012(m, ht, 8742674)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		goto m
	}
	hv = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hw = Fn1012(m, hv, 8430406)
	a = m.M
	b = m.StepsLeft
	if hw == 0 {
		goto m
	}
	hx = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	hy = Fn1012(m, hx, 8639382)
	a = m.M
	b = m.StepsLeft
	if hy != 0 {
		goto M
	}
m:
	hz = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = hz + 2
M:
	i = h
	j = e
	k = f
	l = g
	goto b
aC:
	hh = 8927323
	hi = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if hi == o&255 {
		goto eg
	}
	cK = 10
	cL = 8927324
	cM = o & 255
	hj = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(cM == hj)|0 == 0 {
		goto eh
	}
	cR = cL
	a7 = cK
ei:
	if a7 == 0 {
		goto ej
	}
	a8 = cR
	a9 = a7
N:
	Z = a8
	cS = a9
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if o&255 == hl {
		goto el
	}
	cT = 1
	cU = cS - cT
	if cU != 0 {
		Z = Z + cT
		cS = cU
		goto ek
	}
ej:
	cV = 0
em:
	if cV == 0 {
		goto en
	}
eo:
	m.StepsLeft = b - 1
	gy = Fn1060(m, d+-4, 2)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(ho)+16)) = gy
	if gy == -9999999 {
		goto ep
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(hq)+188)) = 1
	i = h
	j = e
	k = f
	l = g
	goto b
aV:
	m.StepsLeft = b - 1
	cJ = Fn1070(m, d+-4)
	a = m.M
	b = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	if cJ == 0 {
		goto eq
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(X)+196)) = a4
	*(*int32)(unsafe.Add(a, uint32(X)+168)) = a4
	hg = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+128)) = hg
	*(*int32)(unsafe.Add(a, uint32(X)+132)) = a4
	i = h
	j = e
	k = f
	l = g
	goto b
aA:
	F = F + 8
	goto az
eq:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 520, 8745429, l1, n)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
eg:
	a8 = hh
	a9 = 11
	goto N
eh:
	Y = cL
	a5 = cK
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Y)))
	cN = hk ^ cM*16843009
	cO = -2139062144
	if (16843008-cN|cN)&cO != cO {
		a8 = Y
		a9 = a5
		goto N
	}
	cP = 4
	cQ = Y + cP
	a6 = a5 - cP
	if 3 < uint32(a6) {
		Y = cQ
		a5 = a6
		goto er
	}
	cR = cQ
	a7 = a6
	goto ei
el:
	cV = Z
	goto em
en:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 521, 8745394, l1, n)
	a = m.M
	b = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
ee:
	cY = base.B2i32(uint32(cX) <= 23)
	goto ef
d2:
	bd = hA
	be = 11
	goto L
d3:
	aa = c0
	ba = cZ
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aa)))
	c2 = hD ^ c1*16843009
	c3 = -2139062144
	if (16843008-c2|c2)&c3 != c3 {
		bd = aa
		be = ba
		goto L
	}
	c4 = 4
	c5 = aa + c4
	bb = ba - c4
	if 3 < uint32(bb) {
		aa = c5
		ba = bb
		goto es
	}
	c6 = c5
	bc = bb
	goto d4
d7:
	da = ab
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto ea
eb:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 529, 8744934, l1, n)
	a = m.M
	b = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 522, 8745596, l1, n)
	a = m.M
	b = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dS:
	bj = hM
	bk = 11
	goto K
dT:
	ac = dc
	bg = db
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ac)))
	de = hP ^ dd*16843009
	df = -2139062144
	if (16843008-de|de)&df != df {
		bj = ac
		bk = bg
		goto K
	}
	dg = 4
	dh = ac + dg
	bh = bg - dg
	if 3 < uint32(bh) {
		ac = dh
		bg = bh
		goto et
	}
	di = dh
	bi = bh
	goto dU
dX:
	dm = ad
	goto dY
dZ:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 523, 8745954, l1, n)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dR:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 524, 8745991, l1, n)
	a = m.M
	b = m.StepsLeft
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dG:
	bo = hY
	bp = 11
	goto J
dH:
	ae = dq
	bl = dp
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ds = h1 ^ dr*16843009
	dt = -2139062144
	if (16843008-ds|ds)&dt != dt {
		bo = ae
		bp = bl
		goto J
	}
	du = 4
	dv = ae + du
	bm = bl - du
	if 3 < uint32(bm) {
		ae = dv
		bl = bm
		goto eu
	}
	dw = dv
	bn = bm
	goto dI
dL:
	dA = af
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 525, 8745678, l1, n)
	a = m.M
	b = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dQ:
	*(*int64)(unsafe.Add(a, uint32(ag))) = S + 2000
	i = h
	j = e
	k = f
	l = g
	goto b
dw:
	bt = h8
	bu = 11
	goto I
dx:
	ah = dC
	bq = dB
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ah)))
	dE = ib ^ dD*16843009
	dF = -2139062144
	if (16843008-dE|dE)&dF != dF {
		bt = ah
		bu = bq
		goto I
	}
	dG = 4
	dH = ah + dG
	br = bq - dG
	if 3 < uint32(br) {
		ah = dH
		bq = br
		goto ev
	}
	dI = dH
	bs = br
	goto dy
dB:
	dM = ai
	goto dC
dD:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 526, 8745641, l1, n)
	a = m.M
	b = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dm:
	G = ij
	H = 13
	goto e
dn:
	aj = dO
	bv = dN
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aj)))
	dQ = iq ^ dP*16843009
	dR = -2139062144
	if (16843008-dQ|dQ)&dR != dR {
		G = aj
		H = bv
		goto e
	}
	dS = 4
	dT = aj + dS
	bw = bv - dS
	if 3 < uint32(bw) {
		aj = dT
		bv = bw
		goto ew
	}
	dU = dT
	bx = bw
	goto do
dr:
	dY = ak
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn1072(m, dZ, 526, 8745714, l1, n)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
db:
	bB = ix
	bC = 11
	goto H
dc:
	al = d1
	by = d0
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iA = *(*int32)(unsafe.Add(a, uint32(al)))
	d3 = iA ^ d2*16843009
	d4 = -2139062144
	if (16843008-d3|d3)&d4 != d4 {
		bB = al
		bC = by
		goto H
	}
	d5 = 4
	d6 = al + d5
	bz = by - d5
	if 3 < uint32(bz) {
		al = d6
		by = bz
		goto ex
	}
	d7 = d6
	bA = bz
	goto dd
dg:
	eb = am
	goto dh
di:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 527, 8745519, l1, n)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
dl:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 528, 8958551, l1, n)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
c1:
	bG = iH
	bH = 11
	goto G
c2:
	an = ee
	bD = ed
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iK = *(*int32)(unsafe.Add(a, uint32(an)))
	eg = iK ^ ef*16843009
	eh = -2139062144
	if (16843008-eg|eg)&eh != eh {
		bG = an
		bH = bD
		goto G
	}
	ei = 4
	ej = an + ei
	bE = bD - ei
	if 3 < uint32(bE) {
		an = ej
		bD = bE
		goto ey
	}
	ek = ej
	bF = bE
	goto c3
c6:
	eo = ao
	goto c7
c8:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto c9
da:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 527, 8745519, l1, n)
	a = m.M
	b = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
cJ:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 529, 8744882, l1, n)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kL = *(*int64)(unsafe.Add(a, uint32(eq)+24))
	bI = eq
	T = kL
	goto cK
cM:
	ap = es
	bL = et
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ap)))
	ev = iT ^ eu*16843009
	ew = -2139062144
	if (16843008-ev|ev)&ew != ew {
		eA = ap
		eB = bL
		goto cP
	}
	ex = 4
	ey = ap + ex
	bM = bL - ex
	if 3 < uint32(bM) {
		ap = ey
		bL = bM
		goto ez
	}
	ez = ey
	bN = bM
	goto cN
cR:
	eF = aq
	goto cS
cT:
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = I + eG
	bJ = bJ + eG
	goto cL
cU:
	gI = -12
	goto cV
cW:
	gK = gJ
	goto cX
cY:
	gL = gI
	goto cZ
c0:
	if bO == 109 {
		cx = ar
		goto j
	}
	if bO != 77 {
		goto l
	}
	cx = ar
	goto j
cy:
	bT = iY
	bU = 11
	goto F
cz:
	as = eJ
	bQ = eI
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(as)))
	eL = i1 ^ eK*16843009
	eM = -2139062144
	if (16843008-eL|eL)&eM != eM {
		bT = as
		bU = bQ
		goto F
	}
	eN = 4
	eO = as + eN
	bR = bQ - eN
	if 3 < uint32(bR) {
		as = eO
		bQ = bR
		goto eA
	}
	eP = eO
	bS = bR
	goto cA
cD:
	eT = at
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	goto cG
eB:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eU)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(eU)+32)) = gM
	i = h
	j = e
	k = f
	l = g
	goto b
cH:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i5 == 2 {
		goto eB
	}
	goto cI
cn:
	bY = i7
	bZ = 11
	goto E
co:
	au = eW
	bV = eV
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = *(*int32)(unsafe.Add(a, uint32(au)))
	eY = ja ^ eX*16843009
	eZ = -2139062144
	if (16843008-eY|eY)&eZ != eZ {
		bY = au
		bZ = bV
		goto E
	}
	e0 = 4
	e1 = au + e0
	bW = bV - e0
	if 3 < uint32(bW) {
		au = e1
		bV = bW
		goto eC
	}
	e2 = e1
	bX = bW
	goto cp
cs:
	e6 = av
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	goto cv
eD:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(e7)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(e7)+40)) = gN
	i = h
	j = e
	k = f
	l = g
	goto b
cw:
	je = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if je == 2 {
		goto eD
	}
	goto cx
cc:
	b3 = jg
	b4 = 11
	goto D
cd:
	aw = e9
	b0 = e8
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aw)))
	fb = jj ^ fa*16843009
	fc = -2139062144
	if (16843008-fb|fb)&fc != fc {
		b3 = aw
		b4 = b0
		goto D
	}
	fd = 4
	fe = aw + fd
	b1 = b0 - fd
	if 3 < uint32(b1) {
		aw = fe
		b0 = b1
		goto eE
	}
	ff = fe
	b2 = b1
	goto ce
ch:
	fj = ax
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	goto ck
eF:
	m.StepsLeft = b - 1
	lm = Fn24475(m, float64(10), base.F64_convert_i32_s(6-fk))
	a = m.M
	b = m.StepsLeft
	jp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(jp)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(lm, base.F64_convert_i64_s(gO)))
	i = h
	j = e
	k = f
	l = g
	goto b
cl:
	jn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fk = jn - n
	if 0 < fk {
		goto eF
	}
	goto cm
b1:
	b8 = jq
	b9 = 11
	goto C
b2:
	ay = fm
	b5 = fl
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ay)))
	fo = jt ^ fn*16843009
	fp = -2139062144
	if (16843008-fo|fo)&fp != fp {
		b8 = ay
		b9 = b5
		goto C
	}
	fq = 4
	fr = ay + fq
	b6 = b5 - fq
	if 3 < uint32(b6) {
		ay = fr
		b5 = b6
		goto eG
	}
	fs = fr
	b7 = b6
	goto b3
b6:
	fw = az
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	goto b9
eH:
	m.StepsLeft = b - 1
	ln = Fn24475(m, float64(10), base.F64_convert_i32_s(3-fx))
	a = m.M
	b = m.StepsLeft
	jz = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(jz)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(ln, base.F64_convert_i64_s(gP)), float64(1000)))
	i = h
	j = e
	k = f
	l = g
	goto b
ca:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fx = jx - n
	if 0 < fx {
		goto eH
	}
	goto cb
eI:
	i = h
	j = e
	k = f
	l = g
	goto b
d:
	goto eI
b0:
	if aA != 226 {
		goto d
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if jB != 128 {
		goto d
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if jC != 175 {
		goto d
	}
	ca = 3
	goto B
bO:
	J = jE
	K = 13
	goto c
bP:
	aB = fB
	cb = fA
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aB)))
	fD = jL ^ fC*16843009
	fE = -2139062144
	if (16843008-fD|fD)&fE != fE {
		J = aB
		K = cb
		goto c
	}
	fF = 4
	fG = aB + fF
	cc = cb - fF
	if 3 < uint32(cc) {
		aB = fG
		cb = cc
		goto eJ
	}
	fH = fG
	cd = cc
	goto bQ
bT:
	fL = aC
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 519, 8979182, l1, n)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	goto bW
bY:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ce
	jR = *(*int32)(unsafe.Add(a, uint32(p)+64))
	m.StepsLeft = b - 1
	jS = Fn974(m, U, jR, N+12, ce, ce)
	a = m.M
	b = m.StepsLeft
	kM = *(*int64)(unsafe.Add(a, uint32(p)+176))
	kN = int64(*(*int32)(unsafe.Add(a, uint32(N)+12)))
	m.StepsLeft = b - 1
	Fn977(m, p, kM+kN)
	a = m.M
	b = m.StepsLeft
	goto A
bX:
	m.StepsLeft = b - 1
	Fn977(m, p, base.I64_extend_i32_s(int32(0))+(U+base.I64_extend_i32_s(L)))
	a = m.M
	b = m.StepsLeft
	goto A
bM:
	O = O + 8
	goto bL
bN:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 534, 8746245, l1, n)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bK:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 534, 8745827, l1, n)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bw:
	*(*int64)(unsafe.Add(a, uint32(r))) = 1970
	goto bx
by:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 1
	goto bz
bA:
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 1
	goto bB
bC:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 0
	goto bD
bE:
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 0
	goto bF
bG:
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = 0
	goto bH
bI:
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = 0
	goto bJ
bu:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 535, 8764530, l1, n)
	a = m.M
	b = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
bv:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 536, 8745555, l1, n)
	a = m.M
	b = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	i = fR
	j = e
	k = f
	l = g
	goto b
bn:
	aG = jY
	aH = 19
	goto k
bo:
	aF = fT
	cg = fS
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	fV = j3 ^ fU*16843009
	fW = -2139062144
	if (16843008-fV|fV)&fW != fW {
		aG = aF
		aH = cg
		goto k
	}
	fX = 4
	fY = aF + fX
	ch = cg - fX
	if 3 < uint32(ch) {
		aF = fY
		cg = ch
		goto eK
	}
	fZ = fY
	ci = ch
	goto bp
bs:
	f3 = aI
	goto bt
bl:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 541, 8745756, l1, n)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = -9999999
	goto b
bi:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 542, 8745914, l1, n)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	i = h
	j = e
	k = -9999999
	l = g
	goto b
bj:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 543, 8952237, l1, n)
	a = m.M
	b = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto bk
bf:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 544, 8745868, l1, n)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	i = h
	j = -9999999
	k = f
	l = g
	goto b
bg:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 545, 8934257, l1, n)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	goto bh
be:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 514, 8683088, l1, n)
	a = m.M
	b = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	i = h
	j = e
	k = f
	l = g
	goto b
O:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(cl)+68)) = f8
	*(*int64)(unsafe.Add(a, uint32(cl)+212)) = 4294967297
	m.StepsLeft = b - 1
	kn = Fn24540(m, n+1, f8, 10)
	a = m.M
	b = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(f9)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(f9)+56)) = kn * f7
	i = h
	j = e
	k = f
	l = g
	goto b
eL:
	f7 = -60
	goto O
bc:
	aJ = n + 1
eM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aJ
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if uint32((kl-48)&255) < 10 {
		aJ = aJ + 1
		goto eM
	}
	switch a1 - 43 {
	case 0:
		f7 = 60
		goto O
	default:
		goto bd
	case 2:
		goto eL
	}
a5:
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 537, 8642109, l1, n)
	a = m.M
	b = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	goto a6
T:
	m.StepsLeft = b - 1
	Fn1075(m, d+-52, 282, 8813289, l1, q)
	a = m.M
	b = m.StepsLeft
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	goto U
aa:
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kY = *(*int64)(unsafe.Add(a, uint32(s)))
	if kY == -9999999 {
		goto eN
	}
eO:
	kZ = *(*int64)(unsafe.Add(a, uint32(s)+8))
	if kZ == -9999999 {
		goto eP
	}
eQ:
	k0 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if k0 == -9999999 {
		goto eR
	}
eS:
	k1 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	if k1 == -9999999 {
		goto eT
	}
eU:
	k2 = *(*int64)(unsafe.Add(a, uint32(s)+32))
	if k2 == -9999999 {
		goto eV
	}
eW:
	k3 = *(*int64)(unsafe.Add(a, uint32(s)+40))
	if k3 == -9999999 {
		goto eX
	}
eY:
	k4 = *(*int64)(unsafe.Add(a, uint32(s)+48))
	if k4 == -9999999 {
		goto eZ
	}
e0:
	aK = 0
	goto i
Z:
	gf = 0
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = gf
	gR = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gR
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = gR
	*(*int64)(unsafe.Add(a, uint32(u))) = 1970
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = aP
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = aP
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = aP
	aK = gf
	goto i
Y:
	P = P + 8
	goto X
eN:
	*(*int64)(unsafe.Add(a, uint32(s))) = 1970
	goto eO
eP:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 1
	goto eQ
eR:
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 1
	goto eS
eT:
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 0
	goto eU
eV:
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = 0
	goto eW
eX:
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 0
	goto eY
eZ:
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = 0
	goto e0
ac:
	k6 = *(*int64)(unsafe.Add(a, uint32(w)+32))
	if k6 != -9999999 {
		goto P
	}
	k7 = *(*int64)(unsafe.Add(a, uint32(w)+40))
	if k7 != -9999999 {
		goto P
	}
	k8 = *(*int64)(unsafe.Add(a, uint32(w)+48))
	if k8 == -9999999 {
		co = w
		goto s
	}
P:
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = 0
	kv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aL = kv
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(aL)+32)) = 0
	kw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aM = kw
	goto af
ag:
	*(*int64)(unsafe.Add(a, uint32(aM)+40)) = 0
	kx = *(*int32)(unsafe.Add(a, uint32(c)+52))
	R = kx
	goto ah
n:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gZ = *(*int64)(unsafe.Add(a, uint32(cv)+24))
	if gZ == -9999999 {
		goto f
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(cv)+32))
	if g0 == -9999999 {
		goto f
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(cv)+40))
	if g1 == -9999999 {
		goto f
	}
	g2 = 60
	if base.B2i32(uint64(gZ) < 24)&base.B2i32(uint64(g0) < uint64(g2))&base.B2i32(uint64(g1) < uint64(g2)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1075(m, d+-52, 258, 8752697, l1, q)
	a = m.M
	b = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
f:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	g3 = *(*int64)(unsafe.Add(a, uint32(cw)))
	if g3 == -9999999 {
		goto g
	}
	cC = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	if cC == -9999999 {
		goto g
	}
	cD = *(*int64)(unsafe.Add(a, uint32(cw)+16))
	if cD == -9999999 {
		goto g
	}
	if base.B2i32(uint64(cC-13) < 18446744073709551604)|base.B2i32(cD <= 0) != 0 {
		goto e1
	}
	m.StepsLeft = b - 1
	ll = Fn986(m, g3, cC)
	a = m.M
	b = m.StepsLeft
	gm = base.B2i32(cD <= ll)
e2:
	if gm != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1075(m, d+-52, 259, 8752669, l1, q)
	a = m.M
	b = m.StepsLeft
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
g:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if l2 != 0 {
		goto e3
	}
	m.StepsLeft = b - 1
	Fn1007(m, gn)
	a = m.M
	b = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
e4:
	kG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.G0 = c - -64
	goto ab
t:
	gl = -9999999
	if base.B2i32(f == gl)&base.B2i32(e == gl) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1075(m, d+-52, 259, 8752669, l1, q)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	goto n
ai:
	cp = -9999999
	if base.B2i32(base.B2i32(f != cp)|base.B2i32(g != cp) == 0)&base.B2i32(e == cp) != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1072(m, d+-52, 549, 8756076, l1, q)
	a = m.M
	b = m.StepsLeft
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	goto aj
al:
	gg = 1
	goto am
an:
	gh = 1
	goto ao
ap:
	gU = cy - gS
	goto aq
as:
	cr = gj
	D = aQ
	aS = aR
e5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cr&1 != 0 {
		goto e6
	}
	cz = 365
e7:
	if cz < aS {
		goto e8
	}
	if cr&1 != 0 {
		goto e9
	}
	gk = 9508180
fa:
	cs = gk
	cA = 1
	aT = aS
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(B+8))) = cA
	gW = int64(*(*int32)(unsafe.Add(a, uint32(cs))))
	if gW < aT {
		goto fc
	}
	*(*int64)(unsafe.Add(a, uint32(B+16))) = aT
	goto n
o:
	cr = ct
	D = D + 1
	aS = aS - cz
	goto e5
e6:
	cz = 366
	goto e7
e8:
	*(*int64)(unsafe.Add(a, uint32(B))) = D
	if base.B2i32(D&3 == 0) == 0 {
		goto fd
	}
	li = base.I64_rem_s(D, int64(100))
	if base.B2i32(li == 0) == 0 {
		goto fe
	}
	lj = base.I64_rem_s(D, int64(400))
	ct = base.B2i32(lj == 0)
	goto o
fd:
	ct = 0
	goto o
fe:
	ct = 1
	goto o
e9:
	gk = 9508116
	goto fa
fc:
	cs = cs + 4
	cA = cA + 1
	aT = aT - gW
	goto fb
at:
	cu = 0
	cB = 365
	goto w
au:
	cu = 1
	cB = 366
	goto w
av:
	gY = 366
	goto aw
e1:
	gm = 0
	goto e2
e3:
	*(*int32)(unsafe.Add(a, uint32(l2))) = gn
	goto e4
}
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, ex, c, cn, ey, e, aQ, x, co, u, ez, eA, bi, bj, bk, bl int32
	var D, L, N, aR, al, E, aS, cp, bm, aT, bn, cq, ab, eB, bo, eC int32
	var cr, cs, ct, cu, bp, cv, cw, aU, aV, am, T, ac, aW, aX, cx, eD int32
	var eE, bq, cy, eF, an, br, cz, cA, cB, O, bs, cC, ao, cD, cE, aY int32
	var cF, cG, bt, cH, cI, cJ, eG, eH, cK, eI, eJ, eK, cL, aZ, cM, cN int32
	var eL, ap, cO, cP, eM, cQ, cR, cS, eN, cT, ad, cU, eO, eP, cV, ae int32
	var cW, cX, eQ, aq, eR, eS, eT, bu, cY, bv, bw, cZ, c0, eU, bx, by int32
	var c1, c2, eV, c3, eW, eX, eY, eZ, e0, c4, c5, c6, c7, c8, e1, e2 int32
	var e3, e4, c9, da, af, ar, y, z, P, A, ag, as, bz, a0, e5, db int32
	var bA, a1, dc, dd, e6, e7, bB, e8, de, a2, bC, d, v, df, e9, fa int32
	var dg, dh, fb, a3, at, w, di, dj, fc, a4, ah, bD, dk, dl, au, fd int32
	var fe, ff, fg, dm, dn, do, dp, q, i, t, g, h, dq, dr, ds, a5 int32
	var dt, du, fh, f, bE, bF, bG, dv, dw, dx, dy, dz, av, dA, dB, aw int32
	var fi, fj, fk, ax, ay, fl, dC, fm, fn, dD, dE, dF, ai, B, bH, bI int32
	var a6, bJ, bK, az, aA, dG, dH, fo, aj, ak, U, dI, bL, fp, dJ, dK int32
	var bM, aB, dL, fq, dM, dN, aC, fr, fs, ft, fu, dO, dP, V, r, j int32
	var Q, I, bN, dQ, dR, a7, bO, dS, bP, R, S, bQ, bR, fv, J, F int32
	var G, s, bS, fw, dT, H, bT, bU, aD, fx, dU, fy, fz, dV, dW, bV int32
	var aE, fA, fB, fC, dX, aF, aG, fD, dY, fE, fF, dZ, d0, bW, aH, fG int32
	var fH, fI, fJ, d1, fK, bX, fL, W, a8, bY, d2, a9, fM, bZ, d3, b0 int32
	var b1, d4, b2, aI, b3, b4, b5, d5, d6, aJ, fN, d7, fO, fP, aK, ba int32
	var d8, d9, ea, eb, ec, K, b6, X, Y, Z, bb, bc, ed, fQ, b7, fR int32
	var ee, ef, eg, b8, b9, ca, bd, eh, ei, ej, ek, aL, el, be, cb, cc int32
	var bf, cd, fS, em, fT, ce, fU, en, eo, ep, eq, er, es, aa, fV, fW int32
	var et, eu, aM, fX, fY, fZ, aN, aO, f0, ev, f1, f2, bg, f3, k, l int32
	var n, o, p, ew, cf, cg, ch, ci, cj, ck, f4, bh, f5, cl, f6, aP int32
	var cm float64
	_, _, _, _ = eD, eY, fy, fM
	C = 0
	ex = m.G0
	c = ex - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = -1
	cn = c + 88
	ey = m.G0
	e = ey - 144
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l1
	if l2 < C {
		goto S
	}
	aQ = C
T:
	x = l2 - aQ
	co = 0
	if co < x {
		goto U
	}
	u = co
V:
	if u < 17 {
		goto W
	}
	m.StepsLeft = b - 1
	ez = Fn5037(m, 4, u, 0)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bi = ez
	bj = u
X:
	bk = bj
	bl = bi
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bk != 0 {
		goto Z
	}
	D = l1
	L = bi
	N = bj
	aR = C
	al = C
	E = C
	aS = C
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cp != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = D
	if E != 0 {
		goto ab
	}
	cE = al
ac:
	if u != 0 {
		goto ad
	}
	aY = cE
ae:
	if cn != 0 {
		goto af
	}
ag:
	cF = 0
	if cF < aY {
		goto ah
	}
	cG = cF
ai:
	bt = L
	cH = cG + 1
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = cH - 1
	if cI == 0 {
		goto ak
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 2 <= cJ {
		goto al
	}
	if cJ|E != 0 {
		bt = bt + 4
		cH = cI
		goto aj
	}
	m.StepsLeft = b - 1
	Fn4529(m, 8485438, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
e:
	cZ = -2
	if L == e - -64 {
		bx = cZ
		goto s
	}
	c0 = cZ
am:
	m.StepsLeft = b - 1
	Fn4986(m, L)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	bx = c0
s:
	m.G0 = e + 144
	if bx != 0 {
		goto an
	}
	eY = base.B2i32(x <= 0)
	if x <= 0 {
		goto ao
	}
	c9 = aQ - 1
ap:
	if x <= 0 {
		goto aq
	}
	da = aQ
ar:
	af = l1
	ar = da
	y = l0
	z = C
	P = C
	A = C
	ag = C
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if as == 0 {
		goto i
	}
	bz = af + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bz
	if 5 <= uint32(as-9) {
		goto at
	}
au:
	a0 = y
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	db = e5 - 9
	if base.B2i32(23 < uint32(db))|base.B2i32(int32(1)<<(uint(db)%32)&8388639 == 0) != 0 {
		cf = ar
		cg = a0
		ch = z
		ci = P
		cj = A
		ck = ag
		goto m
	}
	a0 = a0 + 1
	goto av
g:
	m.G0 = c + 96
	m.StepsLeft = b
	return aP
S:
	aQ = 256
	goto T
U:
	u = x
	goto V
W:
	bi = e - -64
	bj = 16
	goto X
a:
	m.StepsLeft = b
	return 0
Z:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bk = bk - 1
	bl = bl + 4
	goto Y
t:
	c2 = by + T<<2
	eV = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = eV + c3
	eW = *(*int32)(unsafe.Add(a, uint32(e)+140))
	D = eW
	L = by
	N = c1
	aR = am
	al = T + c3
	E = ac
	aS = aW
	goto h
u:
	if aX != 0 {
		D = cV
		aR = am
		al = T
		E = ac
		aS = aW
		goto h
	}
	if T < N {
		by = L
		c1 = N
		goto t
	}
	if ac != 0 {
		goto aw
	}
	ae = N + 16
ax:
	if e - -64 == L {
		goto ay
	}
	m.StepsLeft = b - 1
	eS = Fn5035(m, L, ae<<2)
	a = m.M
	b = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bu = eS
az:
	if N < ae {
		goto aA
	}
	cY = N
aB:
	bv = cY - N
	bw = bu + N<<2
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bv != 0 {
		goto aD
	}
	by = bu
	c1 = ae
	goto t
aE:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ad
	cV = ad
	goto u
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_extend8_s(ao)
	m.StepsLeft = b - 1
	Fn4529(m, 9022431, e+32)
	a = m.M
	b = m.StepsLeft
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto e
j:
	m.StepsLeft = b - 1
	Fn4529(m, 8649998, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto e
v:
	if cO&255 != 93 {
		goto aG
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eM == 0 {
		goto j
	}
	cQ = ap + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cQ
	cR = ap
	cS = cQ
aH:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	cT = eN
	ad = cS
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cT&255 == 93 {
		goto aE
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cU != 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = ad
	goto j
aK:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ap = aZ
	cO = eL
	cP = O
	goto v
w:
	cV = O
	goto u
aL:
	if base.B2i32(ao == 88)|base.B2i32(uint32(ao-68) < 2) != 0 {
		goto w
	}
	if ao != 91 {
		goto aF
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cL == 0 {
		goto j
	}
	aZ = O + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = aZ
	if cL != 94 {
		goto aK
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cM == 0 {
		goto j
	}
	cN = O + 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cN
	ap = cN
	cO = cM
	cP = aZ
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 8485553
	m.StepsLeft = b - 1
	Fn4529(m, 8527715, e+48)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto e
aM:
	m.StepsLeft = b - 1
	Fn4529(m, 8485600, 0)
	a = m.M
	b = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8715925
	m.StepsLeft = b - 1
	Fn4529(m, 8527715, e+16)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto e
aN:
	if am == 0 {
		goto aM
	}
	goto n
aa:
	bm = D + 1
	if cp != 37 {
		D = bm
		goto h
	}
	aT = D + 2
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if bn == 37 {
		D = aT
		goto h
	}
	if bn == 42 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = aT
	if 9 < uint32((bn-48)&255) {
		goto y
	}
	m.StepsLeft = b - 1
	ab = Fn24539(m, bm, e+136, 10)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+136))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if eC != 36 {
		goto y
	}
	cr = bo + 2
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cr
	if aS != 0 {
		goto x
	}
	cs = 0
	if base.B2i32(u != cs)&base.B2i32(u < ab)|base.B2i32(ab <= cs) != 0 {
		goto n
	}
	if u == 0 {
		goto aP
	}
	cu = E
aQ:
	bp = 1
	cv = 0
	aU = cr
	aV = bo + bp
	am = bp
	T = ab - bp
	ac = cu
	aW = cv
	aX = cv
z:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if uint32((cx-48)&255) <= 9 {
		goto aR
	}
	an = aU
	br = aV
	cz = cx
aS:
	cA = cz & 255
	switch cA - 104 {
	case 0, 4:
		goto A
	case 1, 2, 3:
		O = an
		bs = br
		goto B
	default:
	}
	if cA == 76 {
		goto A
	}
	O = an
	bs = br
B:
	cC = 0
	if base.B2i32(base.B2i32(u == cC)|aX == cC)&base.B2i32(u <= T) != 0 {
		goto aN
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	cD = ao - 99
	if base.B2i32(21 < uint32(cD))|base.B2i32(int32(1)<<(uint(cD)%32)&2431071 == 0) != 0 {
		goto aL
	}
	goto w
aO:
	cq = D + 3
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cq
	aU = cq
	aV = aT
	am = aR
	T = al
	ac = E
	aW = aS
	aX = 1
	goto z
y:
	if aR != 0 {
		goto x
	}
	cw = 0
	aU = aT
	aV = bm
	am = cw
	T = al
	ac = E
	aW = 1
	aX = cw
	goto z
aP:
	if 255 < uint32(ab) {
		goto n
	}
	if ab < E {
		goto aT
	}
	ct = ab
aU:
	cu = ct
	goto aQ
aT:
	ct = E
	goto aU
aR:
	m.StepsLeft = b - 1
	eD = Fn24539(m, aU-1, e+140, 10)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+140))
	cy = bq + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cy
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	an = cy
	br = bq
	cz = eF
	goto aS
A:
	cB = an + 1
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = cB
	O = cB
	bs = an
	goto B
ab:
	cE = E
	goto ac
ad:
	aY = u
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(cn))) = aY
	goto ag
ah:
	cG = aY
	goto ai
ak:
	cK = 0
	if L != e - -64 {
		c0 = cK
		goto am
	}
	bx = cK
	goto s
al:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8485492
	m.StepsLeft = b - 1
	Fn4529(m, 8527715, e)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto e
aG:
	cR = cP
	cS = ap
	goto aH
aJ:
	cT = cU
	ad = ad + 1
	goto aI
aw:
	ae = ac
	goto ax
ay:
	cW = 0
	m.StepsLeft = b - 1
	cX = Fn5037(m, ae, 4, cW)
	a = m.M
	b = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aq = cW
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 64 {
		bu = cX
		goto az
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e - -64 + aq)))
	*(*int32)(unsafe.Add(a, uint32(aq+cX))) = eR
	aq = aq + 4
	goto aV
aA:
	cY = ae
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bv = bv - 1
	bw = bw + 4
	goto aC
an:
	m.StepsLeft = b - 1
	Fn1581(m, u, l4)
	a = m.M
	b = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aP = -2
	goto g
ao:
	m.StepsLeft = b - 1
	eZ = Fn4560(m)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l4))) = eZ
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	c5 = 0
	if c5 < c4 {
		goto aW
	}
	c6 = c5
aX:
	c7 = c6 + 1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = c7 - 1
	if c8 == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	m.StepsLeft = b - 1
	e2 = Fn4606(m, e1, c+16)
	a = m.M
	b = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 != 0 {
		c7 = c8
		goto aY
	}
	m.StepsLeft = b - 1
	Fn4717(m, l4)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aP = -1
	goto g
aW:
	c6 = c4
	goto aX
aZ:
	c9 = -1
	goto ap
aq:
	da = 0
	goto ar
i:
	cl = 0
	if x <= cl {
		aP = cl
		goto g
	}
	m.StepsLeft = b - 1
	Fn4702(m, l4)
	a = m.M
	b = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l4))) = ag
	aP = cl
	goto g
a0:
	if base.B2i32(bh == 0)|ag != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1581(m, u, l4)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	aP = -1
	goto g
k:
	goto a0
m:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	af = f4
	ar = cf
	y = cg
	z = ch
	P = ci
	A = cj
	ag = ck
	goto as
C:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ew == 0 {
		goto a1
	}
	if ew != as {
		goto i
	}
	cf = ar
	cg = y + 1
	ch = z
	ci = P
	cj = A
	ck = ag
	goto m
a2:
	bA = af + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bA
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if a1 == 37 {
		goto C
	}
	if a1 == 42 {
		goto a3
	}
	dd = 0
	if 9 < uint32((a1-48)&255) {
		goto D
	}
	m.StepsLeft = b - 1
	e6 = Fn24539(m, bz, c+84, 10)
	a = m.M
	b = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+84))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if e8 != 36 {
		goto D
	}
	de = bB + 2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = de
	a2 = de
	bC = bB + 1
	d = e6 + c9
	v = dd
E:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if uint32((df-48)&255) <= 9 {
		goto a4
	}
	a3 = df
	at = a2
	w = 0
a5:
	di = a3 & 255
	switch di - 104 {
	case 0, 4:
		goto a6
	case 1, 2, 3:
		a4 = a3
		ah = at
		goto F
	default:
	}
	if di != 76 {
		a4 = a3
		ah = at
		goto F
	}
a6:
	dj = at + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dj
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a4 = fc
	ah = dj
F:
	bD = a4 & 255
	switch bD - 91 {
	case 0:
		goto a7
	case 1, 2, 3, 4, 5, 6, 7, 13, 15, 16, 17, 18, 21, 22, 23, 25, 27, 28:
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	case 8:
		goto a8
	case 9:
		goto G
	case 10, 11, 12:
		goto H
	case 14:
		goto a9
	case 19:
		goto ba
	case 20:
		goto bb
	case 24:
		dm = z
		dn = A
		goto I
	case 26:
		goto bc
	case 29:
		goto bd
	default:
	}
	switch bD - 68 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	if bD != 88 {
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	}
bd:
	q = w
	i = 16
	t = v
	g = 105
	h = 538
c:
	dq = 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dr == 0 {
		bh = dq
		goto k
	}
	if t&1 != 0 {
		f = y
		goto o
	}
	ds = dr
	a5 = y
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = ds & 255
	switch dt {
	case 0:
		bh = dq
		goto k
	case 1, 2, 3, 4, 5, 6, 7, 8:
		f = a5
		goto o
	case 9, 10, 11, 12, 13:
		goto bf
	default:
	}
	if dt != 32 {
		f = a5
		goto o
	}
bf:
	du = a5 + 1
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	ds = fh
	a5 = du
	goto be
at:
	if as == 37 {
		goto a2
	}
	if as != 32 {
		goto C
	}
	goto au
a3:
	dc = af + 3
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dc
	a2 = dc
	bC = bA
	d = ar
	v = 2
	goto E
D:
	a2 = bA
	bC = bz
	d = ar
	v = dd
	goto E
a4:
	m.StepsLeft = b - 1
	e9 = Fn24539(m, a2-1, c+92, 10)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dh = dg + 1
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dh
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	a3 = fb
	at = dh
	w = e9
	goto a5
b:
	cf = k
	cg = l
	ch = n
	ci = o
	cj = p
	ck = ag + 1
	goto m
a7:
	q = w
	i = z
	t = v | 1
	g = 91
	h = A
	goto c
a8:
	do = 1
	if uint32(w) <= uint32(do) {
		goto bg
	}
	dp = w
bh:
	q = dp
	i = z
	t = v | 1
	g = 115
	h = A
	goto c
I:
	q = w
	i = dm
	t = v
	g = a4
	h = dn
	goto c
a9:
	dm = 0
	dn = 538
	goto I
H:
	q = w
	i = z
	t = v
	g = 102
	h = A
	goto c
bc:
	q = w
	i = 10
	t = v | 4
	g = 105
	h = 539
	goto c
bb:
	q = w
	i = 8
	t = v
	g = 105
	h = 538
	goto c
G:
	q = w
	i = 10
	t = v
	g = 105
	h = 538
	goto c
ba:
	if a1 == 42 {
		k = d
		l = y
		n = z
		o = P
		p = A
		goto b
	}
	dk = 0
	dl = base.B2i32(x <= dk)
	if base.B2i32(dl == dk)&base.B2i32(l2 <= d) != 0 {
		q = w
		i = z
		t = v
		g = P
		h = A
		goto c
	}
	if dl == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn750(m, l4, d, y-l0)
	a = m.M
	b = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
J:
	k = d + 1
	l = y
	n = z
	o = P
	p = A
	goto b
bi:
	au = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fd = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if fd != 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn4703(m, au+8)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = y - l0
	goto J
bj:
	m.StepsLeft = b - 1
	Fn799(m, au, y-l0)
	a = m.M
	b = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto J
bg:
	dp = do
	goto bh
o:
	bE = g & 255
	switch bE - 99 {
	case 0:
		goto bk
	case 1, 2, 4, 5:
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	case 3:
		goto bl
	case 6:
		goto bm
	default:
	}
	if bE == 91 {
		goto bn
	}
	if bE != 115 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	if q != 0 {
		goto bo
	}
	bF = -1
bp:
	bG = 0
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = bG + f
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	dx = dw - 9
	if int32(1)<<(uint(dx)%32)&8388639 != 0 {
		goto br
	}
	dy = 0
bs:
	if dy|base.B2i32(dw == 0) != 0 {
		av = dv
		goto bt
	}
	dz = bG + 1
	if bF != dz {
		bG = dz
		goto bq
	}
	av = f + bF
bt:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = av
	if t&2 != 0 {
		bg = d
		goto p
	}
	dA = 0
	dB = base.B2i32(x <= dA)
	if base.B2i32(dB == dA)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
	if dB == 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	Fn754(m, l4, d, f, av-f)
	a = m.M
	b = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
K:
	bg = d + 1
p:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	k = bg
	l = f3
	n = i
	o = g
	p = h
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bX != 94 {
		goto bv
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	W = ah + 1
	a8 = fL
bw:
	if q != 0 {
		goto bx
	}
	bY = -1
by:
	d2 = W + 2
	a9 = W + 1
	fM = base.B2i32(a8&255 == 93)
	if a8&255 == 93 {
		goto bz
	}
	bZ = a9
bA:
	if a8&255 == 93 {
		goto bB
	}
	d3 = W
bC:
	b1 = bZ
	b2 = d3
	b3 = 0
	b5 = bZ + (W ^ -1)
	b0 = b1
	d4 = b2
	aI = b3
	b4 = b5
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if d5 != 45 {
		goto bE
	}
	d8 = aI + 1
bF:
	d9 = 1
	b1 = b0 + d9
	b2 = b0
	b3 = d8
	b5 = b4 + d9
	b0 = b1
	d4 = b2
	aI = b3
	b4 = b5
	goto bD
L:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	bh = base.B2i32(fK == 0)
	goto k
bm:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dO)
	if uint32(q+-64) < 4294967233 {
		goto bG
	}
	dP = q
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = c + 16
	V = dO
	r = t | 112
	j = i
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = f + V
	I = c + 16 + V
	if V == dP {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	switch bN - 43 {
	case 0, 2:
		goto bJ
	case 1, 3, 4, 15, 16, 17, 18, 19, 20, 21, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53:
		J = I
		F = r
		G = Q
		s = j
		goto d
	case 5:
		goto bK
	case 6, 7, 8, 9, 10, 11, 12:
		goto bL
	case 13, 14:
		goto bM
	case 22, 23, 24, 25, 26, 27, 54, 55, 56, 57, 58, 59:
		goto bN
	case 45:
		goto bO
	default:
	}
	if bN != 120 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
bO:
	if base.B2i32(r&128 == 0)|base.B2i32(V != 1) != 0 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = 16
	S = r & -129
f:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bN)
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = I + bQ
	bR = V + bQ
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(V+f+bQ))))
	if fv != 0 {
		V = bR
		r = S
		j = R
		goto bI
	}
	J = c + 16 + bR
	F = S
	G = bR + f
	s = R
d:
	if F&32 != 0 {
		d1 = G
		goto L
	}
	bS = J - 1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if fw|32 != 120 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bS
	dT = bS
	H = G - 1
bQ:
	if F&2 != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(dT))) = uint8(bT)
	bU = c + 16
	m.StepsLeft = b - 1
	aD = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, bU, bT, s)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	dU = 0
	if base.B2i32(F&4 == bT)|base.B2i32(dU <= aD) == dU {
		goto bR
	}
	dZ = 0
	d0 = base.B2i32(x <= dZ)
	if base.B2i32(d0 == dZ)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	bW = d + 1
	if d0 == 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn750(m, l4, d, aD)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	k = bW
	l = H
	n = s
	o = g
	p = h
	goto b
bl:
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dD)
	if uint32(q+-64) < 4294967233 {
		goto bT
	}
	dE = q
bU:
	dF = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dF
	ai = dD
	B = t | 816
	bH = dF
	bI = f
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dE == ai {
		goto l
	}
	a6 = c + 16 + ai
	bJ = ai + f
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	switch bK - 43 {
	case 0, 2:
		goto bW
	case 1, 4, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		aj = a6
		ak = B
		U = bJ
		goto q
	case 3:
		goto bX
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto bY
	case 26:
		goto bZ
	default:
	}
	if bK != 101 {
		aj = a6
		ak = B
		U = bJ
		goto q
	}
bZ:
	if B&544 != 512 {
		goto l
	}
	az = B&-817 | 48
r:
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(bK)
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a6 + aA
	dG = ai + aA
	dH = bI + aA
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ai+f+aA))))
	if fo != 0 {
		ai = dG
		B = az
		bH = bH + aA
		bI = dH
		goto bV
	}
	aj = c + 16 + dG
	ak = az
	U = dH
q:
	if ak&32 == 0 {
		goto b0
	}
	if ak&512 != 0 {
		d1 = U
		goto L
	}
	dI = 1
	bL = aj - dI
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bL
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if fp|32 == 101 {
		bM = bL
		aB = U - dI
		goto M
	}
	dJ = 2
	dK = aj - dJ
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dK
	bM = dK
	aB = U - dJ
M:
	if ak&2 != 0 {
		k = d
		l = aB
		n = i
		o = g
		p = h
		goto b
	}
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dL)
	m.StepsLeft = b - 1
	cm = Fn307(m, c+16, dL)
	a = m.M
	b = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	dM = 0
	dN = base.B2i32(x <= dM)
	if base.B2i32(dN == dM)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = aB
		n = i
		o = g
		p = h
		goto b
	}
	if dN == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	Fn752(m, l4, d, cm)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
N:
	k = d + 1
	l = aB
	n = i
	o = g
	p = h
	goto b
bo:
	bF = q
	goto bp
br:
	dy = base.B2i32(uint32(dx) <= 23)
	goto bs
bu:
	aw = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fi = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if fi != 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	Fn4703(m, aw+8)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ax = av - f
	m.StepsLeft = b - 1
	ay = Fn5034(m, ax&-8+24)
	a = m.M
	b = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ay))) = 94489280513
	dC = ay + 16
	if ax != 0 {
		goto b3
	}
b4:
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(ax+dC))) = uint8(fm)
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = ay
	goto K
b2:
	m.StepsLeft = b - 1
	Fn804(m, aw, f, av-f)
	a = m.M
	b = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto K
b3:
	base.MemoryCopy(m, dC, f, ax)
	goto b4
bT:
	dE = 63
	goto bU
l:
	aj = bH
	ak = B
	U = bI
	goto q
bX:
	if B&256 == 0 {
		goto l
	}
	az = B & -273
	goto r
bW:
	if B&16 == 0 {
		goto l
	}
	az = B & -17
	goto r
bY:
	az = B & -49
	goto r
b0:
	bM = aj
	aB = U
	goto M
b1:
	aC = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fr = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	if fr != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn4703(m, aC+8)
	a = m.M
	b = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = 5
	*(*float64)(unsafe.Add(a, uint32(aC)+8)) = cm
	goto N
b5:
	m.StepsLeft = b - 1
	Fn800(m, aC, cm)
	a = m.M
	b = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto N
bG:
	dP = 63
	goto bH
bJ:
	if r&16 == 0 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = j
	S = r & -17
	goto f
bN:
	if j < 11 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = j
	S = r & -177
	goto f
bM:
	if j != 0 {
		goto b6
	}
	bP = 10
b7:
	if bP < 9 {
		J = I
		F = r
		G = Q
		s = j
		goto d
	}
	R = bP
	S = r & -177
	goto f
bL:
	if j != 0 {
		goto b8
	}
	dS = 10
b9:
	R = dS
	S = r & -177
	goto f
bK:
	dQ = r | 128
	if j == 16 {
		goto ca
	}
	dR = r
cb:
	if j != 0 {
		goto cc
	}
	a7 = dQ
cd:
	if j != 0 {
		goto ce
	}
	bO = 8
cf:
	if a7&64 != 0 {
		R = bO
		S = a7 & -113
		goto f
	}
	R = bO
	S = a7 & -241
	goto f
ca:
	dR = dQ
	goto cb
cc:
	a7 = dR
	goto cd
ce:
	bO = j
	goto cf
b8:
	dS = j
	goto b9
b6:
	bP = j
	goto b7
bP:
	dT = J
	H = G
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	m.StepsLeft = b - 1
	fy = Fn905(m, bU, 64, 8420451, c)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	dV = 0
	dW = base.B2i32(x <= dV)
	if base.B2i32(dW == dV)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = H
		n = s
		o = g
		p = h
		goto b
	}
	bV = d + 1
	if dW == 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn753(m, l4, d, c+16)
	a = m.M
	b = m.StepsLeft
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	k = bV
	l = H
	n = s
	o = g
	p = h
	goto b
cg:
	aE = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fA = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if fA != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	Fn4703(m, aE+8)
	a = m.M
	b = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dX = c + 16
	m.StepsLeft = b - 1
	aF = Fn24556(m, dX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aG = Fn5034(m, aF&-8+24)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aG))) = 94489280513
	dY = aG + 16
	if aF != 0 {
		goto ci
	}
cj:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+dY))) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aG
	k = bV
	l = H
	n = s
	o = g
	p = h
	goto b
ch:
	m.StepsLeft = b - 1
	Fn803(m, aE, bU)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	k = bV
	l = H
	n = s
	o = g
	p = h
	goto b
ci:
	base.MemoryCopy(m, dY, dX, aF)
	goto cj
bS:
	aH = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fG = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	if fG != 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn4703(m, aH+8)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aD
	k = bW
	l = H
	n = s
	o = g
	p = h
	goto b
ck:
	m.StepsLeft = b - 1
	Fn799(m, aH, aD)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	k = bW
	l = H
	n = s
	o = g
	p = h
	goto b
bv:
	W = ah
	a8 = bX
	goto bw
bx:
	bY = q
	goto by
bz:
	bZ = d2
	goto bA
bB:
	d3 = a9
	goto bC
O:
	K = ea
	b6 = eb
	X = 0
	Y = ec
	Z = ba
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if bb != 93 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Y
	eh = 0
	if eh < X {
		goto cn
	}
	ei = eh
co:
	ej = 0
	if ej < K {
		goto cp
	}
	ek = ej
cq:
	aL = f
	el = bY
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if be == 0 {
		aa = aL
		goto P
	}
	cb = ek
	cc = aJ
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cb == 0 {
		goto ct
	}
	ce = 1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if fU != be&255 {
		cb = cb - ce
		cc = cc + ce
		goto cs
	}
	en = ce
cu:
	eo = en
	ep = 0
cv:
	if bX == 94 {
		goto cw
	}
	eq = eo
cx:
	if eq == 0 {
		aa = aL
		goto P
	}
	er = 1
	es = el - er
	if es != 0 {
		aL = aL + er
		el = es
		goto cr
	}
	aa = f + bY
P:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aa
	m.StepsLeft = b - 1
	Fn4986(m, aJ)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if aK != 0 {
		goto cy
	}
cz:
	if aa == f {
		goto i
	}
	if t&2 != 0 {
		bg = d
		goto p
	}
	et = 0
	eu = base.B2i32(x <= et)
	if base.B2i32(eu == et)&base.B2i32(l2 <= d) != 0 {
		k = d
		l = f
		n = i
		o = g
		p = h
		goto b
	}
	if eu == 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn754(m, l4, d, f, aa-f)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
Q:
	bg = d + 1
	goto p
cB:
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(ba)
	ea = 1
	eb = a9
	ec = d2
	goto O
bE:
	if d5 != 93 {
		d8 = aI
		goto bF
	}
	d6 = 0
	m.StepsLeft = b - 1
	aJ = Fn5037(m, 1, b4, d6)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	d7 = 0
	if d7 < aI {
		goto cC
	}
	aK = d7
cD:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if base.B2i32(ba == 93)|base.B2i32(ba == 45) != 0 {
		goto cB
	}
	ea = d6
	eb = W
	ec = a9
	goto O
cC:
	m.StepsLeft = b - 1
	fO = Fn5037(m, 2, aI, 0)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	aK = fO
	goto cD
cm:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if bc == 45 {
		goto cE
	}
	if bb == 45 {
		goto cF
	}
	*(*uint8)(unsafe.Add(a, uint32(K+aJ))) = uint8(bb)
	eg = K + 1
cG:
	b8 = eg
	b9 = X
	ca = Z
	bd = Y
R:
	K = b8
	b6 = bd
	X = b9
	Y = bd + 1
	Z = ca
	goto cl
cE:
	b8 = K
	b9 = X
	ca = bb
	bd = Y
	goto R
cF:
	if bc == 93 {
		goto cH
	}
	b7 = aK + X<<1
	if base.I32_extend8_s(Z) < bc {
		goto cI
	}
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(bc)
	ee = Z
cJ:
	*(*uint8)(unsafe.Add(a, uint32(b7)+1)) = uint8(ee)
	ef = 1
	b8 = K
	b9 = X + ef
	ca = Z
	bd = Y + ef
	goto R
cH:
	ed = K + aJ
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(Z)
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	*(*uint8)(unsafe.Add(a, uint32(ed+1))) = uint8(fQ)
	eg = K + 2
	goto cG
cI:
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(Z)
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ee = fR
	goto cJ
cn:
	ei = X
	goto co
cp:
	ek = K
	goto cq
ct:
	bf = aK
	cd = ei
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd == 0 {
		goto cL
	}
	fS = int32(*(*int8)(unsafe.Add(a, uint32(bf))))
	if fS <= be {
		goto cM
	}
cN:
	bf = bf + 2
	cd = cd - 1
	goto cK
cL:
	eo = 0
	ep = 1
	goto cv
cM:
	em = 1
	fT = int32(*(*int8)(unsafe.Add(a, uint32(bf+em))))
	if be <= fT {
		en = em
		goto cu
	}
	goto cN
cw:
	eq = ep
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn4986(m, aK)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	goto cz
cA:
	aM = *(*int32)(unsafe.Add(a, uint32(l3+d<<4)))
	fX = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	if fX != 0 {
		goto cO
	}
	m.StepsLeft = b - 1
	Fn4703(m, aM+8)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	aN = aa - f
	m.StepsLeft = b - 1
	aO = Fn5034(m, aN&-8+24)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aO))) = 94489280513
	ev = aO + 16
	if aN != 0 {
		goto cP
	}
cQ:
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aN+ev))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aO
	goto Q
cO:
	m.StepsLeft = b - 1
	Fn804(m, aM, f, aa-f)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto Q
cP:
	base.MemoryCopy(m, ev, f, aN)
	goto cQ
a1:
	bh = 1
	goto k
}
func Fn5741(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h8, d1, d, d2, c, x, y, d3, h9, ia, ib, ic, d4, aY, d5, aZ int32
	var a0, d6, id, d7, H, a1, ie, a2, d8, a3, a4, d9, ig, ea, I, ih int32
	var a5, eb, a6, a7, ec, ii, ed, J, ij, a8, ee, a9, ba, ef, ik, eg int32
	var K, il, im, in, eh, f, ei, ej, bb, ek, bc, bd, el, io, em, L int32
	var be, en, bf, bg, eo, ip, ep, N, bh, eq, bi, bj, er, iq, es, O int32
	var bk, et, bl, bm, eu, ir, ev, P, bn, ew, bo, bp, ex, is, ey, Q int32
	var bq, ez, br, bs, eA, it, eB, R, bt, eC, bu, bv, eD, iu, eE, S int32
	var bw, eF, bx, by, eG, iv, eH, T, iw, ix, iy, bz, eI, bA, bB, eJ int32
	var iz, eK, U, bC, eL, bD, bE, eM, iA, eN, V, bF, eO, bG, bH, eP int32
	var iB, eQ, W, iC, iD, iE, bI, eR, bJ, bK, eS, iF, eT, X, bL, eU int32
	var bM, bN, eV, iG, eW, Y, bO, eX, bP, bQ, eY, iH, eZ, Z, iI, iJ int32
	var iK, bR, e0, bS, bT, e1, iL, e2, aa, bU, e3, bV, bW, e4, iM, e5 int32
	var ab, bX, e6, bY, bZ, e7, iN, e8, ac, iO, iP, iQ, b0, e9, b1, b2 int32
	var fa, iR, fb, ad, iS, iT, t, iU, iV, ae, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, b3, fc, b4, b5, fd, i8, fe, af, i9, ja int32
	var jb, b6, ff, b7, b8, fg, jc, fh, ag, fi, jd, fj, b9, ah, je, fk int32
	var jf, g, o, jg, fl, jh, ji, jj, ai, jk, jl, jm, jn, jo, jp, jq int32
	var jr, js, jt, ju, jv, jw, jx, jy, z, jz, n, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, fm, ca, fn, jN, jO, cb, cc, cd int32
	var fo, jP, fp, A, fq, jQ, fr, jR, q, jS, fs, jT, jU, j, jV, ft int32
	var fu, jW, fv, jX, jY, jZ, j0, j1, j2, j3, fw, aj, j4, fx, ak, j5 int32
	var j6, j7, j8, fy, j9, ce, ka, fz, fA, kb, fB, kc, kd, ke, cf, fC int32
	var kf, fD, cg, kg, fE, fF, kh, fG, ki, kj, kk, kl, fH, ch, fI, al int32
	var km, fJ, ci, kn, ko, kp, am, fK, fL, fM, kq, fN, kr, ks, kt, ku int32
	var cj, fO, ck, cl, fP, kv, fQ, an, B, kw, fR, kx, ky, C, kz, i int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, fS, kK, fT, cm, ao, kL int32
	var fU, kM, u, kN, fV, cn, fW, kO, kP, co, cp, cq, fX, kQ, fY, D int32
	var fZ, kR, cr, kS, p, kT, f0, kU, kV, k, kW, cs, f1, kX, f2, kY int32
	var kZ, k0, k1, k2, k3, k4, f3, ap, k5, f4, aq, k6, k7, k8, k9, f5 int32
	var la, ct, lb, cu, f6, lc, f7, ld, le, lf, cv, cw, lg, cx, lh, li int32
	var lj, f8, cy, lk, cz, f9, ll, ga, lm, ln, lo, lp, gb, ar, cA, gc int32
	var as, lq, gd, cB, lr, ls, lt, at, ge, gf, gg, lu, gh, gi, au, lv int32
	var gj, r, gk, lw, lx, ly, cC, gl, cD, cE, gm, lz, gn, av, lA, cF int32
	var gp, cG, cH, gq, lB, gr, aw, gs, lC, gt, h, lD, lE, cI, gu, cJ int32
	var cK, gv, lF, gw, ax, gx, cL, gy, cM, cN, gz, lG, gA, ay, lH, gB int32
	var lI, cO, gC, cP, cQ, gD, lJ, gE, az, lK, cR, gF, cS, cT, gG, lL int32
	var gH, aA, s, lM, lN, lO, lP, lQ, lR, gI, aB, gJ, lS, gK, gL, v int32
	var gM, gN, cU, gO, lT, E, aC, cV, cW, cX, gP, lU, gQ, gR, gS, cY int32
	var lV, lW, lX, lY, lZ, l2, l3, l4, l5, cZ, gT, c0, c1, gU, l6, gV int32
	var aD, l7, c2, gW, c3, c4, gX, l8, gY, aE, gZ, c5, g0, g1, l, l9 int32
	var ma, mb, mc, md, me, mf, c6, g2, c7, c8, g3, mg, g4, aF, c9, g5 int32
	var da, db, g6, mh, g7, aG, F, mi, mj, mk, ml, G, mm, mn, mo, mp int32
	var mq, mr, ms, mt, mu, mv, g8, mw, g9, mx, aH, dc, my, mz, mA, dd int32
	var mB, mC, mD, mE, mF, de, ha, df, dg, hb, mG, hc, aI, mH, mI, dh int32
	var hd, di, dj, he, mJ, hf, aJ, dk, hg, dl, dm, hh, mK, hi, aK, dn int32
	var hj, do, dp, hk, mL, hl, aL, mM, mN, hm, aM, mO, dq, mP, mQ, mR int32
	var mS, mT, dr, hn, ds, dt, ho, mU, hp, aN, hq, hr, mV, du, hs, dv int32
	var dw, ht, mW, hu, aO, mX, hv, dx, hw, dy, dz, hx, mY, hy, aP, mZ int32
	var dA, hz, dB, dC, hA, m0, hB, aQ, hC, hD, m1, hE, m2, hF, dD, m3 int32
	var dE, m4, dF, hG, dG, dH, hH, m5, hI, aR, m6, dI, hJ, dJ, dK, hK int32
	var m7, hL, aS, hM, m8, m9, na, dL, hN, dM, dN, hO, nb, hP, aT, dO int32
	var nc, dP, nd, ne, hQ, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np int32
	var nq, nr, ns, dQ, hR, dR, dS, hS, nt, hT, aU, nu, hU, nv, dT, hV int32
	var dU, dV, hW, nw, hX, aV, aW, nx, hY, w, hZ, ny, nz, nA, nB, h0 int32
	var nC, nD, nE, nF, nG, h1, h2, dW, h3, aX, dX, h4, nH, nI, nJ, nK int32
	var nL, e, dY, h5, dZ, h6, nM, nN int32
	var d0, h7 int64
	_, _, _, _, _, _, _, _, _, _ = j7, k8, mo, mt, mC, mH, mQ, m8, nj, nA
	h8 = m.G0
	d1 = h8 - 16
	m.G0 = d1
	d = l0
	d2 = l1
	c = l1
	x = 0
	y = d1
	d3 = l0 + 120
	h9 = l0 + 104
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if x != 0 {
		goto aN
	}
aO:
	ic = *(*int32)(unsafe.Add(b, uint32(c)+4))
	switch ic - 1 {
	case 0:
		goto aP
	default:
		e = c
	case 2, 3:
		goto aQ
	}
b:
	dY = c
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h5 = *(*int32)(unsafe.Add(b, uint32(dY)+24))
	if h5 != 0 {
		c = h5
		x = e
		goto ap
	}
	dZ = *(*int32)(unsafe.Add(b, uint32(dY)+20))
	if d2 != dZ {
		goto aS
	}
	h6 = 0
aT:
	if h6 != 0 {
		dY = dZ
		goto aR
	}
	if e != 0 {
		goto aU
	}
aq:
	m.G0 = y + 16
	m.StepsLeft = a
	return
aN:
	m.StepsLeft = a - 1
	Fn5486(m, x)
	b = m.M
	a = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5447(m, x)
	b = m.M
	a = m.StepsLeft
	ib = m.ExcPending
	if ib == 0 {
		goto aO
	}
a:
	m.StepsLeft = a
	return
h:
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1032, 9046351, n, 0)
	b = m.M
	a = m.StepsLeft
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if g != 0 {
		goto aV
	}
aW:
	nK = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[nK].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	e = c
	goto b
ar:
	dX = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if dX == 0 {
		e = aX
		goto b
	}
	h4 = *(*int32)(unsafe.Add(b, uint32(dX)+4))
	if base.B2i32(17 < uint32(h4))|base.B2i32(int32(1)<<(uint(h4)%32)&131168 == 0) != 0 {
		c = dX
		x = aX
		goto ap
	}
	e = aX
	goto b
k:
	aX = 0
	goto ar
d:
	dT = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hV = 8417824
	if dT == hV {
		goto aX
	}
	if dT == 0 {
		goto aY
	}
	dU = dT
	dV = hV
aZ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hW = int32(*(*uint8)(unsafe.Add(b, uint32(dU))))
	nw = int32(*(*uint8)(unsafe.Add(b, uint32(dV))))
	if hW != nw {
		goto a0
	}
	hX = 1
	if hW != 0 {
		dU = dU + hX
		dV = dV + hX
		goto aZ
	}
	aV = 1
l:
	if aV == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	aW = Fn5522(m, c, 8491895)
	b = m.M
	a = m.StepsLeft
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if hY != 0 {
		goto a1
	}
a2:
	if aW != 0 {
		goto a3
	}
a4:
	h1 = *(*int32)(unsafe.Add(b, uint32(c)+48))
	if h1 == 0 {
		e = c
		goto b
	}
	h2 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if h2 == 0 {
		e = c
		goto b
	}
	dW = h2 + 48
a5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h3 = *(*int32)(unsafe.Add(b, uint32(dW)))
	if h3 != 0 {
		dW = h3
		goto a5
	}
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(b, uint32(dW))) = h1
	e = c
	goto b
m:
	dL = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hN = 8704121
	if dL == hN {
		goto a6
	}
	if dL == 0 {
		goto a7
	}
	dM = dL
	dN = hN
a8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hO = int32(*(*uint8)(unsafe.Add(b, uint32(dM))))
	nb = int32(*(*uint8)(unsafe.Add(b, uint32(dN))))
	if hO != nb {
		goto a9
	}
	hP = 1
	if hO != 0 {
		dM = dM + hP
		dN = dN + hP
		goto a8
	}
	aT = 1
n:
	if aT == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	dO = Fn5493(m, c)
	b = m.M
	a = m.StepsLeft
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	if dO == 0 {
		goto as
	}
	m.StepsLeft = a - 1
	dP = Fn5435(m, dO, y+12)
	b = m.M
	a = m.StepsLeft
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if dP != 0 {
		goto ba
	}
bb:
	nr = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[nr].(func(*base.Module, int32))(m, dO)
	b = m.M
	a = m.StepsLeft
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
as:
	dQ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hR = 8704533
	if dQ == hR {
		goto bc
	}
	if dQ == 0 {
		goto bd
	}
	dR = dQ
	dS = hR
be:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hS = int32(*(*uint8)(unsafe.Add(b, uint32(dR))))
	nt = int32(*(*uint8)(unsafe.Add(b, uint32(dS))))
	if hS != nt {
		goto bf
	}
	hT = 1
	if hS != 0 {
		dR = dR + hT
		dS = dS + hT
		goto be
	}
	aU = 1
o:
	if aU == 0 {
		goto d
	}
	nu = int32(*(*uint8)(unsafe.Add(b, uint32(d)+33)))
	if nu&2 == 0 {
		goto d
	}
	hU = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1085, 9041387, hU, hU)
	b = m.M
	a = m.StepsLeft
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	goto d
at:
	m.StepsLeft = a - 1
	Fn5741(m, d, c)
	b = m.M
	a = m.StepsLeft
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = mV
	e = 0
	goto b
au:
	m.StepsLeft = a - 1
	m8 = Fn5526(m, c, 8491895, 9076941)
	b = m.M
	a = m.StepsLeft
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	goto m
aQ:
	hF = *(*int32)(unsafe.Add(b, uint32(c)+40))
	if hF == 0 {
		goto av
	}
	dD = hF
bg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m3 = int32(*(*uint8)(unsafe.Add(b, uint32(dD))))
	switch m3 {
	case 0:
		goto av
	default:
		goto k
	case 9, 10, 13, 32:
		goto bh
	}
aP:
	d4 = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if d4 != 0 {
		goto bi
	}
bj:
	a1 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if a1 == 0 {
		e = c
		goto b
	}
	ie = *(*int32)(unsafe.Add(b, uint32(a1)+4))
	if ie != 1 {
		e = c
		goto b
	}
	a2 = *(*int32)(unsafe.Add(b, uint32(a1)+8))
	d8 = 8704121
	if a2 == d8 {
		goto bk
	}
	if a2 == 0 {
		goto bl
	}
	a3 = a2
	a4 = d8
bm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(a3))))
	ig = int32(*(*uint8)(unsafe.Add(b, uint32(a4))))
	if d9 != ig {
		goto bn
	}
	ea = 1
	if d9 != 0 {
		a3 = a3 + ea
		a4 = a4 + ea
		goto bm
	}
	I = 1
p:
	if I != 0 {
		goto aw
	}
	ih = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(b, uint32(ih)+8))
	eb = 8670913
	if a5 == eb {
		goto bo
	}
	if a5 == 0 {
		goto bp
	}
	a6 = a5
	a7 = eb
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ec = int32(*(*uint8)(unsafe.Add(b, uint32(a6))))
	ii = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if ec != ii {
		goto br
	}
	ed = 1
	if ec != 0 {
		a6 = a6 + ed
		a7 = a7 + ed
		goto bq
	}
	J = 1
q:
	if J != 0 {
		goto aw
	}
	ij = *(*int32)(unsafe.Add(b, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(b, uint32(ij)+8))
	ee = 8616076
	if a8 == ee {
		goto bs
	}
	if a8 == 0 {
		goto bt
	}
	a9 = a8
	ba = ee
bu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ef = int32(*(*uint8)(unsafe.Add(b, uint32(a9))))
	ik = int32(*(*uint8)(unsafe.Add(b, uint32(ba))))
	if ef != ik {
		goto bv
	}
	eg = 1
	if ef != 0 {
		a9 = a9 + eg
		ba = ba + eg
		goto bu
	}
	K = 1
r:
	if K == 0 {
		e = c
		goto b
	}
aw:
	il = *(*int32)(unsafe.Add(b, uint32(c)+20))
	im = *(*int32)(unsafe.Add(b, uint32(il)+8))
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1035, 9041729, im, 0)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	e = c
	goto b
bw:
	eh = *(*int32)(unsafe.Add(b, uint32(c)+44))
	if eh != 0 {
		goto bx
	}
by:
	b6 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ff = 8661364
	if b6 == ff {
		goto bz
	}
	if b6 == 0 {
		goto bA
	}
	b7 = b6
	b8 = ff
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fg = int32(*(*uint8)(unsafe.Add(b, uint32(b7))))
	jc = int32(*(*uint8)(unsafe.Add(b, uint32(b8))))
	if fg != jc {
		goto bC
	}
	fh = 1
	if fg != 0 {
		b7 = b7 + fh
		b8 = b8 + fh
		goto bB
	}
	ag = 1
s:
	if ag != 0 {
		goto bD
	}
	cj = *(*int32)(unsafe.Add(b, uint32(c)+8))
	fO = 8719601
	if cj == fO {
		goto bE
	}
	if cj == 0 {
		goto bF
	}
	ck = cj
	cl = fO
bG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fP = int32(*(*uint8)(unsafe.Add(b, uint32(ck))))
	kv = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	if fP != kv {
		goto bH
	}
	fQ = 1
	if fP != 0 {
		ck = ck + fQ
		cl = cl + fQ
		goto bG
	}
	an = 1
t:
	if an != 0 {
		goto bI
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g2 = 8446657
	if c6 == g2 {
		goto bJ
	}
	if c6 == 0 {
		goto bK
	}
	c7 = c6
	c8 = g2
bL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g3 = int32(*(*uint8)(unsafe.Add(b, uint32(c7))))
	mg = int32(*(*uint8)(unsafe.Add(b, uint32(c8))))
	if g3 != mg {
		goto bM
	}
	g4 = 1
	if g3 != 0 {
		c7 = c7 + g4
		c8 = c8 + g4
		goto bL
	}
	aF = 1
u:
	if aF == 0 {
		goto bN
	}
bO:
	m.StepsLeft = a - 1
	F = Fn5522(m, c, 8704121)
	b = m.M
	a = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	mj = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if mj != 0 {
		goto bP
	}
	mv = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	g8 = Fn5478(m, c, mv, 8704121, F)
	b = m.M
	a = m.StepsLeft
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	if g8 != 0 {
		aH = g8
		dc = 0
		goto ax
	}
bQ:
	g9 = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1008, 9040182, F, g9)
	b = m.M
	a = m.StepsLeft
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	aH = g9
	dc = 1
ax:
	m.StepsLeft = a - 1
	Fn5525(m, c, 8704121)
	b = m.M
	a = m.StepsLeft
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[mz].(func(*base.Module, int32))(m, F)
	b = m.M
	a = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dd = Fn5522(m, c, 8491895)
	b = m.M
	a = m.StepsLeft
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if dd != 0 {
		goto bR
	}
	de = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ha = 8672804
	if de == ha {
		goto bS
	}
	if de == 0 {
		goto bT
	}
	df = de
	dg = ha
bU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hb = int32(*(*uint8)(unsafe.Add(b, uint32(df))))
	mG = int32(*(*uint8)(unsafe.Add(b, uint32(dg))))
	if hb != mG {
		goto bV
	}
	hc = 1
	if hb != 0 {
		df = df + hc
		dg = dg + hc
		goto bU
	}
	aI = 1
v:
	if aI == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	mH = Fn5526(m, aH, 8491895, 9076941)
	b = m.M
	a = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto d
bi:
	aY = *(*int32)(unsafe.Add(b, uint32(d4)+8))
	d5 = 8972091
	if aY == d5 {
		goto bW
	}
	if aY == 0 {
		goto bX
	}
	aZ = aY
	a0 = d5
bY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	id = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if d6 != id {
		goto bZ
	}
	d7 = 1
	if d6 != 0 {
		aZ = aZ + d7
		a0 = a0 + d7
		goto bY
	}
	H = 1
w:
	if H != 0 {
		goto bw
	}
	goto bj
bW:
	H = 1
	goto w
bX:
	H = 0
	goto w
bZ:
	H = 0
	goto w
bk:
	I = 1
	goto p
bl:
	I = 0
	goto p
bn:
	I = 0
	goto p
bo:
	J = 1
	goto q
bp:
	J = 0
	goto q
br:
	J = 0
	goto q
bs:
	K = 1
	goto r
bt:
	K = 0
	goto r
bv:
	K = 0
	goto r
bx:
	f = eh
b0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ei = *(*int32)(unsafe.Add(b, uint32(f)+24))
	ej = *(*int32)(unsafe.Add(b, uint32(f)+36))
	if ej != 0 {
		goto b1
	}
b2:
	be = *(*int32)(unsafe.Add(b, uint32(f)+8))
	en = 8704121
	if be == en {
		goto b3
	}
	if be == 0 {
		goto b4
	}
	bf = be
	bg = en
b5:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eo = int32(*(*uint8)(unsafe.Add(b, uint32(bf))))
	ip = int32(*(*uint8)(unsafe.Add(b, uint32(bg))))
	if eo != ip {
		goto b6
	}
	ep = 1
	if eo != 0 {
		bf = bf + ep
		bg = bg + ep
		goto b5
	}
	N = 1
x:
	if N != 0 {
		goto b7
	}
	bz = *(*int32)(unsafe.Add(b, uint32(f)+8))
	eI = 8694032
	if bz == eI {
		goto b8
	}
	if bz == 0 {
		goto b9
	}
	bA = bz
	bB = eI
ca:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eJ = int32(*(*uint8)(unsafe.Add(b, uint32(bA))))
	iz = int32(*(*uint8)(unsafe.Add(b, uint32(bB))))
	if eJ != iz {
		goto cb
	}
	eK = 1
	if eJ != 0 {
		bA = bA + eK
		bB = bB + eK
		goto ca
	}
	U = 1
y:
	if U != 0 {
		goto cc
	}
	bI = *(*int32)(unsafe.Add(b, uint32(f)+8))
	eR = 8661241
	if bI == eR {
		goto cd
	}
	if bI == 0 {
		goto ce
	}
	bJ = bI
	bK = eR
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eS = int32(*(*uint8)(unsafe.Add(b, uint32(bJ))))
	iF = int32(*(*uint8)(unsafe.Add(b, uint32(bK))))
	if eS != iF {
		goto cg
	}
	eT = 1
	if eS != 0 {
		bJ = bJ + eT
		bK = bK + eT
		goto cf
	}
	X = 1
z:
	if X != 0 {
		goto ch
	}
	bR = *(*int32)(unsafe.Add(b, uint32(f)+8))
	e0 = 8697845
	if bR == e0 {
		goto ci
	}
	if bR == 0 {
		goto cj
	}
	bS = bR
	bT = e0
ck:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e1 = int32(*(*uint8)(unsafe.Add(b, uint32(bS))))
	iL = int32(*(*uint8)(unsafe.Add(b, uint32(bT))))
	if e1 != iL {
		goto cl
	}
	e2 = 1
	if e1 != 0 {
		bS = bS + e2
		bT = bT + e2
		goto ck
	}
	aa = 1
A:
	if aa != 0 {
		goto cm
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	e9 = 8397973
	if b0 == e9 {
		goto cn
	}
	if b0 == 0 {
		goto co
	}
	b1 = b0
	b2 = e9
cp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fa = int32(*(*uint8)(unsafe.Add(b, uint32(b1))))
	iR = int32(*(*uint8)(unsafe.Add(b, uint32(b2))))
	if fa != iR {
		goto cq
	}
	fb = 1
	if fa != 0 {
		b1 = b1 + fb
		b2 = b2 + fb
		goto cp
	}
	ad = 1
B:
	if ad != 0 {
		goto cr
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	fc = 8491895
	if b3 == fc {
		goto cs
	}
	if b3 == 0 {
		goto ct
	}
	b4 = b3
	b5 = fc
cu:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fd = int32(*(*uint8)(unsafe.Add(b, uint32(b4))))
	i8 = int32(*(*uint8)(unsafe.Add(b, uint32(b5))))
	if fd != i8 {
		goto cv
	}
	fe = 1
	if fd != 0 {
		b4 = b4 + fe
		b5 = b5 + fe
		goto cu
	}
	af = 1
C:
	if af != 0 {
		goto c
	}
	i9 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ja = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1113, 9045581, i9, ja)
	b = m.M
	a = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
c:
	if ei != 0 {
		f = ei
		goto b0
	}
	goto by
b1:
	bb = *(*int32)(unsafe.Add(b, uint32(ej)+8))
	ek = 8972091
	if bb == ek {
		goto cw
	}
	if bb == 0 {
		goto cx
	}
	bc = bb
	bd = ek
cy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	el = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	io = int32(*(*uint8)(unsafe.Add(b, uint32(bd))))
	if el != io {
		goto cz
	}
	em = 1
	if el != 0 {
		bc = bc + em
		bd = bd + em
		goto cy
	}
	L = 1
D:
	if L == 0 {
		goto c
	}
	goto b2
cw:
	L = 1
	goto D
cx:
	L = 0
	goto D
cz:
	L = 0
	goto D
b3:
	N = 1
	goto x
b4:
	N = 0
	goto x
b6:
	N = 0
	goto x
b7:
	bh = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eq = 8446657
	if bh == eq {
		goto cA
	}
	if bh == 0 {
		goto cB
	}
	bi = bh
	bj = eq
cC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	er = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	iq = int32(*(*uint8)(unsafe.Add(b, uint32(bj))))
	if er != iq {
		goto cD
	}
	es = 1
	if er != 0 {
		bi = bi + es
		bj = bj + es
		goto cC
	}
	O = 1
E:
	if O != 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(b, uint32(c)+8))
	et = 8672804
	if bk == et {
		goto cE
	}
	if bk == 0 {
		goto cF
	}
	bl = bk
	bm = et
cG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eu = int32(*(*uint8)(unsafe.Add(b, uint32(bl))))
	ir = int32(*(*uint8)(unsafe.Add(b, uint32(bm))))
	if eu != ir {
		goto cH
	}
	ev = 1
	if eu != 0 {
		bl = bl + ev
		bm = bm + ev
		goto cG
	}
	P = 1
F:
	if P != 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ew = 8661302
	if bn == ew {
		goto cI
	}
	if bn == 0 {
		goto cJ
	}
	bo = bn
	bp = ew
cK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(bo))))
	is = int32(*(*uint8)(unsafe.Add(b, uint32(bp))))
	if ex != is {
		goto cL
	}
	ey = 1
	if ex != 0 {
		bo = bo + ey
		bp = bp + ey
		goto cK
	}
	Q = 1
G:
	if Q != 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ez = 8661354
	if bq == ez {
		goto cM
	}
	if bq == 0 {
		goto cN
	}
	br = bq
	bs = ez
cO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eA = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	it = int32(*(*uint8)(unsafe.Add(b, uint32(bs))))
	if eA != it {
		goto cP
	}
	eB = 1
	if eA != 0 {
		br = br + eB
		bs = bs + eB
		goto cO
	}
	R = 1
H:
	if R != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eC = 8616076
	if bt == eC {
		goto cQ
	}
	if bt == 0 {
		goto cR
	}
	bu = bt
	bv = eC
cS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eD = int32(*(*uint8)(unsafe.Add(b, uint32(bu))))
	iu = int32(*(*uint8)(unsafe.Add(b, uint32(bv))))
	if eD != iu {
		goto cT
	}
	eE = 1
	if eD != 0 {
		bu = bu + eE
		bv = bv + eE
		goto cS
	}
	S = 1
I:
	if S != 0 {
		goto c
	}
	bw = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eF = 8697832
	if bw == eF {
		goto cU
	}
	if bw == 0 {
		goto cV
	}
	bx = bw
	by = eF
cW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	iv = int32(*(*uint8)(unsafe.Add(b, uint32(by))))
	if eG != iv {
		goto cX
	}
	eH = 1
	if eG != 0 {
		bx = bx + eH
		by = by + eH
		goto cW
	}
	T = 1
J:
	if T != 0 {
		goto c
	}
	iw = *(*int32)(unsafe.Add(b, uint32(f)+8))
	ix = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1034, 9045609, iw, ix)
	b = m.M
	a = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	goto c
cA:
	O = 1
	goto E
cB:
	O = 0
	goto E
cD:
	O = 0
	goto E
cE:
	P = 1
	goto F
cF:
	P = 0
	goto F
cH:
	P = 0
	goto F
cI:
	Q = 1
	goto G
cJ:
	Q = 0
	goto G
cL:
	Q = 0
	goto G
cM:
	R = 1
	goto H
cN:
	R = 0
	goto H
cP:
	R = 0
	goto H
cQ:
	S = 1
	goto I
cR:
	S = 0
	goto I
cT:
	S = 0
	goto I
cU:
	T = 1
	goto J
cV:
	T = 0
	goto J
cX:
	T = 0
	goto J
b8:
	U = 1
	goto y
b9:
	U = 0
	goto y
cb:
	U = 0
	goto y
cc:
	bC = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eL = 8670913
	if bC == eL {
		goto cY
	}
	if bC == 0 {
		goto cZ
	}
	bD = bC
	bE = eL
c0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eM = int32(*(*uint8)(unsafe.Add(b, uint32(bD))))
	iA = int32(*(*uint8)(unsafe.Add(b, uint32(bE))))
	if eM != iA {
		goto c1
	}
	eN = 1
	if eM != 0 {
		bD = bD + eN
		bE = bE + eN
		goto c0
	}
	V = 1
K:
	if V != 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eO = 8814324
	if bF == eO {
		goto c2
	}
	if bF == 0 {
		goto c3
	}
	bG = bF
	bH = eO
c4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(bG))))
	iB = int32(*(*uint8)(unsafe.Add(b, uint32(bH))))
	if eP != iB {
		goto c5
	}
	eQ = 1
	if eP != 0 {
		bG = bG + eQ
		bH = bH + eQ
		goto c4
	}
	W = 1
L:
	if W != 0 {
		goto c
	}
	iC = *(*int32)(unsafe.Add(b, uint32(f)+8))
	iD = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1034, 9045609, iC, iD)
	b = m.M
	a = m.StepsLeft
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	goto c
cY:
	V = 1
	goto K
cZ:
	V = 0
	goto K
c1:
	V = 0
	goto K
c2:
	W = 1
	goto L
c3:
	W = 0
	goto L
c5:
	W = 0
	goto L
cd:
	X = 1
	goto z
ce:
	X = 0
	goto z
cg:
	X = 0
	goto z
ch:
	bL = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eU = 8661364
	if bL == eU {
		goto c6
	}
	if bL == 0 {
		goto c7
	}
	bM = bL
	bN = eU
c8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eV = int32(*(*uint8)(unsafe.Add(b, uint32(bM))))
	iG = int32(*(*uint8)(unsafe.Add(b, uint32(bN))))
	if eV != iG {
		goto c9
	}
	eW = 1
	if eV != 0 {
		bM = bM + eW
		bN = bN + eW
		goto c8
	}
	Y = 1
M:
	if Y != 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(b, uint32(c)+8))
	eX = 8719601
	if bO == eX {
		goto da
	}
	if bO == 0 {
		goto db
	}
	bP = bO
	bQ = eX
dc:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eY = int32(*(*uint8)(unsafe.Add(b, uint32(bP))))
	iH = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	if eY != iH {
		goto dd
	}
	eZ = 1
	if eY != 0 {
		bP = bP + eZ
		bQ = bQ + eZ
		goto dc
	}
	Z = 1
N:
	if Z != 0 {
		goto c
	}
	iI = *(*int32)(unsafe.Add(b, uint32(f)+8))
	iJ = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1034, 9045609, iI, iJ)
	b = m.M
	a = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto c
c6:
	Y = 1
	goto M
c7:
	Y = 0
	goto M
c9:
	Y = 0
	goto M
da:
	Z = 1
	goto N
db:
	Z = 0
	goto N
dd:
	Z = 0
	goto N
ci:
	aa = 1
	goto A
cj:
	aa = 0
	goto A
cl:
	aa = 0
	goto A
cm:
	bU = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e3 = 8433670
	if bU == e3 {
		goto de
	}
	if bU == 0 {
		goto df
	}
	bV = bU
	bW = e3
dg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e4 = int32(*(*uint8)(unsafe.Add(b, uint32(bV))))
	iM = int32(*(*uint8)(unsafe.Add(b, uint32(bW))))
	if e4 != iM {
		goto dh
	}
	e5 = 1
	if e4 != 0 {
		bV = bV + e5
		bW = bW + e5
		goto dg
	}
	ab = 1
O:
	if ab != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(b, uint32(c)+8))
	e6 = 8697832
	if bX == e6 {
		goto di
	}
	if bX == 0 {
		goto dj
	}
	bY = bX
	bZ = e6
dk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e7 = int32(*(*uint8)(unsafe.Add(b, uint32(bY))))
	iN = int32(*(*uint8)(unsafe.Add(b, uint32(bZ))))
	if e7 != iN {
		goto dl
	}
	e8 = 1
	if e7 != 0 {
		bY = bY + e8
		bZ = bZ + e8
		goto dk
	}
	ac = 1
P:
	if ac != 0 {
		goto c
	}
	iO = *(*int32)(unsafe.Add(b, uint32(f)+8))
	iP = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1034, 9045609, iO, iP)
	b = m.M
	a = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	goto c
de:
	ab = 1
	goto O
df:
	ab = 0
	goto O
dh:
	ab = 0
	goto O
di:
	ac = 1
	goto P
dj:
	ac = 0
	goto P
dl:
	ac = 0
	goto P
cn:
	ad = 1
	goto B
co:
	ad = 0
	goto B
cq:
	ad = 0
	goto B
cr:
	iS = *(*int32)(unsafe.Add(b, uint32(c)+32))
	iT = *(*int32)(unsafe.Add(b, uint32(f)+12))
	m.StepsLeft = a - 1
	t = Fn5459(m, iS, iT, 1)
	b = m.M
	a = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	iV = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if iV == 0 {
		goto ay
	}
	m.StepsLeft = a - 1
	ae = Fn5215(m, t)
	b = m.M
	a = m.StepsLeft
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if ae == 0 {
		goto dm
	}
	iZ = *(*int32)(unsafe.Add(b, uint32(ae)))
	if iZ == 0 {
		goto dn
	}
do:
	i2 = *(*int32)(unsafe.Add(b, uint32(ae)+32))
	if i2 != 0 {
		goto dp
	}
dq:
	m.StepsLeft = a - 1
	Fn5204(m, ae)
	b = m.M
	a = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
ay:
	i6 = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[i6].(func(*base.Module, int32))(m, t)
	b = m.M
	a = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto c
dm:
	iX = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1050, 9047297, iX, t)
	b = m.M
	a = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	goto ay
dn:
	i0 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1118, 9052451, i0, t)
	b = m.M
	a = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	goto do
dp:
	i3 = *(*int32)(unsafe.Add(b, uint32(f)+8))
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1117, 9059942, i3, t)
	b = m.M
	a = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	goto dq
cs:
	af = 1
	goto C
ct:
	af = 0
	goto C
cv:
	af = 0
	goto C
bz:
	ag = 1
	goto s
bA:
	ag = 0
	goto s
bC:
	ag = 0
	goto s
bD:
	m.StepsLeft = a - 1
	fi = Fn5522(m, c, 8491895)
	b = m.M
	a = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if fi != 0 {
		g = fi
		goto Q
	}
	fj = c
dr:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b9 = 0
	ah = *(*int32)(unsafe.Add(b, uint32(fj)+20))
	if ah == b9 {
		g = b9
		goto Q
	}
	je = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	if je != 1 {
		g = b9
		goto Q
	}
	m.StepsLeft = a - 1
	fk = Fn5522(m, ah, 8491895)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if fk == 0 {
		fj = ah
		goto dr
	}
	g = fk
Q:
	m.StepsLeft = a - 1
	o = Fn5522(m, c, 8661241)
	b = m.M
	a = m.StepsLeft
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	if o == 0 {
		goto ds
	}
	m.StepsLeft = a - 1
	ai = Fn5215(m, o)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if ai == 0 {
		goto dt
	}
	jq = *(*int32)(unsafe.Add(b, uint32(ai)+32))
	if jq != 0 {
		goto du
	}
	m.StepsLeft = a - 1
	Fn5204(m, ai)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	jy = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	z = Fn5509(m, jy, c)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	n = Fn5222(m, o, z)
	b = m.M
	a = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if n == 0 {
		goto dv
	}
	jI = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[jI].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if z != 0 {
		goto dw
	}
dx:
	jM = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if jM <= 0 {
		goto az
	}
	fm = 0
	ca = fm
	fn = fm
dy:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jN = *(*int32)(unsafe.Add(b, uint32(d)+108))
	jO = *(*int32)(unsafe.Add(b, uint32(jN+ca)))
	cb = *(*int32)(unsafe.Add(b, uint32(jO)+4))
	if cb == n {
		goto dz
	}
	if cb == 0 {
		goto dA
	}
	if n == 0 {
		goto dB
	}
	cc = cb
	cd = n
dC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fo = int32(*(*uint8)(unsafe.Add(b, uint32(cc))))
	jP = int32(*(*uint8)(unsafe.Add(b, uint32(cd))))
	if fo != jP {
		goto dD
	}
	fp = 1
	if fo != 0 {
		cc = cc + fp
		cd = cd + fp
		goto dC
	}
	A = 1
i:
	if A == 0 {
		goto dE
	}
	fr = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, fr, 1033, 9045355, n, fr)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto h
ds:
	fl = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1052, 9053007, fl, fl)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if g == 0 {
		e = c
		goto b
	}
	ji = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[ji].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	e = c
	goto b
dt:
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1041, 9046271, o, 0)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if g != 0 {
		goto dF
	}
dG:
	jo = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[jo].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	e = c
	goto b
dF:
	jm = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[jm].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto dG
du:
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1041, 9046305, o, 0)
	b = m.M
	a = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if g != 0 {
		goto dH
	}
dI:
	m.StepsLeft = a - 1
	Fn5204(m, ai)
	b = m.M
	a = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[jv].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	e = c
	goto b
dH:
	js = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[js].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	goto dI
dv:
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1041, 9046229, o, 0)
	b = m.M
	a = m.StepsLeft
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if g != 0 {
		goto dJ
	}
dK:
	jE = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[jE].(func(*base.Module, int32))(m, o)
	b = m.M
	a = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	if z == 0 {
		e = c
		goto b
	}
	jG = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[jG].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	e = c
	goto b
dJ:
	jC = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[jC].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	goto dK
dw:
	jK = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[jK].(func(*base.Module, int32))(m, z)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto dx
az:
	m.StepsLeft = a - 1
	q = Fn5740(m, d, n)
	b = m.M
	a = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if q == 0 {
		goto dL
	}
	jU = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	j = m.T0[jU].(func(*base.Module, int32) int32)(m, 24)
	b = m.M
	a = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if j == 0 {
		goto dM
	}
	d0 = 0
	*(*int64)(unsafe.Add(b, uint32(j)+8)) = d0
	*(*int64)(unsafe.Add(b, uint32(j)+16)) = d0
	*(*int64)(unsafe.Add(b, uint32(j))) = d0
	*(*int32)(unsafe.Add(b, uint32(j)+8)) = q
	m.StepsLeft = a - 1
	j1 = Fn5078(m, n)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j)+4)) = j1
	*(*int32)(unsafe.Add(b, uint32(j)+20)) = 1
	j3 = *(*int32)(unsafe.Add(b, uint32(d)+60))
	*(*int32)(unsafe.Add(b, uint32(d)+60)) = j
	*(*int32)(unsafe.Add(b, uint32(j))) = j3
	if g == 0 {
		goto R
	}
	if q == 0 {
		goto aA
	}
	fw = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if fw == 0 {
		goto aA
	}
	aj = fw
dN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j4 = *(*int32)(unsafe.Add(b, uint32(aj)+4))
	if j4 == 1 {
		goto dO
	}
	fx = *(*int32)(unsafe.Add(b, uint32(aj)+24))
	if fx != 0 {
		aj = fx
		goto dN
	}
aA:
	ak = 0
dP:
	if ak == 0 {
		goto R
	}
	m.StepsLeft = a - 1
	j5 = Fn5520(m, ak, 8491895)
	b = m.M
	a = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 != 0 {
		goto R
	}
	m.StepsLeft = a - 1
	j7 = Fn5526(m, ak, 8491895, g)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
R:
	fy = *(*int32)(unsafe.Add(b, uint32(d)+108))
	if fy != 0 {
		cf = fy
		goto aB
	}
	*(*int64)(unsafe.Add(b, uint32(d)+100)) = 17179869184
	j9 = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	ce = m.T0[j9].(func(*base.Module, int32) int32)(m, 16)
	b = m.M
	a = m.StepsLeft
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+108)) = ce
	if ce != 0 {
		cf = ce
		goto aB
	}
	fz = 0
	fA = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if fA == fz {
		goto dQ
	}
	fB = fz
dR:
	kc = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = kc + 1
	kd = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5536(m, fA, fB, kd, 18, 0)
	b = m.M
	a = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
aC:
	if q == 0 {
		goto aD
	}
	fI = *(*int32)(unsafe.Add(b, uint32(q)+12))
	if fI == 0 {
		goto aD
	}
	al = fI
dS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	km = *(*int32)(unsafe.Add(b, uint32(al)+4))
	if km == 1 {
		goto dT
	}
	fJ = *(*int32)(unsafe.Add(b, uint32(al)+24))
	if fJ != 0 {
		al = fJ
		goto dS
	}
aD:
	ci = 0
dU:
	if ci == 0 {
		goto dV
	}
	m.StepsLeft = a - 1
	Fn5741(m, d, ci)
	b = m.M
	a = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if 0 < am {
		goto dW
	}
dX:
	if g != 0 {
		goto dY
	}
dZ:
	kt = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[kt].(func(*base.Module, int32))(m, n)
	b = m.M
	a = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = j
	goto d
dz:
	A = 1
	goto i
dA:
	A = 0
	goto i
dB:
	A = 0
	goto i
dD:
	A = 0
	goto i
dE:
	fq = fn + 1
	jQ = *(*int32)(unsafe.Add(b, uint32(d)+100))
	if fq < jQ {
		ca = ca + 4
		fn = fq
		goto dy
	}
	goto az
dL:
	fs = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, fs, 1065, 9047145, n, fs)
	b = m.M
	a = m.StepsLeft
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	goto h
dM:
	ft = 0
	fu = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if fu == ft {
		goto d0
	}
	fv = ft
d1:
	jX = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = jX + 1
	jY = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5536(m, fu, fv, jY, 18, 0)
	b = m.M
	a = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5454(m, q)
	b = m.M
	a = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	goto h
d0:
	jW = *(*int32)(unsafe.Add(b, uint32(d)+4))
	fv = jW
	goto d1
dO:
	ak = aj
	goto dP
aB:
	fC = *(*int32)(unsafe.Add(b, uint32(d)+100))
	kf = *(*int32)(unsafe.Add(b, uint32(d)+104))
	if kf <= fC {
		goto d2
	}
	fH = cf
	ch = fC
d3:
	*(*int32)(unsafe.Add(b, uint32(fH+ch<<2))) = j
	*(*int32)(unsafe.Add(b, uint32(d)+100)) = ch + 1
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = j
	goto aC
dQ:
	kb = *(*int32)(unsafe.Add(b, uint32(d)+4))
	fB = kb
	goto dR
d2:
	fD = 4
	m.StepsLeft = a - 1
	cg = Fn5565(m, cf, fD, h9, fD)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if cg != 0 {
		*(*int32)(unsafe.Add(b, uint32(d)+108)) = cg
		kl = *(*int32)(unsafe.Add(b, uint32(d)+100))
		fH = cg
		ch = kl
		goto d3
	}
	fE = 0
	fF = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if fF == fE {
		goto d4
	}
	fG = fE
d5:
	ki = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = ki + 1
	kj = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5536(m, fF, fG, kj, 18, 0)
	b = m.M
	a = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto aC
d4:
	kh = *(*int32)(unsafe.Add(b, uint32(d)+4))
	fG = kh
	goto d5
dT:
	ci = al
	goto dU
dV:
	kn = *(*int32)(unsafe.Add(b, uint32(d)+68))
	m.StepsLeft = a - 1
	Fn5739(m, d, q, 1022, 9037330, kn, 0)
	b = m.M
	a = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = 0
	goto h
dW:
	fK = 1
	fL = am - fK
	*(*int32)(unsafe.Add(b, uint32(d)+100)) = fL
	fM = *(*int32)(unsafe.Add(b, uint32(d)+108))
	if am != fK {
		goto d6
	}
	fN = 0
d7:
	*(*int32)(unsafe.Add(b, uint32(d)+96)) = fN
	*(*int32)(unsafe.Add(b, uint32(fM+fL<<2))) = 0
	goto dX
d6:
	kq = *(*int32)(unsafe.Add(b, uint32(fM+am<<2-8)))
	fN = kq
	goto d7
dY:
	kr = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[kr].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	goto dZ
bE:
	an = 1
	goto t
bF:
	an = 0
	goto t
bH:
	an = 0
	goto t
bI:
	m.StepsLeft = a - 1
	B = Fn5522(m, c, 8661241)
	b = m.M
	a = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if B == 0 {
		goto d8
	}
	ky = *(*int32)(unsafe.Add(b, uint32(c)+32))
	m.StepsLeft = a - 1
	C = Fn5509(m, ky, c)
	b = m.M
	a = m.StepsLeft
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	i = Fn5222(m, B, C)
	b = m.M
	a = m.StepsLeft
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if i == 0 {
		goto d9
	}
	kG = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[kG].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if C != 0 {
		goto ea
	}
eb:
	m.StepsLeft = a - 1
	fS = Fn5522(m, c, 8491895)
	b = m.M
	a = m.StepsLeft
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	if fS != 0 {
		u = fS
		goto S
	}
	fT = c
ec:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cm = 0
	ao = *(*int32)(unsafe.Add(b, uint32(fT)+20))
	if ao == cm {
		u = cm
		goto S
	}
	kL = *(*int32)(unsafe.Add(b, uint32(ao)+4))
	if kL != 1 {
		u = cm
		goto S
	}
	m.StepsLeft = a - 1
	fU = Fn5522(m, ao, 8491895)
	b = m.M
	a = m.StepsLeft
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	if fU == 0 {
		fT = ao
		goto ec
	}
	u = fU
S:
	kN = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if kN <= 0 {
		goto aE
	}
	fV = 0
	cn = fV
	fW = fV
ed:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kO = *(*int32)(unsafe.Add(b, uint32(d)+124))
	kP = *(*int32)(unsafe.Add(b, uint32(kO+cn)))
	co = *(*int32)(unsafe.Add(b, uint32(kP)+4))
	if co == i {
		goto ee
	}
	if co == 0 {
		goto ef
	}
	if i == 0 {
		goto eg
	}
	cp = co
	cq = i
eh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fX = int32(*(*uint8)(unsafe.Add(b, uint32(cp))))
	kQ = int32(*(*uint8)(unsafe.Add(b, uint32(cq))))
	if fX != kQ {
		goto ei
	}
	fY = 1
	if fX != 0 {
		cp = cp + fY
		cq = cq + fY
		goto eh
	}
	D = 1
j:
	if D == 0 {
		goto ej
	}
	cr = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, cr, 1044, 9045397, i, cr)
	b = m.M
	a = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	l = cr
e:
	if u != 0 {
		goto ek
	}
el:
	if l == 0 {
		goto em
	}
	me = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[me].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+52)) = l
	goto d
d8:
	fR = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1052, 9053059, fR, fR)
	b = m.M
	a = m.StepsLeft
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	e = c
	goto b
d9:
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1041, 9046748, B, 0)
	b = m.M
	a = m.StepsLeft
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	kC = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[kC].(func(*base.Module, int32))(m, B)
	b = m.M
	a = m.StepsLeft
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if C == 0 {
		e = c
		goto b
	}
	kE = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[kE].(func(*base.Module, int32))(m, C)
	b = m.M
	a = m.StepsLeft
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	e = c
	goto b
ea:
	kI = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[kI].(func(*base.Module, int32))(m, C)
	b = m.M
	a = m.StepsLeft
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	goto eb
aE:
	m.StepsLeft = a - 1
	p = Fn5740(m, d, i)
	b = m.M
	a = m.StepsLeft
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if p == 0 {
		goto en
	}
	kV = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	k = m.T0[kV].(func(*base.Module, int32) int32)(m, 20)
	b = m.M
	a = m.StepsLeft
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if k == 0 {
		goto eo
	}
	h7 = 0
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = h7
	*(*int32)(unsafe.Add(b, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(b, uint32(k))) = h7
	*(*int32)(unsafe.Add(b, uint32(k)+8)) = p
	m.StepsLeft = a - 1
	k2 = Fn5078(m, i)
	b = m.M
	a = m.StepsLeft
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = k2
	k4 = *(*int32)(unsafe.Add(b, uint32(d)+64))
	*(*int32)(unsafe.Add(b, uint32(d)+64)) = k
	*(*int32)(unsafe.Add(b, uint32(k))) = k4
	if u == 0 {
		goto T
	}
	if p == 0 {
		goto aF
	}
	f3 = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if f3 == 0 {
		goto aF
	}
	ap = f3
ep:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k5 = *(*int32)(unsafe.Add(b, uint32(ap)+4))
	if k5 == 1 {
		goto eq
	}
	f4 = *(*int32)(unsafe.Add(b, uint32(ap)+24))
	if f4 != 0 {
		ap = f4
		goto ep
	}
aF:
	aq = 0
er:
	if aq == 0 {
		goto T
	}
	m.StepsLeft = a - 1
	k6 = Fn5520(m, aq, 8491895)
	b = m.M
	a = m.StepsLeft
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	if k6 != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	k8 = Fn5526(m, aq, 8491895, u)
	b = m.M
	a = m.StepsLeft
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
T:
	f5 = *(*int32)(unsafe.Add(b, uint32(d)+124))
	if f5 != 0 {
		cv = f5
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(d)+116)) = 17179869184
	la = *(*int32)(unsafe.Add(b, _consts[16]))
	m.StepsLeft = a - 1
	ct = m.T0[la].(func(*base.Module, int32) int32)(m, 16)
	b = m.M
	a = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+124)) = ct
	if ct != 0 {
		cv = ct
		goto aG
	}
	cu = 0
	f6 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f6 == cu {
		goto es
	}
	f7 = cu
et:
	ld = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = ld + 1
	le = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5536(m, f6, f7, le, 18, 0)
	b = m.M
	a = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	l = cu
	goto e
ee:
	D = 1
	goto j
ef:
	D = 0
	goto j
eg:
	D = 0
	goto j
ei:
	D = 0
	goto j
ej:
	fZ = fW + 1
	kR = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if fZ < kR {
		cn = cn + 4
		fW = fZ
		goto ed
	}
	goto aE
en:
	f0 = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1065, 9047145, i, f0)
	b = m.M
	a = m.StepsLeft
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	l = f0
	goto e
eo:
	cs = 0
	f1 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f1 == cs {
		goto eu
	}
	f2 = cs
ev:
	kY = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = kY + 1
	kZ = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5536(m, f1, f2, kZ, 18, 0)
	b = m.M
	a = m.StepsLeft
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5454(m, p)
	b = m.M
	a = m.StepsLeft
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	l = cs
	goto e
eu:
	kX = *(*int32)(unsafe.Add(b, uint32(d)+4))
	f2 = kX
	goto ev
eq:
	aq = ap
	goto er
aG:
	cw = *(*int32)(unsafe.Add(b, uint32(d)+116))
	lg = *(*int32)(unsafe.Add(b, uint32(d)+128))
	if lg <= cw {
		goto ew
	}
	lj = *(*int32)(unsafe.Add(b, uint32(d3)))
	if lj <= cw {
		goto ex
	}
	gb = cv
	ar = cw
ey:
	*(*int32)(unsafe.Add(b, uint32(gb+ar<<2))) = k
	*(*int32)(unsafe.Add(b, uint32(d)+116)) = ar + 1
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = k
	cA = 0
	if ar < cA {
		l = cA
		goto e
	}
	if p == 0 {
		goto aH
	}
	gc = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if gc == 0 {
		goto aH
	}
	as = gc
ez:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lq = *(*int32)(unsafe.Add(b, uint32(as)+4))
	if lq == 1 {
		goto eA
	}
	gd = *(*int32)(unsafe.Add(b, uint32(as)+24))
	if gd != 0 {
		as = gd
		goto ez
	}
aH:
	cB = 0
eB:
	if cB == 0 {
		goto eC
	}
	m.StepsLeft = a - 1
	Fn5741(m, d, cB)
	b = m.M
	a = m.StepsLeft
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(b, uint32(d)+116))
	if 0 < at {
		goto eD
	}
eE:
	if p == 0 {
		goto aI
	}
	gi = *(*int32)(unsafe.Add(b, uint32(p)+12))
	if gi == 0 {
		goto aI
	}
	au = gi
eF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lv = *(*int32)(unsafe.Add(b, uint32(au)+4))
	if lv == 1 {
		goto eG
	}
	gj = *(*int32)(unsafe.Add(b, uint32(au)+24))
	if gj != 0 {
		au = gj
		goto eF
	}
aI:
	r = 0
eH:
	if r == 0 {
		goto eI
	}
	lx = *(*int32)(unsafe.Add(b, uint32(r)+36))
	if lx == 0 {
		goto U
	}
	ly = *(*int32)(unsafe.Add(b, uint32(r)+4))
	if ly != 1 {
		goto U
	}
	cC = *(*int32)(unsafe.Add(b, uint32(r)+8))
	gl = 8556414
	if cC == gl {
		goto eJ
	}
	if cC == 0 {
		goto eK
	}
	cD = cC
	cE = gl
eL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gm = int32(*(*uint8)(unsafe.Add(b, uint32(cD))))
	lz = int32(*(*uint8)(unsafe.Add(b, uint32(cE))))
	if gm != lz {
		goto eM
	}
	gn = 1
	if gm != 0 {
		cD = cD + gn
		cE = cE + gn
		goto eL
	}
	av = 1
V:
	if av == 0 {
		goto U
	}
	lA = *(*int32)(unsafe.Add(b, uint32(r)+36))
	cF = *(*int32)(unsafe.Add(b, uint32(lA)+8))
	gp = 8972091
	if cF == gp {
		goto eN
	}
	if cF == 0 {
		goto eO
	}
	cG = cF
	cH = gp
eP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gq = int32(*(*uint8)(unsafe.Add(b, uint32(cG))))
	lB = int32(*(*uint8)(unsafe.Add(b, uint32(cH))))
	if gq != lB {
		goto eQ
	}
	gr = 1
	if gq != 0 {
		cG = cG + gr
		cH = cH + gr
		goto eP
	}
	aw = 1
W:
	if aw != 0 {
		goto eR
	}
U:
	gs = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1038, 9049255, i, gs)
	b = m.M
	a = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	l = gs
	goto e
es:
	lc = *(*int32)(unsafe.Add(b, uint32(d)+4))
	f7 = lc
	goto et
ew:
	cx = 0
	lh = *(*int32)(unsafe.Add(b, uint32(k)+8))
	m.StepsLeft = a - 1
	Fn5739(m, d, lh, 1065, 9057227, cx, cx)
	b = m.M
	a = m.StepsLeft
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	l = cx
	goto e
ex:
	f8 = 4
	m.StepsLeft = a - 1
	cy = Fn5565(m, cv, f8, d3, f8)
	b = m.M
	a = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if cy != 0 {
		*(*int32)(unsafe.Add(b, uint32(d)+124)) = cy
		lp = *(*int32)(unsafe.Add(b, uint32(d)+116))
		gb = cy
		ar = lp
		goto ey
	}
	cz = 0
	f9 = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if f9 == cz {
		goto eS
	}
	ga = cz
eT:
	lm = *(*int32)(unsafe.Add(b, uint32(d)+36))
	*(*int32)(unsafe.Add(b, uint32(d)+36)) = lm + 1
	ln = *(*int32)(unsafe.Add(b, uint32(d)))
	m.StepsLeft = a - 1
	Fn5536(m, f9, ga, ln, 18, 0)
	b = m.M
	a = m.StepsLeft
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	l = cz
	goto e
eS:
	ll = *(*int32)(unsafe.Add(b, uint32(d)+4))
	ga = ll
	goto eT
eA:
	cB = as
	goto eB
eC:
	lr = *(*int32)(unsafe.Add(b, uint32(d)+68))
	m.StepsLeft = a - 1
	Fn5739(m, d, p, 1022, 9037330, lr, 0)
	b = m.M
	a = m.StepsLeft
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = 0
	l = cA
	goto e
eD:
	ge = 1
	gf = at - ge
	*(*int32)(unsafe.Add(b, uint32(d)+116)) = gf
	gg = *(*int32)(unsafe.Add(b, uint32(d)+124))
	if at != ge {
		goto eU
	}
	gh = 0
eV:
	*(*int32)(unsafe.Add(b, uint32(d)+112)) = gh
	*(*int32)(unsafe.Add(b, uint32(gg+gf<<2))) = 0
	goto eE
eU:
	lu = *(*int32)(unsafe.Add(b, uint32(gg+at<<2-8)))
	gh = lu
	goto eV
eG:
	r = au
	goto eH
eI:
	gk = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1022, 9044300, i, gk)
	b = m.M
	a = m.StepsLeft
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	l = gk
	goto e
eR:
	gt = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if gt != 0 {
		goto eW
	}
eX:
	l = k
	goto e
eJ:
	av = 1
	goto V
eK:
	av = 0
	goto V
eM:
	av = 0
	goto V
eN:
	aw = 1
	goto W
eO:
	aw = 0
	goto W
eQ:
	aw = 0
	goto W
eW:
	h = gt
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	lD = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if lD == 0 {
		goto g
	}
	lE = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if lE != 1 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(b, uint32(h)+8))
	gu = 8433670
	if cI == gu {
		goto eY
	}
	if cI == 0 {
		goto eZ
	}
	cJ = cI
	cK = gu
e0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gv = int32(*(*uint8)(unsafe.Add(b, uint32(cJ))))
	lF = int32(*(*uint8)(unsafe.Add(b, uint32(cK))))
	if gv != lF {
		goto e1
	}
	gw = 1
	if gv != 0 {
		cJ = cJ + gw
		cK = cK + gw
		goto e0
	}
	ax = 1
X:
	gx = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if ax != 0 {
		goto e2
	}
	gB = gx
e3:
	if gB == 0 {
		goto g
	}
	lI = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if lI != 1 {
		goto f
	}
	cO = *(*int32)(unsafe.Add(b, uint32(h)+8))
	gC = 8697832
	if cO == gC {
		goto e4
	}
	if cO == 0 {
		goto e5
	}
	cP = cO
	cQ = gC
e6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gD = int32(*(*uint8)(unsafe.Add(b, uint32(cP))))
	lJ = int32(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	if gD != lJ {
		goto e7
	}
	gE = 1
	if gD != 0 {
		cP = cP + gE
		cQ = cQ + gE
		goto e6
	}
	az = 1
Y:
	if az == 0 {
		goto f
	}
	lK = *(*int32)(unsafe.Add(b, uint32(h)+36))
	cR = *(*int32)(unsafe.Add(b, uint32(lK)+8))
	gF = 8972091
	if cR == gF {
		goto e8
	}
	if cR == 0 {
		goto e9
	}
	cS = cR
	cT = gF
fa:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gG = int32(*(*uint8)(unsafe.Add(b, uint32(cS))))
	lL = int32(*(*uint8)(unsafe.Add(b, uint32(cT))))
	if gG != lL {
		goto fb
	}
	gH = 1
	if gG != 0 {
		cS = cS + gH
		cT = cT + gH
		goto fa
	}
	aA = 1
Z:
	if aA == 0 {
		goto f
	}
	m.StepsLeft = a - 1
	s = Fn5522(m, h, 8704121)
	b = m.M
	a = m.StepsLeft
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	if s != 0 {
		goto fc
	}
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1053, 9053951, i, 0)
	b = m.M
	a = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
f:
	l4 = *(*int32)(unsafe.Add(b, uint32(h)+36))
	if l4 == 0 {
		goto g
	}
	l5 = *(*int32)(unsafe.Add(b, uint32(h)+4))
	if l5 != 1 {
		goto g
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(h)+8))
	gT = 8417824
	if cZ == gT {
		goto fd
	}
	if cZ == 0 {
		goto fe
	}
	c0 = cZ
	c1 = gT
ff:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gU = int32(*(*uint8)(unsafe.Add(b, uint32(c0))))
	l6 = int32(*(*uint8)(unsafe.Add(b, uint32(c1))))
	if gU != l6 {
		goto fg
	}
	gV = 1
	if gU != 0 {
		c0 = c0 + gV
		c1 = c1 + gV
		goto ff
	}
	aD = 1
aa:
	if aD == 0 {
		goto g
	}
	l7 = *(*int32)(unsafe.Add(b, uint32(h)+36))
	c2 = *(*int32)(unsafe.Add(b, uint32(l7)+8))
	gW = 8972091
	if c2 == gW {
		goto fh
	}
	if c2 == 0 {
		goto fi
	}
	c3 = c2
	c4 = gW
fj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gX = int32(*(*uint8)(unsafe.Add(b, uint32(c3))))
	l8 = int32(*(*uint8)(unsafe.Add(b, uint32(c4))))
	if gX != l8 {
		goto fk
	}
	gY = 1
	if gX != 0 {
		c3 = c3 + gY
		c4 = c4 + gY
		goto fj
	}
	aE = 1
ab:
	if aE == 0 {
		goto g
	}
	gZ = *(*int32)(unsafe.Add(b, uint32(h)+12))
	if gZ != 0 {
		h = gZ
		goto aJ
	}
g:
	c5 = h
fl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g0 = *(*int32)(unsafe.Add(b, uint32(c5)+24))
	if g0 != 0 {
		h = g0
		goto aJ
	}
	g1 = *(*int32)(unsafe.Add(b, uint32(c5)+20))
	if g1 != c {
		c5 = g1
		goto fl
	}
	goto eX
eY:
	ax = 1
	goto X
eZ:
	ax = 0
	goto X
e1:
	ax = 0
	goto X
fc:
	gI = 0
	if s == gI {
		goto ac
	}
	aB = gI
fm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gJ = s + aB
	lS = int32(*(*uint8)(unsafe.Add(b, uint32(gJ))))
	gK = lS - 9
	gL = 0
	if base.B2i32(23 < uint32(gK))|base.B2i32(int32(1)<<(uint(gK)%32)&8388627 == gL) == gL {
		goto fn
	}
	if aB == 0 {
		goto fo
	}
	E = s
	aC = gJ
fp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cV = int32(*(*uint8)(unsafe.Add(b, uint32(aC))))
	switch cV {
	case 0:
		cY = E
		goto ad
	default:
		gQ = cV
		gR = aC
	case 9, 10, 13, 32:
		goto fq
	}
fr:
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(gQ)
	gS = 1
	E = E + gS
	aC = gR + gS
	goto fp
fs:
	lO = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	lP = Fn5779(m, lO, 0)
	b = m.M
	a = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	if lP != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1107, 9049081, i, 0)
	b = m.M
	a = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto f
e2:
	cL = *(*int32)(unsafe.Add(b, uint32(gx)+8))
	gy = 8972091
	if cL == gy {
		goto ft
	}
	if cL == 0 {
		goto fu
	}
	cM = cL
	cN = gy
fv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gz = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	lG = int32(*(*uint8)(unsafe.Add(b, uint32(cN))))
	if gz != lG {
		goto fw
	}
	gA = 1
	if gz != 0 {
		cM = cM + gA
		cN = cN + gA
		goto fv
	}
	ay = 1
ae:
	if ay != 0 {
		goto fs
	}
	lH = *(*int32)(unsafe.Add(b, uint32(h)+36))
	gB = lH
	goto e3
ft:
	ay = 1
	goto ae
fu:
	ay = 0
	goto ae
fw:
	ay = 0
	goto ae
e4:
	az = 1
	goto Y
e5:
	az = 0
	goto Y
e7:
	az = 0
	goto Y
e8:
	aA = 1
	goto Z
e9:
	aA = 0
	goto Z
fb:
	aA = 0
	goto Z
fx:
	lW = *(*int32)(unsafe.Add(b, uint32(r)+12))
	m.StepsLeft = a - 1
	lX = Fn5779(m, lW, s)
	b = m.M
	a = m.StepsLeft
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	if lX == 0 {
		goto fy
	}
fz:
	l2 = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[l2].(func(*base.Module, int32))(m, s)
	b = m.M
	a = m.StepsLeft
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	goto f
ac:
	goto fx
fn:
	aB = aB + 1
	goto fm
ad:
	lV = 0
	*(*uint8)(unsafe.Add(b, uint32(cY))) = uint8(lV)
	goto ac
fo:
	v = s
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gM = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	switch gM {
	case 0:
		goto ac
	default:
	case 9, 10, 13, 32:
		goto fA
	}
	v = v + 1
	goto aK
fA:
	gN = gM
	cU = v
fB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch gN & 255 {
	case 0:
		cY = v
		goto ad
	default:
	case 9, 10, 13, 32:
		goto fC
	}
	v = cU
	goto aK
fC:
	gO = cU + 1
	lT = int32(*(*uint8)(unsafe.Add(b, uint32(gO))))
	gN = lT
	cU = gO
	goto fB
fq:
	cW = cV
	cX = aC
fD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	switch cW & 255 {
	case 0:
		cY = E
		goto ad
	default:
		gQ = cW
		gR = cX
		goto fr
	case 9, 10, 13, 32:
	}
	gP = cX + 1
	lU = int32(*(*uint8)(unsafe.Add(b, uint32(gP))))
	cW = lU
	cX = gP
	goto fD
fy:
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1013, 9049146, i, s)
	b = m.M
	a = m.StepsLeft
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto fz
fd:
	aD = 1
	goto aa
fe:
	aD = 0
	goto aa
fg:
	aD = 0
	goto aa
fh:
	aE = 1
	goto ab
fi:
	aE = 0
	goto ab
fk:
	aE = 0
	goto ab
ek:
	l9 = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[l9].(func(*base.Module, int32))(m, u)
	b = m.M
	a = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto el
em:
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1043, 9046786, i, 0)
	b = m.M
	a = m.StepsLeft
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[mc].(func(*base.Module, int32))(m, i)
	b = m.M
	a = m.StepsLeft
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	e = c
	goto b
fE:
	dh = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hd = 8704121
	if dh == hd {
		goto fF
	}
	if dh == 0 {
		goto fG
	}
	di = dh
	dj = hd
fH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	he = int32(*(*uint8)(unsafe.Add(b, uint32(di))))
	mJ = int32(*(*uint8)(unsafe.Add(b, uint32(dj))))
	if he != mJ {
		goto fI
	}
	hf = 1
	if he != 0 {
		di = di + hf
		dj = dj + hf
		goto fH
	}
	aJ = 1
af:
	if aJ != 0 {
		goto aL
	}
	dk = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hg = 8704533
	if dk == hg {
		goto fJ
	}
	if dk == 0 {
		goto fK
	}
	dl = dk
	dm = hg
fL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hh = int32(*(*uint8)(unsafe.Add(b, uint32(dl))))
	mK = int32(*(*uint8)(unsafe.Add(b, uint32(dm))))
	if hh != mK {
		goto fM
	}
	hi = 1
	if hh != 0 {
		dl = dl + hi
		dm = dm + hi
		goto fL
	}
	aK = 1
ag:
	if aK != 0 {
		goto aL
	}
	dn = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hj = 8670913
	if dn == hj {
		goto fN
	}
	if dn == 0 {
		goto fO
	}
	do = dn
	dp = hj
fP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hk = int32(*(*uint8)(unsafe.Add(b, uint32(do))))
	mL = int32(*(*uint8)(unsafe.Add(b, uint32(dp))))
	if hk != mL {
		goto fQ
	}
	hl = 1
	if hk != 0 {
		do = do + hl
		dp = dp + hl
		goto fP
	}
	aL = 1
ah:
	if aL == 0 {
		goto fR
	}
aL:
	m.StepsLeft = a - 1
	mM = Fn5520(m, c, 8491895)
	b = m.M
	a = m.StepsLeft
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	if mM != 0 {
		goto m
	}
	hm = c
fS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = *(*int32)(unsafe.Add(b, uint32(hm)+20))
	if aM == 0 {
		goto au
	}
	mO = *(*int32)(unsafe.Add(b, uint32(aM)+4))
	if mO != 1 {
		goto au
	}
	m.StepsLeft = a - 1
	dq = Fn5522(m, aM, 8491895)
	b = m.M
	a = m.StepsLeft
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if dq == 0 {
		hm = aM
		goto fS
	}
	m.StepsLeft = a - 1
	mQ = Fn5526(m, c, 8491895, dq)
	b = m.M
	a = m.StepsLeft
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	mS = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[mS].(func(*base.Module, int32))(m, dq)
	b = m.M
	a = m.StepsLeft
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	goto m
bJ:
	aF = 1
	goto u
bK:
	aF = 0
	goto u
bM:
	aF = 0
	goto u
bN:
	c9 = *(*int32)(unsafe.Add(b, uint32(c)+8))
	g5 = 8672804
	if c9 == g5 {
		goto fT
	}
	if c9 == 0 {
		goto fU
	}
	da = c9
	db = g5
fV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g6 = int32(*(*uint8)(unsafe.Add(b, uint32(da))))
	mh = int32(*(*uint8)(unsafe.Add(b, uint32(db))))
	if g6 != mh {
		goto fW
	}
	g7 = 1
	if g6 != 0 {
		da = da + g7
		db = db + g7
		goto fV
	}
	aG = 1
ai:
	if aG == 0 {
		goto fE
	}
	goto bO
fT:
	aG = 1
	goto ai
fU:
	aG = 0
	goto ai
fW:
	aG = 0
	goto ai
bP:
	mk = *(*int32)(unsafe.Add(b, uint32(c)+32))
	ml = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	G = Fn5466(m, mk, ml, 8704121, 0)
	b = m.M
	a = m.StepsLeft
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	if G == 0 {
		goto bQ
	}
	mn = *(*int32)(unsafe.Add(b, uint32(c)+12))
	m.StepsLeft = a - 1
	mo = Fn5482(m, mn, G)
	b = m.M
	a = m.StepsLeft
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(b, uint32(G)+32))
	m.StepsLeft = a - 1
	mr = Fn5456(m, mq, F)
	b = m.M
	a = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	mt = Fn5484(m, G, mr)
	b = m.M
	a = m.StepsLeft
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	aH = G
	dc = 0
	goto ax
bR:
	if dc == 0 {
		goto fX
	}
fY:
	mE = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[mE].(func(*base.Module, int32))(m, dd)
	b = m.M
	a = m.StepsLeft
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	goto d
fX:
	m.StepsLeft = a - 1
	mC = Fn5526(m, aH, 8491895, dd)
	b = m.M
	a = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	goto fY
bS:
	aI = 1
	goto v
bT:
	aI = 0
	goto v
bV:
	aI = 0
	goto v
fR:
	dr = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hn = 8435714
	if dr == hn {
		goto fZ
	}
	if dr == 0 {
		goto f0
	}
	ds = dr
	dt = hn
f1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ho = int32(*(*uint8)(unsafe.Add(b, uint32(ds))))
	mU = int32(*(*uint8)(unsafe.Add(b, uint32(dt))))
	if ho != mU {
		goto f2
	}
	hp = 1
	if ho != 0 {
		ds = ds + hp
		dt = dt + hp
		goto f1
	}
	aN = 1
aj:
	hq = 0
	if base.B2i32(aN == hq)|base.B2i32(d2 == c) == hq {
		goto f3
	}
	dA = *(*int32)(unsafe.Add(b, uint32(c)+8))
	hz = 8704290
	if dA == hz {
		goto f4
	}
	if dA == 0 {
		goto f5
	}
	dB = dA
	dC = hz
f6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hA = int32(*(*uint8)(unsafe.Add(b, uint32(dB))))
	m0 = int32(*(*uint8)(unsafe.Add(b, uint32(dC))))
	if hA != m0 {
		goto f7
	}
	hB = 1
	if hA != 0 {
		dB = dB + hB
		dC = dC + hB
		goto f6
	}
	aQ = 1
ak:
	if aQ == 0 {
		goto d
	}
	hC = *(*int32)(unsafe.Add(b, uint32(d)+32))
	if hC&256 != 0 {
		goto f8
	}
	if hC&512 == 0 {
		goto d
	}
	hE = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1084, 9041337, hE, hE)
	b = m.M
	a = m.StepsLeft
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	goto d
fF:
	aJ = 1
	goto af
fG:
	aJ = 0
	goto af
fI:
	aJ = 0
	goto af
fJ:
	aK = 1
	goto ag
fK:
	aK = 0
	goto ag
fM:
	aK = 0
	goto ag
fN:
	aL = 1
	goto ah
fO:
	aL = 0
	goto ah
fQ:
	aL = 0
	goto ah
fZ:
	aN = 1
	goto aj
f0:
	aN = 0
	goto aj
f2:
	aN = 0
	goto aj
f3:
	hr = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if hr == 0 {
		goto d
	}
	mV = *(*int32)(unsafe.Add(b, uint32(d)+32))
	du = *(*int32)(unsafe.Add(b, uint32(hr)+8))
	hs = 8704290
	if du == hs {
		goto f9
	}
	if du == 0 {
		goto ga
	}
	dv = du
	dw = hs
gb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ht = int32(*(*uint8)(unsafe.Add(b, uint32(dv))))
	mW = int32(*(*uint8)(unsafe.Add(b, uint32(dw))))
	if ht != mW {
		goto gc
	}
	hu = 1
	if ht != 0 {
		dv = dv + hu
		dw = dw + hu
		goto gb
	}
	aO = 1
al:
	if aO != 0 {
		goto gd
	}
	hv = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if hv == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(b, uint32(hv)+8))
	hw = 8704533
	if dx == hw {
		goto ge
	}
	if dx == 0 {
		goto gf
	}
	dy = dx
	dz = hw
gg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hx = int32(*(*uint8)(unsafe.Add(b, uint32(dy))))
	mY = int32(*(*uint8)(unsafe.Add(b, uint32(dz))))
	if hx != mY {
		goto gh
	}
	hy = 1
	if hx != 0 {
		dy = dy + hy
		dz = dz + hy
		goto gg
	}
	aP = 1
am:
	if aP == 0 {
		goto d
	}
	mZ = *(*int32)(unsafe.Add(b, uint32(d)+32))
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = mZ | 512
	goto at
f9:
	aO = 1
	goto al
ga:
	aO = 0
	goto al
gc:
	aO = 0
	goto al
gd:
	mX = *(*int32)(unsafe.Add(b, uint32(d)+32))
	*(*int32)(unsafe.Add(b, uint32(d)+32)) = mX | 256
	goto at
ge:
	aP = 1
	goto am
gf:
	aP = 0
	goto am
gh:
	aP = 0
	goto am
f4:
	aQ = 1
	goto ak
f5:
	aQ = 0
	goto ak
f7:
	aQ = 0
	goto ak
f8:
	hD = 0
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1066, 9041286, hD, hD)
	b = m.M
	a = m.StepsLeft
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	goto d
av:
	dE = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if dE == 0 {
		e = c
		goto b
	}
	m4 = *(*int32)(unsafe.Add(b, uint32(dE)+4))
	if m4 != 1 {
		e = c
		goto b
	}
	dF = *(*int32)(unsafe.Add(b, uint32(dE)+8))
	hG = 8670913
	if dF == hG {
		goto gi
	}
	if dF == 0 {
		goto gj
	}
	dG = dF
	dH = hG
gk:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hH = int32(*(*uint8)(unsafe.Add(b, uint32(dG))))
	m5 = int32(*(*uint8)(unsafe.Add(b, uint32(dH))))
	if hH != m5 {
		goto gl
	}
	hI = 1
	if hH != 0 {
		dG = dG + hI
		dH = dH + hI
		goto gk
	}
	aR = 1
an:
	if aR != 0 {
		goto k
	}
	m6 = *(*int32)(unsafe.Add(b, uint32(c)+20))
	dI = *(*int32)(unsafe.Add(b, uint32(m6)+8))
	hJ = 8616076
	if dI == hJ {
		goto gm
	}
	if dI == 0 {
		goto gn
	}
	dJ = dI
	dK = hJ
gp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hK = int32(*(*uint8)(unsafe.Add(b, uint32(dJ))))
	m7 = int32(*(*uint8)(unsafe.Add(b, uint32(dK))))
	if hK != m7 {
		goto gq
	}
	hL = 1
	if hK != 0 {
		dJ = dJ + hL
		dK = dK + hL
		goto gp
	}
	aS = 1
ao:
	if aS != 0 {
		goto gr
	}
	hM = c
gs:
	aX = hM
	goto ar
bh:
	dD = dD + 1
	goto bg
gi:
	aR = 1
	goto an
gj:
	aR = 0
	goto an
gl:
	aR = 0
	goto an
gm:
	aS = 1
	goto ao
gn:
	aS = 0
	goto ao
gq:
	aS = 0
	goto ao
gr:
	hM = 0
	goto gs
a6:
	aT = 1
	goto n
a7:
	aT = 0
	goto n
a9:
	aT = 0
	goto n
ba:
	ne = *(*int32)(unsafe.Add(b, uint32(y)+12))
	m.StepsLeft = a - 1
	hQ = Fn5517(m, c, ne)
	b = m.M
	a = m.StepsLeft
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	if hQ == 0 {
		goto gt
	}
	ni = *(*int32)(unsafe.Add(b, uint32(hQ)+8))
	m.StepsLeft = a - 1
	nj = Fn5526(m, c, 8491895, ni)
	b = m.M
	a = m.StepsLeft
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5510(m, c, dP)
	b = m.M
	a = m.StepsLeft
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
gu:
	nm = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[nm].(func(*base.Module, int32))(m, dP)
	b = m.M
	a = m.StepsLeft
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	no = *(*int32)(unsafe.Add(b, uint32(y)+12))
	np = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[np].(func(*base.Module, int32))(m, no)
	b = m.M
	a = m.StepsLeft
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto bb
gt:
	ng = *(*int32)(unsafe.Add(b, uint32(y)+12))
	m.StepsLeft = a - 1
	Fn5739(m, d, c, 1097, 9044536, ng, 0)
	b = m.M
	a = m.StepsLeft
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto gu
bc:
	aU = 1
	goto o
bd:
	aU = 0
	goto o
bf:
	aU = 0
	goto o
aX:
	aV = 1
	goto l
aY:
	aV = 0
	goto l
a0:
	aV = 0
	goto l
a1:
	w = hY
	hZ = c
gv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aW == 0 {
		goto aM
	}
	m.StepsLeft = a - 1
	ny = Fn5520(m, w, 8491895)
	b = m.M
	a = m.StepsLeft
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	if ny != 0 {
		goto aM
	}
	m.StepsLeft = a - 1
	nA = Fn5526(m, w, 8491895, aW)
	b = m.M
	a = m.StepsLeft
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
aM:
	h0 = *(*int32)(unsafe.Add(b, uint32(w)+24))
	m.StepsLeft = a - 1
	Fn5486(m, w)
	b = m.M
	a = m.StepsLeft
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	nD = Fn5479(m, hZ, w)
	b = m.M
	a = m.StepsLeft
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	if h0 != 0 {
		w = h0
		hZ = nD
		goto gv
	}
	goto a2
a3:
	nF = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[nF].(func(*base.Module, int32))(m, aW)
	b = m.M
	a = m.StepsLeft
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	goto a4
aV:
	nI = *(*int32)(unsafe.Add(b, _consts[15]))
	m.StepsLeft = a - 1
	m.T0[nI].(func(*base.Module, int32))(m, g)
	b = m.M
	a = m.StepsLeft
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	goto aW
aS:
	h6 = dZ
	goto aT
aU:
	m.StepsLeft = a - 1
	Fn5486(m, e)
	b = m.M
	a = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn5447(m, e)
	b = m.M
	a = m.StepsLeft
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	goto aq
	goto aq
}
func Fn10656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dA, l, dB, dC, dD, dE, dF, dG, dH, dI, i, f, dJ, dK, dL int32
	var d, bl, bm, dM, dN, C, X, g, D, K, dO, bn, dP, dQ, dR, dS int32
	var bo, dT, bp, dU, dV, dW, Y, bq, dX, dY, Z, L, dZ, d0, s, d1 int32
	var d2, t, c, ap, br, bs, bt, aq, d3, d4, d5, d6, ar, bu, d7, d8 int32
	var p, bv, d9, ea, eb, ec, ed, ee, ef, eg, as, u, bw, bx, aa, by int32
	var E, at, au, ab, bz, F, bA, bB, G, bC, bD, bE, bF, bG, av, bH int32
	var bI, bJ, bK, H, bL, bM, bN, bO, bP, aw, bQ, bR, bS, ax, eh, ei int32
	var ej, bT, ek, el, ay, bU, bV, bW, az, em, en, eo, ep, aA, aB, eq int32
	var n, er, aC, aD, v, bX, bY, aE, aF, aG, ac, bZ, aH, b0, b1, b2 int32
	var es, b3, b4, aI, b5, aJ, b6, b7, b8, b9, ad, aK, ca, N, cb, ae int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aL, aM int32
	var aN, aO, eH, eI, eJ, eK, aP, cc, cd, ce, I, eL, aQ, cf, cg, ch int32
	var aR, eM, eN, eO, eP, aS, ci, cj, ck, eQ, eR, eS, h, cl, aT, aU int32
	var cm, cn, aV, eT, eU, co, O, af, j, eV, eW, eX, aW, cp, cq, cr int32
	var aX, eY, eZ, e0, e1, aY, aZ, cs, ct, cu, e2, P, cv, cw, cx, cy int32
	var cz, ag, e3, e4, e5, e6, e7, e8, e9, e, a0, fa, Q, w, ah, cA int32
	var fb, fc, cB, cC, cD, o, J, cE, cF, cG, ai, fd, x, fe, cH, cI int32
	var ff, cJ, fg, cK, fh, fi, cL, fj, fk, cM, cN, cO, cP, cQ, aj, cR int32
	var a1, a2, cS, fl, fm, cT, ak, a3, cU, a4, al, fn, fo, fp, fq, a5 int32
	var a6, cV, cW, cX, a7, fr, cY, cZ, am, a8, a9, ba, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, R, fB, c0, fC, fD, fE, c1, fF, fG, fH, c2 int32
	var c3, bb, c4, fI, fJ, fK, fL, bc, bd, fM, fN, fO, fP, fQ, be, c5 int32
	var S, T, c6, c7, c8, bf, fR, fS, fT, fU, bg, c9, da, db, fV, fW int32
	var dc, dd, de, U, fX, q, fY, fZ, f0, f1, df, f2, y, r, z, A int32
	var f3, f4, V, an, B, ao, f5, bh, bi int32
	var dg, dh, f6, f7, di, f8, dj, f9, bj, dk, dl, ga, dm, dn, do, dp int64
	var dq, dr, gb, gc, ds, gd, dt, ge, bk, du, dv, gf, dw, dx, dy, W int64
	var dz int64
	k = 0
	dg = 0
	dA = m.G0
	l = dA - 32
	m.G0 = l
	if l1 == k {
		i = k
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if dB != 0 {
		goto s
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if dC != 0 {
		i = k
		goto g
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+144))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	m.StepsLeft = b - 1
	dH = Fn8539(m, dG, l, dF, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH <= 0 {
		bh = k
		bi = l
		goto j
	}
	i = l
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	dL = m.G0
	d = dL - 1232
	m.G0 = d
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bl
	if l1 == bl {
		goto t
	}
	m.StepsLeft = b - 1
	bm = Fn10651(m, l4, l5, l0+8, dJ, dK, d+16, d+12)
	a = m.M
	b = m.StepsLeft
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if bm == 0 {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = bm
	X = dN
v:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+144))
	K = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if l1 == 0 {
		goto k
	}
	if uint32(l3) < uint32(K) {
		goto w
	}
	dR = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if dR == 0 {
		goto x
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+148))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+152))
	m.StepsLeft = b - 1
	dX = Fn6709(m, d+1132, l1, K)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX == 0 {
		y = 0
		r = d
		z = l
		A = i
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if Z < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = Z
	L = d + 1168
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = L
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+144))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	s = d + 1040
	d1 = *(*int32)(unsafe.Add(a, uint32(Y)+36))
	m.StepsLeft = b - 1
	m.T0[d1].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	t = 1
	c = d + 1132
	ap = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if br == ap {
		goto z
	}
	aq = br
A:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if d3&1 != 0 {
		goto B
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = aq + d6
l:
	bu = ar
C:
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+144))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	p = g + d0<<1
	if i != 0 {
		goto D
	}
	bv = p
E:
	d9 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	m.StepsLeft = b - 1
	ea = m.T0[d9].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, g+d8, bv, C, X, c)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		q = t
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+144))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(bq)))
	m.StepsLeft = b - 1
	ef = m.T0[ee].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, f, bu, p, g+ed*3, C, X, L, 49)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef == 0 {
		q = t
		goto b
	}
	as = int32(uint32(dV*dW+7) >> 3)
	if uint32(Z) < uint32(as) {
		q = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = Z - as
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = as + L
	u = d + 1160
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(D)+24))
	by = bx - aa + 7
	E = int32(uint32(by) >> 3)
	if uint32(bw) < uint32(E) {
		ax = k
		goto m
	}
	at = bw - E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = at
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	ab = au + E
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	bz = aa + 7
	F = int32(uint32(bz) >> 3)
	if uint32(at) < uint32(F) {
		ax = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = at - F
	*(*int32)(unsafe.Add(a, uint32(u))) = F + ab
	if E != 0 {
		goto F
	}
	do = 0
G:
	*(*int64)(unsafe.Add(a, uint32(d+1080))) = do
	if F != 0 {
		goto H
	}
	bS = 0
I:
	*(*int32)(unsafe.Add(a, uint32(d+1076))) = bS
	ax = 1
m:
	if ax == 0 {
		q = t
		goto b
	}
	dy = *(*int64)(unsafe.Add(a, uint32(d)+1080))
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	m.T0[eh].(func(*base.Module, int32, int64))(m, s, dy)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	m.StepsLeft = b - 1
	m.T0[ei].(func(*base.Module, int32, int32))(m, s, 3)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+1076))
	ek = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	m.StepsLeft = b - 1
	m.T0[ek].(func(*base.Module, int32, int32))(m, s, bT)
	a = m.M
	b = m.StepsLeft
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	ay = 0
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bU == ay {
		goto J
	}
	az = bU
K:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if em&1 != 0 {
		goto L
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = az + ep
n:
	aB = aA
M:
	eq = m.G0
	n = eq - 208
	m.G0 = n
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(er)+144))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	if aD == 0 {
		I = 1
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	bX = -1
	bY = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = L
	aF = 0
	aG = n + 32
	ac = k
	bZ = k
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ac) < uint32(v) {
		goto O
	}
	b5 = aE
	aJ = aF
	b6 = ac
P:
	b7 = b6 - v
	*(*int32)(unsafe.Add(a, uint32(aG))) = int32(uint32(aJ)>>(uint(b7)%32)) & int32(int64(bX<<(uint(v)%32))^int64(bX))
	b8 = bZ + 1
	if b8 != aD {
		aE = b5
		aF = aJ
		aG = aG + 4
		ac = b7
		bZ = b8
		goto N
	}
	b9 = 0
	ad = b9
	aK = b9
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n+32+aK<<2)))
	N = n + 176
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(cb)+148))
	et = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	m.StepsLeft = b - 1
	m.T0[et].(func(*base.Module, int32, int32))(m, N, s)
	a = m.M
	b = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	m.StepsLeft = b - 1
	m.T0[ev].(func(*base.Module, int32, int32))(m, N, 6)
	a = m.M
	b = m.StepsLeft
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	m.StepsLeft = b - 1
	m.T0[ex].(func(*base.Module, int32, int32))(m, N, s)
	a = m.M
	b = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	m.StepsLeft = b - 1
	m.T0[ez].(func(*base.Module, int32, int32))(m, N, ad+ca)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(cb)+152))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	m.StepsLeft = b - 1
	eD = m.T0[eC].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, p, g, N, n, 32)
	a = m.M
	b = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	eF = Fn6716(m, c, n, bY)
	a = m.M
	b = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF == 0 {
		goto S
	}
	if v != 0 {
		goto T
	}
U:
	cd = 1
	ce = aK + cd
	if ce != aD {
		ad = int32(int64(ad) + int64(int32(1)<<(uint(v)%32)))
		aK = ce
		goto Q
	}
	I = cd
c:
	m.StepsLeft = b - 1
	Fn6424(m, n, 32)
	a = m.M
	b = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	m.G0 = n + 208
	if I == 0 {
		q = t
		goto b
	}
	aQ = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cf == aQ {
		goto V
	}
	aR = cf
W:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if eM&1 != 0 {
		goto X
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aS = aR + eP
o:
	ci = aS
Y:
	cj = ci - aB
	if cj < 0 {
		q = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1164)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+1160)) = aB
	ck = d + 1088
	m.StepsLeft = b - 1
	eQ = Fn10650(m, f, u, L, p, s, ck)
	a = m.M
	b = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if eQ == 0 {
		q = t
		goto b
	}
	eS = m.G0
	h = eS - 80
	m.G0 = h
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(cl)+144))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(cl)+148))
	eT = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	m.StepsLeft = b - 1
	m.T0[eT].(func(*base.Module, int32))(m, h+48)
	a = m.M
	b = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if cn != 0 {
		goto Z
	}
aa:
	if aU == 0 {
		goto ab
	}
	co = -1
	O = bT
	af = k
	W = dy
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = h + 48
	eV = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.StepsLeft = b - 1
	m.T0[eV].(func(*base.Module, int32, int32))(m, j, af)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32, int64))(m, j, W)
	a = m.M
	b = m.StepsLeft
	aW = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cp == aW {
		goto ad
	}
	aX = cp
ae:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if eY&1 != 0 {
		goto af
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = aX + e1
p:
	aZ = aY
ag:
	cs = 16
	ct = h + cs
	cu = 0
	e2 = m.G0
	P = e2 - 48
	m.G0 = P
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+144))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cz = P + cs
	ag = *(*int32)(unsafe.Add(a, uint32(cv)+148))
	e3 = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	m.StepsLeft = b - 1
	m.T0[e3].(func(*base.Module, int32, int32))(m, cz, j)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.StepsLeft = b - 1
	m.T0[e5].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	m.StepsLeft = b - 1
	m.T0[e7].(func(*base.Module, int32, int32))(m, j, O)
	a = m.M
	b = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	e9 = m.G0
	e = e9 - 144
	m.G0 = e
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+144))
	Q = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	w = Q << 1
	ah = *(*int32)(unsafe.Add(a, uint32(a0)+148))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	fb = *(*int32)(unsafe.Add(a, uint32(a0)+152))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	cB = 0
	if Q == cB {
		am = cB
		goto h
	}
	cC = Q & 3
	cD = e - -64
	if 4 <= uint32(Q) {
		goto ah
	}
	cP = cD
	cQ = ct
ai:
	aj = cP
	cR = cC
	a1 = cQ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	fl = cS & 15
	*(*uint8)(unsafe.Add(a, uint32(aj+a2))) = uint8(fl)
	fm = int32(uint32(cS) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(fm)
	cT = cR - a2
	if cT != 0 {
		aj = aj + 2
		cR = cT
		a1 = a1 + a2
		goto aj
	}
ak:
	ak = 0
	if w == ak {
		am = ak
		goto h
	}
	a3 = 0
	if 4 <= uint32(w) {
		goto al
	}
	cV = ak
	cW = a3
am:
	cX = cV
	a7 = a3
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(e - -64 + cW + a7))))
	cY = cX + fr
	cZ = a7 + 1
	if cZ != 2 {
		cX = cY
		a7 = cZ
		goto an
	}
	am = cY
h:
	a8 = e - -64 + w
	a9 = 15
	ba = w*a9 - am
	fs = ba & a9
	*(*uint8)(unsafe.Add(a, uint32(a8)+2)) = uint8(fs)
	ft = int32(uint32(ba&240) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(a8)+1)) = uint8(ft)
	fu = int32(uint32(ba)>>8) & a9
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(ah)+40))
	m.StepsLeft = b - 1
	m.T0[fv].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32, int32))(m, e, 5)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	m.StepsLeft = b - 1
	m.T0[fz].(func(*base.Module, int32, int32))(m, e, j)
	a = m.M
	b = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	R = cu
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32, int32))(m, e, R)
	a = m.M
	b = m.StepsLeft
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	c0 = 32
	m.StepsLeft = b - 1
	fC = m.T0[fc].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, p, g, e, e+c0, c0)
	a = m.M
	b = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	m.T0[cA].(func(*base.Module, int32, int32))(m, j, R)
	a = m.M
	b = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	c1 = 0
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(e - -64 + R))))
	m.StepsLeft = b - 1
	fG = Fn10227(m, f, e+32, c1, fF, p, j, c)
	a = m.M
	b = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		bb = c1
		goto q
	}
	c2 = 1
	c3 = R + c2
	if w+3 != c3 {
		R = c3
		goto ao
	}
	bb = c2
q:
	c4 = 32
	m.StepsLeft = b - 1
	Fn6424(m, e+c4, c4)
	a = m.M
	b = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6424(m, e - -64, 67)
	a = m.M
	b = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.G0 = e + 144
	if bb == 0 {
		S = cu
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ag)+40))
	m.StepsLeft = b - 1
	m.T0[fK].(func(*base.Module, int32, int32))(m, j, cz)
	a = m.M
	b = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if cx == 0 {
		goto aq
	}
	bc = O
	bd = 0
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	fM = Fn6704(m, c, cy, P+12)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if fM == 0 {
		goto as
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m.StepsLeft = b - 1
	fP = Fn10228(m, f, g, bc^1, bd, p, j, fO, cy)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == 0 {
		goto at
	}
	be = 1
	c5 = bd + be
	if cx != c5 {
		bc = int32(uint32(bc) >> (uint(be) % 32))
		bd = c5
		goto ar
	}
	S = be
e:
	m.G0 = P + 48
	if S == 0 {
		goto au
	}
	if uint32(af) < uint32(aU-1) {
		goto av
	}
	dc = O
	dz = W
aw:
	dd = 1
	de = af + dd
	if aU != de {
		O = dc
		af = de
		W = dz
		goto ac
	}
	U = dd
f:
	m.StepsLeft = b - 1
	Fn6424(m, h+16, 32)
	a = m.M
	b = m.StepsLeft
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	m.G0 = h + 80
	q = base.B2i32(U == 0)
b:
	m.StepsLeft = b - 1
	fY = Fn6713(m, d+1132)
	a = m.M
	b = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6424(m, d+1168, 49)
	a = m.M
	b = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn6424(m, d+1088, 32)
	a = m.M
	b = m.StepsLeft
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if q != 0 {
		goto ax
	}
	df = fY
ay:
	if df != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn6424(m, l1, K)
	a = m.M
	b = m.StepsLeft
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	y = 0
	r = d
	z = l
	A = i
d:
	if l4 == C {
		V = y
		an = r
		B = z
		ao = A
		goto i
	}
	if r+16 != C {
		goto az
	}
	m.StepsLeft = b - 1
	Fn6424(m, r+16, 1024)
	a = m.M
	b = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	V = y
	an = r
	B = z
	ao = A
i:
	m.G0 = an + 1232
	if B != ao {
		bh = V
		bi = B
		goto j
	}
	m.StepsLeft = b - 1
	Fn6424(m, B, 32)
	a = m.M
	b = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	bh = V
	bi = B
j:
	m.G0 = bi + 32
	m.StepsLeft = b
	return bh
s:
	i = l0 + 268
	goto g
a:
	m.StepsLeft = b
	return 0
t:
	C = d + 16
	X = k
	goto v
u:
	V = 0
	an = d
	B = l
	ao = i
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = K
	y = 1
	r = d
	z = l
	A = i
	goto d
w:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bn = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, bn, 8625671)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(d))) = l3
	m.StepsLeft = b - 1
	Fn11757(m, 57, 179, 8418280, d)
	a = m.M
	b = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	y = bn
	r = d
	z = l
	A = i
	goto d
x:
	m.StepsLeft = b - 1
	Fn11755(m)
	a = m.M
	b = m.StepsLeft
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bo = 0
	m.StepsLeft = b - 1
	Fn11756(m, 9076941, bo, 8625671)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bp = 0
	m.StepsLeft = b - 1
	Fn11757(m, 57, 128, bp, bp)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	y = bo
	r = d
	z = l
	A = i
	goto d
y:
	q = 1
	goto b
z:
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if bs == 0 {
		ar = ap
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		ar = ap
		goto l
	}
	aq = bt
	goto A
B:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = aq + d4 - d5
	goto C
D:
	bv = i
	goto E
F:
	bA = E & 3
	if 32 <= uint32(by) {
		goto aA
	}
	bF = au
	dk = dg
aB:
	bG = bA
	av = bF
	dl = dk
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(av))))
	dm = ga | dl<<8
	bH = 1
	bI = bG - bH
	if bI != 0 {
		bG = bI
		av = av + bH
		dl = dm
		goto aC
	}
	dn = dm
aD:
	do = dn & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(aa-bx - -64))%64))
	goto G
aA:
	bB = E & 536870908
	G = au
	dh = dg
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	f7 = int64(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	di = 16
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(G))))
	dj = 8
	f9 = int64(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	bj = f6 | ((f7|(dh<<(uint(di)%64)|f8<<(uint(dj)%64)))<<(uint(di)%64) | f9<<(uint(dj)%64))
	bC = 4
	bD = G + bC
	bE = bB - bC
	if bE != 0 {
		bB = bE
		G = bD
		dh = bj
		goto aE
	}
	if bA == 0 {
		dn = bj
		goto aD
	}
	bF = bD
	dk = bj
	goto aB
H:
	dp = -1
	bJ = F & 3
	dq = 0
	if 32 <= uint32(bz) {
		goto aF
	}
	bO = ab
	du = dq
aG:
	bP = bJ
	aw = bO
	dv = du
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dw = gf | dv<<8
	bQ = 1
	bR = bP - bQ
	if bR != 0 {
		bP = bR
		aw = aw + bQ
		dv = dw
		goto aH
	}
	dx = dw
aI:
	bS = base.I32_wrap_i64(dx & (dp<<(uint(base.I64_extend_i32_u(aa))%64) ^ dp))
	goto I
aF:
	bK = F & 536870908
	H = ab
	dr = dq
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	ds = 16
	gd = int64(*(*uint8)(unsafe.Add(a, uint32(H))))
	dt = 8
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	bk = gb | ((gc|(dr<<(uint(ds)%64)|gd<<(uint(dt)%64)))<<(uint(ds)%64) | ge<<(uint(dt)%64))
	bL = 4
	bM = H + bL
	bN = bK - bL
	if bN != 0 {
		bK = bN
		H = bM
		dr = bk
		goto aJ
	}
	if bJ == 0 {
		dx = bk
		goto aI
	}
	bO = bM
	du = bk
	goto aG
J:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	if bV == 0 {
		aA = ay
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		aA = ay
		goto n
	}
	az = bW
	goto K
L:
	en = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = az + en - eo
	goto M
O:
	aH = aE
	b0 = aF
	b1 = ac
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = aH + 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	b3 = 8
	b4 = es | b0<<(uint(b3)%32)
	aI = b1 + b3
	if uint32(aI) < uint32(v) {
		aH = b2
		b0 = b4
		b1 = aI
		goto aK
	}
	b5 = b2
	aJ = b4
	b6 = aI
	goto P
R:
	I = 0
	goto c
S:
	I = 0
	goto c
T:
	aL = 0
	aM = aL
	aN = ad
	aO = ca
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	eH = Fn10649(m, f, g, p, s, aO^1+aN, aM, n)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH == 0 {
		I = aL
		goto c
	}
	m.StepsLeft = b - 1
	eJ = Fn6716(m, c, n, bY)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ == 0 {
		I = aL
		goto c
	}
	aP = 1
	cc = aM + aP
	if v != cc {
		aM = cc
		aN = int32(uint32(aN) >> (uint(aP) % 32))
		aO = int32(uint32(aO) >> (uint(aP) % 32))
		goto aL
	}
	goto U
V:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if cg == 0 {
		aS = aQ
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch == 0 {
		aS = aQ
		goto o
	}
	aR = ch
	goto W
X:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ci = aR + eN - eO
	goto Y
Z:
	base.MemoryCopy(m, h+16, ck, cn)
	goto aa
ab:
	U = 1
	goto f
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cq == 0 {
		aY = aW
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		aY = aW
		goto p
	}
	aX = cr
	goto ae
af:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = aX + eZ - e0
	goto ag
ah:
	o = cD
	J = ct
	cE = Q & -4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ai = 15
	fd = cG & ai
	*(*uint8)(unsafe.Add(a, uint32(o+cF))) = uint8(fd)
	x = 4
	fe = int32(uint32(cG) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(fe)
	cH = 3
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(J+cF))))
	ff = cI & ai
	*(*uint8)(unsafe.Add(a, uint32(o+cH))) = uint8(ff)
	cJ = 2
	fg = int32(uint32(cI) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+cJ))) = uint8(fg)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(J+cJ))))
	fh = cK & ai
	*(*uint8)(unsafe.Add(a, uint32(o+5))) = uint8(fh)
	fi = int32(uint32(cK) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+x))) = uint8(fi)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(J+cH))))
	fj = cL & ai
	*(*uint8)(unsafe.Add(a, uint32(o+7))) = uint8(fj)
	fk = int32(uint32(cL) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o+6))) = uint8(fk)
	cM = J + x
	cN = o + 8
	cO = cE - x
	if cO != 0 {
		o = cN
		J = cM
		cE = cO
		goto aM
	}
	if cC == 0 {
		goto ak
	}
	cP = cN
	cQ = cM
	goto ai
al:
	cU = ak
	a4 = a3
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = e - -64 + a4
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(al+2))))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(al+3))))
	a5 = cU + fn + fo + fp + fq
	a6 = a4 + 4
	if w&-4 != a6 {
		cU = a5
		a4 = a6
		goto aN
	}
	if w&2 == 0 {
		am = a5
		goto h
	}
	cV = a5
	cW = a6
	goto am
ap:
	bb = 0
	goto q
aq:
	S = 1
	goto e
as:
	S = 0
	goto e
at:
	S = 0
	goto e
au:
	U = 0
	goto f
av:
	T = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if c6 == T {
		goto aO
	}
	bf = c6
aP:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if fR&1 != 0 {
		goto aQ
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = bf + fU
r:
	c9 = bg
aR:
	da = c9 - aZ
	if da < 0 {
		U = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = da
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aZ
	db = h + 16
	m.StepsLeft = b - 1
	fV = Fn10229(m, f, O, h+8, db, p, h+48, db)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	if fV == 0 {
		U = T
		goto f
	}
	dc = base.I32_wrap_i64(W) & int32(int64(co<<(uint(cm)%32))^int64(co))
	dz = int64(uint64(W) >> (uint(base.I64_extend_i32_u(cm)) % 64))
	goto aw
aO:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c7 == 0 {
		bg = T
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		bg = T
		goto r
	}
	bf = c8
	goto aP
aQ:
	fS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = bf + fS - fT
	goto aR
ax:
	df = 0
	goto ay
az:
	m.StepsLeft = b - 1
	Fn11765(m, C, X, 9076941, 0)
	a = m.M
	b = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	V = y
	an = r
	B = z
	ao = A
	goto i
}
func Fn12071(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, dr, d, ds, dt, du, bf, dv, dw, Y, dx, dy, aE, aZ, dz, T int32
	var dA, dB, bg, dC, b5, dD, dE, dF, aF, dG, bh, dH, b6, dI, dJ, dK int32
	var aG, dL, bi, dM, b7, dN, dO, dP, aH, dQ, bj, dR, b8, dS, dT, dU int32
	var aI, dV, bk, dW, b9, dX, dY, dZ, aJ, d0, bl, d1, ca, d2, d3, d4 int32
	var aK, d5, bm, d6, cb, d7, d8, d9, aL, ea, bn, eb, cc, ec, ed, ee int32
	var aM, as, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, bo, ev, ew, ex, ey, ez, bp, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, cd, eM, eN, eO, ak, eP, bq, eQ, I, ce, af int32
	var eR, ag, eS, eT, br, eU, cf, eV, eW, eX, aN, eY, bs, eZ, cg, e0 int32
	var e1, e2, aO, e3, bt, e4, ch, e5, e6, e7, aP, e8, bu, e9, ci, fa int32
	var fb, fc, at, bv, fd, bw, fe, cj, ff, fg, fh, au, av, fi, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, al, fs, ft, fu, fv, fw, ck, fx, fy int32
	var fz, fA, fB, a0, fC, fD, fE, fF, fG, aw, ax, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, cl, fS, fT, fU, fV, am, fW, bx, fX, J int32
	var cm, ac, fY, ah, fZ, f0, by, f1, cn, f2, f3, f4, ay, f5, bz, f6 int32
	var co, f7, f8, f9, aQ, ga, bA, gb, cp, gc, gd, ge, az, gf, bB, gg int32
	var cq, gh, gi, gj, ad, bC, gk, bD, gl, cr, gm, gn, gp, an, aR, gq int32
	var gr, gs, gt, gu, gv, gw, gx, aA, gy, ai, gz, gA, bE, gB, gC, gD int32
	var gE, gF, cs, gG, gH, gI, gJ, ct, gK, gL, gM, bF, cu, cv, a1, gN int32
	var gO, aS, cw, ao, gP, gQ, gR, gS, gT, cx, gU, gV, gW, gX, cy, gY int32
	var a2, gZ, g0, g1, g2, g3, cz, ap, aq, ar, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, he, cA, hf, hg, hh, hi, x, hj, bG, hk, e, a3 int32
	var f, hl, Z, hm, y, hn, a4, ho, aT, hp, cB, hq, bH, hr, hs, cC int32
	var ht, hu, bI, hv, cD, hw, hx, hy, cE, hz, bJ, hA, cF, hB, hC, hD int32
	var K, hE, bK, hF, cG, hG, hH, hI, L, hJ, bL, hK, cH, hL, hM, hN int32
	var N, hO, bM, hP, cI, hQ, hR, hS, O, bN, cJ, cK, hT, cL, hU, hV int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, z, h5, U, h6, h7, a5, h8 int32
	var cM, cN, h9, ia, cO, ib, ic, id, cP, ie, bO, ig, cQ, ih, ii, ij int32
	var ae, ik, bP, il, cR, im, aj, in, a6, cS, io, bQ, ip, iq, cT, ir int32
	var is, it, iu, aB, aC, iv, a7, iw, cU, cV, ix, iy, cW, iz, iA, iB int32
	var a8, iC, bR, iD, cX, iE, a9, iF, iG, iH, aD, iI, iJ, iK, iL, A int32
	var g, cY, B, C, D, E, F, G, H, cZ, iM, bS, iN, c0, iO, iP int32
	var iQ, V, iR, bT, iS, c1, iT, iU, iV, P, iW, bU, iX, c2, iY, iZ int32
	var i0, Q, aU, i1, c3, aV, i2, i3, i4, i5, c4, c5, ba, i6, i7, i8 int32
	var c6, aW, bV, c7, i9, ja, jb, jc, aa, R, W, X, ab, jd, bW, je int32
	var jf, jg, jh, ji, jj, c8, jk, S, aX, jl, jm, c9, jn, da, jo, jp int32
	var jq, db, jr, js, dc, dd, jt, ju, jv, jw, de, jx, df, bb, jy, jz int32
	var dg, jA, jB, jC, jD, jE, jF, jG, jH, jI, bX, bY, bc, bd, be, dh int32
	var di, dj, dk, dl, bZ, dm, dn, do, dp, aY, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, v, w, jJ, jK, jL, jM, jN, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, dq, j7, j8, j9, ka, b0, kb, kc, kd, ke, b1, kf, kg, kh, ki int32
	var b2, kj, kk, kl, km, b3, kn, ko, b4, kp, kq, kr, ks, kt, ku, kv int32
	var kw int32
	var kx, ky int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ef, eh, ej, el, en, ep, er, et, ey, fi, fk, fm, fo, fq, fF, gq
	_, _, _, _, _, _ = gs, gu, gw, gN, g2, jH
	c = 0
	dr = m.G0
	d = dr - 80
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+16)) = c
	ds = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(d))) = d + 16
	m.StepsLeft = a - 1
	dt = Fn730(m, ds, 9027311, d)
	b = m.M
	a = m.StepsLeft
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	bf = *(*int32)(unsafe.Add(b, uint32(d)+16))
	if bf == 0 {
		goto g
	}
	dv = int32(*(*uint8)(unsafe.Add(b, uint32(bf)+8)))
	if dv != 7 {
		goto g
	}
	dw = *(*int32)(unsafe.Add(b, uint32(bf)))
	m.StepsLeft = a - 1
	Y = Fn4556(m, dw, 8815916, 3)
	b = m.M
	a = m.StepsLeft
	if Y == 0 {
		goto u
	}
	dx = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+8)))
	if dx != 7 {
		goto u
	}
	dy = m.G0
	aE = dy - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(b, uint32(aE)+12)) = 0
	m.StepsLeft = a - 1
	aZ = Fn11985(m, 8905063)
	b = m.M
	a = m.StepsLeft
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	T = Fn7071(m)
	b = m.M
	a = m.StepsLeft
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bg = Fn4556(m, dB, 8608401, 1)
	b = m.M
	a = m.StepsLeft
	if bg == 0 {
		aF = c
		goto v
	}
	dC = int32(*(*uint8)(unsafe.Add(b, uint32(bg)+8)))
	if dC != 6 {
		aF = c
		goto v
	}
	b5 = *(*int32)(unsafe.Add(b, uint32(bg)))
	dD = *(*int32)(unsafe.Add(b, uint32(b5)+12))
	m.StepsLeft = a - 1
	dE = Fn6523(m, b5+16, dD, 0)
	b = m.M
	a = m.StepsLeft
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aF = dE
v:
	dG = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bh = Fn4556(m, dG, 8741032, 1)
	b = m.M
	a = m.StepsLeft
	if bh == 0 {
		aG = c
		goto w
	}
	dH = int32(*(*uint8)(unsafe.Add(b, uint32(bh)+8)))
	if dH != 6 {
		aG = c
		goto w
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(bh)))
	dI = *(*int32)(unsafe.Add(b, uint32(b6)+12))
	m.StepsLeft = a - 1
	dJ = Fn6523(m, b6+16, dI, 0)
	b = m.M
	a = m.StepsLeft
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	aG = dJ
w:
	dL = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bi = Fn4556(m, dL, 8801584, 1)
	b = m.M
	a = m.StepsLeft
	if bi == 0 {
		aH = c
		goto x
	}
	dM = int32(*(*uint8)(unsafe.Add(b, uint32(bi)+8)))
	if dM != 6 {
		aH = c
		goto x
	}
	b7 = *(*int32)(unsafe.Add(b, uint32(bi)))
	dN = *(*int32)(unsafe.Add(b, uint32(b7)+12))
	m.StepsLeft = a - 1
	dO = Fn6523(m, b7+16, dN, 0)
	b = m.M
	a = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	aH = dO
x:
	dQ = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bj = Fn4556(m, dQ, 8564689, 1)
	b = m.M
	a = m.StepsLeft
	if bj == 0 {
		aI = c
		goto y
	}
	dR = int32(*(*uint8)(unsafe.Add(b, uint32(bj)+8)))
	if dR != 6 {
		aI = c
		goto y
	}
	b8 = *(*int32)(unsafe.Add(b, uint32(bj)))
	dS = *(*int32)(unsafe.Add(b, uint32(b8)+12))
	m.StepsLeft = a - 1
	dT = Fn6523(m, b8+16, dS, 0)
	b = m.M
	a = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	aI = dT
y:
	dV = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bk = Fn4556(m, dV, 8559473, 1)
	b = m.M
	a = m.StepsLeft
	if bk == 0 {
		aJ = c
		goto z
	}
	dW = int32(*(*uint8)(unsafe.Add(b, uint32(bk)+8)))
	if dW != 6 {
		aJ = c
		goto z
	}
	b9 = *(*int32)(unsafe.Add(b, uint32(bk)))
	dX = *(*int32)(unsafe.Add(b, uint32(b9)+12))
	m.StepsLeft = a - 1
	dY = Fn6523(m, b9+16, dX, 0)
	b = m.M
	a = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aJ = dY
z:
	d0 = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bl = Fn4556(m, d0, 8963915, 4)
	b = m.M
	a = m.StepsLeft
	if bl == 0 {
		aK = c
		goto A
	}
	d1 = int32(*(*uint8)(unsafe.Add(b, uint32(bl)+8)))
	if d1 != 6 {
		aK = c
		goto A
	}
	ca = *(*int32)(unsafe.Add(b, uint32(bl)))
	d2 = *(*int32)(unsafe.Add(b, uint32(ca)+12))
	m.StepsLeft = a - 1
	d3 = Fn6523(m, ca+16, d2, 0)
	b = m.M
	a = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aK = d3
A:
	d5 = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bm = Fn4556(m, d5, 8963905, 4)
	b = m.M
	a = m.StepsLeft
	if bm == 0 {
		aL = c
		goto B
	}
	d6 = int32(*(*uint8)(unsafe.Add(b, uint32(bm)+8)))
	if d6 != 6 {
		aL = c
		goto B
	}
	cb = *(*int32)(unsafe.Add(b, uint32(bm)))
	d7 = *(*int32)(unsafe.Add(b, uint32(cb)+12))
	m.StepsLeft = a - 1
	d8 = Fn6523(m, cb+16, d7, 0)
	b = m.M
	a = m.StepsLeft
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	aL = d8
B:
	ea = *(*int32)(unsafe.Add(b, uint32(Y)))
	m.StepsLeft = a - 1
	bn = Fn4556(m, ea, 8561375, 4)
	b = m.M
	a = m.StepsLeft
	if bn == 0 {
		aM = c
		goto C
	}
	eb = int32(*(*uint8)(unsafe.Add(b, uint32(bn)+8)))
	if eb != 6 {
		aM = c
		goto C
	}
	cc = *(*int32)(unsafe.Add(b, uint32(bn)))
	ec = *(*int32)(unsafe.Add(b, uint32(cc)+12))
	m.StepsLeft = a - 1
	ed = Fn6523(m, cc+16, ec, 0)
	b = m.M
	a = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aM = ed
C:
	as = 0
	if base.B2i32(aZ == as)|base.B2i32(T == as)|(base.B2i32(aF == as)|base.B2i32(aH == as)) != 0 {
		bp = as
		goto D
	}
	m.StepsLeft = a - 1
	ef = Fn7076(m, T, 8608401, aF)
	b = m.M
	a = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	eh = Fn7076(m, T, 8801584, aH)
	b = m.M
	a = m.StepsLeft
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if aG != 0 {
		goto an
	}
ao:
	if aI != 0 {
		goto ap
	}
aq:
	if aJ != 0 {
		goto ar
	}
as:
	if aK != 0 {
		goto at
	}
au:
	if aL != 0 {
		goto av
	}
aw:
	if aM != 0 {
		goto ax
	}
ay:
	m.StepsLeft = a - 1
	bo = Fn7081(m, T)
	b = m.M
	a = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if bo == 0 {
		bp = as
		goto D
	}
	m.StepsLeft = a - 1
	ew = Fn6912(m, aZ)
	b = m.M
	a = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if 0 < ew {
		goto az
	}
aA:
	bp = bo
D:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8427(m, aZ)
	b = m.M
	a = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6902(m, bp)
	b = m.M
	a = m.StepsLeft
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7072(m, T)
	b = m.M
	a = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aF)
	b = m.M
	a = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aG)
	b = m.M
	a = m.StepsLeft
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aH)
	b = m.M
	a = m.StepsLeft
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aI)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aJ)
	b = m.M
	a = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aK)
	b = m.M
	a = m.StepsLeft
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aL)
	b = m.M
	a = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aM)
	b = m.M
	a = m.StepsLeft
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(b, uint32(aE)+12))
	m.G0 = aE + 16
	if cd == 0 {
		goto aB
	}
	m.StepsLeft = a - 1
	Fn12019(m, l1, cd, 1)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
c:
	m.G0 = d + 80
	m.StepsLeft = a
	return
a:
	m.StepsLeft = a
	return
g:
	b4 = d + 20
	base.MemoryFill(m, b4, int32(0), int32(60))
	kp = *(*int32)(unsafe.Add(b, uint32(d)+16))
	m.StepsLeft = a - 1
	kq = Fn11825(m, b4, kp)
	b = m.M
	a = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if kq != 0 {
		goto E
	}
	m.StepsLeft = a - 1
	ks = Fn11843(m, b4)
	b = m.M
	a = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if ks == 0 {
		goto E
	}
	ku = *(*int32)(unsafe.Add(b, uint32(d)+72))
	m.StepsLeft = a - 1
	Fn12019(m, l1, ku, 1)
	b = m.M
	a = m.StepsLeft
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(d)+72)) = 0
E:
	m.StepsLeft = a - 1
	Fn11827(m, d+20)
	b = m.M
	a = m.StepsLeft
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	goto c
u:
	eN = *(*int32)(unsafe.Add(b, uint32(d)+16))
	eO = *(*int32)(unsafe.Add(b, uint32(eN)))
	m.StepsLeft = a - 1
	ak = Fn4556(m, eO, 8816455, 3)
	b = m.M
	a = m.StepsLeft
	if ak == 0 {
		goto F
	}
	eP = int32(*(*uint8)(unsafe.Add(b, uint32(ak)+8)))
	if eP != 7 {
		goto F
	}
	bq = d + 20
	eQ = m.G0
	I = eQ - 16
	m.G0 = I
	ce = 0
	*(*int32)(unsafe.Add(b, uint32(I)+12)) = ce
	*(*int32)(unsafe.Add(b, uint32(I)+8)) = ce
	m.StepsLeft = a - 1
	af = Fn11985(m, 8905111)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ag = Fn7071(m)
	b = m.M
	a = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	br = Fn4556(m, eT, 8564689, 1)
	b = m.M
	a = m.StepsLeft
	if br == 0 {
		aN = c
		goto G
	}
	eU = int32(*(*uint8)(unsafe.Add(b, uint32(br)+8)))
	if eU != 6 {
		aN = c
		goto G
	}
	cf = *(*int32)(unsafe.Add(b, uint32(br)))
	eV = *(*int32)(unsafe.Add(b, uint32(cf)+12))
	m.StepsLeft = a - 1
	eW = Fn6523(m, cf+16, eV, 0)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aN = eW
G:
	eY = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bs = Fn4556(m, eY, 8559473, 1)
	b = m.M
	a = m.StepsLeft
	if bs == 0 {
		aO = c
		goto H
	}
	eZ = int32(*(*uint8)(unsafe.Add(b, uint32(bs)+8)))
	if eZ != 6 {
		aO = c
		goto H
	}
	cg = *(*int32)(unsafe.Add(b, uint32(bs)))
	e0 = *(*int32)(unsafe.Add(b, uint32(cg)+12))
	m.StepsLeft = a - 1
	e1 = Fn6523(m, cg+16, e0, 0)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	aO = e1
H:
	e3 = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bt = Fn4556(m, e3, 8658991, 1)
	b = m.M
	a = m.StepsLeft
	if bt == 0 {
		aP = c
		goto I
	}
	e4 = int32(*(*uint8)(unsafe.Add(b, uint32(bt)+8)))
	if e4 != 6 {
		aP = c
		goto I
	}
	ch = *(*int32)(unsafe.Add(b, uint32(bt)))
	e5 = *(*int32)(unsafe.Add(b, uint32(ch)+12))
	m.StepsLeft = a - 1
	e6 = Fn6523(m, ch+16, e5, 0)
	b = m.M
	a = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aP = e6
I:
	e8 = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bu = Fn4556(m, e8, 8402944, 8)
	b = m.M
	a = m.StepsLeft
	if bu == 0 {
		at = c
		goto J
	}
	e9 = int32(*(*uint8)(unsafe.Add(b, uint32(bu)+8)))
	if e9 != 6 {
		at = c
		goto J
	}
	ci = *(*int32)(unsafe.Add(b, uint32(bu)))
	fa = *(*int32)(unsafe.Add(b, uint32(ci)+12))
	m.StepsLeft = a - 1
	fb = Fn6523(m, ci+16, fa, 0)
	b = m.M
	a = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	at = fb
J:
	bv = 0
	fd = *(*int32)(unsafe.Add(b, uint32(ak)))
	m.StepsLeft = a - 1
	bw = Fn4556(m, fd, 8403680, 7)
	b = m.M
	a = m.StepsLeft
	if bw == bv {
		au = bv
		goto K
	}
	fe = int32(*(*uint8)(unsafe.Add(b, uint32(bw)+8)))
	if fe != 6 {
		au = bv
		goto K
	}
	cj = *(*int32)(unsafe.Add(b, uint32(bw)))
	ff = *(*int32)(unsafe.Add(b, uint32(cj)+12))
	m.StepsLeft = a - 1
	fg = Fn6523(m, cj+16, ff, 0)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	au = fg
K:
	av = 0
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(av)
	if base.B2i32(aP == av)|(base.B2i32(af == av)|base.B2i32(ag == av)|(base.B2i32(aN == av)|base.B2i32(aO == av))) != 0 {
		goto L
	}
	m.StepsLeft = a - 1
	fi = Fn7076(m, ag, 8564689, aN)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fk = Fn7076(m, ag, 8559473, aO)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fm = Fn7076(m, ag, 8658991, aP)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if au == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	fo = Fn7076(m, ag, 8808388, au)
	b = m.M
	a = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if at == 0 {
		goto M
	}
	m.StepsLeft = a - 1
	fq = Fn7076(m, ag, 8417768, at)
	b = m.M
	a = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
M:
	m.StepsLeft = a - 1
	al = Fn7081(m, ag)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if al == 0 {
		goto L
	}
	m.StepsLeft = a - 1
	ft = Fn6912(m, af)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft <= 0 {
		aw = al
		ax = af
		goto f
	}
	m.StepsLeft = a - 1
	fv = Fn6913(m, af, I+12, 135, al)
	b = m.M
	a = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv <= 0 {
		aw = al
		ax = af
		goto f
	}
	if au != 0 {
		goto aC
	}
	fz = 1
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(fz)
	m.StepsLeft = a - 1
	Fn8427(m, af)
	b = m.M
	a = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(b, uint32(I)+12))
	m.StepsLeft = a - 1
	a0 = Fn11986(m, fB)
	b = m.M
	a = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fD = Fn6905(m, a0)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD <= 0 {
		aw = al
		ax = a0
		goto f
	}
	m.StepsLeft = a - 1
	fF = Fn6909(m, a0, I+8)
	b = m.M
	a = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	aw = al
	ax = a0
f:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(b, uint32(I)+12))
	m.StepsLeft = a - 1
	Fn8248(m, fI)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8427(m, ax)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6902(m, aw)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7072(m, ag)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aN)
	b = m.M
	a = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aO)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aP)
	b = m.M
	a = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, at)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, au)
	b = m.M
	a = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(b, uint32(I)+8))
	m.G0 = I + 16
	if cl == 0 {
		goto aD
	}
	fS = int32(*(*uint8)(unsafe.Add(b, uint32(d)+20)))
	m.StepsLeft = a - 1
	Fn12019(m, l1, cl, fS)
	b = m.M
	a = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	goto c
an:
	m.StepsLeft = a - 1
	ej = Fn7076(m, T, 8741032, aG)
	b = m.M
	a = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto ao
ap:
	m.StepsLeft = a - 1
	el = Fn7076(m, T, 8963602, aI)
	b = m.M
	a = m.StepsLeft
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto aq
ar:
	m.StepsLeft = a - 1
	en = Fn7076(m, T, 8954476, aJ)
	b = m.M
	a = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto as
at:
	m.StepsLeft = a - 1
	ep = Fn7076(m, T, 8959786, aK)
	b = m.M
	a = m.StepsLeft
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto au
av:
	m.StepsLeft = a - 1
	er = Fn7076(m, T, 8954162, aL)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto aw
ax:
	m.StepsLeft = a - 1
	et = Fn7076(m, T, 8959800, aM)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto ay
az:
	m.StepsLeft = a - 1
	ey = Fn6913(m, aZ, aE+12, 135, bo)
	b = m.M
	a = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto aA
aB:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
F:
	fU = *(*int32)(unsafe.Add(b, uint32(d)+16))
	fV = *(*int32)(unsafe.Add(b, uint32(fU)))
	m.StepsLeft = a - 1
	am = Fn4556(m, fV, 8640900, 2)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto N
	}
	fW = int32(*(*uint8)(unsafe.Add(b, uint32(am)+8)))
	if fW != 7 {
		goto N
	}
	bx = d + 20
	fX = m.G0
	J = fX - 16
	m.G0 = J
	cm = 0
	*(*int32)(unsafe.Add(b, uint32(J)+12)) = cm
	*(*int32)(unsafe.Add(b, uint32(J)+8)) = cm
	m.StepsLeft = a - 1
	ac = Fn11985(m, 8879130)
	b = m.M
	a = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn7071(m)
	b = m.M
	a = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	by = Fn4556(m, f0, 8564689, 1)
	b = m.M
	a = m.StepsLeft
	if by == 0 {
		ay = c
		goto O
	}
	f1 = int32(*(*uint8)(unsafe.Add(b, uint32(by)+8)))
	if f1 != 6 {
		ay = c
		goto O
	}
	cn = *(*int32)(unsafe.Add(b, uint32(by)))
	f2 = *(*int32)(unsafe.Add(b, uint32(cn)+12))
	m.StepsLeft = a - 1
	f3 = Fn6523(m, cn+16, f2, 0)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ay = f3
O:
	f5 = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bz = Fn4556(m, f5, 8559473, 1)
	b = m.M
	a = m.StepsLeft
	if bz == 0 {
		aQ = c
		goto P
	}
	f6 = int32(*(*uint8)(unsafe.Add(b, uint32(bz)+8)))
	if f6 != 6 {
		aQ = c
		goto P
	}
	co = *(*int32)(unsafe.Add(b, uint32(bz)))
	f7 = *(*int32)(unsafe.Add(b, uint32(co)+12))
	m.StepsLeft = a - 1
	f8 = Fn6523(m, co+16, f7, 0)
	b = m.M
	a = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	aQ = f8
P:
	ga = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bA = Fn4556(m, ga, 8658991, 1)
	b = m.M
	a = m.StepsLeft
	if bA == 0 {
		az = c
		goto Q
	}
	gb = int32(*(*uint8)(unsafe.Add(b, uint32(bA)+8)))
	if gb != 6 {
		az = c
		goto Q
	}
	cp = *(*int32)(unsafe.Add(b, uint32(bA)))
	gc = *(*int32)(unsafe.Add(b, uint32(cp)+12))
	m.StepsLeft = a - 1
	gd = Fn6523(m, cp+16, gc, 0)
	b = m.M
	a = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	az = gd
Q:
	gf = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bB = Fn4556(m, gf, 8402944, 8)
	b = m.M
	a = m.StepsLeft
	if bB == 0 {
		ad = c
		goto R
	}
	gg = int32(*(*uint8)(unsafe.Add(b, uint32(bB)+8)))
	if gg != 6 {
		ad = c
		goto R
	}
	cq = *(*int32)(unsafe.Add(b, uint32(bB)))
	gh = *(*int32)(unsafe.Add(b, uint32(cq)+12))
	m.StepsLeft = a - 1
	gi = Fn6523(m, cq+16, gh, 0)
	b = m.M
	a = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	ad = gi
R:
	bC = 0
	gk = *(*int32)(unsafe.Add(b, uint32(am)))
	m.StepsLeft = a - 1
	bD = Fn4556(m, gk, 8403680, 7)
	b = m.M
	a = m.StepsLeft
	if bD == bC {
		an = bC
		goto S
	}
	gl = int32(*(*uint8)(unsafe.Add(b, uint32(bD)+8)))
	if gl != 6 {
		an = bC
		goto S
	}
	cr = *(*int32)(unsafe.Add(b, uint32(bD)))
	gm = *(*int32)(unsafe.Add(b, uint32(cr)+12))
	m.StepsLeft = a - 1
	gn = Fn6523(m, cr+16, gm, 0)
	b = m.M
	a = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	an = gn
S:
	aR = 0
	*(*uint8)(unsafe.Add(b, uint32(bx))) = uint8(aR)
	if base.B2i32(ac == aR)|base.B2i32(ah == aR)|(base.B2i32(ay == aR)|base.B2i32(az == aR)) != 0 {
		cz = an
		goto T
	}
	m.StepsLeft = a - 1
	gq = Fn7076(m, ah, 8564689, ay)
	b = m.M
	a = m.StepsLeft
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gs = Fn7076(m, ah, 8658991, az)
	b = m.M
	a = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if aQ != 0 {
		goto aE
	}
aF:
	if ad != 0 {
		goto aG
	}
	if an != 0 {
		a1 = an
		goto i
	}
	cv = 0
	aS = cv
	cw = cv
aH:
	m.StepsLeft = a - 1
	ao = Fn7081(m, ah)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if ao == 0 {
		cz = aS
		goto T
	}
	m.StepsLeft = a - 1
	gQ = Fn6912(m, ac)
	b = m.M
	a = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ <= 0 {
		ap = aS
		aq = ao
		ar = ac
		goto e
	}
	m.StepsLeft = a - 1
	gS = Fn6913(m, ac, J+12, 135, ao)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if gS <= 0 {
		ap = aS
		aq = ao
		ar = ac
		goto e
	}
	if cw != 0 {
		goto aI
	}
	gW = 1
	*(*uint8)(unsafe.Add(b, uint32(bx))) = uint8(gW)
	m.StepsLeft = a - 1
	Fn8427(m, ac)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	cy = 0
	gY = *(*int32)(unsafe.Add(b, uint32(J)+12))
	m.StepsLeft = a - 1
	a2 = Fn11986(m, gY)
	b = m.M
	a = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g0 = Fn6905(m, a2)
	b = m.M
	a = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if g0 <= 0 {
		ap = cy
		aq = ao
		ar = a2
		goto e
	}
	m.StepsLeft = a - 1
	g2 = Fn6909(m, a2, J+8)
	b = m.M
	a = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	ap = cy
	aq = ao
	ar = a2
e:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(b, uint32(J)+12))
	m.StepsLeft = a - 1
	Fn8248(m, g5)
	b = m.M
	a = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8427(m, ar)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6902(m, aq)
	b = m.M
	a = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7072(m, ah)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, ay)
	b = m.M
	a = m.StepsLeft
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, aQ)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, az)
	b = m.M
	a = m.StepsLeft
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, ad)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, ap)
	b = m.M
	a = m.StepsLeft
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(b, uint32(J)+8))
	m.G0 = J + 16
	if cA == 0 {
		goto aJ
	}
	hf = int32(*(*uint8)(unsafe.Add(b, uint32(d)+20)))
	m.StepsLeft = a - 1
	Fn12019(m, l1, cA, hf)
	b = m.M
	a = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto c
L:
	aw = 0
	ax = af
	goto f
aC:
	*(*uint8)(unsafe.Add(b, uint32(bq))) = uint8(base.B2i32(at != 0))
	ck = *(*int32)(unsafe.Add(b, uint32(I)+12))
	fx = *(*int32)(unsafe.Add(b, uint32(ck)+28))
	*(*int32)(unsafe.Add(b, uint32(ck)+28)) = fx + 1
	fy = *(*int32)(unsafe.Add(b, uint32(I)+12))
	*(*int32)(unsafe.Add(b, uint32(I)+8)) = fy
	aw = al
	ax = af
	goto f
aD:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
N:
	hh = *(*int32)(unsafe.Add(b, uint32(d)+16))
	hi = *(*int32)(unsafe.Add(b, uint32(hh)))
	m.StepsLeft = a - 1
	x = Fn4556(m, hi, 8805455, 2)
	b = m.M
	a = m.StepsLeft
	if x == 0 {
		goto U
	}
	hj = int32(*(*uint8)(unsafe.Add(b, uint32(x)+8)))
	if hj != 7 {
		goto U
	}
	bG = d + 20
	hk = m.G0
	e = hk - 32
	m.G0 = e
	a3 = 0
	*(*int32)(unsafe.Add(b, uint32(e)+28)) = a3
	*(*int32)(unsafe.Add(b, uint32(e)+24)) = a3
	*(*int32)(unsafe.Add(b, uint32(e)+20)) = a3
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = a3
	m.StepsLeft = a - 1
	f = Fn11985(m, 8901119)
	b = m.M
	a = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Z = Fn6445(m)
	b = m.M
	a = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	y = Fn7071(m)
	b = m.M
	a = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	a4 = 0
	*(*uint8)(unsafe.Add(b, uint32(bG))) = uint8(a4)
	if base.B2i32(Z == a4)|(base.B2i32(f == a4)|base.B2i32(y == a4)) != 0 {
		goto V
	}
	ho = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	aT = Fn4556(m, ho, 8701906, 10)
	b = m.M
	a = m.StepsLeft
	if aT == 0 {
		goto j
	}
	hp = int32(*(*uint8)(unsafe.Add(b, uint32(aT)+8)))
	if hp != 6 {
		goto j
	}
	cB = *(*int32)(unsafe.Add(b, uint32(aT)))
	hq = *(*int32)(unsafe.Add(b, uint32(cB)+12))
	if hq == 0 {
		goto j
	}
	m.StepsLeft = a - 1
	bH = Fn6580(m, cB+16)
	b = m.M
	a = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if bH == 0 {
		goto aK
	}
	hu = *(*int32)(unsafe.Add(b, _consts[17]))
	m.StepsLeft = a - 1
	bI = Fn7002(m, hu, bH)
	b = m.M
	a = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if bI == 0 {
		goto V
	}
	cD = *(*int32)(unsafe.Add(b, uint32(aT)))
	hw = *(*int32)(unsafe.Add(b, uint32(cD)+12))
	m.StepsLeft = a - 1
	hx = Fn7079(m, y, 8559888, cD+16, hw)
	b = m.M
	a = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	if hx != 0 {
		A = 0
		g = bI
		cY = bH
		B = c
		C = c
		D = c
		E = c
		F = c
		G = c
		H = c
		goto W
	}
	cE = 0
	dn = bI
	do = cE
	dp = cE
aL:
	aY = 0
	h = aY
	i = dp
	j = dn
	k = do
	l = f
	n = aY
	o = aY
	p = c
	q = aY
	r = aY
	s = c
	t = c
	u = c
	v = c
	w = c
b:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	jK = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	Fn8248(m, jK)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8427(m, l)
	b = m.M
	a = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6448(m, Z)
	b = m.M
	a = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6902(m, k)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn7072(m, y)
	b = m.M
	a = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8067(m, j)
	b = m.M
	a = m.StepsLeft
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8068(m, s)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn8068(m, i)
	b = m.M
	a = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = a - 1
	Fn11763(m, jT, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	Fn11763(m, jV, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, n)
	b = m.M
	a = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, o)
	b = m.M
	a = m.StepsLeft
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, q)
	b = m.M
	a = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, r)
	b = m.M
	a = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, v)
	b = m.M
	a = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, w)
	b = m.M
	a = m.StepsLeft
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, h)
	b = m.M
	a = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, p)
	b = m.M
	a = m.StepsLeft
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, t)
	b = m.M
	a = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, u)
	b = m.M
	a = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(b, uint32(e)+16))
	m.G0 = e + 32
	if dq == 0 {
		goto aM
	}
	j7 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+20)))
	m.StepsLeft = a - 1
	Fn12019(m, l1, dq, j7)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto c
T:
	ap = cz
	aq = 0
	ar = ac
	goto e
aE:
	m.StepsLeft = a - 1
	gu = Fn7076(m, ah, 8559473, aQ)
	b = m.M
	a = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	goto aF
i:
	m.StepsLeft = a - 1
	gN = Fn7076(m, ah, 8808388, a1)
	b = m.M
	a = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	aS = a1
	cw = 1
	goto aH
aG:
	m.StepsLeft = a - 1
	gw = Fn7076(m, ah, 8417768, ad)
	b = m.M
	a = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if an != 0 {
		a1 = an
		goto i
	}
	m.StepsLeft = a - 1
	aA = Fn6269(m, 1)
	b = m.M
	a = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if aA == 0 {
		goto k
	}
	m.StepsLeft = a - 1
	ai = Fn6269(m, 1)
	b = m.M
	a = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	if ai == 0 {
		goto aN
	}
	m.StepsLeft = a - 1
	bE = Fn6445(m)
	b = m.M
	a = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if bE == 0 {
		goto aO
	}
	kx = *(*int64)(unsafe.Add(b, uint32(ad)))
	*(*int64)(unsafe.Add(b, uint32(ai))) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(ad)+8))
	*(*int64)(unsafe.Add(b, uint32(ai)+8)) = ky
	gE = *(*int32)(unsafe.Add(b, uint32(ad)+16))
	gF = *(*int32)(unsafe.Add(b, uint32(ai)+16))
	*(*int32)(unsafe.Add(b, uint32(ai)+16)) = gE&-4 | (gF&1 | 4) | 2
	cs = 0
	m.StepsLeft = a - 1
	gG = Fn6931(m, aA, az, ai, ay, bE, cs)
	b = m.M
	a = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if gG != 0 {
		goto aP
	}
	m.StepsLeft = a - 1
	Fn6515(m, aA)
	b = m.M
	a = m.StepsLeft
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	ct = cs
aQ:
	m.StepsLeft = a - 1
	Fn6515(m, ai)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6448(m, bE)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	bF = ct
aR:
	if bF != 0 {
		a1 = bF
		goto i
	}
	cu = 0
	ap = cu
	aq = cu
	ar = ac
	goto e
k:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	bF = 0
	goto aR
aN:
	m.StepsLeft = a - 1
	Fn6515(m, aA)
	b = m.M
	a = m.StepsLeft
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	goto k
aO:
	m.StepsLeft = a - 1
	Fn6515(m, aA)
	b = m.M
	a = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6515(m, ai)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto k
aP:
	ct = aA
	goto aQ
aI:
	*(*uint8)(unsafe.Add(b, uint32(bx))) = uint8(base.B2i32(ad != 0))
	cx = *(*int32)(unsafe.Add(b, uint32(J)+12))
	gU = *(*int32)(unsafe.Add(b, uint32(cx)+28))
	*(*int32)(unsafe.Add(b, uint32(cx)+28)) = gU + 1
	gV = *(*int32)(unsafe.Add(b, uint32(J)+12))
	*(*int32)(unsafe.Add(b, uint32(J)+8)) = gV
	ap = aS
	aq = ao
	ar = ac
	goto e
aJ:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
U:
	j9 = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ka = *(*int32)(unsafe.Add(b, uint32(j9)))
	m.StepsLeft = a - 1
	b0 = Fn4556(m, ka, 8927678, 6)
	b = m.M
	a = m.StepsLeft
	if b0 == 0 {
		goto X
	}
	kb = int32(*(*uint8)(unsafe.Add(b, uint32(b0)+8)))
	if kb != 7 {
		goto X
	}
	m.StepsLeft = a - 1
	Fn11987(m, l1, 8927742, b0)
	b = m.M
	a = m.StepsLeft
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto c
l:
	dm = 0
	dn = dm
	do = bZ
	dp = dm
	goto aL
V:
	bZ = 0
	goto l
Y:
	h = 0
	i = dl
	j = dj
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = dk
	t = c
	u = c
	v = c
	w = c
	goto b
Z:
	di = 0
	dj = dh
	dk = di
	dl = di
	goto Y
d:
	dh = 0
	goto Z
h:
	h = 0
	i = bc
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = bd
	w = be
	goto b
m:
	bc = 0
	bd = bX
	be = bY
	goto h
n:
	m.StepsLeft = a - 1
	ab = Fn7081(m, y)
	b = m.M
	a = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	if ab == 0 {
		goto aS
	}
	bW = 0
	if base.B2i32(R == bW)&(base.B2i32(W == bW)|base.B2i32(X == bW)) != 0 {
		S = f
		goto aa
	}
	m.StepsLeft = a - 1
	je = Fn6912(m, f)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	if je <= 0 {
		h = A
		i = aa
		j = g
		k = ab
		l = f
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	jg = Fn6913(m, f, e+20, 135, ab)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg <= 0 {
		h = A
		i = aa
		j = g
		k = ab
		l = f
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	Fn8427(m, f)
	b = m.M
	a = m.StepsLeft
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	c8 = Fn8431(m, jj, 0)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if c8 != 0 {
		S = c8
		goto aa
	}
	h = A
	i = aa
	j = g
	k = ab
	l = 0
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
ab:
	m.StepsLeft = a - 1
	c7 = Fn6946(m, g, aW, 2, e+24, Z)
	b = m.M
	a = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	if c7 == 0 {
		h = A
		i = aW
		j = g
		k = bV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	ja = *(*int32)(unsafe.Add(b, uint32(e)+24))
	m.StepsLeft = a - 1
	jb = Fn7080(m, y, 8808388, ja, c7)
	b = m.M
	a = m.StepsLeft
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if jb == 0 {
		h = A
		i = aW
		j = g
		k = bV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	aa = aW
	R = V
	W = P
	X = Q
	goto n
aT:
	aa = cZ
	R = 0
	W = P
	X = Q
	goto n
aU:
	h = a9
	i = 0
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = aB
	w = aC
	goto b
W:
	cZ = 0
	if cY == 1172 {
		aa = cZ
		R = c
		W = c
		X = c
		goto n
	}
	iM = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bS = Fn4556(m, iM, 8801584, 1)
	b = m.M
	a = m.StepsLeft
	if bS == 0 {
		V = c
		goto ac
	}
	iN = int32(*(*uint8)(unsafe.Add(b, uint32(bS)+8)))
	if iN != 6 {
		V = c
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(bS)))
	iO = *(*int32)(unsafe.Add(b, uint32(c0)+12))
	m.StepsLeft = a - 1
	iP = Fn6523(m, c0+16, iO, 0)
	b = m.M
	a = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	V = iP
ac:
	iR = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bT = Fn4556(m, iR, 8414331, 1)
	b = m.M
	a = m.StepsLeft
	if bT == 0 {
		P = c
		goto ad
	}
	iS = int32(*(*uint8)(unsafe.Add(b, uint32(bT)+8)))
	if iS != 6 {
		P = c
		goto ad
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(bT)))
	iT = *(*int32)(unsafe.Add(b, uint32(c1)+12))
	m.StepsLeft = a - 1
	iU = Fn6523(m, c1+16, iT, 0)
	b = m.M
	a = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	P = iU
ad:
	iW = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bU = Fn4556(m, iW, 8409917, 1)
	b = m.M
	a = m.StepsLeft
	if bU == 0 {
		Q = c
		goto ae
	}
	iX = int32(*(*uint8)(unsafe.Add(b, uint32(bU)+8)))
	if iX != 6 {
		Q = c
		goto ae
	}
	c2 = *(*int32)(unsafe.Add(b, uint32(bU)))
	iY = *(*int32)(unsafe.Add(b, uint32(c2)+12))
	m.StepsLeft = a - 1
	iZ = Fn6523(m, c2+16, iY, 0)
	b = m.M
	a = m.StepsLeft
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	Q = iZ
ae:
	if V != 0 {
		goto aV
	}
	c4 = 0
	if base.B2i32(P == c4)|base.B2i32(Q == c4) != 0 {
		goto aT
	}
	c5 = 0
	m.StepsLeft = a - 1
	ba = Fn8071(m, g)
	b = m.M
	a = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if ba == 0 {
		goto aW
	}
	m.StepsLeft = a - 1
	i7 = Fn8086(m, g, ba, P, Q, Z)
	b = m.M
	a = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if i7 != 0 {
		aW = ba
		bV = c5
		goto ab
	}
	c6 = ba
aX:
	h = A
	i = c6
	j = g
	k = c5
	l = f
	n = B
	o = C
	p = 0
	q = D
	r = E
	s = F
	t = P
	u = Q
	v = G
	w = H
	goto b
j:
	hz = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bJ = Fn4556(m, hz, 8564689, 1)
	b = m.M
	a = m.StepsLeft
	if bJ == 0 {
		K = c
		goto af
	}
	hA = int32(*(*uint8)(unsafe.Add(b, uint32(bJ)+8)))
	if hA != 6 {
		K = c
		goto af
	}
	cF = *(*int32)(unsafe.Add(b, uint32(bJ)))
	hB = *(*int32)(unsafe.Add(b, uint32(cF)+12))
	m.StepsLeft = a - 1
	hC = Fn6523(m, cF+16, hB, 0)
	b = m.M
	a = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	K = hC
af:
	hE = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bK = Fn4556(m, hE, 8819674, 1)
	b = m.M
	a = m.StepsLeft
	if bK == 0 {
		L = c
		goto ag
	}
	hF = int32(*(*uint8)(unsafe.Add(b, uint32(bK)+8)))
	if hF != 6 {
		L = c
		goto ag
	}
	cG = *(*int32)(unsafe.Add(b, uint32(bK)))
	hG = *(*int32)(unsafe.Add(b, uint32(cG)+12))
	m.StepsLeft = a - 1
	hH = Fn6523(m, cG+16, hG, 0)
	b = m.M
	a = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	L = hH
ag:
	hJ = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bL = Fn4556(m, hJ, 8810737, 1)
	b = m.M
	a = m.StepsLeft
	if bL == 0 {
		N = c
		goto ah
	}
	hK = int32(*(*uint8)(unsafe.Add(b, uint32(bL)+8)))
	if hK != 6 {
		N = c
		goto ah
	}
	cH = *(*int32)(unsafe.Add(b, uint32(bL)))
	hL = *(*int32)(unsafe.Add(b, uint32(cH)+12))
	m.StepsLeft = a - 1
	hM = Fn6523(m, cH+16, hL, 0)
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	N = hM
ah:
	hO = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bM = Fn4556(m, hO, 8552157, 5)
	b = m.M
	a = m.StepsLeft
	if bM == 0 {
		O = c
		goto ai
	}
	hP = int32(*(*uint8)(unsafe.Add(b, uint32(bM)+8)))
	if hP != 6 {
		O = c
		goto ai
	}
	cI = *(*int32)(unsafe.Add(b, uint32(bM)))
	hQ = *(*int32)(unsafe.Add(b, uint32(cI)+12))
	m.StepsLeft = a - 1
	hR = Fn6523(m, cI+16, hQ, 0)
	b = m.M
	a = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	O = hR
ai:
	bN = 0
	if O != 0 {
		goto aY
	}
	cJ = 1
aZ:
	if cJ != 0 {
		goto a0
	}
	m.StepsLeft = a - 1
	hV = Fn7076(m, y, 8564689, K)
	b = m.M
	a = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	hX = Fn7076(m, y, 8819674, L)
	b = m.M
	a = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	if hX == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	hZ = Fn7076(m, y, 8810737, N)
	b = m.M
	a = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	if hZ == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h1 = Fn7076(m, y, 8552157, O)
	b = m.M
	a = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if h1 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	h3 = Fn7079(m, y, 8688851, 8749076, 0)
	b = m.M
	a = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	if h3 == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	z = Fn6998(m, K, L, N, Z)
	b = m.M
	a = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	m.StepsLeft = a - 1
	U = Fn8071(m, z)
	b = m.M
	a = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if U == 0 {
		dh = z
		goto Z
	}
	h7 = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	a5 = Fn4556(m, h7, 8533937, 9)
	b = m.M
	a = m.StepsLeft
	if a5 == 0 {
		goto o
	}
	h8 = int32(*(*uint8)(unsafe.Add(b, uint32(a5)+8)))
	if h8 != 6 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(b, uint32(a5)))
	cN = *(*int32)(unsafe.Add(b, uint32(cM)+12))
	if cN == 0 {
		goto o
	}
	m.StepsLeft = a - 1
	h9 = Fn6945(m, z, U, cM+16, cN, Z)
	b = m.M
	a = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if h9 == 0 {
		dj = z
		dk = U
		dl = 0
		goto Y
	}
	cO = *(*int32)(unsafe.Add(b, uint32(a5)))
	ib = *(*int32)(unsafe.Add(b, uint32(cO)+12))
	m.StepsLeft = a - 1
	ic = Fn7080(m, y, 8533937, cO+16, ib)
	b = m.M
	a = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic != 0 {
		aB = c
		aC = c
		goto aj
	}
	cP = 0
	h = cP
	i = cP
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = c
	w = c
	goto b
aK:
	hs = *(*int32)(unsafe.Add(b, uint32(aT)))
	*(*int32)(unsafe.Add(b, uint32(e))) = hs
	cC = 0
	m.StepsLeft = a - 1
	Fn24281(m, cC, 2, 8842297, e)
	b = m.M
	a = m.StepsLeft
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	bZ = cC
	goto l
aY:
	cJ = base.B2i32(N == bN) | (base.B2i32(K == bN) | base.B2i32(L == bN))
	goto aZ
a0:
	if K|L|(N|O) == 0 {
		goto a1
	}
	cL = 0
	m.StepsLeft = a - 1
	Fn24281(m, cL, 2, 8552118, cL)
	b = m.M
	a = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto d
a1:
	cK = 0
	m.StepsLeft = a - 1
	Fn24281(m, cK, 2, 8701890, cK)
	b = m.M
	a = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	bZ = c
	goto l
aj:
	iv = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	a7 = Fn4556(m, iv, 8785934, 4)
	b = m.M
	a = m.StepsLeft
	if a7 == 0 {
		goto p
	}
	iw = int32(*(*uint8)(unsafe.Add(b, uint32(a7)+8)))
	if iw != 6 {
		goto p
	}
	cU = *(*int32)(unsafe.Add(b, uint32(a7)))
	cV = *(*int32)(unsafe.Add(b, uint32(cU)+12))
	if cV == 0 {
		goto p
	}
	m.StepsLeft = a - 1
	ix = Fn8079(m, z, cU+16, cV)
	b = m.M
	a = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix == 0 {
		bX = aB
		bY = aC
		goto m
	}
	cW = *(*int32)(unsafe.Add(b, uint32(a7)))
	iz = *(*int32)(unsafe.Add(b, uint32(cW)+12))
	m.StepsLeft = a - 1
	iA = Fn7080(m, y, 8785934, cW+16, iz)
	b = m.M
	a = m.StepsLeft
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	if iA == 0 {
		bX = aB
		bY = aC
		goto m
	}
p:
	a8 = 0
	iC = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bR = Fn4556(m, iC, 8531713, 8)
	b = m.M
	a = m.StepsLeft
	if bR == a8 {
		aD = a8
		goto q
	}
	iD = int32(*(*uint8)(unsafe.Add(b, uint32(bR)+8)))
	if iD != 6 {
		aD = a8
		goto q
	}
	cX = *(*int32)(unsafe.Add(b, uint32(bR)))
	iE = *(*int32)(unsafe.Add(b, uint32(cX)+12))
	m.StepsLeft = a - 1
	a9 = Fn6523(m, cX+16, iE, 0)
	b = m.M
	a = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	if a9 == 0 {
		aD = a8
		goto q
	}
	m.StepsLeft = a - 1
	iG = Fn7076(m, y, 8531713, a9)
	b = m.M
	a = m.StepsLeft
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	if iG == 0 {
		goto aU
	}
	aD = a9
q:
	m.StepsLeft = a - 1
	iI = Fn8074(m, z, U, O, aD)
	b = m.M
	a = m.StepsLeft
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	if iI == 0 {
		goto a2
	}
	m.StepsLeft = a - 1
	iK = Fn8819(m, z, 0, Z)
	b = m.M
	a = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	A = aD
	g = z
	cY = iK
	B = K
	C = L
	D = N
	E = O
	F = U
	G = aB
	H = aC
	goto W
o:
	ie = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bO = Fn4556(m, ie, 8414104, 3)
	b = m.M
	a = m.StepsLeft
	if bO == 0 {
		ae = c
		goto ak
	}
	ig = int32(*(*uint8)(unsafe.Add(b, uint32(bO)+8)))
	if ig != 6 {
		ae = c
		goto ak
	}
	cQ = *(*int32)(unsafe.Add(b, uint32(bO)))
	ih = *(*int32)(unsafe.Add(b, uint32(cQ)+12))
	m.StepsLeft = a - 1
	ii = Fn6523(m, cQ+16, ih, 0)
	b = m.M
	a = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ae = ii
ak:
	ik = *(*int32)(unsafe.Add(b, uint32(x)))
	m.StepsLeft = a - 1
	bP = Fn4556(m, ik, 8409844, 3)
	b = m.M
	a = m.StepsLeft
	if bP == 0 {
		a6 = c
		goto r
	}
	il = int32(*(*uint8)(unsafe.Add(b, uint32(bP)+8)))
	if il != 6 {
		a6 = c
		goto r
	}
	cR = *(*int32)(unsafe.Add(b, uint32(bP)))
	im = *(*int32)(unsafe.Add(b, uint32(cR)+12))
	m.StepsLeft = a - 1
	aj = Fn6523(m, cR+16, im, 0)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if ae == 0 {
		a6 = aj
		goto r
	}
	if aj != 0 {
		goto a3
	}
	a6 = aj
r:
	cS = 0
	m.StepsLeft = a - 1
	Fn24281(m, cS, 2, 8409807, cS)
	b = m.M
	a = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	bX = ae
	bY = a6
	goto m
a3:
	bQ = 0
	m.StepsLeft = a - 1
	ip = Fn8086(m, z, U, ae, aj, Z)
	b = m.M
	a = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	if ip == 0 {
		bc = bQ
		bd = ae
		be = aj
		goto h
	}
	m.StepsLeft = a - 1
	cT = Fn6946(m, z, U, 2, e+28, Z)
	b = m.M
	a = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if cT == 0 {
		bc = bQ
		bd = ae
		be = aj
		goto h
	}
	is = *(*int32)(unsafe.Add(b, uint32(e)+28))
	m.StepsLeft = a - 1
	it = Fn7080(m, y, 8533937, is, cT)
	b = m.M
	a = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	if it == 0 {
		bc = bQ
		bd = ae
		be = aj
		goto h
	}
	aB = ae
	aC = aj
	goto aj
a2:
	h = aD
	i = 0
	j = z
	k = c
	l = f
	n = K
	o = L
	p = c
	q = N
	r = O
	s = U
	t = c
	u = c
	v = aB
	w = aC
	goto b
aV:
	m.StepsLeft = a - 1
	aU = Fn8071(m, g)
	b = m.M
	a = m.StepsLeft
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if aU == 0 {
		goto a4
	}
	aV = 0
	m.StepsLeft = a - 1
	i2 = Fn8093(m, g, aU, V, aV, aV, Z)
	b = m.M
	a = m.StepsLeft
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	if i2 == 0 {
		h = A
		i = aU
		j = g
		k = aV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	i4 = Fn7076(m, y, 8417768, V)
	b = m.M
	a = m.StepsLeft
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	if i4 == 0 {
		h = A
		i = aU
		j = g
		k = aV
		l = f
		n = B
		o = C
		p = V
		q = D
		r = E
		s = F
		t = P
		u = Q
		v = G
		w = H
		goto b
	}
	aW = aU
	bV = aV
	goto ab
a4:
	c3 = 0
	h = A
	i = c3
	j = g
	k = c3
	l = f
	n = B
	o = C
	p = V
	q = D
	r = E
	s = F
	t = P
	u = Q
	v = G
	w = H
	goto b
aW:
	c6 = 0
	goto aX
aS:
	h = A
	i = aa
	j = g
	k = 0
	l = f
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
aa:
	aX = *(*int32)(unsafe.Add(b, uint32(S)+72))
	if aX == 0 {
		goto a5
	}
	m.StepsLeft = a - 1
	da = Fn8290(m, S, 3, 0)
	b = m.M
	a = m.StepsLeft
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	if da == -1 {
		goto a6
	}
	df = da
a7:
	bb = df
s:
	if bb == 0 {
		goto a8
	}
a9:
	*(*uint8)(unsafe.Add(b, uint32(bG))) = uint8(base.B2i32(R != 0))
	dg = *(*int32)(unsafe.Add(b, uint32(e)+20))
	jA = *(*int32)(unsafe.Add(b, uint32(dg)+28))
	*(*int32)(unsafe.Add(b, uint32(dg)+28)) = jA + 1
	jB = *(*int32)(unsafe.Add(b, uint32(e)+20))
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = jB
	h = A
	i = aa
	j = g
	k = ab
	l = S
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
ba:
	jC = 1
	*(*uint8)(unsafe.Add(b, uint32(bG))) = uint8(jC)
	m.StepsLeft = a - 1
	jD = Fn6905(m, S)
	b = m.M
	a = m.StepsLeft
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	if jD != 1 {
		h = A
		i = aa
		j = g
		k = ab
		l = S
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	jF = Fn8434(m, S, ab)
	b = m.M
	a = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	if jF != 1 {
		h = A
		i = aa
		j = g
		k = ab
		l = S
		n = B
		o = C
		p = R
		q = D
		r = E
		s = F
		t = W
		u = X
		v = G
		w = H
		goto b
	}
	m.StepsLeft = a - 1
	jH = Fn6906(m, S, e+16)
	b = m.M
	a = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	h = A
	i = aa
	j = g
	k = ab
	l = S
	n = B
	o = C
	p = R
	q = D
	r = E
	s = F
	t = W
	u = X
	v = G
	w = H
	goto b
a5:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8630737)
	b = m.M
	a = m.StepsLeft
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	c9 = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 154, c9, c9)
	b = m.M
	a = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	bb = 0
	goto s
a6:
	jp = *(*int32)(unsafe.Add(b, uint32(aX)))
	if jp == 0 {
		goto t
	}
	jq = *(*int32)(unsafe.Add(b, uint32(S)+64))
	db = *(*int32)(unsafe.Add(b, uint32(jq)+116))
	if db != 0 {
		goto bb
	}
	dc = *(*int32)(unsafe.Add(b, uint32(aX)+8))
	if dc == 0 {
		goto t
	}
	dd = *(*int32)(unsafe.Add(b, uint32(dc)+116))
	if dd == 0 {
		goto t
	}
	m.StepsLeft = a - 1
	jt = m.T0[dd].(func(*base.Module, int32) int32)(m, aX)
	b = m.M
	a = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	bb = jt
	goto s
t:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8630737)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	de = 0
	m.StepsLeft = a - 1
	Fn11757(m, 6, 150, de, de)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	df = -2
	goto a7
bb:
	m.StepsLeft = a - 1
	jr = m.T0[db].(func(*base.Module, int32) int32)(m, aX)
	b = m.M
	a = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	bb = jr
	goto s
a8:
	m.StepsLeft = a - 1
	jy = Fn8289(m, S, 1)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy == 0 {
		goto ba
	}
	goto a9
aM:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	goto c
X:
	kd = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ke = *(*int32)(unsafe.Add(b, uint32(kd)))
	m.StepsLeft = a - 1
	b1 = Fn4556(m, ke, 8927710, 7)
	b = m.M
	a = m.StepsLeft
	if b1 == 0 {
		goto al
	}
	kf = int32(*(*uint8)(unsafe.Add(b, uint32(b1)+8)))
	if kf != 7 {
		goto al
	}
	m.StepsLeft = a - 1
	Fn11987(m, l1, 8927765, b1)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto c
al:
	kh = *(*int32)(unsafe.Add(b, uint32(d)+16))
	ki = *(*int32)(unsafe.Add(b, uint32(kh)))
	m.StepsLeft = a - 1
	b2 = Fn4556(m, ki, 8930686, 4)
	b = m.M
	a = m.StepsLeft
	if b2 == 0 {
		goto am
	}
	kj = int32(*(*uint8)(unsafe.Add(b, uint32(b2)+8)))
	if kj != 7 {
		goto am
	}
	m.StepsLeft = a - 1
	Fn11987(m, l1, 8930745, b2)
	b = m.M
	a = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	goto c
am:
	kl = *(*int32)(unsafe.Add(b, uint32(d)+16))
	km = *(*int32)(unsafe.Add(b, uint32(kl)))
	m.StepsLeft = a - 1
	b3 = Fn4556(m, km, 8930714, 5)
	b = m.M
	a = m.StepsLeft
	if b3 == 0 {
		goto g
	}
	kn = int32(*(*uint8)(unsafe.Add(b, uint32(b3)+8)))
	if kn != 7 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn11987(m, l1, 8930766, b3)
	b = m.M
	a = m.StepsLeft
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12089(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, aI, e, b3, aJ, es, aK, et, b4, b5, eu, b6, ev, aL, b7, b8 int32
	var ew, b9, ca, aM, cb, ex, cc, cd, ey, ce, ez, aN, cf, eA, cg, ch int32
	var V, ci, bc, W, aO, eB, cj, ck, bd, be, cl, cm, eC, eD, cn, aP int32
	var co, aQ, cp, eE, eF, cq, eG, bf, cr, eH, cs, ct, eI, aR, l, cu int32
	var ac, cv, J, bg, eJ, eK, cw, eL, eM, bh, eN, eO, cx, eP, eQ, aS int32
	var cy, cz, cA, eR, cB, bi, cC, cD, eS, cE, cF, eT, ad, bj, bk, bl int32
	var r, s, t, u, v, eU, q, K, bm, h, eV, eW, cG, eX, g, eY int32
	var bn, eZ, e0, bo, L, bp, e1, cH, D, e2, cI, e3, cJ, N, e4, cK int32
	var e5, o, O, ae, k, e6, e7, e8, cL, e9, bq, fa, cM, fb, fc, fd int32
	var br, aT, fe, i, w, ff, fg, fh, fi, cN, fj, x, fk, c, fl, fm int32
	var cO, fn, cP, fo, cQ, fp, fq, cR, cS, fr, cT, fs, bs, ft, fu, cU int32
	var fv, fw, cV, fx, fy, cW, fz, fA, cX, cY, fB, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, E, fK, fL, fM, fN, fO, fP, fQ, cZ, fR, c0, X, c1 int32
	var bt, bu, fS, fT, fU, bv, fV, c2, fW, fX, fY, fZ, f0, bw, c3, f1 int32
	var c4, bx, c5, f2, c6, aU, f3, f4, f5, c7, f6, f7, f8, f9, ga, gb int32
	var gc, gd, c8, ge, c9, gf, gg, gh, gi, gj, gk, da, gl, db, gm, gn int32
	var gp, dc, gq, j, gr, gs, gt, gu, by, gv, dd, bz, gw, de, gx, gy int32
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, bA, gK, df, bB, gL int32
	var dg, gM, gN, gO, gP, gQ, gR, bC, gS, dh, bD, gT, di, gU, gV, gW int32
	var gX, gY, gZ, bE, g0, dj, bF, g1, dk, g2, g3, g4, g5, g6, g7, bG int32
	var g8, dl, bH, g9, dm, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk int32
	var hl, hm, hn, P, ho, aV, hp, aW, bI, dn, hq, Y, do, hr, hs, ht int32
	var hu, hv, hw, dp, hx, hy, hz, bJ, Z, hA, hB, dq, hC, aX, hD, hE int32
	var hF, hG, aY, aZ, hH, hI, dr, hJ, hK, hL, af, hM, a0, bK, hN, ag int32
	var hO, hP, hQ, ah, hR, hS, hT, hU, hV, hW, hX, hY, hZ, a1, h0, h1 int32
	var h2, h3, ds, h4, dt, a2, h5, bL, h6, h7, h8, h9, bM, bN, ia, ib int32
	var du, ic, id, ie, ai, a3, ig, a4, bO, ih, aj, ii, ij, ik, ak, il int32
	var im, in, io, ip, iq, ir, is, it, a5, iu, dv, dw, iv, iw, ix, iy int32
	var iz, dx, iA, dy, iB, A, iC, dz, al, bP, iD, iE, iF, aa, iG, iH int32
	var iI, dA, iJ, dB, bQ, iK, dC, iL, iM, iN, dD, dE, iO, iP, dF, iQ int32
	var iR, iS, dG, iT, iU, iV, dH, iW, dI, iX, iY, dJ, iZ, bR, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, dK, jb, bS, jc, dL, jd, je int32
	var dM, bT, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, dN, jp, dO, jq int32
	var jr, dP, js, dQ, bU, jt, dR, ju, jv, jw, jx, dS, jy, d, jz, bV int32
	var ab, am, F, an, ao, ap, p, aq, ar, dT, as, at, jA, dU, au, bW int32
	var jB, jC, jD, bX, jE, jF, dV, jG, dW, jH, jI, jJ, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, jK, jL, dX, jM, dY, dZ, d0, d1 int32
	var d2, d3, d4, d5, d6, d7, d8, jN, B, a6, y, n, a7, z, a8, a9 int32
	var ba, bY, bZ, jO, d9, jP, ea, jQ, jR, eb, b0, jS, jT, Q, ec, b1 int32
	var jU, jV, jW, bb, ed, ee, ef, jX, aH, jY, jZ, C, eg, j0, j1, j2 int32
	var j3, eh, ei, j4, ej, j5, ek, el, j6, j7, j8, j9, ka, kb, kc, kd int32
	var ke, kf, kg, em, kh, ki, kj, kk, en, kl, km, kn, eo, ep, eq, R int32
	var G, H, S, T, I, U, ko, kp, kq, kr, ks, kt, er, ku, b2 int32
	_, _, _, _, _, _ = fp, fX, hP, ij, ko, kq
	f = 0
	aI = m.G0
	e = aI + -64
	m.G0 = e
	*(*int32)(unsafe.Add(b, uint32(e)+60)) = f
	b3 = 1
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = b3
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	if uint32(aJ-9) <= 4294967291 {
		goto ad
	}
	aK = l0 + 48
	et = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+56)))
	if et != 6 {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(b, uint32(aK)))
	if b6 != 0 {
		aL = b6
		goto x
	}
	ev = *(*int32)(unsafe.Add(b, 12))
	b9 = ev
	ca = 0
af:
	aM = l0 - -64
	cb = 16
	ex = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+72)))
	if ex != 6 {
		goto ag
	}
	ce = *(*int32)(unsafe.Add(b, uint32(aM)))
	if ce != 0 {
		aN = ce
		goto y
	}
	ez = *(*int32)(unsafe.Add(b, 12))
	cg = ez
	ch = 0
ah:
	V = l0 + 80
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	if ci == 8 {
		goto ai
	}
	cq = ci
aj:
	if cq&255 == 6 {
		goto ak
	}
	bf = 3
	m.StepsLeft = a - 1
	cr = Fn710(m, V, bf)
	b = m.M
	a = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if cr == 0 {
		goto al
	}
	cs = cr
am:
	aR = 0
	l = cs
n:
	cu = l0 + 112
	ac = 9
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+120)))
	if cv == 7 {
		goto an
	}
	if cv != 1 {
		goto ao
	}
	J = 0
ap:
	if aJ == 5 {
		goto g
	}
	bg = l0 + 128
	eJ = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+136)))
	if eJ == 4 {
		goto aq
	}
	cw = 6
	m.StepsLeft = a - 1
	eL = Fn717(m, bg, aI+-4, cw)
	b = m.M
	a = m.StepsLeft
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL == 0 {
		bj = cw
		bk = bg
		bl = ac
		goto o
	}
ar:
	if uint32(aJ) < 7 {
		goto g
	}
	bh = l0 + 144
	eN = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+152)))
	if eN == 4 {
		goto as
	}
	cx = 7
	m.StepsLeft = a - 1
	eP = Fn717(m, bh, aI+-8, cx)
	b = m.M
	a = m.StepsLeft
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if eP == 0 {
		bj = cx
		bk = bh
		bl = ac
		goto o
	}
at:
	if aJ != 8 {
		goto g
	}
	aS = l0 + 160
	cy = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+168)))
	if cy != 6 {
		goto au
	}
	cB = *(*int32)(unsafe.Add(b, uint32(aS)))
	if cB == 0 {
		goto g
	}
	bi = cB
av:
	cC = *(*int32)(unsafe.Add(b, uint32(bi)+12))
	cD = bi + 16
	m.StepsLeft = a - 1
	eS = Fn24556(m, cD)
	b = m.M
	a = m.StepsLeft
	if cC != eS {
		goto aw
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	cE = 8
	m.StepsLeft = a - 1
	cF = Fn11832(m, cD, cC, cE)
	b = m.M
	a = m.StepsLeft
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if cF != 0 {
		q = cF
		K = l1 + cE
		goto z
	}
	ad = 0
	R = ad
	G = ad
	H = e
	S = ad
	T = ad
	I = ad
	U = l
f:
	m.StepsLeft = a - 1
	ko = Fn6331(m, R)
	b = m.M
	a = m.StepsLeft
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	kq = Fn6331(m, T)
	b = m.M
	a = m.StepsLeft
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if I != 0 {
		goto ax
	}
A:
	m.StepsLeft = a - 1
	Fn8248(m, S)
	b = m.M
	a = m.StepsLeft
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	er = 0
	if base.B2i32(G == er)|base.B2i32(U == er) != 0 {
		b2 = H
		goto B
	}
	m.StepsLeft = a - 1
	Fn7823(m, G)
	b = m.M
	a = m.StepsLeft
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	b2 = H
B:
	m.G0 = b2 - -64
	m.StepsLeft = a
	return
z:
	bm = 0
	m.StepsLeft = a - 1
	h = Fn11840(m, l0+96, bm, 9076941, bm, 4)
	b = m.M
	a = m.StepsLeft
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if h == 0 {
		goto ay
	}
	m.StepsLeft = a - 1
	g = Fn11830(m, aR, l, 3)
	b = m.M
	a = m.StepsLeft
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	if g == 0 {
		goto az
	}
	e0 = int32(*(*uint8)(unsafe.Add(b, uint32(e)+56)))
	bo = 0
	L = *(*int32)(unsafe.Add(b, uint32(e)+60))
	if base.B2i32(e0&1 == bo)|base.B2i32(L&64 == bo) == bo {
		goto aA
	}
	cH = ca + 16
	m.StepsLeft = a - 1
	D = Fn11844(m, cH, b9, 1, 8558653)
	b = m.M
	a = m.StepsLeft
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	if D == 0 {
		goto aB
	}
	cJ = ch + 16
	m.StepsLeft = a - 1
	N = Fn11844(m, cJ, cg, 2, 8416932)
	b = m.M
	a = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if N == 0 {
		goto aC
	}
	o = *(*int32)(unsafe.Add(b, uint32(e)+60))
	O = 0
	ae = 524334
	m.StepsLeft = a - 1
	k = Fn11969(m, O, O)
	b = m.M
	a = m.StepsLeft
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if k == 0 {
		av = D
		aw = g
		ax = k
		ay = e
		az = h
		aA = N
		aB = q
		aC = J
		aD = l
		aE = ae
		aF = K
		aG = L
		goto i
	}
	m.StepsLeft = a - 1
	e7 = Fn11958(m, k)
	b = m.M
	a = m.StepsLeft
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		av = D
		aw = g
		ax = k
		ay = e
		az = h
		aA = N
		aB = q
		aC = J
		aD = l
		aE = ae
		aF = K
		aG = L
		goto i
	}
	if o&524288 != 0 {
		goto aD
	}
aE:
	if h == 0 {
		ab = D
		am = g
		F = k
		an = e
		ao = h
		ap = N
		p = q
		aq = J
		ar = l
		dT = ae
		as = K
		at = L
		goto C
	}
	aT = 0
	fe = m.G0
	i = fe - 112
	m.G0 = i
	if k != 0 {
		goto aF
	}
	w = aT
aG:
	m.StepsLeft = a - 1
	ff = Fn8488(m, g, h)
	b = m.M
	a = m.StepsLeft
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	if ff == 0 {
		goto aH
	}
	m.StepsLeft = a - 1
	x = Fn11958(m, k)
	b = m.M
	a = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	if x == 0 {
		d = aT
		goto b
	}
	m.StepsLeft = a - 1
	c = Fn6604(m, 57379972)
	b = m.M
	a = m.StepsLeft
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if c == 0 {
		goto aI
	}
	cQ = -1
	m.StepsLeft = a - 1
	fp = Fn7937(m, g, cQ, cQ)
	b = m.M
	a = m.StepsLeft
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(b, uint32(g)+112))
	*(*int32)(unsafe.Add(b, uint32(g)+112)) = cR + 1
	if base.B2i32(0 < cR) == 0 {
		d = c
		goto b
	}
	cS = *(*int32)(unsafe.Add(b, uint32(h)+28))
	*(*int32)(unsafe.Add(b, uint32(h)+28)) = cS + 1
	if base.B2i32(0 < cS) == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(b, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(b, uint32(c)+44)) = w
	*(*int32)(unsafe.Add(b, uint32(c)+28)) = g
	m.StepsLeft = a - 1
	cT = Fn8451(m)
	b = m.M
	a = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	bs = 0
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = bs
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = bs
	*(*int32)(unsafe.Add(b, uint32(c)+36)) = cT
	if cT == bs {
		goto aK
	}
	if o&65536 != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = 1
	cW = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	fz = Fn11983(m, cW+4, g)
	b = m.M
	a = m.StepsLeft
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fz == 0 {
		d = c
		goto b
	}
	cX = cW
	cY = 0
aM:
	*(*int32)(unsafe.Add(b, uint32(cX))) = cY
	m.StepsLeft = a - 1
	fB = Fn8262(m, h, i+48)
	b = m.M
	a = m.StepsLeft
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB <= 0 {
		goto aN
	}
	fH = *(*int32)(unsafe.Add(b, uint32(i)+48))
	m.StepsLeft = a - 1
	fI = Fn6577(m, fH)
	b = m.M
	a = m.StepsLeft
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	E = Fn8039(m, fI)
	b = m.M
	a = m.StepsLeft
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if E == 0 {
		goto aO
	}
	fP = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn8049(m, fP, E)
	b = m.M
	a = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if cZ == 0 {
		goto aP
	}
	fR = *(*int32)(unsafe.Add(b, uint32(cZ)))
	c0 = fR
aQ:
	if c0 <= 0 {
		goto aR
	}
	X = 0
aS:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c1 = i + 108
	bt = 0
	bu = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if base.B2i32(bu == bt)|base.B2i32(X < bt) != 0 {
		bv = bt
		goto D
	}
	fS = *(*int32)(unsafe.Add(b, uint32(bu)))
	if fS <= X {
		bv = 0
		goto D
	}
	fT = *(*int32)(unsafe.Add(b, uint32(bu)+4))
	fU = *(*int32)(unsafe.Add(b, uint32(fT+X<<2)))
	bv = fU
D:
	if c1 != 0 {
		goto aT
	}
aU:
	c2 = i + 48
	fW = *(*int32)(unsafe.Add(b, uint32(i)+108))
	m.StepsLeft = a - 1
	fX = Fn6584(m, c2, 50, fW, 0)
	b = m.M
	a = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	fZ = Fn8595(m, E, c2)
	b = m.M
	a = m.StepsLeft
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ != 0 {
		bx = X
		goto E
	}
	bw = X + 1
	c3 = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if c3 == 0 {
		goto aV
	}
	f1 = *(*int32)(unsafe.Add(b, uint32(c3)))
	c4 = f1
aW:
	if bw < c4 {
		X = bw
		goto aS
	}
	bx = bw
E:
	c5 = *(*int32)(unsafe.Add(b, uint32(x)+4))
	if c5 == 0 {
		goto aX
	}
	f2 = *(*int32)(unsafe.Add(b, uint32(c5)))
	c6 = f2
aY:
	if c6 != bx {
		goto F
	}
	m.StepsLeft = a - 1
	aU = Fn6604(m, 57184896)
	b = m.M
	a = m.StepsLeft
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if aU == 0 {
		goto aZ
	}
	m.StepsLeft = a - 1
	Fn8049(m, aU, E)
	b = m.M
	a = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(b, uint32(x)+4))
	m.StepsLeft = a - 1
	f9 = Fn6277(m, f8, aU)
	b = m.M
	a = m.StepsLeft
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 != 0 {
		goto F
	}
	m.StepsLeft = a - 1
	Fn8045(m, aU)
	b = m.M
	a = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	c8 = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524303, c8, c8)
	b = m.M
	a = m.StepsLeft
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	d = c
b:
	m.StepsLeft = a - 1
	Fn6656(m, d, 57379972)
	b = m.M
	a = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	bV = aT
G:
	m.G0 = i + 112
	if bV != 0 {
		ab = D
		am = g
		F = k
		an = e
		ao = h
		ap = N
		p = q
		aq = J
		ar = l
		dT = ae
		as = K
		at = L
		goto C
	}
	av = D
	aw = g
	ax = k
	ay = e
	az = h
	aA = N
	aB = q
	aC = J
	aD = l
	aE = 99
	aF = K
	aG = L
i:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8412865)
	b = m.M
	a = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	dX = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, aE, dX, dX)
	b = m.M
	a = m.StepsLeft
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	dY = av
	dZ = aw
	d0 = ax
	d1 = ay
	d2 = az
	d3 = aA
	d4 = aB
	d5 = aC
	d6 = aD
	d7 = aF
	d8 = aG
a0:
	m.StepsLeft = a - 1
	Fn11965(m, d0)
	b = m.M
	a = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	B = dY
	a6 = dZ
	y = 0
	n = d1
	a7 = d2
	z = d3
	a8 = d4
	a9 = d5
	ba = d6
	bY = d7
	bZ = d8
H:
	if y == 0 {
		goto a1
	}
	ea = 0
	m.StepsLeft = a - 1
	jQ = Fn6345(m, B, 1, ea, ea)
	b = m.M
	a = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	if jQ != 0 {
		goto d
	}
	eb = *(*int32)(unsafe.Add(b, uint32(n)+56))
	if base.B2i32(a9 == 0)|base.B2i32(eb != 1) != 0 {
		ek = eb
		goto I
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(a9)))
	jS = *(*int32)(unsafe.Add(b, uint32(b0)+20))
	jT = *(*int32)(unsafe.Add(b, uint32(b0)+16))
	Q = jT
	ec = 0
	b1 = jS
a2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b1 == 0 {
		goto a3
	}
	jV = int32(*(*uint8)(unsafe.Add(b, uint32(b0)+8)))
	if jV&4 != 0 {
		goto a4
	}
	jW = *(*int32)(unsafe.Add(b, uint32(Q)+20))
	bb = jW
	ed = Q + 24
a5:
	ee = int32(*(*uint8)(unsafe.Add(b, uint32(Q)+8)))
	if ee != 6 {
		goto a6
	}
	aH = *(*int32)(unsafe.Add(b, uint32(Q)))
	jY = int32(*(*uint8)(unsafe.Add(b, uint32(aH)+4)))
	if jY&64 != 0 {
		C = aH
		goto J
	}
	jZ = *(*int32)(unsafe.Add(b, uint32(aH)))
	*(*int32)(unsafe.Add(b, uint32(aH))) = jZ + 1
	C = aH
J:
	if bb != 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(b, uint32(n)+32)) = C + 16
	m.StepsLeft = a - 1
	j2 = Fn6358(m, z, 9048617, n+32)
	b = m.M
	a = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	eh = j2
a8:
	ei = *(*int32)(unsafe.Add(b, uint32(C)+4))
	if ei&64 != 0 {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(b, uint32(C)))
	ej = j4 - 1
	*(*int32)(unsafe.Add(b, uint32(C))) = ej
	if ej != 0 {
		goto p
	}
	if ei&128 != 0 {
		goto a9
	}
	m.StepsLeft = a - 1
	Fn4986(m, C)
	b = m.M
	a = m.StepsLeft
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
p:
	if eh < 0 {
		goto d
	}
ba:
	Q = ed
	ec = bb
	b1 = b1 - 1
	goto a2
g:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 2
	q = 0
	K = l1 + 8
	goto z
c:
	m.StepsLeft = a - 1
	Fn693(m, v, s, t, r, u)
	b = m.M
	a = m.StepsLeft
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	b2 = e
	goto B
o:
	r = 0
	s = bj
	t = f
	u = bk
	v = bl
	goto c
ad:
	m.StepsLeft = a - 1
	Fn692(m, 5, 8)
	b = m.M
	a = m.StepsLeft
	es = m.ExcPending
	if es == 0 {
		bj = f
		bk = f
		bl = b3
		goto o
	}
a:
	m.StepsLeft = a
	return
x:
	b7 = 16
	b8 = *(*int32)(unsafe.Add(b, uint32(aL)+12))
	m.StepsLeft = a - 1
	ew = Fn24556(m, aL+b7)
	b = m.M
	a = m.StepsLeft
	if b8 == ew {
		b9 = b8
		ca = aL
		goto af
	}
	r = b7
	s = 1
	t = f
	u = aK
	v = 9
	goto c
ae:
	b4 = 1
	m.StepsLeft = a - 1
	b5 = Fn710(m, aK, b4)
	b = m.M
	a = m.StepsLeft
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if b5 != 0 {
		aL = b5
		goto x
	}
	r = 16
	s = b4
	t = f
	u = aK
	v = 9
	goto c
y:
	cf = *(*int32)(unsafe.Add(b, uint32(aN)+12))
	m.StepsLeft = a - 1
	eA = Fn24556(m, aN+16)
	b = m.M
	a = m.StepsLeft
	if cf == eA {
		cg = cf
		ch = aN
		goto ah
	}
	r = cb
	s = 2
	t = f
	u = aM
	v = 9
	goto c
ag:
	cc = 2
	m.StepsLeft = a - 1
	cd = Fn710(m, aM, cc)
	b = m.M
	a = m.StepsLeft
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if cd != 0 {
		aN = cd
		goto y
	}
	r = cb
	s = cc
	t = f
	u = aM
	v = 9
	goto c
al:
	ct = *(*int32)(unsafe.Add(b, _consts[18]))
	if ct == 0 {
		goto bb
	}
	eI = *(*int32)(unsafe.Add(b, uint32(ct)+4))
	r = 0
	s = bf
	t = eI + 16
	u = V
	v = 5
	goto c
ai:
	bc = *(*int32)(unsafe.Add(b, uint32(V)))
	W = *(*int32)(unsafe.Add(b, _consts[18]))
	if W == 0 {
		aR = bc
		l = f
		goto n
	}
	aO = *(*int32)(unsafe.Add(b, uint32(bc)+16))
	if aO == W {
		aR = bc
		l = f
		goto n
	}
	eB = int32(*(*uint8)(unsafe.Add(b, uint32(W)+16)))
	if eB&1 != 0 {
		goto bc
	}
	cn = aO
bd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aP = *(*int32)(unsafe.Add(b, uint32(cn)+8))
	co = base.B2i32(aP == W)
	if aP == W {
		aQ = co
		goto q
	}
	if aP != 0 {
		cn = aP
		goto bd
	}
	aQ = co
q:
	cp = aQ
be:
	if cp != 0 {
		goto bf
	}
	eF = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+88)))
	cq = eF
	goto aj
bc:
	cj = *(*int32)(unsafe.Add(b, uint32(aO)+272))
	if cj == 0 {
		goto bg
	}
	ck = cj + 1
	bd = 0
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = ck - 1
	cl = 0
	cm = base.B2i32(be != cl)
	if be == cl {
		aQ = cm
		goto q
	}
	eC = *(*int32)(unsafe.Add(b, uint32(aO)+288))
	eD = *(*int32)(unsafe.Add(b, uint32(eC+bd)))
	if eD != W {
		ck = be
		bd = bd + 4
		goto bh
	}
	aQ = cm
	goto q
bg:
	cp = 0
	goto be
bf:
	eE = *(*int32)(unsafe.Add(b, uint32(V)))
	aR = eE
	l = f
	goto n
ak:
	eG = *(*int32)(unsafe.Add(b, uint32(V)))
	cs = eG
	goto am
bb:
	r = 34
	s = bf
	t = f
	u = V
	v = 9
	goto c
an:
	J = cu
	goto ap
ao:
	r = 7
	s = 5
	t = f
	u = cu
	v = ac
	goto c
aq:
	eK = *(*int32)(unsafe.Add(b, uint32(bg)))
	*(*int32)(unsafe.Add(b, uint32(e)+60)) = eK
	goto ar
as:
	eO = *(*int32)(unsafe.Add(b, uint32(bh)))
	*(*int32)(unsafe.Add(b, uint32(e)+56)) = eO
	goto at
au:
	if cy == 1 {
		goto g
	}
	cz = 8
	m.StepsLeft = a - 1
	cA = Fn710(m, aS, cz)
	b = m.M
	a = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if cA != 0 {
		bi = cA
		goto av
	}
	r = 17
	s = cz
	t = f
	u = aS
	v = ac
	goto c
aw:
	r = 17
	s = 8
	t = f
	u = aS
	v = ac
	goto c
K:
	eq = 0
	R = eq
	G = eo
	H = e
	S = ep
	T = eq
	I = q
	U = l
	goto f
L:
	eo = bm
	ep = 0
	goto K
ay:
	eW = *(*int32)(unsafe.Add(b, _consts[19]))
	if eW != 0 {
		goto L
	}
	cG = 0
	m.StepsLeft = a - 1
	Fn24281(m, cG, 2, 8404576, cG)
	b = m.M
	a = m.StepsLeft
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto L
az:
	bn = 0
	m.StepsLeft = a - 1
	Fn24281(m, bn, 2, 8757783, bn)
	b = m.M
	a = m.StepsLeft
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	eo = bn
	ep = h
	goto K
aA:
	bp = 0
	m.StepsLeft = a - 1
	Fn24281(m, bp, 2, 8655951, bp)
	b = m.M
	a = m.StepsLeft
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	R = bp
	G = g
	H = e
	S = h
	T = 0
	I = q
	U = l
	goto f
aB:
	*(*int32)(unsafe.Add(b, uint32(e))) = cH
	cI = 0
	m.StepsLeft = a - 1
	Fn24281(m, cI, 2, 9026017, e)
	b = m.M
	a = m.StepsLeft
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	R = cI
	G = g
	H = e
	S = h
	T = 0
	I = q
	U = l
	goto f
aC:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = cJ
	cK = 0
	m.StepsLeft = a - 1
	Fn24281(m, cK, 2, 9025987, aI+-48)
	b = m.M
	a = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	R = D
	G = g
	H = e
	S = h
	T = cK
	I = q
	U = l
	goto f
aD:
	m.StepsLeft = a - 1
	cL = Fn6575(m, 787)
	b = m.M
	a = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	bq = Fn11975(m, k)
	b = m.M
	a = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if bq == 0 {
		br = O
		goto M
	}
	if cL != 0 {
		goto bi
	}
bj:
	br = 1
M:
	if br == 0 {
		av = D
		aw = g
		ax = k
		ay = e
		az = h
		aA = N
		aB = q
		aC = J
		aD = l
		aE = ae
		aF = K
		aG = L
		goto i
	}
	goto aE
bi:
	m.StepsLeft = a - 1
	cM = Fn6558(m, cL)
	b = m.M
	a = m.StepsLeft
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if cM == 0 {
		br = O
		goto M
	}
	fc = *(*int32)(unsafe.Add(b, uint32(bq)))
	m.StepsLeft = a - 1
	Fn6565(m, fc)
	b = m.M
	a = m.StepsLeft
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(bq))) = cM
	goto bj
C:
	if p == 0 {
		goto bk
	}
	jA = *(*int32)(unsafe.Add(b, uint32(p)))
	dU = jA
bl:
	if 0 < dU {
		goto bm
	}
bn:
	if o&64 == 0 {
		goto bo
	}
bp:
	if o&20480 != 0 {
		B = ab
		a6 = am
		y = F
		n = an
		a7 = ao
		z = ap
		a8 = p
		a9 = aq
		ba = ar
		bY = as
		bZ = at
		goto H
	}
	m.StepsLeft = a - 1
	jI = Fn11949(m, F, ab, o)
	b = m.M
	a = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI != 0 {
		B = ab
		a6 = am
		y = F
		n = an
		a7 = ao
		z = ap
		a8 = p
		a9 = aq
		ba = ar
		bY = as
		bZ = at
		goto H
	}
	dY = ab
	dZ = am
	d0 = F
	d1 = an
	d2 = ao
	d3 = ap
	d4 = p
	d5 = aq
	d6 = ar
	d7 = as
	d8 = at
	goto a0
aF:
	w = k + 8
	goto aG
aH:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cN = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 136, cN, cN)
	b = m.M
	a = m.StepsLeft
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	bV = aT
	goto G
aI:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cO = 0
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, cO, 8546581)
	b = m.M
	a = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cP = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524301, cP, cP)
	b = m.M
	a = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	d = cO
	goto b
aJ:
	m.StepsLeft = a - 1
	Fn7823(m, g)
	b = m.M
	a = m.StepsLeft
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	d = c
	goto b
aK:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	cU = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524294, cU, cU)
	b = m.M
	a = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	d = c
	goto b
aL:
	*(*int32)(unsafe.Add(b, uint32(c))) = 3
	fw = *(*int32)(unsafe.Add(b, uint32(x)))
	if fw <= 2 {
		goto bq
	}
br:
	cV = *(*int32)(unsafe.Add(b, uint32(c)+4))
	m.StepsLeft = a - 1
	fx = Fn11984(m, cV+4, g)
	b = m.M
	a = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx == 0 {
		d = c
		goto b
	}
	cX = cV
	cY = 1
	goto aM
bq:
	*(*int32)(unsafe.Add(b, uint32(x))) = 3
	goto br
aN:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	fF = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(i))) = fF
	m.StepsLeft = a - 1
	Fn11757(m, 46, 128, 8797452, i)
	b = m.M
	a = m.StepsLeft
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	d = c
	goto b
aO:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(b, uint32(i)+48))
	*(*int32)(unsafe.Add(b, uint32(i)+16)) = fN
	m.StepsLeft = a - 1
	Fn11757(m, 46, 128, 8797464, i+16)
	b = m.M
	a = m.StepsLeft
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	d = c
	goto b
aP:
	c0 = -1
	goto aQ
aR:
	bx = 0
	goto E
aT:
	fV = *(*int32)(unsafe.Add(b, uint32(bv)))
	*(*int32)(unsafe.Add(b, uint32(c1))) = fV
	goto aU
aV:
	c4 = -1
	goto aW
F:
	c9 = o & 262144
	if c9 != 0 {
		goto N
	}
	m.StepsLeft = a - 1
	gf = Fn11959(m, c, 0)
	b = m.M
	a = m.StepsLeft
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf != 0 {
		goto N
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(i)+32)) = gj
	m.StepsLeft = a - 1
	Fn11757(m, 46, 195, 8797452, i+32)
	b = m.M
	a = m.StepsLeft
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	d = c
	goto b
aX:
	c6 = -1
	goto aY
aZ:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	c7 = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524301, c7, c7)
	b = m.M
	a = m.StepsLeft
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	d = c
	goto b
N:
	da = o & 256
	if da != 0 {
		goto j
	}
	gl = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if gl != 0 {
		goto O
	}
	m.StepsLeft = a - 1
	db = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = db
	if db != 0 {
		goto O
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	dc = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524303, dc, dc)
	b = m.M
	a = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	d = c
	goto b
j:
	if o&2 != 0 {
		goto P
	}
	m.StepsLeft = a - 1
	i7 = Fn11978(m, k, g)
	b = m.M
	a = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if i7 != 0 {
		goto P
	}
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	dK = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524334, dK, dK)
	b = m.M
	a = m.StepsLeft
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	d = c
	goto b
O:
	if o&512 == 0 {
		goto bs
	}
bt:
	if o&4194304 != 0 {
		goto bu
	}
bv:
	if o&1048576 == 0 {
		goto bw
	}
	m.StepsLeft = a - 1
	hy = Fn8595(m, E, 8965531)
	b = m.M
	a = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	if hy == 0 {
		goto bx
	}
	bJ = 524342
	m.StepsLeft = a - 1
	Z = Fn6604(m, 57383644)
	b = m.M
	a = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if Z == 0 {
		aY = 0
		aZ = bJ
		goto r
	}
	hB = *(*int32)(unsafe.Add(b, uint32(Z)))
	if hB != 0 {
		goto Q
	}
	m.StepsLeft = a - 1
	dq = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(Z))) = dq
	if dq != 0 {
		goto Q
	}
	aY = 0
	aZ = 524303
r:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8450385)
	b = m.M
	a = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	dr = 0
	m.StepsLeft = a - 1
	Fn11757(m, 54, aZ, dr, dr)
	b = m.M
	a = m.StepsLeft
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11927(m, Z)
	b = m.M
	a = m.StepsLeft
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11925(m, aY)
	b = m.M
	a = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	af = 0
by:
	if af == 0 {
		d = c
		goto b
	}
	hM = m.G0
	a0 = hM - 16
	m.G0 = a0
	m.StepsLeft = a - 1
	bK = Fn11926(m, af, 0)
	b = m.M
	a = m.StepsLeft
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if bK <= 0 {
		a1 = O
		goto s
	}
	m.StepsLeft = a - 1
	ag = Fn11759(m, bK, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if ag == 0 {
		a1 = O
		goto s
	}
	*(*int32)(unsafe.Add(b, uint32(a0)+12)) = ag
	m.StepsLeft = a - 1
	hP = Fn11926(m, af, a0+12)
	b = m.M
	a = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ah = Fn6433(m)
	b = m.M
	a = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	if ah != 0 {
		goto bz
	}
bA:
	m.StepsLeft = a - 1
	Fn6434(m, ah)
	b = m.M
	a = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, ag, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	a1 = O
s:
	m.G0 = a0 + 16
	m.StepsLeft = a - 1
	Fn11927(m, af)
	b = m.M
	a = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	dv = a1
bB:
	if dv == 0 {
		d = c
		goto b
	}
bw:
	if o&32768 == 0 {
		goto j
	}
	dw = 0
	iv = *(*int32)(unsafe.Add(b, uint32(k)))
	m.StepsLeft = a - 1
	iw = Fn6585(m, iv)
	b = m.M
	a = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if iw != 22 {
		goto bC
	}
	dy = *(*int32)(unsafe.Add(b, uint32(k)+4))
	if dy == 0 {
		A = dw
		goto R
	}
	iB = *(*int32)(unsafe.Add(b, uint32(dy)+20))
	A = iB
R:
	if A == 0 {
		goto bD
	}
	iC = *(*int32)(unsafe.Add(b, uint32(A)))
	dz = iC
bE:
	if 0 < dz {
		goto bF
	}
bG:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8429867)
	b = m.M
	a = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	dJ = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 131, dJ, dJ)
	b = m.M
	a = m.StepsLeft
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	bR = 0
S:
	if bR == 0 {
		d = c
		goto b
	}
	i0 = *(*int32)(unsafe.Add(b, uint32(k)+4))
	i1 = *(*int32)(unsafe.Add(b, uint32(i0)+8))
	i2 = *(*int32)(unsafe.Add(b, uint32(i1)))
	m.StepsLeft = a - 1
	i3 = Fn11936(m, c, 50, 6, i2, -1)
	b = m.M
	a = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if i3 <= 0 {
		d = c
		goto b
	}
	if o&278528 != 0 {
		goto j
	}
	m.StepsLeft = a - 1
	i5 = Fn11960(m, c)
	b = m.M
	a = m.StepsLeft
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	if i5 == 0 {
		d = c
		goto b
	}
	goto j
bx:
	dt = 524342
	m.StepsLeft = a - 1
	a2 = Fn6604(m, 57383720)
	b = m.M
	a = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	if a2 == 0 {
		goto bH
	}
	m.StepsLeft = a - 1
	bL = Fn11933(m, E, g)
	b = m.M
	a = m.StepsLeft
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if bL == 0 {
		goto bI
	}
	h7 = *(*int32)(unsafe.Add(b, uint32(a2)))
	m.StepsLeft = a - 1
	h8 = Fn6277(m, h7, bL)
	b = m.M
	a = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	if h8 == 0 {
		goto bJ
	}
	ai = a2
bK:
	if ai == 0 {
		d = c
		goto b
	}
	a3 = 0
	ig = m.G0
	a4 = ig - 16
	m.G0 = a4
	m.StepsLeft = a - 1
	bO = Fn11930(m, ai, a3)
	b = m.M
	a = m.StepsLeft
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	if bO <= 0 {
		a5 = a3
		goto t
	}
	m.StepsLeft = a - 1
	aj = Fn11759(m, bO, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if aj == 0 {
		a5 = a3
		goto t
	}
	*(*int32)(unsafe.Add(b, uint32(a4)+12)) = aj
	m.StepsLeft = a - 1
	ij = Fn11930(m, ai, a4+12)
	b = m.M
	a = m.StepsLeft
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ak = Fn6433(m)
	b = m.M
	a = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	if ak != 0 {
		goto bL
	}
bM:
	m.StepsLeft = a - 1
	Fn6434(m, ak)
	b = m.M
	a = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11763(m, aj, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	a5 = a3
t:
	m.G0 = a4 + 16
	m.StepsLeft = a - 1
	Fn11931(m, ai)
	b = m.M
	a = m.StepsLeft
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	dv = a5
	goto bB
T:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	ds = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524334, ds, ds)
	b = m.M
	a = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	d = c
	goto b
bN:
	m.StepsLeft = a - 1
	Fn6280(m, bI, 7681)
	b = m.M
	a = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	goto T
bs:
	*(*int32)(unsafe.Add(b, uint32(i)+48)) = 0
	j = i + 48
	m.StepsLeft = a - 1
	gr = Fn6577(m, 427)
	b = m.M
	a = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gt = Fn8036(m, gr)
	b = m.M
	a = m.StepsLeft
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt == 0 {
		goto U
	}
	m.StepsLeft = a - 1
	by = Fn8047(m, 427, -1, 0)
	b = m.M
	a = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if by == 0 {
		goto h
	}
	dd = *(*int32)(unsafe.Add(b, uint32(j)))
	if dd == 0 {
		goto bO
	}
	de = dd
bP:
	m.StepsLeft = a - 1
	gx = Fn6277(m, de, by)
	b = m.M
	a = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if gx != 0 {
		goto U
	}
bQ:
	m.StepsLeft = a - 1
	Fn8045(m, by)
	b = m.M
	a = m.StepsLeft
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	aW = 0
u:
	bI = *(*int32)(unsafe.Add(b, uint32(i)+48))
	if aW == 0 {
		goto bN
	}
	dn = 0
	hq = m.G0
	Y = hq - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(b, uint32(Y)+12)) = dn
	m.StepsLeft = a - 1
	do = Fn6599(m, bI, Y+12, 57184968)
	b = m.M
	a = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if 0 < do {
		goto bR
	}
	dp = dn
bS:
	m.G0 = Y + 16
	m.StepsLeft = a - 1
	Fn6280(m, bI, 7681)
	b = m.M
	a = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	if dp == 0 {
		goto T
	}
	goto bt
k:
	m.StepsLeft = a - 1
	Fn8045(m, aV)
	b = m.M
	a = m.StepsLeft
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	aW = 0
	goto u
h:
	m.StepsLeft = a - 1
	Fn6434(m, 0)
	b = m.M
	a = m.StepsLeft
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	aW = 0
	goto u
U:
	m.StepsLeft = a - 1
	gA = Fn11961(m, j, 982)
	b = m.M
	a = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	if gA == 0 {
		P = f
		goto e
	}
	m.StepsLeft = a - 1
	gC = Fn11961(m, j, 983)
	b = m.M
	a = m.StepsLeft
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if gC == 0 {
		P = f
		goto e
	}
	m.StepsLeft = a - 1
	gE = Fn11961(m, j, 809)
	b = m.M
	a = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if gE == 0 {
		P = f
		goto e
	}
	m.StepsLeft = a - 1
	gG = Fn6577(m, 813)
	b = m.M
	a = m.StepsLeft
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gI = Fn8036(m, gG)
	b = m.M
	a = m.StepsLeft
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	if gI == 0 {
		goto V
	}
	m.StepsLeft = a - 1
	bA = Fn8047(m, 813, -1, 0)
	b = m.M
	a = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if bA == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(b, uint32(j)))
	if df == 0 {
		goto bT
	}
	dg = df
bU:
	m.StepsLeft = a - 1
	gM = Fn6277(m, dg, bA)
	b = m.M
	a = m.StepsLeft
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM != 0 {
		goto V
	}
bV:
	aV = bA
	goto k
bO:
	m.StepsLeft = a - 1
	bz = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = bz
	if bz == 0 {
		goto bQ
	}
	de = bz
	goto bP
e:
	aW = P
	goto u
V:
	m.StepsLeft = a - 1
	gO = Fn6577(m, 423)
	b = m.M
	a = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gQ = Fn8036(m, gO)
	b = m.M
	a = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	if gQ == 0 {
		goto W
	}
	m.StepsLeft = a - 1
	bC = Fn8047(m, 423, -1, 0)
	b = m.M
	a = m.StepsLeft
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	if bC == 0 {
		goto h
	}
	dh = *(*int32)(unsafe.Add(b, uint32(j)))
	if dh == 0 {
		goto bW
	}
	di = dh
bX:
	m.StepsLeft = a - 1
	gU = Fn6277(m, di, bC)
	b = m.M
	a = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if gU != 0 {
		goto W
	}
bY:
	aV = bC
	goto k
bT:
	m.StepsLeft = a - 1
	bB = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = bB
	if bB == 0 {
		goto bV
	}
	dg = bB
	goto bU
W:
	m.StepsLeft = a - 1
	gW = Fn6577(m, 419)
	b = m.M
	a = m.StepsLeft
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	gY = Fn8036(m, gW)
	b = m.M
	a = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY == 0 {
		goto X
	}
	m.StepsLeft = a - 1
	bE = Fn8047(m, 419, -1, 0)
	b = m.M
	a = m.StepsLeft
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if bE == 0 {
		goto h
	}
	dj = *(*int32)(unsafe.Add(b, uint32(j)))
	if dj == 0 {
		goto bZ
	}
	dk = dj
b0:
	m.StepsLeft = a - 1
	g2 = Fn6277(m, dk, bE)
	b = m.M
	a = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	if g2 != 0 {
		goto X
	}
b1:
	aV = bE
	goto k
bW:
	m.StepsLeft = a - 1
	bD = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = bD
	if bD == 0 {
		goto bY
	}
	di = bD
	goto bX
X:
	m.StepsLeft = a - 1
	g4 = Fn6577(m, 44)
	b = m.M
	a = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	g6 = Fn8036(m, g4)
	b = m.M
	a = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	if g6 == 0 {
		goto Y
	}
	m.StepsLeft = a - 1
	bG = Fn8047(m, 44, -1, 0)
	b = m.M
	a = m.StepsLeft
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	if bG == 0 {
		goto h
	}
	dl = *(*int32)(unsafe.Add(b, uint32(j)))
	if dl == 0 {
		goto b2
	}
	dm = dl
b3:
	m.StepsLeft = a - 1
	ha = Fn6277(m, dm, bG)
	b = m.M
	a = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	if ha != 0 {
		goto Y
	}
b4:
	aV = bG
	goto k
bZ:
	m.StepsLeft = a - 1
	bF = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = bF
	if bF == 0 {
		goto b1
	}
	dk = bF
	goto b0
Y:
	m.StepsLeft = a - 1
	hc = Fn6577(m, 37)
	b = m.M
	a = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	he = Fn8036(m, hc)
	b = m.M
	a = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if he != 0 {
		goto b5
	}
b6:
	m.StepsLeft = a - 1
	hi = Fn11963(m, j, 37, 64)
	b = m.M
	a = m.StepsLeft
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if hi == 0 {
		P = f
		goto e
	}
	m.StepsLeft = a - 1
	hk = Fn11963(m, j, 31, -1)
	b = m.M
	a = m.StepsLeft
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		P = f
		goto e
	}
	m.StepsLeft = a - 1
	hm = Fn11963(m, j, 37, 40)
	b = m.M
	a = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	P = hm
	goto e
b2:
	m.StepsLeft = a - 1
	bH = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = bH
	if bH == 0 {
		goto b4
	}
	dm = bH
	goto b3
b5:
	m.StepsLeft = a - 1
	hg = Fn11962(m, j, 37, 128)
	b = m.M
	a = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if hg == 0 {
		P = f
		goto e
	}
	goto b6
bR:
	hs = *(*int32)(unsafe.Add(b, uint32(Y)+12))
	m.StepsLeft = a - 1
	ht = Fn11936(m, c, 167, 16, hs, do)
	b = m.M
	a = m.StepsLeft
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	hv = *(*int32)(unsafe.Add(b, uint32(Y)+12))
	m.StepsLeft = a - 1
	Fn11763(m, hv, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	dp = ht
	goto bS
bu:
	*(*int32)(unsafe.Add(b, uint32(c)+48)) = 1
	goto bv
Q:
	m.StepsLeft = a - 1
	aX = Fn11932(m, g)
	b = m.M
	a = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if aX == 0 {
		aY = aX
		aZ = bJ
		goto r
	}
	hE = *(*int32)(unsafe.Add(b, uint32(Z)))
	m.StepsLeft = a - 1
	hF = Fn6277(m, hE, aX)
	b = m.M
	a = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if hF == 0 {
		aY = aX
		aZ = bJ
		goto r
	}
	af = Z
	goto by
b7:
	m.StepsLeft = a - 1
	Fn11763(m, ag, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	hX = Fn11936(m, c, 223, 16, ah, -1)
	b = m.M
	a = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6434(m, ah)
	b = m.M
	a = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	a1 = hX
	goto s
bz:
	m.StepsLeft = a - 1
	hS = Fn6431(m, ah, ag, bK)
	b = m.M
	a = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	if hS != 0 {
		goto b7
	}
	goto bA
v:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8450437)
	b = m.M
	a = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	du = 0
	m.StepsLeft = a - 1
	Fn11757(m, 54, bN, du, du)
	b = m.M
	a = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11931(m, a2)
	b = m.M
	a = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11929(m, bM)
	b = m.M
	a = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ai = 0
	goto bK
bH:
	bM = 0
	bN = dt
	goto v
bI:
	bM = 0
	bN = dt
	goto v
bJ:
	bM = bL
	bN = 524303
	goto v
b8:
	m.StepsLeft = a - 1
	Fn11763(m, aj, 9076941, 0)
	b = m.M
	a = m.StepsLeft
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	ir = Fn11936(m, c, 1086, 16, ak, -1)
	b = m.M
	a = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn6434(m, ak)
	b = m.M
	a = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	a5 = ir
	goto t
bL:
	m.StepsLeft = a - 1
	im = Fn6431(m, ak, aj, bO)
	b = m.M
	a = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	if im != 0 {
		goto b8
	}
	goto bM
bC:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8776597)
	b = m.M
	a = m.StepsLeft
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	dx = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 108, dx, dx)
	b = m.M
	a = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	A = dw
	goto R
bD:
	dz = -1
	goto bE
bF:
	al = 0
b9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bP = 0
	if base.B2i32(A == bP)|base.B2i32(al < bP) != 0 {
		aa = bP
		goto Z
	}
	iD = *(*int32)(unsafe.Add(b, uint32(A)))
	if iD <= al {
		aa = 0
		goto Z
	}
	iE = *(*int32)(unsafe.Add(b, uint32(A)+4))
	iF = *(*int32)(unsafe.Add(b, uint32(iE+al<<2)))
	aa = iF
Z:
	if aa == c {
		goto w
	}
	iG = *(*int32)(unsafe.Add(b, uint32(aa)+12))
	m.StepsLeft = a - 1
	iH = Fn6281(m, iG)
	b = m.M
	a = m.StepsLeft
	if iH < 0 {
		goto w
	}
	iI = *(*int32)(unsafe.Add(b, uint32(c)+8))
	dA = *(*int32)(unsafe.Add(b, uint32(iI)))
	iJ = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	dB = *(*int32)(unsafe.Add(b, uint32(iJ)))
	bQ = *(*int32)(unsafe.Add(b, uint32(dA)+12))
	iK = *(*int32)(unsafe.Add(b, uint32(dB)+12))
	dC = bQ - iK
	if dC != 0 {
		goto ca
	}
	if bQ == 0 {
		goto cb
	}
	iL = *(*int32)(unsafe.Add(b, uint32(dA)+16))
	iM = *(*int32)(unsafe.Add(b, uint32(dB)+16))
	m.StepsLeft = a - 1
	iN = Fn24543(m, iL, iM, bQ)
	b = m.M
	a = m.StepsLeft
	dD = iN
cc:
	dE = dD
cd:
	if dE != 0 {
		goto w
	}
	m.StepsLeft = a - 1
	iO = Fn6575(m, 51)
	b = m.M
	a = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	dF = Fn11937(m, aa, iO, 4)
	b = m.M
	a = m.StepsLeft
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if dF == 0 {
		goto ce
	}
	m.StepsLeft = a - 1
	iU = Fn11936(m, c, 51, 4, dF, -1)
	b = m.M
	a = m.StepsLeft
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	bR = base.B2i32(iU != 0)
	goto S
w:
	dH = al + 1
	if A == 0 {
		goto cf
	}
	iW = *(*int32)(unsafe.Add(b, uint32(A)))
	dI = iW
cg:
	if dH < dI {
		al = dH
		goto b9
	}
	goto bG
ca:
	dD = dC
	goto cc
cb:
	dE = 0
	goto cd
ce:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8429867)
	b = m.M
	a = m.StepsLeft
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	dG = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 114, dG, dG)
	b = m.M
	a = m.StepsLeft
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	bR = 0
	goto S
cf:
	dI = -1
	goto cg
P:
	if c9 == 0 {
		goto aa
	}
	bS = c + 40
	if da != 0 {
		goto ch
	}
	jl = *(*int32)(unsafe.Add(b, uint32(c)+36))
	m.StepsLeft = a - 1
	jm = Fn8596(m, E)
	b = m.M
	a = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	if w == 0 {
		goto ci
	}
	jo = *(*int32)(unsafe.Add(b, uint32(w)))
	dN = jo
cj:
	if w == 0 {
		goto ck
	}
	jp = *(*int32)(unsafe.Add(b, uint32(w)+4))
	dO = jp
cl:
	m.StepsLeft = a - 1
	jq = Fn7609(m, jl, bS, jm, dN, dO, h)
	b = m.M
	a = m.StepsLeft
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	if jq <= 0 {
		goto cm
	}
	dP = *(*int32)(unsafe.Add(b, uint32(c)+36))
	js = *(*int32)(unsafe.Add(b, uint32(dP)+12))
	*(*int32)(unsafe.Add(b, uint32(dP)+12)) = js | 1024
aa:
	dQ = *(*int32)(unsafe.Add(b, uint32(x)+20))
	if dQ == 0 {
		goto cn
	}
	dR = dQ
co:
	m.StepsLeft = a - 1
	ju = Fn6277(m, dR, c)
	b = m.M
	a = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if ju == 0 {
		goto ab
	}
	bV = c
	goto G
ch:
	if w == 0 {
		goto cp
	}
	jc = *(*int32)(unsafe.Add(b, uint32(w)))
	dL = jc
cq:
	jd = *(*int32)(unsafe.Add(b, uint32(c)+32))
	if w == 0 {
		goto cr
	}
	je = *(*int32)(unsafe.Add(b, uint32(w)+4))
	dM = je
cs:
	m.StepsLeft = a - 1
	bT = Fn8428(m, dL, jd, dM)
	b = m.M
	a = m.StepsLeft
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c)+40)) = bT
	if bT == 0 {
		d = c
		goto b
	}
	m.StepsLeft = a - 1
	jg = Fn7602(m, bT)
	b = m.M
	a = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg <= 0 {
		d = c
		goto b
	}
	ji = *(*int32)(unsafe.Add(b, uint32(bS)))
	m.StepsLeft = a - 1
	jj = Fn8443(m, ji, E)
	b = m.M
	a = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	if 0 < jj {
		goto aa
	}
	d = c
	goto b
cp:
	dL = 0
	goto cq
cr:
	dM = 0
	goto cs
ci:
	dN = 0
	goto cj
ck:
	dO = 0
	goto cl
cm:
	*(*int32)(unsafe.Add(b, uint32(bS))) = 0
	d = c
	goto b
ab:
	m.StepsLeft = a - 1
	Fn11755(m)
	b = m.M
	a = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	m.StepsLeft = a - 1
	Fn11756(m, 9076941, 0, 8546581)
	b = m.M
	a = m.StepsLeft
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	dS = 0
	m.StepsLeft = a - 1
	Fn11757(m, 46, 524303, dS, dS)
	b = m.M
	a = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	d = c
	goto b
cn:
	m.StepsLeft = a - 1
	bU = Fn6269(m, 0)
	b = m.M
	a = m.StepsLeft
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(x)+20)) = bU
	if bU == 0 {
		goto ab
	}
	dR = bU
	goto co
bk:
	dU = -1
	goto bl
bm:
	au = 0
ct:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bW = 0
	if base.B2i32(p == bW)|base.B2i32(au < bW) != 0 {
		bX = bW
		goto ac
	}
	jB = *(*int32)(unsafe.Add(b, uint32(p)))
	if jB <= au {
		bX = 0
		goto ac
	}
	jC = *(*int32)(unsafe.Add(b, uint32(p)+4))
	jD = *(*int32)(unsafe.Add(b, uint32(jC+au<<2)))
	bX = jD
ac:
	m.StepsLeft = a - 1
	jE = Fn11978(m, F, bX)
	b = m.M
	a = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	if jE == 0 {
		av = ab
		aw = am
		ax = F
		ay = an
		az = ao
		aA = ap
		aB = p
		aC = aq
		aD = ar
		aE = dT
		aF = as
		aG = at
		goto i
	}
	dV = au + 1
	if p == 0 {
		goto cu
	}
	jG = *(*int32)(unsafe.Add(b, uint32(p)))
	dW = jG
cv:
	if dV < dW {
		au = dV
		goto ct
	}
	goto bn
cu:
	dW = -1
	goto cv
bo:
	m.StepsLeft = a - 1
	Fn11971(m, F)
	b = m.M
	a = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto bp
a1:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	d9 = 0
	m.StepsLeft = a - 1
	Fn24281(m, d9, 2, 9026364, d9)
	b = m.M
	a = m.StepsLeft
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	R = B
	G = a6
	H = n
	S = a7
	T = z
	I = a8
	U = ba
	goto f
l:
	m.StepsLeft = a - 1
	Fn11965(m, y)
	b = m.M
	a = m.StepsLeft
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	R = B
	G = a6
	H = n
	S = a7
	T = z
	I = a8
	U = ba
	goto f
d:
	m.StepsLeft = a - 1
	Fn12044(m)
	b = m.M
	a = m.StepsLeft
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	goto l
I:
	el = bZ & 20480
	switch ek {
	case 0:
		goto cw
	case 1:
		goto cx
	case 2:
		goto cy
	default:
	}
	en = 0
	m.StepsLeft = a - 1
	Fn24281(m, en, 2, 8655926, en)
	b = m.M
	a = m.StepsLeft
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto l
a3:
	jU = *(*int32)(unsafe.Add(b, uint32(n)+56))
	ek = jU
	goto I
a4:
	bb = ec
	ed = Q + 16
	goto a5
a6:
	if ee == 0 {
		goto ba
	}
	m.StepsLeft = a - 1
	ef = Fn4724(m, Q)
	b = m.M
	a = m.StepsLeft
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if ef != 0 {
		C = ef
		goto J
	}
	goto l
a7:
	eg = 16
	*(*int32)(unsafe.Add(b, uint32(n)+52)) = C + eg
	*(*int32)(unsafe.Add(b, uint32(n)+48)) = bb + eg
	m.StepsLeft = a - 1
	j0 = Fn6358(m, z, 9047532, n+48)
	b = m.M
	a = m.StepsLeft
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	eh = j0
	goto a8
a9:
	m.StepsLeft = a - 1
	Fn24569(m, C)
	b = m.M
	a = m.StepsLeft
	goto p
m:
	*(*int32)(unsafe.Add(b, uint32(bY))) = 3
	goto l
cy:
	if el == 16384 {
		goto cz
	}
cA:
	em = *(*int32)(unsafe.Add(b, uint32(n)+60))
	if em&4096 != 0 {
		goto cB
	}
	m.StepsLeft = a - 1
	kj = Fn11882(m, z, y)
	b = m.M
	a = m.StepsLeft
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj == 0 {
		goto d
	}
	goto m
cw:
	if el == 16384 {
		goto cC
	}
cD:
	m.StepsLeft = a - 1
	kc = Fn11881(m, z, y)
	b = m.M
	a = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	if kc != 1 {
		goto d
	}
	goto m
cx:
	j6 = *(*int32)(unsafe.Add(b, uint32(n)+60))
	m.StepsLeft = a - 1
	j7 = Fn11884(m, z, y, B, j6)
	b = m.M
	a = m.StepsLeft
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	if j7 == 0 {
		goto d
	}
	goto m
cC:
	j9 = *(*int32)(unsafe.Add(b, uint32(n)+60))
	m.StepsLeft = a - 1
	ka = Fn11949(m, y, B, j9)
	b = m.M
	a = m.StepsLeft
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if ka != 1 {
		goto d
	}
	goto cD
cz:
	ke = *(*int32)(unsafe.Add(b, uint32(n)+60))
	m.StepsLeft = a - 1
	kf = Fn11949(m, y, B, ke)
	b = m.M
	a = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if kf != 1 {
		goto d
	}
	goto cA
cB:
	m.StepsLeft = a - 1
	kh = Fn11883(m, z, y, B, em)
	b = m.M
	a = m.StepsLeft
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if kh == 0 {
		goto d
	}
	goto m
ax:
	m.StepsLeft = a - 1
	Fn6280(m, I, 3584)
	b = m.M
	a = m.StepsLeft
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn17062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, cT, bw, bx, d, cU, aj, cV, cW, F, by, cX, ak, bz, b, bA int32
	var p, n, v, al, U, G, q, bB, cY, w, V, W, cZ, bC, am, c0 int32
	var bD, bE, c1, c2, an, bF, bG, f, g, h, i, j, ao, ap, e, c3 int32
	var c4, c5, aq, bH, ar, c6, as, c7, c8, bI, c9, bJ, bK, bL, da, db int32
	var k, bM, bN, at, bO, au, dc, av, dd, de, bP, df, bQ, bR, bS, dg int32
	var aw, dh, ax, di, ay, dj, dk, dl, az, bT, dm, dn, bU, aA, bV, aB int32
	var do, aC, dp, dq, bW, dr, bX, bY, bZ, ds, dt, aD, b0, aE, du, aF int32
	var dv, dw, b1, dx, b2, b3, b4, dy, aG, dz, aH, dA, aI, dB, dC, dD int32
	var aJ, b5, dE, dF, H, aK, dG, aL, dH, aM, dI, dJ, dK, aN, b6, dL int32
	var dM, aO, dN, aP, dO, aQ, dP, dQ, dR, aR, b7, dS, dT, b8, aS, dU int32
	var b9, I, ca, dV, dW, X, cb, dX, dY, cc, dZ, d0, cd, ce, d1, Y int32
	var d2, d3, d4, l, d5, J, aT, cf, aU, d6, aV, d7, d8, cg, d9, ch int32
	var ci, cj, ck, ea, eb, aW, cl, aX, ec, aY, ed, ee, cm, ef, cn, co int32
	var cp, aZ, eg, eh, ei, ej, cq, ek, a0, el, a1, em, a2, en, eo, ep int32
	var a3, cr, eq, er, a4, es, a5, et, a6, eu, ev, ew, a7, cs, ex, ey int32
	var ez, ct, cu, Z, eA, eB, aa, cv, cw, eC, cx, eD, eE, eF, eG, ab int32
	var ac, eH, eI, eJ, cy, cz, r, s, x, a8, eK, y, ad, eL, cA, eM int32
	var a9, eN, eO, ba, eP, bb, eQ, eR, eS, cB, bc, eT, eU, eV, eW, bd int32
	var eX, be, eY, bf, eZ, e0, e1, bg, cC, cD, e2, e3, bh, bi, cE, e4 int32
	var bj, e5, K, ae, af, e6, e7, e8, bk, ag, bl, bm, e9, bn, cF, bo int32
	var fa, bp, fb, fc, cG, fd, cH, cI, cJ, fe, ff, ah, fg, fh, z, ai int32
	var fi, fj, cK, bq, fk, cL, L, N, A, B, C, t, u, br, D, cM int32
	var O, P, Q, R, S, E, T, cN, fl, fm, cO, fn, fo, fp, fq, cP int32
	var cQ, bs, cR, bt, cS, fr, bu, fs, ft, fu, fv, fw, fx, fy, fz, bv int32
	var fA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = c1, c4, c7, dd, dj, dp, dv, dB, dI, dP, d7, ed, en, eu, eQ, eZ
	_, _ = e6, fb
	o = 0
	cT = m.G0
	bw = cT - 224
	m.G0 = bw
	if l7 != 0 {
		goto n
	}
	bx = 12
o:
	d = l0
	cU = l1
	aj = l2
	cV = l3
	cW = l4
	F = l5
	by = l6
	cX = l7
	ak = l8
	bz = l9
	b = bw
	bA = -1
	p = o
	n = o
	v = o
	al = o
	U = o
	G = o
	q = o
	bB = o
	cY = bx
p:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bA != 1 {
		goto q
	}
	f = v
	g = al
	h = U
	i = G
	j = q
	ao = bB
r:
	if ao != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	e = Fn5048(m, 1, F, 5)
	a = m.M
	c = m.StepsLeft
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if e == 0 {
		L = n
		N = 8
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	c4 = Fn17057(m, d, cU, aj, i)
	a = m.M
	c = m.StepsLeft
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		goto t
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = bH + 2
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(ar) < uint32(c6) {
		bJ = aq
		bK = ar
		bL = bH
		goto u
	}
	as = ar
v:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	c7 = Fn5067(m, d, as, 0)
	a = m.M
	c = m.StepsLeft
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	bJ = bI
	bK = as
	bL = c9
u:
	da = 8250
	*(*uint16)(unsafe.Add(a, uint32(bJ+bL)+16)) = uint16(da)
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cW
	k = n
	bM = F - aj
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bN = bM - 2
	if uint32(bN) < uint32(g+cY+h) {
		goto x
	}
	bU = bN
y:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA == 0 {
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = bV + 2
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aB) < uint32(do) {
		bX = aA
		bY = aB
		bZ = bV
		goto A
	}
	aC = aB
B:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	dp = Fn5067(m, d, aC, 0)
	a = m.M
	c = m.StepsLeft
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	dr = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	bX = bW
	bY = aC
	bZ = dr
A:
	ds = 16189
	*(*uint16)(unsafe.Add(a, uint32(bX+bZ)+16)) = uint16(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(dt)+12)) = bY
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD != 0 {
		goto C
	}
	aF = g
D:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	dv = Fn5067(m, d, aF, 0)
	a = m.M
	c = m.StepsLeft
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	dx = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	b2 = aF
	b3 = b1
	b4 = dx
E:
	if g != 0 {
		goto F
	}
G:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(dy)+12)) = b2
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG == 0 {
		goto H
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = dz + 1
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aH) < uint32(dA) {
		aJ = aH
		b5 = aG
		goto I
	}
	aI = aH
J:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	dB = Fn5067(m, d, aI, 0)
	a = m.M
	c = m.StepsLeft
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = aI
	b5 = dD
I:
	dE = 63
	*(*uint8)(unsafe.Add(a, uint32(aJ+b5+15))) = uint8(dE)
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = aJ
	H = bU - g
	if cX&1 == 0 {
		goto K
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 == 0 {
		goto L
	}
	el = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a1 = el + 1
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(a1) < uint32(em) {
		a3 = a1
		cr = a0
		goto M
	}
	a2 = a1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	en = Fn5067(m, d, a2, 0)
	a = m.M
	c = m.StepsLeft
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = a2
	cr = ep
M:
	eq = 81
	*(*uint8)(unsafe.Add(a, uint32(a3+cr+15))) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(er)+12)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a4 == 0 {
		goto O
	}
	es = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = es + 1
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(a5) < uint32(et) {
		a7 = a5
		cs = a4
		goto P
	}
	a6 = a5
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	eu = Fn5067(m, d, a6, 0)
	a = m.M
	c = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = a6
	cs = ew
P:
	ex = 63
	*(*uint8)(unsafe.Add(a, uint32(a7+cs+15))) = uint8(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = a7
	ez = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cu = H - 7
	Z = cu
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if Z == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	eA = Fn15824(m, f, b+192, b+188, b+184, b+180)
	a = m.M
	c = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == -1 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	cx = 0
	m.StepsLeft = c - 1
	eD = Fn15824(m, f, cx, cx, b+184, b+180)
	a = m.M
	c = m.StepsLeft
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != -1 {
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, _consts[20]))
	if eF == 1 {
		goto j
	}
	r = 0
	s = 6
b:
	A = e
	B = r
	C = s
	t = e
	u = k
d:
	*(*int32)(unsafe.Add(a, _consts[21])) = j
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	Fn24569(m, f)
	a = m.M
	c = m.StepsLeft
	br = A
	D = B
	cM = C
	O = t
	P = u
	Q = f
	R = g
	S = h
	E = i
	T = j
	cN = base.B2i32(ao != 0)
U:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = R
	m.StepsLeft = c - 1
	Fn24569(m, E)
	a = m.M
	c = m.StepsLeft
	if D == 0 {
		goto f
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if fl&64 != 0 {
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(D)))
	cO = fm - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = cO
	if cO != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = R
	m.StepsLeft = c - 1
	Fn4986(m, D)
	a = m.M
	c = m.StepsLeft
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
f:
	if br != 0 {
		goto V
	}
W:
	if cN == 0 {
		bv = cM
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = R
	m.StepsLeft = c - 1
	Fn4510(m)
	a = m.M
	c = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bx = 11
	goto o
g:
	m.G0 = b + 224
	m.StepsLeft = c
	return bv
a:
	fq = int32(m.ExcTag)
	fA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fq == 0 {
		goto X
	}
	m.ExcPending = 1
Y:
	m.StepsLeft = c
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = al
	m.StepsLeft = c - 1
	w = Fn24556(m, ak)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = w
	m.StepsLeft = c - 1
	V = Fn24556(m, by)
	a = m.M
	c = m.StepsLeft
	if base.B2i32(uint32(F) <= uint32(aj+2))|base.B2i32(uint32(F) <= uint32(w+12)) != 0 {
		bv = 3
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = w
	m.StepsLeft = c - 1
	W = Fn15811(m, 8876156, bz)
	a = m.M
	c = m.StepsLeft
	if W == -1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = w
	m.StepsLeft = c - 1
	am = Fn15811(m, ak, bz)
	a = m.M
	c = m.StepsLeft
	if am == -1 {
		goto aa
	}
	c1 = 57623760
	c2 = *(*int32)(unsafe.Add(a, _consts[21]))
	an = b + 16
	*(*int32)(unsafe.Add(a, _consts[21])) = an
	bF = b + 12
	bG = 0
	if 0|base.B2i32(bF == bG) == bG {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cZ = *(*int32)(unsafe.Add(a, _consts[20]))
	if cZ == 28 {
		goto ac
	}
	bC = 1
ad:
	bv = bC
	goto g
ac:
	bC = 2
	goto ad
aa:
	c0 = *(*int32)(unsafe.Add(a, _consts[20]))
	if c0 == 28 {
		goto ae
	}
	bD = 1
af:
	bE = 0
	br = bE
	D = 0
	cM = bD
	O = p
	P = n
	Q = am
	R = w
	S = V
	E = W
	T = q
	cN = bE
	goto U
ae:
	bD = 2
	goto af
ag:
	f = am
	g = w
	h = V
	i = W
	j = c2
	ao = 0
	goto r
ab:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bF
	goto ag
s:
	ap = 0
	A = ap
	B = ap
	C = ap
	t = p
	u = n
	goto d
c:
	A = e
	B = 0
	C = N
	t = e
	u = L
	goto d
t:
	as = 2
	goto v
ah:
	cK = 0
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq == cK {
		L = z
		N = cK
		goto c
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+fk)+16)) = uint8(cL)
	L = z
	N = cL
	goto c
x:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at != 0 {
		goto ai
	}
	av = h
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	dd = Fn5067(m, d, av, 0)
	a = m.M
	c = m.StepsLeft
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	df = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	bQ = av
	bR = bP
	bS = df
ak:
	if h != 0 {
		goto al
	}
am:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(dg)+12)) = bQ
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw == 0 {
		goto an
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = dh + 1
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(ax) < uint32(di) {
		az = ax
		bT = aw
		goto ao
	}
	ay = ax
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	dj = Fn5067(m, d, ay, 0)
	a = m.M
	c = m.StepsLeft
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	az = ay
	bT = dl
ao:
	dm = 32
	*(*uint8)(unsafe.Add(a, uint32(az+bT+15))) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(dn)+12)) = az
	bU = F - 1
	goto y
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(at)+12))
	au = bO + h
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(au) < uint32(dc) {
		bQ = au
		bR = at
		bS = bO
		goto ak
	}
	av = au
	goto aj
al:
	base.MemoryCopy(m, bR+bS+16, by, h)
	goto am
an:
	ay = 1
	goto ap
z:
	aC = 2
	goto B
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = b0 + g
	du = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aE) < uint32(du) {
		b2 = aE
		b3 = aD
		b4 = b0
		goto E
	}
	aF = aE
	goto D
F:
	base.MemoryCopy(m, b3+b4+16, ak, g)
	goto G
H:
	aI = 1
	goto J
e:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fi != 0 {
		goto aq
	}
ar:
	goto ah
i:
	x = e
	a8 = H - 5
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(x) < uint32(eK) {
		goto at
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn == 0 {
		goto au
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bo = cF + 2
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(bo) < uint32(fa) {
		cH = bn
		cI = bo
		cJ = cF
		goto av
	}
	bp = bo
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	fb = Fn5067(m, d, bp, 0)
	a = m.M
	c = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	fd = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	cH = cG
	cI = bp
	cJ = fd
av:
	fe = 15679
	*(*uint16)(unsafe.Add(a, uint32(cH+cJ)+16)) = uint16(fe)
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ff)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	ah = 0
	m.StepsLeft = c - 1
	fg = Fn15824(m, f, ah, ah, ah, ah)
	a = m.M
	c = m.StepsLeft
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg != -1 {
		z = k
		ai = a8
		goto e
	}
	L = k
	N = 6
	goto c
k:
	r = cz
	s = 4
	goto b
l:
	r = cy
	s = 5
	goto b
K:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK == 0 {
		goto ax
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = dG + 1
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aL) < uint32(dH) {
		aN = aL
		b6 = aK
		goto ay
	}
	aM = aL
az:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	dI = Fn5067(m, d, aM, 0)
	a = m.M
	c = m.StepsLeft
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = aM
	b6 = dK
ay:
	dL = 66
	*(*uint8)(unsafe.Add(a, uint32(aN+b6+15))) = uint8(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if aO == 0 {
		goto aA
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = dN + 1
	dO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aP) < uint32(dO) {
		aR = aP
		b7 = aO
		goto aB
	}
	aQ = aP
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	dP = Fn5067(m, d, aQ, 0)
	a = m.M
	c = m.StepsLeft
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = aQ
	b7 = dR
aB:
	dS = 63
	*(*uint8)(unsafe.Add(a, uint32(aR+b7+15))) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(dT)+12)) = aR
	b8 = H - 5
	aS = int32(uint32(H-7)>>2) * 3
	dU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	I = 4
aD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	ca = 3
	if uint32(aS) <= uint32(I) {
		L = k
		N = ca
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS - I
	m.StepsLeft = c - 1
	dV = Fn15824(m, f, b+192, b+188, b+184, b+180)
	a = m.M
	c = m.StepsLeft
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == -1 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	dY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dY + I
	cc = 0
	m.StepsLeft = c - 1
	dZ = Fn15824(m, f, cc, cc, b+184, b+180)
	a = m.M
	c = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == -1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	m.StepsLeft = c - 1
	l = Fn933(m, e, aS-d4)
	a = m.M
	c = m.StepsLeft
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(b8) < uint32(J) {
		goto aH
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT != 0 {
		goto aI
	}
	aV = J
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	d7 = Fn5067(m, d, aV, 0)
	a = m.M
	c = m.StepsLeft
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	ch = aV
	ci = cg
	cj = d9
aK:
	if J != 0 {
		goto aL
	}
aM:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ea)+12)) = ch
	eb = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW == 0 {
		goto aN
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = cl + 2
	ec = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aX) < uint32(ec) {
		cn = aW
		co = aX
		cp = cl
		goto aO
	}
	aY = aX
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	ed = Fn5067(m, d, aY, 0)
	a = m.M
	c = m.StepsLeft
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	ef = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = cm
	co = aY
	cp = ef
aO:
	aZ = b8 - eb
	eg = 15679
	*(*uint16)(unsafe.Add(a, uint32(cn+cp)+16)) = uint16(eg)
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = co
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ei&64 != 0 {
		z = l
		ai = aZ
		goto e
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	cq = ej - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		z = l
		ai = aZ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	Fn4986(m, l)
	a = m.M
	c = m.StepsLeft
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	z = l
	ai = aZ
	goto e
ax:
	aM = 1
	goto az
aA:
	aQ = 1
	goto aC
aE:
	X = 0
	cb = *(*int32)(unsafe.Add(a, _consts[20]))
	if cb != 1 {
		goto aQ
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b9 == dX {
		r = X
		s = ca
		goto b
	}
	goto aF
aQ:
	switch cb - 25 {
	case 0:
		cz = X
		goto k
	default:
		A = e
		B = X
		C = 6
		t = e
		u = k
		goto d
	case 3:
		cy = X
		goto l
	}
aG:
	cd = 0
	ce = 6
	d1 = *(*int32)(unsafe.Add(a, _consts[20]))
	if d1 != 1 {
		r = cd
		s = ce
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	Y = 0
	m.StepsLeft = c - 1
	d2 = Fn15824(m, f, Y, Y, Y, Y)
	a = m.M
	c = m.StepsLeft
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == -1 {
		r = cd
		s = ce
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	I = I + 4
	goto aD
aH:
	A = e
	B = l
	C = 6
	t = e
	u = l
	goto d
aI:
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = cf + J
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aU) < uint32(d6) {
		ch = aU
		ci = aT
		cj = cf
		goto aK
	}
	aV = aU
	goto aJ
aL:
	ck = 16
	base.MemoryCopy(m, ci+cj+ck, l+ck, J)
	goto aM
aN:
	aY = 2
	goto aP
L:
	a2 = 1
	goto N
O:
	a6 = 1
	goto Q
S:
	aa = 0
	cv = 6
	cw = *(*int32)(unsafe.Add(a, _consts[20]))
	if cw != 1 {
		goto aR
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ct == eC {
		r = aa
		s = cv
		goto b
	}
	goto T
aR:
	switch cw - 25 {
	case 0:
		cz = aa
		goto k
	default:
		A = e
		B = aa
		C = cv
		t = e
		u = k
		goto d
	case 3:
		cy = aa
		goto l
	}
j:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ab = e
	ac = 0
aS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ab) < uint32(eG) {
		goto aT
	}
	if uint32(ac) <= uint32(cu) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ct
	eJ = base.I32_div_u_s(ac-H+9, int32(3))
	Z = Z - eJ
	goto R
aT:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	eI = *(*int32)(unsafe.Add(a, uint32(eH<<2)+uint32(_consts[22])))
	ab = ab + 1
	ac = eI + ac
	goto aS
at:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	eL = *(*int32)(unsafe.Add(a, uint32(ad<<2)+uint32(_consts[22])))
	if eL == 1 {
		goto aU
	}
	if y == 0 {
		goto aV
	}
	eO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ba = eO + 1
	eP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(ba) < uint32(eP) {
		cB = y
		bc = ba
		goto aW
	}
	bb = ba
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	eQ = Fn5067(m, d, bb, 0)
	a = m.M
	c = m.StepsLeft
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = eS
	bc = bb
aW:
	eT = 61
	*(*uint8)(unsafe.Add(a, uint32(cB+bc+15))) = uint8(eT)
	eU = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(eU)+12)) = bc
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(eV)>>4))+uint32(_consts[23]))))
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd == 0 {
		goto aY
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	be = eX + 1
	eY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(be) < uint32(eY) {
		bg = be
		cC = bd
		goto aZ
	}
	bf = be
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	eZ = Fn5067(m, d, bf, 0)
	a = m.M
	c = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = bf
	cC = e1
aZ:
	cD = 15
	*(*uint8)(unsafe.Add(a, uint32(bg+cC+cD))) = uint8(eW)
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = bg
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e3&cD)+uint32(_consts[23]))))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if bi == 0 {
		goto a1
	}
	cE = -3
	e4 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = e4 + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(bj) < uint32(e5) {
		bk = bi
		ag = bj
		bl = bh
		bm = cE
		goto m
	}
	K = bj
	ae = bh
	af = cE
h:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	m.StepsLeft = c - 1
	e6 = Fn5067(m, d, K, 0)
	a = m.M
	c = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = e8
	ag = K
	bl = ae
	bm = af
m:
	*(*uint8)(unsafe.Add(a, uint32(bk+ag+15))) = uint8(bl)
	e9 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = ag
	x = x + 1
	a8 = bm + a8
	goto as
aU:
	if y == 0 {
		goto a2
	}
	cA = -1
	eM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a9 = eM + 1
	eN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(eN) <= uint32(a9) {
		K = a9
		ae = ad
		af = cA
		goto h
	}
	bk = y
	ag = a9
	bl = ad
	bm = cA
	goto m
a2:
	K = 1
	ae = ad
	af = -1
	goto h
aV:
	bb = 1
	goto aX
aY:
	bf = 1
	goto a0
a1:
	K = 1
	ae = bh
	af = -3
	goto h
au:
	bp = 2
	goto aw
aq:
	fj = *(*int32)(unsafe.Add(a, _consts[24]))
	if fj == 0 {
		k = z
		bM = ai
		goto w
	}
	goto ar
V:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = R
	m.StepsLeft = c - 1
	Fn4986(m, br)
	a = m.M
	c = m.StepsLeft
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto W
X:
	cP = int32(fA)
	m.G0 = b
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = b + 12
	bt = 0
	cS = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if base.B2i32(cS == bt)|base.B2i32(cR == bt) == bt {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	if bu != 0 {
		goto a5
	}
	m.StepsLeft = c - 1
	Fn24344(m, bs, cQ)
	a = m.M
	c = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	fr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fr == cR {
		goto a6
	}
	bu = 0
a7:
	goto a4
a6:
	bu = cS
	goto a7
a5:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+196))
	bA = bu
	p = fx
	n = fy
	v = fv
	al = fs
	U = ft
	G = fu
	q = fw
	bB = cQ
	goto p
}
func Fn17908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var bO, hX, ef, c, hY, eg, eh, e, d, bP, bQ, ao, bR, bS, ap, br int32
	var ei, ej, ek, hZ, el, em, en, eo, h0, ep, eq, er, es, cp, h1, et int32
	var eu, bT, aq, l, bU, cq, cr, h2, ar, ev, h3, bV, H, I, as, ew int32
	var ex, at, cs, ey, h4, ez, h5, h6, eA, au, bs, h7, eB, eC, ct, eD int32
	var eE, cu, cv, cw, h8, eF, eG, eH, h9, n, J, cx, eI, bW, i, av int32
	var bX, bY, aw, bt, eJ, eK, eL, ia, eM, eN, eO, eP, ib, eQ, eR, eS int32
	var eT, cy, ic, eU, eV, bZ, ax, o, b0, cz, id, ay, eW, ie, b1, K int32
	var L, az, eX, eY, aA, cA, eZ, ig, e0, ih, ii, e1, aB, bu, ij, e2 int32
	var e3, cB, e4, e5, cC, cD, cE, ik, e6, e7, e8, il, p, N, cF, e9 int32
	var b2, C, cG, fa, fb, fc, fd, fe, bv, b3, b4, b5, bw, im, cH, aC int32
	var in, ff, cI, cJ, fg, cK, fh, O, fi, cL, cM, io, aD, fj, ip, b6 int32
	var P, Q, aE, fk, fl, aF, cN, fm, iq, fn, ir, is, fo, aG, bx, it int32
	var fp, fq, cO, fr, fs, cP, cQ, cR, iu, ft, fu, fv, iv, q, r, cS int32
	var fw, cT, fx, cU, g, by, iw, cV, aH, ix, fy, cW, cX, fz, cY, fA int32
	var R, fB, cZ, iy, aI, fC, iz, b7, S, T, aJ, fD, fE, aK, c0, fF int32
	var iA, fG, iB, iC, fH, aL, bz, iD, fI, fJ, c1, fK, fL, c2, c3, c4 int32
	var iE, fM, fN, fO, iF, s, t, c5, fP, c6, fQ, c7, j, c8, fR, fS int32
	var fT, fU, fV, b8, b9, ca, bA, iG, c9, aM, iH, fW, da, db, aN, dc int32
	var dd, iI, aO, fX, iJ, cb, U, V, aP, fY, fZ, aQ, de, f0, iK, f1 int32
	var iL, iM, f2, aR, bB, iN, f3, f4, df, f5, f6, dg, dh, di, iO, f7 int32
	var f8, f9, iP, u, E, W, ga, gb, gc, aS, k, bC, iQ, dj, aT, iR int32
	var gd, dk, dl, aU, dm, iS, aV, ge, iT, cc, X, Y, aW, gf, gg, aX int32
	var dn, gh, iU, gi, iV, iW, gj, aY, bD, iX, gk, gl, do, gm, gn, dp int32
	var dq, dr, iY, gp, gq, gr, iZ, v, F, Z, gs, gt, gu, aZ, D, ds int32
	var gv, dt, du, gw, gx, gy, gz, a0, i0, dv, dw, dx, gA, cd, ce, bE int32
	var i1, dy, a1, i2, gB, dz, dA, a2, dB, dC, i3, a3, gC, i4, cf, aa int32
	var ab, a4, gD, gE, a5, dD, gF, i5, gG, i6, i7, gH, a6, bF, i8, gI int32
	var gJ, dE, gK, gL, dF, dG, dH, i9, gM, gN, gO, ja, w, ac, ad, cg int32
	var gP, gQ, gR, gS, gT, dI, h, bG, jb, dJ, a7, jc, gU, dK, dL, a8 int32
	var dM, jd, a9, gV, je, ch, ae, af, ba, gW, gX, bb, dN, gY, jf, gZ int32
	var jg, jh, g0, bc, bH, ji, g1, g2, dO, g3, g4, dP, dQ, dR, jj, g5 int32
	var g6, g7, jk, x, ag, ah, ci, g8, g9, ha, hb, hc, dS, y, dT, hd int32
	var bI, bJ, he, hf, hg, hh, hi, hj, cj, ck, cl, bK, jl, dU, bd, jm int32
	var hk, dV, dW, be, dX, dY, jn, bf, hl, jo, cm, ai, aj, bg, hm, hn int32
	var bh, dZ, ho, jp, hp, jq, jr, hq, bi, bL, js, hr, hs, d0, ht, hu int32
	var d1, d2, d3, jt, hv, hw, hx, ju, z, bj, ak, hy, hz, hA, d4, A int32
	var bM, jv, d5, bk, jw, hB, d6, d7, bl, d8, jx, bm, hC, jy, cn, al int32
	var am, bn, hD, hE, bo, d9, hF, jz, hG, jA, jB, hH, bp, bN, jC, hI int32
	var hJ, ea, hK, hL, eb, ec, ed, jD, hM, hN, hO, jE, B, bq, an, hP int32
	var hQ, hR, ee, G, co, hS, hT, hU, hV, hW, f int32
	_ = i0
	bO = 0
	hX = m.G0
	ef = 16
	c = hX - ef
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	eg = l2 & 2
	eh = l2 & 65535
	e = int32(uint32(l2) >> (uint(ef) % 32))
	d = l0 + hY<<1
	bP = bO
	bQ = bO
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ != 0 {
		i = bQ
		goto p
	}
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao == bR {
		goto aY
	}
	bS = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bS
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ao))))
	br = base.I32_extend8_s(ap)
	if 0 <= br {
		goto aZ
	}
	if base.B2i32(bR == bS)|base.B2i32(uint32((br+58)&255) < 252) != 0 {
		goto O
	}
	el = int32(*(*int8)(unsafe.Add(a, uint32(l3+bS))))
	if -65 < el {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao + 2
	em = el&255 + ap<<6 - 12416
	en = em << 1
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(l1+en))))
	if eo != 0 {
		i = eo
		goto p
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+en))))
	bT = em
	aq = h0
J:
	if uint32(aq) < 4096 {
		l = aq
		bU = bT
		goto x
	}
	i = aq & 64512
p:
	if bP != 0 {
		C = bP
		goto q
	}
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if av == bX {
		goto a1
	}
	bY = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l5+av))))
	bt = base.I32_extend8_s(aw)
	if 0 <= bt {
		goto a2
	}
	if base.B2i32(bX == bY)|base.B2i32(uint32((bt+58)&255) < 252) != 0 {
		goto P
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(l5+bY))))
	if -65 < eM {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 2
	eN = eM&255 + aw<<6 - 12416
	eO = eN << 1
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(l1+eO))))
	if eP != 0 {
		C = eP
		goto q
	}
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(d+eO))))
	bZ = eN
	ax = ib
K:
	if uint32(ax) < 4096 {
		o = ax
		b0 = bZ
		goto y
	}
	C = ax & 64512
q:
	if C == i {
		goto a3
	}
	fa = 65535
	fb = i & fa
	fc = C & fa
	if fb != fc {
		goto a4
	}
	if i == 2 {
		goto Q
	}
	fe = 16
	bP = int32(uint32(C) >> (uint(fe) % 32))
	bQ = int32(uint32(i) >> (uint(fe) % 32))
	goto N
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return f
a5:
	bv = l2 & 61440
	if bv == 0 {
		goto L
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	b4 = b3
	b5 = b3
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b5 != 0 {
		g = b5
		goto l
	}
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	im = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw == im {
		goto a6
	}
	cH = bw + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cH
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bw))))
	if 0 <= base.I32_extend8_s(aC) {
		goto a7
	}
	if uint32(aC) <= 197 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw + 3
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cH+1))))
	if aC != 226 {
		goto a9
	}
	cI = d + ff<<1 + 512
T:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if 4096 <= uint32(cJ) {
		fg = cJ
		goto U
	}
	O = cJ
ba:
	fi = 192
	if uint32(e) < uint32(O) {
		g = fi
		goto l
	}
	cL = c + 4
	cM = c + 12
	if uint32(O-3072) < 4294965248 {
		q = O
		goto b
	}
	if 2048 <= uint32(O) {
		goto bb
	}
	aD = *(*int32)(unsafe.Add(a, uint32(cM)))
	fj = 0
	if aC|base.B2i32(fj <= aD) == fj {
		goto bc
	}
	b6 = O&1023 + 448
	P = *(*int32)(unsafe.Add(a, uint32(cL)))
	if P == aD {
		cP = b6
		goto V
	}
	Q = P + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3+P))))
	fk = base.I32_extend8_s(aE)
	if 0 <= fk {
		goto bd
	}
	if base.B2i32(Q == aD)|base.B2i32(uint32((fk+58)&255) < 252) != 0 {
		goto W
	}
	fl = int32(*(*int8)(unsafe.Add(a, uint32(l3+Q))))
	if -65 < fl {
		goto W
	}
	aG = fl&255 + aE<<6 - 12416
	bx = P + 2
z:
	it = int32(*(*uint16)(unsafe.Add(a, uint32(d+b6<<1))))
	fp = b6
	fq = it
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = int32(uint32(fq)>>9) + fp
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(d+cO<<1))))
	fs = fr & 511
	if fs < aG {
		fp = cO
		fq = fr
		goto be
	}
	if aG != fs {
		cP = b6
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = bx
	cP = cO
V:
	cQ = 1
	cR = d + cP<<(uint(cQ)%32)
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(cR))))
	ft = int32(uint32(iu) >> 9)
	if ft == cQ {
		q = cQ
		goto b
	}
	fu = 2
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(cR+fu))))
	if ft == fu {
		q = fv
		goto b
	}
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(cR+4))))
	q = iv<<16 | fv
b:
	r = q
X:
	if uint32(r) <= 65535 {
		goto bf
	}
	fx = r & 65535
	if uint32(fx) <= 4095 {
		goto bg
	}
	g = r&65012704 + 2097184
l:
	if b4 != 0 {
		j = b4
		goto m
	}
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	iw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if by == iw {
		goto bh
	}
	cV = by + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(by+l5))))
	if 0 <= base.I32_extend8_s(aH) {
		goto bi
	}
	if uint32(aH) <= 197 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 3
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cV+1))))
	if aH != 226 {
		goto bk
	}
	cW = d + fy<<1 + 512
Z:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW))))
	if 4096 <= uint32(cX) {
		fz = cX
		goto aa
	}
	R = cX
bl:
	fB = 192
	if uint32(e) < uint32(R) {
		j = fB
		goto m
	}
	cZ = c + 8
	if uint32(R-3072) < 4294965248 {
		s = R
		goto c
	}
	if 2048 <= uint32(R) {
		goto bm
	}
	aI = *(*int32)(unsafe.Add(a, uint32(cZ)))
	fC = 0
	if aH|base.B2i32(fC <= aI) == fC {
		goto bn
	}
	b7 = R&1023 + 448
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S == aI {
		c2 = b7
		goto ab
	}
	T = S + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l5+S))))
	fD = base.I32_extend8_s(aJ)
	if 0 <= fD {
		goto bo
	}
	if base.B2i32(T == aI)|base.B2i32(uint32((fD+58)&255) < 252) != 0 {
		goto ac
	}
	fE = int32(*(*int8)(unsafe.Add(a, uint32(l5+T))))
	if -65 < fE {
		goto ac
	}
	aL = fE&255 + aJ<<6 - 12416
	bz = S + 2
A:
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(d+b7<<1))))
	fI = b7
	fJ = iD
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(uint32(fJ)>>9) + fI
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(d+c1<<1))))
	fL = fK & 511
	if fL < aL {
		fI = c1
		fJ = fK
		goto bp
	}
	if aL != fL {
		c2 = b7
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	c2 = c1
ab:
	c3 = 1
	c4 = d + c2<<(uint(c3)%32)
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	fM = int32(uint32(iE) >> 9)
	if fM == c3 {
		s = c3
		goto c
	}
	fN = 2
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(c4+fN))))
	if fM == fN {
		s = fO
		goto c
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(c4+4))))
	s = iF<<16 | fO
c:
	t = s
ad:
	if uint32(t) <= 65535 {
		goto bq
	}
	fQ = t & 65535
	if uint32(fQ) <= 4095 {
		goto br
	}
	j = t&65012704 + 2097184
m:
	if j == g {
		goto bs
	}
	fR = 65535
	fS = g & fR
	fT = j & fR
	if fS != fT {
		goto bt
	}
	if g == 2 {
		goto L
	}
	fU = 16
	b4 = int32(uint32(j) >> (uint(fU) % 32))
	b5 = int32(uint32(g) >> (uint(fU) % 32))
	goto R
bu:
	i = bW
	goto p
aY:
	i = 2
	goto p
x:
	if uint32(e) < uint32(l) {
		goto bv
	}
	cq = c + 4
	cr = c + 12
	if uint32(l-3072) < 4294965248 {
		n = l
		goto d
	}
	if 2048 <= uint32(l) {
		goto bw
	}
	ar = *(*int32)(unsafe.Add(a, uint32(cr)))
	ev = 0
	if bU|base.B2i32(ev <= ar) == ev {
		goto bx
	}
	bV = l&1023 + 448
	H = *(*int32)(unsafe.Add(a, uint32(cq)))
	if H == ar {
		cu = bV
		goto ae
	}
	I = H + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l3+H))))
	ew = base.I32_extend8_s(as)
	if 0 <= ew {
		goto by
	}
	if base.B2i32(I == ar)|base.B2i32(uint32((ew+58)&255) < 252) != 0 {
		goto af
	}
	ex = int32(*(*int8)(unsafe.Add(a, uint32(l3+I))))
	if -65 < ex {
		goto af
	}
	au = ex&255 + as<<6 - 12416
	bs = H + 2
B:
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(d+bV<<1))))
	eB = bV
	eC = h7
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(uint32(eC)>>9) + eB
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(d+ct<<1))))
	eE = eD & 511
	if eE < au {
		eB = ct
		eC = eD
		goto bz
	}
	if au != eE {
		cu = bV
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = bs
	cu = ct
ae:
	cv = 1
	cw = d + cu<<(uint(cv)%32)
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	eF = int32(uint32(h8) >> 9)
	if eF == cv {
		n = cv
		goto d
	}
	eG = 2
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(cw+eG))))
	if eF == eG {
		n = eH
		goto d
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(cw+4))))
	n = h9<<16 | eH
d:
	J = n
ag:
	if J == 1 {
		goto bA
	}
	cx = J & 65535
	if 4096 <= uint32(cx) {
		bW = J & -67044352
		goto ah
	}
	if uint32(e) < uint32(cx) {
		bW = J & -458760
		goto ah
	}
	if uint32(cx) <= 3071 {
		goto bB
	}
	eI = 0
bC:
	bW = eI
ah:
	if bW == 0 {
		goto aX
	}
	goto bu
aZ:
	ei = ap << 1
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ei))))
	if ej != 0 {
		i = ej
		goto p
	}
	ek = 0
	if base.B2i32(eg == ek)|base.B2i32(uint32((br-58)&255) <= 245) != ek {
		hZ = int32(*(*uint16)(unsafe.Add(a, uint32(d+ei))))
		bT = ap
		aq = hZ
		goto J
	}
	f = -2
	goto a
O:
	ep = 1
	eq = ao + 2
	if base.B2i32(bR <= eq)&base.B2i32(0 <= bR) != 0 {
		l = ep
		bU = ap
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao + 3
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bS))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l3+eq))))
	cp = base.I32_extend8_s(es)
	if base.B2i32(br != -30)|base.B2i32(er != 128)|base.B2i32(-65 < cp) == 0 {
		goto bD
	}
	if base.B2i32(br != -17)|base.B2i32(er != 191) != 0 {
		l = ep
		bU = ap
		goto x
	}
	et = 239
	if cp == -66 {
		l = 3
		bU = et
		goto x
	}
	if cp == -65 {
		goto bE
	}
	eu = 1
bF:
	bT = et
	aq = eu
	goto J
bD:
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(d+es<<1)+512)))
	bT = 226
	aq = h1
	goto J
bE:
	eu = 64680
	goto bF
bv:
	i = l & 4088
	goto p
bw:
	h2 = *(*int32)(unsafe.Add(a, uint32(d+l&1023<<1+896)))
	J = h2
	goto ag
bx:
	h3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = h3 - 1
	J = 2
	goto ag
by:
	if as != 0 {
		goto bG
	}
	if 0 <= ar {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = H
	au = -1
	bs = I
	goto B
af:
	at = 1
	cs = H + 2
	if base.B2i32(ar <= cs)&base.B2i32(0 <= ar) != 0 {
		n = at
		goto d
	}
	ey = as - 226
	if ey != 0 {
		goto bI
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+I))))
	if h4 != 128 {
		n = at
		goto d
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(l3+cs))))
	if -65 < ez {
		n = at
		goto d
	}
	eA = ez&255 | 256
bJ:
	au = eA
	bs = H + 3
	goto B
bK:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+I))))
	if h5 != 191 {
		n = at
		goto d
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cs))))
	if h6&254 != 190 {
		n = at
		goto d
	}
	eA = -1
	goto bJ
bI:
	if ey == 13 {
		goto bK
	}
	n = at
	goto d
bG:
	au = as
	bs = I
	goto B
bH:
	au = as
	bs = I
	goto B
bA:
	f = -2
	goto a
bB:
	eI = J
	goto bC
bL:
	C = b2
	goto q
a1:
	C = 2
	goto q
y:
	if uint32(e) < uint32(o) {
		goto bM
	}
	cz = c + 8
	if uint32(o-3072) < 4294965248 {
		p = o
		goto e
	}
	if 2048 <= uint32(o) {
		goto bN
	}
	ay = *(*int32)(unsafe.Add(a, uint32(cz)))
	eW = 0
	if b0|base.B2i32(eW <= ay) == eW {
		goto bO
	}
	b1 = o&1023 + 448
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K == ay {
		cC = b1
		goto ai
	}
	L = K + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l5+K))))
	eX = base.I32_extend8_s(az)
	if 0 <= eX {
		goto bP
	}
	if base.B2i32(L == ay)|base.B2i32(uint32((eX+58)&255) < 252) != 0 {
		goto aj
	}
	eY = int32(*(*int8)(unsafe.Add(a, uint32(l5+L))))
	if -65 < eY {
		goto aj
	}
	aB = eY&255 + az<<6 - 12416
	bu = K + 2
C:
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(d+b1<<1))))
	e2 = b1
	e3 = ij
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(uint32(e3)>>9) + e2
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(d+cB<<1))))
	e5 = e4 & 511
	if e5 < aB {
		e2 = cB
		e3 = e4
		goto bQ
	}
	if aB != e5 {
		cC = b1
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	cC = cB
ai:
	cD = 1
	cE = d + cC<<(uint(cD)%32)
	ik = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	e6 = int32(uint32(ik) >> 9)
	if e6 == cD {
		p = cD
		goto e
	}
	e7 = 2
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(cE+e7))))
	if e6 == e7 {
		p = e8
		goto e
	}
	il = int32(*(*uint16)(unsafe.Add(a, uint32(cE+4))))
	p = il<<16 | e8
e:
	N = p
ak:
	if N == 1 {
		goto bR
	}
	cF = N & 65535
	if 4096 <= uint32(cF) {
		b2 = N & -67044352
		goto al
	}
	if uint32(e) < uint32(cF) {
		b2 = N & -458760
		goto al
	}
	if uint32(cF) <= 3071 {
		goto bS
	}
	e9 = 0
bT:
	b2 = e9
al:
	if b2 == 0 {
		goto a0
	}
	goto bL
a2:
	eJ = aw << 1
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(l1+eJ))))
	if eK != 0 {
		C = eK
		goto q
	}
	eL = 0
	if base.B2i32(eg == eL)|base.B2i32(uint32((bt-58)&255) <= 245) != eL {
		ia = int32(*(*uint16)(unsafe.Add(a, uint32(d+eJ))))
		bZ = aw
		ax = ia
		goto K
	}
	f = -2
	goto a
P:
	eQ = 1
	eR = av + 2
	if base.B2i32(bX <= eR)&base.B2i32(0 <= bX) != 0 {
		o = eQ
		b0 = aw
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 3
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l5+bY))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l5+eR))))
	cy = base.I32_extend8_s(eT)
	if base.B2i32(bt != -30)|base.B2i32(eS != 128)|base.B2i32(-65 < cy) == 0 {
		goto bU
	}
	if base.B2i32(bt != -17)|base.B2i32(eS != 191) != 0 {
		o = eQ
		b0 = aw
		goto y
	}
	eU = 239
	if cy == -66 {
		o = 3
		b0 = eU
		goto y
	}
	if cy == -65 {
		goto bV
	}
	eV = 1
bW:
	bZ = eU
	ax = eV
	goto K
bU:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(d+eT<<1)+512)))
	bZ = 226
	ax = ic
	goto K
bV:
	eV = 64680
	goto bW
bM:
	C = o & 4088
	goto q
bN:
	id = *(*int32)(unsafe.Add(a, uint32(d+o&1023<<1+896)))
	N = id
	goto ak
bO:
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ie - 1
	N = 2
	goto ak
bP:
	if az != 0 {
		goto bX
	}
	if 0 <= ay {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = K
	aB = -1
	bu = L
	goto C
aj:
	aA = 1
	cA = K + 2
	if base.B2i32(ay <= cA)&base.B2i32(0 <= ay) != 0 {
		p = aA
		goto e
	}
	eZ = az - 226
	if eZ != 0 {
		goto bZ
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l5+L))))
	if ig != 128 {
		p = aA
		goto e
	}
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(l5+cA))))
	if -65 < e0 {
		p = aA
		goto e
	}
	e1 = e0&255 | 256
b0:
	aB = e1
	bu = K + 3
	goto C
b1:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(l5+L))))
	if ih != 191 {
		p = aA
		goto e
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cA))))
	if ii&254 != 190 {
		p = aA
		goto e
	}
	e1 = -1
	goto b0
bZ:
	if eZ == 13 {
		goto b1
	}
	p = aA
	goto e
bX:
	aB = az
	bu = L
	goto C
bY:
	aB = az
	bu = L
	goto C
bR:
	f = -2
	goto a
bS:
	e9 = N
	goto bT
Q:
	goto a5
a3:
	cG = 0
	if base.B2i32(i == 2) == cG {
		bP = cG
		bQ = cG
		goto N
	}
	goto Q
a4:
	if uint32(fb) < uint32(fc) {
		goto b2
	}
	fd = 1
b3:
	f = fd
	goto a
b2:
	fd = -1
	goto b3
L:
	if l2&1024 == 0 {
		goto M
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(c))) = b8
	b9 = b8
	ca = b8
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b9 != 0 {
		k = b9
		goto r
	}
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bA == iG {
		goto b5
	}
	c9 = bA + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c9
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bA))))
	if 0 <= base.I32_extend8_s(aM) {
		goto b6
	}
	if uint32(aM) <= 197 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA + 3
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l3+c9+1))))
	if aM != 226 {
		goto b8
	}
	da = d + fW<<1 + 512
an:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(da))))
	if 3071 < uint32(db) {
		W = db
		goto b9
	}
	aN = db
ca:
	dc = c + 4
	dd = c + 12
	if uint32(aN-3072) < 4294965248 {
		u = aN
		goto f
	}
	if 2048 <= uint32(aN) {
		goto cb
	}
	aO = *(*int32)(unsafe.Add(a, uint32(dd)))
	fX = 0
	if aM|base.B2i32(fX <= aO) == fX {
		goto cc
	}
	cb = aN&1023 + 448
	U = *(*int32)(unsafe.Add(a, uint32(dc)))
	if U == aO {
		dg = cb
		goto ao
	}
	V = U + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l3+U))))
	fY = base.I32_extend8_s(aP)
	if 0 <= fY {
		goto cd
	}
	if base.B2i32(V == aO)|base.B2i32(uint32((fY+58)&255) < 252) != 0 {
		goto ap
	}
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(l3+V))))
	if -65 < fZ {
		goto ap
	}
	aR = fZ&255 + aP<<6 - 12416
	bB = U + 2
D:
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(d+cb<<1))))
	f3 = cb
	f4 = iN
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(uint32(f4)>>9) + f3
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(d+df<<1))))
	f6 = f5 & 511
	if f6 < aR {
		f3 = df
		f4 = f5
		goto ce
	}
	if aR != f6 {
		dg = cb
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = bB
	dg = df
ao:
	dh = 1
	di = d + dg<<(uint(dh)%32)
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	f7 = int32(uint32(iO) >> 9)
	if f7 == dh {
		u = dh
		goto f
	}
	f8 = 2
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(di+f8))))
	if f7 == f8 {
		u = f9
		goto f
	}
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(di+4))))
	u = iP<<16 | f9
f:
	E = u
aq:
	if 65535 < uint32(E) {
		goto cf
	}
	W = E
b9:
	if 4096 <= uint32(W) {
		goto cg
	}
	if uint32(W) <= uint32(e) {
		goto ch
	}
	k = 8
r:
	if ca != 0 {
		D = ca
		goto s
	}
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC == iQ {
		goto cj
	}
	dj = bC + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dj
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bC+l5))))
	if 0 <= base.I32_extend8_s(aT) {
		goto ck
	}
	if uint32(aT) <= 197 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 3
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dj+1))))
	if aT != 226 {
		goto cm
	}
	dk = d + gd<<1 + 512
ar:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	if 3071 < uint32(dl) {
		Z = dl
		goto cn
	}
	aU = dl
co:
	dm = c + 8
	if uint32(aU-3072) < 4294965248 {
		v = aU
		goto g
	}
	if 2048 <= uint32(aU) {
		goto cp
	}
	aV = *(*int32)(unsafe.Add(a, uint32(dm)))
	ge = 0
	if aT|base.B2i32(ge <= aV) == ge {
		goto cq
	}
	cc = aU&1023 + 448
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X == aV {
		dp = cc
		goto as
	}
	Y = X + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l5+X))))
	gf = base.I32_extend8_s(aW)
	if 0 <= gf {
		goto cr
	}
	if base.B2i32(Y == aV)|base.B2i32(uint32((gf+58)&255) < 252) != 0 {
		goto at
	}
	gg = int32(*(*int8)(unsafe.Add(a, uint32(l5+Y))))
	if -65 < gg {
		goto at
	}
	aY = gg&255 + aW<<6 - 12416
	bD = X + 2
E:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(d+cc<<1))))
	gk = cc
	gl = iX
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = int32(uint32(gl)>>9) + gk
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(d+do<<1))))
	gn = gm & 511
	if gn < aY {
		gk = do
		gl = gm
		goto cs
	}
	if aY != gn {
		dp = cc
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	dp = do
as:
	dq = 1
	dr = d + dp<<(uint(dq)%32)
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	gp = int32(uint32(iY) >> 9)
	if gp == dq {
		v = dq
		goto g
	}
	gq = 2
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(dr+gq))))
	if gp == gq {
		v = gr
		goto g
	}
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(dr+4))))
	v = iZ<<16 | gr
g:
	F = v
au:
	if 65535 < uint32(F) {
		goto ct
	}
	Z = F
cn:
	if 4096 <= uint32(Z) {
		goto cu
	}
	if uint32(Z) <= uint32(e) {
		goto cv
	}
	D = 8
s:
	if k == D {
		goto cw
	}
	gv = 65535
	dt = k & gv
	du = D & gv
	if dt != du {
		goto cx
	}
	if k == 2 {
		goto M
	}
	gy = 16
	b9 = int32(uint32(k) >> (uint(gy) % 32))
	ca = int32(uint32(D) >> (uint(gy) % 32))
	goto am
cy:
	if uint32(fS) < uint32(fT) {
		goto cz
	}
	fV = 1
cA:
	f = fV
	goto a
a6:
	g = 2
	goto l
U:
	cK = fg & 992
	if uint32(cK) < 384 {
		goto cB
	}
	fh = cK<<16 + 2097344
cC:
	g = fh
	goto l
a9:
	if ff == 190 {
		O = 3
		goto ba
	}
	fg = 64680
	goto U
a7:
	cI = d + aC<<1
	goto T
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bw + 2
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cH))))
	cI = d + aC<<7 + in<<1 - 24832
	goto T
cB:
	fh = cK + 32
	goto cC
bb:
	io = *(*int32)(unsafe.Add(a, uint32(d+O&1023<<1+896)))
	r = io
	goto X
bc:
	ip = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ip - 1
	r = 2
	goto X
bd:
	if aE != 0 {
		goto cD
	}
	if 0 <= aD {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = P
	aG = -1
	bx = Q
	goto z
W:
	aF = 1
	cN = P + 2
	if base.B2i32(aD <= cN)&base.B2i32(0 <= aD) != 0 {
		q = aF
		goto b
	}
	fm = aE - 226
	if fm != 0 {
		goto cF
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l3+Q))))
	if iq != 128 {
		q = aF
		goto b
	}
	fn = int32(*(*int8)(unsafe.Add(a, uint32(l3+cN))))
	if -65 < fn {
		q = aF
		goto b
	}
	fo = fn&255 | 256
cG:
	aG = fo
	bx = P + 3
	goto z
cH:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l3+Q))))
	if ir != 191 {
		q = aF
		goto b
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l3+cN))))
	if is&254 != 190 {
		q = aF
		goto b
	}
	fo = -1
	goto cG
cF:
	if fm == 13 {
		goto cH
	}
	q = aF
	goto b
cD:
	aG = aE
	bx = Q
	goto z
cE:
	aG = aE
	bx = Q
	goto z
bf:
	if 4096 <= uint32(r) {
		goto cI
	}
	if uint32(e) < uint32(r) {
		g = fi
		goto l
	}
	if uint32(r) <= 3071 {
		goto cJ
	}
	cT = 0
cK:
	if cT == 0 {
		goto S
	}
	g = cT
	goto l
cI:
	cS = r & 992
	if uint32(cS) < 384 {
		goto cL
	}
	fw = cS<<16 + 2097344
cM:
	g = fw
	goto l
cL:
	fw = cS + 32
	goto cM
cJ:
	cT = r
	goto cK
bg:
	if uint32(e) < uint32(fx) {
		goto cN
	}
	cU = 0
cO:
	if cU == 0 {
		goto S
	}
	g = cU
	goto l
cN:
	cU = 12583104
	goto cO
bh:
	j = 2
	goto m
aa:
	cY = fz & 992
	if uint32(cY) < 384 {
		goto cP
	}
	fA = cY<<16 + 2097344
cQ:
	j = fA
	goto m
bk:
	if fy == 190 {
		R = 3
		goto bl
	}
	fz = 64680
	goto aa
bi:
	cW = d + aH<<1
	goto Z
bj:
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 2
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l5+cV))))
	cW = d + aH<<7 + ix<<1 - 24832
	goto Z
cP:
	fA = cY + 32
	goto cQ
bm:
	iy = *(*int32)(unsafe.Add(a, uint32(d+R&1023<<1+896)))
	t = iy
	goto ad
bn:
	iz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = iz - 1
	t = 2
	goto ad
bo:
	if aJ != 0 {
		goto cR
	}
	if 0 <= aI {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = S
	aL = -1
	bz = T
	goto A
ac:
	aK = 1
	c0 = S + 2
	if base.B2i32(aI <= c0)&base.B2i32(0 <= aI) != 0 {
		s = aK
		goto c
	}
	fF = aJ - 226
	if fF != 0 {
		goto cT
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l5+T))))
	if iA != 128 {
		s = aK
		goto c
	}
	fG = int32(*(*int8)(unsafe.Add(a, uint32(l5+c0))))
	if -65 < fG {
		s = aK
		goto c
	}
	fH = fG&255 | 256
cU:
	aL = fH
	bz = S + 3
	goto A
cV:
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l5+T))))
	if iB != 191 {
		s = aK
		goto c
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l5+c0))))
	if iC&254 != 190 {
		s = aK
		goto c
	}
	fH = -1
	goto cU
cT:
	if fF == 13 {
		goto cV
	}
	s = aK
	goto c
cR:
	aL = aJ
	bz = T
	goto A
cS:
	aL = aJ
	bz = T
	goto A
bq:
	if 4096 <= uint32(t) {
		goto cW
	}
	if uint32(e) < uint32(t) {
		j = fB
		goto m
	}
	if uint32(t) <= 3071 {
		goto cX
	}
	c6 = 0
cY:
	if c6 == 0 {
		goto Y
	}
	j = c6
	goto m
cW:
	c5 = t & 992
	if uint32(c5) < 384 {
		goto cZ
	}
	fP = c5<<16 + 2097344
c0:
	j = fP
	goto m
cZ:
	fP = c5 + 32
	goto c0
cX:
	c6 = t
	goto cY
br:
	if uint32(e) < uint32(fQ) {
		goto c1
	}
	c7 = 0
c2:
	if c7 == 0 {
		goto Y
	}
	j = c7
	goto m
c1:
	c7 = 12583104
	goto c2
bs:
	c8 = 0
	if base.B2i32(g == 2) == c8 {
		b4 = c8
		b5 = c8
		goto R
	}
	goto L
bt:
	if l2&2048 == 0 {
		goto cy
	}
	f = -2
	goto a
cz:
	fV = -1
	goto cA
M:
	if uint32(eh) < 8192 {
		goto c3
	}
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gz
	*(*int32)(unsafe.Add(a, uint32(c))) = gz
	a0 = l2 & 1536
	i0 = base.B2i32(a0 == 512)
	if a0 == 512 {
		goto c4
	}
	dv = 32
c5:
	if a0 == 512 {
		goto c6
	}
	dw = 458759
c7:
	if a0 == 512 {
		goto c8
	}
	dx = 2097184
c9:
	gA = 0
	cd = gA
	ce = gA
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cd != 0 {
		h = cd
		goto n
	}
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bE == i1 {
		goto db
	}
	dy = bE + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dy
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bE))))
	if 0 <= base.I32_extend8_s(a1) {
		goto dc
	}
	if uint32(a1) <= 197 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bE + 3
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dy+1))))
	if a1 != 226 {
		goto de
	}
	dz = d + gB<<1 + 512
aw:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(dz))))
	if 3071 < uint32(dA) {
		ad = dA
		goto df
	}
	a2 = dA
dg:
	dB = c + 4
	dC = c + 12
	if uint32(a2-3072) < 4294965248 {
		w = a2
		goto h
	}
	if 2048 <= uint32(a2) {
		goto dh
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(dC)))
	gC = 0
	if a1|base.B2i32(gC <= a3) == gC {
		goto di
	}
	cf = a2&1023 + 448
	aa = *(*int32)(unsafe.Add(a, uint32(dB)))
	if aa == a3 {
		dF = cf
		goto ax
	}
	ab = aa + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aa))))
	gD = base.I32_extend8_s(a4)
	if 0 <= gD {
		goto dj
	}
	if base.B2i32(ab == a3)|base.B2i32(uint32((gD+58)&255) < 252) != 0 {
		goto ay
	}
	gE = int32(*(*int8)(unsafe.Add(a, uint32(l3+ab))))
	if -65 < gE {
		goto ay
	}
	a6 = gE&255 + a4<<6 - 12416
	bF = aa + 2
F:
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(d+cf<<1))))
	gI = cf
	gJ = i8
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = int32(uint32(gJ)>>9) + gI
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(d+dE<<1))))
	gL = gK & 511
	if gL < a6 {
		gI = dE
		gJ = gK
		goto dk
	}
	if a6 != gL {
		dF = cf
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = bF
	dF = dE
ax:
	dG = 1
	dH = d + dF<<(uint(dG)%32)
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(dH))))
	gM = int32(uint32(i9) >> 9)
	if gM == dG {
		w = dG
		goto h
	}
	gN = 2
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(dH+gN))))
	if gM == gN {
		w = gO
		goto h
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(dH+4))))
	w = ja<<16 | gO
h:
	ac = w
az:
	if 65535 < uint32(ac) {
		goto dl
	}
	ad = ac
df:
	if 4096 <= uint32(ad) {
		cg = ad
		goto aA
	}
	if uint32(ad) <= uint32(e) {
		goto dm
	}
	h = ad&7 | dv
n:
	if ce != 0 {
		y = ce
		goto o
	}
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bG == jb {
		goto do
	}
	dJ = bG + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(bG+l5))))
	if 0 <= base.I32_extend8_s(a7) {
		goto dp
	}
	if uint32(a7) <= 197 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 3
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dJ+1))))
	if a7 != 226 {
		goto dr
	}
	dK = d + gU<<1 + 512
aB:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(dK))))
	if 3071 < uint32(dL) {
		ah = dL
		goto ds
	}
	a8 = dL
dt:
	dM = c + 8
	if uint32(a8-3072) < 4294965248 {
		x = a8
		goto i
	}
	if 2048 <= uint32(a8) {
		goto du
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	gV = 0
	if a7|base.B2i32(gV <= a9) == gV {
		goto dv
	}
	ch = a8&1023 + 448
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae == a9 {
		dP = ch
		goto aC
	}
	af = ae + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l5+ae))))
	gW = base.I32_extend8_s(ba)
	if 0 <= gW {
		goto dw
	}
	if base.B2i32(af == a9)|base.B2i32(uint32((gW+58)&255) < 252) != 0 {
		goto aD
	}
	gX = int32(*(*int8)(unsafe.Add(a, uint32(l5+af))))
	if -65 < gX {
		goto aD
	}
	bc = gX&255 + ba<<6 - 12416
	bH = ae + 2
G:
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(d+ch<<1))))
	g1 = ch
	g2 = ji
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = int32(uint32(g2)>>9) + g1
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(d+dO<<1))))
	g4 = g3 & 511
	if g4 < bc {
		g1 = dO
		g2 = g3
		goto dx
	}
	if bc != g4 {
		dP = ch
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	dP = dO
aC:
	dQ = 1
	dR = d + dP<<(uint(dQ)%32)
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	g5 = int32(uint32(jj) >> 9)
	if g5 == dQ {
		x = dQ
		goto i
	}
	g6 = 2
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(dR+g6))))
	if g5 == g6 {
		x = g7
		goto i
	}
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(dR+4))))
	x = jk<<16 | g7
i:
	ag = x
aE:
	if 65535 < uint32(ag) {
		goto dy
	}
	ah = ag
ds:
	if 4096 <= uint32(ah) {
		ci = ah
		goto aF
	}
	if uint32(ah) <= uint32(e) {
		goto dz
	}
	y = ah&7 | dv
o:
	if h == y {
		goto dA
	}
	hd = 65535
	bI = h & hd
	bJ = y & hd
	if bI != bJ {
		goto dB
	}
	if h == 2 {
		goto aG
	}
	hj = 16
	cd = int32(uint32(h) >> (uint(hj) % 32))
	ce = int32(uint32(y) >> (uint(hj) % 32))
	goto av
dC:
	k = aS
	goto r
b5:
	k = 2
	goto r
t:
	if aS == 0 {
		goto b4
	}
	goto dC
ch:
	if uint32(W) <= 3071 {
		goto dD
	}
	gc = 0
dE:
	aS = gc
	goto t
cf:
	gb = E & 65535
	if 4096 <= uint32(gb) {
		goto dF
	}
	if uint32(gb) <= uint32(e) {
		aS = 0
		goto t
	}
	k = 524296
	goto r
b8:
	if fW == 190 {
		aN = 3
		goto ca
	}
	k = 8
	goto r
b6:
	da = d + aM<<1
	goto an
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA + 2
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l3+c9))))
	da = d + aM<<7 + iH<<1 - 24832
	goto an
cb:
	iI = *(*int32)(unsafe.Add(a, uint32(d+aN&1023<<1+896)))
	E = iI
	goto aq
cc:
	iJ = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = iJ - 1
	E = 2
	goto aq
cd:
	if aP != 0 {
		goto dG
	}
	if 0 <= aO {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = U
	aR = -1
	bB = V
	goto D
ap:
	aQ = 1
	de = U + 2
	if base.B2i32(aO <= de)&base.B2i32(0 <= aO) != 0 {
		u = aQ
		goto f
	}
	f0 = aP - 226
	if f0 != 0 {
		goto dI
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l3+V))))
	if iK != 128 {
		u = aQ
		goto f
	}
	f1 = int32(*(*int8)(unsafe.Add(a, uint32(l3+de))))
	if -65 < f1 {
		u = aQ
		goto f
	}
	f2 = f1&255 | 256
dJ:
	aR = f2
	bB = U + 3
	goto D
dK:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(l3+V))))
	if iL != 191 {
		u = aQ
		goto f
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(l3+de))))
	if iM&254 != 190 {
		u = aQ
		goto f
	}
	f2 = -1
	goto dJ
dI:
	if f0 == 13 {
		goto dK
	}
	u = aQ
	goto f
dG:
	aR = aP
	bB = V
	goto D
dH:
	aR = aP
	bB = V
	goto D
cg:
	ga = W & 24
	if base.B2i32(bv == 0)|base.B2i32(uint32(W&896) < 384) != 0 {
		aS = ga
		goto t
	}
	k = ga | 524288
	goto r
dF:
	if bv|base.B2i32(67108863 < uint32(E)) == 0 {
		aS = E & 24
		goto t
	}
	aS = E & 1572888
	goto t
dD:
	gc = W
	goto dE
dL:
	D = aZ
	goto s
cj:
	D = 2
	goto s
u:
	if aZ == 0 {
		goto ci
	}
	goto dL
cv:
	if uint32(Z) <= 3071 {
		goto dM
	}
	gu = 0
dN:
	aZ = gu
	goto u
ct:
	gt = F & 65535
	if 4096 <= uint32(gt) {
		goto dO
	}
	if uint32(gt) <= uint32(e) {
		aZ = 0
		goto u
	}
	D = 524296
	goto s
cm:
	if gd == 190 {
		aU = 3
		goto co
	}
	D = 8
	goto s
ck:
	dk = d + aT<<1
	goto ar
cl:
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 2
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dj))))
	dk = d + aT<<7 + iR<<1 - 24832
	goto ar
cp:
	iS = *(*int32)(unsafe.Add(a, uint32(d+aU&1023<<1+896)))
	F = iS
	goto au
cq:
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = iT - 1
	F = 2
	goto au
cr:
	if aW != 0 {
		goto dP
	}
	if 0 <= aV {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = X
	aY = -1
	bD = Y
	goto E
at:
	aX = 1
	dn = X + 2
	if base.B2i32(aV <= dn)&base.B2i32(0 <= aV) != 0 {
		v = aX
		goto g
	}
	gh = aW - 226
	if gh != 0 {
		goto dR
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(l5+Y))))
	if iU != 128 {
		v = aX
		goto g
	}
	gi = int32(*(*int8)(unsafe.Add(a, uint32(l5+dn))))
	if -65 < gi {
		v = aX
		goto g
	}
	gj = gi&255 | 256
dS:
	aY = gj
	bD = X + 3
	goto E
dT:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(l5+Y))))
	if iV != 191 {
		v = aX
		goto g
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dn))))
	if iW&254 != 190 {
		v = aX
		goto g
	}
	gj = -1
	goto dS
dR:
	if gh == 13 {
		goto dT
	}
	v = aX
	goto g
dP:
	aY = aW
	bD = Y
	goto E
dQ:
	aY = aW
	bD = Y
	goto E
cu:
	gs = Z & 24
	if base.B2i32(bv == 0)|base.B2i32(uint32(Z&896) < 384) != 0 {
		aZ = gs
		goto u
	}
	D = gs | 524288
	goto s
dO:
	if bv|base.B2i32(67108863 < uint32(F)) == 0 {
		aZ = F & 24
		goto u
	}
	aZ = F & 1572888
	goto u
dM:
	gu = Z
	goto dN
cw:
	ds = 0
	if base.B2i32(k == 2) == ds {
		b9 = ds
		ca = ds
		goto am
	}
	goto M
cx:
	if l2&256 == 0 {
		goto dU
	}
	if uint32(dt) < uint32(du) {
		goto dV
	}
	gx = -1
dW:
	f = gx
	goto a
dU:
	if uint32(dt) < uint32(du) {
		goto dX
	}
	gw = 1
dY:
	f = gw
	goto a
dX:
	gw = -1
	goto dY
dV:
	gx = 1
	goto dW
c3:
	f = 0
	goto a
c4:
	dv = 40
	goto c5
c6:
	dw = 2031647
	goto c7
c8:
	dx = 2621480
	goto c9
dZ:
	if uint32(eh) < 12288 {
		goto d0
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	ck = cj
	cl = cj
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cl != 0 {
		A = cl
		goto v
	}
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bK == jl {
		goto d2
	}
	dU = bK + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dU
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bK+l3))))
	if 0 <= base.I32_extend8_s(bd) {
		goto d3
	}
	if uint32(bd) <= 197 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bK + 3
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dU+1))))
	if bd != 226 {
		goto d5
	}
	dV = d + hk<<1 + 512
aI:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(dV))))
	if 3071 < uint32(dW) {
		ak = dW
		goto d6
	}
	be = dW
d7:
	dX = c + 4
	dY = c + 12
	if uint32(be-3072) < 4294965248 {
		z = be
		goto j
	}
	if 2048 <= uint32(be) {
		goto d8
	}
	bf = *(*int32)(unsafe.Add(a, uint32(dY)))
	hl = 0
	if bd|base.B2i32(hl <= bf) == hl {
		goto d9
	}
	cm = be&1023 + 448
	ai = *(*int32)(unsafe.Add(a, uint32(dX)))
	if ai == bf {
		d1 = cm
		goto aJ
	}
	aj = ai + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ai))))
	hm = base.I32_extend8_s(bg)
	if 0 <= hm {
		goto ea
	}
	if base.B2i32(aj == bf)|base.B2i32(uint32((hm+58)&255) < 252) != 0 {
		goto aK
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(l3+aj))))
	if -65 < hn {
		goto aK
	}
	bi = hn&255 + bg<<6 - 12416
	bL = ai + 2
H:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(d+cm<<1))))
	hr = cm
	hs = js
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d0 = int32(uint32(hs)>>9) + hr
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(d+d0<<1))))
	hu = ht & 511
	if hu < bi {
		hr = d0
		hs = ht
		goto eb
	}
	if bi != hu {
		d1 = cm
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = bL
	d1 = d0
aJ:
	d2 = 1
	d3 = d + d1<<(uint(d2)%32)
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(d3))))
	hv = int32(uint32(jt) >> 9)
	if hv == d2 {
		z = d2
		goto j
	}
	hw = 2
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(d3+hw))))
	if hv == hw {
		z = hx
		goto j
	}
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(d3+4))))
	z = ju<<16 | hx
j:
	bj = z
aL:
	if 65535 < uint32(bj) {
		goto ec
	}
	ak = bj
d6:
	if 4096 <= uint32(ak) {
		hy = ak
		goto aM
	}
	if uint32(ak) <= uint32(e) {
		goto ed
	}
	A = 64512
v:
	if ck != 0 {
		G = ck
		goto w
	}
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	jv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bM == jv {
		goto ef
	}
	d5 = bM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bM+l5))))
	if 0 <= base.I32_extend8_s(bk) {
		goto eg
	}
	if uint32(bk) <= 197 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 3
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(d5+l5+1))))
	if bk != 226 {
		goto ei
	}
	d6 = d + hB<<1 + 512
aN:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(d6))))
	if 3071 < uint32(d7) {
		an = d7
		goto ej
	}
	bl = d7
ek:
	d8 = c + 8
	if uint32(bl-3072) < 4294965248 {
		B = bl
		goto k
	}
	if 2048 <= uint32(bl) {
		goto el
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d8)))
	hC = 0
	if bk|base.B2i32(hC <= bm) == hC {
		goto em
	}
	cn = bl&1023 + 448
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al == bm {
		eb = cn
		goto aO
	}
	am = al + 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l5+al))))
	hD = base.I32_extend8_s(bn)
	if 0 <= hD {
		goto en
	}
	if base.B2i32(am == bm)|base.B2i32(uint32((hD+58)&255) < 252) != 0 {
		goto aP
	}
	hE = int32(*(*int8)(unsafe.Add(a, uint32(l5+am))))
	if -65 < hE {
		goto aP
	}
	bp = hE&255 + bn<<6 - 12416
	bN = al + 2
I:
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(d+cn<<1))))
	hI = cn
	hJ = jC
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(uint32(hJ)>>9) + hI
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(d+ea<<1))))
	hL = hK & 511
	if hL < bp {
		hI = ea
		hJ = hK
		goto eo
	}
	if bp != hL {
		eb = cn
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	eb = ea
aO:
	ec = 1
	ed = d + eb<<(uint(ec)%32)
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	hM = int32(uint32(jD) >> 9)
	if hM == ec {
		B = ec
		goto k
	}
	hN = 2
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(ed+hN))))
	if hM == hN {
		B = hO
		goto k
	}
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(ed+4))))
	B = jE<<16 | hO
k:
	bq = B
aQ:
	if 65535 < uint32(bq) {
		goto ep
	}
	an = bq
ej:
	if 4096 <= uint32(an) {
		hP = an
		goto aR
	}
	if uint32(an) <= uint32(e) {
		goto eq
	}
	G = 64512
w:
	if G == A {
		goto er
	}
	hS = 65535
	hT = A & hS
	hU = G & hS
	if hT != hU {
		goto es
	}
	if A == 2 {
		goto aS
	}
	hW = 16
	ck = int32(uint32(G) >> (uint(hW) % 32))
	cl = int32(uint32(A) >> (uint(hW) % 32))
	goto aH
et:
	h = dI
	goto n
db:
	h = 2
	goto n
aT:
	if dI == 0 {
		goto da
	}
	goto et
dm:
	if uint32(ad) <= 3071 {
		goto eu
	}
	gT = 0
ev:
	dI = gT
	goto aT
dl:
	gS = ac & 65535
	if 4096 <= uint32(gS) {
		goto ew
	}
	if uint32(gS) <= uint32(e) {
		dI = 0
		goto aT
	}
	h = ac&458759 | dx
	goto n
aA:
	gP = cg & 896
	if a0 == 512 {
		goto ex
	}
	if 383 < uint32(gP) {
		goto ey
	}
	gR = 32
ez:
	h = cg&7 | gR
	goto n
de:
	if gB == 190 {
		a2 = 3
		goto dg
	}
	cg = 64680
	goto aA
dc:
	dz = d + a1<<1
	goto aw
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bE + 2
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dy))))
	dz = d + a1<<7 + i2<<1 - 24832
	goto aw
dh:
	i3 = *(*int32)(unsafe.Add(a, uint32(d+a2&1023<<1+896)))
	ac = i3
	goto az
di:
	i4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = i4 - 1
	ac = 2
	goto az
dj:
	if a4 != 0 {
		goto eA
	}
	if 0 <= a3 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = aa
	a6 = -1
	bF = ab
	goto F
ay:
	a5 = 1
	dD = aa + 2
	if base.B2i32(a3 <= dD)&base.B2i32(0 <= a3) != 0 {
		w = a5
		goto h
	}
	gF = a4 - 226
	if gF != 0 {
		goto eC
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ab))))
	if i5 != 128 {
		w = a5
		goto h
	}
	gG = int32(*(*int8)(unsafe.Add(a, uint32(l3+dD))))
	if -65 < gG {
		w = a5
		goto h
	}
	gH = gG&255 | 256
eD:
	a6 = gH
	bF = aa + 3
	goto F
eE:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ab))))
	if i6 != 191 {
		w = a5
		goto h
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dD))))
	if i7&254 != 190 {
		w = a5
		goto h
	}
	gH = -1
	goto eD
eC:
	if gF == 13 {
		goto eE
	}
	w = a5
	goto h
eA:
	a6 = a4
	bF = ab
	goto F
eB:
	a6 = a4
	bF = ab
	goto F
ex:
	if 383 < uint32(gP) {
		goto eF
	}
	gQ = 32
eG:
	h = cg&31 | gQ
	goto n
eF:
	gQ = 2621472
	goto eG
ey:
	gR = 2097184
	goto ez
ew:
	h = ac&dw | 2097184
	goto n
eu:
	gT = ad
	goto ev
eH:
	y = dS
	goto o
do:
	y = 2
	goto o
aU:
	if dS == 0 {
		goto dn
	}
	goto eH
dz:
	if uint32(ah) <= 3071 {
		goto eI
	}
	hc = 0
eJ:
	dS = hc
	goto aU
dy:
	hb = ag & 65535
	if 4096 <= uint32(hb) {
		goto eK
	}
	if uint32(hb) <= uint32(e) {
		dS = 0
		goto aU
	}
	y = ag&458759 | dx
	goto o
aF:
	g8 = ci & 896
	if a0 == 512 {
		goto eL
	}
	if 383 < uint32(g8) {
		goto eM
	}
	ha = 32
eN:
	y = ci&7 | ha
	goto o
dr:
	if gU == 190 {
		a8 = 3
		goto dt
	}
	ci = 64680
	goto aF
dp:
	dK = d + a7<<1
	goto aB
dq:
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 2
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dJ))))
	dK = d + a7<<7 + jc<<1 - 24832
	goto aB
du:
	jd = *(*int32)(unsafe.Add(a, uint32(d+a8&1023<<1+896)))
	ag = jd
	goto aE
dv:
	je = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = je - 1
	ag = 2
	goto aE
dw:
	if ba != 0 {
		goto eO
	}
	if 0 <= a9 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ae
	bc = -1
	bH = af
	goto G
aD:
	bb = 1
	dN = ae + 2
	if base.B2i32(a9 <= dN)&base.B2i32(0 <= a9) != 0 {
		x = bb
		goto i
	}
	gY = ba - 226
	if gY != 0 {
		goto eQ
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l5+af))))
	if jf != 128 {
		x = bb
		goto i
	}
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(l5+dN))))
	if -65 < gZ {
		x = bb
		goto i
	}
	g0 = gZ&255 | 256
eR:
	bc = g0
	bH = ae + 3
	goto G
eS:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(l5+af))))
	if jg != 191 {
		x = bb
		goto i
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(l5+dN))))
	if jh&254 != 190 {
		x = bb
		goto i
	}
	g0 = -1
	goto eR
eQ:
	if gY == 13 {
		goto eS
	}
	x = bb
	goto i
eO:
	bc = ba
	bH = af
	goto G
eP:
	bc = ba
	bH = af
	goto G
eL:
	if 383 < uint32(g8) {
		goto eT
	}
	g9 = 32
eU:
	y = ci&31 | g9
	goto o
eT:
	g9 = 2621472
	goto eU
eM:
	ha = 2097184
	goto eN
eK:
	y = ag&dw | 2097184
	goto o
eI:
	hc = ah
	goto eJ
aG:
	goto dZ
dA:
	dT = 0
	if base.B2i32(h == 2) == dT {
		cd = dT
		ce = dT
		goto av
	}
	goto aG
dB:
	if l2&1792 == 768 {
		goto eV
	}
	hg = bJ
	hh = bI
eW:
	if uint32(hh) < uint32(hg) {
		goto eX
	}
	hi = 1
eY:
	f = hi
	goto a
eV:
	if 3 < uint32(bJ) {
		goto eZ
	}
	he = bJ
e0:
	if 3 < uint32(bI) {
		goto e1
	}
	hf = bI
e2:
	hg = he
	hh = hf
	goto eW
eZ:
	he = bJ ^ 24
	goto e0
e1:
	hf = bI ^ 24
	goto e2
eX:
	hi = -1
	goto eY
d0:
	f = 0
	goto a
aS:
	f = 0
	goto a
e3:
	A = d4
	goto v
d2:
	A = 2
	goto v
aV:
	if d4 == 0 {
		goto d1
	}
	goto e3
ed:
	if 3071 < uint32(ak) {
		goto e4
	}
	hA = ak
e5:
	d4 = hA
	goto aV
ec:
	if uint32(bj&65535) <= uint32(e) {
		d4 = bj & -458760
		goto aV
	}
	A = -67044352
	goto v
aM:
	if 383 < uint32(hy&896) {
		goto e6
	}
	hz = 64512
e7:
	A = hz
	goto v
d5:
	if hk == 190 {
		be = 3
		goto d7
	}
	hy = 64680
	goto aM
d3:
	dV = d + bd<<1
	goto aI
d4:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bK + 2
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dU))))
	dV = d + bd<<7 + jm<<1 - 24832
	goto aI
d8:
	jn = *(*int32)(unsafe.Add(a, uint32(d+be&1023<<1+896)))
	bj = jn
	goto aL
d9:
	jo = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = jo - 1
	bj = 2
	goto aL
ea:
	if bg != 0 {
		goto e8
	}
	if 0 <= bf {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = ai
	bi = -1
	bL = aj
	goto H
aK:
	bh = 1
	dZ = ai + 2
	if base.B2i32(bf <= dZ)&base.B2i32(0 <= bf) != 0 {
		z = bh
		goto j
	}
	ho = bg - 226
	if ho != 0 {
		goto fa
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aj))))
	if jp != 128 {
		z = bh
		goto j
	}
	hp = int32(*(*int8)(unsafe.Add(a, uint32(l3+dZ))))
	if -65 < hp {
		z = bh
		goto j
	}
	hq = hp&255 | 256
fb:
	bi = hq
	bL = ai + 3
	goto H
fc:
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aj))))
	if jq != 191 {
		z = bh
		goto j
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(l3+dZ))))
	if jr&254 != 190 {
		z = bh
		goto j
	}
	hq = -1
	goto fb
fa:
	if ho == 13 {
		goto fc
	}
	z = bh
	goto j
e8:
	bi = bg
	bL = aj
	goto H
e9:
	bi = bg
	bL = aj
	goto H
e6:
	hz = -67044352
	goto e7
e4:
	hA = ak & 4088
	goto e5
fd:
	G = ee
	goto w
ef:
	G = 2
	goto w
aW:
	if ee == 0 {
		goto ee
	}
	goto fd
eq:
	if 3071 < uint32(an) {
		goto fe
	}
	hR = an
ff:
	ee = hR
	goto aW
ep:
	if uint32(bq&65535) <= uint32(e) {
		ee = bq & -458760
		goto aW
	}
	G = -67044352
	goto w
aR:
	if 383 < uint32(hP&896) {
		goto fg
	}
	hQ = 64512
fh:
	G = hQ
	goto w
ei:
	if hB == 190 {
		bl = 3
		goto ek
	}
	hP = 64680
	goto aR
eg:
	d6 = d + bk<<1
	goto aN
eh:
	*(*int32)(unsafe.Add(a, uint32(c))) = bM + 2
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(d5+l5))))
	d6 = d + bk<<7 + jw<<1 - 24832
	goto aN
el:
	jx = *(*int32)(unsafe.Add(a, uint32(d+bl&1023<<1+896)))
	bq = jx
	goto aQ
em:
	jy = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = jy - 1
	bq = 2
	goto aQ
en:
	if bn != 0 {
		goto fi
	}
	if 0 <= bm {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = al
	bp = -1
	bN = am
	goto I
aP:
	bo = 1
	d9 = al + 2
	if base.B2i32(bm <= d9)&base.B2i32(0 <= bm) != 0 {
		B = bo
		goto k
	}
	hF = bn - 226
	if hF != 0 {
		goto fk
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l5+am))))
	if jz != 128 {
		B = bo
		goto k
	}
	hG = int32(*(*int8)(unsafe.Add(a, uint32(l5+d9))))
	if -65 < hG {
		B = bo
		goto k
	}
	hH = hG&255 | 256
fl:
	bp = hH
	bN = al + 3
	goto I
fm:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(l5+am))))
	if jA != 191 {
		B = bo
		goto k
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l5+d9))))
	if jB&254 != 190 {
		B = bo
		goto k
	}
	hH = -1
	goto fl
fk:
	if hF == 13 {
		goto fm
	}
	B = bo
	goto k
fi:
	bp = bn
	bN = am
	goto I
fj:
	bp = bn
	bN = am
	goto I
fg:
	hQ = -67044352
	goto fh
fe:
	hR = an & 4088
	goto ff
er:
	co = 0
	if base.B2i32(A == 2) == co {
		ck = co
		cl = co
		goto aH
	}
	f = co
	goto a
es:
	if uint32(hT) < uint32(hU) {
		goto fn
	}
	hV = 1
fo:
	f = hV
	goto a
fn:
	hV = -1
	goto fo
	goto aS
}
func Fn18754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, gD, h, gE, n, gF, a3, gG, cz, gH, f, gI, d, gJ, gK, t int32
	var ao, cA, gL, gM, gN, gO, ap, gP, gQ, u, aq, cB, gR, gS, gT, gU int32
	var v, ar, cC, gV, gW, gX, gY, cD, as, gZ, g0, w, at, cE, g1, g2 int32
	var g3, g4, g5, cF, g6, cG, au, a4, g7, av, g8, cH, g9, cI, ha, hb int32
	var hc, hd, he, a5, hf, hg, hh, cJ, cK, hi, hj, hk, hl, hm, hn, x int32
	var aw, cL, ho, hp, hq, hr, hs, ax, cM, ht, K, ay, hu, cN, cO, cP int32
	var cQ, az, aA, cR, aB, hv, cS, aC, hw, cT, a6, cU, a7, hx, hy, y int32
	var aD, cV, hz, hA, hB, hC, L, hD, hE, z, aE, cW, hF, hG, hH, hI int32
	var hJ, a8, hK, cX, cY, hL, cZ, hM, hN, hO, hP, hQ, hR, hS, c0, hT int32
	var c1, hU, c2, c3, hV, hW, hX, c4, hY, hZ, c5, c6, h0, c7, c8, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, c9, ia, ib, ic, id, ie, ig, ih int32
	var da, db, ii, dc, ij, ik, il, im, in, io, dd, c, ip, l, iq, k int32
	var ir, de, is, df, dg, it, a9, iu, dh, e, di, iv, g, ba, iw, dj int32
	var aF, N, dk, ix, bb, aG, bc, dl, dm, dn, O, iy, do, iz, bd, be int32
	var dp, dq, bf, dr, bg, ds, dt, du, dv, dw, P, bh, iA, dx, aH, Q int32
	var dy, iB, bi, aI, bj, dz, dA, dB, R, iC, dC, iD, bk, bl, dD, dE int32
	var bm, dF, bn, dG, dH, dI, dJ, dK, S, bo, iE, dL, aJ, T, dM, iF int32
	var bp, aK, bq, dN, dO, dP, U, iG, dQ, iH, br, bs, dR, dS, bt, dT int32
	var bu, dU, dV, dW, dX, dY, V, bv, iI, dZ, aL, W, d0, iJ, bw, aM int32
	var bx, d1, d2, d3, X, iK, d4, iL, by, bz, d5, d6, bA, d7, bB, d8 int32
	var d9, ea, eb, ec, Y, bC, iM, ed, aN, Z, ee, iN, bD, aO, bE, ef int32
	var eg, eh, aa, iO, ei, iP, bF, bG, ej, ek, bH, el, bI, em, en, eo int32
	var ep, eq, ab, bJ, iQ, er, aP, ac, es, iR, bK, aQ, bL, et, eu, ev int32
	var ad, iS, ew, iT, bM, bN, ex, ey, bO, ez, bP, eA, eB, eC, eD, eE int32
	var ae, bQ, iU, eF, aR, af, eG, iV, bR, aS, bS, eH, eI, eJ, ag, iW int32
	var eK, iX, bT, bU, eL, eM, bV, eN, bW, eO, eP, eQ, eR, eS, ah, eT int32
	var iY, eU, eV, iZ, i0, i1, eW, i2, eX, eY, i3, i4, i5, eZ, i6, e0 int32
	var e1, i7, i8, i9, e2, ja, e3, e4, jb, jc, jd, e5, je, e6, e7, jf int32
	var jg, jh, e8, ji, e9, fa, jj, jk, jl, fb, jm, fc, fd, jn, jo, jp int32
	var fe, jq, ff, fg, jr, js, jt, fh, ju, fi, fj, jv, jw, jx, fk, i int32
	var jy, fl, fm, fn, jz, fo, jA, fp, fq, jB, jC, jD, fr, jE, jF, fs int32
	var jG, bX, ft, p, jH, jI, jJ, aT, fu, A, jK, bY, bZ, fv, q, jL int32
	var jM, jN, jO, jP, jQ, jR, fw, jS, jT, o, jU, jV, jW, aU, jX, jY int32
	var jZ, j0, fx, j1, j2, j3, B, aV, j4, j5, j6, j7, fy, j8, j9, fz int32
	var ka, kb, kc, kd, b0, ke, kf, fA, b1, kg, D, b2, kh, fB, fC, ki int32
	var fD, kj, aW, kk, b3, fE, b4, kl, E, b5, km, fF, fG, kn, fH, ko int32
	var aX, kp, b6, kq, kr, ks, fI, b7, kt, F, b8, ku, fJ, fK, kv, fL int32
	var kw, ai, kx, fM, b9, ky, kz, kA, fN, ca, kB, kC, fO, fP, cb, kD int32
	var G, cc, kE, fQ, fR, kF, fS, kG, aY, kH, fT, cd, kI, kJ, kK, ce int32
	var fU, fV, cf, kL, kM, cg, ch, kN, kO, fW, fX, fY, r, aj, kP, kQ int32
	var kR, kS, fZ, kT, kU, kV, C, ak, kW, kX, kY, kZ, f0, k0, k1, k2 int32
	var k3, f1, j, k4, f2, ci, cj, k5, k6, ck, f3, cl, f4, al, cm, cn int32
	var co, k7, f5, aZ, a0, f6, k8, cp, a1, cq, f7, f8, f9, am, k9, ga int32
	var la, cr, cs, gb, gc, ct, gd, cu, ge, gf, gg, gh, gi, an, cv, gj int32
	var gk, cw, cx, lb, lc, ld, le, lf, lg, gl, lh, gm, gn, li, lj, lk int32
	var ll, lm, ln, lo, lp, lq, lr, gp, ls, gq, gr, lt, lu, lv, lw, H int32
	var lx, cy, gs, s, ly, lz, lA, I, lB, gt, lC, lD, lE, lF, lG, lH int32
	var lI, lJ, lK, lL, lM, lN, lO, lP, lQ, J int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ha, hV, hY, h1, h4, h6, h8, ie, ik, im, iu, k5, li, lt, lI, lK
	_ = lM
	a2 = 0
	gD = m.G0
	h = gD - 224
	m.G0 = h
	gE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a2 < gE {
		J = a2
		goto j
	}
	if 2 <= l1 {
		goto Z
	}
	m.StepsLeft = b - 1
	n = Fn17080(m, 16)
	a = m.M
	b = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if n == 0 {
		goto aa
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cz
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 55395024
	gH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gH <= cz {
		goto ab
	}
ac:
	lO = *(*int32)(unsafe.Add(a, uint32(n)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	m.StepsLeft = b - 1
	m.T0[lP].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	J = 0
j:
	m.G0 = h + 224
	m.StepsLeft = b
	return J
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	J = a2
	goto j
a:
	m.StepsLeft = b
	return 0
aa:
	a3 = 0
	gG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a3 < gG {
		J = a3
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	J = a3
	goto j
ab:
	f = h + 160
	gI = m.G0
	d = gI - 480
	m.G0 = d
	gJ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+416)) = uint16(gJ)
	*(*int32)(unsafe.Add(a, uint32(d)+412)) = 23198628
	gK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gK {
		goto ad
	}
	m.StepsLeft = b - 1
	ap = Fn17443(m, 0, 8495680, l2)
	a = m.M
	b = m.StepsLeft
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < gQ {
		goto ae
	}
	switch l1 {
	case 0:
		cD = 8507842
		goto A
	case 1:
		goto af
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	v = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	ar = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ar)
	if ar&2 != 0 {
		goto ag
	}
	gV = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = gW
	if ar < 0 {
		goto ah
	}
ai:
	gY = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(gY)
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
g:
	if ap == 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn17405(m, ap)
	a = m.M
	b = m.StepsLeft
	id = m.ExcPending
	if id != 0 {
		goto a
	}
B:
	m.StepsLeft = b - 1
	ie = Fn17194(m, d+412)
	a = m.M
	b = m.StepsLeft
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	m.G0 = d + 480
	ih = *(*int32)(unsafe.Add(a, uint32(h)+168))
	da = int32(*(*int16)(unsafe.Add(a, uint32(h)+164)))
	if da < 0 {
		goto aj
	}
	db = da >> 5
ak:
	if db == 0 {
		goto al
	}
am:
	gv = 0
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = gv
	io = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+76)) = uint16(io)
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = dd
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 55395160
	*(*int64)(unsafe.Add(a, uint32(h)+144)) = gv
	*(*int64)(unsafe.Add(a, uint32(h)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = 23198628
	c = h + 60
	ip = m.G0
	l = ip - 16
	m.G0 = l
	iq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dd < iq {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h + 160
	k = h + 72
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ir = *(*int32)(unsafe.Add(a, uint32(c)+8))
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = int32(*(*int16)(unsafe.Add(a, uint32(de)+4)))
	if df < 0 {
		goto an
	}
	dg = df >> 5
ao:
	if dg <= ir {
		goto h
	}
	m.StepsLeft = b - 1
	Fn18752(m, c, l2)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	iu = base.B2i32(0 < a9)
	if 0 < a9 {
		goto h
	}
	if 0 < a9 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	switch dh {
	case 0, 3:
		fl = dh
		goto ap
	default:
	}
	e = h + 72
	di = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iv = m.G0
	g = iv - 112
	m.G0 = g
	if di != 10 {
		i = di
		goto c
	}
	ba = 0
	iw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if dj < ba {
		goto aq
	}
	aF = dj >> 5
ar:
	N = 1
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dk&N != 0 {
		P = 255
		goto k
	}
	ix = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = base.I32_extend16_s(dk)
	if bb < 0 {
		goto as
	}
	aG = bb >> 5
at:
	if ba < aG {
		goto au
	}
	bc = aG
av:
	dl = aG - bc
	if aF < dl {
		goto aw
	}
	dm = dl
ax:
	dn = 0
	if dn <= aF {
		goto ay
	}
	O = dn
az:
	iy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	do = 55395168
	iz = base.B2i32(O < N)
	bd = base.B2i32(N < O) - iz
	if O < N {
		goto aA
	}
	be = N
aB:
	if be <= 0 {
		P = bd
		goto k
	}
	if bb&2 != 0 {
		goto aC
	}
	dp = iy
aD:
	dq = bc<<1 + dp
	if dq == do {
		P = bd
		goto k
	}
	bf = dq
	dr = be + 1
	bg = do
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if ds == dt {
		goto aF
	}
	P = int32(uint32(ds-dt)>>15) | 1
k:
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = 55395168
	if base.I32_extend8_s(P) == 0 {
		goto aG
	}
	bh = 0
	iA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dx = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if dx < bh {
		goto aH
	}
	aH = dx >> 5
aI:
	Q = 1
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dy&Q != 0 {
		S = 255
		goto l
	}
	iB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = base.I32_extend16_s(dy)
	if bi < 0 {
		goto aJ
	}
	aI = bi >> 5
aK:
	if bh < aI {
		goto aL
	}
	bj = aI
aM:
	dz = aI - bj
	if aH < dz {
		goto aN
	}
	dA = dz
aO:
	dB = 0
	if dB <= aH {
		goto aP
	}
	R = dB
aQ:
	iC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dC = 55395172
	iD = base.B2i32(R < Q)
	bk = base.B2i32(Q < R) - iD
	if R < Q {
		goto aR
	}
	bl = Q
aS:
	if bl <= 0 {
		S = bk
		goto l
	}
	if bi&2 != 0 {
		goto aT
	}
	dD = iC
aU:
	dE = bj<<1 + dD
	if dE == dC {
		S = bk
		goto l
	}
	bm = dE
	dF = bl + 1
	bn = dC
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if dG == dH {
		goto aW
	}
	S = int32(uint32(dG-dH)>>15) | 1
l:
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = 55395172
	if base.I32_extend8_s(S) == 0 {
		goto aX
	}
	bo = 0
	iE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dL = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if dL < bo {
		goto aY
	}
	aJ = dL >> 5
aZ:
	T = 1
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dM&T != 0 {
		V = 255
		goto m
	}
	iF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = base.I32_extend16_s(dM)
	if bp < 0 {
		goto a0
	}
	aK = bp >> 5
a1:
	if bo < aK {
		goto a2
	}
	bq = aK
a3:
	dN = aK - bq
	if aJ < dN {
		goto a4
	}
	dO = dN
a5:
	dP = 0
	if dP <= aJ {
		goto a6
	}
	U = dP
a7:
	iG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dQ = 55395176
	iH = base.B2i32(U < T)
	br = base.B2i32(T < U) - iH
	if U < T {
		goto a8
	}
	bs = T
a9:
	if bs <= 0 {
		V = br
		goto m
	}
	if bp&2 != 0 {
		goto ba
	}
	dR = iG
bb:
	dS = bq<<1 + dR
	if dS == dQ {
		V = br
		goto m
	}
	bt = dS
	dT = bs + 1
	bu = dQ
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if dU == dV {
		goto bd
	}
	V = int32(uint32(dU-dV)>>15) | 1
m:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 55395176
	if base.I32_extend8_s(V) == 0 {
		goto be
	}
	bv = 0
	iI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dZ = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if dZ < bv {
		goto bf
	}
	aL = dZ >> 5
bg:
	W = 1
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if d0&W != 0 {
		Y = 255
		goto n
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = base.I32_extend16_s(d0)
	if bw < 0 {
		goto bh
	}
	aM = bw >> 5
bi:
	if bv < aM {
		goto bj
	}
	bx = aM
bk:
	d1 = aM - bx
	if aL < d1 {
		goto bl
	}
	d2 = d1
bm:
	d3 = 0
	if d3 <= aL {
		goto bn
	}
	X = d3
bo:
	iK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d4 = 55395180
	iL = base.B2i32(X < W)
	by = base.B2i32(W < X) - iL
	if X < W {
		goto bp
	}
	bz = W
bq:
	if bz <= 0 {
		Y = by
		goto n
	}
	if bw&2 != 0 {
		goto br
	}
	d5 = iK
bs:
	d6 = bx<<1 + d5
	if d6 == d4 {
		Y = by
		goto n
	}
	bA = d6
	d7 = bz + 1
	bB = d4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	if d8 == d9 {
		goto bu
	}
	Y = int32(uint32(d8-d9)>>15) | 1
n:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = 55395180
	if base.I32_extend8_s(Y) == 0 {
		goto bv
	}
	bC = 0
	iM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ed = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if ed < bC {
		goto bw
	}
	aN = ed >> 5
bx:
	Z = 1
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ee&Z != 0 {
		ab = 255
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = base.I32_extend16_s(ee)
	if bD < 0 {
		goto by
	}
	aO = bD >> 5
bz:
	if bC < aO {
		goto bA
	}
	bE = aO
bB:
	ef = aO - bE
	if aN < ef {
		goto bC
	}
	eg = ef
bD:
	eh = 0
	if eh <= aN {
		goto bE
	}
	aa = eh
bF:
	iO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ei = 55395184
	iP = base.B2i32(aa < Z)
	bF = base.B2i32(Z < aa) - iP
	if aa < Z {
		goto bG
	}
	bG = Z
bH:
	if bG <= 0 {
		ab = bF
		goto o
	}
	if bD&2 != 0 {
		goto bI
	}
	ej = iO
bJ:
	ek = bE<<1 + ej
	if ek == ei {
		ab = bF
		goto o
	}
	bH = ek
	el = bG + 1
	bI = ei
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if em == en {
		goto bL
	}
	ab = int32(uint32(em-en)>>15) | 1
o:
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 55395184
	if base.I32_extend8_s(ab) == 0 {
		goto bM
	}
	bJ = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	er = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if er < bJ {
		goto bN
	}
	aP = er >> 5
bO:
	ac = 1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if es&ac != 0 {
		ae = 255
		goto p
	}
	iR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bK = base.I32_extend16_s(es)
	if bK < 0 {
		goto bP
	}
	aQ = bK >> 5
bQ:
	if bJ < aQ {
		goto bR
	}
	bL = aQ
bS:
	et = aQ - bL
	if aP < et {
		goto bT
	}
	eu = et
bU:
	ev = 0
	if ev <= aP {
		goto bV
	}
	ad = ev
bW:
	iS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ew = 55395188
	iT = base.B2i32(ad < ac)
	bM = base.B2i32(ac < ad) - iT
	if ad < ac {
		goto bX
	}
	bN = ac
bY:
	if bN <= 0 {
		ae = bM
		goto p
	}
	if bK&2 != 0 {
		goto bZ
	}
	ex = iS
b0:
	ey = bL<<1 + ex
	if ey == ew {
		ae = bM
		goto p
	}
	bO = ey
	ez = bN + 1
	bP = ew
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if eA == eB {
		goto b2
	}
	ae = int32(uint32(eA-eB)>>15) | 1
p:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 55395188
	if base.I32_extend8_s(ae) == 0 {
		goto b3
	}
	bQ = 0
	iU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eF = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if eF < bQ {
		goto b4
	}
	aR = eF >> 5
b5:
	af = 1
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if eG&af != 0 {
		ah = 255
		goto q
	}
	iV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bR = base.I32_extend16_s(eG)
	if bR < 0 {
		goto b6
	}
	aS = bR >> 5
b7:
	if bQ < aS {
		goto b8
	}
	bS = aS
b9:
	eH = aS - bS
	if aR < eH {
		goto ca
	}
	eI = eH
cb:
	eJ = 0
	if eJ <= aR {
		goto cc
	}
	ag = eJ
cd:
	iW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eK = 55395192
	iX = base.B2i32(ag < af)
	bT = base.B2i32(af < ag) - iX
	if ag < af {
		goto ce
	}
	bU = af
cf:
	if bU <= 0 {
		ah = bT
		goto q
	}
	if bR&2 != 0 {
		goto cg
	}
	eL = iW
ch:
	eM = bS<<1 + eL
	if eM == eK {
		ah = bT
		goto q
	}
	bV = eM
	eN = bU + 1
	bW = eK
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if eO == eP {
		goto cj
	}
	ah = int32(uint32(eO-eP)>>15) | 1
q:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 55395192
	if base.I32_extend8_s(ah) == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = 55395196
	eT = 0
	iY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if eU < eT {
		goto cl
	}
	eV = eU >> 5
cm:
	iZ = *(*int32)(unsafe.Add(a, uint32(g+108)))
	m.StepsLeft = b - 1
	i0 = Fn17208(m, e, eT, eV, iZ, 0, 2)
	a = m.M
	b = m.StepsLeft
	i1 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = i1
	if i0 == 0 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 55395202
	eW = 0
	i2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eX = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if eX < eW {
		goto co
	}
	eY = eX >> 5
cp:
	i3 = *(*int32)(unsafe.Add(a, uint32(g+104)))
	m.StepsLeft = b - 1
	i4 = Fn17208(m, e, eW, eY, i3, 0, 3)
	a = m.M
	b = m.StepsLeft
	i5 = *(*int32)(unsafe.Add(a, uint32(g)+104))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = i5
	if i4 == 0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = 55395210
	eZ = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e0 = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if e0 < eZ {
		goto cr
	}
	e1 = e0 >> 5
cs:
	i7 = *(*int32)(unsafe.Add(a, uint32(g+100)))
	m.StepsLeft = b - 1
	i8 = Fn17208(m, e, eZ, e1, i7, 0, 2)
	a = m.M
	b = m.StepsLeft
	i9 = *(*int32)(unsafe.Add(a, uint32(g)+100))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = i9
	if i8 == 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(g)+96)) = 55395216
	e2 = 0
	ja = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e3 = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if e3 < e2 {
		goto cu
	}
	e4 = e3 >> 5
cv:
	jb = *(*int32)(unsafe.Add(a, uint32(g+96)))
	m.StepsLeft = b - 1
	jc = Fn17208(m, e, e2, e4, jb, 0, 6)
	a = m.M
	b = m.StepsLeft
	jd = *(*int32)(unsafe.Add(a, uint32(g)+96))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = jd
	if jc == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = 55395230
	e5 = 0
	je = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e6 = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if e6 < e5 {
		goto cx
	}
	e7 = e6 >> 5
cy:
	jf = *(*int32)(unsafe.Add(a, uint32(g+92)))
	m.StepsLeft = b - 1
	jg = Fn17208(m, e, e5, e7, jf, 0, 3)
	a = m.M
	b = m.StepsLeft
	jh = *(*int32)(unsafe.Add(a, uint32(g)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = jh
	if jg == 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 55395238
	e8 = 0
	ji = *(*int32)(unsafe.Add(a, uint32(e)+8))
	e9 = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if e9 < e8 {
		goto cA
	}
	fa = e9 >> 5
cB:
	jj = *(*int32)(unsafe.Add(a, uint32(g+88)))
	m.StepsLeft = b - 1
	jk = Fn17208(m, e, e8, fa, jj, 0, 3)
	a = m.M
	b = m.StepsLeft
	jl = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = jl
	if jk == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = 55395246
	fb = 0
	jm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fc = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if fc < fb {
		goto cD
	}
	fd = fc >> 5
cE:
	jn = *(*int32)(unsafe.Add(a, uint32(g+84)))
	m.StepsLeft = b - 1
	jo = Fn17208(m, e, fb, fd, jn, 0, 2)
	a = m.M
	b = m.StepsLeft
	jp = *(*int32)(unsafe.Add(a, uint32(g)+84))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = jp
	if jo == 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = 55395264
	fe = 0
	jq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ff = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if ff < fe {
		goto cG
	}
	fg = ff >> 5
cH:
	jr = *(*int32)(unsafe.Add(a, uint32(g+80)))
	m.StepsLeft = b - 1
	js = Fn17208(m, e, fe, fg, jr, 0, 7)
	a = m.M
	b = m.StepsLeft
	jt = *(*int32)(unsafe.Add(a, uint32(g)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = jt
	if js == 0 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = 55395280
	fh = 0
	ju = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fi = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if fi < fh {
		goto cJ
	}
	fj = fi >> 5
cK:
	jv = *(*int32)(unsafe.Add(a, uint32(g+76)))
	m.StepsLeft = b - 1
	jw = Fn17208(m, e, fh, fj, jv, 0, 7)
	a = m.M
	b = m.StepsLeft
	jx = *(*int32)(unsafe.Add(a, uint32(g)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = jx
	if jw != 0 {
		goto cL
	}
	fk = 29
cM:
	i = fk
c:
	m.G0 = g + 112
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = i
	jy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	fl = jy
ap:
	switch fl {
	case 0, 3:
		goto cN
	case 1:
		goto cO
	case 2:
		goto cP
	default:
	case 5:
		goto cQ
	case 6:
		goto cR
	case 8, 13, 15, 16, 17, 19:
		goto cS
	case 10:
		goto cT
	case 11, 12:
		goto cU
	case 14:
		goto cV
	case 20:
		goto cW
	case 21, 22, 23, 24, 25, 26, 27:
		goto cX
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
d:
	jF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < jF {
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch fs - 1 {
	case 0:
		goto cY
	case 1:
		goto cZ
	default:
	case 9:
		goto c0
	case 10:
		goto c1
	case 11:
		goto c2
	case 12:
		goto c3
	case 13:
		goto c4
	case 14, 15, 18:
		goto D
	case 16:
		goto c5
	case 20, 21, 22, 23, 24, 25, 26:
		goto c6
	case 27:
		goto c7
	case 28:
		goto c8
	}
	jG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jG
	goto C
ad:
	t = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	ao = int32(*(*int16)(unsafe.Add(a, uint32(t)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ao)
	if ao&2 != 0 {
		goto c9
	}
	gL = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = gM
	if ao < 0 {
		goto da
	}
db:
	gO = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(gO)
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = 0
s:
	goto B
c9:
	if f == t {
		goto s
	}
	cA = ao >> 5 << 1
	if cA == 0 {
		goto s
	}
	base.MemoryCopy(m, h+166, d+418, cA)
	goto s
da:
	gN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gN
	goto db
ae:
	u = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	aq = int32(*(*int16)(unsafe.Add(a, uint32(u)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aq)
	if aq&2 != 0 {
		goto dc
	}
	gR = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = gS
	if aq < 0 {
		goto dd
	}
de:
	gU = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(gU)
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
t:
	goto g
dc:
	if f == u {
		goto t
	}
	cB = aq >> 5 << 1
	if cB == 0 {
		goto t
	}
	base.MemoryCopy(m, h+166, d+418, cB)
	goto t
dd:
	gT = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gT
	goto de
A:
	m.StepsLeft = b - 1
	as = Fn17430(m, ap, cD, 0, l2)
	a = m.M
	b = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	m.StepsLeft = b - 1
	cF = Fn17432(m, as, g5, d+408, l2)
	a = m.M
	b = m.StepsLeft
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	if cF == 0 {
		goto dg
	}
	ax = cF
dh:
	cM = d + 144
	ht = *(*int32)(unsafe.Add(a, uint32(d)+408))
	K = ht + 1
	if K <= 0 {
		goto E
	}
	if K&1 != 0 {
		goto di
	}
	cO = ax
	cP = cM
	cQ = K
dj:
	if K == 1 {
		goto E
	}
	az = cO
	aA = cP
	cR = cQ + 2
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if uint32(aB) <= 127 {
		goto dl
	}
dm:
	cS = 0
dn:
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cS)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(az+2))))
	if uint32(aC) <= 127 {
		goto do
	}
dp:
	cT = 0
dq:
	*(*uint8)(unsafe.Add(a, uint32(aA+1))) = uint8(cT)
	a6 = 2
	cU = cR - a6
	if a6 < cU {
		az = az + 4
		aA = aA + a6
		cR = cU
		goto dk
	}
E:
	m.StepsLeft = b - 1
	a7 = Fn17430(m, ap, 8506560, 0, l2)
	a = m.M
	b = m.StepsLeft
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hy {
		goto dr
	}
	m.StepsLeft = b - 1
	L = Fn17430(m, a7, d+144, 0, l2)
	a = m.M
	b = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < hE {
		goto ds
	}
	if L == 0 {
		goto dt
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(L)+108))
	a8 = hJ
du:
	hK = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(hK)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = cX
	if a8 <= cX {
		goto F
	}
	cY = a8
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(hL)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	m.StepsLeft = b - 1
	cZ = Fn17415(m, L, d+12, d+140, l2)
	a = m.M
	b = m.StepsLeft
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cZ
	hN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hN <= 0 {
		goto dw
	}
	m.StepsLeft = b - 1
	Fn17177(m, d+76)
	a = m.M
	b = m.StepsLeft
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
dx:
	hS = *(*int32)(unsafe.Add(a, uint32(d)+140))
	m.StepsLeft = b - 1
	c0 = Fn17186(m, d+12, hS, -1)
	a = m.M
	b = m.StepsLeft
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	c1 = 0
	hU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(d)+16)))
	if c2 < c1 {
		goto dy
	}
	c3 = c2 >> 5
dz:
	m.StepsLeft = b - 1
	hV = Fn17232(m, f, c0, c1, c3)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = 58
	*(*uint16)(unsafe.Add(a, uint32(d)+476)) = uint16(hX)
	c4 = d + 476
	m.StepsLeft = b - 1
	hY = Fn17175(m, f, c4, 0, 1)
	a = m.M
	b = m.StepsLeft
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	c5 = d + 76
	c6 = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	c7 = int32(*(*int16)(unsafe.Add(a, uint32(d)+80)))
	if c7 < c6 {
		goto dA
	}
	c8 = c7 >> 5
dB:
	m.StepsLeft = b - 1
	h1 = Fn17232(m, f, c5, c6, c8)
	a = m.M
	b = m.StepsLeft
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	h3 = 59
	*(*uint16)(unsafe.Add(a, uint32(d)+476)) = uint16(h3)
	m.StepsLeft = b - 1
	h4 = Fn17175(m, f, c4, 0, 1)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h6 = Fn17194(m, c0)
	a = m.M
	b = m.StepsLeft
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	h8 = Fn17194(m, c5)
	a = m.M
	b = m.StepsLeft
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	c9 = cY - 1
	if c9 != 0 {
		cY = c9
		goto dv
	}
F:
	if L == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn17405(m, L)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
G:
	if a7 == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn17405(m, a7)
	a = m.M
	b = m.StepsLeft
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
u:
	if as == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn17405(m, as)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto g
af:
	cD = 8495715
	goto A
ag:
	if f == v {
		goto g
	}
	cC = ar >> 5 << 1
	if cC == 0 {
		goto g
	}
	base.MemoryCopy(m, h+166, d+418, cC)
	goto g
ah:
	gX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gX
	goto ai
df:
	w = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	at = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(at)
	if at&2 != 0 {
		goto dC
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g2
	if at < 0 {
		goto dD
	}
dE:
	g4 = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(g4)
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = 0
v:
	goto u
dC:
	if f == w {
		goto v
	}
	cE = at >> 5 << 1
	if cE == 0 {
		goto v
	}
	base.MemoryCopy(m, h+166, d+418, cE)
	goto v
dD:
	g3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g3
	goto dE
dg:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cG
	au = d + 400
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	if a4 == cG {
		goto dF
	}
	m.StepsLeft = b - 1
	g7 = Fn24556(m, a4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g7
dG:
	gu = *(*int64)(unsafe.Add(a, uint32(au)))
	av = d + 144
	g8 = 0
	*(*uint8)(unsafe.Add(a, uint32(av)+8)) = uint8(g8)
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(av))) = d + 153
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = cH
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	*(*uint8)(unsafe.Add(a, uint32(g9))) = uint8(cH)
	cI = d + 12
	m.StepsLeft = b - 1
	ha = Fn17149(m, av, base.I32_wrap_i64(gu), base.I32_wrap_i64(int64(uint64(gu)>>32)), cI)
	a = m.M
	b = m.StepsLeft
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = b - 1
	Fn17578(m, d+76, hc, cI)
	a = m.M
	b = m.StepsLeft
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if he != 0 {
		goto H
	}
dH:
	m.StepsLeft = b - 1
	Fn17562(m, d+76)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17562(m, d+144)
	a = m.M
	b = m.StepsLeft
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	x = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	aw = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aw)
	if aw&2 != 0 {
		goto dI
	}
	ho = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hp
	if aw < 0 {
		goto dJ
	}
dK:
	hr = 1
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(hr)
	*(*int64)(unsafe.Add(a, uint32(x)+12)) = 0
w:
	goto u
dF:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 0
	goto dG
dL:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	Fn17562(m, d+144)
	a = m.M
	b = m.StepsLeft
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ax = cK
	goto dh
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = d + 76
	m.StepsLeft = b - 1
	Fn17140(m, d+144, a5)
	a = m.M
	b = m.StepsLeft
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17562(m, a5)
	a = m.M
	b = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = 0
	hh = *(*int32)(unsafe.Add(a, uint32(d)+144))
	cJ = d + 12
	m.StepsLeft = b - 1
	cK = Fn17432(m, as, hh, d+408, cJ)
	a = m.M
	b = m.StepsLeft
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if cK != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(d)+144))
	m.StepsLeft = b - 1
	Fn17578(m, a5, hj, cJ)
	a = m.M
	b = m.StepsLeft
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if hl != 0 {
		goto H
	}
	goto dH
dI:
	if f == x {
		goto w
	}
	cL = aw >> 5 << 1
	if cL == 0 {
		goto w
	}
	base.MemoryCopy(m, h+166, d+418, cL)
	goto w
dJ:
	hq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hq
	goto dK
di:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if uint32(ay) <= 127 {
		goto dM
	}
dN:
	cN = 0
dO:
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(cN)
	cO = ax + 2
	cP = d + 145
	cQ = K - 1
	goto dj
dM:
	hu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ay)>>3)&8188)+uint32(_consts[25])))
	if int32(uint32(hu)>>(uint(ay)%32))&1 != 0 {
		cN = ay
		goto dO
	}
	goto dN
dl:
	hv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aB)>>3)&8188)+uint32(_consts[25])))
	if int32(uint32(hv)>>(uint(aB)%32))&1 != 0 {
		cS = aB
		goto dn
	}
	goto dm
do:
	hw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aC)>>3)&8188)+uint32(_consts[25])))
	if int32(uint32(hw)>>(uint(aC)%32))&1 != 0 {
		cT = aC
		goto dq
	}
	goto dp
dr:
	y = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	aD = int32(*(*int16)(unsafe.Add(a, uint32(y)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aD)
	if aD&2 != 0 {
		goto dP
	}
	hz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hA
	if aD < 0 {
		goto dQ
	}
dR:
	hC = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(hC)
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 0
x:
	goto G
dP:
	if f == y {
		goto x
	}
	cV = aD >> 5 << 1
	if cV == 0 {
		goto x
	}
	base.MemoryCopy(m, h+166, d+418, cV)
	goto x
dQ:
	hB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hB
	goto dR
ds:
	z = d + 412
	*(*int32)(unsafe.Add(a, uint32(f))) = 23198628
	aE = int32(*(*int16)(unsafe.Add(a, uint32(z)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aE)
	if aE&2 != 0 {
		goto dS
	}
	hF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hG
	if aE < 0 {
		goto dT
	}
dU:
	hI = 1
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(hI)
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = 0
y:
	goto F
dS:
	if f == z {
		goto y
	}
	cW = aE >> 5 << 1
	if cW == 0 {
		goto y
	}
	base.MemoryCopy(m, h+166, d+418, cW)
	goto y
dT:
	hH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = hH
	goto dU
dt:
	a8 = 0
	goto du
dw:
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = cZ
	hO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.StepsLeft = b - 1
	Fn17187(m, d+76, 1, d+476, hO)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+476))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hQ
	goto dx
dy:
	c3 = hU
	goto dz
dA:
	c8 = h0
	goto dB
dV:
	m.StepsLeft = b - 1
	lM = Fn17194(m, h+160)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	goto ac
aj:
	db = ih
	goto ak
al:
	ii = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ii == 7 {
		goto dV
	}
	m.StepsLeft = b - 1
	dc = Fn18428(m, h+60, 55395072)
	a = m.M
	b = m.StepsLeft
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ik = Fn17202(m, f, dc)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	im = Fn17194(m, dc)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto am
h:
	m.G0 = l + 16
	gt = h + 4
	m.StepsLeft = b - 1
	Fn18711(m, gt, l0, l2)
	a = m.M
	b = m.StepsLeft
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18712(m, h+56, gt, l2)
	a = m.M
	b = m.StepsLeft
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = lE
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 0
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if lF != 0 {
		goto dW
	}
I:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = 55395160
	m.StepsLeft = b - 1
	lI = Fn17194(m, h+72)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	lK = Fn17194(m, h+160)
	a = m.M
	b = m.StepsLeft
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	J = n
	goto j
f:
	lB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lB
	goto h
dX:
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	goto f
an:
	dg = is
	goto ao
aq:
	aF = iw
	goto ar
as:
	aG = ix
	goto at
au:
	bc = ba
	goto av
aw:
	dm = aF
	goto ax
ay:
	O = dm
	goto az
aA:
	be = O
	goto aB
aC:
	dp = h + 78
	goto aD
aF:
	du = 2
	dv = 1
	dw = dr - dv
	if dv < dw {
		bf = bf + du
		dr = dw
		bg = bg + du
		goto aE
	}
	P = bd
	goto k
aG:
	i = 21
	goto c
aH:
	aH = iA
	goto aI
aJ:
	aI = iB
	goto aK
aL:
	bj = bh
	goto aM
aN:
	dA = aH
	goto aO
aP:
	R = dA
	goto aQ
aR:
	bl = R
	goto aS
aT:
	dD = h + 78
	goto aU
aW:
	dI = 2
	dJ = 1
	dK = dF - dJ
	if dJ < dK {
		bm = bm + dI
		dF = dK
		bn = bn + dI
		goto aV
	}
	S = bk
	goto l
aX:
	i = 22
	goto c
aY:
	aJ = iE
	goto aZ
a0:
	aK = iF
	goto a1
a2:
	bq = bo
	goto a3
a4:
	dO = aJ
	goto a5
a6:
	U = dO
	goto a7
a8:
	bs = U
	goto a9
ba:
	dR = h + 78
	goto bb
bd:
	dW = 2
	dX = 1
	dY = dT - dX
	if dX < dY {
		bt = bt + dW
		dT = dY
		bu = bu + dW
		goto bc
	}
	V = br
	goto m
be:
	i = 23
	goto c
bf:
	aL = iI
	goto bg
bh:
	aM = iJ
	goto bi
bj:
	bx = bv
	goto bk
bl:
	d2 = aL
	goto bm
bn:
	X = d2
	goto bo
bp:
	bz = X
	goto bq
br:
	d5 = h + 78
	goto bs
bu:
	ea = 2
	eb = 1
	ec = d7 - eb
	if eb < ec {
		bA = bA + ea
		d7 = ec
		bB = bB + ea
		goto bt
	}
	Y = by
	goto n
bv:
	i = 25
	goto c
bw:
	aN = iM
	goto bx
by:
	aO = iN
	goto bz
bA:
	bE = bC
	goto bB
bC:
	eg = aN
	goto bD
bE:
	aa = eg
	goto bF
bG:
	bG = aa
	goto bH
bI:
	ej = h + 78
	goto bJ
bL:
	eo = 2
	ep = 1
	eq = el - ep
	if ep < eq {
		bH = bH + eo
		el = eq
		bI = bI + eo
		goto bK
	}
	ab = bF
	goto o
bM:
	i = 26
	goto c
bN:
	aP = iQ
	goto bO
bP:
	aQ = iR
	goto bQ
bR:
	bL = bJ
	goto bS
bT:
	eu = aP
	goto bU
bV:
	ad = eu
	goto bW
bX:
	bN = ad
	goto bY
bZ:
	ex = h + 78
	goto b0
b2:
	eC = 2
	eD = 1
	eE = ez - eD
	if eD < eE {
		bO = bO + eC
		ez = eE
		bP = bP + eC
		goto b1
	}
	ae = bM
	goto p
b3:
	i = 27
	goto c
b4:
	aR = iU
	goto b5
b6:
	aS = iV
	goto b7
b8:
	bS = bQ
	goto b9
ca:
	eI = aR
	goto cb
cc:
	ag = eI
	goto cd
ce:
	bU = ag
	goto cf
cg:
	eL = h + 78
	goto ch
cj:
	eQ = 2
	eR = 1
	eS = eN - eR
	if eR < eS {
		bV = bV + eQ
		eN = eS
		bW = bW + eQ
		goto ci
	}
	ah = bT
	goto q
ck:
	i = 24
	goto c
cl:
	eV = iY
	goto cm
cn:
	i = 20
	goto c
co:
	eY = i2
	goto cp
cq:
	i = 11
	goto c
cr:
	e1 = i6
	goto cs
ct:
	i = 15
	goto c
cu:
	e4 = ja
	goto cv
cw:
	i = 19
	goto c
cx:
	e7 = je
	goto cy
cz:
	i = 14
	goto c
cA:
	fa = ji
	goto cB
cC:
	i = 13
	goto c
cD:
	fd = jm
	goto cE
cF:
	i = 12
	goto c
cG:
	fg = jq
	goto cH
cI:
	i = 28
	goto c
cJ:
	fj = ju
	goto cK
cL:
	fk = 10
	goto cM
cR:
	jE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jE&-2 == 28 {
		goto d
	}
	goto e
cO:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(30 < uint32(fr))|base.B2i32(int32(1)<<(uint(fr)%32)&1075566924 == 0) != 0 {
		goto e
	}
	goto d
cP:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jD != 1 {
		goto e
	}
	goto d
cU:
	jC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 7 <= uint32(jC-21) {
		goto e
	}
	goto d
cS:
	jB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jB != 1 {
		goto e
	}
	goto d
cV:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(19 < uint32(fq))|base.B2i32(int32(1)<<(uint(fq)%32)&557058 == 0) != 0 {
		goto e
	}
	goto d
cW:
	jA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	fp = jA - 1
	if base.B2i32(fp == 0)|base.B2i32(fp == 13) != 0 {
		goto d
	}
	goto e
cQ:
	fo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if uint32(fo-21) < 7 {
		goto d
	}
	if fo != 6 {
		goto e
	}
	goto d
cT:
	jz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if jz != 5 {
		goto e
	}
	goto d
cX:
	fn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if base.B2i32(20 < uint32(fn))|base.B2i32(int32(1)<<(uint(fn)%32)&1826816 == 0) != 0 {
		goto e
	}
	goto d
cN:
	fm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if fm == 10 {
		goto d
	}
	if fm != 30 {
		goto e
	}
	goto d
i:
	goto dX
b:
	lz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lA <= 0 {
		goto C
	}
	goto h
J:
	m.StepsLeft = b - 1
	H = Fn17080(m, 16)
	a = m.M
	b = m.StepsLeft
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	if H == 0 {
		I = f1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = 55395128
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = H
	cy = H
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gs = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if gs != 0 {
		cy = gs
		goto dY
	}
	m.StepsLeft = b - 1
	s = Fn17080(m, 36)
	a = m.M
	b = m.StepsLeft
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	if s != 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = s
	goto b
c7:
	m.StepsLeft = b - 1
	Fn18752(m, c, l2)
	a = m.M
	b = m.StepsLeft
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ln {
		goto f
	}
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch lo - 3 {
	case 0, 3, 27:
		goto b
	default:
	case 6:
		goto d2
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gp = 0
	ls = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gq = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if gq < gp {
		goto d3
	}
	gr = gq >> 5
d4:
	m.StepsLeft = b - 1
	lt = Fn17232(m, lr+76, k, gp, gr)
	a = m.M
	b = m.StepsLeft
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
d5:
	m.StepsLeft = b - 1
	Fn18752(m, c, l2)
	a = m.M
	b = m.StepsLeft
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if lw <= 0 {
		goto d1
	}
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	goto b
d6:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(bX)+28)) = 0
	goto K
d7:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	goto J
c8:
	m.StepsLeft = b - 1
	Fn18752(m, c, l2)
	a = m.M
	b = m.StepsLeft
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < lc {
		goto f
	}
d8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = *(*int32)(unsafe.Add(a, uint32(c)+76))
	switch ld - 3 {
	case 0, 3, 27:
		goto b
	default:
	case 6:
		goto d9
	}
	lg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	gl = 0
	lh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gm = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if gm < gl {
		goto ea
	}
	gn = gm >> 5
eb:
	m.StepsLeft = b - 1
	li = Fn17232(m, lg+140, k, gl, gn)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
ec:
	m.StepsLeft = b - 1
	Fn18752(m, c, l2)
	a = m.M
	b = m.StepsLeft
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ll <= 0 {
		goto d8
	}
	goto f
c0:
	f1 = 7
	m.StepsLeft = b - 1
	j = Fn17080(m, 212)
	a = m.M
	b = m.StepsLeft
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	if j == 0 {
		I = f1
		goto i
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+208)) = f2
	*(*uint16)(unsafe.Add(a, uint32(j)+204)) = uint16(f2)
	ci = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+144)) = uint16(ci)
	*(*uint16)(unsafe.Add(a, uint32(j)+80)) = uint16(ci)
	*(*int64)(unsafe.Add(a, uint32(j)+68)) = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(ci)
	*(*int32)(unsafe.Add(a, uint32(j))) = 55395144
	cj = 23198628
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = cj
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = cj
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cj
	m.StepsLeft = b - 1
	k5 = Fn17200(m, j+4, k)
	a = m.M
	b = m.StepsLeft
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ck == 0 {
		goto d7
	}
	f3 = ck + 68
	cl = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(ck)+68))
	if f4 == cl {
		cw = cl
		cx = f3
		goto L
	}
	al = f4
	cm = f3
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = al + 4
	co = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	f5 = int32(*(*int16)(unsafe.Add(a, uint32(al)+8)))
	if f5 < co {
		goto ee
	}
	aZ = f5 >> 5
ef:
	a0 = 5
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+4)))
	if f6&1 != 0 {
		an = 255
		goto r
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	cp = base.I32_extend16_s(f6)
	if cp < 0 {
		goto eg
	}
	a1 = cp >> 5
eh:
	if co < a1 {
		goto ei
	}
	cq = a1
ej:
	f7 = a1 - cq
	if aZ < f7 {
		goto ek
	}
	f8 = f7
el:
	f9 = 0
	if f9 <= aZ {
		goto em
	}
	am = f9
en:
	k9 = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	ga = 55395090
	la = base.B2i32(am < a0)
	cr = base.B2i32(a0 < am) - la
	if am < a0 {
		goto eo
	}
	cs = a0
ep:
	if cs <= 0 {
		an = cr
		goto r
	}
	if cp&2 != 0 {
		goto eq
	}
	gb = k9
er:
	gc = cq<<1 + gb
	if gc == ga {
		an = cr
		goto r
	}
	ct = gc
	gd = cs + 1
	cu = ga
es:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	if ge == gf {
		goto et
	}
	an = int32(uint32(ge-gf)>>15) | 1
r:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 55395090
	cv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if base.I32_extend8_s(an) == 0 {
		goto eu
	}
	gj = cv + 68
	gk = *(*int32)(unsafe.Add(a, uint32(cv)+68))
	if gk != 0 {
		al = gk
		cm = gj
		goto ed
	}
	cw = cl
	cx = gj
L:
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = cw
	*(*int32)(unsafe.Add(a, uint32(cx))) = j
	goto J
c6:
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(k3)+24)) = fs
	goto b
c3:
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(k2)+4)) = 1
	goto b
cZ:
	fX = 65792
	fY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if fY == 0 {
		I = fX
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(fY)+16))
	if r == 0 {
		I = fX
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aj
	if -1 <= aj {
		goto ev
	}
ew:
	m.StepsLeft = b - 1
	kQ = Fn17604(m, r, aj+1, l2)
	a = m.M
	b = m.StepsLeft
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if kQ == 0 {
		goto ex
	}
	kS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fZ = kS
ey:
	kT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(kT+fZ<<2))) = -1
	kU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = kU + 1
ex:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	C = *(*int32)(unsafe.Add(a, uint32(kV)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ak
	if -1 <= ak {
		goto ez
	}
eA:
	m.StepsLeft = b - 1
	kX = Fn17604(m, C, ak+1, l2)
	a = m.M
	b = m.StepsLeft
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	if kX == 0 {
		goto b
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f0 = kZ
eB:
	k0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(k0+f0<<2))) = -1
	k1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k1 + 1
	goto b
cY:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ke = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if ke != 1 {
		goto M
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if kf != -1 {
		goto M
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fA
	b1 = l + 12
	kg = *(*int32)(unsafe.Add(a, uint32(b1)))
	D = kg
	b2 = fA
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fB = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if fB < 0 {
		goto eD
	}
	fC = fB >> 5
eE:
	if fC <= D {
		goto N
	}
	m.StepsLeft = b - 1
	ki = Fn17211(m, k, D)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fD = Fn18227(m, ki, 10)
	a = m.M
	b = m.StepsLeft
	if fD < 0 {
		goto N
	}
	gy = base.I64_extend_i32_u(fD) + base.I64_extend_i32_s(b2)*10
	if gy <= 2147483647 {
		D = D + 1
		b2 = base.I32_wrap_i64(gy)
		goto eC
	}
	aW = -1
O:
	if aW == -1 {
		goto eF
	}
	kk = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(kk)+8)) = aW
	goto b
D:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+16))
	if jR != 0 {
		goto eG
	}
	m.StepsLeft = b - 1
	fw = Fn17080(m, 20)
	a = m.M
	b = m.StepsLeft
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	if fw == 0 {
		goto eH
	}
	m.StepsLeft = b - 1
	o = Fn17596(m, fw, l2)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if jV <= 0 {
		goto eI
	}
	kb = *(*int32)(unsafe.Add(a, uint32(o)))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	m.StepsLeft = b - 1
	m.T0[kc].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto b
c5:
	jO = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jP = 1
	*(*uint8)(unsafe.Add(a, uint32(jO)+20)) = uint8(jP)
	goto D
c4:
	jM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jN = 1
	*(*uint8)(unsafe.Add(a, uint32(jM)+20)) = uint8(jN)
	goto b
c2:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+88))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	aT = jJ
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if fu != 0 {
		aT = fu
		goto eJ
	}
	m.StepsLeft = b - 1
	A = Fn17080(m, 16)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if A == 0 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = A
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(A))) = 55395128
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bY
	bZ = A
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if fv != 0 {
		bZ = fv
		goto eL
	}
	m.StepsLeft = b - 1
	q = Fn17080(m, 36)
	a = m.M
	b = m.StepsLeft
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	if q != 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
eN:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = q
	goto b
c1:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ft = *(*int32)(unsafe.Add(a, uint32(bX)+32))
	if 0 < ft {
		goto eO
	}
	m.StepsLeft = b - 1
	p = Fn17080(m, 36)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if p == 0 {
		goto d6
	}
	gw = 0
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = gw
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = gw
	*(*int32)(unsafe.Add(a, uint32(p))) = 55395112
	*(*int32)(unsafe.Add(a, uint32(bX)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p
	goto b
eO:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ft
	goto K
eK:
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto f
eM:
	gx = 0
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = gx
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(q))) = 55395112
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = gx
	goto eN
eG:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
eH:
	jT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < jT {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
eI:
	jW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(jW)+16)) = o
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if -1 <= aU {
		goto eP
	}
eQ:
	m.StepsLeft = b - 1
	jY = Fn17604(m, o, aU+1, l2)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if jY == 0 {
		goto eR
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fx = j0
eS:
	j1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(j1+fx<<2))) = -1
	j2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j2 + 1
eR:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = *(*int32)(unsafe.Add(a, uint32(j3)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if -1 <= aV {
		goto eT
	}
eU:
	m.StepsLeft = b - 1
	j5 = Fn17604(m, B, aV+1, l2)
	a = m.M
	b = m.StepsLeft
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if j5 == 0 {
		goto eV
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fy = j7
eW:
	j8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(j8+fy<<2))) = -1
	j9 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j9 + 1
eV:
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 4294967296
	fz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(fz)+12)) = 2147483647
	ka = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*uint8)(unsafe.Add(a, uint32(fz)+21)) = uint8(base.B2i32(ka != 19))
	goto b
eP:
	jX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aU < jX {
		fx = aU
		goto eS
	}
	goto eQ
eT:
	j4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aV < j4 {
		fy = aV
		goto eW
	}
	goto eU
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	if b3 == 0 {
		goto eX
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if b6 < 0 {
		goto z
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if kq <= b6 {
		goto z
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	ks = *(*int32)(unsafe.Add(a, uint32(kr+b6<<2)))
	if ks != -1 {
		goto z
	}
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fI
	b7 = l + 12
	kt = *(*int32)(unsafe.Add(a, uint32(b7)))
	F = kt
	b8 = fI
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fJ = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if fJ < 0 {
		goto eZ
	}
	fK = fJ >> 5
e0:
	if fK <= F {
		goto P
	}
	m.StepsLeft = b - 1
	kv = Fn17211(m, k, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fL = Fn18227(m, kv, 10)
	a = m.M
	b = m.StepsLeft
	if fL < 0 {
		goto P
	}
	gA = base.I64_extend_i32_u(fL) + base.I64_extend_i32_s(b8)*10
	if gA <= 2147483647 {
		F = F + 1
		b8 = base.I32_wrap_i64(gA)
		goto eY
	}
	ai = -1
Q:
	if ai == -1 {
		goto e1
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fM = *(*int32)(unsafe.Add(a, uint32(kx)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if b9 < 0 {
		goto R
	}
	ky = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	if ky <= b9 {
		goto R
	}
	kz = *(*int32)(unsafe.Add(a, uint32(fM)+16))
	*(*int32)(unsafe.Add(a, uint32(kz+b9<<2))) = ai
R:
	kA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fN = *(*int32)(unsafe.Add(a, uint32(kA)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if ca < 0 {
		goto S
	}
	kB = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if kB <= ca {
		goto S
	}
	kC = *(*int32)(unsafe.Add(a, uint32(fN)+16))
	*(*int32)(unsafe.Add(a, uint32(kC+ca<<2))) = ai
S:
	goto b
N:
	kj = *(*int32)(unsafe.Add(a, uint32(b1)))
	if D == kj {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = D
	aW = b2
	goto O
eD:
	fC = kh
	goto eE
e2:
	aW = -1
	goto O
eF:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
eX:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fE
	b4 = l + 12
	kl = *(*int32)(unsafe.Add(a, uint32(b4)))
	E = kl
	b5 = fE
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	km = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fF = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if fF < 0 {
		goto e4
	}
	fG = fF >> 5
e5:
	if fG <= E {
		goto T
	}
	m.StepsLeft = b - 1
	kn = Fn17211(m, k, E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fH = Fn18227(m, kn, 10)
	a = m.M
	b = m.StepsLeft
	if fH < 0 {
		goto T
	}
	gz = base.I64_extend_i32_u(fH) + base.I64_extend_i32_s(b5)*10
	if gz <= 2147483647 {
		E = E + 1
		b5 = base.I32_wrap_i64(gz)
		goto e3
	}
	aX = -1
U:
	if aX == -1 {
		goto e6
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(kp)+12)) = aX
	goto b
T:
	ko = *(*int32)(unsafe.Add(a, uint32(b4)))
	if E == ko {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = E
	aX = b5
	goto U
e4:
	fG = km
	goto e5
e7:
	aX = -1
	goto U
e6:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
z:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = fO
	fP = 65792
	cb = l + 12
	kD = *(*int32)(unsafe.Add(a, uint32(cb)))
	G = kD
	cc = fO
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fQ = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if fQ < 0 {
		goto e9
	}
	fR = fQ >> 5
fa:
	if fR <= G {
		goto V
	}
	m.StepsLeft = b - 1
	kF = Fn17211(m, k, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fS = Fn18227(m, kF, 10)
	a = m.M
	b = m.StepsLeft
	if fS < 0 {
		goto V
	}
	gB = base.I64_extend_i32_u(fS) + base.I64_extend_i32_s(cc)*10
	if gB <= 2147483647 {
		G = G + 1
		cc = base.I32_wrap_i64(gB)
		goto e8
	}
	aY = -1
W:
	if aY == -1 {
		I = fP
		goto i
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fT = *(*int32)(unsafe.Add(a, uint32(kH)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if cd < 0 {
		goto X
	}
	kI = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if kI <= cd {
		goto X
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(fT)+16))
	*(*int32)(unsafe.Add(a, uint32(kJ+cd<<2))) = aY
X:
	kK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ce = *(*int32)(unsafe.Add(a, uint32(kK)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fV = 0
	cf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if cf < fV {
		cg = fV
		goto Y
	}
	if fU <= cf {
		cg = 0
		goto Y
	}
	kL = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	kM = *(*int32)(unsafe.Add(a, uint32(kL+cf<<2)))
	cg = kM
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if base.B2i32(ch < 0)|base.B2i32(fU <= ch) != 0 {
		goto fb
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	kO = *(*int32)(unsafe.Add(a, uint32(kN+ch<<2)))
	fW = kO
fc:
	if cg <= fW {
		goto b
	}
	I = fP
	goto i
P:
	kw = *(*int32)(unsafe.Add(a, uint32(b7)))
	if F == kw {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = F
	ai = b8
	goto Q
eZ:
	fK = ku
	goto e0
fd:
	ai = -1
	goto Q
e1:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65792
	goto f
V:
	kG = *(*int32)(unsafe.Add(a, uint32(cb)))
	if G == kG {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = G
	aY = cc
	goto W
e9:
	fR = kE
	goto fa
fe:
	aY = -1
	goto W
fb:
	fW = 0
	goto fc
ev:
	kP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aj < kP {
		fZ = aj
		goto ey
	}
	goto ew
ez:
	kW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ak < kW {
		f0 = ak
		goto eB
	}
	goto eA
ee:
	aZ = k7
	goto ef
eg:
	a1 = k8
	goto eh
ei:
	cq = co
	goto ej
ek:
	f8 = aZ
	goto el
em:
	am = f8
	goto en
eo:
	cs = am
	goto ep
eq:
	gb = al + 10
	goto er
et:
	gg = 2
	gh = 1
	gi = gd - gh
	if gh < gi {
		ct = ct + gg
		gd = gi
		cu = cu + gg
		goto es
	}
	an = cr
	goto r
eu:
	cw = cv
	cx = cm
	goto L
d9:
	le = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lf = 1
	*(*uint8)(unsafe.Add(a, uint32(le)+205)) = uint8(lf)
	goto ec
ea:
	gn = lh
	goto eb
d2:
	lp = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lq = 1
	*(*uint8)(unsafe.Add(a, uint32(lp)+204)) = uint8(lq)
	goto d5
d3:
	gr = ls
	goto d4
dZ:
	gC = 0
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = gC
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(s))) = 55395112
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = gC
	goto d0
dW:
	lG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn17082(m, lG)
	a = m.M
	b = m.StepsLeft
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	goto I
	goto I
}
func Fn19222(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var cM, e1, j, ap, cN, cO, c, C, cP, e2, e3, cQ, f, e4, L, e5 int32
	var e6, ay, T, N, O, g, D, aq, z, U, bd, cR, cS, be, cT, cU int32
	var bf, aV, cV, bq, cW, e7, br, al, az, ar, bs, bg, aW, aX, cX, e8 int32
	var bt, bu, bv, cY, cZ, c0, c1, c2, c3, c4, e, V, am, an, c5, as int32
	var at, au, e9, c6, fa, fb, fc, fd, fe, ff, fg, fh, G, c7, c8, bw int32
	var aA, fi, c9, bx, da, by, aY, bz, fj, db, bA, fk, dc, aa, dd, de int32
	var bB, W, df, dg, bC, dh, di, bD, bE, bh, dj, bF, aB, fl, dk, bG int32
	var aZ, bH, dl, bI, fm, dm, bJ, fn, dn, aC, aD, aE, aF, bi, bj, do int32
	var bK, bL, av, P, x, fo, fp, fq, fr, fs, ft, fu, fv, H, fw, dp int32
	var dq, bM, aG, fx, dr, bN, ds, bO, a0, bP, fy, dt, bQ, fz, du, fA int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, Q, ab, dF, a1, dG, bR int32
	var dH, bS, aH, fB, dI, bT, dJ, bU, a2, bV, fC, dK, bW, fD, dL, dM int32
	var dN, dO, ao, I, bX, l, k, A, B, bk, E, r, d, dP, fE, bY int32
	var a3, a4, R, s, dQ, fF, bZ, b0, b1, b2, dR, b3, dS, dT, fG, fH int32
	var fI, fJ, fK, fL, fM, fN, J, dU, dV, b4, aI, fO, dW, b5, dX, b6 int32
	var a5, b7, fP, dY, b8, fQ, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, S, ac, ea, a6, eb, b9, ec, ca, aJ, fR, ed, cb, ee, cc, a7 int32
	var cd, fS, ef, ce, fT, eg, fU, eh, ei, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, F, a8, a9, ej, cf, aK, f3, ek, cg, el, ch, ba, ci, f4, em int32
	var cj, f5, en, f6, f7, f8, f9, ga, gb, gc, gd, eo, X, ep, ge, ad int32
	var eq, er, ck, Y, es, cl, et, eu, cm, cn, bl, ev, co, aL, gf, ew int32
	var cp, bb, cq, ex, cr, gg, ey, cs, gh, ez, gi, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, h, t, i int32
	var n, u, y, o, v, q, w, p, gj, ct, gk, cu, eS, gl, gm, cv int32
	var cw, gn, bm, bn, eT, gp, eU, eV, aw, K, Z, aM, cx, bc, aN, bo int32
	var aO, cy, cz, gq, cA, gr, cB, gs, eW, ax, eX, bp, gt, gu, gv, gw int32
	var eY, cC, cD, eZ, e0, cE, cF, cG, cH, cI, cJ, cK, cL, ae, af, ag int32
	var ah, ai, aj, ak, aP, aQ, aR, aS, aT, aU int32
	cM = 0
	e1 = m.G0
	j = e1 - 16
	m.G0 = j
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	if cN != 0 {
		goto L
	}
	cO = cM
M:
	c = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	C = c + 32
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+73)))
	e2 = *(*int32)(unsafe.Add(a, uint32(C+cP<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c + 76
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	ay = cN
	T = e5
	N = cQ
	O = e4
	g = cP
	D = e2
	aq = cO
	z = e6
	U = e3 - cQ
	bd = cM
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cR = 0
	cS = base.B2i32(ay != cR) & base.B2i32(cR < U)
	if z != 0 {
		goto O
	}
	if cS == 0 {
		goto P
	}
	aC = ay
	aD = T
	aE = N
	aF = O
	bi = aq
	bj = U
	do = bd
Q:
	if uint32(L) <= uint32(aD) {
		goto R
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if bK&64512 != 56320 {
		goto S
	}
	bL = do + 1
	av = aD + 2
	P = aC<<10 + bK
	x = P - 56613888
	fo = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(x-fo) < 128 {
		H = 0
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(x-fp) < 128 {
		H = 1
		goto g
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(x-fq) < 128 {
		H = 2
		goto g
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(x-fr) < 128 {
		H = 3
		goto g
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(x-fs) < 128 {
		H = 4
		goto g
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(x-ft) < 128 {
		H = 5
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(x-fu) < 128 {
		H = 6
		goto g
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(x-fv) {
		goto t
	}
	H = 7
g:
	if uint32(av) < uint32(L) {
		goto T
	}
U:
	dp = *(*int32)(unsafe.Add(a, uint32(C+H<<2)))
	dq = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bM = dq
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bM <= 0 {
		goto W
	}
	aG = bM - 1
X:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f+aG))))
	if fx != H {
		bM = aG
		goto V
	}
	dr = aG + 1
	if dr != 8 {
		goto Y
	}
	bN = 0
Z:
	if dq != bN {
		goto aa
	}
	du = aG
ab:
	*(*uint8)(unsafe.Add(a, uint32(du+f))) = uint8(H)
	h = x - dp | H<<8 | 57472
	t = av
	i = aE
	n = aF
	u = H
	y = dp
	o = bi
	v = 1
	q = bj
	w = bL
	p = 2
a:
	if uint32(q) < uint32(p) {
		goto ac
	}
	if n == 0 {
		goto ad
	}
	switch p - 3 {
	case 0:
		cv = i
		cw = n
		goto u
	case 1:
		goto ae
	default:
		bm = i
		bn = n
	}
af:
	eT = 8
	gp = int32(uint32(h) >> (uint(eT) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(gp)
	*(*int32)(unsafe.Add(a, uint32(bn))) = o
	*(*uint8)(unsafe.Add(a, uint32(bm)+1)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = o
	eU = bm
	eV = bn + eT
ag:
	ay = 0
	T = t
	N = eU + 2
	O = eV
	g = u
	D = y
	aq = w
	z = v
	U = q - p
	bd = w
	goto N
L:
	cO = -1
	goto M
l:
	*(*uint8)(unsafe.Add(a, uint32(c)+73)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	m.G0 = j + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	aP = ae
	aQ = af
	aR = ag
	aS = ah
	aT = ai
	aU = aj
	goto l
n:
	ae = 0
	af = cG
	ag = cH
	ah = cL
	ai = cI
	aj = cJ
	ak = cK
	goto b
ah:
	cy = ap + 76
	cz = cx - bo
	switch cz - 1 {
	case 0:
		eW = cy
		goto v
	case 1:
		cB = cy
		goto w
	case 2:
		cA = cy
		goto x
	case 3:
		goto ai
	default:
	}
aj:
	*(*uint8)(unsafe.Add(a, uint32(ap)+63)) = uint8(cz)
	ax = int32(uint32(aw) >> (uint(cz<<3) % 32))
	eX = 0
	bp = 15
	switch bo - 1 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	default:
		ae = eX
		af = aO
		ag = K
		ah = Z
		ai = aM
		aj = aN
		ak = bp
		goto b
	}
o:
	goto ah
y:
	h = eK
	t = eL
	i = eM
	n = eN
	u = g
	y = D
	o = eO
	v = eP
	q = eQ
	w = eR
	p = 2
	goto a
p:
	h = d | 917504
	t = r
	i = l
	n = k
	u = g
	y = D
	o = A
	v = z
	q = B
	w = E
	p = 3
	goto a
z:
	h = eD
	t = eE
	i = eF
	n = eG
	u = g
	y = D
	o = eH
	v = 0
	q = eI
	w = eJ
	p = 3
	goto a
A:
	h = eA
	t = V
	i = am
	n = an
	u = eB
	y = eC
	o = as
	v = 1
	q = at
	w = au
	p = 2
	goto a
B:
	ao = ay
	I = T
	bX = dO
	l = N
	k = O
	A = aq
	B = U
	bk = bd
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bX == 0 {
		goto an
	}
	if uint32(L) <= uint32(I) {
		aP = ao
		aQ = I
		aR = l
		aS = k
		aT = g
		aU = z
		goto l
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if bY&64512 != 56320 {
		goto ao
	}
	a3 = bk + 1
	a4 = I + 2
	R = ao<<10 + bY
	s = R - 56613888
	dQ = s - D
	if 127 < uint32(dQ) {
		goto ap
	}
	fF = dQ | 128
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(fF)
	if k == 0 {
		b1 = a4
		b2 = a3
		goto q
	}
	bZ = a4
	b0 = a3
D:
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	dR = k + 4
	b3 = b0
	dS = bZ
aq:
	dT = 1
	ao = 0
	I = dS
	bX = 0
	l = l + dT
	k = dR
	A = b3
	B = B - dT
	bk = b3
	goto C
ar:
	dO = 1
	goto B
O:
	if cS != 0 {
		goto ar
	}
	dO = 0
	goto B
as:
	ae = e
	af = V
	ag = am
	ah = an
	ai = g
	aj = 0
	ak = 12
	goto b
at:
	dN = 2
	aw = aX
	K = aW + dN
	Z = al
	aM = g
	cx = dN
	bc = ar
	aN = 0
	bo = bq
	aO = bg + 4
	goto o
au:
	dM = 2
	cG = bg + dM
	cH = aW + dM
	cI = g
	cJ = 0
	cK = cT
	cL = al
	goto n
av:
	eD = e | 15728640
	eE = V
	eF = am
	eG = an
	eH = as
	eI = at
	eJ = au
	goto z
P:
	if uint32(L) <= uint32(T) {
		goto aw
	}
	be = 0
	cT = 15
	if U <= be {
		ae = ay
		af = T
		ag = N
		ah = O
		ai = g
		aj = be
		ak = cT
		goto b
	}
	cU = bd + 1
	bf = T + 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	cV = aV - 13312
	if 41983 < uint32(cV) {
		goto ax
	}
	bq = 1
	if U == bq {
		goto ay
	}
	cW = 8
	e7 = aV<<(uint(cW)%32) | int32(uint32(aV)>>(uint(cW)%32))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(e7)
	if O != 0 {
		goto az
	}
	br = 0
aA:
	if uint32(L) <= uint32(bf) {
		goto aB
	}
	al = br
	az = 0
	ar = cU
	bs = U
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = T + az
	aW = N + az
	if bs < 3 {
		goto au
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(bg+2))))
	cX = aX - 13312
	if 41983 < uint32(cX) {
		goto aD
	}
	if az == U-3 {
		goto at
	}
	e8 = int32(uint32(aX) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aW+2))) = uint8(e8)
	*(*uint8)(unsafe.Add(a, uint32(aW+3))) = uint8(aX)
	if al != 0 {
		goto aE
	}
	bt = 0
aF:
	bu = 2
	bv = az + bu
	cY = T + bv
	if uint32(cY+bu) < uint32(L) {
		al = bt
		az = bv
		ar = ar + 1
		bs = bs - bu
		goto aC
	}
	cZ = 2
	c0 = bt
	c1 = N + bv + cZ
	c2 = 0
	c3 = cY + cZ
aG:
	aP = 0
	aQ = c3
	aR = c1
	aS = c0
	aT = g
	aU = c2
	goto l
aw:
	aP = ay
	aQ = T
	aR = N
	aS = O
	aT = g
	aU = 0
	goto l
ax:
	e = aV
	V = bf
	am = N
	an = O
	c5 = cV
	as = aq
	at = U
	au = cU
aH:
	if 48896 <= uint32(c5) {
		goto aI
	}
	if 57343 < uint32(e) {
		goto av
	}
	if e&1024 != 0 {
		goto as
	}
	aC = e
	aD = V
	aE = am
	aF = an
	bi = as
	bj = at
	do = au
	goto Q
ay:
	aw = aV
	K = N
	Z = O
	aM = g
	cx = 2
	bc = aq
	aN = be
	bo = bq
	aO = bf
	goto o
az:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(O))) = aq
	br = O + 8
	goto aA
aD:
	c4 = 2
	e = aX
	V = bg + 4
	am = aW + c4
	an = al
	c5 = cX
	as = ar
	at = U - az - c4
	au = ar + 1
	goto aH
aB:
	c0 = br
	c1 = N + 2
	c2 = be
	c3 = bf
	goto aG
aE:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(al))) = ar
	bt = al + 8
	goto aF
aI:
	if uint32(L) <= uint32(V) {
		goto aJ
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if !(41984 <= uint32((e9-13312)&65535)) {
		h = e
		t = V
		i = am
		n = an
		u = g
		y = D
		o = as
		v = 0
		q = at
		w = au
		p = 2
		goto a
	}
aJ:
	c6 = 65535
	if base.B2i32(25 < uint32((e&65503-65)&c6))&base.B2i32(10 <= uint32((e-48)&c6)) == 0 {
		goto aK
	}
	fa = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(e-fa) < 128 {
		G = 0
		goto h
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(e-fb) < 128 {
		G = 1
		goto h
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(e-fc) < 128 {
		G = 2
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(e-fd) < 128 {
		G = 3
		goto h
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(e-fe) < 128 {
		G = 4
		goto h
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(e-ff) < 128 {
		G = 5
		goto h
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(e-fg) < 128 {
		G = 6
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(e-fh) {
		goto aL
	}
	G = 7
h:
	c7 = *(*int32)(unsafe.Add(a, uint32(C+G<<2)))
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bw = c8
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bw <= 0 {
		goto aN
	}
	aA = bw - 1
aO:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(f+aA))))
	if fi != G {
		bw = aA
		goto aM
	}
	c9 = aA + 1
	if c9 != 8 {
		goto aP
	}
	bx = 0
aQ:
	if c8 != bx {
		goto aR
	}
	dc = aA
aS:
	*(*uint8)(unsafe.Add(a, uint32(dc+f))) = uint8(G)
	eA = e - c7 | G<<8 | 57472
	eB = G
	eC = c7
	goto A
aK:
	eA = g&255<<8 + 57344 | e
	eB = g
	eC = D
	goto A
aL:
	aa = j + 12
	if uint32(e-192) <= 127 {
		goto aT
	}
	if uint32(e-592) < 128 {
		goto aU
	}
	if uint32(e-880) < 128 {
		goto aV
	}
	if uint32(e-1328) < 128 {
		goto aW
	}
	if uint32(e-12352) < 128 {
		goto aX
	}
	if uint32(e-12448) < 128 {
		goto aY
	}
	if uint32(e-65376) < 128 {
		goto aZ
	}
	dd = -1
	if uint32(e) < 128 {
		bB = dd
		goto E
	}
	de = 0
	if base.B2i32(base.B2i32(uint32(e-118784) < 12288)|base.B2i32(uint32(e) < 13312) == de)&base.B2i32(e&-16384 != 65536) == de {
		goto a0
	}
	if base.B2i32(e == 65279)|base.B2i32(8175 < uint32(e-57344)) != 0 {
		bB = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = e & 65408
	bB = int32(uint32(e-44032) >> 7)
E:
	W = bB
c:
	if W < 0 {
		eK = e
		eL = V
		eM = am
		eN = an
		eO = as
		eP = 0
		eQ = at
		eR = au
		goto y
	}
	df = 1
	dg = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f+dg))))
	dh = dg + df
	if dh&255 != 8 {
		goto a1
	}
	di = 0
a2:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(di)
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(C+bC<<2))) = bD
	bE = base.I32_extend8_s(bC)
	bh = c + 76
	dj = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	bF = dj
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF <= 0 {
		goto a4
	}
	aB = bF - 1
a5:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bh+aB))))
	if fl != bE&255 {
		bF = aB
		goto a3
	}
	dk = aB + 1
	if dk != 8 {
		goto a6
	}
	bG = 0
a7:
	if dj != bG {
		goto a8
	}
	dn = aB
a9:
	*(*uint8)(unsafe.Add(a, uint32(dn+bh))) = uint8(bE)
	h = e - bD | (bC<<16 + 15204352 | W<<8) | 128
	t = V
	i = am
	n = an
	u = bE
	y = bD
	o = as
	v = df
	q = at
	w = au
	p = 3
	goto a
aN:
	aA = 7
	goto aO
aP:
	bx = c9
	goto aQ
aR:
	by = aA
	bz = bx
	da = by
	aY = bz
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(f+aY))))
	*(*uint8)(unsafe.Add(a, uint32(da+f))) = uint8(fj)
	db = aY + 1
	if db != 8 {
		goto bb
	}
	bA = 0
bc:
	fk = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bA != fk {
		by = aY
		bz = bA
		da = by
		aY = bz
		goto ba
	}
	dc = aY
	goto aS
bb:
	bA = db
	goto bc
aT:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 192
	W = 249
	goto c
aU:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 592
	W = 250
	goto c
aV:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 880
	W = 251
	goto c
aW:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1328
	W = 252
	goto c
aX:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 12352
	W = 253
	goto c
aY:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 12448
	W = 254
	goto c
aZ:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 65376
	W = 255
	goto c
a0:
	*(*int32)(unsafe.Add(a, uint32(aa))) = e & 130944
	W = int32(uint32(e) >> 7)
	goto c
a1:
	di = dh
	goto a2
a4:
	aB = 7
	goto a5
a6:
	bG = dk
	goto a7
a8:
	bH = bG
	bI = aB
	aZ = bH
	dl = bI
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bh+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(dl+bh))) = uint8(fm)
	dm = aZ + 1
	if dm != 8 {
		goto be
	}
	bJ = 0
bf:
	fn = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bJ != fn {
		bH = bJ
		bI = aZ
		aZ = bH
		dl = bI
		goto bd
	}
	dn = aZ
	goto a9
be:
	bJ = dm
	goto bf
R:
	aP = aC
	aQ = aD
	aR = aE
	aS = aF
	aT = g
	aU = 0
	goto l
S:
	ae = aC
	af = aD
	ag = aE
	ah = aF
	ai = g
	aj = 0
	ak = 12
	goto b
t:
	if uint32(L) <= uint32(av) {
		goto m
	}
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if fA != aC&65535 {
		goto m
	}
	if uint32(P-56614080) <= 127 {
		goto bg
	}
	if uint32(P-56614480) < 128 {
		goto bh
	}
	if uint32(P-56614768) < 128 {
		goto bi
	}
	if uint32(P-56615216) < 128 {
		goto bj
	}
	if uint32(P-56626240) < 128 {
		goto bk
	}
	if uint32(P-56626336) < 128 {
		goto bl
	}
	if uint32(P-56679264) < 128 {
		goto bm
	}
	if uint32(x) < 128 {
		goto m
	}
	dC = 0
	if base.B2i32(base.B2i32(uint32(P-56732672) < 12288)|base.B2i32(uint32(x) < 13312) == dC)&base.B2i32(x&-16384 != 65536) == dC {
		goto bn
	}
	if base.B2i32(x == 65279)|base.B2i32(8175 < uint32(P-56671232)) != 0 {
		goto m
	}
	dE = x & 65408
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dE
	Q = dE
	ab = int32(uint32(P-56657920) >> 7)
d:
	dF = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+dF))))
	*(*int32)(unsafe.Add(a, uint32(C+a1<<2))) = Q
	dG = dF + 1
	if dG&255 != 8 {
		goto bo
	}
	bR = 0
bp:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(bR)
	dH = base.I32_extend8_s(bR)
	bS = dH
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS <= 0 {
		goto br
	}
	aH = bS - 1
bs:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(f+aH))))
	if fB != a1 {
		bS = aH
		goto bq
	}
	dI = aH + 1
	if dI != 8 {
		goto bt
	}
	bT = 0
bu:
	if dH != bT {
		goto bv
	}
	dL = aH
bw:
	*(*uint8)(unsafe.Add(a, uint32(dL+f))) = uint8(a1)
	h = x - Q | (ab<<8 + 268304384 | a1<<21) | -251658112
	t = av
	i = aE
	n = aF
	u = a1
	y = Q
	o = bi
	v = 1
	q = bj
	w = bL
	p = 4
	goto a
T:
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if uint32((fw-13312)&65535) < 41984 {
		goto t
	}
	goto U
W:
	aG = 7
	goto X
Y:
	bN = dr
	goto Z
aa:
	bO = aG
	bP = bN
	ds = bO
	a0 = bP
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0))))
	*(*uint8)(unsafe.Add(a, uint32(ds+f))) = uint8(fy)
	dt = a0 + 1
	if dt != 8 {
		goto by
	}
	bQ = 0
bz:
	fz = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bQ != fz {
		bO = a0
		bP = bQ
		ds = bO
		a0 = bP
		goto bx
	}
	du = a0
	goto ab
by:
	bQ = dt
	goto bz
m:
	h = aC<<16 | bK
	t = av
	i = aE
	n = aF
	u = g
	y = D
	o = bi
	v = 0
	q = bj
	w = bL
	p = 4
	goto a
bg:
	dv = 192
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dv
	Q = dv
	ab = 249
	goto d
bh:
	dw = 592
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dw
	Q = dw
	ab = 250
	goto d
bi:
	dx = 880
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dx
	Q = dx
	ab = 251
	goto d
bj:
	dy = 1328
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dy
	Q = dy
	ab = 252
	goto d
bk:
	dz = 12352
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dz
	Q = dz
	ab = 253
	goto d
bl:
	dA = 12448
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dA
	Q = dA
	ab = 254
	goto d
bm:
	dB = 65376
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dB
	Q = dB
	ab = 255
	goto d
bn:
	dD = x & 130944
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dD
	Q = dD
	ab = int32(uint32(x) >> 7)
	goto d
bo:
	bR = dG
	goto bp
br:
	aH = 7
	goto bs
bt:
	bT = dI
	goto bu
bv:
	bU = aH
	bV = bT
	dJ = bU
	a2 = bV
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(f+a2))))
	*(*uint8)(unsafe.Add(a, uint32(dJ+f))) = uint8(fC)
	dK = a2 + 1
	if dK != 8 {
		goto bB
	}
	bW = 0
bC:
	fD = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if bW != fD {
		bU = a2
		bV = bW
		dJ = bU
		a2 = bV
		goto bA
	}
	dL = a2
	goto bw
bB:
	bW = dK
	goto bC
bD:
	ae = d
	af = r
	ag = l
	ah = k
	ai = g
	aj = z
	ak = 12
	goto b
bE:
	if uint32(d) <= 159 {
		goto bF
	}
	if base.B2i32(d == 65279)|base.B2i32(65520 <= uint32(d)) != 0 {
		goto p
	}
	fV = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(d-fV) < 128 {
		F = 0
		goto i
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(d-fW) < 128 {
		F = 1
		goto i
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(d-fX) < 128 {
		F = 2
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(d-fY) < 128 {
		F = 3
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(d-fZ) < 128 {
		F = 4
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(d-f0) < 128 {
		F = 5
		goto i
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(d-f1) < 128 {
		F = 6
		goto i
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(d-f2) {
		goto bG
	}
	F = 7
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(C+F<<2)))
	if uint32(L) <= uint32(r) {
		goto r
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32(a8+127) < uint32(a9) {
		goto s
	}
	if uint32(a8) <= uint32(a9) {
		goto r
	}
	if 127 < uint32(a9) {
		goto s
	}
	if 31 < uint32(a9) {
		goto r
	}
	if int32(1)<<(uint(a9)%32)&9729 == 0 {
		goto s
	}
r:
	ej = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	cf = ej
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf <= 0 {
		goto bI
	}
	aK = cf - 1
bJ:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+aK))))
	if f3 != F {
		cf = aK
		goto bH
	}
	ek = aK + 1
	if ek != 8 {
		goto bK
	}
	cg = 0
bL:
	if ej != cg {
		goto bM
	}
	en = aK
bN:
	*(*uint8)(unsafe.Add(a, uint32(en+f))) = uint8(F)
	h = d - a8 | F<<8 | 4224
	t = r
	i = l
	n = k
	u = F
	y = a8
	o = A
	v = z
	q = B
	w = E
	p = 2
	goto a
ap:
	fG = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(s-fG) < 128 {
		J = 0
		goto j
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(s-fH) < 128 {
		J = 1
		goto j
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(s-fI) < 128 {
		J = 2
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(s-fJ) < 128 {
		J = 3
		goto j
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(s-fK) < 128 {
		J = 4
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(s-fL) < 128 {
		J = 5
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if uint32(s-fM) < 128 {
		J = 6
		goto j
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 127 < uint32(s-fN) {
		goto bO
	}
	J = 7
j:
	dU = *(*int32)(unsafe.Add(a, uint32(C+J<<2)))
	dV = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	b4 = dV
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b4 <= 0 {
		goto bQ
	}
	aI = b4 - 1
bR:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(f+aI))))
	if fO != J {
		b4 = aI
		goto bP
	}
	dW = aI + 1
	if dW != 8 {
		goto bS
	}
	b5 = 0
bT:
	if dV != b5 {
		goto bU
	}
	dZ = aI
bV:
	*(*uint8)(unsafe.Add(a, uint32(dZ+f))) = uint8(J)
	h = s - dU | J<<8 | 4224
	t = a4
	i = l
	n = k
	u = J
	y = dU
	o = A
	v = z
	q = B
	w = a3
	p = 2
	goto a
q:
	dR = 0
	b3 = b2
	dS = b1
	goto aq
an:
	if uint32(L) <= uint32(I) {
		aP = ao
		aQ = I
		aR = l
		aS = k
		aT = g
		aU = z
		goto l
	}
	if B <= 0 {
		goto bW
	}
	E = bk + 1
	r = I + 2
	d = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if 95 < uint32((d-32)&65535) {
		goto bX
	}
bY:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(d)
	if k == 0 {
		b1 = r
		b2 = E
		goto q
	}
	bZ = r
	b0 = E
	goto D
bW:
	ae = ao
	af = I
	ag = l
	ah = k
	ai = g
	aj = z
	ak = 15
	goto b
bZ:
	dP = d - D
	if uint32(dP) <= 127 {
		goto b0
	}
	if d&63488 != 55296 {
		goto bE
	}
	if d&1024 != 0 {
		goto bD
	}
	ao = d
	I = r
	bX = 1
	bk = E
	goto C
b1:
	eK = d | 256
	eL = r
	eM = l
	eN = k
	eO = A
	eP = z
	eQ = B
	eR = E
	goto y
bX:
	if 31 < uint32(d) {
		goto bZ
	}
	if int32(1)<<(uint(d)%32)&9729 == 0 {
		goto b1
	}
	goto bY
b0:
	fE = dP | 128
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(fE)
	if k != 0 {
		bZ = r
		b0 = E
		goto D
	}
	b1 = r
	b2 = E
	goto q
ao:
	ae = ao
	af = I
	ag = l
	ah = k
	ai = g
	aj = z
	ak = 12
	goto b
bO:
	if uint32(R-56614080) <= 127 {
		goto b2
	}
	if uint32(R-56614480) < 128 {
		goto b3
	}
	if uint32(R-56614768) < 128 {
		goto b4
	}
	if uint32(R-56615216) < 128 {
		goto b5
	}
	if uint32(R-56626240) < 128 {
		goto b6
	}
	if uint32(R-56626336) < 128 {
		goto b7
	}
	if uint32(R-56679264) < 128 {
		goto b8
	}
	if uint32(s) < 128 {
		goto F
	}
	d7 = 0
	if base.B2i32(base.B2i32(uint32(R-56732672) < 12288)|base.B2i32(uint32(s) < 13312) == d7)&base.B2i32(s&-16384 != 65536) == d7 {
		goto b9
	}
	if base.B2i32(s == 65279)|base.B2i32(8175 < uint32(R-56671232)) != 0 {
		goto F
	}
	d9 = s & 65408
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d9
	S = d9
	ac = int32(uint32(R-56657920) >> 7)
e:
	ea = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ea))))
	*(*int32)(unsafe.Add(a, uint32(C+a6<<2))) = S
	eb = ea + 1
	if eb&255 != 8 {
		goto ca
	}
	b9 = 0
cb:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(b9)
	ec = base.I32_extend8_s(b9)
	ca = ec
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ca <= 0 {
		goto cd
	}
	aJ = ca - 1
ce:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(f+aJ))))
	if fR != a6 {
		ca = aJ
		goto cc
	}
	ed = aJ + 1
	if ed != 8 {
		goto cf
	}
	cb = 0
cg:
	if ec != cb {
		goto ch
	}
	eg = aJ
ci:
	*(*uint8)(unsafe.Add(a, uint32(eg+f))) = uint8(a6)
	h = s - S | (ac<<8 - 131072 | a6<<21) | 184549504
	t = a4
	i = l
	n = k
	u = a6
	y = S
	o = A
	v = z
	q = B
	w = a3
	p = 4
	goto a
bQ:
	aI = 7
	goto bR
bS:
	b5 = dW
	goto bT
bU:
	b6 = aI
	b7 = b5
	dX = b6
	a5 = b7
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(f+a5))))
	*(*uint8)(unsafe.Add(a, uint32(dX+f))) = uint8(fP)
	dY = a5 + 1
	if dY != 8 {
		goto ck
	}
	b8 = 0
cl:
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if b8 != fQ {
		b6 = a5
		b7 = b8
		dX = b6
		a5 = b7
		goto cj
	}
	dZ = a5
	goto bV
ck:
	b8 = dY
	goto cl
F:
	fU = 15
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(fU)
	eh = 1
	if k != 0 {
		goto cm
	}
	ei = 0
cn:
	h = ao<<16 | bY
	t = a4
	i = l + eh
	n = ei
	u = g
	y = D
	o = A
	v = 0
	q = B - eh
	w = a3
	p = 4
	goto a
b2:
	d0 = 192
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d0
	S = d0
	ac = 249
	goto e
b3:
	d1 = 592
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d1
	S = d1
	ac = 250
	goto e
b4:
	d2 = 880
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d2
	S = d2
	ac = 251
	goto e
b5:
	d3 = 1328
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d3
	S = d3
	ac = 252
	goto e
b6:
	d4 = 12352
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d4
	S = d4
	ac = 253
	goto e
b7:
	d5 = 12448
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d5
	S = d5
	ac = 254
	goto e
b8:
	d6 = 65376
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d6
	S = d6
	ac = 255
	goto e
b9:
	d8 = s & 130944
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d8
	S = d8
	ac = int32(uint32(s) >> 7)
	goto e
ca:
	b9 = eb
	goto cb
cd:
	aJ = 7
	goto ce
cf:
	cb = ed
	goto cg
ch:
	cc = aJ
	cd = cb
	ee = cc
	a7 = cd
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(f+a7))))
	*(*uint8)(unsafe.Add(a, uint32(ee+f))) = uint8(fS)
	ef = a7 + 1
	if ef != 8 {
		goto cp
	}
	ce = 0
cq:
	fT = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if ce != fT {
		cc = a7
		cd = ce
		ee = cc
		a7 = cd
		goto co
	}
	eg = a7
	goto ci
cp:
	ce = ef
	goto cq
cm:
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	ei = k + 4
	goto cn
bF:
	h = d&127 | 512
	t = r
	i = l
	n = k
	u = g
	y = D
	o = A
	v = z
	q = B
	w = E
	p = 2
	goto a
bG:
	f6 = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(d-f6) < 128 {
		goto cr
	}
	f7 = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(d-f7) < 128 {
		goto cs
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(d-f8) < 128 {
		goto ct
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(d-f9) < 128 {
		goto cu
	}
	ga = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(d-ga) < 128 {
		goto cv
	}
	gb = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(d-gb) < 128 {
		goto cw
	}
	gc = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(d-gc) < 128 {
		goto cx
	}
	gd = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(d-gd) < 128 {
		goto cy
	}
	eo = -1
cz:
	X = eo
k:
	if 0 <= X {
		goto cA
	}
	ad = j + 12
	if uint32(d-192) <= 127 {
		goto cB
	}
	if uint32(d-592) < 128 {
		goto cC
	}
	if uint32(d-880) < 128 {
		goto cD
	}
	if uint32(d-1328) < 128 {
		goto cE
	}
	if uint32(d-12352) < 128 {
		goto cF
	}
	if uint32(d-12448) < 128 {
		goto cG
	}
	if uint32(d-65376) < 128 {
		goto cH
	}
	eq = -1
	if uint32(d) < 128 {
		ck = eq
		goto G
	}
	er = 0
	if base.B2i32(base.B2i32(uint32(d-118784) < 12288)|base.B2i32(uint32(d) < 13312) == er)&base.B2i32(d&-16384 != 65536) == er {
		goto cI
	}
	if base.B2i32(d == 65279)|base.B2i32(8175 < uint32(d-57344)) != 0 {
		ck = eq
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d & 65408
	ck = int32(uint32(d-44032) >> 7)
G:
	Y = ck
f:
	if 0 <= Y {
		goto cJ
	}
	if 41983 < uint32((d-13312)&65535) {
		goto p
	}
	if uint32(r) < uint32(L) {
		goto cK
	}
cL:
	eD = d | 983040
	eE = r
	eF = l
	eG = k
	eH = A
	eI = B
	eJ = E
	goto z
s:
	h = F<<8 + 384 | (d - a8)
	t = r
	i = l
	n = k
	u = g
	y = D
	o = A
	v = z
	q = B
	w = E
	p = 2
	goto a
bI:
	aK = 7
	goto bJ
bK:
	cg = ek
	goto bL
bM:
	ch = aK
	ci = cg
	el = ch
	ba = ci
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ba))))
	*(*uint8)(unsafe.Add(a, uint32(el+f))) = uint8(f4)
	em = ba + 1
	if em != 8 {
		goto cN
	}
	cj = 0
cO:
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if cj != f5 {
		ch = ba
		ci = cj
		el = ch
		ba = ci
		goto cM
	}
	en = ba
	goto bN
cN:
	cj = em
	goto cO
cr:
	X = 0
	goto k
cs:
	X = 1
	goto k
ct:
	X = 2
	goto k
cu:
	X = 3
	goto k
cv:
	X = 4
	goto k
cw:
	X = 5
	goto k
cx:
	X = 6
	goto k
cy:
	eo = 7
	goto cz
cA:
	ep = 2
	ge = *(*int32)(unsafe.Add(a, uint32(X<<(uint(ep)%32))+uint32(_consts[26])))
	h = X<<8 + 256 | (d - ge)
	t = r
	i = l
	n = k
	u = g
	y = D
	o = A
	v = z
	q = B
	w = E
	p = ep
	goto a
cB:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 192
	Y = 249
	goto f
cC:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 592
	Y = 250
	goto f
cD:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 880
	Y = 251
	goto f
cE:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1328
	Y = 252
	goto f
cF:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 12352
	Y = 253
	goto f
cG:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 12448
	Y = 254
	goto f
cH:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 65376
	Y = 255
	goto f
cI:
	*(*int32)(unsafe.Add(a, uint32(ad))) = d & 130944
	Y = int32(uint32(d) >> 7)
	goto f
cJ:
	es = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(f+es))))
	et = es + 1
	if et&255 != 8 {
		goto cP
	}
	eu = 0
cQ:
	*(*uint8)(unsafe.Add(a, uint32(c)+75)) = uint8(eu)
	cm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(C+cl<<2))) = cm
	cn = base.I32_extend8_s(cl)
	bl = c + 76
	ev = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	co = ev
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if co <= 0 {
		goto cS
	}
	aL = co - 1
cT:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(bl+aL))))
	if gf != cn&255 {
		co = aL
		goto cR
	}
	ew = aL + 1
	if ew != 8 {
		goto cU
	}
	cp = 0
cV:
	if ev != cp {
		goto cW
	}
	ez = aL
cX:
	*(*uint8)(unsafe.Add(a, uint32(ez+bl))) = uint8(cn)
	h = d - cm | (cl<<16 + 1572864 | Y<<8) | 128
	t = r
	i = l
	n = k
	u = cn
	y = cm
	o = A
	v = z
	q = B
	w = E
	p = 3
	goto a
cP:
	eu = et
	goto cQ
cS:
	aL = 7
	goto cT
cU:
	cp = ew
	goto cV
cW:
	cq = cp
	cr = aL
	bb = cq
	ex = cr
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bb))))
	*(*uint8)(unsafe.Add(a, uint32(ex+bl))) = uint8(gg)
	ey = bb + 1
	if ey != 8 {
		goto cZ
	}
	cs = 0
c0:
	gh = int32(*(*int8)(unsafe.Add(a, uint32(c)+75)))
	if cs != gh {
		cq = cs
		cr = bb
		bb = cq
		ex = cr
		goto cY
	}
	ez = bb
	goto cX
cZ:
	cs = ey
	goto c0
cK:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if 41983 < uint32((gi-13312)&65535) {
		goto p
	}
	goto cL
ac:
	aw = h
	K = i
	Z = n
	aM = u
	cx = p
	bc = o
	aN = v
	bo = q
	aO = t
	goto o
ad:
	switch p - 3 {
	case 0:
		ct = i
		goto H
	case 1:
		goto c1
	default:
		cu = i
	}
c2:
	eS = 8
	gl = h<<(uint(eS)%32) | int32(uint32(h&65280)>>(uint(eS)%32))
	*(*uint16)(unsafe.Add(a, uint32(cu))) = uint16(gl)
	eU = cu
	eV = 0
	goto ag
H:
	gk = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(gk)
	cu = ct + 1
	goto c2
c1:
	gj = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gj)
	ct = i + 1
	goto H
u:
	gn = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(gn)
	*(*int32)(unsafe.Add(a, uint32(cw))) = o
	bm = cv + 1
	bn = cw + 4
	goto af
ae:
	gm = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(gm)
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	cv = i + 1
	cw = n + 4
	goto u
v:
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(aw)
	goto aj
w:
	gs = int32(uint32(aw) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(gs)
	eW = cB + 1
	goto v
x:
	gr = int32(uint32(aw) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(gr)
	cB = cA + 1
	goto w
ai:
	gq = int32(uint32(aw) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(ap)+76)) = uint8(gq)
	cA = ap + 77
	goto x
I:
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(ax)
	cG = aO
	cH = cF + 1
	cI = aM
	cJ = aN
	cK = bp
	cL = 0
	goto n
J:
	*(*int32)(unsafe.Add(a, uint32(cE))) = bc
	ae = eX
	af = aO
	ag = e0
	ah = cE + 4
	ai = aM
	aj = aN
	ak = bp
	goto b
ak:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ax)
	eZ = K + 1
	if Z != 0 {
		e0 = eZ
		cE = Z
		goto J
	}
	cG = aO
	cH = eZ
	cI = aM
	cJ = aN
	cK = bp
	cL = 0
	goto n
K:
	*(*int32)(unsafe.Add(a, uint32(cD))) = bc
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(ax)
	e0 = cC + 1
	cE = cD + 4
	goto J
al:
	gw = int32(uint32(ax) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(gw)
	eY = K + 1
	if Z == 0 {
		cF = eY
		goto I
	}
	cC = eY
	cD = Z
	goto K
am:
	gt = int32(uint32(ax) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(gt)
	if Z != 0 {
		*(*int32)(unsafe.Add(a, uint32(Z))) = bc
		gv = int32(uint32(ax) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(gv)
		cC = K + 2
		cD = Z + 4
		goto K
	}
	gu = int32(uint32(ax) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(K)+1)) = uint8(gu)
	cF = K + 2
	goto I
}
func Fn20072(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, ja, j, jb, cd, jc, p, jd, je, es, jf, jg, o, jh, ce, et int32
	var ji, eu, ev, jj, jk, n, jl, g, cf, jm, jn, cg, jo, k, jp, jq int32
	var jr, ew, js, jt, ju, ex, jv, ey, jw, jx, ez, jy, jz, jA, ch, jB int32
	var f, jC, jD, jE, jF, jG, jH, eA, ci, jI, jJ, jK, eB, jL, D, eC int32
	var jM, jN, jO, jP, jQ, jR, jS, eD, jT, jU, jV, eE, aV, jW, B, jX int32
	var jY, jZ, cj, j0, j1, j2, E, j3, j4, j5, s, j6, j7, j8, j9, eF int32
	var ka, kb, kc, kd, aq, ke, kf, eG, kg, kh, ck, ki, kj, kk, kl, S int32
	var G, H, I, km, kn, aW, ar, T, aX, t, aY, q, u, aZ, a0, v int32
	var a1, J, a2, a3, a4, a5, a6, a7, cl, ko, kp, a8, eH, kq, kr, eI int32
	var eJ, a9, cm, eK, U, as, eL, ba, cn, eM, eN, co, cp, eO, eP, eQ int32
	var cq, cr, eR, eS, bb, at, ks, bc, cs, bd, K, eT, eU, ct, cu, cv int32
	var eV, X, cw, y, Y, z, V, eW, eX, eY, L, eZ, au, e0, e1, e2 int32
	var cx, e3, cy, e4, cz, kt, ku, kv, av, kw, e5, e6, e7, kx, e8, cA int32
	var e9, fa, fb, fc, ky, fd, fe, ff, cB, fg, cC, cD, fh, fi, fj, fk int32
	var kz, kA, fl, cE, cF, kB, kC, cG, kD, fm, fn, kE, fo, cH, aw, be int32
	var cI, cJ, fp, fq, kF, bf, fr, bg, cK, cL, fs, kG, ft, fu, fv, kH int32
	var cM, cN, fw, fx, cO, fy, fz, fA, fB, fC, fD, fE, ax, fF, fG, cP int32
	var fH, cQ, fI, cR, kI, kJ, kK, ay, fJ, kL, kM, fK, cS, fL, fM, fN int32
	var fO, fP, fQ, cT, fR, fS, fT, fU, kN, kO, bh, bi, kP, kQ, cU, cV int32
	var kR, kS, fV, bj, fW, fX, cW, fY, fZ, f0, kT, kU, bk, kV, f1, cX int32
	var cY, f2, bl, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, cZ int32
	var gf, gg, gh, gi, gj, gk, gl, gm, c0, gn, gp, gq, gr, kW, kX, c1 int32
	var kY, gs, gt, kZ, gu, c2, az, bm, c3, c4, gv, gw, k0, bn, gx, bo int32
	var c5, c6, gy, k1, gz, gA, gB, k2, c7, c8, gC, gD, c9, gE, gF, gG int32
	var gH, gI, gJ, gK, da, k3, gL, gM, k4, gN, db, aA, bp, dc, dd, gO int32
	var gP, k5, bq, gQ, br, de, df, gR, k6, gS, gT, gU, k7, dg, dh, gV int32
	var gW, di, gX, gY, gZ, g0, g1, g2, g3, dj, g4, g5, g6, g7, g8, aB int32
	var aC, bs, aD, bt, aE, bu, dk, dl, bv, dm, g9, dn, ha, hb, do, dp int32
	var hc, dq, hd, dr, ds, dt, du, dv, dw, he, k8, bw, Z, h, i, F int32
	var aa, ab, ac, ad, bx, by, ae, bz, bA, af, k9, la, l, C, lb, dx int32
	var lc, bB, hf, hg, aF, ld, le, lf, lg, lh, li, lj, hh, hi, d, hj int32
	var lk, ll, hk, lm, hl, hm, ln, lo, hn, lp, lq, lr, ho, bC, ls, hp int32
	var lt, hq, dy, lu, lv, lw, lx, dz, dA, ly, lz, lA, lB, dB, hr, dC int32
	var hs, lC, ht, lD, lE, lF, lG, lH, hu, lI, hv, lJ, lK, bD, lL, hw int32
	var lM, lN, dD, hx, dE, hy, hz, hA, lO, lP, lQ, lR, lS, lT, bE, lU int32
	var hB, lV, hC, dF, lW, lX, lY, lZ, dG, dH, l1, l2, l3, l4, dI, hD int32
	var l5, l6, l7, l8, l9, ma, mb, mc, md, aG, me, hE, mf, mg, mh, N int32
	var mi, mj, mk, ml, mm, dJ, mn, O, mo, hF, mp, mq, mr, ms, mt, mu int32
	var mv, mw, mx, dK, my, mz, mA, mB, mC, mD, mE, P, mF, mG, mH, mI int32
	var mJ, mK, aH, mL, c, mM, mN, hG, mO, dL, hH, mP, mQ, hI, mR, hJ int32
	var hK, mS, mT, hL, mU, mV, mW, hM, bF, mX, hN, mY, hO, dM, mZ, m0 int32
	var m1, m2, dN, dO, m3, m4, m5, m6, dP, hP, e, w, m7, aI, m8, hQ int32
	var m9, na, nb, nc, nd, ne, aJ, nf, hR, ng, nh, ni, hS, nj, nk, nl int32
	var hT, nm, nn, aK, no, np, ag, nq, nr, ns, nt, nu, nv, hU, dQ, nw int32
	var nx, aL, dR, ah, ny, nz, nA, nB, hV, nC, nD, nE, hW, nF, nG, aM int32
	var bG, hX, nH, nI, nJ, nK, hY, dS, nL, nM, nN, nO, bH, nP, hZ, nQ int32
	var h0, dT, nR, nS, nT, nU, dU, dV, nV, nW, nX, nY, dW, h1, nZ, n0 int32
	var n1, n2, n3, n4, dX, n5, n6, n7, n8, n9, oa, ob, h2, oc, od, h3 int32
	var h4, dY, Q, h5, h6, h7, h8, aN, h9, x, ia, ib, dZ, bI, bJ, aO int32
	var ic, id, oe, of, bK, og, bL, bM, ai, bN, aP, bO, oh, ie, ig, oi int32
	var aj, ih, ii, aQ, bP, bQ, aR, ij, bR, oj, ik, il, ok, d0, im, in int32
	var ol, bS, io, ip, bT, iq, ir, is, bU, it, iu, iv, iw, ix, aS, iy int32
	var om, on, oo, op, oq, iz, or, os, iA, ot, ou, ov, iB, iC, iD, ow int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, iE, iF, iG, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, d1, b5, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var ox, oy, oz, b6, ak, R, r, A, b7, b8, b9, ca, cb, oA, oB, oC int32
	var oD, oE, oF, oG, W, oH, oI, iP, oJ, oK, oL, oM, eb, oN, iQ, oO int32
	var oP, oQ, oR, ec, oS, oT, oU, oV, oW, oX, oY, oZ, o0, ed, ee, cc int32
	var ef, iR, iS, o1, o2, o3, eg, eh, ei, iT, o4, ej, ek, el, o5, o6 int32
	var o7, o8, o9, iU, em, iV, pa, iW, iX, iY, iZ, pb, pc, en, eo, pd int32
	var aT, aU int32
	var i0, pe, ep, eq, al, am, an, i1, er, ao, i2, i3, i4, i5, i6, i7 int64
	var pf, pg, i8, i9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jj, jm, jr, jJ, jM, jQ, ki, ks, le, li, lF, l5, l7, l9, mb, mF
	_, _, _, _, _, _, _, _, _, _, _, _, _ = mH, mJ, n0, n2, om, oo, oJ, oP, oV, oX, oZ, o1, o5
	ap = 0
	ja = m.G0
	j = ja - 80
	m.G0 = j
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if jb == ap {
		aT = ap
		aU = j
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if cd != 0 {
		aT = cd
		aU = j
		goto b
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+592)))
	if jc == 0 {
		aT = cd
		aU = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 0
	m.StepsLeft = b - 1
	p = Fn17997(m, l0+368, j+76)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if 0 < je {
		goto ab
	}
	if p == 0 {
		en = l0
		eo = j
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(p)))
	if es != 55173476 {
		goto ac
	}
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if jf == 0 {
		goto ad
	}
	jg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.StepsLeft = b - 1
	o = Fn17188(m, j+12, jg+24)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	et = 0
	ji = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	eu = int32(*(*int16)(unsafe.Add(a, uint32(ce)+4)))
	if eu < et {
		goto ae
	}
	ev = eu >> 5
af:
	m.StepsLeft = b - 1
	jj = Fn17232(m, o, ce, et, ev)
	a = m.M
	b = m.StepsLeft
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	n = Fn17080(m, 232)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	if n == 0 {
		goto ag
	}
	g = j + 76
	*(*int32)(unsafe.Add(a, uint32(n))) = 55171804
	i0 = 0
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = i0
	*(*int32)(unsafe.Add(a, uint32(n))) = 55173476
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = i0
	cf = 0
	m.StepsLeft = b - 1
	jm = Fn17529(m, n+20, 9076941, cf, cf, cf)
	a = m.M
	b = m.StepsLeft
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+228)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(n)+224)) = cg
	jo = m.G0
	k = jo - 576
	m.G0 = k
	jp = *(*int32)(unsafe.Add(a, uint32(g)))
	if cg < jp {
		goto o
	}
	jq = *(*int32)(unsafe.Add(a, _consts[34]))
	if jq == 2 {
		goto t
	}
	jr = 57645052
	ew = 0
	js = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if js == ew {
		goto ah
	}
ai:
	ju = *(*int32)(unsafe.Add(a, _consts[34]))
	if ju == 0 {
		goto aj
	}
	jv = *(*int32)(unsafe.Add(a, _consts[34]))
	if jv != 1 {
		ey = ew
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = aU + 80
	m.StepsLeft = b
	return aT
a:
	m.StepsLeft = b
	return 0
n:
	pd = *(*int32)(unsafe.Add(a, uint32(en)+572))
	aT = pd
	aU = eo
	goto b
v:
	pb = *(*int32)(unsafe.Add(a, uint32(iY)+4))
	m.StepsLeft = b - 1
	m.T0[pb].(func(*base.Module, int32))(m, iX)
	a = m.M
	b = m.StepsLeft
	pc = m.ExcPending
	if pc != 0 {
		goto a
	}
	en = iW
	eo = iZ
	goto n
w:
	pa = *(*int32)(unsafe.Add(a, uint32(em)))
	iW = iU
	iX = em
	iY = pa
	iZ = iV
	goto v
ak:
	m.StepsLeft = b - 1
	o7 = Fn18126(m, ee)
	a = m.M
	b = m.StepsLeft
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, o7)
	a = m.M
	b = m.StepsLeft
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	iU = ed
	em = ef
	iV = cc
	goto w
ag:
	m.StepsLeft = b - 1
	o5 = Fn17194(m, o)
	a = m.M
	b = m.StepsLeft
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	aT = 0
	aU = j
	goto b
x:
	if ek == 0 {
		en = ej
		eo = el
		goto n
	}
	iU = ej
	em = ek
	iV = el
	goto w
ab:
	ej = l0
	ek = p
	el = j
	goto x
ac:
	iW = l0
	iX = p
	iY = es
	iZ = j
	goto v
y:
	m.StepsLeft = b - 1
	Fn18138(m, eh, 4, 17, ei+76)
	a = m.M
	b = m.StepsLeft
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(eg)+572)) = eh
	ej = eg
	ek = iT
	el = ei
	goto x
ad:
	eg = l0
	eh = p
	ei = j
	iT = 0
	goto y
ae:
	ev = ji
	goto af
z:
	jB = *(*int32)(unsafe.Add(a, uint32(g)))
	if jB <= 0 {
		goto al
	}
	ed = l0
	ee = n
	cc = j
	ef = p
	iR = k
	iS = o
am:
	m.G0 = iR + 576
	m.StepsLeft = b - 1
	o1 = Fn17194(m, iS)
	a = m.M
	b = m.StepsLeft
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(cc)+76))
	if 0 < o3 {
		goto ak
	}
	eg = ed
	eh = ee
	ei = cc
	iT = ef
	goto y
o:
	ch = 0
	goto z
A:
	jy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < jy {
		goto o
	}
	jz = *(*int32)(unsafe.Add(a, _consts[36]))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+220))
	ch = jA
	goto z
t:
	ez = *(*int32)(unsafe.Add(a, _consts[37]))
	if ez <= 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ez
	goto o
an:
	if ey == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn17911(m, g)
	a = m.M
	b = m.StepsLeft
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[37])) = jx
	*(*int32)(unsafe.Add(a, _consts[34])) = 2
	goto A
ah:
	m.StepsLeft = b - 1
	Fn17101(m, 28, 10665)
	a = m.M
	b = m.StepsLeft
	jt = 1
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(jt)
	goto ai
u:
	goto an
aj:
	ex = 1
	*(*int32)(unsafe.Add(a, _consts[34])) = ex
	ey = ex
	goto u
al:
	f = k + 80
	*(*int32)(unsafe.Add(a, uint32(f))) = 55434292
	m.StepsLeft = b - 1
	jC = Fn17852(m, g)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jC
	m.StepsLeft = b - 1
	jE = Fn17853(m, g)
	a = m.M
	b = m.StepsLeft
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = jE
	m.StepsLeft = b - 1
	jG = Fn17854(m, g)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = jG
	eA = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eA
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	pe = *(*int64)(unsafe.Add(a, uint32(eA)+76))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = pe
	m.StepsLeft = b - 1
	ci = Fn17080(m, 468)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	if ci != 0 {
		goto ao
	}
ap:
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+41)) = uint8(eB)
	jL = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(jL)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ci
	D = k + 124
	ep = 0
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = ep
	*(*uint8)(unsafe.Add(a, uint32(D)+20)) = uint8(eB)
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 55130816
	*(*int32)(unsafe.Add(a, uint32(D))) = 55130676
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = ep
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = ep
	*(*int64)(unsafe.Add(a, uint32(D)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k + 176
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+448)) = eC
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = eC
	m.StepsLeft = b - 1
	jM = Fn17596(m, k+532, g)
	a = m.M
	b = m.StepsLeft
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18108(m, k+552, g)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	jP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.StepsLeft = b - 1
	jQ = Fn17734(m, jP, g)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	jS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < jS {
		goto aq
	}
	eD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if eD == 0 {
		goto ar
	}
	jT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	Fn19985(m, eD, jT, g)
	a = m.M
	b = m.StepsLeft
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < jV {
		goto as
	}
p:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = eE
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = 55434460
	aV = k + 76
	jW = m.G0
	B = jW - 48
	m.G0 = B
	jX = *(*int32)(unsafe.Add(a, uint32(g)))
	if eE < jX {
		b6 = l0
		ak = g
		R = f
		r = ap
		A = n
		b7 = j
		b8 = p
		b9 = k
		ca = o
		cb = B
		goto q
	}
	jY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+76))
	if jZ == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	cj = Fn17080(m, 332)
	a = m.M
	b = m.StepsLeft
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	if cj != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	d1 = l0
	b5 = cj
	d2 = g
	d3 = f
	d4 = 0
	d5 = n
	d6 = j
	d7 = p
	d8 = k
	d9 = o
	ea = B
aw:
	if b5 == 0 {
		b6 = d1
		ak = d2
		R = d3
		r = d4
		A = d5
		b7 = d6
		b8 = d7
		b9 = d8
		ca = d9
		cb = ea
		goto q
	}
	ox = *(*int32)(unsafe.Add(a, uint32(b5)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+4))
	m.StepsLeft = b - 1
	m.T0[oy].(func(*base.Module, int32))(m, b5)
	a = m.M
	b = m.StepsLeft
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	b6 = d1
	ak = d2
	R = d3
	r = d4
	A = d5
	b7 = d6
	b8 = d7
	b9 = d8
	ca = d9
	cb = ea
q:
	m.G0 = cb + 48
	oA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 0 < oA {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn17528(m, r+88)
	a = m.M
	b = m.StepsLeft
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 0 < oF {
		goto ay
	}
	m.StepsLeft = b - 1
	W = Fn17080(m, 224)
	a = m.M
	b = m.StepsLeft
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	if W == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = 55169136
	iP = r + 88
	m.StepsLeft = b - 1
	oJ = Fn17530(m, W+16, iP)
	a = m.M
	b = m.StepsLeft
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+220)) = r
	oL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = oL + 1
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = W
	oM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = oM
	eb = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = eb
	oN = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	*(*int32)(unsafe.Add(a, uint32(eb)+8)) = oN + 1
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	iQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	oO = *(*int32)(unsafe.Add(a, uint32(iQ)+8))
	*(*int32)(unsafe.Add(a, uint32(iQ)+8)) = oO + 1
	m.StepsLeft = b - 1
	oP = Fn17521(m, A+20, iP)
	a = m.M
	b = m.StepsLeft
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	oR = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+228)) = uint8(oR)
c:
	*(*int32)(unsafe.Add(a, uint32(R))) = 55434292
	ec = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if ec != 0 {
		goto aA
	}
B:
	m.StepsLeft = b - 1
	oV = Fn18109(m, R+472)
	a = m.M
	b = m.StepsLeft
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oX = Fn17598(m, R+452)
	a = m.M
	b = m.StepsLeft
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oZ = Fn17666(m, R+44)
	a = m.M
	b = m.StepsLeft
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	ed = b6
	ee = A
	cc = b7
	ef = b8
	iR = b9
	iS = ca
	goto am
ao:
	m.StepsLeft = b - 1
	jJ = Fn19982(m, ci, 0, g)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 8778801
	goto p
ar:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto p
as:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 8778847
	goto p
at:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 8760287
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	b6 = l0
	ak = g
	R = f
	r = ap
	A = n
	b7 = j
	b8 = p
	b9 = k
	ca = o
	cb = B
	goto q
aB:
	j5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	s = B + 8
	m.StepsLeft = b - 1
	j6 = Fn17852(m, g)
	a = m.M
	b = m.StepsLeft
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = j6
	m.StepsLeft = b - 1
	j8 = Fn17851(m, g)
	a = m.M
	b = m.StepsLeft
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	eq = 0
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = eq
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = j5
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j8
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = eq
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = eq
	ka = *(*int32)(unsafe.Add(a, uint32(g)))
	if eF < ka {
		bV = l0
		bW = g
		bX = f
		bY = E
		bZ = n
		b0 = j
		b1 = p
		b2 = k
		b3 = o
		b4 = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = k + 72
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = f
	kb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+20))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = kd
	m.StepsLeft = b - 1
	aq = Fn18139(m, E+20)
	a = m.M
	b = m.StepsLeft
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	kf = *(*int32)(unsafe.Add(a, uint32(g)))
	if kf <= 0 {
		goto aC
	}
aD:
	kh = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = kh
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	ki = base.B2i32(0 < ck)
	if 0 < ck {
		bV = l0
		bW = g
		bX = f
		bY = E
		bZ = n
		b0 = j
		b1 = p
		b2 = k
		b3 = o
		b4 = B
		goto d
	}
	kj = *(*int32)(unsafe.Add(a, uint32(f)+36))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj)+456)))
	if kk != 0 {
		goto aE
	}
	od = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = od
	h3 = l0
	h4 = g
	dY = f
	Q = E
	h5 = n
	h6 = j
	h7 = p
	h8 = k
	aN = aV
	h9 = o
	x = aq
	ia = o
	ib = B
aF:
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	bI = 0
	bJ = -1
	aO = *(*int32)(unsafe.Add(a, uint32(dZ)+52))
	if aO == bI {
		aS = bJ
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ic&12 != 0 {
		goto aG
	}
	bK = 3071
aH:
	og = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if og != 0 {
		goto aI
	}
	in = 1
aJ:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	bS = 0
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = x + 56 + bS
	ip = aO + ol<<1 + bS
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(ip))))
	if uint32(bK) < uint32(bT) {
		goto aL
	}
	iq = 0
aM:
	if 4095 < uint32(bT) {
		goto aN
	}
	ir = iq
aO:
	*(*uint16)(unsafe.Add(a, uint32(io))) = uint16(ir)
	is = 2
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(ip+is))))
	if uint32(bK) < uint32(bU) {
		goto aP
	}
	it = 0
aQ:
	if 4095 < uint32(bU) {
		goto aR
	}
	iu = it
aS:
	*(*uint16)(unsafe.Add(a, uint32(io+is))) = uint16(iu)
	iv = bS + 4
	if iv != 768 {
		bS = iv
		goto aK
	}
	iw = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ix = 0
	if in&base.B2i32(iw&2 == ix) == ix {
		goto aT
	}
aU:
	aS = iw | bK<<16
e:
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = aS
	iy = Q + 24
	m.StepsLeft = b - 1
	om = Fn17200(m, iy, ia)
	a = m.M
	b = m.StepsLeft
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	oo = Fn17226(m, iy)
	a = m.M
	b = m.StepsLeft
	op = m.ExcPending
	if op != 0 {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	iz = oq + 292
	or = 9
	*(*uint8)(unsafe.Add(a, uint32(Q)+292)) = uint8(or)
	os = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+1)))
	*(*uint8)(unsafe.Add(a, uint32(Q)+293)) = uint8(os)
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(iz)+2)))
	ou = (int32(uint32(iA)>>6)+iA)&63 | ot&192
	*(*uint8)(unsafe.Add(a, uint32(Q)+294)) = uint8(ou)
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+3)))
	iD = 4
	ow = ov + (iB<<3 | int32(uint32(iB)>>5)) + iC<<(uint(iD)%32) + int32(uint32(iC)>>(uint(iD)%32))
	*(*uint8)(unsafe.Add(a, uint32(Q)+295)) = uint8(ow)
	iE = h3
	iF = 0
	iG = h4
	iH = dY
	iI = Q
	iJ = h5
	iK = h6
	iL = h7
	iM = h8
	iN = h9
	iO = ib
aV:
	d1 = iE
	b5 = iF
	d2 = iG
	d3 = iH
	d4 = iI
	d5 = iJ
	d6 = iK
	d7 = iL
	d8 = iM
	d9 = iN
	ea = iO
	goto aw
au:
	j1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+20))
	m.StepsLeft = b - 1
	E = Fn17896(m, cj, j2)
	a = m.M
	b = m.StepsLeft
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if j4 != 0 {
		goto aB
	}
	goto av
d:
	iE = bV
	iF = bY
	iG = bW
	iH = bX
	iI = 0
	iJ = bZ
	iK = b0
	iL = b1
	iM = b2
	iN = b3
	iO = b4
	goto aV
aC:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = eG
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = eG
	m.StepsLeft = b - 1
	Fn19951(m, s, o, g)
	a = m.M
	b = m.StepsLeft
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto aD
aE:
	kl = m.G0
	S = kl - 496
	m.G0 = S
	if 0 < ck {
		Z = l0
		h = g
		i = f
		F = E
		aa = n
		ab = j
		ac = p
		ad = k
		bx = aV
		by = S
		ae = o
		bz = aq
		bA = o
		af = B
		goto r
	}
	G = S + 332
	al = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = al
	*(*int64)(unsafe.Add(a, uint32(G)+156)) = al
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = 0
	H = S + 168
	am = 0
	*(*int64)(unsafe.Add(a, uint32(H))) = am
	*(*int64)(unsafe.Add(a, uint32(H)+156)) = am
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = 0
	I = S + 4
	an = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = an
	*(*int64)(unsafe.Add(a, uint32(I)+156)) = an
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = 0
	km = *(*int32)(unsafe.Add(a, uint32(f)+456))
	if km <= 0 {
		Z = l0
		h = g
		i = f
		F = E
		aa = n
		ab = j
		ac = p
		ad = k
		bx = aV
		by = S
		ae = o
		bz = aq
		bA = o
		af = B
		goto r
	}
	kn = *(*int32)(unsafe.Add(a, uint32(f)+488))
	aW = l0
	ar = g
	T = f
	aX = E
	t = k + 104
	aY = n
	q = G
	u = H
	aZ = j
	a0 = p
	v = I
	a1 = k
	J = kn
	a2 = aV
	a3 = S
	a4 = o
	a5 = aq
	a6 = o
	a7 = B
	cl = ap
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = *(*int32)(unsafe.Add(a, uint32(T)+468))
	kp = *(*int32)(unsafe.Add(a, uint32(ko+cl<<2)))
	i1 = *(*int64)(unsafe.Add(a, uint32(J+kp<<3)))
	er = int64(uint64(i1) >> 32)
	a8 = base.I32_wrap_i64(er)
	eH = 0
	kq = base.B2i32(er == 0)
	if kq == eH {
		goto aX
	}
	K = eH
aY:
	eT = int32(uint32(base.I32_wrap_i64(i1))>>8) & 1048575
	if eT != 0 {
		goto aZ
	}
	dk = aW
	dl = ar
	bv = T
	dm = aX
	g9 = t
	dn = aY
	ha = q
	hb = u
	do = aZ
	dp = a0
	hc = v
	dq = a1
	hd = J
	dr = a2
	ds = a3
	dt = a4
	du = a5
	dv = a6
	dw = a7
a0:
	he = cl + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(bv)+456))
	if he < k8 {
		aW = dk
		ar = dl
		T = bv
		aX = dm
		t = g9
		aY = dn
		q = ha
		u = hb
		aZ = do
		a0 = dp
		v = hc
		a1 = dq
		J = hd
		a2 = dr
		a3 = ds
		a4 = dt
		a5 = du
		a6 = dv
		a7 = dw
		cl = he
		goto aW
	}
	Z = dk
	h = dl
	i = bv
	F = dm
	aa = dn
	ab = do
	ac = dp
	ad = dq
	bx = dr
	by = ds
	ae = dt
	bz = du
	bA = dv
	af = dw
r:
	m.G0 = by + 496
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+41)))
	if k9 == 0 {
		goto a1
	}
a2:
	md = m.G0
	aG = md - 16
	m.G0 = aG
	me = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < me {
		goto f
	}
	m.StepsLeft = b - 1
	hE = Fn17080(m, 468)
	a = m.M
	b = m.StepsLeft
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if hE == 0 {
		goto a3
	}
	mh = int32(*(*int8)(unsafe.Add(a, uint32(i)+41)))
	m.StepsLeft = b - 1
	N = Fn19982(m, hE, mh, h)
	a = m.M
	b = m.StepsLeft
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	mj = *(*int32)(unsafe.Add(a, uint32(h)))
	if mj <= 0 {
		goto a4
	}
a5:
	mB = *(*int32)(unsafe.Add(a, uint32(N)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	m.StepsLeft = b - 1
	m.T0[mC].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
f:
	m.G0 = aG + 16
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+41)))
	if mE == 0 {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	n2 = Fn17899(m, F, h)
	a = m.M
	b = m.StepsLeft
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < n4 {
		bV = Z
		bW = h
		bX = i
		bY = F
		bZ = aa
		b0 = ab
		b1 = ac
		b2 = ad
		b3 = ae
		b4 = af
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(i)+36))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if n5 != 0 {
		goto a8
	}
a9:
	n7 = *(*int32)(unsafe.Add(a, uint32(F)+296))
	n8 = *(*int32)(unsafe.Add(a, uint32(dX)))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+20))
	m.StepsLeft = b - 1
	m.T0[n9].(func(*base.Module, int32, int32, int32))(m, dX, n7, h)
	a = m.M
	b = m.StepsLeft
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(F)+300)) = ob
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = h2
	oc = *(*int32)(unsafe.Add(a, uint32(h)))
	if h2 < oc {
		bV = Z
		bW = h
		bX = i
		bY = F
		bZ = aa
		b0 = ab
		b1 = ac
		b2 = ad
		b3 = ae
		b4 = af
		goto d
	}
	h3 = Z
	h4 = h
	dY = i
	Q = F
	h5 = aa
	h6 = ab
	h7 = ac
	h8 = ad
	aN = bx
	h9 = ae
	x = bz
	ia = bA
	ib = af
	goto aF
ba:
	*(*int32)(unsafe.Add(a, uint32(T)+196)) = bw
	*(*int32)(unsafe.Add(a, uint32(ar))) = 15
	Z = aW
	h = ar
	i = T
	F = aX
	aa = aY
	ab = aZ
	ac = a0
	ad = a1
	bx = a2
	by = a3
	ae = a4
	bz = a5
	bA = a6
	af = a7
	goto r
aX:
	kr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eI = 1
	eJ = kr - eI
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	cm = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if eJ <= cm+eI {
		bd = cm
		goto s
	}
	eK = 4
	U = cm
	as = eJ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = 2
	ba = base.I32_div_s(U+as, eL)
	cn = ba << (uint(eL) % 32)
	eM = *(*int32)(unsafe.Add(a, uint32(a9+cn)))
	if eM&128 == 0 {
		bb = ba
		at = eM
		goto C
	}
	eN = ba + 1
	if eN == as {
		goto D
	}
	co = cn + (a9 + eK)
	cp = eN
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = *(*int32)(unsafe.Add(a, uint32(co)))
	if eO&128 != 0 {
		goto bd
	}
	bb = cp
	at = eO
C:
	ks = base.B2i32(uint32(a8) < uint32(at&-256))
	if uint32(a8) < uint32(at&-256) {
		goto be
	}
	bc = bb
bf:
	if uint32(a8) < uint32(at&-256) {
		goto bg
	}
	cs = as
bh:
	if bc+1 < cs {
		U = bc
		as = cs
		goto bb
	}
	bd = bc
s:
	K = bd
	goto aY
D:
	eQ = ba - 1
	if eQ == U {
		bd = U
		goto s
	}
	cq = cn + (a9 - eK)
	cr = eQ
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if eR&128 == 0 {
		bb = cr
		at = eR
		goto C
	}
	eS = cr - 1
	if eS != U {
		cq = cq - 4
		cr = eS
		goto bi
	}
	bd = U
	goto s
bd:
	eP = cp + 1
	if eP != as {
		co = co + 4
		cp = eP
		goto bc
	}
	goto D
be:
	bc = U
	goto bf
bg:
	cs = bb
	goto bh
g:
	goto ba
aZ:
	eU = 0
	if er == 0 {
		goto bj
	}
	ct = 1280
bk:
	cu = 0
	cv = eU
	eV = eT
	X = ct
	cw = cu
	y = ct
	Y = cu
	z = a8
	V = cu
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = 3
	eX = J + eV<<(uint(eW)%32)
	ao = *(*int64)(unsafe.Add(a, uint32(eX)))
	eY = base.I32_wrap_i64(ao)
	L = int32(uint32(eY)>>8) & 1048575
	switch eY&eW - 1 {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto bo
	default:
	}
	if V != 0 {
		goto E
	}
	if L != 0 {
		goto bp
	}
	f0 = 1
bq:
	kT = *(*int32)(unsafe.Add(a, uint32(T)+20))
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+44))
	bk = int32(*(*int8)(unsafe.Add(a, uint32(kU+int32(uint32(z)>>24)))))
	kV = *(*int32)(unsafe.Add(a, uint32(t)))
	f1 = kV + K<<2
	cX = *(*int32)(unsafe.Add(a, uint32(f1+4)))
	if cX&128 != 0 {
		goto br
	}
	bl = cX & 127
	if bl == 0 {
		c0 = cX
		goto F
	}
	if z&65535 == 0 {
		goto bs
	}
	gc = 255
	gd = int32(uint32(z)>>16) & gc
	ge = int32(uint32(z)>>8)&gc + bl - 2
	cZ = base.I32_div_s(ge, int32(254))
	if bk != 0 {
		goto bt
	}
	gi = cZ + gd - 2
	gj = 254
	gk = base.I32_div_s(gi, gj)
	gl = gk
	gm = (gi-gk*gj)<<16 + 131072
bu:
	c0 = z&-16777216 + gl<<24 | (gm | ((ge-cZ*254)<<8 + 512))
F:
	gn = c0
bv:
	gp = 255
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = gp
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = 1095216660735
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 8589934594
	if bk != 0 {
		goto bw
	}
	gq = gp
bx:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = gq
	if bk != 0 {
		goto by
	}
	gr = 2
bz:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = gr
	m.StepsLeft = b - 1
	kW = Fn20004(m, q, z, gn, f0)
	a = m.M
	b = m.StepsLeft
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if kW != 0 {
		goto E
	}
	bw = 8621596
	goto g
bj:
	ct = eU
	goto bk
bA:
	dk = aW
	dl = ar
	bv = T
	dm = aX
	g9 = t
	dn = aY
	ha = q
	hb = u
	do = aZ
	dp = a0
	hc = v
	dq = a1
	hd = J
	dr = a2
	ds = a3
	dt = a4
	du = a5
	dv = a6
	dw = a7
	goto a0
h:
	if base.B2i32(ao&8 == 0) == 0 {
		goto bB
	}
bC:
	if L != 0 {
		cv = aB
		eV = L
		X = aC
		cw = bs
		y = aD
		Y = bt
		z = aE
		V = bu
		goto bl
	}
	goto bA
G:
	aB = g8
	aC = g5
	bs = 0
	aD = g6
	bt = g7
	aE = z
	bu = V
	goto h
H:
	if dj != 0 {
		goto bD
	}
	g4 = 0
bE:
	g5 = g4
	g6 = dj
	g7 = g3
	g8 = 0
	goto G
I:
	da = *(*int32)(unsafe.Add(a, uint32(u)+156))
	k3 = *(*int32)(unsafe.Add(a, uint32(u)+160))
	if da < k3 {
		goto bF
	}
	g1 = -1
bG:
	g2 = g1
bH:
	g3 = 1
	dj = g2
	goto H
bm:
	if base.B2i32(ao&8 == 0) == 0 {
		goto bI
	}
	g3 = 0
	dj = base.I32_wrap_i64(int64(uint64(ao) >> 48))
	goto H
bn:
	if base.B2i32(ao&8 == 0) == 0 {
		goto bJ
	}
	g5 = base.I32_wrap_i64(int64(uint64(ao) >> 48))
	g6 = y
	g7 = Y
	g8 = 0
	goto G
bo:
	if cv != 3 {
		aB = cv + 1
		aC = X
		bs = cw
		aD = y
		bt = Y
		aE = z
		bu = V
		goto h
	}
	bw = 8621561
	goto g
bJ:
	if cw&255 != 0 {
		goto bK
	}
	if L != 0 {
		goto bL
	}
	e4 = 1
bM:
	if X == 0 {
		goto bN
	}
	if Y|V == 0 {
		goto bO
	}
	fk = 256
	if X == fk {
		cE = fk
		cF = 1280
		goto J
	}
	kz = *(*int32)(unsafe.Add(a, uint32(t)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+16))
	fl = kA << 8 & 65280
bP:
	cE = X
	cF = fl
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = 3
	i3 = 0
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = i3
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = i3
	*(*int64)(unsafe.Add(a, uint32(v)+36)) = 270582939711
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 8589934594
	m.StepsLeft = b - 1
	kB = Fn20004(m, v, cE, cF, e4)
	a = m.M
	b = m.StepsLeft
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if kB == 0 {
		bw = 8621628
		goto g
	}
bK:
	cG = *(*int32)(unsafe.Add(a, uint32(v)+156))
	kD = *(*int32)(unsafe.Add(a, uint32(v)+160))
	if cG < kD {
		goto bQ
	}
	fC = -1
bR:
	fD = fC
bS:
	aB = 0
	aC = fD
	bs = 1
	aD = y
	bt = Y
	aE = z
	bu = V
	goto h
bL:
	eZ = L
	au = 0
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = 3
	i2 = *(*int64)(unsafe.Add(a, uint32(J+eZ<<(uint(e0)%32))))
	e1 = base.I32_wrap_i64(i2)
	e2 = e1 & e0
	if uint32(e2) < 2 {
		cy = au
		goto K
	}
	if e2 == 2 {
		goto bU
	}
	cx = au
bV:
	e3 = int32(uint32(e1)>>8) & 1048575
	if e3 != 0 {
		eZ = e3
		au = cx
		goto bT
	}
	cy = cx
K:
	e4 = cy + 1
	goto bM
bU:
	if i2&8 == 0 {
		cy = au
		goto K
	}
	cx = au + 1
	goto bV
bN:
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	kt = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	ku = *(*int32)(unsafe.Add(a, uint32(cz)))
	kv = *(*int32)(unsafe.Add(a, uint32(cz+ku<<2)))
	cE = kt<<8&65280 - 256
	cF = kv & 16191
	goto J
bO:
	if K == 0 {
		goto bW
	}
	e8 = 83887360
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cA+K<<2+4)))
	fa = e9 & -129
	if uint32(e8) <= uint32(fa) {
		goto bX
	}
	fb = fa
bY:
	if e9&128 != 0 {
		goto bZ
	}
	fc = 83887360
b0:
	ky = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	fd = K
	fe = cA
	ff = ky << 8 & 65280
	cB = fc
b1:
	fg = y<<16 | X
	if uint32(cB) <= uint32(fg) {
		goto b2
	}
	fi = cB
b3:
	fj = fi & 65535
b4:
	fl = fj
	goto bP
bW:
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if y == 0 {
		goto b5
	}
	kw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	e5 = kw << 8 & 65280
	e6 = av + 4
b6:
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	kx = *(*int32)(unsafe.Add(a, uint32(av+e7<<2)))
	fd = e7
	fe = av
	ff = e5
	cB = kx & -129
	goto b1
b5:
	e5 = 16384
	e6 = av
	goto b6
bX:
	fb = e8
	goto bY
bZ:
	fc = fb
	goto b0
b2:
	cC = fd<<2 + fe + 4
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if base.B2i32(cD&128 == 0)|base.B2i32(uint32(y) < uint32(int32(uint32(cD)>>16))) != 0 {
		fj = ff
		goto b4
	}
	fh = cD & -129
	if uint32(fh) <= uint32(fg) {
		cC = cC + 4
		goto b7
	}
	fi = fh
	goto b3
bQ:
	fm = v + cG<<4
	fn = fm + 56
	kE = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = kE - 1
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	cH = fm + 44
	aw = *(*int32)(unsafe.Add(a, uint32(cH)))
	if fo == 0 {
		goto b8
	}
	be = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	cI = be << 3
	cJ = 32 - cI
	fp = int32(uint32(aw)>>(uint(cJ)%32)) & 255
	fq = v + be<<2
	kF = *(*int32)(unsafe.Add(a, uint32(fq+24)))
	if uint32(fp) < uint32(kF) {
		goto b9
	}
	bf = fq + 20
	fr = aw
	bg = cJ
	cK = be
	cL = cI
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = 4
	kG = *(*int32)(unsafe.Add(a, uint32(bf)))
	ft = cL - 8
	fu = cK - 1
	if cK < fs {
		goto cb
	}
	fv = 0
cc:
	kH = *(*int32)(unsafe.Add(a, uint32(bf-16)))
	cM = int32(int64(int32(int64(int32(-256)<<(uint(bg)%32))|int64(fv))&fr) | int64(kH<<(uint(bg)%32)))
	cN = bg + 8
	fw = int32(uint32(cM)>>(uint(cN)%32)) & 255
	if uint32(kG) <= uint32(fw) {
		bf = bf - fs
		fr = cM
		bg = cN
		cK = fu
		cL = ft
		goto ca
	}
	fx = cM
	cO = cN
	fy = fu
	fz = ft
	fA = fw
cd:
	if fy < 4 {
		goto ce
	}
	fB = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(cH))) = int32(int64(int32(int64(int32(-256)<<(uint(cO)%32))|int64(fB))&fx) | int64((fA+1)<<(uint(cO)%32)))
	fC = aw
	goto bR
b8:
	*(*int32)(unsafe.Add(a, uint32(v)+156)) = cG + 1
	fD = aw
	goto bS
b9:
	fx = aw
	cO = cJ
	fy = be
	fz = cI
	fA = fp
	goto cd
cb:
	fv = int32(base.Ui32(int32(-1)) >> (uint(cL) % 32))
	goto cc
ce:
	fB = int32(base.Ui32(int32(-1)) >> (uint(fz) % 32))
	goto cf
bI:
	if Y != 0 {
		goto I
	}
	if L != 0 {
		goto cg
	}
	fI = 1
ch:
	if y == 0 {
		goto ci
	}
	if V == 0 {
		goto cj
	}
	fU = 256
	if y == fU {
		cU = 1280
		cV = fU
		goto L
	}
	kN = *(*int32)(unsafe.Add(a, uint32(t)))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN)+18)))
	bh = y
	bi = kO << 8
M:
	if bh != 1280 {
		cU = bi
		cV = bh
		goto L
	}
	kP = *(*int32)(unsafe.Add(a, uint32(t)))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(kP)+19)))
	cU = bi
	cV = kQ << 8
L:
	*(*int32)(unsafe.Add(a, uint32(u))) = 3
	i5 = 0
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = i5
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = i5
	*(*int64)(unsafe.Add(a, uint32(u)+36)) = 1095216660735
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 8589934594
	m.StepsLeft = b - 1
	kR = Fn20004(m, u, cV, cU, fI)
	a = m.M
	b = m.StepsLeft
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if kR != 0 {
		goto I
	}
	bw = 8621661
	goto g
cg:
	fE = L
	ax = 0
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = 3
	i4 = *(*int64)(unsafe.Add(a, uint32(J+fE<<(uint(fF)%32))))
	fG = base.I32_wrap_i64(i4)
	switch fG & fF {
	case 0:
		cQ = ax
		goto N
	case 1:
		goto cl
	default:
		cP = ax
	}
cm:
	fH = int32(uint32(fG)>>8) & 1048575
	if fH != 0 {
		fE = fH
		ax = cP
		goto ck
	}
	cQ = cP
N:
	fI = cQ + 1
	goto ch
cl:
	if i4&8 == 0 {
		cQ = ax
		goto N
	}
	cP = ax + 1
	goto cm
ci:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+18)))
	kJ = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(cR+kJ<<2)+2)))
	bh = kI<<8 - 256
	bi = kK
	goto M
cj:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if K == 0 {
		goto cn
	}
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+18)))
	fK = 83887360
	cS = *(*int32)(unsafe.Add(a, uint32(ay+K<<2+4)))
	if uint32(fK) <= uint32(cS) {
		goto co
	}
	fL = cS
cp:
	if cS&128 != 0 {
		goto cq
	}
	fM = 83887360
cr:
	fN = kM << 8
	fO = K
	fP = fM
cs:
	fQ = fP
	cT = fO<<2 + ay + 4
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = int32(uint32(fQ) >> 16)
	if uint32(y) < uint32(fR) {
		fT = fR
		goto cu
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fS&128 != 0 {
		fQ = fS
		cT = cT + 4
		goto ct
	}
	fT = fN
cu:
	bh = y
	bi = fT
	goto M
cn:
	fJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(ay+fJ<<2)))
	fN = 65536
	fO = fJ
	fP = kL
	goto cs
co:
	fL = fK
	goto cp
cq:
	fM = fL
	goto cr
E:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+156))
	kY = *(*int32)(unsafe.Add(a, uint32(q)+160))
	if c1 < kY {
		goto cv
	}
	gI = -1
cw:
	gJ = gI
cx:
	gK = 0
	aB = 0
	aC = 1280
	bs = gK
	aD = 1280
	bt = gK
	aE = gJ
	bu = 1
	goto h
bp:
	fV = L
	bj = 0
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = 3
	i6 = *(*int64)(unsafe.Add(a, uint32(J+fV<<(uint(fW)%32))))
	fX = base.I32_wrap_i64(i6)
	if fX&fW == 0 {
		goto cz
	}
	cW = bj
cA:
	fY = int32(uint32(fX)>>8) & 1048575
	if fY != 0 {
		fV = fY
		bj = cW
		goto cy
	}
	fZ = cW
cB:
	f0 = fZ + 1
	goto bq
cz:
	if i6&8 == 0 {
		fZ = bj
		goto cB
	}
	cW = bj + 1
	goto cA
br:
	cY = f1 + 8
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if f2&128 != 0 {
		cY = cY + 4
		goto cC
	}
	c0 = f2
	goto F
bs:
	f3 = int32(uint32(z)>>16) & 255
	if bk != 0 {
		goto cD
	}
	f7 = f3 + bl - 2
	f8 = 254
	f9 = base.I32_div_s(f7, f8)
	ga = f9
	gb = (f7-f9*f8)<<16 + 131072
cE:
	gn = gb | (z&-16777216 + ga<<24)
	goto bv
cD:
	f4 = f3 + bl - 4
	f5 = 251
	f6 = base.I32_div_s(f4, f5)
	ga = f6
	gb = (f4-f6*f5)<<16 + 262144
	goto cE
bt:
	gf = cZ + gd - 4
	gg = 251
	gh = base.I32_div_s(gf, gg)
	gl = gh
	gm = (gf-gh*gg)<<16 + 262144
	goto bu
bw:
	gq = 254
	goto bx
by:
	gr = 4
	goto bz
cv:
	gs = q + c1<<4
	gt = gs + 56
	kZ = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = kZ - 1
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu
	c2 = gs + 44
	az = *(*int32)(unsafe.Add(a, uint32(c2)))
	if gu == 0 {
		goto cF
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	c3 = bm << 3
	c4 = 32 - c3
	gv = int32(uint32(az)>>(uint(c4)%32)) & 255
	gw = q + bm<<2
	k0 = *(*int32)(unsafe.Add(a, uint32(gw+24)))
	if uint32(gv) < uint32(k0) {
		goto cG
	}
	bn = gw + 20
	gx = az
	bo = c4
	c5 = bm
	c6 = c3
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = 4
	k1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	gz = c6 - 8
	gA = c5 - 1
	if c5 < gy {
		goto cI
	}
	gB = 0
cJ:
	k2 = *(*int32)(unsafe.Add(a, uint32(bn-16)))
	c7 = int32(int64(int32(int64(int32(-256)<<(uint(bo)%32))|int64(gB))&gx) | int64(k2<<(uint(bo)%32)))
	c8 = bo + 8
	gC = int32(uint32(c7)>>(uint(c8)%32)) & 255
	if uint32(k1) <= uint32(gC) {
		bn = bn - gy
		gx = c7
		bo = c8
		c5 = gA
		c6 = gz
		goto cH
	}
	gD = c7
	c9 = c8
	gE = gA
	gF = gz
	gG = gC
cK:
	if gE < 4 {
		goto cL
	}
	gH = 0
cM:
	*(*int32)(unsafe.Add(a, uint32(c2))) = int32(int64(int32(int64(int32(-256)<<(uint(c9)%32))|int64(gH))&gD) | int64((gG+1)<<(uint(c9)%32)))
	gI = az
	goto cw
cF:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = c1 + 1
	gJ = az
	goto cx
cG:
	gD = az
	c9 = c4
	gE = bm
	gF = c3
	gG = gv
	goto cK
cI:
	gB = int32(base.Ui32(int32(-1)) >> (uint(c6) % 32))
	goto cJ
cL:
	gH = int32(base.Ui32(int32(-1)) >> (uint(gF) % 32))
	goto cM
bF:
	gL = u + da<<4
	gM = gL + 56
	k4 = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = k4 - 1
	*(*int32)(unsafe.Add(a, uint32(gM))) = gN
	db = gL + 44
	aA = *(*int32)(unsafe.Add(a, uint32(db)))
	if gN == 0 {
		goto cN
	}
	bp = *(*int32)(unsafe.Add(a, uint32(db)+8))
	dc = bp << 3
	dd = 32 - dc
	gO = int32(uint32(aA)>>(uint(dd)%32)) & 255
	gP = u + bp<<2
	k5 = *(*int32)(unsafe.Add(a, uint32(gP+24)))
	if uint32(gO) < uint32(k5) {
		goto cO
	}
	bq = gP + 20
	gQ = aA
	br = dd
	de = bp
	df = dc
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = 4
	k6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	gS = df - 8
	gT = de - 1
	if de < gR {
		goto cQ
	}
	gU = 0
cR:
	k7 = *(*int32)(unsafe.Add(a, uint32(bq-16)))
	dg = int32(int64(int32(int64(int32(-256)<<(uint(br)%32))|int64(gU))&gQ) | int64(k7<<(uint(br)%32)))
	dh = br + 8
	gV = int32(uint32(dg)>>(uint(dh)%32)) & 255
	if uint32(k6) <= uint32(gV) {
		bq = bq - gR
		gQ = dg
		br = dh
		de = gT
		df = gS
		goto cP
	}
	gW = dg
	di = dh
	gX = gT
	gY = gS
	gZ = gV
cS:
	if gX < 4 {
		goto cT
	}
	g0 = 0
cU:
	*(*int32)(unsafe.Add(a, uint32(db))) = int32(int64(int32(int64(int32(-256)<<(uint(di)%32))|int64(g0))&gW) | int64((gZ+1)<<(uint(di)%32)))
	g1 = aA
	goto bG
cN:
	*(*int32)(unsafe.Add(a, uint32(u)+156)) = da + 1
	g2 = aA
	goto bH
cO:
	gW = aA
	di = dd
	gX = bp
	gY = dc
	gZ = gO
	goto cS
cQ:
	gU = int32(base.Ui32(int32(-1)) >> (uint(df) % 32))
	goto cR
cT:
	g0 = int32(base.Ui32(int32(-1)) >> (uint(gY) % 32))
	goto cU
bD:
	g4 = 1280
	goto bE
bB:
	*(*int64)(unsafe.Add(a, uint32(eX))) = base.I64_extend_i32_u(aC|aB<<6) | (base.I64_extend_i32_u(aD<<16) | base.I64_extend_i32_u(aE)<<32)
	goto bC
a1:
	la = m.G0
	l = la - 592
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = 55434320
	C = l + 336
	lb = 8
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(lb)
	*(*int32)(unsafe.Add(a, uint32(C))) = 23198628
	dx = *(*int32)(unsafe.Add(a, uint32(l+180)))
	if dx == 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	bB = Fn17121(m, dx)
	a = m.M
	b = m.StepsLeft
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	if bB <= 1023 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bB
	hg = hf | -32
cX:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dx
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(hg)
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bB + 1
cY:
	m.StepsLeft = b - 1
	aF = Fn18412(m, l+184, C, h)
	a = m.M
	b = m.StepsLeft
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	le = Fn17194(m, C)
	a = m.M
	b = m.StepsLeft
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l)+180))
	*(*int32)(unsafe.Add(a, uint32(l))) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(h)))
	if lh <= 0 {
		goto cZ
	}
c0:
	m.StepsLeft = b - 1
	mb = Fn17666(m, aF)
	a = m.M
	b = m.StepsLeft
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	m.G0 = l + 592
	goto a2
cV:
	lc = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(lc)
	goto cY
cW:
	hg = hf&31 | bB<<5
	goto cX
cZ:
	m.StepsLeft = b - 1
	li = Fn17707(m, aF, 44032, 55203)
	a = m.M
	b = m.StepsLeft
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	hh = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+120)) = uint16(hh)
	hi = 23198628
	*(*int32)(unsafe.Add(a, uint32(l)+116)) = hi
	*(*uint16)(unsafe.Add(a, uint32(l)+56)) = uint16(hh)
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = hi
	d = l + 4
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hj
	*(*int32)(unsafe.Add(a, uint32(d))) = 55172720
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aF
	if aF == hj {
		goto c1
	}
	m.StepsLeft = b - 1
	lk = Fn17675(m, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = lk - 1
	ll = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hk = *(*int32)(unsafe.Add(a, uint32(ll)+44))
	if hk != 0 {
		goto c2
	}
	hl = 0
c3:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hl
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = hm
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -4294967296
	ln = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ln < hm {
		goto O
	}
	lo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hn = 0
	m.StepsLeft = b - 1
	lp = Fn17677(m, lo, hn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	lr = Fn17676(m, lq, hn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lr
O:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ho
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ho
	bC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ls = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bC <= ls {
		goto c4
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	lt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if hp < lt {
		goto c5
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ly = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ly <= dA {
		hr = 0
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dA + 1
	lz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+44))
	m.StepsLeft = b - 1
	lB = Fn17344(m, lA, dA)
	a = m.M
	b = m.StepsLeft
	dB = lB
P:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dB
	hr = 1
c6:
	if hr != 0 {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	l5 = Fn18060(m, d)
	a = m.M
	b = m.StepsLeft
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l7 = Fn17194(m, l+52)
	a = m.M
	b = m.StepsLeft
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	l9 = Fn17194(m, l+116)
	a = m.M
	b = m.StepsLeft
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	i7 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = i7
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = i7
	goto O
c2:
	lm = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	hl = lm
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bC + 1
	dB = 0
	goto P
c5:
	hq = 1
	dy = hp + hq
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dy
	lu = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	lv = Fn17677(m, lu, dy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	lx = Fn17676(m, lw, dy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lx
	dz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dz + hq
	dB = 0
	goto P
c7:
	dC = i + 200
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ht = l + 52
	lD = *(*int32)(unsafe.Add(a, uint32(hs)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+28))
	m.StepsLeft = b - 1
	lF = m.T0[lE].(func(*base.Module, int32, int32, int32) int32)(m, hs, lC, ht)
	a = m.M
	b = m.StepsLeft
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	hu = Fn19999(m, lH, ht, dC, 0)
	a = m.M
	b = m.StepsLeft
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+448)) = hu
	if 31 < hu {
		goto i
	}
	m.StepsLeft = b - 1
	hv = Fn18063(m, d)
	a = m.M
	b = m.StepsLeft
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < lK {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(i)+448))
	lL = *(*int32)(unsafe.Add(a, uint32(i)+36))
	hw = l + 336
	m.StepsLeft = b - 1
	lM = Fn20001(m, lL, l+116, hv, hw)
	a = m.M
	b = m.StepsLeft
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	if bD != lM {
		goto Q
	}
	if bD <= 0 {
		goto i
	}
	dD = dC
	hx = bD
	dE = hw
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pf = *(*int64)(unsafe.Add(a, uint32(dD)))
	pg = *(*int64)(unsafe.Add(a, uint32(dE)))
	if pf != pg {
		goto Q
	}
	hy = 8
	hz = hx - 1
	if hz != 0 {
		dD = dD + hy
		hx = hz
		dE = dE + hy
		goto da
	}
i:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	lU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bE <= lU {
		goto db
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	lV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if hB < lV {
		goto dc
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	l1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if l1 <= dH {
		hD = 0
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dH + 1
	l2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	m.StepsLeft = b - 1
	l4 = Fn17344(m, l3, dH)
	a = m.M
	b = m.StepsLeft
	dI = l4
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dI
	hD = 1
dd:
	if hD != 0 {
		goto c9
	}
	goto c8
Q:
	hA = *(*int32)(unsafe.Add(a, uint32(i)+36))
	lO = *(*int32)(unsafe.Add(a, uint32(hA)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+16))
	m.StepsLeft = b - 1
	lQ = m.T0[lP].(func(*base.Module, int32, int32, int32, int32) int32)(m, hA, dC, bD, h)
	a = m.M
	b = m.StepsLeft
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	Fn19988(m, lS, l+116, hv, lQ, h)
	a = m.M
	b = m.StepsLeft
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	goto i
db:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bE + 1
	dI = 0
	goto R
dc:
	hC = 1
	dF = hB + hC
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dF
	lW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	lX = Fn17677(m, lW, dF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	lZ = Fn17676(m, lY, dF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = lZ
	dG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dG + hC
	dI = 0
	goto R
a3:
	mg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < mg {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 7
	goto f
a4:
	mk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.StepsLeft = b - 1
	Fn19985(m, N, mk, h)
	a = m.M
	b = m.StepsLeft
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 55434396
	mm = *(*int32)(unsafe.Add(a, uint32(i)+488))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = mm
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	mn = m.G0
	O = mn - 272
	m.G0 = O
	mo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < mo {
		goto S
	}
	hF = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if hF != 0 {
		goto de
	}
df:
	*(*int32)(unsafe.Add(a, uint32(h))) = 27
S:
	m.G0 = O + 272
	mx = *(*int32)(unsafe.Add(a, uint32(h)))
	if mx <= 0 {
		goto dg
	}
	goto a5
dh:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aG + 8
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	mq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(O)+264)) = mq
	*(*int32)(unsafe.Add(a, uint32(O))) = dJ
	mr = *(*int32)(unsafe.Add(a, uint32(dJ)+16))
	m.StepsLeft = b - 1
	Fn17843(m, mr, 0, 12402, O)
	a = m.M
	b = m.StepsLeft
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(O)+264))
	*(*int32)(unsafe.Add(a, uint32(h))) = mt
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+456)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+456)))
	mw = mu | mv
	*(*uint8)(unsafe.Add(a, uint32(N)+456)) = uint8(mw)
	goto S
de:
	mp = *(*int32)(unsafe.Add(a, uint32(hF)+52))
	if base.B2i32(mp == 0) == 0 {
		goto dh
	}
	goto df
dg:
	dK = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if dK != 0 {
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = N
	goto f
di:
	my = *(*int32)(unsafe.Add(a, uint32(dK)))
	mz = *(*int32)(unsafe.Add(a, uint32(my)+4))
	m.StepsLeft = b - 1
	m.T0[mz].(func(*base.Module, int32))(m, dK)
	a = m.M
	b = m.StepsLeft
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	goto dj
a6:
	P = i + 44
	m.StepsLeft = b - 1
	mF = Fn17656(m, P, 0, 127)
	a = m.M
	b = m.StepsLeft
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mH = Fn17656(m, P, 192, 255)
	a = m.M
	b = m.StepsLeft
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	mJ = Fn17707(m, P, 44032, 55203)
	a = m.M
	b = m.StepsLeft
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)+36))
	mL = m.G0
	c = mL - 48
	m.G0 = c
	mM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < mM {
		goto T
	}
	mN = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if mN != 1 {
		dL = 0
		goto U
	}
	hG = *(*int32)(unsafe.Add(a, uint32(P)+44))
	if hG == 0 {
		dL = 1
		goto U
	}
	mO = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	dL = base.B2i32(mO == 0)
U:
	if dL != 0 {
		goto T
	}
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hH
	*(*int32)(unsafe.Add(a, uint32(c))) = 55172720
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	if P == hH {
		goto dk
	}
	m.StepsLeft = b - 1
	mP = Fn17675(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mP - 1
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hI = *(*int32)(unsafe.Add(a, uint32(mQ)+44))
	if hI != 0 {
		goto dl
	}
	hJ = 0
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = hJ
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hK
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = -4294967296
	mS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if mS < hK {
		goto V
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hL = 0
	m.StepsLeft = b - 1
	mU = Fn17677(m, mT, hL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	mW = Fn17676(m, mV, hL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = mW
V:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hM
	bF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	mX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bF <= mX {
		goto dn
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	mY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if hN < mY {
		goto do
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if m3 <= dO {
		hP = 0
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dO + 1
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+44))
	m.StepsLeft = b - 1
	m6 = Fn17344(m, m5, dO)
	a = m.M
	b = m.StepsLeft
	dP = m6
W:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dP
	hP = 1
dp:
	if hP == 0 {
		goto X
	}
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e < 0 {
		goto X
	}
	w = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if m7 != 0 {
		goto dr
	}
	hR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if hR != 0 {
		goto ds
	}
	if 1114112 <= uint32(e) {
		goto dt
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)+52))
	nq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[38])))
	if nq <= e {
		goto du
	}
	nu = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	if e&2096128 == 55296 {
		goto dv
	}
	nv = *(*int32)(unsafe.Add(a, uint32(ag+int32(uint32(e)>>9)&8388604)))
	hU = nv + int32(uint32(e)>>5)&63
dw:
	dQ = 2
	nw = *(*int32)(unsafe.Add(a, uint32(ag+hU<<(uint(dQ)%32)+2176)))
	nx = *(*int32)(unsafe.Add(a, uint32(nu+nw<<(uint(dQ)%32)+e&31<<(uint(dQ)%32))))
	aL = nx
j:
	if aL == 192 {
		goto dx
	}
dy:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bH <= nP {
		goto dz
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if hZ < nQ {
		goto dA
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	nV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if nV <= dV {
		h1 = 0
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = dV + 1
	nW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+44))
	m.StepsLeft = b - 1
	nY = Fn17344(m, nX, dV)
	a = m.M
	b = m.StepsLeft
	dW = nY
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dW
	h1 = 1
dB:
	if h1 != 0 {
		goto dq
	}
X:
	nZ = 1
	*(*uint8)(unsafe.Add(a, uint32(aH)+456)) = uint8(nZ)
	m.StepsLeft = b - 1
	n0 = Fn18060(m, c)
	a = m.M
	b = m.StepsLeft
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
T:
	m.G0 = c + 48
	goto a7
dk:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	i8 = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = i8
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = i8
	goto V
dl:
	mR = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	hJ = mR
	goto dm
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bF + 1
	dP = 0
	goto W
do:
	hO = 1
	dM = hN + hO
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dM
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m0 = Fn17677(m, mZ, dM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	m2 = Fn17676(m, m1, dM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = m2
	dN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dN
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dN
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dN + hO
	dP = 0
	goto W
dr:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(e) <= 55295 {
		goto dC
	}
	if uint32(e) <= 65535 {
		goto dD
	}
	if 1114112 <= uint32(e) {
		goto dE
	}
	nb = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if nb <= e {
		goto dF
	}
	nd = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(e)>>10)&4194302)+uint32(_consts[40]))))
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(e)>>4)&126+nd<<1))))
	aJ = e&31 + ne<<2
k:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(aI+aJ<<1))))
	aL = nf
	goto j
dC:
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(e)>>4)&268435454))))
	aJ = e&31 + m8<<2
	goto k
dD:
	if uint32(e) < 56320 {
		goto dG
	}
	hQ = 0
dH:
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(aI+hQ+int32(uint32(e)>>4)&268435454))))
	aJ = e&31 + m9<<2
	goto k
dG:
	hQ = 640
	goto dH
dE:
	na = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aJ = na + 128
	goto k
dF:
	nc = *(*int32)(unsafe.Add(a, uint32(w)+36))
	aJ = nc
	goto k
ds:
	if uint32(e) <= 55295 {
		goto dI
	}
	if uint32(e) <= 65535 {
		goto dJ
	}
	if 1114111 < uint32(e) {
		aK = 128
		goto l
	}
	nk = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if nk <= e {
		goto dK
	}
	hT = *(*int32)(unsafe.Add(a, uint32(w)))
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(hT+int32(uint32(e)>>10)&4194302)+uint32(_consts[40]))))
	nn = int32(*(*uint16)(unsafe.Add(a, uint32(hT+int32(uint32(e)>>4)&126+nm<<1))))
	aK = e&31 + nn<<2
l:
	no = *(*int32)(unsafe.Add(a, uint32(hR+aK<<2)))
	aL = no
	goto j
dI:
	ng = *(*int32)(unsafe.Add(a, uint32(w)))
	nh = int32(*(*uint16)(unsafe.Add(a, uint32(ng+int32(uint32(e)>>4)&268435454))))
	aK = e&31 + nh<<2
	goto l
dJ:
	ni = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(e) < 56320 {
		goto dL
	}
	hS = 0
dM:
	nj = int32(*(*uint16)(unsafe.Add(a, uint32(ni+hS+int32(uint32(e)>>4)&268435454))))
	aK = e&31 + nj<<2
	goto l
dL:
	hS = 640
	goto dM
dK:
	nl = *(*int32)(unsafe.Add(a, uint32(w)+36))
	aK = nl
	goto l
dt:
	np = *(*int32)(unsafe.Add(a, uint32(w)+28))
	aL = np
	goto j
du:
	nr = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[39])))
	ns = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[41])))
	nt = *(*int32)(unsafe.Add(a, uint32(nr+ns<<2-16)))
	aL = nt
	goto j
dv:
	hU = int32(uint32(e)>>5) + 320
	goto dw
dx:
	dR = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(dR)))
	ny = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(e) <= 55295 {
		goto dN
	}
	if uint32(e) <= 65535 {
		goto dO
	}
	if 1114111 < uint32(e) {
		aM = 128
		goto m
	}
	nD = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	if nD <= e {
		goto dP
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ah)))
	nF = int32(*(*uint16)(unsafe.Add(a, uint32(hW+int32(uint32(e)>>10)&4194302)+uint32(_consts[40]))))
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(hW+int32(uint32(e)>>4)&126+nF<<1))))
	aM = e&31 + nG<<2
m:
	bG = *(*int32)(unsafe.Add(a, uint32(ny+aM<<2)))
	hX = 192
	if bG&hX != hX {
		goto dQ
	}
	switch bG&15 - 10 {
	case 0:
		goto dR
	case 1:
		goto dS
	default:
	case 3:
		hY = -1
		goto dT
	}
dQ:
	hY = bG
dT:
	dS = hY
Z:
	m.StepsLeft = b - 1
	nL = Fn19989(m, aH, e, dS, 1, h)
	a = m.M
	b = m.StepsLeft
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	m.StepsLeft = b - 1
	Fn19961(m, nN, e, nL, h)
	a = m.M
	b = m.StepsLeft
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	goto dy
dN:
	nz = *(*int32)(unsafe.Add(a, uint32(ah)))
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(nz+int32(uint32(e)>>4)&268435454))))
	aM = e&31 + nA<<2
	goto m
dO:
	nB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(e) < 56320 {
		goto dU
	}
	hV = 0
dV:
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(nB+hV+int32(uint32(e)>>4)&268435454))))
	aM = e&31 + nC<<2
	goto m
dU:
	hV = 640
	goto dV
dP:
	nE = *(*int32)(unsafe.Add(a, uint32(ah)+36))
	aM = nE
	goto m
dS:
	nJ = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	dS = nK
	goto Z
dR:
	nH = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(nH+int32(uint32(bG)>>11)&2097148)))
	dS = nI
	goto Z
dz:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bH + 1
	dW = 0
	goto Y
dA:
	h0 = 1
	dT = hZ + h0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dT
	nR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	nS = Fn17677(m, nR, dT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	nU = Fn17676(m, nT, dT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = nU
	dU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dU + h0
	dW = 0
	goto Y
a8:
	n6 = 1
	*(*uint8)(unsafe.Add(a, uint32(dX)+458)) = uint8(n6)
	goto a9
aG:
	id = int32(uint32(ic)>>4)&7 + 1
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if uint32(oe) <= uint32(id) {
		aS = bJ
		goto e
	}
	of = int32(*(*uint16)(unsafe.Add(a, uint32(aO+id<<1))))
	bK = of
	goto aH
aI:
	bL = 4096
	bM = 0
	ai = bI
	bN = bI
	aP = bI
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bO = Fn17608(m, dZ, bL)
	a = m.M
	b = m.StepsLeft
	oh = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(oh+int32(uint32(bO)>>24)))))
	ig = 0
	if base.B2i32(2 <= uint32(bO))&base.B2i32(ie == ig) == ig {
		goto dX
	}
	m.StepsLeft = b - 1
	oi = Fn17616(m, x, bO)
	a = m.M
	b = m.StepsLeft
	aj = oi
dY:
	if bL == 4100 {
		goto dZ
	}
	if aj == 0 {
		aQ = bM
		bP = ai
		bQ = bN
		aR = aP
		goto aa
	}
	if uint32(aj) < uint32(ai) {
		aS = bJ
		goto e
	}
	if ai == bN {
		goto d0
	}
	ih = 0
d1:
	if base.B2i32(bM == 0)|aP != 0 {
		goto d2
	}
	ii = ih
d3:
	aQ = bM
	bP = aj
	bQ = bN
	aR = ii
aa:
	ij = bL + 1
	if ij != 4104 {
		bL = ij
		bM = aQ
		ai = bP
		bN = bQ
		aP = aR
		goto dW
	}
	m.StepsLeft = b - 1
	bR = Fn17608(m, dZ, 25)
	a = m.M
	b = m.StepsLeft
	oj = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(oj+int32(uint32(bR)>>24)))))
	il = 0
	if base.B2i32(2 <= uint32(bR))&base.B2i32(ik == il) == il {
		goto d4
	}
	m.StepsLeft = b - 1
	ok = Fn17616(m, x, bR)
	a = m.M
	b = m.StepsLeft
	d0 = ok
d5:
	if uint32(d0) < uint32(bP) {
		aS = bJ
		goto e
	}
	if aR != 0 {
		goto d6
	}
	im = d0
d7:
	in = base.B2i32(uint32(aQ) < uint32(im)) & base.B2i32(uint32(bQ) < uint32(aQ))
	goto aJ
dX:
	aj = bO&16777215 | ie<<24
	goto dY
dZ:
	aQ = aj
	bP = ai
	bQ = ai
	aR = aP
	goto aa
d0:
	ih = aj
	goto d1
d2:
	ii = aP
	goto d3
d4:
	d0 = bR&16777215 | ik<<24
	goto d5
d6:
	im = aR
	goto d7
aL:
	iq = bT & 4088
	goto aM
aN:
	ir = bT & 64512
	goto aO
aP:
	it = bU & 4088
	goto aQ
aR:
	iu = bU & 64512
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(x+168))) = 0
	i9 = 0
	*(*int64)(unsafe.Add(a, uint32(x+160))) = i9
	*(*int64)(unsafe.Add(a, uint32(x+152))) = i9
	goto aU
ax:
	if r == 0 {
		goto c
	}
	oB = *(*int32)(unsafe.Add(a, uint32(r)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+4))
	m.StepsLeft = b - 1
	m.T0[oC].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	goto c
ay:
	m.StepsLeft = b - 1
	Fn17594(m, r)
	a = m.M
	b = m.StepsLeft
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	goto c
az:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 7
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	m.StepsLeft = b - 1
	Fn17594(m, r)
	a = m.M
	b = m.StepsLeft
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	goto c
aA:
	oS = *(*int32)(unsafe.Add(a, uint32(ec)))
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+4))
	m.StepsLeft = b - 1
	m.T0[oT].(func(*base.Module, int32))(m, ec)
	a = m.M
	b = m.StepsLeft
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	goto B
	goto B
}
func Fn21027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c int32
	m.StepsLeft = a - 1
	b = Fn21028(m, l0, -1, l1)
	a = m.StepsLeft
	c = m.ExcPending
	if c != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return b
}
func Fn21028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dO, k, ac, by, dP, i, g, bz, bA, bB, dQ, dR, dS, bC, dT int32
	var ad, dU, dV, dW, dX, dY, bD, dZ, S, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, bE, eb, ec, ed, j, ee, aF, ef, T, eg, eh, ei int32
	var aG, bF, bG, bH, bI, bJ, bK, aH, ej, ek, el, bL, em, bM, aI, aJ int32
	var bN, bO, bP, en, aK, bQ, aL, bR, eo, U, ep, l, bS, F, ae, eq int32
	var bT, bU, er, es, et, eu, G, af, bV, aM, ev, ew, ex, ey, ag, ez int32
	var V, bW, s, bX, ah, aN, bY, ai, bZ, b0, eA, eB, eC, eD, eE, eF int32
	var eG, eH, b1, eI, d, eJ, aj, e, aO, aP, n, eK, aQ, ak, eL, eM int32
	var eN, eO, b2, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, b3 int32
	var e1, c, e2, e3, e4, al, e5, e6, e7, e8, e9, fa, t, fb, C, fc int32
	var fd, aR, b4, aS, aT, aU, am, b5, aV, aW, b6, fe, ff, aX, b7, fg int32
	var H, fh, b8, fi, fj, fk, W, fl, fm, fn, fo, fp, an, b9, fq, fr int32
	var fs, ft, fu, fv, aY, fw, fx, aZ, ca, cb, cc, fy, fz, a0, a1, a2 int32
	var fA, h, cd, ce, cf, fB, cg, fC, fD, fE, fF, fG, X, ch, fH, fI int32
	var fJ, fK, fL, Y, fM, ci, Z, cj, fN, fO, ao, fP, ck, fQ, fR, ap int32
	var fS, fT, cl, fU, fV, a3, aq, a4, cm, a5, a6, a7, ar, cn, a8, a9 int32
	var as, D, fW, fX, aa, co, fY, fZ, f0, f1, f2, f3, cp, cq, ba, at int32
	var bb, bc, cr, cs, bd, ct, cu, cv, cw, cx, cy, f4, cz, cA, be, au int32
	var bf, bg, cB, cC, bh, cD, cE, cF, cG, cH, cI, f5, I, f6, cJ, f7 int32
	var f8, bi, f9, ga, gb, gc, gd, J, ge, gf, u, gg, bj, gh, av, cK int32
	var cL, gi, bk, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, cM, cN, K, gy, gz, cO, cP, gA, gB, q, gC, gD, gE, gF, cQ int32
	var gG, gH, gI, cR, cS, bl, gJ, gK, gL, gM, gN, gO, gP, cT, gQ, gR int32
	var gS, gT, gU, gV, r, gW, gX, gY, cU, gZ, g0, g1, cV, cW, bm, g2 int32
	var g3, g4, g5, g6, g7, g8, cX, o, L, g9, aw, ha, cY, cZ, hb, hc int32
	var hd, he, N, ax, c0, hf, c1, hg, hh, bn, c2, hi, O, hj, c3, hk int32
	var hl, hm, ab, hn, ho, hp, hq, hr, ay, c4, hs, ht, hu, hv, hw, hx int32
	var bo, hy, hz, c5, c6, c7, hA, hB, bp, hC, P, c8, hD, c9, hE, hF int32
	var da, hG, db, dc, hH, hI, dd, p, Q, hJ, az, hK, de, df, hL, hM int32
	var hN, hO, R, aA, dg, bq, br, hP, hQ, hR, hS, hT, hU, hV, hW, hX int32
	var hY, hZ, h0, h1, dh, di, h2, h3, h4, dj, dk, v, h5, h6, h7, h8 int32
	var dl, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, dm, dn, bs, do, ik int32
	var il, im, in, w, io, ip, iq, ir, dp, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, dq, dr, bt, ds, iC, iD, iE, iF, dt, iG, aB, iH, iI int32
	var x, iJ, iK, iL, iM, iN, iO, bu, iP, iQ, du, iR, dv, iS, iT, iU int32
	var dw, iV, iW, iX, iY, dx, iZ, i0, i1, i2, dy, i3, bv, dz, i4, y int32
	var i5, z, f, i6, i7, dA, dB, aC, i8, dC, i9, dD, aD, ja, jb, jc int32
	var jd, dE, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr int32
	var js, jt, ju, bw, jv, jw, jx, jy, jz, A, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, jK, jL, bx, jM, jN, dF, jO, dG, jP, jQ, jR, dH int32
	var jS, jT, jU, jV, dI, jW, jX, jY, jZ, E int32
	var dJ, aE, dK, dL, dM, j0, dN int64
	var j1, j2 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dQ, dX, d3, ew, eN, eR, eV, eZ, fj, ft, gk, gm, gp, gu, gw, hl
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hv, hR, hT, hX, hZ, h2, iH, iJ, jc, jg, jk, jo, jC
	B = 0
	dO = m.G0
	k = dO - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	if l1 == -1 {
		goto q
	}
	ac = l1 - 4
	if ac&128 == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	by = Fn17080(m, 696)
	a = m.M
	b = m.StepsLeft
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if by == 0 {
		goto U
	}
	i = k + 12
	m.StepsLeft = b - 1
	g = Fn18458(m, by)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(g)+328)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(g)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 55467236
	*(*int32)(unsafe.Add(a, uint32(g)+472)) = ac
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(g)+468)) = bz
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+408)) = uint16(bA)
	bB = 23198628
	*(*int32)(unsafe.Add(a, uint32(g)+404)) = bB
	*(*uint16)(unsafe.Add(a, uint32(g)+344)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(g)+340)) = bB
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = bz
	*(*int32)(unsafe.Add(a, uint32(g))) = 55466892
	m.StepsLeft = b - 1
	dQ = Fn17530(m, g+476, l2)
	a = m.M
	b = m.StepsLeft
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(g)+688)) = dJ
	*(*int64)(unsafe.Add(a, uint32(g)+680)) = dJ
	dS = *(*int32)(unsafe.Add(a, uint32(i)))
	if dS <= 0 {
		goto V
	}
e:
	eE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if eE <= 0 {
		E = g
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	m.StepsLeft = b - 1
	m.T0[eG].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
q:
	m.StepsLeft = b - 1
	b1 = Fn17080(m, 776)
	a = m.M
	b = m.StepsLeft
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if b1 != 0 {
		goto W
	}
	dy = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if i3 <= dy {
		E = dy
		goto c
	}
X:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bv
	m.StepsLeft = b - 1
	dz = Fn17080(m, 776)
	a = m.M
	b = m.StepsLeft
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	if dz == 0 {
		E = bv
		goto c
	}
	y = k + 12
	i5 = m.G0
	z = i5 - 16
	m.G0 = z
	m.StepsLeft = b - 1
	f = Fn18458(m, dz)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(f)+328)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(f)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 55467236
	*(*int32)(unsafe.Add(a, uint32(f))) = 55465928
	i6 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+340)) = uint16(i6)
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = 23198628
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 55466096
	j0 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = j0
	m.StepsLeft = b - 1
	Fn17233(m, f+336, z)
	a = m.M
	b = m.StepsLeft
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	dA = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+468)) = uint16(dA)
	dB = 23198628
	*(*int32)(unsafe.Add(a, uint32(f)+464)) = dB
	*(*uint16)(unsafe.Add(a, uint32(f)+404)) = uint16(dA)
	*(*int32)(unsafe.Add(a, uint32(f)+400)) = dB
	m.StepsLeft = b - 1
	aC = Fn17530(m, f+528, l2)
	a = m.M
	b = m.StepsLeft
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(f)+772)) = dC
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(f)+760)) = dN
	*(*int64)(unsafe.Add(a, uint32(f)+732)) = dN
	i9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if dC < i9 {
		goto f
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dD
	aD = z + 8
	ja = *(*int32)(unsafe.Add(a, uint32(f)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+108))
	m.StepsLeft = b - 1
	jc = m.T0[jb].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, dD, 1, aD)
	a = m.M
	b = m.StepsLeft
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	dE = 1
	je = *(*int32)(unsafe.Add(a, uint32(f)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+108))
	m.StepsLeft = b - 1
	jg = m.T0[jf].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, dE, dE, aD)
	a = m.M
	b = m.StepsLeft
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(f)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+108))
	m.StepsLeft = b - 1
	jk = m.T0[jj].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, 2, 1, aD)
	a = m.M
	b = m.StepsLeft
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(f)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+108))
	m.StepsLeft = b - 1
	jo = m.T0[jn].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, 3, 1, aD)
	a = m.M
	b = m.StepsLeft
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, uint32(y)))
	if jq <= 0 {
		goto Y
	}
Z:
	m.StepsLeft = b - 1
	bw = Fn20877(m, aC, y)
	a = m.M
	b = m.StepsLeft
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+732)) = bw
	jw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < jw {
		goto aa
	}
ab:
	m.StepsLeft = b - 1
	Fn17177(m, f+400)
	a = m.M
	b = m.StepsLeft
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17177(m, f+464)
	a = m.M
	b = m.StepsLeft
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20956(m, f, aC, y)
	a = m.M
	b = m.StepsLeft
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 < jL {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+320))
	if bx == 0 {
		goto f
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bx)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+204))
	m.StepsLeft = b - 1
	dF = m.T0[jN].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	b = m.StepsLeft
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+768)) = uint8(dF)
	if dF != 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(f)+744)) = 4503599627370496
	dI = -1
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+756)) = dI
f:
	m.G0 = z + 16
	jW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if jW <= 0 {
		goto ae
	}
	jX = *(*int32)(unsafe.Add(a, uint32(f)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	m.StepsLeft = b - 1
	m.T0[jY].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	E = bv
c:
	m.G0 = k + 16
	m.StepsLeft = b
	return E
a:
	m.StepsLeft = b
	return 0
U:
	E = 0
	goto c
V:
	if uint32(ac-132) <= 4294967291 {
		goto af
	}
	if uint32(l0-4) <= 4294967290 {
		goto ag
	}
	m.StepsLeft = b - 1
	bC = Fn21030(m, ac&3, l2)
	a = m.M
	b = m.StepsLeft
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if bC == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	ad = Fn17085(m, bC, 55467568, 55466744, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = ad
	if ad != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(i))) = 16
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto e
ag:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto e
ai:
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+120))
	m.StepsLeft = b - 1
	dX = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, ad, g+340)
	a = m.M
	b = m.StepsLeft
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if l0 == -1 {
		goto k
	}
	m.StepsLeft = b - 1
	bD = Fn21027(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if bD == 0 {
		goto k
	}
	m.StepsLeft = b - 1
	S = Fn17085(m, bD, 55467568, 55466744, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if S == 0 {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(S)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+120))
	m.StepsLeft = b - 1
	d3 = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, S, g+404)
	a = m.M
	b = m.StepsLeft
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	m.StepsLeft = b - 1
	m.T0[d6].(func(*base.Module, int32))(m, S)
	a = m.M
	b = m.StepsLeft
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
k:
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < d8 {
		goto l
	}
	m.StepsLeft = b - 1
	d9 = Fn20512(m)
	a = m.M
	b = m.StepsLeft
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bE = Fn20773(m, d9, l2, i)
	a = m.M
	b = m.StepsLeft
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = bE
	if bE != 0 {
		goto l
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < ec {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
l:
	ed = m.G0
	j = ed - 80
	m.G0 = j
	ee = *(*int32)(unsafe.Add(a, uint32(g+476)+196))
	m.StepsLeft = b - 1
	aF = Fn17422(m, 0, ee, i)
	a = m.M
	b = m.StepsLeft
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	T = Fn17424(m, aF, 8488383, 0, i)
	a = m.M
	b = m.StepsLeft
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < eh {
		goto m
	}
	if T == 0 {
		goto ak
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)+108))
	aG = ei
al:
	if aG < 9 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = 0
	if 13 <= uint32(aG) {
		goto am
	}
	bK = 8
an:
	m.StepsLeft = b - 1
	aH = Fn17420(m, T, bK, j+76, i)
	a = m.M
	b = m.StepsLeft
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < ek {
		goto n
	}
	el = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if el < 3 {
		goto n
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	em = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	bM = bL - em
	if bM|base.B2i32(bL == 0) != 0 {
		aL = bM
		goto r
	}
	aI = aH + 2
	aJ = 55467040
	bN = 3
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = bN - 1
	if bO == 0 {
		goto ap
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	aK = bP - en
	if bP == 0 {
		aL = aK
		goto r
	}
	bQ = 2
	if aK == 0 {
		aI = aI + bQ
		aJ = aJ + bQ
		bN = bO
		goto ao
	}
	aL = aK
r:
	bR = aL
aq:
	if bR != 0 {
		goto n
	}
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+688)) = uint8(eo)
n:
	m.StepsLeft = b - 1
	U = Fn17080(m, 68)
	a = m.M
	b = m.StepsLeft
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if U == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aH
	l = j + 12
	bS = 8
	F = *(*int32)(unsafe.Add(a, uint32(j)+76))
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(l))) = 23198628
	ae = *(*int32)(unsafe.Add(a, uint32(j+bS)))
	if ae == 0 {
		goto as
	}
	bT = -1
	bU = base.B2i32(F == bT)
	if bU&0|base.B2i32(F < bT) != 0 {
		goto s
	}
	if bU|0 != 0 {
		goto at
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(ae+F<<1))))
	if er != 0 {
		goto s
	}
	G = F
	af = 8
t:
	if G <= 1023 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = G
	bV = af | -32
av:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ae
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G + 1
u:
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+8)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 23198628
	m.StepsLeft = b - 1
	Fn18964(m, U, l, aM, aM, i)
	a = m.M
	b = m.StepsLeft
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+468)) = U
	m.StepsLeft = b - 1
	ew = Fn17194(m, l)
	a = m.M
	b = m.StepsLeft
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ey
m:
	*(*int32)(unsafe.Add(a, uint32(g)+680)) = 6
	m.StepsLeft = b - 1
	ag = Fn17080(m, 72)
	a = m.M
	b = m.StepsLeft
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+684)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 55467096
	V = *(*int32)(unsafe.Add(a, uint32(g)+680))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = V
	if V <= 0 {
		goto v
	}
	bW = V & 3
	if 4 <= uint32(V) {
		goto aw
	}
	bY = B
ax:
	ai = ag + bY*12
	bZ = bW
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ai))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(ai+8))) = 0
	b0 = bZ - 1
	if b0 != 0 {
		ai = ai + 12
		bZ = b0
		goto ay
	}
v:
	m.StepsLeft = b - 1
	Fn17428(m, aF, 8665380, j+12, i)
	a = m.M
	b = m.StepsLeft
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17405(m, aF)
	a = m.M
	b = m.StepsLeft
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < eC {
		goto az
	}
aA:
	if T != 0 {
		goto aB
	}
aC:
	m.G0 = j + 80
	goto e
ah:
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = 0
	goto aj
ak:
	aG = 0
	goto al
am:
	bF = 8
	bG = *(*int32)(unsafe.Add(a, uint32(g)+472))
	bH = bG & -129
	if 132 <= bH {
		goto aD
	}
	bI = bH + 9
aE:
	if bG < 0 {
		goto aF
	}
	bJ = bI
aG:
	bK = bJ
	goto an
aD:
	bI = bF
	goto aE
aF:
	bJ = bF
	goto aG
ap:
	bR = 0
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(g)+468)) = 0
	goto m
as:
	eq = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(eq)
	goto u
at:
	if F != -1 {
		G = F
		af = 8
		goto t
	}
	m.StepsLeft = b - 1
	et = Fn17121(m, ae)
	a = m.M
	b = m.StepsLeft
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	G = et
	af = eu
	goto t
s:
	es = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(es)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto u
au:
	bV = af&31 | G<<5
	goto av
aw:
	s = ag
	bX = B
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = -4294967296
	*(*int64)(unsafe.Add(a, uint32(s))) = aE
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(s+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(s+20))) = ah
	*(*int32)(unsafe.Add(a, uint32(s+32))) = ah
	*(*int64)(unsafe.Add(a, uint32(s+12))) = aE
	*(*int32)(unsafe.Add(a, uint32(s+44))) = ah
	*(*int64)(unsafe.Add(a, uint32(s+24))) = aE
	*(*int64)(unsafe.Add(a, uint32(s+36))) = aE
	aN = bX + 4
	if V&2147483644 != aN {
		s = s + 48
		bX = aN
		goto aH
	}
	if bW == 0 {
		goto v
	}
	bY = aN
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(g)+680)) = 0
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn17405(m, T)
	a = m.M
	b = m.StepsLeft
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto aC
W:
	d = k + 12
	eJ = m.G0
	aj = eJ - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	e = Fn18458(m, b1)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+328)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(e)+320)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 55467236
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+468)) = uint16(aO)
	aP = 23198628
	*(*int32)(unsafe.Add(a, uint32(e)+464)) = aP
	*(*uint16)(unsafe.Add(a, uint32(e)+404)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(e)+400)) = aP
	*(*uint16)(unsafe.Add(a, uint32(e)+340)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = aP
	*(*int32)(unsafe.Add(a, uint32(e))) = 55465928
	m.StepsLeft = b - 1
	n = Fn17530(m, e+528, l2)
	a = m.M
	b = m.StepsLeft
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+772)) = aQ
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(e)+760)) = dK
	*(*int64)(unsafe.Add(a, uint32(e)+732)) = dK
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aQ
	ak = aj + 12
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+108))
	m.StepsLeft = b - 1
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, aQ, 1, ak)
	a = m.M
	b = m.StepsLeft
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	b2 = 1
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+108))
	m.StepsLeft = b - 1
	eR = m.T0[eQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b2, b2, ak)
	a = m.M
	b = m.StepsLeft
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+108))
	m.StepsLeft = b - 1
	eV = m.T0[eU].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 2, 1, ak)
	a = m.M
	b = m.StepsLeft
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+108))
	m.StepsLeft = b - 1
	eZ = m.T0[eY].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, 3, 1, ak)
	a = m.M
	b = m.StepsLeft
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	b3 = 0
	e1 = m.G0
	c = e1 - 752
	m.G0 = c
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b3 < e2 {
		goto o
	}
	m.StepsLeft = b - 1
	e3 = Fn20513(m, n)
	a = m.M
	b = m.StepsLeft
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	al = Fn20773(m, e3, n, d)
	a = m.M
	b = m.StepsLeft
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = al
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < e6 {
		goto o
	}
	if al != 0 {
		goto aI
	}
	t = B
aJ:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+196))
	m.StepsLeft = b - 1
	C = Fn17422(m, 0, fb, d)
	a = m.M
	b = m.StepsLeft
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < fd {
		goto w
	}
	if t != 0 {
		goto aK
	}
aL:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	m.StepsLeft = b - 1
	fe = Fn17424(m, C, 8488383, b6, d)
	a = m.M
	b = m.StepsLeft
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	a0 = fe
	a1 = 1
	a2 = B
x:
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	h = a0
	cd = fA
	ce = a1
	cf = a2
aM:
	if 0 < cd {
		goto d
	}
	if h == 0 {
		goto aN
	}
	fB = *(*int32)(unsafe.Add(a, uint32(h)+108))
	cg = fB
aO:
	if cg <= 8 {
		goto aP
	}
	if d == 0 {
		goto aQ
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if fC <= 0 {
		goto aR
	}
aS:
	X = 0
g:
	ch = 0
	if d == ch {
		goto aT
	}
	fH = *(*int32)(unsafe.Add(a, uint32(d)))
	if fH <= 0 {
		goto aU
	}
aV:
	Y = 0
h:
	fM = m.G0
	ci = 16
	Z = fM - ci
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = e + 161
	m.StepsLeft = b - 1
	Fn18275(m, Z+8, X, Y)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + ci
	m.StepsLeft = b - 1
	cj = Fn20877(m, n, d)
	a = m.M
	b = m.StepsLeft
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+732)) = cj
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < fO {
		goto d
	}
	if cj == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = 0
	ao = e + 400
	m.StepsLeft = b - 1
	Fn17177(m, ao)
	a = m.M
	b = m.StepsLeft
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	ck = e + 464
	m.StepsLeft = b - 1
	Fn17177(m, ck)
	a = m.M
	b = m.StepsLeft
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	fR = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+660)) = uint16(fR)
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = 23198628
	if 3 < uint32(l0) {
		goto p
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+724)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = ap
	m.StepsLeft = b - 1
	fS = Fn17551(m, n, 8644426, ap, ap, c+724)
	a = m.M
	b = m.StepsLeft
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	if fS <= 0 {
		goto aX
	}
aY:
	a3 = 1
aZ:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+196))
	if aq == 0 {
		goto p
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if base.B2i32(a4 == 0)|base.B2i32(a4 != cm) != 0 {
		a8 = a4
		a9 = cm
		goto y
	}
	a5 = aq + 1
	a6 = 8746652
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if ar == 0 {
		a8 = ar
		a9 = a7
		goto y
	}
	cn = 1
	if ar == a7 {
		a5 = a5 + cn
		a6 = a6 + cn
		goto a0
	}
	a8 = ar
	a9 = a7
y:
	if a8-a9 == 0 {
		goto p
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = as
	m.StepsLeft = b - 1
	D = Fn17529(m, c+444, aq, as, as, as)
	a = m.M
	b = m.StepsLeft
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = m.G0
	aa = fX - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = e + 161
	co = c + 240
	m.StepsLeft = b - 1
	Fn18274(m, co, aa+8, 1, c+648)
	a = m.M
	b = m.StepsLeft
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	m.G0 = aa + 16
	if a3 == 0 {
		goto a1
	}
a2:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+22)))
	if f3 != 0 {
		goto a3
	}
a4:
	cz = c + 244
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(D+4))))
	if cA == 0 {
		goto a5
	}
	be = D + 5
	au = cz
	bf = 11
	bg = cA
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = 0
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if base.B2i32(bf == cB)|(base.B2i32(bg != cC)|base.B2i32(cC == cB)) != 0 {
		cF = au
		cG = bg
		goto a7
	}
	bh = 1
	cD = au + bh
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if cE != 0 {
		be = be + bh
		au = cD
		bf = bf - bh
		bg = cE
		goto a6
	}
	cF = cD
	cG = 0
a7:
	cH = cF
	cI = cG
a8:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if base.B2i32(cI-f5 == 0)&(a3^-1) != 0 {
		goto i
	}
a9:
	I = c + 648
	f6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 0 < f6 {
		goto z
	}
	m.StepsLeft = b - 1
	cJ = Fn17080(m, 4748)
	a = m.M
	b = m.StepsLeft
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if cJ == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	bi = Fn20914(m, cJ, n, I, 1)
	a = m.M
	b = m.StepsLeft
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(I)))
	if ga <= 0 {
		J = bi
		goto A
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bi)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	m.StepsLeft = b - 1
	m.T0[gc].(func(*base.Module, int32))(m, bi)
	a = m.M
	b = m.StepsLeft
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
z:
	J = 0
A:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if ge <= 0 {
		goto bb
	}
	if J == 0 {
		goto i
	}
bc:
	gr = *(*int32)(unsafe.Add(a, uint32(J)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	m.StepsLeft = b - 1
	m.T0[gs].(func(*base.Module, int32))(m, J)
	a = m.M
	b = m.StepsLeft
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
i:
	m.StepsLeft = b - 1
	gu = Fn17525(m, c+240)
	a = m.M
	b = m.StepsLeft
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gw = Fn17525(m, D)
	a = m.M
	b = m.StepsLeft
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
p:
	cM = -1
	cN = base.B2i32(l0 == cM)
	if cN|base.B2i32(l1 == cM) == 0 {
		goto bd
	}
	if cN == 0 {
		goto be
	}
	if l1 != -1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	dt = 0
bg:
	m.StepsLeft = b - 1
	Fn20956(m, e, n, d)
	a = m.M
	b = m.StepsLeft
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	x = dt
b:
	m.StepsLeft = b - 1
	iJ = Fn17194(m, c+656)
	a = m.M
	b = m.StepsLeft
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn17405(m, x)
	a = m.M
	b = m.StepsLeft
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
d:
	if h == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn17405(m, h)
	a = m.M
	b = m.StepsLeft
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
w:
	if C == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn17405(m, C)
	a = m.M
	b = m.StepsLeft
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
o:
	m.G0 = c + 752
	iO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iO {
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+320))
	if bu == 0 {
		goto B
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bu)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+204))
	m.StepsLeft = b - 1
	du = m.T0[iQ].(func(*base.Module, int32) int32)(m, bu)
	a = m.M
	b = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+768)) = uint8(du)
	if du != 0 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(e)+744)) = 4503599627370496
	dx = -1
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = dx
B:
	m.G0 = aj + 16
	iZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if iZ <= 0 {
		E = e
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(e)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	m.StepsLeft = b - 1
	m.T0[i1].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto X
aI:
	e7 = *(*int32)(unsafe.Add(a, uint32(al)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+92))
	m.StepsLeft = b - 1
	e9 = m.T0[e8].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	t = e9
	goto aJ
bj:
	aX = c + 744
	b7 = 8973883
	*(*int32)(unsafe.Add(a, uint32(aX))) = b7
	m.StepsLeft = b - 1
	fg = Fn24556(m, b7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = fg
	dL = *(*int64)(unsafe.Add(a, uint32(aX)))
	H = c + 444
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(H))) = c + 453
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = b8
	fi = *(*int32)(unsafe.Add(a, uint32(c)+444))
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(b8)
	m.StepsLeft = b - 1
	fj = Fn17149(m, H, base.I32_wrap_i64(dL), base.I32_wrap_i64(int64(uint64(dL)>>32)), d)
	a = m.M
	b = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	W = c + 736
	*(*int32)(unsafe.Add(a, uint32(W))) = t
	if t == 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	fl = Fn24556(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = fl
bl:
	fm = *(*int32)(unsafe.Add(a, uint32(W)))
	fn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	fo = Fn17149(m, H, fm, fn, d)
	a = m.M
	b = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	an = c + 728
	b9 = 8488401
	*(*int32)(unsafe.Add(a, uint32(an))) = b9
	m.StepsLeft = b - 1
	fq = Fn24556(m, b9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(an)))
	fs = *(*int32)(unsafe.Add(a, uint32(an)+4))
	m.StepsLeft = b - 1
	ft = Fn17149(m, fo, fr, fs, d)
	a = m.M
	b = m.StepsLeft
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+444))
	m.StepsLeft = b - 1
	aY = Fn17424(m, C, fv, 0, d)
	a = m.M
	b = m.StepsLeft
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17562(m, H)
	a = m.M
	b = m.StepsLeft
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	aZ = 1
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if ca != 2 {
		goto bm
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	m.StepsLeft = b - 1
	cc = Fn17424(m, C, 8488383, cb, d)
	a = m.M
	b = m.StepsLeft
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if aY == 0 {
		a0 = cc
		a1 = B
		a2 = aZ
		goto x
	}
	m.StepsLeft = b - 1
	Fn17405(m, aY)
	a = m.M
	b = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	a0 = cc
	a1 = B
	a2 = aZ
	goto x
aK:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if base.B2i32(aR == 0)|base.B2i32(aR != b4) != 0 {
		aV = aR
		aW = b4
		goto C
	}
	aS = t + 1
	aT = 8607517
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if am == 0 {
		aV = am
		aW = aU
		goto C
	}
	b5 = 1
	if am == aU {
		aS = aS + b5
		aT = aT + b5
		goto bn
	}
	aV = am
	aW = aU
C:
	if aV-aW != 0 {
		goto bj
	}
	goto aL
bk:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 0
	goto bl
bm:
	h = aY
	cd = ca
	ce = B
	cf = aZ
	goto aM
aN:
	cg = 0
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto d
aQ:
	X = 0
	goto g
aR:
	if h == 0 {
		goto bo
	}
	switch int32(1) {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto aS
bo:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	X = 0
	goto g
bq:
	fF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	X = fG
	goto g
bp:
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	X = fE
	goto g
aT:
	Y = 0
	goto h
aU:
	if h == 0 {
		goto br
	}
	switch ch {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto aV
br:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	Y = 0
	goto h
bt:
	fK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	Y = fL
	goto h
bs:
	fI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	Y = fJ
	goto h
aW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	goto d
aX:
	cl = 0
	m.StepsLeft = b - 1
	fU = Fn17551(m, n, 8481209, cl, cl, c+652)
	a = m.M
	b = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU <= 0 {
		a3 = b3
		goto aZ
	}
	goto aY
a1:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+648))
	if 0 < fZ {
		goto i
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	f1 = *(*int32)(unsafe.Add(a, uint32(co)+32))
	m.StepsLeft = b - 1
	f2 = Fn24549(m, f0, f1)
	a = m.M
	b = m.StepsLeft
	if f2 == 0 {
		goto i
	}
	goto a2
a3:
	cp = c + 262
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(D+22))))
	if cq == 0 {
		goto bu
	}
	ba = D + 23
	at = cp
	bb = 3
	bc = cq
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = 0
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if base.B2i32(bb == cr)|(base.B2i32(bc != cs)|base.B2i32(cs == cr)) != 0 {
		cv = at
		cw = bc
		goto bw
	}
	bd = 1
	ct = at + bd
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cu != 0 {
		ba = ba + bd
		at = ct
		bb = bb - bd
		bc = cu
		goto bv
	}
	cv = ct
	cw = 0
bw:
	cx = cv
	cy = cw
bx:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if cy-f4 != 0 {
		goto a9
	}
	goto a4
bu:
	cx = cp
	cy = 0
	goto bx
a5:
	cH = cz
	cI = 0
	goto a8
ba:
	f8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 0 < f8 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 7
	J = 0
	goto A
bb:
	gf = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = gf
	u = c + 176
	gg = 8
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(gg)
	*(*int32)(unsafe.Add(a, uint32(u))) = 23198628
	bj = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if bj == 0 {
		goto by
	}
	m.StepsLeft = b - 1
	av = Fn17121(m, bj)
	a = m.M
	b = m.StepsLeft
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if av <= 1023 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = av
	cL = cK | -32
bA:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = bj
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(cL)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = av + 1
bB:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gi
	bk = c + 108
	m.StepsLeft = b - 1
	Fn20930(m, bk, J, u, I)
	a = m.M
	b = m.StepsLeft
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gk = Fn17202(m, c+656, bk)
	a = m.M
	b = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gm = Fn17194(m, bk)
	a = m.M
	b = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gp = Fn17194(m, u)
	a = m.M
	b = m.StepsLeft
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	goto bc
by:
	gh = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(gh)
	goto bB
bz:
	cL = cK&31 | av<<5
	goto bA
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	m.StepsLeft = b - 1
	iH = Fn17194(m, K)
	a = m.M
	b = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	x = aB
	goto b
bd:
	m.StepsLeft = b - 1
	K = Fn17188(m, c+240, c+656)
	a = m.M
	b = m.StepsLeft
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cO = int32(*(*int16)(unsafe.Add(a, uint32(K)+4)))
	if cO < 0 {
		goto bC
	}
	cP = cO >> 5
bD:
	if cP != 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	q = Fn17417(m, h, l0, 0, d)
	a = m.M
	b = m.StepsLeft
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gD {
		aB = q
		goto j
	}
	if q == 0 {
		goto bF
	}
	gE = *(*int32)(unsafe.Add(a, uint32(q)+88))
	gF = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(gE)>>28))+uint32(_consts[46]))))
	cQ = gF
bG:
	switch cQ {
	case 0:
		goto bH
	default:
		aB = q
		goto j
	case 8:
		goto bI
	}
D:
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gW {
		aB = r
		goto j
	}
	if r == 0 {
		goto bJ
	}
	gX = *(*int32)(unsafe.Add(a, uint32(r)+88))
	gY = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(gX)>>28))+uint32(_consts[46]))))
	cU = gY
bK:
	switch cU {
	case 0:
		goto bL
	default:
		aB = r
		goto j
	case 8:
		goto bM
	}
bC:
	cP = gz
	goto bD
bE:
	m.StepsLeft = b - 1
	gA = Fn17417(m, h, l1, 0, d)
	a = m.M
	b = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	r = gA
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cT
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+724))
	m.StepsLeft = b - 1
	Fn17187(m, K, 1, c+100, gQ)
	a = m.M
	b = m.StepsLeft
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gS
	m.StepsLeft = b - 1
	gT = Fn17417(m, h, l1, 0, d)
	a = m.M
	b = m.StepsLeft
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	if q != 0 {
		goto bN
	}
bO:
	r = gT
	goto D
bI:
	m.StepsLeft = b - 1
	gJ = Fn17420(m, q, 0, c+724, d)
	a = m.M
	b = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	gL = Fn17420(m, q, 1, c+720, d)
	a = m.M
	b = m.StepsLeft
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gL
	gN = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	Fn17187(m, ck, 1, c+104, gN)
	a = m.M
	b = m.StepsLeft
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gP
	cT = gJ
	goto E
bH:
	if d != 0 {
		goto bP
	}
bQ:
	bl = 0
F:
	cT = bl
	goto E
bF:
	cQ = -1
	goto bG
bP:
	gG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gG {
		bl = 0
		goto F
	}
	if q != 0 {
		goto bR
	}
	cS = 1
bS:
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	goto bQ
bR:
	gH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(q)+88))
	m.StepsLeft = b - 1
	cR = Fn17379(m, gH+20, gI, c+724)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		bl = cR
		goto F
	}
	cS = 17
	goto bS
bN:
	m.StepsLeft = b - 1
	Fn17405(m, q)
	a = m.M
	b = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto bO
G:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cX
	o = c + 176
	L = *(*int32)(unsafe.Add(a, uint32(c)+724))
	g9 = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(g9)
	*(*int32)(unsafe.Add(a, uint32(o))) = 23198628
	aw = *(*int32)(unsafe.Add(a, uint32(c+92)))
	if aw == 0 {
		goto bT
	}
	cY = -1
	cZ = base.B2i32(L == cY)
	if cZ&0|base.B2i32(L < cY) != 0 {
		goto H
	}
	if cZ|0 != 0 {
		goto bU
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(aw+L<<1))))
	if hb != 0 {
		goto H
	}
	N = L
	ax = 8
I:
	if N <= 1023 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	c0 = ax | -32
bW:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aw
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = N + 1
J:
	hf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hf
	if cf == 0 {
		goto bX
	}
	bn = c + 80
	c2 = 8973883
	*(*int32)(unsafe.Add(a, uint32(bn))) = c2
	m.StepsLeft = b - 1
	hi = Fn24556(m, c2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = hi
	dM = *(*int64)(unsafe.Add(a, uint32(bn)))
	O = c + 444
	hj = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+8)) = uint8(hj)
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(O))) = c + 453
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = c3
	hk = *(*int32)(unsafe.Add(a, uint32(c)+444))
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(c3)
	m.StepsLeft = b - 1
	hl = Fn17149(m, O, base.I32_wrap_i64(dM), base.I32_wrap_i64(int64(uint64(dM)>>32)), d)
	a = m.M
	b = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	ab = c + 72
	*(*int32)(unsafe.Add(a, uint32(ab))) = t
	if t == 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	hn = Fn24556(m, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = hn
bZ:
	ho = *(*int32)(unsafe.Add(a, uint32(ab)))
	hp = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.StepsLeft = b - 1
	hq = Fn17149(m, O, ho, hp, d)
	a = m.M
	b = m.StepsLeft
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	ay = c - -64
	c4 = 8699621
	*(*int32)(unsafe.Add(a, uint32(ay))) = c4
	m.StepsLeft = b - 1
	hs = Fn24556(m, c4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(ay)))
	hu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	m.StepsLeft = b - 1
	hv = Fn17149(m, hq, ht, hu, d)
	a = m.M
	b = m.StepsLeft
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+444))
	m.StepsLeft = b - 1
	bo = Fn17424(m, C, hx, 0, d)
	a = m.M
	b = m.StepsLeft
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17562(m, O)
	a = m.M
	b = m.StepsLeft
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(c5 == 2)|ce == 0 {
		goto b0
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c6
	m.StepsLeft = b - 1
	c7 = Fn17424(m, C, 8699603, c6, d)
	a = m.M
	b = m.StepsLeft
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	if bo == 0 {
		bp = c7
		goto K
	}
	m.StepsLeft = b - 1
	Fn17405(m, bo)
	a = m.M
	b = m.StepsLeft
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	bp = c7
K:
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	P = bp
	c8 = hC
b1:
	if 0 < c8 {
		goto L
	}
	if P == 0 {
		goto b2
	}
	hD = *(*int32)(unsafe.Add(a, uint32(P)+108))
	c9 = hD
b3:
	if c9 < 4 {
		goto L
	}
	m.StepsLeft = b - 1
	hE = Fn17420(m, P, l1-4, c+724, d)
	a = m.M
	b = m.StepsLeft
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	dd = hE
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dd
	p = c + 108
	Q = *(*int32)(unsafe.Add(a, uint32(c)+724))
	hJ = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(hJ)
	*(*int32)(unsafe.Add(a, uint32(p))) = 23198628
	az = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if az == 0 {
		goto b5
	}
	de = -1
	df = base.B2i32(Q == de)
	if df&0|base.B2i32(Q < de) != 0 {
		goto M
	}
	if df|0 != 0 {
		goto b6
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(az+Q<<1))))
	if hL != 0 {
		goto M
	}
	R = Q
	aA = 8
N:
	if R <= 1023 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	dg = aA | -32
b8:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = az
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(dg)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = R + 1
O:
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+452)) = uint16(bq)
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = 23198628
	br = c + 444
	m.StepsLeft = b - 1
	Fn18964(m, br, p, bq, bq, d)
	a = m.M
	b = m.StepsLeft
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn18967(m, br, K, o, e+336, d)
	a = m.M
	b = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hR = Fn18963(m, br)
	a = m.M
	b = m.StepsLeft
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hT = Fn17194(m, p)
	a = m.M
	b = m.StepsLeft
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hV
	if P != 0 {
		goto b9
	}
ca:
	m.StepsLeft = b - 1
	hX = Fn17194(m, o)
	a = m.M
	b = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	hZ = Fn17194(m, K)
	a = m.M
	b = m.StepsLeft
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20956(m, e, n, d)
	a = m.M
	b = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	x = r
	goto b
bM:
	m.StepsLeft = b - 1
	g2 = Fn17420(m, r, 0, c+724, d)
	a = m.M
	b = m.StepsLeft
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	g4 = Fn17420(m, r, 1, c+720, d)
	a = m.M
	b = m.StepsLeft
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g4
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	Fn17187(m, ao, 1, c+96, g6)
	a = m.M
	b = m.StepsLeft
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g8
	cX = g2
	goto G
bL:
	if d != 0 {
		goto cb
	}
cc:
	bm = 0
P:
	cX = bm
	goto G
bJ:
	cU = -1
	goto bK
cb:
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gZ {
		bm = 0
		goto P
	}
	if r != 0 {
		goto cd
	}
	cW = 1
ce:
	*(*int32)(unsafe.Add(a, uint32(d))) = cW
	goto cc
cd:
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(r)+88))
	m.StepsLeft = b - 1
	cV = Fn17379(m, g0+20, g1, c+724)
	a = m.M
	b = m.StepsLeft
	if cV != 0 {
		bm = cV
		goto P
	}
	cW = 17
	goto ce
bT:
	ha = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(ha)
	goto J
bU:
	if L != -1 {
		N = L
		ax = 8
		goto I
	}
	m.StepsLeft = b - 1
	hd = Fn17121(m, aw)
	a = m.M
	b = m.StepsLeft
	he = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	N = hd
	ax = he
	goto I
H:
	hc = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(hc)
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	goto J
bV:
	c0 = ax&31 | N<<5
	goto bW
bX:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = c1
	m.StepsLeft = b - 1
	hg = Fn17424(m, C, 8699603, c1, d)
	a = m.M
	b = m.StepsLeft
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	bp = hg
	goto K
bY:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = 0
	goto bZ
b0:
	P = bo
	c8 = c5
	goto b1
L:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = da
	if h == da {
		goto cf
	}
	hG = *(*int32)(unsafe.Add(a, uint32(h)+108))
	db = hG
cg:
	if db <= 12 {
		goto ch
	}
	dc = l1 + 5
ci:
	m.StepsLeft = b - 1
	hH = Fn17420(m, h, dc, c+724, d)
	a = m.M
	b = m.StepsLeft
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	dd = hH
	goto b4
b2:
	c9 = 0
	goto b3
cf:
	db = 0
	goto cg
ch:
	dc = 8
	goto ci
b5:
	hK = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(hK)
	goto O
b6:
	if Q != -1 {
		R = Q
		aA = 8
		goto N
	}
	m.StepsLeft = b - 1
	hN = Fn17121(m, az)
	a = m.M
	b = m.StepsLeft
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	R = hN
	aA = hO
	goto N
M:
	hM = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(hM)
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	goto O
b7:
	dg = aA&31 | R<<5
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn17405(m, P)
	a = m.M
	b = m.StepsLeft
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto ca
be:
	dh = 0
	di = e + 336
	m.StepsLeft = b - 1
	h2 = Fn17176(m, di, c+656, dh)
	a = m.M
	b = m.StepsLeft
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+344))
	dj = int32(*(*int16)(unsafe.Add(a, uint32(e)+340)))
	if dj < 0 {
		goto cj
	}
	dk = dj >> 5
ck:
	if dk != 0 {
		dt = dh
		goto bg
	}
	m.StepsLeft = b - 1
	v = Fn17417(m, h, l0, 0, d)
	a = m.M
	b = m.StepsLeft
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < h6 {
		goto cl
	}
	if v == 0 {
		goto cm
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	h8 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(h7)>>28))+uint32(_consts[46]))))
	dl = h8
cn:
	switch dl {
	case 0:
		goto co
	default:
	case 8:
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	x = v
	goto b
cj:
	dk = h4
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	x = v
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = do
	ik = *(*int32)(unsafe.Add(a, uint32(c)+724))
	m.StepsLeft = b - 1
	Fn17187(m, di, 1, c+52, ik)
	a = m.M
	b = m.StepsLeft
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = im
	m.StepsLeft = b - 1
	Fn20956(m, e, n, d)
	a = m.M
	b = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	x = v
	goto b
co:
	if d != 0 {
		goto cq
	}
cr:
	bs = 0
R:
	do = bs
	goto Q
cp:
	m.StepsLeft = b - 1
	h9 = Fn17420(m, v, 0, c+724, d)
	a = m.M
	b = m.StepsLeft
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ib = Fn17420(m, v, 1, c+720, d)
	a = m.M
	b = m.StepsLeft
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ib
	id = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	Fn17187(m, ao, 1, c+56, id)
	a = m.M
	b = m.StepsLeft
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ig
	do = h9
	goto Q
cm:
	dl = -1
	goto cn
cq:
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ih {
		bs = 0
		goto R
	}
	if v != 0 {
		goto cs
	}
	dn = 1
ct:
	*(*int32)(unsafe.Add(a, uint32(d))) = dn
	goto cr
cs:
	ii = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(v)+88))
	m.StepsLeft = b - 1
	dm = Fn17379(m, ii+20, ij, c+724)
	a = m.M
	b = m.StepsLeft
	if dm != 0 {
		bs = dm
		goto R
	}
	dn = 17
	goto ct
bf:
	m.StepsLeft = b - 1
	w = Fn17417(m, h, l1, 0, d)
	a = m.M
	b = m.StepsLeft
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < ip {
		goto cu
	}
	if w == 0 {
		goto cv
	}
	iq = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ir = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(iq)>>28))+uint32(_consts[46]))))
	dp = ir
cw:
	switch dp {
	case 0:
		goto cx
	default:
	case 8:
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	x = w
	goto b
cu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	x = w
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ds
	iC = *(*int32)(unsafe.Add(a, uint32(c)+724))
	m.StepsLeft = b - 1
	Fn17187(m, e+336, 1, c+44, iC)
	a = m.M
	b = m.StepsLeft
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iE
	m.StepsLeft = b - 1
	Fn20956(m, e, n, d)
	a = m.M
	b = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	x = w
	goto b
cx:
	if d != 0 {
		goto cz
	}
cA:
	bt = 0
T:
	ds = bt
	goto S
cy:
	m.StepsLeft = b - 1
	is = Fn17420(m, w, 0, c+724, d)
	a = m.M
	b = m.StepsLeft
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	iu = Fn17420(m, w, 1, c+720, d)
	a = m.M
	b = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iu
	iw = *(*int32)(unsafe.Add(a, uint32(c)+720))
	m.StepsLeft = b - 1
	Fn17187(m, ao, 1, c+48, iw)
	a = m.M
	b = m.StepsLeft
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iy
	ds = is
	goto S
cv:
	dp = -1
	goto cw
cz:
	iz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iz {
		bt = 0
		goto T
	}
	if w != 0 {
		goto cB
	}
	dr = 1
cC:
	*(*int32)(unsafe.Add(a, uint32(d))) = dr
	goto cA
cB:
	iA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(w)+88))
	m.StepsLeft = b - 1
	dq = Fn17379(m, iA+20, iB, c+724)
	a = m.M
	b = m.StepsLeft
	if dq != 0 {
		bt = dq
		goto T
	}
	dr = 17
	goto cC
bh:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+320))
	iS = *(*int32)(unsafe.Add(a, uint32(dv)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+208))
	m.StepsLeft = b - 1
	j1 = m.T0[iT].(func(*base.Module, int32) float64)(m, dv)
	a = m.M
	b = m.StepsLeft
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(e)+744)) = j1
	dw = *(*int32)(unsafe.Add(a, uint32(e)+320))
	iV = *(*int32)(unsafe.Add(a, uint32(dw)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+212))
	m.StepsLeft = b - 1
	iX = m.T0[iW].(func(*base.Module, int32) int32)(m, dw)
	a = m.M
	b = m.StepsLeft
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	dx = iX
	goto bi
Y:
	m.StepsLeft = b - 1
	jr = Fn20513(m, aC)
	a = m.M
	b = m.StepsLeft
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jt = Fn20773(m, jr, aC, y)
	a = m.M
	b = m.StepsLeft
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = jt
	goto Z
cD:
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	*(*int32)(unsafe.Add(a, uint32(f)+732)) = 0
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if bw != 0 {
		goto cE
	}
cF:
	m.StepsLeft = b - 1
	A = Fn17080(m, 968)
	a = m.M
	b = m.StepsLeft
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	if A == 0 {
		goto cD
	}
	jB = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+160)) = uint16(jB)
	*(*int32)(unsafe.Add(a, uint32(A))) = 55461688
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = 23198628
	m.StepsLeft = b - 1
	jC = Fn17527(m, A+308)
	a = m.M
	b = m.StepsLeft
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	jE = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+516)) = uint16(jE)
	*(*int32)(unsafe.Add(a, uint32(A)+512)) = 23198628
	m.StepsLeft = b - 1
	jF = Fn17523(m)
	a = m.M
	b = m.StepsLeft
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn20875(m, A, jF, 0, y, 1)
	a = m.M
	b = m.StepsLeft
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+732)) = A
	goto ab
cE:
	m.StepsLeft = b - 1
	jx = Fn20885(m, bw)
	a = m.M
	b = m.StepsLeft
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn17095(m, jx)
	a = m.M
	b = m.StepsLeft
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	goto cF
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(f)+320))
	jP = *(*int32)(unsafe.Add(a, uint32(dG)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+208))
	m.StepsLeft = b - 1
	j2 = m.T0[jQ].(func(*base.Module, int32) float64)(m, dG)
	a = m.M
	b = m.StepsLeft
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(f)+744)) = j2
	dH = *(*int32)(unsafe.Add(a, uint32(f)+320))
	jS = *(*int32)(unsafe.Add(a, uint32(dH)))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+212))
	m.StepsLeft = b - 1
	jU = m.T0[jT].(func(*base.Module, int32) int32)(m, dH)
	a = m.M
	b = m.StepsLeft
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	dI = jU
	goto ad
ae:
	E = f
	goto c
}
func Fn21030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d, e int32
	b = -1
	if l0 == b {
		c = b
	} else {
		c = l0 + 4
	}
	m.StepsLeft = a - 1
	d = Fn21028(m, b, c, l1)
	a = m.StepsLeft
	e = m.ExcPending
	if e != 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a
	return d
}
func Fn23459(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e1, b, e2, e3, e4, e, bY, e5, e6, bZ, e7, b0, b1, e8, e9, t int32
	var fa, b2, fb, b3, b4, fc, fd, fe, b5, ff, K, b6, b7, fg, fh, b8 int32
	var ab, b9, ac, fi, fj, fk, ca, fl, ad, cb, cc, fm, cd, fn, fo, ce int32
	var fp, cf, ae, cg, af, fq, ag, fr, fs, ch, ft, ci, ah, L, ai, fu int32
	var n, aj, cj, ck, fv, d, fw, cl, ak, fx, al, fy, fz, cm, fA, cn int32
	var co, cp, cq, am, fB, an, fC, fD, cr, fE, cs, ct, cu, cv, fF, cw int32
	var ao, fG, ap, fH, fI, cx, fJ, cy, cz, cA, cB, aq, fK, ar, fL, fM int32
	var cC, fN, cD, cE, cF, cG, fO, fP, N, fQ, cH, fR, cI, fS, as, cJ int32
	var at, fT, au, fU, fV, cK, fW, cL, av, cM, cN, aw, fX, fY, fZ, cO int32
	var f0, cP, cQ, f1, cR, f2, f3, O, j, ax, f4, f5, f, f6, f7, f8 int32
	var ay, az, cS, aA, f9, aB, ga, gb, cT, gc, aC, cU, cV, cW, gd, ge int32
	var cX, aD, cY, aE, gf, aF, gg, gh, cZ, gi, c0, c1, c2, gj, gk, aG int32
	var aH, gl, gm, c3, c4, gn, aI, gp, aJ, c5, aK, gq, aL, gr, gs, c6 int32
	var gt, c7, c8, o, aM, aN, gu, u, gv, gw, gx, c9, gy, P, da, db int32
	var aO, gz, dc, aP, v, gA, gB, dd, gC, de, df, dg, dh, aQ, gD, gE int32
	var gF, di, gG, dj, dk, gH, gI, aR, gJ, gK, dl, gL, aS, dm, aT, gM int32
	var w, k, Q, gN, gO, x, gP, gQ, gR, dn, gS, R, do, dp, aU, gT int32
	var dq, aV, y, gU, gV, dr, gW, ds, dt, du, dv, aW, gX, gY, gZ, dw int32
	var g0, dx, dy, g1, g2, aX, g3, g4, dz, g5, aY, dA, aZ, g6, a0, a1 int32
	var g7, a2, dB, dC, a3, g8, g9, dD, ha, dE, dF, dG, hb, hc, dH, a4 int32
	var dI, hd, a5, dJ, a6, he, a7, hf, hg, dK, hh, hi, z, dL, S, A int32
	var dM, hj, T, U, hk, hl, hm, dN, hn, dO, dP, dQ, dR, dS, a8, a9 int32
	var ho, hp, hq, dT, hr, dU, dV, hs, dW, B, ht, hu, dX, hv, dY, hw int32
	var hx, V, ba, p, hy, hz, bb, hA, hB, hC, bc, dZ, hD, bd, C, be int32
	var d0, bf, hE, bg, hF, hG, d1, hH, bh, d2, d3, d4, d5, bi, hI, bj int32
	var d6, bk, hJ, bl, hK, hL, d7, hM, d8, d9, ea, hN, D, hO, hP, eb int32
	var hQ, ec, hR, hS, W, bm, q, hT, bn, hU, hV, bo, ed, bp, hW, bq int32
	var hX, hY, ee, hZ, br, ef, eg, bs, h0, eh, h1, X, ei, bt, ej, bu int32
	var h2, bv, h3, h4, ek, h5, el, em, en, h6, eo, h7, h8, E, bw, g int32
	var h9, Y, ia, ep, eq, er, es, bx, et, by, F, G, bz, ib, ic, eu int32
	var ev, ew, Z, aa, id, ie, ig, r, ex, ih, ey, ez, eA, bA, bB, bC int32
	var bD, ii, ij, eB, eC, bE, bF, ik, bG, il, bH, im, in, io, bI, eD int32
	var ip, iq, ir, l, eE, is, bJ, H, bK, eF, bL, it, bM, iu, iv, eG int32
	var iw, bN, eH, eI, eJ, eK, bO, ix, bP, eL, bQ, iy, bR, iz, iA, eM int32
	var iB, eN, eO, eP, iC, I, iD, iE, eQ, iF, bS, eR, bT, iG, bU, iH int32
	var iI, eS, iJ, bV, eT, eU, iK, eV, iL, h, i, iM, iN, iO, J, iP int32
	var iQ, s, iR, eW, eX, eY, eZ, iS, iT, bW, bX, iU, e0 int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int64
	var jb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fd, fj, fr, fy, fC, fH, fL, fU, fY, ga, gg, gr, gv, gA, gE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gJ, gP, gU, gY, g3, g8, hf, hl, hp, hF, hK, hX, h3, im, iu, iz
	_ = iH
	e1 = m.G0
	b = e1 - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e2 != 0 {
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(e4-16)))
	if e == 0 {
		goto t
	}
	b0 = 12
	b1 = b + 144
	m.StepsLeft = c - 1
	e8 = Fn5067(m, b1, b0, 0)
	a = m.M
	c = m.StepsLeft
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fa = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 12
	b2 = t + fa
	fb = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b2)+24)) = fb
	iV = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b2)+16)) = iV
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	if b3 == 1 {
		goto u
	}
	b8 = t
	ab = b0
	b9 = b3
v:
	if b9&255 == 2 {
		goto w
	}
x:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+84))
	fo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fn
	if cd != 0 {
		goto y
	}
	ce = 8909515
z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	m.StepsLeft = c - 1
	Fn5070(m, b+144, 9036908, b+128)
	a = m.M
	c = m.StepsLeft
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cf != 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	cR = *(*int32)(unsafe.Add(a, _consts[49]))
	f2 = *(*int32)(unsafe.Add(a, uint32(cR)+20))
	f3 = *(*int32)(unsafe.Add(a, uint32(cR)+16))
	O = f3
	j = 0
	ax = f2 * 24
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ax != 0 {
		goto D
	}
	if j == 0 {
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if hd != 0 {
		goto E
	}
	B = j
F:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if ht&64 != 0 {
		goto c
	}
	hu = *(*int32)(unsafe.Add(a, uint32(B)))
	dX = hu - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = dX
	if dX != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn4986(m, B)
	a = m.M
	c = m.StepsLeft
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dY = *(*int32)(unsafe.Add(a, _consts[50]))
	hw = *(*int32)(unsafe.Add(a, uint32(dY)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	V = hx
	ba = hw * 24
	p = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ba != 0 {
		goto H
	}
	if p != 0 {
		goto I
	}
J:
	D = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if D == 0 {
		goto d
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if hO&64 != 0 {
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(D)))
	eb = hP - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = eb
	if eb != 0 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn4986(m, D)
	a = m.M
	c = m.StepsLeft
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
d:
	ec = *(*int32)(unsafe.Add(a, _consts[51]))
	hR = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	hS = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	W = hS
	bm = hR * 24
	q = 1
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bm != 0 {
		goto L
	}
	if q&1 == 0 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	eo = *(*int32)(unsafe.Add(a, _consts[52]))
	h7 = *(*int32)(unsafe.Add(a, uint32(eo)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	E = h8
	bw = h7 * 24
	g = 0
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bw != 0 {
		goto P
	}
	if g != 0 {
		goto Q
	}
R:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if I == 0 {
		goto e
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if iD&64 != 0 {
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(I)))
	eQ = iE - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = eQ
	if eQ != 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn4986(m, I)
	a = m.M
	c = m.StepsLeft
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
e:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bS == 0 {
		goto S
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bT = eR + 2
	iG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bT) < uint32(iG) {
		bV = bT
		eT = bS
		eU = eR
		goto T
	}
	bU = bT
U:
	m.StepsLeft = c - 1
	iH = Fn5067(m, b+144, bU, 0)
	a = m.M
	c = m.StepsLeft
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iJ = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bV = bU
	eT = eS
	eU = iJ
T:
	iK = 2685
	*(*uint16)(unsafe.Add(a, uint32(eT+eU)+16)) = uint16(iK)
	eV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(eV+bV)+16)) = uint8(iL)
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = bV
	h = *(*int32)(unsafe.Add(a, uint32(b)+144))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(iM) <= uint32(i) {
		goto V
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if iN&64 != 0 {
		goto j
	}
	iO = *(*int32)(unsafe.Add(a, uint32(h)))
	if iO != 1 {
		goto j
	}
	m.StepsLeft = c - 1
	J = Fn5039(m, h, 1, i, 24)
	a = m.M
	c = m.StepsLeft
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	iQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = iQ & -513
	bW = J
k:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	bX = bW
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bX
	iU = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if iU&64 != 0 {
		goto X
	}
	e0 = 262
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e0
f:
	m.G0 = b + 160
	m.StepsLeft = c
	return
s:
	m.StepsLeft = c - 1
	Fn691(m)
	a = m.M
	c = m.StepsLeft
	e3 = m.ExcPending
	if e3 == 0 {
		goto f
	}
a:
	m.StepsLeft = c
	return
t:
	bY = *(*int32)(unsafe.Add(a, _consts[19]))
	if bY != 0 {
		goto Z
	}
aa:
	bZ = 0
	m.StepsLeft = c - 1
	Fn4525(m, bZ, 8462118, bZ)
	a = m.M
	c = m.StepsLeft
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto f
Z:
	e5 = *(*int32)(unsafe.Add(a, uint32(bY)+16))
	e6 = *(*int32)(unsafe.Add(a, _consts[53]))
	if e5 == e6 {
		goto f
	}
	goto aa
u:
	b4 = 24
	fc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fc) <= uint32(b4) {
		goto ab
	}
	K = t
	b6 = 12
ac:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 24
	b7 = K + b6
	fg = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(b7)+24)) = fg
	iW = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = iW
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	b8 = K
	ab = b4
	b9 = fh
	goto v
ab:
	m.StepsLeft = c - 1
	fd = Fn5067(m, b1, 24, 0)
	a = m.M
	c = m.StepsLeft
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ff = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	K = b5
	b6 = ff
	goto ac
w:
	ac = ab + 11
	fi = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fi) <= uint32(ac) {
		goto ad
	}
	ad = b8
	cb = ab
ae:
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ac
	cc = ad + cb
	fm = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(cc)+23)) = fm
	iX = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(cc)+16)) = iX
	goto x
ad:
	m.StepsLeft = c - 1
	fj = Fn5067(m, b+144, ac, 0)
	a = m.M
	c = m.StepsLeft
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	ad = ca
	cb = fl
	goto ae
y:
	ce = cd
	goto z
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ae == 0 {
		goto af
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = cg + 20
	fq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(af) < uint32(fq) {
		ci = cg
		ah = af
		L = ae
		goto ag
	}
	ag = af
ah:
	m.StepsLeft = c - 1
	fr = Fn5067(m, b+144, ag, 0)
	a = m.M
	c = m.StepsLeft
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ft = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	ci = ft
	ah = ag
	L = ch
ag:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	ai = ci + L
	fu = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = fu
	iY = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = iY
	iZ = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = iZ
	n = cf
	aj = ah
	cj = L
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	if ck != 0 {
		goto aj
	}
	aw = aj + 4
	fX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(fX) <= uint32(aw) {
		goto ak
	}
	cP = cj
	cQ = aj
al:
	*(*int32)(unsafe.Add(a, uint32(cQ+cP)+16)) = 175972384
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(f1)+12)) = aw
	goto B
af:
	ag = 20
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	m.StepsLeft = c - 1
	Fn5070(m, b+144, 9004492, b+112)
	a = m.M
	c = m.StepsLeft
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(n+12))))
	switch fw - 1 {
	case 0:
		goto am
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
	if d == 0 {
		goto ap
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = cB + 5
	fK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(aq) < uint32(fK) {
		cD = d
		cE = aq
		cF = cB
		goto aq
	}
	ar = aq
ar:
	m.StepsLeft = c - 1
	fL = Fn5067(m, b+144, ar, 0)
	a = m.M
	c = m.StepsLeft
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fN = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cD = cC
	cE = ar
	cF = fN
aq:
	cG = cD + cF
	fO = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(cG)+20)) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(cG)+16)) = fP
	N = cE
g:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(fQ)+12)) = N
	cH = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cH != 0 {
		goto as
	}
at:
	cI = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if cI != 0 {
		goto au
	}
av:
	as = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if as == 0 {
		goto aw
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = cJ + 4
	fT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(at) < uint32(fT) {
		cL = as
		av = at
		cM = cJ
		goto ax
	}
	au = at
ay:
	m.StepsLeft = c - 1
	fU = Fn5067(m, b+144, au, 0)
	a = m.M
	c = m.StepsLeft
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fW = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	cL = cK
	av = au
	cM = fW
ax:
	*(*int32)(unsafe.Add(a, uint32(cL+cM)+16)) = 173875241
	cN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = av
	n = n + 16
	aj = av
	cj = cN
	goto ai
ao:
	if d == 0 {
		goto az
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = cw + 8
	fG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ao) < uint32(fG) {
		cy = d
		cz = ao
		cA = cw
		goto aA
	}
	ap = ao
aB:
	m.StepsLeft = c - 1
	fH = Fn5067(m, b+144, ap, 0)
	a = m.M
	c = m.StepsLeft
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fJ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	cy = cx
	cz = ap
	cA = fJ
aA:
	*(*int64)(unsafe.Add(a, uint32(cy+cA)+16)) = 7809644653626814543
	N = cz
	goto g
an:
	if d == 0 {
		goto aC
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = cq + 9
	fB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(am) < uint32(fB) {
		cs = d
		ct = am
		cu = cq
		goto aD
	}
	an = am
aE:
	m.StepsLeft = c - 1
	fC = Fn5067(m, b+144, an, 0)
	a = m.M
	c = m.StepsLeft
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fE = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = cr
	ct = an
	cu = fE
aD:
	cv = cs + cu
	fF = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(cv)+24)) = uint8(fF)
	i0 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(cv)+16)) = i0
	N = ct
	goto g
am:
	if d == 0 {
		goto aF
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = cl + 8
	fx = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ak) < uint32(fx) {
		cn = d
		co = ak
		cp = cl
		goto aG
	}
	al = ak
aH:
	m.StepsLeft = c - 1
	fy = Fn5067(m, b+144, al, 0)
	a = m.M
	c = m.StepsLeft
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fA = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	cn = cm
	co = al
	cp = fA
aG:
	*(*int64)(unsafe.Add(a, uint32(cn+cp)+16)) = 7234314173708068178
	N = co
	goto g
aF:
	al = 8
	goto aH
aC:
	an = 9
	goto aE
az:
	ap = 8
	goto aB
ap:
	ar = 5
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	m.StepsLeft = c - 1
	Fn5070(m, b+144, 8527542, b+96)
	a = m.M
	c = m.StepsLeft
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cI
	m.StepsLeft = c - 1
	Fn5070(m, b+144, 8527542, b+80)
	a = m.M
	c = m.StepsLeft
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	goto av
aw:
	au = 4
	goto ay
ak:
	m.StepsLeft = c - 1
	fY = Fn5067(m, b+144, aw, 0)
	a = m.M
	c = m.StepsLeft
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f0 = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cP = cO
	cQ = f0
	goto al
D:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(O+8))))
	if f4 == 0 {
		a4 = j
		goto l
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+84))
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if f5 != f6 {
		a4 = j
		goto l
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f7
	m.StepsLeft = c - 1
	Fn5070(m, b+152, 8925589, b - -64)
	a = m.M
	c = m.StepsLeft
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if ay == 7 {
		goto aI
	}
	if ay&1 != 0 {
		goto aJ
	}
	aG = ay
	aH = 9076941
aK:
	if aG&2 != 0 {
		goto aL
	}
	c3 = aH
	c4 = aG
aM:
	if c4&4 != 0 {
		goto aN
	}
aO:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aI == 0 {
		goto aP
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = gp
	c5 = aI
aQ:
	aK = aJ + 4
	gq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aK) < uint32(gq) {
		c7 = aJ
		c8 = c5
		o = aK
		goto aR
	}
	aL = aK
aS:
	m.StepsLeft = c - 1
	gr = Fn5067(m, b+152, aL, 0)
	a = m.M
	c = m.StepsLeft
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gt = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = gt
	c8 = c6
	o = aL
aR:
	*(*int32)(unsafe.Add(a, uint32(c7+c8)+16)) = 173875262
	aM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = o
	aN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if gu != 0 {
		goto aT
	}
	aR = o + 19
	if uint32(aN) <= uint32(aR) {
		goto aU
	}
	aS = aM
	dm = o
aV:
	aT = aS + dm
	gM = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(aT)+31)) = gM
	i3 = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = i3
	i4 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = i4
	w = aS
	k = aR
aW:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	if gN != 1 {
		goto aX
	}
	gO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if gO != 0 {
		goto aY
	}
	aX = k + 19
	if uint32(Q) <= uint32(aX) {
		goto aZ
	}
	aY = w
	dA = k
a0:
	aZ = aY + dA
	g6 = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+31)) = g6
	i7 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = i7
	i8 = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = i8
	a0 = aX
	a1 = aY
a1:
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = a0
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	a2 = a0
	dB = a1
	dC = g7
a2:
	a3 = a2 + 6
	if uint32(dC) <= uint32(a3) {
		goto a3
	}
	dE = dB
	dF = a2
a4:
	dG = dF + dE
	hb = int32(*(*uint16)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(dG)+20)) = uint16(hb)
	hc = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(dG)+16)) = hc
	dH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dH)+12)) = a3
	a4 = dH
l:
	dI = 24
	O = O + dI
	j = a4
	ax = ax - dI
	goto C
aI:
	az = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if az == 0 {
		goto a5
	}
	cS = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = cS + 3
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aA) < uint32(f9) {
		aC = aA
		cU = cS
		cV = az
		goto a6
	}
	aB = aA
a7:
	m.StepsLeft = c - 1
	ga = Fn5067(m, b+152, aB, 0)
	a = m.M
	c = m.StepsLeft
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gc = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aC = aB
	cU = gc
	cV = cT
a6:
	cW = cU + cV
	gd = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint8)(unsafe.Add(a, uint32(cW)+18)) = uint8(gd)
	ge = int32(*(*uint16)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(cW)+16)) = uint16(ge)
	cX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = aC
	aJ = aC
	c5 = cX
	goto aQ
a5:
	aB = 3
	goto a7
aJ:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aD == 0 {
		goto a8
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aE = cY + 4
	gf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(aE) < uint32(gf) {
		c0 = aD
		c1 = cY
		c2 = aE
		goto a9
	}
	aF = aE
ba:
	m.StepsLeft = c - 1
	gg = Fn5067(m, b+152, aF, 0)
	a = m.M
	c = m.StepsLeft
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gi = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	c0 = cZ
	c1 = gi
	c2 = aF
a9:
	*(*int32)(unsafe.Add(a, uint32(c0+c1)+16)) = 1380275029
	gj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(gj)+12)) = c2
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	aG = gk
	aH = 8980946
	goto aK
a8:
	aF = 4
	goto ba
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	m.StepsLeft = c - 1
	Fn5070(m, b+152, 8855582, b+48)
	a = m.M
	c = m.StepsLeft
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	c3 = 8980946
	c4 = gm
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	m.StepsLeft = c - 1
	Fn5070(m, b+152, 8867882, b+32)
	a = m.M
	c = m.StepsLeft
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	goto aO
aP:
	aL = 4
	goto aS
aT:
	u = o + 17
	if uint32(aN) <= uint32(u) {
		goto bb
	}
	P = aM
	da = o
	db = aN
bc:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = u
	aO = P + da
	gz = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint8)(unsafe.Add(a, uint32(aO)+32)) = uint8(gz)
	i1 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = i2
	dc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	v = aP + u
	if uint32(db) <= uint32(v) {
		goto bd
	}
	de = P
	df = u
be:
	if aP != 0 {
		goto bf
	}
bg:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = v
	aQ = v + 2
	gD = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(gD) <= uint32(aQ) {
		goto bh
	}
	dj = dh
	dk = v
bi:
	gH = 2599
	*(*uint16)(unsafe.Add(a, uint32(dj+dk)+16)) = uint16(gH)
	gI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = gI
	k = aQ
	goto aW
bb:
	m.StepsLeft = c - 1
	gv = Fn5067(m, b+152, u, 0)
	a = m.M
	c = m.StepsLeft
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gy = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	P = c9
	da = gy
	db = gx
	goto bc
bd:
	m.StepsLeft = c - 1
	gA = Fn5067(m, b+152, v, 0)
	a = m.M
	c = m.StepsLeft
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gC = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	de = dd
	df = gC
	goto be
bf:
	dg = 16
	base.MemoryCopy(m, de+df+dg, dc+dg, aP)
	goto bg
bh:
	m.StepsLeft = c - 1
	gE = Fn5067(m, b+152, aQ, 0)
	a = m.M
	c = m.StepsLeft
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gG = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = di
	dk = gG
	goto bi
aU:
	m.StepsLeft = c - 1
	gJ = Fn5067(m, b+152, aR, 0)
	a = m.M
	c = m.StepsLeft
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gL = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	aS = dl
	dm = gL
	goto aV
aX:
	a2 = k
	dB = w
	dC = Q
	goto a2
aY:
	x = k + 17
	if uint32(Q) <= uint32(x) {
		goto bj
	}
	R = w
	do = k
	dp = Q
bk:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = x
	aU = R + do
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint8)(unsafe.Add(a, uint32(aU)+32)) = uint8(gT)
	i5 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = i5
	i6 = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = i6
	dq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	y = aV + x
	if uint32(dp) <= uint32(y) {
		goto bl
	}
	ds = R
	dt = x
bm:
	if aV != 0 {
		goto bn
	}
bo:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(dv)+12)) = y
	aW = y + 2
	gX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(gX) <= uint32(aW) {
		goto bp
	}
	dx = dv
	dy = y
bq:
	g1 = 2599
	*(*uint16)(unsafe.Add(a, uint32(dx+dy)+16)) = uint16(g1)
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	a0 = aW
	a1 = g2
	goto a1
bj:
	m.StepsLeft = c - 1
	gP = Fn5067(m, b+152, x, 0)
	a = m.M
	c = m.StepsLeft
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gS = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	R = dn
	do = gS
	dp = gR
	goto bk
bl:
	m.StepsLeft = c - 1
	gU = Fn5067(m, b+152, y, 0)
	a = m.M
	c = m.StepsLeft
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gW = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	ds = dr
	dt = gW
	goto bm
bn:
	du = 16
	base.MemoryCopy(m, ds+dt+du, dq+du, aV)
	goto bo
bp:
	m.StepsLeft = c - 1
	gY = Fn5067(m, b+152, aW, 0)
	a = m.M
	c = m.StepsLeft
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	g0 = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	dx = dw
	dy = g0
	goto bq
aZ:
	m.StepsLeft = c - 1
	g3 = Fn5067(m, b+152, aX, 0)
	a = m.M
	c = m.StepsLeft
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	g5 = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	aY = dz
	dA = g5
	goto a0
a3:
	m.StepsLeft = c - 1
	g8 = Fn5067(m, b+152, a3, 0)
	a = m.M
	c = m.StepsLeft
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ha = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dE = dD
	dF = ha
	goto a4
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if a5 == 0 {
		goto br
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = dJ + 11
	he = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(a6) < uint32(he) {
		z = a5
		dL = dJ
		S = j
		A = a6
		goto bs
	}
	a7 = a6
bt:
	m.StepsLeft = c - 1
	hf = Fn5067(m, b+144, a7, 0)
	a = m.M
	c = m.StepsLeft
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hh = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	z = dK
	dL = hh
	S = hi
	A = a7
bs:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	dM = z + dL
	hj = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(dM)+23)) = hj
	i9 = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(dM)+16)) = i9
	if S == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if T == 0 {
		goto m
	}
	U = A + T
	hk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(hk) <= uint32(U) {
		goto bu
	}
	dO = z
	dP = A
bv:
	if T != 0 {
		goto bw
	}
bx:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = U
	dS = dR
	a8 = U
by:
	a9 = a8 + 4
	ho = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(ho) <= uint32(a9) {
		goto bz
	}
	dU = dS
	dV = a8
bA:
	*(*int32)(unsafe.Add(a, uint32(dU+dV)+16)) = 175972384
	hs = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(hs)+12)) = a9
	dW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dW == 0 {
		goto c
	}
	B = dW
	goto F
br:
	a7 = 11
	goto bt
m:
	dS = z
	a8 = A
	goto by
bu:
	m.StepsLeft = c - 1
	hl = Fn5067(m, b+144, U, 0)
	a = m.M
	c = m.StepsLeft
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hn = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	dO = dN
	dP = hn
	goto bv
bw:
	dQ = 16
	base.MemoryCopy(m, dO+dP+dQ, S+dQ, T)
	goto bx
bz:
	m.StepsLeft = c - 1
	hp = Fn5067(m, b+144, a9, 0)
	a = m.M
	c = m.StepsLeft
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hr = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	dU = dT
	dV = hr
	goto bA
H:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(V+8))))
	if hy == 0 {
		bc = p
		goto n
	}
	hz = *(*int32)(unsafe.Add(a, uint32(e)+84))
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	hA = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if hz != int32(uint32(hA)>>8) {
		bc = p
		goto n
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	m.StepsLeft = c - 1
	Fn23460(m, b+152, hB, bb, 9035005)
	a = m.M
	c = m.StepsLeft
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	bc = p + 1
n:
	dZ = 24
	V = V + dZ
	ba = ba - dZ
	p = bc
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	m.StepsLeft = c - 1
	Fn5070(m, b+144, 9036694, b+16)
	a = m.M
	c = m.StepsLeft
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bd == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if C == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if be != 0 {
		goto bB
	}
	bg = C
bC:
	m.StepsLeft = c - 1
	hF = Fn5067(m, b+144, bg, 0)
	a = m.M
	c = m.StepsLeft
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hH = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bh = bg
	d2 = d1
	d3 = hH
bD:
	if C != 0 {
		goto bE
	}
bF:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = bh
	bj = bh
	d6 = d5
bG:
	bk = bj + 4
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bk) < uint32(hJ) {
		d8 = bj
		d9 = d6
		ea = bk
		goto bH
	}
	bl = bk
bI:
	m.StepsLeft = c - 1
	hK = Fn5067(m, b+144, bl, 0)
	a = m.M
	c = m.StepsLeft
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hM = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	d8 = hM
	d9 = d7
	ea = bl
bH:
	*(*int32)(unsafe.Add(a, uint32(d8+d9)+16)) = 175972384
	hN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(hN)+12)) = ea
	goto J
o:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi == 0 {
		goto bJ
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bj = hI
	d6 = bi
	goto bG
bB:
	d0 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = d0 + C
	hE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bf) < uint32(hE) {
		bh = bf
		d2 = be
		d3 = d0
		goto bD
	}
	bg = bf
	goto bC
bE:
	d4 = 16
	base.MemoryCopy(m, d2+d3+d4, bd+d4, C)
	goto bF
bJ:
	bl = 4
	goto bI
L:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(W+8))))
	if hT == 0 {
		X = q
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(W)))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if hU != 1 {
		X = q
		goto h
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bn)+60))
	if hV != e {
		X = q
		goto h
	}
	if q&1 != 0 {
		goto bK
	}
bL:
	eh = 0
	m.StepsLeft = c - 1
	Fn23212(m, b+144, bn, eh, 9035005)
	a = m.M
	c = m.StepsLeft
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	X = eh
h:
	ei = 24
	W = W + ei
	bm = bm - ei
	q = X
	goto K
bK:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bo == 0 {
		goto bM
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bp = ed + 17
	hW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bp) < uint32(hW) {
		br = bo
		ef = ed
		eg = bp
		goto bN
	}
	bq = bp
bO:
	m.StepsLeft = c - 1
	hX = Fn5067(m, b+144, bq, 0)
	a = m.M
	c = m.StepsLeft
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+144))
	hZ = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	br = ee
	ef = hZ
	eg = bq
bN:
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = eg
	bs = br + ef
	h0 = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint8)(unsafe.Add(a, uint32(bs)+32)) = uint8(h0)
	ja = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = ja
	jb = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = jb
	goto bL
bM:
	bq = 17
	goto bO
M:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bt == 0 {
		goto bP
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	bu = ej + 4
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bu) < uint32(h2) {
		el = bt
		em = bu
		en = ej
		goto bQ
	}
	bv = bu
bR:
	m.StepsLeft = c - 1
	h3 = Fn5067(m, b+144, bv, 0)
	a = m.M
	c = m.StepsLeft
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+144))
	h5 = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	el = ek
	em = bv
	en = h5
bQ:
	*(*int32)(unsafe.Add(a, uint32(el+en)+16)) = 175972384
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(h6)+12)) = em
	goto N
bP:
	bv = 4
	goto bR
P:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(E+8))))
	if h9 == 0 {
		l = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ia != 1 {
		l = g
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+324))
	if ep == 0 {
		l = g
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E+20)))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+20))
	es = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bx = 0
	et = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if et == bx {
		Z = es
		aa = bx
		goto i
	}
	by = er + 1
	F = es
	G = et
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bz == 0 {
		goto bT
	}
	if G == bz {
		goto p
	}
	m.StepsLeft = c - 1
	ib = Fn24442(m, G)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ic = Fn24442(m, bz)
	a = m.M
	c = m.StepsLeft
	if ib == ic {
		goto p
	}
	Z = F
	aa = G
i:
	m.StepsLeft = c - 1
	id = Fn24442(m, aa)
	a = m.M
	c = m.StepsLeft
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	m.StepsLeft = c - 1
	ig = Fn24442(m, ie)
	a = m.M
	c = m.StepsLeft
	if id-ig != 0 {
		l = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(eq)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	if r != ih {
		l = g
		goto b
	}
	ey = 16
	ez = ex + ey
	eA = eq + ey
	if ez == eA {
		goto bU
	}
	bA = ez
	bB = eA
	bC = r
bV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if bC == 0 {
		goto bW
	}
	bD = 1
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[86]))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+uint32(_consts[86]))))
	if eB == eC {
		bA = bA + bD
		bB = bB + bD
		bC = bC - bD
		goto bV
	}
	bE = eB - eC
q:
	if bE != 0 {
		l = g
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bF == 0 {
		goto bX
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	bG = ik + 1
	il = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(bG) < uint32(il) {
		bI = bG
		eD = bF
		goto bY
	}
	bH = bG
bZ:
	m.StepsLeft = c - 1
	im = Fn5067(m, b+152, bH, 0)
	a = m.M
	c = m.StepsLeft
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bI = bH
	eD = io
bY:
	ip = 10
	*(*uint8)(unsafe.Add(a, uint32(bI+eD+15))) = uint8(ip)
	iq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(iq)+12)) = bI
	m.StepsLeft = c - 1
	Fn23349(m, b+152, Y, 0, 9035005)
	a = m.M
	c = m.StepsLeft
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	l = g + 1
b:
	eE = 24
	E = E + eE
	bw = bw - eE
	g = l
	goto O
b0:
	Z = ev
	aa = bx
	goto i
bT:
	Z = F
	aa = G
	goto i
p:
	eu = 1
	ev = F + eu
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if ew != 0 {
		by = by + eu
		F = ev
		G = ew
		goto bS
	}
	goto b0
bU:
	bE = 0
	goto q
bW:
	bE = base.B2i32(uint32(r) < uint32(r)) - base.B2i32(uint32(r) < uint32(r))
	goto q
bX:
	bH = 1
	goto bZ
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	m.StepsLeft = c - 1
	Fn5070(m, b+144, 8389363, b)
	a = m.M
	c = m.StepsLeft
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bJ == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if H == 0 {
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bK != 0 {
		goto b1
	}
	bM = H
b2:
	m.StepsLeft = c - 1
	iu = Fn5067(m, b+144, bM, 0)
	a = m.M
	c = m.StepsLeft
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iw = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bN = bM
	eH = iw
	eI = eG
b3:
	if H != 0 {
		goto b4
	}
b5:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(eK)+12)) = bN
	bP = bN
	eL = eK
b6:
	bQ = bP + 4
	iy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bQ) < uint32(iy) {
		eN = bP
		eO = eL
		eP = bQ
		goto b7
	}
	bR = bQ
b8:
	m.StepsLeft = c - 1
	iz = Fn5067(m, b+144, bR, 0)
	a = m.M
	c = m.StepsLeft
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	iB = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = iB
	eO = eM
	eP = bR
b7:
	*(*int32)(unsafe.Add(a, uint32(eN+eO)+16)) = 175972384
	iC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(iC)+12)) = eP
	goto R
r:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bO == 0 {
		goto b9
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	bP = ix
	eL = bO
	goto b6
b1:
	eF = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	bL = eF + H
	it = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(bL) < uint32(it) {
		bN = bL
		eH = eF
		eI = bK
		goto b3
	}
	bM = bL
	goto b2
b4:
	eJ = 16
	base.MemoryCopy(m, eH+eI+eJ, bJ+eJ, H)
	goto b5
b9:
	bR = 4
	goto b8
S:
	bU = 2
	goto U
V:
	bX = h
	goto W
j:
	m.StepsLeft = c - 1
	s = Fn5034(m, i&-8+24)
	a = m.M
	c = m.StepsLeft
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	eW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(i) < uint32(eW) {
		goto ca
	}
	eX = eW
cb:
	eY = eX + 1
	if eY != 0 {
		goto cc
	}
cd:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if iS&64 != 0 {
		bW = s
		goto k
	}
	iT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = iT - 1
	bW = s
	goto k
ca:
	eX = i
	goto cb
cc:
	eZ = 16
	base.MemoryCopy(m, s+eZ, h+eZ, eY)
	goto cd
X:
	e0 = 6
	goto Y
}
